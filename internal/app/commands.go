package app

import (
	"context"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"

	"github.com/andreadebortoli2/egg/internal/buffer"
	"github.com/andreadebortoli2/egg/internal/format"
	"github.com/andreadebortoli2/egg/internal/git"
	"github.com/andreadebortoli2/egg/internal/keymap"
	"github.com/andreadebortoli2/egg/internal/lang"
	"github.com/andreadebortoli2/egg/internal/palette"
	"github.com/andreadebortoli2/egg/internal/search"
	"github.com/andreadebortoli2/egg/internal/shell"
	"github.com/andreadebortoli2/egg/internal/theme"
	"github.com/andreadebortoli2/egg/internal/trash"
	"github.com/andreadebortoli2/egg/internal/tree"
	"github.com/andreadebortoli2/egg/internal/workspace"
)

type (
	// itemsMsg riempie la palette aperta, se la richiesta è ancora attuale.
	itemsMsg struct {
		seq   int
		items []palette.Item
		note  string
	}
	filesMsg struct {
		gen, seq int
		files    []string
		err      error
	}
	searchTickMsg struct {
		seq   int
		query string
	}
	fileOpMsg struct {
		gen      int
		err      error
		from, to string // percorsi assoluti; to vuoto se eliminato
		open     bool
		show     string
	}
)

type command struct {
	name, key string
	run       func() tea.Cmd
	git       bool
}

