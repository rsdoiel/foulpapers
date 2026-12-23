package foulpapers

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"syscall"

	"github.com/rsdoiel/knowledge"
)

/** ErrNoWorkspace is returned when no writer's workspace (a directory with
 * agents/knowledge.db above it) is found. It is a missing input.
 */
var ErrNoWorkspace = &noWorkspaceError{}

type noWorkspaceError struct{}

func (*noWorkspaceError) Error() string {
	return "no workspace found (run foulpapers init in the workspace directory)"
}

func (*noWorkspaceError) Is(target error) bool { return target == fs.ErrNotExist }

/** ErrNotProject is returned when a name or path does not lead to a project,
 * which is a directory inside the workspace that holds a foulpapers.yaml.
 * It is a bad value on the command line.
 */
var ErrNotProject = errors.New("not a project")

/** Workspace is the writer's workspace: a directory holding one knowledge
 * database, shared by every project, and the projects beneath it. A project is
 * a directory with a foulpapers.yaml; the workspace makes no assumption about
 * version control.
 *
 * Example:
 *   ws, err := foulpapers.OpenWorkspace("/home/me/Writing")
 *   if err != nil {
 *       log.Fatal(err)
 *   }
 *   defer ws.Close()
 */
type Workspace struct {
	Root string
	kb   *knowledge.KnowledgeBase
}

// chdirMu serialises the calls that work from the workspace root. Paths in
// the database are relative to it, and knowledge opens them as stored.
var chdirMu sync.Mutex

// inRoot runs fn with the workspace root as the working directory, then
// restores the previous one.
func (ws *Workspace) inRoot(fn func()) error {
	chdirMu.Lock()
	defer chdirMu.Unlock()
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	if err := os.Chdir(ws.Root); err != nil {
		return err
	}
	defer os.Chdir(cwd)
	fn()
	return nil
}

/** FindWorkspace walks up from dir to the workspace that holds it.
 *
 * Parameters:
 *   dir (string) — where to start; usually the current directory
 *
 * Returns:
 *   string — the workspace root
 *   error  — ErrNoWorkspace when there is none
 *
 * Example:
 *   root, err := foulpapers.FindWorkspace(".")
 */
func FindWorkspace(dir string) (string, error) {
	root, _, ok := knowledge.FindWorkspace(dir)
	if !ok {
		return "", ErrNoWorkspace
	}
	return root, nil
}

/** InitWorkspace creates the knowledge database in dir, making it a
 * workspace.
 *
 * Parameters:
 *   dir (string) — the directory to make a workspace
 *
 * Returns:
 *   error — fs.ErrExist when dir is already inside a workspace
 *
 * Example:
 *   err := foulpapers.InitWorkspace("/home/me/Writing")
 */
func InitWorkspace(dir string) error {
	if root, _, ok := knowledge.FindWorkspace(dir); ok {
		return fmt.Errorf("%s is already inside the workspace %s: %w", dir, root, fs.ErrExist)
	}
	kb, err := knowledge.Open(knowledge.DefaultPath(dir))
	if err != nil {
		return err
	}
	return kb.Close()
}

/** OpenWorkspace opens the workspace rooted at root.
 *
 * Parameters:
 *   root (string) — the workspace root, as FindWorkspace returns it
 *
 * Returns:
 *   *Workspace — the open workspace
 *   error      — if the database cannot be opened, or fs.ErrNotExist when the
 *                workspace has only a JSON-L snapshot (a fresh clone)
 *
 * Example:
 *   ws, err := foulpapers.OpenWorkspace(root)
 */
func OpenWorkspace(root string) (*Workspace, error) {
	db := knowledge.DefaultPath(root)
	jsonl := filepath.Join(filepath.Dir(db), knowledge.MarkerJSONL)
	if _, err := os.Stat(db); errors.Is(err, fs.ErrNotExist) {
		if _, jerr := os.Stat(jsonl); jerr == nil {
			return nil, fmt.Errorf("%s has a JSON-L snapshot but no database; build it with \"kb import -in %s\": %w", root, jsonl, fs.ErrNotExist)
		}
	}
	kb, err := knowledge.Open(knowledge.DefaultPath(root))
	if err != nil {
		return nil, err
	}
	return &Workspace{Root: root, kb: kb}, nil
}

