package cli

import (
	"flag"
	"fmt"
)

// cmdStop implementa `prompt2site stop <sitio>` y `prompt2site stop --all`.
func (c *ctx) cmdStop(args []string) int {
	all := false
	fs := c.newFlagSet("stop")
	fs.BoolVar(&all, "all", false, "detener todos los sitios")
	if err := fs.Parse(reorderArgs(fs, args)); err != nil {
		if err == flag.ErrHelp {
			return ExitOK
		}
		return ExitError
	}
	name := ""
	if fs.NArg() > 0 {
		name = fs.Arg(0)
	}
	if !all && name == "" {
		fmt.Fprintln(c.errOut, "prompt2site stop: se espera un sitio o --all")
		return ExitError
	}
	client, err := c.ensureDaemon()
	if err != nil {
		fmt.Fprintf(c.errOut, "prompt2site stop: %v\n", err)
		return ExitError
	}
	var resp struct {
		Stopped []string `json:"stopped"`
	}
	if _, err := client.do("POST", "/stop", map[string]any{"name": name, "all": all}, &resp); err != nil {
		fmt.Fprintf(c.errOut, "prompt2site stop: %v\n", err)
		return ExitError
	}
	if c.json {
		c.outputJSON(resp)
		return ExitOK
	}
	for _, n := range resp.Stopped {
		fmt.Fprintf(c.out, "Detenido: %s\n", n)
	}
	return ExitOK
}
