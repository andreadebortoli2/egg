//go:build !windows

package trash

import "os"

// Permanent dice se l'eliminazione è definitiva.
const Permanent = true

func Remove(path string) error { return os.RemoveAll(path) }
