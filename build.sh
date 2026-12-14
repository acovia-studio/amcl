#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")"

mkdir -p build
CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o build/amcl .
printf 'built %s\n' "$(pwd)/build/amcl"
