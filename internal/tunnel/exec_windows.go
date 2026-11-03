//go:build windows

package tunnel

import (
	"os"
	"os/exec"
	"strconv"
)

func newTunnelCmd(bin string, args ...string) *exec.Cmd {
	return exec.Command(bin, args...)
}

// KillTree mata el proceso y todo su árbol con taskkill /T /F (comando
// documentado por Microsoft:
// https://learn.microsoft.com/windows-server/administration/windows-commands/taskkill).
func KillTree(p *os.Process) {
	if p == nil {
		return
	}
	_ = exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(p.Pid)).Run()
}
