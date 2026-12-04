package web

import (
	"crypto/sha256"
	"encoding/base64"
	"io/fs"
	"path"
	"regexp"
	"strings"
)

var (
	scriptBlock = regexp.MustCompile(`(?s)<script>(.*?)</script>`)
	styleBlock  = regexp.MustCompile(`(?s)<style>(.*?)</style>`)
)

func Hashes(fsys fs.FS) (scripts, styles string, err error) {
	var s, c []string
	err = fs.WalkDir(fsys, ".", func(name string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil || d.IsDir() || path.Ext(name) != ".html" {
			return walkErr
		}
		raw, readErr := fs.ReadFile(fsys, name)
		if readErr != nil {
			return readErr
		}
		s = append(s, hashes(scriptBlock, string(raw))...)
		c = append(c, hashes(styleBlock, string(raw))...)
		return nil
	})
	return strings.Join(s, " "), strings.Join(c, " "), err
}

func hashes(re *regexp.Regexp, html string) []string {
	var out []string
	for _, m := range re.FindAllStringSubmatch(html, -1) {
		sum := sha256.Sum256([]byte(m[1]))
		out = append(out, "'sha256-"+base64.StdEncoding.EncodeToString(sum[:])+"'")
	}
	return out
}
