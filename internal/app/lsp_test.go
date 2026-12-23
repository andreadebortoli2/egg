package app

import (
	"path/filepath"
	"testing"

	"github.com/andreadebortoli2/egg/internal/buffer"
	"github.com/andreadebortoli2/egg/internal/lsp"
)

func openText(t *testing.T, text string) *harness {
	dir := t.TempDir()
	f := filepath.Join(dir, "a.txt")
	write(t, f, text)
	return start(t, dir, f)
}

// offer simula la risposta di un server alla richiesta fatta in pos.
func (h *harness) offer(pos buffer.Pos, items ...lsp.CompletionItem) {
	h.send(completionMsg{seq: h.m.lspSeq, d: h.m.doc(), pos: pos, items: items})
}

func edit(line, from, to int, text string) *lsp.TextEdit {
	return &lsp.TextEdit{Range: lsp.Range{Start: lsp.Position{Line: line, Character: from}, End: lsp.Position{Line: line, Character: to}}, NewText: text}
}

func TestCompletamento(t *testing.T) {
	h := openText(t, "è sa\nè sa")
	b := h.m.doc().ed.Buf
	b.SetCursor(buffer.Pos{Line: 1, Col: 5})
	b.AddCursor(buffer.Pos{Line: 0, Col: 5})
	h.offer(buffer.Pos{Line: 0, Col: 5},
		lsp.CompletionItem{Label: "xsxa", SortText: "0"},
		lsp.CompletionItem{Label: "Saluta()", SortText: "1", FilterText: "saluta", TextEdit: edit(0, 2, 4, "saluta()")},
		lsp.CompletionItem{Label: "altro"})
	h.see("Saluta()")
	h.see("xsxa")
	if len(h.m.comp.shown) != 2 || h.m.comp.shown[0] != 1 {
		t.Fatal("ordine", h.m.comp.shown)
	}
	h.keys("enter")
	h.text("è saluta()\nè saluta()")
	h.keys("ctrl+z")
	h.text("è sa\nè sa")
}

func TestCompletamentoInRitardo(t *testing.T) {
	h := openText(t, "sa")
	b := h.m.doc().ed.Buf
	b.SetCursor(buffer.Pos{Col: 2})
	item := lsp.CompletionItem{Label: "saluta", TextEdit: edit(0, 0, 2, "saluta")}
	h.typ("l") // si è scritto ancora nella stessa parola
	h.offer(buffer.Pos{Col: 2}, item)
	h.keys("enter")
	h.text("saluta")

	h.typ(" x") // parola nuova: la risposta è vecchia
	h.offer(buffer.Pos{Col: 6}, item)
	if h.m.comp != nil {
		t.Fatal("elenco superato")
	}
	h.keys("enter")
	h.text("saluta x\n")
	// l'import arrivato dopo si aggiunge sopra
	h.send(resolvedMsg{d: h.m.doc(), line: 1, edits: []lsp.TextEdit{*edit(0, 0, 0, "use X;\n")}})
	h.typ("z")
	h.text("use X;\nsaluta x\nz")
}

func TestInformazioni(t *testing.T) {
	h := openText(t, "ciao")
	h.send(hoverMsg{seq: h.m.lspSeq, text: "**titolo** \\_x\n```php\n<?php\nfunction a__b()\n```\n[qui](http://x)"})
	h.see("titolo _x")
	h.see("function a__b()")
	h.typ("a") // il tasto chiude il riquadro e scrive
	if h.m.hover != "" {
		t.Fatal("ancora aperto")
	}
	h.text("aciao")
}

func TestSaltoERitorno(t *testing.T) {
	h := openText(t, "uno\ndue")
	other := filepath.Join(h.m.root, "b.txt")
	write(t, other, "x\ny\nz")
	at := buffer.Pos{Line: 2}
	h.send(definitionMsg{seq: h.m.lspSeq, list: []target{{jump{other, buffer.Sel{Anchor: at, Head: at}}, "z", 1}}})
	if h.m.doc().path != other || h.m.doc().ed.Buf.Primary().Head != at {
		t.Fatal(h.m.doc().path)
	}
	h.run(h.m.jumpBack())
	if filepath.Base(h.m.doc().path) != "a.txt" {
		t.Fatal(h.m.doc().path)
	}
}

func TestProblemi(t *testing.T) {
	h := openText(t, "uno\nè due\ntre")
	h.m.setDiags(h.m.doc(), lsp.Event{Diagnostics: []lsp.Diagnostic{
		{Range: edit(1, 2, 5, "").Range, Severity: 1, Message: "rotto"}, {Range: edit(9, 0, 1, "").Range, Severity: 1}}})
	h.m.nextProblem()
	h.see("rotto")
	if p := h.m.doc().ed.Buf.Primary().Head; p != (buffer.Pos{Line: 1, Col: 3}) {
		t.Fatal(p)
	}
	h.m.doc().ed.Buf.SetCursor(buffer.Pos{})
	h.keys("enter") // la riga scende e il problema la segue
	if len(h.m.doc().ed.DiagsAt(2)) != 1 || len(h.m.doc().ed.DiagsAt(1)) != 0 {
		t.Fatal("problema non spostato")
	}
}
