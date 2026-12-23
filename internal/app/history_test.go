package app

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/andreadebortoli2/egg/internal/buffer"
	"github.com/andreadebortoli2/egg/internal/lsp"
)

func gitRepo(t *testing.T) (string, func(...string)) {
	dir := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s", args, out)
		}
	}
	git("init", "-q", "-b", "main")
	cfg := filepath.Join(dir, ".git", "config")
	write(t, cfg, read(t, cfg)+"[user]\n\tname = Test\n\temail = test@example.com\n[commit]\n\tgpgsign = false\n[core]\n\tautocrlf = false\n")
	return dir, git
}

func (h *harness) hide(no string) {
	h.t.Helper()
	if s := ansi.Strip(h.m.View().Content); strings.Contains(s, no) {
		h.t.Fatalf("%q non doveva esserci in:\n%s", no, s)
	}
}

func TestSequenzaCommento(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "a.go")
	write(t, f, "uno\ndue")
	h := start(t, dir, f)
	h.keys("ctrl+k")
	h.see("ctrl+k…")
	h.keys("ctrl+k", "ctrl+space", "ctrl+c") // il primo tasto ripetuto e ctrl da solo non annullano
	h.text("// uno\ndue")
	h.keys("ctrl+k", "ctrl+u")
	h.text("uno\ndue")
	h.keys("ctrl+k", "esc")
	h.hide("ctrl+k…")
	h.keys("ctrl+k", "x") // un altro tasto annulla e non scrive
	h.text("uno\ndue")
	h.keys("ctrl+a", "ctrl+k", "ctrl+c")
	h.text("// uno\n// due")
	h.keys("ctrl+z")
	h.text("uno\ndue")

	h = openText(t, "x")
	h.keys("ctrl+k", "ctrl+c")
	h.see("Non so come si commentano")
	h.text("x")
}

