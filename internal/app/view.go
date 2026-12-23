package app

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/andreadebortoli2/egg/internal/buffer"
	"github.com/andreadebortoli2/egg/internal/theme"
)

// Righe dello schermo: 0 intestazione, 1 tab, 2..h-2 corpo, h-1 stato.
const bodyY = 2

func (m *Model) bodyH() int { return max(1, m.h-bodyY-1) }

func (m *Model) sideW() int {
	if !m.showSidebar {
		return 0
	}
	return min(max(20, m.w/4), 40, max(1, m.w-20))
}

// mainX è la colonna dove inizia l'editor, dopo la linea divisoria.
func (m *Model) mainX() int {
	if s := m.sideW(); s > 0 {
		return s + 1
	}
	return 0
}

func (m *Model) mainW() int { return max(1, m.w-m.mainX()) }

func (m *Model) layout() {
	if d := m.doc(); d != nil {
		d.ed.SetSize(m.mainW(), m.bodyH())
	}
}

func plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}

func (m *Model) View() tea.View {
	v := tea.NewView("")
	v.AltScreen = true
	v.ReportFocus = true
	v.MouseMode = tea.MouseModeCellMotion
	v.BackgroundColor, v.ForegroundColor = theme.Bg.Color(), theme.Fg.Color()
	v.WindowTitle = "egg · " + theme.Clean(filepath.Base(m.root))
	if m.w < 30 || m.h < 6 {
		v.SetContent(theme.Fit("Finestra troppo piccola", m.w))
		return v
	}
	lines := make([]string, 0, m.h)
	lines = append(lines, m.header())
	side, main := m.sidebar(m.bodyH()+1), m.main()
	sep := theme.SGR(theme.Line, theme.Bg, false) + "│"
	for y := range main {
		if side != nil {
			lines = append(lines, side[y]+sep+main[y])
		} else {
			lines = append(lines, main[y])
		}
	}
	status, findX := m.status()
	lines = append(lines, status)

	cx, cy, cursor := -1, -1, false
	switch {
	case m.dialog != nil:
		m.place(lines, m.dialogView())
	case m.overlay != nil:
		box, bx, by := m.overlay.View(m.boxW(), m.h-4)
		x, y := m.place(lines, box)
		cx, cy, cursor = x+bx, y+by, true
	case m.help:
		m.place(lines, m.helpView())
	case m.finding:
		cx, cy, cursor = findX, m.h-1, true
	case m.focus == onEditor && !m.changes && m.doc() != nil:
		cx, cy, cursor = m.doc().ed.Cursor()
		cx, cy = cx+m.mainX(), cy+bodyY
		if cursor {
			m.popup(lines, cx, cy)
		}
	}
	if cursor {
		v.Cursor = tea.NewCursor(cx, cy)
		v.Cursor.Shape = tea.CursorBar
		v.Cursor.Color = theme.Accent.Color()
	}
	v.SetContent(strings.Join(lines, theme.Reset+"\n") + theme.Reset)
	return v
}

// popup disegna suggerimenti o informazioni accanto al cursore: sotto se c'è
// posto, altrimenti sopra.
func (m *Model) popup(lines []string, cx, cy int) {
	below, above := m.h-2-cy, cy-bodyY
	room := below
	if below < 5 && above > below {
		room = above
	}
	var box []string
	switch {
	case m.hover != "":
		box = m.hoverView(m.mainW(), room)
	case m.comp != nil:
		b := m.comp.d.ed.Buf
		typed := b.Line(m.comp.line)[m.comp.start:max(m.comp.start, b.Primary().Head.Col)]
		cx -= ansi.StringWidth(theme.Clean(typed)) + 3
		box = m.comp.view(m.mainW(), room)
	}
	if len(box) == 0 {
		return
	}
	y := cy + 1
	if room != below {
		y = cy - len(box)
	}
	w := ansi.StringWidth(box[0])
	overlayAt(lines, box, max(m.mainX(), min(cx, m.w-w)), y, w, m.w)
}

// overlayAt disegna box, largo w, sopra le righe dello schermo.
func overlayAt(lines, box []string, x, y, w, total int) {
	for i, b := range box {
		if y+i < len(lines) {
			l := lines[y+i]
			lines[y+i] = ansi.Cut(l, 0, x) + theme.Reset + b + theme.Reset + ansi.Cut(l, x+w, total)
		}
	}
}

func (m *Model) boxW() int { return min(100, m.w-4) }

// boxX e boxY sono la posizione del riquadro in primo piano.
func (m *Model) boxX() int { return (m.w - m.boxW()) / 2 }

const boxY = 2

func (m *Model) place(lines, box []string) (x, y int) {
	x, y = m.boxX(), boxY
	overlayAt(lines, box, x, y, m.boxW(), m.w)
	return x, y
}

