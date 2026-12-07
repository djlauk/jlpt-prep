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

Tip: a data folder outside the app folder makes updates easy. Replace the app, and your questions and progress stay where they are.

## Settings

Open **Settings** in the top menu:

- **Language:** English or Deutsch.
- **Theme:** System, Light, or Dark.
- **Show furigana:** readings above kanji.
- **Default number of questions** for a sprint.
- **Mini exam:** the mix of sections and their order, and **plays per audio** (default 2).
- **Answers per section in the main value** on **Progress** (default 50).

Furigana, theme, and language are also at the top right of every page. Changes apply right away.

Your settings are saved in `settings.yaml` in your data folder, so they're the same in every browser and are part of your backup. You can edit the file by hand. If it has a mistake, the app uses defaults for the broken settings and shows the problem on **Settings**. Your file stays untouched until you click **Replace file with current settings**.

## Question sets

Questions live in YAML files in `data/sets/`, one file per set. Images and audio go into `data/media/`. A small sample set (`sample-n4.yaml`) ships with the app.

- **See your sets:** open **Question sets** in the top menu. It lists every set with its question count per section.
- **Changed a file, or added or removed images and audio?** Click **Reload**. No restart needed.
- **Mistakes in a file?** They show at the top of **Question sets** with file, line, and reason. Only the broken parts are skipped; everything else still loads. Your files are never changed. The start page shows a hint when there are problems.

### Editing in the app

Open **Question sets** and click a set's title.

- **Set details:** title, level, default section, and default language. **Save** stores them.
- **Questions:** the table shows every question and group. Filter by section, level, explanation language, or tag. **Missing translations only** finds questions whose explanation lacks a language the set uses.
- **Add question** or **Add group** opens a form. A group holds shared material (a reading text, an image, or audio) and its questions; it starts with one question, add more with **Add question to group**.
- **Edit** opens the same form. Furigana written as `漢字[かんじ]` shows as a preview right below the field.
- **Delete** asks first. Deleting a whole set moves its file to `data/backups/`, so nothing is lost.
- **New set** (on **Question sets**) creates a new file. Its file name can't be changed later.

Saving checks everything, just like loading. If something is wrong, nothing is saved and the form lists what to fix.

Your files stay yours: comments, order, and formatting of everything you didn't change are kept. Edited the file by hand while the form was open? The app notices, saves nothing, and lets you load the latest file and save your changes on top.

Some things can only be fixed in the file itself: a file with a YAML syntax error, or a question without a valid or with a doubled `id`. The app shows them as read only.

### Images and audio

The **Media** section on **Question sets** lists every file in `data/media/` and which questions use it.

- **Upload file:** PNG, JPEG, WebP, SVG (images, up to 10 MB), MP3 or OGG (audio, up to 50 MB). The app suggests a clean file name; you can change it.
- **Same name, different file?** The app asks: save under a new name, or replace the existing file. It never replaces silently.
- **Not used** files can be deleted. The app asks first.

You can also upload right in a question form, next to **Image** or **Audio**.

