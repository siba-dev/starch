package layout

import "testing"

func TestLocation(t *testing.T) {
	for _, tt := range []struct{ folder, target, want string }{
		{".", "a.xsd", "a.xsd"},
		{".", "b/a.xsd", "b/a.xsd"},
		{"b", "b/a.xsd", "a.xsd"},
		{"b/c", "b/d/a.xsd", "../d/a.xsd"},
		{"b/c", "a.xsd", "../../a.xsd"},
		{"b", "b/b/a.xsd", "b/a.xsd"},
		{"b", "bc/ü 100%#.xsd", "../bc/%C3%BC%20100%25%23.xsd"},
		{".", "a:b.xsd", "./a:b.xsd"},
	} {
		if got := location(tt.folder, tt.target); got != tt.want {
			t.Errorf("location(%q, %q) = %q, want %q", tt.folder, tt.target, got, tt.want)
		}
	}
}
