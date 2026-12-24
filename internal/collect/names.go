package collect

import (
	"os"
	"path/filepath"
)

// Absolute returns the absolute path of p, spelled as on disk.
func Absolute(p string) (string, error) { return names{}.absolute(p) }

// names finds how paths are spelled on disk. On Windows and macOS a file can
// be reached under several spellings, such as Types.xsd for types.xsd, but it
// must be stored once and its references must also work on Linux. The map holds
// the entries of the folders read so far.
type names map[string]map[string]bool

func (n names) absolute(p string) (string, error) {
	p, err := filepath.Abs(p)
	if err != nil {
		return "", err
	}
	return n.onDisk(p), nil
}

// onDisk returns the absolute path p as spelled on disk. Symbolic links stay,
// and so do parts that do not exist or cannot be read.
func (n names) onDisk(p string) string {
	parent := filepath.Dir(p)
	if parent == p {
		return p
	}
	parent = n.onDisk(parent)
	name := filepath.Base(p)
	p = filepath.Join(parent, name)

	entries, ok := n[parent]
	if !ok {
		entries = map[string]bool{}
		list, _ := os.ReadDir(parent)
		for _, entry := range list {
			entries[entry.Name()] = true
		}
		n[parent] = entries
	}
	if entries[name] {
		return p
	}
	info, err := os.Lstat(p)
	if err != nil {
		return p
	}
	for entry := range entries {
		other := filepath.Join(parent, entry)
		if otherInfo, err := os.Lstat(other); err == nil && os.SameFile(info, otherInfo) {
			return other
		}
	}
	return p
}
