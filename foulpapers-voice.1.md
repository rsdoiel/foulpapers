%foulpapers-voice(1) user manual | version 0.0.1 774069b
% R. S. Doiel
% 2026-12-23

# NAME

foulpapers voice — compare a file with your published writing

# SYNOPSIS

foulpapers voice FILE

# DESCRIPTION

Measures the prose of a Markdown file and sets each figure beside its usual
range: the 5th to 95th percentile of the other published pieces in the same
project. A figure outside the range is marked below or above. About one piece
in ten falls outside any one range by chance, so a mark is a thing to look at,
not a fault.

The measures are sentence length, sentences over 35 words, word length, commas,
contractions, questions, the pronouns I, we and you, filler words, words ending
in -ly, and parentheses.

A piece is published when its front matter says so, by status, pubDate or
datePublished. It counts when it has 300 words or more, and 10 such pieces are
needed for a range; with fewer the file's figures are shown alone.

This is a report. It raises no findings, so there is nothing to decide.

# EXIT STATUS

0 when the report is made, whatever it shows; 2, 66 and 70 as in foulpapers(1),
2 also for a file that is not Markdown.

