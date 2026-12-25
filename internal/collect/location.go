package collect

import (
	"errors"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
)

// A location is a schemaLocation that names a local file.
type location struct {
	// paths are the readings to try in order, with forward slashes. A location
	// is a URL, so "a%20b.xsd" means "a b.xsd", but some tools write plain
	// file names there.
	paths []string
	// portable is false for absolute paths, file: URLs and paths with
	// backslashes. They do not work after unpacking an archive elsewhere.
	portable bool
}

var (
	drive  = regexp.MustCompile(`^[A-Za-z]:`)
	scheme = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9+.-]+:`)
)

// parseLocation reads a schemaLocation. ok is false if it is a URL that names
// no local file, such as one with http.
func parseLocation(s string) (loc location, ok bool) {
	slash := strings.ReplaceAll(s, `\`, "/")
	if drive.MatchString(slash) {
		return location{paths: []string{slash}}, true
	}
	if prefix := scheme.FindString(slash); prefix != "" {
		if !strings.EqualFold(prefix, "file:") {
			return location{}, false
		}
		return location{paths: []string{fileURLPath(slash[len(prefix):])}}, true
	}
	loc.paths = []string{urlPath(slash)}
	if loc.paths[0] != slash {
		loc.paths = append(loc.paths, slash)
	}
	loc.portable = slash == s && !strings.HasPrefix(s, "/")
	return loc, true
}

// fileURLPath returns the path in a file: URL, given what follows "file:".
func fileURLPath(s string) string {
	if rest, ok := strings.CutPrefix(s, "//"); ok {
		host, _, _ := strings.Cut(rest, "/")
		switch {
		case host == "" || drive.MatchString(host): // file://C:/ is wrong but common
			s = rest
		case strings.EqualFold(host, "localhost"):
			s = rest[len(host):]
		}
		// Any other host stays, as in the Windows path //server/share.
	}
	s = urlPath(s)
	if strings.HasPrefix(s, "/") && drive.MatchString(s[1:]) {
		s = s[1:]
	}
	return s
}

// urlPath drops the query and fragment and resolves percent escapes.
func urlPath(s string) string {
	if i := strings.IndexAny(s, "?#"); i >= 0 {
		s = s[:i]
	}
	if unescaped, err := url.PathUnescape(s); err == nil {
		return unescaped
	}
	return s
}

// find returns the file the location names, seen from the schema at from, and
// the reading that led to it. A file that exists but cannot be opened counts
// as found, so that reading it reports why.
func (loc location) find(from string) (file, reading string, ok bool) {
	for _, p := range loc.paths {
		file := resolve(from, p)
		info, err := os.Stat(file)
		if err == nil && !info.IsDir() || errors.Is(err, fs.ErrPermission) {
			return file, p, true
		}
	}
	return "", "", false
}

// resolve returns the absolute path for a path in the schema at from.
func resolve(from, slash string) string {
	p := filepath.FromSlash(slash)
	switch {
	case filepath.IsAbs(p):
		return filepath.Clean(p)
	case runtime.GOOS == "windows" && strings.HasPrefix(slash, "/"):
		return filepath.Join(filepath.VolumeName(from)+`\`, p) // on the same drive
	default:
		return filepath.Join(filepath.Dir(from), p)
	}
}
