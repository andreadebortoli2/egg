package lang

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// Ogni testo passato a T deve avere la traduzione, e nessuna deve restare
// orfana quando un testo cambia.
func TestTraduzioniComplete(t *testing.T) {
	seen := map[string]bool{}
	root := filepath.Join("..", "..")
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") || d.Name() == "en.go" {
			return err
		}
		set := token.NewFileSet()
		f, err := parser.ParseFile(set, p, nil, 0)
		if err != nil {
			return err
		}
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.BasicLit:
				if n.Kind == token.STRING {
					s, _ := strconv.Unquote(n.Value)
					seen[s] = true
				}
			case *ast.CallExpr:
				sel, ok := n.Fun.(*ast.SelectorExpr)
				if !ok || len(n.Args) != 1 || sel.Sel.Name != "T" && sel.Sel.Name != "Error" {
					break
				}
				if x, ok := sel.X.(*ast.Ident); !ok || x.Name != "lang" {
					break
				}
				if l, ok := n.Args[0].(*ast.BasicLit); ok {
					if s, _ := strconv.Unquote(l.Value); en[s] == "" {
						t.Errorf("%s: manca l'inglese di %q", set.Position(l.Pos()), s)
					}
				}
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	verb := regexp.MustCompile(`%[-+#0-9.]*[a-z%]`)
	edge := func(s string) [2]int {
		return [2]int{len(s) - len(strings.TrimLeft(s, " \n")), len(s) - len(strings.TrimRight(s, " \n"))}
	}
	for it, e := range en {
		if !seen[it] {
			t.Errorf("traduzione non usata: %q", it)
		}
		if !slices.Equal(verb.FindAllString(it, -1), verb.FindAllString(e, -1)) {
			t.Errorf("segnaposto diversi: %q, %q", it, e)
		}
		if edge(it)[0] != edge(e)[0] || edge(it)[1] != edge(e)[1] && it != " non è nell'ultimo commit: " {
			t.Errorf("spazi diversi ai bordi: %q, %q", it, e)
		}
	}
}

func TestScelta(t *testing.T) {
	defer Use(Italian)
	e := Error("tempo scaduto")
	Use(English)
	Use("xx")
	if Code() != English || T("Esci") != "Quit" || e.Error() != "timed out" || T("boh") != "boh" {
		t.Fatal(Code(), T("Esci"), e)
	}
	Use(Italian)
	if T("Esci") != "Esci" || e.Error() != "tempo scaduto" {
		t.Fatal(T("Esci"), e)
	}
}
