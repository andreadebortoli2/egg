// Package lsp parla con i language server.
package lsp

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

type candidate struct {
	exe  string
	args []string
}

// Server descrive un language server e i file di cui si occupa.
type Server struct {
	Name    string
	Install string // comando da suggerire se manca
	run     []candidate
	options func() any
}

func cacheDir(name string) string {
	base, err := os.UserCacheDir()
	if err != nil {
		base = os.TempDir()
	}
	dir := filepath.Join(base, "egg", name)
	os.MkdirAll(dir, 0o755)
	return dir
}

func noFormatter() any {
	return map[string]any{"provideFormatter": false, "embeddedLanguages": map[string]bool{"css": true, "javascript": true}}
}

const vscodeServers = "npm install -g vscode-langservers-extracted"

var (
	php = &Server{Name: "intelephense", Install: "npm install -g intelephense",
		run: []candidate{{"intelephense", []string{"--stdio"}}, {"phpactor", []string{"language-server"}}},
		options: func() any {
			dir := cacheDir("intelephense")
			return map[string]any{"storagePath": dir, "globalStoragePath": dir}
		}}
	python = &Server{Name: "pyright", Install: "npm install -g pyright",
		run: []candidate{{"pyright-langserver", []string{"--stdio"}}, {"basedpyright-langserver", []string{"--stdio"}}}}
	golang = &Server{Name: "gopls", Install: "go install golang.org/x/tools/gopls@latest",
		run: []candidate{{"gopls", nil}}}
	// TypeScript 7 ha il server integrato e non contiene più tsserver, su cui
	// si basano gli altri due: se c'è, viene prima.
	script = &Server{Name: "typescript", Install: "npm install -g typescript",
		run: []candidate{{"tsc", []string{"--lsp", "--stdio"}}, {"typescript-language-server", []string{"--stdio"}}, {"vtsls", []string{"--stdio"}}}}
	html = &Server{Name: "html", Install: vscodeServers, options: noFormatter,
		run: []candidate{{"vscode-html-language-server", []string{"--stdio"}}}}
	css = &Server{Name: "css", Install: vscodeServers, options: noFormatter,
		run: []candidate{{"vscode-css-language-server", []string{"--stdio"}}}}
	jsonls = &Server{Name: "json", Install: vscodeServers, options: noFormatter,
		run: []candidate{{"vscode-json-language-server", []string{"--stdio"}}}}
)

var byExt = map[string]struct {
	server *Server
	id     string
}{
	".php": {php, "php"}, ".py": {python, "python"}, ".pyi": {python, "python"}, ".go": {golang, "go"},
	".js": {script, "javascript"}, ".mjs": {script, "javascript"}, ".cjs": {script, "javascript"},
	".jsx": {script, "javascriptreact"}, ".ts": {script, "typescript"}, ".tsx": {script, "typescriptreact"},
	".html": {html, "html"}, ".css": {css, "css"}, ".scss": {css, "scss"}, ".less": {css, "less"},
	".json": {jsonls, "json"},
}

// For restituisce il server adatto a un file e l'identificativo del linguaggio.
func For(path string) (*Server, string) {
	name := strings.ToLower(filepath.Base(path))
	if strings.HasSuffix(name, ".blade.php") {
		return html, "html" // nessun server Blade: almeno i tag HTML
	}
	e := byExt[filepath.Ext(name)]
	return e.server, e.id
}

// hasLSP dice se questo tsc è almeno la versione 7.
func hasLSP(tsc string) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	out, _ := exec.CommandContext(ctx, tsc, "--version").Output()
	return modernTSC(string(out))
}

func modernTSC(version string) bool {
	v := strings.TrimPrefix(strings.TrimSpace(version), "Version ")
	major, _, _ := strings.Cut(v, ".")
	n, err := strconv.Atoi(major)
	return err == nil && n >= 7
}

// find cerca l'eseguibile solo nel PATH (e in GOPATH/bin), mai nella repo.
func (s *Server) find() (string, []string) {
	for _, c := range s.run {
		if p, err := exec.LookPath(c.exe); err == nil && filepath.IsAbs(p) && (c.exe != "tsc" || hasLSP(p)) {
			return p, c.args
		}
	}
	if s == golang {
		gopath := os.Getenv("GOPATH")
		if gopath == "" {
			home, _ := os.UserHomeDir()
			gopath = filepath.Join(home, "go")
		}
		p := filepath.Join(gopath, "bin", "gopls")
		if runtime.GOOS == "windows" {
			p += ".exe"
		}
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
	}
	return "", nil
}
