package app

import (
	"cmp"
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/andreadebortoli2/egg/internal/buffer"
	"github.com/andreadebortoli2/egg/internal/editor"
	"github.com/andreadebortoli2/egg/internal/lang"
	"github.com/andreadebortoli2/egg/internal/lsp"
	"github.com/andreadebortoli2/egg/internal/palette"
	"github.com/andreadebortoli2/egg/internal/search"
	"github.com/andreadebortoli2/egg/internal/theme"
)

// maxLSP limita i file mandati ai server: a ogni modifica parte tutto il testo.
const maxLSP = 2 << 20

const (
	lspTimeout  = 10 * time.Second
	slowTimeout = time.Minute // ricerche in tutto il progetto
)

// lspDoc è un file aperto presso un server.
type lspDoc struct {
	client  *lsp.Client
	path    string
	version uint64
	saved   uint64
}

type jump struct {
	path string
	sel  buffer.Sel
}

type (
	lspEventMsg struct {
		event lsp.Event
		ok    bool
	}
	completionMsg struct {
		seq        int
		d          *doc
		version    uint64
		pos        buffer.Pos
		items      []lsp.CompletionItem
		incomplete bool
		enc        lsp.Encoding
		err        error
		manual     bool
	}
	resolvedMsg struct {
		d       *doc
		version uint64
		line    int
		enc     lsp.Encoding
		edits   []lsp.TextEdit
	}
	hoverMsg struct {
		seq  int
		text string
		err  error
	}
	target struct {
		jump
		line string
		end  int // fine in byte del nome, sulla stessa riga
	}
	definitionMsg struct {
		seq  int
		uses string // nome di cui sono gli utilizzi; vuoto per le definizioni
		list []target
		err  error
	}
)

// EnableLSP accende i language server; senza, egg funziona lo stesso.
func (m *Model) EnableLSP() { m.lsp = lsp.NewManager() }

// Close ferma i processi avviati da egg.
func (m *Model) Close() {
	if m.lsp != nil {
		m.lsp.Close()
	}
}

func (m *Model) waitLSP() tea.Cmd {
	if m.lsp == nil {
		return nil
	}
	mgr := m.lsp
	return func() tea.Msg {
		e, ok := mgr.Next()
		return lspEventMsg{e, ok}
	}
}

func (m *Model) resetLSP() {
	m.lspDocs = map[*doc]*lspDoc{}
	m.comp, m.hover, m.jumps = nil, "", nil
	if m.lsp != nil {
		m.lsp.Reset(m.root)
	}
}

// restartLSP riparte da capo, dopo un checkout o su richiesta.
func (m *Model) restartLSP() {
	jumps := m.jumps
	m.resetLSP()
	m.jumps = jumps
	for _, d := range m.docs {
		d.ed.SetDiags(nil)
	}
}

// syncLSP allinea i server ai file aperti: apre quello attivo, chiude quelli
// chiusi o rinominati e segnala i salvataggi.
func (m *Model) syncLSP() {
	if m.lsp == nil {
		return
	}
	for d, l := range m.lspDocs {
		if m.docIndex(d) < 0 || l.path != d.path {
			l.client.DidClose(l.path)
			delete(m.lspDocs, d)
			d.ed.SetDiags(nil)
		} else if l.saved != d.saved && !d.dirty() {
			m.pushText(d)
			l.saved = d.saved
			l.client.DidSave(l.path)
		}
	}
	d := m.doc()
	if d == nil || m.lspDocs[d] != nil || d.ed.ReadOnly != "" || d.stamp.Size > maxLSP {
		return
	}
	c := m.lsp.Client(d.path)
	if c == nil {
		return
	}
	v := d.ed.Buf.Version()
	c.DidOpen(d.path, v, d.ed.Buf.String())
	m.lspDocs[d] = &lspDoc{c, d.path, v, d.saved}
}

