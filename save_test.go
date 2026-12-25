package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"io"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/siba-dev/starch/internal/schema"
)

// xsd is a schema that includes the given locations, one per line from line 2.
func xsd(locations ...string) string {
	var b strings.Builder
	b.WriteString("<xs:schema xmlns:xs=\"http://www.w3.org/2001/XMLSchema\">\n")
	for _, location := range locations {
		b.WriteString("<xs:include schemaLocation=\"" + location + "\"/>\n")
	}
	b.WriteString("</xs:schema>\n")
	return b.String()
}

// inFolder makes a temporary folder with the files and changes to it.
func inFolder(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o777); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o666); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(dir)
	return dir
}

// starch runs the command and returns what it wrote to stderr.
func starch(t *testing.T, code int, args ...string) string {
	t.Helper()
	var stdout, stderr bytes.Buffer
	if got := run(args, &stdout, &stderr); got != code {
		t.Fatalf("starch %q: exit code = %d, want %d\n%s", args, got, code, &stderr)
	}
	if code != exitOK && stdout.Len() > 0 {
		t.Errorf("stdout = %q, want nothing", &stdout)
	}
	return stderr.String()
}

// unpack returns the files in an archive.
func unpack(t *testing.T, name string) map[string]string {
	t.Helper()
	files := map[string]string{}
	var names []string
	add := func(name string, r io.Reader) {
		data, err := io.ReadAll(r)
		if err != nil {
			t.Fatal(err)
		}
		files[name] = string(data)
		names = append(names, name)
	}
	// The name does not tell the format, so look at the content.
	raw, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.HasPrefix(raw, []byte("PK")) {
		z, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range z.File {
			r, err := f.Open()
			if err != nil {
				t.Fatal(err)
			}
			add(f.Name, r)
		}
	} else {
		z, err := gzip.NewReader(bytes.NewReader(raw))
		if err != nil {
			t.Fatal(err)
		}
		r := tar.NewReader(z)
		for {
			header, err := r.Next()
			if err == io.EOF {
				break
			}
			if err != nil {
				t.Fatal(err)
			}
			add(header.Name, r)
		}
	}
	if !slices.IsSorted(names) || len(files) != len(names) {
		t.Errorf("entries = %q, want them sorted and each one once", names)
	}
	return files
}

// checkReferences checks that every reference leads to a file in the archive.
func checkReferences(t *testing.T, files map[string]string) {
	t.Helper()
	for name, content := range files {
		s, err := schema.Parse([]byte(content))
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		for _, ref := range s.References() {
			location, err := url.PathUnescape(ref.Location)
			if err != nil {
				t.Errorf("%s: %v", name, err)
			}
			if _, ok := files[path.Join(path.Dir(name), location)]; !ok {
				t.Errorf("%s: %q leads to no file in the archive", name, ref.Location)
			}
		}
	}
}

// checkFiles checks the names and contents of the files in an archive.
func checkFiles(t *testing.T, got, want map[string]string) {
	t.Helper()
	for name, content := range got {
		if wanted, ok := want[name]; !ok {
			t.Errorf("unexpected file %q", name)
		} else if content != wanted {
			t.Errorf("%s = %q, want %q", name, content, wanted)
		}
	}
	for name := range want {
		if _, ok := got[name]; !ok {
			t.Errorf("no file %q", name)
		}
	}
}

func checkMissing(t *testing.T, names ...string) {
	t.Helper()
	for _, name := range names {
		if _, err := os.Lstat(name); err == nil {
			t.Errorf("%s exists, want nothing written", name)
		}
	}
}

