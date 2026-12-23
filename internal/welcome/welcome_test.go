package welcome

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/andreadebortoli2/egg/internal/theme"
)

func TestMisure(t *testing.T) {
	for w := 0; w < 220; w += 7 {
		for h := 0; h < 70; h += 5 {
			lines := View(w, h)
			if len(lines) != h {
				t.Fatalf("%dx%d: %d righe", w, h, len(lines))
			}
			for i, l := range lines {
				if n := ansi.StringWidth(l); n != w {
					t.Fatalf("%dx%d riga %d larga %d", w, h, i, n)
				}
			}
			// i comandi non devono mai finire coperti o tagliati
			if s := ansi.Strip(strings.Join(lines, "\n")); w >= 40 && h >= 6 && (!strings.Contains(s, "ctrl+p ") || !strings.Contains(s, "cerca un file") ||
				w >= 60 && !strings.Contains(s, "aiuto")) {
				t.Fatalf("%dx%d:\n%s", w, h, s)
			}
		}
	}
}

func TestTema(t *testing.T) {
	defer theme.Use("")
	a := View(100, 30)
	theme.Use("Terra")
	if b := View(100, 30); a[0] == b[0] {
		t.Fatal("il disegno non segue il tema")
	}
}

func BenchmarkDisegno(b *testing.B) {
	for b.Loop() {
		draw(200, 60).lines()
	}
}
