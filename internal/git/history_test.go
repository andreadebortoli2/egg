package git

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCronologia(t *testing.T) {
	r, _ := newRepo(t)
	// a parità di secondo git può scambiare l'ordine: ogni commit ha la sua ora
	minute := 0
	at := func() {
		minute++
		t.Setenv("GIT_COMMITTER_DATE", fmt.Sprintf("2026-01-01T10:%02d:00", minute))
	}
	if l, err := r.Log("", 10); err != nil || len(l) != 0 {
		t.Fatal(l, err)
	}
	write(t, r.Root, "a b.txt", "uno\ndue\ntre\nquattro\n")
	write(t, r.Root, "è.txt", "x\n")
	sh(t, r.Root, "add", ".")
	at()
	sh(t, r.Root, "commit", "-q", "-m", "primo\n\ncorpo è\nlungo")
	sh(t, r.Root, "mv", "a b.txt", "nuovo.txt")
	at()
	sh(t, r.Root, "commit", "-q", "-m", "rinomina")
	sh(t, r.Root, "switch", "-q", "-c", "altro")
	write(t, r.Root, "è.txt", "y\n")
	at()
	sh(t, r.Root, "commit", "-q", "-a", "-m", "accento")
	sh(t, r.Root, "switch", "-q", "main")
	at()
	sh(t, r.Root, "merge", "-q", "--no-ff", "-m", "unione", "altro")

	l, err := r.Log("", 10)
	must(t, err)
	if len(l) != 4 || l[0].Subject != "unione" || l[0].Author != "Test" || l[0].Date.IsZero() {
		t.Fatalf("%+v", l)
	}
	if l, _ := r.Log("", 2); len(l) != 2 {
		t.Fatal(len(l))
	}
	l, err = r.Log("nuovo.txt", 10)
	must(t, err)
	if len(l) != 2 || l[1].Subject != "primo" {
		t.Fatalf("%+v", l)
	}
	all, _ := r.Log("", 10)
	d, err := r.Show(all[0].Hash) // il merge porta la modifica del branch
	must(t, err)
	if d.Diff.Added != 1 || d.Diff.Removed != 1 || d.Diff.Lines[0].Kind != FileHead || d.Diff.Lines[0].Text != "è.txt" {
		t.Fatalf("%+v", d)
	}
	d, err = r.Show(all[3].Hash)
	must(t, err)
	if d.Message != "primo\n\ncorpo è\nlungo" || d.Diff.Added != 5 {
		t.Fatalf("%+v", d)
	}
	d, _ = r.Show(all[2].Hash)
	if d.Diff.Lines[0].Text != "a b.txt → nuovo.txt" {
		t.Fatalf("%+v", d.Diff.Lines)
	}
}

func TestAnnullaModifiche(t *testing.T) {
	r, _ := newRepo(t)
	for _, n := range []string{"mod", "tolto", "vecchio", "stage"} {
		write(t, r.Root, n, strings.Repeat(n+"\n", 5))
	}
	sh(t, r.Root, "add", ".")
	sh(t, r.Root, "commit", "-q", "-m", "x")
	write(t, r.Root, "mod", "altro\n")
	write(t, r.Root, "stage", "a\n")
	sh(t, r.Root, "add", "stage")
	write(t, r.Root, "stage", "b\n")
	must(t, os.Remove(filepath.Join(r.Root, "tolto")))
	sh(t, r.Root, "mv", "vecchio", "rinominato")
	write(t, r.Root, "aggiunto", "n\n")
	sh(t, r.Root, "add", "aggiunto")
	write(t, r.Root, "[nuovo]", "n\n")

	var removed []string
	remove := func(p string) error { removed = append(removed, filepath.Base(p)); return os.Remove(p) }
	s, err := r.Status()
	must(t, err)
	if len(s.Files) != 6 || s.Head == "" {
		t.Fatalf("%+v", s)
	}
	for _, f := range s.Files {
		must(t, r.Discard(f, remove))
	}
	s2, _ := r.Status()
	if len(s2.Files) != 0 || len(removed) != 3 {
		t.Fatalf("%+v %v", s2.Files, removed)
	}
	if err := r.Discard(s.Files[0], remove); err == nil {
		t.Fatal("doveva dire che non ci sono modifiche")
	}
}

func TestStash(t *testing.T) {
	r, _ := newRepo(t)
	write(t, r.Root, "a", "1\n")
	sh(t, r.Root, "add", ".")
	sh(t, r.Root, "commit", "-q", "-m", "x")
	if _, err := r.StashPush(""); err == nil {
		t.Fatal("niente da mettere da parte")
	}
	write(t, r.Root, "a", "2\n")
	write(t, r.Root, "nuovo", "n\n")
	_, err := r.StashPush("-lavoro a metà")
	must(t, err)
	if s, _ := r.Status(); len(s.Files) != 0 {
		t.Fatalf("%+v", s.Files)
	}
	l, err := r.Stashes()
	must(t, err)
	if len(l) != 1 || !strings.Contains(l[0].Message, "lavoro a metà") {
		t.Fatalf("%+v", l)
	}
	old := l[0]
	write(t, r.Root, "a", "3\n")
	_, err = r.StashPush("")
	must(t, err)
	if _, err := r.StashPop(old); err == nil { // ora è un altro lo stash 0
		t.Fatal("elenco cambiato")
	}
	l, _ = r.Stashes()
	_, err = r.StashPop(l[1])
	must(t, err)
	if s, _ := r.Status(); len(s.Files) != 2 {
		t.Fatalf("%+v", s.Files)
	}
	sh(t, r.Root, "add", ".")
	sh(t, r.Root, "commit", "-q", "-m", "y")
	l, _ = r.Stashes()
	if _, err := r.StashPop(l[0]); err == nil || !strings.Contains(err.Error(), "CONFLICT") {
		t.Fatal(err)
	}
	if l, _ := r.Stashes(); len(l) != 1 {
		t.Fatal("lo stash in conflitto va conservato")
	}
}
