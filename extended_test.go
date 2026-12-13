package sqlite_test

import (
	"database/sql"
	"testing"

	"goforj.dev/sqlite"
)

// BenchmarkSQLiteExtended exercises extension and sorting paths outside the lightweight query suite.
func BenchmarkSQLiteExtended(b *testing.B) {
	db, err := sql.Open(sqlite.DriverName, ":memory:")
	if err != nil {
		b.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	_, err = db.Exec(`
 CREATE TABLE docs(id INTEGER PRIMARY KEY,title TEXT, category INTEGER);
 WITH RECURSIVE series(i) AS (VALUES(1) UNION ALL SELECT i+1 FROM series WHERE i<2048)
 INSERT INTO docs SELECT i,printf('article number %d',i),i%16 FROM series;
 CREATE VIRTUAL TABLE search USING fts5(title);
 INSERT INTO search(rowid,title) SELECT id,title FROM docs;
 CREATE VIRTUAL TABLE points USING rtree(id,lo,hi);
 INSERT INTO points SELECT id,id,id+1 FROM docs;
 CREATE TABLE dest(id INTEGER PRIMARY KEY,title TEXT,category INTEGER);
 `)
	if err != nil {
		b.Fatal(err)
	}
	for _, q := range []struct {
		name, sql string
		want      int
	}{
		{"FTS", `SELECT count(*) FROM search WHERE search MATCH '"article number"'`, 2048},
		{"RTree", `SELECT count(*) FROM points WHERE lo>=512 AND hi<=1024`, 512},
		{"Sort", `SELECT count(*) FROM (SELECT DISTINCT title FROM docs ORDER BY title DESC LIMIT 256)`, 256},
		{"Group", `SELECT sum(n) FROM (SELECT category,count(*) n FROM docs GROUP BY category)`, 2048},
		{"Recursive", `WITH RECURSIVE r(x) AS (VALUES(1) UNION ALL SELECT x+1 FROM r WHERE x<1000) SELECT sum(x) FROM r`, 500500},
		{"Bulk", `REPLACE INTO dest SELECT * FROM docs WHERE id<=128; SELECT changes()`, 128},
	} {
		b.Run(q.name, func(b *testing.B) {
			var n int
			b.ReportAllocs()
			for b.Loop() {
				if err := db.QueryRow(q.sql).Scan(&n); err != nil || n != q.want {
					b.Fatal(n, err)
				}
			}
		})
	}
}
