package palette

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/andreadebortoli2/egg/internal/buffer"
	"github.com/andreadebortoli2/egg/internal/keymap"
	"github.com/andreadebortoli2/egg/internal/theme"
)

// Input è un campo di testo su una riga.
type Input struct{ buf *buffer.Buffer }

func NewInput(s string) Input {
	i := Input{buffer.FromString(strings.ReplaceAll(s, "\n", " "))}
	i.buf.Move(buffer.DocEnd, false)
	return i
}

func (i Input) Value() string { return i.buf.String() }

// AtEnd dice se il cursore è in fondo, senza niente di selezionato.
func (i Input) AtEnd() bool {
	s := i.buf.Primary()
	return s.Empty() && s.Head.Col == len(i.Value())
}

func (i Input) SelectAll() { i.buf.SelectAll() }

func (i Input) Insert(s string) {
	s = strings.TrimRight(buffer.NormalizeNewlines(s), "\n")
	i.buf.Insert(strings.ReplaceAll(s, "\n", " "))
}

// Copy restituisce il testo selezionato, o tutto il campo.
func (i Input) Copy() string { return strings.TrimSuffix(i.buf.Copy(), "\n") }

// Key gestisce un tasto e dice se il testo è cambiato.
func (i Input) Key(k tea.KeyPressMsg) (handled, changed bool) {
	v := i.buf.Version()
	name, extend := k.String(), false
	if k.Text == "" && k.Mod.Contains(tea.ModShift) {
		extend = true
		name = strings.Replace(name, "shift+", "", 1)
	}
	name = keymap.Word(name)
	switch name {
	case "left":
		i.buf.Move(buffer.Left, extend)
	case "right":
		i.buf.Move(buffer.Right, extend)
	case "ctrl+left":
		i.buf.Move(buffer.WordLeft, extend)
	case "ctrl+right":
		i.buf.Move(buffer.WordRight, extend)
	case "home":
		i.buf.Move(buffer.DocStart, extend)
	case "end":
		i.buf.Move(buffer.DocEnd, extend)
	case "ctrl+a":
		i.buf.SelectAll()
	case "ctrl+z":
		i.buf.Undo()
	case "backspace":
		i.buf.Backspace()
	case "delete":
		i.buf.Delete()
	case "ctrl+backspace", "ctrl+h":
		i.buf.DeleteWord()
	default:
		if k.Text == "" {
			return false, false
		}
		i.buf.Type(k.Text)
	}
	return true, i.buf.Version() != v
}

// View disegna il campo largo w e restituisce la colonna del cursore.
func (i Input) View(w int, bg theme.RGB) (string, int) {
	s := i.Value()
	sel := i.buf.Primary()
	a, z := sel.Range()
	normal, marked := theme.SGR(theme.Fg, bg, false), theme.SGR(theme.Fg, theme.Select, false)
	text := normal + theme.Clean(s[:a.Col]) + marked + theme.Clean(s[a.Col:z.Col]) + normal + theme.Clean(s[z.Col:])
	cur := ansi.StringWidth(theme.Clean(s[:sel.Head.Col]))
	off := max(0, cur-w+1)
	text = ansi.Cut(text, off, off+w)
	return text + normal + strings.Repeat(" ", max(0, w-ansi.StringWidth(text))), cur - off
}
