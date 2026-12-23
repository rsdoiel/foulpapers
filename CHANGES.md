# Changes

## Unreleased

### Added

- **`foulpapers new [DIR]`** creates a project by writing its `foulpapers.yaml`.
- **`foulpapers review` and `decide`**: list the open findings of the editorial checks on Markdown drafts, and record
  your decision about one in a `.fp` sidecar.
- **Checks**: filler words, Latin abbreviations, sentences over 35 words and a word used three times in one sentence.
- **`filler`, `latin`, `length` and `repeated`** list the findings of one check. They and `review` take an optional
  `PATH`: a project, or a directory or file in one.
- **`foulpapers clarity [PATH]`** lists the `latin`, `length` and `repeated` findings together.
- **`foulpapers spelling [PATH]`** lists the words `hunspell` does not know. `review` includes it. A project can list
  its own words in `foulpapers.words`. `hunspell` is optional.
- **`foulpapers voice FILE`** sets a file's measures beside the usual range of the project's published pieces.

- **`foulpapers complexity [PATH]`** lists sentences with three or more joining words. `review` and `clarity`
  include it.
- **`foulpapers doubled [PATH]`** lists words written twice in a row, such as "the the". `review` and `clarity`
  include it.
- **`foulpapers links [PATH]`** lists links and pictures with no target, such as `[Free Pascal]()`. `review`
  includes it.

- `check` lists decisions that no finding takes any more.

### Fixed

- A sentence may now start with a name such as "macOS" or "iPhone".
- `decide` records its decision for every manuscript that raises the finding, not only the first.
- `passive` no longer flags "it's raised questions", where `'s` means "has".
- A fenced code block no longer ends at an indented mark, or at one with text after it, so code is not checked as
  prose and the prose after the block is not skipped.

## v0.0.1 — 2026-10-20

First working command. Pre-release.

### Added

- **The workspace model.** A workspace is a directory holding one knowledge database (`agents/knowledge.db`) shared by
  all projects. Each project is a git repository directly beneath it, never nested. Documents are stored under their
  path relative to the workspace root, so the index survives the workspace moving.
- **`foulpapers init`, `ingest`, `scenes`, `timeline` and `check`**, over `knowledge` v0.0.26. No verb takes options;
  the workspace and project come from the current directory or a `PROJECT` argument. `check` exits 1 when it has
  findings.
- `-h/-help/--help`, `-l/-license/--license` and `-v/-version/--version`; Markdown help pages in the man-page structure
  for the program and each verb.
