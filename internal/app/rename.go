package app

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/andreadebortoli2/egg/internal/buffer"
	"github.com/andreadebortoli2/egg/internal/lang"
	"github.com/andreadebortoli2/egg/internal/lsp"
	"github.com/andreadebortoli2/egg/internal/workspace"
)

type (
	renameReadyMsg struct {
		seq     int
		d       *doc
		version uint64
		pos     buffer.Pos
		name    string
		err     error
	}
	renamePlanMsg struct {
		seq      int
		old, new string
		client   *lsp.Client
		enc      lsp.Encoding
		files    []renameFile
		err      error
	}
	renamedMsg struct {
		text string
		err  error
	}
)

// renameFile sono le modifiche a un file: d è nil se non è aperto, e allora
// file è il contenuto letto da disco.
type renameFile struct {
	path    string
	d       *doc
	version uint64
	file    buffer.File
	edits   []lsp.TextEdit
}

// liveText è il testo di un file aperto al momento di una richiesta.
type liveText struct {
	d       *doc
	path    string
	version uint64
	lines   []string
}

func (m *Model) liveTexts() []liveText {
	out := make([]liveText, len(m.docs))
	for i, d := range m.docs {
		m.pushText(d)
		out[i] = liveText{d, d.path, d.ed.Buf.Version(), d.ed.Buf.Snapshot()}
	}
	return out
}

func findText(list []liveText, path string) (liveText, bool) {
	i := slices.IndexFunc(list, func(o liveText) bool { return workspace.SamePath(o.path, path) })
	if i < 0 {
		return liveText{}, false
	}
	return list[i], true
}

// feature prepara una richiesta facoltativa, spiegando perché non si può fare.
func (m *Model) feature(what string, has func(lsp.Features) bool) (*doc, *lspDoc, buffer.Pos, string) {
	d, l, p, line := m.request()
	if l == nil {
		return nil, nil, p, ""
	}
	s, _ := lsp.For(d.path)
	switch {
	case !l.client.Ready():
		m.info(s.Name + lang.T(" si sta avviando: riprova tra poco"))
	case !has(l.client.Features()):
		text := s.Name + lang.T(" non sa ") + what
		if s.Name == "intelephense" {
			text += lang.T(": serve la sua licenza a pagamento")
		}
		m.fail(text)
	default:
		return d, l, p, line
	}
	return nil, nil, p, ""
}

func (m *Model) renameSymbol() tea.Cmd {
	d, l, p, line := m.feature(lang.T("rinominare i simboli"), func(f lsp.Features) bool { return f.Rename })
	if l == nil {
		return nil
	}
	if d.ed.ReadOnly != "" {
		m.fail(lang.T("Sola lettura: ") + lang.T(d.ed.ReadOnly))
		return nil
	}
	start, end := wordStart(line, p.Col), p.Col
	for _, r := range line[p.Col:] {
		if !isWord(r) {
			break
		}
		end += len(string(r))
	}
	m.lspSeq++
	msg := renameReadyMsg{seq: m.lspSeq, d: d, version: d.ed.Buf.Version(), pos: p, name: line[start:end]}
	if !l.client.Features().PrepareRename {
		return func() tea.Msg { return msg }
	}
	return m.ask(func(ctx context.Context) tea.Msg {
		rng, name, ok, err := l.client.PrepareRename(l.path, p.Line, line, p.Col).Prepare(ctx)
		switch enc := l.client.Encoding(); {
		case err != nil:
			msg.err = err
		case !ok:
			msg.name = ""
		case name != "":
			msg.name = name
		case rng != nil && rng.Start.Line == p.Line && rng.End.Line == p.Line:
			msg.name = line[enc.ToByte(line, rng.Start.Character):max(enc.ToByte(line, rng.Start.Character), enc.ToByte(line, rng.End.Character))]
		}
		return msg
	})
}

