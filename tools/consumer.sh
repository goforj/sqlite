#!/usr/bin/env bash
set -euo pipefail

root=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
work=$(mktemp -d /tmp/sqlite-consumer.XXXXXXXX)
trap 'rm -rf "$work"' EXIT
export GOWORK=off CGO_ENABLED=0 GOFLAGS=-modcacherw
# Resolve the selected toolchain before isolating the module caches. A downloaded
# toolchain would otherwise leave read-only directories in both scratch caches.
goroot=$(go env GOROOT)
export PATH="$goroot/bin:$PATH" GOTOOLCHAIN=local
version=v0.0.0-lab
module=goforj.dev/sqlite
proxy="$work/proxy/$module/@v"
mkdir -p "$proxy" "$work/package" "$work/consumer"

# Package the checkout using the same module zip rules as a published release.
cat > "$work/package/go.mod" <<'MOD'
module consumer-package

go 1.24.0

require golang.org/x/mod v0.31.0
MOD
cat > "$work/package/main.go" <<'GO'
package main

import (
	"os"

	"golang.org/x/mod/module"
	"golang.org/x/mod/zip"
)

// main packages the checkout while excluding nested modules and VCS metadata.
func main() {
	f, err := os.Create(os.Args[2])
	if err != nil {
		panic(err)
	}
	if err := zip.CreateFromDir(f, module.Version{Path: "goforj.dev/sqlite", Version: "v0.0.0-lab"}, os.Args[1]); err != nil {
		panic(err)
	}
	if err := f.Close(); err != nil {
		panic(err)
	}
}
GO
(cd "$work/package" && GOMODCACHE="$work/package-cache" go run -mod=mod . "$root" "$proxy/$version.zip")
cp "$root/go.mod" "$proxy/$version.mod"
printf '{"Version":"%s","Time":"2026-01-01T00:00:00Z"}\n' "$version" > "$proxy/$version.info"
printf '%s\n' "$version" > "$proxy/list"

cat > "$work/consumer/go.mod" <<MOD
module consumer

go $(awk '$1 == "go" { print $2; exit }' "$root/go.mod")

require $module $version
MOD
cat > "$work/consumer/consumer_test.go" <<'GO'
package consumer

import (
	"database/sql"
	"testing"

	"goforj.dev/sqlite"
	sqlitegorm "goforj.dev/sqlite/gorm"
	"gorm.io/gorm"
)

// TestSQL verifies a published consumer can execute SQL without CGO.
func TestSQL(t *testing.T) {
	db, err := sql.Open(sqlite.DriverName, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec("CREATE TABLE items (name TEXT); INSERT INTO items (name) VALUES ('consumer')"); err != nil {
		t.Fatal(err)
	}
	var name string
	if err := db.QueryRow("SELECT name FROM items").Scan(&name); err != nil {
		t.Fatal(err)
	}
	if name != "consumer" {
		t.Fatalf("name = %q, want consumer", name)
	}
}

// TestGORM verifies the packaged dialector supports migration and queries.
func TestGORM(t *testing.T) {
	db, err := gorm.Open(sqlitegorm.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()
	type item struct {
		ID   uint
		Name string
	}
	if err := db.AutoMigrate(&item{}); err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&item{Name: "consumer"}).Error; err != nil {
		t.Fatal(err)
	}
	var got item
	if err := db.First(&got).Error; err != nil {
		t.Fatal(err)
	}
	if got.Name != "consumer" {
		t.Fatalf("name = %q, want consumer", got.Name)
	}
}
GO

cd "$work/consumer"
export GOMODCACHE="$work/consumer-cache"
export GOPROXY="file://$work/proxy,https://proxy.golang.org"
export GONOSUMDB="$module"
export GONOPROXY=none
# Resolve target-specific dependencies before checking each platform read-only.
go mod tidy
go test -mod=readonly -count=1 -v ./...
selected=$(go list -m -f '{{.Version}}{{if .Replace}} replaced{{end}}' "$module")
if [[ "$selected" != "$version" ]]; then
  printf 'unexpected consumer module: %s\n' "$selected" >&2
  exit 1
fi
for target in linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64; do
  GOOS=${target%/*} GOARCH=${target#*/} go list -mod=readonly -deps -test ./... > "$work/deps"
  if grep -E '^(modernc\.org/sqlite(/|$)|github\.com/glebarez/(go-sqlite|sqlite)(/|$))' "$work/deps"; then
    printf 'legacy SQLite dependency on %s\n' "$target" >&2
    exit 1
  fi
  printf 'consumer dependencies clean: %s\n' "$target"
done
