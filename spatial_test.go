package sqlite_test

import (
	"database/sql"
	"testing"

	"goforj.dev/sqlite"
)

// TestSpatialCoordinates compares constrained index scans with exact integer and binary fraction values.
func TestSpatialCoordinates(t *testing.T) {
	for _, kind := range []string{"rtree", "rtree_i32"} {
		t.Run(kind, func(t *testing.T) {
			db, err := sql.Open(sqlite.DriverName, ":memory:")
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			db.SetMaxOpenConns(1)
			scale := "1"
			if kind == "rtree" {
				scale = "0.125"
			}
			_, err = db.Exec(`CREATE VIRTUAL TABLE pts USING ` + kind + `(id,x,y,z,w);
 CREATE TABLE ref(id INTEGER PRIMARY KEY,x,y,z,w);
 WITH RECURSIVE seq(i) AS (VALUES(-512) UNION ALL SELECT i+1 FROM seq WHERE i<512)
 INSERT INTO ref SELECT i,i*` + scale + `,(i+1)*` + scale + `,-i,1000-i FROM seq;
 INSERT INTO ref VALUES(999,-2147483648,2147483520,0,1);
 INSERT INTO pts SELECT * FROM ref`)
			if err != nil {
				t.Fatal(err)
			}
			for _, pred := range []string{"x<0", "x<=-0.125", "x=0", "y>=1", "y>1", "z<1 AND x>=-36 AND w<=1100", "x=-2147483648", "y=2147483520", "z=-17", "x=0.125"} {
				var mismatch int
				err = db.QueryRow("WITH a AS (SELECT id FROM pts WHERE " + pred + "),b AS (SELECT id FROM ref WHERE " + pred + ") SELECT (SELECT count(*) FROM (SELECT * FROM a EXCEPT SELECT * FROM b))+(SELECT count(*) FROM (SELECT * FROM b EXCEPT SELECT * FROM a))").Scan(&mismatch)
				if err != nil || mismatch != 0 {
					t.Fatal(pred, err, mismatch)
				}
			}
		})
	}
}
