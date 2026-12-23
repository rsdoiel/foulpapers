package annotate

import (
	"errors"
	"os/exec"
	"slices"
	"testing"
	"time"
)

func TestWordsLeavesOutWhatIsNotProse(t *testing.T) {
	got := Words(scene("I recieved v2 of main.go from /etc/hosts, me@example.org &nbsp; `teh` today.",
		"It’s a well-known 'quote' and recieved."))
	want := []string{"recieved", "of", "from", "today", "It's", "well", "known", "quote", "and"}
	if !slices.Equal(got, want) {
		t.Errorf("Words = %q, want %q", got, want)
	}
}

func TestSpellingOneFindingPerWordDecidedApart(t *testing.T) {
	bad := map[string]bool{"teh": true, "recieved": true}
	got := Spelling("s1", scene("Teh end.", "I recieved teh box, teh lid."), bad)
	if len(got) != 2 || got[0].Message != "spelling: recieved" || got[1].Message != "spelling: teh" || got[0].ID == got[1].ID {
		t.Fatalf("got %+v", got)
	}
	// a decision about one word never moves to the other, however the text moves
	d := Decision{ID: got[1].ID, Check: SpellingCheck, Anchor: got[1].Anchor, Decision: Dismissed, At: time.Now()}
	for name, sentences := range map[string][]Sentence{
		"moved":  scene("New.", "Other.", "I recieved teh box, teh lid.", "After."),
		"edited": scene("Teh end.", "I recieved teh crate."),
	} {
		now := Spelling("s2", sentences, bad)
		res := Resolve(now, Current([]Decision{d}))
		if len(res.Matches) != 1 || now[res.Matches[0].Finding].Message != "spelling: teh" {
			t.Errorf("%s: %+v", name, res)
		}
	}
}

func TestMisspelledWithoutHunspell(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	if _, err := Misspelled([]string{"teh"}); !errors.Is(err, ErrNoHunspell) {
		t.Errorf("err = %v", err)
	}
}

func TestMisspelledWithTheRealHunspell(t *testing.T) {
	if _, err := exec.LookPath("hunspell"); err != nil {
		t.Skip("hunspell not installed")
	}
	t.Setenv("LANG", "en_US.UTF-8")
	bad, err := Misspelled([]string{"recieved", "received"})
	if err != nil || !bad["recieved"] || bad["received"] {
		t.Errorf("bad = %v, %v", bad, err)
	}
}
