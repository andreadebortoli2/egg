// Package keymap raccoglie le scorciatoie globali.
package keymap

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
	"ctrl+shift+l": SelectMatches,
	"ctrl+c":       Copy,
	"ctrl+x":       Cut,
	"ctrl+v":       Paste,
	"ctrl+z":       Undo,
	"ctrl+y":       Redo, "ctrl+shift+z": Redo,
	"ctrl+g":       GotoLine,
	"ctrl+f":       Find,
	"ctrl+b":       Sidebar,
	"ctrl+shift+g": Changes,
	"ctrl+pgdown":  NextTab,
	"ctrl+pgup":    PrevTab,
	"ctrl+w":       CloseTab,
	"ctrl+s":       Save,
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

// chords sono le sequenze di due tasti.
var chords = map[string]map[string]Action{
	"ctrl+k": {"ctrl+c": Comment, "ctrl+u": Uncomment},
}

// Starts dice se il tasto comincia una sequenza.
func Starts(key string) bool { return chords[key] != nil }

func Second(first, key string) Action { return chords[first][key] }
