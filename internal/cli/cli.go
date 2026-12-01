// Package cli implements the informational command-line interface.
package cli

import (
	"fmt"
	"io"
	"os"
)

// Options carries the values the informational commands print.
type Options struct {
	Product    string
	Version    string
	ConfigFile string
	Themes     []string
}

// Run handles help, version and theme listing. It reports whether the
// invocation was consumed and, if so, the exit code the process should use.
func Run(args []string, opts Options, stdout, stderr io.Writer) (code int, handled bool) {
	if len(args) == 0 {
		return 0, false
	}

	switch args[0] {
	case "help", "-h", "--help":
		printHelp(stdout, opts)
		return 0, true
	case "version", "-V", "--version":
		fmt.Fprintf(stdout, "%s %s\n", opts.Product, opts.Version)
		return 0, true
	case "themes":
		for _, name := range opts.Themes {
			fmt.Fprintln(stdout, name)
		}
		return 0, true
	}

	fmt.Fprintf(stderr, "unknown argument: %s\n\n", args[0])
	printUsage(stderr, opts.Product)
	return 2, true
}

func printUsage(w io.Writer, product string) {
	fmt.Fprintf(w, `Usage:
  %[1]s [flags]
  %[1]s themes

Flags:
  -h, --help      Show this help
  -V, --version   Show the version

Commands:
  themes          List theme names, Default first, one per line
  help            Show this help
  version         Show the version
`, product)
}

func printHelp(w io.Writer, opts Options) {
	printUsage(w, opts.Product)

	fmt.Fprintf(w, "\nConfiguration:\n  %s\n", describeConfig(opts.ConfigFile))
	fmt.Fprintf(w, "\nRun %s without arguments to open the terminal window.\n", opts.Product)
}

func describeConfig(path string) string {
	if path == "" {
		return "unavailable"
	}
	if _, err := os.Stat(path); err != nil {
		if os.IsNotExist(err) {
			return path + " (not found)"
		}
		return path + " (unreadable)"
	}
	return path + " (exists)"
}
