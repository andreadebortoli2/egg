//go:build !windows && !darwin

package trash

import (
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/andreadebortoli2/egg/internal/lang"
)

// Remove sposta un file o una cartella nel cestino, secondo la specifica di
// freedesktop: quello dell'utente, oppure quello del disco in cui sta il file.
func Remove(path string) error {
	path, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	if _, err := os.Lstat(path); err != nil {
		return err
	}
	data := os.Getenv("XDG_DATA_HOME")
	if !filepath.IsAbs(data) {
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		data = filepath.Join(home, ".local", "share")
	}
	err = move(path, filepath.Join(data, "Trash"), path)
	if errors.Is(err, syscall.EXDEV) { // un altro disco
		top := mountPoint(path)
		rel, e := filepath.Rel(top, path)
		if e != nil {
			return e
		}
		err = move(path, filepath.Join(top, fmt.Sprintf(".Trash-%d", os.Getuid())), rel)
	}
	if err != nil {
		return fmt.Errorf(lang.T("impossibile spostare nel cestino: %w"), err)
	}
	return nil
}

// move sposta path nel cestino dir; origin è il percorso da ricordare.
func move(path, dir, origin string) error {
	files, info := filepath.Join(dir, "files"), filepath.Join(dir, "info")
	for _, d := range []string{files, info} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			return err
		}
	}
	// un collegamento al posto del cestino porterebbe i file altrove
	if i, err := os.Lstat(dir); err != nil || !i.IsDir() {
		return errors.Join(err, fs.ErrInvalid)
	}
	base := filepath.Base(path)
	text := "[Trash Info]\nPath=" + (&url.URL{Path: origin}).EscapedPath() + "\nDeletionDate=" + time.Now().Format("2006-01-02T15:04:05") + "\n"
	for n := 1; n < 10000; n++ {
		name := base
		if n > 1 {
			ext := filepath.Ext(base)
			name = fmt.Sprintf("%s.%d%s", strings.TrimSuffix(base, ext), n, ext)
		}
		// chi crea il file .trashinfo si prende il nome
		note := filepath.Join(info, name+".trashinfo")
		f, err := os.OpenFile(note, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if errors.Is(err, fs.ErrExist) {
			continue
		}
		if err != nil {
			return err
		}
		_, err = f.WriteString(text)
		err = errors.Join(err, f.Close())
		to := filepath.Join(files, name)
		if err == nil {
			if _, e := os.Lstat(to); e == nil { // un file rimasto senza la sua nota
				os.Remove(note)
				continue
			}
			err = os.Rename(path, to)
		}
		if err != nil {
			os.Remove(note)
		}
		return err
	}
	return fs.ErrExist
}

// mountPoint è la cartella più alta sullo stesso disco del file.
func mountPoint(path string) string {
	dev := func(p string) (uint64, bool) {
		i, err := os.Lstat(p)
		if err != nil {
			return 0, false
		}
		s, ok := i.Sys().(*syscall.Stat_t)
		if !ok {
			return 0, false
		}
		return uint64(s.Dev), true
	}
	dir := filepath.Dir(path)
	own, _ := dev(dir)
	for {
		up := filepath.Dir(dir)
		if d, ok := dev(up); up == dir || !ok || d != own {
			return dir
		}
		dir = up
	}
}
