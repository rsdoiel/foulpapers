%foulpapers-check(1) user manual | version 0.0.1 774069b
% R. S. Doiel
% 2026-12-23

# NAME

foulpapers check — report continuity problems and unmatched decisions

# SYNOPSIS

foulpapers check [PROJECT]

# DESCRIPTION

Reports problems in the project's story data: unnumbered scenes, contradictory
or unresolvable times, unknown references and similar. The report is advisory and
changes nothing. It prints one finding per line and exits 1 when there is any, 0
when there is none.

It also lists each orphan-decision: one recorded by "foulpapers decide" that no
finding takes any more, because the sentence was deleted or rewritten, the fix
was made, or the manuscript is gone. The line names the sidecar, the decision,
its check, ID, date and note. Orphans do not change the exit status, and the
decisions stay in their .fp files.

PROJECT is a directory name in the workspace. Inside a project it may be left
out.

# EXIT STATUS

0, 1, 2, 66 and 70 as in foulpapers(1).

