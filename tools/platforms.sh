#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
export GOWORK=off CGO_ENABLED=0
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
for target in darwin/arm64 darwin/amd64 linux/amd64 linux/arm64 windows/amd64 windows/arm64 freebsd/amd64 linux/386; do
  echo "Linking $target"
  export GOOS=${target%/*} GOARCH=${target#*/}
  go test -c -o "$work/driver.test" .
  go test -c -o "$work/gorm.test" ./gorm
  if [[ "${RUN_LINUX:-0}" == 1 && $GOOS == linux && $GOARCH != 386 ]]; then
    docker run --rm --pull=never --network none \
      --mount "type=bind,src=$work,dst=/test,readonly" busybox:1.37.0 \
      sh -ec 'cd /tmp && /test/driver.test && /test/gorm.test'
  fi
done
