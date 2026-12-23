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
	Pink
	Cyan
	AddBg
	RemoveBg

	// colori del codice, separati da quelli dell'interfaccia
	Keyword
	Control // if, return…
	Func
	Type
	Const // anche numeri
	Str
	Var
	Member // proprietà e attributi
	Self   // $this, self
	Tag
	Op
	count
)

type palette struct {
	name   string
	quiet  bool // nell'albero è colorata solo l'icona
	colors [count]uint32
}

// themes elenca i temi; il primo è quello iniziale.
var themes = []palette{
	{"Notte", false, [count]uint32{
		Bg: 0x1e2030, Panel: 0x181926, Raised: 0x2a2d42, Line: 0x3b3f5c, Fg: 0xcad3f5, Dim: 0x7a81a3,
		Accent: 0xf5c26b, // il tuorlo
		Select: 0x44507a, MatchBg: 0x5e4d1f,
		Red: 0xed8796, Green: 0xa6da95, Yellow: 0xeed49f, Blue: 0x8aadf4, Purple: 0xc6a0f6, Teal: 0x8bd5ca, Orange: 0xf5a97f,
		Pink: 0xf5bde6, Cyan: 0x91d7e3,
		AddBg: 0x24392f, RemoveBg: 0x43293a,
		Keyword: 0xc6a0f6, Control: 0xf5bde6, Func: 0x8aadf4, Type: 0xeed49f, Const: 0xf5a97f, Str: 0xa6da95,
		Var: 0x8bd5ca, Member: 0x91d7e3, Self: 0xed8796, Tag: 0xed8796, Op: 0xf5bde6,
	}},
	// riposante: grigio opaco e pochi toni spenti. Nel codice solo ruggine
	// (parole chiave), sabbia (funzioni e valori) e muschio (stringhe)
	{"Terra", true, [count]uint32{
		Bg: 0x2d2e2f, Panel: 0x282929, Raised: 0x38393a, Line: 0x57595b, Fg: 0xd0ccc4, Dim: 0x989590,
		Accent: 0xd6aa74,
		Select: 0x4b4e50, MatchBg: 0x5a4f38,
		Red: 0xdd9485, Green: 0xa9b48a, Yellow: 0xd0b984, Blue: 0xa5b2ba, Purple: 0xb8abb6, Teal: 0xa5b5a8, Orange: 0xd1a680,
		Pink: 0xc8aca5, Cyan: 0xa9b8b5,
		AddBg: 0x2f3a2a, RemoveBg: 0x4a2e2c,
		Keyword: 0xcc9f82, Control: 0xcc9f82, Self: 0xcc9f82, Tag: 0xcc9f82,
		Func: 0xcfbb91, Const: 0xcfbb91, Str: 0xa6b08a,
		Type: 0xd0ccc4, Var: 0xd0ccc4, Member: 0xd0ccc4, Op: 0xb0aca5,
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

// Quiet dice se il tema vuole pochi colori: i nomi dei file restano neutri.
func Quiet() bool { return current.quiet }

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
