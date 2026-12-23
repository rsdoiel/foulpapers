package annotate

import (
	"fmt"
	"strings"
)

// complexJoins is the number of joining words that makes a sentence complex.
const complexJoins = 3

// joiners are the words that attach another clause wherever they stand. "that"
// is left out, having too many other uses.
var joiners = wordSet(`if when while because although though unless until since
	whereas whether which who whom whose where but`)

// subjects are the pronouns that show "and", "or" or "so" starts a clause and
// does not only join the items of a list.
var subjects = wordSet(`i you he she it we they there`)

// joinsIn lists the joining words and semicolons of a sentence, in order.
func joinsIn(text string) []string {
	var out []string
	for i, part := range strings.Split(inlineCode.ReplaceAllString(text, " "), ";") {
		if i > 0 {
			out = append(out, ";")
		}
		ws := words(part)
		for j, w := range ws {
			switch {
			case joiners[w]:
				out = append(out, w)
			case (w == "and" || w == "or" || w == "so") && j+1 < len(ws):
				subject, _, _ := strings.Cut(strings.ReplaceAll(ws[j+1], "’", "'"), "'")
				if subjects[subject] {
					out = append(out, w)
				}
			}
		}
	}
	return out
}

/** Complexity is the clause-count check, the prose form of cyclomatic
 * complexity: it raises one finding for each sentence with three or more places
 * where another clause is joined on. Those are words such as "if", "because",
 * "which" and "but", semicolons, and "and", "or" or "so" before a pronoun. It
 * works from word lists and not from grammar, so it misses a clause joined by
 * "that" or by no word at all.
 *
 * Parameters:
 *   scene (string) — the file-relative scene id
 *   sentences ([]Sentence) — every sentence of the scene, in order
 *
 * Returns:
 *   []Finding — one per complex sentence, in sentence order
 *
 * Example:
 *   s := annotate.Split("If it rains when we leave, which is likely, stay.")
 *   for _, f := range annotate.Complexity("s1", s) {
 *       fmt.Println(f.Message) // complex sentence: joined by if, when, which
 *   }
 */
func Complexity(scene string, sentences []Sentence) []Finding {
	var out []Finding
	for i, s := range sentences {
		if found := joinsIn(s.Text); len(found) >= complexJoins {
			out = append(out, Raise("complexity", scene, sentences, i,
				fmt.Sprintf("complex sentence: joined by %s", strings.Join(found, ", "))))
		}
	}
	return out
}
