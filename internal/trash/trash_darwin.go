package trash

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/andreadebortoli2/egg/internal/lang"
)

// il comando trash c'è solo nelle versioni recenti di macOS
const trashTool = "/usr/bin/trash"

// Remove sposta un file o una cartella nel cestino. Nelle versioni di macOS
// senza il comando trash lo chiede al Finder.
func Remove(path string) error {
	path, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	if _, err := os.Lstat(path); err != nil {
		return err
	}
	cmd := exec.Command(trashTool, path)
	if _, err := os.Stat(trashTool); errors.Is(err, fs.ErrNotExist) {
		cmd = exec.Command("/usr/bin/osascript", "-e", "on run argv",
			"-e", `tell application "Finder" to delete (POSIX file (item 1 of argv) as alias)`, "-e", "end run", path)
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf(lang.T("impossibile spostare nel cestino: %w"), errors.Join(err, errors.New(strings.TrimSpace(string(out)))))
	}
	if _, err := os.Lstat(path); err == nil {
		return fmt.Errorf(lang.T("impossibile spostare nel cestino: %w"), fs.ErrExist)
	}
	return nil
}
