# Milestone 2: Question format, validation, loading

**Status:** in progress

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

- [x] `docs/question-format.md` approved by the user.
- [x] Sample set loads without errors. A deliberately broken test set yields correct errors with file, line, reason, and valid questions still load.
- [ ] Errors are visible in the UI.
- [x] Duplicate IDs, missing media, unknown language codes, and invalid option counts are detected.
- [x] Furigana parser tested. Path traversal for media tested.

## Assumptions

- Word ordering: `format: ordering` inside a section. `tokens` in correct order, `alternatives` as reordered token lists, optional `before`/`after`. (D1)
- IDs: random UUIDv4 in base62, 22 characters. Validator accepts `^[A-Za-z0-9][A-Za-z0-9-]{2,63}$`. Groups and questions share one namespace, unique across all sets. (D2)
- ID generator: `jlpt newid [-n N]` subcommand, because random IDs can't be written by hand. Not in the original scope; added to make D2 usable.
- Set ID is the file name. No `id` field in the set. (D3)
- Correct answer: `answer`, 1-based index into `options`. (D4)
- 3 or 4 options. (D5)
- `level` and `section` defaults on the set; groups and single questions may override. Questions inside a group inherit and may not override. (D6)
- Duplicate IDs: files load in name order, first occurrence wins, later ones are errors naming the first location. (D7)
- Partial loading: YAML syntax error or broken set field skips the file; broken group field skips the group; broken question skips the question. Unknown fields are errors. (D8)
- Go validator checks furigana well-formedness for line-numbered errors. Rendering uses the central TypeScript parser. (D9)
- SPEC sections 6 and 7 updated: draft markers removed, decisions recorded. (D10)
- Both `.yaml` and `.yml` files are loaded. The set ID is the full file name including extension, so `a.yaml` and `a.yml` stay distinct.
- `reference` is a plain string, not a language map.
- Validator messages are English (they quote YAML field names). The UI marks them `lang="en"`.
- The load-error page is `#/library` ("Question sets"), reached via a minimal hash router. The start page shows a hint linking there when problems exist.
- A group dropped as a duplicate takes its questions with it; their IDs still count as "first seen".
- Problems not tied to a file use `sets/` or `media/` as file name (folder unreadable).
- Set files over 10 MB are skipped with an error.
- Placeholder audio is a silent 2-second MP3, written byte by byte (no audio tools available). The listening map is an SVG.
