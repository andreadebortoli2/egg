package lsp

import (
	"encoding/json"
	"net/url"
	"path/filepath"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// Position è una posizione del protocollo: Character è in unità UTF-16, o in
// byte se il server ha accettato UTF-8.
type Position struct {
	Line      int `json:"line"`
	Character int `json:"character"`
}

type Range struct {
	Start Position `json:"start"`
	End   Position `json:"end"`
}

type TextEdit struct {
	Range   Range  `json:"range"`
	NewText string `json:"newText"`
}

type Location struct {
	Path  string
	Range Range
}

type Diagnostic struct {
	Range    Range  `json:"range"`
	Severity int    `json:"severity"` // 1 errore, 2 avviso, 3 info, 4 suggerimento
	Message  string `json:"message"`
	Source   string `json:"source"`
}

type CompletionItem struct {
	Label      string     `json:"label"`
	Kind       int        `json:"kind"`
	Detail     string     `json:"detail"`
	SortText   string     `json:"sortText"`
	FilterText string     `json:"filterText"`
	InsertText string     `json:"insertText"`
	TextEdit   *TextEdit  `json:"textEdit"`
	Additional []TextEdit `json:"additionalTextEdits"`

	raw json.RawMessage
}

// Encoding dice come un server conta le colonne.
type Encoding int

const (
	UTF16 Encoding = iota
	UTF8
)

// ToColumn converte una colonna in byte nella colonna del protocollo.
func (e Encoding) ToColumn(line string, col int) int {
	col = min(col, len(line))
	if e == UTF8 {
		return col
	}
	n := 0
	for _, r := range line[:col] {
		n += max(1, utf16.RuneLen(r))
	}
	return n
}

// ToByte converte una colonna del protocollo in una colonna in byte.
func (e Encoding) ToByte(line string, char int) int {
	if e == UTF8 {
		return min(max(char, 0), len(line))
	}
	i := 0
	for i < len(line) && char > 0 {
		r, n := utf8.DecodeRuneInString(line[i:])
		char -= max(1, utf16.RuneLen(r))
		i += n
	}
	return i
}

func PathToURI(path string) string {
	p := filepath.ToSlash(path)
	u := url.URL{Scheme: "file"}
	if rest, ok := strings.CutPrefix(p, "//"); ok { // \\server\cartella
		host, tail, _ := strings.Cut(rest, "/")
		u.Host, u.Path = host, "/"+tail
	} else {
		if !strings.HasPrefix(p, "/") {
			p = "/" + p
		}
		u.Path = p
	}
	return u.String()
}

// URIToPath restituisce "" se l'indirizzo non è un file.
func URIToPath(uri string) string {
	u, err := url.Parse(uri)
	if err != nil || u.Scheme != "file" {
		return ""
	}
	p := u.Path
	if len(p) >= 3 && p[0] == '/' && p[2] == ':' { // /c:/cartella
		p = strings.ToUpper(p[1:2]) + p[2:]
	} else if u.Host != "" && u.Host != "localhost" {
		p = "//" + u.Host + p
	}
	return filepath.FromSlash(p)
}

func parseLocations(raw json.RawMessage) []Location {
	type loc struct {
		URI                  string `json:"uri"`
		Range                Range  `json:"range"`
		TargetURI            string `json:"targetUri"`
		TargetSelectionRange Range  `json:"targetSelectionRange"`
	}
	var many []loc
	if json.Unmarshal(raw, &many) != nil {
		var one loc
		if json.Unmarshal(raw, &one) != nil {
			return nil
		}
		many = []loc{one}
	}
	var out []Location
	for _, l := range many {
		if l.TargetURI != "" {
			l.URI, l.Range = l.TargetURI, l.TargetSelectionRange
		}
		if p := URIToPath(l.URI); p != "" {
			out = append(out, Location{p, l.Range})
		}
	}
	return out
}

func parseHover(raw json.RawMessage) string {
	var h struct {
		Contents json.RawMessage `json:"contents"`
	}
	if json.Unmarshal(raw, &h) != nil {
		return ""
	}
	return strings.TrimSpace(markup(h.Contents))
}

// markup accetta tutte le forme ammesse: testo, oggetto o elenco.
func markup(raw json.RawMessage) string {
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	var o struct {
		Value string `json:"value"`
	}
	if json.Unmarshal(raw, &o) == nil {
		return o.Value
	}
	var list []json.RawMessage
	if json.Unmarshal(raw, &list) != nil {
		return ""
	}
	var parts []string
	for _, r := range list {
		parts = append(parts, markup(r))
	}
	return strings.Join(parts, "\n")
}

func parseCompletion(raw json.RawMessage) (items []CompletionItem, incomplete bool) {
	var list struct {
		IsIncomplete bool              `json:"isIncomplete"`
		Items        []json.RawMessage `json:"items"`
		ItemDefaults struct {
			EditRange json.RawMessage `json:"editRange"`
		} `json:"itemDefaults"`
	}
	if json.Unmarshal(raw, &list.Items) != nil {
		if json.Unmarshal(raw, &list) != nil {
			return nil, false
		}
	}
	for _, r := range list.Items {
		var it CompletionItem
		if json.Unmarshal(r, &it) == nil && it.Label != "" {
			it.raw = r
			items = append(items, it)
		}
	}
	return items, list.IsIncomplete
}
