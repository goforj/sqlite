// Package sqlite provides the GORM dialector for goforj.dev/sqlite.
//
// Open uses the driver's separate database/sql registration. Dialector.Conn
// accepts an existing connection pool when the application owns its lifecycle.
// The adapter is generated from github.com/glebarez/sqlite v1.11.0; its upstream
// license is included in LICENSE.upstream.
package sqlite
