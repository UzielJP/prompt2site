//go:build windows

package tunnel

import (
	"fmt"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// TestKillTreeWindows: cmd.exe arranca a ping como hijo; KillTree debe
// terminar el árbol completo.
func TestKillTreeWindows(t *testing.T) {
	cmd := exec.Command("cmd", "/c", "ping -n 60 127.0.0.1")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	pid := cmd.Process.Pid
	time.Sleep(500 * time.Millisecond) // dejamos arrancar al hijo

	KillTree(cmd.Process)
	if err := cmd.Wait(); err == nil {
		t.Fatal("el proceso debería haber muerto")
	}
	out, _ := exec.Command("tasklist", "/FI", fmt.Sprintf("PID eq %d", pid), "/NH").Output()
	if strings.Contains(string(out), "cmd") || strings.Contains(string(out), "ping") {
		t.Fatalf("quedaron procesos del árbol: %s", out)
	}
}
