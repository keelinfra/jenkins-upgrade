package dryrun

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// PipelinesDir is where the rehearsal's JENKINS_HOME gets the pipelines to
// check; the probe script looks for it.
const PipelinesDir = "jenkins-upgrade-pipelines"

// maxPipelines caps how many jobs are checked in one rehearsal.
const maxPipelines = 2000

// PipelineResult is what the rehearsal found about the pipelines.
type PipelineResult struct {
	PipelineCopy
	// Checked is how many pipelines the rehearsed Jenkins looked at;
	// Problems are those that would break, with why.
	Checked  int             `json:"checked"`
	Problems []PipelineCheck `json:"problems,omitempty"`
	// Done is false when Jenkins did not finish the check in time.
	Done bool `json:"done"`
}

// PipelineCheck is one pipeline as the probe script checked it.
type PipelineCheck struct {
	Job     string `json:"job"`
	Build   string `json:"build"`
	Scripts int    `json:"scripts"`
	Compile []struct {
		Script string `json:"script"`
		Error  string `json:"error"`
	} `json:"compile,omitempty"`
	MissingSteps []string `json:"missingSteps,omitempty"`
	Error        string   `json:"error,omitempty"`
}

// Broken reports whether the pipeline would fail on the rehearsed version.
func (c PipelineCheck) Broken() bool {
	return len(c.Compile) > 0 || len(c.MissingSteps) > 0
}

// PipelineCopy is what was taken from the build records for the check.
type PipelineCopy struct {
	// Jobs is how many pipelines were copied; Libraries how many distinct
	// shared library versions they used.
	Jobs      int      `json:"jobs"`
	Libraries int      `json:"libraries"`
	Skipped   []string `json:"skipped,omitempty"`
	// Unbuilt counts the Pipeline jobs with no successful build to take:
	// they have not built yet, every build failed, or the copy of
	// JENKINS_HOME was made without build records.
	Unbuilt int `json:"unbuilt,omitempty"`
}

// copyPipelines takes, for every Pipeline job under src/jobs, what its last
// successful build ran: the Jenkinsfile, the scripts it loaded, the shared
// library code it used and the steps it executed. Nothing else of the build
// records is read: no logs, no artifacts. They go to dst/PipelinesDir, one
// numbered directory per job, libraries shared in libs/.
func copyPipelines(src, dst string) *PipelineCopy {
	pc := &PipelineCopy{}
	out := filepath.Join(dst, PipelinesDir)
	libsDone := map[string]bool{}
	taken := map[string]bool{}
	capped := false
	_ = filepath.WalkDir(filepath.Join(src, "jobs"), func(path string, d fs.DirEntry, err error) error {
		if err != nil || !d.IsDir() {
			return nil
		}
		if strings.HasPrefix(d.Name(), "workspace") {
			return filepath.SkipDir
		}
		if parent := filepath.Base(filepath.Dir(path)); d.Name() != "builds" || parent == "jobs" || parent == "branches" {
			return nil // a job that happens to be called builds is walked like any other
		}
		if pc.Jobs >= maxPipelines {
			capped = true
			return filepath.SkipAll
		}
		jobDir := filepath.Dir(path)
		rel, _ := filepath.Rel(src, jobDir)
		job := jobName(rel)
		build := lastSuccessful(path)
		if build == "" {
			return filepath.SkipDir
		}
		bdir := filepath.Join(path, build)
		run, err := readBuild(filepath.Join(bdir, "build.xml"))
		if err != nil {
			pc.Skipped = append(pc.Skipped, fmt.Sprintf("%s #%s: %v", job, build, err))
			return filepath.SkipDir
		}
		if run == nil {
			return filepath.SkipDir // not a Pipeline build
		}
		jd := filepath.Join(out, strconv.Itoa(pc.Jobs+1))
		files := map[string]string{
			"job.txt":            job + "\n" + build + "\n",
			"Jenkinsfile.groovy": run.Script,
		}
		for _, l := range run.Loaded {
			files[filepath.Join("loaded", safeName(l.Name)+".groovy")] = l.Text
		}
		files["steps.txt"] = strings.Join(stepsRan(bdir), "\n") + "\n"
		var libs []string
		if entries, err := os.ReadDir(filepath.Join(bdir, "libs")); err == nil {
			for _, e := range entries {
				if !e.IsDir() {
					continue
				}
				libs = append(libs, e.Name())
				if libsDone[e.Name()] {
					continue
				}
				libsDone[e.Name()] = true
				for _, part := range []string{"src", "vars"} {
					from := filepath.Join(bdir, "libs", e.Name(), part)
					if _, err := os.Stat(from); err != nil {
						continue
					}
					if err := copyTree(from, filepath.Join(out, "libs", e.Name(), part)); err != nil {
						pc.Skipped = append(pc.Skipped, fmt.Sprintf("%s #%s library %s: %v", job, build, e.Name(), err))
					}
				}
				pc.Libraries++
			}
		}
		files["libs.txt"] = strings.Join(libs, "\n") + "\n"
		for name, body := range files {
			p := filepath.Join(jd, name)
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err == nil {
				err = os.WriteFile(p, []byte(body), 0o644)
			}
			if err != nil {
				pc.Skipped = append(pc.Skipped, fmt.Sprintf("%s: %v", job, err))
			}
		}
		pc.Jobs++
		taken[jobDir] = true
		return filepath.SkipDir
	})
	if !capped {
		for _, dir := range pipelineJobs(src) {
			if !taken[dir] {
				pc.Unbuilt++
			}
		}
	}
	return pc
}

