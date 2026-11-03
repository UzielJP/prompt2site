package cli

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"selfhost/skills"
)

// InstallResult resume los archivos creados o actualizados por install-skill.
type InstallResult struct {
	InstalledPaths []string `json:"installedPaths"`
	ProjectAgentMD string   `json:"projectAgentsMd,omitempty"`
}

// cmdInstallSkill implementa `selfhost install-skill [--project <carpeta>]`.
func (c *ctx) cmdInstallSkill(args []string) int {
	var projectDir string
	fs := c.newFlagSet("install-skill")
	fs.StringVar(&projectDir, "project", "", "carpeta del proyecto donde escribir AGENTS.md y la skill local")

	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return ExitOK
		}
		return ExitError
	}

	res, err := runInstallSkill("", projectDir)
	if err != nil {
		fmt.Fprintf(c.errOut, "selfhost install-skill: %v\n", err)
		return ExitError
	}

	if c.json {
		c.outputJSON(res)
		return ExitOK
	}

	fmt.Fprintln(c.out, "Skill `selfhost-publish` instalada correctamente:")
	for _, p := range res.InstalledPaths {
		fmt.Fprintf(c.out, "  ✓ %s\n", p)
	}
	if res.ProjectAgentMD != "" {
		fmt.Fprintf(c.out, "  ✓ Creado: %s\n", res.ProjectAgentMD)
	}
	return ExitOK
}

// runInstallSkill instala la skill en los directorios de agentes detectados.
// Si homeDir es vacío, se usa el directorio de usuario del sistema.
func runInstallSkill(homeDir, projectDir string) (*InstallResult, error) {
	if homeDir == "" {
		h, err := os.UserHomeDir()
		if err != nil {
			return nil, fmt.Errorf("no se pudo determinar el directorio de usuario: %w", err)
		}
		homeDir = h
	}

	res := &InstallResult{}

	// Rutas estándar de agentes conocidos.
	// Si el directorio base del agente existe en el home del usuario, se instala.
	candidates := []struct {
		agentDir string
		skillDir string
	}{
		{filepath.Join(homeDir, ".claude"), filepath.Join(homeDir, ".claude", "skills", "selfhost-publish")},
		{filepath.Join(homeDir, ".codex"), filepath.Join(homeDir, ".codex", "skills", "selfhost-publish")},
		{filepath.Join(homeDir, ".gemini"), filepath.Join(homeDir, ".gemini", "skills", "selfhost-publish")},
		{filepath.Join(homeDir, ".cursor"), filepath.Join(homeDir, ".cursor", "skills", "selfhost-publish")},
		{filepath.Join(homeDir, ".agents"), filepath.Join(homeDir, ".agents", "skills", "selfhost-publish")},
	}

	installedCount := 0
	for _, c := range candidates {
		// Si el directorio del agente existe en el home, copiamos la skill.
		if fi, err := os.Stat(c.agentDir); err == nil && fi.IsDir() {
			dstFile := filepath.Join(c.skillDir, "SKILL.md")
			if err := copySkillFile(dstFile); err != nil {
				return nil, err
			}
			res.InstalledPaths = append(res.InstalledPaths, dstFile)
			installedCount++
		}
	}

	// Si no se detectó ningún directorio previo de agentes, instalamos en .claude y .agents por defecto.
	if installedCount == 0 {
		defaultDirs := []string{
			filepath.Join(homeDir, ".claude", "skills", "selfhost-publish"),
			filepath.Join(homeDir, ".agents", "skills", "selfhost-publish"),
		}
		for _, d := range defaultDirs {
			dstFile := filepath.Join(d, "SKILL.md")
			if err := copySkillFile(dstFile); err != nil {
				return nil, err
			}
			res.InstalledPaths = append(res.InstalledPaths, dstFile)
		}
	}

	// Si se especificó --project, escribimos la skill local y AGENTS.md en el proyecto.
	if projectDir != "" {
		projAbs, err := filepath.Abs(projectDir)
		if err != nil {
			return nil, fmt.Errorf("ruta de proyecto inválida: %w", err)
		}
		if err := os.MkdirAll(projAbs, 0o755); err != nil {
			return nil, fmt.Errorf("no se pudo crear la carpeta del proyecto: %w", err)
		}

		// Copiar skill en .agents/skills/ y .claude/skills/ dentro del proyecto.
		localSkillPaths := []string{
			filepath.Join(projAbs, ".agents", "skills", "selfhost-publish", "SKILL.md"),
			filepath.Join(projAbs, ".claude", "skills", "selfhost-publish", "SKILL.md"),
		}
		for _, p := range localSkillPaths {
			if err := copySkillFile(p); err != nil {
				return nil, err
			}
			res.InstalledPaths = append(res.InstalledPaths, p)
		}

		// Escribir AGENTS.md en la raíz del proyecto.
		agentsFile := filepath.Join(projAbs, "AGENTS.md")
		agentsContent := `# Instrucciones para agentes de IA

Este proyecto utiliza ` + "`selfhost`" + ` para exponer sitios web a internet desde esta PC.

## Publicación
1. Generá el contenido exclusivamente en la carpeta ` + "`site/`" + ` de este proyecto.
2. Usá la skill ` + "`selfhost-publish`" + ` o ejecutá directamente:
   ` + "```bash\n   selfhost publish . --yes\n   ```" + `
3. Para consultar el estado del sitio:
   ` + "```bash\n   selfhost status\n   ```" + `
`
		if err := os.WriteFile(agentsFile, []byte(agentsContent), 0o644); err != nil {
			return nil, fmt.Errorf("no se pudo escribir %s: %w", agentsFile, err)
		}
		res.ProjectAgentMD = agentsFile
	}

	return res, nil
}

func copySkillFile(dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return fmt.Errorf("no se pudo crear directorio %s: %w", filepath.Dir(dst), err)
	}
	if err := os.WriteFile(dst, skills.PublishSkill, 0o644); err != nil {
		return fmt.Errorf("no se pudo escribir skill en %s: %w", dst, err)
	}
	return nil
}
