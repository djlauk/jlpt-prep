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

Note: serving the PC app on the LAN conflicts with architecture rule 1 (`127.0.0.1` only). If ever wanted: opt-in flag, random access token in the QR code URL, no admin from the phone. The static hosting idea below gets the phone there without opening the PC.


## Static hosting for the PWA

A phone installs a PWA only from a secure origin (HTTPS, or `localhost` on the device). So the static build (PWA mode) is published on a static HTTPS host, e.g. GitHub Pages. After the first load, the service worker caches the app; it then runs offline from the home screen.

- **Install page:** the hosted page explains installation in prose, step by step, per platform (Android/Chrome: "Install app"; iPhone/Safari: Share, then "Add to Home Screen"). Friendly, for non-technical users.
- **QR code:** opened on a desktop, the page shows a QR code of its own URL, so the user can continue on the phone. The QR code is generated locally (no external service).
- **Questions are not hosted.** Only the app shell is public. Questions come in by import (ZIP exported from the PC app, sent via AirDrop, messenger, cloud drive) and live in IndexedDB.
- **Progress back to the PC:** needs an events import on the PC that merges without duplicates.
- **Network:** after installation the app is offline; the service worker checks for updates when online. This is an exception to "no network at runtime" and needs a SPEC decision. A new version shows a "reload" notice.
- **iOS** may evict data of rarely used web apps: remind users to export regularly.
