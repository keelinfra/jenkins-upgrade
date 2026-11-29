package check

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/keelinfra/jenkins-upgrade-check/internal/snapshot"
	"github.com/keelinfra/jenkins-upgrade-check/internal/uc"
)

const centerJSON = `{
 "core":{"version":"2.555"}, "generationTimestamp":"2026-11-29T10:00:00Z",
 "plugins":{
  "fixme":{"name":"fixme","version":"3.0","health":90,"releaseTimestamp":"2026-10-01T00:00:00Z"},
  "needscore":{"name":"needscore","version":"5.0","health":95,"releaseTimestamp":"2026-10-01T00:00:00Z"},
  "healthy":{"name":"healthy","title":"Healthy","version":"2.0","health":100,"releaseTimestamp":"2026-11-01T00:00:00Z"},
  "orphan":{"name":"orphan","version":"1.0","labels":["adopt-this-plugin"],"health":80,"releaseTimestamp":"2026-01-01T00:00:00Z"},
  "old":{"name":"old","version":"1.0","health":75,"releaseTimestamp":"2020-01-01T00:00:00Z"},
  "weak":{"name":"weak","version":"1.0","health":40,"releaseTimestamp":"2026-06-01T00:00:00Z"},
  "oldlib":{"name":"oldlib","version":"1.0","labels":["deprecated"],"wiki":"https://plugins.jenkins.io/oldlib","health":30},
  "unusedlib":{"name":"unusedlib","version":"1.0","labels":["deprecated","adopt-this-plugin"],"wiki":"https://plugins.jenkins.io/unusedlib"},
  "user-of-oldlib":{"name":"user-of-oldlib","version":"1.0","health":85,"releaseTimestamp":"2026-05-01T00:00:00Z"},
  "cobertura":{"name":"cobertura","version":"1.17","labels":["deprecated"],"wiki":"https://plugins.jenkins.io/cobertura"},
  "coverage":{"name":"coverage","title":"Coverage","version":"2.0"},
  "extended-choice-parameter":{"name":"extended-choice-parameter","version":"382","health":46}
 },
 "warnings":[
  {"id":"SECURITY-1","message":"XSS","name":"fixme","type":"plugin","url":"https://adv/1","versions":[{"lastVersion":"2.0","pattern":"[12][.].*"}]},
  {"id":"SECURITY-2","message":"CSRF","name":"needscore","type":"plugin","url":"https://adv/2","versions":[{"lastVersion":"4.0","pattern":"[1-4][.].*"}]},
  {"id":"SECURITY-3","message":"SSRF","name":"extended-choice-parameter","type":"plugin","url":"https://adv/3","versions":[{"lastVersion":"382","pattern":".*"}]},
  {"id":"SECURITY-4","message":"RCE","name":"withdrawn-adv","type":"plugin","url":"https://adv/4","versions":[{"lastVersion":"1.0","pattern":".*"}]},
  {"id":"SECURITY-5","message":"Core issue","name":"core","type":"core","url":"https://adv/5","versions":[{"lastVersion":"2.440","pattern":"2[.]4[0-3][0-9]([.].*)?"}]}
 ],
 "deprecations":{"extended-choice-parameter":{"url":"https://github.com/jenkinsci/extended-choice-parameter-plugin#end-of-life"}}
}`

const releasesJSON = `{"plugins":{
 "fixme":{"1.0":{"requiredCore":"2.300"},"3.0":{"requiredCore":"2.400"}},
 "needscore":{"3.0":{"requiredCore":"2.300"},"5.0":{"requiredCore":"2.500"}},
 "healthy":{"1.0":{"requiredCore":"2.300"},"2.0":{"requiredCore":"2.300"}},
 "orphan":{"1.0":{}}, "old":{"1.0":{}}, "weak":{"1.0":{}}, "oldlib":{"1.0":{}}, "unusedlib":{"1.0":{}},
 "user-of-oldlib":{"1.0":{"dependencies":[{"name":"oldlib","version":"1.0"},{"name":"unusedlib","version":"1.0","optional":true}]}},
 "cobertura":{"1.17":{}}, "coverage":{"2.0":{}}, "extended-choice-parameter":{"382":{}}
}}`

