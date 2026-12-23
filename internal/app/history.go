package app

import (
	"path/filepath"

	tea "charm.land/bubbletea/v2"

	"github.com/andreadebortoli2/egg/internal/buffer"
	"github.com/andreadebortoli2/egg/internal/editor"
	"github.com/andreadebortoli2/egg/internal/git"
	"github.com/andreadebortoli2/egg/internal/lang"
	"github.com/andreadebortoli2/egg/internal/palette"
	"github.com/andreadebortoli2/egg/internal/trash"
	"github.com/andreadebortoli2/egg/internal/workspace"
)

// logPage è quanti commit si leggono alla volta.
var logPage = 100

type (
	logMsg struct {
		gen, seq int
		list     []git.Commit
		more     bool
		err      error
	}
	detailMsg struct {
		gen, seq int
		hash     string
		detail   git.Detail
		err      error
	}
)

// openChanges mostra le modifiche, o i commit: di tutta la repo o di un file.
func (m *Model) openChanges(commits bool, history string) tea.Cmd {
	if m.repo == nil {
		m.fail(lang.T("Questa cartella non è una repository git"))
		return nil
	}
	m.changes, m.finding, m.showSidebar = true, false, true
	m.diff.OnCommits, m.diff.Inside = commits, false
	var log tea.Cmd
	if m.diff.History != history {
		log = m.setHistory(history)
	}
	if d := m.doc(); d != nil {
		d.ed.SetFind("", buffer.FindOptions{})
		for _, f := range m.st.Files {
			if workspace.SamePath(m.gitPath(f), d.path) {
				m.diff.Select(f.Path)
			}
		}
	}
	return tea.Batch(m.saveAll(), m.loadStatus(), m.loadDiff(), log)
}

func (m *Model) setHistory(path string) tea.Cmd {
	m.diff.SetHistory(path)
	return tea.Batch(m.loadLog(false), m.loadDiff())
}

func (m *Model) fileHistory() tea.Cmd {
	p := m.currentPath()
	if f, ok := m.diff.Selected(); m.changes && ok {
		p = m.gitPath(f)
	}
	if p == "" || m.repo == nil {
		m.fail(lang.T("Nessun file scelto"))
		return nil
	}
	rel := (&Model{root: m.repo.Root}).rel(m.abs(p))
	if filepath.IsAbs(rel) {
		m.fail(lang.T("Il file non è in questa repository"))
		return nil
	}
	return m.openChanges(true, rel)
}

// loadLog rilegge i commit; more ne chiede una pagina in più.
func (m *Model) loadLog(more bool) tea.Cmd {
	if m.repo == nil {
		return nil
	}
	n := max(1, (len(m.diff.Commits)+logPage-1)/logPage) * logPage
	if more {
		n += logPage
	}
	m.logSeq++
	m.logBusy, m.logHead = true, m.st.Head
	gen, seq, repo, path := m.gen, m.logSeq, m.repo, m.diff.History
	return func() tea.Msg {
		list, err := repo.Log(path, n)
		return logMsg{gen, seq, list, len(list) >= n, err}
	}
}

// moreLog carica altri commit quando si arriva in fondo.
func (m *Model) moreLog() tea.Cmd {
	if m.logBusy || !m.logMore || !m.diff.NearEnd() {
		return nil
	}
	return m.loadLog(true)
}

func (m *Model) onLog(msg logMsg) tea.Cmd {
	if msg.gen != m.gen || msg.seq != m.logSeq {
		return nil
	}
	m.logBusy = false
	if msg.err != nil {
		m.fail(lang.T("Cronologia: ") + msg.err.Error())
		return nil
	}
	m.diff.SetCommits(msg.list)
	m.logMore = msg.more
	more := m.moreLog() // in una finestra alta una pagina può non bastare
	if m.changes && m.diff.OnCommits {
		return tea.Batch(more, m.loadDiff())
	}
	return more
}

