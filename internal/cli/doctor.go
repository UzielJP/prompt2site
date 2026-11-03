package cli

import (
	"flag"
	"fmt"

	"selfhost/internal/doctor"
)

// cmdDoctor implementa `selfhost doctor [--fix]`.
func (c *ctx) cmdDoctor(args []string) int {
	fix := false
	fs := c.newFlagSet("doctor")
	fs.BoolVar(&fix, "fix", false, "descarga cloudflared si falta")
	if err := fs.Parse(reorderArgs(fs, args)); err != nil {
		if err == flag.ErrHelp {
			return ExitOK
		}
		return ExitError
	}

	checks := doctor.Run()
	if fix {
		if _, err := doctor.Fix(); err == nil {
			// Re-revisar todo después del arreglo.
			checks = doctor.Run()
		} else {
			fmt.Fprintf(c.errOut, "selfhost doctor --fix: %v\n", err)
		}
	}

	allOK := true
	for _, ch := range checks {
		if ch.Status == "error" {
			allOK = false
		}
	}

	if c.json {
		c.outputJSON(map[string]any{"checks": checks, "ok": allOK})
	} else {
		for _, ch := range checks {
			icon := "ok"
			switch ch.Status {
			case "warn":
				icon = "aviso"
			case "error":
				icon = "FALTA"
			}
			line := fmt.Sprintf("[%s] %s", icon, ch.Name)
			if ch.Detail != "" {
				line += ": " + ch.Detail
			}
			fmt.Fprintln(c.out, line)
		}
		if !allOK && !fix {
			fmt.Fprintln(c.errOut, "selfhost doctor: faltan requisitos; probá `selfhost doctor --fix`.")
		}
	}
	if !allOK {
		return ExitError
	}
	return ExitOK
}
