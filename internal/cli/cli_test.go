package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rsdoiel/foulpapers"
	"github.com/rsdoiel/knowledge"
)

func TestVersionAllSpellings(t *testing.T) {
	for _, opt := range []string{"-v", "-version", "--version"} {
		var out, errOut bytes.Buffer
		if code := Run([]string{opt}, &out, &errOut); code != 0 {
			t.Fatalf("%s: exit code = %d, want 0", opt, code)
		}
		want := "foulpapers " + foulpapers.Version + " " + foulpapers.ReleaseHash + "\n"
		if out.String() != want {
			t.Errorf("%s: stdout = %q, want %q", opt, out.String(), want)
		}
	}
}

func TestLicenseAllSpellings(t *testing.T) {
	for _, opt := range []string{"-l", "-license", "--license"} {
		var out, errOut bytes.Buffer
		if code := Run([]string{opt}, &out, &errOut); code != 0 {
			t.Fatalf("%s: exit code = %d, want 0", opt, code)
		}
		if !strings.Contains(out.String(), "GNU Affero General Public License") {
			t.Errorf("%s: stdout is not the license: %q", opt, out.String())
		}
	}
}

func TestHelpAllSpellingsFillsTheMarkup(t *testing.T) {
	for _, args := range [][]string{{"-h"}, {"-help"}, {"--help"}, {"help"}, {"scenes", "-h"}, {"check", "--help"}, {"help", "ingest"}} {
		var out, errOut bytes.Buffer
		if code := Run(args, &out, &errOut); code != 0 {
			t.Fatalf("%v: exit code = %d, want 0 (%s)", args, code, errOut.String())
		}
		if !strings.Contains(out.String(), "# NAME") || strings.Contains(out.String(), "{app_name}") || strings.Contains(out.String(), "{version}") {
			t.Errorf("%v: help is missing a section or has unfilled markup: %q", args, out.String())
		}
	}
}

func TestHelpForUnknownVerb(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := Run([]string{"help", "nope"}, &out, &errOut); code != 2 {
		t.Errorf("exit code = %d, want 2", code)
	}
}

func TestNoArgsPrintsUsage(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := Run(nil, &out, &errOut); code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	if !strings.Contains(out.String(), "# SYNOPSIS") {
		t.Errorf("stdout does not contain usage text: %q", out.String())
	}
}

func TestHelpExitsZero(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := Run([]string{"-help"}, &out, &errOut); code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
}

func TestUnknownCommand(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := Run([]string{"frobnicate"}, &out, &errOut); code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if !strings.Contains(errOut.String(), "frobnicate") {
		t.Errorf("stderr should name the command: %q", errOut.String())
	}
}

func TestUnknownFlag(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := Run([]string{"-nope"}, &out, &errOut); code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
}

