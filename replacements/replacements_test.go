package replacements

import (
	"strings"
	"testing"
)

func TestBuiltin(t *testing.T) {
	tab := Builtin()
	if tab.Len() < 40 {
		t.Fatalf("the built-in table covers %d plugins", tab.Len())
	}
	e := tab.Lookup("blueocean-rest")
	if e == nil || e.Action != Replace || e.With[0] != "pipeline-graph-view" {
		t.Errorf("Blue Ocean components share the Blue Ocean entry, got %+v", e)
	}
	if e := tab.Lookup("icon-shim"); e == nil || e.Action != Remove {
		t.Errorf("icon-shim: %+v", e)
	}
	if tab.Lookup("git") != nil {
		t.Error("git is not deprecated")
	}
	for _, e := range tab.Entries {
		for _, w := range e.With {
			if tab.Lookup(w) != nil {
				t.Errorf("%s is replaced by %s, which is itself in the table", e.Plugins[0], w)
			}
		}
	}
}

func TestReadRejects(t *testing.T) {
	for name, in := range map[string]string{
		"no source":   `{"entries":[{"plugins":["a"],"action":"remove"}]}`,
		"bad action":  `{"entries":[{"plugins":["a"],"action":"keep","source":"https://x"}]}`,
		"empty with":  `{"entries":[{"plugins":["a"],"action":"replace","source":"https://x"}]}`,
		"twice":       `{"entries":[{"plugins":["a"],"action":"remove","source":"https://x"},{"plugins":["a"],"action":"remove","source":"https://y"}]}`,
		"no plugins":  `{"entries":[{"action":"remove","source":"https://x"}]}`,
		"not json":    `{`,
		"http source": `{"entries":[{"plugins":["a"],"action":"remove","source":"http://x"}]}`,
	} {
		if _, err := Read(strings.NewReader(in)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestOver(t *testing.T) {
	own, err := Read(strings.NewReader(`{"entries":[{"plugins":["icon-shim","in-house"],"action":"replace","with":["x"],"source":"https://wiki.example/x"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	tab := own.Over(Builtin())
	if e := tab.Lookup("icon-shim"); e.Action != Replace {
		t.Errorf("the team's entry wins, got %+v", e)
	}
	if tab.Lookup("in-house") == nil || tab.Lookup("cobertura") == nil {
		t.Error("both tables are kept")
	}
}
