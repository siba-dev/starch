# starch

starch (schema-to-archive) takes an XSD file, follows its references to other local files, and saves everything in one archive.

- Runs on Windows, Linux and macOS.
- One self-contained binary per OS, no runtime to install.

> **Status:** early. The [design doc](docs/design/first-version.md) describes the first version, and the [roadmap](docs/roadmap.md) shows what is built.

## Usage

```
starch order.xsd                 # writes order.zip
starch order.xsd --format tar.gz # writes order.tar.gz
```

| Option | Meaning |
|---|---|
| `-o`, `--output FILE` | Archive to write. Without an extension, it gets the one of the format; a given extension stays as it is. Default: named after the schema, in the current folder |
| `--format FORMAT` | `zip` (default) or `tar.gz`. Only this option decides the format, not the archive's name |
| `-b`, `--base DIR` | Folder that becomes the top of the archive (default: the deepest folder that contains all files). Not allowed with `--flat` |
| `--tree` | Keep the folders and fix paths that would break (default) |
| `--exact` | Keep the folders and never change a file |
| `--flat` | Put all files in one folder |
| `--focused` | Put the main schema at the top and everything else in `includes/` |
| `--allow-missing` | Write the archive even if referenced files are missing |
| `--force` | Replace an existing archive |
| `--version` | Show the version |
| `-h`, `--help` | Show help |

starch follows `include`, `import`, `redefine` and `override`. It leaves references to `http` and `https` URLs unchanged and warns about them.

The exit code is 0 for success, 1 for a failed run and 2 for wrong options. A failed run writes no archive.

## Building from source

Requires Go 1.27.

```
go build .
```

See [docs/](docs/README.md) for everything else about working on starch.

## License

[MIT](LICENSE)
