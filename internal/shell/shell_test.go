package shell

import (
	"os"
	"strings"
	"testing"
	"time"
)

func TestPaneArgs(t *testing.T) {
	got := paneArgs(`C:\a;b è`, "x; y")
	if got[0] != "-d" || got[1] != `C:\a\;b è` {
		t.Fatal(got)
	}
	if s := strings.Join(got[2:], " "); strings.ContainsAny(s, `;"'`) {
		t.Fatal("wt interpreterebbe questi caratteri:", s)
	}
	t.Setenv("WT_SESSION", "")
	if HasPanes() {
		t.Fatal("fuori da Windows Terminal si usa la shell a schermo intero")
	}
}

// Apre davvero una finestra di Windows Terminal e la chiude: solo a richiesta.
func TestWindowsTerminal(t *testing.T) {
	if os.Getenv("EGG_TEST_WT") == "" {
		t.Skip("EGG_TEST_WT non impostata")
	}
	p, err := open(t.TempDir(), "-w", "egg-test", "new-tab")
	if err != nil {
		t.Fatal(err)
	}
	if !p.Alive() {
		t.Fatal("la shell non è in esecuzione")
	}
	if err := p.Close(); err != nil {
		t.Fatal(err)
	}
	for range 50 {
		if !p.Alive() {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("la shell è ancora viva")
}
