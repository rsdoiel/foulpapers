package annotate

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"time"
)

/** ErrInvalid is wrapped by errors for a decision that cannot be written: an
 * unknown decision value, or a missing id, check or time. It is a bad value.
 */
var ErrInvalid = errors.New("invalid decision")

/** ErrMalformed is wrapped by errors for a sidecar line that cannot be read.
 * The file is content the tool reads, so it is a data error.
 */
var ErrMalformed = errors.New("malformed sidecar")

/** Decision values the writer can record about a finding. */
const (
	Accepted  = "accepted"
	Dismissed = "dismissed"
	Reopened  = "reopened"
)

/** Decision is one line of a sidecar: the writer's decision about one finding.
 * A finding's span, message and severity are regenerated and never stored.
 *
 * Example:
 *   d := annotate.Decision{ID: id, Check: "passive", Anchor: a, Decision: annotate.Dismissed, At: time.Now()}
 *   err := annotate.AppendDecision(annotate.SidecarPath("ch03.md"), d)
 */
type Decision struct {
	ID       string    `json:"id"`
	Check    string    `json:"check"`
	Anchor   Anchor    `json:"anchor"`
	Decision string    `json:"decision"`
	Note     string    `json:"note,omitempty"`
	At       time.Time `json:"at"`
}

func (d Decision) validate() error {
	switch d.Decision {
	case Accepted, Dismissed, Reopened:
	default:
		return fmt.Errorf("%w: decision %q is not accepted, dismissed or reopened", ErrInvalid, d.Decision)
	}
	if d.ID == "" || d.Check == "" {
		return fmt.Errorf("%w: id and check are required", ErrInvalid)
	}
	if d.At.IsZero() {
		return fmt.Errorf("%w: time is required", ErrInvalid)
	}
	return nil
}

/** SidecarPath is the sidecar for a manuscript: the same path with .fp added.
 *
 * Parameters:
 *   manuscript (string) — path of the manuscript file
 *
 * Returns:
 *   string — path of its sidecar
 *
 * Example:
 *   annotate.SidecarPath("ch03.md") // "ch03.md.fp"
 */
func SidecarPath(manuscript string) string { return manuscript + ".fp" }

/** ReadSidecar reads every decision in a sidecar, in file order. A missing file
 * is an empty sidecar, not an error. Blank lines are skipped. A line that is not
 * a valid decision gives an error wrapping ErrMalformed that names the file and
 * line.
 *
 * Parameters:
 *   path (string) — path of the .fp file
 *
 * Returns:
 *   []Decision — the decisions in file order
 *   error — nil, or ErrMalformed, or the error from opening or reading the file
 *
 * Example:
 *   ds, err := annotate.ReadSidecar("ch03.md.fp")
 *   cur := annotate.Current(ds)
 */
func ReadSidecar(path string) ([]Decision, error) {
	f, err := os.Open(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []Decision
	r := bufio.NewReader(f)
	for n := 1; ; n++ {
		line, err := r.ReadBytes('\n')
		if len(line) > 0 && len(bytes.TrimSpace(line)) > 0 {
			var d Decision
			if jerr := json.Unmarshal(line, &d); jerr != nil {
				return nil, fmt.Errorf("%s:%d: %w: %v", path, n, ErrMalformed, jerr)
			}
			if verr := d.validate(); verr != nil {
				return nil, fmt.Errorf("%s:%d: %w: %v", path, n, ErrMalformed, verr)
			}
			out = append(out, d)
		}
		if err == io.EOF {
			return out, nil
		}
		if err != nil {
			return nil, err
		}
	}
}

/** AppendDecision adds one decision to the end of a sidecar, creating the file
 * if need be. The sidecar is append-only and is never rewritten in place. The
 * time is stored in UTC to the second. If the file does not end in a newline
 * (a hand edit can leave it so) one is added first, so the new line stands alone.
 * An invalid decision writes nothing and returns an error wrapping ErrInvalid.
 *
 * Parameters:
 *   path (string) — path of the .fp file
 *   d (Decision) — the decision to record
 *
 * Returns:
 *   error — nil, or ErrInvalid, or the error from writing the file
 *
 * Example:
 *   err := annotate.AppendDecision("ch03.md.fp", d)
 */
func AppendDecision(path string, d Decision) error {
	if err := d.validate(); err != nil {
		return err
	}
	d.At = d.At.UTC().Truncate(time.Second)
	line, err := json.Marshal(d)
	if err != nil {
		return err
	}
	line = append(line, '\n')
	f, err := os.OpenFile(path, os.O_RDWR|os.O_APPEND|os.O_CREATE, 0o644)
	if err != nil {
		return err
	}
	if st, err := f.Stat(); err == nil && st.Size() > 0 {
		last := make([]byte, 1)
		if _, err := f.ReadAt(last, st.Size()-1); err == nil && last[0] != '\n' {
			line = append([]byte{'\n'}, line...)
		}
	}
	// one Write, so a concurrent append cannot interleave inside the line
	if _, err := f.Write(line); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

/** Current resolves a sidecar to the decision in force for each finding id: the
 * line with the latest time, and where times are equal the one later in the
 * file (DR-0001). This is what makes a union-merged file read the same on every
 * machine.
 *
 * Parameters:
 *   ds ([]Decision) — decisions in file order, as ReadSidecar returns them
 *
 * Returns:
 *   map[string]Decision — the decision in force, keyed by finding id
 *
 * Example:
 *   cur := annotate.Current(ds)
 *   if cur[id].Decision == annotate.Dismissed { ... }
 */
func Current(ds []Decision) map[string]Decision {
	cur := make(map[string]Decision, len(ds))
	for _, d := range ds {
		if old, ok := cur[d.ID]; !ok || !d.At.Before(old.At) {
			cur[d.ID] = d
		}
	}
	return cur
}
