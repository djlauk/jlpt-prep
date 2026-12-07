# Developer guide

How the code is built and organized. Decisions and their reasons: [`SPEC.md`](SPEC.md). Question format: [`question-format.md`](question-format.md).

For working with Claude Code, use this placeholder snippet:

> Read CLAUDE.md, docs/SPEC.md and docs/milestones/NN-{milestone}.md. Create a plan and wait for my approval.

## Requirements

- Go (current stable, see `go.mod`)
- Node.js 24+ and npm
- Chromium for Playwright: downloaded once by `go tool task e2e` (or `check`) into the shared cache `%LOCALAPPDATA%\ms-playwright`.

All commands run from the repository root and work in PowerShell.

## Tasks

Builds and checks run through [Task](https://taskfile.dev). It is pinned in `go.mod` as a Go tool, so there's nothing to install: `go tool task <name>`. Tasks are defined in `Taskfile.yml`; Task runs them in its own POSIX shell, so they behave the same on Windows, macOS, and Linux.

| Task | Does |
|---|---|
| `go tool task setup` | Install frontend dependencies (`npm --prefix web install`). |
| `go tool task build` | Build the frontend, then the binary `jlpt` (`jlpt.exe` on Windows). |
| `go tool task build VERSION=0.1.0` | Same, with a version string. |
| `go tool task run` | Build and start the binary. Arguments after `--`: `go tool task run -- --port 4800`. |
| `go tool task dev` | Backend and Vite in parallel (see [Dev start](#dev-start)). |
| `go tool task check` | All checks: Go vet and tests, typecheck, lint, frontend tests, end-to-end tests. |
| `go tool task check:go` / `check:web` / `e2e` | One part of the checks. |
| `go tool task web:build` | Frontend build only. |
| `go tool task newid -- -n 10` | Print new question IDs. |
| `go tool task audio` | Generate missing listening audio with VOICEVOX (see [Listening audio with VOICEVOX](#listening-audio-with-voicevox)). |
| `go tool task --list` | List all tasks. |

- Go embeds the frontend build (`internal/webui/dist/`, not committed). Every task that runs Go builds the frontend first. Without it Go fails with `pattern dist: no matching files found`.
- `npm install` and the frontend build are skipped when their inputs are unchanged. Task keeps checksums in `.task/` (gitignored). Force a run with `--force`.
- Output of parallel tasks is prefixed with the task name, e.g. `[dev:api]`, `[check:web]`.
- Update Task: `go get -tool github.com/go-task/task/v3/cmd/task@latest`.

`go tool task check` must pass before every commit.

### Plain commands

What the tasks run, if you need a single step:

| Step | Command |
|---|---|
| Frontend build | `npm --prefix web run build` |
| Typecheck (svelte-check) | `npm --prefix web run check` |
| Lint (ESLint) | `npm --prefix web run lint` |
| Frontend tests (Vitest) | `npm --prefix web run test` |
| End-to-end tests (Playwright; build the frontend first) | `npm --prefix web run e2e` |
| Go vet | `go vet ./...` |
| Go tests | `go test ./...` |
| Binary | `go build ./cmd/jlpt` |
| Binary with version | `go build -ldflags "-X main.version=0.1.0" ./cmd/jlpt` |
| New question IDs | `go run ./cmd/jlpt newid -n 10` |

Build the frontend before any Go command.

### Windows Smart App Control

Smart App Control blocks `go tool task` ("An Application Control policy has blocked this file"): Go builds `task.exe` into its cache, unsigned and unknown to Windows. There is no exception for a single file. Either turn Smart App Control off, or skip Task and use the plain commands above. Dev start without Task, two PowerShell windows in the repository root:

```powershell
# Window 1: backend (go:embed needs a frontend build once)
npm --prefix web run build
go run ./cmd/jlpt --data ./data
```

```powershell
# Window 2: Vite with hot reload
cd web
node node_modules/vite/bin/vite.js
```

Pre-commit gate without Task: frontend build, `go vet ./...`, `go test ./...`, then `npm --prefix web run check`, `lint`, `test`, and `e2e`.

## Dev start

```powershell
go tool task dev
```

Starts the backend on `127.0.0.1:4747` (`go run ./cmd/jlpt --data …`, see [Your own data](#your-own-data)) and Vite with hot reload on `127.0.0.1:5173` in parallel. Open `http://127.0.0.1:5173/`. Vite proxies `/api` to the backend. `Ctrl+C` stops both. Other backend port: set `$env:JLPT_PORT = "4800"` first; both pick it up.

Go changes need a restart; frontend changes reload live.

On Windows, Task reports `exit status 1` for `dev:api` after Ctrl+C. Harmless: the server has already shut down (log line `stopped`).

The Go server also works without Vite: `go tool task run` serves the embedded frontend on `http://127.0.0.1:4747/`.

### Your own data

The repository's `data/` holds the shipped samples. Keep your real questions and progress outside the repository, e.g. in `D:\jlpt-data`:

```powershell
[Environment]::SetEnvironmentVariable('JLPT_DATA_DIR', 'D:\jlpt-data', 'User')
```

Open a new terminal afterwards. The variable covers all ways to start:

- `go tool task dev`: `go run` builds the binary in a temp folder, so `config.yaml` and the default (both next to the binary) don't apply. The task passes `--data "${JLPT_DATA_DIR:-./data}"`: your directory if set, else the samples.
- `go tool task run` and `.\jlpt.exe`: read `JLPT_DATA_DIR` too. Alternative: a `config.yaml` next to `jlpt.exe` with `data_dir: D:\jlpt-data` (gitignored).

Without the variable, everything runs on `./data`. As a safety net, `.gitignore` ignores everything there except the samples (`sets/sample-n4.yaml`, the two sample media files, `exams/n4.yaml`, `verbs/sample-verbs.yaml`, `adjectives/sample-adjectives.yaml`), plus `progress/`, `backups/`, `settings.yaml`, and `voices.yaml`. Tests never use `./data` directly: they copy the samples into a temporary directory.

### Listening audio with VOICEVOX

`tools/voicevox` turns the transcripts of listening questions into audio. A development tool, not part of the app: it needs the [VOICEVOX](https://voicevox.hiroshiba.jp/) app (its engine on `127.0.0.1:50021`) and `ffmpeg` on the PATH (Windows: `winget install --id Gyan.FFmpeg -e`).

1. Copy `tools/voicevox/voices.example.yaml` to `<data>/voices.yaml`. It maps transcript labels to voices and sets speed and pauses.
2. Start VOICEVOX.
3. `go tool task audio -- --dry-run` shows each line with its voice. Then `go tool task audio`.

- **Transcript:** one line per utterance. `女：…` / `男の人:…` (a label from `voices.yaml`, full-width or ASCII colon) is that speaker; every other line is the narrator's.
- **Pauses:** longer where the narrator starts or ends, shorter between dialogue speakers, plus silence at the end. Set in `voices.yaml`.
- **Chime:** a two-tone chime (`chime: [D5, B4]`, note names) before the first line, followed by the narrator pause. `chime: []` turns it off.
- **Questions:** VOICEVOX raises the pitch only before "？". With `rising_questions: true` (default) the tool sends "か。" as "か？"; the transcript stays as written.
- The run lists the voice and style each speaker resolves to.
- **Output:** `media/<audio.file>` as MP3 or OGG (by extension). Existing files are kept; `--force` regenerates, `--only <id or file>` limits the run.
- **Furigana:** removed by default, so VOICEVOX reads the kanji with its own dictionary and accents. `--readings` sends the furigana readings instead, for words VOICEVOX misreads.
- **Credits:** most voices require `VOICEVOX:Name`. The tool warns when a question's `reference` lacks it.
- Other flags: `go run ./tools/voicevox -h`.

**Fixing a single clip** (wrong reading, accent, or wording):

1. Find the question's `id` in its set file.
2. Fix the cause: edit the transcript, or add furigana to the misread word and use `--readings`. For pauses, speed, or voices, edit `voices.yaml`.
3. Close any player that has the file open; Windows can't replace an open file.
4. `go tool task audio -- --only <id> --force` (add `--readings` if needed).
5. Listen again. In the app, click **Reload** on **Question sets**.

## Configuration

Priority, highest first. Each value is resolved on its own; the startup log names its source.

| Value | CLI | Environment | `config.yaml` key | Default |
|---|---|---|---|---|
| Data directory | `--data` | `JLPT_DATA_DIR` | `data_dir` | `data` next to the binary |
| Port | `--port` | `JLPT_PORT` | `port` | `4747` |

- `config.yaml` lives next to the binary. Unknown keys are an error.
- Relative paths: CLI and env resolve against the working directory; `config.yaml` and the default against the binary's folder.
- Empty environment variables count as unset.

Missing data directories (`sets/`, `media/`, `exams/`, `verbs/`, `adjectives/`, `progress/`, `backups/`) are created at startup. Startup fails with a clear message if the directory is not writable.

## Structure

```
cmd/jlpt/              entry point: config, data dir, server, signals
internal/config/       config resolution (CLI > env > file > default)
internal/content/      set, exam, verb, and adjective list parsers, validators, loaders, IDs (formats: question-format.md, exam-format.md, verb-format.md, adjective-format.md)
  testdata/broken/     deliberately broken sets for loader tests
internal/datadir/      data directory layout, write check
internal/editor/       admin writes: set files via YAML nodes, media upload and delete, export, import
internal/events/       progress/events.jsonl: append, read, validation
internal/fsutil/       atomic file writes (temp file, then rename)
internal/settings/     settings.yaml: user preferences, validation
internal/server/       HTTP server, REST API, static frontend
internal/webui/        go:embed of the frontend build (dist/ is generated)
tools/voicevox/        dev tool: listening audio from transcripts via VOICEVOX and ffmpeg
web/                   frontend (Svelte 5, TypeScript, Vite)
  go.mod               marker: keeps web/ (node_modules has .go files) out of ./...
  public/              copied as-is into the build (favicon.svg)
  src/main.ts          bootstrap: repository, settings, mount
  src/App.svelte       app root: settings, theme, language
  src/pages/           pages (Home, Sprint, Conjugation, MiniExam, FullExam, Progress, Library, Settings)
  src/pages/sprint/    sprint setup, result, and flow state
  src/pages/conjugation/ conjugation drill setup, run, answer reveal, result, flow state
  src/pages/mini-exam/ mini exam setup, result, flow state, composition editor (also on Settings)
  src/pages/full-exam/ full exam setup, run (clock, pause), result, state with the draft
  src/pages/admin/     admin views below #/library (set page, item page)
  src/lib/components/  base components (Button, Select, Checkbox, Field, TextField, TextArea, Table, FileInput, Dialog, AudioPlayer, Kbd, AppShell, switchers)
  src/lib/admin/       admin form model (pure, Vitest), form parts, media upload, export and import
  src/lib/furigana/    central furigana parser (parse.ts) and Furigana.svelte
  src/lib/conjugation/ verb and adjective forms, conjugation rules, answer check, romaji input, drill selection and state (pure, Vitest)
  src/lib/router/      hash router (#/, #/sprint, #/conjugation, #/mini-exam, #/full-exam, #/progress, #/library, #/settings; parameters after the route)
  src/lib/session/     session logic: selection, shuffling, answers, events, audio limit, flow (pure, Vitest)
  src/lib/stats/       progress calculations from raw events (pure, Vitest), section card, conjugation card, trend chart
  src/lib/sprint/      run view for all modes (SessionRun), question views, review list, key bindings
  src/lib/i18n/        UI texts (locales/*.json) and lookup with English fallback
  src/lib/repository/  data access interface + REST implementation
  src/lib/theme/       theme preference (system/light/dark)
  src/styles/          tokens.css (CSS variables), base.css, fonts.css
  src/assets/fonts/    Klee One WOFF2 + OFL license
  e2e/                 Playwright tests and their global setup (server with a temp data directory)
  playwright.config.ts Playwright configuration
data/                  sample data: sets/sample-n4.yaml, media/ (silent placeholder MP3, SVG map), exams/n4.yaml, verbs/sample-verbs.yaml, adjectives/sample-adjectives.yaml
docs/                  SPEC, milestones, guides
```

## Conventions

### Backend

- Binds to `127.0.0.1` only (`server.Host`). Never change this.
- Browser attacks (`internal/server/guard.go`), checked for every request:
  - `Host` must be `127.0.0.1`, `localhost`, or `[::1]` (any port), else 421. Blocks DNS rebinding.
  - Unsafe methods (`POST`, `PUT`, `DELETE`, ...) from another site are rejected with 403 (`http.CrossOriginProtection`: `Sec-Fetch-Site`, `Origin`). Requests without these headers (curl, scripts) pass.
  - Tests build requests with `newRequest` (loopback `Host`); plain `httptest.NewRequest` uses `example.com` and gets 421.
- API under `/api/`. JSON responses, `Cache-Control: no-store`. Unknown API paths return 404 JSON.
- Endpoints:
  - `GET /api/health`: `{"status":"ok"}`.
  - `GET /api/info`: `version`, `dataDir`, `mode`.
  - `GET /api/sets`: set summaries, load `problems` (`file`, `line`, `message`), `loadedAt`.
  - `GET /api/sets/{id}`: one full set. `id` is the file name.
  - `POST /api/reload`: reads all sets, exams, and verb lists again; same response as `GET /api/sets`.
  - `GET /api/verbs`: `{lists, problems, loadedAt}`. Each list: `id` (file name), `title`, `level`, `defaultLanguage`, `verbs`.
  - `GET /api/adjectives`: the same for adjective lists; each list has `adjectives`, each entry `adjective` instead of `verb`.
  - `GET /api/media/{name}`: one file from `media/`. Range requests supported.
  - `GET /api/events`: `{events, problems}`. Valid events in file order; `problems` lists skipped lines (`file`, `line`, `message`).
  - `POST /api/events`: body `{"events": [...]}`, 1 to 1000 events, max 1 MiB. Requires `Content-Type: application/json`. All or nothing: one invalid event rejects the batch (400). Response `{"written": n}`.
  - `GET /api/settings`: `{settings, exists, problems}`. `exists` is false while there is no `settings.yaml`.
  - `PUT /api/settings`: body is the full settings object (`language`, `theme`, `furigana`, `sprintCount`, `statsWindow`, `miniExam` with `order`, `vocabulary`, `grammar`, `reading`, `listening`, `audioPlays`, `conjugation` with `verbs` and `adjectives` (each `enabled`, `levels`, `forms`), `count`, `feedback`). Requires `Content-Type: application/json`. Unknown or missing fields and invalid values: 400. If the file has problems: 409 with the current state, unless `?overwrite=true`. Response like `GET`.
  - Admin endpoints under `/api/admin/`: see [Admin API](#admin-api).
- Static files get explicit MIME types (`internal/server`), because the Windows registry can report wrong ones. Hashed files under `assets/` are cached for a year, everything else is revalidated.
- The frontend uses hash routing (`#/...`), so there is no `index.html` fallback for unknown paths.
- Logging: `log/slog` text format to stderr.

### Settings

`settings.yaml` in the data directory. Keys: `language` (`en`, `de`), `theme` (`system`, `light`, `dark`), `furigana` (`true`, `false`), `sprint_count` (1 to 50), `stats_window` (10 to 500, default 50), `mini_exam`, `audio_plays` (1 to 9, default 2), `conjugation`.

`mini_exam` is the last started composition (one stored value, no separate default):

```yaml
mini_exam:
  order: [vocabulary, grammar, reading, listening]   # every section once
  vocabulary: 8   # questions, 0 to 50
  grammar: 8      # questions, 0 to 50
  reading: 1      # units, 0 to 10
  listening: 3    # units, 0 to 10
```

Missing subfields keep their standard value; an invalid one is a problem and keeps it too. A total of 0 is a problem and falls back to the standard counts (order kept).

`conjugation` is the last started drill setup, handled the same way:

```yaml
conjugation:
  verbs:
    enabled: true           # switch on the setup page
    levels: [N5]            # N5 to N1
    forms: [masu, te, nai]  # verb form keys (verb-format.md)
  adjectives:
    enabled: false          # default
    levels: [N5]
    forms: [adj_polite, adj_negative]  # adjective form keys (adjective-format.md)
  count: 20                 # items, 1 to 50
  feedback: immediate       # or end
```

At least one kind must be enabled; an enabled kind needs at least one level and one form. If not, the whole `conjugation` setup falls back to the standard one. A disabled kind keeps its levels and forms (they may be empty), so switching it back on restores them. Missing fields of a kind keep their standard values. The flat keys of milestone 9 (`levels`, `forms`, `adjective_levels`, `adjective_forms` directly under `conjugation`) are unknown fields now.

- Missing file or missing keys: defaults. Invalid values and unknown keys are problems; that field uses its default, the others still apply.
- A file with problems is never overwritten without `?overwrite=true`.
- Written atomically by the app. Comments are not kept.
- Allowed values exist twice: `internal/settings` and the frontend (`LOCALES`, `THEME_PREFERENCES`, `SPRINT_COUNT_MIN/MAX`, `STATS_WINDOW_MIN/MAX`, `MINI_EXAM_LIMITS`, `standardMiniExam`, `AUDIO_PLAYS_MIN/MAX`, `CONJUGATION_COUNT_MAX`, `standardConjugation`). Keep both in sync.

### Admin API

Changes sets and media (`internal/editor`). Server mode only.

| Endpoint | Does |
|---|---|
| `GET /api/admin/sets/{set}` | One set file as written (no defaults): `revision`, `editable`, `header`, `questions`, `groups` (each item: `id`, `line`, `data`, `editable`, `problems`), all `problems`. |
| `POST /api/admin/sets` | New set: `{"name": "week-3.yaml", "header": {title, level, section?, default_language}}`. 201. |
| `PUT /api/admin/sets/{set}` | Header fields (`title`, `level`, `section`, `default_language`). Missing fields are removed. |
| `DELETE /api/admin/sets/{set}` | Moves the file to `backups/<UTC time>-deleted-<name>`. Response `{backup}`. |
| `POST /api/admin/sets/{set}/questions` | Appends a single question. Body: question fields without `id`. 201 `{set, id}`. |
| `POST /api/admin/sets/{set}/groups` | Appends a group with its `questions`, all without `id`. 201 `{set, id}`. |
| `POST /api/admin/sets/{set}/groups/{group}/questions` | Appends a question to a group. |
| `PUT /api/admin/sets/{set}/items/{id}` | Replaces a question's or group's fields (group: without `questions`). Missing fields are removed. |
| `DELETE /api/admin/sets/{set}/items/{id}` | Removes a question or a whole group. The last question of a group can't be removed. |
| `GET /api/admin/media` | `{files: [{name, kind, size, usedBy: [{set, id}]}], unscanned}`. Empty `usedBy`: orphaned. |
| `POST /api/admin/media` | `multipart/form-data`: `name`, `onConflict` (empty, `rename`, `replace`), then `file`. Response `{name, reused}`. |
| `DELETE /api/admin/media/{name}` | Deletes an orphaned file. |
| `GET /api/admin/export?set=a.yaml&set=b.yaml` | ZIP: `sets/<file>` (original bytes) and `media/<file>` for the media they use. With `format=yaml` (one set): the set file as it is. |
| `POST /api/admin/import` | `multipart/form-data` with `file` (ZIP or set file). Checks and stages the import; writes nothing. Response: preview with `token` (see below). |
| `POST /api/admin/import/{token}` | Applies a staged import: `{"validOnly": bool, "media": {"<file>": "keep-both" \| "replace" \| "skip"}}`. Response `{files, media, counts}`. |
| `DELETE /api/admin/import/{token}` | Drops a staged import. 204. |

- Bodies are JSON in the YAML field names of [`question-format.md`](question-format.md) (`default_language`, not camelCase). Key order is kept.
- Writes to an existing set need `If-Match: <revision>` (from the last response), else 428. A changed file gives 409.
- Write responses return the new set (`{set}`), so the client needs no second request.
- Errors: `{error, code}`. Codes: `bad-request` 400, `not-found` 404, `exists`, `revision`, `read-only`, `media-exists` (with `suggestion`), `stale` 409, `invalid` 422 (with `problems`), `too-large` 413, `revision-required` 428.

**Writing set files** (`internal/editor/yamlio.go`):

- The file is parsed into a `yaml.Node` tree. A change replaces only the nodes it changes: unchanged values keep their node (comments, quoting); new keys go in the order of `fieldOrder`. Then the whole file is encoded (2-space indent) and the blank lines yaml.v3 drops are restored between top-level items and before `questions:`/`groups:`. `TestRoundTripSampleIsByteIdentical` keeps the sample set unchanged by a round trip.
- New values: double-quoted strings, literal blocks (`|`) for multi-line text, flow lists (`[a, b]`) when short.
- Output uses LF line ends. Hand-made files with other indentation are normalized on their first edit.
- **Validation:** the new file runs through `content.ParseSet`. Rejected when the edited item (or the header) has any problem, or when the file has a problem it didn't have before (compared by message, since line numbers shift). Problems elsewhere in the file don't block.
- Not editable (`read-only`): files with a YAML syntax error, items without a valid or with a duplicate `id`. Fix those by hand.
- IDs come from `content.NewID`. Every write reloads the library.

**Media:** names must pass `content.ValidMediaName` (no renaming on the server; the UI suggests a clean name). Content must match the extension (magic bytes; SVG: well-formed, `<svg>` root, no scripts, event attributes, `javascript:` links, or entities). Limits: images 10 MiB, audio 50 MiB. Usage is scanned from the raw files, so broken items still count; while a set has a syntax error (`unscanned`), nothing can be deleted.

**Export and import** (`internal/editor/export.go`, `import.go`, `importfile.go`):

- Export refuses a set with a YAML syntax error (its media can't be found). Referenced media that are missing are left out; the load problems list them.
- Import file: a ZIP (detected by its first bytes) or one set file (named by the upload's base name). ZIP entries: only `sets/<set file>` and `media/<media name>`. An entry with `..`, `.`, an empty segment, an absolute path, `\`, `:`, or a control character rejects the whole file. Other entries (deeper paths, other folders, bad names, names differing only in case, too large, media whose content doesn't match) are left out and listed as problems. Limits: 500 MiB upload and 500 MiB unpacked, 10 000 entries, per-file limits as for uploads and set files. Standard library only (`archive/zip`).
- A local set file with a YAML syntax error blocks the import: its IDs are unknown.
- Each incoming file runs through `content.ParseSet`. Items with problems are skipped; a group only comes complete (all questions valid). Duplicate IDs inside the import: the first wins. Items with YAML aliases are skipped.
- Matching by ID across all local sets. Unknown: `new`, goes to the local set file of the same name (created from the incoming file if missing; only then is the header taken over). Known: replaced where it lives, `updated` or `unchanged` (compared as JSON of the node tree). A question can't become a group; a group question can't move out of its group.
- An item placed into a file with other `level`/`section` defaults gets its effective values written out, so its meaning doesn't change.
- A new set file whose items all come in unchanged is written byte for byte; otherwise it is re-encoded without the items that went elsewhere.
- Media: only files used by imported items. Same content: `unchanged`. Other content: `conflict`; apply needs a choice per file. `keep-both` saves under a free name (`-2`) and rewrites the imported items' references.
- Every changed set file is validated like an edit (no new problems). Problems found here go to `blocked`; while not empty, apply is refused.
- Staging: in memory, 30 minutes, at most 3 at a time. Apply rechecks a fingerprint of all local set and media files; any change gives 409 `stale` (check again). Skipped items need `validOnly: true`. Media are written first, then set files, each atomically, then one reload. Not a transaction across files.

### Question content

- Format and rules: [`question-format.md`](question-format.md). Change the format there first, then in `internal/content`.
- `content.ParseSet` walks `yaml.v3` nodes by hand: every value has a line number, and one bad field drops only its question or group. Validation happens while parsing.
- `content.Load` reads `sets/*.yaml` and `*.yml` in name order, checks media against `media/`, then drops duplicate IDs (first occurrence wins). It never writes.
- `content.Store` holds the current library behind a lock; `Reload` swaps it.
- JSON holds effective values: `section`, `level`, and `shuffle` already have defaults applied. Language maps keep source order.
- Validator messages are English. They quote YAML field names.
- Media: `content.ValidMediaName` (plain name, allowed extension) plus `os.Root` in the handler guard against path traversal. SVG gets a sandbox CSP and is shown via `<img>` only.
- Furigana: `web/src/lib/furigana/parse.ts` is the one parser for rendering. `internal/content/furigana.go` checks the same rules on load, for line-numbered errors. Keep both in sync.
- IDs: `content.NewID` (UUIDv4, base62, 22 characters), exposed as `jlpt newid`.

### Exam structures

- Format and rules: [`exam-format.md`](exam-format.md). The parser (`content/exam.go`) sits next to the set parser to share its YAML node helpers.
- `content.ParseExam` reports every problem with its line; any problem skips the whole file. `content.LoadExams` reads `exams/*.yaml` and `*.yml` in name order. `content.ExamStore` holds them; `POST /api/reload` reloads sets and exams.
- `GET /api/exams` returns `{exams, problems}`. Exam problems carry `File: "exams/<name>"` and also appear in `GET /api/sets` problems, so Question sets and Home show them.

### Verb and adjective lists and conjugation

- Format, forms, exceptions, accepted answers: [`verb-format.md`](verb-format.md), [`adjective-format.md`](adjective-format.md).
- Both list kinds share one parser (`content/words.go`); a `wordKind` holds what differs (YAML keys, classes, form keys, the class check). `content.ParseVerbList` and `ParseAdjectiveList` check each entry (furigana on every kanji, kana-only readings, ending fits the class); a bad entry is skipped, the rest load.
- `content.LoadWords` reads `verbs/` first, then `adjectives/` (`*.yaml`, `*.yml`); an ID seen before, in either kind, keeps its first use. `content.WordStore` holds both. Problems carry `File: "verbs/<name>"` or `"adjectives/<name>"` and also appear in `GET /api/sets` problems.
- Form keys exist three times per kind: `content.VerbForms` / `AdjectiveForms`, `VERB_FORM_KEYS` / `ADJECTIVE_FORM_KEYS` in `src/lib/conjugation/forms.ts`, and the forms tables in `verb-format.md` / `adjective-format.md`. Tests on both sides compare them with the tables. Adjective keys start with `adj_`, so events need no kind field.
- Conjugation runs in the frontend only (`conjugate.ts` for verbs, `adjective.ts` for adjectives), on furigana notation: each variant is a stem plus suffix; the kanji answer comes from `stripFurigana`, the kana answer from `furiganaReading`. Exceptions are code, not data.
- Answer check (`answer.ts`): NFKC, whitespace removed, katakana to hiragana, then compared with every accepted variant. Romaji (`romaji.ts`) converts the text before the caret while typing (not during IME composition) and everything on submit.
- `word.ts`: `DrillWord`, one shape for a verb or an adjective (`kind`, `id`, `text`, `class`, …); `conjugateWord` picks the rules by kind. Selection, run, and result use only this.
- Selection (`select.ts`): pairs of word and form, verbs and adjectives each with their own levels and forms, least seen first, shuffled. Seen = any conjugation event for the pair other than `unanswered`. "Before a noun" is never paired with an い-adjective.
- `Drill` (`drill.svelte.ts`) holds items, answers, and events; `DrillFlow` (`pages/conjugation/state.svelte.ts`) the phase, like `SessionFlow`.
- Setup page: `pages/conjugation/setup.ts` holds the rules without DOM (Vitest): a kind is drilled when switched on and it has lists; `startReason` gives the first reason Start is disabled, as an i18n key. `SetupSection.svelte` is a `<details>` with a summary line (a plain header without content); `KindBlock.svelte` fills one with a kind's levels and forms. A disabled kind's forms stay out of the pool but are stored.

### Events

`progress/events.jsonl`: one JSON object per line, one line per question per session. Written by `events.Log`.

```json
{"v":1,"ts":"2026-11-10T09:12:03.123Z","session":"5Fq3…","mode":"sprint","feedback":"immediate",
 "question":"7TW69YlowVgZao0ezJuC9v","group":null,"set":"sample-n4.yaml","section":"vocabulary",
 "format":"choice","result":"wrong","ms":8421,"chosen":[3],"order":[2,4,1,3]}
```

| Field | Meaning |
|---|---|
| `v` | Schema version, `1`. |
| `ts` | ISO 8601. Time of the last answer change; for `unanswered` the session end. |
| `session` | Random ID per session (same shape as question IDs). |
| `mode` | `sprint`, `mini_exam`, `full_exam`, or `conjugation`. |
| `feedback` | `immediate` or `end`. Exam modes (`mini_exam`, `full_exam`) always have `end`. |
| `question`, `group` | IDs. `group` is `null` for single questions. |
| `set`, `section`, `format` | Copied from the question, so orphaned events stay evaluable. |
| `result` | `correct`, `wrong`, `unknown`, `unanswered`. |
| `ms` | Time on screen until the last answer change, summed over visits. For `unanswered`: total time on screen. |
| `chosen` | 1-based indices into the original `options` (one entry) or `tokens` (the built order). `null` for `unknown` and `unanswered`. |
| `order` | Display order, 1-based indices into the original `options` or `tokens`. |
| `form` | Conjugation only: the form key. |
| `typed` | Conjugation only: the normalized answer, for `correct` and `wrong`. |
| `hint` | Conjugation only: `true` when the form's pattern was shown before answering; left out otherwise. |

**Conjugation events:** `question` is the verb or adjective ID, `set` its list file, `form` a verb form key or an `adj_` adjective form key, `section` `conjugation`, `format` `typed`, `group`, `chosen`, and `order` `null`. Other modes reject `form`, `typed`, and `hint`.

- **Append-only.** `Append` validates the whole batch, then writes it in one call with `fsync`. If the file doesn't end in `\n` (crash mid-write), it writes one first. The file is never rewritten.
- **Read** skips blank lines silently and reports corrupt ones (invalid JSON, unknown fields, failed validation) with line number. A UTF-8 BOM and CRLF line ends are tolerated.
- The server does not check answers against questions: questions may change or disappear later.
- **Writing:** one batch per session at its end (`Session.conclude`). Discarding an aborted session writes nothing.
- **Seen** (for selection) = any event with a result other than `unanswered`.
- **Export:** `GET /api/progress/export` sends the file byte for byte (`jlpt-progress-YYYYMMDD.jsonl`), corrupt lines included.
- **Reset:** `POST /api/progress/reset` with `{"confirm": true}` moves the file to `backups/<UTC time>-events.jsonl` (`-2`, `-3`, … within the same second) under the log's lock. Response `{backup}`, empty when there was no file. The only way the file ever leaves `progress/`; nothing is deleted.

### Progress

Computed in the frontend (`src/lib/stats/stats.ts`) from all events and the current sets, on every visit. Nothing is stored (SPEC §12). Rules:

- **Counted** answers: `correct`, `wrong`, `unknown`. `unanswered` never counts. `unknown` counts like `wrong` in a rate and is shown separately.
- Events are sorted by `ts` (ties keep file order). The mode and feedback filter applies to everything on the page.
- **Section value:** share correct of the last `stats_window` counted answers of the section. The all-time share is side information.
- **Minimum:** a rate needs 10 counted answers (`MIN_ANSWERS`), else "not enough data yet". Applies to section values, trend weeks, and tags.
- **Question state** from the question's counted answers: none or last `unknown`: new; last `wrong`: shaky; last `correct`: solid after 3 in a row (`SOLID_STREAK`), else shaky. Unanswered questions of the current sets count as new.
- **Trend:** the last 8 weeks, Monday 00:00 to Monday 00:00 in local time, per section.
- **Orphaned** answers (question no longer in any set) count for their section (the event carries it), but not for states, tags, or weak questions.
- **Weak tags:** a question's tags plus its group's; share correct of the tag's last `stats_window` answers; at least 10; lowest first, top 5.
- **Weak questions:** existing questions not solid but answered, latest first, top 10. "Picked instead": the wrong option chosen most often (choice questions; ties go to the most recent).
- Charts are inline SVG marked `aria-hidden`; each has a visually hidden table with the same values.
- **Conjugation** (`stats/conjugation.ts`): its own block; `listEvents` returns these events separately (`log.conjugation`), so section values never see them. Value over the last `stats_window` answers (verbs and adjectives together), per form in one table per kind, weakest forms (at least 10 answers, top 5; adjective forms marked), and words not solid (same rule as questions), with the forms missed last time.

### Frontend

- Svelte 5 runes only. TypeScript `strict`.
- **Data access only through the repository** (`src/lib/repository`). Components get it with `getRepository()` from context. ESLint forbids `fetch` everywhere else.
- `Repository.detectBackend()` is the feature detection for server mode.
- Pages: hash routing via `src/lib/router` (`#/`, `#/sprint`, `#/conjugation`, `#/mini-exam`, `#/full-exam`, `#/progress`, `#/library`, `#/settings`). Add a route in `ROUTES`, `App.svelte`, and the `AppShell` nav. Segments after the route are parameters (`router.params`, each URI-encoded; build links with `routeHref(route, ...params)`).
- Admin (`src/lib/admin`, `src/pages/admin`): `#/library/<set>` set page, `#/library/<set>/<id>` edit, `#/library/<set>/+question`, `#/library/<set>/+group`, `#/library/<set>/<group>/+question` (`view.ts`). Forms work on raw item data (YAML field names): `model.ts` converts to form state and back, leaving out empty fields. Validation stays on the server; the forms show its problems. Every write sends the last `revision`; on 409 the item page offers to load the latest file and save the form again. Form controls use the `.control` class from `base.css`. Export and import live on `#/library` (`ExchangePanel`); the preview logic is in `exchange.ts` (Vitest). Downloads go through `download.ts` (object URL), so components never build API URLs.
- Text with furigana: always render with `<Furigana text={...} />`, never `{@html}`. Without `show` it follows the global toggle (`furiganaPreference`, synced from settings in `App.svelte`).
- User settings (theme, language, furigana, sprint count, mini exam composition, audio plays) go through `getSettings()`/`saveSettings()`; `RestRepository` uses `api/settings` (`settings.yaml`). `App.svelte` holds them, applies changes at once, and saves in the background. A failed save keeps the change for the visit; `#/settings` explains it. The setup page saves the last used question count as the new default.
- Migration: milestones 1 to 3 kept settings in `localStorage` (`jlpt.settings`). `getSettings()` writes them to the server once if it has no `settings.yaml`, then removes the key. If the file exists, the key is just removed. If the write fails, the key stays and the next start tries again. `LocalSettingsStore` stays for static mode.
- Without a backend, `main.ts` starts with default settings.

### Sessions

- **Selection** (`session/select.ts`), in the frontend so static mode needs no second implementation. A unit is a group or a single question. Its seen count is the minimum over its questions. Units are drawn at random from the lowest seen count upward until the question count is reached; groups stay whole and may exceed it. No stored round state.
- **`Session`** (`session/session.svelte.ts`): items, answers, navigation, timing, events. Pages call its methods; they hold no answer logic. Option and token positions passed in are display positions (1-based); stored answers use original indices.
- **Display order:** options are shuffled when `shuffle` is true (false for listening by default). Ordering tokens are reshuffled until they don't form a correct order (up to 50 tries).
- **Immediate feedback:** an answer counts once confirmed (`locked`). **Feedback at end:** a given answer counts and can change until finish.
- **Flow** (`session/flow.svelte.ts`): `SessionFlow` holds a mode's phase (setup, run, result), ends the session, and saves its events. One instance per mode at module level (`pages/sprint/state.svelte.ts`, `pages/mini-exam/state.svelte.ts`), so leaving the page keeps the session. The clock stops while the page is not shown (`suspend`/`resume`).
- **Run view** (`sprint/SessionRun.svelte`) is shared by all modes: it gets the session and its flow. Sessions across sections show the current section. Exams have their own abort dialog texts. With a session window (full exam part) it shows, numbers, and visits only the window's items; `onfinish` ends the part instead of the session, and `bar` adds the part and clock.
- **Mini exam selection** (`selectExam` in `session/select.ts`): per section in the setup's order, `selectUnits` with that section's measure (`EXAM_COUNT_BY`: vocabulary and grammar in questions, reading and listening in units), then shuffled within the section. A section with too little material gives what it has; the setup shows "Only n available". Sections with 0 are left out. Setup and run load the pool through `session/pool.ts`.
- **Audio limit** (`session/audio.ts`, `Session.playsLeft`/`startPlay`): plays counted per audio owner (group or question ID) for the whole session, so going back keeps the count. A play starts with play from the beginning (start, after the end) or `R`; pause and resume are free. `AudioPlayer` asks `onplaystart` first and disables its buttons when no play is left. Unlimited when `audioPlays` is null (sprint) and after finishing (review).
- **Mini exam result** (`pages/mini-exam/MiniExamResult.svelte`): `Session.countsBySection()` as a table first; the review list (`sprint/ReviewList.svelte`, shared with the sprint) only after **Show answers**.
- **Full exam assembly** (`session/fullexam.ts`, `assembleExam`): per part and section in file order, `drawSection` (shared with the mini exam) counting questions, from the exam's level only. Groups stay whole. `examUnits` and `partSizes` turn the draws into one `Session`.
- **Session window** (`Session.window`, `setWindow`): only items in `[from, to)` can be visited and answered; an empty window locks all. Lifted after finishing (review).
- **`ExamRun`** (`session/exam.svelte.ts`): parts over one session. Phases `part`, `pause`, `done`. Each part gets a wall-clock deadline (epoch ms, `now` injected); `tick()` ends the part when it has passed. Ending a part locks it (empty window); the pause has no limit; `continue()` starts the next part. After the last part: `done`, then the page evaluates.
- **Draft:** `ExamRun.draft()` holds the exam, the part bounds, phase, deadline, and `Session.snapshot()` (items with their questions, so sets may change meanwhile). Stored through the repository (`getExamDraft`, `saveExamDraft`, `clearExamDraft`; `LocalDraftStore` in browser storage, key `jlpt.examDraft`). `ExamRun.restore` checks the shape and calls `tick()`, so a deadline that passed while away ends that part. `FullExamRun.svelte` saves after every change (an effect over answers, position, plays, phase), every 5 seconds for time on screen, and on `pagehide`/hidden. `beforeunload` warns while the exam runs. Evaluating or discarding clears the draft first and blocks late saves.
- **Full exam score** (`scoreExam`): per scoring section, `floor(correct / drawn × max)`; open questions count 0 points (SPEC section 11). Passed when the total and every section reach their pass marks.
- **Random numbers** are injected (`Rng`); tests use `seededRng`.

### Keyboard

- Bindings: SPEC section 13. Mapping in `sprint/keys.ts` (pure, tested); the run view listens on `window`.
- Shortcuts are off while a text field has focus, with Ctrl/Alt/Meta, and while a dialog is open.
- A button or link reached by keyboard (`:focus-visible`) keeps native `Enter`/`Space`. After a mouse click it still has focus but gets no special treatment, so `Enter` reaches the session (for example after clicking the furigana toggle). Answer buttons (`data-answer`) keep native `Space`, but `Enter` confirms. Mapping: `classifyFocus` (pure, tested).
- Focus moves to the question on every change, so `Enter` reaches the session after a mouse click elsewhere.
- Buttons show the key with `<Kbd>` (hidden from screen readers) and carry `aria-keyshortcuts`.
- Dialogs use native `<dialog>` (`Dialog.svelte`): focus trap, `Esc` cancels.
- **UI texts** live in `src/lib/i18n/locales/{en,de}.json` as flat keys. English is the reference and fallback. A test requires every catalog to have exactly the English keys. Use `i18n.t('key', { param })`. Translate in the template or in `$derived`, never into stored state: a status or error kept in `$state` is a `Message` (`message('key', params)`), shown with `i18n.m(msg)`, so it follows a language switch.
- **Styling:** plain CSS, component styles scoped in `.svelte` files. Use only variables from `tokens.css`. Dark mode: `data-theme` on `<html>` (`light`/`dark`); without it the system setting applies. The dark palette exists twice in `tokens.css` (manual and system); a test keeps both identical.
- Relative URLs everywhere (`api/info`, Vite `base: './'`). No assumptions about hosting.
- No external requests: no CDN, no external fonts.

## Checks

### Loopback only

`TestListenBindsLoopbackOnly` checks that the server binds to `127.0.0.1` and that it is not reachable via a non-loopback address of the machine. To check by hand while the server runs:

```powershell
Get-NetTCPConnection -LocalPort 4747 -State Listen | Select-Object LocalAddress, LocalPort
```

Expected: only `127.0.0.1`.

### No external requests

Open the app, then the browser dev tools, Network tab, reload. All requests go to `127.0.0.1`.

### End-to-end tests

Playwright in `web/e2e/`, Chromium only. `go tool task e2e` builds the frontend, installs Chromium if missing, and runs `playwright test`. Part of `go tool task check`.

- `e2e/global-setup.mjs` builds the binary into a temporary directory, copies `data/sets/sample-n4.yaml`, `data/media/`, and `data/exams/n4.yaml` there (only the shipped files, not your own sets or exams), and starts the server on `127.0.0.1:4797`. The teardown stops it and deletes the directory. The real `data/` is never touched.
- One server for all tests: `workers: 1`. Tests must not depend on each other's events or settings.
- The binary embeds the frontend, so build it first when running `npm --prefix web run e2e` directly.
- Port 4797 in use: setup fails with "e2e server exited during startup".
- Failures keep a trace in `web/test-results/` (gitignored): `npm --prefix web exec -- playwright show-trace <file>`.
- Tests: sprint and mini exam entirely by keyboard, no feedback during the exam, events with the right mode, audio limit, remembered composition and reset. Full exam by keyboard with `page.clock` (a part times out, the pause has no limit, earlier parts are locked) and continuing after a reload.

## Fonts

Klee One (Regular, SemiBold) is shipped in full as WOFF2, converted once from the official TTFs at [fontworks-fonts/Klee](https://github.com/fontworks-fonts/Klee). Only the `DSIG` table (digital signature, invalid after conversion) is dropped. License: `web/src/assets/fonts/OFL.txt`.

## Dependencies

- Go: `gopkg.in/yaml.v3`.
- Go tool (dev only, not in the binary): Task (`github.com/go-task/task/v3`). Its own dependencies appear as indirect entries in `go.mod`.
- Frontend (dev only): Svelte, Vite, `@sveltejs/vite-plugin-svelte`, TypeScript, svelte-check, Vitest, Playwright (`@playwright/test`), ESLint (`@eslint/js`, `typescript-eslint`, `eslint-plugin-svelte`, `globals`).
- TypeScript is pinned to 6.0.x: `typescript-eslint` and `svelte-check` don't support 7.x yet.

New dependencies only after agreement (see `CLAUDE.md`).
