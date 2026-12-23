package lsp

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// Con EGG_FAKE_LSP il test stesso fa da language server.
func TestMain(m *testing.M) {
	if os.Getenv("EGG_FAKE_LSP") != "" {
		fake()
		return
	}
	os.Exit(m.Run())
}

func fake() {
	r := bufio.NewReader(os.Stdin)
	send := func(v any) {
		b, _ := json.Marshal(v)
		fmt.Printf("Content-Length: %d\r\n\r\n%s", len(b), b)
	}
	text := ""
	for {
		n := 0
		for {
			l, err := r.ReadString('\n')
			if err != nil {
				return
			}
			if l = strings.TrimSpace(l); l == "" {
				break
			}
			fmt.Sscanf(l, "Content-Length: %d", &n)
		}
		b := make([]byte, n)
		io.ReadFull(r, b)
		var m struct {
			ID     any
			Method string
			Params struct {
				TextDocument   struct{ URI, Text string }
				ContentChanges []struct{ Text string }
				Position       Position
			}
		}
		json.Unmarshal(b, &m)
		reply := func(v any) { send(map[string]any{"jsonrpc": "2.0", "id": m.ID, "result": v}) }
		switch m.Method {
		case "initialize":
			// una richiesta del server prima della risposta non deve bloccare
			send(map[string]any{"jsonrpc": "2.0", "id": "s1", "method": "workspace/configuration", "params": map[string]any{"items": []any{1, 2}}})
			reply(map[string]any{"capabilities": map[string]any{"completionProvider": map[string]any{"triggerCharacters": []string{".", ">"}}}})
		case "textDocument/didOpen":
			text = m.Params.TextDocument.Text
		case "textDocument/didChange":
			text = m.Params.ContentChanges[0].Text
			send(map[string]any{"jsonrpc": "2.0", "method": "textDocument/publishDiagnostics", "params": map[string]any{
				"uri": m.Params.TextDocument.URI, "diagnostics": []any{map[string]any{"severity": 1, "message": text}}}})
		case "textDocument/completion":
			reply(map[string]any{"isIncomplete": true, "items": []any{map[string]any{"label": fmt.Sprint(text, "@", m.Params.Position.Character)}}})
		case "textDocument/hover": // nessuna risposta
		case "textDocument/definition":
			fmt.Fprintln(os.Stderr, "errore interno")
			os.Exit(3)
		case "shutdown":
			reply(nil)
		case "exit":
			return
		}
	}
}

func next(t *testing.T, m *Manager) Event {
	t.Helper()
	ch := make(chan Event, 1)
	go func() { e, _ := m.Next(); ch <- e }()
	select {
	case e := <-ch:
		if !m.Accept(e) {
			t.Fatal("evento di una generazione vecchia")
		}
		return e
	case <-time.After(20 * time.Second):
		t.Fatal("nessun evento")
		return Event{}
	}
}

