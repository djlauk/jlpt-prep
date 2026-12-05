// Command voicevox generates the audio of listening questions with the local
// VOICEVOX engine and ffmpeg. It is a development tool, not part of the app.
// Usage: docs/developers.md, "Listening audio with VOICEVOX".
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/djlauk/jlpt-prep/internal/content"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

type options struct {
	data, voices, engine, only string
	force, dryRun, readings    bool
}

func run(args []string, out io.Writer) error {
	o, err := parseFlags(args)
	if err != nil {
		return err
	}
	cfg, err := loadVoices(o.voices)
	if err != nil {
		return err
	}
	mediaDir := filepath.Join(o.data, "media")
	jobs, notes := findJobs(filepath.Join(o.data, "sets"), mediaDir, o)
	for _, n := range notes {
		fmt.Fprintln(out, "note:", n)
	}
	if len(jobs) == 0 {
		fmt.Fprintln(out, "Nothing to generate.")
		return nil
	}

	labels := cfg.labels()
	if o.dryRun {
		for _, j := range jobs {
			fmt.Fprintf(out, "\n%s (%s, %s)\n", j.file, j.id, j.set)
			for _, l := range splitTranscript(j.transcript, labels, o.readings) {
				fmt.Fprintf(out, "  %-10s %s\n", cfg.Speakers[l.Speaker]+":", l.Text)
			}
		}
		checkCredits(out, jobs, cfg, labels, o.readings)
		return nil
	}

	ffmpeg, err := exec.LookPath("ffmpeg")
	if err != nil {
		return errors.New("ffmpeg not found on PATH (Windows: winget install --id Gyan.FFmpeg -e)")
	}
	ctx := context.Background()
	eng := newEngine(o.engine)
	ver, err := eng.version(ctx)
	if err != nil {
		return err
	}
	speakers, err := eng.speakers(ctx)
	if err != nil {
		return err
	}
	voices := map[string]voice{}
	for label, spec := range cfg.Speakers {
		v, err := resolveVoice(spec, speakers)
		if err != nil {
			return fmt.Errorf("%s: speaker %q: %w", o.voices, label, err)
		}
		voices[label] = v
	}
	fmt.Fprintf(out, "VOICEVOX %s, %d file(s) to generate\n", ver, len(jobs))
	labelList := slices.Sorted(maps.Keys(voices))
	for _, label := range labelList {
		v := voices[label]
		fmt.Fprintf(out, "  %-10s %s/%s (style %d)\n", label, v.Name, v.Style, v.ID)
	}

	failed := 0
	for _, j := range jobs {
		lines := splitTranscript(j.transcript, labels, o.readings)
		if err := generate(ctx, eng, ffmpeg, mediaDir, j, lines, cfg, voices); err != nil {
			fmt.Fprintf(out, "FAILED %s: %v\n", j.file, err)
			failed++
			continue
		}
		fmt.Fprintf(out, "wrote media/%s (%d lines)\n", j.file, len(lines))
	}
	checkCredits(out, jobs, cfg, labels, o.readings)
	if failed > 0 {
		return fmt.Errorf("%d of %d file(s) failed", failed, len(jobs))
	}
	return nil
}

func parseFlags(args []string) (options, error) {
	fs := flag.NewFlagSet("voicevox", flag.ContinueOnError)
	data := os.Getenv("JLPT_DATA_DIR")
	if data == "" {
		data = "data"
	}
	var o options
	fs.StringVar(&o.data, "data", data, "data directory ($JLPT_DATA_DIR, else ./data)")
	fs.StringVar(&o.voices, "voices", "", "voices file (default <data>/voices.yaml)")
	fs.StringVar(&o.engine, "engine", "http://127.0.0.1:50021", "VOICEVOX engine URL")
	fs.StringVar(&o.only, "only", "", "only this question or group ID, or audio file name")
	fs.BoolVar(&o.force, "force", false, "overwrite existing audio files")
	fs.BoolVar(&o.dryRun, "dry-run", false, "show lines and voices; no engine, nothing written")
	fs.BoolVar(&o.readings, "readings", false, "send furigana readings instead of the annotated kanji")
	if err := fs.Parse(args); err != nil {
		return o, err
	}
	if fs.NArg() > 0 {
		return o, fmt.Errorf("unexpected arguments: %s", strings.Join(fs.Args(), " "))
	}
	if o.voices == "" {
		o.voices = filepath.Join(o.data, "voices.yaml")
	}
	return o, nil
}

// job is one audio file to generate.
type job struct {
	set, id, file, transcript string
	references                []string // of the questions that use the file
}

