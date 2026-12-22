// Package workspace ricorda le repo aperte e i loro tab.
package workspace

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/andreadebortoli2/egg/internal/buffer"
)

const maxRecent = 50

type Tab struct {
	Path string `json:"path"` // relativo alla repo, o assoluto se fuori
	Line int    `json:"line"`
	Col  int    `json:"col"`
}

type Repo struct {
	Path   string    `json:"path"`
	Opened time.Time `json:"opened"`
	Tabs   []Tab     `json:"tabs,omitempty"`
	Active int       `json:"active"`
}

type State struct {
	Repos []Repo `json:"repos"` // dalla più recente
}

// File è il percorso dello stato.
func File() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "egg", "state.json"), nil
}

// SamePath confronta due percorsi; su Windows ignora le maiuscole.
func SamePath(a, b string) bool {
	a, b = filepath.Clean(a), filepath.Clean(b)
	if runtime.GOOS == "windows" {
		return strings.EqualFold(a, b)
	}
	return a == b
}

func Load(file string) (State, error) {
	var s State
	data, err := os.ReadFile(file)
	if errors.Is(err, fs.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return s, err
	}
	err = json.Unmarshal(data, &s)
	return s, err
}

func (s State) Find(path string) (Repo, bool) {
	i := slices.IndexFunc(s.Repos, func(r Repo) bool { return SamePath(r.Path, path) })
	if i < 0 {
		return Repo{}, false
	}
	return s.Repos[i], true
}

func (s *State) remove(path string) {
	s.Repos = slices.DeleteFunc(s.Repos, func(r Repo) bool { return SamePath(r.Path, path) })
}

// Update rilegge il file, così più finestre di egg non si sovrascrivono, e
// porta la repo in cima all'elenco.
func Update(file string, r Repo) (State, error) {
	s, err := Load(file)
	if err != nil {
		var syn *json.SyntaxError
		if !errors.As(err, &syn) {
			return s, err
		}
		os.Rename(file, file+".rotto") // si riparte da capo senza perderlo
		s = State{}
	}
	s.remove(r.Path)
	s.Repos = append([]Repo{r}, s.Repos...)
	if len(s.Repos) > maxRecent {
		s.Repos = s.Repos[:maxRecent]
	}
	return s, save(file, s)
}

// Forget toglie una repo dall'elenco.
func Forget(file, path string) (State, error) {
	s, err := Load(file)
	if err != nil {
		return s, err
	}
	s.remove(path)
	return s, save(file, s)
}

func save(file string, s State) error {
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return buffer.WriteAtomic(file, data, 0o600)
}
