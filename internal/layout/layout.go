// Package layout decides the names of the files in the archive and the paths
// between them.
package layout

import (
	"errors"
	"net/url"
	"path"
	"path/filepath"
	"strings"

	"github.com/siba-dev/starch/internal/collect"
)

// Names holds each file's name in the archive, with forward slashes.
type Names map[*collect.File]string

// Tree keeps the folders below base. outside lists the files that are not in
// base; if there are any, names is incomplete.
func Tree(files []*collect.File, base string) (names Names, outside []*collect.File) {
	names = Names{}
	for _, f := range files {
		rel, err := filepath.Rel(base, f.Path)
		if err != nil || !filepath.IsLocal(rel) {
			outside = append(outside, f)
			continue
		}
		names[f] = filepath.ToSlash(rel)
	}
	return names, outside
}

// CommonFolder returns the deepest folder that contains all files.
func CommonFolder(files []*collect.File) (string, error) {
	folder := filepath.Dir(files[0].Path)
	for {
		if _, outside := Tree(files, folder); len(outside) == 0 {
			return folder, nil
		}
		parent := filepath.Dir(folder)
		if parent == folder {
			return "", errors.New("no folder contains all files, because they are on different drives")
		}
		folder = parent
	}
}

// Locations returns the new locations for the references in f that would not
// lead to their file in the archive, keyed by index into f.Links.
func (names Names) Locations(f *collect.File) map[int]string {
	locations := map[int]string{}
	folder := path.Dir(names[f])
	for i, link := range f.Links {
		if link.Target == nil {
			continue
		}
		target := names[link.Target]
		if link.Path != "" && path.Join(folder, link.Path) == target {
			continue
		}
		locations[i] = location(folder, target)
	}
	return locations
}

// location returns the relative URL that leads from a folder to a file.
func location(folder, target string) string {
	from, to := strings.Split(folder, "/"), strings.Split(target, "/")
	if folder == "." {
		from = nil
	}
	for len(from) > 0 && len(to) > 1 && from[0] == to[0] {
		from, to = from[1:], to[1:]
	}
	u := url.URL{Path: strings.Repeat("../", len(from)) + strings.Join(to, "/")}
	return u.String()
}
