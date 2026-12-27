#!/bin/sh

# Check that the Go code and tests compile for supported runtime platforms.
#
# Usage: scripts/quality-checks/platform-build.sh
#
# FreeBSD is the primary release target; Windows, Linux and macOS are also
# supported. Checks cross-compile without a target runner; platform-specific
# runtime tests run in CI.

set -eu

for target in \
	freebsd/amd64 \
	freebsd/arm64 \
	windows/amd64 \
	windows/arm64 \
	linux/amd64 \
	linux/arm64 \
	darwin/amd64 \
	darwin/arm64
do
	os=${target%/*}
	arch=${target#*/}
	GOOS=$os GOARCH=$arch CGO_ENABLED=0 go build ./...
done

GOOS=windows GOARCH=amd64 go vet ./...
GOOS=freebsd GOARCH=amd64 go vet ./...
