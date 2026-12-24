// Command starch (schema-to-archive) is a command line tool for XSD files.
package main

import (
	"fmt"
	"io"
	"os"
	"runtime/debug"
)

// Exit codes.
const (
	exitOK    = 0
	exitUsage = 2 // wrong options
)

const usage = `starch (schema-to-archive) is a command line tool for XSD files.

Usage:
  starch --version    show the version
  starch --help       show this help (also -h)

This version only shows its version and this help.
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run handles the command line and returns the exit code.
func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return exitUsage
	}
	switch args[0] {
	case "-h", "--help":
		fmt.Fprint(stdout, usage)
		return exitOK
	case "--version":
		fmt.Fprintln(stdout, "starch", version())
		return exitOK
	default:
		fmt.Fprintf(stderr, "starch: unknown argument %q\nRun starch --help for details.\n", args[0])
		return exitUsage
	}
}

// version is the version Go recorded in the binary, or "(devel)" if there is none.
func version() string {
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "(devel)"
}
