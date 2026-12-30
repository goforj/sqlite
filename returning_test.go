package sqlite_test

import (
	"database/sql"
	"reflect"
	"strings"
	"testing"

	"goforj.dev/sqlite"
)

// TestInsertReturning checks result materialization and statement reuse across
// successful, suppressed, and failed inserts, including fallback execution paths.
func TestInsertReturning(t *testing.T) {
	type execution struct {
		args []any
		want [][]any
		err  string
	}
	for _, test := range []struct {
		name   string
		schema string
		query  string
		runs   []execution
		verify string
		want   [][]any
	}{
		{
			name:   "TypesAndExpressions",
			schema: `CREATE TABLE t(id INTEGER PRIMARY KEY, value TEXT)`,
			query: `INSERT INTO t(value) VALUES(?) RETURNING id, value, NULL,
				9223372036854775807, -1.25, x'00ff', zeroblob(4), zeroblob(0), '', upper(value), zeroblob(513)`,
			runs: []execution{
				{args: []any{"héllo"}, want: [][]any{{int64(1), "héllo", nil, int64(9223372036854775807), -1.25, []byte{0, 255}, make([]byte, 4), []byte(nil), "", "HéLLO", make([]byte, 513)}}},
				{args: []any{"next"}, want: [][]any{{int64(2), "next", nil, int64(9223372036854775807), -1.25, []byte{0, 255}, make([]byte, 4), []byte(nil), "", "NEXT", make([]byte, 513)}}},
			},
		},
		{
			name:   "TextPrimaryKey",
			schema: `CREATE TABLE t(key TEXT PRIMARY KEY, value INTEGER)`,
			query:  `INSERT INTO t(rowid, key, value) VALUES(?, ?, ?) RETURNING key, rowid, value * 2`,
			runs: []execution{
				{args: []any{-7, "alpha", 12}, want: [][]any{{"alpha", int64(-7), int64(24)}}},
				{args: []any{0, "beta", 9}, want: [][]any{{"beta", int64(0), int64(18)}}},
			},
		},
		{
			name:   "WithoutRowID",
			schema: `CREATE TABLE t(a TEXT, b INTEGER, PRIMARY KEY(a, b)) WITHOUT ROWID`,
			query:  `INSERT INTO t VALUES(?, ?) RETURNING b, a`,
			runs: []execution{
				{args: []any{"alpha", 7}, want: [][]any{{int64(7), "alpha"}}},
				{args: []any{"alpha", 8}, want: [][]any{{int64(8), "alpha"}}},
			},
		},
		{
			name: "ReplaceWithSubquery",
			schema: `CREATE TABLE labels(key TEXT PRIMARY KEY, label TEXT);
				INSERT INTO labels VALUES ('a','first'), ('b','second');
				CREATE TABLE t(id INTEGER PRIMARY KEY AUTOINCREMENT, key TEXT UNIQUE)`,
			query: `INSERT OR REPLACE INTO t(key) VALUES(?) RETURNING id,
				(SELECT label FROM labels WHERE key=t.key), (SELECT count(*) FROM labels)`,
			runs: []execution{
				{args: []any{"a"}, want: [][]any{{int64(1), "first", int64(2)}}},
				{args: []any{"b"}, want: [][]any{{int64(2), "second", int64(2)}}},
				{args: []any{"a"}, want: [][]any{{int64(3), "first", int64(2)}}},
			},
			verify: `SELECT id, key FROM t ORDER BY id`,
			want:   [][]any{{int64(2), "b"}, {int64(3), "a"}},
		},
		{
			name:   "IgnoreConstraints",
			schema: `CREATE TABLE t(value INTEGER NOT NULL UNIQUE CHECK(value > 0))`,
			query:  `INSERT OR IGNORE INTO t VALUES(?) RETURNING value`,
			runs: []execution{
				{args: []any{1}, want: [][]any{{int64(1)}}},
				{args: []any{1}},
				{args: []any{nil}},
				{args: []any{-1}},
				{args: []any{2}, want: [][]any{{int64(2)}}},
				{args: []any{2}},
			},
			verify: `SELECT value FROM t ORDER BY value`,
			want:   [][]any{{int64(1)}, {int64(2)}},
		},
		{
			name:   "UniqueFailure",
			schema: `CREATE TABLE t(value INTEGER UNIQUE)`,
			query:  `INSERT INTO t VALUES(?) RETURNING value`,
			runs: []execution{
				{args: []any{1}, want: [][]any{{int64(1)}}},
				{args: []any{1}, err: "UNIQUE constraint failed"},
				{args: []any{2}, want: [][]any{{int64(2)}}},
			},
		},
		{
			name: "ForeignKeyFailureBeforeRow",
			schema: `PRAGMA foreign_keys=ON;
				CREATE TABLE parent(id INTEGER PRIMARY KEY);
				INSERT INTO parent VALUES(1), (2);
				CREATE TABLE t(value INTEGER REFERENCES parent(id))`,
			query: `INSERT INTO t VALUES(?) RETURNING value`,
			runs: []execution{
				{args: []any{1}, want: [][]any{{int64(1)}}},
				{args: []any{99}, err: "FOREIGN KEY constraint failed"},
				{args: []any{2}, want: [][]any{{int64(2)}}},
			},
			verify: `SELECT value FROM t ORDER BY value`,
			want:   [][]any{{int64(1)}, {int64(2)}},
		},
		{
			name: "Triggers",
			schema: `CREATE TABLE t(value INTEGER);
				CREATE TABLE audit(value INTEGER);
				CREATE TRIGGER suppress BEFORE INSERT ON t WHEN new.value < 0
					BEGIN SELECT RAISE(IGNORE); END;
				CREATE TRIGGER record AFTER INSERT ON t BEGIN
					INSERT INTO audit VALUES(new.value);
					UPDATE t SET value=value+100 WHERE rowid=new.rowid;
				END`,
			query: `INSERT INTO t VALUES(?) RETURNING value`,
			runs: []execution{
				{args: []any{1}, want: [][]any{{int64(1)}}},
				{args: []any{-1}},
				{args: []any{2}, want: [][]any{{int64(2)}}},
			},
			verify: `SELECT t.value, audit.value FROM t JOIN audit ON t.value=audit.value+100 ORDER BY t.value`,
			want:   [][]any{{int64(101), int64(1)}, {int64(102), int64(2)}},
		},
		{
			name:   "MultipleValues",
			schema: `CREATE TABLE t(value INTEGER UNIQUE)`,
			query:  `INSERT OR IGNORE INTO t VALUES(?), (?) RETURNING value`,
			runs: []execution{
				{args: []any{1, 2}, want: [][]any{{int64(1)}, {int64(2)}}},
				{args: []any{1, 3}, want: [][]any{{int64(3)}}},
				{args: []any{1, 2}},
				{args: []any{4, 5}, want: [][]any{{int64(4)}, {int64(5)}}},
			},
		},
		{
			name:   "Upsert",
			schema: `CREATE TABLE t(key TEXT PRIMARY KEY, value INTEGER)`,
			query: `INSERT INTO t VALUES(?, ?) ON CONFLICT(key) DO UPDATE
				SET value=excluded.value WHERE excluded.value > t.value RETURNING key, value`,
			runs: []execution{
				{args: []any{"alpha", 1}, want: [][]any{{"alpha", int64(1)}}},
				{args: []any{"alpha", 2}, want: [][]any{{"alpha", int64(2)}}},
				{args: []any{"alpha", 1}},
				{args: []any{"beta", 3}, want: [][]any{{"beta", int64(3)}}},
			},
			verify: `SELECT key, value FROM t ORDER BY key`,
			want:   [][]any{{"alpha", int64(2)}, {"beta", int64(3)}},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			db, err := sql.Open(sqlite.DriverName, ":memory:")
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			db.SetMaxOpenConns(1)
			if _, err := db.Exec(test.schema); err != nil {
				t.Fatal(err)
			}
			stmt, err := db.Prepare(test.query)
			if err != nil {
				t.Fatal(err)
			}
			defer stmt.Close()
			for i, run := range test.runs {
				got, err := collectReturningRows(stmt, run.args...)
				if run.err == "" && err != nil || run.err != "" && (err == nil || !strings.Contains(err.Error(), run.err)) {
					t.Fatalf("run %d: error %v, want %q", i, err, run.err)
				}
				if !reflect.DeepEqual(got, run.want) {
					t.Fatalf("run %d: rows %#v, want %#v", i, got, run.want)
				}
			}
			if test.verify != "" {
				stmt, err := db.Prepare(test.verify)
				if err != nil {
					t.Fatal(err)
				}
				defer stmt.Close()
				got, err := collectReturningRows(stmt)
				if err != nil || !reflect.DeepEqual(got, test.want) {
					t.Fatalf("stored rows %#v, want %#v: %v", got, test.want, err)
				}
			}
		})
	}
}

