%foulpapers-review(1) user manual | version 0.0.1 774069b
% R. S. Doiel
% 2026-12-23

# NAME

foulpapers review — list open findings

# SYNOPSIS

foulpapers review [PATH]

# DESCRIPTION

Runs the editorial checks on the project's Markdown manuscripts and lists each
open finding: its id, file and line, check, and message, then the sentence on an
indented line of its own. foulpapers annotates and never rewrites.

The checks so far:

doubled
: a word written twice in a row, as "the the", also across a line wrap

filler
: very, really, just, actually, quite and basically

latin
: e.g., i.e., etc., cf. and viz., each to be cut or moved to a note

complexity
: a sentence with three or more joining words, as "if", "which" and "but"

links
: a link or picture with no target, as "[Free Pascal]()"

length
: a sentence of more than 35 words, not counting inline code

passive
: a form of "be" followed by a past participle, as in "was written"

spelling
: a word hunspell does not know; see foulpapers help spelling

repeated
: a word of four letters or more used three or more times in one sentence;
  common words such as "that" and "with" do not count

A manuscript is reviewed when its status is draft, revising, unpublished or
final. A status key in the front matter wins; otherwise draft: true is draft, a
pubDate or datePublished is published, other front matter is unpublished, and a
file with none is not reviewed. Fountain files are not checked yet. The number
of files left out is reported on standard error.

A dismissed finding is not listed. An accepted one is listed, marked
[accepted], until the text changes. A dismissed sentence that has since been
edited is listed again, marked [drifted].

PATH is a project, or a directory or file in one, as seen from the current
directory. Without it the whole of the project you are in is reviewed.

To work through one kind of finding at a time use foulpapers filler,
complexity, doubled, latin, length, links, passive or repeated, or
foulpapers clarity for all of those but filler and links.

# EXIT STATUS

0 when nothing is open, 1 when something is, 2, 66 and 70 as in foulpapers(1);
65 when a sidecar cannot be read.