func TestProtocollo(t *testing.T) {
	t.Setenv("EGG_FAKE_LSP", "1")
	exe, _ := os.Executable()
	old := golang.run
	golang.run = []candidate{{exe, nil}}
	defer func() { golang.run = old }()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	m := NewManager()
	dir := t.TempDir()
	m.Reset(dir)
	path := filepath.Join(dir, "città e.go")
	c := m.Client(path)
	// tutto si accoda anche prima che il server sia pronto, in ordine
	c.DidOpen(path, 1, "uno")
	c.DidChange(path, 2, "due")
	call := c.Completion(path, 0, "è👍x", len("è👍"), "")
	if e := next(t, m); !e.Ready {
		t.Fatalf("%+v", e)
	}
	e := next(t, m)
	if e.Path != path || len(e.Diagnostics) != 1 || e.Diagnostics[0].Message != "due" {
		t.Fatalf("%+v, voglio %s", e, path)
	}
	items, inc, err := call.Completion(ctx)
	if err != nil || !inc || len(items) != 1 || items[0].Label != "due@3" {
		t.Fatalf("%+v %v %v", items, inc, err)
	}
	if !c.Triggers(">") || c.Triggers("x") || c.Triggers("") {
		t.Fatal("caratteri")
	}
	short, stop := context.WithTimeout(ctx, 50*time.Millisecond)
	defer stop()
	if _, err := c.Hover(path, 0, "", 0).Hover(short); err != context.DeadlineExceeded {
		t.Fatal(err)
	}
	// arresto improvviso: la richiesta fallisce e l'errore è spiegato
	if _, err := c.Definition(path, 0, "", 0).Locations(ctx); err == nil {
		t.Fatal("doveva fallire")
	}
	if e := next(t, m); e.Err == nil || !strings.Contains(e.Err.Error(), "errore interno") {
		t.Fatalf("%+v", e)
	}
	if m.Client(path) != nil {
		t.Fatal("un server caduto non riparte da solo")
	}
	m.Reset(dir)
	c = m.Client(path)
	next(t, m)
	start := time.Now()
	m.Close()
	select {
	case <-c.done:
	default:
		t.Fatal("processo ancora attivo", time.Since(start))
	}
}

func TestServerMancante(t *testing.T) {
	old := golang.run
	golang.run = []candidate{{"egg-non-esiste", nil}}
	t.Setenv("GOPATH", t.TempDir())
	defer func() { golang.run = old }()
	m := NewManager()
	defer m.Close()
	m.Reset(t.TempDir())
	m.Client("a.go")
	if e := next(t, m); e.Err != ErrMissing {
		t.Fatal(e.Err)
	}
}

func TestVersioneTSC(t *testing.T) {
	for v, want := range map[string]bool{"Version 7.0.2\r\n": true, "Version 5.9.3": false, "Version 10.1.0-dev": true, "": false} {
		if modernTSC(v) != want {
			t.Fatal(v)
		}
	}
}

func TestURI(t *testing.T) {
	if runtime.GOOS == "windows" {
		p := `C:\a b\è#%[1].php`
		if got := URIToPath(PathToURI(p)); got != p {
			t.Fatal(got)
		}
		if got := URIToPath("file:///c%3A/a%20b/x.php"); got != `C:\a b\x.php` {
			t.Fatal(got)
		}
		if got := URIToPath(PathToURI(`\\srv\dati\x.php`)); got != `\\srv\dati\x.php` {
			t.Fatal(got)
		}
	}
	if URIToPath("untitled:x") != "" {
		t.Fatal("non è un file")
	}
}

func TestColonne(t *testing.T) {
	s := "aè👍b"
	for i := range s {
		for _, e := range []Encoding{UTF8, UTF16} {
			if got := e.ToByte(s, e.ToColumn(s, i)); got != i {
				t.Fatal(e, i, got)
			}
		}
	}
	if UTF16.ToColumn(s, len(s)) != 5 || UTF16.ToByte(s, 99) != len(s) {
		t.Fatal("fine riga")
	}
}

func TestModificheDiProgetto(t *testing.T) {
	p := filepath.Join(t.TempDir(), "è.go")
	uri := PathToURI(p)
	ed := `{"range":{"start":{"line":1,"character":2},"end":{"line":1,"character":3}},"newText":"x"}`
	for _, raw := range []string{
		`{"changes":{"` + uri + `":[` + ed + `]}}`,
		`{"documentChanges":[{"textDocument":{"uri":"` + uri + `","version":1},"edits":[` + ed + `]}]}`,
	} {
		got, err := parseWorkspaceEdit([]byte(raw))
		if err != nil || len(got[p]) != 1 || got[p][0].NewText != "x" {
			t.Fatalf("%+v %v", got, err)
		}
	}
	if _, err := parseWorkspaceEdit([]byte(`{"documentChanges":[{"kind":"rename"}]}`)); err == nil {
		t.Fatal("spostare file non è previsto")
	}
	if got, err := parseWorkspaceEdit([]byte("null")); err != nil || len(got) != 0 {
		t.Fatal(got, err)
	}
	for raw, want := range map[string]bool{
		"null": false, `{"defaultBehavior":true}`: true, `{"start":{"line":1,"character":0},"end":{"line":1,"character":2}}`: true,
		`{"range":{"start":{},"end":{}},"placeholder":"a"}`: true} {
		if _, _, ok := parsePrepare([]byte(raw)); ok != want {
			t.Fatal(raw)
		}
	}
}

