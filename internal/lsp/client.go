package lsp

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/andreadebortoli2/egg/internal/lang"
)

const maxMessage = 128 << 20

// message è un messaggio JSON-RPC in entrata.
type message struct {
	ID     json.RawMessage `json:"id"`
	Method string          `json:"method"`
	Params json.RawMessage `json:"params"`
	Result json.RawMessage `json:"result"`
	Error  *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

// build prepara un messaggio quando si conosce la codifica del server.
type build func(Encoding) any

type outgoing struct {
	id     int // 0 per le notifiche
	method string
	params build
	uri    string // documento aperto o cambiato, di cui chiedere i problemi
}

// Features sono le funzioni facoltative offerte da un server.
type Features struct{ References, Rename, PrepareRename bool }

// Client è la connessione a un server. I metodi non bloccano: i messaggi si
// accodano e partono, in ordine, dopo l'inizializzazione.
type Client struct {
	server *Server
	root   string
	emit   func(Event)

	mu       sync.Mutex
	cond     *sync.Cond
	queue    []outgoing
	pending  map[int]chan message
	nextID   int
	closed   bool
	ready    bool
	enc      Encoding
	triggers string
	resolve  bool
	can      Features
	stderr   []byte
	canPull  bool                          // i problemi vanno chiesti
	pulls    map[string]context.CancelFunc // ultima richiesta per documento

	in   io.WriteCloser
	wmu  sync.Mutex
	done chan struct{} // chiuso quando il processo termina
}

func newClient(s *Server, root string, emit func(Event)) *Client {
	c := &Client{server: s, root: root, emit: emit, pending: map[int]chan message{}, pulls: map[string]context.CancelFunc{}, done: make(chan struct{})}
	c.cond = sync.NewCond(&c.mu)
	go c.run()
	return c
}

// Write raccoglie la fine dello stderr, per spiegare un arresto.
func (c *Client) Write(p []byte) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.stderr = append(c.stderr, p...)
	if n := len(c.stderr); n > 2000 {
		c.stderr = append([]byte(nil), c.stderr[n-2000:]...)
	}
	return len(p), nil
}

func (c *Client) run() {
	err := c.serve()
	c.mu.Lock()
	wanted := c.closed
	c.closed = true
	for id, ch := range c.pending {
		close(ch)
		delete(c.pending, id)
	}
	tail := strings.TrimSpace(string(c.stderr))
	c.cond.Broadcast()
	c.mu.Unlock()
	close(c.done)
	if wanted {
		return
	}
	if err == nil {
		err = lang.Error("si è chiuso")
	}
	if i := strings.LastIndexByte(tail, '\n'); tail != "" {
		err = fmt.Errorf("%w: %s", err, tail[i+1:])
	}
	c.emit(Event{Server: c.server, Err: err})
}

func (c *Client) serve() error {
	exe, args := c.server.find()
	if exe == "" {
		return ErrMissing
	}
	cmd := exec.Command(exe, args...)
	cmd.Dir = c.root
	cmd.Stderr = c
	cmd.WaitDelay = time.Second
	in, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	c.mu.Lock()
	c.in = in
	c.mu.Unlock()
	readErr := make(chan error, 1)
	go func() { readErr <- c.read(bufio.NewReaderSize(out, 64<<10)) }()
	go c.write()
	err = <-readErr
	in.Close()
	// il processo di solito sta già uscendo; altrimenti si forza
	kill := time.AfterFunc(2*time.Second, func() { cmd.Process.Kill() })
	werr := cmd.Wait()
	kill.Stop()
	if err == nil {
		err = werr
	}
	return err
}

func (c *Client) read(r *bufio.Reader) error {
	for {
		size := -1
		for {
			line, err := r.ReadString('\n')
			if err != nil {
				if err == io.EOF {
					return nil
				}
				return err
			}
			line = strings.TrimSpace(line)
			if line == "" {
				if size >= 0 {
					break
				}
				continue
			}
			if k, v, ok := strings.Cut(line, ":"); ok && strings.EqualFold(k, "Content-Length") {
				if size, err = strconv.Atoi(strings.TrimSpace(v)); err != nil || size < 0 || size > maxMessage {
					return fmt.Errorf(lang.T("messaggio non valido: %s"), line)
				}
			}
		}
		buf := make([]byte, size)
		if _, err := io.ReadFull(r, buf); err != nil {
			return err
		}
		var m message
		if json.Unmarshal(buf, &m) != nil {
			continue
		}
		c.dispatch(m)
	}
}

func (c *Client) dispatch(m message) {
	switch {
	case m.Method != "" && len(m.ID) > 0:
		c.answer(m)
	case m.Method == "textDocument/publishDiagnostics":
		var p struct {
			URI         string       `json:"uri"`
			Diagnostics []Diagnostic `json:"diagnostics"`
		}
		if json.Unmarshal(m.Params, &p) == nil {
			c.emit(Event{Server: c.server, Path: URIToPath(p.URI), Diagnostics: p.Diagnostics, Enc: c.Encoding()})
		}
	case m.Method == "" && len(m.ID) > 0:
		id, err := strconv.Atoi(string(m.ID))
		if err != nil {
			return
		}
		c.mu.Lock()
		ch := c.pending[id]
		delete(c.pending, id)
		c.mu.Unlock()
		if ch != nil {
			ch <- m
		}
	}
}

