package schema

import (
	"bytes"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/ianaindex"
	"golang.org/x/text/encoding/unicode"
)

// A charset converts a file to UTF-8 text and back.
type charset struct {
	name string
	bom  string            // byte order mark the file starts with, if any
	enc  encoding.Encoding // nil for UTF-8
}

var (
	utf16BE = unicode.UTF16(unicode.BigEndian, unicode.IgnoreBOM)
	utf16LE = unicode.UTF16(unicode.LittleEndian, unicode.IgnoreBOM)

	declaredEncoding = regexp.MustCompile(`^<\?xml\s[^>]*?\sencoding\s*=\s*["']([A-Za-z0-9._:-]+)["']`)
)

// detect finds the encoding from the first bytes and the XML declaration.
func detect(raw []byte) (charset, error) {
	for _, c := range []struct {
		start string
		charset
	}{
		{"\xEF\xBB\xBF", charset{"UTF-8", "\xEF\xBB\xBF", nil}},
		{"\xFE\xFF", charset{"UTF-16", "\xFE\xFF", utf16BE}},
		{"\xFF\xFE", charset{"UTF-16", "\xFF\xFE", utf16LE}},
		{"\x00<", charset{"UTF-16", "", utf16BE}},
		{"<\x00", charset{"UTF-16", "", utf16LE}},
	} {
		if bytes.HasPrefix(raw, []byte(c.start)) {
			return c.charset, nil
		}
	}

	m := declaredEncoding.FindSubmatch(raw)
	if m == nil {
		return charset{name: "UTF-8"}, nil
	}
	name := string(m[1])
	// A readable declaration that says UTF-16 is wrong. Tools that save a
	// string as UTF-8 without updating its declaration write such files.
	if lower := strings.ToLower(name); lower == "utf-8" || lower == "utf8" || strings.HasPrefix(lower, "utf-16") {
		return charset{name: "UTF-8"}, nil
	}
	enc, err := ianaindex.IANA.Encoding(name)
	if err != nil || enc == nil {
		return charset{}, fmt.Errorf("unsupported encoding %q", name)
	}
	return charset{name: name, enc: enc}, nil
}

func (c charset) decode(raw []byte) (string, error) {
	raw = raw[len(c.bom):]
	if c.enc == nil {
		if !utf8.Valid(raw) {
			return "", errors.New("its bytes do not match the encoding it declares, or it declares none")
		}
		return string(raw), nil
	}
	text, err := c.enc.NewDecoder().Bytes(raw)
	return string(text), err
}

func (c charset) encode(text string) ([]byte, error) {
	if c.enc != nil {
		var err error
		if text, err = c.enc.NewEncoder().String(text); err != nil {
			return nil, err
		}
	}
	return []byte(c.bom + text), nil
}
