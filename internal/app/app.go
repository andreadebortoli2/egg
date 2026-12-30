// Package app è il modello principale: unisce editor, albero, git e palette.
package app

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/andreadebortoli2/egg/internal/buffer"
	"github.com/andreadebortoli2/egg/internal/diffview"
	"github.com/andreadebortoli2/egg/internal/editor"
	"github.com/andreadebortoli2/egg/internal/git"
	"github.com/andreadebortoli2/egg/internal/lang"
	"github.com/andreadebortoli2/egg/internal/lsp"
	"github.com/andreadebortoli2/egg/internal/palette"
	"github.com/andreadebortoli2/egg/internal/preview"
	"github.com/andreadebortoli2/egg/internal/search"
	"github.com/andreadebortoli2/egg/internal/shell"
	"github.com/andreadebortoli2/egg/internal/theme"
	"github.com/andreadebortoli2/egg/internal/tree"
	"github.com/andreadebortoli2/egg/internal/workspace"
)

// Attese; variabili perché i test le azzerano.
var (
	autosaveDelay  = time.Second
	highlightDelay = 120 * time.Millisecond
	searchDelay    = 150 * time.Millisecond
	pollEvery      = 2 * time.Second
)

const slowPoll = 5 // ogni quanti giri si rilegge comunque git status

// doc è un file aperto in un tab.
type doc struct {
	path   string // assoluto
	ed     *editor.Editor
	format buffer.Format
	stamp  buffer.Stamp

	saved    uint64 // versione del buffer uguale a quella su disco
	saving   bool
	conflict bool   // cambiato su disco: si aspetta la scelta dell'utente
	saveErr  string // ultimo salvataggio fallito
	missing  int    // controlli consecutivi in cui il file non c'era

	seen    uint64 // ultima versione per cui si sono avviati i timer
	hlWant  uint64
	hlHave  uint64
	hlBusy  bool
	hlFirst bool

	base gitBase

	binary  bool
	mode    viewMode
	view    preview.View // prende il posto dell'editor, nil per il testo
	viewSeq int
}

func (d *doc) dirty() bool { return d.ed.Buf.Version() != d.saved }

type focus int

const (
	onEditor focus = iota
	onSidebar
)

type option struct {
	key, label string
	run        func() tea.Cmd
}

// dialog è una domanda che blocca il resto finché non si risponde.
type dialog struct {
	title, text string
	options     []option
}

type overlay struct {
	*palette.Palette
	choose func(palette.Item, bool) tea.Cmd // il bool dice se c'è una voce
	change func(string) tea.Cmd
	key    func(string) (tea.Cmd, bool)
	cancel context.CancelFunc

	folders bool // è l'elenco delle cartelle da aprire
}

type Model struct {
	w, h      int
	stateFile string
	noIcons   bool // albero senza icone, per chi non ha un Nerd Font
	state     workspace.State

	root string
	gen  int // cresce a ogni cambio di repo: scarta i risultati vecchi
	repo *git.Repo
	st   git.Status

	docs   []*doc
	active int
	focus  focus

	tree        *tree.Tree
	showSidebar bool
	changes     bool
	diff        *diffview.View
	diffSeq     int
	logSeq      int
	logBusy     bool
	logMore     bool       // ci sono altri commit da leggere
	logHead     string     // commit a cui è aggiornata la cronologia
	files       []string   // ultimo elenco per ctrl+p
	folders     foldersMsg // ultime cartelle trovate per ctrl+o

	overlay *overlay
	seq     int // numera le ricerche della palette
	dialog  *dialog

	searchOpt search.Options // scelte per la ricerca nel testo

	chord string // primo tasto di una sequenza, in attesa del secondo

	finding    bool
	findDiff   bool // si cerca nel diff, non nell'editor
	findInput  palette.Input
	findOrigin buffer.Pos

	pending  func() tea.Cmd // da eseguire quando tutto è salvato
	quitting bool
	busy     string // operazione git in corso
	message  string
	isErr    bool

	focused   bool
	polling   bool
	polls     int
	gitStamp  string
	statusRun bool
	statusReq bool

	pane      *shell.Pane // terminale aperto, nil se non c'è
	paneBusy  bool        // apertura in corso
	headerBtn [2]int      // colonne del pulsante che chiude il terminale
	helpBtn   int         // colonna da cui comincia il pulsante dell'aiuto
	help      bool        // riquadro dei comandi base aperto

	lsp       *lsp.Manager // nil se spento
	lspDocs   map[*doc]*lspDoc
	lspSeq    int
	lspCancel context.CancelFunc
	comp      *completion
	hover     string // riquadro informativo aperto
	jumps     []jump // da dove si è saltati

	drag      dragKind
	side      int       // larghezza scelta per la colonna laterale, 0 automatica
	sideGrab  [2]int    // dove si è preso il bordo e quanto era larga la colonna
	sideClick time.Time // ultimo clic sul bordo
	findBtn   [2][2]int // colonne dei filtri nella barra di ricerca
	copyBtn   [3]int    // colonne e riga della voce che copia il riquadro
	lastClick time.Time
	lastPos   buffer.Pos

	openFile string // file indicato sulla riga di comando
}

