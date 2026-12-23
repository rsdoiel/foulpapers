%foulpapers-init(1) user manual | version 0.0.1 76e8c13
% R. S. Doiel
% 2026-10-20

# NAME

foulpapers init — make the current directory a workspace

# SYNOPSIS

foulpapers init

# DESCRIPTION

Creates the knowledge database (agents/knowledge.db) in the current directory,
making it the workspace for all of the writer's projects. The projects are
directories with a foulpapers.yaml beneath it. Run it once.

A fresh clone of a workspace holds agents/knowledge.jsonl but no database.
Do not run init there. Build the database with "kb import -in
agents/knowledge.jsonl"; until then every verb exits 66 and says so.

# EXIT STATUS

0, 2 and 70 as in foulpapers(1); 73 when the directory is already inside a
workspace.

