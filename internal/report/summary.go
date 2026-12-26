package report

import (
	"fmt"
	"io"
	"strings"

	"github.com/keelinfra/jenkins-upgrade/internal/next"
	"github.com/keelinfra/jenkins-upgrade/internal/version"
	"github.com/keelinfra/jenkins-upgrade/internal/words"
)

// File is a file a command wrote, for the summary to point at.
type File struct {
	Label, Path string
}

// tone is what a summary line means; on a terminal it picks the colour.
type tone int

const (
	plain tone = iota
	good
	warn
	bad
)

// paint is the ANSI style of each tone, on the terminal's own 16-colour
// palette so it follows the terminal's theme. Words never depend on colour.
var paint = map[tone]string{good: "32", warn: "33", bad: "31"}

// NextSummary writes the few lines `jenkins-upgrade next` prints on the
// terminal when the report goes to a file: the verdict, the step, what the
// rehearsal found, and where the report is. With color it uses ANSI
// colours; without, it reads the same.
func NextSummary(w io.Writer, st *next.Step, files []File, color bool) error {
	s := &summary{color: color}
	v := st.Verdict()
	head := ""
	switch st.Kind {
	case next.None:
		head = fmt.Sprintf("Jenkins %s, the newest LTS release, and every plugin current", st.From)
	case next.Plugins:
		head = fmt.Sprintf("%s on Jenkins %s", words.Count(changeCount(st), "plugin update"), st.From)
	case next.Core:
		head = fmt.Sprintf("Jenkins %s → %s", st.From, st.To)
	}
	t := map[next.Verdict]tone{next.Go: good, next.NoGo: bad, next.NotTested: warn, next.NothingToDo: good}[v]
	s.printf("\n %s  %s\n\n", s.badge(string(v), t), s.bold(head))

	if st.Kind != next.None {
		switch st.Kind {
		case next.Plugins:
			s.row("step", plain, "plugins only; the core stays on %s", st.From)
		case next.Core:
			if n := changeCount(st); n > 0 {
				s.row("step", plain, "core to the next LTS release, with %s", words.Count(n, "plugin update"))
			} else {
				s.row("step", plain, "core to the next LTS release")
			}
		}
		if r := st.Rehearsal; r != nil {
			switch {
			case !r.Started:
				reason := r.Reason
				if reason == "" {
					reason = "see the report"
				}
				s.row("rehearsal", bad, "Jenkins %s did not start: %s", r.Core, reason)
			case len(r.Failed) > 0:
				s.row("rehearsal", bad, "started in %.0fs offline; %d of %s failed to load", r.StartupSeconds, len(r.Failed), words.Count(r.Plugins, "plugin"))
			case len(r.Broken) > 0:
				s.row("rehearsal", bad, "started in %.0fs offline; %s loaded only in part", r.StartupSeconds, words.Count(len(r.Broken), "plugin"))
			default:
				s.row("rehearsal", good, "started in %.0fs offline; %d of %s loaded", r.StartupSeconds, r.Plugins, words.Count(r.Plugins, "plugin"))
			}
			if h := r.Home; h != nil && r.Started {
				switch {
				case len(h.Missing) > 0:
					s.row("jobs", bad, "%d of %d did not come back", len(h.Missing), h.Items)
				case len(h.Unreadable) > 0:
					s.row("jobs", bad, "all %d came back, but Jenkins could not read %s", h.Items, words.Count(len(h.Unreadable), "setting"))
				default:
					s.row("jobs", good, "%d of %d came back", h.Items, h.Items)
				}
			}
			if pl := r.Pipelines; pl != nil && r.Started {
				switch {
				case pl.Jobs == 0:
					s.row("pipelines", warn, "not checked: no successful build in the build records read")
				case !pl.Done:
					s.row("pipelines", warn, "check did not finish; run again with a longer --timeout")
				case len(pl.Problems) > 0:
					s.row("pipelines", bad, "%d of %d would break", len(pl.Problems), pl.Checked)
				case pl.Unbuilt > 0:
					s.row("pipelines", warn, "%d checked: all compile, every step exists; %d with no successful build not checked", pl.Checked, pl.Unbuilt)
				default:
					s.row("pipelines", good, "%d checked: all compile, every step exists", pl.Checked)
				}
			}
		} else {
			s.row("rehearsal", warn, "not run; needs Docker and --home")
		}
		if st.Kind == next.Core {
			if dropped := droppedJava(st.From, st.To); len(dropped) > 0 {
				s.row("java", warn, "%s runs on Java %s; switch from Java %s first", st.To, orList(version.SupportedJava(st.To)), ints(dropped))
			}
		}
		fixed := 0
		for _, pp := range st.Plan.Plugins {
			if len(pp.VulnerableNow) > 0 && len(pp.VulnerableAfter) == 0 {
				fixed++
			}
		}
		if fixed > 0 {
			s.row("security", good, "fixes the published warnings of %s", words.Count(fixed, "installed plugin"))
		}
	}
	if st.LinesBehind > 0 && st.LatestLTS != st.To {
		s.row("behind", plain, "newest LTS is %s, %s ahead", st.LatestLTS, words.CountOf(st.LinesBehind, "line", "lines"))
	}

	if len(files) > 0 {
		if s.rows > 0 {
			s.printf("\n")
		}
		for _, f := range files {
			s.row(f.Label, plain, "%s", f.Path)
		}
	}
	s.printf("\n")
	_, err := io.WriteString(w, s.b.String())
	return err
}

// orList joins Java versions as "21 or 25".
func orList(xs []int) string {
	s := ints(xs)
	if i := strings.LastIndex(s, ", "); i >= 0 {
		s = s[:i] + " or " + s[i+2:]
	}
	return s
}

type summary struct {
	b     strings.Builder
	color bool
	rows  int
}

func (s *summary) printf(format string, args ...any) { fmt.Fprintf(&s.b, format, args...) }

func (s *summary) sgr(code, text string) string {
	if !s.color {
		return text
	}
	return "\x1b[" + code + "m" + text + "\x1b[0m"
}

func (s *summary) bold(text string) string { return s.sgr("1", text) }

// badge is the verdict: reversed and bold on a terminal, bracketed without
// colour so it still stands out.
func (s *summary) badge(text string, t tone) string {
	if !s.color {
		return "[" + text + "]"
	}
	return s.sgr("1;7;"+paint[t], " "+text+" ")
}

// row is one "label  value" line, the labels in a fixed column.
func (s *summary) row(label string, t tone, format string, args ...any) {
	value := fmt.Sprintf(format, args...)
	if t != plain {
		value = s.sgr(paint[t], value)
	}
	s.printf("  %s  %s\n", s.sgr("2", fmt.Sprintf("%-10s", label)), value)
	s.rows++
}
