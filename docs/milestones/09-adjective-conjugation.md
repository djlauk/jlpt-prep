# Milestone 9: Adjective conjugation drill

**Status:** done (2026-12-07)

Prerequisite: milestone 8 done. Read `docs/SPEC.md` sections 6, 10, 12, and `docs/milestones/08-verb-conjugation.md`.

## Goal

The conjugation drill from milestone 8 for い- and な-adjectives. Same structure: adjective lists as data, rules in code, typed answers. Same page, same Progress block.

Branch: `m9-adjective-conjugation`.

## Scope

- **Adjective lists** in `data/adjectives/`, one YAML file per list (format: new `docs/adjective-format.md`). Go loader shared with the verbs, `GET /api/adjectives`, covered by **Reload**, load problems shown on **Question sets**. Ships a small sample list (`data/adjectives/sample-adjectives.yaml`, about 15 adjectives covering both classes and every exception).
- **Conjugation rules** in TypeScript, next to the verb rules.
- **Forms** (D3), each tagged with its level. Verbs gain the negative て-form `nakute`.
- **Setup:** two blocks, verbs and adjectives, each with levels and forms (D5).
- **Run and answer:** as for verbs; patterns per class (〜くない・〜じゃない).
- **Progress page:** the Conjugation block covers both (D7).
- **Docs:** `adjective-format.md`, `users.md`, `developers.md`, `verb-format.md` (new form).
- **Tests:** Vitest table tests for every form × class and every exception; Go tests for the loader; Playwright: one adjective drill by keyboard.

## Decisions (approved 2026-12-06)

- **D1: Data.** Own folder `data/adjectives/`, fields as verbs: `id`, `adjective` with furigana, `class` (`i` or `na`), `level`, `meaning`, optional `tags`, optional `skip`. IDs unique across all verb and adjective lists. The validator checks that an `i` adjective ends in い; きれい, 嫌い, 有名 end in い but are `na`, so `class` is the author's responsibility (as 帰る). Verb lists stay where they are.
- **D2: Exceptions in code.**
  - いい conjugates from よい (よくない, よかった, よさそう). Detected for いい, 良い, and compounds listed in code (かっこいい); not by spelling alone, since かわいい is regular.
  - ない: なさそう, なさすぎる.
  - 同じ: before a noun without な.
- **D3: Forms.** Adjective form keys start with `adj_`, so events and statistics tell them from verb forms without a new field.
  - N5: plain negative, past, past negative; polite present, negative, past, past negative; before a noun (な-adjectives only: for い-adjectives it equals the dictionary form); て-form; adverb (〜く, 〜に).
  - N4: negative て-form (〜なくて), ば conditional (〜ければ, 〜なら), たら conditional, looks like (〜そう), too much (〜すぎる), noun (〜さ).
  - Verbs: new N4 form `nakute` (食べなくて).
  - がる is dropped: it fits feeling adjectives only.
- **D4: Accepted answers.** Kanji and kana, as verbs. じゃ and では; 〜ないです and 〜ありません; 〜なかったです and 〜ありませんでした; なら and ならば. Polite past of い-adjectives as 〜いでした (高いでした): counted wrong, with a hint "a common mistake; say 高かったです".
- **D5: Setup.** Blocks **Verbs** and **Adjectives**, each with levels and forms; either may be empty, not both. One drill can mix both. `settings.yaml` gains `adjective_levels` and `adjective_forms`. Adjectives are off by default, so existing setups stay as they are.
- **D6: Events.** Same mode `conjugation`, schema 1, fields as verbs (including `hint`). `question` = adjective ID, `set` = adjective list file. The form key tells verb from adjective.
- **D7: Progress.** One Conjugation block. The forms table splits into verbs and adjectives; **Verbs to practise** becomes **Words to practise**, covering both.
- **D8: Content.** Generated adjective lists for N5 to N1 in `data/adjectives/` as user data (gitignored), not part of the milestone commits.

## SPEC changes (applied)

- §6 data directory: `adjectives/`.
- §10 conjugation drill: adjectives; verb negative て-form.
- §12 tracking: adjective form keys (`adj_`).
- §16: remove adjective conjugation.

## Out of scope

- Archaic forms (高かろう).
- がる.
- Editing, exporting, or importing adjective lists in the app.
- Transitive and intransitive verb pairs (`docs/ideas.md`).

## Acceptance criteria

- [x] Adjective lists load from `data/adjectives/`; errors show with file, line, and reason; **Reload** picks up changes.
- [x] Every form in D3 is correct for both classes and every exception in D2 (table tests); verbs have the negative て-form.
- [x] Accepted answers and the 〜いでした hint as in D4.
- [x] The setup offers verbs and adjectives; adjectives are off by default; a drill can mix both.
- [x] A drill with adjectives runs completely by keyboard.
- [x] Events are written as in D6; the Progress page covers adjectives.
- [x] UI texts in English and German.
- [x] `go tool task check` passes; docs updated.

## Assumptions

- いい: polite stays いいです; すぎる gives よすぎる (not よさすぎる), そう gives よさそう. 良[い]い is read like いい; 良[よ]い is regular.
- な-adjective ば conditional: なら and ならば only (not であれば).
- Form patterns show both classes, like the verb patterns: 〜くない・〜じゃない.
- Verb form names tell the two negative て-forms apart: "Negative て-form (“without”)" for ないで, "(“not … and”)" for なくて.
- Setup: a kind without lists is hidden (its stored setup is kept). A kind with forms but no levels is stored without forms, so the settings stay valid.
- Settings: levels and forms of a kind may be empty now. A file that ends up with no forms at all, or forms without levels, falls back to the standard conjugation setup. The settings tests changed accordingly.
- Progress: adjective forms are marked "(adjective)" among the weakest forms, since verbs have forms of the same name.
- The sample list has 17 adjectives: both classes, いい, かっこいい, ない, 同じ, and な-adjectives ending in い.
