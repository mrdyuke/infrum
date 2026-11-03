#!/usr/bin/env bash
#
# Cross-compile infrum release binaries into dist/.
#
# Every binary is a plain executable named infrum-<os>-<arch>, so a release
# asset can be downloaded in one step:
#   curl -fsSL https://github.com/mrdyuke/infrum/releases/latest/download/infrum-linux-amd64 -o infrum
#
# Usage:
#   ./build.sh                 # default version below
#   VERSION=0.4.0 ./build.sh   # explicit version
#   COMMIT=abc1234 ./build.sh  # explicit commit metadata

set -euo pipefail

APP="infrum"
DIST="dist"
VERSION="${VERSION:-0.1.0}"
COMMIT="${COMMIT:-$(git rev-parse --short HEAD 2>/dev/null || echo none)}"
BUILD_DATE="${BUILD_DATE:-$(date -u +%Y-%m-%dT%H:%M:%SZ)}"

LDFLAGS="-s -w -X main.version=${VERSION} -X main.commit=${COMMIT} -X main.date=${BUILD_DATE}"

TARGETS=(
	linux/amd64
	linux/arm64
	darwin/amd64
	darwin/arm64
	windows/amd64
)

rm -rf "${DIST}"
mkdir -p "${DIST}"

for target in "${TARGETS[@]}"; do
	GOOS="${target%/*}"
	GOARCH="${target#*/}"

	binary="${APP}-${GOOS}-${GOARCH}"
	if [ "${GOOS}" = "windows" ]; then
		binary="${binary}.exe"
	fi

	echo "building ${GOOS}/${GOARCH} -> ${DIST}/${binary}"
	CGO_ENABLED=0 GOOS="${GOOS}" GOARCH="${GOARCH}" \
		go build -trimpath -ldflags "${LDFLAGS}" -o "${DIST}/${binary}" .
done

echo
echo "built ${VERSION} (commit ${COMMIT}):"
ls -1 "${DIST}"
