package foulpapers

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

// piece is a published or draft article of n sentences of ten words.
func piece(front string, n int) string {
	return "---\n" + front + "\n---\n" + strings.Repeat("One two three four five six seven eight nine ten.\n", n)
}

func TestVoice(t *testing.T) {
	root := newWorkspace(t, "p")
	draft := filepath.Join(root, "p", "draft.md")
	write(t, draft, piece("draft: true", 40)+"You, you, you.\n")
	for i := range 9 {
		write(t, filepath.Join(root, "p", fmt.Sprintf("old%d.md", i)), piece("pubDate: 2025-01-01", 30))
	}
	write(t, filepath.Join(root, "p", "short.md"), piece("pubDate: 2025-01-01", 29))
	write(t, filepath.Join(root, "p", "other.md"), piece("draft: true", 30))
	ws := openWorkspace(t, root)
	r, err := ws.Voice(draft)
	if err != nil || r.Pieces != 9 || r.HasRange() || r.Lines[0].High != 0 || r.Words != 403 {
		t.Fatalf("nine pieces: %+v, %v", r, err)
	}
	tenth := filepath.Join(root, "p", "old9.md")
	write(t, tenth, piece("pubDate: 2025-01-01", 30))
	r, err = ws.Voice(draft)
	if err != nil || !r.HasRange() || r.Lines[0].Low != 10 || r.Lines[0].High != 10 || r.Lines[8].Value == 0 || r.Lines[8].High != 0 {
		t.Fatalf("ten pieces: %+v, %v", r, err)
	}
	// a published piece is not compared with itself
	if r, _ = ws.Voice(tenth); r.Pieces != 9 {
		t.Errorf("itself counted: %d", r.Pieces)
	}
	if _, err := ws.Voice(filepath.Join(root, "p")); !errors.Is(err, ErrNotMarkdown) {
		t.Errorf("directory: %v", err)
	}
}
