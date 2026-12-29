package app

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/atotto/clipboard"

	"github.com/andreadebortoli2/egg/internal/buffer"
	"github.com/andreadebortoli2/egg/internal/editor"
	"github.com/andreadebortoli2/egg/internal/git"
	"github.com/andreadebortoli2/egg/internal/lang"
	"github.com/andreadebortoli2/egg/internal/tree"
	"github.com/andreadebortoli2/egg/internal/workspace"
)

type (
	failMsg  string
	enterMsg string
	stateMsg struct {
		gen   int
		state workspace.State
		tabs  []loadedMsg
		act   int
		err   error
	}
	loadedMsg struct {
		gen      int
		path     string
		file     buffer.File
		err      error
		at       *buffer.Sel
		activate bool
	}
	savedMsg struct {
		d       *doc
		version uint64
		stamp   buffer.Stamp
		err     error
	}
	reloadedMsg struct {
		d    *doc
		file buffer.File
		err  error
	}
	autosaveMsg struct {
		d       *doc
		version uint64
	}
	hlTickMsg struct {
		d       *doc
		version uint64
	}
	hlMsg struct {
		d       *doc
		version uint64
		hl      *editor.Highlight
	}
	treeMsg struct {
		gen  int
		dirs map[string][]tree.Entry
	}
	ignoredMsg struct {
		gen  int
		list map[string]bool
	}
	repoMsg struct {
		gen  int
		repo *git.Repo
	}
	statusMsg struct {
		gen    int
		status git.Status
		err    error
	}
	diffMsg struct {
		gen, seq int
		path     string
		diff     git.Diff
		err      error
	}
	gitDoneMsg struct {
		gen       int
		name, out string
		err       error
		then      func() tea.Cmd
	}
	tickMsg struct{}
	pollMsg struct {
		gen   int
		docs  []diskState
		stamp string
	}
	diskState struct {
		d       *doc
		was     buffer.Stamp
		changed bool
		file    buffer.File
		err     error
	}
	pasteMsg string
)

func (m *Model) loadState() tea.Cmd {
	gen, root, file, extra := m.gen, m.root, m.stateFile, m.openFile
	m.openFile = ""
	return func() tea.Msg {
		s, err := workspace.Load(file)
		msg := stateMsg{gen: gen, state: s, err: err}
		r, _ := s.Find(root)
		for i, t := range r.Tabs {
			p := t.Path
			if !filepath.IsAbs(p) {
				p = filepath.Join(root, filepath.FromSlash(p))
			}
			f, err := buffer.Open(p)
			if err != nil {
				continue // il file non c'è più
			}
			if i == r.Active {
				msg.act = len(msg.tabs)
			}
			at := buffer.Pos{Line: t.Line, Col: t.Col}
			msg.tabs = append(msg.tabs, loadedMsg{path: p, file: f, at: &buffer.Sel{Anchor: at, Head: at}})
		}
		if extra != "" {
			f, err := buffer.Open(extra)
			msg.tabs = append(msg.tabs, loadedMsg{path: extra, file: f, err: err})
			msg.act = len(msg.tabs) - 1
		}
		return msg
	}
}

func (m *Model) loadTree() tea.Cmd {
	gen, root, dirs := m.gen, m.root, m.tree.Expanded()
	return func() tea.Msg { return treeMsg{gen, tree.Load(root, dirs)} }
}

// loadIgnored cerca quali voci dell'albero sono ignorate da git.
func (m *Model) loadIgnored(dirs map[string][]tree.Entry) tea.Cmd {
	if m.repo == nil {
		return nil
	}
	gen, root := m.gen, m.root
	return func() tea.Msg {
		list, err := tree.Ignored(root, dirs, func(paths []string) (map[string]bool, error) {
			return git.Ignored(root, paths)
		})
		if err != nil {
			return nil // l'albero resta com'era
		}
		return ignoredMsg{gen, list}
	}
}

func (m *Model) findRepo() tea.Cmd {
	gen, root := m.gen, m.root
	return func() tea.Msg { return repoMsg{gen, git.Open(root)} }
}

// loadStatus aggiorna lo stato git, una richiesta alla volta.
func (m *Model) loadStatus() tea.Cmd {
	if m.repo == nil {
		return nil
	}
	if m.statusRun {
		m.statusReq = true
		return nil
	}
	m.statusRun = true
	gen, repo := m.gen, m.repo
	return func() tea.Msg {
		s, err := repo.Status()
		return statusMsg{gen, s, err}
	}
}

