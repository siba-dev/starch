# The first version

Status: implemented in `v0.1.0`

What differs from the original plan (the text below describes what was built):

- starch takes one schema, not several.
- `-o` is optional.
- `--format` picks the archive format, not the ending of the archive's name.

starch takes an XSD file, follows its references to other local files, and saves everything in one archive.

```
starch order.xsd -o order.zip
starch order.xsd -o schemas --format tar.gz --flat
```

| Option | Meaning |
|---|---|
| `-o`, `--output FILE` | Archive to write, exactly as named here. Default: named after the schema and the format, in the current folder, such as `order.zip` |
| `--format FORMAT` | `zip` (default) or `tar.gz`. Only this option decides the format, not the archive's name |
| `-b`, `--base DIR` | Folder that becomes the top of the archive |
| `--tree` | Keep the folders and fix paths that would break (default) |
| `--exact` | Keep the folders and never change a file |
| `--flat` | Put all files in one folder |
| `--focused` | Put the main schema at the top and everything else in `includes/` |
| `--allow-missing` | Write the archive even if referenced files are missing |
| `--force` | Replace an existing archive |
| `--version`, `-h`, `--help` | Show the version or help |

Left out: downloads, schema validation, WSDL input and merging everything into one XSD.

## Modes

The mode decides where files go and whether starch may edit the paths inside them. Each mode has its own flag; giving two is an error. In this example, `orders/order.xsd` includes `../common/types.xsd`.

| Mode | Files in the archive | Paths inside the schemas |
|---|---|---|
| `tree` (default) | `orders/order.xsd`, `common/types.xsd` | Rewritten only if they would break |
| `exact` | `orders/order.xsd`, `common/types.xsd` | Never changed |
| `flat` | `order.xsd`, `types.xsd` | Rewritten to the bare file name |
| `focused` | `order.xsd`, `includes/types.xsd` | Rewritten where the new location requires it |

- **`tree`** keeps the folders, starting at the base folder. It rewrites absolute paths, `file:` URLs and paths with backslashes.
- **`exact`** uses the same folders and keeps every file byte for byte. If a path would break after unpacking, it stops, lists those paths and suggests `tree` or `flat`.
- **`flat`** puts all files in one folder. If two different files share a name, ignoring case, the second becomes `types_2.xsd` and its references follow.
- **`focused`** puts the schema named on the command line at the top and all others in `includes/`. Inside `includes/` they keep their folders, starting at the deepest folder that contains them all.

When a path is rewritten, only the `schemaLocation` value changes. Comments, formatting and encoding stay as they were.

### Base folder

`--base DIR` sets the folder that becomes the top of the archive. Every file is stored under its path relative to that folder.

```
starch project/orders/order.xsd --base project -o order.zip
```

- **Without `--base`:** starch uses the deepest folder that contains all the files.
- **Files outside the base:** starch stops, lists them and writes nothing.
- **With `--flat`:** `--base` is an error, because there are no folders to keep.
- **With `--focused`:** the main schema still goes to the top. The others keep their path from the base folder inside `includes/`.
- **References:** `--base` does not change how they are found. They are always resolved from the file that contains them.

## References and errors

starch follows `include`, `import`, `redefine` and `override` through every file it finds. Each file is stored once, and circular references are fine.

| Case | What happens |
|---|---|
| Reference to an `http` or `https` URL | Left unchanged, with a warning. The archive is still written |
| `import` without a `schemaLocation` | Left unchanged, because it names no file |
| Referenced file is missing | Stops, lists every missing file and writes nothing |
| Missing file with `--allow-missing` | Reference left unchanged, with a warning |
| File is not valid XML or not an XSD | Stops and names the file |
| Archive already exists | Stops, unless `--force` is given |

Warnings and errors name the schema and line that hold the reference. The exit code is 0 for success, 1 for a failed run and 2 for wrong options.

The same input always gives the same archive: entries are sorted and carry a fixed date. starch writes to a temporary file first, so a failed run leaves no half-written archive.

## Code

| Path | Job |
|---|---|
| `main.go` | The run from schema to archive, help text, messages and exit codes |
| `options.go` | Parse the command line |
| `internal/schema/` | Find references in an XSD and rewrite their paths |
| `internal/collect/` | Follow references and gather the files |
| `internal/layout/` | Decide names and paths for each mode |
| `internal/archive/` | Write zip and tar.gz |

Tests run starch on small sample schemas in every mode, unpack the archive and check that each local reference leads to a file in it.

## Releases

Pushing a tag such as `v0.1.0` runs GoReleaser, which creates a GitHub release with six binaries and checksums. The binaries are not signed at first, so macOS and Windows may warn when someone opens a downloaded one. The repo is private for now, so only people with access to it can download releases.
