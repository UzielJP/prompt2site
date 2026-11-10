// Command prompt2site publishes a folder from your own computer as a website.
package main

import (
	"os"

	"prompt2site/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
