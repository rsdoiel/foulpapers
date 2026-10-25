package annotate

import "testing"

func TestNormalize(t *testing.T) {
	tests := []struct{ name, in, want string }{
		{"whitespace runs", "a  b\t\nc", "a b c"},
		{"trim", "  a b  ", "a b"},
		{"case kept", "The Cat", "The Cat"},
		{"curly double quotes", "“Hi,” she said", `"Hi," she said`},
		{"curly single quotes", "don’t ‘go’", `don't 'go'`},
		{"nfc", "café", "café"},
		{"markdown emphasis", "a **bold** and *italic* word", "a bold and italic word"},
		{"fountain underline", "a _underlined_ word", "a underlined word"},
		{"underscore inside identifier kept", "call snake_case now", "call snake_case now"},
		{"empty", "   ", ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := Normalize(tc.in); got != tc.want {
				t.Errorf("Normalize(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestSentenceHashIgnoresFormatting(t *testing.T) {
	a := SentenceHash("She said “no” to the *offer*.")
	b := SentenceHash("She  said \"no\"\nto the offer.")
	if a != b {
		t.Errorf("hashes differ for sentences that normalise alike: %s %s", a, b)
	}
	if c := SentenceHash("She said yes."); c == a {
		t.Error("different sentences share a hash")
	}
	if len(a) != 16 {
		t.Errorf("hash length = %d, want 16", len(a))
	}
}

func TestContextHashDependsOnBothNeighbours(t *testing.T) {
	base := ContextHash("Before.", "After.")
	if ContextHash("Before.", "Other.") == base {
		t.Error("next sentence not part of the context hash")
	}
	if ContextHash("Other.", "After.") == base {
		t.Error("previous sentence not part of the context hash")
	}
	if ContextHash("Before.", "After.") != base {
		t.Error("context hash is not stable")
	}
	// the boundary matters: "ab"+"c" is not "a"+"bc"
	if ContextHash("ab", "c") == ContextHash("a", "bc") {
		t.Error("context hash does not separate its two parts")
	}
}

func TestFindingIDStableAndDistinct(t *testing.T) {
	a := Anchor{S: "s1", C: "c1"}
	id := FindingID("passive", a, "scene-1")
	if id != FindingID("passive", a, "scene-1") {
		t.Error("id not stable")
	}
	for name, other := range map[string]string{
		"check":  FindingID("filler", a, "scene-1"),
		"anchor": FindingID("passive", Anchor{S: "s2", C: "c1"}, "scene-1"),
		"scene":  FindingID("passive", a, "scene-2"),
	} {
		if other == id {
			t.Errorf("id does not depend on %s", name)
		}
	}
}
