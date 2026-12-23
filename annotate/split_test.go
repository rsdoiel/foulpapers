package annotate

import (
	"reflect"
	"testing"
)

func texts(ss []Sentence) []string {
	var out []string
	for _, s := range ss {
		out = append(out, s.Text)
	}
	return out
}

func TestSplit(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []string
	}{
		{"empty", "", nil},
		{"blank", "  \n\n ", nil},
		{"one", "It was done.", []string{"It was done."}},
		{"no final stop", "It was done", []string{"It was done"}},
		{"two", "It was done. Nobody came.", []string{"It was done.", "Nobody came."}},
		{"question and bang", "Who? Me! Yes.", []string{"Who?", "Me!", "Yes."}},
		{"soft wrap joins", "It was\ndone. Nobody\ncame.", []string{"It was\ndone.", "Nobody\ncame."}},
		{"paragraph break splits without a stop", "A heading\n\nThen text.", []string{"A heading", "Then text."}},
		{"lowercase after stop continues", "see v1.2 of the tool. Then go.", []string{"see v1.2 of the tool.", "Then go."}},
		{"decimal", "It cost 3.14 dollars. Odd.", []string{"It cost 3.14 dollars.", "Odd."}},
		{"title abbreviations", "Dr. Smith met Mrs. Jones. They talked.", []string{"Dr. Smith met Mrs. Jones.", "They talked."}},
		{"initials", "J. R. R. Tolkien wrote it. Good.", []string{"J. R. R. Tolkien wrote it.", "Good."}},
		{"vs", "Go vs. Rust is old. Skip it.", []string{"Go vs. Rust is old.", "Skip it."}},
		{"ellipsis then lowercase", "Well... maybe so. Fine.", []string{"Well... maybe so.", "Fine."}},
		{"ellipsis then capital", "He waited... Nothing came.", []string{"He waited...", "Nothing came."}},

		// names that start small and carry a capital later
		{"macOS starts a sentence", "I moved. macOS was new.", []string{"I moved.", "macOS was new."}},
		{"iPhone after a quote", "He said \"no.\" iPhone users left.", []string{"He said \"no.\"", "iPhone users left."}},
		{"eBay after a question", "Why? eBay knows.", []string{"Why?", "eBay knows."}},
		{"abbreviation before macOS", "Use a system, e.g. macOS, here.", []string{"Use a system, e.g. macOS, here."}},
		{"title before a name", "Ask Dr. deVries today.", []string{"Ask Dr. deVries today."}},
		{"all lowercase name continues", "I ran it. npm failed.", []string{"I ran it. npm failed."}},

		// the author's Latin abbreviations (DR-0003)
		{"e.g. mid sentence", "Use a tool, e.g. a linter, early. Then rest.", []string{"Use a tool, e.g. a linter, early.", "Then rest."}},
		{"i.e. before capital", "It is fast, i.e. Fast enough. Done.", []string{"It is fast, i.e. Fast enough.", "Done."}},
		{"cf. and viz.", "Compare cf. Smith and viz. Jones. Next.", []string{"Compare cf. Smith and viz. Jones.", "Next."}},
		{"e.g. with comma", "Some tools (e.g., grep) help. Others do not.", []string{"Some tools (e.g., grep) help.", "Others do not."}},
		{"etc. ending a sentence", "We use grep, sed, etc. Then awk.", []string{"We use grep, sed, etc.", "Then awk."}},
		{"etc. mid sentence", "grep, sed, etc. are useful. Yes.", []string{"grep, sed, etc. are useful.", "Yes."}},

		// quoted speech
		{"tag after quote", "\"Go away,\" she said. \"Now.\"", []string{"\"Go away,\" she said.", "\"Now.\""}},
		{"bang then tag", "\"Stop!\" he said. He left.", []string{"\"Stop!\" he said.", "He left."}},
		{"quote ends sentence", "\"I am done.\" He left.", []string{"\"I am done.\"", "He left."}},
		{"curly quotes", "“I am done.” He left.", []string{"“I am done.”", "He left."}},
		{"closing paren", "It ended (finally.) Then it began.", []string{"It ended (finally.)", "Then it began."}},
		{"question tag", "\"Why?\" she asked. \"Because.\"", []string{"\"Why?\" she asked.", "\"Because.\""}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := texts(Split(tc.in))
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("Split(%q)\n got %q\nwant %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestSplitOffsetsIndexTheInput(t *testing.T) {
	in := "First one.  Second one!\n\n\"Third,\" he said. Fourth."
	for _, s := range Split(in) {
		if in[s.Start:s.End] != s.Text {
			t.Errorf("in[%d:%d] = %q, Text = %q", s.Start, s.End, in[s.Start:s.End], s.Text)
		}
	}
}

func TestSplitMultibyteOffsets(t *testing.T) {
	in := "Café “open” now. Naïve end."
	ss := Split(in)
	if len(ss) != 2 {
		t.Fatalf("got %q", texts(ss))
	}
	for _, s := range ss {
		if in[s.Start:s.End] != s.Text {
			t.Errorf("offset mismatch: %q vs %q", in[s.Start:s.End], s.Text)
		}
	}
}