// Rinomina e utilizzi su due file, con i server installati.
func TestRinominaVera(t *testing.T) {
	if os.Getenv("EGG_TEST_LSP") == "" {
		t.Skip("EGG_TEST_LSP non impostata")
	}
	for _, tc := range []struct {
		name   string
		files  [][2]string // il primo è quello aperto, il simbolo è nella prima riga che contiene saluta
		rename bool
	}{
		{"go", [][2]string{{"a.go", "package a\n\nfunc saluta() {}\n"}, {"b.go", "package a\n\nfunc g() { saluta() }\n"}, {"go.mod", "module a\n\ngo 1.21\n"}}, true},
		{"ts", [][2]string{{"a.ts", "export function saluta() {}\n"}, {"b.ts", "import { saluta } from './a';\nsaluta();\n"}, {"tsconfig.json", "{}"}}, true},
		{"py", [][2]string{{"a.py", "def saluta(): pass\n"}, {"b.py", "from a import saluta\nsaluta()\n"}}, true},
		{"php", [][2]string{{"a.php", "<?php\nfunction saluta() {}\n"}, {"b.php", "<?php\nsaluta();\n"}}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s, _ := For(tc.files[0][0])
			if exe, _ := s.find(); exe == "" {
				t.Skip(s.Name, "non installato")
			}
			ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
			defer cancel()
			dir := t.TempDir()
			for _, f := range tc.files {
				os.WriteFile(filepath.Join(dir, f[0]), []byte(f[1]), 0o644)
			}
			path, text := filepath.Join(dir, tc.files[0][0]), tc.files[0][1]
			m := NewManager()
			defer m.Close()
			m.Reset(dir)
			c := m.Client(path)
			c.DidOpen(path, 1, text)
			lines := strings.Split(text, "\n")
			n := 0
			for !strings.Contains(lines[n], "saluta") {
				n++
			}
			col := strings.Index(lines[n], "saluta")
			seen := map[string]bool{}
			for ctx.Err() == nil && len(seen) < 2 { // l'indice può non essere pronto
				locs, err := c.References(path, n, lines[n], col).Locations(ctx)
				if err != nil {
					t.Fatal(err)
				}
				for _, l := range locs {
					seen[filepath.Base(l.Path)] = true
				}
				time.Sleep(200 * time.Millisecond)
			}
			if len(seen) != 2 || !c.Features().References {
				t.Fatal("utilizzi", seen, c.Features())
			}
			t.Logf("%+v", c.Features())
			if c.Features().Rename != tc.rename {
				t.Fatalf("rinomina: %+v", c.Features())
			}
			if !tc.rename {
				return
			}
			if c.Features().PrepareRename {
				if _, _, ok, err := c.PrepareRename(path, n, lines[n], col).Prepare(ctx); !ok || err != nil {
					t.Fatal(ok, err)
				}
			}
			edits, err := c.Rename(path, n, lines[n], col, "ciao").Edits(ctx)
			if err != nil || len(edits) != 2 {
				t.Fatalf("%+v %v", edits, err)
			}
		})
	}
}

