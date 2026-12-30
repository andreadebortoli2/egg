package app

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/andreadebortoli2/egg/internal/buffer"
	"github.com/andreadebortoli2/egg/internal/lang"
	"github.com/andreadebortoli2/egg/internal/search"
	"github.com/andreadebortoli2/egg/internal/theme"
	"github.com/andreadebortoli2/egg/internal/welcome"
	"github.com/andreadebortoli2/egg/internal/workspace"
)

// Righe dello schermo: 0 intestazione, 1 bordo con i tab, 2..h-3 corpo, h-2
// bordo, h-1 stato.
const bodyY = 2

func (m *Model) bodyH() int { return max(1, m.h-bodyY-2) }

// sideW è la larghezza della colonna laterale, bordi esclusi.
func (m *Model) sideW() int {
	if !m.showSidebar {
		return 0
	}
	if m.side > 0 {
		return clampSide(m.side, m.w)
	}
	return min(max(20, m.w/4), 40, max(1, m.w-20))
}

// clampSide lascia posto sia alla colonna laterale sia al contenuto.
func clampSide(side, w int) int { return min(max(side, 14), max(1, w-26)) }

// onBorder dice se una colonna dello schermo è il bordo che si trascina.
func (m *Model) onBorder(x int) bool {
	s := m.sideW()
	return s > 0 && (x == s+1 || x == s+2)
}

// mainX è la colonna dove inizia l'editor, dentro il suo bordo.
func (m *Model) mainX() int {
	if s := m.sideW(); s > 0 {
		return s + 3
	}
	return 1
}

func (m *Model) mainW() int { return max(1, m.w-m.mainX()-1) }

// onSide dice se una colonna dello schermo è nella parte laterale.
func (m *Model) onSide(x int) bool { return x < m.mainX()-1 }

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
		v.SetContent(theme.Fit(lang.T("Finestra troppo piccola"), m.w))
		return v
	}
	lines := make([]string, 0, m.h)
	lines = append(lines, m.header())
	side, main := m.sidebar(m.bodyH()+1), m.main()
	for y := range main {
		if side != nil {
			lines = append(lines, side[y]+main[y])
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
	case m.focus == onEditor && !m.changes && m.doc() != nil && m.doc().view == nil:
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
	below, above := m.h-3-cy, cy-bodyY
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
	overlayAt(lines, box, max(m.mainX(), min(cx, m.mainX()+m.mainW()-w)), y, w, m.w)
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
	dim := theme.SGR(theme.Dim, bg, false)
	left := theme.SGR(theme.Accent, bg, true) + " egg " + dim + "│ " + theme.SGR(theme.Fg, bg, true) + theme.Clean(filepath.Base(m.root)) +
		dim + "  " + theme.Clean(filepath.Dir(m.root))
	var info []string
	if m.repo != nil && m.st.Branch != "" {
		s := theme.SGR(theme.Purple, bg, false) + theme.Clean(m.st.Branch)
		if m.st.Ahead > 0 {
			s += fmt.Sprintf(" ↑%d", m.st.Ahead)
		}
		if m.st.Behind > 0 {
			s += fmt.Sprintf(" ↓%d", m.st.Behind)
		}
		info = append(info, s)
		if n := len(m.st.Files); n > 0 {
			info = append(info, theme.SGR(theme.Yellow, bg, false)+fmt.Sprintf("±%d", n))
		}
	}
	right := theme.Parts(bg, info)
	m.helpBtn = m.w
	if m.w >= 60 {
		help := theme.Parts(bg, []string{lang.T("f10 aiuto")})
		m.helpBtn -= ansi.StringWidth(help) - 1 // il divisore non fa parte del pulsante
		right += help
	}
	m.headerBtn = [2]int{}
	if m.paneOpen() {
		label := theme.Parts(bg, []string{theme.SGR(theme.Teal, bg, false) + lang.T("terminale ×")})
		end := m.w - ansi.StringWidth(right)
		m.headerBtn = [2]int{end - ansi.StringWidth(label) + 1, end}
		right = label + right
	}
	return theme.Bar(left, right, m.w)
}

// sidebar disegna la colonna laterale riquadrata; h comprende i titoli.
func (m *Model) sidebar(h int) []string {
	w := m.sideW()
	if w == 0 {
		return nil
	}
	if m.changes {
		return theme.Frame(w, m.diff.Sidebar(w, h)...)
	}
	on := m.focus == onSidebar
	color := theme.Dim
	if on {
		color = theme.Accent
	}
	active := ""
	if d := m.doc(); d != nil {
		active = m.rel(d.path)
	}
	return theme.Frame(w, theme.Box{Title: theme.Heading(lang.T("FILE"), color, on), Rows: m.tree.View(w, h-1, on, active, !m.noIcons), On: on})
}

func (m *Model) main() []string {
	w := m.mainW()
	if m.changes {
		color := theme.Fg
		if m.diff.Inside {
			color = theme.Accent
		}
		return theme.Frame(w, theme.Box{Title: theme.Heading(m.diff.Title(), color, m.diff.Inside), Rows: m.diff.Diff(w, m.bodyH()), On: m.diff.Inside})
	}
	on := m.focus == onEditor || !m.showSidebar
	if d := m.doc(); d != nil {
		rows := d.ed.View
		if d.view != nil {
			rows = func() []string { return d.view.Lines(w, m.bodyH(), on) }
		}
		return theme.Frame(w, theme.Box{Title: m.tabBar(on), Rows: rows(), On: on})
	}
	return theme.Frame(w, theme.Box{Rows: welcome.View(w, m.bodyH()), On: on})
}

// closeLabel è il pulsante che chiude un tab, in fondo alla sua etichetta.
const closeLabel = " × "

type tabSpan struct {
	from, to int // colonne nel bordo dell'editor
	label    string
}

// tabSpans calcola la posizione dei tab nel bordo, con una cella tra l'uno e
// l'altro, facendoli scorrere finché quello attivo è visibile.
func (m *Model) tabSpans() []tabSpan {
	names := map[string]int{}
	for _, d := range m.docs {
		names[filepath.Base(d.path)]++
	}
	spans := make([]tabSpan, len(m.docs))
	x := 1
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
		x = spans[i].to + 1
	}
	if len(spans) == 0 {
		return nil
	}
	off := max(0, spans[m.active].to+1-m.mainW())
	for i := range spans {
		spans[i].from -= off
		spans[i].to -= off
	}
	return spans
}

