# Ideas for future features

Short sketches / outlines of ideas how to further enhance the project.


## Vocabulary conjugation drills

Short sets of conjugations for the Level appropriate forms. N4 adds several conjugation forms on top of N5. The trainer should allow for level appropriate drilling.


## Real data outside the repo

Running `jlpt.exe` from the repository root makes `data/` the real data directory, so personal sets, media, and exams show up as untracked files. Keep the real data elsewhere (e.g. `D:\jlpt-data` via `data_dir` in `config.yaml` or `--data`); the repository's `data/` then holds only the shipped samples. As a safety net, ignore personal content and keep the samples tracked:

```gitignore
data/sets/*
!data/sets/sample-n4.yaml
data/media/*
!data/media/sample-listening-01.mp3
!data/media/sample-map.svg
data/exams/*
!data/exams/n4.yaml
```

Tests already use only the shipped samples.


## Link for the phone

Some users may not be so tech savvy, so having the app run on their PC and wanting to use it with their phone on the home WiFi, a QR code for accessing the app would be very helpful.
