# Milestone 3: Drill/sprint with event logging

**Status:** done

Prerequisite: milestone 2 done. Read `docs/SPEC.md` sections 8, 10, 11, 12, 13.

## Goal

Targeted practice by question type in short sprints (about 5 min) with full keyboard control. Every answer is logged as a raw event, even though evaluation arrives only in milestone 5.

## Scope

- Sprint start (`#/sprint`): choose section and level, question count (default from settings), **flag: feedback immediate or at end**. Pool: all loaded sets. Empty pool: message, start disabled.
- Question selection: random. Repeats only after all matching questions have been seen ("seen" comes from `events.jsonl`). Groups always drawn completely.
- Question display: multiple choice with shuffled order (`shuffle`), separate "I don't know" button (never part of the options), word ordering by tap/keyboard with undo.
- Audio player with unlimited playback in drill, transcript viewable after answering.
- Global furigana toggle (persisted), explanation display (language per SPEC rule), reference (link or text).
- Go back and change answers. Abort with confirmation (evaluate/discard). Warning for open questions. `unanswered` on finish.
- Result view at the end: correct / wrong / unknown shown separately.
- **Event logging:** append-only `progress/events.jsonl` with schema version, robust writing, skip and report corrupt lines when reading. Schema in `docs/developers.md`.
- **Keyboard bindings** per SPEC section 13. Shortcuts visible, active only when no input has focus, ARIA roles, visible focus.

## Out of scope

- Statistics views, per-question state, trends (milestone 5).
- Mini exam with results at the end and audio limit (milestone 6).
- Editing questions (milestone 4).
- Settings API and `settings.yaml` (settings stay in `localStorage`).

## Acceptance criteria

- [x] A sprint with the sample set can be played entirely by keyboard. Checked by the user in the browser.
- [x] Selection algorithm tested (groups complete, no repeats before a full round, empty pool handled).
- [x] Every answered question produces exactly one event with the correct result (`correct`, `wrong`, `unknown`, `unanswered`).
- [x] Abort behavior and open-question warning as in the SPEC.
- [x] A corrupt JSONL line blocks nothing and is reported.
- [x] Listening options are not shuffled by default.
- [x] Sample media play and display correctly in the browser (checked by the user): `sample-listening-01.mp3` (silent placeholder) and `sample-map.svg`. Carried over from milestone 2, which had no question display.

## Assumptions

Agreed in the plan:

- Selection runs in the frontend (TypeScript, Vitest), so static mode needs no second implementation. SPEC section 14 updated. (D1)
- Settings stay in `localStorage`; new fields `furigana` and `sprintCount`. (D2)
- Events are written in one batch at session end. Discard writes nothing. A browser crash mid-sprint loses that sprint. (D3)
- `unanswered` does not count as seen. (D4)
- Event fields: `v`, `ts`, `session`, `mode`, `feedback`, `question`, `group`, `set`, `section`, `format`, `result`, `ms`, `chosen`, `order`. `chosen` and `order` are 1-based indices into the original `options`/`tokens`. (D5)
- Selection: a unit is a group or a single question. Its seen count is the minimum over its questions of non-`unanswered` events. Units are drawn at random from the lowest seen count upward until the question count is reached; groups may exceed it.
- Immediate feedback: `Enter` confirms and locks the answer; going back shows it read-only. Feedback at end: answers stay changeable until finish.
- Ordering tokens: keys `1` to `8`, `Backspace` undo. Arrows stay previous/next. Tokens are never shuffled into a correct order when avoidable.
- Audio: `Space` play/pause, `R` from start.
- Abort "evaluate" logs answered questions plus `unanswered` for the rest.
- Corrupt event lines are reported on the `#/library` page until the admin area exists (milestone 4).
- `POST /api/events` requires `Content-Type: application/json`, which blocks simple cross-site form posts. Full cross-site protection stays in milestone 4.

Found during the work:

- The setup page saves the last used question count as the new default (`sprintCount`); there is no settings page yet.
- Level choice: "All levels" plus the levels present in the chosen section.
- `ms` counts time on screen until the last answer change (reading the feedback afterwards does not count). Unanswered: total time on screen.
- `ts` is the time of the last answer change; unanswered questions get the session end.
- The running sprint lives at module level: leaving `#/sprint` (for example via the menu) keeps it, and the clock pauses. A page reload still loses it (events are written at the end, D3).
- Answer buttons keep native `Space`; `Enter` always confirms. Focus moves to the question on every change.
- Retrying a failed save writes the same answers again; only `ts` of unanswered items changes.
- Blank lines in `events.jsonl` are skipped without a report. UTF-8 BOM and CRLF are tolerated.
- "I don't know" with immediate feedback locks at once (no separate confirm).
- Corrupt event lines show on `#/library`, and the sprint setup page shows a hint linking there.
- Images get a white backdrop (`--color-media-bg`) so transparent drawings stay readable in dark mode.
- Keyboard table in SPEC section 13 finalized: `Space` play/pause, `R` from start; ordering tokens by number keys only.
