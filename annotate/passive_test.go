package annotate

import (
	"os"
	"testing"
)

func TestPassiveGolden(t *testing.T) {
	text, err := os.ReadFile("testdata/passive/prose.md")
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile("testdata/passive/prose.golden")
	if err != nil {
		t.Fatal(err)
	}
	fs := Passive("s1", Split(string(text)))
	if got := golden(fs); got != string(want) {
		t.Errorf("passive findings differ\n--- got\n%s--- want\n%s", got, want)
	}
}
