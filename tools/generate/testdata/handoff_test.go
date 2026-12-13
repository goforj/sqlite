package sqlite_test

import (
	"database/sql"
	"fmt"
	"goforj.dev/sqlite"
	"os"
	"testing"
)

// TestEngineHandoff lets the stock and generated test binaries take turns modifying the same database.
func TestEngineHandoff(t *testing.T) {
	path := os.Getenv("SQLITE_HANDOFF_PATH")
	if path == "" {
		t.Skip("Run python3 tools/compare.py to alternate binaries")
	}
	db, err := sql.Open(sqlite.DriverName, path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if _, err := db.Exec("PRAGMA journal_mode=WAL; CREATE TABLE IF NOT EXISTS handoff(id INTEGER PRIMARY KEY,payload TEXT); CREATE INDEX IF NOT EXISTS by_payload ON handoff(payload)"); err != nil {
		t.Fatal(err)
	}
	var before int
	if err := db.QueryRow("SELECT count(*) FROM handoff").Scan(&before); err != nil {
		t.Fatal(err)
	}
	if fmt.Sprint(before) != os.Getenv("SQLITE_HANDOFF_COUNT") {
		t.Fatalf("unexpected starting row count %d", before)
	}
	if _, err := db.Exec(`WITH RECURSIVE c(i) AS (VALUES (1) UNION ALL SELECT i+1 FROM c WHERE i<256)
 INSERT INTO handoff SELECT i+?1-9223372036854775807,printf('%06d',i+?1)||hex(zeroblob(2048)) FROM c`, before); err != nil {
		t.Fatal(err)
	}
	var matches int
	if err := db.QueryRow(`SELECT count(*) FROM handoff INDEXED BY by_payload WHERE payload=printf('%06d',id+9223372036854775807)||hex(zeroblob(2048))`).Scan(&matches); err != nil || matches != before+256 {
		t.Fatalf("valid keys %d, error %v", matches, err)
	}
	var result string
	if err := db.QueryRow("PRAGMA integrity_check").Scan(&result); err != nil || result != "ok" {
		t.Fatalf("integrity %q, error %v", result, err)
	}
}
