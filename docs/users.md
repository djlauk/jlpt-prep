# User guide

JLPT Trainer helps you prepare for the JLPT with short daily sessions. It runs on your own computer and works fully offline.

## Start

1. Start `jlpt` (on Windows: `jlpt.exe`).
2. Open `http://127.0.0.1:4747/` in your browser.
3. To stop, press `Ctrl+C` in the window where the app runs.

The app is only reachable from your own computer. Nobody else on your network can see it.

## Your data

Your questions and progress live in the `data` folder next to the app. Keep this folder when you update the app.

Want it somewhere else? Start the app with `--data`:

```powershell
.\jlpt.exe --data D:\jlpt-data
```

Port `4747` taken? Use `--port 4800` and open `http://127.0.0.1:4800/`.

You can also put these settings into a `config.yaml` file next to the app:

```yaml
data_dir: D:\jlpt-data
port: 4800
```

## Appearance and language

Use the controls at the top right:

- **Theme:** System, Light, or Dark.
- **Language:** English or Deutsch.

Your choice is remembered.

## Question sets

Questions live in YAML files in `data/sets/`, one file per set. Images and audio go into `data/media/`. A small sample set (`sample-n4.yaml`) ships with the app.

- **See your sets:** open **Question sets** in the top menu. It lists every set with its question count per section.
- **Changed a file?** Click **Reload**. No restart needed.
- **Mistakes in a file?** They show at the top of **Question sets** with file, line, and reason. Only the broken parts are skipped; everything else still loads. Your files are never changed. The start page shows a hint when there are problems.

Writing your own questions: see the [question format](question-format.md). Every question needs a new ID; get some with:

```powershell
.\jlpt.exe newid -n 10
```

## Practice

Coming soon: drills, mini exams, and progress tracking.
