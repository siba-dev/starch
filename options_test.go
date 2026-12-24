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
		{[]string{"a.xsd", "-o", "x.zip", "b.xsd"}, options{schemas: []string{"a.xsd", "b.xsd"}, output: "x.zip"}},
		{[]string{"--output=x=y.ZIP", "--base=dir", "--tree", "a.xsd"}, options{schemas: []string{"a.xsd"}, output: "x=y.ZIP", base: "dir"}},
		{[]string{"-ox.zip", "-b", "dir", "--force", "--allow-missing", "--", "-a.xsd", "--force"},
			options{schemas: []string{"-a.xsd", "--force"}, output: "x.zip", base: "dir", force: true, allowMissing: true}},
	} {
		if got, err := parseOptions(tt.args); err != nil || !reflect.DeepEqual(got, tt.want) {
			t.Errorf("parseOptions(%q) = %+v, %v, want %+v", tt.args, got, err, tt.want)
		}
	}
}
