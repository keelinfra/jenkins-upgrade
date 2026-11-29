package report

import (
	"strings"
	"testing"
	"time"

	"github.com/keelinfra/jenkins-upgrade-check/internal/check"
	"github.com/keelinfra/jenkins-upgrade-check/internal/plan"
)

func TestCheckReport(t *testing.T) {
	bo := check.Finding{Kind: check.Deprecated, Detail: "deprecated", URL: "https://plugins.jenkins.io/blueocean",
		Action: "move to Pipeline Graph View (pipeline-graph-view), then remove it.", Source: "https://github.com/jenkinsci/blueocean-plugin#blue-ocean-status"}
	h := 40
	r := &check.Report{
		Tool: "jenkins-upgrade-check", ToolVersion: "1.0", GeneratedAt: time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC),
		Source: "plugins.txt", Core: "2.426.3", UpdateCenter: "2026-11-29T10:00:00Z", StaleYears: 2,
		CoreWarnings: []plan.WarningRef{{ID: "core-2_444", URL: "https://adv/core", Message: "Jetty"}},
		Plugins: []check.Plugin{
			{Name: "ssh", Version: "158", Findings: []check.Finding{{Kind: check.NoFix, Detail: "2 security warnings, no fixed release",
				Warnings: []plan.WarningRef{{ID: "SECURITY-2093", URL: "https://adv/2093", Message: "CSRF"}}, Action: "no release fixes it: replace or remove the plugin"}}},
			{Name: "git", Version: "5.0", Update: "5.2", Findings: []check.Finding{{Kind: check.Security, Detail: "1 security warning",
				Warnings: []plan.WarningRef{{ID: "SECURITY-9", URL: "https://adv/9", Message: "XSS"}}, Action: "update to 5.2, which Jenkins 2.426.3 can load"}}},
			{Name: "blueocean", Version: "1.27.16", Findings: []check.Finding{bo}},
			{Name: "blueocean-rest", Version: "1.27.16", RequiredBy: []string{"blueocean", "blueocean-display-url"}, Findings: []check.Finding{bo}},
			{Name: "blueocean-web", Version: "1.27.16", RequiredBy: []string{"blueocean"}, Findings: []check.Finding{bo}},
			{Name: "in-house", Version: "2.3", Findings: []check.Finding{{Kind: check.Unknown, Detail: "not listed by the update center"}}},
			{Name: "docker-workflow", Version: "580", Findings: []check.Finding{{Kind: check.Adoption, Detail: "up for adoption", URL: check.AdoptURL}}},
			{Name: "weak", Version: "1.0", Health: &h, Findings: []check.Finding{{Kind: check.Health, Detail: "health score 40 of 100"}}},
			{Name: "blueocean-display-url", Version: "2.4.3", LastRelease: "2025-03-03"},
		},
		Summary: check.Summary{Plugins: 9, Updates: 1, Kinds: map[string]int{check.NoFix: 1, check.Security: 1, check.Deprecated: 3, check.Unknown: 1, check.Adoption: 1, check.Health: 1}},
	}
	var b strings.Builder
	if err := Check(&b, r, 50); err != nil {
		t.Fatal(err)
	}
	out := b.String()
	contains(t, out,
		"# Jenkins plugin check: 2.426.3",
		"**9 plugins**: 2 with security warnings (1 with no fixed release), 3 deprecated, 1 not from the update center, 1 up for adoption, 1 with a low health score. 1 plugin has an update Jenkins 2.426.3 can load.",
		"## Security warnings for the running core",
		"| ssh | 158 | [SECURITY-2093](https://adv/2093) CSRF<br>**no fixed release** | No release fixes it",
		"| git | 5.0 | [SECURITY-9](https://adv/9) XSS | Update to 5.2",
		// One row for the family, named by what to uninstall, with the plugin outside it that still needs a part.
		"| blueocean, with blueocean-rest, blueocean-web | 1.27.16 | [deprecated](https://plugins.jenkins.io/blueocean) | Move to Pipeline Graph View (pipeline-graph-view), then remove it. Still needed by blueocean-display-url. ([source](https://github.com/jenkinsci/blueocean-plugin#blue-ocean-status)) |",
		"| in-house | 2.3 | not listed by the update center | – |",
		"| docker-workflow | 580 | [up for adoption](https://www.jenkins.io/doc/developer/plugin-governance/adopt-a-plugin/) |",
		"| weak | 1.0 | – | 40 | – |",
		"| blueocean-display-url | 2.4.3 | – | – | 2025-03-03 |",
		"(generated 2026-11-29T10:00:00Z) and the [replacement list](https://github.com/keelinfra/jenkins-upgrade-check/blob/main/replacements/replacements.json) (50 plugins, each with its source)",
	)
	if strings.Contains(out, "pricing") {
		t.Error("the check report links no pricing page")
	}
}

func TestCheckReportClean(t *testing.T) {
	r := &check.Report{Core: "2.541.3", Plugins: []check.Plugin{{Name: "git", Version: "5.11.0"}}, Summary: check.Summary{Plugins: 1, Kinds: map[string]int{}}}
	var b strings.Builder
	if err := Check(&b, r, 50); err != nil {
		t.Fatal(err)
	}
	out := b.String()
	contains(t, out, "**1 plugin**: nothing the update center knows of is wrong.")
	for _, no := range []string{"## Fix first", "## Replace or remove", "## Keep an eye on", "running core"} {
		if strings.Contains(out, no) {
			t.Errorf("a clean report has no %q section", no)
		}
	}
}
