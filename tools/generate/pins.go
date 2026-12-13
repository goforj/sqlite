//go:build tools

// Package pins keeps generator inputs visible to go mod tidy even though the
// generator parses their source without importing it into the executable.
package pins

import (
	_ "github.com/glebarez/go-sqlite"
	_ "modernc.org/libc"
	_ "modernc.org/sqlite/lib"
)
