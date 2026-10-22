package foulpapers

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rsdoiel/knowledge"
)

// newWorkspace makes a workspace with the given projects (directories holding foulpapers.yaml)
// and returns its root. The ceiling keeps the walk from reaching a real one.
func newWorkspace(t *testing.T, projects ...string) string {
	t.Helper()
	root := t.TempDir()
	t.Setenv(knowledge.CeilingEnv, filepath.Dir(root))
	if err := InitWorkspace(root); err != nil {
		t.Fatal(err)
	}
	for _, p := range projects {
		makeProject(t, filepath.Join(root, p))
	}
	return root
}

// makeProject marks dir as a project.
func makeProject(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ProjectMarker), []byte("{}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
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
	os.MkdirAll(filepath.Join(root, "notes"), 0o755) // no foulpapers.yaml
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

func TestOpenWorkspace_JSONLWithoutDatabase(t *testing.T) {
	root := t.TempDir()
	t.Setenv(knowledge.CeilingEnv, filepath.Dir(root))
	if err := os.MkdirAll(filepath.Join(root, "agents"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "agents", "knowledge.jsonl"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := OpenWorkspace(root)
	if !errors.Is(err, fs.ErrNotExist) || !strings.Contains(err.Error(), "kb import") {
		t.Fatalf("err = %v, want fs.ErrNotExist naming kb import", err)
	}
	if _, serr := os.Stat(filepath.Join(root, "agents", "knowledge.db")); serr == nil {
		t.Error("an empty database was created")
	}
}

func TestProjectAt_NeedsNoGit(t *testing.T) {
	root := newWorkspace(t, "the-fire")
	if _, err := os.Stat(filepath.Join(root, "the-fire", ".git")); err == nil {
		t.Fatal("test project should not be a git repository")
	}
	ws := openWorkspace(t, root)
	if name, err := ws.ProjectAt(filepath.Join(root, "the-fire", "a.md")); err != nil || name != "the-fire" {
		t.Errorf("got %q, %v", name, err)
	}
	// A bare .git directory is not a marker.
	os.MkdirAll(filepath.Join(root, "repo", ".git"), 0o755)
	if _, err := ws.ProjectAt(filepath.Join(root, "repo", "a.md")); !errors.Is(err, ErrNotProject) {
		t.Errorf("git-only directory: err = %v, want ErrNotProject", err)
	}
}

func TestProjectAt_NestedCollections(t *testing.T) {
	root := newWorkspace(t)
	makeProject(t, filepath.Join(root, "Articles", "LargeLanguageModels"))
	makeProject(t, filepath.Join(root, "Articles", "Go"))
	os.MkdirAll(filepath.Join(root, "Articles", "LargeLanguageModels", "block_extractor"), 0o755)
	ws := openWorkspace(t, root)
	got, err := ws.ProjectAt(filepath.Join(root, "Articles", "LargeLanguageModels", "block_extractor", "notes.md"))
	if err != nil || got != "Articles/LargeLanguageModels" {
		t.Errorf("asset directory: %q, %v", got, err)
	}
	if _, err := ws.ProjectAt(filepath.Join(root, "Articles", "stray.md")); !errors.Is(err, ErrNotProject) {
		t.Errorf("file between collections: err = %v, want ErrNotProject", err)
	}
	if err := ws.Project("Articles/Go"); err != nil {
		t.Errorf("Project(Articles/Go) = %v", err)
	}
	for _, bad := range []string{"", "..", "../x", "Articles", "/etc"} {
		if err := ws.Project(bad); !errors.Is(err, ErrNotProject) {
			t.Errorf("Project(%q) = %v, want ErrNotProject", bad, err)
		}
	}
}