// findJobs lists audio files referenced by sets that are missing (or all,
// with force). Files are only read.
func findJobs(setsDir, mediaDir string, o options) ([]job, []string) {
	var jobs []job
	var notes []string
	entries, err := os.ReadDir(setsDir)
	if err != nil {
		return nil, []string{fmt.Sprintf("cannot read sets folder: %v", err)}
	}
	seen := map[string]bool{}
	skipped := 0
	add := func(j job) {
		if o.only != "" && o.only != j.id && o.only != j.file {
			return
		}
		if seen[j.file] {
			return
		}
		seen[j.file] = true
		if strings.TrimSpace(j.transcript) == "" {
			notes = append(notes, fmt.Sprintf("%s (%s): no transcript, skipped", j.file, j.id))
			return
		}
		if _, err := os.Stat(filepath.Join(mediaDir, j.file)); err == nil && !o.force {
			skipped++
			return
		}
		jobs = append(jobs, j)
	}
	for _, e := range entries {
		if !e.Type().IsRegular() || !content.IsSetFile(e.Name()) {
			continue
		}
		data, err := os.ReadFile(filepath.Join(setsDir, e.Name()))
		if err != nil {
			notes = append(notes, err.Error())
			continue
		}
		set, problems := content.ParseSet(e.Name(), data, content.ParseOptions{})
		for _, p := range problems {
			notes = append(notes, p.String())
		}
		if set == nil {
			continue
		}
		for _, q := range set.Questions {
			if q.Audio != nil {
				add(job{set.ID, q.ID, q.Audio.File, q.Audio.Transcript, []string{q.Reference}})
			}
		}
		for _, g := range set.Groups {
			if g.Audio != nil {
				var refs []string
				for _, q := range g.Questions {
					refs = append(refs, q.Reference)
				}
				add(job{set.ID, g.ID, g.Audio.File, g.Audio.Transcript, refs})
			}
			for _, q := range g.Questions {
				if q.Audio != nil {
					add(job{set.ID, q.ID, q.Audio.File, q.Audio.Transcript, []string{q.Reference}})
				}
			}
		}
	}
	if skipped > 0 {
		notes = append(notes, fmt.Sprintf("%d existing audio file(s) kept (use --force to regenerate)", skipped))
	}
	return jobs, notes
}

// generate speaks all lines, joins them with pauses, and writes the file
// into mediaDir as MP3 or OGG (by extension) via ffmpeg.
func generate(ctx context.Context, eng *engine, ffmpeg, mediaDir string, j job, lines []line, cfg voicesFile, voices map[string]voice) error {
	if filepath.Base(j.file) != j.file {
		return fmt.Errorf("invalid file name %q", j.file)
	}
	var codec []string
	switch strings.ToLower(filepath.Ext(j.file)) {
	case ".mp3":
		// Highest VBR quality: at lower settings the chime's pure tones warble.
		// About 75 kbit/s for speech, 60 % of fixed 128 kbit/s; chosen by ear.
		codec = []string{"-f", "mp3", "-c:a", "libmp3lame", "-q:a", "0"}
	case ".ogg":
		codec = []string{"-f", "ogg", "-c:a", "libvorbis", "-b:a", "128k"}
	default:
		return fmt.Errorf("unsupported audio type %q", filepath.Ext(j.file))
	}

	if len(lines) == 0 {
		return errors.New("transcript has no spoken lines")
	}
	spoken := make([][]byte, len(lines))
	for i, l := range lines {
		text := l.Text
		if cfg.RisingQuestions {
			text = markQuestions(text)
		}
		b, err := eng.synthesize(ctx, text, voices[l.Speaker].ID, cfg.Speed)
		if err != nil {
			return err
		}
		spoken[i] = b
	}
	var wav wavJoiner
	if err := wav.useFormatOf(spoken[0]); err != nil {
		return err
	}
	if len(cfg.chimeFreqs) > 0 {
		wav.samples(chime(cfg.chimeFreqs, wav.sampleRate))
		wav.silence(cfg.Pauses.Narrator)
	}
	for i, b := range spoken {
		if i > 0 {
			wav.silence(pause(lines[i-1], lines[i], cfg.Pauses))
		}
		if err := wav.add(b); err != nil {
			return err
		}
	}
	wav.silence(cfg.Pauses.End)

	tmp, err := os.MkdirTemp("", "jlpt-voicevox-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	in, conv := filepath.Join(tmp, "in.wav"), filepath.Join(tmp, "out")
	if err := os.WriteFile(in, wav.bytes(), 0o644); err != nil {
		return err
	}
	args := append([]string{"-y", "-loglevel", "error", "-i", in}, codec...)
	if msg, err := exec.CommandContext(ctx, ffmpeg, append(args, conv)...).CombinedOutput(); err != nil {
		return fmt.Errorf("ffmpeg: %w: %s", err, msg)
	}
	encoded, err := os.ReadFile(conv)
	if err != nil {
		return err
	}
	// Write next to the target, then rename, so a failed run never leaves
	// a half-written file under the real name.
	dst := filepath.Join(mediaDir, j.file)
	part := filepath.Join(mediaDir, "."+j.file+".part")
	if err := os.WriteFile(part, encoded, 0o644); err != nil {
		return err
	}
	if err := os.Rename(part, dst); err != nil {
		os.Remove(part)
		return err
	}
	return nil
}

// checkCredits warns when a question's reference lacks the credit
// "VOICEVOX:Name" for a voice its audio uses.
func checkCredits(out io.Writer, jobs []job, cfg voicesFile, labels map[string]bool, readings bool) {
	for _, j := range jobs {
		var names []string
		for _, l := range splitTranscript(j.transcript, labels, readings) {
			name, _, _ := strings.Cut(cfg.Speakers[l.Speaker], "/")
			if name = strings.TrimSpace(name); !slices.Contains(names, name) {
				names = append(names, name)
			}
		}
		var credits, missing []string
		for _, n := range names {
			c := "VOICEVOX:" + n
			credits = append(credits, c)
			for _, r := range j.references {
				if !strings.Contains(r, c) {
					missing = append(missing, c)
					break
				}
			}
		}
		if len(missing) > 0 {
			fmt.Fprintf(out, "credit missing in %s (%s): %s\n  add to reference: Voices: %s\n",
				j.id, j.set, strings.Join(missing, ", "), strings.Join(credits, ", "))
		}
	}
}
