%foulpapers-spelling(1) user manual | version 0.0.1 774069b
% R. S. Doiel
% 2026-12-23

# NAME

foulpapers spelling — list misspelled words

# SYNOPSIS

foulpapers spelling [PATH]

# DESCRIPTION

Asks hunspell about the words of the prose and lists each one it does not know,
once for each sentence that holds it. hunspell uses your own dictionary
settings and personal word list. The project may also keep a word list,
foulpapers.words in its directory, one word to a line; lines starting with #
are ignored. Put names and terms there. Words are matched as written, capitals
included.

Code, front matter, link targets and URLs are not checked, nor is anything that
reads as a path, a file name, an identifier or an address. Headings and table
rows are not checked yet.

hunspell is optional. Without it foulpapers review says once that spelling was
not checked and runs the other checks, and foulpapers spelling exits 66.

PATH, the manuscripts read, the output, decisions and exit status are otherwise
as for foulpapers review.

# SEE ALSO

foulpapers help review, foulpapers help decide, hunspell(1)

