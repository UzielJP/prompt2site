//go:build windows

package autostart

import (
	"fmt"
	"os/exec"
	"strings"
)

const (
	runKey   = `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`
	taskName = "Prompt2site"
)

type windowsManager struct{}

func newManager() Manager { return windowsManager{} }

// Install registra el inicio automático del demonio en el registro del usuario
// actual (HKCU\...\Run) sin requerir privilegios de administrador. Flags
// verificados con `reg add /?` localmente.
func (windowsManager) Install(exePath string) error {
	val := fmt.Sprintf(`"%s" daemon`, exePath)
	out, err := exec.Command("reg",
		"add", runKey,
		"/v", taskName,
		"/t", "REG_SZ",
		"/d", val,
		"/f",
	).CombinedOutput()
	if err != nil {
		return fmt.Errorf("reg add: %v (%s)", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func (windowsManager) Remove() error {
	out, err := exec.Command("reg", "delete", runKey, "/v", taskName, "/f").CombinedOutput()
	if err != nil {
		// Si no existía la clave, no es un error fatal.
		if status, _ := (windowsManager{}).Status(); !status {
			return nil
		}
		return fmt.Errorf("reg delete: %v (%s)", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func (windowsManager) Status() (bool, error) {
	err := exec.Command("reg", "query", runKey, "/v", taskName).Run()
	return err == nil, nil
}
