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

// View ha due elenchi, i file modificati e i commit, e il diff della voce
// scelta in quello attivo.
type View struct {
	Files     []git.File
	Commits   []git.Commit
	Loaded    bool   // i commit sono stati letti
	OnCommits bool   // elenco attivo
	History   string // file a cui sono limitati i commit
	Err       string

	files, commits list

	diff   git.Diff
	detail *git.Detail // commit mostrato, nil se è un file
	shown  string      // a cosa si riferisce diff
	lines  []git.DiffLine
	width  int // larghezza per cui è mandato a capo il messaggio del commit
	digits int
	dtop   int
	dleft  int
	dh     int
}

func (v *View) Selected() (git.File, bool) {
	if v.files.sel >= len(v.Files) {
		return git.File{}, false
	}
	return v.Files[v.files.sel], true
}

// SetFiles aggiorna l'elenco mantenendo il file selezionato.
func (v *View) SetFiles(files []git.File) {
	cur, ok := v.Selected()
	top, away := v.files.top, v.files.away()
	v.Files = files
	if ok {
		v.Select(cur.Path)
	}
	v.files.move(0, len(files))
	if away {
		v.files.top = top
		v.files.scroll(0, len(files))
	}
}

func (v *View) Select(path string) bool {
	for i, f := range v.Files {
		if f.Path == path {
			v.files.sel = i
			v.files.reveal(len(v.Files))
			return true
		}
	}
	return false
}

// Move sposta la selezione nell'elenco attivo.
func (v *View) Move(d int) {
	if v.OnCommits {
		v.commits.move(d, len(v.Commits))
	} else {
		v.files.move(d, len(v.Files))
	}
}

// SetDiff mostra il diff di un file; lo scorrimento riparte solo se cambia.
func (v *View) SetDiff(path string, d git.Diff, err error) { v.set("file:"+path, d, nil, err) }

// SetDetail mostra un commit.
func (v *View) SetDetail(hash string, d git.Detail, err error) {
	if err != nil {
		v.set("", git.Diff{}, nil, err) // si riprova alla prossima occasione
		return
	}
	v.set("commit:"+hash, d.Diff, &d, nil)
}

// Showing dice se il commit è già mostrato: il suo contenuto non cambia.
func (v *View) Showing(hash string) bool { return v.shown == "commit:"+hash }

func (v *View) set(what string, d git.Diff, detail *git.Detail, err error) {
	if what != v.shown {
		v.dtop, v.dleft = 0, 0
	}
	v.shown, v.diff, v.detail, v.lines, v.width, v.Err = what, d, detail, d.Lines, 0, ""
	if err != nil {
		v.Err = err.Error()
	}
	v.digits = 3
	for _, l := range d.Lines {
		if n := max(l.Old, l.New); n >= 1000 {
			v.digits = max(v.digits, len(fmt.Sprint(n)))
		}
	}
	if detail == nil {
		v.Scroll(0, 0)
	}
}

// wrap mette in testa al diff di un commit autore, data e messaggio.
func (v *View) wrap(w int) {
	if v.detail == nil || v.width == w {
		return
	}
	v.width = w
	c := v.detail
	head := []git.DiffLine{{Kind: git.Note, Text: c.Author + " · " + c.Date.Format("02/01/2006 15:04") + " · " + c.Hash}, {Kind: git.Text}}
	for _, l := range strings.Split(c.Message, "\n") {
		for _, part := range strings.Split(ansi.Wrap(theme.Clean(l), max(10, w-2), ""), "\n") {
			head = append(head, git.DiffLine{Kind: git.Text, Text: part})
		}
	}
	v.lines = append(append(head, git.DiffLine{Kind: git.Text}), v.diff.Lines...)
}

func (v *View) Scroll(dy, dx int) {
	v.dtop = max(0, min(v.dtop+dy, len(v.lines)-v.dh))
	v.dleft = max(0, v.dleft+dx)
}

// Page è l'altezza di una pagina di diff.
func (v *View) Page() int { return max(1, v.dh-2) }

// Line è la riga del file (da zero) corrispondente alla prima modifica visibile.
func (v *View) Line() int {
	n := 0
	for i := v.dtop; i < len(v.lines); i++ {
		l := v.lines[i]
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
	if v.OnCommits {
		if c, ok := v.Commit(); ok {
			return fmt.Sprintf("%s  +%d -%d", c.Short, v.diff.Added, v.diff.Removed)
		}
		return "Nessun commit"
	}
	f, ok := v.Selected()
	if !ok {
		return "Nessuna modifica"
	}
	name := f.Path
	if f.Orig != "" {
		name = f.Orig + " → " + f.Path
	}
	return fmt.Sprintf("%s  +%d -%d", theme.Clean(name), v.diff.Added, v.diff.Removed)
}

func (v *View) Diff(w, h int) []string {
	v.dh = h
	v.wrap(w)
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
	for y := range out {
		i := v.dtop + y
		if i >= len(v.lines) {
			break
		}
		l := v.lines[i]
		fg, bg, sign, num := theme.Fg, theme.Bg, " ", l.New
		switch l.Kind {
		case git.Added:
			fg, bg, sign = theme.Green, theme.AddBg, "+"
		case git.Removed:
			fg, bg, sign, num = theme.Red, theme.RemoveBg, "-", l.Old
		case git.Hunk:
			out[y] = theme.SGR(theme.Func, theme.Raised, false) + theme.Fit(" "+theme.Clean(l.Text), w)
			continue
		case git.FileHead:
			out[y] = theme.SGR(theme.Accent, theme.Raised, true) + theme.Fit(" "+theme.Clean(l.Text), w)
			continue
		case git.Text:
			out[y] = theme.SGR(theme.Fg, theme.Bg, false) + theme.Fit(" "+theme.Clean(l.Text), w)
			continue
		case git.Note:
			out[y] = theme.SGR(theme.Dim, theme.Bg, false) + theme.Fit(" "+theme.Clean(l.Text), w)
			continue
		}
		tw := max(1, w-v.digits-4)
		text := ansi.Cut(theme.Clean(expandTabs(l.Text)), v.dleft, v.dleft+tw)
		out[y] = theme.SGR(theme.Dim, bg, false) + fmt.Sprintf(" %*d ", v.digits, num) +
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
