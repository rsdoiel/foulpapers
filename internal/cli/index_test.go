package cli

import (
	"bytes"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// "help index" lists every topic that has a page, each once, and nothing else.
func TestHelpIndexListsEveryTopic(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := Run([]string{"help", "index"}, &out, &errOut); code != 0 {
		t.Fatalf("exit %d: %s", code, errOut.String())
	}
	_, list, ok := strings.Cut(out.String(), "# TOPICS\n")
	if !ok {
		t.Fatalf("no TOPICS section: %q", out.String())
	}
	var got []string
	for _, m := range regexp.MustCompile(`(?m)^([a-z-]+)\n: \S`).FindAllStringSubmatch(list, -1) {
		got = append(got, m[1])
	}
	want := []string{"index"}
	for v := range verbHelp {
		want = append(want, v)
	}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("topics = %v, want %v", got, want)
	}
}

// index is a help topic and not a verb
func TestIndexIsNotAVerb(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := Run([]string{"index"}, &out, &errOut); code != ExitUsage {
		t.Errorf("exit %d", code)
	}
}
