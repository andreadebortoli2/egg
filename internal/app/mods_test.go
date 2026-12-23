package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/andreadebortoli2/egg/internal/theme"
)

func TestRigheDaTastiera(t *testing.T) {
	h := openText(t, "uno\ndue\ntre")
	h.keys("alt+down")
	h.text("due\nuno\ntre")
	h.keys("alt+up", "alt+shift+down")
	h.text("uno\nuno\ndue\ntre")
	h.keys("ctrl+z", "ctrl+z", "ctrl+z")
	h.text("uno\ndue\ntre")
	h.m.doc().ed.ReadOnly = "prova"
	h.keys("alt+down")
	h.see("Sola lettura")
	h.text("uno\ndue\ntre")
}

func TestNuovoFileECartella(t *testing.T) {
	h := openText(t, "x")
	h.keys("alt+n")
	h.see("Nuova cartella")
	h.typ("a/b")
	h.keys("enter")
	h.see("Cartella creata: a/b")
	if i, err := os.Stat(filepath.Join(h.m.root, "a", "b")); err != nil || !i.IsDir() {
		t.Fatal(err)
	}
	h.keys("ctrl+b") // l'albero è sulla cartella nuova
	h.keys("ctrl+n")
	h.typ("c.txt")
	h.keys("enter")
	if p := h.m.rel(h.m.doc().path); p != "a/b/c.txt" {
		t.Fatal(p)
	}
	h.keys("ctrl+b", "N")
	h.see("Nuova cartella")
	h.typ("d")
	h.keys("enter")
	if _, err := os.Stat(filepath.Join(h.m.root, "a", "b", "d")); err != nil {
		t.Fatal(err)
	}
}

func TestTema(t *testing.T) {
	defer theme.Use("")
	h := openText(t, "x")
	before := h.m.View().Content
	h.keys("ctrl+p")
	h.typ(">cambia tema")
	h.keys("enter")
	h.see("● attuale")
	h.typ("terra")
	h.keys("enter")
	if theme.Name() != "Terra" || h.m.View().Content == before {
		t.Fatal(theme.Name())
	}
	theme.Use("")
	New(h.m.root, "", h.m.stateFile) // al prossimo avvio
	if theme.Name() != "Terra" {
		t.Fatal("tema dimenticato")
	}
}

func TestIcone(t *testing.T) {
	h := openText(t, "x")
	const file = "\uf0f6" // icona dei .txt
	if !strings.Contains(h.m.View().Content, file) {
		t.Fatal("icona assente")
	}
	h.keys("ctrl+p")
	h.typ(">icone")
	h.keys("enter")
	if strings.Contains(h.m.View().Content, file) || !New(h.m.root, "", h.m.stateFile).noIcons {
		t.Fatal("icone non nascoste o scelta dimenticata")
	}
}

func TestAiuto(t *testing.T) {
	h := openText(t, "x")
	for _, size := range [][2]int{{100, 30}, {130, 12}, {60, 40}, {31, 8}} {
		h.send(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		h.keys("f10")
		h.see("Comandi base")
		lines := strings.Split(h.m.View().Content, "\n")
		if len(lines) != size[1] {
			t.Fatal(size, len(lines))
		}
		for i, l := range lines {
			if w := ansi.StringWidth(l); w != size[0] {
				t.Fatalf("%v riga %d larga %d", size, i, w)
			}
		}
		h.keys("esc")
	}
	h.send(tea.WindowSizeMsg{Width: 100, Height: 30})
	h.send(tea.MouseClickMsg{X: 95, Y: 0, Button: tea.MouseLeft})
	h.see("sposta la riga")
	h.typ("z") // chiude senza scrivere
	h.text("x")
	h.keys("f10", "ctrl+p") // una scorciatoia funziona subito
	h.see("Palette")
}

func TestOpzioniRicerca(t *testing.T) {
	h := openText(t, "Città città cittadina\n\t\tcitta\n"+strings.Repeat("è ", 200)+"citta\n")
	h.send(tea.WindowSizeMsg{Width: 100, Height: 30})
	h.keys("ctrl+p")
	h.typ("%citta")
	h.see("3 righe trovate")
	h.see("[ ] Parola intera")
	// la parola è visibile ed evidenziata anche in fondo a una riga lunga
	mark := theme.SGR(theme.Fg, theme.MatchBg, true) + "citta"
	if n := strings.Count(h.m.View().Content, "citta"); n < 4 {
		t.Fatal("occorrenze visibili", n)
	}
	if n := strings.Count(h.m.View().Content, mark); n != 3 {
		t.Fatal("evidenziate", n)
	}
	h.keys("alt+w")
	h.see("[x] Parola intera")
	h.see("2 righe trovate")
	h.keys("alt+w", "ctrl+a")
	h.typ("%CITTA")
	h.see("3 righe trovate")
	h.keys("alt+c")
	h.see("[x] Maiuscole/minuscole")
	h.see("0 righe trovate")
	h.send(tea.MouseClickMsg{X: h.m.boxX() + 3, Y: boxY + 2, Button: tea.MouseLeft})
	h.see("[ ] Maiuscole/minuscole")
	h.see("3 righe trovate")
	for i, l := range strings.Split(h.m.View().Content, "\n") {
		if w := ansi.StringWidth(l); w != 100 {
			t.Fatalf("riga %d larga %d", i, w)
		}
	}
	h.keys("ctrl+a")
	h.typ(">esci") // fuori dalla ricerca le opzioni spariscono
	if strings.Contains(ansi.Strip(h.m.View().Content), "Parola intera") {
		t.Fatal("opzioni ancora visibili")
	}
}
