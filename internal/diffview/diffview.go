// Package diffview mostra i file modificati e il loro diff.
package diffview

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/andreadebortoli2/egg/internal/buffer"
	"github.com/andreadebortoli2/egg/internal/git"
	"github.com/andreadebortoli2/egg/internal/theme"
)

type View struct {
	Files []git.File
	Err   string

	diff  git.Diff
	path  string // file a cui si riferisce diff
	sel   int
	top   int
	dtop  int
	dleft int
	dh    int
}

func (v *View) Selected() (git.File, bool) {
	if v.sel >= len(v.Files) {
		return git.File{}, false
	}
	return v.Files[v.sel], true
}

// SetFiles aggiorna l'elenco mantenendo il file selezionato.
func (v *View) SetFiles(files []git.File) {
	cur, ok := v.Selected()
	v.Files = files
	if ok {
		v.Select(cur.Path)
	}
	v.Move(0)
}

func (v *View) Select(path string) bool {
	for i, f := range v.Files {
		if f.Path == path {
			v.sel = i
			return true
		}
	}
	return false
}

func (v *View) Move(d int) { v.sel = max(0, min(v.sel+d, len(v.Files)-1)) }

func (v *View) ClickRow(y int) bool {
	if i := v.top + y; i >= 0 && i < len(v.Files) {
		v.sel = i
		return true
	}
	return false
}

// SetDiff mostra un diff; lo scorrimento riparte solo se cambia il file.
func (v *View) SetDiff(path string, d git.Diff, err error) {
	if path != v.path {
		v.dtop, v.dleft = 0, 0
	}
	v.path, v.diff, v.Err = path, d, ""
	if err != nil {
		v.Err = err.Error()
	}
	v.Scroll(0, 0)
}

func (v *View) Scroll(dy, dx int) {
	v.dtop = max(0, min(v.dtop+dy, len(v.diff.Lines)-v.dh))
	v.dleft = max(0, v.dleft+dx)
}

// Page è l'altezza di una pagina di diff.
func (v *View) Page() int { return max(1, v.dh-2) }

// Line è la riga del file (da zero) corrispondente alla prima modifica visibile.
func (v *View) Line() int {
	n := 0
	for i := v.dtop; i < len(v.diff.Lines); i++ {
		l := v.diff.Lines[i]
		if l.New > 0 {
			n = l.New
		}
		if l.Kind == git.Added || l.Kind == git.Removed && n > 0 {
			break
		}
	}
	return max(0, n-1)
}

func (v *View) Title() string {
	f, ok := v.Selected()
	if !ok {
		return " Nessuna modifica"
	}
	name := f.Path
	if f.Orig != "" {
		name = f.Orig + " → " + f.Path
	}
	return fmt.Sprintf(" %s  +%d -%d", theme.Clean(name), v.diff.Added, v.diff.Removed)
}

// List disegna l'elenco: prima colonna in stage, seconda ancora da mettere.
func (v *View) List(w, h int, focused bool) []string {
	if v.sel < v.top {
		v.top = v.sel
	} else if v.sel >= v.top+h {
		v.top = v.sel - h + 1
	}
	out := make([]string, h)
	for y := range out {
		i := v.top + y
		if i >= len(v.Files) {
			out[y] = theme.SGR(theme.Dim, theme.Panel, false) + strings.Repeat(" ", w)
			continue
		}
		f := v.Files[i]
		bg := theme.Panel
		if i == v.sel {
			bg = theme.Raised
			if focused {
				bg = theme.Select
			}
		}
		mark := func(c byte, col theme.RGB) string {
			if c == '.' {
				c = ' '
			}
			return theme.SGR(col, bg, true) + string(c)
		}
		index, work := f.Index, f.Work
		if f.Untracked() {
			index = '.'
		}
		out[y] = theme.SGR(theme.Fg, bg, false) + " " + mark(index, theme.Green) + mark(work, theme.StatusColor(work)) +
			theme.SGR(theme.Fg, bg, false) + " " + theme.FitLeft(theme.Clean(f.Path), w-4)
	}
	return out
}

func (v *View) Diff(w, h int) []string {
	v.dh = h
	v.Scroll(0, 0)
	out := make([]string, h)
	blank := theme.SGR(theme.Dim, theme.Bg, false) + strings.Repeat(" ", w)
	for y := range out {
		out[y] = blank
	}
	if v.Err != "" {
		for i, l := range strings.Split(v.Err, "\n") {
			if i < h {
				out[i] = theme.SGR(theme.Red, theme.Bg, false) + theme.Fit(" "+theme.Clean(l), w)
			}
		}
		return out
	}
	digits := 3
	for i := len(v.diff.Lines) - 1; i >= 0; i-- {
		if l := v.diff.Lines[i]; l.Old > 0 || l.New > 0 {
			digits = max(digits, len(fmt.Sprint(max(l.Old, l.New))))
			break
		}
	}
	for y := range out {
		i := v.dtop + y
		if i >= len(v.diff.Lines) {
			break
		}
		l := v.diff.Lines[i]
		fg, bg, sign, num := theme.Fg, theme.Bg, " ", l.New
		switch l.Kind {
		case git.Added:
			fg, bg, sign = theme.Green, theme.AddBg, "+"
		case git.Removed:
			fg, bg, sign, num = theme.Red, theme.RemoveBg, "-", l.Old
		case git.Hunk:
			out[y] = theme.SGR(theme.Blue, theme.Raised, false) + theme.Fit(" "+theme.Clean(l.Text), w)
			continue
		case git.Note:
			out[y] = theme.SGR(theme.Dim, theme.Bg, false) + theme.Fit(" "+theme.Clean(l.Text), w)
			continue
		}
		tw := max(1, w-digits-4)
		text := ansi.Cut(theme.Clean(expandTabs(l.Text)), v.dleft, v.dleft+tw)
		out[y] = theme.SGR(theme.Dim, bg, false) + fmt.Sprintf(" %*d ", digits, num) +
			theme.SGR(fg, bg, false) + sign + " " + theme.Fit(text, tw)
	}
	return out
}

func expandTabs(s string) string {
	if !strings.Contains(s, "\t") {
		return s
	}
	var sb strings.Builder
	v := 0
	for i := 0; i < len(s); {
		n, w := buffer.NextCluster(s[i:], v)
		if s[i] == '\t' {
			sb.WriteString(strings.Repeat(" ", w))
		} else {
			sb.WriteString(s[i : i+n])
		}
		i += n
		v += w
	}
	return sb.String()
}
