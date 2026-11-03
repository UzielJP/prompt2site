//go:build !windows

package tunnel

import (
	"os"
	"os/exec"
	"syscall"
)

// newTunnelCmd crea el proceso del túnel en su propio grupo de procesos para
// poder matar el árbol completo con KillTree.
func newTunnelCmd(bin string, args ...string) *exec.Cmd {
	cmd := exec.Command(bin, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	return cmd
}

// KillTree mata el proceso y todo su árbol (grupo de procesos).
func KillTree(p *os.Process) {
	if p == nil {
		return
	}
	_ = syscall.Kill(-p.Pid, syscall.SIGKILL)
}
