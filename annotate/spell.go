package annotate

import (
	"bytes"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"unicode"
)

// SpellingCheck is the name of the spelling check. It is not among the checks
// Check runs: it needs the answer of an external program first.
const SpellingCheck = "spelling"

/** ErrHunspell is wrapped by the error for a hunspell that is installed but
 * fails.
 */
var ErrHunspell = errors.New("hunspell failed")

/** ErrNoHunspell is returned by Misspelled when hunspell is not on the PATH.
 * Spelling is optional, so callers report it and carry on (DR-0003).
 */
var ErrNoHunspell = errors.New("hunspell is not installed")

// spellable returns the words of a sentence worth spell checking, as written
// but with straight apostrophes. A run of text that reads as a path, a file
// name, an identifier, an address or an entity is left out whole, as are
// single letters, words with digits and inline code.
func spellable(text string) []string {
	var out []string
	for i, part := range strings.Split(text, "`") {
		if i%2 == 1 {
			continue
		}
		for _, chunk := range strings.Fields(part) {
			chunk = strings.TrimFunc(chunk, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '&' })
			if strings.ContainsAny(chunk, "/._@\\&") {
				continue
			}
			for _, w := range strings.FieldsFunc(chunk, func(r rune) bool {
				return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '\'' && r != '’'
			}) {
				w = strings.Trim(strings.ReplaceAll(w, "’", "'"), "'")
				if len([]rune(w)) > 1 && !strings.ContainsFunc(w, unicode.IsDigit) {
					out = append(out, w)
				}
			}
		}
	}
	return out
}

/** Words lists the distinct words of the sentences that the spelling check
 * would ask about.
 *
 * Parameters:
 *   sentences ([]Sentence) — the sentences to take words from
 *
 * Returns:
 *   []string — each word once, in order of first use
 *
 * Example:
 *   bad, err := annotate.Misspelled(annotate.Words(sc.Sentences))
 */
func Words(sentences []Sentence) []string {
	var out []string
	seen := map[string]bool{}
	for _, s := range sentences {
		for _, w := range spellable(s.Text) {
			if !seen[w] {
				seen[w] = true
				out = append(out, w)
			}
		}
	}
	return out
}

/** Misspelled asks hunspell which of the words it does not know. The writer's
 * own dictionary settings and personal word list apply (DR-0003).
 *
 * Parameters:
 *   list ([]string) — the words to ask about
 *
 * Returns:
 *   map[string]bool — the unknown words
 *   error           — ErrNoHunspell, or one wrapping ErrHunspell
 *
 * Example:
 *   bad, err := annotate.Misspelled([]string{"recieved"})
 */
func Misspelled(list []string) (map[string]bool, error) {
	program, err := exec.LookPath("hunspell")
	if err != nil {
		return nil, ErrNoHunspell
	}
	bad := map[string]bool{}
	if len(list) == 0 {
		return bad, nil
	}
	var stdout, stderr bytes.Buffer
	c := exec.Command(program, "-l", "-i", "utf-8")
	c.Stdin = strings.NewReader(strings.Join(list, "\n") + "\n")
	c.Stdout, c.Stderr = &stdout, &stderr
	if err := c.Run(); err != nil {
		return nil, fmt.Errorf("%w: %w: %s", ErrHunspell, err, strings.TrimSpace(stderr.String()))
	}
	for _, w := range strings.Split(stdout.String(), "\n") {
		if w = strings.TrimSpace(w); w != "" {
			bad[w] = true
		}
	}
	return bad, nil
}

/** Spelling raises one finding for each distinct unknown word of a sentence.
 * The anchor carries the word, so two words in one sentence are decided apart.
 *
 * Parameters:
 *   scene (string)           — the file-relative scene id
 *   sentences ([]Sentence)   — every sentence of the scene, in order
 *   bad (map[string]bool)    — the unknown words, as Misspelled gives them
 *
 * Returns:
 *   []Finding — in sentence order, then word order
 *
 * Example:
 *   found := annotate.Spelling(sc.ID, sc.Sentences, bad)
 */
func Spelling(scene string, sentences []Sentence, bad map[string]bool) []Finding {
	var out []Finding
	for i, s := range sentences {
		seen := map[string]bool{}
		for _, w := range spellable(s.Text) {
			if !bad[w] || seen[w] {
				continue
			}
			seen[w] = true
			f := Raise(SpellingCheck, scene, sentences, i, "spelling: "+w)
			f.Anchor.W = shortHash(w)
			f.ID = FindingID(SpellingCheck, f.Anchor, scene)
			out = append(out, f)
		}
	}
	return out
}
