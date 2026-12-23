package diffview

import (
	"strings"

	"github.com/andreadebortoli2/egg/internal/git"
)

func changed(l git.DiffLine) bool { return l.Kind == git.Added || l.Kind == git.Removed }

// Enter passa dall'elenco al riquadro del diff; false se non c'è una voce.
func (v *View) Enter() bool {
	_, file := v.Selected()
	_, commit := v.Commit()
	v.Inside = v.OnCommits && commit || !v.OnCommits && file
	if v.cur < v.dtop || v.cur >= v.dtop+v.dh {
		v.cur = -1 // si era scorso altrove
	}
	return v.Inside
}

// line è la riga scelta. Se non ce n'è ancora una è la prima modifica che si
// vede, o la prima riga di un commit, che comincia dal messaggio.
func (v *View) line() int {
	if v.cur >= 0 {
		return min(v.cur, max(0, len(v.lines)-1))
	}
	if v.detail == nil {
		if i := v.visibleChange(); i >= 0 {
			return i
		}
	}
	return min(v.dtop, max(0, len(v.lines)-1))
}

func (v *View) visibleChange() int {
	for i := v.dtop; i < min(v.dtop+v.dh, len(v.lines)); i++ {
		if changed(v.lines[i]) {
			return i
		}
	}
	return -1
}

// MoveLine sposta la riga scelta e la tiene in vista.
func (v *View) MoveLine(d int) {
	v.cur = max(0, min(v.line()+d, len(v.lines)-1))
	v.dtop = max(min(v.dtop, v.cur), v.cur-max(1, v.dh)+1)
	v.Scroll(0, 0)
}

// NextChange va all'inizio del gruppo di modifiche successivo, o precedente.
func (v *View) NextChange(back bool) bool {
	d := 1
	if back {
		d = -1
	}
	for i := v.line() + d; i >= 0 && i < len(v.lines); i += d {
		if changed(v.lines[i]) && (i == 0 || !changed(v.lines[i-1])) {
			v.cur = i
			v.reveal()
			return true
		}
	}
	return false
}

// ClickLine entra nel riquadro e sceglie la riga y tra quelle visibili; false
// sotto l'ultima.
func (v *View) ClickLine(y int) bool {
	if !v.Enter() || v.dtop+y >= len(v.lines) {
		return false
	}
	v.cur, v.find.hit = v.dtop+y, -1
	return true
}

// Line è la riga scelta, per riconoscere un doppio clic.
func (v *View) Line() int { return v.line() }

// Target dice quale file aprire, relativo alla repository, e a che riga (da
// zero): quella scelta o, dall'elenco, la prima modifica visibile. Una riga
// eliminata porta dove si trovava.
func (v *View) Target() (path string, line int, ok bool) {
	at := v.line()
	if !v.Inside {
		at = max(v.dtop, v.visibleChange())
	}
	if v.OnCommits {
		if c, ok := v.Commit(); !ok || !v.Showing(c.Hash) {
			return "", 0, false // il diff sta ancora arrivando
		}
		head := -1
		for i, l := range v.lines {
			if i > at && head >= 0 {
				break
			}
			if l.Kind == git.FileHead {
				head = i
			}
		}
		if head < 0 {
			return "", 0, false
		}
		at = max(at, head)
		path = v.lines[head].Text
		if i := strings.LastIndex(path, " → "); i >= 0 {
			path = path[i+len(" → "):]
		}
	} else {
		f, ok := v.Selected()
		if !ok {
			return "", 0, false
		}
		path = f.Path
		if v.shown != "file:"+path {
			return path, 0, true
		}
	}
	if at >= len(v.lines) {
		return path, 0, true
	}
	inHunk := changed(v.lines[at]) || v.lines[at].Kind == git.Context
	for i := at; i < len(v.lines); i++ {
		l := v.lines[i]
		if i > at && (l.Kind == git.FileHead || inHunk && l.Kind == git.Hunk) {
			break
		}
		if l.New > 0 {
			return path, l.New - 1, true
		}
	}
	for i := at; i >= 0 && v.lines[i].Kind != git.FileHead; i-- {
		if v.lines[i].New > 0 {
			return path, v.lines[i].New - 1, true
		}
	}
	return path, 0, true
}
