# Milestone 1: Scaffold

**Status:** in progress

Prerequisite: none. Read `CLAUDE.md` and `docs/SPEC.md` (sections 4, 5, 6, 13, 14) first.

## Goal

A runnable, empty scaffold for all later milestones: Go server with config resolution and data directory, Svelte 5 frontend with theme, i18n, and repository layer, font, build and test commands, documentation basics.

## Scope

### Repository and tooling
- Directory structure (proposal, confirm in plan): `cmd/jlpt/` (entry point), `internal/` (config, server, storage, ...), `web/` (frontend), `data/` (sample data, later), `docs/`.
- Go module, `.gitignore` (including `data/progress/`, `data/backups/`, build output, `node_modules`), `.editorconfig`.
- Build, test, lint, and typecheck commands work on **Windows/PowerShell** and are entered in `CLAUDE.md` under "Commands".

### Backend
- HTTP server, binds to **`127.0.0.1` only**.
- **Config resolution** for data directory and port: CLI (`--data`, `--port`) > environment variable (`JLPT_DATA_DIR`, `JLPT_PORT`) > settings file `config.yaml` next to the binary > default (`./data`, propose default port in plan). Startup output states which value came from which source.
- Data directory is created if missing (`sets/`, `media/`, `progress/`, `backups/`). Missing write permission gives a clear error.
- Endpoints: `GET /api/health`, `GET /api/info` (version, data directory, mode "server" for the frontend's feature detection).
- Serve the built frontend via `go:embed` (production build). In development, Vite runs with a proxy for `/api`.
- Graceful shutdown (signals), readable log output.

### Frontend
- Svelte 5 (runes), TypeScript `strict`, Vite. No UI library, no Tailwind.
- **Theme:** CSS variables for colors, spacing, radius, typography. Light and dark (system default plus manual toggle, choice persisted).
- **Font:** Klee One (Regular, SemiBold) as complete WOFF2, loaded locally. License text (OFL) in the repository. System font as fallback. No external requests.
- **i18n:** Text resources in separate files. `en` (default and fallback) and `de`, both complete for the scaffold. Language choice persisted. Missing keys fall back to English.
- **Repository layer:** interface (only info/health for now) with REST implementation and feature detection "backend present?". No `fetch` calls in components.
- **Base components** (only what the scaffold needs): button, layout frame with navigation, theme and language switchers. More components arrive with the milestones that need them.
- Start page shows info from `/api/info` and is responsive.
- Favicon (SVG, local) so the browser gets no 404.
- Accessibility: visible focus, semantic HTML, page `lang` attribute follows the UI language.

### Documentation
- `README.md` (entry point, quick start, links), `docs/developers.md` (structure, commands, conventions, link to `question-format.md`, which arrives in milestone 2), `docs/users.md` (skeleton).
- Follow the communication style rules in `CLAUDE.md`.

## Out of scope

- Question format, loading sets, validation (milestone 2).
- Drill, sessions, event logging (milestone 3).
- Admin UI, upload, import/export (milestone 4).
- Statistics, exams, PWA, binary distribution.
- Sample questions (milestone 2).

## Acceptance criteria

- [x] `go build ./cmd/jlpt` produces a binary that starts without other files, serves the embedded frontend, and is reachable in the browser on `127.0.0.1`.
- [x] The server is **not** reachable from the network (binding to `127.0.0.1` only, shown by a test or a documented check).
- [x] Config order CLI > env > file > default is covered by Go unit tests. Startup output names the source per value.
- [x] Data directory is created. Tests use temporary directories.
- [ ] Light/dark works through CSS variables. Choice survives a reload.
- [ ] Language switch `en`/`de` works. Missing keys fall back to English (Vitest).
- [ ] Klee One loads locally. The browser network tab shows **no** external requests. No 404s (favicon present).
- [x] Frontend access to the backend goes only through the repository layer.
- [x] `go vet`, `go test ./...`, `npm run check`, `npm run lint`, `npm run test` pass.
- [x] `CLAUDE.md` lists the commands that actually work. README and `docs/developers.md` match the current state.
- [x] A dev start (backend + Vite) is described in `docs/developers.md` for Windows/PowerShell and works.

## Assumptions

Agreed in the plan:

- Go module `github.com/djlauk/jlpt-prep`. Layout: `cmd/jlpt/`, `internal/{config,datadir,server,webui}/`, `web/`.
- Default port `4747`. Env vars `JLPT_DATA_DIR`, `JLPT_PORT`.
- `config.yaml` keys: `data_dir`, `port`. Unknown keys are an error. Library `gopkg.in/yaml.v3`.
- Relative paths from CLI/env resolve against the working directory; from `config.yaml` and the default against the binary's folder. Empty env values count as unset.
- `go run` puts the binary in a temp folder, so dev uses `--data ./data` explicitly.
- Frontend build goes to `internal/webui/dist/` (gitignored, embedded by `internal/webui`). Changed from the agreed `web/dist/`: `web/node_modules` contains `.go` files, so `web/` got a marker `go.mod` that keeps it out of `./...`, and the embedding package cannot live there. A fresh checkout needs `npm --prefix web run build` before `go build`/`go vet`/`go test`.
- User preferences (theme, language) go through `getSettings()`/`saveSettings()` in the repository layer, backed by `localStorage` for now. Replaced by a settings API later.
- Backend detection is `Repository.detectBackend()`, so settings apply before mount without waiting for it.
- No router in M1. An own hash router comes with the first second page.
- Klee One WOFF2 converted once from the official TTFs (fontworks-fonts/Klee), complete, not subset.

Found during the work:

- TypeScript pinned to 6.0.x: `typescript-eslint` and `svelte-check` do not support 7.x yet.
- Static files get explicit MIME types; the Windows registry can report wrong ones for `.js`.
- ESLint forbids `fetch` outside `src/lib/repository` to enforce the repository rule.
- `npm audit` reports moderate advisories in dev-only tooling (deepmerge via vite-plugin-svelte, minimatch via ESLint). Not shipped in the app; no fix available without downgrades.

## To agree on in the plan

- Directory structure and Go module name.
- Default port.
- Format of `config.yaml` (proposal: YAML) and environment variable names.
- YAML library (proposal: `gopkg.in/yaml.v3`, for line numbers in error messages in milestone 2).
