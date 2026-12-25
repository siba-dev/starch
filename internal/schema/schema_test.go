package schema

import (
	"slices"
	"strings"
	"testing"

	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/encoding/japanese"
)

func TestReferences(t *testing.T) {
	s, err := Parse([]byte(`<?xml version="1.0"?>
<!DOCTYPE xs:schema [ <!ENTITY dir "common"> ]>
<!-- <xs:include schemaLocation="comment.xsd"/> -->
<xs:schema xmlns:xs="http://www.w3.org/2001/XMLSchema" xmlns:o="urn:other">
  <xs:include schemaLocation="a.xsd"/>
  <xs:import namespace="urn:b=c"
             schemaLocation = '  &dir;/b&amp;c.xsd
             '></xs:import>
  <xs:import namespace="urn:nothing"/>
  <xs:import schemaLocation=""/>
  <xs:redefine o:schemaLocation="wrong.xsd" schemaLocation="d.xsd"/>
  <xs:override schemaLocation="e.xsd"/>
  <o:include schemaLocation="other.xsd"/>
  <xs:annotation><xs:appinfo><xs:include schemaLocation="example.xsd"/></xs:appinfo></xs:annotation>
</xs:schema>`))
	if err != nil {
		t.Fatal(err)
	}
	type ref struct {
		location string
		line     int
	}
	var got []ref
	for _, r := range s.References() {
		got = append(got, ref{r.Location, r.Line})
	}
	want := []ref{{"a.xsd", 5}, {"common/b&c.xsd", 7}, {"d.xsd", 11}, {"e.xsd", 12}}
	if !slices.Equal(got, want) {
		t.Errorf("references = %v, want %v", got, want)
	}
}

func TestParseErrors(t *testing.T) {
	for _, tt := range []struct{ name, raw, want string }{
		{"empty", "", "no root element"},
		{"text", "hello", "no root element"},
		{"cut off", `<schema xmlns="http://www.w3.org/2001/XMLSchema">`, "not valid XML"},
		{"two roots", `<schema xmlns="http://www.w3.org/2001/XMLSchema"/><a/>`, "more than one root"},
		{"other root", `<definitions/>`, "not an XSD"},
		{"no namespace", `<schema/>`, "not an XSD"},
		{"not UTF-8", "<schema xmlns=\"http://www.w3.org/2001/XMLSchema\"><!-- \xFC --></schema>", "UTF-8"},
		{"unknown encoding", `<?xml version="1.0" encoding="bogus"?><a/>`, `unsupported encoding "bogus"`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := Parse([]byte(tt.raw)); err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error = %v, want it to contain %q", err, tt.want)
			}
		})
	}
}

// Rewriting changes the location and nothing else, in every encoding.
func TestRewrite(t *testing.T) {
	source := func(encoding, text, location string) string {
		return "<?xml version='1.0' encoding='" + encoding + "'?>\r\n<!-- " + text + " -->\r\n" +
			"<schema  xmlns='http://www.w3.org/2001/XMLSchema' >\r\n\t<include\r\n schemaLocation='" + location + "' />\r\n" +
			"<import namespace='" + text + "' schemaLocation=\"keep.xsd\"/></schema>\r\n"
	}
	must := func(s string, err error) string {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	for _, tt := range []struct {
		name, declared, text string
		encode               func(string) string
	}{
		{"UTF-8", "UTF-8", "ü 漢字", func(s string) string { return s }},
		{"UTF-8 with BOM", "UTF-8", "ü 漢字", func(s string) string { return "\xEF\xBB\xBF" + s }},
		{"UTF-8 declared as UTF-16", "UTF-16", "ü 漢字", func(s string) string { return s }},
		{"UTF-16LE", "UTF-16", "ü 漢字", func(s string) string { return "\xFF\xFE" + must(utf16LE.NewEncoder().String(s)) }},
		{"UTF-16BE", "UTF-16", "ü 漢字", func(s string) string { return "\xFE\xFF" + must(utf16BE.NewEncoder().String(s)) }},
		{"UTF-16LE without BOM", "UTF-16LE", "ü 漢字", func(s string) string { return must(utf16LE.NewEncoder().String(s)) }},
		{"ISO-8859-1", "ISO-8859-1", "ü", func(s string) string { return must(charmap.ISO8859_1.NewEncoder().String(s)) }},
		{"windows-1252", "windows-1252", "ü €", func(s string) string { return must(charmap.Windows1252.NewEncoder().String(s)) }},
		{"Shift_JIS", "Shift_JIS", "漢字", func(s string) string { return must(japanese.ShiftJIS.NewEncoder().String(s)) }},
	} {
		t.Run(tt.name, func(t *testing.T) {
			raw := tt.encode(source(tt.declared, tt.text, `C:\old.xsd`))
			s, err := Parse([]byte(raw))
			if err != nil {
				t.Fatal(err)
			}
			same, err := s.Rewrite(nil)
			if err != nil || string(same) != raw {
				t.Errorf("without new locations = %q, %v, want the same file", same, err)
			}
			got, err := s.Rewrite(map[int]string{0: "../a'&b.xsd"})
			want := tt.encode(source(tt.declared, tt.text, "../a&apos;&amp;b.xsd"))
			if err != nil || string(got) != want {
				t.Errorf("rewritten = %q, %v, want %q", got, err, want)
			}
		})
	}
}

// A file with bytes that its encoding does not define can be kept, but not
// rewritten, because those bytes would change.
func TestRewriteUnclean(t *testing.T) {
	raw := "<?xml version='1.0' encoding='Shift_JIS'?><!-- \xFF -->" +
		"<schema xmlns='http://www.w3.org/2001/XMLSchema'><include schemaLocation='a.xsd'/></schema>"
	s, err := Parse([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	if got, err := s.Rewrite(nil); err != nil || string(got) != raw {
		t.Errorf("kept = %q, %v, want the same file", got, err)
	}
	if _, err := s.Rewrite(map[int]string{0: "b.xsd"}); err == nil {
		t.Error("rewriting succeeded, want an error")
	}
}
