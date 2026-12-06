# Adjective list format

Adjective lists feed the conjugation drill, next to the verb lists ([verb-format.md](verb-format.md)). One YAML file per list in `data/adjectives/`. The rules are code; a list only says which adjectives exist and their class.

## Example

```yaml
schema: 1
title: "N5 adjectives"
level: N5                 # default for every adjective; optional if each sets one
default_language: en      # language of the meanings, if one is missing

adjectives:
  - id: 6EfvyssnDZa5MeOprcKw2p     # generate with: jlpt newid
    adjective: 高[たか]い           # dictionary form, furigana on every kanji
    class: i
    meaning: { en: "high, expensive", de: "hoch, teuer" }
  - id: 1dkEa0V1g2jLzcaQeLbJsD
    adjective: きれい
    class: na                      # ends in い, but takes な: class is required
    meaning: { en: "pretty, clean" }
  - id: 5fn7SEm1RLHQ4yzx1YX2EY
    adjective: 好[す]き
    class: na
    level: N4                      # overrides the list level
    meaning: { en: "liked" }
    skip: [adj_sa]                 # forms that make no sense for this adjective
```

## Fields

| Field | Required | Meaning |
|---|---|---|
| `schema` | yes | `1`. |
| `title` | yes | Shown in the drill setup. |
| `level` | no | `N5` … `N1`. Default level of the adjectives. |
| `default_language` | yes | ISO 639-1 code (`en`, `de`). |
| `adjectives` | yes | The adjectives, at least one. |
| `id` | yes | Unique, immutable ID (`jlpt newid`). Unique across all verb and adjective lists. |
| `adjective` | yes | Dictionary form, without な. Every kanji carries furigana (`漢字[かんじ]`), so answers in kana can be checked. Katakana is fine (ハンサム). |
| `class` | yes | `i` or `na`. |
| `level` | see above | Level of the word. Independent of the level of the forms. |
| `meaning` | yes | Language code to text. |
| `tags` | no | Free tags. |
| `skip` | no | Form keys not drilled for this adjective. |

**Classes:**
- `i`: 高い, 新しい, かわいい. Must end in い, outside the furigana: `高[たか]い`.
- `na`: 静か, 元気, ハンサム, and some that end in い: きれい, 嫌い, 有名. The spelling can't tell these from い-adjectives, so the validator doesn't try.

**Exceptions** are known to the code, not marked in the file:
- いい and compounds (かっこいい) conjugate from よい: よくない, よかった, よさそう.
- ない: なさそう, なさすぎる.
- 同じ: before a noun without な (同じ日).

## Forms

Keys for `skip`, with examples. Level is when the form is learned, not the adjective. Before a noun is drilled for な-adjectives only: for い-adjectives it's the dictionary form.

| Key | Level | Name | 高い | 静か |
|---|---|---|---|---|
| `adj_polite` | N5 | polite | 高いです | 静かです |
| `adj_polite_negative` | N5 | polite negative | 高くないです, 高くありません | 静かじゃないです, 静かじゃありません |
| `adj_polite_past` | N5 | polite past | 高かったです | 静かでした |
| `adj_polite_past_negative` | N5 | polite past negative | 高くなかったです, 高くありませんでした | 静かじゃなかったです, 静かじゃありませんでした |
| `adj_negative` | N5 | negative | 高くない | 静かじゃない |
| `adj_past` | N5 | past | 高かった | 静かだった |
| `adj_past_negative` | N5 | past negative | 高くなかった | 静かじゃなかった |
| `adj_te` | N5 | て-form | 高くて | 静かで |
| `adj_attributive` | N5 | before a noun | – | 静かな |
| `adj_adverb` | N5 | adverb | 高く | 静かに |
| `adj_nakute` | N4 | negative て-form | 高くなくて | 静かじゃなくて |
| `adj_ba` | N4 | ば conditional | 高ければ | 静かなら |
| `adj_tara` | N4 | たら conditional | 高かったら | 静かだったら |
| `adj_sou` | N4 | looks like | 高そう | 静かそう |
| `adj_sugiru` | N4 | too much | 高すぎる | 静かすぎる |
| `adj_sa` | N4 | noun | 高さ | 静かさ |

**Accepted answers:** the kanji spelling or all kana (高くない, たかくない); katakana counts as hiragana. じゃ and では both count (静かではない), and so do なら and ならば. The polite past of an い-adjective as 〜いでした (高いでした) counts as wrong, with a hint.

## Errors

Problems show on **Question sets** with file and line, like set errors. A broken header skips the file; a broken adjective skips only that adjective. A duplicate ID keeps the first entry (verb lists first, then adjective lists, each in file name order).
