package editor

import (
	"path/filepath"
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"

	"github.com/andreadebortoli2/egg/internal/theme"
)

// Span colora i byte di una riga fino a End.
type Span struct {
	End   int
	Color theme.RGB
}

// Highlight è il risultato della colorazione di una versione del testo.
type Highlight struct {
	lines []string
	spans [][]Span
	Lang  string
}

// maxHighlight limita la colorazione: chroma rilegge sempre tutto il file.
const maxHighlight = 1 << 20

func lexerFor(path string) chroma.Lexer {
	name := strings.ToLower(filepath.Base(path))
	if strings.HasSuffix(name, ".blade.php") {
		if l := lexers.Get("blade"); l != nil {
			return l
		}
		return lexers.Get("phtml")
	}
	return lexers.Match(name)
}

// Colorize analizza il testo. Va eseguita fuori da Update.
func Colorize(path string, lines []string) *Highlight { return colorize(lexerFor(path), lines) }

// ColorizeAs colora un testo di cui si conosce il linguaggio, come i blocchi
// di codice del Markdown.
func ColorizeAs(name string, lines []string) *Highlight { return colorize(lexers.Get(name), lines) }

// Spans sono i colori della riga i, nil se non ce ne sono.
func (h *Highlight) Spans(i int) []Span {
	if i < len(h.spans) {
		return h.spans[i]
	}
	return nil
}

func colorize(lx chroma.Lexer, lines []string) *Highlight {
	h := &Highlight{lines: lines, Lang: "Testo"}
	if lx == nil {
		return h
	}
	h.Lang = lx.Config().Name
	size := 0
	for _, l := range lines {
		size += len(l) + 1
	}
	if size > maxHighlight {
		return h
	}
	it, err := lx.Tokenise(&chroma.TokeniseOptions{State: "root"}, strings.Join(lines, "\n"))
	if err != nil {
		return h
	}
	toks := it.Tokens()
	h.spans = make([][]Span, len(lines))
	line, col := 0, 0
	for i, tok := range toks {
		prev, next := "", ""
		if i > 0 {
			prev = toks[i-1].Value
			if prev == "." && i > 1 && strings.HasSuffix(toks[i-2].Value, ".") {
				prev = ".." // i tre puntini non indicano una proprietà
			}
		}
		if i+1 < len(toks) {
			next = toks[i+1].Value
		}
		c := wordColor(tok, prev, next)
		text := tok.Value
		for {
			part, rest, more := strings.Cut(text, "\n")
			if part != "" && line < len(lines) {
				col += len(part)
				s := h.spans[line]
				if n := len(s); n > 0 && s[n-1].Color == c {
					s[n-1].End = col
				} else {
					h.spans[line] = append(s, Span{col, c})
				}
			}
			if !more {
				break
			}
			line++
			col = 0
			text = rest
		}
	}
	return h
}

// control sono le parole che decidono il flusso, distinte dalle altre chiavi.
var control = map[string]bool{
	"if": true, "else": true, "elseif": true, "elif": true, "endif": true, "switch": true, "case": true, "default": true, "match": true,
	"for": true, "foreach": true, "endforeach": true, "while": true, "do": true, "loop": true, "break": true, "continue": true,
	"return": true, "yield": true, "try": true, "catch": true, "except": true, "finally": true, "throw": true, "raise": true,
	"await": true, "defer": true, "go": true, "select": true, "goto": true, "fallthrough": true,
}

// basic sono i tipi che chroma lascia come nomi qualsiasi (PHP).
var basic = map[string]bool{
	"int": true, "float": true, "string": true, "bool": true, "array": true, "mixed": true, "object": true,
	"void": true, "never": true, "callable": true, "iterable": true,
}

