package dryrun

import (
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
)

// buildXML is a Pipeline build record as Jenkins writes it: XML 1.1, the
// script and the scripts it loaded inside the execution.
func buildXML(result, script string, loaded ...string) string {
	b := "<?xml version='1.1' encoding='UTF-8'?>\n<flow-build plugin=\"workflow-job@1400.v1\">\n  <result>" + result + "</result>\n" +
		"  <execution class=\"org.jenkinsci.plugins.workflow.cps.CpsFlowExecution\">\n    <script>" + script + "</script>\n    <loadedScripts class=\"linked-hash-map\">\n"
	for i := 0; i+1 < len(loaded); i += 2 {
		b += "      <entry>\n        <string>" + loaded[i] + "</string>\n        <string>" + loaded[i+1] + "</string>\n      </entry>\n"
	}
	return b + "    </loadedScripts>\n  </execution>\n</flow-build>\n"
}

func TestCopyPipelines(t *testing.T) {
	src, dst := t.TempDir(), t.TempDir()
	writeTree(t, src, map[string]string{
		// A job with permalinks: build 2 succeeded, 3 failed.
		"jobs/app/builds/permalinks":                             "lastFailedBuild 3\nlastSuccessfulBuild 2\n",
		"jobs/app/builds/2/build.xml":                            buildXML("SUCCESS", "@Library('lib') _\nnode { echo &apos;hi&apos; }", "Script1", "def go() {}\nreturn this", "../evil", "x"),
		"jobs/app/builds/2/workflow-completed/flowNodeStore.xml": "<map><descriptorId>org.example.EchoStep</descriptorId><descriptorId>org.example.ExecutorStep</descriptorId><descriptorId>org.example.EchoStep</descriptorId></map>",
		"jobs/app/builds/2/libs/abc123/vars/hello.groovy":        "def call() {}",
		"jobs/app/builds/2/libs/abc123/src/org/x/U.groovy":       "package org.x\nclass U {}",
		"jobs/app/builds/2/libs/abc123-name.txt":                 "lib",
		"jobs/app/builds/2/log":                                  "not read",
		"jobs/app/builds/3/build.xml":                            buildXML("FAILURE", "broken"),
		// A job in a folder, still running when copied: one file per flow
		// node; no permalinks or link, so the newest SUCCESS record wins.
		"jobs/team/jobs/svc/builds/5/build.xml":                     buildXML("FAILURE", "five"),
		"jobs/team/jobs/svc/builds/4/build.xml":                     buildXML("SUCCESS", "four"),
		"jobs/team/jobs/svc/builds/4/workflow/2.xml":                "<Tag><node><descriptorId>org.example.ShStep</descriptorId></node></Tag>",
		"jobs/team/jobs/svc/builds/4/libs/abc123/vars/hello.groovy": "def call() {}",
		// A multibranch branch, and a job that happens to be called builds.
		"jobs/mb/branches/main/builds/permalinks":  "lastSuccessfulBuild 1\n",
		"jobs/mb/branches/main/builds/1/build.xml": buildXML("SUCCESS", "main"),
		"jobs/builds/builds/permalinks":            "lastSuccessfulBuild 7\n",
		"jobs/builds/builds/7/build.xml":           buildXML("SUCCESS", "seven"),
		// Not copied: a Freestyle build, a job that never succeeded, and an
		// unreadable record.
		"jobs/free/builds/permalinks":   "lastSuccessfulBuild 1\n",
		"jobs/free/builds/1/build.xml":  "<build><result>SUCCESS</result></build>",
		"jobs/never/builds/permalinks":  "lastSuccessfulBuild -1\n",
		"jobs/never/builds/1/build.xml": buildXML("FAILURE", "x"),
		"jobs/bad/builds/permalinks":    "lastSuccessfulBuild 1\n",
		"jobs/bad/builds/1/build.xml":   "<flow-build><execution class=\"CpsFlowExecution\"><script>x</scrip></execution></flow-build>",
		// XML 1.1 lets a script hold control characters; they are dropped.
		"jobs/color/builds/permalinks":      "lastSuccessfulBuild 1\n",
		"jobs/color/builds/1/build.xml":     buildXML("SUCCESS", "echo '&#x1b;[31mred&#27;'"),
		"jobs/app/workspace/builds/1/x.xml": "not a job",
	})
	// Older Jenkins: a lastSuccessfulBuild link instead of permalinks.
	writeTree(t, src, map[string]string{"jobs/old/builds/9/build.xml": buildXML("UNSTABLE", "nine")})
	if err := os.Symlink("9", filepath.Join(src, "jobs/old/builds/lastSuccessfulBuild")); err != nil {
		t.Fatal(err)
	}

	// Job configurations: two Pipeline jobs whose builds were taken, the
	// Freestyle job, and two Pipeline jobs with nothing to take: one that
	// never succeeded and one without build records at all.
	pipelineXML := "<?xml version='1.1' encoding='UTF-8'?>\n<flow-definition plugin=\"workflow-job@1400.v1\">\n</flow-definition>\n"
	writeTree(t, src, map[string]string{
		"jobs/app/config.xml":                  pipelineXML,
		"jobs/mb/branches/main/config.xml":     pipelineXML,
		"jobs/free/config.xml":                 "<?xml version='1.1' encoding='UTF-8'?>\n<project>\n</project>\n",
		"jobs/never/config.xml":                pipelineXML,
		"jobs/team/jobs/fresh/config.xml":      pipelineXML,
		"jobs/app/builds/2/archive/config.xml": pipelineXML, // an archived artifact is not a job
		"jobs/app/workspace/sub/config.xml":    pipelineXML,
	})

	pc := copyPipelines(src, dst)
	if pc.Jobs != 6 || pc.Libraries != 1 || len(pc.Skipped) != 1 || !strings.HasPrefix(pc.Skipped[0], "bad #1: build.xml: ") || pc.Unbuilt != 2 {
		t.Fatalf("copy = %+v", pc)
	}
	root := filepath.Join(dst, PipelinesDir)
	byJob := map[string]string{}
	dirs, _ := filepath.Glob(filepath.Join(root, "[0-9]*"))
	for _, d := range dirs {
		b, _ := os.ReadFile(filepath.Join(d, "job.txt"))
		byJob[strings.TrimSpace(string(b))] = d
	}
	var jobs []string
	for j := range byJob {
		jobs = append(jobs, j)
	}
	sort.Strings(jobs)
	want := []string{"app\n2", "builds\n7", "color\n1", "mb/main\n1", "old\n9", "team/svc\n4"}
	if !reflect.DeepEqual(jobs, want) {
		t.Fatalf("jobs = %q, want %q", jobs, want)
	}
	read := func(job, name string) string {
		b, err := os.ReadFile(filepath.Join(byJob[job], name))
		if err != nil {
			t.Fatalf("%s %s: %v", job, name, err)
		}
		return string(b)
	}
	if got := read("app\n2", "Jenkinsfile.groovy"); got != "@Library('lib') _\nnode { echo 'hi' }" {
		t.Errorf("Jenkinsfile = %q", got)
	}
	if got := read("app\n2", "loaded/Script1.groovy"); got != "def go() {}\nreturn this" {
		t.Errorf("loaded = %q", got)
	}
	if got := read("app\n2", "loaded/.._evil.groovy"); got != "x" {
		t.Errorf("a loaded name cannot leave its directory: %q", got)
	}
	if got := read("app\n2", "steps.txt"); got != "org.example.EchoStep\norg.example.ExecutorStep\n" {
		t.Errorf("steps = %q", got)
	}
	if got := read("app\n2", "libs.txt"); got != "abc123\n" {
		t.Errorf("libs = %q", got)
	}
	if got := read("color\n1", "Jenkinsfile.groovy"); got != "echo '[31mred'" {
		t.Errorf("XML 1.1 characters = %q", got)
	}
	if got := read("team/svc\n4", "steps.txt"); got != "org.example.ShStep\n" {
		t.Errorf("running build's steps = %q", got)
	}
	if got := read("team/svc\n4", "Jenkinsfile.groovy"); got != "four" {
		t.Errorf("newest successful build = %q", got)
	}
	for _, f := range []string{"libs/abc123/vars/hello.groovy", "libs/abc123/src/org/x/U.groovy"} {
		if _, err := os.Stat(filepath.Join(root, f)); err != nil {
			t.Errorf("library file: %v", err)
		}
	}
	if _, err := os.Stat(filepath.Join(root, "libs", "abc123-name.txt")); err == nil {
		t.Error("only library directories are copied")
	}
}