func (m *Model) onRenameReady(msg renameReadyMsg) tea.Cmd {
	switch {
	case msg.seq != m.lspSeq || m.doc() != msg.d || m.overlay != nil || m.dialog != nil || m.changes:
		return nil
	case msg.err != nil:
		m.fail(lang.T("Rinomina: ") + msg.err.Error())
		return nil
	case msg.name == "":
		m.info(lang.T("Qui non c'è un simbolo da rinominare"))
		return nil
	}
	o := m.prompt(lang.T("Rinomina ")+msg.name, msg.name, lang.T("nuovo nome"), func(name string) tea.Cmd {
		if name == "" || name == msg.name {
			return nil
		}
		// i server leggono da disco i file non aperti: prima si salva tutto
		return m.flush(func() tea.Cmd { return m.requestRename(msg, name) })
	})
	o.Input.SelectAll()
	return nil
}

func (m *Model) requestRename(at renameReadyMsg, name string) tea.Cmd {
	l := m.lspDocs[at.d]
	if l == nil || at.d.ed.Buf.Version() != at.version {
		m.fail(lang.T("Il testo è cambiato: riprova"))
		return nil
	}
	m.info(lang.T("Cerco dove rinominare…"))
	open, line, p := m.liveTexts(), at.d.ed.Buf.Line(at.pos.Line), at.pos
	m.lspSeq++
	msg := renamePlanMsg{seq: m.lspSeq, old: at.name, new: name, client: l.client}
	return m.askFor(slowTimeout, func(ctx context.Context) tea.Msg {
		edits, err := l.client.Rename(l.path, p.Line, line, p.Col, name).Edits(ctx)
		msg.enc = l.client.Encoding()
		if err == nil {
			msg.files, err = planRename(open, edits, at.name, msg.enc)
		}
		msg.err = err
		return msg
	})
}

// planRename controlla che ogni modifica cada davvero sul vecchio nome: un
// server con un'idea superata di un file rovinerebbe il testo.
func planRename(open []liveText, edits map[string][]lsp.TextEdit, old string, enc lsp.Encoding) ([]renameFile, error) {
	var out []renameFile
	bare := func(s string) string { return strings.TrimPrefix(s, "$") }
	for path, list := range edits {
		f := renameFile{path: path, edits: list}
		var lines []string
		if o, ok := findText(open, path); ok {
			if o.d.ed.ReadOnly != "" {
				return nil, errors.New(lang.T("sola lettura: ") + path)
			}
			f.d, f.version, lines = o.d, o.version, o.lines
		} else {
			file, err := buffer.Load(path)
			if err == nil && file.ReadOnly != "" {
				err = lang.Error(file.ReadOnly)
			}
			if err != nil {
				return nil, fmt.Errorf("%s: %w", path, err)
			}
			f.file, lines = file, file.Lines
		}
		for _, e := range list {
			s, z := e.Range.Start, e.Range.End
			ok := s.Line == z.Line && s.Line >= 0 && s.Line < len(lines)
			if ok {
				l := lines[s.Line]
				a, b := enc.ToByte(l, s.Character), enc.ToByte(l, z.Character)
				ok = a <= b && strings.EqualFold(bare(l[a:b]), bare(old))
			}
			if !ok {
				return nil, fmt.Errorf(lang.T("%s, riga %d: il server indica un punto dove non c'è «%s». Prova «Riavvia i language server»"), path, s.Line+1, old)
			}
		}
		out = append(out, f)
	}
	slices.SortFunc(out, func(a, b renameFile) int { return strings.Compare(a.path, b.path) })
	return out, nil
}

