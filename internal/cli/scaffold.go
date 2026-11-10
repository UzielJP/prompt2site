package cli

import (
	"flag"
	"fmt"

	"prompt2site/internal/scaffold"
)

// cmdScaffold implementa `prompt2site scaffold <carpeta> [--template T] [--force] [--json]`.
func (c *ctx) cmdScaffold(args []string) int {
	var (
		tmpl        string
		contentPath string
		force       bool
	)
	fs := c.newFlagSet("scaffold")
	fs.StringVar(&tmpl, "template", "", "nombre del template (vacío = auto-detectar)")
	fs.StringVar(&contentPath, "content", "", "ruta a un content.json personalizado (opcional)")
	fs.BoolVar(&force, "force", false, "sobrescribir site/ si ya existe")

	if err := fs.Parse(reorderArgs(fs, args)); err != nil {
		if err == flag.ErrHelp {
			return ExitOK
		}
		return ExitError
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(c.errOut, "prompt2site scaffold: se espera exactamente una carpeta")
		return ExitError
	}

	dir := fs.Arg(0)
	res, err := scaffold.Run(scaffold.Options{
		SourceDir:   dir,
		Template:    tmpl,
		ContentJSON: contentPath,
		Force:       force,
	})
	if err != nil {
		fmt.Fprintf(c.errOut, "prompt2site scaffold: %v\n", err)
		return ExitError
	}

	if c.json {
		if err := c.outputJSON(res); err != nil {
			fmt.Fprintf(c.errOut, "prompt2site scaffold: %v\n", err)
			return ExitError
		}
		return ExitOK
	}

	fmt.Fprintf(c.out, "Sitio generado en: %s\n", res.OutputDir)
	fmt.Fprintf(c.out, "Template: %s\n", res.Template)
	fmt.Fprintf(c.out, "Archivos generados: %d (%d bytes)\n", res.Files, res.Bytes)
	fmt.Fprintf(c.out, "Contrato: %s\n", res.ContentPath)
	fmt.Fprintf(c.out, "Configuración: %s\n", res.ConfigPath)
	for _, w := range res.Warnings {
		fmt.Fprintf(c.out, "Aviso: %s\n", w)
	}
	return ExitOK
}
