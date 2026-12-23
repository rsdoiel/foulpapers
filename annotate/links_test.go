package annotate

import "testing"

func TestEmptyLinks(t *testing.T) {
	tests := []struct{ text, want string }{
		{"See [Free Pascal]() now.", "empty link: Free Pascal"},
		{"See [Free Pascal]( ) now.", "empty link: Free Pascal"},
		{"See [Free\nPascal]() now.", "empty link: Free Pascal"},
		{"See ![a picture]() now.", "empty link: a picture"},
		{"See []() now.", "empty link: (no text)"},
		{"See [the [old] one]() now.", "empty link: the [old] one"},
		{"Both [one]() and [two]() here.", "empty links: one, two"},
		{"See [Free Pascal](https://freepascal.org) now.", ""},
		{"Write `[text]()` for a link.", ""},
		{"Call it (), then [stop].", ""},
	}
	for _, c := range tests {
		got := ""
		if f := Links("s1", scene(c.text)); len(f) > 0 {
			got = f[0].Message
		}
		if got != c.want {
			t.Errorf("%q: got %q, want %q", c.text, got, c.want)
		}
	}
}

// the reader blanks link targets, and must leave an empty one to be seen
func TestEmptyLinksInMarkdown(t *testing.T) {
	src := []byte("---\nstatus: draft\n---\n\nSee [Free Pascal]() and [Go](https://go.dev) here.\n\n" +
		"```\n[in code]()\n```\n\n- [Oberon]( )\n")
	var got []string
	for _, sc := range Markdown(src).Scenes {
		for _, f := range Links(sc.ID, sc.Sentences) {
			got = append(got, f.Message)
		}
	}
	if len(got) != 2 || got[0] != "empty link: Free Pascal" || got[1] != "empty link: Oberon" {
		t.Errorf("got %q", got)
	}
}
