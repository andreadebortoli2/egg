package shell

import (
	"slices"
	"testing"
)

func TestPaneArgs(t *testing.T) {
	got := paneArgs(`C:\a;b è`, "pwsh")
	want := []string{"-w", "0", "split-pane", "-H", "-d", `C:\a\;b è`, "pwsh"}
	if !slices.Equal(got, want) {
		t.Fatal(got)
	}
	t.Setenv("WT_SESSION", "")
	if Pane("x") != nil {
		t.Fatal("fuori da Windows Terminal si usa la shell a schermo intero")
	}
}
