// Package git esegue git da riga di comando e ne interpreta l'output.
package git

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/andreadebortoli2/egg/internal/lang"
)

// Repo è una repository; Root è la cartella principale del working tree.
type Repo struct{ Root string }

func command(ctx context.Context, dir string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, "git", append([]string{"-c", "core.quotepath=off", "-c", "color.ui=false"}, args...)...)
	cmd.Dir = dir
	cmd.WaitDelay = 2 * time.Second
	cmd.Env = append(os.Environ(),
		"GIT_TERMINAL_PROMPT=0", // niente richieste di password nel terminale
		"GIT_OPTIONAL_LOCKS=0",
		"GIT_MERGE_AUTOEDIT=no",
		"GIT_EDITOR=true",
		"GIT_PAGER=cat",
	)
	return cmd
}

func run(ctx context.Context, dir, stdin string, args ...string) (string, error) {
	cmd := command(ctx, dir, args...)
	cmd.Stdin = strings.NewReader(stdin)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()
	if ctx.Err() != nil {
		return out.String(), lang.Error("git: tempo scaduto")
	}
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		msg := strings.TrimSpace(errb.String() + "\n" + out.String())
		if msg == "" {
			msg = err.Error()
		}
		return out.String(), errors.New(msg)
	}
	return out.String(), err
}

func (r *Repo) git(args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	return run(ctx, r.Root, "", args...)
}

// remote esegue un'operazione di rete e restituisce tutto l'output.
func (r *Repo) remote(args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	cmd := command(ctx, r.Root, args...)
	if os.Getenv("GIT_SSH_COMMAND") == "" && os.Getenv("GIT_SSH") == "" {
		if s, _ := r.git("config", "core.sshCommand"); strings.TrimSpace(s) == "" {
			// ssh chiederebbe la passphrase scrivendo sopra l'editor
			cmd.Env = append(cmd.Env, "GIT_SSH_COMMAND=ssh -o BatchMode=yes")
		}
	}
	out, err := cmd.CombinedOutput()
	text := strings.TrimSpace(string(out))
	if ctx.Err() != nil {
		return text, lang.Error("git: tempo scaduto")
	}
	var ee *exec.ExitError
	if errors.As(err, &ee) && text != "" {
		err = errors.New(text)
	}
	return text, err
}

// Open trova la repository che contiene dir; nil se non ce n'è una.
func Open(dir string) *Repo {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	out, err := run(ctx, dir, "", "rev-parse", "--is-inside-work-tree", "--show-cdup")
	inside, cdup, _ := strings.Cut(strings.ReplaceAll(out, "\r", ""), "\n")
	if err != nil || inside != "true" {
		return nil
	}
	// un percorso relativo evita differenze di maiuscole e collegamenti
	return &Repo{filepath.Join(dir, filepath.FromSlash(strings.TrimSpace(cdup)))}
}

// File è un file modificato. Index e Work sono le lettere di git status.
type File struct {
	Path, Orig  string // relativi a Root, con /
	Index, Work byte
}

func (f File) Untracked() bool { return f.Work == '?' }
func (f File) Staged() bool    { return f.Index != '.' && !f.Untracked() }

// Letter riassume lo stato in una lettera.
func (f File) Letter() byte {
	if f.Work != '.' {
		return f.Work
	}
	return f.Index
}

type Status struct {
	Head          string // commit attuale
	Branch        string
	Upstream      string
	Ahead, Behind int
	Files         []File
}

func (r *Repo) Status() (Status, error) {
	out, err := r.git("status", "--porcelain=v2", "--branch", "-z", "--untracked-files=all")
	if err != nil {
		return Status{}, err
	}
	return parseStatus(out), nil
}

func parseStatus(out string) Status {
	var s Status
	recs := strings.Split(out, "\x00")
	for i := 0; i < len(recs); i++ {
		rec := recs[i]
		if len(rec) < 2 {
			continue
		}
		field := func(n int) string {
			p := strings.SplitN(rec, " ", n+1)
			return p[len(p)-1]
		}
		switch rec[0] {
		case '#':
			if v, ok := strings.CutPrefix(rec, "# branch.oid "); ok {
				s.Head = v
			} else if v, ok := strings.CutPrefix(rec, "# branch.head "); ok {
				s.Branch = v
			} else if v, ok := strings.CutPrefix(rec, "# branch.upstream "); ok {
				s.Upstream = v
			} else if v, ok := strings.CutPrefix(rec, "# branch.ab "); ok {
				a, b, _ := strings.Cut(v, " ")
				s.Ahead, _ = strconv.Atoi(strings.TrimPrefix(a, "+"))
				s.Behind, _ = strconv.Atoi(strings.TrimPrefix(b, "-"))
			}
		case '1':
			s.Files = append(s.Files, File{Path: field(8), Index: rec[2], Work: rec[3]})
		case '2':
			f := File{Path: field(9), Index: rec[2], Work: rec[3]}
			if i++; i < len(recs) {
				f.Orig = recs[i]
			}
			s.Files = append(s.Files, f)
		case 'u':
			s.Files = append(s.Files, File{Path: field(10), Index: 'U', Work: 'U'})
		case '?':
			s.Files = append(s.Files, File{Path: rec[2:], Index: '?', Work: '?'})
		}
	}
	return s
}