func TestCopyPipelinesNone(t *testing.T) {
	src, dst := t.TempDir(), t.TempDir()
	writeTree(t, src, map[string]string{"config.xml": "<hudson/>", "jobs/free/config.xml": "<project/>"})
	if pc := copyPipelines(src, dst); pc.Jobs != 0 || len(pc.Skipped) != 0 {
		t.Fatalf("copy = %+v", pc)
	}
	if _, err := os.Stat(filepath.Join(dst, PipelinesDir)); err == nil {
		t.Error("nothing to check: no directory")
	}
}

func TestCopyPipelinesWithoutBuildRecords(t *testing.T) {
	// A backup made with tar --exclude=builds: the jobs are there, no builds.
	src, dst := t.TempDir(), t.TempDir()
	writeTree(t, src, map[string]string{
		"jobs/a/config.xml":          "<?xml version='1.1' encoding='UTF-8'?>\n<flow-definition plugin=\"workflow-job@1400.v1\"/>\n",
		"jobs/f/jobs/b/config.xml":   "<flow-definition/>",
		"jobs/f/config.xml":          "<com.cloudbees.hudson.plugins.folder.Folder/>",
		"jobs/free/config.xml":       "<project/>",
		"jobs/unreadable/config.xml": "",
	})
	if pc := copyPipelines(src, dst); pc.Jobs != 0 || pc.Unbuilt != 2 {
		t.Fatalf("copy = %+v", pc)
	}
}

func TestJobName(t *testing.T) {
	for rel, want := range map[string]string{"jobs/a": "a", "jobs/a/jobs/b": "a/b", "jobs/mb/branches/main": "mb/main", "jobs/jobs": "jobs", "jobs/f/jobs/jobs/branches/x": "f/jobs/x"} {
		if got := jobName(rel); got != want {
			t.Errorf("jobName(%s) = %q, want %q", rel, got, want)
		}
	}
	for in, want := range map[string]string{"Script1": "Script1", "": "script", "..": "script", "a/b c": "a_b_c"} {
		if got := safeName(in); got != want {
			t.Errorf("safeName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestPipelineCheckBroken(t *testing.T) {
	var c PipelineCheck
	if c.Broken() {
		t.Error("an empty check is not broken")
	}
	c.MissingSteps = []string{"x"}
	if !c.Broken() {
		t.Error("a missing step breaks it")
	}
}
