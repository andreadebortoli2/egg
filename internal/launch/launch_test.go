package launch

import (
	"path/filepath"
	"runtime"
	"testing"
)

func TestProgrammi(t *testing.T) {
	for _, p := range []string{"a.exe", "A.EXE", "x.ps1", "x.bat", "x.bat.", "x.cmd ", "x.lnk", "x.js", "relazione.pdf.exe", "x.py"} {
		if !Runs(p) {
			t.Error(p, "verrebbe eseguito")
		}
	}
	for _, p := range []string{"a.pdf", "a.xlsx", "a.exe.txt", "a.png", "senza", "a.md"} {
		if Runs(p) {
			t.Error(p, "è un documento")
		}
	}
	if runtime.GOOS != "windows" {
		return // open e xdg-open partono e basta: l'errore lo mostrano loro
	}
	// arriva davvero al sistema, che però non trova il file
	if err := open(filepath.Join(t.TempDir(), "non c'è.pdf")); err == nil {
		t.Error("manca l'errore")
	}
}
