package content

import (
	"strings"
	"testing"
)

func TestCheckFurigana(t *testing.T) {
	tests := []struct {
		in      string
		wantErr string // substring; "" means valid
	}{
		{"", ""},
		{"ひらがなだけ", ""},
		{"漢字[かんじ]", ""},
		{"食[た]べる", ""},
		{"大学[だいがく]生[せい]", ""},
		{"日本語[にほんご]を勉強[べんきょう]します", ""},
		{"時々[ときどき]", ""},
		{"三ヶ月[さんかげつ]", ""},
		{"コーヒー[こーひー]", "must directly follow a kanji"},
		{"東京[トウキョウ]", ""},
		{"お茶[ちゃ]", ""},
		{`\[注\] 漢字[かんじ]`, ""},
		{`配列\[0\]`, ""},
		{"漢字［かんじ］", ""}, // full-width brackets are plain text
		{"[かんじ]", "must directly follow a kanji"},
		{"ひらがな[ひらがな]", "must directly follow a kanji"},
		{"漢字[かんじ][かんじ]", "must directly follow a kanji"},
		{`漢字\[かんじ]`, "without opening"},
		{"漢字[]", "reading is empty"},
		{"漢字[kanji]", "only hiragana"},
		{"漢字[かん じ]", "only hiragana"},
		{"漢字[かんじ", "without closing"},
		{"漢字[か[ん]じ]", "nested"},
		{"漢字]", "without opening"},
	}
	for _, tt := range tests {
		err := CheckFurigana(tt.in)
		switch {
		case tt.wantErr == "" && err != nil:
			t.Errorf("CheckFurigana(%q) = %v, want nil", tt.in, err)
		case tt.wantErr != "" && err == nil:
			t.Errorf("CheckFurigana(%q) = nil, want error containing %q", tt.in, tt.wantErr)
		case tt.wantErr != "" && !strings.Contains(err.Error(), tt.wantErr):
			t.Errorf("CheckFurigana(%q) = %v, want error containing %q", tt.in, err, tt.wantErr)
		}
	}
}
