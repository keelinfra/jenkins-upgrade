package next

import (
	"os"
	"testing"

	"github.com/keelinfra/jenkins-upgrade/internal/dryrun"
	"github.com/keelinfra/jenkins-upgrade/internal/snapshot"
	"github.com/keelinfra/jenkins-upgrade/internal/uc"
)

var lts = []string{"2.440.1", "2.440.3", "2.452.4", "2.462.1", "2.462.3", "2.479.1", "2.479.3"}

func TestTarget(t *testing.T) {
	for core, want := range map[string]string{
		"2.440.1": "2.440.3", // newest of its own line first
		"2.440.3": "2.452.4", // then the next line, never two at once
		"2.452.4": "2.462.3", // the newest release of the next line
		"2.462.3": "2.479.3",
		"2.479.3": "",        // nothing newer
		"2.462":   "2.462.3", // a weekly that has become an LTS line
		"2.470":   "2.479.3", // a weekly between lines
		"2.400.1": "2.440.3", // older than any listed line
	} {
		if got := Target(core, lts); got != want {
			t.Errorf("Target(%s) = %q, want %q", core, got, want)
		}
	}
}

func TestBehind(t *testing.T) {
	for core, want := range map[string]int{"2.440.1": 3, "2.452.4": 2, "2.479.1": 0, "2.479.3": 0} {
		latest, n := Behind(core, lts)
		if latest != "2.479.3" || n != want {
			t.Errorf("Behind(%s) = %s, %d; want 2.479.3, %d", core, latest, n, want)
		}
	}
}

func fixtures(t *testing.T) (*uc.Releases, *uc.UpdateCenter) {
	t.Helper()
	f, err := os.Open("../plan/testdata/plugin-versions.json")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rel, err := uc.ReadReleases(f)
	if err != nil {
		t.Fatal(err)
	}
	g, err := os.Open("../plan/testdata/update-center.actual.json")
	if err != nil {
		t.Fatal(err)
	}
	defer g.Close()
	center, err := uc.ReadUpdateCenter(g)
	if err != nil {
		t.Fatal(err)
	}
	return rel, center
}

func snap(core string, plugins ...string) *snapshot.Snapshot {
	s := &snapshot.Snapshot{Core: core}
	for i := 0; i+1 < len(plugins); i += 2 {
		s.Plugins = append(s.Plugins, snapshot.Plugin{Name: plugins[i], Version: plugins[i+1], Enabled: true, Active: true})
	}
	return s
}

func TestPickPluginsFirst(t *testing.T) {
	rel, center := fixtures(t)
	st, err := Pick(snap("2.440.3", "workflow-cps", "2.90", "script-security", "1.75"), rel, center, lts)
	if err != nil {
		t.Fatal(err)
	}
	if st.Kind != Plugins || st.To != "2.440.3" || !st.Plan.PluginsOnly() || len(st.Plan.Steps[0].Changes) == 0 {
		t.Fatalf("got %+v", st)
	}
	if st.LinesBehind != 3 || st.LatestLTS != "2.479.3" {
		t.Errorf("behind: %s %d", st.LatestLTS, st.LinesBehind)
	}
	if st.Verdict() != NotTested {
		t.Errorf("verdict %s", st.Verdict())
	}
}

func TestPickCoreWhenPluginsAreCurrent(t *testing.T) {
	rel, center := fixtures(t)
	st, err := Pick(snap("2.440.3", "workflow-cps", "3800.v1", "script-security", "1300.v1", "workflow-api", "1200.v1"), rel, center, lts)
	if err != nil {
		t.Fatal(err)
	}
	if st.Kind != Core || st.From != "2.440.3" || st.To != "2.452.4" || st.Plan.PluginsOnly() || st.Plan.To != "2.452.4" {
		t.Fatalf("got %+v", st)
	}
}

func TestPickNothingToDo(t *testing.T) {
	rel, center := fixtures(t)
	st, err := Pick(snap("2.479.3", "workflow-cps", "4000.v1", "script-security", "1350.v1", "workflow-api", "1300.v1"), rel, center, lts)
	if err != nil {
		t.Fatal(err)
	}
	if st.Kind != None || st.Plan != nil || st.Verdict() != NothingToDo {
		t.Fatalf("got %+v", st)
	}
}

func TestPickNeedsCore(t *testing.T) {
	rel, center := fixtures(t)
	if _, err := Pick(snap(""), rel, center, lts); err == nil {
		t.Fatal("no error for a snapshot without a core")
	}
}

func TestVerdict(t *testing.T) {
	clean := &dryrun.Result{Started: true}
	failed := &dryrun.Result{Started: false}
	for _, c := range []struct {
		st   Step
		want Verdict
	}{
		{Step{Kind: None}, NothingToDo},
		{Step{Kind: Core}, NotTested},
		{Step{Kind: Core, Rehearsal: clean}, Go},
		{Step{Kind: Plugins, Rehearsal: failed}, NoGo},
	} {
		if got := c.st.Verdict(); got != c.want {
			t.Errorf("%+v: %s, want %s", c.st, got, c.want)
		}
	}
}
