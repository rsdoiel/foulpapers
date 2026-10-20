%foulpapers-check(1) user manual | version 0.0.1 b7cbe6d
% R. S. Doiel
% 2026-10-20

# NAME

foulpapers check — report continuity problems

# SYNOPSIS

foulpapers check [PROJECT]

# DESCRIPTION

Reports problems in the project's story data: unnumbered scenes, contradictory
or unresolvable times, unknown references and similar. The report is advisory and
changes nothing. It prints one finding per line and exits 1 when there is any, 0
when there is none.

PROJECT is a directory name in the workspace. Inside a project it may be left
out.

# EXIT STATUS

0, 1, 2, 66 and 70 as in foulpapers(1).

