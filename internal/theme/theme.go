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
	// riposante: grigio e pochi toni caldi. Nel codice solo ruggine
	// (parole chiave), sabbia (funzioni e valori) e muschio (stringhe)
	{"Terra", true, [count]uint32{
		Bg: 0x262728, Panel: 0x202122, Raised: 0x333436, Line: 0x55575a, Fg: 0xe3ded4, Dim: 0x9a968e,
		Accent: 0xe6ac66,
		Select: 0x4a4e52, MatchBg: 0x65502a,
		Red: 0xe88c79, Green: 0xabbf7c, Yellow: 0xdfc079, Blue: 0x9bb5c8, Purple: 0xbfa8c0, Teal: 0x9bbca6, Orange: 0xe0a672,
		Pink: 0xd6a89e, Cyan: 0x9cbfbd,
		AddBg: 0x29351f, RemoveBg: 0x472824,
		Keyword: 0xdf9b70, Control: 0xdf9b70, Self: 0xdf9b70, Tag: 0xdf9b70,
		Func: 0xe2c484, Const: 0xe2c484, Str: 0xabbf7c,
		Type: 0xe3ded4, Var: 0xe3ded4, Member: 0xe3ded4, Op: 0xbdb7ac,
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

// Muted è come SGR, ma avvicina il testo allo sfondo: resta leggibile e si
// nota meno del resto.
func Muted(fg, bg RGB) string {
	mix := func(a, b uint8) int { return (int(a)*55 + int(b)*45) / 100 }
	fr, fg_, fb := fg.split()
	br, bg_, bb := bg.split()
	return fmt.Sprintf("\x1b[0;38;2;%d;%d;%d;48;2;%d;%d;%dm", mix(fr, br), mix(fg_, bg_), mix(fb, bb), br, bg_, bb)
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
