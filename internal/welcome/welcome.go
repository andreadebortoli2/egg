// Package welcome disegna la schermata senza file aperti: un uovo al centro e
// i comandi principali intorno.
package welcome

import (
	"fmt"
	"math"
	"strings"

	"github.com/andreadebortoli2/egg/internal/keymap"
	"github.com/andreadebortoli2/egg/internal/lang"
	"github.com/andreadebortoli2/egg/internal/theme"
)

type rgb [3]float64

func hex(v uint32) rgb { return rgb{float64(v >> 16 & 255), float64(v >> 8 & 255), float64(v & 255)} }

func slot(c theme.RGB) rgb {
	r, g, b, _ := c.Color().RGBA()
	return rgb{float64(r >> 8), float64(g >> 8), float64(b >> 8)}
}

func mix(a, b rgb, t float64) rgb {
	t = max(0, min(1, t))
	for i := range a {
		a[i] += (b[i] - a[i]) * t
	}
	return a
}

// ---- uovo ----

// I colori dell'uovo sono gli stessi in tutti i temi.
var (
	white = []rgb{hex(0xa9a8a6), hex(0xc6c4bf), hex(0xdbd8d1), hex(0xe9e5dc)}
	shell = []rgb{hex(0x7d6f58), hex(0xa39478), hex(0xc9bb9c), hex(0xe4d9bf)}
	yolk  = []rgb{hex(0xc25e12), hex(0xe08a1c), hex(0xf0a928), hex(0xf9c440), hex(0xffdc6b)}
	ring  = hex(0xe8821c)
	core  = hex(0xfbc62f)
	edge  = hex(0x4a3a28)
	glint = hex(0xfff3c4)
	shine = hex(0xffffff)
	glow  = hex(0x7d3c0e)
	grid  = hex(0xc9803a)
)

var bayer = [4][4]float64{{0, 8, 2, 10}, {12, 4, 14, 6}, {3, 11, 1, 9}, {15, 7, 13, 5}}

// ramp sceglie il colore v di una scala; i valori intermedi sono puntinati.
func ramp(cols []rgb, v float64, px, py int) rgb {
	v = max(0, min(float64(len(cols)-1), v))
	i := int(v)
	if i < len(cols)-1 && v-float64(i) > (bayer[py%4][px%4]+.5)/16 {
		i++
	}
	return cols[i]
}

// oval è minore di 1 dentro un uovo di semiassi a e b, con la punta in alto a
// sinistra.
func oval(x, y, a, b float64) float64 {
	const ax, ay = -.50, -.866
	u, v := (x*ax+y*ay)/a, y*ax-x*ay
	return math.Hypot(u, v/(b*(1-.17*u)))
}

func degrees(y, x float64) float64 { return math.Atan2(y, x) * 180 / math.Pi }

func sq(x float64) float64 { return x * x }

// egg è il colore nel punto x, y, dove 1 è il semiasse maggiore, lungo r mezze
// righe; ok è falso fuori dall'uovo. px e py servono al puntinato.
func egg(x, y float64, px, py int, r float64) (c rgb, ok bool) {
	f := oval(x, y, 1, .745)
	if f > 1 {
		s := oval(x+.055, y-.075, 1, .76)
		if s > 1 {
			return c, false
		}
		v := 2.9 - 2.3*max(0, y*.6-x*.5)
		if s > .965 {
			v -= .8
		}
		if x < -.5 {
			v += .4
		}
		return ramp(shell, v, px, py), true
	}
	e := 1.6 / r
	if f > 1-e*.75 {
		if x*.8-y*.6 < .12 {
			return edge, true
		}
		return shell[2], true
	}
	u, v := x-.085, y-.125
	g := oval(u, v, .50, .435)
	if g > 1 {
		if a := degrees(y, x); f > .74 && f < .80 && (a > 172 || a < -138) {
			return shine, true
		}
		shadow := max(0, 1-(g-1)/.10) * 1.3
		return ramp(white, 3.1-shadow-max(0, (f-.80)/.2)*1.7-.35*max(0, x+y), px, py), true
	}
	a := degrees(v, u)
	lu, lv := (u-.045)*.8+(v+.095)*.6, (v+.095)*.8-(u-.045)*.6
	switch {
	case g > 1-e*1.7:
		return yolk[0], true
	case sq(lu/.062)+sq(lv/.022) < 1:
		return glint, true
	case g > .77 && g < .87 && a > -80 && a < -18:
		return ramp([]rgb{yolk[3], glint}, 1-math.Abs(a+49)/45, px, py), true
	case g > .80 && g < .88 && a > 95 && a < 165:
		return ramp([]rgb{yolk[2], yolk[4]}, 1-math.Abs(a-130)/40, px, py), true
	case g < .36:
		return ramp([]rgb{ring, core}, (.40-g)/.14, px, py), true
	case g < .58:
		return ring, true
	}
	t := 1.6 + 2.2*math.Sin((g-.58)/.42*math.Pi)
	if v > .2 {
		t -= .5
	}
	return ramp(yolk, t, px, py), true
}

