// Command jenkins-upgrade plans and rehearses a Jenkins upgrade.
//
// It was called jenkins-upgrade-check until 0.2.0. Run under that name (a copy or
// symlink install.sh leaves for existing scripts), it works the same and says so once.
package main

import (
	"bufio"
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/keelinfra/jenkins-upgrade/internal/check"
	"github.com/keelinfra/jenkins-upgrade/internal/dryrun"
	"github.com/keelinfra/jenkins-upgrade/internal/next"
	"github.com/keelinfra/jenkins-upgrade/internal/plan"
	"github.com/keelinfra/jenkins-upgrade/internal/report"
	"github.com/keelinfra/jenkins-upgrade/internal/runbook"
	"github.com/keelinfra/jenkins-upgrade/internal/snapshot"
	"github.com/keelinfra/jenkins-upgrade/internal/uc"
	"github.com/keelinfra/jenkins-upgrade/internal/verify"

	"github.com/keelinfra/jenkins-upgrade/internal/words"
	"github.com/keelinfra/jenkins-upgrade/replacements"
)

const tool = "jenkins-upgrade"

// oldName is what the tool was called until 0.2.0.
const oldName = "jenkins-upgrade-check"

// Version is set at build time.
var Version = "dev"

const usage = `jenkins-upgrade plans, rehearses and verifies a Jenkins upgrade.

Usage:
  jenkins-upgrade collect  --url URL --user USER [-o snapshot.json]
  jenkins-upgrade check    (--snapshot snapshot.json | --plugins-file FILE --core VERSION) [--fail-on KINDS]
  jenkins-upgrade next     (--home JENKINS_HOME | --snapshot snapshot.json | --plugins-file FILE --core VERSION)
                           [--no-rehearse] [--runbook runbook.md --install deb|rpm|war|docker]
  jenkins-upgrade plan     (--snapshot snapshot.json | --plugins-file FILE --core VERSION) [--to lts]
                           [--runbook runbook.md --install deb|rpm|war|docker]
  jenkins-upgrade dry-run  (--plan plan.json [--step N] | --plugins-file FILE --core VERSION [--resolve]) [--home JENKINS_HOME]
  jenkins-upgrade download --plan plan.json [--step N] --dir DIR
  jenkins-upgrade probe    [--quiet]
  jenkins-upgrade verify   --before before.json --url URL --user USER [--plan plan.json] [--core VERSION]
                           [--home JENKINS_HOME] [--log FILE]
  jenkins-upgrade resolve  --core VERSION (--plugins-file FILE | --names a,b | --top-plugins CSV --top N)
  jenkins-upgrade version

collect   reads a controller with GET requests only: core version, plugins, agents, jobs.
check     looks at the plugins as they are today, with no upgrade: security warnings
          and the update that fixes them, deprecated and withdrawn plugins and what
          replaces them, plugins up for adoption, without a release for years, or
          with a low health score. With --fail-on it exits 1, for a CI job.
next      picks the next small step and rehearses it: plugin updates on the core
          that runs, or else the core's next LTS release, one LTS line at a time.
          Says GO (exit 0), NO GO (exit 1) or UP TO DATE. Run it every week, on a
          copy or backup of JENKINS_HOME, and upgrading stays a small routine.
plan      works out the path, the plugin versions for each step, and what the
          update center already knows is wrong (security warnings, deprecations,
          plugins no longer distributed, agents that cannot follow). With
          --runbook it also writes the commands for the upgrade and the rollback.
dry-run   starts the target Jenkins in Docker, without network, with your plugin
          set and optionally a copy of your configuration (--home), and says what
          failed, why, and what to do about it. With --home it also checks your
          pipelines: what each job's last successful build ran, compiled and its
          steps looked up on the target, without running anything.
download  fetches the plugins of one plan step, checking checksums, before the window.
probe     prints the Groovy init script that records what Jenkins loaded as it
          starts; with --quiet it also starts Jenkins in quiet mode (no builds).
verify    compares the upgraded controller with the snapshot from before and says
          GO or ROLL BACK, and why (exit 0 or 1).
resolve   prints a consistent plugin set for a core version (plugins.txt format).

Run "jenkins-upgrade COMMAND -h" for the flags of one command.
`

func main() {
	if renamed(os.Args[0]) {
		fmt.Fprintf(os.Stderr, "note: %s is now called %s; the old name keeps working, but use the new one in scripts\n", oldName, tool)
	}
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr, os.Getenv))
}