// pipelineJobs lists the directories of the Pipeline jobs under src/jobs,
// standalone or a branch of a multibranch project: those whose config.xml
// is a flow-definition.
func pipelineJobs(src string) []string {
	var out []string
	_ = filepath.WalkDir(filepath.Join(src, "jobs"), func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			parent := filepath.Base(filepath.Dir(path))
			if strings.HasPrefix(d.Name(), "workspace") || (d.Name() == "builds" && parent != "jobs" && parent != "branches") {
				return filepath.SkipDir
			}
			return nil
		}
		if d.Name() == "config.xml" && isFlowDefinition(path) {
			out = append(out, filepath.Dir(path))
		}
		return nil
	})
	return out
}

// isFlowDefinition reports whether a job's config.xml is a Pipeline job.
func isFlowDefinition(configXML string) bool {
	f, err := os.Open(configXML)
	if err != nil {
		return false
	}
	defer f.Close()
	head := make([]byte, 512)
	n, _ := io.ReadFull(f, head)
	return bytes.Contains(head[:n], []byte("<flow-definition"))
}

// jobName turns jobs/a/jobs/b or jobs/mb/branches/main into a/b or mb/main.
func jobName(rel string) string {
	parts := strings.Split(filepath.ToSlash(rel), "/")
	var out []string
	for i, p := range parts {
		if i%2 == 0 && (p == "jobs" || p == "branches") {
			continue
		}
		out = append(out, p)
	}
	return strings.Join(out, "/")
}

// lastSuccessful is the number of the last successful build in a builds
// directory: from the permalinks file (Jenkins 2.185 and later), else the
// lastSuccessfulBuild link, else the newest build whose record says
// SUCCESS. Empty when there is none.
func lastSuccessful(builds string) string {
	if b, err := os.ReadFile(filepath.Join(builds, "permalinks")); err == nil {
		for _, line := range strings.Split(string(b), "\n") {
			if k, v, ok := strings.Cut(strings.TrimSpace(line), " "); ok && k == "lastSuccessfulBuild" {
				if n, err := strconv.Atoi(v); err == nil && n > 0 {
					return v
				}
				return ""
			}
		}
	}
	if t, err := os.Readlink(filepath.Join(builds, "lastSuccessfulBuild")); err == nil {
		if n, err := strconv.Atoi(filepath.Base(t)); err == nil && n > 0 {
			return strconv.Itoa(n)
		}
	}
	entries, err := os.ReadDir(builds)
	if err != nil {
		return ""
	}
	var nums []int
	for _, e := range entries {
		if n, err := strconv.Atoi(e.Name()); err == nil && e.IsDir() {
			nums = append(nums, n)
		}
	}
	sort.Sort(sort.Reverse(sort.IntSlice(nums)))
	for i, n := range nums {
		if i == 20 {
			break
		}
		b, err := os.ReadFile(filepath.Join(builds, strconv.Itoa(n), "build.xml"))
		if err == nil && bytes.Contains(b, []byte("<result>SUCCESS</result>")) {
			return strconv.Itoa(n)
		}
	}
	return ""
}

