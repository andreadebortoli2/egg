package app

import (
	"errors"
	"io/fs"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/andreadebortoli2/egg/internal/buffer"
	"github.com/andreadebortoli2/egg/internal/git"
	"github.com/andreadebortoli2/egg/internal/keymap"
	"github.com/andreadebortoli2/egg/internal/lang"
	"github.com/andreadebortoli2/egg/internal/palette"
	"github.com/andreadebortoli2/egg/internal/preview"
	"github.com/andreadebortoli2/egg/internal/workspace"
)

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmd := m.handle(msg)
	if m.findDiff && !(m.finding && m.changes && m.diff.Inside) { // si è usciti dal diff
		m.finding, m.findDiff = false, false
		m.diff.StopFind()
	}
	m.layout()
	m.syncLSP()
	return m, tea.Batch(cmd, m.watch(), m.trackMarks())
}

func (m *Model) handle(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
	case tea.KeyPressMsg:
		return m.onKey(msg)
	case tea.PasteMsg:
		m.chord = ""
		return m.paste(msg.Content)
	case pasteMsg:
		return m.paste(string(msg))
	case tea.MouseClickMsg:
		return m.onClick(tea.Mouse(msg))
	case tea.MouseMotionMsg:
		m.onDrag(tea.Mouse(msg))
	case tea.MouseReleaseMsg:
		return m.onRelease()
	case tea.MouseWheelMsg:
		return m.onWheel(tea.Mouse(msg))
	case tea.FocusMsg:
		m.focused = true
		return m.refresh()
	case tea.BlurMsg:
		m.focused = false
		return m.saveAll()

	case failMsg:
		m.fail(string(msg))
	case enterMsg:
		return m.enterRepo(string(msg))
	case stateMsg:
		return m.onState(msg)
	case loadedMsg:
		return m.onLoaded(msg)
	case savedMsg:
		return m.onSaved(msg)
	case reloadedMsg:
		if msg.err != nil {
			m.removeDoc(msg.d)
			m.fail(lang.T("Chiuso ") + m.rel(msg.d.path) + ": " + msg.err.Error())
			return nil
		}
		return m.setFile(msg.d, msg.file)
	case viewMsg:
		m.onView(msg)
	case imageMsg:
		if c, ok := msg.d.view.(*preview.Card); ok && c.Path == msg.path {
			c.Image = msg.size
		}
	case autosaveMsg:
		if msg.d.ed.Buf.Version() == msg.version && msg.d.saveErr == "" && m.docIndex(msg.d) >= 0 {
			return m.save(msg.d, false)
		}
	case baseMsg:
		m.onBase(msg)
	case marksTickMsg:
		return m.compare(msg.d)
	case marksMsg:
		m.onMarks(msg)
	case hlTickMsg:
		if msg.d.ed.Buf.Version() == msg.version {
			m.pushText(msg.d)
			return m.colorize(msg.d)
		}
	case hlMsg:
		d := msg.d
		d.hlBusy = false
		d.ed.HL = msg.hl
		if d.ed.Buf.Version() != msg.version {
			v := d.ed.Buf.Version()
			return tea.Tick(highlightDelay, func(time.Time) tea.Msg { return hlTickMsg{d, v} })
		}
	case treeMsg:
		if msg.gen == m.gen {
			m.tree.SetDirs(msg.dirs)
			return m.loadIgnored(msg.dirs)
		}
	case ignoredMsg:
		if msg.gen == m.gen {
			m.tree.SetIgnored(msg.list)
		}
	case repoMsg:
		if msg.gen == m.gen {
			m.repo = msg.repo
			return tea.Batch(m.loadStatus(), m.loadTree())
		}
	case statusMsg:
		return m.onStatus(msg)
	case diffMsg:
		if msg.gen == m.gen && msg.seq == m.diffSeq {
			m.diff.SetDiff(msg.path, msg.diff, msg.err)
		}
	case logMsg:
		return m.onLog(msg)
	case detailMsg:
		if msg.gen == m.gen && msg.seq == m.diffSeq {
			m.diff.SetDetail(msg.hash, msg.detail, msg.err)
		}
	case renameReadyMsg:
		return m.onRenameReady(msg)
	case renamePlanMsg:
		return m.onRenamePlan(msg)
	case renamedMsg:
		return m.onRenamed(msg)
	case gitDoneMsg:
		return m.onGitDone(msg)
	case tickMsg:
		if m.focused && m.busy == "" {
			return tea.Batch(m.tick(), m.poll(), m.loadTree())
		}
		return m.tick()
	case pollMsg:
		return m.onPoll(msg)
	case itemsMsg:
		if msg.seq == m.seq && m.overlay != nil {
			m.overlay.Note = msg.note
			m.overlay.SetItems(msg.items)
		}
	case foldersMsg:
		m.onFolders(msg)
	case filesMsg:
		m.onFiles(msg)
	case searchTickMsg:
		return m.searchText(msg)
	case fileOpMsg:
		return m.onFileOp(msg)
	case forgotMsg:
		m.state = msg.state
		if m.overlay != nil && msg.seq == m.seq && m.overlay.change != nil {
			return m.overlay.change(m.overlay.Input.Value())
		}
	case paneMsg:
		m.paneBusy, m.pane = false, msg.pane
		if msg.err != nil {
			m.fail(lang.T("Terminale: ") + msg.err.Error())
		}
	case lspEventMsg:
		return m.onLSP(msg)
	case completionMsg:
		m.onCompletion(msg)
	case resolvedMsg:
		m.onResolved(msg)
	case hoverMsg:
		m.onHover(msg)
	case definitionMsg:
		return m.onDefinition(msg)
	case formattedMsg:
		m.onFormatted(msg)
	case shellDoneMsg:
		return m.refresh()
	}
	return nil
}

