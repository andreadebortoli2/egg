package diffview

import (
	"fmt"
	"testing"

	"github.com/andreadebortoli2/egg/internal/git"
)

// Lo stato si aggiorna da solo: non deve riportare gli elenchi alla selezione.
func TestAggiornareNonScorre(t *testing.T) {
	var files []git.File
	var commits []git.Commit
	for i := range 100 {
		files = append(files, git.File{Path: fmt.Sprintf("f%02d", i)})
		commits = append(commits, git.Commit{Hash: fmt.Sprintf("c%02d", i)})
	}
	v := &View{}
	v.SetFiles(files)
	v.SetCommits(commits)
	v.Sidebar(30, 22)
	v.files.scroll(50, 100)
	v.commits.scroll(50, 100)
	v.SetFiles(files)
	v.SetCommits(append([]git.Commit{{Hash: "nuovo"}}, commits...))
	v.Sidebar(30, 22)
	if v.files.top != 50 || v.commits.top != 50 || v.commits.sel != 1 {
		t.Fatal(v.files, v.commits)
	}
	v.SetFiles(files[:3])
	if v.files.top != 0 {
		t.Fatal(v.files)
	}
}
