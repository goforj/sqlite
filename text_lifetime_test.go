package sqlite_test

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	"goforj.dev/sqlite"
)

// TestStatementTextLifetime keeps each scanned string across statement finalization
// and subsequent writes on the same connection, including embedded NUL bytes.
func TestStatementTextLifetime(t *testing.T) {
	db, err := sql.Open(sqlite.DriverName, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if _, err := db.Exec("CREATE TABLE t(value TEXT)"); err != nil {
		t.Fatal(err)
	}
	const query = "DELETE FROM t; INSERT INTO t VALUES (?); SELECT value FROM t"
	stmt, err := db.Prepare(query)
	if err != nil {
		t.Fatal(err)
	}
	defer stmt.Close()

	var scanned, expected []string
	for _, ctx := range []context.Context{context.Background(), t.Context()} {
		for i := range 16 {
			text := strings.Repeat(string(rune('a'+i))+"β\x00", 1024)
			var row *sql.Row
			if i%2 == 0 {
				row = db.QueryRowContext(ctx, query, text)
			} else {
				row = stmt.QueryRowContext(ctx, text)
			}
			var got string
			if err := row.Scan(&got); err != nil {
				t.Fatal(err)
			}
			scanned = append(scanned, got)
			expected = append(expected, text)
		}
		if _, err := db.ExecContext(ctx, "DELETE FROM t"); err != nil {
			t.Fatal(err)
		}
	}
	for i, want := range expected {
		if scanned[i] != want {
			t.Fatalf("result %d changed after statement reuse", i)
		}
	}
}
