package sqlite_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"goforj.dev/sqlite"
)

// TestInterruptAndReuse cancels a query after it has returned a row. A second
// query on the same connection must not inherit its interrupt.
func TestInterruptAndReuse(t *testing.T) {
	db, err := sql.Open(sqlite.DriverName, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	conn, err := db.Conn(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	for range 32 {
		ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
		rows, err := conn.QueryContext(ctx, "WITH RECURSIVE seq(i) AS (SELECT 1 UNION ALL SELECT i+1 FROM seq) SELECT i FROM seq")
		if err != nil {
			cancel()
			t.Fatal(err)
		}
		if !rows.Next() {
			cancel()
			t.Fatalf("no first row: %v", rows.Err())
		}
		cancel()
		for rows.Next() {
		}
		if !errors.Is(rows.Err(), context.Canceled) {
			t.Fatalf("expected cancellation, got %v", rows.Err())
		}
		var value int
		if err := conn.QueryRowContext(t.Context(), "SELECT 42").Scan(&value); err != nil || value != 42 {
			t.Fatalf("reuse returned %d, err=%v", value, err)
		}
	}
}
