# Verb list format

Verb lists feed the conjugation drill. One YAML file per list in `data/verbs/`. The drill's rules are code; a list only says which verbs exist and how they conjugate (their class).

## Example

```yaml
schema: 1
title: "N4 verbs"
level: N4                 # default for every verb; optional if each verb sets one
default_language: en      # language of the meanings, if one is missing

verbs:
  - id: 0LFaEOiRzCgq483YiUxdOp     # generate with: jlpt newid
    verb: 食[た]べる               # dictionary form, furigana on every kanji
    class: ichidan
    meaning: { en: "to eat", de: "essen" }
  - id: 3Den92BU1my6jpJdcAL1JX
    verb: 帰[かえ]る
    class: godan                   # looks like ichidan, isn't: class is required
    level: N5                      # overrides the list level
    meaning: { en: "to go home", de: "nach Hause gehen" }
    tags: [movement]
  - id: 3ojDFele8lBYQSiowfArv4
    verb: わかる
    class: godan
    meaning: { en: "to understand" }
    skip: [potential, imperative]  # forms that make no sense for this verb
```

## Fields

| Field | Required | Meaning |
|---|---|---|
| `schema` | yes | `1`. |
| `title` | yes | Shown in the drill setup. |
| `level` | no | `N5` … `N1`. Default level of the verbs. |
| `default_language` | yes | ISO 639-1 code (`en`, `de`). |
| `verbs` | yes | The verbs, at least one. |
| `id` | yes | Unique, immutable ID (`jlpt newid`). Unique across all verb and adjective lists ([adjective-format.md](adjective-format.md)). |
| `verb` | yes | Dictionary form. Every kanji carries furigana (`漢字[かんじ]`), so answers in kana can be checked. Give 来 its own reading in compounds: `持[も]って来[く]る`. |
| `class` | yes | `ichidan`, `godan`, `suru`, or `kuru`. |
| `level` | see above | Level of the word. Independent of the level of the forms. |
| `meaning` | yes | Language code to text. |
| `tags` | no | Free tags. |
| `skip` | no | Form keys not drilled for this verb. |

**Classes:**
- `ichidan`: 食べる, 見る, いる. The reading must end in an i- or e-sound plus る.
- `godan`: 書く, 買う, 帰る. Ends in う, く, ぐ, す, つ, ぬ, ぶ, む, or る.
- `suru`: する and compounds (勉強[べんきょう]する).
- `kuru`: 来[く]る, くる, and compounds (持[も]って来[く]る).

**Exceptions** are known to the code, not marked in the file:
- 行く and compounds (行[い]く, 持[も]って行[い]く): 行って, 行った, 行ったら.
- ある: negative ない, なかった.
- くださる, いらっしゃる, おっしゃる, なさる, ござる: ます-form 〜います, imperative 〜い (ください, いらっしゃい).
- くれる: imperative くれ.

## Forms

Keys for `skip`, with examples. Level is when the form is learned, not the verb.

| Key | Level | Name | 書く | 食べる |
|---|---|---|---|---|
| `masu` | N5 | polite | 書きます | 食べます |
| `masen` | N5 | polite negative | 書きません | 食べません |
| `mashita` | N5 | polite past | 書きました | 食べました |
| `masen_deshita` | N5 | polite past negative | 書きませんでした | 食べませんでした |
| `nai` | N5 | negative | 書かない | 食べない |
| `ta` | N5 | past | 書いた | 食べた |
| `nakatta` | N5 | past negative | 書かなかった | 食べなかった |
| `te` | N5 | て-form | 書いて | 食べて |
| `tai` | N5 | want to | 書きたい | 食べたい |
| `mashou` | N5 | let's | 書きましょう | 食べましょう |
| `potential` | N4 | potential | 書ける | 食べられる |
| `volitional` | N4 | volitional | 書こう | 食べよう |
| `imperative` | N4 | imperative | 書け | 食べろ |
| `ba` | N4 | ば conditional | 書けば | 食べれば |
| `tara` | N4 | たら conditional | 書いたら | 食べたら |
| `passive` | N4 | passive | 書かれる | 食べられる |
| `causative` | N4 | causative | 書かせる | 食べさせる |
| `causative_passive` | N4 | causative-passive | 書かせられる, 書かされる | 食べさせられる |
| `naide` | N4 | negative て-form (don't) | 書かないで | 食べないで |
| `nakute` | N4 | negative て-form (not … and) | 書かなくて | 食べなくて |

**Accepted answers:** the kanji spelling or all kana (食べられる, たべられる); katakana counts as hiragana. Godan causative-passive accepts the long and the short form; verbs ending in す only the long form (話させられる). The potential without ら (食べれる) counts as wrong, with a hint.

## Errors

Problems show on **Question sets** with file and line, like set errors. A broken header skips the file; a broken verb skips only that verb. A duplicate ID keeps the first verb (file name order).
