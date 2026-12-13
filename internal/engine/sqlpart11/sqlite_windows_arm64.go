//go:build windows && arm64

// Code generated from modernc.org/sqlite v1.63.0. DO NOT EDIT.
package sqlpart11

import (
	libc "modernc.org/libc"
	unsafe "unsafe"
)

var _ unsafe.Pointer

func callbackXsqlite3_mutex_alloc() func(tls *libc.TLS, id int32) (r uintptr) {
	return Xsqlite3_mutex_alloc
}
func callbackXsqlite3_backup_finish() func(tls *libc.TLS, p uintptr) (r int32) {
	return Xsqlite3_backup_finish
}
func callbackXsqlite3_result_subtype() func(tls *libc.TLS, pCtx uintptr, eSubtype uint32) {
	return Xsqlite3_result_subtype
}
func callbackXsqlite3_overload_function() func(tls *libc.TLS, db uintptr, zName uintptr, nArg int32) (r int32) {
	return Xsqlite3_overload_function
}
func callbackXsqlite3_backup_step() func(tls *libc.TLS, p uintptr, nPage int32) (r int32) {
	return Xsqlite3_backup_step
}
func callbackXsqlite3_value_pointer() func(tls *libc.TLS, pVal uintptr, zPType uintptr) (r uintptr) {
	return Xsqlite3_value_pointer
}

//go:linkname Xsqlite3_initialize goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_initialize
func Xsqlite3_initialize(tls *libc.TLS) (r int32)

//go:linkname _sqlite3MutexInit goforj.dev/sqlite/internal/engine/sqlbase._sqlite3MutexInit
func _sqlite3MutexInit(tls *libc.TLS) (r int32)

//go:linkname _sqlite3Config goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Config
var _sqlite3Config TSqlite3Config

//go:linkname _sqlite3BtreePager goforj.dev/sqlite/internal/engine/sqlbase._sqlite3BtreePager
func _sqlite3BtreePager(tls *libc.TLS, p uintptr) (r uintptr)

//go:linkname _sqlite3OsFileSize goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3OsFileSize
func _sqlite3OsFileSize(tls *libc.TLS, id uintptr, pSize uintptr) (r int32)

//go:linkname _sqlite3OsTruncate goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3OsTruncate
func _sqlite3OsTruncate(tls *libc.TLS, id uintptr, size Ti64) (r int32)

//go:linkname _sqlite3BitvecDestroy goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3BitvecDestroy
func _sqlite3BitvecDestroy(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3PagerGet goforj.dev/sqlite/internal/engine/sqlbase._sqlite3PagerGet
func _sqlite3PagerGet(tls *libc.TLS, pPager uintptr, pgno TPgno, ppPage uintptr, flags int32) (r int32)

//go:linkname _btreePageFromDbPage goforj.dev/sqlite/internal/engine/sqlpart2._btreePageFromDbPage
func _btreePageFromDbPage(tls *libc.TLS, pDbPage uintptr, pgno TPgno, pBt uintptr) (r uintptr)

//go:linkname _sqlite3PagerLookup goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3PagerLookup
func _sqlite3PagerLookup(tls *libc.TLS, pPager uintptr, pgno TPgno) (r uintptr)

//go:linkname _sqlite3BitvecCreate goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3BitvecCreate
func _sqlite3BitvecCreate(tls *libc.TLS, iSize Tu32) (r uintptr)

//go:linkname _sqlite3BitvecSet goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3BitvecSet
func _sqlite3BitvecSet(tls *libc.TLS, p uintptr, i Tu32) (r int32)

//go:linkname _sqlite3OsFileControl goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3OsFileControl
func _sqlite3OsFileControl(tls *libc.TLS, id uintptr, op int32, pArg uintptr) (r int32)

//go:linkname Xsqlite3_stricmp goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_stricmp
func Xsqlite3_stricmp(tls *libc.TLS, zLeft uintptr, zRight uintptr) (r int32)

//go:linkname Xsqlite3_vmprintf goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_vmprintf
func Xsqlite3_vmprintf(tls *libc.TLS, zFormat uintptr, ap Tva_list) (r uintptr)

//go:linkname Xsqlite3_free goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_free
func Xsqlite3_free(tls *libc.TLS, p uintptr)

//go:linkname __ccgo_ts goforj.dev/sqlite/internal/engine/sqlbase.__ccgo_ts
var __ccgo_ts uintptr

//go:linkname _sqlite3Malloc goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Malloc
func _sqlite3Malloc(tls *libc.TLS, n Tu64) (r uintptr)

//go:linkname Xsqlite3_result_value goforj.dev/sqlite/internal/engine/sqlpart3.Xsqlite3_result_value
func Xsqlite3_result_value(tls *libc.TLS, pCtx uintptr, pValue uintptr)

//go:linkname _sqlite3VdbeIntValue goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeIntValue
func _sqlite3VdbeIntValue(tls *libc.TLS, pMem uintptr) (r Ti64)

//go:linkname _fts5IndexPrepareStmt goforj.dev/sqlite/internal/engine/sqlpart9._fts5IndexPrepareStmt
func _fts5IndexPrepareStmt(tls *libc.TLS, p uintptr, ppStmt unsafe.Pointer, zSql uintptr) (r int32)

//go:linkname Xsqlite3_mprintf goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_mprintf
func Xsqlite3_mprintf(tls *libc.TLS, zFormat uintptr, va uintptr) (r uintptr)

//go:linkname Xsqlite3_bind_int64 goforj.dev/sqlite/internal/engine/sqlpart7.Xsqlite3_bind_int64
func Xsqlite3_bind_int64(tls *libc.TLS, pStmt uintptr, i int32, iValue Tsqlite_int64) (r int32)

//go:linkname Xsqlite3_bind_blob goforj.dev/sqlite/internal/engine/sqlpart3.Xsqlite3_bind_blob
func Xsqlite3_bind_blob(tls *libc.TLS, pStmt uintptr, i int32, zData uintptr, nData int32, __ccgo_fp_xDel uintptr) (r int32)

//go:linkname Xsqlite3_step goforj.dev/sqlite/internal/engine/sqlpart7.Xsqlite3_step
func Xsqlite3_step(tls *libc.TLS, pStmt uintptr) (r int32)

//go:linkname Xsqlite3_reset goforj.dev/sqlite/internal/engine/sqlpart7.Xsqlite3_reset
func Xsqlite3_reset(tls *libc.TLS, pStmt uintptr) (r int32)

//go:linkname Xsqlite3_bind_null goforj.dev/sqlite/internal/engine/sqlpart3.Xsqlite3_bind_null
func Xsqlite3_bind_null(tls *libc.TLS, pStmt uintptr, i int32) (r int32)

//go:linkname Xsqlite3_mutex_enter goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_mutex_enter
func Xsqlite3_mutex_enter(tls *libc.TLS, p uintptr)

//go:linkname Xsqlite3_mutex_leave goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_mutex_leave
func Xsqlite3_mutex_leave(tls *libc.TLS, p uintptr)

//go:linkname Xsqlite3_file_control goforj.dev/sqlite/internal/engine/sqlpart6.Xsqlite3_file_control
func Xsqlite3_file_control(tls *libc.TLS, db uintptr, zDbName uintptr, op int32, pArg uintptr) (r int32)

//go:linkname _memdb_io_methods goforj.dev/sqlite/internal/engine/sqlbase._memdb_io_methods
var _memdb_io_methods Tsqlite3_io_methods

//go:linkname _sqlite3BackupRestart goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3BackupRestart
func _sqlite3BackupRestart(tls *libc.TLS, pBackup uintptr)

//go:linkname _sqlite3PcacheMakeClean goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3PcacheMakeClean
func _sqlite3PcacheMakeClean(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3MutexAlloc goforj.dev/sqlite/internal/engine/sqlbase._sqlite3MutexAlloc
func _sqlite3MutexAlloc(tls *libc.TLS, id int32) (r uintptr)

//go:linkname _sqlite3SharedCacheList goforj.dev/sqlite/internal/engine/sqlbase._sqlite3SharedCacheList
var _sqlite3SharedCacheList uintptr

//go:linkname Xsqlite3_mutex_free goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_mutex_free
func Xsqlite3_mutex_free(tls *libc.TLS, p uintptr)

//go:linkname _getCellInfo goforj.dev/sqlite/internal/engine/sqlpart5._getCellInfo
func _getCellInfo(tls *libc.TLS, pCur uintptr)

//go:linkname _accessPayload goforj.dev/sqlite/internal/engine/sqlpart0._accessPayload
func _accessPayload(tls *libc.TLS, pCur uintptr, offset Tu32, amt Tu32, pBuf uintptr, eOp int32) (r int32)

//go:linkname _btreeReleaseAllCursorPages goforj.dev/sqlite/internal/engine/sqlpart2._btreeReleaseAllCursorPages
func _btreeReleaseAllCursorPages(tls *libc.TLS, pCur uintptr)

//go:linkname _sqlite3BtreeEnter goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3BtreeEnter
func _sqlite3BtreeEnter(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3BtreeClearCursor goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3BtreeClearCursor
func _sqlite3BtreeClearCursor(tls *libc.TLS, pCur uintptr)

//go:linkname _sqlite3BtreeLeave goforj.dev/sqlite/internal/engine/sqlbase._sqlite3BtreeLeave
func _sqlite3BtreeLeave(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3PagerRollback goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3PagerRollback
func _sqlite3PagerRollback(tls *libc.TLS, pPager uintptr) (r int32)

//go:linkname _sqlite3Get4byte goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Get4byte
func _sqlite3Get4byte(tls *libc.TLS, p unsafe.Pointer) (r Tu32)

//go:linkname _sqlite3PcacheRelease goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3PcacheRelease
func _sqlite3PcacheRelease(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3BeginBenignMalloc goforj.dev/sqlite/internal/engine/sqlbase._sqlite3BeginBenignMalloc
func _sqlite3BeginBenignMalloc(tls *libc.TLS)

//go:linkname _sqlite3EndBenignMalloc goforj.dev/sqlite/internal/engine/sqlbase._sqlite3EndBenignMalloc
func _sqlite3EndBenignMalloc(tls *libc.TLS)

//go:linkname _sqlite3JournalIsInMemory goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3JournalIsInMemory
func _sqlite3JournalIsInMemory(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _sqlite3OsClose goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3OsClose
func _sqlite3OsClose(tls *libc.TLS, pId uintptr)

//go:linkname _sqlite3OsSync goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3OsSync
func _sqlite3OsSync(tls *libc.TLS, id uintptr, flags int32) (r int32)

//go:linkname _sqlite3OsWrite goforj.dev/sqlite/internal/engine/sqlbase._sqlite3OsWrite
func _sqlite3OsWrite(tls *libc.TLS, id uintptr, pBuf uintptr, amt int32, offset Ti64) (r int32)

//go:linkname _zeroHdr goforj.dev/sqlite/internal/engine/sqlbase._zeroHdr
var _zeroHdr [28]int8

//go:linkname _sqlite3OsDelete goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3OsDelete
func _sqlite3OsDelete(tls *libc.TLS, pVfs uintptr, zPath uintptr, dirSync int32) (r int32)

//go:linkname _numberOfCachePages goforj.dev/sqlite/internal/engine/sqlpart9._numberOfCachePages
func _numberOfCachePages(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _sqlite3WalEndWriteTransaction goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3WalEndWriteTransaction
func _sqlite3WalEndWriteTransaction(tls *libc.TLS, pWal uintptr) (r int32)

//go:linkname _pager_truncate goforj.dev/sqlite/internal/engine/sqlpart2._pager_truncate
func _pager_truncate(tls *libc.TLS, pPager uintptr, nPage TPgno) (r int32)

//go:linkname _walLockShared goforj.dev/sqlite/internal/engine/sqlpart9._walLockShared
func _walLockShared(tls *libc.TLS, pWal uintptr, lockIdx int32) (r int32)

//go:linkname _walUnlockShared goforj.dev/sqlite/internal/engine/sqlpart9._walUnlockShared
func _walUnlockShared(tls *libc.TLS, pWal uintptr, lockIdx int32)

//go:linkname _pagerUnlockDb goforj.dev/sqlite/internal/engine/sqlpart3._pagerUnlockDb
func _pagerUnlockDb(tls *libc.TLS, pPager uintptr, eLock int32) (r int32)

//go:linkname _pager_playback goforj.dev/sqlite/internal/engine/sqlpart6._pager_playback
func _pager_playback(tls *libc.TLS, pPager uintptr, isHot int32) (r int32)

//go:linkname _sqlite3WalEndReadTransaction goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3WalEndReadTransaction
func _sqlite3WalEndReadTransaction(tls *libc.TLS, pWal uintptr)

//go:linkname _sqlite3OsDeviceCharacteristics goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3OsDeviceCharacteristics
func _sqlite3OsDeviceCharacteristics(tls *libc.TLS, id uintptr) (r int32)

//go:linkname _sqlite3OsUnfetch goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3OsUnfetch
func _sqlite3OsUnfetch(tls *libc.TLS, id uintptr, iOff Ti64, p uintptr) (r int32)

//go:linkname _setGetterMethod goforj.dev/sqlite/internal/engine/sqlpart6._setGetterMethod
func _setGetterMethod(tls *libc.TLS, pPager uintptr)

//go:linkname _unlockBtreeIfUnused goforj.dev/sqlite/internal/engine/sqlpart2._unlockBtreeIfUnused
func _unlockBtreeIfUnused(tls *libc.TLS, pBt uintptr)

//go:linkname _sqlite3WalCheckpoint goforj.dev/sqlite/internal/engine/sqlinit._sqlite3WalCheckpoint
func _sqlite3WalCheckpoint(tls *libc.TLS, pWal uintptr, db uintptr, eMode int32, __ccgo_fp_xBusy uintptr, pBusyArg uintptr, sync_flags int32, nBuf int32, zBuf uintptr, pnLog uintptr, pnCkpt uintptr) (r int32)

//go:linkname _sqlite3OsFileControlHint goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3OsFileControlHint
func _sqlite3OsFileControlHint(tls *libc.TLS, id uintptr, op int32, pArg uintptr)

//go:linkname Xsqlite3_log goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_log
func Xsqlite3_log(tls *libc.TLS, iErrCode int32, zFormat uintptr, va uintptr)

//go:linkname _walIndexClose goforj.dev/sqlite/internal/engine/sqlpart2._walIndexClose
func _walIndexClose(tls *libc.TLS, pWal uintptr, isDelete int32)

//go:linkname _pager_error goforj.dev/sqlite/internal/engine/sqlpart2._pager_error
func _pager_error(tls *libc.TLS, pPager uintptr, rc int32) (r int32)

//go:linkname _pcache1Free goforj.dev/sqlite/internal/engine/sqlbase._pcache1Free
func _pcache1Free(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3DbFree__ccgo_gp goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbFree__ccgo_gp
func _sqlite3DbFree__ccgo_gp(tls *libc.TLS, db unsafe.Pointer, p uintptr)

//go:linkname _freeTempSpace goforj.dev/sqlite/internal/engine/sqlpart9._freeTempSpace
func _freeTempSpace(tls *libc.TLS, pBt uintptr)

//go:linkname _newDatabase goforj.dev/sqlite/internal/engine/sqlpart6._newDatabase
func _newDatabase(tls *libc.TLS, pBt uintptr) (r int32)

//go:linkname _sqlite3MallocZero goforj.dev/sqlite/internal/engine/sqlbase._sqlite3MallocZero
func _sqlite3MallocZero(tls *libc.TLS, n Tu64) (r uintptr)

//go:linkname _sqlite3OsOpen goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3OsOpen
func _sqlite3OsOpen(tls *libc.TLS, pVfs uintptr, zPath uintptr, pFile uintptr, flags int32, pFlagsOut uintptr) (r int32)

//go:linkname _pagerFixMaplimit goforj.dev/sqlite/internal/engine/sqlpart9._pagerFixMaplimit
func _pagerFixMaplimit(tls *libc.TLS, pPager uintptr)

//go:linkname _walSehTry goforj.dev/sqlite/internal/engine/sqlpart9._walSehTry
func _walSehTry(tls *libc.TLS, pWal uintptr, __ccgo_fp_xBody uintptr, pArg uintptr, __ccgo_fp_xOnFault uintptr) (r int32)

//go:linkname _sqlite3OsSleep goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3OsSleep
func _sqlite3OsSleep(tls *libc.TLS, pVfs uintptr, nMicro int32) (r int32)

//go:linkname _walIndexPage goforj.dev/sqlite/internal/engine/sqlpart9._walIndexPage
func _walIndexPage(tls *libc.TLS, pWal uintptr, iPage int32, ppPage uintptr) (r int32)

//go:linkname _walIndexHdr goforj.dev/sqlite/internal/engine/sqlpart9._walIndexHdr
func _walIndexHdr(tls *libc.TLS, pWal uintptr) (r uintptr)

//go:linkname _walShmBarrier goforj.dev/sqlite/internal/engine/sqlpart9._walShmBarrier
func _walShmBarrier(tls *libc.TLS, pWal uintptr)

//go:linkname _walLockExclusive goforj.dev/sqlite/internal/engine/sqlpart9._walLockExclusive
func _walLockExclusive(tls *libc.TLS, pWal uintptr, lockIdx int32, n int32) (r int32)

//go:linkname _sqlite3OsRead goforj.dev/sqlite/internal/engine/sqlbase._sqlite3OsRead
func _sqlite3OsRead(tls *libc.TLS, id uintptr, pBuf uintptr, amt int32, offset Ti64) (r int32)

//go:linkname _sqlite3ReportError goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ReportError
func _sqlite3ReportError(tls *libc.TLS, iErr int32, lineno int32, zType uintptr) (r int32)

//go:linkname _walFramePage goforj.dev/sqlite/internal/engine/sqlpart9._walFramePage
func _walFramePage(tls *libc.TLS, iFrame Tu32) (r int32)

//go:linkname _walIndexAppend goforj.dev/sqlite/internal/engine/sqlpart9._walIndexAppend
func _walIndexAppend(tls *libc.TLS, pWal uintptr, iFrame Tu32, iPage Tu32) (r int32)

//go:linkname _modernc_seh_inject goforj.dev/sqlite/internal/engine/sqlbase._modernc_seh_inject
func _modernc_seh_inject(tls *libc.TLS, pWal uintptr)

//go:linkname _walIndexWriteHdr goforj.dev/sqlite/internal/engine/sqlpart9._walIndexWriteHdr
func _walIndexWriteHdr(tls *libc.TLS, pWal uintptr)

//go:linkname _walCkptInfo goforj.dev/sqlite/internal/engine/sqlpart9._walCkptInfo
func _walCkptInfo(tls *libc.TLS, pWal uintptr) (r uintptr)

//go:linkname _walUnlockExclusive goforj.dev/sqlite/internal/engine/sqlpart9._walUnlockExclusive
func _walUnlockExclusive(tls *libc.TLS, pWal uintptr, lockIdx int32, n int32)

//go:linkname _walHashGet goforj.dev/sqlite/internal/engine/sqlpart9._walHashGet
func _walHashGet(tls *libc.TLS, pWal uintptr, iHash int32, pLoc uintptr) (r int32)

//go:linkname Xsqlite3_randomness goforj.dev/sqlite/internal/engine/sqlinit.Xsqlite3_randomness
func Xsqlite3_randomness(tls *libc.TLS, N int32, pBuf uintptr)

//go:linkname _sqlite3Put4byte goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Put4byte
func _sqlite3Put4byte(tls *libc.TLS, p unsafe.Pointer, v Tu32)

//go:linkname _walEncodeFrame goforj.dev/sqlite/internal/engine/sqlpart2._walEncodeFrame
func _walEncodeFrame(tls *libc.TLS, pWal uintptr, iPage Tu32, nTruncate Tu32, aData uintptr, aFrame uintptr)

//go:linkname Xsqlite3_malloc goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_malloc
func Xsqlite3_malloc(tls *libc.TLS, n int32) (r uintptr)

//go:linkname _sqlite3SectorSize goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3SectorSize
func _sqlite3SectorSize(tls *libc.TLS, pFile uintptr) (r int32)

//go:linkname _aFts5UnicodeData goforj.dev/sqlite/internal/engine/sqlbase._aFts5UnicodeData
var _aFts5UnicodeData [1765]Tu16

//go:linkname _sqlite3Error goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3Error
func _sqlite3Error(tls *libc.TLS, db uintptr, err_code int32)

//go:linkname _sqlite3LeaveMutexAndCloseZombie goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3LeaveMutexAndCloseZombie
func _sqlite3LeaveMutexAndCloseZombie(tls *libc.TLS, db uintptr)

//go:linkname _fts5DataRead goforj.dev/sqlite/internal/engine/sqlpart7._fts5DataRead
func _fts5DataRead(tls *libc.TLS, p uintptr, iRowid Ti64) (r uintptr)

//go:linkname _sqlite3Fts5GetVarint32 goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3Fts5GetVarint32
func _sqlite3Fts5GetVarint32(tls *libc.TLS, p uintptr, v unsafe.Pointer) (r int32)

//go:linkname _sqlite3Fts5BufferAppendVarint goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3Fts5BufferAppendVarint
func _sqlite3Fts5BufferAppendVarint(tls *libc.TLS, pRc unsafe.Pointer, pBuf unsafe.Pointer, iVal Ti64)

//go:linkname _sqlite3Fts5BufferSet goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3Fts5BufferSet
func _sqlite3Fts5BufferSet(tls *libc.TLS, pRc unsafe.Pointer, pBuf uintptr, nData int32, pData uintptr)

//go:linkname _memdb_g goforj.dev/sqlite/internal/engine/sqlbase._memdb_g
var _memdb_g TMemFS

//go:linkname _write32bits goforj.dev/sqlite/internal/engine/sqlpart2._write32bits
func _write32bits(tls *libc.TLS, fd uintptr, offset Ti64, val Tu32) (r int32)

//go:linkname _addToSavepointBitvecs goforj.dev/sqlite/internal/engine/sqlpart2._addToSavepointBitvecs
func _addToSavepointBitvecs(tls *libc.TLS, pPager uintptr, pgno TPgno) (r int32)

//go:linkname _sqlite3Fts5PoslistWriterAppend goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3Fts5PoslistWriterAppend
func _sqlite3Fts5PoslistWriterAppend(tls *libc.TLS, pBuf unsafe.Pointer, pWriter unsafe.Pointer, iPos Ti64) (r int32)

//go:linkname _sqlite3Realloc goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Realloc
func _sqlite3Realloc(tls *libc.TLS, pOld uintptr, nBytes Tu64) (r uintptr)

//go:linkname _sqlite3Fts5BufferAppendBlob goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3Fts5BufferAppendBlob
func _sqlite3Fts5BufferAppendBlob(tls *libc.TLS, pRc unsafe.Pointer, pBuf uintptr, nData Tu32, pData uintptr)

//go:linkname _fts5IndexReturn goforj.dev/sqlite/internal/engine/sqlbase._fts5IndexReturn
func _fts5IndexReturn(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _sqlite3FindFunction goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3FindFunction
func _sqlite3FindFunction(tls *libc.TLS, db uintptr, zName uintptr, nArg int32, enc Tu8, createFlag Tu8) (r uintptr)

//go:linkname Xsqlite3_create_function_v2 goforj.dev/sqlite/internal/engine/sqlpart7.Xsqlite3_create_function_v2
func Xsqlite3_create_function_v2(tls *libc.TLS, db uintptr, zFunc uintptr, nArg int32, enc int32, p uintptr, __ccgo_fp_xSFunc uintptr, __ccgo_fp_xStep uintptr, __ccgo_fp_xFinal uintptr, __ccgo_fp_xDestroy uintptr) (r int32)

//go:linkname Xsqlite3_user_data goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_user_data
func Xsqlite3_user_data(tls *libc.TLS, p uintptr) (r uintptr)

//go:linkname Xsqlite3_result_error goforj.dev/sqlite/internal/engine/sqlpart5.Xsqlite3_result_error
func Xsqlite3_result_error(tls *libc.TLS, pCtx uintptr, z uintptr, n int32)

//go:linkname _setResultStrOrError goforj.dev/sqlite/internal/engine/sqlpart3._setResultStrOrError
func _setResultStrOrError(tls *libc.TLS, pCtx uintptr, z uintptr, n int32, enc Tu8, __ccgo_fp_xDel uintptr)

//go:linkname _sqlite3OsAccess goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3OsAccess
func _sqlite3OsAccess(tls *libc.TLS, pVfs uintptr, zPath uintptr, flags int32, pResOut uintptr) (r int32)

//go:linkname _btreeInitPage goforj.dev/sqlite/internal/engine/sqlpart6._btreeInitPage
func _btreeInitPage(tls *libc.TLS, pPage uintptr) (r int32)

//go:linkname _sqlite3JournalOpen goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3JournalOpen
func _sqlite3JournalOpen(tls *libc.TLS, pVfs uintptr, zName uintptr, pJfd uintptr, flags int32, nSpill int32) (r int32)

//go:linkname _journalHdrOffset goforj.dev/sqlite/internal/engine/sqlpart2._journalHdrOffset
func _journalHdrOffset(tls *libc.TLS, pPager uintptr) (r Ti64)

//go:linkname _aJournalMagic goforj.dev/sqlite/internal/engine/sqlbase._aJournalMagic
var _aJournalMagic [8]uint8

//go:linkname _ptrmapPageno goforj.dev/sqlite/internal/engine/sqlpart6._ptrmapPageno
func _ptrmapPageno(tls *libc.TLS, pBt uintptr, pgno TPgno) (r TPgno)

//go:linkname _subjRequiresPage goforj.dev/sqlite/internal/engine/sqlpart2._subjRequiresPage
func _subjRequiresPage(tls *libc.TLS, pPg uintptr) (r int32)

//go:linkname _subjournalPage goforj.dev/sqlite/internal/engine/sqlpart2._subjournalPage
func _subjournalPage(tls *libc.TLS, pPg uintptr) (r int32)

//go:linkname _sqlite3BitvecTestNotNull goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3BitvecTestNotNull
func _sqlite3BitvecTestNotNull(tls *libc.TLS, p uintptr, i Tu32) (r int32)

//go:linkname _sqlite3PcacheMakeDirty goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3PcacheMakeDirty
func _sqlite3PcacheMakeDirty(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3PagerUnrefNotNull goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3PagerUnrefNotNull
func _sqlite3PagerUnrefNotNull(tls *libc.TLS, pPg uintptr)

//go:linkname _sqlite3PcacheMove goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3PcacheMove
func _sqlite3PcacheMove(tls *libc.TLS, p uintptr, newPgno TPgno)

//go:linkname _sqlite3PcacheDrop goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3PcacheDrop
func _sqlite3PcacheDrop(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3BitvecClear goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3BitvecClear
func _sqlite3BitvecClear(tls *libc.TLS, p uintptr, i Tu32, pBuf uintptr)

//go:linkname _setChildPtrmaps goforj.dev/sqlite/internal/engine/sqlpart0._setChildPtrmaps
func _setChildPtrmaps(tls *libc.TLS, pPage uintptr) (r int32)

//go:linkname _sqlite3ConnectionBlocked goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ConnectionBlocked
func _sqlite3ConnectionBlocked(tls *libc.TLS, db uintptr, pBlocker uintptr)

//go:linkname _querySharedCacheTableLock goforj.dev/sqlite/internal/engine/sqlpart7._querySharedCacheTableLock
func _querySharedCacheTableLock(tls *libc.TLS, p uintptr, iTab TPgno, eLock Tu8) (r int32)

//go:linkname _btreeInvokeBusyHandler goforj.dev/sqlite/internal/engine/sqlpart6._btreeInvokeBusyHandler
func _btreeInvokeBusyHandler(tls *libc.TLS, pArg uintptr) (r int32)

//go:linkname _pager_wait_on_lock goforj.dev/sqlite/internal/engine/sqlpart2._pager_wait_on_lock
func _pager_wait_on_lock(tls *libc.TLS, pPager uintptr, locktype int32) (r int32)

//go:linkname _zMagicHeader goforj.dev/sqlite/internal/engine/sqlbase._zMagicHeader
var _zMagicHeader [16]int8

//go:linkname _sqlite3PagerSetPagesize goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3PagerSetPagesize
func _sqlite3PagerSetPagesize(tls *libc.TLS, pPager uintptr, pPageSize unsafe.Pointer, nReserve int32) (r int32)

//go:linkname _sqlite3WritableSchema goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3WritableSchema
func _sqlite3WritableSchema(tls *libc.TLS, db uintptr) (r int32)

//go:linkname _sqlite3PagerOpenSavepoint goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3PagerOpenSavepoint
func _sqlite3PagerOpenSavepoint(tls *libc.TLS, pPager uintptr, nSavepoint int32) (r int32)

//go:linkname _aFts5UnicodeBlock goforj.dev/sqlite/internal/engine/sqlbase._aFts5UnicodeBlock
var _aFts5UnicodeBlock [17]Tu16

//go:linkname _aFts5UnicodeMap goforj.dev/sqlite/internal/engine/sqlbase._aFts5UnicodeMap
var _aFts5UnicodeMap [1765]Tu16

//go:linkname _createModule goforj.dev/sqlite/internal/engine/sqlpart6._createModule
func _createModule(tls *libc.TLS, db uintptr, zName uintptr, pModule uintptr, pAux uintptr, __ccgo_fp_xDestroy uintptr) (r int32)

//go:linkname _fts5Vocab goforj.dev/sqlite/internal/engine/sqlbase._fts5Vocab
var _fts5Vocab Tsqlite3_module

//go:linkname _aSyscall goforj.dev/sqlite/internal/engine/sqlbase._aSyscall
var _aSyscall [60]Twin_syscall

//go:linkname Xsqlite3_snprintf goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_snprintf
func Xsqlite3_snprintf(tls *libc.TLS, n int32, zBuf uintptr, zFormat uintptr, va uintptr) (r uintptr)

//go:linkname _winIoerrRetry goforj.dev/sqlite/internal/engine/sqlbase._winIoerrRetry
var _winIoerrRetry int32

//go:linkname _winIoerrRetryDelay goforj.dev/sqlite/internal/engine/sqlbase._winIoerrRetryDelay
var _winIoerrRetryDelay int32

//go:linkname _winSysInfo goforj.dev/sqlite/internal/engine/sqlbase._winSysInfo
var _winSysInfo TSYSTEM_INFO

//go:linkname _sqlite3CtypeMap goforj.dev/sqlite/internal/engine/sqlbase._sqlite3CtypeMap
var _sqlite3CtypeMap [256]uint8

//go:linkname _sqlite3ValueText goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ValueText
func _sqlite3ValueText(tls *libc.TLS, pVal uintptr, enc Tu8) (r uintptr)

//go:linkname _sqlite3BtreeTxnState goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3BtreeTxnState
func _sqlite3BtreeTxnState(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _findBtree goforj.dev/sqlite/internal/engine/sqlpart10._findBtree
func _findBtree(tls *libc.TLS, pErrorDb uintptr, pDb uintptr, zDb uintptr) (r uintptr)

//go:linkname _sqlite3BtreeSetPageSize goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3BtreeSetPageSize
func _sqlite3BtreeSetPageSize(tls *libc.TLS, p uintptr, pageSize int32, nReserve int32, iFix int32) (r int32)

//go:linkname _sqlite3BtreeGetPageSize goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3BtreeGetPageSize
func _sqlite3BtreeGetPageSize(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _sqlite3PagerIsMemdb goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3PagerIsMemdb
func _sqlite3PagerIsMemdb(tls *libc.TLS, pPager uintptr) (r int32)

//go:linkname _sqlite3PendingByte goforj.dev/sqlite/internal/engine/sqlbase._sqlite3PendingByte
var _sqlite3PendingByte int32

//go:linkname _backupOnePage goforj.dev/sqlite/internal/engine/sqlpart2._backupOnePage
func _backupOnePage(tls *libc.TLS, p uintptr, iSrcPg TPgno, zSrcData uintptr, bUpdate int32) (r int32)

//go:linkname _sqlite3BtreeUpdateMeta goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3BtreeUpdateMeta
func _sqlite3BtreeUpdateMeta(tls *libc.TLS, p uintptr, idx int32, iMeta Tu32) (r int32)

//go:linkname _sqlite3ResetAllSchemasOfConnection goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ResetAllSchemasOfConnection
func _sqlite3ResetAllSchemasOfConnection(tls *libc.TLS, db uintptr)

//go:linkname _sqlite3PagerCommitPhaseOne goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3PagerCommitPhaseOne
func _sqlite3PagerCommitPhaseOne(tls *libc.TLS, pPager uintptr, zSuper uintptr, noSync int32) (r int32)

//go:linkname _sqlite3PagerSync goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3PagerSync
func _sqlite3PagerSync(tls *libc.TLS, pPager uintptr, zSuper uintptr) (r int32)

//go:linkname _sqlite3BtreeCommitPhaseOne goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3BtreeCommitPhaseOne
func _sqlite3BtreeCommitPhaseOne(tls *libc.TLS, p uintptr, zSuperJrnl uintptr) (r int32)

//go:linkname _aAsciiTokenChar goforj.dev/sqlite/internal/engine/sqlbase._aAsciiTokenChar
var _aAsciiTokenChar [128]uint8

//go:linkname _sqlite3VdbeRealValue goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeRealValue
func _sqlite3VdbeRealValue(tls *libc.TLS, pMem uintptr) (r float64)

//go:linkname _sqlite3VdbeMemSetDouble goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeMemSetDouble
func _sqlite3VdbeMemSetDouble(tls *libc.TLS, pMem uintptr, val float64)

//go:linkname Xsqlite3_result_error_code goforj.dev/sqlite/internal/engine/sqlpart3.Xsqlite3_result_error_code
func Xsqlite3_result_error_code(tls *libc.TLS, pCtx uintptr, errCode int32)

//go:linkname Xsqlite3_value_numeric_type goforj.dev/sqlite/internal/engine/sqlpart3.Xsqlite3_value_numeric_type
func Xsqlite3_value_numeric_type(tls *libc.TLS, pVal uintptr) (r int32)

//go:linkname _fts5Mod goforj.dev/sqlite/internal/engine/sqlbase._fts5Mod
var _fts5Mod Tsqlite3_module

//go:linkname _fts5Utf8Trans1 goforj.dev/sqlite/internal/engine/sqlbase._fts5Utf8Trans1
var _fts5Utf8Trans1 [64]uint8

//go:linkname _aEntry goforj.dev/sqlite/internal/engine/sqlbase._aEntry
var _aEntry [163]struct {
	FiCode  uint16
	Fflags  uint8
	FnRange uint8
}

//go:linkname _aiOff goforj.dev/sqlite/internal/engine/sqlbase._aiOff
var _aiOff [77]uint16

//go:linkname _fts5TriTokenize goforj.dev/sqlite/internal/engine/sqlinit._fts5TriTokenize
func _fts5TriTokenize(tls *libc.TLS, pTok uintptr, pCtx uintptr, unusedFlags int32, pText uintptr, nText int32, __ccgo_fp_xToken uintptr) (r int32)

//go:linkname Xsqlite3_create_function goforj.dev/sqlite/internal/engine/sqlpart7.Xsqlite3_create_function
func Xsqlite3_create_function(tls *libc.TLS, db uintptr, zFunc uintptr, nArg int32, enc int32, p uintptr, __ccgo_fp_xSFunc uintptr, __ccgo_fp_xStep uintptr, __ccgo_fp_xFinal uintptr) (r int32)

//go:linkname _sqlite3ValueBytes goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ValueBytes
func _sqlite3ValueBytes(tls *libc.TLS, pVal uintptr, enc Tu8) (r int32)

//go:linkname Xsqlite3_result_error_nomem goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_result_error_nomem
func Xsqlite3_result_error_nomem(tls *libc.TLS, pCtx uintptr)

//go:linkname _zero goforj.dev/sqlite/internal/engine/sqlbase._zero
var _zero [4]Tu8

//go:linkname _fts5WriteDlidxAppend goforj.dev/sqlite/internal/engine/sqlpart9._fts5WriteDlidxAppend
func _fts5WriteDlidxAppend(tls *libc.TLS, p uintptr, pWriter unsafe.Pointer, iRowid Ti64)

//go:linkname _sqlite3Fts5BufferSize goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3Fts5BufferSize
func _sqlite3Fts5BufferSize(tls *libc.TLS, pRc unsafe.Pointer, pBuf unsafe.Pointer, nByte Tu32) (r int32)

//go:linkname _sqlite3Fts5PutVarint goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3Fts5PutVarint
func _sqlite3Fts5PutVarint(tls *libc.TLS, p unsafe.Pointer, v Tu64) (r int32)

//go:linkname _pager_write_changecounter goforj.dev/sqlite/internal/engine/sqlpart2._pager_write_changecounter
func _pager_write_changecounter(tls *libc.TLS, pPg uintptr)

//go:linkname _backupUpdate goforj.dev/sqlite/internal/engine/sqlpart2._backupUpdate
func _backupUpdate(tls *libc.TLS, p uintptr, iPage TPgno, aData uintptr)

//go:linkname Xsqlite3_column_int64 goforj.dev/sqlite/internal/engine/sqlpart5.Xsqlite3_column_int64
func Xsqlite3_column_int64(tls *libc.TLS, pStmt uintptr, i int32) (r Tsqlite_int64)

//go:linkname _sqlite3BtreeGetReserveNoMutex goforj.dev/sqlite/internal/engine/sqlpart4._sqlite3BtreeGetReserveNoMutex
func _sqlite3BtreeGetReserveNoMutex(tls *libc.TLS, p uintptr) (r int32)

//go:linkname Xsqlite3_column_text goforj.dev/sqlite/internal/engine/sqlpart5.Xsqlite3_column_text
func Xsqlite3_column_text(tls *libc.TLS, pStmt uintptr, i int32) (r uintptr)

//go:linkname _statClearPage goforj.dev/sqlite/internal/engine/sqlpart3._statClearPage
func _statClearPage(tls *libc.TLS, p uintptr)

//go:linkname _statResetCsr goforj.dev/sqlite/internal/engine/sqlpart3._statResetCsr
func _statResetCsr(tls *libc.TLS, pCsr uintptr)

//go:linkname _statDecodePage goforj.dev/sqlite/internal/engine/sqlpart10._statDecodePage
func _statDecodePage(tls *libc.TLS, pBt uintptr, p uintptr) (r int32)

//go:linkname _winBigLock goforj.dev/sqlite/internal/engine/sqlbase._winBigLock
var _winBigLock uintptr

//go:linkname _winShmNodeList goforj.dev/sqlite/internal/engine/sqlbase._winShmNodeList
var _winShmNodeList uintptr

//go:linkname _winTempDirDefined goforj.dev/sqlite/internal/engine/sqlinit._winTempDirDefined
func _winTempDirDefined(tls *libc.TLS) (r int32)

//go:linkname Xsqlite3_temp_directory goforj.dev/sqlite/internal/engine.Xsqlite3_temp_directory
var Xsqlite3_temp_directory uintptr

//go:linkname _winMakeEndInDirSep goforj.dev/sqlite/internal/engine/sqlpart10._winMakeEndInDirSep
func _winMakeEndInDirSep(tls *libc.TLS, nBuf int32, zBuf uintptr) (r int32)

//go:linkname _zChars goforj.dev/sqlite/internal/engine/sqlbase._zChars
var _zChars [63]int8

//go:linkname Xsqlite3_uri_boolean goforj.dev/sqlite/internal/engine/sqlpart10.Xsqlite3_uri_boolean
func Xsqlite3_uri_boolean(tls *libc.TLS, zFilename uintptr, zParam uintptr, bDflt int32) (r int32)

//go:linkname _winIoMethod goforj.dev/sqlite/internal/engine/sqlbase._winIoMethod
var _winIoMethod Tsqlite3_io_methods

//go:linkname _sqlite3StrICmp goforj.dev/sqlite/internal/engine/sqlbase._sqlite3StrICmp
func _sqlite3StrICmp(tls *libc.TLS, zLeft uintptr, zRight uintptr) (r int32)

//go:linkname callback_walHandleException goforj.dev/sqlite/internal/engine/sqlpart9.callback_walHandleException
func callback_walHandleException() func(tls *libc.TLS, pWal uintptr) (r int32)

//go:linkname callbackXsqlite3_free goforj.dev/sqlite/internal/engine/sqlbase.callbackXsqlite3_free
func callbackXsqlite3_free() func(tls *libc.TLS, p uintptr)

const CURSOR_FAULT = 4

const CURSOR_REQUIRESEEK = 3

const CURSOR_VALID = 0

const EXCLUSIVE_LOCK = 4

const FTS5_INSTTOKEN_SUBTYPE = 73

const FTS5_MAX_TOKEN_SIZE = 32768

const FTS5_PATTERN_GLOB = 66

const FTS5_PATTERN_LIKE = 65

const FTS5_PATTERN_NONE = 0

const FTS5_REMOVE_DIACRITICS_SIMPLE = 1

const FTS5_TOKENIZE_AUX = 8

const FTS5_TOKENIZE_DOCUMENT = 4

const NO_LOCK = 0

const PAGER_GET_READONLY = 2

const PAGER_JOURNALMODE_DELETE = 0

const PAGER_JOURNALMODE_WAL = 5

const PAGER_OPEN = 0

const PAGER_READER = 1

const PAGER_WRITER_CACHEMOD = 3

const PAGER_WRITER_LOCKED = 2

const PENDING_LOCK = 3

const PTRMAP_FREEPAGE = 2

const PTRMAP_OVERFLOW2 = 4

const READMARK_NOT_USED = 4294967295

const READ_LOCK = 1

const RESERVED_LOCK = 2

const SCHEMA_ROOT = 1

const SHARED_LOCK = 1

const SHARED_SIZE = 510

const SQLITE_ACCESS_EXISTS = 0

const SQLITE_ACCESS_READ = 2

const SQLITE_ACCESS_READWRITE = 1

const SQLITE_BUSY = 5

const SQLITE_CANTOPEN = 14

const SQLITE_CHECKPOINT_PASSIVE = 0

const SQLITE_CORRUPT = 11

const SQLITE_DONE = 101

const SQLITE_ERROR = 1

const SQLITE_FCNTL_CHUNK_SIZE = 6

const SQLITE_FCNTL_COMMIT_PHASETWO = 22

const SQLITE_FCNTL_FILE_POINTER = 7

const SQLITE_FCNTL_HAS_MOVED = 20

const SQLITE_FCNTL_LAST_ERRNO = 4

const SQLITE_FCNTL_LOCKSTATE = 1

const SQLITE_FCNTL_MMAP_SIZE = 18

const SQLITE_FCNTL_NULL_IO = 43

const SQLITE_FCNTL_PERSIST_WAL = 10

const SQLITE_FCNTL_POWERSAFE_OVERWRITE = 13

const SQLITE_FCNTL_SIZE_HINT = 5

const SQLITE_FCNTL_TEMPFILENAME = 16

const SQLITE_FCNTL_VFSNAME = 12

const SQLITE_FCNTL_WIN32_AV_RETRY = 9

const SQLITE_FCNTL_WIN32_GET_HANDLE = 29

const SQLITE_FULL = 13

const SQLITE_LOCK_EXCLUSIVE = 4

const SQLITE_LOCK_PENDING = 3

const SQLITE_LOCK_RESERVED = 2

const SQLITE_LOCK_SHARED = 1

const SQLITE_MUTEX_FAST = 0

const SQLITE_MUTEX_STATIC_MAIN = 2

const SQLITE_MUTEX_STATIC_VFS1 = 11

const SQLITE_NOMEM = 7

const SQLITE_NOTADB = 26

const SQLITE_NOTFOUND = 12

const SQLITE_NOTICE = 27

const SQLITE_OK = 0

const SQLITE_OPEN_READONLY = 1

const SQLITE_OPEN_READWRITE = 2

const SQLITE_POWERSAFE_OVERWRITE = 1

const SQLITE_PROTOCOL = 15

const SQLITE_RANGE = 25

const SQLITE_READONLY = 8

const SQLITE_SYNC_DATAONLY = 16

const SQLITE_SYNC_NORMAL = 2

const SQLITE_THREADSAFE = 1

const SQLITE_TXN_NONE = 0

const SQLITE_UTF8 = 1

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

type TCInstIter = struct {
	FpApi   uintptr
	FpFts   uintptr
	FiCol   int32
	FiInst  int32
	FnInst  int32
	FiStart int32
	FiEnd   int32
}

type TDb = struct {
	FzDbSName     uintptr
	FpBt          uintptr
	Fsafety_level Tu8
	FbSyncSet     Tu8
	FpSchema      uintptr
}

type TFts5Auxiliary = struct {
	FpGlobal   uintptr
	FzFunc     uintptr
	FpUserData uintptr
	FxFunc     Tfts5_extension_function
	FxDestroy  uintptr
	FpNext     uintptr
}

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

type TFts5ExtensionApi = struct {
	FiVersion           int32
	FxUserData          uintptr
	FxColumnCount       uintptr
	FxRowCount          uintptr
	FxColumnTotalSize   uintptr
	FxTokenize          uintptr
	FxPhraseCount       uintptr
	FxPhraseSize        uintptr
	FxInstCount         uintptr
	FxInst              uintptr
	FxRowid             uintptr
	FxColumnText        uintptr
	FxColumnSize        uintptr
	FxQueryPhrase       uintptr
	FxSetAuxdata        uintptr
	FxGetAuxdata        uintptr
	FxPhraseFirst       uintptr
	FxPhraseNext        uintptr
	FxPhraseFirstColumn uintptr
	FxPhraseNextColumn  uintptr
	FxQueryToken        uintptr
	FxInstToken         uintptr
	FxColumnLocale      uintptr
	FxTokenize_v2       uintptr
}

type TFts5PageWriter = struct {
	Fpgno       int32
	FiPrevPgidx int32
	Fbuf        TFts5Buffer
	Fpgidx      TFts5Buffer
	Fterm       TFts5Buffer
}

type TFts5SFinder = struct {
	FiPos        int32
	FnFirstAlloc int32
	FnFirst      int32
	FaFirst      uintptr
	FzDoc        uintptr
}

type TFts5Table = struct {
	Fbase    Tsqlite3_vtab
	FpConfig uintptr
	FpIndex  uintptr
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

type TFts5TokenizerModule = struct {
	FzName     uintptr
	FpUserData uintptr
	FbV2Native int32
	Fx1        Tfts5_tokenizer
	Fx2        Tfts5_tokenizer_v2
	FxDestroy  uintptr
	FpNext     uintptr
}

type TFts5VtoVTokenizer = struct {
	FbV2Native int32
	Fx1        Tfts5_tokenizer
	Fx2        Tfts5_tokenizer_v2
	FpReal     uintptr
}

type THash = struct {
	Fhtsize uint32
	Fcount  uint32
	Ffirst  uintptr
	Fht     uintptr
}

type THighlightContext = struct {
	FiRangeStart int32
	FiRangeEnd   int32
	FzOpen       uintptr
	FzClose      uintptr
	FzIn         uintptr
	FnIn         int32
	Fiter        TCInstIter
	FiPos        int32
	FiOff        int32
	FbOpen       int32
	FzOut        uintptr
}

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

type TMemFS = struct {
	FnMemStore  int32
	FapMemStore uintptr
}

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

type TPgHdr = TDbPage

type TPgno = uint32

type TPorterContext = struct {
	FpCtx   uintptr
	FxToken uintptr
	FaBuf   uintptr
}

const TRANS_NONE = 0

const TRANS_READ = 1

const TRANS_WRITE = 2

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

type TTrigramTokenizer = struct {
	FbFold      int32
	FiFoldParam int32
}

type TUnicode61Tokenizer = struct {
	FaTokenChar       [128]uint8
	FaFold            uintptr
	FnFold            int32
	FeRemoveDiacritic int32
	FnException       int32
	FaiException      uintptr
	FaCategory        [32]uint8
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

type Tfts5_api = struct {
	FiVersion            int32
	FxCreateTokenizer    uintptr
	FxFindTokenizer      uintptr
	FxCreateFunction     uintptr
	FxCreateTokenizer_v2 uintptr
	FxFindTokenizer_v2   uintptr
}

type Tfts5_extension_function = uintptr

type Tfts5_tokenizer = struct {
	FxCreate   uintptr
	FxDelete   uintptr
	FxTokenize uintptr
}

type Tfts5_tokenizer_v2 = struct {
	FiVersion  int32
	FxCreate   uintptr
	FxDelete   uintptr
	FxTokenize uintptr
}

type Ti16 = int16

type Ti64 = int64

type Ti8 = int8

type Tsqlite3InitInfo = struct {
	FnewTnum       TPgno
	FiDb           Tu8
	Fbusy          Tu8
	F__ccgo_align3 [2]byte
	F__ccgo8       uint8
	FazInit        uintptr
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

type Tu16 = uint16

type Tu32 = uint32

type Tu64 = uint64

type Tu8 = uint8

type Tva_list = uintptr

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

func Xsqlite3_bind_int(tls *libc.TLS, p uintptr, i int32, iValue int32) (r int32) {
	return Xsqlite3_bind_int64(tls, p, i, int64(iValue))
}

func Xsqlite3_create_module_v2(tls *libc.TLS, db uintptr, zName uintptr, pModule uintptr, pAux uintptr, __ccgo_fp_xDestroy uintptr) (r int32) {
	return _createModule(tls, db, zName, pModule, pAux, __ccgo_fp_xDestroy)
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

func Xsqlite3_result_blob(tls *libc.TLS, pCtx uintptr, z uintptr, n int32, __ccgo_fp_xDel uintptr) {
	_setResultStrOrError(tls, pCtx, z, n, uint8(0), __ccgo_fp_xDel)
}

func Xsqlite3_result_double(tls *libc.TLS, pCtx uintptr, rVal float64) {
	_sqlite3VdbeMemSetDouble(tls, (*Tsqlite3_context)(unsafe.Pointer(pCtx)).FpOut, rVal)
}

func Xsqlite3_result_text(tls *libc.TLS, pCtx uintptr, z uintptr, n int32, __ccgo_fp_xDel uintptr) {
	_setResultStrOrError(tls, pCtx, z, n, uint8(SQLITE_UTF8), __ccgo_fp_xDel)
}

func Xsqlite3_value_bytes(tls *libc.TLS, pVal uintptr) (r int32) {
	return _sqlite3ValueBytes(tls, pVal, uint8(SQLITE_UTF8))
}

func Xsqlite3_value_double(tls *libc.TLS, pVal uintptr) (r float64) {
	return _sqlite3VdbeRealValue(tls, pVal)
}

func Xsqlite3_value_int64(tls *libc.TLS, pVal uintptr) (r Tsqlite_int64) {
	return _sqlite3VdbeIntValue(tls, pVal)
}

func Xsqlite3_value_text(tls *libc.TLS, pVal uintptr) (r uintptr) {
	return _sqlite3ValueText(tls, pVal, uint8(SQLITE_UTF8))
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

func _btreeClearHasContent(tls *libc.TLS, pBt uintptr) {
	_sqlite3BitvecDestroy(tls, (*TBtShared)(unsafe.Pointer(pBt)).FpHasContent)
	(*TBtShared)(unsafe.Pointer(pBt)).FpHasContent = uintptr(0)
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

func _databaseIsUnmoved(tls *libc.TLS, pPager uintptr) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var rc int32
	var _ int32
	*(*int32)(unsafe.Pointer(bp)) = 0
	if (*TPager)(unsafe.Pointer(pPager)).FtempFile != 0 {
		return SQLITE_OK
	}
	if (*TPager)(unsafe.Pointer(pPager)).FdbSize == 0 {
		return SQLITE_OK
	}
	rc = _sqlite3OsFileControl(tls, (*TPager)(unsafe.Pointer(pPager)).Ffd, int32(SQLITE_FCNTL_HAS_MOVED), bp)
	if rc == 12 {
		rc = SQLITE_OK
	} else {
		if rc == SQLITE_OK && *(*int32)(unsafe.Pointer(bp)) != 0 {
			rc = int32(1032)
		}
	}
	return rc
}

func _fts5ApiTokenize(tls *libc.TLS, pCtx uintptr, pText uintptr, nText int32, pUserData uintptr, __ccgo_fp_xToken uintptr) (r int32) {
	return _fts5ApiTokenize_v2(tls, pCtx, pText, nText, uintptr(0), 0, pUserData, __ccgo_fp_xToken)
}

func _fts5ApiTokenize_v2(tls *libc.TLS, pCtx uintptr, pText uintptr, nText int32, pLoc uintptr, nLoc int32, pUserData uintptr, __ccgo_fp_xToken uintptr) (r int32) {
	var pCsr, pTab uintptr
	var rc int32
	pCsr = pCtx
	pTab = (*TFts5Cursor)(unsafe.Pointer(pCsr)).Fbase.FpVtab
	rc = SQLITE_OK
	_sqlite3Fts5SetLocale(tls, (*TFts5Table)(unsafe.Pointer(pTab)).FpConfig, pLoc, nLoc)
	rc = _sqlite3Fts5Tokenize(tls, (*TFts5Table)(unsafe.Pointer(pTab)).FpConfig, int32(FTS5_TOKENIZE_AUX), pText, nText, pUserData, __ccgo_fp_xToken)
	_sqlite3Fts5SetLocale(tls, (*TFts5Table)(unsafe.Pointer(pTab)).FpConfig, uintptr(0), 0)
	return rc
}

func _fts5AsciiDelete(tls *libc.TLS, p uintptr) {
	Xsqlite3_free(tls, p)
}

func _fts5CountCb(tls *libc.TLS, pApi uintptr, pFts uintptr, pUserData uintptr) (r int32) {
	var pn uintptr
	pn = pUserData
	_ = pApi
	_ = pFts
	*(*Tsqlite3_int64)(unsafe.Pointer(pn)) = *(*Tsqlite3_int64)(unsafe.Pointer(pn)) + 1
	return SQLITE_OK
}

func _fts5CreateTokenizer(tls *libc.TLS, pApi uintptr, zName uintptr, pUserData uintptr, pTokenizer uintptr, __ccgo_fp_xDestroy uintptr) (r int32) {
	var pNew uintptr
	var rc int32
	pNew = uintptr(0)
	rc = SQLITE_OK
	rc = _fts5NewTokenizerModule(tls, pApi, zName, pUserData, __ccgo_fp_xDestroy, unsafe.Pointer(&pNew))
	if pNew != 0 {
		(*TFts5TokenizerModule)(unsafe.Pointer(pNew)).Fx1 = *(*Tfts5_tokenizer)(unsafe.Pointer(pTokenizer))
		(*TFts5TokenizerModule)(unsafe.Pointer(pNew)).Fx2.FxCreate = __ccgo_fp(_fts5VtoVCreate)
		(*TFts5TokenizerModule)(unsafe.Pointer(pNew)).Fx2.FxTokenize = __ccgo_fp(_fts5V2toV1Tokenize)
		(*TFts5TokenizerModule)(unsafe.Pointer(pNew)).Fx2.FxDelete = __ccgo_fp(_fts5VtoVDelete)
	}
	return rc
}

func _fts5CreateTokenizer_v2(tls *libc.TLS, pApi uintptr, zName uintptr, pUserData uintptr, pTokenizer uintptr, __ccgo_fp_xDestroy uintptr) (r int32) {
	var pGlobal, pNew uintptr
	var rc int32
	pGlobal = pApi
	rc = SQLITE_OK
	if (*Tfts5_tokenizer_v2)(unsafe.Pointer(pTokenizer)).FiVersion > 2 {
		rc = int32(SQLITE_ERROR)
	} else {
		pNew = uintptr(0)
		rc = _fts5NewTokenizerModule(tls, pGlobal, zName, pUserData, __ccgo_fp_xDestroy, unsafe.Pointer(&pNew))
		if pNew != 0 {
			(*TFts5TokenizerModule)(unsafe.Pointer(pNew)).Fx2 = *(*Tfts5_tokenizer_v2)(unsafe.Pointer(pTokenizer))
			(*TFts5TokenizerModule)(unsafe.Pointer(pNew)).FbV2Native = int32(1)
			(*TFts5TokenizerModule)(unsafe.Pointer(pNew)).Fx1.FxCreate = __ccgo_fp(_fts5VtoVCreate)
			(*TFts5TokenizerModule)(unsafe.Pointer(pNew)).Fx1.FxTokenize = __ccgo_fp(_fts5V1toV2Tokenize)
			(*TFts5TokenizerModule)(unsafe.Pointer(pNew)).Fx1.FxDelete = __ccgo_fp(_fts5VtoVDelete)
		}
	}
	return rc
}

func _fts5DataRelease(tls *libc.TLS, pData uintptr) {
	Xsqlite3_free(tls, pData)
}

func _fts5ExprColsetTest(tls *libc.TLS, pColset uintptr, iCol int32) (r int32) {
	var i int32
	i = 0
	for {
		if !(i < (*TFts5Colset)(unsafe.Pointer(pColset)).FnCol) {
			break
		}
		if *(*int32)(unsafe.Pointer(pColset + 4 + uintptr(i)*4)) == iCol {
			return int32(1)
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	return 0
}

func _fts5InsttokenFunc(tls *libc.TLS, pCtx uintptr, nArg int32, apArg uintptr) {
	_ = nArg
	Xsqlite3_result_value(tls, pCtx, *(*uintptr)(unsafe.Pointer(apArg)))
	Xsqlite3_result_subtype(tls, pCtx, uint32(FTS5_INSTTOKEN_SUBTYPE))
}

func _fts5LocateTokenizer(tls *libc.TLS, pGlobal uintptr, zName uintptr) (r uintptr) {
	var pMod uintptr
	pMod = uintptr(0)
	if zName == 0 {
		pMod = (*TFts5Global)(unsafe.Pointer(pGlobal)).FpDfltTok
	} else {
		pMod = (*TFts5Global)(unsafe.Pointer(pGlobal)).FpTok
		for {
			if !(pMod != 0) {
				break
			}
			if Xsqlite3_stricmp(tls, zName, (*TFts5TokenizerModule)(unsafe.Pointer(pMod)).FzName) == 0 {
				break
			}
			goto _1
		_1:
			;
			pMod = (*TFts5TokenizerModule)(unsafe.Pointer(pMod)).FpNext
		}
	}
	return pMod
}

func _fts5ModuleDestroy(tls *libc.TLS, pCtx uintptr) {
	var pAux, pGlobal, pNextAux, pNextTok, pTok uintptr
	pGlobal = pCtx
	pAux = (*TFts5Global)(unsafe.Pointer(pGlobal)).FpAux
	for {
		if !(pAux != 0) {
			break
		}
		pNextAux = (*TFts5Auxiliary)(unsafe.Pointer(pAux)).FpNext
		if (*TFts5Auxiliary)(unsafe.Pointer(pAux)).FxDestroy != 0 {
			(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TFts5Auxiliary)(unsafe.Pointer(pAux)).FxDestroy})))(tls, (*TFts5Auxiliary)(unsafe.Pointer(pAux)).FpUserData)
		}
		Xsqlite3_free(tls, pAux)
		goto _1
	_1:
		;
		pAux = pNextAux
	}
	pTok = (*TFts5Global)(unsafe.Pointer(pGlobal)).FpTok
	for {
		if !(pTok != 0) {
			break
		}
		pNextTok = (*TFts5TokenizerModule)(unsafe.Pointer(pTok)).FpNext
		if (*TFts5TokenizerModule)(unsafe.Pointer(pTok)).FxDestroy != 0 {
			(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TFts5TokenizerModule)(unsafe.Pointer(pTok)).FxDestroy})))(tls, (*TFts5TokenizerModule)(unsafe.Pointer(pTok)).FpUserData)
		}
		Xsqlite3_free(tls, pTok)
		goto _2
	_2:
		;
		pTok = pNextTok
	}
	Xsqlite3_free(tls, pGlobal)
}

func _fts5PorterDelete(tls *libc.TLS, pTok uintptr) {
	var p uintptr
	if pTok != 0 {
		p = pTok
		if (*TPorterTokenizer)(unsafe.Pointer(p)).FpTokenizer != 0 {
			(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TPorterTokenizer)(unsafe.Pointer(p)).Ftokenizer_v2.FxDelete})))(tls, (*TPorterTokenizer)(unsafe.Pointer(p)).FpTokenizer)
		}
		Xsqlite3_free(tls, p)
	}
}

func _fts5Porter_MEq1(tls *libc.TLS, zStem uintptr, nStem int32) (r int32) {
	var n int32
	n = _fts5PorterGobbleVC(tls, zStem, nStem, 0)
	if n != 0 && 0 == _fts5PorterGobbleVC(tls, zStem+uintptr(n), nStem-n, int32(1)) {
		return int32(1)
	}
	return 0
}

func _fts5Porter_MGt0(tls *libc.TLS, zStem uintptr, nStem int32) (r int32) {
	return libc.BoolInt32(!!(_fts5PorterGobbleVC(tls, zStem, nStem, 0) != 0))
}

func _fts5Porter_MGt1(tls *libc.TLS, zStem uintptr, nStem int32) (r int32) {
	var n int32
	n = _fts5PorterGobbleVC(tls, zStem, nStem, 0)
	if n != 0 && _fts5PorterGobbleVC(tls, zStem+uintptr(n), nStem-n, int32(1)) != 0 {
		return int32(1)
	}
	return 0
}

func _fts5SnippetScore(tls *libc.TLS, pApi uintptr, pFts uintptr, nDocsize int32, aSeen uintptr, iCol int32, iPos int32, nToken int32, pnScore unsafe.Pointer, piPos unsafe.Pointer) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var i, iFirst, iLast, nScore, rc, v2 int32
	var iAdj, iEnd Tsqlite3_int64
	var _ int32
	var _ int32
	var _ int32
	var _ int32
	*(*int32)(unsafe.Pointer(bp)) = 0
	*(*int32)(unsafe.Pointer(bp + 4)) = 0
	*(*int32)(unsafe.Pointer(bp + 8)) = 0
	iFirst = -int32(1)
	nScore = 0
	iLast = 0
	iEnd = int64(iPos) + int64(nToken)
	rc = (*(*func(*libc.TLS, uintptr, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*TFts5ExtensionApi)(unsafe.Pointer(pApi)).FxInstCount})))(tls, pFts, bp+12)
	i = 0
	for {
		if !(i < *(*int32)(unsafe.Pointer(bp + 12)) && rc == SQLITE_OK) {
			break
		}
		rc = (*(*func(*libc.TLS, uintptr, int32, uintptr, uintptr, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*TFts5ExtensionApi)(unsafe.Pointer(pApi)).FxInst})))(tls, pFts, i, bp, bp+4, bp+8)
		if rc == SQLITE_OK && *(*int32)(unsafe.Pointer(bp + 4)) == iCol && *(*int32)(unsafe.Pointer(bp + 8)) >= iPos && int64(*(*int32)(unsafe.Pointer(bp + 8))) < iEnd {
			if *(*uint8)(unsafe.Pointer(aSeen + uintptr(*(*int32)(unsafe.Pointer(bp))))) != 0 {
				v2 = int32(1)
			} else {
				v2 = int32(1000)
			}
			nScore = nScore + v2
			*(*uint8)(unsafe.Pointer(aSeen + uintptr(*(*int32)(unsafe.Pointer(bp))))) = uint8(1)
			if iFirst < 0 {
				iFirst = *(*int32)(unsafe.Pointer(bp + 8))
			}
			iLast = *(*int32)(unsafe.Pointer(bp + 8)) + (*(*func(*libc.TLS, uintptr, int32) int32)(unsafe.Pointer(&struct{ uintptr }{(*TFts5ExtensionApi)(unsafe.Pointer(pApi)).FxPhraseSize})))(tls, pFts, *(*int32)(unsafe.Pointer(bp)))
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	*(*int32)(pnScore) = nScore
	if piPos != nil {
		iAdj = int64(iFirst - (nToken-(iLast-iFirst))/2)
		if iAdj+int64(nToken) > int64(nDocsize) {
			iAdj = int64(nDocsize - nToken)
		}
		if iAdj < 0 {
			iAdj = 0
		}
		*(*int32)(piPos) = int32(iAdj)
	}
	return rc
}

func _fts5TriDelete(tls *libc.TLS, p uintptr) {
	Xsqlite3_free(tls, p)
}

func _fts5UnicodeDelete(tls *libc.TLS, pTok uintptr) {
	var p uintptr
	if pTok != 0 {
		p = pTok
		Xsqlite3_free(tls, (*TUnicode61Tokenizer)(unsafe.Pointer(p)).FaiException)
		Xsqlite3_free(tls, (*TUnicode61Tokenizer)(unsafe.Pointer(p)).FaFold)
		Xsqlite3_free(tls, p)
	}
	return
}

func _fts5UnicodeIsException(tls *libc.TLS, p uintptr, iCode int32) (r int32) {
	var a uintptr
	var iHi, iLo, iTest int32
	if (*TUnicode61Tokenizer)(unsafe.Pointer(p)).FnException > 0 {
		a = (*TUnicode61Tokenizer)(unsafe.Pointer(p)).FaiException
		iLo = 0
		iHi = (*TUnicode61Tokenizer)(unsafe.Pointer(p)).FnException - 1
		for iHi >= iLo {
			iTest = (iHi + iLo) / 2
			if iCode == *(*int32)(unsafe.Pointer(a + uintptr(iTest)*4)) {
				return int32(1)
			} else {
				if iCode > *(*int32)(unsafe.Pointer(a + uintptr(iTest)*4)) {
					iLo = iTest + 1
				} else {
					iHi = iTest - 1
				}
			}
		}
	}
	return 0
}

func _fts5V1toV2Tokenize(tls *libc.TLS, pTok uintptr, pCtx uintptr, flags int32, pText uintptr, nText int32, __ccgo_fp_xToken uintptr) (r int32) {
	var p uintptr
	p = pTok
	return (*(*func(*libc.TLS, uintptr, uintptr, int32, uintptr, int32, uintptr, int32, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*TFts5VtoVTokenizer)(unsafe.Pointer(p)).Fx2.FxTokenize})))(tls, (*TFts5VtoVTokenizer)(unsafe.Pointer(p)).FpReal, pCtx, flags, pText, nText, uintptr(0), 0, __ccgo_fp_xToken)
}

func _fts5V2toV1Tokenize(tls *libc.TLS, pTok uintptr, pCtx uintptr, flags int32, pText uintptr, nText int32, pLocale uintptr, nLocale int32, __ccgo_fp_xToken uintptr) (r int32) {
	var p uintptr
	p = pTok
	_ = pLocale
	_ = nLocale
	return (*(*func(*libc.TLS, uintptr, uintptr, int32, uintptr, int32, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*TFts5VtoVTokenizer)(unsafe.Pointer(p)).Fx1.FxTokenize})))(tls, (*TFts5VtoVTokenizer)(unsafe.Pointer(p)).FpReal, pCtx, flags, pText, nText, __ccgo_fp_xToken)
}

func _fts5ValueClampedInt(tls *libc.TLS, pVal uintptr) (r int32) {
	var v1, v2, v3 int64
	if Xsqlite3_value_int64(tls, pVal) > int64(-1) {
		v2 = Xsqlite3_value_int64(tls, pVal)
	} else {
		v2 = int64(-1)
	}
	if v2 < int64(2147483647) {
		if Xsqlite3_value_int64(tls, pVal) > int64(-1) {
			v3 = Xsqlite3_value_int64(tls, pVal)
		} else {
			v3 = int64(-1)
		}
		v1 = v3
	} else {
		v1 = int64(2147483647)
	}
	return int32(v1)
}

func _fts5VtoVDelete(tls *libc.TLS, pTok uintptr) {
	var p uintptr
	p = pTok
	if p != 0 {
		if (*TFts5VtoVTokenizer)(unsafe.Pointer(p)).FbV2Native != 0 {
			(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TFts5VtoVTokenizer)(unsafe.Pointer(p)).Fx2.FxDelete})))(tls, (*TFts5VtoVTokenizer)(unsafe.Pointer(p)).FpReal)
		} else {
			(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TFts5VtoVTokenizer)(unsafe.Pointer(p)).Fx1.FxDelete})))(tls, (*TFts5VtoVTokenizer)(unsafe.Pointer(p)).FpReal)
		}
		Xsqlite3_free(tls, p)
	}
}

func _fts5WriteFlushDlidx(tls *libc.TLS, p uintptr, pWriter uintptr) (r int32) {
	var bFlag int32
	bFlag = 0
	if (*(*TFts5DlidxWriter)(unsafe.Pointer((*TFts5SegWriter)(unsafe.Pointer(pWriter)).FaDlidx))).Fbuf.Fn > 0 && (*TFts5SegWriter)(unsafe.Pointer(pWriter)).FnEmpty >= 4 {
		bFlag = int32(1)
	}
	_fts5WriteDlidxClear(tls, p, pWriter, bFlag)
	(*TFts5SegWriter)(unsafe.Pointer(pWriter)).FnEmpty = 0
	return bFlag
}

func _isFatalError(tls *libc.TLS, rc int32) (r int32) {
	return libc.BoolInt32(rc != SQLITE_OK && rc != 5 && rc != 6)
}

func _jrnlBufferSize(tls *libc.TLS, pPager uintptr) (r int32) {
	_ = pPager
	return 0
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

func _pagerFreeMapHdrs(tls *libc.TLS, pPager uintptr) {
	var p, pNext uintptr
	p = (*TPager)(unsafe.Pointer(pPager)).FpMmapFreelist
	for {
		if !(p != 0) {
			break
		}
		pNext = (*TPgHdr)(unsafe.Pointer(p)).FpDirty
		Xsqlite3_free(tls, p)
		goto _1
	_1:
		;
		p = pNext
	}
}

func _pagerUnlockIfUnused(tls *libc.TLS, pPager uintptr) {
	if _sqlite3PcacheRefCount(tls, (*TPager)(unsafe.Pointer(pPager)).FpPCache) == 0 {
		_pagerUnlockAndRollback(tls, pPager)
	}
}

func _pager_cksum(tls *libc.TLS, pPager uintptr, aData uintptr) (r Tu32) {
	var cksum Tu32
	var i int32
	cksum = (*TPager)(unsafe.Pointer(pPager)).FcksumInit
	i = int32((*TPager)(unsafe.Pointer(pPager)).FpageSize - 200)
	for i > 0 {
		cksum = cksum + uint32(*(*Tu8)(unsafe.Pointer(aData + uintptr(i))))
		i = i - 200
	}
	return cksum
}

func _pager_reset(tls *libc.TLS, pPager uintptr) {
	(*TPager)(unsafe.Pointer(pPager)).FiDataVersion = (*TPager)(unsafe.Pointer(pPager)).FiDataVersion + 1
	_sqlite3BackupRestart(tls, (*TPager)(unsafe.Pointer(pPager)).FpBackup)
	_sqlite3PcacheClear(tls, (*TPager)(unsafe.Pointer(pPager)).FpPCache)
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

func _removeFromSharingList(tls *libc.TLS, pBt uintptr) (r int32) {
	var pList, pMainMtx uintptr
	var removed int32
	removed = 0
	pMainMtx = _sqlite3MutexAlloc(tls, int32(SQLITE_MUTEX_STATIC_MAIN))
	Xsqlite3_mutex_enter(tls, pMainMtx)
	(*TBtShared)(unsafe.Pointer(pBt)).FnRef = (*TBtShared)(unsafe.Pointer(pBt)).FnRef - 1
	if (*TBtShared)(unsafe.Pointer(pBt)).FnRef <= 0 {
		if _sqlite3SharedCacheList == pBt {
			_sqlite3SharedCacheList = (*TBtShared)(unsafe.Pointer(pBt)).FpNext
		} else {
			pList = _sqlite3SharedCacheList
			for pList != 0 && (*TBtShared)(unsafe.Pointer(pList)).FpNext != pBt {
				pList = (*TBtShared)(unsafe.Pointer(pList)).FpNext
			}
			if pList != 0 {
				(*TBtShared)(unsafe.Pointer(pList)).FpNext = (*TBtShared)(unsafe.Pointer(pBt)).FpNext
			}
		}
		if int32(SQLITE_THREADSAFE) != 0 {
			Xsqlite3_mutex_free(tls, (*TBtShared)(unsafe.Pointer(pBt)).Fmutex)
		}
		removed = int32(1)
	}
	Xsqlite3_mutex_leave(tls, pMainMtx)
	return removed
}

func _saveAllCursors(tls *libc.TLS, pBt uintptr, iRoot TPgno, pExcept uintptr) (r int32) {
	var p, v2 uintptr
	p = (*TBtShared)(unsafe.Pointer(pBt)).FpCursor
	for {
		if !(p != 0) {
			break
		}
		if p != pExcept && (uint32(0) == iRoot || (*TBtCursor)(unsafe.Pointer(p)).FpgnoRoot == iRoot) {
			break
		}
		goto _1
	_1:
		;
		p = (*TBtCursor)(unsafe.Pointer(p)).FpNext
	}
	if p != 0 {
		return _saveCursorsOnList(tls, p, iRoot, pExcept)
	}
	if pExcept != 0 {
		v2 = pExcept + 1
		*(*Tu8)(unsafe.Pointer(v2)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v2))) & int32(-33))
	}
	return SQLITE_OK
}

func _setDestPgsz(tls *libc.TLS, pDest uintptr, pSrc uintptr) (r int32) {
	return _sqlite3BtreeSetPageSize(tls, pDest, _sqlite3BtreeGetPageSize(tls, pSrc), 0, 0)
}

func _sqlite3BackupUpdate(tls *libc.TLS, pBackup uintptr, iPage TPgno, aData uintptr) {
	if pBackup != 0 {
		_backupUpdate(tls, pBackup, iPage, aData)
	}
}

func _sqlite3BitvecSize(tls *libc.TLS, p uintptr) (r Tu32) {
	return (*TBitvec)(unsafe.Pointer(p)).FiSize
}

func _sqlite3BitvecTest(tls *libc.TLS, p uintptr, i Tu32) (r int32) {
	return libc.BoolInt32(p != 0 && _sqlite3BitvecTestNotNull(tls, p, i) != 0)
}

func _sqlite3BtreeClose(tls *libc.TLS, p uintptr) (r int32) {
	var pBt uintptr
	pBt = (*TBtree)(unsafe.Pointer(p)).FpBt
	_sqlite3BtreeEnter(tls, p)
	_sqlite3BtreeRollback(tls, p, SQLITE_OK, 0)
	_sqlite3BtreeLeave(tls, p)
	if !((*TBtree)(unsafe.Pointer(p)).Fsharable != 0) || _removeFromSharingList(tls, pBt) != 0 {
		_sqlite3PagerClose(tls, (*TBtShared)(unsafe.Pointer(pBt)).FpPager, (*TBtree)(unsafe.Pointer(p)).Fdb)
		if (*TBtShared)(unsafe.Pointer(pBt)).FxFreeSchema != 0 && (*TBtShared)(unsafe.Pointer(pBt)).FpSchema != 0 {
			(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TBtShared)(unsafe.Pointer(pBt)).FxFreeSchema})))(tls, (*TBtShared)(unsafe.Pointer(pBt)).FpSchema)
		}
		_sqlite3DbFree__ccgo_gp(tls, nil, (*TBtShared)(unsafe.Pointer(pBt)).FpSchema)
		_freeTempSpace(tls, pBt)
		Xsqlite3_free(tls, pBt)
	}
	if (*TBtree)(unsafe.Pointer(p)).FpPrev != 0 {
		(*TBtree)(unsafe.Pointer((*TBtree)(unsafe.Pointer(p)).FpPrev)).FpNext = (*TBtree)(unsafe.Pointer(p)).FpNext
	}
	if (*TBtree)(unsafe.Pointer(p)).FpNext != 0 {
		(*TBtree)(unsafe.Pointer((*TBtree)(unsafe.Pointer(p)).FpNext)).FpPrev = (*TBtree)(unsafe.Pointer(p)).FpPrev
	}
	Xsqlite3_free(tls, p)
	return SQLITE_OK
}

func _sqlite3BtreeIntegerKey(tls *libc.TLS, pCur uintptr) (r Ti64) {
	_getCellInfo(tls, pCur)
	return (*TBtCursor)(unsafe.Pointer(pCur)).Finfo.FnKey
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

func _sqlite3BtreePayload(tls *libc.TLS, pCur uintptr, offset Tu32, amt Tu32, pBuf uintptr) (r int32) {
	return _accessPayload(tls, pCur, offset, amt, pBuf, 0)
}

func _sqlite3BtreePayloadSize(tls *libc.TLS, pCur uintptr) (r Tu32) {
	_getCellInfo(tls, pCur)
	return (*TBtCursor)(unsafe.Pointer(pCur)).Finfo.FnPayload
}

func _sqlite3Fts5ConfigErrmsg(tls *libc.TLS, pConfig uintptr, zFmt uintptr, va uintptr) {
	var ap Tva_list
	var zMsg uintptr
	zMsg = uintptr(0)
	ap = va
	zMsg = Xsqlite3_vmprintf(tls, zFmt, ap)
	if (*TFts5Config)(unsafe.Pointer(pConfig)).FpzErrmsg != 0 {
		*(*uintptr)(unsafe.Pointer((*TFts5Config)(unsafe.Pointer(pConfig)).FpzErrmsg)) = zMsg
	} else {
		Xsqlite3_free(tls, zMsg)
	}
}

func _sqlite3Fts5ExprInit(tls *libc.TLS, pGlobal uintptr, db uintptr) (r int32) {
	var rc int32
	rc = SQLITE_OK
	_ = pGlobal
	_ = db
	_ = __ccgo_fp(_sqlite3Fts5ParserFallback)
	return rc
}

func _sqlite3Fts5IndexInit(tls *libc.TLS, db uintptr) (r int32) {
	return SQLITE_OK
	_ = db
	return r
}

func _sqlite3Fts5Tokenize(tls *libc.TLS, pConfig uintptr, flags int32, pText uintptr, nText int32, pCtx uintptr, __ccgo_fp_xToken uintptr) (r int32) {
	var rc int32
	rc = SQLITE_OK
	if pText != 0 {
		if (*TFts5Config)(unsafe.Pointer(pConfig)).Ft.FpTok == 0 {
			rc = _sqlite3Fts5LoadTokenizer(tls, pConfig)
		}
		if rc == SQLITE_OK {
			if (*TFts5Config)(unsafe.Pointer(pConfig)).Ft.FpApi1 != 0 {
				rc = (*(*func(*libc.TLS, uintptr, uintptr, int32, uintptr, int32, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tfts5_tokenizer)(unsafe.Pointer((*TFts5Config)(unsafe.Pointer(pConfig)).Ft.FpApi1)).FxTokenize})))(tls, (*TFts5Config)(unsafe.Pointer(pConfig)).Ft.FpTok, pCtx, flags, pText, nText, __ccgo_fp_xToken)
			} else {
				rc = (*(*func(*libc.TLS, uintptr, uintptr, int32, uintptr, int32, uintptr, int32, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tfts5_tokenizer_v2)(unsafe.Pointer((*TFts5Config)(unsafe.Pointer(pConfig)).Ft.FpApi2)).FxTokenize})))(tls, (*TFts5Config)(unsafe.Pointer(pConfig)).Ft.FpTok, pCtx, flags, pText, nText, (*TFts5Config)(unsafe.Pointer(pConfig)).Ft.FpLocale, (*TFts5Config)(unsafe.Pointer(pConfig)).Ft.FnLocale, __ccgo_fp_xToken)
			}
		}
	}
	return rc
}

func _sqlite3Fts5TokenizerPattern(tls *libc.TLS, __ccgo_fp_xCreate uintptr, pTok uintptr) (r int32) {
	var p uintptr
	var v1 int32
	if __ccgo_fp_xCreate == __ccgo_fp(_fts5TriCreate) {
		p = pTok
		if (*TTrigramTokenizer)(unsafe.Pointer(p)).FiFoldParam == 0 {
			if (*TTrigramTokenizer)(unsafe.Pointer(p)).FbFold != 0 {
				v1 = int32(FTS5_PATTERN_LIKE)
			} else {
				v1 = int32(FTS5_PATTERN_GLOB)
			}
			return v1
		}
	}
	return FTS5_PATTERN_NONE
}

func _sqlite3MemJournalOpen(tls *libc.TLS, pJfd uintptr) {
	_sqlite3JournalOpen(tls, uintptr(0), uintptr(0), pJfd, 0, -int32(1))
}

func _sqlite3OsCheckReservedLock(tls *libc.TLS, id uintptr, pResOut uintptr) (r int32) {
	return (*(*func(*libc.TLS, uintptr, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_io_methods)(unsafe.Pointer((*Tsqlite3_file)(unsafe.Pointer(id)).FpMethods)).FxCheckReservedLock})))(tls, id, pResOut)
}

func _sqlite3OsLock(tls *libc.TLS, id uintptr, lockType int32) (r int32) {
	return (*(*func(*libc.TLS, uintptr, int32) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_io_methods)(unsafe.Pointer((*Tsqlite3_file)(unsafe.Pointer(id)).FpMethods)).FxLock})))(tls, id, lockType)
}

func _sqlite3OsShmMap(tls *libc.TLS, id uintptr, iPage int32, pgsz int32, bExtend int32, pp uintptr) (r int32) {
	return (*(*func(*libc.TLS, uintptr, int32, int32, int32, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_io_methods)(unsafe.Pointer((*Tsqlite3_file)(unsafe.Pointer(id)).FpMethods)).FxShmMap})))(tls, id, iPage, pgsz, bExtend, pp)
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

func _sqlite3PageFree(tls *libc.TLS, p uintptr) {
	_pcache1Free(tls, p)
}

func _sqlite3PagerFile(tls *libc.TLS, pPager uintptr) (r uintptr) {
	return (*TPager)(unsafe.Pointer(pPager)).Ffd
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

func _sqlite3PagerUnrefPageOne(tls *libc.TLS, pPg uintptr) {
	var pPager uintptr
	pPager = (*TDbPage)(unsafe.Pointer(pPg)).FpPager
	_sqlite3PcacheRelease(tls, pPg)
	_pagerUnlockIfUnused(tls, pPager)
}

func _sqlite3PagerWalSupported(tls *libc.TLS, pPager uintptr) (r int32) {
	var pMethods uintptr
	pMethods = (*Tsqlite3_file)(unsafe.Pointer((*TPager)(unsafe.Pointer(pPager)).Ffd)).FpMethods
	if (*TPager)(unsafe.Pointer(pPager)).FnoLock != 0 {
		return 0
	}
	return libc.BoolInt32((*TPager)(unsafe.Pointer(pPager)).FexclusiveMode != 0 || (*Tsqlite3_io_methods)(unsafe.Pointer(pMethods)).FiVersion >= 2 && (*Tsqlite3_io_methods)(unsafe.Pointer(pMethods)).FxShmMap != 0)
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

func _sqlite3PcacheClose(tls *libc.TLS, pCache uintptr) {
	(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{_sqlite3Config.Fpcache2.FxDestroy})))(tls, (*TPCache)(unsafe.Pointer(pCache)).FpCache)
}

func _sqlite3PcacheRef(tls *libc.TLS, p uintptr) {
	(*TPgHdr)(unsafe.Pointer(p)).FnRef = (*TPgHdr)(unsafe.Pointer(p)).FnRef + 1
	(*TPCache)(unsafe.Pointer((*TPgHdr)(unsafe.Pointer(p)).FpCache)).FnRefSum = (*TPCache)(unsafe.Pointer((*TPgHdr)(unsafe.Pointer(p)).FpCache)).FnRefSum + 1
}

func _sqlite3PcacheRefCount(tls *libc.TLS, pCache uintptr) (r Ti64) {
	return (*TPCache)(unsafe.Pointer(pCache)).FnRefSum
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

func _unicodeSetCategories(tls *libc.TLS, p uintptr, zCat uintptr) (r int32) {
	var z uintptr
	z = zCat
	for *(*int8)(unsafe.Pointer(z)) != 0 {
		for int32(*(*int8)(unsafe.Pointer(z))) == 32 || int32(*(*int8)(unsafe.Pointer(z))) == 9 {
			z = z + 1
		}
		if *(*int8)(unsafe.Pointer(z)) != 0 && _sqlite3Fts5UnicodeCatParse(tls, z, p+160) != 0 {
			return int32(SQLITE_ERROR)
		}
		for int32(*(*int8)(unsafe.Pointer(z))) != 32 && int32(*(*int8)(unsafe.Pointer(z))) != 9 && int32(*(*int8)(unsafe.Pointer(z))) != 0 {
			z = z + 1
		}
	}
	_sqlite3Fts5UnicodeAscii(tls, p+160, p)
	return SQLITE_OK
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

func _fts5CInstIterInit(tls *libc.TLS, pApi uintptr, pFts uintptr, iCol int32, pIter uintptr) (r int32) {
	var rc int32
	*(*[40]byte)(unsafe.Pointer(pIter)) = [40]byte{}
	(*TCInstIter)(unsafe.Pointer(pIter)).FpApi = pApi
	(*TCInstIter)(unsafe.Pointer(pIter)).FpFts = pFts
	(*TCInstIter)(unsafe.Pointer(pIter)).FiCol = iCol
	rc = (*(*func(*libc.TLS, uintptr, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*TFts5ExtensionApi)(unsafe.Pointer(pApi)).FxInstCount})))(tls, pFts, pIter+24)
	if rc == SQLITE_OK {
		rc = _fts5CInstIterNext(tls, unsafe.Pointer(pIter))
	}
	return rc
}

func _fts5FindTokenizer(tls *libc.TLS, pApi uintptr, zName uintptr, ppUserData uintptr, pTokenizer uintptr) (r int32) {
	var pMod uintptr
	var rc int32
	rc = SQLITE_OK
	pMod = _fts5LocateTokenizer(tls, pApi, zName)
	if pMod != 0 {
		if (*TFts5TokenizerModule)(unsafe.Pointer(pMod)).FbV2Native == 0 {
			*(*uintptr)(unsafe.Pointer(ppUserData)) = (*TFts5TokenizerModule)(unsafe.Pointer(pMod)).FpUserData
		} else {
			*(*uintptr)(unsafe.Pointer(ppUserData)) = pMod
		}
		*(*Tfts5_tokenizer)(unsafe.Pointer(pTokenizer)) = (*TFts5TokenizerModule)(unsafe.Pointer(pMod)).Fx1
	} else {
		*(*[24]byte)(unsafe.Pointer(pTokenizer)) = [24]byte{}
		*(*uintptr)(unsafe.Pointer(ppUserData)) = uintptr(0)
		rc = int32(SQLITE_ERROR)
	}
	return rc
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
				libc.Xmemcpy(tls, pWal+72, pSnapshot, uint64(48))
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

type Tsize_t = uint64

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

func Xsqlite3_result_subtype(tls *libc.TLS, pCtx uintptr, eSubtype uint32) {
	var pOut, v1 uintptr
	pOut = (*Tsqlite3_context)(unsafe.Pointer(pCtx)).FpOut
	(*TMem)(unsafe.Pointer(pOut)).FeSubtype = uint8(eSubtype & 255)
	v1 = pOut + 20
	*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) | int32(2048))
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

func _fts5CInstIterNext(tls *libc.TLS, pIter unsafe.Pointer) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var iEnd, rc int32
	var _ int32
	var _ int32
	var _ int32
	rc = SQLITE_OK
	*(*int32)(unsafe.Add(pIter, 28)) = -int32(1)
	*(*int32)(unsafe.Add(pIter, 32)) = -int32(1)
	for rc == SQLITE_OK && *(*int32)(unsafe.Add(pIter, 20)) < *(*int32)(unsafe.Add(pIter, 24)) {
		rc = (*(*func(*libc.TLS, uintptr, int32, uintptr, uintptr, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*TFts5ExtensionApi)(unsafe.Pointer(*(*uintptr)(pIter))).FxInst})))(tls, *(*uintptr)(unsafe.Add(pIter, 8)), *(*int32)(unsafe.Add(pIter, 20)), bp, bp+4, bp+8)
		if rc == SQLITE_OK {
			if *(*int32)(unsafe.Pointer(bp + 4)) == *(*int32)(unsafe.Add(pIter, 16)) {
				iEnd = *(*int32)(unsafe.Pointer(bp + 8)) - 1 + (*(*func(*libc.TLS, uintptr, int32) int32)(unsafe.Pointer(&struct{ uintptr }{(*TFts5ExtensionApi)(unsafe.Pointer(*(*uintptr)(pIter))).FxPhraseSize})))(tls, *(*uintptr)(unsafe.Add(pIter, 8)), *(*int32)(unsafe.Pointer(bp)))
				if *(*int32)(unsafe.Add(pIter, 28)) < 0 {
					*(*int32)(unsafe.Add(pIter, 28)) = *(*int32)(unsafe.Pointer(bp + 8))
					*(*int32)(unsafe.Add(pIter, 32)) = iEnd
				} else {
					if *(*int32)(unsafe.Pointer(bp + 8)) <= *(*int32)(unsafe.Add(pIter, 32)) {
						if iEnd > *(*int32)(unsafe.Add(pIter, 32)) {
							*(*int32)(unsafe.Add(pIter, 32)) = iEnd
						}
					} else {
						break
					}
				}
			}
			*(*int32)(unsafe.Add(pIter, 20)) = *(*int32)(unsafe.Add(pIter, 20)) + 1
		}
	}
	return rc
}

func _fts5FindTokenizer_v2(tls *libc.TLS, pApi uintptr, zName uintptr, ppUserData uintptr, ppTokenizer uintptr) (r int32) {
	var pMod uintptr
	var rc int32
	rc = SQLITE_OK
	pMod = _fts5LocateTokenizer(tls, pApi, zName)
	if pMod != 0 {
		if (*TFts5TokenizerModule)(unsafe.Pointer(pMod)).FbV2Native != 0 {
			*(*uintptr)(unsafe.Pointer(ppUserData)) = (*TFts5TokenizerModule)(unsafe.Pointer(pMod)).FpUserData
		} else {
			*(*uintptr)(unsafe.Pointer(ppUserData)) = pMod
		}
		*(*uintptr)(unsafe.Pointer(ppTokenizer)) = pMod + 48
	} else {
		*(*uintptr)(unsafe.Pointer(ppTokenizer)) = uintptr(0)
		*(*uintptr)(unsafe.Pointer(ppUserData)) = uintptr(0)
		rc = int32(SQLITE_ERROR)
	}
	return rc
}

func _fts5HighlightCb(tls *libc.TLS, pContext uintptr, tflags int32, pToken uintptr, nToken int32, iStartOff int32, iEndOff int32) (r int32) {
	var iPos, rc, v1 int32
	var p, v2 uintptr
	p = pContext
	rc = SQLITE_OK
	_ = pToken
	_ = nToken
	if tflags&1 != 0 {
		return SQLITE_OK
	}
	v2 = p + 80
	v1 = *(*int32)(unsafe.Pointer(v2))
	*(*int32)(unsafe.Pointer(v2)) = *(*int32)(unsafe.Pointer(v2)) + 1
	iPos = v1
	if (*THighlightContext)(unsafe.Pointer(p)).FiRangeEnd >= 0 {
		if iPos < (*THighlightContext)(unsafe.Pointer(p)).FiRangeStart || iPos > (*THighlightContext)(unsafe.Pointer(p)).FiRangeEnd {
			return SQLITE_OK
		}
		if (*THighlightContext)(unsafe.Pointer(p)).FiRangeStart != 0 && iPos == (*THighlightContext)(unsafe.Pointer(p)).FiRangeStart {
			(*THighlightContext)(unsafe.Pointer(p)).FiOff = iStartOff
		}
	}
	if (*THighlightContext)(unsafe.Pointer(p)).FbOpen != 0 && (iPos <= (*THighlightContext)(unsafe.Pointer(p)).Fiter.FiStart || (*THighlightContext)(unsafe.Pointer(p)).Fiter.FiStart < 0) && iStartOff > (*THighlightContext)(unsafe.Pointer(p)).FiOff {
		_fts5HighlightAppend(tls, unsafe.Pointer(&rc), unsafe.Pointer(p), (*THighlightContext)(unsafe.Pointer(p)).FzClose, -int32(1))
		(*THighlightContext)(unsafe.Pointer(p)).FbOpen = 0
	}
	if iPos == (*THighlightContext)(unsafe.Pointer(p)).Fiter.FiStart && (*THighlightContext)(unsafe.Pointer(p)).FbOpen == 0 {
		_fts5HighlightAppend(tls, unsafe.Pointer(&rc), unsafe.Pointer(p), (*THighlightContext)(unsafe.Pointer(p)).FzIn+uintptr((*THighlightContext)(unsafe.Pointer(p)).FiOff), iStartOff-(*THighlightContext)(unsafe.Pointer(p)).FiOff)
		_fts5HighlightAppend(tls, unsafe.Pointer(&rc), unsafe.Pointer(p), (*THighlightContext)(unsafe.Pointer(p)).FzOpen, -int32(1))
		(*THighlightContext)(unsafe.Pointer(p)).FiOff = iStartOff
		(*THighlightContext)(unsafe.Pointer(p)).FbOpen = int32(1)
	}
	if iPos == (*THighlightContext)(unsafe.Pointer(p)).Fiter.FiEnd {
		if (*THighlightContext)(unsafe.Pointer(p)).FbOpen == 0 {
			_fts5HighlightAppend(tls, unsafe.Pointer(&rc), unsafe.Pointer(p), (*THighlightContext)(unsafe.Pointer(p)).FzOpen, -int32(1))
			(*THighlightContext)(unsafe.Pointer(p)).FbOpen = int32(1)
		}
		_fts5HighlightAppend(tls, unsafe.Pointer(&rc), unsafe.Pointer(p), (*THighlightContext)(unsafe.Pointer(p)).FzIn+uintptr((*THighlightContext)(unsafe.Pointer(p)).FiOff), iEndOff-(*THighlightContext)(unsafe.Pointer(p)).FiOff)
		(*THighlightContext)(unsafe.Pointer(p)).FiOff = iEndOff
		if rc == SQLITE_OK {
			rc = _fts5CInstIterNext(tls, unsafe.Pointer(p+40))
		}
	}
	if iPos == (*THighlightContext)(unsafe.Pointer(p)).FiRangeEnd {
		if (*THighlightContext)(unsafe.Pointer(p)).FbOpen != 0 {
			if (*THighlightContext)(unsafe.Pointer(p)).Fiter.FiStart >= 0 && iPos >= (*THighlightContext)(unsafe.Pointer(p)).Fiter.FiStart {
				_fts5HighlightAppend(tls, unsafe.Pointer(&rc), unsafe.Pointer(p), (*THighlightContext)(unsafe.Pointer(p)).FzIn+uintptr((*THighlightContext)(unsafe.Pointer(p)).FiOff), iEndOff-(*THighlightContext)(unsafe.Pointer(p)).FiOff)
				(*THighlightContext)(unsafe.Pointer(p)).FiOff = iEndOff
			}
			_fts5HighlightAppend(tls, unsafe.Pointer(&rc), unsafe.Pointer(p), (*THighlightContext)(unsafe.Pointer(p)).FzClose, -int32(1))
			(*THighlightContext)(unsafe.Pointer(p)).FbOpen = 0
		}
		_fts5HighlightAppend(tls, unsafe.Pointer(&rc), unsafe.Pointer(p), (*THighlightContext)(unsafe.Pointer(p)).FzIn+uintptr((*THighlightContext)(unsafe.Pointer(p)).FiOff), iEndOff-(*THighlightContext)(unsafe.Pointer(p)).FiOff)
		(*THighlightContext)(unsafe.Pointer(p)).FiOff = iEndOff
	}
	return rc
}

func _fts5PorterTokenize(tls *libc.TLS, pTokenizer uintptr, pCtx uintptr, flags int32, pText uintptr, nText int32, pLoc uintptr, nLoc int32, __ccgo_fp_xToken uintptr) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var p uintptr
	var _ TPorterContext
	p = pTokenizer
	(*(*TPorterContext)(unsafe.Pointer(bp))).FxToken = __ccgo_fp_xToken
	(*(*TPorterContext)(unsafe.Pointer(bp))).FpCtx = pCtx
	(*(*TPorterContext)(unsafe.Pointer(bp))).FaBuf = p + 40
	return (*(*func(*libc.TLS, uintptr, uintptr, int32, uintptr, int32, uintptr, int32, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*TPorterTokenizer)(unsafe.Pointer(p)).Ftokenizer_v2.FxTokenize})))(tls, (*TPorterTokenizer)(unsafe.Pointer(p)).FpTokenizer, bp, flags, pText, nText, pLoc, nLoc, __ccgo_fp(_fts5PorterCb))
}

func _fts5SegIterNextPage(tls *libc.TLS, p uintptr, pIter uintptr) {
	var pLeaf, pSeg uintptr
	pSeg = (*TFts5SegIter)(unsafe.Pointer(pIter)).FpSeg
	_fts5DataRelease(tls, (*TFts5SegIter)(unsafe.Pointer(pIter)).FpLeaf)
	(*TFts5SegIter)(unsafe.Pointer(pIter)).FiLeafPgno = (*TFts5SegIter)(unsafe.Pointer(pIter)).FiLeafPgno + 1
	if (*TFts5SegIter)(unsafe.Pointer(pIter)).FpNextLeaf != 0 {
		(*TFts5SegIter)(unsafe.Pointer(pIter)).FpLeaf = (*TFts5SegIter)(unsafe.Pointer(pIter)).FpNextLeaf
		(*TFts5SegIter)(unsafe.Pointer(pIter)).FpNextLeaf = uintptr(0)
	} else {
		if (*TFts5SegIter)(unsafe.Pointer(pIter)).FiLeafPgno <= (*TFts5StructureSegment)(unsafe.Pointer(pSeg)).FpgnoLast {
			(*TFts5SegIter)(unsafe.Pointer(pIter)).FpLeaf = _fts5LeafRead(tls, p, int64((*TFts5StructureSegment)(unsafe.Pointer(pSeg)).FiSegid)<<int32(37)+int64(0)+int64(0)+int64((*TFts5SegIter)(unsafe.Pointer(pIter)).FiLeafPgno))
		} else {
			(*TFts5SegIter)(unsafe.Pointer(pIter)).FpLeaf = uintptr(0)
		}
	}
	pLeaf = (*TFts5SegIter)(unsafe.Pointer(pIter)).FpLeaf
	if pLeaf != 0 {
		(*TFts5SegIter)(unsafe.Pointer(pIter)).FiPgidxOff = (*TFts5Data)(unsafe.Pointer(pLeaf)).FszLeaf
		if (*TFts5Data)(unsafe.Pointer(pLeaf)).FszLeaf >= (*TFts5Data)(unsafe.Pointer(pLeaf)).Fnn {
			(*TFts5SegIter)(unsafe.Pointer(pIter)).FiEndofDoclist = (*TFts5Data)(unsafe.Pointer(pLeaf)).Fnn + 1
		} else {
			*(*int32)(unsafe.Pointer(pIter + 64)) += _sqlite3Fts5GetVarint32(tls, (*TFts5Data)(unsafe.Pointer(pLeaf)).Fp+uintptr((*TFts5SegIter)(unsafe.Pointer(pIter)).FiPgidxOff), unsafe.Pointer(pIter+68))
		}
	}
}

func _fts5VtoVCreate(tls *libc.TLS, pCtx uintptr, azArg uintptr, nArg int32, ppOut uintptr) (r int32) {
	var pMod, pNew uintptr
	var rc int32
	pMod = pCtx
	pNew = uintptr(0)
	rc = SQLITE_OK
	pNew = _sqlite3Fts5MallocZero(tls, unsafe.Pointer(&rc), int64(72))
	if rc == SQLITE_OK {
		(*TFts5VtoVTokenizer)(unsafe.Pointer(pNew)).Fx1 = (*TFts5TokenizerModule)(unsafe.Pointer(pMod)).Fx1
		(*TFts5VtoVTokenizer)(unsafe.Pointer(pNew)).Fx2 = (*TFts5TokenizerModule)(unsafe.Pointer(pMod)).Fx2
		(*TFts5VtoVTokenizer)(unsafe.Pointer(pNew)).FbV2Native = (*TFts5TokenizerModule)(unsafe.Pointer(pMod)).FbV2Native
		if (*TFts5TokenizerModule)(unsafe.Pointer(pMod)).FbV2Native != 0 {
			rc = (*(*func(*libc.TLS, uintptr, uintptr, int32, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*TFts5TokenizerModule)(unsafe.Pointer(pMod)).Fx2.FxCreate})))(tls, (*TFts5TokenizerModule)(unsafe.Pointer(pMod)).FpUserData, azArg, nArg, pNew+64)
		} else {
			rc = (*(*func(*libc.TLS, uintptr, uintptr, int32, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*TFts5TokenizerModule)(unsafe.Pointer(pMod)).Fx1.FxCreate})))(tls, (*TFts5TokenizerModule)(unsafe.Pointer(pMod)).FpUserData, azArg, nArg, pNew+64)
		}
		if rc != SQLITE_OK {
			Xsqlite3_free(tls, pNew)
			pNew = uintptr(0)
		}
	}
	*(*uintptr)(unsafe.Pointer(ppOut)) = pNew
	return rc
}

func _fts5WriteBtreeNoTerm(tls *libc.TLS, p uintptr, pWriter uintptr) {
	var pDlidx uintptr
	if (*TFts5SegWriter)(unsafe.Pointer(pWriter)).FbFirstRowidInPage != 0 && (*(*TFts5DlidxWriter)(unsafe.Pointer((*TFts5SegWriter)(unsafe.Pointer(pWriter)).FaDlidx))).Fbuf.Fn > 0 {
		pDlidx = (*TFts5SegWriter)(unsafe.Pointer(pWriter)).FaDlidx
		_sqlite3Fts5BufferAppendVarint(tls, unsafe.Pointer(p+60), unsafe.Pointer(pDlidx+16), 0)
	}
	(*TFts5SegWriter)(unsafe.Pointer(pWriter)).FnEmpty = (*TFts5SegWriter)(unsafe.Pointer(pWriter)).FnEmpty + 1
}

func _fts5WriteBtreeTerm(tls *libc.TLS, p uintptr, pWriter uintptr, nTerm int32, pTerm uintptr) {
	_fts5WriteFlushBtree(tls, p, pWriter)
	if (*TFts5Index)(unsafe.Pointer(p)).Frc == SQLITE_OK {
		_sqlite3Fts5BufferSet(tls, unsafe.Pointer(p+60), pWriter+96, nTerm, pTerm)
		(*TFts5SegWriter)(unsafe.Pointer(pWriter)).FiBtPage = (*TFts5SegWriter)(unsafe.Pointer(pWriter)).Fwriter.Fpgno
	}
}

func _memdbClose(tls *libc.TLS, pFile uintptr) (r int32) {
	var i, v2 int32
	var p, pVfsMutex, v3 uintptr
	p = (*TMemFile)(unsafe.Pointer(pFile)).FpStore
	if (*TMemStore)(unsafe.Pointer(p)).FzFName != 0 {
		pVfsMutex = _sqlite3MutexAlloc(tls, int32(SQLITE_MUTEX_STATIC_VFS1))
		Xsqlite3_mutex_enter(tls, pVfsMutex)
		i = 0
		for {
			if !(i < _memdb_g.FnMemStore) {
				break
			}
			if *(*uintptr)(unsafe.Pointer(_memdb_g.FapMemStore + uintptr(i)*8)) == p {
				_memdbEnter(tls, p)
				if (*TMemStore)(unsafe.Pointer(p)).FnRef == 1 {
					v3 = uintptr(unsafe.Pointer(&_memdb_g))
					*(*int32)(unsafe.Pointer(v3)) = *(*int32)(unsafe.Pointer(v3)) - 1
					v2 = *(*int32)(unsafe.Pointer(v3))
					*(*uintptr)(unsafe.Pointer(_memdb_g.FapMemStore + uintptr(i)*8)) = *(*uintptr)(unsafe.Pointer(_memdb_g.FapMemStore + uintptr(v2)*8))
					if _memdb_g.FnMemStore == 0 {
						Xsqlite3_free(tls, _memdb_g.FapMemStore)
						_memdb_g.FapMemStore = uintptr(0)
					}
				}
				break
			}
			goto _1
		_1:
			;
			i = i + 1
		}
		Xsqlite3_mutex_leave(tls, pVfsMutex)
	} else {
		_memdbEnter(tls, p)
	}
	(*TMemStore)(unsafe.Pointer(p)).FnRef = (*TMemStore)(unsafe.Pointer(p)).FnRef - 1
	if (*TMemStore)(unsafe.Pointer(p)).FnRef <= 0 {
		if (*TMemStore)(unsafe.Pointer(p)).FmFlags&1 != 0 {
			Xsqlite3_free(tls, (*TMemStore)(unsafe.Pointer(p)).FaData)
		}
		_memdbLeave(tls, p)
		Xsqlite3_mutex_free(tls, (*TMemStore)(unsafe.Pointer(p)).FpMutex)
		Xsqlite3_free(tls, p)
	} else {
		_memdbLeave(tls, p)
	}
	return SQLITE_OK
}

func _pagerAddPageToRollbackJournal(tls *libc.TLS, pPg uintptr) (r int32) {
	var cksum Tu32
	var iOff Ti64
	var pData2, pPager, v1 uintptr
	var rc int32
	pPager = (*TPgHdr)(unsafe.Pointer(pPg)).FpPager
	iOff = (*TPager)(unsafe.Pointer(pPager)).FjournalOff
	pData2 = (*TPgHdr)(unsafe.Pointer(pPg)).FpData
	cksum = _pager_cksum(tls, pPager, pData2)
	v1 = pPg + 52
	*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) | int32(8))
	rc = _write32bits(tls, (*TPager)(unsafe.Pointer(pPager)).Fjfd, iOff, (*TPgHdr)(unsafe.Pointer(pPg)).Fpgno)
	if rc != SQLITE_OK {
		return rc
	}
	rc = _sqlite3OsWrite(tls, (*TPager)(unsafe.Pointer(pPager)).Fjfd, pData2, int32((*TPager)(unsafe.Pointer(pPager)).FpageSize), iOff+4)
	if rc != SQLITE_OK {
		return rc
	}
	rc = _write32bits(tls, (*TPager)(unsafe.Pointer(pPager)).Fjfd, iOff+(*TPager)(unsafe.Pointer(pPager)).FpageSize+4, cksum)
	if rc != SQLITE_OK {
		return rc
	}
	*(*Ti64)(unsafe.Pointer(pPager + 96)) += int64(8) + (*TPager)(unsafe.Pointer(pPager)).FpageSize
	(*TPager)(unsafe.Pointer(pPager)).FnRec = (*TPager)(unsafe.Pointer(pPager)).FnRec + 1
	rc = _sqlite3BitvecSet(tls, (*TPager)(unsafe.Pointer(pPager)).FpInJournal, (*TPgHdr)(unsafe.Pointer(pPg)).Fpgno)
	rc = rc | _addToSavepointBitvecs(tls, pPager, (*TPgHdr)(unsafe.Pointer(pPg)).Fpgno)
	return rc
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

func _sqlite3Fts5BufferZero(tls *libc.TLS, pBuf unsafe.Pointer) {
	*(*int32)(unsafe.Add(pBuf, 8)) = 0
}

func _sqlite3Fts5ExprPopulatePoslists(tls *libc.TLS, pConfig uintptr, pExpr uintptr, aPopulator uintptr, iCol int32, z uintptr, n int32) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var i int32
	var pColset, pNode uintptr
	var _ TFts5ExprCtx
	(*(*TFts5ExprCtx)(unsafe.Pointer(bp))).FpExpr = pExpr
	(*(*TFts5ExprCtx)(unsafe.Pointer(bp))).FaPopulator = aPopulator
	(*(*TFts5ExprCtx)(unsafe.Pointer(bp))).FiOff = int64(iCol)<<int32(32) - 1
	i = 0
	for {
		if !(i < (*TFts5Expr)(unsafe.Pointer(pExpr)).FnPhrase) {
			break
		}
		pNode = (*TFts5ExprPhrase)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer((*TFts5Expr)(unsafe.Pointer(pExpr)).FapExprPhrase + uintptr(i)*8)))).FpNode
		pColset = (*TFts5ExprNearset)(unsafe.Pointer((*TFts5ExprNode)(unsafe.Pointer(pNode)).FpNear)).FpColset
		if pColset != 0 && 0 == _fts5ExprColsetTest(tls, pColset, iCol) || (*(*TFts5PoslistPopulator)(unsafe.Pointer(aPopulator + uintptr(i)*16))).FbMiss != 0 {
			(*(*TFts5PoslistPopulator)(unsafe.Pointer(aPopulator + uintptr(i)*16))).FbOk = 0
		} else {
			(*(*TFts5PoslistPopulator)(unsafe.Pointer(aPopulator + uintptr(i)*16))).FbOk = int32(1)
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	return _sqlite3Fts5Tokenize(tls, pConfig, int32(FTS5_TOKENIZE_DOCUMENT), z, n, bp, __ccgo_fp(_fts5ExprPopulatePoslistsCb))
}

func _sqlite3Fts5SetLocale(tls *libc.TLS, pConfig uintptr, zLocale uintptr, nLocale int32) {
	var pT uintptr
	pT = pConfig + 128
	(*TFts5TokenizerConfig)(unsafe.Pointer(pT)).FpLocale = zLocale
	(*TFts5TokenizerConfig)(unsafe.Pointer(pT)).FnLocale = nLocale
}

func _sqlite3PagerBackupPtr(tls *libc.TLS, pPager uintptr) (r uintptr) {
	return pPager + 112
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

type TFts5Bm25Data = struct {
	FnPhrase int32
	Favgdl   float64
	FaIDF    uintptr
	FaFreq   uintptr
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

type TFts5DlidxWriter = struct {
	Fpgno       int32
	FbPrevValid int32
	FiPrev      Ti64
	Fbuf        TFts5Buffer
}

type TFts5ExprCtx = struct {
	FpExpr      uintptr
	FaPopulator uintptr
	FiOff       Ti64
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

type TFts5Global = struct {
	Fapi        Tfts5_api
	Fdb         uintptr
	FiNextId    Ti64
	FpAux       uintptr
	FpTok       uintptr
	FpDfltTok   uintptr
	FpCsr       uintptr
	FaLocaleHdr [4]Tu32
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

type TFts5PoslistPopulator = struct {
	Fwriter TFts5PoslistWriter
	FbOk    int32
	FbMiss  int32
}

type TFts5PoslistWriter = struct{ FiPrev Ti64 }

type TFts5SegIter = struct {
	FpSeg            uintptr
	Fflags           int32
	FiLeafPgno       int32
	FpLeaf           uintptr
	FpNextLeaf       uintptr
	FiLeafOffset     Ti64
	FpTombArray      uintptr
	FxNext           uintptr
	FiTermLeafPgno   int32
	FiTermLeafOffset int32
	FiPgidxOff       int32
	FiEndofDoclist   int32
	FiRowidOffset    int32
	FnRowidOffset    int32
	FaRowidOffset    uintptr
	FpDlidx          uintptr
	Fterm            TFts5Buffer
	FiRowid          Ti64
	FnPos            int32
	FbDel            Tu8
}

type TFts5SegWriter = struct {
	FiSegid               int32
	Fwriter               TFts5PageWriter
	FiPrevRowid           Ti64
	FbFirstRowidInDoclist Tu8
	FbFirstRowidInPage    Tu8
	FbFirstTermInPage     Tu8
	FnLeafWritten         int32
	FnEmpty               int32
	FnDlidx               int32
	FaDlidx               uintptr
	Fbtterm               TFts5Buffer
	FiBtPage              int32
}

type TFts5StructureSegment = struct {
	FiSegid          int32
	FpgnoFirst       int32
	FpgnoLast        int32
	FiOrigin1        Tu64
	FiOrigin2        Tu64
	FnPgTombstone    int32
	FnEntryTombstone Tu64
	FnEntry          Tu64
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

const CP_UTF8 = 65001

const CREATE_NEW = 1

const FILE_ATTRIBUTE_NORMAL = 128

const FILE_BEGIN = 0

const LOCKFILE_EXCLUSIVE_LOCK = 2

const LOCKFILE_FAIL_IMMEDIATELY = 1

const OPEN_ALWAYS = 4

const OPEN_EXISTING = 3

const PAGE_READONLY = 2

const PAGE_READWRITE = 4

const SECTION_MAP_READ = 4

type TBOOL = int32

type TDWORD = uint32

type TFILETIME = struct {
	FdwLowDateTime  TDWORD
	FdwHighDateTime TDWORD
}

type TGET_FILEEX_INFO_LEVELS = int32

type THANDLE = uintptr

type THLOCAL = uintptr

type THMODULE = uintptr

type TLONG = int32

type TLONGLONG = int64

type TLPBOOL = uintptr

type TLPCSTR = uintptr

type TLPCVOID = uintptr

type TLPCWSTR = uintptr

type TLPDWORD = uintptr

type TLPHANDLE = uintptr

type TLPOVERLAPPED = uintptr

type TLPSECURITY_ATTRIBUTES = uintptr

type TLPSTR = uintptr

type TLPVOID = uintptr

type TLPWSTR = uintptr

type TPLARGE_INTEGER = uintptr

type TPVOID = uintptr

type TSYSTEM_INFO = struct {
	F__ccgo0_0 struct {
		F__ccgo1_0 [0]struct {
			FwProcessorArchitecture TWORD
			FwReserved              TWORD
		}
		FdwOemId TDWORD
	}
	FdwPageSize                  TDWORD
	FlpMinimumApplicationAddress TLPVOID
	FlpMaximumApplicationAddress TLPVOID
	FdwActiveProcessorMask       TDWORD_PTR
	FdwNumberOfProcessors        TDWORD
	FdwProcessorType             TDWORD
	FdwAllocationGranularity     TDWORD
	FwProcessorLevel             TWORD
	FwProcessorRevision          TWORD
}

type TShmRegion = struct {
	FhMap THANDLE
	FpMap uintptr
}

type TUINT = uint32

type TWCHAR = uint16

type TWIN32_FILE_ATTRIBUTE_DATA = struct {
	FdwFileAttributes TDWORD
	FftCreationTime   TFILETIME
	FftLastAccessTime TFILETIME
	FftLastWriteTime  TFILETIME
	FnFileSizeHigh    TDWORD
	FnFileSizeLow     TDWORD
}

type TWORD = uint16

type Tbyte = uint8

type TwinShm = struct {
	FpShmNode    uintptr
	FsharedMask  Tu16
	FexclMask    Tu16
	FhShm        THANDLE
	FbReadonly   int32
	FpWinShmNext uintptr
}

type TwinShmNode = struct {
	Fmutex                uintptr
	FzFilename            uintptr
	FhSharedShm           THANDLE
	FbUseSharedLockHandle int32
	FisUnlocked           int32
	FisReadonly           int32
	FszRegion             int32
	FnRegion              int32
	FaRegion              uintptr
	FlastErrno            TDWORD
	FpWinShmList          uintptr
	FpNext                uintptr
}

type TwinVfsAppData = struct {
	FpMethod  uintptr
	FpAppData uintptr
	FbNoLock  TBOOL
}

type Twin_syscall = struct {
	FzName    uintptr
	FpCurrent Tsqlite3_syscall_ptr
	FpDefault Tsqlite3_syscall_ptr
}

const WINFILE_PERSIST_WAL = 4

const WINFILE_PSOW = 16

func Xsqlite3_overload_function(tls *libc.TLS, db uintptr, zName uintptr, nArg int32) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var rc int32
	var zCopy uintptr
	Xsqlite3_mutex_enter(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	rc = libc.BoolInt32(_sqlite3FindFunction(tls, db, zName, nArg, uint8(SQLITE_UTF8), uint8(0)) != 0)
	Xsqlite3_mutex_leave(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	if rc != 0 {
		return SQLITE_OK
	}
	zCopy = Xsqlite3_mprintf(tls, __ccgo_ts+4425, libc.VaList(bp+8, zName))
	if zCopy == 0 {
		return int32(SQLITE_NOMEM)
	}
	return Xsqlite3_create_function_v2(tls, db, zName, nArg, int32(SQLITE_UTF8), zCopy, __ccgo_fp(_sqlite3InvalidFunction), uintptr(0), uintptr(0), __ccgo_fp(callbackXsqlite3_free()))
}

const _GetFileExInfoStandard = 0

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

func _btreeSetNPage(tls *libc.TLS, pBt uintptr, pPage1 uintptr) {
	var nPage int32
	nPage = int32(_sqlite3Get4byte(tls, unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage1)).FaData+28)))
	if nPage == 0 {
		_sqlite3PagerPagecount(tls, (*TBtShared)(unsafe.Pointer(pBt)).FpPager, unsafe.Pointer(&nPage))
	}
	(*TBtShared)(unsafe.Pointer(pBt)).FnPage = uint32(nPage)
}

func _fts5AsciiAddExceptions(tls *libc.TLS, p uintptr, zArg uintptr, bTokenChars int32) {
	var i int32
	i = 0
	for {
		if !(*(*int8)(unsafe.Pointer(zArg + uintptr(i))) != 0) {
			break
		}
		if int32(*(*int8)(unsafe.Pointer(zArg + uintptr(i))))&128 == 0 {
			*(*uint8)(unsafe.Pointer(p + uintptr(int32(*(*int8)(unsafe.Pointer(zArg + uintptr(i))))))) = uint8(bTokenChars)
		}
		goto _1
	_1:
		;
		i = i + 1
	}
}

func _fts5AsciiTokenize(tls *libc.TLS, pTokenizer uintptr, pCtx uintptr, iUnused int32, pText uintptr, nText int32, __ccgo_fp_xToken uintptr) (r int32) {
	bp := tls.Alloc(64)
	defer tls.Free(64)
	var a, p, pFold uintptr
	var ie, is, nByte, nFold, rc int32
	var _ [64]int8
	p = pTokenizer
	rc = SQLITE_OK
	is = 0
	nFold = int32(64)
	pFold = bp
	a = p
	_ = iUnused
	for is < nText && rc == SQLITE_OK {
		for is < nText && (int32(*(*int8)(unsafe.Pointer(pText + uintptr(is))))&128 == 0 && int32(*(*uint8)(unsafe.Pointer(a + uintptr(int32(*(*int8)(unsafe.Pointer(pText + uintptr(is)))))))) == 0) {
			is = is + 1
		}
		if is == nText {
			break
		}
		ie = is + 1
		for ie < nText && (int32(*(*int8)(unsafe.Pointer(pText + uintptr(ie))))&128 != 0 || *(*uint8)(unsafe.Pointer(a + uintptr(int32(*(*int8)(unsafe.Pointer(pText + uintptr(ie))))))) != 0) {
			ie = ie + 1
		}
		nByte = ie - is
		if nByte > nFold {
			if pFold != bp {
				Xsqlite3_free(tls, pFold)
			}
			pFold = Xsqlite3_malloc64(tls, uint64(int64(nByte)*2))
			if pFold == 0 {
				rc = int32(SQLITE_NOMEM)
				break
			}
			nFold = nByte * 2
		}
		_asciiFold(tls, pFold, pText+uintptr(is), nByte)
		rc = (*(*func(*libc.TLS, uintptr, int32, uintptr, int32, int32, int32) int32)(unsafe.Pointer(&struct{ uintptr }{__ccgo_fp_xToken})))(tls, pCtx, 0, pFold, nByte, is, ie)
		is = ie + 1
	}
	if pFold != bp {
		Xsqlite3_free(tls, pFold)
	}
	if rc == 101 {
		rc = SQLITE_OK
	}
	return rc
}

func _fts5Fts5Func(tls *libc.TLS, pCtx uintptr, nArg int32, apArg uintptr) {
	var pGlobal, ppApi uintptr
	pGlobal = Xsqlite3_user_data(tls, pCtx)
	_ = nArg
	ppApi = Xsqlite3_value_pointer(tls, *(*uintptr)(unsafe.Pointer(apArg)), __ccgo_ts+41637)
	if ppApi != 0 {
		*(*uintptr)(unsafe.Pointer(ppApi)) = pGlobal
	}
}

func _fts5GetU16(tls *libc.TLS, aIn uintptr) (r Tu16) {
	return uint16(int32(uint16(*(*Tu8)(unsafe.Pointer(aIn))))<<8 + int32(*(*Tu8)(unsafe.Pointer(aIn + 1))))
}

func _fts5IndexCorruptRowid(tls *libc.TLS, pIdx uintptr, iRowid Ti64) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	(*TFts5Index)(unsafe.Pointer(pIdx)).Frc = int32(267)
	_sqlite3Fts5ConfigErrmsg(tls, (*TFts5Index)(unsafe.Pointer(pIdx)).FpConfig, __ccgo_ts+39943, libc.VaList(bp+8, iRowid, (*TFts5Config)(unsafe.Pointer((*TFts5Index)(unsafe.Pointer(pIdx)).FpConfig)).FzName))
	return int32(267)
}

func _fts5IndexIntegrityCheckEmpty(tls *libc.TLS, p uintptr, pSeg uintptr, iFirst int32, iNoRowid int32, iLast int32) {
	var i int32
	var pLeaf uintptr
	i = iFirst
	for {
		if !((*TFts5Index)(unsafe.Pointer(p)).Frc == SQLITE_OK && i <= iLast) {
			break
		}
		pLeaf = _fts5LeafRead(tls, p, int64((*TFts5StructureSegment)(unsafe.Pointer(pSeg)).FiSegid)<<int32(37)+int64(0)+int64(0)+int64(i))
		if pLeaf != 0 {
			if !((*TFts5Data)(unsafe.Pointer(pLeaf)).FszLeaf >= (*TFts5Data)(unsafe.Pointer(pLeaf)).Fnn) || i >= iNoRowid && 0 != int32(_fts5GetU16(tls, (*TFts5Data)(unsafe.Pointer(pLeaf)).Fp)) {
				_fts5IndexCorruptRowid(tls, p, int64((*TFts5StructureSegment)(unsafe.Pointer(pSeg)).FiSegid)<<int32(37)+int64(0)+int64(0)+int64(i))
			}
		}
		_fts5DataRelease(tls, pLeaf)
		goto _1
	_1:
		;
		i = i + 1
	}
}

func _fts5LeafRead(tls *libc.TLS, p uintptr, iRowid Ti64) (r uintptr) {
	var pRet uintptr
	pRet = _fts5DataRead(tls, p, iRowid)
	if pRet != 0 {
		if (*TFts5Data)(unsafe.Pointer(pRet)).Fnn >= 4 {
			(*TFts5Data)(unsafe.Pointer(pRet)).FszLeaf = int32(_fts5GetU16(tls, (*TFts5Data)(unsafe.Pointer(pRet)).Fp+2))
		}
		if (*TFts5Data)(unsafe.Pointer(pRet)).FszLeaf < 4 || (*TFts5Data)(unsafe.Pointer(pRet)).FszLeaf > (*TFts5Data)(unsafe.Pointer(pRet)).Fnn {
			_fts5IndexCorruptRowid(tls, p, iRowid)
			_fts5DataRelease(tls, pRet)
			pRet = uintptr(0)
		}
	}
	return pRet
}

func _fts5PrefixCompress(tls *libc.TLS, nOld int32, pOld uintptr, pNew uintptr) (r int32) {
	var i int32
	i = 0
	for {
		if !(i < nOld) {
			break
		}
		if int32(*(*Tu8)(unsafe.Pointer(pOld + uintptr(i)))) != int32(*(*Tu8)(unsafe.Pointer(pNew + uintptr(i)))) {
			break
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	return i
}

func _fts5PutU16(tls *libc.TLS, aOut uintptr, iVal Tu16) {
	*(*Tu8)(unsafe.Pointer(aOut)) = uint8(int32(iVal) >> int32(8))
	*(*Tu8)(unsafe.Pointer(aOut + 1)) = uint8(int32(iVal) & int32(255))
}

func _fts5SourceIdFunc(tls *libc.TLS, pCtx uintptr, nArg int32, apUnused uintptr) {
	_ = nArg
	_ = apUnused
	Xsqlite3_result_text(tls, pCtx, __ccgo_ts+41650, -int32(1), uintptr(18446744073709551615))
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
		*(*uintptr)(unsafe.Pointer(pArg)) = Xsqlite3_mprintf(tls, __ccgo_ts+4986, libc.VaList(bp+8, (*TMemStore)(unsafe.Pointer(p)).FaData, (*TMemStore)(unsafe.Pointer(p)).Fsz))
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

func _modifyPagePointer(tls *libc.TLS, pPage uintptr, iFrom TPgno, iTo TPgno, eType Tu8) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var i, nCell, rc, v1 int32
	var pCell uintptr
	var _ TCellInfo
	if int32(eType) == 4 {
		if _sqlite3Get4byte(tls, unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FaData)) != iFrom {
			return _sqlite3CorruptError(tls, int32(77062))
		}
		_sqlite3Put4byte(tls, unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FaData), iTo)
	} else {
		if (*TMemPage)(unsafe.Pointer(pPage)).FisInit != 0 {
			v1 = SQLITE_OK
		} else {
			v1 = _btreeInitPage(tls, pPage)
		}
		rc = v1
		if rc != 0 {
			return rc
		}
		nCell = int32((*TMemPage)(unsafe.Pointer(pPage)).FnCell)
		i = 0
		for {
			if !(i < nCell) {
				break
			}
			pCell = (*TMemPage)(unsafe.Pointer(pPage)).FaData + uintptr(int32((*TMemPage)(unsafe.Pointer(pPage)).FmaskPage)&(int32(*(*Tu8)(unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FaCellIdx + uintptr(int32(2)*i))))<<int32(8)|int32(*(*Tu8)(unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FaCellIdx + uintptr(int32(2)*i) + 1)))))
			if int32(eType) == 3 {
				(*(*func(*libc.TLS, uintptr, uintptr, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TMemPage)(unsafe.Pointer(pPage)).FxParseCell})))(tls, pPage, pCell, bp)
				if uint32((*(*TCellInfo)(unsafe.Pointer(bp))).FnLocal) < (*(*TCellInfo)(unsafe.Pointer(bp))).FnPayload {
					if pCell+uintptr((*(*TCellInfo)(unsafe.Pointer(bp))).FnSize) > (*TMemPage)(unsafe.Pointer(pPage)).FaData+uintptr((*TBtShared)(unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FpBt)).FusableSize) {
						return _sqlite3CorruptError(tls, int32(77081))
					}
					if iFrom == _sqlite3Get4byte(tls, unsafe.Pointer(pCell+uintptr((*(*TCellInfo)(unsafe.Pointer(bp))).FnSize)-uintptr(4))) {
						_sqlite3Put4byte(tls, unsafe.Pointer(pCell+uintptr((*(*TCellInfo)(unsafe.Pointer(bp))).FnSize)-uintptr(4)), iTo)
						break
					}
				}
			} else {
				if pCell+4 > (*TMemPage)(unsafe.Pointer(pPage)).FaData+uintptr((*TBtShared)(unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FpBt)).FusableSize) {
					return _sqlite3CorruptError(tls, int32(77090))
				}
				if _sqlite3Get4byte(tls, unsafe.Pointer(pCell)) == iFrom {
					_sqlite3Put4byte(tls, unsafe.Pointer(pCell), iTo)
					break
				}
			}
			goto _2
		_2:
			;
			i = i + 1
		}
		if i == nCell {
			if int32(eType) != 5 || _sqlite3Get4byte(tls, unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FaData+uintptr(int32((*TMemPage)(unsafe.Pointer(pPage)).FhdrOffset)+8))) != iFrom {
				return _sqlite3CorruptError(tls, int32(77102))
			}
			_sqlite3Put4byte(tls, unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FaData+uintptr(int32((*TMemPage)(unsafe.Pointer(pPage)).FhdrOffset)+8)), iTo)
		}
	}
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

func _pagerUnlockAndRollback(tls *libc.TLS, pPager uintptr) {
	var eLock Tu8
	var errCode int32
	if int32((*TPager)(unsafe.Pointer(pPager)).FeState) != 6 && int32((*TPager)(unsafe.Pointer(pPager)).FeState) != PAGER_OPEN {
		if int32((*TPager)(unsafe.Pointer(pPager)).FeState) >= 2 {
			_sqlite3BeginBenignMalloc(tls)
			_sqlite3PagerRollback(tls, pPager)
			_sqlite3EndBenignMalloc(tls)
		} else {
			if !((*TPager)(unsafe.Pointer(pPager)).FexclusiveMode != 0) {
				_pager_end_transaction(tls, pPager, 0, 0)
			}
		}
	} else {
		if int32((*TPager)(unsafe.Pointer(pPager)).FeState) == 6 && int32((*TPager)(unsafe.Pointer(pPager)).FjournalMode) == 4 && (*Tsqlite3_file)(unsafe.Pointer((*TPager)(unsafe.Pointer(pPager)).Fjfd)).FpMethods != 0 {
			errCode = (*TPager)(unsafe.Pointer(pPager)).FerrCode
			eLock = (*TPager)(unsafe.Pointer(pPager)).FeLock
			(*TPager)(unsafe.Pointer(pPager)).FeState = uint8(PAGER_OPEN)
			(*TPager)(unsafe.Pointer(pPager)).FerrCode = SQLITE_OK
			(*TPager)(unsafe.Pointer(pPager)).FeLock = uint8(EXCLUSIVE_LOCK)
			_pager_playback(tls, pPager, int32(1))
			(*TPager)(unsafe.Pointer(pPager)).FerrCode = errCode
			(*TPager)(unsafe.Pointer(pPager)).FeLock = eLock
		}
	}
	_pager_unlock(tls, pPager)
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

func _pager_open_journal(tls *libc.TLS, pPager uintptr) (r int32) {
	var flags, nSpill, rc int32
	var pVfs uintptr
	rc = SQLITE_OK
	pVfs = (*TPager)(unsafe.Pointer(pPager)).FpVfs
	if (*TPager)(unsafe.Pointer(pPager)).FerrCode != 0 {
		return (*TPager)(unsafe.Pointer(pPager)).FerrCode
	}
	if !((*TPager)(unsafe.Pointer(pPager)).FpWal != uintptr(0)) && int32((*TPager)(unsafe.Pointer(pPager)).FjournalMode) != 2 {
		(*TPager)(unsafe.Pointer(pPager)).FpInJournal = _sqlite3BitvecCreate(tls, (*TPager)(unsafe.Pointer(pPager)).FdbSize)
		if (*TPager)(unsafe.Pointer(pPager)).FpInJournal == 0 {
			return int32(SQLITE_NOMEM)
		}
		if !((*Tsqlite3_file)(unsafe.Pointer((*TPager)(unsafe.Pointer(pPager)).Fjfd)).FpMethods != uintptr(0)) {
			if int32((*TPager)(unsafe.Pointer(pPager)).FjournalMode) == 4 {
				_sqlite3MemJournalOpen(tls, (*TPager)(unsafe.Pointer(pPager)).Fjfd)
			} else {
				flags = int32(6)
				if (*TPager)(unsafe.Pointer(pPager)).FtempFile != 0 {
					flags = flags | int32(4104)
					flags = flags | 16
					nSpill = _sqlite3Config.FnStmtSpill
				} else {
					flags = flags | 2048
					nSpill = _jrnlBufferSize(tls, pPager)
				}
				rc = _databaseIsUnmoved(tls, pPager)
				if rc == SQLITE_OK {
					rc = _sqlite3JournalOpen(tls, pVfs, (*TPager)(unsafe.Pointer(pPager)).FzJournal, (*TPager)(unsafe.Pointer(pPager)).Fjfd, flags, nSpill)
				}
			}
		}
		if rc == SQLITE_OK {
			(*TPager)(unsafe.Pointer(pPager)).FnRec = 0
			(*TPager)(unsafe.Pointer(pPager)).FjournalOff = 0
			(*TPager)(unsafe.Pointer(pPager)).FsetSuper = uint8(0)
			(*TPager)(unsafe.Pointer(pPager)).FjournalHdr = 0
			rc = _writeJournalHdr(tls, pPager)
		}
	}
	if rc != SQLITE_OK {
		_sqlite3BitvecDestroy(tls, (*TPager)(unsafe.Pointer(pPager)).FpInJournal)
		(*TPager)(unsafe.Pointer(pPager)).FpInJournal = uintptr(0)
		(*TPager)(unsafe.Pointer(pPager)).FjournalOff = 0
	} else {
		(*TPager)(unsafe.Pointer(pPager)).FeState = uint8(PAGER_WRITER_CACHEMOD)
	}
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

func _saveCursorPosition(tls *libc.TLS, pCur uintptr) (r int32) {
	var rc int32
	var v1 uintptr
	if int32((*TBtCursor)(unsafe.Pointer(pCur)).FcurFlags)&64 != 0 {
		return int32(2835)
	}
	if int32((*TBtCursor)(unsafe.Pointer(pCur)).FeState) == 2 {
		(*TBtCursor)(unsafe.Pointer(pCur)).FeState = uint8(CURSOR_VALID)
	} else {
		(*TBtCursor)(unsafe.Pointer(pCur)).FskipNext = 0
	}
	rc = _saveCursorKey(tls, pCur)
	if rc == SQLITE_OK {
		_btreeReleaseAllCursorPages(tls, pCur)
		(*TBtCursor)(unsafe.Pointer(pCur)).FeState = uint8(CURSOR_REQUIRESEEK)
	}
	v1 = pCur + 1
	*(*Tu8)(unsafe.Pointer(v1)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v1))) & int32(-15))
	return rc
}

func _saveCursorsOnList(tls *libc.TLS, p uintptr, iRoot TPgno, pExcept uintptr) (r int32) {
	var rc int32
	for cond := true; cond; cond = p != 0 {
		if p != pExcept && (uint32(0) == iRoot || (*TBtCursor)(unsafe.Pointer(p)).FpgnoRoot == iRoot) {
			if int32((*TBtCursor)(unsafe.Pointer(p)).FeState) == CURSOR_VALID || int32((*TBtCursor)(unsafe.Pointer(p)).FeState) == 2 {
				rc = _saveCursorPosition(tls, p)
				if SQLITE_OK != rc {
					return rc
				}
			} else {
				_btreeReleaseAllCursorPages(tls, p)
			}
		}
		p = (*TBtCursor)(unsafe.Pointer(p)).FpNext
	}
	return SQLITE_OK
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

func _sqlite3BtreeTripAllCursors(tls *libc.TLS, pBtree uintptr, errCode int32, writeOnly int32) (r int32) {
	var p uintptr
	var rc int32
	rc = SQLITE_OK
	if pBtree != 0 {
		_sqlite3BtreeEnter(tls, pBtree)
		p = (*TBtShared)(unsafe.Pointer((*TBtree)(unsafe.Pointer(pBtree)).FpBt)).FpCursor
		for {
			if !(p != 0) {
				break
			}
			if writeOnly != 0 && int32((*TBtCursor)(unsafe.Pointer(p)).FcurFlags)&1 == 0 {
				if int32((*TBtCursor)(unsafe.Pointer(p)).FeState) == CURSOR_VALID || int32((*TBtCursor)(unsafe.Pointer(p)).FeState) == 2 {
					rc = _saveCursorPosition(tls, p)
					if rc != SQLITE_OK {
						_sqlite3BtreeTripAllCursors(tls, pBtree, rc, 0)
						break
					}
				}
			} else {
				_sqlite3BtreeClearCursor(tls, p)
				(*TBtCursor)(unsafe.Pointer(p)).FeState = uint8(CURSOR_FAULT)
				(*TBtCursor)(unsafe.Pointer(p)).FskipNext = errCode
			}
			_btreeReleaseAllCursorPages(tls, p)
			goto _1
		_1:
			;
			p = (*TBtCursor)(unsafe.Pointer(p)).FpNext
		}
		_sqlite3BtreeLeave(tls, pBtree)
	}
	return rc
}

func _sqlite3CantopenError(tls *libc.TLS, lineno int32) (r int32) {
	return _sqlite3ReportError(tls, int32(SQLITE_CANTOPEN), lineno, __ccgo_ts+27339)
}

func _sqlite3CorruptError(tls *libc.TLS, lineno int32) (r int32) {
	return _sqlite3ReportError(tls, int32(SQLITE_CORRUPT), lineno, __ccgo_ts+27312)
}

func _sqlite3Fts5ParserFallback(tls *libc.TLS, iToken int32) (r int32) {
	_ = iToken
	return 0
}

func _sqlite3Fts5UnicodeAscii(tls *libc.TLS, aArray uintptr, aAscii uintptr) {
	var bToken, i, iTbl, n int32
	i = 0
	iTbl = 0
	for i < 128 {
		bToken = int32(*(*Tu8)(unsafe.Pointer(aArray + uintptr(int32(_aFts5UnicodeData[iTbl])&31))))
		n = int32(_aFts5UnicodeData[iTbl])>>5 + i
		for {
			if !(i < 128 && i < n) {
				break
			}
			*(*Tu8)(unsafe.Pointer(aAscii + uintptr(i))) = uint8(bToken)
			goto _1
		_1:
			;
			i = i + 1
		}
		iTbl = iTbl + 1
	}
	*(*Tu8)(unsafe.Pointer(aAscii)) = uint8(0)
}

func _sqlite3Fts5UnicodeCategory(tls *libc.TLS, iCode Tu32) (r int32) {
	var iHi, iLo, iRes, iTest, ret, v1 int32
	var iKey Tu16
	iRes = -int32(1)
	if iCode >= uint32(1048576) {
		return 0
	}
	iLo = int32(_aFts5UnicodeBlock[iCode>>16])
	iHi = int32(_aFts5UnicodeBlock[uint32(1)+iCode>>int32(16)])
	iKey = uint16(iCode & uint32(65535))
	for iHi > iLo {
		iTest = (iHi + iLo) / 2
		if int32(iKey) >= int32(_aFts5UnicodeMap[iTest]) {
			iRes = iTest
			iLo = iTest + 1
		} else {
			iHi = iTest
		}
	}
	if iRes < 0 {
		return 0
	}
	if int32(iKey) >= int32(_aFts5UnicodeMap[iRes])+int32(_aFts5UnicodeData[iRes])>>5 {
		return 0
	}
	ret = int32(_aFts5UnicodeData[iRes]) & 31
	if ret != 30 {
		return ret
	}
	if (int32(iKey)-int32(_aFts5UnicodeMap[iRes]))&1 != 0 {
		v1 = int32(5)
	} else {
		v1 = int32(9)
	}
	return v1
}

func _sqlite3Fts5UnicodeIsdiacritic(tls *libc.TLS, c int32) (r int32) {
	var mask0, mask1, v1 uint32
	mask0 = uint32(0x08029FDF)
	mask1 = uint32(0x000361F8)
	if c < 768 || c > 817 {
		return 0
	}
	if c < int32(800) {
		v1 = mask0 & (uint32(1) << (c - 768))
	} else {
		v1 = mask1 & (uint32(1) << (c - 768 - 32))
	}
	return int32(v1)
}

func _sqlite3Fts5VocabInit(tls *libc.TLS, pGlobal uintptr, db uintptr) (r int32) {
	var p uintptr
	p = pGlobal
	return Xsqlite3_create_module_v2(tls, db, __ccgo_ts+43677, uintptr(unsafe.Pointer(&_fts5Vocab)), p, uintptr(0))
}

func _sqlite3InvalidFunction(tls *libc.TLS, context uintptr, NotUsed int32, NotUsed2 uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var zErr, zName uintptr
	zName = Xsqlite3_user_data(tls, context)
	_ = NotUsed
	_ = NotUsed2
	zErr = Xsqlite3_mprintf(tls, __ccgo_ts+26987, libc.VaList(bp+8, zName))
	Xsqlite3_result_error(tls, context, zErr, -int32(1))
	Xsqlite3_free(tls, zErr)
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

func _sqlite3PagerClose(tls *libc.TLS, pPager uintptr, db uintptr) (r int32) {
	var a, pTmp uintptr
	pTmp = (*TPager)(unsafe.Pointer(pPager)).FpTmpSpace
	_sqlite3BeginBenignMalloc(tls)
	_pagerFreeMapHdrs(tls, pPager)
	(*TPager)(unsafe.Pointer(pPager)).FexclusiveMode = uint8(0)
	a = uintptr(0)
	if db != 0 && uint64(0) == (*Tsqlite3)(unsafe.Pointer(db)).Fflags&2048 && SQLITE_OK == _databaseIsUnmoved(tls, pPager) {
		a = pTmp
	}
	_sqlite3WalClose(tls, (*TPager)(unsafe.Pointer(pPager)).FpWal, db, int32((*TPager)(unsafe.Pointer(pPager)).FwalSyncFlags), int32((*TPager)(unsafe.Pointer(pPager)).FpageSize), a)
	(*TPager)(unsafe.Pointer(pPager)).FpWal = uintptr(0)
	_pager_reset(tls, pPager)
	if (*TPager)(unsafe.Pointer(pPager)).FmemDb != 0 {
		_pager_unlock(tls, pPager)
	} else {
		if (*Tsqlite3_file)(unsafe.Pointer((*TPager)(unsafe.Pointer(pPager)).Fjfd)).FpMethods != 0 {
			_pager_error(tls, pPager, _pagerSyncHotJournal(tls, pPager))
		}
		_pagerUnlockAndRollback(tls, pPager)
	}
	_sqlite3EndBenignMalloc(tls)
	_sqlite3OsClose(tls, (*TPager)(unsafe.Pointer(pPager)).Fjfd)
	_sqlite3OsClose(tls, (*TPager)(unsafe.Pointer(pPager)).Ffd)
	_sqlite3PageFree(tls, pTmp)
	_sqlite3PcacheClose(tls, (*TPager)(unsafe.Pointer(pPager)).FpPCache)
	Xsqlite3_free(tls, pPager)
	return SQLITE_OK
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

func _sqlite3PagerGetJournalMode(tls *libc.TLS, pPager uintptr) (r int32) {
	return int32((*TPager)(unsafe.Pointer(pPager)).FjournalMode)
}

func _sqlite3PagerPagecount(tls *libc.TLS, pPager uintptr, pnPage unsafe.Pointer) {
	*(*int32)(pnPage) = int32((*TPager)(unsafe.Pointer(pPager)).FdbSize)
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

func _sqlite3PagerWrite(tls *libc.TLS, pPg uintptr) (r int32) {
	var pPager uintptr
	pPager = (*TPgHdr)(unsafe.Pointer(pPg)).FpPager
	if int32((*TPgHdr)(unsafe.Pointer(pPg)).Fflags)&4 != 0 && (*TPager)(unsafe.Pointer(pPager)).FdbSize >= (*TPgHdr)(unsafe.Pointer(pPg)).Fpgno {
		if (*TPager)(unsafe.Pointer(pPager)).FnSavepoint != 0 {
			return _subjournalPageIfRequired(tls, pPg)
		}
		return SQLITE_OK
	} else {
		if (*TPager)(unsafe.Pointer(pPager)).FerrCode != 0 {
			return (*TPager)(unsafe.Pointer(pPager)).FerrCode
		} else {
			if (*TPager)(unsafe.Pointer(pPager)).FsectorSize > uint32((*TPager)(unsafe.Pointer(pPager)).FpageSize) {
				return _pagerWriteLargeSector(tls, pPg)
			} else {
				return _pager_write(tls, pPg)
			}
		}
	}
	return r
}

func _sqlite3Strlen30(tls *libc.TLS, z uintptr) (r int32) {
	if z == 0 {
		return 0
	}
	return int32(0x3fffffff) & int32(libc.Xstrlen(tls, z))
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
		Xsqlite3_log(tls, rx, __ccgo_ts+5181, libc.VaList(bp+16, (*TWal)(unsafe.Pointer(pWal)).FzWalName))
	}
}

func _winClose(tls *libc.TLS, id uintptr) (r int32) {
	var cnt, rc, v1 int32
	var pFile uintptr
	var v2, v3 bool
	cnt = 0
	pFile = id
	_winUnmapfile(tls, pFile)
	for {
		rc = (*(*func(*libc.TLS, THANDLE) TBOOL)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(1)].FpCurrent})))(tls, (*TwinFile)(unsafe.Pointer(pFile)).Fh)
		goto _4
	_4:
		;
		if v2 = rc == 0; v2 {
			cnt = cnt + 1
			v1 = cnt
		}
		if v3 = v2 && v1 < 3; v3 {
			(*(*func(*libc.TLS, TDWORD))(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(38)].FpCurrent})))(tls, uint32(100))
		}
		if !(v3 && libc.Bool(int32(1) != 0)) {
			break
		}
	}
	if rc != 0 {
		(*TwinFile)(unsafe.Pointer(pFile)).Fh = uintptr(0)
	}
	if rc != 0 {
		v1 = SQLITE_OK
	} else {
		v1 = _winLogErrorAtLine(tls, int32(4106), (*(*func(*libc.TLS) TDWORD)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(14)].FpCurrent})))(tls), __ccgo_ts+4541, (*TwinFile)(unsafe.Pointer(pFile)).FzPath, int32(51211))
	}
	return v1
}

func _winConvertFromUtf8Filename(tls *libc.TLS, zFilename uintptr) (r TLPWSTR) {
	var zConverted TLPWSTR
	zConverted = uintptr(0)
	zConverted = _winUtf8ToUnicode(tls, zFilename)
	return zConverted
}

func _winDelete(tls *libc.TLS, pVfs uintptr, zFilename uintptr, syncDir int32) (r int32) {
	var attr, lastErrno TDWORD
	var cnt, rc int32
	var zConverted TLPWSTR
	cnt = 0
	lastErrno = uint32(0)
	_ = pVfs
	_ = syncDir
	zConverted = _winConvertFromUtf8Filename(tls, zFilename)
	if zConverted == 0 {
		return int32(3082)
	}
	for cond := true; cond; cond = int32(1) != 0 {
		attr = (*(*func(*libc.TLS, TLPCWSTR) TDWORD)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(10)].FpCurrent})))(tls, zConverted)
		if attr == uint32(4294967295) {
			lastErrno = (*(*func(*libc.TLS) TDWORD)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(14)].FpCurrent})))(tls)
			if lastErrno == 2 || lastErrno == 3 {
				rc = int32(5898)
			} else {
				rc = int32(SQLITE_ERROR)
			}
			break
		}
		if attr&16 != 0 {
			rc = int32(SQLITE_ERROR)
			break
		}
		if (*(*func(*libc.TLS, TLPCWSTR) TBOOL)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(5)].FpCurrent})))(tls, zConverted) != 0 {
			rc = SQLITE_OK
			break
		}
		if !(_winRetryIoerr(tls, unsafe.Pointer(&cnt), unsafe.Pointer(&lastErrno)) != 0) {
			rc = int32(SQLITE_ERROR)
			break
		}
	}
	if rc != 0 && rc != int32(5898) {
		rc = _winLogErrorAtLine(tls, int32(2570), lastErrno, __ccgo_ts+4867, zFilename, int32(53999))
	} else {
		_winLogIoerr(tls, cnt, int32(54001))
	}
	Xsqlite3_free(tls, zConverted)
	return rc
}

func _winDlError(tls *libc.TLS, pVfs uintptr, nBuf int32, zBufOut uintptr) {
	_ = pVfs
	_winGetLastErrorMsg(tls, (*(*func(*libc.TLS) TDWORD)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(14)].FpCurrent})))(tls), nBuf, zBufOut)
}

func _winDlOpen(tls *libc.TLS, pVfs uintptr, zFilename uintptr) (r uintptr) {
	var h THANDLE
	var zConverted TLPWSTR
	var v1 THMODULE
	h = uintptr(0)
	zConverted = _winConvertFromUtf8Filename(tls, zFilename)
	_ = pVfs
	if zConverted == 0 {
		return uintptr(0)
	}
	if _aSyscall[int32(28)].FpCurrent != 0 {
		v1 = (*(*func(*libc.TLS, TLPCWSTR) THMODULE)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(28)].FpCurrent})))(tls, zConverted)
	} else {
		v1 = uintptr(0)
	}
	h = v1
	Xsqlite3_free(tls, zConverted)
	return h
}

func _winFetch(tls *libc.TLS, fd uintptr, iOff Ti64, nAmt int32, pp uintptr) (r int32) {
	var nEofBuffer, rc int32
	var pFd uintptr
	pFd = fd
	*(*uintptr)(unsafe.Pointer(pp)) = uintptr(0)
	if (*TwinFile)(unsafe.Pointer(pFd)).FmmapSizeMax > 0 {
		nEofBuffer = int32(256)
		if (*TwinFile)(unsafe.Pointer(pFd)).FpMapRegion == 0 {
			rc = _winMapfile(tls, pFd, int64(-int32(1)))
			if rc != SQLITE_OK {
				return rc
			}
		}
		if (*TwinFile)(unsafe.Pointer(pFd)).FmmapSize >= iOff+int64(nAmt)+int64(nEofBuffer) {
			*(*uintptr)(unsafe.Pointer(pp)) = (*TwinFile)(unsafe.Pointer(pFd)).FpMapRegion + uintptr(iOff)
			(*TwinFile)(unsafe.Pointer(pFd)).FnFetchOut = (*TwinFile)(unsafe.Pointer(pFd)).FnFetchOut + 1
		}
	}
	return SQLITE_OK
}

func _winFileSize__ccgo_gp(tls *libc.TLS, id uintptr, pSize unsafe.Pointer) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var pFile uintptr
	var rc int32
	var _ TLARGE_INTEGER
	pFile = id
	rc = SQLITE_OK
	if (*(*func(*libc.TLS, THANDLE, TPLARGE_INTEGER) TBOOL)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(12)].FpCurrent})))(tls, (*TwinFile)(unsafe.Pointer(pFile)).Fh, bp) == 0 {
		*(*Tsqlite3_int64)(pSize) = 0
		(*TwinFile)(unsafe.Pointer(pFile)).FlastErrno = (*(*func(*libc.TLS) TDWORD)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(14)].FpCurrent})))(tls)
		rc = _winLogErrorAtLine(tls, int32(1802), (*TwinFile)(unsafe.Pointer(pFile)).FlastErrno, __ccgo_ts+4622, (*TwinFile)(unsafe.Pointer(pFile)).FzPath, int32(51638))
	} else {
		*(*Tsqlite3_int64)(pSize) = *(*TLONGLONG)(unsafe.Pointer(&*(*TLARGE_INTEGER)(unsafe.Pointer(bp))))
	}
	return rc
}

func _winGetLastError(tls *libc.TLS, pVfs uintptr, nBuf int32, zBuf uintptr) (r int32) {
	var e TDWORD
	e = (*(*func(*libc.TLS) TDWORD)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(14)].FpCurrent})))(tls)
	_ = pVfs
	if nBuf > 0 {
		_winGetLastErrorMsg(tls, e, nBuf, zBuf)
	}
	return int32(e)
}

func _winGetLastErrorMsg(tls *libc.TLS, lastErrno TDWORD, nBuf int32, zBuf uintptr) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var dwLen TDWORD
	var zOut uintptr
	var _ TLPWSTR
	dwLen = uint32(0)
	zOut = uintptr(0)
	*(*TLPWSTR)(unsafe.Pointer(bp)) = uintptr(0)
	dwLen = (*(*func(*libc.TLS, TDWORD, TLPCVOID, TDWORD, TDWORD, TLPWSTR, TDWORD, uintptr) TDWORD)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(7)].FpCurrent})))(tls, uint32(4864), uintptr(0), lastErrno, uint32(0), bp, uint32(0), uintptr(0))
	if dwLen > 0 {
		_sqlite3BeginBenignMalloc(tls)
		zOut = _winUnicodeToUtf8(tls, *(*TLPWSTR)(unsafe.Pointer(bp)))
		_sqlite3EndBenignMalloc(tls)
		(*(*func(*libc.TLS, THLOCAL) THLOCAL)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(29)].FpCurrent})))(tls, *(*TLPWSTR)(unsafe.Pointer(bp)))
	}
	if uint32(0) == dwLen {
		Xsqlite3_snprintf(tls, nBuf, zBuf, __ccgo_ts+4428, libc.VaList(bp+16, lastErrno, lastErrno))
	} else {
		Xsqlite3_snprintf(tls, nBuf, zBuf, __ccgo_ts+4425, libc.VaList(bp+16, zOut))
		Xsqlite3_free(tls, zOut)
	}
	return 0
}

func _winHandleSeek(tls *libc.TLS, h THANDLE, iOffset Tsqlite3_int64) (r int32) {
	var rc int32
	var x TLARGE_INTEGER
	rc = SQLITE_OK
	*(*TLONGLONG)(unsafe.Pointer(&x)) = iOffset
	if (*(*func(*libc.TLS, THANDLE, TLARGE_INTEGER, TPLARGE_INTEGER, TDWORD) TBOOL)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(37)].FpCurrent})))(tls, h, x, uintptr(0), uint32(FILE_BEGIN)) == 0 {
		rc = int32(5642)
	}
	return rc
}

func _winHandleSize(tls *libc.TLS, h THANDLE, pnByte unsafe.Pointer) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var rc int32
	var _ TLARGE_INTEGER
	rc = SQLITE_OK
	if (*(*func(*libc.TLS, THANDLE, TPLARGE_INTEGER) TBOOL)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(12)].FpCurrent})))(tls, h, bp) == 0 {
		rc = int32(1802)
		*(*Tsqlite3_int64)(pnByte) = 0
	} else {
		*(*Tsqlite3_int64)(pnByte) = *(*TLONGLONG)(unsafe.Pointer(&*(*TLARGE_INTEGER)(unsafe.Pointer(bp))))
	}
	return rc
}

func _winHandleTruncate(tls *libc.TLS, h THANDLE, nByte Tsqlite3_int64) (r int32) {
	var rc int32
	rc = SQLITE_OK
	rc = _winHandleSeek(tls, h, nByte)
	if rc == SQLITE_OK {
		if 0 == (*(*func(*libc.TLS, THANDLE) TBOOL)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(36)].FpCurrent})))(tls, h) {
			rc = int32(1546)
		}
	}
	return rc
}

func _winHandleUnlock(tls *libc.TLS, h THANDLE, iOff int32, nByte int32) (r int32) {
	var ret TBOOL
	var v1 int32
	ret = _winUnlockFile(tls, unsafe.Pointer(&h), uint32(iOff), uint32(0), uint32(nByte), uint32(0))
	if ret != 0 {
		v1 = SQLITE_OK
	} else {
		v1 = int32(2058)
	}
	return v1
}

func _winIsUNCPath(tls *libc.TLS, zFile uintptr) (r int32) {
	if int32(*(*int8)(unsafe.Pointer(zFile))) == 92 && int32(*(*int8)(unsafe.Pointer(zFile + 1))) == 92 {
		if int32(*(*int8)(unsafe.Pointer(zFile + 2))) == 63 && int32(*(*int8)(unsafe.Pointer(zFile + 3))) == 92 && int32(_sqlite3CtypeMap[uint8(*(*int8)(unsafe.Pointer(zFile + 4)))])&2 != 0 && int32(*(*int8)(unsafe.Pointer(zFile + 5))) == 58 && (int32(*(*int8)(unsafe.Pointer(zFile + 6))) == 47 || int32(*(*int8)(unsafe.Pointer(zFile + 6))) == 92) {
			return sqlite3_win_test_unc_locking
		} else {
			return int32(1)
		}
	}
	return sqlite3_win_test_unc_locking
}

func _winLockSharedMemory(tls *libc.TLS, pShmNode uintptr, nMs TDWORD) (r int32) {
	var h THANDLE
	var rc int32
	h = (*TwinShmNode)(unsafe.Pointer(pShmNode)).FhSharedShm
	rc = SQLITE_OK
	rc = _winHandleLockTimeout(tls, h, uint32(128), uint32(1), int32(1), uint32(0))
	if rc == SQLITE_OK {
		if (*TwinShmNode)(unsafe.Pointer(pShmNode)).FisReadonly != 0 {
			rc = int32(1288)
		} else {
			if SQLITE_OK != _winHandleTruncate(tls, h, 0) {
				rc = _winZeroSharedMemory(tls, h)
			}
		}
		_winUnlockFile(tls, unsafe.Pointer(&h), uint32(128), uint32(0), uint32(1), uint32(0))
	} else {
		if rc&255 == 5 {
			rc = SQLITE_OK
		}
	}
	if rc == SQLITE_OK {
		rc = _winHandleLockTimeout(tls, h, uint32(128), uint32(1), 0, nMs)
		if rc == SQLITE_OK {
			(*TwinShmNode)(unsafe.Pointer(pShmNode)).FisUnlocked = 0
		}
	}
	return rc
}

func _winLogErrorAtLine(tls *libc.TLS, errcode int32, lastErrno TDWORD, zFunc uintptr, zPath uintptr, iLine int32) (r int32) {
	bp := tls.Alloc(560)
	defer tls.Free(560)
	var i int32
	var _ [500]int8
	(*(*[500]int8)(unsafe.Pointer(bp)))[0] = 0
	_winGetLastErrorMsg(tls, lastErrno, int32(500), bp)
	if zPath == 0 {
		zPath = __ccgo_ts + 1730
	}
	i = 0
	for {
		if !((*(*[500]int8)(unsafe.Pointer(bp)))[i] != 0 && int32((*(*[500]int8)(unsafe.Pointer(bp)))[i]) != 13 && int32((*(*[500]int8)(unsafe.Pointer(bp)))[i]) != 10) {
			break
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	(*(*[500]int8)(unsafe.Pointer(bp)))[i] = 0
	Xsqlite3_log(tls, errcode, __ccgo_ts+4448, libc.VaList(bp+512, iLine, lastErrno, zFunc, zPath, bp))
	return errcode
}

func _winLogIoerr(tls *libc.TLS, nRetry int32, lineno int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	if nRetry != 0 {
		Xsqlite3_log(tls, int32(SQLITE_NOTICE), __ccgo_ts+4479, libc.VaList(bp+8, _winIoerrRetryDelay*nRetry*(nRetry+1)/2, lineno))
	}
}

func _winRetryIoerr(tls *libc.TLS, pnRetry unsafe.Pointer, pError unsafe.Pointer) (r int32) {
	var e TDWORD
	e = (*(*func(*libc.TLS) TDWORD)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(14)].FpCurrent})))(tls)
	if *(*int32)(pnRetry) >= _winIoerrRetry {
		if pError != nil {
			*(*TDWORD)(pError) = e
		}
		return 0
	}
	if e == 5 || e == 32 || e == 33 || e == 55 || e == 64 || e == 121 || e == 1231 {
		(*(*func(*libc.TLS, TDWORD))(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(38)].FpCurrent})))(tls, uint32(_winIoerrRetryDelay*(int32(1)+*(*int32)(pnRetry))))
		*(*int32)(pnRetry) = *(*int32)(pnRetry) + 1
		return int32(1)
	}
	if pError != nil {
		*(*TDWORD)(pError) = e
	}
	return 0
}

func _winSeekFile(tls *libc.TLS, pFile uintptr, iOffset Tsqlite3_int64) (r int32) {
	var rc int32
	rc = _winHandleSeek(tls, (*TwinFile)(unsafe.Pointer(pFile)).Fh, iOffset)
	if rc != SQLITE_OK {
		(*TwinFile)(unsafe.Pointer(pFile)).FlastErrno = (*(*func(*libc.TLS) TDWORD)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(14)].FpCurrent})))(tls)
		_winLogErrorAtLine(tls, rc, (*TwinFile)(unsafe.Pointer(pFile)).FlastErrno, __ccgo_ts+4529, (*TwinFile)(unsafe.Pointer(pFile)).FzPath, int32(51161))
	}
	return rc
}

func _winShmEnterMutex(tls *libc.TLS) {
	Xsqlite3_mutex_enter(tls, _winBigLock)
}

func _winShmLeaveMutex(tls *libc.TLS) {
	Xsqlite3_mutex_leave(tls, _winBigLock)
}

func _winTruncate(tls *libc.TLS, id uintptr, nByte Tsqlite3_int64) (r int32) {
	var lastErrno, v1 TDWORD
	var oldMmapSize Tsqlite3_int64
	var pFile uintptr
	var rc int32
	var v2 bool
	pFile = id
	rc = SQLITE_OK
	if (*TwinFile)(unsafe.Pointer(pFile)).FnFetchOut > 0 {
		return SQLITE_OK
	}
	if (*TwinFile)(unsafe.Pointer(pFile)).FszChunk > 0 {
		nByte = (nByte + int64((*TwinFile)(unsafe.Pointer(pFile)).FszChunk) - 1) / int64((*TwinFile)(unsafe.Pointer(pFile)).FszChunk) * int64((*TwinFile)(unsafe.Pointer(pFile)).FszChunk)
	}
	if (*TwinFile)(unsafe.Pointer(pFile)).FpMapRegion != 0 {
		oldMmapSize = (*TwinFile)(unsafe.Pointer(pFile)).FmmapSize
	} else {
		oldMmapSize = 0
	}
	_winUnmapfile(tls, pFile)
	if _winSeekFile(tls, pFile, nByte) != 0 {
		rc = _winLogErrorAtLine(tls, int32(1546), (*TwinFile)(unsafe.Pointer(pFile)).FlastErrno, __ccgo_ts+4578, (*TwinFile)(unsafe.Pointer(pFile)).FzPath, int32(51504))
	} else {
		if v2 = 0 == (*(*func(*libc.TLS, THANDLE) TBOOL)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(36)].FpCurrent})))(tls, (*TwinFile)(unsafe.Pointer(pFile)).Fh); v2 {
			v1 = (*(*func(*libc.TLS) TDWORD)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(14)].FpCurrent})))(tls)
			lastErrno = v1
		}
		if v2 && v1 != 1224 {
			(*TwinFile)(unsafe.Pointer(pFile)).FlastErrno = lastErrno
			rc = _winLogErrorAtLine(tls, int32(1546), (*TwinFile)(unsafe.Pointer(pFile)).FlastErrno, __ccgo_ts+4591, (*TwinFile)(unsafe.Pointer(pFile)).FzPath, int32(51509))
		}
	}
	if rc == SQLITE_OK && oldMmapSize > 0 {
		if oldMmapSize > nByte {
			_winMapfile(tls, pFile, int64(-int32(1)))
		} else {
			_winMapfile(tls, pFile, oldMmapSize)
		}
	}
	return rc
}

func _winUnfetch(tls *libc.TLS, fd uintptr, iOff Ti64, p uintptr) (r int32) {
	var pFd uintptr
	pFd = fd
	if p != 0 {
		(*TwinFile)(unsafe.Pointer(pFd)).FnFetchOut = (*TwinFile)(unsafe.Pointer(pFd)).FnFetchOut - 1
	} else {
		_winUnmapfile(tls, pFd)
	}
	return SQLITE_OK
}

func _winUnicodeToUtf8(tls *libc.TLS, zWideText TLPCWSTR) (r uintptr) {
	var nByte int32
	var zText uintptr
	nByte = (*(*func(*libc.TLS, TUINT, TDWORD, TLPCWSTR, int32, TLPSTR, int32, TLPCSTR, TLPBOOL) int32)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(41)].FpCurrent})))(tls, uint32(CP_UTF8), uint32(0), zWideText, -int32(1), uintptr(0), 0, uintptr(0), uintptr(0))
	if nByte == 0 {
		return uintptr(0)
	}
	zText = _sqlite3MallocZero(tls, uint64(nByte))
	if zText == 0 {
		return uintptr(0)
	}
	nByte = (*(*func(*libc.TLS, TUINT, TDWORD, TLPCWSTR, int32, TLPSTR, int32, TLPCSTR, TLPBOOL) int32)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(41)].FpCurrent})))(tls, uint32(CP_UTF8), uint32(0), zWideText, -int32(1), zText, nByte, uintptr(0), uintptr(0))
	if nByte == 0 {
		Xsqlite3_free(tls, zText)
		zText = uintptr(0)
	}
	return zText
}

func _winUnmapfile(tls *libc.TLS, pFile uintptr) (r int32) {
	if (*TwinFile)(unsafe.Pointer(pFile)).FpMapRegion != 0 {
		if !((*(*func(*libc.TLS, TLPCVOID) TBOOL)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(40)].FpCurrent})))(tls, (*TwinFile)(unsafe.Pointer(pFile)).FpMapRegion) != 0) {
			(*TwinFile)(unsafe.Pointer(pFile)).FlastErrno = (*(*func(*libc.TLS) TDWORD)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(14)].FpCurrent})))(tls)
			return _winLogErrorAtLine(tls, int32(6154), (*TwinFile)(unsafe.Pointer(pFile)).FlastErrno, __ccgo_ts+4720, (*TwinFile)(unsafe.Pointer(pFile)).FzPath, int32(53172))
		}
		(*TwinFile)(unsafe.Pointer(pFile)).FpMapRegion = uintptr(0)
		(*TwinFile)(unsafe.Pointer(pFile)).FmmapSize = 0
	}
	if (*TwinFile)(unsafe.Pointer(pFile)).FhMap != uintptr(0) {
		if !((*(*func(*libc.TLS, THANDLE) TBOOL)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(1)].FpCurrent})))(tls, (*TwinFile)(unsafe.Pointer(pFile)).FhMap) != 0) {
			(*TwinFile)(unsafe.Pointer(pFile)).FlastErrno = (*(*func(*libc.TLS) TDWORD)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(14)].FpCurrent})))(tls)
			return _winLogErrorAtLine(tls, int32(6154), (*TwinFile)(unsafe.Pointer(pFile)).FlastErrno, __ccgo_ts+4734, (*TwinFile)(unsafe.Pointer(pFile)).FzPath, int32(53183))
		}
		(*TwinFile)(unsafe.Pointer(pFile)).FhMap = uintptr(0)
	}
	return SQLITE_OK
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

type byte = Tbyte

const sqlite3_win_test_unc_locking = 0

const TRUE = 1

func _fts5ValueToText(tls *libc.TLS, pVal uintptr) (r uintptr) {
	var zRet, v1 uintptr
	zRet = Xsqlite3_value_text(tls, pVal)
	if zRet != 0 {
		v1 = zRet
	} else {
		v1 = __ccgo_ts + 1730
	}
	return v1
}

func _fts5WriteFlushBtree(tls *libc.TLS, p uintptr, pWriter uintptr) {
	var bFlag int32
	var z, v1 uintptr
	if (*TFts5SegWriter)(unsafe.Pointer(pWriter)).FiBtPage == 0 {
		return
	}
	bFlag = _fts5WriteFlushDlidx(tls, p, pWriter)
	if (*TFts5Index)(unsafe.Pointer(p)).Frc == SQLITE_OK {
		if (*TFts5SegWriter)(unsafe.Pointer(pWriter)).Fbtterm.Fn > 0 {
			v1 = (*TFts5SegWriter)(unsafe.Pointer(pWriter)).Fbtterm.Fp
		} else {
			v1 = __ccgo_ts + 1730
		}
		z = v1
		Xsqlite3_bind_blob(tls, (*TFts5Index)(unsafe.Pointer(p)).FpIdxWriter, int32(2), z, (*TFts5SegWriter)(unsafe.Pointer(pWriter)).Fbtterm.Fn, uintptr(0))
		Xsqlite3_bind_int64(tls, (*TFts5Index)(unsafe.Pointer(p)).FpIdxWriter, int32(3), int64(bFlag)+int64((*TFts5SegWriter)(unsafe.Pointer(pWriter)).FiBtPage)<<int32(1))
		Xsqlite3_step(tls, (*TFts5Index)(unsafe.Pointer(p)).FpIdxWriter)
		(*TFts5Index)(unsafe.Pointer(p)).Frc = Xsqlite3_reset(tls, (*TFts5Index)(unsafe.Pointer(p)).FpIdxWriter)
		Xsqlite3_bind_null(tls, (*TFts5Index)(unsafe.Pointer(p)).FpIdxWriter, int32(2))
	}
	(*TFts5SegWriter)(unsafe.Pointer(pWriter)).FiBtPage = 0
}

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

type TPorterTokenizer = struct {
	Ftokenizer_v2 Tfts5_tokenizer_v2
	FpTokenizer   uintptr
	FaBuf         [128]int8
}

func _asciiFold(tls *libc.TLS, aOut uintptr, aIn uintptr, nByte int32) {
	var c int8
	var i int32
	i = 0
	for {
		if !(i < nByte) {
			break
		}
		c = *(*int8)(unsafe.Pointer(aIn + uintptr(i)))
		if int32(c) >= 65 && int32(c) <= 90 {
			c = int8(int32(c) + int32(32))
		}
		*(*int8)(unsafe.Pointer(aOut + uintptr(i))) = c
		goto _1
	_1:
		;
		i = i + 1
	}
}

func _fts5PorterGobbleVC(tls *libc.TLS, zStem uintptr, nStem int32, bPrevCons int32) (r int32) {
	var bCons, i, v2 int32
	bCons = bPrevCons
	i = 0
	for {
		if !(i < nStem) {
			break
		}
		v2 = libc.BoolInt32(!(_fts5PorterIsVowel(tls, *(*int8)(unsafe.Pointer(zStem + uintptr(i))), bCons) != 0))
		bCons = v2
		if 0 == v2 {
			break
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	i = i + 1
	for {
		if !(i < nStem) {
			break
		}
		v2 = libc.BoolInt32(!(_fts5PorterIsVowel(tls, *(*int8)(unsafe.Pointer(zStem + uintptr(i))), bCons) != 0))
		bCons = v2
		if v2 != 0 {
			return i + 1
		}
		goto _3
	_3:
		;
		i = i + 1
	}
	return 0
}

func _fts5PorterIsVowel(tls *libc.TLS, c int8, bYIsVowel int32) (r int32) {
	return libc.BoolInt32(int32(c) == 97 || int32(c) == 101 || int32(c) == 105 || int32(c) == 111 || int32(c) == 117 || bYIsVowel != 0 && int32(c) == 121)
}

func _fts5PorterStep1A(tls *libc.TLS, aBuf uintptr, pnBuf unsafe.Pointer) {
	var nBuf int32
	nBuf = *(*int32)(pnBuf)
	if int32(*(*int8)(unsafe.Pointer(aBuf + uintptr(nBuf-1)))) == 115 {
		if int32(*(*int8)(unsafe.Pointer(aBuf + uintptr(nBuf-2)))) == 101 {
			if nBuf > 4 && int32(*(*int8)(unsafe.Pointer(aBuf + uintptr(nBuf-4)))) == 115 && int32(*(*int8)(unsafe.Pointer(aBuf + uintptr(nBuf-3)))) == 115 || nBuf > 3 && int32(*(*int8)(unsafe.Pointer(aBuf + uintptr(nBuf-3)))) == 105 {
				*(*int32)(pnBuf) = nBuf - 2
			} else {
				*(*int32)(pnBuf) = nBuf - 1
			}
		} else {
			if int32(*(*int8)(unsafe.Pointer(aBuf + uintptr(nBuf-2)))) != 115 {
				*(*int32)(pnBuf) = nBuf - 1
			}
		}
	}
}

func _fts5Porter_MGt1_and_S_or_T(tls *libc.TLS, zStem uintptr, nStem int32) (r int32) {
	return libc.BoolInt32((int32(*(*int8)(unsafe.Pointer(zStem + uintptr(nStem-1)))) == 115 || int32(*(*int8)(unsafe.Pointer(zStem + uintptr(nStem-1)))) == 116) && _fts5Porter_MGt1(tls, zStem, nStem) != 0)
}

func _fts5Porter_Ostar(tls *libc.TLS, zStem uintptr, nStem int32) (r int32) {
	var bCons, i, mask int32
	if int32(*(*int8)(unsafe.Pointer(zStem + uintptr(nStem-1)))) == 119 || int32(*(*int8)(unsafe.Pointer(zStem + uintptr(nStem-1)))) == 120 || int32(*(*int8)(unsafe.Pointer(zStem + uintptr(nStem-1)))) == 121 {
		return 0
	} else {
		mask = 0
		bCons = 0
		i = 0
		for {
			if !(i < nStem) {
				break
			}
			bCons = libc.BoolInt32(!(_fts5PorterIsVowel(tls, *(*int8)(unsafe.Pointer(zStem + uintptr(i))), bCons) != 0))
			mask = (mask<<1 + bCons) & 7
			goto _1
		_1:
			;
			i = i + 1
		}
		return libc.BoolInt32(mask == 5)
	}
	return r
}

func _fts5Porter_Vowel(tls *libc.TLS, zStem uintptr, nStem int32) (r int32) {
	var i int32
	i = 0
	for {
		if !(i < nStem) {
			break
		}
		if _fts5PorterIsVowel(tls, *(*int8)(unsafe.Pointer(zStem + uintptr(i))), libc.BoolInt32(i > 0)) != 0 {
			return int32(1)
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	return 0
}

func _fts5QueryTerm(tls *libc.TLS, pToken uintptr, nToken int32) (r int32) {
	var ii int32
	ii = 0
	for {
		if !(ii < nToken && *(*int8)(unsafe.Pointer(pToken + uintptr(ii))) != 0) {
			break
		}
		goto _1
	_1:
		;
		ii = ii + 1
	}
	return ii
}

func _fts5SentenceFinderCb(tls *libc.TLS, pContext uintptr, tflags int32, pToken uintptr, nToken int32, iStartOff int32, iEndOff int32) (r int32) {
	var c int8
	var i, rc int32
	var p uintptr
	rc = SQLITE_OK
	_ = pToken
	_ = nToken
	_ = iEndOff
	if tflags&1 == 0 {
		p = pContext
		if (*TFts5SFinder)(unsafe.Pointer(p)).FiPos > 0 {
			c = 0
			i = iStartOff - 1
			for {
				if !(i >= 0) {
					break
				}
				c = *(*int8)(unsafe.Pointer((*TFts5SFinder)(unsafe.Pointer(p)).FzDoc + uintptr(i)))
				if int32(c) != 32 && int32(c) != 9 && int32(c) != 10 && int32(c) != 13 {
					break
				}
				goto _1
			_1:
				;
				i = i - 1
			}
			if i != iStartOff-1 && (int32(c) == 46 || int32(c) == 58) {
				rc = _fts5SentenceFinderAdd(tls, p, (*TFts5SFinder)(unsafe.Pointer(p)).FiPos)
			}
		} else {
			rc = _fts5SentenceFinderAdd(tls, p, 0)
		}
		(*TFts5SFinder)(unsafe.Pointer(p)).FiPos = (*TFts5SFinder)(unsafe.Pointer(p)).FiPos + 1
	}
	return rc
}

func _sqlite3Fts5UnicodeCatParse(tls *libc.TLS, zCat uintptr, aArray uintptr) (r int32) {
	*(*Tu8)(unsafe.Pointer(aArray)) = uint8(1)
	switch int32(*(*int8)(unsafe.Pointer(zCat))) {
	case int32('C'):
		switch int32(*(*int8)(unsafe.Pointer(zCat + 1))) {
		case int32('c'):
			*(*Tu8)(unsafe.Pointer(aArray + 1)) = uint8(1)
		case int32('f'):
			*(*Tu8)(unsafe.Pointer(aArray + 2)) = uint8(1)
		case int32('n'):
			*(*Tu8)(unsafe.Pointer(aArray + 3)) = uint8(1)
		case int32('s'):
			*(*Tu8)(unsafe.Pointer(aArray + 4)) = uint8(1)
		case int32('o'):
			*(*Tu8)(unsafe.Pointer(aArray + 31)) = uint8(1)
		case int32('*'):
			*(*Tu8)(unsafe.Pointer(aArray + 1)) = uint8(1)
			*(*Tu8)(unsafe.Pointer(aArray + 2)) = uint8(1)
			*(*Tu8)(unsafe.Pointer(aArray + 3)) = uint8(1)
			*(*Tu8)(unsafe.Pointer(aArray + 4)) = uint8(1)
			*(*Tu8)(unsafe.Pointer(aArray + 31)) = uint8(1)
		default:
			return int32(1)
		}
	case int32('L'):
		switch int32(*(*int8)(unsafe.Pointer(zCat + 1))) {
		case int32('l'):
			*(*Tu8)(unsafe.Pointer(aArray + 5)) = uint8(1)
		case int32('m'):
			*(*Tu8)(unsafe.Pointer(aArray + 6)) = uint8(1)
		case int32('o'):
			*(*Tu8)(unsafe.Pointer(aArray + 7)) = uint8(1)
		case int32('t'):
			*(*Tu8)(unsafe.Pointer(aArray + 8)) = uint8(1)
		case int32('u'):
			*(*Tu8)(unsafe.Pointer(aArray + 9)) = uint8(1)
		case int32('C'):
			*(*Tu8)(unsafe.Pointer(aArray + 30)) = uint8(1)
		case int32('*'):
			*(*Tu8)(unsafe.Pointer(aArray + 5)) = uint8(1)
			*(*Tu8)(unsafe.Pointer(aArray + 6)) = uint8(1)
			*(*Tu8)(unsafe.Pointer(aArray + 7)) = uint8(1)
			*(*Tu8)(unsafe.Pointer(aArray + 8)) = uint8(1)
			*(*Tu8)(unsafe.Pointer(aArray + 9)) = uint8(1)
			*(*Tu8)(unsafe.Pointer(aArray + 30)) = uint8(1)
		default:
			return int32(1)
		}
	case int32('M'):
		switch int32(*(*int8)(unsafe.Pointer(zCat + 1))) {
		case int32('c'):
			*(*Tu8)(unsafe.Pointer(aArray + 10)) = uint8(1)
		case int32('e'):
			*(*Tu8)(unsafe.Pointer(aArray + 11)) = uint8(1)
		case int32('n'):
			*(*Tu8)(unsafe.Pointer(aArray + 12)) = uint8(1)
		case int32('*'):
			*(*Tu8)(unsafe.Pointer(aArray + 10)) = uint8(1)
			*(*Tu8)(unsafe.Pointer(aArray + 11)) = uint8(1)
			*(*Tu8)(unsafe.Pointer(aArray + 12)) = uint8(1)
		default:
			return int32(1)
		}
	case int32('N'):
		switch int32(*(*int8)(unsafe.Pointer(zCat + 1))) {
		case int32('d'):
			*(*Tu8)(unsafe.Pointer(aArray + 13)) = uint8(1)
		case int32('l'):
			*(*Tu8)(unsafe.Pointer(aArray + 14)) = uint8(1)
		case int32('o'):
			*(*Tu8)(unsafe.Pointer(aArray + 15)) = uint8(1)
		case int32('*'):
			*(*Tu8)(unsafe.Pointer(aArray + 13)) = uint8(1)
			*(*Tu8)(unsafe.Pointer(aArray + 14)) = uint8(1)
			*(*Tu8)(unsafe.Pointer(aArray + 15)) = uint8(1)
		default:
			return int32(1)
		}
	case int32('P'):
		switch int32(*(*int8)(unsafe.Pointer(zCat + 1))) {
		case int32('c'):
			*(*Tu8)(unsafe.Pointer(aArray + 16)) = uint8(1)
		case int32('d'):
			*(*Tu8)(unsafe.Pointer(aArray + 17)) = uint8(1)
		case int32('e'):
			*(*Tu8)(unsafe.Pointer(aArray + 18)) = uint8(1)
		case int32('f'):
			*(*Tu8)(unsafe.Pointer(aArray + 19)) = uint8(1)
		case int32('i'):
			*(*Tu8)(unsafe.Pointer(aArray + 20)) = uint8(1)
		case int32('o'):
			*(*Tu8)(unsafe.Pointer(aArray + 21)) = uint8(1)
		case int32('s'):
			*(*Tu8)(unsafe.Pointer(aArray + 22)) = uint8(1)
		case int32('*'):
			*(*Tu8)(unsafe.Pointer(aArray + 16)) = uint8(1)
			*(*Tu8)(unsafe.Pointer(aArray + 17)) = uint8(1)
			*(*Tu8)(unsafe.Pointer(aArray + 18)) = uint8(1)
			*(*Tu8)(unsafe.Pointer(aArray + 19)) = uint8(1)
			*(*Tu8)(unsafe.Pointer(aArray + 20)) = uint8(1)
			*(*Tu8)(unsafe.Pointer(aArray + 21)) = uint8(1)
			*(*Tu8)(unsafe.Pointer(aArray + 22)) = uint8(1)
		default:
			return int32(1)
		}
	case int32('S'):
		switch int32(*(*int8)(unsafe.Pointer(zCat + 1))) {
		case int32('c'):
			*(*Tu8)(unsafe.Pointer(aArray + 23)) = uint8(1)
		case int32('k'):
			*(*Tu8)(unsafe.Pointer(aArray + 24)) = uint8(1)
		case int32('m'):
			*(*Tu8)(unsafe.Pointer(aArray + 25)) = uint8(1)
		case int32('o'):
			*(*Tu8)(unsafe.Pointer(aArray + 26)) = uint8(1)
		case int32('*'):
			*(*Tu8)(unsafe.Pointer(aArray + 23)) = uint8(1)
			*(*Tu8)(unsafe.Pointer(aArray + 24)) = uint8(1)
			*(*Tu8)(unsafe.Pointer(aArray + 25)) = uint8(1)
			*(*Tu8)(unsafe.Pointer(aArray + 26)) = uint8(1)
		default:
			return int32(1)
		}
	case int32('Z'):
		switch int32(*(*int8)(unsafe.Pointer(zCat + 1))) {
		case int32('l'):
			*(*Tu8)(unsafe.Pointer(aArray + 27)) = uint8(1)
		case int32('p'):
			*(*Tu8)(unsafe.Pointer(aArray + 28)) = uint8(1)
		case int32('s'):
			*(*Tu8)(unsafe.Pointer(aArray + 29)) = uint8(1)
		case int32('*'):
			*(*Tu8)(unsafe.Pointer(aArray + 27)) = uint8(1)
			*(*Tu8)(unsafe.Pointer(aArray + 28)) = uint8(1)
			*(*Tu8)(unsafe.Pointer(aArray + 29)) = uint8(1)
		default:
			return int32(1)
		}
	default:
		return int32(1)
	}
	return 0
}

const SQLITE_BIGENDIAN = 0

func _fts5WriteDlidxClear(tls *libc.TLS, p uintptr, pWriter uintptr, bFlush int32) {
	var i int32
	var pDlidx uintptr
	i = 0
	for {
		if !(i < (*TFts5SegWriter)(unsafe.Pointer(pWriter)).FnDlidx) {
			break
		}
		pDlidx = (*TFts5SegWriter)(unsafe.Pointer(pWriter)).FaDlidx + uintptr(i)*32
		if (*TFts5DlidxWriter)(unsafe.Pointer(pDlidx)).Fbuf.Fn == 0 {
			break
		}
		if bFlush != 0 {
			_fts5DataWrite(tls, p, int64((*TFts5SegWriter)(unsafe.Pointer(pWriter)).FiSegid)<<int32(37)+int64(68719476736)+int64(i)<<int32(31)+int64((*TFts5DlidxWriter)(unsafe.Pointer(pDlidx)).Fpgno), (*TFts5DlidxWriter)(unsafe.Pointer(pDlidx)).Fbuf.Fp, (*TFts5DlidxWriter)(unsafe.Pointer(pDlidx)).Fbuf.Fn)
		}
		_sqlite3Fts5BufferZero(tls, unsafe.Pointer(pDlidx+16))
		(*TFts5DlidxWriter)(unsafe.Pointer(pDlidx)).FbPrevValid = 0
		goto _1
	_1:
		;
		i = i + 1
	}
}

type TDWORD_PTR = uint64

type TLARGE_INTEGER = struct {
	Fu [0]struct {
		FLowPart  TDWORD
		FHighPart TLONG
	}
	FQuadPart  [0]TLONGLONG
	F__ccgo0_0 struct {
		FLowPart  TDWORD
		FHighPart TLONG
	}
}

type TOVERLAPPED = struct {
	FInternal     TULONG_PTR
	FInternalHigh TULONG_PTR
	F__ccgo2_16   struct {
		FPointer   [0]TPVOID
		F__ccgo0_0 struct {
			FOffset     TDWORD
			FOffsetHigh TDWORD
		}
	}
	FhEvent THANDLE
}

type TSIZE_T = uint64

type TULONG_PTR = uint64

type TwinFile = struct {
	FpMethod        uintptr
	FpVfs           uintptr
	Fh              THANDLE
	Flocktype       Tu8
	FsharedLockByte int16
	FctrlFlags      Tu8
	FlastErrno      TDWORD
	FpShm           uintptr
	FzPath          uintptr
	FszChunk        int32
	FnFetchOut      int32
	FhMap           THANDLE
	FpMapRegion     uintptr
	FmmapSize       Tsqlite3_int64
	FmmapSizeMax    Tsqlite3_int64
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

func Xsqlite3_value_pointer(tls *libc.TLS, pVal uintptr, zPType uintptr) (r uintptr) {
	var p uintptr
	p = pVal
	if int32((*TMem)(unsafe.Pointer(p)).Fflags)&int32(4031) == int32(2561) && zPType != 0 && int32((*TMem)(unsafe.Pointer(p)).FeSubtype) == 112 && libc.Xstrcmp(tls, *(*uintptr)(unsafe.Pointer(p)), zPType) == 0 {
		return (*TMem)(unsafe.Pointer(p)).Fz
	} else {
		return uintptr(0)
	}
	return r
}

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
		libc.Xmemset(tls, (*TMemPage)(unsafe.Pointer(pPage)).FaData, 0, uint64((*TBtShared)(unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FpBt)).FpageSize))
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

func _fts5AsciiCreate(tls *libc.TLS, pUnused uintptr, azArg uintptr, nArg int32, ppOut uintptr) (r int32) {
	var i, rc int32
	var p, zArg uintptr
	rc = SQLITE_OK
	p = uintptr(0)
	_ = pUnused
	if nArg%2 != 0 {
		rc = int32(SQLITE_ERROR)
	} else {
		p = Xsqlite3_malloc64(tls, uint64(128))
		if p == 0 {
			rc = int32(SQLITE_NOMEM)
		} else {
			*(*[128]byte)(unsafe.Pointer(p)) = [128]byte{}
			libc.Xmemcpy(tls, p, uintptr(unsafe.Pointer(&_aAsciiTokenChar)), uint64(128))
			i = 0
			for {
				if !(rc == SQLITE_OK && i < nArg) {
					break
				}
				zArg = *(*uintptr)(unsafe.Pointer(azArg + uintptr(i+1)*8))
				if 0 == Xsqlite3_stricmp(tls, *(*uintptr)(unsafe.Pointer(azArg + uintptr(i)*8)), __ccgo_ts+42975) {
					_fts5AsciiAddExceptions(tls, p, zArg, int32(1))
				} else {
					if 0 == Xsqlite3_stricmp(tls, *(*uintptr)(unsafe.Pointer(azArg + uintptr(i)*8)), __ccgo_ts+42986) {
						_fts5AsciiAddExceptions(tls, p, zArg, 0)
					} else {
						rc = int32(SQLITE_ERROR)
					}
				}
				goto _1
			_1:
				;
				i = i + 2
			}
			if rc != SQLITE_OK {
				_fts5AsciiDelete(tls, p)
				p = uintptr(0)
			}
		}
	}
	*(*uintptr)(unsafe.Pointer(ppOut)) = p
	return rc
}

func _fts5Bm25Function(tls *libc.TLS, pApi uintptr, pFts uintptr, pCtx uintptr, nVal int32, apVal uintptr) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var D, b, k1, score, w, v2 float64
	var aFreq, pData uintptr
	var i, rc int32
	var _ int32
	var _ int32
	var _ int32
	var _ int32
	var _ int32
	k1 = float64(1.2)
	b = float64(0.75)
	score = float64(0)
	*(*int32)(unsafe.Pointer(bp)) = 0
	D = float64(0)
	aFreq = uintptr(0)
	rc = _fts5Bm25GetData(tls, pApi, pFts, unsafe.Pointer(&pData))
	if rc == SQLITE_OK {
		aFreq = (*TFts5Bm25Data)(unsafe.Pointer(pData)).FaFreq
		libc.Xmemset(tls, aFreq, 0, uint64(8)*uint64((*TFts5Bm25Data)(unsafe.Pointer(pData)).FnPhrase))
		rc = (*(*func(*libc.TLS, uintptr, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*TFts5ExtensionApi)(unsafe.Pointer(pApi)).FxInstCount})))(tls, pFts, bp)
	}
	i = 0
	for {
		if !(rc == SQLITE_OK && i < *(*int32)(unsafe.Pointer(bp))) {
			break
		}
		rc = (*(*func(*libc.TLS, uintptr, int32, uintptr, uintptr, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*TFts5ExtensionApi)(unsafe.Pointer(pApi)).FxInst})))(tls, pFts, i, bp+4, bp+8, bp+12)
		if rc == SQLITE_OK {
			if nVal > *(*int32)(unsafe.Pointer(bp + 8)) {
				v2 = Xsqlite3_value_double(tls, *(*uintptr)(unsafe.Pointer(apVal + uintptr(*(*int32)(unsafe.Pointer(bp + 8)))*8)))
			} else {
				v2 = float64(1)
			}
			w = v2
			*(*float64)(unsafe.Pointer(aFreq + uintptr(*(*int32)(unsafe.Pointer(bp + 4)))*8)) += w
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	if rc == SQLITE_OK {
		rc = (*(*func(*libc.TLS, uintptr, int32, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*TFts5ExtensionApi)(unsafe.Pointer(pApi)).FxColumnSize})))(tls, pFts, -int32(1), bp+16)
		D = float64(*(*int32)(unsafe.Pointer(bp + 16)))
	}
	if rc == SQLITE_OK {
		i = 0
		for {
			if !(i < (*TFts5Bm25Data)(unsafe.Pointer(pData)).FnPhrase) {
				break
			}
			score = score + float64(*(*float64)(unsafe.Pointer((*TFts5Bm25Data)(unsafe.Pointer(pData)).FaIDF + uintptr(i)*8))*(float64(*(*float64)(unsafe.Pointer(aFreq + uintptr(i)*8))*(k1+libc.Float64FromFloat64(1)))/(*(*float64)(unsafe.Pointer(aFreq + uintptr(i)*8))+float64(k1*(libc.Float64FromInt32(1)-b+float64(b*D)/(*TFts5Bm25Data)(unsafe.Pointer(pData)).Favgdl)))))
			goto _3
		_3:
			;
			i = i + 1
		}
		Xsqlite3_result_double(tls, pCtx, float64(-libc.Float64FromFloat64(1)*score))
	} else {
		Xsqlite3_result_error_code(tls, pCtx, rc)
	}
}

func _fts5Bm25GetData(tls *libc.TLS, pApi uintptr, pFts uintptr, ppData unsafe.Pointer) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var i, nPhrase, rc int32
	var idf float64
	var nByte Tsqlite3_int64
	var p uintptr
	var _ Tsqlite3_int64
	var _ Tsqlite3_int64
	var _ Tsqlite3_int64
	rc = SQLITE_OK
	p = (*(*func(*libc.TLS, uintptr, int32) uintptr)(unsafe.Pointer(&struct{ uintptr }{(*TFts5ExtensionApi)(unsafe.Pointer(pApi)).FxGetAuxdata})))(tls, pFts, 0)
	if p == 0 {
		*(*Tsqlite3_int64)(unsafe.Pointer(bp)) = 0
		*(*Tsqlite3_int64)(unsafe.Pointer(bp + 8)) = 0
		nPhrase = (*(*func(*libc.TLS, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*TFts5ExtensionApi)(unsafe.Pointer(pApi)).FxPhraseCount})))(tls, pFts)
		nByte = int64(uint64(32) + uint64(nPhrase*2)*8)
		p = Xsqlite3_malloc64(tls, uint64(nByte))
		if p == 0 {
			rc = int32(SQLITE_NOMEM)
		} else {
			libc.Xmemset(tls, p, 0, uint64(nByte))
			(*TFts5Bm25Data)(unsafe.Pointer(p)).FnPhrase = nPhrase
			(*TFts5Bm25Data)(unsafe.Pointer(p)).FaIDF = p + 1*32
			(*TFts5Bm25Data)(unsafe.Pointer(p)).FaFreq = (*TFts5Bm25Data)(unsafe.Pointer(p)).FaIDF + uintptr(nPhrase)*8
		}
		if rc == SQLITE_OK {
			rc = (*(*func(*libc.TLS, uintptr, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*TFts5ExtensionApi)(unsafe.Pointer(pApi)).FxRowCount})))(tls, pFts, bp)
		}
		if rc == SQLITE_OK {
			rc = (*(*func(*libc.TLS, uintptr, int32, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*TFts5ExtensionApi)(unsafe.Pointer(pApi)).FxColumnTotalSize})))(tls, pFts, -int32(1), bp+8)
		}
		if rc == SQLITE_OK {
			(*TFts5Bm25Data)(unsafe.Pointer(p)).Favgdl = float64(*(*Tsqlite3_int64)(unsafe.Pointer(bp + 8))) / float64(*(*Tsqlite3_int64)(unsafe.Pointer(bp)))
		}
		i = 0
		for {
			if !(rc == SQLITE_OK && i < nPhrase) {
				break
			}
			*(*Tsqlite3_int64)(unsafe.Pointer(bp + 16)) = 0
			rc = (*(*func(*libc.TLS, uintptr, int32, uintptr, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*TFts5ExtensionApi)(unsafe.Pointer(pApi)).FxQueryPhrase})))(tls, pFts, i, bp+16, __ccgo_fp(_fts5CountCb))
			if rc == SQLITE_OK {
				idf = libc.Xlog(tls, (float64(*(*Tsqlite3_int64)(unsafe.Pointer(bp))-*(*Tsqlite3_int64)(unsafe.Pointer(bp + 16)))+float64(0.5))/(float64(*(*Tsqlite3_int64)(unsafe.Pointer(bp + 16)))+float64(0.5)))
				if idf <= float64(0) {
					idf = float64(1e-06)
				}
				*(*float64)(unsafe.Pointer((*TFts5Bm25Data)(unsafe.Pointer(p)).FaIDF + uintptr(i)*8)) = idf
			}
			goto _1
		_1:
			;
			i = i + 1
		}
		if rc != SQLITE_OK {
			Xsqlite3_free(tls, p)
		} else {
			rc = (*(*func(*libc.TLS, uintptr, uintptr, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*TFts5ExtensionApi)(unsafe.Pointer(pApi)).FxSetAuxdata})))(tls, pFts, p, __ccgo_fp(callbackXsqlite3_free()))
		}
		if rc != SQLITE_OK {
			p = uintptr(0)
		}
	}
	*(*uintptr)(ppData) = p
	return rc
}

func _fts5CreateAux(tls *libc.TLS, pApi uintptr, zName uintptr, pUserData uintptr, __ccgo_fp_xFunc Tfts5_extension_function, __ccgo_fp_xDestroy uintptr) (r int32) {
	var nByte, nName Tsqlite3_int64
	var pAux, pGlobal uintptr
	var rc int32
	pGlobal = pApi
	rc = Xsqlite3_overload_function(tls, (*TFts5Global)(unsafe.Pointer(pGlobal)).Fdb, zName, -int32(1))
	if rc == SQLITE_OK {
		nName = int64(libc.Xstrlen(tls, zName) + 1)
		nByte = int64(uint64(48) + uint64(nName))
		pAux = Xsqlite3_malloc64(tls, uint64(nByte))
		if pAux != 0 {
			libc.Xmemset(tls, pAux, 0, uint64(nByte))
			(*TFts5Auxiliary)(unsafe.Pointer(pAux)).FzFunc = pAux + 1*48
			libc.Xmemcpy(tls, (*TFts5Auxiliary)(unsafe.Pointer(pAux)).FzFunc, zName, uint64(nName))
			(*TFts5Auxiliary)(unsafe.Pointer(pAux)).FpGlobal = pGlobal
			(*TFts5Auxiliary)(unsafe.Pointer(pAux)).FpUserData = pUserData
			(*TFts5Auxiliary)(unsafe.Pointer(pAux)).FxFunc = __ccgo_fp_xFunc
			(*TFts5Auxiliary)(unsafe.Pointer(pAux)).FxDestroy = __ccgo_fp_xDestroy
			(*TFts5Auxiliary)(unsafe.Pointer(pAux)).FpNext = (*TFts5Global)(unsafe.Pointer(pGlobal)).FpAux
			(*TFts5Global)(unsafe.Pointer(pGlobal)).FpAux = pAux
		} else {
			rc = int32(SQLITE_NOMEM)
		}
	}
	return rc
}

func _fts5DataDelete(tls *libc.TLS, p uintptr, iFirst Ti64, iLast Ti64) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var pConfig, zSql uintptr
	if (*TFts5Index)(unsafe.Pointer(p)).Frc != SQLITE_OK {
		return
	}
	if (*TFts5Index)(unsafe.Pointer(p)).FpDeleter == 0 {
		pConfig = (*TFts5Index)(unsafe.Pointer(p)).FpConfig
		zSql = Xsqlite3_mprintf(tls, __ccgo_ts+40140, libc.VaList(bp+8, (*TFts5Config)(unsafe.Pointer(pConfig)).FzDb, (*TFts5Config)(unsafe.Pointer(pConfig)).FzName))
		if _fts5IndexPrepareStmt(tls, p, unsafe.Pointer(p+88), zSql) != 0 {
			return
		}
	}
	Xsqlite3_bind_int64(tls, (*TFts5Index)(unsafe.Pointer(p)).FpDeleter, int32(1), iFirst)
	Xsqlite3_bind_int64(tls, (*TFts5Index)(unsafe.Pointer(p)).FpDeleter, int32(2), iLast)
	Xsqlite3_step(tls, (*TFts5Index)(unsafe.Pointer(p)).FpDeleter)
	(*TFts5Index)(unsafe.Pointer(p)).Frc = Xsqlite3_reset(tls, (*TFts5Index)(unsafe.Pointer(p)).FpDeleter)
}

func _fts5DataRemoveSegment(tls *libc.TLS, p uintptr, pSeg uintptr) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var iFirst, iLast, iTomb1, iTomb2 Ti64
	var iSegid int32
	var pConfig uintptr
	iSegid = (*TFts5StructureSegment)(unsafe.Pointer(pSeg)).FiSegid
	iFirst = int64(iSegid)<<int32(37) + int64(0) + int64(0) + int64(0)
	iLast = int64(iSegid+int32(1))<<int32(37) + int64(0) + int64(0) + int64(0) - 1
	_fts5DataDelete(tls, p, iFirst, iLast)
	if (*TFts5StructureSegment)(unsafe.Pointer(pSeg)).FnPgTombstone != 0 {
		iTomb1 = int64(iSegid+int32(65536))<<int32(37) + int64(0) + int64(0) + int64(0)
		iTomb2 = int64(iSegid+int32(65536))<<int32(37) + int64(0) + int64(0) + int64((*TFts5StructureSegment)(unsafe.Pointer(pSeg)).FnPgTombstone-int32(1))
		_fts5DataDelete(tls, p, iTomb1, iTomb2)
	}
	if (*TFts5Index)(unsafe.Pointer(p)).FpIdxDeleter == 0 {
		pConfig = (*TFts5Index)(unsafe.Pointer(p)).FpConfig
		_fts5IndexPrepareStmt(tls, p, unsafe.Pointer(p+104), Xsqlite3_mprintf(tls, __ccgo_ts+40189, libc.VaList(bp+8, (*TFts5Config)(unsafe.Pointer(pConfig)).FzDb, (*TFts5Config)(unsafe.Pointer(pConfig)).FzName)))
	}
	if (*TFts5Index)(unsafe.Pointer(p)).Frc == SQLITE_OK {
		Xsqlite3_bind_int(tls, (*TFts5Index)(unsafe.Pointer(p)).FpIdxDeleter, int32(1), iSegid)
		Xsqlite3_step(tls, (*TFts5Index)(unsafe.Pointer(p)).FpIdxDeleter)
		(*TFts5Index)(unsafe.Pointer(p)).Frc = Xsqlite3_reset(tls, (*TFts5Index)(unsafe.Pointer(p)).FpIdxDeleter)
	}
}

func _fts5DataWrite(tls *libc.TLS, p uintptr, iRowid Ti64, pData uintptr, nData int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var pConfig uintptr
	if (*TFts5Index)(unsafe.Pointer(p)).Frc != SQLITE_OK {
		return
	}
	if (*TFts5Index)(unsafe.Pointer(p)).FpWriter == 0 {
		pConfig = (*TFts5Index)(unsafe.Pointer(p)).FpConfig
		_fts5IndexPrepareStmt(tls, p, unsafe.Pointer(p+80), Xsqlite3_mprintf(tls, __ccgo_ts+40089, libc.VaList(bp+8, (*TFts5Config)(unsafe.Pointer(pConfig)).FzDb, (*TFts5Config)(unsafe.Pointer(pConfig)).FzName)))
		if (*TFts5Index)(unsafe.Pointer(p)).Frc != 0 {
			return
		}
	}
	Xsqlite3_bind_int64(tls, (*TFts5Index)(unsafe.Pointer(p)).FpWriter, int32(1), iRowid)
	Xsqlite3_bind_blob(tls, (*TFts5Index)(unsafe.Pointer(p)).FpWriter, int32(2), pData, nData, uintptr(0))
	Xsqlite3_step(tls, (*TFts5Index)(unsafe.Pointer(p)).FpWriter)
	(*TFts5Index)(unsafe.Pointer(p)).Frc = Xsqlite3_reset(tls, (*TFts5Index)(unsafe.Pointer(p)).FpWriter)
	Xsqlite3_bind_null(tls, (*TFts5Index)(unsafe.Pointer(p)).FpWriter, int32(2))
}

func _fts5ExprPopulatePoslistsCb(tls *libc.TLS, pCtx uintptr, tflags int32, pToken uintptr, nToken int32, iUnused1 int32, iUnused2 int32) (r int32) {
	var i, iCol, iTokOff, nQuery, rc int32
	var iRowid Ti64
	var p, pExpr, pT uintptr
	p = pCtx
	pExpr = (*TFts5ExprCtx)(unsafe.Pointer(p)).FpExpr
	nQuery = nToken
	iRowid = (*TFts5ExprNode)(unsafe.Pointer((*TFts5Expr)(unsafe.Pointer(pExpr)).FpRoot)).FiRowid
	_ = iUnused1
	_ = iUnused2
	if nQuery > 32768 {
		nQuery = int32(FTS5_MAX_TOKEN_SIZE)
	}
	if (*TFts5Config)(unsafe.Pointer((*TFts5Expr)(unsafe.Pointer(pExpr)).FpConfig)).FbTokendata != 0 {
		nQuery = _fts5QueryTerm(tls, pToken, nQuery)
	}
	if tflags&1 == 0 {
		(*TFts5ExprCtx)(unsafe.Pointer(p)).FiOff = (*TFts5ExprCtx)(unsafe.Pointer(p)).FiOff + 1
	}
	i = 0
	for {
		if !(i < (*TFts5Expr)(unsafe.Pointer(pExpr)).FnPhrase) {
			break
		}
		if (*(*TFts5PoslistPopulator)(unsafe.Pointer((*TFts5ExprCtx)(unsafe.Pointer(p)).FaPopulator + uintptr(i)*16))).FbOk == 0 {
			goto _1
		}
		pT = *(*uintptr)(unsafe.Pointer((*TFts5Expr)(unsafe.Pointer(pExpr)).FapExprPhrase + uintptr(i)*8)) + 32
		for {
			if !(pT != 0) {
				break
			}
			if ((*TFts5ExprTerm)(unsafe.Pointer(pT)).FnQueryTerm == nQuery || (*TFts5ExprTerm)(unsafe.Pointer(pT)).FnQueryTerm < nQuery && (*TFts5ExprTerm)(unsafe.Pointer(pT)).FbPrefix != 0) && libc.Xmemcmp(tls, (*TFts5ExprTerm)(unsafe.Pointer(pT)).FpTerm, pToken, uint64((*TFts5ExprTerm)(unsafe.Pointer(pT)).FnQueryTerm)) == 0 {
				rc = _sqlite3Fts5PoslistWriterAppend(tls, unsafe.Pointer(*(*uintptr)(unsafe.Pointer((*TFts5Expr)(unsafe.Pointer(pExpr)).FapExprPhrase + uintptr(i)*8))+8), unsafe.Pointer((*TFts5ExprCtx)(unsafe.Pointer(p)).FaPopulator+uintptr(i)*16), (*TFts5ExprCtx)(unsafe.Pointer(p)).FiOff)
				if rc == SQLITE_OK && ((*TFts5Config)(unsafe.Pointer((*TFts5Expr)(unsafe.Pointer(pExpr)).FpConfig)).FbTokendata != 0 || (*TFts5ExprTerm)(unsafe.Pointer(pT)).FbPrefix != 0) {
					iCol = int32((*TFts5ExprCtx)(unsafe.Pointer(p)).FiOff >> 32)
					iTokOff = int32((*TFts5ExprCtx)(unsafe.Pointer(p)).FiOff & 2147483647)
					rc = _sqlite3Fts5IndexIterWriteTokendata(tls, (*TFts5ExprTerm)(unsafe.Pointer(pT)).FpIter, pToken, nToken, iRowid, iCol, iTokOff)
				}
				if rc != 0 {
					return rc
				}
				break
			}
			goto _2
		_2:
			;
			pT = (*TFts5ExprTerm)(unsafe.Pointer(pT)).FpSynonym
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	return SQLITE_OK
}

func _fts5GetLocaleFunction(tls *libc.TLS, pApi uintptr, pFts uintptr, pCtx uintptr, nVal int32, apVal uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var eType, iCol, rc int32
	var z, z1 uintptr
	var _ int32
	var _ uintptr
	iCol = 0
	eType = 0
	rc = SQLITE_OK
	*(*uintptr)(unsafe.Pointer(bp)) = uintptr(0)
	*(*int32)(unsafe.Pointer(bp + 8)) = 0
	if nVal != 1 {
		z = __ccgo_ts + 38395
		Xsqlite3_result_error(tls, pCtx, z, -int32(1))
		return
	}
	eType = Xsqlite3_value_numeric_type(tls, *(*uintptr)(unsafe.Pointer(apVal)))
	if eType != 1 {
		z1 = __ccgo_ts + 38451
		Xsqlite3_result_error(tls, pCtx, z1, -int32(1))
		return
	}
	iCol = _fts5ValueClampedInt(tls, *(*uintptr)(unsafe.Pointer(apVal)))
	if iCol < 0 || iCol >= (*(*func(*libc.TLS, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*TFts5ExtensionApi)(unsafe.Pointer(pApi)).FxColumnCount})))(tls, pFts) {
		Xsqlite3_result_error_code(tls, pCtx, int32(SQLITE_RANGE))
		return
	}
	rc = (*(*func(*libc.TLS, uintptr, int32, uintptr, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*TFts5ExtensionApi)(unsafe.Pointer(pApi)).FxColumnLocale})))(tls, pFts, iCol, bp, bp+8)
	if rc != SQLITE_OK {
		Xsqlite3_result_error_code(tls, pCtx, rc)
		return
	}
	Xsqlite3_result_text(tls, pCtx, *(*uintptr)(unsafe.Pointer(bp)), *(*int32)(unsafe.Pointer(bp + 8)), uintptr(18446744073709551615))
}

func _fts5HighlightAppend(tls *libc.TLS, pRc unsafe.Pointer, p unsafe.Pointer, z uintptr, n int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	if *(*int32)(pRc) == SQLITE_OK && z != 0 {
		if n < 0 {
			n = int32(libc.Xstrlen(tls, z))
		}
		*(*uintptr)(unsafe.Add(p, 96)) = Xsqlite3_mprintf(tls, __ccgo_ts+38290, libc.VaList(bp+8, *(*uintptr)(unsafe.Add(p, 96)), n, z))
		if *(*uintptr)(unsafe.Add(p, 96)) == 0 {
			*(*int32)(pRc) = int32(SQLITE_NOMEM)
		}
	}
}

func _fts5HighlightFunction(tls *libc.TLS, pApi uintptr, pFts uintptr, pCtx uintptr, nVal int32, apVal uintptr) {
	bp := tls.Alloc(128)
	defer tls.Free(128)
	var iCol, rc int32
	var zErr uintptr
	var _ THighlightContext
	var _ int32
	var _ uintptr
	if nVal != 3 {
		zErr = __ccgo_ts + 38297
		Xsqlite3_result_error(tls, pCtx, zErr, -int32(1))
		return
	}
	iCol = _fts5ValueClampedInt(tls, *(*uintptr)(unsafe.Pointer(apVal)))
	*(*[104]byte)(unsafe.Pointer(bp)) = [104]byte{}
	(*(*THighlightContext)(unsafe.Pointer(bp))).FzOpen = Xsqlite3_value_text(tls, *(*uintptr)(unsafe.Pointer(apVal + 1*8)))
	(*(*THighlightContext)(unsafe.Pointer(bp))).FzClose = Xsqlite3_value_text(tls, *(*uintptr)(unsafe.Pointer(apVal + 2*8)))
	(*(*THighlightContext)(unsafe.Pointer(bp))).FiRangeEnd = -int32(1)
	rc = (*(*func(*libc.TLS, uintptr, int32, uintptr, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*TFts5ExtensionApi)(unsafe.Pointer(pApi)).FxColumnText})))(tls, pFts, iCol, bp+24, bp+32)
	if rc == 25 {
		Xsqlite3_result_text(tls, pCtx, __ccgo_ts+1730, -int32(1), uintptr(0))
		rc = SQLITE_OK
	} else {
		if (*(*THighlightContext)(unsafe.Pointer(bp))).FzIn != 0 {
			*(*uintptr)(unsafe.Pointer(bp + 104)) = uintptr(0)
			*(*int32)(unsafe.Pointer(bp + 112)) = 0
			if rc == SQLITE_OK {
				rc = _fts5CInstIterInit(tls, pApi, pFts, iCol, bp+40)
			}
			if rc == SQLITE_OK {
				rc = (*(*func(*libc.TLS, uintptr, int32, uintptr, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*TFts5ExtensionApi)(unsafe.Pointer(pApi)).FxColumnLocale})))(tls, pFts, iCol, bp+104, bp+112)
			}
			if rc == SQLITE_OK {
				rc = (*(*func(*libc.TLS, uintptr, uintptr, int32, uintptr, int32, uintptr, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*TFts5ExtensionApi)(unsafe.Pointer(pApi)).FxTokenize_v2})))(tls, pFts, (*(*THighlightContext)(unsafe.Pointer(bp))).FzIn, (*(*THighlightContext)(unsafe.Pointer(bp))).FnIn, *(*uintptr)(unsafe.Pointer(bp + 104)), *(*int32)(unsafe.Pointer(bp + 112)), bp, __ccgo_fp(_fts5HighlightCb))
			}
			if (*(*THighlightContext)(unsafe.Pointer(bp))).FbOpen != 0 {
				_fts5HighlightAppend(tls, unsafe.Pointer(&rc), unsafe.Pointer(bp), (*(*THighlightContext)(unsafe.Pointer(bp))).FzClose, -int32(1))
			}
			_fts5HighlightAppend(tls, unsafe.Pointer(&rc), unsafe.Pointer(bp), (*(*THighlightContext)(unsafe.Pointer(bp))).FzIn+uintptr((*(*THighlightContext)(unsafe.Pointer(bp))).FiOff), (*(*THighlightContext)(unsafe.Pointer(bp))).FnIn-(*(*THighlightContext)(unsafe.Pointer(bp))).FiOff)
			if rc == SQLITE_OK {
				Xsqlite3_result_text(tls, pCtx, (*(*THighlightContext)(unsafe.Pointer(bp))).FzOut, -int32(1), uintptr(18446744073709551615))
			}
			Xsqlite3_free(tls, (*(*THighlightContext)(unsafe.Pointer(bp))).FzOut)
		}
	}
	if rc != SQLITE_OK {
		Xsqlite3_result_error_code(tls, pCtx, rc)
	}
}

func _fts5Init(tls *libc.TLS, db uintptr) (r int32) {
	var p, pGlobal uintptr
	var rc int32
	pGlobal = uintptr(0)
	pGlobal = Xsqlite3_malloc64(tls, uint64(112))
	if pGlobal == 0 {
		rc = int32(SQLITE_NOMEM)
	} else {
		p = pGlobal
		*(*[112]byte)(unsafe.Pointer(pGlobal)) = [112]byte{}
		(*TFts5Global)(unsafe.Pointer(pGlobal)).Fdb = db
		(*TFts5Global)(unsafe.Pointer(pGlobal)).Fapi.FiVersion = int32(3)
		(*TFts5Global)(unsafe.Pointer(pGlobal)).Fapi.FxCreateFunction = __ccgo_fp(_fts5CreateAux)
		(*TFts5Global)(unsafe.Pointer(pGlobal)).Fapi.FxCreateTokenizer = __ccgo_fp(_fts5CreateTokenizer)
		(*TFts5Global)(unsafe.Pointer(pGlobal)).Fapi.FxFindTokenizer = __ccgo_fp(_fts5FindTokenizer)
		(*TFts5Global)(unsafe.Pointer(pGlobal)).Fapi.FxCreateTokenizer_v2 = __ccgo_fp(_fts5CreateTokenizer_v2)
		(*TFts5Global)(unsafe.Pointer(pGlobal)).Fapi.FxFindTokenizer_v2 = __ccgo_fp(_fts5FindTokenizer_v2)
		Xsqlite3_randomness(tls, int32(16), pGlobal+96)
		*(*Tu32)(unsafe.Pointer(pGlobal + 96)) ^= uint32(0xF924976D)
		*(*Tu32)(unsafe.Pointer(pGlobal + 96 + 1*4)) ^= uint32(0x16596E13)
		*(*Tu32)(unsafe.Pointer(pGlobal + 96 + 2*4)) ^= uint32(0x7C80BEAA)
		*(*Tu32)(unsafe.Pointer(pGlobal + 96 + 3*4)) ^= uint32(0x9B03A67F)
		rc = Xsqlite3_create_module_v2(tls, db, __ccgo_ts+41857, uintptr(unsafe.Pointer(&_fts5Mod)), p, __ccgo_fp(_fts5ModuleDestroy))
		if rc == SQLITE_OK {
			rc = _sqlite3Fts5IndexInit(tls, db)
		}
		if rc == SQLITE_OK {
			rc = _sqlite3Fts5ExprInit(tls, pGlobal, db)
		}
		if rc == SQLITE_OK {
			rc = _sqlite3Fts5AuxInit(tls, pGlobal)
		}
		if rc == SQLITE_OK {
			rc = _sqlite3Fts5TokenizerInit(tls, pGlobal)
		}
		if rc == SQLITE_OK {
			rc = _sqlite3Fts5VocabInit(tls, pGlobal, db)
		}
		if rc == SQLITE_OK {
			rc = Xsqlite3_create_function(tls, db, __ccgo_ts+41857, int32(1), int32(SQLITE_UTF8), p, __ccgo_fp(_fts5Fts5Func), uintptr(0), uintptr(0))
		}
		if rc == SQLITE_OK {
			rc = Xsqlite3_create_function(tls, db, __ccgo_ts+41862, 0, int32(2099201), p, __ccgo_fp(_fts5SourceIdFunc), uintptr(0), uintptr(0))
		}
		if rc == SQLITE_OK {
			rc = Xsqlite3_create_function(tls, db, __ccgo_ts+41877, int32(2), int32(19922945), p, __ccgo_fp(_fts5LocaleFunc), uintptr(0), uintptr(0))
		}
		if rc == SQLITE_OK {
			rc = Xsqlite3_create_function(tls, db, __ccgo_ts+41889, int32(1), int32(18874369), p, __ccgo_fp(_fts5InsttokenFunc), uintptr(0), uintptr(0))
		}
	}
	return rc
}

func _fts5LocaleFunc(tls *libc.TLS, pCtx uintptr, nArg int32, apArg uintptr) {
	var nBlob, nLocale, nText Ti64
	var p, pBlob, pCsr, zLocale, zText, v1 uintptr
	zLocale = uintptr(0)
	nLocale = 0
	zText = uintptr(0)
	nText = 0
	_ = nArg
	zLocale = Xsqlite3_value_text(tls, *(*uintptr)(unsafe.Pointer(apArg)))
	nLocale = int64(Xsqlite3_value_bytes(tls, *(*uintptr)(unsafe.Pointer(apArg))))
	zText = Xsqlite3_value_text(tls, *(*uintptr)(unsafe.Pointer(apArg + 1*8)))
	nText = int64(Xsqlite3_value_bytes(tls, *(*uintptr)(unsafe.Pointer(apArg + 1*8))))
	if zLocale == 0 || int32(*(*int8)(unsafe.Pointer(zLocale))) == 0 {
		Xsqlite3_result_text(tls, pCtx, zText, int32(nText), uintptr(18446744073709551615))
	} else {
		p = Xsqlite3_user_data(tls, pCtx)
		pBlob = uintptr(0)
		pCsr = uintptr(0)
		nBlob = 0
		nBlob = int64(16) + nLocale + 1 + nText
		pBlob = Xsqlite3_malloc64(tls, uint64(nBlob))
		if pBlob == 0 {
			Xsqlite3_result_error_nomem(tls, pCtx)
			return
		}
		pCsr = pBlob
		libc.Xmemcpy(tls, pCsr, p+96, uint64(16))
		pCsr = pCsr + uintptr(16)
		libc.Xmemcpy(tls, pCsr, zLocale, uint64(nLocale))
		pCsr = pCsr + uintptr(nLocale)
		v1 = pCsr
		pCsr = pCsr + 1
		*(*Tu8)(unsafe.Pointer(v1)) = uint8(0x00)
		if zText != 0 {
			libc.Xmemcpy(tls, pCsr, zText, uint64(nText))
		}
		Xsqlite3_result_blob(tls, pCtx, pBlob, int32(nBlob), __ccgo_fp(callbackXsqlite3_free()))
	}
}

func _fts5NewTokenizerModule(tls *libc.TLS, pGlobal uintptr, zName uintptr, pUserData uintptr, __ccgo_fp_xDestroy uintptr, ppNew unsafe.Pointer) (r int32) {
	var nByte, nName Tsqlite3_int64
	var pNew, v1 uintptr
	var rc int32
	rc = SQLITE_OK
	nName = int64(libc.Xstrlen(tls, zName) + 1)
	nByte = int64(uint64(96) + uint64(nName))
	v1 = _sqlite3Fts5MallocZero(tls, unsafe.Pointer(&rc), nByte)
	pNew = v1
	*(*uintptr)(ppNew) = v1
	if pNew != 0 {
		(*TFts5TokenizerModule)(unsafe.Pointer(pNew)).FzName = pNew + 1*96
		libc.Xmemcpy(tls, (*TFts5TokenizerModule)(unsafe.Pointer(pNew)).FzName, zName, uint64(nName))
		(*TFts5TokenizerModule)(unsafe.Pointer(pNew)).FpUserData = pUserData
		(*TFts5TokenizerModule)(unsafe.Pointer(pNew)).FxDestroy = __ccgo_fp_xDestroy
		(*TFts5TokenizerModule)(unsafe.Pointer(pNew)).FpNext = (*TFts5Global)(unsafe.Pointer(pGlobal)).FpTok
		(*TFts5Global)(unsafe.Pointer(pGlobal)).FpTok = pNew
		if (*TFts5TokenizerModule)(unsafe.Pointer(pNew)).FpNext == 0 {
			(*TFts5Global)(unsafe.Pointer(pGlobal)).FpDfltTok = pNew
		}
	}
	return rc
}

func _fts5PorterCb(tls *libc.TLS, pCtx uintptr, tflags int32, pToken uintptr, nToken int32, iStart int32, iEnd int32) (r int32) {
	var aBuf, p uintptr
	var c int8
	var nBuf, v1 int32
	p = pCtx
	if nToken > 64 || nToken < 3 {
		goto pass_through
	}
	aBuf = (*TPorterContext)(unsafe.Pointer(p)).FaBuf
	nBuf = nToken
	libc.Xmemcpy(tls, aBuf, pToken, uint64(nBuf))
	_fts5PorterStep1A(tls, aBuf, unsafe.Pointer(&nBuf))
	if _fts5PorterStep1B(tls, aBuf, unsafe.Pointer(&nBuf)) != 0 {
		if _fts5PorterStep1B2(tls, aBuf, unsafe.Pointer(&nBuf)) == 0 {
			c = *(*int8)(unsafe.Pointer(aBuf + uintptr(nBuf-1)))
			if _fts5PorterIsVowel(tls, c, 0) == 0 && int32(c) != 108 && int32(c) != 115 && int32(c) != 122 && int32(c) == int32(*(*int8)(unsafe.Pointer(aBuf + uintptr(nBuf-2)))) {
				nBuf = nBuf - 1
			} else {
				if _fts5Porter_MEq1(tls, aBuf, nBuf) != 0 && _fts5Porter_Ostar(tls, aBuf, nBuf) != 0 {
					v1 = nBuf
					nBuf = nBuf + 1
					*(*int8)(unsafe.Pointer(aBuf + uintptr(v1))) = int8('e')
				}
			}
		}
	}
	if int32(*(*int8)(unsafe.Pointer(aBuf + uintptr(nBuf-1)))) == 121 && _fts5Porter_Vowel(tls, aBuf, nBuf-1) != 0 {
		*(*int8)(unsafe.Pointer(aBuf + uintptr(nBuf-1))) = int8('i')
	}
	_fts5PorterStep2(tls, aBuf, unsafe.Pointer(&nBuf))
	_fts5PorterStep3(tls, aBuf, unsafe.Pointer(&nBuf))
	_fts5PorterStep4(tls, aBuf, unsafe.Pointer(&nBuf))
	if int32(*(*int8)(unsafe.Pointer(aBuf + uintptr(nBuf-1)))) == 101 {
		if _fts5Porter_MGt1(tls, aBuf, nBuf-1) != 0 || _fts5Porter_MEq1(tls, aBuf, nBuf-1) != 0 && !(_fts5Porter_Ostar(tls, aBuf, nBuf-1) != 0) {
			nBuf = nBuf - 1
		}
	}
	if nBuf > 1 && int32(*(*int8)(unsafe.Pointer(aBuf + uintptr(nBuf-1)))) == 108 && int32(*(*int8)(unsafe.Pointer(aBuf + uintptr(nBuf-2)))) == 108 && _fts5Porter_MGt1(tls, aBuf, nBuf-1) != 0 {
		nBuf = nBuf - 1
	}
	return (*(*func(*libc.TLS, uintptr, int32, uintptr, int32, int32, int32) int32)(unsafe.Pointer(&struct{ uintptr }{(*TPorterContext)(unsafe.Pointer(p)).FxToken})))(tls, (*TPorterContext)(unsafe.Pointer(p)).FpCtx, tflags, aBuf, nBuf, iStart, iEnd)
	goto pass_through
pass_through:
	;
	return (*(*func(*libc.TLS, uintptr, int32, uintptr, int32, int32, int32) int32)(unsafe.Pointer(&struct{ uintptr }{(*TPorterContext)(unsafe.Pointer(p)).FxToken})))(tls, (*TPorterContext)(unsafe.Pointer(p)).FpCtx, tflags, pToken, nToken, iStart, iEnd)
	return r
}

func _fts5PorterCreate(tls *libc.TLS, pCtx uintptr, azArg uintptr, nArg int32, ppOut uintptr) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var az2, pApi, pRet, zBase, v2 uintptr
	var nArg2, rc, v1 int32
	var _ uintptr
	var _ uintptr
	pApi = pCtx
	rc = SQLITE_OK
	*(*uintptr)(unsafe.Pointer(bp)) = uintptr(0)
	zBase = __ccgo_ts + 43035
	*(*uintptr)(unsafe.Pointer(bp + 8)) = uintptr(0)
	for nArg > 0 {
		if Xsqlite3_stricmp(tls, *(*uintptr)(unsafe.Pointer(azArg)), __ccgo_ts+43045) == 0 {
			nArg = nArg - 1
			azArg += 8
		} else {
			zBase = *(*uintptr)(unsafe.Pointer(azArg))
			break
		}
	}
	pRet = Xsqlite3_malloc64(tls, uint64(168))
	if pRet != 0 {
		*(*[168]byte)(unsafe.Pointer(pRet)) = [168]byte{}
		rc = (*(*func(*libc.TLS, uintptr, uintptr, uintptr, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tfts5_api)(unsafe.Pointer(pApi)).FxFindTokenizer_v2})))(tls, pApi, zBase, bp, bp+8)
	} else {
		rc = int32(SQLITE_NOMEM)
	}
	if rc == SQLITE_OK {
		if nArg > 0 {
			v1 = nArg - 1
		} else {
			v1 = 0
		}
		nArg2 = v1
		if nArg2 != 0 {
			v2 = azArg + 1*8
		} else {
			v2 = uintptr(0)
		}
		az2 = v2
		libc.Xmemcpy(tls, pRet, *(*uintptr)(unsafe.Pointer(bp + 8)), uint64(32))
		rc = (*(*func(*libc.TLS, uintptr, uintptr, int32, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*TPorterTokenizer)(unsafe.Pointer(pRet)).Ftokenizer_v2.FxCreate})))(tls, *(*uintptr)(unsafe.Pointer(bp)), az2, nArg2, pRet+32)
	}
	if rc != SQLITE_OK {
		_fts5PorterDelete(tls, pRet)
		pRet = uintptr(0)
	}
	*(*uintptr)(unsafe.Pointer(ppOut)) = pRet
	return rc
}

func _fts5PorterStep1B(tls *libc.TLS, aBuf uintptr, pnBuf unsafe.Pointer) (r int32) {
	var nBuf, ret int32
	ret = 0
	nBuf = *(*int32)(pnBuf)
	switch int32(*(*int8)(unsafe.Pointer(aBuf + uintptr(nBuf-2)))) {
	case int32('e'):
		if nBuf > 3 && 0 == libc.Xmemcmp(tls, __ccgo_ts+43317, aBuf+uintptr(nBuf-3), uint64(3)) {
			if _fts5Porter_MGt0(tls, aBuf, nBuf-3) != 0 {
				libc.Xmemcpy(tls, aBuf+uintptr(nBuf-3), __ccgo_ts+43321, uint64(2))
				*(*int32)(pnBuf) = nBuf - 3 + 2
			}
		} else {
			if nBuf > 2 && 0 == libc.Xmemcmp(tls, __ccgo_ts+43324, aBuf+uintptr(nBuf-2), uint64(2)) {
				if _fts5Porter_Vowel(tls, aBuf, nBuf-2) != 0 {
					*(*int32)(pnBuf) = nBuf - 2
					ret = int32(1)
				}
			}
		}
	case int32('n'):
		if nBuf > 3 && 0 == libc.Xmemcmp(tls, __ccgo_ts+43327, aBuf+uintptr(nBuf-3), uint64(3)) {
			if _fts5Porter_Vowel(tls, aBuf, nBuf-3) != 0 {
				*(*int32)(pnBuf) = nBuf - 3
				ret = int32(1)
			}
		}
		break
	}
	return ret
}

func _fts5PorterStep1B2(tls *libc.TLS, aBuf uintptr, pnBuf unsafe.Pointer) (r int32) {
	var nBuf, ret int32
	ret = 0
	nBuf = *(*int32)(pnBuf)
	switch int32(*(*int8)(unsafe.Pointer(aBuf + uintptr(nBuf-2)))) {
	case int32('a'):
		if nBuf > 2 && 0 == libc.Xmemcmp(tls, __ccgo_ts+43131, aBuf+uintptr(nBuf-2), uint64(2)) {
			libc.Xmemcpy(tls, aBuf+uintptr(nBuf-2), __ccgo_ts+43111, uint64(3))
			*(*int32)(pnBuf) = nBuf - 2 + 3
			ret = int32(1)
		}
	case int32('b'):
		if nBuf > 2 && 0 == libc.Xmemcmp(tls, __ccgo_ts+43134, aBuf+uintptr(nBuf-2), uint64(2)) {
			libc.Xmemcpy(tls, aBuf+uintptr(nBuf-2), __ccgo_ts+43137, uint64(3))
			*(*int32)(pnBuf) = nBuf - 2 + 3
			ret = int32(1)
		}
	case int32('i'):
		if nBuf > 2 && 0 == libc.Xmemcmp(tls, __ccgo_ts+43141, aBuf+uintptr(nBuf-2), uint64(2)) {
			libc.Xmemcpy(tls, aBuf+uintptr(nBuf-2), __ccgo_ts+43127, uint64(3))
			*(*int32)(pnBuf) = nBuf - 2 + 3
			ret = int32(1)
		}
		break
	}
	return ret
}

func _fts5PorterStep2(tls *libc.TLS, aBuf uintptr, pnBuf unsafe.Pointer) (r int32) {
	var nBuf, ret int32
	ret = 0
	nBuf = *(*int32)(pnBuf)
	switch int32(*(*int8)(unsafe.Pointer(aBuf + uintptr(nBuf-2)))) {
	case int32('a'):
		if nBuf > 7 && 0 == libc.Xmemcmp(tls, __ccgo_ts+43144, aBuf+uintptr(nBuf-7), uint64(7)) {
			if _fts5Porter_MGt0(tls, aBuf, nBuf-7) != 0 {
				libc.Xmemcpy(tls, aBuf+uintptr(nBuf-7), __ccgo_ts+43111, uint64(3))
				*(*int32)(pnBuf) = nBuf - 7 + 3
			}
		} else {
			if nBuf > 6 && 0 == libc.Xmemcmp(tls, __ccgo_ts+43152, aBuf+uintptr(nBuf-6), uint64(6)) {
				if _fts5Porter_MGt0(tls, aBuf, nBuf-6) != 0 {
					libc.Xmemcpy(tls, aBuf+uintptr(nBuf-6), __ccgo_ts+43159, uint64(4))
					*(*int32)(pnBuf) = nBuf - 6 + 4
				}
			}
		}
	case int32('c'):
		if nBuf > 4 && 0 == libc.Xmemcmp(tls, __ccgo_ts+43164, aBuf+uintptr(nBuf-4), uint64(4)) {
			if _fts5Porter_MGt0(tls, aBuf, nBuf-4) != 0 {
				libc.Xmemcpy(tls, aBuf+uintptr(nBuf-4), __ccgo_ts+43060, uint64(4))
				*(*int32)(pnBuf) = nBuf - 4 + 4
			}
		} else {
			if nBuf > 4 && 0 == libc.Xmemcmp(tls, __ccgo_ts+43169, aBuf+uintptr(nBuf-4), uint64(4)) {
				if _fts5Porter_MGt0(tls, aBuf, nBuf-4) != 0 {
					libc.Xmemcpy(tls, aBuf+uintptr(nBuf-4), __ccgo_ts+43055, uint64(4))
					*(*int32)(pnBuf) = nBuf - 4 + 4
				}
			}
		}
	case int32('e'):
		if nBuf > 4 && 0 == libc.Xmemcmp(tls, __ccgo_ts+43174, aBuf+uintptr(nBuf-4), uint64(4)) {
			if _fts5Porter_MGt0(tls, aBuf, nBuf-4) != 0 {
				libc.Xmemcpy(tls, aBuf+uintptr(nBuf-4), __ccgo_ts+43127, uint64(3))
				*(*int32)(pnBuf) = nBuf - 4 + 3
			}
		}
	case int32('g'):
		if nBuf > 4 && 0 == libc.Xmemcmp(tls, __ccgo_ts+43179, aBuf+uintptr(nBuf-4), uint64(4)) {
			if _fts5Porter_MGt0(tls, aBuf, nBuf-4) != 0 {
				libc.Xmemcpy(tls, aBuf+uintptr(nBuf-4), __ccgo_ts+18109, uint64(3))
				*(*int32)(pnBuf) = nBuf - 4 + 3
			}
		}
	case int32('l'):
		if nBuf > 3 && 0 == libc.Xmemcmp(tls, __ccgo_ts+43184, aBuf+uintptr(nBuf-3), uint64(3)) {
			if _fts5Porter_MGt0(tls, aBuf, nBuf-3) != 0 {
				libc.Xmemcpy(tls, aBuf+uintptr(nBuf-3), __ccgo_ts+43137, uint64(3))
				*(*int32)(pnBuf) = nBuf - 3 + 3
			}
		} else {
			if nBuf > 4 && 0 == libc.Xmemcmp(tls, __ccgo_ts+43188, aBuf+uintptr(nBuf-4), uint64(4)) {
				if _fts5Porter_MGt0(tls, aBuf, nBuf-4) != 0 {
					libc.Xmemcpy(tls, aBuf+uintptr(nBuf-4), __ccgo_ts+43052, uint64(2))
					*(*int32)(pnBuf) = nBuf - 4 + 2
				}
			} else {
				if nBuf > 5 && 0 == libc.Xmemcmp(tls, __ccgo_ts+43193, aBuf+uintptr(nBuf-5), uint64(5)) {
					if _fts5Porter_MGt0(tls, aBuf, nBuf-5) != 0 {
						libc.Xmemcpy(tls, aBuf+uintptr(nBuf-5), __ccgo_ts+43096, uint64(3))
						*(*int32)(pnBuf) = nBuf - 5 + 3
					}
				} else {
					if nBuf > 3 && 0 == libc.Xmemcmp(tls, __ccgo_ts+43199, aBuf+uintptr(nBuf-3), uint64(3)) {
						if _fts5Porter_MGt0(tls, aBuf, nBuf-3) != 0 {
							libc.Xmemcpy(tls, aBuf+uintptr(nBuf-3), __ccgo_ts+43203, uint64(1))
							*(*int32)(pnBuf) = nBuf - 3 + 1
						}
					} else {
						if nBuf > 5 && 0 == libc.Xmemcmp(tls, __ccgo_ts+43205, aBuf+uintptr(nBuf-5), uint64(5)) {
							if _fts5Porter_MGt0(tls, aBuf, nBuf-5) != 0 {
								libc.Xmemcpy(tls, aBuf+uintptr(nBuf-5), __ccgo_ts+43119, uint64(3))
								*(*int32)(pnBuf) = nBuf - 5 + 3
							}
						}
					}
				}
			}
		}
	case int32('o'):
		if nBuf > 7 && 0 == libc.Xmemcmp(tls, __ccgo_ts+43211, aBuf+uintptr(nBuf-7), uint64(7)) {
			if _fts5Porter_MGt0(tls, aBuf, nBuf-7) != 0 {
				libc.Xmemcpy(tls, aBuf+uintptr(nBuf-7), __ccgo_ts+43127, uint64(3))
				*(*int32)(pnBuf) = nBuf - 7 + 3
			}
		} else {
			if nBuf > 5 && 0 == libc.Xmemcmp(tls, __ccgo_ts+43219, aBuf+uintptr(nBuf-5), uint64(5)) {
				if _fts5Porter_MGt0(tls, aBuf, nBuf-5) != 0 {
					libc.Xmemcpy(tls, aBuf+uintptr(nBuf-5), __ccgo_ts+43111, uint64(3))
					*(*int32)(pnBuf) = nBuf - 5 + 3
				}
			} else {
				if nBuf > 4 && 0 == libc.Xmemcmp(tls, __ccgo_ts+43225, aBuf+uintptr(nBuf-4), uint64(4)) {
					if _fts5Porter_MGt0(tls, aBuf, nBuf-4) != 0 {
						libc.Xmemcpy(tls, aBuf+uintptr(nBuf-4), __ccgo_ts+43111, uint64(3))
						*(*int32)(pnBuf) = nBuf - 4 + 3
					}
				}
			}
		}
	case int32('s'):
		if nBuf > 5 && 0 == libc.Xmemcmp(tls, __ccgo_ts+43230, aBuf+uintptr(nBuf-5), uint64(5)) {
			if _fts5Porter_MGt0(tls, aBuf, nBuf-5) != 0 {
				libc.Xmemcpy(tls, aBuf+uintptr(nBuf-5), __ccgo_ts+43052, uint64(2))
				*(*int32)(pnBuf) = nBuf - 5 + 2
			}
		} else {
			if nBuf > 7 && 0 == libc.Xmemcmp(tls, __ccgo_ts+43236, aBuf+uintptr(nBuf-7), uint64(7)) {
				if _fts5Porter_MGt0(tls, aBuf, nBuf-7) != 0 {
					libc.Xmemcpy(tls, aBuf+uintptr(nBuf-7), __ccgo_ts+43123, uint64(3))
					*(*int32)(pnBuf) = nBuf - 7 + 3
				}
			} else {
				if nBuf > 7 && 0 == libc.Xmemcmp(tls, __ccgo_ts+43244, aBuf+uintptr(nBuf-7), uint64(7)) {
					if _fts5Porter_MGt0(tls, aBuf, nBuf-7) != 0 {
						libc.Xmemcpy(tls, aBuf+uintptr(nBuf-7), __ccgo_ts+43252, uint64(3))
						*(*int32)(pnBuf) = nBuf - 7 + 3
					}
				} else {
					if nBuf > 7 && 0 == libc.Xmemcmp(tls, __ccgo_ts+43256, aBuf+uintptr(nBuf-7), uint64(7)) {
						if _fts5Porter_MGt0(tls, aBuf, nBuf-7) != 0 {
							libc.Xmemcpy(tls, aBuf+uintptr(nBuf-7), __ccgo_ts+43119, uint64(3))
							*(*int32)(pnBuf) = nBuf - 7 + 3
						}
					}
				}
			}
		}
	case int32('t'):
		if nBuf > 5 && 0 == libc.Xmemcmp(tls, __ccgo_ts+43264, aBuf+uintptr(nBuf-5), uint64(5)) {
			if _fts5Porter_MGt0(tls, aBuf, nBuf-5) != 0 {
				libc.Xmemcpy(tls, aBuf+uintptr(nBuf-5), __ccgo_ts+43052, uint64(2))
				*(*int32)(pnBuf) = nBuf - 5 + 2
			}
		} else {
			if nBuf > 5 && 0 == libc.Xmemcmp(tls, __ccgo_ts+43270, aBuf+uintptr(nBuf-5), uint64(5)) {
				if _fts5Porter_MGt0(tls, aBuf, nBuf-5) != 0 {
					libc.Xmemcpy(tls, aBuf+uintptr(nBuf-5), __ccgo_ts+43123, uint64(3))
					*(*int32)(pnBuf) = nBuf - 5 + 3
				}
			} else {
				if nBuf > 6 && 0 == libc.Xmemcmp(tls, __ccgo_ts+43276, aBuf+uintptr(nBuf-6), uint64(6)) {
					if _fts5Porter_MGt0(tls, aBuf, nBuf-6) != 0 {
						libc.Xmemcpy(tls, aBuf+uintptr(nBuf-6), __ccgo_ts+43137, uint64(3))
						*(*int32)(pnBuf) = nBuf - 6 + 3
					}
				}
			}
		}
		break
	}
	return ret
}

func _fts5PorterStep3(tls *libc.TLS, aBuf uintptr, pnBuf unsafe.Pointer) (r int32) {
	var nBuf, ret int32
	ret = 0
	nBuf = *(*int32)(pnBuf)
	switch int32(*(*int8)(unsafe.Pointer(aBuf + uintptr(nBuf-2)))) {
	case int32('a'):
		if nBuf > 4 && 0 == libc.Xmemcmp(tls, __ccgo_ts+43283, aBuf+uintptr(nBuf-4), uint64(4)) {
			if _fts5Porter_MGt0(tls, aBuf, nBuf-4) != 0 {
				libc.Xmemcpy(tls, aBuf+uintptr(nBuf-4), __ccgo_ts+43068, uint64(2))
				*(*int32)(pnBuf) = nBuf - 4 + 2
			}
		}
	case int32('s'):
		if nBuf > 4 && 0 == libc.Xmemcmp(tls, __ccgo_ts+43288, aBuf+uintptr(nBuf-4), uint64(4)) {
			if _fts5Porter_MGt0(tls, aBuf, nBuf-4) != 0 {
				*(*int32)(pnBuf) = nBuf - 4
			}
		}
	case int32('t'):
		if nBuf > 5 && 0 == libc.Xmemcmp(tls, __ccgo_ts+43293, aBuf+uintptr(nBuf-5), uint64(5)) {
			if _fts5Porter_MGt0(tls, aBuf, nBuf-5) != 0 {
				libc.Xmemcpy(tls, aBuf+uintptr(nBuf-5), __ccgo_ts+43068, uint64(2))
				*(*int32)(pnBuf) = nBuf - 5 + 2
			}
		} else {
			if nBuf > 5 && 0 == libc.Xmemcmp(tls, __ccgo_ts+43299, aBuf+uintptr(nBuf-5), uint64(5)) {
				if _fts5Porter_MGt0(tls, aBuf, nBuf-5) != 0 {
					libc.Xmemcpy(tls, aBuf+uintptr(nBuf-5), __ccgo_ts+43068, uint64(2))
					*(*int32)(pnBuf) = nBuf - 5 + 2
				}
			}
		}
	case int32('u'):
		if nBuf > 3 && 0 == libc.Xmemcmp(tls, __ccgo_ts+43252, aBuf+uintptr(nBuf-3), uint64(3)) {
			if _fts5Porter_MGt0(tls, aBuf, nBuf-3) != 0 {
				*(*int32)(pnBuf) = nBuf - 3
			}
		}
	case int32('v'):
		if nBuf > 5 && 0 == libc.Xmemcmp(tls, __ccgo_ts+43305, aBuf+uintptr(nBuf-5), uint64(5)) {
			if _fts5Porter_MGt0(tls, aBuf, nBuf-5) != 0 {
				*(*int32)(pnBuf) = nBuf - 5
			}
		}
	case int32('z'):
		if nBuf > 5 && 0 == libc.Xmemcmp(tls, __ccgo_ts+43311, aBuf+uintptr(nBuf-5), uint64(5)) {
			if _fts5Porter_MGt0(tls, aBuf, nBuf-5) != 0 {
				libc.Xmemcpy(tls, aBuf+uintptr(nBuf-5), __ccgo_ts+43052, uint64(2))
				*(*int32)(pnBuf) = nBuf - 5 + 2
			}
		}
		break
	}
	return ret
}

func _fts5PorterStep4(tls *libc.TLS, aBuf uintptr, pnBuf unsafe.Pointer) (r int32) {
	var nBuf, ret int32
	ret = 0
	nBuf = *(*int32)(pnBuf)
	switch int32(*(*int8)(unsafe.Pointer(aBuf + uintptr(nBuf-2)))) {
	case int32('a'):
		if nBuf > 2 && 0 == libc.Xmemcmp(tls, __ccgo_ts+43052, aBuf+uintptr(nBuf-2), uint64(2)) {
			if _fts5Porter_MGt1(tls, aBuf, nBuf-2) != 0 {
				*(*int32)(pnBuf) = nBuf - 2
			}
		}
	case int32('c'):
		if nBuf > 4 && 0 == libc.Xmemcmp(tls, __ccgo_ts+43055, aBuf+uintptr(nBuf-4), uint64(4)) {
			if _fts5Porter_MGt1(tls, aBuf, nBuf-4) != 0 {
				*(*int32)(pnBuf) = nBuf - 4
			}
		} else {
			if nBuf > 4 && 0 == libc.Xmemcmp(tls, __ccgo_ts+43060, aBuf+uintptr(nBuf-4), uint64(4)) {
				if _fts5Porter_MGt1(tls, aBuf, nBuf-4) != 0 {
					*(*int32)(pnBuf) = nBuf - 4
				}
			}
		}
	case int32('e'):
		if nBuf > 2 && 0 == libc.Xmemcmp(tls, __ccgo_ts+43065, aBuf+uintptr(nBuf-2), uint64(2)) {
			if _fts5Porter_MGt1(tls, aBuf, nBuf-2) != 0 {
				*(*int32)(pnBuf) = nBuf - 2
			}
		}
	case int32('i'):
		if nBuf > 2 && 0 == libc.Xmemcmp(tls, __ccgo_ts+43068, aBuf+uintptr(nBuf-2), uint64(2)) {
			if _fts5Porter_MGt1(tls, aBuf, nBuf-2) != 0 {
				*(*int32)(pnBuf) = nBuf - 2
			}
		}
	case int32('l'):
		if nBuf > 4 && 0 == libc.Xmemcmp(tls, __ccgo_ts+43071, aBuf+uintptr(nBuf-4), uint64(4)) {
			if _fts5Porter_MGt1(tls, aBuf, nBuf-4) != 0 {
				*(*int32)(pnBuf) = nBuf - 4
			}
		} else {
			if nBuf > 4 && 0 == libc.Xmemcmp(tls, __ccgo_ts+43076, aBuf+uintptr(nBuf-4), uint64(4)) {
				if _fts5Porter_MGt1(tls, aBuf, nBuf-4) != 0 {
					*(*int32)(pnBuf) = nBuf - 4
				}
			}
		}
	case int32('n'):
		if nBuf > 3 && 0 == libc.Xmemcmp(tls, __ccgo_ts+43081, aBuf+uintptr(nBuf-3), uint64(3)) {
			if _fts5Porter_MGt1(tls, aBuf, nBuf-3) != 0 {
				*(*int32)(pnBuf) = nBuf - 3
			}
		} else {
			if nBuf > 5 && 0 == libc.Xmemcmp(tls, __ccgo_ts+43085, aBuf+uintptr(nBuf-5), uint64(5)) {
				if _fts5Porter_MGt1(tls, aBuf, nBuf-5) != 0 {
					*(*int32)(pnBuf) = nBuf - 5
				}
			} else {
				if nBuf > 4 && 0 == libc.Xmemcmp(tls, __ccgo_ts+43091, aBuf+uintptr(nBuf-4), uint64(4)) {
					if _fts5Porter_MGt1(tls, aBuf, nBuf-4) != 0 {
						*(*int32)(pnBuf) = nBuf - 4
					}
				} else {
					if nBuf > 3 && 0 == libc.Xmemcmp(tls, __ccgo_ts+43096, aBuf+uintptr(nBuf-3), uint64(3)) {
						if _fts5Porter_MGt1(tls, aBuf, nBuf-3) != 0 {
							*(*int32)(pnBuf) = nBuf - 3
						}
					}
				}
			}
		}
	case int32('o'):
		if nBuf > 3 && 0 == libc.Xmemcmp(tls, __ccgo_ts+43100, aBuf+uintptr(nBuf-3), uint64(3)) {
			if _fts5Porter_MGt1_and_S_or_T(tls, aBuf, nBuf-3) != 0 {
				*(*int32)(pnBuf) = nBuf - 3
			}
		} else {
			if nBuf > 2 && 0 == libc.Xmemcmp(tls, __ccgo_ts+43104, aBuf+uintptr(nBuf-2), uint64(2)) {
				if _fts5Porter_MGt1(tls, aBuf, nBuf-2) != 0 {
					*(*int32)(pnBuf) = nBuf - 2
				}
			}
		}
	case int32('s'):
		if nBuf > 3 && 0 == libc.Xmemcmp(tls, __ccgo_ts+43107, aBuf+uintptr(nBuf-3), uint64(3)) {
			if _fts5Porter_MGt1(tls, aBuf, nBuf-3) != 0 {
				*(*int32)(pnBuf) = nBuf - 3
			}
		}
	case int32('t'):
		if nBuf > 3 && 0 == libc.Xmemcmp(tls, __ccgo_ts+43111, aBuf+uintptr(nBuf-3), uint64(3)) {
			if _fts5Porter_MGt1(tls, aBuf, nBuf-3) != 0 {
				*(*int32)(pnBuf) = nBuf - 3
			}
		} else {
			if nBuf > 3 && 0 == libc.Xmemcmp(tls, __ccgo_ts+43115, aBuf+uintptr(nBuf-3), uint64(3)) {
				if _fts5Porter_MGt1(tls, aBuf, nBuf-3) != 0 {
					*(*int32)(pnBuf) = nBuf - 3
				}
			}
		}
	case int32('u'):
		if nBuf > 3 && 0 == libc.Xmemcmp(tls, __ccgo_ts+43119, aBuf+uintptr(nBuf-3), uint64(3)) {
			if _fts5Porter_MGt1(tls, aBuf, nBuf-3) != 0 {
				*(*int32)(pnBuf) = nBuf - 3
			}
		}
	case int32('v'):
		if nBuf > 3 && 0 == libc.Xmemcmp(tls, __ccgo_ts+43123, aBuf+uintptr(nBuf-3), uint64(3)) {
			if _fts5Porter_MGt1(tls, aBuf, nBuf-3) != 0 {
				*(*int32)(pnBuf) = nBuf - 3
			}
		}
	case int32('z'):
		if nBuf > 3 && 0 == libc.Xmemcmp(tls, __ccgo_ts+43127, aBuf+uintptr(nBuf-3), uint64(3)) {
			if _fts5Porter_MGt1(tls, aBuf, nBuf-3) != 0 {
				*(*int32)(pnBuf) = nBuf - 3
			}
		}
		break
	}
	return ret
}

func _fts5SentenceFinderAdd(tls *libc.TLS, p uintptr, iAdd int32) (r int32) {
	var aNew, v3 uintptr
	var nNew, v1 int32
	if (*TFts5SFinder)(unsafe.Pointer(p)).FnFirstAlloc == (*TFts5SFinder)(unsafe.Pointer(p)).FnFirst {
		if (*TFts5SFinder)(unsafe.Pointer(p)).FnFirstAlloc != 0 {
			v1 = (*TFts5SFinder)(unsafe.Pointer(p)).FnFirstAlloc * 2
		} else {
			v1 = int32(64)
		}
		nNew = v1
		aNew = Xsqlite3_realloc64(tls, (*TFts5SFinder)(unsafe.Pointer(p)).FaFirst, uint64(nNew)*4)
		if aNew == 0 {
			return int32(SQLITE_NOMEM)
		}
		(*TFts5SFinder)(unsafe.Pointer(p)).FaFirst = aNew
		(*TFts5SFinder)(unsafe.Pointer(p)).FnFirstAlloc = nNew
	}
	v3 = p + 8
	v1 = *(*int32)(unsafe.Pointer(v3))
	*(*int32)(unsafe.Pointer(v3)) = *(*int32)(unsafe.Pointer(v3)) + 1
	*(*int32)(unsafe.Pointer((*TFts5SFinder)(unsafe.Pointer(p)).FaFirst + uintptr(v1)*4)) = iAdd
	return SQLITE_OK
}

func _fts5SnippetFunction(tls *libc.TLS, pApi uintptr, pFts uintptr, pCtx uintptr, nVal int32, apVal uintptr) {
	bp := tls.Alloc(192)
	defer tls.Free(192)
	var aSeen, zEllips, zErr uintptr
	var i, iAdj, iBestCol, iBestStart, iCol, ii, jj, nBestScore, nCol, nPhrase, nScore, rc, v4 int32
	var nToken Ti64
	var v1, v2, v3 int64
	var _ THighlightContext
	var _ int32
	var _ int32
	var _ int32
	var _ int32
	var _ int32
	var _ int32
	var _ int32
	var _ int32
	var _ int32
	var _ uintptr
	var _ uintptr
	var _ TFts5SFinder
	rc = SQLITE_OK
	*(*int32)(unsafe.Pointer(bp + 104)) = 0
	iBestStart = 0
	nBestScore = 0
	*(*int32)(unsafe.Pointer(bp + 108)) = 0
	if nVal != 5 {
		zErr = __ccgo_ts + 38347
		Xsqlite3_result_error(tls, pCtx, zErr, -int32(1))
		return
	}
	nCol = (*(*func(*libc.TLS, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*TFts5ExtensionApi)(unsafe.Pointer(pApi)).FxColumnCount})))(tls, pFts)
	*(*[104]byte)(unsafe.Pointer(bp)) = [104]byte{}
	iCol = _fts5ValueClampedInt(tls, *(*uintptr)(unsafe.Pointer(apVal)))
	(*(*THighlightContext)(unsafe.Pointer(bp))).FzOpen = _fts5ValueToText(tls, *(*uintptr)(unsafe.Pointer(apVal + 1*8)))
	(*(*THighlightContext)(unsafe.Pointer(bp))).FzClose = _fts5ValueToText(tls, *(*uintptr)(unsafe.Pointer(apVal + 2*8)))
	(*(*THighlightContext)(unsafe.Pointer(bp))).FiRangeEnd = -int32(1)
	zEllips = _fts5ValueToText(tls, *(*uintptr)(unsafe.Pointer(apVal + 3*8)))
	if Xsqlite3_value_int64(tls, *(*uintptr)(unsafe.Pointer(apVal + 4*8))) > int64(0) {
		v2 = Xsqlite3_value_int64(tls, *(*uintptr)(unsafe.Pointer(apVal + 4*8)))
	} else {
		v2 = int64(0)
	}
	if v2 < int64(64) {
		if Xsqlite3_value_int64(tls, *(*uintptr)(unsafe.Pointer(apVal + 4*8))) > int64(0) {
			v3 = Xsqlite3_value_int64(tls, *(*uintptr)(unsafe.Pointer(apVal + 4*8)))
		} else {
			v3 = int64(0)
		}
		v1 = v3
	} else {
		v1 = int64(64)
	}
	nToken = int64(int32(v1))
	if iCol >= 0 {
		v4 = iCol
	} else {
		v4 = 0
	}
	iBestCol = v4
	nPhrase = (*(*func(*libc.TLS, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*TFts5ExtensionApi)(unsafe.Pointer(pApi)).FxPhraseCount})))(tls, pFts)
	aSeen = Xsqlite3_malloc64(tls, uint64(nPhrase))
	if aSeen == 0 {
		rc = int32(SQLITE_NOMEM)
	}
	if rc == SQLITE_OK {
		rc = (*(*func(*libc.TLS, uintptr, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*TFts5ExtensionApi)(unsafe.Pointer(pApi)).FxInstCount})))(tls, pFts, bp+104)
	}
	*(*[32]byte)(unsafe.Pointer(bp + 112)) = [32]byte{}
	i = 0
	for {
		if !(i < nCol) {
			break
		}
		if iCol < 0 || iCol == i {
			*(*uintptr)(unsafe.Pointer(bp + 144)) = uintptr(0)
			*(*int32)(unsafe.Pointer(bp + 152)) = 0
			(*(*TFts5SFinder)(unsafe.Pointer(bp + 112))).FiPos = 0
			(*(*TFts5SFinder)(unsafe.Pointer(bp + 112))).FnFirst = 0
			rc = (*(*func(*libc.TLS, uintptr, int32, uintptr, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*TFts5ExtensionApi)(unsafe.Pointer(pApi)).FxColumnText})))(tls, pFts, i, bp+112+24, bp+156)
			if rc != SQLITE_OK {
				break
			}
			rc = (*(*func(*libc.TLS, uintptr, int32, uintptr, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*TFts5ExtensionApi)(unsafe.Pointer(pApi)).FxColumnLocale})))(tls, pFts, i, bp+144, bp+152)
			if rc != SQLITE_OK {
				break
			}
			rc = (*(*func(*libc.TLS, uintptr, uintptr, int32, uintptr, int32, uintptr, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*TFts5ExtensionApi)(unsafe.Pointer(pApi)).FxTokenize_v2})))(tls, pFts, (*(*TFts5SFinder)(unsafe.Pointer(bp + 112))).FzDoc, *(*int32)(unsafe.Pointer(bp + 156)), *(*uintptr)(unsafe.Pointer(bp + 144)), *(*int32)(unsafe.Pointer(bp + 152)), bp+112, __ccgo_fp(_fts5SentenceFinderCb))
			if rc != SQLITE_OK {
				break
			}
			rc = (*(*func(*libc.TLS, uintptr, int32, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*TFts5ExtensionApi)(unsafe.Pointer(pApi)).FxColumnSize})))(tls, pFts, i, bp+160)
			if rc != SQLITE_OK {
				break
			}
			ii = 0
			for {
				if !(rc == SQLITE_OK && ii < *(*int32)(unsafe.Pointer(bp + 104))) {
					break
				}
				rc = (*(*func(*libc.TLS, uintptr, int32, uintptr, uintptr, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*TFts5ExtensionApi)(unsafe.Pointer(pApi)).FxInst})))(tls, pFts, ii, bp+164, bp+168, bp+172)
				if *(*int32)(unsafe.Pointer(bp + 168)) != i {
					goto _6
				}
				if *(*int32)(unsafe.Pointer(bp + 172)) > *(*int32)(unsafe.Pointer(bp + 160)) {
					rc = int32(267)
				}
				if rc != SQLITE_OK {
					goto _6
				}
				libc.Xmemset(tls, aSeen, 0, uint64(nPhrase))
				rc = _fts5SnippetScore(tls, pApi, pFts, *(*int32)(unsafe.Pointer(bp + 160)), aSeen, i, *(*int32)(unsafe.Pointer(bp + 172)), int32(nToken), unsafe.Pointer(&nScore), unsafe.Pointer(&iAdj))
				if rc == SQLITE_OK && nScore > nBestScore {
					nBestScore = nScore
					iBestCol = i
					iBestStart = iAdj
					*(*int32)(unsafe.Pointer(bp + 108)) = *(*int32)(unsafe.Pointer(bp + 160))
				}
				if rc == SQLITE_OK && (*(*TFts5SFinder)(unsafe.Pointer(bp + 112))).FnFirst != 0 && int64(*(*int32)(unsafe.Pointer(bp + 160))) > nToken {
					jj = 0
					for {
						if !(jj < (*(*TFts5SFinder)(unsafe.Pointer(bp + 112))).FnFirst-1) {
							break
						}
						if *(*int32)(unsafe.Pointer((*(*TFts5SFinder)(unsafe.Pointer(bp + 112))).FaFirst + uintptr(jj+1)*4)) > *(*int32)(unsafe.Pointer(bp + 172)) {
							break
						}
						goto _7
					_7:
						;
						jj = jj + 1
					}
					if *(*int32)(unsafe.Pointer((*(*TFts5SFinder)(unsafe.Pointer(bp + 112))).FaFirst + uintptr(jj)*4)) < *(*int32)(unsafe.Pointer(bp + 172)) {
						libc.Xmemset(tls, aSeen, 0, uint64(nPhrase))
						rc = _fts5SnippetScore(tls, pApi, pFts, *(*int32)(unsafe.Pointer(bp + 160)), aSeen, i, *(*int32)(unsafe.Pointer((*(*TFts5SFinder)(unsafe.Pointer(bp + 112))).FaFirst + uintptr(jj)*4)), int32(nToken), unsafe.Pointer(&nScore), nil)
						if *(*int32)(unsafe.Pointer((*(*TFts5SFinder)(unsafe.Pointer(bp + 112))).FaFirst + uintptr(jj)*4)) == 0 {
							v4 = int32(120)
						} else {
							v4 = int32(100)
						}
						nScore = nScore + v4
						if rc == SQLITE_OK && nScore > nBestScore {
							nBestScore = nScore
							iBestCol = i
							iBestStart = *(*int32)(unsafe.Pointer((*(*TFts5SFinder)(unsafe.Pointer(bp + 112))).FaFirst + uintptr(jj)*4))
							*(*int32)(unsafe.Pointer(bp + 108)) = *(*int32)(unsafe.Pointer(bp + 160))
						}
					}
				}
				goto _6
			_6:
				;
				ii = ii + 1
			}
		}
		goto _5
	_5:
		;
		i = i + 1
	}
	if rc == SQLITE_OK {
		rc = (*(*func(*libc.TLS, uintptr, int32, uintptr, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*TFts5ExtensionApi)(unsafe.Pointer(pApi)).FxColumnText})))(tls, pFts, iBestCol, bp+24, bp+32)
	}
	if rc == SQLITE_OK && *(*int32)(unsafe.Pointer(bp + 108)) == 0 {
		rc = (*(*func(*libc.TLS, uintptr, int32, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*TFts5ExtensionApi)(unsafe.Pointer(pApi)).FxColumnSize})))(tls, pFts, iBestCol, bp+108)
	}
	if (*(*THighlightContext)(unsafe.Pointer(bp))).FzIn != 0 {
		*(*uintptr)(unsafe.Pointer(bp + 176)) = uintptr(0)
		*(*int32)(unsafe.Pointer(bp + 184)) = 0
		if rc == SQLITE_OK {
			rc = _fts5CInstIterInit(tls, pApi, pFts, iBestCol, bp+40)
		}
		(*(*THighlightContext)(unsafe.Pointer(bp))).FiRangeStart = iBestStart
		(*(*THighlightContext)(unsafe.Pointer(bp))).FiRangeEnd = int32(int64(iBestStart) + nToken - 1)
		if iBestStart > 0 {
			_fts5HighlightAppend(tls, unsafe.Pointer(&rc), unsafe.Pointer(bp), zEllips, -int32(1))
		}
		for (*(*THighlightContext)(unsafe.Pointer(bp))).Fiter.FiStart >= 0 && (*(*THighlightContext)(unsafe.Pointer(bp))).Fiter.FiStart < iBestStart && rc == SQLITE_OK {
			rc = _fts5CInstIterNext(tls, unsafe.Pointer(bp+40))
		}
		if rc == SQLITE_OK {
			rc = (*(*func(*libc.TLS, uintptr, int32, uintptr, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*TFts5ExtensionApi)(unsafe.Pointer(pApi)).FxColumnLocale})))(tls, pFts, iBestCol, bp+176, bp+184)
		}
		if rc == SQLITE_OK {
			rc = (*(*func(*libc.TLS, uintptr, uintptr, int32, uintptr, int32, uintptr, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*TFts5ExtensionApi)(unsafe.Pointer(pApi)).FxTokenize_v2})))(tls, pFts, (*(*THighlightContext)(unsafe.Pointer(bp))).FzIn, (*(*THighlightContext)(unsafe.Pointer(bp))).FnIn, *(*uintptr)(unsafe.Pointer(bp + 176)), *(*int32)(unsafe.Pointer(bp + 184)), bp, __ccgo_fp(_fts5HighlightCb))
		}
		if (*(*THighlightContext)(unsafe.Pointer(bp))).FbOpen != 0 {
			_fts5HighlightAppend(tls, unsafe.Pointer(&rc), unsafe.Pointer(bp), (*(*THighlightContext)(unsafe.Pointer(bp))).FzClose, -int32(1))
		}
		if (*(*THighlightContext)(unsafe.Pointer(bp))).FiRangeEnd >= *(*int32)(unsafe.Pointer(bp + 108))-1 {
			_fts5HighlightAppend(tls, unsafe.Pointer(&rc), unsafe.Pointer(bp), (*(*THighlightContext)(unsafe.Pointer(bp))).FzIn+uintptr((*(*THighlightContext)(unsafe.Pointer(bp))).FiOff), (*(*THighlightContext)(unsafe.Pointer(bp))).FnIn-(*(*THighlightContext)(unsafe.Pointer(bp))).FiOff)
		} else {
			_fts5HighlightAppend(tls, unsafe.Pointer(&rc), unsafe.Pointer(bp), zEllips, -int32(1))
		}
	}
	if rc == SQLITE_OK {
		Xsqlite3_result_text(tls, pCtx, (*(*THighlightContext)(unsafe.Pointer(bp))).FzOut, -int32(1), uintptr(18446744073709551615))
	} else {
		Xsqlite3_result_error_code(tls, pCtx, rc)
	}
	Xsqlite3_free(tls, (*(*THighlightContext)(unsafe.Pointer(bp))).FzOut)
	Xsqlite3_free(tls, aSeen)
	Xsqlite3_free(tls, (*(*TFts5SFinder)(unsafe.Pointer(bp + 112))).FaFirst)
}

func _fts5TokendataIterAppendMap(tls *libc.TLS, p uintptr, pT uintptr, iIter int32, nByte int32, iRowid Ti64, iPos Ti64) {
	var aNew uintptr
	var nAlloc, nNew Ti64
	var v1 int64
	if (*TFts5Index)(unsafe.Pointer(p)).Frc == SQLITE_OK {
		if (*TFts5TokenDataIter)(unsafe.Pointer(pT)).FnMap == (*TFts5TokenDataIter)(unsafe.Pointer(pT)).FnMapAlloc {
			if (*TFts5TokenDataIter)(unsafe.Pointer(pT)).FnMapAlloc != 0 {
				v1 = (*TFts5TokenDataIter)(unsafe.Pointer(pT)).FnMapAlloc * 2
			} else {
				v1 = int64(64)
			}
			nNew = v1
			nAlloc = int64(uint64(nNew) * 24)
			aNew = Xsqlite3_realloc64(tls, (*TFts5TokenDataIter)(unsafe.Pointer(pT)).FaMap, uint64(nAlloc))
			if aNew == 0 {
				(*TFts5Index)(unsafe.Pointer(p)).Frc = int32(SQLITE_NOMEM)
				return
			}
			(*TFts5TokenDataIter)(unsafe.Pointer(pT)).FaMap = aNew
			(*TFts5TokenDataIter)(unsafe.Pointer(pT)).FnMapAlloc = nNew
		}
		(*(*TFts5TokenDataMap)(unsafe.Pointer((*TFts5TokenDataIter)(unsafe.Pointer(pT)).FaMap + uintptr((*TFts5TokenDataIter)(unsafe.Pointer(pT)).FnMap)*24))).FiRowid = iRowid
		(*(*TFts5TokenDataMap)(unsafe.Pointer((*TFts5TokenDataIter)(unsafe.Pointer(pT)).FaMap + uintptr((*TFts5TokenDataIter)(unsafe.Pointer(pT)).FnMap)*24))).FiPos = iPos
		(*(*TFts5TokenDataMap)(unsafe.Pointer((*TFts5TokenDataIter)(unsafe.Pointer(pT)).FaMap + uintptr((*TFts5TokenDataIter)(unsafe.Pointer(pT)).FnMap)*24))).FiIter = iIter
		(*(*TFts5TokenDataMap)(unsafe.Pointer((*TFts5TokenDataIter)(unsafe.Pointer(pT)).FaMap + uintptr((*TFts5TokenDataIter)(unsafe.Pointer(pT)).FnMap)*24))).FnByte = nByte
		(*TFts5TokenDataIter)(unsafe.Pointer(pT)).FnMap = (*TFts5TokenDataIter)(unsafe.Pointer(pT)).FnMap + 1
	}
}

func _fts5TriCreate(tls *libc.TLS, pUnused uintptr, azArg uintptr, nArg int32, ppOut uintptr) (r int32) {
	var i, rc, v2 int32
	var pNew, zArg uintptr
	rc = SQLITE_OK
	pNew = uintptr(0)
	_ = pUnused
	if nArg%2 != 0 {
		rc = int32(SQLITE_ERROR)
	} else {
		pNew = Xsqlite3_malloc64(tls, uint64(8))
		if pNew == 0 {
			rc = int32(SQLITE_NOMEM)
		} else {
			(*TTrigramTokenizer)(unsafe.Pointer(pNew)).FbFold = int32(1)
			(*TTrigramTokenizer)(unsafe.Pointer(pNew)).FiFoldParam = 0
			i = 0
			for {
				if !(rc == SQLITE_OK && i < nArg) {
					break
				}
				zArg = *(*uintptr)(unsafe.Pointer(azArg + uintptr(i+1)*8))
				if 0 == Xsqlite3_stricmp(tls, *(*uintptr)(unsafe.Pointer(azArg + uintptr(i)*8)), __ccgo_ts+43331) {
					if int32(*(*int8)(unsafe.Pointer(zArg))) != 48 && int32(*(*int8)(unsafe.Pointer(zArg))) != 49 || *(*int8)(unsafe.Pointer(zArg + 1)) != 0 {
						rc = int32(SQLITE_ERROR)
					} else {
						(*TTrigramTokenizer)(unsafe.Pointer(pNew)).FbFold = libc.BoolInt32(int32(*(*int8)(unsafe.Pointer(zArg))) == 48)
					}
				} else {
					if 0 == Xsqlite3_stricmp(tls, *(*uintptr)(unsafe.Pointer(azArg + uintptr(i)*8)), __ccgo_ts+43017) {
						if int32(*(*int8)(unsafe.Pointer(zArg))) != 48 && int32(*(*int8)(unsafe.Pointer(zArg))) != 49 && int32(*(*int8)(unsafe.Pointer(zArg))) != 50 || *(*int8)(unsafe.Pointer(zArg + 1)) != 0 {
							rc = int32(SQLITE_ERROR)
						} else {
							if int32(*(*int8)(unsafe.Pointer(zArg))) != 48 {
								v2 = int32(2)
							} else {
								v2 = 0
							}
							(*TTrigramTokenizer)(unsafe.Pointer(pNew)).FiFoldParam = v2
						}
					} else {
						rc = int32(SQLITE_ERROR)
					}
				}
				goto _1
			_1:
				;
				i = i + 2
			}
			if (*TTrigramTokenizer)(unsafe.Pointer(pNew)).FiFoldParam != 0 && (*TTrigramTokenizer)(unsafe.Pointer(pNew)).FbFold == 0 {
				rc = int32(SQLITE_ERROR)
			}
			if rc != SQLITE_OK {
				_fts5TriDelete(tls, pNew)
				pNew = uintptr(0)
			}
		}
	}
	*(*uintptr)(unsafe.Pointer(ppOut)) = pNew
	return rc
}

func _fts5UnicodeAddExceptions(tls *libc.TLS, p uintptr, z uintptr, bTokenChars int32) (r int32) {
	var aNew, zCsr, zTerm, v1 uintptr
	var bToken, i, n, nNew, rc int32
	var iCode Tu32
	rc = SQLITE_OK
	n = int32(libc.Xstrlen(tls, z))
	if n > 0 {
		aNew = Xsqlite3_realloc64(tls, (*TUnicode61Tokenizer)(unsafe.Pointer(p)).FaiException, uint64(n+(*TUnicode61Tokenizer)(unsafe.Pointer(p)).FnException)*4)
		if aNew != 0 {
			nNew = (*TUnicode61Tokenizer)(unsafe.Pointer(p)).FnException
			zCsr = z
			zTerm = z + uintptr(n)
			for zCsr < zTerm {
				v1 = zCsr
				zCsr = zCsr + 1
				iCode = uint32(*(*uint8)(unsafe.Pointer(v1)))
				if iCode >= 192 {
					iCode = uint32(_fts5Utf8Trans1[iCode-192])
					for zCsr < zTerm && int32(*(*uint8)(unsafe.Pointer(zCsr)))&192 == 128 {
						v1 = zCsr
						zCsr = zCsr + 1
						iCode = iCode<<int32(6) + uint32(int32(63)&int32(*(*uint8)(unsafe.Pointer(v1))))
					}
					if iCode < 128 || iCode&4294965248 == 55296 || iCode&4294967294 == 65534 {
						iCode = uint32(0xFFFD)
					}
				}
				if iCode < 128 {
					*(*uint8)(unsafe.Pointer(p + uintptr(iCode))) = uint8(bTokenChars)
				} else {
					bToken = int32(*(*uint8)(unsafe.Pointer(p + 160 + uintptr(_sqlite3Fts5UnicodeCategory(tls, iCode)))))
					if bToken != bTokenChars && _sqlite3Fts5UnicodeIsdiacritic(tls, int32(iCode)) == 0 {
						i = 0
						for {
							if !(i < nNew) {
								break
							}
							if uint32(*(*int32)(unsafe.Pointer(aNew + uintptr(i)*4))) > iCode {
								break
							}
							goto _3
						_3:
							;
							i = i + 1
						}
						libc.Xmemmove(tls, aNew+uintptr(i+1)*4, aNew+uintptr(i)*4, uint64(nNew-i)*4)
						*(*int32)(unsafe.Pointer(aNew + uintptr(i)*4)) = int32(iCode)
						nNew = nNew + 1
					}
				}
			}
			(*TUnicode61Tokenizer)(unsafe.Pointer(p)).FaiException = aNew
			(*TUnicode61Tokenizer)(unsafe.Pointer(p)).FnException = nNew
		} else {
			rc = int32(SQLITE_NOMEM)
		}
	}
	return rc
}

func _fts5UnicodeCreate(tls *libc.TLS, pUnused uintptr, azArg uintptr, nArg int32, ppOut uintptr) (r int32) {
	var i, rc int32
	var p, zArg, zCat uintptr
	rc = SQLITE_OK
	p = uintptr(0)
	_ = pUnused
	if nArg%2 != 0 {
		rc = int32(SQLITE_ERROR)
	} else {
		p = Xsqlite3_malloc64(tls, uint64(192))
		if p != 0 {
			zCat = __ccgo_ts + 42997
			*(*[192]byte)(unsafe.Pointer(p)) = [192]byte{}
			(*TUnicode61Tokenizer)(unsafe.Pointer(p)).FeRemoveDiacritic = int32(FTS5_REMOVE_DIACRITICS_SIMPLE)
			(*TUnicode61Tokenizer)(unsafe.Pointer(p)).FnFold = int32(64)
			(*TUnicode61Tokenizer)(unsafe.Pointer(p)).FaFold = Xsqlite3_malloc64(tls, uint64((*TUnicode61Tokenizer)(unsafe.Pointer(p)).FnFold)*1)
			if (*TUnicode61Tokenizer)(unsafe.Pointer(p)).FaFold == 0 {
				rc = int32(SQLITE_NOMEM)
			}
			i = 0
			for {
				if !(rc == SQLITE_OK && i < nArg) {
					break
				}
				if 0 == Xsqlite3_stricmp(tls, *(*uintptr)(unsafe.Pointer(azArg + uintptr(i)*8)), __ccgo_ts+43006) {
					zCat = *(*uintptr)(unsafe.Pointer(azArg + uintptr(i+1)*8))
				}
				goto _1
			_1:
				;
				i = i + 2
			}
			if rc == SQLITE_OK {
				rc = _unicodeSetCategories(tls, p, zCat)
			}
			i = 0
			for {
				if !(rc == SQLITE_OK && i < nArg) {
					break
				}
				zArg = *(*uintptr)(unsafe.Pointer(azArg + uintptr(i+1)*8))
				if 0 == Xsqlite3_stricmp(tls, *(*uintptr)(unsafe.Pointer(azArg + uintptr(i)*8)), __ccgo_ts+43017) {
					if int32(*(*int8)(unsafe.Pointer(zArg))) != 48 && int32(*(*int8)(unsafe.Pointer(zArg))) != 49 && int32(*(*int8)(unsafe.Pointer(zArg))) != 50 || *(*int8)(unsafe.Pointer(zArg + 1)) != 0 {
						rc = int32(SQLITE_ERROR)
					} else {
						(*TUnicode61Tokenizer)(unsafe.Pointer(p)).FeRemoveDiacritic = int32(*(*int8)(unsafe.Pointer(zArg))) - 48
					}
				} else {
					if 0 == Xsqlite3_stricmp(tls, *(*uintptr)(unsafe.Pointer(azArg + uintptr(i)*8)), __ccgo_ts+42975) {
						rc = _fts5UnicodeAddExceptions(tls, p, zArg, int32(1))
					} else {
						if 0 == Xsqlite3_stricmp(tls, *(*uintptr)(unsafe.Pointer(azArg + uintptr(i)*8)), __ccgo_ts+42986) {
							rc = _fts5UnicodeAddExceptions(tls, p, zArg, 0)
						} else {
							if 0 == Xsqlite3_stricmp(tls, *(*uintptr)(unsafe.Pointer(azArg + uintptr(i)*8)), __ccgo_ts+43006) {
							} else {
								rc = int32(SQLITE_ERROR)
							}
						}
					}
				}
				goto _2
			_2:
				;
				i = i + 2
			}
		} else {
			rc = int32(SQLITE_NOMEM)
		}
		if rc != SQLITE_OK {
			_fts5UnicodeDelete(tls, p)
			p = uintptr(0)
		}
		*(*uintptr)(unsafe.Pointer(ppOut)) = p
	}
	return rc
}

func _fts5UnicodeIsAlnum(tls *libc.TLS, p uintptr, iCode int32) (r int32) {
	return int32(*(*uint8)(unsafe.Pointer(p + 160 + uintptr(_sqlite3Fts5UnicodeCategory(tls, uint32(iCode)))))) ^ _fts5UnicodeIsException(tls, p, iCode)
}

func _fts5UnicodeTokenize(tls *libc.TLS, pTokenizer uintptr, pCtx uintptr, iUnused int32, pText uintptr, nText int32, __ccgo_fp_xToken uintptr) (r int32) {
	var a, aFold, p, pEnd, zCsr, zOut, zTerm, v3 uintptr
	var iCode Tu32
	var ie, is, nFold, rc, v7 int32
	p = pTokenizer
	rc = SQLITE_OK
	a = p
	zTerm = pText + uintptr(nText)
	zCsr = pText
	aFold = (*TUnicode61Tokenizer)(unsafe.Pointer(p)).FaFold
	nFold = (*TUnicode61Tokenizer)(unsafe.Pointer(p)).FnFold
	pEnd = aFold + uintptr(nFold-6)
	_ = iUnused
_2:
	;
	if !(rc == SQLITE_OK) {
		goto _1
	}
	zOut = aFold
	for int32(1) != 0 {
		if zCsr >= zTerm {
			goto tokenize_done
		}
		if int32(*(*uint8)(unsafe.Pointer(zCsr)))&128 != 0 {
			is = int32(int64(zCsr) - int64(pText))
			v3 = zCsr
			zCsr = zCsr + 1
			iCode = uint32(*(*uint8)(unsafe.Pointer(v3)))
			if iCode >= 192 {
				iCode = uint32(_fts5Utf8Trans1[iCode-192])
				for zCsr < zTerm && int32(*(*uint8)(unsafe.Pointer(zCsr)))&192 == 128 {
					v3 = zCsr
					zCsr = zCsr + 1
					iCode = iCode<<int32(6) + uint32(int32(63)&int32(*(*uint8)(unsafe.Pointer(v3))))
				}
				if iCode < 128 || iCode&4294965248 == 55296 || iCode&4294967294 == 65534 {
					iCode = uint32(0xFFFD)
				}
			}
			if _fts5UnicodeIsAlnum(tls, p, int32(iCode)) != 0 {
				goto non_ascii_tokenchar
			}
		} else {
			if *(*uint8)(unsafe.Pointer(a + uintptr(*(*uint8)(unsafe.Pointer(zCsr))))) != 0 {
				is = int32(int64(zCsr) - int64(pText))
				goto ascii_tokenchar
			}
			zCsr = zCsr + 1
		}
	}
_6:
	;
	if !(zCsr < zTerm) {
		goto _5
	}
	if zOut > pEnd {
		aFold = Xsqlite3_malloc64(tls, uint64(int64(nFold)*2))
		if aFold == 0 {
			rc = int32(SQLITE_NOMEM)
			goto tokenize_done
		}
		zOut = aFold + uintptr(int64(zOut)-int64((*TUnicode61Tokenizer)(unsafe.Pointer(p)).FaFold))
		libc.Xmemcpy(tls, aFold, (*TUnicode61Tokenizer)(unsafe.Pointer(p)).FaFold, uint64(nFold))
		Xsqlite3_free(tls, (*TUnicode61Tokenizer)(unsafe.Pointer(p)).FaFold)
		(*TUnicode61Tokenizer)(unsafe.Pointer(p)).FaFold = aFold
		v7 = nFold * int32(2)
		nFold = v7
		(*TUnicode61Tokenizer)(unsafe.Pointer(p)).FnFold = v7
		pEnd = aFold + uintptr(nFold-6)
	}
	if !(int32(*(*uint8)(unsafe.Pointer(zCsr)))&128 != 0) {
		goto _8
	}
	v3 = zCsr
	zCsr = zCsr + 1
	iCode = uint32(*(*uint8)(unsafe.Pointer(v3)))
	if iCode >= 192 {
		iCode = uint32(_fts5Utf8Trans1[iCode-192])
		for zCsr < zTerm && int32(*(*uint8)(unsafe.Pointer(zCsr)))&192 == 128 {
			v3 = zCsr
			zCsr = zCsr + 1
			iCode = iCode<<int32(6) + uint32(int32(63)&int32(*(*uint8)(unsafe.Pointer(v3))))
		}
		if iCode < 128 || iCode&4294965248 == 55296 || iCode&4294967294 == 65534 {
			iCode = uint32(0xFFFD)
		}
	}
	if !(_fts5UnicodeIsAlnum(tls, p, int32(iCode)) != 0 || _sqlite3Fts5UnicodeIsdiacritic(tls, int32(iCode)) != 0) {
		goto _12
	}
	goto non_ascii_tokenchar
non_ascii_tokenchar:
	;
	iCode = uint32(_sqlite3Fts5UnicodeFold(tls, int32(iCode), (*TUnicode61Tokenizer)(unsafe.Pointer(p)).FeRemoveDiacritic))
	if iCode != 0 {
		if iCode < 128 {
			v3 = zOut
			zOut = zOut + 1
			*(*int8)(unsafe.Pointer(v3)) = int8(uint8(iCode & uint32(255)))
		} else {
			if iCode < 2048 {
				v3 = zOut
				zOut = zOut + 1
				*(*int8)(unsafe.Pointer(v3)) = int8(int32(0xC0) + int32(uint8(iCode>>int32(6)&uint32(31))))
				v3 = zOut
				zOut = zOut + 1
				*(*int8)(unsafe.Pointer(v3)) = int8(int32(0x80) + int32(uint8(iCode&uint32(63))))
			} else {
				if iCode < 65536 {
					v3 = zOut
					zOut = zOut + 1
					*(*int8)(unsafe.Pointer(v3)) = int8(int32(0xE0) + int32(uint8(iCode>>int32(12)&uint32(15))))
					v3 = zOut
					zOut = zOut + 1
					*(*int8)(unsafe.Pointer(v3)) = int8(int32(0x80) + int32(uint8(iCode>>int32(6)&uint32(63))))
					v3 = zOut
					zOut = zOut + 1
					*(*int8)(unsafe.Pointer(v3)) = int8(int32(0x80) + int32(uint8(iCode&uint32(63))))
				} else {
					v3 = zOut
					zOut = zOut + 1
					*(*int8)(unsafe.Pointer(v3)) = int8(int32(0xF0) + int32(uint8(iCode>>int32(18)&uint32(7))))
					v3 = zOut
					zOut = zOut + 1
					*(*int8)(unsafe.Pointer(v3)) = int8(int32(0x80) + int32(uint8(iCode>>int32(12)&uint32(63))))
					v3 = zOut
					zOut = zOut + 1
					*(*int8)(unsafe.Pointer(v3)) = int8(int32(0x80) + int32(uint8(iCode>>int32(6)&uint32(63))))
					v3 = zOut
					zOut = zOut + 1
					*(*int8)(unsafe.Pointer(v3)) = int8(int32(0x80) + int32(uint8(iCode&uint32(63))))
				}
			}
		}
	}
	goto _13
_12:
	;
	goto _5
_13:
	;
	goto _9
_8:
	;
	if !(int32(*(*uint8)(unsafe.Pointer(a + uintptr(*(*uint8)(unsafe.Pointer(zCsr)))))) == 0) {
		goto _24
	}
	goto _5
	goto _25
_24:
	;
	goto ascii_tokenchar
ascii_tokenchar:
	;
	if int32(*(*uint8)(unsafe.Pointer(zCsr))) >= 65 && int32(*(*uint8)(unsafe.Pointer(zCsr))) <= 90 {
		v3 = zOut
		zOut = zOut + 1
		*(*int8)(unsafe.Pointer(v3)) = int8(int32(*(*uint8)(unsafe.Pointer(zCsr))) + 32)
	} else {
		v3 = zOut
		zOut = zOut + 1
		*(*int8)(unsafe.Pointer(v3)) = int8(*(*uint8)(unsafe.Pointer(zCsr)))
	}
	zCsr = zCsr + 1
_25:
	;
_9:
	;
	ie = int32(int64(zCsr) - int64(pText))
	goto _6
_5:
	;
	rc = (*(*func(*libc.TLS, uintptr, int32, uintptr, int32, int32, int32) int32)(unsafe.Pointer(&struct{ uintptr }{__ccgo_fp_xToken})))(tls, pCtx, 0, aFold, int32(int64(zOut)-int64(aFold)), is, ie)
	goto _2
_1:
	;
	goto tokenize_done
tokenize_done:
	;
	if rc == 101 {
		rc = SQLITE_OK
	}
	return rc
}

func _fts5WriteAppendRowid(tls *libc.TLS, p uintptr, pWriter uintptr, iRowid Ti64) {
	var pPage uintptr
	if (*TFts5Index)(unsafe.Pointer(p)).Frc == SQLITE_OK {
		pPage = pWriter + 8
		if (*TFts5PageWriter)(unsafe.Pointer(pPage)).Fbuf.Fn+(*TFts5PageWriter)(unsafe.Pointer(pPage)).Fpgidx.Fn >= (*TFts5Config)(unsafe.Pointer((*TFts5Index)(unsafe.Pointer(p)).FpConfig)).Fpgsz {
			_fts5WriteFlushLeaf(tls, p, pWriter)
		}
		if (*TFts5SegWriter)(unsafe.Pointer(pWriter)).FbFirstRowidInPage != 0 {
			_fts5PutU16(tls, (*TFts5PageWriter)(unsafe.Pointer(pPage)).Fbuf.Fp, uint16((*TFts5PageWriter)(unsafe.Pointer(pPage)).Fbuf.Fn))
			_fts5WriteDlidxAppend(tls, p, unsafe.Pointer(pWriter), iRowid)
		}
		if (*TFts5SegWriter)(unsafe.Pointer(pWriter)).FbFirstRowidInDoclist != 0 || (*TFts5SegWriter)(unsafe.Pointer(pWriter)).FbFirstRowidInPage != 0 {
			_sqlite3Fts5BufferAppendVarint(tls, unsafe.Pointer(p+60), unsafe.Pointer(pPage+8), iRowid)
		} else {
			_sqlite3Fts5BufferAppendVarint(tls, unsafe.Pointer(p+60), unsafe.Pointer(pPage+8), int64(uint64(int64(uint64(iRowid)))-uint64((*TFts5SegWriter)(unsafe.Pointer(pWriter)).FiPrevRowid)))
		}
		(*TFts5SegWriter)(unsafe.Pointer(pWriter)).FiPrevRowid = iRowid
		(*TFts5SegWriter)(unsafe.Pointer(pWriter)).FbFirstRowidInDoclist = uint8(0)
		(*TFts5SegWriter)(unsafe.Pointer(pWriter)).FbFirstRowidInPage = uint8(0)
	}
}

func _fts5WriteAppendTerm(tls *libc.TLS, p uintptr, pWriter uintptr, nTerm int32, pTerm uintptr) {
	var n, nMin, nPrefix, v1 int32
	var pPage, pPgidx uintptr
	pPage = pWriter + 8
	pPgidx = pWriter + 8 + 24
	if (*TFts5PageWriter)(unsafe.Pointer(pPage)).Fterm.Fn < nTerm {
		v1 = (*TFts5PageWriter)(unsafe.Pointer(pPage)).Fterm.Fn
	} else {
		v1 = nTerm
	}
	nMin = v1
	if (*TFts5PageWriter)(unsafe.Pointer(pPage)).Fbuf.Fn+(*TFts5Buffer)(unsafe.Pointer(pPgidx)).Fn+nTerm+2 >= (*TFts5Config)(unsafe.Pointer((*TFts5Index)(unsafe.Pointer(p)).FpConfig)).Fpgsz {
		if (*TFts5PageWriter)(unsafe.Pointer(pPage)).Fbuf.Fn > 4 {
			_fts5WriteFlushLeaf(tls, p, pWriter)
			if (*TFts5Index)(unsafe.Pointer(p)).Frc != SQLITE_OK {
				return
			}
		}
		if !(uint32((*TFts5Buffer)(unsafe.Pointer(pPage+8)).Fn)+uint32(nTerm+int32(20)) <= uint32((*TFts5Buffer)(unsafe.Pointer(pPage+8)).FnSpace)) {
			_sqlite3Fts5BufferSize(tls, unsafe.Pointer(p+60), unsafe.Pointer(pPage+8), uint32(nTerm+20+(*TFts5Buffer)(unsafe.Pointer(pPage+8)).Fn))
		}
	}
	*(*int32)(unsafe.Pointer(pPgidx + 8)) += _sqlite3Fts5PutVarint(tls, unsafe.Pointer((*TFts5Buffer)(unsafe.Pointer(pPgidx)).Fp+uintptr((*TFts5Buffer)(unsafe.Pointer(pPgidx)).Fn)), uint64((*TFts5PageWriter)(unsafe.Pointer(pPage)).Fbuf.Fn-(*TFts5PageWriter)(unsafe.Pointer(pPage)).FiPrevPgidx))
	(*TFts5PageWriter)(unsafe.Pointer(pPage)).FiPrevPgidx = (*TFts5PageWriter)(unsafe.Pointer(pPage)).Fbuf.Fn
	if (*TFts5SegWriter)(unsafe.Pointer(pWriter)).FbFirstTermInPage != 0 {
		nPrefix = 0
		if (*TFts5PageWriter)(unsafe.Pointer(pPage)).Fpgno != 1 {
			n = nTerm
			if (*TFts5PageWriter)(unsafe.Pointer(pPage)).Fterm.Fn != 0 {
				n = int32(1) + _fts5PrefixCompress(tls, nMin, (*TFts5PageWriter)(unsafe.Pointer(pPage)).Fterm.Fp, pTerm)
			}
			_fts5WriteBtreeTerm(tls, p, pWriter, n, pTerm)
			if (*TFts5Index)(unsafe.Pointer(p)).Frc != SQLITE_OK {
				return
			}
			pPage = pWriter + 8
		}
	} else {
		nPrefix = _fts5PrefixCompress(tls, nMin, (*TFts5PageWriter)(unsafe.Pointer(pPage)).Fterm.Fp, pTerm)
		_sqlite3Fts5BufferAppendVarint(tls, unsafe.Pointer(p+60), unsafe.Pointer(pPage+8), int64(nPrefix))
	}
	_sqlite3Fts5BufferAppendVarint(tls, unsafe.Pointer(p+60), unsafe.Pointer(pPage+8), int64(nTerm)-int64(nPrefix))
	_sqlite3Fts5BufferAppendBlob(tls, unsafe.Pointer(p+60), pPage+8, uint32(nTerm-nPrefix), pTerm+uintptr(nPrefix))
	_sqlite3Fts5BufferSet(tls, unsafe.Pointer(p+60), pPage+40, nTerm, pTerm)
	(*TFts5SegWriter)(unsafe.Pointer(pWriter)).FbFirstTermInPage = uint8(0)
	(*TFts5SegWriter)(unsafe.Pointer(pWriter)).FbFirstRowidInPage = uint8(0)
	(*TFts5SegWriter)(unsafe.Pointer(pWriter)).FbFirstRowidInDoclist = uint8(1)
	(*(*TFts5DlidxWriter)(unsafe.Pointer((*TFts5SegWriter)(unsafe.Pointer(pWriter)).FaDlidx))).Fpgno = (*TFts5PageWriter)(unsafe.Pointer(pPage)).Fpgno
}

func _fts5WriteFlushLeaf(tls *libc.TLS, p uintptr, pWriter uintptr) {
	var iRowid Ti64
	var pPage uintptr
	pPage = pWriter + 8
	_fts5PutU16(tls, (*TFts5PageWriter)(unsafe.Pointer(pPage)).Fbuf.Fp+2, uint16((*TFts5PageWriter)(unsafe.Pointer(pPage)).Fbuf.Fn))
	if (*TFts5SegWriter)(unsafe.Pointer(pWriter)).FbFirstTermInPage != 0 {
		_fts5WriteBtreeNoTerm(tls, p, pWriter)
	} else {
		_sqlite3Fts5BufferAppendBlob(tls, unsafe.Pointer(p+60), pPage+8, uint32((*TFts5PageWriter)(unsafe.Pointer(pPage)).Fpgidx.Fn), (*TFts5PageWriter)(unsafe.Pointer(pPage)).Fpgidx.Fp)
	}
	iRowid = int64((*TFts5SegWriter)(unsafe.Pointer(pWriter)).FiSegid)<<int32(37) + int64(0) + int64(0) + int64((*TFts5PageWriter)(unsafe.Pointer(pPage)).Fpgno)
	_fts5DataWrite(tls, p, iRowid, (*TFts5PageWriter)(unsafe.Pointer(pPage)).Fbuf.Fp, (*TFts5PageWriter)(unsafe.Pointer(pPage)).Fbuf.Fn)
	_sqlite3Fts5BufferZero(tls, unsafe.Pointer(pPage+8))
	_sqlite3Fts5BufferZero(tls, unsafe.Pointer(pPage+24))
	_sqlite3Fts5BufferAppendBlob(tls, unsafe.Pointer(p+60), pPage+8, uint32(4), uintptr(unsafe.Pointer(&_zero)))
	(*TFts5PageWriter)(unsafe.Pointer(pPage)).FiPrevPgidx = 0
	(*TFts5PageWriter)(unsafe.Pointer(pPage)).Fpgno = (*TFts5PageWriter)(unsafe.Pointer(pPage)).Fpgno + 1
	(*TFts5SegWriter)(unsafe.Pointer(pWriter)).FnLeafWritten = (*TFts5SegWriter)(unsafe.Pointer(pWriter)).FnLeafWritten + 1
	(*TFts5SegWriter)(unsafe.Pointer(pWriter)).FbFirstTermInPage = uint8(1)
	(*TFts5SegWriter)(unsafe.Pointer(pWriter)).FbFirstRowidInPage = uint8(1)
}

func _fts5_remove_diacritic(tls *libc.TLS, c int32, bComplex int32) (r int32) {
	var aChar [126]uint8
	var aDia [126]uint16
	var iHi, iLo, iRes, iTest, v1 int32
	var key uint32
	aDia = [126]uint16{0, 1797, 1848, 1859, 1891, 1928, 1940, 1995, 2024, 2040, 2060, 2110, 2168, 2206, 2264, 2286, 2344, 2383, 2472, 2488, 2516, 2596, 2668, 2732, 2782, 2842, 2894, 2954, 2984, 3000, 3028, 3336, 3456, 3696, 3712, 3728, 3744, 3766, 3832, 3896, 3912, 3928, 3944, 3968, 4008, 4040, 4056, 4106, 4138, 4170, 4202, 4234, 4266, 4296, 4312, 4344, 4408, 4424, 4442, 4472, 4488, 4504, 6148, 6198, 6264, 6280, 6360, 6429, 6505, 6529, 61448, 61468, 61512, 61534, 61592, 61610, 61642, 61672, 61688, 61704, 61726, 61784, 61800, 61816, 61836, 61880, 61896, 61914, 61948, 61998, 62062, 62122, 62154, 62184, 62200, 62218, 62252, 62302, 62364, 62410, 62442, 62478, 62536, 62554, 62584, 62604, 62640, 62648, 62656, 62664, 62730, 62766, 62830, 62890, 62924, 62974, 63032, 63050, 63082, 63118, 63182, 63242, 63274, 63310, 63368, 63390}
	aChar = [126]uint8{1: uint8('a'), 2: uint8('c'), 3: uint8('e'), 4: uint8('i'), 5: uint8('n'), 6: uint8('o'), 7: uint8('u'), 8: uint8('y'), 9: uint8('y'), 10: uint8('a'), 11: uint8('c'), 12: uint8('d'), 13: uint8('e'), 14: uint8('e'), 15: uint8('g'), 16: uint8('h'), 17: uint8('i'), 18: uint8('j'), 19: uint8('k'), 20: uint8('l'), 21: uint8('n'), 22: uint8('o'), 23: uint8('r'), 24: uint8('s'), 25: uint8('t'), 26: uint8('u'), 27: uint8('u'), 28: uint8('w'), 29: uint8('y'), 30: uint8('z'), 31: uint8('o'), 32: uint8('u'), 33: uint8('a'), 34: uint8('i'), 35: uint8('o'), 36: uint8('u'), 37: uint8(245), 38: uint8(225), 39: uint8('g'), 40: uint8('k'), 41: uint8('o'), 42: uint8(239), 43: uint8('j'), 44: uint8('g'), 45: uint8('n'), 46: uint8(225), 47: uint8('a'), 48: uint8('e'), 49: uint8('i'), 50: uint8('o'), 51: uint8('r'), 52: uint8('u'), 53: uint8('s'), 54: uint8('t'), 55: uint8('h'), 56: uint8('a'), 57: uint8('e'), 58: uint8(239), 59: uint8('o'), 60: uint8(239), 61: uint8('y'), 70: uint8('a'), 71: uint8('b'), 72: uint8(227), 73: uint8('d'), 74: uint8('d'), 75: uint8(229), 76: uint8('e'), 77: uint8(229), 78: uint8('f'), 79: uint8('g'), 80: uint8('h'), 81: uint8('h'), 82: uint8('i'), 83: uint8(233), 84: uint8('k'), 85: uint8('l'), 86: uint8(236), 87: uint8('l'), 88: uint8('m'), 89: uint8('n'), 90: uint8(239), 91: uint8('p'), 92: uint8('r'), 93: uint8(242), 94: uint8('r'), 95: uint8('s'), 96: uint8(243), 97: uint8('t'), 98: uint8('u'), 99: uint8(245), 100: uint8('v'), 101: uint8('w'), 102: uint8('w'), 103: uint8('x'), 104: uint8('y'), 105: uint8('z'), 106: uint8('h'), 107: uint8('t'), 108: uint8('w'), 109: uint8('y'), 110: uint8('a'), 111: uint8(225), 112: uint8(225), 113: uint8(225), 114: uint8('e'), 115: uint8(229), 116: uint8(229), 117: uint8('i'), 118: uint8('o'), 119: uint8(239), 120: uint8(239), 121: uint8(239), 122: uint8('u'), 123: uint8(245), 124: uint8(245), 125: uint8('y')}
	key = uint32(c)<<3 | 7
	iRes = 0
	iHi = int32(uint64(252)/uint64(2) - uint64(1))
	iLo = 0
	for iHi >= iLo {
		iTest = (iHi + iLo) / 2
		if key >= uint32(aDia[iTest]) {
			iRes = iTest
			iLo = iTest + 1
		} else {
			iHi = iTest - 1
		}
	}
	if bComplex == 0 && int32(aChar[iRes])&128 != 0 {
		return c
	}
	if c > int32(aDia[iRes])>>3+int32(aDia[iRes])&7 {
		v1 = c
	} else {
		v1 = int32(aChar[iRes]) & 127
	}
	return v1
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
		if libc.Xmemcmp(tls, page1+21, __ccgo_ts+5216, uint64(3)) != 0 {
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

func _memdbOpen(tls *libc.TLS, pVfs uintptr, zName uintptr, pFd uintptr, flags int32, pOutFlags uintptr) (r int32) {
	var apNew, p, pFile, pVfsMutex, v3 uintptr
	var i, szName, v2 int32
	pFile = pFd
	p = uintptr(0)
	_ = pVfs
	*(*[24]byte)(unsafe.Pointer(pFile)) = [24]byte{}
	szName = _sqlite3Strlen30(tls, zName)
	if szName > 1 && (int32(*(*int8)(unsafe.Pointer(zName))) == 47 || int32(*(*int8)(unsafe.Pointer(zName))) == 92) {
		pVfsMutex = _sqlite3MutexAlloc(tls, int32(SQLITE_MUTEX_STATIC_VFS1))
		Xsqlite3_mutex_enter(tls, pVfsMutex)
		i = 0
		for {
			if !(i < _memdb_g.FnMemStore) {
				break
			}
			if libc.Xstrcmp(tls, (*TMemStore)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(_memdb_g.FapMemStore + uintptr(i)*8)))).FzFName, zName) == 0 {
				p = *(*uintptr)(unsafe.Pointer(_memdb_g.FapMemStore + uintptr(i)*8))
				break
			}
			goto _1
		_1:
			;
			i = i + 1
		}
		if p == 0 {
			p = _sqlite3Malloc(tls, uint64(72)+uint64(int64(szName))+3)
			if p == 0 {
				Xsqlite3_mutex_leave(tls, pVfsMutex)
				return int32(SQLITE_NOMEM)
			}
			apNew = _sqlite3Realloc(tls, _memdb_g.FapMemStore, uint64(8)*uint64(int64(1)+int64(_memdb_g.FnMemStore)))
			if apNew == 0 {
				Xsqlite3_free(tls, p)
				Xsqlite3_mutex_leave(tls, pVfsMutex)
				return int32(SQLITE_NOMEM)
			}
			v3 = uintptr(unsafe.Pointer(&_memdb_g))
			v2 = *(*int32)(unsafe.Pointer(v3))
			*(*int32)(unsafe.Pointer(v3)) = *(*int32)(unsafe.Pointer(v3)) + 1
			*(*uintptr)(unsafe.Pointer(apNew + uintptr(v2)*8)) = p
			_memdb_g.FapMemStore = apNew
			*(*[72]byte)(unsafe.Pointer(p)) = [72]byte{}
			(*TMemStore)(unsafe.Pointer(p)).FmFlags = uint32(3)
			(*TMemStore)(unsafe.Pointer(p)).FszMax = _sqlite3Config.FmxMemdbSize
			(*TMemStore)(unsafe.Pointer(p)).FzFName = p + 1*72
			libc.Xmemcpy(tls, (*TMemStore)(unsafe.Pointer(p)).FzFName, zName, uint64(szName+1))
			(*TMemStore)(unsafe.Pointer(p)).FpMutex = Xsqlite3_mutex_alloc(tls, SQLITE_MUTEX_FAST)
			if (*TMemStore)(unsafe.Pointer(p)).FpMutex == 0 {
				_memdb_g.FnMemStore = _memdb_g.FnMemStore - 1
				Xsqlite3_free(tls, p)
				Xsqlite3_mutex_leave(tls, pVfsMutex)
				return int32(SQLITE_NOMEM)
			}
			(*TMemStore)(unsafe.Pointer(p)).FnRef = int32(1)
			_memdbEnter(tls, p)
		} else {
			_memdbEnter(tls, p)
			(*TMemStore)(unsafe.Pointer(p)).FnRef = (*TMemStore)(unsafe.Pointer(p)).FnRef + 1
		}
		Xsqlite3_mutex_leave(tls, pVfsMutex)
	} else {
		p = _sqlite3Malloc(tls, uint64(72))
		if p == 0 {
			return int32(SQLITE_NOMEM)
		}
		*(*[72]byte)(unsafe.Pointer(p)) = [72]byte{}
		(*TMemStore)(unsafe.Pointer(p)).FmFlags = uint32(3)
		(*TMemStore)(unsafe.Pointer(p)).FszMax = _sqlite3Config.FmxMemdbSize
	}
	(*TMemFile)(unsafe.Pointer(pFile)).FpStore = p
	if pOutFlags != 0 {
		*(*int32)(unsafe.Pointer(pOutFlags)) = flags | 128
	}
	(*Tsqlite3_file)(unsafe.Pointer(pFd)).FpMethods = uintptr(unsafe.Pointer(&_memdb_io_methods))
	_memdbLeave(tls, p)
	return SQLITE_OK
}

func _memdbRead(tls *libc.TLS, pFile uintptr, zBuf uintptr, iAmt int32, iOfst Tsqlite_int64) (r int32) {
	var p uintptr
	p = (*TMemFile)(unsafe.Pointer(pFile)).FpStore
	_memdbEnter(tls, p)
	if iOfst+int64(iAmt) > (*TMemStore)(unsafe.Pointer(p)).Fsz {
		libc.Xmemset(tls, zBuf, 0, uint64(iAmt))
		if iOfst < (*TMemStore)(unsafe.Pointer(p)).Fsz {
			libc.Xmemcpy(tls, zBuf, (*TMemStore)(unsafe.Pointer(p)).FaData+uintptr(iOfst), uint64((*TMemStore)(unsafe.Pointer(p)).Fsz-iOfst))
		}
		_memdbLeave(tls, p)
		return int32(522)
	}
	libc.Xmemcpy(tls, zBuf, (*TMemStore)(unsafe.Pointer(p)).FaData+uintptr(iOfst), uint64(iAmt))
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
			libc.Xmemset(tls, (*TMemStore)(unsafe.Pointer(p)).FaData+uintptr((*TMemStore)(unsafe.Pointer(p)).Fsz), 0, uint64(iOfst-(*TMemStore)(unsafe.Pointer(p)).Fsz))
		}
		(*TMemStore)(unsafe.Pointer(p)).Fsz = iOfst + int64(iAmt)
	}
	libc.Xmemcpy(tls, (*TMemStore)(unsafe.Pointer(p)).FaData+uintptr(iOfst), z, uint64(iAmt))
	_memdbLeave(tls, p)
	return SQLITE_OK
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

func _pagerWriteLargeSector(tls *libc.TLS, pPg uintptr) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var ii, nPage, needSync, rc int32
	var nPageCount, nPagePerSector, pg, pg1 TPgno
	var pPage1, pPager, v1 uintptr
	var _ uintptr
	rc = SQLITE_OK
	nPage = 0
	needSync = 0
	pPager = (*TPgHdr)(unsafe.Pointer(pPg)).FpPager
	nPagePerSector = uint32(int64((*TPager)(unsafe.Pointer(pPager)).FsectorSize) / (*TPager)(unsafe.Pointer(pPager)).FpageSize)
	v1 = pPager + 25
	*(*Tu8)(unsafe.Pointer(v1)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v1))) | int32(4))
	pg1 = ((*TPgHdr)(unsafe.Pointer(pPg)).Fpgno-1) & ^(nPagePerSector-uint32(1)) + 1
	nPageCount = (*TPager)(unsafe.Pointer(pPager)).FdbSize
	if (*TPgHdr)(unsafe.Pointer(pPg)).Fpgno > nPageCount {
		nPage = int32((*TPgHdr)(unsafe.Pointer(pPg)).Fpgno - pg1 + 1)
	} else {
		if pg1+nPagePerSector-1 > nPageCount {
			nPage = int32(nPageCount + 1 - pg1)
		} else {
			nPage = int32(nPagePerSector)
		}
	}
	ii = 0
	for {
		if !(ii < nPage && rc == SQLITE_OK) {
			break
		}
		pg = pg1 + uint32(ii)
		if pg == (*TPgHdr)(unsafe.Pointer(pPg)).Fpgno || !(_sqlite3BitvecTest(tls, (*TPager)(unsafe.Pointer(pPager)).FpInJournal, pg) != 0) {
			if pg != (*TPager)(unsafe.Pointer(pPager)).FlckPgno {
				rc = _sqlite3PagerGet(tls, pPager, pg, bp, 0)
				if rc == SQLITE_OK {
					rc = _pager_write(tls, *(*uintptr)(unsafe.Pointer(bp)))
					if int32((*TPgHdr)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp)))).Fflags)&8 != 0 {
						needSync = int32(1)
					}
					_sqlite3PagerUnrefNotNull(tls, *(*uintptr)(unsafe.Pointer(bp)))
				}
			}
		} else {
			v1 = _sqlite3PagerLookup(tls, pPager, pg)
			*(*uintptr)(unsafe.Pointer(bp)) = v1
			if v1 != 0 {
				if int32((*TPgHdr)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp)))).Fflags)&8 != 0 {
					needSync = int32(1)
				}
				_sqlite3PagerUnrefNotNull(tls, *(*uintptr)(unsafe.Pointer(bp)))
			}
		}
		goto _2
	_2:
		;
		ii = ii + 1
	}
	if rc == SQLITE_OK && needSync != 0 {
		ii = 0
		for {
			if !(ii < nPage) {
				break
			}
			pPage1 = _sqlite3PagerLookup(tls, pPager, pg1+uint32(ii))
			if pPage1 != 0 {
				v1 = pPage1 + 52
				*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) | int32(8))
				_sqlite3PagerUnrefNotNull(tls, pPage1)
			}
			goto _4
		_4:
			;
			ii = ii + 1
		}
	}
	v1 = pPager + 25
	*(*Tu8)(unsafe.Pointer(v1)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v1))) & int32(-5))
	return rc
}

func _pager_write(tls *libc.TLS, pPg uintptr) (r int32) {
	var pPager, v1 uintptr
	var rc int32
	pPager = (*TPgHdr)(unsafe.Pointer(pPg)).FpPager
	rc = SQLITE_OK
	if int32((*TPager)(unsafe.Pointer(pPager)).FeState) == 2 {
		rc = _pager_open_journal(tls, pPager)
		if rc != SQLITE_OK {
			return rc
		}
	}
	_sqlite3PcacheMakeDirty(tls, pPg)
	if (*TPager)(unsafe.Pointer(pPager)).FpInJournal != 0 && _sqlite3BitvecTestNotNull(tls, (*TPager)(unsafe.Pointer(pPager)).FpInJournal, (*TPgHdr)(unsafe.Pointer(pPg)).Fpgno) == 0 {
		if (*TPgHdr)(unsafe.Pointer(pPg)).Fpgno <= (*TPager)(unsafe.Pointer(pPager)).FdbOrigSize {
			rc = _pagerAddPageToRollbackJournal(tls, pPg)
			if rc != SQLITE_OK {
				return rc
			}
		} else {
			if int32((*TPager)(unsafe.Pointer(pPager)).FeState) != 4 {
				v1 = pPg + 52
				*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) | int32(8))
			}
		}
	}
	v1 = pPg + 52
	*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) | int32(4))
	if (*TPager)(unsafe.Pointer(pPager)).FnSavepoint > 0 {
		rc = _subjournalPageIfRequired(tls, pPg)
	}
	if (*TPager)(unsafe.Pointer(pPager)).FdbSize < (*TPgHdr)(unsafe.Pointer(pPg)).Fpgno {
		(*TPager)(unsafe.Pointer(pPager)).FdbSize = (*TPgHdr)(unsafe.Pointer(pPg)).Fpgno
	}
	return rc
}

func _saveCursorKey(tls *libc.TLS, pCur uintptr) (r int32) {
	var pKey uintptr
	var rc int32
	rc = SQLITE_OK
	if (*TBtCursor)(unsafe.Pointer(pCur)).FcurIntKey != 0 {
		(*TBtCursor)(unsafe.Pointer(pCur)).FnKey = _sqlite3BtreeIntegerKey(tls, pCur)
	} else {
		(*TBtCursor)(unsafe.Pointer(pCur)).FnKey = int64(_sqlite3BtreePayloadSize(tls, pCur))
		pKey = _sqlite3Malloc(tls, uint64((*TBtCursor)(unsafe.Pointer(pCur)).FnKey+9+8))
		if pKey != 0 {
			rc = _sqlite3BtreePayload(tls, pCur, uint32(0), uint32(int32((*TBtCursor)(unsafe.Pointer(pCur)).FnKey)), pKey)
			if rc == SQLITE_OK {
				libc.Xmemset(tls, pKey+uintptr((*TBtCursor)(unsafe.Pointer(pCur)).FnKey), 0, uint64(17))
				(*TBtCursor)(unsafe.Pointer(pCur)).FpKey = pKey
			} else {
				Xsqlite3_free(tls, pKey)
			}
		} else {
			rc = int32(SQLITE_NOMEM)
		}
	}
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

func _sqlite3Fts5AuxInit(tls *libc.TLS, pApi uintptr) (r int32) {
	var aBuiltin [4]struct {
		FzFunc     uintptr
		FpUserData uintptr
		FxFunc     Tfts5_extension_function
		FxDestroy  uintptr
	}
	var i, rc int32
	aBuiltin = [4]struct {
		FzFunc     uintptr
		FpUserData uintptr
		FxFunc     Tfts5_extension_function
		FxDestroy  uintptr
	}{0: {FzFunc: __ccgo_ts + 38509, FxFunc: __ccgo_fp(_fts5SnippetFunction)}, 1: {FzFunc: __ccgo_ts + 38517, FxFunc: __ccgo_fp(_fts5HighlightFunction)}, 2: {FzFunc: __ccgo_ts + 38527, FxFunc: __ccgo_fp(_fts5Bm25Function)}, 3: {FzFunc: __ccgo_ts + 38532, FxFunc: __ccgo_fp(_fts5GetLocaleFunction)}}
	rc = SQLITE_OK
	i = 0
	for {
		if !(rc == SQLITE_OK && i < int32(uint64(128)/uint64(32))) {
			break
		}
		rc = (*(*func(*libc.TLS, uintptr, uintptr, uintptr, Tfts5_extension_function, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tfts5_api)(unsafe.Pointer(pApi)).FxCreateFunction})))(tls, pApi, aBuiltin[i].FzFunc, aBuiltin[i].FpUserData, aBuiltin[i].FxFunc, aBuiltin[i].FxDestroy)
		goto _1
	_1:
		;
		i = i + 1
	}
	return rc
}

func _sqlite3Fts5IndexIterWriteTokendata(tls *libc.TLS, pIndexIter uintptr, pToken uintptr, nToken int32, iRowid Ti64, iCol int32, iOff int32) (r int32) {
	var iPos Ti64
	var ii int32
	var p, pIter, pT, pTerm uintptr
	pIter = pIndexIter
	pT = (*TFts5Iter)(unsafe.Pointer(pIter)).FpTokenDataIter
	p = (*TFts5Iter)(unsafe.Pointer(pIter)).FpIndex
	iPos = int64(iCol)<<int32(32) + int64(iOff)
	if (*TFts5Iter)(unsafe.Pointer(pIter)).FnSeg > 0 {
		if pT == 0 {
			pT = _sqlite3Fts5MallocZero(tls, unsafe.Pointer(p+60), int64(176))
			(*TFts5Iter)(unsafe.Pointer(pIter)).FpTokenDataIter = pT
		}
		if pT != 0 {
			_fts5TokendataIterAppendMap(tls, p, pT, (*TFts5TokenDataIter)(unsafe.Pointer(pT)).Fterms.Fn, nToken, iRowid, iPos)
			_sqlite3Fts5BufferAppendBlob(tls, unsafe.Pointer(p+60), pT+24, uint32(nToken), pToken)
		}
	} else {
		ii = 0
		for {
			if !(int64(ii) < (*TFts5TokenDataIter)(unsafe.Pointer(pT)).FnIter) {
				break
			}
			pTerm = *(*uintptr)(unsafe.Pointer(pT + 72 + uintptr(ii)*8)) + 104 + 96
			if nToken == (*TFts5Buffer)(unsafe.Pointer(pTerm)).Fn-1 && libc.Xmemcmp(tls, pToken, (*TFts5Buffer)(unsafe.Pointer(pTerm)).Fp+1, uint64(nToken)) == 0 {
				break
			}
			goto _1
		_1:
			;
			ii = ii + 1
		}
		if int64(ii) < (*TFts5TokenDataIter)(unsafe.Pointer(pT)).FnIter {
			_fts5TokendataIterAppendMap(tls, p, pT, ii, 0, iRowid, iPos)
		}
	}
	return _fts5IndexReturn(tls, p)
}

func _sqlite3Fts5LoadTokenizer(tls *libc.TLS, pConfig uintptr) (r int32) {
	var azArg, pMod, xCreate, v1 uintptr
	var nArg, rc, v3 int32
	azArg = (*TFts5Config)(unsafe.Pointer(pConfig)).Ft.FazArg
	nArg = (*TFts5Config)(unsafe.Pointer(pConfig)).Ft.FnArg
	pMod = uintptr(0)
	rc = SQLITE_OK
	if nArg == 0 {
		v1 = uintptr(0)
	} else {
		v1 = *(*uintptr)(unsafe.Pointer(azArg))
	}
	pMod = _fts5LocateTokenizer(tls, (*TFts5Config)(unsafe.Pointer(pConfig)).FpGlobal, v1)
	if pMod == 0 {
		bp := tls.Alloc(16)
		defer tls.Free(16)
		rc = int32(SQLITE_ERROR)
		_sqlite3Fts5ConfigErrmsg(tls, pConfig, __ccgo_ts+41584, libc.VaList(bp+8, *(*uintptr)(unsafe.Pointer(azArg))))
	} else {
		xCreate = uintptr(0)
		if (*TFts5TokenizerModule)(unsafe.Pointer(pMod)).FbV2Native != 0 {
			xCreate = (*TFts5TokenizerModule)(unsafe.Pointer(pMod)).Fx2.FxCreate
			(*TFts5Config)(unsafe.Pointer(pConfig)).Ft.FpApi2 = pMod + 48
		} else {
			(*TFts5Config)(unsafe.Pointer(pConfig)).Ft.FpApi1 = pMod + 24
			xCreate = (*TFts5TokenizerModule)(unsafe.Pointer(pMod)).Fx1.FxCreate
		}
		if azArg != 0 {
			v1 = azArg + 1*8
		} else {
			v1 = uintptr(0)
		}
		if nArg != 0 {
			v3 = nArg - 1
		} else {
			v3 = 0
		}
		rc = (*(*func(*libc.TLS, uintptr, uintptr, int32, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{xCreate})))(tls, (*TFts5TokenizerModule)(unsafe.Pointer(pMod)).FpUserData, v1, v3, pConfig+128)
		if rc != SQLITE_OK {
			if rc != 7 {
				_sqlite3Fts5ConfigErrmsg(tls, pConfig, __ccgo_ts+41606, 0)
			}
		} else {
			if (*TFts5TokenizerModule)(unsafe.Pointer(pMod)).FbV2Native == 0 {
				(*TFts5Config)(unsafe.Pointer(pConfig)).Ft.FePattern = _sqlite3Fts5TokenizerPattern(tls, (*TFts5TokenizerModule)(unsafe.Pointer(pMod)).Fx1.FxCreate, (*TFts5Config)(unsafe.Pointer(pConfig)).Ft.FpTok)
			}
		}
	}
	if rc != SQLITE_OK {
		(*TFts5Config)(unsafe.Pointer(pConfig)).Ft.FpApi1 = uintptr(0)
		(*TFts5Config)(unsafe.Pointer(pConfig)).Ft.FpApi2 = uintptr(0)
		(*TFts5Config)(unsafe.Pointer(pConfig)).Ft.FpTok = uintptr(0)
	}
	return rc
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

func _sqlite3Fts5TokenizerInit(tls *libc.TLS, pApi uintptr) (r int32) {
	bp := tls.Alloc(128)
	defer tls.Free(128)
	var i, rc int32
	var _ [3]struct {
		FzName uintptr
		Fx     Tfts5_tokenizer
	}
	var _ Tfts5_tokenizer_v2
	*(*[3]struct {
		FzName uintptr
		Fx     Tfts5_tokenizer
	})(unsafe.Pointer(bp)) = [3]struct {
		FzName uintptr
		Fx     Tfts5_tokenizer
	}{0: {FzName: __ccgo_ts + 43035, Fx: Tfts5_tokenizer{FxCreate: __ccgo_fp(_fts5UnicodeCreate), FxDelete: __ccgo_fp(_fts5UnicodeDelete), FxTokenize: __ccgo_fp(_fts5UnicodeTokenize)}}, 1: {FzName: __ccgo_ts + 43354, Fx: Tfts5_tokenizer{FxCreate: __ccgo_fp(_fts5AsciiCreate), FxDelete: __ccgo_fp(_fts5AsciiDelete), FxTokenize: __ccgo_fp(_fts5AsciiTokenize)}}, 2: {FzName: __ccgo_ts + 43346, Fx: Tfts5_tokenizer{FxCreate: __ccgo_fp(_fts5TriCreate), FxDelete: __ccgo_fp(_fts5TriDelete), FxTokenize: __ccgo_fp(_fts5TriTokenize)}}}
	rc = SQLITE_OK
	i = 0
	for {
		if !(rc == SQLITE_OK && i < int32(uint64(96)/uint64(32))) {
			break
		}
		rc = (*(*func(*libc.TLS, uintptr, uintptr, uintptr, uintptr, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tfts5_api)(unsafe.Pointer(pApi)).FxCreateTokenizer})))(tls, pApi, (*(*[3]struct {
			FzName uintptr
			Fx     Tfts5_tokenizer
		})(unsafe.Pointer(bp)))[i].FzName, pApi, bp+uintptr(i)*32+8, uintptr(0))
		goto _1
	_1:
		;
		i = i + 1
	}
	if rc == SQLITE_OK {
		*(*Tfts5_tokenizer_v2)(unsafe.Pointer(bp + 96)) = Tfts5_tokenizer_v2{FiVersion: int32(2), FxCreate: __ccgo_fp(_fts5PorterCreate), FxDelete: __ccgo_fp(_fts5PorterDelete), FxTokenize: __ccgo_fp(_fts5PorterTokenize)}
		rc = (*(*func(*libc.TLS, uintptr, uintptr, uintptr, uintptr, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tfts5_api)(unsafe.Pointer(pApi)).FxCreateTokenizer_v2})))(tls, pApi, __ccgo_ts+43045, pApi, bp+96, uintptr(0))
	}
	return rc
}

func _sqlite3Fts5UnicodeFold(tls *libc.TLS, c int32, eRemoveDiacritic int32) (r int32) {
	var cmp, iHi, iLo, iRes, iTest, ret int32
	var p uintptr
	ret = c
	if c < 128 {
		if c >= 65 && c <= 90 {
			ret = c + int32(32)
		}
	} else {
		if c < 65536 {
			iHi = int32(uint64(652)/uint64(4) - uint64(1))
			iLo = 0
			iRes = -int32(1)
			for iHi >= iLo {
				iTest = (iHi + iLo) / 2
				cmp = c - int32(_aEntry[iTest].FiCode)
				if cmp >= 0 {
					iRes = iTest
					iLo = iTest + 1
				} else {
					iHi = iTest - 1
				}
			}
			p = uintptr(unsafe.Pointer(&_aEntry)) + uintptr(iRes)*4
			if c < int32((*struct {
				FiCode  uint16
				Fflags  uint8
				FnRange uint8
			})(unsafe.Pointer(p)).FiCode)+int32((*struct {
				FiCode  uint16
				Fflags  uint8
				FnRange uint8
			})(unsafe.Pointer(p)).FnRange) && 0 == int32(0x01)&int32((*struct {
				FiCode  uint16
				Fflags  uint8
				FnRange uint8
			})(unsafe.Pointer(p)).Fflags)&(int32((*struct {
				FiCode  uint16
				Fflags  uint8
				FnRange uint8
			})(unsafe.Pointer(p)).FiCode)^c) {
				ret = (c + int32(_aiOff[int32((*struct {
					FiCode  uint16
					Fflags  uint8
					FnRange uint8
				})(unsafe.Pointer(p)).Fflags)>>1])) & 65535
			}
			if eRemoveDiacritic != 0 {
				ret = _fts5_remove_diacritic(tls, ret, libc.BoolInt32(eRemoveDiacritic == 2))
			}
		} else {
			if c >= 66560 && c < 66600 {
				ret = c + 40
			}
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

func _sqlite3WalOpen(tls *libc.TLS, pVfs uintptr, pDbFd uintptr, zWalName uintptr, bNoShm int32, mxWalSize Ti64, ppWal uintptr) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var iDC, rc, v1 int32
	var pRet uintptr
	var _ int32
	*(*uintptr)(unsafe.Pointer(ppWal)) = uintptr(0)
	pRet = _sqlite3MallocZero(tls, uint64(184)+uint64((*Tsqlite3_vfs)(unsafe.Pointer(pVfs)).FszOsFile))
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
		libc.Xmemcpy(tls, (*TStatPage)(unsafe.Pointer(pPg)).FaPg, a, uint64(pgsz))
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
				v1 = Xsqlite3_mprintf(tls, __ccgo_ts+35827, 0)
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
					(*TStatCursor)(unsafe.Pointer(pCsr)).FzPagetype = __ccgo_ts + 35829
					v1 = Xsqlite3_mprintf(tls, __ccgo_ts+35838, libc.VaList(bp+8, (*TStatPage)(unsafe.Pointer(p)).FzPath, (*TStatPage)(unsafe.Pointer(p)).FiCell, iOvfl))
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
			v1 = Xsqlite3_mprintf(tls, __ccgo_ts+35850, libc.VaList(bp+8, (*TStatPage)(unsafe.Pointer(p)).FzPath, (*TStatPage)(unsafe.Pointer(p)).FiCell))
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
				(*TStatCursor)(unsafe.Pointer(pCsr)).FzPagetype = __ccgo_ts + 35858
			case int32(0x0D):
				fallthrough
			case int32(0x0A):
				(*TStatCursor)(unsafe.Pointer(pCsr)).FzPagetype = __ccgo_ts + 35867
			default:
				(*TStatCursor)(unsafe.Pointer(pCsr)).FzPagetype = __ccgo_ts + 35872
				break
			}
			*(*int32)(unsafe.Pointer(pCsr + 2108)) += (*TStatPage)(unsafe.Pointer(p1)).FnCell
			*(*Ti64)(unsafe.Pointer(pCsr + 2120)) += int64((*TStatPage)(unsafe.Pointer(p1)).FnUnused)
			if (*TStatPage)(unsafe.Pointer(p1)).FnMxPayload > (*TStatCursor)(unsafe.Pointer(pCsr)).FnMxPayload {
				(*TStatCursor)(unsafe.Pointer(pCsr)).FnMxPayload = (*TStatPage)(unsafe.Pointer(p1)).FnMxPayload
			}
			if !((*TStatCursor)(unsafe.Pointer(pCsr)).FisAgg != 0) {
				v1 = Xsqlite3_mprintf(tls, __ccgo_ts+4425, libc.VaList(bp+8, (*TStatPage)(unsafe.Pointer(p1)).FzPath))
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
	libc.Xmemcpy(tls, pWal+72, _walIndexHdr(tls, pWal), uint64(48))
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
		libc.Xmemcpy(tls, bp+16, pWal+72+32, uint64(8))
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
		libc.Xmemcpy(tls, pWal+72+32, bp+8+16, uint64(8))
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
		aFrame = Xsqlite3_malloc64(tls, uint64(szFrame)+uint64(32768))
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
			libc.Xmemcpy(tls, *(*uintptr)(unsafe.Pointer(bp + 40))+uintptr(nHdr32)*4, aPrivate+uintptr(nHdr32)*4, uint64(32768)-uint64(nHdr))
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
			Xsqlite3_log(tls, int32(283), __ccgo_ts+5144, libc.VaList(bp+56, (*TWal)(unsafe.Pointer(pWal)).Fhdr.FmxFrame, (*TWal)(unsafe.Pointer(pWal)).FzWalName))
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
	libc.Xmemcpy(tls, bp, aHdr, uint64(48))
	_walShmBarrier(tls, pWal)
	libc.Xmemcpy(tls, bp+48, aHdr+1*48, uint64(48))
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
		libc.Xmemcpy(tls, pWal+72, bp, uint64(48))
		(*TWal)(unsafe.Pointer(pWal)).FszPage = uint32(int32((*TWal)(unsafe.Pointer(pWal)).Fhdr.FszPage)&65024 + int32((*TWal)(unsafe.Pointer(pWal)).Fhdr.FszPage)&1<<16)
	}
	return 0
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
	libc.Xmemcpy(tls, pWal+72+32+1*4, bp, uint64(4))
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

func _winAccess__ccgo_gp(tls *libc.TLS, pVfs uintptr, zFilename uintptr, flags int32, pResOut unsafe.Pointer) (r int32) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var attr, lastErrno TDWORD
	var cnt, noRetry, rc, v1 int32
	var zConverted TLPWSTR
	var _ TWIN32_FILE_ATTRIBUTE_DATA
	rc = 0
	cnt = 0
	lastErrno = uint32(0)
	noRetry = 0
	_ = pVfs
	if flags&16384 != 0 {
		noRetry = int32(1)
		flags = flags & int32(-16385)
	}
	if zFilename == 0 {
		*(*int32)(pResOut) = 0
		return SQLITE_OK
	}
	zConverted = _winConvertFromUtf8Filename(tls, zFilename)
	if zConverted == 0 {
		return int32(3082)
	}
	*(*[36]byte)(unsafe.Pointer(bp)) = [36]byte{}
	for {
		v1 = (*(*func(*libc.TLS, TLPCWSTR, TGET_FILEEX_INFO_LEVELS, TLPVOID) TBOOL)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(11)].FpCurrent})))(tls, zConverted, int32(_GetFileExInfoStandard), bp)
		rc = v1
		if !(!(v1 != 0) && !(noRetry != 0) && _winRetryIoerr(tls, unsafe.Pointer(&cnt), unsafe.Pointer(&lastErrno)) != 0) {
			break
		}
	}
	if rc != 0 {
		if flags == SQLITE_ACCESS_EXISTS && (*(*TWIN32_FILE_ATTRIBUTE_DATA)(unsafe.Pointer(bp))).FnFileSizeHigh == 0 && (*(*TWIN32_FILE_ATTRIBUTE_DATA)(unsafe.Pointer(bp))).FnFileSizeLow == 0 {
			attr = uint32(4294967295)
		} else {
			attr = (*(*TWIN32_FILE_ATTRIBUTE_DATA)(unsafe.Pointer(bp))).FdwFileAttributes
		}
	} else {
		if noRetry != 0 {
			lastErrno = (*(*func(*libc.TLS) TDWORD)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(14)].FpCurrent})))(tls)
		}
		_winLogIoerr(tls, cnt, int32(54067))
		if lastErrno != 2 && lastErrno != 3 {
			Xsqlite3_free(tls, zConverted)
			return _winLogErrorAtLine(tls, int32(3338), lastErrno, __ccgo_ts+4877, zFilename, int32(54070))
		} else {
			attr = uint32(4294967295)
		}
	}
	Xsqlite3_free(tls, zConverted)
	switch flags {
	case int32(SQLITE_ACCESS_READ):
		fallthrough
	case SQLITE_ACCESS_EXISTS:
		rc = libc.BoolInt32(attr != uint32(4294967295))
	case int32(SQLITE_ACCESS_READWRITE):
		rc = libc.BoolInt32(attr != uint32(4294967295) && attr&1 == 0)
	default:
	}
	*(*int32)(pResOut) = rc
	return SQLITE_OK
}

func _winCheckReservedLock(tls *libc.TLS, id uintptr, pResOut uintptr) (r int32) {
	var pFile uintptr
	var res int32
	pFile = id
	if int32((*TwinFile)(unsafe.Pointer(pFile)).Flocktype) >= 2 {
		res = int32(1)
	} else {
		res = _winLockFile(tls, pFile+16, uint32(1), uint32(_sqlite3PendingByte+int32(1)), uint32(0), uint32(1), uint32(0))
		if res != 0 {
			_winUnlockFile(tls, unsafe.Pointer(pFile+16), uint32(_sqlite3PendingByte+int32(1)), uint32(0), uint32(1), uint32(0))
		}
		res = libc.BoolInt32(!(res != 0))
	}
	*(*int32)(unsafe.Pointer(pResOut)) = res
	return SQLITE_OK
}

func _winCloseSharedMemory(tls *libc.TLS, pDbFd uintptr, deleteFlag int32) (r int32) {
	var p, pShmNode, pp uintptr
	p = (*TwinFile)(unsafe.Pointer(pDbFd)).FpShm
	if p == 0 {
		return SQLITE_OK
	}
	if (*TwinShm)(unsafe.Pointer(p)).FhShm != uintptr(18446744073709551615) {
		(*(*func(*libc.TLS, THANDLE) TBOOL)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(1)].FpCurrent})))(tls, (*TwinShm)(unsafe.Pointer(p)).FhShm)
	}
	_winShmEnterMutex(tls)
	pShmNode = (*TwinShm)(unsafe.Pointer(p)).FpShmNode
	Xsqlite3_mutex_enter(tls, (*TwinShmNode)(unsafe.Pointer(pShmNode)).Fmutex)
	pp = pShmNode + 64
	for {
		if !(*(*uintptr)(unsafe.Pointer(pp)) != p) {
			break
		}
		goto _1
	_1:
		;
		pp = *(*uintptr)(unsafe.Pointer(pp)) + 32
	}
	*(*uintptr)(unsafe.Pointer(pp)) = (*TwinShm)(unsafe.Pointer(p)).FpWinShmNext
	Xsqlite3_mutex_leave(tls, (*TwinShmNode)(unsafe.Pointer(pShmNode)).Fmutex)
	_winShmPurge(tls, (*TwinFile)(unsafe.Pointer(pDbFd)).FpVfs, deleteFlag)
	_winShmLeaveMutex(tls)
	Xsqlite3_free(tls, p)
	(*TwinFile)(unsafe.Pointer(pDbFd)).FpShm = uintptr(0)
	return SQLITE_OK
}

func _winFileControl(tls *libc.TLS, id uintptr, op int32, pArg uintptr) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var a, pFile, zTFile uintptr
	var newLimit Ti64
	var newSz, oldSz Tsqlite3_int64
	var phFile TLPHANDLE
	var rc, rc1, rc2 int32
	pFile = id
	switch op {
	case int32(SQLITE_FCNTL_LOCKSTATE):
		*(*int32)(unsafe.Pointer(pArg)) = int32((*TwinFile)(unsafe.Pointer(pFile)).Flocktype)
		return SQLITE_OK
	case int32(SQLITE_FCNTL_LAST_ERRNO):
		*(*int32)(unsafe.Pointer(pArg)) = int32((*TwinFile)(unsafe.Pointer(pFile)).FlastErrno)
		return SQLITE_OK
	case int32(SQLITE_FCNTL_CHUNK_SIZE):
		(*TwinFile)(unsafe.Pointer(pFile)).FszChunk = *(*int32)(unsafe.Pointer(pArg))
		return SQLITE_OK
	case int32(SQLITE_FCNTL_SIZE_HINT):
		if (*TwinFile)(unsafe.Pointer(pFile)).FszChunk > 0 {
			rc = _winFileSize__ccgo_gp(tls, id, unsafe.Pointer(&oldSz))
			if rc == SQLITE_OK {
				newSz = *(*Tsqlite3_int64)(unsafe.Pointer(pArg))
				if newSz > oldSz {
					rc = _winTruncate(tls, id, newSz)
				}
			}
			return rc
		}
		return SQLITE_OK
	case int32(SQLITE_FCNTL_PERSIST_WAL):
		_winModeBit(tls, pFile, uint8(WINFILE_PERSIST_WAL), pArg)
		return SQLITE_OK
	case int32(SQLITE_FCNTL_POWERSAFE_OVERWRITE):
		_winModeBit(tls, pFile, uint8(WINFILE_PSOW), pArg)
		return SQLITE_OK
	case int32(SQLITE_FCNTL_VFSNAME):
		*(*uintptr)(unsafe.Pointer(pArg)) = Xsqlite3_mprintf(tls, __ccgo_ts+4425, libc.VaList(bp+8, (*Tsqlite3_vfs)(unsafe.Pointer((*TwinFile)(unsafe.Pointer(pFile)).FpVfs)).FzName))
		return SQLITE_OK
	case int32(SQLITE_FCNTL_WIN32_AV_RETRY):
		a = pArg
		if *(*int32)(unsafe.Pointer(a)) > 0 {
			_winIoerrRetry = *(*int32)(unsafe.Pointer(a))
		} else {
			*(*int32)(unsafe.Pointer(a)) = _winIoerrRetry
		}
		if *(*int32)(unsafe.Pointer(a + 1*4)) > 0 {
			_winIoerrRetryDelay = *(*int32)(unsafe.Pointer(a + 1*4))
		} else {
			*(*int32)(unsafe.Pointer(a + 1*4)) = _winIoerrRetryDelay
		}
		return SQLITE_OK
	case int32(SQLITE_FCNTL_WIN32_GET_HANDLE):
		phFile = pArg
		*(*THANDLE)(unsafe.Pointer(phFile)) = (*TwinFile)(unsafe.Pointer(pFile)).Fh
		return SQLITE_OK
	case int32(SQLITE_FCNTL_NULL_IO):
		(*(*func(*libc.TLS, THANDLE) TBOOL)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(1)].FpCurrent})))(tls, (*TwinFile)(unsafe.Pointer(pFile)).Fh)
		(*TwinFile)(unsafe.Pointer(pFile)).Fh = uintptr(0)
		return SQLITE_OK
	case int32(SQLITE_FCNTL_TEMPFILENAME):
		zTFile = uintptr(0)
		rc1 = _winGetTempname(tls, (*TwinFile)(unsafe.Pointer(pFile)).FpVfs, unsafe.Pointer(&zTFile))
		if rc1 == SQLITE_OK {
			*(*uintptr)(unsafe.Pointer(pArg)) = zTFile
		}
		return rc1
	case int32(SQLITE_FCNTL_MMAP_SIZE):
		newLimit = *(*Ti64)(unsafe.Pointer(pArg))
		rc2 = SQLITE_OK
		if newLimit > _sqlite3Config.FmxMmap {
			newLimit = _sqlite3Config.FmxMmap
		}
		if newLimit > 0 && libc.Bool(uint64(8) < uint64(8)) {
			newLimit = newLimit & int64(2147483647)
		}
		*(*Ti64)(unsafe.Pointer(pArg)) = (*TwinFile)(unsafe.Pointer(pFile)).FmmapSizeMax
		if newLimit >= 0 && newLimit != (*TwinFile)(unsafe.Pointer(pFile)).FmmapSizeMax && (*TwinFile)(unsafe.Pointer(pFile)).FnFetchOut == 0 {
			(*TwinFile)(unsafe.Pointer(pFile)).FmmapSizeMax = newLimit
			if (*TwinFile)(unsafe.Pointer(pFile)).FmmapSize > 0 {
				_winUnmapfile(tls, pFile)
				rc2 = _winMapfile(tls, pFile, int64(-int32(1)))
			}
		}
		return rc2
	}
	return int32(SQLITE_NOTFOUND)
}

func _winGetReadLock(tls *libc.TLS, pFile uintptr, bBlock int32) (r int32) {
	var mask TDWORD
	var res, v1 int32
	if bBlock != 0 {
		v1 = int32(LOCKFILE_FAIL_IMMEDIATELY)
	} else {
		v1 = 0
	}
	mask = uint32(^v1)
	res = _winLockFile(tls, pFile+16, uint32(1)&mask, uint32(_sqlite3PendingByte+int32(2)), uint32(0), uint32(SHARED_SIZE), uint32(0))
	if res == 0 {
		(*TwinFile)(unsafe.Pointer(pFile)).FlastErrno = (*(*func(*libc.TLS) TDWORD)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(14)].FpCurrent})))(tls)
	}
	return res
}

func _winGetTempname(tls *libc.TLS, pVfs uintptr, pzBuf unsafe.Pointer) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var i, j Tsize_t
	var nBuf, nDir, nLen, nMax Ti64
	var nDirLen, nPre int32
	var pid TDWORD
	var zBuf, zMulti, v2 uintptr
	var zWidePath TLPWSTR
	nPre = _sqlite3Strlen30(tls, __ccgo_ts+4772)
	nMax = int64((*Tsqlite3_vfs)(unsafe.Pointer(pVfs)).FmxPathname)
	nBuf = int64(2) + nMax
	zBuf = _sqlite3MallocZero(tls, uint64(nBuf))
	if !(zBuf != 0) {
		return int32(3082)
	}
	nDir = nMax - int64(nPre+int32(15))
	if _winTempDirDefined(tls) != 0 {
		nDirLen = _sqlite3Strlen30(tls, Xsqlite3_temp_directory)
		if nDirLen > 0 {
			if !(int32(*(*int8)(unsafe.Pointer(Xsqlite3_temp_directory + uintptr(nDirLen-1)))) == 47 || int32(*(*int8)(unsafe.Pointer(Xsqlite3_temp_directory + uintptr(nDirLen-1)))) == 92) {
				nDirLen = nDirLen + 1
			}
			if int64(nDirLen) > nDir {
				Xsqlite3_mutex_leave(tls, _sqlite3MutexAlloc(tls, int32(SQLITE_MUTEX_STATIC_VFS1)))
				Xsqlite3_free(tls, zBuf)
				return _winLogErrorAtLine(tls, int32(SQLITE_ERROR), uint32(0), __ccgo_ts+4780, uintptr(0), int32(53549))
			}
			Xsqlite3_snprintf(tls, int32(nMax), zBuf, __ccgo_ts+4425, libc.VaList(bp+8, Xsqlite3_temp_directory))
		}
		Xsqlite3_mutex_leave(tls, _sqlite3MutexAlloc(tls, int32(SQLITE_MUTEX_STATIC_VFS1)))
	} else {
		zWidePath = _sqlite3MallocZero(tls, uint64(nMax)*2)
		if !(zWidePath != 0) {
			Xsqlite3_free(tls, zBuf)
			return int32(3082)
		}
		if _aSyscall[int32(18)].FpCurrent == 0 || (*(*func(*libc.TLS, TDWORD, TLPWSTR) TDWORD)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(18)].FpCurrent})))(tls, uint32(nMax), zWidePath) == 0 {
			Xsqlite3_free(tls, zWidePath)
			Xsqlite3_free(tls, zBuf)
			return _winLogErrorAtLine(tls, int32(6410), (*(*func(*libc.TLS) TDWORD)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(14)].FpCurrent})))(tls), __ccgo_ts+4796, uintptr(0), int32(53616))
		}
		zMulti = _winUnicodeToUtf8(tls, zWidePath)
		Xsqlite3_free(tls, zWidePath)
		if zMulti != 0 {
			Xsqlite3_snprintf(tls, int32(nMax), zBuf, __ccgo_ts+4425, libc.VaList(bp+8, zMulti))
			Xsqlite3_free(tls, zMulti)
		} else {
			Xsqlite3_free(tls, zBuf)
			return int32(3082)
		}
	}
	if !(_winMakeEndInDirSep(tls, int32(nDir+1), zBuf) != 0) {
		Xsqlite3_free(tls, zBuf)
		return _winLogErrorAtLine(tls, int32(SQLITE_ERROR), uint32(0), __ccgo_ts+4812, uintptr(0), int32(53639))
	}
	nLen = int64(_sqlite3Strlen30(tls, zBuf))
	if nLen+int64(nPre)+17 > nBuf {
		Xsqlite3_free(tls, zBuf)
		return _winLogErrorAtLine(tls, int32(SQLITE_ERROR), uint32(0), __ccgo_ts+4828, uintptr(0), int32(53657))
	}
	Xsqlite3_snprintf(tls, int32(nBuf-16-nLen), zBuf+uintptr(nLen), __ccgo_ts+4772, 0)
	j = uint64(_sqlite3Strlen30(tls, zBuf))
	Xsqlite3_randomness(tls, int32(15), zBuf+uintptr(j))
	pid = (*(*func(*libc.TLS) TDWORD)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(9)].FpCurrent})))(tls)
	i = uint64(0)
	for {
		if !(i < 15) {
			break
		}
		v2 = zBuf + uintptr(j)
		*(*int8)(unsafe.Pointer(v2)) = int8(uint32(*(*int8)(unsafe.Pointer(v2))) + pid&uint32(255))
		pid = pid >> 8
		*(*int8)(unsafe.Pointer(zBuf + uintptr(j))) = _zChars[uint64(uint8(*(*int8)(unsafe.Pointer(zBuf + uintptr(j)))))%uint64(62)]
		goto _1
	_1:
		;
		i = i + 1
		j = j + 1
	}
	*(*int8)(unsafe.Pointer(zBuf + uintptr(j))) = 0
	*(*int8)(unsafe.Pointer(zBuf + uintptr(j+1))) = 0
	*(*uintptr)(pzBuf) = zBuf
	return SQLITE_OK
}

func _winHandleClose(tls *libc.TLS, h THANDLE) {
	if h != uintptr(18446744073709551615) {
		(*(*func(*libc.TLS, THANDLE) TBOOL)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(1)].FpCurrent})))(tls, h)
	}
}

func _winHandleLockTimeout(tls *libc.TLS, hFile THANDLE, offset TDWORD, nByte TDWORD, bExcl int32, nMs TDWORD) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var flags TDWORD
	var rc, v1 int32
	var ret TBOOL
	var _ TOVERLAPPED
	if bExcl != 0 {
		v1 = int32(LOCKFILE_EXCLUSIVE_LOCK)
	} else {
		v1 = 0
	}
	flags = uint32(int32(LOCKFILE_FAIL_IMMEDIATELY) | v1)
	rc = SQLITE_OK
	*(*[32]byte)(unsafe.Pointer(bp)) = [32]byte{}
	(*(*TOVERLAPPED)(unsafe.Pointer(bp))).F__ccgo2_16.F__ccgo0_0.FOffset = offset
	ret = (*(*func(*libc.TLS, THANDLE, TDWORD, TDWORD, TDWORD, TDWORD, TLPOVERLAPPED) TBOOL)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(30)].FpCurrent})))(tls, hFile, flags, uint32(0), nByte, uint32(0), bp)
	if rc == SQLITE_OK && !(ret != 0) {
		rc = int32(SQLITE_BUSY)
	}
	return rc
}

func _winHandleOpen(tls *libc.TLS, zUtf8 uintptr, pbReadonly unsafe.Pointer, ph unsafe.Pointer) (r int32) {
	tls.Alloc(16)
	defer tls.Free(16)
	var bReadonly, rc, v1 int32
	var flag_overlapped TDWORD
	var h THANDLE
	var zConverted TLPWSTR
	rc = SQLITE_OK
	zConverted = uintptr(0)
	bReadonly = *(*int32)(pbReadonly)
	h = uintptr(18446744073709551615)
	flag_overlapped = uint32(0)
	zConverted = _winConvertFromUtf8Filename(tls, zUtf8)
	if zConverted == 0 {
		rc = int32(3082)
		goto winopenfile_out
	}
	if _winIsDir(tls, zConverted) != 0 {
		rc = int32(526)
		goto winopenfile_out
	}
	if bReadonly != 0 {
		v1 = 0
	} else {
		v1 = int32(0x40000000)
	}
	h = (*(*func(*libc.TLS, TLPCWSTR, TDWORD, TDWORD, TLPSECURITY_ATTRIBUTES, TDWORD, TDWORD, THANDLE) THANDLE)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(2)].FpCurrent})))(tls, zConverted, uint32(2147483648)|uint32(v1), uint32(3), uintptr(0), uint32(OPEN_ALWAYS), uint32(FILE_ATTRIBUTE_NORMAL)|flag_overlapped, uintptr(0))
	if h == uintptr(18446744073709551615) {
		if bReadonly == 0 {
			bReadonly = int32(1)
			rc = _winHandleOpen(tls, zUtf8, unsafe.Pointer(&bReadonly), unsafe.Pointer(&h))
		} else {
			rc = _sqlite3CantopenError(tls, int32(52609))
		}
	}
	goto winopenfile_out
winopenfile_out:
	;
	Xsqlite3_free(tls, zConverted)
	*(*int32)(pbReadonly) = bReadonly
	*(*uintptr)(ph) = h
	return rc
}

func _winIsDir(tls *libc.TLS, zConverted TLPCWSTR) (r int32) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var attr, lastErrno TDWORD
	var cnt, rc, v1 int32
	var _ TWIN32_FILE_ATTRIBUTE_DATA
	rc = 0
	cnt = 0
	*(*[36]byte)(unsafe.Pointer(bp)) = [36]byte{}
	for {
		v1 = (*(*func(*libc.TLS, TLPCWSTR, TGET_FILEEX_INFO_LEVELS, TLPVOID) TBOOL)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(11)].FpCurrent})))(tls, zConverted, int32(_GetFileExInfoStandard), bp)
		rc = v1
		if !(!(v1 != 0) && _winRetryIoerr(tls, unsafe.Pointer(&cnt), unsafe.Pointer(&lastErrno)) != 0) {
			break
		}
	}
	if !(rc != 0) {
		return 0
	}
	attr = (*(*TWIN32_FILE_ATTRIBUTE_DATA)(unsafe.Pointer(bp))).FdwFileAttributes
	return libc.BoolInt32(attr != uint32(4294967295) && attr&16 != 0)
}

func _winIsRemoteVolume(tls *libc.TLS, zFile uintptr) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var _ [4]TWCHAR
	if libc.Xstrncmp(tls, zFile, __ccgo_ts+4662, uint64(4)) == 0 {
		zFile = zFile + 4
	}
	if !(int32(_sqlite3CtypeMap[uint8(*(*int8)(unsafe.Pointer(zFile)))])&int32(2) != 0) {
		return 0
	}
	if int32(*(*int8)(unsafe.Pointer(zFile + 1))) != 58 {
		return 0
	}
	if !(int32(*(*int8)(unsafe.Pointer(zFile + 2))) == 47 || int32(*(*int8)(unsafe.Pointer(zFile + 2))) == 92) {
		return 0
	}
	(*(*[4]TWCHAR)(unsafe.Pointer(bp)))[0] = uint16(*(*int8)(unsafe.Pointer(zFile)))
	(*(*[4]TWCHAR)(unsafe.Pointer(bp)))[int32(1)] = uint16(':')
	(*(*[4]TWCHAR)(unsafe.Pointer(bp)))[int32(2)] = uint16('\\')
	(*(*[4]TWCHAR)(unsafe.Pointer(bp)))[int32(3)] = uint16(0)
	return libc.BoolInt32((*(*func(*libc.TLS, TLPCWSTR) TUINT)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(59)].FpCurrent})))(tls, bp) == 4)
}

func _winLock(tls *libc.TLS, id uintptr, locktype int32) (r int32) {
	var cnt, flags, gotPendingLock, newLocktype, rc, res int32
	var lastErrno TDWORD
	var pFile uintptr
	rc = SQLITE_OK
	res = int32(1)
	gotPendingLock = 0
	pFile = id
	lastErrno = uint32(0)
	if int32((*TwinFile)(unsafe.Pointer(pFile)).Flocktype) >= locktype {
		return SQLITE_OK
	}
	if int32((*TwinFile)(unsafe.Pointer(pFile)).FctrlFlags)&2 != 0 && locktype >= 2 {
		return int32(3850)
	}
	newLocktype = int32((*TwinFile)(unsafe.Pointer(pFile)).Flocktype)
	if locktype == 1 || locktype == 4 && int32((*TwinFile)(unsafe.Pointer(pFile)).Flocktype) == 2 {
		cnt = int32(3)
		flags = int32(LOCKFILE_FAIL_IMMEDIATELY)
		if locktype == 4 {
			flags = flags | 2
		}
		for cnt > 0 {
			res = _winLockFile(tls, pFile+16, uint32(flags), uint32(_sqlite3PendingByte), uint32(0), uint32(1), uint32(0))
			if res != 0 {
				break
			}
			lastErrno = (*(*func(*libc.TLS) TDWORD)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(14)].FpCurrent})))(tls)
			if lastErrno == 6 {
				(*TwinFile)(unsafe.Pointer(pFile)).FlastErrno = lastErrno
				rc = int32(3850)
				return rc
			}
			cnt = cnt - 1
			if cnt > 0 {
				(*(*func(*libc.TLS, TDWORD))(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(38)].FpCurrent})))(tls, uint32(1))
			}
		}
		gotPendingLock = res
	}
	if locktype == 1 && res != 0 {
		res = _winGetReadLock(tls, pFile, 0)
		if res != 0 {
			newLocktype = int32(SHARED_LOCK)
		} else {
			lastErrno = (*(*func(*libc.TLS) TDWORD)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(14)].FpCurrent})))(tls)
		}
	}
	if locktype == 2 && res != 0 {
		res = _winLockFile(tls, pFile+16, uint32(3), uint32(_sqlite3PendingByte+int32(1)), uint32(0), uint32(1), uint32(0))
		if res != 0 {
			newLocktype = int32(RESERVED_LOCK)
		} else {
			lastErrno = (*(*func(*libc.TLS) TDWORD)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(14)].FpCurrent})))(tls)
		}
	}
	if locktype == 4 && res != 0 {
		newLocktype = int32(PENDING_LOCK)
		gotPendingLock = 0
	}
	if locktype == 4 && res != 0 {
		_winUnlockReadLock(tls, pFile)
		res = _winLockFile(tls, pFile+16, uint32(3), uint32(_sqlite3PendingByte+int32(2)), uint32(0), uint32(SHARED_SIZE), uint32(0))
		if res != 0 {
			newLocktype = int32(EXCLUSIVE_LOCK)
		} else {
			lastErrno = (*(*func(*libc.TLS) TDWORD)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(14)].FpCurrent})))(tls)
			_winGetReadLock(tls, pFile, 0)
		}
	}
	if gotPendingLock != 0 && locktype == 1 {
		_winUnlockFile(tls, unsafe.Pointer(pFile+16), uint32(_sqlite3PendingByte), uint32(0), uint32(1), uint32(0))
	}
	if res != 0 {
		rc = SQLITE_OK
	} else {
		(*TwinFile)(unsafe.Pointer(pFile)).FlastErrno = lastErrno
		rc = int32(SQLITE_BUSY)
	}
	(*TwinFile)(unsafe.Pointer(pFile)).Flocktype = uint8(newLocktype)
	return rc
}

func _winLockFile(tls *libc.TLS, phFile TLPHANDLE, flags TDWORD, offsetLow TDWORD, offsetHigh TDWORD, numBytesLow TDWORD, numBytesHigh TDWORD) (r TBOOL) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var _ TOVERLAPPED
	*(*[32]byte)(unsafe.Pointer(bp)) = [32]byte{}
	(*(*TOVERLAPPED)(unsafe.Pointer(bp))).F__ccgo2_16.F__ccgo0_0.FOffset = offsetLow
	(*(*TOVERLAPPED)(unsafe.Pointer(bp))).F__ccgo2_16.F__ccgo0_0.FOffsetHigh = offsetHigh
	return (*(*func(*libc.TLS, THANDLE, TDWORD, TDWORD, TDWORD, TDWORD, TLPOVERLAPPED) TBOOL)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(30)].FpCurrent})))(tls, *(*THANDLE)(unsafe.Pointer(phFile)), flags, uint32(0), numBytesLow, numBytesHigh, bp)
}

func _winMapfile(tls *libc.TLS, pFd uintptr, nByte Tsqlite3_int64) (r int32) {
	var flags, protect TDWORD
	var nMap Tsqlite3_int64
	var pNew uintptr
	var rc int32
	nMap = nByte
	if (*TwinFile)(unsafe.Pointer(pFd)).FnFetchOut > 0 {
		return SQLITE_OK
	}
	if nMap < 0 {
		rc = _winFileSize__ccgo_gp(tls, pFd, unsafe.Pointer(&nMap))
		if rc != 0 {
			return int32(1802)
		}
	}
	if nMap > (*TwinFile)(unsafe.Pointer(pFd)).FmmapSizeMax {
		nMap = (*TwinFile)(unsafe.Pointer(pFd)).FmmapSizeMax
	}
	nMap = nMap & ^int64(_winSysInfo.FdwPageSize-uint32(1))
	if nMap == 0 && (*TwinFile)(unsafe.Pointer(pFd)).FmmapSize > 0 {
		_winUnmapfile(tls, pFd)
	}
	if nMap != (*TwinFile)(unsafe.Pointer(pFd)).FmmapSize {
		pNew = uintptr(0)
		protect = uint32(PAGE_READONLY)
		flags = uint32(SECTION_MAP_READ)
		_winUnmapfile(tls, pFd)
		(*TwinFile)(unsafe.Pointer(pFd)).FhMap = (*(*func(*libc.TLS, THANDLE, TLPSECURITY_ATTRIBUTES, TDWORD, TDWORD, TDWORD, TLPCWSTR) THANDLE)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(4)].FpCurrent})))(tls, (*TwinFile)(unsafe.Pointer(pFd)).Fh, uintptr(0), protect, uint32(nMap>>int32(32)&int64(4294967295)), uint32(nMap&int64(4294967295)), uintptr(0))
		if (*TwinFile)(unsafe.Pointer(pFd)).FhMap == uintptr(0) {
			(*TwinFile)(unsafe.Pointer(pFd)).FlastErrno = (*(*func(*libc.TLS) TDWORD)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(14)].FpCurrent})))(tls)
			rc = _winLogErrorAtLine(tls, int32(6154), (*TwinFile)(unsafe.Pointer(pFd)).FlastErrno, __ccgo_ts+4748, (*TwinFile)(unsafe.Pointer(pFd)).FzPath, int32(53256))
			return SQLITE_OK
		}
		pNew = (*(*func(*libc.TLS, THANDLE, TDWORD, TDWORD, TDWORD, TSIZE_T) TLPVOID)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(31)].FpCurrent})))(tls, (*TwinFile)(unsafe.Pointer(pFd)).FhMap, flags, uint32(0), uint32(0), uint64(nMap))
		if pNew == uintptr(0) {
			(*(*func(*libc.TLS, THANDLE) TBOOL)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(1)].FpCurrent})))(tls, (*TwinFile)(unsafe.Pointer(pFd)).FhMap)
			(*TwinFile)(unsafe.Pointer(pFd)).FhMap = uintptr(0)
			(*TwinFile)(unsafe.Pointer(pFd)).FlastErrno = (*(*func(*libc.TLS) TDWORD)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(14)].FpCurrent})))(tls)
			rc = _winLogErrorAtLine(tls, int32(6154), (*TwinFile)(unsafe.Pointer(pFd)).FlastErrno, __ccgo_ts+4760, (*TwinFile)(unsafe.Pointer(pFd)).FzPath, int32(53274))
			return SQLITE_OK
		}
		(*TwinFile)(unsafe.Pointer(pFd)).FpMapRegion = pNew
		(*TwinFile)(unsafe.Pointer(pFd)).FmmapSize = nMap
	}
	return SQLITE_OK
}

func _winModeBit(tls *libc.TLS, pFile uintptr, mask uint8, pArg uintptr) {
	var v1 uintptr
	if *(*int32)(unsafe.Pointer(pArg)) < 0 {
		*(*int32)(unsafe.Pointer(pArg)) = libc.BoolInt32(int32((*TwinFile)(unsafe.Pointer(pFile)).FctrlFlags)&int32(mask) != 0)
	} else {
		if *(*int32)(unsafe.Pointer(pArg)) == 0 {
			v1 = pFile + 28
			*(*Tu8)(unsafe.Pointer(v1)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v1))) & ^int32(mask))
		} else {
			v1 = pFile + 28
			*(*Tu8)(unsafe.Pointer(v1)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v1))) | int32(mask))
		}
	}
}

func _winOpen(tls *libc.TLS, pVfs uintptr, zName uintptr, id uintptr, flags int32, pOutFlags uintptr) (r int32) {
	tls.Alloc(16)
	defer tls.Free(16)
	var cnt, isCreate, isDelete, isExclusive, isRO, isReadWrite, isReadonly, rc, rc2 int32
	var dwCreationDisposition, dwDesiredAccess, dwFlagsAndAttributes, dwShareMode, lastErrno TDWORD
	var h THANDLE
	var pAppData, pFile, zTmpname, zUtf8Name, v1 uintptr
	var zConverted TLPWSTR
	lastErrno = uint32(0)
	dwFlagsAndAttributes = uint32(0)
	pFile = id
	zUtf8Name = zName
	cnt = 0
	isRO = 0
	zTmpname = uintptr(0)
	rc = SQLITE_OK
	isExclusive = flags & 16
	isDelete = flags & 8
	isCreate = flags & 4
	isReadonly = flags & 1
	isReadWrite = flags & 2
	*(*[96]byte)(unsafe.Pointer(pFile)) = [96]byte{}
	(*TwinFile)(unsafe.Pointer(pFile)).Fh = uintptr(18446744073709551615)
	if !(zUtf8Name != 0) {
		rc = _winGetTempname(tls, pVfs, unsafe.Pointer(&zTmpname))
		if rc != SQLITE_OK {
			return rc
		}
		zUtf8Name = zTmpname
	}
	zConverted = _winConvertFromUtf8Filename(tls, zUtf8Name)
	if zConverted == 0 {
		Xsqlite3_free(tls, zTmpname)
		return int32(3082)
	}
	if _winIsDir(tls, zConverted) != 0 {
		Xsqlite3_free(tls, zConverted)
		Xsqlite3_free(tls, zTmpname)
		return int32(526)
	}
	if isReadWrite != 0 {
		dwDesiredAccess = uint32(3221225472)
	} else {
		dwDesiredAccess = uint32(2147483648)
	}
	if isExclusive != 0 {
		dwCreationDisposition = uint32(CREATE_NEW)
	} else {
		if isCreate != 0 {
			dwCreationDisposition = uint32(OPEN_ALWAYS)
		} else {
			dwCreationDisposition = uint32(OPEN_EXISTING)
		}
	}
	if 0 == Xsqlite3_uri_boolean(tls, zName, __ccgo_ts+4844, 0) {
		dwShareMode = uint32(3)
	} else {
		dwShareMode = uint32(0)
	}
	if isDelete != 0 {
		dwFlagsAndAttributes = uint32(67109122)
	} else {
		dwFlagsAndAttributes = uint32(FILE_ATTRIBUTE_NORMAL)
	}
	for cond := true; cond; cond = _winRetryIoerr(tls, unsafe.Pointer(&cnt), unsafe.Pointer(&lastErrno)) != 0 {
		h = (*(*func(*libc.TLS, TLPCWSTR, TDWORD, TDWORD, TLPSECURITY_ATTRIBUTES, TDWORD, TDWORD, THANDLE) THANDLE)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(2)].FpCurrent})))(tls, zConverted, dwDesiredAccess, dwShareMode, uintptr(0), dwCreationDisposition, dwFlagsAndAttributes, uintptr(0))
		if h != uintptr(18446744073709551615) {
			break
		}
		if isReadWrite != 0 {
			_sqlite3BeginBenignMalloc(tls)
			rc2 = _winAccess__ccgo_gp(tls, pVfs, zUtf8Name, int32(16386), unsafe.Pointer(&isRO))
			_sqlite3EndBenignMalloc(tls)
			if rc2 == SQLITE_OK && isRO != 0 {
				break
			}
		}
	}
	_winLogIoerr(tls, cnt, int32(53880))
	if h == uintptr(18446744073709551615) {
		Xsqlite3_free(tls, zConverted)
		Xsqlite3_free(tls, zTmpname)
		if isReadWrite != 0 && isRO != 0 && !(isExclusive != 0) {
			return _winOpen(tls, pVfs, zName, id, (flags|1)&int32(-7), pOutFlags)
		} else {
			(*TwinFile)(unsafe.Pointer(pFile)).FlastErrno = lastErrno
			_winLogErrorAtLine(tls, int32(SQLITE_CANTOPEN), (*TwinFile)(unsafe.Pointer(pFile)).FlastErrno, __ccgo_ts+4854, zUtf8Name, int32(53895))
			return _sqlite3CantopenError(tls, int32(53896))
		}
	}
	if pOutFlags != 0 {
		if isReadWrite != 0 {
			*(*int32)(unsafe.Pointer(pOutFlags)) = int32(SQLITE_OPEN_READWRITE)
		} else {
			*(*int32)(unsafe.Pointer(pOutFlags)) = int32(SQLITE_OPEN_READONLY)
		}
	}
	pAppData = (*Tsqlite3_vfs)(unsafe.Pointer(pVfs)).FpAppData
	Xsqlite3_free(tls, zConverted)
	Xsqlite3_free(tls, zTmpname)
	if pAppData != 0 {
		v1 = (*TwinVfsAppData)(unsafe.Pointer(pAppData)).FpMethod
	} else {
		v1 = uintptr(unsafe.Pointer(&_winIoMethod))
	}
	(*Tsqlite3_file)(unsafe.Pointer(id)).FpMethods = v1
	(*TwinFile)(unsafe.Pointer(pFile)).FpVfs = pVfs
	(*TwinFile)(unsafe.Pointer(pFile)).Fh = h
	if isReadonly != 0 {
		v1 = pFile + 28
		*(*Tu8)(unsafe.Pointer(v1)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v1))) | int32(2))
	}
	if flags&256 != 0 && Xsqlite3_uri_boolean(tls, zName, __ccgo_ts+4862, int32(SQLITE_POWERSAFE_OVERWRITE)) != 0 {
		v1 = pFile + 28
		*(*Tu8)(unsafe.Pointer(v1)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v1))) | int32(16))
	}
	(*TwinFile)(unsafe.Pointer(pFile)).FlastErrno = uint32(0)
	(*TwinFile)(unsafe.Pointer(pFile)).FzPath = zName
	(*TwinFile)(unsafe.Pointer(pFile)).FhMap = uintptr(0)
	(*TwinFile)(unsafe.Pointer(pFile)).FpMapRegion = uintptr(0)
	(*TwinFile)(unsafe.Pointer(pFile)).FmmapSize = 0
	(*TwinFile)(unsafe.Pointer(pFile)).FmmapSizeMax = _sqlite3Config.FszMmap
	return rc
}

func _winOpenSharedMemory(tls *libc.TLS, pDbFd uintptr) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var h THANDLE
	var nName, rc int32
	var p, pNew, pShmNode uintptr
	pShmNode = uintptr(0)
	rc = SQLITE_OK
	p = _sqlite3MallocZero(tls, uint64(40))
	if p == 0 {
		return int32(3082)
	}
	nName = _sqlite3Strlen30(tls, (*TwinFile)(unsafe.Pointer(pDbFd)).FzPath)
	pNew = _sqlite3MallocZero(tls, uint64(80)+uint64(int64(nName))+17)
	if pNew == 0 {
		Xsqlite3_free(tls, p)
		return int32(3082)
	}
	(*TwinShmNode)(unsafe.Pointer(pNew)).FzFilename = pNew + 1*80
	(*TwinShmNode)(unsafe.Pointer(pNew)).FhSharedShm = uintptr(18446744073709551615)
	(*TwinShmNode)(unsafe.Pointer(pNew)).FisUnlocked = int32(1)
	if _winIsUNCPath(tls, (*TwinFile)(unsafe.Pointer(pDbFd)).FzPath) != 0 || _winIsRemoteVolume(tls, (*TwinFile)(unsafe.Pointer(pDbFd)).FzPath) != 0 {
		(*TwinShmNode)(unsafe.Pointer(pNew)).FbUseSharedLockHandle = int32(1)
	} else {
		(*TwinShmNode)(unsafe.Pointer(pNew)).FbUseSharedLockHandle = 0
	}
	Xsqlite3_snprintf(tls, nName+15, (*TwinShmNode)(unsafe.Pointer(pNew)).FzFilename, __ccgo_ts+4667, libc.VaList(bp+8, (*TwinFile)(unsafe.Pointer(pDbFd)).FzPath))
	_winShmEnterMutex(tls)
	pShmNode = _winShmNodeList
	for {
		if !(pShmNode != 0) {
			break
		}
		if _sqlite3StrICmp(tls, (*TwinShmNode)(unsafe.Pointer(pShmNode)).FzFilename, (*TwinShmNode)(unsafe.Pointer(pNew)).FzFilename) == 0 {
			break
		}
		goto _1
	_1:
		;
		pShmNode = (*TwinShmNode)(unsafe.Pointer(pShmNode)).FpNext
	}
	if pShmNode == 0 {
		pShmNode = pNew
		if _sqlite3Config.FbCoreMutex != 0 {
			(*TwinShmNode)(unsafe.Pointer(pShmNode)).Fmutex = Xsqlite3_mutex_alloc(tls, SQLITE_MUTEX_FAST)
			if (*TwinShmNode)(unsafe.Pointer(pShmNode)).Fmutex == 0 {
				rc = int32(3082)
			}
		}
		if rc == SQLITE_OK {
			h = uintptr(18446744073709551615)
			(*TwinShmNode)(unsafe.Pointer(pShmNode)).FisReadonly = Xsqlite3_uri_boolean(tls, (*TwinFile)(unsafe.Pointer(pDbFd)).FzPath, __ccgo_ts+4674, 0)
			rc = _winHandleOpen(tls, (*TwinShmNode)(unsafe.Pointer(pNew)).FzFilename, unsafe.Pointer(pShmNode+32), unsafe.Pointer(&h))
			(*TwinShmNode)(unsafe.Pointer(pShmNode)).FhSharedShm = h
		}
		if rc == SQLITE_OK {
			(*TwinShmNode)(unsafe.Pointer(pShmNode)).FpNext = _winShmNodeList
			_winShmNodeList = pShmNode
			pNew = uintptr(0)
		} else {
			Xsqlite3_mutex_free(tls, (*TwinShmNode)(unsafe.Pointer(pShmNode)).Fmutex)
			if (*TwinShmNode)(unsafe.Pointer(pShmNode)).FhSharedShm != uintptr(18446744073709551615) {
				(*(*func(*libc.TLS, THANDLE) TBOOL)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(1)].FpCurrent})))(tls, (*TwinShmNode)(unsafe.Pointer(pShmNode)).FhSharedShm)
			}
		}
	}
	if rc == SQLITE_OK {
		Xsqlite3_mutex_enter(tls, (*TwinShmNode)(unsafe.Pointer(pShmNode)).Fmutex)
		(*TwinShm)(unsafe.Pointer(p)).FpShmNode = pShmNode
		(*TwinShm)(unsafe.Pointer(p)).FpWinShmNext = (*TwinShmNode)(unsafe.Pointer(pShmNode)).FpWinShmList
		(*TwinShmNode)(unsafe.Pointer(pShmNode)).FpWinShmList = p
		(*TwinFile)(unsafe.Pointer(pDbFd)).FpShm = p
		Xsqlite3_mutex_leave(tls, (*TwinShmNode)(unsafe.Pointer(pShmNode)).Fmutex)
	} else {
		if p != 0 {
			Xsqlite3_free(tls, p)
		}
	}
	_winShmLeaveMutex(tls)
	Xsqlite3_free(tls, pNew)
	if rc == SQLITE_OK && (*TwinShmNode)(unsafe.Pointer(pShmNode)).FbUseSharedLockHandle == 0 {
		(*TwinShm)(unsafe.Pointer(p)).FbReadonly = Xsqlite3_uri_boolean(tls, (*TwinFile)(unsafe.Pointer(pDbFd)).FzPath, __ccgo_ts+4674, 0)
		rc = _winHandleOpen(tls, (*TwinShmNode)(unsafe.Pointer(pShmNode)).FzFilename, unsafe.Pointer(p+24), unsafe.Pointer(p+16))
		if rc != SQLITE_OK {
			_winCloseSharedMemory(tls, pDbFd, 0)
		}
	}
	return rc
}

func _winRead(tls *libc.TLS, id uintptr, pBuf uintptr, amt int32, offset Tsqlite3_int64) (r int32) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var lastErrno TDWORD
	var nCopy, nRetry int32
	var pFile uintptr
	var _ TDWORD
	var _ TOVERLAPPED
	pFile = id
	nRetry = 0
	if offset < (*TwinFile)(unsafe.Pointer(pFile)).FmmapSize {
		if offset+int64(amt) <= (*TwinFile)(unsafe.Pointer(pFile)).FmmapSize {
			libc.Xmemcpy(tls, pBuf, (*TwinFile)(unsafe.Pointer(pFile)).FpMapRegion+uintptr(offset), uint64(amt))
			return SQLITE_OK
		} else {
			nCopy = int32((*TwinFile)(unsafe.Pointer(pFile)).FmmapSize - offset)
			libc.Xmemcpy(tls, pBuf, (*TwinFile)(unsafe.Pointer(pFile)).FpMapRegion+uintptr(offset), uint64(nCopy))
			pBuf = pBuf + uintptr(nCopy)
			amt = amt - nCopy
			offset = offset + int64(nCopy)
		}
	}
	*(*[32]byte)(unsafe.Pointer(bp)) = [32]byte{}
	(*(*TOVERLAPPED)(unsafe.Pointer(bp))).F__ccgo2_16.F__ccgo0_0.FOffset = uint32(int32(offset & int64(4294967295)))
	(*(*TOVERLAPPED)(unsafe.Pointer(bp))).F__ccgo2_16.F__ccgo0_0.FOffsetHigh = uint32(int32(offset >> int32(32) & int64(2147483647)))
	for !((*(*func(*libc.TLS, THANDLE, TLPVOID, TDWORD, TLPDWORD, TLPOVERLAPPED) TBOOL)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(35)].FpCurrent})))(tls, (*TwinFile)(unsafe.Pointer(pFile)).Fh, pBuf, uint32(amt), bp+32, bp) != 0) && (*(*func(*libc.TLS) TDWORD)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(14)].FpCurrent})))(tls) != 38 {
		if _winRetryIoerr(tls, unsafe.Pointer(&nRetry), unsafe.Pointer(&lastErrno)) != 0 {
			continue
		}
		(*TwinFile)(unsafe.Pointer(pFile)).FlastErrno = lastErrno
		return _winLogErrorAtLine(tls, int32(266), (*TwinFile)(unsafe.Pointer(pFile)).FlastErrno, __ccgo_ts+4550, (*TwinFile)(unsafe.Pointer(pFile)).FzPath, int32(51279))
	}
	_winLogIoerr(tls, nRetry, int32(51282))
	if *(*TDWORD)(unsafe.Pointer(bp + 32)) < uint32(amt) {
		libc.Xmemset(tls, pBuf+uintptr(*(*TDWORD)(unsafe.Pointer(bp + 32))), 0, uint64(uint32(amt)-*(*TDWORD)(unsafe.Pointer(bp + 32))))
		return int32(522)
	}
	return SQLITE_OK
}

func _winShmLock(tls *libc.TLS, fd uintptr, ofst int32, n int32, flags int32) (r int32) {
	var bExcl, rc, v2 int32
	var h THANDLE
	var mask Tu16
	var nMs TDWORD
	var p, pDbFd, pShm, pShm1, pShmNode uintptr
	pDbFd = fd
	p = (*TwinFile)(unsafe.Pointer(pDbFd)).FpShm
	rc = SQLITE_OK
	mask = uint16(uint32(1)<<(ofst+n) - uint32(1)<<ofst)
	if p == 0 {
		return int32(5130)
	}
	pShmNode = (*TwinShm)(unsafe.Pointer(p)).FpShmNode
	if pShmNode == 0 {
		return int32(5130)
	}
	if flags&1 != 0 && (int32((*TwinShm)(unsafe.Pointer(p)).FexclMask)|int32((*TwinShm)(unsafe.Pointer(p)).FsharedMask))&int32(mask) != 0 || flags == int32(6) && 0 == int32((*TwinShm)(unsafe.Pointer(p)).FsharedMask)&int32(mask) || flags == int32(10) {
		h = (*TwinShm)(unsafe.Pointer(p)).FhShm
		if flags&1 != 0 {
			if (*TwinShmNode)(unsafe.Pointer(pShmNode)).FbUseSharedLockHandle != 0 {
				h = (*TwinShmNode)(unsafe.Pointer(pShmNode)).FhSharedShm
				if flags&4 != 0 {
					Xsqlite3_mutex_enter(tls, (*TwinShmNode)(unsafe.Pointer(pShmNode)).Fmutex)
					pShm = (*TwinShmNode)(unsafe.Pointer(pShmNode)).FpWinShmList
					for {
						if !(pShm != 0) {
							break
						}
						if pShm != p && int32((*TwinShm)(unsafe.Pointer(pShm)).FsharedMask)&int32(mask) != 0 {
							h = uintptr(18446744073709551615)
							break
						}
						goto _1
					_1:
						;
						pShm = (*TwinShm)(unsafe.Pointer(pShm)).FpWinShmNext
					}
					Xsqlite3_mutex_leave(tls, (*TwinShmNode)(unsafe.Pointer(pShmNode)).Fmutex)
				}
			}
			if h != uintptr(18446744073709551615) {
				rc = _winHandleUnlock(tls, h, ofst+int32(120), n)
			}
			if rc == SQLITE_OK {
				(*TwinShm)(unsafe.Pointer(p)).FexclMask = uint16(int32((*TwinShm)(unsafe.Pointer(p)).FexclMask) & ^int32(mask))
				(*TwinShm)(unsafe.Pointer(p)).FsharedMask = uint16(int32((*TwinShm)(unsafe.Pointer(p)).FsharedMask) & ^int32(mask))
			}
		} else {
			if flags&8 != 0 {
				v2 = int32(1)
			} else {
				v2 = 0
			}
			bExcl = v2
			nMs = uint32(0)
			if (*TwinShmNode)(unsafe.Pointer(pShmNode)).FbUseSharedLockHandle != 0 {
				h = (*TwinShmNode)(unsafe.Pointer(pShmNode)).FhSharedShm
				Xsqlite3_mutex_enter(tls, (*TwinShmNode)(unsafe.Pointer(pShmNode)).Fmutex)
				pShm1 = (*TwinShmNode)(unsafe.Pointer(pShmNode)).FpWinShmList
				for {
					if !(pShm1 != 0) {
						break
					}
					if bExcl != 0 {
						if (int32((*TwinShm)(unsafe.Pointer(pShm1)).FsharedMask)|int32((*TwinShm)(unsafe.Pointer(pShm1)).FexclMask))&int32(mask) != 0 {
							rc = int32(SQLITE_BUSY)
							h = uintptr(18446744073709551615)
						}
					} else {
						if int32((*TwinShm)(unsafe.Pointer(pShm1)).FsharedMask)&int32(mask) != 0 {
							h = uintptr(18446744073709551615)
						} else {
							if int32((*TwinShm)(unsafe.Pointer(pShm1)).FexclMask)&int32(mask) != 0 {
								rc = int32(SQLITE_BUSY)
								h = uintptr(18446744073709551615)
							}
						}
					}
					goto _3
				_3:
					;
					pShm1 = (*TwinShm)(unsafe.Pointer(pShm1)).FpWinShmNext
				}
				Xsqlite3_mutex_leave(tls, (*TwinShmNode)(unsafe.Pointer(pShmNode)).Fmutex)
			}
			if h != uintptr(18446744073709551615) {
				rc = _winHandleLockTimeout(tls, h, uint32(ofst+int32(120)), uint32(n), bExcl, nMs)
			}
			if rc == SQLITE_OK {
				if bExcl != 0 {
					(*TwinShm)(unsafe.Pointer(p)).FexclMask = uint16(int32((*TwinShm)(unsafe.Pointer(p)).FexclMask) | int32(mask))
				} else {
					(*TwinShm)(unsafe.Pointer(p)).FsharedMask = uint16(int32((*TwinShm)(unsafe.Pointer(p)).FsharedMask) | int32(mask))
				}
			}
		}
	}
	return rc
}

func _winShmMap(tls *libc.TLS, fd uintptr, iRegion int32, szRegion int32, isWrite int32, pp uintptr) (r int32) {
	var apNew, p, pDbFd, pMap, pShm, pShmNode uintptr
	var flags, protect TDWORD
	var hMap, hShared THANDLE
	var iOffset, iOffset1, nByte Ti64
	var iOffsetShift, iOffsetShift1, rc int32
	var sz Tsqlite3_int64
	pDbFd = fd
	pShm = (*TwinFile)(unsafe.Pointer(pDbFd)).FpShm
	protect = uint32(PAGE_READWRITE)
	flags = uint32(6)
	rc = SQLITE_OK
	if !(pShm != 0) {
		rc = _winOpenSharedMemory(tls, pDbFd)
		if rc != SQLITE_OK {
			return rc
		}
		pShm = (*TwinFile)(unsafe.Pointer(pDbFd)).FpShm
	}
	pShmNode = (*TwinShm)(unsafe.Pointer(pShm)).FpShmNode
	Xsqlite3_mutex_enter(tls, (*TwinShmNode)(unsafe.Pointer(pShmNode)).Fmutex)
	if (*TwinShmNode)(unsafe.Pointer(pShmNode)).FisUnlocked != 0 {
		rc = _winLockSharedMemory(tls, pShmNode, uint32(0))
		if rc != SQLITE_OK {
			goto shmpage_out
		}
	}
	if (*TwinShmNode)(unsafe.Pointer(pShmNode)).FnRegion <= iRegion {
		hShared = (*TwinShmNode)(unsafe.Pointer(pShmNode)).FhSharedShm
		nByte = (int64(iRegion) + 1) * int64(szRegion)
		(*TwinShmNode)(unsafe.Pointer(pShmNode)).FszRegion = szRegion
		rc = _winHandleSize(tls, hShared, unsafe.Pointer(&sz))
		if rc != SQLITE_OK {
			rc = _winLogErrorAtLine(tls, rc, (*(*func(*libc.TLS) TDWORD)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(14)].FpCurrent})))(tls), __ccgo_ts+4687, (*TwinFile)(unsafe.Pointer(pDbFd)).FzPath, int32(53058))
			goto shmpage_out
		}
		if sz < nByte {
			if !(isWrite != 0) {
				goto shmpage_out
			}
			rc = _winHandleTruncate(tls, hShared, nByte)
			if rc != SQLITE_OK {
				rc = _winLogErrorAtLine(tls, rc, (*(*func(*libc.TLS) TDWORD)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(14)].FpCurrent})))(tls), __ccgo_ts+4698, (*TwinFile)(unsafe.Pointer(pDbFd)).FzPath, int32(53071))
				goto shmpage_out
			}
		}
		apNew = Xsqlite3_realloc64(tls, (*TwinShmNode)(unsafe.Pointer(pShmNode)).FaRegion, uint64(int64(iRegion)+int64(1))*16)
		if !(apNew != 0) {
			rc = int32(3082)
			goto shmpage_out
		}
		(*TwinShmNode)(unsafe.Pointer(pShmNode)).FaRegion = apNew
		if (*TwinShmNode)(unsafe.Pointer(pShmNode)).FisReadonly != 0 {
			protect = uint32(PAGE_READONLY)
			flags = uint32(SECTION_MAP_READ)
		}
		for (*TwinShmNode)(unsafe.Pointer(pShmNode)).FnRegion <= iRegion {
			hMap = uintptr(0)
			pMap = uintptr(0)
			hMap = (*(*func(*libc.TLS, THANDLE, TLPSECURITY_ATTRIBUTES, TDWORD, TDWORD, TDWORD, TLPCWSTR) THANDLE)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(4)].FpCurrent})))(tls, hShared, uintptr(0), protect, uint32(0), uint32(nByte), uintptr(0))
			if hMap != 0 {
				iOffset = int64((*TwinShmNode)(unsafe.Pointer(pShmNode)).FnRegion * szRegion)
				iOffsetShift = int32(iOffset % int64(_winSysInfo.FdwAllocationGranularity))
				pMap = (*(*func(*libc.TLS, THANDLE, TDWORD, TDWORD, TDWORD, TSIZE_T) TLPVOID)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(31)].FpCurrent})))(tls, hMap, flags, uint32(0), uint32(iOffset-int64(iOffsetShift)), uint64(int64(szRegion)+int64(iOffsetShift)))
			}
			if !(pMap != 0) {
				(*TwinShmNode)(unsafe.Pointer(pShmNode)).FlastErrno = (*(*func(*libc.TLS) TDWORD)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(14)].FpCurrent})))(tls)
				rc = _winLogErrorAtLine(tls, int32(5386), (*TwinShmNode)(unsafe.Pointer(pShmNode)).FlastErrno, __ccgo_ts+4709, (*TwinFile)(unsafe.Pointer(pDbFd)).FzPath, int32(53121))
				if hMap != 0 {
					(*(*func(*libc.TLS, THANDLE) TBOOL)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(1)].FpCurrent})))(tls, hMap)
				}
				goto shmpage_out
			}
			(*(*TShmRegion)(unsafe.Pointer((*TwinShmNode)(unsafe.Pointer(pShmNode)).FaRegion + uintptr((*TwinShmNode)(unsafe.Pointer(pShmNode)).FnRegion)*16))).FpMap = pMap
			(*(*TShmRegion)(unsafe.Pointer((*TwinShmNode)(unsafe.Pointer(pShmNode)).FaRegion + uintptr((*TwinShmNode)(unsafe.Pointer(pShmNode)).FnRegion)*16))).FhMap = hMap
			(*TwinShmNode)(unsafe.Pointer(pShmNode)).FnRegion = (*TwinShmNode)(unsafe.Pointer(pShmNode)).FnRegion + 1
		}
	}
	goto shmpage_out
shmpage_out:
	;
	if (*TwinShmNode)(unsafe.Pointer(pShmNode)).FnRegion > iRegion {
		iOffset1 = int64(iRegion) * int64(szRegion)
		iOffsetShift1 = int32(iOffset1 % int64(_winSysInfo.FdwAllocationGranularity))
		p = (*(*TShmRegion)(unsafe.Pointer((*TwinShmNode)(unsafe.Pointer(pShmNode)).FaRegion + uintptr(iRegion)*16))).FpMap
		*(*uintptr)(unsafe.Pointer(pp)) = p + uintptr(iOffsetShift1)
	} else {
		*(*uintptr)(unsafe.Pointer(pp)) = uintptr(0)
	}
	if (*TwinShmNode)(unsafe.Pointer(pShmNode)).FisReadonly != 0 && rc == SQLITE_OK {
		rc = int32(SQLITE_READONLY)
	}
	Xsqlite3_mutex_leave(tls, (*TwinShmNode)(unsafe.Pointer(pShmNode)).Fmutex)
	return rc
}

func _winShmPurge(tls *libc.TLS, pVfs uintptr, deleteFlag int32) {
	var bRc TBOOL
	var i int32
	var p, pp, v1 uintptr
	pp = uintptr(unsafe.Pointer(&_winShmNodeList))
	for {
		v1 = *(*uintptr)(unsafe.Pointer(pp))
		p = v1
		if !(v1 != 0) {
			break
		}
		if (*TwinShmNode)(unsafe.Pointer(p)).FpWinShmList == 0 {
			if (*TwinShmNode)(unsafe.Pointer(p)).Fmutex != 0 {
				Xsqlite3_mutex_free(tls, (*TwinShmNode)(unsafe.Pointer(p)).Fmutex)
			}
			i = 0
			for {
				if !(i < (*TwinShmNode)(unsafe.Pointer(p)).FnRegion) {
					break
				}
				bRc = (*(*func(*libc.TLS, TLPCVOID) TBOOL)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(40)].FpCurrent})))(tls, (*(*TShmRegion)(unsafe.Pointer((*TwinShmNode)(unsafe.Pointer(p)).FaRegion + uintptr(i)*16))).FpMap)
				bRc = (*(*func(*libc.TLS, THANDLE) TBOOL)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(1)].FpCurrent})))(tls, (*(*TShmRegion)(unsafe.Pointer((*TwinShmNode)(unsafe.Pointer(p)).FaRegion + uintptr(i)*16))).FhMap)
				_ = bRc
				goto _2
			_2:
				;
				i = i + 1
			}
			_winHandleClose(tls, (*TwinShmNode)(unsafe.Pointer(p)).FhSharedShm)
			if deleteFlag != 0 {
				_sqlite3BeginBenignMalloc(tls)
				_winDelete(tls, pVfs, (*TwinShmNode)(unsafe.Pointer(p)).FzFilename, 0)
				_sqlite3EndBenignMalloc(tls)
			}
			*(*uintptr)(unsafe.Pointer(pp)) = (*TwinShmNode)(unsafe.Pointer(p)).FpNext
			Xsqlite3_free(tls, (*TwinShmNode)(unsafe.Pointer(p)).FaRegion)
			Xsqlite3_free(tls, p)
		} else {
			pp = p + 72
		}
	}
}

func _winSync(tls *libc.TLS, id uintptr, flags int32) (r int32) {
	var pFile uintptr
	var rc TBOOL
	pFile = id
	_ = flags
	if (*TwinFile)(unsafe.Pointer(pFile)).FpMapRegion != 0 {
		if (*(*func(*libc.TLS, TLPCVOID, TSIZE_T) TBOOL)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(50)].FpCurrent})))(tls, (*TwinFile)(unsafe.Pointer(pFile)).FpMapRegion, uint64(0)) != 0 {
		} else {
			(*TwinFile)(unsafe.Pointer(pFile)).FlastErrno = (*(*func(*libc.TLS) TDWORD)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(14)].FpCurrent})))(tls)
			return _winLogErrorAtLine(tls, int32(6154), (*TwinFile)(unsafe.Pointer(pFile)).FlastErrno, __ccgo_ts+4604, (*TwinFile)(unsafe.Pointer(pFile)).FzPath, int32(51601))
		}
	}
	rc = (*(*func(*libc.TLS, THANDLE) TBOOL)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(6)].FpCurrent})))(tls, (*TwinFile)(unsafe.Pointer(pFile)).Fh)
	if rc != 0 {
		return SQLITE_OK
	} else {
		(*TwinFile)(unsafe.Pointer(pFile)).FlastErrno = (*(*func(*libc.TLS) TDWORD)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(14)].FpCurrent})))(tls)
		return _winLogErrorAtLine(tls, int32(1034), (*TwinFile)(unsafe.Pointer(pFile)).FlastErrno, __ccgo_ts+4613, (*TwinFile)(unsafe.Pointer(pFile)).FzPath, int32(51616))
	}
	return r
}

func _winUnlock(tls *libc.TLS, id uintptr, locktype int32) (r int32) {
	var pFile uintptr
	var rc, type1 int32
	pFile = id
	rc = SQLITE_OK
	type1 = int32((*TwinFile)(unsafe.Pointer(pFile)).Flocktype)
	if type1 >= 4 {
		_winUnlockFile(tls, unsafe.Pointer(pFile+16), uint32(_sqlite3PendingByte+int32(2)), uint32(0), uint32(SHARED_SIZE), uint32(0))
		if locktype == 1 && !(_winGetReadLock(tls, pFile, 0) != 0) {
			rc = _winLogErrorAtLine(tls, int32(2058), (*(*func(*libc.TLS) TDWORD)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(14)].FpCurrent})))(tls), __ccgo_ts+4652, (*TwinFile)(unsafe.Pointer(pFile)).FzPath, int32(51951))
		}
	}
	if type1 >= 2 {
		_winUnlockFile(tls, unsafe.Pointer(pFile+16), uint32(_sqlite3PendingByte+int32(1)), uint32(0), uint32(1), uint32(0))
	}
	if locktype == NO_LOCK && type1 >= 1 {
		_winUnlockReadLock(tls, pFile)
	}
	if type1 >= 3 {
		_winUnlockFile(tls, unsafe.Pointer(pFile+16), uint32(_sqlite3PendingByte), uint32(0), uint32(1), uint32(0))
	}
	(*TwinFile)(unsafe.Pointer(pFile)).Flocktype = uint8(locktype)
	return rc
}

func _winUnlockFile(tls *libc.TLS, phFile unsafe.Pointer, offsetLow TDWORD, offsetHigh TDWORD, numBytesLow TDWORD, numBytesHigh TDWORD) (r TBOOL) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var _ TOVERLAPPED
	*(*[32]byte)(unsafe.Pointer(bp)) = [32]byte{}
	(*(*TOVERLAPPED)(unsafe.Pointer(bp))).F__ccgo2_16.F__ccgo0_0.FOffset = offsetLow
	(*(*TOVERLAPPED)(unsafe.Pointer(bp))).F__ccgo2_16.F__ccgo0_0.FOffsetHigh = offsetHigh
	return (*(*func(*libc.TLS, THANDLE, TDWORD, TDWORD, TDWORD, TLPOVERLAPPED) TBOOL)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(39)].FpCurrent})))(tls, *(*uintptr)(phFile), uint32(0), numBytesLow, numBytesHigh, bp)
}

func _winUnlockReadLock(tls *libc.TLS, pFile uintptr) (r int32) {
	var lastErrno, v1 TDWORD
	var res int32
	var v2 bool
	res = _winUnlockFile(tls, unsafe.Pointer(pFile+16), uint32(_sqlite3PendingByte+int32(2)), uint32(0), uint32(SHARED_SIZE), uint32(0))
	if v2 = res == 0; v2 {
		v1 = (*(*func(*libc.TLS) TDWORD)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(14)].FpCurrent})))(tls)
		lastErrno = v1
	}
	if v2 && v1 != 158 {
		(*TwinFile)(unsafe.Pointer(pFile)).FlastErrno = lastErrno
		_winLogErrorAtLine(tls, int32(2058), (*TwinFile)(unsafe.Pointer(pFile)).FlastErrno, __ccgo_ts+4634, (*TwinFile)(unsafe.Pointer(pFile)).FzPath, int32(51709))
	}
	return res
}

func _winUtf8ToUnicode(tls *libc.TLS, zText uintptr) (r TLPWSTR) {
	var nChar int32
	var zWideText TLPWSTR
	nChar = (*(*func(*libc.TLS, TUINT, TDWORD, TLPCSTR, int32, TLPWSTR, int32) int32)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(33)].FpCurrent})))(tls, uint32(CP_UTF8), uint32(0), zText, -int32(1), uintptr(0), 0)
	if nChar == 0 {
		return uintptr(0)
	}
	zWideText = _sqlite3MallocZero(tls, uint64(nChar)*2)
	if zWideText == 0 {
		return uintptr(0)
	}
	nChar = (*(*func(*libc.TLS, TUINT, TDWORD, TLPCSTR, int32, TLPWSTR, int32) int32)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(33)].FpCurrent})))(tls, uint32(CP_UTF8), uint32(0), zText, -int32(1), zWideText, nChar)
	if nChar == 0 {
		Xsqlite3_free(tls, zWideText)
		zWideText = uintptr(0)
	}
	return zWideText
}

func _winWrite(tls *libc.TLS, id uintptr, pBuf uintptr, amt int32, offset Tsqlite3_int64) (r int32) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var aRem, pFile uintptr
	var lastErrno TDWORD
	var nRem, nRetry, rc int32
	var _ TDWORD
	var _ TOVERLAPPED
	rc = 0
	pFile = id
	nRetry = 0
	aRem = pBuf
	nRem = amt
	lastErrno = uint32(0)
	*(*[32]byte)(unsafe.Pointer(bp)) = [32]byte{}
	(*(*TOVERLAPPED)(unsafe.Pointer(bp))).F__ccgo2_16.F__ccgo0_0.FOffset = uint32(int32(offset & int64(4294967295)))
	(*(*TOVERLAPPED)(unsafe.Pointer(bp))).F__ccgo2_16.F__ccgo0_0.FOffsetHigh = uint32(int32(offset >> int32(32) & int64(2147483647)))
	for nRem > 0 {
		if !((*(*func(*libc.TLS, THANDLE, TLPCVOID, TDWORD, TLPDWORD, TLPOVERLAPPED) TBOOL)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(42)].FpCurrent})))(tls, (*TwinFile)(unsafe.Pointer(pFile)).Fh, aRem, uint32(nRem), bp+32, bp) != 0) {
			if _winRetryIoerr(tls, unsafe.Pointer(&nRetry), unsafe.Pointer(&lastErrno)) != 0 {
				continue
			}
			break
		}
		if *(*TDWORD)(unsafe.Pointer(bp + 32)) == 0 || *(*TDWORD)(unsafe.Pointer(bp + 32)) > uint32(nRem) {
			lastErrno = (*(*func(*libc.TLS) TDWORD)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(14)].FpCurrent})))(tls)
			break
		}
		offset = offset + int64(*(*TDWORD)(unsafe.Pointer(bp + 32)))
		(*(*TOVERLAPPED)(unsafe.Pointer(bp))).F__ccgo2_16.F__ccgo0_0.FOffset = uint32(int32(offset & int64(4294967295)))
		(*(*TOVERLAPPED)(unsafe.Pointer(bp))).F__ccgo2_16.F__ccgo0_0.FOffsetHigh = uint32(int32(offset >> int32(32) & int64(2147483647)))
		aRem = aRem + uintptr(*(*TDWORD)(unsafe.Pointer(bp + 32)))
		nRem = int32(uint32(nRem) - *(*TDWORD)(unsafe.Pointer(bp + 32)))
	}
	if nRem > 0 {
		(*TwinFile)(unsafe.Pointer(pFile)).FlastErrno = lastErrno
		rc = int32(1)
	}
	if rc != 0 {
		if (*TwinFile)(unsafe.Pointer(pFile)).FlastErrno == 39 || (*TwinFile)(unsafe.Pointer(pFile)).FlastErrno == 112 {
			return _winLogErrorAtLine(tls, int32(SQLITE_FULL), (*TwinFile)(unsafe.Pointer(pFile)).FlastErrno, __ccgo_ts+4558, (*TwinFile)(unsafe.Pointer(pFile)).FzPath, int32(51391))
		}
		return _winLogErrorAtLine(tls, int32(778), (*TwinFile)(unsafe.Pointer(pFile)).FlastErrno, __ccgo_ts+4568, (*TwinFile)(unsafe.Pointer(pFile)).FzPath, int32(51396))
	} else {
		_winLogIoerr(tls, nRetry, int32(51399))
	}
	return SQLITE_OK
}

func _winZeroSharedMemory(tls *libc.TLS, h THANDLE) (r int32) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var v1 int32
	var _ [8]Tu8
	var _ TDWORD
	var _ TOVERLAPPED
	*(*[8]Tu8)(unsafe.Pointer(bp)) = [8]Tu8{}
	*(*TDWORD)(unsafe.Pointer(bp + 8)) = uint32(0)
	*(*[32]byte)(unsafe.Pointer(bp + 16)) = [32]byte{}
	if !((*(*func(*libc.TLS, THANDLE, TLPCVOID, TDWORD, TLPDWORD, TLPOVERLAPPED) TBOOL)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(42)].FpCurrent})))(tls, h, bp, uint32(8), bp+8, bp+16) != 0) {
		if (*(*func(*libc.TLS) TDWORD)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(14)].FpCurrent})))(tls) != 997 || !(libc.XGetOverlappedResult(tls, h, bp+16, bp+8, int32(TRUE)) != 0) {
			*(*TDWORD)(unsafe.Pointer(bp + 8)) = uint32(0)
		}
	}
	if uint64(*(*TDWORD)(unsafe.Pointer(bp + 8))) == 8 {
		v1 = SQLITE_OK
	} else {
		v1 = int32(778)
	}
	return v1
}

func _writeJournalHdr(tls *libc.TLS, pPager uintptr) (r int32) {
	var ii, rc int32
	var nHeader, nWrite Tu32
	var zHeader uintptr
	var v2 Ti64
	rc = SQLITE_OK
	zHeader = (*TPager)(unsafe.Pointer(pPager)).FpTmpSpace
	nHeader = uint32((*TPager)(unsafe.Pointer(pPager)).FpageSize)
	if nHeader > (*TPager)(unsafe.Pointer(pPager)).FsectorSize {
		nHeader = (*TPager)(unsafe.Pointer(pPager)).FsectorSize
	}
	ii = 0
	for {
		if !(ii < (*TPager)(unsafe.Pointer(pPager)).FnSavepoint) {
			break
		}
		if (*(*TPagerSavepoint)(unsafe.Pointer((*TPager)(unsafe.Pointer(pPager)).FaSavepoint + uintptr(ii)*56))).FiHdrOffset == 0 {
			(*(*TPagerSavepoint)(unsafe.Pointer((*TPager)(unsafe.Pointer(pPager)).FaSavepoint + uintptr(ii)*56))).FiHdrOffset = (*TPager)(unsafe.Pointer(pPager)).FjournalOff
		}
		goto _1
	_1:
		;
		ii = ii + 1
	}
	v2 = _journalHdrOffset(tls, pPager)
	(*TPager)(unsafe.Pointer(pPager)).FjournalOff = v2
	(*TPager)(unsafe.Pointer(pPager)).FjournalHdr = v2
	if (*TPager)(unsafe.Pointer(pPager)).FnoSync != 0 || int32((*TPager)(unsafe.Pointer(pPager)).FjournalMode) == 4 || _sqlite3OsDeviceCharacteristics(tls, (*TPager)(unsafe.Pointer(pPager)).Ffd)&512 != 0 {
		libc.Xmemcpy(tls, zHeader, uintptr(unsafe.Pointer(&_aJournalMagic)), uint64(8))
		_sqlite3Put4byte(tls, unsafe.Pointer(zHeader+8), uint32(0xffffffff))
	} else {
		libc.Xmemset(tls, zHeader, 0, uint64(12))
	}
	if int32((*TPager)(unsafe.Pointer(pPager)).FjournalMode) != 4 {
		Xsqlite3_randomness(tls, int32(4), pPager+56)
	}
	_sqlite3Put4byte(tls, unsafe.Pointer(zHeader+uintptr(12)), (*TPager)(unsafe.Pointer(pPager)).FcksumInit)
	_sqlite3Put4byte(tls, unsafe.Pointer(zHeader+uintptr(16)), (*TPager)(unsafe.Pointer(pPager)).FdbOrigSize)
	_sqlite3Put4byte(tls, unsafe.Pointer(zHeader+uintptr(20)), (*TPager)(unsafe.Pointer(pPager)).FsectorSize)
	_sqlite3Put4byte(tls, unsafe.Pointer(zHeader+uintptr(24)), uint32((*TPager)(unsafe.Pointer(pPager)).FpageSize))
	libc.Xmemset(tls, zHeader+uintptr(28), 0, uint64(nHeader)-uint64(28))
	nWrite = uint32(0)
	for {
		if !(rc == SQLITE_OK && nWrite < (*TPager)(unsafe.Pointer(pPager)).FsectorSize) {
			break
		}
		rc = _sqlite3OsWrite(tls, (*TPager)(unsafe.Pointer(pPager)).Fjfd, zHeader, int32(nHeader), (*TPager)(unsafe.Pointer(pPager)).FjournalOff)
		*(*Ti64)(unsafe.Pointer(pPager + 96)) += int64(nHeader)
		goto _3
	_3:
		;
		nWrite = nWrite + nHeader
	}
	return rc
}
