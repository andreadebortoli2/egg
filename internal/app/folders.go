package app

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/andreadebortoli2/egg/internal/lang"
	"github.com/andreadebortoli2/egg/internal/palette"
	"github.com/andreadebortoli2/egg/internal/workspace"
)

// homeDir si sostituisce nei test, che non devono guardare il PC vero.
var homeDir = os.UserHomeDir

// foldersMsg porta le cartelle trovate sul PC e quali recenti sono repository.
type foldersMsg struct {
	list []workspace.Folder
	git  map[string]bool
}

// removeKey è il tasto finto del pulsante × di una riga.
const removeKey = "remove"

func (m *Model) findFolders() tea.Cmd {
	var recent []string
	for _, r := range m.state.Repos {
		recent = append(recent, r.Path)
	}
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		home, _ := homeDir()
		msg := foldersMsg{git: map[string]bool{}}
		for _, r := range recent {
			msg.git[r] = workspace.IsRepo(r)
		}
		msg.list = workspace.Folders(ctx, home, recent)
		return msg
	}
}

func gitBadge(yes bool) string {
	if yes {
		return "git"
	}
	return "   "
}

// folderItems elenca le cartelle recenti e poi le altre.
func (m *Model) folderItems() []palette.Item {
	var items []palette.Item
	shown := map[string]bool{strings.ToLower(m.root): true}
	for _, r := range m.state.Repos {
		if workspace.SamePath(r.Path, m.root) {
			continue
		}
		shown[strings.ToLower(r.Path)] = true
		items = append(items, palette.Item{Label: filepath.Base(r.Path), Detail: r.Path, Value: r.Path,
			Badge: gitBadge(m.folders.git[r.Path]), Removable: true})
	}
	for _, f := range m.folders.list {
		if !shown[strings.ToLower(f.Path)] {
			items = append(items, palette.Item{Label: filepath.Base(f.Path), Detail: f.Path, Value: f.Path, Badge: gitBadge(f.Git), Faint: true})
		}
	}
	return items
}

func (m *Model) pickFolder() tea.Cmd {
	p := palette.New(lang.T("Apri cartella"), "")
	p.Hint = lang.T("scrivi un nome o un percorso; tab entra nella cartella, canc toglie dalle recenti")
	o := m.show(p, func(it palette.Item, ok bool) tea.Cmd {
		if ok {
			return m.openRepo(it.Value.(string))
		}
		m.fail(lang.T("Cartella non trovata"))
		return nil
	})
	o.folders = true
	p.SetItems(m.folderItems())
	if m.folders.list == nil {
		p.Note = lang.T("Cerco le cartelle…")
	}
	o.change = func(s string) tea.Cmd {
		m.seq++
		p.Unfiltered = looksLikePath(s)
		if !p.Unfiltered {
			p.SetItems(m.folderItems())
			return nil
		}
		p.Note = ""
		seq, root := m.seq, m.root
		return func() tea.Msg { return itemsMsg{seq, completeDir(root, s), ""} }
	}
	enter := func(dir string) (tea.Cmd, bool) {
		sep := string(filepath.Separator)
		p.Input = palette.NewInput(strings.TrimSuffix(dir, sep) + sep)
		p.Reset()
		return o.change(p.Input.Value()), true
	}
	o.key = func(k string) (tea.Cmd, bool) {
		it, ok := p.Selected()
		path, _ := it.Value.(string)
		text := p.Input.Value()
		switch {
		case k == "tab" && ok:
			// la prima voce è la cartella in cui si è già
			if strings.HasSuffix(text, string(filepath.Separator)) && workspace.SamePath(expandHome(text), path) {
				p.Scroll(1)
				return nil, true
			}
			return enter(path)
		case k == "shift+tab" && p.Unfiltered:
			dir := expandHome(text)
			if filepath.IsAbs(dir) {
				return enter(filepath.Dir(filepath.Clean(dir)))
			}
		case (k == removeKey || k == "delete" && p.Input.AtEnd()) && ok && it.Removable:
			return m.forget(path), true
		}
		return nil, k == "tab" || k == "shift+tab"
	}
	return m.findFolders()
}

func (m *Model) onFolders(msg foldersMsg) {
	m.folders = msg
	if o := m.overlay; o != nil && o.folders && !o.Unfiltered {
		o.Note = ""
		if len(m.folderItems()) == 0 {
			o.Note = lang.T("Nessuna cartella trovata: scrivi un percorso")
		}
		o.SetItems(m.folderItems())
	}
}
