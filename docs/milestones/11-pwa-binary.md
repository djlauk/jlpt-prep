# Milestone 11: PWA and binary build

**Status:** open (sketch, worked out when the milestone starts)

Prerequisite: milestones 1–10 done. Read `docs/SPEC.md` sections 4, 5, 16.

## Goal

Two delivery paths: a standalone binary per platform (for course participants) and a static PWA mode for the phone.

## Part A: Binary build

- Cross-compile from Windows for Windows, Linux (amd64), and macOS (arm64, possibly amd64) with `CGO_ENABLED=0`, frontend via `go:embed`.
- Build script (PowerShell) with version number, output per platform.
- Start on double-click: creates `./data` next to the binary, opens the browser on `127.0.0.1`, prints configuration sources.
- Verify: binary runs without installed Go/Node. Data survives replacing the binary.
- Notes on OS warnings for unsigned programs (in `docs/users.md`).
- If needed: distribution as ZIP per platform, checksums.
- Ship license texts with every binary/ZIP: `LICENSE` (MIT), `data/LICENSE.md` (CC BY-SA 4.0, if sample data is included), `OFL.txt` (Klee One, required by the OFL for the embedded font), and third-party notices of embedded dependencies (Go modules, frontend bundle).

## Part B: PWA (static mode)

- Second implementation of the repository layer on **IndexedDB** (questions, media, events, settings).
- PWA build ships the same license texts.
- Static hosting (for example GitHub Pages, Tailscale, or a local certificate; weigh options in the plan), relative paths.
- Web app manifest, service worker, offline cache of app, font, and media.
- Admin functions in static mode limited to import/export, via feature detection.
- Import/export (ZIP, progress) also works in the browser. Recommend regular export as backup (iOS may evict data of rarely used web apps).
- Request persistent storage (`navigator.storage.persist()`), visible hints in the UI.
- Mobile interaction: touch targets, layout, word ordering by tap (drag and drop optional as an extension).

## Out of scope

- Cloud sync, user accounts.
- Signing/notarizing binaries (only if the user wants it).

## Acceptance criteria (sketch)

- [ ] One binary per platform that starts without installation.
- [ ] Every distributed binary/ZIP and the PWA include all required license texts.
- [ ] PWA installs and runs offline. Imported questions and progress persist.
- [ ] Both modes use the same frontend code. Only the repository implementation differs.
- [ ] An export from server mode imports into the PWA and vice versa.

## Assumptions

(To be filled by the agent.)
