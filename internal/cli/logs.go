package cli

import (
	"flag"
	"fmt"
	"net/url"
)

type logEvent struct {
	TS  string `json:"ts"`
	Msg string `json:"msg"`
}

// cmdLogs implementa `prompt2site logs <sitio>`.
func (c *ctx) cmdLogs(args []string) int {
	fs := c.newFlagSet("logs")
	if err := fs.Parse(reorderArgs(fs, args)); err != nil {
		if err == flag.ErrHelp {
			return ExitOK
		}
		return ExitError
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(c.errOut, "prompt2site logs: se espera un sitio")
		return ExitError
	}
	client, err := c.ensureDaemon()
	if err != nil {
		fmt.Fprintf(c.errOut, "prompt2site logs: %v\n", err)
		return ExitError
	}
	var out struct {
		Events []logEvent `json:"events"`
	}
	path := "/logs?name=" + url.QueryEscape(fs.Arg(0))
	if _, err := client.do("GET", path, nil, &out); err != nil {
		fmt.Fprintf(c.errOut, "prompt2site logs: %v\n", err)
		return ExitError
	}
	if c.json {
		c.outputJSON(out)
		return ExitOK
	}
	for _, ev := range out.Events {
		fmt.Fprintf(c.out, "%s %s\n", ev.TS, ev.Msg)
	}
	return ExitOK
}
