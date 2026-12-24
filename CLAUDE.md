# starch

A Go command line tool that saves XSD files and the local files they reference in one archive. The user docs are in `README.md`; everything for contributors (build, CI, code layout, decision records, design docs, roadmap) is in `docs/`, starting at `docs/README.md`.

## Keep the docs current

Every change updates the docs it makes wrong, in the same commit or PR. Before you finish, read the parts of `README.md` and `docs/` that touch what you changed and fix them, following [Keeping the docs current](docs/README.md#keeping-the-docs-current). In particular:

- New or changed options, messages or exit codes: the README, which must match `starch --help`.
- A package or file that gains or loses a job: the layout table in `docs/development.md`.
- Workflow changes: the CI paragraph in `docs/development.md`.
- A finished roadmap item: move it to "Done" in `docs/roadmap.md`.
- A changed decision: a new record in `docs/decisions/`, the old one marked superseded; never rewrite an accepted record.
- A finished design: mark its design doc implemented and note what differs from the plan.

Fill in the Docs section of the PR template.

## Commits

Use [Conventional Commits](docs/development.md#commits-and-pull-requests) for every commit message and pull request title.

## Checks

`gofmt -l .`, `go vet ./...`, `go mod tidy -diff` and `go test ./...` must pass; CI runs the tests on Linux, macOS and Windows.
