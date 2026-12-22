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
func Colorize(path string, lines []string) *Highlight {
	h := &Highlight{lines: lines, Lang: "Testo"}
	lx := lexerFor(path)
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
	h.spans = make([][]Span, len(lines))
	line, col := 0, 0
	for tok := it(); tok.Type != chroma.EOFType; tok = it() {
		c := tokenColor(tok.Type)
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

func tokenColor(t chroma.TokenType) theme.RGB {
	switch t {
	case chroma.KeywordType, chroma.NameClass, chroma.NameNamespace, chroma.NameException:
		return theme.Yellow
	case chroma.KeywordConstant, chroma.NameConstant:
		return theme.Orange
	case chroma.NameFunction, chroma.NameFunctionMagic, chroma.GenericHeading, chroma.GenericSubheading:
		return theme.Blue
	case chroma.NameBuiltin, chroma.NameBuiltinPseudo, chroma.NameDecorator, chroma.NameAttribute:
		return theme.Teal
	case chroma.NameTag:
		return theme.Purple
	case chroma.NameVariable, chroma.NameVariableClass, chroma.NameVariableGlobal, chroma.NameVariableInstance, chroma.NameVariableMagic:
		return theme.Red
	case chroma.GenericInserted:
		return theme.Green
	case chroma.GenericDeleted:
		return theme.Red
	case chroma.LiteralStringEscape, chroma.LiteralStringInterpol, chroma.LiteralStringRegex:
		return theme.Orange
	}
	switch {
	case t.InCategory(chroma.Keyword):
		return theme.Purple
	case t.InCategory(chroma.Comment):
		return theme.Dim
	case t.InSubCategory(chroma.LiteralString):
		return theme.Green
	case t.InSubCategory(chroma.LiteralNumber):
		return theme.Orange
	case t.InCategory(chroma.Operator):
		return theme.Teal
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
