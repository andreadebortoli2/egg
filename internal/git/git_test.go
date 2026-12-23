package git

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func sh(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return string(out)
}

func write(t *testing.T, dir, name, text string) {
	t.Helper()
	p := filepath.Join(dir, name)
	must(t, os.MkdirAll(filepath.Dir(p), 0o755))
	must(t, os.WriteFile(p, []byte(text), 0o644))
}

var tmp string // cartella comune a tutti i test

// TestMain isola i test dalla configurazione git dell'utente.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "egg-git")
	if err != nil {
		panic(err)
	}
	tmp = dir
	cfg := filepath.Join(dir, "gitconfig")
	os.WriteFile(cfg, []byte("[user]\nname=Test\nemail=test@example.com\n[init]\ndefaultBranch=main\n[core]\nautocrlf=false\n"), 0o644)
	os.Setenv("GIT_CONFIG_GLOBAL", cfg)
	os.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

func newRepo(t *testing.T) (*Repo, string) {
	t.Helper()
	base := filepath.Join(t.TempDir(), "città e spazi")
	remote, work := filepath.Join(base, "remoto.git"), filepath.Join(base, "lavoro")
	must(t, os.MkdirAll(work, 0o755))
	sh(t, base, "init", "-q", "--bare", remote)
	sh(t, work, "init", "-q")
	sh(t, work, "remote", "add", "origin", "../remoto.git")
	r := Open(work)
	if r == nil {
		t.Fatal("repo non trovata")
	}
	return r, remote
}

func find(t *testing.T, r *Repo, path string) File {
	t.Helper()
	s, err := r.Status()
	must(t, err)
	for _, f := range s.Files {
		if f.Path == path {
			return f
		}
	}
	t.Fatalf("%s non è in %+v", path, s.Files)
	return File{}
}

const name = "sotto cartella/perché [1].txt"

// template è la cartella di una repo già inviata, da copiare: avviare git è
// la parte lenta dei test.
var template string

// pushed restituisce una repo con un commit già inviato al remoto.
func pushed(t *testing.T) (*Repo, string) {
	t.Helper()
	if template == "" {
		r, remote := newRepo(t)
		write(t, r.Root, name, "uno\ndue\n")
		must(t, r.StageAll())
		_, err := r.Commit("primo: è ok\n\ncorpo")
		must(t, err)
		_, err = r.Push()
		must(t, err)
		template, err = os.MkdirTemp(tmp, "modello")
		must(t, err)
		must(t, os.CopyFS(template, os.DirFS(filepath.Dir(remote))))
	}
	base := filepath.Join(t.TempDir(), "città e spazi")
	must(t, os.CopyFS(base, os.DirFS(template)))
	return &Repo{filepath.Join(base, "lavoro")}, filepath.Join(base, "remoto.git")
}

func TestSenzaCommit(t *testing.T) {
	r, _ := newRepo(t)
	write(t, r.Root, name, "uno\ndue\n")

	// repo senza commit: file nuovo, poi in stage
	d, err := r.Diff(find(t, r, name))
	must(t, err)
	if d.Added != 2 || d.Lines[len(d.Lines)-1].New != 2 {
		t.Fatalf("%+v", d)
	}
	must(t, r.Stage(find(t, r, name)))
	f := find(t, r, name)
	if !f.Staged() || f.Letter() != 'A' {
		t.Fatalf("%+v", f)
	}
	d, err = r.Diff(f)
	must(t, err)
	if d.Added != 2 {
		t.Fatalf("%+v", d)
	}
	must(t, r.Unstage(f))
	if !find(t, r, name).Untracked() {
		t.Fatal("unstage")
	}
}

func TestPushEDiff(t *testing.T) {
	r, _ := pushed(t)
	s, _ := r.Status()
	if s.Branch != "main" || s.Upstream != "origin/main" || len(s.Files) != 0 {
		t.Fatalf("%+v", s)
	}

	// righe che sembrano intestazioni di diff
	write(t, r.Root, name, "uno\n-- x\n++ y\n")
	d, err := r.Diff(find(t, r, name))
	must(t, err)
	if d.Added != 2 || d.Removed != 1 {
		t.Fatalf("%+v", d)
	}
	sh(t, r.Root, "checkout", "-q", "--", ".")

	// rinomina
	sh(t, r.Root, "mv", name, "nuovo.txt")
	f := find(t, r, "nuovo.txt")
	if f.Orig != name {
		t.Fatalf("%+v", f)
	}
	must(t, r.Unstage(f))
	if !find(t, r, "nuovo.txt").Untracked() {
		t.Fatal("unstage di una rinomina")
	}
}

// Un branch non unito non si cancella: -d deve fallire.
func TestDeleteBranch(t *testing.T) {
	r, _ := pushed(t)
	sh(t, r.Root, "switch", "-q", "-c", "feat/x")
	write(t, r.Root, "b.txt", "b")
	must(t, r.StageAll())
	_, err := r.Commit("b")
	must(t, err)
	_, err = r.Checkout(Branch{Name: "main"})
	must(t, err)
	if _, err = r.DeleteBranch("feat/x"); err == nil {
		t.Fatal("doveva rifiutare")
	}
	sh(t, r.Root, "merge", "-q", "feat/x")
	_, err = r.DeleteBranch("feat/x")
	must(t, err)

}

