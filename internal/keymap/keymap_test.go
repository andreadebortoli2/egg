package keymap

import (
	"runtime"
	"testing"
)

// I tasti mostrati al posto di quelli scritti nel codice fanno la stessa cosa.
func TestEtichette(t *testing.T) {
	for k, l := range labels {
		if Lookup(k) == None || Lookup(k) != Lookup(l) {
			t.Error(k, l)
		}
		if shown := Label(k); (shown == k) != (runtime.GOOS == "windows") {
			t.Error(k, "si mostra come", shown)
		}
	}
	for k := range wordKeys {
		if Lookup(k) != None {
			t.Error(k, "è già una scorciatoia")
		}
	}
}
