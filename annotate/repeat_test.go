package annotate

import "testing"

func TestRepeatedThreeTimesInOneSentence(t *testing.T) {
	got := Repeated("s1", scene(
		"Search the search index, then SEARCH again.",
		"Search once and search twice.",
		"Search here.",
		"That is that and that.",
		"A cat, a cat, a cat.",
		"Run `make test`, `make build` and `make man`.",
		"It’s very, very, very good.",
	))
	if len(got) != 1 || got[0].Message != "repeated words: search (3)" {
		t.Errorf("got %+v", got)
	}
}
