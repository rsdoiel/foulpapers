package foulpapers

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/rsdoiel/foulpapers/annotate"
)

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

const draft = "---\ndraft: true\n---\n\n# One\n\nIt was dark. It was very cold.\nWe left.\n"

func reviewing(t *testing.T) (*Workspace, string) {
	t.Helper()
	root := newWorkspace(t, "p", "p/nested")
	write(t, filepath.Join(root, "p", "a.md"), draft)
	write(t, filepath.Join(root, "p", "done.md"), "---\npubDate: 2026-01-01\n---\nVery done.\n")
	write(t, filepath.Join(root, "p", "scratch.md"), "Very rough.\n")
	write(t, filepath.Join(root, "p", ".hidden", "h.md"), draft)
	write(t, filepath.Join(root, "p", "nested", "n.md"), draft)
	write(t, filepath.Join(root, "p", "s.fountain"), "Title: S\n\nVery.\n")
	return openWorkspace(t, root), root
}

func findings(t *testing.T, ws *Workspace) Report {
	t.Helper()
	r, err := ws.Findings("p")
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestFindings_ReviewableMarkdownOfThisProjectOnly(t *testing.T) {
	ws, _ := reviewing(t)
	r := findings(t, ws)
	if len(r.Items) != 1 || r.Items[0].Path != "p/a.md" || r.Items[0].Line != 7 || !r.Items[0].Open() {
		t.Fatalf("items = %+v", r.Items)
	}
	if r.Skipped != 2 || r.Fountain != 1 {
		t.Errorf("skipped = %d, fountain = %d", r.Skipped, r.Fountain)
	}
}

func TestDecide_AcceptedStaysOpenUntilTheTextChanges(t *testing.T) {
	ws, root := reviewing(t)
	id := findings(t, ws).Items[0].ID
	d, err := ws.Decide("p", id, annotate.Accepted, "will do")
	if err != nil || !slices.Equal(d.Sidecars, []string{"p/a.md.fp"}) || !d.AddedAttribute {
		t.Fatalf("Decide = %+v, %v", d, err)
	}
	it := findings(t, ws).Items[0]
	if !it.Open() || it.State != annotate.Accepted {
		t.Errorf("accepted: %+v", it)
	}
	write(t, filepath.Join(root, "p", "a.md"), strings.Replace(draft, "very cold", "cold", 1))
	if r := findings(t, ws); len(r.Items) != 0 {
		t.Errorf("fixed: %+v", r.Items)
	}
}

func TestDecide_DismissedClosesAndAnEditAsksAgain(t *testing.T) {
	ws, root := reviewing(t)
	id := findings(t, ws).Items[0].ID
	if _, err := ws.Decide("p", id, annotate.Dismissed, ""); err != nil {
		t.Fatal(err)
	}
	if it := findings(t, ws).Items[0]; it.Open() {
		t.Errorf("dismissed is open: %+v", it)
	}
	write(t, filepath.Join(root, "p", "a.md"), strings.Replace(draft, "very cold", "very chilly", 1))
	it := findings(t, ws).Items[0]
	if !it.Open() || it.State != annotate.Drifted {
		t.Fatalf("edited: %+v", it)
	}
	d, err := ws.Decide("p", it.ID, annotate.Dismissed, "")
	if err != nil || d.AddedAttribute {
		t.Fatalf("second Decide = %+v, %v", d, err)
	}
	if it := findings(t, ws).Items[0]; it.Open() {
		t.Errorf("dismissed again is open: %+v", it)
	}
	b, _ := os.ReadFile(filepath.Join(root, "p", ".gitattributes"))
	if string(b) != "*.fp merge=union\n" {
		t.Errorf(".gitattributes = %q", b)
	}
}

func TestDecide_Refuses(t *testing.T) {
	ws, root := reviewing(t)
	id := findings(t, ws).Items[0].ID
	if _, err := ws.Decide("p", "nope", annotate.Accepted, ""); !errors.Is(err, ErrNoFinding) {
		t.Errorf("unknown id: %v", err)
	}
	if _, err := ws.Decide("p", id, "maybe", ""); !errors.Is(err, annotate.ErrInvalid) {
		t.Errorf("bad decision: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "p", ".gitattributes")); err == nil {
		t.Error(".gitattributes written by a refused decision")
	}
}

// the same sentence in two files has one id, and no way to name just one
func TestDecide_AppliesToEveryFileThatSharesTheID(t *testing.T) {
	ws, root := reviewing(t)
	write(t, filepath.Join(root, "p", "sub", "b.md"), draft)
	items := findings(t, ws).Items
	if len(items) != 2 || items[0].ID != items[1].ID {
		t.Fatalf("items = %+v", items)
	}
	d, err := ws.Decide("p", items[0].ID, annotate.Dismissed, "")
	if err != nil || !slices.Equal(d.Sidecars, []string{"p/a.md.fp", "p/sub/b.md.fp"}) || !d.AddedAttribute {
		t.Fatalf("Decide = %+v, %v", d, err)
	}
	for _, it := range findings(t, ws).Items {
		if it.Open() {
			t.Errorf("still open: %s", it.Path)
		}
	}
}

func TestFindings_TwinSentencesAreOneFinding(t *testing.T) {
	root := newWorkspace(t, "p")
	write(t, filepath.Join(root, "p", "a.md"), "---\ndraft: true\n---\nSo. Very. So. Very. So.\n")
	ws := openWorkspace(t, root)
	if r := findings(t, ws); len(r.Items) != 1 {
		t.Fatalf("items = %+v", r.Items)
	}
}

func TestFindings_UnderNarrowsToAFileOrDirectory(t *testing.T) {
	ws, root := reviewing(t)
	write(t, filepath.Join(root, "p", "sub", "b.md"), draft)
	for under, want := range map[string]string{"a.md": "p/a.md", "sub": "p/sub/b.md"} {
		r, err := ws.Findings("p", filepath.Join(root, "p", under))
		if err != nil || len(r.Items) != 1 || r.Items[0].Path != want || r.Skipped != 0 || r.Fountain != 0 {
			t.Errorf("%s: %+v, %v", under, r, err)
		}
	}
	if r, err := ws.Findings("p", filepath.Join(root, "p")); err != nil || len(r.Items) != 2 {
		t.Errorf("project directory: %+v, %v", r, err)
	}
	if _, err := ws.Findings("p", filepath.Join(root, "p", "none.md")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("missing: %v", err)
	}
	if _, err := ws.Findings("p", filepath.Join(root, "p", "nested", "n.md")); !errors.Is(err, ErrOutsideProject) {
		t.Errorf("nested project: %v", err)
	}
}

func TestFindings_SpellingUsesTheProjectWordList(t *testing.T) {
	root := newWorkspace(t, "p")
	write(t, filepath.Join(root, "p", "a.md"), "---\ndraft: true\n---\nDoiel recieved it.\n")
	ws := openWorkspace(t, root)
	if r := findings(t, ws); len(r.Items) != 2 || r.NoSpelling {
		t.Fatalf("without a list: %+v", r)
	}
	write(t, filepath.Join(root, "p", WordList), "# names\nDoiel\n")
	if r := findings(t, ws); len(r.Items) != 1 || r.Items[0].Message != "spelling: recieved" {
		t.Errorf("with a list: %+v", r.Items)
	}
}

func TestFindings_WithoutHunspellTheOtherChecksStillRun(t *testing.T) {
	ws, _ := reviewing(t)
	t.Setenv("PATH", t.TempDir())
	if r := findings(t, ws); !r.NoSpelling || len(r.Items) != 1 {
		t.Errorf("report = %+v", r)
	}
}
