// Code generated from github.com/glebarez/go-sqlite v1.23.0. DO NOT EDIT.

//go:build !((darwin && arm64) || (linux && amd64) || (windows && amd64) || (linux && arm64) || (darwin && amd64) || (windows && arm64))

package sqlite3

import upstream "modernc.org/sqlite/lib"

const SQLITE_ABORT = upstream.SQLITE_ABORT
const SQLITE_AUTH = upstream.SQLITE_AUTH
const SQLITE_BLOB = upstream.SQLITE_BLOB
const SQLITE_BUSY = upstream.SQLITE_BUSY
const SQLITE_CANTOPEN = upstream.SQLITE_CANTOPEN
const SQLITE_CONSTRAINT = upstream.SQLITE_CONSTRAINT
const SQLITE_CONSTRAINT_FOREIGNKEY = upstream.SQLITE_CONSTRAINT_FOREIGNKEY
const SQLITE_CONSTRAINT_PRIMARYKEY = upstream.SQLITE_CONSTRAINT_PRIMARYKEY
const SQLITE_CONSTRAINT_UNIQUE = upstream.SQLITE_CONSTRAINT_UNIQUE
const SQLITE_CORRUPT = upstream.SQLITE_CORRUPT
const SQLITE_DETERMINISTIC = upstream.SQLITE_DETERMINISTIC
const SQLITE_DONE = upstream.SQLITE_DONE
const SQLITE_EMPTY = upstream.SQLITE_EMPTY
const SQLITE_ERROR = upstream.SQLITE_ERROR
const SQLITE_FLOAT = upstream.SQLITE_FLOAT
const SQLITE_FORMAT = upstream.SQLITE_FORMAT
const SQLITE_FULL = upstream.SQLITE_FULL
const SQLITE_INTEGER = upstream.SQLITE_INTEGER
const SQLITE_INTERNAL = upstream.SQLITE_INTERNAL
const SQLITE_INTERRUPT = upstream.SQLITE_INTERRUPT
const SQLITE_IOERR = upstream.SQLITE_IOERR
const SQLITE_LOCKED = upstream.SQLITE_LOCKED
const SQLITE_MISMATCH = upstream.SQLITE_MISMATCH
const SQLITE_MISUSE = upstream.SQLITE_MISUSE
const SQLITE_NOLFS = upstream.SQLITE_NOLFS
const SQLITE_NOMEM = upstream.SQLITE_NOMEM
const SQLITE_NOTADB = upstream.SQLITE_NOTADB
const SQLITE_NOTFOUND = upstream.SQLITE_NOTFOUND
const SQLITE_NOTICE = upstream.SQLITE_NOTICE
const SQLITE_NULL = upstream.SQLITE_NULL
const SQLITE_OK = upstream.SQLITE_OK
const SQLITE_OPEN_CREATE = upstream.SQLITE_OPEN_CREATE
const SQLITE_OPEN_FULLMUTEX = upstream.SQLITE_OPEN_FULLMUTEX
const SQLITE_OPEN_READWRITE = upstream.SQLITE_OPEN_READWRITE
const SQLITE_OPEN_URI = upstream.SQLITE_OPEN_URI
const SQLITE_PERM = upstream.SQLITE_PERM
const SQLITE_PROTOCOL = upstream.SQLITE_PROTOCOL
const SQLITE_RANGE = upstream.SQLITE_RANGE
const SQLITE_READONLY = upstream.SQLITE_READONLY
const SQLITE_ROW = upstream.SQLITE_ROW
const SQLITE_SCHEMA = upstream.SQLITE_SCHEMA
const SQLITE_TEXT = upstream.SQLITE_TEXT
const SQLITE_TOOBIG = upstream.SQLITE_TOOBIG
const SQLITE_TRACE_STMT = upstream.SQLITE_TRACE_STMT
const SQLITE_TRANSIENT = upstream.SQLITE_TRANSIENT
const SQLITE_UTF8 = upstream.SQLITE_UTF8
const SQLITE_WARNING = upstream.SQLITE_WARNING

