package comparison

import (
	"database/sql"
	"fmt"
	"math/rand/v2"
	"testing"

	_ "github.com/glebarez/go-sqlite"
	"goforj.dev/sqlite"
)

// TestCoexist runs identical operations on separate databases in the same process.
// Linking the two engines also catches registration and symbol collisions.
func TestCoexist(t *testing.T) {
	for seed := range uint64(16) {
		stock := exercise(t, "sqlite", seed)
		generated := exercise(t, sqlite.DriverName, seed)
		if len(stock) != len(generated) {
			t.Fatalf("seed %d: stock returned %d rows, generated returned %d", seed, len(stock), len(generated))
		}
		for i, want := range stock {
			if got := generated[i]; got != want {
				t.Fatalf("seed %d row %d: stock %q, generated %q", seed, i, want, got)
			}
		}
	}
}

// exercise mixes duplicate keys, rollback, boundary values, and index scans.
func exercise(t *testing.T, name string, seed uint64) []string {
	t.Helper()
	db, err := sql.Open(name, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	apply := func(query string, args ...any) {
		t.Helper()
		if _, err := db.Exec(query, args...); err != nil {
			t.Fatal(err)
		}
	}
	apply(fmt.Sprintf("PRAGMA page_size=%d", 512<<(seed%8)))
	apply("CREATE TABLE t(id INTEGER PRIMARY KEY, n INTEGER, payload TEXT); CREATE INDEX numbers ON t(n)")
	random := rand.New(rand.NewPCG(45+seed, 91))
	for i := range 2048 {
		if i%32 == 0 {
			apply("SAVEPOINT batch")
		}
		apply("INSERT OR REPLACE INTO t VALUES (?, ?, json_object('item', ?))", random.IntN(800), int64(random.Uint64()), i)
		if i%32 == 31 {
			if i%96 == 31 {
				apply("ROLLBACK TO batch")
			}
			apply("RELEASE batch")
		}
	}
	var result []string
	for _, query := range []string{
		"SELECT sqlite_source_id()",
		"PRAGMA compile_options",
		"SELECT printf('%d:%d:%d',id,n,json_extract(payload,'$.item')) FROM t INDEXED BY numbers ORDER BY n,id",
		"SELECT printf('%d:%d',id,rank() OVER (PARTITION BY id%7 ORDER BY n)) FROM t ORDER BY id",
		"SELECT printf('%d:%d:%d:%d',n,n<<id%64,n>>id%64,~n) FROM t ORDER BY id",
		"SELECT printf('%d:%!.17g:%s',id,n*1.0/17,hex(CAST(payload AS BLOB))) FROM t ORDER BY id",
		"PRAGMA integrity_check",
	} {
		rows, err := db.Query(query)
		if err != nil {
			t.Fatal(err)
		}
		for rows.Next() {
			var value string
			if err := rows.Scan(&value); err != nil {
				t.Fatal(err)
			}
			result = append(result, fmt.Sprintf("%s=%s", query, value))
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		rows.Close()
	}
	if result[len(result)-1] != "PRAGMA integrity_check=ok" {
		t.Fatal("failed integrity check")
	}
	return result
}