func TestCronologiaEScarta(t *testing.T) {
	old := logPage
	logPage = 5
	defer func() { logPage = old }()
	dir, git := gitRepo(t)
	f := filepath.Join(dir, "a.txt")
	for i := range 12 {
		write(t, f, fmt.Sprintf("riga %d\n", i))
		if i == 3 {
			write(t, filepath.Join(dir, "b.txt"), "b\n")
		}
		git("add", ".")
		git("commit", "-q", "-m", fmt.Sprintf("commit %d\n\ncorpo %d", i, i))
	}
	h := start(t, dir, f)
	h.typ("X")
	h.keys("ctrl+shift+g")
	h.see("MODIFICHE 1")
	h.see("commit 11")
	h.see("Xriga 11")
	for _, size := range [][2]int{{100, 30}, {100, 8}, {40, 12}, {60, 5}} { // misure giuste con entrambe le liste
		h.send(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		for range 2 {
			for i, l := range strings.Split(h.m.View().Content, "\n") {
				if w := ansi.StringWidth(l); w != size[0] {
					t.Fatalf("%v riga %d larga %d", size, i, w)
				}
			}
			h.keys("tab")
		}
	}
	h.send(tea.WindowSizeMsg{Width: 100, Height: 30})
	h.keys("tab")
	h.see("corpo 11")
	h.see("+ riga 11")
	for range 11 {
		h.keys("down")
	}
	h.see("corpo 0")
	if len(h.m.diff.Commits) != 12 {
		t.Fatal(len(h.m.diff.Commits))
	}
	h.keys("delete") // sui commit non scarta nulla
	h.hide("Scartare")

	// un nuovo commit compare in cima e la selezione resta dov'era
	git("commit", "-q", "-a", "-m", "nuovo")
	h.send(tickMsg{})
	h.run(h.m.loadStatus())
	if len(h.m.diff.Commits) != 13 {
		t.Fatal(len(h.m.diff.Commits))
	}
	h.see("corpo 0")

	h.run(h.m.openChanges(true, "b.txt"))
	h.see("COMMIT DI b.txt")
	h.see("corpo 3")
	if len(h.m.diff.Commits) != 1 {
		t.Fatal(len(h.m.diff.Commits))
	}
	h.keys("esc")
	h.hide("COMMIT DI")
	h.keys("esc")
	if h.m.changes {
		t.Fatal("ancora aperto")
	}

	// scarta: un file modificato
	h.m.focus = onEditor
	h.typ("Y")
	h.keys("ctrl+shift+g", "delete")
	h.see("Scartare le modifiche?")
	h.keys("esc")
	if len(h.m.st.Files) != 1 {
		t.Fatal("annullare non deve toccare nulla")
	}
	h.keys("delete", "s")
	onDisk(t, f, "Xriga 11\n")
	if len(h.m.st.Files) != 0 {
		t.Fatalf("%+v", h.m.st.Files)
	}
	h.text("Xriga 11\n")
}

func TestStashDallaPalette(t *testing.T) {
	dir, git := gitRepo(t)
	f := filepath.Join(dir, "a.txt")
	write(t, f, "uno\n")
	git("add", ".")
	git("commit", "-q", "-m", "x")
	h := start(t, dir, f)
	h.typ("X")
	h.keys("ctrl+p")
	h.typ(">stash metti")
	h.keys("enter")
	h.typ("prova")
	h.keys("enter")
	onDisk(t, f, "uno\n")
	h.text("uno\n")
	h.keys("ctrl+p")
	h.typ(">stash riprendi")
	h.keys("enter")
	h.see("On main: prova")
	h.keys("enter")
	onDisk(t, f, "Xuno\n")
	h.text("Xuno\n")
}

func TestRinominaSimbolo(t *testing.T) {
	h := openText(t, "è uno\ndue uno")
	other := filepath.Join(h.m.root, "b.txt")
	write(t, other, "\ufeffuno\r\nuno\r\n")
	d := h.m.doc()
	edits := map[string][]lsp.TextEdit{
		d.path: {*edit(0, 2, 5, "tre"), *edit(1, 4, 7, "tre")},
		other:  {*edit(0, 0, 3, "tre"), *edit(1, 0, 3, "tre")},
	}
	plan := func() renamePlanMsg {
		files, err := planRename(h.m.liveTexts(), edits, "uno", lsp.UTF16)
		if err != nil {
			t.Fatal(err)
		}
		return renamePlanMsg{seq: h.m.lspSeq, old: "uno", new: "tre", client: &lsp.Client{}, enc: lsp.UTF16, files: files}
	}
	h.send(plan())
	h.see("Rinominare uno in tre?")
	h.see("4 punti in 2 file")
	h.keys("esc")
	onDisk(t, other, "\ufeffuno\r\nuno\r\n")

	// il file chiuso cambia dopo la richiesta: non si tocca
	msg := plan()
	write(t, other, "altro\r\n")
	if err := writeRename(msg.files[1:], msg.enc); err == nil {
		t.Fatal("doveva accorgersi del cambiamento")
	}
	onDisk(t, other, "altro\r\n")
	if _, err := planRename(h.m.liveTexts(), edits, "uno", lsp.UTF16); err == nil {
		t.Fatal("le modifiche non cadono sul nome")
	}

	write(t, other, "\ufeffuno\r\nuno\r\n")
	if err := writeRename(plan().files[1:], lsp.UTF16); err != nil {
		t.Fatal(err)
	}
	onDisk(t, other, "\ufefftre\r\ntre\r\n")

	// se il secondo file non si può scrivere il primo torna com'era
	third := filepath.Join(h.m.root, "c.txt")
	write(t, other, "uno")
	write(t, third, "uno")
	edits = map[string][]lsp.TextEdit{other: {*edit(0, 0, 3, "tre")}, third: {*edit(0, 0, 3, "tre")}}
	msg = plan()
	os.Remove(third)
	if err := writeRename(msg.files, msg.enc); err == nil {
		t.Fatal("doveva fallire")
	}
	onDisk(t, other, "uno")

	// solo nel file aperto: niente domande, un solo ctrl+z
	edits = map[string][]lsp.TextEdit{d.path: {*edit(0, 2, 5, "tre"), *edit(1, 4, 7, "tre")}}
	h.send(plan())
	h.text("è tre\ndue tre")
	h.see("2 punti in 1 file")
	h.keys("ctrl+z")
	h.text("è uno\ndue uno")
}

func TestUtilizzi(t *testing.T) {
	h := openText(t, "uno\n\tdue uno")
	at := func(l, c int) target {
		p := buffer.Pos{Line: l, Col: c}
		return target{jump{h.m.doc().path, buffer.Sel{Anchor: p, Head: p}}, h.m.doc().ed.Buf.Line(l), c + 3}
	}
	h.send(definitionMsg{seq: h.m.lspSeq, uses: "uno", list: []target{at(1, 5), at(0, 0)}})
	h.see("Utilizzi di uno")
	h.see("a.txt:2")
	h.keys("down", "enter")
	if p := h.m.doc().ed.Buf.Primary().Head; p != (buffer.Pos{Line: 1, Col: 5}) {
		t.Fatal(p)
	}
}
