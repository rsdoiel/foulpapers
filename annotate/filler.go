package annotate

import (
	"fmt"
	"strings"
	"unicode"
)

// fillerWords are the words the filler check looks for (DR-0003).
var fillerWords = map[string]bool{
	"very": true, "really": true, "just": true,
	"actually": true, "quite": true, "basically": true,
}

// words splits text into lower-cased words in order. A word is a run of letters
// and digits; an apostrophe inside a word does not end it. Inline code between
// backticks is skipped, since a command named "just" is not a filler word.
func words(text string) []string {
	var out []string
	var cur []rune
	flush := func() {
		if len(cur) > 0 {
			out = append(out, strings.ToLower(string(cur)))
			cur = cur[:0]
		}
	}
	rs := []rune(text)
	inCode := false
	for i, r := range rs {
		switch {
		case r == '`':
			flush()
			inCode = !inCode
		case inCode:
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			cur = append(cur, r)
		case (r == '\'' || r == '’') && len(cur) > 0 && i+1 < len(rs) && unicode.IsLetter(rs[i+1]):
			cur = append(cur, r)
		default:
			flush()
		}
	}
	flush()
	return out
}

/** Filler is the filler-words check: it raises one finding for each sentence
 * that holds very, really, just, actually, quite or basically as a whole word,
 * in any case. The message lists each distinct word in order of first use, with
 * a count in brackets when it occurs more than once. Words inside inline code
 * are ignored. The check never rewrites; the word is sometimes the right one, and
 * a dismissal records that.
 *
 * Parameters:
 *   scene (string) — the file-relative scene id
 *   sentences ([]Sentence) — every sentence of the scene, in order
 *
 * Returns:
 *   []Finding — one per sentence with a filler word, in sentence order
 *
 * Example:
 *   for _, f := range annotate.Filler("s1", annotate.Split(text)) {
 *       fmt.Println(f.Message) // filler words: very
 *   }
 */
func Filler(scene string, sentences []Sentence) []Finding {
	var out []Finding
	for i, s := range sentences {
		var order []string
		count := map[string]int{}
		for _, w := range words(s.Text) {
			if !fillerWords[w] {
				continue
			}
			if count[w] == 0 {
				order = append(order, w)
			}
			count[w]++
		}
		if len(order) == 0 {
			continue
		}
		parts := make([]string, len(order))
		for j, w := range order {
			parts[j] = w
			if count[w] > 1 {
				parts[j] = fmt.Sprintf("%s (%d)", w, count[w])
			}
		}
		out = append(out, Raise("filler", scene, sentences, i, "filler words: "+strings.Join(parts, ", ")))
	}
	return out
}
