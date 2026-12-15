package annotate

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

// golden renders findings one per line: scene, check, message, sentence.
func golden(fs []Finding) string {
	var b strings.Builder
	for _, f := range fs {
		fmt.Fprintf(&b, "%s %s | %s | %s\n", f.Scene, f.Check, f.Message, f.Sentence)
	}
	return b.String()
}

func TestFillerGolden(t *testing.T) {
	text, err := os.ReadFile("testdata/filler/prose.md")
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile("testdata/filler/prose.golden")
	if err != nil {
		t.Fatal(err)
	}
	fs := Filler("s1", Split(string(text)))
	if got := golden(fs); got != string(want) {
		t.Errorf("filler findings differ\n--- got\n%s--- want\n%s", got, want)
	}
	for _, f := range fs {
		if string(text)[f.Start:f.End] != f.Sentence {
			t.Errorf("span %d-%d is %q, not the sentence %q", f.Start, f.End, string(text)[f.Start:f.End], f.Sentence)
		}
	}
}

func TestFillerOneFindingPerSentenceWithStableID(t *testing.T) {
	ss := scene("A.", "It is very, very good.", "C.")
	fs := Filler("s1", ss)
	if len(fs) != 1 {
		t.Fatalf("findings = %d, want 1 for one sentence", len(fs))
	}
	if fs[0].ID != Raise("filler", "s1", ss, 1, "x").ID {
		t.Error("id must not depend on the message")
	}
}

func TestFillerWholeWordsOnly(t *testing.T) {
	for _, s := range []string{"Justice and adjust.", "The reallyx word.", "Overly quite-less.", "Nothing here."} {
		got := Filler("s1", scene(s))
		// "quite-less" has the word quite at a hyphen boundary, so it is flagged
		if s == "Overly quite-less." {
			if len(got) != 1 {
				t.Errorf("%q: findings = %d, want 1 (hyphen is a word boundary)", s, len(got))
			}
			continue
		}
		if len(got) != 0 {
			t.Errorf("%q: findings = %d, want 0", s, len(got))
		}
	}
}

func TestFillerCaseAndApostrophe(t *testing.T) {
	got := Filler("s1", scene("VERY good, isn’t it really?"))
	if len(got) != 1 || got[0].Message != "filler words: very, really" {
		t.Errorf("got %+v", got)
	}
}

func TestFillerNoSentencesNoFindings(t *testing.T) {
	if got := Filler("s1", nil); len(got) != 0 {
		t.Errorf("got %+v", got)
	}
}
