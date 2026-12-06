# Contributing

Thanks for helping. Bug reports with a failing query string are the most
useful thing you can send: include the schema, the query and what you expected.

## Setup

You need Go 1.27, Node 22 or later with pnpm 10, Docker for the integration
tests and the playground, and [golangci-lint](https://golangci-lint.run) v2.

```sh
make help          # every target
make test          # unit tests for the core and the adapters
make lint          # golangci-lint on every Go module
make fmt           # gofumpt and goimports
make vuln          # govulncheck on every Go module
make integration   # PostgreSQL, MySQL and SQLite; needs Docker
make js            # npm packages: tests, type checks, builds
make demo          # the playground on http://localhost:8080
make pages         # the static playground for GitHub Pages, in examples/dist
```

The Go modules are tied together by `go.work` for editing, and each also has
`replace` directives so it builds on its own. The Makefile and CI set
`GOWORK=off` to test every module the way users get it.

The JavaScript workspace lives in `js/`; run pnpm from there. The demos in
`examples/web` are part of it and import the packages from source.

## Changes to the syntax

The Go parser and the TypeScript parser must agree byte for byte. If you change
parsing or encoding, regenerate the golden file and commit it with the change:

```sh
go run ./js/packages/core/testdata/golden.go > js/packages/core/testdata/golden.json
```

CI fails if the committed file differs from what the Go code writes.

## Pull requests

- Keep each PR to one change, with tests.
- Commit messages follow [Conventional Commits](https://www.conventionalcommits.org)
  (`feat:`, `fix:`, `perf:`, `docs:`, `chore:`): the release notes are grouped
  from them.
- CI runs in three stages. **Lint** runs golangci-lint, `go mod tidy`, the
  TypeScript checks and actionlint. **Test** runs the unit tests with the race
  detector, the npm package tests and builds, and the golden-file check.
  **Verify** runs the database tests, the fuzzer and the demo image build.
- The Security workflow runs CodeQL, govulncheck, npm audit, OSV-Scanner,
  dependency review, a secret scan, a workflow audit (zizmor) and a Trivy scan
  of the demo image. Findings appear in the repository's Security tab.
- The Pages workflow builds the static playground on every PR and deploys it
  from `main`.

## Releases

Every Go module and npm package is released together, at one version:

```sh
scripts/release.sh v0.2.0
```

The script points every adapter at the new core version, sets the version of
every npm package, runs the lint, tests and JS builds, commits, and tags the
core (`v0.2.0`) and each adapter (`adapters/urlqgoqu/v0.2.0`, ...). It pushes
nothing and prints the push command.

Pushing the tags starts the Release workflow. It checks the versions line up,
runs the tests again, creates the GitHub release with GoReleaser, asks the Go
module proxy to fetch every module, and publishes the npm packages with
provenance. A tag with a suffix (`v0.2.0-rc.1`) is marked as a prerelease and
published to npm under `next`.

The npm job runs in the `npm` environment and needs an `NPM_TOKEN` secret with
publish rights to the `@adamshannag` scope.
