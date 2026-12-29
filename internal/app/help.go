package app

import (
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/andreadebortoli2/egg/internal/keymap"
	"github.com/andreadebortoli2/egg/internal/lang"
	"github.com/andreadebortoli2/egg/internal/theme"
)

type helpGroup struct {
	title string
	rows  [][2]string
}

// helpCols sono i comandi base, nelle due colonne del riquadro di f10.
var helpCols = [2][]helpGroup{
	{
		{"Muoversi", [][2]string{
			{"ctrl+p", "cerca un file"},
			{"ctrl+p >", "tutti i comandi"},
			{"ctrl+p %", "cerca testo nella repo"},
			{"ctrl+o", "apri una cartella"},
			{"ctrl+b", "albero dei file"},
			{"ctrl+pag↑↓", "cambia tab"},
			{"ctrl+f / ctrl+g", "trova / vai alla riga"},
		}},
		{"File e repo", [][2]string{
			{"ctrl+n / alt+n", "nuovo file / cartella"},
			{"ctrl+s / ctrl+w", "salva / chiudi tab"},
			{"ctrl+shift+g", "modifiche e commit"},
			{"alt+v", "tabella / formattato"},
			{"ctrl+ò", "terminale"},
			{"ctrl+q", "esci"},
		}},
	},
	{
		{"Modificare", [][2]string{
			{"alt+↑ / alt+↓", "sposta la riga"},
			{"alt+shift+↓", "copia la riga sotto"},
			{"ctrl+d", "prossima ripetizione"},
			{"ctrl+shift+l", "tutte le ripetizioni"},
			{"ctrl+z / ctrl+y", "annulla / ripeti"},
			{"ctrl+k ctrl+c", "commenta / scommenta"},
			{"alt+shift+f", "formatta"},
		}},
		{"Codice", [][2]string{
			{"ctrl+spazio", "suggerimenti"},
			{"f1", "informazioni"},
			{"f2", "rinomina simbolo"},
			{"f3 / shift+f3", "definizione / indietro"},
			{"f4", "trova utilizzi"},
			{"f8", "prossimo problema"},
		}},
	},
}

func (m *Model) helpView() []string {
	w := m.boxW()
	inner := w - 4
	bg := theme.Raised
	frame := theme.SGR(theme.Accent, bg, false)
	column := func(groups []helpGroup, w int) []string {
		var out []string
		for i, g := range groups {
			if i > 0 {
				out = append(out, theme.Fit("", w))
			}
			out = append(out, theme.SGR(theme.Accent, bg, true)+theme.Fit(lang.T(g.title), w))
			for _, r := range g.rows {
				key := theme.Fit(lang.T(keymap.Label(r[0])), min(17, w))
				out = append(out, theme.SGR(theme.Teal, bg, false)+key+theme.SGR(theme.Fg, bg, false)+theme.Fit(lang.T(r[1]), w-ansi.StringWidth(key)))
			}
		}
		return out
	}
	var rows []string
	if inner >= 80 {
		lw := inner / 2
		left, right := column(helpCols[0], lw), column(helpCols[1], inner-lw)
		for i := range max(len(left), len(right)) {
			l, r := theme.Fit("", lw), theme.Fit("", inner-lw)
			if i < len(left) {
				l = left[i]
			}
			if i < len(right) {
				r = right[i]
			}
			rows = append(rows, l+r)
		}
	} else {
		rows = column(append(append([]helpGroup{}, helpCols[0]...), helpCols[1]...), inner)
	}
	if room := max(1, m.h-boxY-4); len(rows) > room {
		rows = append(rows[:room-1], theme.SGR(theme.Dim, bg, false)+theme.Fit(lang.T("… il resto è in ctrl+p >"), inner))
	}
	title := lang.T("─ Comandi base ")
	out := []string{frame + "╭" + theme.Fit(title, min(w-2, ansi.StringWidth(title))) + strings.Repeat("─", max(0, w-2-ansi.StringWidth(title))) + "╮"}
	for _, r := range rows {
		out = append(out, frame+"│ "+theme.SGR(theme.Fg, bg, false)+r+frame+" │")
	}
	return append(out, frame+"╰"+strings.Repeat("─", w-2)+"╯")
}
