// Command technes keeps skills with their reasons, in a workspace that follows
// the technes profile.
package main

import (
	"os"

	"github.com/nodelogicau/technes-cli/internal/cli"
)

func main() { os.Exit(cli.Execute(os.Args[1:], cli.System())) }
