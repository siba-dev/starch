package collect

import (
	"slices"
	"testing"
)

func TestParseLocation(t *testing.T) {
	for _, tt := range []struct {
		in       string
		local    bool
		portable bool
		paths    []string
	}{
		{"a.xsd", true, true, []string{"a.xsd"}},
		{"../b/a.xsd", true, true, []string{"../b/a.xsd"}},
		{"a%20b.xsd", true, true, []string{"a b.xsd", "a%20b.xsd"}},
		{"100%.xsd", true, true, []string{"100%.xsd"}},
		{"a.xsd#types", true, true, []string{"a.xsd", "a.xsd#types"}},
		{`..\b\a.xsd`, true, false, []string{"../b/a.xsd"}},
		{"/b/a.xsd", true, false, []string{"/b/a.xsd"}},
		{`\\server\share\a.xsd`, true, false, []string{"//server/share/a.xsd"}},
		{`C:\b\a.xsd`, true, false, []string{"C:/b/a.xsd"}},
		{"c:/b/a.xsd", true, false, []string{"c:/b/a.xsd"}},
		{"file:///b/a%20b.xsd", true, false, []string{"/b/a b.xsd"}},
		{"FILE:/b/a.xsd", true, false, []string{"/b/a.xsd"}},
		{"file://localhost/b/a.xsd", true, false, []string{"/b/a.xsd"}},
		{"file:///C:/b/a.xsd", true, false, []string{"C:/b/a.xsd"}},
		{`file://C:\b\a.xsd`, true, false, []string{"C:/b/a.xsd"}},
		{"file://server/share/a.xsd", true, false, []string{"//server/share/a.xsd"}},
		{"http://example.com/a.xsd", false, false, nil},
		{"HTTPS://example.com/a.xsd", false, false, nil},
		{"urn:example:a", false, false, nil},
	} {
		loc, local := parseLocation(tt.in)
		if local != tt.local || loc.portable != tt.portable || !slices.Equal(loc.paths, tt.paths) {
			t.Errorf("parseLocation(%q) = %+v, %v, want %+v", tt.in, loc, local, tt)
		}
	}
}
