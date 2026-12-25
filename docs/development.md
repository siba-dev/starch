# Development

Requires Go 1.27 (pinned in `mise.toml`).

```
go run . --help                                      # run starch
go test ./...                                        # tests
GOOS=windows GOARCH=amd64 go build -o starch.exe .   # cross-compile (also darwin/arm64, linux/amd64)
```

CI (`.github/workflows/ci.yml`) runs on every pull request and on pushes to `main`. It checks `gofmt`, `go vet` and that `go.mod` is tidy, runs the tests on Linux, macOS and Windows (plus `-race` on Linux), and cross-compiles for linux, darwin and windows on amd64 and arm64. Dependabot (`.github/dependabot.yml`) opens weekly PRs for Go modules (minor and patch updates grouped into one) and for the GitHub Actions the workflows use. It does not update the Go version in `go.mod` and `mise.toml`; bump both together by hand.

Pushing a tag that starts with `v` runs the release workflow (`.github/workflows/release.yml`). It runs the tests, then GoReleaser (`.goreleaser.yaml`), which creates a GitHub release with six binaries and their checksums. The release notes list the commits since the previous tag. `starch --version` shows the tag, which Go records in the binary.

## Commits and pull requests

Every commit message and pull request title follows [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/): `type: description` or `type(scope): description`, such as `feat: write tar.gz archives`. Use one of these types:

| Type | For |
|---|---|
| `feat` | A new feature for users |
| `fix` | A bug fix |
| `docs` | Documentation only |
| `test` | Tests only |
| `refactor`, `perf` | Code changes that keep the behaviour, or make it faster |
| `build` | The Go module, dependencies and releases |
| `ci` | GitHub Actions workflows |
| `chore` | Anything else |

Mark a breaking change with `!` before the colon, such as `feat!: rename --base`. Dependabot's commits follow the same rule.

## Layout

| Path | What |
|---|---|
| `main.go` | The run from schema to archive, help text, messages and exit codes |
| `options.go` | Parse the command line |
| `internal/schema/` | Find references in an XSD and rewrite their paths, in any supported encoding |
| `internal/collect/` | Follow references and gather the files |
| `internal/layout/` | Decide names and paths in the archive |
| `internal/archive/` | Write zip and tar.gz archives |
| `docs/` | Developer docs: this file, decision records, design docs and the roadmap (see [docs/README.md](README.md)) |
| `CLAUDE.md`, `.github/pull_request_template.md` | The rule that every change updates the docs it makes wrong, for Claude and for PRs (see [Keeping the docs current](README.md#keeping-the-docs-current)) |
