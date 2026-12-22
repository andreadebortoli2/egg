package editor

import "testing"

func TestLinguaggi(t *testing.T) {
	for name, lines := range map[string][]string{
		"a.go": {"package a", "", "func f() {}"}, "x.blade.php": {"<div>{{ $x }}</div>", "<?php echo 1; ?>"},
		"b.php": {"<?php", "$a = 'è';"}, "c.sql": {"SELECT 1"}, "d.py": {"def f(): pass"}, "e.js": {"let a = 1"},
	} {
		h := Colorize(name, lines)
		if h.spans == nil {
			t.Fatalf("%s: nessun colore", name)
		}
		for i, s := range h.spans {
			if n := len(lines[i]); n > 0 && (len(s) == 0 || s[len(s)-1].End < n) {
				t.Fatalf("%s riga %d: colori incompleti %v (%d byte)", name, i, s, n)
			}
		}
	}
	if h := Colorize("senza-tipo", []string{"x"}); h.spans != nil {
		t.Fatal("testo semplice")
	}
}
