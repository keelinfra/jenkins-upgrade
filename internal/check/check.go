// Package check looks at the plugins a controller runs today, without an
// upgrade: what has a security warning and how to fix it, what is
// deprecated or no longer distributed and what replaces it, and what is
// still distributed but unmaintained, long without a release or low on the
// plugin health score.
//
// Jenkins shows most of this on its installed plugins page, one plugin at a
// time and only on a running controller (and the health score only since
// 2.516). This puts it in one report that works from a plugin list, says
// what to do about each plugin, and can fail a CI job.
package check

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/keelinfra/jenkins-upgrade-check/internal/plan"
	"github.com/keelinfra/jenkins-upgrade-check/internal/snapshot"
	"github.com/keelinfra/jenkins-upgrade-check/internal/uc"
	"github.com/keelinfra/jenkins-upgrade-check/internal/version"
	"github.com/keelinfra/jenkins-upgrade-check/internal/words"
	"github.com/keelinfra/jenkins-upgrade-check/replacements"
)

// Kinds of finding. --fail-on takes these names.
const (
	NoFix          = "no-fix" // a security warning no release fixes
	Security       = "security"
	NotDistributed = "not-distributed"
	Deprecated     = "deprecated"
	Unknown        = "unknown"
	Adoption       = "adoption"
	Stale          = "stale"
	Health         = "health"
)

// Kinds lists every kind, most urgent first.
var Kinds = []string{NoFix, Security, NotDistributed, Deprecated, Unknown, Adoption, Stale, Health}

// LowHealth is the score at and below which Jenkins draws the health score
// in red (PluginWrapper.getHealthScoreClassForScore).
const LowHealth = 60

// AdoptURL explains what "up for adoption" means.
const AdoptURL = "https://www.jenkins.io/doc/developer/plugin-governance/adopt-a-plugin/"

// Options tune what counts as a finding.
type Options struct {
	// StaleAfter is how long without a release makes a plugin stale; 0
	// turns the check off.
	StaleAfter time.Duration
	// Now is the time the report is made at (default: time.Now).
	Now time.Time
	// Replacements says what replaces deprecated plugins (default: the
	// built-in table).
	Replacements *replacements.Table
}

// Report is the check of one controller.
type Report struct {
	Tool         string            `json:"tool"`
	ToolVersion  string            `json:"toolVersion"`
	GeneratedAt  time.Time         `json:"generatedAt"`
	Source       string            `json:"source"`
	Core         string            `json:"core"`
	UpdateCenter string            `json:"updateCenter,omitempty"`
	StaleYears   float64           `json:"staleYears,omitempty"`
	CoreWarnings []plan.WarningRef `json:"coreWarnings,omitempty"`
	Plugins      []Plugin          `json:"plugins"`
	Summary      Summary           `json:"summary"`
}

// Plugin is one installed plugin.
type Plugin struct {
	Name     string `json:"name"`
	Title    string `json:"title,omitempty"`
	Version  string `json:"version"`
	Disabled bool   `json:"disabled,omitempty"`
	// Update is the newest release the running core can load, when it is
	// newer than Version.
	Update string `json:"update,omitempty"`
	// LastRelease is the day the plugin's newest release came out.
	LastRelease string `json:"lastRelease,omitempty"`
	Health      *int   `json:"health,omitempty"`
	// RequiredBy are the installed plugins that cannot load without it.
	RequiredBy []string  `json:"requiredBy,omitempty"`
	Findings   []Finding `json:"findings,omitempty"`
}

// Finding is one thing wrong with a plugin and what to do about it.
type Finding struct {
	Kind     string            `json:"kind"`
	Detail   string            `json:"detail"`
	URL      string            `json:"url,omitempty"`
	Action   string            `json:"action,omitempty"`
	Warnings []plan.WarningRef `json:"warnings,omitempty"`
	// Replace names the plugins to move to; Source is where that comes from.
	Replace []string `json:"replace,omitempty"`
	Source  string   `json:"source,omitempty"`
}

