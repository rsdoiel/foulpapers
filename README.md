# Foul Papers

<img src="images/foulpapers-pheasant.svg" alt="A stylized pheasant whose tail feather is a quill" width="160" align="right">

A terminal application for writing novels, novellas, screenplays, audio
plays, stage scripts and non-fiction, with an editorial assistant that
**annotates; it does not author**.

*Foul papers* is the old theatrical and scholarly term for an author's rough
working manuscript, the messy draft that comes before the *fair copy*. This
tool lives between the two. It marks the margin of your draft, pointing out
a sentence that is hard to follow, a character whose voice has drifted, or a
scene that contradicts an earlier one. You decide what stands.

> **Status:** early design and scaffolding. The command can ingest Fountain and
> Markdown manuscripts, list scenes, the story timeline and continuity findings,
> and review Markdown drafts for filler words, Latin abbreviations, long and complex sentences, passive voice, repeated and doubled words, empty links, and spelling (`foulpapers help`). Nothing else
> works yet.

## What it is for

- A Scrivener-like working surface in the terminal: a binder, a corkboard of
  scene cards, an inspector, and a timeline.
- Story structure as data: scenes, characters, places, themes, and story
  time kept separate from narrative order. Timelines can be fuzzy for
  fiction ("before the war") or approximate to precise for non-fiction
  ("circa 1890", "1969-10-29").
- Editorial review in passes: clarity, voice, structure, continuity. Cheap
  deterministic checks do most of the work. A small local language model
  handles narrow questions one unit at a time.
- Findings, not rewrites. Every finding is a proposal that you accept or
  dismiss. Foul Papers never edits your manuscript files.
- Eventually, compiling a manuscript into a fair copy in Markdown or
  Fountain.

## Principles

- **Files are the source of truth.** Your manuscript is plain text
  (Markdown, Fountain). The database is a derived index and can be rebuilt
  from the files at any time.
- **Human judgment stays human.** The assistant measures, flags and asks.
- **Simple and sustainable.** Go standard library first, a small number of
  dependencies, and a design that anyone can pick up and improve.
- **Small models are enough.** It is meant to run well on local, CPU-only
  models.

## Built on knowledge

Foul Papers builds on [knowledge](https://github.com/rsdoiel/knowledge), the
SQLite-backed knowledge base behind the `kb` command and terminal interface,
and on an embedded editorial agent exposed from Harvey as an importable
module. The design brief (architecture, story model, editorial passes, dialogue
attribution and phasing) is kept in the Laboratory workspace under
`agents/projects/foulpapers/design/`.

## Workspace and projects

Foul Papers works in a *workspace*: a directory holding one knowledge
database that all your projects share. A project is any directory beneath the
workspace that holds a `foulpapers.yaml`, for a novel, or for a collection of
related articles. Projects may sit inside other directories; where one project
holds another, a file belongs to the nearest. Foul Papers assumes nothing about version
control: the workspace can be one git repository, several, or none.

```
~/Writing/              the workspace (foulpapers init)
  the-long-fire/        a project: its drafts
    foulpapers.yaml
  Articles/
    Go/                 a project: one collection of articles
      foulpapers.yaml
```

```shell
cd ~/Writing && foulpapers init
foulpapers new the-long-fire
cd the-long-fire
foulpapers ingest act1.fountain act2.fountain
foulpapers scenes
foulpapers timeline
foulpapers check
foulpapers review                         # list open findings
foulpapers clarity                        # what makes a sentence hard to follow
foulpapers spelling                       # needs hunspell; names go in foulpapers.words
foulpapers voice draft.md                 # how a draft differs from what you have published
foulpapers length                         # only long sentences
foulpapers passive                        # only passive voice
foulpapers complexity                     # only sentences with many clauses
foulpapers filler chapter1.md             # one check, one file
foulpapers decide ID dismissed "my voice"   # or accepted
```

## Building

Requires Go 1.27.5 or later.

```shell
git clone https://github.com/rsdoiel/foulpapers
cd foulpapers
go build -o bin/foulpapers ./cmd/foulpapers
go test ./...
bin/foulpapers -version
```

Or `make`, `make test` and `make install` (needs `cmt`, Pandoc and GNU Make for the
generated files and man pages).

## License

Foul Papers is released under the GNU Affero General Public License v3.0.
See [LICENSE](LICENSE).