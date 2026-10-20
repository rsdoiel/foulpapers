%foulpapers-init(1) user manual | version 0.0.1 b7cbe6d
% R. S. Doiel
% 2026-10-20

# NAME

foulpapers init — make the current directory a workspace

# SYNOPSIS

foulpapers init

# DESCRIPTION

Creates the knowledge database (agents/knowledge.db) in the current directory,
making it the workspace for all of the writer's projects. The projects are git
repositories directly beneath it. Run it once.

# EXIT STATUS

0, 2 and 70 as in foulpapers(1); 73 when the directory is already inside a
workspace.

