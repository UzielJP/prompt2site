package cli

import "flag"

// cmdInstallSkill implementa `selfhost install-skill`.
func (c *ctx) cmdInstallSkill(args []string) int {
	fs := c.newFlagSet("install-skill")
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return ExitOK
		}
		return ExitError
	}
	return c.pending("install-skill")
}
