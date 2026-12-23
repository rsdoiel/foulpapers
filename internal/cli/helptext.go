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

{app_name} help [TOPIC]

{app_name} version

{app_name} license

# DESCRIPTION

{app_name} is an editorial assistant for a writer. It reviews Markdown drafts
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
project. {app_name} assumes nothing about version control. {app_name} finds the workspace
by walking up from the current directory. It takes the project from where you
are, or from the project name you give.

    ~/Writing/              the workspace
      the-long-fire/        a project: drafts for one work
      salt-road/            another project

Create a workspace with "{app_name} init" in its directory, and a project with
"{app_name} new".

# STANDARD OPTIONS

Each is accepted with one or two dashes: -help and --help are the same option.

-h, -help
: display this help page. "{app_name} VERB -help" prints that verb's page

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

{app_name} help index, {app_name} help init, {app_name} help new, {app_name} help ingest, {app_name} help scenes, {app_name} help timeline,
{app_name} help check, {app_name} help review, {app_name} help clarity, {app_name} help spelling, {app_name} help voice, {app_name} help complexity, {app_name} help doubled, {app_name} help filler, {app_name} help latin,
{app_name} help length, {app_name} help links, {app_name} help passive, {app_name} help repeated,
{app_name} help decide

`

// IndexHelpText is the foulpapers-index(1) page, the list of help topics.
const IndexHelpText = `%{app_name}-index(1) user manual | version {version} {release_hash}
% R. S. Doiel
% {release_date}

# NAME

{app_name} index — list the help topics

# SYNOPSIS

{app_name} help TOPIC

# TOPICS

index
: this list

init
: making a directory a workspace

new
: making a directory a project

ingest
: indexing manuscript files

scenes
: a project's scenes in manuscript order

timeline
: a project's scenes in story time

check
: continuity problems and unmatched decisions

review
: the open findings of the editorial checks

clarity
: what makes a sentence hard to follow

spelling
: the words hunspell does not know

voice
: a file set beside your published writing

complexity
: sentences with many joined clauses

doubled
: words written twice in a row

filler
: filler words

latin
: Latin abbreviations

length
: long sentences

links
: links with no target

passive
: passive voice

repeated
: words used over and over in a sentence

decide
: recording your decision about a finding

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

// NewHelpText is the foulpapers-new(1) page.
const NewHelpText = `%{app_name}-new(1) user manual | version {version} {release_hash}
% R. S. Doiel
% {release_date}

# NAME

{app_name} new — make a directory a project

# SYNOPSIS

{app_name} new [DIR]

# DESCRIPTION

Writes a foulpapers.yaml in DIR, which makes it a project. DIR is the current
directory when left out, and is created when it does not exist. It must lie
beneath the workspace, which is found from the current directory. A project may
sit inside another; a file belongs to the nearest one. An existing
foulpapers.yaml is never overwritten.

# EXIT STATUS

0, 66 and 70 as in {app_name}(1); 2 when DIR is the workspace itself or lies
outside it; 73 when DIR is already a project or is a file.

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
still rebuilt. Every file is tried; the first failure, in command line order, decides the exit status, and the
number of files that failed is reported.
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

{app_name} check — report continuity problems and unmatched decisions

# SYNOPSIS

{app_name} check [PROJECT]

# DESCRIPTION

Reports problems in the project's story data: unnumbered scenes, contradictory
or unresolvable times, unknown references and similar. The report is advisory and
changes nothing. It prints one finding per line and exits 1 when there is any, 0
when there is none.

It also lists each orphan-decision: one recorded by "{app_name} decide" that no
finding takes any more, because the sentence was deleted or rewritten, the fix
was made, or the manuscript is gone. The line names the sidecar, the decision,
its check, ID, date and note. Orphans do not change the exit status, and the
decisions stay in their .fp files.

PROJECT is a directory name in the workspace. Inside a project it may be left
out.

# EXIT STATUS

0, 1, 2, 66 and 70 as in {app_name}(1).

`

// ReviewHelpText is the foulpapers-review(1) page.
const ReviewHelpText = `%{app_name}-review(1) user manual | version {version} {release_hash}
% R. S. Doiel
% {release_date}

# NAME

{app_name} review — list open findings

# SYNOPSIS

{app_name} review [PATH]

# DESCRIPTION

Runs the editorial checks on the project's Markdown manuscripts and lists each
open finding: its id, file and line, check, and message, then the sentence on an
indented line of its own. {app_name} annotates and never rewrites.

The checks so far:

doubled
: a word written twice in a row, as "the the", also across a line wrap

filler
: very, really, just, actually, quite and basically

latin
: e.g., i.e., etc., cf. and viz., each to be cut or moved to a note

complexity
: a sentence with three or more joining words, as "if", "which" and "but"

links
: a link or picture with no target, as "[Free Pascal]()"

length
: a sentence of more than 35 words, not counting inline code

passive
: a form of "be" followed by a past participle, as in "was written"

spelling
: a word hunspell does not know; see {app_name} help spelling

repeated
: a word of four letters or more used three or more times in one sentence;
  common words such as "that" and "with" do not count

A manuscript is reviewed when its status is draft, revising, unpublished or
final. A status key in the front matter wins; otherwise draft: true is draft, a
pubDate or datePublished is published, other front matter is unpublished, and a
file with none is not reviewed. Fountain files are not checked yet. The number
of files left out is reported on standard error.

A dismissed finding is not listed. An accepted one is listed, marked
[accepted], until the text changes. A dismissed sentence that has since been
edited is listed again, marked [drifted].

PATH is a project, or a directory or file in one, as seen from the current
directory. Without it the whole of the project you are in is reviewed.

To work through one kind of finding at a time use {app_name} filler,
complexity, doubled, latin, length, links, passive or repeated, or
{app_name} clarity for all of those but filler and links.

# EXIT STATUS

0 when nothing is open, 1 when something is, 2, 66 and 70 as in {app_name}(1);
65 when a sidecar cannot be read.

`

