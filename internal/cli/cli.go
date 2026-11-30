// Package cli implements the informational command-line interface.
package cli

import (
	"fmt"
	"io"
)

// Run handles help and version requests and reports whether the invocation
// was consumed. When it returns false the caller starts the GUI.
func Run(args []string, product, version string, stdout io.Writer) bool {
	if len(args) == 0 {
		return false
	}

	switch args[0] {
	case "help", "-h", "--help":
		printHelp(stdout, product)
		return true
	case "version", "-V", "--version":
		fmt.Fprintf(stdout, "%s %s\n", product, version)
		return true
	}

	return false
}

func printHelp(w io.Writer, product string) {
	fmt.Fprintf(w, `Usage:
  %[1]s [flags]

Flags:
  -h, --help      Show this help
  -V, --version   Show the version

Run %[1]s without flags to open the terminal window.
`, product)
}