func (m *Model) header() string {
	bg := theme.Panel
	left := theme.SGR(theme.Accent, bg, true) + " egg " + theme.SGR(theme.Fg, bg, false) + " " + theme.Clean(filepath.Base(m.root))
	left += theme.SGR(theme.Dim, bg, false) + "  " + theme.Clean(filepath.Dir(m.root))
	right := ""
	if m.repo != nil && m.st.Branch != "" {
		right = theme.SGR(theme.Purple, bg, false) + " " + theme.Clean(m.st.Branch)
		if m.st.Ahead > 0 {
			right += fmt.Sprintf(" ↑%d", m.st.Ahead)
		}
		if m.st.Behind > 0 {
			right += fmt.Sprintf(" ↓%d", m.st.Behind)
		}
		if n := len(m.st.Files); n > 0 {
			right += theme.SGR(theme.Yellow, bg, false) + fmt.Sprintf("  ±%d", n)
		}
		right += " "
	}
	m.helpBtn = m.w
	if m.w >= 60 {
		label := " f10 aiuto "
		m.helpBtn -= len(label)
		right += theme.SGR(theme.Dim, theme.Raised, false) + label
	}
	m.headerBtn = [2]int{}
	if m.paneOpen() {
		label := " terminale × "
		end := m.w - ansi.StringWidth(right)
		m.headerBtn = [2]int{end - ansi.StringWidth(label), end}
		right = theme.SGR(theme.Teal, theme.Raised, false) + label + theme.SGR(theme.Fg, bg, false) + right
	}
	return theme.Bar(left, right, m.w)
}

func (m *Model) sidebar(h int) []string {
	w := m.sideW()
	if w == 0 {
		return nil
	}
	if m.changes {
		return m.diff.Sidebar(w, h)
	}
	title := " FILE"
	color := theme.Dim
	if m.focus == onSidebar {
		color = theme.Accent
	}
	out := []string{theme.SGR(color, theme.Panel, true) + theme.Fit(title, w)}
	active := ""
	if d := m.doc(); d != nil {
		active = m.rel(d.path)
	}
	return append(out, m.tree.View(w, h-1, m.focus == onSidebar, active, !m.noIcons)...)
}

func (m *Model) main() []string {
	w := m.mainW()
	if m.changes {
		title := theme.SGR(theme.Accent, theme.Raised, true) + theme.Fit(m.diff.Title(), w)
		return append([]string{title}, m.diff.Diff(w, m.bodyH())...)
	}
	out := []string{m.tabBar()}
	if d := m.doc(); d != nil {
		return append(out, d.ed.View()...)
	}
	help := []string{"", "  Nessun file aperto", "",
		"  ctrl+p   cerca un file        ctrl+p >  comandi",
		"  ctrl+o   apri un'altra repo   ctrl+p %  cerca testo",
		"  ctrl+ò   terminale            ctrl+n    nuovo file",
		"  f10      tutti i comandi base ctrl+q    esci"}
	for i := range m.bodyH() {
		s := ""
		if i < len(help) {
			s = help[i]
		}
		out = append(out, theme.SGR(theme.Dim, theme.Bg, false)+theme.Fit(s, w))
	}
	return out
}

// closeLabel è il pulsante che chiude un tab, in fondo alla sua etichetta.
const closeLabel = " × "

type tabSpan struct {
	from, to int // colonne nell'area dei tab
	label    string
}

// tabSpans calcola la posizione dei tab, facendo scorrere la barra finché
// quello attivo è visibile.
func (m *Model) tabSpans() []tabSpan {
	names := map[string]int{}
	for _, d := range m.docs {
		names[filepath.Base(d.path)]++
	}
	spans := make([]tabSpan, len(m.docs))
	x := 0
	for i, d := range m.docs {
		n := filepath.Base(d.path)
		if names[n] > 1 {
			n = filepath.Join(filepath.Base(filepath.Dir(d.path)), n)
		}
		mark := " "
		switch {
		case d.conflict || d.saveErr != "":
			mark = "!"
		case d.dirty() || d.saving:
			mark = "●"
		}
		label := " " + theme.Clean(n) + " " + mark + closeLabel
		spans[i] = tabSpan{x, x + ansi.StringWidth(label), label}
		x = spans[i].to
	}
	if len(spans) == 0 {
		return nil
	}
	off := max(0, spans[m.active].to-m.mainW())
	for i := range spans {
		spans[i].from -= off
		spans[i].to -= off
	}
	return spans
}

