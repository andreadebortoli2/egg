package preview

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
	"github.com/xuri/excelize/v2"

	"github.com/andreadebortoli2/egg/internal/buffer"
)

func shot(v View, w, h int) string {
	return ansi.Strip(strings.Join(v.Lines(w, h, true), "\n"))
}

func fits(t *testing.T, v View) {
	t.Helper()
	for _, s := range [][2]int{{80, 24}, {30, 6}, {12, 2}, {200, 60}, {1, 1}} {
		ls := v.Lines(s[0], s[1], true)
		if len(ls) != s[1] {
			t.Fatal(s, len(ls))
		}
		for _, l := range ls {
			if n := ansi.StringWidth(l); n != s[0] {
				t.Fatalf("%v: larga %d %q", s, n, ansi.Strip(l))
			}
		}
	}
}

func TestSeparatori(t *testing.T) {
	for in, want := range map[string]string{
		"nome;prezzo\nmela;1,50\npera;2,00\n":             "mela|1,50",
		"a,b\n\"x, y\",2\n":                               "x, y|2",
		"a\tb\n1\t2":                                      "1|2",
		"\ufeffa;b\r\n1;2\r\n":                            "1|2",
		"sep=|\na|b\n1|2\n":                               "1|2",
		"citt\xe0;n\nForl\xec;3\n":                        "Forlì|3",
		"a;b\n\"due\nrighe\";2\n":                         "due righe|2",
		"\xff\xfea\x00;\x00b\x00\n\x00\xe8\x00;\x001\x00": "è|1",
	} {
		tb, err := parseCSV([]byte(in), ".csv")
		if err != nil {
			t.Fatal(err)
		}
		if got := strings.Join(tb.rows[1], "|"); got != want {
			t.Errorf("%q: %q", in, got)
		}
	}
	for _, in := range []string{"", "\n\n", "una sola colonna\nx"} {
		tb, err := parseCSV([]byte(in), ".csv")
		if err != nil {
			t.Fatal(err)
		}
		fits(t, tb)
		tb.Key("down")
		tb.SetFind("x", buffer.FindOptions{})
		tb.FindNext(true)
		tb.Status()
	}
}

