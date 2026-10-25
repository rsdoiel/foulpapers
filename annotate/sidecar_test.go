package annotate

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func dec(id, decision string, at string) Decision {
	ts, err := time.Parse(time.RFC3339, at)
	if err != nil {
		panic(err)
	}
	return Decision{ID: id, Check: "passive", Anchor: Anchor{S: "s", C: "c"}, Decision: decision, At: ts}
}

func TestSidecarPath(t *testing.T) {
	if got := SidecarPath("Articles/Go/ch03.md"); got != "Articles/Go/ch03.md.fp" {
		t.Errorf("SidecarPath = %q", got)
	}
}

func TestReadSidecarMissingFileIsEmpty(t *testing.T) {
	ds, err := ReadSidecar(filepath.Join(t.TempDir(), "none.md.fp"))
	if err != nil || len(ds) != 0 {
		t.Errorf("got %v, %v; want no decisions and no error", ds, err)
	}
}

func TestAppendThenRead(t *testing.T) {
	p := filepath.Join(t.TempDir(), "ch.md.fp")
	d1 := dec("a", "dismissed", "2026-10-21T14:03:11Z")
	d1.Note = "voice choice"
	d2 := dec("b", "accepted", "2026-10-21T14:04:00Z")
	for _, d := range []Decision{d1, d2} {
		if err := AppendDecision(p, d); err != nil {
			t.Fatal(err)
		}
	}
	raw, _ := os.ReadFile(p)
	if n := strings.Count(string(raw), "\n"); n != 2 {
		t.Errorf("file has %d lines, want 2:\n%s", n, raw)
	}
	if !strings.Contains(string(raw), `"at":"2026-10-21T14:03:11Z"`) {
		t.Errorf("timestamp not RFC 3339 UTC:\n%s", raw)
	}
	got, err := ReadSidecar(p)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Note != "voice choice" || got[1].ID != "b" {
		t.Errorf("read back %+v", got)
	}
}

func TestAppendStoresUTC(t *testing.T) {
	p := filepath.Join(t.TempDir(), "ch.md.fp")
	d := dec("a", "accepted", "2026-10-21T14:03:11Z")
	d.At = d.At.In(time.FixedZone("PDT", -7*3600))
	if err := AppendDecision(p, d); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(p)
	if !strings.Contains(string(raw), `"at":"2026-10-21T14:03:11Z"`) {
		t.Errorf("not written in UTC:\n%s", raw)
	}
}

func TestAppendRejectsBadDecision(t *testing.T) {
	p := filepath.Join(t.TempDir(), "ch.md.fp")
	err := AppendDecision(p, dec("a", "maybe", "2026-10-21T14:03:11Z"))
	if !errors.Is(err, ErrInvalid) {
		t.Errorf("err = %v, want ErrInvalid", err)
	}
	if _, statErr := os.Stat(p); statErr == nil {
		t.Error("a sidecar was created for an invalid decision")
	}
}

func TestAppendRepairsMissingTrailingNewline(t *testing.T) {
	// a union merge or a hand edit can leave the last line unterminated
	p := filepath.Join(t.TempDir(), "ch.md.fp")
	line := `{"id":"a","check":"passive","anchor":{"s":"s","c":"c"},"decision":"accepted","at":"2026-10-21T14:03:11Z"}`
	if err := os.WriteFile(p, []byte(line), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := AppendDecision(p, dec("b", "dismissed", "2026-10-21T15:00:00Z")); err != nil {
		t.Fatal(err)
	}
	got, err := ReadSidecar(p)
	if err != nil || len(got) != 2 {
		t.Fatalf("got %v, %v; want two decisions", got, err)
	}
}

func TestReadSidecarSkipsBlankLines(t *testing.T) {
	p := filepath.Join(t.TempDir(), "ch.md.fp")
	line := `{"id":"a","check":"passive","anchor":{"s":"s","c":"c"},"decision":"accepted","at":"2026-10-21T14:03:11Z"}`
	if err := os.WriteFile(p, []byte("\n"+line+"\n\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := ReadSidecar(p)
	if err != nil || len(got) != 1 {
		t.Errorf("got %v, %v", got, err)
	}
}

func TestReadSidecarMalformedNamesTheLine(t *testing.T) {
	p := filepath.Join(t.TempDir(), "ch.md.fp")
	good := `{"id":"a","check":"passive","anchor":{"s":"s","c":"c"},"decision":"accepted","at":"2026-10-21T14:03:11Z"}`
	if err := os.WriteFile(p, []byte(good+"\n{not json\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := ReadSidecar(p)
	if !errors.Is(err, ErrMalformed) {
		t.Fatalf("err = %v, want ErrMalformed", err)
	}
	if !strings.Contains(err.Error(), ":2:") {
		t.Errorf("error does not name line 2: %v", err)
	}
}

func TestReadSidecarRejectsUnknownDecision(t *testing.T) {
	p := filepath.Join(t.TempDir(), "ch.md.fp")
	bad := `{"id":"a","check":"passive","anchor":{"s":"s","c":"c"},"decision":"maybe","at":"2026-10-21T14:03:11Z"}`
	if err := os.WriteFile(p, []byte(bad+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadSidecar(p); !errors.Is(err, ErrMalformed) {
		t.Errorf("err = %v, want ErrMalformed", err)
	}
}

func TestCurrentLatestByTimeThenFileOrder(t *testing.T) {
	ds := []Decision{
		dec("a", "accepted", "2026-10-21T14:00:00Z"),
		dec("b", "accepted", "2026-10-21T14:00:00Z"),
		dec("a", "dismissed", "2026-10-21T15:00:00Z"), // later time wins
		dec("b", "dismissed", "2026-10-21T14:00:00Z"), // tie: later in file wins
		dec("a", "reopened", "2026-10-21T13:00:00Z"),  // older line after a newer one: loses
	}
	cur := Current(ds)
	if len(cur) != 2 {
		t.Fatalf("len = %d, want 2", len(cur))
	}
	if cur["a"].Decision != "dismissed" {
		t.Errorf("a = %s, want dismissed", cur["a"].Decision)
	}
	if cur["b"].Decision != "dismissed" {
		t.Errorf("b = %s, want dismissed (tie goes to file order)", cur["b"].Decision)
	}
}

func TestUnionMergedFileReadsDeterministically(t *testing.T) {
	// what git's union driver leaves: both sides' lines, concatenated
	p := filepath.Join(t.TempDir(), "ch.md.fp")
	ours := dec("a", "dismissed", "2026-10-21T14:00:00Z")
	theirs := dec("a", "accepted", "2026-10-22T09:00:00Z")
	for _, d := range []Decision{theirs, ours} { // order in file is the reverse of time
		if err := AppendDecision(p, d); err != nil {
			t.Fatal(err)
		}
	}
	ds, _ := ReadSidecar(p)
	if got := Current(ds)["a"].Decision; got != "accepted" {
		t.Errorf("got %s, want the later decision (accepted)", got)
	}
}
