package preview

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode/utf8"

	"github.com/xuri/excelize/v2"
	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/encoding/unicode"

	"github.com/andreadebortoli2/egg/internal/lang"
)

const (
	maxFile = 50 << 20
	maxRows = 50000
	maxCols = 500
)

var ErrTooLarge = lang.Error("file troppo grande per questa vista")

// LoadTable legge un foglio di un file Excel, o un CSV. Con sheet negativo
// sceglie quello che Excel mostrerebbe. text sostituisce il file, se non è nil.
func LoadTable(path string, sheet int, text *string) (t *Table, err error) {
	defer func() {
		if r := recover(); r != nil { // un file rovinato non deve chiudere egg
			t, err = nil, fmt.Errorf("%v", r)
		}
	}()
	if text != nil {
		return parseCSV([]byte(*text), ext(path))
	}
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if info.Size() > maxFile {
		return nil, ErrTooLarge
	}
	if isBook(path) {
		return loadBook(path, sheet)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return parseCSV(data, ext(path))
}

func loadBook(path string, sheet int) (*Table, error) {
	date := lang.Pick("dd/mm/yyyy", "yyyy-mm-dd")
	f, err := excelize.OpenFile(path, excelize.Options{UnzipSizeLimit: 1 << 30, ShortDatePattern: date})
	if err != nil {
		if errors.Is(err, excelize.ErrWorkbookFileFormat) || errors.Is(err, excelize.ErrWorkbookPassword) {
			return nil, lang.Error("il file è protetto da password o non è un file Excel valido")
		}
		return nil, err
	}
	defer f.Close()
	names := f.GetSheetList()
	if len(names) == 0 {
		return nil, lang.Error("il file non contiene fogli")
	}
	if sheet < 0 {
		sheet = f.GetActiveSheetIndex()
	}
	sheet = clamp(sheet, 0, len(names)-1)
	var rows [][]string
	cut, frozen := false, 1
	it, err := f.Rows(names[sheet])
	if err != nil {
		if !strings.Contains(err.Error(), "not a worksheet") { // un foglio con solo un grafico resta vuoto
			return nil, err
		}
	} else {
		defer it.Close()
		for it.Next() {
			if len(rows) == maxRows {
				cut = true
				break
			}
			r, err := it.Columns()
			if err != nil {
				return nil, err
			}
			rows = append(rows, r)
		}
		if err := it.Error(); err != nil {
			return nil, err
		}
		if p, err := f.GetPanes(names[sheet]); err == nil && p.Freeze && p.YSplit > 0 {
			frozen = p.YSplit
		}
	}
	t := newTable(rows, frozen, cut)
	t.Names, t.Index = names, sheet
	return t, nil
}

// decode riconosce la codifica: UTF-8, UTF-16 con BOM, o quella che Excel usa
// ancora per i CSV sui Windows occidentali.
func decode(data []byte) (string, error) {
	switch {
	case bytes.HasPrefix(data, []byte{0xff, 0xfe}), bytes.HasPrefix(data, []byte{0xfe, 0xff}):
		b, err := unicode.UTF16(unicode.LittleEndian, unicode.ExpectBOM).NewDecoder().Bytes(data)
		return string(b), err
	case utf8.Valid(data):
		return strings.TrimPrefix(string(data), "\ufeff"), nil
	}
	b, err := charmap.Windows1252.NewDecoder().Bytes(data)
	return string(b), err
}

func parseCSV(data []byte, ext string) (*Table, error) {
	text, err := decode(data)
	if err != nil {
		return nil, err
	}
	sep := rune(0)
	if first, rest, _ := strings.Cut(text, "\n"); strings.HasPrefix(strings.ToLower(first), "sep=") {
		if s := strings.TrimRight(first[4:], "\r"); utf8.RuneCountInString(s) == 1 { // riga speciale per Excel
			sep, _ = utf8.DecodeRuneInString(s)
			text = rest
		}
	}
	if sep == 0 {
		sep = separator(text)
		if ext == ".tsv" {
			sep = '\t'
		}
	}
	r := csv.NewReader(strings.NewReader(text))
	r.Comma, r.LazyQuotes, r.FieldsPerRecord = sep, true, -1
	var rows [][]string
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		if len(rows) == maxRows {
			return newTable(rows, 1, true), nil
		}
		rows = append(rows, rec)
	}
	return newTable(rows, 1, false), nil
}

// separator sceglie quello che divide tutte le prime righe in parti uguali;
// in mancanza, il più frequente. Le parti tra virgolette non contano.
func separator(text string) rune {
	const seps = "\t;|,"
	var counts [][len(seps)]int
	var line [len(seps)]int
	quoted, any := false, false
	for i := 0; i < len(text) && len(counts) < 20; i++ {
		c := text[i]
		switch {
		case c == '"':
			quoted = !quoted
		case c == '\n' && !quoted:
			if any {
				counts = append(counts, line)
			}
			line, any = [len(seps)]int{}, false
			continue
		case !quoted:
			if k := strings.IndexByte(seps, c); k >= 0 {
				line[k]++
			}
		}
		any = any || c != '\r'
	}
	if len(counts) == 0 {
		counts = append(counts, line)
	}
	best, most := ',', 0
	for k, s := range seps {
		same, total := counts[0][k] > 0, 0
		for _, l := range counts {
			same = same && l[k] == counts[0][k]
			total += l[k]
		}
		if same {
			return s
		}
		if total > most {
			best, most = s, total
		}
	}
	return best
}
