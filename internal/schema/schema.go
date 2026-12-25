// Package schema finds the references in an XSD file and rewrites their paths.
package schema

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"
)

const namespace = "http://www.w3.org/2001/XMLSchema"

// A Reference is an include, import, redefine or override that has a
// schemaLocation.
type Reference struct {
	Location string // the schemaLocation, with entities resolved and spaces trimmed
	Line     int    // the line the schemaLocation is on, counted from 1

	start, end int // where the raw value is in Schema.text
}

// A Schema is a parsed XSD file.
type Schema struct {
	raw  []byte
	text string // raw as UTF-8, without the byte order mark
	enc  charset
	refs []Reference
}

// Parse reads an XSD file. It fails if raw is not well-formed XML or its root
// is not an XSD schema.
func Parse(raw []byte) (*Schema, error) {
	enc, err := detect(raw)
	if err != nil {
		return nil, err
	}
	text, err := enc.decode(raw)
	if err != nil {
		return nil, fmt.Errorf("not valid %s: %w", enc.name, err)
	}
	s := &Schema{raw: raw, text: text, enc: enc}
	if err := s.findReferences(); err != nil {
		return nil, err
	}
	return s, nil
}

// References returns the references in the order they appear.
func (s *Schema) References() []Reference { return s.refs }

func (s *Schema) findReferences() error {
	d := xml.NewDecoder(strings.NewReader(s.text))
	// The text is already UTF-8, whatever its XML declaration says.
	d.CharsetReader = func(_ string, r io.Reader) (io.Reader, error) { return r, nil }

	depth, hasRoot := 0, false
	for {
		start := int(d.InputOffset())
		token, err := d.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("not valid XML: %w", err)
		}
		switch t := token.(type) {
		case xml.Directive:
			d.Entity = entities(t)
		case xml.StartElement:
			if depth == 0 {
				if hasRoot {
					return errors.New("not valid XML: more than one root element")
				}
				if t.Name != (xml.Name{Space: namespace, Local: "schema"}) {
					return fmt.Errorf("not an XSD: the root element is <%s>, not an XSD schema", t.Name.Local)
				}
				hasRoot = true
			}
			// References are children of the root. Deeper ones are examples
			// inside annotations.
			if depth == 1 && isReference(t.Name) {
				s.addReference(t, start, int(d.InputOffset()))
			}
			depth++
		case xml.EndElement:
			depth--
		}
	}
	if !hasRoot {
		return errors.New("not valid XML: no root element")
	}
	return nil
}

func isReference(name xml.Name) bool {
	if name.Space != namespace {
		return false
	}
	switch name.Local {
	case "include", "import", "redefine", "override":
		return true
	}
	return false
}

// addReference records the schemaLocation of the start tag at text[start:end].
func (s *Schema) addReference(element xml.StartElement, start, end int) {
	for _, attr := range element.Attr {
		if attr.Name != (xml.Name{Local: "schemaLocation"}) {
			continue
		}
		location := strings.Join(strings.Fields(attr.Value), " ")
		from, to, ok := findAttr(s.text[start:end], "schemaLocation")
		if location == "" || !ok {
			return
		}
		s.refs = append(s.refs, Reference{
			Location: location,
			Line:     1 + strings.Count(s.text[:start+from], "\n"),
			start:    start + from,
			end:      start + to,
		})
		return
	}
}

// findAttr returns where the value of an attribute is in a well-formed start
// tag, without the quotes.
func findAttr(tag, name string) (start, end int, ok bool) {
	const space = " \t\r\n"
	i := strings.IndexAny(tag, space)
	for i >= 0 {
		equals := strings.IndexByte(tag[i:], '=')
		if equals < 0 {
			break
		}
		found := strings.Trim(tag[i:i+equals], space)
		i += equals + 1
		open := strings.IndexAny(tag[i:], `"'`)
		if open < 0 {
			break
		}
		i += open + 1
		length := strings.IndexByte(tag[i:], tag[i-1])
		if length < 0 {
			break
		}
		if found == name {
			return i, i + length, true
		}
		i += length + 1
	}
	return 0, 0, false
}

var entityDecl = regexp.MustCompile(`<!ENTITY\s+([^\s%"']+)\s+(?:"([^"]*)"|'([^']*)')`)

// entities returns the text entities a DOCTYPE declares. Some well-known
// schemas, such as the one for XML signatures, use them.
func entities(directive xml.Directive) map[string]string {
	declared := map[string]string{}
	for _, m := range entityDecl.FindAllSubmatch(directive, -1) {
		if name := string(m[1]); declared[name] == "" {
			declared[name] = string(m[2]) + string(m[3])
		}
	}
	return declared
}

// Rewrite returns the file with new locations, keyed by index into References.
// Everything else stays byte for byte the same. Locations must be ASCII, as
// escaped URLs are.
func (s *Schema) Rewrite(locations map[int]string) ([]byte, error) {
	if len(locations) == 0 {
		return s.raw, nil
	}
	// Some byte sequences do not survive decoding and encoding again. Changing
	// the file then would alter more than the paths.
	if same, err := s.enc.encode(s.text); err != nil || !bytes.Equal(same, s.raw) {
		return nil, fmt.Errorf("cannot rewrite its paths without changing other text, because it is not clean %s", s.enc.name)
	}
	var text strings.Builder
	last := 0
	for i, ref := range s.refs {
		location, ok := locations[i]
		if !ok {
			continue
		}
		text.WriteString(s.text[last:ref.start])
		text.WriteString(escaper.Replace(location))
		last = ref.end
	}
	text.WriteString(s.text[last:])
	return s.enc.encode(text.String())
}

var escaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", `"`, "&quot;", "'", "&apos;")