func (m *Model) loadDetail() tea.Cmd {
	c, ok := m.diff.Commit()
	if !ok || m.repo == nil {
		m.diff.SetDiff("", git.Diff{}, nil)
		return nil
	}
	if m.diff.Showing(c.Hash) {
		return nil
	}
	gen, seq, repo := m.gen, m.diffSeq, m.repo
	return func() tea.Msg {
		d, err := repo.Show(c.Hash)
		return detailMsg{gen, seq, c.Hash, d, err}
	}
}

// ---- annulla modifiche ----

func (m *Model) askDiscard(f git.File) {
	text, label := f.Path+lang.T(" tornerà com'era nell'ultimo commit. Le sue modifiche, anche quelle in stage, andranno perse."), lang.T("scarta le modifiche")
	if f.New() {
		where := lang.T("verrà spostato nel Cestino.")
		if trash.Permanent {
			where = lang.T("verrà eliminato in modo definitivo.")
		}
		text, label = f.Path+lang.T(" non è nell'ultimo commit: ")+where, lang.T("elimina il file")
		if f.Orig != "" && f.Index == 'R' {
			text, label = f.Path+lang.T(" tornerà a chiamarsi ")+f.Orig+lang.T(", com'era nell'ultimo commit. Il file con il nome nuovo ")+where, lang.T("scarta le modifiche")
		}
	}
	m.dialog = &dialog{lang.T("Scartare le modifiche?"), text, []option{{lang.Pick("s", "d"), label, func() tea.Cmd {
		full := m.gitPath(f)
		return m.runGit(lang.T("Ripristino"), func(r *git.Repo) (string, error) { return f.Path, r.Discard(f, trash.Remove) }, func() tea.Cmd {
			if i := m.indexOf(full); i >= 0 && f.New() {
				m.removeDoc(m.docs[i])
			}
			return nil
		})
	}}}}
}

// ---- stash ----

func (m *Model) askStash() tea.Cmd {
	o := m.prompt(lang.T("Metti da parte le modifiche"), "", lang.T("descrizione, facoltativa"), func(msg string) tea.Cmd {
		return m.runGit("Stash", func(r *git.Repo) (string, error) {
			_, err := r.StashPush(msg)
			return lang.T("modifiche messe da parte"), err
		}, nil)
	})
	o.Note = lang.T("I file tornano all'ultimo commit; quelli nuovi vengono messi da parte anche loro")
	return nil
}

func (m *Model) pickStash() tea.Cmd {
	if m.repo == nil {
		return nil
	}
	p := palette.New(lang.T("Riprendi le modifiche messe da parte"), "")
	p.Hint, p.Note = lang.T("filtra"), lang.T("Leggo gli stash…")
	m.show(p, func(it palette.Item, ok bool) tea.Cmd {
		if !ok {
			return nil
		}
		s := it.Value.(git.Stash)
		return m.runGit("Stash", func(r *git.Repo) (string, error) { _, err := r.StashPop(s); return lang.T("modifiche riprese"), err }, nil)
	})
	seq, repo := m.seq, m.repo
	return func() tea.Msg {
		list, err := repo.Stashes()
		if err != nil {
			return itemsMsg{seq, nil, err.Error()}
		}
		items := make([]palette.Item, len(list))
		for i, s := range list {
			items[i] = palette.Item{Label: s.Message, Detail: s.Date.Format(lang.T("02/01/2006 15:04")), Value: s}
		}
		note := ""
		if len(items) == 0 {
			note = lang.T("Niente messo da parte")
		}
		return itemsMsg{seq, items, note}
	}
}

// ---- commenti ----

func (m *Model) comment(off bool) {
	d := m.doc()
	b := d.ed.Buf
	start, _ := b.Sels()[0].Range()
	open, end, ok := editor.CommentMarks(d.path, b.Snapshot(), start.Line)
	switch {
	case !ok:
		m.fail(lang.T("Non so come si commentano i file ") + filepath.Base(d.path))
	case off:
		b.Uncomment(open, end)
	default:
		b.ToggleComment(open, end)
	}
}
