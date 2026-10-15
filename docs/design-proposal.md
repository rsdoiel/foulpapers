---
title: "Foul Papers: a writer's TUI and editorial assistant built on knowledge"
status: draft
date: 2026-10-14
license: AGPL-3.0
---

# Foul Papers: a writer's TUI and editorial assistant built on knowledge

## Summary

Foul Papers is a terminal application for writing novels, novellas, screenplays,
audio plays, stage scripts and non-fiction. It is built on the `knowledge`
module (SQLite index, documents, concepts, review gates) and offers a
Scrivener-like working surface: a binder, a corkboard, an inspector, a
timeline, and an editorial assistant. The assistant **annotates; it does not
author**. It measures, flags and asks questions, and the writer decides.

Files remain the source of truth. The database is a derived index and can be
rebuilt from the files at any time.

## Name

*Foul papers* is the old theatrical and scholarly term for an author's rough
working manuscript, the messy draft that comes before the *fair copy*, the
clean version. The tool lives between the two: it marks what needs attention
while the author stays the author. The pairing also suggests a later
command, compiling a manuscript into a fair copy.

The name suits the theatre and manuscript-studies side of the work and the
libraries and archives setting it comes from.

Collision check (2026-10-14; weak, since the searches returned only page
titles and registries were not queried directly):

- No project named Foul Papers turned up in searches of GitHub and the
  common package registries. Adjacent drafting tools exist under other
  names.
- Names considered and rejected: Scholium (used by several GitHub projects,
  including a Zotero plugin with a `scholium` command), Emend (a PyPI
  `emend` CLI and other projects), Quire (Getty's scholarly publishing tool
  and a Mac writing app), Stet (an AI copy-editing editor and several `stet`
  binaries), Fabula (a temporal-graph narrative library and a `fabula`
  arc-analysis CLI).

Decisions and open items:

- The command is `foulpapers` for now. A short alias comes later; `fp` is
  taken by Free Pascal and should be avoided.
- Module path: `github.com/rsdoiel/foulpapers`.
- Still to check directly: GitHub, pkg.go.dev, PyPI, npm and crates.io for
  both `foulpapers` and `foul-papers`, `which foulpapers`, and a domain.

## Goals

- Support one writing project per work, with structure and timeline queries.
- Help with editorial review: clarity, voice consistency, structure,
  continuity.
- Keep every judgment human: findings are proposals, accepted or dismissed
  by the writer.
- Run well on small, local, CPU-only models, with the deterministic checks
  doing most of the work.
- Stay simple and sustainable: plain files, standard library first, few
  dependencies, readable by anyone who picks the project up.

## Non-goals

- Generating prose. Rewrite suggestions, if ever added, are opt-in and off by
  default.
- Replacing the writer's own editor. Text is edited in `$VISUAL`/`$EDITOR`.
- Real-time collaboration or a cloud service.

## Architecture

Three pieces, separate repositories, one direction of dependency:

1. `knowledge` (existing): storage, ingest, documents, concepts, review.
2. `harvey` (existing agent) exposing an importable module: a narrow agent
   harness (model client, tool registry, constrained-output helpers, tool
   call loop). Exporting this lets Foul Papers embed an editorial agent without
   shelling out.
3. `foulpapers` (new, AGPL-3.0): the TUI, story model extensions, editorial
   passes, templates. Depends on 1 and 2.

Open question: whether the story model (below) lives in `knowledge` as a
generally useful extension, or in Foul Papers. Preference: schema and ingest in
`knowledge` (so `kb` can query it), UI and editorial logic in Foul Papers.

## Story model

Specified in detail in the separate decision record. In short:

- One kb project per work; a `form` field (`novel`, `novella`, `screenplay`,
  `audio-play`, `stage`, `nonfiction`) selects default fields and templates.
- A scene is a document section (Fountain scene headings, Markdown headings).
- Concepts gain a kind: `character`, `place`, `theme`, `other`.
- Story front matter: `story_time`, `place`, `pov`, `status`, `characters`,
  `foreshadows`, `pays_off`, `precedes`.
- `story_events` table: interval (`start`, `end`), `precision`
  (`day|month|year|circa|ordinal`), optional anchor plus offset. Story time is
  kept separate from narrative order (position in the document).
- Comparing events yields before, after or unordered. Unordered is reported,
  never guessed. Ordinal-only mode covers invented calendars and pre-year-1
  dates.

## Editorial assistant

### Two layers

**Deterministic checks (standard library, run on every ingest)**

- Sentence length and clause count; readability scores.
- Passive voice, adverb and filler-word heuristics; repeated words and
  phrases nearby.
- Dialogue-to-narration ratio; scene length; POV shifts.

**Small-model checks (narrow, one unit at a time, constrained JSON output)**

- Voice drift for a character's line, only for statistical outliers.
- Unclear referents; ambiguous attribution.
- A one-line explanation of why a flagged sentence is hard to follow.
- Per-scene "what changes here?" summaries, promoted through the existing
  human review step before they are trusted.

### Passes

A human editor works in passes, so the assistant does too:

`pass clarity | voice | structure | continuity SCENE`

Each pass produces findings for one concern only, so the queue stays
manageable. Passes are verbs in the `kb verbs` style, so menus, help and
completions are generated from one table.

### Annotations

