package main

import (
	"bytes"
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

var testLabels = map[string]bool{narrator: true, "女": true, "男": true, "女の人": true}

func TestSplitTranscript(t *testing.T) {
	transcript := `会社で男の人と女の人が話しています。

女：明日の会議[かいぎ]の資料[しりょう]、もうコピーしましたか。
男: いえ、まだです。
女[おんな]の人[ひと]：お願いします。
10：00に始まります。
男の人は、このあとまず何をしますか。
`
	want := []line{
		{narrator, "会社で男の人と女の人が話しています。"},
		{"女", "明日の会議の資料、もうコピーしましたか。"},
		{"男", "いえ、まだです。"},
		{"女の人", "お願いします。"},
		{narrator, "10：00に始まります。"}, // unknown label: narrator reads the whole line
		{narrator, "男の人は、このあとまず何をしますか。"},
	}
	if got := splitTranscript(transcript, testLabels, false); !reflect.DeepEqual(got, want) {
		t.Errorf("splitTranscript =\n%q\nwant\n%q", got, want)
	}

	got := splitTranscript("女：会議[かいぎ]です。", testLabels, true)
	if want := []line{{"女", "かいぎです。"}}; !reflect.DeepEqual(got, want) {
		t.Errorf("with readings = %q, want %q", got, want)
	}
}

func TestMarkQuestions(t *testing.T) {
	for in, want := range map[string]string{
		"コピーしましたか。":      "コピーしましたか？",
		"何をしますか":         "何をしますか？",
		"行きますか。はい、行きます。": "行きますか？はい、行きます。",
		"行きますか？":         "行きますか？",
		"行くつもりだったんですけど。": "行くつもりだったんですけど。",
		"ごめんなさい。行けません。":  "ごめんなさい。行けません。",
	} {
		if got := markQuestions(in); got != want {
			t.Errorf("markQuestions(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestPause(t *testing.T) {
	p := pauses{Speakers: 0.5, Narrator: 1.2}
	n, f, m := line{Speaker: narrator}, line{Speaker: "女"}, line{Speaker: "男"}
	for _, tt := range []struct {
		a, b line
		want float64
	}{{n, f, 1.2}, {f, m, 0.5}, {m, f, 0.5}, {m, n, 1.2}, {n, n, 1.2}} {
		if got := pause(tt.a, tt.b, p); got != tt.want {
			t.Errorf("pause(%s, %s) = %v, want %v", tt.a.Speaker, tt.b.Speaker, got, tt.want)
		}
	}
}

func TestLoadVoices(t *testing.T) {
	dir := t.TempDir()
	write := func(s string) string {
		p := filepath.Join(dir, "voices.yaml")
		if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}

	v, err := loadVoices(write("speakers:\n  narrator: A\n  女: B/ノーマル\npauses:\n  end: 5\n"))
	if err != nil {
		t.Fatal(err)
	}
	if v.Speed != 1 || v.Pauses.Speakers != defaultPauses.Speakers || v.Pauses.End != 5 {
		t.Errorf("defaults not applied: %+v", v)
	}
	if !v.labels()["女"] || !v.labels()[narrator] {
		t.Errorf("labels = %v", v.labels())
	}
	if len(v.chimeFreqs) != 2 || !v.RisingQuestions {
		t.Errorf("defaults: chime %v, rising questions %v", v.chimeFreqs, v.RisingQuestions)
	}
	if v, err := loadVoices(write("speakers:\n  narrator: A\nchime: []\n")); err != nil || len(v.chimeFreqs) != 0 {
		t.Errorf("chime: [] should turn it off: %v, %v", v.chimeFreqs, err)
	}

	for _, bad := range []string{"speakers:\n  女: B\n", "speakers:\n  narrator: A\nspeed: 0\n", "speakers:\n  narrator: A\npauses:\n  end: -1\n", "speakers:\n  narrator: A\nchime: [X5]\n"} {
		if _, err := loadVoices(write(bad)); err == nil {
			t.Errorf("loadVoices(%q) accepted invalid config", bad)
		}
	}
	if _, err := loadVoices(filepath.Join(dir, "missing.yaml")); err == nil || !strings.Contains(err.Error(), "voices.example.yaml") {
		t.Errorf("missing file error should point to the example: %v", err)
	}
}

func TestResolveVoice(t *testing.T) {
	var speakers []engineSpeaker
	speakers = append(speakers, engineSpeaker{Name: "白上虎太郎"}, engineSpeaker{Name: "空"})
	speakers[0].Styles = append(speakers[0].Styles,
		struct {
			Name string `json:"name"`
			ID   int    `json:"id"`
		}{"ふつう", 12},
		struct {
			Name string `json:"name"`
			ID   int    `json:"id"`
		}{"わーい", 32})

	for _, tt := range []struct {
		spec    string
		want    voice
		wantErr string
	}{
		{"白上虎太郎", voice{"白上虎太郎", "ふつう", 12}, ""},
		{"白上虎太郎/わーい", voice{"白上虎太郎", "わーい", 32}, ""},
		{" 白上虎太郎 / わーい ", voice{"白上虎太郎", "わーい", 32}, ""},
		{"白上虎太郎/おこ", voice{}, "no style"},
		{"空", voice{}, "no styles"},
		{"だれか", voice{}, "not installed"},
	} {
		got, err := resolveVoice(tt.spec, speakers)
		if tt.wantErr != "" {
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("resolveVoice(%q) error = %v, want %q", tt.spec, err, tt.wantErr)
			}
			continue
		}
		if err != nil || got != tt.want {
			t.Errorf("resolveVoice(%q) = %+v, %v; want %+v", tt.spec, got, err, tt.want)
		}
	}
}

// testWAV builds a 16-bit mono PCM WAV with the given samples and an extra
// chunk before the data, as real files may have.
func testWAV(rate int, samples ...int16) []byte {
	var data bytes.Buffer
	for _, s := range samples {
		_ = binary.Write(&data, binary.LittleEndian, s)
	}
	var fmtChunk bytes.Buffer
	for _, v := range []any{uint16(1), uint16(1), uint32(rate), uint32(rate * 2), uint16(2), uint16(16)} {
		_ = binary.Write(&fmtChunk, binary.LittleEndian, v)
	}
	var b bytes.Buffer
	b.WriteString("RIFF")
	_ = binary.Write(&b, binary.LittleEndian, uint32(4+8+fmtChunk.Len()+8+3+1+8+data.Len()))
	b.WriteString("WAVEfmt ")
	_ = binary.Write(&b, binary.LittleEndian, uint32(fmtChunk.Len()))
	b.Write(fmtChunk.Bytes())
	b.WriteString("LIST")
	_ = binary.Write(&b, binary.LittleEndian, uint32(3))
	b.Write([]byte{1, 2, 3, 0}) // odd size, padded
	b.WriteString("data")
	_ = binary.Write(&b, binary.LittleEndian, uint32(data.Len()))
	b.Write(data.Bytes())
	return b.Bytes()
}

func TestWAVJoiner(t *testing.T) {
	var j wavJoiner
	j.silence(1) // ignored before the first file: format unknown
	if err := j.add(testWAV(10, 1, 2)); err != nil {
		t.Fatal(err)
	}
	j.silence(0.3) // 3 frames at 10 Hz
	if err := j.add(testWAV(10, 3)); err != nil {
		t.Fatal(err)
	}
	if err := j.add(testWAV(20, 4)); err == nil {
		t.Error("joining different formats should fail")
	}

	fmtChunk, data, err := parseWAV(j.bytes())
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(fmtChunk, j.fmtChunk) {
		t.Error("fmt chunk changed")
	}
	want := []int16{1, 2, 0, 0, 0, 3}
	got := make([]int16, len(data)/2)
	_ = binary.Read(bytes.NewReader(data), binary.LittleEndian, got)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("samples = %v, want %v", got, want)
	}
}

func TestNoteFreq(t *testing.T) {
	for _, tt := range []struct {
		name string
		want float64
	}{{"A4", 440}, {"D5", 587.33}, {"B4", 493.88}, {"C#5", 554.37}, {"Db5", 554.37}, {"C4", 261.63}} {
		got, err := noteFreq(tt.name)
		if err != nil || math.Abs(got-tt.want) > 0.01 {
			t.Errorf("noteFreq(%q) = %.2f, %v; want %.2f", tt.name, got, err, tt.want)
		}
	}
	for _, bad := range []string{"", "H4", "D", "D9", "D0", "Dx5"} {
		if _, err := noteFreq(bad); err == nil {
			t.Errorf("noteFreq(%q) accepted", bad)
		}
	}
}

func TestChime(t *testing.T) {
	if chime(nil, 1000) != nil {
		t.Error("no notes should give no samples")
	}
	s := chime([]float64{587.33, 493.88}, 1000)
	if want := int(1000 * (chimeStep + chimeRing)); len(s) != want {
		t.Errorf("len = %d, want %d", len(s), want)
	}
	var peak int16
	for _, v := range s {
		peak = max(peak, v, -v)
	}
	// Without the fade-out the last sample would be near 3 % of the peak level.
	if last := s[len(s)-1]; max(last, -last) > 20 {
		t.Errorf("last sample = %d, want nearly 0 (fade-out)", last)
	}
	if limit := chimeLevel * 1.5 * math.MaxInt16; peak == 0 || float64(peak) > limit {
		t.Errorf("peak = %d, want between 1 and %.0f", peak, limit)
	}
}

func TestWAVJoinerSamplesStereo(t *testing.T) {
	stereo := testWAV(10, 0, 0)
	binary.LittleEndian.PutUint16(stereo[22:24], 2) // channels
	binary.LittleEndian.PutUint16(stereo[32:34], 4) // block align
	var j wavJoiner
	j.samples([]int16{9}) // ignored: format unknown
	if err := j.useFormatOf(stereo); err != nil {
		t.Fatal(err)
	}
	j.samples([]int16{7, -7})
	got := make([]int16, j.data.Len()/2)
	_ = binary.Read(bytes.NewReader(j.data.Bytes()), binary.LittleEndian, got)
	if want := []int16{7, 7, -7, -7}; !reflect.DeepEqual(got, want) {
		t.Errorf("samples = %v, want %v (no data from useFormatOf, each sample on both channels)", got, want)
	}
}

func TestParseWAVRejects(t *testing.T) {
	good := testWAV(10, 1)
	for name, b := range map[string][]byte{
		"empty":     nil,
		"not riff":  append([]byte("RIFX"), good[4:]...),
		"truncated": good[:len(good)-1],
	} {
		if _, _, err := parseWAV(b); err == nil {
			t.Errorf("%s: parseWAV accepted bad input", name)
		}
	}
}

func TestFindJobs(t *testing.T) {
	dir := t.TempDir()
	sets, media := filepath.Join(dir, "sets"), filepath.Join(dir, "media")
	for _, d := range []string{sets, media} {
		if err := os.Mkdir(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	set := `schema: 1
title: T
level: N4
section: listening
default_language: en
questions:
  - id: 0000000000000000000001
    audio: { file: a.mp3, transcript: "女：はい。" }
    prompt: "?"
    options: ["1", "2", "3"]
    answer: 1
    reference: "VOICEVOX:B"
  - id: 0000000000000000000002
    audio: { file: b.mp3, transcript: "女：いいえ。" }
    prompt: "?"
    options: ["1", "2", "3"]
    answer: 1
  - id: 0000000000000000000003
    audio: { file: c.mp3 }
    prompt: "?"
    options: ["1", "2", "3"]
    answer: 1
`
	if err := os.WriteFile(filepath.Join(sets, "s.yaml"), []byte(set), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(media, "b.mp3"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	files := func(jobs []job) []string {
		var f []string
		for _, j := range jobs {
			f = append(f, j.file)
		}
		return f
	}
	jobs, notes := findJobs(sets, media, options{})
	if got := files(jobs); !reflect.DeepEqual(got, []string{"a.mp3"}) {
		t.Errorf("jobs = %v, want [a.mp3] (b exists, c has no transcript); notes %v", got, notes)
	}
	jobs, _ = findJobs(sets, media, options{force: true})
	if got := files(jobs); !reflect.DeepEqual(got, []string{"a.mp3", "b.mp3"}) {
		t.Errorf("with force: jobs = %v", got)
	}
	jobs, _ = findJobs(sets, media, options{force: true, only: "0000000000000000000002"})
	if got := files(jobs); !reflect.DeepEqual(got, []string{"b.mp3"}) {
		t.Errorf("with only: jobs = %v", got)
	}

	var out strings.Builder
	cfg := voicesFile{Speakers: map[string]string{narrator: "A", "女": "B/ノーマル"}}
	jobs, _ = findJobs(sets, media, options{force: true})
	checkCredits(&out, jobs, cfg, cfg.labels(), false)
	if s := out.String(); strings.Contains(s, "0000000000000000000001") || !strings.Contains(s, "0000000000000000000002") {
		t.Errorf("credit check output:\n%s", s)
	}
}