type dragKind int

const (
	noDrag dragKind = iota
	dragText
	dragSide
)

// New prepara egg sulla cartella root; file, se non vuoto, viene aperto subito.
func New(root, file, stateFile string) *Model {
	s, _ := workspace.Load(stateFile) // un errore lo segnala poi loadState
	theme.Use(s.Theme)
	lang.Use(s.Lang)
	return &Model{root: root, openFile: file, stateFile: stateFile, noIcons: s.NoIcons, side: s.Side, w: 80, h: 24,
		showSidebar: true, focused: true, tree: tree.New(), diff: &diffview.View{}, focus: onSidebar}
}

func (m *Model) Init() tea.Cmd {
	return tea.Batch(m.enterRepo(m.root), m.tick(), m.waitLSP())
}

func (m *Model) doc() *doc {
	if m.active < len(m.docs) {
		return m.docs[m.active]
	}
	return nil
}

func (m *Model) info(s string) { m.message, m.isErr = s, false }
func (m *Model) fail(s string) { m.message, m.isErr = s, true }

// rel restituisce il percorso relativo alla cartella aperta, con /.
func (m *Model) rel(path string) string {
	if r, err := filepath.Rel(m.root, path); err == nil && filepath.IsLocal(r) {
		return filepath.ToSlash(r)
	}
	return path
}

func (m *Model) abs(rel string) string {
	if filepath.IsAbs(rel) {
		return rel
	}
	return filepath.Join(m.root, filepath.FromSlash(rel))
}

// enterRepo passa a una cartella e ripristina i suoi tab.
func (m *Model) enterRepo(root string) tea.Cmd {
	m.gen++
	m.root, m.repo, m.st = root, nil, git.Status{}
	m.docs, m.active, m.files = nil, 0, nil
	m.tree, m.diff, m.changes = tree.New(), &diffview.View{}, false
	m.finding, m.focus, m.gitStamp = false, onSidebar, ""
	m.statusRun, m.statusReq = false, false
	m.logBusy, m.logHead, m.chord = false, "", ""
	m.closeOverlay()
	m.resetLSP()
	return tea.Batch(m.loadState(), m.loadTree(), m.findRepo())
}

// tabs descrive la repo corrente per lo stato salvato.
func (m *Model) tabs() workspace.Repo {
	r := workspace.Repo{Path: m.root, Opened: time.Now(), Active: m.active}
	for _, d := range m.docs {
		p := d.ed.Buf.Primary().Head
		r.Tabs = append(r.Tabs, workspace.Tab{Path: m.rel(d.path), Line: p.Line, Col: p.Col})
	}
	return r
}

// openRepo salva tutto e cambia cartella.
func (m *Model) openRepo(path string) tea.Cmd {
	if workspace.SamePath(path, m.root) {
		return nil
	}
	return m.flush(func() tea.Cmd {
		r, file := m.tabs(), m.stateFile
		store := func() tea.Msg {
			if _, err := workspace.Update(file, r); err != nil {
				return failMsg(lang.T("Stato non salvato: ") + err.Error())
			}
			return nil
		}
		// in sequenza: la nuova repo legge lo stato dopo la scrittura
		return tea.Sequence(store, func() tea.Msg {
			info, err := os.Stat(path)
			if err != nil || !info.IsDir() {
				return failMsg(lang.T("Cartella non trovata: ") + path)
			}
			return enterMsg(path)
		})
	})
}

func (m *Model) quit() tea.Cmd {
	m.quitting = true
	cmd := m.flush(func() tea.Cmd {
		r, file := m.tabs(), m.stateFile
		return tea.Sequence(func() tea.Msg { workspace.Update(file, r); return nil }, tea.Quit)
	})
	return cmd
}

// flush salva i file modificati e poi esegue then. Un conflitto o un errore
// annulla l'operazione.
func (m *Model) flush(then func() tea.Cmd) tea.Cmd {
	for _, d := range m.docs {
		if d.conflict || d.saveErr != "" && d.dirty() {
			m.pending = nil
			m.quitting = false
			m.askSave(d)
			return nil
		}
	}
	m.pending = then
	var cmds []tea.Cmd
	for _, d := range m.docs {
		cmds = append(cmds, m.save(d, false))
	}
	cmds = append(cmds, m.runPending())
	return tea.Batch(cmds...)
}

func (m *Model) runPending() tea.Cmd {
	if m.pending == nil {
		return nil
	}
	for _, d := range m.docs {
		if d.saving || d.dirty() {
			return nil
		}
	}
	then := m.pending
	m.pending = nil
	return then()
}

