package preview

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/andreadebortoli2/egg/internal/buffer"
	"github.com/andreadebortoli2/egg/internal/lang"
	"github.com/andreadebortoli2/egg/internal/theme"
)

const maxColW = 40

type cellPos struct{ row, col int }

// Table mostra righe e colonne; le prime restano ferme mentre si scorre.
type Table struct {
	Names []string // fogli, vuoto per i CSV
	Index int

	rows   [][]string
	cols   int
	widths []int
	frozen int
	cut    bool // ci sono altre righe o colonne, non lette

	top, left int // prima riga e colonna che scorrono
	cur       cellPos
	w, h      int
	tabs      [][2]int // colonne dello schermo dei nomi dei fogli
	xs        [][3]int // colonne disegnate: da, a, indice

	find   string
	opt    buffer.FindOptions
	origin cellPos
	hits   []cellPos
	hit    int
}

func newTable(rows [][]string, frozen int, cut bool) *Table {
	for len(rows) > 0 && len(strings.Join(rows[len(rows)-1], "")) == 0 {
		rows = rows[:len(rows)-1]
	}
	t := &Table{rows: rows, cut: cut, frozen: min(frozen, len(rows)), hit: -1}
	for i, r := range rows {
		for len(r) > 0 && r[len(r)-1] == "" {
			r = r[:len(r)-1]
		}
		if len(r) > maxCols {
			r, t.cut = r[:maxCols], true
		}
		for j, s := range r {
			r[j] = theme.Clean(s)
		}
		rows[i] = r
		t.cols = max(t.cols, len(r))
	}
	t.widths = make([]int, t.cols)
	for j := range t.widths {
		t.widths[j] = 3
	}
	for _, r := range rows[:min(len(rows), 2000)] {
		for j, s := range r {
			t.widths[j] = min(maxColW, max(t.widths[j], ansi.StringWidth(s)))
		}
	}
	return t
}

// Keep riprende posizione e ricerca da una lettura precedente dello stesso foglio.
func (t *Table) Keep(old *Table) {
	if old.Index != t.Index {
		return
	}
	t.top, t.left, t.cur, t.w, t.h = old.top, old.left, old.cur, old.w, old.h
	t.cur = cellPos{clamp(t.cur.row, 0, max(0, len(t.rows)-1)), clamp(t.cur.col, 0, max(0, t.cols-1))}
	t.Scroll(0, 0)
	if old.find != "" {
		t.search(old.find, old.opt)
	}
}

func (t *Table) cell(p cellPos) string {
	if p.row < len(t.rows) && p.col < len(t.rows[p.row]) {
		return t.rows[p.row][p.col]
	}
	return ""
}

// Cell è il contenuto della cella scelta.
func (t *Table) Cell() string { return t.cell(t.cur) }

// ColumnName dà la lettera di una colonna: A, B … Z, AA.
func ColumnName(i int) string {
	s := ""
	for i++; i > 0; i = (i - 1) / 26 {
		s = string(rune('A'+(i-1)%26)) + s
	}
	return s
}

func (t *Table) gutter() int { return max(3, len(strconv.Itoa(len(t.rows)))) + 2 }

// still è il numero di righe ferme che ci stanno davvero.
func (t *Table) still() int { return clamp(t.frozen, 0, max(0, (t.h-2)/2)) }

// room è il numero di righe che scorrono.
func (t *Table) room() int {
	n := t.h - 1 - t.still()
	if len(t.Names) > 1 {
		n--
	}
	return max(1, n)
}

func (t *Table) Scroll(dy, dx int) {
	t.top = clamp(t.top+dy, t.still(), max(t.still(), len(t.rows)-1))
	if dx != 0 {
		t.left += dx / max(1, max(dx, -dx))
	}
	t.left = clamp(t.left, 0, max(0, t.cols-1))
}

// reveal porta in vista la cella scelta.
func (t *Table) reveal() {
	if r := t.cur.row; r >= t.still() {
		if r < t.top {
			t.top = r
		} else if n := t.room(); r >= t.top+n {
			t.top = r - n + 1
		}
	}
	if t.cur.col < t.left {
		t.left = t.cur.col
	}
	for t.left < t.cur.col {
		x := t.gutter()
		for j := t.left; j <= t.cur.col; j++ {
			x += t.widths[j] + 3
		}
		if x-1 <= t.w {
			break
		}
		t.left++
	}
	t.Scroll(0, 0)
}

