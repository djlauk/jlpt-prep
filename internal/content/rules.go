package content

import (
	"path"
	"regexp"
	"strings"
)

var idPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9-]{2,63}$`)

// ValidID reports whether id matches the accepted ID pattern.
func ValidID(id string) bool { return idPattern.MatchString(id) }

// Media kinds and their allowed file extensions.
var (
	ImageExtensions = []string{".png", ".jpg", ".jpeg", ".webp", ".svg"}
	AudioExtensions = []string{".mp3", ".ogg"}
)

const maxMediaNameLen = 200

var mediaNamePattern = regexp.MustCompile(`^[A-Za-z0-9_-][A-Za-z0-9._-]*$`)

// ValidMediaName reports whether name is a plain media file name: no
// folders, no leading dot, only safe characters, lowercase extension from
// one of the allowed lists. It is also the guard against path traversal.
func ValidMediaName(name string) bool {
	if len(name) > maxMediaNameLen || !mediaNamePattern.MatchString(name) || strings.Contains(name, "..") {
		return false
	}
	ext := path.Ext(name)
	return ext != "" && len(ext) < len(name) &&
		(contains(ImageExtensions, ext) || contains(AudioExtensions, ext))
}

// ValidLanguage reports whether code is an ISO 639-1 code.
func ValidLanguage(code string) bool { return iso6391[code] }

// iso6391 holds all ISO 639-1 codes.
var iso6391 = func() map[string]bool {
	codes := strings.Fields(`
aa ab ae af ak am an ar as av ay az ba be bg bh bi bm bn bo br bs ca ce ch co
cr cs cu cv cy da de dv dz ee el en eo es et eu fa ff fi fj fo fr fy ga gd gl
gn gu gv ha he hi ho hr ht hu hy hz ia id ie ig ii ik io is it iu ja jv ka kg
ki kj kk kl km kn ko kr ks ku kv kw ky la lb lg li ln lo lt lu lv mg mh mi mk
ml mn mr ms mt my na nb nd ne ng nl nn no nr nv ny oc oj om or os pa pi pl ps
pt qu rm rn ro ru rw sa sc sd se sg si sk sl sm sn so sq sr ss st su sv sw ta
te tg th ti tk tl tn to tr ts tt tw ty ug uk ur uz ve vi vo wa wo xh yi yo za
zh zu`)
	m := make(map[string]bool, len(codes))
	for _, c := range codes {
		m[c] = true
	}
	return m
}()