// tabBar mette i tab nel bordo dell'editor: ─ altro × ┤ attivo × ├──
func (m *Model) tabBar(on bool) string {
	w := m.mainW()
	line := theme.SGR(theme.LineColor(on), theme.Bg, false)
	var sb strings.Builder
	spans := m.tabSpans()
	for i := range len(spans) + 1 {
		edge := "─"
		switch i {
		case m.active:
			edge = "┤"
		case m.active + 1:
			edge = "├"
		}
		sb.WriteString(line + edge)
		if i == len(spans) {
			break
		}
		fg := theme.Dim
		if i == m.active {
			fg = theme.Fg
		}
		if m.docs[i].conflict || m.docs[i].saveErr != "" {
			fg = theme.Red
		}
		sb.WriteString(theme.SGR(fg, theme.Bg, i == m.active) + spans[i].label)
	}
	off := 0
	if len(spans) > 0 {
		off = 1 - spans[0].from
	}
	return ansi.Cut(sb.String(), off, off+w)
}

// findToggles disegna i filtri della ricerca: «  [x] nome tasto» per ognuno.
func findToggles(names [2]string, opt search.Options) string {
	var sb strings.Builder
	for i, on := range []bool{opt.Case, opt.Word} {
		c, box := theme.Dim, "  [ ] "
		if on {
			c, box = theme.Accent, "  [x] "
		}
		sb.WriteString(theme.SGR(c, theme.Raised, on) + box + names[i] + " " + [2]string{keyCase, keyWord}[i])
	}
	return sb.String()
}

