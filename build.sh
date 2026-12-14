#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")"

mkdir -p build
rm -rf build/amcl \
	build/amcl-linux-amd64 build/amcl-linux-arm64 \
	build/amcl-windows-amd64 build/amcl-windows-arm64 \
	build/amcl-windows-amd64.exe build/amcl-windows-arm64.exe \
	build/amcl-darwin-amd64 build/amcl-darwin-arm64
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

targets=(
	"linux amd64"
	"linux arm64"
	"windows amd64"
	"windows arm64"
	"darwin amd64"
	"darwin arm64"
)

for target in "${targets[@]}"; do
	set -- $target
	os=$1
	arch=$2
	name="amcl-${os}-${arch}"
	binary="amcl"
	if [ "$os" = "windows" ]; then
		binary="amcl.exe"
	fi
	stage="${work}/${name}"
	mkdir -p "$stage"
	printf 'building %s/%s...\n' "$os" "$arch"
	CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" go build -trimpath -ldflags "-s -w" -o "${stage}/${binary}" .
	cp README.md LICENSE "$stage/"
	tar -czf "build/${name}.tar.gz" -C "$work" "$name"
	printf 'packed build/%s.tar.gz\n' "$name"
done