func (m *Model) loadDiff() tea.Cmd {
	m.diffSeq++
	if m.diff.OnCommits {
		return m.loadDetail()
	}
	f, ok := m.diff.Selected()
	if !ok || m.repo == nil {
		m.diff.SetDiff("", git.Diff{}, nil)
		return nil
	}
	gen, seq, repo := m.gen, m.diffSeq, m.repo
	return func() tea.Msg {
		d, err := repo.Diff(f)
		return diffMsg{gen, seq, f.Path, d, err}
	}
}

func (m *Model) refresh() tea.Cmd {
	return tea.Batch(m.loadTree(), m.loadStatus(), m.poll())
}

func (m *Model) tick() tea.Cmd {
	return tea.Tick(pollEvery, func(time.Time) tea.Msg { return tickMsg{} })
}

// poll controlla se i file aperti e la cartella .git sono cambiati. Un
// controllo periodico non tiene aperte le cartelle, cosa che su Windows
// impedirebbe di rinominarle dal terminale.
func (m *Model) poll() tea.Cmd {
	if m.polling {
		return nil
	}
	m.polling = true
	gen, repo := m.gen, m.repo
	var docs []diskState
	for _, d := range m.docs {
		if !d.saving {
			docs = append(docs, diskState{d: d, was: d.stamp})
		}
	}
	paths := make([]string, len(docs))
	for i := range docs {
		paths[i] = docs[i].d.path
	}
	return func() tea.Msg {
		for i := range docs {
			s := &docs[i]
			s.changed, s.err = buffer.Changed(paths[i], s.was)
			if s.changed && s.err == nil {
				s.file, s.err = buffer.Open(paths[i])
			}
		}
		stamp := ""
		if repo != nil {
			for _, n := range []string{"index", "HEAD", "FETCH_HEAD"} {
				if info, err := os.Stat(filepath.Join(repo.Root, ".git", n)); err == nil {
					stamp += fmt.Sprint(info.ModTime().UnixNano(), ";")
				}
			}
		}
		return pollMsg{gen, docs, stamp}
	}
}

func (m *Model) onPoll(msg pollMsg) tea.Cmd {
	m.polling = false
	if msg.gen != m.gen {
		return nil
	}
	var cmds []tea.Cmd
	for _, s := range msg.docs {
		d := s.d
		if d.saving || d.stamp != s.was || d.conflict || m.docIndex(d) < 0 {
			continue
		}
		switch {
		case !s.changed:
			d.missing = 0
		case errors.Is(s.err, fs.ErrNotExist):
			// alcuni programmi eliminano e ricreano il file: si aspetta
			// il controllo successivo
			if d.missing++; d.missing < 2 {
				continue
			}
			if d.dirty() {
				d.conflict = true
				m.askSave(d)
				continue
			}
			m.removeDoc(d)
			m.info(lang.T("Chiuso ") + m.rel(d.path) + lang.T(": non esiste più"))
		case s.err != nil: // bloccato da un altro programma, si riprova
		case d.dirty():
			d.conflict = true
			m.askSave(d)
		default:
			cmds = append(cmds, m.setFile(d, s.file))
		}
	}
	m.polls++
	if msg.stamp != m.gitStamp || m.polls%slowPoll == 0 {
		m.gitStamp = msg.stamp
		cmds = append(cmds, m.loadStatus())
	}
	return tea.Batch(cmds...)
}

func (m *Model) docIndex(d *doc) int {
	for i, x := range m.docs {
		if x == d {
			return i
		}
	}
	return -1
}

func (m *Model) onSaved(msg savedMsg) tea.Cmd {
	d := msg.d
	d.saving = false
	if msg.err != nil {
		m.pending, m.quitting = nil, false
		if errors.Is(msg.err, buffer.ErrConflict) {
			d.conflict = true
		} else {
			d.saveErr = msg.err.Error()
		}
		if m.docIndex(d) >= 0 {
			m.askSave(d)
		}
		return nil
	}
	d.stamp, d.saved, d.saveErr, d.conflict = msg.stamp, msg.version, "", false
	if d.dirty() && m.pending != nil {
		return m.save(d, false)
	}
	return tea.Batch(m.runPending(), m.loadStatus())
}

