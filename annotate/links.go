package annotate

import (
	"regexp"
	"strings"
)

// emptyTarget is the end of a link's text followed by a target with nothing in it.
var emptyTarget = regexp.MustCompile(`\]\([ \t\r\n]*\)`)

// linkText is the text of the link closed by the bracket at i, which may hold
// brackets of its own.
func linkText(s string, i int) string {
	depth := 0
	for j := i - 1; j >= 0; j-- {
		switch s[j] {
		case ']':
			depth++
		case '[':
			if depth == 0 {
				return strings.Join(strings.Fields(s[j+1:i]), " ")
			}
			depth--
		}
	}
	return ""
}

/** Links is the empty-links check: it raises one finding for each sentence that
 * holds a link or picture with no target, as "[Free Pascal]()". Inline code is
 * not read.
 *
 * Parameters:
 *   scene (string) — the file-relative scene id
 *   sentences ([]Sentence) — every sentence of the scene, in order
 *
 * Returns:
 *   []Finding — one per sentence with an empty link, in sentence order
 *
 * Example:
 *   fs := annotate.Links("s1", annotate.Split("See [Free Pascal]() now."))
 *   // fs[0].Message == "empty link: Free Pascal"
 */
func Links(scene string, sentences []Sentence) []Finding {
	var out []Finding
	for i, s := range sentences {
		text := inlineCode.ReplaceAllString(s.Text, " ")
		var names []string
		for _, m := range emptyTarget.FindAllStringIndex(text, -1) {
			name := linkText(text, m[0])
			if name == "" {
				name = "(no text)"
			}
			names = append(names, name)
		}
		if len(names) == 0 {
			continue
		}
		label := "empty link: "
		if len(names) > 1 {
			label = "empty links: "
		}
		out = append(out, Raise("links", scene, sentences, i, label+strings.Join(names, ", ")))
	}
	return out
}