// writing makes a workspace holding one project, the-fire, with the fixture
// screenplay in it, and returns the workspace root. The ceiling keeps the walk
// from reaching a real workspace.
func writing(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	t.Setenv(knowledge.CeilingEnv, filepath.Dir(root))
	if err := os.MkdirAll(filepath.Join(root, "the-fire"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "the-fire", "foulpapers.yaml"), []byte("{}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	src, err := os.ReadFile("../../testdata/fire.fountain")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "the-fire", "fire.fountain"), src, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(root)
	return root
}

func run(t *testing.T, args ...string) (code int, out, errOut string) {
	t.Helper()
	var o, e bytes.Buffer
	code = Run(args, &o, &e)
	return code, o.String(), e.String()
}

func TestWorkflowFromTheWorkspaceRoot(t *testing.T) {
	writing(t)
	if code, _, e := run(t, "init"); code != 0 {
		t.Fatalf("init exit %d: %s", code, e)
	}
	code, out, e := run(t, "ingest", "the-fire/fire.fountain")
	if code != 0 || !strings.Contains(out, "3 scenes") {
		t.Fatalf("ingest exit %d: %q %s", code, out, e)
	}
	if code, out, e = run(t, "scenes", "the-fire"); code != 0 || strings.Count(out, "\n") != 3 {
		t.Fatalf("scenes exit %d: %q %s", code, out, e)
	}
	if code, _, e = run(t, "timeline", "the-fire"); code != 0 {
		t.Fatalf("timeline exit %d: %s", code, e)
	}
	if code, _, e = run(t, "check", "the-fire"); code != 0 {
		t.Fatalf("check exit %d: %s", code, e)
	}
}

func TestProjectComesFromTheCurrentDirectory(t *testing.T) {
	root := writing(t)
	run(t, "init")
	t.Chdir(filepath.Join(root, "the-fire"))
	if code, out, e := run(t, "ingest", "fire.fountain"); code != 0 || !strings.Contains(out, "the-fire/fire.fountain") {
		t.Fatalf("ingest exit %d: %q %s", code, out, e)
	}
	if code, out, e := run(t, "scenes"); code != 0 || strings.Count(out, "\n") != 3 {
		t.Fatalf("scenes with no project given: exit %d: %q %s", code, out, e)
	}
}

func TestInitInsideAWorkspaceExits73(t *testing.T) {
	root := writing(t)
	run(t, "init")
	t.Chdir(filepath.Join(root, "the-fire"))
	if code, _, _ := run(t, "init"); code != 73 {
		t.Errorf("exit %d, want 73", code)
	}
}

func TestUsageErrors(t *testing.T) {
	writing(t)
	run(t, "init")
	cases := map[string][]string{
		"ingest without file":      {"ingest"},
		"init with argument":       {"init", "x"},
		"scenes with two projects": {"scenes", "a", "b"},
		"check bad option":         {"check", "-strict"},
		"scenes -dir is gone":      {"scenes", "-dir", "x"},
		"scenes at workspace root": {"scenes"},
		"unknown project":          {"scenes", "nope"},
		"ingest outside a project": {"ingest", "loose.fountain"},
	}
	for label, args := range cases {
		if code, _, _ := run(t, args...); code != 2 {
			t.Errorf("%s: exit %d, want 2", label, code)
		}
	}
}

func TestNoWorkspaceExits66(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(knowledge.CeilingEnv, filepath.Dir(dir))
	t.Chdir(dir)
	for _, args := range [][]string{{"scenes", "x"}, {"ingest", "a.md"}} {
		if code, _, e := run(t, args...); code != 66 || !strings.Contains(e, "init") {
			t.Errorf("%v: exit %d (%s), want 66 naming init", args, code, e)
		}
	}
}

func TestMissingFileExits66(t *testing.T) {
	writing(t)
	run(t, "init")
	if code, _, e := run(t, "ingest", "the-fire/nope.fountain"); code != 66 {
		t.Errorf("exit %d, want 66 (%s)", code, e)
	}
}

func TestCheckExitsOneOnFindings(t *testing.T) {
	root := writing(t)
	run(t, "init")
	p := filepath.Join(root, "the-fire", "a.fountain")
	os.WriteFile(p, []byte("INT. ROOM - DAY\n\nNo scene number.\n"), 0o644)
	run(t, "ingest", "the-fire/a.fountain")
	code, out, _ := run(t, "check", "the-fire")
	if out == "" {
		t.Fatal("expected a finding for an unnumbered scene")
	}
	if code != 1 {
		t.Errorf("exit %d with findings, want 1", code)
	}
}

func TestNewMakesAProject(t *testing.T) {
	root := writing(t)
	run(t, "init")
	if code, out, e := run(t, "new", "Articles/Go"); code != 0 || out != "created project Articles/Go\n" {
		t.Fatalf("exit %d, out %q (%s)", code, out, e)
	}
	if code, _, e := run(t, "scenes", "Articles/Go"); code != 0 {
		t.Errorf("scenes on the new project: exit %d (%s)", code, e)
	}
	t.Chdir(filepath.Join(root, "Articles"))
	if code, out, e := run(t, "new"); code != 0 || out != "created project Articles\n" {
		t.Errorf("new with no DIR: exit %d, out %q (%s)", code, out, e)
	}
}

func TestNewRefuses(t *testing.T) {
	root := writing(t)
	run(t, "init")
	cases := map[string]struct {
		args []string
		want int
	}{
		"existing project": {[]string{"new", "the-fire"}, 73},
		"a file":           {[]string{"new", "the-fire/fire.fountain"}, 73},
		"the workspace":    {[]string{"new"}, 2},
		"outside":          {[]string{"new", ".."}, 2},
		"two directories":  {[]string{"new", "a", "b"}, 2},
	}
	for label, c := range cases {
		if code, _, e := run(t, c.args...); code != c.want {
			t.Errorf("%s: exit %d, want %d (%s)", label, code, c.want, e)
		}
	}
	b, err := os.ReadFile(filepath.Join(root, "the-fire", "foulpapers.yaml"))
	if err != nil || string(b) != "{}\n" {
		t.Errorf("existing marker changed: %q %v", b, err)
	}
}
