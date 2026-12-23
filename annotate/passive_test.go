package annotate

import (
	"os"
	"strings"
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

// 's before a participle is "has" when an object follows it.
func TestPassive_SIsHasBeforeAnObject(t *testing.T) {
	for text, want := range map[string]string{
		"It's raised questions about rights.": "",
		"It's made a difference.":             "",
		"She's found the file.":               "",
		"It's raised.":                        "'s raised",
		"It's raised in the spring.":          "'s raised",
		"It's written by the team.":           "'s written",
		"It's set up once.":                   "'s set",
		"It's shown below.":                   "'s shown",
		"It's called a dialog.":               "'s called",
		"It's been raised many times.":        "'s been raised",
		"The bar is raised questions or not.": "is raised",
	} {
		if got := strings.Join(passivesIn(text), ", "); got != want {
			t.Errorf("%q: passives = %q, want %q", text, got, want)
		}
	}
}
