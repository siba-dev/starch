# starch

starch (schema-to-archive) takes one or more XSD files, follows their references to other local files, and saves everything in one archive.

- Runs on Windows, Linux and macOS.
- One self-contained binary per OS, no runtime to install.

> **Status:** early. starch cannot write archives yet; only `--help` and `--version` work. The [design doc](docs/design/first-version.md) describes the first version, and the [roadmap](docs/roadmap.md) shows what is built.

## Usage

```
starch --version    show the version
starch --help       show help (also -h)
```

The exit code is 0 for success and 2 for wrong options.

## Building from source

Requires Go 1.27.

```
go build .
```

See [docs/](docs/README.md) for everything else about working on starch.

## License

[MIT](LICENSE)
