// Package buffer contiene il testo di un file, i cursori e la cronologia.
// Non dipende dall'interfaccia. Le colonne sono offset in byte nella riga.
package buffer

import (
	"slices"
	"strings"
)

// Pos è una posizione nel testo: riga e colonna (in byte), da zero.
type Pos struct{ Line, Col int }

func (p Pos) Before(q Pos) bool {
	return p.Line < q.Line || p.Line == q.Line && p.Col < q.Col
}

func minMax(a, b Pos) (Pos, Pos) {
	if b.Before(a) {
		return b, a
	}
	return a, b
}

// Sel è una selezione. Se Anchor e Head coincidono è un semplice cursore.
type Sel struct{ Anchor, Head Pos }

func (s Sel) Range() (Pos, Pos) { return minMax(s.Anchor, s.Head) }
func (s Sel) Empty() bool       { return s.Anchor == s.Head }

// Edit sostituisce il testo tra Start ed End con Text.
type Edit struct {
	Start, End Pos
	Text       string
}

type kind int

const (
	kindOther kind = iota
	kindType
	kindDelete
)

type op struct{ fwd, inv []Edit }

type step struct {
	ops           []op
	before, after []Sel
	beforePrimary int
	afterPrimary  int
}

type Buffer struct {
	lines   []string
	sels    []Sel // ordinate e senza sovrapposizioni, mai vuoto
	primary int
	goals   []int // colonna visiva da mantenere con su/giù, parallela a sels

	undo, redo []step
	lastKind   kind // tipo dell'ultima modifica, kindOther chiude il gruppo
	lastSpace  bool
	version    uint64

	// contenuto dell'ultima copia, per distribuirla su più cursori
	clip      []string
	clipLines bool
}

func New(lines []string) *Buffer {
	if len(lines) == 0 {
		lines = []string{""}
	}
	return &Buffer{lines: lines, sels: []Sel{{}}}
}

func FromString(s string) *Buffer { return New(strings.Split(s, "\n")) }

func (b *Buffer) LineCount() int     { return len(b.lines) }
func (b *Buffer) Line(i int) string  { return b.lines[i] }
func (b *Buffer) String() string     { return strings.Join(b.lines, "\n") }
func (b *Buffer) Snapshot() []string { return slices.Clone(b.lines) }
func (b *Buffer) Version() uint64    { return b.version }
func (b *Buffer) Sels() []Sel        { return b.sels }
func (b *Buffer) Primary() Sel       { return b.sels[b.primary] }
func (b *Buffer) PrimaryIndex() int  { return b.primary }

func (b *Buffer) clamp(p Pos) Pos {
	if p.Line < 0 {
		return Pos{}
	}
	if p.Line >= len(b.lines) {
		l := len(b.lines) - 1
		return Pos{l, len(b.lines[l])}
	}
	return Pos{p.Line, snap(b.lines[p.Line], min(max(p.Col, 0), len(b.lines[p.Line])))}
}

// setSels ordina le selezioni, unisce quelle sovrapposte e tiene traccia
// della principale.
func (b *Buffer) setSels(sels []Sel, primary int) {
	type item struct {
		Sel
		primary bool
	}
	items := make([]item, len(sels))
	for i, s := range sels {
		items[i] = item{Sel{b.clamp(s.Anchor), b.clamp(s.Head)}, i == primary}
	}
	slices.SortStableFunc(items, func(x, y item) int {
		xs, xe := x.Range()
		ys, ye := y.Range()
		if c := cmpPos(xs, ys); c != 0 {
			return c
		}
		return cmpPos(xe, ye)
	})
	out := items[:1]
	for _, it := range items[1:] {
		last := &out[len(out)-1]
		ls, le := last.Range()
		s, e := it.Range()
		touching := s == le && (it.Empty() || last.Empty())
		if !s.Before(le) && !touching {
			out = append(out, it)
			continue
		}
		if le.Before(e) {
			le = e
		}
		backward := last.Head.Before(last.Anchor) || last.Empty() && it.Head.Before(it.Anchor)
		if backward {
			last.Sel = Sel{le, ls}
		} else {
			last.Sel = Sel{ls, le}
		}
		last.primary = last.primary || it.primary
	}
	b.sels = make([]Sel, len(out))
	b.primary = 0
	for i, it := range out {
		b.sels[i] = it.Sel
		if it.primary {
			b.primary = i
		}
	}
	b.goals = nil
}

