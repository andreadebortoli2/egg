package tree

import (
	"fmt"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/andreadebortoli2/egg/internal/theme"
)

func TestTipi(t *testing.T) {
	for p, want := range map[string]kind{
		"a/User.PHP": byExt[".php"], "v/home.blade.php": laravel, "Dockerfile": docker, ".env.example": secret,
		"package.json": npm, "x.json": byExt[".json"], "senza": plain, "x.boh": plain,
	} {
		if got := kindOf(p, false, false); got != want {
			t.Errorf("%s: %x", p, got.icon)
		}
	}
	if kindOf("x.php", true, false) != folder || kindOf("src", true, true) != folderOpen {
		t.Error("cartelle")
	}
	if kindOf("a/vendor", true, false).color != theme.Dim {
		t.Error("vendor")
	}
}

func TestVista(t *testing.T) {
	tr := New()
	tr.SetDirs(map[string][]Entry{"": {{"src", true}, {"a.go", false}, {"nome lunghissimo.php", false}}})
	tr.SetStatus(map[string]byte{"src/x": 'A', "a.go": 'M'})
	for _, icons := range []bool{true, false} {
		for _, w := range []int{4, 12, 30} {
			for i, l := range tr.View(w, 5, true, "a.go", icons) {
				if n := ansi.StringWidth(l); n != w {
					t.Errorf("riga %d larga %d invece di %d", i, n, w)
				}
			}
		}
		v := tr.View(30, 5, true, "", icons)
		if strings.ContainsRune(v[0], folder.icon) != icons || strings.ContainsRune(v[1], golang.icon) != icons {
			t.Error("icone", icons)
		}
		if s := ansi.Strip(v[0]); !strings.HasSuffix(s, "● ") {
			t.Errorf("%q", s)
		}
		if s := ansi.Strip(v[1]); !strings.HasSuffix(s, "M ") {
			t.Errorf("%q", s)
		}
	}
}

// egg rilegge le cartelle ogni pochi secondi: chi ha scorso con la rotella
// deve restare dov'è.
func TestRileggereNonScorre(t *testing.T) {
	list := func(first ...Entry) map[string][]Entry {
		for i := range 100 {
			first = append(first, Entry{fmt.Sprintf("f%02d", i), false})
		}
		return map[string][]Entry{"": first}
	}
	top := func(tr *Tree) string { return tr.rows[tr.top].Path }
	tr := New()
	tr.SetHeight(10)
	tr.SetDirs(list())
	tr.Scroll(50)
	tr.SetDirs(list())
	if top(tr) != "f50" {
		t.Fatal(top(tr))
	}
	tr.SetDirs(list(Entry{"a", false})) // un file nuovo più su
	if top(tr) != "f50" {
		t.Fatal(top(tr))
	}
	if r, _ := tr.Selected(); r.Path != "f00" {
		t.Fatal(r)
	}
	tr.SetDirs(map[string][]Entry{"": {{"solo", false}}})
	if tr.top != 0 {
		t.Fatal(tr.top)
	}
	tr.SetDirs(list())
	tr.Scroll(50)
	tr.Move(1) // da tastiera si torna alla selezione
	if tr.sel < tr.top || tr.sel >= tr.top+tr.h {
		t.Fatal(tr.sel, tr.top)
	}
	tr.Show("f90")
	if tr.sel < tr.top || tr.sel >= tr.top+tr.h {
		t.Fatal(tr.sel, tr.top)
	}
}