// pushText manda il testo attuale, se il server ne ha uno vecchio.
func (m *Model) pushText(d *doc) *lspDoc {
	l := m.lspDocs[d]
	if l != nil && l.version != d.ed.Buf.Version() {
		l.version = d.ed.Buf.Version()
		l.client.DidChange(l.path, l.version, d.ed.Buf.String())
	}
	return l
}

func (m *Model) onLSP(msg lspEventMsg) tea.Cmd {
	if !msg.ok {
		return nil
	}
	e := msg.event
	if m.lsp.Accept(e) {
		switch {
		case e.Err != nil:
			for d := range m.lspDocs {
				if s, _ := lsp.For(d.path); s == e.Server {
					delete(m.lspDocs, d)
					d.ed.SetDiags(nil)
				}
			}
			if e.Err == lsp.ErrMissing {
				m.info(e.Server.Name + lang.T(" non è installato: ") + e.Server.Install)
			} else {
				m.fail(e.Server.Name + ": " + e.Err.Error())
			}
		case e.Path != "":
			if i := m.indexOf(e.Path); i >= 0 {
				m.setDiags(m.docs[i], e)
			}
		}
	}
	return m.waitLSP()
}

func (m *Model) setDiags(d *doc, e lsp.Event) {
	b := d.ed.Buf
	var out []editor.Diag
	for _, x := range e.Diagnostics {
		l := x.Range.Start.Line
		if l < 0 || l >= b.LineCount() {
			continue
		}
		s := b.Line(l)
		start, end := e.Enc.ToByte(s, x.Range.Start.Character), len(s)
		if x.Range.End.Line == l {
			end = e.Enc.ToByte(s, x.Range.End.Character)
		}
		if start == end { // un punto solo: si allarga per vederlo
			if end < len(s) {
				n, _ := buffer.NextCluster(s[end:], 0)
				end += n
			} else if start > 0 {
				_, n := utf8.DecodeLastRuneInString(s[:start])
				start -= n
			}
		}
		sev := x.Severity
		if sev == 0 {
			sev = 1
		}
		out = append(out, editor.Diag{Line: l, Start: start, End: end, Severity: sev, Message: x.Message})
	}
	d.ed.SetDiags(out)
}

// request prepara una richiesta sul cursore; nil se non c'è un server.
func (m *Model) request() (*doc, *lspDoc, buffer.Pos, string) {
	d := m.doc()
	if d == nil {
		return nil, nil, buffer.Pos{}, ""
	}
	l := m.pushText(d)
	if l == nil {
		if m.lsp != nil {
			if s, _ := lsp.For(d.path); s == nil {
				m.fail(lang.T("Nessun language server per questo tipo di file"))
			} else {
				m.fail(s.Name + lang.T(" non è disponibile: ") + s.Install)
			}
		}
		return nil, nil, buffer.Pos{}, ""
	}
	p := d.ed.Buf.Primary().Head
	return d, l, p, d.ed.Buf.Line(p.Line)
}

// ---- completamento ----

type choice struct {
	lsp.CompletionItem
	insert string
	filter string
	start  int // inizio in byte del testo da sostituire
	after  int // byte da sostituire dopo il cursore
}

type completion struct {
	d          *doc
	line       int
	start      int // dove comincia la parola
	items      []choice
	shown      []int
	sel, top   int
	incomplete bool
	enc        lsp.Encoding
	client     *lsp.Client
}

const compRows = 8

func isWord(r rune) bool { return r == '_' || r == '$' || unicode.IsLetter(r) || unicode.IsDigit(r) }

func wordStart(s string, col int) int {
	for col > 0 {
		r, n := utf8.DecodeLastRuneInString(s[:col])
		if !isWord(r) {
			break
		}
		col -= n
	}
	return col
}

