package cli

import "flag"

// cmdDaemon implementa `selfhost daemon` (uso interno: proceso de larga vida).
func (c *ctx) cmdDaemon(args []string) int {
	fs := c.newFlagSet("daemon")
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return ExitOK
		}
		return ExitError
	}
	return c.pending("daemon")
}
