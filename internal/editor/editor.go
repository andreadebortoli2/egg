// Package editor disegna un buffer e gli inoltra tasti e mouse.
package editor

import (
	"fmt"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"

	"github.com/andreadebortoli2/egg/internal/buffer"
	"github.com/andreadebortoli2/egg/internal/keymap"
	"github.com/andreadebortoli2/egg/internal/theme"
)

type Editor struct {
	Buf      *buffer.Buffer
	ReadOnly string
	HL       *Highlight

	top, left int
	w, h      int
	indent    string

	diags     map[int][]Diag
	diagCount int // righe del file quando sono arrivati i problemi

	find        string
	matches     []buffer.Match
	matchesFor  string
	matchesVers uint64
	findOpt     buffer.FindOptions
	matchesOpt  buffer.FindOptions

	marks []buffer.Mark // righe modificate
	guide guide
}

func New(b *buffer.Buffer) *Editor {
	return &Editor{Buf: b, indent: b.IndentUnit(), w: 80, h: 24}
}

func (e *Editor) SetSize(w, h int) {
	if w != e.w || h != e.h {
		e.w, e.h = max(w, 1), max(h, 1)
		e.Reveal()
	}
}

func (e *Editor) gutter() int { return max(3, len(fmt.Sprint(e.Buf.LineCount()))) + 2 }
func (e *Editor) textW() int  { return max(1, e.w-e.gutter()) }

// Reveal scorre quanto basta per mostrare il cursore principale.
func (e *Editor) Reveal() {
	p := e.Buf.Primary().Head
	margin := min(3, (e.h-1)/2)
	if p.Line < e.top+margin {
		e.top = p.Line - margin
	} else if p.Line > e.top+e.h-1-margin {
		e.top = p.Line - e.h + 1 + margin
	}
	e.clampTop()
	v := buffer.VisualCol(e.Buf.Line(p.Line), p.Col)
	tw := e.textW()
	side := min(5, tw/4)
	if v < e.left+side {
		e.left = max(0, v-side)
	} else if v > e.left+tw-1-side {
		e.left = v - tw + 1 + side
	}
}

// Center porta il cursore a metà schermo se non è già visibile.
func (e *Editor) Center() {
	if l := e.Buf.Primary().Head.Line; l < e.top || l >= e.top+e.h {
		e.top = l - e.h/2
	}
	e.Reveal()
}

func (e *Editor) clampTop() { e.top = max(0, min(e.top, e.Buf.LineCount()-1)) }

func (e *Editor) Scroll(dy, dx int) {
	e.top += dy
	e.clampTop()
	e.left = max(0, e.left+dx)
}

// Key gestisce un tasto; edited segnala un tentativo di modifica bloccato
// dalla sola lettura.
func (e *Editor) Key(k tea.KeyPressMsg) (handled, blocked bool) {
	b := e.Buf
	name := k.String()
	extend := false
	if k.Text == "" && k.Mod.Contains(tea.ModShift) {
		extend = true
		name = strings.Replace(name, "shift+", "", 1)
	}
	name = keymap.Word(name)
	page := max(1, e.h-2)
	switch name {
	case "left":
		b.Move(buffer.Left, extend)
	case "right":
		b.Move(buffer.Right, extend)
	case "ctrl+left":
		b.Move(buffer.WordLeft, extend)
	case "ctrl+right":
		b.Move(buffer.WordRight, extend)
	case "home":
		b.Move(buffer.Home, extend)
	case "end":
		b.Move(buffer.End, extend)
	case "ctrl+home":
		b.Move(buffer.DocStart, extend)
	case "ctrl+end":
		b.Move(buffer.DocEnd, extend)
	case "up":
		b.MoveLines(-1, extend)
	case "down":
		b.MoveLines(1, extend)
	case "pgup":
		e.top -= page
		b.MoveLines(-page, extend)
	case "pgdown":
		e.top += page
		b.MoveLines(page, extend)
	case "ctrl+up":
		e.Scroll(-1, 0)
		return true, false
	case "ctrl+down":
		e.Scroll(1, 0)
		return true, false
	case "ctrl+a":
		b.SelectAll()
		return true, false
	case "esc":
		return b.Collapse(), false
	default:
		edit := e.editKey(name, k.Text, extend)
		if edit == nil {
			return false, false
		}
		if e.ReadOnly != "" {
			return true, true
		}
		edit()
	}
	e.Reveal()
	return true, false
}