// afterTyping aggiorna il completamento dopo un tasto nell'editor.
func (m *Model) afterTyping(k tea.KeyPressMsg, before uint64) tea.Cmd {
	d := m.doc()
	if m.lsp == nil || d == nil || d.ed.Buf.Version() == before {
		m.comp = nil
		return nil
	}
	name := k.String()
	if k.Text == "" && name != "backspace" {
		m.comp = nil
		return nil
	}
	if m.comp != nil {
		m.filterCompletion()
	}
	if k.Text == "" {
		return nil
	}
	l := m.lspDocs[d]
	if l == nil {
		return nil
	}
	r, _ := utf8.DecodeRuneInString(k.Text)
	trigger := ""
	switch {
	case l.client.Triggers(k.Text):
		m.comp = nil
		trigger = k.Text
	case !isWord(r) || unicode.IsDigit(r) && m.comp == nil:
		m.comp = nil
		return nil
	case m.comp != nil && !m.comp.incomplete:
		return nil
	}
	return m.complete(trigger, false)
}

func (m *Model) complete(trigger string, manual bool) tea.Cmd {
	if m.lsp == nil {
		return nil
	}
	d, l, p, line := m.request()
	if l == nil {
		return nil
	}
	m.lspSeq++
	msg := completionMsg{seq: m.lspSeq, d: d, version: d.ed.Buf.Version(), pos: p, manual: manual}
	return m.ask(func(ctx context.Context) tea.Msg {
		msg.items, msg.incomplete, msg.err = l.client.Completion(l.path, p.Line, line, p.Col, trigger).Completion(ctx)
		msg.enc = l.client.Encoding()
		return msg
	})
}

// ask esegue una richiesta annullando quella precedente.
func (m *Model) ask(f func(context.Context) tea.Msg) tea.Cmd { return m.askFor(lspTimeout, f) }

func (m *Model) askFor(limit time.Duration, f func(context.Context) tea.Msg) tea.Cmd {
	if m.lspCancel != nil {
		m.lspCancel()
	}
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	m.lspCancel = cancel
	return func() tea.Msg {
		defer cancel()
		return f(ctx)
	}
}

func (m *Model) onCompletion(msg completionMsg) {
	d := m.doc()
	if msg.seq != m.lspSeq || d != msg.d || m.focus != onEditor || m.changes || m.overlay != nil || m.finding || m.dialog != nil {
		return
	}
	if msg.err != nil {
		if msg.manual {
			m.fail(lang.T("Completamento: ") + msg.err.Error())
		}
		return
	}
	p := d.ed.Buf.Primary().Head
	line := d.ed.Buf.Line(p.Line)
	// nel frattempo si può aver scritto altro, ma nella stessa parola
	if p.Line != msg.pos.Line || p.Col < msg.pos.Col || wordStart(line, p.Col) > msg.pos.Col {
		return
	}
	c := &completion{d: d, line: p.Line, start: wordStart(line, msg.pos.Col), incomplete: msg.incomplete, enc: msg.enc}
	if l := m.lspDocs[d]; l != nil {
		c.client = l.client
	}
	for _, it := range msg.items {
		ch := choice{CompletionItem: it, insert: cmp.Or(it.InsertText, it.Label), filter: cmp.Or(it.FilterText, it.Label), start: c.start}
		if e := it.TextEdit; e != nil && e.Range.Start.Line == p.Line && e.Range.End.Line == p.Line {
			ch.insert = e.NewText
			ch.start = min(msg.enc.ToByte(line, e.Range.Start.Character), msg.pos.Col)
			// la fine si riferisce al testo di quando è partita la richiesta
			ch.after = max(0, msg.enc.ToByte(line, e.Range.End.Character)-msg.pos.Col)
			if p.Col != msg.pos.Col {
				ch.after = 0
			}
		}
		ch.insert = buffer.NormalizeNewlines(ch.insert)
		c.items = append(c.items, ch)
	}
	slices.SortStableFunc(c.items, func(a, b choice) int {
		return strings.Compare(cmp.Or(a.SortText, a.Label), cmp.Or(b.SortText, b.Label))
	})
	m.comp = c
	m.filterCompletion()
	if m.comp == nil && msg.manual {
		m.info(lang.T("Nessun suggerimento"))
	}
}

