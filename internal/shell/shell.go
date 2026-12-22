// Package shell apre un terminale nella cartella della repo.
package shell

import (
	"os"
	"os/exec"
	"runtime"
	"strings"
)

func shellName() string {
	if runtime.GOOS == "windows" {
		if _, err := exec.LookPath("pwsh"); err == nil {
			return "pwsh"
		}
		return "powershell"
	}
	if s := os.Getenv("SHELL"); s != "" {
		return s
	}
	return "sh"
}

// Pane restituisce il comando che apre un pannello di Windows Terminal, o nil
// se egg non gira al suo interno.
func Pane(dir string) *exec.Cmd {
	if runtime.GOOS != "windows" || os.Getenv("WT_SESSION") == "" {
		return nil
	}
	wt, err := exec.LookPath("wt")
	if err != nil {
		return nil
	}
	return exec.Command(wt, paneArgs(dir, shellName())...)
}

func paneArgs(dir, shell string) []string {
	// per wt il punto e virgola separa i comandi
	return []string{"-w", "0", "split-pane", "-H", "-d", strings.ReplaceAll(dir, ";", `\;`), shell}
}

// Full restituisce la shell da eseguire a schermo intero.
func Full(dir string) *exec.Cmd {
	cmd := exec.Command(shellName())
	cmd.Dir = dir
	return cmd
}