func (m *Model) saveAll() tea.Cmd {
	var cmds []tea.Cmd
	for _, d := range m.docs {
		if d.saveErr == "" {
			cmds = append(cmds, m.save(d, false))
		}
	}
	return tea.Batch(cmds...)
}

type forgotMsg struct {
	seq   int
	state workspace.State
}

func (m *Model) forget(path string) tea.Cmd {
	file, seq := m.stateFile, m.seq
	return func() tea.Msg {
		s, err := workspace.Forget(file, path)
		if err != nil {
			return failMsg(err.Error())
		}
		return forgotMsg{seq, s}
	}
}

func (m *Model) onState(msg stateMsg) tea.Cmd {
	if msg.gen != m.gen {
		return nil
	}
	m.state = msg.state
	if msg.err != nil {
		m.fail(lang.T("Elenco delle repo non leggibile: ") + msg.err.Error())
	}
	want := -1
	for i, t := range msg.tabs {
		if t.err != nil {
			m.fail(t.path + ": " + t.err.Error())
			continue
		}
		j := m.indexOf(t.path)
		if j < 0 {
			d := m.addDoc(t.path, t.file)
			if t.at != nil {
				d.ed.Buf.Select(t.at.Anchor, t.at.Head)
			}
			j = len(m.docs) - 1
		}
		if i == msg.act {
			want = j
		}
	}
	// la repo entra subito nell'elenco delle recenti
	file, r := m.stateFile, m.tabs()
	r.Active = max(0, want)
	cmds := []tea.Cmd{func() tea.Msg {
		if _, err := workspace.Update(file, r); err != nil {
			return failMsg(lang.T("Stato non salvato: ") + err.Error())
		}
		return nil
	}}
	if len(m.docs) > 0 {
		m.active = max(0, want)
		m.focus = onEditor
		cmds = append(cmds, m.activate(m.active))
	}
	return tea.Batch(cmds...)
}

func (m *Model) onLoaded(msg loadedMsg) tea.Cmd {
	if msg.gen != m.gen {
		return nil
	}
	if msg.err != nil {
		text := ": " + msg.err.Error()
		if errors.Is(msg.err, fs.ErrNotExist) {
			text = lang.T(" non esiste più")
		}
		m.fail(m.rel(msg.path) + text)
		return nil
	}
	m.changes = false
	i := m.indexOf(msg.path)
	if i < 0 {
		m.addDoc(msg.path, msg.file)
		i = len(m.docs) - 1
	}
	cmd := m.activate(i)
	m.layout() // serve la dimensione per centrare la riga
	if msg.at != nil {
		m.docs[i].ed.Buf.Select(msg.at.Anchor, msg.at.Head)
		m.docs[i].ed.Center()
	}
	m.focus = onEditor
	return cmd
}

