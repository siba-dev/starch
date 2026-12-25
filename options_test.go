package main

import (
	"reflect"
	"testing"
)

func TestParseOptions(t *testing.T) {
	for _, tt := range []struct {
		args []string
		want options
	}{
		{[]string{"a.xsd", "-o", "x.zip", "--force"}, options{schema: "a.xsd", force: true, output: "x.zip", mode: modeTree}},
		{[]string{"--output=x=y.ZIP", "--base=dir", "--tree", "a.xsd"}, options{schema: "a.xsd", output: "x=y.ZIP", base: "dir", mode: modeTree}},
		{[]string{"-ox.zip", "-b", "dir", "--force", "--allow-missing", "--", "-a.xsd"},
			options{schema: "-a.xsd", output: "x.zip", base: "dir", force: true, allowMissing: true, mode: modeTree}},
		{[]string{"a.xsd", "--exact", "-o", "x.tar.gz"}, options{schema: "a.xsd", output: "x.tar.gz", mode: modeExact}},
		{[]string{"a.xsd", "--flat", "--flat", "-o", "x.TGZ"}, options{schema: "a.xsd", output: "x.TGZ", mode: modeFlat}},
		{[]string{"a.xsd", "--focused", "-bdir", "-o", "x.zip"}, options{schema: "a.xsd", output: "x.zip", base: "dir", mode: modeFocused}},
	} {
		if got, err := parseOptions(tt.args); err != nil || !reflect.DeepEqual(got, tt.want) {
			t.Errorf("parseOptions(%q) = %+v, %v, want %+v", tt.args, got, err, tt.want)
		}
	}
}

func TestDefaultOutput(t *testing.T) {
	for schema, want := range map[string]string{
		"order.xsd":           "order.zip",
		"orders/v1/Order.XSD": "Order.zip",
		"../order.v2.xsd":     "order.v2.zip",
		"order.xml":           "order.zip",
		"order.v2":            "order.zip",
		"order":               "order.zip",
		".xsd":                ".xsd.zip",
	} {
		if o, err := parseOptions([]string{schema}); err != nil || o.output != want {
			t.Errorf("parseOptions(%q): output = %q, %v, want %q", schema, o.output, err, want)
		}
	}
}
