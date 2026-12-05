package content

import (
	"io"
	"os"
	"path/filepath"
	"testing"
)

// TestSampleData loads a temporary copy of the shipped sample set
// (data/sets/sample-n4.yaml, data/media) and expects it to be complete and
// error-free. Other sets in data/sets are the user's and stay out.
func TestSampleData(t *testing.T) {
	src := filepath.Join("..", "..", "data")
	dst := t.TempDir()
	copyDir(t, filepath.Join(src, "media"), filepath.Join(dst, "media"))
	if err := os.MkdirAll(filepath.Join(dst, "sets"), 0o755); err != nil {
		t.Fatal(err)
	}
	copyFile(t, filepath.Join(src, "sets", "sample-n4.yaml"), filepath.Join(dst, "sets", "sample-n4.yaml"))
	lib := Load(filepath.Join(dst, "sets"), filepath.Join(dst, "media"))
	for _, p := range lib.Problems {
		t.Errorf("problem: %s", p)
	}
	set := lib.Set("sample-n4.yaml")
	if set == nil {
		t.Fatal("sample-n4.yaml not loaded")
	}

	perSection := map[string]int{}
	var ordering, readingGroup, listeningGroup int
	check := func(q Question) {
		perSection[q.Section]++
		if q.Format == FormatOrdering {
			ordering++
		}
		langs := map[string]bool{}
		for _, e := range q.Explanation {
			langs[e.Lang] = true
		}
		if !langs["en"] || !langs["de"] {
			t.Errorf("question %s: explanation needs en and de", q.ID)
		}
	}
	for _, q := range set.Questions {
		check(q)
	}
	for _, g := range set.Groups {
		for _, q := range g.Questions {
			check(q)
		}
		switch {
		case g.Section == SectionReading && g.Text != "" && len(g.Questions) >= 2:
			readingGroup++
		case g.Section == SectionListening && g.Audio != nil && g.Audio.Transcript != "":
			listeningGroup++
			for _, q := range g.Questions {
				if q.Shuffle {
					t.Errorf("listening question %s is shuffled", q.ID)
				}
			}
		}
	}
	for _, s := range Sections {
		if perSection[s] < 2 || perSection[s] > 3 {
			t.Errorf("section %s has %d questions, want 2 to 3", s, perSection[s])
		}
	}
	if ordering < 1 || readingGroup < 1 || listeningGroup < 1 {
		t.Errorf("ordering=%d readingGroup=%d listeningGroup=%d, want each >= 1", ordering, readingGroup, listeningGroup)
	}
}

func copyDir(t *testing.T, from, to string) {
	t.Helper()
	if err := os.MkdirAll(to, 0o755); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(from)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.Type().IsRegular() {
			copyFile(t, filepath.Join(from, e.Name()), filepath.Join(to, e.Name()))
		}
	}
}

func copyFile(t *testing.T, from, to string) {
	t.Helper()
	in, err := os.Open(from)
	if err != nil {
		t.Fatal(err)
	}
	defer in.Close()
	out, err := os.Create(to)
	if err != nil {
		t.Fatal(err)
	}
	_, err = io.Copy(out, in)
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		t.Fatal(err)
	}
}
