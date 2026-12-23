package annotate

import (
	"os"
	"testing"
)

func TestLatinGolden(t *testing.T) {
	text, err := os.ReadFile("testdata/latin/prose.md")
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile("testdata/latin/prose.golden")
	if err != nil {
		t.Fatal(err)
	}
	if got := golden(Latin("s1", Split(string(text)))); got != string(want) {
		t.Errorf("latin findings differ\n--- got\n%s--- want\n%s", got, want)
	}
}

func TestCheckRunsAllInTextOrder(t *testing.T) {
	fs := Check("s1", scene("Use one, e.g. this.", "It is very good."))
	if len(fs) != 2 || fs[0].Check != "latin" || fs[1].Check != "filler" {
		t.Errorf("got %+v", fs)
	}
}
