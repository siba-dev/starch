# 0001: Go and the standard library

## Status

accepted

## Context

starch should run on Windows, Linux and macOS without a runtime to install. It reads XML and writes zip and tar.gz archives.

## Decision

starch is written in Go. It uses the standard library, plus `golang.org/x` packages for schemas that are not UTF-8.

## Consequences

- One static binary per OS and architecture, cross-compiled in CI (see [development.md](../development.md)).
- Any other dependency needs a new decision record.
