// Package launch apre i file con il programma predefinito del sistema.
package launch

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

// per il sistema «aprire» questi file vuol dire eseguirli
var programs = strings.Fields(`.exe .com .scr .pif .bat .cmd .ps1 .psm1 .vb .vbs .vbe .js .jse .ws .wsf .wsh .hta
.msi .msp .msc .cpl .jar .reg .inf .lnk .url .scf .appref-ms .application .appx .msix .appinstaller .gadget
.py .pyw .pyz .rb .pl .sh .bash .zsh .fish .command .app .desktop .appimage .run .deb .rpm .pkg .dmg`)

// Runs dice se aprire il file lo eseguirebbe.
func Runs(path string) bool {
	// Windows ignora punti e spazi in fondo ai nomi
	ext := strings.ToLower(filepath.Ext(strings.TrimRight(path, ". ")))
	if slices.Contains(programs, ext) {
		return true
	}
	if runtime.GOOS == "windows" {
		return ext != "" && slices.Contains(filepath.SplitList(strings.ToLower(os.Getenv("PATHEXT"))), ext)
	}
	info, err := os.Stat(path)
	return err == nil && !info.IsDir() && info.Mode()&0o111 != 0
}

// Open apre un file o una cartella con il programma predefinito. Programmi e
// script non partono mai: si mostrano nella loro cartella, e shown è vero.
func Open(path string) (shown bool, err error) {
	if _, err := os.Stat(path); err != nil {
		return false, err
	}
	if Runs(path) {
		return true, Show(path)
	}
	return false, open(path)
}
