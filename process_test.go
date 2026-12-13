package sqlite_test

import (
	"database/sql"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"goforj.dev/sqlite"
)

// TestConcurrentWriters exercises file locking across independent processes without a private driver harness.
func TestConcurrentWriters(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "shared.db")
	child := os.Getenv("SQLITE_TEST_CHILD")
	if child != "" {
		path = os.Getenv("SQLITE_TEST_FILE")
	}
	db, err := sql.Open(sqlite.DriverName, path+"?_pragma=busy_timeout(10000)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if child != "" {
		for i := 0; i < 100; i++ {
			if _, err := db.Exec("INSERT INTO writes VALUES(?,?)", child, i); err != nil {
				t.Fatal(err)
			}
		}
		return
	}
	if _, err := db.Exec("PRAGMA journal_mode=WAL; CREATE TABLE writes(worker TEXT, seq INTEGER, PRIMARY KEY(worker, seq))"); err != nil {
		t.Fatal(err)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 4)
	for i := range 4 {
		go func() {
			cmd := exec.CommandContext(t.Context(), exe, "-test.run=^TestConcurrentWriters$")
			cmd.Env = append(os.Environ(), "SQLITE_TEST_FILE="+path, fmt.Sprintf("SQLITE_TEST_CHILD=%d", i))
			if out, err := cmd.CombinedOutput(); err != nil {
				done <- fmt.Errorf("%w: %s", err, out)
				return
			}
			done <- nil
		}()
	}
	for range 4 {
		if err := <-done; err != nil {
			t.Error(err)
		}
	}
	var count int
	if err := db.QueryRow("SELECT count(*) FROM writes").Scan(&count); err != nil || count != 400 {
		t.Fatalf("count=%d err=%v", count, err)
	}
}
