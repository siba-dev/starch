package main

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/siba-dev/starch/internal/archive"
)

// The modes, named by their flags.
const (
	modeTree    = "--tree" // the default
	modeExact   = "--exact"
	modeFlat    = "--flat"
	modeFocused = "--focused"
)

// options is a parsed command line.
type options struct {
	help, version bool
	schema        string
	output        string
	base          string
	mode          string
	allowMissing  bool
	force         bool
}

// parseOptions reads the command line. Options and the schema can come in any
// order, and nothing after "--" is an option.
func parseOptions(args []string) (options, error) {
	var o options
	var schemas []string
	total := len(args)
	for len(args) > 0 {
		arg := args[0]
		args = args[1:]
		if arg == "--" {
			schemas = append(schemas, args...)
			break
		}
		if !strings.HasPrefix(arg, "-") {
			schemas = append(schemas, arg)
			continue
		}

		// Split --output=FILE and -oFILE.
		name, value, hasValue := strings.Cut(arg, "=")
		if !strings.HasPrefix(arg, "--") && len(arg) > 2 {
			name, value, hasValue = arg[:2], arg[2:], true
		}

		var text *string
		var flag *bool
		switch name {
		case "-h", "--help":
			flag = &o.help
		case "--version":
			flag = &o.version
		case "-o", "--output":
			text = &o.output
		case "-b", "--base":
			text = &o.base
		case modeTree, modeExact, modeFlat, modeFocused:
			if o.mode != "" && o.mode != name {
				return o, fmt.Errorf("%s and %s cannot be combined", o.mode, name)
			}
			o.mode = name
			flag = new(bool) // only to refuse a value
		case "--allow-missing":
			flag = &o.allowMissing
		case "--force":
			flag = &o.force
		default:
			return o, fmt.Errorf("unknown option %q", arg)
		}
		if flag != nil {
			if hasValue {
				return o, fmt.Errorf("%s takes no value", name)
			}
			*flag = true
			continue
		}
		if !hasValue && len(args) > 0 {
			value, args = args[0], args[1:]
		}
		if value == "" {
			return o, fmt.Errorf("%s needs a value", name)
		}
		*text = value
	}

	switch {
	case o.help:
		return o, nil
	case o.version:
		if total > 1 {
			return o, errors.New("--version cannot be combined with anything else")
		}
		return o, nil
	case len(schemas) == 0:
		return o, errors.New("no schema given")
	case len(schemas) > 1:
		return o, fmt.Errorf("only one schema can be given, not %d", len(schemas))
	}
	o.schema = schemas[0]
	if o.output == "" {
		o.output = defaultOutput(o.schema)
	}
	switch {
	case !archive.Supported(o.output):
		return o, fmt.Errorf("the archive %q must end in .zip, .tar.gz or .tgz", o.output)
	case o.mode == modeFlat && o.base != "":
		return o, errors.New("--base cannot be combined with --flat, which keeps no folders")
	case o.mode == "":
		o.mode = modeTree
	}
	return o, nil
}

// defaultOutput names a zip archive in the current folder after the schema,
// with .zip instead of its ending.
func defaultOutput(schema string) string {
	name := filepath.Base(schema)
	if stem := strings.TrimSuffix(name, filepath.Ext(name)); stem != "" {
		name = stem
	}
	return name + ".zip"
}
