package buffer

import (
	"unicode"
	"unicode/utf8"

	"github.com/rivo/uniseg"
)

// TabWidth è la larghezza con cui si disegnano i tab.
const TabWidth = 4

// NextCluster restituisce la lunghezza in byte del carattere all'inizio di s e
// la sua larghezza in celle, partendo dalla colonna visiva col.
func NextCluster(s string, col int) (size, width int) {
	c := s[0]
	if c == '\t' {
		return 1, TabWidth - col%TabWidth
	}
	if c < 0x80 && (len(s) == 1 || s[1] < 0x80) {
		return 1, 1 // i caratteri di controllo si disegnano come un simbolo
	}
	cluster, _, w, _ := uniseg.FirstGraphemeClusterInString(s, -1)
	return len(cluster), max(w, 1)
}

func nextCol(s string, col int) int {
	n, _ := NextCluster(s[col:], 0)
	return col + n
}

func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			return false
		}
	}
	return true
}

func prevCol(s string, col int) int {
	if s[col-1] < 0x80 && (col == len(s) || s[col] < 0x80) {
		return col - 1
	}
	last := 0
	for i := 0; i < col; i = nextCol(s, i) {
		last = i
	}
	return last
}

// snap porta col all'inizio del carattere che la contiene.
func snap(s string, col int) int {
	if col == 0 || col == len(s) || s[col] < 0x80 && s[col-1] < 0x80 {
		return col
	}
	i := 0
	for i < col {
		n := nextCol(s, i)
		if n > col {
			return i
		}
		i = n
	}
	return i
}

// VisualCol converte una colonna in byte in una colonna sullo schermo.
func VisualCol(s string, col int) int {
	v := 0
	for i := 0; i < col && i < len(s); {
		n, w := NextCluster(s[i:], v)
		i += n
		v += w
	}
	return v
}

// ByteCol converte una colonna sullo schermo in una colonna in byte.
func ByteCol(s string, visual int) int {
	v := 0
	for i := 0; i < len(s); {
		n, w := NextCluster(s[i:], v)
		if v+w > visual {
			if visual-v > w/2 {
				return i + n
			}
			return i
		}
		i += n
		v += w
	}
	return len(s)
}

func (b *Buffer) left(p Pos) Pos {
	if p.Col > 0 {
		return Pos{p.Line, prevCol(b.lines[p.Line], p.Col)}
	}
	if p.Line > 0 {
		return Pos{p.Line - 1, len(b.lines[p.Line-1])}
	}
	return p
}

func (b *Buffer) right(p Pos) Pos {
	if p.Col < len(b.lines[p.Line]) {
		return Pos{p.Line, nextCol(b.lines[p.Line], p.Col)}
	}
	if p.Line < len(b.lines)-1 {
		return Pos{p.Line + 1, 0}
	}
	return p
}

func class(r rune) int {
	switch {
	case unicode.IsSpace(r):
		return 0
	case r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r):
		return 1
	}
	return 2
}

func (b *Buffer) wordLeft(p Pos) Pos {
	if p.Col == 0 {
		return b.left(p)
	}
	s, i := b.lines[p.Line], p.Col
	back := func(c int) {
		for i > 0 {
			r, n := utf8.DecodeLastRuneInString(s[:i])
			if class(r) != c {
				return
			}
			i -= n
		}
	}
	back(0)
	if i > 0 {
		r, _ := utf8.DecodeLastRuneInString(s[:i])
		back(class(r))
	}
	return Pos{p.Line, i}
}

func (b *Buffer) wordRight(p Pos) Pos {
	s, i := b.lines[p.Line], p.Col
	if i == len(s) {
		return b.right(p)
	}
	fwd := func(c int) {
		for i < len(s) {
			r, n := utf8.DecodeRuneInString(s[i:])
			if class(r) != c {
				return
			}
			i += n
		}
	}
	fwd(0)
	if i < len(s) {
		r, _ := utf8.DecodeRuneInString(s[i:])
		fwd(class(r))
	}
	return Pos{p.Line, i}
}

// wordAt restituisce la parola che contiene o tocca p.
func (b *Buffer) wordAt(p Pos) (Pos, Pos) {
	s := b.lines[p.Line]
	lo, hi := p.Col, p.Col
	for lo > 0 {
		r, n := utf8.DecodeLastRuneInString(s[:lo])
		if class(r) != 1 {
			break
		}
		lo -= n
	}
	for hi < len(s) {
		r, n := utf8.DecodeRuneInString(s[hi:])
		if class(r) != 1 {
			break
		}
		hi += n
	}
	return Pos{p.Line, lo}, Pos{p.Line, hi}
}

// SelectWord seleziona la parola in p (doppio clic).
func (b *Buffer) SelectWord(p Pos) { b.Select(b.wordAt(b.clamp(p))) }

func indentLen(s string) int {
	i := 0
	for i < len(s) && (s[i] == ' ' || s[i] == '\t') {
		i++
	}
	return i
}

type Motion int

const (
	Left Motion = iota
	Right
	WordLeft
	WordRight
	Home
	End
	DocStart
	DocEnd
)

// Move sposta tutti i cursori; con extend allunga le selezioni.
func (b *Buffer) Move(m Motion, extend bool) {
	sels := make([]Sel, len(b.sels))
	for i, s := range b.sels {
		h := s.Head
		start, end := s.Range()
		switch m {
		case Left:
			if h = b.left(h); !extend && !s.Empty() {
				h = start
			}
		case Right:
			if h = b.right(h); !extend && !s.Empty() {
				h = end
			}
		case WordLeft:
			h = b.wordLeft(h)
		case WordRight:
			h = b.wordRight(h)
		case Home:
			if ind := indentLen(b.lines[h.Line]); h.Col != ind {
				h.Col = ind
			} else {
				h.Col = 0
			}
		case End:
			h.Col = len(b.lines[h.Line])
		case DocStart:
			h = Pos{}
		case DocEnd:
			h = Pos{len(b.lines) - 1, len(b.lines[len(b.lines)-1])}
		}
		sels[i] = moved(s, h, extend)
	}
	b.setSels(sels, b.primary)
	b.lastKind = kindOther
}

func moved(s Sel, h Pos, extend bool) Sel {
	if extend {
		return Sel{s.Anchor, h}
	}
	return Sel{h, h}
}

// MoveLines sposta i cursori di delta righe mantenendo la colonna visiva.
func (b *Buffer) MoveLines(delta int, extend bool) {
	goals := b.goals
	if len(goals) != len(b.sels) {
		goals = make([]int, len(b.sels))
		for i, s := range b.sels {
			goals[i] = VisualCol(b.lines[s.Head.Line], s.Head.Col)
		}
	}
	sels := make([]Sel, len(b.sels))
	for i, s := range b.sels {
		l := s.Head.Line + delta
		var h Pos
		switch {
		case l < 0:
			h = Pos{}
		case l >= len(b.lines):
			h = Pos{len(b.lines) - 1, len(b.lines[len(b.lines)-1])}
		default:
			h = Pos{l, ByteCol(b.lines[l], goals[i])}
		}
		sels[i] = moved(s, h, extend)
	}
	b.setSels(sels, b.primary)
	if len(b.sels) == len(goals) {
		b.goals = goals
	}
	b.lastKind = kindOther
}

func (b *Buffer) SelectAll() {
	l := len(b.lines) - 1
	b.Select(Pos{}, Pos{l, len(b.lines[l])})
}
