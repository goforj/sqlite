package sqlite_test

import (
	"database/sql"
	"fmt"
	"path/filepath"
	"testing"

	"goforj.dev/sqlite"
)

// TestDiskDatabase checks file persistence, rollback, and common optional SQLite features.
func TestDiskDatabase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.db")
	open := func() *sql.DB {
		db, err := sql.Open(sqlite.DriverName, path)
		if err != nil {
			t.Fatal(err)
		}
		db.SetMaxOpenConns(1)
		t.Cleanup(func() { db.Close() })
		return db
	}
	db := open()
	var mode string
	if err := db.QueryRow("PRAGMA journal_mode=WAL").Scan(&mode); err != nil || mode != "wal" {
		t.Fatalf("WAL %q: %v", mode, err)
	}
	_, err := db.Exec(`CREATE TABLE authors(id INTEGER PRIMARY KEY,name TEXT UNIQUE);
 CREATE TABLE posts(id INTEGER PRIMARY KEY, author_id INTEGER REFERENCES authors(id), body TEXT);
 INSERT INTO authors VALUES(1,'Ada');
 INSERT INTO posts VALUES(1,1,'{"title":"Go"}');
 CREATE VIRTUAL TABLE search USING fts5(text);
 INSERT INTO search VALUES('sqlite portable');`)
	if err != nil {
		t.Fatal(err)
	}
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	if _, err = tx.Exec("DELETE FROM posts"); err != nil {
		t.Fatal(err)
	}
	if err = tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	db = open()
	var name, title, match string
	err = db.QueryRow(`SELECT a.name, json_extract(p.body,'$.title'),s.text FROM authors a JOIN posts p ON p.author_id=a.id JOIN search s ON s.rowid=p.id WHERE search MATCH 'portable'`).Scan(&name, &title, &match)
	if err != nil || name != "Ada" || title != "Go" || match != "sqlite portable" {
		t.Fatal(name, title, match, err)
	}
}

// BenchmarkSQLite measures both compiler escape effects and database execution costs.
func BenchmarkSQLite(b *testing.B) {
	db, err := sql.Open(sqlite.DriverName, ":memory:")
	if err != nil {
		b.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	_, err = db.Exec(`CREATE TABLE t(id INTEGER PRIMARY KEY,x TEXT, n INTEGER);
 WITH RECURSIVE numbers(i) AS (VALUES(1) UNION ALL SELECT i+1 FROM numbers WHERE i<10000)
 INSERT INTO t SELECT i,printf('hello%d',i),i%97 FROM numbers;
 CREATE INDEX idx_n ON t(n);`)
	if err != nil {
		b.Fatal(err)
	}
	for _, test := range []struct{ name, q string }{
		{"Lookup", "SELECT x FROM t WHERE id=?"},
		{"Scan", "SELECT sum(length(x)) FROM t WHERE id%3=?"},
		{"Join", "SELECT sum(a.n+b.n) FROM t a JOIN t b ON b.id=a.id+1 WHERE a.n=?"},
		{"Update", "UPDATE t SET n=n+1 WHERE id=? RETURNING n"},
	} {
		b.Run(test.name, func(b *testing.B) {
			st, err := db.Prepare(test.q)
			if err != nil {
				b.Fatal(err)
			}
			defer st.Close()
			var x any
			b.ReportAllocs()
			for b.Loop() {
				if err = st.QueryRow(1).Scan(&x); err != nil {
					b.Fatal(fmt.Errorf("%s: %w", test.name, err))
				}
			}
		})
	}
}

// TestTransientValues exercises the function identity SQLite uses for the transient destructor.
func TestTransientValues(t *testing.T) {
	db, err := sql.Open(sqlite.DriverName, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec("CREATE TABLE documents(value TEXT)"); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 256; i++ {
		value := fmt.Sprintf("record-%d", i)
		var got string
		err := db.QueryRow("INSERT INTO documents VALUES(json_object('id', ?)) RETURNING json_extract(value, '$.id')", value).Scan(&got)
		if err != nil || got != value {
			t.Fatalf("row %d got %q, err %v", i, got, err)
		}
	}
	var integrity string
	if err := db.QueryRow("PRAGMA integrity_check").Scan(&integrity); err != nil || integrity != "ok" {
		t.Fatal(integrity, err)
	}
}
