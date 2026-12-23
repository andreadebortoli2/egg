package app

import (
	"bytes"
	"path/filepath"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/andreadebortoli2/egg/internal/buffer"
)

const (
	marksDelay = 120 * time.Millisecond
	maxMarked  = 200000 // righe
)

// gitBase è il file com'è nell'ultimo commit.
type gitBase struct {
	head, path string   // commit e file per cui vale
	lines      []string // nil se il commit non lo contiene
	busy       bool
	comparing  bool
	version    uint64 // testo a cui sono aggiornati i segni
	marked     bool
}

type (
	baseMsg struct {
		d          *doc
		head, path string
		lines      []string
	}
	marksTickMsg struct{ d *doc }
	marksMsg     struct {
		d          *doc
		head, path string
		version    uint64
		marks      []buffer.Mark
	}
)

// trackMarks tiene aggiornati i segni delle righe modificate nel file
// visibile: legge l'originale quando cambia il commit e confronta, fuori da
// Update, poco dopo ogni modifica.
func (m *Model) trackMarks() tea.Cmd {
	d := m.doc()
	if d == nil || d.binary || m.repo == nil || m.st.Head == "" || d.base.busy {
		return nil
	}
	b := &d.base
	if b.head != m.st.Head || b.path != d.path {
		rel, err := filepath.Rel(m.repo.Root, d.path)
		if err != nil || !filepath.IsLocal(rel) {
			return nil
		}
		b.busy = true
		repo, head, path := m.repo, m.st.Head, d.path
		return func() tea.Msg {
			msg := baseMsg{d: d, head: head, path: path}
			data, err := repo.Blob(head, filepath.ToSlash(rel))
			// di un file in Git LFS il commit contiene solo un riferimento
			if err != nil || bytes.HasPrefix(data, []byte("version https://git-lfs")) {
				return msg
			}
			if f, err := buffer.Decode(data); err == nil && f.ReadOnly == "" {
				msg.lines = trimCR(f.Lines)
			}
			return msg
		}
	}
	if b.lines == nil || b.comparing || b.marked && b.version == d.ed.Buf.Version() || d.ed.Buf.LineCount() > maxMarked {
		return nil
	}
	b.comparing = true
	if !b.marked { // il primo confronto non aspetta
		return m.compare(d)
	}
	return tea.Tick(marksDelay, func(time.Time) tea.Msg { return marksTickMsg{d} })
}

func (m *Model) onBase(msg baseMsg) {
	b := &msg.d.base
	b.busy, b.marked = false, false
	b.head, b.path, b.lines = msg.head, msg.path, msg.lines
	if b.lines == nil {
		msg.d.ed.SetMarks(nil)
	}
}

func (m *Model) compare(d *doc) tea.Cmd {
	b := &d.base
	head, path, old, lines, version := b.head, b.path, b.lines, d.ed.Buf.Snapshot(), d.ed.Buf.Version()
	return func() tea.Msg { return marksMsg{d, head, path, version, buffer.Changes(old, trimCR(lines))} }
}

func (m *Model) onMarks(msg marksMsg) {
	b := &msg.d.base
	b.comparing = false
	if b.head != msg.head || b.path != msg.path || b.lines == nil {
		return
	}
	b.version, b.marked = msg.version, true
	msg.d.ed.SetMarks(msg.marks)
}

// trimCR toglie i ritorni a capo rimasti nei file con a capo misti: git non li
// conta come modifiche.
func trimCR(lines []string) []string {
	for i, s := range lines {
		if strings.HasSuffix(s, "\r") {
			lines[i] = s[:len(s)-1]
		}
	}
	return lines
}
