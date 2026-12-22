// Package theme contiene i colori e alcune funzioni per comporre le righe.
package theme

import (
	"fmt"
	"image/color"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// RGB è un colore del tema attivo: il valore vero si legge al momento di
// disegnare, così cambiare tema aggiorna subito tutto lo schermo.
type RGB uint8

const (
	_ RGB = iota // zero vuol dire nessun colore
	Bg
	Panel
	Raised
	Line
	Fg
	Dim
	Accent
	Select
	MatchBg
	Red
	Green
	Yellow
	Blue
	Purple
	Teal
	Orange
	AddBg
	RemoveBg
	count
)

type palette struct {
	name   string
	colors [count]uint32
}

// themes elenca i temi; il primo è quello iniziale.
var themes = []palette{
	{"Notte", [count]uint32{
		Bg: 0x1e2030, Panel: 0x181926, Raised: 0x2a2d42, Line: 0x3b3f5c, Fg: 0xcad3f5, Dim: 0x7a81a3,
		Accent: 0xf5c26b, // il tuorlo
		Select: 0x44507a, MatchBg: 0x5e4d1f,
		Red: 0xed8796, Green: 0xa6da95, Yellow: 0xeed49f, Blue: 0x8aadf4, Purple: 0xc6a0f6, Teal: 0x8bd5ca, Orange: 0xf5a97f,
		AddBg: 0x24392f, RemoveBg: 0x43293a,
	}},
	// marroni, verdi, arancioni, rossi e grigi: blu e viola diventano salvia
	// e ruggine
	{"Terra", [count]uint32{
		Bg: 0x2a211b, Panel: 0x211a15, Raised: 0x3a2e25, Line: 0x57473a, Fg: 0xe9dcc9, Dim: 0xa39382,
		Accent: 0xf0a04b,
		Select: 0x5f4836, MatchBg: 0x6b4a12,
		Red: 0xe8806a, Green: 0xa9bd6b, Yellow: 0xe2bd75, Blue: 0x9cc29a, Purple: 0xe58e56, Teal: 0xb9b3a6, Orange: 0xf0ae6c,
		AddBg: 0x2f351e, RemoveBg: 0x502a22,
	}},
}

var current = &themes[0]

func Names() []string {
	out := make([]string, len(themes))
	for i, t := range themes {
		out[i] = t.name
	}
	return out
}

func Name() string { return current.name }

// Use attiva un tema; un nome sconosciuto riporta a quello iniziale. Va
// chiamata solo da dove si disegna.
func Use(name string) {
	current = &themes[0]
	for i := range themes {
		if themes[i].name == name {
			current = &themes[i]
		}
	}
}

func (c RGB) split() (r, g, b uint8) {
	v := current.colors[c]
	return uint8(v >> 16), uint8(v >> 8), uint8(v)
}

func (c RGB) Color() color.Color {
	r, g, b := c.split()
	return color.RGBA{r, g, b, 255}
}

// Underline aggiunge una sottolineatura colorata allo stile appena impostato.
func Underline(c RGB) string {
	r, g, b := c.split()
	return fmt.Sprintf("\x1b[4;58;2;%d;%d;%dm", r, g, b)
}

const Reset = "\x1b[0m"

// SGR restituisce la sequenza che imposta testo e sfondo, azzerando il resto.
func SGR(fg, bg RGB, bold bool) string {
	b := ""
	if bold {
		b = "1;"
	}
	fr, fg_, fb := fg.split()
	br, bg_, bb := bg.split()
	return fmt.Sprintf("\x1b[0;%s38;2;%d;%d;%d;48;2;%d;%d;%dm", b, fr, fg_, fb, br, bg_, bb)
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
