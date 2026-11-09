# Milestone 6: Mini exam

**Status:** open (sketch, worked out when the milestone starts)

Prerequisite: milestone 3 done, milestone 5 recommended. Read `docs/SPEC.md` sections 10, 11, 13.

## Goal

Daily short exam (about 15 min) with results only at the end. End-to-end tests with Playwright start here.

## Scope (sketch)

- Start: composition by type is adjustable, default from settings. Fixed (configurable) question count, no hard time limit. Groups drawn completely.
- **No** feedback during the exam. Going back and changing answers is allowed.
- **Audio at most 2x per listening piece** (default in settings, changeable), visible counter ("1 play left").
- Abort with confirmation (evaluate or discard). Warning for open questions. `unanswered` on finish.
- Result: first **aggregated by section** (correct / wrong / unknown shown separately), then detail on request with correct answer, explanation, transcript.
- Events with mode "mini exam" go into the log. Statistics keep them separate from sprints.
- Set up Playwright, first end-to-end tests (sprint and mini exam with the sample set, keyboard control).

## Out of scope

- Hard time limit, original JLPT structure and scoring (milestone 7).

## Acceptance criteria (sketch)

- [ ] The exam can be completed entirely by keyboard. No feedback before the end.
- [ ] Audio cannot be played more often than the limit allows.
- [ ] Result view shows section aggregates first, details only on request.
- [ ] Events carry the mode "mini exam".
- [ ] Playwright tests run on Windows and are described in `docs/developers.md`.

## Assumptions

(To be filled by the agent.)
