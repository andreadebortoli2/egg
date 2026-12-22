// Package palette è il riquadro con un campo di testo e un elenco filtrato.
package palette

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/sahilm/fuzzy"

	"github.com/andreadebortoli2/egg/internal/theme"
)

type Item struct {
	Label  string
	Detail string // testo secondario a destra
	Value  any
}

type source []Item

func (s source) String(i int) string { return s[i].Label }
func (s source) Len() int            { return len(s) }

type shown struct {
	index int
	hits  []int // byte evidenziati nell'etichetta
}

const (
	maxShown = 500
	maxRows  = 14
)

type Palette struct {
	Title  string
	Hint   string // mostrato quando il campo è vuoto
	Note   string // stato o errore, sotto il campo
	Input  Input
	Prompt bool // solo testo, senza elenco

	// Query estrae dal campo il testo con cui filtrare; nil lo usa tutto.
	Query func(string) string
	// Unfiltered lascia l'elenco com'è: lo filtra già chi lo produce.
	Unfiltered bool

	items    []Item
	list     []shown
	sel, top int
	listY    int
}

func New(title, text string) *Palette {
	return &Palette{Title: title, Input: NewInput(text)}
}

func (p *Palette) SetItems(items []Item) {
	p.items = items
	p.filter(false)
}

func (p *Palette) filter(reset bool) {
	if reset {
		p.sel, p.top = 0, 0
	}
	q := p.Input.Value()
	if p.Query != nil {
		q = p.Query(q)
	}
	q = strings.TrimSpace(q)
	p.list = p.list[:0]
	if q == "" || p.Unfiltered {
		for i := range min(len(p.items), maxShown) {
			p.list = append(p.list, shown{index: i})
		}
	} else {
		// gli spazi si ignorano: "app mod" trova "internal/app/model.go"
		q = strings.ReplaceAll(strings.ReplaceAll(q, " ", ""), `\`, "/")
		for _, m := range fuzzy.FindFrom(q, source(p.items)) {
			if len(p.list) == maxShown {
				break
			}
			p.list = append(p.list, shown{m.Index, m.MatchedIndexes})
		}
	}
	p.move(0)
}

func (p *Palette) move(d int) {
	p.sel = max(0, min(p.sel+d, len(p.list)-1))
	if p.sel < p.top {
		p.top = p.sel
	} else if p.sel >= p.top+maxRows {
		p.top = p.sel - maxRows + 1
	}
	p.top = max(0, min(p.top, len(p.list)-maxRows))
}

func (p *Palette) Scroll(d int) { p.move(d) }

func (p *Palette) Selected() (Item, bool) {
	if p.sel >= len(p.list) {
		return Item{}, false
	}
	return p.items[p.list[p.sel].index], true
}

// Key gestisce un tasto e dice se il testo è cambiato.
func (p *Palette) Key(k tea.KeyPressMsg) (changed bool) {
	switch k.String() {
	case "up":
		p.move(-1)
	case "down":
		p.move(1)
	case "pgup":
		p.move(-maxRows)
	case "pgdown":
		p.move(maxRows)
	default:
		_, changed = p.Input.Key(k)
		if changed {
			p.filter(true)
		}
	}
	return changed
}

func (p *Palette) Paste(s string) {
	p.Input.Insert(s)
	p.filter(true)
}

// ClickRow seleziona la voce alla riga y del riquadro.
func (p *Palette) ClickRow(y int) bool {
	i := p.top + y - p.listY
	if y < p.listY || i >= len(p.list) || y-p.listY >= maxRows {
		return false
	}
	p.sel = i
	return true
}

// View disegna il riquadro largo w e indica la cella del cursore.
func (p *Palette) View(w, maxH int) (lines []string, cx, cy int) {
	bg := theme.Raised
	inner := w - 4
	frame := theme.SGR(theme.Accent, bg, false)
	row := func(s string) string { return frame + "│ " + s + frame + " │" }
	title := " " + p.Title + " "
	lines = append(lines, frame+"╭─"+theme.SGR(theme.Accent, bg, true)+theme.Fit(title, min(inner, len([]rune(title))))+
		frame+strings.Repeat("─", max(0, inner-len([]rune(title))))+"─╮")
	text, cur := p.Input.View(inner, bg)
	if p.Input.Value() == "" && p.Hint != "" {
		text = theme.SGR(theme.Dim, bg, false) + theme.Fit(p.Hint, inner)
	}
	lines = append(lines, row(text))
	if p.Note != "" {
		lines = append(lines, row(theme.SGR(theme.Dim, bg, false)+theme.Fit(theme.Clean(p.Note), inner)))
	}
	p.listY = len(lines)
	n := min(len(p.list), maxRows, max(1, maxH-len(lines)-1))
	if p.sel >= p.top+n && n > 0 {
		p.top = p.sel - n + 1
	}
	for i := p.top; i < min(p.top+n, len(p.list)); i++ {
		it := p.items[p.list[i].index]
		rbg := bg
		if i == p.sel {
			rbg = theme.Select
		}
		lines = append(lines, row(itemRow(it, p.list[i].hits, inner, rbg)))
	}
	lines = append(lines, frame+"╰"+strings.Repeat("─", w-2)+"╯")
	return lines, 2 + cur, 1
}

func itemRow(it Item, hits []int, w int, bg theme.RGB) string {
	normal, hot := theme.SGR(theme.Fg, bg, false), theme.SGR(theme.Accent, bg, true)
	detail := theme.Clean(it.Detail)
	if detail != "" {
		detail = " " + theme.FitLeft(detail, min(w/2, len([]rune(detail))))
	}
	var sb strings.Builder
	sb.WriteString(normal)
	h := 0
	for i, r := range it.Label {
		on := h < len(hits) && hits[h] == i
		if on {
			h++
			sb.WriteString(hot)
		}
		sb.WriteString(theme.Clean(string(r)))
		if on {
			sb.WriteString(normal)
		}
	}
	return theme.Bar(sb.String(), theme.SGR(theme.Dim, bg, false)+detail, w)
}
