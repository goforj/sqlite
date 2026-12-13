//go:build windows && arm64

// Code generated from modernc.org/sqlite v1.63.0. DO NOT EDIT.
package sqlite

import (
	_ "goforj.dev/sqlite/internal/engine/sqlbase"
	sqlinit "goforj.dev/sqlite/internal/engine/sqlinit"
	_ "goforj.dev/sqlite/internal/engine/sqlpart0"
	_ "goforj.dev/sqlite/internal/engine/sqlpart1"
	_ "goforj.dev/sqlite/internal/engine/sqlpart10"
	_ "goforj.dev/sqlite/internal/engine/sqlpart11"
	_ "goforj.dev/sqlite/internal/engine/sqlpart2"
	_ "goforj.dev/sqlite/internal/engine/sqlpart3"
	_ "goforj.dev/sqlite/internal/engine/sqlpart4"
	_ "goforj.dev/sqlite/internal/engine/sqlpart5"
	_ "goforj.dev/sqlite/internal/engine/sqlpart6"
	_ "goforj.dev/sqlite/internal/engine/sqlpart7"
	_ "goforj.dev/sqlite/internal/engine/sqlpart8"
	_ "goforj.dev/sqlite/internal/engine/sqlpart9"
)

func init() {
	sqlinit.Initialize()
}
