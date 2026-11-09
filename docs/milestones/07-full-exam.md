# Milestone 7: Full exam

**Status:** open (sketch, worked out when the milestone starts)

Prerequisite: milestone 6 done. Read `docs/SPEC.md` sections 7, 10, 11.

## Goal

Simulated JLPT exam with hard time limit and evaluation by the sections of the real test.

## Scope (sketch)

- Exam structure per level as **data** (sections, question counts, time limits), not in code. **Research the current N4 structure and scoring before starting and agree on it with the user.** Do not assume it from memory.
- Assemble from groups and single questions to fit the structure. Warn if the material is insufficient.
- **Hard time limit** per section or overall (per structure), visible timer, automatic end on expiry.
- Audio at most 2x per listening piece (exam rule).
- No feedback during the exam. Evaluation by section, optionally with points and pass thresholds if derivable from the researched structure. State that it is a simulation.
- Events with mode "full exam", shown separately in statistics.
- Clarify behavior on interruption (page reload, browser closed) in the plan.

## Out of scope

- Official exam content (supplied by the user as data).

## Acceptance criteria (sketch)

- [ ] Exam structure exists as a file and is hand-editable.
- [ ] Time expiry ends the exam reliably. Answers given so far are scored (tests with simulated time).
- [ ] Result by section. Events carry the correct mode.
- [ ] Playwright test for a complete run.

## Assumptions

(To be filled by the agent.)
