%foulpapers-decide(1) user manual | version 0.0.1 774069b
% R. S. Doiel
% 2026-12-23

# NAME

foulpapers decide — record a decision about a finding

# SYNOPSIS

foulpapers decide ID accepted|dismissed [NOTE...]

# DESCRIPTION

Records a decision about a finding of the project you are in, with ID as
"foulpapers review" lists it. accepted means you agree and will fix it: the
finding stays open until the text changes. dismissed closes it.

An identical sentence in two manuscripts, with the same neighbours, has the
same ID in both. The decision is then recorded for each, and each file written
is named.

The decision is appended to NAME.fp beside the manuscript; commit it with the
manuscript. The first one in a project also adds "*.fp merge=union" to the
project's .gitattributes, so two machines' decisions merge without conflict.

# EXIT STATUS

0, 2, 66 and 70 as in foulpapers(1); 1 for an unknown ID; 65 when a sidecar
cannot be read.

