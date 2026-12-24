// Command starch (schema-to-archive) collects XSD files and the local files they reference into one archive.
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

const usage = `starch saves XSD files and the local files they reference in one archive.

Usage:
  starch --version    show the version
  starch --help       show this help (also -h)

This is an early version: it cannot write archives yet.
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