func fixture(t *testing.T) (*snapshot.Snapshot, *uc.Releases, *uc.UpdateCenter) {
	t.Helper()
	center, err := uc.ReadUpdateCenter(strings.NewReader(centerJSON))
	if err != nil {
		t.Fatal(err)
	}
	rel, err := uc.ReadReleases(strings.NewReader(releasesJSON))
	if err != nil {
		t.Fatal(err)
	}
	s := &snapshot.Snapshot{Source: "plugins.txt", Core: "2.426.3"}
	for _, p := range []string{"fixme:1.0", "needscore:3.0", "healthy:1.0", "orphan:1.0", "old:1.0", "weak:1.0",
		"oldlib:1.0", "unusedlib:1.0", "user-of-oldlib:1.0", "cobertura:1.17", "extended-choice-parameter:382",
		"windows-slaves:1.8.1", "withdrawn-adv:1.0", "private:1.0"} {
		n, v, _ := strings.Cut(p, ":")
		s.Plugins = append(s.Plugins, snapshot.Plugin{Name: n, Version: v, Enabled: true, Active: true})
	}
	return s, rel, center
}

var now = time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)

func run(t *testing.T) (*Report, map[string]Plugin) {
	t.Helper()
	s, rel, center := fixture(t)
	r, err := Run(s, rel, center, Options{StaleAfter: 2 * 365 * 24 * time.Hour, Now: now})
	if err != nil {
		t.Fatal(err)
	}
	by := map[string]Plugin{}
	for _, p := range r.Plugins {
		by[p.Name] = p
	}
	return r, by
}

func kinds(p Plugin) []string {
	var out []string
	for _, f := range p.Findings {
		out = append(out, f.Kind)
	}
	return out
}

func TestKinds(t *testing.T) {
	_, by := run(t)
	for name, want := range map[string][]string{
		"fixme":                     {Security},
		"needscore":                 {Security},
		"healthy":                   nil,
		"orphan":                    {Adoption},
		"old":                       {Stale},
		"weak":                      {Health},
		"oldlib":                    {Deprecated},
		"unusedlib":                 {Deprecated}, // deprecated wins over adoption
		"user-of-oldlib":            nil,
		"cobertura":                 {Deprecated},
		"extended-choice-parameter": {NoFix, Deprecated}, // and no health finding on top
		"windows-slaves":            {NotDistributed},
		"withdrawn-adv":             {NoFix, NotDistributed},
		"private":                   {Unknown},
	} {
		if got := kinds(by[name]); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: findings %v, want %v", name, got, want)
		}
	}
}

func TestSecurityActions(t *testing.T) {
	_, by := run(t)
	if a := by["fixme"].Findings[0].Action; !strings.Contains(a, "update to 3.0, which Jenkins 2.426.3 can load") {
		t.Errorf("fixme: %q", a)
	}
	if a := by["needscore"].Findings[0].Action; !strings.Contains(a, "fixed in 5.0, which needs Jenkins 2.500") {
		t.Errorf("needscore: %q", a)
	}
	if a := by["withdrawn-adv"].Findings[0].Action; !strings.Contains(a, "deprecated or withdrawn: replace or remove it") {
		t.Errorf("withdrawn-adv: %q", a)
	}
	if by["fixme"].Update != "3.0" || by["needscore"].Update != "" || by["healthy"].Update != "2.0" {
		t.Errorf("updates: fixme %q needscore %q healthy %q", by["fixme"].Update, by["needscore"].Update, by["healthy"].Update)
	}
}

func TestMoveOff(t *testing.T) {
	_, by := run(t)
	cob := by["cobertura"].Findings[0]
	if !reflect.DeepEqual(cob.Replace, []string{"coverage"}) || !strings.Contains(cob.Action, "move to Coverage (coverage), then remove it.") || !strings.HasPrefix(cob.Source, "https://github.com/jenkinsci/cobertura-plugin") {
		t.Errorf("cobertura: %+v", cob)
	}
	ws := by["windows-slaves"].Findings[0]
	if !strings.Contains(ws.Action, "ssh-slaves or windows-cloud") {
		t.Errorf("windows-slaves: %+v", ws)
	}
	if a := by["oldlib"].Findings[0].Action; a != "still needed by user-of-oldlib; it can go once they do" {
		t.Errorf("oldlib: %q", a)
	}
	if !reflect.DeepEqual(by["oldlib"].RequiredBy, []string{"user-of-oldlib"}) || by["unusedlib"].RequiredBy != nil {
		t.Errorf("an optional dependency does not keep a plugin: oldlib %v, unusedlib %v", by["oldlib"].RequiredBy, by["unusedlib"].RequiredBy)
	}
	if a := by["unusedlib"].Findings[0].Action; !strings.HasPrefix(a, "no installed plugin needs it") {
		t.Errorf("unusedlib: %q", a)
	}
	if f := by["extended-choice-parameter"].Findings[1]; f.URL != "https://github.com/jenkinsci/extended-choice-parameter-plugin#end-of-life" || len(f.Replace) != 4 || !strings.Contains(f.Action, "move to one of") {
		t.Errorf("extended-choice-parameter: %+v", f)
	}
}

