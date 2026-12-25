// Package archive writes zip and tar.gz archives.
package archive

import (
	"archive/tar"
	"archive/zip"
	"bufio"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
	"time"
)

// An Entry is one file in an archive.
type Entry struct {
	Name string // with forward slashes
	Data []byte
}

// modified is the date of every entry, so that the same files always give the
// same archive. It is the earliest one that zip can store.
var modified = time.Date(1980, 1, 1, 0, 0, 0, 0, time.UTC)

// A Format is a kind of archive. Its value is also the usual file extension,
// without the dot.
type Format string

const (
	Zip   Format = "zip"
	TarGz Format = "tar.gz"
)

// Check returns an error if Write would not be allowed to write name.
func Check(name string, force bool) error {
	info, err := os.Lstat(name)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil
	case err != nil:
		return err
	case info.IsDir():
		return fmt.Errorf("%s is a folder", name)
	case !force:
		return fmt.Errorf("%s already exists, use --force to replace it", name)
	}
	return nil
}

// Write saves the entries, sorted by name, in a new archive. It writes to a
// temporary file next to it first, so a failure leaves no partial archive and
// keeps an existing one.
func Write(name string, format Format, entries []Entry, force bool) (err error) {
	var write func(io.Writer, []Entry) error
	switch format {
	case Zip:
		write = writeZip
	case TarGz:
		write = writeTarGz
	default:
		return fmt.Errorf("unknown archive format %q", format)
	}
	entries = slices.SortedFunc(slices.Values(entries), func(a, b Entry) int {
		return strings.Compare(a.Name, b.Name)
	})
	tmp, err := createTemp(name)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			tmp.Close()
			os.Remove(tmp.Name())
		}
	}()
	w := bufio.NewWriter(tmp)
	if err := write(w, entries); err != nil {
		return err
	}
	if err := w.Flush(); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := Check(name, force); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), name)
}

// createTemp is like os.CreateTemp, but gives the file the usual permissions
// instead of making it private.
func createTemp(name string) (*os.File, error) {
	for {
		f, err := os.OpenFile(fmt.Sprintf("%s.%08x.tmp", name, rand.Uint32()), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o666)
		if !errors.Is(err, fs.ErrExist) {
			return f, err
		}
	}
}

func writeZip(w io.Writer, entries []Entry) error {
	z := zip.NewWriter(w)
	for _, entry := range entries {
		header := &zip.FileHeader{Name: entry.Name, Method: zip.Deflate, Modified: modified}
		header.SetMode(0o644)
		f, err := z.CreateHeader(header)
		if err != nil {
			return err
		}
		if _, err := f.Write(entry.Data); err != nil {
			return err
		}
	}
	return z.Close()
}

func writeTarGz(w io.Writer, entries []Entry) error {
	z := gzip.NewWriter(w)
	t := tar.NewWriter(z)
	for _, entry := range entries {
		header := &tar.Header{
			Typeflag: tar.TypeReg,
			Name:     entry.Name,
			Size:     int64(len(entry.Data)),
			Mode:     0o644,
			ModTime:  modified,
		}
		if err := t.WriteHeader(header); err != nil {
			return err
		}
		if _, err := t.Write(entry.Data); err != nil {
			return err
		}
	}
	if err := t.Close(); err != nil {
		return err
	}
	return z.Close()
}
