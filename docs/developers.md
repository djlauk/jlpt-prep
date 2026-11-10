# Developer guide

How the code is built and organized. Decisions and their reasons: [`SPEC.md`](SPEC.md). Question format: [`question-format.md`](question-format.md).

For working with Claude Code, use this placeholder snippet:

> Read CLAUDE.md, docs/SPEC.md and docs/milestones/NN-{milestone}.md. Create a plan and wait for my approval.

## Requirements

- Go (current stable, see `go.mod`)
- Node.js 24+ and npm

All commands run from the repository root and work in PowerShell.

## Setup

```powershell
npm --prefix web install
npm --prefix web run build
```

Go embeds the frontend build (`internal/webui/dist/`). It is not committed, so **build the frontend before any Go command** (`go build`, `go vet`, `go test`). Without it Go fails with `pattern dist: no matching files found`.

## Commands

| Task | Command |
|---|---|
| Frontend build | `npm --prefix web run build` |
| Typecheck (svelte-check) | `npm --prefix web run check` |
| Lint (ESLint) | `npm --prefix web run lint` |
| Frontend tests (Vitest) | `npm --prefix web run test` |
| Go vet | `go vet ./...` |
| Go tests | `go test ./...` |
| Binary | `go build ./cmd/jlpt` |
| Binary with version | `go build -ldflags "-X main.version=0.1.0" ./cmd/jlpt` |
| New question IDs | `go run ./cmd/jlpt newid -n 10` |

Tests, typecheck, and lint must pass before every commit.

## Dev start

Two terminals:

```powershell
# Terminal 1: backend on 127.0.0.1:4747
go run ./cmd/jlpt --data ./data

# Terminal 2: Vite with hot reload on 127.0.0.1:5173
npm --prefix web run dev
```

Open `http://127.0.0.1:5173/`. Vite proxies `/api` to the backend. Other backend port: start both with `$env:JLPT_PORT = "4800"` set.

`go run` builds the binary in a temp folder, so the default data directory and `config.yaml` (both next to the binary) don't apply. Pass `--data` explicitly. `./data` is the repository's sample data directory; `progress/`, `backups/`, and `settings.yaml` in it are gitignored.

The Go server also works without `go run` and Vite: `npm --prefix web run build`, then `go build ./cmd/jlpt` and `.\jlpt.exe`.

## Configuration

Priority, highest first. Each value is resolved on its own; the startup log names its source.

| Value | CLI | Environment | `config.yaml` key | Default |
|---|---|---|---|---|
| Data directory | `--data` | `JLPT_DATA_DIR` | `data_dir` | `data` next to the binary |
| Port | `--port` | `JLPT_PORT` | `port` | `4747` |

- `config.yaml` lives next to the binary. Unknown keys are an error.
- Relative paths: CLI and env resolve against the working directory; `config.yaml` and the default against the binary's folder.
- Empty environment variables count as unset.

Missing data directories (`sets/`, `media/`, `progress/`, `backups/`) are created at startup. Startup fails with a clear message if the directory is not writable.

## Structure

```
cmd/jlpt/              entry point: config, data dir, server, signals
internal/config/       config resolution (CLI > env > file > default)
internal/content/      set parser, validator, loader, IDs (format: question-format.md)
  testdata/broken/     deliberately broken sets for loader tests
internal/datadir/      data directory layout, write check
internal/server/       HTTP server, REST API, static frontend
internal/webui/        go:embed of the frontend build (dist/ is generated)
web/                   frontend (Svelte 5, TypeScript, Vite)
  go.mod               marker: keeps web/ (node_modules has .go files) out of ./...
  public/              copied as-is into the build (favicon.svg)
  src/main.ts          bootstrap: repository, settings, mount
  src/App.svelte       app root: settings, theme, language
  src/pages/           pages (Home, Library)
  src/lib/components/  base components (Button, Select, AppShell, switchers)
  src/lib/furigana/    central furigana parser (parse.ts) and Furigana.svelte
  src/lib/router/      hash router (#/, #/library)
  src/lib/i18n/        UI texts (locales/*.json) and lookup with English fallback
  src/lib/repository/  data access interface + REST implementation
  src/lib/theme/       theme preference (system/light/dark)
  src/styles/          tokens.css (CSS variables), base.css, fonts.css
  src/assets/fonts/    Klee One WOFF2 + OFL license
data/                  sample data: sets/sample-n4.yaml, media/ (silent placeholder MP3, SVG map)
docs/                  SPEC, milestones, guides
```

## Conventions

### Backend

- Binds to `127.0.0.1` only (`server.Host`). Never change this.
- API under `/api/`. JSON responses, `Cache-Control: no-store`. Unknown API paths return 404 JSON.
- Endpoints:
  - `GET /api/health`: `{"status":"ok"}`.
  - `GET /api/info`: `version`, `dataDir`, `mode`.
  - `GET /api/sets`: set summaries, load `problems` (`file`, `line`, `message`), `loadedAt`.
  - `GET /api/sets/{id}`: one full set. `id` is the file name.
  - `POST /api/reload`: reads all sets again; same response as `GET /api/sets`.
  - `GET /api/media/{name}`: one file from `media/`. Range requests supported.
- Static files get explicit MIME types (`internal/server`), because the Windows registry can report wrong ones. Hashed files under `assets/` are cached for a year, everything else is revalidated.
- The frontend uses hash routing (`#/...`), so there is no `index.html` fallback for unknown paths.
- Logging: `log/slog` text format to stderr.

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

### Frontend

- Svelte 5 runes only. TypeScript `strict`.
- **Data access only through the repository** (`src/lib/repository`). Components get it with `getRepository()` from context. ESLint forbids `fetch` everywhere else.
- `Repository.detectBackend()` is the feature detection for server mode.
- Pages: hash routing via `src/lib/router` (`#/`, `#/library`). Add a route in `ROUTES`, `App.svelte`, and the `AppShell` nav.
- Text with furigana: always render with `<Furigana text={...} />`, never `{@html}`.
- User settings (theme, language) go through `getSettings()`/`saveSettings()`. They are kept in `localStorage` until the settings API exists; only `RestRepository` changes then.
- **UI texts** live in `src/lib/i18n/locales/{en,de}.json` as flat keys. English is the reference and fallback. A test requires every catalog to have exactly the English keys. Use `i18n.t('key', { param })`.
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

## Fonts

Klee One (Regular, SemiBold) is shipped in full as WOFF2, converted once from the official TTFs at [fontworks-fonts/Klee](https://github.com/fontworks-fonts/Klee). Only the `DSIG` table (digital signature, invalid after conversion) is dropped. License: `web/src/assets/fonts/OFL.txt`.

## Dependencies

- Go: `gopkg.in/yaml.v3`.
- Frontend (dev only): Svelte, Vite, `@sveltejs/vite-plugin-svelte`, TypeScript, svelte-check, Vitest, ESLint (`@eslint/js`, `typescript-eslint`, `eslint-plugin-svelte`, `globals`).
- TypeScript is pinned to 6.0.x: `typescript-eslint` and `svelte-check` don't support 7.x yet.

New dependencies only after agreement (see `CLAUDE.md`).
