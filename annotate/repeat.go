package annotate

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// A word is repeated when a sentence holds it repeatTimes or more. Words
// shorter than repeatLetters are not counted.
const (
	repeatTimes   = 3
	repeatLetters = 4
)

// commonWords repeat in ordinary prose and say nothing about it. The filler
// words are left to the filler check.
var commonWords = wordSet(`about also because been both can't could does don't
	each from have here into it's more only other over should some such than
	that their them then there these they this those were what when where which
	while will with would you're your`)

func wordSet(s string) map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields(s) {
		m[w] = true
	}
	return m
}

/** Repeated is the repeated-words check: it raises one finding for each sentence
 * that holds the same word three or more times, in any case. Words under four
 * letters, common words such as "that" and "with", filler words and inline code
 * are not counted.
 *
 * Parameters:
 *   scene (string) — the file-relative scene id
 *   sentences ([]Sentence) — every sentence of the scene, in order
 *
 * Returns:
 *   []Finding — one per sentence with a repeated word, in sentence order
 *
 * Example:
 *   for _, f := range annotate.Repeated("s1", annotate.Split(text)) {
 *       fmt.Println(f.Message) // repeated words: search (3)
 *   }
 */
func Repeated(scene string, sentences []Sentence) []Finding {
	var out []Finding
	for i, s := range sentences {
		var order []string
		count := map[string]int{}
		for _, w := range words(s.Text) {
			w = strings.ReplaceAll(w, "’", "'")
			if utf8.RuneCountInString(w) < repeatLetters || commonWords[w] || fillerWords[w] {
				continue
			}
			if count[w] == 0 {
				order = append(order, w)
			}
			count[w]++
		}
		var parts []string
		for _, w := range order {
			if count[w] >= repeatTimes {
				parts = append(parts, fmt.Sprintf("%s (%d)", w, count[w]))
			}
		}
		if len(parts) > 0 {
			out = append(out, Raise("repeated", scene, sentences, i, "repeated words: "+strings.Join(parts, ", ")))
		}
	}
	return out
}
