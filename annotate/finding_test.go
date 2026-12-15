package annotate

import (
	"testing"
	"time"
)

// scene builds the sentences of one scene from plain strings, as Split would.
func scene(texts ...string) []Sentence {
	var out []Sentence
	pos := 0
	for _, t := range texts {
		out = append(out, Sentence{Text: t, Start: pos, End: pos + len(t)})
		pos += len(t) + 1
	}
	return out
}

// decide makes the current decision for a finding.
func decide(f Finding, value string) Decision {
	return Decision{ID: f.ID, Check: f.Check, Anchor: f.Anchor, Decision: value,
		At: time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC)}
}

func TestRaiseFillsAnchorAndID(t *testing.T) {
	ss := scene("One.", "Two is very odd.", "Three.")
	f := Raise("filler", "s1", ss, 1, "filler word: very")
	if f.Check != "filler" || f.Scene != "s1" || f.Message != "filler word: very" {
		t.Errorf("fields not carried: %+v", f)
	}
	if f.Sentence != "Two is very odd." || f.Start != ss[1].Start || f.End != ss[1].End {
		t.Errorf("sentence or span wrong: %+v", f)
	}
	want := Anchor{S: SentenceHash("Two is very odd."), C: ContextHash("One.", "Three.")}
	if f.Anchor != want {
		t.Errorf("anchor = %+v, want %+v", f.Anchor, want)
	}
	if f.ID != FindingID("filler", want, "s1") {
		t.Errorf("id = %s, want FindingID of check, anchor and scene", f.ID)
	}
}

func TestRaiseUsesEmptyNeighbourAtSceneEdges(t *testing.T) {
	ss := scene("Only very sentence.")
	f := Raise("filler", "s1", ss, 0, "m")
	if f.Anchor.C != ContextHash("", "") {
		t.Errorf("a lone sentence should have empty neighbours")
	}
}

func TestRaiseIsStableAcrossOffsets(t *testing.T) {
	a := Raise("filler", "s1", scene("A.", "Very B.", "C."), 1, "m")
	b := Raise("filler", "s1", []Sentence{{"A.", 100, 102}, {"Very B.", 103, 110}, {"C.", 111, 113}}, 1, "m")
	if a.ID != b.ID {
		t.Errorf("a finding moved down the file changed id: %s %s", a.ID, b.ID)
	}
}

func TestResolveExactIDAttaches(t *testing.T) {
	f := Raise("filler", "s1", scene("A.", "Very B.", "C."), 1, "m")
	res := Resolve([]Finding{f}, Current([]Decision{decide(f, Dismissed)}))
	if len(res.Matches) != 1 || len(res.Orphans) != 0 {
		t.Fatalf("matches=%d orphans=%d, want 1 and 0", len(res.Matches), len(res.Orphans))
	}
	m := res.Matches[0]
	if m.Finding != 0 || m.How != Attached || m.Decision.Decision != Dismissed {
		t.Errorf("match = %+v", m)
	}
}

func TestResolveNoDecisionsNoMatches(t *testing.T) {
	f := Raise("filler", "s1", scene("A.", "Very B.", "C."), 1, "m")
	res := Resolve([]Finding{f}, nil)
	if len(res.Matches) != 0 || len(res.Orphans) != 0 {
		t.Errorf("got %+v", res)
	}
}

func TestResolveNeighbourEditedStillAttaches(t *testing.T) {
	// Step 1: the sentence is unchanged in the same scene, only a neighbour moved.
	old := Raise("filler", "s1", scene("A.", "Very B.", "C."), 1, "m")
	now := Raise("filler", "s1", scene("A changed.", "Very B.", "C."), 1, "m")
	res := Resolve([]Finding{now}, Current([]Decision{decide(old, Dismissed)}))
	if len(res.Matches) != 1 || res.Matches[0].How != Attached {
		t.Fatalf("got %+v", res)
	}
}

func TestResolveSentenceEditedIsDrifted(t *testing.T) {
	// Step 2: the neighbours match, the sentence between them changed.
	old := Raise("filler", "s1", scene("A.", "Very B.", "C."), 1, "m")
	now := Raise("filler", "s1", scene("A.", "Very, very B.", "C."), 1, "m")
	res := Resolve([]Finding{now}, Current([]Decision{decide(old, Dismissed)}))
	if len(res.Matches) != 1 || res.Matches[0].How != Drifted {
		t.Fatalf("got %+v", res)
	}
	if len(res.Orphans) != 0 {
		t.Errorf("orphans = %d, want 0", len(res.Orphans))
	}
}

