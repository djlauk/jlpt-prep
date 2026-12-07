# JLPT Trainer: Specification

Binding source of decisions. Describes the **what and why**. The **how** (code structure, development) lives in `developers.md`. The question format lives only in `question-format.md`.

Change this file deliberately and first, then change the code. Agents do not edit the SPEC on their own.

Items marked **(draft)** are proposals to be confirmed with the user in the named milestone.

---

## 1. Purpose and context

A web app for JLPT preparation. First target is N4 (N3 is skipped). Every course participant runs their own local copy. There is no central server and no user management. Material is shared by exporting and importing files.

## 2. Goals and non-goals

**Goals**
- Practice all JLPT question types: listening, reading, grammar, vocabulary.
- Conjugation drill with typed answers: verbs (milestone 8), adjectives (milestone 9).
- Architecture supports multiple levels (N5 to N1). Initial content is N4.
- Questions are plain data: hand-editable and exchangeable.
- Admin UI (CRUD, media upload, export, import).
- Short daily sessions (sprint about 5 min, mini exam about 15 min), full exam later.
- Progress tracking that does not let early failures drag results down permanently.
- Fully offline.

**Non-goals**
- The questions themselves (content). Only a minimal sample set ships.
- Audio generation. The user supplies finished files (for example created with TTS).
- User management, login, multiple profiles (exactly **one** profile per data directory).
- Cloud sync, native apps, hosting for third parties.
- Spaced-repetition algorithm (data is prepared, algorithm comes later, see section 16).

## 3. Rejected alternatives (do not propose again)

| Alternative | Reason rejected |
|---|---|
| Native app with sync folder (Syncthing, cloud) | High effort (iOS and Android separately, app store hurdles). Syncthing is practically unusable on iOS. A PWA covers the need. |
| Separate admin app (Electron, Python + wxWidgets) | Two codebases, separate install per participant, platform pitfalls, no benefit. Admin is a section of the web app. |
| Rust backend | User already knows Go. Rust: slower builds, harder cross-compiling (especially macOS targets from Windows), frontend embedding needs extra crates. |
| Node.js/Python with packaging tool | Large, fragile binaries. |
| SQLite or other database | Unnecessary for this data volume. Needs CGO or extra dependencies, complicates hand editing and exchange. |
| UI library (Skeleton, shadcn-svelte), Tailwind | Dependencies cost maintenance. App should be long-lived and offline. UI scope is small. |
| Vue, React | User knows Svelte. Small bundle, little boilerplate. |
| HTMX / server-side rendering | Makes the later static PWA mode harder. |
| YAML for events | Machine-written data needs a strict format. A crash mid-write can make a whole YAML file unreadable, but only one line in JSONL. |
| File watcher for hot reload | More complex and fragile than a "Reload" button. |
| Font subset for sample data only | Imported questions contain kanji missing from the subset. The complete font ships. |
| Overall average as main metric | Early failures would weigh forever. A sliding window is used instead. |

## 4. Architecture

- **Backend:** Go, lean REST server. Reads and writes files in the data directory, serves media and (later embedded) the frontend, validates questions. No database, no user management.
- **Binding:** `127.0.0.1` only. No authentication needed, and nobody on the Wi-Fi can write.
- **Frontend:** Svelte 5 (runes), TypeScript, Vite. Own base components (button, dialog, form field, table, ...) with plain CSS.
- **Repository layer:** The frontend talks only to an interface for questions, media, events, and settings. Behind it: the REST API now, IndexedDB later (PWA). Admin availability is determined by feature detection (is a backend running?).
- **Two modes, one codebase:**
  - *Server mode (default):* local Go server, full admin.
  - *Static mode (later, PWA):* no server. Questions as static YAML/JSON, progress and imported questions in IndexedDB, admin limited to import/export.
- **Relative paths.** No assumptions about hosting.
- **Build target (later):** one static binary per platform (Windows, macOS, Linux) with embedded frontend (`go:embed`), `CGO_ENABLED=0`. Starts on double-click, opens the browser on `127.0.0.1`, needs no configuration. Distribution to others is a later feature, but the groundwork is laid now. Development uses a dev server (Vite proxy).
- **Offline:** no CDN resources, no external scripts, fonts, or telemetry.