// TestReturningDeferredConstraint keeps transaction-level errors at commit
// even though an immediate foreign key violation must suppress the result.
func TestReturningDeferredConstraint(t *testing.T) {
	db, err := sql.Open(sqlite.DriverName, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(`PRAGMA foreign_keys=ON;
		CREATE TABLE t(id INTEGER PRIMARY KEY, parent INTEGER REFERENCES t(id) DEFERRABLE INITIALLY DEFERRED);
		BEGIN`); err != nil {
		t.Fatal(err)
	}
	var id int64
	if err := db.QueryRow(`INSERT INTO t(parent) VALUES(2) RETURNING id`).Scan(&id); err != nil || id != 1 {
		t.Fatalf("returned id %d, error %v", id, err)
	}
	if _, err := db.Exec("COMMIT"); err == nil || !strings.Contains(err.Error(), "FOREIGN KEY constraint failed") {
		t.Fatalf("commit error %v", err)
	}
	if _, err := db.Exec(`INSERT INTO t(parent) VALUES(2); COMMIT`); err != nil {
		t.Fatal(err)
	}
}

// collectReturningRows preserves driver value types and any rows exposed before
// an error so constraint failures cannot accidentally pass after yielding a row.
func collectReturningRows(stmt *sql.Stmt, args ...any) ([][]any, error) {
	rows, err := stmt.Query(args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	columns, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	var result [][]any
	for rows.Next() {
		values := make([]any, len(columns))
		targets := make([]any, len(columns))
		for i := range values {
			targets[i] = &values[i]
		}
		if err := rows.Scan(targets...); err != nil {
			return result, err
		}
		result = append(result, values)
	}
	return result, rows.Err()
}

// BenchmarkSQLiteReturning measures a complete insert and readback. Checking
// every key prevents a missing or stale row from appearing as a speedup.
func BenchmarkSQLiteReturning(b *testing.B) {
	db, err := sql.Open(sqlite.DriverName, ":memory:")
	if err != nil {
		b.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if _, err := db.Exec("CREATE TABLE entries(id INTEGER PRIMARY KEY, value TEXT NOT NULL)"); err != nil {
		b.Fatal(err)
	}
	const query = "INSERT INTO entries(value) VALUES (?) RETURNING id"
	var id, want int64
	b.ReportAllocs()
	for b.Loop() {
		want++
		if err := db.QueryRow(query, "entry").Scan(&id); err != nil {
			b.Fatal(err)
		}
		if id != want {
			b.Fatalf("generated ID %d, want %d", id, want)
		}
	}
}
