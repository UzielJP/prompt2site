// Command selfhost publishes a folder from your own computer as a website.
package main

import (
	"os"

	"selfhost/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
