// Command foulpapers is a terminal writing tool and editorial assistant
// built on the knowledge module. It annotates; it does not author.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/rsdoiel/foulpapers"
)

const usageText = `foulpapers - a writer's terminal application and editorial assistant

USAGE
  foulpapers [-version] [-help]

Foul Papers is at an early stage. Planned commands (not yet implemented):

  timeline    list story events in story time or narrative order
  check       report continuity problems
  pass        run an editorial pass: clarity, voice, structure, continuity
  compile     export a manuscript to Markdown or Fountain

Foul Papers annotates; it does not author.

EXIT STATUS
  0  success
  2  the command line is wrong (unknown flag or command)
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run is the testable body of main. It returns the process exit code.
func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("foulpapers", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() { fmt.Fprint(stderr, usageText) }
	showVersion := fs.Bool("version", false, "print the version and exit")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if *showVersion {
		fmt.Fprintf(stdout, "foulpapers %s\n", foulpapers.Version)
		return 0
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(stderr, "foulpapers: %q is unknown or not implemented yet\n", fs.Arg(0))
		return 2
	}
	fmt.Fprint(stdout, usageText)
	return 0
}
