// Package autostart registra el demonio para iniciar con la sesión del
// usuario en Windows (schtasks), macOS (LaunchAgent) y Linux (systemd
// --user). Cada comando se verificó contra la documentación oficial antes
// de usarlo (ver DECISIONS.md).
package autostart

// Manager registra y quita el inicio automático del demonio.
type Manager interface {
	// Install registra <exe> daemon para iniciar con la sesión.
	Install(exePath string) error
	// Remove quita el registro.
	Remove() error
	// Status informa si el registro está presente.
	Status() (bool, error)
}

// New devuelve el manager de la plataforma.
func New() Manager {
	return newManager()
}
