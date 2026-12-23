package app

import (
	"path/filepath"

	tea "charm.land/bubbletea/v2"

	"github.com/andreadebortoli2/egg/internal/buffer"
	"github.com/andreadebortoli2/egg/internal/keymap"
	"github.com/andreadebortoli2/egg/internal/lang"
	"github.com/andreadebortoli2/egg/internal/launch"
	"github.com/andreadebortoli2/egg/internal/palette"
	"github.com/andreadebortoli2/egg/internal/preview"
)

// viewMode è cosa si vede in un tab.
type viewMode int

const (
	asText viewMode = iota
	asCard          // scheda di un file binario
	asTable
	asPage // Markdown formattato
)

type (
	viewMsg struct {
		d    *doc
		seq  int
		mode viewMode
		view preview.View
		err  error
	}
	imageMsg struct {
		d          *doc
		path, size string
	}
)

// si sostituiscono nei test, per non aprire davvero altri programmi
var (
	launchOpen = launch.Open
	launchShow = launch.Show
)

func (d *doc) setFind(q string, opt buffer.FindOptions) {
	if d.view != nil {
		d.view.SetFind(q, opt)
		return
	}
	d.ed.SetFind(q, opt)
}

// other è la vista alternativa di un file, asText se non c'è.
func (d *doc) other() viewMode {
	switch k := preview.KindOf(d.path); {
	case k == preview.Sheet:
		return asTable
	case k == preview.Markdown && !d.binary:
		return asPage
	}
	return asText
}

// baseView riporta il tab alla vista iniziale: il testo, o la scheda.
func (m *Model) baseView(d *doc) {
	d.viewSeq++
	d.mode, d.view = asText, nil
	if d.binary {
		d.mode, d.view = asCard, &preview.Card{Path: d.path, Size: d.stamp.Size, Mod: d.stamp.ModTime}
	}
}

// describe completa la scheda con ciò che si legge dal file.
func (m *Model) describe(d *doc) tea.Cmd {
	path := d.path
	return func() tea.Msg { return imageMsg{d, path, preview.ImageSize(path)} }
}

// refreshView aggiorna la vista quando il file è cambiato su disco.
func (m *Model) refreshView(d *doc) tea.Cmd {
	if d.mode == d.other() && d.mode != asText {
		sheet := -1
		if t, ok := d.view.(*preview.Table); ok {
			sheet = t.Index
		}
		return m.loadView(d, sheet)
	}
	m.baseView(d)
	if d.binary {
		return m.describe(d)
	}
	return nil
}

// otherView passa dal testo, o dalla scheda, all'altra vista e viceversa.
func (m *Model) otherView(d *doc) tea.Cmd {
	switch other := d.other(); {
	case m.changes:
		return nil
	case other == asText:
		m.info(lang.T("Questo file non ha altre viste"))
		return nil
	case d.mode == other:
		m.baseView(d)
		m.focus = onEditor
		if d.binary {
			return m.describe(d)
		}
		return nil
	}
	m.focus = onEditor
	return m.loadView(d, -1)
}

func (m *Model) loadView(d *doc, sheet int) tea.Cmd {
	d.viewSeq++
	seq, path, w, mode := d.viewSeq, d.path, m.mainW(), d.other()
	var text *string // le modifiche non ancora salvate contano
	if d.ed.ReadOnly == "" {
		s := d.ed.Buf.String()
		text = &s
	}
	source := d.ed.Buf.String()
	return func() tea.Msg {
		msg := viewMsg{d: d, seq: seq, mode: mode}
		if mode == asPage {
			p, err := preview.NewPage(source, w)
			msg.view, msg.err = p, err
		} else {
			t, err := preview.LoadTable(path, sheet, text)
			msg.view, msg.err = t, err
		}
		return msg
	}
}

func (m *Model) onView(msg viewMsg) {
	d := msg.d
	if m.docIndex(d) < 0 || msg.seq != d.viewSeq {
		return
	}
	if msg.err != nil {
		m.fail(m.rel(d.path) + ": " + msg.err.Error())
		m.baseView(d)
		return
	}
	switch v := msg.view.(type) {
	case *preview.Table:
		if old, ok := d.view.(*preview.Table); ok {
			v.Keep(old)
		}
	case *preview.Page:
		if old, ok := d.view.(*preview.Page); ok {
			v.Keep(old)
		}
	}
	if d == m.doc() && d.mode != msg.mode && m.finding && !m.findDiff {
		m.finding = false
		d.ed.SetFind("", buffer.FindOptions{})
	}
	d.mode, d.view = msg.mode, msg.view
}

