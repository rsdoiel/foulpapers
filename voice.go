package foulpapers

import (
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/rsdoiel/foulpapers/annotate"
)

// A published piece counts towards the usual range when it has voiceWords
// words or more, and there is a range when voicePieces pieces count.
const (
	voiceWords  = 300
	voicePieces = 10
)

/** ErrNotMarkdown is returned by Voice for anything but a Markdown file. It is
 * a bad value on the command line.
 */
var ErrNotMarkdown = errors.New("not a Markdown file")

/** VoiceLine is one measure of a file beside the usual range, the 5th to 95th
 * percentile of the published pieces. Low and High are zero when there is no
 * range.
 */
type VoiceLine struct {
	Measure          string
	Value, Low, High float64
}

/** VoiceReport compares a file with the published pieces of its project. */
type VoiceReport struct {
	Words    int         // words in the file
	Pieces   int         // published pieces long enough to count
	Needed   int         // pieces needed for a range
	Shortest int         // words a piece needs, and below which a file is short
	Lines    []VoiceLine // empty when the file has no prose
}

/** HasRange reports whether there was enough published writing to compare
 * with.
 */
func (r VoiceReport) HasRange() bool { return r.Pieces >= r.Needed }

/** Voice measures a Markdown file and sets it beside the usual range of the
 * other published pieces in its project (DR-0004). It raises no findings and
 * changes nothing.
 *
 * Parameters:
 *   file (string) — a Markdown file in a project, absolute or relative to the
 *                   current directory
 *
 * Returns:
 *   VoiceReport — the measures, with ranges when HasRange
 *   error       — ErrNotMarkdown, ErrNotProject, or a failure to read
 *
 * Example:
 *   r, err := ws.Voice("Articles/Go/draft.md")
 */
func (ws *Workspace) Voice(file string) (VoiceReport, error) {
	r := VoiceReport{Needed: voicePieces, Shortest: voiceWords}
	info, err := os.Stat(file)
	if err != nil {
		return r, err
	}
	ext := strings.ToLower(path.Ext(file))
	if info.IsDir() || (ext != ".md" && ext != ".markdown") {
		return r, fmt.Errorf("%w: %s", ErrNotMarkdown, file)
	}
	project, err := ws.ProjectAt(file)
	if err != nil {
		return r, err
	}
	src, err := os.ReadFile(file)
	if err != nil {
		return r, err
	}
	target := annotate.Measure(annotate.Markdown(src))
	r.Words = target.Words

	pieces, _, err := ws.manuscripts(project)
	if err != nil {
		return r, err
	}
	var published [][]float64
	for _, rel := range pieces {
		full := filepath.Join(ws.Root, filepath.FromSlash(rel))
		other, err := os.Stat(full)
		if err != nil {
			return r, err
		}
		if os.SameFile(info, other) {
			continue
		}
		b, err := os.ReadFile(full)
		if err != nil {
			return r, err
		}
		if m := annotate.Markdown(b); m.Status == "published" {
			if p := annotate.Measure(m); p.Words >= voiceWords {
				published = append(published, p.Values)
			}
		}
	}
	r.Pieces = len(published)

	for i, v := range target.Values {
		line := VoiceLine{Measure: annotate.Measures[i], Value: v}
		if r.HasRange() {
			column := make([]float64, len(published))
			for j, values := range published {
				column[j] = values[i]
			}
			slices.Sort(column)
			at := func(p float64) float64 { return column[int(p*float64(len(column)-1)+0.5)] }
			line.Low, line.High = at(0.05), at(0.95)
		}
		r.Lines = append(r.Lines, line)
	}
	return r, nil
}
