package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/xuri/excelize/v2"

	"github.com/andreadebortoli2/egg/internal/workspace"
)

func TestSchedaTabellaMarkdown(t *testing.T) {
	var opened, shown []string
	oldOpen, oldShow := launchOpen, launchShow
	defer func() { launchOpen, launchShow = oldOpen, oldShow }()
	launchOpen = func(p string) (bool, error) { opened = append(opened, filepath.Base(p)); return false, nil }
	launchShow = func(p string) error { shown = append(shown, filepath.Base(p)); return nil }

	dir := t.TempDir()
	f := excelize.NewFile()
	f.SetSheetRow("Sheet1", "A1", &[]any{"Nome", "Valore"})
	f.SetSheetRow("Sheet1", "A2", &[]any{"mela", 12})
	f.NewSheet("Altro")
	f.SetCellValue("Altro", "A1", "secondo foglio")
	xlsx := filepath.Join(dir, "dati.xlsx")
	if err := f.SaveAs(xlsx); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dir, "doc.pdf"), "%PDF-1.7 prova")
	write(t, filepath.Join(dir, "prog.exe"), "MZ\x00\x00")
	write(t, filepath.Join(dir, "script.ps1"), "Write-Host ciao")
	write(t, filepath.Join(dir, "note.md"), "# Titolo\n\ntesto **forte**\n")
	write(t, filepath.Join(dir, "lista.csv"), "citta;abitanti\nVarese;80000\n")
	h := start(t, dir, "")
	open := func(n string) { h.run(h.m.open(filepath.Join(dir, n), nil)) }

	open("doc.pdf")
	h.see("Documento PDF")
	h.see("apri con il programma predefinito")
	h.typ("x") // non si scrive
	h.see("si può solo guardare")
	h.keys("alt+v")
	h.see("non ha altre viste")
	h.keys("enter")
	if strings.Join(opened, ",") != "doc.pdf" {
		t.Fatal(opened)
	}

	open("prog.exe")
	h.see("egg non avvia i programmi")
	open("script.ps1")
	h.see("Write-Host ciao")

	open("dati.xlsx")
	h.see("Foglio di calcolo")
	h.see("vedi la tabella")
	h.keys("alt+v")
	h.see("mela")
	h.see("2 righe × 2 colonne")
	h.keys("tab")
	h.see("secondo foglio")
	h.clickOn("Sheet1")
	h.see("mela")
	h.keys("ctrl+f")
	h.typ("MEL")
	h.keys("alt+c")
	h.see("0/0")
	h.keys("backspace", "backspace", "backspace")
	h.typ("mel")
	h.see("1/1")
	h.keys("esc")
	h.see("A2  mela")
	// il file cambia su disco: la tabella si aggiorna e resta dov'era
	f.SetCellValue("Sheet1", "A2", "pera grande")
	if err := f.SaveAs(xlsx); err != nil {
		t.Fatal(err)
	}
	h.run(h.m.poll())
	h.see("A2  pera grande")
	h.keys("esc")
	h.see("Foglio di calcolo")

	open("lista.csv")
	h.see("alt+v tabella")
	h.see("citta;abitanti")
	h.keys("alt+v")
	h.see("Varese")
	if s := h.m.View().Content; strings.Contains(s, "citta;abitanti") {
		t.Fatal("non è una tabella")
	}
	h.keys("alt+v")
	h.see("citta;abitanti")

	open("note.md")
	h.keys("end")
	h.typ("X")
	h.keys("alt+v") // comprese le modifiche non salvate
	h.see("━━━")
	h.see("testo forte")
	before := h.m.doc().ed.Buf.String()
	h.typ("zzz")
	h.keys("ctrl+z", "alt+shift+f", "ctrl+k", "ctrl+c", "alt+up", "f2", "ctrl+d", "ctrl+g")
	h.send(tea.PasteMsg{Content: "incollato"})
	if h.m.doc().ed.Buf.String() != before || h.m.overlay != nil {
		t.Fatal("il testo è cambiato dalla vista formattata")
	}
	h.see("Qui si può solo leggere")
	h.keys("ctrl+f")
	h.typ("forte")
	h.see("1/1")
	h.keys("esc", "enter")
	if opened[len(opened)-1] != "note.md" || !strings.HasPrefix(read(t, filepath.Join(dir, "note.md")), "# TitoloX") {
		t.Fatal(opened) // prima di aprirlo fuori si salva
	}
	h.keys("esc")
	h.see("# TitoloX")

	// i tab di file binari tornano alla riapertura
	h.run(func() tea.Msg { workspace.Update(h.m.stateFile, h.m.tabs()); return nil })
	h2 := &harness{t, New(dir, "", h.m.stateFile)}
	h2.run(h2.m.enterRepo(dir))
	if len(h2.m.docs) != 6 || !h2.m.docs[0].binary {
		t.Fatal(len(h2.m.docs))
	}
	os.Remove(filepath.Join(dir, "doc.pdf"))
	h.run(h.m.poll())
	h.run(h.m.poll())
	if h.m.indexOf(filepath.Join(dir, "doc.pdf")) >= 0 {
		t.Fatal("il tab del file eliminato è rimasto")
	}
	for _, s := range [][2]int{{40, 8}, {200, 60}, {100, 30}} {
		h.send(tea.WindowSizeMsg{Width: s[0], Height: s[1]})
		for i := range h.m.docs {
			h.m.active = i
			h.m.layout()
			h.m.View()
		}
	}
}
