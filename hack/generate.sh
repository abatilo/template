#!/bin/bash
set -ex

# Mirrors the reference repos: leverage the Go toolchain to fetch and run sqlc
# so we don't require a separate binary on PATH. Mise pins the version.
go tool github.com/sqlc-dev/sqlc/cmd/sqlc generate