// ---- celle ----

type cell struct {
	ch     rune
	fg, bg rgb
	bold   bool
}

// quads sono i quarti di cella: bit 0 e 1 sopra, 2 e 3 sotto.
var quads = []rune(" ▘▝▀▖▌▞▛▗▚▐▜▄▙▟█")

// quarter riduce i quattro quarti di una cella ai due colori che un terminale
// può mostrare, scegliendo la divisione che li altera meno.
func quarter(c [4]rgb) cell {
	var out cell
	best := math.Inf(1)
	for m := range 8 {
		var avg [2]rgb
		var n [2]float64
		for i, q := range c {
			k := m >> i & 1
			n[k]++
			for j := range q {
				avg[k][j] += q[j]
			}
		}
		for k := range avg {
			for j := range avg[k] {
				avg[k][j] /= max(1, n[k])
			}
		}
		e := 0.
		for i, q := range c {
			for j := range q {
				e += sq(q[j] - avg[m>>i&1][j])
			}
		}
		if e < best-1 {
			best, out = e, cell{ch: quads[m], fg: avg[1], bg: avg[0]}
		}
	}
	return out
}

// ---- schermata ----

type command struct{ key, text string }

func (c command) tr() command { return command{lang.T(keymap.Label(c.key)), lang.T(c.text)} }

var (
	left = []command{{"ctrl+p", "cerca un file"}, {"ctrl+p %", "cerca testo"},
		{"ctrl+o", "apri una cartella"}, {"ctrl+n", "nuovo file"}}
	right = []command{{"ctrl+p >", "tutti i comandi"}, {"ctrl+shift+g", "modifiche e commit"},
		{"ctrl+ò", "terminale"}, {"f10", "aiuto"}}
	below = [2][]command{{left[0], left[2], right[0]}, {left[1], left[3], right[3]}}
)

type canvas struct {
	w, h  int
	cells []cell
}

func (c *canvas) put(x, y int, s string, fg rgb, bold bool) {
	for _, r := range s {
		if x >= 0 && x < c.w && y >= 0 && y < c.h {
			p := &c.cells[y*c.w+x]
			p.ch, p.fg, p.bold = r, fg, bold
		}
		x++
	}
}

func line(n int) string { return strings.Repeat("─", max(0, n)) }

var cache struct {
	w, h  int
	theme string
	lang  string
	lines []string
}

// View disegna la schermata in w colonne e h righe. Va chiamata solo da dove
// si disegna: ricorda l'ultimo risultato.
func View(w, h int) []string {
	if cache.lines == nil || cache.w != w || cache.h != h || cache.theme != theme.Name() || cache.lang != lang.Code() {
		cache.w, cache.h, cache.theme, cache.lang = w, h, theme.Name(), lang.Code()
		cache.lines = draw(w, h).lines()
	}
	return append([]string(nil), cache.lines...)
}

