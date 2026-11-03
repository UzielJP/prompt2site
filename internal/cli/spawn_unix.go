//go:build !windows

package cli

import "os/exec"

// newDetachedCmd lanza el proceso en segundo plano (sin cambios en Unix).
func newDetachedCmd(exe string, args ...string) *exec.Cmd {
	return exec.Command(exe, args...)
}
