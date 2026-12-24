package dryrun

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/keelinfra/jenkins-upgrade/internal/snapshot"
)

// coreVersion is the version element of JENKINS_HOME/config.xml: the
// release that last saved it.
var coreVersion = regexp.MustCompile(`<version>\s*([0-9][^<\s]*)\s*</version>`)

// ReadHome makes a snapshot from JENKINS_HOME (or a copy or backup of it):
// the core from config.xml and the plugins from the files in plugins/.
// It reads no secret and changes nothing.
func ReadHome(dir string) (*snapshot.Snapshot, error) {
	b, err := os.ReadFile(filepath.Join(dir, "config.xml"))
	if err != nil {
		return nil, fmt.Errorf("%s does not look like JENKINS_HOME: %w", dir, err)
	}
	// Jenkins writes the version it runs to lastExecVersion at every start;
	// config.xml only when the global configuration is saved.
	core := ""
	if last, err := os.ReadFile(filepath.Join(dir, lastExecVersion)); err == nil {
		core = strings.TrimSpace(string(last))
	}
	if core == "" {
		if m := coreVersion.FindSubmatch(b); m != nil {
			core = string(m[1])
		}
	}
	if core == "" {
		return nil, fmt.Errorf("%s does not say which Jenkins version runs it (no %s, no version in config.xml)", dir, lastExecVersion)
	}
	s := &snapshot.Snapshot{CollectedAt: time.Now().UTC(), Source: dir, Core: core}

	files, err := filepath.Glob(filepath.Join(dir, "plugins", "*.[jh]pi"))
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	for _, f := range files {
		mf, err := manifest(f)
		if err != nil {
			s.Notes = append(s.Notes, fmt.Sprintf("%s could not be read: %v", filepath.Base(f), err))
			continue
		}
		name := mf["Short-Name"]
		if name == "" {
			name = strings.TrimSuffix(filepath.Base(f), filepath.Ext(f))
		}
		ver := mf["Plugin-Version"]
		if ver == "" {
			ver = mf["Implementation-Version"]
		}
		if ver == "" || seen[name] {
			continue
		}
		seen[name] = true
		_, disabled := os.Stat(f + ".disabled")
		enabled := disabled != nil
		s.Plugins = append(s.Plugins, snapshot.Plugin{Name: name, Version: ver, Enabled: enabled, Active: enabled})
	}
	if len(s.Plugins) == 0 {
		return nil, fmt.Errorf("%s/plugins has no plugin files", dir)
	}
	sort.Slice(s.Plugins, func(i, j int) bool { return s.Plugins[i].Name < s.Plugins[j].Name })
	return s, nil
}
