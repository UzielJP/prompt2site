//go:build !windows

package tunnel

import (
	"syscall"
	"testing"
	"time"
)

// TestKillTreeUnix: sh arranca a sleep como hijo; KillTree debe terminar el
// grupo completo.
func TestKillTreeUnix(t *testing.T) {
	cmd := newTunnelCmd("sh", "-c", "sleep 30")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	time.Sleep(300 * time.Millisecond)
	KillTree(cmd.Process)
	if err := cmd.Wait(); err == nil {
		t.Fatal("el proceso debería haber muerto")
	}
	// El grupo completo ya no existe.
	if err := syscall.Kill(-cmd.Process.Pid, 0); err == nil {
		t.Fatal("el grupo de procesos sigue vivo")
	}
}