/** Close releases the database. */
func (ws *Workspace) Close() error { return ws.kb.Close() }

/** ProjectMarker is the file whose presence makes a directory a project. */
const ProjectMarker = "foulpapers.yaml"

// isProject reports whether the workspace-relative directory rel holds a
// ProjectMarker.
func (ws *Workspace) isProject(rel string) bool {
	fi, err := os.Stat(filepath.Join(ws.Root, filepath.FromSlash(rel), ProjectMarker))
	return err == nil && fi.Mode().IsRegular()
}

/** ProjectAt names the project that contains path: the nearest directory at or
 * above path, beneath the workspace, that holds a foulpapers.yaml. The name is
 * that directory's path relative to the workspace, with forward slashes.
 *
 * Parameters:
 *   path (string) — a file or directory, absolute or relative to the current
 *                   directory
 *
 * Returns:
 *   string — the project name
 *   error  — ErrNotProject when path is the workspace itself, lies outside it,
 *            or is not inside a directory with a foulpapers.yaml
 *
 * Example:
 *   name, err := ws.ProjectAt("Articles/Go/notes.md") // "Articles/Go"
 */
func (ws *Workspace) ProjectAt(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(ws.Root, abs)
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("%w: %s is not inside a project of %s", ErrNotProject, path, ws.Root)
	}
	for dir := filepath.ToSlash(rel); dir != "." && dir != "/"; dir = pathDir(dir) {
		if ws.isProject(dir) {
			return dir, nil
		}
	}
	return "", fmt.Errorf("%w: no %s at or above %s", ErrNotProject, ProjectMarker, path)
}

// pathDir is path.Dir for slash-separated names.
func pathDir(p string) string { return path.Dir(p) }

/** Project checks that name is a project of the workspace.
 *
 * Parameters:
 *   name (string) — a project name as ProjectAt returns it: a path beneath
 *                   the workspace, with forward slashes
 *
 * Returns:
 *   error — ErrNotProject when name is not a directory there holding a
 *           foulpapers.yaml
 *
 * Example:
 *   err := ws.Project("Articles/Go")
 */
func (ws *Workspace) Project(name string) error {
	if !filepath.IsLocal(filepath.FromSlash(name)) || !ws.isProject(name) {
		return fmt.Errorf("%w: %q has no %s in %s", ErrNotProject, name, ProjectMarker, ws.Root)
	}
	return nil
}

// markerText is what a new foulpapers.yaml holds. Its contents are not read
// yet; the file's presence is what makes the directory a project.
const markerText = "# A Foul Papers project.\n"

/** NewProject makes dir a project by writing a foulpapers.yaml in it, creating
 * the directory when it is missing. It never overwrites one.
 *
 * Parameters:
 *   dir (string) — the directory, absolute or relative to the current
 *                  directory
 *
 * Returns:
 *   string — the project name
 *   error  — ErrNotProject when dir is the workspace itself or lies outside it,
 *            fs.ErrExist when it is already a project or a file is in the way
 *
 * Example:
 *   name, err := ws.NewProject("Articles/Go") // "Articles/Go"
 */
func (ws *Workspace) NewProject(dir string) (string, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(ws.Root, abs)
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("%w: %s is not beneath the workspace %s", ErrNotProject, dir, ws.Root)
	}
	if fi, err := os.Stat(abs); err == nil && !fi.IsDir() {
		return "", fmt.Errorf("%s is not a directory: %w", dir, fs.ErrExist)
	}
	if err := os.MkdirAll(abs, 0o755); err != nil {
		if errors.Is(err, syscall.ENOTDIR) {
			return "", fmt.Errorf("%s: a file is in the way: %w", dir, fs.ErrExist)
		}
		return "", err
	}
	f, err := os.OpenFile(filepath.Join(abs, ProjectMarker), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return "", err
	}
	_, err = f.WriteString(markerText)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return filepath.ToSlash(rel), err
}

