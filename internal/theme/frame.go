package theme

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// Box è una parte di un riquadro: il titolo sta nel bordo sopra le righe.
type Box struct {
	Title string // già colorato; il bordo riprende subito dopo
	Rows  []string
	On    bool // in uso: il bordo si accende
}

// LineColor è il colore di un bordo, acceso o spento.
func LineColor(on bool) RGB {
	if on {
		return Accent
	}
	return Line
}

// Heading compone il titolo semplice di un riquadro.
func Heading(s string, fg RGB, on bool) string {
	return SGR(LineColor(on), Bg, false) + "─" + SGR(fg, Bg, true) + " " + s + " "
}

// Frame disegna uno o più Box uno sopra l'altro, con i bordi in comune. Le
// righe devono essere larghe w; il risultato è largo w+2.
func Frame(w int, boxes ...Box) []string {
	edge := func(left, title, right string, on bool) string {
		c := SGR(LineColor(on), Bg, false)
		title = ansi.Truncate(title, w, "…")
		return c + left + title + c + strings.Repeat("─", max(0, w-ansi.StringWidth(title))) + right
	}
	var out []string
	last := false
	for i, b := range boxes {
		left, right := "╭", "╮"
		if i > 0 {
			left, right = "├", "┤"
		}
		out = append(out, edge(left, b.Title, right, b.On || last))
		side := SGR(LineColor(b.On), Bg, false) + "│"
		for _, r := range b.Rows {
			out = append(out, side+r+side)
		}
		last = b.On
	}
	return append(out, edge("╰", "", "╯", last))
}

// Parts mette in fila le parti di una barra, ognuna preceduta da un divisore.
func Parts(bg RGB, parts []string) string {
	var sb strings.Builder
	for _, p := range parts {
		sb.WriteString(SGR(Dim, bg, false) + "│ " + p + SGR(Dim, bg, false) + " ")
	}
	return sb.String()
}
