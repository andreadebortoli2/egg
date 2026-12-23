// Package diffview mostra i file modificati e il loro diff.
package diffview

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/andreadebortoli2/egg/internal/buffer"
	"github.com/andreadebortoli2/egg/internal/git"
	"github.com/andreadebortoli2/egg/internal/lang"
	"github.com/andreadebortoli2/egg/internal/theme"
)

// View ha due elenchi, i file modificati e i commit, e il diff della voce
// scelta in quello attivo.
type View struct {
	Files     []git.File
	Commits   []git.Commit
	Loaded    bool   // i commit sono stati letti
	OnCommits bool   // elenco attivo
	Inside    bool   // si sta leggendo il diff, non l'elenco
	History   string // file a cui sono limitati i commit
	Err       string

	files, commits list

	diff   git.Diff
	detail *git.Detail // commit mostrato, nil se è un file
	shown  string      // a cosa si riferisce diff
	lines  []git.DiffLine
	width  int // larghezza per cui è mandato a capo il messaggio del commit
	digits int
	cur    int // riga scelta, -1 se non ancora
	dtop   int
	dleft  int
	dh     int
	w, tw  int // larghezza del riquadro e del testo
	find   finder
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
	if now, _ := v.Selected(); !v.OnCommits && now.Path != cur.Path {
		v.Inside = false // quello che si leggeva non c'è più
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
	other := what != v.shown
	if other {
		v.dtop, v.dleft, v.cur = 0, 0, -1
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
	if v.w > 0 {
		v.wrap(v.w) // subito: un tasto può arrivare prima del disegno
	}
	if other && v.find.text != "" { // si cercava già mentre arrivava
		v.find.origin = 0
		v.SetFind(v.find.text, v.find.opt)
	} else {
		v.search()
	}
}

// wrap mette in testa al diff di un commit autore, data e messaggio.
func (v *View) wrap(w int) {
	if v.detail == nil || v.width == w {
		return
	}
	before := len(v.lines)
	v.width = w
	c := v.detail
	head := []git.DiffLine{{Kind: git.Note, Text: c.Author + " · " + c.Date.Format(lang.T("02/01/2006 15:04")) + " · " + c.Hash}, {Kind: git.Text}}
	for _, l := range strings.Split(c.Message, "\n") {
		for _, part := range strings.Split(ansi.Wrap(theme.Clean(l), max(10, w-2), ""), "\n") {
			head = append(head, git.DiffLine{Kind: git.Text, Text: part})
		}
	}
	v.lines = append(append(head, git.DiffLine{Kind: git.Text}), v.diff.Lines...)
	if v.cur >= 0 { // il messaggio sopra occupa più o meno righe di prima
		v.cur = max(0, v.cur+len(v.lines)-before)
	}
	v.find.origin = max(0, v.find.origin+len(v.lines)-before)
	v.search()
}

func (v *View) Scroll(dy, dx int) {
	v.dtop = max(0, min(v.dtop+dy, len(v.lines)-v.dh))
	v.dleft = max(0, v.dleft+dx)
}

// Page è l'altezza di una pagina di diff.
func (v *View) Page() int { return max(1, v.dh-2) }

func (v *View) Title() string {
	if v.OnCommits {
		if c, ok := v.Commit(); ok {
			return fmt.Sprintf("%s  +%d -%d", c.Short, v.diff.Added, v.diff.Removed)
		}
		return lang.T("Nessun commit")
	}
	f, ok := v.Selected()
	if !ok {
		return lang.T("Nessuna modifica")
	}
	name := f.Path
	if f.Orig != "" {
		name = f.Orig + " → " + f.Path
	}
	return fmt.Sprintf("%s  +%d -%d", theme.Clean(name), v.diff.Added, v.diff.Removed)
}

func (v *View) Diff(w, h int) []string {
	v.dh, v.w, v.tw = h, w, max(1, w-v.digits-4)
	v.wrap(w)
	v.Scroll(0, 0)
	cur := -1
	if v.Inside {
		v.cur = v.line()
		cur = v.cur
	}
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
		}
		title := func(style string) string { return theme.Fit(style+" "+v.mark(i, shown(l), style), w) }
		head := theme.Raised
		if i == cur {
			bg, head = theme.Select, theme.Select
		}
		switch l.Kind {
		case git.Hunk:
			out[y] = title(theme.SGR(theme.Func, head, false))
			continue
		case git.FileHead:
			out[y] = title(theme.SGR(theme.Accent, head, true))
			continue
		case git.Text:
			out[y] = title(theme.SGR(theme.Fg, bg, false))
			continue
		case git.Note:
			out[y] = title(theme.SGR(theme.Dim, bg, false))
			continue
		}
		text := ansi.Cut(v.mark(i, shown(l), theme.SGR(fg, bg, false)), v.dleft, v.dleft+v.tw)
		out[y] = theme.SGR(theme.Dim, bg, false) + fmt.Sprintf(" %*d ", v.digits, num) +
			theme.SGR(fg, bg, false) + sign + " " + theme.Fit(text, v.tw)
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
