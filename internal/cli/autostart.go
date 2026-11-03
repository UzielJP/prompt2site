package cli

import "flag"

// cmdAutostart implementa `selfhost autostart on|off`.
func (c *ctx) cmdAutostart(args []string) int {
	fs := c.newFlagSet("autostart")
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return ExitOK
		}
		return ExitError
	}
	return c.pending("autostart")
}
