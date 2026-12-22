package buffer

import (
	"slices"
)

// mapPos sposta una posizione secondo modifiche già applicate. Una posizione
// dentro una modifica, o alla sua fine, va alla fine del nuovo testo.
func mapPos(p Pos, edits, inv []Edit) Pos {
	i := -1
	for j, e := range edits {
		if p.Before(e.Start) || p == e.Start && e.Start != e.End {
			break
		}
		i = j
	}
	if i < 0 {
		return p
	}
	oldEnd, newEnd := edits[i].End, inv[i].End
	switch {
	case p.Before(oldEnd):
		return newEnd
	case p.Line == oldEnd.Line:
		return Pos{newEnd.Line, newEnd.Col + p.Col - oldEnd.Col}
	}
	return Pos{p.Line + newEnd.Line - oldEnd.Line, p.Col}
}

// Apply esegue modifiche arrivate dall'esterno in un solo passo annullabile.
// Quelle che si sovrappongono a una precedente si scartano.
func (b *Buffer) Apply(edits []Edit) {
	edits = slices.Clone(edits)
	for i := range edits {
		s, e := minMax(b.clamp(edits[i].Start), b.clamp(edits[i].End))
		edits[i] = Edit{s, e, NormalizeNewlines(edits[i].Text)}
	}
	slices.SortStableFunc(edits, func(x, y Edit) int { return cmpPos(x.Start, y.Start) })
	kept := edits[:0]
	for _, e := range edits {
		if len(kept) > 0 && e.Start.Before(kept[len(kept)-1].End) {
			continue
		}
		kept = append(kept, e)
	}
	sels, primary := slices.Clone(b.sels), b.primary
	b.commit(kept, kindOther, func(inv []Edit) ([]Sel, int) {
		for i, s := range sels {
			sels[i] = Sel{mapPos(s.Anchor, kept, inv), mapPos(s.Head, kept, inv)}
		}
		return sels, primary
	})
}

// Complete sostituisce con text i before byte prima di ogni cursore e gli
// after dopo; extra sono modifiche altrove, come un import.
func (b *Buffer) Complete(before, after int, text string, extra []Edit) {
	h := b.Primary().Head
	line := b.lines[h.Line]
	before, after = min(before, h.Col), min(after, len(line)-h.Col)
	pre, post := line[h.Col-before:h.Col], line[h.Col:h.Col+after]
	var edits []Edit
	for i, s := range b.sels {
		p, l := s.Head, b.lines[s.Head.Line]
		e := Edit{p, p, text}
		if i == b.primary || p.Col >= before && l[p.Col-before:p.Col] == pre {
			e.Start.Col -= before
			if len(l) >= p.Col+after && l[p.Col:p.Col+after] == post {
				e.End.Col += after
			}
		}
		edits = append(edits, e)
	}
	// i cursori restano semplici: l'inserimento non lascia selezioni
	for i := range b.sels {
		b.sels[i].Anchor = b.sels[i].Head
	}
	b.Apply(append(edits, extra...))
}