// ClarityHelpText is the foulpapers-clarity(1) page.
const ClarityHelpText = `%{app_name}-clarity(1) user manual | version {version} {release_hash}
% R. S. Doiel
% {release_date}

# NAME

{app_name} clarity — list what makes a sentence hard to follow

# SYNOPSIS

{app_name} clarity [PATH]

# DESCRIPTION

Lists the open findings of the checks on whether a reader can follow a
sentence: complexity, doubled, latin, length, passive and repeated. filler is not
one of them.

PATH, the manuscripts read, the output, decisions and exit status are as for
{app_name} review.

# SEE ALSO

{app_name} help complexity, {app_name} help doubled, {app_name} help latin,
{app_name} help length, {app_name} help passive,
{app_name} help repeated, {app_name} help review

`

// SpellingHelpText is the foulpapers-spelling(1) page.
const SpellingHelpText = `%{app_name}-spelling(1) user manual | version {version} {release_hash}
% R. S. Doiel
% {release_date}

# NAME

{app_name} spelling — list misspelled words

# SYNOPSIS

{app_name} spelling [PATH]

# DESCRIPTION

Asks hunspell about the words of the prose and lists each one it does not know,
once for each sentence that holds it. hunspell uses your own dictionary
settings and personal word list. The project may also keep a word list,
foulpapers.words in its directory, one word to a line; lines starting with #
are ignored. Put names and terms there. Words are matched as written, capitals
included.

Code, front matter, link targets and URLs are not checked, nor is anything that
reads as a path, a file name, an identifier or an address. Headings and table
rows are not checked yet.

hunspell is optional. Without it {app_name} review says once that spelling was
not checked and runs the other checks, and {app_name} spelling exits 66.

PATH, the manuscripts read, the output, decisions and exit status are otherwise
as for {app_name} review.

# SEE ALSO

{app_name} help review, {app_name} help decide, hunspell(1)

`

// VoiceHelpText is the foulpapers-voice(1) page.
const VoiceHelpText = `%{app_name}-voice(1) user manual | version {version} {release_hash}
% R. S. Doiel
% {release_date}

# NAME

{app_name} voice — compare a file with your published writing

# SYNOPSIS

{app_name} voice FILE

# DESCRIPTION

Measures the prose of a Markdown file and sets each figure beside its usual
range: the 5th to 95th percentile of the other published pieces in the same
project. A figure outside the range is marked below or above. About one piece
in ten falls outside any one range by chance, so a mark is a thing to look at,
not a fault.

The measures are sentence length, sentences over 35 words, word length, commas,
contractions, questions, the pronouns I, we and you, filler words, words ending
in -ly, and parentheses.

A piece is published when its front matter says so, by status, pubDate or
datePublished. It counts when it has 300 words or more, and 10 such pieces are
needed for a range; with fewer the file's figures are shown alone.

This is a report. It raises no findings, so there is nothing to decide.

# EXIT STATUS

0 when the report is made, whatever it shows; 2, 66 and 70 as in {app_name}(1),
2 also for a file that is not Markdown.

`

// checkHelpText builds the page of the verb that lists one check's findings.
func checkHelpText(check, summary, flags string) string {
	return `%{app_name}-` + check + `(1) user manual | version {version} {release_hash}
% R. S. Doiel
% {release_date}

# NAME

{app_name} ` + check + ` — list ` + summary + `

# SYNOPSIS

{app_name} ` + check + ` [PATH]

# DESCRIPTION

Flags ` + flags + `.

Lists the open findings of this check alone. PATH, the manuscripts read, the
output, decisions and exit status are as for {app_name} review.

# SEE ALSO

{app_name} help review, {app_name} help decide

`
}

// DecideHelpText is the foulpapers-decide(1) page.
const DecideHelpText = `%{app_name}-decide(1) user manual | version {version} {release_hash}
% R. S. Doiel
% {release_date}

# NAME

{app_name} decide — record a decision about a finding

# SYNOPSIS

{app_name} decide ID accepted|dismissed [NOTE...]

# DESCRIPTION

Records a decision about a finding of the project you are in, with ID as
"{app_name} review" lists it. accepted means you agree and will fix it: the
finding stays open until the text changes. dismissed closes it.

An identical sentence in two manuscripts, with the same neighbours, has the
same ID in both. The decision is then recorded for each, and each file written
is named.

The decision is appended to NAME.fp beside the manuscript; commit it with the
manuscript. The first one in a project also adds "*.fp merge=union" to the
project's .gitattributes, so two machines' decisions merge without conflict.

# EXIT STATUS

0, 2, 66 and 70 as in {app_name}(1); 1 for an unknown ID; 65 when a sidecar
cannot be read.

`