func (m *Model) onStatus(msg statusMsg) tea.Cmd {
	if msg.gen != m.gen {
		return nil
	}
	m.statusRun = false
	var again tea.Cmd
	if m.statusReq {
		m.statusReq = false
		again = m.loadStatus()
	}
	if msg.err != nil {
		m.fail(msg.err.Error())
		return again
	}
	m.st = msg.status
	m.diff.SetFiles(msg.status.Files)
	files := make(map[string]byte, len(msg.status.Files))
	for _, f := range msg.status.Files {
		files[m.rel(m.gitPath(f))] = f.Letter()
	}
	m.tree.SetStatus(files)
	if m.changes {
		if m.st.Head != m.logHead {
			again = tea.Batch(again, m.loadLog(false))
		}
		return tea.Batch(again, m.loadDiff())
	}
	return again
}

// ---- tasti ----

func (m *Model) onKey(k tea.KeyPressMsg) tea.Cmd {
	name := k.String()
	if m.dialog != nil {
		return m.dialogKey(name)
	}
	m.message = ""
	if m.hover != "" {
		m.hover = ""
		if name == "esc" {
			return nil
		}
	}
	if first := m.chord; first != "" { // il secondo tasto si consuma comunque
		// il primo tasto tenuto premuto si ripete, e per alcuni terminali
		// premere ctrl da solo è ctrl+spazio
		if name == first || name == "ctrl+space" {
			return nil
		}
		m.chord = ""
		if a := keymap.Second(first, name); a != keymap.None {
			return m.do(a)
		}
		return nil
	}
	action := keymap.Lookup(name)
	if m.help { // un tasto qualsiasi chiude; le scorciatoie funzionano lo stesso
		m.help = false
		if action == keymap.None || action == keymap.Help {
			return nil
		}
	}
	if m.comp != nil && action == keymap.None {
		if cmd, ok := m.completionKey(name); ok {
			return cmd
		}
	} else if m.comp != nil {
		m.comp = nil
	}
	if m.overlay != nil {
		return m.overlayKey(k, action)
	}
	if m.finding {
		if cmd, ok := m.findKey(k, action); ok {
			return cmd
		}
	}
	if action != keymap.None {
		return m.do(action)
	}
	if keymap.Starts(name) && m.focus == onEditor && !m.changes && m.doc() != nil && m.doc().view == nil {
		m.chord, m.comp = name, nil
		m.lspSeq++ // i suggerimenti in arrivo non servono più
		return nil
	}
	if m.changes {
		return m.changesKey(name)
	}
	if m.focus == onSidebar && m.showSidebar {
		return m.treeKey(name)
	}
	if d := m.doc(); d != nil && d.view != nil {
		return m.viewKey(d, name)
	} else if d != nil {
		v := d.ed.Buf.Version()
		if _, blocked := d.ed.Key(k); blocked {
			m.fail(lang.T("Sola lettura: ") + lang.T(d.ed.ReadOnly))
		}
		return m.afterTyping(k, v)
	}
	return nil
}

// copyDialog copia il testo del riquadro, che resta aperto: col mouse catturato
// da egg il terminale non può selezionarlo.
func (m *Model) copyDialog() tea.Cmd {
	m.info(lang.T("Messaggio copiato"))
	return copyText(m.dialog.text)
}

func (m *Model) dialogKey(name string) tea.Cmd {
	d := m.dialog
	if name == "ctrl+c" {
		return m.copyDialog()
	}
	if name == "esc" || len(d.options) == 0 && (name == "enter" || name == "space") {
		m.dialog = nil
		return nil
	}
	for _, o := range d.options {
		if name == o.key {
			m.dialog = nil
			return o.run()
		}
	}
	return nil
}

func (m *Model) overlayKey(k tea.KeyPressMsg, action keymap.Action) tea.Cmd {
	o := m.overlay
	switch action {
	case keymap.Copy, keymap.Cut:
		return copyText(o.Input.Copy())
	case keymap.Paste:
		return readClipboard
	case keymap.Quit:
		m.closeOverlay()
		return m.do(action)
	case keymap.Palette, keymap.OpenRepo:
		m.closeOverlay()
		return m.do(action)
	}
	if o.key != nil {
		if cmd, ok := o.key(k.String()); ok {
			return cmd
		}
	}
	switch k.String() {
	case "esc":
		m.closeOverlay()
		return nil
	case "enter":
		it, ok := o.Selected()
		m.closeOverlay()
		return o.choose(it, ok)
	}
	if o.Key(k) && o.change != nil {
		return o.change(o.Input.Value())
	}
	return nil
}

