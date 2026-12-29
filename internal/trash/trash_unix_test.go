//go:build !windows && !darwin

package trash

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCestinoLinux(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_DATA_HOME", filepath.Join(dir, "dati"))
	bin := filepath.Join(dir, "dati", "Trash")
	p := filepath.Join(dir, "a b%è.txt")
	for _, text := range []string{"uno", "due"} { // lo stesso nome due volte
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := Remove(p); err != nil {
			t.Fatal(err)
		}
	}
	for name, want := range map[string]string{"a b%è.txt": "uno", "a b%è.2.txt": "due"} {
		if b, err := os.ReadFile(filepath.Join(bin, "files", name)); err != nil || string(b) != want {
			t.Fatal(name, string(b), err)
		}
		b, err := os.ReadFile(filepath.Join(bin, "info", name+".trashinfo"))
		if err != nil || !strings.HasPrefix(string(b), "[Trash Info]\nPath="+dir+"/a%20b%25%C3%A8.txt\nDeletionDate=") {
			t.Fatal(string(b), err)
		}
	}
	// di un collegamento si sposta il collegamento, non ciò a cui punta
	link := filepath.Join(dir, "link")
	if err := os.Symlink(bin, link); err != nil {
		t.Fatal(err)
	}
	if err := Remove(link); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(bin); err != nil {
		t.Fatal(err)
	}
	if err := Remove(p); err == nil {
		t.Fatal("manca l'errore per un file che non c'è")
	}
}

// Su GitHub /dev/shm è un altro disco: il file va nel cestino di quel disco.
func TestAltroDisco(t *testing.T) {
	dir, err := os.MkdirTemp("/dev/shm", "egg")
	if err != nil {
		t.Skip(err)
	}
	defer os.RemoveAll(dir)
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	p := filepath.Join(dir, "x.txt")
	if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if mountPoint(p) == mountPoint(os.Getenv("XDG_DATA_HOME")) {
		t.Skip("è lo stesso disco")
	}
	if err := Remove(p); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(p); !os.IsNotExist(err) {
		t.Fatal("il file c'è ancora")
	}
}
