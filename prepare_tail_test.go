package sqlite_test

import (
	"database/sql"
	"testing"

	"goforj.dev/sqlite"
)

// TestPrepareStatementTails checks that each prepare keeps its own statement
// and remaining SQL, including when an earlier prepare on the connection failed.
func TestPrepareStatementTails(t *testing.T) {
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
	if _, err := conn.ExecContext(t.Context(), "CREATE TABLE t (n INTEGER)"); err != nil {
		t.Fatal(err)
	}
	stmt, err := conn.PrepareContext(t.Context(), "DELETE FROM t; /* ; */ INSERT INTO t VALUES (?); SELECT n + ? FROM t")
	if err != nil {
		t.Fatal(err)
	}
	defer stmt.Close()
	for i := 1; i <= 16; i++ {
		if _, err := conn.ExecContext(t.Context(), "SELECT 1; INVALID SQL; INSERT INTO t VALUES (99)"); err == nil {
			t.Fatal("accepted invalid statement")
		}
		if _, err := conn.ExecContext(t.Context(), "-- no statement"); err != nil {
			t.Fatal(err)
		}
		var got int
		if err := stmt.QueryRowContext(t.Context(), i, i*10).Scan(&got); err != nil || got != i*11 {
			t.Fatalf("iteration %d: got %d, err = %v", i, got, err)
		}
	}
}
