package buffer

import (
	"errors"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func eq(t *testing.T, got, want string) {
	t.Helper()
	if got != want {
		t.Fatalf("\n ho %q\nvoglio %q", got, want)
	}
}

func TestAddNextEScrittura(t *testing.T) {
	b := FromString("foo bar foo\nfoo x")
	b.AddNext() // parola
	b.AddNext()
	b.AddNext()
	if len(b.Sels()) != 3 {
		t.Fatalf("selezioni: %v", b.Sels())
	}
	if b.AddNext() {
		t.Fatal("non ci sono altre ripetizioni")
	}
	b.Type("à")
	b.Type("b")
	eq(t, b.String(), "àb bar àb\nàb x")
	b.Undo()
	eq(t, b.String(), "foo bar foo\nfoo x")
	if len(b.Sels()) != 3 {
		t.Fatal("undo deve ripristinare le selezioni")
	}
	b.Redo()
	eq(t, b.String(), "àb bar àb\nàb x")
}

func TestAddNextRicomincia(t *testing.T) {
	b := FromString("a a a")
	b.Select(Pos{0, 4}, Pos{0, 5})
	b.AddNext()
	if b.Primary() != (Sel{Pos{0, 0}, Pos{0, 1}}) {
		t.Fatalf("%v", b.Primary())
	}
}

func TestSelectAllMatches(t *testing.T) {
	b := FromString("aaaa\nxaay")
	b.Select(Pos{0, 0}, Pos{0, 2})
	if n := b.SelectAllMatches(); n != 3 {
		t.Fatalf("n=%d", n)
	}
	b.Type("b") // selezioni adiacenti restano distinte
	eq(t, b.String(), "bb\nxby")
	b = FromString("a\nb\na\nb\na\nb")
	b.Select(Pos{0, 0}, Pos{2, 0})
	if n := b.SelectAllMatches(); n != 2 {
		t.Fatalf("multiriga n=%d", n)
	}
	b.Type("-")
	eq(t, b.String(), "--a\nb")
}

func TestCopiaIncolla(t *testing.T) {
	b := FromString("uno\ndue\ntre")
	b.SetCursor(Pos{1, 1})
	clip := b.Cut()
	eq(t, clip, "due\n")
	eq(t, b.String(), "uno\ntre")
	b.Paste("due\r\n")
	eq(t, b.String(), "uno\ndue\ntre")
	b.SetCursor(Pos{2, 0})
	b.Cut()
	eq(t, b.String(), "uno\ndue")

	b = FromString("a b\n\n")
	b.Select(Pos{0, 0}, Pos{0, 1})
	b.setSels([]Sel{{Pos{0, 0}, Pos{0, 1}}, {Pos{0, 2}, Pos{0, 3}}}, 0)
	c := b.Copy()
	b.setSels([]Sel{{Pos{1, 0}, Pos{1, 0}}, {Pos{2, 0}, Pos{2, 0}}}, 0)
	b.Paste(c)
	eq(t, b.String(), "a b\na\nb")
}

func TestCancellazione(t *testing.T) {
	b := FromString("👨‍👩‍👧e\u0301x")
	b.Move(DocEnd, false)
	b.Backspace()
	b.Backspace()
	eq(t, b.String(), "👨‍👩‍👧")
	b.Backspace()
	eq(t, b.String(), "")
	v := b.Version()
	b.Backspace()
	if b.Version() != v {
		t.Fatal("backspace a vuoto non deve modificare")
	}
	b = FromString("ab\ncd")
	b.setSels([]Sel{{Pos{0, 0}, Pos{0, 0}}, {Pos{1, 0}, Pos{1, 0}}}, 1)
	b.Backspace()
	eq(t, b.String(), "abcd")
	if len(b.Sels()) != 2 {
		t.Fatal(b.Sels())
	}
}

func TestIndentazione(t *testing.T) {
	b := FromString("a\n\nb")
	b.SelectAll()
	b.Tab("  ")
	eq(t, b.String(), "  a\n\n  b")
	b.Outdent("  ")
	eq(t, b.String(), "a\n\nb")
	b = FromString("\tx")
	b.Move(DocEnd, false)
	b.Newline()
	eq(t, b.String(), "\tx\n\t")
	if FromString("a\n  b\n    c").IndentUnit() != "  " {
		t.Fatal("unità")
	}
}

func TestSuGiuMantieneColonna(t *testing.T) {
	b := FromString("abcdef\nx\nabcdef")
	b.SetCursor(Pos{0, 5})
	b.MoveLines(1, false)
	b.MoveLines(1, false)
	if b.Primary().Head != (Pos{2, 5}) {
		t.Fatal(b.Primary())
	}
}

func TestFindFold(t *testing.T) {
	b := FromString("Perché PERCHÉ perche")
	if n := len(b.FindAll("perché", true)); n != 2 {
		t.Fatal(n)
	}
}

func TestFormati(t *testing.T) {
	for _, s := range []string{"", "a", "a\n", "a\r\nb\r\n", "a\r\nb\nc", "\xef\xbb\xbfa\r\n", "a\rb\n", "\n\n"} {
		f, err := Decode([]byte(s))
		if err != nil {
			t.Fatal(err)
		}
		eq(t, string(Encode(f.Lines, f.Format)), s)
	}
	if f, _ := Decode([]byte("a\xffb")); f.ReadOnly == "" {
		t.Fatal("non UTF-8 deve essere di sola lettura")
	}
	if _, err := Decode([]byte("a\x00b")); !errors.Is(err, ErrBinary) {
		t.Fatal(err)
	}
}

func TestSalvataggioConflitto(t *testing.T) {
	p := filepath.Join(t.TempDir(), "à b.txt")
	os.WriteFile(p, []byte("uno\r\n"), 0o644)
	f, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	st, err := Save(p, []string{"due", ""}, f.Format, f.Stamp, false)
	if err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(p)
	eq(t, string(got), "due\r\n")
	os.WriteFile(p, []byte("altro programma"), 0o644)
	if _, err = Save(p, f.Lines, f.Format, st, false); !errors.Is(err, ErrConflict) {
		t.Fatal(err)
	}
	got, _ = os.ReadFile(p)
	eq(t, string(got), "altro programma")
	os.Remove(p)
	if _, err = Save(p, f.Lines, f.Format, st, false); !errors.Is(err, ErrConflict) {
		t.Fatal("file eliminato:", err)
	}
	if _, err = Save(p, f.Lines, f.Format, st, true); err != nil {
		t.Fatal(err)
	}
	if e, _ := os.ReadDir(filepath.Dir(p)); len(e) != 1 {
		t.Fatal("file temporanei rimasti")
	}
}

func randText(r *rand.Rand, n int) string {
	al := []string{"a", "b", "a", " ", "\n", "\t", "è", "👍🏽", "e\u0301", "_"}
	var sb strings.Builder
	for range r.Intn(n) {
		sb.WriteString(al[r.Intn(len(al))])
	}
	return sb.String()
}

func check(t *testing.T, b *Buffer) {
	t.Helper()
	for i, s := range b.sels {
		for _, p := range []Pos{s.Anchor, s.Head} {
			if p != b.clamp(p) {
				t.Fatalf("posizione non valida %v", p)
			}
		}
		if i > 0 {
			_, pe := b.sels[i-1].Range()
			st, _ := s.Range()
			if st.Before(pe) {
				t.Fatalf("selezioni sovrapposte %v", b.sels)
			}
		}
	}
}

// Dopo modifiche casuali, annullare tutto restituisce il testo iniziale e
// ripetere tutto quello finale.
func FuzzUndo(f *testing.F) {
	for i := range int64(300) {
		f.Add(i)
	}
	f.Fuzz(func(t *testing.T, seed int64) {
		r := rand.New(rand.NewSource(seed))
		start := randText(r, 80)
		b := FromString(start)
		pos := func() Pos {
			l := r.Intn(len(b.lines))
			return Pos{l, r.Intn(len(b.lines[l]) + 1)}
		}
		for range 60 {
			switch r.Intn(17) {
			case 0, 1:
				b.Type(string("ab c"[r.Intn(4)]))
			case 2:
				b.Newline()
			case 3:
				b.Backspace()
			case 4:
				b.Delete()
			case 5:
				b.DeleteWord()
			case 6:
				b.Select(pos(), pos())
			case 7:
				b.AddCursor(pos())
			case 8:
				b.AddNext()
			case 9:
				b.SelectAllMatches()
			case 10:
				b.Paste(b.Copy())
			case 11:
				b.Cut()
			case 12:
				b.Tab("  ")
			case 13:
				b.Outdent("  ")
			case 14:
				b.Move(Motion(r.Intn(8)), r.Intn(2) == 0)
			case 15:
				b.MoveLines(r.Intn(5)-2, r.Intn(2) == 0)
			case 16:
				want := randText(r, 80)
				b.Reload(strings.Split(want, "\n"))
				eq(t, b.String(), want)
			}
			check(t, b)
			if len(b.String()) > 20000 {
				break
			}
		}
		end := b.String()
		for b.Undo() {
			check(t, b)
		}
		eq(t, b.String(), start)
		for b.Redo() {
			check(t, b)
		}
		eq(t, b.String(), end)
	})
}
