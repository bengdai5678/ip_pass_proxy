#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."

out_dir=${1:-dist}
mkdir -p "$out_dir"

for arch in amd64 arm64; do
  output="$out_dir/unicorn-linux-$arch"
  printf 'Building linux/%s -> %s\n' "$arch" "$output"
  CGO_ENABLED=0 GOOS=linux GOARCH="$arch" \
    go build -trimpath -ldflags='-s -w' -o "$output" ./cmd/server
done

ls -lh "$out_dir"/unicorn-linux-*
