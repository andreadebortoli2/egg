package editor

import (
	"strings"

	"github.com/andreadebortoli2/egg/internal/buffer"
)

// maxGuide limita quante righe si guardano sopra e sotto il cursore.
const maxGuide = 5000

// guide è la linea verticale del blocco in cui sta il cursore.
type guide struct {
	col      int // colonna visiva
	from, to int // prima e ultima riga; to < from se non c'è
	line     int // riga del cursore e versione del testo per cui vale
	version  uint64
	known    bool
}

// at dice in quale colonna passa la linea sulla riga l, -1 se non passa.
func (g guide) at(l int) int {
	if l < g.from || l > g.to {
		return -1
	}
	return g.col
}

// indentOf è la colonna del primo carattere, -1 per una riga vuota.
func indentOf(s string) int {
	for i := range len(s) {
		if s[i] == '\t' {
			n := len(s) - len(strings.TrimLeft(s, " \t"))
			if n == len(s) {
				return -1
			}
			return buffer.VisualCol(s, n)
		}
		if s[i] != ' ' {
			return i
		}
	}
	return -1
}

// closes dice se la riga chiude un blocco aperto prima.
func closes(s string) bool {
	s = strings.TrimLeft(s, " \t")
	return s != "" && strings.ContainsRune("})]", rune(s[0])) || strings.HasPrefix(s, "</") || strings.HasPrefix(s, "end") && buffer.WholeWord(s, 0, 3)
}

func (e *Editor) currentGuide() guide {
	head := e.Buf.Primary().Head.Line
	if g := e.guide; g.known && g.line == head && g.version == e.Buf.Version() {
		return g
	}
	e.guide = e.findGuide(head)
	e.guide.line, e.guide.version, e.guide.known = head, e.Buf.Version(), true
	return e.guide
}

func (e *Editor) findGuide(head int) guide {
	none := guide{to: -1}
	first, last := max(0, head-maxGuide), min(e.Buf.LineCount()-1, head+maxGuide)
	// indentazione della riga scritta più vicina, in una direzione
	near := func(step int) int {
		for l := head + step; l >= first && l <= last; l += step {
			if n := indentOf(e.Buf.Line(l)); n >= 0 {
				return n
			}
		}
		return -1
	}
	cur := indentOf(e.Buf.Line(head))
	up, down := head, head // righe del blocco
	col := -1
	switch {
	case cur < 0:
		cur = max(near(-1), near(1))
	case near(1) > cur: // la riga apre un blocco
		col, up, down = cur, head+1, head+1
	case near(-1) > cur && closes(e.Buf.Line(head)):
		col, up, down = cur, head-1, head-1
	}
	if col < 0 { // il blocco è quello della riga sopra meno indentata
		if cur <= 0 {
			return none
		}
		for l := head - 1; l >= first; l-- {
			if n := indentOf(e.Buf.Line(l)); n >= 0 && n < cur {
				col = n
				break
			}
		}
		if col < 0 {
			return none
		}
	}
	inside := func(l int) bool {
		n := indentOf(e.Buf.Line(l))
		return n < 0 || n > col
	}
	for up > first && inside(up-1) {
		up--
	}
	for down < last && inside(down+1) {
		down++
	}
	// le righe vuote in fondo contano solo se poi il blocco si chiude
	if down == e.Buf.LineCount()-1 || !closes(e.Buf.Line(down+1)) {
		for down > up && indentOf(e.Buf.Line(down)) < 0 {
			down--
		}
	}
	return guide{col: col, from: up, to: down}
}
