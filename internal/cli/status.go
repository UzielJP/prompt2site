package cli

import "flag"

// cmdStatus implementa `selfhost status`.
func (c *ctx) cmdStatus(args []string) int {
	fs := c.newFlagSet("status")
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return ExitOK
		}
		return ExitError
	}
	return c.pending("status")
}
