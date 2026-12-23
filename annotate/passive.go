package annotate

import (
	"regexp"
	"slices"
	"strings"
)

// beForms are the forms of "be" that can start a passive.
var beForms = wordSet(`am is are was were be been being isn't aren't wasn't weren't`)

// sHosts are the words after which 's is read as "is" or "has". After any
// other word it is taken to be a possessive.
var sHosts = wordSet(`it that there here he she what who where how`)

// between are the words that may stand between "be" and the participle, as
// well as any word ending in -ly.
var between = wordSet(`not never always also often then now still already just
	ever so all both being been quite very actually basically`)

// participles are the irregular past participles, and the few ending in -eed.
var participles = wordSet(`beaten begun bent bet bitten bled blown born borne
	bought bound bred broken brought built burnt caught chosen cut dealt done
	drawn driven dug eaten fed felt fought found forbidden forgotten forgiven
	frozen given ground grown heard held hidden hit hung hurt kept known laid
	led left lent let lit lost made meant met mistaken overcome overridden
	overwritten paid proven put read rebuilt redone rerun rewritten ridden
	rung run said sent set sewn shaken shed shot shown shut slain sold sought
	spent split spoken spread stolen struck stuck sung sunk swept sworn taken
	taught thought thrown told torn understood undone upheld upset withdrawn
	woken won worn wound woven written agreed decreed freed guaranteed`)

// notParticiples end in -ed and are nouns or verbs, or describe a state more
// often than an action.
var notParticiples = wordSet(`bed embed red shed sled hundred sacred naked
	wicked rugged kindred shred bored concerned excited interested married
	pleased scared supposed tired worried`)

// afterPassive are the words that may follow the participle when 's means "is".
// Before any other word, as in "it's raised questions", it means "has".
var afterPassive = wordSet(`about above across after against along among around
	as at away back before behind below between beyond by down during for from
	here in inside into near off on onto out outside over past since there
	through throughout to together toward towards under until up upon via when
	where while with within without and or but because if so than then not
	again already also now once twice today too yet`)

// naming are the participles that take a noun after them in a passive.
var naming = wordSet(`called named termed considered dubbed`)

// hasNotIs reports whether 's before the participle at ws[j] reads as "has".
func hasNotIs(ws []string, j int) bool {
	if naming[ws[j]] || j+1 == len(ws) {
		return false
	}
	next := ws[j+1]
	return !afterPassive[next] && !strings.HasSuffix(next, "ly")
}

// phraseBreak ends a phrase: a passive is not looked for across it.
var phraseBreak = regexp.MustCompile("`[^`]*`?|[.,;:!?()\\[\\]{}\"“”—–]+|--")

func isParticiple(w string) bool {
	switch {
	case participles[w]:
		return true
	case notParticiples[w] || len(w) < 4 || strings.HasPrefix(w, "un"):
		return false
	}
	return strings.HasSuffix(w, "ed") && !strings.HasSuffix(w, "eed")
}

// passivesIn lists the passive phrases of a sentence, lower-cased, in order.
func passivesIn(text string) []string {
	var out []string
	for _, phrase := range phraseBreak.Split(text, -1) {
		ws := words(phrase)
		for i := range ws {
			ws[i] = strings.ReplaceAll(ws[i], "’", "'")
		}
		for i := 0; i < len(ws); i++ {
			first := ""
			switch host, suffix, found := strings.Cut(ws[i], "'"); {
			case beForms[ws[i]]:
				first = ws[i]
			case found && (suffix == "re" || suffix == "m" || suffix == "s" && sHosts[host]):
				first = "'" + suffix
			default:
				continue
			}
			j := i + 1
			for j < len(ws) && (between[ws[j]] || strings.HasSuffix(ws[j], "ly")) {
				j++
			}
			has := first == "'s" && !slices.Contains(ws[i+1:j], "been") &&
				!slices.Contains(ws[i+1:j], "being") && j < len(ws) && hasNotIs(ws, j)
			if j < len(ws) && isParticiple(ws[j]) && !has {
				out = append(out, strings.Join(append([]string{first}, ws[i+1:j+1]...), " "))
				i = j
			}
		}
	}
	return out
}

/** Passive is the passive-voice check: it raises one finding for each sentence
 * in which a form of "be" is followed by a past participle, with adverbs
 * allowed between. The message quotes each such phrase. It works from word
 * forms and not from grammar, so it flags some participles used as adjectives
 * and misses a passive formed with "get" or with no "be". An 's followed by a
 * participle and an object is read as "has". The passive is
 * sometimes the right choice, and a dismissal records that.
 *
 * Parameters:
 *   scene (string) — the file-relative scene id
 *   sentences ([]Sentence) — every sentence of the scene, in order
 *
 * Returns:
 *   []Finding — one per sentence with a passive phrase, in sentence order
 *
 * Example:
 *   for _, f := range annotate.Passive("s1", annotate.Split("It was written.")) {
 *       fmt.Println(f.Message) // passive voice: was written
 *   }
 */
func Passive(scene string, sentences []Sentence) []Finding {
	var out []Finding
	for i, s := range sentences {
		if found := passivesIn(s.Text); len(found) > 0 {
			out = append(out, Raise("passive", scene, sentences, i, "passive voice: "+strings.Join(found, ", ")))
		}
	}
	return out
}
