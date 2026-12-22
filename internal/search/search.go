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
	"strings"
)

var ErrMissing = errors.New("ripgrep non trovato: installalo con «scoop install ripgrep»")

// MaxResults limita i risultati della ricerca nel testo.
const MaxResults = 1000

// Files elenca i file della cartella, rispettando .gitignore.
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
		return nil, ctx.Err() // codice 1: nessun file
	}
	list := strings.Split(strings.TrimSuffix(string(out), "\x00"), "\x00")
	for i := range list {
		list[i] = filepath.ToSlash(list[i])
	}
	return list, nil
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

// Text cerca una stringa letterale. Le maiuscole contano solo se presenti
// nella ricerca.
func Text(ctx context.Context, dir, query string) ([]Hit, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	cmd := exec.CommandContext(ctx, "rg", "--no-config", "--json", "--fixed-strings", "--smart-case",
		"--hidden", "--glob", "!.git", "-e", query, ".")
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
		hits = append(hits, Hit{
			Path: strings.TrimPrefix(filepath.ToSlash(m.Data.Path.String()), "./"),
			Line: m.Data.LineNumber - 1, Col: s.Start, End: s.End,
			Text: strings.TrimRight(m.Data.Lines.String(), "\r\n"),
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