func (m *Model) commands() []command {
	act := func(a keymap.Action) func() tea.Cmd { return func() tea.Cmd { return m.do(a) } }
	return []command{
		{lang.T("Apri cartella o repository"), "ctrl+o", act(keymap.OpenRepo), false},
		{lang.T("Apri o chiudi terminale nella repo"), lang.T("ctrl+ò"), act(keymap.Terminal), false},
		{lang.T("Cerca testo nella repo"), "ctrl+p %", func() tea.Cmd { return m.openPalette("%") }, false},
		{lang.T("Git: modifiche (diff)"), "ctrl+shift+g", act(keymap.Changes), true},
		{lang.T("Git: cronologia dei commit"), "", func() tea.Cmd { return m.openChanges(true, "") }, true},
		{lang.T("Git: cronologia del file"), "", m.fileHistory, true},
		{lang.T("Git: stash, metti da parte le modifiche"), "", m.askStash, true},
		{lang.T("Git: stash, riprendi le modifiche"), "", m.pickStash, true},
		{"Git: pull", "", func() tea.Cmd { return m.runGit("Pull", (*git.Repo).Pull, nil) }, true},
		{lang.T("Git: pull da main"), "", func() tea.Cmd { return m.pullFrom("main") }, true},
		{lang.T("Git: pull da un branch…"), "", m.pickPull, true},
		{"Git: fetch --prune", "", func() tea.Cmd { return m.runGit("Fetch", (*git.Repo).FetchPrune, nil) }, true},
		{"Git: checkout", "", func() tea.Cmd { return m.pickBranch(false) }, true},
		{lang.T("Git: elenco branch"), "", func() tea.Cmd { return m.pickBranch(false) }, true},
		{lang.T("Git: elimina branch (branch -d)"), "", func() tea.Cmd { return m.pickBranch(true) }, true},
		{lang.T("Git: stage di tutto"), "", func() tea.Cmd {
			return m.runGit("Stage", func(r *git.Repo) (string, error) { return "", r.StageAll() }, nil)
		}, true},
		{"Git: commit", "", m.askCommit, true},
		{"Git: push", "", func() tea.Cmd { return m.runGit("Push", (*git.Repo).Push, nil) }, true},
		{lang.T("File: nuovo"), "ctrl+n", act(keymap.NewFile), false},
		{lang.T("Cartella: nuova"), "alt+n", act(keymap.NewFolder), false},
		{lang.T("File: rinomina"), "", func() tea.Cmd { return m.askRename(m.currentPath()) }, false},
		{lang.T("File: elimina"), "", func() tea.Cmd { return m.askDelete(m.currentPath()) }, false},
		{lang.T("File: salva"), "ctrl+s", act(keymap.Save), false},
		{lang.T("File: chiudi tab"), "ctrl+w", act(keymap.CloseTab), false},
		{lang.T("File: apri con il programma predefinito"), "", func() tea.Cmd { return m.openOutside(m.currentPath()) }, false},
		{lang.T("File: mostra nella cartella"), "", func() tea.Cmd { return m.showOutside(m.currentPath()) }, false},
		{lang.T("Cambia vista: tabella, Markdown formattato"), "alt+v", act(keymap.OtherView), false},
		{lang.T("Formatta file"), "alt+shift+f", act(keymap.Format), false},
		{lang.T("Vai alla definizione"), "f3", act(keymap.Definition), false},
		{lang.T("Torna indietro dopo un salto"), "shift+f3", act(keymap.Back), false},
		{lang.T("Trova utilizzi del simbolo"), "f4", act(keymap.References), false},
		{lang.T("Rinomina simbolo"), "f2", m.renameSymbol, false},
		{lang.T("Informazioni sul simbolo"), "f1", act(keymap.Hover), false},
		{lang.T("Completa"), lang.T("ctrl+spazio"), act(keymap.Complete), false},
		{lang.T("Prossimo problema"), "f8", act(keymap.NextProblem), false},
		{lang.T("Riavvia i language server"), "", func() tea.Cmd { m.restartLSP(); return nil }, false},
		{lang.T("Trova nel file"), "ctrl+f", act(keymap.Find), false},
		{lang.T("Vai alla riga"), "ctrl+g", act(keymap.GotoLine), false},
		{lang.T("Seleziona prossima ripetizione"), "ctrl+d", act(keymap.AddNext), false},
		{lang.T("Seleziona tutte le ripetizioni"), "ctrl+shift+l", act(keymap.SelectMatches), false},
		{lang.T("Sposta riga su"), lang.T("alt+su"), act(keymap.MoveUp), false},
		{lang.T("Sposta riga giù"), lang.T("alt+giù"), act(keymap.MoveDown), false},
		{lang.T("Copia riga sotto"), lang.T("alt+shift+giù"), act(keymap.CopyDown), false},
		{lang.T("Commenta o scommenta"), "ctrl+k ctrl+c", act(keymap.Comment), false},
		{lang.T("Scommenta"), "ctrl+k ctrl+u", act(keymap.Uncomment), false},
		{lang.T("Annulla"), "ctrl+z", act(keymap.Undo), false},
		{lang.T("Ripeti"), "ctrl+y", act(keymap.Redo), false},
		{lang.T("Mostra o nascondi albero"), "ctrl+b", act(keymap.Sidebar), false},
		{lang.T("Cambia tema"), "", m.pickTheme, false},
		{lang.T("Language / Lingua: cambia"), "", m.pickLang, false},
		{lang.T("Mostra o nascondi icone dell'albero"), "", m.toggleIcons, false},
		{lang.T("Aiuto: comandi base"), "f10", act(keymap.Help), false},
		{lang.T("Esci"), "ctrl+q", act(keymap.Quit), false},
	}
}

func (m *Model) closeOverlay() {
	if m.overlay != nil && m.overlay.cancel != nil {
		m.overlay.cancel()
	}
	m.overlay = nil
	m.seq++
}

func (m *Model) show(p *palette.Palette, choose func(palette.Item, bool) tea.Cmd) *overlay {
	m.closeOverlay()
	m.overlay = &overlay{Palette: p, choose: choose}
	return m.overlay
}

// prompt chiede un testo.
func (m *Model) prompt(title, text, hint string, done func(string) tea.Cmd) *overlay {
	p := palette.New(title, text)
	p.Prompt, p.Hint = true, hint
	return m.show(p, func(palette.Item, bool) tea.Cmd { return done(strings.TrimSpace(p.Input.Value())) })
}

// ---- ctrl+p ----

const (
	modeFiles = iota
	modeCommands
	modeText
)

