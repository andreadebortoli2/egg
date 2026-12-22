package buffer

import (
	"slices"
	"strings"
)

// lineBlock è un gruppo di righe consecutive toccate dalle selezioni.
type lineBlock struct{ first, last int }

func (b *Buffer) lineBlocks() []lineBlock {
	var out []lineBlock
	for _, l := range b.selLines() {
		if n := len(out); n > 0 && out[n-1].last+1 == l {
			out[n-1].last = l
		} else {
			out = append(out, lineBlock{l, l})
		}
	}
	return out
}

// shiftLines esegue le modifiche spostando ogni selezione di quante righe
// indica by per il blocco in cui comincia.
func (b *Buffer) shiftLines(edits []Edit, blocks []lineBlock, by []int) {
	sels, primary := slices.Clone(b.sels), b.primary
	b.commit(edits, kindOther, func([]Edit) ([]Sel, int) {
		for i, s := range sels {
			st, _ := s.Range()
			j := slices.IndexFunc(blocks, func(x lineBlock) bool { return st.Line >= x.first && st.Line <= x.last })
			if j >= 0 {
				sels[i].Anchor.Line += by[j]
				sels[i].Head.Line += by[j]
			}
		}
		return sels, primary
	})
}

// ShiftLines sposta le righe selezionate di una posizione, in su (-1) o in
// giù (1). I gruppi già al bordo del file restano fermi.
func (b *Buffer) ShiftLines(dir int) {
	blocks := b.lineBlocks()
	by := make([]int, len(blocks))
	var edits []Edit
	for i, x := range blocks {
		from, to := x.first, x.last // righe da riscrivere, con quella scavalcata
		var lines []string
		if dir < 0 {
			if from--; from < 0 {
				continue
			}
			lines = append(slices.Clone(b.lines[x.first:x.last+1]), b.lines[from])
		} else {
			if to++; to >= len(b.lines) {
				continue
			}
			lines = append([]string{b.lines[to]}, b.lines[x.first:x.last+1]...)
		}
		by[i] = dir
		edits = append(edits, Edit{Pos{from, 0}, Pos{to, len(b.lines[to])}, strings.Join(lines, "\n")})
	}
	b.shiftLines(edits, blocks, by)
}

// CopyLinesDown duplica sotto le righe selezionate; i cursori passano alla
// copia.
func (b *Buffer) CopyLinesDown() {
	blocks := b.lineBlocks()
	by := make([]int, len(blocks))
	edits := make([]Edit, len(blocks))
	added := 0
	for i, x := range blocks {
		added += x.last - x.first + 1
		by[i] = added
		end := Pos{x.last, len(b.lines[x.last])}
		edits[i] = Edit{end, end, "\n" + strings.Join(b.lines[x.first:x.last+1], "\n")}
	}
	b.shiftLines(edits, blocks, by)
}
