package editor

import (
	"slices"

	"github.com/andreadebortoli2/egg/internal/buffer"
	"github.com/andreadebortoli2/egg/internal/theme"
)

// Diag è un problema segnalato su una riga, con colonne in byte.
type Diag struct {
	Line, Start, End int
	Severity         int // 1 errore, 2 avviso, 3 e 4 suggerimenti
	Message          string

	text string // la riga quando è arrivato: se cambia, il problema è superato
}

func (d Diag) Color() theme.RGB {
	switch d.Severity {
	case 1:
		return theme.Red
	case 2:
		return theme.Yellow
	}
	return theme.Dim
}

// SetDiags sostituisce i problemi del file.
func (e *Editor) SetDiags(ds []Diag) {
	e.diags = map[int][]Diag{}
	e.diagCount = e.Buf.LineCount()
	for _, d := range ds {
		if d.Line < 0 || d.Line >= e.diagCount {
			continue
		}
		d.text = e.Buf.Line(d.Line)
		d.End = min(d.End, len(d.text))
		d.Start = min(d.Start, d.End)
		e.diags[d.Line] = append(e.diags[d.Line], d)
	}
	for _, l := range e.diags { // prima i più gravi
		slices.SortStableFunc(l, func(a, b Diag) int { return a.Severity - b.Severity })
	}
}

// DiagsAt restituisce i problemi della riga l, seguendo le righe spostate.
func (e *Editor) DiagsAt(l int) []Diag {
	if len(e.diags) == 0 {
		return nil
	}
	text := e.Buf.Line(l)
	for _, i := range []int{l, l - (e.Buf.LineCount() - e.diagCount)} {
		if ds := e.diags[i]; len(ds) > 0 && ds[0].text == text {
			return ds
		}
	}
	return nil
}

// DiagCount conta errori e avvisi.
func (e *Editor) DiagCount() (errs, warns int) {
	for _, l := range e.diags {
		for _, d := range l {
			switch d.Severity {
			case 1:
				errs++
			case 2:
				warns++
			}
		}
	}
	return
}

// NextDiag porta il cursore al prossimo errore o avviso, ricominciando
// dall'inizio.
func (e *Editor) NextDiag() (Diag, bool) {
	n := e.Buf.LineCount()
	h := e.Buf.Primary().Head
	if len(e.diags) == 0 {
		return Diag{}, false
	}
	for i := range n + 1 {
		l := (h.Line + i) % n
		ds := slices.Clone(e.DiagsAt(l))
		slices.SortFunc(ds, func(a, b Diag) int { return a.Start - b.Start })
		for _, d := range ds {
			if d.Severity > 2 || i == 0 && d.Start <= h.Col {
				continue
			}
			e.Buf.SetCursor(buffer.Pos{Line: l, Col: d.Start})
			e.Center()
			return d, true
		}
	}
	return Diag{}, false
}
