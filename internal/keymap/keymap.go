// Package keymap raccoglie le scorciatoie globali.
package keymap

import "runtime"

type Action int

const (
	None Action = iota
	OpenRepo
	Palette
	Terminal
	AddNext
	SelectMatches
	Copy
	Cut
	Paste
	Undo
	Redo
	GotoLine
	Find
	Sidebar
	Changes
	NextTab
	PrevTab
	CloseTab
	Format
	Complete
	Hover
	Definition
	Back
	NextProblem
	MoveUp
	MoveDown
	CopyDown
	Comment
	Uncomment
	Rename
	References
	NewFile
	NewFolder
	OtherView
	Help
	Save
	Quit
)

var keys = map[string]Action{
	"ctrl+o": OpenRepo,
	"ctrl+p": Palette,
	// la tastiera italiana manda "ò"; gli altri nomi sono lo stesso tasto
	// fisico visto da terminali che ragionano sul layout americano
	"ctrl+ò": Terminal, "ctrl+;": Terminal, "ctrl+`": Terminal, "f12": Terminal,
	"ctrl+d":       AddNext,
	"ctrl+shift+l": SelectMatches, "ctrl+l": SelectMatches, // ctrl+l: per i terminali che non distinguono shift
	"ctrl+c": Copy,
	"ctrl+x": Cut,
	"ctrl+v": Paste,
	"ctrl+z": Undo,
	"ctrl+y": Redo, "ctrl+shift+z": Redo,
	"ctrl+g":       GotoLine,
	"ctrl+f":       Find,
	"ctrl+b":       Sidebar,
	"ctrl+shift+g": Changes, "f5": Changes,
	"ctrl+pgdown": NextTab, "alt+pgdown": NextTab, // diversi terminali Linux tengono ctrl+pag per sé
	"ctrl+pgup": PrevTab, "alt+pgup": PrevTab,
	"ctrl+w": CloseTab,
	"ctrl+s": Save,
	// i terminali senza protocollo Kitty mandano la maiuscola
	"alt+shift+f": Format, "alt+F": Format,
	"ctrl+q":     Quit,
	"ctrl+space": Complete, "ctrl+@": Complete,
	"f1": Hover,
	"f2": Rename,
	"f3": Definition, "shift+f3": Back,
	"f4":     References,
	"f8":     NextProblem,
	"f10":    Help,
	"alt+up": MoveUp, "alt+down": MoveDown,
	"alt+shift+down": CopyDown,
	"ctrl+n":         NewFile,
	"alt+n":          NewFolder,
	"alt+v":          OtherView,
}

func Lookup(key string) Action { return keys[key] }

// labels sono i tasti da mostrare fuori da Windows, dove molti terminali non
// distinguono quelli scritti nel codice.
var labels = map[string]string{"ctrl+ò": "f12", "ctrl+shift+l": "ctrl+l", "ctrl+shift+g": "f5"}

// Label è il tasto da mostrare per una scorciatoia.
func Label(key string) string {
	if l, ok := labels[key]; ok && runtime.GOOS != "windows" {
		return l
	}
	return key
}

var wordKeys = map[string]string{
	"alt+left": "ctrl+left", "alt+b": "ctrl+left",
	"alt+right": "ctrl+right", "alt+f": "ctrl+right",
	"alt+backspace": "ctrl+backspace", "alt+delete": "ctrl+delete",
}

// Word riporta a ctrl i tasti di macOS che lavorano per parole; alt+b e alt+f
// sono alt+frecce come le manda il Terminale di Apple.
func Word(key string) string {
	if k, ok := wordKeys[key]; ok {
		return k
	}
	return key
}

// chords sono le sequenze di due tasti.
var chords = map[string]map[string]Action{
	"ctrl+k": {"ctrl+c": Comment, "ctrl+u": Uncomment},
}

// Starts dice se il tasto comincia una sequenza.
func Starts(key string) bool { return chords[key] != nil }

func Second(first, key string) Action { return chords[first][key] }
