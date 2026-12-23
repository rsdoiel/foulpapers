package annotate

import (
	"regexp"
	"strings"

	"github.com/rsdoiel/knowledge"
	"gopkg.in/yaml.v3"
)

/** Scene is the prose between two headings. ID is the heading's {#id} or the id
 * of its story comment, and empty when it has neither.
 */
type Scene struct {
	ID        string
	Sentences []Sentence
}

/** Manuscript is what the checks read from a file: its inferred status (DR-0002)
 * and its prose. Sentence offsets are into the file as read.
 */
type Manuscript struct {
	Status string
	Scenes []Scene
}

/** Reviewable reports whether review covers a manuscript of this status.
 *
 * Parameters:
 *   status (string) — as Manuscript.Status
 *
 * Returns:
 *   bool — true for draft, revising, unpublished and final
 *
 * Example:
 *   annotate.Reviewable("published") // false
 */
func Reviewable(status string) bool {
	switch status {
	case "draft", "revising", "unpublished", "final":
		return true
	}
	return false
}

var (
	frontMatter = regexp.MustCompile(`\A---[ \t]*\r?\n((?s:.*?))\n?---[ \t]*(\r?\n|\z)`)
	headingLine = regexp.MustCompile(`^ {0,3}#{1,6}[ \t]`)
	headingID   = regexp.MustCompile(`\{#([^}\s]+)[^}]*\}[ \t#]*\r?$`)
	listMarker  = regexp.MustCompile(`^\s*([-*+]|\d+[.)]|>|\[\^[^\]]+\]:)[ \t]+`)
	fenceLine   = regexp.MustCompile("^ {0,3}(```+|~~~+)")
	htmlComment = regexp.MustCompile(`(?s)<!--.*?-->`)
	notProse    = regexp.MustCompile(`\]\([ \t]*[^)\s][^)\n]*\)|<[^>\n]+>|https?://[^\s)\]]+`)
)

// blank overwrites everything but newlines with spaces, so offsets hold.
func blank(b []byte) {
	for i := range b {
		if b[i] != '\n' {
			b[i] = ' '
		}
	}
}

// closesFence reports whether line closes the block opened by fence: the same
// mark, at least as long, indented at most three spaces, with nothing after it.
func closesFence(line, fence string) bool {
	mark := fenceLine.FindString(line)
	return strings.HasPrefix(strings.TrimLeft(mark, " "), fence) &&
		strings.TrimSpace(line[len(mark):]) == ""
}

func statusOf(front []byte) string {
	var m map[string]any
	// front matter that cannot be read is still front matter
	_ = yaml.Unmarshal(front, &m)
	if s, ok := m["status"].(string); ok && s != "" {
		return s
	}
	if d, ok := m["draft"].(bool); ok && d {
		return "draft"
	}
	if m["pubDate"] != nil || m["datePublished"] != nil {
		return "published"
	}
	return "unpublished"
}

/** Markdown reads a Markdown manuscript. Front matter, headings, fenced and
 * indented code, include lines, HTML comments and tags, link targets and URLs
 * are left out (DR-0003); an empty link target stays, for Links to see. Each paragraph, list item and quoted line starts its
 * own sentence.
 *
 * Parameters:
 *   src ([]byte) — the file as read; it is not changed
 *
 * Returns:
 *   Manuscript — status and the prose of each scene that has any
 *
 * Example:
 *   m := annotate.Markdown(src)
 *   for _, sc := range m.Scenes { _ = annotate.Check(sc.ID, sc.Sentences) }
 */
func Markdown(src []byte) Manuscript {
	text := append([]byte(nil), src...)
	m := Manuscript{Status: "none"}
	if f := frontMatter.FindSubmatchIndex(text); f != nil {
		m.Status = statusOf(src[f[2]:f[3]])
		blank(text[:f[1]])
	}

	var scene Scene
	afterHeading := false
	start := -1 // start of the block being gathered
	flush := func(end int) {
		if start < 0 {
			return
		}
		block := append([]byte(nil), text[start:end]...)
		for _, r := range htmlComment.FindAllIndex(block, -1) {
			blank(block[r[0]:r[1]])
		}
		for _, r := range notProse.FindAllIndex(block, -1) {
			if block[r[0]] == ']' {
				r[0]++
			}
			blank(block[r[0]:r[1]])
		}
		for _, s := range Split(string(block)) {
			s.Start += start
			s.End += start
			scene.Sentences = append(scene.Sentences, s)
		}
		start = -1
	}
	endScene := func() {
		if len(scene.Sentences) > 0 {
			m.Scenes = append(m.Scenes, scene)
		}
		scene = Scene{}
	}

	fence, comment := "", false
	for pos := 0; pos < len(text); {
		end := pos
		for end < len(text) && text[end] != '\n' {
			end++
		}
		if end < len(text) {
			end++
		}
		line := string(text[pos:end])
		trimmed := strings.TrimSpace(line)
		skip := false
		switch {
		case fence != "":
			if closesFence(line, fence) {
				fence = ""
			}
			skip = true
		case comment:
			comment = !strings.Contains(line, "-->")
			skip = true
		case fenceLine.MatchString(line):
			fence = fenceLine.FindStringSubmatch(line)[1]
			skip = true
		case strings.HasPrefix(trimmed, "<!--"):
			if afterHeading {
				if j := strings.Index(string(text[pos:]), "-->"); j >= 0 {
					if _, id, _, ok := knowledge.ParseStoryComment(strings.TrimSpace(string(text[pos : pos+j+3]))); ok && id != "" {
						scene.ID = id
					}
				}
			}
			i := strings.Index(line, "-->")
			comment = i < 0
			// text after the closing mark is prose
			skip = comment || strings.TrimSpace(line[i+3:]) == ""
		case headingLine.MatchString(line):
			flush(pos)
			endScene()
			if id := headingID.FindStringSubmatch(strings.TrimRight(line, "\n")); id != nil {
				scene.ID = id[1]
			}
			afterHeading = true
			pos = end
			continue
		case trimmed == "", strings.HasPrefix(trimmed, "@include-"), strings.HasPrefix(trimmed, "|"):
			skip = true
		case start < 0 && (strings.HasPrefix(line, "    ") || strings.HasPrefix(line, "\t")) && !listMarker.MatchString(line):
			skip = true
		}
		if trimmed != "" && !strings.HasPrefix(trimmed, "<!--") {
			afterHeading = false
		}
		switch {
		case skip:
			flush(pos)
		case listMarker.MatchString(line):
			flush(pos)
			blank(text[pos : pos+len(listMarker.FindString(line))])
			start = pos
		case start < 0:
			start = pos
		}
		pos = end
	}
	flush(len(text))
	endScene()
	return m
}