Findings are data: `section_id`, span, `kind`, `severity`, message, `source`
(rule or model), `status` (open, accepted, dismissed).

- Accepting or dismissing is a human decision and must survive a database
  rebuild, so decisions are stored in a **sidecar file** next to the
  document, not only in SQLite.
- Findings are anchored by sentence hash plus surrounding context so they
  survive edits.
- Dismissals double as an evaluation set: which checks and prompts are noise.

### Agent toolset

Narrow by design. Read scene, read voice profile, read concept notes
(embedder-free concept recall), write annotation. No write access to
manuscript files.

## Dialogue attribution (prose)

Convention: quoted speech with an attribution phrase before or after
(`She said, "Get the boat ready now!"`). Parsing, in order of reliability:

1. Find quoted spans per paragraph; handle straight and curly quotes and a
   quote left open across paragraphs. Markdown quote blocks are a separate
   kind (letters, epigraphs).
2. Find a tag in the same sentence: subject next to a speech verb, or an
   action beat adjacent to the quote. No fixed verb list.
3. Resolve the subject against character concepts: names and aliases are
   strong; pronouns resolve to the most recent matching character, helped by
   a `pronouns` field; descriptors ("the old man") via aliases.
4. Untagged runs: infer by alternation from the last attributed line.

Each line is stored with `speaker`, `method` (`name|pronoun|alternation|
unknown`) and a confidence. Voice profiles use only high-confidence lines.
For `unknown` lines a small model may choose among the scene's candidate
characters or answer `unknown`; remaining uncertainty goes to the findings
queue and the writer's answer is stored as an override in the sidecar.

Fountain screenplays have explicit character cues and serve as ground truth.

Known limits: single-quote dialogue (make quote style a project setting),
free indirect speech and unquoted thought (out of scope for v1).

### Voice profiles

Per character, from high-confidence dialogue: sentence length, contraction
rate, question/statement mix, characteristic vocabulary and idioms. Plain
statistics find outliers; the model comments only on those.

### Tag-related style checks

Adverbs on tags, ornate tag verbs, tag variety per character, long
unattributed runs, characters with no dialogue for long stretches.

## TUI

Binder, card view and inspector, with `$EDITOR` for the writing itself:

```
┌ Foul Papers — The Long Fire · novel ───────────────────────┐
│ Binder           │ 03-the-fire              │ Inspector    │
│ ▾ Act 1          │ synopsis, status, POV    │ place: …     │
│   01 Arrival     │ 3 findings · 1 note      │ chars: …     │
│ > 03 The fire ●3 │                          │ beats: …     │
├──────────────────┴──────────────────────────┴──────────────┤
│ e edit  f findings  p pass  c corkboard  t timeline  q back│
└────────────────────────────────────────────────────────────┘
```

Views: binder (directory tree, numeric prefixes give order, reordering is a
rename), corkboard (scene cards with synopsis, status, place), timeline
(story time or narrative order), beats (template overlay showing unfilled
beats), findings queue (accept, dismiss, open in `$EDITOR`), compile.

Interaction follows `kb`: keys listed on every screen, `q` goes back, `Esc`
cancels only something in progress, `Ctrl-C` quits, writes show what will
change and ask for confirmation, and each screen shows the equivalent
command line.

## Templates

Plain files users can edit or add:

- Beat templates: three-act, Save the Cat, Hero's Journey, Freytag, five-act,
  kishōtenketsu, stage-play acts. Named beats with target proportions.
- Compile templates (`text/template`): Markdown, Fountain, others.

## Licensing and dependencies

- Foul Papers is AGPL-3.0, compatible with `knowledge` (AGPL-3.0).
- UI: the Charm modules (Bubble Tea, Bubbles, Lip Gloss). A TUI of this size
  is impractical on the standard library alone. Keep them behind a thin
  `ui` package so views and logic are testable without a terminal, and the
  dependency stays contained.
- Everything else: standard library, `gopkg.in/yaml.v3`, and the existing
  `fountain` parser.
- Open question: reuse any terminal code from `kb`'s interface, and whether
  to converge the two on one UI approach.

## Phasing

1. **Story foundation** (in `knowledge`): concept kinds, story front matter,
   `story_events`, `kb story timeline` and `check`.
2. **Deterministic editor**: clarity checks, annotations plus sidecar,
   findings queue in the TUI.
3. **Dialogue**: attribution parser, labeled test corpus, voice profiles,
   voice pass.
4. **Embedded agent**: export the harvey module; small-model passes for
   structure and continuity; review-gated summaries.
5. **Compile and templates**: beats, compile to Fountain and Markdown.

## Testing and evaluation

- Hand-labeled dialogue in `testdata/` (line, speaker); report attribution
  accuracy per method and tune against real prose.
- Golden-file tests for each deterministic check.
- Track accept/dismiss rates per check and prompt; retire noisy checks.
- Model passes tested with recorded outputs so tests run without a model.

## Open questions

- Where the story schema lives (`knowledge` versus Foul Papers).
- Concept kind as a column or a front matter convention.
- Whether `check` is ever a gate (non-zero exit) or always advisory.
- Series and shared worlds: workspace-tier concepts linked from each project.
- Which small models to support first and how the harness selects them.
- Sidecar file name and format, and how it behaves under git merges.