func (m *Model) paste(s string) tea.Cmd {
	s = strings.ReplaceAll(s, "\x00", "")
	m.comp, m.hover = nil, ""
	switch {
	case s == "" || m.dialog != nil:
	case m.overlay != nil:
		m.overlay.Paste(s)
		if m.overlay.change != nil {
			return m.overlay.change(m.overlay.Input.Value())
		}
	case m.finding:
		m.findInput.Insert(s)
		m.findChanged()
	case m.changes || m.focus != onEditor || m.doc() == nil:
	case m.doc().view != nil:
		m.viewOnly(m.doc())
	case m.doc().ed.ReadOnly != "":
		m.fail(lang.T("Sola lettura: ") + lang.T(m.doc().ed.ReadOnly))
	default:
		m.doc().ed.Buf.Paste(s)
		m.doc().ed.Reveal()
	}
	return nil
}

// do esegue un'azione globale.
func (m *Model) do(a keymap.Action) tea.Cmd {
	d := m.doc()
	switch a {
	case keymap.OpenRepo:
		return m.pickFolder()
	case keymap.Palette:
		return m.openPalette("")
	case keymap.Terminal:
		return m.terminal()
	case keymap.Quit:
		return m.quit()
	case keymap.Sidebar:
		switch {
		case !m.showSidebar:
			m.showSidebar, m.focus = true, onSidebar
		case m.focus == onEditor && !m.changes:
			m.focus = onSidebar
		default:
			m.showSidebar, m.changes = false, false
			m.focus = onEditor
		}
		return nil
	case keymap.Changes:
		if m.changes {
			m.changes = false
			return nil
		}
		return m.openChanges(false, "")
	case keymap.NextTab:
		m.changes = false
		return m.activate(m.active + 1)
	case keymap.PrevTab:
		m.changes = false
		return m.activate(m.active - 1)
	case keymap.Rename:
		if m.focus == onSidebar && m.showSidebar && !m.changes {
			r, _ := m.tree.Selected()
			return m.askRename(r.Path)
		}
	case keymap.Back:
		return m.jumpBack()
	case keymap.Help:
		m.help = true
		return nil
	case keymap.NewFile, keymap.NewFolder:
		dir := m.currentDir()
		m.changes = false
		return m.askCreate(dir, a == keymap.NewFolder)
	}
	if a == keymap.Find && m.changes {
		if !m.diff.Enter() {
			m.info(lang.T("Niente in cui cercare"))
			return nil
		}
		m.finding, m.findDiff = true, true
		m.findInput = palette.NewInput("")
		m.diff.StartFind()
		return nil
	}
	if d == nil {
		return nil
	}
	if a == keymap.OtherView {
		return m.otherView(d)
	}
	if d.view != nil && a != keymap.CloseTab && a != keymap.Save {
		return m.viewDo(d, a)
	}
	b := d.ed.Buf
	switch a {
	case keymap.CloseTab:
		return m.closeDoc(d)
	case keymap.Save:
		if d.conflict || d.saveErr != "" && d.dirty() {
			m.askSave(d)
			return nil
		}
		return m.save(d, false)
	case keymap.GotoLine:
		m.changes = false
		return m.askLine()
	case keymap.Find:
		m.changes, m.focus, m.finding = false, onEditor, true
		text := ""
		if s, e := b.Primary().Range(); s != e && s.Line == e.Line {
			text = b.TextRange(s, e)
		}
		m.findOrigin, _ = b.Primary().Range()
		m.findInput = palette.NewInput(text)
		m.findInput.SelectAll()
		d.ed.SetFind(text, buffer.FindOptions(m.searchOpt))
		return nil
	}
	if m.changes || m.focus != onEditor {
		return nil
	}
	switch a {
	case keymap.Format:
		return m.format()
	case keymap.Complete:
		if d.ed.ReadOnly == "" {
			return m.complete("", true)
		}
		return nil
	case keymap.Hover:
		return m.askHover()
	case keymap.Definition:
		return m.definition()
	case keymap.References:
		return m.references()
	case keymap.Rename:
		return m.renameSymbol()
	case keymap.NextProblem:
		m.nextProblem()
		return nil
	case keymap.Copy:
		return copyText(b.Copy())
	case keymap.AddNext:
		if !b.AddNext() {
			m.info(lang.T("Nessun'altra ripetizione"))
		}
	case keymap.SelectMatches:
		if n := b.SelectAllMatches(); n > 0 {
			m.info(plural(n, lang.T("ripetizione selezionata"), lang.T("ripetizioni selezionate")))
		}
	case keymap.Cut, keymap.Paste, keymap.Undo, keymap.Redo, keymap.MoveUp, keymap.MoveDown, keymap.CopyDown, keymap.Comment, keymap.Uncomment:
		if d.ed.ReadOnly != "" {
			m.fail(lang.T("Sola lettura: ") + lang.T(d.ed.ReadOnly))
			return nil
		}
		switch a {
		case keymap.Cut:
			text := b.Cut()
			d.ed.Reveal()
			return copyText(text)
		case keymap.Paste:
			return readClipboard
		case keymap.Undo:
			b.Undo()
		case keymap.Redo:
			b.Redo()
		case keymap.MoveUp:
			b.ShiftLines(-1)
		case keymap.MoveDown:
			b.ShiftLines(1)
		case keymap.CopyDown:
			b.CopyLinesDown()
		case keymap.Comment, keymap.Uncomment:
			m.comment(a == keymap.Uncomment)
		}
	}
	d.ed.Reveal()
	return nil
}

