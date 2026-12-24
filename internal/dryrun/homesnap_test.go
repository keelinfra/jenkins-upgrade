package dryrun

import (
	"archive/zip"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writePlugin(t *testing.T, path, manifest string) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	z := zip.NewWriter(f)
	w, err := z.Create("META-INF/MANIFEST.MF")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte(manifest)); err != nil {
		t.Fatal(err)
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestReadHome(t *testing.T) {
	home := t.TempDir()
	if err := os.MkdirAll(filepath.Join(home, "plugins"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadHome(home); err == nil || !strings.Contains(err.Error(), "does not look like JENKINS_HOME") {
		t.Fatalf("no config.xml: %v", err)
	}
	write := func(name, body string) {
		if err := os.WriteFile(filepath.Join(home, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("config.xml", "<?xml version='1.1' encoding='UTF-8'?>\n<hudson>\n  <version>2.462.3</version>\n</hudson>\n")
	if _, err := ReadHome(home); err == nil || !strings.Contains(err.Error(), "no plugin files") {
		t.Fatalf("no plugins: %v", err)
	}
	writePlugin(t, filepath.Join(home, "plugins", "git.jpi"), "Manifest-Version: 1.0\r\nShort-Name: git\r\nPlugin-Version: 5.2.1\r\n")
	writePlugin(t, filepath.Join(home, "plugins", "mailer.hpi"), "Short-Name: mailer\nImplementation-Version: 472.vf7c289a_4b_420\n")
	write("plugins/mailer.hpi.disabled", "")
	writePlugin(t, filepath.Join(home, "plugins", "noversion.jpi"), "Short-Name: noversion\n")
	write("plugins/broken.jpi", "not a zip")

	s, err := ReadHome(home)
	if err != nil {
		t.Fatal(err)
	}
	if s.Core != "2.462.3" || s.Source != home {
		t.Fatalf("core %q source %q", s.Core, s.Source)
	}
	if len(s.Plugins) != 2 || s.Plugins[0].Name != "git" || s.Plugins[0].Version != "5.2.1" || !s.Plugins[0].Enabled ||
		s.Plugins[1].Name != "mailer" || s.Plugins[1].Version != "472.vf7c289a_4b_420" || s.Plugins[1].Enabled {
		t.Fatalf("plugins %+v", s.Plugins)
	}
	if len(s.Notes) != 1 || !strings.Contains(s.Notes[0], "broken.jpi") {
		t.Fatalf("notes %v", s.Notes)
	}

	// lastExecVersion wins: Jenkins writes it at every start.
	write(lastExecVersion, "2.479.1\n")
	if s, err := ReadHome(home); err != nil || s.Core != "2.479.1" {
		t.Fatalf("lastExecVersion: %v %v", s, err)
	}
	write(lastExecVersion, "")
	write("config.xml", "<hudson/>")
	if _, err := ReadHome(home); err == nil || !strings.Contains(err.Error(), "does not say which Jenkins version") {
		t.Fatalf("no version: %v", err)
	}
}
