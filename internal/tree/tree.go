// Package tree mostra le cartelle e i file della repo.
package tree

import (
	"errors"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/andreadebortoli2/egg/internal/lang"
	"github.com/andreadebortoli2/egg/internal/theme"
)

type Entry struct {
	Name string
	Dir  bool
}

// Row è una riga visibile. Path è relativo alla radice, con /.
type Row struct {
	Path  string
	Depth int
	Dir   bool
}

type Tree struct {
	dirs     map[string][]Entry
	expanded map[string]bool
	rows     []Row
	sel, top int
	h        int
	pending  string // percorso da selezionare quando compare
	status   map[string]byte
	ignored  map[string]bool
}

func New() *Tree {
	return &Tree{dirs: map[string][]Entry{}, expanded: map[string]bool{"": true}, h: 1}
}

// Expanded elenca le cartelle da leggere.
func (t *Tree) Expanded() []string {
	out := make([]string, 0, len(t.expanded))
	for d := range t.expanded {
		out = append(out, d)
	}
	return out
}

// Load legge le cartelle indicate. Va eseguita fuori da Update.
func Load(root string, dirs []string) map[string][]Entry {
	out := map[string][]Entry{}
	for _, d := range dirs {
		list, err := os.ReadDir(filepath.Join(root, filepath.FromSlash(d)))
		if err != nil && len(list) == 0 {
			continue
		}
		es := make([]Entry, 0, len(list))
		for _, e := range list {
			if e.Name() == ".git" {
				continue
			}
			dir := e.IsDir()
			if e.Type()&(fs.ModeSymlink|fs.ModeIrregular) != 0 {
				if info, err := os.Stat(filepath.Join(root, filepath.FromSlash(d), e.Name())); err == nil {
					dir = info.IsDir()
				}
			}
			es = append(es, Entry{e.Name(), dir})
		}
		slices.SortFunc(es, func(a, b Entry) int {
			if a.Dir != b.Dir {
				if a.Dir {
					return -1
				}
				return 1
			}
			if c := strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)); c != 0 {
				return c
			}
			return strings.Compare(a.Name, b.Name)
		})
		out[d] = es
	}
	return out
}

// SetDirs aggiorna il contenuto delle cartelle. Arriva anche da solo ogni
// pochi secondi, quindi non sposta la vista di chi ha scorso lontano dalla
// selezione.
func (t *Tree) SetDirs(dirs map[string][]Entry) {
	top, first := t.top, ""
	if top > 0 && top < len(t.rows) {
		first = t.rows[top].Path
	}
	away := len(t.rows) > 0 && (t.sel < top || t.sel >= top+t.h)
	waiting := t.pending
	t.dirs = dirs
	t.rebuild()
	if away && t.pending == waiting { // non è comparso il file da mostrare
		if i := t.index(first); i >= 0 {
			top = i
		}
		t.top = top
		t.Scroll(0)
	}
}

// SetStatus riceve lo stato git per percorso; le cartelle lo ereditano.
func (t *Tree) SetStatus(files map[string]byte) {
	t.status = make(map[string]byte, len(files))
	for p, c := range files {
		t.status[p] = c
		for d := path.Dir(p); d != "." && d != "/"; d = path.Dir(d) {
			if t.status[d] != 0 {
				break
			}
			t.status[d] = 'M'
		}
	}
}

// SetIgnored riceve i percorsi ignorati da git, disegnati più tenui.
func (t *Tree) SetIgnored(paths map[string]bool) { t.ignored = paths }

// Ignored chiede a check quali voci lette da Load sono ignorate. git non
// risponde per ciò che sta oltre un collegamento o in un'altra repo: lì vale
// la risposta data per la cartella. Va eseguita fuori da Update.
func Ignored(root string, dirs map[string][]Entry, check func([]string) (map[string]bool, error)) (map[string]bool, error) {
	outside := func(dir string) bool {
		for d := dir; d != "" && d != "."; d = path.Dir(d) {
			p := filepath.Join(root, filepath.FromSlash(d))
			if info, err := os.Lstat(p); err != nil || info.Mode()&(fs.ModeSymlink|fs.ModeIrregular) != 0 {
				return true
			}
			if _, err := os.Lstat(filepath.Join(p, ".git")); err == nil {
				return true
			}
		}
		return false
	}
	var ask, inherit []string
	for d, es := range dirs {
		out := outside(d)
		for _, e := range es {
			if p := path.Join(d, e.Name); out {
				inherit = append(inherit, p)
			} else {
				ask = append(ask, p)
			}
		}
	}
	list, err := check(ask)
	if err != nil {
		return nil, err
	}
	for _, p := range inherit {
		for d := path.Dir(p); d != "."; d = path.Dir(d) {
			if list[d] {
				list[p] = true
				break
			}
		}
	}
	return list, nil
}

func (t *Tree) rebuild() {
	cur, _ := t.Selected()
	t.rows = t.rows[:0]
	t.walk("", 0)
	want := cur.Path
	if t.pending != "" {
		want = t.pending
	}
	if i := t.index(want); i >= 0 {
		t.sel = i
		if want == t.pending {
			t.pending = ""
		}
	}
	t.move(0)
}

func (t *Tree) index(p string) int {
	return slices.IndexFunc(t.rows, func(r Row) bool { return r.Path == p })
}

func (t *Tree) walk(dir string, depth int) {
	for _, e := range t.dirs[dir] {
		p := path.Join(dir, e.Name)
		t.rows = append(t.rows, Row{p, depth, e.Dir})
		if e.Dir && t.expanded[p] {
			t.walk(p, depth+1)
		}
	}
}