func (m *Model) save(d *doc, force bool) tea.Cmd {
	if d.ed.ReadOnly != "" || d.saving || !force && (!d.dirty() || d.conflict) {
		return nil
	}
	d.saving = true
	path, lines, format, stamp, version := d.path, d.ed.Buf.Snapshot(), d.format, d.stamp, d.ed.Buf.Version()
	return func() tea.Msg {
		st, err := buffer.Save(path, lines, format, stamp, force)
		return savedMsg{d, version, st, err}
	}
}

// askSave chiede cosa fare quando un file non si può salvare.
func (m *Model) askSave(d *doc) {
	reload := option{"r", lang.T("ricarica da disco"), func() tea.Cmd { return m.reload(d) }}
	name := m.rel(d.path)
	if d.conflict {
		m.dialog = &dialog{lang.T("File cambiato su disco"),
			name + lang.T(" è stato modificato o eliminato da un altro programma, e qui ci sono modifiche non salvate."),
			[]option{reload, {lang.Pick("t", "k"), lang.T("tieni la mia versione"), func() tea.Cmd {
				d.conflict = false
				return m.save(d, true)
			}}}}
		return
	}
	m.dialog = &dialog{lang.T("Salvataggio non riuscito"), name + "\n" + d.saveErr,
		[]option{{lang.Pick("p", "t"), lang.T("prova di nuovo"), func() tea.Cmd { d.saveErr = ""; return m.save(d, false) }}, reload}}
}

// reload rilegge il file scartando le modifiche locali.
func (m *Model) reload(d *doc) tea.Cmd {
	path := d.path
	return func() tea.Msg {
		f, err := buffer.Open(path)
		return reloadedMsg{d, f, err}
	}
}

func (m *Model) setFile(d *doc, f buffer.File) tea.Cmd {
	d.ed.Buf.Reload(f.Lines)
	d.format, d.stamp, d.ed.ReadOnly = f.Format, f.Stamp, f.ReadOnly
	d.saved = d.ed.Buf.Version()
	d.conflict, d.saveErr, d.missing = false, "", 0
	d.binary = f.Binary
	d.ed.Reveal()
	return m.refreshView(d)
}

// ---- tab ----

func (m *Model) indexOf(path string) int {
	for i, d := range m.docs {
		if workspace.SamePath(d.path, path) {
			return i
		}
	}
	return -1
}

// open apre un file, o passa al suo tab. at posiziona il cursore.
func (m *Model) open(path string, at *buffer.Sel) tea.Cmd {
	if i := m.indexOf(path); i >= 0 {
		m.changes = false
		cmd := m.activate(i)
		if at != nil {
			if d := m.docs[i]; !d.binary { // la posizione è nel testo
				m.baseView(d)
			}
			m.docs[i].ed.Buf.Select(at.Anchor, at.Head)
			m.docs[i].ed.Center()
		}
		m.focus = onEditor
		return cmd
	}
	gen := m.gen
	return func() tea.Msg {
		f, err := buffer.Open(path)
		return loadedMsg{gen: gen, path: path, file: f, err: err, at: at, activate: true}
	}
}

func (m *Model) activate(i int) tea.Cmd {
	if len(m.docs) == 0 {
		return nil
	}
	var cmd tea.Cmd
	if d := m.doc(); d != nil && i != m.active {
		cmd = m.save(d, false)
		d.setFind("", buffer.FindOptions{})
		m.finding = false
	}
	m.active = (i + len(m.docs)) % len(m.docs)
	if m.tree.Show(m.rel(m.docs[m.active].path)) {
		cmd = tea.Batch(cmd, m.loadTree())
	}
	return cmd
}

func (m *Model) addDoc(path string, f buffer.File) *doc {
	d := &doc{path: path, ed: editor.New(buffer.New(f.Lines)), format: f.Format, stamp: f.Stamp, hlFirst: true}
	d.ed.ReadOnly, d.binary = f.ReadOnly, f.Binary
	m.baseView(d)
	m.docs = append(m.docs, d)
	return d
}

func (m *Model) removeDoc(d *doc) {
	for i, x := range m.docs {
		if x == d {
			m.docs = append(m.docs[:i:i], m.docs[i+1:]...)
			if m.active > i || m.active >= len(m.docs) {
				m.active = max(0, m.active-1)
			}
			break
		}
	}
	if len(m.docs) == 0 {
		m.finding = false
		m.focus = onSidebar
	}
}

// closeDoc salva e chiude un tab.
func (m *Model) closeDoc(d *doc) tea.Cmd {
	if d == nil {
		return nil
	}
	return m.flush(func() tea.Cmd { m.removeDoc(d); return nil })
}

// underPath dice se p è dir o sta al suo interno.
func underPath(p, dir string) bool {
	r, err := filepath.Rel(dir, p)
	return err == nil && r != ".." && !strings.HasPrefix(r, ".."+string(filepath.Separator))
}
