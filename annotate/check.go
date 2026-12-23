package annotate

import "sort"

// checks are the deterministic checks in the order their findings are listed
// when two flag the same sentence (DR-0003).
var checks = []func(scene string, sentences []Sentence) []Finding{
	Filler,
	Latin,
	Length,
	Repeated,
}

/** Check runs every deterministic check over the sentences of one scene.
 *
 * Parameters:
 *   scene (string) — the file-relative scene id
 *   sentences ([]Sentence) — every sentence of the scene, in order
 *
 * Returns:
 *   []Finding — the findings of all checks, in text order
 *
 * Example:
 *   for _, f := range annotate.Check(sc.ID, sc.Sentences) {
 *       fmt.Println(f.Check, f.Message)
 *   }
 */
func Check(scene string, sentences []Sentence) []Finding {
	var out []Finding
	for _, c := range checks {
		out = append(out, c(scene, sentences)...)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Start < out[j].Start })
	return out
}
