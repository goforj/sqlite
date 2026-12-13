package sqlite_test

import (
	"database/sql"
	"math"
	"slices"
	"testing"

	"goforj.dev/sqlite"
)

// TestRowIDWidths covers signed rowids and each change in SQLite's encoded key length.
func TestRowIDWidths(t *testing.T) {
	db, err := sql.Open(sqlite.DriverName, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if _, err = db.Exec("PRAGMA page_size=512; CREATE TABLE t(id INTEGER PRIMARY KEY, value BLOB)"); err != nil {
		t.Fatal(err)
	}
	ids := []int64{math.MinInt64, -1, 0, 1, math.MaxInt64}
	for i := 7; i <= 56; i += 7 {
		ids = append(ids, 1<<i-1, 1<<i)
	}
	sizes := map[int64]int{}
	for i, id := range ids {
		size := []int{7, 127, 128, 470, 4097}[i%5]
		if _, err := db.Exec("INSERT INTO t VALUES(?, zeroblob(?))", id, size); err != nil {
			t.Fatal(err)
		}
		sizes[id] = size
	}
	slices.Sort(ids)
	for _, direction := range []string{"ASC", "DESC"} {
		if direction == "DESC" {
			slices.Reverse(ids)
		}
		rows, err := db.Query("SELECT id,length(value) FROM t ORDER BY id " + direction)
		if err != nil {
			t.Fatal(err)
		}
		var got []int64
		for rows.Next() {
			var id int64
			var size int
			if err := rows.Scan(&id, &size); err != nil {
				t.Fatal(err)
			}
			if size != sizes[id] {
				t.Fatalf("row %d has length %d, expected %d", id, size, sizes[id])
			}
			got = append(got, id)
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(got, ids) {
			t.Fatalf("%s scan got %v, want %v", direction, got, ids)
		}
	}
	var integrity string
	if err := db.QueryRow("PRAGMA integrity_check").Scan(&integrity); err != nil || integrity != "ok" {
		t.Fatalf("integrity check %q, %v", integrity, err)
	}
}
