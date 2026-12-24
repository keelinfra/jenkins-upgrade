package report

import (
	"strings"
	"testing"

	"github.com/keelinfra/jenkins-upgrade/internal/dryrun"
	"github.com/keelinfra/jenkins-upgrade/internal/next"
	"github.com/keelinfra/jenkins-upgrade/internal/plan"
	"github.com/keelinfra/jenkins-upgrade/internal/words"
)

func TestNextCoreGo(t *testing.T) {
	st := &next.Step{Kind: next.Core, From: "2.541.3", To: "2.555.3", LatestLTS: "2.580.3", LinesBehind: 3,
		Plan: &plan.Plan{From: "2.541.3", To: "2.555.3",
			Steps: []plan.Step{{Core: "2.541.3"}, {Core: "2.555.3", Java: 21, Upgrade: true,
				Changes: []plan.Change{{Name: "credentials", From: "1511.v1", To: "1527.v1"}}, Problems: []string{"x needs a newer core"}}},
			Plugins: []plan.PluginPlan{{Name: "credentials", Current: "1511.v1", Target: "1527.v1", VulnerableNow: []plan.WarningRef{{ID: "SECURITY-1"}}}},
			Agents:  []plan.AgentNote{{Name: "aix", Problem: "no Java 21 for AIX 7.1"}}},
		Rehearsal: &dryrun.Result{Core: "2.555.3", Image: "jenkins/jenkins:2.555.3-jdk21", Plugins: 40, Started: true, StartupSeconds: 31, Upgrading: "2.541.3"},
	}
	var b strings.Builder
	if err := Next(&b, st); err != nil {
		t.Fatal(err)
	}
	out := b.String()
	contains(t, out, "# Next upgrade step: GO\n",
		"**Upgrade Jenkins 2.541.3 → 2.555.3.** Plugins are current for 2.541.3, so this step moves the core one LTS release and updates the 1 plugin that has a newer release for it.",
		"The newest LTS release is 2.580.3, 3 LTS lines ahead",
		"- **Java:** Jenkins 2.555.3 runs on Java 21, 25. A controller or agent on Java 17 has to switch before this step.",
		"- **Agent aix:** no Java 21 for AIX 7.1",
		"- **Security:** it fixes the published security warnings of 1 installed plugin.",
		"- ⚠ x needs a newer core",
		"| credentials | 1511.v1 | 1527.v1 |",
		"## Rehearsal\n\n### Dry run: Jenkins 2.555.3 with 40 plugins",
		"The rehearsal is clean.")
	lacks(t, out, "\n# Dry run")
}

func TestNextPluginsNoGo(t *testing.T) {
	var changes []plan.Change
	for i := 0; i < maxChanges+5; i++ {
		changes = append(changes, plan.Change{Name: "p" + words.Count(i, "x"), To: "2"})
	}
	st := &next.Step{Kind: next.Plugins, From: "2.580.3", To: "2.580.3", LatestLTS: "2.580.3",
		Plan:      &plan.Plan{From: "2.580.3", To: "2.580.3", Steps: []plan.Step{{Core: "2.580.3", Changes: changes}}},
		Rehearsal: &dryrun.Result{Core: "2.580.3", Image: "i", Started: false, Reason: "timed out"},
	}
	var b strings.Builder
	if err := Next(&b, st); err != nil {
		t.Fatal(err)
	}
	out := b.String()
	contains(t, out, "# Next upgrade step: NO GO", "**Update 45 plugins on Jenkins 2.580.3.** The core stays as it is.", "| (new) | 2 |", "| … and 5 more | | |",
		"## The step\n\n| Plugin | Now | After |", "Fix what the rehearsal lists")
	lacks(t, out, "newest LTS release", "**Java:**")
}

func TestNextNotRehearsedAndUpToDate(t *testing.T) {
	st := &next.Step{Kind: next.Core, From: "2.555.3", To: "2.568.3", LatestLTS: "2.580.3", LinesBehind: 2,
		Plan: &plan.Plan{From: "2.555.3", To: "2.568.3", Steps: []plan.Step{{Core: "2.555.3"}, {Core: "2.568.3", Upgrade: true}}}}
	var b strings.Builder
	if err := Next(&b, st); err != nil {
		t.Fatal(err)
	}
	contains(t, b.String(), "# Next upgrade step: NOT REHEARSED", "moves the core one LTS release.\n", "This step was not rehearsed.")

	b.Reset()
	if err := Next(&b, &next.Step{Kind: next.None, From: "2.580.3", To: "2.580.3", LatestLTS: "2.580.3"}); err != nil {
		t.Fatal(err)
	}
	contains(t, b.String(), "# Next upgrade step: UP TO DATE", "Nothing to do this time.")

	b.Reset()
	st.LinesBehind, st.To = 1, "2.580.1"
	if err := Next(&b, st); err != nil {
		t.Fatal(err)
	}
	contains(t, b.String(), "The newest LTS release is 2.580.3.\n")
	if err := Next(failingWriter{}, st); err == nil {
		t.Error("no error from a failing writer")
	}
}

func TestDemote(t *testing.T) {
	got := demote("# A\ntext\n```\n# not a heading\n```\n## B")
	if got != "### A\ntext\n```\n# not a heading\n```\n#### B" {
		t.Fatalf("got %q", got)
	}
}
