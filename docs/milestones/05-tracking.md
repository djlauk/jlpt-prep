# Milestone 5: Tracking

**Status:** open (sketch, worked out when the milestone starts)

Prerequisite: milestone 3 done. Read `docs/SPEC.md` sections 11 and 12.

## Goal

Compute and show learning progress from raw events, without letting early failures drag results down permanently.

## Scope (sketch)

- Pure calculation functions (testable, no UI) based on `events.jsonl`. **No** precomputed statistics are stored.
- Main metric per type: sliding window over the last 50 answers (configurable). Overall value only as side info.
- Per-question state (*new*, *shaky*, *solid*) with the SPEC rules (`unknown` sets *new*, `wrong` sets *shaky*, several correct in a row improve it).
- Weekly trend. Rate only from about 10 answers ("not enough data yet").
- Report `correct`/`wrong`/`unknown` separately. Do not count `unanswered`. Modes filterable.
- Handle orphaned events (question no longer exists). Report corrupt lines.
- Display: overview per type, history, weak tags/questions. Own simple SVG/CSS charts without a chart library (confirm in plan).
- Export progress as a file. **Reset** with confirmation and automatic timestamped backup in `backups/`.
- Optional (only after asking): weight question selection by per-question state.

## Out of scope

- Spaced-repetition algorithm (later).
- Multiple profiles.

## Acceptance criteria (sketch)

- [ ] Calculations are tested with Vitest using fixed event sequences (window behavior, state transitions, minimum count, weekly trend).
- [ ] Old failures drop out of the main metric.
- [ ] Reset creates a backup first. Nothing is silently deleted.
- [ ] Export delivers a file matching the content of `events.jsonl`.

## Assumptions

(To be filled by the agent.)
