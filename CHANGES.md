# Changes

## v0.0.1 — 2026-12-23

First release. Pre-release.

### Added

- **The workspace model.** A workspace is a directory holding one knowledge database (`agents/knowledge.db`) shared by
  all projects. A project is any directory beneath it holding a `foulpapers.yaml`. Version control is not assumed.
- **`foulpapers init`, `new`, `ingest`, `scenes`, `timeline` and `check`**, over `knowledge` v0.0.34. `check` reports
  continuity problems, and lists decisions that no finding takes any more.
- **`foulpapers review [PATH]`** lists the open findings of the editorial checks on Markdown drafts: filler words,
  Latin abbreviations, sentences over 35 words, sentences with three or more joining words, passive voice, words
  repeated or written twice, links with no target, and spelling.
- **One verb for each check:** `complexity`, `doubled`, `filler`, `latin`, `length`, `links`, `passive`, `repeated`
  and `spelling`. **`clarity`** lists `complexity`, `doubled`, `latin`, `length`, `passive` and `repeated` together.
- **`foulpapers decide`** records your decision about a finding in a `.fp` file beside its manuscript.
- **Spelling** uses `hunspell`, which is optional. A project can list its own words in `foulpapers.words`.
- **`foulpapers voice FILE`** sets a file's measures beside the usual range of the project's published pieces.
- `version`, `license` and `help` verbs and the matching options; Markdown help pages for the program and each verb, listed by `help index`.
