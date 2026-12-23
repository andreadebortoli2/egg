package app

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/andreadebortoli2/egg/internal/theme"
)

func TestPaletteTrovaEnv(t *testing.T) {
	dir := t.TempDir()
	if out, err := exec.Command("git", "init", "-q", dir).CombinedOutput(); err != nil {
		t.Fatal(string(out))
	}
	write(t, filepath.Join(dir, ".gitignore"), ".env\n")
	write(t, filepath.Join(dir, ".env"), "A=1\n")
	write(t, filepath.Join(dir, ".env.example"), "A=\n")
	h := start(t, dir, "")
	h.keys("ctrl+p")
	h.typ(".env")
	h.keys("enter")
	if d := h.m.doc(); d == nil || filepath.Base(d.path) != ".env" {
		t.Fatal("la palette non ha aperto .env")
	}
}

func TestAlberoIgnorati(t *testing.T) {
	dir := t.TempDir()
	for _, d := range []string{dir, filepath.Join(dir, "cache", "interna"), filepath.Join(dir, "altra")} {
		if out, err := exec.Command("git", "init", "-q", d).CombinedOutput(); err != nil {
			t.Fatal(string(out))
		}
	}
	write(t, filepath.Join(dir, ".gitignore"), "*.dat\ncache/\n")
	write(t, filepath.Join(dir, "a.dat"), "")
	write(t, filepath.Join(dir, "b.txt"), "")
	write(t, filepath.Join(dir, "cache", "interna", "c.txt"), "")
	write(t, filepath.Join(dir, "altra", "d.txt"), "")
	h := start(t, dir, "")
	for _, d := range []string{"cache", "cache/interna", "altra"} {
		h.m.tree.SetExpanded(d, true)
	}
	h.run(h.m.loadTree())
	check := func(name string, c theme.RGB, want bool) {
		t.Helper()
		for _, l := range h.m.tree.View(40, 30, false, "", false) {
			if strings.Contains(ansi.Strip(l), name) {
				if got := strings.Contains(l, theme.Muted(c, theme.Panel)+name); got != want {
					t.Errorf("%s: tenue %v", name, got)
				}
				return
			}
		}
		t.Error("manca", name)
	}
	check("a.dat", theme.Fg, true)
	check("b.txt", theme.Fg, false)
	check("cache", theme.Blue, true)
	check("interna", theme.Blue, true)
	check("c.txt", theme.Fg, true) // in un'altra repo, dentro una cartella ignorata
	check("altra", theme.Blue, false)
	check("d.txt", theme.Fg, false)

	// tolta la regola, il file torna normale da solo
	write(t, filepath.Join(dir, ".gitignore"), "cache/\n")
	h.run(h.m.loadTree())
	check("a.dat", theme.Fg, false)
}
