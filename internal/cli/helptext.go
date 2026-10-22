package cli

// HelpText is the primary foulpapers(1) page, shown by `foulpapers -help`
// and `foulpapers help`.
const HelpText = `%{app_name}(1) user manual | version {version} {release_hash}
% R. S. Doiel
% {release_date}

# NAME

{app_name} — a writer's terminal application and editorial assistant

# SYNOPSIS

{app_name} [-h|-help] [-l|-license] [-v|-version]

{app_name} VERB [PARAMETERS...]

{app_name} help [VERB]

# DESCRIPTION

{app_name} indexes a manuscript written in Fountain or Markdown and reports on
its story structure: scenes, story time kept separate from narrative order, and
continuity problems. It annotates; it does not author. The manuscript files are
the source of truth and the knowledge database under the work's directory is a
derived index.

# WORKSPACE AND PROJECTS

A workspace is a directory holding one knowledge database (agents/knowledge.db),
shared by all the writer's projects. A project is a directory beneath the
workspace that holds a foulpapers.yaml; a collection of related pieces is a
project. {app_name} assumes nothing about version control. {app_name} finds the workspace
by walking up from the current directory. It takes the project from where you
are, or from the project name you give.

    ~/Writing/              the workspace
      the-long-fire/        a project: drafts for one work
      salt-road/            another project

Create a workspace with "{app_name} init" in its directory.

# STANDARD OPTIONS

Each is accepted with one or two dashes: -help and --help are the same option.

-h, -help
: display this help page. "{app_name} VERB -help" prints that verb's page

-l, -license
: display the license

-v, -version
: display the program name, version and release hash

# VERBS

init
: make the current directory a workspace

ingest FILE...
: index manuscript files, each into the project it lives in

scenes [PROJECT]
: list a project's scenes in manuscript order

timeline [PROJECT]
: list a project's scenes in story time; scenes whose order is not
  established are marked

check [PROJECT]
: report continuity problems (advisory); exits 1 when there are any

PROJECT is a directory name in the workspace. It may be left out inside a
project.

# EXIT STATUS

0
: success

1
: check found problems

2
: the command line is wrong: unknown verb or option, missing or surplus
  argument, or a name or file that is not in a project

66
: no workspace was found, or a named file is missing

73
: init was run inside an existing workspace

70
: an internal or database error

# SEE ALSO

{app_name} help init, {app_name} help ingest, {app_name} help scenes, {app_name} help timeline,
{app_name} help check

`

// InitHelpText is the foulpapers-init(1) page.
const InitHelpText = `%{app_name}-init(1) user manual | version {version} {release_hash}
% R. S. Doiel
% {release_date}

# NAME

{app_name} init — make the current directory a workspace

# SYNOPSIS

{app_name} init

# DESCRIPTION

Creates the knowledge database (agents/knowledge.db) in the current directory,
making it the workspace for all of the writer's projects. The projects are
directories with a foulpapers.yaml beneath it. Run it once.

A fresh clone of a workspace holds agents/knowledge.jsonl but no database.
Do not run init there. Build the database with "kb import -in
agents/knowledge.jsonl"; until then every verb exits 66 and says so.

# EXIT STATUS

0, 2 and 70 as in {app_name}(1); 73 when the directory is already inside a
workspace.

`

// IngestHelpText is the foulpapers-ingest(1) page.
const IngestHelpText = `%{app_name}-ingest(1) user manual | version {version} {release_hash}
% R. S. Doiel
% {release_date}

# NAME

{app_name} ingest — index manuscript files

# SYNOPSIS

{app_name} ingest FILE...

# DESCRIPTION

Indexes each Fountain or Markdown FILE into the project it lives in: the nearest
directory above it, beneath the workspace, that holds a foulpapers.yaml. A file is stored
under its path relative to the workspace, so the index stays valid when the
workspace sits elsewhere. An unchanged file is skipped but its story events are
still rebuilt. Every file is tried; the first failure decides the exit status.
Warnings about story metadata that was not understood are written to standard
error.

# EXIT STATUS

0, 2, 66 and 70 as in {app_name}(1).

`

// ScenesHelpText is the foulpapers-scenes(1) page.
const ScenesHelpText = `%{app_name}-scenes(1) user manual | version {version} {release_hash}
% R. S. Doiel
% {release_date}

# NAME

{app_name} scenes — list scenes in manuscript order

# SYNOPSIS

{app_name} scenes [PROJECT]

# DESCRIPTION

Lists the project's scenes in the order they appear in the manuscript, one per
line: scene number, event label, story time and file.

PROJECT is a directory name in the workspace. Inside a project it may be left
out.

# EXIT STATUS

0, 2, 66 and 70 as in {app_name}(1).

`

// TimelineHelpText is the foulpapers-timeline(1) page.
const TimelineHelpText = `%{app_name}-timeline(1) user manual | version {version} {release_hash}
% R. S. Doiel
% {release_date}

# NAME

{app_name} timeline — list scenes in story time

# SYNOPSIS

{app_name} timeline [PROJECT]

# DESCRIPTION

Lists the project's scenes in story time. A scene whose order against its
neighbours is not established is marked "(unordered)", never guessed; a scene
with no story time is marked "(undated)".

PROJECT is a directory name in the workspace. Inside a project it may be left
out.

# EXIT STATUS

0, 2, 66 and 70 as in {app_name}(1).

`

// CheckHelpText is the foulpapers-check(1) page.
const CheckHelpText = `%{app_name}-check(1) user manual | version {version} {release_hash}
% R. S. Doiel
% {release_date}

# NAME

{app_name} check — report continuity problems

# SYNOPSIS

{app_name} check [PROJECT]

# DESCRIPTION

Reports problems in the project's story data: unnumbered scenes, contradictory
or unresolvable times, unknown references and similar. The report is advisory and
changes nothing. It prints one finding per line and exits 1 when there is any, 0
when there is none.

PROJECT is a directory name in the workspace. Inside a project it may be left
out.

# EXIT STATUS

0, 1, 2, 66 and 70 as in {app_name}(1).

`
