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
		{"unknown argument", []string{"--bogus"}, exitUsage, "", `starch: unknown argument "--bogus"`},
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
