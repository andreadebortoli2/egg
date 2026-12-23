package editor

import (
	"path/filepath"
	"strings"
)

type marks struct{ open, end string }

var (
	slashes  = marks{"//", ""}
	hash     = marks{"#", ""}
	dashes   = marks{"--", ""}
	markup   = marks{"<!--", "-->"}
	cssBlock = marks{"/*", "*/"}
	blade    = marks{"{{--", "--}}"}
)

var commentMarks = func() map[string]marks {
	out := map[string]marks{".css": cssBlock, ".ini": {";", ""}, ".bat": {"REM", ""}, ".cmd": {"REM", ""}}
	for m, exts := range map[marks]string{
		slashes: ".go .mod .js .mjs .cjs .jsx .ts .mts .cts .tsx .php .java .c .h .cpp .cc .hpp .cs .rs .kt .swift .dart .scss .sass .less .json .jsonc",
		hash:    ".py .pyi .rb .sh .bash .zsh .fish .yml .yaml .toml .conf .cfg .ps1 .psm1 .tf .pl .r .env .gitignore .gitattributes .dockerignore .editorconfig .htaccess .npmrc",
		dashes:  ".sql .lua",
		markup:  ".html .htm .xml .xsd .svg .md .vue .svelte",
	} {
		for e := range strings.FieldsSeq(exts) {
			out[e] = m
		}
	}
	return out
}()

// CommentMarks dice come si commenta la riga line di un file; ok è falso se
// il tipo non è noto. Dentro <script> e <style> vale il loro linguaggio.
func CommentMarks(path string, lines []string, line int) (open, end string, ok bool) {
	name := strings.ToLower(filepath.Base(path))
	m, ok := commentMarks[filepath.Ext(name)]
	switch {
	case strings.HasSuffix(name, ".blade.php"):
		m = blade
	case name == "dockerfile", name == "makefile", strings.HasPrefix(name, ".env."):
		m, ok = hash, true
	}
	if m == markup || m == blade {
	scan:
		for i := min(line, len(lines)) - 1; i >= 0; i-- {
			l := strings.ToLower(lines[i])
			best := -1
			var found marks
			for tag, x := range map[string]marks{"<script": slashes, "<style": cssBlock, "</script": {}, "</style": {}} {
				if j := strings.LastIndex(l, tag); j > best {
					best, found = j, x
				}
			}
			switch {
			case best < 0:
			case found == marks{}:
				break scan
			default:
				m = found
				break scan
			}
		}
	}
	return m.open, m.end, ok
}