// answer risponde alle richieste del server.
func (c *Client) answer(m message) {
	var result any
	reply := map[string]any{"jsonrpc": "2.0", "id": m.ID}
	switch m.Method {
	case "workspace/diagnostic/refresh":
		c.pullAll()
	case "workspace/configuration":
		var p struct {
			Items []json.RawMessage `json:"items"`
		}
		json.Unmarshal(m.Params, &p)
		list := make([]any, len(p.Items))
		for i := range list {
			list[i] = map[string]any{}
		}
		result = list
	case "workspace/workspaceFolders":
		result = c.folders()
	case "workspace/applyEdit":
		result = map[string]any{"applied": false}
	case "client/registerCapability", "client/unregisterCapability", "window/workDoneProgress/create",
		"window/showMessageRequest", "workspace/semanticTokens/refresh",
		"workspace/inlayHint/refresh", "workspace/codeLens/refresh":
	default:
		reply["error"] = map[string]any{"code": -32601, "message": "non supportato: " + m.Method}
		c.send(reply)
		return
	}
	reply["result"] = result
	c.send(reply)
}

func (c *Client) folders() any {
	return []any{map[string]any{"uri": PathToURI(c.root), "name": filepath.Base(c.root)}}
}

func (c *Client) send(v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	c.wmu.Lock()
	defer c.wmu.Unlock()
	_, err = fmt.Fprintf(c.in, "Content-Length: %d\r\n\r\n%s", len(b), b)
	return err
}

func (c *Client) write() {
	if err := c.initialize(); err != nil {
		c.Write([]byte("\n" + err.Error()))
		c.in.Close()
		return
	}
	for {
		c.mu.Lock()
		for len(c.queue) == 0 && !c.closed {
			c.cond.Wait()
		}
		if len(c.queue) == 0 {
			c.mu.Unlock()
			return
		}
		q := c.queue
		c.queue = nil
		c.mu.Unlock()
		for _, o := range q {
			m := map[string]any{"jsonrpc": "2.0", "method": o.method}
			if o.id > 0 {
				m["id"] = o.id
			}
			if p := o.params(c.enc); p != nil {
				m["params"] = p
			}
			if c.send(m) != nil {
				return
			}
			if o.uri != "" {
				c.pull(o.uri)
			}
			if o.method == "exit" {
				c.in.Close()
				return
			}
		}
	}
}

func (c *Client) initialize() error {
	params := map[string]any{
		"processId":        os.Getpid(), // il server si chiude se egg sparisce
		"clientInfo":       map[string]any{"name": "egg"},
		"rootUri":          PathToURI(c.root),
		"rootPath":         c.root,
		"workspaceFolders": c.folders(),
		"capabilities": map[string]any{
			"general": map[string]any{"positionEncodings": []string{"utf-8", "utf-16"}},
			"workspace": map[string]any{
				"configuration": true, "workspaceFolders": true,
				"workspaceEdit": map[string]any{"documentChanges": true},
			},
			"textDocument": map[string]any{
				"synchronization": map[string]any{"didSave": true},
				"completion": map[string]any{"contextSupport": true, "completionItem": map[string]any{
					"snippetSupport": false,
					"resolveSupport": map[string]any{"properties": []string{"additionalTextEdits"}},
				}},
				"hover":              map[string]any{"contentFormat": []string{"plaintext", "markdown"}},
				"definition":         map[string]any{"linkSupport": true},
				"references":         map[string]any{},
				"rename":             map[string]any{"prepareSupport": true},
				"publishDiagnostics": map[string]any{},
			},
		},
	}
	if c.server.options != nil {
		params["initializationOptions"] = c.server.options()
	}
	ch := make(chan message, 1)
	c.mu.Lock()
	c.nextID++
	id := c.nextID
	c.pending[id] = ch
	c.mu.Unlock()
	if err := c.send(map[string]any{"jsonrpc": "2.0", "id": id, "method": "initialize", "params": params}); err != nil {
		return err
	}
	var m message
	var ok bool
	select {
	case m, ok = <-ch:
	case <-time.After(60 * time.Second):
		return lang.Error("non risponde")
	}
	if !ok {
		return lang.Error("non si è avviato")
	}
	if m.Error != nil {
		return errors.New(m.Error.Message)
	}
	var res struct {
		Capabilities struct {
			PositionEncoding   string          `json:"positionEncoding"`
			DiagnosticProvider json.RawMessage `json:"diagnosticProvider"`
			ReferencesProvider json.RawMessage `json:"referencesProvider"`
			RenameProvider     json.RawMessage `json:"renameProvider"`
			CompletionProvider struct {
				TriggerCharacters []string `json:"triggerCharacters"`
				ResolveProvider   bool     `json:"resolveProvider"`
			} `json:"completionProvider"`
		} `json:"capabilities"`
	}
	json.Unmarshal(m.Result, &res)
	c.mu.Lock()
	if res.Capabilities.PositionEncoding == "utf-8" {
		c.enc = UTF8
	}
	c.triggers = strings.Join(res.Capabilities.CompletionProvider.TriggerCharacters, "")
	c.resolve = res.Capabilities.CompletionProvider.ResolveProvider
	c.canPull = offered(res.Capabilities.DiagnosticProvider)
	var prep struct {
		Prepare bool `json:"prepareProvider"`
	}
	json.Unmarshal(res.Capabilities.RenameProvider, &prep)
	c.can = Features{offered(res.Capabilities.ReferencesProvider), offered(res.Capabilities.RenameProvider), prep.Prepare}
	c.ready = true
	c.mu.Unlock()
	if err := c.send(map[string]any{"jsonrpc": "2.0", "method": "initialized", "params": map[string]any{}}); err != nil {
		return err
	}
	c.emit(Event{Server: c.server, Ready: true})
	return nil
}