### PWA behavior (background for later decisions)
Service workers run only on `localhost` or HTTPS. On a phone, questions and progress live in IndexedDB. File import/export is the exchange path. iOS may evict data of rarely used web apps, so regular export serves as backup.

## 5. Configuration

Applies to data directory, port, and other startup options. Priority (highest first):

1. CLI parameter (for example `--data ./mydata`, `--port`)
2. Environment variable (for example `JLPT_DATA_DIR`, `JLPT_PORT`)
3. Settings file next to the binary (`config.yaml`)
4. Default (data directory `./data` next to the binary)

At startup the server prints which value came from which source.

**Two kinds of settings (decided in milestones 1 and 4):**
- *Startup configuration* (data directory, port): `config.yaml` next to the binary. Must live outside the data directory because it determines that directory.
- *User preferences* (UI language, theme, furigana on/off, audio playback limit, defaults for sprint and mini exam): `settings.yaml` in the data directory, so they get backed up. In static mode they live in browser storage.
- A broken `settings.yaml` never blocks the app: defaults apply, the problem is shown, and the file is overwritten only after explicit confirmation.

## 6. Data directory

```
data/
  sets/          one YAML file per set, freely named
  media/         images and audio, referenced by relative file name
  exams/         one YAML file per full exam structure (decided in milestone 7)
  verbs/         one YAML file per verb list for the conjugation drill (decided in milestone 8)
  adjectives/    one YAML file per adjective list for the conjugation drill (decided in milestone 9)
  progress/
    events.jsonl append-only
  backups/       automatic backups (for example before reset)
  settings.yaml  user preferences
```

- One YAML file per **set**. Level, type, and `default_language` are fields inside the file. A set may be mixed. Example set name: "Course-Week-3".
- **Reload** via button in the admin UI. No file watcher.
- **Faulty files (hand-edited):** valid questions still load, nothing is changed or deleted. Errors (file, line, reason) show prominently **in the UI**, not only in the backend console.
- The data directory survives binary updates.
- Tests and scripts never touch the user's real data directory.

## 7. Question model (overview; details in `question-format.md`)

- **Sections/types:** listening, reading, grammar, vocabulary.
- **Answer formats:** multiple choice (JLPT style: 4 options, one correct) and **word ordering** (tokens in `tokens`, the full sentence is constructed in the correct order; multiple valid orders allowed as alternative solutions). The UI first handles ordering by tap/keyboard. Drag and drop comes later without changing the data format.
- Word ordering is an answer format (`format: ordering`) inside one of the four sections (typically grammar). Aggregation "by section" stays at four sections. Decided in milestone 2.
- **Option order:** shuffled by default. `shuffle: false` turns it off per question. For listening the default is `false`, because options are named in the audio (A, B, C, D).
- **Groups:** A group has shared text, image, and/or audio and contains several questions. Single questions are questions without a group. Selection always draws a group completely and may exceed the requested question count.
- **Fields:** `explanation` (per language), `tags`, `reference` (rendered as a link if it starts with `http://` or `https://`, otherwise as text), optional transcript for audio, optional alt text for images.
- **Content languages:** The set has `default_language`. Explanations (and possibly references) map language code to text. Display: UI language, else the set's default language, else the first available. The validator reports unknown language codes. The admin UI can filter by language and show missing translations.
- **Language codes:** ISO 639-1 (`ja`, `de`, `en`). **Not `jp`.**
- **Stable IDs:** Every question and group has a unique ID that never changes. On import, the ID decides whether a question is new or updates an existing one.
- **ID format:** random UUIDv4 in base62 (22 characters), generated by the app, never invented by hand. Random IDs prevent collisions when participants exchange sets. The validator accepts any string matching `^[A-Za-z0-9][A-Za-z0-9-]{2,63}$`.
- **Set identity:** a set is identified by its file name. The file system guarantees uniqueness.
- **Validation** against a documented schema, server-side, reporting file/line/reason.

## 8. Furigana

- Notation in all texts: `漢字[かんじ]`. The app converts it to `<ruby>` tags.
- Applies everywhere: question text, answer options, explanations, ordering tokens, transcripts.
- With mixed okurigana the reading attaches to the kanji only: `食[た]べる`.
- Global toggle (on/off), setting persisted. Per-session or per-question choice comes later without changing the data format.
- One central parser, covered by Vitest tests.

