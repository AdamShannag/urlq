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

`main` only takes pull requests, and the Lint and Test jobs must pass before
one can merge. No approval is needed, so maintainers merge their own.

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

Every Go module and npm package is released together, at one version, in two
steps:

```sh
scripts/release.sh v0.2.0       # opens the release pull request
scripts/release.sh tag v0.2.0   # after it is merged: tags main
```

The first step points every adapter at the new core version, sets the version
of every npm package, runs the lint, tests and JS builds, and opens a pull
request from a `release/v0.2.0` branch. Once it's merged, the second step
checks that `main` has the new versions, tags the core (`v0.2.0`) and each
adapter (`adapters/urlqgoqu/v0.2.0`, ...) at that commit, and prints the push
commands. GitHub ignores pushes of more than three tags at once, so the `v*`
tag is pushed on its own, last.

Pushing the `v*` tag starts the Release workflow. It checks the versions line up,
runs the tests again, creates the GitHub release with GoReleaser, asks the Go
module proxy to fetch every module, and publishes the npm packages with
provenance. A tag with a suffix (`v0.2.0-rc.1`) is marked as a prerelease and
published to npm under `next`.

The npm job runs in the `npm` environment and needs an `NPM_TOKEN` secret with
publish rights to the `@adamshannag` scope.
