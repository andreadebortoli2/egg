package app

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/andreadebortoli2/egg/internal/buffer"
	"github.com/andreadebortoli2/egg/internal/workspace"
)

func init() {
	homeDir = func() (string, error) { return "", errors.New("nei test non si guarda il PC") }
}

func gitIn(t testing.TB, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@t", "-c", "core.autocrlf=false"}, args...)...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatal(args, string(out))
	}
}

func (h *harness) mouse(kind string, x, y int) {
	ms := tea.Mouse{X: x, Y: y, Button: tea.MouseLeft}
	switch kind {
	case "giù":
		h.send(tea.MouseClickMsg(ms))
	case "muovi":
		h.send(tea.MouseMotionMsg(ms))
	case "su":
		h.send(tea.MouseReleaseMsg(ms))
	}
}

func TestLarghezza(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "a.txt"), "uno due\n")
	h := start(t, dir, filepath.Join(dir, "a.txt"))
	auto := h.m.sideW()
	drag := func(to int) {
		h.mouse("giù", h.m.sideW()+1, 10)
		h.mouse("muovi", to+1, 12)
		h.mouse("su", to+1, 12)
		for y, l := range strings.Split(ansi.Strip(h.m.View().Content), "\n") {
			if n := ansi.StringWidth(l); n != h.m.w {
				t.Fatalf("riga %d larga %d", y, n)
			}
		}
	}
	drag(40)
	if h.m.sideW() != 40 {
		t.Fatal(h.m.sideW())
	}
	if s, _ := workspace.Load(h.m.stateFile); s.Side != 40 {
		t.Fatal("non ricordata", s.Side)
	}
	if New(dir, "", h.m.stateFile).side != 40 {
		t.Fatal("non riletta")
	}
	h.keys("ctrl+shift+g") // la stessa per le modifiche
	if h.m.sideW() != 40 {
		t.Fatal(h.m.sideW())
	}
	h.keys("esc")
	drag(1)
	if h.m.sideW() != 14 {
		t.Fatal(h.m.sideW())
	}
	drag(99)
	if h.m.sideW() != h.m.w-26 {
		t.Fatal(h.m.sideW())
	}
	if s, e := h.m.doc().ed.Buf.Primary().Range(); s != e {
		t.Fatal("trascinando si è selezionato del testo")
	}
	h.m.sideClick = time.Time{}
	h.mouse("giù", h.m.sideW()+2, 10)
	h.mouse("su", h.m.sideW()+2, 10)
	h.mouse("giù", h.m.sideW()+2, 10)
	h.mouse("su", h.m.sideW()+2, 10)
	if h.m.sideW() != auto {
		t.Fatal("doppio clic", h.m.sideW(), auto)
	}
}

func TestApriCartella(t *testing.T) {
	base := t.TempDir()
	for _, d := range []string{"home/progetti/alfa/.git", "home/progetti/beta/dentro", "qui", "vecchia/.git"} {
		os.MkdirAll(filepath.Join(base, filepath.FromSlash(d)), 0o755)
	}
	old := homeDir
	homeDir = func() (string, error) { return filepath.Join(base, "home"), nil }
	defer func() { homeDir = old }()
	h := start(t, filepath.Join(base, "vecchia"), "")
	h.run(h.m.openRepo(filepath.Join(base, "qui")))

	h.keys("ctrl+o")
	h.see("vecchia")
	h.see("alfa")
	h.typ("beta")
	h.keys("tab") // si entra
	h.see("Apri ")
	h.see("dentro")
	h.keys("tab", "tab", "shift+tab", "shift+tab")
	h.see("alfa")
	h.keys("esc")

	h.keys("ctrl+o")
	h.typ("alfa")
	h.keys("enter")
	if filepath.Base(h.m.root) != "alfa" {
		t.Fatal(h.m.root)
	}

	// × toglie dalle recenti; la cartella resta sul disco e tra le trovate
	h.keys("ctrl+o")
	recent := func(name string) bool {
		for _, r := range h.m.state.Repos {
			if filepath.Base(r.Path) == name {
				return true
			}
		}
		return false
	}
	if !recent("vecchia") || !recent("qui") {
		t.Fatal(h.m.state.Repos)
	}
	for y, l := range strings.Split(ansi.Strip(h.m.View().Content), "\n") {
		if strings.Contains(l, "vecchia") && strings.Contains(l, "×") && y > 2 {
			h.mouse("giù", h.m.boxX()+h.m.boxW()-4, y)
			break
		}
	}
	if recent("vecchia") || h.m.overlay == nil {
		t.Fatal("non tolta")
	}
	h.typ("qui")
	h.keys("delete") // anche mentre si filtra
	if recent("qui") || h.m.overlay == nil {
		t.Fatal("canc non toglie")
	}
	if _, err := os.Stat(filepath.Join(base, "vecchia")); err != nil {
		t.Fatal(err)
	}
}

func TestFiltriTrova(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "a.txt"), "foo Foo food\n")
	h := start(t, dir, filepath.Join(dir, "a.txt"))
	h.send(tea.WindowSizeMsg{Width: 130, Height: 30})
	h.keys("ctrl+f")
	h.typ("Foo")
	h.see("1/3")
	h.keys("alt+c")
	h.see("[x] Maiuscole/minuscole")
	h.see("1/1")
	h.keys("alt+c", "alt+w")
	h.see("1/2")
	for _, w := range []int{130, 100, 80, 50} { // i filtri si cliccano a ogni larghezza
		h.send(tea.WindowSizeMsg{Width: w, Height: 30})
		h.m.View()
		last := strings.Split(ansi.Strip(h.m.View().Content), "\n")[29]
		for i, b := range h.m.findBtn {
			if got := ansi.Cut(last, b[0], b[1]); !strings.HasPrefix(got, "[") || !strings.HasSuffix(got, []string{keyCase, keyWord}[i]) {
				t.Errorf("larghezza %d: %q in %q", w, got, last)
			}
		}
		was := h.m.searchOpt.Case
		h.mouse("giù", h.m.findBtn[0][0]+1, 29)
		if h.m.searchOpt.Case == was || !h.m.finding {
			t.Error("il clic non cambia il filtro")
		}
	}
}

func TestRigheModificate(t *testing.T) {
	dir := t.TempDir()
	gitIn(t, dir, "init", "-q")
	f := filepath.Join(dir, "a.txt")
	write(t, f, "uno\r\ndue\r\ntre\r\nquattro\r\n")
	gitIn(t, dir, "add", ".")
	gitIn(t, dir, "commit", "-qm", "x")
	write(t, filepath.Join(dir, "nuovo.txt"), "x\n")
	h := start(t, dir, f)
	h.run(h.m.loadStatus())
	h.hide("  1│")
	h.keys("down", "end")
	h.typ("X")
	h.see("2│ dueX")
	h.keys("down", "down", "home", "shift+down", "delete") // via «quattro»
	h.see("4▔")
	h.keys("ctrl+s")
	h.see("2│ dueX") // resta dopo il salvataggio
	gitIn(t, dir, "commit", "-qam", "y")
	h.run(h.m.loadStatus())
	h.hide("  2│")
	h.hide("▔")
	h.run(h.m.open(filepath.Join(dir, "nuovo.txt"), nil))
	h.hide("  1│")
}

func BenchmarkTastoConSegni(b *testing.B) {
	m := bigModel(b)
	d := m.doc()
	marks := make([]buffer.Mark, d.ed.Buf.LineCount())
	for i := range marks {
		marks[i] = buffer.LineChanged
	}
	d.ed.SetMarks(marks)
	benchKey(b, m, "a")
}
