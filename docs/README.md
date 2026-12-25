# Developer docs

The top-level [README](../README.md) is for people who use starch. Everything for people who work on it lives here.

| Where | What | Changes |
|---|---|---|
| [development.md](development.md) | Build, tests, CI, commit messages, code layout | Kept current |
| [decisions/](decisions/) | Decision records (ADRs): one short file per decision | Written once; a later decision replaces an earlier one |
| [design/](design/) | Design docs for features that take more than one PR | Kept current until the feature is built, then marked implemented with what differs from the plan |
| [roadmap.md](roadmap.md) | What comes next | Kept current |

## Decision records

`decisions/NNNN-short-title.md`, numbered in order, with the sections **Status**, **Context**, **Decision** and **Consequences**. Status is `proposed`, `accepted` or `superseded by NNNN`. A record is not rewritten once accepted: to change a decision, add a new record and mark the old one superseded.

- [0001: Go and the standard library](decisions/0001-go-and-the-standard-library.md)

## Design docs

- [The first version](design/first-version.md) (implemented)

## Rules of thumb

- A user reads the top-level README; a contributor reads `docs/`.
- A decision someone might later ask "why?" about gets a decision record.
- A feature that takes more than one PR gets a design doc, linked from the roadmap.

## Keeping the docs current

Every PR updates the docs it makes wrong, in the same PR. Before opening one, check:

- **README**: options, messages and exit codes (the README and `starch --help` agree).
- **development.md**: the layout table when a package or file changes its job, CI when a workflow changes, the Go version.
- **Design docs**: the plan while the feature is built; once it is, mark it implemented and note what differs.
- **roadmap.md**: remove what the PR finishes and add it to "Done".
- **Decision records**: a new one when the PR changes a recorded decision; never rewrite an accepted one.

The PR template asks for this, and [CLAUDE.md](../CLAUDE.md) asks the same of Claude.
