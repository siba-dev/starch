package main

import (
	"reflect"
	"testing"

	"github.com/siba-dev/starch/internal/archive"
)

func TestParseOptions(t *testing.T) {
	for _, tt := range []struct {
		args []string
		want options
	}{
		{[]string{"a.xsd", "-o", "x.zip", "--force"}, options{schema: "a.xsd", force: true, output: "x.zip", mode: modeTree, format: archive.Zip}},
		{[]string{"--output=x=y.ZIP", "--base=dir", "--tree", "a.xsd"}, options{schema: "a.xsd", output: "x=y.ZIP", base: "dir", mode: modeTree, format: archive.Zip}},
		{[]string{"-ox.zip", "-b", "dir", "--force", "--allow-missing", "--", "-a.xsd"},
			options{schema: "-a.xsd", output: "x.zip", base: "dir", force: true, allowMissing: true, mode: modeTree, format: archive.Zip}},
		{[]string{"a.xsd", "--exact", "-o", "x.tar.gz"}, options{schema: "a.xsd", output: "x.tar.gz", mode: modeExact, format: archive.Zip}},
		{[]string{"a.xsd", "--flat", "--flat", "-o", "x.TGZ"}, options{schema: "a.xsd", output: "x.TGZ", mode: modeFlat, format: archive.Zip}},
		{[]string{"a.xsd", "--focused", "-bdir", "-o", "x.zip"}, options{schema: "a.xsd", output: "x.zip", base: "dir", mode: modeFocused, format: archive.Zip}},
	} {
		if got, err := parseOptions(tt.args); err != nil || !reflect.DeepEqual(got, tt.want) {
			t.Errorf("parseOptions(%q) = %+v, %v, want %+v", tt.args, got, err, tt.want)
		}
	}
}

func TestOutputName(t *testing.T) {
	for _, tt := range []struct {
		schema string
		args   []string
		want   string
	}{
		{"order.xsd", nil, "order.zip"},
		{"order.xsd", []string{"--format", "tar.gz"}, "order.tar.gz"},
		{"orders/v1/Order.XSD", nil, "Order.zip"},
		{"../order.v2.xsd", nil, "order.v2.zip"},
		{"order.xml", nil, "order.zip"},
		{"order.v2", nil, "order.zip"},
		{"order", nil, "order.zip"},
		{".xsd", nil, ".xsd.zip"},
		{"order.xsd", []string{"-o", "out"}, "out.zip"},
		{"order.xsd", []string{"-o", "v1.0/out", "--format=TAR.GZ"}, "v1.0/out.tar.gz"},
		{"order.xsd", []string{"-o", "out.tar.gz"}, "out.tar.gz"},
		{"order.xsd", []string{"-o", "out.zip", "--format", "tar.gz"}, "out.zip"},
		{"order.xsd", []string{"-o", "out.bin"}, "out.bin"},
	} {
		o, err := parseOptions(append(tt.args, tt.schema))
		if err != nil || o.output != tt.want {
			t.Errorf("parseOptions(%q, %q): output = %q, %v, want %q", tt.args, tt.schema, o.output, err, tt.want)
		}
	}
}
