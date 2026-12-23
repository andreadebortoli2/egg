package editor

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/andreadebortoli2/egg/internal/buffer"
)

const code = `func esempio() {
    if pronto {
        prepara()
        salva()

        chiudi()
    }

    altro()
}
fine()`

func TestGuida(t *testing.T) {
	e := New(buffer.FromString(code))
	e.SetSize(40, 12)
	for _, c := range []struct{ line, col, from, to int }{
		{3, 4, 2, 5}, {4, 4, 2, 5}, {1, 4, 2, 5}, {6, 4, 2, 5}, // corpo, riga vuota, apertura, chiusura
		{8, 0, 1, 8}, {0, 0, 1, 8}, {9, 0, 1, 8}, {7, 0, 1, 8},
		{10, 0, 0, -1},
	} {
		e.Buf.SetCursor(buffer.Pos{Line: c.line})
		if g := e.currentGuide(); g.to != c.to || g.to >= 0 && (g.col != c.col || g.from != c.from) {
			t.Errorf("riga %d: %+v", c.line, g)
		}
	}
	e.Buf.SetCursor(buffer.Pos{Line: 3, Col: 8})
	rows := e.View()
	for y, want := range []string{"func esempio() {", "    if pronto {", "    │   prepara()", "    │   salva()", "    │", "    │   chiudi()", "    }", ""} {
		if got := strings.TrimRight(ansi.Strip(rows[y])[5:], " "); got != want {
			t.Errorf("riga %d: %q", y, got)
		}
	}
	// scorrendo di lato la linea resta sulla sua colonna o esce
	for left := range 8 {
		e.left = left
		for _, r := range e.View() {
			if n := ansi.StringWidth(r); n != 40 {
				t.Fatal(left, n)
			}
		}
		if got := strings.Count(ansi.Strip(strings.Join(e.View(), "")), "│"); got != map[bool]int{true: 4, false: 0}[left <= 4] {
			t.Error(left, got)
		}
	}
}

func TestGuidaTabEPython(t *testing.T) {
	e := New(buffer.FromString("def f():\n\tif x:\n\t\ta()\n\n\t\tb()\n\n\ndef g():\n\tpass"))
	e.SetSize(30, 9)
	e.Buf.SetCursor(buffer.Pos{Line: 2})
	if g := e.currentGuide(); g.from != 2 || g.to != 4 { // le righe vuote in fondo no
		t.Errorf("%+v", g)
	}
	w := buffer.VisualCol("\t", 1)
	want := strings.Repeat(" ", w) + "│" + strings.Repeat(" ", w-1) + "a()"
	if got := strings.TrimRight(ansi.Strip(e.View()[2])[5:], " "); got != want {
		t.Errorf("%q", got)
	}
}

func TestSegni(t *testing.T) {
	e := New(buffer.FromString("a\nb\nc"))
	e.SetSize(20, 3)
	e.SetMarks([]buffer.Mark{0, buffer.LineChanged, buffer.DeletedAbove})
	see := func(want ...string) {
		t.Helper()
		for y, r := range e.View() {
			if got := strings.TrimRight(ansi.Strip(r), " "); y < len(want) && got != want[y] {
				t.Errorf("%d: %q", y, got)
			}
		}
	}
	see("  1  a", "  2│ b", "  3▔ c")
	// prima che arrivi il confronto nuovo i segni seguono le righe
	e.Buf.SetCursor(buffer.Pos{Line: 0, Col: 1})
	e.Buf.Insert("\n")
	see("  1  a", "  2│", "  3│ b")
}
