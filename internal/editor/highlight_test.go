package editor

import (
	"strings"
	"testing"

	"github.com/andreadebortoli2/egg/internal/theme"
)

func TestColori(t *testing.T) {
	for _, c := range []struct {
		path, line, word string
		want             theme.RGB
	}{
		{"a.php", "return $this->nome;", "return", theme.Control},
		{"a.php", "return $this->nome;", "$this", theme.Self},
		{"a.php", "return $this->nome;", "nome", theme.Member},
		{"a.php", "$x = $a->corri(1);", "corri", theme.Func},
		{"a.php", "$x = strlen($y);", "strlen", theme.Func},
		{"a.php", "$x = Utente::LIMITE;", "Utente", theme.Type},
		{"a.php", "$x = Utente::LIMITE;", "LIMITE", theme.Const},
		{"a.php", "$x = DB::table('a');", "DB", theme.Type},
		{"a.php", "$x = DB::table('a');", "'a'", theme.Str},
		{"a.php", "use Illuminate\\Facades\\DB;", "Illuminate", theme.Type},
		{"a.php", "function f(): array {}", "array", theme.Type},
		{"a.php", "$x = fn ($u) => true;", "fn", theme.Keyword},
		{"a.php", "$x = fn ($u) => true;", "true", theme.Const},
		{"a.php", "/** nota */", "nota", theme.Dim},
		{"a.ts", "const n = foo.bar(y);", "const", theme.Keyword},
		{"a.ts", "const n = foo.bar(y);", "foo", theme.Fg},
		{"a.ts", "const n = foo.bar(y);", "bar", theme.Func},
		{"a.ts", "const n = foo.lato;", "lato", theme.Member},
		{"a.ts", "const n = [...lista];", "lista", theme.Fg},
		{"a.go", "var x http.Handler", "Handler", theme.Member},
		{"a.py", "x = self.q.run(y)", "run", theme.Func},
		{"a.html", "<div class=\"a\">", "div", theme.Tag},
		{"a.html", "<div class=\"a\">", "class", theme.Member},
	} {
		lines := []string{c.line}
		if c.path == "a.php" {
			lines = []string{"<?php", c.line}
		}
		h := Colorize(c.path, lines)
		at := strings.Index(c.line, c.word)
		got := theme.RGB(0)
		for _, s := range h.spans[len(lines)-1] {
			if at < s.End {
				got = s.Color
				break
			}
		}
		if got != c.want {
			t.Errorf("%s in %q: colore %d invece di %d", c.word, c.line, got, c.want)
		}
	}
}
