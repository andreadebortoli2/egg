package app

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func numbered(from, to int) []string {
	var out []string
	for i := from; i <= to; i++ {
		out = append(out, fmt.Sprintf("riga %d", i))
	}
	return out
}

// Invio entra nel diff in sola lettura, e apre il file sulla riga scelta.
func TestNavigareNelDiff(t *testing.T) {
	dir, git := gitRepo(t)
	f, b := filepath.Join(dir, "a.txt"), filepath.Join(dir, "b.txt")
	lines := numbered(1, 100)
	write(t, f, strings.Join(lines, "\n")+"\n")
	write(t, b, "b\n")
	git("add", ".")
	git("commit", "-q", "-m", "primo")
	lines[9] = "cambiata 10"
	lines = append(lines[:59], lines[60:]...) // via la riga 60
	text := strings.Join(lines, "\n") + "\n"
	write(t, f, text)
	write(t, b, "b\nbb\n")

	h := start(t, dir, "")
	at := func(want string) {
		t.Helper()
		if h.m.changes || h.m.doc() == nil {
			t.Fatal("il file non si è aperto")
		}
		if got := h.m.doc().ed.Buf.Line(h.m.doc().ed.Buf.Primary().Head.Line); got != want {
			t.Fatalf("%q invece di %q", got, want)
		}
	}
	h.keys("ctrl+shift+g", "enter")
	if !h.m.changes || !h.m.diff.Inside {
		t.Fatal("invio deve entrare nel diff")
	}
	h.see("esc elenco")
	h.keys("delete", "space", "a", "c") // qui dentro si legge soltanto
	if h.m.dialog != nil || h.m.overlay != nil || h.m.st.Files[0].Staged() {
		t.Fatal("un tasto ha cambiato qualcosa")
	}
	h.keys("n", "e") // parte dalla riga tolta: la modifica dopo è la 60
	at("riga 61")

	h.keys("ctrl+shift+g", "enter", "home", "n", "down", "e") // riga nuova
	at("cambiata 10")
	h.keys("ctrl+shift+g", "enter", "end", "p", "p", "p")
	h.see("Nessun'altra modifica sopra")
	h.run(h.m.loadStatus()) // l'aggiornamento non fa uscire né spostare
	line := h.m.diff.Line()
	h.run(h.m.loadDiff())
	if !h.m.diff.Inside || h.m.diff.Line() != line {
		t.Fatal("l'aggiornamento ha spostato la riga")
	}
	h.keys("esc")
	if !h.m.changes || h.m.diff.Inside {
		t.Fatal("esc torna all'elenco")
	}
	h.keys("down", "e")
	at("bb")

	// col mouse: un clic sceglie la riga, il secondo apre
	h.keys("ctrl+shift+g", "up")
	x, y := h.find("riga 13")
	h.click(x, y)
	if !h.m.diff.Inside || !h.m.changes {
		t.Fatal("clic nel diff")
	}
	h.click(x, y)
	at("riga 13")

	// un file che non è più nelle modifiche riporta all'elenco
	h.keys("ctrl+shift+g", "enter")
	git("checkout", "-q", "--", "a.txt")
	h.run(h.m.loadStatus())
	if h.m.diff.Inside {
		t.Fatal("il file mostrato è cambiato")
	}
}

