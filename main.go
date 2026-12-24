// Command starch (schema-to-archive) saves XSD files and the local files they
// reference in one archive.
package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime/debug"

	"github.com/siba-dev/starch/internal/archive"
	"github.com/siba-dev/starch/internal/collect"
	"github.com/siba-dev/starch/internal/layout"
)

// Exit codes.
const (
	exitOK     = 0
	exitFailed = 1
	exitUsage  = 2 // wrong options
)

const usage = `starch (schema-to-archive) saves XSD files and the local files they reference
in one archive.

Usage:
  starch SCHEMA... -o FILE [options]

Options:
  -o, --output FILE   archive to write, ending in .zip (required)
  -b, --base DIR      folder that becomes the top of the archive
                      (default: the deepest folder that contains all files)
      --tree          keep the folders and fix paths that would break (default)
      --allow-missing write the archive even if referenced files are missing
      --force         replace an existing archive
      --version       show the version
  -h, --help          show this help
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
	o, err := parseOptions(args)
	switch {
	case err != nil:
		fmt.Fprintf(stderr, "starch: %v\nRun starch --help for details.\n", err)
		return exitUsage
	case o.help:
		fmt.Fprint(stdout, usage)
		return exitOK
	case o.version:
		fmt.Fprintln(stdout, "starch", version())
		return exitOK
	}

	count, ok := save(o, printer{stderr})
	if !ok {
		return exitFailed
	}
	files := "files"
	if count == 1 {
		files = "file"
	}
	fmt.Fprintf(stdout, "Saved %d %s in %s\n", count, files, o.output)
	return exitOK
}

// save writes the archive and returns the number of files in it. If it fails,
// it has printed why.
func save(o options, p printer) (count int, ok bool) {
	if err := archive.Check(o.output, o.force); err != nil {
		p.print("", err)
		return 0, false
	}

	collected := collect.Files(o.schemas, o.allowMissing)
	p.problems("warning: ", collected.Warnings)
	p.problems("", collected.Errors)
	if len(collected.Errors) > 0 {
		return 0, false
	}

	base, err := baseFolder(o.base, collected.Files)
	if err != nil {
		p.print("", err)
		return 0, false
	}
	names, outside := layout.Tree(collected.Files, base)
	for _, f := range outside {
		p.print("", fmt.Sprintf("%s: outside the base folder %s", display(f.Path), o.base))
	}
	if len(outside) > 0 {
		return 0, false
	}

	var entries []archive.Entry
	for _, f := range collected.Files {
		data, err := f.Schema.Rewrite(names.Locations(f))
		if err != nil {
			p.print("", fmt.Sprintf("%s: %v", display(f.Path), err))
			return 0, false
		}
		entries = append(entries, archive.Entry{Name: names[f], Data: data})
	}
	if err := archive.Write(o.output, entries, o.force); err != nil {
		p.print("", err)
		return 0, false
	}
	return len(entries), true
}

// baseFolder returns the folder given with --base, or the deepest one that
// contains all files.
func baseFolder(given string, files []*collect.File) (string, error) {
	if given == "" {
		return layout.CommonFolder(files)
	}
	info, err := os.Stat(given)
	if err != nil {
		return "", fmt.Errorf("base folder: %w", err)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("base folder: %s is not a folder", given)
	}
	return collect.Absolute(given)
}

// A printer writes messages for the user.
type printer struct{ w io.Writer }

func (p printer) print(prefix string, message any) {
	fmt.Fprintf(p.w, "starch: %s%v\n", prefix, message)
}

func (p printer) problems(prefix string, problems []collect.Problem) {
	for _, problem := range problems {
		place := display(problem.Path)
		if problem.Line > 0 {
			place = fmt.Sprintf("%s:%d", place, problem.Line)
		}
		p.print(prefix, place+": "+problem.Text)
	}
}

// display shortens a path in the current folder to a relative one.
func display(p string) string {
	if wd, err := collect.Absolute("."); err == nil {
		if rel, err := filepath.Rel(wd, p); err == nil && filepath.IsLocal(rel) {
			return rel
		}
	}
	return p
}

// version is the version Go recorded in the binary, or "(devel)" if there is none.
func version() string {
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "(devel)"
}
