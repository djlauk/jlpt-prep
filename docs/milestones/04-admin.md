# Milestone 4: Admin UI

**Status:** open (sketch, worked out when the milestone starts)

Prerequisite: milestone 2 done (milestone 3 recommended). Read `docs/SPEC.md` section 9.

## Goal

Maintain questions, groups, sets, and media in the web app, and exchange material (export/import). Server mode only.

## Scope (sketch)

- Admin section via feature detection (only when a backend is present).
- CRUD for sets, groups, questions with form validation (same validation as on load). Filters by level, type, language, tags. Show missing translations.
- Media upload per question and per group: check format and size server-side, sanitize file names, list **orphaned media**.
- Write YAML files so that hand-maintained structure is preserved where possible (clarify in plan: comments, ordering). Atomic writes (temp file, then rename).
- **Export:** ZIP (YAML plus `media/`), single YAML file without media.
- **Import:** media check, collision prompt on differing content, show all errors (file, line, reason), choice "import valid only" or "abort", matching by ID (preview: new/updated/unchanged). Prevent ZIP slip.
- Display load errors, "Reload" button.
- Add base components: dialog (with focus trap), form fields, table.

## Out of scope

- Evaluation/statistics, exams.
- Export/import of progress (milestone 5).

## Acceptance criteria (sketch)

- [ ] Creating, changing, and deleting a question (with confirmation), then reloading, shows consistent data.
- [ ] Export followed by import into an empty data directory yields identical questions and media.
- [ ] Import with collisions and with faulty entries behaves as described in the SPEC and never overwrites silently.
- [ ] Malicious file names and ZIP paths (`..`, absolute paths) are rejected (tests).
- [ ] Write endpoints (and `POST /api/reload`) reject cross-site requests from other websites open in the browser. Deferred from milestone 2.
- [ ] Orphaned media are listed correctly.

## Assumptions

(To be filled by the agent.)
