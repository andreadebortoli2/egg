// Package search cerca file e testo con ripgrep.
package search

import (
	"bufio"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/andreadebortoli2/egg/internal/lang"
)

var ErrMissing = missing()

func missing() error {
	switch runtime.GOOS {
	case "windows":
		return lang.Error("ripgrep non trovato: installalo con «scoop install ripgrep»")
	case "darwin":
		return lang.Error("ripgrep non trovato: installalo con «brew install ripgrep»")
	}
	return lang.Error("ripgrep non trovato: installa il pacchetto ripgrep della tua distribuzione")
}

// MaxResults limita i risultati della ricerca nel testo.
const MaxResults = 1000

// Files elenca i file della cartella. In fondo ci sono quelli ignorati da git,
// come .env, ma non il contenuto delle cartelle ignorate (node_modules…).
func Files(ctx context.Context, dir string) ([]string, error) {
	cmd := exec.CommandContext(ctx, "rg", "--no-config", "--files", "--hidden", "--null", "--glob", "!.git", "--sort", "path")
	cmd.Dir = dir
	out, err := cmd.Output()
	if errors.Is(err, exec.ErrNotFound) {
		return nil, ErrMissing
	}
	if err != nil && len(out) == 0 {
		if msg := stderr(err); msg != "" {
			return nil, errors.New(msg)
		}
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		// codice 1: nessun file
	}
	var list []string
	seen := map[string]bool{}
	for p := range strings.SplitSeq(string(out), "\x00") {
		if p != "" {
			p = filepath.ToSlash(p)
			seen[p] = true
			list = append(list, p)
		}
	}
	for _, p := range ignored(ctx, dir) {
		if !seen[p] {
			list = append(list, p)
		}
	}
	return list, ctx.Err()
}

// ignored elenca i file ignorati da git uno per uno. Senza git, o fuori da una
// repo, non ce ne sono.
func ignored(ctx context.Context, dir string) []string {
	cmd := exec.CommandContext(ctx, "git", "ls-files", "--others", "--ignored", "--exclude-standard", "--directory", "-z")
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		return nil
	}
	var list []string
	for p := range strings.SplitSeq(string(out), "\x00") {
		if p != "" && !strings.HasSuffix(p, "/") { // le cartelle finiscono con /
			list = append(list, p)
		}
	}
	return list
}

func stderr(err error) string {
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return strings.TrimSpace(string(ee.Stderr))
	}
	return ""
}

// Hit è una riga trovata. Col ed End sono offset in byte, Line parte da zero.
type Hit struct {
	Path     string
	Line     int
	Col, End int
	Text     string
	Matches  [][2]int // tutte le occorrenze nella riga, da byte a byte
}

type rgText struct {
	Text  *string
	Bytes string
}

func (t rgText) String() string {
	if t.Text != nil {
		return *t.Text
	}
	b, _ := base64.StdEncoding.DecodeString(t.Bytes)
	return string(b)
}

// Options restringe la ricerca nel testo.
type Options struct {
	Case bool // distingue maiuscole e minuscole
	Word bool // solo parole intere
}

// Text cerca una stringa letterale.
func Text(ctx context.Context, dir, query string, opt Options) ([]Hit, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	args := []string{"--no-config", "--json", "--fixed-strings", "--hidden", "--glob", "!.git"}
	if opt.Case {
		args = append(args, "--case-sensitive")
	} else {
		args = append(args, "--ignore-case")
	}
	if opt.Word {
		args = append(args, "--word-regexp")
	}
	cmd := exec.CommandContext(ctx, "rg", append(args, "-e", query, ".")...)
	cmd.Dir = dir
	var errb bytes.Buffer
	cmd.Stderr = &errb
	pipe, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			return nil, ErrMissing
		}
		return nil, err
	}
	var hits []Hit
	rd := bufio.NewReaderSize(pipe, 64<<10)
	for len(hits) < MaxResults {
		line, err := rd.ReadBytes('\n')
		if err != nil {
			break
		}
		if !bytes.HasPrefix(line, []byte(`{"type":"match"`)) {
			continue
		}
		var m struct {
			Data struct {
				Path       rgText
				Lines      rgText
				LineNumber int `json:"line_number"`
				Submatches []struct{ Start, End int }
			}
		}
		if json.Unmarshal(line, &m) != nil || len(m.Data.Submatches) == 0 {
			continue
		}
		s := m.Data.Submatches[0]
		all := make([][2]int, len(m.Data.Submatches))
		for i, x := range m.Data.Submatches {
			all[i] = [2]int{x.Start, x.End}
		}
		hits = append(hits, Hit{
			Path: strings.TrimPrefix(filepath.ToSlash(m.Data.Path.String()), "./"),
			Line: m.Data.LineNumber - 1, Col: s.Start, End: s.End,
			Text: strings.TrimRight(m.Data.Lines.String(), "\r\n"), Matches: all,
		})
	}
	parent := ctx.Err()
	cancel()
	cmd.Wait()
	if parent != nil {
		return nil, parent
	}
	if len(hits) == 0 && errb.Len() > 0 {
		return nil, errors.New(strings.TrimSpace(errb.String()))
	}
	return hits, nil
}
