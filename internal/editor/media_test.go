package editor

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var (
	pngData  = []byte("\x89PNG\r\n\x1a\n rest of a png")
	pngData2 = []byte("\x89PNG\r\n\x1a\n another png")
	mp3Data  = []byte("ID3\x04 fake mp3")
	svgData  = []byte(`<?xml version="1.0"?><svg xmlns="http://www.w3.org/2000/svg"><rect width="1" height="1"/></svg>`)
)

func TestMediaListsUsersAndOrphans(t *testing.T) {
	f := newFixture(t, map[string]string{"syntax.yaml": "a: [\n"})
	if err := os.WriteFile(filepath.Join(f.media(), "orphan.png"), pngData, 0o644); err != nil {
		t.Fatal(err)
	}
	list, err := f.ed.Media()
	if err != nil {
		t.Fatal(err)
	}
	byName := map[string]MediaFile{}
	for _, m := range list.Files {
		byName[m.Name] = m
	}
	if m := byName["orphan.png"]; m.Kind != "image" || len(m.UsedBy) != 0 || m.Size != int64(len(pngData)) {
		t.Fatalf("orphan = %+v", m)
	}
	audio := byName["sample-listening-01.mp3"]
	if audio.Kind != "audio" || len(audio.UsedBy) != 1 || audio.UsedBy[0].Set != "sample-n4.yaml" || audio.UsedBy[0].ID == "" {
		t.Fatalf("audio = %+v", audio)
	}
	if len(list.Unscanned) != 1 || list.Unscanned[0] != "syntax.yaml" {
		t.Fatalf("unscanned = %v", list.Unscanned)
	}
}

func TestBrokenItemStillUsesMedia(t *testing.T) {
	f := newFixture(t, map[string]string{"b.yaml": `schema: 1
title: B
level: N4
default_language: en
questions:
  - id: broken-q
    section: reading
    image: { file: kept.png }
    options: [a]
    answer: 7
`})
	if err := os.WriteFile(filepath.Join(f.media(), "kept.png"), pngData, 0o644); err != nil {
		t.Fatal(err)
	}
	var bad *BadRequestError
	if err := f.ed.DeleteMedia("kept.png"); !errors.As(err, &bad) {
		t.Fatalf("err = %v, want BadRequestError (in use)", err)
	}
}

