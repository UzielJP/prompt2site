//go:build windows

package autostart

import (
	"fmt"
	"os/exec"
	"strings"
)

const taskName = "Prompt2site"

type windowsManager struct{}

func newManager() Manager { return windowsManager{} }

// Install registra una tarea programada al iniciar sesión. Flags verificados
// con `schtasks /?` localmente y la documentación oficial:
// https://learn.microsoft.com/windows/win32/taskschd/schtasks
// (/SC ONLOGON, /RL LIMITED, /F).
func (windowsManager) Install(exePath string) error {
	tr := fmt.Sprintf(`"%s" daemon`, exePath)
	out, err := exec.Command("schtasks",
		"/Create", "/TN", taskName,
		"/TR", tr,
		"/SC", "ONLOGON",
		"/RL", "LIMITED",
		"/F",
	).CombinedOutput()
	if err != nil {
		return fmt.Errorf("schtasks: %v (%s)", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func (windowsManager) Remove() error {
	out, err := exec.Command("schtasks", "/Delete", "/TN", taskName, "/F").CombinedOutput()
	if err != nil {
		return fmt.Errorf("schtasks: %v (%s)", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func (windowsManager) Status() (bool, error) {
	err := exec.Command("schtasks", "/Query", "/TN", taskName).Run()
	return err == nil, nil
}
