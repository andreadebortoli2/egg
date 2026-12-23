package tree

import (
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
