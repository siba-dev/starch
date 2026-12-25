package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	tests := []struct {
		name   string
		args   []string
		code   int
		stdout string // expected start of stdout; empty means no output
		stderr string // the same for stderr
	}{
		{"short help", []string{"-h"}, exitOK, "starch (schema-to-archive)", ""},
		{"help", []string{"--help"}, exitOK, "starch (schema-to-archive)", ""},
		{"version", []string{"--version"}, exitOK, "starch " + version() + "\n", ""},
		{"no arguments", nil, exitUsage, "", "starch (schema-to-archive)"},
		{"help with a schema", []string{"a.xsd", "-h"}, exitOK, "starch (schema-to-archive)", ""},
		{"version with extra", []string{"--version", "extra"}, exitUsage, "", "starch: --version cannot be combined"},
		{"unknown option", []string{"--bogus"}, exitUsage, "", `starch: unknown option "--bogus"`},
		{"value for a flag", []string{"--force=yes"}, exitUsage, "", "starch: --force takes no value"},
		{"no value", []string{"a.xsd", "-o"}, exitUsage, "", "starch: -o needs a value"},
		{"empty base", []string{"a.xsd", "--base="}, exitUsage, "", "starch: --base needs a value"},
		{"no schema", []string{"-o", "a.zip"}, exitUsage, "", "starch: no schema given"},
		{"two schemas", []string{"a.xsd", "b.xsd", "-o", "a.zip"}, exitUsage, "", "starch: only one schema can be given"},
		{"no archive", []string{"a.xsd"}, exitUsage, "", "starch: no archive given"},
		{"other archive type", []string{"a.xsd", "-o", "a.rar"}, exitUsage, "", `starch: the archive "a.rar" must end in .zip, .tar.gz or .tgz`},
		{"plain tar", []string{"a.xsd", "-o", "a.tar"}, exitUsage, "", `starch: the archive "a.tar" must end in`},
		{"two modes", []string{"a.xsd", "-o", "a.zip", "--flat", "--tree"}, exitUsage, "", "starch: --flat and --tree cannot be combined"},
		{"value for a mode", []string{"a.xsd", "-o", "a.zip", "--flat=yes"}, exitUsage, "", "starch: --flat takes no value"},
		{"flat with a base", []string{"a.xsd", "-o", "a.zip", "-b", ".", "--flat"}, exitUsage, "", "starch: --base cannot be combined with --flat"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if code := run(tt.args, &stdout, &stderr); code != tt.code {
				t.Errorf("exit code = %d, want %d", code, tt.code)
			}
			checkOutput(t, "stdout", stdout.String(), tt.stdout)
			checkOutput(t, "stderr", stderr.String(), tt.stderr)
		})
	}
}

func checkOutput(t *testing.T, name, got, want string) {
	t.Helper()
	if want == "" && got != "" {
		t.Errorf("%s = %q, want nothing", name, got)
	}
	if !strings.HasPrefix(got, want) {
		t.Errorf("%s = %q, want it to start with %q", name, got, want)
	}
}
