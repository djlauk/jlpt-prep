# JLPT Trainer

Local web app for JLPT preparation. N4 first; the architecture supports N5 to N1. Runs on your own computer, fully offline.

Status: milestone 3 (drill/sprint with event logging) in progress. Statistics and exams follow in later milestones.

## Quick start

Requirements: Go and Node.js. In PowerShell, from the repository root:

```powershell
npm --prefix web install
npm --prefix web run build
go build ./cmd/jlpt
.\jlpt.exe
```

Then open `http://127.0.0.1:4747/`.

## Documentation

- [User guide](docs/users.md): start, data folder, settings, question sets, sprint, keyboard
- [Developer guide](docs/developers.md): structure, commands, dev start, conventions
- [Question format](docs/question-format.md): how to write question sets
- [Specification](docs/SPEC.md): decisions and their reasons
- [Milestones](docs/milestones/)

## License

Font Klee One: SIL Open Font License, see [`web/src/assets/fonts/OFL.txt`](web/src/assets/fonts/OFL.txt).

Built with assistance from Claude Code.
