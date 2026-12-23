package lsp

import (
	"context"
	"time"

	"github.com/andreadebortoli2/egg/internal/lang"
)

var ErrMissing = lang.Error("non installato")

// Event è una notizia da un server: pronto, terminato o nuovi problemi.
type Event struct {
	Server      *Server
	Ready       bool
	Err         error
	Path        string
	Diagnostics []Diagnostic
	Enc         Encoding

	gen int
}

// Manager avvia i server che servono per la cartella aperta. Va usato da una
// sola goroutine; gli eventi arrivano con Next.
type Manager struct {
	root    string
	gen     int
	clients map[*Server]*Client
	failed  map[*Server]error
	events  chan Event
	quit    chan struct{}
}

func NewManager() *Manager {
	return &Manager{clients: map[*Server]*Client{}, failed: map[*Server]error{},
		events: make(chan Event, 64), quit: make(chan struct{})}
}

// Next aspetta il prossimo evento; false dopo Close.
func (m *Manager) Next() (Event, bool) {
	select {
	case e := <-m.events:
		return e, true
	case <-m.quit:
		return Event{}, false
	}
}

// Accept registra l'evento e dice se riguarda i server attuali.
func (m *Manager) Accept(e Event) bool {
	if e.gen != m.gen {
		return false
	}
	if e.Err != nil {
		m.failed[e.Server] = e.Err
		delete(m.clients, e.Server)
	}
	return true
}

// Reset chiude tutti i server; ripartiranno quando servono.
func (m *Manager) Reset(root string) []*Client {
	old := make([]*Client, 0, len(m.clients))
	for _, c := range m.clients {
		c.close()
		old = append(old, c)
	}
	m.root = root
	m.gen++
	m.clients, m.failed = map[*Server]*Client{}, map[*Server]error{}
	return old
}

// Close chiude tutto e aspetta poco che i processi escano.
func (m *Manager) Close() {
	limit := time.After(1500 * time.Millisecond)
	old := m.Reset(m.root)
	close(m.quit)
	for _, c := range old {
		select {
		case <-c.done:
		case <-limit:
			return
		}
	}
}

// Client restituisce il server per un file, avviandolo se serve. È nil se il
// linguaggio non è gestito o il server non è disponibile.
func (m *Manager) Client(path string) *Client {
	s, _ := For(path)
	if s == nil || m.failed[s] != nil {
		return nil
	}
	if c := m.clients[s]; c != nil {
		return c
	}
	gen := m.gen
	c := newClient(s, m.root, func(e Event) {
		e.gen = gen
		select {
		case m.events <- e:
		case <-m.quit:
		}
	})
	m.clients[s] = c
	return c
}

// Status descrive il server di un file per la barra di stato.
func (m *Manager) Status(path string) (name string, ready bool, err error) {
	s, _ := For(path)
	if s == nil {
		return "", false, nil
	}
	c := m.clients[s]
	return s.Name, c != nil && c.Ready(), m.failed[s]
}

// ---- documenti ----

type docID struct {
	URI string `json:"uri"`
}

func (c *Client) DidOpen(path string, version uint64, text string) {
	_, lang := For(path)
	c.document("textDocument/didOpen", path, map[string]any{"textDocument": map[string]any{
		"uri": PathToURI(path), "languageId": lang, "version": version, "text": text}})
}

// DidChange manda il testo intero: è ammesso da ogni tipo di sincronizzazione.
func (c *Client) DidChange(path string, version uint64, text string) {
	c.document("textDocument/didChange", path, map[string]any{
		"textDocument":   map[string]any{"uri": PathToURI(path), "version": version},
		"contentChanges": []any{map[string]any{"text": text}}})
}

func (c *Client) document(method, path string, params any) {
	c.enqueue(outgoing{method: method, params: func(Encoding) any { return params }, uri: PathToURI(path)})
}

func (c *Client) DidSave(path string) {
	c.notify("textDocument/didSave", map[string]any{"textDocument": docID{PathToURI(path)}})
}

