//go:build windows

package cli

import (
	"os/exec"
	"syscall"
)

// newDetachedCmd lanza el proceso sin abrir una consola (CREATE_NO_WINDOW).
func newDetachedCmd(exe string, args ...string) *exec.Cmd {
	cmd := exec.Command(exe, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x08000000}
	return cmd
}
