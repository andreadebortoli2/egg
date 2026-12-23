package diffview

import (
	"sort"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/andreadebortoli2/egg/internal/buffer"
	"github.com/andreadebortoli2/egg/internal/git"
	"github.com/andreadebortoli2/egg/internal/theme"
)

// finder è la ricerca nel diff, con le stesse regole di quella dell'editor.
type finder struct {
	text    string
	opt     buffer.FindOptions
	matches []buffer.Match // posizioni nel testo mostrato
	hit     int            // occorrenza scelta, -1 se nessuna
	origin  int            // riga da cui si è cominciato
}

// shown è il testo di una riga come si vede.
func shown(l git.DiffLine) string { return theme.Clean(expandTabs(l.Text)) }

func (v *View) StartFind() {
	v.cur = v.line()
	v.find = finder{hit: -1, origin: v.cur}
}

func (v *View) StopFind() { v.find = finder{hit: -1} }

// SetFind cerca q dalla riga di partenza; se non c'è ci torna.
func (v *View) SetFind(q string, opt buffer.FindOptions) {
	v.find.text, v.find.opt, v.find.hit = q, opt, -1
	v.search()
	if !v.findFrom(v.find.origin) {
		v.cur = v.find.origin
		v.reveal()
	}
}

// search ricalcola le occorrenze quando cambia il testo cercato o il diff.
func (v *View) search() {
	f := &v.find
	col := -1
	if f.hit >= 0 && f.hit < len(f.matches) {
		col = f.matches[f.hit].Start.Col
	}
	f.matches, f.hit = nil, -1
	if f.text == "" {
		return
	}
	lines := make([]string, len(v.lines))
	for i, l := range v.lines {
		lines[i] = shown(l)
	}
	f.matches = buffer.New(lines).Find(f.text, f.opt)
	if col < 0 {
		return
	}
	for i, m := range v.matchesOn(v.cur) { // resta scelta quella di prima
		if m.Start.Col == col {
			f.hit = v.firstMatch(v.cur) + i
		}
	}
}

// firstMatch è la prima occorrenza dalla riga in poi.
func (v *View) firstMatch(line int) int {
	return sort.Search(len(v.find.matches), func(i int) bool { return v.find.matches[i].Start.Line >= line })
}

func (v *View) matchesOn(line int) []buffer.Match {
	return v.find.matches[v.firstMatch(line):v.firstMatch(line+1)]
}

func (v *View) findFrom(line int) bool {
	n := len(v.find.matches)
	if n == 0 {
		return false
	}
	v.goTo(v.firstMatch(line) % n)
	return true
}

func (v *View) FindNext(back bool) bool {
	n := len(v.find.matches)
	switch {
	case n == 0:
		return false
	case back && v.find.hit < 0:
		v.goTo((v.firstMatch(v.line()) + n - 1) % n)
	case back:
		v.goTo((v.find.hit + n - 1) % n)
	case v.find.hit < 0:
		return v.findFrom(v.line())
	default:
		v.goTo((v.find.hit + 1) % n)
	}
	return true
}

func (v *View) FindCount() (cur, total int) { return v.find.hit + 1, len(v.find.matches) }

// goTo sceglie un'occorrenza e la porta in vista, anche di lato.
func (v *View) goTo(i int) {
	m := v.find.matches[i]
	v.find.hit, v.cur = i, m.Start.Line
	v.reveal()
	l := v.lines[v.cur]
	if !changed(l) && l.Kind != git.Context {
		return // titoli e messaggi non scorrono di lato
	}
	s := shown(l)
	from, to := ansi.StringWidth(s[:m.Start.Col]), ansi.StringWidth(s[:m.End.Col])
	if to <= v.tw {
		v.dleft = 0
	} else if from < v.dleft || to > v.dleft+v.tw {
		v.dleft = max(0, from-v.tw/3)
	}
}

// reveal porta in vista la riga scelta, con un po' di contesto sopra.
func (v *View) reveal() {
	if v.cur < v.dtop || v.cur >= v.dtop+v.dh {
		v.dtop = v.cur - v.dh/3
		v.Scroll(0, 0)
	}
}

// mark evidenzia le occorrenze nella riga i; base è lo stile del resto.
func (v *View) mark(i int, s, base string) string {
	ms := v.matchesOn(i)
	if len(ms) == 0 {
		return base + s
	}
	var sb strings.Builder
	sb.WriteString(base)
	from, first := 0, v.firstMatch(i)
	for k, m := range ms {
		c := theme.SGR(theme.Fg, theme.MatchBg, false)
		if first+k == v.find.hit {
			c = theme.SGR(theme.Bg, theme.Accent, false)
		}
		sb.WriteString(s[from:m.Start.Col] + c + s[m.Start.Col:m.End.Col] + base)
		from = m.End.Col
	}
	return sb.String() + s[from:]
}
