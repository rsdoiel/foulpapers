package annotate

import (
	"os"
	"testing"
)

func TestComplexityGolden(t *testing.T) {
	text, err := os.ReadFile("testdata/complexity/prose.md")
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile("testdata/complexity/prose.golden")
	if err != nil {
		t.Fatal(err)
	}
	fs := Complexity("s1", Split(string(text)))
	if got := golden(fs); got != string(want) {
		t.Errorf("complexity findings differ\n--- got\n%s--- want\n%s", got, want)
	}
}
