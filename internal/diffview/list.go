package diffview

import (
	"fmt"
	"path"

	"github.com/andreadebortoli2/egg/internal/git"
	"github.com/andreadebortoli2/egg/internal/lang"
	"github.com/andreadebortoli2/egg/internal/theme"
)

// list è la parte comune ai due elenchi: selezione e scorrimento.
type list struct{ sel, top, h int }

func (l *list) move(d, n int) {
	l.sel = max(0, min(l.sel+d, n-1))
	l.reveal(n)
}

func (l *list) reveal(n int) {
	if l.h <= 0 {
		return
	}
	l.top = max(min(l.top, l.sel), l.sel-l.h+1)
	l.scroll(0, n)
}

// away dice se si è scorso lontano dalla selezione: in quel caso un
// aggiornamento non deve riportarci lì.
func (l *list) away() bool { return l.h > 0 && (l.sel < l.top || l.sel >= l.top+l.h) }

func (l *list) scroll(d, n int) { l.top = max(0, min(l.top+d, n-l.h)) }

func (l *list) resize(h, n int) {
	if h != l.h {
		l.h = h
		l.reveal(n)
	}
	l.scroll(0, n)
}

// minSplit è l'altezza sotto cui si vede solo l'elenco attivo.
const minSplit = 10

// split divide h righe tra file e commit, titoli esclusi. A chi ha poche voci
// basta il suo spazio, il resto va all'altro.
func (v *View) split(h int) (files, commits int) {
	if h < minSplit {
		if v.OnCommits {
			return 0, h - 1
		}
		return h - 1, 0
	}
	rest := h - 2
	files = min(max(len(v.Files), 1), max(rest/2, rest-max(len(v.Commits), 1)))
	return files, rest - files
}

// Sidebar disegna i file modificati e, sotto, i commit; h comprende i titoli.
func (v *View) Sidebar(w, h int) []theme.Box {
	fh, ch := v.split(h)
	v.files.resize(fh, len(v.Files))
	v.commits.resize(ch, len(v.Commits))
	onFiles, onCommits := !v.OnCommits && !v.Inside, v.OnCommits && !v.Inside
	title := func(s string, on bool) string {
		c := theme.Dim
		if on {
			c = theme.Accent
		}
		return theme.Heading(s, c, on || onFiles) // il bordo in comune è acceso con uno dei due
	}
	row := func(l list, i int, on bool) theme.RGB {
		switch {
		case i != l.sel:
			return theme.Panel
		case on:
			return theme.Select
		}
		return theme.Raised
	}
	empty := func(y int, s string) string {
		if y > 0 {
			s = ""
		}
		return theme.SGR(theme.Dim, theme.Panel, false) + theme.Fit(s, w)
	}
	var out []theme.Box
	if fh > 0 {
		rows := make([]string, 0, fh)
		for y := range fh {
			i := v.files.top + y
			if i >= len(v.Files) {
				rows = append(rows, empty(i, lang.T(" nessuna")))
				continue
			}
			rows = append(rows, fileRow(v.Files[i], w, row(v.files, i, onFiles)))
		}
		out = append(out, theme.Box{Title: title(fmt.Sprintf(lang.T("MODIFICHE %d"), len(v.Files)), onFiles), Rows: rows, On: onFiles})
	}
	if ch > 0 {
		s := lang.T("COMMIT")
		if v.History != "" {
			s = lang.T("COMMIT DI ") + theme.Clean(path.Base(v.History))
		}
		rows := make([]string, 0, ch)
		for y := range ch {
			i := v.commits.top + y
			if i >= len(v.Commits) {
				s := lang.T(" nessuno")
				if !v.Loaded {
					s = lang.T(" leggo…")
				}
				rows = append(rows, empty(i, s))
				continue
			}
			c, bg := v.Commits[i], row(v.commits, i, onCommits)
			rows = append(rows, theme.SGR(theme.Dim, bg, false)+theme.Fit(" "+c.Short+" "+theme.SGR(theme.Fg, bg, false)+theme.Clean(c.Subject), w))
		}
		out = append(out, theme.Box{Title: title(s, onCommits), Rows: rows, On: onCommits})
	}
	return out
}

// fileRow: prima colonna in stage, seconda ancora da mettere.
func fileRow(f git.File, w int, bg theme.RGB) string {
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
	return theme.SGR(theme.Fg, bg, false) + " " + mark(index, theme.Green) + mark(work, theme.StatusColor(work)) +
		theme.SGR(theme.Fg, bg, false) + " " + theme.FitLeft(theme.Clean(f.Path), w-4)
}

// at trova la riga y della colonna: quale elenco e quale voce, -1 sul titolo.
func (v *View) at(y int) (commits bool, i int) {
	if v.files.h > 0 {
		if y == 0 {
			return false, -1
		}
		if y <= v.files.h {
			return false, v.files.top + y - 1
		}
		y -= v.files.h + 1
	}
	if y == 0 {
		return true, -1
	}
	return true, v.commits.top + y - 1
}

// Click sceglie la voce alla riga y, titoli compresi; sul titolo attiva solo
// l'elenco.
func (v *View) Click(y int) {
	commits, i := v.at(y)
	v.OnCommits, v.Inside = commits, false
	if commits && i >= 0 && i < len(v.Commits) {
		v.commits.sel = i
	} else if !commits && i >= 0 && i < len(v.Files) {
		v.files.sel = i
	}
}

// ScrollList scorre l'elenco sotto la riga y.
func (v *View) ScrollList(y, d int) {
	if commits, _ := v.at(y); commits {
		v.commits.scroll(d, len(v.Commits))
	} else {
		v.files.scroll(d, len(v.Files))
	}
}

// NearEnd dice se si sta arrivando in fondo ai commit caricati.
func (v *View) NearEnd() bool {
	return max(v.commits.sel, v.commits.top+v.commits.h) >= len(v.Commits)-10
}

func (v *View) Commit() (git.Commit, bool) {
	if v.commits.sel >= len(v.Commits) {
		return git.Commit{}, false
	}
	return v.Commits[v.commits.sel], true
}

// SetCommits aggiorna l'elenco mantenendo il commit selezionato.
func (v *View) SetCommits(cs []git.Commit) {
	cur, ok := v.Commit()
	away := v.commits.away()
	v.Commits, v.Loaded = cs, true
	if ok {
		for i, c := range cs {
			if c.Hash == cur.Hash && i != v.commits.sel {
				v.commits.sel = i
				if !away {
					v.commits.reveal(len(cs))
				}
			}
		}
	}
	v.commits.sel = max(0, min(v.commits.sel, len(cs)-1))
	if now, _ := v.Commit(); v.OnCommits && now.Hash != cur.Hash {
		v.Inside = false
	}
}

// SetHistory limita i commit a un file; vuoto per tutti.
func (v *View) SetHistory(path string) {
	v.Inside = false
	v.History, v.Commits, v.Loaded, v.commits.sel, v.commits.top = path, nil, false, 0, 0
}
