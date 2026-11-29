package report

import (
	"fmt"
	"io"
	"strings"

	"github.com/keelinfra/jenkins-upgrade-check/internal/check"
	"github.com/keelinfra/jenkins-upgrade-check/internal/words"
)

// ReplacementsURL is the replacement list as published.
const ReplacementsURL = "https://github.com/keelinfra/jenkins-upgrade-check/blob/main/replacements/replacements.json"

// Check writes the plugin check as Markdown.
func Check(w io.Writer, r *check.Report, replacements int) error {
	b := &strings.Builder{}
	k := r.Summary.Kinds
	fmt.Fprintf(b, "# Jenkins plugin check: %s\n\n", r.Core)
	fmt.Fprintf(b, "Source: %s · generated %s by %s %s\n\n", r.Source, r.GeneratedAt.Format("2006-01-02 15:04 MST"), r.Tool, r.ToolVersion)

	var flags []string
	if n := k[check.Security] + k[check.NoFix]; n > 0 {
		s := fmt.Sprintf("%d with security warnings", n)
		if k[check.NoFix] > 0 {
			s += fmt.Sprintf(" (%d with no fixed release)", k[check.NoFix])
		}
		flags = append(flags, s)
	}
	for _, f := range []struct{ kind, text string }{
		{check.NotDistributed, "no longer distributed"},
		{check.Deprecated, "deprecated"},
		{check.Unknown, "not from the update center"},
		{check.Adoption, "up for adoption"},
		{check.Stale, fmt.Sprintf("without a release in %s", years(r.StaleYears))},
		{check.Health, "with a low health score"},
	} {
		if k[f.kind] > 0 {
			flags = append(flags, fmt.Sprintf("%d %s", k[f.kind], f.text))
		}
	}
	fmt.Fprintf(b, "**%s**", words.Count(r.Summary.Plugins, "plugin"))
	if len(flags) == 0 {
		b.WriteString(": nothing the update center knows of is wrong")
	} else {
		b.WriteString(": " + strings.Join(flags, ", "))
	}
	if r.Summary.Updates > 0 {
		fmt.Fprintf(b, ". %s %s an update Jenkins %s can load", words.Count(r.Summary.Updates, "plugin"), words.Verb(r.Summary.Updates, "has", "have"), r.Core)
	}
	b.WriteString(".\n\n")

	if len(r.CoreWarnings) > 0 {
		b.WriteString("## Security warnings for the running core\n\n")
		for _, w := range r.CoreWarnings {
			fmt.Fprintf(b, "- [%s](%s): %s\n", w.ID, w.URL, w.Message)
		}
		b.WriteString("\nOnly a core upgrade fixes these: `jenkins-upgrade-check plan` works out the path.\n\n")
	}

	section := func(title, intro string, kinds []string, why bool) {
		var rows []string
		for _, p := range r.Plugins {
			for _, f := range p.Findings {
				if !in(f.Kind, kinds) {
					continue
				}
				name := p.Name
				if p.Disabled {
					name += " (disabled)"
				}
				row := fmt.Sprintf("| %s | %s | %s |", name, p.Version, cell(findingWhy(f)))
				if why {
					row += " " + cell(dash(findingAction(f, ""))) + " |"
				}
				rows = append(rows, row)
			}
		}
		if len(rows) == 0 {
			return
		}
		fmt.Fprintf(b, "## %s\n\n%s\n\n", title, intro)
		if why {
			b.WriteString("| Plugin | Installed | Why | What to do |\n|---|---|---|---|\n")
		} else {
			b.WriteString("| Plugin | Installed | Why |\n|---|---|---|\n")
		}
		b.WriteString(strings.Join(rows, "\n") + "\n\n")
	}
	section("Fix first", "Published security advisories affect the installed version.",
		[]string{check.NoFix, check.Security}, true)
	replaceSection(b, r)
	section("Keep an eye on", "These work today, but fixes may be slow to come or not come at all.",
		[]string{check.Adoption, check.Stale, check.Health}, false)

	b.WriteString("<details><summary>Every plugin</summary>\n\n| Plugin | Installed | Update | Health | Last release |\n|---|---|---|---|---|\n")
	for _, p := range r.Plugins {
		health := "–"
		if p.Health != nil {
			health = fmt.Sprint(*p.Health)
		}
		fmt.Fprintf(b, "| %s | %s | %s | %s | %s |\n", p.Name, p.Version, dash(p.Update), health, dash(p.LastRelease))
	}
	b.WriteString("\n</details>\n\n---\n")
	uc := "the Jenkins update center"
	if r.UpdateCenter != "" {
		uc += " (generated " + r.UpdateCenter + ")"
	}
	fmt.Fprintf(b, "Data: %s and the [replacement list](%s) (%s, each with its source). ", uc, ReplacementsURL, words.Count(replacements, "plugin"))
	b.WriteString("Health scores are from plugin-health.jenkins.io. To upgrade the core, start with `jenkins-upgrade-check plan`.\n")
	_, err := io.WriteString(w, b.String())
	return err
}