// Ignored dice quali percorsi, relativi a dir e con /, sono ignorati. Un file
// ignorato ma già nella repo non conta.
func Ignored(dir string, paths []string) (map[string]bool, error) {
	if len(paths) == 0 {
		return nil, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	out, err := run(ctx, dir, strings.Join(paths, "\x00")+"\x00", "check-ignore", "-z", "--stdin")
	if err != nil && out == "" && err.Error() != "exit status 1" { // 1: nessuno è ignorato
		return nil, err
	}
	list := map[string]bool{}
	for p := range strings.SplitSeq(out, "\x00") {
		if p != "" {
			list[p] = true
		}
	}
	return list, nil
}

// Blob legge un file, relativo a Root e con /, com'è in un commit.
func (r *Repo) Blob(commit, path string) ([]byte, error) {
	out, err := r.git("cat-file", "blob", commit+":"+path)
	return []byte(out), err
}

// LineKind è il tipo di una riga del diff.
type LineKind byte

const (
	Context LineKind = iota
	Added
	Removed
	Hunk
	Note
	FileHead // nome di un file, nel diff di un commit
	Text     // messaggio di un commit
)

type DiffLine struct {
	Kind     LineKind
	Old, New int // numeri di riga, 0 se assenti
	Text     string
}

type Diff struct {
	Lines          []DiffLine
	Added, Removed int
}

const maxDiffLines = 50000

// Diff confronta il file nel working tree con HEAD.
func (r *Repo) Diff(f File) (Diff, error) {
	var out string
	var err error
	if f.Untracked() {
		out, err = r.git("diff", "--no-ext-diff", "--no-index", "--", "/dev/null", f.Path)
		if out != "" { // con --no-index "ci sono differenze" è un errore
			err = nil
		}
	} else {
		base := "HEAD"
		if _, e := r.git("rev-parse", "--verify", "-q", "HEAD"); e != nil {
			// nessun commit: si confronta con l'albero vuoto
			if base, err = r.git("hash-object", "-t", "tree", "--stdin"); err != nil {
				return Diff{}, err
			}
			base = strings.TrimSpace(base)
		}
		args := []string{"--literal-pathspecs", "diff", "--no-ext-diff", "-M", base, "--", f.Path}
		if f.Orig != "" {
			args = append(args, f.Orig)
		}
		out, err = r.git(args...)
	}
	if err != nil {
		return Diff{}, err
	}
	return parseDiff(out), nil
}

func parseDiff(out string) Diff { return parseDiffs(out, false) }

// parseDiffs interpreta il diff di uno o più file; heads aggiunge i loro nomi.
func parseDiffs(out string, heads bool) Diff {
	var d Diff
	var o, n, oldLeft, newLeft int
	for line := range strings.SplitSeq(strings.TrimSuffix(out, "\n"), "\n") {
		if len(d.Lines) >= maxDiffLines {
			d.Lines = append(d.Lines, DiffLine{Kind: Note, Text: lang.T("diff troncato")})
			break
		}
		line = strings.TrimSuffix(line, "\r")
		if oldLeft <= 0 && newLeft <= 0 {
			switch {
			case heads && strings.HasPrefix(line, "diff --git "):
				d.Lines = append(d.Lines, DiffLine{Kind: FileHead, Text: headName(line)})
			case strings.HasPrefix(line, "@@ "):
				o, oldLeft, n, newLeft = parseHunk(line)
				d.Lines = append(d.Lines, DiffLine{Kind: Hunk, Text: line})
			case strings.HasPrefix(line, "Binary files"):
				d.Lines = append(d.Lines, DiffLine{Kind: Note, Text: lang.T("File binario modificato")})
			case strings.HasPrefix(line, "rename "), strings.HasPrefix(line, "new file"),
				strings.HasPrefix(line, "deleted file"), strings.HasPrefix(line, "old mode"),
				strings.HasPrefix(line, "new mode"), strings.HasPrefix(line, `\ `):
				d.Lines = append(d.Lines, DiffLine{Kind: Note, Text: strings.TrimPrefix(line, `\ `)})
			}
			continue
		}
		if line == "" {
			line = " "
		}
		switch line[0] {
		case '+':
			d.Lines = append(d.Lines, DiffLine{Added, 0, n, line[1:]})
			d.Added++
			n++
			newLeft--
		case '-':
			d.Lines = append(d.Lines, DiffLine{Removed, o, 0, line[1:]})
			d.Removed++
			o++
			oldLeft--
		case '\\':
			d.Lines = append(d.Lines, DiffLine{Kind: Note, Text: line[2:]})
		default:
			d.Lines = append(d.Lines, DiffLine{Context, o, n, line[1:]})
			o++
			n++
			oldLeft--
			newLeft--
		}
	}
	return d
}

func parseHunk(s string) (o, ol, n, nl int) {
	f := strings.Fields(s)
	if len(f) < 3 {
		return
	}
	rng := func(s string) (int, int) {
		a, b, ok := strings.Cut(s[1:], ",")
		start, _ := strconv.Atoi(a)
		count := 1
		if ok {
			count, _ = strconv.Atoi(b)
		}
		return start, count
	}
	o, ol = rng(f[1])
	n, nl = rng(f[2])
	return
}

type Branch struct {
	Name     string // "main" oppure "origin/main"
	Remote   bool
	Current  bool
	Upstream string
	Track    string // es. "[ahead 1]" o "[gone]"
}

// Local è il nome locale di un branch remoto.
func (b Branch) Local() string {
	if b.Remote {
		_, n, _ := strings.Cut(b.Name, "/")
		return n
	}
	return b.Name
}

func (r *Repo) Branches() ([]Branch, error) {
	out, err := r.git("for-each-ref", "--sort=-committerdate",
		"--format=%(HEAD)%00%(refname)%00%(upstream:short)%00%(upstream:track)%00%(symref)", "refs/heads", "refs/remotes")
	if err != nil {
		return nil, err
	}
	var local, remote []Branch
	for line := range strings.SplitSeq(out, "\n") {
		p := strings.Split(strings.TrimSuffix(line, "\r"), "\x00")
		if len(p) != 5 || p[4] != "" { // salta origin/HEAD
			continue
		}
		b := Branch{Current: p[0] == "*", Upstream: p[2], Track: p[3]}
		if n, ok := strings.CutPrefix(p[1], "refs/remotes/"); ok {
			b.Name, b.Remote = n, true
			remote = append(remote, b)
		} else {
			b.Name = strings.TrimPrefix(p[1], "refs/heads/")
			local = append(local, b)
		}
	}
	return append(local, remote...), nil
}

// Checkout passa a un branch; da uno remoto crea quello locale collegato.
func (r *Repo) Checkout(b Branch) (string, error) {
	if b.Remote {
		return r.remote("switch", "--track", b.Name)
	}
	return r.remote("switch", b.Name)
}

// DeleteBranch usa sempre -d: git rifiuta i branch non uniti.
func (r *Repo) DeleteBranch(name string) (string, error) {
	return r.remote("branch", "-d", "--", name)
}

func (r *Repo) Pull() (string, error)       { return r.remote("pull") }
func (r *Repo) FetchPrune() (string, error) { return r.remote("fetch", "--prune") }

// DefaultRemote è origin, o il primo remoto se origin non c'è.
func (r *Repo) DefaultRemote() (string, error) {
	out, err := r.git("remote")
	if err != nil {
		return "", err
	}
	names := strings.Fields(out)
	if len(names) == 0 {
		return "", lang.Error("nessun remote configurato")
	}
	if slices.Contains(names, "origin") {
		return "origin", nil
	}
	return names[0], nil
}

// PullFrom unisce nel branch attuale quello indicato, preso dal remoto. Se
// l'utente non ha configurato come unire branch divergenti fa un merge.
func (r *Repo) PullFrom(branch string) (string, error) {
	if _, err := r.git("check-ref-format", "--branch", branch); err != nil {
		return "", errors.New(lang.T("nome di branch non valido: ") + branch)
	}
	remote, err := r.DefaultRemote()
	if err != nil {
		return "", err
	}
	current, _ := r.git("branch", "--show-current")
	args := []string{"pull"}
	if !r.hasConfig("pull.rebase", "pull.ff", "branch."+strings.TrimSpace(current)+".rebase") {
		args = append(args, "--no-rebase")
	}
	return r.remote(append(args, remote, branch)...)
}

func (r *Repo) hasConfig(keys ...string) bool {
	return slices.ContainsFunc(keys, func(k string) bool {
		_, err := r.git("config", "--get", k)
		return err == nil
	})
}

func (r *Repo) Push() (string, error) {
	if _, err := r.git("rev-parse", "--abbrev-ref", "@{upstream}"); err == nil {
		return r.remote("push")
	}
	name, err := r.DefaultRemote()
	if err != nil {
		return "", err
	}
	return r.remote("push", "-u", name, "HEAD")
}

func (r *Repo) paths(f File) []string {
	if f.Orig != "" {
		return []string{f.Path, f.Orig}
	}
	return []string{f.Path}
}

func (r *Repo) Stage(f File) error {
	_, err := r.git(append([]string{"--literal-pathspecs", "add", "-A", "--"}, f.Path)...)
	return err
}

func (r *Repo) StageAll() error {
	_, err := r.git("add", "-A")
	return err
}

func (r *Repo) Unstage(f File) error {
	_, err := r.git(append([]string{"--literal-pathspecs", "reset", "-q", "--"}, r.paths(f)...)...)
	return err
}

func (r *Repo) Commit(msg string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	out, err := run(ctx, r.Root, msg, "commit", "-F", "-")
	return strings.TrimSpace(out), err
}
