package foulpapers

import (
	"io/fs"
	"path"
	"slices"
	"strings"

	"github.com/rsdoiel/foulpapers/annotate"
)

/** Orphan is a decision that no finding takes any more, and the sidecar that
 * holds it.
 */
type Orphan struct {
	Sidecar string // relative to the workspace
	annotate.Decision
}

// replaced reports whether a later decision of the same check was made between
// the same neighbours, as when the writer decides an edited sentence again. Of
// two made in the same second the later line is the later decision. A sentence
// with no neighbours shares that context with every other such one, so nothing
// is said to replace it.
func replaced(o annotate.Decision, all []annotate.Decision) bool {
	if o.Anchor.C == annotate.ContextHash("", "") {
		return false
	}
	line := map[string]int{}
	for i, d := range all {
		line[d.ID] = i
	}
	for _, d := range annotate.Current(all) {
		if d.ID != o.ID && d.Check == o.Check && d.Anchor.W == o.Anchor.W && d.Anchor.C == o.Anchor.C &&
			(d.At.After(o.At) || (d.At.Equal(o.At) && line[d.ID] > line[o.ID])) {
			return true
		}
	}
	return false
}

// orphansOf picks the orphans of one sidecar worth telling the writer about,
// all being every line of it. noSpelling leaves spelling decisions out, since
// that check did not run.
func orphansOf(sidecar string, orphans, all []annotate.Decision, noSpelling bool) []Orphan {
	var out []Orphan
	for _, d := range orphans {
		if d.Decision == annotate.Reopened || (noSpelling && d.Check == annotate.SpellingCheck) || replaced(d, all) {
			continue
		}
		out = append(out, Orphan{Sidecar: sidecar, Decision: d})
	}
	return out
}

/** Orphans lists the project's decisions that no finding takes any more: the
 * sentence was deleted or rewritten, the fix was made, or the manuscript is
 * gone (DR-0001). A decision that a later one replaced is left out, as are
 * those of a manuscript that is not reviewed for its status. Nothing is changed.
 *
 * Parameters:
 *   project (string) — the project name
 *
 * Returns:
 *   []Orphan — by sidecar, then in the order the decisions were made
 *   error    — as Findings
 *
 * Example:
 *   os, err := ws.Orphans("Articles")
 */
func (ws *Workspace) Orphans(project string) ([]Orphan, error) {
	r, _, err := ws.raise(project)
	if err != nil {
		return nil, err
	}
	out := r.orphans

	// sidecars whose manuscript is gone
	var sidecars []string
	manuscripts := map[string]bool{}
	err = ws.walk(project, func(rel string) {
		if path.Ext(rel) == ".fp" {
			sidecars = append(sidecars, rel)
			return
		}
		manuscripts[annotate.SidecarPath(rel)] = true
	})
	if err != nil {
		return nil, err
	}
	for _, rel := range sidecars {
		if manuscripts[rel] {
			continue
		}
		decisions, err := annotate.ReadSidecar(ws.full(rel))
		if err != nil {
			return nil, err
		}
		out = append(out, orphansOf(rel, annotate.Resolve(nil, annotate.Current(decisions)).Orphans, decisions, false)...)
	}
	slices.SortStableFunc(out, func(a, b Orphan) int { return strings.Compare(a.Sidecar, b.Sidecar) })
	return out, nil
}

// walk calls file with the workspace-relative path of each regular file of the
// project, leaving out hidden files and directories and nested projects.
func (ws *Workspace) walk(project string, file func(rel string)) error {
	if err := ws.Project(project); err != nil {
		return err
	}
	top := ws.full(project)
	return walkDir(top, func(p string, d fs.DirEntry) error {
		rel, err := ws.rel(p)
		if err != nil {
			return err
		}
		hidden := strings.HasPrefix(d.Name(), ".")
		if d.IsDir() {
			if p != top && (hidden || ws.isProject(rel)) {
				return fs.SkipDir
			}
			return nil
		}
		if d.Type().IsRegular() && !hidden {
			file(rel)
		}
		return nil
	})
}