func (m *Model) tabBar() string {
	w := m.mainW()
	var sb strings.Builder
	spans := m.tabSpans()
	for i, s := range spans {
		fg, bg := theme.Dim, theme.Panel
		if i == m.active {
			fg, bg = theme.Fg, theme.Bg
		}
		if m.docs[i].conflict || m.docs[i].saveErr != "" {
			fg = theme.Red
		}
		sb.WriteString(theme.SGR(fg, bg, i == m.active) + s.label)
	}
	line := sb.String()
	if len(spans) > 0 && spans[0].from < 0 {
		line = ansi.Cut(line, -spans[0].from, -spans[0].from+w)
	}
	return line + theme.SGR(theme.Dim, theme.Panel, false) + theme.Fit("", w-ansi.StringWidth(line))
}

// status disegna l'ultima riga e indica la colonna del cursore di ricerca.
func (m *Model) status() (string, int) {
	bg := theme.Raised
	normal := theme.SGR(theme.Fg, bg, false)
	d := m.doc()
	if m.finding && d != nil {
		cur, total := d.ed.FindCount()
		label := " Trova: "
		right := fmt.Sprintf(" %d/%d  invio ↓  maiusc+invio ↑  esc ", cur, total)
		iw := max(5, m.w-len(label)-ansi.StringWidth(right))
		in, x := m.findInput.View(iw, bg)
		return theme.Fit(theme.SGR(theme.Accent, bg, true)+label+in+theme.SGR(theme.Dim, bg, false)+right, m.w), len(label) + x
	}
	left := ""
	switch {
	case m.busy != "":
		left = theme.SGR(theme.Accent, bg, true) + " " + m.busy + "…"
	case m.chord != "":
		left = theme.SGR(theme.Accent, bg, true) + " " + m.chord + "…" + normal + "  ctrl+c commenta o scommenta  ctrl+u scommenta  esc annulla"
	case m.message != "":
		c := theme.Green
		if m.isErr {
			c = theme.Red
		}
		left = theme.SGR(c, bg, false) + " " + theme.Clean(m.message)
	case m.changes && m.diff.OnCommits:
		left = normal + " ↑↓ commit  pag↑↓ ←→ scorri  tab modifiche  esc " + map[bool]string{true: "chiudi", false: "tutti i commit"}[m.diff.History == ""]
	case m.changes:
		left = normal + " spazio stage  a tutti  c commit  canc annulla modifiche  invio apri  pag↑↓ scorri  tab commit  esc chiudi"
	case m.focus == onSidebar && m.showSidebar:
		left = normal + " invio apri  n file  N cartella  r rinomina  canc elimina  esc editor"
	case d != nil:
		left = normal + " " + theme.Clean(m.rel(d.path))
		if ds := d.ed.DiagsAt(d.ed.Buf.Primary().Head.Line); len(ds) > 0 {
			left = theme.SGR(ds[0].Color(), bg, false) + " " + theme.Clean(ds[0].Message)
		}
	}
	right := ""
	if d != nil && !m.changes {
		p := d.ed.Buf.Primary().Head
		right = fmt.Sprintf(" Riga %d, Col %d", p.Line+1, buffer.VisualCol(d.ed.Buf.Line(p.Line), p.Col)+1)
		if n := len(d.ed.Buf.Sels()); n > 1 {
			right = fmt.Sprintf(" %d cursori ", n) + right
		}
		if d.ed.ReadOnly != "" {
			right += "  sola lettura"
		}
		eol := "LF"
		if d.format.CRLF {
			eol = "CRLF"
		}
		right += "  " + eol
		if d.ed.HL != nil {
			right += "  " + d.ed.HL.Lang
		}
		right = theme.SGR(theme.Dim, bg, false) + right + m.lspStatus(d) + " "
	}
	return normal + theme.Bar(left, right, m.w), 0
}

func (m *Model) dialogView() []string {
	w := m.boxW()
	inner := w - 4
	bg := theme.Raised
	frame := theme.SGR(theme.Red, bg, false)
	row := func(c theme.RGB, s string) string {
		return frame + "│ " + theme.SGR(c, bg, false) + theme.Fit(s, inner) + frame + " │"
	}
	out := []string{frame + "╭" + strings.Repeat("─", w-2) + "╮", row(theme.Red, theme.Clean(m.dialog.title)), row(theme.Fg, "")}
	room := max(1, m.h-boxY-7)
	n := 0
text:
	for _, l := range strings.Split(m.dialog.text, "\n") {
		for _, part := range strings.Split(ansi.Wrap(theme.Clean(l), inner, ""), "\n") {
			if n++; n > room {
				out = append(out, row(theme.Dim, "…"))
				break text
			}
			out = append(out, row(theme.Fg, part))
		}
	}
	var opts []string
	for _, o := range m.dialog.options {
		opts = append(opts, "["+o.key+"] "+o.label)
	}
	opts = append(opts, map[bool]string{true: "[esc] chiudi", false: "[esc] annulla"}[len(opts) == 0])
	out = append(out, row(theme.Fg, ""), row(theme.Accent, strings.Join(opts, "   ")))
	return append(out, frame+"╰"+strings.Repeat("─", w-2)+"╯")
}