func TestOrderAndSummary(t *testing.T) {
	r, by := run(t)
	if r.Plugins[0].Name != "extended-choice-parameter" || r.Plugins[1].Name != "withdrawn-adv" {
		t.Errorf("no-fix plugins come first, got %s, %s", r.Plugins[0].Name, r.Plugins[1].Name)
	}
	if r.Plugins[len(r.Plugins)-1].Findings != nil {
		t.Errorf("plugins without findings come last, got %s", r.Plugins[len(r.Plugins)-1].Name)
	}
	want := map[string]int{Security: 2, NoFix: 2, NotDistributed: 2, Deprecated: 4, Unknown: 1, Adoption: 1, Stale: 1, Health: 1}
	if !reflect.DeepEqual(r.Summary.Kinds, want) || r.Summary.Plugins != 14 || r.Summary.Updates != 2 {
		t.Errorf("summary %+v", r.Summary)
	}
	if len(r.CoreWarnings) != 1 || r.UpdateCenter != "2026-11-29T10:00:00Z" {
		t.Errorf("core warnings %v, update center %q", r.CoreWarnings, r.UpdateCenter)
	}
	if by["old"].LastRelease != "2020-01-01" || *by["weak"].Health != 40 {
		t.Errorf("old %+v weak %+v", by["old"], by["weak"])
	}
	if f := by["old"].Findings[0]; f.Detail != "no release since 2020-01-01 (7 years ago)" {
		t.Errorf("stale detail %q", f.Detail)
	}
}

func TestStaleOff(t *testing.T) {
	s, rel, center := fixture(t)
	r, err := Run(s, rel, center, Options{Now: now})
	if err != nil {
		t.Fatal(err)
	}
	if r.Summary.Kinds[Stale] != 0 {
		t.Error("StaleAfter 0 turns the stale check off")
	}
}

func TestFailing(t *testing.T) {
	r, _ := run(t)
	for _, c := range []struct {
		kinds []string
		want  string
	}{
		{nil, ""},
		{[]string{NoFix}, "extended-choice-parameter,withdrawn-adv"},
		{[]string{Security}, "Jenkins core 2.426.3,extended-choice-parameter,withdrawn-adv,fixme,needscore"},
		{[]string{Adoption, Health}, "orphan,weak"},
	} {
		if got := strings.Join(r.Failing(c.kinds), ","); got != c.want {
			t.Errorf("Failing(%v) = %q, want %q", c.kinds, got, c.want)
		}
	}
	if n := len(r.Failing([]string{"any"})); n != 13 {
		t.Errorf("any: %d, want the core and every plugin with a finding (13)", n)
	}
}

func TestParseKinds(t *testing.T) {
	if k, err := ParseKinds(""); err != nil || k != nil {
		t.Errorf("empty: %v %v", k, err)
	}
	if k, err := ParseKinds("security, deprecated"); err != nil || !reflect.DeepEqual(k, []string{"security", "deprecated"}) {
		t.Errorf("list: %v %v", k, err)
	}
	if _, err := ParseKinds("security,vulnerable"); err == nil || !strings.Contains(err.Error(), `"vulnerable"`) {
		t.Errorf("unknown kind: %v", err)
	}
}

func TestNeedsCore(t *testing.T) {
	s, rel, center := fixture(t)
	s.Core = ""
	if _, err := Run(s, rel, center, Options{}); err == nil {
		t.Error("a snapshot without a core is an error")
	}
}
