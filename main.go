// egg è un editor da terminale per lavorare sulle repository git.
package main

import (
	"fmt"
	"os"
	"path/filepath"

	tea "charm.land/bubbletea/v2"

	"github.com/andreadebortoli2/egg/internal/app"
	"github.com/andreadebortoli2/egg/internal/keymap"
	"github.com/andreadebortoli2/egg/internal/lang"
	"github.com/andreadebortoli2/egg/internal/workspace"
)

var version = "dev"

const usage = `Uso:
  egg              apre la cartella corrente
  egg <percorso>   apre una cartella o un file
  egg --keys       mostra i tasti ricevuti dal terminale
  egg --version    mostra la versione`

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "egg:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	state, err := workspace.File()
	if err != nil {
		return err
	}
	lang.Use(lang.System()) // finché non se ne sceglie una dalla palette
	if s, err := workspace.Load(state); err == nil {
		lang.Use(s.Lang)
	}
	if len(args) > 1 {
		return fmt.Errorf(lang.T("troppi argomenti\n\n%s"), lang.T(usage))
	}
	path := "."
	if len(args) == 1 {
		switch args[0] {
		case "-h", "--help":
			fmt.Println(lang.T(usage))
			return nil
		case "--version":
			fmt.Println("egg", version)
			return nil
		case "--keys":
			_, err := tea.NewProgram(keys{}).Run()
			return err
		}
		path = args[0]
	}
	root, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	info, err := os.Stat(root)
	if err != nil {
		return err
	}
	file := ""
	if !info.IsDir() {
		root, file = filepath.Dir(root), root
	}
	m := app.New(root, file, state)
	m.EnableLSP()
	defer m.Close()
	_, err = tea.NewProgram(m).Run()
	return err
}

// keys mostra come arrivano i tasti, per verificare le scorciatoie.
type keys struct{ lines []string }

func (k keys) Init() tea.Cmd { return nil }

func (k keys) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		if msg.String() == "ctrl+q" {
			return k, tea.Quit
		}
		note := ""
		if keymap.Lookup(msg.String()) != keymap.None {
			note = lang.T("  ← scorciatoia di egg")
		}
		k.lines = append(k.lines, fmt.Sprintf(lang.T("%-18s testo=%q codice=%q base=%q%s"), msg.String(), msg.Text, msg.Code, msg.BaseCode, note))
	case tea.PasteMsg:
		k.lines = append(k.lines, fmt.Sprintf(lang.T("incolla: %q"), msg.Content))
	case tea.KeyboardEnhancementsMsg:
		k.lines = append(k.lines, lang.T("il terminale distingue tutti i modificatori"))
	}
	if len(k.lines) > 15 {
		k.lines = k.lines[len(k.lines)-15:]
	}
	return k, nil
}

func (k keys) View() tea.View {
	s := lang.T("Premi le scorciatoie da provare: ctrl+shift+l, ctrl+ò, ctrl+v, ctrl+shift+g. Esci con ctrl+q.\n\n")
	for _, l := range k.lines {
		s += l + "\n"
	}
	return tea.NewView(s)
}
