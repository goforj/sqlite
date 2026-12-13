//go:build linux && amd64

// Code generated from modernc.org/sqlite v1.63.0. DO NOT EDIT.
package sqlpart4

import (
	libc "modernc.org/libc"
	unsafe "unsafe"
)

var _ unsafe.Pointer

func callbackXsqlite3_changes() func(tls *libc.TLS, db uintptr) (r int32) { return Xsqlite3_changes }
func callbackXsqlite3_changes64() func(tls *libc.TLS, db uintptr) (r Tsqlite3_int64) {
	return Xsqlite3_changes64
}
func callbackXsqlite3_collation_needed16() func(tls *libc.TLS, db uintptr, pCollNeededArg uintptr, __ccgo_fp_xCollNeeded16 uintptr) (r int32) {
	return Xsqlite3_collation_needed16
}
func callbackXsqlite3_libversion_number() func(tls *libc.TLS) (r int32) {
	return Xsqlite3_libversion_number
}
func callbackXsqlite3_thread_cleanup() func(tls *libc.TLS) { return Xsqlite3_thread_cleanup }
func callbackXsqlite3_wal_checkpoint() func(tls *libc.TLS, db uintptr, zDb uintptr) (r int32) {
	return Xsqlite3_wal_checkpoint
}
func callbackXsqlite3_wal_hook() func(tls *libc.TLS, db uintptr, __ccgo_fp_xCallback uintptr, pArg uintptr) (r uintptr) {
	return Xsqlite3_wal_hook
}
func callbackXsqlite3_wal_checkpoint_v2() func(tls *libc.TLS, db uintptr, zDb uintptr, eMode int32, pnLog uintptr, pnCkpt uintptr) (r int32) {
	return Xsqlite3_wal_checkpoint_v2
}
func callback_walHandleException() func(tls *libc.TLS, pWal uintptr) (r int32) {
	return _walHandleException
}
func callbackXsqlite3_db_name() func(tls *libc.TLS, db uintptr, N int32) (r uintptr) {
	return Xsqlite3_db_name
}
func callbackXsqlite3_interrupt() func(tls *libc.TLS, db uintptr) { return Xsqlite3_interrupt }
func callbackXsqlite3_wal_autocheckpoint() func(tls *libc.TLS, db uintptr, nFrame int32) (r int32) {
	return Xsqlite3_wal_autocheckpoint
}
func callback_sqlite3WalDefaultHook() func(tls *libc.TLS, pClientData uintptr, db uintptr, zDb uintptr, nFrame int32) (r int32) {
	return _sqlite3WalDefaultHook
}

//go:linkname Xsqlite3_mutex_enter goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_mutex_enter
func Xsqlite3_mutex_enter(tls *libc.TLS, p uintptr)

//go:linkname Xsqlite3_mutex_leave goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_mutex_leave
func Xsqlite3_mutex_leave(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3ReportError goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ReportError
func _sqlite3ReportError(tls *libc.TLS, iErr int32, lineno int32, zType uintptr) (r int32)

//go:linkname __ccgo_ts goforj.dev/sqlite/internal/engine/sqlbase.__ccgo_ts
var __ccgo_ts uintptr

//go:linkname _sqlite3FindDbName goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3FindDbName
func _sqlite3FindDbName(tls *libc.TLS, db uintptr, zName uintptr) (r int32)

//go:linkname _sqlite3ErrorWithMsg goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3ErrorWithMsg
func _sqlite3ErrorWithMsg(tls *libc.TLS, db uintptr, err_code int32, zFormat uintptr, va uintptr)

//go:linkname _sqlite3BtreeEnter goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3BtreeEnter
func _sqlite3BtreeEnter(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3_exec__ccgo_gp goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3_exec__ccgo_gp
func _sqlite3_exec__ccgo_gp(tls *libc.TLS, db uintptr, zSql uintptr, __ccgo_fp_xCallback Tsqlite3_callback, pArg uintptr, pzErrMsg unsafe.Pointer) (r int32)

//go:linkname _walLockExclusive goforj.dev/sqlite/internal/engine/sqlpart6._walLockExclusive
func _walLockExclusive(tls *libc.TLS, pWal uintptr, lockIdx int32, n int32) (r int32)

//go:linkname _walSehTry goforj.dev/sqlite/internal/engine/sqlpart3._walSehTry
func _walSehTry(tls *libc.TLS, pWal uintptr, __ccgo_fp_xBody uintptr, pArg uintptr, __ccgo_fp_xOnFault uintptr) (r int32)

//go:linkname _walIndexReadHdr goforj.dev/sqlite/internal/engine/sqlpart10._walIndexReadHdr
func _walIndexReadHdr(tls *libc.TLS, pWal uintptr, pChanged unsafe.Pointer) (r int32)

//go:linkname _sqlite3FaultSim goforj.dev/sqlite/internal/engine/sqlbase._sqlite3FaultSim
func _sqlite3FaultSim(tls *libc.TLS, iTest int32) (r int32)

//go:linkname _walCkptInfo goforj.dev/sqlite/internal/engine/sqlpart5._walCkptInfo
func _walCkptInfo(tls *libc.TLS, pWal uintptr) (r uintptr)

//go:linkname _modernc_seh_inject goforj.dev/sqlite/internal/engine/sqlbase._modernc_seh_inject
func _modernc_seh_inject(tls *libc.TLS, pWal uintptr)

//go:linkname _walUnlockExclusive goforj.dev/sqlite/internal/engine/sqlpart6._walUnlockExclusive
func _walUnlockExclusive(tls *libc.TLS, pWal uintptr, lockIdx int32, n int32)

//go:linkname _walFramePage goforj.dev/sqlite/internal/engine/sqlpart5._walFramePage
func _walFramePage(tls *libc.TLS, iFrame Tu32) (r int32)

//go:linkname Xsqlite3_initialize goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_initialize
func Xsqlite3_initialize(tls *libc.TLS) (r int32)

//go:linkname _sqlite3Malloc goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Malloc
func _sqlite3Malloc(tls *libc.TLS, n Tu64) (r uintptr)

//go:linkname _walHashGet goforj.dev/sqlite/internal/engine/sqlpart5._walHashGet
func _walHashGet(tls *libc.TLS, pWal uintptr, iHash int32, pLoc uintptr) (r int32)

//go:linkname Xsqlite3_free goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_free
func Xsqlite3_free(tls *libc.TLS, p uintptr)

//go:linkname _walIndexHdr goforj.dev/sqlite/internal/engine/sqlpart5._walIndexHdr
func _walIndexHdr(tls *libc.TLS, pWal uintptr) (r uintptr)

//go:linkname _sqlite3OsSync goforj.dev/sqlite/internal/engine/sqlpart1._sqlite3OsSync
func _sqlite3OsSync(tls *libc.TLS, id uintptr, flags int32) (r int32)

//go:linkname _sqlite3OsFileControl goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3OsFileControl
func _sqlite3OsFileControl(tls *libc.TLS, id uintptr, op int32, pArg uintptr) (r int32)

//go:linkname _sqlite3OsFileSize goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3OsFileSize
func _sqlite3OsFileSize(tls *libc.TLS, id uintptr, pSize uintptr) (r int32)

//go:linkname _sqlite3OsFileControlHint goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3OsFileControlHint
func _sqlite3OsFileControlHint(tls *libc.TLS, id uintptr, op int32, pArg uintptr)

//go:linkname _sqlite3OsRead goforj.dev/sqlite/internal/engine/sqlbase._sqlite3OsRead
func _sqlite3OsRead(tls *libc.TLS, id uintptr, pBuf uintptr, amt int32, offset Ti64) (r int32)

//go:linkname _sqlite3OsWrite goforj.dev/sqlite/internal/engine/sqlbase._sqlite3OsWrite
func _sqlite3OsWrite(tls *libc.TLS, id uintptr, pBuf uintptr, amt int32, offset Ti64) (r int32)

//go:linkname Xsqlite3_randomness goforj.dev/sqlite/internal/engine/sqlpart9.Xsqlite3_randomness
func Xsqlite3_randomness(tls *libc.TLS, N int32, pBuf uintptr)

//go:linkname _walRestartHdr goforj.dev/sqlite/internal/engine/sqlpart10._walRestartHdr
func _walRestartHdr(tls *libc.TLS, pWal uintptr, _salt1 Tu32)

//go:linkname _sqlite3BtreeLeave goforj.dev/sqlite/internal/engine/sqlbase._sqlite3BtreeLeave
func _sqlite3BtreeLeave(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3Error goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3Error
func _sqlite3Error(tls *libc.TLS, db uintptr, err_code int32)

//go:linkname _sqlite3ApiExit goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3ApiExit
func _sqlite3ApiExit(tls *libc.TLS, db uintptr, rc int32) (r int32)

//go:linkname _sqlite3BitvecDestroy goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3BitvecDestroy
func _sqlite3BitvecDestroy(tls *libc.TLS, p uintptr)

//go:linkname Xsqlite3_context_db_handle goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_context_db_handle
func Xsqlite3_context_db_handle(tls *libc.TLS, p uintptr) (r uintptr)

//go:linkname _sqlite3VdbeMemSetInt64 goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeMemSetInt64
func _sqlite3VdbeMemSetInt64(tls *libc.TLS, pMem uintptr, val Ti64)

//go:linkname Xsqlite3_aggregate_context goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_aggregate_context
func Xsqlite3_aggregate_context(tls *libc.TLS, p uintptr, nByte int32) (r uintptr)

//go:linkname _fts5DataRead goforj.dev/sqlite/internal/engine/sqlpart2._fts5DataRead
func _fts5DataRead(tls *libc.TLS, p uintptr, iRowid Ti64) (r uintptr)

//go:linkname _sqlite3Fts5GetVarint goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3Fts5GetVarint
func _sqlite3Fts5GetVarint(tls *libc.TLS, p unsafe.Pointer, v unsafe.Pointer) (r Tu8)

//go:linkname _fts5IndexReturn goforj.dev/sqlite/internal/engine/sqlbase._fts5IndexReturn
func _fts5IndexReturn(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _sqlite3Fts5ExprPhraseCount goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3Fts5ExprPhraseCount
func _sqlite3Fts5ExprPhraseCount(tls *libc.TLS, pExpr uintptr) (r int32)

//go:linkname _fts5IsContentless goforj.dev/sqlite/internal/engine/sqlpart10._fts5IsContentless
func _fts5IsContentless(tls *libc.TLS, pTab uintptr, bIncludeUnindexed int32) (r int32)

//go:linkname _sqlite3Fts5ExprClearPoslists goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3Fts5ExprClearPoslists
func _sqlite3Fts5ExprClearPoslists(tls *libc.TLS, pExpr uintptr, bLive int32) (r uintptr)

//go:linkname _fts5SeekCursor goforj.dev/sqlite/internal/engine/sqlpart1._fts5SeekCursor
func _fts5SeekCursor(tls *libc.TLS, pCsr uintptr, bErrormsg int32) (r int32)

//go:linkname Xsqlite3_column_value goforj.dev/sqlite/internal/engine/sqlpart8.Xsqlite3_column_value
func Xsqlite3_column_value(tls *libc.TLS, pStmt uintptr, i int32) (r uintptr)

//go:linkname _sqlite3Fts5IsLocaleValue goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3Fts5IsLocaleValue
func _sqlite3Fts5IsLocaleValue(tls *libc.TLS, pConfig uintptr, pVal uintptr) (r int32)

//go:linkname Xsqlite3_value_blob goforj.dev/sqlite/internal/engine/sqlpart8.Xsqlite3_value_blob
func Xsqlite3_value_blob(tls *libc.TLS, pVal uintptr) (r uintptr)

//go:linkname _sqlite3ValueBytes goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ValueBytes
func _sqlite3ValueBytes(tls *libc.TLS, pVal uintptr, enc Tu8) (r int32)

//go:linkname _sqlite3ValueText goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ValueText
func _sqlite3ValueText(tls *libc.TLS, pVal uintptr, enc Tu8) (r uintptr)

//go:linkname Xsqlite3_column_text goforj.dev/sqlite/internal/engine/sqlpart8.Xsqlite3_column_text
func Xsqlite3_column_text(tls *libc.TLS, pStmt uintptr, i int32) (r uintptr)

//go:linkname Xsqlite3_column_bytes goforj.dev/sqlite/internal/engine/sqlpart8.Xsqlite3_column_bytes
func Xsqlite3_column_bytes(tls *libc.TLS, pStmt uintptr, i int32) (r int32)

//go:linkname _sqlite3Fts5SetLocale goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3Fts5SetLocale
func _sqlite3Fts5SetLocale(tls *libc.TLS, pConfig uintptr, zLocale uintptr, nLocale int32)

//go:linkname _sqlite3Fts5ExprPopulatePoslists goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3Fts5ExprPopulatePoslists
func _sqlite3Fts5ExprPopulatePoslists(tls *libc.TLS, pConfig uintptr, pExpr uintptr, aPopulator uintptr, iCol int32, z uintptr, n int32) (r int32)

//go:linkname _fts5ExprCheckPoslists goforj.dev/sqlite/internal/engine/sqlpart5._fts5ExprCheckPoslists
func _fts5ExprCheckPoslists(tls *libc.TLS, pNode uintptr, iRowid Ti64) (r int32)

//go:linkname _fts5ApiPhraseNext goforj.dev/sqlite/internal/engine/sqlpart9._fts5ApiPhraseNext
func _fts5ApiPhraseNext(tls *libc.TLS, pCtx uintptr, pIter uintptr, piCol uintptr, piOff uintptr)

//go:linkname _sqlite3Fts5IterNextFrom goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3Fts5IterNextFrom
func _sqlite3Fts5IterNextFrom(tls *libc.TLS, pIndexIter uintptr, iMatch Ti64) (r int32)

//go:linkname _sqlite3Fts5GetVarint32 goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3Fts5GetVarint32
func _sqlite3Fts5GetVarint32(tls *libc.TLS, p uintptr, v unsafe.Pointer) (r int32)

//go:linkname Xsqlite3_mprintf goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_mprintf
func Xsqlite3_mprintf(tls *libc.TLS, zFormat uintptr, va uintptr) (r uintptr)

//go:linkname Xsqlite3_vmprintf goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_vmprintf
func Xsqlite3_vmprintf(tls *libc.TLS, zFormat uintptr, ap Tva_list) (r uintptr)

//go:linkname _sqlite3SafetyCheckOk goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3SafetyCheckOk
func _sqlite3SafetyCheckOk(tls *libc.TLS, db uintptr) (r int32)

//go:linkname _btreeEnterAll goforj.dev/sqlite/internal/engine/sqlpart8._btreeEnterAll
func _btreeEnterAll(tls *libc.TLS, db uintptr)

//go:linkname Xsqlite3_stmt_isexplain goforj.dev/sqlite/internal/engine/sqlpart9.Xsqlite3_stmt_isexplain
func Xsqlite3_stmt_isexplain(tls *libc.TLS, pStmt uintptr) (r int32)

//go:linkname _sqlite3ErrorMsg goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ErrorMsg
func _sqlite3ErrorMsg(tls *libc.TLS, pParse unsafe.Pointer, zFormat uintptr, va uintptr)

//go:linkname _sqlite3BtreeSchemaLocked goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3BtreeSchemaLocked
func _sqlite3BtreeSchemaLocked(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _sqlite3VtabUnlockList goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3VtabUnlockList
func _sqlite3VtabUnlockList(tls *libc.TLS, db uintptr)

//go:linkname _sqlite3DbStrNDup goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbStrNDup
func _sqlite3DbStrNDup(tls *libc.TLS, db uintptr, z uintptr, n Tu64) (r uintptr)

//go:linkname _sqlite3RunParser goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3RunParser
func _sqlite3RunParser(tls *libc.TLS, pParse uintptr, zSql uintptr) (r int32)

//go:linkname _sqlite3DbFree__ccgo_gp goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbFree__ccgo_gp
func _sqlite3DbFree__ccgo_gp(tls *libc.TLS, db unsafe.Pointer, p uintptr)

//go:linkname _sqlite3VdbeSetSql goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3VdbeSetSql
func _sqlite3VdbeSetSql(tls *libc.TLS, p uintptr, z uintptr, n int32, prepFlags Tu8)

//go:linkname _schemaIsValid goforj.dev/sqlite/internal/engine/sqlpart0._schemaIsValid
func _schemaIsValid(tls *libc.TLS, pParse unsafe.Pointer)

//go:linkname _sqlite3VdbeFinalize goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3VdbeFinalize
func _sqlite3VdbeFinalize(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _sqlite3ErrorClear goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3ErrorClear
func _sqlite3ErrorClear(tls *libc.TLS, db uintptr)

//go:linkname _sqlite3ParseObjectReset goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ParseObjectReset
func _sqlite3ParseObjectReset(tls *libc.TLS, pParse unsafe.Pointer)

//go:linkname _sqlite3ResetOneSchema goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ResetOneSchema
func _sqlite3ResetOneSchema(tls *libc.TLS, db uintptr, iDb int32)

//go:linkname _btreeLeaveAll goforj.dev/sqlite/internal/engine/sqlpart8._btreeLeaveAll
func _btreeLeaveAll(tls *libc.TLS, db uintptr)

//go:linkname Xsqlite3_errmsg goforj.dev/sqlite/internal/engine/sqlpart8.Xsqlite3_errmsg
func Xsqlite3_errmsg(tls *libc.TLS, db uintptr) (r uintptr)

//go:linkname Xsqlite3_reset goforj.dev/sqlite/internal/engine/sqlpart2.Xsqlite3_reset
func Xsqlite3_reset(tls *libc.TLS, pStmt uintptr) (r int32)

//go:linkname Xsqlite3_bind_null goforj.dev/sqlite/internal/engine/sqlpart3.Xsqlite3_bind_null
func Xsqlite3_bind_null(tls *libc.TLS, pStmt uintptr, i int32) (r int32)

//go:linkname Xsqlite3_step goforj.dev/sqlite/internal/engine/sqlpart2.Xsqlite3_step
func Xsqlite3_step(tls *libc.TLS, pStmt uintptr) (r int32)

//go:linkname Xsqlite3_last_insert_rowid goforj.dev/sqlite/internal/engine/sqlpart6.Xsqlite3_last_insert_rowid
func Xsqlite3_last_insert_rowid(tls *libc.TLS, db uintptr) (r Tsqlite_int64)

//go:linkname _setGetterMethod goforj.dev/sqlite/internal/engine/sqlpart10._setGetterMethod
func _setGetterMethod(tls *libc.TLS, pPager uintptr)

//go:linkname _sqlite3BackupRestart goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3BackupRestart
func _sqlite3BackupRestart(tls *libc.TLS, pBackup uintptr)

//go:linkname _sqlite3Config goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Config
var _sqlite3Config TSqlite3Config

//go:linkname _ptrmapPageno goforj.dev/sqlite/internal/engine/sqlpart7._ptrmapPageno
func _ptrmapPageno(tls *libc.TLS, pBt uintptr, pgno TPgno) (r TPgno)

//go:linkname _sqlite3PendingByte goforj.dev/sqlite/internal/engine/sqlbase._sqlite3PendingByte
var _sqlite3PendingByte int32

//go:linkname _sqlite3Get4byte goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Get4byte
func _sqlite3Get4byte(tls *libc.TLS, p unsafe.Pointer) (r Tu32)

//go:linkname _saveAllCursors goforj.dev/sqlite/internal/engine/sqlpart2._saveAllCursors
func _saveAllCursors(tls *libc.TLS, pBt uintptr, iRoot TPgno, pExcept uintptr) (r int32)

//go:linkname _incrVacuumStep goforj.dev/sqlite/internal/engine/sqlpart0._incrVacuumStep
func _incrVacuumStep(tls *libc.TLS, pBt uintptr, nFin TPgno, iLastPg TPgno, bCommit int32) (r int32)

//go:linkname _sqlite3PagerWrite goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3PagerWrite
func _sqlite3PagerWrite(tls *libc.TLS, pPg uintptr) (r int32)

//go:linkname _sqlite3Put4byte goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Put4byte
func _sqlite3Put4byte(tls *libc.TLS, p unsafe.Pointer, v Tu32)

//go:linkname _sqlite3PagerRollback goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3PagerRollback
func _sqlite3PagerRollback(tls *libc.TLS, pPager uintptr) (r int32)

//go:linkname _sqlite3PcacheDirtyList goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3PcacheDirtyList
func _sqlite3PcacheDirtyList(tls *libc.TLS, pCache uintptr) (r uintptr)

//go:linkname _sqlite3PagerGet goforj.dev/sqlite/internal/engine/sqlbase._sqlite3PagerGet
func _sqlite3PagerGet(tls *libc.TLS, pPager uintptr, pgno TPgno, ppPage uintptr, flags int32) (r int32)

//go:linkname _pagerWalFrames goforj.dev/sqlite/internal/engine/sqlpart10._pagerWalFrames
func _pagerWalFrames(tls *libc.TLS, pPager uintptr, pList uintptr, nTruncate TPgno, isCommit int32) (r int32)

//go:linkname _aJournalMagic goforj.dev/sqlite/internal/engine/sqlbase._aJournalMagic
var _aJournalMagic [8]uint8

//go:linkname _syncJournal goforj.dev/sqlite/internal/engine/sqlbase._syncJournal
func _syncJournal(tls *libc.TLS, pPager uintptr, newHdr int32) (r int32)

//go:linkname _pager_write_pagelist goforj.dev/sqlite/internal/engine/sqlpart1._pager_write_pagelist
func _pager_write_pagelist(tls *libc.TLS, pPager uintptr, pList uintptr) (r int32)

//go:linkname _MemJournalMethods goforj.dev/sqlite/internal/engine/sqlbase._MemJournalMethods
var _MemJournalMethods Tsqlite3_io_methods

//go:linkname _sqlite3OsClose goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3OsClose
func _sqlite3OsClose(tls *libc.TLS, pId uintptr)

//go:linkname _zeroHdr goforj.dev/sqlite/internal/engine/sqlbase._zeroHdr
var _zeroHdr [28]int8

//go:linkname _sqlite3OsDelete goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3OsDelete
func _sqlite3OsDelete(tls *libc.TLS, pVfs uintptr, zPath uintptr, dirSync int32) (r int32)

//go:linkname _walLockShared goforj.dev/sqlite/internal/engine/sqlpart6._walLockShared
func _walLockShared(tls *libc.TLS, pWal uintptr, lockIdx int32) (r int32)

//go:linkname _walUnlockShared goforj.dev/sqlite/internal/engine/sqlpart6._walUnlockShared
func _walUnlockShared(tls *libc.TLS, pWal uintptr, lockIdx int32)

//go:linkname _pagerUnlockDb goforj.dev/sqlite/internal/engine/sqlpart2._pagerUnlockDb
func _pagerUnlockDb(tls *libc.TLS, pPager uintptr, eLock int32) (r int32)

//go:linkname _sqlite3PagerUnrefPageOne goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3PagerUnrefPageOne
func _sqlite3PagerUnrefPageOne(tls *libc.TLS, pPg uintptr)

//go:linkname Xsqlite3_bind_text goforj.dev/sqlite/internal/engine/sqlpart3.Xsqlite3_bind_text
func Xsqlite3_bind_text(tls *libc.TLS, pStmt uintptr, i int32, zData uintptr, nData int32, __ccgo_fp_xDel uintptr) (r int32)

//go:linkname Xsqlite3_bind_value goforj.dev/sqlite/internal/engine/sqlpart3.Xsqlite3_bind_value
func Xsqlite3_bind_value(tls *libc.TLS, pStmt uintptr, i int32, pValue uintptr) (r int32)

//go:linkname Xsqlite3_bind_int64 goforj.dev/sqlite/internal/engine/sqlpart2.Xsqlite3_bind_int64
func Xsqlite3_bind_int64(tls *libc.TLS, pStmt uintptr, i int32, iValue Tsqlite_int64) (r int32)

//go:linkname _sqlite3Fts5IndexSetCookie goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3Fts5IndexSetCookie
func _sqlite3Fts5IndexSetCookie(tls *libc.TLS, p uintptr, iNew int32) (r int32)

//go:linkname _sqlite3Fts5IndexBeginWrite goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3Fts5IndexBeginWrite
func _sqlite3Fts5IndexBeginWrite(tls *libc.TLS, p uintptr, bDelete int32, iRowid Ti64) (r int32)

//go:linkname Xsqlite3_column_blob goforj.dev/sqlite/internal/engine/sqlpart8.Xsqlite3_column_blob
func Xsqlite3_column_blob(tls *libc.TLS, pStmt uintptr, i int32) (r uintptr)

//go:linkname Xsqlite3_column_int goforj.dev/sqlite/internal/engine/sqlpart8.Xsqlite3_column_int
func Xsqlite3_column_int(tls *libc.TLS, pStmt uintptr, i int32) (r int32)

//go:linkname _sqlite3Fts5IndexContentlessDelete goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3Fts5IndexContentlessDelete
func _sqlite3Fts5IndexContentlessDelete(tls *libc.TLS, p uintptr, iOrigin Ti64, iRowid Ti64) (r int32)

//go:linkname _aType goforj.dev/sqlite/internal/engine/sqlbase._aType
var _aType [64]Tu8

//go:linkname Xsqlite3_value_dup goforj.dev/sqlite/internal/engine/sqlpart8.Xsqlite3_value_dup
func Xsqlite3_value_dup(tls *libc.TLS, pOrig uintptr) (r uintptr)

//go:linkname _sqlite3Fts5Tokenize goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3Fts5Tokenize
func _sqlite3Fts5Tokenize(tls *libc.TLS, pConfig uintptr, flags int32, pText uintptr, nText int32, pCtx uintptr, __ccgo_fp_xToken uintptr) (r int32)

//go:linkname _fts5StorageInsertCallback goforj.dev/sqlite/internal/engine/sqlpart6._fts5StorageInsertCallback
func _fts5StorageInsertCallback(tls *libc.TLS, pContext uintptr, tflags int32, pToken uintptr, nToken int32, iUnused1 int32, iUnused2 int32) (r int32)

//go:linkname _sqlite3ValueFree goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ValueFree
func _sqlite3ValueFree(tls *libc.TLS, v uintptr)

//go:linkname Xsqlite3_sql goforj.dev/sqlite/internal/engine/sqlpart5.Xsqlite3_sql
func Xsqlite3_sql(tls *libc.TLS, pStmt uintptr) (r uintptr)

//go:linkname _sqlite3OomFault goforj.dev/sqlite/internal/engine/sqlbase._sqlite3OomFault
func _sqlite3OomFault(tls *libc.TLS, db uintptr) (r uintptr)

//go:linkname _sqlite3VdbeSwap goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3VdbeSwap
func _sqlite3VdbeSwap(tls *libc.TLS, pA uintptr, pB uintptr)

//go:linkname _sqlite3TransferBindings goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3TransferBindings
func _sqlite3TransferBindings(tls *libc.TLS, pFromStmt uintptr, pToStmt uintptr) (r int32)

//go:linkname _sqlite3ExprListDelete goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ExprListDelete
func _sqlite3ExprListDelete(tls *libc.TLS, db unsafe.Pointer, pList uintptr)

//go:linkname _sqlite3PutVarint goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3PutVarint
func _sqlite3PutVarint(tls *libc.TLS, p unsafe.Pointer, v Tu64) (r int32)

//go:linkname _vdbePmaReaderNext goforj.dev/sqlite/internal/engine/sqlpart11._vdbePmaReaderNext
func _vdbePmaReaderNext(tls *libc.TLS, pReadr uintptr) (r int32)

//go:linkname _sqlite3OsOpenMalloc goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3OsOpenMalloc
func _sqlite3OsOpenMalloc(tls *libc.TLS, pVfs uintptr, zFile uintptr, ppFile unsafe.Pointer, flags int32, pOutFlags uintptr) (r int32)

//go:linkname _sqlite3DbMallocRaw goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbMallocRaw
func _sqlite3DbMallocRaw(tls *libc.TLS, db uintptr, n Tu64) (r uintptr)

//go:linkname _sqlite3VdbeRecordUnpack goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3VdbeRecordUnpack
func _sqlite3VdbeRecordUnpack(tls *libc.TLS, nKey int32, pKey uintptr, p uintptr)

//go:linkname _sqlite3VdbeRecordCompareWithSkip goforj.dev/sqlite/internal/engine/sqlpart0._sqlite3VdbeRecordCompareWithSkip
func _sqlite3VdbeRecordCompareWithSkip(tls *libc.TLS, nKey1 int32, pKey1 uintptr, pPKey2 unsafe.Pointer, bSkip int32) (r int32)

//go:linkname _sqlite3MPrintf goforj.dev/sqlite/internal/engine/sqlbase._sqlite3MPrintf
func _sqlite3MPrintf(tls *libc.TLS, db uintptr, zFormat uintptr, va uintptr) (r uintptr)

//go:linkname _azAlterType goforj.dev/sqlite/internal/engine/sqlbase._azAlterType
var _azAlterType [4]uintptr

//go:linkname Xsqlite3_strnicmp goforj.dev/sqlite/internal/engine/sqlpart8.Xsqlite3_strnicmp
func Xsqlite3_strnicmp(tls *libc.TLS, zLeft uintptr, zRight uintptr, N int32) (r int32)

//go:linkname _fts5ConfigSkipWhitespace goforj.dev/sqlite/internal/engine/sqlpart2._fts5ConfigSkipWhitespace
func _fts5ConfigSkipWhitespace(tls *libc.TLS, pIn uintptr) (r uintptr)

//go:linkname _fts5ConfigSkipLiteral goforj.dev/sqlite/internal/engine/sqlpart2._fts5ConfigSkipLiteral
func _fts5ConfigSkipLiteral(tls *libc.TLS, pIn uintptr) (r uintptr)

//go:linkname _fts5ConfigSkipBareword goforj.dev/sqlite/internal/engine/sqlpart2._fts5ConfigSkipBareword
func _fts5ConfigSkipBareword(tls *libc.TLS, pIn uintptr) (r uintptr)

//go:linkname _sqlite3Fts5Dequote goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3Fts5Dequote
func _sqlite3Fts5Dequote(tls *libc.TLS, z uintptr)

//go:linkname _fts5ExprIsspace goforj.dev/sqlite/internal/engine/sqlpart5._fts5ExprIsspace
func _fts5ExprIsspace(tls *libc.TLS, t int8) (r int32)

//go:linkname _sqlite3Fts5IsBareword goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3Fts5IsBareword
func _sqlite3Fts5IsBareword(tls *libc.TLS, t int8) (r int32)

//go:linkname _fts5FreeCursorComponents goforj.dev/sqlite/internal/engine/sqlpart10._fts5FreeCursorComponents
func _fts5FreeCursorComponents(tls *libc.TLS, pCsr uintptr)

//go:linkname Xsqlite3_value_subtype goforj.dev/sqlite/internal/engine/sqlpart3.Xsqlite3_value_subtype
func Xsqlite3_value_subtype(tls *libc.TLS, pVal uintptr) (r uint32)

//go:linkname _fts5SpecialMatch goforj.dev/sqlite/internal/engine/sqlpart8._fts5SpecialMatch
func _fts5SpecialMatch(tls *libc.TLS, pTab uintptr, pCsr uintptr, zQuery uintptr) (r int32)

//go:linkname _sqlite3Fts5ParserAlloc goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3Fts5ParserAlloc
func _sqlite3Fts5ParserAlloc(tls *libc.TLS, __ccgo_fp_mallocProc uintptr) (r uintptr)

//go:linkname _sqlite3Fts5Parser goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3Fts5Parser
func _sqlite3Fts5Parser(tls *libc.TLS, fts5yyp uintptr, fts5yymajor int32, fts5yyminor TFts5Token, pParse uintptr)

//go:linkname _sqlite3Fts5ParserFree goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3Fts5ParserFree
func _sqlite3Fts5ParserFree(tls *libc.TLS, p uintptr, __ccgo_fp_freeProc uintptr)

//go:linkname _fts5MergeColset goforj.dev/sqlite/internal/engine/sqlpart9._fts5MergeColset
func _fts5MergeColset(tls *libc.TLS, pColset uintptr, pMerge uintptr)

//go:linkname _sqlite3Fts5ParseNodeFree goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3Fts5ParseNodeFree
func _sqlite3Fts5ParseNodeFree(tls *libc.TLS, p uintptr)

//go:linkname _fts5ExprAssignXNext goforj.dev/sqlite/internal/engine/sqlpart10._fts5ExprAssignXNext
func _fts5ExprAssignXNext(tls *libc.TLS, pNode uintptr)

//go:linkname _sqlite3Realloc goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Realloc
func _sqlite3Realloc(tls *libc.TLS, pOld uintptr, nBytes Tu64) (r uintptr)

//go:linkname _fts5ExprPhraseFree goforj.dev/sqlite/internal/engine/sqlpart10._fts5ExprPhraseFree
func _fts5ExprPhraseFree(tls *libc.TLS, pPhrase uintptr)

//go:linkname _sqlite3Fts5ParseNearsetFree goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3Fts5ParseNearsetFree
func _sqlite3Fts5ParseNearsetFree(tls *libc.TLS, pNear uintptr)

//go:linkname _fts5ExprCountChar goforj.dev/sqlite/internal/engine/sqlpart3._fts5ExprCountChar
func _fts5ExprCountChar(tls *libc.TLS, z uintptr, nByte int32) (r int32)

//go:linkname _fts5GetRowidLimit goforj.dev/sqlite/internal/engine/sqlpart3._fts5GetRowidLimit
func _fts5GetRowidLimit(tls *libc.TLS, pVal uintptr, iDefault Ti64) (r Ti64)

//go:linkname _fts5StructureRead goforj.dev/sqlite/internal/engine/sqlpart9._fts5StructureRead
func _fts5StructureRead(tls *libc.TLS, p uintptr) (r uintptr)

//go:linkname _fts5StructureRelease goforj.dev/sqlite/internal/engine/sqlpart10._fts5StructureRelease
func _fts5StructureRelease(tls *libc.TLS, pStruct uintptr)

//go:linkname _fts5CursorFirst goforj.dev/sqlite/internal/engine/sqlpart10._fts5CursorFirst
func _fts5CursorFirst(tls *libc.TLS, pTab uintptr, pCsr uintptr, bDesc int32) (r int32)

//go:linkname _fts5CursorParseRank goforj.dev/sqlite/internal/engine/sqlpart2._fts5CursorParseRank
func _fts5CursorParseRank(tls *libc.TLS, pConfig uintptr, pCsr uintptr, pRank uintptr) (r int32)

//go:linkname _fts5CursorFirstSorted goforj.dev/sqlite/internal/engine/sqlpart8._fts5CursorFirstSorted
func _fts5CursorFirstSorted(tls *libc.TLS, pTab uintptr, pCsr uintptr, bDesc int32) (r int32)

//go:linkname _fts5SetVtabError goforj.dev/sqlite/internal/engine/sqlpart10._fts5SetVtabError
func _fts5SetVtabError(tls *libc.TLS, p uintptr, zFormat uintptr, va uintptr)

//go:linkname _sqlite3Fts5StorageStmt goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3Fts5StorageStmt
func _sqlite3Fts5StorageStmt(tls *libc.TLS, p uintptr, eStmt int32, pp uintptr, pzErrMsg uintptr) (r int32)

//go:linkname _fts5StmtType goforj.dev/sqlite/internal/engine/sqlpart10._fts5StmtType
func _fts5StmtType(tls *libc.TLS, pCsr uintptr) (r int32)

//go:linkname _fts5NextMethod goforj.dev/sqlite/internal/engine/sqlpart10._fts5NextMethod
func _fts5NextMethod(tls *libc.TLS, pCursor uintptr) (r int32)

//go:linkname _sqlite3Fts5ExprFree goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3Fts5ExprFree
func _sqlite3Fts5ExprFree(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3DbMallocZero goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbMallocZero
func _sqlite3DbMallocZero(tls *libc.TLS, db uintptr, n Tu64) (r uintptr)

//go:linkname _sqlite3RenameTokenMap goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3RenameTokenMap
func _sqlite3RenameTokenMap(tls *libc.TLS, pParse uintptr, pPtr uintptr, pToken unsafe.Pointer) (r uintptr)

//go:linkname _sqlite3Dequote goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Dequote
func _sqlite3Dequote(tls *libc.TLS, z uintptr)

//go:linkname _sqlite3StrICmp goforj.dev/sqlite/internal/engine/sqlbase._sqlite3StrICmp
func _sqlite3StrICmp(tls *libc.TLS, zLeft uintptr, zRight uintptr) (r int32)

//go:linkname _sqlite3HashInsert goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3HashInsert
func _sqlite3HashInsert(tls *libc.TLS, pH uintptr, pKey uintptr, data uintptr) (r uintptr)

//go:linkname Xsqlite3_stricmp goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_stricmp
func Xsqlite3_stricmp(tls *libc.TLS, zLeft uintptr, zRight uintptr) (r int32)

//go:linkname _fts5_isopenquote goforj.dev/sqlite/internal/engine/sqlpart11._fts5_isopenquote
func _fts5_isopenquote(tls *libc.TLS, x int8) (r int32)

//go:linkname _fts5Dequote goforj.dev/sqlite/internal/engine/sqlpart10._fts5Dequote
func _fts5Dequote(tls *libc.TLS, z uintptr) (r int32)

//go:linkname _fts5ConfigMakeExprlist goforj.dev/sqlite/internal/engine/sqlpart9._fts5ConfigMakeExprlist
func _fts5ConfigMakeExprlist(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _sqlite3Fts5ConfigFree goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3Fts5ConfigFree
func _sqlite3Fts5ConfigFree(tls *libc.TLS, pConfig uintptr)

//go:linkname _sqlite3UpperToLower goforj.dev/sqlite/internal/engine/sqlbase._sqlite3UpperToLower
var _sqlite3UpperToLower [274]uint8

//go:linkname _sqlite3GetUInt32 goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3GetUInt32
func _sqlite3GetUInt32(tls *libc.TLS, z uintptr, pI uintptr) (r int32)

//go:linkname _sqlite3StdType goforj.dev/sqlite/internal/engine/sqlbase._sqlite3StdType
var _sqlite3StdType [6]uintptr

//go:linkname Xsqlite3_finalize goforj.dev/sqlite/internal/engine/sqlpart2.Xsqlite3_finalize
func Xsqlite3_finalize(tls *libc.TLS, pStmt uintptr) (r int32)

//go:linkname _sqlite3FindIndex goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3FindIndex
func _sqlite3FindIndex(tls *libc.TLS, db uintptr, zName uintptr, zDb uintptr) (r uintptr)

//go:linkname _sqlite3IndexHasDuplicateRootPage goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3IndexHasDuplicateRootPage
func _sqlite3IndexHasDuplicateRootPage(tls *libc.TLS, pIndex uintptr) (r int32)

//go:linkname Xsqlite3_column_count goforj.dev/sqlite/internal/engine/sqlpart6.Xsqlite3_column_count
func Xsqlite3_column_count(tls *libc.TLS, pStmt uintptr) (r int32)

//go:linkname _fts5FindAuxiliary goforj.dev/sqlite/internal/engine/sqlpart8._fts5FindAuxiliary
func _fts5FindAuxiliary(tls *libc.TLS, pTab uintptr, zName uintptr) (r uintptr)

//go:linkname Xsqlite3_declare_vtab goforj.dev/sqlite/internal/engine/sqlpart5.Xsqlite3_declare_vtab
func Xsqlite3_declare_vtab(tls *libc.TLS, db uintptr, zCreateTable uintptr) (r int32)

//go:linkname Xsqlite3_column_int64 goforj.dev/sqlite/internal/engine/sqlpart8.Xsqlite3_column_int64
func Xsqlite3_column_int64(tls *libc.TLS, pStmt uintptr, i int32) (r Tsqlite_int64)

//go:linkname _sqlite3Fts5TermsetNew goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3Fts5TermsetNew
func _sqlite3Fts5TermsetNew(tls *libc.TLS, pp unsafe.Pointer) (r int32)

//go:linkname _fts5StorageIntegrityCallback goforj.dev/sqlite/internal/engine/sqlpart6._fts5StorageIntegrityCallback
func _fts5StorageIntegrityCallback(tls *libc.TLS, pContext uintptr, tflags int32, pToken uintptr, nToken int32, iUnused1 int32, iUnused2 int32) (r int32)

//go:linkname _sqlite3Fts5TermsetFree goforj.dev/sqlite/internal/engine/sqlpart1._sqlite3Fts5TermsetFree
func _sqlite3Fts5TermsetFree(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3Fts5IndexIntegrityCheck goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3Fts5IndexIntegrityCheck
func _sqlite3Fts5IndexIntegrityCheck(tls *libc.TLS, p uintptr, cksum Tu64, bUseCksum int32) (r int32)

//go:linkname Xsqlite3_log goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_log
func Xsqlite3_log(tls *libc.TLS, iErrCode int32, zFormat uintptr, va uintptr)

//go:linkname _aLen goforj.dev/sqlite/internal/engine/sqlbase._aLen
var _aLen [10]Tu8

//go:linkname _vdbeSorterCompareText goforj.dev/sqlite/internal/engine/sqlpart11._vdbeSorterCompareText
func _vdbeSorterCompareText(tls *libc.TLS, pTask uintptr, pbKey2Cached uintptr, pKey1 uintptr, nKey1 int32, pKey2 uintptr, nKey2 int32) (r int32)

//go:linkname _sqlite3Get8byte goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3Get8byte
func _sqlite3Get8byte(tls *libc.TLS, p unsafe.Pointer) (r Tu64)

//go:linkname _aFlag goforj.dev/sqlite/internal/engine/sqlbase._aFlag
var _aFlag [2]Tu16

//go:linkname _sqlite3VdbeIntValue goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeIntValue
func _sqlite3VdbeIntValue(tls *libc.TLS, pMem uintptr) (r Ti64)

//go:linkname Xsqlite3_result_error goforj.dev/sqlite/internal/engine/sqlpart2.Xsqlite3_result_error
func Xsqlite3_result_error(tls *libc.TLS, pCtx uintptr, z uintptr, n int32)

//go:linkname _sqlite3OsDeviceCharacteristics goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3OsDeviceCharacteristics
func _sqlite3OsDeviceCharacteristics(tls *libc.TLS, id uintptr) (r int32)

//go:linkname Xsqlite3_str_appendchar goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_str_appendchar
func Xsqlite3_str_appendchar(tls *libc.TLS, p uintptr, N int32, c int8)

//go:linkname Xsqlite3_str_append goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_str_append
func Xsqlite3_str_append(tls *libc.TLS, p uintptr, z uintptr, N int32)

//go:linkname _sqlite3StrAccumSetError goforj.dev/sqlite/internal/engine/sqlbase._sqlite3StrAccumSetError
func _sqlite3StrAccumSetError(tls *libc.TLS, p unsafe.Pointer, eError Tu8)

//go:linkname _sqlite3SmallTypeSizes goforj.dev/sqlite/internal/engine/sqlbase._sqlite3SmallTypeSizes
var _sqlite3SmallTypeSizes [128]Tu8

//go:linkname _sqlite3RCStrUnref goforj.dev/sqlite/internal/engine/sqlbase._sqlite3RCStrUnref
func _sqlite3RCStrUnref(tls *libc.TLS, z uintptr)

//go:linkname _sqlite3RCStrNew goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3RCStrNew
func _sqlite3RCStrNew(tls *libc.TLS, N Tu64) (r uintptr)

//go:linkname _accessPayload goforj.dev/sqlite/internal/engine/sqlpart0._accessPayload
func _accessPayload(tls *libc.TLS, pCur uintptr, offset Tu32, amt Tu32, pBuf uintptr, eOp int32) (r int32)

//go:linkname _sqlite3RCStrRef goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3RCStrRef
func _sqlite3RCStrRef(tls *libc.TLS, z uintptr) (r uintptr)

//go:linkname _sqlite3VdbeMemSetStr goforj.dev/sqlite/internal/engine/sqlpart1._sqlite3VdbeMemSetStr
func _sqlite3VdbeMemSetStr(tls *libc.TLS, pMem uintptr, z uintptr, n Ti64, enc Tu8, __ccgo_fp_xDel uintptr) (r int32)

//go:linkname _sqlite3VdbeMemClearAndResize goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeMemClearAndResize
func _sqlite3VdbeMemClearAndResize(tls *libc.TLS, pMem uintptr, szNew int32) (r int32)

//go:linkname _sqlite3VdbeMemRelease goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeMemRelease
func _sqlite3VdbeMemRelease(tls *libc.TLS, p uintptr)

//go:linkname _findIndexOrPrimaryKey goforj.dev/sqlite/internal/engine/sqlpart8._findIndexOrPrimaryKey
func _findIndexOrPrimaryKey(tls *libc.TLS, db uintptr, zName uintptr, zDb uintptr) (r uintptr)

//go:linkname _initAvgEq goforj.dev/sqlite/internal/engine/sqlpart9._initAvgEq
func _initAvgEq(tls *libc.TLS, pIdx uintptr)

//go:linkname _decodeIntArray goforj.dev/sqlite/internal/engine/sqlpart7._decodeIntArray
func _decodeIntArray(tls *libc.TLS, zIntArray uintptr, nOut int32, aOut uintptr, aLog uintptr, pIndex uintptr)

//go:linkname _btreeReleaseAllCursorPages goforj.dev/sqlite/internal/engine/sqlpart5._btreeReleaseAllCursorPages
func _btreeReleaseAllCursorPages(tls *libc.TLS, pCur uintptr)

//go:linkname _sqlite3BtreeClose goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3BtreeClose
func _sqlite3BtreeClose(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _S goforj.dev/sqlite/internal/engine/sqlbase._S
var _S int32

//go:linkname _E goforj.dev/sqlite/internal/engine/sqlbase._E
var _E int32

//go:linkname _sqlite3DbFreeNN goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbFreeNN
func _sqlite3DbFreeNN(tls *libc.TLS, db unsafe.Pointer, p uintptr)

//go:linkname _sqlite3Fts5PoslistNext64 goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3Fts5PoslistNext64
func _sqlite3Fts5PoslistNext64(tls *libc.TLS, a uintptr, n int32, pi unsafe.Pointer, piOff unsafe.Pointer) (r int32)

//go:linkname _colmask goforj.dev/sqlite/internal/engine/sqlbase._colmask
var _colmask int64

//go:linkname _sqlite3Fts5PoslistReaderInit goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3Fts5PoslistReaderInit
func _sqlite3Fts5PoslistReaderInit(tls *libc.TLS, a uintptr, n int32, pIter uintptr) (r int32)

//go:linkname _sqlite3Fts5PoslistReaderNext goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3Fts5PoslistReaderNext
func _sqlite3Fts5PoslistReaderNext(tls *libc.TLS, pIter uintptr) (r int32)

//go:linkname _fts5DoclistIterInit goforj.dev/sqlite/internal/engine/sqlpart5._fts5DoclistIterInit
func _fts5DoclistIterInit(tls *libc.TLS, pBuf uintptr, pIter uintptr)

//go:linkname _fts5IndexCorruptIdx goforj.dev/sqlite/internal/engine/sqlpart10._fts5IndexCorruptIdx
func _fts5IndexCorruptIdx(tls *libc.TLS, pIdx uintptr) (r int32)

//go:linkname _fts5DoclistIterNext goforj.dev/sqlite/internal/engine/sqlpart9._fts5DoclistIterNext
func _fts5DoclistIterNext(tls *libc.TLS, pIter uintptr)

//go:linkname _sqlite3Fts5BufferFree goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3Fts5BufferFree
func _sqlite3Fts5BufferFree(tls *libc.TLS, pBuf uintptr)

//go:linkname _setResultStrOrError goforj.dev/sqlite/internal/engine/sqlpart3._setResultStrOrError
func _setResultStrOrError(tls *libc.TLS, pCtx uintptr, z uintptr, n int32, enc Tu8, __ccgo_fp_xDel uintptr)

//go:linkname _fts5ParseTokenize goforj.dev/sqlite/internal/engine/sqlpart1._fts5ParseTokenize
func _fts5ParseTokenize(tls *libc.TLS, pContext uintptr, tflags int32, pToken uintptr, nToken int32, iUnused1 int32, iUnused2 int32) int32

//go:linkname Xsqlite3_value_nochange goforj.dev/sqlite/internal/engine/sqlpart6.Xsqlite3_value_nochange
func Xsqlite3_value_nochange(tls *libc.TLS, pVal uintptr) (r int32)

//go:linkname Xsqlite3_bind_blob goforj.dev/sqlite/internal/engine/sqlpart3.Xsqlite3_bind_blob
func Xsqlite3_bind_blob(tls *libc.TLS, pStmt uintptr, i int32, zData uintptr, nData int32, __ccgo_fp_xDel uintptr) (r int32)

//go:linkname _sqlite3Fts5StorageDeleteAll goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3Fts5StorageDeleteAll
func _sqlite3Fts5StorageDeleteAll(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _fts5StorageSaveTotals goforj.dev/sqlite/internal/engine/sqlpart9._fts5StorageSaveTotals
func _fts5StorageSaveTotals(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _sqlite3LogEst goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3LogEst
func _sqlite3LogEst(tls *libc.TLS, x Tu64) (r TLogEst)

//go:linkname _vdbeMemClear goforj.dev/sqlite/internal/engine/sqlbase._vdbeMemClear
func _vdbeMemClear(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3VdbeGetOp goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeGetOp
func _sqlite3VdbeGetOp(tls *libc.TLS, p uintptr, addr int32) (r uintptr)

//go:linkname _fts5CursorRowid goforj.dev/sqlite/internal/engine/sqlpart10._fts5CursorRowid
func _fts5CursorRowid(tls *libc.TLS, pCsr uintptr) (r Ti64)

//go:linkname _fts5ColumnSizeCb goforj.dev/sqlite/internal/engine/sqlpart6._fts5ColumnSizeCb
func _fts5ColumnSizeCb(tls *libc.TLS, pContext uintptr, tflags int32, pUnused uintptr, nUnused int32, iUnused1 int32, iUnused2 int32) (r int32)

//go:linkname _fts5ApiPhraseNextColumn goforj.dev/sqlite/internal/engine/sqlpart9._fts5ApiPhraseNextColumn
func _fts5ApiPhraseNextColumn(tls *libc.TLS, pCtx uintptr, pIter uintptr, piCol uintptr)

//go:linkname _fts5TokendataIterAppendMap goforj.dev/sqlite/internal/engine/sqlpart6._fts5TokendataIterAppendMap
func _fts5TokendataIterAppendMap(tls *libc.TLS, p uintptr, pT uintptr, iIter int32, nByte int32, iRowid Ti64, iPos Ti64)

//go:linkname _sqlite3DbMallocRawNN goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbMallocRawNN
func _sqlite3DbMallocRawNN(tls *libc.TLS, db uintptr, n Tu64) (r uintptr)

//go:linkname Xsqlite3_clear_bindings goforj.dev/sqlite/internal/engine/sqlpart11.Xsqlite3_clear_bindings
func Xsqlite3_clear_bindings(tls *libc.TLS, pStmt uintptr) (r int32)

//go:linkname _sqlite3RowSetClear goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3RowSetClear
func _sqlite3RowSetClear(tls *libc.TLS, pArg uintptr)

//go:linkname _sqlite3MallocSize goforj.dev/sqlite/internal/engine/sqlbase._sqlite3MallocSize
func _sqlite3MallocSize(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _vdbeSorterSetupMerge goforj.dev/sqlite/internal/engine/sqlpart11._vdbeSorterSetupMerge
func _vdbeSorterSetupMerge(tls *libc.TLS, pSorter uintptr) (r int32)

//go:linkname _aSyscall goforj.dev/sqlite/internal/engine/sqlbase._aSyscall
var _aSyscall [29]Tunix_syscall

//go:linkname _sqlite3MallocZero goforj.dev/sqlite/internal/engine/sqlbase._sqlite3MallocZero
func _sqlite3MallocZero(tls *libc.TLS, n Tu64) (r uintptr)

//go:linkname _sqlite3JournalOpen goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3JournalOpen
func _sqlite3JournalOpen(tls *libc.TLS, pVfs uintptr, zName uintptr, pJfd uintptr, flags int32, nSpill int32) (r int32)

//go:linkname _sqlite3BitvecCreate goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3BitvecCreate
func _sqlite3BitvecCreate(tls *libc.TLS, iSize Tu32) (r uintptr)

//go:linkname _sqlite3BitvecSet goforj.dev/sqlite/internal/engine/sqlinit._sqlite3BitvecSet
func _sqlite3BitvecSet(tls *libc.TLS, p uintptr, i Tu32) (r int32)

//go:linkname _sqlite3BtreeClearTable goforj.dev/sqlite/internal/engine/sqlpart0._sqlite3BtreeClearTable
func _sqlite3BtreeClearTable(tls *libc.TLS, p uintptr, iTable int32, pnChange unsafe.Pointer) (r int32)

//go:linkname _sqlite3PagerSharedLock goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3PagerSharedLock
func _sqlite3PagerSharedLock(tls *libc.TLS, pPager uintptr) (r int32)

//go:linkname _pagerLockDb goforj.dev/sqlite/internal/engine/sqlpart10._pagerLockDb
func _pagerLockDb(tls *libc.TLS, pPager uintptr, eLock int32) (r int32)

//go:linkname _sqlite3Utf16to8 goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3Utf16to8
func _sqlite3Utf16to8(tls *libc.TLS, db uintptr, z uintptr, nByte int32, enc Tu8) (r uintptr)

//go:linkname _sqlite3Utf8CharLen goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3Utf8CharLen
func _sqlite3Utf8CharLen(tls *libc.TLS, zIn uintptr, nByte int32) (r1 int32)

//go:linkname _sqlite3Utf16ByteLen goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3Utf16ByteLen
func _sqlite3Utf16ByteLen(tls *libc.TLS, zIn uintptr, nByte int32, nChar int32) (r int32)

//go:linkname _sqlite3BtreePager goforj.dev/sqlite/internal/engine/sqlbase._sqlite3BtreePager
func _sqlite3BtreePager(tls *libc.TLS, p uintptr) (r uintptr)

//go:linkname _fts5ApiInvoke goforj.dev/sqlite/internal/engine/sqlpart8._fts5ApiInvoke
func _fts5ApiInvoke(tls *libc.TLS, pAux uintptr, pCsr uintptr, context uintptr, argc int32, argv uintptr)

//go:linkname Xsqlite3_result_value goforj.dev/sqlite/internal/engine/sqlpart3.Xsqlite3_result_value
func Xsqlite3_result_value(tls *libc.TLS, pCtx uintptr, pValue uintptr)

//go:linkname _sqlite3Fts5TokenizerPreload goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3Fts5TokenizerPreload
func _sqlite3Fts5TokenizerPreload(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _sqlite3Fts5LoadTokenizer goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3Fts5LoadTokenizer
func _sqlite3Fts5LoadTokenizer(tls *libc.TLS, pConfig uintptr) (r int32)

//go:linkname _sqlite3Fts5IndexOpen goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3Fts5IndexOpen
func _sqlite3Fts5IndexOpen(tls *libc.TLS, pConfig uintptr, bCreate int32, pp uintptr, pzErr uintptr) (r int32)

//go:linkname _sqlite3Fts5StorageOpen goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3Fts5StorageOpen
func _sqlite3Fts5StorageOpen(tls *libc.TLS, pConfig uintptr, pIndex uintptr, bCreate int32, pp uintptr, pzErr uintptr) (r int32)

//go:linkname _sqlite3Fts5ConfigDeclareVtab goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3Fts5ConfigDeclareVtab
func _sqlite3Fts5ConfigDeclareVtab(tls *libc.TLS, pConfig uintptr) (r int32)

//go:linkname _sqlite3Fts5ConfigLoad goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3Fts5ConfigLoad
func _sqlite3Fts5ConfigLoad(tls *libc.TLS, pConfig uintptr, iCookie int32) (r int32)

//go:linkname Xsqlite3_vtab_config goforj.dev/sqlite/internal/engine/sqlpart2.Xsqlite3_vtab_config
func Xsqlite3_vtab_config(tls *libc.TLS, db uintptr, op int32, va uintptr) (r int32)

//go:linkname _fts5FreeVtab goforj.dev/sqlite/internal/engine/sqlpart2._fts5FreeVtab
func _fts5FreeVtab(tls *libc.TLS, pTab uintptr)

//go:linkname _sqlite3DeleteTable goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3DeleteTable
func _sqlite3DeleteTable(tls *libc.TLS, db unsafe.Pointer, pTable uintptr)

//go:linkname _sqlite3BeginBenignMalloc goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3BeginBenignMalloc
func _sqlite3BeginBenignMalloc(tls *libc.TLS)

//go:linkname _sqlite3EndBenignMalloc goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3EndBenignMalloc
func _sqlite3EndBenignMalloc(tls *libc.TLS)

//go:linkname callback_sqlite3RCStrUnref goforj.dev/sqlite/internal/engine/sqlbase.callback_sqlite3RCStrUnref
func callback_sqlite3RCStrUnref() func(tls *libc.TLS, z uintptr)

//go:linkname callbackXsqlite3_free goforj.dev/sqlite/internal/engine/sqlbase.callbackXsqlite3_free
func callbackXsqlite3_free() func(tls *libc.TLS, p uintptr)

//go:linkname callback_fts5ExprNodeNext_STRING goforj.dev/sqlite/internal/engine/sqlpart1.callback_fts5ExprNodeNext_STRING
func callback_fts5ExprNodeNext_STRING() func(tls *libc.TLS, pExpr uintptr, pNode uintptr, bFromValid int32, iFrom Ti64) (r int32)

//go:linkname callback_fts5ExprNodeNext_TERM goforj.dev/sqlite/internal/engine/sqlpart10.callback_fts5ExprNodeNext_TERM
func callback_fts5ExprNodeNext_TERM() func(tls *libc.TLS, pExpr uintptr, pNode uintptr, bFromValid int32, iFrom Ti64) (r int32)

const BITVEC_SZ = 512

const CURSOR_VALID = 0

const CURTYPE_BTREE = 0

const CURTYPE_SORTER = 1

const CURTYPE_VTAB = 2

const DBFLAG_EncodingFixed = 64

const DBFLAG_SchemaChange = 1

const DIRECT_MODE = 0

const FTS5_AND = 2

const FTS5_AVERAGES_ROWID = 1

const FTS5_CARET = 12

const FTS5_COLON = 5

const FTS5_COMMA = 13

const FTS5_CONTENT_EXTERNAL = 2

const FTS5_CONTENT_NONE = 1

const FTS5_CONTENT_NORMAL = 0

const FTS5_CONTENT_UNINDEXED = 3

const FTS5_DATA_ZERO_PADDING = 8

const FTS5_DETAIL_COLUMNS = 2

const FTS5_DETAIL_FULL = 0

const FTS5_DETAIL_NONE = 1

const FTS5_EOF = 0

const FTS5_LCP = 7

const FTS5_LP = 10

const FTS5_MAX_PREFIX_INDEXES = 31

const FTS5_MAX_TOKEN_SIZE = 32768

const FTS5_MINUS = 6

const FTS5_NOT = 3

const FTS5_OR = 1

const FTS5_PLAN_MATCH = 1

const FTS5_PLAN_ROWID = 6

const FTS5_PLAN_SCAN = 5

const FTS5_PLAN_SORTED_MATCH = 4

const FTS5_PLAN_SOURCE = 2

const FTS5_PLUS = 14

const FTS5_RCP = 8

const FTS5_RP = 11

const FTS5_STAR = 15

const FTS5_STMT_DELETE_CONTENT = 6

const FTS5_STMT_DELETE_DOCSIZE = 8

const FTS5_STMT_INSERT_CONTENT = 4

const FTS5_STMT_LOOKUP = 2

const FTS5_STMT_LOOKUP2 = 3

const FTS5_STMT_LOOKUP_DOCSIZE = 9

const FTS5_STMT_REPLACE_CONFIG = 10

const FTS5_STMT_REPLACE_CONTENT = 5

const FTS5_STMT_REPLACE_DOCSIZE = 7

const FTS5_STMT_SCAN = 11

const FTS5_STMT_SCAN_ASC = 0

const FTS5_STMT_SCAN_DESC = 1

const FTS5_STRING = 9

const FTS5_TERM = 4

const FTS5_TOKENIZE_AUX = 8

const FTS5_TOKENIZE_DOCUMENT = 4

const FTS5_TOKENIZE_PREFIX = 2

const FTS5_TOKENIZE_QUERY = 1

const FTS5_TOKEN_COLOCATED = 1

const FTS5_VOCAB_COL = 0

const FTS5_VOCAB_INSTANCE = 2

const FTS5_VOCAB_ROW = 1

const HASHTABLE_NPAGE = 4096

const INCRINIT_NORMAL = 0

const INCRINIT_TASK = 1

const MEM_Blob = 16

const MEM_Int = 4

const MEM_Null = 1

const MEM_Real = 8

const NO_LOCK = 0

const OP_Noop = 188

const PAGER_ERROR = 6

const PAGER_OPEN = 0

const PAGER_READER = 1

const PAGER_WRITER_FINISHED = 5

const PCACHE_DIRTYLIST_ADD = 2

const PCACHE_DIRTYLIST_FRONT = 3

const PCACHE_DIRTYLIST_REMOVE = 1

const READMARK_NOT_USED = 4294967295

const READ_LOCK = 1

const RESERVED_LOCK = 2

const SHARED_LOCK = 1

const SORTER_MAX_MERGE_COUNT = 16

const SQLITE_BUSY = 5

const SQLITE_CHECKPOINT_PASSIVE = 0

const SQLITE_CONSTRAINT = 19

const SQLITE_CORRUPT = 11

const SQLITE_DONE = 101

const SQLITE_ERROR = 1

const SQLITE_FCNTL_CHUNK_SIZE = 6

const SQLITE_FCNTL_CKPT_DONE = 37

const SQLITE_FCNTL_CKPT_START = 39

const SQLITE_FCNTL_COMMIT_PHASETWO = 22

const SQLITE_FCNTL_MMAP_SIZE = 18

const SQLITE_FCNTL_SIZE_HINT = 5

const SQLITE_FCNTL_SYNC = 21

const SQLITE_FTS5_MAX_EXPR_DEPTH = 256

const SQLITE_INDEX_SCAN_HEX = 2

const SQLITE_INDEX_SCAN_UNIQUE = 1

const SQLITE_INTERRUPT = 9

const SQLITE_IOERR = 10

const SQLITE_LOCKED = 6

const SQLITE_MAX_WORKER_THREADS = 8

const SQLITE_MISMATCH = 20

const SQLITE_MISUSE = 21

const SQLITE_NOMEM = 7

const SQLITE_OK = 0

const SQLITE_PREPARE_PERSISTENT = 1

const SQLITE_PREPARE_SAVESQL = 128

const SQLITE_RANGE = 25

const SQLITE_READONLY = 8

const SQLITE_ROW = 100

const SQLITE_SYNC_DATAONLY = 16

const SQLITE_TOOBIG = 18

const SQLITE_UTF16LE = 2

const SQLITE_UTF8 = 1

const SQLITE_VERSION_NUMBER = 3054001

const SQLITE_VTAB_CONSTRAINT_SUPPORT = 1

const SQLITE_VTAB_INNOCUOUS = 2

type TBitmask = uint64

type TBool = uint32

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

type TDbpageTable = struct {
	Fbase      Tsqlite3_vtab
	Fdb        uintptr
	FiDbTrunc  int32
	FpgnoTrunc TPgno
}

type TExprList_item = struct {
	FpExpr  uintptr
	FzEName uintptr
	Ffg     struct {
		F__ccgo_align  [0]uint32
		FsortFlags     Tu8
		F__ccgo_align1 [2]byte
		F__ccgo4       uint16
	}
	Fu struct {
		FiConstExprReg [0]int32
		Fx             struct {
			FiOrderByCol Tu16
			FiAlias      Tu16
		}
	}
}

type TFKey = struct {
	FpFrom      uintptr
	FpNextFrom  uintptr
	FzTo        uintptr
	FpNextTo    uintptr
	FpPrevTo    uintptr
	FnCol       int32
	FisDeferred Tu8
	FaAction    [2]Tu8
	FapTrigger  [2]uintptr
}

const TF_HasStat4 = 8192

type TFts5Buffer = struct {
	Fp      uintptr
	Fn      int32
	FnSpace int32
}

type TFts5Colset = struct{ FnCol int32 }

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

type TFts5Data = struct {
	Fp      uintptr
	Fnn     int32
	FszLeaf int32
}

type TFts5Enum = struct {
	FzName uintptr
	FeVal  int32
}

type TFts5Expr = struct {
	FpIndex       uintptr
	FpConfig      uintptr
	FpRoot        uintptr
	FbDesc        int32
	FnPhrase      int32
	FapExprPhrase uintptr
}

type TFts5ExprNearset = struct {
	FnNear   int32
	FpColset uintptr
	FnPhrase int32
}

type TFts5ExprPhrase = struct {
	FpNode   uintptr
	Fposlist TFts5Buffer
	FnTerm   int32
}

type TFts5ExprTerm = struct {
	FbPrefix    Tu8
	FbFirst     Tu8
	FpTerm      uintptr
	FnQueryTerm int32
	FnFullTerm  int32
	FpIter      uintptr
	FpSynonym   uintptr
}

type TFts5FullTable = struct {
	Fp          TFts5Table
	FpStorage   uintptr
	FpGlobal    uintptr
	FpSortCsr   uintptr
	FiSavepoint int32
}

type TFts5InsertCtx = struct {
	FpStorage uintptr
	FiCol     int32
	FszCol    int32
}

type TFts5Parse = struct {
	FpConfig      uintptr
	FzErr         uintptr
	Frc           int32
	FnPhrase      int32
	FapPhrase     uintptr
	FpExpr        uintptr
	FbPhraseToAnd int32
}

type TFts5PhraseIter = struct {
	Fa uintptr
	Fb uintptr
}

type TFts5Table = struct {
	Fbase    Tsqlite3_vtab
	FpConfig uintptr
	FpIndex  uintptr
}

type TFts5Token = struct {
	Fp uintptr
	Fn int32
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

type TFts5VocabTable = struct {
	Fbase     Tsqlite3_vtab
	FzFts5Tbl uintptr
	FzFts5Db  uintptr
	Fdb       uintptr
	FpGlobal  uintptr
	FeType    int32
	FbBusy    uint32
}

type TGroupConcatCtx = struct {
	Fstr             TStrAccum
	FnAccum          int32
	FnFirstSepLength int32
	FpnSepLengths    uintptr
}

type THash = struct {
	Fhtsize uint32
	Fcount  uint32
	Ffirst  uintptr
	Fht     uintptr
}

type TIndexSample = struct {
	Fp     uintptr
	Fn     int32
	FanEq  uintptr
	FanLt  uintptr
	FanDLt uintptr
}

type TKeyInfo = struct {
	FnRef       Tu32
	Fenc        Tu8
	FnKeyField  Tu16
	FnAllField  Tu16
	Fdb         uintptr
	FaSortFlags uintptr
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

type TMergeEngine = struct {
	FnTree  int32
	FpTask  uintptr
	FaTree  uintptr
	FaReadr uintptr
}

type TOp = struct {
	Fopcode Tu8
	Fp4type int8
	Fp5     Tu16
	Fp1     int32
	Fp2     int32
	Fp3     int32
	Fp4     Tp4union
}

type TPgHdr = TDbPage

type TPgno = uint32

const TRANS_NONE = 0

const TRANS_READ = 1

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

type TRenameToken = struct {
	Fp     uintptr
	Ft     TToken
	FpNext uintptr
}

type TRowSet = struct {
	FpChunk  uintptr
	Fdb      uintptr
	FpEntry  uintptr
	FpLast   uintptr
	FpFresh  uintptr
	FpForest uintptr
	FnFresh  Tu16
	FrsFlags Tu16
	FiBatch  int32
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

type TSorterCompare = uintptr

type TSorterRecord = struct {
	FnVal int32
	Fu    struct {
		FiNext [0]int32
		FpNext uintptr
	}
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

type TSubrtnSig = struct {
	FselId     int32
	FbComplete Tu8
	FzAff      uintptr
	FiTable    int32
	FiAddr     int32
	FregReturn int32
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

type TToken = struct {
	Fz uintptr
	Fn uint32
}

type TTokenCtx = struct {
	FpPhrase uintptr
	FpConfig uintptr
	Frc      int32
}

type TTriggerPrg = struct {
	FpTrigger uintptr
	FpNext    uintptr
	FpProgram uintptr
	Forconf   int32
	FaColmask [2]Tu32
}

type TUpsert = struct {
	FpUpsertTarget      uintptr
	FpUpsertTargetWhere uintptr
	FpUpsertSet         uintptr
	FpUpsertWhere       uintptr
	FpNextUpsert        uintptr
	FisDoUpdate         Tu8
	FisDup              Tu8
	FpToFree            uintptr
	FpUpsertIdx         uintptr
	FpUpsertSrc         uintptr
	FregData            int32
	FiDataCur           int32
	FiIdxCur            int32
}

type TVdbeOp = struct {
	Fopcode Tu8
	Fp4type int8
	Fp5     Tu16
	Fp1     int32
	Fp2     int32
	Fp3     int32
	Fp4     Tp4union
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

type TWhereMaskSet = struct {
	FbVarSelect int32
	Fn          int32
	Fix         [64]int32
}

type TWindow = struct {
	FzName          uintptr
	FzBase          uintptr
	FpPartition     uintptr
	FpOrderBy       uintptr
	FeFrmType       Tu8
	FeStart         Tu8
	FeEnd           Tu8
	FbImplicitFrame Tu8
	FeExclude       Tu8
	FpStart         uintptr
	FpEnd           uintptr
	FppThis         uintptr
	FpNextWin       uintptr
	FpFilter        uintptr
	FpWFunc         uintptr
	FiEphCsr        int32
	FregAccum       int32
	FregResult      int32
	FcsrApp         int32
	FregApp         int32
	FregPart        int32
	FpOwner         uintptr
	FnBufferCol     int32
	FiArgCol        int32
	FregOne         int32
	FregStartRowid  int32
	FregEndRowid    int32
	FbExprArgs      Tu8
}

type Tbft = uint32

type Tht_slot = uint16

type Ti16 = int16

type Ti64 = int64

type Ti8 = int8

type TsColMap = struct {
	FiFrom int32
	FzCol  uintptr
}

type Tsqlite3InitInfo = struct {
	FnewTnum       TPgno
	FiDb           Tu8
	Fbusy          Tu8
	F__ccgo_align3 [2]byte
	F__ccgo8       uint8
	FazInit        uintptr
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

type Tsqlite3_index_constraint = struct {
	FiColumn     int32
	Fop          uint8
	Fusable      uint8
	FiTermOffset int32
}

type Tsqlite3_index_constraint_usage = struct {
	FargvIndex int32
	Fomit      uint8
}

type Tsqlite3_index_orderby = struct {
	FiColumn int32
	Fdesc    uint8
}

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

type Tsqlite3_module = struct {
	FiVersion      int32
	FxCreate       uintptr
	FxConnect      uintptr
	FxBestIndex    uintptr
	FxDisconnect   uintptr
	FxDestroy      uintptr
	FxOpen         uintptr
	FxClose        uintptr
	FxFilter       uintptr
	FxNext         uintptr
	FxEof          uintptr
	FxColumn       uintptr
	FxRowid        uintptr
	FxUpdate       uintptr
	FxBegin        uintptr
	FxSync         uintptr
	FxCommit       uintptr
	FxRollback     uintptr
	FxFindFunction uintptr
	FxRename       uintptr
	FxSavepoint    uintptr
	FxRelease      uintptr
	FxRollbackTo   uintptr
	FxShadowName   uintptr
	FxIntegrity    uintptr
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

type TtRowcnt = uint64

type Tu16 = uint16

type Tu32 = uint32

type Tu64 = uint64

type Tu8 = uint8

type Tva_list = uintptr

type TyDbMask = uint32

type TynVar = int16

const WAL_CKPT_LOCK = 1

const WAL_EXCLUSIVE_MODE = 1

const WAL_HDRSIZE = 32

const WAL_NORMAL_MODE = 0

const WAL_WRITE_LOCK = 0

func Xsqlite3_bind_int(tls *libc.TLS, p uintptr, i int32, iValue int32) (r int32) {
	return Xsqlite3_bind_int64(tls, p, i, int64(iValue))
}

func Xsqlite3_changes(tls *libc.TLS, db uintptr) (r int32) {
	return int32(Xsqlite3_changes64(tls, db))
}

func Xsqlite3_changes64(tls *libc.TLS, db uintptr) (r Tsqlite3_int64) {
	var iRet Ti64
	Xsqlite3_mutex_enter(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	iRet = (*Tsqlite3)(unsafe.Pointer(db)).FnChange
	Xsqlite3_mutex_leave(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	return iRet
}

func Xsqlite3_collation_needed16(tls *libc.TLS, db uintptr, pCollNeededArg uintptr, __ccgo_fp_xCollNeeded16 uintptr) (r int32) {
	Xsqlite3_mutex_enter(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	(*Tsqlite3)(unsafe.Pointer(db)).FxCollNeeded = uintptr(0)
	(*Tsqlite3)(unsafe.Pointer(db)).FxCollNeeded16 = __ccgo_fp_xCollNeeded16
	(*Tsqlite3)(unsafe.Pointer(db)).FpCollNeededArg = pCollNeededArg
	Xsqlite3_mutex_leave(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	return SQLITE_OK
}

func Xsqlite3_libversion_number(tls *libc.TLS) (r int32) {
	return int32(SQLITE_VERSION_NUMBER)
}

func Xsqlite3_malloc64(tls *libc.TLS, n Tsqlite3_uint64) (r uintptr) {
	if Xsqlite3_initialize(tls) != 0 {
		return uintptr(0)
	}
	return _sqlite3Malloc(tls, n)
}

func Xsqlite3_realloc64(tls *libc.TLS, pOld uintptr, n Tsqlite3_uint64) (r uintptr) {
	if Xsqlite3_initialize(tls) != 0 {
		return uintptr(0)
	}
	return _sqlite3Realloc(tls, pOld, n)
}

func Xsqlite3_result_blob(tls *libc.TLS, pCtx uintptr, z uintptr, n int32, __ccgo_fp_xDel uintptr) {
	_setResultStrOrError(tls, pCtx, z, n, uint8(0), __ccgo_fp_xDel)
}

func Xsqlite3_result_int64(tls *libc.TLS, pCtx uintptr, iVal Ti64) {
	_sqlite3VdbeMemSetInt64(tls, (*Tsqlite3_context)(unsafe.Pointer(pCtx)).FpOut, iVal)
}

func Xsqlite3_result_text(tls *libc.TLS, pCtx uintptr, z uintptr, n int32, __ccgo_fp_xDel uintptr) {
	_setResultStrOrError(tls, pCtx, z, n, uint8(SQLITE_UTF8), __ccgo_fp_xDel)
}

func Xsqlite3_thread_cleanup(tls *libc.TLS) {
}

func Xsqlite3_value_bytes(tls *libc.TLS, pVal uintptr) (r int32) {
	return _sqlite3ValueBytes(tls, pVal, uint8(SQLITE_UTF8))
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

func Xsqlite3_vtab_nochange(tls *libc.TLS, p uintptr) (r int32) {
	return Xsqlite3_value_nochange(tls, (*Tsqlite3_context)(unsafe.Pointer(p)).FpOut)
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

func _btreeClearHasContent(tls *libc.TLS, pBt uintptr) {
	_sqlite3BitvecDestroy(tls, (*TBtShared)(unsafe.Pointer(pBt)).FpHasContent)
	(*TBtShared)(unsafe.Pointer(pBt)).FpHasContent = uintptr(0)
}

func _btreeGetHasContent(tls *libc.TLS, pBt uintptr, pgno TPgno) (r int32) {
	var p uintptr
	p = (*TBtShared)(unsafe.Pointer(pBt)).FpHasContent
	return libc.BoolInt32(p != 0 && (pgno > _sqlite3BitvecSize(tls, p) || _sqlite3BitvecTestNotNull(tls, p, pgno) != 0))
}

func _btreePagecount(tls *libc.TLS, pBt uintptr) (r TPgno) {
	return (*TBtShared)(unsafe.Pointer(pBt)).FnPage
}

func _changes(tls *libc.TLS, context uintptr, NotUsed int32, NotUsed2 uintptr) {
	var db uintptr
	db = Xsqlite3_context_db_handle(tls, context)
	_ = NotUsed
	_ = NotUsed2
	Xsqlite3_result_int64(tls, context, Xsqlite3_changes64(tls, db))
}

func _cume_distStepFunc(tls *libc.TLS, pCtx uintptr, nArg int32, apArg uintptr) {
	var p uintptr
	_ = nArg
	_ = apArg
	p = Xsqlite3_aggregate_context(tls, pCtx, int32(24))
	if p != 0 {
		(*TCallCount)(unsafe.Pointer(p)).FnTotal = (*TCallCount)(unsafe.Pointer(p)).FnTotal + 1
	}
}

func _fts5ApiColumnTotalSize(tls *libc.TLS, pCtx uintptr, iCol int32, pnToken uintptr) (r int32) {
	var pCsr, pTab uintptr
	pCsr = pCtx
	pTab = (*TFts5Cursor)(unsafe.Pointer(pCsr)).Fbase.FpVtab
	return _sqlite3Fts5StorageSize(tls, (*TFts5FullTable)(unsafe.Pointer(pTab)).FpStorage, iCol, pnToken)
}

func _fts5ApiPhraseFirst(tls *libc.TLS, pCtx uintptr, iPhrase int32, pIter uintptr, piCol uintptr, piOff uintptr) (r int32) {
	var n, rc int32
	var pCsr, v1 uintptr
	pCsr = pCtx
	rc = _fts5CsrPoslist(tls, pCsr, iPhrase, unsafe.Pointer(pIter), unsafe.Pointer(&n))
	if rc == SQLITE_OK {
		if (*TFts5PhraseIter)(unsafe.Pointer(pIter)).Fa != 0 {
			v1 = (*TFts5PhraseIter)(unsafe.Pointer(pIter)).Fa + uintptr(n)
		} else {
			v1 = uintptr(0)
		}
		(*TFts5PhraseIter)(unsafe.Pointer(pIter)).Fb = v1
		*(*int32)(unsafe.Pointer(piCol)) = 0
		*(*int32)(unsafe.Pointer(piOff)) = 0
		_fts5ApiPhraseNext(tls, pCtx, pIter, piCol, piOff)
	}
	return rc
}

func _fts5ApiPhraseSize(tls *libc.TLS, pCtx uintptr, iPhrase int32) (r int32) {
	var pCsr uintptr
	pCsr = pCtx
	return _sqlite3Fts5ExprPhraseSize(tls, (*TFts5Cursor)(unsafe.Pointer(pCsr)).FpExpr, iPhrase)
}

func _fts5ApiRowCount(tls *libc.TLS, pCtx uintptr, pnRow uintptr) (r int32) {
	var pCsr, pTab uintptr
	pCsr = pCtx
	pTab = (*TFts5Cursor)(unsafe.Pointer(pCsr)).Fbase.FpVtab
	return _sqlite3Fts5StorageRowCount(tls, (*TFts5FullTable)(unsafe.Pointer(pTab)).FpStorage, pnRow)
}

func _fts5DataRelease(tls *libc.TLS, pData uintptr) {
	Xsqlite3_free(tls, pData)
}

func _fts5ExprAdvanceto(tls *libc.TLS, pIter uintptr, bDesc int32, piLast unsafe.Pointer, pRc unsafe.Pointer, pbEof uintptr) (r int32) {
	var iLast, iRowid Ti64
	var rc int32
	iLast = *(*Ti64)(piLast)
	iRowid = (*TFts5IndexIter)(unsafe.Pointer(pIter)).FiRowid
	if bDesc == 0 && iLast > iRowid || bDesc != 0 && iLast < iRowid {
		rc = _sqlite3Fts5IterNextFrom(tls, pIter, iLast)
		if rc != 0 || (*TFts5IndexIter)(unsafe.Pointer(pIter)).FbEof != 0 {
			*(*int32)(pRc) = rc
			*(*int32)(unsafe.Pointer(pbEof)) = int32(1)
			return int32(1)
		}
		iRowid = (*TFts5IndexIter)(unsafe.Pointer(pIter)).FiRowid
	}
	*(*Ti64)(piLast) = iRowid
	return 0
}

func _fts5ParseFree(tls *libc.TLS, p uintptr) {
	Xsqlite3_free(tls, p)
}

func _fts5ParseStringFromToken(tls *libc.TLS, pToken uintptr, pz unsafe.Pointer) (r int32) {
	var rc int32
	rc = SQLITE_OK
	*(*uintptr)(pz) = _sqlite3Fts5Strndup(tls, unsafe.Pointer(&rc), (*TFts5Token)(unsafe.Pointer(pToken)).Fp, (*TFts5Token)(unsafe.Pointer(pToken)).Fn)
	return rc
}

func _fts5PutVarint64(tls *libc.TLS, p unsafe.Pointer, v Tu64) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var i, j, n, v2 int32
	var v3 uintptr
	var _ [10]Tu8
	if v&uint64(18374686479671623680) != 0 {
		*(*uint8)(unsafe.Add(p, 8)) = uint8(v)
		v = v >> 8
		i = int32(7)
		for {
			if !(i >= 0) {
				break
			}
			*(*uint8)(unsafe.Add(p, uintptr(i))) = uint8(v&uint64(127) | uint64(128))
			v = v >> 7
			goto _1
		_1:
			;
			i = i - 1
		}
		return int32(9)
	}
	n = 0
	for cond := true; cond; cond = v != 0 {
		v2 = n
		n = n + 1
		(*(*[10]Tu8)(unsafe.Pointer(bp)))[v2] = uint8(v&uint64(127) | uint64(128))
		v = v >> 7
	}
	v3 = bp
	*(*Tu8)(unsafe.Pointer(v3)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v3))) & int32(127))
	i = 0
	j = n - int32(1)
	for {
		if !(j >= 0) {
			break
		}
		*(*uint8)(unsafe.Add(p, uintptr(i))) = (*(*[10]Tu8)(unsafe.Pointer(bp)))[j]
		goto _4
	_4:
		;
		j = j - 1
		i = i + 1
	}
	return n
}

func _fts5StorageDecodeSizeArray(tls *libc.TLS, aCol uintptr, nCol int32, aBlob uintptr, nBlob int32) (r int32) {
	var i, iOff int32
	iOff = 0
	i = 0
	for {
		if !(i < nCol) {
			break
		}
		if iOff >= nBlob {
			return int32(1)
		}
		iOff = iOff + _sqlite3Fts5GetVarint32(tls, aBlob+uintptr(iOff), unsafe.Pointer(aCol+uintptr(i)*4))
		goto _1
	_1:
		;
		i = i + 1
	}
	return libc.BoolInt32(iOff != nBlob)
}

func _fts5StorageNewRowid(tls *libc.TLS, p uintptr, piRowid uintptr) (r int32) {
	var pReplace uintptr
	var rc int32
	rc = int32(SQLITE_MISMATCH)
	if (*TFts5Config)(unsafe.Pointer((*TFts5Storage)(unsafe.Pointer(p)).FpConfig)).FbColumnsize != 0 {
		pReplace = uintptr(0)
		rc = _fts5StorageGetStmt(tls, p, int32(FTS5_STMT_REPLACE_DOCSIZE), unsafe.Pointer(&pReplace), uintptr(0))
		if rc == SQLITE_OK {
			Xsqlite3_bind_null(tls, pReplace, int32(1))
			Xsqlite3_bind_null(tls, pReplace, int32(2))
			Xsqlite3_step(tls, pReplace)
			rc = Xsqlite3_reset(tls, pReplace)
		}
		if rc == SQLITE_OK {
			*(*Ti64)(unsafe.Pointer(piRowid)) = Xsqlite3_last_insert_rowid(tls, (*TFts5Config)(unsafe.Pointer((*TFts5Storage)(unsafe.Pointer(p)).FpConfig)).Fdb)
		}
	}
	return rc
}

func _fts5TextFromStmt(tls *libc.TLS, pConfig uintptr, pStmt uintptr, iCol int32, ppText unsafe.Pointer, pnText unsafe.Pointer) (r int32) {
	var nLoc, rc int32
	var pLoc, pVal uintptr
	pVal = Xsqlite3_column_value(tls, pStmt, iCol+1)
	pLoc = uintptr(0)
	nLoc = 0
	rc = SQLITE_OK
	if (*TFts5Config)(unsafe.Pointer(pConfig)).FbLocale != 0 && (*TFts5Config)(unsafe.Pointer(pConfig)).FeContent == 2 && _sqlite3Fts5IsLocaleValue(tls, pConfig, pVal) != 0 {
		rc = _sqlite3Fts5DecodeLocaleValue(tls, pVal, ppText, pnText, unsafe.Pointer(&pLoc), unsafe.Pointer(&nLoc))
	} else {
		*(*uintptr)(ppText) = Xsqlite3_value_text(tls, pVal)
		*(*int32)(pnText) = Xsqlite3_value_bytes(tls, pVal)
		if (*TFts5Config)(unsafe.Pointer(pConfig)).FbLocale != 0 && (*TFts5Config)(unsafe.Pointer(pConfig)).FeContent == FTS5_CONTENT_NORMAL {
			pLoc = Xsqlite3_column_text(tls, pStmt, iCol+1+(*TFts5Config)(unsafe.Pointer(pConfig)).FnCol)
			nLoc = Xsqlite3_column_bytes(tls, pStmt, iCol+1+(*TFts5Config)(unsafe.Pointer(pConfig)).FnCol)
		}
	}
	_sqlite3Fts5SetLocale(tls, pConfig, pLoc, nLoc)
	return rc
}

func _invalidateAllOverflowCache(tls *libc.TLS, pBt uintptr) {
	var p, v2 uintptr
	p = (*TBtShared)(unsafe.Pointer(pBt)).FpCursor
	for {
		if !(p != 0) {
			break
		}
		v2 = p + 1
		*(*Tu8)(unsafe.Pointer(v2)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v2))) & int32(-5))
		goto _1
	_1:
		;
		p = (*TBtCursor)(unsafe.Pointer(p)).FpNext
	}
}

func _memdbDlError(tls *libc.TLS, pVfs uintptr, nByte int32, zErrMsg uintptr) {
	(*(*func(*libc.TLS, uintptr, int32, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_vfs)(unsafe.Pointer((*Tsqlite3_vfs)(unsafe.Pointer(pVfs)).FpAppData)).FxDlError})))(tls, (*Tsqlite3_vfs)(unsafe.Pointer(pVfs)).FpAppData, nByte, zErrMsg)
}

func _ntileInvFunc(tls *libc.TLS, pCtx uintptr, nArg int32, apArg uintptr) {
	var p uintptr
	_ = nArg
	_ = apArg
	p = Xsqlite3_aggregate_context(tls, pCtx, int32(24))
	(*TNtileCtx)(unsafe.Pointer(p)).FiRow = (*TNtileCtx)(unsafe.Pointer(p)).FiRow + 1
}

func _numberOfCachePages(tls *libc.TLS, p uintptr) (r int32) {
	var n Ti64
	if (*TPCache)(unsafe.Pointer(p)).FszCache >= 0 {
		return (*TPCache)(unsafe.Pointer(p)).FszCache
	} else {
		n = int64(-1024) * int64((*TPCache)(unsafe.Pointer(p)).FszCache) / int64((*TPCache)(unsafe.Pointer(p)).FszPage+(*TPCache)(unsafe.Pointer(p)).FszExtra)
		if n > 1000000000 {
			n = int64(1000000000)
		}
		return int32(n)
	}
	return r
}

func _pager_error(tls *libc.TLS, pPager uintptr, rc int32) (r int32) {
	var rc2 int32
	rc2 = rc & 255
	if rc2 == 13 || rc2 == 10 {
		(*TPager)(unsafe.Pointer(pPager)).FerrCode = rc
		(*TPager)(unsafe.Pointer(pPager)).FeState = uint8(PAGER_ERROR)
		_setGetterMethod(tls, pPager)
	}
	return rc
}

func _pager_reset(tls *libc.TLS, pPager uintptr) {
	(*TPager)(unsafe.Pointer(pPager)).FiDataVersion = (*TPager)(unsafe.Pointer(pPager)).FiDataVersion + 1
	_sqlite3BackupRestart(tls, (*TPager)(unsafe.Pointer(pPager)).FpBackup)
	_sqlite3PcacheClear(tls, (*TPager)(unsafe.Pointer(pPager)).FpPCache)
}

func _pcacheUnpin(tls *libc.TLS, p uintptr) {
	if (*TPCache)(unsafe.Pointer((*TPgHdr)(unsafe.Pointer(p)).FpCache)).FbPurgeable != 0 {
		(*(*func(*libc.TLS, uintptr, uintptr, int32))(unsafe.Pointer(&struct{ uintptr }{_sqlite3Config.Fpcache2.FxUnpin})))(tls, (*TPCache)(unsafe.Pointer((*TPgHdr)(unsafe.Pointer(p)).FpCache)).FpCache, (*TPgHdr)(unsafe.Pointer(p)).FpPage, 0)
	}
}

func _pragmaVtabEof(tls *libc.TLS, pVtabCursor uintptr) (r int32) {
	var pCsr uintptr
	pCsr = pVtabCursor
	return libc.BoolInt32((*TPragmaVtabCursor)(unsafe.Pointer(pCsr)).FpPragma == 0)
}

func _releasePageOne(tls *libc.TLS, pPage uintptr) {
	_sqlite3PagerUnrefPageOne(tls, (*TMemPage)(unsafe.Pointer(pPage)).FpDbPage)
}

func _rowSetEntryMerge(tls *libc.TLS, pA uintptr, pB uintptr) (r uintptr) {
	var head TRowSetEntry
	var pTail unsafe.Pointer
	var v2 uintptr
	pTail = unsafe.Pointer(&head)
	for {
		if (*TRowSetEntry)(unsafe.Pointer(pA)).Fv <= (*TRowSetEntry)(unsafe.Pointer(pB)).Fv {
			if (*TRowSetEntry)(unsafe.Pointer(pA)).Fv < (*TRowSetEntry)(unsafe.Pointer(pB)).Fv {
				v2 = pA
				*(*uintptr)(unsafe.Add(pTail, 8)) = v2
				pTail = unsafe.Pointer(v2)
			}
			pA = (*TRowSetEntry)(unsafe.Pointer(pA)).FpRight
			if pA == 0 {
				*(*uintptr)(unsafe.Add(pTail, 8)) = pB
				break
			}
		} else {
			v2 = pB
			*(*uintptr)(unsafe.Add(pTail, 8)) = v2
			pTail = unsafe.Pointer(v2)
			pB = (*TRowSetEntry)(unsafe.Pointer(pB)).FpRight
			if pB == 0 {
				*(*uintptr)(unsafe.Add(pTail, 8)) = pA
				break
			}
		}
		goto _1
	_1:
	}
	return head.FpRight
}

func _rowSetListToTree(tls *libc.TLS, pList uintptr) (r uintptr) {
	var iDepth int32
	var p, pLeft, v1 uintptr
	p = pList
	pList = (*TRowSetEntry)(unsafe.Pointer(p)).FpRight
	v1 = uintptr(0)
	(*TRowSetEntry)(unsafe.Pointer(p)).FpRight = v1
	(*TRowSetEntry)(unsafe.Pointer(p)).FpLeft = v1
	iDepth = int32(1)
	for {
		if !(pList != 0) {
			break
		}
		pLeft = p
		p = pList
		pList = (*TRowSetEntry)(unsafe.Pointer(p)).FpRight
		(*TRowSetEntry)(unsafe.Pointer(p)).FpLeft = pLeft
		(*TRowSetEntry)(unsafe.Pointer(p)).FpRight = _rowSetNDeepTree(tls, unsafe.Pointer(&pList), iDepth)
		goto _2
	_2:
		;
		iDepth = iDepth + 1
	}
	return p
}

func _rowSetNDeepTree(tls *libc.TLS, ppList unsafe.Pointer, iDepth int32) (r uintptr) {
	var p, pLeft, v1 uintptr
	if *(*uintptr)(ppList) == 0 {
		return uintptr(0)
	}
	if iDepth > 1 {
		pLeft = _rowSetNDeepTree(tls, ppList, iDepth-1)
		p = *(*uintptr)(ppList)
		if p == 0 {
			return pLeft
		}
		(*TRowSetEntry)(unsafe.Pointer(p)).FpLeft = pLeft
		*(*uintptr)(ppList) = (*TRowSetEntry)(unsafe.Pointer(p)).FpRight
		(*TRowSetEntry)(unsafe.Pointer(p)).FpRight = _rowSetNDeepTree(tls, ppList, iDepth-1)
	} else {
		p = *(*uintptr)(ppList)
		*(*uintptr)(ppList) = (*TRowSetEntry)(unsafe.Pointer(p)).FpRight
		v1 = uintptr(0)
		(*TRowSetEntry)(unsafe.Pointer(p)).FpRight = v1
		(*TRowSetEntry)(unsafe.Pointer(p)).FpLeft = v1
	}
	return p
}

func _rowSetTreeToList(tls *libc.TLS, pIn uintptr, ppFirst unsafe.Pointer, ppLast unsafe.Pointer) {
	tls.Alloc(16)
	defer tls.Free(16)
	var p uintptr
	if (*TRowSetEntry)(unsafe.Pointer(pIn)).FpLeft != 0 {
		_rowSetTreeToList(tls, (*TRowSetEntry)(unsafe.Pointer(pIn)).FpLeft, ppFirst, unsafe.Pointer(&p))
		(*TRowSetEntry)(unsafe.Pointer(p)).FpRight = pIn
	} else {
		*(*uintptr)(ppFirst) = pIn
	}
	if (*TRowSetEntry)(unsafe.Pointer(pIn)).FpRight != 0 {
		_rowSetTreeToList(tls, (*TRowSetEntry)(unsafe.Pointer(pIn)).FpRight, unsafe.Pointer(pIn+8), ppLast)
	} else {
		*(*uintptr)(ppLast) = pIn
	}
}

func _sqlite3BitvecSize(tls *libc.TLS, p uintptr) (r Tu32) {
	return (*TBitvec)(unsafe.Pointer(p)).FiSize
}

func _sqlite3BitvecTest(tls *libc.TLS, p uintptr, i Tu32) (r int32) {
	return libc.BoolInt32(p != 0 && _sqlite3BitvecTestNotNull(tls, p, i) != 0)
}

func _sqlite3BtreeCommit(tls *libc.TLS, p uintptr) (r int32) {
	var rc int32
	_sqlite3BtreeEnter(tls, p)
	rc = _sqlite3BtreeCommitPhaseOne(tls, p, uintptr(0))
	if rc == SQLITE_OK {
		rc = _sqlite3BtreeCommitPhaseTwo(tls, p, 0)
	}
	_sqlite3BtreeLeave(tls, p)
	return rc
}

func _sqlite3BtreeCursorHasHint(tls *libc.TLS, pCsr uintptr, mask uint32) (r int32) {
	return libc.BoolInt32(uint32((*TBtCursor)(unsafe.Pointer(pCsr)).Fhints)&mask != 0)
}

func _sqlite3BtreeCursorUnpin(tls *libc.TLS, pCur uintptr) {
	var v1 uintptr
	v1 = pCur + 1
	*(*Tu8)(unsafe.Pointer(v1)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v1))) & int32(-65))
}

func _sqlite3BtreeLastPage(tls *libc.TLS, p uintptr) (r TPgno) {
	return _btreePagecount(tls, (*TBtree)(unsafe.Pointer(p)).FpBt)
}

func _sqlite3BtreePayload(tls *libc.TLS, pCur uintptr, offset Tu32, amt Tu32, pBuf uintptr) (r int32) {
	return _accessPayload(tls, pCur, offset, amt, pBuf, 0)
}

func _sqlite3BtreePayloadFetch(tls *libc.TLS, pCur uintptr, pAmt unsafe.Pointer) (r uintptr) {
	return _fetchPayload(tls, pCur, pAmt)
}

func _sqlite3BtreePayloadSize(tls *libc.TLS, pCur uintptr) (r Tu32) {
	_getCellInfo(tls, pCur)
	return (*TBtCursor)(unsafe.Pointer(pCur)).Finfo.FnPayload
}

func _sqlite3BtreeSetCacheSize(tls *libc.TLS, p uintptr, mxPage int32) (r int32) {
	var pBt uintptr
	pBt = (*TBtree)(unsafe.Pointer(p)).FpBt
	_sqlite3BtreeEnter(tls, p)
	_sqlite3PagerSetCachesize(tls, (*TBtShared)(unsafe.Pointer(pBt)).FpPager, mxPage)
	_sqlite3BtreeLeave(tls, p)
	return SQLITE_OK
}

func _sqlite3BtreeSetSpillSize(tls *libc.TLS, p uintptr, mxPage int32) (r int32) {
	var pBt uintptr
	var res int32
	pBt = (*TBtree)(unsafe.Pointer(p)).FpBt
	_sqlite3BtreeEnter(tls, p)
	res = _sqlite3PagerSetSpillsize(tls, (*TBtShared)(unsafe.Pointer(pBt)).FpPager, mxPage)
	_sqlite3BtreeLeave(tls, p)
	return res
}

func _sqlite3Fts5ClearLocale(tls *libc.TLS, pConfig uintptr) {
	_sqlite3Fts5SetLocale(tls, pConfig, uintptr(0), 0)
}

func _sqlite3Fts5ExprCheckPoslists(tls *libc.TLS, pExpr uintptr, iRowid Ti64) {
	_fts5ExprCheckPoslists(tls, (*TFts5Expr)(unsafe.Pointer(pExpr)).FpRoot, iRowid)
}

func _sqlite3Fts5IndexLoadConfig(tls *libc.TLS, p uintptr) (r int32) {
	var pStruct uintptr
	pStruct = _fts5StructureRead(tls, p)
	_fts5StructureRelease(tls, pStruct)
	return _fts5IndexReturn(tls, p)
}

func _sqlite3Fts5Mprintf(tls *libc.TLS, pRc unsafe.Pointer, zFmt uintptr, va uintptr) (r uintptr) {
	var ap Tva_list
	var zRet uintptr
	zRet = uintptr(0)
	if *(*int32)(pRc) == SQLITE_OK {
		ap = va
		zRet = Xsqlite3_vmprintf(tls, zFmt, ap)
		if zRet == 0 {
			*(*int32)(pRc) = int32(SQLITE_NOMEM)
		}
	}
	return zRet
}

func _sqlite3Fts5ParsePhraseFree(tls *libc.TLS, pPhrase uintptr) {
	_fts5ExprPhraseFree(tls, pPhrase)
}

func _sqlite3Fts5PutVarint(tls *libc.TLS, p unsafe.Pointer, v Tu64) (r int32) {
	if v <= 127 {
		*(*uint8)(p) = uint8(v & 127)
		return int32(1)
	}
	if v <= 16383 {
		*(*uint8)(p) = uint8(v>>int32(7)&127 | 128)
		*(*uint8)(unsafe.Add(p, 1)) = uint8(v & 127)
		return int32(2)
	}
	return _fts5PutVarint64(tls, p, v)
}

func _sqlite3Fts5StorageConfigValue(tls *libc.TLS, p uintptr, z uintptr, pVal uintptr, iVal int32) (r int32) {
	var iNew, rc int32
	var pReplace uintptr
	pReplace = uintptr(0)
	rc = _fts5StorageGetStmt(tls, p, int32(FTS5_STMT_REPLACE_CONFIG), unsafe.Pointer(&pReplace), uintptr(0))
	if rc == SQLITE_OK {
		Xsqlite3_bind_text(tls, pReplace, int32(1), z, -int32(1), uintptr(0))
		if pVal != 0 {
			Xsqlite3_bind_value(tls, pReplace, int32(2), pVal)
		} else {
			Xsqlite3_bind_int(tls, pReplace, int32(2), iVal)
		}
		Xsqlite3_step(tls, pReplace)
		rc = Xsqlite3_reset(tls, pReplace)
		Xsqlite3_bind_null(tls, pReplace, int32(1))
	}
	if rc == SQLITE_OK && pVal != 0 {
		iNew = (*TFts5Config)(unsafe.Pointer((*TFts5Storage)(unsafe.Pointer(p)).FpConfig)).FiCookie + 1
		rc = _sqlite3Fts5IndexSetCookie(tls, (*TFts5Storage)(unsafe.Pointer(p)).FpIndex, iNew)
		if rc == SQLITE_OK {
			(*TFts5Config)(unsafe.Pointer((*TFts5Storage)(unsafe.Pointer(p)).FpConfig)).FiCookie = iNew
		}
	}
	return rc
}

func _sqlite3Fts5StorageDelete(tls *libc.TLS, p uintptr, iDel Ti64, apVal uintptr, bSaveRow int32) (r int32) {
	var pConfig, pDel uintptr
	var rc int32
	pConfig = (*TFts5Storage)(unsafe.Pointer(p)).FpConfig
	pDel = uintptr(0)
	rc = _fts5StorageLoadTotals(tls, p, int32(1))
	if rc == SQLITE_OK {
		rc = _sqlite3Fts5IndexBeginWrite(tls, (*TFts5Storage)(unsafe.Pointer(p)).FpIndex, int32(1), iDel)
	}
	if rc == SQLITE_OK {
		if (*TFts5Config)(unsafe.Pointer((*TFts5Storage)(unsafe.Pointer(p)).FpConfig)).FbContentlessDelete != 0 {
			rc = _fts5StorageContentlessDelete(tls, p, iDel)
			if rc == SQLITE_OK && bSaveRow != 0 && (*TFts5Config)(unsafe.Pointer((*TFts5Storage)(unsafe.Pointer(p)).FpConfig)).FeContent == 3 {
				rc = _sqlite3Fts5StorageFindDeleteRow(tls, p, iDel)
			}
		} else {
			rc = _fts5StorageDeleteFromIndex(tls, p, iDel, apVal, bSaveRow)
		}
	}
	if rc == SQLITE_OK && (*TFts5Config)(unsafe.Pointer(pConfig)).FbColumnsize != 0 {
		rc = _fts5StorageGetStmt(tls, p, int32(FTS5_STMT_DELETE_DOCSIZE), unsafe.Pointer(&pDel), uintptr(0))
		if rc == SQLITE_OK {
			Xsqlite3_bind_int64(tls, pDel, int32(1), iDel)
			Xsqlite3_step(tls, pDel)
			rc = Xsqlite3_reset(tls, pDel)
		}
	}
	if (*TFts5Config)(unsafe.Pointer(pConfig)).FeContent == FTS5_CONTENT_NORMAL || (*TFts5Config)(unsafe.Pointer(pConfig)).FeContent == 3 {
		if rc == SQLITE_OK {
			rc = _fts5StorageGetStmt(tls, p, int32(FTS5_STMT_DELETE_CONTENT), unsafe.Pointer(&pDel), uintptr(0))
		}
		if rc == SQLITE_OK {
			Xsqlite3_bind_int64(tls, pDel, int32(1), iDel)
			Xsqlite3_step(tls, pDel)
			rc = Xsqlite3_reset(tls, pDel)
		}
	}
	return rc
}

func _sqlite3Fts5StorageDocsize(tls *libc.TLS, p uintptr, iRowid Ti64, aCol uintptr) (r int32) {
	var aBlob, pLookup uintptr
	var bCorrupt, nBlob, nCol, rc int32
	nCol = (*TFts5Config)(unsafe.Pointer((*TFts5Storage)(unsafe.Pointer(p)).FpConfig)).FnCol
	pLookup = uintptr(0)
	rc = _fts5StorageGetStmt(tls, p, int32(FTS5_STMT_LOOKUP_DOCSIZE), unsafe.Pointer(&pLookup), uintptr(0))
	if pLookup != 0 {
		bCorrupt = int32(1)
		Xsqlite3_bind_int64(tls, pLookup, int32(1), iRowid)
		if int32(SQLITE_ROW) == Xsqlite3_step(tls, pLookup) {
			aBlob = Xsqlite3_column_blob(tls, pLookup, 0)
			nBlob = Xsqlite3_column_bytes(tls, pLookup, 0)
			if 0 == _fts5StorageDecodeSizeArray(tls, aCol, nCol, aBlob, nBlob) {
				bCorrupt = 0
			}
		}
		rc = Xsqlite3_reset(tls, pLookup)
		if bCorrupt != 0 && rc == SQLITE_OK {
			rc = int32(267)
		}
	} else {
	}
	return rc
}

func _sqlite3Fts5StorageFindDeleteRow(tls *libc.TLS, p uintptr, iDel Ti64) (r int32) {
	var pSeek uintptr
	var rc int32
	rc = SQLITE_OK
	pSeek = uintptr(0)
	rc = _fts5StorageGetStmt(tls, p, int32(3), unsafe.Pointer(&pSeek), uintptr(0))
	if rc == SQLITE_OK {
		Xsqlite3_bind_int64(tls, pSeek, int32(1), iDel)
		if Xsqlite3_step(tls, pSeek) != 100 {
			rc = Xsqlite3_reset(tls, pSeek)
		} else {
			(*TFts5Storage)(unsafe.Pointer(p)).FpSavedRow = pSeek
		}
	}
	return rc
}

func _sqlite3Fts5StorageRowCount(tls *libc.TLS, p uintptr, pnRow uintptr) (r int32) {
	var rc int32
	rc = _fts5StorageLoadTotals(tls, p, 0)
	if rc == SQLITE_OK {
		*(*Ti64)(unsafe.Pointer(pnRow)) = (*TFts5Storage)(unsafe.Pointer(p)).FnTotalRow
		if (*TFts5Storage)(unsafe.Pointer(p)).FnTotalRow <= 0 {
			rc = int32(267)
		}
	}
	return rc
}

func _sqlite3Fts5StorageSize(tls *libc.TLS, p uintptr, iCol int32, pnToken uintptr) (r int32) {
	var i, rc int32
	rc = _fts5StorageLoadTotals(tls, p, 0)
	if rc == SQLITE_OK {
		*(*Ti64)(unsafe.Pointer(pnToken)) = 0
		if iCol < 0 {
			i = 0
			for {
				if !(i < (*TFts5Config)(unsafe.Pointer((*TFts5Storage)(unsafe.Pointer(p)).FpConfig)).FnCol) {
					break
				}
				*(*Ti64)(unsafe.Pointer(pnToken)) += *(*Ti64)(unsafe.Pointer((*TFts5Storage)(unsafe.Pointer(p)).FaTotalSize + uintptr(i)*8))
				goto _1
			_1:
				;
				i = i + 1
			}
		} else {
			if iCol < (*TFts5Config)(unsafe.Pointer((*TFts5Storage)(unsafe.Pointer(p)).FpConfig)).FnCol {
				*(*Ti64)(unsafe.Pointer(pnToken)) = *(*Ti64)(unsafe.Pointer((*TFts5Storage)(unsafe.Pointer(p)).FaTotalSize + uintptr(iCol)*8))
			} else {
				rc = int32(SQLITE_RANGE)
			}
		}
	}
	return rc
}

func _sqlite3JournalIsInMemory(tls *libc.TLS, p uintptr) (r int32) {
	return libc.BoolInt32((*Tsqlite3_file)(unsafe.Pointer(p)).FpMethods == uintptr(unsafe.Pointer(&_MemJournalMethods)))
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

func _sqlite3MemSize(tls *libc.TLS, pPrior uintptr) (r int32) {
	var p uintptr
	p = pPrior
	p -= 8
	return int32(*(*Tsqlite3_int64)(unsafe.Pointer(p)))
}

func _sqlite3OsCloseFree(tls *libc.TLS, pFile uintptr) {
	_sqlite3OsClose(tls, pFile)
	Xsqlite3_free(tls, pFile)
}

func _sqlite3OsShmUnmap(tls *libc.TLS, id uintptr, deleteFlag int32) (r int32) {
	return (*(*func(*libc.TLS, uintptr, int32) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_io_methods)(unsafe.Pointer((*Tsqlite3_file)(unsafe.Pointer(id)).FpMethods)).FxShmUnmap})))(tls, id, deleteFlag)
}

func _sqlite3OsTruncate(tls *libc.TLS, id uintptr, size Ti64) (r int32) {
	return (*(*func(*libc.TLS, uintptr, Tsqlite3_int64) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_io_methods)(unsafe.Pointer((*Tsqlite3_file)(unsafe.Pointer(id)).FpMethods)).FxTruncate})))(tls, id, size)
}

func _sqlite3PCachePercentDirty(tls *libc.TLS, pCache uintptr) (r int32) {
	var nCache, nDirty, v2 int32
	var pDirty uintptr
	nDirty = 0
	nCache = _numberOfCachePages(tls, pCache)
	pDirty = (*TPCache)(unsafe.Pointer(pCache)).FpDirty
	for {
		if !(pDirty != 0) {
			break
		}
		nDirty = nDirty + 1
		goto _1
	_1:
		;
		pDirty = (*TPgHdr)(unsafe.Pointer(pDirty)).FpDirtyNext
	}
	if nCache != 0 {
		v2 = int32(int64(nDirty) * int64(100) / int64(nCache))
	} else {
		v2 = 0
	}
	return v2
}

func _sqlite3PagerIsMemdb(tls *libc.TLS, pPager uintptr) (r int32) {
	return libc.BoolInt32((*TPager)(unsafe.Pointer(pPager)).FtempFile != 0 || (*TPager)(unsafe.Pointer(pPager)).FmemVfs != 0)
}

func _sqlite3PagerSetCachesize(tls *libc.TLS, pPager uintptr, mxPage int32) {
	_sqlite3PcacheSetCachesize(tls, (*TPager)(unsafe.Pointer(pPager)).FpPCache, mxPage)
}

func _sqlite3PagerSetSpillsize(tls *libc.TLS, pPager uintptr, mxPage int32) (r int32) {
	return _sqlite3PcacheSetSpillsize(tls, (*TPager)(unsafe.Pointer(pPager)).FpPCache, mxPage)
}

func _sqlite3PagerTruncateImage(tls *libc.TLS, pPager uintptr, nPage TPgno) {
	(*TPager)(unsafe.Pointer(pPager)).FdbSize = nPage
}

func _sqlite3PagerUnref(tls *libc.TLS, pPg uintptr) {
	if pPg != 0 {
		_sqlite3PagerUnrefNotNull(tls, pPg)
	}
}

func _sqlite3PcacheCleanAll(tls *libc.TLS, pCache uintptr) {
	var p, v1 uintptr
	for {
		v1 = (*TPCache)(unsafe.Pointer(pCache)).FpDirty
		p = v1
		if !(v1 != 0) {
			break
		}
		_sqlite3PcacheMakeClean(tls, p)
	}
}

func _sqlite3PcacheClear(tls *libc.TLS, pCache uintptr) {
	_sqlite3PcacheTruncate(tls, pCache, uint32(0))
}

func _sqlite3PcacheSetCachesize(tls *libc.TLS, pCache uintptr, mxPage int32) {
	(*TPCache)(unsafe.Pointer(pCache)).FszCache = mxPage
	(*(*func(*libc.TLS, uintptr, int32))(unsafe.Pointer(&struct{ uintptr }{_sqlite3Config.Fpcache2.FxCachesize})))(tls, (*TPCache)(unsafe.Pointer(pCache)).FpCache, _numberOfCachePages(tls, pCache))
}

func _sqlite3PcacheSetSpillsize(tls *libc.TLS, p uintptr, mxPage int32) (r int32) {
	var res int32
	if mxPage != 0 {
		if mxPage < 0 {
			mxPage = int32(int64(-1024) * int64(mxPage) / int64((*TPCache)(unsafe.Pointer(p)).FszPage+(*TPCache)(unsafe.Pointer(p)).FszExtra))
		}
		(*TPCache)(unsafe.Pointer(p)).FszSpill = mxPage
	}
	res = _numberOfCachePages(tls, p)
	if res < (*TPCache)(unsafe.Pointer(p)).FszSpill {
		res = (*TPCache)(unsafe.Pointer(p)).FszSpill
	}
	return res
}

func _sqlite3RenameTokenRemap(tls *libc.TLS, pParse uintptr, pTo uintptr, pFrom uintptr) {
	var p uintptr
	p = (*TParse)(unsafe.Pointer(pParse)).FpRename
	for {
		if !(p != 0) {
			break
		}
		if (*TRenameToken)(unsafe.Pointer(p)).Fp == pFrom {
			(*TRenameToken)(unsafe.Pointer(p)).Fp = pTo
			break
		}
		goto _1
	_1:
		;
		p = (*TRenameToken)(unsafe.Pointer(p)).FpNext
	}
}

func _sqlite3Reprepare(tls *libc.TLS, p uintptr) (r int32) {
	var db, pNew, zSql uintptr
	var prepFlags Tu8
	var rc int32
	zSql = Xsqlite3_sql(tls, p)
	db = _sqlite3VdbeDb(tls, p)
	prepFlags = _sqlite3VdbePrepareFlags(tls, p)
	rc = _sqlite3LockAndPrepare(tls, db, zSql, -int32(1), uint32(prepFlags), p, unsafe.Pointer(&pNew), nil)
	if rc != 0 {
		if rc == 7 {
			_sqlite3OomFault(tls, db)
		}
		return rc
	} else {
	}
	_sqlite3VdbeSwap(tls, pNew, p)
	_sqlite3TransferBindings(tls, pNew, p)
	_sqlite3VdbeResetStepResult(tls, pNew)
	_sqlite3VdbeFinalize(tls, pNew)
	return SQLITE_OK
}

func _sqlite3UpsertNextIsIPK(tls *libc.TLS, pUpsert uintptr) (r int32) {
	var pNext uintptr
	if pUpsert == 0 {
		return 0
	}
	pNext = (*TUpsert)(unsafe.Pointer(pUpsert)).FpNextUpsert
	for int32(1) != 0 {
		if pNext == 0 {
			return int32(1)
		}
		if (*TUpsert)(unsafe.Pointer(pNext)).FpUpsertTarget == 0 {
			return int32(1)
		}
		if (*TUpsert)(unsafe.Pointer(pNext)).FpUpsertIdx == 0 {
			return int32(1)
		}
		if !((*TUpsert)(unsafe.Pointer(pNext)).FisDup != 0) {
			return 0
		}
		pNext = (*TUpsert)(unsafe.Pointer(pNext)).FpNextUpsert
	}
	return 0
}

func _sqlite3VarintLen(tls *libc.TLS, v Tu64) (r int32) {
	var i int32
	i = int32(1)
	for {
		v = v >> 7
		if !(v != 0) {
			break
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	return i
}

func _sqlite3VdbeDb(tls *libc.TLS, v uintptr) (r uintptr) {
	return (*TVdbe)(unsafe.Pointer(v)).Fdb
}

func _sqlite3VdbeGetLastOp(tls *libc.TLS, p uintptr) (r uintptr) {
	return _sqlite3VdbeGetOp(tls, p, (*TVdbe)(unsafe.Pointer(p)).FnOp-1)
}

func _sqlite3VdbeMemReleaseMalloc(tls *libc.TLS, p uintptr) {
	if (*TMem)(unsafe.Pointer(p)).FszMalloc != 0 {
		_vdbeMemClear(tls, p)
	}
}

func _sqlite3VdbePrepareFlags(tls *libc.TLS, v uintptr) (r Tu8) {
	return (*TVdbe)(unsafe.Pointer(v)).FprepFlags
}

func _sqlite3VdbeRecordCompare(tls *libc.TLS, nKey1 int32, pKey1 uintptr, pPKey2 uintptr) (r int32) {
	return _sqlite3VdbeRecordCompareWithSkip(tls, nKey1, pKey1, unsafe.Pointer(pPKey2), 0)
}

func _sqlite3VdbeResetStepResult(tls *libc.TLS, p uintptr) {
	(*TVdbe)(unsafe.Pointer(p)).Frc = SQLITE_OK
}

func _sqlite3VdbeSerialTypeLen(tls *libc.TLS, serial_type Tu32) (r Tu32) {
	if serial_type >= 128 {
		return (serial_type - 12) / 2
	} else {
		return uint32(_sqlite3SmallTypeSizes[serial_type])
	}
	return r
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

func _sqlite3WhereIsOrdered(tls *libc.TLS, pWInfo uintptr) (r int32) {
	var v1 int32
	if int32((*TWhereInfo)(unsafe.Pointer(pWInfo)).FnOBSat) < 0 {
		v1 = 0
	} else {
		v1 = int32((*TWhereInfo)(unsafe.Pointer(pWInfo)).FnOBSat)
	}
	return v1
}

func _sqlite3WindowAssemble(tls *libc.TLS, pParse uintptr, pWin uintptr, pPartition uintptr, pOrderBy uintptr, pBase uintptr) (r uintptr) {
	if pWin != 0 {
		(*TWindow)(unsafe.Pointer(pWin)).FpPartition = pPartition
		(*TWindow)(unsafe.Pointer(pWin)).FpOrderBy = pOrderBy
		if pBase != 0 {
			(*TWindow)(unsafe.Pointer(pWin)).FzBase = _sqlite3DbStrNDup(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, (*TToken)(unsafe.Pointer(pBase)).Fz, uint64((*TToken)(unsafe.Pointer(pBase)).Fn))
		}
	} else {
		_sqlite3ExprListDelete(tls, unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb), pPartition)
		_sqlite3ExprListDelete(tls, unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb), pOrderBy)
	}
	return pWin
}

func _sqlite3_prepare__ccgo_gp(tls *libc.TLS, db uintptr, zSql uintptr, nBytes int32, ppStmt unsafe.Pointer, pzTail uintptr) (r int32) {
	var rc int32
	rc = _sqlite3LockAndPrepare(tls, db, zSql, nBytes, uint32(0), uintptr(0), ppStmt, unsafe.Pointer(pzTail))
	return rc
}

func _sqlite3_prepare_v2__ccgo_gp(tls *libc.TLS, db uintptr, zSql uintptr, nBytes int32, ppStmt unsafe.Pointer, pzTail unsafe.Pointer) (r int32) {
	var rc int32
	rc = _sqlite3LockAndPrepare(tls, db, zSql, nBytes, uint32(SQLITE_PREPARE_SAVESQL), uintptr(0), ppStmt, pzTail)
	return rc
}

func _sqlite3_prepare_v3__ccgo_gp(tls *libc.TLS, db uintptr, zSql uintptr, nBytes int32, prepFlags uint32, ppStmt unsafe.Pointer, pzTail uintptr) (r int32) {
	var rc int32
	rc = _sqlite3LockAndPrepare(tls, db, zSql, nBytes, uint32(SQLITE_PREPARE_SAVESQL)|prepFlags&63, uintptr(0), ppStmt, unsafe.Pointer(pzTail))
	return rc
}

func _tableSkipIntegrityCheck(tls *libc.TLS, pTab uintptr, pObjTab uintptr) (r int32) {
	if pObjTab != 0 {
		return libc.BoolInt32(pTab != pObjTab)
	} else {
		return libc.BoolInt32((*TTable)(unsafe.Pointer(pTab)).FtabFlags&131072 != 0)
	}
	return r
}

func _vdbeIncrBgPopulate(tls *libc.TLS, pIncr uintptr) (r int32) {
	var p uintptr
	p = pIncr
	return _vdbeSorterCreateThread(tls, (*TIncrMerger)(unsafe.Pointer(pIncr)).FpTask, __ccgo_fp(_vdbeIncrPopulateThread), p)
}

func _vdbePmaReaderIncrInit(tls *libc.TLS, pReadr uintptr, eMode int32) (r int32) {
	var pCtx, pIncr uintptr
	var rc int32
	pIncr = (*TPmaReader)(unsafe.Pointer(pReadr)).FpIncr
	rc = SQLITE_OK
	if pIncr != 0 {
		if (*TIncrMerger)(unsafe.Pointer(pIncr)).FbUseThread != 0 {
			pCtx = pReadr
			rc = _vdbeSorterCreateThread(tls, (*TIncrMerger)(unsafe.Pointer(pIncr)).FpTask, __ccgo_fp(_vdbePmaReaderBgIncrInit), pCtx)
		} else {
			rc = _vdbePmaReaderIncrMergeInit(tls, pReadr, eMode)
		}
	}
	return rc
}

func _vdbePmaWriteVarint(tls *libc.TLS, p uintptr, iVal Tu64) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var nByte int32
	var _ [10]Tu8
	nByte = _sqlite3PutVarint(tls, unsafe.Pointer(bp), iVal)
	_vdbePmaWriteBlob(tls, p, bp, nByte)
}

func _vdbeSortAllocUnpacked(tls *libc.TLS, pTask uintptr) (r int32) {
	if (*TSortSubtask)(unsafe.Pointer(pTask)).FpUnpacked == 0 {
		(*TSortSubtask)(unsafe.Pointer(pTask)).FpUnpacked = _sqlite3VdbeAllocUnpackedRecord(tls, (*TVdbeSorter)(unsafe.Pointer((*TSortSubtask)(unsafe.Pointer(pTask)).FpSorter)).FpKeyInfo)
		if (*TSortSubtask)(unsafe.Pointer(pTask)).FpUnpacked == 0 {
			return int32(SQLITE_NOMEM)
		}
		(*TUnpackedRecord)(unsafe.Pointer((*TSortSubtask)(unsafe.Pointer(pTask)).FpUnpacked)).FnField = (*TKeyInfo)(unsafe.Pointer((*TVdbeSorter)(unsafe.Pointer((*TSortSubtask)(unsafe.Pointer(pTask)).FpSorter)).FpKeyInfo)).FnKeyField
		(*TUnpackedRecord)(unsafe.Pointer((*TSortSubtask)(unsafe.Pointer(pTask)).FpUnpacked)).FerrCode = uint8(0)
	}
	return SQLITE_OK
}

func _vdbeSorterCompare(tls *libc.TLS, pTask uintptr, pbKey2Cached uintptr, pKey1 uintptr, nKey1 int32, pKey2 uintptr, nKey2 int32) (r int32) {
	var r2 uintptr
	r2 = (*TSortSubtask)(unsafe.Pointer(pTask)).FpUnpacked
	if !(*(*int32)(unsafe.Pointer(pbKey2Cached)) != 0) {
		_sqlite3VdbeRecordUnpack(tls, nKey2, pKey2, r2)
		*(*int32)(unsafe.Pointer(pbKey2Cached)) = int32(1)
	}
	return _sqlite3VdbeRecordCompare(tls, nKey1, pKey1, r2)
}

func _vdbeSorterCompareTail(tls *libc.TLS, pTask uintptr, pbKey2Cached uintptr, pKey1 uintptr, nKey1 int32, pKey2 uintptr, nKey2 int32) (r int32) {
	var r2 uintptr
	r2 = (*TSortSubtask)(unsafe.Pointer(pTask)).FpUnpacked
	if *(*int32)(unsafe.Pointer(pbKey2Cached)) == 0 {
		_sqlite3VdbeRecordUnpack(tls, nKey2, pKey2, r2)
		*(*int32)(unsafe.Pointer(pbKey2Cached)) = int32(1)
	}
	return _sqlite3VdbeRecordCompareWithSkip(tls, nKey1, pKey1, unsafe.Pointer(r2), int32(1))
}

func _vdbeSorterCreateThread(tls *libc.TLS, pTask uintptr, __ccgo_fp_xTask uintptr, pIn uintptr) (r int32) {
	return _sqlite3ThreadCreate(tls, pTask, __ccgo_fp_xTask, pIn)
}

func _vdbeSorterMapFile(tls *libc.TLS, pTask uintptr, pFile uintptr, pp uintptr) (r int32) {
	var pFd uintptr
	var rc int32
	rc = SQLITE_OK
	if (*TSorterFile)(unsafe.Pointer(pFile)).FiEof <= int64((*Tsqlite3)(unsafe.Pointer((*TVdbeSorter)(unsafe.Pointer((*TSortSubtask)(unsafe.Pointer(pTask)).FpSorter)).Fdb)).FnMaxSorterMmap) {
		pFd = (*TSorterFile)(unsafe.Pointer(pFile)).FpFd
		if (*Tsqlite3_io_methods)(unsafe.Pointer((*Tsqlite3_file)(unsafe.Pointer(pFd)).FpMethods)).FiVersion >= 3 {
			rc = _sqlite3OsFetch(tls, pFd, 0, int32((*TSorterFile)(unsafe.Pointer(pFile)).FiEof), pp)
		}
	}
	return rc
}

func _walBusyLock(tls *libc.TLS, pWal uintptr, __ccgo_fp_xBusy uintptr, pBusyArg uintptr, lockIdx int32, n int32) (r int32) {
	var rc int32
	for cond := true; cond; cond = __ccgo_fp_xBusy != 0 && rc == 5 && (*(*func(*libc.TLS, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{__ccgo_fp_xBusy})))(tls, pBusyArg) != 0 {
		rc = _walLockExclusive(tls, pWal, lockIdx, n)
	}
	return rc
}

func _walIteratorFree(tls *libc.TLS, p uintptr) {
	Xsqlite3_free(tls, p)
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
		_sqlite3ErrorWithMsg(tls, db, int32(SQLITE_ERROR), __ccgo_ts+26195, libc.VaList(bp+8, zDb))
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

func _corruptSchema(tls *libc.TLS, pData unsafe.Pointer, azObj uintptr, zExtra uintptr) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var db, z, zObj, v1 uintptr
	db = *(*uintptr)(pData)
	if (*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed != 0 {
		*(*int32)(unsafe.Add(pData, 20)) = int32(SQLITE_NOMEM)
	} else {
		if *(*uintptr)(unsafe.Pointer(*(*uintptr)(unsafe.Add(pData, 8)))) != 0 {
		} else {
			if *(*Tu32)(unsafe.Add(pData, 24))&uint32(7) != 0 {
				*(*uintptr)(unsafe.Pointer(*(*uintptr)(unsafe.Add(pData, 8)))) = _sqlite3MPrintf(tls, db, __ccgo_ts+20136, libc.VaList(bp+8, *(*uintptr)(unsafe.Pointer(azObj)), *(*uintptr)(unsafe.Pointer(azObj + 1*8)), _azAlterType[*(*Tu32)(unsafe.Add(pData, 24))&7-1], zExtra))
				*(*int32)(unsafe.Add(pData, 20)) = int32(SQLITE_ERROR)
			} else {
				if (*Tsqlite3)(unsafe.Pointer(db)).Fflags&1 != 0 {
					*(*int32)(unsafe.Add(pData, 20)) = _sqlite3CorruptError(tls, int32(148895))
				} else {
					if *(*uintptr)(unsafe.Pointer(azObj + 1*8)) != 0 {
						v1 = *(*uintptr)(unsafe.Pointer(azObj + 1*8))
					} else {
						v1 = __ccgo_ts + 5345
					}
					zObj = v1
					z = _sqlite3MPrintf(tls, db, __ccgo_ts+20164, libc.VaList(bp+8, zObj))
					if zExtra != 0 && *(*int8)(unsafe.Pointer(zExtra)) != 0 {
						z = _sqlite3MPrintf(tls, db, __ccgo_ts+20195, libc.VaList(bp+8, z, zExtra))
					}
					*(*uintptr)(unsafe.Pointer(*(*uintptr)(unsafe.Add(pData, 8)))) = z
					*(*int32)(unsafe.Add(pData, 20)) = _sqlite3CorruptError(tls, int32(148902))
				}
			}
		}
	}
}

func _fts5ConfigParseSpecial(tls *libc.TLS, pConfig uintptr, zCmd uintptr, zArg uintptr, pzErr uintptr) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var aDetail [4]TFts5Enum
	var azArg, p, p1, p2, pSpace uintptr
	var bFirst, nByte, nCmd, nPre, rc, v2 int32
	var nArg Tsqlite3_int64
	rc = SQLITE_OK
	nCmd = int32(libc.Xstrlen(tls, zCmd))
	if Xsqlite3_strnicmp(tls, __ccgo_ts+37698, zCmd, nCmd) == 0 {
		nByte = int32(124)
		bFirst = int32(1)
		if (*TFts5Config)(unsafe.Pointer(pConfig)).FaPrefix == 0 {
			(*TFts5Config)(unsafe.Pointer(pConfig)).FaPrefix = _sqlite3Fts5MallocZero(tls, unsafe.Pointer(&rc), int64(nByte))
			if rc != 0 {
				return rc
			}
		}
		p = zArg
		for int32(1) != 0 {
			nPre = 0
			for int32(*(*int8)(unsafe.Pointer(p))) == 32 {
				p = p + 1
			}
			if bFirst == 0 && int32(*(*int8)(unsafe.Pointer(p))) == 44 {
				p = p + 1
				for int32(*(*int8)(unsafe.Pointer(p))) == 32 {
					p = p + 1
				}
			} else {
				if int32(*(*int8)(unsafe.Pointer(p))) == 0 {
					break
				}
			}
			if int32(*(*int8)(unsafe.Pointer(p))) < 48 || int32(*(*int8)(unsafe.Pointer(p))) > 57 {
				*(*uintptr)(unsafe.Pointer(pzErr)) = Xsqlite3_mprintf(tls, __ccgo_ts+37705, 0)
				rc = int32(SQLITE_ERROR)
				break
			}
			if (*TFts5Config)(unsafe.Pointer(pConfig)).FnPrefix == 31 {
				*(*uintptr)(unsafe.Pointer(pzErr)) = Xsqlite3_mprintf(tls, __ccgo_ts+37736, libc.VaList(bp+8, int32(FTS5_MAX_PREFIX_INDEXES)))
				rc = int32(SQLITE_ERROR)
				break
			}
			for int32(*(*int8)(unsafe.Pointer(p))) >= 48 && int32(*(*int8)(unsafe.Pointer(p))) <= 57 && nPre < 1000 {
				nPre = nPre*10 + (int32(*(*int8)(unsafe.Pointer(p))) - 48)
				p = p + 1
			}
			if nPre <= 0 || nPre >= 1000 {
				*(*uintptr)(unsafe.Pointer(pzErr)) = Xsqlite3_mprintf(tls, __ccgo_ts+37769, 0)
				rc = int32(SQLITE_ERROR)
				break
			}
			*(*int32)(unsafe.Pointer((*TFts5Config)(unsafe.Pointer(pConfig)).FaPrefix + uintptr((*TFts5Config)(unsafe.Pointer(pConfig)).FnPrefix)*4)) = nPre
			(*TFts5Config)(unsafe.Pointer(pConfig)).FnPrefix = (*TFts5Config)(unsafe.Pointer(pConfig)).FnPrefix + 1
			bFirst = 0
		}
		return rc
	}
	if Xsqlite3_strnicmp(tls, __ccgo_ts+37806, zCmd, nCmd) == 0 {
		p1 = zArg
		nArg = int64(libc.Xstrlen(tls, zArg) + 1)
		azArg = _sqlite3Fts5MallocZero(tls, unsafe.Pointer(&rc), int64(uint64(10)*uint64(nArg)))
		if azArg != 0 {
			pSpace = azArg + uintptr(nArg)*8
			if (*TFts5Config)(unsafe.Pointer(pConfig)).Ft.FazArg != 0 {
				*(*uintptr)(unsafe.Pointer(pzErr)) = Xsqlite3_mprintf(tls, __ccgo_ts+37815, 0)
				rc = int32(SQLITE_ERROR)
			} else {
				nArg = 0
				for {
					if !(p1 != 0 && *(*int8)(unsafe.Pointer(p1)) != 0) {
						break
					}
					p2 = _fts5ConfigSkipWhitespace(tls, p1)
					if int32(*(*int8)(unsafe.Pointer(p2))) == 39 {
						p1 = _fts5ConfigSkipLiteral(tls, p2)
					} else {
						p1 = _fts5ConfigSkipBareword(tls, p2)
					}
					if p1 != 0 {
						libc.Xmemcpy(tls, pSpace, p2, uint64(int64(p1)-int64(p2)))
						*(*uintptr)(unsafe.Pointer(azArg + uintptr(nArg)*8)) = pSpace
						_sqlite3Fts5Dequote(tls, pSpace)
						pSpace = pSpace + uintptr(int64(p1)-int64(p2)+1)
						p1 = _fts5ConfigSkipWhitespace(tls, p1)
					}
					goto _1
				_1:
					;
					nArg = nArg + 1
				}
				if p1 == 0 {
					*(*uintptr)(unsafe.Pointer(pzErr)) = Xsqlite3_mprintf(tls, __ccgo_ts+37848, 0)
					rc = int32(SQLITE_ERROR)
				} else {
					(*TFts5Config)(unsafe.Pointer(pConfig)).Ft.FazArg = azArg
					(*TFts5Config)(unsafe.Pointer(pConfig)).Ft.FnArg = int32(nArg)
					azArg = uintptr(0)
				}
			}
		}
		Xsqlite3_free(tls, azArg)
		return rc
	}
	if Xsqlite3_strnicmp(tls, __ccgo_ts+37882, zCmd, nCmd) == 0 {
		if (*TFts5Config)(unsafe.Pointer(pConfig)).FeContent != FTS5_CONTENT_NORMAL {
			*(*uintptr)(unsafe.Pointer(pzErr)) = Xsqlite3_mprintf(tls, __ccgo_ts+37890, 0)
			rc = int32(SQLITE_ERROR)
		} else {
			if *(*int8)(unsafe.Pointer(zArg)) != 0 {
				(*TFts5Config)(unsafe.Pointer(pConfig)).FeContent = int32(FTS5_CONTENT_EXTERNAL)
				(*TFts5Config)(unsafe.Pointer(pConfig)).FzContent = _sqlite3Fts5Mprintf(tls, unsafe.Pointer(&rc), __ccgo_ts+37922, libc.VaList(bp+8, (*TFts5Config)(unsafe.Pointer(pConfig)).FzDb, zArg))
			} else {
				(*TFts5Config)(unsafe.Pointer(pConfig)).FeContent = int32(FTS5_CONTENT_NONE)
			}
		}
		return rc
	}
	if Xsqlite3_strnicmp(tls, __ccgo_ts+37928, zCmd, nCmd) == 0 {
		if int32(*(*int8)(unsafe.Pointer(zArg))) != 48 && int32(*(*int8)(unsafe.Pointer(zArg))) != 49 || int32(*(*int8)(unsafe.Pointer(zArg + 1))) != 0 {
			*(*uintptr)(unsafe.Pointer(pzErr)) = Xsqlite3_mprintf(tls, __ccgo_ts+37947, 0)
			rc = int32(SQLITE_ERROR)
		} else {
			(*TFts5Config)(unsafe.Pointer(pConfig)).FbContentlessDelete = libc.BoolInt32(int32(*(*int8)(unsafe.Pointer(zArg))) == 49)
		}
		return rc
	}
	if Xsqlite3_strnicmp(tls, __ccgo_ts+37990, zCmd, nCmd) == 0 {
		if int32(*(*int8)(unsafe.Pointer(zArg))) != 48 && int32(*(*int8)(unsafe.Pointer(zArg))) != 49 || int32(*(*int8)(unsafe.Pointer(zArg + 1))) != 0 {
			*(*uintptr)(unsafe.Pointer(pzErr)) = Xsqlite3_mprintf(tls, __ccgo_ts+37947, 0)
			rc = int32(SQLITE_ERROR)
		} else {
			(*TFts5Config)(unsafe.Pointer(pConfig)).FbContentlessUnindexed = libc.BoolInt32(int32(*(*int8)(unsafe.Pointer(zArg))) == 49)
		}
		return rc
	}
	if Xsqlite3_strnicmp(tls, __ccgo_ts+38012, zCmd, nCmd) == 0 {
		if (*TFts5Config)(unsafe.Pointer(pConfig)).FzContentRowid != 0 {
			*(*uintptr)(unsafe.Pointer(pzErr)) = Xsqlite3_mprintf(tls, __ccgo_ts+38026, 0)
			rc = int32(SQLITE_ERROR)
		} else {
			(*TFts5Config)(unsafe.Pointer(pConfig)).FzContentRowid = _sqlite3Fts5Strndup(tls, unsafe.Pointer(&rc), zArg, -int32(1))
		}
		return rc
	}
	if Xsqlite3_strnicmp(tls, __ccgo_ts+38064, zCmd, nCmd) == 0 {
		if int32(*(*int8)(unsafe.Pointer(zArg))) != 48 && int32(*(*int8)(unsafe.Pointer(zArg))) != 49 || int32(*(*int8)(unsafe.Pointer(zArg + 1))) != 0 {
			*(*uintptr)(unsafe.Pointer(pzErr)) = Xsqlite3_mprintf(tls, __ccgo_ts+38075, 0)
			rc = int32(SQLITE_ERROR)
		} else {
			(*TFts5Config)(unsafe.Pointer(pConfig)).FbColumnsize = libc.BoolInt32(int32(*(*int8)(unsafe.Pointer(zArg))) == 49)
		}
		return rc
	}
	if Xsqlite3_strnicmp(tls, __ccgo_ts+38110, zCmd, nCmd) == 0 {
		if int32(*(*int8)(unsafe.Pointer(zArg))) != 48 && int32(*(*int8)(unsafe.Pointer(zArg))) != 49 || int32(*(*int8)(unsafe.Pointer(zArg + 1))) != 0 {
			*(*uintptr)(unsafe.Pointer(pzErr)) = Xsqlite3_mprintf(tls, __ccgo_ts+38117, 0)
			rc = int32(SQLITE_ERROR)
		} else {
			(*TFts5Config)(unsafe.Pointer(pConfig)).FbLocale = libc.BoolInt32(int32(*(*int8)(unsafe.Pointer(zArg))) == 49)
		}
		return rc
	}
	if Xsqlite3_strnicmp(tls, __ccgo_ts+5752, zCmd, nCmd) == 0 {
		aDetail = [4]TFts5Enum{0: {FzName: __ccgo_ts + 8582, FeVal: int32(FTS5_DETAIL_NONE)}, 1: {FzName: __ccgo_ts + 19129}, 2: {FzName: __ccgo_ts + 38148, FeVal: int32(FTS5_DETAIL_COLUMNS)}, 3: {}}
		v2 = _fts5ConfigSetEnum(tls, unsafe.Pointer(&aDetail), zArg, pConfig+116)
		rc = v2
		if v2 != 0 {
			*(*uintptr)(unsafe.Pointer(pzErr)) = Xsqlite3_mprintf(tls, __ccgo_ts+38156, 0)
		}
		return rc
	}
	if Xsqlite3_strnicmp(tls, __ccgo_ts+38187, zCmd, nCmd) == 0 {
		if int32(*(*int8)(unsafe.Pointer(zArg))) != 48 && int32(*(*int8)(unsafe.Pointer(zArg))) != 49 || int32(*(*int8)(unsafe.Pointer(zArg + 1))) != 0 {
			*(*uintptr)(unsafe.Pointer(pzErr)) = Xsqlite3_mprintf(tls, __ccgo_ts+38197, 0)
			rc = int32(SQLITE_ERROR)
		} else {
			(*TFts5Config)(unsafe.Pointer(pConfig)).FbTokendata = libc.BoolInt32(int32(*(*int8)(unsafe.Pointer(zArg))) == 49)
		}
		return rc
	}
	*(*uintptr)(unsafe.Pointer(pzErr)) = Xsqlite3_mprintf(tls, __ccgo_ts+38231, libc.VaList(bp+8, nCmd, zCmd))
	return int32(SQLITE_ERROR)
}

func _fts5ExprGetToken(tls *libc.TLS, pParse unsafe.Pointer, pz unsafe.Pointer, pToken uintptr) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var tok int32
	var z, z2, z21 uintptr
	z = *(*uintptr)(pz)
	for _fts5ExprIsspace(tls, *(*int8)(unsafe.Pointer(z))) != 0 {
		z = z + 1
	}
	(*TFts5Token)(unsafe.Pointer(pToken)).Fp = z
	(*TFts5Token)(unsafe.Pointer(pToken)).Fn = int32(1)
	switch int32(*(*int8)(unsafe.Pointer(z))) {
	case int32('('):
		tok = int32(FTS5_LP)
	case int32(')'):
		tok = int32(FTS5_RP)
	case int32('{'):
		tok = int32(FTS5_LCP)
	case int32('}'):
		tok = int32(FTS5_RCP)
	case int32(':'):
		tok = int32(FTS5_COLON)
	case int32(','):
		tok = int32(FTS5_COMMA)
	case int32('+'):
		tok = int32(FTS5_PLUS)
	case int32('*'):
		tok = int32(FTS5_STAR)
	case int32('-'):
		tok = int32(FTS5_MINUS)
	case int32('^'):
		tok = int32(FTS5_CARET)
	case int32('\000'):
		tok = FTS5_EOF
	case int32('"'):
		tok = int32(FTS5_STRING)
		z2 = z + 1
		for {
			if !(int32(1) != 0) {
				break
			}
			if int32(*(*int8)(unsafe.Pointer(z2))) == 34 {
				z2 = z2 + 1
				if int32(*(*int8)(unsafe.Pointer(z2))) != 34 {
					break
				}
			}
			if int32(*(*int8)(unsafe.Pointer(z2))) == 0 {
				_sqlite3Fts5ParseError(tls, pParse, __ccgo_ts+38838, 0)
				return FTS5_EOF
			}
			goto _1
		_1:
			;
			z2 = z2 + 1
		}
		(*TFts5Token)(unsafe.Pointer(pToken)).Fn = int32(int64(z2) - int64(z))
	default:
		if _sqlite3Fts5IsBareword(tls, *(*int8)(unsafe.Pointer(z))) == 0 {
			_sqlite3Fts5ParseError(tls, pParse, __ccgo_ts+38858, libc.VaList(bp+8, z))
			return FTS5_EOF
		}
		tok = int32(FTS5_STRING)
		z21 = z + 1
		for {
			if !(_sqlite3Fts5IsBareword(tls, *(*int8)(unsafe.Pointer(z21))) != 0) {
				break
			}
			goto _2
		_2:
			;
			z21 = z21 + 1
		}
		(*TFts5Token)(unsafe.Pointer(pToken)).Fn = int32(int64(z21) - int64(z))
		if (*TFts5Token)(unsafe.Pointer(pToken)).Fn == 2 && libc.Xmemcmp(tls, (*TFts5Token)(unsafe.Pointer(pToken)).Fp, __ccgo_ts+38889, uint64(2)) == 0 {
			tok = int32(FTS5_OR)
		}
		if (*TFts5Token)(unsafe.Pointer(pToken)).Fn == 3 && libc.Xmemcmp(tls, (*TFts5Token)(unsafe.Pointer(pToken)).Fp, __ccgo_ts+38892, uint64(3)) == 0 {
			tok = int32(FTS5_NOT)
		}
		if (*TFts5Token)(unsafe.Pointer(pToken)).Fn == 3 && libc.Xmemcmp(tls, (*TFts5Token)(unsafe.Pointer(pToken)).Fp, __ccgo_ts+32629, uint64(3)) == 0 {
			tok = int32(FTS5_AND)
		}
		break
	}
	*(*uintptr)(pz) = (*TFts5Token)(unsafe.Pointer(pToken)).Fp + uintptr((*TFts5Token)(unsafe.Pointer(pToken)).Fn)
	return tok
}

func _fts5FilterMethod(tls *libc.TLS, pCursor uintptr, idxNum int32, idxStr uintptr, nVal int32, apVal uintptr) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var bDesc, bFreeAndReset, bGlob, bInternal, bOrderByRank, bPrefixInsttoken, i, iCol, iIdxStr, rc, v2, v3 int32
	var pConfig, pCsr, pExpr, pRank, pRowidEq, pRowidGe, pRowidLe, pTab, pzErr, pzErrmsg, zText, zText1, v6 uintptr
	pTab = (*Tsqlite3_vtab_cursor)(unsafe.Pointer(pCursor)).FpVtab
	pConfig = (*TFts5FullTable)(unsafe.Pointer(pTab)).Fp.FpConfig
	pCsr = pCursor
	rc = SQLITE_OK
	pRank = uintptr(0)
	pRowidEq = uintptr(0)
	pRowidLe = uintptr(0)
	pRowidGe = uintptr(0)
	pzErrmsg = (*TFts5Config)(unsafe.Pointer(pConfig)).FpzErrmsg
	bPrefixInsttoken = (*TFts5Config)(unsafe.Pointer(pConfig)).FbPrefixInsttoken
	iIdxStr = 0
	pExpr = uintptr(0)
	if (*TFts5Cursor)(unsafe.Pointer(pCsr)).FePlan != 0 {
		_fts5FreeCursorComponents(tls, pCsr)
		libc.Xmemset(tls, pCsr+32, 0, uint64(184)-uint64(int64(pCsr+32)-int64(pCsr)))
	}
	(*TFts5Config)(unsafe.Pointer(pConfig)).FpzErrmsg = pTab + 16
	i = 0
	for {
		if !(i < nVal) {
			break
		}
		v2 = iIdxStr
		iIdxStr = iIdxStr + 1
		switch int32(*(*int8)(unsafe.Pointer(idxStr + uintptr(v2)))) {
		case int32('r'):
			pRank = *(*uintptr)(unsafe.Pointer(apVal + uintptr(i)*8))
		case int32('M'):
			zText = uintptr(0)
			bFreeAndReset = 0
			bInternal = 0
			rc = _fts5ExtractExprText(tls, pConfig, *(*uintptr)(unsafe.Pointer(apVal + uintptr(i)*8)), unsafe.Pointer(&zText), unsafe.Pointer(&bFreeAndReset))
			if rc != SQLITE_OK {
				goto filter_out
			}
			if zText == 0 {
				zText = __ccgo_ts + 1732
			}
			if Xsqlite3_value_subtype(tls, *(*uintptr)(unsafe.Pointer(apVal + uintptr(i)*8))) == 73 {
				(*TFts5Config)(unsafe.Pointer(pConfig)).FbPrefixInsttoken = int32(1)
			}
			iCol = 0
			for cond := true; cond; cond = int32(*(*int8)(unsafe.Pointer(idxStr + uintptr(iIdxStr)))) >= 48 && int32(*(*int8)(unsafe.Pointer(idxStr + uintptr(iIdxStr)))) <= 57 {
				iCol = iCol*10 + (int32(*(*int8)(unsafe.Pointer(idxStr + uintptr(iIdxStr)))) - 48)
				iIdxStr = iIdxStr + 1
			}
			if int32(*(*int8)(unsafe.Pointer(zText))) == 42 {
				rc = _fts5SpecialMatch(tls, pTab, pCsr, zText+1)
				bInternal = int32(1)
			} else {
				pzErr = pTab + 16
				rc = _sqlite3Fts5ExprNew(tls, pConfig, 0, iCol, zText, unsafe.Pointer(&pExpr), pzErr)
				if rc == SQLITE_OK {
					rc = _sqlite3Fts5ExprAnd(tls, pCsr+64, pExpr)
					pExpr = uintptr(0)
				}
			}
			if bFreeAndReset != 0 {
				Xsqlite3_free(tls, zText)
				_sqlite3Fts5ClearLocale(tls, pConfig)
			}
			if bInternal != 0 || rc != SQLITE_OK {
				goto filter_out
			}
		case int32('L'):
			fallthrough
		case int32('G'):
			bGlob = libc.BoolInt32(int32(*(*int8)(unsafe.Pointer(idxStr + uintptr(iIdxStr-1)))) == 71)
			zText1 = Xsqlite3_value_text(tls, *(*uintptr)(unsafe.Pointer(apVal + uintptr(i)*8)))
			iCol = 0
			for cond := true; cond; cond = int32(*(*int8)(unsafe.Pointer(idxStr + uintptr(iIdxStr)))) >= 48 && int32(*(*int8)(unsafe.Pointer(idxStr + uintptr(iIdxStr)))) <= 57 {
				iCol = iCol*10 + (int32(*(*int8)(unsafe.Pointer(idxStr + uintptr(iIdxStr)))) - 48)
				iIdxStr = iIdxStr + 1
			}
			if zText1 != 0 {
				rc = _sqlite3Fts5ExprPattern(tls, pConfig, bGlob, iCol, zText1, unsafe.Pointer(&pExpr))
			}
			if rc == SQLITE_OK {
				rc = _sqlite3Fts5ExprAnd(tls, pCsr+64, pExpr)
				pExpr = uintptr(0)
			}
			if rc != SQLITE_OK {
				goto filter_out
			}
		case int32('='):
			pRowidEq = *(*uintptr)(unsafe.Pointer(apVal + uintptr(i)*8))
		case int32('<'):
			pRowidLe = *(*uintptr)(unsafe.Pointer(apVal + uintptr(i)*8))
		default:
			pRowidGe = *(*uintptr)(unsafe.Pointer(apVal + uintptr(i)*8))
			break
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	if idxNum&32 != 0 {
		v2 = int32(1)
	} else {
		v2 = 0
	}
	bOrderByRank = v2
	if idxNum&128 != 0 {
		v3 = int32(1)
	} else {
		v3 = 0
	}
	v2 = v3
	bDesc = v2
	(*TFts5Cursor)(unsafe.Pointer(pCsr)).FbDesc = v2
	if pRowidEq != 0 {
		v6 = pRowidEq
		pRowidGe = v6
		pRowidLe = v6
	}
	if bDesc != 0 {
		(*TFts5Cursor)(unsafe.Pointer(pCsr)).FiFirstRowid = _fts5GetRowidLimit(tls, pRowidLe, int64(9223372036854775807))
		(*TFts5Cursor)(unsafe.Pointer(pCsr)).FiLastRowid = _fts5GetRowidLimit(tls, pRowidGe, int64(-9223372036854775808))
	} else {
		(*TFts5Cursor)(unsafe.Pointer(pCsr)).FiLastRowid = _fts5GetRowidLimit(tls, pRowidLe, int64(9223372036854775807))
		(*TFts5Cursor)(unsafe.Pointer(pCsr)).FiFirstRowid = _fts5GetRowidLimit(tls, pRowidGe, int64(-9223372036854775808))
	}
	rc = _sqlite3Fts5IndexLoadConfig(tls, (*TFts5FullTable)(unsafe.Pointer(pTab)).Fp.FpIndex)
	if rc != SQLITE_OK {
		goto filter_out
	}
	if (*TFts5FullTable)(unsafe.Pointer(pTab)).FpSortCsr != 0 {
		if (*TFts5Cursor)(unsafe.Pointer((*TFts5FullTable)(unsafe.Pointer(pTab)).FpSortCsr)).FbDesc != 0 {
			(*TFts5Cursor)(unsafe.Pointer(pCsr)).FiLastRowid = (*TFts5Cursor)(unsafe.Pointer((*TFts5FullTable)(unsafe.Pointer(pTab)).FpSortCsr)).FiFirstRowid
			(*TFts5Cursor)(unsafe.Pointer(pCsr)).FiFirstRowid = (*TFts5Cursor)(unsafe.Pointer((*TFts5FullTable)(unsafe.Pointer(pTab)).FpSortCsr)).FiLastRowid
		} else {
			(*TFts5Cursor)(unsafe.Pointer(pCsr)).FiLastRowid = (*TFts5Cursor)(unsafe.Pointer((*TFts5FullTable)(unsafe.Pointer(pTab)).FpSortCsr)).FiLastRowid
			(*TFts5Cursor)(unsafe.Pointer(pCsr)).FiFirstRowid = (*TFts5Cursor)(unsafe.Pointer((*TFts5FullTable)(unsafe.Pointer(pTab)).FpSortCsr)).FiFirstRowid
		}
		(*TFts5Cursor)(unsafe.Pointer(pCsr)).FePlan = int32(FTS5_PLAN_SOURCE)
		(*TFts5Cursor)(unsafe.Pointer(pCsr)).FpExpr = (*TFts5Cursor)(unsafe.Pointer((*TFts5FullTable)(unsafe.Pointer(pTab)).FpSortCsr)).FpExpr
		rc = _fts5CursorFirst(tls, pTab, pCsr, bDesc)
	} else {
		if (*TFts5Cursor)(unsafe.Pointer(pCsr)).FpExpr != 0 {
			rc = _fts5CursorParseRank(tls, pConfig, pCsr, pRank)
			if rc == SQLITE_OK {
				if bOrderByRank != 0 {
					(*TFts5Cursor)(unsafe.Pointer(pCsr)).FePlan = int32(FTS5_PLAN_SORTED_MATCH)
					rc = _fts5CursorFirstSorted(tls, pTab, pCsr, bDesc)
				} else {
					(*TFts5Cursor)(unsafe.Pointer(pCsr)).FePlan = int32(FTS5_PLAN_MATCH)
					rc = _fts5CursorFirst(tls, pTab, pCsr, bDesc)
				}
			}
		} else {
			if (*TFts5Config)(unsafe.Pointer(pConfig)).FzContent == 0 {
				_fts5SetVtabError(tls, pTab, __ccgo_ts+40208, libc.VaList(bp+8, (*TFts5Config)(unsafe.Pointer(pConfig)).FzName))
				rc = int32(SQLITE_ERROR)
			} else {
				if pRowidEq != 0 {
					v2 = int32(FTS5_PLAN_ROWID)
				} else {
					v2 = int32(FTS5_PLAN_SCAN)
				}
				(*TFts5Cursor)(unsafe.Pointer(pCsr)).FePlan = v2
				rc = _sqlite3Fts5StorageStmt(tls, (*TFts5FullTable)(unsafe.Pointer(pTab)).FpStorage, _fts5StmtType(tls, pCsr), pCsr+56, pTab+16)
				if rc == SQLITE_OK {
					if pRowidEq != 0 {
						Xsqlite3_bind_value(tls, (*TFts5Cursor)(unsafe.Pointer(pCsr)).FpStmt, int32(1), pRowidEq)
					} else {
						Xsqlite3_bind_int64(tls, (*TFts5Cursor)(unsafe.Pointer(pCsr)).FpStmt, int32(1), (*TFts5Cursor)(unsafe.Pointer(pCsr)).FiFirstRowid)
						Xsqlite3_bind_int64(tls, (*TFts5Cursor)(unsafe.Pointer(pCsr)).FpStmt, int32(2), (*TFts5Cursor)(unsafe.Pointer(pCsr)).FiLastRowid)
					}
					rc = _fts5NextMethod(tls, pCursor)
				}
			}
		}
	}
	goto filter_out
filter_out:
	;
	_sqlite3Fts5ExprFree(tls, pExpr)
	(*TFts5Config)(unsafe.Pointer(pConfig)).FpzErrmsg = pzErrmsg
	(*TFts5Config)(unsafe.Pointer(pConfig)).FbPrefixInsttoken = bPrefixInsttoken
	return rc
}

func _sqlite3CreateForeignKey(tls *libc.TLS, pParse uintptr, pFromCol uintptr, pTo uintptr, pToCol uintptr, flags int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var db, p, pFKey, pNextTo, z uintptr
	var i, iCol, j, n, nCol int32
	var nByte Ti64
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	pFKey = uintptr(0)
	p = (*TParse)(unsafe.Pointer(pParse)).FpNewTable
	if p == 0 || int32((*TParse)(unsafe.Pointer(pParse)).FeParseMode) == 1 {
		goto fk_end
	}
	if pFromCol == 0 {
		iCol = int32((*TTable)(unsafe.Pointer(p)).FnCol) - 1
		if iCol < 0 {
			goto fk_end
		}
		if pToCol != 0 && (*TExprList)(unsafe.Pointer(pToCol)).FnExpr != 1 {
			_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+15284, libc.VaList(bp+8, (*(*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer(p)).FaCol + uintptr(iCol)*16))).FzCnName, pTo))
			goto fk_end
		}
		nCol = int32(1)
	} else {
		if pToCol != 0 && (*TExprList)(unsafe.Pointer(pToCol)).FnExpr != (*TExprList)(unsafe.Pointer(pFromCol)).FnExpr {
			_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+15347, 0)
			goto fk_end
		} else {
			nCol = (*TExprList)(unsafe.Pointer(pFromCol)).FnExpr
		}
	}
	nByte = int64(uint64(64) + uint64(nCol)*16 + uint64((*TToken)(unsafe.Pointer(pTo)).Fn) + 1)
	if pToCol != 0 {
		i = 0
		for {
			if !(i < (*TExprList)(unsafe.Pointer(pToCol)).FnExpr) {
				break
			}
			nByte = nByte + int64(_sqlite3Strlen30(tls, (*(*TExprList_item)(unsafe.Pointer(pToCol + 8 + uintptr(i)*32))).FzEName)+1)
			goto _1
		_1:
			;
			i = i + 1
		}
	}
	pFKey = _sqlite3DbMallocZero(tls, db, uint64(nByte))
	if pFKey == 0 {
		goto fk_end
	}
	(*TFKey)(unsafe.Pointer(pFKey)).FpFrom = p
	(*TFKey)(unsafe.Pointer(pFKey)).FpNextFrom = (*(*struct {
		FaddColOffset int32
		FpFKey        uintptr
		FpDfltList    uintptr
	})(unsafe.Pointer(p + 64))).FpFKey
	z = pFKey + 64 + uintptr(nCol)*16
	(*TFKey)(unsafe.Pointer(pFKey)).FzTo = z
	if int32((*TParse)(unsafe.Pointer(pParse)).FeParseMode) >= 2 {
		_sqlite3RenameTokenMap(tls, pParse, z, unsafe.Pointer(pTo))
	}
	libc.Xmemcpy(tls, z, (*TToken)(unsafe.Pointer(pTo)).Fz, uint64((*TToken)(unsafe.Pointer(pTo)).Fn))
	*(*int8)(unsafe.Pointer(z + uintptr((*TToken)(unsafe.Pointer(pTo)).Fn))) = 0
	_sqlite3Dequote(tls, z)
	z = z + uintptr((*TToken)(unsafe.Pointer(pTo)).Fn+1)
	(*TFKey)(unsafe.Pointer(pFKey)).FnCol = nCol
	if pFromCol == 0 {
		(*(*TsColMap)(unsafe.Pointer(pFKey + 64))).FiFrom = int32((*TTable)(unsafe.Pointer(p)).FnCol) - 1
	} else {
		i = 0
		for {
			if !(i < nCol) {
				break
			}
			j = 0
			for {
				if !(j < int32((*TTable)(unsafe.Pointer(p)).FnCol)) {
					break
				}
				if _sqlite3StrICmp(tls, (*(*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer(p)).FaCol + uintptr(j)*16))).FzCnName, (*(*TExprList_item)(unsafe.Pointer(pFromCol + 8 + uintptr(i)*32))).FzEName) == 0 {
					(*(*TsColMap)(unsafe.Pointer(pFKey + 64 + uintptr(i)*16))).FiFrom = j
					break
				}
				goto _3
			_3:
				;
				j = j + 1
			}
			if j >= int32((*TTable)(unsafe.Pointer(p)).FnCol) {
				_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+15441, libc.VaList(bp+8, (*(*TExprList_item)(unsafe.Pointer(pFromCol + 8 + uintptr(i)*32))).FzEName))
				goto fk_end
			}
			if int32((*TParse)(unsafe.Pointer(pParse)).FeParseMode) >= 2 {
				_sqlite3RenameTokenRemap(tls, pParse, pFKey+64+uintptr(i)*16, (*(*TExprList_item)(unsafe.Pointer(pFromCol + 8 + uintptr(i)*32))).FzEName)
			}
			goto _2
		_2:
			;
			i = i + 1
		}
	}
	if pToCol != 0 {
		i = 0
		for {
			if !(i < nCol) {
				break
			}
			n = _sqlite3Strlen30(tls, (*(*TExprList_item)(unsafe.Pointer(pToCol + 8 + uintptr(i)*32))).FzEName)
			(*(*TsColMap)(unsafe.Pointer(pFKey + 64 + uintptr(i)*16))).FzCol = z
			if int32((*TParse)(unsafe.Pointer(pParse)).FeParseMode) >= 2 {
				_sqlite3RenameTokenRemap(tls, pParse, z, (*(*TExprList_item)(unsafe.Pointer(pToCol + 8 + uintptr(i)*32))).FzEName)
			}
			libc.Xmemcpy(tls, z, (*(*TExprList_item)(unsafe.Pointer(pToCol + 8 + uintptr(i)*32))).FzEName, uint64(n))
			*(*int8)(unsafe.Pointer(z + uintptr(n))) = 0
			z = z + uintptr(n+1)
			goto _4
		_4:
			;
			i = i + 1
		}
	}
	(*TFKey)(unsafe.Pointer(pFKey)).FisDeferred = uint8(0)
	*(*Tu8)(unsafe.Pointer(pFKey + 45)) = uint8(flags & int32(255))
	*(*Tu8)(unsafe.Pointer(pFKey + 45 + 1)) = uint8(flags >> int32(8) & int32(255))
	pNextTo = _sqlite3HashInsert(tls, (*TTable)(unsafe.Pointer(p)).FpSchema+80, (*TFKey)(unsafe.Pointer(pFKey)).FzTo, pFKey)
	if pNextTo == pFKey {
		_sqlite3OomFault(tls, db)
		goto fk_end
	}
	if pNextTo != 0 {
		(*TFKey)(unsafe.Pointer(pFKey)).FpNextTo = pNextTo
		(*TFKey)(unsafe.Pointer(pNextTo)).FpPrevTo = pFKey
	}
	(*(*struct {
		FaddColOffset int32
		FpFKey        uintptr
		FpDfltList    uintptr
	})(unsafe.Pointer(p + 64))).FpFKey = pFKey
	pFKey = uintptr(0)
	goto fk_end
fk_end:
	;
	_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), pFKey)
	_sqlite3ExprListDelete(tls, unsafe.Pointer(db), pFromCol)
	_sqlite3ExprListDelete(tls, unsafe.Pointer(db), pToCol)
}

func _sqlite3Fts5ConfigParse(tls *libc.TLS, pGlobal uintptr, db uintptr, nArg int32, azArg uintptr, ppOut unsafe.Pointer, pzErr uintptr) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var bDummy, bMustBeCol, bOption, bUnindexed, i, rc int32
	var nByte Tsqlite3_int64
	var pRet, z, zOne, zOrig, zTail, zTwo, v1, v2 uintptr
	rc = SQLITE_OK
	bUnindexed = 0
	v1 = Xsqlite3_malloc64(tls, uint64(256))
	pRet = v1
	*(*uintptr)(ppOut) = v1
	if pRet == 0 {
		return int32(SQLITE_NOMEM)
	}
	*(*[256]byte)(unsafe.Pointer(pRet)) = [256]byte{}
	(*TFts5Config)(unsafe.Pointer(pRet)).FpGlobal = pGlobal
	(*TFts5Config)(unsafe.Pointer(pRet)).Fdb = db
	(*TFts5Config)(unsafe.Pointer(pRet)).FiCookie = -int32(1)
	nByte = int64(uint64(nArg) * uint64(9))
	(*TFts5Config)(unsafe.Pointer(pRet)).FazCol = _sqlite3Fts5MallocZero(tls, unsafe.Pointer(&rc), nByte)
	if (*TFts5Config)(unsafe.Pointer(pRet)).FazCol != 0 {
		v1 = (*TFts5Config)(unsafe.Pointer(pRet)).FazCol + uintptr(nArg)*8
	} else {
		v1 = uintptr(0)
	}
	(*TFts5Config)(unsafe.Pointer(pRet)).FabUnindexed = v1
	(*TFts5Config)(unsafe.Pointer(pRet)).FzDb = _sqlite3Fts5Strndup(tls, unsafe.Pointer(&rc), *(*uintptr)(unsafe.Pointer(azArg + 1*8)), -int32(1))
	(*TFts5Config)(unsafe.Pointer(pRet)).FzName = _sqlite3Fts5Strndup(tls, unsafe.Pointer(&rc), *(*uintptr)(unsafe.Pointer(azArg + 2*8)), -int32(1))
	(*TFts5Config)(unsafe.Pointer(pRet)).FbColumnsize = int32(1)
	(*TFts5Config)(unsafe.Pointer(pRet)).FeDetail = FTS5_DETAIL_FULL
	if rc == SQLITE_OK && Xsqlite3_stricmp(tls, (*TFts5Config)(unsafe.Pointer(pRet)).FzName, __ccgo_ts+38259) == 0 {
		*(*uintptr)(unsafe.Pointer(pzErr)) = Xsqlite3_mprintf(tls, __ccgo_ts+38370, libc.VaList(bp+8, (*TFts5Config)(unsafe.Pointer(pRet)).FzName))
		rc = int32(SQLITE_ERROR)
	}
	i = int32(3)
	for {
		if !(rc == SQLITE_OK && i < nArg) {
			break
		}
		zOrig = *(*uintptr)(unsafe.Pointer(azArg + uintptr(i)*8))
		zOne = uintptr(0)
		zTwo = uintptr(0)
		bOption = 0
		bMustBeCol = 0
		z = _fts5ConfigGobbleWord(tls, unsafe.Pointer(&rc), zOrig, unsafe.Pointer(&zOne), unsafe.Pointer(&bMustBeCol))
		z = _fts5ConfigSkipWhitespace(tls, z)
		if z != 0 && int32(*(*int8)(unsafe.Pointer(z))) == 61 {
			bOption = int32(1)
			z = z + 1
			if bMustBeCol != 0 {
				z = uintptr(0)
			}
		}
		z = _fts5ConfigSkipWhitespace(tls, z)
		if z != 0 && *(*int8)(unsafe.Pointer(z)) != 0 {
			z = _fts5ConfigGobbleWord(tls, unsafe.Pointer(&rc), z, unsafe.Pointer(&zTwo), unsafe.Pointer(&bDummy))
			if z != 0 && *(*int8)(unsafe.Pointer(z)) != 0 {
				z = uintptr(0)
			}
		}
		if rc == SQLITE_OK {
			if z == 0 {
				*(*uintptr)(unsafe.Pointer(pzErr)) = Xsqlite3_mprintf(tls, __ccgo_ts+38399, libc.VaList(bp+8, zOrig))
				rc = int32(SQLITE_ERROR)
			} else {
				if bOption != 0 {
					if zOne != 0 {
						v1 = zOne
					} else {
						v1 = __ccgo_ts + 1732
					}
					if zTwo != 0 {
						v2 = zTwo
					} else {
						v2 = __ccgo_ts + 1732
					}
					rc = _fts5ConfigParseSpecial(tls, pRet, v1, v2, pzErr)
				} else {
					rc = _fts5ConfigParseColumn(tls, pRet, zOne, zTwo, pzErr, unsafe.Pointer(&bUnindexed))
					zOne = uintptr(0)
				}
			}
		}
		Xsqlite3_free(tls, zOne)
		Xsqlite3_free(tls, zTwo)
		goto _3
	_3:
		;
		i = i + 1
	}
	if rc == SQLITE_OK && (*TFts5Config)(unsafe.Pointer(pRet)).FbContentlessDelete != 0 && (*TFts5Config)(unsafe.Pointer(pRet)).FeContent != 1 {
		*(*uintptr)(unsafe.Pointer(pzErr)) = Xsqlite3_mprintf(tls, __ccgo_ts+38419, 0)
		rc = int32(SQLITE_ERROR)
	}
	if rc == SQLITE_OK && (*TFts5Config)(unsafe.Pointer(pRet)).FbContentlessDelete != 0 && (*TFts5Config)(unsafe.Pointer(pRet)).FbColumnsize == 0 {
		*(*uintptr)(unsafe.Pointer(pzErr)) = Xsqlite3_mprintf(tls, __ccgo_ts+38469, 0)
		rc = int32(SQLITE_ERROR)
	}
	if rc == SQLITE_OK && (*TFts5Config)(unsafe.Pointer(pRet)).FbContentlessUnindexed != 0 && (*TFts5Config)(unsafe.Pointer(pRet)).FeContent != 1 {
		*(*uintptr)(unsafe.Pointer(pzErr)) = Xsqlite3_mprintf(tls, __ccgo_ts+38524, 0)
		rc = int32(SQLITE_ERROR)
	}
	if rc == SQLITE_OK && (*TFts5Config)(unsafe.Pointer(pRet)).FzContent == 0 {
		zTail = uintptr(0)
		if (*TFts5Config)(unsafe.Pointer(pRet)).FeContent == FTS5_CONTENT_NORMAL {
			zTail = __ccgo_ts + 37882
		} else {
			if bUnindexed != 0 && (*TFts5Config)(unsafe.Pointer(pRet)).FbContentlessUnindexed != 0 {
				(*TFts5Config)(unsafe.Pointer(pRet)).FeContent = int32(FTS5_CONTENT_UNINDEXED)
				zTail = __ccgo_ts + 37882
			} else {
				if (*TFts5Config)(unsafe.Pointer(pRet)).FbColumnsize != 0 {
					zTail = __ccgo_ts + 38577
				}
			}
		}
		if zTail != 0 {
			(*TFts5Config)(unsafe.Pointer(pRet)).FzContent = _sqlite3Fts5Mprintf(tls, unsafe.Pointer(&rc), __ccgo_ts+38585, libc.VaList(bp+8, (*TFts5Config)(unsafe.Pointer(pRet)).FzDb, (*TFts5Config)(unsafe.Pointer(pRet)).FzName, zTail))
		}
	}
	if rc == SQLITE_OK && (*TFts5Config)(unsafe.Pointer(pRet)).FzContentRowid == 0 {
		(*TFts5Config)(unsafe.Pointer(pRet)).FzContentRowid = _sqlite3Fts5Strndup(tls, unsafe.Pointer(&rc), __ccgo_ts+18076, -int32(1))
	}
	if rc == SQLITE_OK {
		rc = _fts5ConfigMakeExprlist(tls, pRet)
	}
	if rc != SQLITE_OK {
		_sqlite3Fts5ConfigFree(tls, pRet)
		*(*uintptr)(ppOut) = uintptr(0)
	}
	return rc
}

func _sqlite3InitCallback__ccgo_gp(tls *libc.TLS, pInit unsafe.Pointer, argc int32, argv uintptr, NotUsed uintptr) (r int32) {
	var db, pIndex, pStmt, pX, zEnd uintptr
	var iDb, rc int32
	var pData unsafe.Pointer
	var saved_iDb Tu8
	pData = pInit
	db = *(*uintptr)(pData)
	iDb = *(*int32)(unsafe.Add(pData, 16))
	_ = NotUsed
	_ = argc
	*(*Tu32)(unsafe.Pointer(db + 44)) |= uint32(DBFLAG_EncodingFixed)
	if argv == 0 {
		return 0
	}
	*(*Tu32)(unsafe.Add(pData, 28)) = *(*Tu32)(unsafe.Add(pData, 28)) + 1
	if (*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed != 0 {
		_corruptSchema(tls, pData, argv, uintptr(0))
		return int32(1)
	}
	if *(*uintptr)(unsafe.Pointer(argv + 3*8)) == 0 {
		_corruptSchema(tls, pData, argv, uintptr(0))
	} else {
		if *(*uintptr)(unsafe.Pointer(argv + 4*8)) != 0 && int32('c') == int32(_sqlite3UpperToLower[uint8(*(*int8)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(argv + 4*8)))))]) && int32('r') == int32(_sqlite3UpperToLower[uint8(*(*int8)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(argv + 4*8)) + 1)))]) {
			saved_iDb = (*Tsqlite3)(unsafe.Pointer(db)).Finit1.FiDb
			(*Tsqlite3)(unsafe.Pointer(db)).Finit1.FiDb = uint8(iDb)
			if _sqlite3GetUInt32(tls, *(*uintptr)(unsafe.Pointer(argv + 3*8)), db+200) == 0 || (*Tsqlite3)(unsafe.Pointer(db)).Finit1.FnewTnum > *(*TPgno)(unsafe.Add(pData, 32)) && *(*TPgno)(unsafe.Add(pData, 32)) > 0 {
				if _sqlite3Config.FbExtraSchemaChecks != 0 {
					_corruptSchema(tls, pData, argv, __ccgo_ts+15853)
				}
			}
			libc.SetBitFieldPtr8Uint32(db+200+8, uint32(0), 0, 0x1)
			(*Tsqlite3)(unsafe.Pointer(db)).Finit1.FazInit = argv
			pStmt = uintptr(0)
			_sqlite3Prepare(tls, db, *(*uintptr)(unsafe.Pointer(argv + 4*8)), -int32(1), uint32(0), uintptr(0), unsafe.Pointer(&pStmt), unsafe.Pointer(&zEnd))
			rc = (*Tsqlite3)(unsafe.Pointer(db)).FerrCode
			(*Tsqlite3)(unsafe.Pointer(db)).Finit1.FiDb = saved_iDb
			if SQLITE_OK != rc {
				if int32(uint32(*(*uint8)(unsafe.Pointer(db + 200 + 8))&0x1>>0)) != 0 {
				} else {
					if rc > *(*int32)(unsafe.Add(pData, 20)) {
						*(*int32)(unsafe.Add(pData, 20)) = rc
					}
					if rc == 7 {
						_sqlite3OomFault(tls, db)
					} else {
						if rc != 9 && rc&255 != 6 {
							_corruptSchema(tls, pData, argv, Xsqlite3_errmsg(tls, db))
						}
					}
				}
			} else {
				if *(*int8)(unsafe.Pointer(zEnd)) != 0 {
					_corruptSchema(tls, pData, argv, uintptr(0))
				}
			}
			(*Tsqlite3)(unsafe.Pointer(db)).Finit1.FazInit = uintptr(unsafe.Pointer(&_sqlite3StdType))
			Xsqlite3_finalize(tls, pStmt)
		} else {
			if *(*uintptr)(unsafe.Pointer(argv + 1*8)) == 0 || *(*uintptr)(unsafe.Pointer(argv + 4*8)) != 0 && int32(*(*int8)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(argv + 4*8))))) != 0 {
				_corruptSchema(tls, pData, argv, uintptr(0))
			} else {
				pIndex = _sqlite3FindIndex(tls, db, *(*uintptr)(unsafe.Pointer(argv + 1*8)), (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb)*32))).FzDbSName)
				if pIndex == 0 {
					_corruptSchema(tls, pData, argv, __ccgo_ts+20203)
				} else {
					if _sqlite3GetUInt32(tls, *(*uintptr)(unsafe.Pointer(argv + 3*8)), pIndex+88) == 0 || (*TIndex)(unsafe.Pointer(pIndex)).Ftnum < 2 || (*TIndex)(unsafe.Pointer(pIndex)).Ftnum > *(*TPgno)(unsafe.Add(pData, 32)) || _sqlite3IndexHasDuplicateRootPage(tls, pIndex) != 0 {
						if _sqlite3Config.FbExtraSchemaChecks != 0 {
							_corruptSchema(tls, pData, argv, __ccgo_ts+15853)
						}
					}
				}
			}
		}
	}
	if *(*uintptr)(unsafe.Pointer(*(*uintptr)(unsafe.Add(pData, 8)))) == 0 {
		pX = (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb)*32))).FpSchema
		if (*TSchema)(unsafe.Pointer(pX)).FtblHash.Fcount+(*TSchema)(unsafe.Pointer(pX)).FidxHash.Fcount+(*TSchema)(unsafe.Pointer(pX)).FtrigHash.Fcount > uint32(*(*int32)(unsafe.Pointer(db + 136 + 13*4))) {
			*(*uintptr)(unsafe.Pointer(*(*uintptr)(unsafe.Add(pData, 8)))) = _sqlite3MPrintf(tls, db, __ccgo_ts+20216, 0)
			*(*int32)(unsafe.Add(pData, 20)) = int32(SQLITE_ERROR)
			return int32(1)
		}
	}
	return 0
}

func _sqlite3Prepare(tls *libc.TLS, db uintptr, zSql uintptr, nBytes int32, prepFlags Tu32, pReprepare uintptr, ppStmt unsafe.Pointer, pzTail unsafe.Pointer) (r int32) {
	bp := tls.Alloc(464)
	defer tls.Free(464)
	var i, mxLen, rc, v1 int32
	var pBt, pT, zDb, zSqlCopy uintptr
	var _ TParse
	rc = SQLITE_OK
	libc.Xmemset(tls, bp+uintptr(8), 0, uint64(168))
	libc.Xmemset(tls, bp+uintptr(288), 0, uint64(152))
	(*(*TParse)(unsafe.Pointer(bp))).FpOuterParse = (*Tsqlite3)(unsafe.Pointer(db)).FpParse
	(*Tsqlite3)(unsafe.Pointer(db)).FpParse = bp
	(*(*TParse)(unsafe.Pointer(bp))).Fdb = db
	if pReprepare != 0 {
		(*(*TParse)(unsafe.Pointer(bp))).FpReprepare = pReprepare
		(*(*TParse)(unsafe.Pointer(bp))).Fexplain = uint8(Xsqlite3_stmt_isexplain(tls, pReprepare))
	} else {
	}
	if (*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed != 0 {
		_sqlite3ErrorMsg(tls, unsafe.Pointer(bp), __ccgo_ts+1702, 0)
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
					_sqlite3ErrorWithMsg(tls, db, rc, __ccgo_ts+20372, libc.VaList(bp+448, zDb))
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
			_sqlite3ErrorWithMsg(tls, db, int32(SQLITE_TOOBIG), __ccgo_ts+20402, 0)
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
			_sqlite3ErrorWithMsg(tls, db, rc, __ccgo_ts+3982, libc.VaList(bp+448, (*(*TParse)(unsafe.Pointer(bp))).FzErrMsg))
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

func _fts5ConfigParseColumn(tls *libc.TLS, p uintptr, zCol uintptr, zArg uintptr, pzErr uintptr, pbUnindexed unsafe.Pointer) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var rc, v1 int32
	var v2 uintptr
	rc = SQLITE_OK
	if 0 == Xsqlite3_stricmp(tls, zCol, __ccgo_ts+38259) || 0 == Xsqlite3_stricmp(tls, zCol, __ccgo_ts+18076) {
		*(*uintptr)(unsafe.Pointer(pzErr)) = Xsqlite3_mprintf(tls, __ccgo_ts+38264, libc.VaList(bp+8, zCol))
		rc = int32(SQLITE_ERROR)
	} else {
		if zArg != 0 {
			if 0 == Xsqlite3_stricmp(tls, zArg, __ccgo_ts+38294) {
				*(*Tu8)(unsafe.Pointer((*TFts5Config)(unsafe.Pointer(p)).FabUnindexed + uintptr((*TFts5Config)(unsafe.Pointer(p)).FnCol))) = uint8(1)
				*(*int32)(pbUnindexed) = int32(1)
			} else {
				*(*uintptr)(unsafe.Pointer(pzErr)) = Xsqlite3_mprintf(tls, __ccgo_ts+38304, libc.VaList(bp+8, zArg))
				rc = int32(SQLITE_ERROR)
			}
		}
	}
	v2 = p + 32
	v1 = *(*int32)(unsafe.Pointer(v2))
	*(*int32)(unsafe.Pointer(v2)) = *(*int32)(unsafe.Pointer(v2)) + 1
	*(*uintptr)(unsafe.Pointer((*TFts5Config)(unsafe.Pointer(p)).FazCol + uintptr(v1)*8)) = zCol
	return rc
}

func _fts5FindRankFunction(tls *libc.TLS, pCsr uintptr) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var i, rc int32
	var nByte Tsqlite3_int64
	var pAux, pConfig, pStmt, pTab, zRank, zRankArgs, zSql uintptr
	pTab = (*TFts5Cursor)(unsafe.Pointer(pCsr)).Fbase.FpVtab
	pConfig = (*TFts5FullTable)(unsafe.Pointer(pTab)).Fp.FpConfig
	rc = SQLITE_OK
	pAux = uintptr(0)
	zRank = (*TFts5Cursor)(unsafe.Pointer(pCsr)).FzRank
	zRankArgs = (*TFts5Cursor)(unsafe.Pointer(pCsr)).FzRankArgs
	if zRankArgs != 0 {
		zSql = _sqlite3Fts5Mprintf(tls, unsafe.Pointer(&rc), __ccgo_ts+40144, libc.VaList(bp+8, zRankArgs))
		if zSql != 0 {
			pStmt = uintptr(0)
			rc = _sqlite3_prepare_v3__ccgo_gp(tls, (*TFts5Config)(unsafe.Pointer(pConfig)).Fdb, zSql, -int32(1), uint32(SQLITE_PREPARE_PERSISTENT), unsafe.Pointer(&pStmt), uintptr(0))
			Xsqlite3_free(tls, zSql)
			if rc == SQLITE_OK {
				if int32(SQLITE_ROW) == Xsqlite3_step(tls, pStmt) {
					(*TFts5Cursor)(unsafe.Pointer(pCsr)).FnRankArg = Xsqlite3_column_count(tls, pStmt)
					nByte = int64(uint64(8) * uint64((*TFts5Cursor)(unsafe.Pointer(pCsr)).FnRankArg))
					(*TFts5Cursor)(unsafe.Pointer(pCsr)).FapRankArg = _sqlite3Fts5MallocZero(tls, unsafe.Pointer(&rc), nByte)
					if rc == SQLITE_OK {
						i = 0
						for {
							if !(i < (*TFts5Cursor)(unsafe.Pointer(pCsr)).FnRankArg) {
								break
							}
							*(*uintptr)(unsafe.Pointer((*TFts5Cursor)(unsafe.Pointer(pCsr)).FapRankArg + uintptr(i)*8)) = Xsqlite3_column_value(tls, pStmt, i)
							goto _1
						_1:
							;
							i = i + 1
						}
					}
					(*TFts5Cursor)(unsafe.Pointer(pCsr)).FpRankArgStmt = pStmt
				} else {
					rc = Xsqlite3_finalize(tls, pStmt)
				}
			}
		}
	}
	if rc == SQLITE_OK {
		pAux = _fts5FindAuxiliary(tls, pTab, zRank)
		if pAux == 0 {
			(*TFts5FullTable)(unsafe.Pointer(pTab)).Fp.Fbase.FzErrMsg = Xsqlite3_mprintf(tls, __ccgo_ts+40154, libc.VaList(bp+8, zRank))
			rc = int32(SQLITE_ERROR)
		}
	}
	(*TFts5Cursor)(unsafe.Pointer(pCsr)).FpRank = pAux
	return rc
}

func _fts5StorageGetStmt(tls *libc.TLS, p uintptr, eStmt int32, ppStmt unsafe.Pointer, pzErrMsg uintptr) (r int32) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var azStmt [12]uintptr
	var f, i, rc int32
	var pC, zBind, zSql, v2 uintptr
	rc = SQLITE_OK
	if *(*uintptr)(unsafe.Pointer(p + 48 + uintptr(eStmt)*8)) == 0 {
		azStmt = [12]uintptr{0: __ccgo_ts + 41054, 1: __ccgo_ts + 41122, 2: __ccgo_ts + 41191, 3: __ccgo_ts + 41191, 4: __ccgo_ts + 41224, 5: __ccgo_ts + 41263, 6: __ccgo_ts + 41303, 7: __ccgo_ts + 41342, 8: __ccgo_ts + 41385, 9: __ccgo_ts + 41424, 10: __ccgo_ts + 41468, 11: __ccgo_ts + 41508}
		pC = (*TFts5Storage)(unsafe.Pointer(p)).FpConfig
		zSql = uintptr(0)
		switch eStmt {
		case int32(FTS5_STMT_SCAN):
			zSql = Xsqlite3_mprintf(tls, azStmt[eStmt], libc.VaList(bp+8, (*TFts5Config)(unsafe.Pointer(pC)).FzContentExprlist, (*TFts5Config)(unsafe.Pointer(pC)).FzContent))
		case FTS5_STMT_SCAN_ASC:
			fallthrough
		case int32(FTS5_STMT_SCAN_DESC):
			zSql = Xsqlite3_mprintf(tls, azStmt[eStmt], libc.VaList(bp+8, (*TFts5Config)(unsafe.Pointer(pC)).FzContentExprlist, (*TFts5Config)(unsafe.Pointer(pC)).FzContent, (*TFts5Config)(unsafe.Pointer(pC)).FzContentRowid, (*TFts5Config)(unsafe.Pointer(pC)).FzContentRowid, (*TFts5Config)(unsafe.Pointer(pC)).FzContentRowid))
		case int32(FTS5_STMT_LOOKUP):
			fallthrough
		case int32(FTS5_STMT_LOOKUP2):
			zSql = Xsqlite3_mprintf(tls, azStmt[eStmt], libc.VaList(bp+8, (*TFts5Config)(unsafe.Pointer(pC)).FzContentExprlist, (*TFts5Config)(unsafe.Pointer(pC)).FzContent, (*TFts5Config)(unsafe.Pointer(pC)).FzContentRowid))
		case int32(FTS5_STMT_INSERT_CONTENT):
			fallthrough
		case int32(FTS5_STMT_REPLACE_CONTENT):
			zBind = uintptr(0)
			i = 0
			for {
				if !(rc == SQLITE_OK && i < (*TFts5Config)(unsafe.Pointer(pC)).FnCol+1) {
					break
				}
				if !(i != 0) || (*TFts5Config)(unsafe.Pointer(pC)).FeContent == FTS5_CONTENT_NORMAL || *(*Tu8)(unsafe.Pointer((*TFts5Config)(unsafe.Pointer(pC)).FabUnindexed + uintptr(i-1))) != 0 {
					if zBind != 0 {
						v2 = __ccgo_ts + 12016
					} else {
						v2 = __ccgo_ts + 1732
					}
					zBind = _sqlite3Fts5Mprintf(tls, unsafe.Pointer(&rc), __ccgo_ts+41531, libc.VaList(bp+8, zBind, v2, i+1))
				}
				goto _1
			_1:
				;
				i = i + 1
			}
			if (*TFts5Config)(unsafe.Pointer(pC)).FbLocale != 0 && (*TFts5Config)(unsafe.Pointer(pC)).FeContent == FTS5_CONTENT_NORMAL {
				i = 0
				for {
					if !(rc == SQLITE_OK && i < (*TFts5Config)(unsafe.Pointer(pC)).FnCol) {
						break
					}
					if int32(*(*Tu8)(unsafe.Pointer((*TFts5Config)(unsafe.Pointer(pC)).FabUnindexed + uintptr(i)))) == 0 {
						zBind = _sqlite3Fts5Mprintf(tls, unsafe.Pointer(&rc), __ccgo_ts+41539, libc.VaList(bp+8, zBind, (*TFts5Config)(unsafe.Pointer(pC)).FnCol+i+2))
					}
					goto _3
				_3:
					;
					i = i + 1
				}
			}
			zSql = _sqlite3Fts5Mprintf(tls, unsafe.Pointer(&rc), azStmt[eStmt], libc.VaList(bp+8, (*TFts5Config)(unsafe.Pointer(pC)).FzDb, (*TFts5Config)(unsafe.Pointer(pC)).FzName, zBind))
			Xsqlite3_free(tls, zBind)
		case int32(FTS5_STMT_REPLACE_DOCSIZE):
			if (*TFts5Config)(unsafe.Pointer(pC)).FbContentlessDelete != 0 {
				v2 = __ccgo_ts + 41546
			} else {
				v2 = __ccgo_ts + 1732
			}
			zSql = Xsqlite3_mprintf(tls, azStmt[eStmt], libc.VaList(bp+8, (*TFts5Config)(unsafe.Pointer(pC)).FzDb, (*TFts5Config)(unsafe.Pointer(pC)).FzName, v2))
		case int32(FTS5_STMT_LOOKUP_DOCSIZE):
			if (*TFts5Config)(unsafe.Pointer(pC)).FbContentlessDelete != 0 {
				v2 = __ccgo_ts + 41549
			} else {
				v2 = __ccgo_ts + 1732
			}
			zSql = Xsqlite3_mprintf(tls, azStmt[eStmt], libc.VaList(bp+8, v2, (*TFts5Config)(unsafe.Pointer(pC)).FzDb, (*TFts5Config)(unsafe.Pointer(pC)).FzName))
		default:
			zSql = Xsqlite3_mprintf(tls, azStmt[eStmt], libc.VaList(bp+8, (*TFts5Config)(unsafe.Pointer(pC)).FzDb, (*TFts5Config)(unsafe.Pointer(pC)).FzName))
			break
		}
		if zSql == 0 {
			rc = int32(SQLITE_NOMEM)
		} else {
			f = int32(SQLITE_PREPARE_PERSISTENT)
			if eStmt > 3 {
				f = f | 4
			}
			(*TFts5Config)(unsafe.Pointer((*TFts5Storage)(unsafe.Pointer(p)).FpConfig)).FbLock = (*TFts5Config)(unsafe.Pointer((*TFts5Storage)(unsafe.Pointer(p)).FpConfig)).FbLock + 1
			rc = _sqlite3_prepare_v3__ccgo_gp(tls, (*TFts5Config)(unsafe.Pointer(pC)).Fdb, zSql, -int32(1), uint32(f), unsafe.Pointer(p+48+uintptr(eStmt)*8), uintptr(0))
			(*TFts5Config)(unsafe.Pointer((*TFts5Storage)(unsafe.Pointer(p)).FpConfig)).FbLock = (*TFts5Config)(unsafe.Pointer((*TFts5Storage)(unsafe.Pointer(p)).FpConfig)).FbLock - 1
			Xsqlite3_free(tls, zSql)
			if rc != SQLITE_OK && pzErrMsg != 0 {
				*(*uintptr)(unsafe.Pointer(pzErrMsg)) = Xsqlite3_mprintf(tls, __ccgo_ts+3982, libc.VaList(bp+8, Xsqlite3_errmsg(tls, (*TFts5Config)(unsafe.Pointer(pC)).Fdb)))
			}
			if rc == 1 && eStmt > 3 && eStmt < 11 {
				rc = int32(SQLITE_CORRUPT)
			}
		}
	}
	*(*uintptr)(ppStmt) = *(*uintptr)(unsafe.Pointer(p + 48 + uintptr(eStmt)*8))
	Xsqlite3_reset(tls, *(*uintptr)(ppStmt))
	return rc
}

func _fts5VocabInitVtab(tls *libc.TLS, db uintptr, pAux uintptr, argc int32, argv uintptr, ppVTab uintptr, pzErr uintptr) (r int32) {
	var azSchema [3]uintptr
	var bDb, eType, rc int32
	var nByte, nDb, nTab Ti64
	var pRet, zDb, zTab, zType, v1, v2, v3 uintptr
	azSchema = [3]uintptr{0: __ccgo_ts + 42561, 1: __ccgo_ts + 42601, 2: __ccgo_ts + 42636}
	pRet = uintptr(0)
	rc = SQLITE_OK
	bDb = libc.BoolInt32(argc == 6 && libc.Xstrlen(tls, *(*uintptr)(unsafe.Pointer(argv + 1*8))) == 4 && libc.Xmemcmp(tls, __ccgo_ts+25430, *(*uintptr)(unsafe.Pointer(argv + 1*8)), uint64(4)) == 0)
	if argc != 5 && bDb == 0 {
		*(*uintptr)(unsafe.Pointer(pzErr)) = Xsqlite3_mprintf(tls, __ccgo_ts+42679, 0)
		rc = int32(SQLITE_ERROR)
	} else {
		if bDb != 0 {
			v1 = *(*uintptr)(unsafe.Pointer(argv + 3*8))
		} else {
			v1 = *(*uintptr)(unsafe.Pointer(argv + 1*8))
		}
		zDb = v1
		if bDb != 0 {
			v2 = *(*uintptr)(unsafe.Pointer(argv + 4*8))
		} else {
			v2 = *(*uintptr)(unsafe.Pointer(argv + 3*8))
		}
		zTab = v2
		if bDb != 0 {
			v3 = *(*uintptr)(unsafe.Pointer(argv + 5*8))
		} else {
			v3 = *(*uintptr)(unsafe.Pointer(argv + 4*8))
		}
		zType = v3
		nDb = int64(libc.Xstrlen(tls, zDb) + 1)
		nTab = int64(libc.Xstrlen(tls, zTab) + 1)
		eType = 0
		rc = _fts5VocabTableType(tls, zType, pzErr, unsafe.Pointer(&eType))
		if rc == SQLITE_OK {
			rc = Xsqlite3_declare_vtab(tls, db, azSchema[eType])
		}
		nByte = int64(uint64(64) + uint64(nDb) + uint64(nTab))
		pRet = _sqlite3Fts5MallocZero(tls, unsafe.Pointer(&rc), nByte)
		if pRet != 0 {
			(*TFts5VocabTable)(unsafe.Pointer(pRet)).FpGlobal = pAux
			(*TFts5VocabTable)(unsafe.Pointer(pRet)).FeType = eType
			(*TFts5VocabTable)(unsafe.Pointer(pRet)).Fdb = db
			(*TFts5VocabTable)(unsafe.Pointer(pRet)).FzFts5Tbl = pRet + 1*64
			(*TFts5VocabTable)(unsafe.Pointer(pRet)).FzFts5Db = (*TFts5VocabTable)(unsafe.Pointer(pRet)).FzFts5Tbl + uintptr(nTab)
			libc.Xmemcpy(tls, (*TFts5VocabTable)(unsafe.Pointer(pRet)).FzFts5Tbl, zTab, uint64(nTab))
			libc.Xmemcpy(tls, (*TFts5VocabTable)(unsafe.Pointer(pRet)).FzFts5Db, zDb, uint64(nDb))
			_sqlite3Fts5Dequote(tls, (*TFts5VocabTable)(unsafe.Pointer(pRet)).FzFts5Tbl)
			_sqlite3Fts5Dequote(tls, (*TFts5VocabTable)(unsafe.Pointer(pRet)).FzFts5Db)
		}
	}
	*(*uintptr)(unsafe.Pointer(ppVTab)) = pRet
	return rc
}

func _sqlite3Fts5ParseNode(tls *libc.TLS, pParse unsafe.Pointer, eType int32, pLeft uintptr, pRight uintptr, pNear uintptr) (r uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var iPhrase, nChild int32
	var nByte Tsqlite3_int64
	var pPhrase, pRet, v2 uintptr
	pRet = uintptr(0)
	if *(*int32)(unsafe.Add(pParse, 16)) == SQLITE_OK {
		nChild = 0
		if eType == 9 && pNear == 0 {
			return uintptr(0)
		}
		if eType != 9 && pLeft == 0 {
			return pRight
		}
		if eType != 9 && pRight == 0 {
			return pLeft
		}
		if eType == 9 && *(*int32)(unsafe.Add(pParse, 40)) != 0 && (*TFts5ExprPhrase)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pNear + 24)))).FnTerm > 1 {
			pRet = _fts5ParsePhraseToAnd(tls, pParse, pNear)
		} else {
			if eType == 3 {
				nChild = int32(2)
			} else {
				if eType == 2 || eType == 1 {
					nChild = int32(2)
					if (*TFts5ExprNode)(unsafe.Pointer(pLeft)).FeType == eType {
						nChild = nChild + ((*TFts5ExprNode)(unsafe.Pointer(pLeft)).FnChild - 1)
					}
					if (*TFts5ExprNode)(unsafe.Pointer(pRight)).FeType == eType {
						nChild = nChild + ((*TFts5ExprNode)(unsafe.Pointer(pRight)).FnChild - 1)
					}
				}
			}
			nByte = int64(uint64(48) + uint64(nChild)*uint64(8))
			pRet = _sqlite3Fts5MallocZero(tls, unsafe.Add(pParse, 16), nByte)
			if pRet != 0 {
				(*TFts5ExprNode)(unsafe.Pointer(pRet)).FeType = eType
				(*TFts5ExprNode)(unsafe.Pointer(pRet)).FpNear = pNear
				_fts5ExprAssignXNext(tls, pRet)
				if eType == 9 {
					iPhrase = 0
					for {
						if !(iPhrase < (*TFts5ExprNearset)(unsafe.Pointer(pNear)).FnPhrase) {
							break
						}
						(*TFts5ExprPhrase)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pNear + 24 + uintptr(iPhrase)*8)))).FpNode = pRet
						if (*TFts5ExprPhrase)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pNear + 24 + uintptr(iPhrase)*8)))).FnTerm == 0 {
							(*TFts5ExprNode)(unsafe.Pointer(pRet)).FxNext = uintptr(0)
							(*TFts5ExprNode)(unsafe.Pointer(pRet)).FeType = FTS5_EOF
						}
						goto _1
					_1:
						;
						iPhrase = iPhrase + 1
					}
					if (*TFts5Config)(unsafe.Pointer(*(*uintptr)(pParse))).FeDetail != FTS5_DETAIL_FULL {
						pPhrase = *(*uintptr)(unsafe.Pointer(pNear + 24))
						if (*TFts5ExprNearset)(unsafe.Pointer(pNear)).FnPhrase != 1 || (*TFts5ExprPhrase)(unsafe.Pointer(pPhrase)).FnTerm > 1 || (*TFts5ExprPhrase)(unsafe.Pointer(pPhrase)).FnTerm > 0 && (*(*TFts5ExprTerm)(unsafe.Pointer(pPhrase + 32))).FbFirst != 0 {
							if (*TFts5ExprNearset)(unsafe.Pointer(pNear)).FnPhrase == 1 {
								v2 = __ccgo_ts + 38983
							} else {
								v2 = __ccgo_ts + 38896
							}
							_sqlite3Fts5ParseError(tls, pParse, __ccgo_ts+38990, libc.VaList(bp+8, v2))
							_sqlite3Fts5ParseNodeFree(tls, pRet)
							pRet = uintptr(0)
							pNear = uintptr(0)
						}
					}
				} else {
					_fts5ExprAddChildren(tls, pRet, pLeft)
					_fts5ExprAddChildren(tls, pRet, pRight)
					v2 = uintptr(0)
					pRight = v2
					pLeft = v2
					if (*TFts5ExprNode)(unsafe.Pointer(pRet)).FiHeight > 256 {
						_sqlite3Fts5ParseError(tls, pParse, __ccgo_ts+39040, libc.VaList(bp+8, int32(SQLITE_FTS5_MAX_EXPR_DEPTH)))
						_sqlite3Fts5ParseNodeFree(tls, pRet)
						pRet = uintptr(0)
					}
				}
			}
		}
	}
	if pRet == 0 {
		_sqlite3Fts5ParseNodeFree(tls, pLeft)
		_sqlite3Fts5ParseNodeFree(tls, pRight)
		_sqlite3Fts5ParseNearsetFree(tls, pNear)
	}
	return pRet
}

func _sqlite3Fts5StorageIntegrity(tls *libc.TLS, p uintptr, iArg int32) (r int32) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var aColSize, aTotalSize, pConfig, pLoc, pScan, pText, pVal uintptr
	var bUseCksum, i, i1, iCol, nLoc, nText, rc, rc2 int32
	var nRow, nRow1 Ti64
	var _ TFts5IntegrityCtx
	pConfig = (*TFts5Storage)(unsafe.Pointer(p)).FpConfig
	rc = SQLITE_OK
	*(*[40]byte)(unsafe.Pointer(bp)) = [40]byte{}
	(*(*TFts5IntegrityCtx)(unsafe.Pointer(bp))).FpConfig = (*TFts5Storage)(unsafe.Pointer(p)).FpConfig
	aTotalSize = Xsqlite3_malloc64(tls, uint64(uint64((*TFts5Config)(unsafe.Pointer(pConfig)).FnCol)*uint64(12)))
	if !(aTotalSize != 0) {
		return int32(SQLITE_NOMEM)
	}
	aColSize = aTotalSize + uintptr((*TFts5Config)(unsafe.Pointer(pConfig)).FnCol)*8
	libc.Xmemset(tls, aTotalSize, 0, uint64(8)*uint64((*TFts5Config)(unsafe.Pointer(pConfig)).FnCol))
	bUseCksum = libc.BoolInt32((*TFts5Config)(unsafe.Pointer(pConfig)).FeContent == FTS5_CONTENT_NORMAL || (*TFts5Config)(unsafe.Pointer(pConfig)).FeContent == 2 && iArg != 0)
	if bUseCksum != 0 {
		rc = _fts5StorageGetStmt(tls, p, int32(FTS5_STMT_SCAN), unsafe.Pointer(&pScan), uintptr(0))
		if rc == SQLITE_OK {
			for int32(SQLITE_ROW) == Xsqlite3_step(tls, pScan) {
				(*(*TFts5IntegrityCtx)(unsafe.Pointer(bp))).FiRowid = Xsqlite3_column_int64(tls, pScan, 0)
				(*(*TFts5IntegrityCtx)(unsafe.Pointer(bp))).FszCol = 0
				if (*TFts5Config)(unsafe.Pointer(pConfig)).FbColumnsize != 0 {
					rc = _sqlite3Fts5StorageDocsize(tls, p, (*(*TFts5IntegrityCtx)(unsafe.Pointer(bp))).FiRowid, aColSize)
				}
				if rc == SQLITE_OK && (*TFts5Config)(unsafe.Pointer(pConfig)).FeDetail == 1 {
					rc = _sqlite3Fts5TermsetNew(tls, unsafe.Pointer(bp+24))
				}
				i = 0
				for {
					if !(rc == SQLITE_OK && i < (*TFts5Config)(unsafe.Pointer(pConfig)).FnCol) {
						break
					}
					if int32(*(*Tu8)(unsafe.Pointer((*TFts5Config)(unsafe.Pointer(pConfig)).FabUnindexed + uintptr(i)))) == 0 {
						pText = uintptr(0)
						nText = 0
						pLoc = uintptr(0)
						nLoc = 0
						pVal = Xsqlite3_column_value(tls, pScan, i+1)
						if (*TFts5Config)(unsafe.Pointer(pConfig)).FeContent == 2 && _sqlite3Fts5IsLocaleValue(tls, pConfig, pVal) != 0 {
							rc = _sqlite3Fts5DecodeLocaleValue(tls, pVal, unsafe.Pointer(&pText), unsafe.Pointer(&nText), unsafe.Pointer(&pLoc), unsafe.Pointer(&nLoc))
						} else {
							if (*TFts5Config)(unsafe.Pointer(pConfig)).FeContent == FTS5_CONTENT_NORMAL && (*TFts5Config)(unsafe.Pointer(pConfig)).FbLocale != 0 {
								iCol = i + 1 + (*TFts5Config)(unsafe.Pointer(pConfig)).FnCol
								pLoc = Xsqlite3_column_text(tls, pScan, iCol)
								nLoc = Xsqlite3_column_bytes(tls, pScan, iCol)
							}
							pText = Xsqlite3_value_text(tls, pVal)
							nText = Xsqlite3_value_bytes(tls, pVal)
						}
						(*(*TFts5IntegrityCtx)(unsafe.Pointer(bp))).FiCol = i
						(*(*TFts5IntegrityCtx)(unsafe.Pointer(bp))).FszCol = 0
						if rc == SQLITE_OK && (*TFts5Config)(unsafe.Pointer(pConfig)).FeDetail == 2 {
							rc = _sqlite3Fts5TermsetNew(tls, unsafe.Pointer(bp+24))
						}
						if rc == SQLITE_OK {
							_sqlite3Fts5SetLocale(tls, pConfig, pLoc, nLoc)
							rc = _sqlite3Fts5Tokenize(tls, pConfig, int32(FTS5_TOKENIZE_DOCUMENT), pText, nText, bp, __ccgo_fp(_fts5StorageIntegrityCallback))
							_sqlite3Fts5ClearLocale(tls, pConfig)
						}
						if rc == SQLITE_OK && (*TFts5Config)(unsafe.Pointer(pConfig)).FbColumnsize != 0 && (*(*TFts5IntegrityCtx)(unsafe.Pointer(bp))).FszCol != *(*int32)(unsafe.Pointer(aColSize + uintptr(i)*4)) {
							rc = int32(267)
						}
						*(*Ti64)(unsafe.Pointer(aTotalSize + uintptr(i)*8)) += int64((*(*TFts5IntegrityCtx)(unsafe.Pointer(bp))).FszCol)
						if (*TFts5Config)(unsafe.Pointer(pConfig)).FeDetail == 2 {
							_sqlite3Fts5TermsetFree(tls, (*(*TFts5IntegrityCtx)(unsafe.Pointer(bp))).FpTermset)
							(*(*TFts5IntegrityCtx)(unsafe.Pointer(bp))).FpTermset = uintptr(0)
						}
					}
					goto _1
				_1:
					;
					i = i + 1
				}
				_sqlite3Fts5TermsetFree(tls, (*(*TFts5IntegrityCtx)(unsafe.Pointer(bp))).FpTermset)
				(*(*TFts5IntegrityCtx)(unsafe.Pointer(bp))).FpTermset = uintptr(0)
				if rc != SQLITE_OK {
					break
				}
			}
			rc2 = Xsqlite3_reset(tls, pScan)
			if rc == SQLITE_OK {
				rc = rc2
			}
		}
		if rc == SQLITE_OK {
			rc = _fts5StorageLoadTotals(tls, p, 0)
			i1 = 0
			for {
				if !(rc == SQLITE_OK && i1 < (*TFts5Config)(unsafe.Pointer(pConfig)).FnCol) {
					break
				}
				if *(*Ti64)(unsafe.Pointer((*TFts5Storage)(unsafe.Pointer(p)).FaTotalSize + uintptr(i1)*8)) != *(*Ti64)(unsafe.Pointer(aTotalSize + uintptr(i1)*8)) {
					rc = int32(267)
				}
				goto _2
			_2:
				;
				i1 = i1 + 1
			}
		}
		if rc == SQLITE_OK && (*TFts5Config)(unsafe.Pointer(pConfig)).FeContent == FTS5_CONTENT_NORMAL {
			nRow = 0
			rc = _fts5StorageCount(tls, p, __ccgo_ts+37882, unsafe.Pointer(&nRow))
			if rc == SQLITE_OK && nRow != (*TFts5Storage)(unsafe.Pointer(p)).FnTotalRow {
				rc = int32(267)
			}
		}
		if rc == SQLITE_OK && (*TFts5Config)(unsafe.Pointer(pConfig)).FbColumnsize != 0 {
			nRow1 = 0
			rc = _fts5StorageCount(tls, p, __ccgo_ts+38577, unsafe.Pointer(&nRow1))
			if rc == SQLITE_OK && nRow1 != (*TFts5Storage)(unsafe.Pointer(p)).FnTotalRow {
				rc = int32(267)
			}
		}
	}
	if rc == SQLITE_OK {
		rc = _sqlite3Fts5IndexIntegrityCheck(tls, (*TFts5Storage)(unsafe.Pointer(p)).FpIndex, (*(*TFts5IntegrityCtx)(unsafe.Pointer(bp))).Fcksum, bUseCksum)
	}
	Xsqlite3_free(tls, aTotalSize)
	return rc
}

func _sqlite3MemRealloc(tls *libc.TLS, pPrior uintptr, nByte int32) (r uintptr) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var p uintptr
	p = pPrior
	p -= 8
	p = libc.Xrealloc(tls, p, uint64(nByte+int32(8)))
	if p != 0 {
		*(*Tsqlite3_int64)(unsafe.Pointer(p)) = int64(nByte)
		p += 8
	} else {
		Xsqlite3_log(tls, int32(SQLITE_NOMEM), __ccgo_ts+1666, libc.VaList(bp+8, _sqlite3MemSize(tls, pPrior), nByte))
	}
	return p
}

func _sqlite3ThreadCreate(tls *libc.TLS, ppThread uintptr, __ccgo_fp_xTask uintptr, pIn uintptr) (r int32) {
	var p uintptr
	var rc int32
	*(*uintptr)(unsafe.Pointer(ppThread)) = uintptr(0)
	p = _sqlite3Malloc(tls, uint64(40))
	if p == 0 {
		return int32(SQLITE_NOMEM)
	}
	*(*[40]byte)(unsafe.Pointer(p)) = [40]byte{}
	(*TSQLiteThread)(unsafe.Pointer(p)).FxTask = __ccgo_fp_xTask
	(*TSQLiteThread)(unsafe.Pointer(p)).FpIn = pIn
	if _sqlite3FaultSim(tls, int32(200)) != 0 {
		rc = int32(1)
	} else {
		rc = libc.Xpthread_create(tls, p, uintptr(0), __ccgo_fp_xTask, pIn)
	}
	if rc != 0 {
		(*TSQLiteThread)(unsafe.Pointer(p)).Fdone = int32(1)
		(*TSQLiteThread)(unsafe.Pointer(p)).FpOut = (*(*func(*libc.TLS, uintptr) uintptr)(unsafe.Pointer(&struct{ uintptr }{__ccgo_fp_xTask})))(tls, pIn)
	}
	*(*uintptr)(unsafe.Pointer(ppThread)) = p
	return SQLITE_OK
}

func _vdbeSorterJoinThread(tls *libc.TLS, pTask uintptr) (r int32) {
	var rc int32
	var _ uintptr
	rc = SQLITE_OK
	if (*TSortSubtask)(unsafe.Pointer(pTask)).FpThread != 0 {
		bp := tls.Alloc(16)
		defer tls.Free(16)
		*(*uintptr)(unsafe.Pointer(bp)) = uintptr(1)
		_sqlite3ThreadJoin(tls, (*TSortSubtask)(unsafe.Pointer(pTask)).FpThread, bp)
		rc = int32(int64(*(*uintptr)(unsafe.Pointer(bp))))
		(*TSortSubtask)(unsafe.Pointer(pTask)).FbDone = 0
		(*TSortSubtask)(unsafe.Pointer(pTask)).FpThread = uintptr(0)
	}
	return rc
}

func _vdbeSorterListToPMA(tls *libc.TLS, pTask uintptr, pList uintptr) (r int32) {
	bp := tls.Alloc(64)
	defer tls.Free(64)
	var db, p, pNext uintptr
	var rc int32
	var _ TPmaWriter
	db = (*TVdbeSorter)(unsafe.Pointer((*TSortSubtask)(unsafe.Pointer(pTask)).FpSorter)).Fdb
	rc = SQLITE_OK
	*(*[56]byte)(unsafe.Pointer(bp)) = [56]byte{}
	if (*TSortSubtask)(unsafe.Pointer(pTask)).Ffile.FpFd == 0 {
		rc = _vdbeSorterOpenTempFile(tls, db, 0, pTask+64)
	}
	if rc == SQLITE_OK {
		_vdbeSorterExtendFile(tls, db, (*TSortSubtask)(unsafe.Pointer(pTask)).Ffile.FpFd, (*TSortSubtask)(unsafe.Pointer(pTask)).Ffile.FiEof+(*TSorterList)(unsafe.Pointer(pList)).FszPMA+9)
	}
	if rc == SQLITE_OK {
		rc = _vdbeSorterSort(tls, pTask, pList)
	}
	if rc == SQLITE_OK {
		pNext = uintptr(0)
		_vdbePmaWriterInit(tls, (*TSortSubtask)(unsafe.Pointer(pTask)).Ffile.FpFd, bp, (*TVdbeSorter)(unsafe.Pointer((*TSortSubtask)(unsafe.Pointer(pTask)).FpSorter)).Fpgsz, (*TSortSubtask)(unsafe.Pointer(pTask)).Ffile.FiEof)
		(*TSortSubtask)(unsafe.Pointer(pTask)).FnPMA = (*TSortSubtask)(unsafe.Pointer(pTask)).FnPMA + 1
		_vdbePmaWriteVarint(tls, bp, uint64((*TSorterList)(unsafe.Pointer(pList)).FszPMA))
		p = (*TSorterList)(unsafe.Pointer(pList)).FpList
		for {
			if !(p != 0) {
				break
			}
			pNext = *(*uintptr)(unsafe.Pointer(p + 8))
			_vdbePmaWriteVarint(tls, bp, uint64((*TSorterRecord)(unsafe.Pointer(p)).FnVal))
			_vdbePmaWriteBlob(tls, bp, p+uintptr(16), (*TSorterRecord)(unsafe.Pointer(p)).FnVal)
			if (*TSorterList)(unsafe.Pointer(pList)).FaMemory == 0 {
				Xsqlite3_free(tls, p)
			}
			goto _1
		_1:
			;
			p = pNext
		}
		(*TSorterList)(unsafe.Pointer(pList)).FpList = p
		rc = _vdbePmaWriterFinish(tls, bp, pTask+64+8, pTask+96)
	}
	return rc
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
}

type TSQLiteThread = struct {
	Ftid   Tpthread_t
	Fdone  int32
	FpOut  uintptr
	FxTask uintptr
	FpIn   uintptr
}

func _fts5ExtractExprText(tls *libc.TLS, pConfig uintptr, pVal uintptr, pzText unsafe.Pointer, pbFreeAndReset unsafe.Pointer) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var nLoc, nText, rc int32
	var pLoc, pText uintptr
	rc = SQLITE_OK
	if _sqlite3Fts5IsLocaleValue(tls, pConfig, pVal) != 0 {
		pText = uintptr(0)
		nText = 0
		pLoc = uintptr(0)
		nLoc = 0
		rc = _sqlite3Fts5DecodeLocaleValue(tls, pVal, unsafe.Pointer(&pText), unsafe.Pointer(&nText), unsafe.Pointer(&pLoc), unsafe.Pointer(&nLoc))
		*(*uintptr)(pzText) = _sqlite3Fts5Mprintf(tls, unsafe.Pointer(&rc), __ccgo_ts+12164, libc.VaList(bp+8, nText, pText))
		if rc == SQLITE_OK {
			_sqlite3Fts5SetLocale(tls, pConfig, pLoc, nLoc)
		}
		*(*int32)(pbFreeAndReset) = int32(1)
	} else {
		*(*uintptr)(pzText) = Xsqlite3_value_text(tls, pVal)
		*(*int32)(pbFreeAndReset) = 0
	}
	return rc
}

func _fts5StorageCount(tls *libc.TLS, p uintptr, zSuffix uintptr, pnRow unsafe.Pointer) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var pCnt, pConfig, zSql uintptr
	var rc int32
	pConfig = (*TFts5Storage)(unsafe.Pointer(p)).FpConfig
	zSql = Xsqlite3_mprintf(tls, __ccgo_ts+42093, libc.VaList(bp+8, (*TFts5Config)(unsafe.Pointer(pConfig)).FzDb, (*TFts5Config)(unsafe.Pointer(pConfig)).FzName, zSuffix))
	if zSql == 0 {
		rc = int32(SQLITE_NOMEM)
	} else {
		pCnt = uintptr(0)
		rc = _sqlite3_prepare_v2__ccgo_gp(tls, (*TFts5Config)(unsafe.Pointer(pConfig)).Fdb, zSql, -int32(1), unsafe.Pointer(&pCnt), nil)
		if rc == SQLITE_OK {
			if int32(SQLITE_ROW) == Xsqlite3_step(tls, pCnt) {
				*(*Ti64)(pnRow) = Xsqlite3_column_int64(tls, pCnt, 0)
			}
			rc = Xsqlite3_finalize(tls, pCnt)
		}
	}
	Xsqlite3_free(tls, zSql)
	return rc
}

func _fts5VocabTableType(tls *libc.TLS, zType uintptr, pzErr uintptr, peType unsafe.Pointer) (r int32) {
	var rc int32
	var zCopy uintptr
	rc = SQLITE_OK
	zCopy = _sqlite3Fts5Strndup(tls, unsafe.Pointer(&rc), zType, -int32(1))
	if rc == SQLITE_OK {
		bp := tls.Alloc(16)
		defer tls.Free(16)
		_sqlite3Fts5Dequote(tls, zCopy)
		if Xsqlite3_stricmp(tls, zCopy, __ccgo_ts+42510) == 0 {
			*(*int32)(peType) = FTS5_VOCAB_COL
		} else {
			if Xsqlite3_stricmp(tls, zCopy, __ccgo_ts+42514) == 0 {
				*(*int32)(peType) = int32(FTS5_VOCAB_ROW)
			} else {
				if Xsqlite3_stricmp(tls, zCopy, __ccgo_ts+42518) == 0 {
					*(*int32)(peType) = int32(FTS5_VOCAB_INSTANCE)
				} else {
					*(*uintptr)(unsafe.Pointer(pzErr)) = Xsqlite3_mprintf(tls, __ccgo_ts+42527, libc.VaList(bp+8, zCopy))
					rc = int32(SQLITE_ERROR)
				}
			}
		}
		Xsqlite3_free(tls, zCopy)
	}
	return rc
}

func _ntileStepFunc(tls *libc.TLS, pCtx uintptr, nArg int32, apArg uintptr) {
	var p uintptr
	_ = nArg
	p = Xsqlite3_aggregate_context(tls, pCtx, int32(24))
	if p != 0 {
		if (*TNtileCtx)(unsafe.Pointer(p)).FnTotal == 0 {
			(*TNtileCtx)(unsafe.Pointer(p)).FnParam = Xsqlite3_value_int64(tls, *(*uintptr)(unsafe.Pointer(apArg)))
			if (*TNtileCtx)(unsafe.Pointer(p)).FnParam <= 0 {
				Xsqlite3_result_error(tls, pCtx, __ccgo_ts+24401, -int32(1))
			}
		}
		(*TNtileCtx)(unsafe.Pointer(p)).FnTotal = (*TNtileCtx)(unsafe.Pointer(p)).FnTotal + 1
	}
}

func _sqlite3CorruptError(tls *libc.TLS, lineno int32) (r int32) {
	return _sqlite3ReportError(tls, int32(SQLITE_CORRUPT), lineno, __ccgo_ts+26462)
}

func _sqlite3Fts5ParseSetColset(tls *libc.TLS, pParse unsafe.Pointer, pExpr uintptr, pColset uintptr) {
	var pFree uintptr
	pFree = pColset
	if (*TFts5Config)(unsafe.Pointer(*(*uintptr)(pParse))).FeDetail == 1 {
		_sqlite3Fts5ParseError(tls, pParse, __ccgo_ts+38930, 0)
	} else {
		_fts5ParseSetColset(tls, pParse, pExpr, pColset, unsafe.Pointer(&pFree))
	}
	Xsqlite3_free(tls, pFree)
}

func _sqlite3MisuseError(tls *libc.TLS, lineno int32) (r int32) {
	return _sqlite3ReportError(tls, int32(SQLITE_MISUSE), lineno, __ccgo_ts+26482)
}

func _sqlite3PagerCheckpoint(tls *libc.TLS, pPager uintptr, db uintptr, eMode int32, pnLog uintptr, pnCkpt uintptr) (r int32) {
	var rc int32
	var v1 uintptr
	rc = SQLITE_OK
	if (*TPager)(unsafe.Pointer(pPager)).FpWal == 0 && int32((*TPager)(unsafe.Pointer(pPager)).FjournalMode) == 5 {
		_sqlite3_exec__ccgo_gp(tls, db, __ccgo_ts+4300, uintptr(0), uintptr(0), nil)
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

func _sqlite3ThreadJoin(tls *libc.TLS, p uintptr, ppOut uintptr) (r int32) {
	var rc, v1 int32
	if p == 0 {
		return int32(SQLITE_NOMEM)
	}
	if (*TSQLiteThread)(unsafe.Pointer(p)).Fdone != 0 {
		*(*uintptr)(unsafe.Pointer(ppOut)) = (*TSQLiteThread)(unsafe.Pointer(p)).FpOut
		rc = SQLITE_OK
	} else {
		if libc.Xpthread_join(tls, (*TSQLiteThread)(unsafe.Pointer(p)).Ftid, ppOut) != 0 {
			v1 = int32(SQLITE_ERROR)
		} else {
			v1 = SQLITE_OK
		}
		rc = v1
	}
	Xsqlite3_free(tls, p)
	return rc
}

func _pager_unlock(tls *libc.TLS, pPager uintptr) {
	var iDc, rc, v1 int32
	_sqlite3BitvecDestroy(tls, (*TPager)(unsafe.Pointer(pPager)).FpInJournal)
	(*TPager)(unsafe.Pointer(pPager)).FpInJournal = uintptr(0)
	_releaseAllSavepoints(tls, pPager)
	if (*TPager)(unsafe.Pointer(pPager)).FpWal != 0 {
		if int32((*TPager)(unsafe.Pointer(pPager)).FeState) == 6 {
			_sqlite3WalEndWriteTransaction(tls, (*TPager)(unsafe.Pointer(pPager)).FpWal)
		}
		_sqlite3WalEndReadTransaction(tls, (*TPager)(unsafe.Pointer(pPager)).FpWal)
		(*TPager)(unsafe.Pointer(pPager)).FeState = uint8(PAGER_OPEN)
	} else {
		if !((*TPager)(unsafe.Pointer(pPager)).FexclusiveMode != 0) {
			if (*Tsqlite3_file)(unsafe.Pointer((*TPager)(unsafe.Pointer(pPager)).Ffd)).FpMethods != 0 {
				v1 = _sqlite3OsDeviceCharacteristics(tls, (*TPager)(unsafe.Pointer(pPager)).Ffd)
			} else {
				v1 = 0
			}
			iDc = v1
			if 0 == iDc&2048 || int32(1) != int32((*TPager)(unsafe.Pointer(pPager)).FjournalMode)&5 {
				_sqlite3OsClose(tls, (*TPager)(unsafe.Pointer(pPager)).Fjfd)
			}
			rc = _pagerUnlockDb(tls, pPager, NO_LOCK)
			if rc != SQLITE_OK && int32((*TPager)(unsafe.Pointer(pPager)).FeState) == 6 {
				(*TPager)(unsafe.Pointer(pPager)).FeLock = uint8(5)
			}
			(*TPager)(unsafe.Pointer(pPager)).FeState = uint8(PAGER_OPEN)
		}
	}
	if (*TPager)(unsafe.Pointer(pPager)).FerrCode != 0 {
		if int32((*TPager)(unsafe.Pointer(pPager)).FtempFile) == 0 {
			_pager_reset(tls, pPager)
			(*TPager)(unsafe.Pointer(pPager)).FchangeCountDone = uint8(0)
			(*TPager)(unsafe.Pointer(pPager)).FeState = uint8(PAGER_OPEN)
		} else {
			if (*Tsqlite3_file)(unsafe.Pointer((*TPager)(unsafe.Pointer(pPager)).Fjfd)).FpMethods != 0 {
				v1 = PAGER_OPEN
			} else {
				v1 = int32(PAGER_READER)
			}
			(*TPager)(unsafe.Pointer(pPager)).FeState = uint8(v1)
		}
		if (*TPager)(unsafe.Pointer(pPager)).FbUseFetch != 0 {
			_sqlite3OsUnfetch(tls, (*TPager)(unsafe.Pointer(pPager)).Ffd, 0, uintptr(0))
		}
		(*TPager)(unsafe.Pointer(pPager)).FerrCode = SQLITE_OK
		_setGetterMethod(tls, pPager)
	}
	(*TPager)(unsafe.Pointer(pPager)).FjournalOff = 0
	(*TPager)(unsafe.Pointer(pPager)).FjournalHdr = 0
	(*TPager)(unsafe.Pointer(pPager)).FsetSuper = uint8(0)
}

type Tpthread_t = uintptr

func _fts5ConfigGobbleWord(tls *libc.TLS, pRc unsafe.Pointer, zIn uintptr, pzOut unsafe.Pointer, pbQuoted unsafe.Pointer) (r uintptr) {
	var ii int32
	var nIn Tsqlite3_int64
	var zOut, zRet uintptr
	zRet = uintptr(0)
	nIn = int64(libc.Xstrlen(tls, zIn))
	zOut = Xsqlite3_malloc64(tls, uint64(nIn+1))
	*(*int32)(pbQuoted) = 0
	*(*uintptr)(pzOut) = uintptr(0)
	if zOut == 0 {
		*(*int32)(pRc) = int32(SQLITE_NOMEM)
	} else {
		libc.Xmemcpy(tls, zOut, zIn, uint64(nIn+int64(1)))
		if _fts5_isopenquote(tls, *(*int8)(unsafe.Pointer(zOut))) != 0 {
			ii = _fts5Dequote(tls, zOut)
			zRet = zIn + uintptr(ii)
			*(*int32)(pbQuoted) = int32(1)
		} else {
			zRet = _fts5ConfigSkipBareword(tls, zIn)
			if zRet != 0 {
				*(*int8)(unsafe.Pointer(zOut + uintptr(int64(zRet)-int64(zIn)))) = int8('\000')
			}
		}
	}
	if zRet == 0 {
		Xsqlite3_free(tls, zOut)
	} else {
		*(*uintptr)(pzOut) = zOut
	}
	return zRet
}

func _sqlite3Fts5Strndup(tls *libc.TLS, pRc unsafe.Pointer, pIn uintptr, nIn int32) (r uintptr) {
	var zRet uintptr
	zRet = uintptr(0)
	if *(*int32)(pRc) == SQLITE_OK {
		if nIn < 0 {
			nIn = int32(libc.Xstrlen(tls, pIn))
		}
		zRet = Xsqlite3_malloc64(tls, uint64(int64(nIn)+1))
		if zRet != 0 {
			libc.Xmemcpy(tls, zRet, pIn, uint64(nIn))
			*(*int8)(unsafe.Pointer(zRet + uintptr(nIn))) = int8('\000')
		} else {
			*(*int32)(pRc) = int32(SQLITE_NOMEM)
		}
	}
	return zRet
}

func _groupConcatStep(tls *libc.TLS, context uintptr, argc int32, argv uintptr) {
	var db, pGCC, pnsl, zSep, zVal uintptr
	var firstTerm, i, nA, nSep, nVal, v1 int32
	if Xsqlite3_value_type(tls, *(*uintptr)(unsafe.Pointer(argv))) == 5 {
		return
	}
	pGCC = Xsqlite3_aggregate_context(tls, context, int32(48))
	if pGCC != 0 {
		db = Xsqlite3_context_db_handle(tls, context)
		firstTerm = libc.BoolInt32((*TGroupConcatCtx)(unsafe.Pointer(pGCC)).Fstr.FmxAlloc == 0)
		(*TGroupConcatCtx)(unsafe.Pointer(pGCC)).Fstr.FmxAlloc = uint32(*(*int32)(unsafe.Pointer(db + 136)))
		if argc == 1 {
			if !(firstTerm != 0) {
				Xsqlite3_str_appendchar(tls, pGCC, int32(1), int8(','))
			} else {
				(*TGroupConcatCtx)(unsafe.Pointer(pGCC)).FnFirstSepLength = int32(1)
			}
		} else {
			if !(firstTerm != 0) {
				zSep = Xsqlite3_value_text(tls, *(*uintptr)(unsafe.Pointer(argv + 1*8)))
				nSep = Xsqlite3_value_bytes(tls, *(*uintptr)(unsafe.Pointer(argv + 1*8)))
				if zSep != 0 {
					Xsqlite3_str_append(tls, pGCC, zSep, nSep)
				} else {
					nSep = 0
				}
				if nSep != (*TGroupConcatCtx)(unsafe.Pointer(pGCC)).FnFirstSepLength || (*TGroupConcatCtx)(unsafe.Pointer(pGCC)).FpnSepLengths != 0 {
					pnsl = (*TGroupConcatCtx)(unsafe.Pointer(pGCC)).FpnSepLengths
					if pnsl == 0 {
						pnsl = Xsqlite3_malloc64(tls, uint64(uint64((*TGroupConcatCtx)(unsafe.Pointer(pGCC)).FnAccum+int32(1))*4))
						if pnsl != 0 {
							i = 0
							nA = (*TGroupConcatCtx)(unsafe.Pointer(pGCC)).FnAccum - 1
							for i < nA {
								v1 = i
								i = i + 1
								*(*int32)(unsafe.Pointer(pnsl + uintptr(v1)*4)) = (*TGroupConcatCtx)(unsafe.Pointer(pGCC)).FnFirstSepLength
							}
						}
					} else {
						pnsl = Xsqlite3_realloc64(tls, pnsl, uint64(uint64((*TGroupConcatCtx)(unsafe.Pointer(pGCC)).FnAccum)*4))
					}
					if pnsl != 0 {
						if (*TGroupConcatCtx)(unsafe.Pointer(pGCC)).FnAccum > 0 {
							*(*int32)(unsafe.Pointer(pnsl + uintptr((*TGroupConcatCtx)(unsafe.Pointer(pGCC)).FnAccum-1)*4)) = nSep
						}
						(*TGroupConcatCtx)(unsafe.Pointer(pGCC)).FpnSepLengths = pnsl
					} else {
						_sqlite3StrAccumSetError(tls, unsafe.Pointer(pGCC), uint8(SQLITE_NOMEM))
					}
				}
			} else {
				(*TGroupConcatCtx)(unsafe.Pointer(pGCC)).FnFirstSepLength = Xsqlite3_value_bytes(tls, *(*uintptr)(unsafe.Pointer(argv + 1*8)))
			}
		}
		*(*int32)(unsafe.Pointer(pGCC + 32)) += int32(1)
		zVal = Xsqlite3_value_text(tls, *(*uintptr)(unsafe.Pointer(argv)))
		nVal = Xsqlite3_value_bytes(tls, *(*uintptr)(unsafe.Pointer(argv)))
		if zVal != 0 {
			Xsqlite3_str_append(tls, pGCC, zVal, nVal)
		}
	}
}

func _sqlite3Fts5ExprPattern(tls *libc.TLS, pConfig uintptr, bGlob int32, iCol int32, zText uintptr, pp unsafe.Pointer) (r int32) {
	var aSpec [3]int8
	var bAnd, i, iFirst, iOut, jj, rc, v1 int32
	var nText Ti64
	var zExpr uintptr
	nText = int64(libc.Xstrlen(tls, zText))
	zExpr = Xsqlite3_malloc64(tls, uint64(nText*4+1))
	rc = SQLITE_OK
	if zExpr == 0 {
		rc = int32(SQLITE_NOMEM)
	} else {
		iOut = 0
		i = 0
		iFirst = 0
		if bGlob == 0 {
			aSpec[0] = int8('_')
			aSpec[int32(1)] = int8('%')
			aSpec[int32(2)] = 0
		} else {
			aSpec[0] = int8('*')
			aSpec[int32(1)] = int8('?')
			aSpec[int32(2)] = int8('[')
		}
		for int64(i) <= nText {
			if int64(i) == nText || int32(*(*int8)(unsafe.Pointer(zText + uintptr(i)))) == int32(aSpec[0]) || int32(*(*int8)(unsafe.Pointer(zText + uintptr(i)))) == int32(aSpec[int32(1)]) || int32(*(*int8)(unsafe.Pointer(zText + uintptr(i)))) == int32(aSpec[int32(2)]) {
				if _fts5ExprCountChar(tls, zText+uintptr(iFirst), i-iFirst) >= 3 {
					v1 = iOut
					iOut = iOut + 1
					*(*int8)(unsafe.Pointer(zExpr + uintptr(v1))) = int8('"')
					jj = iFirst
					for {
						if !(jj < i) {
							break
						}
						v1 = iOut
						iOut = iOut + 1
						*(*int8)(unsafe.Pointer(zExpr + uintptr(v1))) = *(*int8)(unsafe.Pointer(zText + uintptr(jj)))
						if int32(*(*int8)(unsafe.Pointer(zText + uintptr(jj)))) == 34 {
							v1 = iOut
							iOut = iOut + 1
							*(*int8)(unsafe.Pointer(zExpr + uintptr(v1))) = int8('"')
						}
						goto _2
					_2:
						;
						jj = jj + 1
					}
					v1 = iOut
					iOut = iOut + 1
					*(*int8)(unsafe.Pointer(zExpr + uintptr(v1))) = int8('"')
					v1 = iOut
					iOut = iOut + 1
					*(*int8)(unsafe.Pointer(zExpr + uintptr(v1))) = int8(' ')
				}
				if int32(*(*int8)(unsafe.Pointer(zText + uintptr(i)))) == int32(aSpec[int32(2)]) {
					i = i + 2
					if int32(*(*int8)(unsafe.Pointer(zText + uintptr(i-1)))) == 94 {
						i = i + 1
					}
					for int64(i) < nText && int32(*(*int8)(unsafe.Pointer(zText + uintptr(i)))) != 93 {
						i = i + 1
					}
				}
				iFirst = i + 1
			}
			i = i + 1
		}
		if iOut > 0 {
			bAnd = 0
			if (*TFts5Config)(unsafe.Pointer(pConfig)).FeDetail != FTS5_DETAIL_FULL {
				bAnd = int32(1)
				if (*TFts5Config)(unsafe.Pointer(pConfig)).FeDetail == 1 {
					iCol = (*TFts5Config)(unsafe.Pointer(pConfig)).FnCol
				}
			}
			*(*int8)(unsafe.Pointer(zExpr + uintptr(iOut))) = int8('\000')
			rc = _sqlite3Fts5ExprNew(tls, pConfig, bAnd, iCol, zExpr, pp, (*TFts5Config)(unsafe.Pointer(pConfig)).FpzErrmsg)
		} else {
			*(*uintptr)(pp) = uintptr(0)
		}
		Xsqlite3_free(tls, zExpr)
	}
	return rc
}

func _vdbeColumnFromOverflow(tls *libc.TLS, pC uintptr, iCol int32, t Tu32, iOffset Ti64, cacheStatus Tu32, colCacheCtr Tu32, pDest uintptr) (r int32) {
	var db, pBuf, pCache, v1 uintptr
	var encoding, len1, rc int32
	db = (*TMem)(unsafe.Pointer(pDest)).Fdb
	encoding = int32((*TMem)(unsafe.Pointer(pDest)).Fenc)
	len1 = int32(_sqlite3VdbeSerialTypeLen(tls, t))
	if len1 > *(*int32)(unsafe.Pointer(db + 136)) {
		return int32(SQLITE_TOOBIG)
	}
	if len1 > 4000 && (*TVdbeCursor)(unsafe.Pointer(pC)).FpKeyInfo == 0 {
		if int32(TBool(*(*uint8)(unsafe.Pointer(pC + 8))&0x10>>4)) == 0 {
			(*TVdbeCursor)(unsafe.Pointer(pC)).FpCache = _sqlite3DbMallocZero(tls, db, uint64(32))
			if (*TVdbeCursor)(unsafe.Pointer(pC)).FpCache == 0 {
				return int32(SQLITE_NOMEM)
			}
			libc.SetBitFieldPtr8Uint32(pC+8, uint32(1), 4, 0x10)
		}
		pCache = (*TVdbeCursor)(unsafe.Pointer(pC)).FpCache
		if (*TVdbeTxtBlbCache)(unsafe.Pointer(pCache)).FpCValue == 0 || (*TVdbeTxtBlbCache)(unsafe.Pointer(pCache)).FiCol != iCol || (*TVdbeTxtBlbCache)(unsafe.Pointer(pCache)).FcacheStatus != cacheStatus || (*TVdbeTxtBlbCache)(unsafe.Pointer(pCache)).FcolCacheCtr != colCacheCtr || (*TVdbeTxtBlbCache)(unsafe.Pointer(pCache)).FiOffset != _sqlite3BtreeOffset(tls, *(*uintptr)(unsafe.Pointer(pC + 48))) {
			if (*TVdbeTxtBlbCache)(unsafe.Pointer(pCache)).FpCValue != 0 {
				_sqlite3RCStrUnref(tls, (*TVdbeTxtBlbCache)(unsafe.Pointer(pCache)).FpCValue)
			}
			v1 = _sqlite3RCStrNew(tls, uint64(len1+3))
			(*TVdbeTxtBlbCache)(unsafe.Pointer(pCache)).FpCValue = v1
			pBuf = v1
			if pBuf == 0 {
				return int32(SQLITE_NOMEM)
			}
			rc = _sqlite3BtreePayload(tls, *(*uintptr)(unsafe.Pointer(pC + 48)), uint32(iOffset), uint32(len1), pBuf)
			if rc != 0 {
				return rc
			}
			*(*int8)(unsafe.Pointer(pBuf + uintptr(len1))) = 0
			*(*int8)(unsafe.Pointer(pBuf + uintptr(len1+1))) = 0
			*(*int8)(unsafe.Pointer(pBuf + uintptr(len1+2))) = 0
			(*TVdbeTxtBlbCache)(unsafe.Pointer(pCache)).FiCol = iCol
			(*TVdbeTxtBlbCache)(unsafe.Pointer(pCache)).FcacheStatus = cacheStatus
			(*TVdbeTxtBlbCache)(unsafe.Pointer(pCache)).FcolCacheCtr = colCacheCtr
			(*TVdbeTxtBlbCache)(unsafe.Pointer(pCache)).FiOffset = _sqlite3BtreeOffset(tls, *(*uintptr)(unsafe.Pointer(pC + 48)))
		} else {
			pBuf = (*TVdbeTxtBlbCache)(unsafe.Pointer(pCache)).FpCValue
		}
		_sqlite3RCStrRef(tls, pBuf)
		if t&1 != 0 {
			rc = _sqlite3VdbeMemSetStr(tls, pDest, pBuf, int64(len1), uint8(encoding), __ccgo_fp(callback_sqlite3RCStrUnref()))
			v1 = pDest + 20
			*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) | int32(512))
		} else {
			rc = _sqlite3VdbeMemSetStr(tls, pDest, pBuf, int64(len1), uint8(0), __ccgo_fp(callback_sqlite3RCStrUnref()))
			(*TMem)(unsafe.Pointer(pDest)).Fenc = uint8(encoding)
		}
	} else {
		rc = _sqlite3VdbeMemFromBtree(tls, *(*uintptr)(unsafe.Pointer(pC + 48)), uint32(iOffset), uint32(len1), pDest)
		if rc != 0 {
			return rc
		}
		_sqlite3VdbeSerialGet(tls, (*TMem)(unsafe.Pointer(pDest)).Fz, t, pDest)
		if t&1 != 0 && encoding == 1 {
			*(*int8)(unsafe.Pointer((*TMem)(unsafe.Pointer(pDest)).Fz + uintptr(len1))) = 0
			v1 = pDest + 20
			*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) | int32(512))
		}
	}
	v1 = pDest + 20
	*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) & int32(-16385))
	return rc
}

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

func _sqlite3VdbeMemFromBtree(tls *libc.TLS, pCur uintptr, offset Tu32, amt Tu32, pMem uintptr) (r int32) {
	var rc, v1 int32
	(*TMem)(unsafe.Pointer(pMem)).Fflags = uint16(MEM_Null)
	if amt >= 2147483391 {
		return int32(SQLITE_NOMEM)
	}
	if uint64(amt)+uint64(offset) > uint64(_sqlite3BtreeMaxRecordSize(tls, pCur)) {
		return _sqlite3CorruptError(tls, int32(87082))
	}
	v1 = _sqlite3VdbeMemClearAndResize(tls, pMem, int32(amt+1))
	rc = v1
	if SQLITE_OK == v1 {
		rc = _sqlite3BtreePayload(tls, pCur, offset, amt, (*TMem)(unsafe.Pointer(pMem)).Fz)
		if rc == SQLITE_OK {
			*(*int8)(unsafe.Pointer((*TMem)(unsafe.Pointer(pMem)).Fz + uintptr(amt))) = 0
			(*TMem)(unsafe.Pointer(pMem)).Fflags = uint16(MEM_Blob)
			(*TMem)(unsafe.Pointer(pMem)).Fn = int32(amt)
		} else {
			_sqlite3VdbeMemRelease(tls, pMem)
		}
	}
	return rc
}

func _loadStatTbl(tls *libc.TLS, db uintptr, zSql1 uintptr, zSql2 uintptr, zDb uintptr) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var i, nByte Ti64
	var nCol, nIdxCol, nSample, rc int32
	var pIdx, pIdx1, pPrevIdx, pPtr, pSample, pSpace, pStmt, zIndex, zIndex1, zSql uintptr
	pStmt = uintptr(0)
	pPrevIdx = uintptr(0)
	zSql = _sqlite3MPrintf(tls, db, zSql1, libc.VaList(bp+8, zDb))
	if !(zSql != 0) {
		return int32(SQLITE_NOMEM)
	}
	rc = _sqlite3_prepare__ccgo_gp(tls, db, zSql, -int32(1), unsafe.Pointer(&pStmt), uintptr(0))
	_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), zSql)
	if rc != 0 {
		return rc
	}
	for Xsqlite3_step(tls, pStmt) == 100 {
		nIdxCol = int32(1)
		zIndex = Xsqlite3_column_text(tls, pStmt, 0)
		if zIndex == 0 {
			continue
		}
		nSample = Xsqlite3_column_int(tls, pStmt, int32(1))
		pIdx = _findIndexOrPrimaryKey(tls, db, zIndex, zDb)
		if pIdx == 0 {
			continue
		}
		if (*TIndex)(unsafe.Pointer(pIdx)).FaSample != 0 {
			continue
		}
		if !((*TTable)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FpTable)).FtabFlags&uint32(128) == uint32(0)) && int32(uint32(*(*uint16)(unsafe.Pointer(pIdx + 100))&0x3>>0)) == 2 {
			nIdxCol = int32((*TIndex)(unsafe.Pointer(pIdx)).FnKeyCol)
		} else {
			nIdxCol = int32((*TIndex)(unsafe.Pointer(pIdx)).FnColumn)
		}
		(*TIndex)(unsafe.Pointer(pIdx)).FnSampleCol = nIdxCol
		(*TIndex)(unsafe.Pointer(pIdx)).FmxSample = nSample
		nByte = (int64(40)*int64(nSample) + int64(7)) & int64(-8)
		nByte = nByte + int64(8)*int64(nIdxCol)*3*int64(nSample)
		nByte = nByte + int64(nIdxCol)*int64(8)
		(*TIndex)(unsafe.Pointer(pIdx)).FaSample = _sqlite3DbMallocZero(tls, db, uint64(nByte))
		if (*TIndex)(unsafe.Pointer(pIdx)).FaSample == 0 {
			Xsqlite3_finalize(tls, pStmt)
			return int32(SQLITE_NOMEM)
		}
		pPtr = (*TIndex)(unsafe.Pointer(pIdx)).FaSample
		pPtr = pPtr + uintptr((int64(nSample)*int64(40)+int64(7))&int64(-8))
		pSpace = pPtr
		(*TIndex)(unsafe.Pointer(pIdx)).FaAvgEq = pSpace
		pSpace = pSpace + uintptr(nIdxCol)*8
		*(*Tu32)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FpTable + 48)) |= uint32(TF_HasStat4)
		i = 0
		for {
			if !(i < int64(nSample)) {
				break
			}
			(*(*TIndexSample)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FaSample + uintptr(i)*40))).FanEq = pSpace
			pSpace = pSpace + uintptr(nIdxCol)*8
			(*(*TIndexSample)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FaSample + uintptr(i)*40))).FanLt = pSpace
			pSpace = pSpace + uintptr(nIdxCol)*8
			(*(*TIndexSample)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FaSample + uintptr(i)*40))).FanDLt = pSpace
			pSpace = pSpace + uintptr(nIdxCol)*8
			goto _1
		_1:
			;
			i = i + 1
		}
	}
	rc = Xsqlite3_finalize(tls, pStmt)
	if rc != 0 {
		return rc
	}
	zSql = _sqlite3MPrintf(tls, db, zSql2, libc.VaList(bp+8, zDb))
	if !(zSql != 0) {
		return int32(SQLITE_NOMEM)
	}
	rc = _sqlite3_prepare__ccgo_gp(tls, db, zSql, -int32(1), unsafe.Pointer(&pStmt), uintptr(0))
	_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), zSql)
	if rc != 0 {
		return rc
	}
	for Xsqlite3_step(tls, pStmt) == 100 {
		nCol = int32(1)
		zIndex1 = Xsqlite3_column_text(tls, pStmt, 0)
		if zIndex1 == 0 {
			continue
		}
		pIdx1 = _findIndexOrPrimaryKey(tls, db, zIndex1, zDb)
		if pIdx1 == 0 {
			continue
		}
		if (*TIndex)(unsafe.Pointer(pIdx1)).FnSample >= (*TIndex)(unsafe.Pointer(pIdx1)).FmxSample {
			continue
		}
		nCol = (*TIndex)(unsafe.Pointer(pIdx1)).FnSampleCol
		if pIdx1 != pPrevIdx {
			_initAvgEq(tls, pPrevIdx)
			pPrevIdx = pIdx1
		}
		pSample = (*TIndex)(unsafe.Pointer(pIdx1)).FaSample + uintptr((*TIndex)(unsafe.Pointer(pIdx1)).FnSample)*40
		_decodeIntArray(tls, Xsqlite3_column_text(tls, pStmt, int32(1)), nCol, (*TIndexSample)(unsafe.Pointer(pSample)).FanEq, uintptr(0), uintptr(0))
		_decodeIntArray(tls, Xsqlite3_column_text(tls, pStmt, int32(2)), nCol, (*TIndexSample)(unsafe.Pointer(pSample)).FanLt, uintptr(0), uintptr(0))
		_decodeIntArray(tls, Xsqlite3_column_text(tls, pStmt, int32(3)), nCol, (*TIndexSample)(unsafe.Pointer(pSample)).FanDLt, uintptr(0), uintptr(0))
		(*TIndexSample)(unsafe.Pointer(pSample)).Fn = Xsqlite3_column_bytes(tls, pStmt, int32(4))
		(*TIndexSample)(unsafe.Pointer(pSample)).Fp = _sqlite3DbMallocZero(tls, db, uint64((*TIndexSample)(unsafe.Pointer(pSample)).Fn+8))
		if (*TIndexSample)(unsafe.Pointer(pSample)).Fp == 0 {
			Xsqlite3_finalize(tls, pStmt)
			return int32(SQLITE_NOMEM)
		}
		if (*TIndexSample)(unsafe.Pointer(pSample)).Fn != 0 {
			libc.Xmemcpy(tls, (*TIndexSample)(unsafe.Pointer(pSample)).Fp, Xsqlite3_column_blob(tls, pStmt, int32(4)), uint64((*TIndexSample)(unsafe.Pointer(pSample)).Fn))
		}
		(*TIndex)(unsafe.Pointer(pIdx1)).FnSample = (*TIndex)(unsafe.Pointer(pIdx1)).FnSample + 1
	}
	rc = Xsqlite3_finalize(tls, pStmt)
	if rc == SQLITE_OK {
		_initAvgEq(tls, pPrevIdx)
	}
	return rc
}

func _vdbeSorterCompareReal(tls *libc.TLS, pTask uintptr, pbKey2Cached uintptr, pKey1 uintptr, nKey1 int32, pKey2 uintptr, nKey2 int32) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var p1, p2 uintptr
	var _ float64
	var _ float64
	var _ Tu64
	p1 = pKey1
	p2 = pKey2
	if int32(*(*Tu8)(unsafe.Pointer(p1 + 1))) != 7 || int32(*(*Tu8)(unsafe.Pointer(p2 + 1))) != 7 {
		return _vdbeSorterCompareRealInt(tls, pTask, pbKey2Cached, pKey1, nKey1, pKey2, nKey2)
	}
	*(*Tu64)(unsafe.Pointer(bp)) = _sqlite3Get8byte(tls, unsafe.Pointer(p1+uintptr(*(*Tu8)(unsafe.Pointer(p1)))))
	libc.Xmemcpy(tls, bp+8, bp, uint64(8))
	*(*Tu64)(unsafe.Pointer(bp)) = _sqlite3Get8byte(tls, unsafe.Pointer(p2+uintptr(*(*Tu8)(unsafe.Pointer(p2)))))
	libc.Xmemcpy(tls, bp+16, bp, uint64(8))
	return _vdbeSorterFinishRealCompare(tls, pTask, pbKey2Cached, pKey1, nKey1, pKey2, nKey2, *(*float64)(unsafe.Pointer(bp + 8)), *(*float64)(unsafe.Pointer(bp + 16)))
}

func _vdbeSorterGetReal(tls *libc.TLS, p uintptr) (r float64) {
	bp := tls.Alloc(80)
	defer tls.Free(80)
	var _ TMem
	var _ float64
	var _ Tu64
	if int32(*(*Tu8)(unsafe.Pointer(p + 1))) == 7 {
		*(*Tu64)(unsafe.Pointer(bp + 8)) = _sqlite3Get8byte(tls, unsafe.Pointer(p+uintptr(*(*Tu8)(unsafe.Pointer(p)))))
		libc.Xmemcpy(tls, bp, bp+8, uint64(8))
	} else {
		*(*Ti64)(unsafe.Add(unsafe.Pointer(&(*(*TMem)(unsafe.Pointer(bp + 16))).Fu), 0)) = 0
		_sqlite3VdbeSerialGet(tls, p+uintptr(*(*Tu8)(unsafe.Pointer(p))), uint32(*(*Tu8)(unsafe.Pointer(p + 1))), bp+16)
		*(*float64)(unsafe.Pointer(bp)) = float64(*(*Ti64)(unsafe.Add(unsafe.Pointer(&(*(*TMem)(unsafe.Pointer(bp + 16))).Fu), 0)))
	}
	return *(*float64)(unsafe.Pointer(bp))
}

func _autoVacuumCommit(tls *libc.TLS, p uintptr) (r int32) {
	var db, pBt, pPager uintptr
	var iDb, rc int32
	var iFree, nFin, nFree, nOrig, nVac TPgno
	rc = SQLITE_OK
	pBt = (*TBtree)(unsafe.Pointer(p)).FpBt
	pPager = (*TBtShared)(unsafe.Pointer(pBt)).FpPager
	_invalidateAllOverflowCache(tls, pBt)
	if !((*TBtShared)(unsafe.Pointer(pBt)).FincrVacuum != 0) {
		nOrig = _btreePagecount(tls, pBt)
		if _ptrmapPageno(tls, pBt, nOrig) == nOrig || nOrig == uint32(_sqlite3PendingByte)/(*TBtShared)(unsafe.Pointer(pBt)).FpageSize+uint32(1) {
			return _sqlite3CorruptError(tls, int32(77406))
		}
		nFree = _sqlite3Get4byte(tls, unsafe.Pointer((*TMemPage)(unsafe.Pointer((*TBtShared)(unsafe.Pointer(pBt)).FpPage1)).FaData+36))
		db = (*TBtree)(unsafe.Pointer(p)).Fdb
		if (*Tsqlite3)(unsafe.Pointer(db)).FxAutovacPages != 0 {
			iDb = 0
			for {
				if !(iDb < (*Tsqlite3)(unsafe.Pointer(db)).FnDb) {
					break
				}
				if (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb)*32))).FpBt == p {
					break
				}
				goto _1
			_1:
				;
				iDb = iDb + 1
			}
			nVac = (*(*func(*libc.TLS, uintptr, uintptr, Tu32, Tu32, Tu32) uint32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3)(unsafe.Pointer(db)).FxAutovacPages})))(tls, (*Tsqlite3)(unsafe.Pointer(db)).FpAutovacPagesArg, (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb)*32))).FzDbSName, nOrig, nFree, (*TBtShared)(unsafe.Pointer(pBt)).FpageSize)
			if nVac > nFree {
				nVac = nFree
			}
			if nVac == 0 {
				return SQLITE_OK
			}
		} else {
			nVac = nFree
		}
		nFin = _finalDbSize(tls, pBt, nOrig, nVac)
		if nFin > nOrig {
			return _sqlite3CorruptError(tls, int32(77433))
		}
		if nFin < nOrig {
			rc = _saveAllCursors(tls, pBt, uint32(0), uintptr(0))
		}
		iFree = nOrig
		for {
			if !(iFree > nFin && rc == SQLITE_OK) {
				break
			}
			rc = _incrVacuumStep(tls, pBt, nFin, iFree, libc.BoolInt32(nVac == nFree))
			goto _2
		_2:
			;
			iFree = iFree - 1
		}
		if (rc == 101 || rc == SQLITE_OK) && nFree > 0 {
			rc = _sqlite3PagerWrite(tls, (*TMemPage)(unsafe.Pointer((*TBtShared)(unsafe.Pointer(pBt)).FpPage1)).FpDbPage)
			if nVac == nFree {
				_sqlite3Put4byte(tls, unsafe.Pointer((*TMemPage)(unsafe.Pointer((*TBtShared)(unsafe.Pointer(pBt)).FpPage1)).FaData+32), uint32(0))
				_sqlite3Put4byte(tls, unsafe.Pointer((*TMemPage)(unsafe.Pointer((*TBtShared)(unsafe.Pointer(pBt)).FpPage1)).FaData+36), uint32(0))
			}
			_sqlite3Put4byte(tls, unsafe.Pointer((*TMemPage)(unsafe.Pointer((*TBtShared)(unsafe.Pointer(pBt)).FpPage1)).FaData+28), nFin)
			(*TBtShared)(unsafe.Pointer(pBt)).FbDoTruncate = uint8(1)
			(*TBtShared)(unsafe.Pointer(pBt)).FnPage = nFin
		}
		if rc != SQLITE_OK {
			_sqlite3PagerRollback(tls, pPager)
		}
	}
	return rc
}

func _sqlite3VdbeFreeCursorNN(tls *libc.TLS, p uintptr, pCx uintptr) {
	var pModule, pVCur uintptr
	if int32(TBool(*(*uint8)(unsafe.Pointer(pCx + 8))&0x10>>4)) != 0 {
		_freeCursorWithCache(tls, p, pCx)
		return
	}
	switch int32((*TVdbeCursor)(unsafe.Pointer(pCx)).FeCurType) {
	case int32(CURTYPE_SORTER):
		_sqlite3VdbeSorterClose(tls, (*TVdbe)(unsafe.Pointer(p)).Fdb, pCx)
	case CURTYPE_BTREE:
		_sqlite3BtreeCloseCursor(tls, *(*uintptr)(unsafe.Pointer(pCx + 48)))
	case int32(CURTYPE_VTAB):
		pVCur = *(*uintptr)(unsafe.Pointer(pCx + 48))
		pModule = (*Tsqlite3_vtab)(unsafe.Pointer((*Tsqlite3_vtab_cursor)(unsafe.Pointer(pVCur)).FpVtab)).FpModule
		(*Tsqlite3_vtab)(unsafe.Pointer((*Tsqlite3_vtab_cursor)(unsafe.Pointer(pVCur)).FpVtab)).FnRef = (*Tsqlite3_vtab)(unsafe.Pointer((*Tsqlite3_vtab_cursor)(unsafe.Pointer(pVCur)).FpVtab)).FnRef - 1
		(*(*func(*libc.TLS, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_module)(unsafe.Pointer(pModule)).FxClose})))(tls, pVCur)
		break
	}
}

func _btreeParseCell(tls *libc.TLS, pPage uintptr, iCell int32, pInfo uintptr) {
	(*(*func(*libc.TLS, uintptr, uintptr, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TMemPage)(unsafe.Pointer(pPage)).FxParseCell})))(tls, pPage, (*TMemPage)(unsafe.Pointer(pPage)).FaData+uintptr(int32((*TMemPage)(unsafe.Pointer(pPage)).FmaskPage)&(int32(*(*Tu8)(unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FaCellIdx + uintptr(int32(2)*iCell))))<<int32(8)|int32(*(*Tu8)(unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FaCellIdx + uintptr(int32(2)*iCell) + 1))))), pInfo)
}

func _sqlite3VdbeSerialGet(tls *libc.TLS, buf uintptr, serial_type Tu32, pMem uintptr) {
	switch serial_type {
	case uint32(10):
		(*TMem)(unsafe.Pointer(pMem)).Fflags = uint16(1025)
		(*TMem)(unsafe.Pointer(pMem)).Fn = 0
		*(*int32)(unsafe.Pointer(&(*TMem)(unsafe.Pointer(pMem)).Fu)) = 0
		return
	case uint32(11):
		fallthrough
	case uint32(0):
		(*TMem)(unsafe.Pointer(pMem)).Fflags = uint16(MEM_Null)
		return
	case uint32(1):
		*(*Ti64)(unsafe.Pointer(pMem)) = int64(int8(*(*uint8)(unsafe.Pointer(buf))))
		(*TMem)(unsafe.Pointer(pMem)).Fflags = uint16(MEM_Int)
		return
	case uint32(2):
		*(*Ti64)(unsafe.Pointer(pMem)) = int64(int32(256)*int32(int8(*(*uint8)(unsafe.Pointer(buf)))) | int32(*(*uint8)(unsafe.Pointer(buf + 1))))
		(*TMem)(unsafe.Pointer(pMem)).Fflags = uint16(MEM_Int)
		return
	case uint32(3):
		*(*Ti64)(unsafe.Pointer(pMem)) = int64(int32(65536)*int32(int8(*(*uint8)(unsafe.Pointer(buf)))) | int32(*(*uint8)(unsafe.Pointer(buf + 1)))<<int32(8) | int32(*(*uint8)(unsafe.Pointer(buf + 2))))
		(*TMem)(unsafe.Pointer(pMem)).Fflags = uint16(MEM_Int)
		return
	case uint32(4):
		*(*Ti64)(unsafe.Pointer(pMem)) = int64(int32(uint32(*(*uint8)(unsafe.Pointer(buf)))<<int32(24) | uint32(int32(*(*uint8)(unsafe.Pointer(buf + 1)))<<int32(16)) | uint32(int32(*(*uint8)(unsafe.Pointer(buf + 2)))<<int32(8)) | uint32(*(*uint8)(unsafe.Pointer(buf + 3)))))
		(*TMem)(unsafe.Pointer(pMem)).Fflags = uint16(MEM_Int)
		return
	case uint32(5):
		*(*Ti64)(unsafe.Pointer(pMem)) = int64(uint32(*(*uint8)(unsafe.Pointer(buf + uintptr(2))))<<int32(24)|uint32(int32(*(*uint8)(unsafe.Pointer(buf + uintptr(2) + 1)))<<int32(16))|uint32(int32(*(*uint8)(unsafe.Pointer(buf + uintptr(2) + 2)))<<int32(8))|uint32(*(*uint8)(unsafe.Pointer(buf + uintptr(2) + 3)))) + int64(4294967296)*int64(int32(256)*int32(int8(*(*uint8)(unsafe.Pointer(buf))))|int32(*(*uint8)(unsafe.Pointer(buf + 1))))
		(*TMem)(unsafe.Pointer(pMem)).Fflags = uint16(MEM_Int)
		return
	case uint32(6):
		*(*Ti64)(unsafe.Pointer(pMem)) = int64(_sqlite3Get8byte(tls, unsafe.Pointer(buf)))
		(*TMem)(unsafe.Pointer(pMem)).Fflags = uint16(MEM_Int)
		return
	case uint32(7):
		_sqlite3VdbeSerialGet7(tls, buf, pMem)
		return
	case uint32(8):
		fallthrough
	case uint32(9):
		*(*Ti64)(unsafe.Pointer(pMem)) = int64(serial_type - 8)
		(*TMem)(unsafe.Pointer(pMem)).Fflags = uint16(MEM_Int)
		return
	default:
		(*TMem)(unsafe.Pointer(pMem)).Fz = buf
		(*TMem)(unsafe.Pointer(pMem)).Fn = int32((serial_type - 12) / 2)
		(*TMem)(unsafe.Pointer(pMem)).Fflags = _aFlag[serial_type&1]
		return
	}
	return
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

func _allocateCursor(tls *libc.TLS, p uintptr, iCur int32, nField int32, eCurType Tu8) (r uintptr) {
	var nByte Ti64
	var pCx, pMem, v1 uintptr
	if iCur > 0 {
		v1 = (*TVdbe)(unsafe.Pointer(p)).FaMem + uintptr((*TVdbe)(unsafe.Pointer(p)).FnMem-iCur)*56
	} else {
		v1 = (*TVdbe)(unsafe.Pointer(p)).FaMem
	}
	pMem = v1
	pCx = uintptr(0)
	nByte = int64(uint64(120) + uint64(nField+int32(1))*uint64(8))
	if int32(eCurType) == CURTYPE_BTREE {
		nByte = nByte + int64(_sqlite3BtreeCursorSize(tls))
	}
	if *(*uintptr)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FapCsr + uintptr(iCur)*8)) != 0 {
		_sqlite3VdbeFreeCursorNN(tls, p, *(*uintptr)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FapCsr + uintptr(iCur)*8)))
		*(*uintptr)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FapCsr + uintptr(iCur)*8)) = uintptr(0)
	}
	if int64((*TMem)(unsafe.Pointer(pMem)).FszMalloc) < nByte {
		if (*TMem)(unsafe.Pointer(pMem)).FszMalloc > 0 {
			_sqlite3DbFreeNN(tls, unsafe.Pointer((*TMem)(unsafe.Pointer(pMem)).Fdb), (*TMem)(unsafe.Pointer(pMem)).FzMalloc)
		}
		v1 = _sqlite3DbMallocRaw(tls, (*TMem)(unsafe.Pointer(pMem)).Fdb, uint64(nByte))
		(*TMem)(unsafe.Pointer(pMem)).FzMalloc = v1
		(*TMem)(unsafe.Pointer(pMem)).Fz = v1
		if (*TMem)(unsafe.Pointer(pMem)).FzMalloc == 0 {
			(*TMem)(unsafe.Pointer(pMem)).FszMalloc = 0
			return uintptr(0)
		}
		(*TMem)(unsafe.Pointer(pMem)).FszMalloc = int32(nByte)
	}
	v1 = (*TMem)(unsafe.Pointer(pMem)).FzMalloc
	pCx = v1
	*(*uintptr)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FapCsr + uintptr(iCur)*8)) = v1
	libc.Xmemset(tls, pCx, 0, uint64(40))
	(*TVdbeCursor)(unsafe.Pointer(pCx)).FeCurType = eCurType
	(*TVdbeCursor)(unsafe.Pointer(pCx)).FnField = int16(nField)
	(*TVdbeCursor)(unsafe.Pointer(pCx)).FaOffset = pCx + 120 + uintptr(nField)*4
	if int32(eCurType) == CURTYPE_BTREE {
		*(*uintptr)(unsafe.Pointer(pCx + 48)) = (*TMem)(unsafe.Pointer(pMem)).Fz + uintptr(uint64(120)+uint64(nField+int32(1))*uint64(8))
		_sqlite3BtreeCursorZero(tls, *(*uintptr)(unsafe.Pointer(pCx + 48)))
	}
	return pCx
}

func _fts5CloneColset(tls *libc.TLS, pRc unsafe.Pointer, pOrig uintptr) (r uintptr) {
	var nByte Tsqlite3_int64
	var pRet uintptr
	if pOrig != 0 {
		nByte = int64(uint64(8) * uint64(((*TFts5Colset)(unsafe.Pointer(pOrig)).FnCol+int32(2))/int32(2)))
		pRet = _sqlite3Fts5MallocZero(tls, pRc, nByte)
		if pRet != 0 {
			libc.Xmemcpy(tls, pRet, pOrig, uint64(nByte))
		}
	} else {
		pRet = uintptr(0)
	}
	return pRet
}

func _fts5ExprAddChildren(tls *libc.TLS, p uintptr, pSub uintptr) {
	var ii, nByte, v1 int32
	var v2 uintptr
	ii = (*TFts5ExprNode)(unsafe.Pointer(p)).FnChild
	if (*TFts5ExprNode)(unsafe.Pointer(p)).FeType != 3 && (*TFts5ExprNode)(unsafe.Pointer(pSub)).FeType == (*TFts5ExprNode)(unsafe.Pointer(p)).FeType {
		nByte = int32(uint64(8) * uint64((*TFts5ExprNode)(unsafe.Pointer(pSub)).FnChild))
		libc.Xmemcpy(tls, p+48+uintptr((*TFts5ExprNode)(unsafe.Pointer(p)).FnChild)*8, pSub+48, uint64(nByte))
		*(*int32)(unsafe.Pointer(p + 40)) += (*TFts5ExprNode)(unsafe.Pointer(pSub)).FnChild
		Xsqlite3_free(tls, pSub)
	} else {
		v2 = p + 40
		v1 = *(*int32)(unsafe.Pointer(v2))
		*(*int32)(unsafe.Pointer(v2)) = *(*int32)(unsafe.Pointer(v2)) + 1
		*(*uintptr)(unsafe.Pointer(p + 48 + uintptr(v1)*8)) = pSub
	}
	for {
		if !(ii < (*TFts5ExprNode)(unsafe.Pointer(p)).FnChild) {
			break
		}
		if (*TFts5ExprNode)(unsafe.Pointer(p)).FiHeight > (*TFts5ExprNode)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(p + 48 + uintptr(ii)*8)))).FiHeight+1 {
			v1 = (*TFts5ExprNode)(unsafe.Pointer(p)).FiHeight
		} else {
			v1 = (*TFts5ExprNode)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(p + 48 + uintptr(ii)*8)))).FiHeight + 1
		}
		(*TFts5ExprNode)(unsafe.Pointer(p)).FiHeight = v1
		goto _3
	_3:
		;
		ii = ii + 1
	}
}

func _fts5ExprNearIsMatch(tls *libc.TLS, pRc unsafe.Pointer, pNear uintptr) (r int32) {
	bp := tls.Alloc(192)
	defer tls.Free(192)
	var a, apPhrase, pPos, pPoslist, pWriter uintptr
	var bMatch, bRet, i, iAdv, rc int32
	var iMax, iMin, iPos Ti64
	var nByte Tsqlite3_int64
	var _ [4]TFts5NearTrimmer
	a = bp
	apPhrase = pNear + 24
	rc = *(*int32)(pRc)
	if (*TFts5ExprNearset)(unsafe.Pointer(pNear)).FnPhrase > int32(uint64(192)/uint64(48)) {
		nByte = int64(uint64(48) * uint64((*TFts5ExprNearset)(unsafe.Pointer(pNear)).FnPhrase))
		a = _sqlite3Fts5MallocZero(tls, unsafe.Pointer(&rc), nByte)
	} else {
		*(*[192]byte)(unsafe.Pointer(bp)) = [192]byte{}
	}
	if rc != SQLITE_OK {
		*(*int32)(pRc) = rc
		return 0
	}
	i = 0
	for {
		if !(i < (*TFts5ExprNearset)(unsafe.Pointer(pNear)).FnPhrase) {
			break
		}
		pPoslist = *(*uintptr)(unsafe.Pointer(apPhrase + uintptr(i)*8)) + 8
		_fts5LookaheadReaderInit(tls, (*TFts5Buffer)(unsafe.Pointer(pPoslist)).Fp, (*TFts5Buffer)(unsafe.Pointer(pPoslist)).Fn, a+uintptr(i)*48)
		(*TFts5Buffer)(unsafe.Pointer(pPoslist)).Fn = 0
		(*(*TFts5NearTrimmer)(unsafe.Pointer(a + uintptr(i)*48))).FpOut = pPoslist
		goto _1
	_1:
		;
		i = i + 1
	}
	for int32(1) != 0 {
		iMax = (*(*TFts5NearTrimmer)(unsafe.Pointer(a))).Freader.FiPos
		for cond := true; cond; cond = bMatch == 0 {
			bMatch = int32(1)
			i = 0
			for {
				if !(i < (*TFts5ExprNearset)(unsafe.Pointer(pNear)).FnPhrase) {
					break
				}
				pPos = a + uintptr(i)*48
				iMin = iMax - int64((*TFts5ExprPhrase)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pNear + 24 + uintptr(i)*8)))).FnTerm) - int64((*TFts5ExprNearset)(unsafe.Pointer(pNear)).FnNear)
				if (*TFts5LookaheadReader)(unsafe.Pointer(pPos)).FiPos < iMin || (*TFts5LookaheadReader)(unsafe.Pointer(pPos)).FiPos > iMax {
					bMatch = 0
					for (*TFts5LookaheadReader)(unsafe.Pointer(pPos)).FiPos < iMin {
						if _fts5LookaheadReaderNext(tls, pPos) != 0 {
							goto ismatch_out
						}
					}
					if (*TFts5LookaheadReader)(unsafe.Pointer(pPos)).FiPos > iMax {
						iMax = (*TFts5LookaheadReader)(unsafe.Pointer(pPos)).FiPos
					}
				}
				goto _2
			_2:
				;
				i = i + 1
			}
		}
		i = 0
		for {
			if !(i < (*TFts5ExprNearset)(unsafe.Pointer(pNear)).FnPhrase) {
				break
			}
			iPos = (*(*TFts5NearTrimmer)(unsafe.Pointer(a + uintptr(i)*48))).Freader.FiPos
			pWriter = a + uintptr(i)*48 + 32
			if (*TFts5Buffer)(unsafe.Pointer((*(*TFts5NearTrimmer)(unsafe.Pointer(a + uintptr(i)*48))).FpOut)).Fn == 0 || iPos != (*TFts5PoslistWriter)(unsafe.Pointer(pWriter)).FiPrev {
				_sqlite3Fts5PoslistSafeAppend(tls, unsafe.Pointer((*(*TFts5NearTrimmer)(unsafe.Pointer(a + uintptr(i)*48))).FpOut), unsafe.Pointer(pWriter), iPos)
			}
			goto _3
		_3:
			;
			i = i + 1
		}
		iAdv = 0
		iMin = (*(*TFts5NearTrimmer)(unsafe.Pointer(a))).Freader.FiLookahead
		i = 0
		for {
			if !(i < (*TFts5ExprNearset)(unsafe.Pointer(pNear)).FnPhrase) {
				break
			}
			if (*(*TFts5NearTrimmer)(unsafe.Pointer(a + uintptr(i)*48))).Freader.FiLookahead < iMin {
				iMin = (*(*TFts5NearTrimmer)(unsafe.Pointer(a + uintptr(i)*48))).Freader.FiLookahead
				iAdv = i
			}
			goto _4
		_4:
			;
			i = i + 1
		}
		if _fts5LookaheadReaderNext(tls, a+uintptr(iAdv)*48) != 0 {
			goto ismatch_out
		}
	}
	goto ismatch_out
ismatch_out:
	;
	bRet = libc.BoolInt32((*TFts5Buffer)(unsafe.Pointer((*(*TFts5NearTrimmer)(unsafe.Pointer(a))).FpOut)).Fn > 0)
	*(*int32)(pRc) = rc
	if a != bp {
		Xsqlite3_free(tls, a)
	}
	return bRet
	return r
}

func _fts5ExprPhraseIsMatch(tls *libc.TLS, pNode uintptr, pPhrase uintptr, pbMatch unsafe.Pointer) (r int32) {
	bp := tls.Alloc(128)
	defer tls.Free(128)
	var a, aIter, pPos, pTerm uintptr
	var bFirst, bFlag, bMatch, i, n, rc int32
	var buf TFts5Buffer
	var iAdj, iPos Ti64
	var nByte Tsqlite3_int64
	var writer TFts5PoslistWriter
	var _ [4]TFts5PoslistReader
	writer = TFts5PoslistWriter{}
	aIter = bp
	rc = SQLITE_OK
	bFirst = int32((*(*TFts5ExprTerm)(unsafe.Pointer(pPhrase + 32))).FbFirst)
	_sqlite3Fts5BufferZero(tls, unsafe.Pointer(pPhrase+8))
	if (*TFts5ExprPhrase)(unsafe.Pointer(pPhrase)).FnTerm > int32(uint64(128)/uint64(32)) {
		nByte = int64(uint64(32) * uint64((*TFts5ExprPhrase)(unsafe.Pointer(pPhrase)).FnTerm))
		aIter = Xsqlite3_malloc64(tls, uint64(nByte))
		if !(aIter != 0) {
			return int32(SQLITE_NOMEM)
		}
	}
	libc.Xmemset(tls, aIter, 0, uint64(32)*uint64((*TFts5ExprPhrase)(unsafe.Pointer(pPhrase)).FnTerm))
	i = 0
	for {
		if !(i < (*TFts5ExprPhrase)(unsafe.Pointer(pPhrase)).FnTerm) {
			break
		}
		pTerm = pPhrase + 32 + uintptr(i)*40
		n = 0
		bFlag = 0
		a = uintptr(0)
		if (*TFts5ExprTerm)(unsafe.Pointer(pTerm)).FpSynonym != 0 {
			buf = TFts5Buffer{}
			rc = _fts5ExprSynonymList(tls, pTerm, (*TFts5ExprNode)(unsafe.Pointer(pNode)).FiRowid, unsafe.Pointer(&buf), unsafe.Pointer(&a), unsafe.Pointer(&n))
			if rc != 0 {
				Xsqlite3_free(tls, a)
				goto ismatch_out
			}
			if a == buf.Fp {
				bFlag = int32(1)
			}
		} else {
			a = (*TFts5IndexIter)(unsafe.Pointer((*TFts5ExprTerm)(unsafe.Pointer(pTerm)).FpIter)).FpData
			n = (*TFts5IndexIter)(unsafe.Pointer((*TFts5ExprTerm)(unsafe.Pointer(pTerm)).FpIter)).FnData
		}
		_sqlite3Fts5PoslistReaderInit(tls, a, n, aIter+uintptr(i)*32)
		(*(*TFts5PoslistReader)(unsafe.Pointer(aIter + uintptr(i)*32))).FbFlag = uint8(bFlag)
		if (*(*TFts5PoslistReader)(unsafe.Pointer(aIter + uintptr(i)*32))).FbEof != 0 {
			goto ismatch_out
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	for int32(1) != 0 {
		iPos = (*(*TFts5PoslistReader)(unsafe.Pointer(aIter))).FiPos
		for cond := true; cond; cond = bMatch == 0 {
			bMatch = int32(1)
			i = 0
			for {
				if !(i < (*TFts5ExprPhrase)(unsafe.Pointer(pPhrase)).FnTerm) {
					break
				}
				pPos = aIter + uintptr(i)*32
				iAdj = iPos + int64(i)
				if (*TFts5PoslistReader)(unsafe.Pointer(pPos)).FiPos != iAdj {
					bMatch = 0
					for (*TFts5PoslistReader)(unsafe.Pointer(pPos)).FiPos < iAdj {
						if _sqlite3Fts5PoslistReaderNext(tls, pPos) != 0 {
							goto ismatch_out
						}
					}
					if (*TFts5PoslistReader)(unsafe.Pointer(pPos)).FiPos > iAdj {
						iPos = (*TFts5PoslistReader)(unsafe.Pointer(pPos)).FiPos - int64(i)
					}
				}
				goto _2
			_2:
				;
				i = i + 1
			}
		}
		if bFirst == 0 || int32(iPos&int64(2147483647)) == 0 {
			rc = _sqlite3Fts5PoslistWriterAppend(tls, unsafe.Pointer(pPhrase+8), unsafe.Pointer(&writer), iPos)
			if rc != SQLITE_OK {
				goto ismatch_out
			}
		}
		i = 0
		for {
			if !(i < (*TFts5ExprPhrase)(unsafe.Pointer(pPhrase)).FnTerm) {
				break
			}
			if _sqlite3Fts5PoslistReaderNext(tls, aIter+uintptr(i)*32) != 0 {
				goto ismatch_out
			}
			goto _3
		_3:
			;
			i = i + 1
		}
	}
	goto ismatch_out
ismatch_out:
	;
	*(*int32)(pbMatch) = libc.BoolInt32((*TFts5ExprPhrase)(unsafe.Pointer(pPhrase)).Fposlist.Fn > 0)
	i = 0
	for {
		if !(i < (*TFts5ExprPhrase)(unsafe.Pointer(pPhrase)).FnTerm) {
			break
		}
		if (*(*TFts5PoslistReader)(unsafe.Pointer(aIter + uintptr(i)*32))).FbFlag != 0 {
			Xsqlite3_free(tls, (*(*TFts5PoslistReader)(unsafe.Pointer(aIter + uintptr(i)*32))).Fa)
		}
		goto _4
	_4:
		;
		i = i + 1
	}
	if aIter != bp {
		Xsqlite3_free(tls, aIter)
	}
	return rc
}

func _fts5ExprSynonymList(tls *libc.TLS, pTerm uintptr, iRowid Ti64, pBuf unsafe.Pointer, pa unsafe.Pointer, pn unsafe.Pointer) (r int32) {
	bp := tls.Alloc(128)
	defer tls.Free(128)
	var aIter, aNew, p, pIter uintptr
	var i, nAlloc, nIter, rc int32
	var iMin, iPrev Ti64
	var nByte Tsqlite3_int64
	var writer TFts5PoslistWriter
	var _ [4]TFts5PoslistReader
	aIter = bp
	nIter = 0
	nAlloc = int32(4)
	rc = SQLITE_OK
	p = pTerm
	for {
		if !(p != 0) {
			break
		}
		pIter = (*TFts5ExprTerm)(unsafe.Pointer(p)).FpIter
		if int32((*TFts5IndexIter)(unsafe.Pointer(pIter)).FbEof) == 0 && (*TFts5IndexIter)(unsafe.Pointer(pIter)).FiRowid == iRowid {
			if (*TFts5IndexIter)(unsafe.Pointer(pIter)).FnData == 0 {
				goto _1
			}
			if nIter == nAlloc {
				nByte = int64(uint64(32) * uint64(nAlloc) * 2)
				aNew = Xsqlite3_malloc64(tls, uint64(nByte))
				if aNew == 0 {
					rc = int32(SQLITE_NOMEM)
					goto synonym_poslist_out
				}
				libc.Xmemcpy(tls, aNew, aIter, uint64(32)*uint64(nIter))
				nAlloc = nAlloc * 2
				if aIter != bp {
					Xsqlite3_free(tls, aIter)
				}
				aIter = aNew
			}
			_sqlite3Fts5PoslistReaderInit(tls, (*TFts5IndexIter)(unsafe.Pointer(pIter)).FpData, (*TFts5IndexIter)(unsafe.Pointer(pIter)).FnData, aIter+uintptr(nIter)*32)
			nIter = nIter + 1
		}
		goto _1
	_1:
		;
		p = (*TFts5ExprTerm)(unsafe.Pointer(p)).FpSynonym
	}
	if nIter == 1 {
		*(*uintptr)(pa) = (*(*TFts5PoslistReader)(unsafe.Pointer(aIter))).Fa
		*(*int32)(pn) = (*(*TFts5PoslistReader)(unsafe.Pointer(aIter))).Fn
	} else {
		writer = TFts5PoslistWriter{}
		iPrev = int64(-int32(1))
		_sqlite3Fts5BufferZero(tls, pBuf)
		for int32(1) != 0 {
			iMin = int64(9223372036854775807)
			i = 0
			for {
				if !(i < nIter) {
					break
				}
				if int32((*(*TFts5PoslistReader)(unsafe.Pointer(aIter + uintptr(i)*32))).FbEof) == 0 {
					if (*(*TFts5PoslistReader)(unsafe.Pointer(aIter + uintptr(i)*32))).FiPos == iPrev {
						if _sqlite3Fts5PoslistReaderNext(tls, aIter+uintptr(i)*32) != 0 {
							goto _2
						}
					}
					if (*(*TFts5PoslistReader)(unsafe.Pointer(aIter + uintptr(i)*32))).FiPos < iMin {
						iMin = (*(*TFts5PoslistReader)(unsafe.Pointer(aIter + uintptr(i)*32))).FiPos
					}
				}
				goto _2
			_2:
				;
				i = i + 1
			}
			if iMin == int64(9223372036854775807) || rc != SQLITE_OK {
				break
			}
			rc = _sqlite3Fts5PoslistWriterAppend(tls, pBuf, unsafe.Pointer(&writer), iMin)
			iPrev = iMin
		}
		if rc == SQLITE_OK {
			*(*uintptr)(pa) = *(*uintptr)(pBuf)
			*(*int32)(pn) = *(*int32)(unsafe.Add(pBuf, 8))
		}
	}
	goto synonym_poslist_out
synonym_poslist_out:
	;
	if aIter != bp {
		Xsqlite3_free(tls, aIter)
	}
	return rc
}

func _fts5MergePrefixLists(tls *libc.TLS, p uintptr, p1 uintptr, nBuf int32, aBuf uintptr) {
	bp := tls.Alloc(1056)
	defer tls.Free(1056)
	var i, nMerge, nOut, nTail, nTmp int32
	var iLastRowid, iPrev Ti64
	var pHead, pI, pNext, pSave, pThis, pThis1, pX uintptr
	var _ [16]TPrefixMerger
	var _ TFts5Buffer
	var _ TFts5Buffer
	pHead = uintptr(0)
	nOut = 0
	*(*TFts5Buffer)(unsafe.Pointer(bp + 1024)) = TFts5Buffer{}
	*(*TFts5Buffer)(unsafe.Pointer(bp + 1040)) = TFts5Buffer{}
	iLastRowid = 0
	libc.Xmemset(tls, bp, 0, uint64(64)*uint64(nBuf+int32(1)))
	pHead = bp + uintptr(nBuf)*64
	_fts5DoclistIterInit(tls, p1, pHead)
	i = 0
	for {
		if !(i < nBuf) {
			break
		}
		_fts5DoclistIterInit(tls, aBuf+uintptr(i)*16, bp+uintptr(i)*64)
		_fts5PrefixMergerInsertByRowid(tls, unsafe.Pointer(&pHead), bp+uintptr(i)*64)
		nOut = nOut + (*(*TFts5Buffer)(unsafe.Pointer(aBuf + uintptr(i)*16))).Fn
		goto _1
	_1:
		;
		i = i + 1
	}
	if nOut == 0 {
		return
	}
	nOut = nOut + ((*TFts5Buffer)(unsafe.Pointer(p1)).Fn + 9 + int32(10)*nBuf)
	if _sqlite3Fts5BufferSize(tls, unsafe.Pointer(p+60), unsafe.Pointer(bp+1024), uint32(nOut)) != 0 {
		return
	}
	for pHead != 0 {
		*(*int32)(unsafe.Pointer(bp + 1024 + 8)) += _sqlite3Fts5PutVarint(tls, unsafe.Pointer((*TFts5Buffer)(unsafe.Pointer(bp+1024)).Fp+uintptr((*TFts5Buffer)(unsafe.Pointer(bp+1024)).Fn)), uint64((*TPrefixMerger)(unsafe.Pointer(pHead)).Fiter.FiRowid)-uint64(iLastRowid))
		iLastRowid = (*TPrefixMerger)(unsafe.Pointer(pHead)).Fiter.FiRowid
		if (*TPrefixMerger)(unsafe.Pointer(pHead)).FpNext != 0 && iLastRowid == (*TPrefixMerger)(unsafe.Pointer((*TPrefixMerger)(unsafe.Pointer(pHead)).FpNext)).Fiter.FiRowid {
			iPrev = 0
			nTmp = int32(FTS5_DATA_ZERO_PADDING)
			nMerge = 0
			pSave = pHead
			pThis = uintptr(0)
			nTail = 0
			pHead = uintptr(0)
			for pSave != 0 && (*TPrefixMerger)(unsafe.Pointer(pSave)).Fiter.FiRowid == iLastRowid {
				pNext = (*TPrefixMerger)(unsafe.Pointer(pSave)).FpNext
				(*TPrefixMerger)(unsafe.Pointer(pSave)).FiOff = 0
				(*TPrefixMerger)(unsafe.Pointer(pSave)).FiPos = 0
				(*TPrefixMerger)(unsafe.Pointer(pSave)).FaPos = (*TPrefixMerger)(unsafe.Pointer(pSave)).Fiter.FaPoslist + uintptr((*TPrefixMerger)(unsafe.Pointer(pSave)).Fiter.FnSize)
				_sqlite3Fts5PoslistNext64(tls, (*TPrefixMerger)(unsafe.Pointer(pSave)).FaPos, (*TPrefixMerger)(unsafe.Pointer(pSave)).Fiter.FnPoslist, unsafe.Pointer(pSave+40), unsafe.Pointer(pSave+32))
				nTmp = nTmp + ((*TPrefixMerger)(unsafe.Pointer(pSave)).Fiter.FnPoslist + 10)
				nMerge = nMerge + 1
				_fts5PrefixMergerInsertByPosition(tls, unsafe.Pointer(&pHead), pSave)
				pSave = pNext
			}
			if pHead == 0 || (*TPrefixMerger)(unsafe.Pointer(pHead)).FpNext == 0 {
				_fts5IndexCorruptIdx(tls, p)
				break
			}
			if _sqlite3Fts5BufferSize(tls, unsafe.Pointer(p+60), unsafe.Pointer(bp+1040), uint32(nTmp+nMerge*10)) != 0 {
				break
			}
			_sqlite3Fts5BufferZero(tls, unsafe.Pointer(bp+1040))
			pThis = pHead
			pHead = (*TPrefixMerger)(unsafe.Pointer(pThis)).FpNext
			_sqlite3Fts5PoslistSafeAppend(tls, unsafe.Pointer(bp+1040), unsafe.Pointer(&iPrev), (*TPrefixMerger)(unsafe.Pointer(pThis)).FiPos)
			_sqlite3Fts5PoslistNext64(tls, (*TPrefixMerger)(unsafe.Pointer(pThis)).FaPos, (*TPrefixMerger)(unsafe.Pointer(pThis)).Fiter.FnPoslist, unsafe.Pointer(pThis+40), unsafe.Pointer(pThis+32))
			_fts5PrefixMergerInsertByPosition(tls, unsafe.Pointer(&pHead), pThis)
			for (*TPrefixMerger)(unsafe.Pointer(pHead)).FpNext != 0 {
				pThis = pHead
				if (*TPrefixMerger)(unsafe.Pointer(pThis)).FiPos != iPrev {
					_sqlite3Fts5PoslistSafeAppend(tls, unsafe.Pointer(bp+1040), unsafe.Pointer(&iPrev), (*TPrefixMerger)(unsafe.Pointer(pThis)).FiPos)
				}
				_sqlite3Fts5PoslistNext64(tls, (*TPrefixMerger)(unsafe.Pointer(pThis)).FaPos, (*TPrefixMerger)(unsafe.Pointer(pThis)).Fiter.FnPoslist, unsafe.Pointer(pThis+40), unsafe.Pointer(pThis+32))
				pHead = (*TPrefixMerger)(unsafe.Pointer(pThis)).FpNext
				_fts5PrefixMergerInsertByPosition(tls, unsafe.Pointer(&pHead), pThis)
			}
			if (*TPrefixMerger)(unsafe.Pointer(pHead)).FiPos != iPrev {
				_sqlite3Fts5PoslistSafeAppend(tls, unsafe.Pointer(bp+1040), unsafe.Pointer(&iPrev), (*TPrefixMerger)(unsafe.Pointer(pHead)).FiPos)
			}
			nTail = (*TPrefixMerger)(unsafe.Pointer(pHead)).Fiter.FnPoslist - (*TPrefixMerger)(unsafe.Pointer(pHead)).FiOff
			if (*(*TFts5Buffer)(unsafe.Pointer(bp + 1040))).Fn+nTail > nTmp-8 {
				if (*TFts5Index)(unsafe.Pointer(p)).Frc == SQLITE_OK {
					_fts5IndexCorruptIdx(tls, p)
				}
				break
			}
			*(*int32)(unsafe.Pointer(bp + 1024 + 8)) += _sqlite3Fts5PutVarint(tls, unsafe.Pointer((*TFts5Buffer)(unsafe.Pointer(bp+1024)).Fp+uintptr((*TFts5Buffer)(unsafe.Pointer(bp+1024)).Fn)), uint64(((*(*TFts5Buffer)(unsafe.Pointer(bp + 1040))).Fn+nTail)*int32(2)))
			libc.Xmemcpy(tls, (*TFts5Buffer)(unsafe.Pointer(bp+1024)).Fp+uintptr((*TFts5Buffer)(unsafe.Pointer(bp+1024)).Fn), (*(*TFts5Buffer)(unsafe.Pointer(bp + 1040))).Fp, uint64((*(*TFts5Buffer)(unsafe.Pointer(bp + 1040))).Fn))
			*(*int32)(unsafe.Pointer(bp + 1024 + 8)) += (*(*TFts5Buffer)(unsafe.Pointer(bp + 1040))).Fn
			if nTail > 0 {
				libc.Xmemcpy(tls, (*TFts5Buffer)(unsafe.Pointer(bp+1024)).Fp+uintptr((*TFts5Buffer)(unsafe.Pointer(bp+1024)).Fn), (*TPrefixMerger)(unsafe.Pointer(pHead)).FaPos+uintptr((*TPrefixMerger)(unsafe.Pointer(pHead)).FiOff), uint64(nTail))
				*(*int32)(unsafe.Pointer(bp + 1024 + 8)) += nTail
			}
			pHead = pSave
			i = 0
			for {
				if !(i < nBuf+1) {
					break
				}
				pX = bp + uintptr(i)*64
				if (*TPrefixMerger)(unsafe.Pointer(pX)).Fiter.FaPoslist != 0 && (*TPrefixMerger)(unsafe.Pointer(pX)).Fiter.FiRowid == iLastRowid {
					_fts5DoclistIterNext(tls, pX)
					_fts5PrefixMergerInsertByRowid(tls, unsafe.Pointer(&pHead), pX)
				}
				goto _2
			_2:
				;
				i = i + 1
			}
		} else {
			pThis1 = pHead
			pI = pThis1
			libc.Xmemcpy(tls, (*TFts5Buffer)(unsafe.Pointer(bp+1024)).Fp+uintptr((*TFts5Buffer)(unsafe.Pointer(bp+1024)).Fn), (*TFts5DoclistIter)(unsafe.Pointer(pI)).FaPoslist, uint64((*TFts5DoclistIter)(unsafe.Pointer(pI)).FnPoslist+(*TFts5DoclistIter)(unsafe.Pointer(pI)).FnSize))
			*(*int32)(unsafe.Pointer(bp + 1024 + 8)) += (*TFts5DoclistIter)(unsafe.Pointer(pI)).FnPoslist + (*TFts5DoclistIter)(unsafe.Pointer(pI)).FnSize
			_fts5DoclistIterNext(tls, pI)
			pHead = (*TPrefixMerger)(unsafe.Pointer(pThis1)).FpNext
			_fts5PrefixMergerInsertByRowid(tls, unsafe.Pointer(&pHead), pThis1)
		}
	}
	_sqlite3Fts5BufferFree(tls, p1)
	_sqlite3Fts5BufferFree(tls, bp+1040)
	*(*[8]byte)(unsafe.Pointer((*(*TFts5Buffer)(unsafe.Pointer(bp + 1024))).Fp + uintptr((*(*TFts5Buffer)(unsafe.Pointer(bp + 1024))).Fn))) = [8]byte{}
	*(*TFts5Buffer)(unsafe.Pointer(p1)) = *(*TFts5Buffer)(unsafe.Pointer(bp + 1024))
}

func _fts5ParseTokenize__ccgo_gp(tls *libc.TLS, pContext unsafe.Pointer, tflags int32, pToken uintptr, nToken int32, iUnused1 int32, iUnused2 int32) (r int32) {
	var SZALLOC, nNew, rc, v1 int32
	var nByte Tsqlite3_int64
	var pCtx unsafe.Pointer
	var pNew, pPhrase, pSyn, pTerm, v3 uintptr
	rc = SQLITE_OK
	SZALLOC = int32(8)
	pCtx = pContext
	pPhrase = *(*uintptr)(pCtx)
	_ = iUnused1
	_ = iUnused2
	if *(*int32)(unsafe.Add(pCtx, 16)) != SQLITE_OK {
		return *(*int32)(unsafe.Add(pCtx, 16))
	}
	if nToken > 32768 {
		nToken = int32(FTS5_MAX_TOKEN_SIZE)
	}
	if pPhrase != 0 && (*TFts5ExprPhrase)(unsafe.Pointer(pPhrase)).FnTerm > 0 && tflags&1 != 0 {
		nByte = int64(uint64(56) + uint64(nToken) + 1)
		pSyn = Xsqlite3_malloc64(tls, uint64(nByte))
		if pSyn == 0 {
			rc = int32(SQLITE_NOMEM)
		} else {
			libc.Xmemset(tls, pSyn, 0, uint64(nByte))
			(*TFts5ExprTerm)(unsafe.Pointer(pSyn)).FpTerm = pSyn + 40 + 16
			v1 = nToken
			(*TFts5ExprTerm)(unsafe.Pointer(pSyn)).FnQueryTerm = v1
			(*TFts5ExprTerm)(unsafe.Pointer(pSyn)).FnFullTerm = v1
			libc.Xmemcpy(tls, (*TFts5ExprTerm)(unsafe.Pointer(pSyn)).FpTerm, pToken, uint64(nToken))
			if (*TFts5Config)(unsafe.Pointer(*(*uintptr)(unsafe.Add(pCtx, 8)))).FbTokendata != 0 {
				(*TFts5ExprTerm)(unsafe.Pointer(pSyn)).FnQueryTerm = int32(libc.Xstrlen(tls, (*TFts5ExprTerm)(unsafe.Pointer(pSyn)).FpTerm))
			}
			(*TFts5ExprTerm)(unsafe.Pointer(pSyn)).FpSynonym = (*(*TFts5ExprTerm)(unsafe.Pointer(pPhrase + 32 + uintptr((*TFts5ExprPhrase)(unsafe.Pointer(pPhrase)).FnTerm-1)*40))).FpSynonym
			(*(*TFts5ExprTerm)(unsafe.Pointer(pPhrase + 32 + uintptr((*TFts5ExprPhrase)(unsafe.Pointer(pPhrase)).FnTerm-1)*40))).FpSynonym = pSyn
		}
	} else {
		if pPhrase == 0 || (*TFts5ExprPhrase)(unsafe.Pointer(pPhrase)).FnTerm%SZALLOC == 0 {
			if pPhrase != 0 {
				v1 = (*TFts5ExprPhrase)(unsafe.Pointer(pPhrase)).FnTerm
			} else {
				v1 = 0
			}
			nNew = SZALLOC + v1
			pNew = Xsqlite3_realloc64(tls, pPhrase, uint64(uint64(32)+uint64(nNew+int32(1))*uint64(40)))
			if pNew == 0 {
				rc = int32(SQLITE_NOMEM)
			} else {
				if pPhrase == 0 {
					libc.Xmemset(tls, pNew, 0, uint64(72))
				}
				v3 = pNew
				pPhrase = v3
				*(*uintptr)(pCtx) = v3
				(*TFts5ExprPhrase)(unsafe.Pointer(pNew)).FnTerm = nNew - SZALLOC
			}
		}
		if rc == SQLITE_OK {
			v3 = pPhrase + 24
			v1 = *(*int32)(unsafe.Pointer(v3))
			*(*int32)(unsafe.Pointer(v3)) = *(*int32)(unsafe.Pointer(v3)) + 1
			pTerm = pPhrase + 32 + uintptr(v1)*40
			*(*[40]byte)(unsafe.Pointer(pTerm)) = [40]byte{}
			(*TFts5ExprTerm)(unsafe.Pointer(pTerm)).FpTerm = _sqlite3Fts5Strndup(tls, unsafe.Pointer(&rc), pToken, nToken)
			v1 = nToken
			(*TFts5ExprTerm)(unsafe.Pointer(pTerm)).FnQueryTerm = v1
			(*TFts5ExprTerm)(unsafe.Pointer(pTerm)).FnFullTerm = v1
			if (*TFts5Config)(unsafe.Pointer(*(*uintptr)(unsafe.Add(pCtx, 8)))).FbTokendata != 0 && rc == SQLITE_OK {
				(*TFts5ExprTerm)(unsafe.Pointer(pTerm)).FnQueryTerm = int32(libc.Xstrlen(tls, (*TFts5ExprTerm)(unsafe.Pointer(pTerm)).FpTerm))
			}
		}
	}
	*(*int32)(unsafe.Add(pCtx, 16)) = rc
	return rc
}

func _fts5PoslistBlob(tls *libc.TLS, pCtx uintptr, pCsr uintptr) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var dummy, dummy1, pPoslist, pPoslist1 uintptr
	var i, nByte, nByte1, nPhrase, nPoslist, nPoslist1, rc int32
	var _ TFts5Buffer
	rc = SQLITE_OK
	nPhrase = _sqlite3Fts5ExprPhraseCount(tls, (*TFts5Cursor)(unsafe.Pointer(pCsr)).FpExpr)
	*(*[16]byte)(unsafe.Pointer(bp)) = [16]byte{}
	switch (*TFts5Config)(unsafe.Pointer((*TFts5Table)(unsafe.Pointer((*TFts5Cursor)(unsafe.Pointer(pCsr)).Fbase.FpVtab)).FpConfig)).FeDetail {
	case FTS5_DETAIL_FULL:
		goto _1
	case int32(FTS5_DETAIL_COLUMNS):
		goto _2
	default:
		goto _3
	}
	goto _4
_1:
	;
	i = 0
_7:
	;
	if !(i < nPhrase-1) {
		goto _5
	}
	nByte = _sqlite3Fts5ExprPoslist(tls, (*TFts5Cursor)(unsafe.Pointer(pCsr)).FpExpr, i, unsafe.Pointer(&dummy))
	_sqlite3Fts5BufferAppendVarint(tls, unsafe.Pointer(&rc), unsafe.Pointer(bp), int64(nByte))
	goto _6
_6:
	;
	i = i + 1
	goto _7
	goto _5
_5:
	;
	i = 0
	for {
		if !(i < nPhrase) {
			break
		}
		nPoslist = _sqlite3Fts5ExprPoslist(tls, (*TFts5Cursor)(unsafe.Pointer(pCsr)).FpExpr, i, unsafe.Pointer(&pPoslist))
		_sqlite3Fts5BufferAppendBlob(tls, unsafe.Pointer(&rc), bp, uint32(nPoslist), pPoslist)
		goto _8
	_8:
		;
		i = i + 1
	}
	goto _4
_2:
	;
	i = 0
	for {
		if !(rc == SQLITE_OK && i < nPhrase-1) {
			break
		}
		rc = _sqlite3Fts5ExprPhraseCollist(tls, (*TFts5Cursor)(unsafe.Pointer(pCsr)).FpExpr, i, unsafe.Pointer(&dummy1), unsafe.Pointer(&nByte1))
		_sqlite3Fts5BufferAppendVarint(tls, unsafe.Pointer(&rc), unsafe.Pointer(bp), int64(nByte1))
		goto _9
	_9:
		;
		i = i + 1
	}
	i = 0
	for {
		if !(rc == SQLITE_OK && i < nPhrase) {
			break
		}
		rc = _sqlite3Fts5ExprPhraseCollist(tls, (*TFts5Cursor)(unsafe.Pointer(pCsr)).FpExpr, i, unsafe.Pointer(&pPoslist1), unsafe.Pointer(&nPoslist1))
		_sqlite3Fts5BufferAppendBlob(tls, unsafe.Pointer(&rc), bp, uint32(nPoslist1), pPoslist1)
		goto _10
	_10:
		;
		i = i + 1
	}
	goto _4
_3:
	;
	goto _4
_4:
	;
	Xsqlite3_result_blob(tls, pCtx, (*(*TFts5Buffer)(unsafe.Pointer(bp))).Fp, (*(*TFts5Buffer)(unsafe.Pointer(bp))).Fn, __ccgo_fp(callbackXsqlite3_free()))
	return rc
}

func _pager_truncate(tls *libc.TLS, pPager uintptr, nPage TPgno) (r int32) {
	var pTmp uintptr
	var rc, szPage int32
	var _ Ti64
	var _ Ti64
	rc = SQLITE_OK
	if (*Tsqlite3_file)(unsafe.Pointer((*TPager)(unsafe.Pointer(pPager)).Ffd)).FpMethods != 0 && (int32((*TPager)(unsafe.Pointer(pPager)).FeState) >= 4 || int32((*TPager)(unsafe.Pointer(pPager)).FeState) == PAGER_OPEN) {
		bp := tls.Alloc(16)
		defer tls.Free(16)
		szPage = int32((*TPager)(unsafe.Pointer(pPager)).FpageSize)
		rc = _sqlite3OsFileSize(tls, (*TPager)(unsafe.Pointer(pPager)).Ffd, bp)
		*(*Ti64)(unsafe.Pointer(bp + 8)) = int64(szPage) * int64(nPage)
		if rc == SQLITE_OK && *(*Ti64)(unsafe.Pointer(bp)) != *(*Ti64)(unsafe.Pointer(bp + 8)) {
			if *(*Ti64)(unsafe.Pointer(bp)) > *(*Ti64)(unsafe.Pointer(bp + 8)) {
				rc = _sqlite3OsTruncate(tls, (*TPager)(unsafe.Pointer(pPager)).Ffd, *(*Ti64)(unsafe.Pointer(bp + 8)))
			} else {
				if *(*Ti64)(unsafe.Pointer(bp))+int64(szPage) <= *(*Ti64)(unsafe.Pointer(bp + 8)) {
					pTmp = (*TPager)(unsafe.Pointer(pPager)).FpTmpSpace
					libc.Xmemset(tls, pTmp, 0, uint64(szPage))
					_sqlite3OsFileControlHint(tls, (*TPager)(unsafe.Pointer(pPager)).Ffd, int32(SQLITE_FCNTL_SIZE_HINT), bp+8)
					rc = _sqlite3OsWrite(tls, (*TPager)(unsafe.Pointer(pPager)).Ffd, pTmp, szPage, *(*Ti64)(unsafe.Pointer(bp + 8))-int64(szPage))
				}
			}
			if rc == SQLITE_OK {
				(*TPager)(unsafe.Pointer(pPager)).FdbFileSize = nPage
			}
		}
	}
	return rc
}

func _sqlite3BitvecClear(tls *libc.TLS, p uintptr, i Tu32, pBuf uintptr) {
	var aiValues, v1 uintptr
	var bin, h Tu32
	var j uint32
	if p == 0 {
		return
	}
	i = i - 1
	for (*TBitvec)(unsafe.Pointer(p)).FiDivisor != 0 {
		bin = i / (*TBitvec)(unsafe.Pointer(p)).FiDivisor
		i = i % (*TBitvec)(unsafe.Pointer(p)).FiDivisor
		p = *(*uintptr)(unsafe.Pointer(p + 16 + uintptr(bin)*8))
		if !(p != 0) {
			return
		}
	}
	if uint64((*TBitvec)(unsafe.Pointer(p)).FiSize) <= uint64(500)/uint64(8)*uint64(8)/uint64(1)*uint64(8) {
		v1 = p + 16 + uintptr(i/8)
		*(*Tu8)(unsafe.Pointer(v1)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v1))) & ^int32(uint8(int32(1)<<(i&uint32(7)))))
	} else {
		aiValues = pBuf
		libc.Xmemcpy(tls, aiValues, p+16, uint64(496))
		*(*[496]byte)(unsafe.Pointer(p + 16)) = [496]byte{}
		(*TBitvec)(unsafe.Pointer(p)).FnSet = uint32(0)
		j = uint32(0)
		for {
			if !(uint64(j) < uint64(500)/uint64(8)*uint64(8)/uint64(4)) {
				break
			}
			if *(*Tu32)(unsafe.Pointer(aiValues + uintptr(j)*4)) != 0 && *(*Tu32)(unsafe.Pointer(aiValues + uintptr(j)*4)) != i+1 {
				h = uint32(uint64((*(*Tu32)(unsafe.Pointer(aiValues + uintptr(j)*4))-uint32(1))*uint32(1)) % (uint64(500) / uint64(8) * uint64(8) / uint64(4)))
				(*TBitvec)(unsafe.Pointer(p)).FnSet = (*TBitvec)(unsafe.Pointer(p)).FnSet + 1
				for *(*Tu32)(unsafe.Pointer(p + 16 + uintptr(h)*4)) != 0 {
					h = h + 1
					if uint64(h) >= uint64(500)/uint64(8)*uint64(8)/uint64(4) {
						h = uint32(0)
					}
				}
				*(*Tu32)(unsafe.Pointer(p + 16 + uintptr(h)*4)) = *(*Tu32)(unsafe.Pointer(aiValues + uintptr(j)*4))
			}
			goto _2
		_2:
			;
			j = j + 1
		}
	}
}

func _sqlite3Fts5BufferAppendBlob(tls *libc.TLS, pRc unsafe.Pointer, pBuf uintptr, nData Tu32, pData uintptr) {
	var v1 int32
	var v2 uintptr
	if nData != 0 {
		if uint32((*TFts5Buffer)(unsafe.Pointer(pBuf)).Fn)+nData <= uint32((*TFts5Buffer)(unsafe.Pointer(pBuf)).FnSpace) {
			v1 = 0
		} else {
			v1 = _sqlite3Fts5BufferSize(tls, pRc, unsafe.Pointer(pBuf), nData+uint32((*TFts5Buffer)(unsafe.Pointer(pBuf)).Fn))
		}
		if v1 != 0 {
			return
		}
		libc.Xmemcpy(tls, (*TFts5Buffer)(unsafe.Pointer(pBuf)).Fp+uintptr((*TFts5Buffer)(unsafe.Pointer(pBuf)).Fn), pData, uint64(nData))
		v2 = pBuf + 8
		*(*int32)(unsafe.Pointer(v2)) = int32(uint32(*(*int32)(unsafe.Pointer(v2))) + nData)
	}
}

func _sqlite3Fts5ExprAnd(tls *libc.TLS, pp1 uintptr, p2 uintptr) (r int32) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var ap, p1 uintptr
	var i, nPhrase int32
	var _ TFts5Parse
	*(*[48]byte)(unsafe.Pointer(bp)) = [48]byte{}
	if *(*uintptr)(unsafe.Pointer(pp1)) != 0 && p2 != 0 {
		p1 = *(*uintptr)(unsafe.Pointer(pp1))
		nPhrase = (*TFts5Expr)(unsafe.Pointer(p1)).FnPhrase + (*TFts5Expr)(unsafe.Pointer(p2)).FnPhrase
		(*TFts5Expr)(unsafe.Pointer(p1)).FpRoot = _sqlite3Fts5ParseNode(tls, unsafe.Pointer(bp), int32(FTS5_AND), (*TFts5Expr)(unsafe.Pointer(p1)).FpRoot, (*TFts5Expr)(unsafe.Pointer(p2)).FpRoot, uintptr(0))
		(*TFts5Expr)(unsafe.Pointer(p2)).FpRoot = uintptr(0)
		if (*(*TFts5Parse)(unsafe.Pointer(bp))).Frc == SQLITE_OK {
			ap = Xsqlite3_realloc64(tls, (*TFts5Expr)(unsafe.Pointer(p1)).FapExprPhrase, uint64(uint64(nPhrase)*8))
			if ap == 0 {
				(*(*TFts5Parse)(unsafe.Pointer(bp))).Frc = int32(SQLITE_NOMEM)
			} else {
				libc.Xmemmove(tls, ap+uintptr((*TFts5Expr)(unsafe.Pointer(p2)).FnPhrase)*8, ap, uint64((*TFts5Expr)(unsafe.Pointer(p1)).FnPhrase)*8)
				i = 0
				for {
					if !(i < (*TFts5Expr)(unsafe.Pointer(p2)).FnPhrase) {
						break
					}
					*(*uintptr)(unsafe.Pointer(ap + uintptr(i)*8)) = *(*uintptr)(unsafe.Pointer((*TFts5Expr)(unsafe.Pointer(p2)).FapExprPhrase + uintptr(i)*8))
					goto _1
				_1:
					;
					i = i + 1
				}
				(*TFts5Expr)(unsafe.Pointer(p1)).FnPhrase = nPhrase
				(*TFts5Expr)(unsafe.Pointer(p1)).FapExprPhrase = ap
			}
		}
		Xsqlite3_free(tls, (*TFts5Expr)(unsafe.Pointer(p2)).FapExprPhrase)
		Xsqlite3_free(tls, p2)
	} else {
		if p2 != 0 {
			*(*uintptr)(unsafe.Pointer(pp1)) = p2
		}
	}
	return (*(*TFts5Parse)(unsafe.Pointer(bp))).Frc
}

func _sqlite3Fts5ExprClonePhrase(tls *libc.TLS, pExpr uintptr, iPhrase int32, ppNew uintptr) (r int32) {
	var i, rc, tflags int32
	var nByte Tsqlite3_int64
	var p, pColset, pColsetOrig, pNew, pOrig uintptr
	var sCtx TTokenCtx
	rc = SQLITE_OK
	pOrig = uintptr(0)
	pNew = uintptr(0)
	sCtx = TTokenCtx{}
	if !(pExpr != 0) || iPhrase < 0 || iPhrase >= (*TFts5Expr)(unsafe.Pointer(pExpr)).FnPhrase {
		rc = int32(SQLITE_RANGE)
	} else {
		pOrig = *(*uintptr)(unsafe.Pointer((*TFts5Expr)(unsafe.Pointer(pExpr)).FapExprPhrase + uintptr(iPhrase)*8))
		pNew = _sqlite3Fts5MallocZero(tls, unsafe.Pointer(&rc), int64(40))
	}
	if rc == SQLITE_OK {
		(*TFts5Expr)(unsafe.Pointer(pNew)).FapExprPhrase = _sqlite3Fts5MallocZero(tls, unsafe.Pointer(&rc), int64(8))
	}
	if rc == SQLITE_OK {
		(*TFts5Expr)(unsafe.Pointer(pNew)).FpRoot = _sqlite3Fts5MallocZero(tls, unsafe.Pointer(&rc), int64(56))
	}
	if rc == SQLITE_OK {
		(*TFts5ExprNode)(unsafe.Pointer((*TFts5Expr)(unsafe.Pointer(pNew)).FpRoot)).FpNear = _sqlite3Fts5MallocZero(tls, unsafe.Pointer(&rc), int64(40))
	}
	if rc == SQLITE_OK && pOrig != 0 {
		pColsetOrig = (*TFts5ExprNearset)(unsafe.Pointer((*TFts5ExprNode)(unsafe.Pointer((*TFts5ExprPhrase)(unsafe.Pointer(pOrig)).FpNode)).FpNear)).FpColset
		if pColsetOrig != 0 {
			nByte = int64(uint64(8) * uint64(((*TFts5Colset)(unsafe.Pointer(pColsetOrig)).FnCol+int32(2))/int32(2)))
			pColset = _sqlite3Fts5MallocZero(tls, unsafe.Pointer(&rc), nByte)
			if pColset != 0 {
				libc.Xmemcpy(tls, pColset, pColsetOrig, uint64(nByte))
			}
			(*TFts5ExprNearset)(unsafe.Pointer((*TFts5ExprNode)(unsafe.Pointer((*TFts5Expr)(unsafe.Pointer(pNew)).FpRoot)).FpNear)).FpColset = pColset
		}
	}
	if rc == SQLITE_OK {
		if (*TFts5ExprPhrase)(unsafe.Pointer(pOrig)).FnTerm != 0 {
			sCtx.FpConfig = (*TFts5Expr)(unsafe.Pointer(pExpr)).FpConfig
			i = 0
			for {
				if !(rc == SQLITE_OK && i < (*TFts5ExprPhrase)(unsafe.Pointer(pOrig)).FnTerm) {
					break
				}
				tflags = 0
				p = pOrig + 32 + uintptr(i)*40
				for {
					if !(p != 0 && rc == SQLITE_OK) {
						break
					}
					rc = _fts5ParseTokenize__ccgo_gp(tls, unsafe.Pointer(&sCtx), tflags, (*TFts5ExprTerm)(unsafe.Pointer(p)).FpTerm, (*TFts5ExprTerm)(unsafe.Pointer(p)).FnFullTerm, 0, 0)
					tflags = int32(FTS5_TOKEN_COLOCATED)
					goto _2
				_2:
					;
					p = (*TFts5ExprTerm)(unsafe.Pointer(p)).FpSynonym
				}
				if rc == SQLITE_OK {
					(*(*TFts5ExprTerm)(unsafe.Pointer(sCtx.FpPhrase + 32 + uintptr(i)*40))).FbPrefix = (*(*TFts5ExprTerm)(unsafe.Pointer(pOrig + 32 + uintptr(i)*40))).FbPrefix
					(*(*TFts5ExprTerm)(unsafe.Pointer(sCtx.FpPhrase + 32 + uintptr(i)*40))).FbFirst = (*(*TFts5ExprTerm)(unsafe.Pointer(pOrig + 32 + uintptr(i)*40))).FbFirst
				}
				goto _1
			_1:
				;
				i = i + 1
			}
		} else {
			sCtx.FpPhrase = _sqlite3Fts5MallocZero(tls, unsafe.Pointer(&rc), int64(72))
		}
	}
	if rc == SQLITE_OK && sCtx.FpPhrase != 0 {
		(*TFts5Expr)(unsafe.Pointer(pNew)).FpIndex = (*TFts5Expr)(unsafe.Pointer(pExpr)).FpIndex
		(*TFts5Expr)(unsafe.Pointer(pNew)).FpConfig = (*TFts5Expr)(unsafe.Pointer(pExpr)).FpConfig
		(*TFts5Expr)(unsafe.Pointer(pNew)).FnPhrase = int32(1)
		*(*uintptr)(unsafe.Pointer((*TFts5Expr)(unsafe.Pointer(pNew)).FapExprPhrase)) = sCtx.FpPhrase
		*(*uintptr)(unsafe.Pointer((*TFts5ExprNode)(unsafe.Pointer((*TFts5Expr)(unsafe.Pointer(pNew)).FpRoot)).FpNear + 24)) = sCtx.FpPhrase
		(*TFts5ExprNearset)(unsafe.Pointer((*TFts5ExprNode)(unsafe.Pointer((*TFts5Expr)(unsafe.Pointer(pNew)).FpRoot)).FpNear)).FnPhrase = int32(1)
		(*TFts5ExprPhrase)(unsafe.Pointer(sCtx.FpPhrase)).FpNode = (*TFts5Expr)(unsafe.Pointer(pNew)).FpRoot
		if (*TFts5ExprPhrase)(unsafe.Pointer(pOrig)).FnTerm == 1 && (*(*TFts5ExprTerm)(unsafe.Pointer(pOrig + 32))).FpSynonym == 0 && int32((*(*TFts5ExprTerm)(unsafe.Pointer(pOrig + 32))).FbFirst) == 0 {
			(*TFts5ExprNode)(unsafe.Pointer((*TFts5Expr)(unsafe.Pointer(pNew)).FpRoot)).FeType = int32(FTS5_TERM)
			(*TFts5ExprNode)(unsafe.Pointer((*TFts5Expr)(unsafe.Pointer(pNew)).FpRoot)).FxNext = __ccgo_fp(callback_fts5ExprNodeNext_TERM())
		} else {
			(*TFts5ExprNode)(unsafe.Pointer((*TFts5Expr)(unsafe.Pointer(pNew)).FpRoot)).FeType = int32(FTS5_STRING)
			(*TFts5ExprNode)(unsafe.Pointer((*TFts5Expr)(unsafe.Pointer(pNew)).FpRoot)).FxNext = __ccgo_fp(callback_fts5ExprNodeNext_STRING())
		}
	} else {
		_sqlite3Fts5ExprFree(tls, pNew)
		_fts5ExprPhraseFree(tls, sCtx.FpPhrase)
		pNew = uintptr(0)
	}
	*(*uintptr)(unsafe.Pointer(ppNew)) = pNew
	return rc
}

func _sqlite3Fts5ExprNew(tls *libc.TLS, pConfig uintptr, bPhraseToAnd int32, iCol int32, zExpr uintptr, ppNew unsafe.Pointer, pzErr uintptr) (r int32) {
	bp := tls.Alloc(64)
	defer tls.Free(64)
	var n, t int32
	var pColset, pEngine, pNew, z, v1 uintptr
	var _ TFts5Parse
	var _ TFts5Token
	z = zExpr
	*(*uintptr)(ppNew) = uintptr(0)
	*(*uintptr)(unsafe.Pointer(pzErr)) = uintptr(0)
	*(*[48]byte)(unsafe.Pointer(bp)) = [48]byte{}
	(*(*TFts5Parse)(unsafe.Pointer(bp))).FbPhraseToAnd = bPhraseToAnd
	pEngine = _sqlite3Fts5ParserAlloc(tls, __ccgo_fp(_fts5ParseAlloc))
	if pEngine == 0 {
		return int32(SQLITE_NOMEM)
	}
	(*(*TFts5Parse)(unsafe.Pointer(bp))).FpConfig = pConfig
	for cond := true; cond; cond = (*(*TFts5Parse)(unsafe.Pointer(bp))).Frc == SQLITE_OK && t != FTS5_EOF {
		t = _fts5ExprGetToken(tls, unsafe.Pointer(bp), unsafe.Pointer(&z), bp+48)
		_sqlite3Fts5Parser(tls, pEngine, t, *(*TFts5Token)(unsafe.Pointer(bp + 48)), bp)
	}
	_sqlite3Fts5ParserFree(tls, pEngine, __ccgo_fp(_fts5ParseFree))
	if (*(*TFts5Parse)(unsafe.Pointer(bp))).Frc == SQLITE_OK && iCol < (*TFts5Config)(unsafe.Pointer(pConfig)).FnCol {
		n = int32(uint64(8) * uint64(int32(3)/int32(2)))
		pColset = _sqlite3Fts5MallocZero(tls, unsafe.Pointer(bp+16), int64(n))
		if pColset != 0 {
			(*TFts5Colset)(unsafe.Pointer(pColset)).FnCol = int32(1)
			*(*int32)(unsafe.Pointer(pColset + 4)) = iCol
			_sqlite3Fts5ParseSetColset(tls, unsafe.Pointer(bp), (*(*TFts5Parse)(unsafe.Pointer(bp))).FpExpr, pColset)
		}
	}
	if (*(*TFts5Parse)(unsafe.Pointer(bp))).Frc == SQLITE_OK {
		v1 = Xsqlite3_malloc64(tls, uint64(40))
		pNew = v1
		*(*uintptr)(ppNew) = v1
		if pNew == 0 {
			(*(*TFts5Parse)(unsafe.Pointer(bp))).Frc = int32(SQLITE_NOMEM)
			_sqlite3Fts5ParseNodeFree(tls, (*(*TFts5Parse)(unsafe.Pointer(bp))).FpExpr)
		} else {
			(*TFts5Expr)(unsafe.Pointer(pNew)).FpRoot = (*(*TFts5Parse)(unsafe.Pointer(bp))).FpExpr
			(*TFts5Expr)(unsafe.Pointer(pNew)).FpIndex = uintptr(0)
			(*TFts5Expr)(unsafe.Pointer(pNew)).FpConfig = pConfig
			(*TFts5Expr)(unsafe.Pointer(pNew)).FapExprPhrase = (*(*TFts5Parse)(unsafe.Pointer(bp))).FapPhrase
			(*TFts5Expr)(unsafe.Pointer(pNew)).FnPhrase = (*(*TFts5Parse)(unsafe.Pointer(bp))).FnPhrase
			(*TFts5Expr)(unsafe.Pointer(pNew)).FbDesc = 0
			(*(*TFts5Parse)(unsafe.Pointer(bp))).FapPhrase = uintptr(0)
		}
	} else {
		_sqlite3Fts5ParseNodeFree(tls, (*(*TFts5Parse)(unsafe.Pointer(bp))).FpExpr)
	}
	Xsqlite3_free(tls, (*(*TFts5Parse)(unsafe.Pointer(bp))).FapPhrase)
	if uintptr(0) == *(*uintptr)(unsafe.Pointer(pzErr)) {
		*(*uintptr)(unsafe.Pointer(pzErr)) = (*(*TFts5Parse)(unsafe.Pointer(bp))).FzErr
	} else {
		Xsqlite3_free(tls, (*(*TFts5Parse)(unsafe.Pointer(bp))).FzErr)
	}
	return (*(*TFts5Parse)(unsafe.Pointer(bp))).Frc
}

func _sqlite3Fts5IndexGetAverages(tls *libc.TLS, p uintptr, pnRow uintptr, anSize uintptr) (r int32) {
	var i, iCol, nCol int32
	var pData uintptr
	nCol = (*TFts5Config)(unsafe.Pointer((*TFts5Index)(unsafe.Pointer(p)).FpConfig)).FnCol
	*(*Ti64)(unsafe.Pointer(pnRow)) = 0
	libc.Xmemset(tls, anSize, 0, uint64(8)*uint64(nCol))
	pData = _fts5DataRead(tls, p, int64(FTS5_AVERAGES_ROWID))
	if (*TFts5Index)(unsafe.Pointer(p)).Frc == SQLITE_OK && (*TFts5Data)(unsafe.Pointer(pData)).Fnn != 0 {
		i = 0
		i = i + int32(_sqlite3Fts5GetVarint(tls, unsafe.Pointer((*TFts5Data)(unsafe.Pointer(pData)).Fp+uintptr(i)), unsafe.Pointer(pnRow)))
		iCol = 0
		for {
			if !(i < (*TFts5Data)(unsafe.Pointer(pData)).Fnn && iCol < nCol) {
				break
			}
			i = i + int32(_sqlite3Fts5GetVarint(tls, unsafe.Pointer((*TFts5Data)(unsafe.Pointer(pData)).Fp+uintptr(i)), unsafe.Pointer(anSize+uintptr(iCol)*8)))
			goto _1
		_1:
			;
			iCol = iCol + 1
		}
	}
	_fts5DataRelease(tls, pData)
	return _fts5IndexReturn(tls, p)
}

func _sqlite3Fts5MallocZero(tls *libc.TLS, pRc unsafe.Pointer, nByte Tsqlite3_int64) (r uintptr) {
	var pRet uintptr
	pRet = uintptr(0)
	if *(*int32)(pRc) == SQLITE_OK {
		pRet = Xsqlite3_malloc64(tls, uint64(nByte))
		if pRet == 0 {
			if nByte > 0 {
				*(*int32)(pRc) = int32(SQLITE_NOMEM)
			}
		} else {
			libc.Xmemset(tls, pRet, 0, uint64(nByte))
		}
	}
	return pRet
}

func _sqlite3Fts5ParseNearset(tls *libc.TLS, pParse unsafe.Pointer, pNear uintptr, pPhrase uintptr) (r uintptr) {
	var SZALLOC, nNew, v1 int32
	var nByte, nByte1 Tsqlite3_int64
	var pLast, pRet, v2 uintptr
	SZALLOC = int32(8)
	pRet = uintptr(0)
	if *(*int32)(unsafe.Add(pParse, 16)) == SQLITE_OK {
		if pNear == 0 {
			nByte = int64(uint64(24) + uint64(SZALLOC+int32(1))*uint64(8))
			pRet = Xsqlite3_malloc64(tls, uint64(nByte))
			if pRet == 0 {
				*(*int32)(unsafe.Add(pParse, 16)) = int32(SQLITE_NOMEM)
			} else {
				libc.Xmemset(tls, pRet, 0, uint64(nByte))
			}
		} else {
			if (*TFts5ExprNearset)(unsafe.Pointer(pNear)).FnPhrase%SZALLOC == 0 {
				nNew = (*TFts5ExprNearset)(unsafe.Pointer(pNear)).FnPhrase + SZALLOC
				nByte1 = int64(uint64(24) + uint64(nNew+int32(1))*uint64(8))
				pRet = Xsqlite3_realloc64(tls, pNear, uint64(nByte1))
				if pRet == 0 {
					*(*int32)(unsafe.Add(pParse, 16)) = int32(SQLITE_NOMEM)
				}
			} else {
				pRet = pNear
			}
		}
	}
	if pRet == 0 {
		_sqlite3Fts5ParseNearsetFree(tls, pNear)
		_sqlite3Fts5ParsePhraseFree(tls, pPhrase)
	} else {
		if (*TFts5ExprNearset)(unsafe.Pointer(pRet)).FnPhrase > 0 {
			pLast = *(*uintptr)(unsafe.Pointer(pRet + 24 + uintptr((*TFts5ExprNearset)(unsafe.Pointer(pRet)).FnPhrase-1)*8))
			if (*TFts5ExprPhrase)(unsafe.Pointer(pPhrase)).FnTerm == 0 {
				_fts5ExprPhraseFree(tls, pPhrase)
				(*TFts5ExprNearset)(unsafe.Pointer(pRet)).FnPhrase = (*TFts5ExprNearset)(unsafe.Pointer(pRet)).FnPhrase - 1
				*(*int32)(unsafe.Add(pParse, 20)) = *(*int32)(unsafe.Add(pParse, 20)) - 1
				pPhrase = pLast
			} else {
				if (*TFts5ExprPhrase)(unsafe.Pointer(pLast)).FnTerm == 0 {
					_fts5ExprPhraseFree(tls, pLast)
					*(*uintptr)(unsafe.Pointer(*(*uintptr)(unsafe.Add(pParse, 24)) + uintptr(*(*int32)(unsafe.Add(pParse, 20))-2)*8)) = pPhrase
					*(*int32)(unsafe.Add(pParse, 20)) = *(*int32)(unsafe.Add(pParse, 20)) - 1
					(*TFts5ExprNearset)(unsafe.Pointer(pRet)).FnPhrase = (*TFts5ExprNearset)(unsafe.Pointer(pRet)).FnPhrase - 1
				}
			}
		}
		v2 = pRet + 16
		v1 = *(*int32)(unsafe.Pointer(v2))
		*(*int32)(unsafe.Pointer(v2)) = *(*int32)(unsafe.Pointer(v2)) + 1
		*(*uintptr)(unsafe.Pointer(pRet + 24 + uintptr(v1)*8)) = pPhrase
	}
	return pRet
}

func _sqlite3Fts5ParseTerm(tls *libc.TLS, pParse uintptr, pAppend uintptr, pToken uintptr, bPrefix int32) (r uintptr) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var flags, n, rc, v1 int32
	var pConfig, z uintptr
	var v3 bool
	var _ TTokenCtx
	pConfig = (*TFts5Parse)(unsafe.Pointer(pParse)).FpConfig
	z = uintptr(0)
	*(*[24]byte)(unsafe.Pointer(bp)) = [24]byte{}
	(*(*TTokenCtx)(unsafe.Pointer(bp))).FpPhrase = pAppend
	(*(*TTokenCtx)(unsafe.Pointer(bp))).FpConfig = pConfig
	rc = _fts5ParseStringFromToken(tls, pToken, unsafe.Pointer(&z))
	if rc == SQLITE_OK {
		if bPrefix != 0 {
			v1 = int32(FTS5_TOKENIZE_PREFIX)
		} else {
			v1 = 0
		}
		flags = int32(FTS5_TOKENIZE_QUERY) | v1
		_sqlite3Fts5Dequote(tls, z)
		n = int32(libc.Xstrlen(tls, z))
		rc = _sqlite3Fts5Tokenize(tls, pConfig, flags, z, n, bp, __ccgo_fp(_fts5ParseTokenize))
	}
	Xsqlite3_free(tls, z)
	if v3 = rc != 0; !v3 {
		v1 = (*(*TTokenCtx)(unsafe.Pointer(bp))).Frc
		rc = v1
	}
	if v3 || v1 != 0 {
		(*TFts5Parse)(unsafe.Pointer(pParse)).Frc = rc
		_fts5ExprPhraseFree(tls, (*(*TTokenCtx)(unsafe.Pointer(bp))).FpPhrase)
		(*(*TTokenCtx)(unsafe.Pointer(bp))).FpPhrase = uintptr(0)
	} else {
		if pAppend == 0 {
			if _parseGrowPhraseArray(tls, unsafe.Pointer(pParse)) != 0 {
				_fts5ExprPhraseFree(tls, (*(*TTokenCtx)(unsafe.Pointer(bp))).FpPhrase)
				return uintptr(0)
			}
			(*TFts5Parse)(unsafe.Pointer(pParse)).FnPhrase = (*TFts5Parse)(unsafe.Pointer(pParse)).FnPhrase + 1
		}
		if (*(*TTokenCtx)(unsafe.Pointer(bp))).FpPhrase == 0 {
			(*(*TTokenCtx)(unsafe.Pointer(bp))).FpPhrase = _sqlite3Fts5MallocZero(tls, unsafe.Pointer(pParse+16), int64(72))
		} else {
			if (*TFts5ExprPhrase)(unsafe.Pointer((*(*TTokenCtx)(unsafe.Pointer(bp))).FpPhrase)).FnTerm != 0 {
				(*(*TFts5ExprTerm)(unsafe.Pointer((*(*TTokenCtx)(unsafe.Pointer(bp))).FpPhrase + 32 + uintptr((*TFts5ExprPhrase)(unsafe.Pointer((*(*TTokenCtx)(unsafe.Pointer(bp))).FpPhrase)).FnTerm-1)*40))).FbPrefix = uint8(bPrefix)
			}
		}
		*(*uintptr)(unsafe.Pointer((*TFts5Parse)(unsafe.Pointer(pParse)).FapPhrase + uintptr((*TFts5Parse)(unsafe.Pointer(pParse)).FnPhrase-1)*8)) = (*(*TTokenCtx)(unsafe.Pointer(bp))).FpPhrase
	}
	return (*(*TTokenCtx)(unsafe.Pointer(bp))).FpPhrase
}

func _sqlite3Fts5StorageIndexInsert(tls *libc.TLS, p uintptr, apVal uintptr, iRowid Ti64) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var iCol, nLoc, nText, rc int32
	var pConfig, pLoc, pText, pVal uintptr
	var _ TFts5Buffer
	var _ TFts5InsertCtx
	pConfig = (*TFts5Storage)(unsafe.Pointer(p)).FpConfig
	rc = SQLITE_OK
	*(*[16]byte)(unsafe.Pointer(bp + 16)) = [16]byte{}
	(*(*TFts5InsertCtx)(unsafe.Pointer(bp))).FpStorage = p
	rc = _fts5StorageLoadTotals(tls, p, int32(1))
	if rc == SQLITE_OK {
		rc = _sqlite3Fts5IndexBeginWrite(tls, (*TFts5Storage)(unsafe.Pointer(p)).FpIndex, 0, iRowid)
	}
	(*(*TFts5InsertCtx)(unsafe.Pointer(bp))).FiCol = 0
	for {
		if !(rc == SQLITE_OK && (*(*TFts5InsertCtx)(unsafe.Pointer(bp))).FiCol < (*TFts5Config)(unsafe.Pointer(pConfig)).FnCol) {
			break
		}
		(*(*TFts5InsertCtx)(unsafe.Pointer(bp))).FszCol = 0
		if int32(*(*Tu8)(unsafe.Pointer((*TFts5Config)(unsafe.Pointer(pConfig)).FabUnindexed + uintptr((*(*TFts5InsertCtx)(unsafe.Pointer(bp))).FiCol)))) == 0 {
			nText = 0
			pText = uintptr(0)
			nLoc = 0
			pLoc = uintptr(0)
			pVal = *(*uintptr)(unsafe.Pointer(apVal + uintptr((*(*TFts5InsertCtx)(unsafe.Pointer(bp))).FiCol+2)*8))
			if (*TFts5Storage)(unsafe.Pointer(p)).FpSavedRow != 0 && Xsqlite3_value_nochange(tls, pVal) != 0 {
				pVal = Xsqlite3_column_value(tls, (*TFts5Storage)(unsafe.Pointer(p)).FpSavedRow, (*(*TFts5InsertCtx)(unsafe.Pointer(bp))).FiCol+1)
				if (*TFts5Config)(unsafe.Pointer(pConfig)).FeContent == FTS5_CONTENT_NORMAL && (*TFts5Config)(unsafe.Pointer(pConfig)).FbLocale != 0 {
					iCol = (*(*TFts5InsertCtx)(unsafe.Pointer(bp))).FiCol + 1 + (*TFts5Config)(unsafe.Pointer(pConfig)).FnCol
					pLoc = Xsqlite3_column_text(tls, (*TFts5Storage)(unsafe.Pointer(p)).FpSavedRow, iCol)
					nLoc = Xsqlite3_column_bytes(tls, (*TFts5Storage)(unsafe.Pointer(p)).FpSavedRow, iCol)
				}
			} else {
				pVal = *(*uintptr)(unsafe.Pointer(apVal + uintptr((*(*TFts5InsertCtx)(unsafe.Pointer(bp))).FiCol+2)*8))
			}
			if (*TFts5Config)(unsafe.Pointer(pConfig)).FbLocale != 0 && _sqlite3Fts5IsLocaleValue(tls, pConfig, pVal) != 0 {
				rc = _sqlite3Fts5DecodeLocaleValue(tls, pVal, unsafe.Pointer(&pText), unsafe.Pointer(&nText), unsafe.Pointer(&pLoc), unsafe.Pointer(&nLoc))
			} else {
				pText = Xsqlite3_value_text(tls, pVal)
				nText = Xsqlite3_value_bytes(tls, pVal)
			}
			if rc == SQLITE_OK {
				_sqlite3Fts5SetLocale(tls, pConfig, pLoc, nLoc)
				rc = _sqlite3Fts5Tokenize(tls, pConfig, int32(FTS5_TOKENIZE_DOCUMENT), pText, nText, bp, __ccgo_fp(_fts5StorageInsertCallback))
				_sqlite3Fts5ClearLocale(tls, pConfig)
			}
		}
		_sqlite3Fts5BufferAppendVarint(tls, unsafe.Pointer(&rc), unsafe.Pointer(bp+16), int64((*(*TFts5InsertCtx)(unsafe.Pointer(bp))).FszCol))
		*(*Ti64)(unsafe.Pointer((*TFts5Storage)(unsafe.Pointer(p)).FaTotalSize + uintptr((*(*TFts5InsertCtx)(unsafe.Pointer(bp))).FiCol)*8)) += int64((*(*TFts5InsertCtx)(unsafe.Pointer(bp))).FszCol)
		goto _1
	_1:
		;
		(*(*TFts5InsertCtx)(unsafe.Pointer(bp))).FiCol = (*(*TFts5InsertCtx)(unsafe.Pointer(bp))).FiCol + 1
	}
	(*TFts5Storage)(unsafe.Pointer(p)).FnTotalRow = (*TFts5Storage)(unsafe.Pointer(p)).FnTotalRow + 1
	if rc == SQLITE_OK {
		rc = _fts5StorageInsertDocsize(tls, p, iRowid, unsafe.Pointer(bp+16))
	}
	Xsqlite3_free(tls, (*(*TFts5Buffer)(unsafe.Pointer(bp + 16))).Fp)
	return rc
}

func _sqlite3Fts5StorageRebuild(tls *libc.TLS, p uintptr) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var buf TFts5Buffer
	var iCol, nLoc, nText, rc, rc2 int32
	var iRowid Ti64
	var pConfig, pLoc, pScan, pText, pVal uintptr
	var _ TFts5InsertCtx
	buf = TFts5Buffer{}
	pConfig = (*TFts5Storage)(unsafe.Pointer(p)).FpConfig
	pScan = uintptr(0)
	*(*[16]byte)(unsafe.Pointer(bp)) = [16]byte{}
	(*(*TFts5InsertCtx)(unsafe.Pointer(bp))).FpStorage = p
	rc = _sqlite3Fts5StorageDeleteAll(tls, p)
	if rc == SQLITE_OK {
		rc = _fts5StorageLoadTotals(tls, p, int32(1))
	}
	if rc == SQLITE_OK {
		rc = _fts5StorageGetStmt(tls, p, int32(FTS5_STMT_SCAN), unsafe.Pointer(&pScan), (*TFts5Config)(unsafe.Pointer(pConfig)).FpzErrmsg)
	}
	for rc == SQLITE_OK && int32(SQLITE_ROW) == Xsqlite3_step(tls, pScan) {
		iRowid = Xsqlite3_column_int64(tls, pScan, 0)
		_sqlite3Fts5BufferZero(tls, unsafe.Pointer(&buf))
		rc = _sqlite3Fts5IndexBeginWrite(tls, (*TFts5Storage)(unsafe.Pointer(p)).FpIndex, 0, iRowid)
		(*(*TFts5InsertCtx)(unsafe.Pointer(bp))).FiCol = 0
		for {
			if !(rc == SQLITE_OK && (*(*TFts5InsertCtx)(unsafe.Pointer(bp))).FiCol < (*TFts5Config)(unsafe.Pointer(pConfig)).FnCol) {
				break
			}
			(*(*TFts5InsertCtx)(unsafe.Pointer(bp))).FszCol = 0
			if int32(*(*Tu8)(unsafe.Pointer((*TFts5Config)(unsafe.Pointer(pConfig)).FabUnindexed + uintptr((*(*TFts5InsertCtx)(unsafe.Pointer(bp))).FiCol)))) == 0 {
				nText = 0
				pText = uintptr(0)
				nLoc = 0
				pLoc = uintptr(0)
				pVal = Xsqlite3_column_value(tls, pScan, (*(*TFts5InsertCtx)(unsafe.Pointer(bp))).FiCol+1)
				if (*TFts5Config)(unsafe.Pointer(pConfig)).FeContent == 2 && _sqlite3Fts5IsLocaleValue(tls, pConfig, pVal) != 0 {
					rc = _sqlite3Fts5DecodeLocaleValue(tls, pVal, unsafe.Pointer(&pText), unsafe.Pointer(&nText), unsafe.Pointer(&pLoc), unsafe.Pointer(&nLoc))
				} else {
					pText = Xsqlite3_value_text(tls, pVal)
					nText = Xsqlite3_value_bytes(tls, pVal)
					if (*TFts5Config)(unsafe.Pointer(pConfig)).FbLocale != 0 {
						iCol = (*(*TFts5InsertCtx)(unsafe.Pointer(bp))).FiCol + 1 + (*TFts5Config)(unsafe.Pointer(pConfig)).FnCol
						pLoc = Xsqlite3_column_text(tls, pScan, iCol)
						nLoc = Xsqlite3_column_bytes(tls, pScan, iCol)
					}
				}
				if rc == SQLITE_OK {
					_sqlite3Fts5SetLocale(tls, pConfig, pLoc, nLoc)
					rc = _sqlite3Fts5Tokenize(tls, pConfig, int32(FTS5_TOKENIZE_DOCUMENT), pText, nText, bp, __ccgo_fp(_fts5StorageInsertCallback))
					_sqlite3Fts5ClearLocale(tls, pConfig)
				}
			}
			_sqlite3Fts5BufferAppendVarint(tls, unsafe.Pointer(&rc), unsafe.Pointer(&buf), int64((*(*TFts5InsertCtx)(unsafe.Pointer(bp))).FszCol))
			*(*Ti64)(unsafe.Pointer((*TFts5Storage)(unsafe.Pointer(p)).FaTotalSize + uintptr((*(*TFts5InsertCtx)(unsafe.Pointer(bp))).FiCol)*8)) += int64((*(*TFts5InsertCtx)(unsafe.Pointer(bp))).FszCol)
			goto _1
		_1:
			;
			(*(*TFts5InsertCtx)(unsafe.Pointer(bp))).FiCol = (*(*TFts5InsertCtx)(unsafe.Pointer(bp))).FiCol + 1
		}
		(*TFts5Storage)(unsafe.Pointer(p)).FnTotalRow = (*TFts5Storage)(unsafe.Pointer(p)).FnTotalRow + 1
		if rc == SQLITE_OK {
			rc = _fts5StorageInsertDocsize(tls, p, iRowid, unsafe.Pointer(&buf))
		}
	}
	Xsqlite3_free(tls, buf.Fp)
	rc2 = Xsqlite3_reset(tls, pScan)
	if rc == SQLITE_OK {
		rc = rc2
	}
	if rc == SQLITE_OK {
		rc = _fts5StorageSaveTotals(tls, p)
	}
	return rc
}

func _sqlite3LogEstFromDouble(tls *libc.TLS, _x float64) (r TLogEst) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	*(*float64)(unsafe.Pointer(bp)) = _x
	var e TLogEst
	var _ Tu64
	if *(*float64)(unsafe.Pointer(bp)) <= libc.Float64FromInt32(1) {
		return 0
	}
	if *(*float64)(unsafe.Pointer(bp)) <= libc.Float64FromInt32(2000000000) {
		return _sqlite3LogEst(tls, uint64(*(*float64)(unsafe.Pointer(bp))))
	}
	libc.Xmemcpy(tls, bp+8, bp, uint64(8))
	e = int16(*(*Tu64)(unsafe.Pointer(bp + 8))>>int32(52) - 1022)
	return int16(int32(e) * 10)
}

func _sqlite3PcacheTruncate(tls *libc.TLS, pCache uintptr, pgno TPgno) {
	var p, pNext, pPage1 uintptr
	if (*TPCache)(unsafe.Pointer(pCache)).FpCache != 0 {
		p = (*TPCache)(unsafe.Pointer(pCache)).FpDirty
		for {
			if !(p != 0) {
				break
			}
			pNext = (*TPgHdr)(unsafe.Pointer(p)).FpDirtyNext
			if (*TPgHdr)(unsafe.Pointer(p)).Fpgno > pgno {
				_sqlite3PcacheMakeClean(tls, p)
			}
			goto _1
		_1:
			;
			p = pNext
		}
		if pgno == 0 && (*TPCache)(unsafe.Pointer(pCache)).FnRefSum != 0 {
			pPage1 = (*(*func(*libc.TLS, uintptr, uint32, int32) uintptr)(unsafe.Pointer(&struct{ uintptr }{_sqlite3Config.Fpcache2.FxFetch})))(tls, (*TPCache)(unsafe.Pointer(pCache)).FpCache, uint32(1), 0)
			if pPage1 != 0 {
				libc.Xmemset(tls, (*Tsqlite3_pcache_page)(unsafe.Pointer(pPage1)).FpBuf, 0, uint64((*TPCache)(unsafe.Pointer(pCache)).FszPage))
				pgno = uint32(1)
			}
		}
		(*(*func(*libc.TLS, uintptr, uint32))(unsafe.Pointer(&struct{ uintptr }{_sqlite3Config.Fpcache2.FxTruncate})))(tls, (*TPCache)(unsafe.Pointer(pCache)).FpCache, pgno+1)
	}
}

func _sqlite3VdbeSorterRowkey(tls *libc.TLS, pCsr uintptr, pOut uintptr) (r int32) {
	var nKey int32
	var pKey, pSorter uintptr
	pSorter = *(*uintptr)(unsafe.Pointer(pCsr + 48))
	pKey = _vdbeSorterRowkey(tls, pSorter, unsafe.Pointer(&nKey))
	if _sqlite3VdbeMemClearAndResize(tls, pOut, nKey) != 0 {
		return int32(SQLITE_NOMEM)
	}
	(*TMem)(unsafe.Pointer(pOut)).Fn = nKey
	(*TMem)(unsafe.Pointer(pOut)).Fflags = uint16(int32((*TMem)(unsafe.Pointer(pOut)).Fflags)&int32(-3520) | 16)
	libc.Xmemcpy(tls, (*TMem)(unsafe.Pointer(pOut)).Fz, pKey, uint64(nKey))
	return SQLITE_OK
}

func _vdbeIndexKeyCompare(tls *libc.TLS, pCsr uintptr, pMem uintptr, pRc unsafe.Pointer) (r int32) {
	bp := tls.Alloc(64)
	defer tls.Free(64)
	var nKey Tu32
	var ret int32
	var _ TMem
	ret = 0
	nKey = uint32(0)
	nKey = _sqlite3BtreePayloadSize(tls, pCsr)
	if nKey == uint32((*TMem)(unsafe.Pointer(pMem)).Fn) && int32((*TMem)(unsafe.Pointer(pMem)).Fflags)&16 != 0 {
		*(*[56]byte)(unsafe.Pointer(bp)) = [56]byte{}
		*(*int32)(pRc) = _sqlite3VdbeMemFromBtreeZeroOffset(tls, pCsr, nKey, bp)
		ret = libc.BoolInt32(*(*int32)(pRc) != SQLITE_OK || 0 == libc.Xmemcmp(tls, (*TMem)(unsafe.Pointer(pMem)).Fz, (*(*TMem)(unsafe.Pointer(bp))).Fz, uint64(nKey)))
		_sqlite3VdbeMemReleaseMalloc(tls, bp)
	}
	return ret
}

func _vdbePmaWriteBlob(tls *libc.TLS, p uintptr, pData uintptr, nData int32) {
	var nCopy, nRem, v1 int32
	nRem = nData
	for nRem > 0 && (*TPmaWriter)(unsafe.Pointer(p)).FeFWErr == 0 {
		nCopy = nRem
		if nCopy > (*TPmaWriter)(unsafe.Pointer(p)).FnBuffer-(*TPmaWriter)(unsafe.Pointer(p)).FiBufEnd {
			nCopy = (*TPmaWriter)(unsafe.Pointer(p)).FnBuffer - (*TPmaWriter)(unsafe.Pointer(p)).FiBufEnd
		}
		libc.Xmemcpy(tls, (*TPmaWriter)(unsafe.Pointer(p)).FaBuffer+uintptr((*TPmaWriter)(unsafe.Pointer(p)).FiBufEnd), pData+uintptr(nData-nRem), uint64(nCopy))
		*(*int32)(unsafe.Pointer(p + 24)) += nCopy
		if (*TPmaWriter)(unsafe.Pointer(p)).FiBufEnd == (*TPmaWriter)(unsafe.Pointer(p)).FnBuffer {
			(*TPmaWriter)(unsafe.Pointer(p)).FeFWErr = _sqlite3OsWrite(tls, (*TPmaWriter)(unsafe.Pointer(p)).FpFd, (*TPmaWriter)(unsafe.Pointer(p)).FaBuffer+uintptr((*TPmaWriter)(unsafe.Pointer(p)).FiBufStart), (*TPmaWriter)(unsafe.Pointer(p)).FiBufEnd-(*TPmaWriter)(unsafe.Pointer(p)).FiBufStart, (*TPmaWriter)(unsafe.Pointer(p)).FiWriteOff+int64((*TPmaWriter)(unsafe.Pointer(p)).FiBufStart))
			*(*Tu64)(unsafe.Pointer(p + 48)) += uint64((*TPmaWriter)(unsafe.Pointer(p)).FiBufEnd - (*TPmaWriter)(unsafe.Pointer(p)).FiBufStart)
			v1 = int32(0)
			(*TPmaWriter)(unsafe.Pointer(p)).FiBufEnd = v1
			(*TPmaWriter)(unsafe.Pointer(p)).FiBufStart = v1
			*(*Ti64)(unsafe.Pointer(p + 32)) += int64((*TPmaWriter)(unsafe.Pointer(p)).FnBuffer)
		}
		nRem = nRem - nCopy
	}
}

func _vdbePmaWriterFinish(tls *libc.TLS, p uintptr, piEof uintptr, pnSpill uintptr) (r int32) {
	var rc int32
	if (*TPmaWriter)(unsafe.Pointer(p)).FeFWErr == 0 && (*TPmaWriter)(unsafe.Pointer(p)).FaBuffer != 0 && (*TPmaWriter)(unsafe.Pointer(p)).FiBufEnd > (*TPmaWriter)(unsafe.Pointer(p)).FiBufStart {
		(*TPmaWriter)(unsafe.Pointer(p)).FeFWErr = _sqlite3OsWrite(tls, (*TPmaWriter)(unsafe.Pointer(p)).FpFd, (*TPmaWriter)(unsafe.Pointer(p)).FaBuffer+uintptr((*TPmaWriter)(unsafe.Pointer(p)).FiBufStart), (*TPmaWriter)(unsafe.Pointer(p)).FiBufEnd-(*TPmaWriter)(unsafe.Pointer(p)).FiBufStart, (*TPmaWriter)(unsafe.Pointer(p)).FiWriteOff+int64((*TPmaWriter)(unsafe.Pointer(p)).FiBufStart))
		*(*Tu64)(unsafe.Pointer(p + 48)) += uint64((*TPmaWriter)(unsafe.Pointer(p)).FiBufEnd - (*TPmaWriter)(unsafe.Pointer(p)).FiBufStart)
	}
	*(*Ti64)(unsafe.Pointer(piEof)) = (*TPmaWriter)(unsafe.Pointer(p)).FiWriteOff + int64((*TPmaWriter)(unsafe.Pointer(p)).FiBufEnd)
	*(*Tu64)(unsafe.Pointer(pnSpill)) += (*TPmaWriter)(unsafe.Pointer(p)).FnPmaSpill
	Xsqlite3_free(tls, (*TPmaWriter)(unsafe.Pointer(p)).FaBuffer)
	rc = (*TPmaWriter)(unsafe.Pointer(p)).FeFWErr
	*(*[56]byte)(unsafe.Pointer(p)) = [56]byte{}
	return rc
}

func _vdbePmaWriterInit(tls *libc.TLS, pFd uintptr, p uintptr, nBuf int32, iStart Ti64) {
	var v1 int32
	*(*[56]byte)(unsafe.Pointer(p)) = [56]byte{}
	(*TPmaWriter)(unsafe.Pointer(p)).FaBuffer = _sqlite3Malloc(tls, uint64(nBuf))
	if !((*TPmaWriter)(unsafe.Pointer(p)).FaBuffer != 0) {
		(*TPmaWriter)(unsafe.Pointer(p)).FeFWErr = int32(SQLITE_NOMEM)
	} else {
		v1 = int32(iStart % int64(nBuf))
		(*TPmaWriter)(unsafe.Pointer(p)).FiBufStart = v1
		(*TPmaWriter)(unsafe.Pointer(p)).FiBufEnd = v1
		(*TPmaWriter)(unsafe.Pointer(p)).FiWriteOff = iStart - int64((*TPmaWriter)(unsafe.Pointer(p)).FiBufStart)
		(*TPmaWriter)(unsafe.Pointer(p)).FnBuffer = nBuf
		(*TPmaWriter)(unsafe.Pointer(p)).FpFd = pFd
	}
}

func _vdbeSorterSort(tls *libc.TLS, pTask uintptr, pList uintptr) (r int32) {
	bp := tls.Alloc(512)
	defer tls.Free(512)
	var i, rc int32
	var p, pNext, v3 uintptr
	var _ [64]uintptr
	rc = _vdbeSortAllocUnpacked(tls, pTask)
	if rc != SQLITE_OK {
		return rc
	}
	p = (*TSorterList)(unsafe.Pointer(pList)).FpList
	(*TSortSubtask)(unsafe.Pointer(pTask)).FxCompare = _vdbeSorterGetCompare(tls, (*TSortSubtask)(unsafe.Pointer(pTask)).FpSorter)
	*(*[512]byte)(unsafe.Pointer(bp)) = [512]byte{}
	for p != 0 {
		if (*TSorterList)(unsafe.Pointer(pList)).FaMemory != 0 {
			if p == (*TSorterList)(unsafe.Pointer(pList)).FaMemory {
				pNext = uintptr(0)
			} else {
				pNext = (*TSorterList)(unsafe.Pointer(pList)).FaMemory + uintptr(*(*int32)(unsafe.Pointer(&(*TSorterRecord)(unsafe.Pointer(p)).Fu)))
			}
		} else {
			pNext = *(*uintptr)(unsafe.Pointer(p + 8))
		}
		*(*uintptr)(unsafe.Pointer(p + 8)) = uintptr(0)
		i = 0
		for {
			if !((*(*[64]uintptr)(unsafe.Pointer(bp)))[i] != 0) {
				break
			}
			p = _vdbeSorterMerge(tls, pTask, p, (*(*[64]uintptr)(unsafe.Pointer(bp)))[i])
			(*(*[64]uintptr)(unsafe.Pointer(bp)))[i] = uintptr(0)
			goto _1
		_1:
			;
			i = i + 1
		}
		(*(*[64]uintptr)(unsafe.Pointer(bp)))[i] = p
		p = pNext
	}
	p = uintptr(0)
	i = 0
	for {
		if !(i < int32(uint64(512)/uint64(8))) {
			break
		}
		if (*(*[64]uintptr)(unsafe.Pointer(bp)))[i] == 0 {
			goto _2
		}
		if p != 0 {
			v3 = _vdbeSorterMerge(tls, pTask, p, (*(*[64]uintptr)(unsafe.Pointer(bp)))[i])
		} else {
			v3 = (*(*[64]uintptr)(unsafe.Pointer(bp)))[i]
		}
		p = v3
		goto _2
	_2:
		;
		i = i + 1
	}
	(*TSorterList)(unsafe.Pointer(pList)).FpList = p
	return int32((*TUnpackedRecord)(unsafe.Pointer((*TSortSubtask)(unsafe.Pointer(pTask)).FpUnpacked)).FerrCode)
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
	libc.Xmemset(tls, p, 0, uint64(nByte))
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
	libc.Xmemcpy(tls, aLeft, aTmp, uint64(2)*uint64(iOut))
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

func _constraintCompatibleWithOuterJoin(tls *libc.TLS, pTerm uintptr, pSrc uintptr) (r int32) {
	if !((*TExpr)(unsafe.Pointer((*TWhereTerm)(unsafe.Pointer(pTerm)).FpExpr)).Fflags&uint32(3) != uint32(0)) || *(*int32)(unsafe.Pointer((*TWhereTerm)(unsafe.Pointer(pTerm)).FpExpr + 52)) != (*TSrcItem)(unsafe.Pointer(pSrc)).FiCursor {
		return 0
	}
	if int32((*TSrcItem)(unsafe.Pointer(pSrc)).Ffg.Fjointype)&int32(24) != 0 && (*TExpr)(unsafe.Pointer((*TWhereTerm)(unsafe.Pointer(pTerm)).FpExpr)).Fflags&uint32(2) != 0 {
		return 0
	}
	return int32(1)
}

func _fetchPayload(tls *libc.TLS, pCur uintptr, pAmt unsafe.Pointer) (r uintptr) {
	var amt, v1 int32
	amt = int32((*TBtCursor)(unsafe.Pointer(pCur)).Finfo.FnLocal)
	if amt > int32(int64((*TMemPage)(unsafe.Pointer((*TBtCursor)(unsafe.Pointer(pCur)).FpPage)).FaDataEnd)-int64((*TBtCursor)(unsafe.Pointer(pCur)).Finfo.FpPayload)) {
		if 0 > int32(int64((*TMemPage)(unsafe.Pointer((*TBtCursor)(unsafe.Pointer(pCur)).FpPage)).FaDataEnd)-int64((*TBtCursor)(unsafe.Pointer(pCur)).Finfo.FpPayload)) {
			v1 = 0
		} else {
			v1 = int32(int64((*TMemPage)(unsafe.Pointer((*TBtCursor)(unsafe.Pointer(pCur)).FpPage)).FaDataEnd) - int64((*TBtCursor)(unsafe.Pointer(pCur)).Finfo.FpPayload))
		}
		amt = v1
	}
	*(*Tu32)(pAmt) = uint32(amt)
	return (*TBtCursor)(unsafe.Pointer(pCur)).Finfo.FpPayload
}

func _findCompatibleInRhsSubrtn(tls *libc.TLS, pParse uintptr, pExpr uintptr, pNewSig uintptr) (r int32) {
	var pEnd, pOp, pSig, v uintptr
	if pNewSig == 0 {
		return 0
	}
	if int32((*TParse)(unsafe.Pointer(pParse)).FmSubrtnSig)&(int32(1)<<((*TSubrtnSig)(unsafe.Pointer(pNewSig)).FselId&7)) == 0 {
		return 0
	}
	v = (*TParse)(unsafe.Pointer(pParse)).FpVdbe
	pOp = _sqlite3VdbeGetOp(tls, v, int32(1))
	pEnd = _sqlite3VdbeGetLastOp(tls, v)
	for {
		if !(pOp < pEnd) {
			break
		}
		if int32((*TVdbeOp)(unsafe.Pointer(pOp)).Fp4type) != -int32(16) {
			goto _1
		}
		pSig = *(*uintptr)(unsafe.Pointer(pOp + 16))
		if !((*TSubrtnSig)(unsafe.Pointer(pSig)).FbComplete != 0) {
			goto _1
		}
		if (*TSubrtnSig)(unsafe.Pointer(pNewSig)).FselId != (*TSubrtnSig)(unsafe.Pointer(pSig)).FselId {
			goto _1
		}
		if libc.Xstrcmp(tls, (*TSubrtnSig)(unsafe.Pointer(pNewSig)).FzAff, (*TSubrtnSig)(unsafe.Pointer(pSig)).FzAff) != 0 {
			goto _1
		}
		(*(*struct {
			FiAddr     int32
			FregReturn int32
		})(unsafe.Pointer(pExpr + 64))).FiAddr = (*TSubrtnSig)(unsafe.Pointer(pSig)).FiAddr
		(*(*struct {
			FiAddr     int32
			FregReturn int32
		})(unsafe.Pointer(pExpr + 64))).FregReturn = (*TSubrtnSig)(unsafe.Pointer(pSig)).FregReturn
		(*TExpr)(unsafe.Pointer(pExpr)).FiTable = (*TSubrtnSig)(unsafe.Pointer(pSig)).FiTable
		*(*Tu32)(unsafe.Pointer(pExpr + 4)) |= uint32(33554432)
		return int32(1)
		goto _1
	_1:
		;
		pOp += 24
	}
	return 0
}

func _fts5ApiColumnSize(tls *libc.TLS, pCtx uintptr, iCol int32, pnToken uintptr) (r int32) {
	var i, i1, i2, n, rc int32
	var iRowid Ti64
	var pConfig, pCsr, pTab, z uintptr
	pCsr = pCtx
	pTab = (*TFts5Cursor)(unsafe.Pointer(pCsr)).Fbase.FpVtab
	pConfig = (*TFts5FullTable)(unsafe.Pointer(pTab)).Fp.FpConfig
	rc = SQLITE_OK
	if (*TFts5Cursor)(unsafe.Pointer(pCsr)).Fcsrflags&4 != 0 {
		if (*TFts5Config)(unsafe.Pointer(pConfig)).FbColumnsize != 0 {
			iRowid = _fts5CursorRowid(tls, pCsr)
			rc = _sqlite3Fts5StorageDocsize(tls, (*TFts5FullTable)(unsafe.Pointer(pTab)).FpStorage, iRowid, (*TFts5Cursor)(unsafe.Pointer(pCsr)).FaColumnSize)
		} else {
			if !((*TFts5Config)(unsafe.Pointer(pConfig)).FzContent != 0) || (*TFts5Config)(unsafe.Pointer(pConfig)).FeContent == 3 {
				i = 0
				for {
					if !(i < (*TFts5Config)(unsafe.Pointer(pConfig)).FnCol) {
						break
					}
					if int32(*(*Tu8)(unsafe.Pointer((*TFts5Config)(unsafe.Pointer(pConfig)).FabUnindexed + uintptr(i)))) == 0 {
						*(*int32)(unsafe.Pointer((*TFts5Cursor)(unsafe.Pointer(pCsr)).FaColumnSize + uintptr(i)*4)) = -int32(1)
					}
					goto _1
				_1:
					;
					i = i + 1
				}
			} else {
				rc = _fts5SeekCursor(tls, pCsr, 0)
				i1 = 0
				for {
					if !(rc == SQLITE_OK && i1 < (*TFts5Config)(unsafe.Pointer(pConfig)).FnCol) {
						break
					}
					if int32(*(*Tu8)(unsafe.Pointer((*TFts5Config)(unsafe.Pointer(pConfig)).FabUnindexed + uintptr(i1)))) == 0 {
						z = uintptr(0)
						n = 0
						*(*int32)(unsafe.Pointer((*TFts5Cursor)(unsafe.Pointer(pCsr)).FaColumnSize + uintptr(i1)*4)) = 0
						rc = _fts5TextFromStmt(tls, pConfig, (*TFts5Cursor)(unsafe.Pointer(pCsr)).FpStmt, i1, unsafe.Pointer(&z), unsafe.Pointer(&n))
						if rc == SQLITE_OK {
							rc = _sqlite3Fts5Tokenize(tls, pConfig, int32(FTS5_TOKENIZE_AUX), z, n, (*TFts5Cursor)(unsafe.Pointer(pCsr)).FaColumnSize+uintptr(i1)*4, __ccgo_fp(_fts5ColumnSizeCb))
						}
						_sqlite3Fts5ClearLocale(tls, pConfig)
					}
					goto _2
				_2:
					;
					i1 = i1 + 1
				}
			}
		}
		*(*int32)(unsafe.Pointer(pCsr + 80)) &= int32(-5)
	}
	if iCol < 0 {
		*(*int32)(unsafe.Pointer(pnToken)) = 0
		i2 = 0
		for {
			if !(i2 < (*TFts5Config)(unsafe.Pointer(pConfig)).FnCol) {
				break
			}
			*(*int32)(unsafe.Pointer(pnToken)) += *(*int32)(unsafe.Pointer((*TFts5Cursor)(unsafe.Pointer(pCsr)).FaColumnSize + uintptr(i2)*4))
			goto _3
		_3:
			;
			i2 = i2 + 1
		}
	} else {
		if iCol < (*TFts5Config)(unsafe.Pointer(pConfig)).FnCol {
			*(*int32)(unsafe.Pointer(pnToken)) = *(*int32)(unsafe.Pointer((*TFts5Cursor)(unsafe.Pointer(pCsr)).FaColumnSize + uintptr(iCol)*4))
		} else {
			*(*int32)(unsafe.Pointer(pnToken)) = 0
			rc = int32(SQLITE_RANGE)
		}
	}
	return rc
}

func _fts5ApiPhraseFirstColumn(tls *libc.TLS, pCtx uintptr, iPhrase int32, pIter uintptr, piCol uintptr) (r int32) {
	var i1, n, n1, rc, v1 int32
	var pConfig, pCsr, pSorter, v2 uintptr
	rc = SQLITE_OK
	pCsr = pCtx
	pConfig = (*TFts5Table)(unsafe.Pointer((*TFts5Cursor)(unsafe.Pointer(pCsr)).Fbase.FpVtab)).FpConfig
	if (*TFts5Config)(unsafe.Pointer(pConfig)).FeDetail == 2 {
		pSorter = (*TFts5Cursor)(unsafe.Pointer(pCsr)).FpSorter
		if iPhrase < 0 || iPhrase >= _sqlite3Fts5ExprPhraseCount(tls, (*TFts5Cursor)(unsafe.Pointer(pCsr)).FpExpr) {
			rc = int32(SQLITE_RANGE)
		} else {
			if pSorter != 0 {
				if iPhrase == 0 {
					v1 = 0
				} else {
					v1 = *(*int32)(unsafe.Pointer(pSorter + 28 + uintptr(iPhrase-1)*4))
				}
				i1 = v1
				n = *(*int32)(unsafe.Pointer(pSorter + 28 + uintptr(iPhrase)*4)) - i1
				(*TFts5PhraseIter)(unsafe.Pointer(pIter)).Fa = (*TFts5Sorter)(unsafe.Pointer(pSorter)).FaPoslist + uintptr(i1)
			} else {
				rc = _sqlite3Fts5ExprPhraseCollist(tls, (*TFts5Cursor)(unsafe.Pointer(pCsr)).FpExpr, iPhrase, unsafe.Pointer(pIter), unsafe.Pointer(&n))
			}
			if rc == SQLITE_OK {
				if (*TFts5PhraseIter)(unsafe.Pointer(pIter)).Fa != 0 {
					v2 = (*TFts5PhraseIter)(unsafe.Pointer(pIter)).Fa + uintptr(n)
				} else {
					v2 = uintptr(0)
				}
				(*TFts5PhraseIter)(unsafe.Pointer(pIter)).Fb = v2
				*(*int32)(unsafe.Pointer(piCol)) = 0
				_fts5ApiPhraseNextColumn(tls, pCtx, pIter, piCol)
			}
		}
	} else {
		rc = _fts5CsrPoslist(tls, pCsr, iPhrase, unsafe.Pointer(pIter), unsafe.Pointer(&n1))
		if rc == SQLITE_OK {
			if (*TFts5PhraseIter)(unsafe.Pointer(pIter)).Fa != 0 {
				v2 = (*TFts5PhraseIter)(unsafe.Pointer(pIter)).Fa + uintptr(n1)
			} else {
				v2 = uintptr(0)
			}
			(*TFts5PhraseIter)(unsafe.Pointer(pIter)).Fb = v2
			if n1 <= 0 {
				*(*int32)(unsafe.Pointer(piCol)) = -int32(1)
			} else {
				if int32(*(*uint8)(unsafe.Pointer((*TFts5PhraseIter)(unsafe.Pointer(pIter)).Fa))) == 1 {
					*(*uintptr)(unsafe.Pointer(pIter)) += uintptr(int32(1) + _sqlite3Fts5GetVarint32(tls, (*TFts5PhraseIter)(unsafe.Pointer(pIter)).Fa+1, unsafe.Pointer(piCol)))
				} else {
					*(*int32)(unsafe.Pointer(piCol)) = 0
				}
			}
		}
	}
	return rc
}

func _fts5CacheInstArray(tls *libc.TLS, pCsr uintptr) (r int32) {
	var a, aInst, aIter uintptr
	var i, iBest, n, nCol, nInst, nIter, nNewSize, rc, v3 int32
	var nByte Tsqlite3_int64
	rc = SQLITE_OK
	nCol = (*TFts5Config)(unsafe.Pointer((*TFts5Table)(unsafe.Pointer((*TFts5Cursor)(unsafe.Pointer(pCsr)).Fbase.FpVtab)).FpConfig)).FnCol
	nIter = _sqlite3Fts5ExprPhraseCount(tls, (*TFts5Cursor)(unsafe.Pointer(pCsr)).FpExpr)
	if (*TFts5Cursor)(unsafe.Pointer(pCsr)).FaInstIter == 0 {
		nByte = int64(uint64(32) * uint64(nIter))
		(*TFts5Cursor)(unsafe.Pointer(pCsr)).FaInstIter = _sqlite3Fts5MallocZero(tls, unsafe.Pointer(&rc), nByte)
	}
	aIter = (*TFts5Cursor)(unsafe.Pointer(pCsr)).FaInstIter
	if aIter != 0 {
		nInst = 0
		i = 0
		for {
			if !(i < nIter && rc == SQLITE_OK) {
				break
			}
			rc = _fts5CsrPoslist(tls, pCsr, i, unsafe.Pointer(&a), unsafe.Pointer(&n))
			if rc == SQLITE_OK {
				_sqlite3Fts5PoslistReaderInit(tls, a, n, aIter+uintptr(i)*32)
			}
			goto _1
		_1:
			;
			i = i + 1
		}
		if rc == SQLITE_OK {
			for int32(1) != 0 {
				iBest = -int32(1)
				i = 0
				for {
					if !(i < nIter) {
						break
					}
					if int32((*(*TFts5PoslistReader)(unsafe.Pointer(aIter + uintptr(i)*32))).FbEof) == 0 && (iBest < 0 || (*(*TFts5PoslistReader)(unsafe.Pointer(aIter + uintptr(i)*32))).FiPos < (*(*TFts5PoslistReader)(unsafe.Pointer(aIter + uintptr(iBest)*32))).FiPos) {
						iBest = i
					}
					goto _2
				_2:
					;
					i = i + 1
				}
				if iBest < 0 {
					break
				}
				nInst = nInst + 1
				if nInst >= (*TFts5Cursor)(unsafe.Pointer(pCsr)).FnInstAlloc {
					if (*TFts5Cursor)(unsafe.Pointer(pCsr)).FnInstAlloc != 0 {
						v3 = (*TFts5Cursor)(unsafe.Pointer(pCsr)).FnInstAlloc * 2
					} else {
						v3 = int32(32)
					}
					nNewSize = v3
					aInst = Xsqlite3_realloc64(tls, (*TFts5Cursor)(unsafe.Pointer(pCsr)).FaInst, uint64(uint64(nNewSize)*4*3))
					if aInst != 0 {
						(*TFts5Cursor)(unsafe.Pointer(pCsr)).FaInst = aInst
						(*TFts5Cursor)(unsafe.Pointer(pCsr)).FnInstAlloc = nNewSize
					} else {
						nInst = nInst - 1
						rc = int32(SQLITE_NOMEM)
						break
					}
				}
				aInst = (*TFts5Cursor)(unsafe.Pointer(pCsr)).FaInst + uintptr(int32(3)*(nInst-1))*4
				*(*int32)(unsafe.Pointer(aInst)) = iBest
				*(*int32)(unsafe.Pointer(aInst + 1*4)) = int32((*(*TFts5PoslistReader)(unsafe.Pointer(aIter + uintptr(iBest)*32))).FiPos >> int32(32) & int64(2147483647))
				*(*int32)(unsafe.Pointer(aInst + 2*4)) = int32((*(*TFts5PoslistReader)(unsafe.Pointer(aIter + uintptr(iBest)*32))).FiPos & int64(2147483647))
				if *(*int32)(unsafe.Pointer(aInst + 1*4)) >= nCol {
					rc = int32(267)
					break
				}
				_sqlite3Fts5PoslistReaderNext(tls, aIter+uintptr(iBest)*32)
			}
		}
		(*TFts5Cursor)(unsafe.Pointer(pCsr)).FnInstCount = nInst
		*(*int32)(unsafe.Pointer(pCsr + 80)) &= int32(-9)
	}
	return rc
}

func _fts5ConfigSetEnum(tls *libc.TLS, aEnum unsafe.Pointer, zEnum uintptr, peVal uintptr) (r int32) {
	var i, iVal, nEnum, v2 int32
	nEnum = int32(libc.Xstrlen(tls, zEnum))
	iVal = -int32(1)
	i = 0
	for {
		if !(*(*uintptr)(unsafe.Add(aEnum, uintptr(i)*16)) != 0) {
			break
		}
		if Xsqlite3_strnicmp(tls, *(*uintptr)(unsafe.Add(aEnum, uintptr(i)*16)), zEnum, nEnum) == 0 {
			if iVal >= 0 {
				return int32(SQLITE_ERROR)
			}
			iVal = *(*int32)(unsafe.Add(unsafe.Add(aEnum, uintptr(i)*16), 8))
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	*(*int32)(unsafe.Pointer(peVal)) = iVal
	if iVal < 0 {
		v2 = int32(SQLITE_ERROR)
	} else {
		v2 = SQLITE_OK
	}
	return v2
}

func _fts5ExprNearTest(tls *libc.TLS, pRc unsafe.Pointer, pExpr uintptr, pNode uintptr) (r int32) {
	var bMatch, i, rc int32
	var pIter, pIter1, pNear, pPhrase, pPhrase1, pTerm uintptr
	pNear = (*TFts5ExprNode)(unsafe.Pointer(pNode)).FpNear
	rc = *(*int32)(pRc)
	if (*TFts5Config)(unsafe.Pointer((*TFts5Expr)(unsafe.Pointer(pExpr)).FpConfig)).FeDetail != FTS5_DETAIL_FULL {
		pPhrase = *(*uintptr)(unsafe.Pointer(pNear + 24))
		(*TFts5ExprPhrase)(unsafe.Pointer(pPhrase)).Fposlist.Fn = 0
		pTerm = pPhrase + 32
		for {
			if !(pTerm != 0) {
				break
			}
			pIter = (*TFts5ExprTerm)(unsafe.Pointer(pTerm)).FpIter
			if int32((*TFts5IndexIter)(unsafe.Pointer(pIter)).FbEof) == 0 {
				if (*TFts5IndexIter)(unsafe.Pointer(pIter)).FiRowid == (*TFts5ExprNode)(unsafe.Pointer(pNode)).FiRowid && (*TFts5IndexIter)(unsafe.Pointer(pIter)).FnData > 0 {
					(*TFts5ExprPhrase)(unsafe.Pointer(pPhrase)).Fposlist.Fn = int32(1)
				}
			}
			goto _1
		_1:
			;
			pTerm = (*TFts5ExprTerm)(unsafe.Pointer(pTerm)).FpSynonym
		}
		return (*TFts5ExprPhrase)(unsafe.Pointer(pPhrase)).Fposlist.Fn
	} else {
		i = 0
		for {
			if !(rc == SQLITE_OK && i < (*TFts5ExprNearset)(unsafe.Pointer(pNear)).FnPhrase) {
				break
			}
			pPhrase1 = *(*uintptr)(unsafe.Pointer(pNear + 24 + uintptr(i)*8))
			if (*TFts5ExprPhrase)(unsafe.Pointer(pPhrase1)).FnTerm > 1 || (*(*TFts5ExprTerm)(unsafe.Pointer(pPhrase1 + 32))).FpSynonym != 0 || (*TFts5ExprNearset)(unsafe.Pointer(pNear)).FpColset != 0 || (*(*TFts5ExprTerm)(unsafe.Pointer(pPhrase1 + 32))).FbFirst != 0 {
				bMatch = 0
				rc = _fts5ExprPhraseIsMatch(tls, pNode, pPhrase1, unsafe.Pointer(&bMatch))
				if bMatch == 0 {
					break
				}
			} else {
				pIter1 = (*(*TFts5ExprTerm)(unsafe.Pointer(pPhrase1 + 32))).FpIter
				_sqlite3Fts5BufferSet(tls, unsafe.Pointer(&rc), pPhrase1+8, (*TFts5IndexIter)(unsafe.Pointer(pIter1)).FnData, (*TFts5IndexIter)(unsafe.Pointer(pIter1)).FpData)
			}
			goto _2
		_2:
			;
			i = i + 1
		}
		*(*int32)(pRc) = rc
		if i == (*TFts5ExprNearset)(unsafe.Pointer(pNear)).FnPhrase && (i == 1 || _fts5ExprNearIsMatch(tls, pRc, pNear) != 0) {
			return int32(1)
		}
		return 0
	}
	return r
}

func _fts5IterSetOutputsTokendata(tls *libc.TLS, pIter uintptr) {
	var aNew, p, p1, pReader, pT uintptr
	var eDetail, iMin, ii, nByte, nHit, nReader, v3 int32
	var iMinPos, iPrev, iRowid, nNew Ti64
	nHit = 0
	iRowid = int64(-9223372036854775808)
	iMin = 0
	pT = (*TFts5Iter)(unsafe.Pointer(pIter)).FpTokenDataIter
	(*TFts5Iter)(unsafe.Pointer(pIter)).Fbase.FnData = 0
	(*TFts5Iter)(unsafe.Pointer(pIter)).Fbase.FpData = uintptr(0)
	ii = 0
	for {
		if !(int64(ii) < (*TFts5TokenDataIter)(unsafe.Pointer(pT)).FnIter) {
			break
		}
		p = *(*uintptr)(unsafe.Pointer(pT + 72 + uintptr(ii)*8))
		if int32((*TFts5Iter)(unsafe.Pointer(p)).Fbase.FbEof) == 0 {
			if nHit == 0 || (*TFts5Iter)(unsafe.Pointer(p)).Fbase.FiRowid < iRowid {
				iRowid = (*TFts5Iter)(unsafe.Pointer(p)).Fbase.FiRowid
				nHit = int32(1)
				(*TFts5Iter)(unsafe.Pointer(pIter)).Fbase.FpData = (*TFts5Iter)(unsafe.Pointer(p)).Fbase.FpData
				(*TFts5Iter)(unsafe.Pointer(pIter)).Fbase.FnData = (*TFts5Iter)(unsafe.Pointer(p)).Fbase.FnData
				iMin = ii
			} else {
				if (*TFts5Iter)(unsafe.Pointer(p)).Fbase.FiRowid == iRowid {
					nHit = nHit + 1
				}
			}
		}
		goto _1
	_1:
		;
		ii = ii + 1
	}
	if nHit == 0 {
		(*TFts5Iter)(unsafe.Pointer(pIter)).Fbase.FbEof = uint8(1)
	} else {
		eDetail = (*TFts5Config)(unsafe.Pointer((*TFts5Index)(unsafe.Pointer((*TFts5Iter)(unsafe.Pointer(pIter)).FpIndex)).FpConfig)).FeDetail
		(*TFts5Iter)(unsafe.Pointer(pIter)).Fbase.FbEof = uint8(0)
		(*TFts5Iter)(unsafe.Pointer(pIter)).Fbase.FiRowid = iRowid
		if nHit == 1 && eDetail == FTS5_DETAIL_FULL {
			_fts5TokendataIterAppendMap(tls, (*TFts5Iter)(unsafe.Pointer(pIter)).FpIndex, pT, iMin, 0, iRowid, int64(-int32(1)))
		} else {
			if nHit > 1 && eDetail != 1 {
				nReader = 0
				nByte = 0
				iPrev = 0
				if (*TFts5TokenDataIter)(unsafe.Pointer(pT)).FaPoslistReader == 0 {
					(*TFts5TokenDataIter)(unsafe.Pointer(pT)).FaPoslistReader = _sqlite3Fts5MallocZero(tls, unsafe.Pointer((*TFts5Iter)(unsafe.Pointer(pIter)).FpIndex+60), int64(uint64((*TFts5TokenDataIter)(unsafe.Pointer(pT)).FnIter)*uint64(36)))
					if (*TFts5TokenDataIter)(unsafe.Pointer(pT)).FaPoslistReader == 0 {
						return
					}
					(*TFts5TokenDataIter)(unsafe.Pointer(pT)).FaPoslistToIter = (*TFts5TokenDataIter)(unsafe.Pointer(pT)).FaPoslistReader + uintptr((*TFts5TokenDataIter)(unsafe.Pointer(pT)).FnIter)*32
				}
				ii = 0
				for {
					if !(int64(ii) < (*TFts5TokenDataIter)(unsafe.Pointer(pT)).FnIter) {
						break
					}
					p1 = *(*uintptr)(unsafe.Pointer(pT + 72 + uintptr(ii)*8))
					if iRowid == (*TFts5Iter)(unsafe.Pointer(p1)).Fbase.FiRowid {
						*(*int32)(unsafe.Pointer((*TFts5TokenDataIter)(unsafe.Pointer(pT)).FaPoslistToIter + uintptr(nReader)*4)) = ii
						v3 = nReader
						nReader = nReader + 1
						_sqlite3Fts5PoslistReaderInit(tls, (*TFts5Iter)(unsafe.Pointer(p1)).Fbase.FpData, (*TFts5Iter)(unsafe.Pointer(p1)).Fbase.FnData, (*TFts5TokenDataIter)(unsafe.Pointer(pT)).FaPoslistReader+uintptr(v3)*32)
						nByte = nByte + (*TFts5Iter)(unsafe.Pointer(p1)).Fbase.FnData
					}
					goto _2
				_2:
					;
					ii = ii + 1
				}
				if uint32((*TFts5Buffer)(unsafe.Pointer(pIter+40)).Fn)+uint32(nByte+nHit*int32(10)) <= uint32((*TFts5Buffer)(unsafe.Pointer(pIter+40)).FnSpace) {
					v3 = 0
				} else {
					v3 = _sqlite3Fts5BufferSize(tls, unsafe.Pointer((*TFts5Iter)(unsafe.Pointer(pIter)).FpIndex+60), unsafe.Pointer(pIter+40), uint32(nByte+nHit*10+(*TFts5Buffer)(unsafe.Pointer(pIter+40)).Fn))
				}
				if v3 != 0 {
					return
				}
				if eDetail == FTS5_DETAIL_FULL && (*TFts5TokenDataIter)(unsafe.Pointer(pT)).FnMapAlloc < (*TFts5TokenDataIter)(unsafe.Pointer(pT)).FnMap+int64(nByte) {
					nNew = ((*TFts5TokenDataIter)(unsafe.Pointer(pT)).FnMapAlloc + int64(nByte)) * 2
					aNew = Xsqlite3_realloc64(tls, (*TFts5TokenDataIter)(unsafe.Pointer(pT)).FaMap, uint64(nNew)*24)
					if aNew == 0 {
						(*TFts5Index)(unsafe.Pointer((*TFts5Iter)(unsafe.Pointer(pIter)).FpIndex)).Frc = int32(SQLITE_NOMEM)
						return
					}
					(*TFts5TokenDataIter)(unsafe.Pointer(pT)).FaMap = aNew
					(*TFts5TokenDataIter)(unsafe.Pointer(pT)).FnMapAlloc = nNew
				}
				(*TFts5Iter)(unsafe.Pointer(pIter)).Fposlist.Fn = 0
				for int32(1) != 0 {
					iMinPos = int64(9223372036854775807)
					iMin = 0
					ii = 0
					for {
						if !(ii < nReader) {
							break
						}
						pReader = (*TFts5TokenDataIter)(unsafe.Pointer(pT)).FaPoslistReader + uintptr(ii)*32
						if int32((*TFts5PoslistReader)(unsafe.Pointer(pReader)).FbEof) == 0 {
							if (*TFts5PoslistReader)(unsafe.Pointer(pReader)).FiPos < iMinPos {
								iMinPos = (*TFts5PoslistReader)(unsafe.Pointer(pReader)).FiPos
								iMin = ii
							}
						}
						goto _5
					_5:
						;
						ii = ii + 1
					}
					if iMinPos == int64(9223372036854775807) {
						break
					}
					_sqlite3Fts5PoslistSafeAppend(tls, unsafe.Pointer(pIter+40), unsafe.Pointer(&iPrev), iMinPos)
					_sqlite3Fts5PoslistReaderNext(tls, (*TFts5TokenDataIter)(unsafe.Pointer(pT)).FaPoslistReader+uintptr(iMin)*32)
					if eDetail == FTS5_DETAIL_FULL {
						(*(*TFts5TokenDataMap)(unsafe.Pointer((*TFts5TokenDataIter)(unsafe.Pointer(pT)).FaMap + uintptr((*TFts5TokenDataIter)(unsafe.Pointer(pT)).FnMap)*24))).FiPos = iMinPos
						(*(*TFts5TokenDataMap)(unsafe.Pointer((*TFts5TokenDataIter)(unsafe.Pointer(pT)).FaMap + uintptr((*TFts5TokenDataIter)(unsafe.Pointer(pT)).FnMap)*24))).FiIter = *(*int32)(unsafe.Pointer((*TFts5TokenDataIter)(unsafe.Pointer(pT)).FaPoslistToIter + uintptr(iMin)*4))
						(*(*TFts5TokenDataMap)(unsafe.Pointer((*TFts5TokenDataIter)(unsafe.Pointer(pT)).FaMap + uintptr((*TFts5TokenDataIter)(unsafe.Pointer(pT)).FnMap)*24))).FiRowid = iRowid
						(*TFts5TokenDataIter)(unsafe.Pointer(pT)).FnMap = (*TFts5TokenDataIter)(unsafe.Pointer(pT)).FnMap + 1
					}
				}
				(*TFts5Iter)(unsafe.Pointer(pIter)).Fbase.FpData = (*TFts5Iter)(unsafe.Pointer(pIter)).Fposlist.Fp
				(*TFts5Iter)(unsafe.Pointer(pIter)).Fbase.FnData = (*TFts5Iter)(unsafe.Pointer(pIter)).Fposlist.Fn
			}
		}
	}
}

func _fts5ParsePhraseToAnd(tls *libc.TLS, pParse unsafe.Pointer, pNear uintptr) (r uintptr) {
	var ii, nByte, nTerm, v2 int32
	var p, pPhrase, pRet, pTo uintptr
	var v3 unsafe.Pointer
	nTerm = (*TFts5ExprPhrase)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pNear + 24)))).FnTerm
	nByte = int32(uint64(48) + uint64(nTerm+int32(1))*uint64(8))
	pRet = _sqlite3Fts5MallocZero(tls, unsafe.Add(pParse, 16), int64(nByte))
	if pRet != 0 {
		(*TFts5ExprNode)(unsafe.Pointer(pRet)).FeType = int32(FTS5_AND)
		(*TFts5ExprNode)(unsafe.Pointer(pRet)).FnChild = nTerm
		(*TFts5ExprNode)(unsafe.Pointer(pRet)).FiHeight = int32(1)
		_fts5ExprAssignXNext(tls, pRet)
		*(*int32)(unsafe.Add(pParse, 20)) = *(*int32)(unsafe.Add(pParse, 20)) - 1
		ii = 0
		for {
			if !(ii < nTerm) {
				break
			}
			pPhrase = _sqlite3Fts5MallocZero(tls, unsafe.Add(pParse, 16), int64(72))
			if pPhrase != 0 {
				if _parseGrowPhraseArray(tls, pParse) != 0 {
					_fts5ExprPhraseFree(tls, pPhrase)
				} else {
					p = *(*uintptr)(unsafe.Pointer(pNear + 24)) + 32 + uintptr(ii)*40
					pTo = pPhrase + 32
					v3 = unsafe.Add(pParse, 20)
					v2 = *(*int32)(v3)
					*(*int32)(v3) = *(*int32)(v3) + 1
					*(*uintptr)(unsafe.Pointer(*(*uintptr)(unsafe.Add(pParse, 24)) + uintptr(v2)*8)) = pPhrase
					(*TFts5ExprPhrase)(unsafe.Pointer(pPhrase)).FnTerm = int32(1)
					(*TFts5ExprTerm)(unsafe.Pointer(pTo)).FpTerm = _sqlite3Fts5Strndup(tls, unsafe.Add(pParse, 16), (*TFts5ExprTerm)(unsafe.Pointer(p)).FpTerm, (*TFts5ExprTerm)(unsafe.Pointer(p)).FnFullTerm)
					(*TFts5ExprTerm)(unsafe.Pointer(pTo)).FnQueryTerm = (*TFts5ExprTerm)(unsafe.Pointer(p)).FnQueryTerm
					(*TFts5ExprTerm)(unsafe.Pointer(pTo)).FnFullTerm = (*TFts5ExprTerm)(unsafe.Pointer(p)).FnFullTerm
					*(*uintptr)(unsafe.Pointer(pRet + 48 + uintptr(ii)*8)) = _sqlite3Fts5ParseNode(tls, pParse, int32(FTS5_STRING), uintptr(0), uintptr(0), _sqlite3Fts5ParseNearset(tls, pParse, uintptr(0), pPhrase))
				}
			}
			goto _1
		_1:
			;
			ii = ii + 1
		}
		if *(*int32)(unsafe.Add(pParse, 16)) != 0 {
			_sqlite3Fts5ParseNodeFree(tls, pRet)
			pRet = uintptr(0)
		} else {
			_sqlite3Fts5ParseNearsetFree(tls, pNear)
		}
	}
	return pRet
}

func _fts5StorageContentlessDelete(tls *libc.TLS, p uintptr, iDel Ti64) (r int32) {
	var aBlob, aCol, pLookup uintptr
	var iOrigin Ti64
	var ii, nBlob, rc, rc2 int32
	iOrigin = 0
	pLookup = uintptr(0)
	rc = SQLITE_OK
	rc = _fts5StorageLoadTotals(tls, p, int32(1))
	if rc != SQLITE_OK {
		return rc
	}
	rc = _fts5StorageGetStmt(tls, p, int32(FTS5_STMT_LOOKUP_DOCSIZE), unsafe.Pointer(&pLookup), uintptr(0))
	if rc == SQLITE_OK {
		Xsqlite3_bind_int64(tls, pLookup, int32(1), iDel)
		if int32(SQLITE_ROW) == Xsqlite3_step(tls, pLookup) {
			aCol = Xsqlite3_malloc64(tls, uint64(uint64((*TFts5Config)(unsafe.Pointer((*TFts5Storage)(unsafe.Pointer(p)).FpConfig)).FnCol)*4))
			if aCol == 0 {
				rc = int32(SQLITE_NOMEM)
			} else {
				aBlob = Xsqlite3_column_blob(tls, pLookup, 0)
				nBlob = Xsqlite3_column_bytes(tls, pLookup, 0)
				if _fts5StorageDecodeSizeArray(tls, aCol, (*TFts5Config)(unsafe.Pointer((*TFts5Storage)(unsafe.Pointer(p)).FpConfig)).FnCol, aBlob, nBlob) != 0 {
					rc = int32(267)
				} else {
					ii = 0
					for {
						if !(ii < (*TFts5Config)(unsafe.Pointer((*TFts5Storage)(unsafe.Pointer(p)).FpConfig)).FnCol) {
							break
						}
						*(*Ti64)(unsafe.Pointer((*TFts5Storage)(unsafe.Pointer(p)).FaTotalSize + uintptr(ii)*8)) -= int64(*(*int32)(unsafe.Pointer(aCol + uintptr(ii)*4)))
						goto _1
					_1:
						;
						ii = ii + 1
					}
				}
				Xsqlite3_free(tls, aCol)
			}
			iOrigin = int64(Xsqlite3_column_int(tls, pLookup, int32(1)))
		}
		rc2 = Xsqlite3_reset(tls, pLookup)
		if rc == SQLITE_OK {
			rc = rc2
		}
	}
	if rc == SQLITE_OK && iOrigin != 0 {
		rc = _sqlite3Fts5IndexContentlessDelete(tls, (*TFts5Storage)(unsafe.Pointer(p)).FpIndex, iOrigin, iDel)
		(*TFts5Storage)(unsafe.Pointer(p)).FnTotalRow = (*TFts5Storage)(unsafe.Pointer(p)).FnTotalRow - 1
	}
	return rc
}

func _fts5StorageDeleteFromIndex(tls *libc.TLS, p uintptr, iDel Ti64, apVal uintptr, bSaveRow int32) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var iCol, nLoc, nText, rc, rc2 int32
	var pConfig, pFree, pLoc, pSeek, pText, pVal, v2 uintptr
	var _ TFts5InsertCtx
	pConfig = (*TFts5Storage)(unsafe.Pointer(p)).FpConfig
	pSeek = uintptr(0)
	rc = SQLITE_OK
	if apVal == 0 {
		if (*TFts5Storage)(unsafe.Pointer(p)).FpSavedRow != 0 && bSaveRow != 0 {
			pSeek = (*TFts5Storage)(unsafe.Pointer(p)).FpSavedRow
			(*TFts5Storage)(unsafe.Pointer(p)).FpSavedRow = uintptr(0)
		} else {
			rc = _fts5StorageGetStmt(tls, p, int32(FTS5_STMT_LOOKUP)+bSaveRow, unsafe.Pointer(&pSeek), uintptr(0))
			if rc != SQLITE_OK {
				return rc
			}
			Xsqlite3_bind_int64(tls, pSeek, int32(1), iDel)
			if Xsqlite3_step(tls, pSeek) != 100 {
				return Xsqlite3_reset(tls, pSeek)
			}
		}
	}
	(*(*TFts5InsertCtx)(unsafe.Pointer(bp))).FpStorage = p
	(*(*TFts5InsertCtx)(unsafe.Pointer(bp))).FiCol = -int32(1)
	iCol = int32(1)
	for {
		if !(rc == SQLITE_OK && iCol <= (*TFts5Config)(unsafe.Pointer(pConfig)).FnCol) {
			break
		}
		if int32(*(*Tu8)(unsafe.Pointer((*TFts5Config)(unsafe.Pointer(pConfig)).FabUnindexed + uintptr(iCol-1)))) == 0 {
			pVal = uintptr(0)
			pFree = uintptr(0)
			pText = uintptr(0)
			nText = 0
			pLoc = uintptr(0)
			nLoc = 0
			if pSeek != 0 {
				pVal = Xsqlite3_column_value(tls, pSeek, iCol)
			} else {
				pVal = *(*uintptr)(unsafe.Pointer(apVal + uintptr(iCol-1)*8))
			}
			if (*TFts5Config)(unsafe.Pointer(pConfig)).FbLocale != 0 && _sqlite3Fts5IsLocaleValue(tls, pConfig, pVal) != 0 {
				rc = _sqlite3Fts5DecodeLocaleValue(tls, pVal, unsafe.Pointer(&pText), unsafe.Pointer(&nText), unsafe.Pointer(&pLoc), unsafe.Pointer(&nLoc))
			} else {
				if Xsqlite3_value_type(tls, pVal) != 3 {
					v2 = Xsqlite3_value_dup(tls, pVal)
					pVal = v2
					pFree = v2
					if pVal == 0 {
						rc = int32(SQLITE_NOMEM)
					}
				}
				if rc == SQLITE_OK {
					pText = Xsqlite3_value_text(tls, pVal)
					nText = Xsqlite3_value_bytes(tls, pVal)
					if (*TFts5Config)(unsafe.Pointer(pConfig)).FbLocale != 0 && pSeek != 0 {
						pLoc = Xsqlite3_column_text(tls, pSeek, iCol+(*TFts5Config)(unsafe.Pointer(pConfig)).FnCol)
						nLoc = Xsqlite3_column_bytes(tls, pSeek, iCol+(*TFts5Config)(unsafe.Pointer(pConfig)).FnCol)
					}
				}
			}
			if rc == SQLITE_OK {
				_sqlite3Fts5SetLocale(tls, pConfig, pLoc, nLoc)
				(*(*TFts5InsertCtx)(unsafe.Pointer(bp))).FszCol = 0
				rc = _sqlite3Fts5Tokenize(tls, pConfig, int32(FTS5_TOKENIZE_DOCUMENT), pText, nText, bp, __ccgo_fp(_fts5StorageInsertCallback))
				*(*Ti64)(unsafe.Pointer((*TFts5Storage)(unsafe.Pointer(p)).FaTotalSize + uintptr(iCol-1)*8)) -= int64((*(*TFts5InsertCtx)(unsafe.Pointer(bp))).FszCol)
				if rc == SQLITE_OK && *(*Ti64)(unsafe.Pointer((*TFts5Storage)(unsafe.Pointer(p)).FaTotalSize + uintptr(iCol-1)*8)) < 0 {
					rc = int32(267)
				}
				_sqlite3Fts5ClearLocale(tls, pConfig)
			}
			Xsqlite3_value_free(tls, pFree)
		}
		goto _1
	_1:
		;
		iCol = iCol + 1
	}
	if rc == SQLITE_OK && (*TFts5Storage)(unsafe.Pointer(p)).FnTotalRow < 1 {
		rc = int32(267)
	} else {
		(*TFts5Storage)(unsafe.Pointer(p)).FnTotalRow = (*TFts5Storage)(unsafe.Pointer(p)).FnTotalRow - 1
	}
	if rc == SQLITE_OK && bSaveRow != 0 {
		(*TFts5Storage)(unsafe.Pointer(p)).FpSavedRow = pSeek
	} else {
		rc2 = Xsqlite3_reset(tls, pSeek)
		if rc == SQLITE_OK {
			rc = rc2
		}
	}
	return rc
}

func _getCellInfo(tls *libc.TLS, pCur uintptr) {
	var v1 uintptr
	if int32((*TBtCursor)(unsafe.Pointer(pCur)).Finfo.FnSize) == 0 {
		v1 = pCur + 1
		*(*Tu8)(unsafe.Pointer(v1)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v1))) | int32(2))
		_btreeParseCell(tls, (*TBtCursor)(unsafe.Pointer(pCur)).FpPage, int32((*TBtCursor)(unsafe.Pointer(pCur)).Fix), pCur+48)
	} else {
	}
}

func _parseGrowPhraseArray(tls *libc.TLS, pParse unsafe.Pointer) (r int32) {
	var apNew uintptr
	var nByte Tsqlite3_int64
	if *(*int32)(unsafe.Add(pParse, 20))%8 == 0 {
		nByte = int64(uint64(8) * uint64(*(*int32)(unsafe.Add(pParse, 20))+int32(8)))
		apNew = Xsqlite3_realloc64(tls, *(*uintptr)(unsafe.Add(pParse, 24)), uint64(nByte))
		if apNew == 0 {
			*(*int32)(unsafe.Add(pParse, 16)) = int32(SQLITE_NOMEM)
			return int32(SQLITE_NOMEM)
		}
		*(*uintptr)(unsafe.Add(pParse, 24)) = apNew
	}
	return SQLITE_OK
}

func _rbuVfsShmLock(tls *libc.TLS, pFile uintptr, ofst int32, n int32, flags int32) (r int32) {
	var bCapture, rc int32
	var p, pRbu uintptr
	p = pFile
	pRbu = (*Trbu_file)(unsafe.Pointer(p)).FpRbu
	rc = SQLITE_OK
	if pRbu != 0 && ((*Tsqlite3rbu)(unsafe.Pointer(pRbu)).FeStage == 1 || (*Tsqlite3rbu)(unsafe.Pointer(pRbu)).FeStage == 2 || (*Tsqlite3rbu)(unsafe.Pointer(pRbu)).FeStage == 5) {
		if ofst == 1 && n == 1 {
			rc = int32(SQLITE_BUSY)
		}
	} else {
		bCapture = 0
		if pRbu != 0 && (*Tsqlite3rbu)(unsafe.Pointer(pRbu)).FeStage == 3 {
			bCapture = int32(1)
		}
		if bCapture == 0 || 0 == flags&1 {
			rc = (*(*func(*libc.TLS, uintptr, int32, int32, int32) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_io_methods)(unsafe.Pointer((*Tsqlite3_file)(unsafe.Pointer((*Trbu_file)(unsafe.Pointer(p)).FpReal)).FpMethods)).FxShmLock})))(tls, (*Trbu_file)(unsafe.Pointer(p)).FpReal, ofst, n, flags)
			if bCapture != 0 && rc == SQLITE_OK {
				*(*Tu32)(unsafe.Pointer(pRbu + 340)) |= uint32((int32(1)<<n - 1) << ofst)
			}
		}
	}
	return rc
}

func _rowSetEntryAlloc(tls *libc.TLS, p uintptr) (r uintptr) {
	var pNew, v1, v2 uintptr
	if int32((*TRowSet)(unsafe.Pointer(p)).FnFresh) == 0 {
		pNew = _sqlite3DbMallocRawNN(tls, (*TRowSet)(unsafe.Pointer(p)).Fdb, uint64(1016))
		if pNew == 0 {
			return uintptr(0)
		}
		(*TRowSetChunk)(unsafe.Pointer(pNew)).FpNextChunk = (*TRowSet)(unsafe.Pointer(p)).FpChunk
		(*TRowSet)(unsafe.Pointer(p)).FpChunk = pNew
		(*TRowSet)(unsafe.Pointer(p)).FpFresh = pNew + 8
		(*TRowSet)(unsafe.Pointer(p)).FnFresh = uint16(uint64(1016) / uint64(24))
	}
	(*TRowSet)(unsafe.Pointer(p)).FnFresh = (*TRowSet)(unsafe.Pointer(p)).FnFresh - 1
	v2 = p + 32
	v1 = *(*uintptr)(unsafe.Pointer(v2))
	*(*uintptr)(unsafe.Pointer(v2)) += 24
	return v1
}

func _sqlite3BitvecTestNotNull(tls *libc.TLS, p uintptr, i Tu32) (r int32) {
	var bin, h, v1 Tu32
	i = i - 1
	if i >= (*TBitvec)(unsafe.Pointer(p)).FiSize {
		return 0
	}
	for (*TBitvec)(unsafe.Pointer(p)).FiDivisor != 0 {
		bin = i / (*TBitvec)(unsafe.Pointer(p)).FiDivisor
		i = i % (*TBitvec)(unsafe.Pointer(p)).FiDivisor
		p = *(*uintptr)(unsafe.Pointer(p + 16 + uintptr(bin)*8))
		if !(p != 0) {
			return 0
		}
	}
	if uint64((*TBitvec)(unsafe.Pointer(p)).FiSize) <= uint64(500)/uint64(8)*uint64(8)/uint64(1)*uint64(8) {
		return libc.BoolInt32(int32(*(*Tu8)(unsafe.Pointer(p + 16 + uintptr(i/8))))&(int32(1)<<(i&uint32(7))) != 0)
	} else {
		v1 = i
		i = i + 1
		h = uint32(uint64(v1*uint32(1)) % (uint64(500) / uint64(8) * uint64(8) / uint64(4)))
		for *(*Tu32)(unsafe.Pointer(p + 16 + uintptr(h)*4)) != 0 {
			if *(*Tu32)(unsafe.Pointer(p + 16 + uintptr(h)*4)) == i {
				return int32(1)
			}
			h = uint32(uint64(h+uint32(1)) % (uint64(500) / uint64(8) * uint64(8) / uint64(4)))
		}
		return 0
	}
	return r
}

func _sqlite3BtreeCursorSize(tls *libc.TLS) (r int32) {
	return int32(296)
}

func _sqlite3BtreeOffset(tls *libc.TLS, pCur uintptr) (r Ti64) {
	_getCellInfo(tls, pCur)
	return int64((*TBtShared)(unsafe.Pointer((*TBtCursor)(unsafe.Pointer(pCur)).FpBt)).FpageSize)*(int64((*TMemPage)(unsafe.Pointer((*TBtCursor)(unsafe.Pointer(pCur)).FpPage)).Fpgno)-1) + (int64((*TBtCursor)(unsafe.Pointer(pCur)).Finfo.FpPayload) - int64((*TMemPage)(unsafe.Pointer((*TBtCursor)(unsafe.Pointer(pCur)).FpPage)).FaData))
}

func _sqlite3BtreeRowCountEst(tls *libc.TLS, pCur uintptr) (r Ti64) {
	var i Tu8
	var n Ti64
	if int32((*TBtCursor)(unsafe.Pointer(pCur)).FeState) != CURSOR_VALID {
		return 0
	}
	if int32((*TMemPage)(unsafe.Pointer((*TBtCursor)(unsafe.Pointer(pCur)).FpPage)).Fleaf) == 0 {
		return int64(-int32(1))
	}
	n = int64((*TMemPage)(unsafe.Pointer((*TBtCursor)(unsafe.Pointer(pCur)).FpPage)).FnCell)
	i = uint8(0)
	for {
		if !(int32(i) < int32((*TBtCursor)(unsafe.Pointer(pCur)).FiPage)) {
			break
		}
		n = n * int64(int32((*TMemPage)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pCur + 144 + uintptr(i)*8)))).FnCell)+1)
		goto _1
	_1:
		;
		i = i + 1
	}
	return n
}

func _sqlite3Fts5BufferAppendVarint(tls *libc.TLS, pRc unsafe.Pointer, pBuf unsafe.Pointer, iVal Ti64) {
	var v1 int32
	if uint32(*(*int32)(unsafe.Add(pBuf, 8)))+uint32(9) <= uint32(*(*int32)(unsafe.Add(pBuf, 12))) {
		v1 = 0
	} else {
		v1 = _sqlite3Fts5BufferSize(tls, pRc, pBuf, uint32(int32(9)+*(*int32)(unsafe.Add(pBuf, 8))))
	}
	if v1 != 0 {
		return
	}
	*(*int32)(unsafe.Add(pBuf, 8)) += _sqlite3Fts5PutVarint(tls, unsafe.Pointer(*(*uintptr)(pBuf)+uintptr(*(*int32)(unsafe.Add(pBuf, 8)))), uint64(iVal))
}

func _sqlite3Fts5BufferSize(tls *libc.TLS, pRc unsafe.Pointer, pBuf unsafe.Pointer, nByte Tu32) (r int32) {
	var nNew Tu64
	var pNew uintptr
	var v1 int32
	if uint32(*(*int32)(unsafe.Add(pBuf, 12))) < nByte {
		if *(*int32)(unsafe.Add(pBuf, 12)) != 0 {
			v1 = *(*int32)(unsafe.Add(pBuf, 12))
		} else {
			v1 = int32(64)
		}
		nNew = uint64(v1)
		for nNew < uint64(nByte) {
			nNew = nNew * 2
		}
		pNew = Xsqlite3_realloc64(tls, *(*uintptr)(pBuf), nNew)
		if pNew == 0 {
			*(*int32)(pRc) = int32(SQLITE_NOMEM)
			return int32(1)
		} else {
			*(*int32)(unsafe.Add(pBuf, 12)) = int32(nNew)
			*(*uintptr)(pBuf) = pNew
		}
	}
	return 0
}

func _sqlite3Fts5PoslistSafeAppend(tls *libc.TLS, pBuf unsafe.Pointer, piPrev unsafe.Pointer, iPos Ti64) {
	var v1 int32
	var v2 unsafe.Pointer
	if iPos >= *(*Ti64)(piPrev) {
		if iPos&_colmask != *(*Ti64)(piPrev)&_colmask {
			v2 = unsafe.Add(pBuf, 8)
			v1 = *(*int32)(v2)
			*(*int32)(v2) = *(*int32)(v2) + 1
			*(*Tu8)(unsafe.Pointer(*(*uintptr)(pBuf) + uintptr(v1))) = uint8(1)
			*(*int32)(unsafe.Add(pBuf, 8)) += _sqlite3Fts5PutVarint(tls, unsafe.Pointer(*(*uintptr)(pBuf)+uintptr(*(*int32)(unsafe.Add(pBuf, 8)))), uint64(iPos>>int32(32)))
			*(*Ti64)(piPrev) = iPos & _colmask
		}
		*(*int32)(unsafe.Add(pBuf, 8)) += _sqlite3Fts5PutVarint(tls, unsafe.Pointer(*(*uintptr)(pBuf)+uintptr(*(*int32)(unsafe.Add(pBuf, 8)))), uint64(iPos-*(*Ti64)(piPrev)+2))
		*(*Ti64)(piPrev) = iPos
	}
}

func _sqlite3Fts5PoslistWriterAppend(tls *libc.TLS, pBuf unsafe.Pointer, pWriter unsafe.Pointer, iPos Ti64) (r int32) {
	var rc, v1 int32
	rc = 0
	if uint32(*(*int32)(unsafe.Add(pBuf, 8)))+uint32(15) <= uint32(*(*int32)(unsafe.Add(pBuf, 12))) {
		v1 = 0
	} else {
		v1 = _sqlite3Fts5BufferSize(tls, unsafe.Pointer(&rc), pBuf, uint32(int32(15)+*(*int32)(unsafe.Add(pBuf, 8))))
	}
	if v1 != 0 {
		return rc
	}
	_sqlite3Fts5PoslistSafeAppend(tls, pBuf, pWriter, iPos)
	return SQLITE_OK
}

func _sqlite3Fts5StorageContentInsert(tls *libc.TLS, p uintptr, bReplace int32, apVal uintptr, piRowid uintptr) (r int32) {
	var bUnindexed, i, iLoc, nLoc, nText, rc int32
	var pConfig, pInsert, pLoc, pText, pVal uintptr
	pConfig = (*TFts5Storage)(unsafe.Pointer(p)).FpConfig
	rc = SQLITE_OK
	if (*TFts5Config)(unsafe.Pointer(pConfig)).FeContent != FTS5_CONTENT_NORMAL && (*TFts5Config)(unsafe.Pointer(pConfig)).FeContent != 3 {
		if Xsqlite3_value_type(tls, *(*uintptr)(unsafe.Pointer(apVal + 1*8))) == 1 {
			*(*Ti64)(unsafe.Pointer(piRowid)) = Xsqlite3_value_int64(tls, *(*uintptr)(unsafe.Pointer(apVal + 1*8)))
		} else {
			rc = _fts5StorageNewRowid(tls, p, piRowid)
		}
	} else {
		pInsert = uintptr(0)
		rc = _fts5StorageGetStmt(tls, p, int32(FTS5_STMT_INSERT_CONTENT)+bReplace, unsafe.Pointer(&pInsert), uintptr(0))
		if pInsert != 0 {
			Xsqlite3_clear_bindings(tls, pInsert)
		}
		Xsqlite3_bind_value(tls, pInsert, int32(1), *(*uintptr)(unsafe.Pointer(apVal + 1*8)))
		i = int32(2)
		for {
			if !(rc == SQLITE_OK && i <= (*TFts5Config)(unsafe.Pointer(pConfig)).FnCol+1) {
				break
			}
			bUnindexed = int32(*(*Tu8)(unsafe.Pointer((*TFts5Config)(unsafe.Pointer(pConfig)).FabUnindexed + uintptr(i-2))))
			if (*TFts5Config)(unsafe.Pointer(pConfig)).FeContent == FTS5_CONTENT_NORMAL || bUnindexed != 0 {
				pVal = *(*uintptr)(unsafe.Pointer(apVal + uintptr(i)*8))
				if Xsqlite3_value_nochange(tls, pVal) != 0 && (*TFts5Storage)(unsafe.Pointer(p)).FpSavedRow != 0 {
					pVal = Xsqlite3_column_value(tls, (*TFts5Storage)(unsafe.Pointer(p)).FpSavedRow, i-1)
					if (*TFts5Config)(unsafe.Pointer(pConfig)).FbLocale != 0 && bUnindexed == 0 {
						Xsqlite3_bind_value(tls, pInsert, (*TFts5Config)(unsafe.Pointer(pConfig)).FnCol+i, Xsqlite3_column_value(tls, (*TFts5Storage)(unsafe.Pointer(p)).FpSavedRow, (*TFts5Config)(unsafe.Pointer(pConfig)).FnCol+i-1))
					}
				} else {
					if _sqlite3Fts5IsLocaleValue(tls, pConfig, pVal) != 0 {
						pText = uintptr(0)
						pLoc = uintptr(0)
						nText = 0
						nLoc = 0
						rc = _sqlite3Fts5DecodeLocaleValue(tls, pVal, unsafe.Pointer(&pText), unsafe.Pointer(&nText), unsafe.Pointer(&pLoc), unsafe.Pointer(&nLoc))
						if rc == SQLITE_OK {
							Xsqlite3_bind_text(tls, pInsert, i, pText, nText, uintptr(18446744073709551615))
							if bUnindexed == 0 {
								iLoc = (*TFts5Config)(unsafe.Pointer(pConfig)).FnCol + i
								Xsqlite3_bind_text(tls, pInsert, iLoc, pLoc, nLoc, uintptr(18446744073709551615))
							}
						}
						goto _1
					}
				}
				rc = Xsqlite3_bind_value(tls, pInsert, i, pVal)
			}
			goto _1
		_1:
			;
			i = i + 1
		}
		if rc == SQLITE_OK {
			Xsqlite3_step(tls, pInsert)
			rc = Xsqlite3_reset(tls, pInsert)
		}
		*(*Ti64)(unsafe.Pointer(piRowid)) = Xsqlite3_last_insert_rowid(tls, (*TFts5Config)(unsafe.Pointer(pConfig)).Fdb)
	}
	return rc
}

func _sqlite3PcacheMakeDirty(tls *libc.TLS, p uintptr) {
	var v1 uintptr
	if int32((*TPgHdr)(unsafe.Pointer(p)).Fflags)&int32(17) != 0 {
		v1 = p + 52
		*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) & int32(-17))
		if int32((*TPgHdr)(unsafe.Pointer(p)).Fflags)&1 != 0 {
			v1 = p + 52
			*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) ^ int32(3))
			_pcacheManageDirtyList(tls, p, uint8(PCACHE_DIRTYLIST_ADD))
		}
	}
}

func _sqlite3PcacheRelease(tls *libc.TLS, p uintptr) {
	var v1 Ti64
	var v2 uintptr
	(*TPCache)(unsafe.Pointer((*TPgHdr)(unsafe.Pointer(p)).FpCache)).FnRefSum = (*TPCache)(unsafe.Pointer((*TPgHdr)(unsafe.Pointer(p)).FpCache)).FnRefSum - 1
	v2 = p + 56
	*(*Ti64)(unsafe.Pointer(v2)) = *(*Ti64)(unsafe.Pointer(v2)) - 1
	v1 = *(*Ti64)(unsafe.Pointer(v2))
	if v1 == 0 {
		if int32((*TPgHdr)(unsafe.Pointer(p)).Fflags)&1 != 0 {
			_pcacheUnpin(tls, p)
		} else {
			_pcacheManageDirtyList(tls, p, uint8(PCACHE_DIRTYLIST_FRONT))
		}
	}
}

func _sqlite3ResultIntReal(tls *libc.TLS, pCtx uintptr) {
	var v1 uintptr
	if int32((*TMem)(unsafe.Pointer((*Tsqlite3_context)(unsafe.Pointer(pCtx)).FpOut)).Fflags)&4 != 0 {
		v1 = (*Tsqlite3_context)(unsafe.Pointer(pCtx)).FpOut + 20
		*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) & int32(-5))
		v1 = (*Tsqlite3_context)(unsafe.Pointer(pCtx)).FpOut + 20
		*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) | int32(32))
	}
}

func _sqlite3RowSetNext(tls *libc.TLS, p uintptr, pRowid unsafe.Pointer) (r int32) {
	var v1 uintptr
	if int32((*TRowSet)(unsafe.Pointer(p)).FrsFlags)&2 == 0 {
		if int32((*TRowSet)(unsafe.Pointer(p)).FrsFlags)&1 == 0 {
			(*TRowSet)(unsafe.Pointer(p)).FpEntry = _rowSetEntrySort(tls, (*TRowSet)(unsafe.Pointer(p)).FpEntry)
		}
		v1 = p + 50
		*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) | int32(3))
	}
	if (*TRowSet)(unsafe.Pointer(p)).FpEntry != 0 {
		*(*Ti64)(pRowid) = (*TRowSetEntry)(unsafe.Pointer((*TRowSet)(unsafe.Pointer(p)).FpEntry)).Fv
		(*TRowSet)(unsafe.Pointer(p)).FpEntry = (*TRowSetEntry)(unsafe.Pointer((*TRowSet)(unsafe.Pointer(p)).FpEntry)).FpRight
		if (*TRowSet)(unsafe.Pointer(p)).FpEntry == 0 {
			_sqlite3RowSetClear(tls, p)
		}
		return int32(1)
	} else {
		return 0
	}
	return r
}

func _sqlite3RowSetTest(tls *libc.TLS, pRowSet uintptr, iBatch int32, iRowid Tsqlite3_int64) (r int32) {
	var p, pAux, pTail, pTree, ppPrevTree, v2 uintptr
	if iBatch != (*TRowSet)(unsafe.Pointer(pRowSet)).FiBatch {
		p = (*TRowSet)(unsafe.Pointer(pRowSet)).FpEntry
		if p != 0 {
			ppPrevTree = pRowSet + 40
			if int32((*TRowSet)(unsafe.Pointer(pRowSet)).FrsFlags)&1 == 0 {
				p = _rowSetEntrySort(tls, p)
			}
			pTree = (*TRowSet)(unsafe.Pointer(pRowSet)).FpForest
			for {
				if !(pTree != 0) {
					break
				}
				ppPrevTree = pTree + 8
				if (*TRowSetEntry)(unsafe.Pointer(pTree)).FpLeft == 0 {
					(*TRowSetEntry)(unsafe.Pointer(pTree)).FpLeft = _rowSetListToTree(tls, p)
					break
				} else {
					_rowSetTreeToList(tls, (*TRowSetEntry)(unsafe.Pointer(pTree)).FpLeft, unsafe.Pointer(&pAux), unsafe.Pointer(&pTail))
					(*TRowSetEntry)(unsafe.Pointer(pTree)).FpLeft = uintptr(0)
					p = _rowSetEntryMerge(tls, pAux, p)
				}
				goto _1
			_1:
				;
				pTree = (*TRowSetEntry)(unsafe.Pointer(pTree)).FpRight
			}
			if pTree == 0 {
				v2 = _rowSetEntryAlloc(tls, pRowSet)
				pTree = v2
				*(*uintptr)(unsafe.Pointer(ppPrevTree)) = v2
				if pTree != 0 {
					(*TRowSetEntry)(unsafe.Pointer(pTree)).Fv = 0
					(*TRowSetEntry)(unsafe.Pointer(pTree)).FpRight = uintptr(0)
					(*TRowSetEntry)(unsafe.Pointer(pTree)).FpLeft = _rowSetListToTree(tls, p)
				}
			}
			(*TRowSet)(unsafe.Pointer(pRowSet)).FpEntry = uintptr(0)
			(*TRowSet)(unsafe.Pointer(pRowSet)).FpLast = uintptr(0)
			v2 = pRowSet + 50
			*(*Tu16)(unsafe.Pointer(v2)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v2))) | int32(1))
		}
		(*TRowSet)(unsafe.Pointer(pRowSet)).FiBatch = iBatch
	}
	pTree = (*TRowSet)(unsafe.Pointer(pRowSet)).FpForest
	for {
		if !(pTree != 0) {
			break
		}
		p = (*TRowSetEntry)(unsafe.Pointer(pTree)).FpLeft
		for p != 0 {
			if (*TRowSetEntry)(unsafe.Pointer(p)).Fv < iRowid {
				p = (*TRowSetEntry)(unsafe.Pointer(p)).FpRight
			} else {
				if (*TRowSetEntry)(unsafe.Pointer(p)).Fv > iRowid {
					p = (*TRowSetEntry)(unsafe.Pointer(p)).FpLeft
				} else {
					return int32(1)
				}
			}
		}
		goto _4
	_4:
		;
		pTree = (*TRowSetEntry)(unsafe.Pointer(pTree)).FpRight
	}
	return 0
}

func _sqlite3Strlen30(tls *libc.TLS, z uintptr) (r int32) {
	if z == 0 {
		return 0
	}
	return int32(0x3fffffff) & int32(libc.Xstrlen(tls, z))
}

func _sqlite3VdbeAllocUnpackedRecord(tls *libc.TLS, pKeyInfo uintptr) (r uintptr) {
	var nByte Tu64
	var p uintptr
	nByte = uint64(uint64(40) + uint64(56)*uint64(int32((*TKeyInfo)(unsafe.Pointer(pKeyInfo)).FnKeyField)+int32(1)))
	p = _sqlite3DbMallocRaw(tls, (*TKeyInfo)(unsafe.Pointer(pKeyInfo)).Fdb, nByte)
	if !(p != 0) {
		return uintptr(0)
	}
	(*TUnpackedRecord)(unsafe.Pointer(p)).FaMem = p + uintptr(40)
	(*TUnpackedRecord)(unsafe.Pointer(p)).FpKeyInfo = pKeyInfo
	(*TUnpackedRecord)(unsafe.Pointer(p)).FnField = uint16(int32((*TKeyInfo)(unsafe.Pointer(pKeyInfo)).FnKeyField) + 1)
	return p
}

func _sqlite3VdbeReusable(tls *libc.TLS, p uintptr) {
	var i int32
	i = int32(1)
	for {
		if !(i < (*TVdbe)(unsafe.Pointer(p)).FnOp) {
			break
		}
		if int32((*(*TOp)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FaOp + uintptr(i)*24))).Fopcode) == 167 {
			(*(*TOp)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FaOp + 1*24))).Fopcode = uint8(OP_Noop)
			break
		}
		goto _1
	_1:
		;
		i = i + 1
	}
}

func _sqlite3VdbeSorterClose(tls *libc.TLS, db uintptr, pCsr uintptr) {
	var ii int32
	var pSorter uintptr
	pSorter = *(*uintptr)(unsafe.Pointer(pCsr + 48))
	if pSorter != 0 {
		ii = 0
		for {
			if !(ii < int32((*TVdbeSorter)(unsafe.Pointer(pSorter)).FnTask)) {
				break
			}
			*(*Tu64)(unsafe.Pointer(db + 824)) += (*(*TSortSubtask)(unsafe.Pointer(pSorter + 96 + uintptr(ii)*104))).FnSpill
			goto _1
		_1:
			;
			ii = ii + 1
		}
		_sqlite3VdbeSorterReset(tls, db, pSorter)
		Xsqlite3_free(tls, (*TVdbeSorter)(unsafe.Pointer(pSorter)).Flist.FaMemory)
		_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), pSorter)
		*(*uintptr)(unsafe.Pointer(pCsr + 48)) = uintptr(0)
	}
}

func _sqlite3VdbeSorterCompare(tls *libc.TLS, pCsr uintptr, pVal uintptr, nKeyCol int32, pRes unsafe.Pointer) (r int32) {
	var i, nKey int32
	var pKey, pKeyInfo, pSorter, r2, v1 uintptr
	pSorter = *(*uintptr)(unsafe.Pointer(pCsr + 48))
	r2 = (*TVdbeSorter)(unsafe.Pointer(pSorter)).FpUnpacked
	pKeyInfo = (*TVdbeCursor)(unsafe.Pointer(pCsr)).FpKeyInfo
	if r2 == 0 {
		v1 = _sqlite3VdbeAllocUnpackedRecord(tls, pKeyInfo)
		(*TVdbeSorter)(unsafe.Pointer(pSorter)).FpUnpacked = v1
		r2 = v1
		if r2 == 0 {
			return int32(SQLITE_NOMEM)
		}
		(*TUnpackedRecord)(unsafe.Pointer(r2)).FnField = uint16(nKeyCol)
	}
	pKey = _vdbeSorterRowkey(tls, pSorter, unsafe.Pointer(&nKey))
	_sqlite3VdbeRecordUnpack(tls, nKey, pKey, r2)
	i = 0
	for {
		if !(i < nKeyCol) {
			break
		}
		if int32((*(*TMem)(unsafe.Pointer((*TUnpackedRecord)(unsafe.Pointer(r2)).FaMem + uintptr(i)*56))).Fflags)&1 != 0 {
			*(*int32)(pRes) = -int32(1)
			return SQLITE_OK
		}
		goto _2
	_2:
		;
		i = i + 1
	}
	*(*int32)(pRes) = _sqlite3VdbeRecordCompare(tls, (*TMem)(unsafe.Pointer(pVal)).Fn, (*TMem)(unsafe.Pointer(pVal)).Fz, r2)
	return SQLITE_OK
}

func _sqlite3VdbeSorterReset(tls *libc.TLS, db uintptr, pSorter uintptr) {
	var i int32
	var pTask uintptr
	_vdbeSorterJoinAll(tls, pSorter, SQLITE_OK)
	if (*TVdbeSorter)(unsafe.Pointer(pSorter)).FpReader != 0 {
		_vdbePmaReaderClear(tls, (*TVdbeSorter)(unsafe.Pointer(pSorter)).FpReader)
		_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), (*TVdbeSorter)(unsafe.Pointer(pSorter)).FpReader)
		(*TVdbeSorter)(unsafe.Pointer(pSorter)).FpReader = uintptr(0)
	}
	_vdbeMergeEngineFree(tls, (*TVdbeSorter)(unsafe.Pointer(pSorter)).FpMerger)
	(*TVdbeSorter)(unsafe.Pointer(pSorter)).FpMerger = uintptr(0)
	i = 0
	for {
		if !(i < int32((*TVdbeSorter)(unsafe.Pointer(pSorter)).FnTask)) {
			break
		}
		pTask = pSorter + 96 + uintptr(i)*104
		_vdbeSortSubtaskCleanup(tls, db, pTask)
		(*TSortSubtask)(unsafe.Pointer(pTask)).FpSorter = pSorter
		goto _1
	_1:
		;
		i = i + 1
	}
	if (*TVdbeSorter)(unsafe.Pointer(pSorter)).Flist.FaMemory == 0 {
		_vdbeSorterRecordFree(tls, uintptr(0), (*TVdbeSorter)(unsafe.Pointer(pSorter)).Flist.FpList)
	}
	(*TVdbeSorter)(unsafe.Pointer(pSorter)).Flist.FpList = uintptr(0)
	(*TVdbeSorter)(unsafe.Pointer(pSorter)).Flist.FszPMA = 0
	(*TVdbeSorter)(unsafe.Pointer(pSorter)).FbUsePMA = uint8(0)
	(*TVdbeSorter)(unsafe.Pointer(pSorter)).FiMemory = 0
	(*TVdbeSorter)(unsafe.Pointer(pSorter)).FmxKeysize = 0
	_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), (*TVdbeSorter)(unsafe.Pointer(pSorter)).FpUnpacked)
	(*TVdbeSorter)(unsafe.Pointer(pSorter)).FpUnpacked = uintptr(0)
}

func _sqlite3VdbeSorterRewind(tls *libc.TLS, pCsr uintptr, pbEof unsafe.Pointer) (r int32) {
	var pSorter uintptr
	var rc int32
	rc = SQLITE_OK
	pSorter = *(*uintptr)(unsafe.Pointer(pCsr + 48))
	if int32((*TVdbeSorter)(unsafe.Pointer(pSorter)).FbUsePMA) == 0 {
		if (*TVdbeSorter)(unsafe.Pointer(pSorter)).Flist.FpList != 0 {
			*(*int32)(pbEof) = 0
			rc = _vdbeSorterSort(tls, pSorter+96, pSorter+56)
		} else {
			*(*int32)(pbEof) = int32(1)
		}
		return rc
	}
	rc = _vdbeSorterFlushPMA(tls, pSorter)
	rc = _vdbeSorterJoinAll(tls, pSorter, rc)
	if rc == SQLITE_OK {
		rc = _vdbeSorterSetupMerge(tls, pSorter)
		*(*int32)(pbEof) = 0
	}
	return rc
}

func _statBestIndex(tls *libc.TLS, tab uintptr, pIdxInfo uintptr) (r int32) {
	var i, iAgg, iName, iSchema, v2 int32
	iSchema = -int32(1)
	iName = -int32(1)
	iAgg = -int32(1)
	_ = tab
	i = 0
	for {
		if !(i < (*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FnConstraint) {
			break
		}
		if int32((*(*Tsqlite3_index_constraint)(unsafe.Pointer((*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FaConstraint + uintptr(i)*12))).Fop) != 2 {
			goto _1
		}
		if int32((*(*Tsqlite3_index_constraint)(unsafe.Pointer((*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FaConstraint + uintptr(i)*12))).Fusable) == 0 {
			return int32(SQLITE_CONSTRAINT)
		}
		switch (*(*Tsqlite3_index_constraint)(unsafe.Pointer((*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FaConstraint + uintptr(i)*12))).FiColumn {
		case 0:
			iName = i
		case int32(10):
			iSchema = i
		case int32(11):
			iAgg = i
			break
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	i = 0
	if iSchema >= 0 {
		i = i + 1
		v2 = i
		(*(*Tsqlite3_index_constraint_usage)(unsafe.Pointer((*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FaConstraintUsage + uintptr(iSchema)*8))).FargvIndex = v2
		(*(*Tsqlite3_index_constraint_usage)(unsafe.Pointer((*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FaConstraintUsage + uintptr(iSchema)*8))).Fomit = uint8(1)
		*(*int32)(unsafe.Pointer(pIdxInfo + 40)) |= int32(0x01)
	}
	if iName >= 0 {
		i = i + 1
		v2 = i
		(*(*Tsqlite3_index_constraint_usage)(unsafe.Pointer((*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FaConstraintUsage + uintptr(iName)*8))).FargvIndex = v2
		*(*int32)(unsafe.Pointer(pIdxInfo + 40)) |= int32(0x02)
	}
	if iAgg >= 0 {
		i = i + 1
		v2 = i
		(*(*Tsqlite3_index_constraint_usage)(unsafe.Pointer((*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FaConstraintUsage + uintptr(iAgg)*8))).FargvIndex = v2
		*(*int32)(unsafe.Pointer(pIdxInfo + 40)) |= int32(0x04)
	}
	(*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FestimatedCost = float64(1)
	if (*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FnOrderBy == 1 && (*(*Tsqlite3_index_orderby)(unsafe.Pointer((*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FaOrderBy))).FiColumn == 0 && int32((*(*Tsqlite3_index_orderby)(unsafe.Pointer((*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FaOrderBy))).Fdesc) == 0 || (*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FnOrderBy == 2 && (*(*Tsqlite3_index_orderby)(unsafe.Pointer((*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FaOrderBy))).FiColumn == 0 && int32((*(*Tsqlite3_index_orderby)(unsafe.Pointer((*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FaOrderBy))).Fdesc) == 0 && (*(*Tsqlite3_index_orderby)(unsafe.Pointer((*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FaOrderBy + 1*8))).FiColumn == 1 && int32((*(*Tsqlite3_index_orderby)(unsafe.Pointer((*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FaOrderBy + 1*8))).Fdesc) == 0 {
		(*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).ForderByConsumed = int32(1)
		*(*int32)(unsafe.Pointer(pIdxInfo + 40)) |= int32(0x08)
	}
	*(*int32)(unsafe.Pointer(pIdxInfo + 80)) |= int32(SQLITE_INDEX_SCAN_HEX)
	return SQLITE_OK
}

func _unixNextSystemCall(tls *libc.TLS, p uintptr, zName uintptr) (r uintptr) {
	var i int32
	i = -int32(1)
	_ = p
	if zName != 0 {
		i = 0
		for {
			if !(i < int32(uint64(696)/uint64(24))-int32(1)) {
				break
			}
			if libc.Xstrcmp(tls, zName, _aSyscall[i].FzName) == 0 {
				break
			}
			goto _1
		_1:
			;
			i = i + 1
		}
	}
	i = i + 1
	for {
		if !(i < int32(uint64(696)/uint64(24))) {
			break
		}
		if _aSyscall[i].FpCurrent != 0 {
			return _aSyscall[i].FzName
		}
		goto _2
	_2:
		;
		i = i + 1
	}
	return uintptr(0)
}

func _vdbeIncrPopulate(tls *libc.TLS, pIncr uintptr) (r int32) {
	bp := tls.Alloc(64)
	defer tls.Free(64)
	var dummy, nKey, rc, rc2 int32
	var iEof, iStart Ti64
	var pMerger, pOut, pReader, pTask uintptr
	var _ TPmaWriter
	rc = SQLITE_OK
	iStart = (*TIncrMerger)(unsafe.Pointer(pIncr)).FiStartOff
	pOut = pIncr + 40 + 1*16
	pTask = (*TIncrMerger)(unsafe.Pointer(pIncr)).FpTask
	pMerger = (*TIncrMerger)(unsafe.Pointer(pIncr)).FpMerger
	_vdbePmaWriterInit(tls, (*TSorterFile)(unsafe.Pointer(pOut)).FpFd, bp, (*TVdbeSorter)(unsafe.Pointer((*TSortSubtask)(unsafe.Pointer(pTask)).FpSorter)).Fpgsz, iStart)
	for rc == SQLITE_OK {
		pReader = (*TMergeEngine)(unsafe.Pointer(pMerger)).FaReadr + uintptr(*(*int32)(unsafe.Pointer((*TMergeEngine)(unsafe.Pointer(pMerger)).FaTree + 1*4)))*80
		nKey = (*TPmaReader)(unsafe.Pointer(pReader)).FnKey
		iEof = (*(*TPmaWriter)(unsafe.Pointer(bp))).FiWriteOff + int64((*(*TPmaWriter)(unsafe.Pointer(bp))).FiBufEnd)
		if (*TPmaReader)(unsafe.Pointer(pReader)).FpFd == 0 {
			break
		}
		if iEof+int64(nKey)+int64(_sqlite3VarintLen(tls, uint64(nKey))) > iStart+int64((*TIncrMerger)(unsafe.Pointer(pIncr)).FmxSz) {
			break
		}
		_vdbePmaWriteVarint(tls, bp, uint64(nKey))
		_vdbePmaWriteBlob(tls, bp, (*TPmaReader)(unsafe.Pointer(pReader)).FaKey, nKey)
		rc = _vdbeMergeEngineStep(tls, (*TIncrMerger)(unsafe.Pointer(pIncr)).FpMerger, unsafe.Pointer(&dummy))
	}
	rc2 = _vdbePmaWriterFinish(tls, bp, pOut+8, pTask+96)
	if rc == SQLITE_OK {
		rc = rc2
	}
	return rc
}

func _vdbeMergeEngineInit(tls *libc.TLS, pTask uintptr, pMerger uintptr, eMode int32) (r int32) {
	var i, nTree, rc int32
	rc = SQLITE_OK
	(*TMergeEngine)(unsafe.Pointer(pMerger)).FpTask = pTask
	nTree = (*TMergeEngine)(unsafe.Pointer(pMerger)).FnTree
	i = 0
	for {
		if !(i < nTree) {
			break
		}
		if libc.Bool(int32(SQLITE_MAX_WORKER_THREADS) > 0) && eMode == 2 {
			rc = _vdbePmaReaderNext(tls, (*TMergeEngine)(unsafe.Pointer(pMerger)).FaReadr+uintptr(nTree-i-1)*80)
		} else {
			rc = _vdbePmaReaderIncrInit(tls, (*TMergeEngine)(unsafe.Pointer(pMerger)).FaReadr+uintptr(i)*80, INCRINIT_NORMAL)
		}
		if rc != SQLITE_OK {
			return rc
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	i = (*TMergeEngine)(unsafe.Pointer(pMerger)).FnTree - 1
	for {
		if !(i > 0) {
			break
		}
		_vdbeMergeEngineCompare(tls, pMerger, i)
		goto _2
	_2:
		;
		i = i - 1
	}
	return int32((*TUnpackedRecord)(unsafe.Pointer((*TSortSubtask)(unsafe.Pointer(pTask)).FpUnpacked)).FerrCode)
}

func _vdbeMergeEngineNew(tls *libc.TLS, nReader int32) (r uintptr) {
	var N int32
	var nByte Ti64
	var pNew, v1 uintptr
	N = int32(2)
	for N < nReader {
		N = N + N
	}
	nByte = int64(uint64(32) + uint64(N)*uint64(84))
	if _sqlite3FaultSim(tls, int32(100)) != 0 {
		v1 = uintptr(0)
	} else {
		v1 = _sqlite3MallocZero(tls, uint64(nByte))
	}
	pNew = v1
	if pNew != 0 {
		(*TMergeEngine)(unsafe.Pointer(pNew)).FnTree = N
		(*TMergeEngine)(unsafe.Pointer(pNew)).FpTask = uintptr(0)
		(*TMergeEngine)(unsafe.Pointer(pNew)).FaReadr = pNew + 1*32
		(*TMergeEngine)(unsafe.Pointer(pNew)).FaTree = (*TMergeEngine)(unsafe.Pointer(pNew)).FaReadr + uintptr(N)*80
	}
	return pNew
}

func _vdbeMergeEngineStep(tls *libc.TLS, pMerger uintptr, pbEof unsafe.Pointer) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var i, iPrev, iRes, rc, v2 int32
	var pReadr1, pReadr2, pTask uintptr
	var _ int32
	iPrev = *(*int32)(unsafe.Pointer((*TMergeEngine)(unsafe.Pointer(pMerger)).FaTree + 1*4))
	pTask = (*TMergeEngine)(unsafe.Pointer(pMerger)).FpTask
	rc = _vdbePmaReaderNext(tls, (*TMergeEngine)(unsafe.Pointer(pMerger)).FaReadr+uintptr(iPrev)*80)
	if rc == SQLITE_OK {
		*(*int32)(unsafe.Pointer(bp)) = 0
		pReadr1 = (*TMergeEngine)(unsafe.Pointer(pMerger)).FaReadr + uintptr(iPrev&int32(65534))*80
		pReadr2 = (*TMergeEngine)(unsafe.Pointer(pMerger)).FaReadr + uintptr(iPrev|int32(1))*80
		i = ((*TMergeEngine)(unsafe.Pointer(pMerger)).FnTree + iPrev) / 2
		for {
			if !(i > 0) {
				break
			}
			if (*TPmaReader)(unsafe.Pointer(pReadr1)).FpFd == 0 {
				iRes = int32(1)
			} else {
				if (*TPmaReader)(unsafe.Pointer(pReadr2)).FpFd == 0 {
					iRes = -int32(1)
				} else {
					iRes = (*(*func(*libc.TLS, uintptr, uintptr, uintptr, int32, uintptr, int32) int32)(unsafe.Pointer(&struct{ uintptr }{(*TSortSubtask)(unsafe.Pointer(pTask)).FxCompare})))(tls, pTask, bp, (*TPmaReader)(unsafe.Pointer(pReadr1)).FaKey, (*TPmaReader)(unsafe.Pointer(pReadr1)).FnKey, (*TPmaReader)(unsafe.Pointer(pReadr2)).FaKey, (*TPmaReader)(unsafe.Pointer(pReadr2)).FnKey)
				}
			}
			if iRes < 0 || iRes == 0 && pReadr1 < pReadr2 {
				*(*int32)(unsafe.Pointer((*TMergeEngine)(unsafe.Pointer(pMerger)).FaTree + uintptr(i)*4)) = int32((int64(pReadr1) - int64((*TMergeEngine)(unsafe.Pointer(pMerger)).FaReadr)) / 80)
				pReadr2 = (*TMergeEngine)(unsafe.Pointer(pMerger)).FaReadr + uintptr(*(*int32)(unsafe.Pointer((*TMergeEngine)(unsafe.Pointer(pMerger)).FaTree + uintptr(i^1)*4)))*80
				*(*int32)(unsafe.Pointer(bp)) = 0
			} else {
				if (*TPmaReader)(unsafe.Pointer(pReadr1)).FpFd != 0 {
					*(*int32)(unsafe.Pointer(bp)) = 0
				}
				*(*int32)(unsafe.Pointer((*TMergeEngine)(unsafe.Pointer(pMerger)).FaTree + uintptr(i)*4)) = int32((int64(pReadr2) - int64((*TMergeEngine)(unsafe.Pointer(pMerger)).FaReadr)) / 80)
				pReadr1 = (*TMergeEngine)(unsafe.Pointer(pMerger)).FaReadr + uintptr(*(*int32)(unsafe.Pointer((*TMergeEngine)(unsafe.Pointer(pMerger)).FaTree + uintptr(i^1)*4)))*80
			}
			goto _1
		_1:
			;
			i = i / 2
		}
		*(*int32)(pbEof) = libc.BoolInt32((*(*TPmaReader)(unsafe.Pointer((*TMergeEngine)(unsafe.Pointer(pMerger)).FaReadr + uintptr(*(*int32)(unsafe.Pointer((*TMergeEngine)(unsafe.Pointer(pMerger)).FaTree + 1*4)))*80))).FpFd == 0)
	}
	if rc == SQLITE_OK {
		v2 = int32((*TUnpackedRecord)(unsafe.Pointer((*TSortSubtask)(unsafe.Pointer(pTask)).FpUnpacked)).FerrCode)
	} else {
		v2 = rc
	}
	return v2
}

func _vdbePmaReaderSeek(tls *libc.TLS, pTask uintptr, pReadr uintptr, pFile uintptr, iOff Ti64) (r int32) {
	var iBuf, nRead, pgsz, rc int32
	rc = SQLITE_OK
	if _sqlite3FaultSim(tls, int32(201)) != 0 {
		return int32(266)
	}
	if (*TPmaReader)(unsafe.Pointer(pReadr)).FaMap != 0 {
		_sqlite3OsUnfetch(tls, (*TPmaReader)(unsafe.Pointer(pReadr)).FpFd, 0, (*TPmaReader)(unsafe.Pointer(pReadr)).FaMap)
		(*TPmaReader)(unsafe.Pointer(pReadr)).FaMap = uintptr(0)
	}
	(*TPmaReader)(unsafe.Pointer(pReadr)).FiReadOff = iOff
	(*TPmaReader)(unsafe.Pointer(pReadr)).FiEof = (*TSorterFile)(unsafe.Pointer(pFile)).FiEof
	(*TPmaReader)(unsafe.Pointer(pReadr)).FpFd = (*TSorterFile)(unsafe.Pointer(pFile)).FpFd
	rc = _vdbeSorterMapFile(tls, pTask, pFile, pReadr+64)
	if rc == SQLITE_OK && (*TPmaReader)(unsafe.Pointer(pReadr)).FaMap == 0 {
		pgsz = (*TVdbeSorter)(unsafe.Pointer((*TSortSubtask)(unsafe.Pointer(pTask)).FpSorter)).Fpgsz
		iBuf = int32((*TPmaReader)(unsafe.Pointer(pReadr)).FiReadOff % int64(pgsz))
		if (*TPmaReader)(unsafe.Pointer(pReadr)).FaBuffer == 0 {
			(*TPmaReader)(unsafe.Pointer(pReadr)).FaBuffer = _sqlite3Malloc(tls, uint64(pgsz))
			if (*TPmaReader)(unsafe.Pointer(pReadr)).FaBuffer == 0 {
				rc = int32(SQLITE_NOMEM)
			}
			(*TPmaReader)(unsafe.Pointer(pReadr)).FnBuffer = pgsz
		}
		if rc == SQLITE_OK && iBuf != 0 {
			nRead = pgsz - iBuf
			if (*TPmaReader)(unsafe.Pointer(pReadr)).FiReadOff+int64(nRead) > (*TPmaReader)(unsafe.Pointer(pReadr)).FiEof {
				nRead = int32((*TPmaReader)(unsafe.Pointer(pReadr)).FiEof - (*TPmaReader)(unsafe.Pointer(pReadr)).FiReadOff)
			}
			rc = _sqlite3OsRead(tls, (*TPmaReader)(unsafe.Pointer(pReadr)).FpFd, (*TPmaReader)(unsafe.Pointer(pReadr)).FaBuffer+uintptr(iBuf), nRead, (*TPmaReader)(unsafe.Pointer(pReadr)).FiReadOff)
		}
	}
	return rc
}

func _vdbeSorterFlushPMA(tls *libc.TLS, pSorter uintptr) (r int32) {
	var aMem, pCtx, pTask uintptr
	var i, iTest, nWorker, rc int32
	rc = SQLITE_OK
	pTask = uintptr(0)
	nWorker = int32((*TVdbeSorter)(unsafe.Pointer(pSorter)).FnTask) - 1
	(*TVdbeSorter)(unsafe.Pointer(pSorter)).FbUsePMA = uint8(1)
	i = 0
	for {
		if !(i < nWorker) {
			break
		}
		iTest = (int32((*TVdbeSorter)(unsafe.Pointer(pSorter)).FiPrev) + i + 1) % nWorker
		pTask = pSorter + 96 + uintptr(iTest)*104
		if (*TSortSubtask)(unsafe.Pointer(pTask)).FbDone != 0 {
			rc = _vdbeSorterJoinThread(tls, pTask)
		}
		if rc != SQLITE_OK || (*TSortSubtask)(unsafe.Pointer(pTask)).FpThread == 0 {
			break
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	if rc == SQLITE_OK {
		if i == nWorker {
			rc = _vdbeSorterListToPMA(tls, pSorter+96+uintptr(nWorker)*104, pSorter+56)
		} else {
			aMem = (*TSortSubtask)(unsafe.Pointer(pTask)).Flist.FaMemory
			pCtx = pTask
			(*TVdbeSorter)(unsafe.Pointer(pSorter)).FiPrev = uint8((int64(pTask) - t__predefined_ptrdiff_t(pSorter+96)) / 104)
			(*TSortSubtask)(unsafe.Pointer(pTask)).Flist = (*TVdbeSorter)(unsafe.Pointer(pSorter)).Flist
			(*TVdbeSorter)(unsafe.Pointer(pSorter)).Flist.FpList = uintptr(0)
			(*TVdbeSorter)(unsafe.Pointer(pSorter)).Flist.FszPMA = 0
			if aMem != 0 {
				(*TVdbeSorter)(unsafe.Pointer(pSorter)).Flist.FaMemory = aMem
				(*TVdbeSorter)(unsafe.Pointer(pSorter)).FnMemory = _sqlite3MallocSize(tls, aMem)
			} else {
				if (*TVdbeSorter)(unsafe.Pointer(pSorter)).Flist.FaMemory != 0 {
					(*TVdbeSorter)(unsafe.Pointer(pSorter)).Flist.FaMemory = _sqlite3Malloc(tls, uint64((*TVdbeSorter)(unsafe.Pointer(pSorter)).FnMemory))
					if !((*TVdbeSorter)(unsafe.Pointer(pSorter)).Flist.FaMemory != 0) {
						return int32(SQLITE_NOMEM)
					}
				}
			}
			rc = _vdbeSorterCreateThread(tls, pTask, __ccgo_fp(_vdbeSorterFlushThread), pCtx)
		}
	}
	return rc
}

func _vdbeSorterJoinAll(tls *libc.TLS, pSorter uintptr, rcin int32) (r int32) {
	var i, rc, rc2 int32
	var pTask uintptr
	rc = rcin
	i = int32((*TVdbeSorter)(unsafe.Pointer(pSorter)).FnTask) - 1
	for {
		if !(i >= 0) {
			break
		}
		pTask = pSorter + 96 + uintptr(i)*104
		rc2 = _vdbeSorterJoinThread(tls, pTask)
		if rc == SQLITE_OK {
			rc = rc2
		}
		goto _1
	_1:
		;
		i = i - 1
	}
	return rc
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

type Tunix_syscall = struct {
	FzName    uintptr
	FpCurrent Tsqlite3_syscall_ptr
	FpDefault Tsqlite3_syscall_ptr
}

func Xsqlite3_value_type(tls *libc.TLS, pVal uintptr) (r int32) {
	return int32(_aType[int32((*Tsqlite3_value)(unsafe.Pointer(pVal)).Fflags)&63])
}

func _btreeEndTransaction(tls *libc.TLS, p uintptr) {
	var db, pBt uintptr
	pBt = (*TBtree)(unsafe.Pointer(p)).FpBt
	db = (*TBtree)(unsafe.Pointer(p)).Fdb
	(*TBtShared)(unsafe.Pointer(pBt)).FbDoTruncate = uint8(0)
	if int32((*TBtree)(unsafe.Pointer(p)).FinTrans) > TRANS_NONE && (*Tsqlite3)(unsafe.Pointer(db)).FnVdbeRead > 1 {
		_downgradeAllSharedCacheTableLocks(tls, p)
		(*TBtree)(unsafe.Pointer(p)).FinTrans = uint8(TRANS_READ)
	} else {
		if int32((*TBtree)(unsafe.Pointer(p)).FinTrans) != TRANS_NONE {
			_clearAllSharedCacheTableLocks(tls, p)
			(*TBtShared)(unsafe.Pointer(pBt)).FnTransaction = (*TBtShared)(unsafe.Pointer(pBt)).FnTransaction - 1
			if 0 == (*TBtShared)(unsafe.Pointer(pBt)).FnTransaction {
				(*TBtShared)(unsafe.Pointer(pBt)).FinTransaction = uint8(TRANS_NONE)
			}
		}
		(*TBtree)(unsafe.Pointer(p)).FinTrans = uint8(TRANS_NONE)
		_unlockBtreeIfUnused(tls, pBt)
	}
}

func _dbpageBestIndex(tls *libc.TLS, tab uintptr, pIdxInfo uintptr) (r int32) {
	var i, iPlan, v3 int32
	var p, p1 uintptr
	iPlan = 0
	_ = tab
	i = 0
	for {
		if !(i < (*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FnConstraint) {
			break
		}
		p = (*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FaConstraint + uintptr(i)*12
		if (*Tsqlite3_index_constraint)(unsafe.Pointer(p)).FiColumn != 2 {
			goto _1
		}
		if int32((*Tsqlite3_index_constraint)(unsafe.Pointer(p)).Fop) != 2 {
			goto _1
		}
		if !((*Tsqlite3_index_constraint)(unsafe.Pointer(p)).Fusable != 0) {
			return int32(SQLITE_CONSTRAINT)
		}
		iPlan = int32(2)
		(*(*Tsqlite3_index_constraint_usage)(unsafe.Pointer((*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FaConstraintUsage + uintptr(i)*8))).FargvIndex = int32(1)
		(*(*Tsqlite3_index_constraint_usage)(unsafe.Pointer((*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FaConstraintUsage + uintptr(i)*8))).Fomit = uint8(1)
		break
		goto _1
	_1:
		;
		i = i + 1
	}
	(*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FestimatedCost = float64(1e+06)
	i = 0
	for {
		if !(i < (*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FnConstraint) {
			break
		}
		p1 = (*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FaConstraint + uintptr(i)*12
		if (*Tsqlite3_index_constraint)(unsafe.Pointer(p1)).Fusable != 0 && (*Tsqlite3_index_constraint)(unsafe.Pointer(p1)).FiColumn <= 0 && int32((*Tsqlite3_index_constraint)(unsafe.Pointer(p1)).Fop) == 2 {
			(*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FestimatedRows = int64(1)
			(*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FidxFlags = int32(SQLITE_INDEX_SCAN_UNIQUE)
			(*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FestimatedCost = float64(1)
			if iPlan != 0 {
				v3 = int32(2)
			} else {
				v3 = int32(1)
			}
			(*(*Tsqlite3_index_constraint_usage)(unsafe.Pointer((*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FaConstraintUsage + uintptr(i)*8))).FargvIndex = v3
			(*(*Tsqlite3_index_constraint_usage)(unsafe.Pointer((*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FaConstraintUsage + uintptr(i)*8))).Fomit = uint8(1)
			iPlan = iPlan | 1
			break
		}
		goto _2
	_2:
		;
		i = i + 1
	}
	(*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FidxNum = iPlan
	if (*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FnOrderBy >= 1 && (*(*Tsqlite3_index_orderby)(unsafe.Pointer((*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FaOrderBy))).FiColumn <= 0 && int32((*(*Tsqlite3_index_orderby)(unsafe.Pointer((*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FaOrderBy))).Fdesc) == 0 {
		(*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).ForderByConsumed = int32(1)
	}
	return SQLITE_OK
}

func _dotlockCheckReservedLock(tls *libc.TLS, id uintptr, pResOut uintptr) (r int32) {
	var pFile uintptr
	pFile = id
	if int32((*TunixFile)(unsafe.Pointer(pFile)).FeFileLock) >= 1 {
		*(*int32)(unsafe.Pointer(pResOut)) = 0
	} else {
		*(*int32)(unsafe.Pointer(pResOut)) = libc.BoolInt32((*(*func(*libc.TLS, uintptr, int32) int32)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(2)].FpCurrent})))(tls, (*TunixFile)(unsafe.Pointer(pFile)).FlockingContext, 0) == 0)
	}
	return SQLITE_OK
}

func _exprEvalRhsFirst(tls *libc.TLS, pExpr uintptr) (r int32) {
	if (*TExpr)(unsafe.Pointer((*TExpr)(unsafe.Pointer(pExpr)).FpLeft)).Fflags&uint32(4194304) != 0 && !((*TExpr)(unsafe.Pointer((*TExpr)(unsafe.Pointer(pExpr)).FpRight)).Fflags&uint32(4194304) != uint32(0)) {
		return int32(1)
	} else {
		return 0
	}
	return r
}

func _finalDbSize(tls *libc.TLS, pBt uintptr, nOrig TPgno, nFree TPgno) (r TPgno) {
	var nEntry int32
	var nFin, nPtrmap TPgno
	nEntry = int32((*TBtShared)(unsafe.Pointer(pBt)).FusableSize / 5)
	nPtrmap = (nFree - nOrig + _ptrmapPageno(tls, pBt, nOrig) + uint32(nEntry)) / uint32(nEntry)
	nFin = nOrig - nFree - nPtrmap
	if nOrig > uint32(_sqlite3PendingByte)/(*TBtShared)(unsafe.Pointer(pBt)).FpageSize+uint32(1) && nFin < uint32(_sqlite3PendingByte)/(*TBtShared)(unsafe.Pointer(pBt)).FpageSize+uint32(1) {
		nFin = nFin - 1
	}
	for _ptrmapPageno(tls, pBt, nFin) == nFin || nFin == uint32(_sqlite3PendingByte)/(*TBtShared)(unsafe.Pointer(pBt)).FpageSize+uint32(1) {
		nFin = nFin - 1
	}
	return nFin
}

func _fts5ApiColumnLocale(tls *libc.TLS, pCtx uintptr, iCol int32, pzLocale uintptr, pnLocale uintptr) (r int32) {
	var nDummy, rc int32
	var pConfig, pCsr, zDummy uintptr
	rc = SQLITE_OK
	pCsr = pCtx
	pConfig = (*TFts5Table)(unsafe.Pointer((*TFts5Cursor)(unsafe.Pointer(pCsr)).Fbase.FpVtab)).FpConfig
	*(*uintptr)(unsafe.Pointer(pzLocale)) = uintptr(0)
	*(*int32)(unsafe.Pointer(pnLocale)) = 0
	if iCol < 0 || iCol >= (*TFts5Config)(unsafe.Pointer(pConfig)).FnCol {
		rc = int32(SQLITE_RANGE)
	} else {
		if int32(*(*Tu8)(unsafe.Pointer((*TFts5Config)(unsafe.Pointer(pConfig)).FabUnindexed + uintptr(iCol)))) == 0 && 0 == _fts5IsContentless(tls, (*TFts5Cursor)(unsafe.Pointer(pCsr)).Fbase.FpVtab, int32(1)) && (*TFts5Config)(unsafe.Pointer(pConfig)).FbLocale != 0 {
			rc = _fts5SeekCursor(tls, pCsr, 0)
			if rc == SQLITE_OK {
				zDummy = uintptr(0)
				nDummy = 0
				rc = _fts5TextFromStmt(tls, pConfig, (*TFts5Cursor)(unsafe.Pointer(pCsr)).FpStmt, iCol, unsafe.Pointer(&zDummy), unsafe.Pointer(&nDummy))
				if rc == SQLITE_OK {
					*(*uintptr)(unsafe.Pointer(pzLocale)) = (*TFts5Config)(unsafe.Pointer(pConfig)).Ft.FpLocale
					*(*int32)(unsafe.Pointer(pnLocale)) = (*TFts5Config)(unsafe.Pointer(pConfig)).Ft.FnLocale
				}
				_sqlite3Fts5ClearLocale(tls, pConfig)
			}
		}
	}
	return rc
}

func _fts5ExprSynonymAdvanceto(tls *libc.TLS, pTerm uintptr, bDesc int32, piLast unsafe.Pointer, pRc unsafe.Pointer) (r int32) {
	var bEof, rc int32
	var iLast, iRowid Ti64
	var p uintptr
	rc = SQLITE_OK
	iLast = *(*Ti64)(piLast)
	bEof = 0
	p = pTerm
	for {
		if !(rc == SQLITE_OK && p != 0) {
			break
		}
		if int32((*TFts5IndexIter)(unsafe.Pointer((*TFts5ExprTerm)(unsafe.Pointer(p)).FpIter)).FbEof) == 0 {
			iRowid = (*TFts5IndexIter)(unsafe.Pointer((*TFts5ExprTerm)(unsafe.Pointer(p)).FpIter)).FiRowid
			if bDesc == 0 && iLast > iRowid || bDesc != 0 && iLast < iRowid {
				rc = _sqlite3Fts5IterNextFrom(tls, (*TFts5ExprTerm)(unsafe.Pointer(p)).FpIter, iLast)
			}
		}
		goto _1
	_1:
		;
		p = (*TFts5ExprTerm)(unsafe.Pointer(p)).FpSynonym
	}
	if rc != SQLITE_OK {
		*(*int32)(pRc) = rc
		bEof = int32(1)
	} else {
		*(*Ti64)(piLast) = _fts5ExprSynonymRowid(tls, pTerm, bDesc, unsafe.Pointer(&bEof))
	}
	return bEof
}

func _fts5ExprSynonymRowid(tls *libc.TLS, pTerm uintptr, bDesc int32, pbEof unsafe.Pointer) (r Ti64) {
	var bRetValid int32
	var iRet, iRowid Ti64
	var p uintptr
	iRet = 0
	bRetValid = 0
	p = pTerm
	for {
		if !(p != 0) {
			break
		}
		if 0 == int32((*TFts5IndexIter)(unsafe.Pointer((*TFts5ExprTerm)(unsafe.Pointer(p)).FpIter)).FbEof) {
			iRowid = (*TFts5IndexIter)(unsafe.Pointer((*TFts5ExprTerm)(unsafe.Pointer(p)).FpIter)).FiRowid
			if bRetValid == 0 || bDesc != libc.BoolInt32(iRowid < iRet) {
				iRet = iRowid
				bRetValid = int32(1)
			}
		}
		goto _1
	_1:
		;
		p = (*TFts5ExprTerm)(unsafe.Pointer(p)).FpSynonym
	}
	if pbEof != nil && bRetValid == 0 {
		*(*int32)(pbEof) = int32(1)
	}
	return iRet
}

func _fts5ParseAlloc(tls *libc.TLS, t Tu64) (r uintptr) {
	return Xsqlite3_malloc64(tls, uint64(int64(t)))
}

func _getLocalPayload(tls *libc.TLS, nUsable int32, flags Tu8, nTotal int32) (r int32) {
	var nLocal, nMaxLocal, nMinLocal int32
	if int32(flags) == 13 {
		nMinLocal = (nUsable-12)*32/255 - 23
		nMaxLocal = nUsable - 35
	} else {
		nMinLocal = (nUsable-12)*32/255 - 23
		nMaxLocal = (nUsable-12)*64/255 - 23
	}
	nLocal = nMinLocal + (nTotal-nMinLocal)%(nUsable-4)
	if nLocal > nMaxLocal {
		nLocal = nMinLocal
	}
	return nLocal
}

func _journalHdrOffset(tls *libc.TLS, pPager uintptr) (r Ti64) {
	var c, offset Ti64
	offset = 0
	c = (*TPager)(unsafe.Pointer(pPager)).FjournalOff
	if c != 0 {
		offset = ((c-1)/int64((*TPager)(unsafe.Pointer(pPager)).FsectorSize) + 1) * int64((*TPager)(unsafe.Pointer(pPager)).FsectorSize)
	}
	return offset
}

func _openSubJournal(tls *libc.TLS, pPager uintptr) (r int32) {
	var flags, nStmtSpill, rc int32
	rc = SQLITE_OK
	if !((*Tsqlite3_file)(unsafe.Pointer((*TPager)(unsafe.Pointer(pPager)).Fsjfd)).FpMethods != uintptr(0)) {
		flags = int32(8222)
		nStmtSpill = _sqlite3Config.FnStmtSpill
		if int32((*TPager)(unsafe.Pointer(pPager)).FjournalMode) == 4 || (*TPager)(unsafe.Pointer(pPager)).FsubjInMemory != 0 {
			nStmtSpill = -int32(1)
		}
		rc = _sqlite3JournalOpen(tls, (*TPager)(unsafe.Pointer(pPager)).FpVfs, uintptr(0), (*TPager)(unsafe.Pointer(pPager)).Fsjfd, flags, nStmtSpill)
	}
	return rc
}

func _pagerFlushOnCommit(tls *libc.TLS, pPager uintptr, bCommit int32) (r int32) {
	if int32((*TPager)(unsafe.Pointer(pPager)).FtempFile) == 0 {
		return int32(1)
	}
	if !(bCommit != 0) {
		return 0
	}
	if !((*Tsqlite3_file)(unsafe.Pointer((*TPager)(unsafe.Pointer(pPager)).Ffd)).FpMethods != uintptr(0)) {
		return 0
	}
	return libc.BoolInt32(_sqlite3PCachePercentDirty(tls, (*TPager)(unsafe.Pointer(pPager)).FpPCache) >= 25)
}

func _pagerReleaseMapPage(tls *libc.TLS, pPg uintptr) {
	var pPager uintptr
	pPager = (*TPgHdr)(unsafe.Pointer(pPg)).FpPager
	(*TPager)(unsafe.Pointer(pPager)).FnMmapOut = (*TPager)(unsafe.Pointer(pPager)).FnMmapOut - 1
	(*TPgHdr)(unsafe.Pointer(pPg)).FpDirty = (*TPager)(unsafe.Pointer(pPager)).FpMmapFreelist
	(*TPager)(unsafe.Pointer(pPager)).FpMmapFreelist = pPg
	_sqlite3OsUnfetch(tls, (*TPager)(unsafe.Pointer(pPager)).Ffd, int64((*TPgHdr)(unsafe.Pointer(pPg)).Fpgno-uint32(1))*(*TPager)(unsafe.Pointer(pPager)).FpageSize, (*TPgHdr)(unsafe.Pointer(pPg)).FpData)
}

func _pager_end_transaction(tls *libc.TLS, pPager uintptr, hasSuper int32, bCommit int32) (r int32) {
	var bDelete, rc, rc2, v1 int32
	rc = SQLITE_OK
	rc2 = SQLITE_OK
	if int32((*TPager)(unsafe.Pointer(pPager)).FeState) < 2 && int32((*TPager)(unsafe.Pointer(pPager)).FeLock) < 2 {
		return SQLITE_OK
	}
	_releaseAllSavepoints(tls, pPager)
	if (*Tsqlite3_file)(unsafe.Pointer((*TPager)(unsafe.Pointer(pPager)).Fjfd)).FpMethods != 0 {
		if _sqlite3JournalIsInMemory(tls, (*TPager)(unsafe.Pointer(pPager)).Fjfd) != 0 {
			_sqlite3OsClose(tls, (*TPager)(unsafe.Pointer(pPager)).Fjfd)
		} else {
			if int32((*TPager)(unsafe.Pointer(pPager)).FjournalMode) == 3 {
				if (*TPager)(unsafe.Pointer(pPager)).FjournalOff == 0 {
					rc = SQLITE_OK
				} else {
					rc = _sqlite3OsTruncate(tls, (*TPager)(unsafe.Pointer(pPager)).Fjfd, 0)
					if rc == SQLITE_OK && (*TPager)(unsafe.Pointer(pPager)).FfullSync != 0 {
						rc = _sqlite3OsSync(tls, (*TPager)(unsafe.Pointer(pPager)).Fjfd, int32((*TPager)(unsafe.Pointer(pPager)).FsyncFlags))
					}
				}
				(*TPager)(unsafe.Pointer(pPager)).FjournalOff = 0
			} else {
				if int32((*TPager)(unsafe.Pointer(pPager)).FjournalMode) == 1 || (*TPager)(unsafe.Pointer(pPager)).FexclusiveMode != 0 && int32((*TPager)(unsafe.Pointer(pPager)).FjournalMode) < 5 {
					rc = _zeroJournalHdr(tls, pPager, libc.BoolInt32(hasSuper != 0 || (*TPager)(unsafe.Pointer(pPager)).FtempFile != 0))
					(*TPager)(unsafe.Pointer(pPager)).FjournalOff = 0
				} else {
					bDelete = libc.BoolInt32(!((*TPager)(unsafe.Pointer(pPager)).FtempFile != 0))
					_sqlite3OsClose(tls, (*TPager)(unsafe.Pointer(pPager)).Fjfd)
					if bDelete != 0 {
						rc = _sqlite3OsDelete(tls, (*TPager)(unsafe.Pointer(pPager)).FpVfs, (*TPager)(unsafe.Pointer(pPager)).FzJournal, int32((*TPager)(unsafe.Pointer(pPager)).FextraSync))
					}
				}
			}
		}
	}
	_sqlite3BitvecDestroy(tls, (*TPager)(unsafe.Pointer(pPager)).FpInJournal)
	(*TPager)(unsafe.Pointer(pPager)).FpInJournal = uintptr(0)
	(*TPager)(unsafe.Pointer(pPager)).FnRec = 0
	if rc == SQLITE_OK {
		if (*TPager)(unsafe.Pointer(pPager)).FmemDb != 0 || _pagerFlushOnCommit(tls, pPager, bCommit) != 0 {
			_sqlite3PcacheCleanAll(tls, (*TPager)(unsafe.Pointer(pPager)).FpPCache)
		} else {
			_sqlite3PcacheClearWritable(tls, (*TPager)(unsafe.Pointer(pPager)).FpPCache)
		}
		_sqlite3PcacheTruncate(tls, (*TPager)(unsafe.Pointer(pPager)).FpPCache, (*TPager)(unsafe.Pointer(pPager)).FdbSize)
	}
	if (*TPager)(unsafe.Pointer(pPager)).FpWal != 0 {
		rc2 = _sqlite3WalEndWriteTransaction(tls, (*TPager)(unsafe.Pointer(pPager)).FpWal)
	} else {
		if rc == SQLITE_OK && bCommit != 0 && (*TPager)(unsafe.Pointer(pPager)).FdbFileSize > (*TPager)(unsafe.Pointer(pPager)).FdbSize {
			rc = _pager_truncate(tls, pPager, (*TPager)(unsafe.Pointer(pPager)).FdbSize)
		}
	}
	if rc == SQLITE_OK && bCommit != 0 {
		rc = _sqlite3OsFileControl(tls, (*TPager)(unsafe.Pointer(pPager)).Ffd, int32(SQLITE_FCNTL_COMMIT_PHASETWO), uintptr(0))
		if rc == 12 {
			rc = SQLITE_OK
		}
	}
	if !((*TPager)(unsafe.Pointer(pPager)).FexclusiveMode != 0) && (!((*TPager)(unsafe.Pointer(pPager)).FpWal != uintptr(0)) || _sqlite3WalExclusiveMode(tls, (*TPager)(unsafe.Pointer(pPager)).FpWal, 0) != 0) {
		rc2 = _pagerUnlockDb(tls, pPager, int32(SHARED_LOCK))
	}
	(*TPager)(unsafe.Pointer(pPager)).FeState = uint8(PAGER_READER)
	(*TPager)(unsafe.Pointer(pPager)).FsetSuper = uint8(0)
	if rc == SQLITE_OK {
		v1 = rc2
	} else {
		v1 = rc
	}
	return v1
}

func _pcacheManageDirtyList(tls *libc.TLS, pPage uintptr, addRemove Tu8) {
	var p uintptr
	p = (*TPgHdr)(unsafe.Pointer(pPage)).FpCache
	if int32(addRemove)&1 != 0 {
		if (*TPCache)(unsafe.Pointer(p)).FpSynced == pPage {
			(*TPCache)(unsafe.Pointer(p)).FpSynced = (*TPgHdr)(unsafe.Pointer(pPage)).FpDirtyPrev
		}
		if (*TPgHdr)(unsafe.Pointer(pPage)).FpDirtyNext != 0 {
			(*TPgHdr)(unsafe.Pointer((*TPgHdr)(unsafe.Pointer(pPage)).FpDirtyNext)).FpDirtyPrev = (*TPgHdr)(unsafe.Pointer(pPage)).FpDirtyPrev
		} else {
			(*TPCache)(unsafe.Pointer(p)).FpDirtyTail = (*TPgHdr)(unsafe.Pointer(pPage)).FpDirtyPrev
		}
		if (*TPgHdr)(unsafe.Pointer(pPage)).FpDirtyPrev != 0 {
			(*TPgHdr)(unsafe.Pointer((*TPgHdr)(unsafe.Pointer(pPage)).FpDirtyPrev)).FpDirtyNext = (*TPgHdr)(unsafe.Pointer(pPage)).FpDirtyNext
		} else {
			(*TPCache)(unsafe.Pointer(p)).FpDirty = (*TPgHdr)(unsafe.Pointer(pPage)).FpDirtyNext
			if (*TPCache)(unsafe.Pointer(p)).FpDirty == 0 {
				(*TPCache)(unsafe.Pointer(p)).FeCreate = uint8(2)
			}
		}
	}
	if int32(addRemove)&2 != 0 {
		(*TPgHdr)(unsafe.Pointer(pPage)).FpDirtyPrev = uintptr(0)
		(*TPgHdr)(unsafe.Pointer(pPage)).FpDirtyNext = (*TPCache)(unsafe.Pointer(p)).FpDirty
		if (*TPgHdr)(unsafe.Pointer(pPage)).FpDirtyNext != 0 {
			(*TPgHdr)(unsafe.Pointer((*TPgHdr)(unsafe.Pointer(pPage)).FpDirtyNext)).FpDirtyPrev = pPage
		} else {
			(*TPCache)(unsafe.Pointer(p)).FpDirtyTail = pPage
			if (*TPCache)(unsafe.Pointer(p)).FbPurgeable != 0 {
				(*TPCache)(unsafe.Pointer(p)).FeCreate = uint8(1)
			}
		}
		(*TPCache)(unsafe.Pointer(p)).FpDirty = pPage
		if !((*TPCache)(unsafe.Pointer(p)).FpSynced != 0) && 0 == int32((*TPgHdr)(unsafe.Pointer(pPage)).Fflags)&8 {
			(*TPCache)(unsafe.Pointer(p)).FpSynced = pPage
		}
	}
}

func _sqlite3BitvecBuiltinTest(tls *libc.TLS, sz int32, aOp uintptr) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var nx, op, pc, rc, v1 int32
	var pBitvec, pTmpSpace, pV, v4 uintptr
	var _ int32
	pBitvec = uintptr(0)
	pV = uintptr(0)
	rc = -int32(1)
	if sz <= 0 {
		pBitvec = _sqlite3BitvecCreate(tls, uint32(2)*uint32(-sz))
		pV = uintptr(0)
	} else {
		pBitvec = _sqlite3BitvecCreate(tls, uint32(sz))
		pV = _sqlite3MallocZero(tls, uint64((int64(7)+int64(sz))/8+1))
	}
	pTmpSpace = Xsqlite3_malloc64(tls, uint64(BITVEC_SZ))
	if pBitvec == 0 || pTmpSpace == 0 || pV == 0 && sz > 0 {
		goto bitvec_end
	}
	_sqlite3BitvecSet(tls, uintptr(0), uint32(1))
	_sqlite3BitvecClear(tls, uintptr(0), uint32(1), pTmpSpace)
	v1 = int32(0)
	*(*int32)(unsafe.Pointer(bp)) = v1
	pc = v1
	for {
		v1 = *(*int32)(unsafe.Pointer(aOp + uintptr(pc)*4))
		op = v1
		if !(v1 != 0) {
			break
		}
		if op >= 6 {
			pc = pc + 1
			continue
		}
		switch op {
		case int32(1):
			fallthrough
		case int32(2):
			fallthrough
		case int32(5):
			nx = int32(4)
			*(*int32)(unsafe.Pointer(bp)) = *(*int32)(unsafe.Pointer(aOp + uintptr(pc+2)*4)) - 1
			*(*int32)(unsafe.Pointer(aOp + uintptr(pc+2)*4)) += *(*int32)(unsafe.Pointer(aOp + uintptr(pc+3)*4))
		case int32(3):
			fallthrough
		case int32(4):
			fallthrough
		default:
			nx = int32(2)
			Xsqlite3_randomness(tls, int32(4), bp)
			break
		}
		v4 = aOp + uintptr(pc+1)*4
		*(*int32)(unsafe.Pointer(v4)) = *(*int32)(unsafe.Pointer(v4)) - 1
		v1 = *(*int32)(unsafe.Pointer(v4))
		if v1 > 0 {
			nx = 0
		}
		pc = pc + nx
		*(*int32)(unsafe.Pointer(bp)) = *(*int32)(unsafe.Pointer(bp)) & 2147483647 % sz
		if op&1 != 0 {
			if pV != 0 {
				v4 = pV + uintptr((*(*int32)(unsafe.Pointer(bp))+1)>>3)
				*(*uint8)(unsafe.Pointer(v4)) = uint8(int32(*(*uint8)(unsafe.Pointer(v4))) | int32(1)<<((*(*int32)(unsafe.Pointer(bp))+int32(1))&int32(7)))
			}
			if op != 5 {
				if _sqlite3BitvecSet(tls, pBitvec, uint32(*(*int32)(unsafe.Pointer(bp))+1)) != 0 {
					goto bitvec_end
				}
			}
		} else {
			if pV != 0 {
				v4 = pV + uintptr((*(*int32)(unsafe.Pointer(bp))+1)>>3)
				*(*uint8)(unsafe.Pointer(v4)) = uint8(int32(*(*uint8)(unsafe.Pointer(v4))) & ^int32(uint8(int32(1)<<((*(*int32)(unsafe.Pointer(bp))+int32(1))&int32(7)))))
			}
			_sqlite3BitvecClear(tls, pBitvec, uint32(*(*int32)(unsafe.Pointer(bp))+1), pTmpSpace)
		}
	}
	if pV != 0 {
		rc = int32(uint32(_sqlite3BitvecTest(tls, uintptr(0), uint32(0))+_sqlite3BitvecTest(tls, pBitvec, uint32(sz+1))+_sqlite3BitvecTest(tls, pBitvec, uint32(0))) + (_sqlite3BitvecSize(tls, pBitvec) - uint32(sz)))
		*(*int32)(unsafe.Pointer(bp)) = int32(1)
		for {
			if !(*(*int32)(unsafe.Pointer(bp)) <= sz) {
				break
			}
			if libc.BoolInt32(int32(*(*uint8)(unsafe.Pointer(pV + uintptr(*(*int32)(unsafe.Pointer(bp))>>3))))&(int32(1)<<(*(*int32)(unsafe.Pointer(bp))&7)) != 0) != _sqlite3BitvecTest(tls, pBitvec, uint32(*(*int32)(unsafe.Pointer(bp)))) {
				rc = *(*int32)(unsafe.Pointer(bp))
				break
			}
			goto _7
		_7:
			;
			*(*int32)(unsafe.Pointer(bp)) = *(*int32)(unsafe.Pointer(bp)) + 1
		}
	} else {
		rc = 0
	}
	goto bitvec_end
bitvec_end:
	;
	Xsqlite3_free(tls, pTmpSpace)
	Xsqlite3_free(tls, pV)
	_sqlite3BitvecDestroy(tls, pBitvec)
	return rc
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

func _sqlite3BtreeClearTableOfCursor(tls *libc.TLS, pCur uintptr) (r int32) {
	return _sqlite3BtreeClearTable(tls, (*TBtCursor)(unsafe.Pointer(pCur)).FpBtree, int32((*TBtCursor)(unsafe.Pointer(pCur)).FpgnoRoot), nil)
}

func _sqlite3BtreeCloseCursor(tls *libc.TLS, pCur uintptr) (r int32) {
	var pBt, pBtree, pPrev uintptr
	pBtree = (*TBtCursor)(unsafe.Pointer(pCur)).FpBtree
	if pBtree != 0 {
		pBt = (*TBtCursor)(unsafe.Pointer(pCur)).FpBt
		_sqlite3BtreeEnter(tls, pBtree)
		if (*TBtShared)(unsafe.Pointer(pBt)).FpCursor == pCur {
			(*TBtShared)(unsafe.Pointer(pBt)).FpCursor = (*TBtCursor)(unsafe.Pointer(pCur)).FpNext
		} else {
			pPrev = (*TBtShared)(unsafe.Pointer(pBt)).FpCursor
			for cond := true; cond; cond = pPrev != 0 {
				if (*TBtCursor)(unsafe.Pointer(pPrev)).FpNext == pCur {
					(*TBtCursor)(unsafe.Pointer(pPrev)).FpNext = (*TBtCursor)(unsafe.Pointer(pCur)).FpNext
					break
				}
				pPrev = (*TBtCursor)(unsafe.Pointer(pPrev)).FpNext
			}
		}
		_btreeReleaseAllCursorPages(tls, pCur)
		_unlockBtreeIfUnused(tls, pBt)
		Xsqlite3_free(tls, (*TBtCursor)(unsafe.Pointer(pCur)).FaOverflow)
		Xsqlite3_free(tls, (*TBtCursor)(unsafe.Pointer(pCur)).FpKey)
		if int32((*TBtShared)(unsafe.Pointer(pBt)).FopenFlags)&4 != 0 && (*TBtShared)(unsafe.Pointer(pBt)).FpCursor == 0 {
			_sqlite3BtreeClose(tls, pBtree)
		} else {
			_sqlite3BtreeLeave(tls, pBtree)
		}
		(*TBtCursor)(unsafe.Pointer(pCur)).FpBtree = uintptr(0)
	}
	return SQLITE_OK
}

func _sqlite3BtreeCommitPhaseOne(tls *libc.TLS, p uintptr, zSuperJrnl uintptr) (r int32) {
	var pBt uintptr
	var rc int32
	rc = SQLITE_OK
	if int32((*TBtree)(unsafe.Pointer(p)).FinTrans) == 2 {
		pBt = (*TBtree)(unsafe.Pointer(p)).FpBt
		_sqlite3BtreeEnter(tls, p)
		if (*TBtShared)(unsafe.Pointer(pBt)).FautoVacuum != 0 {
			rc = _autoVacuumCommit(tls, p)
			if rc != SQLITE_OK {
				_sqlite3BtreeLeave(tls, p)
				return rc
			}
		}
		if (*TBtShared)(unsafe.Pointer(pBt)).FbDoTruncate != 0 {
			_sqlite3PagerTruncateImage(tls, (*TBtShared)(unsafe.Pointer(pBt)).FpPager, (*TBtShared)(unsafe.Pointer(pBt)).FnPage)
		}
		rc = _sqlite3PagerCommitPhaseOne(tls, (*TBtShared)(unsafe.Pointer(pBt)).FpPager, zSuperJrnl, 0)
		_sqlite3BtreeLeave(tls, p)
	}
	return rc
}

func _sqlite3BtreeCommitPhaseTwo(tls *libc.TLS, p uintptr, bCleanup int32) (r int32) {
	var pBt uintptr
	var rc int32
	if int32((*TBtree)(unsafe.Pointer(p)).FinTrans) == TRANS_NONE {
		return SQLITE_OK
	}
	_sqlite3BtreeEnter(tls, p)
	if int32((*TBtree)(unsafe.Pointer(p)).FinTrans) == 2 {
		pBt = (*TBtree)(unsafe.Pointer(p)).FpBt
		rc = _sqlite3PagerCommitPhaseTwo(tls, (*TBtShared)(unsafe.Pointer(pBt)).FpPager)
		if rc != SQLITE_OK && bCleanup == 0 {
			_sqlite3BtreeLeave(tls, p)
			return rc
		}
		(*TBtree)(unsafe.Pointer(p)).FiBDataVersion = (*TBtree)(unsafe.Pointer(p)).FiBDataVersion - 1
		(*TBtShared)(unsafe.Pointer(pBt)).FinTransaction = uint8(TRANS_READ)
		_btreeClearHasContent(tls, pBt)
	}
	_btreeEndTransaction(tls, p)
	_sqlite3BtreeLeave(tls, p)
	return SQLITE_OK
}

func _sqlite3BtreeEnterAll(tls *libc.TLS, db uintptr) {
	if int32((*Tsqlite3)(unsafe.Pointer(db)).FnoSharedCache) == 0 {
		_btreeEnterAll(tls, db)
	}
}

func _sqlite3BtreeLeaveAll(tls *libc.TLS, db uintptr) {
	if int32((*Tsqlite3)(unsafe.Pointer(db)).FnoSharedCache) == 0 {
		_btreeLeaveAll(tls, db)
	}
}

func _sqlite3BtreeMaxRecordSize(tls *libc.TLS, pCur uintptr) (r Tsqlite3_int64) {
	return int64((*TBtShared)(unsafe.Pointer((*TBtCursor)(unsafe.Pointer(pCur)).FpBt)).FpageSize) * int64((*TBtShared)(unsafe.Pointer((*TBtCursor)(unsafe.Pointer(pCur)).FpBt)).FnPage)
}

func _sqlite3ExprSimplifiedAndOr(tls *libc.TLS, pExpr uintptr) (r uintptr) {
	var pLeft, pRight, v1 uintptr
	if int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 44 || int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 43 {
		pRight = _sqlite3ExprSimplifiedAndOr(tls, (*TExpr)(unsafe.Pointer(pExpr)).FpRight)
		pLeft = _sqlite3ExprSimplifiedAndOr(tls, (*TExpr)(unsafe.Pointer(pExpr)).FpLeft)
		if (*TExpr)(unsafe.Pointer(pLeft)).Fflags&uint32(268435457) == 268435456 || (*TExpr)(unsafe.Pointer(pRight)).Fflags&uint32(536870913) == 536870912 {
			if int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 44 {
				v1 = pRight
			} else {
				v1 = pLeft
			}
			pExpr = v1
		} else {
			if (*TExpr)(unsafe.Pointer(pRight)).Fflags&uint32(268435457) == 268435456 || (*TExpr)(unsafe.Pointer(pLeft)).Fflags&uint32(536870913) == 536870912 {
				if int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 44 {
					v1 = pLeft
				} else {
					v1 = pRight
				}
				pExpr = v1
			}
		}
	}
	return pExpr
}

func _sqlite3Fts5BufferSet(tls *libc.TLS, pRc unsafe.Pointer, pBuf uintptr, nData int32, pData uintptr) {
	(*TFts5Buffer)(unsafe.Pointer(pBuf)).Fn = 0
	_sqlite3Fts5BufferAppendBlob(tls, pRc, pBuf, uint32(nData), pData)
}

func _sqlite3Fts5IndexGetOrigin(tls *libc.TLS, p uintptr, piOrigin unsafe.Pointer) (r int32) {
	var pStruct uintptr
	pStruct = _fts5StructureRead(tls, p)
	if pStruct != 0 {
		*(*Ti64)(piOrigin) = int64((*TFts5Structure)(unsafe.Pointer(pStruct)).FnOriginCntr)
		_fts5StructureRelease(tls, pStruct)
	}
	return _fts5IndexReturn(tls, p)
}

func _sqlite3LogEstToInt(tls *libc.TLS, x TLogEst) (r Tu64) {
	var n Tu64
	var v1 uint64
	n = uint64(int32(x) % 10)
	x = int16(int32(x) / int32(10))
	if n >= 5 {
		n = n - 2
	} else {
		if n >= 1 {
			n = n - 1
		}
	}
	if int32(x) > 60 {
		return uint64(9223372036854775807)
	}
	if int32(x) >= 3 {
		v1 = (n + 8) << (int32(x) - 3)
	} else {
		v1 = (n + 8) >> (int32(3) - int32(x))
	}
	return v1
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

func _sqlite3PagerCommitPhaseTwo(tls *libc.TLS, pPager uintptr) (r int32) {
	var rc int32
	rc = SQLITE_OK
	if (*TPager)(unsafe.Pointer(pPager)).FerrCode != 0 {
		return (*TPager)(unsafe.Pointer(pPager)).FerrCode
	}
	(*TPager)(unsafe.Pointer(pPager)).FiDataVersion = (*TPager)(unsafe.Pointer(pPager)).FiDataVersion + 1
	if int32((*TPager)(unsafe.Pointer(pPager)).FeState) == 2 && (*TPager)(unsafe.Pointer(pPager)).FexclusiveMode != 0 && int32((*TPager)(unsafe.Pointer(pPager)).FjournalMode) == 1 {
		(*TPager)(unsafe.Pointer(pPager)).FeState = uint8(PAGER_READER)
		return SQLITE_OK
	}
	rc = _pager_end_transaction(tls, pPager, int32((*TPager)(unsafe.Pointer(pPager)).FsetSuper), int32(1))
	return _pager_error(tls, pPager, rc)
}

func _sqlite3PagerSetJournalMode(tls *libc.TLS, pPager uintptr, eMode int32) (r int32) {
	var eOld Tu8
	var rc, state int32
	eOld = (*TPager)(unsafe.Pointer(pPager)).FjournalMode
	if (*TPager)(unsafe.Pointer(pPager)).FmemDb != 0 {
		if eMode != 4 && eMode != 2 {
			eMode = int32(eOld)
		}
	}
	if eMode != int32(eOld) {
		(*TPager)(unsafe.Pointer(pPager)).FjournalMode = uint8(eMode)
		if !((*TPager)(unsafe.Pointer(pPager)).FexclusiveMode != 0) && int32(eOld)&5 == 1 && eMode&1 == 0 {
			_sqlite3OsClose(tls, (*TPager)(unsafe.Pointer(pPager)).Fjfd)
			if int32((*TPager)(unsafe.Pointer(pPager)).FeLock) >= 2 {
				_sqlite3OsDelete(tls, (*TPager)(unsafe.Pointer(pPager)).FpVfs, (*TPager)(unsafe.Pointer(pPager)).FzJournal, 0)
			} else {
				rc = SQLITE_OK
				state = int32((*TPager)(unsafe.Pointer(pPager)).FeState)
				if state == PAGER_OPEN {
					rc = _sqlite3PagerSharedLock(tls, pPager)
				}
				if int32((*TPager)(unsafe.Pointer(pPager)).FeState) == 1 {
					rc = _pagerLockDb(tls, pPager, int32(RESERVED_LOCK))
				}
				if rc == SQLITE_OK {
					_sqlite3OsDelete(tls, (*TPager)(unsafe.Pointer(pPager)).FpVfs, (*TPager)(unsafe.Pointer(pPager)).FzJournal, 0)
				}
				if rc == SQLITE_OK && state == 1 {
					_pagerUnlockDb(tls, pPager, int32(SHARED_LOCK))
				} else {
					if state == PAGER_OPEN {
						_pager_unlock(tls, pPager)
					}
				}
			}
		} else {
			if eMode == 2 || eMode == 4 {
				_sqlite3OsClose(tls, (*TPager)(unsafe.Pointer(pPager)).Fjfd)
			}
		}
	}
	return int32((*TPager)(unsafe.Pointer(pPager)).FjournalMode)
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

func _sqlite3PagerUnrefNotNull(tls *libc.TLS, pPg uintptr) {
	if int32((*TDbPage)(unsafe.Pointer(pPg)).Fflags)&32 != 0 {
		_pagerReleaseMapPage(tls, pPg)
	} else {
		_sqlite3PcacheRelease(tls, pPg)
	}
}

func _sqlite3PcacheDrop(tls *libc.TLS, p uintptr) {
	if int32((*TPgHdr)(unsafe.Pointer(p)).Fflags)&2 != 0 {
		_pcacheManageDirtyList(tls, p, uint8(PCACHE_DIRTYLIST_REMOVE))
	}
	(*TPCache)(unsafe.Pointer((*TPgHdr)(unsafe.Pointer(p)).FpCache)).FnRefSum = (*TPCache)(unsafe.Pointer((*TPgHdr)(unsafe.Pointer(p)).FpCache)).FnRefSum - 1
	(*(*func(*libc.TLS, uintptr, uintptr, int32))(unsafe.Pointer(&struct{ uintptr }{_sqlite3Config.Fpcache2.FxUnpin})))(tls, (*TPCache)(unsafe.Pointer((*TPgHdr)(unsafe.Pointer(p)).FpCache)).FpCache, (*TPgHdr)(unsafe.Pointer(p)).FpPage, int32(1))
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

func _sqlite3VdbeMemFromBtreeZeroOffset(tls *libc.TLS, pCur uintptr, amt Tu32, pMem uintptr) (r int32) {
	var available Tu32
	var rc int32
	available = uint32(0)
	rc = SQLITE_OK
	(*TMem)(unsafe.Pointer(pMem)).Fz = _sqlite3BtreePayloadFetch(tls, pCur, unsafe.Pointer(&available))
	if amt <= available {
		(*TMem)(unsafe.Pointer(pMem)).Fflags = uint16(16400)
		(*TMem)(unsafe.Pointer(pMem)).Fn = int32(amt)
	} else {
		rc = _sqlite3VdbeMemFromBtree(tls, pCur, uint32(0), amt, pMem)
	}
	return rc
}

func _sqlite3WalExclusiveMode(tls *libc.TLS, pWal uintptr, op int32) (r int32) {
	var rc int32
	if op == 0 {
		if int32((*TWal)(unsafe.Pointer(pWal)).FexclusiveMode) != WAL_NORMAL_MODE {
			(*TWal)(unsafe.Pointer(pWal)).FexclusiveMode = uint8(WAL_NORMAL_MODE)
			if _walLockShared(tls, pWal, int32(3)+int32((*TWal)(unsafe.Pointer(pWal)).FreadLock)) != SQLITE_OK {
				(*TWal)(unsafe.Pointer(pWal)).FexclusiveMode = uint8(WAL_EXCLUSIVE_MODE)
			}
			rc = libc.BoolInt32(int32((*TWal)(unsafe.Pointer(pWal)).FexclusiveMode) == WAL_NORMAL_MODE)
		} else {
			rc = 0
		}
	} else {
		if op > 0 {
			_walUnlockShared(tls, pWal, int32(3)+int32((*TWal)(unsafe.Pointer(pWal)).FreadLock))
			(*TWal)(unsafe.Pointer(pWal)).FexclusiveMode = uint8(WAL_EXCLUSIVE_MODE)
			rc = int32(1)
		} else {
			rc = libc.BoolInt32(int32((*TWal)(unsafe.Pointer(pWal)).FexclusiveMode) == WAL_NORMAL_MODE)
		}
	}
	return rc
}

func _subjournalPage(tls *libc.TLS, pPg uintptr) (r int32) {
	var offset Ti64
	var pData, pData2, pPager uintptr
	var rc int32
	rc = SQLITE_OK
	pPager = (*TPgHdr)(unsafe.Pointer(pPg)).FpPager
	if int32((*TPager)(unsafe.Pointer(pPager)).FjournalMode) != 2 {
		rc = _openSubJournal(tls, pPager)
		if rc == SQLITE_OK {
			pData = (*TPgHdr)(unsafe.Pointer(pPg)).FpData
			offset = int64((*TPager)(unsafe.Pointer(pPager)).FnSubRec) * (int64(4) + (*TPager)(unsafe.Pointer(pPager)).FpageSize)
			pData2 = pData
			rc = _write32bits(tls, (*TPager)(unsafe.Pointer(pPager)).Fsjfd, offset, (*TPgHdr)(unsafe.Pointer(pPg)).Fpgno)
			if rc == SQLITE_OK {
				rc = _sqlite3OsWrite(tls, (*TPager)(unsafe.Pointer(pPager)).Fsjfd, pData2, int32((*TPager)(unsafe.Pointer(pPager)).FpageSize), offset+4)
			}
		}
	}
	if rc == SQLITE_OK {
		(*TPager)(unsafe.Pointer(pPager)).FnSubRec = (*TPager)(unsafe.Pointer(pPager)).FnSubRec + 1
		rc = _addToSavepointBitvecs(tls, pPager, (*TPgHdr)(unsafe.Pointer(pPg)).Fpgno)
	}
	return rc
}

func _unlockBtreeIfUnused(tls *libc.TLS, pBt uintptr) {
	var pPage1 uintptr
	if int32((*TBtShared)(unsafe.Pointer(pBt)).FinTransaction) == TRANS_NONE && (*TBtShared)(unsafe.Pointer(pBt)).FpPage1 != 0 {
		pPage1 = (*TBtShared)(unsafe.Pointer(pBt)).FpPage1
		(*TBtShared)(unsafe.Pointer(pBt)).FpPage1 = uintptr(0)
		_releasePageOne(tls, pPage1)
	}
}

func _vdbeSorterCompareInt(tls *libc.TLS, pTask uintptr, pbKey2Cached uintptr, pKey1 uintptr, nKey1 int32, pKey2 uintptr, nKey2 int32) (r int32) {
	var i, res, s1, s2, v21, v3 int32
	var n Tu8
	var p1, p2, v1, v2 uintptr
	p1 = pKey1
	p2 = pKey2
	s1 = int32(*(*Tu8)(unsafe.Pointer(p1 + 1)))
	s2 = int32(*(*Tu8)(unsafe.Pointer(p2 + 1)))
	v1 = p1 + uintptr(*(*Tu8)(unsafe.Pointer(p1)))
	v2 = p2 + uintptr(*(*Tu8)(unsafe.Pointer(p2)))
	if s1 == s2 {
		n = _aLen[s1]
		res = 0
		i = 0
		for {
			if !(i < int32(n)) {
				break
			}
			v21 = int32(*(*Tu8)(unsafe.Pointer(v1 + uintptr(i)))) - int32(*(*Tu8)(unsafe.Pointer(v2 + uintptr(i))))
			res = v21
			if v21 != 0 {
				if (int32(*(*Tu8)(unsafe.Pointer(v1)))^int32(*(*Tu8)(unsafe.Pointer(v2))))&128 != 0 {
					if int32(*(*Tu8)(unsafe.Pointer(v1)))&128 != 0 {
						v3 = -int32(1)
					} else {
						v3 = int32(1)
					}
					res = v3
				}
				break
			}
			goto _1
		_1:
			;
			i = i + 1
		}
	} else {
		if s1 > 7 && s2 > 7 {
			res = s1 - s2
		} else {
			if s2 > 7 {
				res = int32(1)
			} else {
				if s1 > 7 {
					res = -int32(1)
				} else {
					res = s1 - s2
				}
			}
			if res > 0 {
				if int32(*(*Tu8)(unsafe.Pointer(v1)))&128 != 0 {
					res = -int32(1)
				}
			} else {
				if int32(*(*Tu8)(unsafe.Pointer(v2)))&128 != 0 {
					res = int32(1)
				}
			}
		}
	}
	if res == 0 {
		if int32((*TKeyInfo)(unsafe.Pointer((*TVdbeSorter)(unsafe.Pointer((*TSortSubtask)(unsafe.Pointer(pTask)).FpSorter)).FpKeyInfo)).FnKeyField) > 1 {
			res = _vdbeSorterCompareTail(tls, pTask, pbKey2Cached, pKey1, nKey1, pKey2, nKey2)
		}
	} else {
		if *(*Tu8)(unsafe.Pointer((*TKeyInfo)(unsafe.Pointer((*TVdbeSorter)(unsafe.Pointer((*TSortSubtask)(unsafe.Pointer(pTask)).FpSorter)).FpKeyInfo)).FaSortFlags)) != 0 {
			res = res * -int32(1)
		}
	}
	return res
}

func _vdbeSorterCompareRealInt(tls *libc.TLS, pTask uintptr, pbKey2Cached uintptr, pKey1 uintptr, nKey1 int32, pKey2 uintptr, nKey2 int32) (r int32) {
	var p1, p2 uintptr
	var r1, r2 float64
	p1 = pKey1
	p2 = pKey2
	if int32(*(*Tu8)(unsafe.Pointer(p1 + 1))) == 6 || int32(*(*Tu8)(unsafe.Pointer(p2 + 1))) == 6 {
		return _vdbeSorterCompare(tls, pTask, pbKey2Cached, pKey1, nKey1, pKey2, nKey2)
	} else {
		r1 = _vdbeSorterGetReal(tls, p1)
		r2 = _vdbeSorterGetReal(tls, p2)
		return _vdbeSorterFinishRealCompare(tls, pTask, pbKey2Cached, pKey1, nKey1, pKey2, nKey2, r1, r2)
	}
	return r
}

func _vdbeSorterFinishRealCompare(tls *libc.TLS, pTask uintptr, pbKey2Cached uintptr, pKey1 uintptr, nKey1 int32, pKey2 uintptr, nKey2 int32, r1 float64, r2 float64) (r int32) {
	var res int32
	if r1 < r2 {
		res = -int32(1)
	} else {
		if r1 > r2 {
			res = int32(1)
		} else {
			res = 0
		}
	}
	if res == 0 {
		if int32((*TKeyInfo)(unsafe.Pointer((*TVdbeSorter)(unsafe.Pointer((*TSortSubtask)(unsafe.Pointer(pTask)).FpSorter)).FpKeyInfo)).FnKeyField) > 1 {
			res = _vdbeSorterCompareTail(tls, pTask, pbKey2Cached, pKey1, nKey1, pKey2, nKey2)
		}
	} else {
		if *(*Tu8)(unsafe.Pointer((*TKeyInfo)(unsafe.Pointer((*TVdbeSorter)(unsafe.Pointer((*TSortSubtask)(unsafe.Pointer(pTask)).FpSorter)).FpKeyInfo)).FaSortFlags)) != 0 {
			res = res * -int32(1)
		}
	}
	return res
}

func _vdbeSorterGetCompare(tls *libc.TLS, p uintptr) (r TSorterCompare) {
	if int32((*TVdbeSorter)(unsafe.Pointer(p)).FtypeMask)&1 != 0 {
		return __ccgo_fp(_vdbeSorterCompareInt)
	} else {
		if int32((*TVdbeSorter)(unsafe.Pointer(p)).FtypeMask)&2 != 0 {
			return __ccgo_fp(_vdbeSorterCompareText)
		} else {
			if int32((*TVdbeSorter)(unsafe.Pointer(p)).FtypeMask)&4 != 0 {
				return __ccgo_fp(_vdbeSorterCompareReal)
			}
		}
	}
	return __ccgo_fp(_vdbeSorterCompare)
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

func _zeroJournalHdr(tls *libc.TLS, pPager uintptr, doTruncate int32) (r int32) {
	var iLimit Ti64
	var rc int32
	var _ Ti64
	rc = SQLITE_OK
	if (*TPager)(unsafe.Pointer(pPager)).FjournalOff != 0 {
		bp := tls.Alloc(16)
		defer tls.Free(16)
		iLimit = (*TPager)(unsafe.Pointer(pPager)).FjournalSizeLimit
		if doTruncate != 0 || iLimit == 0 {
			rc = _sqlite3OsTruncate(tls, (*TPager)(unsafe.Pointer(pPager)).Fjfd, 0)
		} else {
			rc = _sqlite3OsWrite(tls, (*TPager)(unsafe.Pointer(pPager)).Fjfd, uintptr(unsafe.Pointer(&_zeroHdr)), int32(28), 0)
		}
		if rc == SQLITE_OK && !((*TPager)(unsafe.Pointer(pPager)).FnoSync != 0) {
			rc = _sqlite3OsSync(tls, (*TPager)(unsafe.Pointer(pPager)).Fjfd, int32(SQLITE_SYNC_DATAONLY)|int32((*TPager)(unsafe.Pointer(pPager)).FsyncFlags))
		}
		if rc == SQLITE_OK && iLimit > 0 {
			rc = _sqlite3OsFileSize(tls, (*TPager)(unsafe.Pointer(pPager)).Fjfd, bp)
			if rc == SQLITE_OK && *(*Ti64)(unsafe.Pointer(bp)) > iLimit {
				rc = _sqlite3OsTruncate(tls, (*TPager)(unsafe.Pointer(pPager)).Fjfd, iLimit)
			}
		}
	}
	return rc
}

func _vdbeSorterExtendFile(tls *libc.TLS, db uintptr, pFd uintptr, _nByte Ti64) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	*(*Ti64)(unsafe.Pointer(bp)) = _nByte
	var _ int32
	var _ uintptr
	if *(*Ti64)(unsafe.Pointer(bp)) <= int64((*Tsqlite3)(unsafe.Pointer(db)).FnMaxSorterMmap) && (*Tsqlite3_io_methods)(unsafe.Pointer((*Tsqlite3_file)(unsafe.Pointer(pFd)).FpMethods)).FiVersion >= 3 {
		*(*uintptr)(unsafe.Pointer(bp + 8)) = uintptr(0)
		*(*int32)(unsafe.Pointer(bp + 16)) = int32(4096)
		_sqlite3OsFileControlHint(tls, pFd, int32(SQLITE_FCNTL_CHUNK_SIZE), bp+16)
		_sqlite3OsFileControlHint(tls, pFd, int32(SQLITE_FCNTL_SIZE_HINT), bp)
		_sqlite3OsFetch(tls, pFd, 0, int32(*(*Ti64)(unsafe.Pointer(bp))), bp+8)
		if *(*uintptr)(unsafe.Pointer(bp + 8)) != 0 {
			_sqlite3OsUnfetch(tls, pFd, 0, *(*uintptr)(unsafe.Pointer(bp + 8)))
		}
	}
}

type TColumn = struct {
	FzCnName  uintptr
	F__ccgo8  uint8
	Faffinity int8
	FszEst    Tu8
	FhName    Tu8
	FiDflt    Tu16
	FcolFlags Tu16
}

type TExpr = struct {
	Fop      Tu8
	FaffExpr int8
	Fop2     Tu8
	Fflags   Tu32
	Fu       struct {
		FiValue [0]int32
		FzToken uintptr
	}
	FpLeft  uintptr
	FpRight uintptr
	Fx      struct {
		FpSelect [0]uintptr
		FpList   uintptr
	}
	FnHeight int32
	FiTable  int32
	FiColumn TynVar
	FiAgg    Ti16
	Fw       struct {
		FiOfst [0]int32
		FiJoin int32
	}
	FpAggInfo uintptr
	Fy        struct {
		FpWin [0]uintptr
		FnReg [0]int32
		Fsub  [0]struct {
			FiAddr     int32
			FregReturn int32
		}
		FpTab uintptr
	}
}

func _sqlite3Prepare16(tls *libc.TLS, db uintptr, zSql uintptr, nBytes int32, prepFlags Tu32, ppStmt uintptr, pzTail uintptr) (r int32) {
	var chars_parsed, rc, sz, sz1 int32
	var z, z1, zSql8, zTail8 uintptr
	zTail8 = uintptr(0)
	rc = SQLITE_OK
	*(*uintptr)(unsafe.Pointer(ppStmt)) = uintptr(0)
	if !(_sqlite3SafetyCheckOk(tls, db) != 0) || zSql == 0 {
		return _sqlite3MisuseError(tls, int32(149874))
	}
	if nBytes >= 0 {
		z = zSql
		sz = 0
		for {
			if !(sz < nBytes && (int32(*(*int8)(unsafe.Pointer(z + uintptr(sz)))) != 0 || int32(*(*int8)(unsafe.Pointer(z + uintptr(sz+1)))) != 0)) {
				break
			}
			goto _1
		_1:
			;
			sz = sz + 2
		}
		nBytes = sz
	} else {
		z1 = zSql
		sz1 = 0
		for {
			if !(int32(*(*int8)(unsafe.Pointer(z1 + uintptr(sz1)))) != 0 || int32(*(*int8)(unsafe.Pointer(z1 + uintptr(sz1+1)))) != 0) {
				break
			}
			goto _2
		_2:
			;
			sz1 = sz1 + 2
		}
		nBytes = sz1
	}
	Xsqlite3_mutex_enter(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	zSql8 = _sqlite3Utf16to8(tls, db, zSql, nBytes, uint8(SQLITE_UTF16LE))
	if zSql8 != 0 {
		rc = _sqlite3LockAndPrepare(tls, db, zSql8, -int32(1), prepFlags, uintptr(0), unsafe.Pointer(ppStmt), unsafe.Pointer(&zTail8))
	}
	if zTail8 != 0 && pzTail != 0 {
		chars_parsed = _sqlite3Utf8CharLen(tls, zSql8, int32(int64(zTail8)-int64(zSql8)))
		*(*uintptr)(unsafe.Pointer(pzTail)) = zSql + uintptr(_sqlite3Utf16ByteLen(tls, zSql, nBytes, chars_parsed))
	}
	_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), zSql8)
	rc = _sqlite3ApiExit(tls, db, rc)
	Xsqlite3_mutex_leave(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	return rc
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

func _sqlite3VdbeSerialGet7(tls *libc.TLS, buf uintptr, pMem uintptr) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var _ Tu64
	*(*Tu64)(unsafe.Pointer(bp)) = _sqlite3Get8byte(tls, unsafe.Pointer(buf))
	libc.Xmemcpy(tls, pMem, bp, uint64(8))
	if *(*Tu64)(unsafe.Pointer(bp))&uint64(9218868437227405312) == uint64(9218868437227405312) && *(*Tu64)(unsafe.Pointer(bp))&uint64(4503599627370495) != 0 {
		(*TMem)(unsafe.Pointer(pMem)).Fflags = uint16(MEM_Null)
		return int32(1)
	}
	(*TMem)(unsafe.Pointer(pMem)).Fflags = uint16(MEM_Real)
	return 0
}

func _pager_write_changecounter(tls *libc.TLS, pPg uintptr) {
	var change_counter Tu32
	if pPg == 0 {
		return
	}
	change_counter = _sqlite3Get4byte(tls, unsafe.Pointer((*TPgHdr)(unsafe.Pointer(pPg)).FpPager+136)) + 1
	_sqlite3Put4byte(tls, unsafe.Pointer((*TPgHdr)(unsafe.Pointer(pPg)).FpData+uintptr(24)), change_counter)
	_sqlite3Put4byte(tls, unsafe.Pointer((*TPgHdr)(unsafe.Pointer(pPg)).FpData+uintptr(92)), change_counter)
	_sqlite3Put4byte(tls, unsafe.Pointer((*TPgHdr)(unsafe.Pointer(pPg)).FpData+uintptr(96)), uint32(SQLITE_VERSION_NUMBER))
}

func _fts5LookaheadReaderInit(tls *libc.TLS, a uintptr, n int32, p uintptr) (r int32) {
	*(*[32]byte)(unsafe.Pointer(p)) = [32]byte{}
	(*TFts5LookaheadReader)(unsafe.Pointer(p)).Fa = a
	(*TFts5LookaheadReader)(unsafe.Pointer(p)).Fn = n
	_fts5LookaheadReaderNext(tls, p)
	return _fts5LookaheadReaderNext(tls, p)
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
					libc.Xmemcpy(tls, pPager+136, pCopy, uint64(16))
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

func _rowSetEntrySort(tls *libc.TLS, pIn uintptr) (r uintptr) {
	bp := tls.Alloc(320)
	defer tls.Free(320)
	var i uint32
	var pNext, v3 uintptr
	var _ [40]uintptr
	*(*[320]byte)(unsafe.Pointer(bp)) = [320]byte{}
	for pIn != 0 {
		pNext = (*TRowSetEntry)(unsafe.Pointer(pIn)).FpRight
		(*TRowSetEntry)(unsafe.Pointer(pIn)).FpRight = uintptr(0)
		i = uint32(0)
		for {
			if !((*(*[40]uintptr)(unsafe.Pointer(bp)))[i] != 0) {
				break
			}
			pIn = _rowSetEntryMerge(tls, (*(*[40]uintptr)(unsafe.Pointer(bp)))[i], pIn)
			(*(*[40]uintptr)(unsafe.Pointer(bp)))[i] = uintptr(0)
			goto _1
		_1:
			;
			i = i + 1
		}
		(*(*[40]uintptr)(unsafe.Pointer(bp)))[i] = pIn
		pIn = pNext
	}
	pIn = (*(*[40]uintptr)(unsafe.Pointer(bp)))[0]
	i = uint32(1)
	for {
		if !(uint64(i) < uint64(320)/uint64(8)) {
			break
		}
		if (*(*[40]uintptr)(unsafe.Pointer(bp)))[i] == 0 {
			goto _2
		}
		if pIn != 0 {
			v3 = _rowSetEntryMerge(tls, pIn, (*(*[40]uintptr)(unsafe.Pointer(bp)))[i])
		} else {
			v3 = (*(*[40]uintptr)(unsafe.Pointer(bp)))[i]
		}
		pIn = v3
		goto _2
	_2:
		;
		i = i + 1
	}
	return pIn
}

func _sqlite3BtreeCursorZero(tls *libc.TLS, p uintptr) {
	libc.Xmemset(tls, p, 0, uint64(32))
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

func _vdbePmaReaderClear(tls *libc.TLS, pReadr uintptr) {
	Xsqlite3_free(tls, (*TPmaReader)(unsafe.Pointer(pReadr)).FaAlloc)
	Xsqlite3_free(tls, (*TPmaReader)(unsafe.Pointer(pReadr)).FaBuffer)
	if (*TPmaReader)(unsafe.Pointer(pReadr)).FaMap != 0 {
		_sqlite3OsUnfetch(tls, (*TPmaReader)(unsafe.Pointer(pReadr)).FpFd, 0, (*TPmaReader)(unsafe.Pointer(pReadr)).FaMap)
	}
	_vdbeIncrFree(tls, (*TPmaReader)(unsafe.Pointer(pReadr)).FpIncr)
	*(*[80]byte)(unsafe.Pointer(pReadr)) = [80]byte{}
}

func _vdbeSortSubtaskCleanup(tls *libc.TLS, db uintptr, pTask uintptr) {
	_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), (*TSortSubtask)(unsafe.Pointer(pTask)).FpUnpacked)
	if (*TSortSubtask)(unsafe.Pointer(pTask)).Flist.FaMemory != 0 {
		Xsqlite3_free(tls, (*TSortSubtask)(unsafe.Pointer(pTask)).Flist.FaMemory)
	} else {
		_vdbeSorterRecordFree(tls, uintptr(0), (*TSortSubtask)(unsafe.Pointer(pTask)).Flist.FpList)
	}
	if (*TSortSubtask)(unsafe.Pointer(pTask)).Ffile.FpFd != 0 {
		_sqlite3OsCloseFree(tls, (*TSortSubtask)(unsafe.Pointer(pTask)).Ffile.FpFd)
	}
	if (*TSortSubtask)(unsafe.Pointer(pTask)).Ffile2.FpFd != 0 {
		_sqlite3OsCloseFree(tls, (*TSortSubtask)(unsafe.Pointer(pTask)).Ffile2.FpFd)
	}
	*(*[104]byte)(unsafe.Pointer(pTask)) = [104]byte{}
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

type TExprList = struct {
	F__ccgo_align [0]uint64
	FnExpr        int32
	FnAlloc       int32
}

type TIndex = struct {
	FzName         uintptr
	FaiColumn      uintptr
	FaiRowLogEst   uintptr
	FpTable        uintptr
	FzColAff       uintptr
	FpNext         uintptr
	FpSchema       uintptr
	FaSortOrder    uintptr
	FazColl        uintptr
	FpPartIdxWhere uintptr
	FaColExpr      uintptr
	Ftnum          TPgno
	FszIdxRow      TLogEst
	FnKeyCol       Tu16
	FnColumn       Tu16
	FonError       Tu8
	F__ccgo100     uint16
	FnSample       int32
	FmxSample      int32
	FnSampleCol    int32
	FaAvgEq        uintptr
	FaSample       uintptr
	FaiRowEst      uintptr
	FnRowEst0      TtRowcnt
	FcolNotIdxed   TBitmask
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

type TRowSetChunk = struct {
	FpNextChunk uintptr
	FaEntry     [42]TRowSetEntry
}

type TUnpackedRecord = struct {
	FpKeyInfo uintptr
	FaMem     uintptr
	Fu        struct {
		Fi [0]Ti64
		Fz uintptr
	}
	Fn          int32
	FnField     Tu16
	Fdefault_rc Ti8
	FerrCode    Tu8
	Fr1         Ti8
	Fr2         Ti8
	FeqSeen     Tu8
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

type TWhereInfo = struct {
	FpParse          uintptr
	FpTabList        uintptr
	FpOrderBy        uintptr
	FpResultSet      uintptr
	FpSelect         uintptr
	FaiCurOnePass    [2]int32
	FiContinue       int32
	FiBreak          int32
	FsavedNQueryLoop int32
	FwctrlFlags      Tu16
	FiLimit          TLogEst
	FnLevel          Tu8
	FnOBSat          Ti8
	FeOnePass        Tu8
	FeDistinct       Tu8
	F__ccgo68        uint8
	FnRowOut         TLogEst
	FiTop            int32
	FiEndWhere       int32
	FpLoops          uintptr
	FpMemToFree      uintptr
	FrevMask         TBitmask
	FsWC             TWhereClause
	FsMaskSet        TWhereMaskSet
}

type Tp4union = struct {
	Fp            [0]uintptr
	Fz            [0]uintptr
	FpFunc        [0]uintptr
	FpCtx         [0]uintptr
	FpColl        [0]uintptr
	FpMem         [0]uintptr
	FpVtab        [0]uintptr
	FpKeyInfo     [0]uintptr
	Fai           [0]uintptr
	FpProgram     [0]uintptr
	FpTab         [0]uintptr
	FpSubrtnSig   [0]uintptr
	FpIdx         [0]uintptr
	Fi            int32
	F__ccgo_pad14 [4]byte
}

func Xsqlite3_db_name(tls *libc.TLS, db uintptr, N int32) (r uintptr) {
	var zRet uintptr
	zRet = uintptr(0)
	Xsqlite3_mutex_enter(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	if N >= 0 && N < (*Tsqlite3)(unsafe.Pointer(db)).FnDb {
		zRet = (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(N)*32))).FzDbSName
	}
	Xsqlite3_mutex_leave(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	return zRet
}

func Xsqlite3_interrupt(tls *libc.TLS, db uintptr) {
	libc.AtomicStoreNInt32(db+440, int32(1), int32(0))
}

func Xsqlite3_wal_autocheckpoint(tls *libc.TLS, db uintptr, nFrame int32) (r int32) {
	if nFrame > 0 {
		Xsqlite3_wal_hook(tls, db, __ccgo_fp(callback_sqlite3WalDefaultHook()), uintptr(int64(nFrame)))
	} else {
		Xsqlite3_wal_hook(tls, db, uintptr(0), uintptr(0))
	}
	return SQLITE_OK
}

func _addToSavepointBitvecs(tls *libc.TLS, pPager uintptr, pgno TPgno) (r int32) {
	var ii, rc int32
	var p uintptr
	rc = SQLITE_OK
	ii = 0
	for {
		if !(ii < (*TPager)(unsafe.Pointer(pPager)).FnSavepoint) {
			break
		}
		p = (*TPager)(unsafe.Pointer(pPager)).FaSavepoint + uintptr(ii)*56
		if pgno <= (*TPagerSavepoint)(unsafe.Pointer(p)).FnOrig {
			rc = rc | _sqlite3BitvecSet(tls, (*TPagerSavepoint)(unsafe.Pointer(p)).FpInSavepoint, pgno)
		}
		goto _1
	_1:
		;
		ii = ii + 1
	}
	return rc
}

func _clearAllSharedCacheTableLocks(tls *libc.TLS, p uintptr) {
	var pBt, pLock, ppIter, v1 uintptr
	pBt = (*TBtree)(unsafe.Pointer(p)).FpBt
	ppIter = pBt + 120
	for *(*uintptr)(unsafe.Pointer(ppIter)) != 0 {
		pLock = *(*uintptr)(unsafe.Pointer(ppIter))
		if (*TBtLock)(unsafe.Pointer(pLock)).FpBtree == p {
			*(*uintptr)(unsafe.Pointer(ppIter)) = (*TBtLock)(unsafe.Pointer(pLock)).FpNext
			if (*TBtLock)(unsafe.Pointer(pLock)).FiTable != 1 {
				Xsqlite3_free(tls, pLock)
			}
		} else {
			ppIter = pLock + 16
		}
	}
	if (*TBtShared)(unsafe.Pointer(pBt)).FpWriter == p {
		(*TBtShared)(unsafe.Pointer(pBt)).FpWriter = uintptr(0)
		v1 = pBt + 40
		*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) & int32(-193))
	} else {
		if (*TBtShared)(unsafe.Pointer(pBt)).FnTransaction == 2 {
			v1 = pBt + 40
			*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) & int32(-129))
		}
	}
}

func _dbpageSync(tls *libc.TLS, pVtab uintptr) (r int32) {
	var pBt, pPager, pTab uintptr
	pTab = pVtab
	if (*TDbpageTable)(unsafe.Pointer(pTab)).FpgnoTrunc > 0 {
		pBt = (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer((*TDbpageTable)(unsafe.Pointer(pTab)).Fdb)).FaDb + uintptr((*TDbpageTable)(unsafe.Pointer(pTab)).FiDbTrunc)*32))).FpBt
		pPager = _sqlite3BtreePager(tls, pBt)
		_sqlite3BtreeEnter(tls, pBt)
		if (*TDbpageTable)(unsafe.Pointer(pTab)).FpgnoTrunc < _sqlite3BtreeLastPage(tls, pBt) {
			_sqlite3PagerTruncateImage(tls, pPager, (*TDbpageTable)(unsafe.Pointer(pTab)).FpgnoTrunc)
		}
		_sqlite3BtreeLeave(tls, pBt)
	}
	(*TDbpageTable)(unsafe.Pointer(pTab)).FpgnoTrunc = uint32(0)
	return SQLITE_OK
}

func _downgradeAllSharedCacheTableLocks(tls *libc.TLS, p uintptr) {
	var pBt, pLock, v1 uintptr
	pBt = (*TBtree)(unsafe.Pointer(p)).FpBt
	if (*TBtShared)(unsafe.Pointer(pBt)).FpWriter == p {
		(*TBtShared)(unsafe.Pointer(pBt)).FpWriter = uintptr(0)
		v1 = pBt + 40
		*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) & int32(-193))
		pLock = (*TBtShared)(unsafe.Pointer(pBt)).FpLock
		for {
			if !(pLock != 0) {
				break
			}
			(*TBtLock)(unsafe.Pointer(pLock)).FeLock = uint8(READ_LOCK)
			goto _2
		_2:
			;
			pLock = (*TBtLock)(unsafe.Pointer(pLock)).FpNext
		}
	}
}

func _fts5ColumnMethod(tls *libc.TLS, pCursor uintptr, pCtx uintptr, iCol int32) (r int32) {
	var n, rc, v1 int32
	var pConfig, pCsr, pTab, pVal, z uintptr
	var v2 bool
	pTab = (*Tsqlite3_vtab_cursor)(unsafe.Pointer(pCursor)).FpVtab
	pConfig = (*TFts5FullTable)(unsafe.Pointer(pTab)).Fp.FpConfig
	pCsr = pCursor
	rc = SQLITE_OK
	if (*TFts5Cursor)(unsafe.Pointer(pCsr)).FePlan == 3 {
		if iCol == (*TFts5Config)(unsafe.Pointer(pConfig)).FnCol {
			Xsqlite3_result_int64(tls, pCtx, (*TFts5Cursor)(unsafe.Pointer(pCsr)).FiSpecial)
		}
	} else {
		if iCol == (*TFts5Config)(unsafe.Pointer(pConfig)).FnCol {
			Xsqlite3_result_int64(tls, pCtx, (*TFts5Cursor)(unsafe.Pointer(pCsr)).FiCsrId)
		} else {
			if iCol == (*TFts5Config)(unsafe.Pointer(pConfig)).FnCol+1 {
				if (*TFts5Cursor)(unsafe.Pointer(pCsr)).FePlan == 2 {
					_fts5PoslistBlob(tls, pCtx, pCsr)
				} else {
					if (*TFts5Cursor)(unsafe.Pointer(pCsr)).FePlan == 1 || (*TFts5Cursor)(unsafe.Pointer(pCsr)).FePlan == 4 {
						if v2 = (*TFts5Cursor)(unsafe.Pointer(pCsr)).FpRank != 0; !v2 {
							v1 = _fts5FindRankFunction(tls, pCsr)
							rc = v1
						}
						if v2 || SQLITE_OK == v1 {
							_fts5ApiInvoke(tls, (*TFts5Cursor)(unsafe.Pointer(pCsr)).FpRank, pCsr, pCtx, (*TFts5Cursor)(unsafe.Pointer(pCsr)).FnRankArg, (*TFts5Cursor)(unsafe.Pointer(pCsr)).FapRankArg)
						}
					}
				}
			} else {
				if !(Xsqlite3_vtab_nochange(tls, pCtx) != 0) && (*TFts5Config)(unsafe.Pointer(pConfig)).FeContent != 1 {
					(*TFts5Config)(unsafe.Pointer(pConfig)).FpzErrmsg = pTab + 16
					rc = _fts5SeekCursor(tls, pCsr, int32(1))
					if rc == SQLITE_OK {
						pVal = Xsqlite3_column_value(tls, (*TFts5Cursor)(unsafe.Pointer(pCsr)).FpStmt, iCol+1)
						if (*TFts5Config)(unsafe.Pointer(pConfig)).FbLocale != 0 && (*TFts5Config)(unsafe.Pointer(pConfig)).FeContent == 2 && _sqlite3Fts5IsLocaleValue(tls, pConfig, pVal) != 0 {
							z = uintptr(0)
							n = 0
							rc = _fts5TextFromStmt(tls, pConfig, (*TFts5Cursor)(unsafe.Pointer(pCsr)).FpStmt, iCol, unsafe.Pointer(&z), unsafe.Pointer(&n))
							if rc == SQLITE_OK {
								Xsqlite3_result_text(tls, pCtx, z, n, uintptr(18446744073709551615))
							}
							_sqlite3Fts5ClearLocale(tls, pConfig)
						} else {
							Xsqlite3_result_value(tls, pCtx, pVal)
						}
					}
					(*TFts5Config)(unsafe.Pointer(pConfig)).FpzErrmsg = uintptr(0)
				}
			}
		}
	}
	return rc
}

func _fts5CsrPoslist(tls *libc.TLS, pCsr uintptr, iPhrase int32, pa unsafe.Pointer, pn unsafe.Pointer) (r int32) {
	var aPopulator, pConfig, pSorter, z uintptr
	var bLive, i, i1, n, rc, v2 int32
	pConfig = (*TFts5Table)(unsafe.Pointer((*TFts5Cursor)(unsafe.Pointer(pCsr)).Fbase.FpVtab)).FpConfig
	rc = SQLITE_OK
	bLive = libc.BoolInt32((*TFts5Cursor)(unsafe.Pointer(pCsr)).FpSorter == 0)
	if iPhrase < 0 || iPhrase >= _sqlite3Fts5ExprPhraseCount(tls, (*TFts5Cursor)(unsafe.Pointer(pCsr)).FpExpr) {
		rc = int32(SQLITE_RANGE)
	} else {
		if (*TFts5Config)(unsafe.Pointer(pConfig)).FeDetail != FTS5_DETAIL_FULL && _fts5IsContentless(tls, (*TFts5Cursor)(unsafe.Pointer(pCsr)).Fbase.FpVtab, int32(1)) != 0 {
			*(*uintptr)(pa) = uintptr(0)
			*(*int32)(pn) = 0
			return SQLITE_OK
		} else {
			if (*TFts5Cursor)(unsafe.Pointer(pCsr)).Fcsrflags&64 != 0 {
				if (*TFts5Config)(unsafe.Pointer(pConfig)).FeDetail != FTS5_DETAIL_FULL {
					aPopulator = _sqlite3Fts5ExprClearPoslists(tls, (*TFts5Cursor)(unsafe.Pointer(pCsr)).FpExpr, bLive)
					if aPopulator == 0 {
						rc = int32(SQLITE_NOMEM)
					}
					if rc == SQLITE_OK {
						rc = _fts5SeekCursor(tls, pCsr, 0)
					}
					i = 0
					for {
						if !(i < (*TFts5Config)(unsafe.Pointer(pConfig)).FnCol && rc == SQLITE_OK) {
							break
						}
						z = uintptr(0)
						n = 0
						rc = _fts5TextFromStmt(tls, pConfig, (*TFts5Cursor)(unsafe.Pointer(pCsr)).FpStmt, i, unsafe.Pointer(&z), unsafe.Pointer(&n))
						if rc == SQLITE_OK {
							rc = _sqlite3Fts5ExprPopulatePoslists(tls, pConfig, (*TFts5Cursor)(unsafe.Pointer(pCsr)).FpExpr, aPopulator, i, z, n)
						}
						_sqlite3Fts5ClearLocale(tls, pConfig)
						goto _1
					_1:
						;
						i = i + 1
					}
					Xsqlite3_free(tls, aPopulator)
					if (*TFts5Cursor)(unsafe.Pointer(pCsr)).FpSorter != 0 {
						_sqlite3Fts5ExprCheckPoslists(tls, (*TFts5Cursor)(unsafe.Pointer(pCsr)).FpExpr, (*TFts5Sorter)(unsafe.Pointer((*TFts5Cursor)(unsafe.Pointer(pCsr)).FpSorter)).FiRowid)
					}
				}
				*(*int32)(unsafe.Pointer(pCsr + 80)) &= int32(-65)
			}
		}
	}
	if rc == SQLITE_OK {
		if (*TFts5Cursor)(unsafe.Pointer(pCsr)).FpSorter != 0 && (*TFts5Config)(unsafe.Pointer(pConfig)).FeDetail == FTS5_DETAIL_FULL {
			pSorter = (*TFts5Cursor)(unsafe.Pointer(pCsr)).FpSorter
			if iPhrase == 0 {
				v2 = 0
			} else {
				v2 = *(*int32)(unsafe.Pointer(pSorter + 28 + uintptr(iPhrase-1)*4))
			}
			i1 = v2
			*(*int32)(pn) = *(*int32)(unsafe.Pointer(pSorter + 28 + uintptr(iPhrase)*4)) - i1
			*(*uintptr)(pa) = (*TFts5Sorter)(unsafe.Pointer(pSorter)).FaPoslist + uintptr(i1)
		} else {
			*(*int32)(pn) = _sqlite3Fts5ExprPoslist(tls, (*TFts5Cursor)(unsafe.Pointer(pCsr)).FpExpr, iPhrase, pa)
		}
	} else {
		*(*uintptr)(pa) = uintptr(0)
		*(*int32)(pn) = 0
	}
	return rc
}

func _fts5ExprNodeTest_STRING(tls *libc.TLS, pExpr uintptr, pNode uintptr) (r int32) {
	var bDesc, bMatch, i, j, rc int32
	var iLast, iRowid Ti64
	var pIter, pLeft, pNear, pPhrase, pTerm uintptr
	pNear = (*TFts5ExprNode)(unsafe.Pointer(pNode)).FpNear
	pLeft = *(*uintptr)(unsafe.Pointer(pNear + 24))
	rc = SQLITE_OK
	bDesc = (*TFts5Expr)(unsafe.Pointer(pExpr)).FbDesc
	if (*(*TFts5ExprTerm)(unsafe.Pointer(pLeft + 32))).FpSynonym != 0 {
		iLast = _fts5ExprSynonymRowid(tls, pLeft+32, bDesc, nil)
	} else {
		iLast = (*TFts5IndexIter)(unsafe.Pointer((*(*TFts5ExprTerm)(unsafe.Pointer(pLeft + 32))).FpIter)).FiRowid
	}
	for cond := true; cond; cond = bMatch == 0 {
		bMatch = int32(1)
		i = 0
		for {
			if !(i < (*TFts5ExprNearset)(unsafe.Pointer(pNear)).FnPhrase) {
				break
			}
			pPhrase = *(*uintptr)(unsafe.Pointer(pNear + 24 + uintptr(i)*8))
			j = 0
			for {
				if !(j < (*TFts5ExprPhrase)(unsafe.Pointer(pPhrase)).FnTerm) {
					break
				}
				pTerm = pPhrase + 32 + uintptr(j)*40
				if (*TFts5ExprTerm)(unsafe.Pointer(pTerm)).FpSynonym != 0 {
					iRowid = _fts5ExprSynonymRowid(tls, pTerm, bDesc, nil)
					if iRowid == iLast {
						goto _2
					}
					bMatch = 0
					if _fts5ExprSynonymAdvanceto(tls, pTerm, bDesc, unsafe.Pointer(&iLast), unsafe.Pointer(&rc)) != 0 {
						(*TFts5ExprNode)(unsafe.Pointer(pNode)).FbNomatch = 0
						(*TFts5ExprNode)(unsafe.Pointer(pNode)).FbEof = int32(1)
						return rc
					}
				} else {
					pIter = (*(*TFts5ExprTerm)(unsafe.Pointer(pPhrase + 32 + uintptr(j)*40))).FpIter
					if (*TFts5IndexIter)(unsafe.Pointer(pIter)).FiRowid == iLast {
						goto _2
					}
					bMatch = 0
					if _fts5ExprAdvanceto(tls, pIter, bDesc, unsafe.Pointer(&iLast), unsafe.Pointer(&rc), pNode+4) != 0 {
						return rc
					}
				}
				goto _2
			_2:
				;
				j = j + 1
			}
			goto _1
		_1:
			;
			i = i + 1
		}
	}
	(*TFts5ExprNode)(unsafe.Pointer(pNode)).FiRowid = iLast
	(*TFts5ExprNode)(unsafe.Pointer(pNode)).FbNomatch = libc.BoolInt32(0 == _fts5ExprNearTest(tls, unsafe.Pointer(&rc), pExpr, pNode) && rc == SQLITE_OK)
	return rc
}

func _fts5InitVtab(tls *libc.TLS, bCreate int32, db uintptr, pAux uintptr, argc int32, argv uintptr, ppVTab uintptr, pzErr uintptr) (r int32) {
	var azConfig, pConfig, pGlobal, pTab uintptr
	var rc int32
	pGlobal = pAux
	azConfig = argv
	rc = SQLITE_OK
	pConfig = uintptr(0)
	pTab = uintptr(0)
	pTab = _sqlite3Fts5MallocZero(tls, unsafe.Pointer(&rc), int64(72))
	if rc == SQLITE_OK {
		rc = _sqlite3Fts5ConfigParse(tls, pGlobal, db, argc, azConfig, unsafe.Pointer(&pConfig), pzErr)
	}
	if rc == SQLITE_OK {
		(*TFts5Config)(unsafe.Pointer(pConfig)).FpzErrmsg = pzErr
		(*TFts5FullTable)(unsafe.Pointer(pTab)).Fp.FpConfig = pConfig
		(*TFts5FullTable)(unsafe.Pointer(pTab)).FpGlobal = pGlobal
		if bCreate != 0 || _sqlite3Fts5TokenizerPreload(tls, pConfig+128) != 0 {
			rc = _sqlite3Fts5LoadTokenizer(tls, pConfig)
		}
	}
	if rc == SQLITE_OK {
		rc = _sqlite3Fts5IndexOpen(tls, pConfig, bCreate, pTab+32, pzErr)
	}
	if rc == SQLITE_OK {
		rc = _sqlite3Fts5StorageOpen(tls, pConfig, (*TFts5FullTable)(unsafe.Pointer(pTab)).Fp.FpIndex, bCreate, pTab+40, pzErr)
	}
	if rc == SQLITE_OK {
		rc = _sqlite3Fts5ConfigDeclareVtab(tls, pConfig)
	}
	if rc == SQLITE_OK {
		rc = _sqlite3Fts5ConfigLoad(tls, (*TFts5FullTable)(unsafe.Pointer(pTab)).Fp.FpConfig, (*TFts5Config)(unsafe.Pointer((*TFts5FullTable)(unsafe.Pointer(pTab)).Fp.FpConfig)).FiCookie-1)
	}
	if rc == SQLITE_OK && (*TFts5Config)(unsafe.Pointer(pConfig)).FeContent == FTS5_CONTENT_NORMAL {
		bp := tls.Alloc(16)
		defer tls.Free(16)
		rc = Xsqlite3_vtab_config(tls, db, int32(SQLITE_VTAB_CONSTRAINT_SUPPORT), libc.VaList(bp+8, int32(1)))
	}
	if rc == SQLITE_OK {
		rc = Xsqlite3_vtab_config(tls, db, int32(SQLITE_VTAB_INNOCUOUS), 0)
	}
	if pConfig != 0 {
		(*TFts5Config)(unsafe.Pointer(pConfig)).FpzErrmsg = uintptr(0)
	}
	if rc != SQLITE_OK {
		_fts5FreeVtab(tls, pTab)
		pTab = uintptr(0)
	} else {
		if bCreate != 0 {
		}
	}
	*(*uintptr)(unsafe.Pointer(ppVTab)) = pTab
	return rc
}

func _fts5LookaheadReaderNext(tls *libc.TLS, p uintptr) (r int32) {
	(*TFts5LookaheadReader)(unsafe.Pointer(p)).FiPos = (*TFts5LookaheadReader)(unsafe.Pointer(p)).FiLookahead
	if _sqlite3Fts5PoslistNext64(tls, (*TFts5LookaheadReader)(unsafe.Pointer(p)).Fa, (*TFts5LookaheadReader)(unsafe.Pointer(p)).Fn, unsafe.Pointer(p+12), unsafe.Pointer(p+24)) != 0 {
		(*TFts5LookaheadReader)(unsafe.Pointer(p)).FiLookahead = int64(4611686018427387904)
	}
	return libc.BoolInt32((*TFts5LookaheadReader)(unsafe.Pointer(p)).FiPos == int64(4611686018427387904))
}

func _fts5ParseSetColset(tls *libc.TLS, pParse unsafe.Pointer, pNode uintptr, pColset uintptr, ppFree unsafe.Pointer) {
	var i int32
	var pNear uintptr
	if *(*int32)(unsafe.Add(pParse, 16)) == SQLITE_OK {
		if (*TFts5ExprNode)(unsafe.Pointer(pNode)).FeType == 9 || (*TFts5ExprNode)(unsafe.Pointer(pNode)).FeType == 4 {
			pNear = (*TFts5ExprNode)(unsafe.Pointer(pNode)).FpNear
			if (*TFts5ExprNearset)(unsafe.Pointer(pNear)).FpColset != 0 {
				_fts5MergeColset(tls, (*TFts5ExprNearset)(unsafe.Pointer(pNear)).FpColset, pColset)
				if (*TFts5Colset)(unsafe.Pointer((*TFts5ExprNearset)(unsafe.Pointer(pNear)).FpColset)).FnCol == 0 {
					(*TFts5ExprNode)(unsafe.Pointer(pNode)).FeType = FTS5_EOF
					(*TFts5ExprNode)(unsafe.Pointer(pNode)).FxNext = uintptr(0)
				}
			} else {
				if *(*uintptr)(ppFree) != 0 {
					(*TFts5ExprNearset)(unsafe.Pointer(pNear)).FpColset = pColset
					*(*uintptr)(ppFree) = uintptr(0)
				} else {
					(*TFts5ExprNearset)(unsafe.Pointer(pNear)).FpColset = _fts5CloneColset(tls, unsafe.Add(pParse, 16), pColset)
				}
			}
		} else {
			i = 0
			for {
				if !(i < (*TFts5ExprNode)(unsafe.Pointer(pNode)).FnChild) {
					break
				}
				_fts5ParseSetColset(tls, pParse, *(*uintptr)(unsafe.Pointer(pNode + 48 + uintptr(i)*8)), pColset, ppFree)
				goto _1
			_1:
				;
				i = i + 1
			}
		}
	}
}

func _fts5PrefixMergerInsertByPosition(tls *libc.TLS, ppHead unsafe.Pointer, p uintptr) {
	var pp unsafe.Pointer
	if (*TPrefixMerger)(unsafe.Pointer(p)).FiPos >= 0 {
		pp = ppHead
		for *(*uintptr)(pp) != 0 && (*TPrefixMerger)(unsafe.Pointer(p)).FiPos > (*TPrefixMerger)(unsafe.Pointer(*(*uintptr)(pp))).FiPos {
			pp = unsafe.Pointer(*(*uintptr)(pp) + 56)
		}
		(*TPrefixMerger)(unsafe.Pointer(p)).FpNext = *(*uintptr)(pp)
		*(*uintptr)(pp) = p
	}
}

func _fts5PrefixMergerInsertByRowid(tls *libc.TLS, ppHead unsafe.Pointer, p uintptr) {
	var pp unsafe.Pointer
	if (*TPrefixMerger)(unsafe.Pointer(p)).Fiter.FaPoslist != 0 {
		pp = ppHead
		for *(*uintptr)(pp) != 0 && (*TPrefixMerger)(unsafe.Pointer(p)).Fiter.FiRowid > (*TPrefixMerger)(unsafe.Pointer(*(*uintptr)(pp))).Fiter.FiRowid {
			pp = unsafe.Pointer(*(*uintptr)(pp) + 56)
		}
		(*TPrefixMerger)(unsafe.Pointer(p)).FpNext = *(*uintptr)(pp)
		*(*uintptr)(pp) = p
	}
}

func _fts5StorageInsertDocsize(tls *libc.TLS, p uintptr, iRowid Ti64, pBuf unsafe.Pointer) (r int32) {
	var iOrigin Ti64
	var pReplace uintptr
	var rc int32
	rc = SQLITE_OK
	if (*TFts5Config)(unsafe.Pointer((*TFts5Storage)(unsafe.Pointer(p)).FpConfig)).FbColumnsize != 0 {
		pReplace = uintptr(0)
		rc = _fts5StorageGetStmt(tls, p, int32(FTS5_STMT_REPLACE_DOCSIZE), unsafe.Pointer(&pReplace), uintptr(0))
		if rc == SQLITE_OK {
			Xsqlite3_bind_int64(tls, pReplace, int32(1), iRowid)
			if (*TFts5Config)(unsafe.Pointer((*TFts5Storage)(unsafe.Pointer(p)).FpConfig)).FbContentlessDelete != 0 {
				iOrigin = 0
				rc = _sqlite3Fts5IndexGetOrigin(tls, (*TFts5Storage)(unsafe.Pointer(p)).FpIndex, unsafe.Pointer(&iOrigin))
				Xsqlite3_bind_int64(tls, pReplace, int32(3), iOrigin)
			}
		}
		if rc == SQLITE_OK {
			Xsqlite3_bind_blob(tls, pReplace, int32(2), *(*uintptr)(pBuf), *(*int32)(unsafe.Add(pBuf, 8)), uintptr(0))
			Xsqlite3_step(tls, pReplace)
			rc = Xsqlite3_reset(tls, pReplace)
			Xsqlite3_bind_null(tls, pReplace, int32(2))
		}
	}
	return rc
}

func _fts5StorageLoadTotals(tls *libc.TLS, p uintptr, bCache int32) (r int32) {
	var rc int32
	rc = SQLITE_OK
	if (*TFts5Storage)(unsafe.Pointer(p)).FbTotalsValid == 0 {
		rc = _sqlite3Fts5IndexGetAverages(tls, (*TFts5Storage)(unsafe.Pointer(p)).FpIndex, p+24, (*TFts5Storage)(unsafe.Pointer(p)).FaTotalSize)
		(*TFts5Storage)(unsafe.Pointer(p)).FbTotalsValid = bCache
	}
	return rc
}

func _releaseAllSavepoints(tls *libc.TLS, pPager uintptr) {
	var ii int32
	ii = 0
	for {
		if !(ii < (*TPager)(unsafe.Pointer(pPager)).FnSavepoint) {
			break
		}
		_sqlite3BitvecDestroy(tls, (*(*TPagerSavepoint)(unsafe.Pointer((*TPager)(unsafe.Pointer(pPager)).FaSavepoint + uintptr(ii)*56))).FpInSavepoint)
		goto _1
	_1:
		;
		ii = ii + 1
	}
	if !((*TPager)(unsafe.Pointer(pPager)).FexclusiveMode != 0) || _sqlite3JournalIsInMemory(tls, (*TPager)(unsafe.Pointer(pPager)).Fsjfd) != 0 {
		_sqlite3OsClose(tls, (*TPager)(unsafe.Pointer(pPager)).Fsjfd)
	}
	Xsqlite3_free(tls, (*TPager)(unsafe.Pointer(pPager)).FaSavepoint)
	(*TPager)(unsafe.Pointer(pPager)).FaSavepoint = uintptr(0)
	(*TPager)(unsafe.Pointer(pPager)).FnSavepoint = 0
	(*TPager)(unsafe.Pointer(pPager)).FnSubRec = uint32(0)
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

func _sqlite3Fts5BufferZero(tls *libc.TLS, pBuf unsafe.Pointer) {
	*(*int32)(unsafe.Add(pBuf, 8)) = 0
}

func _sqlite3Fts5ExprPhraseCollist(tls *libc.TLS, pExpr uintptr, iPhrase int32, ppCollist unsafe.Pointer, pnCollist unsafe.Pointer) (r int32) {
	var pBuf, pNode, pPhrase, pTerm uintptr
	var rc int32
	pPhrase = *(*uintptr)(unsafe.Pointer((*TFts5Expr)(unsafe.Pointer(pExpr)).FapExprPhrase + uintptr(iPhrase)*8))
	pNode = (*TFts5ExprPhrase)(unsafe.Pointer(pPhrase)).FpNode
	rc = SQLITE_OK
	if (*TFts5ExprNode)(unsafe.Pointer(pNode)).FbEof == 0 && (*TFts5ExprNode)(unsafe.Pointer(pNode)).FiRowid == (*TFts5ExprNode)(unsafe.Pointer((*TFts5Expr)(unsafe.Pointer(pExpr)).FpRoot)).FiRowid && (*TFts5ExprPhrase)(unsafe.Pointer(pPhrase)).Fposlist.Fn > 0 {
		pTerm = pPhrase + 32
		if (*TFts5ExprTerm)(unsafe.Pointer(pTerm)).FpSynonym != 0 {
			pBuf = (*TFts5ExprTerm)(unsafe.Pointer(pTerm)).FpSynonym + 1*40
			rc = _fts5ExprSynonymList(tls, pTerm, (*TFts5ExprNode)(unsafe.Pointer(pNode)).FiRowid, unsafe.Pointer(pBuf), ppCollist, pnCollist)
		} else {
			*(*uintptr)(ppCollist) = (*TFts5IndexIter)(unsafe.Pointer((*(*TFts5ExprTerm)(unsafe.Pointer(pPhrase + 32))).FpIter)).FpData
			*(*int32)(pnCollist) = (*TFts5IndexIter)(unsafe.Pointer((*(*TFts5ExprTerm)(unsafe.Pointer(pPhrase + 32))).FpIter)).FnData
		}
	} else {
		*(*uintptr)(ppCollist) = uintptr(0)
		*(*int32)(pnCollist) = 0
	}
	return rc
}

func _sqlite3Fts5ExprPhraseSize(tls *libc.TLS, pExpr uintptr, iPhrase int32) (r int32) {
	if iPhrase < 0 || iPhrase >= (*TFts5Expr)(unsafe.Pointer(pExpr)).FnPhrase {
		return 0
	}
	return (*TFts5ExprPhrase)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer((*TFts5Expr)(unsafe.Pointer(pExpr)).FapExprPhrase + uintptr(iPhrase)*8)))).FnTerm
}

func _sqlite3Fts5ExprPoslist(tls *libc.TLS, pExpr uintptr, iPhrase int32, pa unsafe.Pointer) (r int32) {
	var nRet int32
	var pNode, pPhrase uintptr
	pPhrase = *(*uintptr)(unsafe.Pointer((*TFts5Expr)(unsafe.Pointer(pExpr)).FapExprPhrase + uintptr(iPhrase)*8))
	pNode = (*TFts5ExprPhrase)(unsafe.Pointer(pPhrase)).FpNode
	if (*TFts5ExprNode)(unsafe.Pointer(pNode)).FbEof == 0 && (*TFts5ExprNode)(unsafe.Pointer(pNode)).FiRowid == (*TFts5ExprNode)(unsafe.Pointer((*TFts5Expr)(unsafe.Pointer(pExpr)).FpRoot)).FiRowid {
		*(*uintptr)(pa) = (*TFts5ExprPhrase)(unsafe.Pointer(pPhrase)).Fposlist.Fp
		nRet = (*TFts5ExprPhrase)(unsafe.Pointer(pPhrase)).Fposlist.Fn
	} else {
		*(*uintptr)(pa) = uintptr(0)
		nRet = 0
	}
	return nRet
}

func _sqlite3Fts5ParseError(tls *libc.TLS, pParse unsafe.Pointer, zFmt uintptr, va uintptr) {
	var ap Tva_list
	ap = va
	if *(*int32)(unsafe.Add(pParse, 16)) == SQLITE_OK {
		*(*uintptr)(unsafe.Add(pParse, 8)) = Xsqlite3_vmprintf(tls, zFmt, ap)
		*(*int32)(unsafe.Add(pParse, 16)) = int32(SQLITE_ERROR)
	}
}

func _sqlite3PcacheClearWritable(tls *libc.TLS, pCache uintptr) {
	var p, v2 uintptr
	p = (*TPCache)(unsafe.Pointer(pCache)).FpDirty
	for {
		if !(p != 0) {
			break
		}
		v2 = p + 52
		*(*Tu16)(unsafe.Pointer(v2)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v2))) & int32(-13))
		goto _1
	_1:
		;
		p = (*TPgHdr)(unsafe.Pointer(p)).FpDirtyNext
	}
	(*TPCache)(unsafe.Pointer(pCache)).FpSynced = (*TPCache)(unsafe.Pointer(pCache)).FpDirtyTail
}

func _sqlite3PcacheMakeClean(tls *libc.TLS, p uintptr) {
	var v1 uintptr
	_pcacheManageDirtyList(tls, p, uint8(PCACHE_DIRTYLIST_REMOVE))
	v1 = p + 52
	*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) & int32(-15))
	v1 = p + 52
	*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) | int32(1))
	if (*TPgHdr)(unsafe.Pointer(p)).FnRef == 0 {
		_pcacheUnpin(tls, p)
	}
}

func _sqlite3RowSetInsert(tls *libc.TLS, p uintptr, rowid Ti64) {
	var pEntry, pLast, v1 uintptr
	pEntry = _rowSetEntryAlloc(tls, p)
	if pEntry == 0 {
		return
	}
	(*TRowSetEntry)(unsafe.Pointer(pEntry)).Fv = rowid
	(*TRowSetEntry)(unsafe.Pointer(pEntry)).FpRight = uintptr(0)
	pLast = (*TRowSet)(unsafe.Pointer(p)).FpLast
	if pLast != 0 {
		if rowid <= (*TRowSetEntry)(unsafe.Pointer(pLast)).Fv {
			v1 = p + 50
			*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) & int32(-2))
		}
		(*TRowSetEntry)(unsafe.Pointer(pLast)).FpRight = pEntry
	} else {
		(*TRowSet)(unsafe.Pointer(p)).FpEntry = pEntry
	}
	(*TRowSet)(unsafe.Pointer(p)).FpLast = pEntry
}

func _sqlite3UnlinkAndDeleteTable(tls *libc.TLS, db uintptr, iDb int32, zTabName uintptr) {
	var p, pDb uintptr
	pDb = (*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb)*32
	p = _sqlite3HashInsert(tls, (*TDb)(unsafe.Pointer(pDb)).FpSchema+8, zTabName, uintptr(0))
	_sqlite3DeleteTable(tls, unsafe.Pointer(db), p)
	*(*Tu32)(unsafe.Pointer(db + 44)) |= uint32(DBFLAG_SchemaChange)
}

func _sqlite3VdbeSorterNext(tls *libc.TLS, db uintptr, pCsr uintptr) (r int32) {
	var pFree, pSorter uintptr
	var rc, res, v1 int32
	pSorter = *(*uintptr)(unsafe.Pointer(pCsr + 48))
	if (*TVdbeSorter)(unsafe.Pointer(pSorter)).FbUsePMA != 0 {
		if (*TVdbeSorter)(unsafe.Pointer(pSorter)).FbUseThreads != 0 {
			rc = _vdbePmaReaderNext(tls, (*TVdbeSorter)(unsafe.Pointer(pSorter)).FpReader)
			if rc == SQLITE_OK && (*TPmaReader)(unsafe.Pointer((*TVdbeSorter)(unsafe.Pointer(pSorter)).FpReader)).FpFd == 0 {
				rc = int32(SQLITE_DONE)
			}
		} else {
			res = 0
			rc = _vdbeMergeEngineStep(tls, (*TVdbeSorter)(unsafe.Pointer(pSorter)).FpMerger, unsafe.Pointer(&res))
			if rc == SQLITE_OK && res != 0 {
				rc = int32(SQLITE_DONE)
			}
		}
	} else {
		pFree = (*TVdbeSorter)(unsafe.Pointer(pSorter)).Flist.FpList
		(*TVdbeSorter)(unsafe.Pointer(pSorter)).Flist.FpList = *(*uintptr)(unsafe.Pointer(pFree + 8))
		*(*uintptr)(unsafe.Pointer(pFree + 8)) = uintptr(0)
		if (*TVdbeSorter)(unsafe.Pointer(pSorter)).Flist.FaMemory == 0 {
			_vdbeSorterRecordFree(tls, db, pFree)
		}
		if (*TVdbeSorter)(unsafe.Pointer(pSorter)).Flist.FpList != 0 {
			v1 = SQLITE_OK
		} else {
			v1 = int32(SQLITE_DONE)
		}
		rc = v1
	}
	return rc
}

func _sqlite3WalDefaultHook(tls *libc.TLS, pClientData uintptr, db uintptr, zDb uintptr, nFrame int32) (r int32) {
	if nFrame >= int32(int64(pClientData)) {
		_sqlite3BeginBenignMalloc(tls)
		Xsqlite3_wal_checkpoint(tls, db, zDb)
		_sqlite3EndBenignMalloc(tls)
	}
	return SQLITE_OK
}

func _subjRequiresPage(tls *libc.TLS, pPg uintptr) (r int32) {
	var i int32
	var p, pPager uintptr
	var pgno TPgno
	pPager = (*TPgHdr)(unsafe.Pointer(pPg)).FpPager
	pgno = (*TPgHdr)(unsafe.Pointer(pPg)).Fpgno
	i = 0
	for {
		if !(i < (*TPager)(unsafe.Pointer(pPager)).FnSavepoint) {
			break
		}
		p = (*TPager)(unsafe.Pointer(pPager)).FaSavepoint + uintptr(i)*56
		if (*TPagerSavepoint)(unsafe.Pointer(p)).FnOrig >= pgno && 0 == _sqlite3BitvecTestNotNull(tls, (*TPagerSavepoint)(unsafe.Pointer(p)).FpInSavepoint, pgno) {
			i = i + 1
			for {
				if !(i < (*TPager)(unsafe.Pointer(pPager)).FnSavepoint) {
					break
				}
				(*(*TPagerSavepoint)(unsafe.Pointer((*TPager)(unsafe.Pointer(pPager)).FaSavepoint + uintptr(i)*56))).FbTruncateOnRelease = 0
				goto _2
			_2:
				;
				i = i + 1
			}
			return int32(1)
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	return 0
}

func _vdbeIncrFree(tls *libc.TLS, pIncr uintptr) {
	if pIncr != 0 {
		if (*TIncrMerger)(unsafe.Pointer(pIncr)).FbUseThread != 0 {
			_vdbeSorterJoinThread(tls, (*TIncrMerger)(unsafe.Pointer(pIncr)).FpTask)
			if (*(*TSorterFile)(unsafe.Pointer(pIncr + 40))).FpFd != 0 {
				_sqlite3OsCloseFree(tls, (*(*TSorterFile)(unsafe.Pointer(pIncr + 40))).FpFd)
			}
			if (*(*TSorterFile)(unsafe.Pointer(pIncr + 40 + 1*16))).FpFd != 0 {
				_sqlite3OsCloseFree(tls, (*(*TSorterFile)(unsafe.Pointer(pIncr + 40 + 1*16))).FpFd)
			}
		}
		_vdbeMergeEngineFree(tls, (*TIncrMerger)(unsafe.Pointer(pIncr)).FpMerger)
		Xsqlite3_free(tls, pIncr)
	}
}

func _vdbeIncrMergerNew(tls *libc.TLS, pTask uintptr, pMerger uintptr, ppOut unsafe.Pointer) (r int32) {
	var pIncr, v1, v2 uintptr
	var rc, v3 int32
	rc = SQLITE_OK
	if _sqlite3FaultSim(tls, int32(100)) != 0 {
		v2 = uintptr(0)
	} else {
		v2 = _sqlite3MallocZero(tls, uint64(72))
	}
	v1 = v2
	*(*uintptr)(ppOut) = v1
	pIncr = v1
	if pIncr != 0 {
		(*TIncrMerger)(unsafe.Pointer(pIncr)).FpMerger = pMerger
		(*TIncrMerger)(unsafe.Pointer(pIncr)).FpTask = pTask
		if (*TVdbeSorter)(unsafe.Pointer((*TSortSubtask)(unsafe.Pointer(pTask)).FpSorter)).FmxKeysize+9 > (*TVdbeSorter)(unsafe.Pointer((*TSortSubtask)(unsafe.Pointer(pTask)).FpSorter)).FmxPmaSize/2 {
			v3 = (*TVdbeSorter)(unsafe.Pointer((*TSortSubtask)(unsafe.Pointer(pTask)).FpSorter)).FmxKeysize + 9
		} else {
			v3 = (*TVdbeSorter)(unsafe.Pointer((*TSortSubtask)(unsafe.Pointer(pTask)).FpSorter)).FmxPmaSize / 2
		}
		(*TIncrMerger)(unsafe.Pointer(pIncr)).FmxSz = v3
		(*TSortSubtask)(unsafe.Pointer(pTask)).Ffile2.FiEof += int64((*TIncrMerger)(unsafe.Pointer(pIncr)).FmxSz)
	} else {
		_vdbeMergeEngineFree(tls, pMerger)
		rc = int32(SQLITE_NOMEM)
	}
	return rc
}

func _vdbeIncrPopulateThread(tls *libc.TLS, pCtx uintptr) (r uintptr) {
	var pIncr, pRet uintptr
	pIncr = pCtx
	pRet = uintptr(int64(_vdbeIncrPopulate(tls, pIncr)))
	(*TSortSubtask)(unsafe.Pointer((*TIncrMerger)(unsafe.Pointer(pIncr)).FpTask)).FbDone = int32(1)
	return pRet
}

func _vdbeIncrSwap(tls *libc.TLS, pIncr uintptr) (r int32) {
	var f0 TSorterFile
	var rc int32
	rc = SQLITE_OK
	if (*TIncrMerger)(unsafe.Pointer(pIncr)).FbUseThread != 0 {
		rc = _vdbeSorterJoinThread(tls, (*TIncrMerger)(unsafe.Pointer(pIncr)).FpTask)
		if rc == SQLITE_OK {
			f0 = *(*TSorterFile)(unsafe.Pointer(pIncr + 40))
			*(*TSorterFile)(unsafe.Pointer(pIncr + 40)) = *(*TSorterFile)(unsafe.Pointer(pIncr + 40 + 1*16))
			*(*TSorterFile)(unsafe.Pointer(pIncr + 40 + 1*16)) = f0
		}
		if rc == SQLITE_OK {
			if (*(*TSorterFile)(unsafe.Pointer(pIncr + 40))).FiEof == (*TIncrMerger)(unsafe.Pointer(pIncr)).FiStartOff {
				(*TIncrMerger)(unsafe.Pointer(pIncr)).FbEof = int32(1)
			} else {
				rc = _vdbeIncrBgPopulate(tls, pIncr)
			}
		}
	} else {
		rc = _vdbeIncrPopulate(tls, pIncr)
		*(*TSorterFile)(unsafe.Pointer(pIncr + 40)) = *(*TSorterFile)(unsafe.Pointer(pIncr + 40 + 1*16))
		if (*(*TSorterFile)(unsafe.Pointer(pIncr + 40))).FiEof == (*TIncrMerger)(unsafe.Pointer(pIncr)).FiStartOff {
			(*TIncrMerger)(unsafe.Pointer(pIncr)).FbEof = int32(1)
		}
	}
	return rc
}

func _vdbeMergeEngineCompare(tls *libc.TLS, pMerger uintptr, iOut int32) {
	var i1, i2, iRes, res int32
	var p1, p2, pTask uintptr
	var _ int32
	if iOut >= (*TMergeEngine)(unsafe.Pointer(pMerger)).FnTree/2 {
		i1 = (iOut - (*TMergeEngine)(unsafe.Pointer(pMerger)).FnTree/2) * 2
		i2 = i1 + 1
	} else {
		i1 = *(*int32)(unsafe.Pointer((*TMergeEngine)(unsafe.Pointer(pMerger)).FaTree + uintptr(iOut*2)*4))
		i2 = *(*int32)(unsafe.Pointer((*TMergeEngine)(unsafe.Pointer(pMerger)).FaTree + uintptr(iOut*2+1)*4))
	}
	p1 = (*TMergeEngine)(unsafe.Pointer(pMerger)).FaReadr + uintptr(i1)*80
	p2 = (*TMergeEngine)(unsafe.Pointer(pMerger)).FaReadr + uintptr(i2)*80
	if (*TPmaReader)(unsafe.Pointer(p1)).FpFd == 0 {
		iRes = i2
	} else {
		bp := tls.Alloc(16)
		defer tls.Free(16)
		if (*TPmaReader)(unsafe.Pointer(p2)).FpFd == 0 {
			iRes = i1
		} else {
			pTask = (*TMergeEngine)(unsafe.Pointer(pMerger)).FpTask
			*(*int32)(unsafe.Pointer(bp)) = 0
			res = (*(*func(*libc.TLS, uintptr, uintptr, uintptr, int32, uintptr, int32) int32)(unsafe.Pointer(&struct{ uintptr }{(*TSortSubtask)(unsafe.Pointer(pTask)).FxCompare})))(tls, pTask, bp, (*TPmaReader)(unsafe.Pointer(p1)).FaKey, (*TPmaReader)(unsafe.Pointer(p1)).FnKey, (*TPmaReader)(unsafe.Pointer(p2)).FaKey, (*TPmaReader)(unsafe.Pointer(p2)).FnKey)
			if res <= 0 {
				iRes = i1
			} else {
				iRes = i2
			}
		}
	}
	*(*int32)(unsafe.Pointer((*TMergeEngine)(unsafe.Pointer(pMerger)).FaTree + uintptr(iOut)*4)) = iRes
}

func _vdbeMergeEngineFree(tls *libc.TLS, pMerger uintptr) {
	var i int32
	if pMerger != 0 {
		i = 0
		for {
			if !(i < (*TMergeEngine)(unsafe.Pointer(pMerger)).FnTree) {
				break
			}
			_vdbePmaReaderClear(tls, (*TMergeEngine)(unsafe.Pointer(pMerger)).FaReadr+uintptr(i)*80)
			goto _1
		_1:
			;
			i = i + 1
		}
	}
	Xsqlite3_free(tls, pMerger)
}

func _vdbePmaReaderBgIncrInit(tls *libc.TLS, pCtx uintptr) (r uintptr) {
	var pReader, pRet uintptr
	pReader = pCtx
	pRet = uintptr(int64(_vdbePmaReaderIncrMergeInit(tls, pReader, int32(INCRINIT_TASK))))
	(*TSortSubtask)(unsafe.Pointer((*TIncrMerger)(unsafe.Pointer((*TPmaReader)(unsafe.Pointer(pReader)).FpIncr)).FpTask)).FbDone = int32(1)
	return pRet
}

func _vdbePmaReaderIncrMergeInit(tls *libc.TLS, pReadr uintptr, eMode int32) (r int32) {
	var db, pIncr, pTask uintptr
	var mxSz, rc int32
	rc = SQLITE_OK
	pIncr = (*TPmaReader)(unsafe.Pointer(pReadr)).FpIncr
	pTask = (*TIncrMerger)(unsafe.Pointer(pIncr)).FpTask
	db = (*TVdbeSorter)(unsafe.Pointer((*TSortSubtask)(unsafe.Pointer(pTask)).FpSorter)).Fdb
	rc = _vdbeMergeEngineInit(tls, pTask, (*TIncrMerger)(unsafe.Pointer(pIncr)).FpMerger, eMode)
	if rc == SQLITE_OK {
		mxSz = (*TIncrMerger)(unsafe.Pointer(pIncr)).FmxSz
		if (*TIncrMerger)(unsafe.Pointer(pIncr)).FbUseThread != 0 {
			rc = _vdbeSorterOpenTempFile(tls, db, int64(mxSz), pIncr+40)
			if rc == SQLITE_OK {
				rc = _vdbeSorterOpenTempFile(tls, db, int64(mxSz), pIncr+40+1*16)
			}
		} else {
			if (*TSortSubtask)(unsafe.Pointer(pTask)).Ffile2.FpFd == 0 {
				rc = _vdbeSorterOpenTempFile(tls, db, (*TSortSubtask)(unsafe.Pointer(pTask)).Ffile2.FiEof, pTask+80)
				(*TSortSubtask)(unsafe.Pointer(pTask)).Ffile2.FiEof = 0
			}
			if rc == SQLITE_OK {
				(*(*TSorterFile)(unsafe.Pointer(pIncr + 40 + 1*16))).FpFd = (*TSortSubtask)(unsafe.Pointer(pTask)).Ffile2.FpFd
				(*TIncrMerger)(unsafe.Pointer(pIncr)).FiStartOff = (*TSortSubtask)(unsafe.Pointer(pTask)).Ffile2.FiEof
				(*TSortSubtask)(unsafe.Pointer(pTask)).Ffile2.FiEof += int64(mxSz)
			}
		}
	}
	if rc == SQLITE_OK && (*TIncrMerger)(unsafe.Pointer(pIncr)).FbUseThread != 0 {
		rc = _vdbeIncrPopulate(tls, pIncr)
	}
	if rc == SQLITE_OK && (libc.Bool(false) || eMode != 1) {
		rc = _vdbePmaReaderNext(tls, pReadr)
	}
	return rc
}

func _vdbeSorterAddToTree(tls *libc.TLS, pTask uintptr, nDepth int32, iSeq int32, pRoot uintptr, pLeaf uintptr) (r int32) {
	var i, iIter, nDiv, rc int32
	var p, pIncr, pNew, pReadr uintptr
	rc = SQLITE_OK
	nDiv = int32(1)
	p = pRoot
	rc = _vdbeIncrMergerNew(tls, pTask, pLeaf, unsafe.Pointer(&pIncr))
	i = int32(1)
	for {
		if !(i < nDepth) {
			break
		}
		nDiv = nDiv * 16
		goto _1
	_1:
		;
		i = i + 1
	}
	i = int32(1)
	for {
		if !(i < nDepth && rc == SQLITE_OK) {
			break
		}
		iIter = iSeq / nDiv % 16
		pReadr = (*TMergeEngine)(unsafe.Pointer(p)).FaReadr + uintptr(iIter)*80
		if (*TPmaReader)(unsafe.Pointer(pReadr)).FpIncr == 0 {
			pNew = _vdbeMergeEngineNew(tls, int32(SORTER_MAX_MERGE_COUNT))
			if pNew == 0 {
				rc = int32(SQLITE_NOMEM)
			} else {
				rc = _vdbeIncrMergerNew(tls, pTask, pNew, unsafe.Pointer(pReadr+72))
			}
		}
		if rc == SQLITE_OK {
			p = (*TIncrMerger)(unsafe.Pointer((*TPmaReader)(unsafe.Pointer(pReadr)).FpIncr)).FpMerger
			nDiv = nDiv / 16
		}
		goto _2
	_2:
		;
		i = i + 1
	}
	if rc == SQLITE_OK {
		(*(*TPmaReader)(unsafe.Pointer((*TMergeEngine)(unsafe.Pointer(p)).FaReadr + uintptr(iSeq%16)*80))).FpIncr = pIncr
	} else {
		_vdbeIncrFree(tls, pIncr)
	}
	return rc
}

func _vdbeSorterFlushThread(tls *libc.TLS, pCtx uintptr) (r uintptr) {
	var pTask uintptr
	var rc int32
	pTask = pCtx
	rc = _vdbeSorterListToPMA(tls, pTask, pTask+32)
	(*TSortSubtask)(unsafe.Pointer(pTask)).FbDone = int32(1)
	return uintptr(int64(rc))
}

func _vdbeSorterMerge(tls *libc.TLS, pTask uintptr, p1 uintptr, p2 uintptr) (r uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var pFinal uintptr
	var pp unsafe.Pointer
	var res int32
	var _ int32
	pFinal = uintptr(0)
	pp = unsafe.Pointer(&pFinal)
	*(*int32)(unsafe.Pointer(bp)) = 0
	for {
		res = (*(*func(*libc.TLS, uintptr, uintptr, uintptr, int32, uintptr, int32) int32)(unsafe.Pointer(&struct{ uintptr }{(*TSortSubtask)(unsafe.Pointer(pTask)).FxCompare})))(tls, pTask, bp, p1+uintptr(16), (*TSorterRecord)(unsafe.Pointer(p1)).FnVal, p2+uintptr(16), (*TSorterRecord)(unsafe.Pointer(p2)).FnVal)
		if res <= 0 {
			*(*uintptr)(pp) = p1
			pp = unsafe.Pointer(p1 + 8)
			p1 = *(*uintptr)(unsafe.Pointer(p1 + 8))
			if p1 == 0 {
				*(*uintptr)(pp) = p2
				break
			}
		} else {
			*(*uintptr)(pp) = p2
			pp = unsafe.Pointer(p2 + 8)
			p2 = *(*uintptr)(unsafe.Pointer(p2 + 8))
			*(*int32)(unsafe.Pointer(bp)) = 0
			if p2 == 0 {
				*(*uintptr)(pp) = p1
				break
			}
		}
		goto _1
	_1:
	}
	return pFinal
}

func _vdbeSorterRecordFree(tls *libc.TLS, db uintptr, pRecord uintptr) {
	var p, pNext uintptr
	p = pRecord
	for {
		if !(p != 0) {
			break
		}
		pNext = *(*uintptr)(unsafe.Pointer(p + 8))
		_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), p)
		goto _1
	_1:
		;
		p = pNext
	}
}

func _vdbeSorterRowkey(tls *libc.TLS, pSorter uintptr, pnKey unsafe.Pointer) (r uintptr) {
	var pKey, pReader uintptr
	if (*TVdbeSorter)(unsafe.Pointer(pSorter)).FbUsePMA != 0 {
		if (*TVdbeSorter)(unsafe.Pointer(pSorter)).FbUseThreads != 0 {
			pReader = (*TVdbeSorter)(unsafe.Pointer(pSorter)).FpReader
		} else {
			pReader = (*TMergeEngine)(unsafe.Pointer((*TVdbeSorter)(unsafe.Pointer(pSorter)).FpMerger)).FaReadr + uintptr(*(*int32)(unsafe.Pointer((*TMergeEngine)(unsafe.Pointer((*TVdbeSorter)(unsafe.Pointer(pSorter)).FpMerger)).FaTree + 1*4)))*80
		}
		*(*int32)(pnKey) = (*TPmaReader)(unsafe.Pointer(pReader)).FnKey
		pKey = (*TPmaReader)(unsafe.Pointer(pReader)).FaKey
	} else {
		*(*int32)(pnKey) = (*TSorterRecord)(unsafe.Pointer((*TVdbeSorter)(unsafe.Pointer(pSorter)).Flist.FpList)).FnVal
		pKey = (*TVdbeSorter)(unsafe.Pointer(pSorter)).Flist.FpList + uintptr(16)
	}
	return pKey
}

type t__predefined_ptrdiff_t = int64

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

type TCallCount = struct {
	FnValue Ti64
	FnStep  Ti64
	FnTotal Ti64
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

type TFts5Cursor = struct {
	Fbase         Tsqlite3_vtab_cursor
	FpNext        uintptr
	FaColumnSize  uintptr
	FiCsrId       Ti64
	FePlan        int32
	FbDesc        int32
	FiFirstRowid  Ti64
	FiLastRowid   Ti64
	FpStmt        uintptr
	FpExpr        uintptr
	FpSorter      uintptr
	Fcsrflags     int32
	FiSpecial     Ti64
	FzRank        uintptr
	FzRankArgs    uintptr
	FpRank        uintptr
	FnRankArg     int32
	FapRankArg    uintptr
	FpRankArgStmt uintptr
	FpAux         uintptr
	FpAuxdata     uintptr
	FaInstIter    uintptr
	FnInstAlloc   int32
	FnInstCount   int32
	FaInst        uintptr
}

type TFts5DoclistIter = struct {
	FaEof     uintptr
	FiRowid   Ti64
	FaPoslist uintptr
	FnPoslist int32
	FnSize    int32
}

type TFts5ExprNode = struct {
	FeType    int32
	FbEof     int32
	FbNomatch int32
	FiHeight  int32
	FxNext    uintptr
	FiRowid   Ti64
	FpNear    uintptr
	FnChild   int32
}

type TFts5Index = struct {
	FpConfig            uintptr
	FzDataTbl           uintptr
	FnWorkUnit          int32
	FpHash              uintptr
	FnPendingData       int32
	FiWriteRowid        Ti64
	FbDelete            int32
	FnContentlessDelete int32
	FnPendingRow        int32
	Frc                 int32
	FflushRc            int32
	FpReader            uintptr
	FpWriter            uintptr
	FpDeleter           uintptr
	FpIdxWriter         uintptr
	FpIdxDeleter        uintptr
	FpIdxSelect         uintptr
	FpIdxNextSelect     uintptr
	FnRead              int32
	FpDeleteFromIdx     uintptr
	FpDataVersion       uintptr
	FiStructVersion     Ti64
	FpStruct            uintptr
}

type TFts5IndexIter = struct {
	FiRowid Ti64
	FpData  uintptr
	FnData  int32
	FbEof   Tu8
}

type TFts5IntegrityCtx = struct {
	FiRowid   Ti64
	FiCol     int32
	FszCol    int32
	Fcksum    Tu64
	FpTermset uintptr
	FpConfig  uintptr
}

type TFts5Iter = struct {
	Fbase           TFts5IndexIter
	FpTokenDataIter uintptr
	FpIndex         uintptr
	Fposlist        TFts5Buffer
	FpColset        uintptr
	FxSetOutputs    uintptr
	FnSeg           int32
	FbRev           int32
	FbSkipEmpty     Tu8
	FiSwitchRowid   Ti64
	FaFirst         uintptr
}

type TFts5LookaheadReader = struct {
	Fa          uintptr
	Fn          int32
	Fi          int32
	FiPos       Ti64
	FiLookahead Ti64
}

type TFts5NearTrimmer = struct {
	Freader TFts5LookaheadReader
	Fwriter TFts5PoslistWriter
	FpOut   uintptr
}

type TFts5PoslistReader = struct {
	Fa     uintptr
	Fn     int32
	Fi     int32
	FbFlag Tu8
	FbEof  Tu8
	FiPos  Ti64
}

type TFts5PoslistWriter = struct{ FiPrev Ti64 }

type TFts5Sorter = struct {
	FpStmt    uintptr
	FiRowid   Ti64
	FaPoslist uintptr
	FnIdx     int32
}

type TFts5Storage = struct {
	FpConfig      uintptr
	FpIndex       uintptr
	FbTotalsValid int32
	FnTotalRow    Ti64
	FaTotalSize   uintptr
	FpSavedRow    uintptr
	FaStmt        [12]uintptr
}

type TFts5Structure = struct {
	FnRef          int32
	FnWriteCounter Tu64
	FnOriginCntr   Tu64
	FnSegment      int32
	FnLevel        int32
}

type TFts5TokenDataIter = struct {
	FnMapAlloc      Ti64
	FnMap           Ti64
	FaMap           uintptr
	Fterms          TFts5Buffer
	FnIter          Ti64
	FnIterAlloc     Ti64
	FaPoslistReader uintptr
	FaPoslistToIter uintptr
}

type TFts5TokenDataMap = struct {
	FiRowid Ti64
	FiPos   Ti64
	FiIter  int32
	FnByte  int32
}

type TIncrMerger = struct {
	FpTask      uintptr
	FpMerger    uintptr
	FiStartOff  Ti64
	FmxSz       int32
	FbEof       int32
	FbUseThread int32
	FaFile      [2]TSorterFile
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

type TMemValue = struct {
	Fi      [0]Ti64
	FnZero  [0]int32
	FzPType [0]uintptr
	FpDef   [0]uintptr
	Fr      float64
}

type TNtileCtx = struct {
	FnTotal Ti64
	FnParam Ti64
	FiRow   Ti64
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

type TPagerSavepoint = struct {
	FiOffset            Ti64
	FiHdrOffset         Ti64
	FpInSavepoint       uintptr
	FnOrig              TPgno
	FiSubRec            TPgno
	FbTruncateOnRelease int32
	FaWalData           [4]Tu32
}

type TPmaReader = struct {
	FiReadOff Ti64
	FiEof     Ti64
	FnAlloc   int32
	FnKey     int32
	FpFd      uintptr
	FaAlloc   uintptr
	FaKey     uintptr
	FaBuffer  uintptr
	FnBuffer  int32
	FaMap     uintptr
	FpIncr    uintptr
}

type TPmaWriter = struct {
	FeFWErr    int32
	FaBuffer   uintptr
	FnBuffer   int32
	FiBufStart int32
	FiBufEnd   int32
	FiWriteOff Ti64
	FpFd       uintptr
	FnPmaSpill Tu64
}

type TPragmaVtabCursor = struct {
	Fbase    Tsqlite3_vtab_cursor
	FpPragma uintptr
	FiRowid  Tsqlite_int64
	FazArg   [2]uintptr
}

type TPrefixMerger = struct {
	Fiter  TFts5DoclistIter
	FiPos  Ti64
	FiOff  int32
	FaPos  uintptr
	FpNext uintptr
}

type TRowSetEntry = struct {
	Fv      Ti64
	FpRight uintptr
	FpLeft  uintptr
}

type TSortSubtask = struct {
	FpThread   uintptr
	FbDone     int32
	FnPMA      int32
	FpSorter   uintptr
	FpUnpacked uintptr
	Flist      TSorterList
	FxCompare  TSorterCompare
	Ffile      TSorterFile
	Ffile2     TSorterFile
	FnSpill    Tu64
}

type TSorterFile = struct {
	FpFd  uintptr
	FiEof Ti64
}

type TSorterList = struct {
	FpList   uintptr
	FaMemory uintptr
	FszPMA   Ti64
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

type TSrcItem = struct {
	FzName  uintptr
	FzAlias uintptr
	FpSTab  uintptr
	Ffg     struct {
		Fjointype Tu8
		F__ccgo4  uint32
	}
	FiCursor int32
	FcolUsed TBitmask
	Fu1      struct {
		FpFuncArg   [0]uintptr
		FnRow       [0]Tu32
		FzIndexedBy uintptr
	}
	Fu2 struct {
		FpCteUse  [0]uintptr
		FpIBIndex uintptr
	}
	Fu3 struct {
		FpUsing [0]uintptr
		FpOn    uintptr
	}
	Fu4 struct {
		FzDatabase [0]uintptr
		FpSubq     [0]uintptr
		FpSchema   uintptr
	}
}

type TVdbeCursor = struct {
	FeCurType       Tu8
	FiDb            Ti8
	FnullRow        Tu8
	FdeferredMoveto Tu8
	FisTable        Tu8
	F__ccgo_align5  [3]byte
	F__ccgo8        uint8
	FseekHit        Tu16
	Fub             struct {
		FaAltMap [0]uintptr
		FpBtx    uintptr
	}
	FseqCount    Ti64
	FcacheStatus Tu32
	FseekResult  int32
	FpAltCursor  uintptr
	Fuc          struct {
		FpVCur   [0]uintptr
		FpSorter [0]uintptr
		FpCursor uintptr
	}
	FpKeyInfo     uintptr
	FiHdrOffset   Tu32
	FpgnoRoot     TPgno
	FnField       Ti16
	FnHdrParsed   Tu16
	FmovetoTarget Ti64
	FaOffset      uintptr
	FaRow         uintptr
	FpayloadSize  Tu32
	FszRow        Tu32
	FpCache       uintptr
}

type TVdbeSorter = struct {
	FmnPmaSize   int32
	FmxPmaSize   int32
	FmxKeysize   int32
	Fpgsz        int32
	FpReader     uintptr
	FpMerger     uintptr
	Fdb          uintptr
	FpKeyInfo    uintptr
	FpUnpacked   uintptr
	Flist        TSorterList
	FiMemory     int32
	FnMemory     int32
	FbUsePMA     Tu8
	FbUseThreads Tu8
	FiPrev       Tu8
	FnTask       Tu8
	FtypeMask    Tu8
}

type TVdbeTxtBlbCache = struct {
	FpCValue     uintptr
	FiOffset     Ti64
	FiCol        int32
	FcacheStatus Tu32
	FcolCacheCtr Tu32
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

type TWhereClause = struct {
	FpWInfo  uintptr
	FpOuter  uintptr
	Fop      Tu8
	FhasOr   Tu8
	FnTerm   int32
	FnSlot   int32
	FnBase   int32
	Fa       uintptr
	FaStatic [8]TWhereTerm
}

type TWhereTerm = struct {
	FpExpr      uintptr
	FpWC        uintptr
	FtruthProb  TLogEst
	FwtFlags    Tu16
	FeOperator  Tu16
	FnChild     Tu8
	FeMatchOp   Tu8
	FiParent    int32
	FleftCursor int32
	Fu          struct {
		FpOrInfo  [0]uintptr
		FpAndInfo [0]uintptr
		Fx        struct {
			FleftColumn int32
			FiField     int32
		}
	}
	FprereqRight TBitmask
	FprereqAll   TBitmask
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

type Tsqlite3_index_info = struct {
	FnConstraint      int32
	FaConstraint      uintptr
	FnOrderBy         int32
	FaOrderBy         uintptr
	FaConstraintUsage uintptr
	FidxNum           int32
	FidxStr           uintptr
	FneedToFreeIdxStr int32
	ForderByConsumed  int32
	FestimatedCost    float64
	FestimatedRows    Tsqlite3_int64
	FidxFlags         int32
	FcolUsed          Tsqlite3_uint64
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

const SQLITE_MAX_MMAP_SIZE = 2147418112

func _sqlite3OsFetch(tls *libc.TLS, id uintptr, iOff Ti64, iAmt int32, pp uintptr) (r int32) {
	return (*(*func(*libc.TLS, uintptr, Tsqlite3_int64, int32, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_io_methods)(unsafe.Pointer((*Tsqlite3_file)(unsafe.Pointer(id)).FpMethods)).FxFetch})))(tls, id, iOff, iAmt, pp)
}

func _sqlite3OsUnfetch(tls *libc.TLS, id uintptr, iOff Ti64, p uintptr) (r int32) {
	return (*(*func(*libc.TLS, uintptr, Tsqlite3_int64, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_io_methods)(unsafe.Pointer((*Tsqlite3_file)(unsafe.Pointer(id)).FpMethods)).FxUnfetch})))(tls, id, iOff, p)
}

func _vdbeSorterOpenTempFile(tls *libc.TLS, db uintptr, nExtend Ti64, ppFd uintptr) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var _ Ti64
	var _ int32
	if _sqlite3FaultSim(tls, int32(202)) != 0 {
		return int32(3338)
	}
	*(*int32)(unsafe.Pointer(bp)) = _sqlite3OsOpenMalloc(tls, (*Tsqlite3)(unsafe.Pointer(db)).FpVfs, uintptr(0), unsafe.Pointer(ppFd), int32(4126), bp)
	if *(*int32)(unsafe.Pointer(bp)) == SQLITE_OK {
		*(*Ti64)(unsafe.Pointer(bp + 8)) = int64(SQLITE_MAX_MMAP_SIZE)
		_sqlite3OsFileControlHint(tls, *(*uintptr)(unsafe.Pointer(ppFd)), int32(SQLITE_FCNTL_MMAP_SIZE), bp+8)
		if nExtend > 0 {
			_vdbeSorterExtendFile(tls, db, *(*uintptr)(unsafe.Pointer(ppFd)), nExtend)
		}
	}
	return *(*int32)(unsafe.Pointer(bp))
}

func _sqlite3Fts5DecodeLocaleValue(tls *libc.TLS, pVal uintptr, ppText unsafe.Pointer, pnText unsafe.Pointer, ppLoc unsafe.Pointer, pnLoc unsafe.Pointer) (r int32) {
	var n, nLoc int32
	var p uintptr
	p = Xsqlite3_value_blob(tls, pVal)
	n = Xsqlite3_value_bytes(tls, pVal)
	nLoc = 0
	nLoc = int32(16)
	for {
		if !(*(*int8)(unsafe.Pointer(p + uintptr(nLoc))) != 0) {
			break
		}
		if nLoc == n-1 {
			return int32(SQLITE_MISMATCH)
		}
		goto _1
	_1:
		;
		nLoc = nLoc + 1
	}
	*(*uintptr)(ppLoc) = p + uintptr(16)
	*(*int32)(pnLoc) = nLoc - int32(16)
	*(*uintptr)(ppText) = p + uintptr(nLoc+1)
	*(*int32)(pnText) = n - nLoc - 1
	return SQLITE_OK
}

func _write32bits(tls *libc.TLS, fd uintptr, offset Ti64, val Tu32) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var _ [4]int8
	_sqlite3Put4byte(tls, unsafe.Pointer(bp), val)
	return _sqlite3OsWrite(tls, fd, bp, int32(4), offset)
}

func _freeCursorWithCache(tls *libc.TLS, p uintptr, pCx uintptr) {
	var pCache uintptr
	pCache = (*TVdbeCursor)(unsafe.Pointer(pCx)).FpCache
	libc.SetBitFieldPtr8Uint32(pCx+8, uint32(0), 4, 0x10)
	(*TVdbeCursor)(unsafe.Pointer(pCx)).FpCache = uintptr(0)
	if (*TVdbeTxtBlbCache)(unsafe.Pointer(pCache)).FpCValue != 0 {
		_sqlite3RCStrUnref(tls, (*TVdbeTxtBlbCache)(unsafe.Pointer(pCache)).FpCValue)
		(*TVdbeTxtBlbCache)(unsafe.Pointer(pCache)).FpCValue = uintptr(0)
	}
	_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).Fdb), pCache)
	_sqlite3VdbeFreeCursorNN(tls, p, pCx)
}

func _sqlite3BtreeIncrVacuum(tls *libc.TLS, p uintptr) (r int32) {
	var nFin, nFree, nOrig TPgno
	var pBt uintptr
	var rc int32
	pBt = (*TBtree)(unsafe.Pointer(p)).FpBt
	_sqlite3BtreeEnter(tls, p)
	if !((*TBtShared)(unsafe.Pointer(pBt)).FautoVacuum != 0) {
		rc = int32(SQLITE_DONE)
	} else {
		nOrig = _btreePagecount(tls, pBt)
		nFree = _sqlite3Get4byte(tls, unsafe.Pointer((*TMemPage)(unsafe.Pointer((*TBtShared)(unsafe.Pointer(pBt)).FpPage1)).FaData+36))
		nFin = _finalDbSize(tls, pBt, nOrig, nFree)
		if nOrig < nFin || nFree >= nOrig {
			rc = _sqlite3CorruptError(tls, int32(77355))
		} else {
			if nFree > 0 {
				rc = _saveAllCursors(tls, pBt, uint32(0), uintptr(0))
				if rc == SQLITE_OK {
					_invalidateAllOverflowCache(tls, pBt)
					rc = _incrVacuumStep(tls, pBt, nFin, nOrig, 0)
				}
				if rc == SQLITE_OK {
					rc = _sqlite3PagerWrite(tls, (*TMemPage)(unsafe.Pointer((*TBtShared)(unsafe.Pointer(pBt)).FpPage1)).FpDbPage)
					_sqlite3Put4byte(tls, unsafe.Pointer((*TMemPage)(unsafe.Pointer((*TBtShared)(unsafe.Pointer(pBt)).FpPage1)).FaData+28), (*TBtShared)(unsafe.Pointer(pBt)).FnPage)
				}
			} else {
				rc = int32(SQLITE_DONE)
			}
		}
	}
	_sqlite3BtreeLeave(tls, p)
	return rc
}
