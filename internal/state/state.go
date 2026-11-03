package state

import (
	"os"
	"path/filepath"
	"runtime"
)

// Dir devuelve el directorio de estado de selfhost: ~/.selfhost en Unix y el
// directorio de configuración del usuario en Windows (PLAN.md, sección 2).
// SELFHOST_DIR lo sobrescribe (tests).
func Dir() (string, error) {
	if d := os.Getenv("SELFHOST_DIR"); d != "" {
		return d, nil
	}
	if runtime.GOOS == "windows" {
		base, err := os.UserConfigDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(base, "selfhost"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".selfhost"), nil
}

// Ensure crea dir con permisos restrictivos (0700 en Unix).
func Ensure(dir string) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	if runtime.GOOS != "windows" {
		return os.Chmod(dir, 0o700)
	}
	return nil
}

// ReleasesDir devuelve el directorio de releases de un sitio.
func ReleasesDir(site string) (string, error) {
	d, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "releases", filepath.Base(site)), nil
}
