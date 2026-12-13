//go:build darwin && arm64

// Code generated from modernc.org/sqlite v1.63.0. DO NOT EDIT.
package sqlpart8

import (
	libc "modernc.org/libc"
	debug "runtime/debug"
	unsafe "unsafe"
)

var _ unsafe.Pointer

func callbackXsqlite3_close() func(tls *libc.TLS, db uintptr) (r int32)    { return Xsqlite3_close }
func callbackXsqlite3_close_v2() func(tls *libc.TLS, db uintptr) (r int32) { return Xsqlite3_close_v2 }
func callbackXsqlite3_db_filename() func(tls *libc.TLS, db uintptr, zDbName uintptr) (r uintptr) {
	return Xsqlite3_db_filename
}
func callbackXsqlite3_db_readonly() func(tls *libc.TLS, db uintptr, zDbName uintptr) (r int32) {
	return Xsqlite3_db_readonly
}
func callbackXsqlite3_db_status() func(tls *libc.TLS, db uintptr, op int32, pCurrent uintptr, pHighwtr uintptr, resetFlag int32) int32 {
	return Xsqlite3_db_status
}
func callbackXsqlite3_db_status64() func(tls *libc.TLS, db uintptr, op int32, pCurrent uintptr, pHighwtr uintptr, resetFlag int32) int32 {
	return Xsqlite3_db_status64
}
func callbackXsqlite3_filename_database() func(tls *libc.TLS, zFilename uintptr) (r uintptr) {
	return Xsqlite3_filename_database
}
func callbackXsqlite3_filename_wal() func(tls *libc.TLS, zFilename uintptr) (r uintptr) {
	return Xsqlite3_filename_wal
}
func callbackXsqlite3_free_filename() func(tls *libc.TLS, p uintptr) { return Xsqlite3_free_filename }
func callbackXsqlite3_mutex_alloc() func(tls *libc.TLS, id int32) (r uintptr) {
	return Xsqlite3_mutex_alloc
}
func callbackXsqlite3_uri_int64() func(tls *libc.TLS, zFilename uintptr, zParam uintptr, bDflt Tsqlite3_int64) (r Tsqlite3_int64) {
	return Xsqlite3_uri_int64
}
func callbackXsqlite3_uri_parameter() func(tls *libc.TLS, zFilename uintptr, zParam uintptr) (r uintptr) {
	return Xsqlite3_uri_parameter
}
func callbackXsqlite3_value_free() func(tls *libc.TLS, pOld uintptr) { return Xsqlite3_value_free }
func callbackXsqlite3_wal_checkpoint() func(tls *libc.TLS, db uintptr, zDb uintptr) (r int32) {
	return Xsqlite3_wal_checkpoint
}
func callbackXsqlite3_wal_hook() func(tls *libc.TLS, db uintptr, __ccgo_fp_xCallback uintptr, pArg uintptr) (r uintptr) {
	return Xsqlite3_wal_hook
}
func callbackXsqlite3_backup_init() func(tls *libc.TLS, pDestDb uintptr, zDestDb uintptr, pSrcDb uintptr, zSrcDb uintptr) (r uintptr) {
	return Xsqlite3_backup_init
}
func callbackXsqlite3_deserialize() func(tls *libc.TLS, db uintptr, zSchema uintptr, pData uintptr, szDb Tsqlite3_int64, szBuf Tsqlite3_int64, mFlags uint32) (r int32) {
	return Xsqlite3_deserialize
}
func callbackXsqlite3_randomness() func(tls *libc.TLS, N int32, pBuf uintptr) {
	return Xsqlite3_randomness
}
func callbackXsqlite3_serialize() func(tls *libc.TLS, db uintptr, zSchema uintptr, piSize uintptr, mFlags uint32) (r uintptr) {
	return Xsqlite3_serialize
}
func callbackXsqlite3_unlock_notify() func(tls *libc.TLS, db uintptr, __ccgo_fp_xNotify uintptr, _pArg uintptr) (r int32) {
	return Xsqlite3_unlock_notify
}
func callbackXsqlite3_value_dup() func(tls *libc.TLS, pOrig uintptr) (r uintptr) {
	return Xsqlite3_value_dup
}
func callbackXsqlite3_wal_checkpoint_v2() func(tls *libc.TLS, db uintptr, zDb uintptr, eMode int32, pnLog uintptr, pnCkpt uintptr) (r int32) {
	return Xsqlite3_wal_checkpoint_v2
}
func callback_walHandleException() func(tls *libc.TLS, pWal uintptr) (r int32) {
	return _walHandleException
}
func callbackXsqlite3_backup_step() func(tls *libc.TLS, p uintptr, nPage int32) (r int32) {
	return Xsqlite3_backup_step
}
func callbackXsqlite3_value_blob() func(tls *libc.TLS, pVal uintptr) (r uintptr) {
	return Xsqlite3_value_blob
}
func callbackXsqlite3_backup_finish() func(tls *libc.TLS, p uintptr) (r int32) {
	return Xsqlite3_backup_finish
}
func callbackXsqlite3_txn_state() func(tls *libc.TLS, db uintptr, zSchema uintptr) (r int32) {
	return Xsqlite3_txn_state
}
func callbackXsqlite3_wal_autocheckpoint() func(tls *libc.TLS, db uintptr, nFrame int32) (r int32) {
	return Xsqlite3_wal_autocheckpoint
}
func callback_sqlite3WalDefaultHook() func(tls *libc.TLS, pClientData uintptr, db uintptr, zDb uintptr, nFrame int32) (r int32) {
	return _sqlite3WalDefaultHook
}
func callbackXsqlite3_filename_journal() func(tls *libc.TLS, zFilename uintptr) (r uintptr) {
	return Xsqlite3_filename_journal
}
func callbackXsqlite3_uri_key() func(tls *libc.TLS, zFilename uintptr, N int32) (r uintptr) {
	return Xsqlite3_uri_key
}

//go:linkname sehCaught goforj.dev/sqlite/internal/engine/sqlbase.sehCaught
func sehCaught(pWal uintptr, e any) (addr uintptr, ok bool)

//go:linkname sehLog goforj.dev/sqlite/internal/engine/sqlbase.sehLog
func sehLog(tls *libc.TLS, addr uintptr)

//go:linkname _sqlite3SafetyCheckSickOrOk goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3SafetyCheckSickOrOk
func _sqlite3SafetyCheckSickOrOk(tls *libc.TLS, db uintptr) (r int32)

//go:linkname _sqlite3ReportError goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ReportError
func _sqlite3ReportError(tls *libc.TLS, iErr int32, lineno int32, zType uintptr) (r int32)

//go:linkname __ccgo_ts goforj.dev/sqlite/internal/engine/sqlbase.__ccgo_ts
var __ccgo_ts uintptr

//go:linkname Xsqlite3_mutex_enter goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_mutex_enter
func Xsqlite3_mutex_enter(tls *libc.TLS, p uintptr)

//go:linkname _btreeEnterAll goforj.dev/sqlite/internal/engine/sqlpart9._btreeEnterAll
func _btreeEnterAll(tls *libc.TLS, db uintptr)

//go:linkname _sqlite3VtabUnlock goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3VtabUnlock
func _sqlite3VtabUnlock(tls *libc.TLS, pVTab uintptr)

//go:linkname _sqlite3VtabUnlockList goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3VtabUnlockList
func _sqlite3VtabUnlockList(tls *libc.TLS, db uintptr)

//go:linkname _btreeLeaveAll goforj.dev/sqlite/internal/engine/sqlpart9._btreeLeaveAll
func _btreeLeaveAll(tls *libc.TLS, db uintptr)

//go:linkname _callFinaliser goforj.dev/sqlite/internal/engine/sqlpart11._callFinaliser
func _callFinaliser(tls *libc.TLS, db uintptr, offset int32)

//go:linkname _sqlite3ErrorWithMsg goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3ErrorWithMsg
func _sqlite3ErrorWithMsg(tls *libc.TLS, db uintptr, err_code int32, zFormat uintptr, va uintptr)

//go:linkname Xsqlite3_mutex_leave goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_mutex_leave
func Xsqlite3_mutex_leave(tls *libc.TLS, p uintptr)

//go:linkname Xsqlite3_free goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_free
func Xsqlite3_free(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3LeaveMutexAndCloseZombie goforj.dev/sqlite/internal/engine/sqlpart1._sqlite3LeaveMutexAndCloseZombie
func _sqlite3LeaveMutexAndCloseZombie(tls *libc.TLS, db uintptr)

//go:linkname Xsqlite3_stricmp goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_stricmp
func Xsqlite3_stricmp(tls *libc.TLS, zLeft uintptr, zRight uintptr) (r int32)

//go:linkname _memdb_vfs goforj.dev/sqlite/internal/engine/sqlbase._memdb_vfs
var _memdb_vfs Tsqlite3_vfs

//go:linkname _zFake goforj.dev/sqlite/internal/engine/sqlbase._zFake
var _zFake [8]int8

//go:linkname _sqlite3BtreePager goforj.dev/sqlite/internal/engine/sqlbase._sqlite3BtreePager
func _sqlite3BtreePager(tls *libc.TLS, p uintptr) (r uintptr)

//go:linkname _sqlite3Config goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Config
var _sqlite3Config TSqlite3Config

//go:linkname _sqlite3MallocSize goforj.dev/sqlite/internal/engine/sqlbase._sqlite3MallocSize
func _sqlite3MallocSize(tls *libc.TLS, p uintptr) (r int32)

//go:linkname Xsqlite3_msize goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_msize
func Xsqlite3_msize(tls *libc.TLS, p uintptr) (r Tsqlite3_uint64)

//go:linkname _sqlite3DeleteTrigger goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3DeleteTrigger
func _sqlite3DeleteTrigger(tls *libc.TLS, db unsafe.Pointer, pTrigger uintptr)

//go:linkname _sqlite3DeleteTable goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3DeleteTable
func _sqlite3DeleteTable(tls *libc.TLS, db unsafe.Pointer, pTable uintptr)

//go:linkname _sqlite3VdbeDelete goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3VdbeDelete
func _sqlite3VdbeDelete(tls *libc.TLS, p uintptr)

//go:linkname Xsqlite3_initialize goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_initialize
func Xsqlite3_initialize(tls *libc.TLS) (r int32)

//go:linkname _sqlite3MutexInit goforj.dev/sqlite/internal/engine/sqlbase._sqlite3MutexInit
func _sqlite3MutexInit(tls *libc.TLS) (r int32)

//go:linkname _sqlite3CtypeMap goforj.dev/sqlite/internal/engine/sqlbase._sqlite3CtypeMap
var _sqlite3CtypeMap [256]uint8

//go:linkname _sqlite3Atoi64 goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Atoi64
func _sqlite3Atoi64(tls *libc.TLS, zNum uintptr, pNum unsafe.Pointer, length int32, enc Tu8) (r int32)

//go:linkname _sqlite3ValueFree goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ValueFree
func _sqlite3ValueFree(tls *libc.TLS, v uintptr)

//go:linkname _sqlite3BtreeEnter goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3BtreeEnter
func _sqlite3BtreeEnter(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3_exec__ccgo_gp goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3_exec__ccgo_gp
func _sqlite3_exec__ccgo_gp(tls *libc.TLS, db uintptr, zSql uintptr, __ccgo_fp_xCallback Tsqlite3_callback, pArg uintptr, pzErrMsg unsafe.Pointer) (r int32)

//go:linkname _modernc_seh_inject goforj.dev/sqlite/internal/engine/sqlbase._modernc_seh_inject
func _modernc_seh_inject(tls *libc.TLS, pWal uintptr)

//go:linkname _sqlite3Realloc goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Realloc
func _sqlite3Realloc(tls *libc.TLS, pOld uintptr, nBytes Tu64) (r uintptr)

//go:linkname _sqlite3MallocZero goforj.dev/sqlite/internal/engine/sqlbase._sqlite3MallocZero
func _sqlite3MallocZero(tls *libc.TLS, n Tu64) (r uintptr)

//go:linkname _sqlite3FaultSim goforj.dev/sqlite/internal/engine/sqlbase._sqlite3FaultSim
func _sqlite3FaultSim(tls *libc.TLS, iTest int32) (r int32)

//go:linkname _sqlite3OsRead goforj.dev/sqlite/internal/engine/sqlbase._sqlite3OsRead
func _sqlite3OsRead(tls *libc.TLS, id uintptr, pBuf uintptr, amt int32, offset Ti64) (r int32)

//go:linkname _sqlite3Get4byte goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Get4byte
func _sqlite3Get4byte(tls *libc.TLS, p unsafe.Pointer) (r Tu32)

//go:linkname _sqlite3Malloc goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Malloc
func _sqlite3Malloc(tls *libc.TLS, n Tu64) (r uintptr)

//go:linkname Xsqlite3_log goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_log
func Xsqlite3_log(tls *libc.TLS, iErrCode int32, zFormat uintptr, va uintptr)

//go:linkname _sqlite3OsUnfetch goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3OsUnfetch
func _sqlite3OsUnfetch(tls *libc.TLS, id uintptr, iOff Ti64, p uintptr) (r int32)

//go:linkname _sqlite3OsWrite goforj.dev/sqlite/internal/engine/sqlbase._sqlite3OsWrite
func _sqlite3OsWrite(tls *libc.TLS, id uintptr, pBuf uintptr, amt int32, offset Ti64) (r int32)

//go:linkname _sqlite3MutexAlloc goforj.dev/sqlite/internal/engine/sqlbase._sqlite3MutexAlloc
func _sqlite3MutexAlloc(tls *libc.TLS, id int32) (r uintptr)

//go:linkname _sqlite3Prng goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Prng
var _sqlite3Prng Tsqlite3PrngType

//go:linkname Xsqlite3_vfs_find goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_vfs_find
func Xsqlite3_vfs_find(tls *libc.TLS, zVfs uintptr) (r uintptr)

//go:linkname _chacha20_init goforj.dev/sqlite/internal/engine/sqlbase._chacha20_init
var _chacha20_init [4]Tu32

//go:linkname _sqlite3Put4byte goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Put4byte
func _sqlite3Put4byte(tls *libc.TLS, p unsafe.Pointer, v Tu32)

//go:linkname _sqlite3BtreeLeave goforj.dev/sqlite/internal/engine/sqlbase._sqlite3BtreeLeave
func _sqlite3BtreeLeave(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3Error goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3Error
func _sqlite3Error(tls *libc.TLS, db uintptr, err_code int32)

//go:linkname _sqlite3ApiExit goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3ApiExit
func _sqlite3ApiExit(tls *libc.TLS, db uintptr, rc int32) (r int32)

//go:linkname _sqlite3PendingByte goforj.dev/sqlite/internal/engine/sqlbase._sqlite3PendingByte
var _sqlite3PendingByte int32

//go:linkname _sqlite3PagerGet goforj.dev/sqlite/internal/engine/sqlbase._sqlite3PagerGet
func _sqlite3PagerGet(tls *libc.TLS, pPager uintptr, pgno TPgno, ppPage uintptr, flags int32) (r int32)

//go:linkname _sqlite3PagerWrite goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3PagerWrite
func _sqlite3PagerWrite(tls *libc.TLS, pPg uintptr) (r int32)

//go:linkname _sqlite3PagerUnrefNotNull goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3PagerUnrefNotNull
func _sqlite3PagerUnrefNotNull(tls *libc.TLS, pPg uintptr)

//go:linkname _pcache1_g goforj.dev/sqlite/internal/engine/sqlbase._pcache1_g
var _pcache1_g TPCacheGlobal

//go:linkname _sqlite3StatusHighwater goforj.dev/sqlite/internal/engine/sqlbase._sqlite3StatusHighwater
func _sqlite3StatusHighwater(tls *libc.TLS, op int32, X int32)

//go:linkname _sqlite3StatusUp goforj.dev/sqlite/internal/engine/sqlbase._sqlite3StatusUp
func _sqlite3StatusUp(tls *libc.TLS, op int32, N int32)

//go:linkname _sqlite3PagerLookup goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3PagerLookup
func _sqlite3PagerLookup(tls *libc.TLS, pPager uintptr, pgno TPgno) (r uintptr)

//go:linkname _sqlite3BitvecCreate goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3BitvecCreate
func _sqlite3BitvecCreate(tls *libc.TLS, iSize Tu32) (r uintptr)

//go:linkname _sqlite3BitvecSet goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3BitvecSet
func _sqlite3BitvecSet(tls *libc.TLS, p uintptr, i Tu32) (r int32)

//go:linkname _sqlite3VdbeAddOp3 goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3VdbeAddOp3
func _sqlite3VdbeAddOp3(tls *libc.TLS, p uintptr, op int32, p1 int32, p2 int32, p3 int32) (r int32)

//go:linkname Xsqlite3_file_control goforj.dev/sqlite/internal/engine/sqlpart11.Xsqlite3_file_control
func Xsqlite3_file_control(tls *libc.TLS, db uintptr, zDbName uintptr, op int32, pArg uintptr) (r int32)

//go:linkname _memdb_io_methods goforj.dev/sqlite/internal/engine/sqlbase._memdb_io_methods
var _memdb_io_methods Tsqlite3_io_methods

//go:linkname Xsqlite3_aggregate_context goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_aggregate_context
func Xsqlite3_aggregate_context(tls *libc.TLS, p uintptr, nByte int32) (r uintptr)

//go:linkname Xsqlite3_result_value goforj.dev/sqlite/internal/engine/sqlpart3.Xsqlite3_result_value
func Xsqlite3_result_value(tls *libc.TLS, pCtx uintptr, pValue uintptr)

//go:linkname _pcache1PinPage goforj.dev/sqlite/internal/engine/sqlbase._pcache1PinPage
func _pcache1PinPage(tls *libc.TLS, pPage uintptr) (r uintptr)

//go:linkname _pcache1FetchStage2 goforj.dev/sqlite/internal/engine/sqlbase._pcache1FetchStage2
func _pcache1FetchStage2(tls *libc.TLS, pCache uintptr, iKey uint32, createFlag int32) (r uintptr)

//go:linkname _pcache1RemoveFromHash goforj.dev/sqlite/internal/engine/sqlbase._pcache1RemoveFromHash
func _pcache1RemoveFromHash(tls *libc.TLS, pPage uintptr, freeFlag int32)

//go:linkname _pcache1FreePage goforj.dev/sqlite/internal/engine/sqlbase._pcache1FreePage
func _pcache1FreePage(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3VdbeMemSetInt64 goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeMemSetInt64
func _sqlite3VdbeMemSetInt64(tls *libc.TLS, pMem uintptr, val Ti64)

//go:linkname _sqlite3Hooks goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Hooks
var _sqlite3Hooks TBenignMallocHooks

//go:linkname _newDatabase goforj.dev/sqlite/internal/engine/sqlpart6._newDatabase
func _newDatabase(tls *libc.TLS, pBt uintptr) (r int32)

//go:linkname _sqlite3BlockedList goforj.dev/sqlite/internal/engine/sqlbase._sqlite3BlockedList
var _sqlite3BlockedList uintptr

//go:linkname _sqlite3OsClose goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3OsClose
func _sqlite3OsClose(tls *libc.TLS, pId uintptr)

//go:linkname _sqlite3OsOpen goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3OsOpen
func _sqlite3OsOpen(tls *libc.TLS, pVfs uintptr, zPath uintptr, pFile uintptr, flags int32, pFlagsOut uintptr) (r int32)

//go:linkname _sqlite3OsDeviceCharacteristics goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3OsDeviceCharacteristics
func _sqlite3OsDeviceCharacteristics(tls *libc.TLS, id uintptr) (r int32)

//go:linkname _setGetterMethod goforj.dev/sqlite/internal/engine/sqlpart11._setGetterMethod
func _setGetterMethod(tls *libc.TLS, pPager uintptr)

//go:linkname _sqlite3OsSleep goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3OsSleep
func _sqlite3OsSleep(tls *libc.TLS, pVfs uintptr, nMicro int32) (r int32)

//go:linkname Xsqlite3_malloc goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_malloc
func Xsqlite3_malloc(tls *libc.TLS, n int32) (r uintptr)

//go:linkname _sqlite3ParseObjectInit goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3ParseObjectInit
func _sqlite3ParseObjectInit(tls *libc.TLS, pParse uintptr, db uintptr)

//go:linkname _sqlite3OpenTempDatabase goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3OpenTempDatabase
func _sqlite3OpenTempDatabase(tls *libc.TLS, pParse unsafe.Pointer) (r int32)

//go:linkname _sqlite3DbFree__ccgo_gp goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbFree__ccgo_gp
func _sqlite3DbFree__ccgo_gp(tls *libc.TLS, db unsafe.Pointer, p uintptr)

//go:linkname _sqlite3ParseObjectReset goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ParseObjectReset
func _sqlite3ParseObjectReset(tls *libc.TLS, pParse unsafe.Pointer)

//go:linkname _sqlite3BtreeTxnState goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3BtreeTxnState
func _sqlite3BtreeTxnState(tls *libc.TLS, p uintptr) (r int32)

//go:linkname Xsqlite3_mprintf goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_mprintf
func Xsqlite3_mprintf(tls *libc.TLS, zFormat uintptr, va uintptr) (r uintptr)

//go:linkname _sqlite3SafetyCheckOk goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3SafetyCheckOk
func _sqlite3SafetyCheckOk(tls *libc.TLS, db uintptr) (r int32)

//go:linkname Xsqlite3_stmt_isexplain goforj.dev/sqlite/internal/engine/sqlpart11.Xsqlite3_stmt_isexplain
func Xsqlite3_stmt_isexplain(tls *libc.TLS, pStmt uintptr) (r int32)

//go:linkname _sqlite3ErrorMsg goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ErrorMsg
func _sqlite3ErrorMsg(tls *libc.TLS, pParse unsafe.Pointer, zFormat uintptr, va uintptr)

//go:linkname _sqlite3DbStrNDup goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbStrNDup
func _sqlite3DbStrNDup(tls *libc.TLS, db uintptr, z uintptr, n Tu64) (r uintptr)

//go:linkname _sqlite3RunParser goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3RunParser
func _sqlite3RunParser(tls *libc.TLS, pParse uintptr, zSql uintptr) (r int32)

//go:linkname _sqlite3VdbeSetSql goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3VdbeSetSql
func _sqlite3VdbeSetSql(tls *libc.TLS, p uintptr, z uintptr, n int32, prepFlags Tu8)

//go:linkname _schemaIsValid goforj.dev/sqlite/internal/engine/sqlpart0._schemaIsValid
func _schemaIsValid(tls *libc.TLS, pParse unsafe.Pointer)

//go:linkname _sqlite3VdbeFinalize goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3VdbeFinalize
func _sqlite3VdbeFinalize(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _sqlite3ErrorClear goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3ErrorClear
func _sqlite3ErrorClear(tls *libc.TLS, db uintptr)

//go:linkname _sqlite3ResetOneSchema goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ResetOneSchema
func _sqlite3ResetOneSchema(tls *libc.TLS, db uintptr, iDb int32)

//go:linkname Xsqlite3_step goforj.dev/sqlite/internal/engine/sqlpart2.Xsqlite3_step
func Xsqlite3_step(tls *libc.TLS, pStmt uintptr) (r int32)

//go:linkname Xsqlite3_finalize goforj.dev/sqlite/internal/engine/sqlpart2.Xsqlite3_finalize
func Xsqlite3_finalize(tls *libc.TLS, pStmt uintptr) (r int32)

//go:linkname Xsqlite3_column_int64 goforj.dev/sqlite/internal/engine/sqlpart9.Xsqlite3_column_int64
func Xsqlite3_column_int64(tls *libc.TLS, pStmt uintptr, i int32) (r Tsqlite_int64)

//go:linkname Xsqlite3_reset goforj.dev/sqlite/internal/engine/sqlpart2.Xsqlite3_reset
func Xsqlite3_reset(tls *libc.TLS, pStmt uintptr) (r int32)

//go:linkname Xsqlite3_column_int goforj.dev/sqlite/internal/engine/sqlpart9.Xsqlite3_column_int
func Xsqlite3_column_int(tls *libc.TLS, pStmt uintptr, i int32) (r int32)

//go:linkname _sqlite3VdbeMemMakeWriteable goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeMemMakeWriteable
func _sqlite3VdbeMemMakeWriteable(tls *libc.TLS, pMem uintptr) (r int32)

//go:linkname _afpUnlock goforj.dev/sqlite/internal/engine/sqlbase._afpUnlock
func _afpUnlock(tls *libc.TLS, id uintptr, eFileLock int32) (r int32)

//go:linkname _unixBigLock goforj.dev/sqlite/internal/engine/sqlbase._unixBigLock
var _unixBigLock uintptr

//go:linkname _aSyscall goforj.dev/sqlite/internal/engine/sqlbase._aSyscall
var _aSyscall [29]Tunix_syscall

//go:linkname _inodeList goforj.dev/sqlite/internal/engine/sqlbase._inodeList
var _inodeList uintptr

//go:linkname Xsqlite3_mutex_free goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_mutex_free
func Xsqlite3_mutex_free(tls *libc.TLS, p uintptr)

//go:linkname Xsqlite3_str_append goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_str_append
func Xsqlite3_str_append(tls *libc.TLS, p uintptr, z uintptr, N int32)

//go:linkname Xsqlite3_str_vappendf goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_str_vappendf
func Xsqlite3_str_vappendf(tls *libc.TLS, pAccum uintptr, fmt uintptr, ap Tva_list)

//go:linkname _checkPtrmap goforj.dev/sqlite/internal/engine/sqlpart0._checkPtrmap
func _checkPtrmap(tls *libc.TLS, pCheck uintptr, iChild TPgno, eType Tu8, iParent TPgno)

//go:linkname _unixRemapfile goforj.dev/sqlite/internal/engine/sqlinit._unixRemapfile
func _unixRemapfile(tls *libc.TLS, pFd uintptr, nNew Ti64)

//go:linkname _ptrmapPageno goforj.dev/sqlite/internal/engine/sqlpart2._ptrmapPageno
func _ptrmapPageno(tls *libc.TLS, pBt uintptr, pgno TPgno) (r TPgno)

//go:linkname _pager_playback goforj.dev/sqlite/internal/engine/sqlpart11._pager_playback
func _pager_playback(tls *libc.TLS, pPager uintptr, isHot int32) (r int32)

//go:linkname _pager_error goforj.dev/sqlite/internal/engine/sqlpart2._pager_error
func _pager_error(tls *libc.TLS, pPager uintptr, rc int32) (r int32)

//go:linkname _pager_reset goforj.dev/sqlite/internal/engine/sqlpart7._pager_reset
func _pager_reset(tls *libc.TLS, pPager uintptr)

//go:linkname _pager_unlock goforj.dev/sqlite/internal/engine/sqlpart7._pager_unlock
func _pager_unlock(tls *libc.TLS, pPager uintptr)

//go:linkname _zMagicHeader goforj.dev/sqlite/internal/engine/sqlbase._zMagicHeader
var _zMagicHeader [16]int8

//go:linkname _sqlite3PagerUnrefPageOne goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3PagerUnrefPageOne
func _sqlite3PagerUnrefPageOne(tls *libc.TLS, pPg uintptr)

//go:linkname _pcache1Free goforj.dev/sqlite/internal/engine/sqlbase._pcache1Free
func _pcache1Free(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3PagerSetPagesize goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3PagerSetPagesize
func _sqlite3PagerSetPagesize(tls *libc.TLS, pPager uintptr, pPageSize unsafe.Pointer, nReserve int32) (r int32)

//go:linkname _sqlite3WritableSchema goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3WritableSchema
func _sqlite3WritableSchema(tls *libc.TLS, db uintptr) (r int32)

//go:linkname Xsqlite3_value_numeric_type goforj.dev/sqlite/internal/engine/sqlpart3.Xsqlite3_value_numeric_type
func Xsqlite3_value_numeric_type(tls *libc.TLS, pVal uintptr) (r int32)

//go:linkname _sqlite3VdbeIntValue goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeIntValue
func _sqlite3VdbeIntValue(tls *libc.TLS, pMem uintptr) (r Ti64)

//go:linkname _sqlite3VdbeRealValue goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeRealValue
func _sqlite3VdbeRealValue(tls *libc.TLS, pMem uintptr) (r float64)

//go:linkname _sqlite3RealToI64 goforj.dev/sqlite/internal/engine/sqlbase._sqlite3RealToI64
func _sqlite3RealToI64(tls *libc.TLS, r float64) (r1 Ti64)

//go:linkname Xsqlite3_result_error_nomem goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_result_error_nomem
func Xsqlite3_result_error_nomem(tls *libc.TLS, pCtx uintptr)

//go:linkname Xsqlite3_result_error goforj.dev/sqlite/internal/engine/sqlpart9.Xsqlite3_result_error
func Xsqlite3_result_error(tls *libc.TLS, pCtx uintptr, z uintptr, n int32)

//go:linkname Xsqlite3_snprintf goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_snprintf
func Xsqlite3_snprintf(tls *libc.TLS, n int32, zBuf uintptr, zFormat uintptr, va uintptr) (r uintptr)

//go:linkname _pager_write_changecounter goforj.dev/sqlite/internal/engine/sqlpart5._pager_write_changecounter
func _pager_write_changecounter(tls *libc.TLS, pPg uintptr)

//go:linkname _proxyConchLock goforj.dev/sqlite/internal/engine/sqlbase._proxyConchLock
func _proxyConchLock(tls *libc.TLS, pFile uintptr, myHostID uintptr, lockType int32) (r int32)

//go:linkname _autolockIoFinder goforj.dev/sqlite/internal/engine/sqlbase._autolockIoFinder
var _autolockIoFinder uintptr

//go:linkname _fillInUnixFile goforj.dev/sqlite/internal/engine/sqlinit._fillInUnixFile
func _fillInUnixFile(tls *libc.TLS, pVfs uintptr, h int32, pId uintptr, zFilename uintptr, ctrlFlags int32) (r int32)

//go:linkname _sqlite3DbStrDup goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbStrDup
func _sqlite3DbStrDup(tls *libc.TLS, db uintptr, z uintptr) (r uintptr)

//go:linkname _afpIoMethods goforj.dev/sqlite/internal/engine/sqlbase._afpIoMethods
var _afpIoMethods Tsqlite3_io_methods

//go:linkname _proxyIoMethods goforj.dev/sqlite/internal/engine/sqlbase._proxyIoMethods
var _proxyIoMethods Tsqlite3_io_methods

//go:linkname _proxyTransformUnixFile goforj.dev/sqlite/internal/engine/sqlinit._proxyTransformUnixFile
func _proxyTransformUnixFile(tls *libc.TLS, pFile uintptr, path uintptr) (r int32)

//go:linkname _dotlockIoMethods goforj.dev/sqlite/internal/engine/sqlbase._dotlockIoMethods
var _dotlockIoMethods Tsqlite3_io_methods

//go:linkname _sqlite3AuthCheck goforj.dev/sqlite/internal/engine/sqlbase._sqlite3AuthCheck
func _sqlite3AuthCheck(tls *libc.TLS, pParse uintptr, code int32, zArg1 uintptr, zArg2 uintptr, zArg3 uintptr) (r int32)

//go:linkname _sqlite3GetVdbe goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3GetVdbe
func _sqlite3GetVdbe(tls *libc.TLS, pParse uintptr) (r uintptr)

//go:linkname _btreeInvokeBusyHandler goforj.dev/sqlite/internal/engine/sqlpart11._btreeInvokeBusyHandler
func _btreeInvokeBusyHandler(tls *libc.TLS, pArg uintptr) (r int32)

//go:linkname _sqlite3WalExclusiveMode goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3WalExclusiveMode
func _sqlite3WalExclusiveMode(tls *libc.TLS, pWal uintptr, op int32) (r int32)

//go:linkname _unlockBtreeIfUnused goforj.dev/sqlite/internal/engine/sqlpart2._unlockBtreeIfUnused
func _unlockBtreeIfUnused(tls *libc.TLS, pBt uintptr)

//go:linkname _sqlite3PagerOpenSavepoint goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3PagerOpenSavepoint
func _sqlite3PagerOpenSavepoint(tls *libc.TLS, pPager uintptr, nSavepoint int32) (r int32)

//go:linkname _sqlite3PagerIsMemdb goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3PagerIsMemdb
func _sqlite3PagerIsMemdb(tls *libc.TLS, pPager uintptr) (r int32)

//go:linkname _sqlite3BtreeUpdateMeta goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3BtreeUpdateMeta
func _sqlite3BtreeUpdateMeta(tls *libc.TLS, p uintptr, idx int32, iMeta Tu32) (r int32)

//go:linkname _sqlite3ResetAllSchemasOfConnection goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3ResetAllSchemasOfConnection
func _sqlite3ResetAllSchemasOfConnection(tls *libc.TLS, db uintptr)

//go:linkname _pagerFlushOnCommit goforj.dev/sqlite/internal/engine/sqlpart7._pagerFlushOnCommit
func _pagerFlushOnCommit(tls *libc.TLS, pPager uintptr, bCommit int32) (r int32)

//go:linkname _sqlite3BackupRestart goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3BackupRestart
func _sqlite3BackupRestart(tls *libc.TLS, pBackup uintptr)

//go:linkname _sqlite3PcacheDirtyList goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3PcacheDirtyList
func _sqlite3PcacheDirtyList(tls *libc.TLS, pCache uintptr) (r uintptr)

//go:linkname _sqlite3PcacheCleanAll goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3PcacheCleanAll
func _sqlite3PcacheCleanAll(tls *libc.TLS, pCache uintptr)

//go:linkname _journalHdrOffset goforj.dev/sqlite/internal/engine/sqlpart11._journalHdrOffset
func _journalHdrOffset(tls *libc.TLS, pPager uintptr) (r Ti64)

//go:linkname _write32bits goforj.dev/sqlite/internal/engine/sqlpart5._write32bits
func _write32bits(tls *libc.TLS, fd uintptr, offset Ti64, val Tu32) (r int32)

//go:linkname _aJournalMagic goforj.dev/sqlite/internal/engine/sqlbase._aJournalMagic
var _aJournalMagic [8]uint8

//go:linkname _syncJournal goforj.dev/sqlite/internal/engine/sqlpart11._syncJournal
func _syncJournal(tls *libc.TLS, pPager uintptr, newHdr int32) (r int32)

//go:linkname _pager_write_pagelist goforj.dev/sqlite/internal/engine/sqlpart11._pager_write_pagelist
func _pager_write_pagelist(tls *libc.TLS, pPager uintptr, pList uintptr) (r int32)

//go:linkname _pager_truncate goforj.dev/sqlite/internal/engine/sqlpart7._pager_truncate
func _pager_truncate(tls *libc.TLS, pPager uintptr, nPage TPgno) (r int32)

//go:linkname _sqlite3BtreeCommitPhaseTwo goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3BtreeCommitPhaseTwo
func _sqlite3BtreeCommitPhaseTwo(tls *libc.TLS, p uintptr, bCleanup int32) (r int32)

//go:linkname _sqlite3BtreeCommitPhaseOne goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3BtreeCommitPhaseOne
func _sqlite3BtreeCommitPhaseOne(tls *libc.TLS, p uintptr, zSuperJrnl uintptr) (r int32)

//go:linkname _saveAllCursors goforj.dev/sqlite/internal/engine/sqlpart2._saveAllCursors
func _saveAllCursors(tls *libc.TLS, pBt uintptr, iRoot TPgno, pExcept uintptr) (r int32)

//go:linkname _sqlite3BtreeTripAllCursors goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3BtreeTripAllCursors
func _sqlite3BtreeTripAllCursors(tls *libc.TLS, pBtree uintptr, errCode int32, writeOnly int32) (r int32)

//go:linkname _sqlite3PagerRollback goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3PagerRollback
func _sqlite3PagerRollback(tls *libc.TLS, pPager uintptr) (r int32)

//go:linkname _btreeClearHasContent goforj.dev/sqlite/internal/engine/sqlpart2._btreeClearHasContent
func _btreeClearHasContent(tls *libc.TLS, pBt uintptr)

//go:linkname _btreeEndTransaction goforj.dev/sqlite/internal/engine/sqlpart2._btreeEndTransaction
func _btreeEndTransaction(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3BtreeGetReserveNoMutex goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3BtreeGetReserveNoMutex
func _sqlite3BtreeGetReserveNoMutex(tls *libc.TLS, p uintptr) (r int32)

//go:linkname Xsqlite3_column_text goforj.dev/sqlite/internal/engine/sqlpart9.Xsqlite3_column_text
func Xsqlite3_column_text(tls *libc.TLS, pStmt uintptr, i int32) (r uintptr)

//go:linkname _statResetCsr goforj.dev/sqlite/internal/engine/sqlpart2._statResetCsr
func _statResetCsr(tls *libc.TLS, pCsr uintptr)

//go:linkname _statDecodePage goforj.dev/sqlite/internal/engine/sqlpart10._statDecodePage
func _statDecodePage(tls *libc.TLS, pBt uintptr, p uintptr) (r int32)

//go:linkname _sqlite3ValueText goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ValueText
func _sqlite3ValueText(tls *libc.TLS, pVal uintptr, enc Tu8) (r uintptr)

//go:linkname _sqlite3ValueBytes goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ValueBytes
func _sqlite3ValueBytes(tls *libc.TLS, pVal uintptr, enc Tu8) (r int32)

//go:linkname _sqlite3AppendOneUtf8Character goforj.dev/sqlite/internal/engine/sqlbase._sqlite3AppendOneUtf8Character
func _sqlite3AppendOneUtf8Character(tls *libc.TLS, zOut unsafe.Pointer, v Tu32) (r int32)

//go:linkname Xsqlite3_result_text64 goforj.dev/sqlite/internal/engine/sqlpart3.Xsqlite3_result_text64
func Xsqlite3_result_text64(tls *libc.TLS, pCtx uintptr, z uintptr, n Tsqlite3_uint64, __ccgo_fp_xDel uintptr, enc uint8)

//go:linkname _unixTempFileDir goforj.dev/sqlite/internal/engine/sqlinit._unixTempFileDir
func _unixTempFileDir(tls *libc.TLS) (r uintptr)

//go:linkname _randomnessPid goforj.dev/sqlite/internal/engine/sqlbase._randomnessPid
var _randomnessPid int32

//go:linkname _posixUnlock goforj.dev/sqlite/internal/engine/sqlbase._posixUnlock
func _posixUnlock(tls *libc.TLS, id uintptr, eFileLock int32, handleNFSUnlock int32) (r int32)

//go:linkname _unixOpenSharedMemory goforj.dev/sqlite/internal/engine/sqlbase._unixOpenSharedMemory
func _unixOpenSharedMemory(tls *libc.TLS, pDbFd uintptr) (r int32)

//go:linkname _pgsz goforj.dev/sqlite/internal/engine/sqlbase._pgsz
var _pgsz int32

//go:linkname _appendOnePathElement goforj.dev/sqlite/internal/engine/sqlinit._appendOnePathElement
func _appendOnePathElement(tls *libc.TLS, pPath uintptr, zName uintptr, nName int32)

//go:linkname _subjRequiresPage goforj.dev/sqlite/internal/engine/sqlpart5._subjRequiresPage
func _subjRequiresPage(tls *libc.TLS, pPg uintptr) (r int32)

//go:linkname _subjournalPage goforj.dev/sqlite/internal/engine/sqlpart5._subjournalPage
func _subjournalPage(tls *libc.TLS, pPg uintptr) (r int32)

//go:linkname _sqlite3PcacheDrop goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3PcacheDrop
func _sqlite3PcacheDrop(tls *libc.TLS, p uintptr)

//go:linkname _pcacheManageDirtyList goforj.dev/sqlite/internal/engine/sqlpart11._pcacheManageDirtyList
func _pcacheManageDirtyList(tls *libc.TLS, pPage uintptr, addRemove Tu8)

//go:linkname _sqlite3PcacheMakeDirty goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3PcacheMakeDirty
func _sqlite3PcacheMakeDirty(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3BitvecClear goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3BitvecClear
func _sqlite3BitvecClear(tls *libc.TLS, p uintptr, i Tu32, pBuf uintptr)

//go:linkname _setChildPtrmaps goforj.dev/sqlite/internal/engine/sqlpart0._setChildPtrmaps
func _setChildPtrmaps(tls *libc.TLS, pPage uintptr) (r int32)

//go:linkname _modifyPagePointer goforj.dev/sqlite/internal/engine/sqlpart1._modifyPagePointer
func _modifyPagePointer(tls *libc.TLS, pPage uintptr, iFrom TPgno, iTo TPgno, eType Tu8) (r int32)

//go:linkname _S goforj.dev/sqlite/internal/engine/sqlbase._S
var _S int32

//go:linkname _E goforj.dev/sqlite/internal/engine/sqlbase._E
var _E int32

//go:linkname _sqlite3VdbeMemExpandBlob goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeMemExpandBlob
func _sqlite3VdbeMemExpandBlob(tls *libc.TLS, pMem uintptr) (r int32)

//go:linkname _aType goforj.dev/sqlite/internal/engine/sqlbase._aType
var _aType [64]Tu8

//go:linkname _sqlite3DbReallocOrFree goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbReallocOrFree
func _sqlite3DbReallocOrFree(tls *libc.TLS, db uintptr, p uintptr, n Tu64) (r uintptr)

//go:linkname _sqlite3OomFault goforj.dev/sqlite/internal/engine/sqlbase._sqlite3OomFault
func _sqlite3OomFault(tls *libc.TLS, db uintptr) (r uintptr)

//go:linkname _mem0 goforj.dev/sqlite/internal/engine/sqlbase._mem0
var _mem0 TMem0Global

//go:linkname _sqlite3OsDlClose goforj.dev/sqlite/internal/engine/sqlpart4._sqlite3OsDlClose
func _sqlite3OsDlClose(tls *libc.TLS, pVfs uintptr, pHandle uintptr)

//go:linkname callbackXsqlite3_free goforj.dev/sqlite/internal/engine/sqlbase.callbackXsqlite3_free
func callbackXsqlite3_free() func(tls *libc.TLS, p uintptr)

const walIndexPgsz = 32768

func _modernc_seh_try(tls *libc.TLS, pWal, xBody, pArg, xOnFault uintptr) (rc int32) {
	prev := debug.SetPanicOnFault(true)
	defer func() {
		debug.SetPanicOnFault(prev)
		e := recover()
		if e == nil {
			return
		}
		addr, ok := sehCaught(pWal, e)
		if !ok {
			panic(e)
		}
		sehLog(tls, addr)
		if xOnFault != 0 {
			rc = (*(*func(*libc.TLS, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{xOnFault})))(tls, pWal)
			return
		}
		rc = SQLITE_IOERR_IN_PAGE
	}()
	return (*(*func(*libc.TLS, uintptr, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{xBody})))(tls, pWal, pArg)
}

func sehInWalIndex(pWal, addr uintptr) bool {
	if pWal == 0 {
		return false
	}
	w := (*TWal)(unsafe.Pointer(pWal))
	for i := 0; i < int(w.FnWiData); i++ {
		p := *(*uintptr)(unsafe.Pointer(w.FapWiData + uintptr(i)*unsafe.Sizeof(uintptr(0))))
		if p != 0 && addr >= p && addr-p < walIndexPgsz {
			return true
		}
	}
	return false
}

const BTCF_Multiple = 32

const CURSOR_INVALID = 1

const CURSOR_VALID = 0

const DIRECT_MODE = 0

const EACCES = 13

const EBUSY = 16

const EEXIST = 17

const EINTR = 4

const EIO = 5

const ENXIO = 6

const EPERM = 1

const ERANGE = 34

const EXCLUSIVE_LOCK = 4

const HASHTABLE_NPAGE = 4096

const MAX_SECTOR_SIZE = 65536

const NO_LOCK = 0

const OP_AutoCommit = 1

const OP_Halt = 71

const OP_IfPos = 60

const OP_ResultRow = 85

const OP_Transaction = 2

const OS_VXWORKS = 0

const PAGER_GET_READONLY = 2

const PAGER_JOURNALMODE_DELETE = 0

const PAGER_JOURNALMODE_WAL = 5

const PAGER_OPEN = 0

const PAGER_READER = 1

const PAGER_WRITER_FINISHED = 5

const PAGER_WRITER_LOCKED = 2

const PCACHE_DIRTYLIST_FRONT = 3

const PTRMAP_FREEPAGE = 2

const PTRMAP_OVERFLOW2 = 4

const READMARK_NOT_USED = 4294967295

const READ_LOCK = 1

const RESERVED_LOCK = 2

const SCHEMA_ROOT = 1

const SHARED_LOCK = 1

const SHARED_SIZE = 510

const SQLITE_ACCESS_EXISTS = 0

const SQLITE_BUSY = 5

const SQLITE_CANTOPEN = 14

const SQLITE_CHECKPOINT_PASSIVE = 0

const SQLITE_CORRUPT = 11

const SQLITE_DBSTATUS_CACHE_HIT = 7

const SQLITE_DBSTATUS_CACHE_MISS = 8

const SQLITE_DBSTATUS_CACHE_SPILL = 12

const SQLITE_DBSTATUS_CACHE_USED = 1

const SQLITE_DBSTATUS_CACHE_USED_SHARED = 11

const SQLITE_DBSTATUS_CACHE_WRITE = 9

const SQLITE_DBSTATUS_DEFERRED_FKS = 10

const SQLITE_DBSTATUS_LOOKASIDE_HIT = 4

const SQLITE_DBSTATUS_LOOKASIDE_MISS_FULL = 6

const SQLITE_DBSTATUS_LOOKASIDE_MISS_SIZE = 5

const SQLITE_DBSTATUS_LOOKASIDE_USED = 0

const SQLITE_DBSTATUS_SCHEMA_USED = 2

const SQLITE_DBSTATUS_STMT_USED = 3

const SQLITE_DBSTATUS_TEMPBUF_SPILL = 13

const SQLITE_DEFAULT_SECTOR_SIZE = 4096

const SQLITE_DONE = 101

const SQLITE_ERROR = 1

const SQLITE_FCNTL_CKPT_DONE = 37

const SQLITE_FCNTL_CKPT_START = 39

const SQLITE_FCNTL_FILE_POINTER = 7

const SQLITE_FCNTL_GET_LOCKPROXYFILE = 2

const SQLITE_FCNTL_MMAP_SIZE = 18

const SQLITE_FCNTL_OVERWRITE = 11

const SQLITE_FCNTL_PERSIST_WAL = 10

const SQLITE_FCNTL_SET_LOCKPROXYFILE = 3

const SQLITE_FCNTL_SIZE_HINT = 5

const SQLITE_FCNTL_SYNC = 21

const SQLITE_FCNTL_ZIPVFS = 25

const SQLITE_FLOAT = 2

const SQLITE_FULL = 13

const SQLITE_INTEGER = 1

const SQLITE_INTERRUPT = 9

const SQLITE_IOERR = 10

const SQLITE_IOERR_IN_PAGE = 8714

const SQLITE_LOCKED = 6

const SQLITE_LOCK_EXCLUSIVE = 4

const SQLITE_LOCK_PENDING = 3

const SQLITE_LOCK_RESERVED = 2

const SQLITE_LOCK_SHARED = 1

const SQLITE_MISUSE = 21

const SQLITE_MUTEX_STATIC_MAIN = 2

const SQLITE_MUTEX_STATIC_PRNG = 5

const SQLITE_MUTEX_STATIC_VFS1 = 11

const SQLITE_NOMEM = 7

const SQLITE_NOTADB = 26

const SQLITE_NOTFOUND = 12

const SQLITE_OK = 0

const SQLITE_PERM = 3

const SQLITE_PREPARE_SAVESQL = 128

const SQLITE_PROTOCOL = 15

const SQLITE_READONLY = 8

const SQLITE_STATE_ZOMBIE = 167

const SQLITE_STATUS_PAGECACHE_OVERFLOW = 2

const SQLITE_STATUS_PAGECACHE_SIZE = 7

const SQLITE_STATUS_PAGECACHE_USED = 1

const SQLITE_SYNC_NORMAL = 2

const SQLITE_TOOBIG = 18

const SQLITE_TRACE_CLOSE = 8

const SQLITE_TRANSACTION = 22

const SQLITE_TXN_NONE = 0

const SQLITE_UTF8 = 1

const SQLITE_UTF8_ZT = 16

const SQLITE_WARNING = 28

type TBenignMallocHooks = struct {
	FxBenignBegin uintptr
	FxBenignEnd   uintptr
}

type TBtLock = struct {
	FpBtree uintptr
	FiTable TPgno
	FeLock  Tu8
	FpNext  uintptr
}

type TBtShared = struct {
	FpPager          uintptr
	Fdb              uintptr
	FpCursor         uintptr
	FpPage1          uintptr
	FopenFlags       Tu8
	FautoVacuum      Tu8
	FincrVacuum      Tu8
	FbDoTruncate     Tu8
	FinTransaction   Tu8
	Fmax1bytePayload Tu8
	FnReserveWanted  Tu8
	FbtsFlags        Tu16
	FmaxLocal        Tu16
	FminLocal        Tu16
	FmaxLeaf         Tu16
	FminLeaf         Tu16
	FpageSize        Tu32
	FusableSize      Tu32
	FnTransaction    int32
	FnPage           Tu32
	FpSchema         uintptr
	FxFreeSchema     uintptr
	Fmutex           uintptr
	FpHasContent     uintptr
	FnRef            int32
	FpNext           uintptr
	FpLock           uintptr
	FpWriter         uintptr
	FpTmpSpace       uintptr
	FnPreformatSize  int32
}

type TBtree = struct {
	Fdb             uintptr
	FpBt            uintptr
	FinTrans        Tu8
	Fsharable       Tu8
	Flocked         Tu8
	FhasIncrblobCur Tu8
	FwantToLock     int32
	FnBackup        int32
	FiBDataVersion  Tu32
	FpNext          uintptr
	FpPrev          uintptr
	Flock           TBtLock
}

type TBusyHandler = struct {
	FxBusyHandler uintptr
	FpBusyArg     uintptr
	FnBusy        int32
}

type TDb = struct {
	FzDbSName     uintptr
	FpBt          uintptr
	Fsafety_level Tu8
	FbSyncSet     Tu8
	FpSchema      uintptr
}

type TDbClientData = struct {
	FpNext       uintptr
	FpData       uintptr
	FxDestructor uintptr
}

type TDbpageTable = struct {
	Fbase      Tsqlite3_vtab
	Fdb        uintptr
	FiDbTrunc  int32
	FpgnoTrunc TPgno
}

type TFts5Config = struct {
	Fdb                    uintptr
	FpGlobal               uintptr
	FzDb                   uintptr
	FzName                 uintptr
	FnCol                  int32
	FazCol                 uintptr
	FabUnindexed           uintptr
	FnPrefix               int32
	FaPrefix               uintptr
	FeContent              int32
	FbContentlessDelete    int32
	FbContentlessUnindexed int32
	FzContent              uintptr
	FzContentRowid         uintptr
	FbColumnsize           int32
	FbTokendata            int32
	FbLocale               int32
	FeDetail               int32
	FzContentExprlist      uintptr
	Ft                     TFts5TokenizerConfig
	FbLock                 int32
	FiVersion              int32
	FiCookie               int32
	Fpgsz                  int32
	FnAutomerge            int32
	FnCrisisMerge          int32
	FnUsermerge            int32
	FnHashSize             int32
	FzRank                 uintptr
	FzRankArgs             uintptr
	FbSecureDelete         int32
	FnDeleteMerge          int32
	FbPrefixInsttoken      int32
	FpzErrmsg              uintptr
}

type TFts5TokenizerConfig = struct {
	FpTok     uintptr
	FpApi2    uintptr
	FpApi1    uintptr
	FazArg    uintptr
	FnArg     int32
	FePattern int32
	FpLocale  uintptr
	FnLocale  int32
}

type TFuncDestructor = struct {
	FnRef      int32
	FxDestroy  uintptr
	FpUserData uintptr
}

type THash = struct {
	Fhtsize uint32
	Fcount  uint32
	Ffirst  uintptr
	Fht     uintptr
}

type THashElem = struct {
	Fnext uintptr
	Fprev uintptr
	Fdata uintptr
	FpKey uintptr
	Fh    uint32
}

type TLastValueCtx = struct {
	FpVal uintptr
	FnVal int32
}

type TLogEst = int16

type TLookaside = struct {
	FbDisable   Tu32
	Fsz         Tu16
	FszTrue     Tu16
	FbMalloced  Tu8
	FnSlot      Tu32
	FanStat     [3]Tu32
	FpInit      uintptr
	FpFree      uintptr
	FpSmallInit uintptr
	FpSmallFree uintptr
	FpMiddle    uintptr
	FpStart     uintptr
	FpEnd       uintptr
	FpTrueEnd   uintptr
}

type TLookasideSlot = struct{ FpNext uintptr }

type TMemFile = struct {
	Fbase   Tsqlite3_file
	FpStore uintptr
	FeLock  int32
}

type TMemPage = struct {
	FisInit          Tu8
	FintKey          Tu8
	FintKeyLeaf      Tu8
	Fpgno            TPgno
	Fleaf            Tu8
	FhdrOffset       Tu8
	FchildPtrSize    Tu8
	Fmax1bytePayload Tu8
	FnOverflow       Tu8
	FmaxLocal        Tu16
	FminLocal        Tu16
	FcellOffset      Tu16
	FnFree           int32
	FnCell           Tu16
	FmaskPage        Tu16
	FaiOvfl          [4]Tu16
	FapOvfl          [4]uintptr
	FpBt             uintptr
	FaData           uintptr
	FaDataEnd        uintptr
	FaCellIdx        uintptr
	FaDataOfst       uintptr
	FpDbPage         uintptr
	FxCellSize       uintptr
	FxParseCell      uintptr
}

type TModule = struct {
	FpModule    uintptr
	FzName      uintptr
	FnRefModule int32
	FpAux       uintptr
	FxDestroy   uintptr
	FpEpoTab    uintptr
}

type TPCache1 = struct {
	FpGroup          uintptr
	FpnPurgeable     uintptr
	FszPage          int32
	FszExtra         int32
	FszAlloc         int32
	FbPurgeable      int32
	FnMin            uint32
	FnMax            uint32
	Fn90pct          uint32
	FiMaxKey         uint32
	FnPurgeableDummy uint32
	FnRecyclable     uint32
	FnPage           uint32
	FnHash           uint32
	FapHash          uintptr
	FpFree           uintptr
	FpBulk           uintptr
}

type TPCacheGlobal = struct {
	Fgrp            TPGroup
	FisInit         int32
	FseparateCache  int32
	FnInitPage      int32
	FszSlot         int32
	FnSlot          int32
	FnReserve       int32
	FpStart         uintptr
	FpEnd           uintptr
	Fmutex          uintptr
	FpFree          uintptr
	FnFreeSlot      int32
	FbUnderPressure int32
}

type TPGroup = struct {
	Fmutex      uintptr
	FnMaxPage   uint32
	FnMinPage   uint32
	FmxPinned   uint32
	FnPurgeable uint32
	Flru        TPgHdr1
}

type TPgFreeslot = struct{ FpNext uintptr }

type TPgHdr = TDbPage

type TPgHdr1 = struct {
	Fpage        Tsqlite3_pcache_page
	FiKey        uint32
	FisBulkLocal Tu16
	FisAnchor    Tu16
	FpNext       uintptr
	FpCache      uintptr
	FpLruNext    uintptr
	FpLruPrev    uintptr
}

type TPgno = uint32

const TRANS_NONE = 0

const TRANS_READ = 1

const TRANS_WRITE = 2

type TRbuObjIter = struct {
	FpTblIter   uintptr
	FpIdxIter   uintptr
	FnTblCol    int32
	FazTblCol   uintptr
	FazTblType  uintptr
	FaiSrcOrder uintptr
	FabTblPk    uintptr
	FabNotNull  uintptr
	FabIndexed  uintptr
	FeType      int32
	FbCleanup   int32
	FzTbl       uintptr
	FzDataTbl   uintptr
	FzIdx       uintptr
	FiTnum      int32
	FiPkTnum    int32
	FbUnique    int32
	FnIndex     int32
	FnCol       int32
	FpSelect    uintptr
	FpInsert    uintptr
	FpDelete    uintptr
	FpTmpInsert uintptr
	FnIdxCol    int32
	FaIdxCol    uintptr
	FzIdxSql    uintptr
	FpRbuUpdate uintptr
}

type TSchema = struct {
	Fschema_cookie int32
	FiGeneration   int32
	FtblHash       THash
	FidxHash       THash
	FtrigHash      THash
	FfkeyHash      THash
	FpSeqTab       uintptr
	Ffile_format   Tu8
	Fenc           Tu8
	FschemaFlags   Tu16
	Fcache_size    int32
}

type TStatCell = struct {
	FnLocal    int32
	FiChildPg  Tu32
	FnOvfl     int32
	FaOvfl     uintptr
	FnLastOvfl int32
	FiOvfl     int32
}

type TStatPage = struct {
	FiPgno         Tu32
	FaPg           uintptr
	FiCell         int32
	FzPath         uintptr
	Fflags         Tu8
	FnCell         int32
	FnUnused       int32
	FaCell         uintptr
	FiRightChildPg Tu32
	FnMxPayload    int32
}

type TStatTable = struct {
	Fbase Tsqlite3_vtab
	Fdb   uintptr
	FiDb  int32
}

type TStrAccum = struct {
	Fdb          uintptr
	FzText       uintptr
	FnAlloc      Tu32
	FmxAlloc     Tu32
	FnChar       Tu32
	FaccError    Tu8
	FprintfFlags Tu8
}

type TTable = struct {
	FzName      uintptr
	FaCol       uintptr
	FpIndex     uintptr
	FzColAff    uintptr
	FpCheck     uintptr
	Ftnum       TPgno
	FnTabRef    Tu32
	FtabFlags   Tu32
	FiPKey      Ti16
	FnCol       Ti16
	FnNVCol     Ti16
	FnRowLogEst TLogEst
	FszTabRow   TLogEst
	FkeyConf    Tu8
	FeTabType   Tu8
	Fu          struct {
		Fview [0]struct{ FpSelect uintptr }
		Fvtab [0]struct {
			FnArg  int32
			FazArg uintptr
			Fp     uintptr
		}
		Ftab struct {
			FaddColOffset int32
			FpFKey        uintptr
			FpDfltList    uintptr
		}
	}
	FpTrigger uintptr
	FpSchema  uintptr
	FaHx      [16]Tu8
}

type TTableLock = struct {
	FiDb         int32
	FiTab        TPgno
	FisWriteLock Tu8
	FzLockName   uintptr
}

type TToken = struct {
	Fz uintptr
	Fn uint32
}

type TTriggerPrg = struct {
	FpTrigger uintptr
	FpNext    uintptr
	FpProgram uintptr
	Forconf   int32
	FaColmask [2]Tu32
}

type TVTable = struct {
	Fdb          uintptr
	FpMod        uintptr
	FpVtab       uintptr
	FnRef        int32
	FbConstraint Tu8
	FbAllSchemas Tu8
	FeVtabRisk   Tu8
	FiSavepoint  int32
	FpNext       uintptr
}

type TWalCkptInfo = struct {
	FnBackfill          Tu32
	FaReadMark          [5]Tu32
	FaLock              [8]Tu8
	FnBackfillAttempted Tu32
	FnotUsed0           Tu32
}

type TWalHashLoc = struct {
	FaHash uintptr
	FaPgno uintptr
	FiZero Tu32
}

type TWalIndexHdr = struct {
	FiVersion    Tu32
	Funused      Tu32
	FiChange     Tu32
	FisInit      Tu8
	FbigEndCksum Tu8
	FszPage      Tu16
	FmxFrame     Tu32
	FnPage       Tu32
	FaFrameCksum [2]Tu32
	FaSalt       [2]Tu32
	FaCksum      [2]Tu32
}

type TWalSegment = struct {
	FiNext  int32
	FaIndex uintptr
	FaPgno  uintptr
	FnEntry int32
	FiZero  int32
}

type TWalSehCheckpoint = struct {
	Frc         int32
	FpisChanged uintptr
	FeMode2     int32
	FxBusy2     uintptr
	FpBusyArg   uintptr
	Fdb         uintptr
	Fsync_flags int32
	FnBuf       int32
	FzBuf       uintptr
	FpnLog      uintptr
	FpnCkpt     uintptr
}

type TWalSehFindFrame = struct {
	Fpgno   TPgno
	FpiRead uintptr
}

type TWalSehFrames = struct {
	FszPage     int32
	FpList      uintptr
	FnTruncate  TPgno
	FisCommit   int32
	Fsync_flags int32
}

type Tbft = uint32

type Tht_slot = uint16

type Ti16 = int16

type Ti64 = int64

type Ti8 = int8

type Tint32_t = int32

type Toff_t = int64

type Trbu_vfs = struct {
	Fbase     Tsqlite3_vfs
	FpRealVfs uintptr
	Fmutex    uintptr
	FpRbu     uintptr
	FpMain    uintptr
	FpMainRbu uintptr
}

type Tsqlite3InitInfo = struct {
	FnewTnum       TPgno
	FiDb           Tu8
	Fbusy          Tu8
	F__ccgo_align3 [2]byte
	F__ccgo8       uint8
	FazInit        uintptr
}

type Tsqlite3PrngType = struct {
	Fs   [16]Tu32
	Fout [64]Tu8
	Fn   Tu8
}

type Tsqlite3_backup = struct {
	FpDestDb     uintptr
	FzDestDb     uintptr
	FpDest       uintptr
	FiDestSchema Tu32
	FbDestLocked int32
	FiNext       TPgno
	FpSrcDb      uintptr
	FpSrc        uintptr
	Frc          int32
	FnRemaining  TPgno
	FnPagecount  TPgno
	FisAttached  int32
	FpNext       uintptr
}

type Tsqlite3_callback = uintptr

type Tsqlite3_context = struct {
	FpOut     uintptr
	FpFunc    uintptr
	FpMem     uintptr
	FpVdbe    uintptr
	FiOp      int32
	FisError  int32
	Fenc      Tu8
	FskipFlag Tu8
	Fargc     Tu16
}

type Tsqlite3_file = struct{ FpMethods uintptr }

type Tsqlite3_int64 = int64

type Tsqlite3_io_methods = struct {
	FiVersion               int32
	FxClose                 uintptr
	FxRead                  uintptr
	FxWrite                 uintptr
	FxTruncate              uintptr
	FxSync                  uintptr
	FxFileSize              uintptr
	FxLock                  uintptr
	FxUnlock                uintptr
	FxCheckReservedLock     uintptr
	FxFileControl           uintptr
	FxSectorSize            uintptr
	FxDeviceCharacteristics uintptr
	FxShmMap                uintptr
	FxShmLock               uintptr
	FxShmBarrier            uintptr
	FxShmUnmap              uintptr
	FxFetch                 uintptr
	FxUnfetch               uintptr
}

type Tsqlite3_mem_methods = struct {
	FxMalloc   uintptr
	FxFree     uintptr
	FxRealloc  uintptr
	FxSize     uintptr
	FxRoundup  uintptr
	FxInit     uintptr
	FxShutdown uintptr
	FpAppData  uintptr
}

type Tsqlite3_mutex_methods = struct {
	FxMutexInit    uintptr
	FxMutexEnd     uintptr
	FxMutexAlloc   uintptr
	FxMutexFree    uintptr
	FxMutexEnter   uintptr
	FxMutexTry     uintptr
	FxMutexLeave   uintptr
	FxMutexHeld    uintptr
	FxMutexNotheld uintptr
}

type Tsqlite3_pcache_methods2 = struct {
	FiVersion   int32
	FpArg       uintptr
	FxInit      uintptr
	FxShutdown  uintptr
	FxCreate    uintptr
	FxCachesize uintptr
	FxPagecount uintptr
	FxFetch     uintptr
	FxUnpin     uintptr
	FxRekey     uintptr
	FxTruncate  uintptr
	FxDestroy   uintptr
	FxShrink    uintptr
}

type Tsqlite3_pcache_page = struct {
	FpBuf   uintptr
	FpExtra uintptr
}

type Tsqlite3_syscall_ptr = uintptr

type Tsqlite3_uint64 = uint64

type Tsqlite3_vfs = struct {
	FiVersion          int32
	FszOsFile          int32
	FmxPathname        int32
	FpNext             uintptr
	FzName             uintptr
	FpAppData          uintptr
	FxOpen             uintptr
	FxDelete           uintptr
	FxAccess           uintptr
	FxFullPathname     uintptr
	FxDlOpen           uintptr
	FxDlError          uintptr
	FxDlSym            uintptr
	FxDlClose          uintptr
	FxRandomness       uintptr
	FxSleep            uintptr
	FxCurrentTime      uintptr
	FxGetLastError     uintptr
	FxCurrentTimeInt64 uintptr
	FxSetSystemCall    uintptr
	FxGetSystemCall    uintptr
	FxNextSystemCall   uintptr
}

type Tsqlite3_vtab = struct {
	FpModule uintptr
	FnRef    int32
	FzErrMsg uintptr
}

type Tsqlite3_vtab_cursor = struct{ FpVtab uintptr }

type Tsqlite3_xauth = uintptr

type Tsqlite_int64 = int64

type Tu16 = uint16

type Tu32 = uint32

type Tu64 = uint64

type Tu8 = uint8

type Tuint32_t = uint32

type Tuint64_t = uint64

type Tva_list = uintptr

type TyDbMask = uint32

type TynVar = int16

const WALINDEX_MAX_VERSION = 3007000

const WAL_ALL_BUT_WRITE = 1

const WAL_CKPT_LOCK = 1

const WAL_EXCLUSIVE_MODE = 1

const WAL_HDRSIZE = 32

const WAL_HEAPMEMORY_MODE = 2

const WAL_MAX_VERSION = 3007000

const WAL_NORMAL_MODE = 0

const WAL_RDONLY = 1

const WAL_RECOVER_LOCK = 2

const WAL_WRITE_LOCK = 0

func Xsqlite3_close(tls *libc.TLS, db uintptr) (r int32) {
	return _sqlite3Close(tls, db, 0)
}

func Xsqlite3_close_v2(tls *libc.TLS, db uintptr) (r int32) {
	return _sqlite3Close(tls, db, int32(1))
}

func Xsqlite3_db_filename(tls *libc.TLS, db uintptr, zDbName uintptr) (r uintptr) {
	var pBt, v1 uintptr
	pBt = _sqlite3DbNameToBtree(tls, db, zDbName)
	if pBt != 0 {
		v1 = _sqlite3BtreeGetFilename(tls, pBt)
	} else {
		v1 = uintptr(0)
	}
	return v1
}

func Xsqlite3_db_readonly(tls *libc.TLS, db uintptr, zDbName uintptr) (r int32) {
	var pBt uintptr
	var v1 int32
	pBt = _sqlite3DbNameToBtree(tls, db, zDbName)
	if pBt != 0 {
		v1 = _sqlite3BtreeIsReadonly(tls, pBt)
	} else {
		v1 = -int32(1)
	}
	return v1
}

func Xsqlite3_db_status(tls *libc.TLS, db uintptr, op int32, pCurrent uintptr, pHighwtr uintptr, resetFlag int32) int32 {
	return _sqlite3_db_status__ccgo_gp(tls, db, op, unsafe.Pointer(pCurrent), unsafe.Pointer(pHighwtr), resetFlag)
}

func Xsqlite3_db_status64(tls *libc.TLS, db uintptr, op int32, pCurrent uintptr, pHighwtr uintptr, resetFlag int32) int32 {
	return _sqlite3_db_status64__ccgo_gp(tls, db, op, unsafe.Pointer(pCurrent), unsafe.Pointer(pHighwtr), resetFlag)
}

func Xsqlite3_filename_database(tls *libc.TLS, zFilename uintptr) (r uintptr) {
	if zFilename == 0 {
		return uintptr(0)
	}
	return _databaseName(tls, zFilename)
}

func Xsqlite3_filename_wal(tls *libc.TLS, zFilename uintptr) (r uintptr) {
	zFilename = Xsqlite3_filename_journal(tls, zFilename)
	if zFilename != 0 {
		zFilename = zFilename + uintptr(_sqlite3Strlen30(tls, zFilename)+1)
	}
	return zFilename
}

func Xsqlite3_free_filename(tls *libc.TLS, p uintptr) {
	if p == 0 {
		return
	}
	p = _databaseName(tls, p)
	Xsqlite3_free(tls, p-4)
}

func Xsqlite3_malloc64(tls *libc.TLS, n Tsqlite3_uint64) (r uintptr) {
	if Xsqlite3_initialize(tls) != 0 {
		return uintptr(0)
	}
	return _sqlite3Malloc(tls, n)
}

func Xsqlite3_mutex_alloc(tls *libc.TLS, id int32) (r uintptr) {
	if id <= 1 && Xsqlite3_initialize(tls) != 0 {
		return uintptr(0)
	}
	if id > 1 && _sqlite3MutexInit(tls) != 0 {
		return uintptr(0)
	}
	return (*(*func(*libc.TLS, int32) uintptr)(unsafe.Pointer(&struct{ uintptr }{_sqlite3Config.Fmutex.FxMutexAlloc})))(tls, id)
}

func Xsqlite3_realloc64(tls *libc.TLS, pOld uintptr, n Tsqlite3_uint64) (r uintptr) {
	if Xsqlite3_initialize(tls) != 0 {
		return uintptr(0)
	}
	return _sqlite3Realloc(tls, pOld, n)
}

func Xsqlite3_result_int(tls *libc.TLS, pCtx uintptr, iVal int32) {
	_sqlite3VdbeMemSetInt64(tls, (*Tsqlite3_context)(unsafe.Pointer(pCtx)).FpOut, int64(iVal))
}

func Xsqlite3_result_int64(tls *libc.TLS, pCtx uintptr, iVal Ti64) {
	_sqlite3VdbeMemSetInt64(tls, (*Tsqlite3_context)(unsafe.Pointer(pCtx)).FpOut, iVal)
}

func Xsqlite3_str_appendf(tls *libc.TLS, p uintptr, zFormat uintptr, va uintptr) {
	var ap Tva_list
	ap = va
	Xsqlite3_str_vappendf(tls, p, zFormat, ap)
}

func Xsqlite3_uri_int64(tls *libc.TLS, zFilename uintptr, zParam uintptr, bDflt Tsqlite3_int64) (r Tsqlite3_int64) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var z uintptr
	var _ Tsqlite3_int64
	z = Xsqlite3_uri_parameter(tls, zFilename, zParam)
	if z != 0 && _sqlite3DecOrHexToI64(tls, z, bp) == 0 {
		bDflt = *(*Tsqlite3_int64)(unsafe.Pointer(bp))
	}
	return bDflt
}

func Xsqlite3_uri_parameter(tls *libc.TLS, zFilename uintptr, zParam uintptr) (r uintptr) {
	if zFilename == 0 || zParam == 0 {
		return uintptr(0)
	}
	zFilename = _databaseName(tls, zFilename)
	return _uriParameter(tls, zFilename, zParam)
}

func Xsqlite3_value_bytes(tls *libc.TLS, pVal uintptr) (r int32) {
	return _sqlite3ValueBytes(tls, pVal, uint8(SQLITE_UTF8))
}

func Xsqlite3_value_double(tls *libc.TLS, pVal uintptr) (r float64) {
	return _sqlite3VdbeRealValue(tls, pVal)
}

func Xsqlite3_value_free(tls *libc.TLS, pOld uintptr) {
	_sqlite3ValueFree(tls, pOld)
}

func Xsqlite3_value_int64(tls *libc.TLS, pVal uintptr) (r Tsqlite_int64) {
	return _sqlite3VdbeIntValue(tls, pVal)
}

func Xsqlite3_value_text(tls *libc.TLS, pVal uintptr) (r uintptr) {
	return _sqlite3ValueText(tls, pVal, uint8(SQLITE_UTF8))
}

func Xsqlite3_wal_checkpoint(tls *libc.TLS, db uintptr, zDb uintptr) (r int32) {
	return Xsqlite3_wal_checkpoint_v2(tls, db, zDb, SQLITE_CHECKPOINT_PASSIVE, uintptr(0), uintptr(0))
}

func Xsqlite3_wal_hook(tls *libc.TLS, db uintptr, __ccgo_fp_xCallback uintptr, pArg uintptr) (r uintptr) {
	var pRet uintptr
	Xsqlite3_mutex_enter(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	pRet = (*Tsqlite3)(unsafe.Pointer(db)).FpWalArg
	(*Tsqlite3)(unsafe.Pointer(db)).FxWalCallback = __ccgo_fp_xCallback
	(*Tsqlite3)(unsafe.Pointer(db)).FpWalArg = pArg
	Xsqlite3_mutex_leave(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	return pRet
}

func __ccgo_fp(f interface{}) uintptr {
	type iface [2]uintptr
	return (*iface)(unsafe.Pointer(&f))[1]
}

func _attachBackupObject(tls *libc.TLS, p uintptr) {
	var pp uintptr
	pp = _sqlite3PagerBackupPtr(tls, _sqlite3BtreePager(tls, (*Tsqlite3_backup)(unsafe.Pointer(p)).FpSrc))
	(*Tsqlite3_backup)(unsafe.Pointer(p)).FpNext = *(*uintptr)(unsafe.Pointer(pp))
	*(*uintptr)(unsafe.Pointer(pp)) = p
	(*Tsqlite3_backup)(unsafe.Pointer(p)).FisAttached = int32(1)
}

func _backupTruncateFile(tls *libc.TLS, pFile uintptr, iSize Ti64) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var rc int32
	var _ Ti64
	rc = _sqlite3OsFileSize(tls, pFile, bp)
	if rc == SQLITE_OK && *(*Ti64)(unsafe.Pointer(bp)) > iSize {
		rc = _sqlite3OsTruncate(tls, pFile, iSize)
	}
	return rc
}

func _backupUpdate(tls *libc.TLS, p uintptr, iPage TPgno, aData uintptr) {
	var rc int32
	var v1 uintptr
	for {
		if !(_isFatalError(tls, (*Tsqlite3_backup)(unsafe.Pointer(p)).Frc) != 0) && iPage < (*Tsqlite3_backup)(unsafe.Pointer(p)).FiNext {
			Xsqlite3_mutex_enter(tls, (*Tsqlite3)(unsafe.Pointer((*Tsqlite3_backup)(unsafe.Pointer(p)).FpDestDb)).Fmutex)
			rc = _backupOnePage(tls, p, iPage, aData, int32(1))
			Xsqlite3_mutex_leave(tls, (*Tsqlite3)(unsafe.Pointer((*Tsqlite3_backup)(unsafe.Pointer(p)).FpDestDb)).Fmutex)
			if rc != SQLITE_OK {
				(*Tsqlite3_backup)(unsafe.Pointer(p)).Frc = rc
			}
		}
		goto _2
	_2:
		;
		v1 = (*Tsqlite3_backup)(unsafe.Pointer(p)).FpNext
		p = v1
		if !(v1 != 0) {
			break
		}
	}
}

func _btreeCursor(tls *libc.TLS, p uintptr, iTable TPgno, wrFlag int32, pKeyInfo uintptr, pCur uintptr) (r int32) {
	var pBt, pX, v2 uintptr
	pBt = (*TBtree)(unsafe.Pointer(p)).FpBt
	if iTable <= 1 {
		if iTable < 1 {
			return _sqlite3CorruptError(tls, int32(77897))
		} else {
			if _btreePagecount(tls, pBt) == 0 {
				iTable = uint32(0)
			}
		}
	}
	(*TBtCursor)(unsafe.Pointer(pCur)).FpgnoRoot = iTable
	(*TBtCursor)(unsafe.Pointer(pCur)).FiPage = int8(-int32(1))
	(*TBtCursor)(unsafe.Pointer(pCur)).FpKeyInfo = pKeyInfo
	(*TBtCursor)(unsafe.Pointer(pCur)).FpBtree = p
	(*TBtCursor)(unsafe.Pointer(pCur)).FpBt = pBt
	(*TBtCursor)(unsafe.Pointer(pCur)).FcurFlags = uint8(0)
	pX = (*TBtShared)(unsafe.Pointer(pBt)).FpCursor
	for {
		if !(pX != 0) {
			break
		}
		if (*TBtCursor)(unsafe.Pointer(pX)).FpgnoRoot == iTable {
			v2 = pX + 1
			*(*Tu8)(unsafe.Pointer(v2)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v2))) | int32(32))
			(*TBtCursor)(unsafe.Pointer(pCur)).FcurFlags = uint8(BTCF_Multiple)
		}
		goto _1
	_1:
		;
		pX = (*TBtCursor)(unsafe.Pointer(pX)).FpNext
	}
	(*TBtCursor)(unsafe.Pointer(pCur)).FeState = uint8(CURSOR_INVALID)
	(*TBtCursor)(unsafe.Pointer(pCur)).FpNext = (*TBtShared)(unsafe.Pointer(pBt)).FpCursor
	(*TBtShared)(unsafe.Pointer(pBt)).FpCursor = pCur
	if wrFlag != 0 {
		v2 = pCur + 1
		*(*Tu8)(unsafe.Pointer(v2)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v2))) | int32(1))
		(*TBtCursor)(unsafe.Pointer(pCur)).FcurPagerFlags = uint8(0)
		if (*TBtShared)(unsafe.Pointer(pBt)).FpTmpSpace == 0 {
			return _allocateTempSpace(tls, pBt)
		}
	} else {
		(*TBtCursor)(unsafe.Pointer(pCur)).FcurPagerFlags = uint8(PAGER_GET_READONLY)
	}
	return SQLITE_OK
}

func _btreeCursorWithLock(tls *libc.TLS, p uintptr, iTable TPgno, wrFlag int32, pKeyInfo uintptr, pCur uintptr) (r int32) {
	var rc int32
	_sqlite3BtreeEnter(tls, p)
	rc = _btreeCursor(tls, p, iTable, wrFlag, pKeyInfo, pCur)
	_sqlite3BtreeLeave(tls, p)
	return rc
}

func _btreeGetPage(tls *libc.TLS, pBt uintptr, pgno TPgno, ppPage unsafe.Pointer, flags int32) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var rc int32
	var _ uintptr
	rc = _sqlite3PagerGet(tls, (*TBtShared)(unsafe.Pointer(pBt)).FpPager, pgno, bp, flags)
	if rc != 0 {
		return rc
	}
	*(*uintptr)(ppPage) = _btreePageFromDbPage(tls, *(*uintptr)(unsafe.Pointer(bp)), pgno, pBt)
	return SQLITE_OK
}

func _btreePageLookup(tls *libc.TLS, pBt uintptr, pgno TPgno) (r uintptr) {
	var pDbPage uintptr
	pDbPage = _sqlite3PagerLookup(tls, (*TBtShared)(unsafe.Pointer(pBt)).FpPager, pgno)
	if pDbPage != 0 {
		return _btreePageFromDbPage(tls, pDbPage, pgno, pBt)
	}
	return uintptr(0)
}

func _btreePagecount(tls *libc.TLS, pBt uintptr) (r TPgno) {
	return (*TBtShared)(unsafe.Pointer(pBt)).FnPage
}

func _btreeSetHasContent(tls *libc.TLS, pBt uintptr, pgno TPgno) (r int32) {
	var rc int32
	rc = SQLITE_OK
	if !((*TBtShared)(unsafe.Pointer(pBt)).FpHasContent != 0) {
		(*TBtShared)(unsafe.Pointer(pBt)).FpHasContent = _sqlite3BitvecCreate(tls, (*TBtShared)(unsafe.Pointer(pBt)).FnPage)
		if !((*TBtShared)(unsafe.Pointer(pBt)).FpHasContent != 0) {
			rc = int32(SQLITE_NOMEM)
		}
	}
	if rc == SQLITE_OK && pgno <= _sqlite3BitvecSize(tls, (*TBtShared)(unsafe.Pointer(pBt)).FpHasContent) {
		rc = _sqlite3BitvecSet(tls, (*TBtShared)(unsafe.Pointer(pBt)).FpHasContent, pgno)
	}
	return rc
}

func _countLookasideSlots(tls *libc.TLS, p uintptr) (r Tu32) {
	var cnt Tu32
	cnt = uint32(0)
	for p != 0 {
		p = (*TLookasideSlot)(unsafe.Pointer(p)).FpNext
		cnt = cnt + 1
	}
	return cnt
}

func _enterMutex(tls *libc.TLS) {
	Xsqlite3_mutex_enter(tls, _sqlite3MutexAlloc(tls, int32(SQLITE_MUTEX_STATIC_MAIN)))
}

func _integrityCheckResultRow(tls *libc.TLS, v uintptr) (r int32) {
	var addr int32
	_sqlite3VdbeAddOp2(tls, v, int32(OP_ResultRow), int32(3), int32(1))
	addr = _sqlite3VdbeAddOp3(tls, v, int32(OP_IfPos), int32(1), _sqlite3VdbeCurrentAddr(tls, v)+2, int32(1))
	_sqlite3VdbeAddOp0(tls, v, int32(OP_Halt))
	return addr
}

func _isFatalError(tls *libc.TLS, rc int32) (r int32) {
	return libc.BoolInt32(rc != SQLITE_OK && rc != 5 && rc != 6)
}

func _leaveMutex(tls *libc.TLS) {
	Xsqlite3_mutex_leave(tls, _sqlite3MutexAlloc(tls, int32(SQLITE_MUTEX_STATIC_MAIN)))
}

func _memdbEnter(tls *libc.TLS, p uintptr) {
	Xsqlite3_mutex_enter(tls, (*TMemStore)(unsafe.Pointer(p)).FpMutex)
}

func _memdbFetch(tls *libc.TLS, pFile uintptr, iOfst Tsqlite3_int64, iAmt int32, pp uintptr) (r int32) {
	var p uintptr
	p = (*TMemFile)(unsafe.Pointer(pFile)).FpStore
	_memdbEnter(tls, p)
	if iOfst+int64(iAmt) > (*TMemStore)(unsafe.Pointer(p)).Fsz || (*TMemStore)(unsafe.Pointer(p)).FmFlags&2 != 0 {
		*(*uintptr)(unsafe.Pointer(pp)) = uintptr(0)
	} else {
		(*TMemStore)(unsafe.Pointer(p)).FnMmap = (*TMemStore)(unsafe.Pointer(p)).FnMmap + 1
		*(*uintptr)(unsafe.Pointer(pp)) = (*TMemStore)(unsafe.Pointer(p)).FaData + uintptr(iOfst)
	}
	_memdbLeave(tls, p)
	return SQLITE_OK
}

func _memdbFileSize(tls *libc.TLS, pFile uintptr, pSize uintptr) (r int32) {
	var p uintptr
	p = (*TMemFile)(unsafe.Pointer(pFile)).FpStore
	_memdbEnter(tls, p)
	*(*Tsqlite_int64)(unsafe.Pointer(pSize)) = (*TMemStore)(unsafe.Pointer(p)).Fsz
	_memdbLeave(tls, p)
	return SQLITE_OK
}

func _memdbFromDbSchema(tls *libc.TLS, db uintptr, zSchema uintptr) (r uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var pStore uintptr
	var rc int32
	var _ uintptr
	*(*uintptr)(unsafe.Pointer(bp)) = uintptr(0)
	rc = Xsqlite3_file_control(tls, db, zSchema, int32(SQLITE_FCNTL_FILE_POINTER), bp)
	if rc != 0 {
		return uintptr(0)
	}
	if (*TMemFile)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp)))).Fbase.FpMethods != uintptr(unsafe.Pointer(&_memdb_io_methods)) {
		return uintptr(0)
	}
	pStore = (*TMemFile)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp)))).FpStore
	_memdbEnter(tls, pStore)
	if (*TMemStore)(unsafe.Pointer(pStore)).FzFName != 0 {
		*(*uintptr)(unsafe.Pointer(bp)) = uintptr(0)
	}
	_memdbLeave(tls, pStore)
	return *(*uintptr)(unsafe.Pointer(bp))
}

func _memdbLeave(tls *libc.TLS, p uintptr) {
	Xsqlite3_mutex_leave(tls, (*TMemStore)(unsafe.Pointer(p)).FpMutex)
}

func _memdbLock(tls *libc.TLS, pFile uintptr, eLock int32) (r int32) {
	var p, pThis uintptr
	var rc int32
	pThis = pFile
	p = (*TMemFile)(unsafe.Pointer(pThis)).FpStore
	rc = SQLITE_OK
	if eLock <= (*TMemFile)(unsafe.Pointer(pThis)).FeLock {
		return SQLITE_OK
	}
	_memdbEnter(tls, p)
	if eLock > 1 && (*TMemStore)(unsafe.Pointer(p)).FmFlags&4 != 0 {
		rc = int32(SQLITE_READONLY)
	} else {
		switch eLock {
		case int32(SQLITE_LOCK_SHARED):
			if (*TMemStore)(unsafe.Pointer(p)).FnWrLock > 0 {
				rc = int32(SQLITE_BUSY)
			} else {
				(*TMemStore)(unsafe.Pointer(p)).FnRdLock = (*TMemStore)(unsafe.Pointer(p)).FnRdLock + 1
			}
		case int32(SQLITE_LOCK_RESERVED):
			fallthrough
		case int32(SQLITE_LOCK_PENDING):
			if (*TMemFile)(unsafe.Pointer(pThis)).FeLock == 1 {
				if (*TMemStore)(unsafe.Pointer(p)).FnWrLock > 0 {
					rc = int32(SQLITE_BUSY)
				} else {
					(*TMemStore)(unsafe.Pointer(p)).FnWrLock = int32(1)
				}
			}
		default:
			if (*TMemStore)(unsafe.Pointer(p)).FnRdLock > 1 {
				rc = int32(SQLITE_BUSY)
			} else {
				if (*TMemFile)(unsafe.Pointer(pThis)).FeLock == 1 {
					(*TMemStore)(unsafe.Pointer(p)).FnWrLock = int32(1)
				}
			}
			break
		}
	}
	if rc == SQLITE_OK {
		(*TMemFile)(unsafe.Pointer(pThis)).FeLock = eLock
	}
	_memdbLeave(tls, p)
	return rc
}

func _memdbTruncate(tls *libc.TLS, pFile uintptr, size Tsqlite_int64) (r int32) {
	var p uintptr
	var rc int32
	p = (*TMemFile)(unsafe.Pointer(pFile)).FpStore
	rc = SQLITE_OK
	_memdbEnter(tls, p)
	if size > (*TMemStore)(unsafe.Pointer(p)).Fsz {
		rc = int32(SQLITE_CORRUPT)
	} else {
		(*TMemStore)(unsafe.Pointer(p)).Fsz = size
	}
	_memdbLeave(tls, p)
	return rc
}

func _memdbUnfetch(tls *libc.TLS, pFile uintptr, iOfst Tsqlite3_int64, pPage uintptr) (r int32) {
	var p uintptr
	p = (*TMemFile)(unsafe.Pointer(pFile)).FpStore
	_ = iOfst
	_ = pPage
	_memdbEnter(tls, p)
	(*TMemStore)(unsafe.Pointer(p)).FnMmap = (*TMemStore)(unsafe.Pointer(p)).FnMmap - 1
	_memdbLeave(tls, p)
	return SQLITE_OK
}

func _memdbUnlock(tls *libc.TLS, pFile uintptr, eLock int32) (r int32) {
	var p, pThis uintptr
	pThis = pFile
	p = (*TMemFile)(unsafe.Pointer(pThis)).FpStore
	if eLock >= (*TMemFile)(unsafe.Pointer(pThis)).FeLock {
		return SQLITE_OK
	}
	_memdbEnter(tls, p)
	if eLock == 1 {
		if (*TMemFile)(unsafe.Pointer(pThis)).FeLock > 1 {
			(*TMemStore)(unsafe.Pointer(p)).FnWrLock = (*TMemStore)(unsafe.Pointer(p)).FnWrLock - 1
		}
	} else {
		if (*TMemFile)(unsafe.Pointer(pThis)).FeLock > 1 {
			(*TMemStore)(unsafe.Pointer(p)).FnWrLock = (*TMemStore)(unsafe.Pointer(p)).FnWrLock - 1
		}
		(*TMemStore)(unsafe.Pointer(p)).FnRdLock = (*TMemStore)(unsafe.Pointer(p)).FnRdLock - 1
	}
	(*TMemFile)(unsafe.Pointer(pThis)).FeLock = eLock
	_memdbLeave(tls, p)
	return SQLITE_OK
}

func _nth_valueFinalizeFunc(tls *libc.TLS, pCtx uintptr) {
	var p uintptr
	p = Xsqlite3_aggregate_context(tls, pCtx, 0)
	if p != 0 && (*TNthValueCtx)(unsafe.Pointer(p)).FpValue != 0 {
		Xsqlite3_result_value(tls, pCtx, (*TNthValueCtx)(unsafe.Pointer(p)).FpValue)
		Xsqlite3_value_free(tls, (*TNthValueCtx)(unsafe.Pointer(p)).FpValue)
		(*TNthValueCtx)(unsafe.Pointer(p)).FpValue = uintptr(0)
	}
}

func _pager_wait_on_lock(tls *libc.TLS, pPager uintptr, locktype int32) (r int32) {
	var rc int32
	for cond := true; cond; cond = rc == 5 && (*(*func(*libc.TLS, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*TPager)(unsafe.Pointer(pPager)).FxBusyHandler})))(tls, (*TPager)(unsafe.Pointer(pPager)).FpBusyHandlerArg) != 0 {
		rc = _pagerLockDb(tls, pPager, locktype)
	}
	return rc
}

func _pcache1Fetch(tls *libc.TLS, p uintptr, iKey uint32, createFlag int32) (r uintptr) {
	var pCache uintptr
	pCache = p
	if (*TPGroup)(unsafe.Pointer((*TPCache1)(unsafe.Pointer(pCache)).FpGroup)).Fmutex != 0 {
		return _pcache1FetchWithMutex(tls, p, iKey, createFlag)
	} else {
		return _pcache1FetchNoMutex(tls, p, iKey, createFlag)
	}
	return r
}

func _pcache1FetchWithMutex(tls *libc.TLS, p uintptr, iKey uint32, createFlag int32) (r uintptr) {
	var pCache, pPage uintptr
	pCache = p
	Xsqlite3_mutex_enter(tls, (*TPGroup)(unsafe.Pointer((*TPCache1)(unsafe.Pointer(pCache)).FpGroup)).Fmutex)
	pPage = _pcache1FetchNoMutex(tls, p, iKey, createFlag)
	Xsqlite3_mutex_leave(tls, (*TPGroup)(unsafe.Pointer((*TPCache1)(unsafe.Pointer(pCache)).FpGroup)).Fmutex)
	return pPage
}

func _pcache1Shrink(tls *libc.TLS, p uintptr) {
	var pCache, pGroup uintptr
	var savedMaxPage uint32
	pCache = p
	if (*TPCache1)(unsafe.Pointer(pCache)).FbPurgeable != 0 {
		pGroup = (*TPCache1)(unsafe.Pointer(pCache)).FpGroup
		Xsqlite3_mutex_enter(tls, (*TPGroup)(unsafe.Pointer(pGroup)).Fmutex)
		savedMaxPage = (*TPGroup)(unsafe.Pointer(pGroup)).FnMaxPage
		(*TPGroup)(unsafe.Pointer(pGroup)).FnMaxPage = uint32(0)
		_pcache1EnforceMaxPage(tls, pCache)
		(*TPGroup)(unsafe.Pointer(pGroup)).FnMaxPage = savedMaxPage
		Xsqlite3_mutex_leave(tls, (*TPGroup)(unsafe.Pointer(pGroup)).Fmutex)
	}
}

func _pcache1Truncate(tls *libc.TLS, p uintptr, iLimit uint32) {
	var pCache uintptr
	pCache = p
	Xsqlite3_mutex_enter(tls, (*TPGroup)(unsafe.Pointer((*TPCache1)(unsafe.Pointer(pCache)).FpGroup)).Fmutex)
	if iLimit <= (*TPCache1)(unsafe.Pointer(pCache)).FiMaxKey {
		_pcache1TruncateUnsafe(tls, pCache, iLimit)
		(*TPCache1)(unsafe.Pointer(pCache)).FiMaxKey = iLimit - 1
	}
	Xsqlite3_mutex_leave(tls, (*TPGroup)(unsafe.Pointer((*TPCache1)(unsafe.Pointer(pCache)).FpGroup)).Fmutex)
}

func _randomFunc(tls *libc.TLS, context uintptr, NotUsed int32, NotUsed2 uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var _ Tsqlite_int64
	_ = NotUsed
	_ = NotUsed2
	Xsqlite3_randomness(tls, int32(8), bp)
	if *(*Tsqlite_int64)(unsafe.Pointer(bp)) < 0 {
		*(*Tsqlite_int64)(unsafe.Pointer(bp)) = -(*(*Tsqlite_int64)(unsafe.Pointer(bp)) & int64(9223372036854775807))
	}
	Xsqlite3_result_int64(tls, context, *(*Tsqlite_int64)(unsafe.Pointer(bp)))
}

func _rbuFindMaindb(tls *libc.TLS, pRbuVfs uintptr, zWal uintptr, bRbu int32) (r uintptr) {
	var pDb uintptr
	Xsqlite3_mutex_enter(tls, (*Trbu_vfs)(unsafe.Pointer(pRbuVfs)).Fmutex)
	if bRbu != 0 {
		pDb = (*Trbu_vfs)(unsafe.Pointer(pRbuVfs)).FpMainRbu
		for {
			if !(pDb != 0 && (*Trbu_file)(unsafe.Pointer(pDb)).FzWal != zWal) {
				break
			}
			goto _1
		_1:
			;
			pDb = (*Trbu_file)(unsafe.Pointer(pDb)).FpMainRbuNext
		}
	} else {
		pDb = (*Trbu_vfs)(unsafe.Pointer(pRbuVfs)).FpMain
		for {
			if !(pDb != 0 && (*Trbu_file)(unsafe.Pointer(pDb)).FzWal != zWal) {
				break
			}
			goto _2
		_2:
			;
			pDb = (*Trbu_file)(unsafe.Pointer(pDb)).FpMainNext
		}
	}
	Xsqlite3_mutex_leave(tls, (*Trbu_vfs)(unsafe.Pointer(pRbuVfs)).Fmutex)
	return pDb
}

func _rbuMainlistAdd(tls *libc.TLS, p uintptr) {
	var pIter, pRbuVfs uintptr
	pRbuVfs = (*Trbu_file)(unsafe.Pointer(p)).FpRbuVfs
	Xsqlite3_mutex_enter(tls, (*Trbu_vfs)(unsafe.Pointer(pRbuVfs)).Fmutex)
	if (*Trbu_file)(unsafe.Pointer(p)).FpRbu == 0 {
		pIter = (*Trbu_vfs)(unsafe.Pointer(pRbuVfs)).FpMain
		for {
			if !(pIter != 0) {
				break
			}
			goto _1
		_1:
			;
			pIter = (*Trbu_file)(unsafe.Pointer(pIter)).FpMainNext
		}
		(*Trbu_file)(unsafe.Pointer(p)).FpMainNext = (*Trbu_vfs)(unsafe.Pointer(pRbuVfs)).FpMain
		(*Trbu_vfs)(unsafe.Pointer(pRbuVfs)).FpMain = p
	} else {
		pIter = (*Trbu_vfs)(unsafe.Pointer(pRbuVfs)).FpMainRbu
		for {
			if !(pIter != 0 && pIter != p) {
				break
			}
			goto _2
		_2:
			;
			pIter = (*Trbu_file)(unsafe.Pointer(pIter)).FpMainRbuNext
		}
		if pIter == 0 {
			(*Trbu_file)(unsafe.Pointer(p)).FpMainRbuNext = (*Trbu_vfs)(unsafe.Pointer(pRbuVfs)).FpMainRbu
			(*Trbu_vfs)(unsafe.Pointer(pRbuVfs)).FpMainRbu = p
		}
	}
	Xsqlite3_mutex_leave(tls, (*Trbu_vfs)(unsafe.Pointer(pRbuVfs)).Fmutex)
}

func _rbuVfsAccess(tls *libc.TLS, pVfs uintptr, zPath uintptr, flags int32, pResOut uintptr) (r int32) {
	var pDb, pRbuVfs, pRealVfs uintptr
	var rc int32
	var _ Tsqlite3_int64
	pRbuVfs = pVfs
	pRealVfs = (*Trbu_vfs)(unsafe.Pointer(pRbuVfs)).FpRealVfs
	rc = (*(*func(*libc.TLS, uintptr, uintptr, int32, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_vfs)(unsafe.Pointer(pRealVfs)).FxAccess})))(tls, pRealVfs, zPath, flags, pResOut)
	if rc == SQLITE_OK && flags == SQLITE_ACCESS_EXISTS {
		bp := tls.Alloc(16)
		defer tls.Free(16)
		pDb = _rbuFindMaindb(tls, pRbuVfs, zPath, int32(1))
		if pDb != 0 && (*Tsqlite3rbu)(unsafe.Pointer((*Trbu_file)(unsafe.Pointer(pDb)).FpRbu)).FeStage == 1 {
			if *(*int32)(unsafe.Pointer(pResOut)) != 0 {
				rc = int32(SQLITE_CANTOPEN)
			} else {
				*(*Tsqlite3_int64)(unsafe.Pointer(bp)) = 0
				rc = _rbuVfsFileSize(tls, pDb, bp)
				*(*int32)(unsafe.Pointer(pResOut)) = libc.BoolInt32(*(*Tsqlite3_int64)(unsafe.Pointer(bp)) > 0)
			}
		}
	}
	return rc
}

func _rbuVfsFileSize(tls *libc.TLS, pFile uintptr, pSize uintptr) (r int32) {
	var p uintptr
	var rc int32
	p = pFile
	rc = (*(*func(*libc.TLS, uintptr, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_io_methods)(unsafe.Pointer((*Tsqlite3_file)(unsafe.Pointer((*Trbu_file)(unsafe.Pointer(p)).FpReal)).FpMethods)).FxFileSize})))(tls, (*Trbu_file)(unsafe.Pointer(p)).FpReal, pSize)
	if rc == SQLITE_OK && *(*Tsqlite_int64)(unsafe.Pointer(pSize)) == 0 && (*Trbu_file)(unsafe.Pointer(p)).FpRbu != 0 && (*Tsqlite3rbu)(unsafe.Pointer((*Trbu_file)(unsafe.Pointer(p)).FpRbu)).FzTarget == 0 && (*Trbu_file)(unsafe.Pointer(p)).FopenFlags&256 != 0 {
		*(*Tsqlite_int64)(unsafe.Pointer(pSize)) = int64(1024)
	}
	return rc
}

func _releasePage(tls *libc.TLS, pPage uintptr) {
	if pPage != 0 {
		_releasePageNotNull(tls, pPage)
	}
}

func _releasePageNotNull(tls *libc.TLS, pPage uintptr) {
	_sqlite3PagerUnrefNotNull(tls, (*TMemPage)(unsafe.Pointer(pPage)).FpDbPage)
}

func _releasePageOne(tls *libc.TLS, pPage uintptr) {
	_sqlite3PagerUnrefPageOne(tls, (*TMemPage)(unsafe.Pointer(pPage)).FpDbPage)
}

func _setDestPgsz(tls *libc.TLS, pDest uintptr, pSrc uintptr) (r int32) {
	return _sqlite3BtreeSetPageSize(tls, pDest, _sqlite3BtreeGetPageSize(tls, pSrc), 0, 0)
}

func _sqlite3BackupUpdate(tls *libc.TLS, pBackup uintptr, iPage TPgno, aData uintptr) {
	if pBackup != 0 {
		_backupUpdate(tls, pBackup, iPage, aData)
	}
}

func _sqlite3BeginBenignMalloc(tls *libc.TLS) {
	if _sqlite3Hooks.FxBenignBegin != 0 {
		(*(*func(*libc.TLS))(unsafe.Pointer(&struct{ uintptr }{_sqlite3Hooks.FxBenignBegin})))(tls)
	}
}

func _sqlite3BitvecSize(tls *libc.TLS, p uintptr) (r Tu32) {
	return (*TBitvec)(unsafe.Pointer(p)).FiSize
}

func _sqlite3BtreeConnectionCount(tls *libc.TLS, p uintptr) (r int32) {
	return (*TBtShared)(unsafe.Pointer((*TBtree)(unsafe.Pointer(p)).FpBt)).FnRef
}

func _sqlite3BtreeCursor(tls *libc.TLS, p uintptr, iTable TPgno, wrFlag int32, pKeyInfo uintptr, pCur uintptr) (r int32) {
	if (*TBtree)(unsafe.Pointer(p)).Fsharable != 0 {
		return _btreeCursorWithLock(tls, p, iTable, wrFlag, pKeyInfo, pCur)
	} else {
		return _btreeCursor(tls, p, iTable, wrFlag, pKeyInfo, pCur)
	}
	return r
}

func _sqlite3BtreeGetFilename(tls *libc.TLS, p uintptr) (r uintptr) {
	return _sqlite3PagerFilename(tls, (*TBtShared)(unsafe.Pointer((*TBtree)(unsafe.Pointer(p)).FpBt)).FpPager, int32(1))
}

func _sqlite3BtreeIsInBackup(tls *libc.TLS, p uintptr) (r int32) {
	return libc.BoolInt32((*TBtree)(unsafe.Pointer(p)).FnBackup != 0)
}

func _sqlite3BtreeLastPage(tls *libc.TLS, p uintptr) (r TPgno) {
	return _btreePagecount(tls, (*TBtree)(unsafe.Pointer(p)).FpBt)
}

func _sqlite3BtreeNewDb(tls *libc.TLS, p uintptr) (r int32) {
	var rc int32
	_sqlite3BtreeEnter(tls, p)
	(*TBtShared)(unsafe.Pointer((*TBtree)(unsafe.Pointer(p)).FpBt)).FnPage = uint32(0)
	rc = _newDatabase(tls, (*TBtree)(unsafe.Pointer(p)).FpBt)
	_sqlite3BtreeLeave(tls, p)
	return rc
}

func _sqlite3BtreeSchemaLocked(tls *libc.TLS, p uintptr) (r int32) {
	var rc int32
	_sqlite3BtreeEnter(tls, p)
	rc = _querySharedCacheTableLock(tls, p, uint32(SCHEMA_ROOT), uint8(READ_LOCK))
	_sqlite3BtreeLeave(tls, p)
	return rc
}

func _sqlite3ConnectionBlocked(tls *libc.TLS, db uintptr, pBlocker uintptr) {
	_enterMutex(tls)
	if (*Tsqlite3)(unsafe.Pointer(db)).FpBlockingConnection == 0 && (*Tsqlite3)(unsafe.Pointer(db)).FpUnlockConnection == 0 {
		_addToBlockedList(tls, db)
	}
	(*Tsqlite3)(unsafe.Pointer(db)).FpBlockingConnection = pBlocker
	_leaveMutex(tls)
}

func _sqlite3EndBenignMalloc(tls *libc.TLS) {
	if _sqlite3Hooks.FxBenignEnd != 0 {
		(*(*func(*libc.TLS))(unsafe.Pointer(&struct{ uintptr }{_sqlite3Hooks.FxBenignEnd})))(tls)
	}
}

func _sqlite3IsMemdb(tls *libc.TLS, pVfs uintptr) (r int32) {
	return libc.BoolInt32(pVfs == uintptr(unsafe.Pointer(&_memdb_vfs)))
}

func _sqlite3LockAndPrepare(tls *libc.TLS, db uintptr, zSql uintptr, nBytes int32, prepFlags Tu32, pOld uintptr, ppStmt unsafe.Pointer, pzTail unsafe.Pointer) (r int32) {
	var cnt, rc int32
	var v1, v2 bool
	cnt = 0
	*(*uintptr)(ppStmt) = uintptr(0)
	if !(_sqlite3SafetyCheckOk(tls, db) != 0) || zSql == 0 {
		return _sqlite3MisuseError(tls, int32(149723))
	}
	Xsqlite3_mutex_enter(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	_sqlite3BtreeEnterAll(tls, db)
	for {
		rc = _sqlite3Prepare(tls, db, zSql, nBytes, prepFlags, pOld, ppStmt, pzTail)
		if rc == SQLITE_OK || (*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed != 0 {
			break
		}
		cnt = cnt + 1
		goto _3
	_3:
		;
		if v2 = rc == int32(513) && cnt <= 25; !v2 {
			if v1 = rc == 17; v1 {
				_sqlite3ResetOneSchema(tls, db, -int32(1))
			}
		}
		if !(v2 || v1 && cnt == 1) {
			break
		}
	}
	_sqlite3BtreeLeaveAll(tls, db)
	rc = _sqlite3ApiExit(tls, db, rc)
	(*Tsqlite3)(unsafe.Pointer(db)).FbusyHandler.FnBusy = 0
	Xsqlite3_mutex_leave(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	return rc
}

func _sqlite3OsAccess(tls *libc.TLS, pVfs uintptr, zPath uintptr, flags int32, pResOut uintptr) (r int32) {
	return (*(*func(*libc.TLS, uintptr, uintptr, int32, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_vfs)(unsafe.Pointer(pVfs)).FxAccess})))(tls, pVfs, zPath, flags, pResOut)
}

func _sqlite3OsCheckReservedLock(tls *libc.TLS, id uintptr, pResOut uintptr) (r int32) {
	return (*(*func(*libc.TLS, uintptr, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_io_methods)(unsafe.Pointer((*Tsqlite3_file)(unsafe.Pointer(id)).FpMethods)).FxCheckReservedLock})))(tls, id, pResOut)
}

func _sqlite3OsDelete(tls *libc.TLS, pVfs uintptr, zPath uintptr, dirSync int32) (r int32) {
	var v1 int32
	if (*Tsqlite3_vfs)(unsafe.Pointer(pVfs)).FxDelete != 0 {
		v1 = (*(*func(*libc.TLS, uintptr, uintptr, int32) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_vfs)(unsafe.Pointer(pVfs)).FxDelete})))(tls, pVfs, zPath, dirSync)
	} else {
		v1 = SQLITE_OK
	}
	return v1
}

func _sqlite3OsFileControl(tls *libc.TLS, id uintptr, op int32, pArg uintptr) (r int32) {
	if (*Tsqlite3_file)(unsafe.Pointer(id)).FpMethods == 0 {
		return int32(SQLITE_NOTFOUND)
	}
	return (*(*func(*libc.TLS, uintptr, int32, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_io_methods)(unsafe.Pointer((*Tsqlite3_file)(unsafe.Pointer(id)).FpMethods)).FxFileControl})))(tls, id, op, pArg)
}

func _sqlite3OsFileControlHint(tls *libc.TLS, id uintptr, op int32, pArg uintptr) {
	if (*Tsqlite3_file)(unsafe.Pointer(id)).FpMethods != 0 {
		(*(*func(*libc.TLS, uintptr, int32, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_io_methods)(unsafe.Pointer((*Tsqlite3_file)(unsafe.Pointer(id)).FpMethods)).FxFileControl})))(tls, id, op, pArg)
	}
}

func _sqlite3OsFileSize(tls *libc.TLS, id uintptr, pSize uintptr) (r int32) {
	return (*(*func(*libc.TLS, uintptr, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_io_methods)(unsafe.Pointer((*Tsqlite3_file)(unsafe.Pointer(id)).FpMethods)).FxFileSize})))(tls, id, pSize)
}

func _sqlite3OsLock(tls *libc.TLS, id uintptr, lockType int32) (r int32) {
	return (*(*func(*libc.TLS, uintptr, int32) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_io_methods)(unsafe.Pointer((*Tsqlite3_file)(unsafe.Pointer(id)).FpMethods)).FxLock})))(tls, id, lockType)
}

func _sqlite3OsSectorSize(tls *libc.TLS, id uintptr) (r int32) {
	var xSectorSize uintptr
	var v1 int32
	xSectorSize = (*Tsqlite3_io_methods)(unsafe.Pointer((*Tsqlite3_file)(unsafe.Pointer(id)).FpMethods)).FxSectorSize
	if xSectorSize != 0 {
		v1 = (*(*func(*libc.TLS, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{xSectorSize})))(tls, id)
	} else {
		v1 = int32(SQLITE_DEFAULT_SECTOR_SIZE)
	}
	return v1
}

func _sqlite3OsShmBarrier(tls *libc.TLS, id uintptr) {
	(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_io_methods)(unsafe.Pointer((*Tsqlite3_file)(unsafe.Pointer(id)).FpMethods)).FxShmBarrier})))(tls, id)
}

func _sqlite3OsShmLock(tls *libc.TLS, id uintptr, offset int32, n int32, flags int32) (r int32) {
	return (*(*func(*libc.TLS, uintptr, int32, int32, int32) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_io_methods)(unsafe.Pointer((*Tsqlite3_file)(unsafe.Pointer(id)).FpMethods)).FxShmLock})))(tls, id, offset, n, flags)
}

func _sqlite3OsShmMap(tls *libc.TLS, id uintptr, iPage int32, pgsz int32, bExtend int32, pp uintptr) (r int32) {
	return (*(*func(*libc.TLS, uintptr, int32, int32, int32, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_io_methods)(unsafe.Pointer((*Tsqlite3_file)(unsafe.Pointer(id)).FpMethods)).FxShmMap})))(tls, id, iPage, pgsz, bExtend, pp)
}

func _sqlite3OsShmUnmap(tls *libc.TLS, id uintptr, deleteFlag int32) (r int32) {
	return (*(*func(*libc.TLS, uintptr, int32) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_io_methods)(unsafe.Pointer((*Tsqlite3_file)(unsafe.Pointer(id)).FpMethods)).FxShmUnmap})))(tls, id, deleteFlag)
}

func _sqlite3OsSync(tls *libc.TLS, id uintptr, flags int32) (r int32) {
	var v1 int32
	if flags != 0 {
		v1 = (*(*func(*libc.TLS, uintptr, int32) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_io_methods)(unsafe.Pointer((*Tsqlite3_file)(unsafe.Pointer(id)).FpMethods)).FxSync})))(tls, id, flags)
	} else {
		v1 = SQLITE_OK
	}
	return v1
}

func _sqlite3OsTruncate(tls *libc.TLS, id uintptr, size Ti64) (r int32) {
	return (*(*func(*libc.TLS, uintptr, Tsqlite3_int64) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_io_methods)(unsafe.Pointer((*Tsqlite3_file)(unsafe.Pointer(id)).FpMethods)).FxTruncate})))(tls, id, size)
}

func _sqlite3OsUnlock(tls *libc.TLS, id uintptr, lockType int32) (r int32) {
	return (*(*func(*libc.TLS, uintptr, int32) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_io_methods)(unsafe.Pointer((*Tsqlite3_file)(unsafe.Pointer(id)).FpMethods)).FxUnlock})))(tls, id, lockType)
}

func _sqlite3PageFree(tls *libc.TLS, p uintptr) {
	_pcache1Free(tls, p)
}

func _sqlite3PageMalloc(tls *libc.TLS, sz int32) (r uintptr) {
	return _pcache1Alloc(tls, sz)
}

func _sqlite3PagerFile(tls *libc.TLS, pPager uintptr) (r uintptr) {
	return (*TPager)(unsafe.Pointer(pPager)).Ffd
}

func _sqlite3PagerFilename(tls *libc.TLS, pPager uintptr, nullIfMemDb int32) (r uintptr) {
	if nullIfMemDb != 0 && ((*TPager)(unsafe.Pointer(pPager)).FmemDb != 0 || _sqlite3IsMemdb(tls, (*TPager)(unsafe.Pointer(pPager)).FpVfs) != 0) {
		return uintptr(unsafe.Pointer(&_zFake)) + 4
	} else {
		return (*TPager)(unsafe.Pointer(pPager)).FzFilename
	}
	return r
}

func _sqlite3PagerGetData(tls *libc.TLS, pPg uintptr) (r uintptr) {
	return (*TDbPage)(unsafe.Pointer(pPg)).FpData
}

func _sqlite3PagerGetExtra(tls *libc.TLS, pPg uintptr) (r uintptr) {
	return (*TDbPage)(unsafe.Pointer(pPg)).FpExtra
}

func _sqlite3PagerIsreadonly(tls *libc.TLS, pPager uintptr) (r Tu8) {
	return (*TPager)(unsafe.Pointer(pPager)).FreadOnly
}

func _sqlite3PagerOpenWal(tls *libc.TLS, pPager uintptr, pbOpen unsafe.Pointer) (r int32) {
	var rc int32
	rc = SQLITE_OK
	if !((*TPager)(unsafe.Pointer(pPager)).FtempFile != 0) && !((*TPager)(unsafe.Pointer(pPager)).FpWal != 0) {
		if !(_sqlite3PagerWalSupported(tls, pPager) != 0) {
			return int32(SQLITE_CANTOPEN)
		}
		_sqlite3OsClose(tls, (*TPager)(unsafe.Pointer(pPager)).Fjfd)
		rc = _pagerOpenWal(tls, pPager)
		if rc == SQLITE_OK {
			(*TPager)(unsafe.Pointer(pPager)).FjournalMode = uint8(PAGER_JOURNALMODE_WAL)
			(*TPager)(unsafe.Pointer(pPager)).FeState = uint8(PAGER_OPEN)
		}
	} else {
		*(*int32)(pbOpen) = int32(1)
	}
	return rc
}

func _sqlite3PagerPageRefcount(tls *libc.TLS, pPage uintptr) (r int32) {
	return int32(_sqlite3PcachePageRefcount(tls, pPage))
}

func _sqlite3PagerRef(tls *libc.TLS, pPg uintptr) {
	_sqlite3PcacheRef(tls, pPg)
}

func _sqlite3PagerTruncateImage(tls *libc.TLS, pPager uintptr, nPage TPgno) {
	(*TPager)(unsafe.Pointer(pPager)).FdbSize = nPage
}

func _sqlite3PagerUnref(tls *libc.TLS, pPg uintptr) {
	if pPg != 0 {
		_sqlite3PagerUnrefNotNull(tls, pPg)
	}
}

func _sqlite3PagerWalSupported(tls *libc.TLS, pPager uintptr) (r int32) {
	var pMethods uintptr
	pMethods = (*Tsqlite3_file)(unsafe.Pointer((*TPager)(unsafe.Pointer(pPager)).Ffd)).FpMethods
	if (*TPager)(unsafe.Pointer(pPager)).FnoLock != 0 {
		return 0
	}
	return libc.BoolInt32((*TPager)(unsafe.Pointer(pPager)).FexclusiveMode != 0 || (*Tsqlite3_io_methods)(unsafe.Pointer(pMethods)).FiVersion >= 2 && (*Tsqlite3_io_methods)(unsafe.Pointer(pMethods)).FxShmMap != 0)
}

func _sqlite3PcachePageRefcount(tls *libc.TLS, p uintptr) (r Ti64) {
	return (*TPgHdr)(unsafe.Pointer(p)).FnRef
}

func _sqlite3PcachePagecount(tls *libc.TLS, pCache uintptr) (r int32) {
	return (*(*func(*libc.TLS, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{_sqlite3Config.Fpcache2.FxPagecount})))(tls, (*TPCache)(unsafe.Pointer(pCache)).FpCache)
}

func _sqlite3PcacheRef(tls *libc.TLS, p uintptr) {
	(*TPgHdr)(unsafe.Pointer(p)).FnRef = (*TPgHdr)(unsafe.Pointer(p)).FnRef + 1
	(*TPCache)(unsafe.Pointer((*TPgHdr)(unsafe.Pointer(p)).FpCache)).FnRefSum = (*TPCache)(unsafe.Pointer((*TPgHdr)(unsafe.Pointer(p)).FpCache)).FnRefSum + 1
}

func _sqlite3SectorSize(tls *libc.TLS, pFile uintptr) (r int32) {
	var iRet int32
	iRet = _sqlite3OsSectorSize(tls, pFile)
	if iRet < 32 {
		iRet = int32(512)
	} else {
		if iRet > 65536 {
			iRet = int32(MAX_SECTOR_SIZE)
		}
	}
	return iRet
}

func _sqlite3VdbeAddOp0(tls *libc.TLS, p uintptr, op int32) (r int32) {
	return _sqlite3VdbeAddOp3(tls, p, op, 0, 0, 0)
}

func _sqlite3VdbeAddOp2(tls *libc.TLS, p uintptr, op int32, p1 int32, p2 int32) (r int32) {
	return _sqlite3VdbeAddOp3(tls, p, op, p1, p2, 0)
}

func _sqlite3VdbeCurrentAddr(tls *libc.TLS, p uintptr) (r int32) {
	return (*TVdbe)(unsafe.Pointer(p)).FnOp
}

func _sqlite3WalBeginReadTransaction(tls *libc.TLS, pWal uintptr, pChanged uintptr) (r int32) {
	var rc int32
	rc = _walSehTry(tls, pWal, __ccgo_fp(_walSehBeginReadTransaction), pChanged, __ccgo_fp(callback_walHandleException()))
	return rc
}

func _sqlite3WalBeginWriteTransaction(tls *libc.TLS, pWal uintptr) (r int32) {
	var rc int32
	if (*TWal)(unsafe.Pointer(pWal)).FreadOnly != 0 {
		return int32(SQLITE_READONLY)
	}
	rc = _walLockExclusive(tls, pWal, WAL_WRITE_LOCK, int32(1))
	if rc != 0 {
		return rc
	}
	(*TWal)(unsafe.Pointer(pWal)).FwriteLock = uint8(1)
	rc = _walSehTry(tls, pWal, __ccgo_fp(_walSehBeginWriteCheck), uintptr(0), uintptr(0))
	if rc != SQLITE_OK {
		_walUnlockExclusive(tls, pWal, WAL_WRITE_LOCK, int32(1))
		(*TWal)(unsafe.Pointer(pWal)).FwriteLock = uint8(0)
	}
	return rc
}

func _sqlite3WalDbsize(tls *libc.TLS, pWal uintptr) (r TPgno) {
	if pWal != 0 && int32((*TWal)(unsafe.Pointer(pWal)).FreadLock) >= 0 {
		return (*TWal)(unsafe.Pointer(pWal)).Fhdr.FnPage
	}
	return uint32(0)
}

func _sqlite3WalEndReadTransaction(tls *libc.TLS, pWal uintptr) {
	if int32((*TWal)(unsafe.Pointer(pWal)).FreadLock) >= 0 {
		_sqlite3WalEndWriteTransaction(tls, pWal)
		_walUnlockShared(tls, pWal, int32(3)+int32((*TWal)(unsafe.Pointer(pWal)).FreadLock))
		(*TWal)(unsafe.Pointer(pWal)).FreadLock = int16(-int32(1))
	}
}

func _sqlite3WalEndWriteTransaction(tls *libc.TLS, pWal uintptr) (r int32) {
	if (*TWal)(unsafe.Pointer(pWal)).FwriteLock != 0 {
		_walUnlockExclusive(tls, pWal, WAL_WRITE_LOCK, int32(1))
		(*TWal)(unsafe.Pointer(pWal)).FwriteLock = uint8(0)
		(*TWal)(unsafe.Pointer(pWal)).FiReCksum = uint32(0)
		(*TWal)(unsafe.Pointer(pWal)).FtruncateOnCommit = uint8(0)
	}
	return SQLITE_OK
}

func _sqlite3WalFindFrame(tls *libc.TLS, pWal uintptr, pgno TPgno, piRead uintptr) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var rc int32
	var _ TWalSehFindFrame
	(*(*TWalSehFindFrame)(unsafe.Pointer(bp))).Fpgno = pgno
	(*(*TWalSehFindFrame)(unsafe.Pointer(bp))).FpiRead = piRead
	rc = _walSehTry(tls, pWal, __ccgo_fp(_walSehFindFrame), bp, uintptr(0))
	return rc
}

func _sqlite3WalFrames(tls *libc.TLS, pWal uintptr, szPage int32, pList uintptr, nTruncate TPgno, isCommit int32, sync_flags int32) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var rc int32
	var _ TWalSehFrames
	(*(*TWalSehFrames)(unsafe.Pointer(bp))).FszPage = szPage
	(*(*TWalSehFrames)(unsafe.Pointer(bp))).FpList = pList
	(*(*TWalSehFrames)(unsafe.Pointer(bp))).FnTruncate = nTruncate
	(*(*TWalSehFrames)(unsafe.Pointer(bp))).FisCommit = isCommit
	(*(*TWalSehFrames)(unsafe.Pointer(bp))).Fsync_flags = sync_flags
	rc = _walSehTry(tls, pWal, __ccgo_fp(_walSehFrames), bp, __ccgo_fp(callback_walHandleException()))
	return rc
}

func _sqlite3_db_status__ccgo_gp(tls *libc.TLS, db uintptr, op int32, pCurrent unsafe.Pointer, pHighwtr unsafe.Pointer, resetFlag int32) (r int32) {
	var C, H Tsqlite3_int64
	var rc int32
	C = 0
	H = 0
	rc = _sqlite3_db_status64__ccgo_gp(tls, db, op, unsafe.Pointer(&C), unsafe.Pointer(&H), resetFlag)
	if rc == 0 {
		*(*int32)(pCurrent) = int32(C & 2147483647)
		*(*int32)(pHighwtr) = int32(H & 2147483647)
	}
	return rc
}

func _sqlite3_prepare_v2__ccgo_gp(tls *libc.TLS, db uintptr, zSql uintptr, nBytes int32, ppStmt unsafe.Pointer, pzTail unsafe.Pointer) (r int32) {
	var rc int32
	rc = _sqlite3LockAndPrepare(tls, db, zSql, nBytes, uint32(SQLITE_PREPARE_SAVESQL), uintptr(0), ppStmt, pzTail)
	return rc
}

func _statResetCounts(tls *libc.TLS, pCsr uintptr) {
	(*TStatCursor)(unsafe.Pointer(pCsr)).FnCell = 0
	(*TStatCursor)(unsafe.Pointer(pCsr)).FnMxPayload = 0
	(*TStatCursor)(unsafe.Pointer(pCsr)).FnUnused = 0
	(*TStatCursor)(unsafe.Pointer(pCsr)).FnPayload = 0
	(*TStatCursor)(unsafe.Pointer(pCsr)).FszPage = 0
	(*TStatCursor)(unsafe.Pointer(pCsr)).FnPage = 0
}

func _subjournalPageIfRequired(tls *libc.TLS, pPg uintptr) (r int32) {
	if _subjRequiresPage(tls, pPg) != 0 {
		return _subjournalPage(tls, pPg)
	} else {
		return SQLITE_OK
	}
	return r
}

func _walBusyLock(tls *libc.TLS, pWal uintptr, __ccgo_fp_xBusy uintptr, pBusyArg uintptr, lockIdx int32, n int32) (r int32) {
	var rc int32
	for cond := true; cond; cond = __ccgo_fp_xBusy != 0 && rc == 5 && (*(*func(*libc.TLS, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{__ccgo_fp_xBusy})))(tls, pBusyArg) != 0 {
		rc = _walLockExclusive(tls, pWal, lockIdx, n)
	}
	return rc
}

func _walChecksumBytes(tls *libc.TLS, nativeCksum int32, a uintptr, nByte int32, aIn uintptr, aOut unsafe.Pointer) {
	var aData, aEnd, v2 uintptr
	var s1, s2, v1 Tu32
	aData = a
	aEnd = a + uintptr(nByte)
	if aIn != 0 {
		s1 = *(*Tu32)(unsafe.Pointer(aIn))
		s2 = *(*Tu32)(unsafe.Pointer(aIn + 1*4))
	} else {
		v1 = uint32(0)
		s2 = v1
		s1 = v1
	}
	if !(nativeCksum != 0) {
		for cond := true; cond; cond = aData < aEnd {
			s1 = s1 + (*(*Tu32)(unsafe.Pointer(aData))&255<<24 + *(*Tu32)(unsafe.Pointer(aData))&65280<<8 + *(*Tu32)(unsafe.Pointer(aData))&16711680>>8 + *(*Tu32)(unsafe.Pointer(aData))&4278190080>>24 + s2)
			s2 = s2 + (*(*Tu32)(unsafe.Pointer(aData + 1*4))&255<<24 + *(*Tu32)(unsafe.Pointer(aData + 1*4))&65280<<8 + *(*Tu32)(unsafe.Pointer(aData + 1*4))&16711680>>8 + *(*Tu32)(unsafe.Pointer(aData + 1*4))&4278190080>>24 + s1)
			aData = aData + uintptr(2)*4
		}
	} else {
		if nByte%64 == 0 {
			for cond := true; cond; cond = aData < aEnd {
				v2 = aData
				aData += 4
				s1 = s1 + (*(*Tu32)(unsafe.Pointer(v2)) + s2)
				v2 = aData
				aData += 4
				s2 = s2 + (*(*Tu32)(unsafe.Pointer(v2)) + s1)
				v2 = aData
				aData += 4
				s1 = s1 + (*(*Tu32)(unsafe.Pointer(v2)) + s2)
				v2 = aData
				aData += 4
				s2 = s2 + (*(*Tu32)(unsafe.Pointer(v2)) + s1)
				v2 = aData
				aData += 4
				s1 = s1 + (*(*Tu32)(unsafe.Pointer(v2)) + s2)
				v2 = aData
				aData += 4
				s2 = s2 + (*(*Tu32)(unsafe.Pointer(v2)) + s1)
				v2 = aData
				aData += 4
				s1 = s1 + (*(*Tu32)(unsafe.Pointer(v2)) + s2)
				v2 = aData
				aData += 4
				s2 = s2 + (*(*Tu32)(unsafe.Pointer(v2)) + s1)
				v2 = aData
				aData += 4
				s1 = s1 + (*(*Tu32)(unsafe.Pointer(v2)) + s2)
				v2 = aData
				aData += 4
				s2 = s2 + (*(*Tu32)(unsafe.Pointer(v2)) + s1)
				v2 = aData
				aData += 4
				s1 = s1 + (*(*Tu32)(unsafe.Pointer(v2)) + s2)
				v2 = aData
				aData += 4
				s2 = s2 + (*(*Tu32)(unsafe.Pointer(v2)) + s1)
				v2 = aData
				aData += 4
				s1 = s1 + (*(*Tu32)(unsafe.Pointer(v2)) + s2)
				v2 = aData
				aData += 4
				s2 = s2 + (*(*Tu32)(unsafe.Pointer(v2)) + s1)
				v2 = aData
				aData += 4
				s1 = s1 + (*(*Tu32)(unsafe.Pointer(v2)) + s2)
				v2 = aData
				aData += 4
				s2 = s2 + (*(*Tu32)(unsafe.Pointer(v2)) + s1)
			}
		} else {
			for cond := true; cond; cond = aData < aEnd {
				v2 = aData
				aData += 4
				s1 = s1 + (*(*Tu32)(unsafe.Pointer(v2)) + s2)
				v2 = aData
				aData += 4
				s2 = s2 + (*(*Tu32)(unsafe.Pointer(v2)) + s1)
			}
		}
	}
	*(*Tu32)(aOut) = s1
	*(*Tu32)(unsafe.Add(aOut, 4)) = s2
}

func _walIndexHdr(tls *libc.TLS, pWal uintptr) (r uintptr) {
	_modernc_seh_inject(tls, pWal)
	return *(*uintptr)(unsafe.Pointer((*TWal)(unsafe.Pointer(pWal)).FapWiData))
}

func _walIteratorFree(tls *libc.TLS, p uintptr) {
	Xsqlite3_free(tls, p)
}

func _walNextHash(tls *libc.TLS, iPriorHash int32) (r int32) {
	return (iPriorHash + 1) & int32(8191)
}

func _walRestartLog(tls *libc.TLS, pWal uintptr) (r int32) {
	var cnt, notUsed, rc int32
	var pInfo uintptr
	var _ Tu32
	rc = SQLITE_OK
	if int32((*TWal)(unsafe.Pointer(pWal)).FreadLock) == 0 {
		bp := tls.Alloc(16)
		defer tls.Free(16)
		pInfo = _walCkptInfo(tls, pWal)
		if (*TWalCkptInfo)(unsafe.Pointer(pInfo)).FnBackfill > 0 {
			Xsqlite3_randomness(tls, int32(4), bp)
			rc = _walLockExclusive(tls, pWal, int32(4), int32(4))
			if rc == SQLITE_OK {
				_walRestartHdr(tls, pWal, *(*Tu32)(unsafe.Pointer(bp)))
				_walUnlockExclusive(tls, pWal, int32(4), int32(4))
			} else {
				if rc != 5 {
					return rc
				}
			}
		}
		_walUnlockShared(tls, pWal, int32(3))
		(*TWal)(unsafe.Pointer(pWal)).FreadLock = int16(-int32(1))
		cnt = 0
		for cond := true; cond; cond = rc == -int32(1) {
			rc = _walTryBeginRead(tls, pWal, unsafe.Pointer(&notUsed), int32(1), unsafe.Pointer(&cnt))
		}
	}
	return rc
}

func _walSehBeginReadTransaction(tls *libc.TLS, pWal uintptr, p uintptr) (r int32) {
	return _walBeginReadTransaction(tls, pWal, p)
}

func _walSehFindFrame(tls *libc.TLS, pWal uintptr, p uintptr) (r int32) {
	var a uintptr
	a = p
	return _walFindFrame(tls, pWal, (*TWalSehFindFrame)(unsafe.Pointer(a)).Fpgno, unsafe.Pointer((*TWalSehFindFrame)(unsafe.Pointer(a)).FpiRead))
}

func _walSehFrames(tls *libc.TLS, pWal uintptr, p uintptr) (r int32) {
	var a uintptr
	a = p
	return _walFrames(tls, pWal, (*TWalSehFrames)(unsafe.Pointer(a)).FszPage, (*TWalSehFrames)(unsafe.Pointer(a)).FpList, (*TWalSehFrames)(unsafe.Pointer(a)).FnTruncate, (*TWalSehFrames)(unsafe.Pointer(a)).FisCommit, (*TWalSehFrames)(unsafe.Pointer(a)).Fsync_flags)
}

func _walSehTry(tls *libc.TLS, pWal uintptr, __ccgo_fp_xBody uintptr, pArg uintptr, __ccgo_fp_xOnFault uintptr) (r int32) {
	var rc int32
	rc = _modernc_seh_try(tls, pWal, __ccgo_fp_xBody, pArg, __ccgo_fp_xOnFault)
	return rc
}

const EDEVERR = 83

const F_FULLFSYNC = 51

const PROXY_HOSTIDLEN = 16

type TByteRangeLockPB2 = struct {
	Foffset        uint64
	Flength        uint64
	FretRangeStart uint64
	FunLockFlag    uint8
	FstartEndFlag  uint8
	Ffd            int32
}

type TafpLockingContext = struct {
	Freserved int32
	FdbPath   uintptr
}

type Tfsid_t = struct{ Fval [2]Tint32_t }

type Tnlink_t = uint16

type TproxyLockingContext = struct {
	FconchFile         uintptr
	FconchFilePath     uintptr
	FlockProxy         uintptr
	FlockProxyPath     uintptr
	FdbPath            uintptr
	FconchHeld         int32
	FnFails            int32
	FoldLockingContext uintptr
	FpOldMethod        uintptr
}

type Tstat = struct {
	Fst_dev           Tdev_t
	Fst_mode          Tmode_t
	Fst_nlink         Tnlink_t
	Fst_ino           t__darwin_ino64_t
	Fst_uid           Tuid_t
	Fst_gid           Tgid_t
	Fst_rdev          Tdev_t
	Fst_atimespec     Ttimespec
	Fst_mtimespec     Ttimespec
	Fst_ctimespec     Ttimespec
	Fst_birthtimespec Ttimespec
	Fst_size          Toff_t
	Fst_blocks        Tblkcnt_t
	Fst_blksize       Tblksize_t
	Fst_flags         t__uint32_t
	Fst_gen           t__uint32_t
	Fst_lspare        t__int32_t
	Fst_qspare        [2]t__int64_t
}

type Tstatfs = struct {
	Ff_bsize       Tuint32_t
	Ff_iosize      Tint32_t
	Ff_blocks      Tuint64_t
	Ff_bfree       Tuint64_t
	Ff_bavail      Tuint64_t
	Ff_files       Tuint64_t
	Ff_ffree       Tuint64_t
	Ff_fsid        Tfsid_t
	Ff_owner       Tuid_t
	Ff_type        Tuint32_t
	Ff_flags       Tuint32_t
	Ff_fssubtype   Tuint32_t
	Ff_fstypename  [16]int8
	Ff_mntonname   [1024]int8
	Ff_mntfromname [1024]int8
	Ff_flags_ext   Tuint32_t
	Ff_reserved    [7]Tuint32_t
}

type Ttimespec = struct {
	Ftv_sec  t__darwin_time_t
	Ftv_nsec int64
}

type TunixFile = struct {
	FpMethod               uintptr
	FpVfs                  uintptr
	FpInode                uintptr
	Fh                     int32
	FeFileLock             uint8
	FctrlFlags             uint16
	FlastErrno             int32
	FlockingContext        uintptr
	FpPreallocatedUnused   uintptr
	FzPath                 uintptr
	FpShm                  uintptr
	FszChunk               int32
	FnFetchOut             int32
	FmmapSize              Tsqlite3_int64
	FmmapSizeActual        Tsqlite3_int64
	FmmapSizeMax           Tsqlite3_int64
	FpMapRegion            uintptr
	FsectorSize            int32
	FdeviceCharacteristics int32
	FopenFlags             int32
	FfsFlags               uint32
}

type TunixInodeInfo = struct {
	FfileId          TunixFileId
	FpLockMutex      uintptr
	FnShared         int32
	FnLock           int32
	FeFileLock       uint8
	FbProcessLock    uint8
	FbLockIsReadOnly uint8
	FhLock           int32
	FpUnused         uintptr
	FnRef            int32
	FpShmNode        uintptr
	FpNext           uintptr
	FpPrev           uintptr
	FsharedByte      uint64
}

type Tuuid_t = [16]uint8

func Xsqlite3_backup_init(tls *libc.TLS, pDestDb uintptr, zDestDb uintptr, pSrcDb uintptr, zSrcDb uintptr) (r uintptr) {
	var nDest int32
	var p, pDest uintptr
	Xsqlite3_mutex_enter(tls, (*Tsqlite3)(unsafe.Pointer(pSrcDb)).Fmutex)
	Xsqlite3_mutex_enter(tls, (*Tsqlite3)(unsafe.Pointer(pDestDb)).Fmutex)
	if pSrcDb == pDestDb {
		_sqlite3ErrorWithMsg(tls, pDestDb, int32(SQLITE_ERROR), __ccgo_ts+5582, 0)
		p = uintptr(0)
	} else {
		nDest = _sqlite3Strlen30(tls, zDestDb)
		p = _sqlite3MallocZero(tls, uint64(uint64(80)+uint64(nDest)+1))
		if !(p != 0) {
			_sqlite3Error(tls, pDestDb, int32(SQLITE_NOMEM))
		} else {
			(*Tsqlite3_backup)(unsafe.Pointer(p)).FzDestDb = p + 1*80
			libc.X__builtin___memcpy_chk(tls, (*Tsqlite3_backup)(unsafe.Pointer(p)).FzDestDb, zDestDb, uint64(nDest), ^t__predefined_size_t(0))
		}
	}
	if p != 0 {
		pDest = _findBtree(tls, pDestDb, pDestDb, zDestDb)
		(*Tsqlite3_backup)(unsafe.Pointer(p)).FpSrc = _findBtree(tls, pDestDb, pSrcDb, zSrcDb)
		(*Tsqlite3_backup)(unsafe.Pointer(p)).FpDestDb = pDestDb
		(*Tsqlite3_backup)(unsafe.Pointer(p)).FpSrcDb = pSrcDb
		(*Tsqlite3_backup)(unsafe.Pointer(p)).FiNext = uint32(1)
		(*Tsqlite3_backup)(unsafe.Pointer(p)).FisAttached = 0
		if uintptr(0) == (*Tsqlite3_backup)(unsafe.Pointer(p)).FpSrc || uintptr(0) == pDest || _checkReadTransaction(tls, pDestDb, pDest) != SQLITE_OK {
			Xsqlite3_free(tls, p)
			p = uintptr(0)
		}
	}
	if p != 0 {
		(*TBtree)(unsafe.Pointer((*Tsqlite3_backup)(unsafe.Pointer(p)).FpSrc)).FnBackup = (*TBtree)(unsafe.Pointer((*Tsqlite3_backup)(unsafe.Pointer(p)).FpSrc)).FnBackup + 1
	}
	Xsqlite3_mutex_leave(tls, (*Tsqlite3)(unsafe.Pointer(pDestDb)).Fmutex)
	Xsqlite3_mutex_leave(tls, (*Tsqlite3)(unsafe.Pointer(pSrcDb)).Fmutex)
	return p
}

func Xsqlite3_deserialize(tls *libc.TLS, db uintptr, zSchema uintptr, pData uintptr, szDb Tsqlite3_int64, szBuf Tsqlite3_int64, mFlags uint32) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var iDb, rc int32
	var p, pStmt, pStore, zSql uintptr
	pStmt = uintptr(0)
	Xsqlite3_mutex_enter(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	if zSchema == 0 {
		zSchema = (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb))).FzDbSName
	}
	iDb = _sqlite3FindDbName(tls, db, zSchema)
	if iDb < 2 && iDb != 0 {
		rc = int32(SQLITE_ERROR)
		goto end_deserialize
	}
	zSql = Xsqlite3_mprintf(tls, __ccgo_ts+4543, libc.VaList(bp+8, zSchema))
	if zSql == 0 {
		rc = int32(SQLITE_NOMEM)
	} else {
		rc = _sqlite3_prepare_v2__ccgo_gp(tls, db, zSql, -int32(1), unsafe.Pointer(&pStmt), nil)
		Xsqlite3_free(tls, zSql)
	}
	if rc != 0 {
		goto end_deserialize
	}
	(*Tsqlite3)(unsafe.Pointer(db)).Finit1.FiDb = uint8(iDb)
	libc.SetBitFieldPtr8Uint32(db+200+8, uint32(1), 3, 0x8)
	Xsqlite3_step(tls, pStmt)
	libc.SetBitFieldPtr8Uint32(db+200+8, uint32(0), 3, 0x8)
	rc = Xsqlite3_finalize(tls, pStmt)
	if rc != SQLITE_OK {
		goto end_deserialize
	}
	p = _memdbFromDbSchema(tls, db, zSchema)
	if p == 0 {
		rc = int32(SQLITE_ERROR)
	} else {
		pStore = (*TMemFile)(unsafe.Pointer(p)).FpStore
		(*TMemStore)(unsafe.Pointer(pStore)).FaData = pData
		pData = uintptr(0)
		(*TMemStore)(unsafe.Pointer(pStore)).Fsz = szDb
		(*TMemStore)(unsafe.Pointer(pStore)).FszAlloc = szBuf
		(*TMemStore)(unsafe.Pointer(pStore)).FszMax = szBuf
		if (*TMemStore)(unsafe.Pointer(pStore)).FszMax < _sqlite3Config.FmxMemdbSize {
			(*TMemStore)(unsafe.Pointer(pStore)).FszMax = _sqlite3Config.FmxMemdbSize
		}
		(*TMemStore)(unsafe.Pointer(pStore)).FmFlags = mFlags
		rc = SQLITE_OK
	}
	goto end_deserialize
end_deserialize:
	;
	if pData != 0 && mFlags&1 != 0 {
		Xsqlite3_free(tls, pData)
	}
	Xsqlite3_mutex_leave(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	return rc
}

func Xsqlite3_randomness(tls *libc.TLS, N int32, pBuf uintptr) {
	var mutex, pVfs, zBuf, v1 uintptr
	zBuf = pBuf
	if Xsqlite3_initialize(tls) != 0 {
		return
	}
	mutex = _sqlite3MutexAlloc(tls, int32(SQLITE_MUTEX_STATIC_PRNG))
	Xsqlite3_mutex_enter(tls, mutex)
	if N <= 0 || pBuf == 0 {
		*(*Tu32)(unsafe.Pointer(uintptr(unsafe.Pointer(&_sqlite3Prng)))) = uint32(0)
		Xsqlite3_mutex_leave(tls, mutex)
		return
	}
	if *(*Tu32)(unsafe.Pointer(uintptr(unsafe.Pointer(&_sqlite3Prng)))) == 0 {
		pVfs = Xsqlite3_vfs_find(tls, uintptr(0))
		libc.X__builtin___memcpy_chk(tls, uintptr(unsafe.Pointer(&_sqlite3Prng)), uintptr(unsafe.Pointer(&_chacha20_init)), uint64(16), ^t__predefined_size_t(0))
		if pVfs == 0 {
			*(*[44]byte)(unsafe.Pointer(uintptr(unsafe.Pointer(&_sqlite3Prng)) + 4*4)) = [44]byte{}
		} else {
			_sqlite3OsRandomness(tls, pVfs, int32(44), uintptr(unsafe.Pointer(&_sqlite3Prng))+4*4)
		}
		*(*Tu32)(unsafe.Pointer(uintptr(unsafe.Pointer(&_sqlite3Prng)) + 15*4)) = *(*Tu32)(unsafe.Pointer(uintptr(unsafe.Pointer(&_sqlite3Prng)) + 12*4))
		*(*Tu32)(unsafe.Pointer(uintptr(unsafe.Pointer(&_sqlite3Prng)) + 12*4)) = uint32(0)
		_sqlite3Prng.Fn = uint8(0)
	}
	for int32(1) != 0 {
		if N <= int32(_sqlite3Prng.Fn) {
			libc.X__builtin___memcpy_chk(tls, zBuf, uintptr(unsafe.Pointer(&_sqlite3Prng))+64+uintptr(int32(_sqlite3Prng.Fn)-N), uint64(N), ^t__predefined_size_t(0))
			v1 = uintptr(unsafe.Pointer(&_sqlite3Prng)) + 128
			*(*Tu8)(unsafe.Pointer(v1)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v1))) - N)
			break
		}
		if int32(_sqlite3Prng.Fn) > 0 {
			libc.X__builtin___memcpy_chk(tls, zBuf, uintptr(unsafe.Pointer(&_sqlite3Prng))+64, uint64(_sqlite3Prng.Fn), ^t__predefined_size_t(0))
			N = N - int32(_sqlite3Prng.Fn)
			zBuf = zBuf + uintptr(_sqlite3Prng.Fn)
		}
		*(*Tu32)(unsafe.Pointer(uintptr(unsafe.Pointer(&_sqlite3Prng)) + 12*4)) = *(*Tu32)(unsafe.Pointer(uintptr(unsafe.Pointer(&_sqlite3Prng)) + 12*4)) + 1
		_chacha_block(tls, uintptr(unsafe.Pointer(&_sqlite3Prng))+64, uintptr(unsafe.Pointer(&_sqlite3Prng)))
		_sqlite3Prng.Fn = uint8(64)
	}
	Xsqlite3_mutex_leave(tls, mutex)
}

func Xsqlite3_serialize(tls *libc.TLS, db uintptr, zSchema uintptr, piSize uintptr, mFlags uint32) (r uintptr) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var iDb, nPage, pgno, rc, szPage, v1 int32
	var p, pBt, pOut, pPager, pStmt, pStore, pTo, zSql uintptr
	var sz Tsqlite3_int64
	var _ uintptr
	szPage = 0
	pStmt = uintptr(0)
	pOut = uintptr(0)
	Xsqlite3_mutex_enter(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	if zSchema == 0 {
		zSchema = (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb))).FzDbSName
	}
	p = _memdbFromDbSchema(tls, db, zSchema)
	iDb = _sqlite3FindDbName(tls, db, zSchema)
	if piSize != 0 {
		*(*Tsqlite3_int64)(unsafe.Pointer(piSize)) = int64(-int32(1))
	}
	if iDb < 0 {
		goto serialize_out
	}
	if p != 0 {
		pStore = (*TMemFile)(unsafe.Pointer(p)).FpStore
		if piSize != 0 {
			*(*Tsqlite3_int64)(unsafe.Pointer(piSize)) = (*TMemStore)(unsafe.Pointer(pStore)).Fsz
		}
		if mFlags&1 != 0 {
			pOut = (*TMemStore)(unsafe.Pointer(pStore)).FaData
		} else {
			pOut = Xsqlite3_malloc64(tls, uint64((*TMemStore)(unsafe.Pointer(pStore)).Fsz))
			if pOut != 0 {
				libc.X__builtin___memcpy_chk(tls, pOut, (*TMemStore)(unsafe.Pointer(pStore)).FaData, uint64((*TMemStore)(unsafe.Pointer(pStore)).Fsz), ^t__predefined_size_t(0))
			}
		}
		goto serialize_out
	}
	pBt = (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb)*32))).FpBt
	if pBt == 0 {
		goto serialize_out
	}
	szPage = _sqlite3BtreeGetPageSize(tls, pBt)
	zSql = Xsqlite3_mprintf(tls, __ccgo_ts+4495, libc.VaList(bp+16, zSchema))
	if zSql != 0 {
		v1 = _sqlite3_prepare_v2__ccgo_gp(tls, db, zSql, -int32(1), unsafe.Pointer(&pStmt), nil)
	} else {
		v1 = int32(SQLITE_NOMEM)
	}
	rc = v1
	Xsqlite3_free(tls, zSql)
	if rc != 0 {
		goto serialize_out
	}
	rc = Xsqlite3_step(tls, pStmt)
	if rc == 100 {
		sz = Xsqlite3_column_int64(tls, pStmt, 0) * int64(szPage)
		if sz == 0 {
			Xsqlite3_reset(tls, pStmt)
			_sqlite3_exec__ccgo_gp(tls, db, __ccgo_ts+4518, uintptr(0), uintptr(0), nil)
			rc = Xsqlite3_step(tls, pStmt)
			if rc == 100 {
				sz = Xsqlite3_column_int64(tls, pStmt, 0) * int64(szPage)
			}
		}
		if piSize != 0 {
			*(*Tsqlite3_int64)(unsafe.Pointer(piSize)) = sz
		}
		if mFlags&1 != 0 {
			pOut = uintptr(0)
		} else {
			pOut = Xsqlite3_malloc64(tls, uint64(sz))
			if pOut != 0 {
				nPage = Xsqlite3_column_int(tls, pStmt, 0)
				pPager = _sqlite3BtreePager(tls, pBt)
				pgno = int32(1)
				for {
					if !(pgno <= nPage) {
						break
					}
					*(*uintptr)(unsafe.Pointer(bp)) = uintptr(0)
					pTo = pOut + uintptr(int64(szPage)*int64(pgno-int32(1)))
					rc = _sqlite3PagerGet(tls, pPager, uint32(pgno), bp, 0)
					if rc == SQLITE_OK {
						libc.X__builtin___memcpy_chk(tls, pTo, _sqlite3PagerGetData(tls, *(*uintptr)(unsafe.Pointer(bp))), uint64(szPage), ^t__predefined_size_t(0))
					} else {
						libc.X__builtin___memset_chk(tls, pTo, 0, uint64(szPage), ^t__predefined_size_t(0))
					}
					_sqlite3PagerUnref(tls, *(*uintptr)(unsafe.Pointer(bp)))
					goto _2
				_2:
					;
					pgno = pgno + 1
				}
			}
		}
	}
	Xsqlite3_finalize(tls, pStmt)
	goto serialize_out
serialize_out:
	;
	Xsqlite3_mutex_leave(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	return pOut
}

func Xsqlite3_unlock_notify(tls *libc.TLS, db uintptr, __ccgo_fp_xNotify uintptr, _pArg uintptr) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	*(*uintptr)(unsafe.Pointer(bp)) = _pArg
	var p, v2 uintptr
	var rc int32
	rc = SQLITE_OK
	Xsqlite3_mutex_enter(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	_enterMutex(tls)
	if __ccgo_fp_xNotify == 0 {
		_removeFromBlockedList(tls, db)
		(*Tsqlite3)(unsafe.Pointer(db)).FpBlockingConnection = uintptr(0)
		(*Tsqlite3)(unsafe.Pointer(db)).FpUnlockConnection = uintptr(0)
		(*Tsqlite3)(unsafe.Pointer(db)).FxUnlockNotify = uintptr(0)
		(*Tsqlite3)(unsafe.Pointer(db)).FpUnlockArg = uintptr(0)
	} else {
		if uintptr(0) == (*Tsqlite3)(unsafe.Pointer(db)).FpBlockingConnection {
			(*(*func(*libc.TLS, uintptr, int32))(unsafe.Pointer(&struct{ uintptr }{__ccgo_fp_xNotify})))(tls, bp, int32(1))
		} else {
			p = (*Tsqlite3)(unsafe.Pointer(db)).FpBlockingConnection
			for {
				if !(p != 0 && p != db) {
					break
				}
				goto _1
			_1:
				;
				p = (*Tsqlite3)(unsafe.Pointer(p)).FpUnlockConnection
			}
			if p != 0 {
				rc = int32(SQLITE_LOCKED)
			} else {
				(*Tsqlite3)(unsafe.Pointer(db)).FpUnlockConnection = (*Tsqlite3)(unsafe.Pointer(db)).FpBlockingConnection
				(*Tsqlite3)(unsafe.Pointer(db)).FxUnlockNotify = __ccgo_fp_xNotify
				(*Tsqlite3)(unsafe.Pointer(db)).FpUnlockArg = *(*uintptr)(unsafe.Pointer(bp))
				_removeFromBlockedList(tls, db)
				_addToBlockedList(tls, db)
			}
		}
	}
	_leaveMutex(tls)
	if rc != 0 {
		v2 = __ccgo_ts + 26909
	} else {
		v2 = uintptr(0)
	}
	_sqlite3ErrorWithMsg(tls, db, rc, v2, 0)
	Xsqlite3_mutex_leave(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	return rc
}

func Xsqlite3_value_dup(tls *libc.TLS, pOrig uintptr) (r uintptr) {
	var pNew, v1 uintptr
	if pOrig == 0 {
		return uintptr(0)
	}
	pNew = Xsqlite3_malloc(tls, int32(56))
	if pNew == 0 {
		return uintptr(0)
	}
	*(*[56]byte)(unsafe.Pointer(pNew)) = [56]byte{}
	libc.X__builtin___memcpy_chk(tls, pNew, pOrig, uint64(24), ^t__predefined_size_t(0))
	v1 = pNew + 20
	*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) & int32(-4097))
	(*Tsqlite3_value)(unsafe.Pointer(pNew)).Fdb = uintptr(0)
	if int32((*Tsqlite3_value)(unsafe.Pointer(pNew)).Fflags)&int32(18) != 0 {
		v1 = pNew + 20
		*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) & int32(-12289))
		v1 = pNew + 20
		*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) | int32(16384))
		if _sqlite3VdbeMemMakeWriteable(tls, pNew) != SQLITE_OK {
			_sqlite3ValueFree(tls, pNew)
			pNew = uintptr(0)
		}
	} else {
		if int32((*Tsqlite3_value)(unsafe.Pointer(pNew)).Fflags)&1 != 0 {
			v1 = pNew + 20
			*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) & int32(-2561))
		}
	}
	return pNew
}

func Xsqlite3_wal_checkpoint_v2(tls *libc.TLS, db uintptr, zDb uintptr, eMode int32, pnLog uintptr, pnCkpt uintptr) (r int32) {
	var iDb, rc int32
	if pnLog != 0 {
		*(*int32)(unsafe.Pointer(pnLog)) = -int32(1)
	}
	if pnCkpt != 0 {
		*(*int32)(unsafe.Pointer(pnCkpt)) = -int32(1)
	}
	if eMode < -int32(1) || eMode > 3 {
		return _sqlite3MisuseError(tls, int32(191386))
	}
	Xsqlite3_mutex_enter(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	if zDb != 0 && *(*int8)(unsafe.Pointer(zDb)) != 0 {
		iDb = _sqlite3FindDbName(tls, db, zDb)
	} else {
		iDb = int32(12)
	}
	if iDb < 0 {
		bp := tls.Alloc(16)
		defer tls.Free(16)
		rc = int32(SQLITE_ERROR)
		_sqlite3ErrorWithMsg(tls, db, int32(SQLITE_ERROR), __ccgo_ts+26562, libc.VaList(bp+8, zDb))
	} else {
		(*Tsqlite3)(unsafe.Pointer(db)).FbusyHandler.FnBusy = 0
		rc = _sqlite3Checkpoint(tls, db, iDb, eMode, pnLog, pnCkpt)
		_sqlite3Error(tls, db, rc)
	}
	rc = _sqlite3ApiExit(tls, db, rc)
	if (*Tsqlite3)(unsafe.Pointer(db)).FnVdbeActive == 0 {
		libc.AtomicStoreNInt32(db+440, int32(0), int32(0))
	}
	Xsqlite3_mutex_leave(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	return rc
}

const _CS_DARWIN_USER_TEMP_DIR = 65537

func _afpCheckReservedLock(tls *libc.TLS, id uintptr, pResOut uintptr) (r int32) {
	var context, pFile uintptr
	var lrc, rc, reserved int32
	rc = SQLITE_OK
	reserved = 0
	pFile = id
	context = (*TunixFile)(unsafe.Pointer(pFile)).FlockingContext
	if (*TafpLockingContext)(unsafe.Pointer(context)).Freserved != 0 {
		*(*int32)(unsafe.Pointer(pResOut)) = int32(1)
		return SQLITE_OK
	}
	Xsqlite3_mutex_enter(tls, (*TunixInodeInfo)(unsafe.Pointer((*TunixFile)(unsafe.Pointer(pFile)).FpInode)).FpLockMutex)
	if int32((*TunixInodeInfo)(unsafe.Pointer((*TunixFile)(unsafe.Pointer(pFile)).FpInode)).FeFileLock) > 1 {
		reserved = int32(1)
	}
	if !(reserved != 0) {
		lrc = _afpSetLock(tls, (*TafpLockingContext)(unsafe.Pointer(context)).FdbPath, pFile, uint64(_sqlite3PendingByte+int32(1)), uint64(1), int32(1))
		if SQLITE_OK == lrc {
			lrc = _afpSetLock(tls, (*TafpLockingContext)(unsafe.Pointer(context)).FdbPath, pFile, uint64(_sqlite3PendingByte+int32(1)), uint64(1), 0)
		} else {
			reserved = int32(1)
		}
		if lrc != SQLITE_OK && lrc != 5 {
			rc = lrc
		}
	}
	Xsqlite3_mutex_leave(tls, (*TunixInodeInfo)(unsafe.Pointer((*TunixFile)(unsafe.Pointer(pFile)).FpInode)).FpLockMutex)
	*(*int32)(unsafe.Pointer(pResOut)) = reserved
	return rc
}

func _afpClose(tls *libc.TLS, id uintptr) (r int32) {
	var pFile, pInode uintptr
	var rc int32
	rc = SQLITE_OK
	pFile = id
	_afpUnlock(tls, id, NO_LOCK)
	_unixEnterMutex(tls)
	if (*TunixFile)(unsafe.Pointer(pFile)).FpInode != 0 {
		pInode = (*TunixFile)(unsafe.Pointer(pFile)).FpInode
		Xsqlite3_mutex_enter(tls, (*TunixInodeInfo)(unsafe.Pointer(pInode)).FpLockMutex)
		if (*TunixInodeInfo)(unsafe.Pointer(pInode)).FnLock != 0 {
			_setPendingFd(tls, pFile)
		}
		Xsqlite3_mutex_leave(tls, (*TunixInodeInfo)(unsafe.Pointer(pInode)).FpLockMutex)
	}
	_releaseInodeInfo(tls, pFile)
	Xsqlite3_free(tls, (*TunixFile)(unsafe.Pointer(pFile)).FlockingContext)
	rc = _closeUnixFile(tls, id)
	_unixLeaveMutex(tls)
	return rc
}

func _afpSetLock(tls *libc.TLS, path uintptr, pFile uintptr, offset uint64, length uint64, setLockFlag int32) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var err, rc, tErrno, v1 int32
	var _ TByteRangeLockPB2
	if setLockFlag != 0 {
		v1 = 0
	} else {
		v1 = int32(1)
	}
	(*(*TByteRangeLockPB2)(unsafe.Pointer(bp))).FunLockFlag = uint8(v1)
	(*(*TByteRangeLockPB2)(unsafe.Pointer(bp))).FstartEndFlag = uint8(0)
	(*(*TByteRangeLockPB2)(unsafe.Pointer(bp))).Foffset = offset
	(*(*TByteRangeLockPB2)(unsafe.Pointer(bp))).Flength = length
	(*(*TByteRangeLockPB2)(unsafe.Pointer(bp))).Ffd = (*TunixFile)(unsafe.Pointer(pFile)).Fh
	err = libc.Xfsctl(tls, path, uint64(3223353879), bp, uint32(0))
	if err == -int32(1) {
		tErrno = *(*int32)(unsafe.Pointer(libc.X__error(tls)))
		if setLockFlag != 0 {
			v1 = int32(3850)
		} else {
			v1 = int32(2058)
		}
		rc = _sqliteErrorFromPosixError(tls, tErrno, v1)
		if rc != SQLITE_OK && rc != 5 {
			_storeLastErrno(tls, pFile, tErrno)
		}
		return rc
	} else {
		return SQLITE_OK
	}
	return r
}

func _allocateTempSpace(tls *libc.TLS, pBt uintptr) (r int32) {
	var pCur uintptr
	(*TBtShared)(unsafe.Pointer(pBt)).FpTmpSpace = _sqlite3PageMalloc(tls, int32((*TBtShared)(unsafe.Pointer(pBt)).FpageSize))
	if (*TBtShared)(unsafe.Pointer(pBt)).FpTmpSpace == 0 {
		pCur = (*TBtShared)(unsafe.Pointer(pBt)).FpCursor
		(*TBtShared)(unsafe.Pointer(pBt)).FpCursor = (*TBtCursor)(unsafe.Pointer(pCur)).FpNext
		*(*[296]byte)(unsafe.Pointer(pCur)) = [296]byte{}
		return int32(SQLITE_NOMEM)
	}
	*(*[8]byte)(unsafe.Pointer((*TBtShared)(unsafe.Pointer(pBt)).FpTmpSpace)) = [8]byte{}
	*(*uintptr)(unsafe.Pointer(pBt + 136)) += uintptr(4)
	return SQLITE_OK
}

func _backupOnePage(tls *libc.TLS, p uintptr, iSrcPg TPgno, zSrcData uintptr, bUpdate int32) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var iDest TPgno
	var iEnd, iOff Ti64
	var nCopy, nDestPgsz, nSrcPgsz, rc, v1, v3 int32
	var pDestPager, zDestData, zIn, zOut uintptr
	var v5 bool
	var _ uintptr
	pDestPager = _sqlite3BtreePager(tls, (*Tsqlite3_backup)(unsafe.Pointer(p)).FpDest)
	nSrcPgsz = _sqlite3BtreeGetPageSize(tls, (*Tsqlite3_backup)(unsafe.Pointer(p)).FpSrc)
	nDestPgsz = _sqlite3BtreeGetPageSize(tls, (*Tsqlite3_backup)(unsafe.Pointer(p)).FpDest)
	if nSrcPgsz < nDestPgsz {
		v1 = nSrcPgsz
	} else {
		v1 = nDestPgsz
	}
	nCopy = v1
	iEnd = int64(iSrcPg) * int64(nSrcPgsz)
	rc = SQLITE_OK
	iOff = iEnd - int64(nSrcPgsz)
	for {
		if !(rc == SQLITE_OK && iOff < iEnd) {
			break
		}
		*(*uintptr)(unsafe.Pointer(bp)) = uintptr(0)
		iDest = uint32(iOff/int64(nDestPgsz)) + 1
		if iDest == uint32(_sqlite3PendingByte)/(*TBtShared)(unsafe.Pointer((*TBtree)(unsafe.Pointer((*Tsqlite3_backup)(unsafe.Pointer(p)).FpDest)).FpBt)).FpageSize+uint32(1) {
			goto _2
		}
		v1 = _sqlite3PagerGet(tls, pDestPager, iDest, bp, 0)
		rc = v1
		if v5 = SQLITE_OK == v1; v5 {
			v3 = _sqlite3PagerWrite(tls, *(*uintptr)(unsafe.Pointer(bp)))
			rc = v3
		}
		if v5 && SQLITE_OK == v3 {
			zIn = zSrcData + uintptr(iOff%int64(nSrcPgsz))
			zDestData = _sqlite3PagerGetData(tls, *(*uintptr)(unsafe.Pointer(bp)))
			zOut = zDestData + uintptr(iOff%int64(nDestPgsz))
			libc.X__builtin___memcpy_chk(tls, zOut, zIn, uint64(nCopy), ^t__predefined_size_t(0))
			*(*Tu8)(unsafe.Pointer(_sqlite3PagerGetExtra(tls, *(*uintptr)(unsafe.Pointer(bp))))) = uint8(0)
			if iOff == 0 && bUpdate == 0 {
				_sqlite3Put4byte(tls, unsafe.Pointer(zOut+28), _sqlite3BtreeLastPage(tls, (*Tsqlite3_backup)(unsafe.Pointer(p)).FpSrc))
			}
		}
		_sqlite3PagerUnref(tls, *(*uintptr)(unsafe.Pointer(bp)))
		goto _2
	_2:
		;
		iOff = iOff + int64(nDestPgsz)
	}
	return rc
}

func _btreeOverwriteContent(tls *libc.TLS, pPage uintptr, pDest uintptr, pX unsafe.Pointer, iOffset int32, iAmt int32) (r int32) {
	var i, nData, rc, rc1, rc2 int32
	nData = *(*int32)(unsafe.Add(pX, 36)) - iOffset
	if nData <= 0 {
		i = 0
		for {
			if !(i < iAmt && int32(*(*Tu8)(unsafe.Pointer(pDest + uintptr(i)))) == 0) {
				break
			}
			goto _1
		_1:
			;
			i = i + 1
		}
		if i < iAmt {
			rc = _sqlite3PagerWrite(tls, (*TMemPage)(unsafe.Pointer(pPage)).FpDbPage)
			if rc != 0 {
				return rc
			}
			libc.X__builtin___memset_chk(tls, pDest+uintptr(i), 0, uint64(iAmt-i), ^t__predefined_size_t(0))
		}
	} else {
		if nData < iAmt {
			rc1 = _btreeOverwriteContent(tls, pPage, pDest+uintptr(nData), pX, iOffset+nData, iAmt-nData)
			if rc1 != 0 {
				return rc1
			}
			iAmt = nData
		}
		if libc.Xmemcmp(tls, pDest, *(*uintptr)(unsafe.Add(pX, 16))+uintptr(iOffset), uint64(iAmt)) != 0 {
			rc2 = _sqlite3PagerWrite(tls, (*TMemPage)(unsafe.Pointer(pPage)).FpDbPage)
			if rc2 != 0 {
				return rc2
			}
			libc.X__builtin___memmove_chk(tls, pDest, *(*uintptr)(unsafe.Add(pX, 16))+uintptr(iOffset), uint64(iAmt), ^t__predefined_size_t(0))
		}
	}
	return SQLITE_OK
}

func _chacha_block(tls *libc.TLS, out uintptr, in uintptr) {
	bp := tls.Alloc(64)
	defer tls.Free(64)
	var i int32
	var _ [16]Tu32
	libc.X__builtin___memcpy_chk(tls, bp, in, uint64(64), ^t__predefined_size_t(0))
	i = 0
	for {
		if !(i < 10) {
			break
		}
		*(*Tu32)(unsafe.Pointer(bp)) += (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(4)]
		*(*Tu32)(unsafe.Pointer(bp + 12*4)) ^= (*(*[16]Tu32)(unsafe.Pointer(bp)))[0]
		(*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(12)] = (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(12)]<<int32(16) | (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(12)]>>int32(16)
		*(*Tu32)(unsafe.Pointer(bp + 8*4)) += (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(12)]
		*(*Tu32)(unsafe.Pointer(bp + 4*4)) ^= (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(8)]
		(*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(4)] = (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(4)]<<int32(12) | (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(4)]>>int32(20)
		*(*Tu32)(unsafe.Pointer(bp)) += (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(4)]
		*(*Tu32)(unsafe.Pointer(bp + 12*4)) ^= (*(*[16]Tu32)(unsafe.Pointer(bp)))[0]
		(*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(12)] = (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(12)]<<int32(8) | (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(12)]>>int32(24)
		*(*Tu32)(unsafe.Pointer(bp + 8*4)) += (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(12)]
		*(*Tu32)(unsafe.Pointer(bp + 4*4)) ^= (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(8)]
		(*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(4)] = (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(4)]<<int32(7) | (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(4)]>>int32(25)
		*(*Tu32)(unsafe.Pointer(bp + 1*4)) += (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(5)]
		*(*Tu32)(unsafe.Pointer(bp + 13*4)) ^= (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(1)]
		(*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(13)] = (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(13)]<<int32(16) | (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(13)]>>int32(16)
		*(*Tu32)(unsafe.Pointer(bp + 9*4)) += (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(13)]
		*(*Tu32)(unsafe.Pointer(bp + 5*4)) ^= (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(9)]
		(*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(5)] = (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(5)]<<int32(12) | (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(5)]>>int32(20)
		*(*Tu32)(unsafe.Pointer(bp + 1*4)) += (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(5)]
		*(*Tu32)(unsafe.Pointer(bp + 13*4)) ^= (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(1)]
		(*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(13)] = (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(13)]<<int32(8) | (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(13)]>>int32(24)
		*(*Tu32)(unsafe.Pointer(bp + 9*4)) += (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(13)]
		*(*Tu32)(unsafe.Pointer(bp + 5*4)) ^= (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(9)]
		(*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(5)] = (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(5)]<<int32(7) | (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(5)]>>int32(25)
		*(*Tu32)(unsafe.Pointer(bp + 2*4)) += (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(6)]
		*(*Tu32)(unsafe.Pointer(bp + 14*4)) ^= (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(2)]
		(*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(14)] = (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(14)]<<int32(16) | (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(14)]>>int32(16)
		*(*Tu32)(unsafe.Pointer(bp + 10*4)) += (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(14)]
		*(*Tu32)(unsafe.Pointer(bp + 6*4)) ^= (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(10)]
		(*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(6)] = (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(6)]<<int32(12) | (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(6)]>>int32(20)
		*(*Tu32)(unsafe.Pointer(bp + 2*4)) += (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(6)]
		*(*Tu32)(unsafe.Pointer(bp + 14*4)) ^= (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(2)]
		(*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(14)] = (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(14)]<<int32(8) | (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(14)]>>int32(24)
		*(*Tu32)(unsafe.Pointer(bp + 10*4)) += (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(14)]
		*(*Tu32)(unsafe.Pointer(bp + 6*4)) ^= (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(10)]
		(*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(6)] = (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(6)]<<int32(7) | (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(6)]>>int32(25)
		*(*Tu32)(unsafe.Pointer(bp + 3*4)) += (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(7)]
		*(*Tu32)(unsafe.Pointer(bp + 15*4)) ^= (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(3)]
		(*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(15)] = (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(15)]<<int32(16) | (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(15)]>>int32(16)
		*(*Tu32)(unsafe.Pointer(bp + 11*4)) += (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(15)]
		*(*Tu32)(unsafe.Pointer(bp + 7*4)) ^= (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(11)]
		(*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(7)] = (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(7)]<<int32(12) | (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(7)]>>int32(20)
		*(*Tu32)(unsafe.Pointer(bp + 3*4)) += (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(7)]
		*(*Tu32)(unsafe.Pointer(bp + 15*4)) ^= (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(3)]
		(*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(15)] = (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(15)]<<int32(8) | (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(15)]>>int32(24)
		*(*Tu32)(unsafe.Pointer(bp + 11*4)) += (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(15)]
		*(*Tu32)(unsafe.Pointer(bp + 7*4)) ^= (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(11)]
		(*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(7)] = (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(7)]<<int32(7) | (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(7)]>>int32(25)
		*(*Tu32)(unsafe.Pointer(bp)) += (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(5)]
		*(*Tu32)(unsafe.Pointer(bp + 15*4)) ^= (*(*[16]Tu32)(unsafe.Pointer(bp)))[0]
		(*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(15)] = (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(15)]<<int32(16) | (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(15)]>>int32(16)
		*(*Tu32)(unsafe.Pointer(bp + 10*4)) += (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(15)]
		*(*Tu32)(unsafe.Pointer(bp + 5*4)) ^= (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(10)]
		(*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(5)] = (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(5)]<<int32(12) | (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(5)]>>int32(20)
		*(*Tu32)(unsafe.Pointer(bp)) += (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(5)]
		*(*Tu32)(unsafe.Pointer(bp + 15*4)) ^= (*(*[16]Tu32)(unsafe.Pointer(bp)))[0]
		(*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(15)] = (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(15)]<<int32(8) | (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(15)]>>int32(24)
		*(*Tu32)(unsafe.Pointer(bp + 10*4)) += (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(15)]
		*(*Tu32)(unsafe.Pointer(bp + 5*4)) ^= (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(10)]
		(*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(5)] = (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(5)]<<int32(7) | (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(5)]>>int32(25)
		*(*Tu32)(unsafe.Pointer(bp + 1*4)) += (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(6)]
		*(*Tu32)(unsafe.Pointer(bp + 12*4)) ^= (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(1)]
		(*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(12)] = (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(12)]<<int32(16) | (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(12)]>>int32(16)
		*(*Tu32)(unsafe.Pointer(bp + 11*4)) += (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(12)]
		*(*Tu32)(unsafe.Pointer(bp + 6*4)) ^= (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(11)]
		(*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(6)] = (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(6)]<<int32(12) | (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(6)]>>int32(20)
		*(*Tu32)(unsafe.Pointer(bp + 1*4)) += (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(6)]
		*(*Tu32)(unsafe.Pointer(bp + 12*4)) ^= (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(1)]
		(*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(12)] = (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(12)]<<int32(8) | (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(12)]>>int32(24)
		*(*Tu32)(unsafe.Pointer(bp + 11*4)) += (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(12)]
		*(*Tu32)(unsafe.Pointer(bp + 6*4)) ^= (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(11)]
		(*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(6)] = (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(6)]<<int32(7) | (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(6)]>>int32(25)
		*(*Tu32)(unsafe.Pointer(bp + 2*4)) += (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(7)]
		*(*Tu32)(unsafe.Pointer(bp + 13*4)) ^= (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(2)]
		(*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(13)] = (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(13)]<<int32(16) | (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(13)]>>int32(16)
		*(*Tu32)(unsafe.Pointer(bp + 8*4)) += (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(13)]
		*(*Tu32)(unsafe.Pointer(bp + 7*4)) ^= (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(8)]
		(*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(7)] = (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(7)]<<int32(12) | (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(7)]>>int32(20)
		*(*Tu32)(unsafe.Pointer(bp + 2*4)) += (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(7)]
		*(*Tu32)(unsafe.Pointer(bp + 13*4)) ^= (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(2)]
		(*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(13)] = (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(13)]<<int32(8) | (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(13)]>>int32(24)
		*(*Tu32)(unsafe.Pointer(bp + 8*4)) += (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(13)]
		*(*Tu32)(unsafe.Pointer(bp + 7*4)) ^= (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(8)]
		(*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(7)] = (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(7)]<<int32(7) | (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(7)]>>int32(25)
		*(*Tu32)(unsafe.Pointer(bp + 3*4)) += (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(4)]
		*(*Tu32)(unsafe.Pointer(bp + 14*4)) ^= (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(3)]
		(*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(14)] = (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(14)]<<int32(16) | (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(14)]>>int32(16)
		*(*Tu32)(unsafe.Pointer(bp + 9*4)) += (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(14)]
		*(*Tu32)(unsafe.Pointer(bp + 4*4)) ^= (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(9)]
		(*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(4)] = (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(4)]<<int32(12) | (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(4)]>>int32(20)
		*(*Tu32)(unsafe.Pointer(bp + 3*4)) += (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(4)]
		*(*Tu32)(unsafe.Pointer(bp + 14*4)) ^= (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(3)]
		(*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(14)] = (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(14)]<<int32(8) | (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(14)]>>int32(24)
		*(*Tu32)(unsafe.Pointer(bp + 9*4)) += (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(14)]
		*(*Tu32)(unsafe.Pointer(bp + 4*4)) ^= (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(9)]
		(*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(4)] = (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(4)]<<int32(7) | (*(*[16]Tu32)(unsafe.Pointer(bp)))[int32(4)]>>int32(25)
		goto _1
	_1:
		;
		i = i + 1
	}
	i = 0
	for {
		if !(i < 16) {
			break
		}
		*(*Tu32)(unsafe.Pointer(out + uintptr(i)*4)) = (*(*[16]Tu32)(unsafe.Pointer(bp)))[i] + *(*Tu32)(unsafe.Pointer(in + uintptr(i)*4))
		goto _2
	_2:
		;
		i = i + 1
	}
}

func _checkAppendMsg(tls *libc.TLS, pCheck uintptr, zFormat uintptr, va uintptr) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var ap Tva_list
	_checkProgress(tls, pCheck)
	if !((*TIntegrityCk)(unsafe.Pointer(pCheck)).FmxErr != 0) {
		return
	}
	(*TIntegrityCk)(unsafe.Pointer(pCheck)).FmxErr = (*TIntegrityCk)(unsafe.Pointer(pCheck)).FmxErr - 1
	(*TIntegrityCk)(unsafe.Pointer(pCheck)).FnErr = (*TIntegrityCk)(unsafe.Pointer(pCheck)).FnErr + 1
	ap = va
	if (*TIntegrityCk)(unsafe.Pointer(pCheck)).FerrMsg.FnChar != 0 {
		Xsqlite3_str_append(tls, pCheck+72, __ccgo_ts+4714, int32(1))
	}
	if (*TIntegrityCk)(unsafe.Pointer(pCheck)).FzPfx != 0 {
		Xsqlite3_str_appendf(tls, pCheck+72, (*TIntegrityCk)(unsafe.Pointer(pCheck)).FzPfx, libc.VaList(bp+8, (*TIntegrityCk)(unsafe.Pointer(pCheck)).Fv0, (*TIntegrityCk)(unsafe.Pointer(pCheck)).Fv1, (*TIntegrityCk)(unsafe.Pointer(pCheck)).Fv2))
	}
	Xsqlite3_str_vappendf(tls, pCheck+72, zFormat, ap)
	if int32((*TIntegrityCk)(unsafe.Pointer(pCheck)).FerrMsg.FaccError) == 7 {
		_checkOom(tls, unsafe.Pointer(pCheck))
	}
}

func _checkList(tls *libc.TLS, pCheck uintptr, isFreeList int32, iPage TPgno, N Tu32) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var expected, n Tu32
	var i, nErrAtStart int32
	var iFreePage TPgno
	var pOvflData, v2 uintptr
	var _ uintptr
	expected = N
	nErrAtStart = (*TIntegrityCk)(unsafe.Pointer(pCheck)).FnErr
	for iPage != 0 && (*TIntegrityCk)(unsafe.Pointer(pCheck)).FmxErr != 0 {
		if _checkRef(tls, pCheck, iPage) != 0 {
			break
		}
		N = N - 1
		if _sqlite3PagerGet(tls, (*TIntegrityCk)(unsafe.Pointer(pCheck)).FpPager, iPage, bp, 0) != 0 {
			_checkAppendMsg(tls, pCheck, __ccgo_ts+4847, libc.VaList(bp+16, iPage))
			break
		}
		pOvflData = _sqlite3PagerGetData(tls, *(*uintptr)(unsafe.Pointer(bp)))
		if isFreeList != 0 {
			n = _sqlite3Get4byte(tls, unsafe.Pointer(pOvflData+4))
			if (*TBtShared)(unsafe.Pointer((*TIntegrityCk)(unsafe.Pointer(pCheck)).FpBt)).FautoVacuum != 0 {
				_checkPtrmap(tls, pCheck, iPage, uint8(PTRMAP_FREEPAGE), uint32(0))
			}
			if n > (*TBtShared)(unsafe.Pointer((*TIntegrityCk)(unsafe.Pointer(pCheck)).FpBt)).FusableSize/4-2 {
				_checkAppendMsg(tls, pCheck, __ccgo_ts+4869, libc.VaList(bp+16, iPage))
				N = N - 1
			} else {
				i = 0
				for {
					if !(i < int32(n)) {
						break
					}
					iFreePage = _sqlite3Get4byte(tls, unsafe.Pointer(pOvflData+uintptr(int32(8)+i*4)))
					if (*TBtShared)(unsafe.Pointer((*TIntegrityCk)(unsafe.Pointer(pCheck)).FpBt)).FautoVacuum != 0 {
						_checkPtrmap(tls, pCheck, iFreePage, uint8(PTRMAP_FREEPAGE), uint32(0))
					}
					_checkRef(tls, pCheck, iFreePage)
					goto _1
				_1:
					;
					i = i + 1
				}
				N = N - n
			}
		} else {
			if (*TBtShared)(unsafe.Pointer((*TIntegrityCk)(unsafe.Pointer(pCheck)).FpBt)).FautoVacuum != 0 && N > 0 {
				i = int32(_sqlite3Get4byte(tls, unsafe.Pointer(pOvflData)))
				_checkPtrmap(tls, pCheck, uint32(i), uint8(PTRMAP_OVERFLOW2), iPage)
			}
		}
		iPage = _sqlite3Get4byte(tls, unsafe.Pointer(pOvflData))
		_sqlite3PagerUnref(tls, *(*uintptr)(unsafe.Pointer(bp)))
	}
	if N != 0 && nErrAtStart == (*TIntegrityCk)(unsafe.Pointer(pCheck)).FnErr {
		if isFreeList != 0 {
			v2 = __ccgo_ts + 4908
		} else {
			v2 = __ccgo_ts + 4913
		}
		_checkAppendMsg(tls, pCheck, __ccgo_ts+4934, libc.VaList(bp+16, v2, expected-N, expected))
	}
}

func _checkReadTransaction(tls *libc.TLS, db uintptr, p uintptr) (r int32) {
	if _sqlite3BtreeTxnState(tls, p) != SQLITE_TXN_NONE {
		_sqlite3ErrorWithMsg(tls, db, int32(SQLITE_ERROR), __ccgo_ts+5551, 0)
		return int32(SQLITE_ERROR)
	}
	return SQLITE_OK
}

func _checkRef(tls *libc.TLS, pCheck uintptr, iPage TPgno) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	if iPage > (*TIntegrityCk)(unsafe.Pointer(pCheck)).FnCkPage || iPage == 0 {
		_checkAppendMsg(tls, pCheck, __ccgo_ts+4716, libc.VaList(bp+8, iPage))
		return int32(1)
	}
	if _getPageReferenced(tls, unsafe.Pointer(pCheck), iPage) != 0 {
		_checkAppendMsg(tls, pCheck, __ccgo_ts+4739, libc.VaList(bp+8, iPage))
		return int32(1)
	}
	_setPageReferenced(tls, unsafe.Pointer(pCheck), iPage)
	return 0
}

func _closeUnixFile(tls *libc.TLS, id uintptr) (r int32) {
	var pFile uintptr
	pFile = id
	_unixUnmapfile(tls, pFile)
	if (*TunixFile)(unsafe.Pointer(pFile)).Fh >= 0 {
		_robust_close(tls, pFile, (*TunixFile)(unsafe.Pointer(pFile)).Fh, int32(43115))
		(*TunixFile)(unsafe.Pointer(pFile)).Fh = -int32(1)
	}
	Xsqlite3_free(tls, (*TunixFile)(unsafe.Pointer(pFile)).FpPreallocatedUnused)
	*(*[128]byte)(unsafe.Pointer(pFile)) = [128]byte{}
	return SQLITE_OK
}

func _dotlockClose(tls *libc.TLS, id uintptr) (r int32) {
	var pFile uintptr
	pFile = id
	_dotlockUnlock(tls, id, NO_LOCK)
	Xsqlite3_free(tls, (*TunixFile)(unsafe.Pointer(pFile)).FlockingContext)
	return _closeUnixFile(tls, id)
}

func _fcntlSizeHint(tls *libc.TLS, pFile uintptr, nByte Ti64) (r int32) {
	bp := tls.Alloc(144)
	defer tls.Free(144)
	var iWrite, nSize Ti64
	var nBlk, nWrite, rc int32
	var _ Tstat
	if (*TunixFile)(unsafe.Pointer(pFile)).FszChunk > 0 {
		if (*(*func(*libc.TLS, int32, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(5)].FpCurrent})))(tls, (*TunixFile)(unsafe.Pointer(pFile)).Fh, bp) != 0 {
			return int32(1802)
		}
		nSize = (nByte + int64((*TunixFile)(unsafe.Pointer(pFile)).FszChunk) - 1) / int64((*TunixFile)(unsafe.Pointer(pFile)).FszChunk) * int64((*TunixFile)(unsafe.Pointer(pFile)).FszChunk)
		if nSize > (*(*Tstat)(unsafe.Pointer(bp))).Fst_size {
			nBlk = (*(*Tstat)(unsafe.Pointer(bp))).Fst_blksize
			nWrite = 0
			iWrite = (*(*Tstat)(unsafe.Pointer(bp))).Fst_size/int64(nBlk)*int64(nBlk) + int64(nBlk) - 1
			for {
				if !(iWrite < nSize+int64(nBlk)-1) {
					break
				}
				if iWrite >= nSize {
					iWrite = nSize - 1
				}
				nWrite = _seekAndWrite(tls, pFile, iWrite, __ccgo_ts+1730, int32(1))
				if nWrite != 1 {
					return int32(778)
				}
				goto _1
			_1:
				;
				iWrite = iWrite + int64(nBlk)
			}
		}
	}
	if (*TunixFile)(unsafe.Pointer(pFile)).FmmapSizeMax > 0 && nByte > (*TunixFile)(unsafe.Pointer(pFile)).FmmapSize {
		if (*TunixFile)(unsafe.Pointer(pFile)).FszChunk <= 0 {
			if _robust_ftruncate(tls, (*TunixFile)(unsafe.Pointer(pFile)).Fh, nByte) != 0 {
				_storeLastErrno(tls, pFile, *(*int32)(unsafe.Pointer(libc.X__error(tls))))
				return _unixLogErrorAtLine(tls, int32(1546), __ccgo_ts+3590, (*TunixFile)(unsafe.Pointer(pFile)).FzPath, int32(44903))
			}
		}
		rc = _unixMapfile(tls, pFile, nByte)
		return rc
	}
	return SQLITE_OK
}

func _findBtree(tls *libc.TLS, pErrorDb uintptr, pDb uintptr, zDb uintptr) (r uintptr) {
	bp := tls.Alloc(464)
	defer tls.Free(464)
	var i, rc int32
	var _ TParse
	i = _sqlite3FindDbName(tls, pDb, zDb)
	if i == 1 {
		rc = 0
		_sqlite3ParseObjectInit(tls, bp, pDb)
		if _sqlite3OpenTempDatabase(tls, unsafe.Pointer(bp)) != 0 {
			_sqlite3ErrorWithMsg(tls, pErrorDb, (*(*TParse)(unsafe.Pointer(bp))).Frc, __ccgo_ts+3958, libc.VaList(bp+448, (*(*TParse)(unsafe.Pointer(bp))).FzErrMsg))
			rc = int32(SQLITE_ERROR)
		}
		_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(pErrorDb), (*(*TParse)(unsafe.Pointer(bp))).FzErrMsg)
		_sqlite3ParseObjectReset(tls, unsafe.Pointer(bp))
		if rc != 0 {
			return uintptr(0)
		}
	}
	if i < 0 {
		_sqlite3ErrorWithMsg(tls, pErrorDb, int32(SQLITE_ERROR), __ccgo_ts+5531, libc.VaList(bp+448, zDb))
		return uintptr(0)
	}
	return (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(pDb)).FaDb + uintptr(i)*32))).FpBt
}

func _findCreateFileMode(tls *libc.TLS, zPath uintptr, flags int32, pMode unsafe.Pointer, pUid unsafe.Pointer, pGid unsafe.Pointer) (r int32) {
	bp := tls.Alloc(528)
	defer tls.Free(528)
	var nDb, rc int32
	var z uintptr
	var _ [513]int8
	rc = SQLITE_OK
	*(*Tmode_t)(pMode) = uint16(0)
	*(*Tuid_t)(pUid) = uint32(0)
	*(*Tgid_t)(pGid) = uint32(0)
	if flags&int32(526336) != 0 {
		nDb = _sqlite3Strlen30(tls, zPath) - 1
		for nDb > 0 && int32(*(*int8)(unsafe.Pointer(zPath + uintptr(nDb)))) != 46 {
			if int32(*(*int8)(unsafe.Pointer(zPath + uintptr(nDb)))) == 45 {
				libc.X__builtin___memcpy_chk(tls, bp, zPath, uint64(nDb), ^t__predefined_size_t(0))
				(*(*[513]int8)(unsafe.Pointer(bp)))[nDb] = int8('\000')
				rc = _getFileMode(tls, bp, pMode, pUid, pGid)
				break
			}
			nDb = nDb - 1
		}
	} else {
		if flags&8 != 0 {
			*(*Tmode_t)(pMode) = uint16(0600)
		} else {
			if flags&64 != 0 {
				z = Xsqlite3_uri_parameter(tls, zPath, __ccgo_ts+4107)
				if z != 0 {
					rc = _getFileMode(tls, z, pMode, pUid, pGid)
				}
			}
		}
	}
	return rc
}

func _flockLock(tls *libc.TLS, id uintptr, eFileLock int32) (r int32) {
	var pFile uintptr
	var rc, tErrno int32
	rc = SQLITE_OK
	pFile = id
	if int32((*TunixFile)(unsafe.Pointer(pFile)).FeFileLock) > NO_LOCK {
		(*TunixFile)(unsafe.Pointer(pFile)).FeFileLock = uint8(eFileLock)
		return SQLITE_OK
	}
	if _robust_flock(tls, (*TunixFile)(unsafe.Pointer(pFile)).Fh, int32(6)) != 0 {
		tErrno = *(*int32)(unsafe.Pointer(libc.X__error(tls)))
		rc = _sqliteErrorFromPosixError(tls, tErrno, int32(3850))
		if rc != SQLITE_OK && rc != 5 {
			_storeLastErrno(tls, pFile, tErrno)
		}
	} else {
		(*TunixFile)(unsafe.Pointer(pFile)).FeFileLock = uint8(eFileLock)
	}
	return rc
}

func _flockUnlock(tls *libc.TLS, id uintptr, eFileLock int32) (r int32) {
	var pFile uintptr
	pFile = id
	if int32((*TunixFile)(unsafe.Pointer(pFile)).FeFileLock) == eFileLock {
		return SQLITE_OK
	}
	if eFileLock == 1 {
		(*TunixFile)(unsafe.Pointer(pFile)).FeFileLock = uint8(eFileLock)
		return SQLITE_OK
	}
	if _robust_flock(tls, (*TunixFile)(unsafe.Pointer(pFile)).Fh, int32(LOCK_UN)) != 0 {
		return int32(2058)
	} else {
		(*TunixFile)(unsafe.Pointer(pFile)).FeFileLock = uint8(NO_LOCK)
		return SQLITE_OK
	}
	return r
}

func _freePage2(tls *libc.TLS, pBt uintptr, pMemPage uintptr, iPage TPgno) (r int32) {
	var iTrunk TPgno
	var nFree, nLeaf Tu32
	var pPage, pPage1, pTrunk uintptr
	var rc, v1, v3 int32
	var v2, v4 bool
	pTrunk = uintptr(0)
	iTrunk = uint32(0)
	pPage1 = (*TBtShared)(unsafe.Pointer(pBt)).FpPage1
	if iPage < 2 || iPage > (*TBtShared)(unsafe.Pointer(pBt)).FnPage {
		return _sqlite3CorruptError(tls, int32(80027))
	}
	if pMemPage != 0 {
		pPage = pMemPage
		_sqlite3PagerRef(tls, (*TMemPage)(unsafe.Pointer(pPage)).FpDbPage)
	} else {
		pPage = _btreePageLookup(tls, pBt, iPage)
	}
	rc = _sqlite3PagerWrite(tls, (*TMemPage)(unsafe.Pointer(pPage1)).FpDbPage)
	if rc != 0 {
		goto freepage_out
	}
	nFree = _sqlite3Get4byte(tls, unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage1)).FaData+36))
	_sqlite3Put4byte(tls, unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage1)).FaData+36), nFree+1)
	if int32((*TBtShared)(unsafe.Pointer(pBt)).FbtsFlags)&4 != 0 {
		if v2 = !(pPage != 0); v2 {
			v1 = _btreeGetPage(tls, pBt, iPage, unsafe.Pointer(&pPage), 0)
			rc = v1
		}
		if v4 = v2 && v1 != 0; !v4 {
			v3 = _sqlite3PagerWrite(tls, (*TMemPage)(unsafe.Pointer(pPage)).FpDbPage)
			rc = v3
		}
		if v4 || v3 != 0 {
			goto freepage_out
		}
		libc.X__builtin___memset_chk(tls, (*TMemPage)(unsafe.Pointer(pPage)).FaData, 0, uint64((*TBtShared)(unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FpBt)).FpageSize), ^t__predefined_size_t(0))
	}
	if (*TBtShared)(unsafe.Pointer(pBt)).FautoVacuum != 0 {
		_ptrmapPut(tls, pBt, iPage, uint8(PTRMAP_FREEPAGE), uint32(0), unsafe.Pointer(&rc))
		if rc != 0 {
			goto freepage_out
		}
	}
	if nFree != 0 {
		iTrunk = _sqlite3Get4byte(tls, unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage1)).FaData+32))
		if iTrunk > _btreePagecount(tls, pBt) {
			rc = _sqlite3CorruptError(tls, int32(80074))
			goto freepage_out
		}
		rc = _btreeGetPage(tls, pBt, iTrunk, unsafe.Pointer(&pTrunk), 0)
		if rc != SQLITE_OK {
			goto freepage_out
		}
		nLeaf = _sqlite3Get4byte(tls, unsafe.Pointer((*TMemPage)(unsafe.Pointer(pTrunk)).FaData+4))
		if nLeaf > (*TBtShared)(unsafe.Pointer(pBt)).FusableSize/4-2 {
			rc = _sqlite3CorruptError(tls, int32(80085))
			goto freepage_out
		}
		if nLeaf < (*TBtShared)(unsafe.Pointer(pBt)).FusableSize/4-8 {
			rc = _sqlite3PagerWrite(tls, (*TMemPage)(unsafe.Pointer(pTrunk)).FpDbPage)
			if rc == SQLITE_OK {
				_sqlite3Put4byte(tls, unsafe.Pointer((*TMemPage)(unsafe.Pointer(pTrunk)).FaData+4), nLeaf+1)
				_sqlite3Put4byte(tls, unsafe.Pointer((*TMemPage)(unsafe.Pointer(pTrunk)).FaData+uintptr(uint32(8)+nLeaf*4)), iPage)
				if pPage != 0 && int32((*TBtShared)(unsafe.Pointer(pBt)).FbtsFlags)&4 == 0 {
					_sqlite3PagerDontWrite(tls, (*TMemPage)(unsafe.Pointer(pPage)).FpDbPage)
				}
				rc = _btreeSetHasContent(tls, pBt, iPage)
			}
			goto freepage_out
		}
	}
	if v2 = pPage == 0; v2 {
		v1 = _btreeGetPage(tls, pBt, iPage, unsafe.Pointer(&pPage), 0)
		rc = v1
	}
	if v2 && SQLITE_OK != v1 {
		goto freepage_out
	}
	rc = _sqlite3PagerWrite(tls, (*TMemPage)(unsafe.Pointer(pPage)).FpDbPage)
	if rc != SQLITE_OK {
		goto freepage_out
	}
	_sqlite3Put4byte(tls, unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FaData), iTrunk)
	_sqlite3Put4byte(tls, unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FaData+4), uint32(0))
	_sqlite3Put4byte(tls, unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage1)).FaData+32), iPage)
	goto freepage_out
freepage_out:
	;
	if pPage != 0 {
		(*TMemPage)(unsafe.Pointer(pPage)).FisInit = uint8(0)
	}
	_releasePage(tls, pPage)
	_releasePage(tls, pTrunk)
	return rc
}

func _full_fsync(tls *libc.TLS, fd int32, fullSync int32, dataOnly int32) (r int32) {
	var rc int32
	_ = dataOnly
	if fullSync != 0 {
		bp := tls.Alloc(16)
		defer tls.Free(16)
		rc = (*(*func(*libc.TLS, int32, int32, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(7)].FpCurrent})))(tls, fd, int32(F_FULLFSYNC), libc.VaList(bp+8, 0))
	} else {
		rc = int32(1)
	}
	if rc != 0 {
		rc = libc.Xfsync(tls, fd)
	}
	if libc.Bool(OS_VXWORKS != 0) && rc != -int32(1) {
		rc = 0
	}
	return rc
}

func _getFileMode(tls *libc.TLS, zFile uintptr, pMode unsafe.Pointer, pUid unsafe.Pointer, pGid unsafe.Pointer) (r int32) {
	bp := tls.Alloc(144)
	defer tls.Free(144)
	var rc int32
	var _ Tstat
	rc = SQLITE_OK
	if 0 == (*(*func(*libc.TLS, uintptr, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(4)].FpCurrent})))(tls, zFile, bp) {
		*(*Tmode_t)(pMode) = uint16(int32((*(*Tstat)(unsafe.Pointer(bp))).Fst_mode) & 511)
		*(*Tuid_t)(pUid) = (*(*Tstat)(unsafe.Pointer(bp))).Fst_uid
		*(*Tgid_t)(pGid) = (*(*Tstat)(unsafe.Pointer(bp))).Fst_gid
	} else {
		rc = int32(1802)
	}
	return rc
}

func _lockBtree(tls *libc.TLS, pBt uintptr) (r int32) {
	var isOpen, rc, v4 int32
	var nPage, nPageFile, pageSize, usableSize Tu32
	var pPage1, page1, v1 uintptr
	nPageFile = uint32(0)
	rc = _sqlite3PagerSharedLock(tls, (*TBtShared)(unsafe.Pointer(pBt)).FpPager)
	if rc != SQLITE_OK {
		return rc
	}
	rc = _btreeGetPage(tls, pBt, uint32(1), unsafe.Pointer(&pPage1), 0)
	if rc != SQLITE_OK {
		return rc
	}
	nPage = _sqlite3Get4byte(tls, unsafe.Pointer(uintptr(28)+(*TMemPage)(unsafe.Pointer(pPage1)).FaData))
	_sqlite3PagerPagecount(tls, (*TBtShared)(unsafe.Pointer(pBt)).FpPager, unsafe.Pointer(&nPageFile))
	if nPage == 0 || libc.Xmemcmp(tls, uintptr(24)+(*TMemPage)(unsafe.Pointer(pPage1)).FaData, uintptr(92)+(*TMemPage)(unsafe.Pointer(pPage1)).FaData, uint64(4)) != 0 {
		nPage = nPageFile
	}
	if (*Tsqlite3)(unsafe.Pointer((*TBtShared)(unsafe.Pointer(pBt)).Fdb)).Fflags&33554432 != 0 {
		nPage = uint32(0)
	}
	if nPage > 0 {
		page1 = (*TMemPage)(unsafe.Pointer(pPage1)).FaData
		rc = int32(SQLITE_NOTADB)
		if libc.Xmemcmp(tls, page1, uintptr(unsafe.Pointer(&_zMagicHeader)), uint64(16)) != 0 {
			goto page1_init_failed
		}
		if int32(*(*Tu8)(unsafe.Pointer(page1 + 18))) > 2 {
			v1 = pBt + 40
			*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) | int32(1))
		}
		if int32(*(*Tu8)(unsafe.Pointer(page1 + 19))) > 2 {
			goto page1_init_failed
		}
		if int32(*(*Tu8)(unsafe.Pointer(page1 + 19))) == 2 && int32((*TBtShared)(unsafe.Pointer(pBt)).FbtsFlags)&32 == 0 {
			isOpen = 0
			rc = _sqlite3PagerOpenWal(tls, (*TBtShared)(unsafe.Pointer(pBt)).FpPager, unsafe.Pointer(&isOpen))
			if rc != SQLITE_OK {
				goto page1_init_failed
			} else {
				if isOpen == 0 {
					_releasePageOne(tls, pPage1)
					return SQLITE_OK
				}
			}
			rc = int32(SQLITE_NOTADB)
		} else {
		}
		if libc.Xmemcmp(tls, page1+21, __ccgo_ts+4710, uint64(3)) != 0 {
			goto page1_init_failed
		}
		pageSize = uint32(int32(*(*Tu8)(unsafe.Pointer(page1 + 16)))<<8 | int32(*(*Tu8)(unsafe.Pointer(page1 + 17)))<<16)
		if (pageSize-1)&pageSize != 0 || pageSize > 65536 || pageSize <= 256 {
			goto page1_init_failed
		}
		usableSize = pageSize - uint32(*(*Tu8)(unsafe.Pointer(page1 + 20)))
		if pageSize != (*TBtShared)(unsafe.Pointer(pBt)).FpageSize {
			_releasePageOne(tls, pPage1)
			(*TBtShared)(unsafe.Pointer(pBt)).FusableSize = usableSize
			(*TBtShared)(unsafe.Pointer(pBt)).FpageSize = pageSize
			v1 = pBt + 40
			*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) | int32(2))
			_freeTempSpace(tls, pBt)
			rc = _sqlite3PagerSetPagesize(tls, (*TBtShared)(unsafe.Pointer(pBt)).FpPager, unsafe.Pointer(pBt+52), int32(pageSize-usableSize))
			return rc
		}
		if nPage > nPageFile {
			if _sqlite3WritableSchema(tls, (*TBtShared)(unsafe.Pointer(pBt)).Fdb) == 0 {
				rc = _sqlite3CorruptError(tls, int32(76583))
				goto page1_init_failed
			} else {
				nPage = nPageFile
			}
		}
		if usableSize < 480 {
			goto page1_init_failed
		}
		v1 = pBt + 40
		*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) | int32(2))
		(*TBtShared)(unsafe.Pointer(pBt)).FpageSize = pageSize
		(*TBtShared)(unsafe.Pointer(pBt)).FusableSize = usableSize
		if _sqlite3Get4byte(tls, unsafe.Pointer(page1+uintptr(52))) != 0 {
			v4 = int32(1)
		} else {
			v4 = 0
		}
		(*TBtShared)(unsafe.Pointer(pBt)).FautoVacuum = uint8(v4)
		if _sqlite3Get4byte(tls, unsafe.Pointer(page1+uintptr(64))) != 0 {
			v4 = int32(1)
		} else {
			v4 = 0
		}
		(*TBtShared)(unsafe.Pointer(pBt)).FincrVacuum = uint8(v4)
	}
	(*TBtShared)(unsafe.Pointer(pBt)).FmaxLocal = uint16(((*TBtShared)(unsafe.Pointer(pBt)).FusableSize-uint32(12))*uint32(64)/uint32(255) - uint32(23))
	(*TBtShared)(unsafe.Pointer(pBt)).FminLocal = uint16(((*TBtShared)(unsafe.Pointer(pBt)).FusableSize-uint32(12))*uint32(32)/uint32(255) - uint32(23))
	(*TBtShared)(unsafe.Pointer(pBt)).FmaxLeaf = uint16((*TBtShared)(unsafe.Pointer(pBt)).FusableSize - uint32(35))
	(*TBtShared)(unsafe.Pointer(pBt)).FminLeaf = uint16(((*TBtShared)(unsafe.Pointer(pBt)).FusableSize-uint32(12))*uint32(32)/uint32(255) - uint32(23))
	if int32((*TBtShared)(unsafe.Pointer(pBt)).FmaxLocal) > 127 {
		(*TBtShared)(unsafe.Pointer(pBt)).Fmax1bytePayload = uint8(127)
	} else {
		(*TBtShared)(unsafe.Pointer(pBt)).Fmax1bytePayload = uint8((*TBtShared)(unsafe.Pointer(pBt)).FmaxLocal)
	}
	(*TBtShared)(unsafe.Pointer(pBt)).FpPage1 = pPage1
	(*TBtShared)(unsafe.Pointer(pBt)).FnPage = nPage
	return SQLITE_OK
	goto page1_init_failed
page1_init_failed:
	;
	_releasePageOne(tls, pPage1)
	(*TBtShared)(unsafe.Pointer(pBt)).FpPage1 = uintptr(0)
	return rc
}

func _memdbFileControl(tls *libc.TLS, pFile uintptr, op int32, pArg uintptr) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var iLimit Tsqlite3_int64
	var p uintptr
	var rc int32
	p = (*TMemFile)(unsafe.Pointer(pFile)).FpStore
	rc = int32(SQLITE_NOTFOUND)
	_memdbEnter(tls, p)
	if op == 12 {
		*(*uintptr)(unsafe.Pointer(pArg)) = Xsqlite3_mprintf(tls, __ccgo_ts+4480, libc.VaList(bp+8, (*TMemStore)(unsafe.Pointer(p)).FaData, (*TMemStore)(unsafe.Pointer(p)).Fsz))
		rc = SQLITE_OK
	}
	if op == 36 {
		iLimit = *(*Tsqlite3_int64)(unsafe.Pointer(pArg))
		if iLimit < (*TMemStore)(unsafe.Pointer(p)).Fsz {
			if iLimit < 0 {
				iLimit = (*TMemStore)(unsafe.Pointer(p)).FszMax
			} else {
				iLimit = (*TMemStore)(unsafe.Pointer(p)).Fsz
			}
		}
		(*TMemStore)(unsafe.Pointer(p)).FszMax = iLimit
		*(*Tsqlite3_int64)(unsafe.Pointer(pArg)) = iLimit
		rc = SQLITE_OK
	}
	_memdbLeave(tls, p)
	return rc
}

func _memdbRead(tls *libc.TLS, pFile uintptr, zBuf uintptr, iAmt int32, iOfst Tsqlite_int64) (r int32) {
	var p uintptr
	p = (*TMemFile)(unsafe.Pointer(pFile)).FpStore
	_memdbEnter(tls, p)
	if iOfst+int64(iAmt) > (*TMemStore)(unsafe.Pointer(p)).Fsz {
		libc.X__builtin___memset_chk(tls, zBuf, 0, uint64(iAmt), ^t__predefined_size_t(0))
		if iOfst < (*TMemStore)(unsafe.Pointer(p)).Fsz {
			libc.X__builtin___memcpy_chk(tls, zBuf, (*TMemStore)(unsafe.Pointer(p)).FaData+uintptr(iOfst), uint64((*TMemStore)(unsafe.Pointer(p)).Fsz-iOfst), ^t__predefined_size_t(0))
		}
		_memdbLeave(tls, p)
		return int32(522)
	}
	libc.X__builtin___memcpy_chk(tls, zBuf, (*TMemStore)(unsafe.Pointer(p)).FaData+uintptr(iOfst), uint64(iAmt), ^t__predefined_size_t(0))
	_memdbLeave(tls, p)
	return SQLITE_OK
}

func _memdbWrite(tls *libc.TLS, pFile uintptr, z uintptr, iAmt int32, iOfst Tsqlite_int64) (r int32) {
	var p uintptr
	var rc, v1 int32
	var v2 bool
	p = (*TMemFile)(unsafe.Pointer(pFile)).FpStore
	_memdbEnter(tls, p)
	if (*TMemStore)(unsafe.Pointer(p)).FmFlags&4 != 0 {
		_memdbLeave(tls, p)
		return int32(778)
	}
	if iOfst+int64(iAmt) > (*TMemStore)(unsafe.Pointer(p)).Fsz {
		if v2 = iOfst+int64(iAmt) > (*TMemStore)(unsafe.Pointer(p)).FszAlloc; v2 {
			v1 = _memdbEnlarge(tls, p, iOfst+int64(iAmt))
			rc = v1
		}
		if v2 && v1 != SQLITE_OK {
			_memdbLeave(tls, p)
			return rc
		}
		if iOfst > (*TMemStore)(unsafe.Pointer(p)).Fsz {
			libc.X__builtin___memset_chk(tls, (*TMemStore)(unsafe.Pointer(p)).FaData+uintptr((*TMemStore)(unsafe.Pointer(p)).Fsz), 0, uint64(iOfst-(*TMemStore)(unsafe.Pointer(p)).Fsz), ^t__predefined_size_t(0))
		}
		(*TMemStore)(unsafe.Pointer(p)).Fsz = iOfst + int64(iAmt)
	}
	libc.X__builtin___memcpy_chk(tls, (*TMemStore)(unsafe.Pointer(p)).FaData+uintptr(iOfst), z, uint64(iAmt), ^t__predefined_size_t(0))
	_memdbLeave(tls, p)
	return SQLITE_OK
}

func _nth_valueStepFunc(tls *libc.TLS, pCtx uintptr, nArg int32, apArg uintptr) {
	var fVal float64
	var iVal Ti64
	var p uintptr
	p = Xsqlite3_aggregate_context(tls, pCtx, int32(16))
	if p != 0 {
		switch Xsqlite3_value_numeric_type(tls, *(*uintptr)(unsafe.Pointer(apArg + 1*8))) {
		case int32(SQLITE_INTEGER):
			iVal = Xsqlite3_value_int64(tls, *(*uintptr)(unsafe.Pointer(apArg + 1*8)))
		case int32(SQLITE_FLOAT):
			fVal = Xsqlite3_value_double(tls, *(*uintptr)(unsafe.Pointer(apArg + 1*8)))
			if float64(_sqlite3RealToI64(tls, fVal)) != fVal {
				goto error_out
			}
			iVal = int64(fVal)
		default:
			goto error_out
		}
		if iVal <= 0 {
			goto error_out
		}
		(*TNthValueCtx)(unsafe.Pointer(p)).FnStep = (*TNthValueCtx)(unsafe.Pointer(p)).FnStep + 1
		if iVal == (*TNthValueCtx)(unsafe.Pointer(p)).FnStep {
			(*TNthValueCtx)(unsafe.Pointer(p)).FpValue = Xsqlite3_value_dup(tls, *(*uintptr)(unsafe.Pointer(apArg)))
			if !((*TNthValueCtx)(unsafe.Pointer(p)).FpValue != 0) {
				Xsqlite3_result_error_nomem(tls, pCtx)
			}
		}
	}
	_ = nArg
	return
	goto error_out
error_out:
	;
	Xsqlite3_result_error(tls, pCtx, __ccgo_ts+24712, -int32(1))
}

func _openDirectory(tls *libc.TLS, zFilename uintptr, pFd uintptr) (r int32) {
	bp := tls.Alloc(544)
	defer tls.Free(544)
	var fd, ii int32
	var _ [513]int8
	fd = -int32(1)
	Xsqlite3_snprintf(tls, int32(MAX_PATHNAME), bp, __ccgo_ts+3958, libc.VaList(bp+528, zFilename))
	ii = int32(libc.Xstrlen(tls, bp))
	for {
		if !(ii > 0 && int32((*(*[513]int8)(unsafe.Pointer(bp)))[ii]) != 47) {
			break
		}
		goto _1
	_1:
		;
		ii = ii - 1
	}
	if ii > 0 {
		(*(*[513]int8)(unsafe.Pointer(bp)))[ii] = int8('\000')
	} else {
		if int32((*(*[513]int8)(unsafe.Pointer(bp)))[0]) != 47 {
			(*(*[513]int8)(unsafe.Pointer(bp)))[0] = int8('.')
		}
		(*(*[513]int8)(unsafe.Pointer(bp)))[int32(1)] = 0
	}
	fd = _robust_open(tls, bp, int32(0), uint16(0))
	if fd >= 0 {
	}
	*(*int32)(unsafe.Pointer(pFd)) = fd
	if fd >= 0 {
		return SQLITE_OK
	}
	return _unixLogErrorAtLine(tls, _sqlite3CantopenError(tls, int32(44696)), __ccgo_ts+3671, bp, int32(44696))
}

func _pager_incr_changecounter(tls *libc.TLS, pPager uintptr, isDirectMode int32) (r int32) {
	var pCopy, zBuf uintptr
	var rc int32
	var _ uintptr
	rc = SQLITE_OK
	_ = isDirectMode
	if !((*TPager)(unsafe.Pointer(pPager)).FchangeCountDone != 0) && (*TPager)(unsafe.Pointer(pPager)).FdbSize > 0 {
		bp := tls.Alloc(16)
		defer tls.Free(16)
		rc = _sqlite3PagerGet(tls, pPager, uint32(1), bp, 0)
		if libc.Bool(!(int32(0) != 0)) && rc == SQLITE_OK {
			rc = _sqlite3PagerWrite(tls, *(*uintptr)(unsafe.Pointer(bp)))
		}
		if rc == SQLITE_OK {
			_pager_write_changecounter(tls, *(*uintptr)(unsafe.Pointer(bp)))
			if DIRECT_MODE != 0 {
				zBuf = (*TPgHdr)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp)))).FpData
				if rc == SQLITE_OK {
					rc = _sqlite3OsWrite(tls, (*TPager)(unsafe.Pointer(pPager)).Ffd, zBuf, int32((*TPager)(unsafe.Pointer(pPager)).FpageSize), 0)
					*(*Tu32)(unsafe.Pointer(pPager + 248 + 2*4)) = *(*Tu32)(unsafe.Pointer(pPager + 248 + 2*4)) + 1
				}
				if rc == SQLITE_OK {
					pCopy = zBuf + 24
					libc.X__builtin___memcpy_chk(tls, pPager+136, pCopy, uint64(16), ^t__predefined_size_t(0))
					(*TPager)(unsafe.Pointer(pPager)).FchangeCountDone = uint8(1)
				}
			} else {
				(*TPager)(unsafe.Pointer(pPager)).FchangeCountDone = uint8(1)
			}
		}
		_sqlite3PagerUnref(tls, *(*uintptr)(unsafe.Pointer(bp)))
	}
	return rc
}

func _proxyCheckReservedLock(tls *libc.TLS, id uintptr, pResOut uintptr) (r int32) {
	var pCtx, pFile, proxy uintptr
	var rc int32
	pFile = id
	rc = _proxyTakeConch(tls, pFile)
	if rc == SQLITE_OK {
		pCtx = (*TunixFile)(unsafe.Pointer(pFile)).FlockingContext
		if (*TproxyLockingContext)(unsafe.Pointer(pCtx)).FconchHeld > 0 {
			proxy = (*TproxyLockingContext)(unsafe.Pointer(pCtx)).FlockProxy
			return (*(*func(*libc.TLS, uintptr, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_io_methods)(unsafe.Pointer((*TunixFile)(unsafe.Pointer(proxy)).FpMethod)).FxCheckReservedLock})))(tls, proxy, pResOut)
		} else {
			pResOut = uintptr(0)
		}
	}
	return rc
}

func _proxyCreateConchPathname(tls *libc.TLS, dbPath uintptr, pConchPath uintptr) (r int32) {
	var conchPath, v1 uintptr
	var i, len1 int32
	len1 = int32(libc.Xstrlen(tls, dbPath))
	v1 = Xsqlite3_malloc64(tls, uint64(len1+8))
	conchPath = v1
	*(*uintptr)(unsafe.Pointer(pConchPath)) = v1
	if conchPath == 0 {
		return int32(SQLITE_NOMEM)
	}
	libc.X__builtin___memcpy_chk(tls, conchPath, dbPath, uint64(len1+1), ^t__predefined_size_t(0))
	i = len1 - 1
	for {
		if !(i >= 0) {
			break
		}
		if int32(*(*int8)(unsafe.Pointer(conchPath + uintptr(i)))) == 47 {
			i = i + 1
			break
		}
		goto _2
	_2:
		;
		i = i - 1
	}
	*(*int8)(unsafe.Pointer(conchPath + uintptr(i))) = int8('.')
	for i < len1 {
		*(*int8)(unsafe.Pointer(conchPath + uintptr(i+1))) = *(*int8)(unsafe.Pointer(dbPath + uintptr(i)))
		i = i + 1
	}
	libc.X__builtin___memcpy_chk(tls, conchPath+uintptr(i+1), __ccgo_ts+4364, uint64(7), ^t__predefined_size_t(0))
	return SQLITE_OK
}

func _proxyCreateLockPath(tls *libc.TLS, lockPath uintptr) (r int32) {
	bp := tls.Alloc(1024)
	defer tls.Free(1024)
	var err, i, len1, start int32
	var _ [1024]int8
	start = 0
	len1 = int32(libc.Xstrlen(tls, lockPath))
	(*(*[1024]int8)(unsafe.Pointer(bp)))[0] = *(*int8)(unsafe.Pointer(lockPath))
	i = int32(1)
	for {
		if !(i < len1) {
			break
		}
		if int32(*(*int8)(unsafe.Pointer(lockPath + uintptr(i)))) == 47 && i-start > 0 {
			if i-start > 2 || i-start == 1 && int32((*(*[1024]int8)(unsafe.Pointer(bp)))[start]) != 46 && int32((*(*[1024]int8)(unsafe.Pointer(bp)))[start]) != 47 || i-start == 2 && int32((*(*[1024]int8)(unsafe.Pointer(bp)))[start]) != 46 && int32((*(*[1024]int8)(unsafe.Pointer(bp)))[start+1]) != 46 {
				(*(*[1024]int8)(unsafe.Pointer(bp)))[i] = int8('\000')
				if (*(*func(*libc.TLS, uintptr, Tmode_t) int32)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(18)].FpCurrent})))(tls, bp, uint16(SQLITE_DEFAULT_PROXYDIR_PERMISSIONS)) != 0 {
					err = *(*int32)(unsafe.Pointer(libc.X__error(tls)))
					if err != 17 {
						return err
					}
				}
			}
			start = i + 1
		}
		(*(*[1024]int8)(unsafe.Pointer(bp)))[i] = *(*int8)(unsafe.Pointer(lockPath + uintptr(i)))
		goto _1
	_1:
		;
		i = i + 1
	}
	return 0
}

func _proxyCreateUnixFile(tls *libc.TLS, path uintptr, ppFile uintptr, islockfile int32) (r int32) {
	bp := tls.Alloc(176)
	defer tls.Free(176)
	var fd, openFlags, rc, terrno int32
	var pNew, pUnused uintptr
	var _ Tsqlite3_vfs
	fd = -int32(1)
	rc = SQLITE_OK
	openFlags = int32(770)
	terrno = 0
	pUnused = uintptr(0)
	pUnused = _findReusableFd(tls, path, openFlags)
	if pUnused != 0 {
		fd = (*TUnixUnusedFd)(unsafe.Pointer(pUnused)).Ffd
	} else {
		pUnused = Xsqlite3_malloc64(tls, uint64(16))
		if !(pUnused != 0) {
			return int32(SQLITE_NOMEM)
		}
	}
	if fd < 0 {
		fd = _robust_open(tls, path, openFlags, uint16(0))
		terrno = *(*int32)(unsafe.Pointer(libc.X__error(tls)))
		if fd < 0 && *(*int32)(unsafe.Pointer(libc.X__error(tls))) == 2 && islockfile != 0 {
			if _proxyCreateLockPath(tls, path) == SQLITE_OK {
				fd = _robust_open(tls, path, openFlags, uint16(0))
			}
		}
	}
	if fd < 0 {
		openFlags = int32(256)
		fd = _robust_open(tls, path, openFlags, uint16(0))
		terrno = *(*int32)(unsafe.Pointer(libc.X__error(tls)))
	}
	if fd < 0 {
		if islockfile != 0 {
			return int32(SQLITE_BUSY)
		}
		switch terrno {
		case int32(EACCES):
			return int32(SQLITE_PERM)
		case int32(EIO):
			return int32(3850)
		default:
			return _sqlite3CantopenError(tls, int32(48372))
		}
	}
	pNew = Xsqlite3_malloc64(tls, uint64(128))
	if pNew == uintptr(0) {
		rc = int32(SQLITE_NOMEM)
		goto end_create_proxy
	}
	*(*[128]byte)(unsafe.Pointer(pNew)) = [128]byte{}
	(*TunixFile)(unsafe.Pointer(pNew)).FopenFlags = openFlags
	*(*[168]byte)(unsafe.Pointer(bp)) = [168]byte{}
	(*(*Tsqlite3_vfs)(unsafe.Pointer(bp))).FpAppData = uintptr(unsafe.Pointer(&_autolockIoFinder))
	(*(*Tsqlite3_vfs)(unsafe.Pointer(bp))).FzName = __ccgo_ts + 4194
	(*TUnixUnusedFd)(unsafe.Pointer(pUnused)).Ffd = fd
	(*TUnixUnusedFd)(unsafe.Pointer(pUnused)).Fflags = openFlags
	(*TunixFile)(unsafe.Pointer(pNew)).FpPreallocatedUnused = pUnused
	rc = _fillInUnixFile(tls, bp, fd, pNew, path, 0)
	if rc == SQLITE_OK {
		*(*uintptr)(unsafe.Pointer(ppFile)) = pNew
		return SQLITE_OK
	}
	goto end_create_proxy
end_create_proxy:
	;
	_robust_close(tls, pNew, fd, int32(48396))
	Xsqlite3_free(tls, pNew)
	Xsqlite3_free(tls, pUnused)
	return rc
}

func _proxyFileControl(tls *libc.TLS, id uintptr, op int32, pArg uintptr) (r int32) {
	var isProxyStyle, rc int32
	var pCtx, pCtx1, pFile, pFile1, proxyPath uintptr
	switch op {
	case int32(SQLITE_FCNTL_GET_LOCKPROXYFILE):
		pFile = id
		if (*TunixFile)(unsafe.Pointer(pFile)).FpMethod == uintptr(unsafe.Pointer(&_proxyIoMethods)) {
			pCtx = (*TunixFile)(unsafe.Pointer(pFile)).FlockingContext
			_proxyTakeConch(tls, pFile)
			if (*TproxyLockingContext)(unsafe.Pointer(pCtx)).FlockProxyPath != 0 {
				*(*uintptr)(unsafe.Pointer(pArg)) = (*TproxyLockingContext)(unsafe.Pointer(pCtx)).FlockProxyPath
			} else {
				*(*uintptr)(unsafe.Pointer(pArg)) = __ccgo_ts + 4377
			}
		} else {
			*(*uintptr)(unsafe.Pointer(pArg)) = uintptr(0)
		}
		return SQLITE_OK
	case int32(SQLITE_FCNTL_SET_LOCKPROXYFILE):
		pFile1 = id
		rc = SQLITE_OK
		isProxyStyle = libc.BoolInt32((*TunixFile)(unsafe.Pointer(pFile1)).FpMethod == uintptr(unsafe.Pointer(&_proxyIoMethods)))
		if pArg == uintptr(0) || pArg == 0 {
			if isProxyStyle != 0 {
				rc = int32(SQLITE_ERROR)
			} else {
				rc = SQLITE_OK
			}
		} else {
			proxyPath = pArg
			if isProxyStyle != 0 {
				pCtx1 = (*TunixFile)(unsafe.Pointer(pFile1)).FlockingContext
				if !(libc.Xstrcmp(tls, pArg, __ccgo_ts+4153) != 0) || (*TproxyLockingContext)(unsafe.Pointer(pCtx1)).FlockProxyPath != 0 && !(libc.Xstrncmp(tls, (*TproxyLockingContext)(unsafe.Pointer(pCtx1)).FlockProxyPath, proxyPath, uint64(PATH_MAX)) != 0) {
					rc = SQLITE_OK
				} else {
					rc = _switchLockProxyPath(tls, pFile1, proxyPath)
				}
			} else {
				rc = _proxyTransformUnixFile(tls, pFile1, proxyPath)
			}
		}
		return rc
	default:
	}
	return int32(SQLITE_ERROR)
}

func _proxyGetDbPathForUnixFile(tls *libc.TLS, pFile uintptr, dbPath uintptr) (r int32) {
	var len1 int32
	if (*TunixFile)(unsafe.Pointer(pFile)).FpMethod == uintptr(unsafe.Pointer(&_afpIoMethods)) {
		libc.Xstrlcpy(tls, dbPath, (*TafpLockingContext)(unsafe.Pointer((*TunixFile)(unsafe.Pointer(pFile)).FlockingContext)).FdbPath, uint64(PATH_MAX))
	} else {
		if (*TunixFile)(unsafe.Pointer(pFile)).FpMethod == uintptr(unsafe.Pointer(&_dotlockIoMethods)) {
			len1 = int32(libc.Xstrlen(tls, (*TunixFile)(unsafe.Pointer(pFile)).FlockingContext) - libc.Xstrlen(tls, __ccgo_ts+4371))
			libc.X__builtin___memcpy_chk(tls, dbPath, (*TunixFile)(unsafe.Pointer(pFile)).FlockingContext, uint64(len1+1), ^t__predefined_size_t(0))
		} else {
			libc.Xstrlcpy(tls, dbPath, (*TunixFile)(unsafe.Pointer(pFile)).FlockingContext, uint64(PATH_MAX))
		}
	}
	return SQLITE_OK
}

func _proxyGetHostID(tls *libc.TLS, pHostID uintptr, pError unsafe.Pointer) (r int32) {
	*(*[16]byte)(unsafe.Pointer(pHostID)) = [16]byte{}
	_ = pError
	return SQLITE_OK
}

func _proxyGetLockPath(tls *libc.TLS, dbPath uintptr, lPath uintptr, maxLen Tsize_t) (r int32) {
	var c int8
	var dbLen, i, len1, v2 int32
	if !(libc.Xconfstr(tls, int32(_CS_DARWIN_USER_TEMP_DIR), lPath, maxLen) != 0) {
		return int32(3850)
	}
	len1 = int32(libc.Xstrlcat(tls, lPath, __ccgo_ts+4179, maxLen))
	if int32(*(*int8)(unsafe.Pointer(lPath + uintptr(len1-1)))) != 47 {
		len1 = int32(libc.Xstrlcat(tls, lPath, __ccgo_ts+4192, maxLen))
	}
	dbLen = int32(libc.Xstrlen(tls, dbPath))
	i = 0
	for {
		if !(i < dbLen && i+len1+7 < int32(maxLen)) {
			break
		}
		c = *(*int8)(unsafe.Pointer(dbPath + uintptr(i)))
		if int32(c) == 47 {
			v2 = int32('_')
		} else {
			v2 = int32(c)
		}
		*(*int8)(unsafe.Pointer(lPath + uintptr(i+len1))) = int8(v2)
		goto _1
	_1:
		;
		i = i + 1
	}
	*(*int8)(unsafe.Pointer(lPath + uintptr(i+len1))) = int8('\000')
	libc.Xstrlcat(tls, lPath, __ccgo_ts+4153, maxLen)
	return SQLITE_OK
}

func _proxyLock(tls *libc.TLS, id uintptr, eFileLock int32) (r int32) {
	var pCtx, pFile, proxy uintptr
	var rc int32
	pFile = id
	rc = _proxyTakeConch(tls, pFile)
	if rc == SQLITE_OK {
		pCtx = (*TunixFile)(unsafe.Pointer(pFile)).FlockingContext
		if (*TproxyLockingContext)(unsafe.Pointer(pCtx)).FconchHeld > 0 {
			proxy = (*TproxyLockingContext)(unsafe.Pointer(pCtx)).FlockProxy
			rc = (*(*func(*libc.TLS, uintptr, int32) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_io_methods)(unsafe.Pointer((*TunixFile)(unsafe.Pointer(proxy)).FpMethod)).FxLock})))(tls, proxy, eFileLock)
			(*TunixFile)(unsafe.Pointer(pFile)).FeFileLock = (*TunixFile)(unsafe.Pointer(proxy)).FeFileLock
		} else {
		}
	}
	return rc
}

func _proxyTakeConch(tls *libc.TLS, pFile uintptr) (r int32) {
	bp := tls.Alloc(3280)
	defer tls.Free(3280)
	var afpCtx, conchFile, pCtx, path, tempLockPath, v4 uintptr
	var cmode Tmode_t
	var createConch, err, fd, forceNewLockPath, hostIdMatch, pError, rc, readLen, tryOldLockPath, writeSize int32
	var pathLen Tsize_t
	var _ Tstat
	var _ [1024]int8
	var _ Tuuid_t
	var _ [1041]int8
	var _ [1041]int8
	pCtx = (*TunixFile)(unsafe.Pointer(pFile)).FlockingContext
	if (*TproxyLockingContext)(unsafe.Pointer(pCtx)).FconchHeld != 0 {
		return SQLITE_OK
	} else {
		conchFile = (*TproxyLockingContext)(unsafe.Pointer(pCtx)).FconchFile
		pError = 0
		tempLockPath = uintptr(0)
		rc = SQLITE_OK
		createConch = 0
		hostIdMatch = 0
		readLen = 0
		tryOldLockPath = 0
		forceNewLockPath = 0
		rc = _proxyGetHostID(tls, bp, unsafe.Pointer(&pError))
		if rc&255 == 10 {
			_storeLastErrno(tls, pFile, pError)
			goto end_takeconch
		}
		rc = _proxyConchLock(tls, pFile, bp, int32(SHARED_LOCK))
		if rc != SQLITE_OK {
			goto end_takeconch
		}
		readLen = _seekAndRead(tls, conchFile, 0, bp+16, int32(1041))
		if readLen < 0 {
			_storeLastErrno(tls, pFile, (*TunixFile)(unsafe.Pointer(conchFile)).FlastErrno)
			rc = int32(266)
			goto end_takeconch
		} else {
			if readLen <= int32(17) || int32((*(*[1041]int8)(unsafe.Pointer(bp + 16)))[0]) != int32(2) {
				createConch = int32(1)
			}
		}
	_3:
		;
		if !(createConch != 0) && !(forceNewLockPath != 0) {
			hostIdMatch = libc.BoolInt32(!(libc.Xmemcmp(tls, bp+16+1, bp, uint64(PROXY_HOSTIDLEN)) != 0))
			if !((*TproxyLockingContext)(unsafe.Pointer(pCtx)).FlockProxyPath != 0) {
				if hostIdMatch != 0 {
					pathLen = uint64(readLen - int32(17))
					if pathLen >= 1024 {
						pathLen = uint64(1023)
					}
					libc.X__builtin___memcpy_chk(tls, bp+1057, bp+16+uintptr(17), pathLen, ^t__predefined_size_t(0))
					(*(*[1024]int8)(unsafe.Pointer(bp + 1057)))[pathLen] = 0
					tempLockPath = bp + 1057
					tryOldLockPath = int32(1)
					goto end_takeconch
				}
			} else {
				if hostIdMatch != 0 && !(libc.Xstrncmp(tls, (*TproxyLockingContext)(unsafe.Pointer(pCtx)).FlockProxyPath, bp+16+uintptr(17), uint64(readLen-int32(17))) != 0) {
					goto end_takeconch
				}
			}
		}
		if (*TunixFile)(unsafe.Pointer(conchFile)).FopenFlags&2 == 0 {
			rc = int32(SQLITE_BUSY)
			goto end_takeconch
		}
		if !((*TproxyLockingContext)(unsafe.Pointer(pCtx)).FlockProxyPath != 0) {
			_proxyGetLockPath(tls, (*TproxyLockingContext)(unsafe.Pointer(pCtx)).FdbPath, bp+1057, uint64(PATH_MAX))
			tempLockPath = bp + 1057
		}
		libc.Xfutimes(tls, (*TunixFile)(unsafe.Pointer(conchFile)).Fh, uintptr(0))
		if hostIdMatch != 0 && !(createConch != 0) {
			if (*TunixFile)(unsafe.Pointer(conchFile)).FpInode != 0 && (*TunixInodeInfo)(unsafe.Pointer((*TunixFile)(unsafe.Pointer(conchFile)).FpInode)).FnShared > 1 {
				rc = int32(SQLITE_BUSY)
			} else {
				rc = _proxyConchLock(tls, pFile, bp, int32(EXCLUSIVE_LOCK))
			}
		} else {
			rc = _proxyConchLock(tls, pFile, bp, int32(EXCLUSIVE_LOCK))
		}
		if rc == SQLITE_OK {
			writeSize = 0
			(*(*[1041]int8)(unsafe.Pointer(bp + 2081)))[0] = int8(2)
			libc.X__builtin___memcpy_chk(tls, bp+2081+1, bp, uint64(PROXY_HOSTIDLEN), ^t__predefined_size_t(0))
			if (*TproxyLockingContext)(unsafe.Pointer(pCtx)).FlockProxyPath != uintptr(0) {
				libc.Xstrlcpy(tls, bp+2081+uintptr(17), (*TproxyLockingContext)(unsafe.Pointer(pCtx)).FlockProxyPath, uint64(PATH_MAX))
			} else {
				libc.Xstrlcpy(tls, bp+2081+uintptr(17), tempLockPath, uint64(PATH_MAX))
			}
			writeSize = int32(uint64(17) + libc.Xstrlen(tls, bp+2081+uintptr(17)))
			_robust_ftruncate(tls, (*TunixFile)(unsafe.Pointer(conchFile)).Fh, int64(writeSize))
			rc = _unixWrite(tls, conchFile, bp+2081, writeSize, 0)
			_full_fsync(tls, (*TunixFile)(unsafe.Pointer(conchFile)).Fh, 0, 0)
			if rc == SQLITE_OK && createConch != 0 {
				err = (*(*func(*libc.TLS, int32, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(5)].FpCurrent})))(tls, (*TunixFile)(unsafe.Pointer(pFile)).Fh, bp+3128)
				if err == 0 {
					cmode = uint16(int32((*(*Tstat)(unsafe.Pointer(bp + 3128))).Fst_mode) & int32(438))
					(*(*func(*libc.TLS, int32, Tmode_t) int32)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(14)].FpCurrent})))(tls, (*TunixFile)(unsafe.Pointer(conchFile)).Fh, cmode)
				}
			}
		}
		(*(*func(*libc.TLS, uintptr, int32) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_io_methods)(unsafe.Pointer((*TunixFile)(unsafe.Pointer(conchFile)).FpMethod)).FxUnlock})))(tls, conchFile, int32(SHARED_LOCK))
		goto end_takeconch
	end_takeconch:
		;
		if rc == SQLITE_OK && (*TunixFile)(unsafe.Pointer(pFile)).FopenFlags != 0 {
			if (*TunixFile)(unsafe.Pointer(pFile)).Fh >= 0 {
				_robust_close(tls, pFile, (*TunixFile)(unsafe.Pointer(pFile)).Fh, int32(48760))
			}
			(*TunixFile)(unsafe.Pointer(pFile)).Fh = -int32(1)
			fd = _robust_open(tls, (*TproxyLockingContext)(unsafe.Pointer(pCtx)).FdbPath, (*TunixFile)(unsafe.Pointer(pFile)).FopenFlags, uint16(0))
			if fd >= 0 {
				(*TunixFile)(unsafe.Pointer(pFile)).Fh = fd
			} else {
				rc = _sqlite3CantopenError(tls, int32(48768))
			}
		}
		if rc == SQLITE_OK && !((*TproxyLockingContext)(unsafe.Pointer(pCtx)).FlockProxy != 0) {
			if tempLockPath != 0 {
				v4 = tempLockPath
			} else {
				v4 = (*TproxyLockingContext)(unsafe.Pointer(pCtx)).FlockProxyPath
			}
			path = v4
			rc = _proxyCreateUnixFile(tls, path, pCtx+16, int32(1))
			if rc != SQLITE_OK && rc != 7 && tryOldLockPath != 0 {
				forceNewLockPath = int32(1)
				tryOldLockPath = 0
				goto _2
			}
		}
		if rc == SQLITE_OK {
			if tempLockPath != 0 {
				(*TproxyLockingContext)(unsafe.Pointer(pCtx)).FlockProxyPath = _sqlite3DbStrDup(tls, uintptr(0), tempLockPath)
				if !((*TproxyLockingContext)(unsafe.Pointer(pCtx)).FlockProxyPath != 0) {
					rc = int32(SQLITE_NOMEM)
				}
			}
		}
		if rc == SQLITE_OK {
			(*TproxyLockingContext)(unsafe.Pointer(pCtx)).FconchHeld = int32(1)
			if (*TunixFile)(unsafe.Pointer((*TproxyLockingContext)(unsafe.Pointer(pCtx)).FlockProxy)).FpMethod == uintptr(unsafe.Pointer(&_afpIoMethods)) {
				afpCtx = (*TunixFile)(unsafe.Pointer((*TproxyLockingContext)(unsafe.Pointer(pCtx)).FlockProxy)).FlockingContext
				(*TafpLockingContext)(unsafe.Pointer(afpCtx)).FdbPath = (*TproxyLockingContext)(unsafe.Pointer(pCtx)).FlockProxyPath
			}
		} else {
			(*(*func(*libc.TLS, uintptr, int32) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_io_methods)(unsafe.Pointer((*TunixFile)(unsafe.Pointer(conchFile)).FpMethod)).FxUnlock})))(tls, conchFile, NO_LOCK)
		}
		return rc
		goto _2
	_2:
		;
		if int32(1) != 0 {
			goto _3
		}
		goto _1
	_1:
	}
	return r
}

func _proxyUnlock(tls *libc.TLS, id uintptr, eFileLock int32) (r int32) {
	var pCtx, pFile, proxy uintptr
	var rc int32
	pFile = id
	rc = _proxyTakeConch(tls, pFile)
	if rc == SQLITE_OK {
		pCtx = (*TunixFile)(unsafe.Pointer(pFile)).FlockingContext
		if (*TproxyLockingContext)(unsafe.Pointer(pCtx)).FconchHeld > 0 {
			proxy = (*TproxyLockingContext)(unsafe.Pointer(pCtx)).FlockProxy
			rc = (*(*func(*libc.TLS, uintptr, int32) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_io_methods)(unsafe.Pointer((*TunixFile)(unsafe.Pointer(proxy)).FpMethod)).FxUnlock})))(tls, proxy, eFileLock)
			(*TunixFile)(unsafe.Pointer(pFile)).FeFileLock = (*TunixFile)(unsafe.Pointer(proxy)).FeFileLock
		} else {
		}
	}
	return rc
}

func _rbuVfsFileControl(tls *libc.TLS, pFile uintptr, op int32, pArg uintptr) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var p, pRbu, pRbu1, pRbuVfs, xControl, zIn, zOut uintptr
	var rc int32
	var _ uintptr
	p = pFile
	xControl = (*Tsqlite3_io_methods)(unsafe.Pointer((*Tsqlite3_file)(unsafe.Pointer((*Trbu_file)(unsafe.Pointer(p)).FpReal)).FpMethods)).FxFileControl
	if op == 26 {
		pRbu = pArg
		rc = (*(*func(*libc.TLS, uintptr, int32, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{xControl})))(tls, (*Trbu_file)(unsafe.Pointer(p)).FpReal, op, pArg)
		if rc == 12 {
			*(*uintptr)(unsafe.Pointer(bp)) = uintptr(0)
			rc = (*(*func(*libc.TLS, uintptr, int32, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{xControl})))(tls, (*Trbu_file)(unsafe.Pointer(p)).FpReal, int32(SQLITE_FCNTL_ZIPVFS), bp)
			if rc == SQLITE_OK {
				rc = int32(SQLITE_ERROR)
				(*Tsqlite3rbu)(unsafe.Pointer(pRbu)).FzErrmsg = Xsqlite3_mprintf(tls, __ccgo_ts+35299, 0)
			} else {
				if rc == 12 {
					(*Tsqlite3rbu)(unsafe.Pointer(pRbu)).FpTargetFd = p
					(*Trbu_file)(unsafe.Pointer(p)).FpRbu = pRbu
					_rbuMainlistAdd(tls, p)
					if (*Trbu_file)(unsafe.Pointer(p)).FpWalFd != 0 {
						(*Trbu_file)(unsafe.Pointer((*Trbu_file)(unsafe.Pointer(p)).FpWalFd)).FpRbu = pRbu
					}
					rc = SQLITE_OK
				}
			}
		}
		return rc
	} else {
		if op == 5149216 {
			pRbu1 = pArg
			(*Tsqlite3rbu)(unsafe.Pointer(pRbu1)).FnRbu = (*Tsqlite3rbu)(unsafe.Pointer(pRbu1)).FnRbu + 1
			(*Tsqlite3rbu)(unsafe.Pointer(pRbu1)).FpRbuFd = p
			(*Trbu_file)(unsafe.Pointer(p)).FbNolock = uint8(1)
		}
	}
	rc = (*(*func(*libc.TLS, uintptr, int32, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{xControl})))(tls, (*Trbu_file)(unsafe.Pointer(p)).FpReal, op, pArg)
	if rc == SQLITE_OK && op == 12 {
		pRbuVfs = (*Trbu_file)(unsafe.Pointer(p)).FpRbuVfs
		zIn = *(*uintptr)(unsafe.Pointer(pArg))
		zOut = Xsqlite3_mprintf(tls, __ccgo_ts+35322, libc.VaList(bp+16, (*Trbu_vfs)(unsafe.Pointer(pRbuVfs)).Fbase.FzName, zIn))
		*(*uintptr)(unsafe.Pointer(pArg)) = zOut
		if zOut == 0 {
			rc = int32(SQLITE_NOMEM)
		}
	}
	return rc
}

func _robust_flock(tls *libc.TLS, fd int32, op int32) (r int32) {
	var rc int32
	for cond := true; cond; cond = rc < 0 && *(*int32)(unsafe.Pointer(libc.X__error(tls))) == 4 {
		rc = libc.Xflock(tls, fd, op)
	}
	return rc
}

func _robust_open(tls *libc.TLS, z uintptr, f int32, m Tmode_t) (r int32) {
	bp := tls.Alloc(176)
	defer tls.Free(176)
	var fd, v1 int32
	var m2 Tmode_t
	var _ Tstat
	if m != 0 {
		v1 = int32(m)
	} else {
		v1 = int32(SQLITE_DEFAULT_FILE_PERMISSIONS)
	}
	m2 = uint16(v1)
	for int32(1) != 0 {
		fd = (*(*func(*libc.TLS, uintptr, int32, int32) int32)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[0].FpCurrent})))(tls, z, f|16777216, int32(m2))
		if fd < 0 {
			if *(*int32)(unsafe.Pointer(libc.X__error(tls))) == 4 {
				continue
			}
			break
		}
		if fd >= 3 {
			break
		}
		if f&int32(2560) == int32(2560) {
			(*(*func(*libc.TLS, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(16)].FpCurrent})))(tls, z)
		}
		(*(*func(*libc.TLS, int32) int32)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(1)].FpCurrent})))(tls, fd)
		Xsqlite3_log(tls, int32(SQLITE_WARNING), __ccgo_ts+3764, libc.VaList(bp+152, z, fd))
		fd = -int32(1)
		if (*(*func(*libc.TLS, uintptr, int32, int32) int32)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[0].FpCurrent})))(tls, __ccgo_ts+3807, O_RDONLY, int32(m)) < 0 {
			break
		}
	}
	if fd >= 0 {
		if int32(m) != 0 {
			if (*(*func(*libc.TLS, int32, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(5)].FpCurrent})))(tls, fd, bp) == 0 && (*(*Tstat)(unsafe.Pointer(bp))).Fst_size == 0 && int32((*(*Tstat)(unsafe.Pointer(bp))).Fst_mode)&511 != int32(m) {
				(*(*func(*libc.TLS, int32, Tmode_t) int32)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(14)].FpCurrent})))(tls, fd, m)
			}
		}
	}
	return fd
}

func _seekAndRead(tls *libc.TLS, id uintptr, offset Tsqlite3_int64, pBuf uintptr, cnt int32) (r int32) {
	var got, prior int32
	prior = 0
	for cond := true; cond; cond = got > 0 {
		got = int32((*(*func(*libc.TLS, int32, uintptr, Tsize_t, Toff_t) Tssize_t)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(9)].FpCurrent})))(tls, (*TunixFile)(unsafe.Pointer(id)).Fh, pBuf, uint64(cnt), offset))
		if got == cnt {
			break
		}
		if got < 0 {
			if *(*int32)(unsafe.Pointer(libc.X__error(tls))) == 4 {
				got = int32(1)
				continue
			}
			prior = 0
			_storeLastErrno(tls, id, *(*int32)(unsafe.Pointer(libc.X__error(tls))))
			break
		} else {
			if got > 0 {
				cnt = cnt - got
				offset = offset + int64(got)
				prior = prior + got
				pBuf = uintptr(got) + pBuf
			}
		}
	}
	return got + prior
}

func _seekAndWriteFd(tls *libc.TLS, fd int32, iOff Ti64, pBuf uintptr, nBuf int32, piErrno unsafe.Pointer) (r int32) {
	var rc int32
	rc = 0
	nBuf = nBuf & 131071
	for cond := true; cond; cond = rc < 0 && *(*int32)(unsafe.Pointer(libc.X__error(tls))) == 4 {
		rc = int32((*(*func(*libc.TLS, int32, uintptr, Tsize_t, Toff_t) Tssize_t)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(12)].FpCurrent})))(tls, fd, pBuf, uint64(nBuf), iOff))
	}
	if rc < 0 {
		*(*int32)(piErrno) = *(*int32)(unsafe.Pointer(libc.X__error(tls)))
	}
	return rc
}

func _sqlite3BeginTransaction(tls *libc.TLS, pParse uintptr, type1 int32) {
	var db, pBt, v uintptr
	var eTxnType, i int32
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	if _sqlite3AuthCheck(tls, pParse, int32(SQLITE_TRANSACTION), __ccgo_ts+16536, uintptr(0), uintptr(0)) != 0 {
		return
	}
	v = _sqlite3GetVdbe(tls, pParse)
	if !(v != 0) {
		return
	}
	if type1 != 7 {
		i = 0
		for {
			if !(i < (*Tsqlite3)(unsafe.Pointer(db)).FnDb) {
				break
			}
			pBt = (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(i)*32))).FpBt
			if pBt != 0 && _sqlite3BtreeIsReadonly(tls, pBt) != 0 {
				eTxnType = 0
			} else {
				if type1 == 9 {
					eTxnType = int32(2)
				} else {
					eTxnType = int32(1)
				}
			}
			_sqlite3VdbeAddOp2(tls, v, int32(OP_Transaction), i, eTxnType)
			_sqlite3VdbeUsesBtree(tls, v, i)
			goto _1
		_1:
			;
			i = i + 1
		}
	}
	_sqlite3VdbeAddOp0(tls, v, int32(OP_AutoCommit))
}

func _sqlite3BtreeCopyFile(tls *libc.TLS, pTo uintptr, pFrom uintptr) (r int32) {
	bp := tls.Alloc(96)
	defer tls.Free(96)
	var pFd, v1 uintptr
	var rc int32
	var _ Tsqlite3_backup
	var _ Ti64
	_sqlite3BtreeEnter(tls, pTo)
	_sqlite3BtreeEnter(tls, pFrom)
	pFd = _sqlite3PagerFile(tls, _sqlite3BtreePager(tls, pTo))
	if (*Tsqlite3_file)(unsafe.Pointer(pFd)).FpMethods != 0 {
		*(*Ti64)(unsafe.Pointer(bp + 80)) = int64(_sqlite3BtreeGetPageSize(tls, pFrom)) * int64(_sqlite3BtreeLastPage(tls, pFrom))
		rc = _sqlite3OsFileControl(tls, pFd, int32(SQLITE_FCNTL_OVERWRITE), bp+80)
		if rc == 12 {
			rc = SQLITE_OK
		}
		if rc != 0 {
			goto copy_finished
		}
	}
	*(*[80]byte)(unsafe.Pointer(bp)) = [80]byte{}
	(*(*Tsqlite3_backup)(unsafe.Pointer(bp))).FpSrcDb = (*TBtree)(unsafe.Pointer(pFrom)).Fdb
	(*(*Tsqlite3_backup)(unsafe.Pointer(bp))).FpSrc = pFrom
	(*(*Tsqlite3_backup)(unsafe.Pointer(bp))).FpDest = pTo
	(*(*Tsqlite3_backup)(unsafe.Pointer(bp))).FiNext = uint32(1)
	Xsqlite3_backup_step(tls, bp, int32(0x7FFFFFFF))
	rc = Xsqlite3_backup_finish(tls, bp)
	if rc == SQLITE_OK {
		v1 = (*TBtree)(unsafe.Pointer(pTo)).FpBt + 40
		*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) & int32(-3))
	} else {
		_sqlite3PagerClearCache(tls, _sqlite3BtreePager(tls, (*(*Tsqlite3_backup)(unsafe.Pointer(bp))).FpDest))
	}
	goto copy_finished
copy_finished:
	;
	_sqlite3BtreeLeave(tls, pFrom)
	_sqlite3BtreeLeave(tls, pTo)
	return rc
}

func _sqlite3CantopenError(tls *libc.TLS, lineno int32) (r int32) {
	return _sqlite3ReportError(tls, int32(SQLITE_CANTOPEN), lineno, __ccgo_ts+26856)
}

func _sqlite3Close(tls *libc.TLS, db uintptr, forceZombie int32) (r int32) {
	var p uintptr
	if !(db != 0) {
		return SQLITE_OK
	}
	if !(_sqlite3SafetyCheckSickOrOk(tls, db) != 0) {
		return _sqlite3MisuseError(tls, int32(190064))
	}
	Xsqlite3_mutex_enter(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	if int32((*Tsqlite3)(unsafe.Pointer(db)).FmTrace)&8 != 0 {
		(*(*func(*libc.TLS, Tu32, uintptr, uintptr, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{*(*uintptr)(unsafe.Pointer(&(*Tsqlite3)(unsafe.Pointer(db)).Ftrace))})))(tls, uint32(SQLITE_TRACE_CLOSE), (*Tsqlite3)(unsafe.Pointer(db)).FpTraceArg, db, uintptr(0))
	}
	_disconnectAllVtab(tls, db)
	_sqlite3VtabRollback(tls, db)
	if !(forceZombie != 0) && _connectionIsBusy(tls, db) != 0 {
		_sqlite3ErrorWithMsg(tls, db, int32(SQLITE_BUSY), __ccgo_ts+25824, 0)
		Xsqlite3_mutex_leave(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
		return int32(SQLITE_BUSY)
	}
	for (*Tsqlite3)(unsafe.Pointer(db)).FpDbData != 0 {
		p = (*Tsqlite3)(unsafe.Pointer(db)).FpDbData
		(*Tsqlite3)(unsafe.Pointer(db)).FpDbData = (*TDbClientData)(unsafe.Pointer(p)).FpNext
		if (*TDbClientData)(unsafe.Pointer(p)).FxDestructor != 0 {
			(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TDbClientData)(unsafe.Pointer(p)).FxDestructor})))(tls, (*TDbClientData)(unsafe.Pointer(p)).FpData)
		}
		Xsqlite3_free(tls, p)
	}
	(*Tsqlite3)(unsafe.Pointer(db)).FeOpenState = uint8(SQLITE_STATE_ZOMBIE)
	_sqlite3LeaveMutexAndCloseZombie(tls, db)
	return SQLITE_OK
}

func _sqlite3CorruptError(tls *libc.TLS, lineno int32) (r int32) {
	return _sqlite3ReportError(tls, int32(SQLITE_CORRUPT), lineno, __ccgo_ts+26829)
}

func _sqlite3DecOrHexToI64(tls *libc.TLS, z uintptr, pOut uintptr) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var i, k, n int32
	var _ Tu64
	if int32(*(*int8)(unsafe.Pointer(z))) == 48 && (int32(*(*int8)(unsafe.Pointer(z + 1))) == 120 || int32(*(*int8)(unsafe.Pointer(z + 1))) == 88) {
		*(*Tu64)(unsafe.Pointer(bp)) = uint64(0)
		i = int32(2)
		for {
			if !(int32(*(*int8)(unsafe.Pointer(z + uintptr(i)))) == 48) {
				break
			}
			goto _1
		_1:
			;
			i = i + 1
		}
		k = i
		for {
			if !(int32(_sqlite3CtypeMap[uint8(*(*int8)(unsafe.Pointer(z + uintptr(k))))])&8 != 0) {
				break
			}
			*(*Tu64)(unsafe.Pointer(bp)) = *(*Tu64)(unsafe.Pointer(bp))*16 + uint64(_sqlite3HexToInt(tls, int32(*(*int8)(unsafe.Pointer(z + uintptr(k))))))
			goto _2
		_2:
			;
			k = k + 1
		}
		libc.X__builtin___memcpy_chk(tls, pOut, bp, uint64(8), ^t__predefined_size_t(0))
		if k-i > 16 {
			return int32(2)
		}
		if int32(*(*int8)(unsafe.Pointer(z + uintptr(k)))) != 0 {
			return int32(1)
		}
		return 0
	} else {
		n = int32(uint64(1073741823) & libc.Xstrspn(tls, z, __ccgo_ts+1856))
		if *(*int8)(unsafe.Pointer(z + uintptr(n))) != 0 {
			n = n + 1
		}
		return _sqlite3Atoi64(tls, z, unsafe.Pointer(pOut), n, uint8(SQLITE_UTF8))
	}
	return r
}

func _sqlite3EndTransaction(tls *libc.TLS, pParse uintptr, eType int32) {
	var isRollback int32
	var v, v1 uintptr
	isRollback = libc.BoolInt32(eType == 12)
	if isRollback != 0 {
		v1 = __ccgo_ts + 16542
	} else {
		v1 = __ccgo_ts + 16551
	}
	if _sqlite3AuthCheck(tls, pParse, int32(SQLITE_TRANSACTION), v1, uintptr(0), uintptr(0)) != 0 {
		return
	}
	v = _sqlite3GetVdbe(tls, pParse)
	if v != 0 {
		_sqlite3VdbeAddOp2(tls, v, int32(OP_AutoCommit), int32(1), isRollback)
	}
}

func _sqlite3FindDbName(tls *libc.TLS, db uintptr, zName uintptr) (r int32) {
	var i int32
	var pDb uintptr
	i = -int32(1)
	if zName != 0 {
		i = (*Tsqlite3)(unsafe.Pointer(db)).FnDb - 1
		pDb = (*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(i)*32
		for {
			if !(i >= 0) {
				break
			}
			if 0 == Xsqlite3_stricmp(tls, (*TDb)(unsafe.Pointer(pDb)).FzDbSName, zName) {
				break
			}
			if i == 0 && 0 == Xsqlite3_stricmp(tls, __ccgo_ts+7210, zName) {
				break
			}
			goto _1
		_1:
			;
			i = i - 1
			pDb -= 32
		}
	}
	return i
}

func _sqlite3MisuseError(tls *libc.TLS, lineno int32) (r int32) {
	return _sqlite3ReportError(tls, int32(SQLITE_MISUSE), lineno, __ccgo_ts+26849)
}

func _sqlite3OsRandomness(tls *libc.TLS, pVfs uintptr, nByte int32, zBufOut uintptr) (r int32) {
	if _sqlite3Config.FiPrngSeed != 0 {
		libc.X__builtin___memset_chk(tls, zBufOut, 0, uint64(nByte), ^t__predefined_size_t(0))
		if nByte > int32(4) {
			nByte = int32(4)
		}
		libc.X__builtin___memcpy_chk(tls, zBufOut, uintptr(unsafe.Pointer(&_sqlite3Config))+432, uint64(nByte), ^t__predefined_size_t(0))
		return SQLITE_OK
	} else {
		return (*(*func(*libc.TLS, uintptr, int32, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_vfs)(unsafe.Pointer(pVfs)).FxRandomness})))(tls, pVfs, nByte, zBufOut)
	}
	return r
}

func _sqlite3PagerCheckpoint(tls *libc.TLS, pPager uintptr, db uintptr, eMode int32, pnLog uintptr, pnCkpt uintptr) (r int32) {
	var rc int32
	var v1 uintptr
	rc = SQLITE_OK
	if (*TPager)(unsafe.Pointer(pPager)).FpWal == 0 && int32((*TPager)(unsafe.Pointer(pPager)).FjournalMode) == 5 {
		_sqlite3_exec__ccgo_gp(tls, db, __ccgo_ts+4620, uintptr(0), uintptr(0), nil)
	}
	if (*TPager)(unsafe.Pointer(pPager)).FpWal != 0 {
		if eMode <= SQLITE_CHECKPOINT_PASSIVE {
			v1 = uintptr(0)
		} else {
			v1 = (*TPager)(unsafe.Pointer(pPager)).FxBusyHandler
		}
		rc = _sqlite3WalCheckpoint(tls, (*TPager)(unsafe.Pointer(pPager)).FpWal, db, eMode, v1, (*TPager)(unsafe.Pointer(pPager)).FpBusyHandlerArg, int32((*TPager)(unsafe.Pointer(pPager)).FwalSyncFlags), int32((*TPager)(unsafe.Pointer(pPager)).FpageSize), (*TPager)(unsafe.Pointer(pPager)).FpTmpSpace, pnLog, pnCkpt)
	}
	return rc
}

func _sqlite3PagerSharedLock(tls *libc.TLS, pPager uintptr) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var bHotJournal, f, rc int32
	var pVfs uintptr
	var _ int32
	var _ [16]int8
	var _ int32
	rc = SQLITE_OK
	if !((*TPager)(unsafe.Pointer(pPager)).FpWal != uintptr(0)) && int32((*TPager)(unsafe.Pointer(pPager)).FeState) == PAGER_OPEN {
		bHotJournal = int32(1)
		rc = _pager_wait_on_lock(tls, pPager, int32(SHARED_LOCK))
		if rc != SQLITE_OK {
			goto failed
		}
		if int32((*TPager)(unsafe.Pointer(pPager)).FeLock) <= 1 {
			rc = _hasHotJournal(tls, pPager, unsafe.Pointer(&bHotJournal))
		}
		if rc != SQLITE_OK {
			goto failed
		}
		if bHotJournal != 0 {
			if (*TPager)(unsafe.Pointer(pPager)).FreadOnly != 0 {
				rc = int32(776)
				goto failed
			}
			rc = _pagerLockDb(tls, pPager, int32(EXCLUSIVE_LOCK))
			if rc != SQLITE_OK {
				goto failed
			}
			if !((*Tsqlite3_file)(unsafe.Pointer((*TPager)(unsafe.Pointer(pPager)).Fjfd)).FpMethods != uintptr(0)) && int32((*TPager)(unsafe.Pointer(pPager)).FjournalMode) != 2 {
				pVfs = (*TPager)(unsafe.Pointer(pPager)).FpVfs
				rc = _sqlite3OsAccess(tls, pVfs, (*TPager)(unsafe.Pointer(pPager)).FzJournal, SQLITE_ACCESS_EXISTS, bp)
				if rc == SQLITE_OK && *(*int32)(unsafe.Pointer(bp)) != 0 {
					*(*int32)(unsafe.Pointer(bp + 4)) = 0
					f = int32(2050)
					rc = _sqlite3OsOpen(tls, pVfs, (*TPager)(unsafe.Pointer(pPager)).FzJournal, (*TPager)(unsafe.Pointer(pPager)).Fjfd, f, bp+4)
					if rc == SQLITE_OK && *(*int32)(unsafe.Pointer(bp + 4))&1 != 0 {
						rc = _sqlite3CantopenError(tls, int32(64513))
						_sqlite3OsClose(tls, (*TPager)(unsafe.Pointer(pPager)).Fjfd)
					}
				}
			}
			if (*Tsqlite3_file)(unsafe.Pointer((*TPager)(unsafe.Pointer(pPager)).Fjfd)).FpMethods != 0 {
				rc = _pagerSyncHotJournal(tls, pPager)
				if rc == SQLITE_OK {
					rc = _pager_playback(tls, pPager, libc.BoolInt32(!((*TPager)(unsafe.Pointer(pPager)).FtempFile != 0)))
					(*TPager)(unsafe.Pointer(pPager)).FeState = uint8(PAGER_OPEN)
				}
			} else {
				if !((*TPager)(unsafe.Pointer(pPager)).FexclusiveMode != 0) {
					_pagerUnlockDb(tls, pPager, int32(SHARED_LOCK))
				}
			}
			if rc != SQLITE_OK {
				_pager_error(tls, pPager, rc)
				goto failed
			}
		}
		if !((*TPager)(unsafe.Pointer(pPager)).FtempFile != 0) && (*TPager)(unsafe.Pointer(pPager)).FhasHeldSharedLock != 0 {
			rc = _sqlite3OsRead(tls, (*TPager)(unsafe.Pointer(pPager)).Ffd, bp+8, int32(16), int64(24))
			if rc != SQLITE_OK {
				if rc != int32(522) {
					goto failed
				}
				*(*[16]byte)(unsafe.Pointer(bp + 8)) = [16]byte{}
			}
			if libc.Xmemcmp(tls, pPager+136, bp+8, uint64(16)) != 0 {
				_pager_reset(tls, pPager)
				if (*TPager)(unsafe.Pointer(pPager)).FbUseFetch != 0 {
					_sqlite3OsUnfetch(tls, (*TPager)(unsafe.Pointer(pPager)).Ffd, 0, uintptr(0))
				}
			}
		}
		rc = _pagerOpenWalIfPresent(tls, pPager)
	}
	if (*TPager)(unsafe.Pointer(pPager)).FpWal != 0 {
		rc = _pagerBeginReadTransaction(tls, pPager)
	}
	if int32((*TPager)(unsafe.Pointer(pPager)).FtempFile) == 0 && int32((*TPager)(unsafe.Pointer(pPager)).FeState) == PAGER_OPEN && rc == SQLITE_OK {
		rc = _pagerPagecount(tls, pPager, unsafe.Pointer(pPager+32))
	}
	goto failed
failed:
	;
	if rc != SQLITE_OK {
		_pager_unlock(tls, pPager)
	} else {
		(*TPager)(unsafe.Pointer(pPager)).FeState = uint8(PAGER_READER)
		(*TPager)(unsafe.Pointer(pPager)).FhasHeldSharedLock = uint8(1)
	}
	return rc
}

func _sqlite3Prepare(tls *libc.TLS, db uintptr, zSql uintptr, nBytes int32, prepFlags Tu32, pReprepare uintptr, ppStmt unsafe.Pointer, pzTail unsafe.Pointer) (r int32) {
	bp := tls.Alloc(464)
	defer tls.Free(464)
	var i, mxLen, rc, v1 int32
	var pBt, pT, zDb, zSqlCopy uintptr
	var _ TParse
	rc = SQLITE_OK
	libc.X__builtin___memset_chk(tls, bp+uintptr(8), 0, uint64(168), ^t__predefined_size_t(0))
	libc.X__builtin___memset_chk(tls, bp+uintptr(288), 0, uint64(152), ^t__predefined_size_t(0))
	(*(*TParse)(unsafe.Pointer(bp))).FpOuterParse = (*Tsqlite3)(unsafe.Pointer(db)).FpParse
	(*Tsqlite3)(unsafe.Pointer(db)).FpParse = bp
	(*(*TParse)(unsafe.Pointer(bp))).Fdb = db
	if pReprepare != 0 {
		(*(*TParse)(unsafe.Pointer(bp))).FpReprepare = pReprepare
		(*(*TParse)(unsafe.Pointer(bp))).Fexplain = uint8(Xsqlite3_stmt_isexplain(tls, pReprepare))
	} else {
	}
	if (*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed != 0 {
		_sqlite3ErrorMsg(tls, unsafe.Pointer(bp), __ccgo_ts+1700, 0)
		v1 = int32(7)
		rc = v1
		(*Tsqlite3)(unsafe.Pointer(db)).FerrCode = v1
		goto end_prepare
	}
	if prepFlags&1 != 0 {
		(*(*TParse)(unsafe.Pointer(bp))).FdisableLookaside = (*(*TParse)(unsafe.Pointer(bp))).FdisableLookaside + 1
		(*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FbDisable = (*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FbDisable + 1
		(*Tsqlite3)(unsafe.Pointer(db)).Flookaside.Fsz = uint16(0)
	}
	(*(*TParse)(unsafe.Pointer(bp))).FprepFlags = uint8(prepFlags & 255)
	if !((*Tsqlite3)(unsafe.Pointer(db)).FnoSharedCache != 0) {
		i = 0
		for {
			if !(i < (*Tsqlite3)(unsafe.Pointer(db)).FnDb) {
				break
			}
			pBt = (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(i)*32))).FpBt
			if pBt != 0 {
				rc = _sqlite3BtreeSchemaLocked(tls, pBt)
				if rc != 0 {
					zDb = (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(i)*32))).FzDbSName
					_sqlite3ErrorWithMsg(tls, db, rc, __ccgo_ts+20741, libc.VaList(bp+448, zDb))
					goto end_prepare
				}
			}
			goto _2
		_2:
			;
			i = i + 1
		}
	}
	if (*Tsqlite3)(unsafe.Pointer(db)).FpDisconnect != 0 {
		_sqlite3VtabUnlockList(tls, db)
	}
	if nBytes >= 0 && (nBytes == 0 || int32(*(*int8)(unsafe.Pointer(zSql + uintptr(nBytes-1)))) != 0) {
		mxLen = *(*int32)(unsafe.Pointer(db + 136 + 1*4))
		if nBytes > mxLen {
			_sqlite3ErrorWithMsg(tls, db, int32(SQLITE_TOOBIG), __ccgo_ts+20771, 0)
			rc = _sqlite3ApiExit(tls, db, int32(SQLITE_TOOBIG))
			goto end_prepare
		}
		zSqlCopy = _sqlite3DbStrNDup(tls, db, zSql, uint64(nBytes))
		if zSqlCopy != 0 {
			_sqlite3RunParser(tls, bp, zSqlCopy)
			(*(*TParse)(unsafe.Pointer(bp))).FzTail = zSql + uintptr(int64((*(*TParse)(unsafe.Pointer(bp))).FzTail)-int64(zSqlCopy))
			_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), zSqlCopy)
		} else {
			(*(*TParse)(unsafe.Pointer(bp))).FzTail = zSql + uintptr(nBytes)
		}
	} else {
		_sqlite3RunParser(tls, bp, zSql)
	}
	if pzTail != nil {
		*(*uintptr)(pzTail) = (*(*TParse)(unsafe.Pointer(bp))).FzTail
	}
	if int32((*Tsqlite3)(unsafe.Pointer(db)).Finit1.Fbusy) == 0 {
		_sqlite3VdbeSetSql(tls, (*(*TParse)(unsafe.Pointer(bp))).FpVdbe, zSql, int32(int64((*(*TParse)(unsafe.Pointer(bp))).FzTail)-int64(zSql)), uint8(prepFlags))
	}
	if (*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed != 0 {
		(*(*TParse)(unsafe.Pointer(bp))).Frc = int32(SQLITE_NOMEM)
		libc.SetBitFieldPtr16Uint32(bp+40, uint32(0), 8, 0x100)
	}
	if (*(*TParse)(unsafe.Pointer(bp))).Frc != SQLITE_OK && (*(*TParse)(unsafe.Pointer(bp))).Frc != 101 {
		if int32(Tbft(*(*uint16)(unsafe.Pointer(bp + 40))&0x100>>8)) != 0 && int32((*Tsqlite3)(unsafe.Pointer(db)).Finit1.Fbusy) == 0 {
			_schemaIsValid(tls, unsafe.Pointer(bp))
		}
		if (*(*TParse)(unsafe.Pointer(bp))).FpVdbe != 0 {
			_sqlite3VdbeFinalize(tls, (*(*TParse)(unsafe.Pointer(bp))).FpVdbe)
		}
		rc = (*(*TParse)(unsafe.Pointer(bp))).Frc
		if (*(*TParse)(unsafe.Pointer(bp))).FzErrMsg != 0 {
			_sqlite3ErrorWithMsg(tls, db, rc, __ccgo_ts+3958, libc.VaList(bp+448, (*(*TParse)(unsafe.Pointer(bp))).FzErrMsg))
			_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), (*(*TParse)(unsafe.Pointer(bp))).FzErrMsg)
		} else {
			_sqlite3Error(tls, db, rc)
		}
	} else {
		*(*uintptr)(ppStmt) = (*(*TParse)(unsafe.Pointer(bp))).FpVdbe
		rc = SQLITE_OK
		_sqlite3ErrorClear(tls, db)
	}
	for (*(*TParse)(unsafe.Pointer(bp))).FpTriggerPrg != 0 {
		pT = (*(*TParse)(unsafe.Pointer(bp))).FpTriggerPrg
		(*(*TParse)(unsafe.Pointer(bp))).FpTriggerPrg = (*TTriggerPrg)(unsafe.Pointer(pT)).FpNext
		_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), pT)
	}
	goto end_prepare
end_prepare:
	;
	_sqlite3ParseObjectReset(tls, unsafe.Pointer(bp))
	return rc
}

func _sqlite3WalCheckpoint(tls *libc.TLS, pWal uintptr, db uintptr, eMode int32, __ccgo_fp_xBusy uintptr, pBusyArg uintptr, sync_flags int32, nBuf int32, zBuf uintptr, pnLog uintptr, pnCkpt uintptr) (r int32) {
	bp := tls.Alloc(96)
	defer tls.Free(96)
	var eMode2, rc, v1 int32
	var xBusy2 uintptr
	var _ TWalSehCheckpoint
	var _ int32
	*(*int32)(unsafe.Pointer(bp)) = 0
	eMode2 = eMode
	xBusy2 = __ccgo_fp_xBusy
	if (*TWal)(unsafe.Pointer(pWal)).FreadOnly != 0 {
		return int32(SQLITE_READONLY)
	}
	if xBusy2 != 0 {
	}
	if eMode != -int32(1) {
		rc = _walLockExclusive(tls, pWal, int32(WAL_CKPT_LOCK), int32(1))
		if rc == SQLITE_OK {
			(*TWal)(unsafe.Pointer(pWal)).FckptLock = uint8(1)
			if eMode != SQLITE_CHECKPOINT_PASSIVE {
				rc = _walBusyLock(tls, pWal, xBusy2, pBusyArg, WAL_WRITE_LOCK, int32(1))
				if rc == SQLITE_OK {
					(*TWal)(unsafe.Pointer(pWal)).FwriteLock = uint8(1)
				} else {
					if rc == 5 {
						eMode2 = SQLITE_CHECKPOINT_PASSIVE
						xBusy2 = uintptr(0)
						rc = SQLITE_OK
					}
				}
			}
		}
	} else {
		rc = SQLITE_OK
	}
	(*(*TWalSehCheckpoint)(unsafe.Pointer(bp + 8))).Frc = rc
	(*(*TWalSehCheckpoint)(unsafe.Pointer(bp + 8))).FpisChanged = bp
	(*(*TWalSehCheckpoint)(unsafe.Pointer(bp + 8))).FeMode2 = eMode2
	(*(*TWalSehCheckpoint)(unsafe.Pointer(bp + 8))).FxBusy2 = xBusy2
	(*(*TWalSehCheckpoint)(unsafe.Pointer(bp + 8))).FpBusyArg = pBusyArg
	(*(*TWalSehCheckpoint)(unsafe.Pointer(bp + 8))).Fdb = db
	(*(*TWalSehCheckpoint)(unsafe.Pointer(bp + 8))).Fsync_flags = sync_flags
	(*(*TWalSehCheckpoint)(unsafe.Pointer(bp + 8))).FnBuf = nBuf
	(*(*TWalSehCheckpoint)(unsafe.Pointer(bp + 8))).FzBuf = zBuf
	(*(*TWalSehCheckpoint)(unsafe.Pointer(bp + 8))).FpnLog = pnLog
	(*(*TWalSehCheckpoint)(unsafe.Pointer(bp + 8))).FpnCkpt = pnCkpt
	rc = _walSehTry(tls, pWal, __ccgo_fp(_walSehCheckpoint), bp+8, __ccgo_fp(callback_walHandleException()))
	if *(*int32)(unsafe.Pointer(bp)) != 0 {
		*(*[48]byte)(unsafe.Pointer(pWal + 72)) = [48]byte{}
	}
	_sqlite3WalEndWriteTransaction(tls, pWal)
	if (*TWal)(unsafe.Pointer(pWal)).FckptLock != 0 {
		_walUnlockExclusive(tls, pWal, int32(WAL_CKPT_LOCK), int32(1))
		(*TWal)(unsafe.Pointer(pWal)).FckptLock = uint8(0)
	}
	if rc == SQLITE_OK && eMode != eMode2 {
		v1 = int32(SQLITE_BUSY)
	} else {
		v1 = rc
	}
	return v1
}

func _statClearPage(tls *libc.TLS, p uintptr) {
	var aPg uintptr
	aPg = (*TStatPage)(unsafe.Pointer(p)).FaPg
	_statClearCells(tls, p)
	Xsqlite3_free(tls, (*TStatPage)(unsafe.Pointer(p)).FzPath)
	*(*[64]byte)(unsafe.Pointer(p)) = [64]byte{}
	(*TStatPage)(unsafe.Pointer(p)).FaPg = aPg
}

func _statGetPage(tls *libc.TLS, pBt uintptr, iPg Tu32, pPg uintptr) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var a uintptr
	var pgsz, rc int32
	var _ uintptr
	pgsz = _sqlite3BtreeGetPageSize(tls, pBt)
	*(*uintptr)(unsafe.Pointer(bp)) = uintptr(0)
	if (*TStatPage)(unsafe.Pointer(pPg)).FaPg == 0 {
		(*TStatPage)(unsafe.Pointer(pPg)).FaPg = Xsqlite3_malloc(tls, pgsz+256)
		if (*TStatPage)(unsafe.Pointer(pPg)).FaPg == 0 {
			return int32(SQLITE_NOMEM)
		}
		*(*[256]byte)(unsafe.Pointer((*TStatPage)(unsafe.Pointer(pPg)).FaPg + uintptr(pgsz))) = [256]byte{}
	}
	rc = _sqlite3PagerGet(tls, _sqlite3BtreePager(tls, pBt), iPg, bp, 0)
	if rc == SQLITE_OK {
		a = _sqlite3PagerGetData(tls, *(*uintptr)(unsafe.Pointer(bp)))
		libc.X__builtin___memcpy_chk(tls, (*TStatPage)(unsafe.Pointer(pPg)).FaPg, a, uint64(pgsz), ^t__predefined_size_t(0))
		_sqlite3PagerUnref(tls, *(*uintptr)(unsafe.Pointer(bp)))
	}
	return rc
}

func _statNext(tls *libc.TLS, pCursor uintptr) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var i, iOvfl, nPage, nPayload, nUsable, rc, v3 int32
	var iRoot Tu32
	var p, p1, pBt, pCell, pCsr, pPager, pTab, z, v1 uintptr
	pCsr = pCursor
	pTab = (*Tsqlite3_vtab_cursor)(unsafe.Pointer(pCursor)).FpVtab
	pBt = (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer((*TStatTable)(unsafe.Pointer(pTab)).Fdb)).FaDb + uintptr((*TStatCursor)(unsafe.Pointer(pCsr)).FiDb)*32))).FpBt
	pPager = _sqlite3BtreePager(tls, pBt)
	Xsqlite3_free(tls, (*TStatCursor)(unsafe.Pointer(pCsr)).FzPath)
	(*TStatCursor)(unsafe.Pointer(pCsr)).FzPath = uintptr(0)
	goto statNextRestart
statNextRestart:
	;
	if (*TStatCursor)(unsafe.Pointer(pCsr)).FiPage < 0 {
		_statResetCounts(tls, pCsr)
		rc = Xsqlite3_step(tls, (*TStatCursor)(unsafe.Pointer(pCsr)).FpStmt)
		if rc == 100 {
			iRoot = uint32(Xsqlite3_column_int64(tls, (*TStatCursor)(unsafe.Pointer(pCsr)).FpStmt, int32(1)))
			_sqlite3PagerPagecount(tls, pPager, unsafe.Pointer(&nPage))
			if nPage == 0 {
				(*TStatCursor)(unsafe.Pointer(pCsr)).FisEof = uint8(1)
				return Xsqlite3_reset(tls, (*TStatCursor)(unsafe.Pointer(pCsr)).FpStmt)
			}
			rc = _statGetPage(tls, pBt, iRoot, pCsr+24)
			(*(*TStatPage)(unsafe.Pointer(pCsr + 24))).FiPgno = iRoot
			(*(*TStatPage)(unsafe.Pointer(pCsr + 24))).FiCell = 0
			if !((*TStatCursor)(unsafe.Pointer(pCsr)).FisAgg != 0) {
				v1 = Xsqlite3_mprintf(tls, __ccgo_ts+4192, 0)
				z = v1
				(*(*TStatPage)(unsafe.Pointer(pCsr + 24))).FzPath = v1
				if z == 0 {
					rc = int32(SQLITE_NOMEM)
				}
			}
			(*TStatCursor)(unsafe.Pointer(pCsr)).FiPage = 0
			(*TStatCursor)(unsafe.Pointer(pCsr)).FnPage = int32(1)
		} else {
			(*TStatCursor)(unsafe.Pointer(pCsr)).FisEof = uint8(1)
			return Xsqlite3_reset(tls, (*TStatCursor)(unsafe.Pointer(pCsr)).FpStmt)
		}
	} else {
		p = pCsr + 24 + uintptr((*TStatCursor)(unsafe.Pointer(pCsr)).FiPage)*64
		if !((*TStatCursor)(unsafe.Pointer(pCsr)).FisAgg != 0) {
			_statResetCounts(tls, pCsr)
		}
		for (*TStatPage)(unsafe.Pointer(p)).FiCell < (*TStatPage)(unsafe.Pointer(p)).FnCell {
			pCell = (*TStatPage)(unsafe.Pointer(p)).FaCell + uintptr((*TStatPage)(unsafe.Pointer(p)).FiCell)*32
			for (*TStatCell)(unsafe.Pointer(pCell)).FiOvfl < (*TStatCell)(unsafe.Pointer(pCell)).FnOvfl {
				iOvfl = (*TStatCell)(unsafe.Pointer(pCell)).FiOvfl
				_sqlite3BtreeEnter(tls, pBt)
				nUsable = _sqlite3BtreeGetPageSize(tls, pBt) - _sqlite3BtreeGetReserveNoMutex(tls, pBt)
				_sqlite3BtreeLeave(tls, pBt)
				(*TStatCursor)(unsafe.Pointer(pCsr)).FnPage = (*TStatCursor)(unsafe.Pointer(pCsr)).FnPage + 1
				(*TStatCursor)(unsafe.Pointer(pCsr)).FiPageno = *(*Tu32)(unsafe.Pointer((*TStatCell)(unsafe.Pointer(pCell)).FaOvfl + uintptr(iOvfl)*4))
				_statSizeAndOffset(tls, pCsr)
				if (*TStatCell)(unsafe.Pointer(pCell)).FiOvfl < (*TStatCell)(unsafe.Pointer(pCell)).FnOvfl-1 {
					*(*Ti64)(unsafe.Pointer(pCsr + 2128)) += int64(nUsable - 4)
				} else {
					*(*Ti64)(unsafe.Pointer(pCsr + 2128)) += int64((*TStatCell)(unsafe.Pointer(pCell)).FnLastOvfl)
					*(*Ti64)(unsafe.Pointer(pCsr + 2120)) += int64(nUsable - 4 - (*TStatCell)(unsafe.Pointer(pCell)).FnLastOvfl)
				}
				(*TStatCell)(unsafe.Pointer(pCell)).FiOvfl = (*TStatCell)(unsafe.Pointer(pCell)).FiOvfl + 1
				if !((*TStatCursor)(unsafe.Pointer(pCsr)).FisAgg != 0) {
					(*TStatCursor)(unsafe.Pointer(pCsr)).FzName = Xsqlite3_column_text(tls, (*TStatCursor)(unsafe.Pointer(pCsr)).FpStmt, 0)
					(*TStatCursor)(unsafe.Pointer(pCsr)).FzPagetype = __ccgo_ts + 35344
					v1 = Xsqlite3_mprintf(tls, __ccgo_ts+35353, libc.VaList(bp+8, (*TStatPage)(unsafe.Pointer(p)).FzPath, (*TStatPage)(unsafe.Pointer(p)).FiCell, iOvfl))
					z = v1
					(*TStatCursor)(unsafe.Pointer(pCsr)).FzPath = v1
					if z == 0 {
						v3 = int32(SQLITE_NOMEM)
					} else {
						v3 = SQLITE_OK
					}
					return v3
				}
			}
			if (*TStatPage)(unsafe.Pointer(p)).FiRightChildPg != 0 {
				break
			}
			(*TStatPage)(unsafe.Pointer(p)).FiCell = (*TStatPage)(unsafe.Pointer(p)).FiCell + 1
		}
		if !((*TStatPage)(unsafe.Pointer(p)).FiRightChildPg != 0) || (*TStatPage)(unsafe.Pointer(p)).FiCell > (*TStatPage)(unsafe.Pointer(p)).FnCell {
			_statClearPage(tls, p)
			(*TStatCursor)(unsafe.Pointer(pCsr)).FiPage = (*TStatCursor)(unsafe.Pointer(pCsr)).FiPage - 1
			if (*TStatCursor)(unsafe.Pointer(pCsr)).FisAgg != 0 && (*TStatCursor)(unsafe.Pointer(pCsr)).FiPage < 0 {
				return SQLITE_OK
			}
			goto statNextRestart
		}
		(*TStatCursor)(unsafe.Pointer(pCsr)).FiPage = (*TStatCursor)(unsafe.Pointer(pCsr)).FiPage + 1
		if (*TStatCursor)(unsafe.Pointer(pCsr)).FiPage >= int32(uint64(2048)/uint64(64)) {
			_statResetCsr(tls, pCsr)
			return _sqlite3CorruptError(tls, int32(234146))
		}
		if (*TStatPage)(unsafe.Pointer(p)).FiCell == (*TStatPage)(unsafe.Pointer(p)).FnCell {
			(*(*TStatPage)(unsafe.Pointer(p + 1*64))).FiPgno = (*TStatPage)(unsafe.Pointer(p)).FiRightChildPg
		} else {
			(*(*TStatPage)(unsafe.Pointer(p + 1*64))).FiPgno = (*(*TStatCell)(unsafe.Pointer((*TStatPage)(unsafe.Pointer(p)).FaCell + uintptr((*TStatPage)(unsafe.Pointer(p)).FiCell)*32))).FiChildPg
		}
		rc = _statGetPage(tls, pBt, (*(*TStatPage)(unsafe.Pointer(p + 1*64))).FiPgno, p+1*64)
		(*TStatCursor)(unsafe.Pointer(pCsr)).FnPage = (*TStatCursor)(unsafe.Pointer(pCsr)).FnPage + 1
		(*(*TStatPage)(unsafe.Pointer(p + 1*64))).FiCell = 0
		if !((*TStatCursor)(unsafe.Pointer(pCsr)).FisAgg != 0) {
			v1 = Xsqlite3_mprintf(tls, __ccgo_ts+35365, libc.VaList(bp+8, (*TStatPage)(unsafe.Pointer(p)).FzPath, (*TStatPage)(unsafe.Pointer(p)).FiCell))
			z = v1
			(*(*TStatPage)(unsafe.Pointer(p + 1*64))).FzPath = v1
			if z == 0 {
				rc = int32(SQLITE_NOMEM)
			}
		}
		(*TStatPage)(unsafe.Pointer(p)).FiCell = (*TStatPage)(unsafe.Pointer(p)).FiCell + 1
	}
	if rc == SQLITE_OK {
		p1 = pCsr + 24 + uintptr((*TStatCursor)(unsafe.Pointer(pCsr)).FiPage)*64
		(*TStatCursor)(unsafe.Pointer(pCsr)).FzName = Xsqlite3_column_text(tls, (*TStatCursor)(unsafe.Pointer(pCsr)).FpStmt, 0)
		(*TStatCursor)(unsafe.Pointer(pCsr)).FiPageno = (*TStatPage)(unsafe.Pointer(p1)).FiPgno
		rc = _statDecodePage(tls, pBt, p1)
		if rc == SQLITE_OK {
			_statSizeAndOffset(tls, pCsr)
			switch int32((*TStatPage)(unsafe.Pointer(p1)).Fflags) {
			case int32(0x05):
				fallthrough
			case int32(0x02):
				(*TStatCursor)(unsafe.Pointer(pCsr)).FzPagetype = __ccgo_ts + 35373
			case int32(0x0D):
				fallthrough
			case int32(0x0A):
				(*TStatCursor)(unsafe.Pointer(pCsr)).FzPagetype = __ccgo_ts + 35382
			default:
				(*TStatCursor)(unsafe.Pointer(pCsr)).FzPagetype = __ccgo_ts + 35387
				break
			}
			*(*int32)(unsafe.Pointer(pCsr + 2108)) += (*TStatPage)(unsafe.Pointer(p1)).FnCell
			*(*Ti64)(unsafe.Pointer(pCsr + 2120)) += int64((*TStatPage)(unsafe.Pointer(p1)).FnUnused)
			if (*TStatPage)(unsafe.Pointer(p1)).FnMxPayload > (*TStatCursor)(unsafe.Pointer(pCsr)).FnMxPayload {
				(*TStatCursor)(unsafe.Pointer(pCsr)).FnMxPayload = (*TStatPage)(unsafe.Pointer(p1)).FnMxPayload
			}
			if !((*TStatCursor)(unsafe.Pointer(pCsr)).FisAgg != 0) {
				v1 = Xsqlite3_mprintf(tls, __ccgo_ts+3958, libc.VaList(bp+8, (*TStatPage)(unsafe.Pointer(p1)).FzPath))
				z = v1
				(*TStatCursor)(unsafe.Pointer(pCsr)).FzPath = v1
				if z == 0 {
					rc = int32(SQLITE_NOMEM)
				}
			}
			nPayload = 0
			i = 0
			for {
				if !(i < (*TStatPage)(unsafe.Pointer(p1)).FnCell) {
					break
				}
				nPayload = nPayload + (*(*TStatCell)(unsafe.Pointer((*TStatPage)(unsafe.Pointer(p1)).FaCell + uintptr(i)*32))).FnLocal
				goto _6
			_6:
				;
				i = i + 1
			}
			*(*Ti64)(unsafe.Pointer(pCsr + 2128)) += int64(nPayload)
			if (*TStatCursor)(unsafe.Pointer(pCsr)).FisAgg != 0 {
				goto statNextRestart
			}
		}
	}
	return rc
}

func _switchLockProxyPath(tls *libc.TLS, pFile uintptr, path uintptr) (r int32) {
	var lockProxy, oldPath, pCtx uintptr
	var rc int32
	pCtx = (*TunixFile)(unsafe.Pointer(pFile)).FlockingContext
	oldPath = (*TproxyLockingContext)(unsafe.Pointer(pCtx)).FlockProxyPath
	rc = SQLITE_OK
	if int32((*TunixFile)(unsafe.Pointer(pFile)).FeFileLock) != NO_LOCK {
		return int32(SQLITE_BUSY)
	}
	if !(path != 0) || int32(*(*int8)(unsafe.Pointer(path))) == 0 || !(libc.Xstrcmp(tls, path, __ccgo_ts+4153) != 0) || oldPath != 0 && !(libc.Xstrncmp(tls, oldPath, path, uint64(PATH_MAX)) != 0) {
		return SQLITE_OK
	} else {
		lockProxy = (*TproxyLockingContext)(unsafe.Pointer(pCtx)).FlockProxy
		(*TproxyLockingContext)(unsafe.Pointer(pCtx)).FlockProxy = uintptr(0)
		(*TproxyLockingContext)(unsafe.Pointer(pCtx)).FconchHeld = 0
		if lockProxy != uintptr(0) {
			rc = (*(*func(*libc.TLS, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_io_methods)(unsafe.Pointer((*TunixFile)(unsafe.Pointer(lockProxy)).FpMethod)).FxClose})))(tls, lockProxy)
			if rc != 0 {
				return rc
			}
			Xsqlite3_free(tls, lockProxy)
		}
		Xsqlite3_free(tls, oldPath)
		(*TproxyLockingContext)(unsafe.Pointer(pCtx)).FlockProxyPath = _sqlite3DbStrDup(tls, uintptr(0), path)
	}
	return rc
}

func _unistrFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr) {
	var i, j, n, nIn, v1 int32
	var v Tu32
	var z, zIn, zOut uintptr
	_ = argc
	zIn = Xsqlite3_value_text(tls, *(*uintptr)(unsafe.Pointer(argv)))
	if zIn == 0 {
		return
	}
	nIn = Xsqlite3_value_bytes(tls, *(*uintptr)(unsafe.Pointer(argv)))
	zOut = Xsqlite3_malloc64(tls, uint64(nIn+1))
	if zOut == 0 {
		Xsqlite3_result_error_nomem(tls, context)
		return
	}
	v1 = int32(0)
	j = v1
	i = v1
	for i < nIn {
		z = libc.Xstrchr(tls, zIn+uintptr(i), int32('\\'))
		if z == 0 {
			n = nIn - i
			libc.X__builtin___memmove_chk(tls, zOut+uintptr(j), zIn+uintptr(i), uint64(n), ^t__predefined_size_t(0))
			j = j + n
			break
		}
		n = int32(int64(z) - t__predefined_ptrdiff_t(zIn+uintptr(i)))
		if n > 0 {
			libc.X__builtin___memmove_chk(tls, zOut+uintptr(j), zIn+uintptr(i), uint64(n), ^t__predefined_size_t(0))
			j = j + n
			i = i + n
		}
		if int32(*(*int8)(unsafe.Pointer(zIn + uintptr(i+1)))) == 92 {
			i = i + 2
			v1 = j
			j = j + 1
			*(*int8)(unsafe.Pointer(zOut + uintptr(v1))) = int8('\\')
		} else {
			if int32(_sqlite3CtypeMap[uint8(*(*int8)(unsafe.Pointer(zIn + uintptr(i+1))))])&8 != 0 {
				if !(_isNHex(tls, zIn+uintptr(i+1), int32(4), unsafe.Pointer(&v)) != 0) {
					goto unistr_error
				}
				i = i + 5
				j = j + _sqlite3AppendOneUtf8Character(tls, unsafe.Pointer(zOut+uintptr(j)), v)
			} else {
				if int32(*(*int8)(unsafe.Pointer(zIn + uintptr(i+1)))) == 43 {
					if !(_isNHex(tls, zIn+uintptr(i+2), int32(6), unsafe.Pointer(&v)) != 0) {
						goto unistr_error
					}
					i = i + 8
					j = j + _sqlite3AppendOneUtf8Character(tls, unsafe.Pointer(zOut+uintptr(j)), v)
				} else {
					if int32(*(*int8)(unsafe.Pointer(zIn + uintptr(i+1)))) == 117 {
						if !(_isNHex(tls, zIn+uintptr(i+2), int32(4), unsafe.Pointer(&v)) != 0) {
							goto unistr_error
						}
						i = i + 6
						j = j + _sqlite3AppendOneUtf8Character(tls, unsafe.Pointer(zOut+uintptr(j)), v)
					} else {
						if int32(*(*int8)(unsafe.Pointer(zIn + uintptr(i+1)))) == 85 {
							if !(_isNHex(tls, zIn+uintptr(i+2), int32(8), unsafe.Pointer(&v)) != 0) {
								goto unistr_error
							}
							i = i + 10
							j = j + _sqlite3AppendOneUtf8Character(tls, unsafe.Pointer(zOut+uintptr(j)), v)
						} else {
							goto unistr_error
						}
					}
				}
			}
		}
	}
	*(*int8)(unsafe.Pointer(zOut + uintptr(j))) = 0
	Xsqlite3_result_text64(tls, context, zOut, uint64(j), __ccgo_fp(callbackXsqlite3_free()), uint8(SQLITE_UTF8_ZT))
	return
	goto unistr_error
unistr_error:
	;
	Xsqlite3_free(tls, zOut)
	Xsqlite3_result_error(tls, context, __ccgo_ts+17004, -int32(1))
	return
}

func _unixDelete(tls *libc.TLS, NotUsed uintptr, zPath uintptr, dirSync int32) (r int32) {
	var rc int32
	var _ int32
	rc = SQLITE_OK
	_ = NotUsed
	if (*(*func(*libc.TLS, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(16)].FpCurrent})))(tls, zPath) == -int32(1) {
		if *(*int32)(unsafe.Pointer(libc.X__error(tls))) == 2 {
			rc = int32(5898)
		} else {
			rc = _unixLogErrorAtLine(tls, int32(2570), __ccgo_ts+3664, zPath, int32(47655))
		}
		return rc
	}
	if dirSync&1 != 0 {
		bp := tls.Alloc(16)
		defer tls.Free(16)
		rc = (*(*func(*libc.TLS, uintptr, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(17)].FpCurrent})))(tls, zPath, bp)
		if rc == SQLITE_OK {
			if _full_fsync(tls, *(*int32)(unsafe.Pointer(bp)), 0, 0) != 0 {
				rc = _unixLogErrorAtLine(tls, int32(1290), __ccgo_ts+4160, zPath, int32(47665))
			}
			_robust_close(tls, uintptr(0), *(*int32)(unsafe.Pointer(bp)), int32(47667))
		} else {
			rc = SQLITE_OK
		}
	}
	return rc
}

func _unixDlError(tls *libc.TLS, NotUsed uintptr, nBuf int32, zBufOut uintptr) {
	var zErr uintptr
	_ = NotUsed
	_unixEnterMutex(tls)
	zErr = libc.Xdlerror(tls)
	if zErr != 0 {
		bp := tls.Alloc(16)
		defer tls.Free(16)
		Xsqlite3_snprintf(tls, nBuf, zBufOut, __ccgo_ts+3958, libc.VaList(bp+8, zErr))
	}
	_unixLeaveMutex(tls)
}

func _unixFcntlExternalReader(tls *libc.TLS, pFile uintptr, piOut uintptr) (r int32) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var pShmNode uintptr
	var rc int32
	var _ Tflock
	rc = SQLITE_OK
	*(*int32)(unsafe.Pointer(piOut)) = 0
	if (*TunixFile)(unsafe.Pointer(pFile)).FpShm != 0 {
		pShmNode = (*TunixShm)(unsafe.Pointer((*TunixFile)(unsafe.Pointer(pFile)).FpShm)).FpShmNode
		*(*[24]byte)(unsafe.Pointer(bp)) = [24]byte{}
		(*(*Tflock)(unsafe.Pointer(bp))).Fl_type = int16(F_WRLCK)
		(*(*Tflock)(unsafe.Pointer(bp))).Fl_whence = SEEK_SET
		(*(*Tflock)(unsafe.Pointer(bp))).Fl_start = int64(123)
		(*(*Tflock)(unsafe.Pointer(bp))).Fl_len = int64(5)
		Xsqlite3_mutex_enter(tls, (*TunixShmNode)(unsafe.Pointer(pShmNode)).FpShmMutex)
		if (*(*func(*libc.TLS, int32, int32, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(7)].FpCurrent})))(tls, (*TunixShmNode)(unsafe.Pointer(pShmNode)).FhShm, int32(F_GETLK), libc.VaList(bp+32, bp)) < 0 {
			rc = int32(3850)
		} else {
			*(*int32)(unsafe.Pointer(piOut)) = libc.BoolInt32(int32((*(*Tflock)(unsafe.Pointer(bp))).Fl_type) != 2)
		}
		Xsqlite3_mutex_leave(tls, (*TunixShmNode)(unsafe.Pointer(pShmNode)).FpShmMutex)
	}
	return rc
}

func _unixGetTempname(tls *libc.TLS, nBuf int32, zBuf uintptr) (r int32) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var iLimit, rc, v1 int32
	var zDir uintptr
	var v2 bool
	var _ Tu64
	iLimit = 0
	rc = SQLITE_OK
	*(*int8)(unsafe.Pointer(zBuf)) = 0
	Xsqlite3_mutex_enter(tls, _sqlite3MutexAlloc(tls, int32(SQLITE_MUTEX_STATIC_VFS1)))
	zDir = _unixTempFileDir(tls)
	if zDir == 0 {
		rc = int32(6410)
	} else {
		for cond := true; cond; cond = (*(*func(*libc.TLS, uintptr, int32) int32)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(2)].FpCurrent})))(tls, zBuf, 0) == 0 {
			Xsqlite3_randomness(tls, int32(8), bp)
			*(*int8)(unsafe.Pointer(zBuf + uintptr(nBuf-2))) = 0
			Xsqlite3_snprintf(tls, nBuf, zBuf, __ccgo_ts+4090, libc.VaList(bp+16, zDir, *(*Tu64)(unsafe.Pointer(bp)), 0))
			if v2 = int32(*(*int8)(unsafe.Pointer(zBuf + uintptr(nBuf-2)))) != 0; !v2 {
				v1 = iLimit
				iLimit = iLimit + 1
			}
			if v2 || v1 > 10 {
				rc = int32(SQLITE_ERROR)
				break
			}
		}
	}
	Xsqlite3_mutex_leave(tls, _sqlite3MutexAlloc(tls, int32(SQLITE_MUTEX_STATIC_VFS1)))
	return rc
}

func _unixIsSharingShmNode(tls *libc.TLS, pFile uintptr) (r int32) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var pShmNode uintptr
	var _ Tflock
	if (*TunixFile)(unsafe.Pointer(pFile)).FpShm == 0 {
		return 0
	}
	if int32((*TunixFile)(unsafe.Pointer(pFile)).FctrlFlags)&1 != 0 {
		return 0
	}
	pShmNode = (*TunixShm)(unsafe.Pointer((*TunixFile)(unsafe.Pointer(pFile)).FpShm)).FpShmNode
	*(*[24]byte)(unsafe.Pointer(bp)) = [24]byte{}
	(*(*Tflock)(unsafe.Pointer(bp))).Fl_whence = SEEK_SET
	(*(*Tflock)(unsafe.Pointer(bp))).Fl_start = int64(128)
	(*(*Tflock)(unsafe.Pointer(bp))).Fl_len = int64(1)
	(*(*Tflock)(unsafe.Pointer(bp))).Fl_type = int16(F_WRLCK)
	(*(*func(*libc.TLS, int32, int32, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(7)].FpCurrent})))(tls, (*TunixShmNode)(unsafe.Pointer(pShmNode)).FhShm, int32(F_GETLK), libc.VaList(bp+32, bp))
	return libc.BoolInt32(int32((*(*Tflock)(unsafe.Pointer(bp))).Fl_type) != 2)
}

func _unixLockSharedMemory(tls *libc.TLS, pDbFd uintptr, pShmNode uintptr) (r int32) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var rc int32
	var _ Tflock
	rc = SQLITE_OK
	(*(*Tflock)(unsafe.Pointer(bp))).Fl_whence = SEEK_SET
	(*(*Tflock)(unsafe.Pointer(bp))).Fl_start = int64(128)
	(*(*Tflock)(unsafe.Pointer(bp))).Fl_len = int64(1)
	(*(*Tflock)(unsafe.Pointer(bp))).Fl_type = int16(F_WRLCK)
	if (*(*func(*libc.TLS, int32, int32, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(7)].FpCurrent})))(tls, (*TunixShmNode)(unsafe.Pointer(pShmNode)).FhShm, int32(F_GETLK), libc.VaList(bp+32, bp)) != 0 {
		rc = int32(3850)
	} else {
		if int32((*(*Tflock)(unsafe.Pointer(bp))).Fl_type) == 2 {
			if (*TunixShmNode)(unsafe.Pointer(pShmNode)).FisReadonly != 0 {
				(*TunixShmNode)(unsafe.Pointer(pShmNode)).FisUnlocked = uint8(1)
				rc = int32(1288)
			} else {
				rc = _unixShmSystemLock(tls, pDbFd, int32(F_WRLCK), int32(128), int32(1))
				if rc == SQLITE_OK && _robust_ftruncate(tls, (*TunixShmNode)(unsafe.Pointer(pShmNode)).FhShm, int64(3)) != 0 {
					rc = _unixLogErrorAtLine(tls, int32(4618), __ccgo_ts+3590, (*TunixShmNode)(unsafe.Pointer(pShmNode)).FzFilename, int32(45706))
				}
			}
		} else {
			if int32((*(*Tflock)(unsafe.Pointer(bp))).Fl_type) == 3 {
				rc = int32(SQLITE_BUSY)
			}
		}
	}
	if rc == SQLITE_OK {
		rc = _unixShmSystemLock(tls, pDbFd, int32(F_RDLCK), int32(128), int32(1))
	}
	return rc
}

func _unixOpen(tls *libc.TLS, pVfs uintptr, zPath uintptr, pFile uintptr, flags int32, pOutFlags uintptr) (r int32) {
	bp := tls.Alloc(2688)
	defer tls.Free(2688)
	var ctrlFlags, eType, fd, isAutoProxy, isCreate, isDelete, isExclusive, isNewJrnl, isReadWrite, isReadonly, noLock, openFlags, rc, rc2, useProxy int32
	var envforce, p, pReadonly, pUnused, zName uintptr
	var gid Tgid_t
	var openMode Tmode_t
	var uid Tuid_t
	var _ Tstatfs
	var _ [514]int8
	p = pFile
	fd = -int32(1)
	openFlags = 0
	eType = flags & 1048320
	rc = SQLITE_OK
	ctrlFlags = 0
	isExclusive = flags & 16
	isDelete = flags & 8
	isCreate = flags & 4
	isReadonly = flags & 1
	isReadWrite = flags & 2
	isAutoProxy = flags & 32
	isNewJrnl = libc.BoolInt32(isCreate != 0 && (eType == 16384 || eType == 2048 || eType == 524288))
	zName = zPath
	if libc.AtomicLoadPInt32(uintptr(unsafe.Pointer(&_randomnessPid))) != libc.Xgetpid(tls) {
		libc.AtomicStorePInt32(uintptr(unsafe.Pointer(&_randomnessPid)), libc.Xgetpid(tls))
		Xsqlite3_randomness(tls, 0, uintptr(0))
	}
	*(*[128]byte)(unsafe.Pointer(p)) = [128]byte{}
	if eType == 256 {
		pUnused = _findReusableFd(tls, zName, flags)
		if pUnused != 0 {
			fd = (*TUnixUnusedFd)(unsafe.Pointer(pUnused)).Ffd
		} else {
			pUnused = Xsqlite3_malloc64(tls, uint64(16))
			if !(pUnused != 0) {
				return int32(SQLITE_NOMEM)
			}
		}
		(*TunixFile)(unsafe.Pointer(p)).FpPreallocatedUnused = pUnused
	} else {
		if !(zName != 0) {
			rc = _unixGetTempname(tls, (*Tsqlite3_vfs)(unsafe.Pointer(pVfs)).FmxPathname, bp+2168)
			if rc != SQLITE_OK {
				return rc
			}
			zName = bp + 2168
		}
	}
	if isReadonly != 0 {
		openFlags = openFlags | O_RDONLY
	}
	if isReadWrite != 0 {
		openFlags = openFlags | 2
	}
	if isCreate != 0 {
		openFlags = openFlags | 512
	}
	if isExclusive != 0 {
		openFlags = openFlags | int32(2304)
	}
	openFlags = openFlags | int32(256)
	if fd < 0 {
		rc = _findCreateFileMode(tls, zName, flags, unsafe.Pointer(&openMode), unsafe.Pointer(&uid), unsafe.Pointer(&gid))
		if rc != SQLITE_OK {
			return rc
		}
		fd = _robust_open(tls, zName, openFlags, openMode)
		if fd < 0 {
			if isNewJrnl != 0 && *(*int32)(unsafe.Pointer(libc.X__error(tls))) == 13 && (*(*func(*libc.TLS, uintptr, int32) int32)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(2)].FpCurrent})))(tls, zName, F_OK) != 0 {
				rc = int32(1544)
			} else {
				if *(*int32)(unsafe.Pointer(libc.X__error(tls))) != 21 && isReadWrite != 0 {
					pReadonly = uintptr(0)
					flags = flags & int32(-7)
					openFlags = openFlags & int32(-515)
					flags = flags | 1
					openFlags = openFlags | O_RDONLY
					isReadonly = int32(1)
					pReadonly = _findReusableFd(tls, zName, flags)
					if pReadonly != 0 {
						fd = (*TUnixUnusedFd)(unsafe.Pointer(pReadonly)).Ffd
						Xsqlite3_free(tls, pReadonly)
					} else {
						fd = _robust_open(tls, zName, openFlags, openMode)
					}
				}
			}
		}
		if fd < 0 {
			rc2 = _unixLogErrorAtLine(tls, _sqlite3CantopenError(tls, int32(47513)), __ccgo_ts+3554, zName, int32(47513))
			if rc == SQLITE_OK {
				rc = rc2
			}
			goto open_finished
		}
		if openMode != 0 && flags&int32(526336) != 0 {
			_robustFchown(tls, fd, uid, gid)
		}
	}
	if pOutFlags != 0 {
		*(*int32)(unsafe.Pointer(pOutFlags)) = flags
	}
	if (*TunixFile)(unsafe.Pointer(p)).FpPreallocatedUnused != 0 {
		(*TUnixUnusedFd)(unsafe.Pointer((*TunixFile)(unsafe.Pointer(p)).FpPreallocatedUnused)).Ffd = fd
		(*TUnixUnusedFd)(unsafe.Pointer((*TunixFile)(unsafe.Pointer(p)).FpPreallocatedUnused)).Fflags = flags & int32(3)
	}
	if isDelete != 0 {
		(*(*func(*libc.TLS, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(16)].FpCurrent})))(tls, zName)
	} else {
		(*TunixFile)(unsafe.Pointer(p)).FopenFlags = openFlags
	}
	if libc.Xfstatfs(tls, fd, bp) == -int32(1) {
		_storeLastErrno(tls, p, *(*int32)(unsafe.Pointer(libc.X__error(tls))))
		_robust_close(tls, p, fd, int32(47567))
		return int32(3338)
	}
	if 0 == libc.Xstrncmp(tls, __ccgo_ts+4114, bp+72, uint64(5)) {
		*(*uint32)(unsafe.Pointer(pFile + 124)) |= uint32(SQLITE_FSFLAGS_IS_MSDOS)
	}
	if 0 == libc.Xstrncmp(tls, __ccgo_ts+4120, bp+72, uint64(5)) {
		*(*uint32)(unsafe.Pointer(pFile + 124)) |= uint32(SQLITE_FSFLAGS_IS_MSDOS)
	}
	if isDelete != 0 {
		ctrlFlags = ctrlFlags | 32
	}
	if isReadonly != 0 {
		ctrlFlags = ctrlFlags | 2
	}
	noLock = libc.BoolInt32(eType != 256)
	if noLock != 0 {
		ctrlFlags = ctrlFlags | 128
	}
	if isNewJrnl != 0 {
		ctrlFlags = ctrlFlags | 8
	}
	if flags&64 != 0 {
		ctrlFlags = ctrlFlags | 64
	}
	if isAutoProxy != 0 && zPath != uintptr(0) && !(noLock != 0) && (*Tsqlite3_vfs)(unsafe.Pointer(pVfs)).FxOpen != 0 {
		envforce = libc.Xgetenv(tls, __ccgo_ts+4126)
		useProxy = 0
		if envforce != uintptr(0) {
			useProxy = libc.BoolInt32(libc.Xatoi(tls, envforce) > 0)
		} else {
			useProxy = libc.BoolInt32(!((*(*Tstatfs)(unsafe.Pointer(bp))).Ff_flags&uint32(4096) != 0))
		}
		if useProxy != 0 {
			rc = _fillInUnixFile(tls, pVfs, fd, pFile, zPath, ctrlFlags)
			if rc == SQLITE_OK {
				rc = _proxyTransformUnixFile(tls, pFile, __ccgo_ts+4153)
				if rc != SQLITE_OK {
					_unixClose(tls, pFile)
					return rc
				}
			}
			goto open_finished
		}
	}
	rc = _fillInUnixFile(tls, pVfs, fd, pFile, zPath, ctrlFlags)
	goto open_finished
open_finished:
	;
	if rc != SQLITE_OK {
		Xsqlite3_free(tls, (*TunixFile)(unsafe.Pointer(p)).FpPreallocatedUnused)
	}
	return rc
}

func _unixRandomness(tls *libc.TLS, NotUsed uintptr, nBuf int32, zBuf uintptr) (r int32) {
	var fd, got int32
	var _ Tpid_t
	var _ Ttime_t
	_ = NotUsed
	libc.X__builtin___memset_chk(tls, zBuf, 0, uint64(nBuf), ^t__predefined_size_t(0))
	libc.AtomicStorePInt32(uintptr(unsafe.Pointer(&_randomnessPid)), libc.Xgetpid(tls))
	fd = _robust_open(tls, __ccgo_ts+4166, O_RDONLY, uint16(0))
	if fd < 0 {
		bp := tls.Alloc(16)
		defer tls.Free(16)
		libc.Xtime(tls, bp)
		libc.X__builtin___memcpy_chk(tls, zBuf, bp, uint64(8), ^t__predefined_size_t(0))
		*(*Tpid_t)(unsafe.Pointer(bp + 8)) = libc.AtomicLoadPInt32(uintptr(unsafe.Pointer(&_randomnessPid)))
		libc.X__builtin___memcpy_chk(tls, zBuf+8, bp+8, uint64(4), ^t__predefined_size_t(0))
		nBuf = int32(12)
	} else {
		for cond := true; cond; cond = got < 0 && *(*int32)(unsafe.Pointer(libc.X__error(tls))) == 4 {
			got = int32((*(*func(*libc.TLS, int32, uintptr, Tsize_t) Tssize_t)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(8)].FpCurrent})))(tls, fd, zBuf, uint64(nBuf)))
		}
		_robust_close(tls, uintptr(0), fd, int32(47938))
	}
	return nBuf
}

func _unixRead(tls *libc.TLS, id uintptr, pBuf uintptr, amt int32, offset Tsqlite3_int64) (r int32) {
	var got, nCopy int32
	var pFile uintptr
	pFile = id
	if offset < (*TunixFile)(unsafe.Pointer(pFile)).FmmapSize {
		if offset+int64(amt) <= (*TunixFile)(unsafe.Pointer(pFile)).FmmapSize {
			libc.X__builtin___memcpy_chk(tls, pBuf, (*TunixFile)(unsafe.Pointer(pFile)).FpMapRegion+uintptr(offset), uint64(amt), ^t__predefined_size_t(0))
			return SQLITE_OK
		} else {
			nCopy = int32((*TunixFile)(unsafe.Pointer(pFile)).FmmapSize - offset)
			libc.X__builtin___memcpy_chk(tls, pBuf, (*TunixFile)(unsafe.Pointer(pFile)).FpMapRegion+uintptr(offset), uint64(nCopy), ^t__predefined_size_t(0))
			pBuf = pBuf + uintptr(nCopy)
			amt = amt - nCopy
			offset = offset + int64(nCopy)
		}
	}
	got = _seekAndRead(tls, pFile, offset, pBuf, amt)
	if got == amt {
		return SQLITE_OK
	} else {
		if got < 0 {
			switch (*TunixFile)(unsafe.Pointer(pFile)).FlastErrno {
			case int32(ERANGE):
				fallthrough
			case int32(EIO):
				fallthrough
			case int32(ENXIO):
				fallthrough
			case int32(EDEVERR):
				return int32(8458)
			}
			return int32(266)
		} else {
			_storeLastErrno(tls, pFile, 0)
			libc.X__builtin___memset_chk(tls, pBuf+uintptr(got), 0, uint64(amt-got), ^t__predefined_size_t(0))
			return int32(522)
		}
	}
	return r
}

func _unixShmMap(tls *libc.TLS, fd uintptr, iRegion int32, szRegion int32, bExtend int32, pp uintptr) (r int32) {
	bp := tls.Alloc(144)
	defer tls.Free(144)
	var apNew, p, pDbFd, pMem, pShmNode, zFile, v4 uintptr
	var i, iPg, nByte, nMap Ti64
	var nReqRegion, nShmPerMap, rc, x, v2 int32
	var _ Tstat
	pDbFd = fd
	rc = SQLITE_OK
	nShmPerMap = _unixShmRegionPerMap(tls)
	if (*TunixFile)(unsafe.Pointer(pDbFd)).FpShm == 0 {
		rc = _unixOpenSharedMemory(tls, pDbFd)
		if rc != SQLITE_OK {
			return rc
		}
	}
	p = (*TunixFile)(unsafe.Pointer(pDbFd)).FpShm
	pShmNode = (*TunixShm)(unsafe.Pointer(p)).FpShmNode
	Xsqlite3_mutex_enter(tls, (*TunixShmNode)(unsafe.Pointer(pShmNode)).FpShmMutex)
	if (*TunixShmNode)(unsafe.Pointer(pShmNode)).FisUnlocked != 0 {
		rc = _unixLockSharedMemory(tls, pDbFd, pShmNode)
		if rc != SQLITE_OK {
			goto shmpage_out
		}
		(*TunixShmNode)(unsafe.Pointer(pShmNode)).FisUnlocked = uint8(0)
	}
	nReqRegion = (iRegion + nShmPerMap) / nShmPerMap * nShmPerMap
	if int32((*TunixShmNode)(unsafe.Pointer(pShmNode)).FnRegion) < nReqRegion {
		nByte = int64(nReqRegion) * int64(szRegion)
		(*TunixShmNode)(unsafe.Pointer(pShmNode)).FszRegion = szRegion
		if (*TunixShmNode)(unsafe.Pointer(pShmNode)).FhShm >= 0 {
			if (*(*func(*libc.TLS, int32, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(5)].FpCurrent})))(tls, (*TunixShmNode)(unsafe.Pointer(pShmNode)).FhShm, bp) != 0 {
				rc = int32(4874)
				goto shmpage_out
			}
			if (*(*Tstat)(unsafe.Pointer(bp))).Fst_size < nByte {
				if !(bExtend != 0) {
					goto shmpage_out
				} else {
					iPg = (*(*Tstat)(unsafe.Pointer(bp))).Fst_size / int64(_pgsz)
					for {
						if !(iPg < nByte/int64(_pgsz)) {
							break
						}
						x = 0
						if _seekAndWriteFd(tls, (*TunixShmNode)(unsafe.Pointer(pShmNode)).FhShm, iPg*int64(_pgsz)+int64(_pgsz)-1, __ccgo_ts+1730, int32(1), unsafe.Pointer(&x)) != 1 {
							zFile = (*TunixShmNode)(unsafe.Pointer(pShmNode)).FzFilename
							rc = _unixLogErrorAtLine(tls, int32(4874), __ccgo_ts+3625, zFile, int32(45987))
							goto shmpage_out
						}
						goto _1
					_1:
						;
						iPg = iPg + 1
					}
				}
			}
		}
		apNew = Xsqlite3_realloc64(tls, (*TunixShmNode)(unsafe.Pointer(pShmNode)).FapRegion, uint64(uint64(nReqRegion)*8))
		if !(apNew != 0) {
			rc = int32(3082)
			goto shmpage_out
		}
		(*TunixShmNode)(unsafe.Pointer(pShmNode)).FapRegion = apNew
		for int32((*TunixShmNode)(unsafe.Pointer(pShmNode)).FnRegion) < nReqRegion {
			nMap = int64(szRegion) * int64(nShmPerMap)
			if (*TunixShmNode)(unsafe.Pointer(pShmNode)).FhShm >= 0 {
				if (*TunixShmNode)(unsafe.Pointer(pShmNode)).FisReadonly != 0 {
					v2 = int32(PROT_READ)
				} else {
					v2 = int32(3)
				}
				pMem = (*(*func(*libc.TLS, uintptr, Tsize_t, int32, int32, int32, Toff_t) uintptr)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(22)].FpCurrent})))(tls, uintptr(0), uint64(nMap), v2, int32(MAP_SHARED), (*TunixShmNode)(unsafe.Pointer(pShmNode)).FhShm, int64(szRegion)*int64((*TunixShmNode)(unsafe.Pointer(pShmNode)).FnRegion))
				if pMem == uintptr(18446744073709551615) {
					rc = _unixLogErrorAtLine(tls, int32(5386), __ccgo_ts+3712, (*TunixShmNode)(unsafe.Pointer(pShmNode)).FzFilename, int32(46014))
					goto shmpage_out
				}
			} else {
				pMem = Xsqlite3_malloc64(tls, uint64(nMap))
				if pMem == 0 {
					rc = int32(SQLITE_NOMEM)
					goto shmpage_out
				}
				libc.X__builtin___memset_chk(tls, pMem, 0, uint64(nMap), ^t__predefined_size_t(0))
			}
			i = 0
			for {
				if !(i < int64(nShmPerMap)) {
					break
				}
				*(*uintptr)(unsafe.Pointer((*TunixShmNode)(unsafe.Pointer(pShmNode)).FapRegion + uintptr(int64((*TunixShmNode)(unsafe.Pointer(pShmNode)).FnRegion)+i)*8)) = pMem + uintptr(int64(szRegion)*i)
				goto _3
			_3:
				;
				i = i + 1
			}
			v4 = pShmNode + 32
			*(*Tu16)(unsafe.Pointer(v4)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v4))) + nShmPerMap)
		}
	}
	goto shmpage_out
shmpage_out:
	;
	if int32((*TunixShmNode)(unsafe.Pointer(pShmNode)).FnRegion) > iRegion {
		*(*uintptr)(unsafe.Pointer(pp)) = *(*uintptr)(unsafe.Pointer((*TunixShmNode)(unsafe.Pointer(pShmNode)).FapRegion + uintptr(iRegion)*8))
	} else {
		*(*uintptr)(unsafe.Pointer(pp)) = uintptr(0)
	}
	if (*TunixShmNode)(unsafe.Pointer(pShmNode)).FisReadonly != 0 && rc == SQLITE_OK {
		rc = int32(SQLITE_READONLY)
	}
	Xsqlite3_mutex_leave(tls, (*TunixShmNode)(unsafe.Pointer(pShmNode)).FpShmMutex)
	return rc
}

func _unixSync(tls *libc.TLS, id uintptr, flags int32) (r int32) {
	var isDataOnly, isFullsync, rc int32
	var pFile, v1 uintptr
	var _ int32
	pFile = id
	isDataOnly = flags & 16
	isFullsync = libc.BoolInt32(flags&15 == 3)
	rc = _full_fsync(tls, (*TunixFile)(unsafe.Pointer(pFile)).Fh, isFullsync, isDataOnly)
	if rc != 0 {
		_storeLastErrno(tls, pFile, *(*int32)(unsafe.Pointer(libc.X__error(tls))))
		return _unixLogErrorAtLine(tls, int32(1034), __ccgo_ts+3961, (*TunixFile)(unsafe.Pointer(pFile)).FzPath, int32(44737))
	}
	if int32((*TunixFile)(unsafe.Pointer(pFile)).FctrlFlags)&8 != 0 {
		bp := tls.Alloc(16)
		defer tls.Free(16)
		rc = (*(*func(*libc.TLS, uintptr, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(17)].FpCurrent})))(tls, (*TunixFile)(unsafe.Pointer(pFile)).FzPath, bp)
		if rc == SQLITE_OK {
			_full_fsync(tls, *(*int32)(unsafe.Pointer(bp)), 0, 0)
			_robust_close(tls, pFile, *(*int32)(unsafe.Pointer(bp)), int32(44751))
		} else {
			rc = SQLITE_OK
		}
		v1 = pFile + 30
		*(*uint16)(unsafe.Pointer(v1)) = uint16(int32(*(*uint16)(unsafe.Pointer(v1))) & int32(-9))
	}
	return rc
}

func _verifyDbFile(tls *libc.TLS, pFile uintptr) {
	bp := tls.Alloc(160)
	defer tls.Free(160)
	var rc int32
	var _ Tstat
	if int32((*TunixFile)(unsafe.Pointer(pFile)).FctrlFlags)&128 != 0 {
		return
	}
	rc = (*(*func(*libc.TLS, int32, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(5)].FpCurrent})))(tls, (*TunixFile)(unsafe.Pointer(pFile)).Fh, bp)
	if rc != 0 {
		Xsqlite3_log(tls, int32(SQLITE_WARNING), __ccgo_ts+3850, libc.VaList(bp+152, (*TunixFile)(unsafe.Pointer(pFile)).FzPath))
		return
	}
	if int32((*(*Tstat)(unsafe.Pointer(bp))).Fst_nlink) == 0 {
		Xsqlite3_log(tls, int32(SQLITE_WARNING), __ccgo_ts+3874, libc.VaList(bp+152, (*TunixFile)(unsafe.Pointer(pFile)).FzPath))
		return
	}
	if int32((*(*Tstat)(unsafe.Pointer(bp))).Fst_nlink) > 1 {
		Xsqlite3_log(tls, int32(SQLITE_WARNING), __ccgo_ts+3903, libc.VaList(bp+152, (*TunixFile)(unsafe.Pointer(pFile)).FzPath))
		return
	}
	if _fileHasMoved(tls, pFile) != 0 {
		Xsqlite3_log(tls, int32(SQLITE_WARNING), __ccgo_ts+3930, libc.VaList(bp+152, (*TunixFile)(unsafe.Pointer(pFile)).FzPath))
		return
	}
}

func _walBeginReadTransaction(tls *libc.TLS, pWal uintptr, pChanged uintptr) (r int32) {
	var bChanged, ckptLock, cnt, rc int32
	var pInfo, pSnapshot uintptr
	cnt = 0
	ckptLock = 0
	bChanged = 0
	pSnapshot = (*TWal)(unsafe.Pointer(pWal)).FpSnapshot
	if pSnapshot != 0 {
		if libc.Xmemcmp(tls, pSnapshot, pWal+72, uint64(48)) != 0 {
			bChanged = int32(1)
		}
		rc = _walLockShared(tls, pWal, int32(WAL_CKPT_LOCK))
		if rc != SQLITE_OK {
			return rc
		}
		ckptLock = int32(1)
	}
	for cond := true; cond; cond = rc == -int32(1) {
		rc = _walTryBeginRead(tls, pWal, unsafe.Pointer(pChanged), 0, unsafe.Pointer(&cnt))
	}
	if rc == SQLITE_OK {
		if pSnapshot != 0 && libc.Xmemcmp(tls, pSnapshot, pWal+72, uint64(48)) != 0 {
			pInfo = _walCkptInfo(tls, pWal)
			if !(libc.Xmemcmp(tls, pSnapshot+32, pWal+72+32, uint64(8)) != 0) && (*TWalIndexHdr)(unsafe.Pointer(pSnapshot)).FmxFrame >= (*TWalCkptInfo)(unsafe.Pointer(pInfo)).FnBackfillAttempted {
				libc.X__builtin___memcpy_chk(tls, pWal+72, pSnapshot, uint64(48), ^t__predefined_size_t(0))
				*(*int32)(unsafe.Pointer(pChanged)) = bChanged
			} else {
				rc = int32(769)
			}
			(*TWal)(unsafe.Pointer(pWal)).FminFrame = uint32(1)
			if rc != SQLITE_OK {
				_sqlite3WalEndReadTransaction(tls, pWal)
			}
		}
	}
	if ckptLock != 0 {
		_walUnlockShared(tls, pWal, int32(WAL_CKPT_LOCK))
	}
	return rc
}

func _walBeginShmUnreliable(tls *libc.TLS, pWal uintptr, pChanged unsafe.Pointer) (r int32) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var aData, aFrame uintptr
	var aSaveCksum [2]Tu32
	var i, rc, szFrame, v1 int32
	var iOffset Ti64
	var nTruncate, pgno Tu32
	var _ [32]Tu8
	var _ uintptr
	var _ Ti64
	aFrame = uintptr(0)
	rc = _walLockShared(tls, pWal, int32(3))
	if rc != SQLITE_OK {
		if rc == 5 {
			rc = -int32(1)
		}
		goto begin_unreliable_shm_out
	}
	(*TWal)(unsafe.Pointer(pWal)).FreadLock = 0
	rc = _sqlite3OsShmMap(tls, (*TWal)(unsafe.Pointer(pWal)).FpDbFd, 0, int32(32768), 0, bp+40)
	if rc != int32(1288) {
		if rc == 8 {
			v1 = -int32(1)
		} else {
			v1 = rc
		}
		rc = v1
		goto begin_unreliable_shm_out
	}
	libc.X__builtin___memcpy_chk(tls, pWal+72, _walIndexHdr(tls, pWal), uint64(48), ^t__predefined_size_t(0))
	rc = _sqlite3OsFileSize(tls, (*TWal)(unsafe.Pointer(pWal)).FpWalFd, bp)
	if rc != SQLITE_OK {
		goto begin_unreliable_shm_out
	}
	if *(*Ti64)(unsafe.Pointer(bp)) < 32 {
		*(*int32)(pChanged) = int32(1)
		if (*TWal)(unsafe.Pointer(pWal)).Fhdr.FmxFrame == 0 {
			v1 = SQLITE_OK
		} else {
			v1 = -int32(1)
		}
		rc = v1
		goto begin_unreliable_shm_out
	}
	rc = _sqlite3OsRead(tls, (*TWal)(unsafe.Pointer(pWal)).FpWalFd, bp+8, int32(WAL_HDRSIZE), 0)
	if rc != SQLITE_OK {
		goto begin_unreliable_shm_out
	}
	if libc.Xmemcmp(tls, pWal+72+32, bp+8+16, uint64(8)) != 0 {
		rc = -int32(1)
		goto begin_unreliable_shm_out
	}
	szFrame = int32((*TWal)(unsafe.Pointer(pWal)).FszPage + 24)
	aFrame = Xsqlite3_malloc64(tls, uint64(szFrame))
	if aFrame == 0 {
		rc = int32(SQLITE_NOMEM)
		goto begin_unreliable_shm_out
	}
	aData = aFrame + 24
	aSaveCksum[0] = *(*Tu32)(unsafe.Pointer(pWal + 72 + 24))
	aSaveCksum[int32(1)] = *(*Tu32)(unsafe.Pointer(pWal + 72 + 24 + 1*4))
	iOffset = int64(32) + int64((*TWal)(unsafe.Pointer(pWal)).Fhdr.FmxFrame+uint32(1)-uint32(1))*int64((*TWal)(unsafe.Pointer(pWal)).FszPage+uint32(24))
	for {
		if !(iOffset+int64(szFrame) <= *(*Ti64)(unsafe.Pointer(bp))) {
			break
		}
		rc = _sqlite3OsRead(tls, (*TWal)(unsafe.Pointer(pWal)).FpWalFd, aFrame, szFrame, iOffset)
		if rc != SQLITE_OK {
			break
		}
		if !(_walDecodeFrame(tls, pWal, unsafe.Pointer(&pgno), unsafe.Pointer(&nTruncate), aData, aFrame) != 0) {
			break
		}
		if nTruncate != 0 {
			rc = -int32(1)
			break
		}
		goto _3
	_3:
		;
		iOffset = iOffset + int64(szFrame)
	}
	*(*Tu32)(unsafe.Pointer(pWal + 72 + 24)) = aSaveCksum[0]
	*(*Tu32)(unsafe.Pointer(pWal + 72 + 24 + 1*4)) = aSaveCksum[int32(1)]
	goto begin_unreliable_shm_out
begin_unreliable_shm_out:
	;
	Xsqlite3_free(tls, aFrame)
	if rc != SQLITE_OK {
		i = 0
		for {
			if !(i < (*TWal)(unsafe.Pointer(pWal)).FnWiData) {
				break
			}
			Xsqlite3_free(tls, *(*uintptr)(unsafe.Pointer((*TWal)(unsafe.Pointer(pWal)).FapWiData + uintptr(i)*8)))
			*(*uintptr)(unsafe.Pointer((*TWal)(unsafe.Pointer(pWal)).FapWiData + uintptr(i)*8)) = uintptr(0)
			goto _4
		_4:
			;
			i = i + 1
		}
		(*TWal)(unsafe.Pointer(pWal)).FbShmUnreliable = uint8(0)
		_sqlite3WalEndReadTransaction(tls, pWal)
		*(*int32)(pChanged) = int32(1)
	}
	return rc
}

func _walCleanupHash(tls *libc.TLS, pWal uintptr) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var i, iLimit, nByte int32
	var _ TWalHashLoc
	iLimit = 0
	if (*TWal)(unsafe.Pointer(pWal)).Fhdr.FmxFrame == 0 {
		return
	}
	i = _walHashGet(tls, pWal, _walFramePage(tls, (*TWal)(unsafe.Pointer(pWal)).Fhdr.FmxFrame), bp)
	if i != 0 {
		return
	}
	iLimit = int32((*TWal)(unsafe.Pointer(pWal)).Fhdr.FmxFrame - (*(*TWalHashLoc)(unsafe.Pointer(bp))).FiZero)
	i = 0
	for {
		if !(i < int32(8192)) {
			break
		}
		if int32(*(*Tht_slot)(unsafe.Pointer((*(*TWalHashLoc)(unsafe.Pointer(bp))).FaHash + uintptr(i)*2))) > iLimit {
			*(*Tht_slot)(unsafe.Pointer((*(*TWalHashLoc)(unsafe.Pointer(bp))).FaHash + uintptr(i)*2)) = uint16(0)
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	nByte = int32(int64((*(*TWalHashLoc)(unsafe.Pointer(bp))).FaHash) - int64((*(*TWalHashLoc)(unsafe.Pointer(bp))).FaPgno+uintptr(iLimit)*4))
	libc.X__builtin___memset_chk(tls, (*(*TWalHashLoc)(unsafe.Pointer(bp))).FaPgno+uintptr(iLimit)*4, 0, uint64(nByte), ^t__predefined_size_t(0))
}

func _walEncodeFrame(tls *libc.TLS, pWal uintptr, iPage Tu32, nTruncate Tu32, aData uintptr, aFrame uintptr) {
	var aCksum uintptr
	var nativeCksum int32
	aCksum = pWal + 72 + 24
	_sqlite3Put4byte(tls, unsafe.Pointer(aFrame), iPage)
	_sqlite3Put4byte(tls, unsafe.Pointer(aFrame+4), nTruncate)
	if (*TWal)(unsafe.Pointer(pWal)).FiReCksum == 0 {
		libc.X__builtin___memcpy_chk(tls, aFrame+8, pWal+72+32, uint64(8), ^t__predefined_size_t(0))
		nativeCksum = libc.BoolInt32(int32((*TWal)(unsafe.Pointer(pWal)).Fhdr.FbigEndCksum) == SQLITE_BIGENDIAN)
		_walChecksumBytes(tls, nativeCksum, aFrame, int32(8), aCksum, unsafe.Pointer(aCksum))
		_walChecksumBytes(tls, nativeCksum, aData, int32((*TWal)(unsafe.Pointer(pWal)).FszPage), aCksum, unsafe.Pointer(aCksum))
		_sqlite3Put4byte(tls, unsafe.Pointer(aFrame+16), *(*Tu32)(unsafe.Pointer(aCksum)))
		_sqlite3Put4byte(tls, unsafe.Pointer(aFrame+20), *(*Tu32)(unsafe.Pointer(aCksum + 1*4)))
	} else {
		*(*[16]byte)(unsafe.Pointer(aFrame + 8)) = [16]byte{}
	}
}

func _walFrames(tls *libc.TLS, pWal uintptr, szPage int32, pList uintptr, nTruncate TPgno, isCommit int32, sync_flags int32) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var aCksum [2]Tu32
	var bSync, nDbSize, nExtra, rc, sectorSize, szFrame, v1 int32
	var iFirst, iFrame, iWrite Tu32
	var iOff, iOffset, sz Ti64
	var p, pData, pLast, pLive, v3 uintptr
	var w TWalWriter
	var v4 uint32
	var _ [32]Tu8
	pLast = uintptr(0)
	nExtra = 0
	iFirst = uint32(0)
	pLive = _walIndexHdr(tls, pWal)
	if libc.Xmemcmp(tls, pWal+72, pLive, uint64(48)) != 0 {
		iFirst = (*TWalIndexHdr)(unsafe.Pointer(pLive)).FmxFrame + 1
	}
	v1 = _walRestartLog(tls, pWal)
	rc = v1
	if SQLITE_OK != v1 {
		return rc
	}
	iFrame = (*TWal)(unsafe.Pointer(pWal)).Fhdr.FmxFrame
	if iFrame == 0 {
		_sqlite3Put4byte(tls, unsafe.Pointer(bp), uint32(931071618))
		_sqlite3Put4byte(tls, unsafe.Pointer(bp+4), uint32(WAL_MAX_VERSION))
		_sqlite3Put4byte(tls, unsafe.Pointer(bp+8), uint32(szPage))
		_sqlite3Put4byte(tls, unsafe.Pointer(bp+12), (*TWal)(unsafe.Pointer(pWal)).FnCkpt)
		if (*TWal)(unsafe.Pointer(pWal)).FnCkpt == 0 {
			Xsqlite3_randomness(tls, int32(8), pWal+72+32)
		}
		libc.X__builtin___memcpy_chk(tls, bp+16, pWal+72+32, uint64(8), ^t__predefined_size_t(0))
		_walChecksumBytes(tls, int32(1), bp, int32(24), uintptr(0), unsafe.Pointer(&aCksum))
		_sqlite3Put4byte(tls, unsafe.Pointer(bp+24), aCksum[0])
		_sqlite3Put4byte(tls, unsafe.Pointer(bp+28), aCksum[int32(1)])
		(*TWal)(unsafe.Pointer(pWal)).FszPage = uint32(szPage)
		(*TWal)(unsafe.Pointer(pWal)).Fhdr.FbigEndCksum = uint8(SQLITE_BIGENDIAN)
		*(*Tu32)(unsafe.Pointer(pWal + 72 + 24)) = aCksum[0]
		*(*Tu32)(unsafe.Pointer(pWal + 72 + 24 + 1*4)) = aCksum[int32(1)]
		(*TWal)(unsafe.Pointer(pWal)).FtruncateOnCommit = uint8(1)
		rc = _sqlite3OsWrite(tls, (*TWal)(unsafe.Pointer(pWal)).FpWalFd, bp, int32(32), 0)
		if rc != SQLITE_OK {
			return rc
		}
		if (*TWal)(unsafe.Pointer(pWal)).FsyncHeader != 0 {
			rc = _sqlite3OsSync(tls, (*TWal)(unsafe.Pointer(pWal)).FpWalFd, sync_flags>>2&3)
			if rc != 0 {
				return rc
			}
		}
	}
	if int32((*TWal)(unsafe.Pointer(pWal)).FszPage) != szPage {
		return _sqlite3CorruptError(tls, int32(71390))
	}
	w.FpWal = pWal
	w.FpFd = (*TWal)(unsafe.Pointer(pWal)).FpWalFd
	w.FiSyncPoint = 0
	w.FsyncFlags = sync_flags
	w.FszPage = szPage
	iOffset = int64(32) + int64(iFrame+uint32(1)-uint32(1))*int64(szPage+int32(24))
	szFrame = szPage + 24
	p = pList
	for {
		if !(p != 0) {
			break
		}
		if iFirst != 0 && ((*TPgHdr)(unsafe.Pointer(p)).FpDirty != 0 || isCommit == 0) {
			iWrite = uint32(0)
			_walFindFrame(tls, pWal, (*TPgHdr)(unsafe.Pointer(p)).Fpgno, unsafe.Pointer(&iWrite))
			if iWrite >= iFirst {
				iOff = int64(WAL_HDRSIZE) + int64(iWrite-uint32(1))*int64(szPage+int32(24)) + 24
				if (*TWal)(unsafe.Pointer(pWal)).FiReCksum == 0 || iWrite < (*TWal)(unsafe.Pointer(pWal)).FiReCksum {
					(*TWal)(unsafe.Pointer(pWal)).FiReCksum = iWrite
				}
				pData = (*TPgHdr)(unsafe.Pointer(p)).FpData
				rc = _sqlite3OsWrite(tls, (*TWal)(unsafe.Pointer(pWal)).FpWalFd, pData, szPage, iOff)
				if rc != 0 {
					return rc
				}
				v3 = p + 52
				*(*Tu16)(unsafe.Pointer(v3)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v3))) & int32(-65))
				goto _2
			}
		}
		iFrame = iFrame + 1
		if isCommit != 0 && (*TPgHdr)(unsafe.Pointer(p)).FpDirty == 0 {
			v4 = nTruncate
		} else {
			v4 = uint32(0)
		}
		nDbSize = int32(v4)
		rc = _walWriteOneFrame(tls, unsafe.Pointer(&w), p, nDbSize, iOffset)
		if rc != 0 {
			return rc
		}
		pLast = p
		iOffset = iOffset + int64(szFrame)
		v3 = p + 52
		*(*Tu16)(unsafe.Pointer(v3)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v3))) | int32(64))
		goto _2
	_2:
		;
		p = (*TPgHdr)(unsafe.Pointer(p)).FpDirty
	}
	if isCommit != 0 && (*TWal)(unsafe.Pointer(pWal)).FiReCksum != 0 {
		rc = _walRewriteChecksums(tls, pWal, iFrame)
		if rc != 0 {
			return rc
		}
	}
	if isCommit != 0 && sync_flags&3 != 0 {
		bSync = int32(1)
		if (*TWal)(unsafe.Pointer(pWal)).FpadToSectorBoundary != 0 {
			sectorSize = _sqlite3SectorSize(tls, (*TWal)(unsafe.Pointer(pWal)).FpWalFd)
			w.FiSyncPoint = (iOffset + int64(sectorSize) - 1) / int64(sectorSize) * int64(sectorSize)
			bSync = libc.BoolInt32(w.FiSyncPoint == iOffset)
			for iOffset < w.FiSyncPoint {
				rc = _walWriteOneFrame(tls, unsafe.Pointer(&w), pLast, int32(nTruncate), iOffset)
				if rc != 0 {
					return rc
				}
				iOffset = iOffset + int64(szFrame)
				nExtra = nExtra + 1
			}
		}
		if bSync != 0 {
			rc = _sqlite3OsSync(tls, w.FpFd, sync_flags&3)
		}
	}
	if isCommit != 0 && (*TWal)(unsafe.Pointer(pWal)).FtruncateOnCommit != 0 && (*TWal)(unsafe.Pointer(pWal)).FmxWalSize >= 0 {
		sz = (*TWal)(unsafe.Pointer(pWal)).FmxWalSize
		if int64(WAL_HDRSIZE)+int64(iFrame+uint32(nExtra)+uint32(1)-uint32(1))*int64(szPage+int32(24)) > (*TWal)(unsafe.Pointer(pWal)).FmxWalSize {
			sz = int64(32) + int64(iFrame+uint32(nExtra)+uint32(1)-uint32(1))*int64(szPage+int32(24))
		}
		_walLimitSize(tls, pWal, sz)
		(*TWal)(unsafe.Pointer(pWal)).FtruncateOnCommit = uint8(0)
	}
	iFrame = (*TWal)(unsafe.Pointer(pWal)).Fhdr.FmxFrame
	p = pList
	for {
		if !(p != 0 && rc == SQLITE_OK) {
			break
		}
		if int32((*TPgHdr)(unsafe.Pointer(p)).Fflags)&64 == 0 {
			goto _6
		}
		iFrame = iFrame + 1
		rc = _walIndexAppend(tls, pWal, iFrame, (*TPgHdr)(unsafe.Pointer(p)).Fpgno)
		goto _6
	_6:
		;
		p = (*TPgHdr)(unsafe.Pointer(p)).FpDirty
	}
	for rc == SQLITE_OK && nExtra > 0 {
		iFrame = iFrame + 1
		nExtra = nExtra - 1
		rc = _walIndexAppend(tls, pWal, iFrame, (*TPgHdr)(unsafe.Pointer(pLast)).Fpgno)
	}
	if rc == SQLITE_OK {
		(*TWal)(unsafe.Pointer(pWal)).Fhdr.FszPage = uint16(szPage&int32(65280) | szPage>>int32(16))
		(*TWal)(unsafe.Pointer(pWal)).Fhdr.FmxFrame = iFrame
		if isCommit != 0 {
			(*TWal)(unsafe.Pointer(pWal)).Fhdr.FiChange = (*TWal)(unsafe.Pointer(pWal)).Fhdr.FiChange + 1
			(*TWal)(unsafe.Pointer(pWal)).Fhdr.FnPage = nTruncate
		}
		if isCommit != 0 {
			_walIndexWriteHdr(tls, pWal)
			(*TWal)(unsafe.Pointer(pWal)).FiCallback = iFrame
		}
	}
	return rc
}

func _walIndexAppend(tls *libc.TLS, pWal uintptr, iFrame Tu32, iPage Tu32) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var iKey, idx, nByte, nCollide, rc, v2 int32
	var _ TWalHashLoc
	rc = _walHashGet(tls, pWal, _walFramePage(tls, iFrame), bp)
	if rc == SQLITE_OK {
		idx = int32(iFrame - (*(*TWalHashLoc)(unsafe.Pointer(bp))).FiZero)
		if idx == 1 {
			nByte = int32(int64((*(*TWalHashLoc)(unsafe.Pointer(bp))).FaHash+uintptr(16384)) - int64((*(*TWalHashLoc)(unsafe.Pointer(bp))).FaPgno))
			libc.X__builtin___memset_chk(tls, (*(*TWalHashLoc)(unsafe.Pointer(bp))).FaPgno, 0, uint64(nByte), ^t__predefined_size_t(0))
		}
		if *(*Tu32)(unsafe.Pointer((*(*TWalHashLoc)(unsafe.Pointer(bp))).FaPgno + uintptr(idx-1)*4)) != 0 {
			_walCleanupHash(tls, pWal)
		}
		nCollide = idx
		iKey = _walHash(tls, iPage)
		for {
			if !(*(*Tht_slot)(unsafe.Pointer((*(*TWalHashLoc)(unsafe.Pointer(bp))).FaHash + uintptr(iKey)*2)) != 0) {
				break
			}
			v2 = nCollide
			nCollide = nCollide - 1
			if v2 == 0 {
				return _sqlite3CorruptError(tls, int32(68449))
			}
			goto _1
		_1:
			;
			iKey = _walNextHash(tls, iKey)
		}
		*(*Tu32)(unsafe.Pointer((*(*TWalHashLoc)(unsafe.Pointer(bp))).FaPgno + uintptr((idx-1)&int32(4095))*4)) = iPage
		libc.AtomicStoreNUint16((*(*TWalHashLoc)(unsafe.Pointer(bp))).FaHash+uintptr(iKey)*2, uint16(idx), int32(0))
	}
	return rc
}

func _walIndexPageRealloc(tls *libc.TLS, pWal uintptr, iPage int32, ppPage uintptr) (r int32) {
	var apNew, v1 uintptr
	var nByte Tsqlite3_int64
	var rc int32
	rc = SQLITE_OK
	if (*TWal)(unsafe.Pointer(pWal)).FnWiData <= iPage {
		nByte = int64(uint64(8) * uint64(int64(1)+int64(iPage)))
		apNew = _sqlite3Realloc(tls, (*TWal)(unsafe.Pointer(pWal)).FapWiData, uint64(nByte))
		if !(apNew != 0) {
			*(*uintptr)(unsafe.Pointer(ppPage)) = uintptr(0)
			return int32(SQLITE_NOMEM)
		}
		libc.X__builtin___memset_chk(tls, apNew+uintptr((*TWal)(unsafe.Pointer(pWal)).FnWiData)*8, 0, uint64(8)*uint64(iPage+int32(1)-(*TWal)(unsafe.Pointer(pWal)).FnWiData), ^t__predefined_size_t(0))
		(*TWal)(unsafe.Pointer(pWal)).FapWiData = apNew
		(*TWal)(unsafe.Pointer(pWal)).FnWiData = iPage + 1
	}
	if int32((*TWal)(unsafe.Pointer(pWal)).FexclusiveMode) == 2 {
		*(*uintptr)(unsafe.Pointer((*TWal)(unsafe.Pointer(pWal)).FapWiData + uintptr(iPage)*8)) = _sqlite3MallocZero(tls, uint64(32768))
		if !(*(*uintptr)(unsafe.Pointer((*TWal)(unsafe.Pointer(pWal)).FapWiData + uintptr(iPage)*8)) != 0) {
			rc = int32(SQLITE_NOMEM)
		}
	} else {
		rc = _sqlite3OsShmMap(tls, (*TWal)(unsafe.Pointer(pWal)).FpDbFd, iPage, int32(32768), int32((*TWal)(unsafe.Pointer(pWal)).FwriteLock), (*TWal)(unsafe.Pointer(pWal)).FapWiData+uintptr(iPage)*8)
		if rc == SQLITE_OK {
			if iPage > 0 && _sqlite3FaultSim(tls, int32(600)) != 0 {
				rc = int32(SQLITE_NOMEM)
			}
		} else {
			if rc&255 == 8 {
				v1 = pWal + 66
				*(*Tu8)(unsafe.Pointer(v1)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v1))) | int32(2))
				if rc == 8 {
					rc = SQLITE_OK
				}
			}
		}
	}
	*(*uintptr)(unsafe.Pointer(ppPage)) = *(*uintptr)(unsafe.Pointer((*TWal)(unsafe.Pointer(pWal)).FapWiData + uintptr(iPage)*8))
	return rc
}

func _walIndexRecover(tls *libc.TLS, pWal uintptr) (r int32) {
	bp := tls.Alloc(80)
	defer tls.Free(80)
	var aData, aFrame, aPrivate, pInfo uintptr
	var aFrameCksum [2]Tu32
	var i, iLock, isValid, rc, szFrame, szPage int32
	var iFirst, iFrame, iLast, iLastFrame, iPg, magic, nHdr, nHdr32, nTruncate, pgno, version Tu32
	var iOffset Ti64
	var v2, v3 uint64
	var _ [32]Tu8
	var _ uintptr
	var _ Ti64
	aFrameCksum = [2]Tu32{}
	iLock = int32(WAL_ALL_BUT_WRITE) + int32((*TWal)(unsafe.Pointer(pWal)).FckptLock)
	rc = _walLockExclusive(tls, pWal, iLock, int32(3)-iLock)
	if rc != 0 {
		return rc
	}
	*(*[48]byte)(unsafe.Pointer(pWal + 72)) = [48]byte{}
	rc = _sqlite3OsFileSize(tls, (*TWal)(unsafe.Pointer(pWal)).FpWalFd, bp)
	if rc != SQLITE_OK {
		goto recovery_error
	}
	if *(*Ti64)(unsafe.Pointer(bp)) > 32 {
		aPrivate = uintptr(0)
		aFrame = uintptr(0)
		rc = _sqlite3OsRead(tls, (*TWal)(unsafe.Pointer(pWal)).FpWalFd, bp+8, int32(WAL_HDRSIZE), 0)
		if rc != SQLITE_OK {
			goto recovery_error
		}
		magic = _sqlite3Get4byte(tls, unsafe.Pointer(bp+8))
		szPage = int32(_sqlite3Get4byte(tls, unsafe.Pointer(bp+16)))
		if magic&4294967294 != 931071618 || szPage&(szPage-1) != 0 || szPage > 65536 || szPage < 512 {
			goto finished
		}
		(*TWal)(unsafe.Pointer(pWal)).Fhdr.FbigEndCksum = uint8(magic & uint32(1))
		(*TWal)(unsafe.Pointer(pWal)).FszPage = uint32(szPage)
		(*TWal)(unsafe.Pointer(pWal)).FnCkpt = _sqlite3Get4byte(tls, unsafe.Pointer(bp+20))
		libc.X__builtin___memcpy_chk(tls, pWal+72+32, bp+8+16, uint64(8), ^t__predefined_size_t(0))
		_walChecksumBytes(tls, libc.BoolInt32(int32((*TWal)(unsafe.Pointer(pWal)).Fhdr.FbigEndCksum) == SQLITE_BIGENDIAN), bp+8, int32(24), uintptr(0), unsafe.Pointer(pWal+72+24))
		if *(*Tu32)(unsafe.Pointer(pWal + 72 + 24)) != _sqlite3Get4byte(tls, unsafe.Pointer(bp+32)) || *(*Tu32)(unsafe.Pointer(pWal + 72 + 24 + 1*4)) != _sqlite3Get4byte(tls, unsafe.Pointer(bp+36)) {
			goto finished
		}
		version = _sqlite3Get4byte(tls, unsafe.Pointer(bp+12))
		if version != 3007000 {
			rc = _sqlite3CantopenError(tls, int32(68581))
			goto finished
		}
		szFrame = szPage + 24
		aFrame = Xsqlite3_malloc64(tls, uint64(uint64(szFrame)+uint64(32768)))
		(*TWal)(unsafe.Pointer(pWal)).FpFree = aFrame
		if !(aFrame != 0) {
			rc = int32(SQLITE_NOMEM)
			goto recovery_error
		}
		aData = aFrame + 24
		aPrivate = aData + uintptr(szPage)
		iLastFrame = uint32((*(*Ti64)(unsafe.Pointer(bp)) - 32) / int64(szFrame))
		iPg = uint32(0)
		for {
			if !(iPg <= uint32(_walFramePage(tls, iLastFrame))) {
				break
			}
			if uint64(iLastFrame) < uint64(4096)-uint64(136)/uint64(4)+uint64(iPg*4096) {
				v2 = uint64(iLastFrame)
			} else {
				v2 = uint64(4096) - uint64(136)/uint64(4) + uint64(iPg*4096)
			}
			iLast = uint32(v2)
			if iPg == 0 {
				v3 = uint64(0)
			} else {
				v3 = uint64(4096) - uint64(136)/uint64(4) + uint64((iPg-1)*4096)
			}
			iFirst = uint32(uint64(1) + v3)
			rc = _walIndexPage(tls, pWal, int32(iPg), bp+40)
			if *(*uintptr)(unsafe.Pointer(bp + 40)) == 0 {
				break
			}
			(*TWal)(unsafe.Pointer(pWal)).FiWiPg = int32(iPg)
			(*TWal)(unsafe.Pointer(pWal)).FpWiValue = *(*uintptr)(unsafe.Pointer(bp + 40))
			*(*uintptr)(unsafe.Pointer((*TWal)(unsafe.Pointer(pWal)).FapWiData + uintptr(iPg)*8)) = aPrivate
			iFrame = iFirst
			for {
				if !(iFrame <= iLast) {
					break
				}
				iOffset = int64(32) + int64(iFrame-uint32(1))*int64(szPage+int32(24))
				rc = _sqlite3OsRead(tls, (*TWal)(unsafe.Pointer(pWal)).FpWalFd, aFrame, szFrame, iOffset)
				if rc != SQLITE_OK {
					break
				}
				isValid = _walDecodeFrame(tls, pWal, unsafe.Pointer(&pgno), unsafe.Pointer(&nTruncate), aData, aFrame)
				if !(isValid != 0) {
					break
				}
				rc = _walIndexAppend(tls, pWal, iFrame, pgno)
				if rc != SQLITE_OK {
					break
				}
				if nTruncate != 0 {
					(*TWal)(unsafe.Pointer(pWal)).Fhdr.FmxFrame = iFrame
					(*TWal)(unsafe.Pointer(pWal)).Fhdr.FnPage = nTruncate
					(*TWal)(unsafe.Pointer(pWal)).Fhdr.FszPage = uint16(szPage&int32(65280) | szPage>>int32(16))
					aFrameCksum[0] = *(*Tu32)(unsafe.Pointer(pWal + 72 + 24))
					aFrameCksum[int32(1)] = *(*Tu32)(unsafe.Pointer(pWal + 72 + 24 + 1*4))
				}
				goto _4
			_4:
				;
				iFrame = iFrame + 1
			}
			*(*uintptr)(unsafe.Pointer((*TWal)(unsafe.Pointer(pWal)).FapWiData + uintptr(iPg)*8)) = *(*uintptr)(unsafe.Pointer(bp + 40))
			(*TWal)(unsafe.Pointer(pWal)).FiWiPg = 0
			(*TWal)(unsafe.Pointer(pWal)).FpWiValue = uintptr(0)
			if iPg == 0 {
				v2 = uint64(136)
			} else {
				v2 = uint64(0)
			}
			nHdr = uint32(v2)
			nHdr32 = uint32(uint64(nHdr) / 4)
			libc.X__builtin___memcpy_chk(tls, *(*uintptr)(unsafe.Pointer(bp + 40))+uintptr(nHdr32)*4, aPrivate+uintptr(nHdr32)*4, uint64(32768)-uint64(nHdr), ^t__predefined_size_t(0))
			_modernc_seh_inject(tls, pWal)
			if iFrame <= iLast {
				break
			}
			goto _1
		_1:
			;
			iPg = iPg + 1
		}
		(*TWal)(unsafe.Pointer(pWal)).FpFree = uintptr(0)
		Xsqlite3_free(tls, aFrame)
	}
	goto finished
finished:
	;
	if rc == SQLITE_OK {
		*(*Tu32)(unsafe.Pointer(pWal + 72 + 24)) = aFrameCksum[0]
		*(*Tu32)(unsafe.Pointer(pWal + 72 + 24 + 1*4)) = aFrameCksum[int32(1)]
		_walIndexWriteHdr(tls, pWal)
		pInfo = _walCkptInfo(tls, pWal)
		(*TWalCkptInfo)(unsafe.Pointer(pInfo)).FnBackfill = uint32(0)
		(*TWalCkptInfo)(unsafe.Pointer(pInfo)).FnBackfillAttempted = (*TWal)(unsafe.Pointer(pWal)).Fhdr.FmxFrame
		*(*Tu32)(unsafe.Pointer(pInfo + 4)) = uint32(0)
		i = int32(1)
		for {
			if !(i < int32(5)) {
				break
			}
			rc = _walLockExclusive(tls, pWal, int32(3)+i, int32(1))
			if rc == SQLITE_OK {
				if i == 1 && (*TWal)(unsafe.Pointer(pWal)).Fhdr.FmxFrame != 0 {
					*(*Tu32)(unsafe.Pointer(pInfo + 4 + uintptr(i)*4)) = (*TWal)(unsafe.Pointer(pWal)).Fhdr.FmxFrame
				} else {
					*(*Tu32)(unsafe.Pointer(pInfo + 4 + uintptr(i)*4)) = uint32(READMARK_NOT_USED)
				}
				_modernc_seh_inject(tls, pWal)
				_walUnlockExclusive(tls, pWal, int32(3)+i, int32(1))
			} else {
				if rc != 5 {
					goto recovery_error
				}
			}
			goto _6
		_6:
			;
			i = i + 1
		}
		if (*TWal)(unsafe.Pointer(pWal)).Fhdr.FnPage != 0 {
			Xsqlite3_log(tls, int32(283), __ccgo_ts+4638, libc.VaList(bp+56, (*TWal)(unsafe.Pointer(pWal)).Fhdr.FmxFrame, (*TWal)(unsafe.Pointer(pWal)).FzWalName))
		}
	}
	goto recovery_error
recovery_error:
	;
	_walUnlockExclusive(tls, pWal, iLock, int32(3)-iLock)
	return rc
}

func _walIndexTryHdr(tls *libc.TLS, pWal uintptr, pChanged unsafe.Pointer) (r int32) {
	bp := tls.Alloc(96)
	defer tls.Free(96)
	var aCksum [2]Tu32
	var aHdr uintptr
	var _ TWalIndexHdr
	var _ TWalIndexHdr
	aHdr = _walIndexHdr(tls, pWal)
	libc.X__builtin___memcpy_chk(tls, bp, aHdr, uint64(48), ^t__predefined_size_t(0))
	_walShmBarrier(tls, pWal)
	libc.X__builtin___memcpy_chk(tls, bp+48, aHdr+1*48, uint64(48), ^t__predefined_size_t(0))
	if libc.Xmemcmp(tls, bp, bp+48, uint64(48)) != 0 {
		return int32(1)
	}
	if int32((*(*TWalIndexHdr)(unsafe.Pointer(bp))).FisInit) == 0 {
		return int32(1)
	}
	_walChecksumBytes(tls, int32(1), bp, int32(40), uintptr(0), unsafe.Pointer(&aCksum))
	if aCksum[0] != *(*Tu32)(unsafe.Pointer(bp + 40)) || aCksum[int32(1)] != *(*Tu32)(unsafe.Pointer(bp + 40 + 1*4)) {
		return int32(1)
	}
	if libc.Xmemcmp(tls, pWal+72, bp, uint64(48)) != 0 {
		*(*int32)(pChanged) = int32(1)
		libc.X__builtin___memcpy_chk(tls, pWal+72, bp, uint64(48), ^t__predefined_size_t(0))
		(*TWal)(unsafe.Pointer(pWal)).FszPage = uint32(int32((*TWal)(unsafe.Pointer(pWal)).Fhdr.FszPage)&65024 + int32((*TWal)(unsafe.Pointer(pWal)).Fhdr.FszPage)&1<<16)
	}
	return 0
}

func _walIndexWriteHdr(tls *libc.TLS, pWal uintptr) {
	var aHdr uintptr
	var nCksum int32
	aHdr = _walIndexHdr(tls, pWal)
	nCksum = int32(40)
	(*TWal)(unsafe.Pointer(pWal)).Fhdr.FisInit = uint8(1)
	(*TWal)(unsafe.Pointer(pWal)).Fhdr.FiVersion = uint32(WALINDEX_MAX_VERSION)
	_walChecksumBytes(tls, int32(1), pWal+72, nCksum, uintptr(0), unsafe.Pointer(pWal+72+40))
	libc.X__builtin___memcpy_chk(tls, aHdr+1*48, pWal+72, uint64(48), ^t__predefined_size_t(0))
	_walShmBarrier(tls, pWal)
	libc.X__builtin___memcpy_chk(tls, aHdr, pWal+72, uint64(48), ^t__predefined_size_t(0))
}

func _walIteratorInit(tls *libc.TLS, pWal uintptr, nBackfill Tu32, pp unsafe.Pointer) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var aIndex, aPagemap, aTmp, p uintptr
	var eAlg, i, iFirstPage, iLastPage, j, nEntry, nSegment, rc int32
	var iLast, iZero, pgno Tu32
	var nByte, nExtra Tsqlite3_int64
	var v1 uint64
	var v2 uint32
	var _ TWalHashLoc
	aTmp = uintptr(0)
	rc = SQLITE_OK
	iLast = (*TWal)(unsafe.Pointer(pWal)).Fhdr.FmxFrame
	iFirstPage = _walFramePage(tls, nBackfill+1)
	iLastPage = _walFramePage(tls, iLast)
	if iFirstPage != 0 {
		v1 = uint64(4096) - uint64(136)/uint64(4) + uint64((iFirstPage-1)*4096)
	} else {
		v1 = uint64(0)
	}
	iZero = uint32(v1)
	if uint64(iLast-iZero)*2 > uint64((*TWal)(unsafe.Pointer(pWal)).Fhdr.FnPage)*4 {
		nSegment = int32(1)
		eAlg = int32(2)
		nByte = int64(uint64(16) + uint64(nSegment)*32 + uint64((*TWal)(unsafe.Pointer(pWal)).Fhdr.FnPage)*4)
		nExtra = 0
	} else {
		nSegment = iLastPage - iFirstPage + 1
		eAlg = int32(1)
		nByte = int64(uint64(16) + uint64(nSegment)*32 + uint64(iLast-iZero)*2)
		if iLast > 4096 {
			v2 = uint32(HASHTABLE_NPAGE)
		} else {
			v2 = iLast
		}
		nExtra = int64(uint64(2) * uint64(v2))
	}
	p = Xsqlite3_malloc64(tls, uint64(nByte+nExtra))
	if !(p != 0) {
		return int32(SQLITE_NOMEM)
	}
	libc.X__builtin___memset_chk(tls, p, 0, uint64(nByte), ^t__predefined_size_t(0))
	(*TWalIterator)(unsafe.Pointer(p)).FnSegment = nSegment
	if eAlg == 2 {
		(*TWalIterator)(unsafe.Pointer(p)).FnPagemap = (*TWal)(unsafe.Pointer(pWal)).Fhdr.FnPage
		(*(*TWalSegment)(unsafe.Pointer(p + 16))).FaPgno = p + 16 + 1*32 - uintptr(1)*4
	} else {
		aTmp = p + uintptr(nByte)
	}
	(*TWal)(unsafe.Pointer(pWal)).FpFree = p
	i = iFirstPage
	for {
		if !(rc == SQLITE_OK && i <= iLastPage) {
			break
		}
		rc = _walHashGet(tls, pWal, i, bp)
		if rc == SQLITE_OK {
			if i == iLastPage {
				nEntry = int32(iLast - (*(*TWalHashLoc)(unsafe.Pointer(bp))).FiZero)
			} else {
				nEntry = int32((int64((*(*TWalHashLoc)(unsafe.Pointer(bp))).FaHash) - int64((*(*TWalHashLoc)(unsafe.Pointer(bp))).FaPgno)) / 4)
			}
			if eAlg == 2 {
				aPagemap = (*(*TWalSegment)(unsafe.Pointer(p + 16))).FaPgno
				j = 0
				for {
					if !(j < nEntry) {
						break
					}
					pgno = *(*Tu32)(unsafe.Pointer((*(*TWalHashLoc)(unsafe.Pointer(bp))).FaPgno + uintptr(j)*4))
					if pgno <= (*TWalIterator)(unsafe.Pointer(p)).FnPagemap {
						*(*Tu32)(unsafe.Pointer(aPagemap + uintptr(pgno)*4)) = (*(*TWalHashLoc)(unsafe.Pointer(bp))).FiZero + uint32(j) + 1
					}
					goto _4
				_4:
					;
					j = j + 1
				}
			} else {
				aIndex = p + 16 + uintptr((*TWalIterator)(unsafe.Pointer(p)).FnSegment)*32 + uintptr((*(*TWalHashLoc)(unsafe.Pointer(bp))).FiZero-iZero)*2
				(*(*TWalHashLoc)(unsafe.Pointer(bp))).FiZero = (*(*TWalHashLoc)(unsafe.Pointer(bp))).FiZero + 1
				j = 0
				for {
					if !(j < nEntry) {
						break
					}
					*(*Tht_slot)(unsafe.Pointer(aIndex + uintptr(j)*2)) = uint16(j)
					goto _5
				_5:
					;
					j = j + 1
				}
				_walMergesort(tls, (*(*TWalHashLoc)(unsafe.Pointer(bp))).FaPgno, aTmp, aIndex, unsafe.Pointer(&nEntry))
				(*(*TWalSegment)(unsafe.Pointer(p + 16 + uintptr(i-iFirstPage)*32))).FiZero = int32((*(*TWalHashLoc)(unsafe.Pointer(bp))).FiZero)
				(*(*TWalSegment)(unsafe.Pointer(p + 16 + uintptr(i-iFirstPage)*32))).FnEntry = nEntry
				(*(*TWalSegment)(unsafe.Pointer(p + 16 + uintptr(i-iFirstPage)*32))).FaIndex = aIndex
				(*(*TWalSegment)(unsafe.Pointer(p + 16 + uintptr(i-iFirstPage)*32))).FaPgno = (*(*TWalHashLoc)(unsafe.Pointer(bp))).FaPgno
			}
		}
		goto _3
	_3:
		;
		i = i + 1
	}
	if rc != SQLITE_OK {
		(*TWal)(unsafe.Pointer(pWal)).FpFree = uintptr(0)
		_walIteratorFree(tls, p)
		p = uintptr(0)
	}
	*(*uintptr)(pp) = p
	return rc
}

func _walLimitSize(tls *libc.TLS, pWal uintptr, nMax Ti64) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var rx int32
	var _ Ti64
	_sqlite3BeginBenignMalloc(tls)
	rx = _sqlite3OsFileSize(tls, (*TWal)(unsafe.Pointer(pWal)).FpWalFd, bp)
	if rx == SQLITE_OK && *(*Ti64)(unsafe.Pointer(bp)) > nMax {
		rx = _sqlite3OsTruncate(tls, (*TWal)(unsafe.Pointer(pWal)).FpWalFd, nMax)
	}
	_sqlite3EndBenignMalloc(tls)
	if rx != 0 {
		Xsqlite3_log(tls, rx, __ccgo_ts+4675, libc.VaList(bp+16, (*TWal)(unsafe.Pointer(pWal)).FzWalName))
	}
}

func _walMerge(tls *libc.TLS, aContent uintptr, aLeft uintptr, nLeft int32, paRight unsafe.Pointer, pnRight unsafe.Pointer, aTmp uintptr) {
	var aRight uintptr
	var dbpage TPgno
	var iLeft, iOut, iRight, nRight, v1 int32
	var logpage Tht_slot
	iLeft = 0
	iRight = 0
	iOut = 0
	nRight = *(*int32)(pnRight)
	aRight = *(*uintptr)(paRight)
	for iRight < nRight || iLeft < nLeft {
		if iLeft < nLeft && (iRight >= nRight || *(*Tu32)(unsafe.Pointer(aContent + uintptr(*(*Tht_slot)(unsafe.Pointer(aLeft + uintptr(iLeft)*2)))*4)) < *(*Tu32)(unsafe.Pointer(aContent + uintptr(*(*Tht_slot)(unsafe.Pointer(aRight + uintptr(iRight)*2)))*4))) {
			v1 = iLeft
			iLeft = iLeft + 1
			logpage = *(*Tht_slot)(unsafe.Pointer(aLeft + uintptr(v1)*2))
		} else {
			v1 = iRight
			iRight = iRight + 1
			logpage = *(*Tht_slot)(unsafe.Pointer(aRight + uintptr(v1)*2))
		}
		dbpage = *(*Tu32)(unsafe.Pointer(aContent + uintptr(logpage)*4))
		v1 = iOut
		iOut = iOut + 1
		*(*Tht_slot)(unsafe.Pointer(aTmp + uintptr(v1)*2)) = logpage
		if iLeft < nLeft && *(*Tu32)(unsafe.Pointer(aContent + uintptr(*(*Tht_slot)(unsafe.Pointer(aLeft + uintptr(iLeft)*2)))*4)) == dbpage {
			iLeft = iLeft + 1
		}
	}
	*(*uintptr)(paRight) = aLeft
	*(*int32)(pnRight) = iOut
	libc.X__builtin___memcpy_chk(tls, aLeft, aTmp, uint64(2)*uint64(iOut), ^t__predefined_size_t(0))
}

func _walMergesort(tls *libc.TLS, aContent uintptr, aBuffer uintptr, aList uintptr, pnList unsafe.Pointer) {
	bp := tls.Alloc(208)
	defer tls.Free(208)
	var aMerge, p, p1 uintptr
	var iList, nList, nMerge int32
	var iSub Tu32
	var _ [13]struct {
		FnList int32
		FaList uintptr
	}
	nList = *(*int32)(pnList)
	nMerge = 0
	aMerge = uintptr(0)
	iSub = uint32(0)
	*(*[208]byte)(unsafe.Pointer(bp)) = [208]byte{}
	iList = 0
	for {
		if !(iList < nList) {
			break
		}
		nMerge = int32(1)
		aMerge = aList + uintptr(iList)*2
		iSub = uint32(0)
		for {
			if !(iList&(int32(1)<<iSub) != 0) {
				break
			}
			p = bp + uintptr(iSub)*16
			_walMerge(tls, aContent, (*struct {
				FnList int32
				FaList uintptr
			})(unsafe.Pointer(p)).FaList, (*struct {
				FnList int32
				FaList uintptr
			})(unsafe.Pointer(p)).FnList, unsafe.Pointer(&aMerge), unsafe.Pointer(&nMerge), aBuffer)
			goto _2
		_2:
			;
			iSub = iSub + 1
		}
		(*(*[13]struct {
			FnList int32
			FaList uintptr
		})(unsafe.Pointer(bp)))[iSub].FaList = aMerge
		(*(*[13]struct {
			FnList int32
			FaList uintptr
		})(unsafe.Pointer(bp)))[iSub].FnList = nMerge
		goto _1
	_1:
		;
		iList = iList + 1
	}
	iSub = iSub + 1
	for {
		if !(iSub < uint32(int32(uint64(208)/uint64(16)))) {
			break
		}
		if nList&(int32(1)<<iSub) != 0 {
			p1 = bp + uintptr(iSub)*16
			_walMerge(tls, aContent, (*struct {
				FnList int32
				FaList uintptr
			})(unsafe.Pointer(p1)).FaList, (*struct {
				FnList int32
				FaList uintptr
			})(unsafe.Pointer(p1)).FnList, unsafe.Pointer(&aMerge), unsafe.Pointer(&nMerge), aBuffer)
		}
		goto _3
	_3:
		;
		iSub = iSub + 1
	}
	*(*int32)(pnList) = nMerge
}

func _walRestartHdr(tls *libc.TLS, pWal uintptr, _salt1 Tu32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	*(*Tu32)(unsafe.Pointer(bp)) = _salt1
	var aSalt, pInfo uintptr
	var i int32
	pInfo = _walCkptInfo(tls, pWal)
	aSalt = pWal + 72 + 32
	(*TWal)(unsafe.Pointer(pWal)).FnCkpt = (*TWal)(unsafe.Pointer(pWal)).FnCkpt + 1
	(*TWal)(unsafe.Pointer(pWal)).Fhdr.FmxFrame = uint32(0)
	_sqlite3Put4byte(tls, unsafe.Pointer(aSalt), uint32(1)+_sqlite3Get4byte(tls, unsafe.Pointer(aSalt)))
	libc.X__builtin___memcpy_chk(tls, pWal+72+32+1*4, bp, uint64(4), ^t__predefined_size_t(0))
	_walIndexWriteHdr(tls, pWal)
	libc.AtomicStoreNUint32(pInfo, uint32(0), int32(0))
	(*TWalCkptInfo)(unsafe.Pointer(pInfo)).FnBackfillAttempted = uint32(0)
	*(*Tu32)(unsafe.Pointer(pInfo + 4 + 1*4)) = uint32(0)
	i = int32(2)
	for {
		if !(i < int32(5)) {
			break
		}
		*(*Tu32)(unsafe.Pointer(pInfo + 4 + uintptr(i)*4)) = uint32(READMARK_NOT_USED)
		goto _1
	_1:
		;
		i = i + 1
	}
}

type t__darwin_ino64_t = uint64

type t__darwin_time_t = int64

func _unixFullPathname(tls *libc.TLS, pVfs uintptr, zPath uintptr, nOut int32, zOut uintptr) (r int32) {
	bp := tls.Alloc(1056)
	defer tls.Free(1056)
	var _ TDbPath
	var _ [1026]int8
	_ = pVfs
	(*(*TDbPath)(unsafe.Pointer(bp))).Frc = 0
	(*(*TDbPath)(unsafe.Pointer(bp))).FnUsed = 0
	(*(*TDbPath)(unsafe.Pointer(bp))).FnSymlink = 0
	(*(*TDbPath)(unsafe.Pointer(bp))).FnOut = nOut
	(*(*TDbPath)(unsafe.Pointer(bp))).FzOut = zOut
	if int32(*(*int8)(unsafe.Pointer(zPath))) != 47 {
		if (*(*func(*libc.TLS, uintptr, Tsize_t) uintptr)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(3)].FpCurrent})))(tls, bp+24, uint64(1024)) == 0 {
			return _unixLogErrorAtLine(tls, _sqlite3CantopenError(tls, int32(47830)), __ccgo_ts+3572, zPath, int32(47830))
		}
		_appendAllPathElements(tls, bp, bp+24)
	}
	_appendAllPathElements(tls, bp, zPath)
	*(*int8)(unsafe.Pointer(zOut + uintptr((*(*TDbPath)(unsafe.Pointer(bp))).FnUsed))) = 0
	if (*(*TDbPath)(unsafe.Pointer(bp))).Frc != 0 || (*(*TDbPath)(unsafe.Pointer(bp))).FnUsed < 2 {
		return _sqlite3CantopenError(tls, int32(47836))
	}
	if (*(*TDbPath)(unsafe.Pointer(bp))).FnSymlink != 0 {
		return int32(512)
	}
	return SQLITE_OK
}

func _dotlockLock(tls *libc.TLS, id uintptr, eFileLock int32) (r int32) {
	var pFile, zLockFile uintptr
	var rc, tErrno int32
	pFile = id
	zLockFile = (*TunixFile)(unsafe.Pointer(pFile)).FlockingContext
	rc = SQLITE_OK
	if int32((*TunixFile)(unsafe.Pointer(pFile)).FeFileLock) > NO_LOCK {
		(*TunixFile)(unsafe.Pointer(pFile)).FeFileLock = uint8(eFileLock)
		libc.Xutimes(tls, zLockFile, uintptr(0))
		return SQLITE_OK
	}
	rc = (*(*func(*libc.TLS, uintptr, Tmode_t) int32)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(18)].FpCurrent})))(tls, zLockFile, uint16(0777))
	if rc < 0 {
		tErrno = *(*int32)(unsafe.Pointer(libc.X__error(tls)))
		if int32(EEXIST) == tErrno {
			rc = int32(SQLITE_BUSY)
		} else {
			rc = _sqliteErrorFromPosixError(tls, tErrno, int32(3850))
			if rc != 5 {
				_storeLastErrno(tls, pFile, tErrno)
			}
		}
		return rc
	}
	(*TunixFile)(unsafe.Pointer(pFile)).FeFileLock = uint8(eFileLock)
	return rc
}

func _dotlockUnlock(tls *libc.TLS, id uintptr, eFileLock int32) (r int32) {
	var pFile, zLockFile uintptr
	var rc, tErrno int32
	pFile = id
	zLockFile = (*TunixFile)(unsafe.Pointer(pFile)).FlockingContext
	if int32((*TunixFile)(unsafe.Pointer(pFile)).FeFileLock) == eFileLock {
		return SQLITE_OK
	}
	if eFileLock == 1 {
		(*TunixFile)(unsafe.Pointer(pFile)).FeFileLock = uint8(SHARED_LOCK)
		return SQLITE_OK
	}
	rc = (*(*func(*libc.TLS, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(19)].FpCurrent})))(tls, zLockFile)
	if rc < 0 {
		tErrno = *(*int32)(unsafe.Pointer(libc.X__error(tls)))
		if tErrno == 2 {
			rc = SQLITE_OK
		} else {
			rc = int32(2058)
			_storeLastErrno(tls, pFile, tErrno)
		}
		return rc
	}
	(*TunixFile)(unsafe.Pointer(pFile)).FeFileLock = uint8(NO_LOCK)
	return SQLITE_OK
}

func _robust_close(tls *libc.TLS, pFile uintptr, h int32, lineno int32) {
	var v1 uintptr
	if (*(*func(*libc.TLS, int32) int32)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(1)].FpCurrent})))(tls, h) != 0 {
		if pFile != 0 {
			v1 = (*TunixFile)(unsafe.Pointer(pFile)).FzPath
		} else {
			v1 = uintptr(0)
		}
		_unixLogErrorAtLine(tls, int32(4106), __ccgo_ts+3559, v1, lineno)
	}
}

func _robust_ftruncate(tls *libc.TLS, h int32, sz Tsqlite3_int64) (r int32) {
	var rc int32
	for cond := true; cond; cond = rc < 0 && *(*int32)(unsafe.Pointer(libc.X__error(tls))) == 4 {
		rc = (*(*func(*libc.TLS, int32, Toff_t) int32)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(6)].FpCurrent})))(tls, h, sz)
	}
	return rc
}

func _unixLogErrorAtLine(tls *libc.TLS, errcode int32, zFunc uintptr, zPath uintptr, iLine int32) (r int32) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var iErrno int32
	var zErr uintptr
	iErrno = *(*int32)(unsafe.Pointer(libc.X__error(tls)))
	zErr = __ccgo_ts + 1730
	if zPath == 0 {
		zPath = __ccgo_ts + 1730
	}
	Xsqlite3_log(tls, errcode, __ccgo_ts+3817, libc.VaList(bp+8, iLine, iErrno, zFunc, zPath, zErr))
	return errcode
}

func _unixTruncate(tls *libc.TLS, id uintptr, nByte Ti64) (r int32) {
	var pFile uintptr
	var rc int32
	pFile = id
	if (*TunixFile)(unsafe.Pointer(pFile)).FszChunk > 0 {
		nByte = (nByte + int64((*TunixFile)(unsafe.Pointer(pFile)).FszChunk) - 1) / int64((*TunixFile)(unsafe.Pointer(pFile)).FszChunk) * int64((*TunixFile)(unsafe.Pointer(pFile)).FszChunk)
	}
	rc = _robust_ftruncate(tls, (*TunixFile)(unsafe.Pointer(pFile)).Fh, nByte)
	if rc != 0 {
		_storeLastErrno(tls, pFile, *(*int32)(unsafe.Pointer(libc.X__error(tls))))
		return _unixLogErrorAtLine(tls, int32(1546), __ccgo_ts+3590, (*TunixFile)(unsafe.Pointer(pFile)).FzPath, int32(44782))
	} else {
		if nByte < (*TunixFile)(unsafe.Pointer(pFile)).FmmapSize {
			(*TunixFile)(unsafe.Pointer(pFile)).FmmapSize = nByte
		}
		return SQLITE_OK
	}
	return r
}

func _findReusableFd(tls *libc.TLS, zPath uintptr, flags int32) (r uintptr) {
	bp := tls.Alloc(144)
	defer tls.Free(144)
	var pInode, pUnused, pp uintptr
	var _ Tstat
	pUnused = uintptr(0)
	_unixEnterMutex(tls)
	if _inodeList != 0 && 0 == (*(*func(*libc.TLS, uintptr, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(4)].FpCurrent})))(tls, zPath, bp) {
		pInode = _inodeList
		for pInode != 0 && ((*TunixInodeInfo)(unsafe.Pointer(pInode)).FfileId.Fdev != (*(*Tstat)(unsafe.Pointer(bp))).Fst_dev || (*TunixInodeInfo)(unsafe.Pointer(pInode)).FfileId.Fino != (*(*Tstat)(unsafe.Pointer(bp))).Fst_ino) {
			pInode = (*TunixInodeInfo)(unsafe.Pointer(pInode)).FpNext
		}
		if pInode != 0 {
			Xsqlite3_mutex_enter(tls, (*TunixInodeInfo)(unsafe.Pointer(pInode)).FpLockMutex)
			flags = flags & int32(3)
			pp = pInode + 40
			for {
				if !(*(*uintptr)(unsafe.Pointer(pp)) != 0 && (*TUnixUnusedFd)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pp)))).Fflags != flags) {
					break
				}
				goto _1
			_1:
				;
				pp = *(*uintptr)(unsafe.Pointer(pp)) + 8
			}
			pUnused = *(*uintptr)(unsafe.Pointer(pp))
			if pUnused != 0 {
				*(*uintptr)(unsafe.Pointer(pp)) = (*TUnixUnusedFd)(unsafe.Pointer(pUnused)).FpNext
			}
			Xsqlite3_mutex_leave(tls, (*TunixInodeInfo)(unsafe.Pointer(pInode)).FpLockMutex)
		}
	}
	_unixLeaveMutex(tls)
	return pUnused
}

func _fileHasMoved(tls *libc.TLS, pFile uintptr) (r int32) {
	bp := tls.Alloc(144)
	defer tls.Free(144)
	var _ Tstat
	return libc.BoolInt32((*TunixFile)(unsafe.Pointer(pFile)).FpInode != 0 && ((*(*func(*libc.TLS, uintptr, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(4)].FpCurrent})))(tls, (*TunixFile)(unsafe.Pointer(pFile)).FzPath, bp) != 0 || (*(*Tstat)(unsafe.Pointer(bp))).Fst_ino != (*TunixInodeInfo)(unsafe.Pointer((*TunixFile)(unsafe.Pointer(pFile)).FpInode)).FfileId.Fino))
}

func _unixMapfile(tls *libc.TLS, pFd uintptr, nMap Ti64) (r int32) {
	bp := tls.Alloc(144)
	defer tls.Free(144)
	var _ Tstat
	if (*TunixFile)(unsafe.Pointer(pFd)).FnFetchOut > 0 {
		return SQLITE_OK
	}
	if nMap < 0 {
		if (*(*func(*libc.TLS, int32, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(5)].FpCurrent})))(tls, (*TunixFile)(unsafe.Pointer(pFd)).Fh, bp) != 0 {
			return int32(1802)
		}
		nMap = (*(*Tstat)(unsafe.Pointer(bp))).Fst_size
	}
	if nMap > (*TunixFile)(unsafe.Pointer(pFd)).FmmapSizeMax {
		nMap = (*TunixFile)(unsafe.Pointer(pFd)).FmmapSizeMax
	}
	if nMap != (*TunixFile)(unsafe.Pointer(pFd)).FmmapSize {
		_unixRemapfile(tls, pFd, nMap)
	}
	return SQLITE_OK
}

func _unixUnmapfile(tls *libc.TLS, pFd uintptr) {
	if (*TunixFile)(unsafe.Pointer(pFd)).FpMapRegion != 0 {
		(*(*func(*libc.TLS, uintptr, Tsize_t) int32)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(23)].FpCurrent})))(tls, (*TunixFile)(unsafe.Pointer(pFd)).FpMapRegion, uint64((*TunixFile)(unsafe.Pointer(pFd)).FmmapSizeActual))
		(*TunixFile)(unsafe.Pointer(pFd)).FpMapRegion = uintptr(0)
		(*TunixFile)(unsafe.Pointer(pFd)).FmmapSize = 0
		(*TunixFile)(unsafe.Pointer(pFd)).FmmapSizeActual = 0
	}
}

func _unixFetch(tls *libc.TLS, fd uintptr, iOff Ti64, nAmt int32, pp uintptr) (r int32) {
	var nEofBuffer, rc int32
	var pFd uintptr
	pFd = fd
	*(*uintptr)(unsafe.Pointer(pp)) = uintptr(0)
	if (*TunixFile)(unsafe.Pointer(pFd)).FmmapSizeMax > 0 {
		nEofBuffer = int32(256)
		if (*TunixFile)(unsafe.Pointer(pFd)).FpMapRegion == 0 {
			rc = _unixMapfile(tls, pFd, int64(-int32(1)))
			if rc != SQLITE_OK {
				return rc
			}
		}
		if (*TunixFile)(unsafe.Pointer(pFd)).FmmapSize >= iOff+int64(nAmt)+int64(nEofBuffer) {
			*(*uintptr)(unsafe.Pointer(pp)) = (*TunixFile)(unsafe.Pointer(pFd)).FpMapRegion + uintptr(iOff)
			(*TunixFile)(unsafe.Pointer(pFd)).FnFetchOut = (*TunixFile)(unsafe.Pointer(pFd)).FnFetchOut + 1
		}
	}
	return SQLITE_OK
}

func _unixUnfetch(tls *libc.TLS, fd uintptr, iOff Ti64, p uintptr) (r int32) {
	var pFd uintptr
	pFd = fd
	_ = iOff
	if p != 0 {
		(*TunixFile)(unsafe.Pointer(pFd)).FnFetchOut = (*TunixFile)(unsafe.Pointer(pFd)).FnFetchOut - 1
	} else {
		_unixUnmapfile(tls, pFd)
	}
	return SQLITE_OK
}

const PATH_MAX = 1024

func _writeSuperJournal(tls *libc.TLS, pPager uintptr, zSuper uintptr) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var cksum Tu32
	var iHdrOff Ti64
	var nSuper, rc, v2, v3, v5, v7, v9 int32
	var v10, v4, v6, v8 bool
	var _ Ti64
	cksum = uint32(0)
	if !(zSuper != 0) || int32((*TPager)(unsafe.Pointer(pPager)).FjournalMode) == 4 || !((*Tsqlite3_file)(unsafe.Pointer((*TPager)(unsafe.Pointer(pPager)).Fjfd)).FpMethods != uintptr(0)) {
		return SQLITE_OK
	}
	(*TPager)(unsafe.Pointer(pPager)).FsetSuper = uint8(1)
	nSuper = 0
	for {
		if !(*(*int8)(unsafe.Pointer(zSuper + uintptr(nSuper))) != 0) {
			break
		}
		cksum = cksum + uint32(*(*int8)(unsafe.Pointer(zSuper + uintptr(nSuper))))
		goto _1
	_1:
		;
		nSuper = nSuper + 1
	}
	if (*TPager)(unsafe.Pointer(pPager)).FfullSync != 0 {
		(*TPager)(unsafe.Pointer(pPager)).FjournalOff = _journalHdrOffset(tls, pPager)
	}
	iHdrOff = (*TPager)(unsafe.Pointer(pPager)).FjournalOff
	v2 = _write32bits(tls, (*TPager)(unsafe.Pointer(pPager)).Fjfd, iHdrOff, (*TPager)(unsafe.Pointer(pPager)).FlckPgno)
	rc = v2
	if v4 = 0 != v2; !v4 {
		v3 = _sqlite3OsWrite(tls, (*TPager)(unsafe.Pointer(pPager)).Fjfd, zSuper, nSuper, iHdrOff+4)
		rc = v3
	}
	if v6 = v4 || 0 != v3; !v6 {
		v5 = _write32bits(tls, (*TPager)(unsafe.Pointer(pPager)).Fjfd, iHdrOff+4+int64(nSuper), uint32(nSuper))
		rc = v5
	}
	if v8 = v6 || 0 != v5; !v8 {
		v7 = _write32bits(tls, (*TPager)(unsafe.Pointer(pPager)).Fjfd, iHdrOff+4+int64(nSuper)+4, cksum)
		rc = v7
	}
	if v10 = v8 || 0 != v7; !v10 {
		v9 = _sqlite3OsWrite(tls, (*TPager)(unsafe.Pointer(pPager)).Fjfd, uintptr(unsafe.Pointer(&_aJournalMagic)), int32(8), iHdrOff+4+int64(nSuper)+8)
		rc = v9
	}
	if v10 || 0 != v9 {
		return rc
	}
	*(*Ti64)(unsafe.Pointer(pPager + 96)) += int64(nSuper + int32(20))
	v2 = _sqlite3OsFileSize(tls, (*TPager)(unsafe.Pointer(pPager)).Fjfd, bp)
	rc = v2
	if SQLITE_OK == v2 && *(*Ti64)(unsafe.Pointer(bp)) > (*TPager)(unsafe.Pointer(pPager)).FjournalOff {
		rc = _sqlite3OsTruncate(tls, (*TPager)(unsafe.Pointer(pPager)).Fjfd, (*TPager)(unsafe.Pointer(pPager)).FjournalOff)
	}
	return rc
}

func _appendAllPathElements(tls *libc.TLS, pPath uintptr, zPath uintptr) {
	var i, j, v1 int32
	i = 0
	j = 0
	for {
		for *(*int8)(unsafe.Pointer(zPath + uintptr(i))) != 0 && int32(*(*int8)(unsafe.Pointer(zPath + uintptr(i)))) != 47 {
			i = i + 1
		}
		if i > j {
			_appendOnePathElement(tls, pPath, zPath+uintptr(j), i-j)
		}
		j = i + 1
		goto _2
	_2:
		;
		v1 = i
		i = i + 1
		if !(*(*int8)(unsafe.Pointer(zPath + uintptr(v1))) != 0) {
			break
		}
	}
}

func _isNHex(tls *libc.TLS, z uintptr, N int32, pVal unsafe.Pointer) (r int32) {
	var i int32
	var v Tu32
	v = uint32(0)
	i = 0
	for {
		if !(i < N) {
			break
		}
		if !(int32(_sqlite3CtypeMap[uint8(*(*int8)(unsafe.Pointer(z + uintptr(i))))])&int32(8) != 0) {
			return 0
		}
		v = v<<int32(4) + uint32(_sqlite3HexToInt(tls, int32(*(*int8)(unsafe.Pointer(z + uintptr(i))))))
		goto _1
	_1:
		;
		i = i + 1
	}
	*(*Tu32)(pVal) = v
	return int32(1)
}

func _ptrmapPut(tls *libc.TLS, pBt uintptr, key TPgno, eType Tu8, parent TPgno, pRC unsafe.Pointer) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var iPtrmap TPgno
	var offset, rc, v1 int32
	var pPtrmap uintptr
	var _ uintptr
	if *(*int32)(pRC) != 0 {
		return
	}
	if key == 0 {
		*(*int32)(pRC) = _sqlite3CorruptError(tls, int32(74248))
		return
	}
	iPtrmap = _ptrmapPageno(tls, pBt, key)
	rc = _sqlite3PagerGet(tls, (*TBtShared)(unsafe.Pointer(pBt)).FpPager, iPtrmap, bp, 0)
	if rc != SQLITE_OK {
		*(*int32)(pRC) = rc
		return
	}
	if int32(*(*int8)(unsafe.Pointer(_sqlite3PagerGetExtra(tls, *(*uintptr)(unsafe.Pointer(bp)))))) != 0 {
		*(*int32)(pRC) = _sqlite3CorruptError(tls, int32(74261))
		goto ptrmap_exit
	}
	offset = int32(uint32(5) * (key - iPtrmap - uint32(1)))
	if offset < 0 {
		*(*int32)(pRC) = _sqlite3CorruptError(tls, int32(74266))
		goto ptrmap_exit
	}
	pPtrmap = _sqlite3PagerGetData(tls, *(*uintptr)(unsafe.Pointer(bp)))
	if int32(eType) != int32(*(*Tu8)(unsafe.Pointer(pPtrmap + uintptr(offset)))) || _sqlite3Get4byte(tls, unsafe.Pointer(pPtrmap+uintptr(offset+1))) != parent {
		v1 = _sqlite3PagerWrite(tls, *(*uintptr)(unsafe.Pointer(bp)))
		rc = v1
		*(*int32)(pRC) = v1
		if rc == SQLITE_OK {
			*(*Tu8)(unsafe.Pointer(pPtrmap + uintptr(offset))) = eType
			_sqlite3Put4byte(tls, unsafe.Pointer(pPtrmap+uintptr(offset+1)), parent)
		}
	}
	goto ptrmap_exit
ptrmap_exit:
	;
	_sqlite3PagerUnref(tls, *(*uintptr)(unsafe.Pointer(bp)))
}

type Tdev_t = int32

type Tflock = struct {
	Fl_start  Toff_t
	Fl_len    Toff_t
	Fl_pid    Tpid_t
	Fl_type   int16
	Fl_whence int16
}

func _robustFchown(tls *libc.TLS, fd int32, uid Tuid_t, gid Tgid_t) (r int32) {
	var v1 int32
	if (*(*func(*libc.TLS) Tuid_t)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(21)].FpCurrent})))(tls) != 0 {
		v1 = 0
	} else {
		v1 = (*(*func(*libc.TLS, int32, Tuid_t, Tgid_t) int32)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(20)].FpCurrent})))(tls, fd, uid, gid)
	}
	return v1
}

const F_GETLK = 7

const F_SETLK = 8

func _unixFileLock(tls *libc.TLS, pFile uintptr, pLock uintptr) (r int32) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var h, rc int32
	var pInode uintptr
	var _ Tflock
	pInode = (*TunixFile)(unsafe.Pointer(pFile)).FpInode
	h = (*TunixFile)(unsafe.Pointer(pFile)).Fh
	if int32((*TunixFile)(unsafe.Pointer(pFile)).FctrlFlags)&int32(3) == 1 {
		if int32((*TunixInodeInfo)(unsafe.Pointer(pInode)).FbProcessLock) == 0 {
			(*(*Tflock)(unsafe.Pointer(bp))).Fl_whence = SEEK_SET
			(*(*Tflock)(unsafe.Pointer(bp))).Fl_start = int64(_sqlite3PendingByte + int32(2))
			(*(*Tflock)(unsafe.Pointer(bp))).Fl_len = int64(SHARED_SIZE)
			(*(*Tflock)(unsafe.Pointer(bp))).Fl_type = int16(F_WRLCK)
			rc = (*(*func(*libc.TLS, int32, int32, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(7)].FpCurrent})))(tls, h, int32(F_SETLK), libc.VaList(bp+32, bp))
			if rc < 0 {
				return rc
			}
			(*TunixInodeInfo)(unsafe.Pointer(pInode)).FbProcessLock = uint8(1)
			(*TunixInodeInfo)(unsafe.Pointer(pInode)).FnLock = (*TunixInodeInfo)(unsafe.Pointer(pInode)).FnLock + 1
		} else {
			rc = 0
		}
	} else {
		rc = (*(*func(*libc.TLS, int32, int32, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(7)].FpCurrent})))(tls, h, int32(F_SETLK), libc.VaList(bp+32, pLock))
	}
	return rc
}

func _unixShmSystemLock(tls *libc.TLS, pFile uintptr, lockType int32, ofst int32, n int32) (r int32) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var pShmNode uintptr
	var rc, res int32
	var _ Tflock
	rc = SQLITE_OK
	pShmNode = (*TunixInodeInfo)(unsafe.Pointer((*TunixFile)(unsafe.Pointer(pFile)).FpInode)).FpShmNode
	if ofst == int32(128) {
	} else {
	}
	if (*TunixShmNode)(unsafe.Pointer(pShmNode)).FhShm >= 0 {
		(*(*Tflock)(unsafe.Pointer(bp))).Fl_type = int16(lockType)
		(*(*Tflock)(unsafe.Pointer(bp))).Fl_whence = SEEK_SET
		(*(*Tflock)(unsafe.Pointer(bp))).Fl_start = int64(ofst)
		(*(*Tflock)(unsafe.Pointer(bp))).Fl_len = int64(n)
		res = (*(*func(*libc.TLS, int32, int32, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(7)].FpCurrent})))(tls, (*TunixShmNode)(unsafe.Pointer(pShmNode)).FhShm, int32(F_SETLK), libc.VaList(bp+32, bp))
		if res == -int32(1) {
			rc = int32(SQLITE_BUSY)
		}
	}
	return rc
}

const EAGAIN = 35

const ENOLCK = 77

const ETIMEDOUT = 60

const F_WRLCK = 3

const LOCK_UN = 8

type t__int32_t = int32

type t__int64_t = int64

type t__uint32_t = uint32

const F_RDLCK = 1

type Tblksize_t = int32

func _btreeBeginTrans(tls *libc.TLS, p uintptr, wrflag int32, pSchemaVersion unsafe.Pointer) (r int32) {
	var pBlock, pBt, pIter, pPage1, pPager, v1 uintptr
	var rc, v5 int32
	var v6 bool
	pBt = (*TBtree)(unsafe.Pointer(p)).FpBt
	pPager = (*TBtShared)(unsafe.Pointer(pBt)).FpPager
	rc = SQLITE_OK
	_sqlite3BtreeEnter(tls, p)
	if int32((*TBtree)(unsafe.Pointer(p)).FinTrans) == 2 || int32((*TBtree)(unsafe.Pointer(p)).FinTrans) == 1 && !(wrflag != 0) {
		goto trans_begun
	}
	if (*Tsqlite3)(unsafe.Pointer((*TBtree)(unsafe.Pointer(p)).Fdb)).Fflags&33554432 != 0 && int32(_sqlite3PagerIsreadonly(tls, pPager)) == 0 {
		v1 = pBt + 40
		*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) & int32(-2))
	}
	if int32((*TBtShared)(unsafe.Pointer(pBt)).FbtsFlags)&1 != 0 && wrflag != 0 {
		rc = int32(SQLITE_READONLY)
		goto trans_begun
	}
	pBlock = uintptr(0)
	if wrflag != 0 && int32((*TBtShared)(unsafe.Pointer(pBt)).FinTransaction) == 2 || int32((*TBtShared)(unsafe.Pointer(pBt)).FbtsFlags)&128 != 0 {
		pBlock = (*TBtree)(unsafe.Pointer((*TBtShared)(unsafe.Pointer(pBt)).FpWriter)).Fdb
	} else {
		if wrflag > 1 {
			pIter = (*TBtShared)(unsafe.Pointer(pBt)).FpLock
			for {
				if !(pIter != 0) {
					break
				}
				if (*TBtLock)(unsafe.Pointer(pIter)).FpBtree != p {
					pBlock = (*TBtree)(unsafe.Pointer((*TBtLock)(unsafe.Pointer(pIter)).FpBtree)).Fdb
					break
				}
				goto _2
			_2:
				;
				pIter = (*TBtLock)(unsafe.Pointer(pIter)).FpNext
			}
		}
	}
	if pBlock != 0 {
		_sqlite3ConnectionBlocked(tls, (*TBtree)(unsafe.Pointer(p)).Fdb, pBlock)
		rc = int32(262)
		goto trans_begun
	}
	rc = _querySharedCacheTableLock(tls, p, uint32(SCHEMA_ROOT), uint8(READ_LOCK))
	if SQLITE_OK != rc {
		goto trans_begun
	}
	v1 = pBt + 40
	*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) & int32(-17))
	if (*TBtShared)(unsafe.Pointer(pBt)).FnPage == 0 {
		v1 = pBt + 40
		*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) | int32(16))
	}
	for cond := true; cond; cond = rc&255 == 5 && int32((*TBtShared)(unsafe.Pointer(pBt)).FinTransaction) == TRANS_NONE && _btreeInvokeBusyHandler(tls, pBt) != 0 {
		for {
			if v6 = (*TBtShared)(unsafe.Pointer(pBt)).FpPage1 == 0; v6 {
				v5 = _lockBtree(tls, pBt)
				rc = v5
			}
			if !(v6 && SQLITE_OK == v5) {
				break
			}
		}
		if rc == SQLITE_OK && wrflag != 0 {
			if int32((*TBtShared)(unsafe.Pointer(pBt)).FbtsFlags)&1 != 0 {
				rc = int32(SQLITE_READONLY)
			} else {
				rc = _sqlite3PagerBegin(tls, pPager, libc.BoolInt32(wrflag > 1), _sqlite3TempInMemory(tls, (*TBtree)(unsafe.Pointer(p)).Fdb))
				if rc == SQLITE_OK {
					rc = _newDatabase(tls, pBt)
				} else {
					if rc == int32(517) && int32((*TBtShared)(unsafe.Pointer(pBt)).FinTransaction) == TRANS_NONE {
						rc = int32(SQLITE_BUSY)
					}
				}
			}
		}
		if rc != SQLITE_OK {
			_unlockBtreeIfUnused(tls, pBt)
		}
	}
	if rc == SQLITE_OK {
		if int32((*TBtree)(unsafe.Pointer(p)).FinTrans) == TRANS_NONE {
			(*TBtShared)(unsafe.Pointer(pBt)).FnTransaction = (*TBtShared)(unsafe.Pointer(pBt)).FnTransaction + 1
			if (*TBtree)(unsafe.Pointer(p)).Fsharable != 0 {
				(*TBtree)(unsafe.Pointer(p)).Flock.FeLock = uint8(READ_LOCK)
				(*TBtree)(unsafe.Pointer(p)).Flock.FpNext = (*TBtShared)(unsafe.Pointer(pBt)).FpLock
				(*TBtShared)(unsafe.Pointer(pBt)).FpLock = p + 48
			}
		}
		if wrflag != 0 {
			v5 = int32(TRANS_WRITE)
		} else {
			v5 = int32(TRANS_READ)
		}
		(*TBtree)(unsafe.Pointer(p)).FinTrans = uint8(v5)
		if int32((*TBtree)(unsafe.Pointer(p)).FinTrans) > int32((*TBtShared)(unsafe.Pointer(pBt)).FinTransaction) {
			(*TBtShared)(unsafe.Pointer(pBt)).FinTransaction = (*TBtree)(unsafe.Pointer(p)).FinTrans
		}
		if wrflag != 0 {
			pPage1 = (*TBtShared)(unsafe.Pointer(pBt)).FpPage1
			(*TBtShared)(unsafe.Pointer(pBt)).FpWriter = p
			v1 = pBt + 40
			*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) & int32(-65))
			if wrflag > 1 {
				v1 = pBt + 40
				*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) | int32(64))
			}
			if (*TBtShared)(unsafe.Pointer(pBt)).FnPage != _sqlite3Get4byte(tls, unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage1)).FaData+28)) {
				rc = _sqlite3PagerWrite(tls, (*TMemPage)(unsafe.Pointer(pPage1)).FpDbPage)
				if rc == SQLITE_OK {
					_sqlite3Put4byte(tls, unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage1)).FaData+28), (*TBtShared)(unsafe.Pointer(pBt)).FnPage)
				}
			}
		}
	}
	goto trans_begun
trans_begun:
	;
	if rc == SQLITE_OK {
		if pSchemaVersion != nil {
			*(*int32)(pSchemaVersion) = int32(_sqlite3Get4byte(tls, unsafe.Pointer((*TMemPage)(unsafe.Pointer((*TBtShared)(unsafe.Pointer(pBt)).FpPage1)).FaData+40)))
		}
		if wrflag != 0 {
			rc = _sqlite3PagerOpenSavepoint(tls, pPager, (*Tsqlite3)(unsafe.Pointer((*TBtree)(unsafe.Pointer(p)).Fdb)).FnSavepoint)
		}
	}
	_sqlite3BtreeLeave(tls, p)
	return rc
}

func _btreeOverwriteOverflowCell(tls *libc.TLS, pCur uintptr, pX unsafe.Pointer) (r int32) {
	var iOffset, nTotal, rc int32
	var ovflPageSize Tu32
	var ovflPgno TPgno
	var pBt, pPage uintptr
	nTotal = *(*int32)(unsafe.Add(pX, 36)) + *(*int32)(unsafe.Add(pX, 40))
	pPage = (*TBtCursor)(unsafe.Pointer(pCur)).FpPage
	rc = _btreeOverwriteContent(tls, pPage, (*TBtCursor)(unsafe.Pointer(pCur)).Finfo.FpPayload, pX, 0, int32((*TBtCursor)(unsafe.Pointer(pCur)).Finfo.FnLocal))
	if rc != 0 {
		return rc
	}
	iOffset = int32((*TBtCursor)(unsafe.Pointer(pCur)).Finfo.FnLocal)
	ovflPgno = _sqlite3Get4byte(tls, unsafe.Pointer((*TBtCursor)(unsafe.Pointer(pCur)).Finfo.FpPayload+uintptr(iOffset)))
	pBt = (*TMemPage)(unsafe.Pointer(pPage)).FpBt
	ovflPageSize = (*TBtShared)(unsafe.Pointer(pBt)).FusableSize - 4
	for cond := true; cond; cond = iOffset < nTotal {
		rc = _btreeGetPage(tls, pBt, ovflPgno, unsafe.Pointer(&pPage), 0)
		if rc != 0 {
			return rc
		}
		if _sqlite3PagerPageRefcount(tls, (*TMemPage)(unsafe.Pointer(pPage)).FpDbPage) != 1 || (*TMemPage)(unsafe.Pointer(pPage)).FisInit != 0 {
			rc = _sqlite3CorruptError(tls, int32(82516))
		} else {
			if uint32(iOffset)+ovflPageSize < uint32(nTotal) {
				ovflPgno = _sqlite3Get4byte(tls, unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FaData))
			} else {
				ovflPageSize = uint32(nTotal - iOffset)
			}
			rc = _btreeOverwriteContent(tls, pPage, (*TMemPage)(unsafe.Pointer(pPage)).FaData+4, pX, iOffset, int32(ovflPageSize))
		}
		_sqlite3PagerUnref(tls, (*TMemPage)(unsafe.Pointer(pPage)).FpDbPage)
		if rc != 0 {
			return rc
		}
		iOffset = int32(uint32(iOffset) + ovflPageSize)
	}
	return SQLITE_OK
}

func _walDecodeFrame(tls *libc.TLS, pWal uintptr, piPage unsafe.Pointer, pnTruncate unsafe.Pointer, aData uintptr, aFrame uintptr) (r int32) {
	var aCksum uintptr
	var nativeCksum int32
	var pgno Tu32
	aCksum = pWal + 72 + 24
	if libc.Xmemcmp(tls, pWal+72+32, aFrame+8, uint64(8)) != 0 {
		return 0
	}
	pgno = _sqlite3Get4byte(tls, unsafe.Pointer(aFrame))
	if pgno == 0 {
		return 0
	}
	if !((*TWal)(unsafe.Pointer(pWal)).FszPage != 0) {
		return 0
	}
	nativeCksum = libc.BoolInt32(int32((*TWal)(unsafe.Pointer(pWal)).Fhdr.FbigEndCksum) == SQLITE_BIGENDIAN)
	_walChecksumBytes(tls, nativeCksum, aFrame, int32(8), aCksum, unsafe.Pointer(aCksum))
	_walChecksumBytes(tls, nativeCksum, aData, int32((*TWal)(unsafe.Pointer(pWal)).FszPage), aCksum, unsafe.Pointer(aCksum))
	if *(*Tu32)(unsafe.Pointer(aCksum)) != _sqlite3Get4byte(tls, unsafe.Pointer(aFrame+16)) || *(*Tu32)(unsafe.Pointer(aCksum + 1*4)) != _sqlite3Get4byte(tls, unsafe.Pointer(aFrame+20)) {
		return 0
	}
	*(*Tu32)(piPage) = pgno
	*(*Tu32)(pnTruncate) = _sqlite3Get4byte(tls, unsafe.Pointer(aFrame+4))
	return int32(1)
}

func _walRewriteChecksums(tls *libc.TLS, pWal uintptr, iLast Tu32) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var aBuf uintptr
	var iCksumOff, iOff Ti64
	var iPgno, iRead, nDbSize Tu32
	var rc, szPage int32
	var _ [24]Tu8
	szPage = int32((*TWal)(unsafe.Pointer(pWal)).FszPage)
	rc = SQLITE_OK
	aBuf = Xsqlite3_malloc(tls, szPage+24)
	if aBuf == 0 {
		return int32(SQLITE_NOMEM)
	}
	if (*TWal)(unsafe.Pointer(pWal)).FiReCksum == 1 {
		iCksumOff = int64(24)
	} else {
		iCksumOff = int64(WAL_HDRSIZE) + int64((*TWal)(unsafe.Pointer(pWal)).FiReCksum-uint32(1)-uint32(1))*int64(szPage+int32(24)) + 16
	}
	rc = _sqlite3OsRead(tls, (*TWal)(unsafe.Pointer(pWal)).FpWalFd, aBuf, int32(8), iCksumOff)
	*(*Tu32)(unsafe.Pointer(pWal + 72 + 24)) = _sqlite3Get4byte(tls, unsafe.Pointer(aBuf))
	*(*Tu32)(unsafe.Pointer(pWal + 72 + 24 + 1*4)) = _sqlite3Get4byte(tls, unsafe.Pointer(aBuf+4))
	iRead = (*TWal)(unsafe.Pointer(pWal)).FiReCksum
	(*TWal)(unsafe.Pointer(pWal)).FiReCksum = uint32(0)
	for {
		if !(rc == SQLITE_OK && iRead <= iLast) {
			break
		}
		iOff = int64(32) + int64(iRead-uint32(1))*int64(szPage+int32(24))
		rc = _sqlite3OsRead(tls, (*TWal)(unsafe.Pointer(pWal)).FpWalFd, aBuf, szPage+24, iOff)
		if rc == SQLITE_OK {
			iPgno = _sqlite3Get4byte(tls, unsafe.Pointer(aBuf))
			nDbSize = _sqlite3Get4byte(tls, unsafe.Pointer(aBuf+4))
			_walEncodeFrame(tls, pWal, iPgno, nDbSize, aBuf+24, bp)
			rc = _sqlite3OsWrite(tls, (*TWal)(unsafe.Pointer(pWal)).FpWalFd, bp, int32(24), iOff)
		}
		goto _1
	_1:
		;
		iRead = iRead + 1
	}
	Xsqlite3_free(tls, aBuf)
	return rc
}

func _btreeSetNPage(tls *libc.TLS, pBt uintptr, pPage1 uintptr) {
	var nPage int32
	nPage = int32(_sqlite3Get4byte(tls, unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage1)).FaData+28)))
	if nPage == 0 {
		_sqlite3PagerPagecount(tls, (*TBtShared)(unsafe.Pointer(pBt)).FpPager, unsafe.Pointer(&nPage))
	}
	(*TBtShared)(unsafe.Pointer(pBt)).FnPage = uint32(nPage)
}

func _relocatePage(tls *libc.TLS, pBt uintptr, pDbPage uintptr, eType Tu8, iPtrPage TPgno, iFreePage TPgno, isCommit int32) (r int32) {
	var iDbPage, nextOvfl TPgno
	var pPager, pPtrPage uintptr
	var rc int32
	iDbPage = (*TMemPage)(unsafe.Pointer(pDbPage)).Fpgno
	pPager = (*TBtShared)(unsafe.Pointer(pBt)).FpPager
	if iDbPage < 3 {
		return _sqlite3CorruptError(tls, int32(77137))
	}
	rc = _sqlite3PagerMovepage(tls, pPager, (*TMemPage)(unsafe.Pointer(pDbPage)).FpDbPage, iFreePage, isCommit)
	if rc != SQLITE_OK {
		return rc
	}
	(*TMemPage)(unsafe.Pointer(pDbPage)).Fpgno = iFreePage
	if int32(eType) == 5 || int32(eType) == 1 {
		rc = _setChildPtrmaps(tls, pDbPage)
		if rc != SQLITE_OK {
			return rc
		}
	} else {
		nextOvfl = _sqlite3Get4byte(tls, unsafe.Pointer((*TMemPage)(unsafe.Pointer(pDbPage)).FaData))
		if nextOvfl != 0 {
			_ptrmapPut(tls, pBt, nextOvfl, uint8(PTRMAP_OVERFLOW2), iFreePage, unsafe.Pointer(&rc))
			if rc != SQLITE_OK {
				return rc
			}
		}
	}
	if int32(eType) != 1 {
		rc = _btreeGetPage(tls, pBt, iPtrPage, unsafe.Pointer(&pPtrPage), 0)
		if rc != SQLITE_OK {
			return rc
		}
		rc = _sqlite3PagerWrite(tls, (*TMemPage)(unsafe.Pointer(pPtrPage)).FpDbPage)
		if rc != SQLITE_OK {
			_releasePage(tls, pPtrPage)
			return rc
		}
		rc = _modifyPagePointer(tls, pPtrPage, iDbPage, iFreePage, eType)
		_releasePage(tls, pPtrPage)
		if rc == SQLITE_OK {
			_ptrmapPut(tls, pBt, iFreePage, eType, iPtrPage, unsafe.Pointer(&rc))
		}
	}
	return rc
}

func _sqlite3BtreeBeginTrans(tls *libc.TLS, p uintptr, wrflag int32, pSchemaVersion unsafe.Pointer) (r int32) {
	var pBt uintptr
	if (*TBtree)(unsafe.Pointer(p)).Fsharable != 0 || int32((*TBtree)(unsafe.Pointer(p)).FinTrans) == TRANS_NONE || int32((*TBtree)(unsafe.Pointer(p)).FinTrans) == 1 && wrflag != 0 {
		return _btreeBeginTrans(tls, p, wrflag, pSchemaVersion)
	}
	pBt = (*TBtree)(unsafe.Pointer(p)).FpBt
	if pSchemaVersion != nil {
		*(*int32)(pSchemaVersion) = int32(_sqlite3Get4byte(tls, unsafe.Pointer((*TMemPage)(unsafe.Pointer((*TBtShared)(unsafe.Pointer(pBt)).FpPage1)).FaData+40)))
	}
	if wrflag != 0 {
		return _sqlite3PagerOpenSavepoint(tls, (*TBtShared)(unsafe.Pointer(pBt)).FpPager, (*Tsqlite3)(unsafe.Pointer((*TBtree)(unsafe.Pointer(p)).Fdb)).FnSavepoint)
	} else {
		return SQLITE_OK
	}
	return r
}

func _walHandleException(tls *libc.TLS, pWal uintptr) (r int32) {
	var ii, v1, v2, v3 int32
	var mUnlock Tu32
	if int32((*TWal)(unsafe.Pointer(pWal)).FexclusiveMode) == 0 {
		if int32((*TWal)(unsafe.Pointer(pWal)).FwriteLock) == 2 {
			(*TWal)(unsafe.Pointer(pWal)).FwriteLock = uint8(0)
		}
		if int32((*TWal)(unsafe.Pointer(pWal)).FreadLock) < 0 {
			v1 = 0
		} else {
			v1 = _S << (int32(3) + int32((*TWal)(unsafe.Pointer(pWal)).FreadLock))
		}
		if (*TWal)(unsafe.Pointer(pWal)).FwriteLock != 0 {
			v2 = _E << int32(0)
		} else {
			v2 = 0
		}
		if (*TWal)(unsafe.Pointer(pWal)).FckptLock != 0 {
			v3 = _E << int32(1)
		} else {
			v3 = 0
		}
		mUnlock = (*TWal)(unsafe.Pointer(pWal)).FlockMask & uint32(^(v1 | v2 | v3))
		ii = 0
		for {
			if !(ii < 8) {
				break
			}
			if uint32(_S<<ii)&mUnlock != 0 {
				_walUnlockShared(tls, pWal, ii)
			}
			if uint32(_E<<ii)&mUnlock != 0 {
				_walUnlockExclusive(tls, pWal, ii, int32(1))
			}
			goto _4
		_4:
			;
			ii = ii + 1
		}
	}
	Xsqlite3_free(tls, (*TWal)(unsafe.Pointer(pWal)).FpFree)
	(*TWal)(unsafe.Pointer(pWal)).FpFree = uintptr(0)
	if (*TWal)(unsafe.Pointer(pWal)).FpWiValue != 0 {
		*(*uintptr)(unsafe.Pointer((*TWal)(unsafe.Pointer(pWal)).FapWiData + uintptr((*TWal)(unsafe.Pointer(pWal)).FiWiPg)*8)) = (*TWal)(unsafe.Pointer(pWal)).FpWiValue
		(*TWal)(unsafe.Pointer(pWal)).FpWiValue = uintptr(0)
	}
	return int32(8714)
}

func Xsqlite3_backup_step(tls *libc.TLS, p uintptr, nPage int32) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var bCloseTrans, destMode, ii, nDestTruncate, nDstPage, nSrcPage, pgszDest, pgszSrc, ratio, rc, v2 int32
	var iEnd, iOff, iSize Ti64
	var iPg, iSrcPg, iSrcPg1 TPgno
	var pDest, pDestPager, pFile, pSrcPager, zData, v1 uintptr
	var v3 bool
	var v6 int64
	var _ uintptr
	var _ uintptr
	var _ uintptr
	destMode = 0
	pgszSrc = 0
	pgszDest = 0
	Xsqlite3_mutex_enter(tls, (*Tsqlite3)(unsafe.Pointer((*Tsqlite3_backup)(unsafe.Pointer(p)).FpSrcDb)).Fmutex)
	_sqlite3BtreeEnter(tls, (*Tsqlite3_backup)(unsafe.Pointer(p)).FpSrc)
	if (*Tsqlite3_backup)(unsafe.Pointer(p)).FpDestDb != 0 {
		Xsqlite3_mutex_enter(tls, (*Tsqlite3)(unsafe.Pointer((*Tsqlite3_backup)(unsafe.Pointer(p)).FpDestDb)).Fmutex)
	}
	rc = (*Tsqlite3_backup)(unsafe.Pointer(p)).Frc
	if !(_isFatalError(tls, rc) != 0) {
		pSrcPager = _sqlite3BtreePager(tls, (*Tsqlite3_backup)(unsafe.Pointer(p)).FpSrc)
		pDest = uintptr(0)
		pDestPager = uintptr(0)
		nSrcPage = -int32(1)
		bCloseTrans = 0
		if (*Tsqlite3_backup)(unsafe.Pointer(p)).FpDestDb != 0 && int32((*TBtShared)(unsafe.Pointer((*TBtree)(unsafe.Pointer((*Tsqlite3_backup)(unsafe.Pointer(p)).FpSrc)).FpBt)).FinTransaction) == 2 {
			rc = int32(SQLITE_BUSY)
		} else {
			rc = SQLITE_OK
		}
		if rc == SQLITE_OK && SQLITE_TXN_NONE == _sqlite3BtreeTxnState(tls, (*Tsqlite3_backup)(unsafe.Pointer(p)).FpSrc) {
			rc = _sqlite3BtreeBeginTrans(tls, (*Tsqlite3_backup)(unsafe.Pointer(p)).FpSrc, 0, nil)
			bCloseTrans = int32(1)
		}
		v1 = (*Tsqlite3_backup)(unsafe.Pointer(p)).FpDest
		pDest = v1
		if v1 == 0 {
			pDest = _findBtree(tls, (*Tsqlite3_backup)(unsafe.Pointer(p)).FpDestDb, (*Tsqlite3_backup)(unsafe.Pointer(p)).FpDestDb, (*Tsqlite3_backup)(unsafe.Pointer(p)).FzDestDb)
		}
		if pDest == 0 {
			rc = int32(SQLITE_ERROR)
		} else {
			pDestPager = _sqlite3BtreePager(tls, pDest)
		}
		if (*Tsqlite3_backup)(unsafe.Pointer(p)).FbDestLocked == 0 && rc == SQLITE_OK && _setDestPgsz(tls, pDest, (*Tsqlite3_backup)(unsafe.Pointer(p)).FpSrc) == 7 {
			rc = int32(SQLITE_NOMEM)
		}
		if v3 = SQLITE_OK == rc && (*Tsqlite3_backup)(unsafe.Pointer(p)).FbDestLocked == 0; v3 {
			v2 = _sqlite3BtreeBeginTrans(tls, pDest, int32(2), unsafe.Pointer(p+24))
			rc = v2
		}
		if v3 && SQLITE_OK == v2 {
			(*Tsqlite3_backup)(unsafe.Pointer(p)).FbDestLocked = int32(1)
			(*Tsqlite3_backup)(unsafe.Pointer(p)).FpDest = pDest
		}
		if rc == SQLITE_OK {
			pgszSrc = _sqlite3BtreeGetPageSize(tls, (*Tsqlite3_backup)(unsafe.Pointer(p)).FpSrc)
			pgszDest = _sqlite3BtreeGetPageSize(tls, (*Tsqlite3_backup)(unsafe.Pointer(p)).FpDest)
			destMode = _sqlite3PagerGetJournalMode(tls, _sqlite3BtreePager(tls, (*Tsqlite3_backup)(unsafe.Pointer(p)).FpDest))
			if (destMode == 5 || _sqlite3PagerIsMemdb(tls, pDestPager) != 0) && pgszSrc != pgszDest {
				rc = int32(SQLITE_READONLY)
			}
		}
		nSrcPage = int32(_sqlite3BtreeLastPage(tls, (*Tsqlite3_backup)(unsafe.Pointer(p)).FpSrc))
		ii = 0
		for {
			if !((nPage < 0 || ii < nPage) && (*Tsqlite3_backup)(unsafe.Pointer(p)).FiNext <= uint32(nSrcPage) && !(rc != 0)) {
				break
			}
			iSrcPg = (*Tsqlite3_backup)(unsafe.Pointer(p)).FiNext
			if iSrcPg != uint32(_sqlite3PendingByte)/(*TBtShared)(unsafe.Pointer((*TBtree)(unsafe.Pointer((*Tsqlite3_backup)(unsafe.Pointer(p)).FpSrc)).FpBt)).FpageSize+uint32(1) {
				rc = _sqlite3PagerGet(tls, pSrcPager, iSrcPg, bp, int32(PAGER_GET_READONLY))
				if rc == SQLITE_OK {
					rc = _backupOnePage(tls, p, iSrcPg, _sqlite3PagerGetData(tls, *(*uintptr)(unsafe.Pointer(bp))), 0)
					_sqlite3PagerUnref(tls, *(*uintptr)(unsafe.Pointer(bp)))
				}
			}
			(*Tsqlite3_backup)(unsafe.Pointer(p)).FiNext = (*Tsqlite3_backup)(unsafe.Pointer(p)).FiNext + 1
			goto _4
		_4:
			;
			ii = ii + 1
		}
		if rc == SQLITE_OK {
			(*Tsqlite3_backup)(unsafe.Pointer(p)).FnPagecount = uint32(nSrcPage)
			(*Tsqlite3_backup)(unsafe.Pointer(p)).FnRemaining = uint32(nSrcPage+1) - (*Tsqlite3_backup)(unsafe.Pointer(p)).FiNext
			if (*Tsqlite3_backup)(unsafe.Pointer(p)).FiNext > uint32(nSrcPage) {
				rc = int32(SQLITE_DONE)
			} else {
				if !((*Tsqlite3_backup)(unsafe.Pointer(p)).FisAttached != 0) {
					_attachBackupObject(tls, p)
				}
			}
		}
		if rc == 101 {
			if nSrcPage == 0 {
				rc = _sqlite3BtreeNewDb(tls, (*Tsqlite3_backup)(unsafe.Pointer(p)).FpDest)
				nSrcPage = int32(1)
			}
			if rc == SQLITE_OK || rc == 101 {
				rc = _sqlite3BtreeUpdateMeta(tls, (*Tsqlite3_backup)(unsafe.Pointer(p)).FpDest, int32(1), (*Tsqlite3_backup)(unsafe.Pointer(p)).FiDestSchema+1)
			}
			if rc == SQLITE_OK {
				if (*Tsqlite3_backup)(unsafe.Pointer(p)).FpDestDb != 0 {
					_sqlite3ResetAllSchemasOfConnection(tls, (*Tsqlite3_backup)(unsafe.Pointer(p)).FpDestDb)
				}
				if destMode == 5 {
					rc = _sqlite3BtreeSetVersion(tls, (*Tsqlite3_backup)(unsafe.Pointer(p)).FpDest, int32(2))
				}
			}
			if rc == SQLITE_OK {
				if pgszSrc < pgszDest {
					ratio = pgszDest / pgszSrc
					nDestTruncate = (nSrcPage + ratio - 1) / ratio
					if nDestTruncate == int32(uint32(_sqlite3PendingByte)/(*TBtShared)(unsafe.Pointer((*TBtree)(unsafe.Pointer((*Tsqlite3_backup)(unsafe.Pointer(p)).FpDest)).FpBt)).FpageSize+uint32(1)) {
						nDestTruncate = nDestTruncate - 1
					}
				} else {
					nDestTruncate = nSrcPage * (pgszSrc / pgszDest)
				}
				if pgszSrc < pgszDest {
					iSize = int64(pgszSrc) * int64(nSrcPage)
					pFile = _sqlite3PagerFile(tls, pDestPager)
					_sqlite3PagerPagecount(tls, pDestPager, unsafe.Pointer(&nDstPage))
					iPg = uint32(nDestTruncate)
					for {
						if !(rc == SQLITE_OK && iPg <= uint32(nDstPage)) {
							break
						}
						if iPg != uint32(_sqlite3PendingByte)/(*TBtShared)(unsafe.Pointer((*TBtree)(unsafe.Pointer((*Tsqlite3_backup)(unsafe.Pointer(p)).FpDest)).FpBt)).FpageSize+uint32(1) {
							rc = _sqlite3PagerGet(tls, pDestPager, iPg, bp+8, 0)
							if rc == SQLITE_OK {
								rc = _sqlite3PagerWrite(tls, *(*uintptr)(unsafe.Pointer(bp + 8)))
								_sqlite3PagerUnref(tls, *(*uintptr)(unsafe.Pointer(bp + 8)))
							}
						}
						goto _5
					_5:
						;
						iPg = iPg + 1
					}
					if rc == SQLITE_OK {
						rc = _sqlite3PagerCommitPhaseOne(tls, pDestPager, uintptr(0), int32(1))
					}
					if int64(_sqlite3PendingByte+pgszDest) < iSize {
						v6 = int64(_sqlite3PendingByte + pgszDest)
					} else {
						v6 = iSize
					}
					iEnd = v6
					iOff = int64(_sqlite3PendingByte + pgszSrc)
					for {
						if !(rc == SQLITE_OK && iOff < iEnd) {
							break
						}
						*(*uintptr)(unsafe.Pointer(bp + 16)) = uintptr(0)
						iSrcPg1 = uint32(iOff/int64(pgszSrc) + int64(1))
						rc = _sqlite3PagerGet(tls, pSrcPager, iSrcPg1, bp+16, 0)
						if rc == SQLITE_OK {
							zData = _sqlite3PagerGetData(tls, *(*uintptr)(unsafe.Pointer(bp + 16)))
							rc = _sqlite3OsWrite(tls, pFile, zData, pgszSrc, iOff)
						}
						_sqlite3PagerUnref(tls, *(*uintptr)(unsafe.Pointer(bp + 16)))
						goto _7
					_7:
						;
						iOff = iOff + int64(pgszSrc)
					}
					if rc == SQLITE_OK {
						rc = _backupTruncateFile(tls, pFile, iSize)
					}
					if rc == SQLITE_OK {
						rc = _sqlite3PagerSync(tls, pDestPager, uintptr(0))
					}
				} else {
					_sqlite3PagerTruncateImage(tls, pDestPager, uint32(nDestTruncate))
					rc = _sqlite3PagerCommitPhaseOne(tls, pDestPager, uintptr(0), 0)
				}
				if v3 = SQLITE_OK == rc; v3 {
					v2 = _sqlite3BtreeCommitPhaseTwo(tls, (*Tsqlite3_backup)(unsafe.Pointer(p)).FpDest, 0)
					rc = v2
				}
				if v3 && SQLITE_OK == v2 {
					rc = int32(SQLITE_DONE)
				}
			}
		}
		if bCloseTrans != 0 {
			_sqlite3BtreeCommitPhaseOne(tls, (*Tsqlite3_backup)(unsafe.Pointer(p)).FpSrc, uintptr(0))
			_sqlite3BtreeCommitPhaseTwo(tls, (*Tsqlite3_backup)(unsafe.Pointer(p)).FpSrc, 0)
		}
		if rc == int32(3082) {
			rc = int32(SQLITE_NOMEM)
		}
		(*Tsqlite3_backup)(unsafe.Pointer(p)).Frc = rc
	}
	if (*Tsqlite3_backup)(unsafe.Pointer(p)).FpDestDb != 0 {
		Xsqlite3_mutex_leave(tls, (*Tsqlite3)(unsafe.Pointer((*Tsqlite3_backup)(unsafe.Pointer(p)).FpDestDb)).Fmutex)
	}
	_sqlite3BtreeLeave(tls, (*Tsqlite3_backup)(unsafe.Pointer(p)).FpSrc)
	Xsqlite3_mutex_leave(tls, (*Tsqlite3)(unsafe.Pointer((*Tsqlite3_backup)(unsafe.Pointer(p)).FpSrcDb)).Fmutex)
	return rc
}

func Xsqlite3_value_blob(tls *libc.TLS, pVal uintptr) (r uintptr) {
	var p, v2 uintptr
	var v1 int32
	p = pVal
	if int32((*TMem)(unsafe.Pointer(p)).Fflags)&int32(18) != 0 {
		if int32((*TMem)(unsafe.Pointer(p)).Fflags)&1024 != 0 {
			v1 = _sqlite3VdbeMemExpandBlob(tls, p)
		} else {
			v1 = 0
		}
		if v1 != SQLITE_OK {
			return uintptr(0)
		}
		v2 = p + 20
		*(*Tu16)(unsafe.Pointer(v2)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v2))) | int32(16))
		if (*TMem)(unsafe.Pointer(p)).Fn != 0 {
			v2 = (*TMem)(unsafe.Pointer(p)).Fz
		} else {
			v2 = uintptr(0)
		}
		return v2
	} else {
		return Xsqlite3_value_text(tls, pVal)
	}
	return r
}

func _disconnectAllVtab(tls *libc.TLS, db uintptr) {
	var i int32
	var p, pMod, pSchema, pTab uintptr
	_sqlite3BtreeEnterAll(tls, db)
	i = 0
	for {
		if !(i < (*Tsqlite3)(unsafe.Pointer(db)).FnDb) {
			break
		}
		pSchema = (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(i)*32))).FpSchema
		if pSchema != 0 {
			p = (*THash)(unsafe.Pointer(pSchema + 8)).Ffirst
			for {
				if !(p != 0) {
					break
				}
				pTab = (*THashElem)(unsafe.Pointer(p)).Fdata
				if int32((*TTable)(unsafe.Pointer(pTab)).FeTabType) == 1 {
					_sqlite3VtabDisconnect(tls, db, pTab)
				}
				goto _2
			_2:
				;
				p = (*THashElem)(unsafe.Pointer(p)).Fnext
			}
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	p = (*THash)(unsafe.Pointer(db + 584)).Ffirst
	for {
		if !(p != 0) {
			break
		}
		pMod = (*THashElem)(unsafe.Pointer(p)).Fdata
		if (*TModule)(unsafe.Pointer(pMod)).FpEpoTab != 0 {
			_sqlite3VtabDisconnect(tls, db, (*TModule)(unsafe.Pointer(pMod)).FpEpoTab)
		}
		goto _3
	_3:
		;
		p = (*THashElem)(unsafe.Pointer(p)).Fnext
	}
	_sqlite3VtabUnlockList(tls, db)
	_sqlite3BtreeLeaveAll(tls, db)
}

func _getPageReferenced(tls *libc.TLS, pCheck unsafe.Pointer, iPg TPgno) (r int32) {
	return int32(*(*Tu8)(unsafe.Pointer(*(*uintptr)(unsafe.Add(pCheck, 16)) + uintptr(iPg/8)))) & (int32(1) << (iPg & 7))
}

func _instrFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr) {
	var N, isText, nHaystack, nNeedle, typeHaystack, typeNeedle int32
	var firstChar uint8
	var pC1, pC2, zHaystack, zNeedle uintptr
	N = int32(1)
	pC1 = uintptr(0)
	pC2 = uintptr(0)
	_ = argc
	typeHaystack = Xsqlite3_value_type(tls, *(*uintptr)(unsafe.Pointer(argv)))
	typeNeedle = Xsqlite3_value_type(tls, *(*uintptr)(unsafe.Pointer(argv + 1*8)))
	if typeHaystack == 5 || typeNeedle == 5 {
		return
	}
	nHaystack = Xsqlite3_value_bytes(tls, *(*uintptr)(unsafe.Pointer(argv)))
	nNeedle = Xsqlite3_value_bytes(tls, *(*uintptr)(unsafe.Pointer(argv + 1*8)))
	if nNeedle > 0 {
		if typeHaystack == 4 && typeNeedle == 4 {
			zHaystack = Xsqlite3_value_blob(tls, *(*uintptr)(unsafe.Pointer(argv)))
			zNeedle = Xsqlite3_value_blob(tls, *(*uintptr)(unsafe.Pointer(argv + 1*8)))
			isText = 0
		} else {
			if typeHaystack != 4 && typeNeedle != 4 {
				zHaystack = Xsqlite3_value_text(tls, *(*uintptr)(unsafe.Pointer(argv)))
				zNeedle = Xsqlite3_value_text(tls, *(*uintptr)(unsafe.Pointer(argv + 1*8)))
				isText = int32(1)
			} else {
				pC1 = Xsqlite3_value_dup(tls, *(*uintptr)(unsafe.Pointer(argv)))
				zHaystack = Xsqlite3_value_text(tls, pC1)
				if zHaystack == 0 {
					goto endInstrOOM
				}
				nHaystack = Xsqlite3_value_bytes(tls, pC1)
				pC2 = Xsqlite3_value_dup(tls, *(*uintptr)(unsafe.Pointer(argv + 1*8)))
				zNeedle = Xsqlite3_value_text(tls, pC2)
				if zNeedle == 0 {
					goto endInstrOOM
				}
				nNeedle = Xsqlite3_value_bytes(tls, pC2)
				isText = int32(1)
			}
		}
		if zNeedle == 0 || nHaystack != 0 && zHaystack == 0 {
			goto endInstrOOM
		}
		firstChar = *(*uint8)(unsafe.Pointer(zNeedle))
		for nNeedle <= nHaystack && (int32(*(*uint8)(unsafe.Pointer(zHaystack))) != int32(firstChar) || libc.Xmemcmp(tls, zHaystack, zNeedle, uint64(nNeedle)) != 0) {
			N = N + 1
			for cond := true; cond; cond = isText != 0 && int32(*(*uint8)(unsafe.Pointer(zHaystack)))&192 == 128 {
				nHaystack = nHaystack - 1
				zHaystack = zHaystack + 1
			}
		}
		if nNeedle > nHaystack {
			N = 0
		}
	}
	Xsqlite3_result_int(tls, context, N)
	goto endInstr
endInstr:
	;
	Xsqlite3_value_free(tls, pC1)
	Xsqlite3_value_free(tls, pC2)
	return
	goto endInstrOOM
endInstrOOM:
	;
	Xsqlite3_result_error_nomem(tls, context)
	goto endInstr
}

func _lockTable(tls *libc.TLS, pParse uintptr, iDb int32, iTab TPgno, isWriteLock Tu8, zName uintptr) {
	var i, nBytes, v3 int32
	var p, pToplevel, v1 uintptr
	if (*TParse)(unsafe.Pointer(pParse)).FpToplevel != 0 {
		v1 = (*TParse)(unsafe.Pointer(pParse)).FpToplevel
	} else {
		v1 = pParse
	}
	pToplevel = v1
	i = 0
	for {
		if !(i < (*TParse)(unsafe.Pointer(pToplevel)).FnTableLock) {
			break
		}
		p = (*TParse)(unsafe.Pointer(pToplevel)).FaTableLock + uintptr(i)*24
		if (*TTableLock)(unsafe.Pointer(p)).FiDb == iDb && (*TTableLock)(unsafe.Pointer(p)).FiTab == iTab {
			(*TTableLock)(unsafe.Pointer(p)).FisWriteLock = libc.BoolUint8((*TTableLock)(unsafe.Pointer(p)).FisWriteLock != 0 || isWriteLock != 0)
			return
		}
		goto _2
	_2:
		;
		i = i + 1
	}
	nBytes = int32(uint64(24) * uint64((*TParse)(unsafe.Pointer(pToplevel)).FnTableLock+int32(1)))
	if (*TParse)(unsafe.Pointer(pToplevel)).FnTableLock == 0 {
		(*TParse)(unsafe.Pointer(pToplevel)).FaTableLock = uintptr(0)
	}
	(*TParse)(unsafe.Pointer(pToplevel)).FaTableLock = _sqlite3DbReallocOrFree(tls, (*TParse)(unsafe.Pointer(pToplevel)).Fdb, (*TParse)(unsafe.Pointer(pToplevel)).FaTableLock, uint64(nBytes))
	if (*TParse)(unsafe.Pointer(pToplevel)).FaTableLock != 0 {
		v1 = pToplevel + 140
		v3 = *(*int32)(unsafe.Pointer(v1))
		*(*int32)(unsafe.Pointer(v1)) = *(*int32)(unsafe.Pointer(v1)) + 1
		p = (*TParse)(unsafe.Pointer(pToplevel)).FaTableLock + uintptr(v3)*24
		(*TTableLock)(unsafe.Pointer(p)).FiDb = iDb
		(*TTableLock)(unsafe.Pointer(p)).FiTab = iTab
		(*TTableLock)(unsafe.Pointer(p)).FisWriteLock = isWriteLock
		(*TTableLock)(unsafe.Pointer(p)).FzLockName = zName
	} else {
		(*TParse)(unsafe.Pointer(pToplevel)).FnTableLock = 0
		_sqlite3OomFault(tls, (*TParse)(unsafe.Pointer(pToplevel)).Fdb)
	}
}

func _pagerOpenWal(tls *libc.TLS, pPager uintptr) (r int32) {
	var rc int32
	rc = SQLITE_OK
	if (*TPager)(unsafe.Pointer(pPager)).FexclusiveMode != 0 {
		rc = _pagerExclusiveLock(tls, pPager)
	}
	if rc == SQLITE_OK {
		rc = _sqlite3WalOpen(tls, (*TPager)(unsafe.Pointer(pPager)).FpVfs, (*TPager)(unsafe.Pointer(pPager)).Ffd, (*TPager)(unsafe.Pointer(pPager)).FzWal, int32((*TPager)(unsafe.Pointer(pPager)).FexclusiveMode), (*TPager)(unsafe.Pointer(pPager)).FjournalSizeLimit, pPager+296)
	}
	_pagerFixMaplimit(tls, pPager)
	return rc
}

func _pagerWalFrames(tls *libc.TLS, pPager uintptr, pList uintptr, nTruncate TPgno, isCommit int32) (r int32) {
	var nList, rc int32
	var p, v2 uintptr
	var ppNext unsafe.Pointer
	if isCommit != 0 {
		ppNext = unsafe.Pointer(&pList)
		nList = 0
		p = pList
		for {
			v2 = p
			*(*uintptr)(ppNext) = v2
			if !(v2 != 0) {
				break
			}
			if (*TPgHdr)(unsafe.Pointer(p)).Fpgno <= nTruncate {
				ppNext = unsafe.Pointer(p + 32)
				nList = nList + 1
			}
			goto _1
		_1:
			;
			p = (*TPgHdr)(unsafe.Pointer(p)).FpDirty
		}
	} else {
		nList = int32(1)
	}
	*(*Tu32)(unsafe.Pointer(pPager + 248 + 2*4)) += uint32(nList)
	if (*TPgHdr)(unsafe.Pointer(pList)).Fpgno == 1 {
		_pager_write_changecounter(tls, pList)
	}
	rc = _sqlite3WalFrames(tls, (*TPager)(unsafe.Pointer(pPager)).FpWal, int32((*TPager)(unsafe.Pointer(pPager)).FpageSize), pList, nTruncate, isCommit, int32((*TPager)(unsafe.Pointer(pPager)).FwalSyncFlags))
	if rc == SQLITE_OK && (*TPager)(unsafe.Pointer(pPager)).FpBackup != 0 {
		p = pList
		for {
			if !(p != 0) {
				break
			}
			_sqlite3BackupUpdate(tls, (*TPager)(unsafe.Pointer(pPager)).FpBackup, (*TPgHdr)(unsafe.Pointer(p)).Fpgno, (*TPgHdr)(unsafe.Pointer(p)).FpData)
			goto _3
		_3:
			;
			p = (*TPgHdr)(unsafe.Pointer(p)).FpDirty
		}
	}
	return rc
}

func _pcache1Alloc(tls *libc.TLS, nByte int32) (r uintptr) {
	var p uintptr
	var sz int32
	p = uintptr(0)
	if nByte <= _pcache1_g.FszSlot {
		Xsqlite3_mutex_enter(tls, _pcache1_g.Fmutex)
		p = _pcache1_g.FpFree
		if p != 0 {
			_pcache1_g.FpFree = (*TPgFreeslot)(unsafe.Pointer(_pcache1_g.FpFree)).FpNext
			_pcache1_g.FnFreeSlot = _pcache1_g.FnFreeSlot - 1
			libc.AtomicStoreNInt32(uintptr(unsafe.Pointer(&_pcache1_g))+140, libc.BoolInt32(_pcache1_g.FnFreeSlot < _pcache1_g.FnReserve), int32(0))
			_sqlite3StatusHighwater(tls, int32(SQLITE_STATUS_PAGECACHE_SIZE), nByte)
			_sqlite3StatusUp(tls, int32(SQLITE_STATUS_PAGECACHE_USED), int32(1))
		}
		Xsqlite3_mutex_leave(tls, _pcache1_g.Fmutex)
	}
	if p == 0 {
		p = _sqlite3Malloc(tls, uint64(nByte))
		if p != 0 {
			sz = _sqlite3MallocSize(tls, p)
			Xsqlite3_mutex_enter(tls, _pcache1_g.Fmutex)
			_sqlite3StatusHighwater(tls, int32(SQLITE_STATUS_PAGECACHE_SIZE), nByte)
			_sqlite3StatusUp(tls, int32(SQLITE_STATUS_PAGECACHE_OVERFLOW), sz)
			Xsqlite3_mutex_leave(tls, _pcache1_g.Fmutex)
		}
	}
	return p
}

func _pcache1AllocPage(tls *libc.TLS, pCache uintptr, benignMalloc int32) (r uintptr) {
	var p, pPg uintptr
	p = uintptr(0)
	if (*TPCache1)(unsafe.Pointer(pCache)).FpFree != 0 || (*TPCache1)(unsafe.Pointer(pCache)).FnPage == 0 && _pcache1InitBulk(tls, pCache) != 0 {
		p = (*TPCache1)(unsafe.Pointer(pCache)).FpFree
		(*TPCache1)(unsafe.Pointer(pCache)).FpFree = (*TPgHdr1)(unsafe.Pointer(p)).FpNext
		(*TPgHdr1)(unsafe.Pointer(p)).FpNext = uintptr(0)
	} else {
		Xsqlite3_mutex_leave(tls, (*TPGroup)(unsafe.Pointer((*TPCache1)(unsafe.Pointer(pCache)).FpGroup)).Fmutex)
		if benignMalloc != 0 {
			_sqlite3BeginBenignMalloc(tls)
		}
		pPg = _pcache1Alloc(tls, (*TPCache1)(unsafe.Pointer(pCache)).FszAlloc)
		if benignMalloc != 0 {
			_sqlite3EndBenignMalloc(tls)
		}
		Xsqlite3_mutex_enter(tls, (*TPGroup)(unsafe.Pointer((*TPCache1)(unsafe.Pointer(pCache)).FpGroup)).Fmutex)
		if pPg == 0 {
			return uintptr(0)
		}
		p = pPg + uintptr((*TPCache1)(unsafe.Pointer(pCache)).FszPage)
		(*TPgHdr1)(unsafe.Pointer(p)).Fpage.FpBuf = pPg
		(*TPgHdr1)(unsafe.Pointer(p)).Fpage.FpExtra = p + uintptr(56)
		(*TPgHdr1)(unsafe.Pointer(p)).FisBulkLocal = uint16(0)
		(*TPgHdr1)(unsafe.Pointer(p)).FisAnchor = uint16(0)
		(*TPgHdr1)(unsafe.Pointer(p)).FpLruPrev = uintptr(0)
	}
	*(*uint32)(unsafe.Pointer((*TPCache1)(unsafe.Pointer(pCache)).FpnPurgeable)) = *(*uint32)(unsafe.Pointer((*TPCache1)(unsafe.Pointer(pCache)).FpnPurgeable)) + 1
	return p
}

func _pcache1Cachesize(tls *libc.TLS, p uintptr, nMax int32) {
	var n Tu32
	var pCache, pGroup uintptr
	pCache = p
	if (*TPCache1)(unsafe.Pointer(pCache)).FbPurgeable != 0 {
		pGroup = (*TPCache1)(unsafe.Pointer(pCache)).FpGroup
		Xsqlite3_mutex_enter(tls, (*TPGroup)(unsafe.Pointer(pGroup)).Fmutex)
		n = uint32(nMax)
		if n > uint32(0x7fff0000)-(*TPGroup)(unsafe.Pointer(pGroup)).FnMaxPage+(*TPCache1)(unsafe.Pointer(pCache)).FnMax {
			n = uint32(0x7fff0000) - (*TPGroup)(unsafe.Pointer(pGroup)).FnMaxPage + (*TPCache1)(unsafe.Pointer(pCache)).FnMax
		}
		*(*uint32)(unsafe.Pointer(pGroup + 8)) += n - (*TPCache1)(unsafe.Pointer(pCache)).FnMax
		(*TPGroup)(unsafe.Pointer(pGroup)).FmxPinned = (*TPGroup)(unsafe.Pointer(pGroup)).FnMaxPage + 10 - (*TPGroup)(unsafe.Pointer(pGroup)).FnMinPage
		(*TPCache1)(unsafe.Pointer(pCache)).FnMax = n
		(*TPCache1)(unsafe.Pointer(pCache)).Fn90pct = (*TPCache1)(unsafe.Pointer(pCache)).FnMax * 9 / 10
		_pcache1EnforceMaxPage(tls, pCache)
		Xsqlite3_mutex_leave(tls, (*TPGroup)(unsafe.Pointer(pGroup)).Fmutex)
	}
}

func _pcache1Create(tls *libc.TLS, szPage int32, szExtra int32, bPurgeable int32) (r uintptr) {
	var pCache, pGroup, v1 uintptr
	var sz Ti64
	var v2 int32
	sz = int64(uint64(88) + uint64(80)*uint64(_pcache1_g.FseparateCache))
	pCache = _sqlite3MallocZero(tls, uint64(sz))
	if pCache != 0 {
		if _pcache1_g.FseparateCache != 0 {
			pGroup = pCache + 1*88
			(*TPGroup)(unsafe.Pointer(pGroup)).FmxPinned = uint32(10)
		} else {
			pGroup = uintptr(unsafe.Pointer(&_pcache1_g))
		}
		Xsqlite3_mutex_enter(tls, (*TPGroup)(unsafe.Pointer(pGroup)).Fmutex)
		if int32((*TPGroup)(unsafe.Pointer(pGroup)).Flru.FisAnchor) == 0 {
			(*TPGroup)(unsafe.Pointer(pGroup)).Flru.FisAnchor = uint16(1)
			v1 = pGroup + 24
			(*TPGroup)(unsafe.Pointer(pGroup)).Flru.FpLruNext = v1
			(*TPGroup)(unsafe.Pointer(pGroup)).Flru.FpLruPrev = v1
		}
		(*TPCache1)(unsafe.Pointer(pCache)).FpGroup = pGroup
		(*TPCache1)(unsafe.Pointer(pCache)).FszPage = szPage
		(*TPCache1)(unsafe.Pointer(pCache)).FszExtra = szExtra
		(*TPCache1)(unsafe.Pointer(pCache)).FszAlloc = int32(uint64(szPage+szExtra) + uint64(56))
		if bPurgeable != 0 {
			v2 = int32(1)
		} else {
			v2 = 0
		}
		(*TPCache1)(unsafe.Pointer(pCache)).FbPurgeable = v2
		_pcache1ResizeHash(tls, pCache)
		if bPurgeable != 0 {
			(*TPCache1)(unsafe.Pointer(pCache)).FnMin = uint32(10)
			*(*uint32)(unsafe.Pointer(pGroup + 12)) += (*TPCache1)(unsafe.Pointer(pCache)).FnMin
			(*TPGroup)(unsafe.Pointer(pGroup)).FmxPinned = (*TPGroup)(unsafe.Pointer(pGroup)).FnMaxPage + 10 - (*TPGroup)(unsafe.Pointer(pGroup)).FnMinPage
			(*TPCache1)(unsafe.Pointer(pCache)).FpnPurgeable = pGroup + 20
		} else {
			(*TPCache1)(unsafe.Pointer(pCache)).FpnPurgeable = pCache + 48
		}
		Xsqlite3_mutex_leave(tls, (*TPGroup)(unsafe.Pointer(pGroup)).Fmutex)
		if (*TPCache1)(unsafe.Pointer(pCache)).FnHash == 0 {
			_pcache1Destroy(tls, pCache)
			pCache = uintptr(0)
		}
	}
	return pCache
}

func _pcache1InitBulk(tls *libc.TLS, pCache uintptr) (r int32) {
	var nBulk, v2 int32
	var pX, zBulk, v1 uintptr
	var szBulk Ti64
	if _pcache1_g.FnInitPage == 0 {
		return 0
	}
	if (*TPCache1)(unsafe.Pointer(pCache)).FnMax < 3 {
		return 0
	}
	_sqlite3BeginBenignMalloc(tls)
	if _pcache1_g.FnInitPage > 0 {
		szBulk = int64((*TPCache1)(unsafe.Pointer(pCache)).FszAlloc) * int64(_pcache1_g.FnInitPage)
	} else {
		szBulk = int64(-int32(1024)) * int64(_pcache1_g.FnInitPage)
	}
	if szBulk > int64((*TPCache1)(unsafe.Pointer(pCache)).FszAlloc)*int64((*TPCache1)(unsafe.Pointer(pCache)).FnMax) {
		szBulk = int64((*TPCache1)(unsafe.Pointer(pCache)).FszAlloc) * int64((*TPCache1)(unsafe.Pointer(pCache)).FnMax)
	}
	if szBulk >= int64((*TPCache1)(unsafe.Pointer(pCache)).FszAlloc) {
		v1 = _sqlite3Malloc(tls, uint64(szBulk))
		(*TPCache1)(unsafe.Pointer(pCache)).FpBulk = v1
		zBulk = v1
		_sqlite3EndBenignMalloc(tls)
		if zBulk != 0 {
			nBulk = _sqlite3MallocSize(tls, zBulk) / (*TPCache1)(unsafe.Pointer(pCache)).FszAlloc
			for {
				pX = zBulk + uintptr((*TPCache1)(unsafe.Pointer(pCache)).FszPage)
				(*TPgHdr1)(unsafe.Pointer(pX)).Fpage.FpBuf = zBulk
				(*TPgHdr1)(unsafe.Pointer(pX)).Fpage.FpExtra = pX + uintptr(56)
				(*TPgHdr1)(unsafe.Pointer(pX)).FisBulkLocal = uint16(1)
				(*TPgHdr1)(unsafe.Pointer(pX)).FisAnchor = uint16(0)
				(*TPgHdr1)(unsafe.Pointer(pX)).FpNext = (*TPCache1)(unsafe.Pointer(pCache)).FpFree
				(*TPgHdr1)(unsafe.Pointer(pX)).FpLruPrev = uintptr(0)
				(*TPCache1)(unsafe.Pointer(pCache)).FpFree = pX
				zBulk = zBulk + uintptr((*TPCache1)(unsafe.Pointer(pCache)).FszAlloc)
				goto _3
			_3:
				;
				nBulk = nBulk - 1
				v2 = nBulk
				if !(v2 != 0) {
					break
				}
			}
		}
	}
	return libc.BoolInt32((*TPCache1)(unsafe.Pointer(pCache)).FpFree != 0)
}

func _querySharedCacheTableLock(tls *libc.TLS, p uintptr, iTab TPgno, eLock Tu8) (r int32) {
	var pBt, pIter, v2 uintptr
	pBt = (*TBtree)(unsafe.Pointer(p)).FpBt
	if !((*TBtree)(unsafe.Pointer(p)).Fsharable != 0) {
		return SQLITE_OK
	}
	if (*TBtShared)(unsafe.Pointer(pBt)).FpWriter != p && int32((*TBtShared)(unsafe.Pointer(pBt)).FbtsFlags)&64 != 0 {
		_sqlite3ConnectionBlocked(tls, (*TBtree)(unsafe.Pointer(p)).Fdb, (*TBtree)(unsafe.Pointer((*TBtShared)(unsafe.Pointer(pBt)).FpWriter)).Fdb)
		return int32(262)
	}
	pIter = (*TBtShared)(unsafe.Pointer(pBt)).FpLock
	for {
		if !(pIter != 0) {
			break
		}
		if (*TBtLock)(unsafe.Pointer(pIter)).FpBtree != p && (*TBtLock)(unsafe.Pointer(pIter)).FiTable == iTab && int32((*TBtLock)(unsafe.Pointer(pIter)).FeLock) != int32(eLock) {
			_sqlite3ConnectionBlocked(tls, (*TBtree)(unsafe.Pointer(p)).Fdb, (*TBtree)(unsafe.Pointer((*TBtLock)(unsafe.Pointer(pIter)).FpBtree)).Fdb)
			if int32(eLock) == 2 {
				v2 = pBt + 40
				*(*Tu16)(unsafe.Pointer(v2)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v2))) | int32(128))
			}
			return int32(262)
		}
		goto _1
	_1:
		;
		pIter = (*TBtLock)(unsafe.Pointer(pIter)).FpNext
	}
	return SQLITE_OK
}

func _seekAndWrite(tls *libc.TLS, id uintptr, offset Ti64, pBuf uintptr, cnt int32) (r int32) {
	return _seekAndWriteFd(tls, (*TunixFile)(unsafe.Pointer(id)).Fh, offset, pBuf, cnt, unsafe.Pointer(id+32))
}

func _sqlite3BtreeSetPageSize(tls *libc.TLS, p uintptr, pageSize int32, nReserve int32, iFix int32) (r int32) {
	var pBt, v1 uintptr
	var rc, x int32
	rc = SQLITE_OK
	pBt = (*TBtree)(unsafe.Pointer(p)).FpBt
	_sqlite3BtreeEnter(tls, p)
	(*TBtShared)(unsafe.Pointer(pBt)).FnReserveWanted = uint8(nReserve)
	x = int32((*TBtShared)(unsafe.Pointer(pBt)).FpageSize - (*TBtShared)(unsafe.Pointer(pBt)).FusableSize)
	if x == nReserve && (pageSize == 0 || uint32(pageSize) == (*TBtShared)(unsafe.Pointer(pBt)).FpageSize) {
		_sqlite3BtreeLeave(tls, p)
		return SQLITE_OK
	}
	if nReserve < x {
		nReserve = x
	}
	if int32((*TBtShared)(unsafe.Pointer(pBt)).FbtsFlags)&2 != 0 {
		_sqlite3BtreeLeave(tls, p)
		return int32(SQLITE_READONLY)
	}
	if pageSize >= 512 && pageSize <= 65536 && (pageSize-1)&pageSize == 0 {
		if nReserve > 32 && pageSize == 512 {
			pageSize = int32(1024)
		}
		(*TBtShared)(unsafe.Pointer(pBt)).FpageSize = uint32(pageSize)
		_freeTempSpace(tls, pBt)
	}
	rc = _sqlite3PagerSetPagesize(tls, (*TBtShared)(unsafe.Pointer(pBt)).FpPager, unsafe.Pointer(pBt+52), nReserve)
	(*TBtShared)(unsafe.Pointer(pBt)).FusableSize = (*TBtShared)(unsafe.Pointer(pBt)).FpageSize - uint32(uint16(nReserve))
	if iFix != 0 {
		v1 = pBt + 40
		*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) | int32(2))
	}
	_sqlite3BtreeLeave(tls, p)
	return rc
}

func _sqlite3BtreeSetVersion(tls *libc.TLS, pBtree uintptr, iVersion int32) (r int32) {
	var aData, pBt, v1 uintptr
	var rc int32
	pBt = (*TBtree)(unsafe.Pointer(pBtree)).FpBt
	v1 = pBt + 40
	*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) & int32(-33))
	if iVersion == 1 {
		v1 = pBt + 40
		*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) | int32(32))
	}
	rc = _sqlite3BtreeBeginTrans(tls, pBtree, 0, nil)
	if rc == SQLITE_OK {
		aData = (*TMemPage)(unsafe.Pointer((*TBtShared)(unsafe.Pointer(pBt)).FpPage1)).FaData
		if int32(*(*Tu8)(unsafe.Pointer(aData + 18))) != int32(uint8(iVersion)) || int32(*(*Tu8)(unsafe.Pointer(aData + 19))) != int32(uint8(iVersion)) {
			rc = _sqlite3BtreeBeginTrans(tls, pBtree, int32(2), nil)
			if rc == SQLITE_OK {
				rc = _sqlite3PagerWrite(tls, (*TMemPage)(unsafe.Pointer((*TBtShared)(unsafe.Pointer(pBt)).FpPage1)).FpDbPage)
				if rc == SQLITE_OK {
					*(*Tu8)(unsafe.Pointer(aData + 18)) = uint8(iVersion)
					*(*Tu8)(unsafe.Pointer(aData + 19)) = uint8(iVersion)
				}
			}
		}
	}
	v1 = pBt + 40
	*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) & int32(-33))
	return rc
}

func _sqlite3Fts5IsLocaleValue(tls *libc.TLS, pConfig uintptr, pVal uintptr) (r int32) {
	var nBlob, ret int32
	var pBlob uintptr
	ret = 0
	if Xsqlite3_value_type(tls, pVal) == 4 {
		pBlob = Xsqlite3_value_blob(tls, pVal)
		nBlob = Xsqlite3_value_bytes(tls, pVal)
		if nBlob > int32(16) && 0 == libc.Xmemcmp(tls, pBlob, (*TFts5Config)(unsafe.Pointer(pConfig)).FpGlobal+96, uint64(16)) {
			ret = int32(1)
		}
	}
	return ret
}

func _sqlite3PagerDontWrite(tls *libc.TLS, pPg uintptr) {
	var pPager, v1 uintptr
	pPager = (*TPgHdr)(unsafe.Pointer(pPg)).FpPager
	if !((*TPager)(unsafe.Pointer(pPager)).FtempFile != 0) && int32((*TPgHdr)(unsafe.Pointer(pPg)).Fflags)&2 != 0 && (*TPager)(unsafe.Pointer(pPager)).FnSavepoint == 0 {
		v1 = pPg + 52
		*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) | int32(16))
		v1 = pPg + 52
		*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) & int32(-5))
	}
}

func _sqlite3PagerMemUsed(tls *libc.TLS, pPager uintptr) (r int32) {
	var perPageSize int32
	perPageSize = int32((*TPager)(unsafe.Pointer(pPager)).FpageSize + int64((*TPager)(unsafe.Pointer(pPager)).FnExtra) + int64(120))
	return int32(int64(perPageSize*_sqlite3PcachePagecount(tls, (*TPager)(unsafe.Pointer(pPager)).FpPCache)+_sqlite3MallocSize(tls, pPager)) + (*TPager)(unsafe.Pointer(pPager)).FpageSize)
}

func _sqlite3PagerMovepage(tls *libc.TLS, pPager uintptr, pPg uintptr, pgno TPgno, isCommit int32) (r int32) {
	var needSyncPgno, origPgno TPgno
	var pPgOld, v3 uintptr
	var rc, v1 int32
	var v2 bool
	var _ uintptr
	needSyncPgno = uint32(0)
	if (*TPager)(unsafe.Pointer(pPager)).FtempFile != 0 {
		rc = _sqlite3PagerWrite(tls, pPg)
		if rc != 0 {
			return rc
		}
	}
	if v2 = int32((*TDbPage)(unsafe.Pointer(pPg)).Fflags)&2 != 0; v2 {
		v1 = _subjournalPageIfRequired(tls, pPg)
		rc = v1
	}
	if v2 && SQLITE_OK != v1 {
		return rc
	}
	if int32((*TDbPage)(unsafe.Pointer(pPg)).Fflags)&8 != 0 && !(isCommit != 0) {
		needSyncPgno = (*TDbPage)(unsafe.Pointer(pPg)).Fpgno
	}
	v3 = pPg + 52
	*(*Tu16)(unsafe.Pointer(v3)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v3))) & int32(-9))
	pPgOld = _sqlite3PagerLookup(tls, pPager, pgno)
	if pPgOld != 0 {
		if (*TPgHdr)(unsafe.Pointer(pPgOld)).FnRef > 1 {
			_sqlite3PagerUnrefNotNull(tls, pPgOld)
			return _sqlite3CorruptError(tls, int32(66421))
		}
		v3 = pPg + 52
		*(*Tu16)(unsafe.Pointer(v3)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v3))) | int32((*TPgHdr)(unsafe.Pointer(pPgOld)).Fflags)&int32(8))
		if (*TPager)(unsafe.Pointer(pPager)).FtempFile != 0 {
			_sqlite3PcacheMove(tls, pPgOld, (*TPager)(unsafe.Pointer(pPager)).FdbSize+1)
		} else {
			_sqlite3PcacheDrop(tls, pPgOld)
		}
	}
	origPgno = (*TDbPage)(unsafe.Pointer(pPg)).Fpgno
	_sqlite3PcacheMove(tls, pPg, pgno)
	_sqlite3PcacheMakeDirty(tls, pPg)
	if (*TPager)(unsafe.Pointer(pPager)).FtempFile != 0 && pPgOld != 0 {
		_sqlite3PcacheMove(tls, pPgOld, origPgno)
		_sqlite3PagerUnrefNotNull(tls, pPgOld)
	}
	if needSyncPgno != 0 {
		bp := tls.Alloc(16)
		defer tls.Free(16)
		rc = _sqlite3PagerGet(tls, pPager, needSyncPgno, bp, 0)
		if rc != SQLITE_OK {
			if needSyncPgno <= (*TPager)(unsafe.Pointer(pPager)).FdbOrigSize {
				_sqlite3BitvecClear(tls, (*TPager)(unsafe.Pointer(pPager)).FpInJournal, needSyncPgno, (*TPager)(unsafe.Pointer(pPager)).FpTmpSpace)
			}
			return rc
		}
		v3 = *(*uintptr)(unsafe.Pointer(bp)) + 52
		*(*Tu16)(unsafe.Pointer(v3)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v3))) | int32(8))
		_sqlite3PcacheMakeDirty(tls, *(*uintptr)(unsafe.Pointer(bp)))
		_sqlite3PagerUnrefNotNull(tls, *(*uintptr)(unsafe.Pointer(bp)))
	}
	return SQLITE_OK
}

func _sqlite3Strlen30(tls *libc.TLS, z uintptr) (r int32) {
	if z == 0 {
		return 0
	}
	return int32(0x3fffffff) & int32(libc.Xstrlen(tls, z))
}

func _sqlite3VtabRollback(tls *libc.TLS, db uintptr) (r int32) {
	_callFinaliser(tls, db, int32(136))
	return SQLITE_OK
}

func _sqlite3WalOpen(tls *libc.TLS, pVfs uintptr, pDbFd uintptr, zWalName uintptr, bNoShm int32, mxWalSize Ti64, ppWal uintptr) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var iDC, rc, v1 int32
	var pRet uintptr
	var _ int32
	*(*uintptr)(unsafe.Pointer(ppWal)) = uintptr(0)
	pRet = _sqlite3MallocZero(tls, uint64(uint64(184)+uint64((*Tsqlite3_vfs)(unsafe.Pointer(pVfs)).FszOsFile)))
	if !(pRet != 0) {
		return int32(SQLITE_NOMEM)
	}
	(*TWal)(unsafe.Pointer(pRet)).FpVfs = pVfs
	(*TWal)(unsafe.Pointer(pRet)).FpWalFd = pRet + 1*184
	(*TWal)(unsafe.Pointer(pRet)).FpDbFd = pDbFd
	(*TWal)(unsafe.Pointer(pRet)).FreadLock = int16(-int32(1))
	(*TWal)(unsafe.Pointer(pRet)).FmxWalSize = mxWalSize
	(*TWal)(unsafe.Pointer(pRet)).FzWalName = zWalName
	(*TWal)(unsafe.Pointer(pRet)).FsyncHeader = uint8(1)
	(*TWal)(unsafe.Pointer(pRet)).FpadToSectorBoundary = uint8(1)
	if bNoShm != 0 {
		v1 = int32(WAL_HEAPMEMORY_MODE)
	} else {
		v1 = WAL_NORMAL_MODE
	}
	(*TWal)(unsafe.Pointer(pRet)).FexclusiveMode = uint8(v1)
	*(*int32)(unsafe.Pointer(bp)) = int32(524294)
	rc = _sqlite3OsOpen(tls, pVfs, zWalName, (*TWal)(unsafe.Pointer(pRet)).FpWalFd, *(*int32)(unsafe.Pointer(bp)), bp)
	if rc == SQLITE_OK && *(*int32)(unsafe.Pointer(bp))&1 != 0 {
		(*TWal)(unsafe.Pointer(pRet)).FreadOnly = uint8(WAL_RDONLY)
	}
	if rc != SQLITE_OK {
		_walIndexClose(tls, pRet, 0)
		_sqlite3OsClose(tls, (*TWal)(unsafe.Pointer(pRet)).FpWalFd)
		Xsqlite3_free(tls, pRet)
	} else {
		iDC = _sqlite3OsDeviceCharacteristics(tls, pDbFd)
		if iDC&1024 != 0 {
			(*TWal)(unsafe.Pointer(pRet)).FsyncHeader = uint8(0)
		}
		if iDC&4096 != 0 {
			(*TWal)(unsafe.Pointer(pRet)).FpadToSectorBoundary = uint8(0)
		}
		*(*uintptr)(unsafe.Pointer(ppWal)) = pRet
	}
	return rc
}

func _sqlite3_db_status64__ccgo_gp(tls *libc.TLS, db uintptr, op int32, pCurrent unsafe.Pointer, pHighwtr unsafe.Pointer, resetFlag int32) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var H, i, i1, i2, nByte, rc int32
	var nRet, nRet1 Tu64
	var p, p1, pBt, pPager, pPager1, pPager2, pSchema, pVdbe uintptr
	var totalUsed Tsqlite3_int64
	var _ int32
	var _ int32
	rc = SQLITE_OK
	Xsqlite3_mutex_enter(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	switch op {
	case SQLITE_DBSTATUS_LOOKASIDE_USED:
		H = 0
		*(*Tsqlite3_int64)(pCurrent) = int64(_sqlite3LookasideUsed(tls, db, unsafe.Pointer(&H)))
		*(*Tsqlite3_int64)(pHighwtr) = int64(H)
		if resetFlag != 0 {
			p = (*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FpFree
			if p != 0 {
				for (*TLookasideSlot)(unsafe.Pointer(p)).FpNext != 0 {
					p = (*TLookasideSlot)(unsafe.Pointer(p)).FpNext
				}
				(*TLookasideSlot)(unsafe.Pointer(p)).FpNext = (*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FpInit
				(*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FpInit = (*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FpFree
				(*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FpFree = uintptr(0)
			}
			p = (*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FpSmallFree
			if p != 0 {
				for (*TLookasideSlot)(unsafe.Pointer(p)).FpNext != 0 {
					p = (*TLookasideSlot)(unsafe.Pointer(p)).FpNext
				}
				(*TLookasideSlot)(unsafe.Pointer(p)).FpNext = (*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FpSmallInit
				(*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FpSmallInit = (*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FpSmallFree
				(*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FpSmallFree = uintptr(0)
			}
		}
	case int32(SQLITE_DBSTATUS_LOOKASIDE_HIT):
		fallthrough
	case int32(SQLITE_DBSTATUS_LOOKASIDE_MISS_SIZE):
		fallthrough
	case int32(SQLITE_DBSTATUS_LOOKASIDE_MISS_FULL):
		*(*Tsqlite3_int64)(pCurrent) = 0
		*(*Tsqlite3_int64)(pHighwtr) = int64(*(*Tu32)(unsafe.Pointer(db + 448 + 16 + uintptr(op-4)*4)))
		if resetFlag != 0 {
			*(*Tu32)(unsafe.Pointer(db + 448 + 16 + uintptr(op-4)*4)) = uint32(0)
		}
		break
		fallthrough
	case int32(SQLITE_DBSTATUS_CACHE_USED_SHARED):
		fallthrough
	case int32(SQLITE_DBSTATUS_CACHE_USED):
		totalUsed = 0
		_sqlite3BtreeEnterAll(tls, db)
		i = 0
		for {
			if !(i < (*Tsqlite3)(unsafe.Pointer(db)).FnDb) {
				break
			}
			pBt = (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(i)*32))).FpBt
			if pBt != 0 {
				pPager = _sqlite3BtreePager(tls, pBt)
				nByte = _sqlite3PagerMemUsed(tls, pPager)
				if op == 11 {
					nByte = nByte / _sqlite3BtreeConnectionCount(tls, pBt)
				}
				totalUsed = totalUsed + int64(nByte)
			}
			goto _1
		_1:
			;
			i = i + 1
		}
		_sqlite3BtreeLeaveAll(tls, db)
		*(*Tsqlite3_int64)(pCurrent) = totalUsed
		*(*Tsqlite3_int64)(pHighwtr) = 0
		break
		fallthrough
	case int32(SQLITE_DBSTATUS_SCHEMA_USED):
		*(*int32)(unsafe.Pointer(bp)) = 0
		_sqlite3BtreeEnterAll(tls, db)
		(*Tsqlite3)(unsafe.Pointer(db)).FpnBytesFreed = bp
		(*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FpEnd = (*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FpStart
		i1 = 0
		for {
			if !(i1 < (*Tsqlite3)(unsafe.Pointer(db)).FnDb) {
				break
			}
			pSchema = (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(i1)*32))).FpSchema
			if pSchema != 0 {
				*(*int32)(unsafe.Pointer(bp)) = int32(uint32(*(*int32)(unsafe.Pointer(bp))) + uint32((*(*func(*libc.TLS, int32) int32)(unsafe.Pointer(&struct{ uintptr }{_sqlite3Config.Fm.FxRoundup})))(tls, int32(40)))*((*TSchema)(unsafe.Pointer(pSchema)).FtblHash.Fcount+(*TSchema)(unsafe.Pointer(pSchema)).FtrigHash.Fcount+(*TSchema)(unsafe.Pointer(pSchema)).FidxHash.Fcount+(*TSchema)(unsafe.Pointer(pSchema)).FfkeyHash.Fcount))
				*(*int32)(unsafe.Pointer(bp)) = int32(uint64(*(*int32)(unsafe.Pointer(bp))) + Xsqlite3_msize(tls, (*TSchema)(unsafe.Pointer(pSchema)).FtblHash.Fht))
				*(*int32)(unsafe.Pointer(bp)) = int32(uint64(*(*int32)(unsafe.Pointer(bp))) + Xsqlite3_msize(tls, (*TSchema)(unsafe.Pointer(pSchema)).FtrigHash.Fht))
				*(*int32)(unsafe.Pointer(bp)) = int32(uint64(*(*int32)(unsafe.Pointer(bp))) + Xsqlite3_msize(tls, (*TSchema)(unsafe.Pointer(pSchema)).FidxHash.Fht))
				*(*int32)(unsafe.Pointer(bp)) = int32(uint64(*(*int32)(unsafe.Pointer(bp))) + Xsqlite3_msize(tls, (*TSchema)(unsafe.Pointer(pSchema)).FfkeyHash.Fht))
				p1 = (*THash)(unsafe.Pointer(pSchema + 56)).Ffirst
				for {
					if !(p1 != 0) {
						break
					}
					_sqlite3DeleteTrigger(tls, unsafe.Pointer(db), (*THashElem)(unsafe.Pointer(p1)).Fdata)
					goto _3
				_3:
					;
					p1 = (*THashElem)(unsafe.Pointer(p1)).Fnext
				}
				p1 = (*THash)(unsafe.Pointer(pSchema + 8)).Ffirst
				for {
					if !(p1 != 0) {
						break
					}
					_sqlite3DeleteTable(tls, unsafe.Pointer(db), (*THashElem)(unsafe.Pointer(p1)).Fdata)
					goto _4
				_4:
					;
					p1 = (*THashElem)(unsafe.Pointer(p1)).Fnext
				}
			}
			goto _2
		_2:
			;
			i1 = i1 + 1
		}
		(*Tsqlite3)(unsafe.Pointer(db)).FpnBytesFreed = uintptr(0)
		(*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FpEnd = (*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FpTrueEnd
		_sqlite3BtreeLeaveAll(tls, db)
		*(*Tsqlite3_int64)(pHighwtr) = 0
		*(*Tsqlite3_int64)(pCurrent) = int64(*(*int32)(unsafe.Pointer(bp)))
		break
		fallthrough
	case int32(SQLITE_DBSTATUS_STMT_USED):
		*(*int32)(unsafe.Pointer(bp + 4)) = 0
		(*Tsqlite3)(unsafe.Pointer(db)).FpnBytesFreed = bp + 4
		(*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FpEnd = (*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FpStart
		pVdbe = (*Tsqlite3)(unsafe.Pointer(db)).FpVdbe
		for {
			if !(pVdbe != 0) {
				break
			}
			_sqlite3VdbeDelete(tls, pVdbe)
			goto _5
		_5:
			;
			pVdbe = (*TVdbe)(unsafe.Pointer(pVdbe)).FpVNext
		}
		(*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FpEnd = (*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FpTrueEnd
		(*Tsqlite3)(unsafe.Pointer(db)).FpnBytesFreed = uintptr(0)
		*(*Tsqlite3_int64)(pHighwtr) = 0
		*(*Tsqlite3_int64)(pCurrent) = int64(*(*int32)(unsafe.Pointer(bp + 4)))
		break
		fallthrough
	case int32(SQLITE_DBSTATUS_CACHE_SPILL):
		op = int32(10)
		fallthrough
	case int32(SQLITE_DBSTATUS_CACHE_HIT):
		fallthrough
	case int32(SQLITE_DBSTATUS_CACHE_MISS):
		fallthrough
	case int32(SQLITE_DBSTATUS_CACHE_WRITE):
		nRet = uint64(0)
		i2 = 0
		for {
			if !(i2 < (*Tsqlite3)(unsafe.Pointer(db)).FnDb) {
				break
			}
			if (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(i2)*32))).FpBt != 0 {
				pPager1 = _sqlite3BtreePager(tls, (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(i2)*32))).FpBt)
				_sqlite3PagerCacheStat(tls, pPager1, op, resetFlag, unsafe.Pointer(&nRet))
			}
			goto _6
		_6:
			;
			i2 = i2 + 1
		}
		*(*Tsqlite3_int64)(pHighwtr) = 0
		*(*Tsqlite3_int64)(pCurrent) = int64(nRet)
		break
		fallthrough
	case int32(SQLITE_DBSTATUS_TEMPBUF_SPILL):
		nRet1 = uint64(0)
		if (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + 1*32))).FpBt != 0 {
			pPager2 = _sqlite3BtreePager(tls, (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + 1*32))).FpBt)
			_sqlite3PagerCacheStat(tls, pPager2, int32(SQLITE_DBSTATUS_CACHE_WRITE), resetFlag, unsafe.Pointer(&nRet1))
			nRet1 = nRet1 * uint64(_sqlite3BtreeGetPageSize(tls, (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + 1*32))).FpBt))
		}
		nRet1 = nRet1 + (*Tsqlite3)(unsafe.Pointer(db)).FnSpill
		if resetFlag != 0 {
			(*Tsqlite3)(unsafe.Pointer(db)).FnSpill = uint64(0)
		}
		*(*Tsqlite3_int64)(pHighwtr) = 0
		*(*Tsqlite3_int64)(pCurrent) = int64(nRet1)
		break
		fallthrough
	case int32(SQLITE_DBSTATUS_DEFERRED_FKS):
		*(*Tsqlite3_int64)(pHighwtr) = 0
		*(*Tsqlite3_int64)(pCurrent) = libc.BoolInt64((*Tsqlite3)(unsafe.Pointer(db)).FnDeferredImmCons > 0 || (*Tsqlite3)(unsafe.Pointer(db)).FnDeferredCons > 0)
	default:
		rc = int32(SQLITE_ERROR)
	}
	Xsqlite3_mutex_leave(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	return rc
}

func _statSizeAndOffset(tls *libc.TLS, pCsr uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var fd, pBt, pPager, pTab uintptr
	var _ [2]Tsqlite3_int64
	pTab = (*Tsqlite3_vtab_cursor)(unsafe.Pointer(pCsr)).FpVtab
	pBt = (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer((*TStatTable)(unsafe.Pointer(pTab)).Fdb)).FaDb + uintptr((*TStatTable)(unsafe.Pointer(pTab)).FiDb)*32))).FpBt
	pPager = _sqlite3BtreePager(tls, pBt)
	fd = _sqlite3PagerFile(tls, pPager)
	(*(*[2]Tsqlite3_int64)(unsafe.Pointer(bp)))[0] = int64((*TStatCursor)(unsafe.Pointer(pCsr)).FiPageno)
	if _sqlite3OsFileControl(tls, fd, int32(230440), bp) == SQLITE_OK {
		(*TStatCursor)(unsafe.Pointer(pCsr)).FiOffset = (*(*[2]Tsqlite3_int64)(unsafe.Pointer(bp)))[0]
		*(*Ti64)(unsafe.Pointer(pCsr + 2144)) += (*(*[2]Tsqlite3_int64)(unsafe.Pointer(bp)))[int32(1)]
	} else {
		*(*Ti64)(unsafe.Pointer(pCsr + 2144)) += int64(_sqlite3BtreeGetPageSize(tls, pBt))
		(*TStatCursor)(unsafe.Pointer(pCsr)).FiOffset = (*TStatCursor)(unsafe.Pointer(pCsr)).FszPage * int64((*TStatCursor)(unsafe.Pointer(pCsr)).FiPageno-uint32(1))
	}
}

func _unixModeBit(tls *libc.TLS, pFile uintptr, mask uint8, pArg uintptr) {
	var v1 uintptr
	if *(*int32)(unsafe.Pointer(pArg)) < 0 {
		*(*int32)(unsafe.Pointer(pArg)) = libc.BoolInt32(int32((*TunixFile)(unsafe.Pointer(pFile)).FctrlFlags)&int32(mask) != 0)
	} else {
		if *(*int32)(unsafe.Pointer(pArg)) == 0 {
			v1 = pFile + 30
			*(*uint16)(unsafe.Pointer(v1)) = uint16(int32(*(*uint16)(unsafe.Pointer(v1))) & ^int32(mask))
		} else {
			v1 = pFile + 30
			*(*uint16)(unsafe.Pointer(v1)) = uint16(int32(*(*uint16)(unsafe.Pointer(v1))) | int32(mask))
		}
	}
}

func _unixShmPurge(tls *libc.TLS, pFd uintptr) {
	var i, nShmPerMap int32
	var p uintptr
	p = (*TunixInodeInfo)(unsafe.Pointer((*TunixFile)(unsafe.Pointer(pFd)).FpInode)).FpShmNode
	if p != 0 && (*TunixShmNode)(unsafe.Pointer(p)).FnRef == 0 {
		nShmPerMap = _unixShmRegionPerMap(tls)
		Xsqlite3_mutex_free(tls, (*TunixShmNode)(unsafe.Pointer(p)).FpShmMutex)
		i = 0
		for {
			if !(i < int32((*TunixShmNode)(unsafe.Pointer(p)).FnRegion)) {
				break
			}
			if (*TunixShmNode)(unsafe.Pointer(p)).FhShm >= 0 {
				(*(*func(*libc.TLS, uintptr, Tsize_t) int32)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(23)].FpCurrent})))(tls, *(*uintptr)(unsafe.Pointer((*TunixShmNode)(unsafe.Pointer(p)).FapRegion + uintptr(i)*8)), uint64((*TunixShmNode)(unsafe.Pointer(p)).FszRegion))
			} else {
				Xsqlite3_free(tls, *(*uintptr)(unsafe.Pointer((*TunixShmNode)(unsafe.Pointer(p)).FapRegion + uintptr(i)*8)))
			}
			goto _1
		_1:
			;
			i = i + nShmPerMap
		}
		Xsqlite3_free(tls, (*TunixShmNode)(unsafe.Pointer(p)).FapRegion)
		if (*TunixShmNode)(unsafe.Pointer(p)).FhShm >= 0 {
			_robust_close(tls, pFd, (*TunixShmNode)(unsafe.Pointer(p)).FhShm, int32(45636))
			(*TunixShmNode)(unsafe.Pointer(p)).FhShm = -int32(1)
		}
		(*TunixInodeInfo)(unsafe.Pointer((*TunixShmNode)(unsafe.Pointer(p)).FpInode)).FpShmNode = uintptr(0)
		Xsqlite3_free(tls, p)
	}
}

func _unixShmUnmap(tls *libc.TLS, fd uintptr, deleteFlag int32) (r int32) {
	var p, pDbFd, pShmNode, pp uintptr
	pDbFd = fd
	p = (*TunixFile)(unsafe.Pointer(pDbFd)).FpShm
	if p == 0 {
		return SQLITE_OK
	}
	pShmNode = (*TunixShm)(unsafe.Pointer(p)).FpShmNode
	Xsqlite3_mutex_enter(tls, (*TunixShmNode)(unsafe.Pointer(pShmNode)).FpShmMutex)
	pp = pShmNode + 56
	for {
		if !(*(*uintptr)(unsafe.Pointer(pp)) != p) {
			break
		}
		goto _1
	_1:
		;
		pp = *(*uintptr)(unsafe.Pointer(pp)) + 8
	}
	*(*uintptr)(unsafe.Pointer(pp)) = (*TunixShm)(unsafe.Pointer(p)).FpNext
	Xsqlite3_free(tls, p)
	(*TunixFile)(unsafe.Pointer(pDbFd)).FpShm = uintptr(0)
	Xsqlite3_mutex_leave(tls, (*TunixShmNode)(unsafe.Pointer(pShmNode)).FpShmMutex)
	_unixEnterMutex(tls)
	(*TunixShmNode)(unsafe.Pointer(pShmNode)).FnRef = (*TunixShmNode)(unsafe.Pointer(pShmNode)).FnRef - 1
	if (*TunixShmNode)(unsafe.Pointer(pShmNode)).FnRef == 0 {
		if deleteFlag != 0 && (*TunixShmNode)(unsafe.Pointer(pShmNode)).FhShm >= 0 {
			(*(*func(*libc.TLS, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(16)].FpCurrent})))(tls, (*TunixShmNode)(unsafe.Pointer(pShmNode)).FzFilename)
		}
		_unixShmPurge(tls, pDbFd)
	}
	_unixLeaveMutex(tls)
	return SQLITE_OK
}

func _unixSleep(tls *libc.TLS, NotUsed uintptr, microseconds int32) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var _ Ttimespec
	(*(*Ttimespec)(unsafe.Pointer(bp))).Ftv_sec = int64(microseconds / 1000000)
	(*(*Ttimespec)(unsafe.Pointer(bp))).Ftv_nsec = int64(microseconds % 1000000 * 1000)
	libc.Xnanosleep(tls, bp, uintptr(0))
	_ = NotUsed
	return microseconds
}

func _walCheckpoint(tls *libc.TLS, pWal uintptr, db uintptr, eMode int32, __ccgo_fp_xBusy uintptr, pBusyArg uintptr, sync_flags int32, zBuf uintptr) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var bChg, i, rc, szPage, v3 int32
	var iDbpage, iFrame, iMark, mxPage, mxSafeFrame, nBackfill, y Tu32
	var iOffset, szDb Ti64
	var pInfo, pIter, pLive uintptr
	var v2 uint32
	var v4 bool
	var _ Ti64
	var _ Ti64
	var _ Tu32
	rc = SQLITE_OK
	pIter = uintptr(0)
	iDbpage = uint32(0)
	iFrame = uint32(0)
	szPage = _walPagesize(tls, pWal)
	pInfo = _walCkptInfo(tls, pWal)
	if (*TWalCkptInfo)(unsafe.Pointer(pInfo)).FnBackfill < (*TWal)(unsafe.Pointer(pWal)).Fhdr.FmxFrame {
		mxSafeFrame = (*TWal)(unsafe.Pointer(pWal)).Fhdr.FmxFrame
		mxPage = (*TWal)(unsafe.Pointer(pWal)).Fhdr.FnPage
		i = int32(1)
		for {
			if !(i < int32(5)) {
				break
			}
			y = libc.AtomicLoadNUint32(pInfo+4+uintptr(i)*4, int32(0))
			_modernc_seh_inject(tls, pWal)
			if mxSafeFrame > y {
				rc = _walBusyLock(tls, pWal, __ccgo_fp_xBusy, pBusyArg, int32(3)+i, int32(1))
				if rc == SQLITE_OK {
					if i == 1 {
						v2 = mxSafeFrame
					} else {
						v2 = uint32(READMARK_NOT_USED)
					}
					iMark = v2
					libc.AtomicStoreNUint32(pInfo+4+uintptr(i)*4, iMark, int32(0))
					_modernc_seh_inject(tls, pWal)
					_walUnlockExclusive(tls, pWal, int32(3)+i, int32(1))
				} else {
					if rc == 5 {
						mxSafeFrame = y
						__ccgo_fp_xBusy = uintptr(0)
					} else {
						goto walcheckpoint_out
					}
				}
			}
			goto _1
		_1:
			;
			i = i + 1
		}
		if (*TWalCkptInfo)(unsafe.Pointer(pInfo)).FnBackfill < mxSafeFrame {
			rc = _walIteratorInit(tls, pWal, (*TWalCkptInfo)(unsafe.Pointer(pInfo)).FnBackfill, unsafe.Pointer(&pIter))
		}
		if v4 = pIter != 0; v4 {
			v3 = _walBusyLock(tls, pWal, __ccgo_fp_xBusy, pBusyArg, int32(3), int32(1))
			rc = v3
		}
		if v4 && v3 == SQLITE_OK {
			nBackfill = (*TWalCkptInfo)(unsafe.Pointer(pInfo)).FnBackfill
			pLive = _walIndexHdr(tls, pWal)
			bChg = libc.Xmemcmp(tls, pLive+32, pWal+72+32, uint64(8))
			if 0 == bChg {
				(*TWalCkptInfo)(unsafe.Pointer(pInfo)).FnBackfillAttempted = mxSafeFrame
				_modernc_seh_inject(tls, pWal)
				rc = _sqlite3OsSync(tls, (*TWal)(unsafe.Pointer(pWal)).FpWalFd, sync_flags>>2&3)
				if rc == SQLITE_OK {
					*(*Ti64)(unsafe.Pointer(bp)) = int64(mxPage) * int64(szPage)
					_sqlite3OsFileControl(tls, (*TWal)(unsafe.Pointer(pWal)).FpDbFd, int32(SQLITE_FCNTL_CKPT_START), uintptr(0))
					rc = _sqlite3OsFileSize(tls, (*TWal)(unsafe.Pointer(pWal)).FpDbFd, bp+8)
					if rc == SQLITE_OK && *(*Ti64)(unsafe.Pointer(bp + 8)) < *(*Ti64)(unsafe.Pointer(bp)) {
						if *(*Ti64)(unsafe.Pointer(bp + 8))+65536+int64((*TWal)(unsafe.Pointer(pWal)).Fhdr.FmxFrame)*int64(szPage) < *(*Ti64)(unsafe.Pointer(bp)) {
							rc = _sqlite3CorruptError(tls, int32(69451))
						} else {
							_sqlite3OsFileControlHint(tls, (*TWal)(unsafe.Pointer(pWal)).FpDbFd, int32(SQLITE_FCNTL_SIZE_HINT), bp)
						}
					}
				}
				for rc == SQLITE_OK && 0 == _walIteratorNext(tls, pIter, unsafe.Pointer(&iDbpage), unsafe.Pointer(&iFrame)) {
					_modernc_seh_inject(tls, pWal)
					if libc.AtomicLoadNInt32(db+440, int32(0)) != 0 {
						if (*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed != 0 {
							v3 = int32(SQLITE_NOMEM)
						} else {
							v3 = int32(SQLITE_INTERRUPT)
						}
						rc = v3
						break
					}
					if iFrame <= nBackfill || iFrame > mxSafeFrame || iDbpage > mxPage {
						continue
					}
					iOffset = int64(WAL_HDRSIZE) + int64(iFrame-uint32(1))*int64(szPage+int32(24)) + 24
					rc = _sqlite3OsRead(tls, (*TWal)(unsafe.Pointer(pWal)).FpWalFd, zBuf, szPage, iOffset)
					if rc != SQLITE_OK {
						break
					}
					iOffset = int64(iDbpage-uint32(1)) * int64(szPage)
					rc = _sqlite3OsWrite(tls, (*TWal)(unsafe.Pointer(pWal)).FpDbFd, zBuf, szPage, iOffset)
					if rc != SQLITE_OK {
						break
					}
				}
				_sqlite3OsFileControl(tls, (*TWal)(unsafe.Pointer(pWal)).FpDbFd, int32(SQLITE_FCNTL_CKPT_DONE), uintptr(0))
				if rc == SQLITE_OK {
					if mxSafeFrame == (*TWalIndexHdr)(unsafe.Pointer(_walIndexHdr(tls, pWal))).FmxFrame {
						szDb = int64((*TWal)(unsafe.Pointer(pWal)).Fhdr.FnPage) * int64(szPage)
						rc = _sqlite3OsTruncate(tls, (*TWal)(unsafe.Pointer(pWal)).FpDbFd, szDb)
						if rc == SQLITE_OK {
							rc = _sqlite3OsSync(tls, (*TWal)(unsafe.Pointer(pWal)).FpDbFd, sync_flags>>2&3)
						}
					}
					if rc == SQLITE_OK {
						libc.AtomicStoreNUint32(pInfo, mxSafeFrame, int32(0))
						_modernc_seh_inject(tls, pWal)
					}
				}
			}
			_walUnlockExclusive(tls, pWal, int32(3), int32(1))
		}
		if rc == 5 {
			rc = SQLITE_OK
		}
	}
	if rc == SQLITE_OK && eMode != SQLITE_CHECKPOINT_PASSIVE {
		_modernc_seh_inject(tls, pWal)
		if (*TWalCkptInfo)(unsafe.Pointer(pInfo)).FnBackfill < (*TWal)(unsafe.Pointer(pWal)).Fhdr.FmxFrame {
			rc = int32(SQLITE_BUSY)
		} else {
			if eMode >= 2 {
				Xsqlite3_randomness(tls, int32(4), bp+16)
				rc = _walBusyLock(tls, pWal, __ccgo_fp_xBusy, pBusyArg, int32(4), int32(4))
				if rc == SQLITE_OK {
					if eMode == 3 {
						_walRestartHdr(tls, pWal, *(*Tu32)(unsafe.Pointer(bp + 16)))
						rc = _sqlite3OsTruncate(tls, (*TWal)(unsafe.Pointer(pWal)).FpWalFd, 0)
					}
					_walUnlockExclusive(tls, pWal, int32(4), int32(4))
				}
			}
		}
	}
	goto walcheckpoint_out
walcheckpoint_out:
	;
	(*TWal)(unsafe.Pointer(pWal)).FpFree = uintptr(0)
	_walIteratorFree(tls, pIter)
	return rc
}

func _walFindFrame(tls *libc.TLS, pWal uintptr, pgno TPgno, piRead unsafe.Pointer) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var iFrame, iH, iLast, iRead, v2 Tu32
	var iHash, iKey, iMinHash, nCollide, rc, v3 int32
	var _ TWalHashLoc
	iRead = uint32(0)
	iLast = (*TWal)(unsafe.Pointer(pWal)).Fhdr.FmxFrame
	if iLast == 0 || int32((*TWal)(unsafe.Pointer(pWal)).FreadLock) == 0 && int32((*TWal)(unsafe.Pointer(pWal)).FbShmUnreliable) == 0 {
		*(*Tu32)(piRead) = uint32(0)
		return SQLITE_OK
	}
	iMinHash = _walFramePage(tls, (*TWal)(unsafe.Pointer(pWal)).FminFrame)
	iHash = _walFramePage(tls, iLast)
	for {
		if !(iHash >= iMinHash) {
			break
		}
		rc = _walHashGet(tls, pWal, iHash, bp)
		if rc != SQLITE_OK {
			return rc
		}
		nCollide = int32(8192)
		iKey = _walHash(tls, pgno)
		_modernc_seh_inject(tls, pWal)
		for {
			v2 = uint32(libc.AtomicLoadNUint16((*(*TWalHashLoc)(unsafe.Pointer(bp))).FaHash+uintptr(iKey)*2, int32(0)))
			iH = v2
			if !(v2 != 0) {
				break
			}
			iFrame = iH + (*(*TWalHashLoc)(unsafe.Pointer(bp))).FiZero
			if iFrame <= iLast && iFrame >= (*TWal)(unsafe.Pointer(pWal)).FminFrame && *(*Tu32)(unsafe.Pointer((*(*TWalHashLoc)(unsafe.Pointer(bp))).FaPgno + uintptr((iH-1)&uint32(4095))*4)) == pgno {
				iRead = iFrame
			}
			v3 = nCollide
			nCollide = nCollide - 1
			if v3 == 0 {
				*(*Tu32)(piRead) = uint32(0)
				return _sqlite3CorruptError(tls, int32(70782))
			}
			iKey = _walNextHash(tls, iKey)
		}
		if iRead != 0 {
			break
		}
		goto _1
	_1:
		;
		iHash = iHash - 1
	}
	*(*Tu32)(piRead) = iRead
	return SQLITE_OK
}

func _walFramePage(tls *libc.TLS, iFrame Tu32) (r int32) {
	var iHash int32
	iHash = int32((uint64(iFrame+4096) - (uint64(4096) - uint64(136)/uint64(4)) - 1) / 4096)
	return iHash
}

func _walHashGet(tls *libc.TLS, pWal uintptr, iHash int32, pLoc uintptr) (r int32) {
	var rc int32
	rc = _walIndexPage(tls, pWal, iHash, pLoc+8)
	if (*TWalHashLoc)(unsafe.Pointer(pLoc)).FaPgno != 0 {
		(*TWalHashLoc)(unsafe.Pointer(pLoc)).FaHash = (*TWalHashLoc)(unsafe.Pointer(pLoc)).FaPgno + 4096*4
		if iHash == 0 {
			(*TWalHashLoc)(unsafe.Pointer(pLoc)).FaPgno = (*TWalHashLoc)(unsafe.Pointer(pLoc)).FaPgno + uintptr(uint64(136)/uint64(4))*4
			(*TWalHashLoc)(unsafe.Pointer(pLoc)).FiZero = uint32(0)
		} else {
			(*TWalHashLoc)(unsafe.Pointer(pLoc)).FiZero = uint32(uint64(4096) - uint64(136)/uint64(4) + uint64((iHash-1)*4096))
		}
	} else {
		if rc == SQLITE_OK {
			rc = int32(SQLITE_ERROR)
		}
	}
	return rc
}

func _walIndexClose(tls *libc.TLS, pWal uintptr, isDelete int32) {
	var i int32
	if int32((*TWal)(unsafe.Pointer(pWal)).FexclusiveMode) == 2 || (*TWal)(unsafe.Pointer(pWal)).FbShmUnreliable != 0 {
		i = 0
		for {
			if !(i < (*TWal)(unsafe.Pointer(pWal)).FnWiData) {
				break
			}
			Xsqlite3_free(tls, *(*uintptr)(unsafe.Pointer((*TWal)(unsafe.Pointer(pWal)).FapWiData + uintptr(i)*8)))
			*(*uintptr)(unsafe.Pointer((*TWal)(unsafe.Pointer(pWal)).FapWiData + uintptr(i)*8)) = uintptr(0)
			goto _1
		_1:
			;
			i = i + 1
		}
	}
	if int32((*TWal)(unsafe.Pointer(pWal)).FexclusiveMode) != 2 {
		_sqlite3OsShmUnmap(tls, (*TWal)(unsafe.Pointer(pWal)).FpDbFd, isDelete)
	}
}

func _walIteratorNext(tls *libc.TLS, p uintptr, piPage unsafe.Pointer, piFrame unsafe.Pointer) (r int32) {
	var i int32
	var iMin, iPg, iRet, v2 Tu32
	var pSegment uintptr
	iRet = uint32(0xFFFFFFFF)
	if (*TWalIterator)(unsafe.Pointer(p)).FnPagemap != 0 {
		for (*TWalIterator)(unsafe.Pointer(p)).FiPrior < (*TWalIterator)(unsafe.Pointer(p)).FnPagemap {
			(*TWalIterator)(unsafe.Pointer(p)).FiPrior = (*TWalIterator)(unsafe.Pointer(p)).FiPrior + 1
			if *(*Tu32)(unsafe.Pointer((*(*TWalSegment)(unsafe.Pointer(p + 16))).FaPgno + uintptr((*TWalIterator)(unsafe.Pointer(p)).FiPrior)*4)) != 0 {
				iRet = (*TWalIterator)(unsafe.Pointer(p)).FiPrior
				*(*Tu32)(piFrame) = *(*Tu32)(unsafe.Pointer((*(*TWalSegment)(unsafe.Pointer(p + 16))).FaPgno + uintptr((*TWalIterator)(unsafe.Pointer(p)).FiPrior)*4))
				break
			}
		}
	} else {
		iMin = (*TWalIterator)(unsafe.Pointer(p)).FiPrior
		i = (*TWalIterator)(unsafe.Pointer(p)).FnSegment - 1
		for {
			if !(i >= 0) {
				break
			}
			pSegment = p + 16 + uintptr(i)*32
			for (*TWalSegment)(unsafe.Pointer(pSegment)).FiNext < (*TWalSegment)(unsafe.Pointer(pSegment)).FnEntry {
				iPg = *(*Tu32)(unsafe.Pointer((*TWalSegment)(unsafe.Pointer(pSegment)).FaPgno + uintptr(*(*Tht_slot)(unsafe.Pointer((*TWalSegment)(unsafe.Pointer(pSegment)).FaIndex + uintptr((*TWalSegment)(unsafe.Pointer(pSegment)).FiNext)*2)))*4))
				if iPg > iMin {
					if iPg < iRet {
						iRet = iPg
						*(*Tu32)(piFrame) = uint32((*TWalSegment)(unsafe.Pointer(pSegment)).FiZero + int32(*(*Tht_slot)(unsafe.Pointer((*TWalSegment)(unsafe.Pointer(pSegment)).FaIndex + uintptr((*TWalSegment)(unsafe.Pointer(pSegment)).FiNext)*2))))
					}
					break
				}
				(*TWalSegment)(unsafe.Pointer(pSegment)).FiNext = (*TWalSegment)(unsafe.Pointer(pSegment)).FiNext + 1
			}
			goto _1
		_1:
			;
			i = i - 1
		}
	}
	v2 = iRet
	(*TWalIterator)(unsafe.Pointer(p)).FiPrior = v2
	*(*Tu32)(piPage) = v2
	return libc.BoolInt32(iRet == 4294967295)
}

func _walLockExclusive(tls *libc.TLS, pWal uintptr, lockIdx int32, n int32) (r int32) {
	var rc int32
	if (*TWal)(unsafe.Pointer(pWal)).FexclusiveMode != 0 {
		return SQLITE_OK
	}
	rc = _sqlite3OsShmLock(tls, (*TWal)(unsafe.Pointer(pWal)).FpDbFd, lockIdx, n, int32(10))
	if rc == SQLITE_OK {
		*(*Tu32)(unsafe.Pointer(pWal + 140)) |= uint32((int32(1)<<n - int32(1)) << (int32(8) + lockIdx))
	}
	return rc
}

func _walLockShared(tls *libc.TLS, pWal uintptr, lockIdx int32) (r int32) {
	var rc int32
	if (*TWal)(unsafe.Pointer(pWal)).FexclusiveMode != 0 {
		return SQLITE_OK
	}
	rc = _sqlite3OsShmLock(tls, (*TWal)(unsafe.Pointer(pWal)).FpDbFd, lockIdx, int32(1), int32(6))
	if rc == SQLITE_OK {
		*(*Tu32)(unsafe.Pointer(pWal + 140)) |= uint32(int32(1) << lockIdx)
	}
	return rc
}

func _walTryBeginRead(tls *libc.TLS, pWal uintptr, pChanged unsafe.Pointer, useWal int32, pCnt unsafe.Pointer) (r int32) {
	var cnt, i, mxI, nDelay, rc, v1 int32
	var mxFrame, mxReadMark, thisMark Tu32
	var pInfo uintptr
	rc = SQLITE_OK
	*(*int32)(pCnt) = *(*int32)(pCnt) + 1
	if *(*int32)(pCnt) > 5 {
		nDelay = int32(1)
		cnt = *(*int32)(pCnt) & int32(-1)
		if cnt > 100 {
			return int32(SQLITE_PROTOCOL)
		}
		if *(*int32)(pCnt) >= 10 {
			nDelay = (cnt - 9) * (cnt - 9) * 39
		}
		_sqlite3OsSleep(tls, (*TWal)(unsafe.Pointer(pWal)).FpVfs, nDelay)
		*(*int32)(pCnt) &= int32(-1)
	}
	if !(useWal != 0) {
		if int32((*TWal)(unsafe.Pointer(pWal)).FbShmUnreliable) == 0 {
			rc = _walIndexReadHdr(tls, pWal, pChanged)
		}
		if rc == 5 {
			if *(*uintptr)(unsafe.Pointer((*TWal)(unsafe.Pointer(pWal)).FapWiData)) == 0 {
				rc = -int32(1)
			} else {
				v1 = _walLockShared(tls, pWal, int32(WAL_RECOVER_LOCK))
				rc = v1
				if SQLITE_OK == v1 {
					_walUnlockShared(tls, pWal, int32(WAL_RECOVER_LOCK))
					rc = -int32(1)
				} else {
					if rc == 5 {
						rc = int32(261)
					}
				}
			}
		}
		if rc != SQLITE_OK {
			return rc
		} else {
			if (*TWal)(unsafe.Pointer(pWal)).FbShmUnreliable != 0 {
				return _walBeginShmUnreliable(tls, pWal, pChanged)
			}
		}
	}
	pInfo = _walCkptInfo(tls, pWal)
	_modernc_seh_inject(tls, pWal)
	if !(useWal != 0) && libc.AtomicLoadNUint32(pInfo, int32(0)) == (*TWal)(unsafe.Pointer(pWal)).Fhdr.FmxFrame && ((*TWal)(unsafe.Pointer(pWal)).FbGetSnapshot == 0 && (*TWal)(unsafe.Pointer(pWal)).FpSnapshot == 0 || (*TWal)(unsafe.Pointer(pWal)).Fhdr.FmxFrame == 0) {
		rc = _walLockShared(tls, pWal, int32(3))
		_walShmBarrier(tls, pWal)
		if rc == SQLITE_OK {
			if libc.Xmemcmp(tls, _walIndexHdr(tls, pWal), pWal+72, uint64(48)) != 0 {
				_walUnlockShared(tls, pWal, int32(3))
				return -int32(1)
			}
			(*TWal)(unsafe.Pointer(pWal)).FreadLock = 0
			return SQLITE_OK
		} else {
			if rc != 5 {
				return rc
			}
		}
	}
	mxReadMark = uint32(0)
	mxI = 0
	mxFrame = (*TWal)(unsafe.Pointer(pWal)).Fhdr.FmxFrame
	if (*TWal)(unsafe.Pointer(pWal)).FpSnapshot != 0 && (*TWalIndexHdr)(unsafe.Pointer((*TWal)(unsafe.Pointer(pWal)).FpSnapshot)).FmxFrame < mxFrame {
		mxFrame = (*TWalIndexHdr)(unsafe.Pointer((*TWal)(unsafe.Pointer(pWal)).FpSnapshot)).FmxFrame
	}
	i = int32(1)
	for {
		if !(i < int32(5)) {
			break
		}
		thisMark = libc.AtomicLoadNUint32(pInfo+4+uintptr(i)*4, int32(0))
		_modernc_seh_inject(tls, pWal)
		if mxReadMark <= thisMark && thisMark <= mxFrame {
			mxReadMark = thisMark
			mxI = i
		}
		goto _2
	_2:
		;
		i = i + 1
	}
	if int32((*TWal)(unsafe.Pointer(pWal)).FreadOnly)&2 == 0 && (mxReadMark < mxFrame || mxI == 0) {
		i = int32(1)
		for {
			if !(i < int32(5)) {
				break
			}
			rc = _walLockExclusive(tls, pWal, int32(3)+i, int32(1))
			if rc == SQLITE_OK {
				libc.AtomicStoreNUint32(pInfo+4+uintptr(i)*4, mxFrame, int32(0))
				mxReadMark = mxFrame
				mxI = i
				_walUnlockExclusive(tls, pWal, int32(3)+i, int32(1))
				break
			} else {
				if rc != 5 {
					return rc
				}
			}
			goto _3
		_3:
			;
			i = i + 1
		}
	}
	if mxI == 0 {
		if rc == 5 {
			v1 = -int32(1)
		} else {
			v1 = int32(1288)
		}
		return v1
	}
	rc = _walLockShared(tls, pWal, int32(3)+mxI)
	if rc != 0 {
		if rc&255 == 5 {
			v1 = -int32(1)
		} else {
			v1 = rc
		}
		return v1
	}
	(*TWal)(unsafe.Pointer(pWal)).FminFrame = uint32(int32(libc.AtomicLoadNUint32(pInfo, int32(0))) + 1)
	_modernc_seh_inject(tls, pWal)
	_walShmBarrier(tls, pWal)
	if libc.AtomicLoadNUint32(pInfo+4+uintptr(mxI)*4, int32(0)) != mxReadMark || libc.Xmemcmp(tls, _walIndexHdr(tls, pWal), pWal+72, uint64(48)) != 0 {
		_walUnlockShared(tls, pWal, int32(3)+mxI)
		return -int32(1)
	} else {
		(*TWal)(unsafe.Pointer(pWal)).FreadLock = int16(mxI)
	}
	return rc
}

func _walUnlockExclusive(tls *libc.TLS, pWal uintptr, lockIdx int32, n int32) {
	if (*TWal)(unsafe.Pointer(pWal)).FexclusiveMode != 0 {
		return
	}
	_sqlite3OsShmLock(tls, (*TWal)(unsafe.Pointer(pWal)).FpDbFd, lockIdx, n, int32(9))
	*(*Tu32)(unsafe.Pointer(pWal + 140)) &= uint32(^((int32(1)<<n - int32(1)) << (int32(8) + lockIdx)))
}

func _walUnlockShared(tls *libc.TLS, pWal uintptr, lockIdx int32) {
	if (*TWal)(unsafe.Pointer(pWal)).FexclusiveMode != 0 {
		return
	}
	_sqlite3OsShmLock(tls, (*TWal)(unsafe.Pointer(pWal)).FpDbFd, lockIdx, int32(1), int32(5))
	*(*Tu32)(unsafe.Pointer(pWal + 140)) &= uint32(^(int32(1) << lockIdx))
}

func _walWriteOneFrame(tls *libc.TLS, p unsafe.Pointer, pPage uintptr, nTruncate int32, iOffset Tsqlite3_int64) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var pData uintptr
	var rc int32
	var _ [24]Tu8
	pData = (*TPgHdr)(unsafe.Pointer(pPage)).FpData
	_walEncodeFrame(tls, *(*uintptr)(p), (*TPgHdr)(unsafe.Pointer(pPage)).Fpgno, uint32(nTruncate), pData, bp)
	rc = _walWriteToLog(tls, p, bp, int32(24), iOffset)
	if rc != 0 {
		return rc
	}
	rc = _walWriteToLog(tls, p, pData, *(*int32)(unsafe.Add(p, 28)), int64(uint64(iOffset)+24))
	return rc
}

type TunixFileId = struct {
	Fdev Tdev_t
	Fino Tu64
}

const F_OK = 0

const MAP_SHARED = 1

const MAX_PATHNAME = 512

const O_RDONLY = 0

const PROT_READ = 1

const SQLITE_DEFAULT_FILE_PERMISSIONS = 420

const SQLITE_DEFAULT_PROXYDIR_PERMISSIONS = 493

const SQLITE_FSFLAGS_IS_MSDOS = 1

type TDbPath = struct {
	Frc       int32
	FnSymlink int32
	FzOut     uintptr
	FnOut     int32
	FnUsed    int32
}

type TUnixUnusedFd = struct {
	Ffd    int32
	Fflags int32
	FpNext uintptr
}

type Tblkcnt_t = int64

type Tgid_t = uint32

type Tuid_t = uint32

type TunixShm = struct {
	FpShmNode   uintptr
	FpNext      uintptr
	FhasMutex   Tu8
	Fid         Tu8
	FsharedMask Tu16
	FexclMask   Tu16
}

type TunixShmNode = struct {
	FpInode     uintptr
	FpShmMutex  uintptr
	FzFilename  uintptr
	FhShm       int32
	FszRegion   int32
	FnRegion    Tu16
	FisReadonly Tu8
	FisUnlocked Tu8
	FapRegion   uintptr
	FnRef       int32
	FpFirst     uintptr
	FaLock      [8]int32
}

type Tunix_syscall = struct {
	FzName    uintptr
	FpCurrent Tsqlite3_syscall_ptr
	FpDefault Tsqlite3_syscall_ptr
}

func Xsqlite3_value_type(tls *libc.TLS, pVal uintptr) (r int32) {
	return int32(_aType[int32((*Tsqlite3_value)(unsafe.Pointer(pVal)).Fflags)&63])
}

func _anotherValidCursor(tls *libc.TLS, pCur uintptr) (r int32) {
	var pOther uintptr
	pOther = (*TBtShared)(unsafe.Pointer((*TBtCursor)(unsafe.Pointer(pCur)).FpBt)).FpCursor
	for {
		if !(pOther != 0) {
			break
		}
		if pOther != pCur && int32((*TBtCursor)(unsafe.Pointer(pOther)).FeState) == CURSOR_VALID && (*TBtCursor)(unsafe.Pointer(pOther)).FpPage == (*TBtCursor)(unsafe.Pointer(pCur)).FpPage {
			return _sqlite3CorruptError(tls, int32(82292))
		}
		goto _1
	_1:
		;
		pOther = (*TBtCursor)(unsafe.Pointer(pOther)).FpNext
	}
	return SQLITE_OK
}

func _btreeComputeFreeSpace(tls *libc.TLS, pPage uintptr) (r int32) {
	var data uintptr
	var hdr Tu8
	var iCellFirst, iCellLast, nFree, pc, top, usableSize int32
	var next, size Tu32
	usableSize = int32((*TBtShared)(unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FpBt)).FusableSize)
	hdr = (*TMemPage)(unsafe.Pointer(pPage)).FhdrOffset
	data = (*TMemPage)(unsafe.Pointer(pPage)).FaData
	top = (int32(*(*Tu8)(unsafe.Pointer(data + uintptr(int32(hdr)+5))))<<int32(8)|int32(*(*Tu8)(unsafe.Pointer(data + uintptr(int32(hdr)+5) + 1)))-1)&65535 + 1
	iCellFirst = int32(hdr) + 8 + int32((*TMemPage)(unsafe.Pointer(pPage)).FchildPtrSize) + int32(2)*int32((*TMemPage)(unsafe.Pointer(pPage)).FnCell)
	iCellLast = usableSize - 4
	pc = int32(*(*Tu8)(unsafe.Pointer(data + uintptr(int32(hdr)+1))))<<8 | int32(*(*Tu8)(unsafe.Pointer(data + uintptr(int32(hdr)+1) + 1)))
	nFree = int32(*(*Tu8)(unsafe.Pointer(data + uintptr(int32(hdr)+7)))) + top
	if pc > 0 {
		if pc < top {
			return _sqlite3CorruptError(tls, int32(75305))
		}
		for int32(1) != 0 {
			if pc > iCellLast {
				return _sqlite3CorruptError(tls, int32(75310))
			}
			next = uint32(int32(*(*Tu8)(unsafe.Pointer(data + uintptr(pc))))<<int32(8) | int32(*(*Tu8)(unsafe.Pointer(data + uintptr(pc) + 1))))
			size = uint32(int32(*(*Tu8)(unsafe.Pointer(data + uintptr(pc+2))))<<int32(8) | int32(*(*Tu8)(unsafe.Pointer(data + uintptr(pc+2) + 1))))
			if size < 4 && _sqlite3FaultSim(tls, int32(422)) == SQLITE_OK {
				return _sqlite3CorruptError(tls, int32(75319))
			}
			nFree = int32(uint32(nFree) + size)
			if next < uint32(pc)+size+4 {
				break
			}
			pc = int32(next)
		}
		if next > 0 {
			return _sqlite3CorruptError(tls, int32(75327))
		}
		if uint32(pc)+size > uint32(usableSize) {
			return _sqlite3CorruptError(tls, int32(75331))
		}
	}
	if nFree > usableSize || nFree < iCellFirst {
		return _sqlite3CorruptError(tls, int32(75343))
	}
	(*TMemPage)(unsafe.Pointer(pPage)).FnFree = int32(uint16(nFree - iCellFirst))
	return SQLITE_OK
}

func _btreePageFromDbPage(tls *libc.TLS, pDbPage uintptr, pgno TPgno, pBt uintptr) (r uintptr) {
	var pPage uintptr
	var v1 int32
	pPage = _sqlite3PagerGetExtra(tls, pDbPage)
	if pgno != (*TMemPage)(unsafe.Pointer(pPage)).Fpgno {
		(*TMemPage)(unsafe.Pointer(pPage)).FaData = _sqlite3PagerGetData(tls, pDbPage)
		(*TMemPage)(unsafe.Pointer(pPage)).FpDbPage = pDbPage
		(*TMemPage)(unsafe.Pointer(pPage)).FpBt = pBt
		(*TMemPage)(unsafe.Pointer(pPage)).Fpgno = pgno
		if pgno == 1 {
			v1 = int32(100)
		} else {
			v1 = 0
		}
		(*TMemPage)(unsafe.Pointer(pPage)).FhdrOffset = uint8(v1)
	}
	return pPage
}

func _closePendingFds(tls *libc.TLS, pFile uintptr) {
	var p, pInode, pNext uintptr
	pInode = (*TunixFile)(unsafe.Pointer(pFile)).FpInode
	p = (*TunixInodeInfo)(unsafe.Pointer(pInode)).FpUnused
	for {
		if !(p != 0) {
			break
		}
		pNext = (*TUnixUnusedFd)(unsafe.Pointer(p)).FpNext
		_robust_close(tls, pFile, (*TUnixUnusedFd)(unsafe.Pointer(p)).Ffd, int32(42251))
		Xsqlite3_free(tls, p)
		goto _1
	_1:
		;
		p = pNext
	}
	(*TunixInodeInfo)(unsafe.Pointer(pInode)).FpUnused = uintptr(0)
}

func _hasHotJournal(tls *libc.TLS, pPager uintptr, pExists unsafe.Pointer) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var jrnlOpen, rc int32
	var nPage TPgno
	var pVfs uintptr
	var _ int32
	var _ int32
	var _ Tu8
	var _ int32
	pVfs = (*TPager)(unsafe.Pointer(pPager)).FpVfs
	rc = SQLITE_OK
	*(*int32)(unsafe.Pointer(bp)) = int32(1)
	jrnlOpen = libc.BoolInt32(!!((*Tsqlite3_file)(unsafe.Pointer((*TPager)(unsafe.Pointer(pPager)).Fjfd)).FpMethods != uintptr(0)))
	*(*int32)(pExists) = 0
	if !(jrnlOpen != 0) {
		rc = _sqlite3OsAccess(tls, pVfs, (*TPager)(unsafe.Pointer(pPager)).FzJournal, SQLITE_ACCESS_EXISTS, bp)
	}
	if rc == SQLITE_OK && *(*int32)(unsafe.Pointer(bp)) != 0 {
		*(*int32)(unsafe.Pointer(bp + 4)) = 0
		rc = _sqlite3OsCheckReservedLock(tls, (*TPager)(unsafe.Pointer(pPager)).Ffd, bp+4)
		if rc == SQLITE_OK && !(*(*int32)(unsafe.Pointer(bp + 4)) != 0) {
			rc = _pagerPagecount(tls, pPager, unsafe.Pointer(&nPage))
			if rc == SQLITE_OK {
				if nPage == 0 && !(jrnlOpen != 0) {
					_sqlite3BeginBenignMalloc(tls)
					if _pagerLockDb(tls, pPager, int32(RESERVED_LOCK)) == SQLITE_OK {
						_sqlite3OsDelete(tls, pVfs, (*TPager)(unsafe.Pointer(pPager)).FzJournal, 0)
						if !((*TPager)(unsafe.Pointer(pPager)).FexclusiveMode != 0) {
							_pagerUnlockDb(tls, pPager, int32(SHARED_LOCK))
						}
					}
					_sqlite3EndBenignMalloc(tls)
				} else {
					if !(jrnlOpen != 0) {
						*(*int32)(unsafe.Pointer(bp + 8)) = int32(2049)
						rc = _sqlite3OsOpen(tls, pVfs, (*TPager)(unsafe.Pointer(pPager)).FzJournal, (*TPager)(unsafe.Pointer(pPager)).Fjfd, *(*int32)(unsafe.Pointer(bp + 8)), bp+8)
					}
					if rc == SQLITE_OK {
						*(*Tu8)(unsafe.Pointer(bp + 12)) = uint8(0)
						rc = _sqlite3OsRead(tls, (*TPager)(unsafe.Pointer(pPager)).Fjfd, bp+12, int32(1), 0)
						if rc == int32(522) {
							rc = SQLITE_OK
						}
						if !(jrnlOpen != 0) {
							_sqlite3OsClose(tls, (*TPager)(unsafe.Pointer(pPager)).Fjfd)
						}
						*(*int32)(pExists) = libc.BoolInt32(int32(*(*Tu8)(unsafe.Pointer(bp + 12))) != 0)
					} else {
						if rc == 14 {
							*(*int32)(pExists) = int32(1)
							rc = SQLITE_OK
						}
					}
				}
			}
		}
	}
	return rc
}

func _memdbEnlarge(tls *libc.TLS, p uintptr, newSz Tsqlite3_int64) (r int32) {
	var pNew uintptr
	if (*TMemStore)(unsafe.Pointer(p)).FmFlags&2 == 0 || (*TMemStore)(unsafe.Pointer(p)).FnMmap > 0 {
		return int32(SQLITE_FULL)
	}
	if newSz > (*TMemStore)(unsafe.Pointer(p)).FszMax {
		return int32(SQLITE_FULL)
	}
	newSz = newSz * 2
	if newSz > (*TMemStore)(unsafe.Pointer(p)).FszMax {
		newSz = (*TMemStore)(unsafe.Pointer(p)).FszMax
	}
	pNew = _sqlite3Realloc(tls, (*TMemStore)(unsafe.Pointer(p)).FaData, uint64(newSz))
	if pNew == 0 {
		return int32(3082)
	}
	(*TMemStore)(unsafe.Pointer(p)).FaData = pNew
	(*TMemStore)(unsafe.Pointer(p)).FszAlloc = newSz
	return SQLITE_OK
}

func _pagerExclusiveLock(tls *libc.TLS, pPager uintptr) (r int32) {
	var eOrigLock Tu8
	var rc int32
	eOrigLock = (*TPager)(unsafe.Pointer(pPager)).FeLock
	rc = _pagerLockDb(tls, pPager, int32(EXCLUSIVE_LOCK))
	if rc != SQLITE_OK {
		_pagerUnlockDb(tls, pPager, int32(eOrigLock))
	}
	return rc
}

func _pagerLockDb(tls *libc.TLS, pPager uintptr, eLock int32) (r int32) {
	var rc, v1 int32
	rc = SQLITE_OK
	if int32((*TPager)(unsafe.Pointer(pPager)).FeLock) < eLock || int32((*TPager)(unsafe.Pointer(pPager)).FeLock) == int32(5) {
		if (*TPager)(unsafe.Pointer(pPager)).FnoLock != 0 {
			v1 = SQLITE_OK
		} else {
			v1 = _sqlite3OsLock(tls, (*TPager)(unsafe.Pointer(pPager)).Ffd, eLock)
		}
		rc = v1
		if rc == SQLITE_OK && (int32((*TPager)(unsafe.Pointer(pPager)).FeLock) != int32(5) || eLock == 4) {
			(*TPager)(unsafe.Pointer(pPager)).FeLock = uint8(eLock)
		}
	}
	return rc
}

func _pagerOpenWalIfPresent(tls *libc.TLS, pPager uintptr) (r int32) {
	var nPage TPgno
	var rc int32
	var _ int32
	rc = SQLITE_OK
	if !((*TPager)(unsafe.Pointer(pPager)).FtempFile != 0) {
		bp := tls.Alloc(16)
		defer tls.Free(16)
		rc = _sqlite3OsAccess(tls, (*TPager)(unsafe.Pointer(pPager)).FpVfs, (*TPager)(unsafe.Pointer(pPager)).FzWal, SQLITE_ACCESS_EXISTS, bp)
		if rc == SQLITE_OK {
			if *(*int32)(unsafe.Pointer(bp)) != 0 {
				rc = _pagerPagecount(tls, pPager, unsafe.Pointer(&nPage))
				if rc != 0 {
					return rc
				}
				if nPage == 0 {
					rc = _sqlite3OsDelete(tls, (*TPager)(unsafe.Pointer(pPager)).FpVfs, (*TPager)(unsafe.Pointer(pPager)).FzWal, 0)
				} else {
					rc = _sqlite3PagerOpenWal(tls, pPager, nil)
				}
			} else {
				if int32((*TPager)(unsafe.Pointer(pPager)).FjournalMode) == 5 {
					(*TPager)(unsafe.Pointer(pPager)).FjournalMode = uint8(PAGER_JOURNALMODE_DELETE)
				}
			}
		}
	}
	return rc
}

func _pagerPagecount(tls *libc.TLS, pPager uintptr, pnPage unsafe.Pointer) (r int32) {
	var nPage TPgno
	var rc int32
	var _ Ti64
	nPage = _sqlite3WalDbsize(tls, (*TPager)(unsafe.Pointer(pPager)).FpWal)
	if nPage == 0 && (*Tsqlite3_file)(unsafe.Pointer((*TPager)(unsafe.Pointer(pPager)).Ffd)).FpMethods != 0 {
		bp := tls.Alloc(16)
		defer tls.Free(16)
		*(*Ti64)(unsafe.Pointer(bp)) = 0
		rc = _sqlite3OsFileSize(tls, (*TPager)(unsafe.Pointer(pPager)).Ffd, bp)
		if rc != SQLITE_OK {
			return rc
		}
		nPage = uint32((*(*Ti64)(unsafe.Pointer(bp)) + (*TPager)(unsafe.Pointer(pPager)).FpageSize - int64(1)) / (*TPager)(unsafe.Pointer(pPager)).FpageSize)
	}
	if nPage > (*TPager)(unsafe.Pointer(pPager)).FmxPgno {
		(*TPager)(unsafe.Pointer(pPager)).FmxPgno = nPage
	}
	*(*TPgno)(pnPage) = nPage
	return SQLITE_OK
}

func _pagerUnlockDb(tls *libc.TLS, pPager uintptr, eLock int32) (r int32) {
	var rc, v1 int32
	rc = SQLITE_OK
	if (*Tsqlite3_file)(unsafe.Pointer((*TPager)(unsafe.Pointer(pPager)).Ffd)).FpMethods != 0 {
		if (*TPager)(unsafe.Pointer(pPager)).FnoLock != 0 {
			v1 = SQLITE_OK
		} else {
			v1 = _sqlite3OsUnlock(tls, (*TPager)(unsafe.Pointer(pPager)).Ffd, eLock)
		}
		rc = v1
		if int32((*TPager)(unsafe.Pointer(pPager)).FeLock) != int32(5) {
			(*TPager)(unsafe.Pointer(pPager)).FeLock = uint8(eLock)
		}
	}
	(*TPager)(unsafe.Pointer(pPager)).FchangeCountDone = (*TPager)(unsafe.Pointer(pPager)).FtempFile
	return rc
}

func _pcache1EnforceMaxPage(tls *libc.TLS, pCache uintptr) {
	var p, pGroup, v1 uintptr
	var v2 bool
	pGroup = (*TPCache1)(unsafe.Pointer(pCache)).FpGroup
	for {
		if v2 = (*TPGroup)(unsafe.Pointer(pGroup)).FnPurgeable > (*TPGroup)(unsafe.Pointer(pGroup)).FnMaxPage; v2 {
			v1 = (*TPGroup)(unsafe.Pointer(pGroup)).Flru.FpLruPrev
			p = v1
		}
		if !(v2 && int32((*TPgHdr1)(unsafe.Pointer(v1)).FisAnchor) == 0) {
			break
		}
		_pcache1PinPage(tls, p)
		_pcache1RemoveFromHash(tls, p, int32(1))
	}
	if (*TPCache1)(unsafe.Pointer(pCache)).FnPage == 0 && (*TPCache1)(unsafe.Pointer(pCache)).FpBulk != 0 {
		Xsqlite3_free(tls, (*TPCache1)(unsafe.Pointer(pCache)).FpBulk)
		v1 = uintptr(0)
		(*TPCache1)(unsafe.Pointer(pCache)).FpFree = v1
		(*TPCache1)(unsafe.Pointer(pCache)).FpBulk = v1
	}
}

func _releaseInodeInfo(tls *libc.TLS, pFile uintptr) {
	var pInode uintptr
	pInode = (*TunixFile)(unsafe.Pointer(pFile)).FpInode
	if pInode != 0 {
		(*TunixInodeInfo)(unsafe.Pointer(pInode)).FnRef = (*TunixInodeInfo)(unsafe.Pointer(pInode)).FnRef - 1
		if (*TunixInodeInfo)(unsafe.Pointer(pInode)).FnRef == 0 {
			Xsqlite3_mutex_enter(tls, (*TunixInodeInfo)(unsafe.Pointer(pInode)).FpLockMutex)
			_closePendingFds(tls, pFile)
			Xsqlite3_mutex_leave(tls, (*TunixInodeInfo)(unsafe.Pointer(pInode)).FpLockMutex)
			if (*TunixInodeInfo)(unsafe.Pointer(pInode)).FpPrev != 0 {
				(*TunixInodeInfo)(unsafe.Pointer((*TunixInodeInfo)(unsafe.Pointer(pInode)).FpPrev)).FpNext = (*TunixInodeInfo)(unsafe.Pointer(pInode)).FpNext
			} else {
				_inodeList = (*TunixInodeInfo)(unsafe.Pointer(pInode)).FpNext
			}
			if (*TunixInodeInfo)(unsafe.Pointer(pInode)).FpNext != 0 {
				(*TunixInodeInfo)(unsafe.Pointer((*TunixInodeInfo)(unsafe.Pointer(pInode)).FpNext)).FpPrev = (*TunixInodeInfo)(unsafe.Pointer(pInode)).FpPrev
			}
			Xsqlite3_mutex_free(tls, (*TunixInodeInfo)(unsafe.Pointer(pInode)).FpLockMutex)
			Xsqlite3_free(tls, pInode)
		}
	}
}

func _setPendingFd(tls *libc.TLS, pFile uintptr) {
	var p, pInode uintptr
	pInode = (*TunixFile)(unsafe.Pointer(pFile)).FpInode
	p = (*TunixFile)(unsafe.Pointer(pFile)).FpPreallocatedUnused
	(*TUnixUnusedFd)(unsafe.Pointer(p)).FpNext = (*TunixInodeInfo)(unsafe.Pointer(pInode)).FpUnused
	(*TunixInodeInfo)(unsafe.Pointer(pInode)).FpUnused = p
	(*TunixFile)(unsafe.Pointer(pFile)).Fh = -int32(1)
	(*TunixFile)(unsafe.Pointer(pFile)).FpPreallocatedUnused = uintptr(0)
}

func _sqlite3BtreeCheckpoint(tls *libc.TLS, p uintptr, eMode int32, pnLog uintptr, pnCkpt uintptr) (r int32) {
	var pBt uintptr
	var rc int32
	rc = SQLITE_OK
	if p != 0 {
		pBt = (*TBtree)(unsafe.Pointer(p)).FpBt
		_sqlite3BtreeEnter(tls, p)
		if int32((*TBtShared)(unsafe.Pointer(pBt)).FinTransaction) != TRANS_NONE {
			rc = int32(SQLITE_LOCKED)
		} else {
			rc = _sqlite3PagerCheckpoint(tls, (*TBtShared)(unsafe.Pointer(pBt)).FpPager, (*TBtree)(unsafe.Pointer(p)).Fdb, eMode, pnLog, pnCkpt)
		}
		_sqlite3BtreeLeave(tls, p)
	}
	return rc
}

func _sqlite3BtreeEnterAll(tls *libc.TLS, db uintptr) {
	if int32((*Tsqlite3)(unsafe.Pointer(db)).FnoSharedCache) == 0 {
		_btreeEnterAll(tls, db)
	}
}

func _sqlite3BtreeGetPageSize(tls *libc.TLS, p uintptr) (r int32) {
	return int32((*TBtShared)(unsafe.Pointer((*TBtree)(unsafe.Pointer(p)).FpBt)).FpageSize)
}

func _sqlite3BtreeIsReadonly(tls *libc.TLS, p uintptr) (r int32) {
	return libc.BoolInt32(int32((*TBtShared)(unsafe.Pointer((*TBtree)(unsafe.Pointer(p)).FpBt)).FbtsFlags)&1 != 0)
}

func _sqlite3BtreeLeaveAll(tls *libc.TLS, db uintptr) {
	if int32((*Tsqlite3)(unsafe.Pointer(db)).FnoSharedCache) == 0 {
		_btreeLeaveAll(tls, db)
	}
}

func _sqlite3BtreeRollback(tls *libc.TLS, p uintptr, tripCode int32, writeOnly int32) (r int32) {
	var pBt, pPage1 uintptr
	var rc, rc2, rc21, v1 int32
	pBt = (*TBtree)(unsafe.Pointer(p)).FpBt
	_sqlite3BtreeEnter(tls, p)
	if tripCode == SQLITE_OK {
		v1 = _saveAllCursors(tls, pBt, uint32(0), uintptr(0))
		tripCode = v1
		rc = v1
		if rc != 0 {
			writeOnly = 0
		}
	} else {
		rc = SQLITE_OK
	}
	if tripCode != 0 {
		rc2 = _sqlite3BtreeTripAllCursors(tls, p, tripCode, writeOnly)
		if rc2 != SQLITE_OK {
			rc = rc2
		}
	}
	if int32((*TBtree)(unsafe.Pointer(p)).FinTrans) == 2 {
		rc21 = _sqlite3PagerRollback(tls, (*TBtShared)(unsafe.Pointer(pBt)).FpPager)
		if rc21 != SQLITE_OK {
			rc = rc21
		}
		if _btreeGetPage(tls, pBt, uint32(1), unsafe.Pointer(&pPage1), 0) == SQLITE_OK {
			_btreeSetNPage(tls, pBt, pPage1)
			_releasePageOne(tls, pPage1)
		}
		(*TBtShared)(unsafe.Pointer(pBt)).FinTransaction = uint8(TRANS_READ)
		_btreeClearHasContent(tls, pBt)
	}
	_btreeEndTransaction(tls, p)
	_sqlite3BtreeLeave(tls, p)
	return rc
}

func _sqlite3BtreeSharable(tls *libc.TLS, p uintptr) (r int32) {
	return int32((*TBtree)(unsafe.Pointer(p)).Fsharable)
}

func _sqlite3HexToInt(tls *libc.TLS, h int32) (r Tu8) {
	h = h + int32(9)*(int32(1)&(h>>6))
	return uint8(h & int32(15))
}

func _sqlite3LookasideUsed(tls *libc.TLS, db uintptr, pHighwater unsafe.Pointer) (r int32) {
	var nFree, nInit Tu32
	nInit = _countLookasideSlots(tls, (*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FpInit)
	nFree = _countLookasideSlots(tls, (*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FpFree)
	nInit = nInit + _countLookasideSlots(tls, (*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FpSmallInit)
	nFree = nFree + _countLookasideSlots(tls, (*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FpSmallFree)
	if pHighwater != nil {
		*(*int32)(pHighwater) = int32((*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FnSlot - nInit)
	}
	return int32((*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FnSlot - (nInit + nFree))
}

func _sqlite3PagerBegin(tls *libc.TLS, pPager uintptr, exFlag int32, subjInMemory int32) (r int32) {
	var rc int32
	rc = SQLITE_OK
	if (*TPager)(unsafe.Pointer(pPager)).FerrCode != 0 {
		return (*TPager)(unsafe.Pointer(pPager)).FerrCode
	}
	(*TPager)(unsafe.Pointer(pPager)).FsubjInMemory = uint8(subjInMemory)
	if int32((*TPager)(unsafe.Pointer(pPager)).FeState) == 1 {
		if (*TPager)(unsafe.Pointer(pPager)).FpWal != 0 {
			if (*TPager)(unsafe.Pointer(pPager)).FexclusiveMode != 0 && _sqlite3WalExclusiveMode(tls, (*TPager)(unsafe.Pointer(pPager)).FpWal, -int32(1)) != 0 {
				rc = _pagerLockDb(tls, pPager, int32(EXCLUSIVE_LOCK))
				if rc != SQLITE_OK {
					return rc
				}
				_sqlite3WalExclusiveMode(tls, (*TPager)(unsafe.Pointer(pPager)).FpWal, int32(1))
			}
			rc = _sqlite3WalBeginWriteTransaction(tls, (*TPager)(unsafe.Pointer(pPager)).FpWal)
		} else {
			rc = _pagerLockDb(tls, pPager, int32(RESERVED_LOCK))
			if rc == SQLITE_OK && exFlag != 0 {
				rc = _pager_wait_on_lock(tls, pPager, int32(EXCLUSIVE_LOCK))
			}
		}
		if rc == SQLITE_OK {
			(*TPager)(unsafe.Pointer(pPager)).FeState = uint8(PAGER_WRITER_LOCKED)
			(*TPager)(unsafe.Pointer(pPager)).FdbHintSize = (*TPager)(unsafe.Pointer(pPager)).FdbSize
			(*TPager)(unsafe.Pointer(pPager)).FdbFileSize = (*TPager)(unsafe.Pointer(pPager)).FdbSize
			(*TPager)(unsafe.Pointer(pPager)).FdbOrigSize = (*TPager)(unsafe.Pointer(pPager)).FdbSize
			(*TPager)(unsafe.Pointer(pPager)).FjournalOff = 0
		}
	}
	return rc
}

func _sqlite3PagerClearCache(tls *libc.TLS, pPager uintptr) {
	if int32((*TPager)(unsafe.Pointer(pPager)).FtempFile) == 0 {
		_pager_reset(tls, pPager)
	}
}

func _sqlite3PagerCloseWal(tls *libc.TLS, pPager uintptr, db uintptr) (r int32) {
	var rc int32
	var _ int32
	rc = SQLITE_OK
	if !((*TPager)(unsafe.Pointer(pPager)).FpWal != 0) {
		bp := tls.Alloc(16)
		defer tls.Free(16)
		*(*int32)(unsafe.Pointer(bp)) = 0
		rc = _pagerLockDb(tls, pPager, int32(SHARED_LOCK))
		if rc == SQLITE_OK {
			rc = _sqlite3OsAccess(tls, (*TPager)(unsafe.Pointer(pPager)).FpVfs, (*TPager)(unsafe.Pointer(pPager)).FzWal, SQLITE_ACCESS_EXISTS, bp)
		}
		if rc == SQLITE_OK && *(*int32)(unsafe.Pointer(bp)) != 0 {
			rc = _pagerOpenWal(tls, pPager)
		}
	}
	if rc == SQLITE_OK && (*TPager)(unsafe.Pointer(pPager)).FpWal != 0 {
		rc = _pagerExclusiveLock(tls, pPager)
		if rc == SQLITE_OK {
			rc = _sqlite3WalClose(tls, (*TPager)(unsafe.Pointer(pPager)).FpWal, db, int32((*TPager)(unsafe.Pointer(pPager)).FwalSyncFlags), int32((*TPager)(unsafe.Pointer(pPager)).FpageSize), (*TPager)(unsafe.Pointer(pPager)).FpTmpSpace)
			(*TPager)(unsafe.Pointer(pPager)).FpWal = uintptr(0)
			_pagerFixMaplimit(tls, pPager)
			if rc != 0 && !((*TPager)(unsafe.Pointer(pPager)).FexclusiveMode != 0) {
				_pagerUnlockDb(tls, pPager, int32(SHARED_LOCK))
			}
		}
	}
	return rc
}

func _sqlite3PagerCommitPhaseOne(tls *libc.TLS, pPager uintptr, zSuper uintptr, noSync int32) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var nNew TPgno
	var pList uintptr
	var rc int32
	var _ uintptr
	rc = SQLITE_OK
	if (*TPager)(unsafe.Pointer(pPager)).FerrCode != 0 {
		return (*TPager)(unsafe.Pointer(pPager)).FerrCode
	}
	if _sqlite3FaultSim(tls, int32(400)) != 0 {
		return int32(SQLITE_IOERR)
	}
	if int32((*TPager)(unsafe.Pointer(pPager)).FeState) < 3 {
		return SQLITE_OK
	}
	if 0 == _pagerFlushOnCommit(tls, pPager, int32(1)) {
		_sqlite3BackupRestart(tls, (*TPager)(unsafe.Pointer(pPager)).FpBackup)
	} else {
		if (*TPager)(unsafe.Pointer(pPager)).FpWal != 0 {
			*(*uintptr)(unsafe.Pointer(bp)) = uintptr(0)
			pList = _sqlite3PcacheDirtyList(tls, (*TPager)(unsafe.Pointer(pPager)).FpPCache)
			if pList == 0 {
				rc = _sqlite3PagerGet(tls, pPager, uint32(1), bp, 0)
				pList = *(*uintptr)(unsafe.Pointer(bp))
				(*TPgHdr)(unsafe.Pointer(pList)).FpDirty = uintptr(0)
			}
			if pList != 0 {
				rc = _pagerWalFrames(tls, pPager, pList, (*TPager)(unsafe.Pointer(pPager)).FdbSize, int32(1))
			}
			_sqlite3PagerUnref(tls, *(*uintptr)(unsafe.Pointer(bp)))
			if rc == SQLITE_OK {
				_sqlite3PcacheCleanAll(tls, (*TPager)(unsafe.Pointer(pPager)).FpPCache)
			}
		} else {
			rc = _pager_incr_changecounter(tls, pPager, 0)
			if rc != SQLITE_OK {
				goto commit_phase_one_exit
			}
			rc = _writeSuperJournal(tls, pPager, zSuper)
			if rc != SQLITE_OK {
				goto commit_phase_one_exit
			}
			rc = _syncJournal(tls, pPager, 0)
			if rc != SQLITE_OK {
				goto commit_phase_one_exit
			}
			pList = _sqlite3PcacheDirtyList(tls, (*TPager)(unsafe.Pointer(pPager)).FpPCache)
			if true {
				rc = _pager_write_pagelist(tls, pPager, pList)
			}
			if rc != SQLITE_OK {
				goto commit_phase_one_exit
			}
			_sqlite3PcacheCleanAll(tls, (*TPager)(unsafe.Pointer(pPager)).FpPCache)
			if (*TPager)(unsafe.Pointer(pPager)).FdbSize > (*TPager)(unsafe.Pointer(pPager)).FdbFileSize {
				nNew = (*TPager)(unsafe.Pointer(pPager)).FdbSize - libc.BoolUint32((*TPager)(unsafe.Pointer(pPager)).FdbSize == (*TPager)(unsafe.Pointer(pPager)).FlckPgno)
				rc = _pager_truncate(tls, pPager, nNew)
				if rc != SQLITE_OK {
					goto commit_phase_one_exit
				}
			}
			if !(noSync != 0) {
				rc = _sqlite3PagerSync(tls, pPager, zSuper)
			}
		}
	}
	goto commit_phase_one_exit
commit_phase_one_exit:
	;
	if rc == SQLITE_OK && !((*TPager)(unsafe.Pointer(pPager)).FpWal != uintptr(0)) {
		(*TPager)(unsafe.Pointer(pPager)).FeState = uint8(PAGER_WRITER_FINISHED)
	}
	return rc
}

func _sqlite3PagerGetJournalMode(tls *libc.TLS, pPager uintptr) (r int32) {
	return int32((*TPager)(unsafe.Pointer(pPager)).FjournalMode)
}

func _sqlite3PagerPagecount(tls *libc.TLS, pPager uintptr, pnPage unsafe.Pointer) {
	*(*int32)(pnPage) = int32((*TPager)(unsafe.Pointer(pPager)).FdbSize)
}

func _sqlite3PagerSync(tls *libc.TLS, pPager uintptr, zSuper uintptr) (r int32) {
	var pArg uintptr
	var rc int32
	rc = SQLITE_OK
	pArg = zSuper
	rc = _sqlite3OsFileControl(tls, (*TPager)(unsafe.Pointer(pPager)).Ffd, int32(SQLITE_FCNTL_SYNC), pArg)
	if rc == 12 {
		rc = SQLITE_OK
	}
	if rc == SQLITE_OK && !((*TPager)(unsafe.Pointer(pPager)).FnoSync != 0) {
		rc = _sqlite3OsSync(tls, (*TPager)(unsafe.Pointer(pPager)).Ffd, int32((*TPager)(unsafe.Pointer(pPager)).FsyncFlags))
	}
	return rc
}

func _sqlite3PcacheMove(tls *libc.TLS, p uintptr, newPgno TPgno) {
	var pCache, pOther, pXPage uintptr
	pCache = (*TPgHdr)(unsafe.Pointer(p)).FpCache
	pOther = (*(*func(*libc.TLS, uintptr, uint32, int32) uintptr)(unsafe.Pointer(&struct{ uintptr }{_sqlite3Config.Fpcache2.FxFetch})))(tls, (*TPCache)(unsafe.Pointer(pCache)).FpCache, newPgno, 0)
	if pOther != 0 {
		pXPage = (*Tsqlite3_pcache_page)(unsafe.Pointer(pOther)).FpExtra
		(*TPgHdr)(unsafe.Pointer(pXPage)).FnRef = (*TPgHdr)(unsafe.Pointer(pXPage)).FnRef + 1
		(*TPCache)(unsafe.Pointer(pCache)).FnRefSum = (*TPCache)(unsafe.Pointer(pCache)).FnRefSum + 1
		_sqlite3PcacheDrop(tls, pXPage)
	}
	(*(*func(*libc.TLS, uintptr, uintptr, uint32, uint32))(unsafe.Pointer(&struct{ uintptr }{_sqlite3Config.Fpcache2.FxRekey})))(tls, (*TPCache)(unsafe.Pointer(pCache)).FpCache, (*TPgHdr)(unsafe.Pointer(p)).FpPage, (*TPgHdr)(unsafe.Pointer(p)).Fpgno, newPgno)
	(*TPgHdr)(unsafe.Pointer(p)).Fpgno = newPgno
	if int32((*TPgHdr)(unsafe.Pointer(p)).Fflags)&2 != 0 && int32((*TPgHdr)(unsafe.Pointer(p)).Fflags)&8 != 0 {
		_pcacheManageDirtyList(tls, p, uint8(PCACHE_DIRTYLIST_FRONT))
	}
}

func _sqlite3TempInMemory(tls *libc.TLS, db uintptr) (r int32) {
	return libc.BoolInt32(int32((*Tsqlite3)(unsafe.Pointer(db)).Ftemp_store) == 2)
}

func _sqlite3WalClose(tls *libc.TLS, pWal uintptr, db uintptr, sync_flags int32, nBuf int32, zBuf uintptr) (r int32) {
	var isDelete, rc, v1 int32
	var v2 bool
	var _ int32
	rc = SQLITE_OK
	if pWal != 0 {
		bp := tls.Alloc(16)
		defer tls.Free(16)
		isDelete = 0
		if v2 = zBuf != 0; v2 {
			v1 = _sqlite3OsLock(tls, (*TWal)(unsafe.Pointer(pWal)).FpDbFd, int32(SQLITE_LOCK_EXCLUSIVE))
			rc = v1
		}
		if v2 && SQLITE_OK == v1 {
			if int32((*TWal)(unsafe.Pointer(pWal)).FexclusiveMode) == WAL_NORMAL_MODE {
				(*TWal)(unsafe.Pointer(pWal)).FexclusiveMode = uint8(WAL_EXCLUSIVE_MODE)
			}
			rc = _sqlite3WalCheckpoint(tls, pWal, db, SQLITE_CHECKPOINT_PASSIVE, uintptr(0), uintptr(0), sync_flags, nBuf, zBuf, uintptr(0), uintptr(0))
			if rc == SQLITE_OK {
				*(*int32)(unsafe.Pointer(bp)) = -int32(1)
				_sqlite3OsFileControlHint(tls, (*TWal)(unsafe.Pointer(pWal)).FpDbFd, int32(SQLITE_FCNTL_PERSIST_WAL), bp)
				if *(*int32)(unsafe.Pointer(bp)) != 1 {
					isDelete = int32(1)
				} else {
					if (*TWal)(unsafe.Pointer(pWal)).FmxWalSize >= 0 {
						_walLimitSize(tls, pWal, 0)
					}
				}
			}
		}
		_walIndexClose(tls, pWal, isDelete)
		_sqlite3OsClose(tls, (*TWal)(unsafe.Pointer(pWal)).FpWalFd)
		if isDelete != 0 {
			_sqlite3BeginBenignMalloc(tls)
			_sqlite3OsDelete(tls, (*TWal)(unsafe.Pointer(pWal)).FpVfs, (*TWal)(unsafe.Pointer(pWal)).FzWalName, 0)
			_sqlite3EndBenignMalloc(tls)
		}
		Xsqlite3_free(tls, (*TWal)(unsafe.Pointer(pWal)).FapWiData)
		Xsqlite3_free(tls, pWal)
	}
	return rc
}

func _sqliteErrorFromPosixError(tls *libc.TLS, posixError int32, sqliteIOErr int32) (r int32) {
	switch posixError {
	case int32(EACCES):
		fallthrough
	case int32(EAGAIN):
		fallthrough
	case int32(ETIMEDOUT):
		fallthrough
	case int32(EBUSY):
		fallthrough
	case int32(EINTR):
		fallthrough
	case int32(ENOLCK):
		return int32(SQLITE_BUSY)
	case int32(EPERM):
		return int32(SQLITE_PERM)
	default:
		return sqliteIOErr
	}
	return r
}

func _storeLastErrno(tls *libc.TLS, pFile uintptr, error1 int32) {
	(*TunixFile)(unsafe.Pointer(pFile)).FlastErrno = error1
}

func _unixClose(tls *libc.TLS, id uintptr) (r int32) {
	var pFile, pInode uintptr
	var rc int32
	rc = SQLITE_OK
	pFile = id
	pInode = (*TunixFile)(unsafe.Pointer(pFile)).FpInode
	_verifyDbFile(tls, pFile)
	_unixUnlock(tls, id, NO_LOCK)
	_unixEnterMutex(tls)
	Xsqlite3_mutex_enter(tls, (*TunixInodeInfo)(unsafe.Pointer(pInode)).FpLockMutex)
	if (*TunixInodeInfo)(unsafe.Pointer(pInode)).FnLock != 0 {
		_setPendingFd(tls, pFile)
	}
	Xsqlite3_mutex_leave(tls, (*TunixInodeInfo)(unsafe.Pointer(pInode)).FpLockMutex)
	_releaseInodeInfo(tls, pFile)
	rc = _closeUnixFile(tls, id)
	_unixLeaveMutex(tls)
	return rc
}

func _unixEnterMutex(tls *libc.TLS) {
	Xsqlite3_mutex_enter(tls, _unixBigLock)
}

func _unixLeaveMutex(tls *libc.TLS) {
	Xsqlite3_mutex_leave(tls, _unixBigLock)
}

func _unixShmRegionPerMap(tls *libc.TLS) (r int32) {
	var pgsz, shmsz int32
	shmsz = int32(32768)
	pgsz = (*(*func(*libc.TLS) int32)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(25)].FpCurrent})))(tls)
	if pgsz < shmsz {
		return int32(1)
	}
	return pgsz / shmsz
}

func _unixUnlock(tls *libc.TLS, id uintptr, eFileLock int32) (r int32) {
	return _posixUnlock(tls, id, eFileLock, 0)
}

func _unixWrite(tls *libc.TLS, id uintptr, pBuf uintptr, amt int32, offset Tsqlite3_int64) (r int32) {
	var pFile uintptr
	var wrote, v1 int32
	pFile = id
	wrote = 0
	for {
		v1 = _seekAndWrite(tls, pFile, offset, pBuf, amt)
		wrote = v1
		if !(v1 < amt && wrote > 0) {
			break
		}
		amt = amt - wrote
		offset = offset + int64(wrote)
		pBuf = pBuf + uintptr(wrote)
	}
	if amt > wrote {
		if wrote < 0 && (*TunixFile)(unsafe.Pointer(pFile)).FlastErrno != 28 {
			return int32(778)
		} else {
			_storeLastErrno(tls, pFile, 0)
			return int32(SQLITE_FULL)
		}
	}
	return SQLITE_OK
}

func _walHash(tls *libc.TLS, iPage Tu32) (r int32) {
	return int32(iPage * 383 & uint32(8191))
}

func _walIndexReadHdr(tls *libc.TLS, pWal uintptr, pChanged unsafe.Pointer) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var bWriteLock, badHdr, rc, v1 int32
	var v4 bool
	var _ uintptr
	rc = _walIndexPage(tls, pWal, 0, bp)
	if rc != SQLITE_OK {
		if rc == int32(1288) {
			(*TWal)(unsafe.Pointer(pWal)).FbShmUnreliable = uint8(1)
			(*TWal)(unsafe.Pointer(pWal)).FexclusiveMode = uint8(WAL_HEAPMEMORY_MODE)
			*(*int32)(pChanged) = int32(1)
		} else {
			return rc
		}
	} else {
	}
	if *(*uintptr)(unsafe.Pointer(bp)) != 0 {
		v1 = _walIndexTryHdr(tls, pWal, pChanged)
	} else {
		v1 = int32(1)
	}
	badHdr = v1
	if badHdr != 0 {
		if int32((*TWal)(unsafe.Pointer(pWal)).FbShmUnreliable) == 0 && int32((*TWal)(unsafe.Pointer(pWal)).FreadOnly)&2 != 0 {
			v1 = _walLockShared(tls, pWal, WAL_WRITE_LOCK)
			rc = v1
			if SQLITE_OK == v1 {
				_walUnlockShared(tls, pWal, WAL_WRITE_LOCK)
				rc = int32(264)
			}
		} else {
			bWriteLock = int32((*TWal)(unsafe.Pointer(pWal)).FwriteLock)
			if v4 = bWriteLock != 0; !v4 {
				v1 = _walLockExclusive(tls, pWal, WAL_WRITE_LOCK, int32(1))
				rc = v1
			}
			if v4 || SQLITE_OK == v1 {
				if !(bWriteLock != 0) {
					(*TWal)(unsafe.Pointer(pWal)).FwriteLock = uint8(2)
				}
				v1 = _walIndexPage(tls, pWal, 0, bp)
				rc = v1
				if SQLITE_OK == v1 {
					badHdr = _walIndexTryHdr(tls, pWal, pChanged)
					if badHdr != 0 {
						rc = _walIndexRecover(tls, pWal)
						*(*int32)(pChanged) = int32(1)
					}
				}
				if bWriteLock == 0 {
					(*TWal)(unsafe.Pointer(pWal)).FwriteLock = uint8(0)
					_walUnlockExclusive(tls, pWal, WAL_WRITE_LOCK, int32(1))
				}
			}
		}
	}
	if badHdr == 0 && (*TWal)(unsafe.Pointer(pWal)).Fhdr.FiVersion != 3007000 {
		rc = _sqlite3CantopenError(tls, int32(69905))
	}
	if (*TWal)(unsafe.Pointer(pWal)).FbShmUnreliable != 0 {
		if rc != SQLITE_OK {
			_walIndexClose(tls, pWal, 0)
			(*TWal)(unsafe.Pointer(pWal)).FbShmUnreliable = uint8(0)
			if rc == int32(522) {
				rc = -int32(1)
			}
		}
		(*TWal)(unsafe.Pointer(pWal)).FexclusiveMode = uint8(WAL_NORMAL_MODE)
	}
	return rc
}

func _walPagesize(tls *libc.TLS, pWal uintptr) (r int32) {
	return int32((*TWal)(unsafe.Pointer(pWal)).Fhdr.FszPage)&65024 + int32((*TWal)(unsafe.Pointer(pWal)).Fhdr.FszPage)&1<<16
}

func _walSehCheckpoint(tls *libc.TLS, pWal uintptr, p uintptr) (r int32) {
	var a uintptr
	var rc int32
	a = p
	rc = (*TWalSehCheckpoint)(unsafe.Pointer(a)).Frc
	if rc == SQLITE_OK {
		rc = _walIndexReadHdr(tls, pWal, unsafe.Pointer((*TWalSehCheckpoint)(unsafe.Pointer(a)).FpisChanged))
		if (*TWalSehCheckpoint)(unsafe.Pointer(a)).FeMode2 > SQLITE_CHECKPOINT_PASSIVE {
		}
		if *(*int32)(unsafe.Pointer((*TWalSehCheckpoint)(unsafe.Pointer(a)).FpisChanged)) != 0 && (*Tsqlite3_io_methods)(unsafe.Pointer((*Tsqlite3_file)(unsafe.Pointer((*TWal)(unsafe.Pointer(pWal)).FpDbFd)).FpMethods)).FiVersion >= 3 {
			_sqlite3OsUnfetch(tls, (*TWal)(unsafe.Pointer(pWal)).FpDbFd, 0, uintptr(0))
		}
	}
	if rc == SQLITE_OK {
		_sqlite3FaultSim(tls, int32(660))
		if (*TWal)(unsafe.Pointer(pWal)).Fhdr.FmxFrame != 0 && _walPagesize(tls, pWal) != (*TWalSehCheckpoint)(unsafe.Pointer(a)).FnBuf {
			rc = _sqlite3CorruptError(tls, int32(71625))
		} else {
			if (*TWalSehCheckpoint)(unsafe.Pointer(a)).FeMode2 != -int32(1) {
				rc = _walCheckpoint(tls, pWal, (*TWalSehCheckpoint)(unsafe.Pointer(a)).Fdb, (*TWalSehCheckpoint)(unsafe.Pointer(a)).FeMode2, (*TWalSehCheckpoint)(unsafe.Pointer(a)).FxBusy2, (*TWalSehCheckpoint)(unsafe.Pointer(a)).FpBusyArg, (*TWalSehCheckpoint)(unsafe.Pointer(a)).Fsync_flags, (*TWalSehCheckpoint)(unsafe.Pointer(a)).FzBuf)
			}
		}
		if rc == SQLITE_OK || rc == 5 {
			if (*TWalSehCheckpoint)(unsafe.Pointer(a)).FpnLog != 0 {
				*(*int32)(unsafe.Pointer((*TWalSehCheckpoint)(unsafe.Pointer(a)).FpnLog)) = int32((*TWal)(unsafe.Pointer(pWal)).Fhdr.FmxFrame)
			}
			_modernc_seh_inject(tls, pWal)
			if (*TWalSehCheckpoint)(unsafe.Pointer(a)).FpnCkpt != 0 {
				*(*int32)(unsafe.Pointer((*TWalSehCheckpoint)(unsafe.Pointer(a)).FpnCkpt)) = int32((*TWalCkptInfo)(unsafe.Pointer(_walCkptInfo(tls, pWal))).FnBackfill)
			}
		}
	}
	return rc
}

func _walShmBarrier(tls *libc.TLS, pWal uintptr) {
	if int32((*TWal)(unsafe.Pointer(pWal)).FexclusiveMode) != 2 {
		_sqlite3OsShmBarrier(tls, (*TWal)(unsafe.Pointer(pWal)).FpDbFd)
	}
}

type TPager = struct {
	FpVfs              uintptr
	FexclusiveMode     Tu8
	FjournalMode       Tu8
	FuseJournal        Tu8
	FnoSync            Tu8
	FfullSync          Tu8
	FextraSync         Tu8
	FsyncFlags         Tu8
	FwalSyncFlags      Tu8
	FtempFile          Tu8
	FnoLock            Tu8
	FreadOnly          Tu8
	FmemDb             Tu8
	FmemVfs            Tu8
	FeState            Tu8
	FeLock             Tu8
	FchangeCountDone   Tu8
	FsetSuper          Tu8
	FdoNotSpill        Tu8
	FsubjInMemory      Tu8
	FbUseFetch         Tu8
	FhasHeldSharedLock Tu8
	FdbSize            TPgno
	FdbOrigSize        TPgno
	FdbFileSize        TPgno
	FdbHintSize        TPgno
	FerrCode           int32
	FnRec              int32
	FcksumInit         Tu32
	FnSubRec           Tu32
	FpInJournal        uintptr
	Ffd                uintptr
	Fjfd               uintptr
	Fsjfd              uintptr
	FjournalOff        Ti64
	FjournalHdr        Ti64
	FpBackup           uintptr
	FaSavepoint        uintptr
	FnSavepoint        int32
	FiDataVersion      Tu32
	FdbFileVers        [16]int8
	FnMmapOut          int32
	FszMmap            Tsqlite3_int64
	FpMmapFreelist     uintptr
	FnExtra            Tu16
	FnReserve          Ti16
	FvfsFlags          Tu32
	FsectorSize        Tu32
	FmxPgno            TPgno
	FlckPgno           TPgno
	FpageSize          Ti64
	FjournalSizeLimit  Ti64
	FzFilename         uintptr
	FzJournal          uintptr
	FxBusyHandler      uintptr
	FpBusyHandlerArg   uintptr
	FaStat             [4]Tu32
	FxReiniter         uintptr
	FxGet              uintptr
	FpTmpSpace         uintptr
	FpPCache           uintptr
	FpWal              uintptr
	FzWal              uintptr
}

type Tsqlite3rbu = struct {
	FeStage         int32
	FdbMain         uintptr
	FdbRbu          uintptr
	FzTarget        uintptr
	FzRbu           uintptr
	FzState         uintptr
	FzStateDb       [5]int8
	Frc             int32
	FzErrmsg        uintptr
	FnStep          int32
	FnProgress      Tsqlite3_int64
	Fobjiter        TRbuObjIter
	FzVfsName       uintptr
	FpTargetFd      uintptr
	FnPagePerSector int32
	FiOalSz         Ti64
	FnPhaseOneStep  Ti64
	FpRenameArg     uintptr
	FxRename        uintptr
	FiMaxFrame      Tu32
	FmLock          Tu32
	FnFrame         int32
	FnFrameAlloc    int32
	FaFrame         uintptr
	Fpgsz           int32
	FaBuf           uintptr
	FiWalCksum      Ti64
	FszTemp         Ti64
	FszTempLimit    Ti64
	FnRbu           int32
	FpRbuFd         uintptr
}

type TBitvec = struct {
	FiSize    Tu32
	FnSet     Tu32
	FiDivisor Tu32
	Fu        struct {
		FaHash   [0][124]Tu32
		FapSub   [0][62]uintptr
		FaBitmap [496]Tu8
	}
}

type TParse = struct {
	Fdb               uintptr
	FzErrMsg          uintptr
	FpVdbe            uintptr
	Frc               int32
	FnQueryLoop       TLogEst
	Fnested           Tu8
	FnTempReg         Tu8
	FisMultiWrite     Tu8
	FdisableLookaside Tu8
	FprepFlags        Tu8
	FwithinRJSubrtn   Tu8
	FmSubrtnSig       Tu8
	FeTriggerOp       Tu8
	FeOrconf          Tu8
	F__ccgo40         uint16
	FnRangeReg        int32
	FiRangeReg        int32
	FnErr             int32
	FnTab             int32
	FnMem             int32
	FszOpAlloc        int32
	FiSelfTab         int32
	FnNestSel         int32
	FnLabel           int32
	FnLabelAlloc      int32
	FaLabel           uintptr
	FpConstExpr       uintptr
	FpIdxEpr          uintptr
	FpIdxPartExpr     uintptr
	FwriteMask        TyDbMask
	FcookieMask       TyDbMask
	FnMaxArg          int32
	FnSelect          int32
	FnProgressSteps   Tu32
	FnTableLock       int32
	FpToplevel        uintptr
	FpTriggerTab      uintptr
	FpTriggerPrg      uintptr
	FpCleanup         uintptr
	FaTempReg         [8]int32
	FpOuterParse      uintptr
	FsNameToken       TToken
	Foldmask          Tu32
	Fnewmask          Tu32
	Fu1               struct {
		Fd  [0]struct{ FpReturning uintptr }
		Fcr struct {
			FaddrCrTab      int32
			FregRowid       int32
			FregRoot        int32
			FconstraintName TToken
		}
	}
	FpAinc        uintptr
	FaTableLock   uintptr
	FsLastToken   TToken
	FnVar         TynVar
	FaVnbmc       [2]Tu64
	FiPkSortOrder Tu8
	Fexplain      Tu8
	FeParseMode   Tu8
	FnVtabLock    int32
	FnHeight      int32
	FaddrExplain  int32
	FpVList       uintptr
	FpReprepare   uintptr
	FzTail        uintptr
	FpNewTable    uintptr
	FpNewIndex    uintptr
	FpNewTrigger  uintptr
	FzAuthContext uintptr
	FsArg         TToken
	FapVtabLock   uintptr
	FpWith        uintptr
	FpRename      uintptr
}

type TVdbe = struct {
	Fdb                 uintptr
	FppVPrev            uintptr
	FpVNext             uintptr
	FpParse             uintptr
	FnVar               TynVar
	FnMem               int32
	FnCursor            int32
	FcacheCtr           Tu32
	Fpc                 int32
	Frc                 int32
	FnChange            Ti64
	FiStatement         int32
	FiCurrentTime       Ti64
	FnFkConstraint      Ti64
	FnStmtDefCons       Ti64
	FnStmtDefImmCons    Ti64
	FaMem               uintptr
	FapArg              uintptr
	FapCsr              uintptr
	FaVar               uintptr
	FaOp                uintptr
	FnOp                int32
	FnOpAlloc           int32
	FaColName           uintptr
	FpResultRow         uintptr
	FzErrMsg            uintptr
	FpVList             uintptr
	FstartTime          Ti64
	FnResColumn         Tu16
	FnResAlloc          Tu16
	FerrorAction        Tu8
	FminWriteFileFormat Tu8
	FprepFlags          Tu8
	FeVdbeState         Tu8
	F__ccgo200          uint16
	FbtreeMask          TyDbMask
	FlockMask           TyDbMask
	FaCounter           [9]Tu32
	FzSql               uintptr
	FpFree              uintptr
	FpFrame             uintptr
	FpDelFrame          uintptr
	FnFrame             int32
	Fexpmask            Tu32
	Fsmimask            Tu32
	FpProgram           uintptr
	FpAuxData           uintptr
}

type TWalIterator = struct {
	F__ccgo_align [0]uint64
	FiPrior       Tu32
	FnSegment     int32
	FnPagemap     Tu32
}

type Tsize_t = uint64

type Tssize_t = int64

func Xsqlite3_backup_finish(tls *libc.TLS, p uintptr) (r int32) {
	var pSrcDb, pp uintptr
	var rc, v1 int32
	if p == 0 {
		return SQLITE_OK
	}
	pSrcDb = (*Tsqlite3_backup)(unsafe.Pointer(p)).FpSrcDb
	Xsqlite3_mutex_enter(tls, (*Tsqlite3)(unsafe.Pointer(pSrcDb)).Fmutex)
	_sqlite3BtreeEnter(tls, (*Tsqlite3_backup)(unsafe.Pointer(p)).FpSrc)
	if (*Tsqlite3_backup)(unsafe.Pointer(p)).FpDestDb != 0 {
		Xsqlite3_mutex_enter(tls, (*Tsqlite3)(unsafe.Pointer((*Tsqlite3_backup)(unsafe.Pointer(p)).FpDestDb)).Fmutex)
	}
	if (*Tsqlite3_backup)(unsafe.Pointer(p)).FpDestDb != 0 {
		(*TBtree)(unsafe.Pointer((*Tsqlite3_backup)(unsafe.Pointer(p)).FpSrc)).FnBackup = (*TBtree)(unsafe.Pointer((*Tsqlite3_backup)(unsafe.Pointer(p)).FpSrc)).FnBackup - 1
	}
	if (*Tsqlite3_backup)(unsafe.Pointer(p)).FisAttached != 0 {
		pp = _sqlite3PagerBackupPtr(tls, _sqlite3BtreePager(tls, (*Tsqlite3_backup)(unsafe.Pointer(p)).FpSrc))
		for *(*uintptr)(unsafe.Pointer(pp)) != p {
			pp = *(*uintptr)(unsafe.Pointer(pp)) + 72
		}
		*(*uintptr)(unsafe.Pointer(pp)) = (*Tsqlite3_backup)(unsafe.Pointer(p)).FpNext
	}
	if (*Tsqlite3_backup)(unsafe.Pointer(p)).FpDest != 0 {
		_sqlite3BtreeRollback(tls, (*Tsqlite3_backup)(unsafe.Pointer(p)).FpDest, SQLITE_OK, 0)
	}
	if (*Tsqlite3_backup)(unsafe.Pointer(p)).Frc == 101 {
		v1 = SQLITE_OK
	} else {
		v1 = (*Tsqlite3_backup)(unsafe.Pointer(p)).Frc
	}
	rc = v1
	if (*Tsqlite3_backup)(unsafe.Pointer(p)).FpDestDb != 0 {
		_sqlite3Error(tls, (*Tsqlite3_backup)(unsafe.Pointer(p)).FpDestDb, rc)
		_sqlite3LeaveMutexAndCloseZombie(tls, (*Tsqlite3_backup)(unsafe.Pointer(p)).FpDestDb)
	}
	_sqlite3BtreeLeave(tls, (*Tsqlite3_backup)(unsafe.Pointer(p)).FpSrc)
	if (*Tsqlite3_backup)(unsafe.Pointer(p)).FpDestDb != 0 {
		Xsqlite3_free(tls, p)
	}
	_sqlite3LeaveMutexAndCloseZombie(tls, pSrcDb)
	return rc
}

func Xsqlite3_txn_state(tls *libc.TLS, db uintptr, zSchema uintptr) (r int32) {
	var iDb, iTxn, nDb, x, v1 int32
	var pBt uintptr
	iTxn = -int32(1)
	Xsqlite3_mutex_enter(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	if zSchema != 0 {
		v1 = _sqlite3FindDbName(tls, db, zSchema)
		iDb = v1
		nDb = v1
		if iDb < 0 {
			nDb = nDb - 1
		}
	} else {
		iDb = 0
		nDb = (*Tsqlite3)(unsafe.Pointer(db)).FnDb - 1
	}
	for {
		if !(iDb <= nDb) {
			break
		}
		pBt = (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb)*32))).FpBt
		if pBt != 0 {
			v1 = _sqlite3BtreeTxnState(tls, pBt)
		} else {
			v1 = SQLITE_TXN_NONE
		}
		x = v1
		if x > iTxn {
			iTxn = x
		}
		goto _2
	_2:
		;
		iDb = iDb + 1
	}
	Xsqlite3_mutex_leave(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	return iTxn
}

func Xsqlite3_wal_autocheckpoint(tls *libc.TLS, db uintptr, nFrame int32) (r int32) {
	if nFrame > 0 {
		Xsqlite3_wal_hook(tls, db, __ccgo_fp(callback_sqlite3WalDefaultHook()), uintptr(int64(nFrame)))
	} else {
		Xsqlite3_wal_hook(tls, db, uintptr(0), uintptr(0))
	}
	return SQLITE_OK
}

func _addToBlockedList(tls *libc.TLS, db uintptr) {
	var pp uintptr
	pp = uintptr(unsafe.Pointer(&_sqlite3BlockedList))
	for {
		if !(*(*uintptr)(unsafe.Pointer(pp)) != 0 && (*Tsqlite3)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pp)))).FxUnlockNotify != (*Tsqlite3)(unsafe.Pointer(db)).FxUnlockNotify) {
			break
		}
		goto _1
	_1:
		;
		pp = *(*uintptr)(unsafe.Pointer(pp)) + 864
	}
	(*Tsqlite3)(unsafe.Pointer(db)).FpNextBlocked = *(*uintptr)(unsafe.Pointer(pp))
	*(*uintptr)(unsafe.Pointer(pp)) = db
}

func _checkOom(tls *libc.TLS, pCheck unsafe.Pointer) {
	*(*int32)(unsafe.Add(pCheck, 36)) = int32(SQLITE_NOMEM)
	*(*int32)(unsafe.Add(pCheck, 28)) = 0
	if *(*int32)(unsafe.Add(pCheck, 32)) == 0 {
		*(*int32)(unsafe.Add(pCheck, 32)) = *(*int32)(unsafe.Add(pCheck, 32)) + 1
	}
}

func _checkProgress(tls *libc.TLS, pCheck uintptr) {
	var db uintptr
	db = (*TIntegrityCk)(unsafe.Pointer(pCheck)).Fdb
	if libc.AtomicLoadNInt32(db+440, int32(0)) != 0 {
		(*TIntegrityCk)(unsafe.Pointer(pCheck)).Frc = int32(SQLITE_INTERRUPT)
		(*TIntegrityCk)(unsafe.Pointer(pCheck)).FnErr = (*TIntegrityCk)(unsafe.Pointer(pCheck)).FnErr + 1
		(*TIntegrityCk)(unsafe.Pointer(pCheck)).FmxErr = 0
	}
	if (*Tsqlite3)(unsafe.Pointer(db)).FxProgress != 0 {
		(*TIntegrityCk)(unsafe.Pointer(pCheck)).FnStep = (*TIntegrityCk)(unsafe.Pointer(pCheck)).FnStep + 1
		if (*TIntegrityCk)(unsafe.Pointer(pCheck)).FnStep%(*Tsqlite3)(unsafe.Pointer(db)).FnProgressOps == 0 && (*(*func(*libc.TLS, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3)(unsafe.Pointer(db)).FxProgress})))(tls, (*Tsqlite3)(unsafe.Pointer(db)).FpProgressArg) != 0 {
			(*TIntegrityCk)(unsafe.Pointer(pCheck)).Frc = int32(SQLITE_INTERRUPT)
			(*TIntegrityCk)(unsafe.Pointer(pCheck)).FnErr = (*TIntegrityCk)(unsafe.Pointer(pCheck)).FnErr + 1
			(*TIntegrityCk)(unsafe.Pointer(pCheck)).FmxErr = 0
		}
	}
}

func _connectionIsBusy(tls *libc.TLS, db uintptr) (r int32) {
	var j int32
	var pBt uintptr
	if (*Tsqlite3)(unsafe.Pointer(db)).FpVdbe != 0 {
		return int32(1)
	}
	j = 0
	for {
		if !(j < (*Tsqlite3)(unsafe.Pointer(db)).FnDb) {
			break
		}
		pBt = (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(j)*32))).FpBt
		if pBt != 0 && _sqlite3BtreeIsInBackup(tls, pBt) != 0 {
			return int32(1)
		}
		goto _1
	_1:
		;
		j = j + 1
	}
	return 0
}

func _dbpageBeginTrans(tls *libc.TLS, pTab uintptr) (r int32) {
	var db, pBt uintptr
	var i, rc int32
	db = (*TDbpageTable)(unsafe.Pointer(pTab)).Fdb
	rc = SQLITE_OK
	i = 0
	for {
		if !(rc == SQLITE_OK && i < (*Tsqlite3)(unsafe.Pointer(db)).FnDb) {
			break
		}
		pBt = (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(i)*32))).FpBt
		if pBt != 0 {
			rc = _sqlite3BtreeBeginTrans(tls, pBt, int32(1), nil)
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	return rc
}

func _freeTempSpace(tls *libc.TLS, pBt uintptr) {
	if (*TBtShared)(unsafe.Pointer(pBt)).FpTmpSpace != 0 {
		*(*uintptr)(unsafe.Pointer(pBt + 136)) -= uintptr(4)
		_sqlite3PageFree(tls, (*TBtShared)(unsafe.Pointer(pBt)).FpTmpSpace)
		(*TBtShared)(unsafe.Pointer(pBt)).FpTmpSpace = uintptr(0)
	}
}

func _functionDestroy(tls *libc.TLS, db uintptr, p uintptr) {
	var pDestructor uintptr
	pDestructor = *(*uintptr)(unsafe.Pointer(p + 64))
	if pDestructor != 0 {
		(*TFuncDestructor)(unsafe.Pointer(pDestructor)).FnRef = (*TFuncDestructor)(unsafe.Pointer(pDestructor)).FnRef - 1
		if (*TFuncDestructor)(unsafe.Pointer(pDestructor)).FnRef == 0 {
			(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TFuncDestructor)(unsafe.Pointer(pDestructor)).FxDestroy})))(tls, (*TFuncDestructor)(unsafe.Pointer(pDestructor)).FpUserData)
			_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), pDestructor)
		}
	}
}

func _last_valueFinalizeFunc(tls *libc.TLS, pCtx uintptr) {
	var p uintptr
	p = Xsqlite3_aggregate_context(tls, pCtx, int32(16))
	if p != 0 && (*TLastValueCtx)(unsafe.Pointer(p)).FpVal != 0 {
		Xsqlite3_result_value(tls, pCtx, (*TLastValueCtx)(unsafe.Pointer(p)).FpVal)
		Xsqlite3_value_free(tls, (*TLastValueCtx)(unsafe.Pointer(p)).FpVal)
		(*TLastValueCtx)(unsafe.Pointer(p)).FpVal = uintptr(0)
	}
}

func _last_valueInvFunc(tls *libc.TLS, pCtx uintptr, nArg int32, apArg uintptr) {
	var p uintptr
	_ = nArg
	_ = apArg
	p = Xsqlite3_aggregate_context(tls, pCtx, int32(16))
	if p != 0 {
		(*TLastValueCtx)(unsafe.Pointer(p)).FnVal = (*TLastValueCtx)(unsafe.Pointer(p)).FnVal - 1
		if (*TLastValueCtx)(unsafe.Pointer(p)).FnVal == 0 {
			Xsqlite3_value_free(tls, (*TLastValueCtx)(unsafe.Pointer(p)).FpVal)
			(*TLastValueCtx)(unsafe.Pointer(p)).FpVal = uintptr(0)
		}
	}
}

func _last_valueStepFunc(tls *libc.TLS, pCtx uintptr, nArg int32, apArg uintptr) {
	var p uintptr
	_ = nArg
	p = Xsqlite3_aggregate_context(tls, pCtx, int32(16))
	if p != 0 {
		Xsqlite3_value_free(tls, (*TLastValueCtx)(unsafe.Pointer(p)).FpVal)
		(*TLastValueCtx)(unsafe.Pointer(p)).FpVal = Xsqlite3_value_dup(tls, *(*uintptr)(unsafe.Pointer(apArg)))
		if (*TLastValueCtx)(unsafe.Pointer(p)).FpVal == 0 {
			Xsqlite3_result_error_nomem(tls, pCtx)
		} else {
			(*TLastValueCtx)(unsafe.Pointer(p)).FnVal = (*TLastValueCtx)(unsafe.Pointer(p)).FnVal + 1
		}
	}
}

func _pagerSyncHotJournal(tls *libc.TLS, pPager uintptr) (r int32) {
	var rc int32
	rc = SQLITE_OK
	if !((*TPager)(unsafe.Pointer(pPager)).FnoSync != 0) {
		rc = _sqlite3OsSync(tls, (*TPager)(unsafe.Pointer(pPager)).Fjfd, int32(SQLITE_SYNC_NORMAL))
	}
	if rc == SQLITE_OK {
		rc = _sqlite3OsFileSize(tls, (*TPager)(unsafe.Pointer(pPager)).Fjfd, pPager+104)
	}
	return rc
}

func _pcache1Destroy(tls *libc.TLS, p uintptr) {
	var pCache, pGroup uintptr
	pCache = p
	pGroup = (*TPCache1)(unsafe.Pointer(pCache)).FpGroup
	Xsqlite3_mutex_enter(tls, (*TPGroup)(unsafe.Pointer(pGroup)).Fmutex)
	if (*TPCache1)(unsafe.Pointer(pCache)).FnPage != 0 {
		_pcache1TruncateUnsafe(tls, pCache, uint32(0))
	}
	*(*uint32)(unsafe.Pointer(pGroup + 8)) -= (*TPCache1)(unsafe.Pointer(pCache)).FnMax
	*(*uint32)(unsafe.Pointer(pGroup + 12)) -= (*TPCache1)(unsafe.Pointer(pCache)).FnMin
	(*TPGroup)(unsafe.Pointer(pGroup)).FmxPinned = (*TPGroup)(unsafe.Pointer(pGroup)).FnMaxPage + 10 - (*TPGroup)(unsafe.Pointer(pGroup)).FnMinPage
	_pcache1EnforceMaxPage(tls, pCache)
	Xsqlite3_mutex_leave(tls, (*TPGroup)(unsafe.Pointer(pGroup)).Fmutex)
	Xsqlite3_free(tls, (*TPCache1)(unsafe.Pointer(pCache)).FpBulk)
	Xsqlite3_free(tls, (*TPCache1)(unsafe.Pointer(pCache)).FapHash)
	Xsqlite3_free(tls, pCache)
}

func _pcache1FetchNoMutex(tls *libc.TLS, p uintptr, iKey uint32, createFlag int32) (r uintptr) {
	var pCache, pPage uintptr
	pCache = p
	pPage = uintptr(0)
	pPage = *(*uintptr)(unsafe.Pointer((*TPCache1)(unsafe.Pointer(pCache)).FapHash + uintptr(iKey&((*TPCache1)(unsafe.Pointer(pCache)).FnHash-1))*8))
	for pPage != 0 && (*TPgHdr1)(unsafe.Pointer(pPage)).FiKey != iKey {
		pPage = (*TPgHdr1)(unsafe.Pointer(pPage)).FpNext
	}
	if pPage != 0 {
		if (*TPgHdr1)(unsafe.Pointer(pPage)).FpLruNext != 0 {
			return _pcache1PinPage(tls, pPage)
		} else {
			return pPage
		}
	} else {
		if createFlag != 0 {
			return _pcache1FetchStage2(tls, pCache, iKey, createFlag)
		} else {
			return uintptr(0)
		}
	}
	return r
}

func _pcache1ResizeHash(tls *libc.TLS, p uintptr) {
	var apNew, pNext, pPage, v2 uintptr
	var h uint32
	var i Tu32
	var nNew Tu64
	nNew = uint64(2) * uint64((*TPCache1)(unsafe.Pointer(p)).FnHash)
	if nNew < 256 {
		nNew = uint64(256)
	}
	Xsqlite3_mutex_leave(tls, (*TPGroup)(unsafe.Pointer((*TPCache1)(unsafe.Pointer(p)).FpGroup)).Fmutex)
	if (*TPCache1)(unsafe.Pointer(p)).FnHash != 0 {
		_sqlite3BeginBenignMalloc(tls)
	}
	apNew = _sqlite3MallocZero(tls, uint64(8)*nNew)
	if (*TPCache1)(unsafe.Pointer(p)).FnHash != 0 {
		_sqlite3EndBenignMalloc(tls)
	}
	Xsqlite3_mutex_enter(tls, (*TPGroup)(unsafe.Pointer((*TPCache1)(unsafe.Pointer(p)).FpGroup)).Fmutex)
	if apNew != 0 {
		i = uint32(0)
		for {
			if !(i < (*TPCache1)(unsafe.Pointer(p)).FnHash) {
				break
			}
			pNext = *(*uintptr)(unsafe.Pointer((*TPCache1)(unsafe.Pointer(p)).FapHash + uintptr(i)*8))
			for {
				v2 = pNext
				pPage = v2
				if !(v2 != 0) {
					break
				}
				h = uint32(uint64((*TPgHdr1)(unsafe.Pointer(pPage)).FiKey) & (nNew - uint64(1)))
				pNext = (*TPgHdr1)(unsafe.Pointer(pPage)).FpNext
				(*TPgHdr1)(unsafe.Pointer(pPage)).FpNext = *(*uintptr)(unsafe.Pointer(apNew + uintptr(h)*8))
				*(*uintptr)(unsafe.Pointer(apNew + uintptr(h)*8)) = pPage
			}
			goto _1
		_1:
			;
			i = i + 1
		}
		Xsqlite3_free(tls, (*TPCache1)(unsafe.Pointer(p)).FapHash)
		(*TPCache1)(unsafe.Pointer(p)).FapHash = apNew
		(*TPCache1)(unsafe.Pointer(p)).FnHash = uint32(nNew)
	}
}

func _pcache1TruncateUnsafe(tls *libc.TLS, pCache uintptr, iLimit uint32) {
	var h, iStop uint32
	var pPage, pp, v2 uintptr
	if (*TPCache1)(unsafe.Pointer(pCache)).FiMaxKey-iLimit < (*TPCache1)(unsafe.Pointer(pCache)).FnHash {
		h = iLimit & ((*TPCache1)(unsafe.Pointer(pCache)).FnHash - 1)
		iStop = (*TPCache1)(unsafe.Pointer(pCache)).FiMaxKey & ((*TPCache1)(unsafe.Pointer(pCache)).FnHash - 1)
	} else {
		h = (*TPCache1)(unsafe.Pointer(pCache)).FnHash / 2
		iStop = h - 1
	}
	for {
		pp = (*TPCache1)(unsafe.Pointer(pCache)).FapHash + uintptr(h)*8
		for {
			v2 = *(*uintptr)(unsafe.Pointer(pp))
			pPage = v2
			if !(v2 != 0) {
				break
			}
			if (*TPgHdr1)(unsafe.Pointer(pPage)).FiKey >= iLimit {
				(*TPCache1)(unsafe.Pointer(pCache)).FnPage = (*TPCache1)(unsafe.Pointer(pCache)).FnPage - 1
				*(*uintptr)(unsafe.Pointer(pp)) = (*TPgHdr1)(unsafe.Pointer(pPage)).FpNext
				if (*TPgHdr1)(unsafe.Pointer(pPage)).FpLruNext != 0 {
					_pcache1PinPage(tls, pPage)
				}
				_pcache1FreePage(tls, pPage)
			} else {
				pp = pPage + 24
			}
		}
		if h == iStop {
			break
		}
		h = (h + 1) & ((*TPCache1)(unsafe.Pointer(pCache)).FnHash - 1)
		goto _1
	_1:
	}
}

func _pcache1UnderMemoryPressure(tls *libc.TLS, pCache uintptr) (r int32) {
	if _pcache1_g.FnSlot != 0 && (*TPCache1)(unsafe.Pointer(pCache)).FszPage+(*TPCache1)(unsafe.Pointer(pCache)).FszExtra <= _pcache1_g.FszSlot {
		return libc.AtomicLoadNInt32(uintptr(unsafe.Pointer(&_pcache1_g))+140, int32(0))
	} else {
		return _sqlite3HeapNearlyFull(tls)
	}
	return r
}

func _removeFromBlockedList(tls *libc.TLS, db uintptr) {
	var pp uintptr
	pp = uintptr(unsafe.Pointer(&_sqlite3BlockedList))
	for {
		if !(*(*uintptr)(unsafe.Pointer(pp)) != 0) {
			break
		}
		if *(*uintptr)(unsafe.Pointer(pp)) == db {
			*(*uintptr)(unsafe.Pointer(pp)) = (*Tsqlite3)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pp)))).FpNextBlocked
			break
		}
		goto _1
	_1:
		;
		pp = *(*uintptr)(unsafe.Pointer(pp)) + 864
	}
}

func _setPageReferenced(tls *libc.TLS, pCheck unsafe.Pointer, iPg TPgno) {
	var v1 uintptr
	v1 = *(*uintptr)(unsafe.Add(pCheck, 16)) + uintptr(iPg/8)
	*(*Tu8)(unsafe.Pointer(v1)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v1))) | int32(1)<<(iPg&uint32(7)))
}

func _sqlite3Checkpoint(tls *libc.TLS, db uintptr, iDb int32, eMode int32, pnLog uintptr, pnCkpt uintptr) (r int32) {
	var bBusy, i, rc, v2 int32
	rc = SQLITE_OK
	bBusy = 0
	i = 0
	for {
		if !(i < (*Tsqlite3)(unsafe.Pointer(db)).FnDb && rc == SQLITE_OK) {
			break
		}
		if i == iDb || iDb == int32(12) {
			rc = _sqlite3BtreeCheckpoint(tls, (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(i)*32))).FpBt, eMode, pnLog, pnCkpt)
			pnLog = uintptr(0)
			pnCkpt = uintptr(0)
			if rc == 5 {
				bBusy = int32(1)
				rc = SQLITE_OK
			}
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	if rc == SQLITE_OK && bBusy != 0 {
		v2 = int32(SQLITE_BUSY)
	} else {
		v2 = rc
	}
	return v2
}

func _sqlite3CloseExtensions(tls *libc.TLS, db uintptr) {
	var i int32
	i = 0
	for {
		if !(i < (*Tsqlite3)(unsafe.Pointer(db)).FnExtension) {
			break
		}
		_sqlite3OsDlClose(tls, (*Tsqlite3)(unsafe.Pointer(db)).FpVfs, *(*uintptr)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaExtension + uintptr(i)*8)))
		goto _1
	_1:
		;
		i = i + 1
	}
	_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), (*Tsqlite3)(unsafe.Pointer(db)).FaExtension)
}

func _sqlite3DbNameToBtree(tls *libc.TLS, db uintptr, zDbName uintptr) (r uintptr) {
	var iDb, v1 int32
	var v2 uintptr
	if zDbName != 0 {
		v1 = _sqlite3FindDbName(tls, db, zDbName)
	} else {
		v1 = 0
	}
	iDb = v1
	if iDb < 0 {
		v2 = uintptr(0)
	} else {
		v2 = (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb)*32))).FpBt
	}
	return v2
}

func _sqlite3PagerBackupPtr(tls *libc.TLS, pPager uintptr) (r uintptr) {
	return pPager + 112
}

func _sqlite3PagerCacheStat(tls *libc.TLS, pPager uintptr, eStat int32, reset int32, pnVal unsafe.Pointer) {
	eStat = eStat - 7
	*(*Tu64)(pnVal) += uint64(*(*Tu32)(unsafe.Pointer(pPager + 248 + uintptr(eStat)*4)))
	if reset != 0 {
		*(*Tu32)(unsafe.Pointer(pPager + 248 + uintptr(eStat)*4)) = uint32(0)
	}
}

func _sqlite3TableLock(tls *libc.TLS, pParse uintptr, iDb int32, iTab TPgno, isWriteLock Tu8, zName uintptr) {
	if iDb == 1 {
		return
	}
	if !(_sqlite3BtreeSharable(tls, (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb)).FaDb + uintptr(iDb)*32))).FpBt) != 0) {
		return
	}
	_lockTable(tls, pParse, iDb, iTab, isWriteLock, zName)
}

func _sqlite3VdbeUsesBtree(tls *libc.TLS, p uintptr, i int32) {
	*(*TyDbMask)(unsafe.Pointer(p + 204)) |= uint32(1) << i
	if i != 1 && _sqlite3BtreeSharable(tls, (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).Fdb)).FaDb + uintptr(i)*32))).FpBt) != 0 {
		*(*TyDbMask)(unsafe.Pointer(p + 208)) |= uint32(1) << i
	}
}

func _sqlite3VtabDisconnect(tls *libc.TLS, db uintptr, p uintptr) {
	var pVTab, ppVTab uintptr
	ppVTab = p + 64 + 16
	for {
		if !(*(*uintptr)(unsafe.Pointer(ppVTab)) != 0) {
			break
		}
		if (*TVTable)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(ppVTab)))).Fdb == db {
			pVTab = *(*uintptr)(unsafe.Pointer(ppVTab))
			*(*uintptr)(unsafe.Pointer(ppVTab)) = (*TVTable)(unsafe.Pointer(pVTab)).FpNext
			_sqlite3VtabUnlock(tls, pVTab)
			break
		}
		goto _1
	_1:
		;
		ppVTab = *(*uintptr)(unsafe.Pointer(ppVTab)) + 40
	}
}

func _sqlite3WalDefaultHook(tls *libc.TLS, pClientData uintptr, db uintptr, zDb uintptr, nFrame int32) (r int32) {
	if nFrame >= int32(int64(pClientData)) {
		_sqlite3BeginBenignMalloc(tls)
		Xsqlite3_wal_checkpoint(tls, db, zDb)
		_sqlite3EndBenignMalloc(tls)
	}
	return SQLITE_OK
}

func _statClearCells(tls *libc.TLS, p uintptr) {
	var i int32
	if (*TStatPage)(unsafe.Pointer(p)).FaCell != 0 {
		i = 0
		for {
			if !(i < (*TStatPage)(unsafe.Pointer(p)).FnCell) {
				break
			}
			Xsqlite3_free(tls, (*(*TStatCell)(unsafe.Pointer((*TStatPage)(unsafe.Pointer(p)).FaCell + uintptr(i)*32))).FaOvfl)
			goto _1
		_1:
			;
			i = i + 1
		}
		Xsqlite3_free(tls, (*TStatPage)(unsafe.Pointer(p)).FaCell)
	}
	(*TStatPage)(unsafe.Pointer(p)).FnCell = 0
	(*TStatPage)(unsafe.Pointer(p)).FaCell = uintptr(0)
}

func _walCkptInfo(tls *libc.TLS, pWal uintptr) (r uintptr) {
	_modernc_seh_inject(tls, pWal)
	return *(*uintptr)(unsafe.Pointer((*TWal)(unsafe.Pointer(pWal)).FapWiData)) + uintptr(uint64(48)/uint64(2))*4
}

func _walIndexPage(tls *libc.TLS, pWal uintptr, iPage int32, ppPage uintptr) (r int32) {
	var v1 uintptr
	var v2 bool
	_modernc_seh_inject(tls, pWal)
	if v2 = (*TWal)(unsafe.Pointer(pWal)).FnWiData <= iPage; !v2 {
		v1 = *(*uintptr)(unsafe.Pointer((*TWal)(unsafe.Pointer(pWal)).FapWiData + uintptr(iPage)*8))
		*(*uintptr)(unsafe.Pointer(ppPage)) = v1
	}
	if v2 || v1 == 0 {
		return _walIndexPageRealloc(tls, pWal, iPage, ppPage)
	}
	return SQLITE_OK
}

func _walSehBeginWriteCheck(tls *libc.TLS, pWal uintptr, pNotUsed uintptr) (r int32) {
	_ = pNotUsed
	if libc.Xmemcmp(tls, pWal+72, _walIndexHdr(tls, pWal), uint64(48)) != 0 {
		return int32(517)
	}
	return SQLITE_OK
}

func _walWriteToLog(tls *libc.TLS, p unsafe.Pointer, pContent uintptr, iAmt int32, iOffset Tsqlite3_int64) (r int32) {
	var iFirstAmt, rc int32
	if iOffset < *(*Tsqlite3_int64)(unsafe.Add(p, 16)) && iOffset+int64(iAmt) >= *(*Tsqlite3_int64)(unsafe.Add(p, 16)) {
		iFirstAmt = int32(*(*Tsqlite3_int64)(unsafe.Add(p, 16)) - iOffset)
		rc = _sqlite3OsWrite(tls, *(*uintptr)(unsafe.Add(p, 8)), pContent, iFirstAmt, iOffset)
		if rc != 0 {
			return rc
		}
		iOffset = iOffset + int64(iFirstAmt)
		iAmt = iAmt - iFirstAmt
		pContent = uintptr(iFirstAmt) + pContent
		rc = _sqlite3OsSync(tls, *(*uintptr)(unsafe.Add(p, 8)), *(*int32)(unsafe.Add(p, 24))&3)
		if iAmt == 0 || rc != 0 {
			return rc
		}
	}
	rc = _sqlite3OsWrite(tls, *(*uintptr)(unsafe.Add(p, 8)), pContent, iAmt, iOffset)
	return rc
}

type t__predefined_ptrdiff_t = int64

type t__predefined_size_t = uint64

type TBtCursor = struct {
	FeState        Tu8
	FcurFlags      Tu8
	FcurPagerFlags Tu8
	Fhints         Tu8
	FskipNext      int32
	FpBtree        uintptr
	FaOverflow     uintptr
	FpKey          uintptr
	FpBt           uintptr
	FpNext         uintptr
	Finfo          TCellInfo
	FnKey          Ti64
	FpgnoRoot      TPgno
	FiPage         Ti8
	FcurIntKey     Tu8
	Fix            Tu16
	FaiIdx         [19]Tu16
	FpKeyInfo      uintptr
	FpPage         uintptr
	FapPage        [19]uintptr
}

type TCellInfo = struct {
	FnKey     Ti64
	FpPayload uintptr
	FnPayload Tu32
	FnLocal   Tu16
	FnSize    Tu16
}

type TDbPage = struct {
	FpPage      uintptr
	FpData      uintptr
	FpExtra     uintptr
	FpCache     uintptr
	FpDirty     uintptr
	FpPager     uintptr
	Fpgno       TPgno
	Fflags      Tu16
	FnRef       Ti64
	FpDirtyNext uintptr
	FpDirtyPrev uintptr
}

type TIntegrityCk = struct {
	FpBt     uintptr
	FpPager  uintptr
	FaPgRef  uintptr
	FnCkPage TPgno
	FmxErr   int32
	FnErr    int32
	Frc      int32
	FnStep   Tu32
	FnAbove  Tu8
	FzPfx    uintptr
	Fv0      TPgno
	Fv1      TPgno
	Fv2      int32
	FerrMsg  TStrAccum
	Fheap    uintptr
	Fdb      uintptr
	FnRow    Ti64
}

type TMem = struct {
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

type TMem0Global = struct {
	Fmutex          uintptr
	FalarmThreshold Tsqlite3_int64
	FhardLimit      Tsqlite3_int64
	FnearlyFull     int32
}

type TMemStore = struct {
	Fsz      Tsqlite3_int64
	FszAlloc Tsqlite3_int64
	FszMax   Tsqlite3_int64
	FaData   uintptr
	FpMutex  uintptr
	FnMmap   int32
	FmFlags  uint32
	FnRdLock int32
	FnWrLock int32
	FnRef    int32
	FzFName  uintptr
}

type TMemValue = struct {
	Fi      [0]Ti64
	FnZero  [0]int32
	FzPType [0]uintptr
	FpDef   [0]uintptr
	Fr      float64
}

type TNthValueCtx = struct {
	FnStep  Ti64
	FpValue uintptr
}

type TPCache = struct {
	FpDirty     uintptr
	FpDirtyTail uintptr
	FpSynced    uintptr
	FnRefSum    Ti64
	FszCache    int32
	FszSpill    int32
	FszPage     int32
	FszExtra    int32
	FbPurgeable Tu8
	FeCreate    Tu8
	FxStress    uintptr
	FpStress    uintptr
	FpCache     uintptr
}

type TSqlite3Config = struct {
	FbMemstat            int32
	FbCoreMutex          Tu8
	FbFullMutex          Tu8
	FbOpenUri            Tu8
	FbUseCis             Tu8
	FbSmallMalloc        Tu8
	FbExtraSchemaChecks  Tu8
	FmxStrlen            int32
	FneverCorrupt        int32
	FszLookaside         int32
	FnLookaside          int32
	FnStmtSpill          int32
	Fm                   Tsqlite3_mem_methods
	Fmutex               Tsqlite3_mutex_methods
	Fpcache2             Tsqlite3_pcache_methods2
	FpHeap               uintptr
	FnHeap               int32
	FmnReq               int32
	FmxReq               int32
	FszMmap              Tsqlite3_int64
	FmxMmap              Tsqlite3_int64
	FpPage               uintptr
	FszPage              int32
	FnPage               int32
	FmxParserStack       int32
	FsharedCacheEnabled  int32
	FszPma               Tu32
	FisInit              int32
	FinProgress          int32
	FisMutexInit         int32
	FisMallocInit        int32
	FisPCacheInit        int32
	FnRefInitMutex       int32
	FpInitMutex          uintptr
	FxLog                uintptr
	FpLogArg             uintptr
	FmxMemdbSize         Tsqlite3_int64
	FxTestCallback       uintptr
	FbLocaltimeFault     int32
	FxAltLocaltime       uintptr
	FiOnceResetThreshold int32
	FszSorterRef         Tu32
	FiPrngSeed           uint32
}

type TStatCursor = struct {
	Fbase       Tsqlite3_vtab_cursor
	FpStmt      uintptr
	FisEof      Tu8
	FisAgg      Tu8
	FiDb        int32
	FaPage      [32]TStatPage
	FiPage      int32
	FiPageno    Tu32
	FzName      uintptr
	FzPath      uintptr
	FzPagetype  uintptr
	FnPage      int32
	FnCell      int32
	FnMxPayload int32
	FnUnused    Ti64
	FnPayload   Ti64
	FiOffset    Ti64
	FszPage     Ti64
}

type TWal = struct {
	FpVfs                uintptr
	FpDbFd               uintptr
	FpWalFd              uintptr
	FiCallback           Tu32
	FmxWalSize           Ti64
	FnWiData             int32
	FszFirstBlock        int32
	FapWiData            uintptr
	FszPage              Tu32
	FreadLock            Ti16
	FsyncFlags           Tu8
	FexclusiveMode       Tu8
	FwriteLock           Tu8
	FckptLock            Tu8
	FreadOnly            Tu8
	FtruncateOnCommit    Tu8
	FsyncHeader          Tu8
	FpadToSectorBoundary Tu8
	FbShmUnreliable      Tu8
	Fhdr                 TWalIndexHdr
	FminFrame            Tu32
	FiReCksum            Tu32
	FzWalName            uintptr
	FnCkpt               Tu32
	FlockMask            Tu32
	FpFree               uintptr
	FpWiValue            uintptr
	FiWiPg               int32
	FiSysErrno           int32
	FpSnapshot           uintptr
	FbGetSnapshot        int32
}

type TWalWriter = struct {
	FpWal       uintptr
	FpFd        uintptr
	FiSyncPoint Tsqlite3_int64
	FsyncFlags  int32
	FszPage     int32
}

type Trbu_file = struct {
	Fbase         Tsqlite3_file
	FpReal        uintptr
	FpRbuVfs      uintptr
	FpRbu         uintptr
	Fsz           Ti64
	FopenFlags    int32
	FiCookie      Tu32
	FiWriteVer    Tu8
	FbNolock      Tu8
	FnShm         int32
	FapShm        uintptr
	FzDel         uintptr
	FzWal         uintptr
	FpWalFd       uintptr
	FpMainNext    uintptr
	FpMainRbuNext uintptr
}

type Tsqlite3 = struct {
	FpVfs                   uintptr
	FpVdbe                  uintptr
	FpDfltColl              uintptr
	Fmutex                  uintptr
	FaDb                    uintptr
	FnDb                    int32
	FmDbFlags               Tu32
	Fflags                  Tu64
	FlastRowid              Ti64
	FszMmap                 Ti64
	FnSchemaLock            Tu32
	FopenFlags              uint32
	FerrCode                int32
	FerrByteOffset          int32
	FerrMask                int32
	FiSysErrno              int32
	FdbOptFlags             Tu32
	Fenc                    Tu8
	FautoCommit             Tu8
	Ftemp_store             Tu8
	FmallocFailed           Tu8
	FbBenignMalloc          Tu8
	FdfltLockMode           Tu8
	FnextAutovac            int8
	FsuppressErr            Tu8
	FvtabOnConflict         Tu8
	FisTransactionSavepoint Tu8
	FmTrace                 Tu8
	FnoSharedCache          Tu8
	FnSqlExec               Tu8
	FeOpenState             Tu8
	FnFpDigit               Tu8
	FnextPagesize           int32
	FnChange                Ti64
	FnTotalChange           Ti64
	FaLimit                 [15]int32
	FnMaxSorterMmap         int32
	Finit1                  Tsqlite3InitInfo
	FnVdbeActive            int32
	FnVdbeRead              int32
	FnVdbeWrite             int32
	FnVdbeExec              int32
	FnVDestroy              int32
	FnExtension             int32
	FaExtension             uintptr
	Ftrace                  struct {
		FxV2     [0]uintptr
		FxLegacy uintptr
	}
	FpTraceArg          uintptr
	FxProfile           uintptr
	FpProfileArg        uintptr
	FpCommitArg         uintptr
	FxCommitCallback    uintptr
	FpRollbackArg       uintptr
	FxRollbackCallback  uintptr
	FpUpdateArg         uintptr
	FxUpdateCallback    uintptr
	FpAutovacPagesArg   uintptr
	FxAutovacDestr      uintptr
	FxAutovacPages      uintptr
	FpParse             uintptr
	FpPreUpdateArg      uintptr
	FxPreUpdateCallback uintptr
	FpPreUpdate         uintptr
	FxWalCallback       uintptr
	FpWalArg            uintptr
	FxCollNeeded        uintptr
	FxCollNeeded16      uintptr
	FpCollNeededArg     uintptr
	FpErr               uintptr
	Fu1                 struct {
		FnotUsed1      [0]float64
		FisInterrupted int32
		F__ccgo_pad2   [4]byte
	}
	Flookaside           TLookaside
	FxAuth               Tsqlite3_xauth
	FpAuthArg            uintptr
	FxProgress           uintptr
	FpProgressArg        uintptr
	FnProgressOps        uint32
	FnVTrans             int32
	FaModule             THash
	FpVtabCtx            uintptr
	FaVTrans             uintptr
	FpDisconnect         uintptr
	FaFunc               THash
	FaCollSeq            THash
	FbusyHandler         TBusyHandler
	FaDbStatic           [2]TDb
	FpSavepoint          uintptr
	FnAnalysisLimit      int32
	FbusyTimeout         int32
	FnSavepoint          int32
	FnStatement          int32
	FnDeferredCons       Ti64
	FnDeferredImmCons    Ti64
	FpnBytesFreed        uintptr
	FpDbData             uintptr
	FnSpill              Tu64
	FpBlockingConnection uintptr
	FpUnlockConnection   uintptr
	FpUnlockArg          uintptr
	FxUnlockNotify       uintptr
	FpNextBlocked        uintptr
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

type Ttime_t = int64

type Tpid_t = int32

type Tmode_t = uint16

func _pagerBeginReadTransaction(tls *libc.TLS, pPager uintptr) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var rc int32
	var _ int32
	*(*int32)(unsafe.Pointer(bp)) = 0
	_sqlite3WalEndReadTransaction(tls, (*TPager)(unsafe.Pointer(pPager)).FpWal)
	rc = _sqlite3WalBeginReadTransaction(tls, (*TPager)(unsafe.Pointer(pPager)).FpWal, bp)
	if rc != SQLITE_OK || *(*int32)(unsafe.Pointer(bp)) != 0 {
		_pager_reset(tls, pPager)
		if (*TPager)(unsafe.Pointer(pPager)).FbUseFetch != 0 {
			_sqlite3OsUnfetch(tls, (*TPager)(unsafe.Pointer(pPager)).Ffd, 0, uintptr(0))
		}
	}
	return rc
}

func _pagerFixMaplimit(tls *libc.TLS, pPager uintptr) {
	var fd uintptr
	var _ Tsqlite3_int64
	fd = (*TPager)(unsafe.Pointer(pPager)).Ffd
	if (*Tsqlite3_file)(unsafe.Pointer(fd)).FpMethods != 0 && (*Tsqlite3_io_methods)(unsafe.Pointer((*Tsqlite3_file)(unsafe.Pointer(fd)).FpMethods)).FiVersion >= 3 {
		bp := tls.Alloc(16)
		defer tls.Free(16)
		*(*Tsqlite3_int64)(unsafe.Pointer(bp)) = (*TPager)(unsafe.Pointer(pPager)).FszMmap
		(*TPager)(unsafe.Pointer(pPager)).FbUseFetch = libc.BoolUint8(*(*Tsqlite3_int64)(unsafe.Pointer(bp)) > int64(0))
		_setGetterMethod(tls, pPager)
		_sqlite3OsFileControlHint(tls, (*TPager)(unsafe.Pointer(pPager)).Ffd, int32(SQLITE_FCNTL_MMAP_SIZE), bp)
	}
}

func Xsqlite3_filename_journal(tls *libc.TLS, zFilename uintptr) (r uintptr) {
	if zFilename == 0 {
		return uintptr(0)
	}
	zFilename = _databaseName(tls, zFilename)
	zFilename = zFilename + uintptr(_sqlite3Strlen30(tls, zFilename)+1)
	for zFilename != 0 && *(*int8)(unsafe.Pointer(zFilename)) != 0 {
		zFilename = zFilename + uintptr(_sqlite3Strlen30(tls, zFilename)+1)
		zFilename = zFilename + uintptr(_sqlite3Strlen30(tls, zFilename)+1)
	}
	return zFilename + 1
}

func Xsqlite3_uri_key(tls *libc.TLS, zFilename uintptr, N int32) (r uintptr) {
	var v1 int32
	var v2 bool
	var v3 uintptr
	if zFilename == 0 || N < 0 {
		return uintptr(0)
	}
	zFilename = _databaseName(tls, zFilename)
	zFilename = zFilename + uintptr(_sqlite3Strlen30(tls, zFilename)+1)
	for {
		if v2 = zFilename != 0 && *(*int8)(unsafe.Pointer(zFilename)) != 0; v2 {
			v1 = N
			N = N - 1
		}
		if !(v2 && v1 > 0) {
			break
		}
		zFilename = zFilename + uintptr(_sqlite3Strlen30(tls, zFilename)+1)
		zFilename = zFilename + uintptr(_sqlite3Strlen30(tls, zFilename)+1)
	}
	if *(*int8)(unsafe.Pointer(zFilename)) != 0 {
		v3 = zFilename
	} else {
		v3 = uintptr(0)
	}
	return v3
}

func _databaseName(tls *libc.TLS, zName uintptr) (r uintptr) {
	for int32(*(*int8)(unsafe.Pointer(zName + uintptr(18446744073709551615)))) != 0 || int32(*(*int8)(unsafe.Pointer(zName + uintptr(18446744073709551614)))) != 0 || int32(*(*int8)(unsafe.Pointer(zName + uintptr(18446744073709551613)))) != 0 || int32(*(*int8)(unsafe.Pointer(zName + uintptr(18446744073709551612)))) != 0 {
		zName = zName - 1
	}
	return zName
}

func _uriParameter(tls *libc.TLS, zFilename uintptr, zParam uintptr) (r uintptr) {
	var x int32
	zFilename = zFilename + uintptr(_sqlite3Strlen30(tls, zFilename)+1)
	for zFilename != 0 && *(*int8)(unsafe.Pointer(zFilename)) != 0 {
		x = libc.Xstrcmp(tls, zFilename, zParam)
		zFilename = zFilename + uintptr(_sqlite3Strlen30(tls, zFilename)+1)
		if x == 0 {
			return zFilename
		}
		zFilename = zFilename + uintptr(_sqlite3Strlen30(tls, zFilename)+1)
	}
	return uintptr(0)
}

const SEEK_SET = 0

const SQLITE_BIGENDIAN = 0

func _first_valueFinalizeFunc(tls *libc.TLS, pCtx uintptr) {
	var p uintptr
	p = Xsqlite3_aggregate_context(tls, pCtx, int32(16))
	if p != 0 && (*TNthValueCtx)(unsafe.Pointer(p)).FpValue != 0 {
		Xsqlite3_result_value(tls, pCtx, (*TNthValueCtx)(unsafe.Pointer(p)).FpValue)
		Xsqlite3_value_free(tls, (*TNthValueCtx)(unsafe.Pointer(p)).FpValue)
		(*TNthValueCtx)(unsafe.Pointer(p)).FpValue = uintptr(0)
	}
}

func _first_valueStepFunc(tls *libc.TLS, pCtx uintptr, nArg int32, apArg uintptr) {
	var p uintptr
	p = Xsqlite3_aggregate_context(tls, pCtx, int32(16))
	if p != 0 && (*TNthValueCtx)(unsafe.Pointer(p)).FpValue == 0 {
		(*TNthValueCtx)(unsafe.Pointer(p)).FpValue = Xsqlite3_value_dup(tls, *(*uintptr)(unsafe.Pointer(apArg)))
		if !((*TNthValueCtx)(unsafe.Pointer(p)).FpValue != 0) {
			Xsqlite3_result_error_nomem(tls, pCtx)
		}
	}
	_ = nArg
}

func _sqlite3HeapNearlyFull(tls *libc.TLS) (r int32) {
	return libc.AtomicLoadNInt32(uintptr(unsafe.Pointer(&_mem0))+24, int32(0))
}