func TestTree(t *testing.T) {
	const include = `<xs:include schemaLocation="`
	files := map[string]string{
		"project/orders/order.xsd":    xsd("../common/types.xsd", "sub/item.xsd"),
		"project/orders/sub/item.xsd": xsd("../order.xsd", "item.xsd"), // circular
		"project/common/types.xsd": `<schema xmlns="http://www.w3.org/2001/XMLSchema">
  <import namespace="urn:none"/>
  <import namespace="urn:a" schemaLocation="a%20b.xsd"/>
  <redefine schemaLocation="./c.xsd"/>
  <override schemaLocation="d.xsd"/>
</schema>`,
		"project/common/a b.xsd":   xsd(),
		"project/common/c.xsd":     xsd(),
		"project/common/d.xsd":     xsd(),
		"project/common/other.xsd": xsd(), // not referenced
	}
	inFolder(t, files)
	starch(t, exitOK, "project/orders/order.xsd", "-o", "out.zip")

	want := map[string]string{}
	for name, content := range files {
		if name != "project/common/other.xsd" {
			want[strings.TrimPrefix(name, "project/")] = content
		}
	}
	got := unpack(t, "out.zip")
	checkFiles(t, got, want)
	checkReferences(t, got)

	// The same input gives the same archive.
	starch(t, exitOK, "project/orders/order.xsd", "-o", "again.zip")
	first, _ := os.ReadFile("out.zip")
	again, _ := os.ReadFile("again.zip")
	if !bytes.Equal(first, again) {
		t.Error("the same input gave another archive")
	}
}

func TestTreeRewritesBrokenPaths(t *testing.T) {
	dir := inFolder(t, map[string]string{
		"project/common/types & more.xsd": xsd(),
		"project/common/plain.xsd":        xsd(),
	})
	slash := filepath.ToSlash(dir)
	fileURL := "file://" + slash
	if runtime.GOOS == "windows" {
		fileURL = "file:///" + slash
	}
	order := xsd(
		slash+"/project/common/plain.xsd",
		fileURL+"/project/common/types%20&amp;%20more.xsd",
		`..\common\plain.xsd`,
		"../../project/common/plain.xsd", // leaves the base folder on the way
		"../common/plain.xsd",
	)
	if err := os.MkdirAll("project/orders", 0o777); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("project/orders/order.xsd", []byte(order), 0o666); err != nil {
		t.Fatal(err)
	}
	starch(t, exitOK, "project/orders/order.xsd", "-o", "out.zip")
	got := unpack(t, "out.zip")
	checkFiles(t, got, map[string]string{
		"common/types & more.xsd": xsd(),
		"common/plain.xsd":        xsd(),
		"orders/order.xsd": xsd("../common/plain.xsd", "../common/types%20&amp;%20more.xsd",
			"../common/plain.xsd", "../common/plain.xsd", "../common/plain.xsd"),
	})
	checkReferences(t, got)
}

