package shell

import "golang.org/x/sys/windows"

// process tiene aperto l'handle, così il numero non può passare a un altro
// programma.
type process struct{ h windows.Handle }

func attach(pid int) (*process, error) {
	h, err := windows.OpenProcess(windows.SYNCHRONIZE|windows.PROCESS_TERMINATE, false, uint32(pid))
	if err != nil {
		return nil, err
	}
	return &process{h}, nil
}

func (p *process) alive() bool {
	r, _ := windows.WaitForSingleObject(p.h, 0)
	return r == uint32(windows.WAIT_TIMEOUT)
}

// kill esce con codice 0: con un altro codice Windows Terminal lascerebbe
// aperto il pannello con un avviso.
func (p *process) kill() error {
	if !p.alive() {
		return nil
	}
	return windows.TerminateProcess(p.h, 0)
}
