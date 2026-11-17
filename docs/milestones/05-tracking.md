# Milestone 5: Tracking

**Status:** in review

Prerequisite: milestone 3 done. Read `docs/SPEC.md` sections 11 and 12.

## Goal

Compute and show learning progress from raw events, without letting early failures drag results down permanently.

Branch: `m5-tracking`.

## Scope

- **Calculations** in the frontend (`web/src/lib/stats`), pure functions with Vitest, from `events.jsonl` and the current sets. Nothing is stored. Rules: `docs/developers.md`, "Progress".
  - Section value: share correct of the last `stats_window` counted answers (default 50). All-time value as side information.
  - Per-question state *new*, *shaky*, *solid* (D1).
  - Weekly trend, last 8 weeks.
  - `correct`, `wrong`, `unknown` reported separately; `unanswered` never counts.
  - Mode and feedback filter.
  - Orphaned answers (D4). Corrupt lines: hint linking to Question sets, where they are listed.
- **Progress page** `#/progress` (menu "Progress"):
  - a card per section with value, counts, states, and trend chart;
  - weakest tags and questions to practise;
  - sessions;
  - export and reset.
- **Charts:** own inline SVG, no chart library. Each chart's values are also in a visually hidden table.
- **Export:** `GET /api/progress/export`, the events file byte for byte.
- **Reset:** `POST /api/progress/reset` with confirmation in the UI. The events file is moved to `backups/<UTC time>-events.jsonl`; nothing is deleted.
- **Setting** `stats_window` (10 to 500) on the settings page.

## Decisions (agreed in the plan)

- D1: State from the last counted answers. None or "don't know": new. Wrong: shaky. Correct: solid after 3 in a row, else shaky.
- D2: A rate shows from 10 answers ("not enough data yet"): section value, trend weeks, tags.
- D3: Trend: last 8 calendar weeks (Monday to Sunday, local time) per section, with share correct and answer count.
- D4: Orphaned answers count for their section, not for states, tags, or weak questions. Their number is shown.
- D5:
  - Weak tags: lowest share correct over their last `stats_window` answers, at least 10 answers.
  - Weak questions: shaky or new but answered, latest first, with the last 5 results and the wrong option picked most often.
- D6: Not in this milestone:
  - selection weighted by state (deferred in SPEC §16);
  - importing progress (milestone 8);
  - a level filter (events carry no level);
  - response-time statistics.

## Out of scope

- Spaced-repetition algorithm (later).
- Multiple profiles.

## Acceptance criteria

- [x] Calculations are tested with Vitest using fixed event sequences: window behavior, state transitions, minimum count, weekly trend with week boundaries, mode filter, orphaned answers (`stats.test.ts`).
- [ ] Old failures drop out of the main metric. Vitest (`lets old failures drop out as new answers come in`); to be checked by the user in the browser.
- [x] Reset creates a backup first. Nothing is silently deleted. Go tests (`TestResetMovesFileToBackups`, `TestProgressExportAndReset`) and a run of the real binary.
- [x] Export delivers a file matching the content of `events.jsonl`. Go tests and a run of the real binary (byte-identical).
- [ ] The progress page works fully by keyboard; charts can be read without seeing them (hidden table with the values). To be checked by the user.

## Assumptions

- The filter (mode, feedback) applies to everything on the page, states included. It only shows when the data has more than one mode or feedback mode.
- Tags of a question include its group's tags.
- "Picked instead" counts only choice questions; for ordering questions the wrong orders vary too much.
- A question in a weak-questions list links to its edit page in the admin area.
- Reset moves the file instead of copying it: the backup is the original, and no step can leave both a copy and a half-cleared file. After a reset, all questions count as unseen again, since "seen" comes from the events.
- The export file name uses the local date in the browser and the server's date on the server side; both name the file `jlpt-progress-YYYYMMDD.jsonl`.
- The session list shows the 10 latest sessions, all on request.
