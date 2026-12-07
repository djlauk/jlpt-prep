# Milestone 10: Conjugation setup layout

**Status:** done (2026-12-07)

Prerequisite: milestone 9 done. Read `docs/SPEC.md` section 10 (conjugation drill) and `docs/milestones/09-adjective-conjugation.md` (D5).

## Goal

The conjugation page is for starting a drill. Put that first: switches for verbs and adjectives and the Start button at the top, the details below in collapsible sections. Less clutter, same options.

Branch: `m10-conjugation-setup`.

## Layout

```
Conjugation drill
┌───────────────────────────────────────────────┐
│ [■ Verbs]  [□ Adjectives]                     │
│ Questions [20]     124 available   [Start ⏎]  │
└───────────────────────────────────────────────┘
▸ Verbs       N5, N4 · 14 forms
▸ Adjectives  N5 · 10 forms        (dimmed while off)
▸ Options     Feedback: after each question
```

## Decisions (approved 2026-12-07)

- **D1: Top bar.** One card with a switch per kind, the question count, the number of available items, and Start. The page intro shrinks to one line.
- **D2: Sections.** Verbs, Adjectives, and Options are native `<details>` sections, closed by default. The header shows a summary (levels and number of forms, or the feedback choice). A section opens by itself when its kind is on but has no level or no form, on load and when switching it on.
- **D3: Settings per kind, switch state stored.** `conjugation` in `settings.yaml` gets one subsection per kind (breaking change, accepted before 1.0):

  ```yaml
  conjugation:
    verbs:
      enabled: true
      levels: [N5]
      forms: [masu, te, nai]
    adjectives:
      enabled: false
      levels: [N5]
      forms: [adj_polite, adj_negative]
    count: 20
    feedback: immediate
  ```

  - `enabled`, not `on`: YAML 1.1 tools read `on` as a boolean.
  - The REST API mirrors it: `conjugation.verbs.{enabled, levels, forms}`, same for `adjectives`.
  - Switching a kind off keeps its levels and forms, so switching it back on restores them. An off kind's section stays editable, its header dimmed.
  - Valid setup: at least one kind enabled; each enabled kind has at least one level and one form. Levels and forms of a disabled kind only need to be known values. Otherwise the whole `conjugation` setup falls back to the standard one (as now).
  - Standard: verbs enabled (N5, N5 forms); adjectives disabled (N5, N5 forms ready for switching on).
  - Old flat keys (`levels`, `forms`, `adjective_levels`, `adjective_forms`) are unknown keys: reported as problems, standard setup used. No migration code. The file is not overwritten until the user confirms (existing rule).
  - Replaces the milestone 9 rule "a kind without levels is stored without forms".
- **D4: Start.** Disabled while the setup is invalid; the reason shows next to it ("Pick a form for verbs"). `Enter` starts as before.
- **D5: Inside the sections.** Today the setup nests frames three deep: the card, a framed box per kind, and framed boxes for levels and each form group. Inside a section, drop the inner frames and separate the groups by small headings (Levels, N5 forms, N4 forms). Word counts per level ("80 verbs") in smaller, lighter text. Form patterns stay.
- **D6: Kind without lists.** Shown, not hidden: the switch is disabled and off, its section header shows "No word lists found." When no kind has lists, the same text is the reason next to the disabled Start. One i18n key for all three places: the text names no kind, so it reads correctly in every language.

## SPEC changes (applied)

- §10 conjugation drill, Setup: switches per kind with stored state; layout as above; a kind without lists shows a hint.
- `developers.md`: settings yaml example.

## Out of scope

- Home, Progress, and the other setup pages.
- New options or forms.

## Tests

- Go: nested settings (parse, encode, defaults), old flat keys as problems, validation rules.
- Vitest: `isConjugationSetup`, section summaries, start reason.
- Playwright: the conjugation tests use the switches; one test checks that switching adjectives off and on keeps their forms.

## Acceptance criteria

- [x] The top bar shows switches, count, available items, and Start; the sections are closed by default.
- [x] A kind switched off and on again keeps its levels and forms, also after a reload.
- [x] Settings files with the old flat keys report a problem and use the standard setup.
- [x] A kind without lists is shown disabled with a hint.
- [x] Start is disabled with a reason while the setup is invalid; the affected section opens.
- [x] The whole setup works by keyboard.
- [x] UI texts in English and German.
- [x] `go tool task check` passes; docs updated.

## Assumptions

- D5 in practice: the old kind blocks were separated by lines, not boxed; the nesting came from the one card holding everything. Now each section is its own frame, and groups inside have small, muted headings.
- The count label reads "Questions" (as in the sketch), no longer "Items". Its range shows only as the Start reason when the value is out of range.
- The old "no lists yet" text with folder instructions is gone (D6: one text, "No word lists found."). The user guide says where lists go.
- A kind without lists keeps its stored switch and choice: it shows off, and starting a drill doesn't overwrite them. Its header doesn't open.
- A section opens by itself on load and when its kind is switched on, not while editing, so it can be closed again.
- Section summaries say "1 forms" for one form: i18n has no plurals (like "1 verbs" before).
- The section header arrow is drawn in CSS: `display: flex` on `<summary>` hides the native marker.
