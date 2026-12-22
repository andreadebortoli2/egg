package buffer

import "testing"

func TestComplete(t *testing.T) {
	b := FromString("<?php\n$a->sa;\n$b->sa;\nxx")
	b.SetCursor(Pos{1, 6})
	b.AddCursor(Pos{2, 6})
	b.Complete(2, 0, "saluta", []Edit{{Pos{0, 5}, Pos{0, 5}, "\nuse X;"}})
	eq(t, b.String(), "<?php\nuse X;\n$a->saluta;\n$b->saluta;\nxx")
	b.Type("(")
	eq(t, b.String(), "<?php\nuse X;\n$a->saluta(;\n$b->saluta(;\nxx")
	b.Undo()
	b.Undo()
	eq(t, b.String(), "<?php\n$a->sa;\n$b->sa;\nxx")
}

func TestApplySpostaICursori(t *testing.T) {
	b := FromString("uno\ndue\ntre")
	b.Select(Pos{2, 1}, Pos{2, 3})
	b.Apply([]Edit{{Pos{1, 0}, Pos{2, 0}, ""}, {Pos{0, 0}, Pos{0, 0}, "a\nb"}, {Pos{1, 1}, Pos{1, 2}, "sovrapposta"}})
	eq(t, b.String(), "a\nbuno\ntre")
	if b.Primary() != (Sel{Pos{2, 1}, Pos{2, 3}}) {
		t.Fatal(b.Primary())
	}
	b.Undo()
	eq(t, b.String(), "uno\ndue\ntre")
}