func draw(w, h int) *canvas {
	w, h = max(0, w), max(0, h)
	bg, fg, dim, accent := slot(theme.Bg), slot(theme.Fg), slot(theme.Dim), slot(theme.Accent)
	c := &canvas{w, h, make([]cell, w*h)}
	for i := range c.cells {
		c.cells[i] = cell{ch: ' ', fg: dim, bg: bg}
	}
	side := w >= 74 && h >= 16
	labels, under := 40, 0 // spazio per i comandi: ai lati o sotto
	if !side {
		labels, under = 0, 5
	}
	eh := h - under // altezza della parte con l'uovo
	margin := 2
	if h >= 22 {
		margin = 4
	}
	r := min(float64(eh-margin)/.97, float64(w-labels-6)/1.72, 44)
	if r < 9 { // troppo piccolo per riconoscerlo: solo i comandi
		c.commands(max(0, (h-3)/2), fg, accent)
		return c
	}

	cx, cy := float64(w)/2, float64(eh) // cy in mezze righe
	mid := int(cx)
	for y := range eh {
		for x := range w {
			d := math.Hypot(float64(x)+.5-cx, float64(2*y+1)-cy) / r
			t := math.Pow(max(0, 1-d/1.45), 1.2) * .8
			base := mix(bg, glow, t)
			var q [4]rgb
			inside := false
			for i := range q {
				sx, sy := i%2, i/2
				px, ok := egg((float64(x)+.25+.5*float64(sx)-cx)/r, (float64(2*y+sy)+.5-cy)/r, x, 2*y+sy, r)
				if q[i] = px; !ok {
					q[i] = base
				}
				inside = inside || ok
			}
			p := &c.cells[y*w+x]
			if inside {
				*p = quarter(q)
				continue
			}
			p.bg, p.fg = base, mix(base, grid, min(.5, t))
			if gx, gy := (x-mid)%8 == 0, (y-eh/2)%4 == 0; t <= .03 {
			} else if gx && gy {
				p.ch = '┼'
			} else if gx {
				p.ch = '│'
			} else if gy {
				p.ch = '─'
			}
		}
	}

	soft := mix(dim, accent, .35)
	if h >= 22 { // squadre sopra e sotto
		n := int(r * .62)
		top := max(0, int(cy/2-r*.52-1))
		c.put(mid-n, top, "┌"+line(n-1)+"┼"+line(n-1)+"┐", soft, false)
		c.put(mid-n, eh-1-top, "└"+line(n-1)+"┼"+line(n-1)+"┘", soft, false)
	}
	if !side {
		c.commands(eh+1, dim, accent)
		return c
	}
	in := func(x, y int) bool {
		for _, k := range []float64{.5, 1.5} {
			if _, ok := egg((float64(x)+.5-cx)/r, (float64(2*y)+k-cy)/r, 0, 0, r); ok {
				return true
			}
		}
		return false
	}
	spread := min(float64(h-1), 1.13*r)
	for i := range left {
		y := int(math.Round(float64(h-1)/2 + (float64(i)*.22-.33)*spread))
		a, b := mid, mid // dove comincia e finisce l'uovo su questa riga
		for a > 0 && in(a-1, y) {
			a--
		}
		for b < w-1 && in(b+1, y) {
			b++
		}
		l := left[i].tr()
		x := max(2, int(cx-r*.86)-22)
		c.put(x, y, l.key, accent, true)
		c.put(x, y+1, l.text, fg, false)
		from := x + len([]rune(l.key)) + 1
		c.put(from, y, line(a-from-1)+"╴", soft, false)

		l = right[i].tr()
		x = min(w-2-max(len([]rune(l.key)), len([]rune(l.text))), int(cx+r*.86)+4)
		c.put(x, y, l.key, accent, true)
		c.put(x, y+1, l.text, fg, false)
		c.put(b+1, y, "╶"+line(x-b-3), soft, false)
	}
	return c
}

// commands scrive i comandi su due colonne, o una se non c'è spazio.
func (c *canvas) commands(y int, fg, accent rgb) {
	x := max(1, (c.w-56)/2)
	for i, col := range below {
		if i > 0 && c.w < 52 {
			return
		}
		for j, l := range col {
			l = l.tr()
			c.put(x+i*31, y+j, l.key, accent, true)
			c.put(x+i*31+10, y+j, l.text, fg, false)
		}
	}
}

func (c *canvas) lines() []string {
	out := make([]string, c.h)
	n := func(v float64) int { return int(v + .5) }
	for y := range out {
		var b strings.Builder
		last := ""
		for _, p := range c.cells[y*c.w : (y+1)*c.w] {
			weight := ""
			if p.bold {
				weight = "1;"
			}
			s := fmt.Sprintf("\x1b[0;%s38;2;%d;%d;%d;48;2;%d;%d;%dm", weight,
				n(p.fg[0]), n(p.fg[1]), n(p.fg[2]), n(p.bg[0]), n(p.bg[1]), n(p.bg[2]))
			if s != last {
				b.WriteString(s)
				last = s
			}
			b.WriteRune(p.ch)
		}
		out[y] = b.String()
	}
	return out
}