// On Windows, backslashes work in the schemas and on the command line, and the
// archive has none.
func TestWindowsPaths(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("needs Windows")
	}
	dir := inFolder(t, map[string]string{"project/common/types.xsd": xsd()})
	if err := os.Mkdir(`project\orders`, 0o777); err != nil {
		t.Fatal(err)
	}
	types := dir + `\project\common\types.xsd` // such as C:\folder\project\common\types.xsd
	order := xsd(
		types,
		strings.TrimPrefix(types, filepath.VolumeName(types)), // on the same drive
		"file:///"+types,
		`..\common\types.xsd`,
		`..\common/types.xsd`,
	)
	if err := os.WriteFile(`project\orders\order.xsd`, []byte(order), 0o666); err != nil {
		t.Fatal(err)
	}
	const fixed = "../common/types.xsd"
	want := map[string]string{
		"orders/order.xsd": xsd(fixed, fixed, fixed, fixed, fixed),
		"common/types.xsd": xsd(),
	}
	if err := os.Mkdir("out", 0o777); err != nil {
		t.Fatal(err)
	}
	starch(t, exitOK, `project\orders\order.xsd`, "--base", `.\project\`, "-o", `out\relative.zip`)
	checkFiles(t, unpack(t, "out/relative.zip"), want)
	starch(t, exitOK, dir+`\project\orders\order.xsd`, "--base", dir+`\project`, "-o", dir+`\out\absolute.zip`)
	checkFiles(t, unpack(t, "out/absolute.zip"), want)
}

// Where the file system ignores case, a file is stored once under its name on
// disk, and references with another spelling are fixed.
func TestTreeIgnoredCase(t *testing.T) {
	inFolder(t, map[string]string{
		"Order.xsd":        xsd("common/TYPES.xsd", "Common/types.xsd"),
		"Common/types.xsd": xsd(),
	})
	if _, err := os.Stat("order.XSD"); err != nil {
		t.Skip("the file system does not ignore case")
	}
	starch(t, exitOK, "order.xsd", "-o", "out.zip")
	checkFiles(t, unpack(t, "out.zip"), map[string]string{
		"Order.xsd":        xsd("Common/types.xsd", "Common/types.xsd"),
		"Common/types.xsd": xsd(),
	})
}

func TestBase(t *testing.T) {
	inFolder(t, map[string]string{
		"project/orders/order.xsd": xsd("../common/types.xsd"),
		"project/common/types.xsd": xsd(),
	})
	starch(t, exitOK, "project/orders/order.xsd", "--base", ".", "-o", "out.zip")
	checkFiles(t, unpack(t, "out.zip"), map[string]string{
		"project/orders/order.xsd": xsd("../common/types.xsd"),
		"project/common/types.xsd": xsd(),
	})

	stderr := starch(t, exitFailed, "project/orders/order.xsd", "--base", "project/orders", "-o", "outside.zip")
	want := "starch: " + filepath.FromSlash("project/common/types.xsd") + ": outside the base folder project/orders\n"
	if stderr != want {
		t.Errorf("stderr = %q, want %q", stderr, want)
	}
	starch(t, exitFailed, "project/orders/order.xsd", "--base", "nowhere", "-o", "outside.zip")
	starch(t, exitFailed, "project/orders/order.xsd", "--base", "project/orders/order.xsd", "-o", "outside.zip")
	checkMissing(t, "outside.zip")
}

func TestMissingAndRemote(t *testing.T) {
	order := xsd("gone.xsd", "https://example.com/a.xsd", "types.xsd")
	inFolder(t, map[string]string{
		"order.xsd": order,
		"types.xsd": xsd("folder", "gone.xsd"),
		"folder/x":  "",
	})
	const remote = "starch: warning: order.xsd:3: https://example.com/a.xsd is not a local file, reference left unchanged\n"
	stderr := starch(t, exitFailed, "order.xsd", "-o", "out.zip")
	want := remote + "starch: order.xsd:2: missing file gone.xsd\n" +
		"starch: types.xsd:2: missing file folder\nstarch: types.xsd:3: missing file gone.xsd\n"
	if stderr != want {
		t.Errorf("stderr = %q, want %q", stderr, want)
	}
	checkMissing(t, "out.zip")

	stderr = starch(t, exitOK, "order.xsd", "--allow-missing", "-o", "out.zip")
	want = "starch: warning: order.xsd:2: missing file gone.xsd, reference left unchanged\n" + remote +
		"starch: warning: types.xsd:2: missing file folder, reference left unchanged\n" +
		"starch: warning: types.xsd:3: missing file gone.xsd, reference left unchanged\n"
	if stderr != want {
		t.Errorf("stderr = %q, want %q", stderr, want)
	}
	checkFiles(t, unpack(t, "out.zip"), map[string]string{
		"order.xsd": order,
		"types.xsd": xsd("folder", "gone.xsd"),
	})

	// A main schema has to exist.
	if stderr := starch(t, exitFailed, "gone.xsd", "--allow-missing", "-o", "main.zip"); stderr != "starch: gone.xsd: no such file\n" {
		t.Errorf("stderr = %q", stderr)
	}
}

func TestInvalidSchemas(t *testing.T) {
	inFolder(t, map[string]string{
		"order.xsd":  xsd("broken.xsd", "page.xsd"),
		"broken.xsd": "<xs:schema",
		"page.xsd":   "<html/>",
	})
	stderr := starch(t, exitFailed, "order.xsd", "-o", "out.zip")
	for _, want := range []string{"starch: broken.xsd: not valid XML: ", "starch: page.xsd: not an XSD: "} {
		if !strings.Contains(stderr, want) {
			t.Errorf("stderr = %q, want it to contain %q", stderr, want)
		}
	}
	checkMissing(t, "out.zip")
}

func TestExistingArchive(t *testing.T) {
	inFolder(t, map[string]string{"order.xsd": xsd(), "bad.xsd": "", "out.zip": "old", "folder.zip/x": ""})

	stderr := starch(t, exitFailed, "order.xsd", "-o", "out.zip")
	if want := "starch: out.zip already exists, use --force to replace it\n"; stderr != want {
		t.Errorf("stderr = %q, want %q", stderr, want)
	}
	starch(t, exitFailed, "bad.xsd", "-o", "out.zip", "--force")
	if data, _ := os.ReadFile("out.zip"); string(data) != "old" {
		t.Errorf("out.zip = %q after failed runs, want it unchanged", data)
	}
	starch(t, exitFailed, "order.xsd", "-o", "folder.zip", "--force")
	starch(t, exitFailed, "order.xsd", "-o", "nowhere/out.zip")

	starch(t, exitOK, "order.xsd", "-o", "out.zip", "--force")
	checkFiles(t, unpack(t, "out.zip"), map[string]string{"order.xsd": xsd()})
	if left, _ := filepath.Glob("*.tmp"); len(left) > 0 {
		t.Errorf("temporary files left: %q", left)
	}
}

func TestTarGz(t *testing.T) {
	long := strings.Repeat("long", 30) + "/ü.xsd" // does not fit in a plain tar header
	files := map[string]string{"order.xsd": xsd(long), long: xsd("../order.xsd")}
	inFolder(t, files)
	for _, name := range []string{"out.tar.gz", "out.tgz"} {
		starch(t, exitOK, "order.xsd", "--format", "tar.gz", "-o", name)
		got := unpack(t, name)
		checkFiles(t, got, files)
		checkReferences(t, got)
	}
	first, _ := os.ReadFile("out.tar.gz")
	again, _ := os.ReadFile("out.tgz")
	if !bytes.Equal(first, again) {
		t.Error("the same input gave another archive")
	}
}

func TestExact(t *testing.T) {
	files := map[string]string{
		"orders/order.xsd": xsd("../common/types.xsd", "https://example.com/a.xsd"),
		"common/types.xsd": "\xEF\xBB\xBF" + strings.ReplaceAll(xsd("./more.xsd"), "\n", "\r\n"),
		"common/more.xsd":  xsd(),
	}
	inFolder(t, files)
	starch(t, exitOK, "orders/order.xsd", "--exact", "-o", "out.zip")
	checkFiles(t, unpack(t, "out.zip"), files)
}

func TestExactStopsAtBrokenPaths(t *testing.T) {
	inFolder(t, map[string]string{
		"project/orders/order.xsd": xsd("../common/types.xsd", "../../project/common/types.xsd"),
		"project/common/types.xsd": xsd(`..\orders\order.xsd`),
	})
	stderr := starch(t, exitFailed, "project/orders/order.xsd", "--exact", "-o", "out.zip")
	want := "starch: " + filepath.FromSlash("project/orders/order.xsd") + ":3: ../../project/common/types.xsd would break after unpacking\n" +
		"starch: " + filepath.FromSlash("project/common/types.xsd") + `:2: ..\orders\order.xsd would break after unpacking` + "\n" +
		"starch: --exact never changes a path, use --tree or --flat to fix them\n"
	if stderr != want {
		t.Errorf("stderr = %q, want %q", stderr, want)
	}
	checkMissing(t, "out.zip")

	// With a higher base, only the path with backslashes breaks.
	stderr = starch(t, exitFailed, "project/orders/order.xsd", "--exact", "--base", ".", "-o", "out.zip")
	if strings.Contains(stderr, "order.xsd:3:") || !strings.Contains(stderr, "types.xsd:2:") {
		t.Errorf("stderr = %q, want only types.xsd:2", stderr)
	}
}

func TestFlat(t *testing.T) {
	inFolder(t, map[string]string{
		"orders/order.xsd": xsd("../a/types.xsd", "../b/Types.xsd", "../c/types.xsd", "../c/types_2.xsd"),
		"a/types.xsd":      xsd("../orders/order.xsd", "deep/order.xsd"),
		"a/deep/order.xsd": xsd("../types.xsd"),
		"b/Types.xsd":      xsd("../c/types.xsd"),
		"c/types.xsd":      xsd("types_2.xsd"),
		"c/types_2.xsd":    xsd("types.xsd"), // a real name, not a number
	})
	starch(t, exitOK, "orders/order.xsd", "--flat", "-o", "out.zip")
	got := unpack(t, "out.zip")
	checkFiles(t, got, map[string]string{
		"order.xsd":   xsd("types.xsd", "Types_3.xsd", "types_4.xsd", "types_2.xsd"),
		"types.xsd":   xsd("order.xsd", "order_2.xsd"),
		"order_2.xsd": xsd("types.xsd"),
		"Types_3.xsd": xsd("types_4.xsd"),
		"types_4.xsd": xsd("types_2.xsd"),
		"types_2.xsd": xsd("types_4.xsd"),
	})
	checkReferences(t, got)
}

func TestFocused(t *testing.T) {
	inFolder(t, map[string]string{
		"project/orders/order.xsd":    xsd("../common/types.xsd", "../common/sub/item.xsd"),
		"project/common/types.xsd":    xsd("sub/item.xsd", "../orders/order.xsd"),
		"project/common/sub/item.xsd": xsd("../types.xsd"),
		"alone.xsd":                   xsd("alone.xsd"),
		"includes":                    xsd("alone.xsd"),
	})
	starch(t, exitOK, "project/orders/order.xsd", "--focused", "-o", "out.zip")
	got := unpack(t, "out.zip")
	checkFiles(t, got, map[string]string{
		"order.xsd":             xsd("includes/types.xsd", "includes/sub/item.xsd"),
		"includes/types.xsd":    xsd("sub/item.xsd", "../order.xsd"),
		"includes/sub/item.xsd": xsd("../types.xsd"),
	})
	checkReferences(t, got)

	starch(t, exitOK, "project/orders/order.xsd", "--focused", "--base", "project", "-o", "base.zip")
	got = unpack(t, "base.zip")
	checkFiles(t, got, map[string]string{
		"order.xsd":                    xsd("includes/common/types.xsd", "includes/common/sub/item.xsd"),
		"includes/common/types.xsd":    xsd("sub/item.xsd", "../../order.xsd"),
		"includes/common/sub/item.xsd": xsd("../types.xsd"),
	})
	checkReferences(t, got)

	starch(t, exitOK, "alone.xsd", "--focused", "-o", "alone.zip")
	checkFiles(t, unpack(t, "alone.zip"), map[string]string{"alone.xsd": xsd("alone.xsd")})

	// A file and a folder cannot share a name.
	starch(t, exitFailed, "includes", "--focused", "-o", "includes.zip")
	checkMissing(t, "includes.zip")
}

func TestDefaultArchive(t *testing.T) {
	inFolder(t, map[string]string{"orders/order.xsd": xsd()})
	starch(t, exitOK, "orders/order.xsd")
	checkFiles(t, unpack(t, "order.zip"), map[string]string{"order.xsd": xsd()})
	checkMissing(t, "orders/order.zip")

	stderr := starch(t, exitFailed, "orders/order.xsd")
	if want := "starch: order.zip already exists, use --force to replace it\n"; stderr != want {
		t.Errorf("stderr = %q, want %q", stderr, want)
	}
}

// Only --format decides the format, whatever the archive is called.
func TestFormatIgnoresName(t *testing.T) {
	inFolder(t, map[string]string{"order.xsd": xsd()})
	starch(t, exitOK, "order.xsd", "-o", "a.tar.gz")
	starch(t, exitOK, "order.xsd", "-o", "b.zip", "--format", "tar.gz")
	starch(t, exitOK, "order.xsd", "-o", "plain")
	checkMissing(t, "plain.zip")
	for name, start := range map[string]string{"a.tar.gz": "PK", "b.zip": "\x1f\x8b", "plain": "PK"} {
		checkFiles(t, unpack(t, name), map[string]string{"order.xsd": xsd()})
		if data, _ := os.ReadFile(name); !strings.HasPrefix(string(data), start) {
			t.Errorf("%s has the wrong format", name)
		}
	}
}