func TestDeleteMedia(t *testing.T) {
	f := newFixture(t, nil)
	p := filepath.Join(f.media(), "orphan.png")
	if err := os.WriteFile(p, pngData, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := f.ed.DeleteMedia("orphan.png"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(p); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("file still there")
	}
	if err := f.ed.DeleteMedia("orphan.png"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("second delete: err = %v", err)
	}
	var bad *BadRequestError
	if err := f.ed.DeleteMedia("sample-map.svg"); !errors.As(err, &bad) {
		t.Fatalf("used file: err = %v", err)
	}
}

func TestDeleteMediaRefusedWhileSetsUnscanned(t *testing.T) {
	f := newFixture(t, map[string]string{"syntax.yaml": "a: [\n"})
	if err := os.WriteFile(filepath.Join(f.media(), "orphan.png"), pngData, 0o644); err != nil {
		t.Fatal(err)
	}
	var ro *ReadOnlyError
	if err := f.ed.DeleteMedia("orphan.png"); !errors.As(err, &ro) {
		t.Fatalf("err = %v, want ReadOnlyError", err)
	}
}

func TestUploadAndConflicts(t *testing.T) {
	f := newFixture(t, nil)
	res, err := f.ed.Upload("park.png", bytes.NewReader(pngData), ConflictFail)
	if err != nil || res.Name != "park.png" || res.Reused {
		t.Fatalf("upload: %+v %v", res, err)
	}
	// Same content again: reused, nothing written.
	if res, err := f.ed.Upload("park.png", bytes.NewReader(pngData), ConflictFail); err != nil || !res.Reused {
		t.Fatalf("same content: %+v %v", res, err)
	}
	// Different content: conflict with a suggestion, file unchanged.
	var ce *MediaConflictError
	if _, err := f.ed.Upload("park.png", bytes.NewReader(pngData2), ConflictFail); !errors.As(err, &ce) || ce.Suggestion != "park-2.png" {
		t.Fatalf("conflict: err = %v", err)
	}
	if got, _ := os.ReadFile(filepath.Join(f.media(), "park.png")); !bytes.Equal(got, pngData) {
		t.Fatal("existing file overwritten")
	}
	if res, err := f.ed.Upload("park.png", bytes.NewReader(pngData2), ConflictRename); err != nil || res.Name != "park-2.png" {
		t.Fatalf("rename: %+v %v", res, err)
	}
	if res, err := f.ed.Upload("park.png", bytes.NewReader(pngData2), ConflictReplace); err != nil || res.Name != "park.png" {
		t.Fatalf("replace: %+v %v", res, err)
	}
	if got, _ := os.ReadFile(filepath.Join(f.media(), "park.png")); !bytes.Equal(got, pngData2) {
		t.Fatal("replace did not replace")
	}
}

func TestUploadMakesMissingMediaValid(t *testing.T) {
	f := newFixture(t, map[string]string{"m.yaml": `schema: 1
title: M
level: N4
default_language: en
questions:
  - id: needs-pic
    section: reading
    prompt: x
    image: { file: later.png }
    options: [a, b, c]
    answer: 1
`})
	if findQuestion(f.store.Library(), "needs-pic") != nil {
		t.Fatal("question with missing image loaded")
	}
	if _, err := f.ed.Upload("later.png", bytes.NewReader(pngData), ConflictFail); err != nil {
		t.Fatal(err)
	}
	if findQuestion(f.store.Library(), "needs-pic") == nil {
		t.Fatal("library not reloaded after upload")
	}
}

func TestUploadRejectsMaliciousNames(t *testing.T) {
	f := newFixture(t, nil)
	for _, name := range []string{"../evil.png", `..\evil.png`, "/abs.png", `C:\x.png`, "sub/x.png", ".hidden.png",
		"x.PNG", "x.exe", "x.png.exe", "x", "", "a..png", "x y.png", "x.html"} {
		var bad *BadRequestError
		if _, err := f.ed.Upload(name, bytes.NewReader(pngData), ConflictFail); !errors.As(err, &bad) {
			t.Errorf("Upload(%q): err = %v, want BadRequestError", name, err)
		}
		if err := f.ed.DeleteMedia(name); !errors.As(err, &bad) {
			t.Errorf("DeleteMedia(%q): err = %v, want BadRequestError", name, err)
		}
	}
	if _, err := os.Stat(filepath.Join(f.dir, "evil.png")); err == nil {
		t.Fatal("file written outside media/")
	}
}

func TestUploadChecksContent(t *testing.T) {
	f := newFixture(t, nil)
	ok := map[string][]byte{
		"a.png": pngData, "a.jpg": {0xFF, 0xD8, 0xFF, 0xE0}, "a.jpeg": {0xFF, 0xD8, 0xFF, 0xDB},
		"a.webp": []byte("RIFF\x00\x00\x00\x00WEBPVP8 "), "a.ogg": []byte("OggS\x00"), "a.mp3": mp3Data,
		"b.mp3": {0xFF, 0xFB, 0x90, 0x00}, "a.svg": svgData,
	}
	for name, data := range ok {
		if _, err := f.ed.Upload(name, bytes.NewReader(data), ConflictFail); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	bad := map[string][]byte{
		"x.png": mp3Data, "x.jpg": pngData, "x.webp": []byte("RIFF\x00\x00\x00\x00WAVE"), "x.ogg": mp3Data,
		"x.mp3": []byte("<html>"), "x.svg": []byte("<html><body/></html>"),
		"s1.svg": []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`),
		"s2.svg": []byte(`<svg xmlns="http://www.w3.org/2000/svg" onload="alert(1)"/>`),
		"s3.svg": []byte(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:x="http://www.w3.org/1999/xlink"><a x:href="javascript:alert(1)"/></svg>`),
		"s4.svg": []byte(`<!DOCTYPE svg [<!ENTITY e "x">]><svg xmlns="http://www.w3.org/2000/svg"/>`),
		"s5.svg": []byte(`<svg xmlns="http://www.w3.org/2000/svg"><foreignObject/></svg>`),
		"s6.svg": []byte(`<svg`), "s7.svg": {},
	}
	for name, data := range bad {
		var br *BadRequestError
		if _, err := f.ed.Upload(name, bytes.NewReader(data), ConflictFail); !errors.As(err, &br) {
			t.Errorf("%s: err = %v, want BadRequestError", name, err)
		}
	}
}

func TestUploadSizeLimits(t *testing.T) {
	f := newFixture(t, nil)
	big := append(append([]byte{}, pngData...), bytes.Repeat([]byte{0}, MaxImageSize)...)
	var tl *TooLargeError
	if _, err := f.ed.Upload("big.png", bytes.NewReader(big), ConflictFail); !errors.As(err, &tl) {
		t.Fatalf("big image: err = %v", err)
	}
	// Audio may be larger than the image limit.
	audio := append(append([]byte{}, mp3Data...), bytes.Repeat([]byte{0}, MaxImageSize)...)
	if _, err := f.ed.Upload("long.mp3", bytes.NewReader(audio), ConflictFail); err != nil {
		t.Fatalf("audio over image limit: %v", err)
	}
}

func TestValidSetName(t *testing.T) {
	for name, want := range map[string]bool{
		"sample-n4.yaml": true, "Woche 3.yaml": true, "kurs.woche3.yml": true, "日本語.yaml": true,
		"../x.yaml": false, "a/b.yaml": false, `a\b.yaml`: false, "C:x.yaml": false, ".x.yaml": false,
		"x.txt": false, "x..yaml": false, " x.yaml": false, "x.yaml ": false, "a\x00.yaml": false,
		strings.Repeat("a", 200) + ".yaml": false,
	} {
		if got := ValidSetName(name); got != want {
			t.Errorf("ValidSetName(%q) = %v, want %v", name, got, want)
		}
	}
}
