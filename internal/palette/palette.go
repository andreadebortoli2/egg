// Package palette è il riquadro con un campo di testo e un elenco filtrato.
package palette

import (
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/sahilm/fuzzy"

	"github.com/andreadebortoli2/egg/internal/theme"
)

type Item struct {
	Label  string
	Detail string // testo secondario a destra
	Value  any
	Marks  [][2]int // parti dell'etichetta da evidenziare, da byte a byte
	Badge  string   // segno in fondo alla riga, sempre intero

	Faint     bool // meno importante: più tenue e dopo le altre
	Removable bool // si può togliere dall'elenco con ×
}

// Toggle è un'opzione da accendere o spegnere, mostrata sotto il campo.
type Toggle struct {
	Label, Key string
	On         bool
}

func (t Toggle) text() string {
	box := "[ ] "
	if t.On {
		box = "[x] "
	}
	return box + t.Label + " " + t.Key
}

const toggleGap = "    "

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
	Title   string
	Hint    string // mostrato quando il campo è vuoto
	Note    string // stato o errore, sotto il campo
	Input   Input
	Prompt  bool // solo testo, senza elenco
	Toggles []Toggle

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
		slices.SortStableFunc(p.list, func(a, b shown) int {
			switch x, y := p.items[a.index].Faint, p.items[b.index].Faint; {
			case x == y:
				return 0
			case y:
				return -1
			}
			return 1
		})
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

// Reset torna alla prima voce.
func (p *Palette) Reset() { p.sel, p.top = 0, 0 }

// ToggleAt restituisce il tasto dell'opzione nella cella x, y del riquadro.
func (p *Palette) ToggleAt(x, y int) string {
	if y != 2 {
		return ""
	}
	from := 2
	for _, t := range p.Toggles {
		to := from + ansi.StringWidth(t.text())
		if x >= from && x < to {
			return t.Key
		}
		from = to + len(toggleGap)
	}
	return ""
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

const removeLabel = " × "

// RemoveAt sceglie la riga di cui la cella x, y del riquadro largo w è il
// pulsante ×; false se non lo è.
func (p *Palette) RemoveAt(x, y, w int) bool {
	end := w - 2
	if x < end-len([]rune(removeLabel)) || x >= end || !p.rowRemovable(y) {
		return false
	}
	return p.ClickRow(y)
}

func (p *Palette) rowRemovable(y int) bool {
	i := p.top + y - p.listY
	return y >= p.listY && i < len(p.list) && p.items[p.list[i].index].Removable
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
	if len(p.Toggles) > 0 {
		var sb strings.Builder
		for i, t := range p.Toggles {
			c := theme.Dim
			if t.On {
				c = theme.Accent
			}
			if i > 0 {
				sb.WriteString(toggleGap)
			}
			sb.WriteString(theme.SGR(c, bg, t.On) + t.text())
		}
		lines = append(lines, row(theme.Fit(sb.String(), inner)))
	}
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
	fg := theme.Fg
	if it.Faint {
		fg = theme.Dim
	}
	normal, hot, mark := theme.SGR(fg, bg, false), theme.SGR(theme.Accent, bg, true), theme.SGR(theme.Fg, theme.MatchBg, true)
	detail := theme.Clean(it.Detail)
	if detail != "" {
		detail = " " + theme.FitLeft(detail, min(w/2, len([]rune(detail))))
	}
	var sb strings.Builder
	sb.WriteString(normal)
	h, k, marked := 0, 0, false
	for i, r := range it.Label {
		for k < len(it.Marks) && i >= it.Marks[k][1] {
			k++
		}
		if in := k < len(it.Marks) && i >= it.Marks[k][0]; in != marked {
			marked = in
			sb.WriteString(map[bool]string{true: mark, false: normal}[in])
		}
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
	if marked {
		sb.WriteString(normal)
	}
	right := theme.SGR(theme.Dim, bg, false) + detail
	if it.Badge != "" {
		right += theme.SGR(theme.Teal, bg, false) + "  " + it.Badge
		if it.Removable {
			right += theme.SGR(theme.Dim, bg, false) + removeLabel
		} else {
			right += strings.Repeat(" ", len([]rune(removeLabel)))
		}
	}
	return theme.Bar(sb.String(), right, w)
}
