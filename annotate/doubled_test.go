package annotate

import (
	"testing"
)

func TestDoubledWords(t *testing.T) {
	tests := []struct{ text, want string }{
		{"We ran it on a a Mac.", "doubled word: a a"},
		{"It is about about time.", "doubled word: about about"},
		{"The the end.", "doubled word: the the"},
		{"Wrapped across the\nthe line.", "doubled word: the the"},
		{"Wrapped and indented the\n   the line.", "doubled word: the the"},
		{"Two spaces the  the gap.", "doubled word: the the"},
		{"It’s it's both ways.", "doubled word: it's it's"},
		{"This this and that that.", "doubled words: this this, that that"},
		{"Again the the the end, and the the start.", "doubled word: the the"},
		{"A word in (the the) brackets.", "doubled word: the the"},
		{"Nothing doubled here.", ""},
		{"A comma, comma apart.", ""},
		{"Use the `rm rm` command.", ""},
		{"Run the `go` go tool.", ""},
		{"We read check-in in March.", ""},
		{"Then go go-routine style.", ""},
		{"We can can't do it.", ""},
		{"See file.go go build.", ""},
		{"Room 10 10 is open.", ""},
		// a stripped link, address or tag leaves a wide gap
		{"Go to                  to learn.", ""},
		{"Break to    to here.", ""},
	}
	for _, c := range tests {
		got := ""
		if f := Doubled("s1", scene(c.text)); len(f) > 0 {
			got = f[0].Message
		}
		if got != c.want {
			t.Errorf("%q: got %q, want %q", c.text, got, c.want)
		}
	}
}

func TestDoubledInMarkdown(t *testing.T) {
	src := []byte("---\nstatus: draft\n---\n\nGo to https://example.org to learn, the\nthe end.\n\n" +
		"- the\n- the\n\nAsk to <br> to be sure.\n")
	var got []string
	for _, sc := range Markdown(src).Scenes {
		for _, f := range Doubled(sc.ID, sc.Sentences) {
			got = append(got, f.Message)
		}
	}
	if len(got) != 1 || got[0] != "doubled word: the the" {
		t.Errorf("got %q", got)
	}
}
