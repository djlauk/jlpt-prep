# Exam format

Single source for the full exam structure file. Decisions and reasons: [`SPEC.md`](SPEC.md) section 10. Questions themselves: [`question-format.md`](question-format.md).

An exam file says how a full exam is built: its parts with time limits, how many questions each part takes per section, and how the result is scored. It contains no questions; those are drawn from the question sets.

## Files

- One YAML file per exam in `exams/` of the data directory. File extension `.yaml` or `.yml`.
- The **file name is the exam ID**, including the extension (`n4.yaml`).
- Encoding UTF-8. Indentation with spaces only.
- Loaded at start and on "Reload", like question sets.

## Exam

```yaml
schema: 1
title: { en: "JLPT N4 (simulation)", de: "JLPT N4 (Simulation)" }
level: N4
audio_plays: 1
parts: []      # see Part
scoring: {}    # see Scoring
```

| Field | Required | Type | Meaning |
|---|---|---|---|
| `schema` | yes | integer | Format version. Currently `1`. |
| `title` | yes | [language map](#language-maps) | Display name. |
| `level` | yes | `N5` … `N1` | Questions are drawn from this level only. |
| `audio_plays` | no | integer 1 to 9 | Plays per audio file. Default `1`, as in the real JLPT. |
| `parts` | yes | list of [parts](#part) | At least one. They run in this order. |
| `scoring` | yes | [scoring](#scoring) | How the result is scored. |

## Part

A part is one test section of the real exam, with its own time limit.

```yaml
parts:
  - id: grammar-reading
    title: { en: "Grammar · Reading", de: "Grammatik · Lesen" }
    minutes: 55
    questions:
      grammar: 21
      reading: 8
```

| Field | Required | Type | Meaning |
|---|---|---|---|
| `id` | yes | `a-z`, `0-9`, `-` | Unique within the file. |
| `title` | yes | language map | Shown on the pause screen and during the part. |
| `minutes` | yes | integer 1 to 300 | Time limit. The part ends automatically when it runs out. |
| `questions` | yes | section to count | Questions per section, 1 to 200 each, in this order. At least one section. |

- Sections: `listening`, `reading`, `grammar`, `vocabulary`.
- Each section belongs to at most one part.
- Counts are questions. Groups are always drawn whole, so a part may get a few more.

## Scoring

```yaml
scoring:
  pass_total: 90
  sections:
    - id: language
      title: { en: "Language knowledge · Reading", de: "Sprachwissen · Lesen" }
      sections: [vocabulary, grammar, reading]
      max: 120
      pass: 38
    - id: listening
      title: { en: "Listening", de: "Hören" }
      sections: [listening]
      max: 60
      pass: 19
```

| Field | Required | Type | Meaning |
|---|---|---|---|
| `pass_total` | yes | integer | Overall points needed to pass. At most the sum of all `max`. |
| `sections` | yes | list | Scoring sections, at least one. |
| `sections[].id` | yes | `a-z`, `0-9`, `-` | Unique within the file. |
| `sections[].title` | yes | language map | Shown in the result. |
| `sections[].sections` | yes | list of sections | The sections scored together. |
| `sections[].max` | yes | integer 1 to 1000 | Maximum points. |
| `sections[].pass` | yes | integer 0 to `max` | Points needed in this scoring section. |

- Every section used in `parts` belongs to exactly one scoring section. A scoring section may not name a section that no part uses.
- **Estimated points** = share correct × `max`, rounded down. The share is taken over all drawn questions of the scoring section: "don't know" and open questions count as 0, like in the real test.
- **Pass:** every scoring section reaches its `pass`, and the total reaches `pass_total`.
- This is an estimate. The real JLPT uses scaled scores, not points per question.

## Language maps

Fields like `title` map language code to text:

```yaml
title:
  en: "JLPT N4 (simulation)"
  de: "JLPT N4 (Simulation)"
```

- Keys: ISO 639-1 codes. Unknown codes are errors.
- Display: UI language, else the first entry.
- A plain string instead of a map is an error.

## Validation

The server checks every file on load and on "Reload". Errors show in the UI with file, line, and reason.

- **Any error skips the whole file.** A half-loaded exam structure would not be useful.
- **Unknown fields** are errors.
- Files are never changed by loading.

## Complete example

`data/exams/n4.yaml` (shipped with the app; counts and times researched in milestone 7, to be checked against jlpt.jp):

```yaml
schema: 1
title: { en: "JLPT N4 (simulation)", de: "JLPT N4 (Simulation)" }
level: N4
audio_plays: 1
parts:
  - id: vocabulary
    title: { en: "Vocabulary", de: "Wortschatz" }
    minutes: 25
    questions: { vocabulary: 28 }
  - id: grammar-reading
    title: { en: "Grammar · Reading", de: "Grammatik · Lesen" }
    minutes: 55
    questions: { grammar: 21, reading: 8 }
  - id: listening
    title: { en: "Listening", de: "Hören" }
    minutes: 35
    questions: { listening: 28 }
scoring:
  pass_total: 90
  sections:
    - id: language
      title: { en: "Language knowledge · Reading", de: "Sprachwissen · Lesen" }
      sections: [vocabulary, grammar, reading]
      max: 120
      pass: 38
    - id: listening
      title: { en: "Listening", de: "Hören" }
      sections: [listening]
      max: 60
      pass: 19
```
