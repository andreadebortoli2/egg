package buffer

import "testing"

func TestSpostaRighe(t *testing.T) {
	b := FromString("a\nb\nc\nd")
	b.SetCursor(Pos{2, 1})
	b.ShiftLines(-1)
	eq(t, b.String(), "a\nc\nb\nd")
	b.ShiftLines(-1)
	b.ShiftLines(-1) // già in cima
	eq(t, b.String(), "c\na\nb\nd")
	if b.Primary().Head != (Pos{0, 1}) {
		t.Fatal(b.Primary())
	}
	b.Undo()
	b.Undo()
	eq(t, b.String(), "a\nb\nc\nd")

	// selezione che finisce all'inizio della riga dopo: quella non si sposta
	b.Select(Pos{1, 0}, Pos{3, 0})
	b.ShiftLines(1)
	eq(t, b.String(), "a\nd\nb\nc")
	if s, e := b.Primary().Range(); b.TextRange(s, e) != "b\nc" {
		t.Fatalf("%q", b.TextRange(s, e))
	}
	b.ShiftLines(1) // già in fondo
	eq(t, b.String(), "a\nd\nb\nc")
}

func TestSpostaPiuCursori(t *testing.T) {
	b := FromString("a\nb\nc\nd\ne")
	b.SetCursor(Pos{1, 0})
	b.AddCursor(Pos{3, 1})
	b.ShiftLines(1)
	eq(t, b.String(), "a\nc\nb\ne\nd")
	b.ShiftLines(1) // il secondo è in fondo e resta fermo
	eq(t, b.String(), "a\nc\ne\nb\nd")
}

func TestCopiaRigheSotto(t *testing.T) {
	b := FromString("a\nb\nc")
	b.SetCursor(Pos{0, 1})
	b.AddCursor(Pos{2, 0})
	b.CopyLinesDown()
	eq(t, b.String(), "a\na\nb\nc\nc")
	b.Type("X")
	eq(t, b.String(), "a\naX\nb\nc\nXc")
	b.Undo()
	b.Undo()
	eq(t, b.String(), "a\nb\nc")
	b.Select(Pos{0, 0}, Pos{1, 1})
	b.CopyLinesDown()
	eq(t, b.String(), "a\nb\na\nb\nc")
	if b.Primary() != (Sel{Pos{2, 0}, Pos{3, 1}}) {
		t.Fatal(b.Primary())
	}
}