// offered interpreta una capacità, che può essere un booleano o un oggetto.
func offered(raw json.RawMessage) bool {
	s := string(raw)
	return s != "" && s != "null" && s != "false"
}

// Features è significativo solo quando il server è pronto.
func (c *Client) Features() Features {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.can
}

func (c *Client) enqueue(o outgoing) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return false
	}
	c.queue = append(c.queue, o)
	c.cond.Signal()
	return true
}

func (c *Client) notify(method string, params any) {
	c.enqueue(outgoing{method: method, params: func(Encoding) any { return params }})
}

// pull chiede i problemi di un documento. Alcuni server (TypeScript 7) non li
// mandano da soli. Una richiesta nuova annulla la precedente.
func (c *Client) pull(uri string) {
	c.mu.Lock()
	if !c.canPull || c.closed {
		c.mu.Unlock()
		return
	}
	if cancel := c.pulls[uri]; cancel != nil {
		cancel()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	c.pulls[uri] = cancel
	c.mu.Unlock()
	call := c.request("textDocument/diagnostic", func(Encoding) any {
		return map[string]any{"textDocument": docID{uri}}
	})
	go func() {
		defer cancel()
		raw, err := call.wait(ctx)
		var res struct {
			Kind  string       `json:"kind"`
			Items []Diagnostic `json:"items"`
		}
		if err != nil || ctx.Err() != nil || json.Unmarshal(raw, &res) != nil || res.Kind == "unchanged" {
			return
		}
		c.emit(Event{Server: c.server, Path: URIToPath(uri), Diagnostics: res.Items, Enc: c.Encoding()})
	}()
}

func (c *Client) pullAll() {
	c.mu.Lock()
	uris := make([]string, 0, len(c.pulls))
	for u := range c.pulls {
		uris = append(uris, u)
	}
	c.mu.Unlock()
	for _, u := range uris {
		c.pull(u)
	}
}

func (c *Client) stopPull(uri string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if cancel := c.pulls[uri]; cancel != nil {
		cancel()
		delete(c.pulls, uri)
	}
}

// Call è una richiesta già accodata, di cui attendere la risposta.
type Call struct {
	c  *Client
	id int
	ch chan message
}

func (c *Client) request(method string, params build) *Call {
	ch := make(chan message, 1)
	c.mu.Lock()
	c.nextID++
	id := c.nextID
	if c.closed {
		close(ch)
	} else {
		c.pending[id] = ch
	}
	c.mu.Unlock()
	c.enqueue(outgoing{id: id, method: method, params: params})
	return &Call{c, id, ch}
}

func (k *Call) wait(ctx context.Context) (json.RawMessage, error) {
	select {
	case m, ok := <-k.ch:
		if !ok {
			return nil, errors.New(k.c.server.Name + lang.T(" si è chiuso"))
		}
		if m.Error != nil {
			return nil, errors.New(m.Error.Message)
		}
		return m.Result, nil
	case <-ctx.Done():
		k.c.mu.Lock()
		delete(k.c.pending, k.id)
		k.c.mu.Unlock()
		k.c.notify("$/cancelRequest", map[string]any{"id": k.id})
		return nil, ctx.Err()
	}
}

func (c *Client) Encoding() Encoding {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.enc
}

func (c *Client) Ready() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.ready && !c.closed
}

// Triggers dice se il carattere apre da solo il completamento.
func (c *Client) Triggers(s string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return s != "" && strings.Contains(c.triggers, s)
}

func (c *Client) CanResolve() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.resolve
}

// close chiede al server di uscire, senza aspettarlo.
func (c *Client) close() {
	c.request("shutdown", func(Encoding) any { return nil })
	c.enqueue(outgoing{method: "exit", params: func(Encoding) any { return nil }})
	c.mu.Lock()
	c.closed = true
	in := c.in
	if c.ready {
		in = nil // uscirà da solo dopo exit
	}
	c.cond.Broadcast()
	c.mu.Unlock()
	if in != nil {
		in.Close()
	}
}
