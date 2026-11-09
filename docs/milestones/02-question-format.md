# Milestone 2: Question format, validation, loading

**Status:** open (sketch, worked out when the milestone starts)

Prerequisite: milestone 1 done. Read `docs/SPEC.md` sections 6, 7, 8.

## Goal

Load, validate, and provide (read-only) questions and groups from YAML sets. Errors in hand-edited files show in the UI. Valid questions still load.

## Scope (sketch)

- **`docs/question-format.md` as a draft first.** The user approves it before implementation. Normative schema for sets, groups, questions, media, furigana notation. It must work later as a direct instruction for Claude when generating questions (with examples, rules, common mistakes).
- Decide with the user: modeling of **word ordering** (draft: `format: ordering` inside one of the four sections), ID scheme (immutable, proposal: readable prefixed IDs), field names.
- Go: data model, YAML parser with **line numbers** in errors, validator (required fields, exactly one correct option for multiple choice, unique IDs, ISO 639-1 language codes, media references exist, URL detection for `reference`, default `shuffle: false` for listening).
- Loader for `data/sets/*.yaml` with **partial loading** and error list (file, line, reason). Endpoints for reading and reloading.
- Serve media from `media/` (safe against path traversal).
- Frontend: repository methods for sets/questions, load error display in the UI, "Reload" button (on a simple page for now, admin follows in milestone 4).
- Central **furigana parser** (`漢字[かんじ]` to `<ruby>`), Vitest tests including okurigana (`食[た]べる`).
- **Minimal sample set:** 2–3 questions per type, one group (for example a reading text with several questions), one word-ordering question, one listening piece with placeholder audio and transcript, multilingual explanations (`de`, `en`).

## Out of scope

- Sessions, drill, event logging (milestone 3).
- Writing/changing questions, upload, import/export (milestone 4).

## Acceptance criteria (sketch)

- [ ] `docs/question-format.md` approved by the user.
- [ ] Sample set loads without errors. A deliberately broken test set yields correct errors with file, line, reason, and valid questions still load.
- [ ] Errors are visible in the UI.
- [ ] Duplicate IDs, missing media, unknown language codes, and invalid option counts are detected.
- [ ] Furigana parser tested. Path traversal for media tested.

## Assumptions

(To be filled by the agent.)
