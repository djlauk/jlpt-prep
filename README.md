# JLPT Trainer

Local web app for JLPT preparation. N4 first; the architecture supports N5 to N1. Runs on your own computer, fully offline.

Status: milestone 9 (adjective conjugation drill) done.

## Quick start

Requirements: Go and Node.js. In PowerShell, from the repository root:

```powershell
go tool task run
```

This installs the frontend dependencies, builds everything, and starts the app. Then open `http://127.0.0.1:4747/`. Later starts: `.\jlpt.exe`.

Developing? `go tool task dev` runs backend and frontend with live reload. All tasks: [developer guide](docs/developers.md#tasks).

## Documentation

- [User guide](docs/users.md): start, data folder, settings, question sets, sprint, keyboard, conjugation, mini exam, full exam, progress
- [Developer guide](docs/developers.md): tasks, structure, dev start, conventions
- [Question format](docs/question-format.md): how to write question sets
- [Exam format](docs/exam-format.md): how to describe a full exam (parts, minutes, scoring)
- [Verb list format](docs/verb-format.md): verb lists, forms, and accepted answers for the conjugation drill
- [Adjective list format](docs/adjective-format.md): the same for adjectives
- [Specification](docs/SPEC.md): decisions and their reasons
- [Milestones](docs/milestones/)

## License

- Code: MIT License, see [`LICENSE`](LICENSE).
- Sample data (`data/sets/`, `data/media/`): CC BY-SA 4.0, see [`data/LICENSE.md`](data/LICENSE.md).
- Font Klee One: SIL Open Font License, see [`web/src/assets/fonts/OFL.txt`](web/src/assets/fonts/OFL.txt).

Built with assistance from Claude Code.
