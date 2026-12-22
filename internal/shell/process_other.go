//go:build !windows

package shell

import "errors"

type process struct{}

func attach(int) (*process, error) { return nil, errors.ErrUnsupported }
func (*process) alive() bool       { return false }
func (*process) kill() error       { return nil }