// moveOffRow is one row of "Replace or remove": a plugin, or a family of
// plugins that share a replacement entry (Blue Ocean is twenty-one).
type moveOffRow struct {
	members []check.Plugin
	finding check.Finding
}

func replaceSection(b *strings.Builder, r *check.Report) {
	kinds := []string{check.NotDistributed, check.Deprecated, check.Unknown}
	var rows []*moveOffRow
	bySource := map[string]*moveOffRow{}
	for _, p := range r.Plugins {
		for _, f := range p.Findings {
			if !in(f.Kind, kinds) {
				continue
			}
			key := f.Kind + " " + f.Source
			if row := bySource[key]; f.Source != "" && row != nil {
				row.members = append(row.members, p)
				continue
			}
			row := &moveOffRow{members: []check.Plugin{p}, finding: f}
			rows = append(rows, row)
			if f.Source != "" {
				bySource[key] = row
			}
		}
	}
	if len(rows) == 0 {
		return
	}
	b.WriteString("## Replace or remove\n\nThe Jenkins project no longer distributes or maintains these. What replaces each comes from its own documentation, linked.\n\n")
	b.WriteString("| Plugin | Installed | Why | What to do |\n|---|---|---|---|\n")
	for _, row := range rows {
		group := map[string]bool{}
		for _, m := range row.members {
			group[m.Name] = true
		}
		// Roots are the members no other member needs: what to uninstall.
		var roots, parts, needed []string
		seen := map[string]bool{}
		version := row.members[0].Version
		for _, m := range row.members {
			root := true
			for _, by := range m.RequiredBy {
				if group[by] {
					root = false
				} else if !seen[by] {
					seen[by] = true
					needed = append(needed, by)
				}
			}
			name := m.Name
			if m.Disabled {
				name += " (disabled)"
			}
			if root {
				roots = append(roots, name)
			} else {
				parts = append(parts, name)
			}
			if m.Version != version {
				version = ""
			}
		}
		if len(roots) == 0 { // a dependency cycle: name them all
			roots, parts = append(roots, parts...), nil
		}
		names := strings.Join(roots, ", ")
		if len(parts) > 0 {
			names += ", with " + list(parts, 3)
		}
		installed := version
		if len(row.members) > 1 && version == "" {
			installed = "several"
		}
		extra := ""
		if len(needed) > 0 && row.finding.Source != "" {
			extra = "Still needed by " + strings.Join(needed, ", ") + "."
		}
		action := findingAction(row.finding, extra)
		fmt.Fprintf(b, "| %s | %s | %s | %s |\n", cell(names), installed, cell(findingWhy(row.finding)), cell(dash(action)))
	}
	b.WriteString("\n")
}

func findingWhy(f check.Finding) string {
	var parts []string
	switch {
	case len(f.Warnings) > 0:
		for _, w := range f.Warnings {
			parts = append(parts, fmt.Sprintf("[%s](%s) %s", w.ID, w.URL, w.Message))
		}
		if f.Kind == check.NoFix {
			parts = append(parts, "**no fixed release**")
		}
		return strings.Join(parts, "<br>")
	case f.URL != "":
		return fmt.Sprintf("[%s](%s)", f.Detail, f.URL)
	}
	return f.Detail
}

func findingAction(f check.Finding, extra string) string {
	a := f.Action
	if a == "" {
		return ""
	}
	a = strings.ToUpper(a[:1]) + a[1:]
	if extra != "" {
		a += " " + extra
	}
	if f.Source != "" {
		a += fmt.Sprintf(" ([source](%s))", f.Source)
	}
	return a
}

func in(s string, xs []string) bool {
	for _, x := range xs {
		if x == s {
			return true
		}
	}
	return false
}

func years(y float64) string {
	if y == float64(int(y)) {
		return words.Count(int(y), "year")
	}
	return fmt.Sprintf("%.1f years", y)
}
