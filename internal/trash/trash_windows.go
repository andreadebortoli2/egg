package trash

import (
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/andreadebortoli2/egg/internal/lang"
)

// Permanent dice se l'eliminazione è definitiva.
const Permanent = false

var shFileOperation = windows.NewLazySystemDLL("shell32.dll").NewProc("SHFileOperationW")

type shFileOpStruct struct {
	hwnd      uintptr
	wFunc     uint32
	from, to  *uint16
	flags     uint16
	aborted   int32
	mappings  uintptr
	progTitle *uint16
}

// Remove sposta un file o una cartella nel Cestino.
func Remove(path string) error {
	const (
		foDelete          = 3
		fofNoConfirmation = 0x10
		fofAllowUndo      = 0x40
		fofNoErrorUI      = 0x400
		fofWantNukeWarn   = 0x4000 // avvisa se il Cestino non è disponibile
	)
	from, err := windows.UTF16FromString(path)
	if err != nil {
		return err
	}
	from = append(from, 0) // elenco chiuso da un doppio zero
	op := shFileOpStruct{wFunc: foDelete, from: &from[0],
		flags: fofNoConfirmation | fofAllowUndo | fofNoErrorUI | fofWantNukeWarn}
	r, _, _ := shFileOperation.Call(uintptr(unsafe.Pointer(&op)))
	if r != 0 {
		return fmt.Errorf(lang.T("impossibile spostare nel Cestino (codice %#x)"), r)
	}
	if op.aborted != 0 {
		return lang.Error("eliminazione annullata")
	}
	return nil
}
