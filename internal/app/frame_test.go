package app

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/andreadebortoli2/egg/internal/lang"
	"github.com/andreadebortoli2/egg/internal/workspace"
)

// find dice dove si vede un testo sullo schermo.
func (h *harness) find(s string) (x, y int) {
	h.t.Helper()
	screen := ansi.Strip(h.m.View().Content)
	for y, l := range strings.Split(screen, "\n") {
		if before, _, ok := strings.Cut(l, s); ok {
			return ansi.StringWidth(before), y
		}
	}
	h.t.Fatalf("manca %q in:\n%s", s, screen)
	return 0, 0
}

func (h *harness) click(x, y int) {
	h.send(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
}

func (h *harness) clickOn(s string) {
	h.t.Helper()
	h.click(h.find(s))
}

// I clic devono cadere su quello che si vede, bordi compresi.
func TestClicNeiRiquadri(t *testing.T) {
	dir, git := gitRepo(t)
	write(t, filepath.Join(dir, "primo.txt"), "alfa\nbeta\ngamma")
	write(t, filepath.Join(dir, "altro.txt"), "delta")
	git("add", ".")
	git("commit", "-qm", "iniziale")
	write(t, filepath.Join(dir, "altro.txt"), "delta\nepsilon")
	h := start(t, dir, filepath.Join(dir, "primo.txt"))
	h.see("┤ primo.txt   × ├─")
	h.see("│ f10 aiuto")

	x, y := h.find("mma")
	h.click(x, y)
	if p := h.m.doc().ed.Buf.Primary().Head; p.Line != 2 || p.Col != 2 {
		t.Fatal(p)
	}
	// i bordi non fanno nulla
	for _, p := range [][2]int{{h.m.w - 1, 2}, {h.m.mainX() - 1, 2}, {50, h.m.h - 2}, {50, h.m.h - 1}} {
		h.click(p[0], p[1])
		if q := h.m.doc().ed.Buf.Primary().Head; q.Line != 2 || q.Col != 2 {
			t.Fatal(p, q)
		}
	}
	h.click(3, h.m.h-2)
	if h.m.focus != onEditor {
		t.Fatal("il bordo sotto l'albero non è una riga")
	}
	h.clickOn("altro.txt") // nell'albero
	h.see("─ primo.txt   × ┤ altro.txt   × ├─")
	h.clickOn("primo.txt   ×") // nel tab
	h.see("┤ primo.txt   × ├ altro.txt   × ─")

	h.keys("ctrl+b") // senza albero
	x, y = h.find("beta")
	h.click(x+1, y)
	if p := h.m.doc().ed.Buf.Primary().Head; p.Line != 1 || p.Col != 1 {
		t.Fatal(p)
	}
	h.keys("ctrl+b", "ctrl+shift+g")
	h.see("─ MODIFICHE 1 ─")
	h.clickOn("iniziale")
	if !h.m.diff.OnCommits {
		t.Fatal("clic sul commit")
	}
	h.see("├─ COMMIT ─")
	h.clickOn("M altro.txt")
	if h.m.diff.OnCommits {
		t.Fatal("clic sul file")
	}
	h.clickOn("f10 aiuto")
	if !h.m.help {
		t.Fatal("clic sull'aiuto")
	}
}

// Con tanti tab quello attivo si vede sempre tutto, con i suoi segni.
func TestTabCheScorrono(t *testing.T) {
	dir := t.TempDir()
	h := start(t, dir, "")
	for i := range 9 {
		f := filepath.Join(dir, fmt.Sprintf("file_numero_%d.txt", i))
		write(t, f, "x")
		h.run(h.m.open(f, nil))
	}
	for i := range 9 {
		h.run(h.m.activate(i))
		h.see(fmt.Sprintf("┤ file_numero_%d.txt   × ├", i))
		h.clickOn(fmt.Sprintf("file_numero_%d.txt   ×", i))
		if h.m.active != i {
			t.Fatal(i, h.m.active)
		}
	}
}

func TestCambiaLingua(t *testing.T) {
	defer lang.Use(lang.Italian)
	dir := t.TempDir()
	write(t, filepath.Join(dir, "a.txt"), "x")
	h := start(t, dir, "")
	h.see("f10 aiuto")
	for _, code := range []string{lang.English, lang.Italian} { // si trova per prima in ogni lingua
		lang.Use(code)
		for _, q := range []string{">language", ">lingua"} {
			h.run(h.m.openPalette(q))
			if it, ok := h.m.overlay.Selected(); !ok || !strings.HasPrefix(it.Label, "Language / Lingua") {
				t.Fatal(code, q, it.Label)
			}
			h.keys("esc")
		}
	}
	h.run(h.m.pickLang())
	h.see("Italiano")
	h.see("● attuale")
	h.keys("down")
	h.keys("enter")
	h.see("f10 help")
	h.see("Language: English")
	h.see("open another repo")
	if s, err := workspace.Load(h.m.stateFile); err != nil || s.Lang != lang.English {
		t.Fatal(s.Lang, err)
	}
	h.keys("f10")
	h.see("Basic commands")
	h.see("file tree")
	h.keys("esc")
	h.m.askDelete("a.txt")
	h.see("[d] delete")
}
