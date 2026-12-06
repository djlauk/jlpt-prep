# Milestone 8: Verb conjugation drill

**Status:** done (2026-12-06)

Prerequisite: milestones 1–7 done. Read `docs/SPEC.md` sections 6, 10, 12, 13.

## Goal

A short drill: the app shows a verb and a form, you type the conjugated form. Rules are code, verbs are data. Verbs only; adjectives follow in milestone 9.

Branch: `m8-verb-conjugation`.

## Scope

- **Verb lists** in `data/verbs/`, one YAML file per list (format: new `docs/verb-format.md`). Go parser and validator with line numbers, `GET /api/verbs`, covered by **Reload**, load problems shown on **Question sets**. Ships a small sample list (`data/verbs/sample-verbs.yaml`, 22 verbs covering every class and exception).
- **Conjugation rules** in TypeScript (`web/src/lib/conjugation/`), so static mode needs no server. One function: verb plus form gives all accepted answers, in kanji and in kana.
- **Forms** (decision D3), each tagged with its level.
- **Answer check:** normalize (trim, NFKC, katakana to hiragana), then compare with the accepted answers.
- **Romaji input:** ASCII letters turn into hiragana while typing (own table, no library). IME input passes through unchanged.
- **Route** `#/conjugation` (menu "Conjugation"). Setup: verb levels (any of N5–N1), forms (checkboxes, grouped by level), count, feedback immediate or at end (like the sprint). Remembered in `settings.yaml`.
- **Run:** dictionary form with furigana (follows the furigana toggle), meaning in the UI language, target form by name. The pattern (〜させられる) is hidden while answering and shown on request (**Show pattern**, logged as `hint`) or after answering (changed after review, 2026-12-06). After the answer: right or wrong, all accepted answers, a one-line rule for the verb's class.
- **Selection:** pairs of verb and form, least seen first, at random (as the sprint).
- **Events:** in `events.jsonl`, mode `conjugation` (decision D6).
- **Progress page:** a separate "Conjugation" block: rate per form (sliding window, as sections), weakest forms, weakest verbs. Section statistics ignore conjugation events.
- **Docs:** `verb-format.md`, `users.md`, `developers.md`.
- **Tests:** Vitest table tests for every form × class and every exception; romaji converter; answer normalization; selection. Go tests for the validator. Playwright: one complete drill by keyboard (IME-free, romaji typing).

## Decisions (approved 2026-12-06)

- **D1: Verb data.** Per verb: `id` (immutable, as question IDs), `verb` with furigana (`食[た]べる`), `class` (`ichidan`, `godan`, `suru`, `kuru`), `level`, `meaning` per language, optional `tags`, optional `skip` (forms that make no sense, e.g. potential of わかる). `class` is required: 帰る (godan) and 食べる (ichidan) look alike. Compound する verbs: `勉強[べんきょう]する`, class `suru`. The validator checks that the ending fits the class.
- **D2: Exceptions in code**, not data: 行く (行って, 行った), ある (negative ない), honorific godan verbs くださる, いらっしゃる, おっしゃる, なさる (ます-stem 〜い, imperative 〜い). 来る changes its reading: `来[こ]ない`.
- **D3: Forms.**
  - N5: polite (ます, ません, ました, ませんでした), plain negative (ない), plain past (た), plain past negative (なかった), て-form, want (たい), let's (ましょう).
  - N4: potential, volitional (よう/おう), imperative, ば conditional, たら conditional, passive, causative, causative-passive, negative て-form (ないで).
- **D4: Accepted answers.**
  - Kanji form (`食べさせられる`) and full kana (`たべさせられる`). No mixed spellings (`勉きょうさせられる`).
  - Godan causative-passive: long and short form (書かせられる, 書かされる), short not for す-verbs.
  - Potential without ら (食べれる): counted wrong, with a hint "colloquial; the exam expects 食べられる".
  - Negative て-form: ないで only; なくて comes with adjectives in milestone 9.
- **D5: Keyboard.** The answer field has focus during the run, so the number shortcuts are off (SPEC §13). In the field: `Enter` checks, then continues; `Enter` on an empty field counts as "I don't know" (button too); `Esc` ends the session (with confirmation). `←`/`→` only after the session (review).
- **D6: Events.** Same file and schema version 1, new optional fields, allowed only with mode `conjugation`:
  - `question` = verb ID, `group` = null, `set` = verb list file name, `section` = `conjugation`, `format` = `typed`;
  - `form` (form key, e.g. `causative_passive`), `typed` (the normalized input; null for `unknown` and `unanswered`);
  - `hint` (added after review, 2026-12-06): true when the pattern was shown before answering. Recorded only; statistics don't use it yet.
  - `chosen` and `order` are null.
  - Old app versions would reject these lines as corrupt; acceptable, since there is only one installation.
- **D7: No admin for verb lists** in this milestone: hand-edited YAML, **Reload**. Export and import of verb lists come later.
- **D8: Content.** Generated verb lists for N5 to N1 (one file per level, about 200 or more each, en and de meanings) as user data in `data/verbs/` (gitignored, like the sets), not part of the milestone commits. Not tied to an official list (none exists since 2010); levels follow the old 4級–1級 lists as far as known, so they are estimates.
- **D9: Verb level and form level are separate.** A verb's level says when you learn the word; a form's level says when you learn the form. Any verb can be drilled with any selected form (e.g. an N2 verb in the N4 passive).

## SPEC changes (applied)

- §2 goals: conjugation drill for verbs (adjectives in milestone 9).
- §6 data directory: `verbs/`.
- §10 learning modes: new mode "Conjugation drill" (typed answers, immediate or end feedback, no time limit, no audio).
- §12 tracking: mode `conjugation`, fields `form` and `typed`; section statistics exclude it.
- §13 keyboard: bindings for typed answers (D5).
- §16: adjective conjugation (milestone 9).

## Out of scope

- Adjectives (milestone 9).
- Keigo forms beyond the honorific verbs in D2 (お〜になる, humble forms).
- Conjugation inside the exam modes; mixing with question sets.
- Editing, exporting, or importing verb lists in the app.
- Handwriting or speech input.

## Acceptance criteria

- [x] Verb lists load from `data/verbs/`; errors show with file, line, and reason; **Reload** picks up changes.
- [x] Every form in D3 is correct for every class and every exception in D2 (table tests).
- [x] Kanji and kana answers count; katakana and romaji input work.
- [x] A class that can't fit the verb's ending is caught by the validator (書く or 分かる as ichidan). Reworded 2026-12-06: 〜iru/〜eru verbs (帰る vs. 変える) can't be told apart by spelling, so `class` stays the author's responsibility.
- [x] A drill runs completely by keyboard, with either feedback mode.
- [x] Events are written with mode `conjugation`; section statistics are unchanged; the Progress page shows the conjugation block.
- [x] UI texts in English and German.
- [x] `go tool task check` passes; docs updated.

## Assumptions

- Exceptions found while writing the tables, handled like D2: ござる (honorific pattern), くれる (imperative くれ), compounds of 行く (持って行く) and 来る (持って来る), する compounds.
- Honorific verbs are detected by their reading, not by a flag in the data.
- The note after an answer appears for exceptions only; regular verbs get the ending highlighted instead of a one-line class rule.
- `typed` is left out of the event (not `null`) for `unknown` and `unanswered`, as other optional fields.
- The drill keeps its state when leaving the page (like the sprint), but has no draft across reloads.
- Verb meaning: UI language, else the list's `default_language`, else the first given.
- Progress: verbs to practise use the question rule (three right in a row: solid), counted across all forms of the verb.
