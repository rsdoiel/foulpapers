%foulpapers-ingest(1) user manual | version 0.0.1 76e8c13
% R. S. Doiel
% 2026-10-20

# NAME

foulpapers ingest — index manuscript files

# SYNOPSIS

foulpapers ingest FILE...

# DESCRIPTION

Indexes each Fountain or Markdown FILE into the project it lives in: the nearest
directory above it, beneath the workspace, that holds a foulpapers.yaml. A file is stored
under its path relative to the workspace, so the index stays valid when the
workspace sits elsewhere. An unchanged file is skipped but its story events are
still rebuilt. Every file is tried; the first failure, in command line order, decides the exit status, and the
number of files that failed is reported.
Warnings about story metadata that was not understood are written to standard
error.

# EXIT STATUS

0, 2, 66 and 70 as in foulpapers(1).

