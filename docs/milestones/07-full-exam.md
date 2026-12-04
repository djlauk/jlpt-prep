# Milestone 7: Full exam

**Status:** done

Prerequisite: milestone 6 done. Read `docs/SPEC.md` sections 7, 10, 11 and `docs/exam-format.md`.

## Goal

Simulated JLPT exam with hard time limits and evaluation by the sections of the real test.

Branch: `m7-full-exam`.

## Scope

- **Exam files** in `data/exams/` (format: `docs/exam-format.md`). Go parser and validator (`internal/content`, see Assumptions) with line numbers; `GET /api/exams`; "Reload" covers them; load problems shown on Question sets. Ships `data/exams/n4.yaml`.
- **Route** `#/full-exam` (menu "Full exam"). Phases: setup, run (parts with pauses in between), result.
- **Setup:** pick the exam. Shows needed vs. available material per part and section. Too little: a warning, start still possible.
- **Assembly** per part and section from the exam's level, least-seen units first, groups whole.
- **Run:** parts one after another, hard time limit and visible countdown per part, warning at 5 minutes left. Going back within the part; earlier parts closed. Time out: the part ends automatically. Pause screen between parts, without time limit; `Enter` starts the next part. Ending a part early asks first. `Esc`: evaluate or discard. Audio limit from the exam file (default 1).
- **Interruption:** the running exam is saved after every change in browser storage, through the repository layer. On return: continue or evaluate. Time runs against the wall clock; a deadline that passed meanwhile ends that part at its deadline. A reload warning (`beforeunload`) while a part runs.
- **Result:** table by section, estimated points per scoring section with pass marks, estimated pass or fail, labelled as a simulation. Answers on request.
- **Events:** mode `full_exam`, feedback `end`.
- **Playwright:** a complete run by keyboard with simulated time (one part ends by time out), and continuing after a reload.

## Decisions (agreed in the plan)

- D1: Counts per section only (option a), no JLPT question types per question. The file can gain a breakdown by type later.
- D2: Numbers from research: 25/55/35 minutes; 28 vocabulary, 21 grammar, 8 reading, 28 listening. The user checks them later against jlpt.jp; they are data, not code.
- D3: Scoring sections and pass marks from jlpt.jp: 0–120 (vocabulary, grammar, reading; pass 38), 0–60 (listening; pass 19), total pass 90. Points are estimated as share correct × max.
- D4: Unanswered questions count 0 points in the estimate (SPEC §11 exception). Statistics still ignore them.
- D5: Audio limit from the exam file, default 1.
- D6: Pause between parts without time limit.
- D7: Interruption: saved in browser storage, continue or evaluate, wall-clock deadlines.
- D8: Route `#/full-exam`, sibling of `#/sprint` and `#/mini-exam`.

## Out of scope

- JLPT question types per question.
- Editing exam files in the app; importing or exporting them.
- Official exam content (supplied by the user as data).
- History of exam scores on the Progress page.

## Acceptance criteria

- [x] Exam structure exists as a file and is hand-editable. Errors show with file, line, and reason.
- [x] Time expiry ends a part reliably. Answers given so far are scored (tests with simulated time).
- [x] Earlier parts can't be changed; a part can't be entered before its turn.
- [x] A reload or closed browser doesn't lose the exam; time keeps running.
- [x] Result by section and by scoring section, labelled as a simulation. Events carry mode `full_exam`.
- [x] Playwright test for a complete run.

## Assumptions

- The exam ID is the file name, like a set.
- Any error in an exam file skips the whole file.
- Questions come from the exam's level only.
- The exam parser lives in `internal/content` (`exam.go`), not in a separate `internal/exams` package: it reuses the set parser's YAML node helpers and line-numbered problems.
- A part without any available questions blocks the start (its clock would run down on nothing). Parts with too few questions only warn.
- Question numbers in the run count within the current part.
- The draft stores the drawn questions themselves, so an exam can be continued even if the sets changed meanwhile.
- After the last part ends by time while the app is closed, the setup offers only "See the result".