// filterCompletion tiene le voci compatibili con ciò che è scritto; le
// corrispondenze dall'inizio vengono prima.
func (m *Model) filterCompletion() {
	c := m.comp
	p := c.d.ed.Buf.Primary().Head
	if m.doc() != c.d || p.Line != c.line || p.Col < c.start {
		m.comp = nil
		return
	}
	line := c.d.ed.Buf.Line(p.Line)
	var exact, prefix, loose []int
	for i, it := range c.items {
		if it.start > p.Col {
			continue
		}
		typed := strings.ToLower(line[it.start:p.Col])
		f := strings.ToLower(it.filter)
		// alcuni server filtrano senza il $ iniziale delle variabili
		if !strings.HasPrefix(f, "$") {
			typed = strings.TrimPrefix(typed, "$")
		}
		switch {
		case typed == f:
			exact = append(exact, i)
		case strings.HasPrefix(f, typed):
			prefix = append(prefix, i)
		case subsequence(f, typed):
			loose = append(loose, i)
		}
	}
	c.shown = append(append(exact, prefix...), loose...)
	c.sel, c.top = 0, 0
	// una sola voce già scritta per intero darebbe solo fastidio con invio
	if len(c.shown) == 0 || len(c.shown) == 1 && line[c.items[c.shown[0]].start:p.Col] == c.items[c.shown[0]].insert {
		m.comp = nil
	}
}

func subsequence(s, q string) bool {
	for _, r := range q {
		i := strings.IndexRune(s, r)
		if i < 0 {
			return false
		}
		s = s[i+utf8.RuneLen(r):]
	}
	return true
}

// completionKey gestisce i tasti mentre l'elenco è aperto.
func (m *Model) completionKey(name string) (tea.Cmd, bool) {
	c := m.comp
	move := func(d int) {
		c.sel = (c.sel + d + len(c.shown)) % len(c.shown)
		c.top = max(min(c.top, c.sel), c.sel-compRows+1)
	}
	switch name {
	case "up":
		move(-1)
	case "down":
		move(1)
	case "esc":
		m.comp = nil
	case "enter", "tab":
		return m.accept(), true
	default:
		return nil, false
	}
	return nil, true
}

func toEdits(b *buffer.Buffer, enc lsp.Encoding, in []lsp.TextEdit) []buffer.Edit {
	pos := func(p lsp.Position) buffer.Pos {
		if p.Line < 0 || p.Line >= b.LineCount() {
			return buffer.Pos{Line: p.Line} // Apply lo riporta nei limiti
		}
		return buffer.Pos{Line: p.Line, Col: enc.ToByte(b.Line(p.Line), p.Character)}
	}
	out := make([]buffer.Edit, len(in))
	for i, e := range in {
		out[i] = buffer.Edit{Start: pos(e.Range.Start), End: pos(e.Range.End), Text: e.NewText}
	}
	return out
}

func (m *Model) accept() tea.Cmd {
	c := m.comp
	m.comp = nil
	it := c.items[c.shown[c.sel]]
	b := c.d.ed.Buf
	p := b.Primary().Head
	b.Complete(p.Col-it.start, it.after, it.insert, toEdits(b, c.enc, it.Additional))
	c.d.ed.Reveal()
	if len(it.Additional) > 0 || c.client == nil || !c.client.CanResolve() {
		return nil
	}
	d, v, line, client := c.d, b.Version(), b.Primary().Head.Line, c.client
	return m.ask(func(ctx context.Context) tea.Msg {
		full, err := client.Resolve(it.CompletionItem).Item(ctx)
		if err != nil {
			return nil
		}
		return resolvedMsg{d, v, line, c.enc, full.Additional}
	})
}

// onResolved aggiunge l'import arrivato dopo aver accettato una voce. Vale
// solo se riguarda righe sopra quella su cui si sta scrivendo.
func (m *Model) onResolved(msg resolvedMsg) {
	b := msg.d.ed.Buf
	if len(msg.edits) == 0 || m.docIndex(msg.d) < 0 || b.Primary().Head.Line != msg.line {
		return
	}
	for _, e := range msg.edits {
		if e.Range.End.Line >= msg.line && b.Version() != msg.version {
			return
		}
	}
	b.Apply(toEdits(b, msg.enc, msg.edits))
	msg.d.ed.Reveal()
}

