# Milestone 3: Drill/sprint with event logging

**Status:** open (sketch, worked out when the milestone starts)

Prerequisite: milestone 2 done. Read `docs/SPEC.md` sections 8, 10, 11, 12, 13.

## Goal

Targeted practice by question type in short sprints (about 5 min) with full keyboard control. Every answer is logged as a raw event, even though evaluation arrives only in milestone 5.

## Scope (sketch)

- Sprint start: choose type (and level), question count (default from settings), **flag: feedback immediate or at end**.
- Question selection: random. Repeats only after all matching questions have been seen ("seen" comes from `events.jsonl`). Groups always drawn completely.
- Question display: multiple choice with shuffled order (`shuffle`), separate "I don't know" button (never part of the options), word ordering by tap/keyboard with undo.
- Audio player with unlimited playback in drill, transcript viewable after answering.
- Global furigana toggle (persisted), explanation display (language per SPEC rule), reference (link or text).
- Go back and change answers. Abort with confirmation (evaluate/discard). Warning for open questions. `unanswered` on finish.
- Result view at the end: correct / wrong / unknown shown separately.
- **Event logging:** append-only `progress/events.jsonl` with schema version, robust writing, skip and report corrupt lines when reading. Event fields per SPEC section 12 (finalize in the plan and document in `docs/developers.md`).
- **Keyboard bindings** per SPEC section 13. Shortcuts visible, active only when no input has focus, ARIA roles, visible focus.

## Out of scope

- Statistics views, per-question state, trends (milestone 5).
- Mini exam with results at the end and audio limit (milestone 6).
- Editing questions (milestone 4).

## Acceptance criteria (sketch)

- [ ] A sprint with the sample set can be played entirely by keyboard.
- [ ] Selection algorithm tested (groups complete, no repeats before a full round, empty pool handled).
- [ ] Every answered question produces exactly one event with the correct result (`correct`, `wrong`, `unknown`, `unanswered`).
- [ ] Abort behavior and open-question warning as in the SPEC.
- [ ] A corrupt JSONL line blocks nothing and is reported.
- [ ] Listening options are not shuffled by default.
- [ ] Sample media play and display correctly in the browser: `sample-listening-01.mp3` (silent placeholder) and `sample-map.svg`. Carried over from milestone 2, which had no question display.

## Assumptions

(To be filled by the agent.)
