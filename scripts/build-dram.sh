#!/usr/bin/env bash
# Build the Dram releases the loader tests run, from tags in a Dram checkout:
#   .tmp/dram-min     the pack's min_cli, the oldest release it supports
#   .tmp/dram-latest  the newest release tag in the checkout
# The checkout is only read. Each build carries its version, because Dram skips
# the min_cli check in an unversioned development build.
set -euo pipefail
cd "$(dirname "$0")/.."
root=$PWD
checkout=${DRAM_CLI_CHECKOUT:-/Volumes/Development/infracost/dram}
dram_git() { git -c safe.directory='*' -C "$checkout" "$@"; }

min=$(sed -n 's/^min_cli: *//p' core/pack.yaml)
latest=$(dram_git tag -l 'v*' --sort=-v:refname | sed -nE 's/^v([0-9]+\.[0-9]+\.[0-9]+)$/\1/p' | sed -n 1p)
[ -n "$min" ] && [ -n "$latest" ] || { echo "no min_cli in core/pack.yaml, or no release tag in $checkout" >&2; exit 1; }

mkdir -p .tmp/gotmp
work=$(mktemp -d "$root/.tmp/dram-src.XXXXXX")
trap 'rm -rf "$work"' EXIT

build() { # version, output
  mkdir "$work/$1"
  dram_git archive "refs/tags/v$1" | tar -x -C "$work/$1"
  (cd "$work/$1" && GOTMPDIR="$root/.tmp/gotmp" TMPDIR="$root/.tmp/gotmp" \
    go build -buildvcs=false -ldflags "-X github.com/infracost/dram/version.Version=$1" -o "$root/$2" ./cmd/dram)
  echo "$2: $("$root/$2" version)"
}

build "$min" .tmp/dram-min
if [ "$latest" = "$min" ]; then cp .tmp/dram-min .tmp/dram-latest; else build "$latest" .tmp/dram-latest; fi