// renamed reports whether the program was started under its old name.
func renamed(argv0 string) bool {
	base := argv0[strings.LastIndexAny(argv0, `/\`)+1:]
	base = strings.TrimSuffix(base, ".exe")
	return base == oldName || strings.HasPrefix(base, oldName+"_")
}

// env is where a command writes and how it reads the environment.
type env struct {
	stdout, stderr io.Writer
	getenv         func(string) string
}

// color reports whether to colour what goes to stderr: only on a terminal,
// and not when NO_COLOR is set (https://no-color.org) or TERM is dumb.
func (e *env) color() bool {
	if e.getenv("NO_COLOR") != "" || e.getenv("TERM") == "dumb" {
		return false
	}
	f, ok := e.stderr.(*os.File)
	if !ok {
		return false
	}
	fi, err := f.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}

// progress is where progress lines go: stderr, dimmed on a terminal so the
// result stands out from them.
func (e *env) progress() io.Writer {
	if e.color() {
		return dimWriter{e.stderr}
	}
	return e.stderr
}

// dimWriter writes each line it gets in the terminal's dim style.
type dimWriter struct{ w io.Writer }

func (d dimWriter) Write(p []byte) (int, error) {
	text := strings.TrimSuffix(string(p), "\n")
	nl := ""
	if len(text) < len(p) {
		nl = "\n"
	}
	if _, err := io.WriteString(d.w, "\x1b[2m"+text+"\x1b[0m"+nl); err != nil {
		return 0, err
	}
	return len(p), nil
}

// run runs the command line args (without the program name) and returns
// the exit code.
func run(args []string, stdout, stderr io.Writer, getenv func(string) string) int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if len(args) < 1 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	e := &env{stdout: stdout, stderr: stderr, getenv: getenv}
	var err error
	code := 0
	switch args[0] {
	case "collect":
		err = e.cmdCollect(ctx, args[1:])
	case "next":
		code, err = e.cmdNext(ctx, args[1:])
	case "plan":
		err = e.cmdPlan(ctx, args[1:])
	case "check":
		code, err = e.cmdCheck(ctx, args[1:])
	case "dry-run", "dryrun":
		code, err = e.cmdDryRun(ctx, args[1:])
	case "resolve":
		err = e.cmdResolve(ctx, args[1:])
	case "download":
		err = e.cmdDownload(ctx, args[1:])
	case "probe":
		err = e.cmdProbe(args[1:])
	case "verify":
		code, err = e.cmdVerify(ctx, args[1:])
	case "version", "--version":
		fmt.Fprintln(stdout, tool, Version)
	case "help", "-h", "--help":
		fmt.Fprint(stdout, usage)
	default:
		fmt.Fprintf(stderr, "unknown command %q\n\n%s", args[0], usage)
		return 2
	}
	if err != nil {
		if !errors.Is(err, flag.ErrHelp) {
			fmt.Fprintln(stderr, "error:", err)
		}
		return 2
	}
	return code
}

type sourceFlags struct {
	dir    string
	base   string
	cache  string
	maxAge time.Duration
}

func (s *sourceFlags) register(fs *flag.FlagSet) {
	fs.StringVar(&s.dir, "update-center-dir", "", "read update-center.actual.json and plugin-versions.json from this directory instead of the network")
	fs.StringVar(&s.base, "update-center", uc.DefaultBase, "update center root URL")
	def := ""
	if d, err := os.UserCacheDir(); err == nil {
		def = filepath.Join(d, tool)
	}
	fs.StringVar(&s.cache, "cache-dir", def, "where downloads are kept")
	fs.DurationVar(&s.maxAge, "cache-max-age", 12*time.Hour, "re-download update center data older than this")
}

func (s *sourceFlags) source() *uc.Source {
	return &uc.Source{Base: s.base, Dir: s.dir, CacheDir: s.cache, MaxAge: s.maxAge, UserAgent: tool + "/" + Version}
}

func (e *env) load(ctx context.Context, src *uc.Source) (*uc.Releases, *uc.UpdateCenter, error) {
	fmt.Fprintln(e.progress(), "reading update center data")
	rel, err := src.Releases(ctx)
	if err != nil {
		return nil, nil, err
	}
	center, err := src.UpdateCenter(ctx)
	if err != nil {
		return nil, nil, err
	}
	return rel, center, nil
}

func (e *env) cmdCollect(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("collect", flag.ContinueOnError)
	fs.SetOutput(e.stderr)
	c := &snapshot.Collector{Tool: tool, ToolVersion: Version}
	fs.StringVar(&c.URL, "url", e.getenv("JENKINS_URL"), "controller URL (or JENKINS_URL)")
	fs.StringVar(&c.User, "user", e.getenv("JENKINS_USER"), "user name (or JENKINS_USER)")
	fs.StringVar(&c.Token, "token", "", "API token (better: JENKINS_TOKEN, which stays out of shell history)")
	fs.StringVar(&c.CAFile, "ca-file", "", "extra CA certificates (PEM) to trust, for an internal CA")
	fs.BoolVar(&c.AllowHTTP, "allow-http", false, "allow a plain http URL that is not localhost")
	out := fs.String("o", "snapshot.json", "where to write the snapshot")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if c.Token == "" {
		c.Token = e.getenv("JENKINS_TOKEN")
	}
	if c.URL == "" {
		return errors.New("--url is required")
	}
	s, err := c.Collect(ctx)
	if err != nil {
		return err
	}
	if err := s.Write(*out); err != nil {
		return err
	}
	fmt.Fprintf(e.stderr, "Jenkins %s: %d plugins, %d agents → %s (%d GET requests, nothing written to the controller)\n", s.Core, len(s.Plugins), len(s.Agents), *out, c.Requests())
	for _, n := range s.Notes {
		fmt.Fprintln(e.stderr, "note:", n)
	}
	return nil
}

type inputFlags struct {
	snapshot    string
	pluginsFile string
	core        string
}

func (in *inputFlags) register(fs *flag.FlagSet) {
	fs.StringVar(&in.snapshot, "snapshot", "", "snapshot written by collect")
	fs.StringVar(&in.pluginsFile, "plugins-file", "", "plugins.txt (name:version per line) or saved /pluginManager/api/json")
	fs.StringVar(&in.core, "core", "", "Jenkins version the plugin list is from (with --plugins-file)")
}

func (in *inputFlags) load() (*snapshot.Snapshot, error) {
	switch {
	case in.snapshot != "" && in.pluginsFile != "":
		return nil, errors.New("give --snapshot or --plugins-file, not both")
	case in.snapshot != "":
		s, err := snapshot.Read(in.snapshot)
		if err != nil {
			return nil, err
		}
		if in.core != "" {
			s.Core = in.core
		}
		return s, nil
	case in.pluginsFile != "":
		if in.core == "" {
			return nil, errors.New("--plugins-file needs --core, the Jenkins version those plugins run on")
		}
		return snapshot.FromPluginList(in.pluginsFile, in.core)
	}
	return nil, errors.New("give --snapshot (from collect) or --plugins-file with --core")
}

func (e *env) cmdPlan(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("plan", flag.ContinueOnError)
	fs.SetOutput(e.stderr)
	var in inputFlags
	in.register(fs)
	var sf sourceFlags
	sf.register(fs)
	to := fs.String("to", "lts", `target: a version, "lts" or "weekly"`)
	out := fs.String("o", "", "write the Markdown report here (default: stdout)")
	jsonOut := fs.String("json", "", "also write the plan as JSON (dry-run --plan reads it)")
	pluginsOut := fs.String("plugins-out", "", "also write the target plugin set as plugins.txt")
	rb := fs.String("runbook", "", "also write the upgrade and rollback commands here (Markdown)")
	install := fs.String("install", "", "with --runbook: how Jenkins is installed: "+strings.Join(runbook.Installs, ", "))
	home := fs.String("home", "", "with --runbook: JENKINS_HOME on the controller host (default: the usual place for --install)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *rb != "" && *install == "" {
		return fmt.Errorf("--runbook needs --install, one of %s", strings.Join(runbook.Installs, ", "))
	}
	s, err := in.load()
	if err != nil {
		return err
	}
	src := sf.source()
	target, err := src.ResolveCore(ctx, *to)
	if err != nil {
		return err
	}
	rel, center, err := e.load(ctx, src)
	if err != nil {
		return err
	}
	p, err := plan.Build(s, target, rel, center)
	if err != nil {
		return err
	}
	p.Tool, p.ToolVersion = tool, Version
	if *jsonOut != "" {
		if err := writeJSON(*jsonOut, p); err != nil {
			return err
		}
	}
	if *pluginsOut != "" {
		if err := e.writePicks(*pluginsOut, p.Target.Plugins); err != nil {
			return err
		}
	}
	if *rb != "" {
		url := ""
		if strings.HasPrefix(s.Source, "http") {
			url = s.Source
		}
		planFile := *jsonOut
		if planFile == "" {
			planFile = "plan.json"
		}
		o := runbook.Options{Install: *install, Home: *home, URL: url, PlanFile: planFile}
		if err := e.withOutput(*rb, func(w io.Writer) error { return runbook.Write(w, p, o) }); err != nil {
			return err
		}
	}
	return e.withOutput(*out, func(w io.Writer) error { return report.Plan(w, p) })
}

func (e *env) cmdNext(ctx context.Context, args []string) (int, error) {
	fs := flag.NewFlagSet("next", flag.ContinueOnError)
	fs.SetOutput(e.stderr)
	var in inputFlags
	in.register(fs)
	var sf sourceFlags
	sf.register(fs)
	home := fs.String("home", "", "JENKINS_HOME, or a copy or backup of it: read the core and plugins from it, and rehearse with its configuration")
	casc := fs.String("casc", "", "Configuration as Code file or directory to load in the rehearsal, if the controller reads it from outside JENKINS_HOME")
	noPipelines := fs.Bool("no-pipelines", false, "with --home: do not check the pipelines (what each job's last successful build ran)")
	noRehearse := fs.Bool("no-rehearse", false, "only pick the step; do not start it in Docker")
	timeout := fs.Duration("timeout", 10*time.Minute, "how long Jenkins may take to start in the rehearsal")
	outDir := fs.String("out-dir", "", "keep the rehearsal's Jenkins log here")
	out := fs.String("o", "", "write the Markdown report here (default: stdout)")
	jsonOut := fs.String("json", "", "also write the result as JSON")
	planOut := fs.String("plan-out", "", "also write the plan for this step (dry-run --plan and download --plan read it)")
	rb := fs.String("runbook", "", "also write the commands for this step and its rollback here (Markdown)")
	install := fs.String("install", "", "with --runbook: how Jenkins is installed: "+strings.Join(runbook.Installs, ", "))
	if err := fs.Parse(args); err != nil {
		return 0, err
	}
	if *rb != "" && *install == "" {
		return 0, fmt.Errorf("--runbook needs --install, one of %s", strings.Join(runbook.Installs, ", "))
	}
	var s *snapshot.Snapshot
	var err error
	if *home != "" && in.snapshot == "" && in.pluginsFile == "" {
		s, err = dryrun.ReadHome(*home)
		if err == nil && in.core != "" {
			s.Core = in.core
		}
	} else {
		s, err = in.load()
	}
	if err != nil {
		return 0, err
	}
	src := sf.source()
	rel, center, err := e.load(ctx, src)
	if err != nil {
		return 0, err
	}
	lts, err := src.LTSReleases(ctx)
	if err != nil {
		return 0, err
	}
	st, err := next.Pick(s, rel, center, lts)
	if err != nil {
		return 0, err
	}
	if st.Plan != nil {
		st.Plan.Tool, st.Plan.ToolVersion = tool, Version
	}
	if st.Kind != next.None && !*noRehearse {
		core, picks, java, err := st.Plan.Stop(-1)
		if err != nil {
			return 0, err
		}
		o := dryrun.Options{Core: core, Plugins: picks, PreferJava: java, Home: *home, NoPipelines: *noPipelines, CasC: *casc, OutDir: *outDir, Timeout: *timeout, Progress: e.progress()}
		if st.Kind == next.Core {
			o.Upgrading = st.From
		}
		if sf.cache != "" {
			o.CacheDir = filepath.Join(sf.cache, "plugins")
		}
		res, err := dryrun.Run(ctx, o)
		if err != nil {
			return 0, err
		}
		st.Rehearsal = res
	}
	if *jsonOut != "" {
		if err := writeJSON(*jsonOut, st); err != nil {
			return 0, err
		}
	}
	if *planOut != "" && st.Plan != nil {
		if err := writeJSON(*planOut, st.Plan); err != nil {
			return 0, err
		}
	}
	if *rb != "" && st.Plan != nil {
		planFile := *planOut
		if planFile == "" {
			planFile = "plan.json"
		}
		o := runbook.Options{Install: *install, PlanFile: planFile}
		if err := e.withOutput(*rb, func(w io.Writer) error { return runbook.Write(w, st.Plan, o) }); err != nil {
			return 0, err
		}
	}
	if err := e.withOutput(*out, func(w io.Writer) error { return report.Next(w, st) }); err != nil {
		return 0, err
	}
	if *out != "" && *out != "-" {
		files := []report.File{{Label: "report", Path: *out}}
		if *rb != "" && st.Plan != nil {
			files = append(files, report.File{Label: "runbook", Path: *rb})
		}
		if err := report.NextSummary(e.stderr, st, files, e.color()); err != nil {
			return 0, err
		}
	}
	if st.Verdict() == next.NoGo {
		return 1, nil
	}
	return 0, nil
}

func (e *env) cmdCheck(ctx context.Context, args []string) (int, error) {
	fs := flag.NewFlagSet("check", flag.ContinueOnError)
	fs.SetOutput(e.stderr)
	var in inputFlags
	in.register(fs)
	var sf sourceFlags
	sf.register(fs)
	out := fs.String("o", "", "write the Markdown report here (default: stdout)")
	jsonOut := fs.String("json", "", "also write the result as JSON")
	failOn := fs.String("fail-on", "", "exit 1 if a plugin has one of these, comma-separated: any, "+strings.Join(check.Kinds, ", ")+` ("security" includes "no-fix" and core warnings)`)
	stale := fs.Float64("stale-years", 2, "a plugin without a release for this many years is stale; 0 turns it off")
	own := fs.String("replacements", "", "your own replacements JSON, in the format of replacements/replacements.json; its entries win over the built-in ones")
	if err := fs.Parse(args); err != nil {
		return 0, err
	}
	kinds, err := check.ParseKinds(*failOn)
	if err != nil {
		return 0, err
	}
	if *stale < 0 {
		return 0, errors.New("--stale-years cannot be negative")
	}
	table := replacements.Builtin()
	if *own != "" {
		t, err := replacements.ReadFile(*own)
		if err != nil {
			return 0, err
		}
		table = t.Over(table)
	}
	s, err := in.load()
	if err != nil {
		return 0, err
	}
	rel, center, err := e.load(ctx, sf.source())
	if err != nil {
		return 0, err
	}
	r, err := check.Run(s, rel, center, check.Options{
		StaleAfter:   time.Duration(*stale * 365 * 24 * float64(time.Hour)),
		Replacements: table,
	})
	if err != nil {
		return 0, err
	}
	r.Tool, r.ToolVersion = tool, Version
	if *jsonOut != "" {
		if err := writeJSON(*jsonOut, r); err != nil {
			return 0, err
		}
	}
	if err := e.withOutput(*out, func(w io.Writer) error { return report.Check(w, r, table.Len()) }); err != nil {
		return 0, err
	}
	if failing := r.Failing(kinds); len(failing) > 0 {
		fmt.Fprintf(e.stderr, "--fail-on %s: %s\n", *failOn, strings.Join(failing, ", "))
		return 1, nil
	}
	return 0, nil
}

func (e *env) cmdDryRun(ctx context.Context, args []string) (int, error) {
	fs := flag.NewFlagSet("dry-run", flag.ContinueOnError)
	fs.SetOutput(e.stderr)
	var in inputFlags
	in.register(fs)
	var sf sourceFlags
	sf.register(fs)
	planFile := fs.String("plan", "", "plan JSON written by plan --json: rehearse its target")
	step := fs.Int("step", -1, "with --plan: rehearse this step instead of the target (1 is the first core upgrade)")
	resolve := fs.Bool("resolve", false, "with --plugins-file: move each plugin to the newest release --core can load first (default: use the versions as given)")
	home := fs.String("home", "", "JENKINS_HOME (or a copy of it) whose configuration to rehearse: jobs, folders, nodes, credentials and settings, without build records")
	noPipelines := fs.Bool("no-pipelines", false, "with --home: do not check the pipelines (what each job's last successful build ran)")
	casc := fs.String("casc", "", "Configuration as Code file or directory to load, if the controller reads it from outside JENKINS_HOME")
	java := fs.Int("java", 0, "Java version of the image (default: the oldest the core and the plugins support)")
	image := fs.String("image", "", "base image instead of jenkins/jenkins:<core>-jdk<N>")
	from := fs.String("from", "", "Jenkins version the controller runs now: start as an in-place upgrade from it, so Jenkins installs the plugins split out of core since then, as it does on a real upgrade (default with --plan: the stop before; a --home copy that records its version keeps it)")
	outDir := fs.String("out-dir", "", "keep the Jenkins log here")
	timeout := fs.Duration("timeout", 10*time.Minute, "how long Jenkins may take to start")
	keep := fs.Bool("keep", false, "keep the container and the work directory")
	out := fs.String("o", "", "write the Markdown report here (default: stdout)")
	jsonOut := fs.String("json", "", "also write the result as JSON")
	if err := fs.Parse(args); err != nil {
		return 0, err
	}
	o := dryrun.Options{Home: *home, NoPipelines: *noPipelines, CasC: *casc, Java: *java, Image: *image, Upgrading: *from, OutDir: *outDir, Timeout: *timeout, Keep: *keep, Progress: e.progress()}
	if sf.cache != "" {
		o.CacheDir = filepath.Join(sf.cache, "plugins")
	}
	switch {
	case *planFile != "":
		var p plan.Plan
		b, err := os.ReadFile(*planFile)
		if err != nil {
			return 0, err
		}
		if err := json.Unmarshal(b, &p); err != nil {
			return 0, fmt.Errorf("%s: %w", *planFile, err)
		}
		core, picks, java, err := p.Stop(*step)
		if err != nil {
			return 0, err
		}
		// The plan's Java is a preference: plugins that need a newer
		// Java than the plan knows of get it, and the report says why.
		o.Core, o.Plugins, o.PreferJava = core, picks, java
		if o.Upgrading == "" {
			o.Upgrading = p.Previous(*step)
		}
	default:
		s, err := in.load()
		if err != nil {
			return 0, err
		}
		rel, err := sf.source().Releases(ctx)
		if err != nil {
			return 0, err
		}
		picks := make([]plan.Pick, 0, len(s.Plugins))
		for _, pl := range s.Plugins {
			picks = append(picks, plan.Pick{Name: pl.Name, Version: pl.Version})
		}
		if *resolve {
			r := plan.Resolve(rel, picks, s.Core)
			for _, pr := range r.Problems {
				fmt.Fprintln(e.stderr, "warning:", pr)
			}
			picks = r.Plugins
		} else {
			picks = plan.Locate(rel, picks)
		}
		o.Core = s.Core
		o.Plugins = picks
	}
	res, err := dryrun.Run(ctx, o)
	if err != nil {
		return 0, err
	}
	if *jsonOut != "" {
		if err := writeJSON(*jsonOut, res); err != nil {
			return 0, err
		}
	}
	if err := e.withOutput(*out, func(w io.Writer) error { return report.Rehearsal(w, res) }); err != nil {
		return 0, err
	}
	if !res.OK() {
		return 1, nil
	}
	return 0, nil
}

func readPlan(path string) (*plan.Plan, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var p plan.Plan
	if err := json.Unmarshal(b, &p); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return &p, nil
}

func (e *env) cmdDownload(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("download", flag.ContinueOnError)
	fs.SetOutput(e.stderr)
	var sf sourceFlags
	sf.register(fs)
	planFile := fs.String("plan", "", "plan JSON written by plan --json")
	step := fs.Int("step", -1, "which step's plugin set (0 is the plugin update on the current core; default: the last)")
	dir := fs.String("dir", "", "where to put the .jpi files")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *planFile == "" || *dir == "" {
		return errors.New("--plan and --dir are required")
	}
	p, err := readPlan(*planFile)
	if err != nil {
		return err
	}
	core, picks, _, err := p.Stop(*step)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(*dir, 0o755); err != nil {
		return err
	}
	cache := ""
	if sf.cache != "" {
		cache = filepath.Join(sf.cache, "plugins")
	}
	fmt.Fprintf(e.stderr, "downloading %d plugins for Jenkins %s into %s\n", len(picks), core, *dir)
	got, skipped := dryrun.Download(ctx, picks, *dir, cache)
	for _, sk := range skipped {
		fmt.Fprintln(e.stderr, "not downloaded:", sk)
	}
	fmt.Fprintf(e.stderr, "%d of %d plugins downloaded\n", len(got), len(picks))
	if len(skipped) > 0 {
		return fmt.Errorf("%s could not be downloaded; the plugins directory would be incomplete", words.Count(len(skipped), "plugin"))
	}
	return nil
}

func (e *env) cmdProbe(args []string) error {
	fs := flag.NewFlagSet("probe", flag.ContinueOnError)
	fs.SetOutput(e.stderr)
	quiet := fs.Bool("quiet", false, "also put Jenkins into quiet mode as it starts, so no build runs until it is verified")
	if err := fs.Parse(args); err != nil {
		return err
	}
	_, err := e.stdout.Write(dryrun.ProbeScript(*quiet))
	return err
}

func (e *env) cmdVerify(ctx context.Context, args []string) (int, error) {
	fs := flag.NewFlagSet("verify", flag.ContinueOnError)
	fs.SetOutput(e.stderr)
	c := &snapshot.Collector{Tool: tool, ToolVersion: Version}
	fs.StringVar(&c.URL, "url", e.getenv("JENKINS_URL"), "controller URL (or JENKINS_URL)")
	fs.StringVar(&c.User, "user", e.getenv("JENKINS_USER"), "user name (or JENKINS_USER); the token comes from JENKINS_TOKEN")
	fs.StringVar(&c.CAFile, "ca-file", "", "extra CA certificates (PEM) to trust")
	fs.BoolVar(&c.AllowHTTP, "allow-http", false, "allow a plain http URL that is not localhost")
	before := fs.String("before", "", "snapshot collected before the upgrade")
	planFile := fs.String("plan", "", "plan JSON: the plugin versions the upgrade was meant to install")
	core := fs.String("core", "", "the Jenkins version the upgrade was meant to reach (default: the plan's target)")
	home := fs.String("home", "", "JENKINS_HOME, to read what the probe script recorded and name the plugin a broken job needs")
	logFile := fs.String("log", "", "the Jenkins log of this start, to say why plugins did not load")
	out := fs.String("o", "", "write the Markdown report here (default: stdout)")
	jsonOut := fs.String("json", "", "also write the result as JSON")
	if err := fs.Parse(args); err != nil {
		return 0, err
	}
	c.Token = e.getenv("JENKINS_TOKEN")
	if *before == "" || c.URL == "" {
		return 0, errors.New("--before and --url are required")
	}
	b, err := snapshot.Read(*before)
	if err != nil {
		return 0, err
	}
	in := verify.Input{Before: b, Core: *core, Home: *home}
	if *planFile != "" {
		p, err := readPlan(*planFile)
		if err != nil {
			return 0, err
		}
		if in.Core == "" {
			in.Core = p.To
		}
		in.Plugins = p.Target.Plugins
		for i := len(p.Steps) - 1; i >= 0; i-- {
			if p.Steps[i].Core == in.Core && len(p.Steps[i].Plugins) > 0 {
				in.Plugins = p.Steps[i].Plugins
				break
			}
		}
	}
	if *home != "" {
		pr, err := dryrun.ReadProbe(filepath.Join(*home, dryrun.ProbeFile))
		if errors.Is(err, os.ErrNotExist) {
			// A probe installed by a release from before the rename writes the old file name.
			if old, oerr := dryrun.ReadProbe(filepath.Join(*home, dryrun.OldProbeFile)); oerr == nil {
				pr, err = old, nil
			}
		}
		switch {
		case err != nil:
			fmt.Fprintf(e.stderr, "note: no probe record in %s (%v); install it with: jenkins-upgrade probe --quiet > %s\n", *home, err, filepath.Join(*home, "init.groovy.d", "zz-jenkins-upgrade.groovy"))
		case in.Core != "" && pr.Version != in.Core:
			fmt.Fprintf(e.stderr, "note: the probe record is from Jenkins %s, not %s; ignoring it\n", pr.Version, in.Core)
		default:
			in.Probe = pr
		}
	}
	if *logFile != "" {
		lb, err := os.ReadFile(*logFile)
		if err != nil {
			return 0, err
		}
		in.Log = string(lb)
	}
	after, err := c.Collect(ctx)
	switch {
	case errors.Is(err, snapshot.ErrRefused):
		return 0, err
	case err != nil:
		// A controller that does not answer after an upgrade is a verdict,
		// not a usage error: it did not start.
		in.Down = err.Error()
	}
	in.After = after
	if after != nil && in.Before != nil {
		// Why an agent did not come back is in its connection log.
		online := map[string]bool{}
		for _, a := range in.Before.Agents {
			online[a.Name] = !a.Offline
		}
		for _, a := range after.Agents {
			if online[a.Name] && a.Offline {
				if l, err := c.AgentLog(ctx, a.Name); err == nil {
					if in.AgentLogs == nil {
						in.AgentLogs = map[string]string{}
					}
					in.AgentLogs[a.Name] = l
				}
			}
		}
	}
	res := verify.Run(in)
	if *jsonOut != "" {
		if err := writeJSON(*jsonOut, res); err != nil {
			return 0, err
		}
	}
	if err := e.withOutput(*out, func(w io.Writer) error { return report.Verify(w, res) }); err != nil {
		return 0, err
	}
	fmt.Fprintf(e.stderr, "%s\n", res.Verdict)
	if res.Verdict != verify.Go {
		return 1, nil
	}
	return 0, nil
}

func (e *env) cmdResolve(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("resolve", flag.ContinueOnError)
	fs.SetOutput(e.stderr)
	var sf sourceFlags
	sf.register(fs)
	core := fs.String("core", "", "Jenkins version to resolve for")
	pluginsFile := fs.String("plugins-file", "", "plugins.txt; versions are a starting point and may be raised")
	names := fs.String("names", "", "comma-separated plugin names")
	topFile := fs.String("top-plugins", "", `CSV of "name","installations" (Jenkins usage statistics), most installed first or in any order`)
	top := fs.Int("top", 100, "with --top-plugins: how many of the most installed to take")
	out := fs.String("o", "", "write plugins.txt here (default: stdout)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *core == "" {
		return errors.New("--core is required")
	}
	src := sf.source()
	target, err := src.ResolveCore(ctx, *core)
	if err != nil {
		return err
	}
	rel, err := src.Releases(ctx)
	if err != nil {
		return err
	}
	var picks []plan.Pick
	switch {
	case *pluginsFile != "":
		s, err := snapshot.FromPluginList(*pluginsFile, target)
		if err != nil {
			return err
		}
		for _, p := range s.Plugins {
			picks = append(picks, plan.Pick{Name: p.Name, Version: p.Version})
		}
	case *names != "":
		for _, n := range strings.Split(*names, ",") {
			if n = strings.TrimSpace(n); n != "" {
				picks = append(picks, plan.Pick{Name: n, Version: "0"})
			}
		}
	case *topFile != "":
		list, err := topPlugins(*topFile, *top, rel, target)
		if err != nil {
			return err
		}
		for _, n := range list {
			picks = append(picks, plan.Pick{Name: n, Version: "0"})
		}
	default:
		return errors.New("give --plugins-file, --names or --top-plugins")
	}
	r := plan.Resolve(rel, picks, target)
	for _, pr := range r.Problems {
		fmt.Fprintln(e.stderr, "warning:", pr)
	}
	fmt.Fprintf(e.stderr, "%d plugins for Jenkins %s\n", len(r.Plugins), target)
	return e.withOutput(*out, func(w io.Writer) error { return picksTxt(w, r.Plugins) })
}

// topPlugins reads a usage statistics CSV and returns the most installed
// plugins that have a release for the core.
func topPlugins(path string, n int, rel *uc.Releases, core string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	rows, err := csv.NewReader(bufio.NewReader(f)).ReadAll()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	type row struct {
		name  string
		count int
	}
	var all []row
	for _, r := range rows {
		if len(r) < 2 {
			continue
		}
		c, err := strconv.Atoi(strings.TrimSpace(r[1]))
		if err != nil {
			continue
		}
		all = append(all, row{strings.TrimSpace(r[0]), c})
	}
	// Most installed first.
	for i := 1; i < len(all); i++ {
		for j := i; j > 0 && all[j].count > all[j-1].count; j-- {
			all[j], all[j-1] = all[j-1], all[j]
		}
	}
	var out []string
	for _, r := range all {
		if len(out) >= n {
			break
		}
		if rel.LatestFor(r.name, core) == nil {
			continue
		}
		out = append(out, r.name)
	}
	return out, nil
}

func picksTxt(w io.Writer, picks []plan.Pick) error {
	for _, p := range picks {
		if _, err := fmt.Fprintf(w, "%s:%s\n", p.Name, p.Version); err != nil {
			return err
		}
	}
	return nil
}

func (e *env) writePicks(path string, picks []plan.Pick) error {
	return e.withOutput(path, func(w io.Writer) error { return picksTxt(w, picks) })
}

func writeJSON(path string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0o644)
}

func (e *env) withOutput(path string, fn func(io.Writer) error) error {
	if path == "" || path == "-" {
		return fn(e.stdout)
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := fn(f); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
