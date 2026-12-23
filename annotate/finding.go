package annotate

import "sort"

/** Finding is one thing a check raised about a manuscript: where it is, what it
 * says, and the anchor and id that let the writer's decision find it again.
 * Findings are regenerated on every run and never stored (DR-0001).
 *
 * Example:
 *   f := annotate.Raise("filler", "s1", sentences, 4, "filler word: very")
 *   fmt.Println(f.ID, f.Message)
 */
type Finding struct {
	ID       string // FindingID of Check, Anchor and Scene
	Check    string // the rule that raised it
	Scene    string // file-relative scene id
	Anchor   Anchor
	Sentence string // the flagged sentence as written
	Start    int    // byte offsets of the sentence in the manuscript
	End      int
	Message  string
}

/** Raise builds the finding for the sentence at index i of a scene. The anchor
 * is taken from that sentence and its neighbours inside the scene, with an empty
 * neighbour at either edge, and the id from the check, anchor and scene.
 *
 * Parameters:
 *   check (string) — the rule that raised it, such as "filler"
 *   scene (string) — the file-relative scene id
 *   sentences ([]Sentence) — every sentence of the scene, in order
 *   i (int) — index of the flagged sentence
 *   message (string) — what the writer reads
 *
 * Returns:
 *   Finding — the finding, with anchor and id filled in
 *
 * Example:
 *   f := annotate.Raise("filler", "s1", annotate.Split(text), 2, "filler word: very")
 */
func Raise(check, scene string, sentences []Sentence, i int, message string) Finding {
	var prev, next string
	if i > 0 {
		prev = sentences[i-1].Text
	}
	if i+1 < len(sentences) {
		next = sentences[i+1].Text
	}
	s := sentences[i]
	a := Anchor{S: SentenceHash(s.Text), C: ContextHash(prev, next)}
	return Finding{
		ID: FindingID(check, a, scene), Check: check, Scene: scene, Anchor: a,
		Sentence: s.Text, Start: s.Start, End: s.End, Message: message,
	}
}

/** How a decision found its finding. */
const (
	Attached = "attached" // the id matches, or the sentence is unchanged in its scene
	Drifted  = "drifted"  // the neighbours match but the sentence was edited; ask the writer once
	Moved    = "moved"    // the sentence is unchanged and now sits in one other scene
)

/** Match pairs a decision with the finding it now belongs to. Finding is an
 * index into the slice given to Resolve.
 */
type Match struct {
	Decision Decision
	Finding  int
	How      string
}

/** Resolution is the outcome of Resolve: the decisions that found a finding, in
 * finding order, and the orphans, in the order the decisions were made. An
 * orphan is kept and reported; it is never dropped and never applied elsewhere.
 */
type Resolution struct {
	Matches []Match
	Orphans []Decision
}

// sameRule reports whether a decision could be about a finding at all: the same
// check, and for a check of single words the same word.
func sameRule(f Finding, d Decision) bool {
	return f.Check == d.Check && f.Anchor.W == d.Anchor.W
}

/** Resolve attaches the writer's decisions to the findings raised now, in the
 * order DR-0001 gives. Only a finding from the same check can take a decision,
 * and a finding takes at most one. Every decision is tried at one step before
 * any is tried at the next, so a looser match never takes a finding from an
 * exact one.
 *
 *  1. The id matches, or the sentence matches in the scene the decision was
 *     made in: attached.
 *  2. The context matches and the sentence differs: drifted.
 *  3. The sentence matches in exactly one other place in the file: moved.
 *  4. Otherwise the decision is an orphan.
 *
 * The decision records hashes and not the sentence, so step 2 cannot measure how
 * much the sentence changed; the same neighbours on both sides is the test. The
 * scene a decision was made in is recovered by asking which scene gives its id.
 *
 * Parameters:
 *   findings ([]Finding) — every finding raised on the manuscript now
 *   current (map[string]Decision) — the decision in force per id, from Current
 *
 * Returns:
 *   Resolution — matched decisions and orphans
 *
 * Example:
 *   res := annotate.Resolve(findings, annotate.Current(decisions))
 *   for _, o := range res.Orphans { fmt.Println("orphan:", o.ID) }
 */
func Resolve(findings []Finding, current map[string]Decision) Resolution {
	ds := make([]Decision, 0, len(current))
	for _, d := range current {
		ds = append(ds, d)
	}
	sort.Slice(ds, func(i, j int) bool {
		if !ds[i].At.Equal(ds[j].At) {
			return ds[i].At.Before(ds[j].At)
		}
		return ds[i].ID < ds[j].ID
	})

	taken := make([]bool, len(findings))
	how := make(map[string]string) // decision id -> how it attached
	found := make(map[string]int)  // decision id -> finding index
	attach := func(d Decision, i int, h string) {
		taken[i] = true
		found[d.ID] = i
		how[d.ID] = h
	}
	pending := func(d Decision) bool { _, ok := found[d.ID]; return !ok }

	// 1a. exact id
	for _, d := range ds {
		for i, f := range findings {
			if !taken[i] && f.ID == d.ID {
				attach(d, i, Attached)
				break
			}
		}
	}
	// 1b. same sentence in the scene the decision was made in
	for _, d := range ds {
		if !pending(d) {
			continue
		}
		for i, f := range findings {
			if !taken[i] && sameRule(f, d) && f.Anchor.S == d.Anchor.S &&
				FindingID(d.Check, d.Anchor, f.Scene) == d.ID {
				attach(d, i, Attached)
				break
			}
		}
	}
	// 2. same neighbours, sentence edited
	for _, d := range ds {
		if !pending(d) {
			continue
		}
		for i, f := range findings {
			if !taken[i] && sameRule(f, d) && f.Anchor.C == d.Anchor.C && f.Anchor.S != d.Anchor.S {
				attach(d, i, Drifted)
				break
			}
		}
	}
	// 3. same sentence, one other place in the file
	for _, d := range ds {
		if !pending(d) {
			continue
		}
		var hits []int
		for i, f := range findings {
			if sameRule(f, d) && f.Anchor.S == d.Anchor.S {
				hits = append(hits, i)
			}
		}
		if len(hits) == 1 && !taken[hits[0]] {
			attach(d, hits[0], Moved)
		}
	}

	var res Resolution
	byID := make(map[string]Decision, len(ds))
	for _, d := range ds {
		byID[d.ID] = d
		if pending(d) {
			res.Orphans = append(res.Orphans, d)
		}
	}
	for id, i := range found {
		res.Matches = append(res.Matches, Match{Decision: byID[id], Finding: i, How: how[id]})
	}
	sort.Slice(res.Matches, func(a, b int) bool { return res.Matches[a].Finding < res.Matches[b].Finding })
	return res
}