func (m *Model) onRenamePlan(msg renamePlanMsg) tea.Cmd {
	if msg.seq != m.lspSeq || m.dialog != nil {
		return nil
	}
	if msg.err != nil {
		m.message = ""
		m.dialog = &dialog{lang.T("Rinomina non riuscita"), msg.err.Error(), nil}
		return nil
	}
	n := 0
	var list []string
	for _, f := range msg.files {
		if !underPath(f.path, m.root) {
			m.dialog = &dialog{lang.T("Rinomina non riuscita"), lang.T("Riguarda un file fuori dalla cartella aperta: ") + f.path, nil}
			return nil
		}
		n += len(f.edits)
		list = append(list, fmt.Sprintf("%s  %d", m.rel(f.path), len(f.edits)))
	}
	if n == 0 {
		m.info(lang.T("Niente da rinominare"))
		return nil
	}
	if len(msg.files) == 1 && msg.files[0].d != nil && msg.files[0].d == m.doc() {
		return m.applyRename(msg, n)
	}
	m.message = ""
	m.dialog = &dialog{fmt.Sprintf(lang.T("Rinominare %s in %s?"), msg.old, msg.new),
		plural(n, lang.T("punto"), lang.T("punti")) + " in " + plural(len(list), "file", lang.Pick("file", "files")) + lang.T(". Nei file non aperti ctrl+z non basta per tornare indietro.\n\n") + strings.Join(list, "\n"),
		[]option{{"r", lang.T("rinomina"), func() tea.Cmd { return m.applyRename(msg, n) }}}}
	return nil
}

func (m *Model) applyRename(msg renamePlanMsg, n int) tea.Cmd {
	var closed []renameFile
	for _, f := range msg.files {
		switch {
		case f.d == nil && m.indexOf(f.path) >= 0,
			f.d != nil && (m.docIndex(f.d) < 0 || f.d.path != f.path && !workspace.SamePath(f.d.path, f.path) || f.d.ed.Buf.Version() != f.version):
			m.fail(lang.T("I file sono cambiati nel frattempo: riprova"))
			return nil
		case f.d == nil:
			closed = append(closed, f)
		}
	}
	for _, f := range msg.files {
		if f.d != nil {
			f.d.ed.Buf.Apply(toEdits(f.d.ed.Buf, msg.enc, f.edits))
			f.d.ed.Reveal()
		}
	}
	text := fmt.Sprintf("%s → %s: %s in %s", msg.old, msg.new, plural(n, lang.T("punto"), lang.T("punti")), plural(len(msg.files), "file", lang.Pick("file", "files")))
	return func() tea.Msg {
		if err := writeRename(closed, msg.enc); err != nil {
			return renamedMsg{"", err}
		}
		if len(closed) > 0 {
			paths := make([]string, len(closed))
			for i, f := range closed {
				paths[i] = f.path
			}
			msg.client.FilesChanged(paths)
		}
		return renamedMsg{text, nil}
	}
}

// writeRename scrive i file non aperti; se uno non riesce rimette a posto
// quelli già scritti.
func writeRename(files []renameFile, enc lsp.Encoding) error {
	for i, f := range files {
		b := buffer.New(slices.Clone(f.file.Lines))
		b.Apply(toEdits(b, enc, f.edits))
		stamp, err := buffer.Save(f.path, b.Snapshot(), f.file.Format, f.file.Stamp, false)
		if err != nil {
			err = fmt.Errorf("%s: %w", f.path, err)
			for _, g := range files[:i] {
				if _, e := buffer.Save(g.path, g.file.Lines, g.file.Format, g.file.Stamp, false); e != nil {
					err = fmt.Errorf(lang.T("%w\nnon ripristinato %s: %v"), err, g.path, e)
				}
			}
			return err
		}
		files[i].file.Stamp = stamp
	}
	return nil
}

func (m *Model) onRenamed(msg renamedMsg) tea.Cmd {
	if msg.err != nil {
		m.dialog = &dialog{lang.T("Rinomina non riuscita"), msg.err.Error() + lang.T("\n\nI file non aperti sono rimasti com'erano, salvo quelli indicati qui sopra. In quelli aperti torna indietro con ctrl+z."), nil}
		return nil
	}
	m.info(msg.text)
	return m.loadStatus()
}