// Has reports whether the plugin has a finding of the kind.
func (p Plugin) Has(kind string) bool {
	for _, f := range p.Findings {
		if f.Kind == kind {
			return true
		}
	}
	return false
}

// Summary counts plugins, each once per kind.
type Summary struct {
	Plugins int            `json:"plugins"`
	Updates int            `json:"updates"`
	Kinds   map[string]int `json:"kinds"`
}

// Run checks the controller in the snapshot.
func Run(s *snapshot.Snapshot, rel *uc.Releases, center *uc.UpdateCenter, o Options) (*Report, error) {
	if s.Core == "" {
		return nil, fmt.Errorf("the snapshot does not say which Jenkins version it is; pass --core")
	}
	if center == nil || rel == nil {
		return nil, fmt.Errorf("the check needs the update center data")
	}
	if o.Now.IsZero() {
		o.Now = time.Now()
	}
	if o.Replacements == nil {
		o.Replacements = replacements.Builtin()
	}
	r := &Report{
		GeneratedAt:  o.Now.UTC(),
		Source:       s.Source,
		Core:         s.Core,
		UpdateCenter: center.GenerationTimestamp,
		CoreWarnings: warningRefs(center.WarningsFor("core", "core", s.Core)),
	}
	if o.StaleAfter > 0 {
		r.StaleYears = o.StaleAfter.Hours() / 24 / 365
	}
	requiredBy := dependents(s, rel)
	for _, ip := range s.Plugins {
		p := Plugin{Name: ip.Name, Version: ip.Version, Disabled: !ip.Enabled, RequiredBy: requiredBy[ip.Name]}
		cp, distributed := center.Plugins[ip.Name]
		if distributed {
			p.Title = cp.Title
			p.Health = cp.Health
		}
		if u := rel.LatestFor(ip.Name, s.Core); u != nil && newer(u.Version, ip.Version) {
			p.Update = u.Version
		}
		last := lastRelease(cp, rel.Latest(ip.Name))
		if !last.IsZero() {
			p.LastRelease = last.Format("2006-01-02")
		}

		if ws := center.WarningsFor("plugin", ip.Name, ip.Version); len(ws) > 0 {
			p.Findings = append(p.Findings, securityFinding(ip, ws, rel, s.Core))
		}
		// The update center drops a withdrawn plugin from both files, so a
		// plugin it does not list was either withdrawn or built privately.
		// An advisory or a replacement entry says it was the former.
		withdrawn := rel.Known(ip.Name) || advised(center, ip.Name) || o.Replacements.Lookup(ip.Name) != nil
		switch {
		case !distributed && !withdrawn:
			p.Findings = append(p.Findings, Finding{Kind: Unknown,
				Detail: "not listed by the update center: withdrawn from distribution, or a private build",
				Action: "if it came from the update center, it was withdrawn: find a replacement or remove it; if you build it yourself, nothing here can check it"})
		case !distributed:
			f := Finding{Kind: NotDistributed, Detail: "withdrawn: the update center no longer distributes it"}
			f.URL, _ = center.Deprecated(ip.Name)
			moveOff(&f, ip.Name, p.RequiredBy, o.Replacements, center)
			p.Findings = append(p.Findings, f)
		default:
			if url, dep := center.Deprecated(ip.Name); dep {
				f := Finding{Kind: Deprecated, Detail: "deprecated", URL: url}
				moveOff(&f, ip.Name, p.RequiredBy, o.Replacements, center)
				p.Findings = append(p.Findings, f)
			}
		}
		gone := p.Has(Deprecated) || p.Has(NotDistributed)
		if gone {
			for i := range p.Findings {
				if p.Findings[i].Kind == NoFix {
					p.Findings[i].Action = "no release fixes it, and the plugin is deprecated or withdrawn: replace or remove it"
				}
			}
		}
		if !gone && center.UpForAdoption(ip.Name) {
			p.Findings = append(p.Findings, Finding{Kind: Adoption, URL: AdoptURL,
				Detail: "up for adoption: it has no active maintainer"})
		}
		if !gone && o.StaleAfter > 0 && !last.IsZero() && o.Now.Sub(last) > o.StaleAfter {
			p.Findings = append(p.Findings, Finding{Kind: Stale,
				Detail: fmt.Sprintf("no release since %s (%s)", last.Format("2006-01-02"), ago(o.Now.Sub(last)))})
		}
		if !gone && p.Health != nil && *p.Health <= LowHealth {
			p.Findings = append(p.Findings, Finding{Kind: Health, URL: "https://plugins.jenkins.io/" + ip.Name + "/healthscore/",
				Detail: fmt.Sprintf("health score %d of 100", *p.Health)})
		}
		r.Plugins = append(r.Plugins, p)
	}
	sort.SliceStable(r.Plugins, func(i, j int) bool {
		a, b := rank(r.Plugins[i]), rank(r.Plugins[j])
		if a != b {
			return a < b
		}
		return r.Plugins[i].Name < r.Plugins[j].Name
	})
	r.summarize()
	return r, nil
}