var kinds = map[int]struct {
	mark  string
	color theme.RGB
}{
	2: {"ƒ", theme.Func}, 3: {"ƒ", theme.Func}, 4: {"ƒ", theme.Func}, 5: {"p", theme.Member}, 6: {"v", theme.Var},
	7: {"C", theme.Type}, 8: {"I", theme.Type}, 9: {"M", theme.Type}, 10: {"p", theme.Member}, 13: {"E", theme.Type},
	14: {"k", theme.Keyword}, 21: {"c", theme.Const}, 22: {"S", theme.Type},
}

func (c *completion) view(maxW, maxH int) []string {
	n := min(len(c.shown), compRows, maxH)
	if n <= 0 {
		return nil
	}
	c.top = max(min(c.top, c.sel), c.sel-n+1)
	c.top = max(0, min(c.top, len(c.shown)-n))
	lw, dw := 0, 0
	rows := c.shown[c.top : c.top+n]
	for _, i := range rows {
		lw = max(lw, ansi.StringWidth(theme.Clean(c.items[i].Label)))
		dw = max(dw, ansi.StringWidth(theme.Clean(c.items[i].Detail)))
	}
	lw = min(lw, 50, maxW-4)
	dw = max(0, min(dw, 40, maxW-lw-6))
	out := make([]string, n)
	for y, i := range rows {
		it := c.items[i]
		bg := theme.Raised
		if c.top+y == c.sel {
			bg = theme.Select
		}
		k, ok := kinds[it.Kind]
		if !ok {
			k.mark, k.color = "·", theme.Dim
		}
		out[y] = theme.SGR(k.color, bg, false) + " " + k.mark + " " + theme.SGR(theme.Fg, bg, false) + theme.Fit(theme.Clean(it.Label), lw) + " "
		if dw > 0 {
			out[y] += theme.SGR(theme.Dim, bg, false) + theme.Fit(theme.Clean(it.Detail), dw) + " "
		}
	}
	return out
}

// ---- informazioni e definizione ----

func (m *Model) askHover() tea.Cmd {
	d, l, p, line := m.request()
	if l == nil {
		return nil
	}
	var probs []string
	for _, x := range d.ed.DiagsAt(p.Line) {
		if p.Col >= x.Start && p.Col <= x.End {
			probs = append(probs, x.Message)
		}
	}
	m.lspSeq++
	seq := m.lspSeq
	return m.ask(func(ctx context.Context) tea.Msg {
		text, err := l.client.Hover(l.path, p.Line, line, p.Col).Hover(ctx)
		if len(probs) > 0 {
			text, err = strings.TrimSpace(strings.Join(append(probs, "", text), "\n")), nil
		}
		return hoverMsg{seq, text, err}
	})
}

func (m *Model) onHover(msg hoverMsg) {
	switch {
	case msg.seq != m.lspSeq || m.overlay != nil || m.dialog != nil || m.changes:
	case msg.err != nil:
		m.fail(lang.T("Informazioni: ") + msg.err.Error())
	case msg.text == "":
		m.info(lang.T("Nessuna informazione qui"))
	default:
		m.hover = plainMarkdown(msg.text)
	}
}

var (
	mdLink   = regexp.MustCompile(`\[([^\]]+)\]\([^)]+\)`)
	mdEscape = regexp.MustCompile("\\\\([\\\\`*_{}\\[\\]()#+\\-.!<>|])")
)

