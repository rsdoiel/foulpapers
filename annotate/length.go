package annotate

import "fmt"

// longSentence is the most words a sentence may hold before it is flagged.
const longSentence = 35

/** Length is the sentence-length check: it raises one finding for each sentence
 * of more than 35 words. Inline code is not counted.
 *
 * Parameters:
 *   scene (string) — the file-relative scene id
 *   sentences ([]Sentence) — every sentence of the scene, in order
 *
 * Returns:
 *   []Finding — one per long sentence, in sentence order
 *
 * Example:
 *   for _, f := range annotate.Length("s1", annotate.Split(text)) {
 *       fmt.Println(f.Message) // long sentence: 41 words
 *   }
 */
func Length(scene string, sentences []Sentence) []Finding {
	var out []Finding
	for i, s := range sentences {
		if n := len(words(s.Text)); n > longSentence {
			out = append(out, Raise("length", scene, sentences, i, fmt.Sprintf("long sentence: %d words", n)))
		}
	}
	return out
}
