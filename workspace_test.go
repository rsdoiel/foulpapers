package foulpapers

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/rsdoiel/knowledge"
)

// newWorkspace makes a workspace with the given projects (git repositories)
// and returns its root. The ceiling keeps the walk from reaching a real one.
func newWorkspace(t *testing.T, projects ...string) string {
	t.Helper()
	root := t.TempDir()
	t.Setenv(knowledge.CeilingEnv, filepath.Dir(root))
	if err := InitWorkspace(root); err != nil {
		t.Fatal(err)
	}
	for _, p := range projects {
		if err := os.MkdirAll(filepath.Join(root, p, ".git"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func copyFixture(t *testing.T, dst string) {
	t.Helper()
	src, err := os.ReadFile(filepath.Join("testdata", "fire.fountain"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dst, src, 0o644); err != nil {
		t.Fatal(err)
	}
}

func openWorkspace(t *testing.T, root string) *Workspace {
	t.Helper()
	ws, err := OpenWorkspace(root)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ws.Close() })
	return ws
}

func TestFindWorkspace_WalksUpFromAProject(t *testing.T) {
	root := newWorkspace(t, "the-fire")
	got, err := FindWorkspace(filepath.Join(root, "the-fire"))
	if err != nil || got != root {
		t.Fatalf("FindWorkspace = %q, %v; want %q", got, err, root)
	}
}

func TestFindWorkspace_NoneIsNoWorkspace(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(knowledge.CeilingEnv, filepath.Dir(dir))
	_, err := FindWorkspace(dir)
	if !errors.Is(err, ErrNoWorkspace) || !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("err = %v, want ErrNoWorkspace (a missing input)", err)
	}
}

func TestInitWorkspace_RefusesInsideOne(t *testing.T) {
	root := newWorkspace(t, "the-fire")
	err := InitWorkspace(filepath.Join(root, "the-fire"))
	if !errors.Is(err, fs.ErrExist) {
		t.Fatalf("err = %v, want fs.ErrExist", err)
	}
}

func TestProjectAt(t *testing.T) {
	root := newWorkspace(t, "the-fire")
	os.MkdirAll(filepath.Join(root, "notes"), 0o755) // not a git repository
	ws := openWorkspace(t, root)
	if name, err := ws.ProjectAt(filepath.Join(root, "the-fire", "act1", "a.fountain")); err != nil || name != "the-fire" {
		t.Errorf("deep file: %q, %v", name, err)
	}
	for _, p := range []string{root, filepath.Join(root, "notes", "x.md"), filepath.Join(root, "..", "elsewhere.md")} {
		if _, err := ws.ProjectAt(p); !errors.Is(err, ErrNotProject) {
			t.Errorf("%s: err = %v, want ErrNotProject", p, err)
		}
	}
}

func TestWorkspace_IngestScenesTimelineCheck(t *testing.T) {
	root := newWorkspace(t, "the-fire")
	copyFixture(t, filepath.Join(root, "the-fire", "fire.fountain"))
	ws := openWorkspace(t, root)

	res, err := ws.Ingest(filepath.Join(root, "the-fire", "fire.fountain"))
	if err != nil {
		t.Fatal(err)
	}
	if len(res) != 1 || res[0].EventsWritten != 3 || res[0].Path != filepath.Join("the-fire", "fire.fountain") {
		t.Fatalf("want 1 result, 3 events, a workspace-relative path; got %+v", res)
	}

	scenes, err := ws.Scenes("the-fire")
	if err != nil {
		t.Fatal(err)
	}
	if len(scenes) != 3 || scenes[0].Event.SceneID != "1" || scenes[2].Event.SceneID != "3" {
		t.Fatalf("scenes in narrative order: %+v", scenes)
	}

	tl, err := ws.Timeline("the-fire")
	if err != nil || len(tl) != 3 {
		t.Fatalf("timeline: %+v, %v", tl, err)
	}
	var dated []string
	for _, e := range tl {
		if !e.Undated && !e.Unordered {
			dated = append(dated, e.Event.SceneID)
		}
	}
	if len(dated) < 2 || dated[0] != "1" || dated[1] != "2" {
		t.Errorf("scene 2 should follow scene 1 in story time, got %v", dated)
	}
	if _, err := ws.Check("the-fire"); err != nil {
		t.Fatal(err)
	}
}

func TestWorkspace_ProjectsShareOneDatabaseButNotScenes(t *testing.T) {
	root := newWorkspace(t, "the-fire", "salt-road")
	copyFixture(t, filepath.Join(root, "the-fire", "fire.fountain"))
	ws := openWorkspace(t, root)
	if _, err := ws.Ingest(filepath.Join(root, "the-fire", "fire.fountain")); err != nil {
		t.Fatal(err)
	}
	if scenes, err := ws.Scenes("salt-road"); err != nil || len(scenes) != 0 {
		t.Errorf("salt-road has nothing ingested: %v, %v", scenes, err)
	}
}

func TestWorkspace_IngestWorksFromAnyDirectoryAndRestoresIt(t *testing.T) {
	root := newWorkspace(t, "the-fire")
	copyFixture(t, filepath.Join(root, "the-fire", "fire.fountain"))
	ws := openWorkspace(t, root)
	t.Chdir(filepath.Join(root, "the-fire"))
	if _, err := ws.Ingest("fire.fountain"); err != nil {
		t.Fatal(err)
	}
	got, _ := os.Getwd()
	want, _ := filepath.EvalSymlinks(filepath.Join(root, "the-fire"))
	if g, _ := filepath.EvalSymlinks(got); g != want {
		t.Errorf("working directory = %s, want %s", g, want)
	}
}

func TestWorkspace_IngestOutsideAProjectIsRefused(t *testing.T) {
	root := newWorkspace(t, "the-fire")
	copyFixture(t, filepath.Join(root, "loose.fountain"))
	ws := openWorkspace(t, root)
	if _, err := ws.Ingest(filepath.Join(root, "loose.fountain")); !errors.Is(err, ErrNotProject) {
		t.Errorf("err = %v, want ErrNotProject", err)
	}
}

func TestWorkspace_UnknownProject(t *testing.T) {
	ws := openWorkspace(t, newWorkspace(t, "the-fire"))
	for _, name := range []string{"nope", "", "../x", "a/b"} {
		if _, err := ws.Scenes(name); !errors.Is(err, ErrNotProject) {
			t.Errorf("%q: err = %v, want ErrNotProject", name, err)
		}
	}
}

func TestWorkspace_CheckWorksFromInsideAProject(t *testing.T) {
	root := newWorkspace(t, "the-fire")
	copyFixture(t, filepath.Join(root, "the-fire", "fire.fountain"))
	ws := openWorkspace(t, root)
	if _, err := ws.Ingest(filepath.Join(root, "the-fire", "fire.fountain")); err != nil {
		t.Fatal(err)
	}
	t.Chdir(filepath.Join(root, "the-fire"))
	findings, err := ws.Check("the-fire")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range findings {
		if f.Kind == "missing-file" {
			t.Errorf("stored paths are workspace-relative, so check must resolve them there: %+v", f)
		}
	}
}