## 9. Admin UI

- Section of the web app, uses the REST API. Server mode only.
- **CRUD** for sets, groups, questions. Deleting asks for confirmation. A deleted set file is moved to `backups/` (decided in milestone 4).
- **Media upload** per question and per group. Server stores the file in `media/` and records the name. Format and size checked server-side, file names sanitized.
- Formats: audio MP3 and OGG, images common web formats (PNG, JPEG, WebP; SVG with caution). No M4A.
- List of **orphaned media** (used by no question). They can be deleted after confirmation (decided in milestone 4).
- **Export:** ZIP (YAML plus `media/`) as main format, plus a single YAML file without media.
- **Import:** checks that all referenced media are included. On name collisions with differing content it asks, never overwrites silently. Shows all errors (file, line, reason) and asks whether to import only the valid items or abort. Matching by ID.
- "Reload" button (see section 6), display of load errors.
- Write endpoints reject cross-site requests (other websites open in the browser) and requests with a foreign `Host` (DNS rebinding).

## 10. Learning modes

Development order: **drill/sprint, tracking, mini exam, full exam.**

| Mode | Duration (guide) | Length | Feedback | Time limit | Audio |
|---|---|---|---|---|---|
| Drill/sprint (by type) | about 5 min | fixed, configurable question count | immediate or at end, **flag per session** | none | unlimited |
| Mini exam | about 15 min | count per section, configurable | at end only: first aggregated by section, then detail on request | none | max 2x per audio file (limit in settings) |
| Full exam | original JLPT | structure from an exam file | at end | **hard**, per part | per exam file, default 1x |

- **Selection:** purely random. Repeats only once all matching questions have been seen. "Seen" is derived from stored events, so logging runs from the first drill. `unanswered` does not count as seen.
- **Groups** are always drawn completely.
- **Mini exam composition** (decided in milestone 6): a count per section, adjustable at start. Vocabulary and grammar count questions; reading and listening count units (a group, or a single question with its own material). Standard: 8 vocabulary, 8 grammar, 1 reading, 3 listening (about 15 min).
- **Mini exam section order:** sections follow each other in a chosen order, shuffled within each section. Standard is the JLPT order: vocabulary, grammar, reading, listening.
- **Mini exam setup is remembered:** the counts and order of the last start are stored in `settings.yaml` and preset next time. One stored value, no separate default. "Reset to standard" restores the standard counts and order.
- **Not enough material:** the exam uses what is available and shows what was missing. Start is disabled only when nothing is available.
- **Audio limit:** counted per audio file (group or question) within a session. A play starts from the beginning; pause and resume stay within the same play.
- **Full exam structure** (decided in milestone 7): one YAML file per exam in `exams/` (format: `exam-format.md`). It defines parts (the JLPT test sections) with a time limit and a question count per section, the scoring sections with maximum and pass mark, the overall pass mark, and the audio limit (default 1). Counts are per section only, not per JLPT question type. Hand-editable, reloaded with the Reload button, errors shown like set errors.
- **Full exam parts** run one after another, each with a hard time limit and a visible countdown. Within a part, going back is allowed; earlier parts are closed. When the time runs out, the part ends automatically; answers given so far count, open questions become `unanswered`. Between parts there is a pause without time limit; the next part starts on confirmation. Too little material: a warning, start still possible.
- **Full exam interruption:** the running exam is kept in browser storage after every change. After a reload or a closed browser, the app offers to continue or to evaluate. Time runs against the wall clock: a part whose deadline passed in the meantime counts as ended at its deadline.
- **Full exam result:** by section (as the mini exam), plus estimated points per scoring section (share correct × maximum), pass marks, and an estimated pass or fail. Labelled as a simulation: the real JLPT uses scaled scores.
- **Going back and changing answers:** allowed (full exam: within the current part).
- **Abort:** the app asks whether to evaluate or discard. Unanswered questions are not counted.
- **Regular finish with open questions:** warning ("3 questions open"). Finishing anyway stores them as `unanswered`.
- **Audio counter** is visible ("1 play left").

### Conjugation drill (decided in milestones 8 and 9)

