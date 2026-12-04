package ingest

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"

	mediapg "github.com/Johncode248/Movie-Personalizer/project/common/media"
)

func BuildText(m mediapg.Media) string {
	var b strings.Builder
	kind := "Movie"
	if m.MediaType == mediapg.MediaTV {
		kind = "TV series"
	}
	b.WriteString(kind + ": " + m.Title)
	if len(m.ReleaseDate) >= 4 {
		b.WriteString(" (" + m.ReleaseDate[:4] + ")")
	}
	b.WriteString(".")
	if m.Tagline != "" {
		b.WriteString(" " + m.Tagline + ".")
	}
	if len(m.Genres) > 0 {
		names := make([]string, len(m.Genres))
		for i, g := range m.Genres {
			names[i] = g.Name
		}
		b.WriteString(" Genres: " + strings.Join(names, ", ") + ".")
	}
	if len(m.Keywords) > 0 {
		b.WriteString(" Keywords: " + strings.Join(m.Keywords, ", ") + ".")
	}
	b.WriteString(" " + strings.TrimSpace(m.Overview))
	return b.String()
}

func ContentHash(text string) string {
	sum := sha256.Sum256([]byte(text))
	return hex.EncodeToString(sum[:])
}
