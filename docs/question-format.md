# Question format

Single source for the question file format. Decisions and reasons: [`SPEC.md`](SPEC.md) section 7. This document is also the instruction for generating questions with an AI assistant (see [Generating questions](#generating-questions)).

## Files

- One YAML file per **set** in `sets/` of the data directory. File extension `.yaml` or `.yml`.
- The **file name is the set ID**, including the extension (`course-week-3.yaml` is set `course-week-3.yaml`). This keeps `a.yaml` and `a.yml` distinct. Renaming the file creates a new set; question IDs stay the same.
- Encoding UTF-8. Indentation with spaces only.
- Media files live flat in `media/` and are referenced by file name only.

## Set

```yaml
schema: 1
title: Course week 3
level: N4
section: grammar          # optional default for all items
default_language: de
questions: []             # single questions
groups: []                # groups of questions with shared material
```

| Field | Required | Type | Meaning |
|---|---|---|---|
| `schema` | yes | integer | Format version. Currently `1`. |
| `title` | yes | string | Display name. |
| `level` | yes | `N5` … `N1` | Default level for all groups and questions. |
| `section` | no | section | Default section for all groups and single questions. |
| `default_language` | yes | language code | Fallback language for explanations and alt texts. |
| `questions` | no | list of [questions](#question) | Single questions. |
| `groups` | no | list of [groups](#group) | Groups. |

A set needs at least one question (single or in a group).

**Sections:** `listening`, `reading`, `grammar`, `vocabulary`.

**Language codes:** ISO 639-1, lowercase (`ja`, `de`, `en`). Not `jp`, not `de-CH`.

## IDs

Every group and every question has an `id`.

- Random UUIDv4 in base62: 22 characters `0-9A-Za-z`, for example `2xGOo3dBFXzPW7twepXxrN`.
- Generate with `go run ./cmd/jlpt newid -n 10` (prints 10 IDs). Never invent IDs by hand.
- Unique across **all** sets. Groups and questions share one namespace.
- **Immutable.** Never change or reuse an ID. To replace a question, delete it and add a new one with a new ID.
- The validator accepts any string matching `^[A-Za-z0-9][A-Za-z0-9-]{2,63}$`, so older or imported IDs still load.

## Question

Two answer formats: `choice` (multiple choice, default) and `ordering` (word ordering).

### Common fields

| Field | Required | Type | Meaning |
|---|---|---|---|
| `id` | yes | ID | See [IDs](#ids). |
| `section` | see below | section | Overrides the set default. Not allowed inside a group (inherits the group's). |
| `level` | no | level | Overrides the set default. Not allowed inside a group. |
| `format` | no | `choice` \| `ordering` | Default `choice`. |
| `prompt` | see formats | text | Question text. |
| `image` | no | [image](#media) | Image for this question. |
| `audio` | no | [audio](#media) | Audio for this question. |
| `explanation` | no | [language map](#language-maps) | Shown after answering. |
| `tags` | no | list of strings | Free labels, e.g. `[te-form, verbs]`. |
| `reference` | no | string | Source. Rendered as a link if it starts with `http://` or `https://`, otherwise as text. |

A single question must have a `section` (own or set default).

### Multiple choice (`format: choice`)

```yaml
- id: 2xGOo3dBFXzPW7twepXxrN
  section: vocabulary
  prompt: "毎朝[まいあさ]、新聞[しんぶん]を＿＿＿。"
  options: ["よみます", "ききます", "みます", "かきます"]
  answer: 1
  explanation:
    de: "新聞を読む: Zeitung lesen."
    en: "新聞を読む: to read a newspaper."
```

| Field | Required | Type | Meaning |
|---|---|---|---|
| `prompt` | yes, except in a group with audio | text | Question text. |
| `options` | yes | list of 3 or 4 texts | Answer options. Unique, not empty. |
| `answer` | yes | integer | Correct option, **1-based** (`1` = first option). |
| `shuffle` | no | boolean | Shuffle options. Default `true`; `false` in section `listening`. |

- Exactly one option is correct. "I don't know" is added by the app; never put it in `options`.
- Write options in the order they should appear when `shuffle: false` (for listening: order spoken in the audio).

### Word ordering (`format: ordering`)

The learner puts the tokens in order to build the sentence.

```yaml
- id: 0UL5sKs6MvLQH2PRDQ1o4j
  section: grammar
  format: ordering
  prompt: "正[ただ]しい順番[じゅんばん]に並[なら]べてください。"
  before: "わたしは"
  tokens: ["毎日[まいにち]", "日本語[にほんご]を", "勉強[べんきょう]して", "います"]
  after: "。"
  alternatives:
    - ["日本語[にほんご]を", "毎日[まいにち]", "勉強[べんきょう]して", "います"]
```

| Field | Required | Type | Meaning |
|---|---|---|---|
| `prompt` | no | text | Instruction. The app shows a default if missing. |
| `before` | no | text | Fixed text before the tokens. |
| `tokens` | yes | list of 2 to 8 texts | Tokens **in the correct order**. Unique, not empty. The app shuffles them. |
| `after` | no | text | Fixed text after the tokens. |
| `alternatives` | no | list of token lists | Other correct orders. Each uses exactly the same tokens as `tokens`, differs from `tokens` and from every other alternative. |

`options`, `answer`, and `shuffle` are not allowed in ordering questions.

## Group

A group has shared material (text, image, audio) and several questions. Groups are always drawn completely.

```yaml
groups:
  - id: 6nGvPt13UDwWmgroe1w708
    section: reading
    text: |
      わたしは先週[せんしゅう]、友[とも]だちと山[やま]に登[のぼ]りました。
      天気[てんき]がよくて、とても楽[たの]しかったです。
    questions:
      - id: 7GuJ7cJw4TrWFWywrXO3ez
        prompt: "だれと山[やま]に登[のぼ]りましたか。"
        options: ["家族[かぞく]", "友[とも]だち", "先生[せんせい]", "ひとり"]
        answer: 2
```

| Field | Required | Type | Meaning |
|---|---|---|---|
| `id` | yes | ID | See [IDs](#ids). |
| `section` | yes, unless set default | section | Applies to all questions in the group. |
| `level` | no | level | Overrides the set default. |
| `text` | see below | text | Shared text (reading passage, situation). |
| `image` | see below | [image](#media) | Shared image. |
| `audio` | see below | [audio](#media) | Shared audio. |
| `tags` | no | list of strings | Applies to all questions in the group. |
| `questions` | yes | list of [questions](#question) | At least one. Without `section` and `level`. |

A group needs at least one of `text`, `image`, `audio`.

## Media

```yaml
image:
  file: week3-park.png
  alt:
    de: "Ein Park mit drei Personen."
    en: "A park with three people."
audio:
  file: week3-listening-01.mp3
  transcript: |
    男[おとこ]の人[ひと]と女[おんな]の人[ひと]が話[はな]しています。
```

| Field | Required | Type | Meaning |
|---|---|---|---|
| `image.file` | yes | file name | `.png`, `.jpg`, `.jpeg`, `.webp`, `.svg` |
| `image.alt` | no | [language map](#language-maps) | Alternative text. |
| `audio.file` | yes | file name | `.mp3`, `.ogg` |
| `audio.transcript` | no | text | Shown after answering. |

File names: only the name, no folders. Characters `A-Z a-z 0-9 . _ -`, not starting with `.`, extension lowercase. The file must exist in `media/`.

## Language maps

Fields like `explanation` and `image.alt` map language code to text:

```yaml
explanation:
  de: "Deutscher Text."
  en: "English text."
```

- Keys: ISO 639-1 codes. Unknown codes are errors.
- Display: UI language, else the set's `default_language`, else the first entry.
- A plain string instead of a map is an error.

## Text and furigana

"Text" fields (`prompt`, `options`, `tokens`, `before`, `after`, group `text`, `transcript`, language map values) may contain furigana:

| Notation | Rendered | Rule |
|---|---|---|
| `漢字[かんじ]` | 漢字 with かんじ above | The reading attaches to the kanji run directly before `[`. |
| `食[た]べる` | 食 with た above, then べる | Okurigana stays outside the brackets. |
| `大学[だいがく]生[せい]` | two readings | Split a kanji run to give parts their own reading. |
| `\[` and `\]` | literal `[` and `]` | Escape for brackets that are not furigana. |

Validator rules:

- `[` must directly follow a kanji (CJK ideograph, `々`, `〆`, `ヶ`).
- The reading is not empty and contains only hiragana, katakana, and `ー`.
- Every `[` has a matching `]`. No nesting. No stray `]`.
- Full-width brackets `［］` are plain text, not furigana.

Multi-line text: use a YAML block scalar (`|`). Quote single-line texts that contain `:`, `#`, `[`, or start with special characters. Safest: always quote with `"`.

## Validation

The server checks every file on load and on "Reload". Errors show in the UI with file, line, and reason.

- **YAML syntax error:** the whole file is skipped.
- **Error in a set field** (`schema`, `title`, `level`, `default_language`): the whole file is skipped.
- **Error in a group field:** the whole group is skipped, including its questions.
- **Error in a question:** only that question is skipped.
- **Unknown fields** are errors (catches typos such as `anwser`).
- **Duplicate IDs:** files load in name order. The first occurrence wins; each later one is an error naming the first location.
- Files are never changed by loading.

## Common mistakes

| Mistake | Correct |
|---|---|
| `answer: 0` for the first option | `answer` is 1-based: `answer: 1`. |
| `"I don't know"` as an option | The app adds it. Remove it. |
| `default_language: jp` | `ja`. |
| `explanation: "text"` | Map: `explanation: { en: "text" }`. |
| `食べる[たべる]` | Reading on the kanji only: `食[た]べる`. |
| `漢字［かんじ］` (full-width) | ASCII brackets: `漢字[かんじ]`. |
| `ひらがな[ひらがな]` | Furigana only after kanji. |
| `file: media/a.mp3` | File name only: `file: a.mp3`. |
| Made-up or edited ID | Generate with `newid`. Never change existing IDs. |
| `section` on a question inside a group | Set it on the group. |
| Ordering `alternatives` with a missing or extra token | Same tokens as `tokens`, only reordered. |
| 5 options | 3 or 4. |

## Complete example

```yaml
schema: 1
title: Example set
level: N4
default_language: en

questions:
  - id: 4ItKxF8hybcsIGdPzoPYDB
    section: grammar
    prompt: "雨[あめ]が＿＿＿、出[で]かけませんでした。"
    options: ["ふって", "ふったので", "ふるのに", "ふれば"]
    answer: 2
    explanation:
      en: "ので gives a reason: because it rained."
      de: "ので nennt einen Grund: weil es regnete."
    tags: [reason]

groups:
  - id: 4AUkwGvTi1eoYTtcVqOlwi
    section: listening
    audio:
      file: example-listening.mp3
      transcript: |
        女[おんな]の人[ひと]：すみません、駅[えき]はどこですか。
        男[おとこ]の人[ひと]：まっすぐ行[い]って、右[みぎ]です。
    image:
      file: example-map.png
      alt:
        en: "A street map with four marked places, A to D."
    questions:
      - id: 3sy9j5P8zVDPZnWVAW6lyi
        options: ["A", "B", "C", "D"]
        answer: 3
```

## Generating questions

Instructions for an AI assistant creating questions in this format:

1. Follow this document exactly. Output one complete YAML set file.
2. Use IDs supplied by the user (from `newid`). If none are supplied, ask for them; never invent IDs.
3. Match the JLPT level: vocabulary, kanji, and grammar of the target level only. Add furigana to every kanji above the level (or to all kanji if unsure).
4. Multiple choice: 4 options (3 only where the real JLPT uses 3), exactly one clearly correct, distractors plausible but unambiguously wrong.
5. Write explanations in every language the user asks for, at least the set's `default_language`. Explain why the answer is right and why the main distractor is wrong.
6. Listening: reference audio files the user supplies, include the transcript, keep option order as spoken.
7. Check against [Common mistakes](#common-mistakes) before answering.
