package cli

import (
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// The Makefile's VERBS list generates one man-page source per verb; a verb
// missing from it would quietly get no page.
func TestMakefileVerbsMatchTheVerbs(t *testing.T) {
	mk, err := os.ReadFile("../../Makefile")
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`(?m)^VERBS = (.*)$`).FindSubmatch(mk)
	if m == nil {
		t.Fatal("Makefile has no VERBS line")
	}
	got := strings.Fields(string(m[1]))
	var want []string
	for v := range verbHelp {
		want = append(want, v)
	}
	sort.Strings(got)
	sort.Strings(want)
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("Makefile VERBS = %v, verbs = %v", got, want)
	}
}

func TestMainHelpNamesEveryVerb(t *testing.T) {
	for v := range verbHelp {
		if !strings.Contains(HelpText, "{app_name} help "+v) && !strings.Contains(HelpText, "\n"+v) {
			t.Errorf("foulpapers(1) does not mention %q", v)
		}
	}
}
