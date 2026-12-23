%foulpapers-new(1) user manual | version 0.0.1 774069b
% R. S. Doiel
% 2026-12-23

# NAME

foulpapers new — make a directory a project

# SYNOPSIS

foulpapers new [DIR]

# DESCRIPTION

Writes a foulpapers.yaml in DIR, which makes it a project. DIR is the current
directory when left out, and is created when it does not exist. It must lie
beneath the workspace, which is found from the current directory. A project may
sit inside another; a file belongs to the nearest one. An existing
foulpapers.yaml is never overwritten.

# EXIT STATUS

0, 66 and 70 as in foulpapers(1); 2 when DIR is the workspace itself or lies
outside it; 73 when DIR is already a project or is a file.

