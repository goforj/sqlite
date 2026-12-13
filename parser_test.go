package sqlite_test

import (
	"database/sql"
	"strings"
	"testing"

	"goforj.dev/sqlite"
)

// TestParserFrame exercises scratch-backed parser actions and reuse after a syntax error.
func TestParserFrame(t *testing.T) {
	db, err := sql.Open(sqlite.DriverName, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	for _, stmt := range []string{"CREATE TABLE x(a INTEGER PRIMARY KEY) WITHOUT badoption", "CREATE TABLE x(a INTEGER PRIMARY KEY) badoption", "SELECT #1"} {
		if _, err := db.Exec(stmt); err == nil || !strings.Contains(err.Error(), strings.Fields(stmt)[len(strings.Fields(stmt))-1]) {
			t.Fatalf("unexpected error for %s: %v", stmt, err)
		}
	}
	if _, err := db.Exec("CREATE TABLE t(a INTEGER PRIMARY KEY) STRICT, WITHOUT ROWID"); err != nil {
		t.Fatal(err)
	}
	var n int64
	if err := db.QueryRow("SELECT 2147483648 + ?1 + 1", 4).Scan(&n); err != nil || n != 2147483653 {
		t.Fatalf("got %d, %v", n, err)
	}
}
