package git

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/andreadebortoli2/egg/internal/lang"
)

type Commit struct {
	Hash, Short, Author, Subject string
	Date                         time.Time
}

func unix(s string) time.Time {
	n, _ := strconv.ParseInt(s, 10, 64)
	return time.Unix(n, 0)
}

func (r *Repo) hasHead() bool {
	_, err := r.git("rev-parse", "--verify", "-q", "HEAD")
	return err == nil
}

// Log elenca al massimo n commit del branch attuale, dal più recente. Con path
// (relativo a Root) solo quelli che lo riguardano, seguendo i cambi di nome.
func (r *Repo) Log(path string, n int) ([]Commit, error) {
	if !r.hasHead() {
		return nil, nil
	}
	args := []string{"--literal-pathspecs", "log", "--no-show-signature", "-n", strconv.Itoa(n), "--format=%H%x00%h%x00%an%x00%at%x00%s"}
	if path != "" {
		if info, err := os.Stat(filepath.Join(r.Root, filepath.FromSlash(path))); err != nil || !info.IsDir() {
			args = append(args, "--follow")
		}
		args = append(args, "--", path)
	}
	out, err := r.git(args...)
	if err != nil {
		return nil, err
	}
	var list []Commit
	for line := range strings.SplitSeq(out, "\n") {
		if p := strings.SplitN(line, "\x00", 5); len(p) == 5 {
			list = append(list, Commit{p[0], p[1], p[2], p[4], unix(p[3])})
		}
	}
	return list, nil
}

// Detail è un commit con il messaggio intero e le sue modifiche.
type Detail struct {
	Commit
	Message string
	Diff    Diff
}

// Show legge un commit; di un merge mostra cosa ha portato nel branch.
func (r *Repo) Show(hash string) (Detail, error) {
	out, err := r.git("show", "--no-show-signature", "--no-ext-diff", "-M", "-m", "--first-parent", "--src-prefix=a/", "--dst-prefix=b/",
		"--format=%H%x00%h%x00%an%x00%at%x00%s%x00%B%x00", hash, "--")
	if err != nil {
		return Detail{}, err
	}
	p := strings.SplitN(out, "\x00", 7)
	if len(p) != 7 {
		return Detail{}, errors.New(lang.T("commit non leggibile: ") + hash)
	}
	return Detail{Commit{p[0], p[1], p[2], p[4], unix(p[3])}, strings.TrimSpace(p[5]), parseDiffs(strings.TrimLeft(p[6], "\n"), true)}, nil
}

// headName ricava il nome del file da una riga "diff --git a/x b/x".
func headName(line string) string {
	s := strings.TrimPrefix(line, "diff --git ")
	if n := len(s) / 2; len(s)%2 == 1 && strings.HasPrefix(s, "a/") && strings.HasPrefix(s[n:], " b/") && s[2:n] == s[n+3:] {
		return s[2:n]
	}
	if a, b, ok := strings.Cut(s, " b/"); ok && strings.HasPrefix(a, "a/") {
		return a[2:] + " → " + b
	}
	return s
}

// ---- annullare le modifiche ----

// New dice se il file non esiste nell'ultimo commit.
func (f File) New() bool { return f.Untracked() || f.Index == 'A' || f.Index == 'C' || f.Index == 'R' }

// Discard riporta un file all'ultimo commit. Uno nuovo si affida a remove;
// uno rinominato torna al vecchio nome.
func (r *Repo) Discard(f File, remove func(path string) error) error {
	// lo stato può essere cambiato da quando si è chiesta la conferma
	s, err := r.Status()
	if err != nil {
		return err
	}
	now := File{}
	for _, x := range s.Files {
		if x.Path == f.Path {
			now = x
		}
	}
	switch {
	case now.Path == "":
		return errors.New(f.Path + lang.T(" non ha più modifiche"))
	case now.Index == 'U':
		return errors.New(f.Path + lang.T(" è in conflitto: scegli cosa tenere, poi stage e commit"))
	case now.New() != f.New() || now.Orig != f.Orig:
		return errors.New(f.Path + lang.T(" è cambiato nel frattempo: riprova"))
	}
	if !now.New() {
		return r.restore(now.Path)
	}
	if !now.Untracked() {
		if err := r.Unstage(now); err != nil {
			return err
		}
	}
	if now.Index == 'R' {
		if err := r.restore(now.Orig); err != nil {
			return err
		}
	}
	full := filepath.Join(r.Root, filepath.FromSlash(now.Path))
	if _, err := os.Lstat(full); err != nil {
		return nil
	}
	return remove(full)
}

func (r *Repo) restore(path string) error {
	_, err := r.git("--literal-pathspecs", "restore", "--source=HEAD", "--staged", "--worktree", "--", path)
	return err
}

// ---- stash ----

type Stash struct {
	Hash, Message string
	Date          time.Time
	index         int
}

func (r *Repo) Stashes() ([]Stash, error) {
	out, err := r.git("stash", "list", "--format=%H%x00%at%x00%gs")
	if err != nil {
		return nil, err
	}
	var list []Stash
	for line := range strings.SplitSeq(out, "\n") {
		if p := strings.SplitN(line, "\x00", 3); len(p) == 3 {
			list = append(list, Stash{p[0], p[2], unix(p[1]), len(list)})
		}
	}
	return list, nil
}

// StashPush mette da parte tutte le modifiche, compresi i file nuovi.
func (r *Repo) StashPush(msg string) (string, error) {
	s, err := r.Status()
	if err != nil {
		return "", err
	}
	if len(s.Files) == 0 {
		return "", lang.Error("non ci sono modifiche da mettere da parte")
	}
	if !r.hasHead() {
		return "", lang.Error("serve almeno un commit")
	}
	args := []string{"stash", "push", "--include-untracked"}
	if msg != "" {
		args = append(args, "-m", msg)
	}
	return r.remote(args...)
}

// StashPop riprende uno stash e lo toglie dall'elenco. Se ci sono conflitti
// git lo conserva.
func (r *Repo) StashPop(s Stash) (string, error) {
	ref := "stash@{" + strconv.Itoa(s.index) + "}"
	if now, err := r.git("rev-parse", ref); err != nil || strings.TrimSpace(now) != s.Hash {
		return "", lang.Error("l'elenco degli stash è cambiato: riprova")
	}
	return r.remote("stash", "pop", ref)
}
