package report

import (
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/keelinfra/jenkins-upgrade/internal/next"
	"github.com/keelinfra/jenkins-upgrade/internal/version"
	"github.com/keelinfra/jenkins-upgrade/internal/words"
)

// maxChanges is how many plugin changes the next-step report lists.
const maxChanges = 40

// Next writes the report of `jenkins-upgrade next`: the next small step,
// whether the rehearsal says it can go ahead, and what to do.
func Next(w io.Writer, st *next.Step) error {
	b := &strings.Builder{}
	v := st.Verdict()
	fmt.Fprintf(b, "# Next upgrade step: %s\n\n", v)

	switch st.Kind {
	case next.None:
		fmt.Fprintf(b, "Jenkins %s is the newest LTS release and every plugin is on its newest release for it. Nothing to do this time.\n", st.From)
		_, err := io.WriteString(w, b.String())
		return err
	case next.Plugins:
		fmt.Fprintf(b, "**Update %s on Jenkins %s.** The core stays as it is.\n\n", words.Count(len(st.Plan.Steps[0].Changes), "plugin"), st.From)
	case next.Core:
		fmt.Fprintf(b, "**Upgrade Jenkins %s → %s.** Plugins are current for %s, so this step moves the core one LTS release", st.From, st.To, st.From)
		if n := changeCount(st); n > 0 {
			fmt.Fprintf(b, " and updates the %s that %s a newer release for it", words.Count(n, "plugin"), words.Verb(n, "has", "have"))
		}
		b.WriteString(".\n\n")
	}
	switch {
	case st.LinesBehind >= 2:
		fmt.Fprintf(b, "The newest LTS release is %s, %s ahead of this controller. Taking one rehearsed step at a time gets there without a big jump.\n\n", st.LatestLTS, words.CountOf(st.LinesBehind, "LTS line", "LTS lines"))
	case st.LatestLTS != "" && st.LatestLTS != st.To:
		fmt.Fprintf(b, "The newest LTS release is %s.\n\n", st.LatestLTS)
	}

	b.WriteString("## The step\n\n")
	p := st.Plan
	if st.Kind == next.Core {
		if dropped := droppedJava(st.From, st.To); len(dropped) > 0 {
			fmt.Fprintf(b, "- **Java:** Jenkins %s runs on Java %s. A controller or agent on Java %s has to switch before this step.\n", st.To, ints(version.SupportedJava(st.To)), ints(dropped))
		}
		for _, a := range p.Agents {
			fmt.Fprintf(b, "- **Agent %s:** %s\n", a.Name, a.Problem)
		}
	}
	var changes []string
	for _, s := range p.Steps {
		for _, c := range s.Changes {
			if c.From == "" {
				changes = append(changes, fmt.Sprintf("| %s | (new) | %s |", c.Name, c.To))
			} else {
				changes = append(changes, fmt.Sprintf("| %s | %s | %s |", c.Name, c.From, c.To))
			}
		}
	}
	fixed := 0
	for _, pp := range p.Plugins {
		if len(pp.VulnerableNow) > 0 && len(pp.VulnerableAfter) == 0 {
			fixed++
		}
	}
	if fixed > 0 {
		fmt.Fprintf(b, "- **Security:** it fixes the published security warnings of %s.\n", words.Count(fixed, "installed plugin"))
	}
	for _, s := range p.Steps {
		for _, pr := range s.Problems {
			fmt.Fprintf(b, "- ⚠ %s\n", pr)
		}
	}
	if len(changes) > 0 {
		if !strings.HasSuffix(b.String(), "\n\n") {
			b.WriteString("\n")
		}
		b.WriteString("| Plugin | Now | After |\n| --- | --- | --- |\n")
		for i, c := range changes {
			if i == maxChanges {
				fmt.Fprintf(b, "| … and %d more | | |\n", len(changes)-maxChanges)
				break
			}
			b.WriteString(c + "\n")
		}
	}
	b.WriteString("\n")

	if st.Rehearsal != nil {
		b.WriteString("## Rehearsal\n\n")
		r := &strings.Builder{}
		if err := Rehearsal(r, st.Rehearsal); err != nil {
			return err
		}
		b.WriteString(demote(r.String()))
		b.WriteString("\n")
	}

	b.WriteString("## What to do\n\n")
	switch v {
	case next.Go:
		b.WriteString("The rehearsal is clean. Do the step in a short window with the runbook (`--runbook FILE --install deb|rpm|war|docker` writes it): back up, update, start in quiet mode, verify, and restore the backup if verify says ROLL BACK. Next week, this command picks the step after it.\n")
	case next.NoGo:
		b.WriteString("Fix what the rehearsal lists, then run this again: the step stays the same until its rehearsal is clean. Nothing has changed on the controller.\n")
	case next.NotTested:
		b.WriteString("This step was not rehearsed. Run this again on a machine with Docker, with `--home` pointing at a copy or backup of JENKINS_HOME, to start it in a throwaway container first.\n")
	}
	_, err := io.WriteString(w, b.String())
	return err
}

// droppedJava lists the Java versions from runs on and to does not.
func droppedJava(from, to string) []int {
	var out []int
	newer := version.SupportedJava(to)
	for _, j := range version.SupportedJava(from) {
		if !slices.Contains(newer, j) {
			out = append(out, j)
		}
	}
	return out
}

// demote moves every Markdown heading down two levels, so a report can sit
// inside another one.
func demote(md string) string {
	lines := strings.Split(md, "\n")
	inCode := false
	for i, l := range lines {
		if strings.HasPrefix(l, "```") {
			inCode = !inCode
		}
		if !inCode && strings.HasPrefix(l, "#") {
			lines[i] = "##" + l
		}
	}
	return strings.Join(lines, "\n")
}

func changeCount(st *next.Step) int {
	n := 0
	for _, s := range st.Plan.Steps {
		n += len(s.Changes)
	}
	return n
}
