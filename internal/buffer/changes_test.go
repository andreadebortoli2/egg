package buffer

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

func TestChanges(t *testing.T) {
	for _, c := range []struct{ a, b, want string }{
		{"a b c", "a b c", ""},
		{"a b c", "a X c", ".G."},
		{"a b c", "a b N c", "..G."},
		{"a b c", "a c", ".r"},
		{"a b c", "a b", ".v"},
		{"a b c", "b c", "r."},
		{"a b c d e f", "a X c d f", ".G..r"},
		{"a b a b a", "a b b a", "..r."},
		{"", "x y", "GG"},
	} {
		got := ""
		for _, m := range Changes(strings.Fields(c.a), strings.Fields(c.b)) {
			got += map[Mark]string{0: ".", LineChanged: "G", DeletedAbove: "r", DeletedBelow: "v"}[m]
		}
		if got != c.want {
			t.Errorf("%q → %q: %q, voglio %q", c.a, c.b, got, c.want)
		}
	}
}

// Le righe senza segno devono essere, in ordine, righe dell'originale, e fuori
// dalle zone segnate non deve mancare niente.
func TestChangesACaso(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for range 5000 {
		mk := func() []string {
			s := make([]string, r.IntN(14))
			for i := range s {
				s[i] = string(rune('a' + r.IntN(5)))
			}
			return s
		}
		a, b := mk(), mk()
		marks := Changes(a, b)
		if marks == nil {
			if !slices.Equal(a, b) && len(b) > 0 {
				t.Fatal(a, b)
			}
			continue
		}
		at, same := 0, 0
		for i, m := range marks {
			if m&LineChanged != 0 {
				continue
			}
			same++
			j := slices.Index(a[at:], b[i])
			if j < 0 {
				t.Fatal(a, b, marks)
			}
			at += j + 1
		}
		// confronto con la soluzione esatta
		best := make([][]int, len(a)+1)
		for i := range best {
			best[i] = make([]int, len(b)+1)
		}
		for i := range a {
			for j := range b {
				best[i+1][j+1] = max(best[i][j+1], best[i+1][j])
				if a[i] == b[j] {
					best[i+1][j+1] = max(best[i+1][j+1], best[i][j]+1)
				}
			}
		}
		if same != best[len(a)][len(b)] {
			t.Fatal("non minimo", a, b, marks, same, best[len(a)][len(b)])
		}
	}
}

func TestFindFiltri(t *testing.T) {
	b := New([]string{"foo Foo food", "prefoo foo_1 (foo)"})
	for _, c := range []struct {
		opt  FindOptions
		want int
	}{{FindOptions{}, 6}, {FindOptions{Case: true}, 5}, {FindOptions{Word: true}, 3}, {FindOptions{Case: true, Word: true}, 2}} {
		if n := len(b.Find("foo", c.opt)); n != c.want {
			t.Error(c.opt, n)
		}
	}
	if n := len(b.Find("food\nprefoo", FindOptions{Word: true})); n != 1 {
		t.Error("su due righe", n)
	}
}

func big(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("\triga numero %d con un po' di testo", i%5000)
	}
	return out
}

func BenchmarkChangesUnaRiga(b *testing.B) {
	x, y := big(50000), big(50000)
	y[25000] = "cambiata"
	for b.Loop() {
		Changes(x, y)
	}
}

func BenchmarkChangesPeggiore(b *testing.B) { // tutte le righe spostate
	x, y := big(50000), big(50000)
	slices.Reverse(y)
	for b.Loop() {
		Changes(x, y)
	}
}