func (t *Table) move(p cellPos) {
	t.cur = cellPos{clamp(p.row, 0, max(0, len(t.rows)-1)), clamp(p.col, 0, max(0, t.cols-1))}
	t.reveal()
}

func (t *Table) Key(name string) bool {
	p := t.cur
	switch name {
	case "up":
		p.row--
	case "down":
		p.row++
	case "left":
		p.col--
	case "right":
		p.col++
	case "pgup":
		p.row -= t.room()
	case "pgdown", "space":
		p.row += t.room()
	case "home":
		p.col = 0
	case "end":
		p.col = 0
		if p.row < len(t.rows) {
			p.col = len(t.rows[p.row]) - 1
		}
	case "ctrl+home":
		p = cellPos{}
	case "ctrl+end":
		p = cellPos{len(t.rows) - 1, t.cols - 1}
	default:
		return false
	}
	t.move(p)
	return true
}

// SheetAt dice su quale nome di foglio cade un clic, -1 se nessuno.
func (t *Table) SheetAt(x, y int) int {
	if y == t.h-1 && len(t.Names) > 1 {
		for i, s := range t.tabs {
			if x >= s[0] && x < s[1] {
				return i
			}
		}
	}
	return -1
}

func (t *Table) Click(x, y int) {
	if y < 1 || y > t.still()+t.room() {
		return
	}
	row := y - 1
	if row >= t.still() {
		row += t.top - t.still()
	}
	if row >= len(t.rows) {
		return
	}
	for _, c := range t.xs {
		if x >= c[0] && x < c[1] {
			t.move(cellPos{row, c[2]})
			return
		}
	}
}

func numeric(s string) bool {
	digits := false
	for _, r := range s {
		switch {
		case r >= '0' && r <= '9':
			digits = true
		case !strings.ContainsRune(" .,+-%€$£'\u00a0", r):
			return false
		}
	}
	return digits
}

func (t *Table) Lines(w, h int, on bool) []string {
	if w != t.w || h != t.h {
		t.w, t.h = w, h
		t.reveal()
	}
	out := make([]string, 0, h)
	line, dim := theme.SGR(theme.Line, theme.Bg, false), theme.SGR(theme.Dim, theme.Bg, false)
	gw := t.gutter()

	var sb strings.Builder
	sb.WriteString(dim + strings.Repeat(" ", gw))
	t.xs = t.xs[:0]
	x := gw
	for j := t.left; j < t.cols && x < w; j++ {
		cw := t.widths[j]
		t.xs = append(t.xs, [3]int{x, x + cw + 2, j})
		c := dim
		if j == t.cur.col {
			c = theme.SGR(theme.Accent, theme.Bg, true)
		}
		name := ColumnName(j)
		pad := max(0, cw+2-len(name))
		sb.WriteString(c + strings.Repeat(" ", pad/2) + name + strings.Repeat(" ", pad-pad/2) + line + "│")
		x += cw + 3
	}
	out = append(out, theme.Fit(sb.String(), w))

	found := make(map[cellPos]bool, len(t.hits))
	if t.find != "" {
		for _, p := range t.hits {
			if p.row < t.still() || p.row >= t.top && p.row < t.top+t.room() {
				found[p] = true
			}
		}
	}
	for y := range t.still() + t.room() {
		i := y
		if y >= t.still() {
			i = t.top + y - t.still()
		}
		if i >= len(t.rows) {
			out = append(out, line+theme.Fit(strings.Repeat(" ", gw-2)+"~", w))
			continue
		}
		sb.Reset()
		c := line
		if i == t.cur.row {
			c = theme.SGR(theme.Accent, theme.Bg, false)
		}
		fmt.Fprintf(&sb, "%s%*d  ", c, gw-2, i+1)
		for _, col := range t.xs {
			p := cellPos{i, col[2]}
			s, cw := t.cell(p), t.widths[p.col]
			fg, bg, bold := theme.Fg, theme.Bg, false
			if i < t.frozen {
				fg, bold = theme.Accent, true
			}
			switch {
			case p == t.cur && found[p]:
				fg, bg = theme.Bg, theme.Accent
			case p == t.cur && on:
				bg = theme.Select
			case p == t.cur:
				bg = theme.Raised
			case found[p]:
				bg = theme.MatchBg
			}
			text := theme.Fit(s, cw)
			if n := ansi.StringWidth(s); n < cw && i >= t.frozen && numeric(s) {
				text = strings.Repeat(" ", cw-n) + s
			}
			sb.WriteString(theme.SGR(fg, bg, bold) + " " + text + " " + line + "│")
		}
		out = append(out, theme.Fit(sb.String(), w))
	}
	if len(t.Names) > 1 {
		out = append(out, t.sheets(w))
	}
	for len(out) < h {
		out = append(out, dim+strings.Repeat(" ", w))
	}
	return out[:h]
}