// findKey gestisce la barra di ricerca; ok=false lascia proseguire il tasto.
func (m *Model) findKey(k tea.KeyPressMsg, action keymap.Action) (tea.Cmd, bool) {
	stop := func() {
		m.finding = false
		if !m.findDiff { // per il diff ci pensa Update
			m.doc().setFind("", buffer.FindOptions{})
		}
	}
	next := func(back bool) {
		if m.findDiff {
			m.diff.FindNext(back)
		} else if v := m.doc().view; v != nil {
			v.FindNext(back)
		} else {
			m.doc().ed.FindNext(back)
		}
	}
	switch action {
	case keymap.Paste:
		return readClipboard, true
	case keymap.Copy, keymap.Cut:
		return copyText(m.findInput.Copy()), true
	case keymap.Undo, keymap.None:
	case keymap.Find:
		m.findInput.SelectAll()
		return nil, true
	default: // ctrl+d e ctrl+shift+l partono dall'occorrenza trovata
		stop()
		return nil, false
	}
	switch k.String() {
	case "esc":
		stop()
	case keyCase:
		m.toggleFind(0)
	case keyWord:
		m.toggleFind(1)
	case "enter", "down":
		next(false)
	case "shift+enter", "up":
		next(true)
	default:
		if _, changed := m.findInput.Key(k); changed {
			m.findChanged()
		}
	}
	return nil, true
}

// toggleFind cambia un filtro, 0 maiuscole e 1 parola intera; vale anche per
// la ricerca nella repo.
func (m *Model) toggleFind(i int) {
	if i == 0 {
		m.searchOpt.Case = !m.searchOpt.Case
	} else {
		m.searchOpt.Word = !m.searchOpt.Word
	}
	m.findChanged()
}

func (m *Model) findChanged() {
	opt := buffer.FindOptions(m.searchOpt)
	if m.findDiff {
		m.diff.SetFind(m.findInput.Value(), opt)
		return
	}
	d := m.doc()
	d.setFind(m.findInput.Value(), opt)
	if d.view != nil {
		return
	}
	if !d.ed.FindFrom(m.findOrigin, false) {
		d.ed.Buf.SetCursor(m.findOrigin)
		d.ed.Center()
	}
}

func (m *Model) treeKey(name string) tea.Cmd {
	r, ok := m.tree.Selected()
	switch name {
	case "up":
		m.tree.Move(-1)
	case "down":
		m.tree.Move(1)
	case "pgup":
		m.tree.Move(-m.bodyH())
	case "pgdown":
		m.tree.Move(m.bodyH())
	case "home":
		m.tree.Move(-1 << 30)
	case "end":
		m.tree.Move(1 << 30)
	case "esc":
		if m.doc() != nil {
			m.focus = onEditor
		}
	case "n":
		return m.askCreate(m.currentDir(), false)
	case "N":
		return m.askCreate(m.currentDir(), true)
	}
	if !ok {
		return nil
	}
	switch name {
	case "enter", "space":
		return m.openRow()
	case "right":
		if r.Dir && !m.tree.IsExpanded(r.Path) {
			return m.openRow()
		}
	case "left":
		if r.Dir && m.tree.IsExpanded(r.Path) {
			return m.openRow()
		}
		m.tree.Parent()
	case "r":
		return m.askRename(r.Path)
	case "delete":
		return m.askDelete(r.Path)
	}
	return nil
}

