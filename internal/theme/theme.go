// Package theme contiene i colori e alcune funzioni per comporre le righe.
package theme

import (
	"fmt"
	"image/color"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

type RGB uint32

func (c RGB) Color() color.Color {
	return color.RGBA{uint8(c >> 16), uint8(c >> 8), uint8(c), 255}
}

const (
	Bg       RGB = 0x1e2030
	Panel    RGB = 0x181926
	Raised   RGB = 0x2a2d42
	Line     RGB = 0x3b3f5c
	Fg       RGB = 0xcad3f5
	Dim      RGB = 0x7a81a3
	Accent   RGB = 0xf5c26b // il tuorlo
	Select   RGB = 0x44507a
	MatchBg  RGB = 0x5e4d1f
	Red      RGB = 0xed8796
	Green    RGB = 0xa6da95
	Yellow   RGB = 0xeed49f
	Blue     RGB = 0x8aadf4
	Purple   RGB = 0xc6a0f6
	Teal     RGB = 0x8bd5ca
	Orange   RGB = 0xf5a97f
	AddBg    RGB = 0x24392f
	RemoveBg RGB = 0x43293a
)

// Underline aggiunge una sottolineatura colorata allo stile appena impostato.
func Underline(c RGB) string {
	return fmt.Sprintf("\x1b[4;58;2;%d;%d;%dm", c>>16, c>>8&255, c&255)
}

const Reset = "\x1b[0m"

// SGR restituisce la sequenza che imposta testo e sfondo, azzerando il resto.
func SGR(fg, bg RGB, bold bool) string {
	b := ""
	if bold {
		b = "1;"
	}
	return fmt.Sprintf("\x1b[0;%s38;2;%d;%d;%d;48;2;%d;%d;%dm", b,
		fg>>16, fg>>8&255, fg&255, bg>>16, bg>>8&255, bg&255)
}

// Clean toglie sequenze di escape e caratteri di controllo da un testo esterno.
func Clean(s string) string {
	s = ansi.Strip(s)
	return strings.Map(func(r rune) rune {
		switch {
		case r == '\t' || r == '\n' || r == '\r':
			return ' '
		case r < 0x20 || r >= 0x7f && r < 0xa0 || r >= 0x202a && r <= 0x202e || r >= 0x2066 && r <= 0x2069:
			return -1
		}
		return r
	}, s)
}

// Fit taglia o riempie s fino a esattamente w celle.
func Fit(s string, w int) string {
	if w <= 0 {
		return ""
	}
	s = ansi.Truncate(s, w, "…")
	return s + strings.Repeat(" ", max(0, w-ansi.StringWidth(s)))
}

// FitLeft come Fit, ma taglia l'inizio: utile per i percorsi.
func FitLeft(s string, w int) string {
	if n := ansi.StringWidth(s); n > w && w > 1 {
		s = ansi.TruncateLeft(s, n-w+1, "…")
	}
	return Fit(s, w)
}

// Bar compone una riga con testo a sinistra e a destra.
func Bar(left, right string, w int) string {
	rw := ansi.StringWidth(right)
	if rw+4 > w {
		return Fit(left, w)
	}
	return Fit(left, w-rw) + right
}

// StatusColor è il colore di una lettera di git status.
func StatusColor(c byte) RGB {
	switch c {
	case 'M', 'T':
		return Yellow
	case 'A', '?':
		return Green
	case 'D', 'U':
		return Red
	case 'R', 'C':
		return Blue
	}
	return Fg
}