Want to turn listening transcripts into audio with synthetic voices? That needs the source code and a few tools: see [Listening audio with VOICEVOX](developers.md#listening-audio-with-voicevox).

### Share and back up

On **Question sets**, under **Share and back up**:

- **Export:** tick the sets you want and click **Export ZIP**. The ZIP holds the sets and the images and audio they use. A set's own page can export just that set, as ZIP or as YAML file.
- **Import:** click **Choose file…** and pick a ZIP or YAML file. The app checks it and shows what would happen. Nothing is saved yet.
  - **New questions** go into the set with the same file name. If you don't have it, it's created.
  - **Changed questions** replace your version, wherever you keep it. Questions are matched by their ID.
  - **Problems** are listed with file, line, and reason. Those questions are skipped. Click **Import valid questions only** for the rest, or **Cancel**.
  - **An image or audio file with the same name but different content?** You choose: keep both (the new one gets a new name), replace yours, or keep yours. Nothing is overwritten without asking.
- Changed something in the meantime? The app notices and asks you to check again.

Comments and formatting in your files stay as they are. A regular export also makes a good backup.

### Writing questions by hand

Writing your own questions: see the [question format](question-format.md). Every question needs a new ID; get some with:

```powershell
.\jlpt.exe newid -n 10
```

## Sprint

A sprint is a short practice round (about five minutes) for one section. Open **Sprint** in the top menu.

1. Pick a **section**, a **level**, and the number of **questions**. Groups (a reading text or a listening piece with several questions) always come complete, so you may get a few more.
2. Pick **feedback**: after each question, or at the end.
3. Press **Start sprint**.

Questions you haven't seen come first. You only see a question again once you've seen all questions of your choice.

While you practice:

- **I don't know** is always there. It's better than guessing: the result shows it separately, and you see the right answer right away.
- **Feedback after each question:** pick an answer, then **Check**. Your answer is then fixed.
- **Feedback at the end:** you can go back and change answers until you finish.
- **Word order:** click the parts in order. **Undo** takes back the last one.
- **Audio:** play it as often as you like. The transcript shows after you answer.
- **Finish** with open questions? The app asks first. Open questions don't count.
- **End** (or `Esc`) stops early. **Evaluate** saves your answers so far; **Discard** throws the sprint away.

The result shows correct, wrong, and "don't know" separately. Open each question to see the right answer and the explanation.

Left the sprint page by accident? Come back to **Sprint** and carry on where you stopped.

### Keyboard

Everything works without a mouse, in sprints and exams. Shortcuts are shown on the buttons.

| Key | Action |
|---|---|
| `1` to `4` | Choose an answer |
| `1` to `8` | Word order: place a part |
| `Backspace` | Word order: undo |
| `0` | I don't know |
| `Enter` | Check, continue, finish |
| `←` / `→` | Previous / next question |
| `Space` | Play or pause audio |
| `R` | Audio from the start |
| `Esc` | End the sprint or exam |

## Conjugation

Drill verb and adjective forms by typing them. Open **Conjugation** in the top menu.

Your last setup is ready, so usually you just press **Start drill** (or `Enter`). At the top:

- Switch **Verbs** and **Adjectives** on or off. Adjectives start off. A switched-off kind keeps its levels and forms for next time.
- Set the number of **questions**.
- Start is greyed out? The text below it says why, for example "Pick a form for verbs."

Below are three sections. Their headers show the current choice, for example "N5, N4 · 14 forms". Click one to open it:

- **Verbs**: levels (N5 to N1) and forms. N5 forms: polite, negative, past, て-form, and more. N4 adds potential, volitional, imperative, conditionals, passive, causative, and others.
- **Adjectives**: the same for い- and な-adjectives: polite, negative, past, て-form, adverb, and more; N4 adds conditionals, 〜そう, 〜すぎる, and 〜さ.
- **Options**: feedback after each question, or at the end.

"No word lists found." means the app has no lists for that kind: see the end of this section.

You see a verb or adjective, its meaning, and a form. Type the conjugated form:

- **Kana or kanji**, as you like: `たべない` and `食べない` both count. Mixed spellings like `食たべない` don't.
- For な-adjectives, `じゃ` and `では` both count (`しずかじゃない`, `しずかではない`), and so do `〜ないです` and `〜ありません`.
- **Romaji** turn into kana as you type: `tabenai` becomes `たべない`. For ん type `nn` or `n'`. A Japanese input method works too.
- `Enter` checks, `Enter` again continues. `Enter` on an empty field means **I don't know**.
- `Esc` ends the drill: **Evaluate** saves your answers so far, **Discard** throws the drill away.
- Stuck? **Show pattern** reveals the ending (for example `〜させられる`). Your progress file notes that you used it.

The answer shows every accepted form, with the ending highlighted, and a note for irregular words (する, 来る, 行く, いい, and a few more). Close misses count as wrong, with a hint:

- The casual potential without ら (`たべれる`): the exam expects `たべられる`.
- `たかいでした`: an い-adjective takes です only in the present; the past is `たかかったです`.

Pairs of word and form you've practised least come first.

Verbs come from YAML files in `data/verbs/`, adjectives from `data/adjectives/`. A small sample list of each ships with the app. Your own lists: see the [verb list format](verb-format.md) and the [adjective list format](adjective-format.md). Changed a file? Click **Reload** on **Question sets**.

## Mini exam

A mini exam mixes all sections, like a small JLPT, in about 15 minutes. You see your results only at the end. Open **Mini exam** in the top menu.

1. Pick a **level**.
2. Set how much you want per section. The standard mix: 8 vocabulary, 8 grammar, 1 reading passage, 3 listening pieces. Reading and listening count passages and audio pieces, each with all its questions.
3. Change the **order** of the sections with **↑** and **↓**. The standard is the JLPT order: vocabulary, grammar, reading, listening.
4. Press **Start mini exam**.

Your mix and order are remembered for next time. **Reset to standard** brings back the standard mix. You can also change them on **Settings**.

Not enough questions for your mix? The setup shows what's there ("Only 3 available"), and the exam uses what it has.

During the exam:

- **No feedback** until the end. Go back and change answers as often as you like.
- **Audio** plays at most twice per piece. The player shows how many plays are left. Pausing and resuming doesn't use up a play; starting again from the beginning does. Change the limit on **Settings**.
- **I don't know**, **Finish**, and **End** work as in a sprint.

The result first shows a table by section: correct, wrong, "don't know", and open. **Show answers** opens every question with your answer, the right answer, the explanation, and the transcript.

## Full exam

A full exam simulates the real test: all parts, one after another, with their time limits. Open **Full exam** in the top menu.

The setup shows the parts with their questions and minutes. Press **Start the exam**. Not enough questions yet? The setup says which sections fall short, and the exam uses what's there.

During a part:

- The **clock** at the top shows the time left. At 5 minutes you get a warning.
- Go back and change answers **within the part** as often as you like. You see no feedback until the end.
- **Audio** plays once per piece, like in the real test.
- **End part** (`Enter` on the last question) or **End this part now** finishes the part early. Open questions get 0 points.
- When the time is up, the part ends by itself. Your answers so far count.
- Once a part has ended, you can't go back to it.

Between parts you get a **break** without a time limit. Press `Enter` to start the next part.

**Closed the browser or reloaded the page?** Your exam is kept in this browser. Open **Full exam** again and choose **Continue** or **End and evaluate**. The clock kept running while you were away: a part whose time ran out has ended.

The result shows **estimated points** for each scoring section and the total, with the pass marks, and whether you would have passed. It's a simulation: points are estimated from your share of correct answers, and open questions count 0 points. The real JLPT scores differently. Below that: the table by section, and your answers on request.

The exam structure (parts, minutes, questions, pass marks) is a file in `data/exams/`. You can edit it by hand; the format is in [exam-format.md](exam-format.md). Mistakes show on **Question sets**, with file and line.

## Your progress

Open **Progress** in the top menu.

- **Each section** shows how many of your **last 50 answers** were right. Old mistakes fade out as you get better. The all-time value is shown below, as side information. You can change the 50 on **Settings**.
- **Not enough data yet?** A value shows from 10 answers.
- **Correct, wrong, and "don't know"** are counted separately. "Don't know" counts like wrong in the value. Questions you left open don't count at all.
- **Solid, shaky, new:** every question has a state. Three right in a row make it solid. A wrong answer makes it shaky; "don't know" makes it new again.
- **Trend:** a small chart per section shows the last 8 weeks.
- **Weakest tags** and **Questions to practise** show where to look next. For a question you keep getting wrong, you see which wrong option you picked most often. Click a question to open it.
- **Sessions** lists your past sprints and exams.
- Done sprints and exams? Use the **Mode** filter to look at them separately. The **Feedback** filter separates feedback after each question from feedback at the end.

Answers to questions you deleted still count for their section. The page says how many there are.

Conjugation drills have their own block on **Progress** and don't count for any section: the value over your last answers, each form (verbs and adjectives in separate tables), your weakest forms, and **Words to practise** with the forms you missed last time.

### Your answers file

Every answer is saved in `data/progress/events.jsonl`. The app only ever adds to this file; it never changes or deletes anything in it. If a line in it gets damaged (for example by hand editing), the app skips it and lists it under **Question sets**.

- **Export progress** (on **Progress**) saves a copy of that file.
- **Reset progress** starts from zero. The app asks first, then moves the file to `data/backups/`. Nothing is deleted, and you can put the file back by hand. After a reset, all questions count as unseen again.