func cmpPos(a, b Pos) int {
	switch {
	case a.Before(b):
		return -1
	case b.Before(a):
		return 1
	}
	return 0
}

// Select imposta una sola selezione.
func (b *Buffer) Select(anchor, head Pos) {
	b.setSels([]Sel{{anchor, head}}, 0)
	b.lastKind = kindOther
}

func (b *Buffer) SetCursor(p Pos) { b.Select(p, p) }

// AddCursor aggiunge un cursore, che diventa il principale.
func (b *Buffer) AddCursor(p Pos) {
	b.setSels(append(slices.Clone(b.sels), Sel{p, p}), len(b.sels))
	b.lastKind = kindOther
}

// Collapse torna a un solo cursore; restituisce false se non c'era nulla da fare.
func (b *Buffer) Collapse() bool {
	if len(b.sels) > 1 {
		p := b.Primary()
		b.Select(p.Anchor, p.Head)
		return true
	}
	if !b.sels[0].Empty() {
		b.SetCursor(b.sels[0].Head)
		return true
	}
	return false
}

// TextRange restituisce il testo tra due posizioni.
func (b *Buffer) TextRange(s, e Pos) string {
	if s.Line == e.Line {
		return b.lines[s.Line][s.Col:e.Col]
	}
	var sb strings.Builder
	sb.WriteString(b.lines[s.Line][s.Col:])
	for l := s.Line + 1; l < e.Line; l++ {
		sb.WriteByte('\n')
		sb.WriteString(b.lines[l])
	}
	sb.WriteByte('\n')
	sb.WriteString(b.lines[e.Line][:e.Col])
	return sb.String()
}

func (b *Buffer) selText(s Sel) string { return b.TextRange(s.Range()) }

// apply esegue modifiche ordinate e non sovrapposte in un solo passaggio e
// restituisce quelle inverse, anch'esse ordinate.
func (b *Buffer) apply(edits []Edit) []Edit {
	first, last := edits[0].Start.Line, edits[len(edits)-1].End.Line
	var out []string
	var cur strings.Builder
	flush := func() { out = append(out, cur.String()); cur.Reset() }
	here := func() Pos { return Pos{first + len(out), cur.Len()} }
	pos := Pos{first, 0}
	inv := make([]Edit, 0, len(edits))
	for _, e := range edits {
		if pos.Line == e.Start.Line {
			cur.WriteString(b.lines[pos.Line][pos.Col:e.Start.Col])
		} else {
			cur.WriteString(b.lines[pos.Line][pos.Col:])
			flush()
			out = append(out, b.lines[pos.Line+1:e.Start.Line]...)
			cur.WriteString(b.lines[e.Start.Line][:e.Start.Col])
		}
		start := here()
		text := e.Text
		for {
			head, rest, more := strings.Cut(text, "\n")
			cur.WriteString(head)
			if !more {
				break
			}
			flush()
			text = rest
		}
		inv = append(inv, Edit{start, here(), b.TextRange(e.Start, e.End)})
		pos = e.End
	}
	cur.WriteString(b.lines[last][pos.Col:])
	flush()
	b.lines = slices.Replace(b.lines, first, last+1, out...)
	b.version++
	return inv
}

