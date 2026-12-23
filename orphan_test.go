package foulpapers

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/rsdoiel/foulpapers/annotate"
)

func orphans(t *testing.T, ws *Workspace) []Orphan {
	t.Helper()
	o, err := ws.Orphans("p")
	if err != nil {
		t.Fatal(err)
	}
	return o
}

func TestOrphans_ADecisionWhoseSentenceIsGone(t *testing.T) {
	ws, root := reviewing(t)
	id := findings(t, ws).Items[0].ID
	if _, err := ws.Decide("p", id, annotate.Dismissed, "voice"); err != nil {
		t.Fatal(err)
	}
	if o := orphans(t, ws); len(o) != 0 {
		t.Fatalf("matched decision listed: %+v", o)
	}
	write(t, filepath.Join(root, "p", "a.md"), strings.Replace(draft, "very cold", "cold", 1))
	o := orphans(t, ws)
	if len(o) != 1 || o[0].Sidecar != "p/a.md.fp" || o[0].ID != id || o[0].Note != "voice" {
		t.Fatalf("orphans = %+v", o)
	}
}

func TestOrphans_AReplacedDecisionIsLeftOut(t *testing.T) {
	ws, root := reviewing(t)
	file := filepath.Join(root, "p", "a.md")
	text := "---\ndraft: true\n---\nIt began. It was very cold. It ended.\n"
	write(t, file, text)
	first := findings(t, ws).Items[0].ID
	if _, err := ws.Decide("p", first, annotate.Dismissed, ""); err != nil {
		t.Fatal(err)
	}
	write(t, file, strings.Replace(text, "very cold", "very chilly", 1))
	second := findings(t, ws).Items[0].ID
	if _, err := ws.Decide("p", second, annotate.Dismissed, ""); err != nil {
		t.Fatal(err)
	}
	if o := orphans(t, ws); len(o) != 0 {
		t.Errorf("replaced decision listed: %+v", o)
	}
	write(t, file, strings.Replace(text, "very cold", "chilly", 1))
	if o := orphans(t, ws); len(o) != 1 || o[0].ID != second {
		t.Errorf("want only the newer one: %+v", o)
	}
}

func TestOrphans_ManuscriptGoneOrNotReviewed(t *testing.T) {
	ws, root := reviewing(t)
	file := filepath.Join(root, "p", "a.md")
	if _, err := ws.Decide("p", findings(t, ws).Items[0].ID, annotate.Accepted, ""); err != nil {
		t.Fatal(err)
	}
	// a published file is not reviewed, so nothing can be said of its decisions
	write(t, file, "---\nstatus: published\n---\nNew text.\n")
	if o := orphans(t, ws); len(o) != 0 {
		t.Errorf("published: %+v", o)
	}
	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	if o := orphans(t, ws); len(o) != 1 || o[0].Sidecar != "p/a.md.fp" {
		t.Errorf("removed: %+v", o)
	}
}

func TestOrphans_SpellingIsNotJudgedWithoutHunspell(t *testing.T) {
	ws, root := reviewing(t)
	err := annotate.AppendDecision(filepath.Join(root, "p", "a.md.fp"), annotate.Decision{
		ID: "0123456789abcdef", Check: annotate.SpellingCheck, Decision: annotate.Dismissed, At: time.Now(),
		Anchor: annotate.Anchor{S: "0123456789abcdef", C: "0123456789abcdef", W: "0123456789abcdef"},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", t.TempDir())
	if o := orphans(t, ws); len(o) != 0 {
		t.Errorf("orphans = %+v", o)
	}
}
