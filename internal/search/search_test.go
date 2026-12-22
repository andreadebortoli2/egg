package search

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
)

func TestRipgrep(t *testing.T) {
	if _, err := exec.LookPath("rg"); err != nil {
		t.Skip("rg non installato")
	}
	dir := t.TempDir()
	w := func(name, text string) {
		p := filepath.Join(dir, name)
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if f, err := Files(context.Background(), dir); err != nil || len(f) != 0 {
		t.Fatal("cartella vuota:", f, err)
	}
	w(".git/config", "a.b(")
	w("è/uno due.txt", "x\r\nPerché a.b( qui\r\n")
	w(".nascosto", "niente")
	files, err := Files(context.Background(), dir)
	if err != nil || !slices.Equal(files, []string{".nascosto", "è/uno due.txt"}) {
		t.Fatal(files, err)
	}
	hits, err := Text(context.Background(), dir, "A.b(")
	if err != nil || len(hits) != 0 {
		t.Fatal(hits, err)
	}
	hits, err = Text(context.Background(), dir, "a.b(")
	want := Hit{"è/uno due.txt", 1, 8, 12, "Perché a.b( qui"}
	if err != nil || len(hits) != 1 || hits[0] != want {
		t.Fatalf("%+v %v", hits, err)
	}
	if h, err := Text(context.Background(), dir, "-x"); err != nil || len(h) != 0 {
		t.Fatal(h, err)
	}
}
