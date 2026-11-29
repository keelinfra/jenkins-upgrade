// Package replacements is what to move to when a Jenkins plugin is
// deprecated or no longer distributed.
//
// The update center says that a plugin is deprecated, and links a page;
// it does not say what replaces it. replacements.json does, one entry per
// plugin or family of plugins, each with the source it was taken from.
package replacements

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
)

//go:embed replacements.json
var builtin []byte

// Actions an entry can ask for.
const (
	// Replace: move the jobs to the plugins in With, then remove it.
	Replace = "replace"
	// Remove: nothing replaces it, because nothing needs it any more.
	Remove = "remove"
)

// Entry is what to do about one plugin or a family of plugins.
type Entry struct {
	Plugins []string `json:"plugins"`
	Action  string   `json:"action"`
	With    []string `json:"with,omitempty"`
	Note    string   `json:"note,omitempty"`
	Source  string   `json:"source"`
}

// Table finds the entry for a plugin.
type Table struct {
	Entries []Entry `json:"entries"`
	by      map[string]*Entry
}

// Builtin is the table that ships with the tool.
func Builtin() *Table {
	t, err := Read(strings.NewReader(string(builtin)))
	if err != nil {
		panic(err) // the embedded file is checked by the tests
	}
	return t
}

// Read decodes and checks a table.
func Read(r io.Reader) (*Table, error) {
	var t Table
	if err := json.NewDecoder(r).Decode(&t); err != nil {
		return nil, fmt.Errorf("replacements JSON: %w", err)
	}
	t.by = map[string]*Entry{}
	for i := range t.Entries {
		e := &t.Entries[i]
		switch {
		case len(e.Plugins) == 0:
			return nil, fmt.Errorf("replacements entry %d names no plugin", i+1)
		case e.Action != Replace && e.Action != Remove:
			return nil, fmt.Errorf("replacements entry for %s: action %q is not %q or %q", e.Plugins[0], e.Action, Replace, Remove)
		case e.Action == Replace && len(e.With) == 0:
			return nil, fmt.Errorf("replacements entry for %s: replace with what?", e.Plugins[0])
		case !strings.HasPrefix(e.Source, "https://"):
			return nil, fmt.Errorf("replacements entry for %s: every entry needs an https source", e.Plugins[0])
		}
		for _, p := range e.Plugins {
			if _, dup := t.by[p]; dup {
				return nil, fmt.Errorf("replacements: %s is listed twice", p)
			}
			t.by[p] = e
		}
	}
	return &t, nil
}

// ReadFile reads a table from a file.
func ReadFile(path string) (*Table, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	t, err := Read(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return t, nil
}

// Lookup returns the entry for a plugin, or nil.
func (t *Table) Lookup(plugin string) *Entry {
	if t == nil {
		return nil
	}
	return t.by[plugin]
}

// Over returns a table where the entries of t win over those of base, plugin
// by plugin: a team's own list on top of the built-in one.
func (t *Table) Over(base *Table) *Table {
	out := &Table{by: map[string]*Entry{}}
	for k, v := range base.by {
		out.by[k] = v
	}
	for k, v := range t.by {
		out.by[k] = v
	}
	out.Entries = append(append([]Entry(nil), t.Entries...), base.Entries...)
	return out
}

// Len is how many plugins the table covers.
func (t *Table) Len() int { return len(t.by) }