func TestNavigareNeiCommit(t *testing.T) {
	dir, git := gitRepo(t)
	a, b := filepath.Join(dir, "a.txt"), filepath.Join(dir, "sotto", "b.txt")
	write(t, a, "a\n")
	write(t, b, strings.Join(numbered(1, 50), "\n")+"\n")
	git("add", ".")
	git("commit", "-q", "-m", "primo")
	lines := numbered(1, 50)
	lines[29] = "cambiata 30"
	write(t, a, "a\naa\n")
	write(t, b, strings.Join(lines, "\n")+"\n")
	git("commit", "-q", "-am", "secondo\n\n"+strings.Repeat("un messaggio lungo ", 20))

	h := start(t, dir, "")
	h.keys("ctrl+shift+g", "tab", "enter", "n", "n", "down")
	row := func() string {
		_, y := h.find("+ cambiata 30")
		return strings.Split(h.m.View().Content, "\n")[y]
	}
	on := row()
	if h.m.diff.Line() == 0 {
		t.Fatal("riga")
	}
	h.send(tea.WindowSizeMsg{Width: 70, Height: 30}) // il messaggio va a capo in più righe
	h.see("+ cambiata 30")
	for i, l := range strings.Split(h.m.View().Content, "\n") {
		if w := ansi.StringWidth(l); w != 70 {
			t.Fatalf("riga %d larga %d", i, w)
		}
	}
	h.send(tea.WindowSizeMsg{Width: 100, Height: 30})
	if row() != on {
		t.Fatal("la riga scelta è cambiata")
	}
	h.keys("e")
	if h.m.doc().path != b || h.m.doc().ed.Buf.Primary().Head.Line != 29 {
		t.Fatal(h.m.doc().path, h.m.doc().ed.Buf.Primary().Head)
	}

	// un file che non esiste più: lo si dice e si resta nel diff
	os.Remove(a)
	h.keys("ctrl+shift+g", "tab", "enter", "n", "e")
	h.see("a.txt non esiste più")
	if !h.m.changes || !h.m.diff.Inside {
		t.Fatal("si doveva restare nel diff")
	}
}

func TestTrovaNelDiff(t *testing.T) {
	dir, git := gitRepo(t)
	f := filepath.Join(dir, "a.txt")
	write(t, f, "x\n")
	git("add", ".")
	git("commit", "-q", "-m", "Tuorlo nel titolo")
	lines := numbered(1, 80)
	lines[4], lines[39] = "\tun Tuorlo e un tuorlo", strings.Repeat("è ", 70)+"tuorlo"
	write(t, f, strings.Join(lines, "\n")+"\n")
	h := start(t, dir, f)
	count := func(cur, total int) {
		t.Helper()
		h.see(fmt.Sprintf(" %d/%d ", cur, total))
		for i, l := range strings.Split(h.m.View().Content, "\n") {
			if w := ansi.StringWidth(l); w != h.m.w {
				t.Fatalf("riga %d larga %d", i, w)
			}
		}
	}
	h.keys("ctrl+shift+g", "ctrl+f")
	h.see("Trova nel diff:")
	h.typ("tuorlo")
	count(1, 3)
	h.keys("enter", "enter")
	count(3, 3)
	h.see("è tuorlo") // fuori a destra e più in basso: si scorre fin lì
	h.run(h.m.loadDiff())
	count(3, 3)
	h.keys("down")
	count(1, 3)
	h.see("+     un Tuorlo")
	h.keys("shift+enter")
	count(3, 3)
	h.keys("ctrl+f")
	h.typ("Tuorlo") // con una maiuscola conta la differenza
	h.see("Trova nel diff: ")
	h.keys("esc")
	h.hide("Trova nel diff")
	if !h.m.changes || !h.m.diff.Inside {
		t.Fatal("esc chiude solo la ricerca")
	}
	h.keys("e")
	if h.m.changes || h.m.finding {
		t.Fatal("e apre il file")
	}

	// nei commit si cerca anche nel messaggio
	h.keys("ctrl+shift+g", "tab", "ctrl+f")
	h.typ("tuorlo")
	h.see("Tuorlo nel titolo") // evidenziare non aggiunge spazi
	h.keys("ctrl+f")
	h.typ("titolo")
	count(1, 1)
	h.send(tea.WindowSizeMsg{Width: 60, Height: 20})
	count(1, 1)
	h.typ("zzz")
	count(0, 0)
	h.clickOn("M a.txt") // tornando all'elenco la ricerca si chiude
	h.hide("Trova nel diff")
	h.keys("ctrl+f", "ctrl+shift+g") // e anche uscendo
	if h.m.finding || h.m.changes {
		t.Fatal("ricerca rimasta aperta")
	}
	h.keys("ctrl+f")
	h.see("Trova: ") // nell'editor funziona come prima
}