// commit applica le modifiche come passo annullabile. after riceve le
// modifiche inverse, i cui intervalli sono le posizioni del nuovo testo.
func (b *Buffer) commit(edits []Edit, k kind, after func(inv []Edit) ([]Sel, int)) {
	if len(edits) == 0 {
		return
	}
	before, bp := slices.Clone(b.sels), b.primary
	merge := k != kindOther && k == b.lastKind && len(b.undo) > 0
	inv := b.apply(edits)
	b.setSels(after(inv))
	o := op{edits, inv}
	if merge {
		s := &b.undo[len(b.undo)-1]
		s.ops = append(s.ops, o)
		s.after, s.afterPrimary = slices.Clone(b.sels), b.primary
	} else {
		b.undo = append(b.undo, step{[]op{o}, before, slices.Clone(b.sels), bp, b.primary})
	}
	b.redo = nil
	b.lastKind = k
}

// cursorsAtEnd posiziona un cursore alla fine di ogni testo inserito.
func (b *Buffer) cursorsAtEnd(inv []Edit) ([]Sel, int) {
	sels := make([]Sel, len(inv))
	for i, e := range inv {
		sels[i] = Sel{e.End, e.End}
	}
	return sels, min(b.primary, len(inv)-1)
}

func (b *Buffer) Undo() bool {
	b.lastKind = kindOther
	if len(b.undo) == 0 {
		return false
	}
	s := b.undo[len(b.undo)-1]
	b.undo = b.undo[:len(b.undo)-1]
	for _, o := range slices.Backward(s.ops) {
		b.apply(o.inv)
	}
	b.setSels(s.before, s.beforePrimary)
	b.redo = append(b.redo, s)
	return true
}

func (b *Buffer) Redo() bool {
	b.lastKind = kindOther
	if len(b.redo) == 0 {
		return false
	}
	s := b.redo[len(b.redo)-1]
	b.redo = b.redo[:len(b.redo)-1]
	for _, o := range s.ops {
		b.apply(o.fwd)
	}
	b.setSels(s.after, s.afterPrimary)
	b.undo = append(b.undo, s)
	return true
}

// Reload sostituisce il testo con una nuova versione letta da disco, toccando
// solo le righe diverse. Resta annullabile.
func (b *Buffer) Reload(lines []string) {
	if len(lines) == 0 {
		lines = []string{""}
	}
	if slices.Equal(lines, b.lines) {
		return
	}
	p := 0
	for p < len(lines) && p < len(b.lines) && lines[p] == b.lines[p] {
		p++
	}
	s := 0
	for s < len(lines)-p && s < len(b.lines)-p && lines[len(lines)-1-s] == b.lines[len(b.lines)-1-s] {
		s++
	}
	oldEnd, newMid := len(b.lines)-s, lines[p:len(lines)-s]
	var e Edit
	switch {
	case s > 0: // le righe diverse finiscono prima di una riga comune
		e = Edit{Pos{p, 0}, Pos{oldEnd, 0}, ""}
		if len(newMid) > 0 {
			e.Text = strings.Join(newMid, "\n") + "\n"
		}
	case p > 0: // cambia solo la coda
		l := len(b.lines) - 1
		e = Edit{Pos{p - 1, len(b.lines[p-1])}, Pos{l, len(b.lines[l])}, ""}
		if len(newMid) > 0 {
			e.Text = "\n" + strings.Join(newMid, "\n")
		}
	default:
		l := len(b.lines) - 1
		e = Edit{Pos{}, Pos{l, len(b.lines[l])}, strings.Join(newMid, "\n")}
	}
	delta := len(lines) - len(b.lines)
	sels, primary := slices.Clone(b.sels), b.primary
	shift := func(q Pos) Pos {
		if q.Line >= oldEnd {
			q.Line += delta
		}
		return q
	}
	for i := range sels {
		sels[i] = Sel{shift(sels[i].Anchor), shift(sels[i].Head)}
	}
	b.commit([]Edit{e}, kindOther, func([]Edit) ([]Sel, int) { return sels, primary })
}
