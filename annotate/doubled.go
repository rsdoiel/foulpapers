package annotate

import (
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// doubledWord matches a run of letters, with any apostrophes inside it.
var doubledWord = regexp.MustCompile(`\p{L}+(?:['’]\p{L}+)*`)

// wordGap is what may sit between two words written as neighbours: a space or
// two, or a line wrap. Anything wider is where a link, address or tag was
// blanked out of the prose.
var wordGap = regexp.MustCompile(`\A(?: {1,2}|[ \t]*\r?\n[ \t]*)\z`)

// startsAlone reports whether a word may begin after before, and endsAlone
// whether it may end before after, so that neither half of "check-in in" or
// "file.go go" counts as a word of its own.
func startsAlone(before string) bool {
	r, size := utf8.DecodeLastRuneInString(before)
	return size == 0 || unicode.IsSpace(r) || strings.ContainsRune(`("'[“‘*_—`, r)
}

func endsAlone(after string) bool {
	r, size := utf8.DecodeRuneInString(after)
	return size == 0 || unicode.IsSpace(r) || strings.ContainsRune(`.,;:!?)"']”’*_—…`, r)
}

// doubledIn lists the words of a sentence that are written twice in a row,
// lower-cased, each once. Inline code is left out.
func doubledIn(text string) []string {
	// a mark, not a space, so the words either side of code are not neighbours
	text = inlineCode.ReplaceAllString(text, "\x00")
	at := doubledWord.FindAllStringIndex(text, -1)
	var out []string
	for i := 1; i < len(at); i++ {
		a, b := at[i-1], at[i]
		w := strings.ReplaceAll(strings.ToLower(text[a[0]:a[1]]), "’", "'")
		if w != strings.ReplaceAll(strings.ToLower(text[b[0]:b[1]]), "’", "'") ||
			!wordGap.MatchString(text[a[1]:b[0]]) || !startsAlone(text[:a[0]]) || !endsAlone(text[b[1]:]) {
			continue
		}
		if !slices.Contains(out, w) {
			out = append(out, w)
		}
	}
	return out
}

/** Doubled is the doubled-words check: it raises one finding for each sentence
 * that holds a word written twice in a row, in any case, as "a a" or "the The".
 * The pair may be split by a line wrap. Inline code is not read, and a comma or
 * any other mark between the two words keeps them apart.
 *
 * Parameters:
 *   scene (string) — the file-relative scene id
 *   sentences ([]Sentence) — every sentence of the scene, in order
 *
 * Returns:
 *   []Finding — one per sentence with a doubled word, in sentence order
 *
 * Example:
 *   fs := annotate.Doubled("s1", annotate.Split("It is about about time."))
 *   // fs[0].Message == "doubled word: about about"
 */
func Doubled(scene string, sentences []Sentence) []Finding {
	var out []Finding
	for i, s := range sentences {
		words := doubledIn(s.Text)
		if len(words) == 0 {
			continue
		}
		label := "doubled word: "
		if len(words) > 1 {
			label = "doubled words: "
		}
		pairs := make([]string, len(words))
		for j, w := range words {
			pairs[j] = w + " " + w
		}
		out = append(out, Raise("doubled", scene, sentences, i, label+strings.Join(pairs, ", ")))
	}
	return out
}
