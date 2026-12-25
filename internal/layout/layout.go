// Package layout decides the names of the files in the archive and the paths
// between them.
package layout

import (
	"errors"
	"fmt"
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

// Flat puts all files in one folder. If names collide, ignoring case, the first
// file keeps its name and the others get a number, as in types_2.xsd.
func Flat(files []*collect.File) Names {
	original := map[string]bool{} // in lower case, like used
	for _, f := range files {
		original[strings.ToLower(filepath.Base(f.Path))] = true
	}
	names, used := Names{}, map[string]bool{}
	for _, f := range files {
		name := filepath.Base(f.Path)
		ext := path.Ext(name)
		stem := strings.TrimSuffix(name, ext)
		// A number must not take the name that another file already has.
		for n := 2; used[strings.ToLower(name)]; n++ {
			if numbered := fmt.Sprintf("%s_%d%s", stem, n, ext); !original[strings.ToLower(numbered)] {
				name = numbered
			}
		}
		used[strings.ToLower(name)] = true
		names[f] = name
	}
	return names
}

// includes is the folder for all files but the main one in Focused.
const includes = "includes"

// Focused puts main at the top and moves the other files, which keep their
// names from tree, to the folder includes.
func Focused(tree Names, main *collect.File) (Names, error) {
	top := filepath.Base(main.Path)
	names := Names{main: top}
	for f, name := range tree {
		if f != main {
			names[f] = includes + "/" + name
		}
	}
	if len(names) > 1 && strings.EqualFold(top, includes) {
		return nil, fmt.Errorf("the main schema cannot be named %s, because the other files go in a folder with that name", top)
	}
	return names, nil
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
