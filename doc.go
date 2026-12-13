// Package sqlite registers a pure Go SQLite driver for database/sql.
//
// Use sql.Open(sqlite.DriverName, dsn). The separate registration allows an
// application to keep its existing SQLite driver during a staged migration.
package sqlite

import "goforj.dev/sqlite/internal/abi"

// DriverName is the database/sql registration used by this driver.
const DriverName = "goforj-sqlite"

const (
	// ConstraintUnique identifies a duplicate value in a unique index.
	ConstraintUnique = sqlite3.SQLITE_CONSTRAINT_UNIQUE
	// ConstraintPrimaryKey identifies a duplicate primary key.
	ConstraintPrimaryKey = sqlite3.SQLITE_CONSTRAINT_PRIMARYKEY
	// ConstraintForeignKey identifies a foreign key violation.
	ConstraintForeignKey = sqlite3.SQLITE_CONSTRAINT_FOREIGNKEY
)
