//go:build windows && amd64

// Code generated from modernc.org/sqlite v1.63.0. DO NOT EDIT.
package sqlite3

import ()

const (
	SQLITE_STATIC    = uintptr(0)
	SQLITE_TRANSIENT = ^uintptr(0)
)

const SQLITE_ABORT = 4

const SQLITE_AUTH = 23

const SQLITE_BLOB = 4

const SQLITE_BUSY = 5

const SQLITE_CANTOPEN = 14

const SQLITE_CONSTRAINT = 19

const SQLITE_CONSTRAINT_FOREIGNKEY = 787

const SQLITE_CONSTRAINT_PRIMARYKEY = 1555

const SQLITE_CONSTRAINT_UNIQUE = 2067

const SQLITE_CORRUPT = 11

const SQLITE_DETERMINISTIC = 2048

const SQLITE_DONE = 101

const SQLITE_EMPTY = 16

const SQLITE_ERROR = 1

const SQLITE_FLOAT = 2

const SQLITE_FORMAT = 24

const SQLITE_FULL = 13

const SQLITE_INTEGER = 1

const SQLITE_INTERNAL = 2

const SQLITE_INTERRUPT = 9

const SQLITE_IOERR = 10

const SQLITE_LOCKED = 6

const SQLITE_MISMATCH = 20

const SQLITE_MISUSE = 21

const SQLITE_NOLFS = 22

const SQLITE_NOMEM = 7

const SQLITE_NOTADB = 26

const SQLITE_NOTFOUND = 12

const SQLITE_NOTICE = 27

const SQLITE_NULL = 5

const SQLITE_OK = 0

const SQLITE_OPEN_CREATE = 4

const SQLITE_OPEN_FULLMUTEX = 65536

const SQLITE_OPEN_READWRITE = 2

const SQLITE_OPEN_URI = 64

const SQLITE_PERM = 3

const SQLITE_PROTOCOL = 15

const SQLITE_RANGE = 25

const SQLITE_READONLY = 8

const SQLITE_ROW = 100

const SQLITE_SCHEMA = 17

const SQLITE_TEXT = 3

const SQLITE_TOOBIG = 18

const SQLITE_TRACE_STMT = 1

const SQLITE_UTF8 = 1

const SQLITE_WARNING = 28

type Sqlite3_value = sqlite3_value

type Ti64 = int64

type Tu16 = uint16

type Tu32 = uint32

type Tu8 = uint8

type sqlite3_value = Tsqlite3_value

type TMemValue = struct {
	Fi      [0]Ti64
	FnZero  [0]int32
	FzPType [0]uintptr
	FpDef   [0]uintptr
	Fr      float64
}

type Tsqlite3_value = struct {
	Fu        TMemValue
	Fz        uintptr
	Fn        int32
	Fflags    Tu16
	Fenc      Tu8
	FeSubtype Tu8
	Fdb       uintptr
	FszMalloc int32
	FuTemp    Tu32
	FzMalloc  uintptr
	FxDel     uintptr
}
