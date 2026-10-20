// Command foulpapers is a terminal writing tool and editorial assistant
// built on the knowledge module. It annotates; it does not author.
package main

import (
	"os"

	"github.com/rsdoiel/foulpapers/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
