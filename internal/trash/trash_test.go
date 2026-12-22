package trash

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRemove(t *testing.T) {
	p := filepath.Join(t.TempDir(), "egg prova è.txt")
	if err := os.WriteFile(p, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Remove(p); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(p); !os.IsNotExist(err) {
		t.Fatal("il file esiste ancora")
	}
}