func (t *Tree) Selected() (Row, bool) {
	if t.sel < 0 || t.sel >= len(t.rows) {
		return Row{}, false
	}
	return t.rows[t.sel], true
}

func (t *Tree) move(d int) {
	t.sel = max(0, min(t.sel+d, len(t.rows)-1))
	if t.sel < t.top {
		t.top = t.sel
	} else if t.sel >= t.top+t.h {
		t.top = t.sel - t.h + 1
	}
	t.top = max(0, min(t.top, len(t.rows)-t.h))
}

func (t *Tree) Move(d int) { t.move(d) }

func (t *Tree) Scroll(d int) { t.top = max(0, min(t.top+d, len(t.rows)-t.h)) }

func (t *Tree) SetHeight(h int) {
	if h != t.h {
		t.h = max(1, h)
		t.move(0)
	}
}

// ClickRow seleziona la riga alla posizione y.
func (t *Tree) ClickRow(y int) bool {
	if i := t.top + y; i >= 0 && i < len(t.rows) {
		t.sel = i
		return true
	}
	return false
}

// SetExpanded apre o chiude una cartella; true se servono dati da disco.
func (t *Tree) SetExpanded(dir string, open bool) (reload bool) {
	if open {
		t.expanded[dir] = true
	} else {
		delete(t.expanded, dir)
	}
	t.rebuild()
	_, known := t.dirs[dir]
	return open && !known
}

func (t *Tree) IsExpanded(dir string) bool { return t.expanded[dir] }

// Parent seleziona la cartella che contiene la riga corrente.
func (t *Tree) Parent() {
	if r, ok := t.Selected(); ok {
		if i := t.index(path.Dir(r.Path)); i >= 0 {
			t.sel = i
			t.move(0)
		}
	}
}

// Show apre le cartelle che portano a p e lo seleziona.
func (t *Tree) Show(p string) (reload bool) {
	for d := path.Dir(p); d != "." && d != "/"; d = path.Dir(d) {
		t.expanded[d] = true
		if _, ok := t.dirs[d]; !ok {
			reload = true
		}
	}
	t.pending = p
	t.rebuild()
	return reload
}

// View disegna l'albero. Il colore dice il tipo di file, il segno a destra
// lo stato git; icons richiede un Nerd Font nel terminale.
func (t *Tree) View(w, h int, focused bool, active string, icons bool) []string {
	t.SetHeight(h)
	out := make([]string, h)
	for y := range out {
		i := t.top + y
		if i >= len(t.rows) {
			out[y] = theme.SGR(theme.Fg, theme.Panel, false) + strings.Repeat(" ", w)
			continue
		}
		r := t.rows[i]
		bg := theme.Panel
		if r.Path == active {
			bg = theme.Raised
		}
		if i == t.sel && focused {
			bg = theme.Select
		}
		arrow := "  "
		if r.Dir {
			arrow = "▸ "
			if t.expanded[r.Path] {
				arrow = "▾ "
			}
		}
		k := kindOf(r.Path, r.Dir, t.expanded[r.Path])
		left := theme.SGR(theme.Dim, bg, false) + " " + strings.Repeat("  ", r.Depth) + arrow
		// i colori già tenui restano come sono, o non si leggerebbero
		ink := func(c theme.RGB) string {
			if t.ignored[r.Path] && c != theme.Dim {
				return theme.Muted(c, bg)
			}
			return theme.SGR(c, bg, false)
		}
		left += ink(k.color)
		if icons {
			left += string(k.icon) + "  " // il simbolo sborda nella seconda cella
		}
		if theme.Quiet() && k.color != theme.Dim {
			left += ink(theme.Fg)
		}
		left += theme.Clean(path.Base(r.Path))
		right := ""
		if st := t.status[r.Path]; st != 0 {
			mark := string(st)
			if r.Dir {
				mark = "●"
			}
			right = theme.SGR(theme.StatusColor(st), bg, true) + " " + mark + " "
		}
		out[y] = theme.Bar(left, right, w)
	}
	return out
}

// ---- operazioni su disco ----

func local(root, rel string) (string, error) {
	p := filepath.FromSlash(rel)
	if !filepath.IsLocal(p) || filepath.Clean(p) == "." {
		return "", errors.New(lang.T("nome non valido: ") + rel)
	}
	return filepath.Join(root, p), nil
}

// Create crea un file, o una cartella se rel finisce con /.
func Create(root, rel string) error {
	p, err := local(root, rel)
	if err != nil {
		return err
	}
	if _, err := os.Lstat(p); err == nil {
		return errors.New(lang.T("esiste già: ") + rel)
	}
	if strings.HasSuffix(rel, "/") || strings.HasSuffix(rel, `\`) && filepath.Separator == '\\' {
		return os.MkdirAll(p, 0o755)
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	return f.Close()
}

// Rename sposta un file senza mai sovrascriverne un altro.
func Rename(root, from, to string) error {
	src, err := local(root, from)
	if err != nil {
		return err
	}
	dst, err := local(root, to)
	if err != nil {
		return err
	}
	if di, err := os.Lstat(dst); err == nil {
		// su Windows cambiare solo le maiuscole punta allo stesso file
		if si, err := os.Lstat(src); err != nil || !os.SameFile(si, di) {
			return errors.New(lang.T("esiste già: ") + to)
		}
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	return os.Rename(src, dst)
}
