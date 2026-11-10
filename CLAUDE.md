# JLPT Trainer

Local web app for JLPT preparation (N4 first, architecture supports N5–N1).
Go backend (REST, local only) + Svelte 5 frontend. Questions are **data** (YAML), not code.

## Read first (on demand, not all at once)

- `docs/SPEC.md`: all decisions with rationale and rejected alternatives. **Binding. SPEC wins on conflict.**
- `docs/milestones/NN-*.md`: current milestone (scope, non-scope, acceptance criteria, status).
- `docs/question-format.md`: single source for the question format (created in milestone 2). Link to it, never copy it.
- `docs/developers.md`: code structure and development (the how). `docs/users.md`: user documentation.

## Language

- Code, identifiers, comments, commit messages, all documentation: **English**.
- UI default language: **English**. UI is switchable; German (`de`) is the second language. Missing keys fall back to English.
- Question content language is set per question set (`default_language`), independent of the UI language.
- Language codes follow ISO 639-1 (`ja`, not `jp`). Japanese text always carries `lang="ja"`.

## Communication style

- **Chat:** Concise, short statements. No filler. The user asks for details when needed.
- **Developer documentation:** Concise, short statements. No filler.
- **User documentation:** Concise, short statements. No filler. Friendly tone, not condescending.
- **UI text:** Concise and to the point. Friendly, engaging language.

## Tech stack (fixed, do not change without asking)

- Backend: **Go** (current stable), `CGO_ENABLED=0`, standard library wherever possible. New dependencies only after asking (a YAML library is allowed).
- Frontend: **Svelte 5 with runes** (`$state`, `$derived`, `$effect`, `$props`) + **TypeScript** + **Vite**. NO Svelte 3/4 syntax (`export let`, `$:`, `on:click`, stores for local state).
- Styling: own components, plain CSS with **CSS variables**, support switching to dark mode from the start. No UI library, no Tailwind.
- Data: YAML (questions), JSONL (events). No database.
- User's dev machine is **Windows**. Build paths with `filepath`/`path`, make no shell assumptions, give commands that work in PowerShell.

## Commands

All run from the repository root and work in PowerShell. Task runner: Task, pinned in `go.mod`, tasks in `Taskfile.yml`. Details: `docs/developers.md`.

- All checks (pre-commit gate): `go tool task check`
- Build binary: `go tool task build`
- Dev (backend + Vite in parallel): `go tool task dev` (open `http://127.0.0.1:5173/`)
- Overview: `go tool task --list`

Tasks build the frontend first where Go needs it (Go embeds `internal/webui/dist/`, not committed). Plain commands, if needed: `npm --prefix web run build | check | lint | test`, then `go vet ./...`, `go test ./...`.

`go tool task check` must pass before every commit.

## Architecture rules

1. Server binds to **`127.0.0.1` only**. No authentication, no remote access.
2. Frontend accesses data **only through the repository layer** (interface). REST implementation now, IndexedDB later for static PWA mode. No `fetch` calls in components.
3. **Fully offline**: no CDN resources, no external fonts, scripts, or trackers. Font "Klee One" ships with the app.
4. Questions and media live in the **data directory**, never in code or the binary. Frontend is embedded via `go:embed` later.
5. Events (`progress/events.jsonl`) are **append-only**. Metrics are always computed from raw events, never stored. Nothing is silently deleted or overwritten.
6. Question and group IDs are **immutable**.
7. All UI text lives in language files, never hard-coded.
8. Furigana notation `漢字[かんじ]` is parsed in one central place and rendered as `<ruby>`.
9. Validate server-side: sanitize file names (no paths, no `..`), check file types and size, prevent path traversal.
10. Every session function is keyboard-operable (bindings in `docs/SPEC.md`).

## Working method

- **Plan first.** Present a plan per milestone and wait for approval. Then work in small, reviewable steps, one commit per step.
- **Feature branches only.** Never commit to `master`/`main`. Create a branch before the first commit (e.g. `m1-scaffold`, one per milestone or task). Merging is up to the user.
- **Ask when unclear.** Do not guess. Record assumptions in the milestone document under "Assumptions".
- Implement only the current milestone's scope. No "helpful" extras, no refactoring outside scope.
- Ship tests with the code (Go unit tests; Vitest for frontend; Playwright from milestone 6).
- At milestone end: tick acceptance criteria, set status, update README/docs, commit them.
- If the implementation deviates from the SPEC, **do not edit the SPEC silently**. Report the deviation and wait for a decision.

## Forbidden

- Deleting, commenting out, or weakening tests to make them pass.
- New dependencies, frameworks, or UI libraries without asking.
- Reading or writing files outside the project and the data directory.
- Putting question content in code (only the minimal sample set in `data/` or `testdata/`).
- Secrets, credentials, or network access at app runtime.
- Modifying the user's real `data/` in tests or scripts. Tests use temporary directories.

## Code style

- Go: idiomatic, small packages, errors with context, `gofmt`. Comment only where the why is not obvious.
- TypeScript: `strict`, no `any` without justification.