// securityFinding says which advisories affect the installed version and
// the first way out: an update the core can load, one that needs a newer
// core, or none.
func securityFinding(ip snapshot.Plugin, ws []uc.Warning, rel *uc.Releases, core string) Finding {
	f := Finding{Kind: Security, Warnings: warningRefs(ws)}
	f.Detail = words.Count(len(ws), "security warning")
	// A release fixes them when none of these warnings affects it.
	fixedBy := func(r *uc.Release) bool {
		if r == nil || !newer(r.Version, ip.Version) {
			return false
		}
		for _, w := range ws {
			if w.Affects(r.Version) {
				return false
			}
		}
		return true
	}
	switch here, newest := rel.LatestFor(ip.Name, core), rel.Latest(ip.Name); {
	case fixedBy(here):
		f.Action = fmt.Sprintf("update to %s, which Jenkins %s can load", here.Version, core)
	case fixedBy(newest):
		f.Action = fmt.Sprintf("fixed in %s, which needs Jenkins %s or newer: plan the core upgrade with `jenkins-upgrade-check plan`", newest.Version, newest.RequiredCore)
	default:
		f.Kind = NoFix
		f.Detail += ", no fixed release"
		f.Action = "no release fixes it: replace or remove the plugin, or follow the advisory's workaround"
	}
	return f
}

// moveOff fills in what to do about a deprecated or withdrawn plugin. With
// a replacement entry, the action is the entry's; the report says which
// other plugins still need it (Plugin.RequiredBy).
func moveOff(f *Finding, name string, requiredBy []string, t *replacements.Table, center *uc.UpdateCenter) {
	e := t.Lookup(name)
	if e == nil {
		if len(requiredBy) > 0 {
			f.Action = "still needed by " + strings.Join(requiredBy, ", ") + "; it can go once they do"
		} else {
			f.Action = "no installed plugin needs it: remove it if no job uses it"
		}
		return
	}
	f.Source = e.Source
	f.Action = "remove it."
	if e.Action == replacements.Replace {
		f.Replace = e.With
		var to []string
		for _, w := range e.With {
			if cp, ok := center.Plugins[w]; ok && cp.Title != "" && cp.Title != w {
				to = append(to, fmt.Sprintf("%s (%s)", cp.Title, w))
			} else {
				to = append(to, w)
			}
		}
		f.Action = "move to " + orList(to) + ", then remove it."
	}
	if e.Note != "" {
		f.Action += " " + e.Note
	}
}

// orList joins "a", "a or b", "one of a, b or c".
func orList(xs []string) string {
	switch len(xs) {
	case 0:
		return ""
	case 1:
		return xs[0]
	case 2:
		return xs[0] + " or " + xs[1]
	}
	return "one of " + strings.Join(xs[:len(xs)-1], ", ") + " or " + xs[len(xs)-1]
}

// advised reports whether the update center has ever published a security
// warning for the plugin.
func advised(center *uc.UpdateCenter, name string) bool {
	for _, w := range center.Warnings {
		if w.Type == "plugin" && w.Name == name {
			return true
		}
	}
	return false
}

