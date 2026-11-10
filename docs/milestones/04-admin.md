# Milestone 4: Admin UI

**Status:** open (sketch, worked out when the milestone starts)

Prerequisite: milestone 3 done. Read `docs/SPEC.md` sections 5 and 9.

## Goal

Maintain questions, groups, sets, and media in the web app, and exchange material (export/import). Server mode only. Move user preferences from browser storage into `settings.yaml` and give them a settings page.

## Scope (sketch)

- Admin section via feature detection (only when a backend is present).
- CRUD for sets, groups, questions with form validation (same validation as on load). Filters by level, type, language, tags. Show missing translations.
- Media upload per question and per group: check format and size server-side, sanitize file names, list **orphaned media**.
- Write YAML files so that hand-maintained structure is preserved where possible (clarify in plan: comments, ordering). Atomic writes (temp file, then rename).
- **Export:** ZIP (YAML plus `media/`), single YAML file without media.
- **Import:** media check, collision prompt on differing content, show all errors (file, line, reason), choice "import valid only" or "abort", matching by ID (preview: new/updated/unchanged). Prevent ZIP slip.
- Display load errors, "Reload" button.
- **Settings API:** `GET` and `PUT /api/settings`, stored in `settings.yaml` in the data directory (SPEC section 5). Validated server-side, unknown keys rejected, atomic writes. A missing file means defaults. A broken file never blocks the app: defaults apply, the problem is shown, the file is not overwritten without asking.
- `RestRepository` reads and writes settings through the API instead of `localStorage`. Existing `localStorage` values are migrated once, so nothing is lost.
- **Settings page:** all user preferences in one place (language, theme, furigana, default sprint question count). Header switches stay. Built so milestone 6 can add the audio limit and mini exam defaults.
- Add base components: form fields, table. Dialog exists since milestone 3.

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
- [ ] Settings survive a browser change: they live in `settings.yaml` and are read back from it (Go tests for API and validation).
- [ ] Settings stored in `localStorage` by milestones 1 to 3 are migrated on first start, then no longer used.
- [ ] A broken `settings.yaml` does not block the app and is reported.
- [ ] Every setting can be changed on the settings page; changes apply at once and survive a reload.

## Assumptions

(To be filled by the agent.)
