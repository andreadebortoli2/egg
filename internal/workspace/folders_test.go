package workspace

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestFolders(t *testing.T) {
	base := t.TempDir()
	home, other := filepath.Join(base, "home"), filepath.Join(base, "disco")
	for _, d := range []string{"lavoro/repo/.git", "lavoro/repo/src", "lavoro/note", "AppData/x", "node_modules/y", ".nascosta/z", "go/pkg",
		"lavoro/go/egg/.git", "1/2/3/4/5/6"} {
		os.MkdirAll(filepath.Join(home, filepath.FromSlash(d)), 0o755)
	}
	os.MkdirAll(filepath.Join(other, "a", ".git"), 0o755)
	os.MkdirAll(filepath.Join(other, "b", "dentro"), 0o755)
	var got []string
	for _, f := range Folders(context.Background(), home, []string{filepath.Join(other, "a")}) {
		r, _ := filepath.Rel(base, f.Path)
		if f.Git {
			r += " git"
		}
		got = append(got, filepath.ToSlash(r))
	}
	want := []string{"disco/a git", "home/lavoro/repo git", "home/lavoro/go/egg git", "disco/b", "home/1", "home/lavoro",
		"home/1/2", "home/lavoro/go", "home/lavoro/note", "home/1/2/3", "home/1/2/3/4", "home/1/2/3/4/5"}
	if !slices.Equal(got, want) {
		t.Fatalf("%q", got)
	}
}