func TestResolveMovedToOtherSceneAttachesWhenUnique(t *testing.T) {
	old := Raise("filler", "s1", scene("A.", "Very B.", "C."), 1, "m")
	now := Raise("filler", "s2", scene("X.", "Very B.", "Y."), 1, "m")
	res := Resolve([]Finding{now}, Current([]Decision{decide(old, Dismissed)}))
	if len(res.Matches) != 1 || res.Matches[0].How != Moved {
		t.Fatalf("got %+v", res)
	}
}

func TestResolveMovedButAmbiguousIsOrphan(t *testing.T) {
	old := Raise("filler", "s1", scene("A.", "Very B.", "C."), 1, "m")
	n1 := Raise("filler", "s2", scene("X.", "Very B.", "Y."), 1, "m")
	n2 := Raise("filler", "s3", scene("P.", "Very B.", "Q."), 1, "m")
	res := Resolve([]Finding{n1, n2}, Current([]Decision{decide(old, Dismissed)}))
	if len(res.Matches) != 0 || len(res.Orphans) != 1 {
		t.Fatalf("got %+v", res)
	}
}

func TestResolveSentenceGoneIsOrphan(t *testing.T) {
	old := Raise("filler", "s1", scene("A.", "Very B.", "C."), 1, "m")
	now := Raise("filler", "s1", scene("Totally.", "Different.", "Text."), 1, "m")
	res := Resolve([]Finding{now}, Current([]Decision{decide(old, Dismissed)}))
	if len(res.Matches) != 0 || len(res.Orphans) != 1 || res.Orphans[0].ID != old.ID {
		t.Fatalf("got %+v", res)
	}
}

func TestResolveNeverCrossesChecks(t *testing.T) {
	old := Raise("filler", "s1", scene("A.", "Very B.", "C."), 1, "m")
	now := Raise("passive", "s1", scene("A.", "Very B.", "C."), 1, "m")
	res := Resolve([]Finding{now}, Current([]Decision{decide(old, Dismissed)}))
	if len(res.Matches) != 0 || len(res.Orphans) != 1 {
		t.Fatalf("a filler decision attached to a passive finding: %+v", res)
	}
}

func TestResolveExactBeatsFuzzy(t *testing.T) {
	// Two decisions, two findings; the exact match is not stolen by a looser one.
	a := Raise("filler", "s1", scene("A.", "Very B.", "C."), 1, "m")
	b := Raise("filler", "s1", scene("D.", "Very B.", "E."), 1, "m")
	da, db := decide(a, Dismissed), decide(b, Accepted)
	// findings listed in the opposite order to the decisions
	res := Resolve([]Finding{b, a}, Current([]Decision{da, db}))
	if len(res.Matches) != 2 {
		t.Fatalf("matches = %d, want 2", len(res.Matches))
	}
	for _, m := range res.Matches {
		f := []Finding{b, a}[m.Finding]
		if m.Decision.ID != f.ID || m.How != Attached {
			t.Errorf("decision %s attached to finding %s as %s", m.Decision.ID, f.ID, m.How)
		}
	}
}

func TestResolveFindingTakesOneDecision(t *testing.T) {
	// Two decisions that both fit one finding: one attaches, the other is an orphan.
	old1 := Raise("filler", "s1", scene("A.", "Very B.", "C."), 1, "m")
	old2 := Raise("filler", "s1", scene("Z.", "Very B.", "Y."), 1, "m")
	now := Raise("filler", "s1", scene("Q.", "Very B.", "R."), 1, "m")
	ds := []Decision{decide(old1, Dismissed), decide(old2, Accepted)}
	res := Resolve([]Finding{now}, Current(ds))
	if len(res.Matches) != 1 || len(res.Orphans) != 1 {
		t.Fatalf("got %+v", res)
	}
}

func TestResolveOutputOrderIsStable(t *testing.T) {
	var ds []Decision
	for _, w := range []string{"One", "Two", "Three", "Four"} {
		old := Raise("filler", "s1", scene("X.", "Gone "+w+".", "Y."), 1, "m")
		d := decide(old, Dismissed)
		ds = append(ds, d)
	}
	first := Resolve(nil, Current(ds)).Orphans
	for i := 0; i < 20; i++ {
		again := Resolve(nil, Current(ds)).Orphans
		for j := range first {
			if first[j].ID != again[j].ID {
				t.Fatalf("orphan order changed between runs")
			}
		}
	}
}
