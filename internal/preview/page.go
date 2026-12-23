package preview

import (
	"fmt"
	"strings"

	"github.com/andreadebortoli2/egg/internal/buffer"
	"github.com/andreadebortoli2/egg/internal/theme"
)

// maxPage limita il Markdown formattato: si ricompone a ogni cambio di larghezza.
const maxPage = 1 << 20

const pageW = 100 // oltre, le righe diventano scomode da leggere

// Page è un testo Markdown formattato.
type Page struct {
	src   string
	lines []line
	top   int
	w, h  int

	find    string
	opt     buffer.FindOptions
	origin  int
	matches []buffer.Match
	hit     int
}

// NewPage compone il testo per una larghezza.
func NewPage(src string, w int) (*Page, error) {
	if len(src) > maxPage {
		return nil, ErrTooLarge
	}
	p := &Page{src: src}
	p.layout(w)
	return p, nil
}

func (p *Page) layout(w int) {
	old, at := len(p.lines), p.top
	p.w = w
	p.lines = render(p.src, min(pageW, max(1, w-2)))
	if old > 0 {
		p.top = at * len(p.lines) / old
	}
	p.match()
}

// Keep riprende posizione e ricerca da una versione precedente.
func (p *Page) Keep(old *Page) {
	p.top, p.h = old.top, old.h
	if old.find != "" {
		p.find, p.opt, p.origin = old.find, old.opt, old.origin
		p.match()
		p.hit = clamp(old.hit, 0, max(0, len(p.matches)-1))
	}
	p.Scroll(0, 0)
}

func (p *Page) Scroll(dy, _ int) { p.top = clamp(p.top+dy, 0, max(0, len(p.lines)-p.h)) }

func (p *Page) Click(int, int) {}

func (p *Page) Key(name string) bool {
	switch name {
	case "up":
		p.Scroll(-1, 0)
	case "down":
		p.Scroll(1, 0)
	case "pgup":
		p.Scroll(1-p.h, 0)
	case "pgdown", "space":
		p.Scroll(p.h-1, 0)
	case "home", "ctrl+home":
		p.top = 0
	case "end", "ctrl+end":
		p.Scroll(len(p.lines), 0)
	default:
		return false
	}
	return true
}

func (p *Page) Lines(w, h int, _ bool) []string {
	p.h = h
	if w != p.w {
		p.layout(w)
	}
	p.Scroll(0, 0)
	out := make([]string, h)
	for y := range out {
		i := p.top + y
		s := plain.sgr() + " "
		if i < len(p.lines) {
			s += p.draw(i) + plain.sgr()
		}
		out[y] = theme.Fit(s, w)
	}
	return out
}

func (p *Page) draw(i int) string {
	var ms []buffer.Match
	first := 0
	for k, m := range p.matches {
		if m.Start.Line == i {
			if len(ms) == 0 {
				first = k
			}
			ms = append(ms, m)
		}
	}
	var sb strings.Builder
	at, k := 0, 0
	for _, s := range p.lines[i] {
		for t := s.text; t != ""; {
			for k < len(ms) && ms[k].End.Col <= at {
				k++
			}
			st, n := s.st, len(t)
			if k < len(ms) {
				switch m := ms[k]; {
				case at < m.Start.Col:
					n = min(n, m.Start.Col-at)
				default:
					n = min(n, m.End.Col-at)
					st.bg = theme.MatchBg
					if first+k == p.hit {
						st.fg, st.bg = theme.Bg, theme.Accent
					}
				}
			}
			sb.WriteString(st.sgr() + t[:n])
			t, at = t[n:], at+n
		}
	}
	return sb.String()
}

func (p *Page) Status() (left, right string) {
	if n := len(p.lines) - p.h; n > 0 {
		return "", fmt.Sprintf("%d%%", p.top*100/n)
	}
	return "", ""
}

func (p *Page) match() {
	p.matches = nil
	if p.find == "" {
		return
	}
	ls := make([]string, len(p.lines))
	for i, l := range p.lines {
		ls[i] = l.plain()
	}
	p.matches = buffer.New(ls).Find(p.find, p.opt)
	p.hit = clamp(p.hit, 0, max(0, len(p.matches)-1))
}

func (p *Page) SetFind(q string, opt buffer.FindOptions) {
	if p.find == "" {
		p.origin = p.top
	}
	p.find, p.opt, p.hit = q, opt, 0
	p.match()
	for i, m := range p.matches {
		if m.Start.Line >= p.origin {
			p.hit = i
			break
		}
	}
	p.show()
}

func (p *Page) FindNext(back bool) {
	if n := len(p.matches); n > 0 {
		if back {
			p.hit = (p.hit + n - 1) % n
		} else {
			p.hit = (p.hit + 1) % n
		}
		p.show()
	}
}

func (p *Page) show() {
	if p.hit < len(p.matches) {
		if l := p.matches[p.hit].Start.Line; l < p.top || l >= p.top+p.h {
			p.top = l - p.h/3
			p.Scroll(0, 0)
		}
	}
}

func (p *Page) FindCount() (cur, total int) {
	if len(p.matches) == 0 {
		return 0, 0
	}
	return p.hit + 1, len(p.matches)
}
