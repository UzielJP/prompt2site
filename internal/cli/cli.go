// Package cli implements the prompt2site command-line interface.
//
// Contract (PLAN.md, sección 4): todos los subcomandos aceptan --json y
// respetan los códigos de salida 0 (éxito), 1 (error) y 2 (requiere
// confirmación).
package cli

import (
	"flag"
	"fmt"
	"io"
	"strings"
)

// Códigos de salida compartidos por todos los subcomandos.
const (
	ExitOK          = 0
	ExitError       = 1
	ExitNeedConfirm = 2
)

// ctx agrupa las opciones globales y los streams de salida.
type ctx struct {
	json   bool
	in     io.Reader
	out    io.Writer
	errOut io.Writer
}

// Run ejecuta la CLI y devuelve el código de salida del proceso.
func Run(args []string, stdout, stderr io.Writer) int {
	c := &ctx{out: stdout, errOut: stderr}
	rest := args

	// --json global, aceptado antes del subcomando.
	if len(rest) > 0 && rest[0] == "--json" {
		c.json = true
		rest = rest[1:]
	}

	if len(rest) == 0 {
		usage(stderr)
		return ExitError
	}

	cmd, cmdArgs := rest[0], rest[1:]
	switch cmd {
	case "publish":
		return c.cmdPublish(cmdArgs)
	case "inspect":
		return c.cmdInspect(cmdArgs)
	case "scaffold":
		return c.cmdScaffold(cmdArgs)
	case "status":
		return c.cmdStatus(cmdArgs)
	case "logs":
		return c.cmdLogs(cmdArgs)
	case "stop":
		return c.cmdStop(cmdArgs)
	case "autostart":
		return c.cmdAutostart(cmdArgs)
	case "doctor":
		return c.cmdDoctor(cmdArgs)
	case "install-skill":
		return c.cmdInstallSkill(cmdArgs)
	case "mcp-serve":
		return c.cmdMCPServe(cmdArgs)
	case "daemon":
		return c.cmdDaemon(cmdArgs)
	case "help", "-h", "--help":
		usage(stdout)
		return ExitOK
	default:
		fmt.Fprintf(stderr, "prompt2site: comando desconocido %q\n", cmd)
		usage(stderr)
		return ExitError
	}
}

// newFlagSet crea un FlagSet de subcomando que ya acepta --json.
func (c *ctx) newFlagSet(name string) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(c.errOut)
	fs.BoolVar(&c.json, "json", false, "salida JSON estable")
	return fs
}

// reorderArgs permite flags antes o después de los argumentos posicionales
// (el contrato de PLAN.md muestra los flags después de la carpeta; el
// paquete flag de Go detiene el parseo en el primer argumento posicional).
func reorderArgs(fs *flag.FlagSet, args []string) []string {
	var flags, pos []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			pos = append(pos, args[i+1:]...)
			break
		}
		if !strings.HasPrefix(a, "-") || a == "-" {
			pos = append(pos, a)
			continue
		}
		name := strings.TrimLeft(a, "-")
		if eq := strings.IndexByte(name, '='); eq >= 0 {
			flags = append(flags, a)
			continue
		}
		if f := fs.Lookup(name); f != nil {
			flags = append(flags, a)
			if _, isBool := f.Value.(interface{ IsBoolFlag() bool }); isBool {
				continue
			}
			// El valor del flag viene en el siguiente argumento.
			if i+1 < len(args) {
				flags = append(flags, args[i+1])
				i++
			}
			continue
		}
		// Flag desconocido: que Parse dé el error estándar.
		flags = append(flags, a)
	}
	return append(flags, pos...)
}

// pending es el comportamiento de los stubs (H0).
func (c *ctx) pending(name string) int {
	fmt.Fprintf(c.errOut, "prompt2site %s: pendiente de implementar (ver docs/PROGRESS.md)\n", name)
	return ExitError
}

func usage(w io.Writer) {
	fmt.Fprint(w, `prompt2site publica una carpeta de tu PC como sitio web.

Uso:
  prompt2site inspect <carpeta> [--json]     inspecciona y sugiere template
  prompt2site scaffold <carpeta> [--template T] [--force] [--json]  genera site/ con template
  prompt2site publish <carpeta> [flags]      publica una carpeta (sin --yes: muestra el resumen y sale con código 2)
  prompt2site status [--json]                estado de todos los sitios
  prompt2site logs <sitio> [--json]          últimos eventos de un sitio
  prompt2site stop <sitio> | --all           detiene y despublica
  prompt2site autostart on|off               registra o quita el inicio automático del demonio
  prompt2site doctor [--fix] [--json]        revisa requisitos; --fix descarga cloudflared
  prompt2site install-skill [--project <carpeta>]  copia las skills a los agentes detectados
  prompt2site mcp-serve                      servidor MCP (uso con agentes)
  prompt2site daemon                         uso interno: proceso de larga vida

Flags comunes:
  --json    salida JSON estable
  --help    esta ayuda

Códigos de salida: 0 éxito, 1 error, 2 requiere confirmación.
`)
}