// wordColor sceglie il colore di un token. Molti lexer danno lo stesso tipo a
// quasi tutti i nomi: funzioni, proprietà, tipi e costanti si riconoscono da
// ciò che hanno intorno.
func wordColor(tok chroma.Token, prev, next string) theme.RGB {
	v := tok.Value
	switch {
	case v == "this" || v == "$this" || v == "self" || v == "static" || v == "parent" || v == "super":
		if tok.Type.InCategory(chroma.Name) || tok.Type.InCategory(chroma.Keyword) {
			return theme.Self
		}
	case tok.Type == chroma.Keyword || tok.Type == chroma.KeywordReserved:
		switch w := strings.ToLower(v); {
		case control[w]:
			return theme.Control
		case basic[w]:
			return theme.Type
		case w == "true" || w == "false" || w == "null":
			return theme.Const
		}
	}
	if tok.Type != chroma.Name && tok.Type != chroma.NameOther && tok.Type != chroma.NameAttribute {
		return tokenColor(tok.Type)
	}
	member := strings.HasSuffix(prev, "->") || strings.HasSuffix(prev, "::") ||
		strings.HasSuffix(prev, ".") && !strings.HasSuffix(prev, "..")
	first := v[strings.LastIndexByte(v, '\\')+1:]
	upper := first != "" && first[0] >= 'A' && first[0] <= 'Z'
	switch {
	case !member && v == "match":
		return theme.Control
	case !member && (v == "fn" || v == "enum" || v == "readonly"): // chroma non le conosce in PHP
		return theme.Keyword
	case strings.HasPrefix(next, "(") && (member || !upper):
		return theme.Func
	case len(v) > 1 && v == first && upper && first == strings.ToUpper(first) && next != "::" && next != ".":
		return theme.Const
	case member || tok.Type == chroma.NameAttribute:
		return theme.Member
	case upper || basic[v]:
		return theme.Type
	}
	return theme.Fg
}

func tokenColor(t chroma.TokenType) theme.RGB {
	switch t {
	case chroma.KeywordType, chroma.NameClass, chroma.NameNamespace, chroma.NameException:
		return theme.Type
	case chroma.KeywordConstant, chroma.NameConstant:
		return theme.Const
	case chroma.NameFunction, chroma.NameFunctionMagic, chroma.GenericHeading, chroma.GenericSubheading:
		return theme.Func
	case chroma.NameBuiltin, chroma.NameBuiltinPseudo, chroma.NameAttribute:
		return theme.Member
	case chroma.NameDecorator:
		return theme.Const
	case chroma.LiteralStringDoc:
		return theme.Dim
	case chroma.NameTag:
		return theme.Tag
	case chroma.NameVariable, chroma.NameVariableClass, chroma.NameVariableGlobal, chroma.NameVariableInstance, chroma.NameVariableMagic:
		return theme.Var
	case chroma.GenericInserted:
		return theme.Str
	case chroma.GenericDeleted:
		return theme.Self
	case chroma.LiteralStringEscape, chroma.LiteralStringInterpol, chroma.LiteralStringRegex, chroma.NameEntity:
		return theme.Const
	}
	switch {
	case t.InCategory(chroma.Keyword):
		return theme.Keyword
	case t.InCategory(chroma.Comment):
		return theme.Dim
	case t.InSubCategory(chroma.LiteralString):
		return theme.Str
	case t.InSubCategory(chroma.LiteralNumber):
		return theme.Const
	case t.InCategory(chroma.Operator):
		return theme.Op
	}
	return theme.Fg
}

// at restituisce i colori per la riga i. Finché non arriva la nuova
// colorazione usa quella vecchia, seguendo le righe che si sono spostate.
func (h *Highlight) at(i, count int, text string) []Span {
	if h == nil || h.spans == nil {
		return nil
	}
	if i < len(h.lines) && h.lines[i] == text {
		return h.spans[i]
	}
	if j := i - (count - len(h.lines)); j >= 0 && j < len(h.lines) && h.lines[j] == text {
		return h.spans[j]
	}
	if i < len(h.spans) {
		return h.spans[i]
	}
	return nil
}
