#!/usr/bin/env bash
set -euo pipefail

mkdir -p ./bin
CGO_ENABLED=0 go build -trimpath -ldflags="-w -s -buildid=" \
	-o ./bin/dsmrcast ./cmd/dsmrcast