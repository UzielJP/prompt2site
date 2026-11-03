package cli

import "flag"

// cmdDoctor implementa `selfhost doctor`.
func (c *ctx) cmdDoctor(args []string) int {
	fs := c.newFlagSet("doctor")
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return ExitOK
		}
		return ExitError
	}
	return c.pending("doctor")
}
