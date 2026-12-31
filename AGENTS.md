# AGENTS.md

This file is for people and coding agents who change `ocpitokens`. It
lists the tools you need, the commands to run and the rules of the project.
[CONTRIBUTING.md](CONTRIBUTING.md) explains the pull request process.

## What this repository is

`ocpitokens` reads and writes the HTTP requests and responses of the Tokens
module of OCPI: the method, the URL, the headers and the body, and the rules
between them. Each OCPI version has its own package, such as `ocpi230`. The
packages do not import each other. The reasons are in
[ADR 0013](https://github.com/evcorehq/ocpi/blob/main/docs/adr/0013-two-repositories-per-module.md)
of the engine.

What belongs to another piece. Do not add it here:

- The objects, and the rules between their fields:
  [ocpi230types](https://github.com/evcorehq/ocpi230types).
- What every module shares, such as the credentials token, the pages, the
  response format, PATCH and the JSON of the objects:
  [ocpi230http](https://github.com/evcorehq/ocpi230http).
- Clients, servers, storage, and the check that a party may use a URL:
  `ocpi-module-tokens`.
- The other modules: each one has its own library.

## Terminology

The code uses the words of the OCPI spec. Reading the code should feel like
reading the spec.

| Term | Meaning |
| --- | --- |
| Class | A type with named fields. The spec calls the main ones objects |
| enum | A type with a closed list of values |
| OpenEnum | A type with known values that also allows others |
| Cardinality | How often a field occurs: `1`, `?` (0 or 1), `*` (0 or more), `+` (1 or more) |
| Module | A part of OCPI, such as Locations or CDRs |
| Response format | The JSON object around every response: `data`, `status_code`, `status_message`, `timestamp` |
| Sender Interface | The endpoints of the platform that owns the data. The other platform calls them to pull |
| Receiver Interface | The endpoints of the platform that receives the data. The owner calls them to push |
| Endpoint URL | The URL of a module in the version details of the other platform |
| Client Owned Object | An object that its owner pushes to a URL with the `country_code` and `party_id` of the owner |

## Prerequisites

- Go 1.26 or later (the minimum in `go.mod`).
- `make` and `git`.
- For `make lint`: [golangci-lint](https://golangci-lint.run/) v2.15.0, the
  version CI pins. It runs staticcheck, so staticcheck needs no install of
  its own.
- For `make lint-md`: [Node.js](https://nodejs.org/), for `npx`. The target
  runs markdownlint-cli at the version that CI pins.
- For `make check` and `make test-scripts`:
  [bats](https://github.com/bats-core/bats-core) 1.13.0.
- For `make format`: [gci](https://github.com/daixiang0/gci),
  [gofumpt](https://github.com/mvdan/gofumpt),
  [golines](https://github.com/segmentio/golines) and
  [ripgrep](https://github.com/BurntSushi/ripgrep) (`rg`).

`make api-diff`, `make release-check`, `make test-coverage` and
`make lint-levels` download their tools with `go run`.

## Commands

The `Makefile` is the same in every Go repository of the OCPI engine.

| Command | What it does |
| --- | --- |
| `make build` | Compile every package, and every command under `./cmd` into `bin/` |
| `make test` | The coverage run, then the fuzzers and the end-to-end tests |
| `make check` | Lint, unit, functional, integration and script tests, and build: what CI checks |
| `make test-unit` | Unit tests only (`*_test.go`, `-tags=unit`) |
| `make test-functional` | Functional tests only (`*_functional_test.go`, `-tags=functional`) |
| `make test-integration` | Integration tests only (`*_integration_test.go`, `-tags=integration`), on PostgreSQL 19 in Docker |
| `make test-e2e` | End-to-end tests only (`*_e2e_test.go`, `-tags=e2e`), two engines in Docker |
| `make test-race` | Unit, functional and integration tests with the race detector |
| `make test-coverage` | Unit, functional and integration tests under `-race`, each package held to its floor (90%, `cmd/*` 50%) |
| `make test-coverage-html` | The coverage report, in `reports/coverage.html` |
| `make test-example` | The `Example` functions |
| `make test-fuzz` | Each fuzz target for `FUZZ_TIME` (default `100000x`, inputs) |
| `make test-bench` | Benchmarks, saved to `reports/bench.txt` |
| `make test-scripts` | The bats tests of the shell scripts (`scripts/*.bats`). Needs bats 1.13.0 |
| `make lint` | golangci-lint, go vet (also with `GOARCH=386`) and the test-levels check. It fails on any finding |
| `make lint-levels` | The test-levels check alone (docs/testing.md section 4) |
| `make lint-md` | markdownlint on every Markdown file. It fails on any finding |
| `make readmes` | Write the README of each package inside the module from its Go comments and examples |
| `make lint-readmes` | Check that those READMEs are up to date |
| `make format` | Format the code |
| `make api-diff` | Exported API changes compared with `origin/main` |
| `make release-check` | Exported API changes since the latest release, and the suggested next version |

## Rules

- **Tests follow [docs/testing.md](docs/testing.md).** Each test file has
  one level, set by its name and build constraint; a change adds the tests
  its section 3 asks for.
- **Spec first.** Every OCPI rule cites its version, chapter and section. The
  spec source is [ocpi/ocpi](https://github.com/ocpi/ocpi), at the tag of the
  version: `v2.3.0-ed2` for OCPI 2.3.0 Edition 2.
- **When the spec is not clear,** use the spec text, then the spec examples,
  then the changelog. If none of them settles it, do not enforce a rule, and
  record the gap.
- **Unknown JSON fields are accepted.** OCPI 2.3.0 forbids refusing a payload
  because of a field the spec does not name. Return them to the caller.
- **Error text never holds a refused value.** It gives the length. A Token `uid`
  identifies a driver.
- **Standard library, and the types and HTTP library of the version, only.**
  Tests use `testing` only: no testify.
- **Report, do not decide.** Functions return errors. The package never panics,
  logs or exits, and never sends a request.
- **Minimal API.** Export only what a caller needs. Weigh every new exported
  name.
- **Definition of done.** A change updates the tests, examples, godoc,
  `doc.go`, README and a line under `Unreleased` in `CHANGELOG.md`, in the
  same pull request.
- **Package READMEs.** `make readmes` writes the README of every package
  below the module root. Change the package comment or the example, not the
  README.
- **Open points.** When the decision records leave a point open that changes the
  API, write your reading as "Proposal" in the pull request. Do not settle it alone.
- **Branches** follow [Conventional Branch](https://conventionalbranch.org/):
  `feature/`, `bugfix/`, `hotfix/`, `release/` or `chore/`, then a short
  description in lower case with hyphens.
- **Commits** follow [Conventional Commits](https://www.conventionalcommits.org/).
  Mark a breaking change with `type!:` or a `BREAKING CHANGE:` footer.
- **No AI attribution** in commits, pull requests, issues, reviews or code
  comments.
- **Plain language** (ISO 24495-1) in docs, godoc and error text: lead with
  the point, short sentences, active voice.