func TestRemoto(t *testing.T) {
	r, remote := pushed(t)
	other := filepath.Join(filepath.Dir(remote), "altro")
	sh(t, filepath.Dir(remote), "clone", "-q", remote, other)
	sh(t, other, "switch", "-q", "-c", "feat/y")
	write(t, other, "y.txt", "y")
	sh(t, other, "add", "-A")
	sh(t, other, "commit", "-q", "-m", "y")
	sh(t, other, "push", "-q", "-u", "origin", "feat/y")
	_, err := r.FetchPrune()
	must(t, err)
	_, err = r.Checkout(Branch{Name: "origin/feat/y", Remote: true})
	must(t, err)
	write(t, other, "y.txt", "y2")
	sh(t, other, "commit", "-qam", "y2")
	sh(t, other, "push", "-q")
	_, err = r.Pull()
	must(t, err)
	if b, _ := os.ReadFile(filepath.Join(r.Root, "y.txt")); string(b) != "y2" {
		t.Fatalf("pull: %q", b)
	}
	sh(t, other, "push", "-q", "origin", "--delete", "feat/y")
	_, err = r.FetchPrune()
	must(t, err)
	bs, err := r.Branches()
	must(t, err)
	for _, b := range bs {
		if b.Name == "origin/feat/y" {
			t.Fatal("prune")
		}
		if b.Name == "feat/y" && (!b.Current || b.Track != "[gone]") {
			t.Fatalf("%+v", b)
		}
	}

}

// Un checkout che perderebbe modifiche viene rifiutato e il file resta.
func TestCheckoutRifiutato(t *testing.T) {
	r, _ := pushed(t)
	sh(t, r.Root, "switch", "-q", "-c", "feat/y")
	write(t, r.Root, "y.txt", "y")
	must(t, r.StageAll())
	_, err := r.Commit("y")
	must(t, err)
	write(t, r.Root, "y.txt", "locale")
	if out, err := r.Checkout(Branch{Name: "main"}); err == nil || !strings.Contains(err.Error(), "y.txt") {
		t.Fatalf("%q %v", out, err)
	}
	if b, _ := os.ReadFile(filepath.Join(r.Root, "y.txt")); string(b) != "locale" {
		t.Fatal("modifica persa")
	}
}

func TestSottocartella(t *testing.T) {
	r, _ := newRepo(t)
	sub := filepath.Join(r.Root, "a", "b")
	must(t, os.MkdirAll(sub, 0o755))
	if got := Open(sub); got == nil || got.Root != r.Root {
		t.Fatalf("%v, voglio %s", got, r.Root)
	}
	if Open(t.TempDir()) != nil {
		t.Fatal("non è una repo")
	}
}

// Main e il branch attuale sono andati avanti entrambi.
func TestPullDaAltroBranch(t *testing.T) {
	r, remote := pushed(t)
	other := filepath.Join(filepath.Dir(remote), "altro")
	sh(t, filepath.Dir(remote), "clone", "-q", remote, other)
	sh(t, r.Root, "switch", "-q", "-c", "feat/z")
	write(t, r.Root, "z.txt", "z")
	must(t, r.StageAll())
	_, err := r.Commit("z")
	must(t, err)
	write(t, other, "m.txt", "m")
	sh(t, other, "add", "-A")
	sh(t, other, "commit", "-q", "-m", "m")
	sh(t, other, "push", "-q")

	_, err = r.PullFrom("main")
	must(t, err)
	for _, f := range []string{"z.txt", "m.txt"} {
		if _, err := os.Stat(filepath.Join(r.Root, f)); err != nil {
			t.Fatal(err)
		}
	}
	if st, _ := r.Status(); st.Branch != "feat/z" || len(st.Files) != 0 {
		t.Fatalf("%+v", st)
	}

	write(t, other, "z.txt", "diverso")
	sh(t, other, "add", "-A")
	sh(t, other, "commit", "-q", "-m", "z2")
	sh(t, other, "push", "-q")
	if _, err = r.PullFrom("main"); err == nil || !strings.Contains(err.Error(), "CONFLICT") {
		t.Fatal(err)
	}
	if f := find(t, r, "z.txt"); f.Letter() != 'U' {
		t.Fatalf("%+v", f)
	}
	for _, n := range []string{"--upload-pack=x", "+main", "main:altro", "non-esiste"} {
		if _, err := r.PullFrom(n); err == nil {
			t.Fatal(n)
		}
	}
}

func TestIgnorati(t *testing.T) {
	r, _ := newRepo(t)
	dir := r.Root
	write(t, dir, ".gitignore", "*.log\n.env\ncache/\n")
	write(t, dir, "tenuto.log", "x")
	sh(t, dir, "add", "-f", "tenuto.log")
	write(t, dir, "è uno.log", "x")
	write(t, dir, "cache/a", "x")
	got, err := Ignored(r.Root, []string{".gitignore", ".env", "tenuto.log", "è uno.log", "cache", "cache/a"})
	must(t, err)
	for p, want := range map[string]bool{".gitignore": false, ".env": true, "tenuto.log": false, "è uno.log": true, "cache": true, "cache/a": true} {
		if got[p] != want {
			t.Error(p, got[p])
		}
	}
	if got, err := Ignored(r.Root, []string{".gitignore"}); err != nil || len(got) != 0 {
		t.Error(got, err)
	}
	if _, err := Ignored(t.TempDir(), []string{"a"}); err == nil {
		t.Error("fuori da una repo manca l'errore")
	}
}
