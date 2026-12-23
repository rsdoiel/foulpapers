package cli

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/rsdoiel/foulpapers/annotate"
)

func TestReviewAndDecide(t *testing.T) {
	root := writing(t)
	run(t, "init")
	text := "---\ndraft: true\n---\nIt was very cold.\n"
	if err := os.WriteFile(filepath.Join(root, "the-fire", "a.md"), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, errOut := run(t, "review", "the-fire")
	f := strings.Fields(out)
	if code != 1 || len(f) < 3 || f[1] != "the-fire/a.md:4" || f[2] != "filler" {
		t.Fatalf("review = %d %q %q", code, out, errOut)
	}
	if !strings.Contains(errOut, "1 Fountain") {
		t.Errorf("stderr should say Fountain was not checked: %q", errOut)
	}
	id := f[0]
	t.Chdir(filepath.Join(root, "the-fire"))

	code, out, errOut = run(t, "decide", id, "accepted", "will", "fix")
	if code != 0 || !strings.Contains(out, "the-fire/a.md.fp") || !strings.Contains(out, ".gitattributes") {
		t.Fatalf("decide = %d %q %q", code, out, errOut)
	}
	if code, out, _ = run(t, "review"); code != 1 || !strings.Contains(out, "[accepted]") {
		t.Errorf("accepted: %d %q", code, out)
	}
	run(t, "decide", id, "dismissed")
	if code, out, _ = run(t, "review"); code != 0 || out != "" {
		t.Errorf("dismissed: %d %q", code, out)
	}
	for _, args := range [][]string{{"decide"}, {"decide", id}, {"decide", id, "maybe"}, {"decide", "nope", "accepted"}, {"review", "a", "b"}} {
		if code, _, _ := run(t, args...); code != 2 {
			t.Errorf("%v: code = %d, want 2", args, code)
		}
	}
	if err := os.WriteFile("a.md.fp", []byte("not json\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, _, _ := run(t, "review"); code != 65 {
		t.Errorf("malformed sidecar: code = %d, want 65", code)
	}
}

func TestReviewShowsTheSentenceAsWritten(t *testing.T) {
	root := writing(t)
	run(t, "init")
	text := "---\ndraft: true\n---\nFirst one. It is very\n[cold](http://example.org/x) out.\n"
	if err := os.WriteFile(filepath.Join(root, "the-fire", "a.md"), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	_, out, _ := run(t, "review", "the-fire")
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	want := "    It is very [cold](http://example.org/x) out."
	if len(lines) != 2 || lines[1] != want {
		t.Errorf("review = %q, want the second line %q", out, want)
	}
}

func TestReviewAndTheCheckVerbs(t *testing.T) {
	root := writing(t)
	run(t, "init")
	for _, name := range []string{"a.md", "b.md"} {
		text := "---\ndraft: true\n---\nIt was very cold, e.g. icy.\n"
		if err := os.WriteFile(filepath.Join(root, "the-fire", name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range []struct {
		args []string
		code int
		n    int
	}{
		{[]string{"review", "the-fire"}, 1, 4},
		{[]string{"review", "the-fire/a.md"}, 1, 2},
		{[]string{"filler", "the-fire"}, 1, 2},
		{[]string{"clarity", "the-fire"}, 1, 2},
		{[]string{"clarity", "the-fire/a.md"}, 1, 1},
		{[]string{"latin", "the-fire/b.md"}, 1, 1},
		{[]string{"length", "the-fire"}, 0, 0},
		{[]string{"repeated", "the-fire/a.md"}, 0, 0},
	} {
		code, out, errOut := run(t, c.args...)
		if n := strings.Count(out, "\n") / 2; code != c.code || n != c.n {
			t.Errorf("%v = %d, %d findings, %q; want %d, %d", c.args, code, n, errOut, c.code, c.n)
		}
	}
	for _, c := range []struct {
		args []string
		code int
	}{
		{[]string{"filler", "the-fire/none.md"}, 66},
		{[]string{"filler", "."}, 2},
		{[]string{"filler", "a", "b"}, 2},
		{[]string{"review", "-check", "latin"}, 2},
	} {
		if code, _, errOut := run(t, c.args...); code != c.code {
			t.Errorf("%v = %d %q, want %d", c.args, code, errOut, c.code)
		}
	}
	t.Chdir(filepath.Join(root, "the-fire"))
	if code, out, errOut := run(t, "latin"); code != 1 || strings.Count(out, "\n") != 4 {
		t.Errorf("latin in the project = %d %q %q", code, out, errOut)
	}
}

// clarity names checks by string; each must be one annotate runs
func TestClarityRunsRealChecks(t *testing.T) {
	if got := strings.Join(checkGroups["clarity"], " "); got != "latin length repeated" {
		t.Errorf("clarity = %q", got)
	}
	for _, name := range checkGroups["clarity"] {
		if !slices.Contains(annotate.Names(), name) {
			t.Errorf("clarity names %q, which is not a check", name)
		}
	}
}

func TestEveryCheckHasAVerb(t *testing.T) {
	for _, name := range annotate.Names() {
		if _, ok := verbHelp[name]; !ok {
			t.Errorf("check %q has no verb", name)
		}
	}
}

func TestSpelling(t *testing.T) {
	root := writing(t)
	run(t, "init")
	text := "---\ndraft: true\n---\nIt was very managable.\n"
	if err := os.WriteFile(filepath.Join(root, "the-fire", "a.md"), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, _ := run(t, "spelling", "the-fire")
	if code != 1 || !strings.Contains(out, "spelling: managable") || strings.Contains(out, "filler") {
		t.Errorf("spelling = %d %q", code, out)
	}
	t.Setenv("PATH", t.TempDir())
	const skipped = "hunspell is not installed"
	if code, _, errOut := run(t, "spelling", "the-fire"); code != 66 || !strings.Contains(errOut, skipped) {
		t.Errorf("spelling without hunspell = %d %q", code, errOut)
	}
	if code, _, errOut := run(t, "review", "the-fire"); code != 1 || strings.Count(errOut, skipped) != 1 {
		t.Errorf("review without hunspell = %d %q", code, errOut)
	}
	if _, _, errOut := run(t, "filler", "the-fire"); strings.Contains(errOut, skipped) {
		t.Errorf("filler should not mention hunspell: %q", errOut)
	}
}

func TestVoice(t *testing.T) {
	root := writing(t)
	run(t, "init")
	write := func(name, front, body string) {
		text := "---\n" + front + "\n---\n" + body
		if err := os.WriteFile(filepath.Join(root, "the-fire", name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	body := strings.Repeat("One two three four five six seven eight nine ten.\n", 30)
	write("draft.md", "draft: true", "You and you.\n")
	code, out, _ := run(t, "voice", "the-fire/draft.md")
	if code != 0 || !strings.Contains(out, "0 published") || !strings.Contains(out, "you, your per 1000") || !strings.Contains(out, "short") {
		t.Errorf("nothing published: %d %q", code, out)
	}
	for _, n := range "abcdefghij" {
		write(string(n)+".md", "pubDate: 2025-01-01", body)
	}
	code, out, _ = run(t, "voice", "the-fire/draft.md")
	if code != 0 || !strings.Contains(out, "10 published") || !strings.Contains(out, "above") || !strings.Contains(out, "below") {
		t.Errorf("voice = %d %q", code, out)
	}
	for args, want := range map[string]int{"voice": 2, "voice the-fire": 2, "voice a.md b.md": 2, "voice none.md": 66} {
		if code, _, _ := run(t, strings.Fields(args)...); code != want {
			t.Errorf("%s: %d, want %d", args, code, want)
		}
	}
}