// watch avvia i timer di salvataggio e colorazione dopo una modifica.
func (m *Model) watch() tea.Cmd {
	var cmds []tea.Cmd
	for _, d := range m.docs {
		v := d.ed.Buf.Version()
		if d.hlFirst {
			d.hlFirst = false
			cmds = append(cmds, m.colorize(d))
		}
		if v == d.seen {
			continue
		}
		d.seen = v
		if d.dirty() {
			cmds = append(cmds, tea.Tick(autosaveDelay, func(time.Time) tea.Msg { return autosaveMsg{d, v} }))
		}
		cmds = append(cmds, tea.Tick(highlightDelay, func(time.Time) tea.Msg { return hlTickMsg{d, v} }))
	}
	return tea.Batch(cmds...)
}

func (m *Model) colorize(d *doc) tea.Cmd {
	if d.binary {
		return m.describe(d)
	}
	if d.hlBusy {
		return nil
	}
	d.hlBusy = true
	path, lines, v := d.path, d.ed.Buf.Snapshot(), d.ed.Buf.Version()
	return func() tea.Msg { return hlMsg{d, v, editor.Colorize(path, lines)} }
}

// ---- git ----

// runGit salva i file, esegue un'operazione e aggiorna tutto.
func (m *Model) runGit(name string, f func(*git.Repo) (string, error), then func() tea.Cmd) tea.Cmd {
	if m.repo == nil {
		m.fail(lang.T("Questa cartella non è una repository git"))
		return nil
	}
	if m.busy != "" {
		m.fail(lang.T("Aspetta: ") + m.busy + lang.T(" in corso"))
		return nil
	}
	return m.flush(func() tea.Cmd {
		m.busy = name
		gen, repo := m.gen, m.repo
		return func() tea.Msg {
			out, err := f(repo)
			return gitDoneMsg{gen, name, out, err, then}
		}
	})
}

func (m *Model) onGitDone(msg gitDoneMsg) tea.Cmd {
	m.busy = ""
	if msg.err != nil {
		text := msg.err.Error()
		if strings.Contains(text, "CONFLICT") {
			text += lang.T("\n\nCi sono conflitti: apri i file con la U, scegli cosa tenere, poi stage e commit. Per rinunciare, git status nel terminale indica come annullare.")
			if strings.HasPrefix(msg.name, "Stash") {
				text += lang.T(" Lo stash resta nell'elenco.")
			}
		}
		m.dialog = &dialog{msg.name + lang.T(" non riuscito"), text, nil}
	} else {
		lines := strings.Split(strings.TrimSpace(msg.out), "\n")
		text := msg.name + lang.T(" completato")
		if last := strings.TrimSpace(lines[len(lines)-1]); last != "" {
			text += ": " + last
		}
		m.info(text)
	}
	if msg.gen != m.gen {
		return nil
	}
	if msg.err == nil && (strings.HasPrefix(msg.name, "Pull") || msg.name == "Checkout" || strings.HasPrefix(msg.name, "Stash")) {
		m.restartLSP() // i file chiusi sono cambiati senza che i server lo sappiano
	}
	cmd := m.refresh()
	if msg.err == nil && msg.then != nil {
		cmd = tea.Batch(cmd, msg.then())
	}
	return cmd
}

// ---- appunti ----

// kept è l'ultimo testo copiato quando gli appunti del sistema non rispondono:
// su Linux serve un programma come xclip, che può mancare.
var kept atomic.Pointer[string]

func copyText(s string) tea.Cmd {
	if s == "" {
		return nil
	}
	return func() tea.Msg {
		err := clipboard.WriteAll(s)
		if err == nil {
			kept.Store(nil)
			return nil
		}
		if runtime.GOOS == "windows" {
			return failMsg(lang.T("Copia non riuscita: ") + err.Error())
		}
		kept.Store(&s)
		// alcuni terminali sanno scrivere negli appunti al posto nostro
		return tea.Sequence(tea.SetClipboard(s), func() tea.Msg {
			return failMsg(lang.T("Copiato in egg. Se altrove non si incolla, installa wl-clipboard o xclip"))
		})()
	}
}

func readClipboard() tea.Msg {
	s, err := clipboard.ReadAll()
	if err == nil {
		return pasteMsg(s)
	}
	if k := kept.Load(); k != nil {
		return pasteMsg(*k)
	}
	if clipboard.Unsupported {
		return failMsg(lang.T("Incolla con la scorciatoia del terminale, oppure installa wl-clipboard o xclip"))
	}
	return nil // appunti vuoti o senza testo
}
