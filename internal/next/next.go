// Package next picks the next small upgrade step for a controller, so that
// upgrading becomes a routine done often in small steps instead of a rare
// leap: first bring plugins up to date on the core that runs, then move the
// core to the next LTS release, one LTS line at a time.
package next

import (
	"fmt"

	"github.com/keelinfra/jenkins-upgrade/internal/dryrun"
	"github.com/keelinfra/jenkins-upgrade/internal/plan"
	"github.com/keelinfra/jenkins-upgrade/internal/snapshot"
	"github.com/keelinfra/jenkins-upgrade/internal/uc"
	"github.com/keelinfra/jenkins-upgrade/internal/version"
)

// Kind is what the next step changes.
type Kind string

// Kinds of step.
const (
	Plugins Kind = "plugins" // update plugins on the core that runs
	Core    Kind = "core"    // move the core to the next LTS release
	None    Kind = "none"    // nothing to do: current LTS, current plugins
)

// Step is the next small step and how it went in the rehearsal.
type Step struct {
	Kind Kind   `json:"kind"`
	From string `json:"from"`
	// To is the core after the step; the same as From for a plugin step.
	To string `json:"to"`
	// LatestLTS is the newest LTS release; LinesBehind counts the LTS lines
	// newer than the one the controller runs.
	LatestLTS   string `json:"latestLts"`
	LinesBehind int    `json:"linesBehind"`
	// Plan is the plan for this step alone.
	Plan *plan.Plan `json:"plan,omitempty"`
	// Rehearsal is the dry run of the step; nil when it was not rehearsed.
	Rehearsal *dryrun.Result `json:"rehearsal,omitempty"`
}

// Verdict is the one-word answer.
type Verdict string

// Verdicts.
const (
	Go          Verdict = "GO"            // rehearsed and clean
	NoGo        Verdict = "NO GO"         // rehearsed and something failed
	NotTested   Verdict = "NOT REHEARSED" // a step exists but was not rehearsed
	NothingToDo Verdict = "UP TO DATE"
)

// Verdict says whether the step can go ahead.
func (s *Step) Verdict() Verdict {
	switch {
	case s.Kind == None:
		return NothingToDo
	case s.Rehearsal == nil:
		return NotTested
	case s.Rehearsal.OK():
		return Go
	}
	return NoGo
}

// Target is the core the next step moves to, given the LTS releases oldest
// first: the newest release of the controller's LTS line when it is not on
// it yet, otherwise the newest release of the next LTS line. It never skips
// a line. Empty when the controller runs the newest LTS release.
func Target(core string, lts []string) string {
	line := version.Base(core)
	newestOfLine := ""
	nextLine := ""
	newestOfNext := ""
	for _, v := range lts {
		b := version.Base(v)
		switch {
		case b == line:
			newestOfLine = v
		case version.Less(line, b) && (nextLine == "" || b == nextLine):
			nextLine = b
			newestOfNext = v
		}
	}
	if newestOfLine != "" && version.Less(core, newestOfLine) {
		return newestOfLine
	}
	return newestOfNext
}

// Behind returns the newest LTS release and how many LTS lines are newer
// than the controller's.
func Behind(core string, lts []string) (latest string, lines int) {
	line := version.Base(core)
	seen := map[string]bool{}
	for _, v := range lts {
		latest = v
		if b := version.Base(v); version.Less(line, b) && !seen[b] {
			seen[b] = true
			lines++
		}
	}
	return latest, lines
}

// Pick works out the next step: plugin updates when any plugin has a newer
// release the running core can load, otherwise the next core (Target).
func Pick(s *snapshot.Snapshot, rel *uc.Releases, center *uc.UpdateCenter, lts []string) (*Step, error) {
	if s.Core == "" {
		return nil, fmt.Errorf("the snapshot does not say which Jenkins version it is; pass --core")
	}
	st := &Step{From: s.Core, To: s.Core}
	st.LatestLTS, st.LinesBehind = Behind(s.Core, lts)

	p, err := plan.BuildPlugins(s, rel, center)
	if err != nil {
		return nil, err
	}
	if len(p.Steps) > 0 && len(p.Steps[0].Changes) > 0 {
		st.Kind, st.Plan = Plugins, p
		return st, nil
	}
	to := Target(s.Core, lts)
	if to == "" {
		st.Kind = None
		return st, nil
	}
	p, err = plan.Build(s, to, rel, center)
	if err != nil {
		return nil, err
	}
	st.Kind, st.To, st.Plan = Core, to, p
	return st, nil
}