// dependents maps each installed plugin to the installed plugins that need
// it, from the dependencies the installed versions declare.
func dependents(s *snapshot.Snapshot, rel *uc.Releases) map[string][]string {
	installed := map[string]bool{}
	for _, p := range s.Plugins {
		installed[p.Name] = true
	}
	out := map[string][]string{}
	for _, p := range s.Plugins {
		deps := p.Dependencies
		if len(deps) == 0 {
			if r := rel.Get(p.Name, p.Version); r != nil {
				deps = r.Dependencies
			}
		}
		for _, d := range deps {
			if !d.Optional && installed[d.Name] && d.Name != p.Name {
				out[d.Name] = append(out[d.Name], p.Name)
			}
		}
	}
	for k := range out {
		sort.Strings(out[k])
	}
	return out
}

func lastRelease(cp uc.Plugin, latest *uc.Release) time.Time {
	for _, ts := range []string{cp.ReleaseTimestamp, releaseTS(latest)} {
		if ts == "" {
			continue
		}
		if t, err := time.Parse(time.RFC3339, ts); err == nil {
			return t
		}
	}
	return time.Time{}
}

func releaseTS(r *uc.Release) string {
	if r == nil {
		return ""
	}
	return r.ReleaseTimestamp
}

func ago(d time.Duration) string {
	years := d.Hours() / 24 / 365
	if years >= 1.95 {
		return fmt.Sprintf("%.0f years ago", years)
	}
	return fmt.Sprintf("%.0f months ago", d.Hours()/24/30.4)
}

func rank(p Plugin) int {
	best := len(Kinds)
	for _, f := range p.Findings {
		for i, k := range Kinds {
			if f.Kind == k && i < best {
				best = i
			}
		}
	}
	return best
}

func (r *Report) summarize() {
	s := Summary{Plugins: len(r.Plugins), Kinds: map[string]int{}}
	for _, p := range r.Plugins {
		if p.Update != "" {
			s.Updates++
		}
		seen := map[string]bool{}
		for _, f := range p.Findings {
			if !seen[f.Kind] {
				s.Kinds[f.Kind]++
				seen[f.Kind] = true
			}
		}
	}
	r.Summary = s
}

// Failing returns the plugins with a finding of one of the kinds; "any"
// matches every kind, and "security" includes "no-fix". A security warning
// on the running core counts as "security".
func (r *Report) Failing(kinds []string) (names []string) {
	want := map[string]bool{}
	for _, k := range kinds {
		switch k {
		case "any":
			for _, all := range Kinds {
				want[all] = true
			}
		case Security:
			want[Security], want[NoFix] = true, true
		default:
			want[k] = true
		}
	}
	if want[Security] && len(r.CoreWarnings) > 0 {
		names = append(names, "Jenkins core "+r.Core)
	}
	for _, p := range r.Plugins {
		for _, f := range p.Findings {
			if want[f.Kind] {
				names = append(names, p.Name)
				break
			}
		}
	}
	return names
}

// ParseKinds checks a --fail-on value.
func ParseKinds(s string) ([]string, error) {
	if strings.TrimSpace(s) == "" || s == "none" {
		return nil, nil
	}
	var out []string
	for _, k := range strings.Split(s, ",") {
		k = strings.TrimSpace(k)
		ok := k == "any"
		for _, known := range Kinds {
			ok = ok || k == known
		}
		if !ok {
			return nil, fmt.Errorf("--fail-on: %q is not one of any, %s", k, strings.Join(Kinds, ", "))
		}
		out = append(out, k)
	}
	return out, nil
}

func warningRefs(ws []uc.Warning) []plan.WarningRef {
	var out []plan.WarningRef
	for _, w := range ws {
		out = append(out, plan.WarningRef{ID: w.ID, Message: w.Message, URL: w.URL})
	}
	return out
}

// newer reports whether release a is newer than the installed b.
func newer(a, b string) bool {
	return b != "" && version.Less(b, a)
}
