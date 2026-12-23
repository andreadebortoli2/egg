package theme

import (
	"math"
	"testing"
)

func luminance(c RGB) float64 {
	r, g, b := c.split()
	f := func(v uint8) float64 {
		x := float64(v) / 255
		if x <= 0.03928 {
			return x / 12.92
		}
		return math.Pow((x+0.055)/1.055, 2.4)
	}
	return 0.2126*f(r) + 0.7152*f(g) + 0.0722*f(b)
}

func contrast(a, b RGB) float64 {
	x, y := luminance(a), luminance(b)
	return (max(x, y) + 0.05) / (min(x, y) + 0.05)
}

func TestTemi(t *testing.T) {
	defer Use("")
	for _, n := range Names() {
		Use(n)
		if Name() != n {
			t.Fatal(n)
		}
		for c := RGB(1); c < count; c++ {
			if current.colors[c] == 0 {
				t.Errorf("%s: manca il colore %d", n, c)
			}
		}
		for _, fg := range []RGB{Fg, Accent, Red, Green, Yellow, Blue, Purple, Teal, Orange, Pink, Cyan} {
			for _, bg := range []RGB{Bg, Panel, Raised, AddBg, RemoveBg} {
				if r := contrast(fg, bg); r < 4.5 {
					t.Errorf("%s: colore %d su %d ha contrasto %.1f", n, fg, bg, r)
				}
			}
		}
		for c := Keyword; c < count; c++ {
			for _, bg := range []RGB{Bg, AddBg, RemoveBg} {
				if r := contrast(c, bg); r < 4.5 {
					t.Errorf("%s: codice %d su %d ha contrasto %.1f", n, c, bg, r)
				}
			}
		}
		if r := contrast(Dim, Bg); r < 4 {
			t.Errorf("%s: testo tenue %.1f", n, r)
		}
		if r := contrast(Fg, Select); r < 4.5 {
			t.Errorf("%s: selezione %.1f", n, r)
		}
	}
	Use("inesistente")
	if Name() != Names()[0] {
		t.Fatal(Name())
	}
}
