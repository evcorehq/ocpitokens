# Changelog

All notable changes to this project are listed in this file.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
with the section names of Conventional Changelog. The project follows
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Documentation

- The testing guide names PostgreSQL 16, the oldest version that EVCore supports,
  in place of 19.

## [v0.1.0] - 2026-12-31

### Features

- The package `ocpi230` has the requests of the Tokens module of OCPI 2.3.0
  Edition 2, with `ReadSenderRequest` and `ReadReceiverRequest` for a server.
  The requests come from `ocpi230messages`.

### Build System

- The shared Go tooling, the testing policy and the workflows of the OCPI
  engine.

[Unreleased]: https://github.com/evcorehq/ocpitokens/compare/v0.1.0...HEAD
[v0.1.0]: https://github.com/evcorehq/ocpitokens/releases/tag/v0.1.0
