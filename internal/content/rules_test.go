package content

import "testing"

func TestValidID(t *testing.T) {
	valid := []string{"2xGOo3dBFXzPW7twepXxrN", "abc", "q-001", "A1-b2"}
	invalid := []string{"", "ab", "-abc", "a_b", "a b", "äbc", "a/b", string(make([]byte, 65))}
	for _, id := range valid {
		if !ValidID(id) {
			t.Errorf("ValidID(%q) = false", id)
		}
	}
	for _, id := range invalid {
		if ValidID(id) {
			t.Errorf("ValidID(%q) = true", id)
		}
	}
}

func TestValidMediaName(t *testing.T) {
	valid := []string{"a.mp3", "week3-listening_01.ogg", "map.PNG.png", "x.svg", "img.jpeg"}
	invalid := []string{
		"", "a", ".mp3", ".hidden.png", "a.MP3", "a.exe", "a.wav", "a.m4a",
		"../a.mp3", "..\\a.mp3", "sub/a.mp3", `sub\a.mp3`, "a..mp3", "/etc/a.png",
		"C:a.png", "a b.png", "ä.png", "a.mp3\x00.png",
	}
	for _, n := range valid {
		if !ValidMediaName(n) {
			t.Errorf("ValidMediaName(%q) = false", n)
		}
	}
	for _, n := range invalid {
		if ValidMediaName(n) {
			t.Errorf("ValidMediaName(%q) = true", n)
		}
	}
}

func TestValidLanguage(t *testing.T) {
	for _, c := range []string{"ja", "de", "en", "fr", "zh", "zu", "aa"} {
		if !ValidLanguage(c) {
			t.Errorf("ValidLanguage(%q) = false", c)
		}
	}
	for _, c := range []string{"jp", "", "JA", "de-CH", "eng", "xx"} {
		if ValidLanguage(c) {
			t.Errorf("ValidLanguage(%q) = true", c)
		}
	}
	if n := len(iso6391); n != 184 {
		t.Errorf("ISO 639-1 table has %d codes, want 184", n)
	}
}
