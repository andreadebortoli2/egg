package editor

import (
	"github.com/andreadebortoli2/egg/internal/buffer"
	"github.com/andreadebortoli2/egg/internal/theme"
)

// SetMarks imposta i segni delle righe modificate, uno per riga.
func (e *Editor) SetMarks(marks []buffer.Mark) { e.marks = marks }

// markAt è il segno tra il numero e il codice della riga l. Finché non arriva
// il confronto nuovo, le righe sotto il cursore seguono quelle aggiunte o tolte.
func (e *Editor) markAt(l, head int) string {
	if len(e.marks) == 0 {
		return " "
	}
	if l > head {
		l -= e.Buf.LineCount() - len(e.marks)
	}
	if l < 0 || l >= len(e.marks) {
		return " "
	}
	switch m := e.marks[l]; {
	case m&buffer.LineChanged != 0:
		return theme.SGR(theme.Green, theme.Bg, false) + "│"
	case m&buffer.DeletedAbove != 0:
		return theme.SGR(theme.Red, theme.Bg, false) + "▔"
	case m&buffer.DeletedBelow != 0:
		return theme.SGR(theme.Red, theme.Bg, false) + "▁"
	}
	return " "
}