// openRow apre il file o apre/chiude la cartella selezionata nell'albero.
func (m *Model) openRow() tea.Cmd {
	r, ok := m.tree.Selected()
	if !ok {
		return nil
	}
	if !r.Dir {
		return m.open(m.abs(r.Path), nil)
	}
	if m.tree.SetExpanded(r.Path, !m.tree.IsExpanded(r.Path)) {
		return m.loadTree()
	}
	return nil
}

func (m *Model) gitPath(f git.File) string {
	return (&Model{root: m.repo.Root}).abs(f.Path)
}

// openOriginal apre il file del diff alla riga scelta.
func (m *Model) openOriginal() tea.Cmd {
	path, line, ok := m.diff.Target()
	if !ok || m.repo == nil {
		m.fail(lang.T("Nessun file da aprire"))
		return nil
	}
	p := buffer.Pos{Line: line}
	return m.open(m.gitPath(git.File{Path: path}), &buffer.Sel{Anchor: p, Head: p})
}

// diffKey gestisce i tasti dentro il riquadro del diff, in sola lettura.
func (m *Model) diffKey(name string) tea.Cmd {
	switch name {
	case "esc":
		m.diff.Inside = false
	case "tab":
		m.diff.Inside, m.diff.OnCommits = false, !m.diff.OnCommits
		return m.loadDiff()
	case "up":
		m.diff.MoveLine(-1)
	case "down":
		m.diff.MoveLine(1)
	case "pgup":
		m.diff.MoveLine(-m.diff.Page())
	case "pgdown":
		m.diff.MoveLine(m.diff.Page())
	case "home":
		m.diff.MoveLine(-1 << 30)
	case "end":
		m.diff.MoveLine(1 << 30)
	case "left":
		m.diff.Scroll(0, -8)
	case "right":
		m.diff.Scroll(0, 8)
	case "n":
		if !m.diff.NextChange(false) {
			m.info(lang.T("Nessun'altra modifica sotto"))
		}
	case "p":
		if !m.diff.NextChange(true) {
			m.info(lang.T("Nessun'altra modifica sopra"))
		}
	case "e":
		return m.openOriginal()
	}
	return nil
}

func (m *Model) changesKey(name string) tea.Cmd {
	if m.diff.Inside {
		return m.diffKey(name)
	}
	f, ok := m.diff.Selected()
	ok = ok && !m.diff.OnCommits
	switch name {
	case "esc":
		if m.diff.History != "" {
			return m.setHistory("")
		}
		m.changes = false
	case "tab":
		m.diff.OnCommits = !m.diff.OnCommits
		return m.loadDiff()
	case "up":
		m.diff.Move(-1)
		return m.loadDiff()
	case "down":
		m.diff.Move(1)
		return tea.Batch(m.loadDiff(), m.moreLog())
	case "delete":
		if ok {
			m.askDiscard(f)
		}
	case "pgup":
		m.diff.Scroll(-m.diff.Page(), 0)
	case "pgdown":
		m.diff.Scroll(m.diff.Page(), 0)
	case "left":
		m.diff.Scroll(0, -8)
	case "right":
		m.diff.Scroll(0, 8)
	case "a":
		return m.runGit("Stage", func(r *git.Repo) (string, error) { return "", r.StageAll() }, nil)
	case "c":
		return m.askCommit()
	case "space":
		if !ok {
			return nil
		}
		// se resta qualcosa da mettere in stage lo si mette, altrimenti si toglie
		if f.Staged() && f.Work == '.' {
			return m.runGit("Unstage", func(r *git.Repo) (string, error) { return "", r.Unstage(f) }, nil)
		}
		return m.runGit("Stage", func(r *git.Repo) (string, error) { return "", r.Stage(f) }, nil)
	case "enter":
		m.diff.Enter()
	case "e":
		return m.openOriginal()
	}
	return nil
}
