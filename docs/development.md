# Development

Requires Go 1.27 (pinned in `mise.toml`).

```
go run . --help                                      # run starch
go test ./...                                        # tests
GOOS=windows GOARCH=amd64 go build -o starch.exe .   # cross-compile (also darwin/arm64, linux/amd64)
```

CI (`.github/workflows/ci.yml`) runs on every pull request and on pushes to `main`. It checks `gofmt`, `go vet` and that `go.mod` is tidy, runs the tests on Linux, macOS and Windows (plus `-race` on Linux), and cross-compiles for linux, darwin and windows on amd64 and arm64. Dependabot (`.github/dependabot.yml`) opens weekly PRs for Go modules (minor and patch updates grouped into one) and for the GitHub Actions the workflow uses. It does not update the Go version in `go.mod` and `mise.toml`; bump both together by hand.

## Layout

| Path | What |
|---|---|
| `main.go` | Options, messages and exit codes |
| `docs/` | Developer docs: this file, decision records, design docs and the roadmap (see [docs/README.md](README.md)) |
| `CLAUDE.md`, `.github/pull_request_template.md` | The rule that every change updates the docs it makes wrong, for Claude and for PRs (see [Keeping the docs current](README.md#keeping-the-docs-current)) |

The packages planned for the first version are in its [design doc](design/first-version.md#code). Add each one to this table when it is built.
