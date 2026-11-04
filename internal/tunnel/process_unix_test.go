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
	// El grupo completo debe dejar de existir (puede tardar unos milisegundos en el kernel).
	dead := false
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if err := syscall.Kill(-cmd.Process.Pid, 0); err != nil {
			dead = true
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if !dead {
		t.Fatal("el grupo de procesos sigue vivo")
	}
}
