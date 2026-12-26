package report

import (
	"regexp"
	"strings"
	"testing"

	"github.com/keelinfra/jenkins-upgrade/internal/dryrun"
	"github.com/keelinfra/jenkins-upgrade/internal/next"
	"github.com/keelinfra/jenkins-upgrade/internal/plan"
)

var ansi = regexp.MustCompile("\x1b\\[[0-9;]*m")

func summaryOf(t *testing.T, st *next.Step, files []File, color bool) string {
	t.Helper()
	var b strings.Builder
	if err := NextSummary(&b, st, files, color); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func coreStep(r *dryrun.Result) *next.Step {
	return &next.Step{Kind: next.Core, From: "2.541.3", To: "2.555.3", LatestLTS: "2.580.3", LinesBehind: 3,
		Plan: &plan.Plan{From: "2.541.3", To: "2.555.3",
			Steps:   []plan.Step{{Core: "2.541.3"}, {Core: "2.555.3", Changes: []plan.Change{{Name: "junit", From: "1", To: "2"}, {Name: "variant", From: "1", To: "2"}}}},
			Plugins: []plan.PluginPlan{{Name: "junit", VulnerableNow: []plan.WarningRef{{ID: "SECURITY-1"}}}, {Name: "variant", VulnerableNow: []plan.WarningRef{{ID: "SECURITY-2"}}, VulnerableAfter: []plan.WarningRef{{ID: "SECURITY-2"}}}}},
		Rehearsal: r}
}

func TestNextSummaryGo(t *testing.T) {
	st := coreStep(&dryrun.Result{Core: "2.555.3", Plugins: 84, Started: true, StartupSeconds: 6.4,
		Home:      &dryrun.HomeResult{Items: 3, Loaded: 3},
		Pipelines: &dryrun.PipelineResult{PipelineCopy: dryrun.PipelineCopy{Jobs: 3}, Checked: 3, Done: true}})
	files := []File{{"report", "next.md"}, {"runbook", "runbook.md"}}
	out := summaryOf(t, st, files, false)
	want := "\n [GO]  Jenkins 2.541.3 → 2.555.3\n\n" +
		"  step        core to the next LTS release, with 2 plugin updates\n" +
		"  rehearsal   started in 6s offline; 84 of 84 plugins loaded\n" +
		"  jobs        3 of 3 came back\n" +
		"  pipelines   3 checked: all compile, every step exists\n" +
		"  java        2.555.3 runs on Java 21 or 25; switch from Java 17 first\n" +
		"  security    fixes the published warnings of 1 installed plugin\n" +
		"  behind      newest LTS is 2.580.3, 3 lines ahead\n\n" +
		"  report      next.md\n" +
		"  runbook     runbook.md\n\n"
	if out != want {
		t.Errorf("summary:\n%s\nwant:\n%s", out, want)
	}

	// On a terminal: the same words, with colour.
	c := summaryOf(t, st, files, true)
	contains(t, c, "\x1b[1;7;32m GO \x1b[0m", "\x1b[1mJenkins 2.541.3 → 2.555.3\x1b[0m", "\x1b[2mrehearsal \x1b[0m  \x1b[32mstarted in 6s", "\x1b[33m2.555.3 runs on Java 21 or 25")
	if plainText := ansi.ReplaceAllString(c, ""); plainText != strings.Replace(want, "[GO]", " GO ", 1) {
		t.Errorf("colour changes the words:\n%s", plainText)
	}
}

func TestNextSummaryProblems(t *testing.T) {
	for _, c := range []struct {
		r    *dryrun.Result
		want []string
	}{
		{&dryrun.Result{Core: "2.555.3", Started: false, Reason: "timed out"}, []string{"[NO GO]", "rehearsal   Jenkins 2.555.3 did not start: timed out"}},
		{&dryrun.Result{Core: "2.555.3", Plugins: 10, Started: true, StartupSeconds: 9, Failed: []dryrun.Failure{{Name: "a"}, {Name: "b"}}}, []string{"[NO GO]", "started in 9s offline; 2 of 10 plugins failed to load"}},
		{&dryrun.Result{Core: "2.555.3", Plugins: 10, Started: true, Broken: []dryrun.Failure{{Name: "a"}}}, []string{"1 plugin loaded only in part"}},
		{&dryrun.Result{Core: "2.555.3", Plugins: 10, Started: true, Home: &dryrun.HomeResult{Items: 3, Missing: []dryrun.ConfigProblem{{}}}}, []string{"jobs        1 of 3 did not come back"}},
		{&dryrun.Result{Core: "2.555.3", Plugins: 10, Started: true, Home: &dryrun.HomeResult{Items: 3, Unreadable: []dryrun.ConfigProblem{{}, {}}}}, []string{"all 3 came back, but Jenkins could not read 2 settings"}},
		{&dryrun.Result{Core: "2.555.3", Plugins: 10, Started: true, Pipelines: &dryrun.PipelineResult{PipelineCopy: dryrun.PipelineCopy{Jobs: 4}, Checked: 4, Done: true, Problems: []dryrun.PipelineCheck{{}}}}, []string{"[NO GO]", "pipelines   1 of 4 would break"}},
		{&dryrun.Result{Core: "2.555.3", Plugins: 10, Started: true, Pipelines: &dryrun.PipelineResult{PipelineCopy: dryrun.PipelineCopy{Unbuilt: 3}}}, []string{"[GO]", "pipelines   not checked: no successful build in the build records read"}},
		{&dryrun.Result{Core: "2.555.3", Plugins: 10, Started: true, Pipelines: &dryrun.PipelineResult{PipelineCopy: dryrun.PipelineCopy{Jobs: 2, Unbuilt: 1}, Checked: 2, Done: true}}, []string{"2 checked: all compile, every step exists; 1 with no successful build not checked"}},
		{&dryrun.Result{Core: "2.555.3", Plugins: 10, Started: true, Pipelines: &dryrun.PipelineResult{PipelineCopy: dryrun.PipelineCopy{Jobs: 2}}}, []string{"check did not finish"}},
	} {
		contains(t, summaryOf(t, coreStep(c.r), nil, false), c.want...)
	}
}

func TestNextSummaryOtherSteps(t *testing.T) {
	st := &next.Step{Kind: next.Plugins, From: "2.580.3", To: "2.580.3", LatestLTS: "2.580.3",
		Plan: &plan.Plan{Steps: []plan.Step{{Core: "2.580.3", Changes: []plan.Change{{Name: "git", From: "1", To: "2"}}}}}}
	out := summaryOf(t, st, nil, false)
	contains(t, out, " [NOT REHEARSED]  1 plugin update on Jenkins 2.580.3\n", "step        plugins only; the core stays on 2.580.3", "rehearsal   not run; needs Docker and --home")
	lacks(t, out, "java", "behind")

	out = summaryOf(t, &next.Step{Kind: next.None, From: "2.580.3", To: "2.580.3", LatestLTS: "2.580.3"}, []File{{"report", "r.md"}}, false)
	if out != "\n [UP TO DATE]  Jenkins 2.580.3, the newest LTS release, and every plugin current\n\n  report      r.md\n\n" {
		t.Errorf("up to date: %q", out)
	}
}
