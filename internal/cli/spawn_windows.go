//go:build windows

package cli

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
)

const (
	createNewProcessGroup  = 0x00000200
	createBreakawayFromJob = 0x01000000
	createNoWindow         = 0x08000000
)

// startDetached lanza el proceso demonio desacoplado de la consola y del Job
// Object del proceso padre (crucial cuando un agente de IA ejecuta comandos en
// subshells efímeros con JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE).
func startDetached(exe string, args ...string) error {
	// En ejecución real (fuera de go test), usamos WMI Win32_Process.Create
	// con ShowWindow=0 (SW_HIDE) para que el proceso nazca bajo WmiPrvSE.exe,
	// completamente fuera del Job Object del agente de IA o terminal efímera.
	if os.Getenv("PROMPT2SITE_DIR") == "" && os.Getenv("PROMPT2SITE_FAKE_CLOUDFLARED") == "" {
		if err := startViaWMI(exe, args...); err == nil {
			return nil
		}
	}

	// Respaldo directo con CreateProcess: intentamos primero con
	// CREATE_BREAKAWAY_FROM_JOB y, si el Job Object no lo permite, sin él.
	for _, flags := range []uint32{
		createNoWindow | createNewProcessGroup | createBreakawayFromJob,
		createNoWindow | createNewProcessGroup,
	} {
		cmd := exec.Command(exe, args...)
		cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: flags}
		if err := cmd.Start(); err == nil {
			_ = cmd.Process.Release()
			return nil
		}
	}
	return fmt.Errorf("no se pudo iniciar el proceso en segundo plano: %s", exe)
}

func startViaWMI(exe string, args ...string) error {
	escapedExe := strings.ReplaceAll(exe, "'", "''")
	cmdParts := []string{fmt.Sprintf(`"%s"`, escapedExe)}
	for _, a := range args {
		cmdParts = append(cmdParts, strings.ReplaceAll(a, "'", "''"))
	}
	cmdLine := strings.Join(cmdParts, " ")
	psScript := fmt.Sprintf(
		`$si = New-CimInstance -ClassName Win32_ProcessStartup -ClientOnly -Property @{ShowWindow=[uint16]0}; `+
			`$r = Invoke-CimMethod -ClassName Win32_Process -MethodName Create -Arguments @{CommandLine='%s'; ProcessStartupInformation=$si}; `+
			`if ($r.ReturnValue -ne 0) { exit 1 }`,
		cmdLine,
	)
	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-WindowStyle", "Hidden", "-Command", psScript)
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: createNoWindow}
	return cmd.Run()
}
