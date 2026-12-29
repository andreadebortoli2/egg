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
	"sync"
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
	Theme   string `json:"theme,omitempty"`
	Lang    string `json:"lang,omitempty"` // vuota finché non si sceglie
	NoIcons bool   `json:"noIcons,omitempty"`
	Side    int    `json:"side,omitempty"` // larghezza della colonna laterale, 0 automatica
	Repos   []Repo `json:"repos"`          // dalla più recente
}

// File è il percorso dello stato.
func File() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "egg", "state.json"), nil
}

// SamePath confronta due percorsi; su Windows e macOS ignora le maiuscole.
func SamePath(a, b string) bool {
	a, b = filepath.Clean(a), filepath.Clean(b)
	if runtime.GOOS == "windows" || runtime.GOOS == "darwin" {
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

// writing evita che due salvataggi di questa finestra si sovrappongano.
var writing sync.Mutex

// edit rilegge il file, così più finestre di egg non si sovrascrivono, e lo
// riscrive con la modifica f.
func edit(file string, f func(*State)) (State, error) {
	writing.Lock()
	defer writing.Unlock()
	s, err := Load(file)
	if err != nil {
		var syn *json.SyntaxError
		if !errors.As(err, &syn) {
			return s, err
		}
		os.Rename(file, file+".rotto") // si riparte da capo senza perderlo
		s = State{}
	}
	f(&s)
	return s, save(file, s)
}

// Update porta la repo in cima all'elenco.
func Update(file string, r Repo) (State, error) {
	return edit(file, func(s *State) {
		s.remove(r.Path)
		s.Repos = append([]Repo{r}, s.Repos...)
		if len(s.Repos) > maxRecent {
			s.Repos = s.Repos[:maxRecent]
		}
	})
}

// SetTheme ricorda il tema scelto.
func SetTheme(file, name string) error {
	_, err := edit(file, func(s *State) { s.Theme = name })
	return err
}

// SetLang ricorda la lingua scelta.
func SetLang(file, code string) error {
	_, err := edit(file, func(s *State) { s.Lang = code })
	return err
}

// SetNoIcons ricorda se l'albero va mostrato senza icone.
func SetNoIcons(file string, hide bool) error {
	_, err := edit(file, func(s *State) { s.NoIcons = hide })
	return err
}

// SetSide ricorda la larghezza della colonna laterale.
func SetSide(file string, w int) error {
	_, err := edit(file, func(s *State) { s.Side = w })
	return err
}

// Forget toglie una repo dall'elenco.
func Forget(file, path string) (State, error) {
	return edit(file, func(s *State) { s.remove(path) })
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
