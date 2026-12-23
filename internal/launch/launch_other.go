//go:build !windows

package launch

import (
	"os/exec"
	"path/filepath"
	"runtime"
)

func start(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait()
	return nil
}

func open(path string) error {
	if runtime.GOOS == "darwin" {
		return start("open", path)
	}
	return start("xdg-open", path)
}

// Show apre la cartella del file; su macOS lo seleziona anche.
func Show(path string) error {
	if runtime.GOOS == "darwin" {
		return start("open", "-R", path)
	}
	return start("xdg-open", filepath.Dir(path))
}
