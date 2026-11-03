package release

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Finding es un hallazgo del escáner de secretos.
type Finding struct {
	File    string `json:"file"`
	Pattern string `json:"pattern"`
	Line    int    `json:"line,omitempty"`
	Snippet string `json:"snippet,omitempty"`
}

// maxScanSize limita el tamaño de los archivos que se escanean (1 MiB).
const maxScanSize = 1 << 20

type rule struct {
	name string
	re   *regexp.Regexp
}

// rules son los patrones de secretos conocidos (PLAN.md, sección 8). Los
// binarios se saltean antes de aplicar las reglas.
var rules = []rule{
	{"clave privada PEM", regexp.MustCompile(`-----BEGIN [A-Z0-9 ]*PRIVATE KEY`)},
	{"clave de acceso AWS", regexp.MustCompile(`\b(?:AKIA|ASIA)[0-9A-Z]{16}\b`)},
	{"token de GitHub", regexp.MustCompile(`\b(?:github_pat_[A-Za-z0-9_]{22,}|gh[pousr]_[A-Za-z0-9]{36,})`)},
	{"clave de OpenAI", regexp.MustCompile(`\bsk-(?:proj-)?[A-Za-z0-9_-]{20,}`)},
	{"clave de API de Google", regexp.MustCompile(`\bAIza[0-9A-Za-z_-]{35,}`)},
	{"clave live de Stripe", regexp.MustCompile(`\bsk_live_[0-9a-zA-Z]{24,}`)},
	{"token de Slack", regexp.MustCompile(`\bxox[baprs]-[0-9A-Za-z-]{10,}`)},
	{"asignación de secreto", regexp.MustCompile(`(?i)\b(?:api[_-]?key|apikey|secret|password|passwd|token|private[_-]?key)\b[ \t]*[:=][ \t]*["']?[A-Za-z0-9_\-./+]{8,}["']?`)},
}

// ScanDir busca secretos en los archivos de texto bajo root. Los archivos
// binarios (detectados por un byte NUL) y los que superan los límites se
// saltean.
func ScanDir(root string, maxFileSize int64) ([]Finding, error) {
	if maxFileSize <= 0 {
		maxFileSize = DefaultMaxFileSize
	}
	var findings []Finding
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if d.Type()&fs.ModeSymlink != 0 || !d.Type().IsRegular() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if info.Size() > maxScanSize || info.Size() > maxFileSize {
			return nil
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if bytes.IndexByte(data, 0) >= 0 {
			return nil // binario
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			rel = p
		}
		findings = append(findings, scanFile(rel, data)...)
		return nil
	})
	return findings, err
}

func scanFile(rel string, data []byte) []Finding {
	var out []Finding
	base := filepath.Base(rel)
	if strings.HasPrefix(strings.ToLower(base), ".env") {
		out = append(out, Finding{File: rel, Pattern: "archivo .env"})
	}
	for i, line := range bytes.Split(data, []byte("\n")) {
		for _, r := range rules {
			if r.re.Find(line) == nil {
				continue
			}
			snip := strings.TrimSpace(string(line))
			if len(snip) > 60 {
				snip = snip[:60] + "…"
			}
			out = append(out, Finding{File: rel, Pattern: r.name, Line: i + 1, Snippet: snip})
			break // una regla por línea alcanza
		}
	}
	return out
}