// ---- mouse ----

func (m *Model) inEditor(ms tea.Mouse) bool {
	return !m.changes && m.doc() != nil && ms.X >= m.mainX() && ms.Y >= bodyY && ms.Y < m.h-1
}

func (m *Model) onClick(ms tea.Mouse) tea.Cmd {
	if m.dialog != nil {
		return nil
	}
	if m.help {
		m.help = false
		return nil
	}
	if o := m.overlay; o != nil {
		x, y := ms.X-m.boxX(), ms.Y-boxY
		if x < 0 || x >= m.boxW() || y < 0 {
			m.closeOverlay()
			return nil
		}
		if k := o.ToggleAt(x, y); k != "" && ms.Button == tea.MouseLeft {
			cmd, _ := o.key(k)
			return cmd
		}
		if ms.Button == tea.MouseLeft && o.ClickRow(y) {
			it, ok := o.Selected()
			m.closeOverlay()
			return o.choose(it, ok)
		}
		return nil
	}
	m.message, m.comp, m.hover, m.chord = "", nil, "", ""
	if ms.Y == 0 {
		if ms.X >= m.headerBtn[0] && ms.X < m.headerBtn[1] {
			return m.terminal()
		}
		m.help = ms.X >= m.helpBtn
		return nil
	}
	if ms.X < m.sideW() {
		y := ms.Y - bodyY
		if m.changes {
			if ms.Button != tea.MouseLeft || ms.Y >= m.h-1 {
				return nil
			}
			m.diff.Click(ms.Y - 1)
			return m.loadDiff()
		}
		if ms.Button != tea.MouseLeft || y < 0 || y >= m.bodyH() {
			return nil
		}
		m.focus = onSidebar
		if m.finding {
			m.finding = false
			m.doc().ed.SetFind("")
		}
		if m.tree.ClickRow(y) {
			return m.openRow()
		}
		return nil
	}
	if ms.Y == 1 && !m.changes {
		for i, s := range m.tabSpans() {
			if x := ms.X - m.mainX(); x >= s.from && x < s.to {
				onClose := x >= s.to-ansi.StringWidth(closeLabel) && ms.Button == tea.MouseLeft
				if onClose || ms.Button == tea.MouseMiddle {
					return m.closeDoc(m.docs[i])
				}
				m.focus = onEditor
				return m.activate(i)
			}
		}
		return nil
	}
	if ms.Button != tea.MouseLeft || !m.inEditor(ms) {
		return nil
	}
	m.focus = onEditor
	ed := m.doc().ed
	p := ed.PosAt(ms.X-m.mainX(), ms.Y-bodyY)
	switch {
	case ms.Mod.Contains(tea.ModCtrl):
		ed.Buf.SetCursor(p)
		return m.definition()
	case ms.Mod.Contains(tea.ModAlt):
		ed.Buf.AddCursor(p)
		return nil
	case ms.Mod.Contains(tea.ModShift):
		ed.Buf.Select(ed.Buf.Primary().Anchor, p)
	case p == m.lastPos && time.Since(m.lastClick) < 400*time.Millisecond:
		ed.Buf.SelectWord(p)
		m.lastClick = time.Time{}
		return nil
	default:
		ed.Buf.SetCursor(p)
	}
	m.lastPos, m.lastClick = p, time.Now()
	m.drag = dragText
	return nil
}

func (m *Model) onDrag(ms tea.Mouse) {
	if m.drag != dragText || m.doc() == nil || m.changes || m.overlay != nil || m.dialog != nil {
		return
	}
	ed := m.doc().ed
	p := ed.PosAt(ms.X-m.mainX(), ms.Y-bodyY)
	if p == ed.Buf.Primary().Head {
		return
	}
	ed.Buf.Select(ed.Buf.Primary().Anchor, p)
	ed.Reveal()
}

func (m *Model) onWheel(ms tea.Mouse) tea.Cmd {
	dy, dx := 0, 0
	m.comp, m.hover = nil, ""
	switch ms.Button {
	case tea.MouseWheelUp:
		dy = -3
	case tea.MouseWheelDown:
		dy = 3
	case tea.MouseWheelLeft:
		dx = -6
	case tea.MouseWheelRight:
		dx = 6
	}
	if ms.Mod.Contains(tea.ModShift) {
		dy, dx = 0, dy*2
	}
	switch {
	case m.dialog != nil:
	case m.overlay != nil:
		m.overlay.Scroll(dy)
	case m.changes && ms.X >= m.mainX():
		m.diff.Scroll(dy, dx)
	case m.changes:
		m.diff.ScrollList(ms.Y-1, dy)
		return m.moreLog()
	case ms.X < m.sideW():
		m.tree.Scroll(dy)
	case m.doc() != nil:
		m.doc().ed.Scroll(dy, dx)
	}
	return nil
}
