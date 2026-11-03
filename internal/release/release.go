package release

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// DefaultMaxFileSize es el límite de tamaño por archivo (64 MiB).
const DefaultMaxFileSize = 64 << 20

// Options configura una publicación.
type Options struct {
	MaxFileSize  int64 // 0 => DefaultMaxFileSize
	AllowSecrets bool  // bandera explícita para saltear el escáner
}

// Summary describe el resultado de una publicación.
type Summary struct {
	Site       string    `json:"site"`
	Folder     string    `json:"folder"`
	Files      int       `json:"files"`
	Bytes      int64     `json:"bytes"`
	Excluded   []string  `json:"excluded,omitempty"`
	Warnings   []string  `json:"warnings,omitempty"`
	Findings   []Finding `json:"findings,omitempty"`
	ReleaseDir string    `json:"releaseDir"`
}

// SecretsError es el error del escáner: bloquea la publicación.
type SecretsError struct {
	Findings []Finding
}

func (e *SecretsError) Error() string {
	return fmt.Sprintf("el escáner de secretos encontró %d hallazgos", len(e.Findings))
}

// Store administra las releases de un sitio bajo Dir.
type Store struct {
	Dir string
}

// Publish construye la release congelada y hace el swap atómico.
func (s *Store) Publish(folder string, opts Options) (Summary, error) {
	sum := Summary{Site: filepath.Base(s.Dir), Folder: folder}
	if opts.MaxFileSize <= 0 {
		opts.MaxFileSize = DefaultMaxFileSize
	}
	if err := os.MkdirAll(s.Dir, 0o755); err != nil {
		return sum, fmt.Errorf("release: %w", err)
	}
	s.cleanStaging()

	// El source se inspecciona para avisar de .env* presentes (nunca se
	// copian: quedan excluidos por la regla de dotfiles).
	sum.Warnings = findEnvFiles(folder)

	staging := filepath.Join(s.Dir, ".staging-"+time.Now().Format("20060102-150405.000000"))
	if err := os.MkdirAll(staging, 0o755); err != nil {
		return sum, fmt.Errorf("release: %w", err)
	}
	if err := s.stage(folder, staging, opts.MaxFileSize, &sum); err != nil {
		os.RemoveAll(staging)
		return sum, fmt.Errorf("release: %w", err)
	}

	findings, err := ScanDir(staging, opts.MaxFileSize)
	if err != nil {
		os.RemoveAll(staging)
		return sum, fmt.Errorf("release: escáner: %w", err)
	}
	sum.Findings = findings
	if len(findings) > 0 && !opts.AllowSecrets {
		os.RemoveAll(staging)
		return sum, &SecretsError{Findings: findings}
	}

	if _, err := s.swap(staging); err != nil {
		return sum, err
	}
	sum.ReleaseDir = filepath.Join(s.Dir, "current")
	return sum, nil
}

// cleanStaging elimina stagings abandonados de ejecuciones anteriores.
func (s *Store) cleanStaging() {
	entries, err := os.ReadDir(s.Dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		if e.IsDir() && strings.HasPrefix(e.Name(), ".staging-") {
			os.RemoveAll(filepath.Join(s.Dir, e.Name()))
		}
	}
}

// findEnvFiles lista los .env* del source (aviso; nunca se copian).
func findEnvFiles(folder string) []string {
	var out []string
	_ = filepath.WalkDir(folder, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if d.Name() == "node_modules" || d.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasPrefix(strings.ToLower(d.Name()), ".env") {
			if rel, err := filepath.Rel(folder, p); err == nil {
				out = append(out, rel)
			}
		}
		return nil
	})
	return out
}

// stage copia el source al staging aplicando todas las exclusiones.
func (s *Store) stage(src, dst string, maxSize int64, sum *Summary) error {
	return filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		name := d.Name()
		if d.IsDir() {
			switch {
			case name == "node_modules" || name == ".git":
				sum.Excluded = append(sum.Excluded, rel+" (excluido)")
				return filepath.SkipDir
			case strings.HasPrefix(name, "."):
				sum.Excluded = append(sum.Excluded, rel+" (dotfile)")
				return filepath.SkipDir
			}
			return os.MkdirAll(filepath.Join(dst, rel), 0o755)
		}
		if d.Type()&fs.ModeSymlink != 0 {
			sum.Excluded = append(sum.Excluded, rel+" (symlink)")
			return nil
		}
		if !d.Type().IsRegular() {
			sum.Excluded = append(sum.Excluded, rel+" (archivo especial)")
			return nil
		}
		if strings.HasPrefix(name, ".") {
			sum.Excluded = append(sum.Excluded, rel+" (dotfile)")
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if info.Size() > maxSize {
			sum.Excluded = append(sum.Excluded, fmt.Sprintf("%s (%d bytes, límite %d)", rel, info.Size(), maxSize))
			return nil
		}
		n, err := copyFile(p, filepath.Join(dst, rel))
		if err != nil {
			return fmt.Errorf("copiando %s: %w", rel, err)
		}
		sum.Files++
		sum.Bytes += n
		return nil
	})
}

func copyFile(src, dst string) (int64, error) {
	in, err := os.Open(src)
	if err != nil {
		return 0, err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return 0, err
	}
	defer out.Close()
	return io.Copy(out, in)
}

// swap hace el cambio atómico: current -> r-<fecha> (archivo), staging ->
// current. Usa renombrado (sin symlinks) para funcionar sin privilegios en
// Windows.
func (s *Store) swap(staging string) (string, error) {
	current := filepath.Join(s.Dir, "current")
	archive := ""
	if _, err := os.Stat(current); err == nil {
		archive = s.archivePath()
		if err := os.Rename(current, archive); err != nil {
			return "", fmt.Errorf("release: no se pudo apartar la release actual: %w", err)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", fmt.Errorf("release: %w", err)
	}
	if err := os.Rename(staging, current); err != nil {
		if archive != "" {
			_ = os.Rename(archive, current)
		}
		return "", fmt.Errorf("release: no se pudo activar la release nueva: %w", err)
	}
	s.prune()
	return archive, nil
}

// archivePath devuelve un nombre único para archivar la release actual.
func (s *Store) archivePath() string {
	base := "r-" + time.Now().Format("20060102-150405")
	p := filepath.Join(s.Dir, base)
	for i := 2; ; i++ {
		if _, err := os.Stat(p); errors.Is(err, os.ErrNotExist) {
			return p
		}
		p = filepath.Join(s.Dir, fmt.Sprintf("%s-%d", base, i))
	}
}

// prune mantiene las últimas 3 releases archivadas.
func (s *Store) prune() {
	entries, err := os.ReadDir(s.Dir)
	if err != nil {
		return
	}
	var archives []string
	for _, e := range entries {
		if e.IsDir() && strings.HasPrefix(e.Name(), "r-") {
			archives = append(archives, e.Name())
		}
	}
	if len(archives) <= 3 {
		return
	}
	sort.Sort(sort.Reverse(sort.StringSlice(archives)))
	for _, a := range archives[3:] {
		os.RemoveAll(filepath.Join(s.Dir, a))
	}
}
