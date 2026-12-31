# ocpitokens

[![CI](https://github.com/evcorehq/ocpitokens/actions/workflows/ci.yml/badge.svg)](https://github.com/evcorehq/ocpitokens/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/evcorehq/ocpitokens.svg)](https://pkg.go.dev/github.com/evcorehq/ocpitokens)
[![Go version](https://img.shields.io/github/go-mod/go-version/evcorehq/ocpitokens?logo=go)](#requirements)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

`ocpitokens` reads and writes the HTTP messages of the Tokens module of OCPI
in Go: the requests and the responses, with their method, URL, headers and body.

> **Status:** in development, before v1.0.0. The package
> [ocpi230](ocpi230/README.md) writes and reads the method, URL and body of each
> request of OCPI 2.3.0 Edition 2. The package `message` of
> [ocpi230http](https://github.com/evcorehq/ocpi230http) adds the headers for a
> complete HTTP request, and writes and reads the responses.
> [CHANGELOG.md](CHANGELOG.md) lists each change.

## Overview

The library opens no connection and no database: use it with any HTTP client or
server. Each OCPI version has its own package.

| It will | It never does, and where that lives |
| --- | --- |
| Read and write each request and each response of the module | Send or serve HTTP: the program that uses it |
| Check a body against its URL | Define the objects: [ocpi230types](https://github.com/evcorehq/ocpi230types) |
| | Define what all modules share, such as the pages and the response format: [ocpi230http](https://github.com/evcorehq/ocpi230http) |

The spec source is [ocpi/ocpi](https://github.com/ocpi/ocpi/tree/v2.3.0-ed2), at
the tag `v2.3.0-ed2`. [ocpi.md](https://evcorehq.github.io/ocpi.md/ocpi230.html)
has the same text on one page.

## Requirements

- Go 1.26 or later.

## Dependencies

The library uses two modules:

| Module | Reason |
| --- | --- |
| [ocpi230types](https://github.com/evcorehq/ocpi230types) | The objects and the types of the parameters. Its errors are the errors of this library |
| [ocpi230http](https://github.com/evcorehq/ocpi230http) | What all modules share: the JSON of the objects, the headers, the pages, PATCH and the response format |

## Documentation

- [docs/](docs/README.md): design notes and architecture decision records.
- [docs/testing.md](docs/testing.md): the testing policy: the test
  levels, what a change owes, and how to run each level.
- [AGENTS.md](AGENTS.md): the commands and rules for people and coding
  agents who change this repository.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). By opening a pull request you accept
the [Contributor License Agreement](CLA.md).

## License

[MIT](LICENSE), copyright Alexis Sánchez.

The files in `ocpi230/testdata/spec` are unchanged copies of the OCPI
specification, copyright EVRoaming Foundation, under
[their own license](ocpi230/testdata/spec/SOURCE.md).
