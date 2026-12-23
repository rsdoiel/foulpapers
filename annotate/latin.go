package annotate

import (
	"fmt"
	"regexp"
	"strings"
)

// latinAbbrev matches the abbreviations of DR-0003 where no letter, digit or
// full stop comes before, so "etc." is not found inside another word.
var (
	latinAbbrev = regexp.MustCompile(`(?i)(?:^|[^\p{L}\p{N}.])(e\.g\.|i\.e\.|etc\.|cf\.|viz\.)`)
	inlineCode  = regexp.MustCompile("`[^`]*`?")
)

// latinIn lists the abbreviations of a sentence, lower-cased, in order. Inline
// code is left out.
func latinIn(text string) []string {
	text = inlineCode.ReplaceAllString(text, " ")
	var out []string
	for pos := 0; pos < len(text); {
		m := latinAbbrev.FindStringSubmatchIndex(text[pos:])
		if m == nil {
			break
		}
		out = append(out, strings.ToLower(text[pos+m[2]:pos+m[3]]))
		pos += m[3]
	}
	return out
}

/** Latin is the Latin-abbreviation check: it raises one finding for each
 * sentence that holds e.g., i.e., etc., cf. or viz. outside inline code. The
 * message names each one, with a count when it occurs more than once in the
 * sentence, and says how many the scene holds. It offers the two edits, cut it
 * or move the aside to a note, and never rewrites.
 *
 * Parameters:
 *   scene (string) — the file-relative scene id
 *   sentences ([]Sentence) — every sentence of the scene, in order
 *
 * Returns:
 *   []Finding — one per sentence with an abbreviation, in sentence order
 *
 * Example:
 *   fs := annotate.Latin("s1", annotate.Split("Use a tool, e.g. a linter."))
 *   // fs[0].Message == "Latin abbreviation: e.g. (1 in this scene); cut it or move the aside to a note"
 */
func Latin(scene string, sentences []Sentence) []Finding {
	found := make([][]string, len(sentences))
	total := 0
	for i, s := range sentences {
		found[i] = latinIn(s.Text)
		total += len(found[i])
	}
	var out []Finding
	for i, abbrevs := range found {
		if len(abbrevs) == 0 {
			continue
		}
		var order []string
		count := map[string]int{}
		for _, a := range abbrevs {
			if count[a] == 0 {
				order = append(order, a)
			}
			count[a]++
		}
		for j, a := range order {
			if count[a] > 1 {
				order[j] = fmt.Sprintf("%s (%d)", a, count[a])
			}
		}
		out = append(out, Raise("latin", scene, sentences, i, fmt.Sprintf(
			"Latin abbreviation: %s (%d in this scene); cut it or move the aside to a note",
			strings.Join(order, ", "), total)))
	}
	return out
}
