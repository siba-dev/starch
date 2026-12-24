// Package collect follows the references in XSD files and gathers the files
// they lead to.
package collect

import (
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/siba-dev/starch/internal/schema"
)

// A File is one schema to save.
type File struct {
	Path   string // absolute, spelled as on disk
	Schema *schema.Schema
	Links  []Link // one for each of the schema's references, in the same order
}

// A Link says where a reference leads.
type Link struct {
	Target *File // nil if the reference stays as it is
	// Path is the reference as a relative path with forward slashes. It is
	// empty if the reference is no such path, so it cannot work from an archive.
	Path string
}

// A Problem is a warning or an error about a file.
type Problem struct {
	Path string
	Line int // 0 if the problem is not on one line
	Text string
}

// A Result is what Files gathered.
type Result struct {
	Files    []*File // the main schemas first
	Warnings []Problem
	Errors   []Problem // if there are any, Files is incomplete
}

// Files gathers the main schemas and every local file they reference, directly
// or not. It keeps going after an error, to report all of them at once.
func Files(mains []string, allowMissing bool) Result {
	c := collector{names: names{}, files: map[string]*File{}}
	for _, main := range mains {
		p, err := c.names.absolute(main)
		if err == nil {
			_, err = os.Stat(p)
		}
		if err != nil {
			c.Errors = append(c.Errors, Problem{Path: main, Text: reason(err)})
			continue
		}
		c.add(p)
	}
	// add appends to Files while this loop runs.
	for i := 0; i < len(c.Files); i++ {
		c.follow(c.Files[i], allowMissing)
	}
	return c.Result
}

type collector struct {
	Result
	names names
	files map[string]*File // by File.Path
}

// add returns the file at p, reading it if it is new.
func (c *collector) add(p string) *File {
	if f, ok := c.files[p]; ok {
		return f
	}
	f := &File{Path: p}
	c.files[p] = f
	raw, err := os.ReadFile(p)
	if err != nil {
		c.Errors = append(c.Errors, Problem{Path: p, Text: reason(err)})
		return f
	}
	if f.Schema, err = schema.Parse(raw); err != nil {
		c.Errors = append(c.Errors, Problem{Path: p, Text: err.Error()})
		return f
	}
	c.Files = append(c.Files, f)
	return f
}

// follow sets f.Links and adds the files they lead to.
func (c *collector) follow(f *File, allowMissing bool) {
	for _, ref := range f.Schema.References() {
		problem := Problem{Path: f.Path, Line: ref.Line}
		var link Link
		loc, local := parseLocation(ref.Location)
		if !local {
			problem.Text = fmt.Sprintf("%s is not a local file, reference left unchanged", ref.Location)
			c.Warnings = append(c.Warnings, problem)
		} else if p, slash, ok := loc.find(f.Path); ok {
			link.Target = c.add(c.names.onDisk(p))
			if loc.portable {
				link.Path = slash
			}
		} else if allowMissing {
			problem.Text = fmt.Sprintf("missing file %s, reference left unchanged", ref.Location)
			c.Warnings = append(c.Warnings, problem)
		} else {
			problem.Text = fmt.Sprintf("missing file %s", ref.Location)
			c.Errors = append(c.Errors, problem)
		}
		f.Links = append(f.Links, link)
	}
}

// reason is the error without the operation and path that os adds to it.
func reason(err error) string {
	if pathErr, ok := errors.AsType[*fs.PathError](err); ok {
		err = pathErr.Err
	}
	if errors.Is(err, fs.ErrNotExist) {
		return "no such file"
	}
	return err.Error()
}
