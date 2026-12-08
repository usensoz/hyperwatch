#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."
version="${1:-}"
if [[ ! "$version" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
    echo "usage: bash scripts/build-release.sh vMAJOR.MINOR.PATCH" >&2
    exit 2
fi

expected="go$(cat .go-version)"
if [[ "$(go env GOVERSION)" != "$expected" ]]; then
    echo "release build requires $expected" >&2
    exit 2
fi

export CGO_ENABLED=0
mkdir -p dist
stage=$(mktemp -d)
trap 'rm -rf -- "$stage"' EXIT
archives=()

for target in windows/amd64 windows/386 windows/arm64 linux/amd64 linux/386 linux/arm64; do
    export GOOS="${target%/*}" GOARCH="${target#*/}"
    name="hyperwatch_${version}_${GOOS}_${GOARCH}"
    dir="$stage/$name"
    mkdir -p "$dir"
    binary=hyperwatch
    if [[ "$GOOS" == "windows" ]]; then
        binary=hyperwatch.exe
    fi
    go build -trimpath -buildvcs=false -ldflags="-s -w -X main.version=$version" -o "$dir/$binary" ./cmd/hyperwatch
    cp LICENSE README.md "$dir/"
    if [[ "$GOOS" == "windows" ]]; then
        archive="$name.zip"
        rm -f -- "dist/$archive"
        root="$PWD"
        (cd "$stage" && zip -qr "$root/dist/$archive" "$name")
    else
        archive="$name.tar.gz"
        tar -czf "dist/$archive" -C "$stage" "$name"
    fi
    archives+=("$archive")
done

(cd dist && sha256sum "${archives[@]}" > SHA256SUMS.txt && sha256sum -c SHA256SUMS.txt)