// viewOnly spiega perché un tasto di modifica non fa nulla.
func (m *Model) viewOnly(d *doc) {
	if d.binary {
		m.info(lang.T("Questo file si può solo guardare: invio lo apre con il suo programma"))
	} else {
		m.info(lang.T("Qui si può solo leggere: alt+v torna al testo"))
	}
}

// viewDo esegue le scorciatoie che hanno senso fuori dall'editor.
func (m *Model) viewDo(d *doc, a keymap.Action) tea.Cmd {
	if m.changes {
		return nil
	}
	t, _ := d.view.(*preview.Table)
	switch a {
	case keymap.Find:
		if d.mode == asCard {
			m.info(lang.T("Niente in cui cercare"))
			return nil
		}
		m.focus, m.finding, m.findDiff = onEditor, true, false
		m.findInput = palette.NewInput("")
	case keymap.Copy:
		if t != nil && m.focus == onEditor {
			m.info(lang.T("Cella copiata"))
			return copyText(t.Cell())
		}
	case keymap.Cut, keymap.Paste, keymap.Undo, keymap.Redo, keymap.MoveUp, keymap.MoveDown, keymap.CopyDown, keymap.Format:
		if m.focus == onEditor {
			m.viewOnly(d)
		}
	}
	return nil
}

func (m *Model) viewKey(d *doc, name string) tea.Cmd {
	switch name {
	case "enter":
		return m.openOutside(m.rel(d.path))
	case "esc":
		if d.mode == d.other() {
			return m.otherView(d)
		}
		return nil
	case "tab", "shift+tab":
		if t, ok := d.view.(*preview.Table); ok && len(t.Names) > 1 {
			step := 1
			if name == "shift+tab" {
				step = len(t.Names) - 1
			}
			return m.loadView(d, (t.Index+step)%len(t.Names))
		}
		return nil
	}
	if !d.view.Key(name) && len([]rune(name)) == 1 {
		m.viewOnly(d)
	}
	return nil
}

func (m *Model) clickView(d *doc, x, y int) tea.Cmd {
	if t, ok := d.view.(*preview.Table); ok {
		if i := t.SheetAt(x, y); i >= 0 {
			return m.loadView(d, i)
		}
	}
	d.view.Click(x, y)
	return nil
}

func (m *Model) viewLeft(d *doc) string {
	if s, _ := d.view.Status(); s != "" {
		return s
	}
	return m.rel(d.path)
}

func (m *Model) viewRight(d *doc) []string {
	var out []string
	if _, s := d.view.Status(); s != "" {
		out = append(out, s)
	}
	if t, ok := d.view.(*preview.Table); ok && len(t.Names) > 1 {
		out = append(out, lang.T("tab altro foglio"))
	}
	if d.mode == d.other() {
		back := lang.T("alt+v testo")
		if d.binary {
			back = lang.T("alt+v scheda")
		}
		out = append(out, back)
	}
	return out
}

// viewHint ricorda, mentre si modifica il testo, che c'è un'altra vista.
func (m *Model) viewHint(d *doc) string {
	switch d.other() {
	case asTable:
		return lang.T("alt+v tabella")
	case asPage:
		return lang.T("alt+v formattato")
	}
	return ""
}

// openOutside salva e apre un file con il programma predefinito.
func (m *Model) openOutside(rel string) tea.Cmd {
	if rel == "" {
		m.info(lang.T("Nessun file da aprire"))
		return nil
	}
	path := m.abs(rel)
	if launch.Runs(path) {
		m.info(lang.T("egg non avvia programmi e script: lo mostro nella cartella"))
	} else {
		m.info(lang.T("Apro ") + filepath.Base(path) + "…")
	}
	return m.flush(func() tea.Cmd {
		return func() tea.Msg {
			if _, err := launchOpen(path); err != nil {
				return failMsg(lang.T("Apertura non riuscita: ") + err.Error())
			}
			return nil
		}
	})
}

func (m *Model) showOutside(rel string) tea.Cmd {
	path := m.abs(rel)
	return func() tea.Msg {
		if err := launchShow(path); err != nil {
			return failMsg(lang.T("Apertura non riuscita: ") + err.Error())
		}
		return nil
	}
}
