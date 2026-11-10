package cli

import (
	"flag"
	"fmt"
	"os"

	"prompt2site/internal/autostart"
)

// cmdAutostart implementa `prompt2site autostart on|off`.
func (c *ctx) cmdAutostart(args []string) int {
	fs := c.newFlagSet("autostart")
	if err := fs.Parse(reorderArgs(fs, args)); err != nil {
		if err == flag.ErrHelp {
			return ExitOK
		}
		return ExitError
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(c.errOut, "prompt2site autostart: se espera on u off")
		return ExitError
	}
	exe, err := os.Executable()
	if err != nil {
		fmt.Fprintf(c.errOut, "prompt2site autostart: %v\n", err)
		return ExitError
	}
	switch fs.Arg(0) {
	case "on":
		if err := autostart.New().Install(exe); err != nil {
			fmt.Fprintf(c.errOut, "prompt2site autostart: %v\n", err)
			return ExitError
		}
		if c.json {
			c.outputJSON(map[string]any{"autostart": true})
		} else {
			fmt.Fprintln(c.out, "Inicio automático activado.")
		}
		return ExitOK
	case "off":
		if err := autostart.New().Remove(); err != nil {
			fmt.Fprintf(c.errOut, "prompt2site autostart: %v\n", err)
			return ExitError
		}
		if c.json {
			c.outputJSON(map[string]any{"autostart": false})
		} else {
			fmt.Fprintln(c.out, "Inicio automático desactivado.")
		}
		return ExitOK
	default:
		fmt.Fprintln(c.errOut, "prompt2site autostart: se espera on u off")
		return ExitError
	}
}