// pipelineRun is what a Pipeline build record says it ran.
type pipelineRun struct {
	Script string
	Loaded []loadedScript
}

type loadedScript struct{ Name, Text string }

var (
	xmlDecl = regexp.MustCompile(`^\s*<\?xml[^>]*\?>`)
	// xml11Char is a character reference XML 1.1 allows and 1.0 does not:
	// control characters, such as the escape of a colored echo.
	xml11Char = regexp.MustCompile(`&#(x0*([1-8bBcCeEfF]|1[0-9a-fA-F])|0*([1-8]|1[1-2]|1[4-9]|2[0-9]|3[01]));`)
)

// readBuild reads the scripts from a build.xml; nil when the build is not a
// Pipeline build.
func readBuild(path string) (*pipelineRun, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if !bytes.Contains(b, []byte("CpsFlowExecution")) {
		return nil, nil
	}
	// Jenkins writes XML 1.1, which encoding/xml refuses; the content is
	// the same.
	b = xml11Char.ReplaceAll(xmlDecl.ReplaceAll(b, nil), nil)
	var rec struct {
		Execution struct {
			Class  string `xml:"class,attr"`
			Script string `xml:"script"`
			Loaded struct {
				Entries []struct {
					Strings []string `xml:"string"`
				} `xml:"entry"`
			} `xml:"loadedScripts"`
		} `xml:"execution"`
	}
	if err := xml.Unmarshal(b, &rec); err != nil {
		return nil, fmt.Errorf("build.xml: %w", err)
	}
	if !strings.HasSuffix(rec.Execution.Class, "CpsFlowExecution") || strings.TrimSpace(rec.Execution.Script) == "" {
		return nil, nil
	}
	run := &pipelineRun{Script: rec.Execution.Script}
	for _, e := range rec.Execution.Loaded.Entries {
		if len(e.Strings) == 2 {
			run.Loaded = append(run.Loaded, loadedScript{Name: e.Strings[0], Text: e.Strings[1]})
		}
	}
	return run, nil
}

var descriptorID = regexp.MustCompile(`<descriptorId>([^<]+)</descriptorId>`)

// stepsRan lists the steps a Pipeline build executed, by descriptor ID, from
// its flow nodes: workflow-completed/flowNodeStore.xml once the build is
// done, or the workflow/ directory of one file per node.
func stepsRan(build string) []string {
	var files []string
	if _, err := os.Stat(filepath.Join(build, "workflow-completed", "flowNodeStore.xml")); err == nil {
		files = []string{filepath.Join(build, "workflow-completed", "flowNodeStore.xml")}
	} else {
		files, _ = filepath.Glob(filepath.Join(build, "workflow", "*.xml"))
	}
	seen := map[string]bool{}
	var out []string
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		for _, m := range descriptorID.FindAllSubmatch(b, -1) {
			id := strings.TrimSpace(string(m[1]))
			if id != "" && !seen[id] {
				seen[id] = true
				out = append(out, id)
			}
		}
	}
	sort.Strings(out)
	return out
}

var unsafeName = regexp.MustCompile(`[^A-Za-z0-9_.-]`)

// safeName keeps a loaded script's class name usable as a file name.
func safeName(s string) string {
	s = unsafeName.ReplaceAllString(s, "_")
	if s == "" || s == "." || s == ".." {
		return "script"
	}
	return s
}
