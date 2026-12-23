package annotate

import (
	"crypto/sha256"
	"encoding/hex"
	"regexp"
	"strings"

	"golang.org/x/text/unicode/norm"
)

/** Anchor ties a decision to a sentence. S hashes the flagged sentence and C
 * hashes the sentences either side of it, so a decision can find its sentence
 * again after the text around it has moved. W also hashes the flagged word
 * when a check can flag several words of one sentence.
 *
 * Example:
 *   a := annotate.Anchor{S: annotate.SentenceHash("It was done."), C: annotate.ContextHash("Before.", "After.")}
 */
type Anchor struct {
	S string `json:"s"`
	C string `json:"c"`
	W string `json:"w,omitempty"` // the flagged word, for a check of single words
}

var (
	emphasisStars   = regexp.MustCompile(`\*+`)
	underscoreOpen  = regexp.MustCompile(`(^|[\s(\["'])_+`)
	underscoreClose = regexp.MustCompile(`_+($|[\s)\]"'.,;:!?])`)
	quoteFolder     = strings.NewReplacer(
		"“", `"`, "”", `"`, "„", `"`,
		"‘", "'", "’", "'", "‚", "'",
	)
)

/** Normalize reduces a sentence to the form that is hashed: Unicode NFC, curly
 * quotes folded to straight ones, Markdown and Fountain emphasis marks removed,
 * runs of whitespace collapsed to one space, and the ends trimmed. Case is kept.
 * An underscore inside a word (snake_case) is not emphasis and stays.
 *
 * Parameters:
 *   s (string) — the sentence as it appears in the manuscript
 *
 * Returns:
 *   string — the normalised sentence
 *
 * Example:
 *   annotate.Normalize("She said “no” to the *offer*.") // `She said "no" to the offer.`
 */
func Normalize(s string) string {
	s = norm.NFC.String(s)
	s = quoteFolder.Replace(s)
	s = emphasisStars.ReplaceAllString(s, "")
	s = underscoreOpen.ReplaceAllString(s, "$1")
	s = underscoreClose.ReplaceAllString(s, "$1")
	return strings.Join(strings.Fields(s), " ")
}

// shortHash is the first 16 hex digits of the SHA-256 of s. Sixty-four bits is
// ample to tell the sentences of one manuscript apart.
func shortHash(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:8])
}

/** SentenceHash is the anchor hash S of a sentence: Normalize, then hash.
 *
 * Parameters:
 *   sentence (string) — the flagged sentence
 *
 * Returns:
 *   string — 16 hex digits
 *
 * Example:
 *   s := annotate.SentenceHash("It was done.")
 */
func SentenceHash(sentence string) string {
	return shortHash(Normalize(sentence))
}

/** ContextHash is the anchor hash C: the normalised sentence before and the one
 * after, hashed together with a separator so the boundary between them counts.
 * Pass an empty string where there is no neighbour.
 *
 * Parameters:
 *   prev (string) — the sentence before the flagged one
 *   next (string) — the sentence after it
 *
 * Returns:
 *   string — 16 hex digits
 *
 * Example:
 *   c := annotate.ContextHash("Before.", "After.")
 */
func ContextHash(prev, next string) string {
	return shortHash(Normalize(prev) + "\x00" + Normalize(next))
}

/** FindingID names a finding so that raising it again gives the same id. It
 * hashes the check, the anchor and the scene id.
 *
 * Parameters:
 *   check (string) — the rule or pass that raised it, such as "passive"
 *   a (Anchor) — the sentence and context hashes
 *   scene (string) — the file-relative scene id
 *
 * Returns:
 *   string — 16 hex digits
 *
 * Example:
 *   id := annotate.FindingID("passive", anchor, "scene-3")
 */
func FindingID(check string, a Anchor, scene string) string {
	key := check + "\x00" + a.S + "\x00" + a.C + "\x00" + scene
	if a.W != "" {
		key += "\x00" + a.W
	}
	return shortHash(key)
}
