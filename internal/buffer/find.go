package buffer

import (
	"slices"
	"unicode/utf8"
)

// FindOptions restringe una ricerca.
type FindOptions struct {
	Case bool // distingue maiuscole e minuscole
	Word bool // solo parole intere
}

// WholeWord dice se s[from:to] non è un pezzo di una parola più lunga.
func WholeWord(s string, from, to int) bool {
	if from > 0 {
		if r, _ := utf8.DecodeLastRuneInString(s[:from]); class(r) == 1 {
			return false
		}
	}
	if to < len(s) {
		if r, _ := utf8.DecodeRuneInString(s[to:]); class(r) == 1 {
			return false
		}
	}
	return true
}

// Find cerca q in tutto il testo.
func (b *Buffer) Find(q string, opt FindOptions) []Match {
	ms := b.FindAll(q, !opt.Case)
	if !opt.Word {
		return ms
	}
	return slices.DeleteFunc(ms, func(m Match) bool {
		if m.Start.Line == m.End.Line {
			return !WholeWord(b.lines[m.Start.Line], m.Start.Col, m.End.Col)
		}
		return !WholeWord(b.lines[m.Start.Line], m.Start.Col, len(b.lines[m.Start.Line])) || !WholeWord(b.lines[m.End.Line], 0, m.End.Col)
	})
}