// sheets disegna i nomi dei fogli, scorrendo finché si vede quello aperto.
func (t *Table) sheets(w int) string {
	t.tabs = t.tabs[:0]
	x := 0
	for _, n := range t.Names {
		end := x + ansi.StringWidth(theme.Clean(n)) + 2
		t.tabs = append(t.tabs, [2]int{x, end})
		x = end + 1
	}
	off := max(0, t.tabs[t.Index][1]-w)
	var sb strings.Builder
	for i, n := range t.Names {
		fg := theme.Dim
		if i == t.Index {
			fg = theme.Accent
		}
		if i > 0 {
			sb.WriteString(theme.SGR(theme.Line, theme.Panel, false) + "│")
		}
		sb.WriteString(theme.SGR(fg, theme.Panel, i == t.Index) + " " + theme.Clean(n) + " ")
		t.tabs[i][0] -= off
		t.tabs[i][1] -= off
	}
	return theme.SGR(theme.Dim, theme.Panel, false) + theme.Fit(ansi.Cut(sb.String(), off, off+w), w)
}

func (t *Table) Status() (left, right string) {
	right = fmt.Sprintf(lang.T("%d righe × %d colonne"), len(t.rows), t.cols)
	if t.cut {
		right = fmt.Sprintf(lang.T("solo le prime %d righe × %d colonne"), len(t.rows), t.cols)
	}
	if len(t.rows) == 0 {
		return lang.T("vuoto"), right
	}
	return ColumnName(t.cur.col) + strconv.Itoa(t.cur.row+1) + "  " + t.Cell(), right
}

func (t *Table) search(q string, opt buffer.FindOptions) {
	t.find, t.opt, t.hits, t.hit = q, opt, nil, -1
	if q == "" {
		return
	}
	if !opt.Case {
		q = strings.ToLower(q)
	}
	for i, r := range t.rows {
		for j, s := range r {
			if !opt.Case {
				s = strings.ToLower(s)
			}
			if contains(s, q, opt.Word) {
				if p := (cellPos{i, j}); p == t.cur {
					t.hit = len(t.hits)
				}
				t.hits = append(t.hits, cellPos{i, j})
			}
		}
	}
}

func contains(s, q string, word bool) bool {
	for from := 0; ; {
		i := strings.Index(s[from:], q)
		if i < 0 {
			return false
		}
		i += from
		if !word || buffer.WholeWord(s, i, i+len(q)) {
			return true
		}
		from = i + len(q)
	}
}

func (t *Table) SetFind(q string, opt buffer.FindOptions) {
	if t.find == "" {
		t.origin = t.cur
	}
	t.search(q, opt)
	if q == "" || len(t.hits) == 0 {
		return
	}
	t.hit = 0
	for i, p := range t.hits {
		if p.row > t.origin.row || p.row == t.origin.row && p.col >= t.origin.col {
			t.hit = i
			break
		}
	}
	t.move(t.hits[t.hit])
}

func (t *Table) FindNext(back bool) {
	n := len(t.hits)
	if n == 0 {
		return
	}
	switch {
	case back:
		t.hit = (max(t.hit, 0) + n - 1) % n
	default:
		t.hit = (t.hit + 1) % n
	}
	t.move(t.hits[t.hit])
}

func (t *Table) FindCount() (cur, total int) { return t.hit + 1, len(t.hits) }
