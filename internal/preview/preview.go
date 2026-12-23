// Package preview mostra in sola lettura i file che non si modificano come
// testo, o un loro altro aspetto: scheda, tabella, Markdown formattato.
package preview

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/andreadebortoli2/egg/internal/buffer"
)

// View è ciò che occupa il posto dell'editor.
type View interface {
	Lines(w, h int, on bool) []string
	Key(name string) bool
	Click(x, y int)
	Scroll(dy, dx int)
	SetFind(q string, opt buffer.FindOptions)
	FindNext(back bool)
	FindCount() (cur, total int)
	Status() (left, right string)
}

type Kind int

const (
	None Kind = iota
	Sheet
	Markdown
)

func ext(path string) string { return strings.ToLower(filepath.Ext(path)) }

func isBook(path string) bool {
	return slices.Contains([]string{".xlsx", ".xlsm", ".xltx", ".xltm"}, ext(path))
}

func isCSV(path string) bool { return slices.Contains([]string{".csv", ".tsv"}, ext(path)) }

// KindOf dice quale altra vista esiste per un file.
func KindOf(path string) Kind {
	switch {
	case isBook(path), isCSV(path):
		return Sheet
	case slices.Contains([]string{".md", ".markdown", ".mdown", ".mkd"}, ext(path)):
		return Markdown
	}
	return None
}

func clamp(v, lo, hi int) int { return max(lo, min(v, hi)) }