// plainMarkdown toglie la formattazione, lasciando intatti i blocchi di codice.
func plainMarkdown(s string) string {
	var out []string
	code := false
	for _, l := range strings.Split(buffer.NormalizeNewlines(s), "\n") {
		t := strings.TrimSpace(l)
		if strings.HasPrefix(t, "```") {
			code = !code
			continue
		}
		if t == "<?php" || t == "---" {
			continue
		}
		if !code {
			l = mdLink.ReplaceAllString(l, "$1")
			l = strings.NewReplacer("**", "", "__", "", "`", "", "&nbsp;", " ").Replace(l)
			l = mdEscape.ReplaceAllString(l, "$1")
		}
		if l = strings.TrimRight(l, " \t"); l == "" && (len(out) == 0 || out[len(out)-1] == "") {
			continue
		}
		out = append(out, strings.ReplaceAll(l, "\t", "    "))
	}
	return strings.TrimSpace(strings.Join(out, "\n"))
}

func (m *Model) hoverView(maxW, maxH int) []string {
	w := 0
	var lines []string
	for _, l := range strings.Split(m.hover, "\n") {
		for _, part := range strings.Split(ansi.Wrap(theme.Clean(l), min(80, maxW-2), ""), "\n") {
			lines = append(lines, part)
			w = max(w, ansi.StringWidth(part))
		}
	}
	if n := min(15, maxH); len(lines) > n && n > 0 {
		lines = append(lines[:n-1], "…")
	}
	for i, l := range lines {
		lines[i] = theme.SGR(theme.Fg, theme.Raised, false) + " " + theme.Fit(l, w) + " "
	}
	return lines
}

func (m *Model) here() (jump, bool) {
	d := m.doc()
	if d == nil {
		return jump{}, false
	}
	return jump{d.path, d.ed.Buf.Primary()}, true
}

func (m *Model) definition() tea.Cmd {
	_, l, p, line := m.request()
	if l == nil {
		return nil
	}
	return m.locate(lspTimeout, "", l.client, func() *lsp.Call { return l.client.Definition(l.path, p.Line, line, p.Col) })
}

// references elenca dove si usa il simbolo sotto il cursore.
func (m *Model) references() tea.Cmd {
	_, l, p, line := m.feature(lang.T("trovare gli utilizzi"), func(f lsp.Features) bool { return f.References })
	if l == nil {
		return nil
	}
	end := p.Col
	for end < len(line) {
		r, n := utf8.DecodeRuneInString(line[end:])
		if !isWord(r) {
			break
		}
		end += n
	}
	name := line[wordStart(line, p.Col):end]
	if name == "" {
		m.info(lang.T("Qui non c'è un simbolo"))
		return nil
	}
	m.info(lang.T("Cerco gli utilizzi…"))
	return m.locate(slowTimeout, name, l.client, func() *lsp.Call { return l.client.References(l.path, p.Line, line, p.Col) })
}

// locate esegue una richiesta che risponde con posizioni e ne legge le righe.
func (m *Model) locate(limit time.Duration, uses string, client *lsp.Client, call func() *lsp.Call) tea.Cmd {
	m.lspSeq++
	seq, open := m.lspSeq, m.liveTexts()
	return m.askFor(limit, func(ctx context.Context) tea.Msg {
		msg := definitionMsg{seq: seq, uses: uses}
		var locs []lsp.Location
		if locs, msg.err = call().Locations(ctx); msg.err != nil {
			return msg
		}
		enc := client.Encoding()
		files := map[string][]string{}
		for _, loc := range locs {
			lines, ok := files[loc.Path]
			if o, found := findText(open, loc.Path); !ok && found {
				lines, ok = o.lines, true
				files[loc.Path] = lines
			}
			if !ok {
				f, err := buffer.Load(loc.Path)
				if err != nil {
					continue
				}
				lines = f.Lines
				files[loc.Path] = lines
			}
			n := loc.Range.Start.Line
			if n < 0 || n >= len(lines) {
				continue
			}
			at := buffer.Pos{Line: n, Col: enc.ToByte(lines[n], loc.Range.Start.Character)}
			t := target{jump{loc.Path, buffer.Sel{Anchor: at, Head: at}}, lines[n], at.Col}
			if loc.Range.End.Line == n {
				t.end = max(at.Col, enc.ToByte(lines[n], loc.Range.End.Character))
			}
			if !slices.Contains(msg.list, t) {
				msg.list = append(msg.list, t)
			}
		}
		return msg
	})
}