func paletteMode(s string) (int, string) {
	if q, ok := strings.CutPrefix(s, ">"); ok {
		return modeCommands, q
	}
	if q, ok := strings.CutPrefix(s, "%"); ok {
		return modeText, q
	}
	return modeFiles, s
}

func (m *Model) openPalette(text string) tea.Cmd {
	p := palette.New("Palette", text)
	p.Hint = lang.T("nome del file,  > comandi,  % testo nella repo")
	p.Query = func(s string) string { _, q := paletteMode(s); return q }
	o := m.show(p, func(it palette.Item, ok bool) tea.Cmd {
		if !ok {
			return nil
		}
		switch v := it.Value.(type) {
		case command:
			return v.run()
		case search.Hit:
			return m.open(m.abs(v.Path), &buffer.Sel{Anchor: buffer.Pos{Line: v.Line, Col: v.Col}, Head: buffer.Pos{Line: v.Line, Col: v.End}})
		case string:
			return m.open(m.abs(v), nil)
		}
		return nil
	})
	mode := -1
	o.change = func(s string) tea.Cmd {
		next, q := paletteMode(s)
		changed := next != mode
		mode = next
		p.Unfiltered = mode == modeText
		p.Toggles = nil
		if mode == modeText {
			p.Toggles = []palette.Toggle{{Label: lang.T("Maiuscole/minuscole"), Key: keyCase, On: m.searchOpt.Case}, {Label: lang.T("Parola intera"), Key: keyWord, On: m.searchOpt.Word}}
		}
		switch mode {
		case modeCommands:
			if changed {
				p.Note = ""
				p.SetItems(m.commandItems())
			}
		case modeFiles:
			if changed {
				p.Note = ""
				p.SetItems(m.fileItems())
				return m.loadFiles()
			}
		case modeText:
			m.seq++
			if o.cancel != nil {
				o.cancel()
			}
			if changed {
				p.SetItems(nil)
			}
			if len([]rune(strings.TrimSpace(q))) < 2 {
				p.SetItems(nil)
				p.Note = lang.T("Scrivi almeno 2 caratteri")
				return nil
			}
			p.Note = lang.T("Cerco…")
			seq := m.seq
			return tea.Tick(searchDelay, func(time.Time) tea.Msg { return searchTickMsg{seq, q} })
		}
		return nil
	}
	o.key = func(k string) (tea.Cmd, bool) {
		if mode != modeText {
			return nil, false
		}
		switch k {
		case keyCase:
			m.searchOpt.Case = !m.searchOpt.Case
		case keyWord:
			m.searchOpt.Word = !m.searchOpt.Word
		default:
			return nil, false
		}
		p.Reset()
		return o.change(p.Input.Value()), true
	}
	return o.change(text)
}

// Opzioni della ricerca nel testo, con i tasti di VS Code.
const (
	keyCase = "alt+c"
	keyWord = "alt+w"
)

func (m *Model) commandItems() []palette.Item {
	var items []palette.Item
	for _, c := range m.commands() {
		if c.git && m.repo == nil {
			continue
		}
		items = append(items, palette.Item{Label: c.name, Detail: c.key, Value: c})
	}
	return items
}

func (m *Model) fileItems() []palette.Item {
	items := make([]palette.Item, len(m.files))
	for i, f := range m.files {
		items[i] = palette.Item{Label: f, Value: f}
	}
	return items
}

func (m *Model) loadFiles() tea.Cmd {
	ctx, cancel := context.WithCancel(context.Background())
	m.overlay.cancel = cancel
	gen, seq, root := m.gen, m.seq, m.root
	return func() tea.Msg {
		files, err := search.Files(ctx, root)
		return filesMsg{gen, seq, files, err}
	}
}

func (m *Model) onFiles(msg filesMsg) {
	if msg.gen != m.gen || msg.seq != m.seq || m.overlay == nil {
		return
	}
	if mode, _ := paletteMode(m.overlay.Input.Value()); mode != modeFiles {
		return
	}
	if msg.err != nil {
		m.overlay.Note = msg.err.Error()
		return
	}
	if !slices.Equal(m.files, msg.files) {
		m.files = msg.files
		m.overlay.SetItems(m.fileItems())
	}
}

