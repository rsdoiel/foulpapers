package annotate

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

/** Sentence is one sentence of a text and where it sits in it. Start and End are
 * byte offsets into the string given to Split, so text[Start:End] == Text.
 *
 * Example:
 *   for _, s := range annotate.Split(text) {
 *       fmt.Println(s.Start, s.Text)
 *   }
 */
type Sentence struct {
	Text  string
	Start int
	End   int
}

// neverEnd lists abbreviations whose full stop does not end a sentence, even
// when a capital follows. "etc." is absent on purpose: it ends a sentence when
// a capital follows, as any word does.
var neverEnd = map[string]bool{
	"e.g.": true, "i.e.": true, "cf.": true, "viz.": true, "vs.": true,
	"mr.": true, "mrs.": true, "ms.": true, "dr.": true, "prof.": true,
	"st.": true, "jr.": true, "sr.": true,
}

func isCloser(r rune) bool {
	switch r {
	case '"', '\'', '”', '’', ')', ']', '*', '_':
		return true
	}
	return false
}

// wordBefore is the run of non-space characters ending at the stop at i,
// with any opening bracket or quote trimmed from its front.
func wordBefore(s string, i int) string {
	j := i
	for j > 0 {
		r, size := utf8.DecodeLastRuneInString(s[:j])
		if unicode.IsSpace(r) {
			break
		}
		j -= size
	}
	return strings.TrimLeft(s[j:i+1], "(\"'[“‘*_")
}

func isInitial(word string) bool {
	r, size := utf8.DecodeRuneInString(word)
	return size > 0 && unicode.IsUpper(r) && word[size:] == "."
}

// namedSmall reports whether text begins with a word that starts in lowercase
// and holds a capital later, as "macOS" and "iPhone" do. Such a name may start
// a sentence.
func namedSmall(text string) bool {
	for i, r := range text {
		switch {
		case !unicode.IsLetter(r) && !unicode.IsDigit(r):
			return false
		case i == 0 && !unicode.IsLower(r):
			return false
		case unicode.IsUpper(r):
			return true
		}
	}
	return false
}

/** Split divides prose into sentences with a small rule set rather than a
 * model (DR-0003). A sentence ends at ., ! or ? (with any closing quote or
 * bracket) followed by space and then anything but a lowercase letter, so a
 * dialogue tag ("Stop!" he said.) stays with its quotation. A lowercase word
 * with a capital inside it, as "macOS", is a name and may start a sentence. A full stop after
 * Latin abbreviations (e.g., i.e., cf., viz.), titles (Dr., Mrs.) and initials
 * does not end a sentence; neither does one inside a number or a version. An
 * ellipsis ends one only before a capital. A blank line always ends one.
 * Single newlines are soft wraps and stay inside a sentence.
 *
 * Callers strip front matter, code and markup first; Split knows nothing of them.
 *
 * Parameters:
 *   text (string) — the prose to divide
 *
 * Returns:
 *   []Sentence — sentences in order, each with its byte offsets in text
 *
 * Example:
 *   ss := annotate.Split("Use a tool, e.g. a linter. Then rest.")
 *   // ss[0].Text == "Use a tool, e.g. a linter."
 */
func Split(text string) []Sentence {
	var out []Sentence
	start, last := -1, 0
	emit := func(end int) {
		if start >= 0 {
			out = append(out, Sentence{Text: text[start:end], Start: start, End: end})
		}
		start = -1
	}
	for i := 0; i < len(text); {
		r, size := utf8.DecodeRuneInString(text[i:])
		if start < 0 && !unicode.IsSpace(r) {
			start = i
		}
		if r == '\n' {
			j := i + 1
			for j < len(text) && (text[j] == ' ' || text[j] == '\t' || text[j] == '\r') {
				j++
			}
			if j < len(text) && text[j] == '\n' {
				emit(last)
			}
		}
		if !unicode.IsSpace(r) {
			last = i + size
		}
		if r != '.' && r != '!' && r != '?' {
			i += size
			continue
		}
		// a run of terminators, then any closing quotes and brackets
		stops := 0
		j := i
		for j < len(text) && (text[j] == '.' || text[j] == '!' || text[j] == '?') {
			j++
			stops++
		}
		dots := strings.Count(text[i:j], ".")
		k := j
		for k < len(text) {
			c, cs := utf8.DecodeRuneInString(text[k:])
			if !isCloser(c) {
				break
			}
			k += cs
		}
		last = k
		if k >= len(text) {
			i = k
			break
		}
		if c, _ := utf8.DecodeRuneInString(text[k:]); !unicode.IsSpace(c) {
			i = k // 3.14, v1.2, e.g.,
			continue
		}
		m := k
		for m < len(text) {
			c, cs := utf8.DecodeRuneInString(text[m:])
			if !unicode.IsSpace(c) {
				break
			}
			m += cs
		}
		boundary := true
		if m < len(text) {
			if next, _ := utf8.DecodeRuneInString(text[m:]); unicode.IsLower(next) && !namedSmall(text[m:]) {
				boundary = false
			}
		}
		if boundary && stops == 1 && dots == 1 && j == k {
			w := wordBefore(text, i)
			if neverEnd[strings.ToLower(w)] || isInitial(w) {
				boundary = false
			}
		}
		if boundary {
			emit(k)
		}
		i = k
	}
	if start >= 0 {
		emit(last)
	}
	return out
}
