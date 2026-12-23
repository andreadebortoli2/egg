// Package format riscrive un testo con il formatter del suo linguaggio.
package format

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	goformat "go/format"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/andreadebortoli2/egg/internal/lang"
)

var prettierExt = []string{".js", ".jsx", ".mjs", ".cjs", ".ts", ".tsx", ".json", ".css", ".scss", ".less",
	".html", ".vue", ".md", ".yaml", ".yml"}

// Source formatta text, contenuto di path, e dice quale strumento ha usato.
// root è la cartella aperta: gli strumenti del progetto si cercano da path fin lì.
func Source(root, path, text, indent string) (out, tool string, err error) {
	name := strings.ToLower(filepath.Base(path))
	ext := filepath.Ext(name)
	blade := strings.HasSuffix(name, ".blade.php")
	switch {
	case ext == ".go":
		b, err := goformat.Source([]byte(text))
		return string(b), "gofmt", err
	case ext == ".php" && !blade:
		pint := findUp(root, path, "vendor/laravel/pint/builds/pint")
		if pint == "" {
			return "", "", lang.Error("per PHP serve Pint nel progetto: composer require laravel/pint --dev")
		}
		out, err = pintFile(root, pint, text)
		return out, "Pint", err
	case ext == ".py":
		for _, t := range []struct {
			name string
			args []string
		}{{"ruff", []string{"format", "--stdin-filename", path, "-"}}, {"black", []string{"-q", "--stdin-filename", path, "-"}}} {
			if exe := pythonTool(root, path, t.name); exe != "" {
				out, err = run(filepath.Dir(path), text, exe, t.args...)
				return out, t.name, err
			}
		}
		return "", "", lang.Error("per Python serve ruff o black")
	case blade || slices.Contains(prettierExt, ext):
		args := []string{"--stdin-filepath", path}
		for _, js := range []string{"node_modules/prettier/bin/prettier.cjs", "node_modules/prettier/bin-prettier.js"} {
			if p := findUp(root, path, js); p != "" {
				out, err = run(filepath.Dir(path), text, "node", append([]string{p}, args...)...)
				return out, "Prettier", err
			}
		}
		if exe, e := exec.LookPath("prettier"); e == nil {
			out, err = run(filepath.Dir(path), text, exe, args...)
			return out, "Prettier", err
		}
		if ext == ".json" {
			var b bytes.Buffer
			if err := json.Indent(&b, []byte(strings.TrimSpace(text)), "", indent); err != nil {
				return "", "", err
			}
			return b.String() + "\n", "JSON", nil
		}
		return "", "", lang.Error("per questo file serve Prettier: npm install --save-dev prettier")
	}
	return "", "", fmt.Errorf(lang.T("nessun formatter per i file %s"), filepath.Base(path))
}

// findUp cerca rel nella cartella di path e in quelle superiori fino a root.
func findUp(root, path, rel string) string {
	for dir := filepath.Dir(path); ; dir = filepath.Dir(dir) {
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			return p
		}
		r, err := filepath.Rel(root, dir)
		if err != nil || r == "." || !filepath.IsLocal(r) {
			return ""
		}
	}
}

func pythonTool(root, path, name string) string {
	for _, venv := range []string{".venv", "venv"} {
		rel := venv + "/bin/" + name
		if runtime.GOOS == "windows" {
			rel = venv + "/Scripts/" + name + ".exe"
		}
		if p := findUp(root, path, rel); p != "" {
			return p
		}
	}
	p, _ := exec.LookPath(name)
	return p
}

// pintFile usa un file temporaneo, perché Pint lavora solo su file.
func pintFile(root, pint, text string) (string, error) {
	dir, err := os.MkdirTemp("", "egg-format")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(dir)
	tmp := filepath.Join(dir, "File.php")
	if err := os.WriteFile(tmp, []byte(text), 0o600); err != nil {
		return "", err
	}
	// la cartella del progetto fa trovare a Pint il suo pint.json
	project := strings.TrimSuffix(pint, filepath.FromSlash("/vendor/laravel/pint/builds/pint"))
	if _, err := run(project, "", "php", pint, tmp); err != nil {
		return "", err
	}
	b, err := os.ReadFile(tmp)
	return string(b), err
}

func run(dir, stdin, exe string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, args...)
	cmd.Dir = dir
	cmd.WaitDelay = time.Second
	cmd.Stdin = strings.NewReader(stdin)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()
	if ctx.Err() != nil {
		return "", lang.Error("tempo scaduto")
	}
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		if msg := strings.TrimSpace(errb.String() + "\n" + out.String()); msg != "" {
			err = errors.New(msg)
		}
	}
	return out.String(), err
}
