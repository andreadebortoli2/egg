package search

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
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
	hits, err := Text(context.Background(), dir, "A.b(", Options{Case: true})
	if err != nil || len(hits) != 0 {
		t.Fatal(hits, err)
	}
	hits, err = Text(context.Background(), dir, "A.b(", Options{})
	want := Hit{"è/uno due.txt", 1, 8, 12, "Perché a.b( qui", [][2]int{{8, 12}}}
	if err != nil || len(hits) != 1 || !reflect.DeepEqual(hits[0], want) {
		t.Fatalf("%+v %v", hits, err)
	}
	if h, err := Text(context.Background(), dir, "-x", Options{}); err != nil || len(h) != 0 {
		t.Fatal(h, err)
	}
	w("parole.txt", "città cittàdina Città\n")
	for _, c := range []struct {
		opt  Options
		want [][2]int
	}{
		{Options{}, [][2]int{{0, 6}, {7, 13}, {18, 24}}},
		{Options{Case: true}, [][2]int{{0, 6}, {7, 13}}},
		{Options{Word: true}, [][2]int{{0, 6}, {18, 24}}},
		{Options{Case: true, Word: true}, [][2]int{{0, 6}}},
	} {
		h, err := Text(context.Background(), dir, "città", c.opt)
		if err != nil || len(h) != 1 || !reflect.DeepEqual(h[0].Matches, c.want) {
			t.Fatalf("%+v: %+v %v", c.opt, h, err)
		}
	}
}

func TestFileIgnorati(t *testing.T) {
	for _, c := range []string{"rg", "git"} {
		if _, err := exec.LookPath(c); err != nil {
			t.Skip(c, "non installato")
		}
	}
	dir := t.TempDir()
	if out, err := exec.Command("git", "init", "-q", dir).CombinedOutput(); err != nil {
		t.Fatal(string(out))
	}
	for name, text := range map[string]string{
		".gitignore": ".env\nnode_modules/\n/storage/*\n", ".env": "x", ".env.example": "x", "main.go": "x",
		"node_modules/a/index.js": "x", "node_modules/a/.env": "x", "api/.env": "x", "api/main.go": "x",
		"solo/.env": "x", "è/.env": "x", "è/b.txt": "x", "storage/log/a.log": "x",
	} {
		p := filepath.Join(dir, name)
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte(text), 0o644)
	}
	got, err := Files(context.Background(), dir)
	want := []string{".env.example", ".gitignore", "api/main.go", "main.go", "è/b.txt", ".env", "api/.env", "solo/.env", "è/.env"}
	if err != nil || !slices.Equal(got, want) {
		t.Fatalf("%q %v", got, err)
	}
	// da una sottocartella i percorsi sono relativi a quella
	got, err = Files(context.Background(), filepath.Join(dir, "api"))
	if err != nil || !slices.Equal(got, []string{"main.go", ".env"}) {
		t.Fatalf("%q %v", got, err)
	}
}
