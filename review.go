package foulpapers

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/rsdoiel/foulpapers/annotate"
)

/** ErrNoFinding is returned by Decide for an id the project's manuscripts do
 * not raise now. It is a bad value on the command line.
 */
var ErrNoFinding = errors.New("no such finding")

/** ErrOutsideProject is returned by Findings for a path that is not part of
 * the project being reviewed. It is a bad value on the command line.
 */
var ErrOutsideProject = errors.New("outside the project")

/** Item is a finding in a manuscript and where the writer's decision leaves it.
 * State is empty for no decision, annotate.Accepted, annotate.Dismissed, or
 * annotate.Drifted when a dismissed sentence has since been edited.
 */
type Item struct {
	annotate.Finding
	Path  string // relative to the workspace, with forward slashes
	Line  int
	Text  string // the sentence as written, on one line
	State string
}

/** Open reports whether the finding still needs the writer. Only a dismissal
 * closes one; an accepted finding stays open until the text changes.
 */
func (it Item) Open() bool { return it.State != annotate.Dismissed }

/** Report is what Findings read and raised. */
type Report struct {
	Items      []Item
	Skipped    int  // Markdown files left out for their status
	Fountain   int  // Fountain files, which have no checks yet
	NoSpelling bool // hunspell is missing, so spelling was not checked
}

/** WordList is a file in a project's directory naming words the spelling check
 * accepts there, one to a line. Blank lines and lines starting with # are
 * ignored. It adds to the writer's own dictionaries and never replaces them.
 */
const WordList = "foulpapers.words"

// knownWords reads a project's WordList, which need not exist.
func (ws *Workspace) knownWords(project string) (map[string]bool, error) {
	b, err := os.ReadFile(filepath.Join(ws.Root, filepath.FromSlash(project), WordList))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	known := map[string]bool{}
	for _, line := range strings.Split(string(b), "\n") {
		if w := strings.TrimSpace(line); w != "" && !strings.HasPrefix(w, "#") {
			known[strings.ReplaceAll(w, "’", "'")] = true
		}
	}
	return known, nil
}

/** Decided says what Decide wrote. */
type Decided struct {
	Sidecar        string // relative to the workspace
	AddedAttribute bool   // the union merge line was added to .gitattributes
}

// selected returns the workspace-relative form of each path, which must exist
// and belong to project.
func (ws *Workspace) selected(project string, under []string) ([]string, error) {
	var out []string
	for _, p := range under {
		if _, err := os.Stat(p); err != nil {
			return nil, err
		}
		if owner, err := ws.ProjectAt(p); err != nil || owner != project {
			return nil, fmt.Errorf("%w: %s is not part of %s", ErrOutsideProject, p, project)
		}
		abs, err := filepath.Abs(p)
		if err != nil {
			return nil, err
		}
		rel, err := filepath.Rel(ws.Root, abs)
		if err != nil {
			return nil, err
		}
		out = append(out, filepath.ToSlash(rel))
	}
	return out, nil
}

// within reports whether rel is one of the selected paths or beneath one. An
// empty selection holds everything.
func within(rel string, selected []string) bool {
	for _, s := range selected {
		if rel == s || strings.HasPrefix(rel, s+"/") {
			return true
		}
	}
	return len(selected) == 0
}