func (m *Model) searchText(msg searchTickMsg) tea.Cmd {
	if msg.seq != m.seq || m.overlay == nil {
		return nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	m.overlay.cancel = cancel
	root, opt, w := m.root, m.searchOpt, m.boxW()-4
	return func() tea.Msg {
		hits, err := search.Text(ctx, root, msg.query, opt)
		if err != nil {
			return itemsMsg{msg.seq, nil, err.Error()}
		}
		items := make([]palette.Item, len(hits))
		for i, h := range hits {
			detail := fmt.Sprintf("%s:%d", h.Path, h.Line+1)
			label, marks := hitLabel(h, w-min(w/2, len(detail))-2)
			items[i] = palette.Item{Label: label, Detail: detail, Value: h, Marks: marks}
		}
		note := plural(len(hits), lang.T("riga trovata"), lang.T("righe trovate"))
		if len(hits) >= search.MaxResults {
			note = fmt.Sprintf(lang.T("Prime %d righe: restringi la ricerca"), len(hits))
		}
		return itemsMsg{msg.seq, items, note}
	}
}

// hitLabel prepara la riga trovata per l'elenco: senza indentazione e, se la
// prima occorrenza non starebbe in room celle, tagliata all'inizio.
func hitLabel(h search.Hit, room int) (string, [][2]int) {
	text := h.Text
	from := min(len(text)-len(strings.TrimLeft(text, " \t")), h.Col)
	prefix := ""
	if h.End-from > room {
		if cut := h.Col - max(0, min(20, (room-(h.End-h.Col))/2)); cut > from {
			from, prefix = cut, "…"
			for from < h.Col && !utf8.RuneStart(text[from]) {
				from++
			}
		}
	}
	to := min(len(text), from+300) // righe minificate
	for to < len(text) && !utf8.RuneStart(text[to]) {
		to--
	}
	var marks [][2]int
	for _, x := range h.Matches {
		if x[0] < to && x[1] > from {
			marks = append(marks, [2]int{max(x[0], from) - from + len(prefix), min(x[1], to) - from + len(prefix)})
		}
	}
	return prefix + text[from:to], marks
}

// ---- ctrl+o ----

func expandHome(s string) string {
	if s == "~" || strings.HasPrefix(s, "~/") || strings.HasPrefix(s, `~\`) {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, s[1:])
		}
	}
	return s
}

func looksLikePath(s string) bool {
	return strings.ContainsAny(s, `/\`) || strings.HasPrefix(s, "~") || strings.HasPrefix(s, ".") || filepath.VolumeName(s) != ""
}

func (m *Model) pickRepo() tea.Cmd {
	p := palette.New(lang.T("Apri repository"), "")
	p.Hint = lang.T("filtra le recenti o scrivi un percorso (tab completa, canc toglie dall'elenco)")
	recent := func() []palette.Item {
		var items []palette.Item
		for _, r := range m.state.Repos {
			if r.Path != m.root {
				items = append(items, palette.Item{Label: filepath.Base(r.Path), Detail: r.Path, Value: r.Path})
			}
		}
		return items
	}
	o := m.show(p, func(it palette.Item, ok bool) tea.Cmd {
		if ok {
			return m.openRepo(it.Value.(string))
		}
		m.fail(lang.T("Cartella non trovata"))
		return nil
	})
	p.SetItems(recent())
	if len(m.state.Repos) < 2 {
		p.Note = lang.T("Nessun'altra repo recente: scrivi un percorso")
	}
	o.change = func(s string) tea.Cmd {
		m.seq++
		p.Note = ""
		p.Unfiltered = looksLikePath(s)
		if !p.Unfiltered {
			p.SetItems(recent())
			return nil
		}
		seq, root := m.seq, m.root
		return func() tea.Msg { return itemsMsg{seq, completeDir(root, s), ""} }
	}
	o.key = func(k string) (tea.Cmd, bool) {
		it, ok := p.Selected()
		switch {
		case k == "tab" && ok:
			sep := string(filepath.Separator)
			p.Input = palette.NewInput(strings.TrimSuffix(it.Value.(string), sep) + sep)
			return o.change(p.Input.Value()), true
		case k == "delete" && ok && p.Input.Value() == "":
			return m.forget(it.Value.(string)), true
		}
		return nil, k == "tab"
	}
	return nil
}

// completeDir propone la cartella scritta e quelle che iniziano allo stesso modo.
func completeDir(root, s string) []palette.Item {
	full := expandHome(s)
	if vol := filepath.VolumeName(full); vol != "" && vol == full {
		full += string(filepath.Separator)
	}
	if !filepath.IsAbs(full) {
		full = filepath.Join(root, full) + map[bool]string{true: string(filepath.Separator)}[strings.HasSuffix(s, "/") || strings.HasSuffix(s, `\`)]
	}
	var items []palette.Item
	if info, err := os.Stat(full); err == nil && info.IsDir() {
		c := filepath.Clean(full)
		items = append(items, palette.Item{Label: lang.T("Apri ") + c, Value: c})
	}
	dir, prefix := filepath.Split(full)
	list, _ := os.ReadDir(dir)
	for _, e := range list {
		if len(items) > 200 {
			break
		}
		if !e.IsDir() || !strings.HasPrefix(strings.ToLower(e.Name()), strings.ToLower(prefix)) {
			continue
		}
		p := filepath.Join(dir, e.Name())
		if len(items) > 0 && items[0].Value == p {
			continue
		}
		items = append(items, palette.Item{Label: e.Name(), Detail: p, Value: p})
	}
	return items
}

// ---- branch e commit ----

func (m *Model) pickBranch(remove bool) tea.Cmd {
	if m.repo == nil {
		m.fail(lang.T("Questa cartella non è una repository git"))
		return nil
	}
	title := lang.T("Branch: invio per il checkout")
	if remove {
		title = lang.T("Elimina branch (solo se già unito)")
	}
	p := palette.New(title, "")
	p.Hint, p.Note = lang.T("filtra"), lang.T("Leggo i branch…")
	m.show(p, func(it palette.Item, ok bool) tea.Cmd {
		if !ok {
			return nil
		}
		b := it.Value.(git.Branch)
		if remove {
			return m.runGit(lang.T("Elimina ")+b.Name, func(r *git.Repo) (string, error) { return r.DeleteBranch(b.Name) }, nil)
		}
		if b.Current {
			return nil
		}
		return m.runGit("Checkout", func(r *git.Repo) (string, error) { return r.Checkout(b) }, nil)
	})
	seq, repo := m.seq, m.repo
	return func() tea.Msg {
		bs, err := repo.Branches()
		if err != nil {
			return itemsMsg{seq, nil, err.Error()}
		}
		local := map[string]bool{}
		var items []palette.Item
		for _, b := range bs {
			if !b.Remote {
				local[b.Name] = true
			}
			if remove && (b.Remote || b.Current) || b.Remote && local[b.Local()] {
				continue
			}
			label, detail := b.Name, strings.TrimSpace(b.Upstream+" "+b.Track)
			if b.Current {
				detail = strings.TrimSpace(detail + lang.T(" ● attuale"))
			}
			if b.Remote {
				detail = lang.T("remoto")
			}
			items = append(items, palette.Item{Label: label, Detail: detail, Value: b})
		}
		note := ""
		if len(items) == 0 {
			note = lang.T("Nessun branch")
		}
		return itemsMsg{seq, items, note}
	}
}

func (m *Model) pullFrom(branch string) tea.Cmd {
	return m.runGit(lang.T("Pull da ")+branch, func(r *git.Repo) (string, error) { return r.PullFrom(branch) }, nil)
}

// pickPull sceglie da quale branch remoto fare pull; si può anche scrivere il
// nome di uno non ancora scaricato.
func (m *Model) pickPull() tea.Cmd {
	p := palette.New(lang.T("Pull da un branch in ")+m.st.Branch, "")
	p.Hint, p.Note = lang.T("filtra o scrivi il nome"), lang.T("Leggo i branch…")
	m.show(p, func(it palette.Item, ok bool) tea.Cmd {
		name := strings.TrimSpace(p.Input.Value())
		if ok {
			name = it.Value.(string)
		}
		if name == "" {
			return nil
		}
		return m.pullFrom(name)
	})
	seq, repo := m.seq, m.repo
	return func() tea.Msg {
		remote, err := repo.DefaultRemote()
		if err != nil {
			return itemsMsg{seq, nil, err.Error()}
		}
		bs, err := repo.Branches()
		if err != nil {
			return itemsMsg{seq, nil, err.Error()}
		}
		var items []palette.Item
		for _, b := range bs {
			if name, ok := strings.CutPrefix(b.Name, remote+"/"); ok && b.Remote {
				items = append(items, palette.Item{Label: name, Detail: remote, Value: name})
			}
		}
		return itemsMsg{seq, items, ""}
	}
}

func (m *Model) toggleIcons() tea.Cmd {
	m.noIcons = !m.noIcons
	hide, file := m.noIcons, m.stateFile
	return func() tea.Msg {
		if err := workspace.SetNoIcons(file, hide); err != nil {
			return failMsg(lang.T("Scelta non ricordata: ") + err.Error())
		}
		return nil
	}
}

func (m *Model) pickTheme() tea.Cmd {
	p := palette.New(lang.T("Tema"), "")
	m.show(p, func(it palette.Item, ok bool) tea.Cmd {
		if !ok {
			return nil
		}
		name, file := it.Value.(string), m.stateFile
		theme.Use(name)
		m.info(lang.T("Tema: ") + lang.T(name))
		return func() tea.Msg {
			if err := workspace.SetTheme(file, name); err != nil {
				return failMsg(lang.T("Tema non ricordato: ") + err.Error())
			}
			return nil
		}
	})
	var items []palette.Item
	for _, n := range theme.Names() {
		detail := ""
		if n == theme.Name() {
			detail = lang.T("● attuale")
		}
		items = append(items, palette.Item{Label: lang.T(n), Detail: detail, Value: n})
	}
	p.SetItems(items)
	return nil
}

func (m *Model) pickLang() tea.Cmd {
	p := palette.New(lang.T("Lingua"), "")
	m.show(p, func(it palette.Item, ok bool) tea.Cmd {
		if !ok {
			return nil
		}
		code, file := it.Value.(string), m.stateFile
		lang.Use(code)
		m.info(lang.T("Lingua: ") + it.Label)
		save := func() tea.Msg {
			if err := workspace.SetLang(file, code); err != nil {
				return failMsg(lang.T("Lingua non ricordata: ") + err.Error())
			}
			return nil
		}
		if m.changes { // il diff mostrato contiene note già tradotte
			return tea.Batch(save, m.loadDiff())
		}
		return save
	})
	var items []palette.Item
	for _, l := range lang.All {
		detail := ""
		if l.Code == lang.Code() {
			detail = lang.T("● attuale")
		}
		items = append(items, palette.Item{Label: l.Name, Detail: detail, Value: l.Code})
	}
	p.SetItems(items)
	return nil
}

func (m *Model) askCommit() tea.Cmd {
	staged := 0
	for _, f := range m.st.Files {
		if f.Staged() {
			staged++
		}
	}
	if staged == 0 {
		m.fail(lang.T("Niente in stage: in «Git: modifiche» usa spazio su un file, o a per tutti"))
		return nil
	}
	o := m.prompt("Commit", "", lang.T("messaggio"), func(msg string) tea.Cmd {
		if msg == "" {
			m.fail(lang.T("Commit annullato: messaggio vuoto"))
			return nil
		}
		return m.runGit("Commit", func(r *git.Repo) (string, error) { return r.Commit(msg) }, nil)
	})
	o.Note = fmt.Sprintf(lang.T("%d file in stage su %s"), staged, m.st.Branch)
	return nil
}

func (m *Model) askLine() tea.Cmd {
	d := m.doc()
	if d == nil {
		return nil
	}
	m.prompt(lang.T("Vai alla riga"), "", fmt.Sprintf(lang.T("1-%d, anche riga:colonna"), d.ed.Buf.LineCount()), func(s string) tea.Cmd {
		ls, cs, _ := strings.Cut(s, ":")
		l, err := strconv.Atoi(strings.TrimSpace(ls))
		if err != nil {
			m.fail(lang.T("Numero di riga non valido"))
			return nil
		}
		l = max(1, min(l, d.ed.Buf.LineCount()))
		c, _ := strconv.Atoi(strings.TrimSpace(cs))
		d.ed.Buf.SetCursor(buffer.Pos{Line: l - 1, Col: buffer.ByteCol(d.ed.Buf.Line(l-1), max(0, c-1))})
		d.ed.Center()
		m.focus = onEditor
		return nil
	})
	return nil
}

// ---- file ----

// currentPath è il file su cui agire: quello scelto nell'albero o quello aperto.
func (m *Model) currentPath() string {
	if m.focus == onEditor && m.doc() != nil {
		return m.rel(m.doc().path)
	}
	r, _ := m.tree.Selected()
	return r.Path
}

func (m *Model) currentDir() string {
	dir := path.Dir(m.currentPath())
	if r, ok := m.tree.Selected(); ok && m.focus == onSidebar && r.Dir {
		dir = r.Path
	}
	if dir == "." || filepath.IsAbs(dir) {
		return ""
	}
	return dir + "/"
}

func (m *Model) askCreate(dir string, folder bool) tea.Cmd {
	root, gen := m.root, m.gen
	title, hint := lang.T("Nuovo file"), lang.T("percorso; con / finale crea una cartella")
	if folder {
		title, hint = lang.T("Nuova cartella"), lang.T("nome, anche annidato: a/b/c")
	}
	m.prompt(title, dir, hint, func(rel string) tea.Cmd {
		if rel == "" || rel == dir {
			return nil
		}
		if folder {
			rel = strings.TrimRight(rel, `/\`) + "/"
		}
		return func() tea.Msg {
			isDir := strings.HasSuffix(rel, "/") || strings.HasSuffix(rel, `\`)
			clean := path.Clean(filepath.ToSlash(rel))
			return fileOpMsg{gen: gen, err: tree.Create(root, rel), to: filepath.Join(root, filepath.FromSlash(clean)), open: !isDir, show: clean}
		}
	})
	return nil
}

func (m *Model) askRename(from string) tea.Cmd {
	if from == "" || filepath.IsAbs(from) {
		return nil
	}
	root, gen := m.root, m.gen
	m.prompt(lang.T("Rinomina ")+from, from, lang.T("nuovo percorso"), func(to string) tea.Cmd {
		if to == "" || to == from {
			return nil
		}
		return m.flush(func() tea.Cmd {
			return func() tea.Msg {
				clean := path.Clean(filepath.ToSlash(to))
				return fileOpMsg{gen: gen, err: tree.Rename(root, from, to), from: filepath.Join(root, filepath.FromSlash(from)),
					to: filepath.Join(root, filepath.FromSlash(clean)), show: clean}
			}
		})
	})
	return nil
}

func (m *Model) askDelete(rel string) tea.Cmd {
	if rel == "" || filepath.IsAbs(rel) {
		return nil
	}
	gen, full := m.gen, m.abs(rel)
	text, label := rel+lang.T(" verrà spostato nel Cestino."), lang.T("sposta nel Cestino")
	if trash.Permanent {
		text, label = rel+lang.T(" verrà eliminato in modo definitivo."), lang.T("elimina")
	}
	m.dialog = &dialog{lang.T("Eliminare?"), text, []option{{lang.Pick("e", "d"), label, func() tea.Cmd {
		return m.flush(func() tea.Cmd {
			return func() tea.Msg { return fileOpMsg{gen: gen, err: trash.Remove(full), from: full} }
		})
	}}}}
	return nil
}

func (m *Model) onFileOp(msg fileOpMsg) tea.Cmd {
	if msg.gen != m.gen {
		return nil
	}
	if msg.err != nil {
		m.fail(msg.err.Error())
		return m.loadTree()
	}
	if msg.from != "" {
		for _, d := range slices.Clone(m.docs) {
			if !underPath(d.path, msg.from) {
				continue
			}
			if msg.to == "" {
				m.removeDoc(d)
				continue
			}
			r, _ := filepath.Rel(msg.from, d.path)
			d.path = filepath.Join(msg.to, r)
			d.hlFirst = true // l'estensione può essere cambiata
			m.baseView(d)
		}
	}
	if msg.to != "" && msg.from == "" && !msg.open {
		m.info(lang.T("Cartella creata: ") + msg.show)
		m.showSidebar = true
	}
	if msg.show != "" {
		m.tree.Show(msg.show)
	}
	cmds := []tea.Cmd{m.loadTree(), m.loadStatus()}
	if msg.open {
		cmds = append(cmds, m.open(msg.to, nil))
	}
	return tea.Batch(cmds...)
}

// ---- terminale ----

type (
	paneMsg struct {
		pane *shell.Pane
		err  error
	}
	shellDoneMsg struct{ err error }
)

func (m *Model) paneOpen() bool {
	if m.pane != nil && !m.pane.Alive() {
		m.pane = nil // chiuso dall'utente
	}
	return m.pane != nil
}

// terminal apre il terminale nella repo, o lo chiude se è già aperto.
func (m *Model) terminal() tea.Cmd {
	if m.paneBusy {
		return nil
	}
	if m.paneOpen() {
		if err := m.pane.Close(); err != nil {
			m.fail(lang.T("Terminale non chiuso: ") + err.Error())
			return nil
		}
		m.pane = nil
		return nil
	}
	return m.flush(func() tea.Cmd {
		dir := m.root
		if shell.HasPanes() {
			m.paneBusy = true
			return func() tea.Msg {
				p, err := shell.Open(dir)
				return paneMsg{p, err}
			}
		}
		return tea.ExecProcess(shell.Full(dir), func(err error) tea.Msg { return shellDoneMsg{err} })
	})
}

// ---- formattazione ----

type formattedMsg struct {
	d         *doc
	version   uint64
	out, tool string
	err       error
}

// format riscrive il file aperto con il formatter del suo linguaggio.
func (m *Model) format() tea.Cmd {
	d := m.doc()
	if d == nil {
		return nil
	}
	if d.ed.ReadOnly != "" {
		m.fail(lang.T("Sola lettura: ") + lang.T(d.ed.ReadOnly))
		return nil
	}
	m.info(lang.T("Formatto…"))
	root, path, text, v, indent := m.root, d.path, d.ed.Buf.String(), d.ed.Buf.Version(), d.ed.Buf.IndentUnit()
	return func() tea.Msg {
		out, tool, err := format.Source(root, path, text, indent)
		return formattedMsg{d, v, out, tool, err}
	}
}

func (m *Model) onFormatted(msg formattedMsg) {
	d := msg.d
	switch {
	case m.docIndex(d) < 0:
	case msg.err != nil && strings.Contains(msg.err.Error(), "\n"):
		m.message = ""
		m.dialog = &dialog{lang.T("Formattazione non riuscita"), msg.err.Error(), nil}
	case msg.err != nil:
		m.fail(lang.T("Formattazione non riuscita: ") + msg.err.Error())
	case d.ed.Buf.Version() != msg.version:
		m.fail(lang.T("Il testo è cambiato durante la formattazione: riprova"))
	case strings.TrimSpace(msg.out) == "" && strings.TrimSpace(d.ed.Buf.String()) != "":
		m.fail(msg.tool + lang.T(" non ha restituito nulla: testo lasciato com'era"))
	default:
		d.ed.Buf.Reload(strings.Split(buffer.NormalizeNewlines(msg.out), "\n"))
		d.ed.Reveal()
		if d.ed.Buf.Version() == msg.version {
			m.info(lang.T("Già formattato (") + msg.tool + ")")
		} else {
			m.info(lang.T("Formattato con ") + msg.tool)
		}
	}
}
