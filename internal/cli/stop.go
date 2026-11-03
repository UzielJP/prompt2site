package cli

import "flag"

// cmdStop implementa `selfhost stop`.
func (c *ctx) cmdStop(args []string) int {
	fs := c.newFlagSet("stop")
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return ExitOK
		}
		return ExitError
	}
	return c.pending("stop")
}