// projectID returns the kb project id for name, creating the row when create
// is set. Without create an unknown project yields 0.
func (ws *Workspace) projectID(name string, create bool) (int64, error) {
	if err := ws.Project(name); err != nil {
		return 0, err
	}
	p, err := ws.kb.ProjectByName(name)
	if err != nil {
		return 0, err
	}
	if p != nil {
		return p.ID, nil
	}
	if !create {
		return 0, nil
	}
	return ws.kb.AddProject(name, "")
}

/** Ingest indexes manuscript files. Each file goes to the project it lives in,
 * and is stored under its path relative to the workspace root, so the index
 * stays valid where the workspace sits elsewhere. An unchanged file is skipped
 * but its story events are still rebuilt. Every file is tried; the first error
 * is returned with the results gathered so far.
 *
 * Parameters:
 *   paths (...string) — Fountain or Markdown files, absolute or relative to
 *                       the current directory
 *
 * Returns:
 *   []knowledge.DocumentIngestResult — one result per file ingested
 *   error                            — the first failure, if any
 *
 * Example:
 *   res, err := ws.Ingest("the-long-fire/act1.fountain")
 */
func (ws *Workspace) Ingest(paths ...string) ([]knowledge.DocumentIngestResult, error) {
	type job struct {
		arg          int
		rel, project string
	}
	var jobs []job
	errs := make([]error, len(paths)) // by argument, so failures keep their order
	for i, p := range paths {
		project, err := ws.ProjectAt(p)
		if err != nil {
			errs[i] = err
			continue
		}
		abs, _ := filepath.Abs(p)
		rel, _ := filepath.Rel(ws.Root, abs)
		jobs = append(jobs, job{i, rel, project})
	}

	var results []knowledge.DocumentIngestResult
	if err := ws.inRoot(func() {
		for _, j := range jobs {
			id, err := ws.projectID(j.project, true)
			if err == nil {
				var r knowledge.DocumentIngestResult
				if r, err = ws.kb.IngestDocument(id, j.rel, knowledge.DocumentIngestOptions{}); err == nil {
					results = append(results, r)
					continue
				}
			}
			errs[j.arg] = fmt.Errorf("%s: %w", j.rel, err)
		}
	}); err != nil {
		return nil, err
	}
	return results, errors.Join(errs...)
}

/** Scenes returns the project's scenes in manuscript order. A project with
 * nothing ingested has none.
 *
 * Parameters:
 *   project (string) — the project name
 *
 * Returns:
 *   []knowledge.TimelineEntry — one entry per scene
 *   error                     — ErrNotProject, or a database failure
 *
 * Example:
 *   scenes, err := ws.Scenes("the-long-fire")
 */
func (ws *Workspace) Scenes(project string) ([]knowledge.TimelineEntry, error) {
	id, err := ws.projectID(project, false)
	if err != nil || id == 0 {
		return nil, err
	}
	return ws.kb.StoryTimeline(id, true)
}

/** Timeline returns the project's scenes in story time. A scene whose order is
 * not established is marked Unordered, never guessed.
 *
 * Parameters:
 *   project (string) — the project name
 *
 * Returns:
 *   []knowledge.TimelineEntry — one entry per scene
 *   error                     — ErrNotProject, or a database failure
 *
 * Example:
 *   tl, err := ws.Timeline("the-long-fire")
 */
func (ws *Workspace) Timeline(project string) ([]knowledge.TimelineEntry, error) {
	id, err := ws.projectID(project, false)
	if err != nil || id == 0 {
		return nil, err
	}
	return ws.kb.StoryTimeline(id, false)
}

/** Check returns the advisory continuity findings for the project. It changes
 * nothing.
 *
 * Parameters:
 *   project (string) — the project name
 *
 * Returns:
 *   []knowledge.StoryFinding — findings, file problems first
 *   error                    — ErrNotProject, or a database failure
 *
 * Example:
 *   findings, err := ws.Check("the-long-fire")
 */
func (ws *Workspace) Check(project string) ([]knowledge.StoryFinding, error) {
	id, err := ws.projectID(project, false)
	if err != nil || id == 0 {
		return nil, err
	}
	var findings []knowledge.StoryFinding
	if rerr := ws.inRoot(func() { findings, err = ws.kb.StoryCheck(id) }); rerr != nil {
		return nil, rerr
	}
	return findings, err
}