type Sqlite3_value = upstream.Sqlite3_value

var Xsqlite3_bind_blob = upstream.Xsqlite3_bind_blob
var Xsqlite3_bind_double = upstream.Xsqlite3_bind_double
var Xsqlite3_bind_int = upstream.Xsqlite3_bind_int
var Xsqlite3_bind_int64 = upstream.Xsqlite3_bind_int64
var Xsqlite3_bind_null = upstream.Xsqlite3_bind_null
var Xsqlite3_bind_parameter_count = upstream.Xsqlite3_bind_parameter_count
var Xsqlite3_bind_parameter_name = upstream.Xsqlite3_bind_parameter_name
var Xsqlite3_bind_text = upstream.Xsqlite3_bind_text
var Xsqlite3_bind_zeroblob = upstream.Xsqlite3_bind_zeroblob
var Xsqlite3_changes = upstream.Xsqlite3_changes
var Xsqlite3_close_v2 = upstream.Xsqlite3_close_v2
var Xsqlite3_column_blob = upstream.Xsqlite3_column_blob
var Xsqlite3_column_bytes = upstream.Xsqlite3_column_bytes
var Xsqlite3_column_count = upstream.Xsqlite3_column_count
var Xsqlite3_column_decltype = upstream.Xsqlite3_column_decltype
var Xsqlite3_column_double = upstream.Xsqlite3_column_double
var Xsqlite3_column_int64 = upstream.Xsqlite3_column_int64
var Xsqlite3_column_name = upstream.Xsqlite3_column_name
var Xsqlite3_column_text = upstream.Xsqlite3_column_text
var Xsqlite3_column_type = upstream.Xsqlite3_column_type
var Xsqlite3_create_function = upstream.Xsqlite3_create_function
var Xsqlite3_errmsg = upstream.Xsqlite3_errmsg
var Xsqlite3_errstr = upstream.Xsqlite3_errstr
var Xsqlite3_exec = upstream.Xsqlite3_exec
var Xsqlite3_expanded_sql = upstream.Xsqlite3_expanded_sql
var Xsqlite3_extended_result_codes = upstream.Xsqlite3_extended_result_codes
var Xsqlite3_finalize = upstream.Xsqlite3_finalize
var Xsqlite3_interrupt = upstream.Xsqlite3_interrupt
var Xsqlite3_last_insert_rowid = upstream.Xsqlite3_last_insert_rowid
var Xsqlite3_open_v2 = upstream.Xsqlite3_open_v2
var Xsqlite3_prepare_v2 = upstream.Xsqlite3_prepare_v2
var Xsqlite3_reset = upstream.Xsqlite3_reset
var Xsqlite3_result_blob = upstream.Xsqlite3_result_blob
var Xsqlite3_result_double = upstream.Xsqlite3_result_double
var Xsqlite3_result_error = upstream.Xsqlite3_result_error
var Xsqlite3_result_error_code = upstream.Xsqlite3_result_error_code
var Xsqlite3_result_int = upstream.Xsqlite3_result_int
var Xsqlite3_result_int64 = upstream.Xsqlite3_result_int64
var Xsqlite3_result_null = upstream.Xsqlite3_result_null
var Xsqlite3_result_text = upstream.Xsqlite3_result_text
var Xsqlite3_result_zeroblob = upstream.Xsqlite3_result_zeroblob
var Xsqlite3_step = upstream.Xsqlite3_step
var Xsqlite3_trace_v2 = upstream.Xsqlite3_trace_v2
var Xsqlite3_unlock_notify = upstream.Xsqlite3_unlock_notify
var Xsqlite3_value_blob = upstream.Xsqlite3_value_blob
var Xsqlite3_value_bytes = upstream.Xsqlite3_value_bytes
var Xsqlite3_value_double = upstream.Xsqlite3_value_double
var Xsqlite3_value_int64 = upstream.Xsqlite3_value_int64
var Xsqlite3_value_text = upstream.Xsqlite3_value_text
var Xsqlite3_value_type = upstream.Xsqlite3_value_type
