//go:build (darwin || linux || windows) && (amd64 || arm64)

package sqlite

import (
	"database/sql"
	"testing"

	"goforj.dev/sqlite/internal/abi"
	"goforj.dev/sqlite/internal/engine/sqlpart2"
	"modernc.org/libc"
)

// TestInsertReturningNativeReset checks that one native VM discards prior result
// state across successful, ignored, and failed inserts when reset and rebound.
func TestInsertReturningNativeReset(t *testing.T) {
	c, err := newConn(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := c.Close(); err != nil {
			t.Error(err)
		}
	})
	if _, err := c.Exec(`PRAGMA foreign_keys=ON;
		CREATE TABLE parent(id INTEGER PRIMARY KEY);
		INSERT INTO parent VALUES(1);
		CREATE TABLE child(id INTEGER PRIMARY KEY, parent_id INTEGER REFERENCES parent(id))`, nil); err != nil {
		t.Fatal(err)
	}
	pstmt := prepareReturningReset(t, c,
		`INSERT OR IGNORE INTO child(id, parent_id) VALUES(?, ?) RETURNING id`)
	for _, run := range []struct {
		name     string
		id       int64
		parentID int64
		wantCode int
	}{
		{name: "success", id: 10, parentID: 1, wantCode: sqlite3.SQLITE_ROW},
		{name: "ignored", id: 10, parentID: 1, wantCode: sqlite3.SQLITE_DONE},
		{name: "foreign key failure", id: 20, parentID: 999, wantCode: sqlite3.SQLITE_CONSTRAINT_FOREIGNKEY},
		{name: "success after failure", id: 30, parentID: 1, wantCode: sqlite3.SQLITE_ROW},
	} {
		if err := c.bindInt64(pstmt, 1, run.id); err != nil {
			t.Fatalf("%s: bind id: %v", run.name, err)
		}
		if err := c.bindInt64(pstmt, 2, run.parentID); err != nil {
			t.Fatalf("%s: bind parent: %v", run.name, err)
		}
		rc, err := c.step(pstmt)
		wantError := run.wantCode == sqlite3.SQLITE_CONSTRAINT_FOREIGNKEY
		if rc != run.wantCode || (err != nil) != wantError {
			t.Fatalf("%s: step = (%d, %v), want code %d, error %t", run.name, rc, err, run.wantCode, wantError)
		}
		if rc == sqlite3.SQLITE_ROW {
			if id, err := c.columnInt64(pstmt, 0); err != nil || id != run.id {
				t.Fatalf("%s: returned id = %d, error %v, want %d", run.name, id, err, run.id)
			}
			if rc, err := c.step(pstmt); err != nil || rc != sqlite3.SQLITE_DONE {
				t.Fatalf("%s: completion = (%d, %v), want SQLITE_DONE", run.name, rc, err)
			}
		}
		wantReset := int32(sqlite3.SQLITE_OK)
		if wantError {
			// Reset reports the previous execution's error while making the VM reusable.
			wantReset = sqlite3.SQLITE_CONSTRAINT_FOREIGNKEY
		}
		if rc := sqlpart2.Xsqlite3_reset(c.tls, pstmt); rc != wantReset {
			t.Fatalf("%s: reset = %d, want %d", run.name, rc, wantReset)
		}
	}
	stored := prepareReturningReset(t, c, `SELECT id FROM child ORDER BY id`)
	for _, want := range []int64{10, 30} {
		if rc, err := c.step(stored); err != nil || rc != sqlite3.SQLITE_ROW {
			t.Fatalf("stored row: step = (%d, %v), want SQLITE_ROW", rc, err)
		}
		if id, err := c.columnInt64(stored, 0); err != nil || id != want {
			t.Fatalf("stored id = %d, error %v, want %d", id, err, want)
		}
	}
	if rc, err := c.step(stored); err != nil || rc != sqlite3.SQLITE_DONE {
		t.Fatalf("stored rows: completion = (%d, %v), want SQLITE_DONE", rc, err)
	}
}

// prepareReturningReset retains the original SQL allocation because prepareV2
// advances its input pointer, and keeps the native statement alive until cleanup.
func prepareReturningReset(t *testing.T, c *conn, query string) uintptr {
	t.Helper()
	zSQL, err := libc.CString(query)
	if err != nil {
		t.Fatal(err)
	}
	defer libc.Xfree(c.tls, zSQL)
	pstmt, err := c.prepareV2(&zSQL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := c.finalize(pstmt); err != nil {
			t.Error(err)
		}
	})
	return pstmt
}

// TestReturningStorage keeps large expressions on the spillable path. A
// zeroblob can have a tiny in-memory representation even when it spans many pages.
func TestReturningStorage(t *testing.T) {
	db, err := sql.Open(DriverName, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(`CREATE TABLE t(id INTEGER PRIMARY KEY, v BLOB);
		CREATE TABLE keys(id TEXT PRIMARY KEY, rowid TEXT)`); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		query  string
		pseudo bool
	}{
		{"INSERT INTO t(v) VALUES(1) RETURNING id", true},
		{"INSERT INTO t(v) VALUES(1) RETURNING rowid AS key", true},
		{"INSERT INTO t(v) VALUES(1) RETURNING zeroblob(67108864)", false},
		{"INSERT INTO t(v) VALUES(1) RETURNING id, zeroblob(67108864)", false},
		{"INSERT INTO t(v) VALUES(zeroblob(67108864)) RETURNING v", false},
		{"INSERT INTO t(v) VALUES(1), (2) RETURNING id", false},
		{"INSERT INTO keys VALUES('a', 'b') RETURNING rowid", false},
		{"INSERT INTO keys VALUES('a', 'b') RETURNING id", false},
	} {
		t.Run(test.query, func(t *testing.T) {
			rows, err := db.Query("EXPLAIN " + test.query)
			if err != nil {
				t.Fatal(err)
			}
			defer rows.Close()
			var pseudo, ephemeral bool
			for rows.Next() {
				var op string
				var addr, p1, p2, p3, p5 int
				var p4, comment any
				if err := rows.Scan(&addr, &op, &p1, &p2, &p3, &p4, &p5, &comment); err != nil {
					t.Fatal(err)
				}
				pseudo = pseudo || op == "OpenPseudo"
				ephemeral = ephemeral || op == "OpenEphemeral"
			}
			if err := rows.Err(); err != nil {
				t.Fatal(err)
			}
			if pseudo != test.pseudo || ephemeral == test.pseudo {
				t.Fatalf("OpenPseudo=%t, OpenEphemeral=%t, want %t and %t", pseudo, ephemeral, test.pseudo, !test.pseudo)
			}
		})
	}
}
