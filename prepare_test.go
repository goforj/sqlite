package sqlite_test

import (
	"database/sql"
	"testing"

	"goforj.dev/sqlite"
)

// BenchmarkSQLitePlanning exercises allocation and cleanup on every iteration.
func BenchmarkSQLitePlanning(b *testing.B) {
	db, err := sql.Open(sqlite.DriverName, ":memory:")
	if err != nil {
		b.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if _, err = db.Exec("CREATE TABLE t(id INTEGER PRIMARY KEY,x TEXT,n INTEGER); CREATE INDEX by_n ON t(n); INSERT INTO t VALUES(1,'1.25',5)"); err != nil {
		b.Fatal(err)
	}
	for _, q := range []struct {
		name, sql string
		want      int
	}{
		{"Prepare", "SELECT sum(a.n+b.n) FROM t a JOIN t b ON b.id=a.id WHERE a.n=5 AND b.x IS NOT NULL", 10},
		{"Window", "WITH a AS (SELECT id, sum(n) OVER (ORDER BY id) AS s FROM t) SELECT s FROM a WHERE id=1", 5},
		{"Numeric", "SELECT CAST(CAST(x AS REAL)*100 AS INTEGER) FROM t WHERE id=1", 125},
		{"JSON", `SELECT sum(value) FROM json_each('[1,2,3,4]')`, 10},
	} {
		b.Run(q.name, func(b *testing.B) {
			var got int
			b.ReportAllocs()
			for b.Loop() {
				if err := db.QueryRow(q.sql).Scan(&got); err != nil {
					b.Fatal(err)
				}
				if got != q.want {
					b.Fatalf("got %d, want %d", got, q.want)
				}
			}
		})
	}
}
