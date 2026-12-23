package annotate

import (
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// Measures names what Measure counts, in the order of Profile.Values.
var Measures = []string{
	"words per sentence (median)", "sentences over 35 words %", "letters per word", "commas per sentence",
	"contractions per 1000", "questions %", "I, my, me per 1000", "we, our, us per 1000",
	"you, your per 1000", "filler words per 1000", "-ly words per 1000", "parentheses per 1000",
}

/** Profile is the shape of one piece of prose. Values follow Measures and are
 * nil when there are no words.
 */
type Profile struct {
	Words  int
	Values []float64
}

var (
	contraction = regexp.MustCompile(`(n't|'(re|ve|ll|m|d))$|^(it|that|there|here|what|let|he|she|who)'s$`)
	first       = wordSet("i i'm i've i'll i'd my me")
	plural      = wordSet("we we're we've we'll we'd our us")
	second      = wordSet("you you're you've you'll you'd your")
)

/** Measure profiles a manuscript's prose: sentence and word length,
 * punctuation and the share of some kinds of word. It raises no findings.
 *
 * Parameters:
 *   m (Manuscript) — as Markdown gives it
 *
 * Returns:
 *   Profile — the word count and one value for each of Measures
 *
 * Example:
 *   p := annotate.Measure(annotate.Markdown(src))
 */
func Measure(m Manuscript) Profile {
	var p Profile
	var lengths []int
	var long, letters, commas, contracted, questions, i, we, you, filler, ly, parens int
	for _, sc := range m.Scenes {
		for _, s := range sc.Sentences {
			ws := words(s.Text)
			if len(ws) == 0 {
				continue
			}
			lengths = append(lengths, len(ws))
			p.Words += len(ws)
			if len(ws) > longSentence {
				long++
			}
			if strings.HasSuffix(strings.TrimRight(s.Text, "\"'”’)]*_ \n"), "?") {
				questions++
			}
			// inline code is not prose
			for n, part := range strings.Split(s.Text, "`") {
				if n%2 == 0 {
					commas += strings.Count(part, ",")
					parens += strings.Count(part, "(")
				}
			}
			for _, w := range ws {
				w = strings.ReplaceAll(w, "’", "'")
				letters += utf8.RuneCountInString(w)
				switch {
				case first[w]:
					i++
				case plural[w]:
					we++
				case second[w]:
					you++
				}
				if contraction.MatchString(w) {
					contracted++
				}
				if fillerWords[w] {
					filler++
				}
				if len(w) > 4 && strings.HasSuffix(w, "ly") {
					ly++
				}
			}
		}
	}
	if p.Words == 0 {
		return p
	}
	slices.Sort(lengths)
	sentences, per1000 := float64(len(lengths)), 1000/float64(p.Words)
	p.Values = []float64{
		float64(lengths[len(lengths)/2]), 100 * float64(long) / sentences,
		float64(letters) / float64(p.Words), float64(commas) / sentences,
		float64(contracted) * per1000, 100 * float64(questions) / sentences,
		float64(i) * per1000, float64(we) * per1000, float64(you) * per1000,
		float64(filler) * per1000, float64(ly) * per1000, float64(parens) * per1000,
	}
	return p
}
