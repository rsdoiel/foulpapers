%foulpapers-review(1) user manual | version 0.0.1 1acf682
% R. S. Doiel
% 2026-10-20

# NAME

foulpapers review — list open findings

# SYNOPSIS

foulpapers review [PROJECT]

# DESCRIPTION

Runs the editorial checks on the project's Markdown manuscripts and lists each
open finding: its id, file and line, check, and message, then the sentence on an
indented line of its own. The one check so far is
filler words. foulpapers annotates and never rewrites.

A manuscript is reviewed when its status is draft, revising, unpublished or
final. A status key in the front matter wins; otherwise draft: true is draft, a
pubDate or datePublished is published, other front matter is unpublished, and a
file with none is not reviewed. Fountain files are not checked yet. The number
of files left out is reported on standard error.

A dismissed finding is not listed. An accepted one is listed, marked
[accepted], until the text changes. A dismissed sentence that has since been
edited is listed again, marked [drifted].

# EXIT STATUS

0 when nothing is open, 1 when something is, 2, 66 and 70 as in foulpapers(1);
65 when a sidecar cannot be read.