// manuscripts lists the project's files by extension, leaving out hidden
// directories and nested projects, and anything not within under.
func (ws *Workspace) manuscripts(project string, under ...string) (markdown []string, fountain int, err error) {
	if err := ws.Project(project); err != nil {
		return nil, 0, err
	}
	only, err := ws.selected(project, under)
	if err != nil {
		return nil, 0, err
	}
	top := filepath.Join(ws.Root, filepath.FromSlash(project))
	err = filepath.WalkDir(top, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(ws.Root, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		hidden := strings.HasPrefix(d.Name(), ".")
		if d.IsDir() {
			if p != top && (hidden || ws.isProject(rel)) {
				return fs.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() || hidden || !within(rel, only) {
			return nil
		}
		switch strings.ToLower(path.Ext(rel)) {
		case ".md", ".markdown":
			markdown = append(markdown, rel)
		case ".fountain":
			fountain++
		}
		return nil
	})
	return markdown, fountain, err
}

/** Findings ingests the project's manuscripts, runs the checks on them and
 * applies each sidecar. Only Markdown with a reviewable status is read
 * (DR-0002).
 *
 * Parameters:
 *   project (string)    — the project name
 *   under   (...string) — files or directories of the project to keep to,
 *                         absolute or relative to the current directory;
 *                         none reads the whole project
 *
 * Returns:
 *   Report — findings in file and text order, with the files left out
 *   error  — ErrNotProject, ErrOutsideProject, annotate.ErrMalformed for a
 *            bad sidecar, or a failure to read or ingest
 *
 * Example:
 *   r, err := ws.Findings("Articles/Go")
 */
func (ws *Workspace) Findings(project string, under ...string) (Report, error) {
	var r Report
	files, fountain, err := ws.manuscripts(project, under...)
	if err != nil {
		return r, err
	}
	r.Fountain = fountain
	known, err := ws.knownWords(project)
	if err != nil {
		return r, err
	}
	// read everything first: hunspell is slow to start, so it is asked once
	type manuscript struct {
		rel, full string
		src       []byte
		m         annotate.Manuscript
	}
	var reviewed []manuscript
	var words []annotate.Sentence
	for _, rel := range files {
		full := filepath.Join(ws.Root, filepath.FromSlash(rel))
		src, err := os.ReadFile(full)
		if err != nil {
			return r, err
		}
		m := annotate.Markdown(src)
		if !annotate.Reviewable(m.Status) {
			r.Skipped++
			continue
		}
		reviewed = append(reviewed, manuscript{rel, full, src, m})
		for _, sc := range m.Scenes {
			words = append(words, sc.Sentences...)
		}
	}

	ask := slices.DeleteFunc(annotate.Words(words), func(w string) bool { return known[w] })
	bad, err := annotate.Misspelled(ask)
	if errors.Is(err, annotate.ErrNoHunspell) {
		r.NoSpelling = len(reviewed) > 0
	} else if err != nil {
		return r, err
	}

	var ingest []string
	for _, file := range reviewed {
		rel, full, src, m := file.rel, file.full, file.src, file.m
		ingest = append(ingest, full)

		// one finding per id: identical sentences with identical neighbours
		// cannot be told apart by a decision
		seen := map[string]bool{}
		var found []annotate.Finding
		for _, sc := range m.Scenes {
			raised := append(annotate.Check(sc.ID, sc.Sentences), annotate.Spelling(sc.ID, sc.Sentences, bad)...)
			slices.SortStableFunc(raised, func(a, b annotate.Finding) int { return a.Start - b.Start })
			for _, f := range raised {
				if !seen[f.ID] {
					seen[f.ID] = true
					found = append(found, f)
				}
			}
		}
		decisions, err := annotate.ReadSidecar(annotate.SidecarPath(full))
		if err != nil {
			return r, err
		}
		items := make([]Item, len(found))
		for i, f := range found {
			items[i] = Item{Finding: f, Path: rel, Line: 1 + bytes.Count(src[:f.Start], []byte("\n")),
				Text: strings.Join(strings.Fields(string(src[f.Start:f.End])), " ")}
		}
		for _, match := range annotate.Resolve(found, annotate.Current(decisions)).Matches {
			it := &items[match.Finding]
			switch match.Decision.Decision {
			case annotate.Accepted:
				it.State = annotate.Accepted
			case annotate.Dismissed:
				it.State = annotate.Dismissed
				if match.How == annotate.Drifted {
					it.State = annotate.Drifted
				}
			}
		}
		r.Items = append(r.Items, items...)
	}
	if len(ingest) > 0 {
		if _, err := ws.Ingest(ingest...); err != nil {
			return r, err
		}
	}
	return r, nil
}

/** Decide records the writer's decision about one finding in the sidecar beside
 * its manuscript. The first sidecar in a project also adds the union merge line
 * to the project's .gitattributes (DR-0001).
 *
 * Parameters:
 *   project  (string) — the project name
 *   id       (string) — a finding id as Findings gives it
 *   decision (string) — annotate.Accepted or annotate.Dismissed
 *   note     (string) — the writer's words, may be empty
 *
 * Returns:
 *   Decided — what was written
 *   error   — ErrNoFinding, annotate.ErrInvalid, or as Findings
 *
 * Example:
 *   d, err := ws.Decide("Articles/Go", id, annotate.Dismissed, "voice")
 */
func (ws *Workspace) Decide(project, id, decision, note string) (Decided, error) {
	var d Decided
	if decision != annotate.Accepted && decision != annotate.Dismissed {
		return d, fmt.Errorf("%w: %q is not accepted or dismissed", annotate.ErrInvalid, decision)
	}
	r, err := ws.Findings(project)
	if err != nil {
		return d, err
	}
	for _, it := range r.Items {
		if it.ID != id {
			continue
		}
		sidecar := annotate.SidecarPath(it.Path)
		err := annotate.AppendDecision(filepath.Join(ws.Root, filepath.FromSlash(sidecar)), annotate.Decision{
			ID: id, Check: it.Check, Anchor: it.Anchor, Decision: decision, Note: note, At: time.Now(),
		})
		if err != nil {
			return d, err
		}
		d.Sidecar = sidecar
		d.AddedAttribute, err = addUnionMerge(filepath.Join(ws.Root, filepath.FromSlash(project), ".gitattributes"))
		return d, err
	}
	return d, fmt.Errorf("%w: %s in %s", ErrNoFinding, id, project)
}

// addUnionMerge appends the sidecar merge rule to file unless it is there.
func addUnionMerge(file string) (bool, error) {
	const rule = "*.fp merge=union"
	b, err := os.ReadFile(file)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return false, err
	}
	for _, line := range strings.Split(string(b), "\n") {
		if strings.TrimSpace(line) == rule {
			return false, nil
		}
	}
	if len(b) > 0 && b[len(b)-1] != '\n' {
		b = append(b, '\n')
	}
	return true, os.WriteFile(file, append(b, rule+"\n"...), 0o644)
}
