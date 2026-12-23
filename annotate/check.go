package annotate

import "sort"

// checks are the deterministic checks in the order their findings are listed
// when two flag the same sentence (DR-0003).
var checks = []struct {
	name string
	run  func(scene string, sentences []Sentence) []Finding
}{
	{"complexity", Complexity},
	{"doubled", Doubled},
	{"filler", Filler},
	{"latin", Latin},
	{"links", Links},
	{"length", Length},
	{"passive", Passive},
	{"repeated", Repeated},
}

/** Names lists the checks, those Check runs and spelling, as Finding.Check gives them.
 *
 * Returns:
 *   []string — the check names, those Check runs first and in its order
 *
 * Example:
 *   fmt.Println(strings.Join(annotate.Names(), ", "))
 */
func Names() []string {
	names := make([]string, len(checks))
	for i, c := range checks {
		names[i] = c.name
	}
	return append(names, SpellingCheck)
}

/** Check runs every check that needs no other program over the sentences of one scene.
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
		out = append(out, c.run(scene, sentences)...)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Start < out[j].Start })
	return out
}
