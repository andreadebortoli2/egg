package workspace

import (
	"cmp"
	"context"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

// Folder è una cartella che si può aprire.
type Folder struct {
	Path string
	Git  bool
}

const (
	folderDepth = 5
	maxFolders  = 5000
)

// cartelle piene di file generati o del sistema, dove nessuno lavora
var skipFolders = map[string]bool{
	"node_modules": true, "vendor": true, "dist": true, "build": true, "target": true, "__pycache__": true, "venv": true,
	"appdata": true, "library": true, "windows": true, "program files": true, "program files (x86)": true, "programdata": true,
	"perflogs": true, "recovery": true, "system volume information": true, "$recycle.bin": true,
}

// IsRepo dice se la cartella è una repository git.
func IsRepo(dir string) bool {
	_, err := os.Lstat(filepath.Join(dir, ".git"))
	return err == nil
}

// Folders cerca le cartelle dentro home e accanto a quelle recenti. Le
// repository non si percorrono: contano come una cartella sola. Prima vengono
// le repository, poi le cartelle meno profonde.
func Folders(ctx context.Context, home string, recent []string) []Folder {
	type dir struct {
		path  string
		depth int // livelli ancora da percorrere
	}
	key := func(p string) string {
		if SamePath("a", "A") {
			return strings.ToLower(p)
		}
		return p
	}
	skip := map[string]bool{}
	var queue []dir
	if home != "" {
		home = filepath.Clean(home)
		queue = append(queue, dir{home, folderDepth})
		skip[key(filepath.Join(home, "go"))] = true // le librerie di Go
		skip[key(filepath.Join(home, "scoop"))] = true
		skip[key(filepath.Join(home, "snap"))] = true
		if runtime.GOOS == "darwin" {
			// macOS chiederebbe il permesso di guardarci dentro
			for _, d := range []string{"Pictures", "Music", "Movies"} {
				skip[key(filepath.Join(home, d))] = true
			}
		}
	}
	for _, r := range recent {
		queue = append(queue, dir{filepath.Dir(filepath.Clean(r)), 1})
	}
	seen, listed := map[string]bool{}, map[string]bool{}
	var out []Folder
	for len(queue) > 0 && len(out) < maxFolders && ctx.Err() == nil {
		d := queue[0]
		queue = queue[1:]
		if seen[key(d.path)] {
			continue
		}
		seen[key(d.path)] = true
		list, _ := os.ReadDir(d.path)
		for _, e := range list {
			name, p := e.Name(), filepath.Join(d.path, e.Name())
			if !e.IsDir() || strings.HasPrefix(name, ".") || skipFolders[strings.ToLower(name)] || skip[key(p)] || listed[key(p)] {
				continue
			}
			listed[key(p)] = true
			f := Folder{p, IsRepo(p)}
			out = append(out, f)
			if !f.Git && d.depth > 1 {
				queue = append(queue, dir{p, d.depth - 1})
			}
		}
	}
	depth := func(f Folder) int { return strings.Count(f.Path, string(filepath.Separator)) }
	slices.SortStableFunc(out, func(a, b Folder) int {
		if a.Git != b.Git {
			if a.Git {
				return -1
			}
			return 1
		}
		return cmp.Or(depth(a)-depth(b), strings.Compare(strings.ToLower(a.Path), strings.ToLower(b.Path)))
	})
	return out
}