func (c *Client) DidClose(path string) {
	c.stopPull(PathToURI(path))
	c.notify("textDocument/didClose", map[string]any{"textDocument": docID{PathToURI(path)}})
}

func at(path string, line int, text string, col int, extra map[string]any) build {
	return func(e Encoding) any {
		p := map[string]any{"textDocument": docID{PathToURI(path)}, "position": Position{line, e.ToColumn(text, col)}}
		for k, v := range extra {
			p[k] = v
		}
		return p
	}
}

// Completion chiede i suggerimenti; trigger è il carattere che li ha aperti,
// vuoto se richiesti a mano o digitando una parola.
func (c *Client) Completion(path string, line int, text string, col int, trigger string) *Call {
	ctx := map[string]any{"triggerKind": 1}
	if trigger != "" {
		ctx = map[string]any{"triggerKind": 2, "triggerCharacter": trigger}
	}
	return c.request("textDocument/completion", at(path, line, text, col, map[string]any{"context": ctx}))
}

func (k *Call) Completion(ctx context.Context) ([]CompletionItem, bool, error) {
	raw, err := k.wait(ctx)
	items, incomplete := parseCompletion(raw)
	return items, incomplete, err
}

// Resolve completa una voce, per esempio con l'import da aggiungere.
func (c *Client) Resolve(it CompletionItem) *Call {
	return c.request("completionItem/resolve", func(Encoding) any { return it.raw })
}

func (k *Call) Item(ctx context.Context) (CompletionItem, error) {
	raw, err := k.wait(ctx)
	if err != nil {
		return CompletionItem{}, err
	}
	items, _ := parseCompletion([]byte("[" + string(raw) + "]"))
	if len(items) == 0 {
		return CompletionItem{}, lang.Error("risposta vuota")
	}
	return items[0], nil
}

func (c *Client) Hover(path string, line int, text string, col int) *Call {
	return c.request("textDocument/hover", at(path, line, text, col, nil))
}

func (k *Call) Hover(ctx context.Context) (string, error) {
	raw, err := k.wait(ctx)
	return parseHover(raw), err
}

func (c *Client) Definition(path string, line int, text string, col int) *Call {
	return c.request("textDocument/definition", at(path, line, text, col, nil))
}

// References chiede tutti gli utilizzi, dichiarazione compresa.
func (c *Client) References(path string, line int, text string, col int) *Call {
	return c.request("textDocument/references", at(path, line, text, col, map[string]any{"context": map[string]any{"includeDeclaration": true}}))
}

func (c *Client) PrepareRename(path string, line int, text string, col int) *Call {
	return c.request("textDocument/prepareRename", at(path, line, text, col, nil))
}

func (k *Call) Prepare(ctx context.Context) (*Range, string, bool, error) {
	raw, err := k.wait(ctx)
	if err != nil {
		return nil, "", false, err
	}
	rng, name, ok := parsePrepare(raw)
	return rng, name, ok, nil
}

func (c *Client) Rename(path string, line int, text string, col int, name string) *Call {
	return c.request("textDocument/rename", at(path, line, text, col, map[string]any{"newName": name}))
}

func (k *Call) Edits(ctx context.Context) (map[string][]TextEdit, error) {
	raw, err := k.wait(ctx)
	if err != nil {
		return nil, err
	}
	return parseWorkspaceEdit(raw)
}

// FilesChanged avvisa di file cambiati su disco senza essere aperti.
func (c *Client) FilesChanged(paths []string) {
	list := make([]any, len(paths))
	for i, p := range paths {
		list[i] = map[string]any{"uri": PathToURI(p), "type": 2}
	}
	c.notify("workspace/didChangeWatchedFiles", map[string]any{"changes": list})
}

func (k *Call) Locations(ctx context.Context) ([]Location, error) {
	raw, err := k.wait(ctx)
	return parseLocations(raw), err
}