func (e *Editor) editKey(name, text string, shift bool) func() {
	b := e.Buf
	switch name {
	case "enter":
		return b.Newline
	case "tab":
		if shift {
			return func() { b.Outdent(e.indent) }
		}
		return func() { b.Tab(e.indent) }
	case "backspace":
		return b.Backspace
	case "delete":
		return b.Delete
	case "ctrl+backspace", "ctrl+h":
		return b.DeleteWord
	case "ctrl+delete":
		return b.DeleteWordRight
	}
	if text != "" {
		return func() { b.Type(text) }
	}
	return nil
}

// PosAt converte una cella dell'area dell'editor in una posizione.
func (e *Editor) PosAt(x, y int) buffer.Pos {
	l := max(0, min(e.top+y, e.Buf.LineCount()-1))
	return buffer.Pos{Line: l, Col: buffer.ByteCol(e.Buf.Line(l), max(0, x-e.gutter()+e.left))}
}

// Cursor restituisce la cella del cursore principale, se visibile.
func (e *Editor) Cursor() (x, y int, ok bool) {
	p := e.Buf.Primary().Head
	v := buffer.VisualCol(e.Buf.Line(p.Line), p.Col) - e.left
	x, y = e.gutter()+v, p.Line-e.top
	return x, y, v >= 0 && x < e.w && y >= 0 && y < e.h
}

// ---- ricerca ----

// SetFind imposta il testo da evidenziare; vuoto spegne la ricerca.
func (e *Editor) SetFind(q string, opt buffer.FindOptions) { e.find, e.findOpt = q, opt }

func (e *Editor) findMatches() []buffer.Match {
	if e.find == "" {
		return nil
	}
	if e.matchesFor != e.find || e.matchesOpt != e.findOpt || e.matchesVers != e.Buf.Version() || e.matches == nil {
		e.matches = e.Buf.Find(e.find, e.findOpt)
		e.matchesFor, e.matchesOpt, e.matchesVers = e.find, e.findOpt, e.Buf.Version()
	}
	return e.matches
}

// FindFrom seleziona la prima occorrenza da p in avanti, o indietro.
func (e *Editor) FindFrom(p buffer.Pos, back bool) bool {
	ms := e.findMatches()
	if len(ms) == 0 {
		return false
	}
	i := sort.Search(len(ms), func(i int) bool { return !ms[i].Start.Before(p) })
	if back {
		i += len(ms) - 1
	}
	m := ms[i%len(ms)]
	e.Buf.Select(m.Start, m.End)
	e.Center()
	return true
}

// FindNext passa all'occorrenza successiva o precedente.
func (e *Editor) FindNext(back bool) bool {
	s, end := e.Buf.Primary().Range()
	if back {
		return e.FindFrom(s, true)
	}
	return e.FindFrom(end, false)
}

// FindCount restituisce la posizione dell'occorrenza selezionata e il totale.
func (e *Editor) FindCount() (cur, total int) {
	ms := e.findMatches()
	s, end := e.Buf.Primary().Range()
	i := sort.Search(len(ms), func(i int) bool { return !ms[i].Start.Before(s) })
	if i < len(ms) && ms[i].Start == s && ms[i].End == end {
		cur = i + 1
	}
	return cur, len(ms)
}

// ---- disegno ----

type style struct {
	fg, bg theme.RGB
	line   theme.RGB // sottolineatura, 0 se assente
}

// View restituisce esattamente h righe larghe w.
func (e *Editor) View() []string {
	out := make([]string, e.h)
	sels, matches := e.Buf.Sels(), e.findMatches()
	gw, tw := e.gutter(), e.textW()
	head := e.Buf.Primary().Head.Line
	first := buffer.Pos{Line: e.top}
	si := sort.Search(len(sels), func(i int) bool { _, end := sels[i].Range(); return !end.Before(first) })
	mi := sort.Search(len(matches), func(i int) bool { return !matches[i].End.Before(first) })
	g := e.currentGuide()
	var sb strings.Builder
	for y := range out {
		sb.Reset()
		l := e.top + y
		if l >= e.Buf.LineCount() {
			out[y] = theme.SGR(theme.Line, theme.Bg, false) + theme.Fit(strings.Repeat(" ", gw-2)+"~", e.w)
			continue
		}
		numColor := theme.Line
		if l == head {
			numColor = theme.Accent
		}
		if ds := e.DiagsAt(l); len(ds) > 0 && ds[0].Severity <= 2 {
			numColor = ds[0].Color()
		}
		sb.WriteString(theme.SGR(numColor, theme.Bg, false))
		fmt.Fprintf(&sb, "%*d", gw-2, l+1)
		sb.WriteString(e.markAt(l, head) + " ")
		e.drawLine(&sb, l, tw, g.at(l), sels, matches, &si, &mi)
		out[y] = sb.String()
	}
	return out
}

