//go:build !windows

package metadata

import "os/exec"

func hideConsole(_ *exec.Cmd) {}
