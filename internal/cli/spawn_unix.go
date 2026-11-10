//go:build !windows

package cli

import (
	"os/exec"
	"syscall"
)

// startDetached lanza el proceso en una nueva sesión (setsid) para que
// sobreviva al cierre de la terminal o subshell del agente en Linux y macOS.
func startDetached(exe string, args ...string) error {
	cmd := exec.Command(exe, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return err
	}
	_ = cmd.Process.Release()
	return nil
}