// status disegna l'ultima riga e indica la colonna del cursore di ricerca.
func (m *Model) status() (string, int) {
	bg := theme.Raised
	normal := theme.SGR(theme.Fg, bg, false)
	d := m.doc()
	if m.finding && (m.findDiff || d != nil) {
		label, count := lang.T(" Trova nel diff: "), m.diff.FindCount
		if !m.findDiff {
			label, count = lang.T(" Trova: "), d.ed.FindCount
			if d.view != nil {
				count = d.view.FindCount
			}
		}
		cur, total := count()
		keys := lang.T("  invio ↓  maiusc+invio ↑  esc ")
		opts := [2]string{lang.T("Maiuscole/minuscole"), lang.T("Parola intera")}
		room := func() int {
			return m.w - len(label) - ansi.StringWidth(findToggles(opts, m.searchOpt)) - ansi.StringWidth(keys) - 12
		}
		if room() < 20 { // in poco spazio restano i filtri, abbreviati
			keys = " "
		}
		if room() < 15 {
			opts = [2]string{"Aa", "ab"}
		}
		toggles := findToggles(opts, m.searchOpt)
		right := fmt.Sprintf("  %d/%d", cur, total) + keys
		iw := max(5, m.w-len(label)-ansi.StringWidth(toggles)-ansi.StringWidth(right))
		in, x := m.findInput.View(iw, bg)
		first := len(label) + iw + 2
		second := first + ansi.StringWidth(opts[0]+keyCase) + 7
		m.findBtn = [2][2]int{{first, second - 2}, {second, second + ansi.StringWidth(opts[1]+keyWord) + 5}}
		return theme.Fit(theme.SGR(theme.Accent, bg, true)+label+in+toggles+theme.SGR(theme.Dim, bg, false)+right, m.w), len(label) + x
	}
	left := ""
	switch {
	case m.busy != "":
		left = theme.SGR(theme.Accent, bg, true) + " " + m.busy + "…"
	case m.chord != "":
		left = theme.SGR(theme.Accent, bg, true) + " " + m.chord + "…" + normal + lang.T("  ctrl+c commenta o scommenta  ctrl+u scommenta  esc annulla")
	case m.message != "":
		c := theme.Green
		if m.isErr {
			c = theme.Red
		}
		left = theme.SGR(c, bg, false) + " " + theme.Clean(m.message)
	case m.changes && m.diff.Inside:
		left = normal + lang.T(" ↑↓ riga  n/p modifica dopo/prima  e apri il file  ctrl+f trova  ←→ di lato  esc elenco")
	case m.changes && m.diff.OnCommits:
		left = normal + lang.T(" ↑↓ commit  invio entra nel diff  pag↑↓ scorri  tab modifiche  esc ") + map[bool]string{true: lang.T("chiudi"), false: lang.T("tutti i commit")}[m.diff.History == ""]
	case m.changes:
		left = normal + lang.T(" invio entra nel diff  e apri il file  spazio stage  a tutti  c commit  canc scarta  tab commit  esc chiudi")
	case m.focus == onSidebar && m.showSidebar:
		left = normal + lang.T(" invio apri  n file  N cartella  r rinomina  canc elimina  esc editor")
	case d != nil && d.view != nil:
		left = normal + " " + theme.Clean(m.viewLeft(d))
	case d != nil:
		left = normal + " " + theme.Clean(m.rel(d.path))
		if ds := d.ed.DiagsAt(d.ed.Buf.Primary().Head.Line); len(ds) > 0 {
			left = theme.SGR(ds[0].Color(), bg, false) + " " + theme.Clean(ds[0].Message)
		}
	}
	var right []string
	if d != nil && !m.changes && d.view != nil {
		right = m.viewRight(d)
	} else if d != nil && !m.changes {
		if s := m.viewHint(d); s != "" {
			right = append(right, s)
		}
		p := d.ed.Buf.Primary().Head
		if n := len(d.ed.Buf.Sels()); n > 1 {
			right = append(right, fmt.Sprintf(lang.T("%d cursori"), n))
		}
		right = append(right, fmt.Sprintf(lang.T("Riga %d, Col %d"), p.Line+1, buffer.VisualCol(d.ed.Buf.Line(p.Line), p.Col)+1))
		if d.ed.ReadOnly != "" {
			right = append(right, lang.T("sola lettura"))
		}
		eol := "LF"
		if d.format.CRLF {
			eol = "CRLF"
		}
		right = append(right, eol)
		if d.ed.HL != nil {
			right = append(right, lang.T(d.ed.HL.Lang))
		}
		right = append(right, m.lspStatus(d)...)
	}
	return normal + theme.Bar(left, theme.Parts(bg, right), m.w), 0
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
	opts = append(opts, map[bool]string{true: lang.T("[esc] chiudi"), false: lang.T("[esc] annulla")}[len(opts) == 0])
	x, label := m.boxX()+2+ansi.StringWidth(strings.Join(opts, "   "))+3, lang.T("[ctrl+c] copia")
	opts = append(opts, label)
	out = append(out, row(theme.Fg, ""), row(theme.Accent, strings.Join(opts, "   ")))
	m.copyBtn = [3]int{x, x + ansi.StringWidth(label), boxY + len(out) - 1}
	return append(out, frame+"╰"+strings.Repeat("─", w-2)+"╯")
}

