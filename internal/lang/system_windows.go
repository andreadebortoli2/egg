package lang

import "syscall"

// System è la lingua di Windows se egg la conosce, altrimenti l'inglese.
func System() string {
	id, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("GetUserDefaultUILanguage").Call()
	if id&0x3ff == 0x10 { // italiano, di qualunque paese
		return Italian
	}
	return English
}
