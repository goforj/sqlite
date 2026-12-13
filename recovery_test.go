package sqlite_test

import (
	"database/sql"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"goforj.dev/sqlite"
)

// TestCrashRecovery checks that journal recovery preserves the last committed
// transaction even when the writer disappears with dirty pages on disk.
func TestCrashRecovery(t *testing.T) {
	if path := os.Getenv("SQLITE_RECOVERY_CHILD"); path != "" {
		abandonTransaction(t, path, os.Getenv("SQLITE_RECOVERY_MODE"))
		return
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"DELETE", "WAL"} {
		t.Run(mode, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "recover.db")
			cmd := exec.CommandContext(t.Context(), exe, "-test.run=^TestCrashRecovery$")
			cmd.Env = append(os.Environ(), "SQLITE_RECOVERY_CHILD="+path, "SQLITE_RECOVERY_MODE="+mode)
			out, err := cmd.CombinedOutput()
			var exit *exec.ExitError
			if !errors.As(err, &exit) || exit.ExitCode() != 47 {
				t.Fatalf("writer exited before crash point: %v %s", err, out)
			}
			suffix := "-journal"
			if mode == "WAL" {
				suffix = "-wal"
			}
			if info, err := os.Stat(path + suffix); err != nil || info.Size() == 0 {
				t.Fatalf("no journal to recover: %v", err)
			}
			db, err := sql.Open(sqlite.DriverName, path)
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			var count, valid int
			err = db.QueryRow("SELECT count(*), sum(payload=zeroblob(4096)) FROM records").Scan(&count, &valid)
			if err != nil || count != 256 || valid != count {
				t.Fatalf("rows=%d valid=%d err=%v", count, valid, err)
			}
			if _, err := db.Exec("INSERT INTO records VALUES (257, 'recovered')"); err != nil {
				t.Fatal(err)
			}
			var status string
			if err := db.QueryRow("PRAGMA integrity_check").Scan(&status); err != nil || status != "ok" {
				t.Fatalf("integrity=%q err=%v", status, err)
			}
		})
	}
}

// abandonTransaction deliberately bypasses Close and deferred rollback. A small
// cache forces dirty pages out before the process exits.
func abandonTransaction(t *testing.T, path, mode string) {
	t.Helper()
	if mode != "WAL" && mode != "DELETE" {
		t.Fatal("invalid journal mode")
	}
	db, err := sql.Open(sqlite.DriverName, path)
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	_, err = db.Exec("PRAGMA journal_mode=" + mode + `;
		PRAGMA synchronous=FULL;
		PRAGMA cache_size=8;
		PRAGMA wal_autocheckpoint=0;
		CREATE TABLE records(id INTEGER PRIMARY KEY, payload BLOB);
		WITH RECURSIVE seq(i) AS (VALUES(1) UNION ALL SELECT i+1 FROM seq WHERE i<256)
			INSERT INTO records SELECT i, zeroblob(4096) FROM seq;
		BEGIN IMMEDIATE;
		UPDATE records SET payload=randomblob(4096);
		DELETE FROM records WHERE id%2=0;
		INSERT INTO records VALUES (257, 'uncommitted');`)
	if err != nil {
		t.Fatal(err)
	}
	os.Exit(47)
}
