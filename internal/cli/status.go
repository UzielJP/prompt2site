package cli

import (
	"flag"
	"fmt"
)

// cmdStatus implementa `prompt2site status`.
func (c *ctx) cmdStatus(args []string) int {
	fs := c.newFlagSet("status")
	if err := fs.Parse(reorderArgs(fs, args)); err != nil {
		if err == flag.ErrHelp {
			return ExitOK
		}
		return ExitError
	}
	client, err := c.ensureDaemon()
	if err != nil {
		fmt.Fprintf(c.errOut, "prompt2site status: %v\n", err)
		return ExitError
	}
	var st statusResp
	if _, err := client.do("GET", "/status", nil, &st); err != nil {
		fmt.Fprintf(c.errOut, "prompt2site status: %v\n", err)
		return ExitError
	}
	if c.json {
		c.outputJSON(st)
		return ExitOK
	}
	if len(st.Sites) == 0 {
		fmt.Fprintln(c.out, "No hay sitios publicados.")
		return ExitOK
	}
	fmt.Fprintf(c.out, "%-16s %-8s %-7s %-42s %s\n", "SITIO", "MODO", "PUERTO", "URL", "ESTADO")
	for _, s := range st.Sites {
		estado := s.Status
		if s.Status == "running" && s.PublicURL != "" {
			if s.Healthy {
				estado = "online"
			} else {
				estado = "recuperando"
			}
		}
		fmt.Fprintf(c.out, "%-16s %-8s %-7d %-42s %s\n", s.Name, s.Mode, s.Port, s.PublicURL, estado)
	}
	return ExitOK
}
