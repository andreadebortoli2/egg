//go:build !windows

package lang

import (
	"cmp"
	"os"
	"strings"
)

// bin è il nome inglese del cestino.
const bin = "Trash"

// System è la lingua del sistema se egg la conosce, altrimenti l'inglese.
func System() string {
	if strings.HasPrefix(cmp.Or(os.Getenv("LC_ALL"), os.Getenv("LC_MESSAGES"), os.Getenv("LANG")), "it") {
		return Italian
	}
	return English
}
