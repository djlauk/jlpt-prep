# Milestone 6: Mini exam

**Status:** done

Prerequisite: milestones 3 and 5 done. Read `docs/SPEC.md` sections 10, 11, 13.

## Goal

Daily short exam (about 15 min) with results only at the end. End-to-end tests with Playwright start here.

Branch: `m6-mini-exam`.

## Scope

- **Route** `#/mini-exam` (menu "Mini exam"), a sibling of `#/sprint`. Phases: setup, run, result.
- **Setup:** count per section, section order (up/down buttons), level. Shows what is available per section. "Reset to standard" restores 8/8/1/3 in JLPT order. Start is disabled only when nothing is available.
- **Selection** per section from the least-seen units (as in the sprint). Vocabulary and grammar count questions, reading and listening count units. Groups stay whole. Sections follow the chosen order, shuffled within each section.
- **Run:** no feedback before the end. Going back and changing answers is allowed. Abort with confirmation (evaluate or discard). Warning for open questions; finishing stores them as `unanswered`.
- **Audio limit:** at most `audio_plays` plays (default 2) per audio file, visible counter ("1 play left"). Sprints stay unlimited.
- **Result:** a table by section first (correct, wrong, unknown separately; unanswered as side information). Details on request: answer, correct answer, explanation, transcript.
- **Events:** mode `mini_exam`, feedback `end`. The progress filter (milestone 5) separates modes.
- **Settings** (`settings.yaml`): `mini_exam` (counts and order, last used) and `audio_plays` (1 to 9). Fields and "Reset to standard" on `#/settings`.
- **Playwright** (`web/e2e/`): a sprint and a mini exam done entirely by keyboard, and the audio limit. Runs against a copy of the sample data in a temporary directory. Part of `go tool task check`.

## Decisions (agreed in the plan)

- D1: Counts per section, not shares. Standard 8 vocabulary, 8 grammar, 1 reading, 3 listening. Reading and listening count units (group, or single question with its own material).
- D2: The audio limit counts per audio file: per group, or per single question with its own audio.
- D3: Event mode `mini_exam`.
- D4: Route `#/mini-exam`; the full exam later gets `#/full-exam`. Modes are siblings.
- D5: Section order changeable, standard is JLPT order (vocabulary, grammar, reading, listening).
- D6: One stored value: the last used counts and order. "Reset to standard" on setup and settings page.
- D7: Playwright, latest version, Chromium only, devDependency in `web/package.json`, part of `go tool task check`.

## Out of scope

- Hard time limit, original JLPT structure and scoring (milestone 7).
- Drag and drop for ordering or section order.
- Mixing sections within the exam.

## Acceptance criteria

- [x] The exam can be completed entirely by keyboard. No feedback before the end. Playwright (`a mini exam runs entirely by keyboard…`).
- [x] Audio cannot be played more often than the limit allows. Vitest (`audio plays`, `audio.test.ts`) and Playwright (`audio plays stop at the limit…`).
- [x] Result view shows section aggregates first, details only on request. Playwright; `countsBySection` in Vitest.
- [x] Events carry the mode `mini_exam`. Playwright reads them back from the server; Go validates `mini_exam` with feedback `end`.
- [x] Counts and order of the last start are preset next time; "Reset to standard" restores 8/8/1/3 in JLPT order. Playwright (`the setup remembers…`), Go and Vitest for the settings.
- [x] Playwright tests run on Windows, are part of `go tool task check`, and are described in `docs/developers.md`.

## Assumptions

- A play starts when audio starts from the beginning (first start, `R`, or play after the end). Pause and resume stay within the same play. With no plays left, the player's buttons are disabled.
- The level choice works as in the sprint (one level or all).
- Count limits: vocabulary and grammar 0 to 50, reading and listening 0 to 10, total at least 1.
- After the exam ends, the audio limit no longer applies: the review may replay as often as wanted.
- The run bar names the current section when a session spans more than one section.
- The result table adds a score per section (share correct of counted answers; "don't know" counts as wrong, open questions not at all), like the Progress page.
- The settings page edits the same stored composition; a change is saved once it's valid.
- Shared parts instead of copies: `SessionFlow` (phases and saving), `SessionRun` (run view), `ReviewList` (answers), `loadPool` (sets and events). The sprint behaves as before; its tests are unchanged.
- Setup, run, and result of the mini exam landed in one commit: the page needs all three phases to work.
- Playwright tests use a fixed port (4797) and one worker; the setup reports a busy port clearly.
