// Package shell apre e chiude un terminale nella cartella della repo.
package shell

import (
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"

	"github.com/andreadebortoli2/egg/internal/lang"
)

// Pane è un pannello di Windows Terminal aperto da egg.
type Pane struct{ proc *process }

// Alive dice se la shell del pannello è ancora in esecuzione.
func (p *Pane) Alive() bool { return p.proc.alive() }

// Close termina la shell; Windows Terminal chiude di conseguenza il pannello.
func (p *Pane) Close() error { return p.proc.kill() }

// HasPanes dice se egg gira dentro Windows Terminal.
func HasPanes() bool {
	if runtime.GOOS != "windows" || os.Getenv("WT_SESSION") == "" {
		return false
	}
	_, err := exec.LookPath("wt")
	return err == nil
}

// Open apre un pannello sotto egg e aspetta che la shell sia partita.
func Open(dir string) (*Pane, error) { return open(dir, "-w", "0", "split-pane", "-H") }

func open(dir string, where ...string) (*Pane, error) {
	tmp, err := os.MkdirTemp("", "egg-pane")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)
	// wt termina subito e non dice quale processo ha avviato: lo scrive la
	// shell stessa, con una rinomina così il file non si legge mai a metà
	pidFile := filepath.Join(tmp, "pid")
	q := strings.ReplaceAll(pidFile, "'", "''")
	script := fmt.Sprintf("[IO.File]::WriteAllText('%s.tmp', \"$PID\"); [IO.File]::Move('%s.tmp', '%s')\n", q, q, q)
	if out, err := exec.Command("wt", append(where, paneArgs(dir, script)...)...).CombinedOutput(); err != nil {
		return nil, fmt.Errorf("%w %s", err, out)
	}
	for range 300 { // il profilo di PowerShell può essere lento
		if b, err := os.ReadFile(pidFile); err == nil {
			pid, err := strconv.Atoi(string(b))
			if err != nil {
				return nil, err
			}
			proc, err := attach(pid)
			if err != nil {
				return nil, err
			}
			return &Pane{proc}, nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	return nil, lang.Error("la shell non ha risposto")
}

func paneArgs(dir, script string) []string {
	// per wt il punto e virgola separa i comandi
	args := []string{"-d", strings.ReplaceAll(dir, ";", `\;`), shellName()}
	return append(args, shellArgs(script)...)
}

// closeKeys fa chiudere la shell con le stesse scorciatoie che la aprono,
// quando è al prompt. Il carattere è scritto per codice per non dipendere
// dalla codifica.
const closeKeys = `foreach ($k in ('Ctrl+' + [char]0xF2), 'F12') {
  try { Set-PSReadLineKeyHandler -Chord $k -BriefDescription 'Chiudi il terminale di egg' -ScriptBlock { [Environment]::Exit(0) } } catch {}
}
`

// shellArgs prepara PowerShell; il comando è codificato perché wt non
// interpreti punti e virgola e virgolette.
func shellArgs(script string) []string {
	u := utf16.Encode([]rune(script + closeKeys))
	b := make([]byte, 0, len(u)*2)
	for _, c := range u {
		b = binary.LittleEndian.AppendUint16(b, c)
	}
	return []string{"-NoExit", "-EncodedCommand", base64.StdEncoding.EncodeToString(b)}
}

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

// Full restituisce la shell da eseguire a schermo intero.
func Full(dir string) *exec.Cmd {
	cmd := exec.Command(shellName())
	if runtime.GOOS == "windows" {
		cmd.Args = append(cmd.Args, shellArgs("")...)
	}
	cmd.Dir = dir
	return cmd
}
