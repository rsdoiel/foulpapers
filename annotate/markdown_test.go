package annotate

import (
	"strings"
	"testing"
)

const sample = `---
title: A very good title
draft: true
---

# A really big heading
It was very old.

` + "```go\n// just code\n```" + `

    actually := indented()

@include-code-block really.go go
<!-- quite a note -->
- one [basically](http://example.org/just/very) item
- two items

## Scene two {#s2}

The end<span class="very">.</span> See http://example.org/really now.
`

func TestMarkdown_OnlyProseKeepsItsPlace(t *testing.T) {
	m := Markdown([]byte(sample))
	var got []string
	for _, sc := range m.Scenes {
		for _, s := range sc.Sentences {
			if len(s.Text) != s.End-s.Start {
				t.Errorf("offsets do not span %q", s.Text)
			}
			if i := strings.Index(s.Text, " "); i > 0 && sample[s.Start:s.Start+i] != s.Text[:i] {
				t.Errorf("offset %d does not point at %q", s.Start, s.Text)
			}
			got = append(got, sc.ID+"|"+strings.Join(strings.Fields(s.Text), " "))
		}
	}
	want := []string{
		"|It was very old.",
		"|one [basically] item",
		"|two items",
		"s2|The end .",
		"s2|See now.",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("got:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestMarkdown_StoryCommentNamesTheScene(t *testing.T) {
	m := Markdown([]byte("# One\n<!-- story: id=a1 -->\n\nText.\n"))
	if len(m.Scenes) != 1 || m.Scenes[0].ID != "a1" {
		t.Fatalf("scenes = %+v", m.Scenes)
	}
}

func TestMarkdown_Status(t *testing.T) {
	for front, want := range map[string]string{
		"":                                      "none",
		"---\ntitle: T\n---\n":                  "unpublished",
		"---\ndraft: true\n---\n":               "draft",
		"---\npubDate: 2026-01-02\n---\n":       "published",
		"---\ndatePublished: 2026-01-02\n---\n": "published",
		"---\nstatus: revising\ndraft: true\n---\n": "revising",
	} {
		m := Markdown([]byte(front + "Text.\n"))
		if m.Status != want {
			t.Errorf("%q: status = %q, want %q", front, m.Status, want)
		}
	}
	for s, want := range map[string]bool{"draft": true, "revising": true, "unpublished": true, "final": true, "published": false, "background": false, "none": false} {
		if Reviewable(s) != want {
			t.Errorf("Reviewable(%q) != %v", s, want)
		}
	}
}

// A fence closes only on its own mark, at least as long, indented at most
// three spaces and followed by nothing.
func TestMarkdown_FenceCloses(t *testing.T) {
	for name, src := range map[string]string{
		"indented mark":  "~~~\n        ~~~~~\n\nCode.\n~~~\n\nProse.\n",
		"text follows":   "```\n``` go\n\nCode.\n```\n\nProse.\n",
		"shorter mark":   "~~~~\n~~~\n\nCode.\n~~~~\n\nProse.\n",
		"other mark":     "```\n~~~\n\nCode.\n```\n\nProse.\n",
		"longer closes":  "```\nCode.\n`````  \n\nProse.\n",
		"indented close": "~~~\nCode.\n   ~~~\r\n\nProse.\n",
	} {
		var got []string
		for _, sc := range Markdown([]byte(src)).Scenes {
			for _, s := range sc.Sentences {
				got = append(got, s.Text)
			}
		}
		if len(got) != 1 || got[0] != "Prose." {
			t.Errorf("%s: sentences = %q, want only %q", name, got, "Prose.")
		}
	}
}
