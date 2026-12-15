%foulpapers-decide(1) user manual | version 0.0.1 1acf682
% R. S. Doiel
% 2026-10-20

# NAME

foulpapers decide — record a decision about a finding

# SYNOPSIS

foulpapers decide ID accepted|dismissed [NOTE...]

# DESCRIPTION

Records a decision about a finding of the project you are in, with ID as
"foulpapers review" lists it. accepted means you agree and will fix it: the
finding stays open until the text changes. dismissed closes it.

The decision is appended to NAME.fp beside the manuscript; commit it with the
manuscript. The first one in a project also adds "*.fp merge=union" to the
project's .gitattributes, so two machines' decisions merge without conflict.

# EXIT STATUS

0, 2, 66 and 70 as in foulpapers(1); 2 also for an unknown ID; 65 when a
sidecar cannot be read.