func book(t *testing.T) string {
	f := excelize.NewFile()
	defer f.Close()
	f.SetSheetName("Sheet1", "Vendite")
	f.SetSheetRow("Vendite", "A1", &[]any{"Prodotto", "Quantità", "Data", "Totale"})
	date, _ := f.NewStyle(&excelize.Style{NumFmt: 14})
	for i := range 200 {
		r := i + 2
		f.SetSheetRow("Vendite", fmt.Sprintf("A%d", r), &[]any{fmt.Sprintf("Articolo %03d", i), i})
		f.SetCellValue("Vendite", fmt.Sprintf("C%d", r), time.Date(2026, 12, 23, 0, 0, 0, 0, time.UTC))
		f.SetCellStyle("Vendite", fmt.Sprintf("C%d", r), fmt.Sprintf("C%d", r), date)
	}
	f.SetCellValue("Vendite", "A300", "lontano")
	f.NewSheet("Note & altro")
	f.SetCellValue("Note & altro", "B2", "seconda pagina")
	p := filepath.Join(t.TempDir(), "prova.xlsx")
	if err := f.SaveAs(p); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestExcel(t *testing.T) {
	p := book(t)
	tb, err := LoadTable(p, -1, nil)
	if err != nil {
		t.Fatal(err)
	}
	fits(t, tb)
	s := shot(tb, 90, 20)
	for _, want := range []string{"Prodotto", "Articolo 000", "23/12/2026", "Vendite", "Note & altro", " A ", " D "} {
		if !strings.Contains(s, want) {
			t.Fatalf("manca %q in\n%s", want, s)
		}
	}
	if len(tb.rows) != 300 || tb.rows[299][0] != "lontano" {
		t.Fatal(len(tb.rows))
	}
	// l'intestazione resta mentre si scorre
	tb.Key("ctrl+end")
	if s = shot(tb, 90, 20); !strings.Contains(s, "Prodotto") || !strings.Contains(s, "lontano") || strings.Contains(s, "Articolo 000") {
		t.Fatal(s)
	}
	tb.Key("ctrl+home")
	tb.SetFind("articolo 15", buffer.FindOptions{})
	if c, n := tb.FindCount(); c != 1 || n != 10 || tb.Cell() != "Articolo 150" {
		t.Fatal(c, n, tb.Cell())
	}
	tb.FindNext(true)
	if tb.Cell() != "Articolo 159" {
		t.Fatal(tb.Cell())
	}
	if l, _ := tb.Status(); l != "A161  Articolo 159" {
		t.Fatal(l)
	}
	shot(tb, 90, 20)
	if i := tb.SheetAt(12, 19); i != 1 {
		t.Fatal(i)
	}
	two, err := LoadTable(p, 1, nil)
	if err != nil || two.rows[1][1] != "seconda pagina" {
		t.Fatal(err, two)
	}
	bad := filepath.Join(t.TempDir(), "rotto.xlsx")
	os.WriteFile(bad, []byte("PK\x03\x04non è un file Excel"), 0o644)
	if _, err := LoadTable(bad, -1, nil); err == nil {
		t.Fatal("manca l'errore")
	}
}

func TestColonne(t *testing.T) {
	for i, want := range map[int]string{0: "A", 25: "Z", 26: "AA", 51: "AZ", 52: "BA", 701: "ZZ", 702: "AAA"} {
		if got := ColumnName(i); got != want {
			t.Error(i, got)
		}
	}
	// tante colonne: la cella scelta è sempre sullo schermo
	row := make([]string, 60)
	for i := range row {
		row[i] = fmt.Sprintf("campo%02d", i)
	}
	tb := newTable([][]string{row, row}, 1, false)
	for range 59 {
		tb.Key("right")
		if s := shot(tb, 50, 5); !strings.Contains(s, tb.Cell()) {
			t.Fatal(tb.Cell(), "\n", s)
		}
	}
	for _, c := range tb.xs { // un clic sceglie la cella che si vede lì
		tb.Click(c[0]+1, 1)
		if tb.cur.col != c[2] {
			t.Fatal(tb.cur, c)
		}
	}
}

const sample = `---
titolo: prova
---
# Titolo **forte**

Testo con *corsivo*, ` + "`codice`" + `, ~~tolto~~ e un [link](https://esempio.it) &amp; \*asterischi\*.
Seconda riga<br>a capo.

- uno
  - dentro
- [x] fatto
- [ ] da fare

10. dieci
11. undici

> citazione

` + "```go\nfunc main() {\n\tprintln(1)\n}\n```" + `

| Nome | Prezzo |
|:-----|-------:|
| mela | 1,50 |
| una descrizione molto lunga che va a capo nella sua colonna senza uscire dallo schermo | 2 |

![logo](logo.png)

<!-- nascosto -->
---
fine
`

func TestMarkdown(t *testing.T) {
	p, err := NewPage(sample, 60)
	if err != nil {
		t.Fatal(err)
	}
	fits(t, p)
	p.Lines(90, 60, true)
	s := regexp.MustCompile(` +\n`).ReplaceAllString(shot(p, 90, 60), "\n")
	for _, want := range []string{"titolo: prova", "Titolo forte\n", "━━━", "corsivo, codice, tolto", "link (https://esempio.it) & *asterischi*.",
		"Seconda\n riga\n a capo.", "• uno", "\n   • dentro", "[✓] fatto", "[ ] da fare", "10. dieci", "│ citazione", "    println(1)",
		"│ Prezzo", "│   1,50", "[immagine: logo]"} {
		if !strings.Contains(s, want) {
			t.Errorf("manca %q", want)
		}
	}
	for _, no := range []string{"nascosto", "**", "```"} {
		if strings.Contains(s, no) {
			t.Errorf("si vede %q", no)
		}
	}
	if t.Failed() {
		t.Log("\n" + s)
	}
	shot(p, 60, 10)
	p.SetFind("fine", buffer.FindOptions{})
	if c, n := p.FindCount(); c != 1 || n != 1 || !strings.Contains(shot(p, 60, 10), "fine") {
		t.Fatal(c, n)
	}
	for _, f := range []string{"README.md", "README.en.md"} {
		b, err := os.ReadFile(filepath.Join("..", "..", f))
		if err != nil {
			t.Fatal(err)
		}
		p, _ := NewPage(string(b), 80)
		fits(t, p)
	}
}

func FuzzMarkdown(f *testing.F) {
	f.Add(sample, 20)
	f.Fuzz(func(t *testing.T, s string, w int) {
		w = 1 + max(w, -w)%120
		p, err := NewPage(s, w)
		if err != nil {
			return
		}
		p.SetFind("a", buffer.FindOptions{})
		for _, l := range p.Lines(w, 5, true) {
			if n := ansi.StringWidth(l); n != w {
				t.Fatal(n, w)
			}
		}
	})
}

func FuzzCSV(f *testing.F) {
	f.Add([]byte("a;b\n1;2"), 20)
	f.Fuzz(func(t *testing.T, b []byte, w int) {
		w = 1 + max(w, -w)%120
		tb, err := parseCSV(b, ".csv")
		if err != nil {
			return
		}
		for _, k := range []string{"ctrl+end", "up", "home"} {
			tb.Key(k)
			for _, l := range tb.Lines(w, 6, true) {
				if n := ansi.StringWidth(l); n != w {
					t.Fatal(n, w)
				}
			}
		}
	})
}
