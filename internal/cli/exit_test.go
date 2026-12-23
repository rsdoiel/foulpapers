package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rsdoiel/foulpapers"
)

func workspaceWithProject(t *testing.T) string {
	t.Helper()
	root := writing(t)
	if code, _, errOut := run(t, "init"); code != 0 {
		t.Fatalf("init: %d %s", code, errOut)
	}
	return root
}

func TestVersionAndLicenseVerbs(t *testing.T) {
	for verb, opt := range map[string]string{"version": "-version", "license": "-license"} {
		vCode, vOut, _ := run(t, verb)
		oCode, oOut, _ := run(t, opt)
		if vCode != 0 || oCode != 0 || vOut != oOut {
			t.Errorf("%s = %d %q, %s = %d %q", verb, vCode, vOut, opt, oCode, oOut)
		}
		if code, _, _ := run(t, verb, "extra"); code != ExitUsage {
			t.Errorf("%s extra: exit %d, want 2", verb, code)
		}
		if code, _, _ := run(t, verb, "-nope"); code != ExitUsage {
			t.Errorf("%s -nope: exit %d, want 2", verb, code)
		}
	}
	for _, args := range [][]string{{"version", "-h"}, {"help", "version"}, {"help", "license"}, {"help", "help"}} {
		if code, out, errOut := run(t, args...); code != 0 || !strings.Contains(out, "# SYNOPSIS") {
			t.Errorf("%v: exit %d, stderr %q", args, code, errOut)
		}
	}
	if _, v, _ := run(t, "version"); !strings.Contains(v, foulpapers.Version) {
		t.Errorf("version = %q", v)
	}
}

func TestUnknownFindingIsNegative(t *testing.T) {
	root := workspaceWithProject(t)
	t.Chdir(filepath.Join(root, "the-fire"))
	if code, _, errOut := run(t, "decide", "nosuch", "accepted"); code != ExitNegative {
		t.Errorf("exit %d, want 1 (%s)", code, errOut)
	}
}

func TestUnreadableFileIsNoPermission(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root reads anything")
	}
	root := workspaceWithProject(t)
	file := filepath.Join(root, "the-fire", "locked.md")
	if err := os.WriteFile(file, []byte("# x\n"), 0o000); err != nil {
		t.Fatal(err)
	}
	if code, _, errOut := run(t, "ingest", "the-fire/locked.md"); code != ExitNoPermission {
		t.Errorf("exit %d, want 77 (%s)", code, errOut)
	}
}

// Every file is tried, the first failure in command line order decides the
// status, and each gets a line of its own.
func TestIngestFailuresFollowTheFirst(t *testing.T) {
	workspaceWithProject(t)
	if err := os.WriteFile("outside.md", []byte("# x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		args []string
		want int
	}{
		{[]string{"ingest", "the-fire/none.md", "outside.md"}, ExitNoInput},
		{[]string{"ingest", "outside.md", "the-fire/none.md"}, ExitUsage},
	} {
		code, _, errOut := run(t, c.args...)
		if code != c.want {
			t.Errorf("%v: exit %d, want %d (%s)", c.args, code, c.want, errOut)
		}
		lines := strings.Split(strings.TrimSpace(errOut), "\n")
		if len(lines) != 3 || !strings.Contains(lines[2], "2 of 2 files failed") {
			t.Errorf("%v: stderr = %q", c.args, errOut)
		}
		for _, l := range lines {
			if !strings.HasPrefix(l, "foulpapers") {
				t.Errorf("%v: unprefixed line %q", c.args, l)
			}
		}
	}
}

func TestNewBelowAFileCannotCreate(t *testing.T) {
	workspaceWithProject(t)
	if code, _, errOut := run(t, "new", "the-fire/fire.fountain/sub"); code != ExitCantCreate {
		t.Errorf("exit %d, want 73 (%s)", code, errOut)
	}
}

func TestDamagedDatabaseIsData(t *testing.T) {
	workspaceWithProject(t)
	if err := os.WriteFile(filepath.Join("agents", "knowledge.db"), []byte(strings.Repeat("not a database ", 100)), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, _, errOut := run(t, "scenes", "the-fire"); code != ExitDataErr {
		t.Errorf("exit %d, want 65 (%s)", code, errOut)
	}
}

func TestSQLiteCodes(t *testing.T) {
	for code, want := range map[int]int{5: ExitTempFail, 6: ExitTempFail, 261: ExitTempFail, 11: ExitDataErr, 26: ExitDataErr, 19: ExitDataErr, 10: ExitIO} {
		if got := sqliteExit(code); got != want {
			t.Errorf("sqliteExit(%d) = %d, want %d", code, got, want)
		}
	}
}

func TestFailingHunspellIsUnavailable(t *testing.T) {
	root := workspaceWithProject(t)
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "hunspell"), []byte("#!/bin/sh\nexit 3\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	if err := os.WriteFile(filepath.Join(root, "the-fire", "a.md"), []byte("---\nstatus: draft\n---\n\nSome words here.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, _, errOut := run(t, "spelling", "the-fire"); code != ExitUnavailable {
		t.Errorf("exit %d, want 69 (%s)", code, errOut)
	}
}