// Prova i server installati davvero: solo a richiesta, perché è lento.
func TestServerVeri(t *testing.T) {
	if os.Getenv("EGG_TEST_LSP") == "" {
		t.Skip("EGG_TEST_LSP non impostata")
	}
	for _, tc := range []struct{ file, text, line, want, hover string }{
		{"a.php", "<?php\nclass Città { public function saluta(): string { return 'è'; } }\n$c = new Città();\n$c->sal\n;\n", "$c->sal", "saluta", "Città"},
		{"a.py", "class Uno:\n    def saluta(self) -> str:\n        return 1\n\nc = Uno()\nc.sal\n", "c.sal", "saluta", "Uno"},
		{"a.ts", "class Uno { saluta(): string { return 1 } }\nconst c = new Uno();\nc.sal\n", "c.sal", "saluta", "Uno"},
		{"a.js", "class Uno { saluta() { return 1 } }\nconst c = new Uno();\nc.sal\n", "c.sal", "saluta", "Uno"},
		{"a.go", "package a\n\ntype Uno struct{}\n\nfunc (Uno) Saluta() string { return 1 }\n\nfunc f() {\n\tc := Uno{}\n\tc.Sal\n}\n", "\tc.Sal", "Saluta", "Uno"},
		{"a.json", "{\n\"a\": 1,,\n}\n", "", "", ""},
		{"a.html", "<html><body>\n<di\n</body></html>\n", "<di", "div", ""},
		{"a.css", "a { \ncol\n}\n", "col", "color", ""},
	} {
		t.Run(tc.file, func(t *testing.T) {
			t.Parallel()
			s, _ := For(tc.file)
			if exe, _ := s.find(); exe == "" {
				if _, err := exec.LookPath(s.run[0].exe); err != nil {
					t.Skip(s.Name, "non installato")
				}
			}
			ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
			defer cancel()
			dir := t.TempDir()
			path := filepath.Join(dir, tc.file)
			os.WriteFile(path, []byte(tc.text), 0o644)
			m := NewManager()
			defer m.Close()
			m.Reset(dir)
			c := m.Client(path)
			c.DidOpen(path, 1, tc.text)
			if tc.file == "a.go" {
				os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module a\n"), 0o644)
			}
			// ogni file di prova con un errore di tipo deve segnalarlo
			if !strings.Contains("a.html a.css a.js", tc.file) {
				got := make(chan Event, 1)
				go func() {
					for {
						e, ok := m.Next()
						if !ok || e.Err != nil || len(e.Diagnostics) > 0 {
							got <- e
							return
						}
					}
				}()
				select {
				case e := <-got:
					if len(e.Diagnostics) == 0 || !strings.EqualFold(e.Path, path) {
						t.Errorf("problemi: %+v", e)
					}
				case <-time.After(12 * time.Second):
					t.Error("nessun problema segnalato")
				}
			}
			if tc.want == "" {
				return
			}
			n := 0
			lines := strings.Split(tc.text, "\n")
			for i, l := range lines {
				if l == tc.line {
					n = i
				}
			}
			var labels []string
			for ctx.Err() == nil { // l'indice può non essere pronto
				items, _, err := c.Completion(path, n, tc.line, len(tc.line), "").Completion(ctx)
				if err != nil {
					t.Fatal(err)
				}
				labels = nil
				for _, it := range items {
					labels = append(labels, it.Label)
				}
				if strings.Contains(strings.Join(labels, " "), tc.want) {
					break
				}
				time.Sleep(300 * time.Millisecond)
			}
			t.Log(len(labels), "voci")
			if ctx.Err() != nil {
				t.Fatal("completamento mancante:", labels)
			}
			if tc.hover != "" {
				h, err := c.Hover(path, n, tc.line, 1).Hover(ctx)
				if err != nil || !strings.Contains(h, tc.hover) {
					t.Fatalf("%q %v", h, err)
				}
				col := strings.Index(tc.line, "sal")
				loc, err := c.Definition(path, n-1, lines[n-1], strings.LastIndex(lines[n-1], "=")-2).Locations(ctx)
				t.Log(h, loc, err, col)
			}
		})
	}
}