func (e *Editor) drawLine(sb *strings.Builder, l, tw, guide int, sels []buffer.Sel, matches []buffer.Match, si, mi *int) {
	s := e.Buf.Line(l)
	spans := e.HL.at(l, e.Buf.LineCount(), s)
	diags := e.DiagsAt(l)
	primary := e.Buf.PrimaryIndex()
	last := style{}
	put := func(st style, text string) {
		if st != last {
			sb.WriteString(theme.SGR(st.fg, st.bg, false))
			if st.line != 0 {
				sb.WriteString(theme.Underline(st.line))
			}
			last = st
		}
		sb.WriteString(text)
	}
	// stato di selezioni e occorrenze nella posizione p
	look := func(p buffer.Pos) (selected, cursor, match bool) {
		for *si < len(sels) {
			st, end := sels[*si].Range()
			if end.Before(p) || end == p && st != end && (*si+1 < len(sels)) {
				if *si != primary && sels[*si].Head == p {
					cursor = true
				}
				*si++
				continue
			}
			selected = !p.Before(st) && p.Before(end)
			cursor = cursor || *si != primary && sels[*si].Head == p
			break
		}
		for *mi < len(matches) && !p.Before(matches[*mi].End) {
			*mi++
		}
		match = *mi < len(matches) && !p.Before(matches[*mi].Start)
		return
	}
	paint := func(fg theme.RGB, p buffer.Pos) style {
		selected, cursor, match := look(p)
		switch {
		case cursor:
			return style{theme.Bg, theme.Accent, 0}
		case selected:
			return style{fg, theme.Select, 0}
		case match:
			return style{fg, theme.MatchBg, 0}
		}
		return style{fg, theme.Bg, 0}
	}
	v, sp := 0, 0
	for i := 0; i < len(s); {
		n, w := buffer.NextCluster(s[i:], v)
		if v+w <= e.left {
			i += n
			v += w
			continue
		}
		x := v - e.left
		if x+w > tw {
			break
		}
		for sp < len(spans) && spans[sp].End <= i {
			sp++
		}
		fg := theme.Fg
		if sp < len(spans) {
			fg = spans[sp].Color
		}
		text := s[i : i+n]
		blank := text == " " || text == "\t"
		switch r, _ := utf8.DecodeRuneInString(text); {
		case r == '\t' || x < 0: // tab, o carattere largo tagliato a sinistra
			text = strings.Repeat(" ", min(w, x+w))
		case r < 0x20:
			text, fg = string(0x2400+r), theme.Red
		case r == 0x7f || r >= 0x80 && !unicode.IsPrint(r) && r != 0xa0:
			text, fg = "·"+strings.Repeat(" ", w-1), theme.Red
		}
		if blank && guide >= v && guide < v+w && guide >= e.left {
			at := guide - max(v, e.left)
			text, fg = text[:at]+"│"+text[at+1:], theme.Line
		}
		st := paint(fg, buffer.Pos{Line: l, Col: i})
		for _, d := range diags {
			if i >= d.Start && i < d.End {
				st.line = d.Color()
				break
			}
		}
		put(st, text)
		i += n
		v += w
	}
	x := max(0, v-e.left)
	if x < tw && v >= e.left {
		// una cella dopo la fine: mostra il cursore o l'a capo selezionato
		if v == guide {
			put(paint(theme.Line, buffer.Pos{Line: l, Col: len(s)}), "│")
		} else {
			put(paint(theme.Fg, buffer.Pos{Line: l, Col: len(s)}), " ")
		}
		x++
	}
	if at := guide - e.left; at >= x && at < tw { // riga vuota dentro il blocco
		put(style{theme.Line, theme.Bg, 0}, strings.Repeat(" ", at-x)+"│")
		x = at + 1
	}
	if x < tw {
		put(style{theme.Fg, theme.Bg, 0}, strings.Repeat(" ", tw-x))
	}
}