func (m *Model) onDefinition(msg definitionMsg) tea.Cmd {
	if msg.seq != m.lspSeq || m.overlay != nil || m.dialog != nil {
		return nil
	}
	switch len(msg.list) {
	case 0:
		what := map[bool]string{true: lang.T("Definizione"), false: lang.T("Utilizzi")}[msg.uses == ""]
		switch {
		case msg.err != nil:
			m.fail(what + ": " + msg.err.Error())
		case msg.uses != "":
			m.info(lang.T("Nessun utilizzo di ") + msg.uses)
		default:
			m.info(lang.T("Definizione non trovata"))
		}
		return nil
	case 1:
		if msg.uses == "" {
			return m.jumpTo(msg.list[0].jump)
		}
	}
	title := lang.T("Definizioni")
	if msg.uses != "" {
		title = lang.T("Utilizzi di ") + msg.uses
		slices.SortStableFunc(msg.list, func(a, b target) int {
			return cmp.Or(strings.Compare(a.path, b.path), a.sel.Head.Line-b.sel.Head.Line, a.sel.Head.Col-b.sel.Head.Col)
		})
	}
	m.message = ""
	p := palette.New(title, "")
	p.Hint, p.Note = lang.T("filtra"), plural(len(msg.list), lang.T("punto"), lang.T("punti"))
	m.show(p, func(it palette.Item, ok bool) tea.Cmd {
		if !ok {
			return nil
		}
		return m.jumpTo(it.Value.(jump))
	})
	var items []palette.Item
	for _, t := range msg.list {
		detail := fmt.Sprintf("%s:%d", m.rel(t.path), t.sel.Head.Line+1)
		h := search.Hit{Text: t.line, Line: t.sel.Head.Line, Col: t.sel.Head.Col, End: t.end, Matches: [][2]int{{t.sel.Head.Col, t.end}}}
		w := m.boxW() - 4
		label, marks := hitLabel(h, w-min(w/2, len(detail))-2)
		items = append(items, palette.Item{Label: label, Detail: detail, Marks: marks, Value: t.jump})
	}
	p.SetItems(items)
	return nil
}

func (m *Model) jumpTo(j jump) tea.Cmd {
	if h, ok := m.here(); ok {
		m.jumps = append(m.jumps, h)
		if len(m.jumps) > 100 {
			m.jumps = m.jumps[1:]
		}
	}
	return m.open(j.path, &j.sel)
}

// jumpBack torna a dove si era prima dell'ultimo salto.
func (m *Model) jumpBack() tea.Cmd {
	if len(m.jumps) == 0 {
		m.info(lang.T("Nessuna posizione precedente"))
		return nil
	}
	j := m.jumps[len(m.jumps)-1]
	m.jumps = m.jumps[:len(m.jumps)-1]
	return m.open(j.path, &j.sel)
}

func (m *Model) nextProblem() {
	if d, ok := m.doc().ed.NextDiag(); ok {
		if d.Severity == 1 {
			m.fail(d.Message)
		} else {
			m.info(d.Message)
		}
		return
	}
	m.info(lang.T("Nessun problema"))
}

// lspStatus è la parte della barra di stato sui problemi e sul server.
func (m *Model) lspStatus(d *doc) []string {
	if m.lsp == nil {
		return nil
	}
	var out []string
	errs, warns := d.ed.DiagCount()
	if errs > 0 {
		out = append(out, theme.SGR(theme.Red, theme.Raised, false)+fmt.Sprintf("✖ %d", errs))
	}
	if warns > 0 {
		out = append(out, theme.SGR(theme.Yellow, theme.Raised, false)+fmt.Sprintf("▲ %d", warns))
	}
	name, ready, err := m.lsp.Status(d.path)
	switch {
	case name == "":
		return out
	case err != nil:
		name += " ✗"
	case !ready:
		name += " …"
	}
	return append(out, name)
}
