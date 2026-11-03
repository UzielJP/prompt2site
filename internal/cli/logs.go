package cli

import "flag"

// cmdLogs implementa `selfhost logs`.
func (c *ctx) cmdLogs(args []string) int {
	fs := c.newFlagSet("logs")
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return ExitOK
		}
		return ExitError
	}
	return c.pending("logs")
}
