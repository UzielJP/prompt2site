package cli

import "flag"

// cmdPublish implementa `selfhost publish`.
func (c *ctx) cmdPublish(args []string) int {
	fs := c.newFlagSet("publish")
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return ExitOK
		}
		return ExitError
	}
	return c.pending("publish")
}