// ---- mouse ----

const doubleClick = 400 * time.Millisecond

func (m *Model) inEditor(ms tea.Mouse) bool {
	return !m.changes && m.doc() != nil && ms.X >= m.mainX() && ms.X < m.w-1 && ms.Y >= bodyY && ms.Y < m.h-2
}

func (m *Model) onClick(ms tea.Mouse) tea.Cmd {
	if m.dialog != nil {
		if b := m.copyBtn; ms.Button == tea.MouseLeft && ms.Y == b[2] && ms.X >= b[0] && ms.X < b[1] {
			return m.copyDialog()
		}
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
		if ms.Button == tea.MouseLeft && o.RemoveAt(x, y, m.boxW()) {
			cmd, _ := o.key(removeKey)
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
	if m.finding && ms.Y == m.h-1 {
		for i, b := range m.findBtn {
			if ms.X >= b[0] && ms.X < b[1] {
				m.toggleFind(i)
			}
		}
		return nil
	}
	if ms.Button == tea.MouseLeft && ms.Y < m.h-1 && m.onBorder(ms.X) {
		if time.Since(m.sideClick) < doubleClick {
			m.sideClick, m.side = time.Time{}, 0
			return m.saveSide()
		}
		m.sideClick, m.drag, m.sideGrab = time.Now(), dragSide, [2]int{ms.X, m.sideW()}
		return nil
	}
	if m.onSide(ms.X) {
		y := ms.Y - bodyY
		if m.changes {
			if ms.Button != tea.MouseLeft || ms.Y >= m.h-2 {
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
			m.doc().setFind("", buffer.FindOptions{})
		}
		if m.tree.ClickRow(y) {
			return m.openRow()
		}
		return nil
	}
	if m.changes {
		if ms.Button != tea.MouseLeft || ms.X < m.mainX() || ms.X >= m.w-1 || ms.Y < bodyY || ms.Y >= m.h-2 {
			return nil
		}
		p := buffer.Pos{Line: -1}
		if m.diff.ClickLine(ms.Y - bodyY) {
			p.Line = m.diff.Line()
			if p == m.lastPos && time.Since(m.lastClick) < doubleClick {
				m.lastClick = time.Time{}
				return m.openOriginal()
			}
		}
		m.lastPos, m.lastClick = p, time.Now()
		return nil
	}
	if ms.Y == 1 {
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
	if d := m.doc(); d.view != nil {
		return m.clickView(d, ms.X-m.mainX(), ms.Y-bodyY)
	}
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
	case p == m.lastPos && time.Since(m.lastClick) < doubleClick:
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

// onRelease conclude un trascinamento.
func (m *Model) onRelease() tea.Cmd {
	was := m.drag
	m.drag = noDrag
	if was == dragSide && m.sideW() != m.sideGrab[1] {
		return m.saveSide()
	}
	return nil
}

func (m *Model) saveSide() tea.Cmd {
	file, side := m.stateFile, m.side
	return func() tea.Msg {
		if err := workspace.SetSide(file, side); err != nil {
			return failMsg(lang.T("Scelta non ricordata: ") + err.Error())
		}
		return nil
	}
}

func (m *Model) onDrag(ms tea.Mouse) {
	if m.drag == dragSide {
		if w := clampSide(m.sideGrab[1]+ms.X-m.sideGrab[0], m.w); w != m.sideW() {
			m.side, m.sideClick = w, time.Time{}
		}
		return
	}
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
	case m.changes && !m.onSide(ms.X):
		m.diff.Scroll(dy, dx)
	case m.changes:
		m.diff.ScrollList(ms.Y-1, dy)
		return m.moreLog()
	case m.onSide(ms.X):
		m.tree.Scroll(dy)
	case m.doc() != nil && m.doc().view != nil:
		m.doc().view.Scroll(dy, dx)
	case m.doc() != nil:
		m.doc().ed.Scroll(dy, dx)
	}
	return nil
}
