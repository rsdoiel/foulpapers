%foulpapers(1) user manual | version 0.0.1 774069b
% R. S. Doiel
% 2026-12-23

# NAME

foulpapers — a writer's terminal application and editorial assistant

# SYNOPSIS

foulpapers [-h|-help] [-l|-license] [-v|-version]

foulpapers VERB [PARAMETERS...]

foulpapers help [TOPIC]

foulpapers version

foulpapers license

# DESCRIPTION

foulpapers is an editorial assistant for a writer. It reviews Markdown drafts
for wordiness, hard-to-follow sentences, doubled words, empty links and
spelling, and records what you decide about each finding. It also indexes
manuscripts written in Fountain or Markdown and reports on their story
structure: scenes, story time kept separate from narrative order, and
continuity problems. It annotates; it does not author. The manuscript files are
the source of truth and the knowledge database in the workspace is a derived
index. The editorial checks do not read Fountain yet.

# WORKSPACE AND PROJECTS

A workspace is a directory holding one knowledge database (agents/knowledge.db),
shared by all the writer's projects. A project is a directory beneath the
workspace that holds a foulpapers.yaml; a collection of related pieces is a
project. foulpapers assumes nothing about version control. foulpapers finds the workspace
by walking up from the current directory. It takes the project from where you
are, or from the project name you give.

    ~/Writing/              the workspace
      the-long-fire/        a project: drafts for one work
      salt-road/            another project

Create a workspace with "foulpapers init" in its directory, and a project with
"foulpapers new".

# STANDARD OPTIONS

Each is accepted with one or two dashes: -help and --help are the same option.

-h, -help
: display this help page. "foulpapers VERB -help" prints that verb's page

-l, -license
: display the license

-v, -version
: display the program name, version and release hash

# VERBS

help [TOPIC]
: display this page, or a verb's page, as -help does; "help index" lists the
  topics

version
: display the version, as -version does

license
: display the license, as -license does

init
: make the current directory a workspace

new [DIR]
: make DIR, by default the current directory, a project

ingest FILE...
: index manuscript files, each into the project it lives in

scenes [PROJECT]
: list a project's scenes in manuscript order

timeline [PROJECT]
: list a project's scenes in story time; scenes whose order is not
  established are marked

check [PROJECT]
: report continuity problems (advisory), which exit 1, and decisions that no
  finding takes any more

review [PATH]
: list the open findings of the editorial checks; exits 1 when there are any

clarity [PATH]
: list the open findings on whether a reader can follow a sentence:
  complexity, doubled, latin, length, passive and repeated

spelling [PATH]
: list the words hunspell does not know

voice FILE
: compare a file's measures with the project's published writing

complexity [PATH], doubled [PATH], filler [PATH], latin [PATH], length [PATH], links [PATH], passive [PATH], repeated [PATH]
: list the open findings of one check

decide ID accepted|dismissed [NOTE...]
: record your decision about one finding of the current project

PROJECT is a directory name in the workspace. PATH is a project, or a
directory or file in one, as seen from the current directory. Both may be left
out inside a project.

# EXIT STATUS

0
: success

1
: check found problems, review has open findings, or decide was given an ID
  that no finding has

2
: the command line is wrong: unknown verb or option, missing or surplus
  argument, or a name or file that is not in a project

65
: a sidecar (.fp) file or the database holds what cannot be read

66
: no workspace was found, a named file is missing, or spelling was asked for
  without hunspell

69
: hunspell is installed but failed

70
: an internal error

73
: init was run inside an existing workspace, or new on an existing project or
  where a file is in the way

74
: a read or write failed part way

75
: the database is locked; try again

77
: the system refused access to a file or directory

Any verb may also exit 70, 74, 75 or 77.

# SEE ALSO

foulpapers help index, foulpapers help init, foulpapers help new, foulpapers help ingest, foulpapers help scenes, foulpapers help timeline,
foulpapers help check, foulpapers help review, foulpapers help clarity, foulpapers help spelling, foulpapers help voice, foulpapers help complexity, foulpapers help doubled, foulpapers help filler, foulpapers help latin,
foulpapers help length, foulpapers help links, foulpapers help passive, foulpapers help repeated,
foulpapers help decide

