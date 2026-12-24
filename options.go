package main

import (
	"errors"
	"fmt"
	"strings"
)

// options is a parsed command line.
type options struct {
	help, version bool
	schemas       []string
	output        string
	base          string
	allowMissing  bool
	force         bool
}

// parseOptions reads the command line. Options and schemas can come in any
// order, and everything after "--" is a schema.
func parseOptions(args []string) (options, error) {
	var o options
	total := len(args)
	for len(args) > 0 {
		arg := args[0]
		args = args[1:]
		if arg == "--" {
			o.schemas = append(o.schemas, args...)
			break
		}
		if !strings.HasPrefix(arg, "-") {
			o.schemas = append(o.schemas, arg)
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
		case "--tree":
			flag = new(bool) // the default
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
	case len(o.schemas) == 0:
		return o, errors.New("no schema given")
	case o.output == "":
		return o, errors.New("no archive given, use -o FILE")
	case !strings.HasSuffix(strings.ToLower(o.output), ".zip"):
		return o, fmt.Errorf("the archive %q must end in .zip", o.output)
	}
	return o, nil
}