- **Content:** verb lists in `verbs/` (format: `verb-format.md`): dictionary form with furigana, class (`ichidan`, `godan`, `suru`, `kuru`), level, meaning per language. Adjective lists in `adjectives/` (format: `adjective-format.md`), the same shape with class `i` or `na`. IDs are unique across both. Rules for forms and exceptions are code (frontend, so static mode needs no server). Word level and form level are independent.
- **Setup:** verbs and adjectives each have their own levels and forms; one drill can mix both. Adjectives are off by default. Verbs include the negative て-form 〜なくて (milestone 9).
- **Setup page** (milestone 10): starting is the main action, so switches per kind, the question count, and Start come first; levels, forms, and feedback sit below in collapsible sections, closed by default, each with a one-line summary. The switch state is stored (`settings.yaml`: `conjugation.verbs.enabled`, `conjugation.adjectives.enabled`); a kind switched off keeps its levels and forms. A kind without lists is shown switched off with "No word lists found." Start names the reason when it is disabled.
- **Run:** the app shows a verb or adjective and a target form; the user types the form. Feedback immediate or at end (flag per session, as the sprint). No time limit, no audio.
- **Hint:** the form's ending pattern (〜させられる) stays hidden while answering, since it gives the answer away. A button shows it on request; the event records that. After answering, the pattern always shows.
- **Accepted answers:** the kanji spelling or full kana. Katakana is read as hiragana. ASCII input is converted from romaji to hiragana while typing; IME input passes unchanged. Godan causative-passive accepts the long and short form. The potential without ら (食べれる) counts as wrong, with a hint. Adjectives: じゃ and では both count, so do 〜ないです and 〜ありません; the polite past 〜いでした (高いでした) counts as wrong, with a hint.
- **Selection:** pairs of word and form, least seen first, at random.
- No admin UI for verb or adjective lists yet: hand-edited, reloaded with the Reload button, errors shown like set errors.

## 11. Result per question

| Value | Meaning | Scoring |
|---|---|---|
| `correct` | answered correctly | counts as correct |
| `wrong` | answered incorrectly | counts as wrong |
| `unknown` | user deliberately chose "I don't know" | counts like `wrong` for rate/score, reported separately |
| `unanswered` | skipped or aborted | not counted |

- "I don't know" is a **separate button**. It is never part of the options in the question file, never shuffled, and applies to listening and ordering too.
- Evaluation reports them separately ("12 correct, 5 wrong, 3 unknown"). `unknown` means a knowledge gap, `wrong` more likely confusion or uncertainty.
- Correct answer and explanation are shown after `unknown` too.
- The real JLPT has no penalty for guessing, so there is none here.
- **Exception, estimated full exam points** (decided in milestone 7): `unanswered` counts as 0 points, like in the real test; the share is taken over all drawn questions of the scoring section. Otherwise skipping would raise the estimate. Statistics still ignore `unanswered`.

## 12. Tracking

- **Storage:** `progress/events.jsonl`, append-only, one JSON line per event, with a schema version field in every line.
- **Event fields (decided in milestone 3):** schema version, timestamp, session ID, mode (`sprint`, `mini_exam`, `full_exam`, `conjugation`), feedback mode (exams always have `end`), question ID, group ID, set, section, format, result, response time, chosen option(s) or token order, display order. The chosen option matters for spotting confused distractors. Set and section are copied into the event so orphaned events stay evaluable. Exact schema: `developers.md`.
- **Writing:** one batch per session, at its end. Discarding an aborted session writes nothing.
- **Robustness:** Corrupt lines are skipped and reported in the admin area.
- **Orphaned events** (question deleted or replaced) stay unchanged. Evaluation lists them as "question no longer exists" or ignores them. Nothing is silently deleted.
- **Metrics are always computed from raw events**, never stored. The evaluation can change later without data loss.
- **Display:**
  - Main metric per type: sliding window over the **last 50 answers** (configurable) instead of the overall average. Overall value only as side info.
  - Per-question state: *new*, *shaky*, *solid*. `unknown` sets *new*, `wrong` sets *shaky*, several correct answers in a row improve the state regardless of earlier misses.
  - Weekly trend.
  - Rate only from about 10 answers, before that "not enough data yet".
  - Modes can be evaluated separately (time pressure and feedback differ).
  - **Conjugation** (decided in milestone 8): events with mode `conjugation` carry the verb or adjective ID as question, its list as set, section `conjugation`, format `typed`, plus `form`, `typed` (the normalized input), and `hint` (true when the pattern was shown before answering; recorded only, statistics don't use it yet). Adjective form keys start with `adj_` (milestone 9), so no field for the kind is needed. They are kept out of the four section statistics and shown in their own block: rate per form, weakest forms and words.
- **Export** of progress as a file. **Reset** only with confirmation and an automatic timestamped backup in `backups/`.
- Possible later alternative: exponentially weighted average (smoother than a hard window, harder to explain).

## 13. Interaction and presentation

### Language
- UI language is **switchable**. Texts live in separate resource files per language (for example `en.json`, `de.json`). **Default and fallback language is English.** German is the second UI language. Missing keys fall back to English. The choice is persisted.
- Documentation and code are in English.

### Keyboard (all sessions, active only when no input field has focus)
| Function | Key |
|---|---|
| Choose option | `1` to `4` |
| "I don't know" | `0` |
| Previous / next question | `←` / `→` |
| Confirm / continue | `Enter` |
| Play audio | `Space` (play/pause) or `R` (from start) |
| Ordering: pick token | number keys `1` to `8`, undo with `Backspace` (arrows stay previous/next) |
| End session | `Esc` (with confirmation) |

**Typed answers** (conjugation drill): the answer field keeps focus, so the keys above are off. In the field, `Enter` checks and then continues; `Enter` on an empty field means "I don't know"; `Esc` ends the session (with confirmation).

Shortcuts are visible on the buttons. The furigana toggle and settings may stay mouse/touch. Visible focus and sensible ARIA roles everywhere.

### Presentation
- CSS variables for colors, spacing, typography. **Dark mode from the start** (system setting plus manual toggle).
- Responsive layout (phone use via PWA later).
- Font **Klee One** (kyokashotai style, SIL Open Font License), embedded in full as WOFF2, license text in the repository. System font as fallback. Weights: Regular and SemiBold.
- Japanese text carries `lang="ja"`.

## 14. Quality and process

- **Milestones** (each with own plan, tests, commit; documents in `docs/milestones/`):
  1. Scaffold (Go server, Svelte frontend, settings, data directory)
  2. Question format, validation, loading
  3. Drill/sprint with event logging
  4. Admin UI (CRUD, media, import, export)
  5. Tracking
  6. Mini exam
  7. Full exam
  8. PWA and binary build
- **Tests:** Go unit tests (validation, import/export, event storage, configuration) and Vitest (furigana parser, question selection, statistics, i18n) are mandatory. Question selection runs in the frontend so static mode (PWA, no server) needs no second implementation (decided in milestone 3). Playwright (end to end) from milestone 6.
- **Sample data:** Claude Code ships a minimal set (2–3 questions per type, one group, one audio piece with placeholder file). It doubles as format documentation.
- **Standard task per milestone:** "Read CLAUDE.md, docs/SPEC.md and docs/milestones/NN-....md. Create a plan and wait for my approval."
- Status (open / in progress / done) sits at the top of each milestone document. The agent ticks criteria and commits the file with the work.
- Later milestones are sketches only. Details are worked out when the milestone starts.

## 15. Documentation

- `README.md`: central entry point, links `docs/users.md` and `docs/developers.md`.
- `docs/developers.md`: code structure, development, builds. Links `docs/question-format.md`.
- `docs/users.md`: user documentation.
- `docs/question-format.md`: single source for the question format. Also serves as instruction when Claude generates questions for this format.
- `docs/exam-format.md`: single source for the full exam structure format.
- `docs/SPEC.md`: this file.
- License texts (for example Klee One, OFL) in the repository.
- All documentation is in English. Style rules are in `CLAUDE.md`.

## 16. Deferred (do not implement now)

- Full exam (milestone 7), PWA and binary build (milestone 11), distribution of the binary to others.
- Editing, exporting, and importing verb and adjective lists in the app.
- Drag and drop for word ordering.
- Furigana choice per session or question.
- Spaced repetition based on per-question state.
- Selection weighted by per-question state.
- Multiple profiles.
- UI languages beyond English and German.
