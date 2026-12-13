//go:build linux && arm64

// Code generated from modernc.org/sqlite v1.63.0. DO NOT EDIT.
package sqlpart11

import (
	libc "modernc.org/libc"
	unsafe "unsafe"
)

var _ unsafe.Pointer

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
func callbackXsqlite3_file_control() func(tls *libc.TLS, db uintptr, zDbName uintptr, op int32, pArg uintptr) (r int32) {
	return Xsqlite3_file_control
}
func callbackXsqlite3_get_auxdata() func(tls *libc.TLS, pCtx uintptr, iArg int32) (r uintptr) {
	return Xsqlite3_get_auxdata
}
func callbackXsqlite3_hard_heap_limit64() func(tls *libc.TLS, n Tsqlite3_int64) (r Tsqlite3_int64) {
	return Xsqlite3_hard_heap_limit64
}
func callbackXsqlite3_keyword_count() func(tls *libc.TLS) (r int32)        { return Xsqlite3_keyword_count }
func callbackXsqlite3_mutex_try() func(tls *libc.TLS, p uintptr) (r int32) { return Xsqlite3_mutex_try }
func callbackXsqlite3_next_stmt() func(tls *libc.TLS, pDb uintptr, pStmt uintptr) (r uintptr) {
	return Xsqlite3_next_stmt
}
func callbackXsqlite3_open_v2() func(tls *libc.TLS, filename uintptr, ppDb uintptr, flags int32, zVfs uintptr) int32 {
	return Xsqlite3_open_v2
}
func callbackXsqlite3_prepare_v3() func(tls *libc.TLS, db uintptr, zSql uintptr, nBytes int32, prepFlags uint32, ppStmt uintptr, pzTail uintptr) int32 {
	return Xsqlite3_prepare_v3
}
func callbackXsqlite3_result_null() func(tls *libc.TLS, pCtx uintptr) { return Xsqlite3_result_null }
func callbackXsqlite3_vtab_in_first() func(tls *libc.TLS, pVal uintptr, ppOut uintptr) (r int32) {
	return Xsqlite3_vtab_in_first
}
func callback_nocaseCollatingFunc() func(tls *libc.TLS, NotUsed uintptr, nKey1 int32, pKey1 uintptr, nKey2 int32, pKey2 uintptr) (r1 int32) {
	return _nocaseCollatingFunc
}
func callbackXsqlite3_backup_init() func(tls *libc.TLS, pDestDb uintptr, zDestDb uintptr, pSrcDb uintptr, zSrcDb uintptr) (r uintptr) {
	return Xsqlite3_backup_init
}
func callbackXsqlite3_vsnprintf() func(tls *libc.TLS, n int32, zBuf uintptr, zFormat uintptr, ap Tva_list) (r uintptr) {
	return Xsqlite3_vsnprintf
}
func callbackXsqlite3_db_config() func(tls *libc.TLS, db uintptr, op int32, va uintptr) (r int32) {
	return Xsqlite3_db_config
}
func callbackXsqlite3_stmt_busy() func(tls *libc.TLS, pStmt uintptr) (r int32) {
	return Xsqlite3_stmt_busy
}
func callback_rtrimCollFunc() func(tls *libc.TLS, pUser uintptr, nKey1 int32, pKey1 uintptr, nKey2 int32, pKey2 uintptr) (r int32) {
	return _rtrimCollFunc
}
func callbackXsqlite3_stmt_readonly() func(tls *libc.TLS, pStmt uintptr) (r int32) {
	return Xsqlite3_stmt_readonly
}
func callbackXsqlite3_db_cacheflush() func(tls *libc.TLS, db uintptr) (r int32) {
	return Xsqlite3_db_cacheflush
}
func callbackXsqlite3_db_name() func(tls *libc.TLS, db uintptr, N int32) (r uintptr) {
	return Xsqlite3_db_name
}
func callbackXsqlite3_set_auxdata() func(tls *libc.TLS, pCtx uintptr, iArg int32, pAux uintptr, __ccgo_fp_xDelete uintptr) {
	return Xsqlite3_set_auxdata
}
func callbackXsqlite3_txn_state() func(tls *libc.TLS, db uintptr, zSchema uintptr) (r int32) {
	return Xsqlite3_txn_state
}

//go:linkname Xsqlite3_stricmp goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_stricmp
func Xsqlite3_stricmp(tls *libc.TLS, zLeft uintptr, zRight uintptr) (r int32)

//go:linkname __ccgo_ts goforj.dev/sqlite/internal/engine/sqlbase.__ccgo_ts
var __ccgo_ts uintptr

//go:linkname _sqlite3BtreeGetFilename goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3BtreeGetFilename
func _sqlite3BtreeGetFilename(tls *libc.TLS, p uintptr) (r uintptr)

//go:linkname Xsqlite3_mutex_enter goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_mutex_enter
func Xsqlite3_mutex_enter(tls *libc.TLS, p uintptr)

//go:linkname _btreeEnterAll goforj.dev/sqlite/internal/engine/sqlpart6._btreeEnterAll
func _btreeEnterAll(tls *libc.TLS, db uintptr)

//go:linkname _sqlite3BtreePager goforj.dev/sqlite/internal/engine/sqlbase._sqlite3BtreePager
func _sqlite3BtreePager(tls *libc.TLS, p uintptr) (r uintptr)

//go:linkname _sqlite3Config goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Config
var _sqlite3Config TSqlite3Config

//go:linkname _sqlite3MallocSize goforj.dev/sqlite/internal/engine/sqlbase._sqlite3MallocSize
func _sqlite3MallocSize(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _btreeLeaveAll goforj.dev/sqlite/internal/engine/sqlpart6._btreeLeaveAll
func _btreeLeaveAll(tls *libc.TLS, db uintptr)

//go:linkname Xsqlite3_msize goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_msize
func Xsqlite3_msize(tls *libc.TLS, p uintptr) (r Tsqlite3_uint64)

//go:linkname _sqlite3DeleteTrigger goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3DeleteTrigger
func _sqlite3DeleteTrigger(tls *libc.TLS, db unsafe.Pointer, pTrigger uintptr)

//go:linkname _sqlite3DeleteTable goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3DeleteTable
func _sqlite3DeleteTable(tls *libc.TLS, db unsafe.Pointer, pTable uintptr)

//go:linkname _sqlite3VdbeDelete goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3VdbeDelete
func _sqlite3VdbeDelete(tls *libc.TLS, p uintptr)

//go:linkname Xsqlite3_mutex_leave goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_mutex_leave
func Xsqlite3_mutex_leave(tls *libc.TLS, p uintptr)

//go:linkname _unlockBtreeMutex goforj.dev/sqlite/internal/engine/sqlbase._unlockBtreeMutex
func _unlockBtreeMutex(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3BtreeGetReserveNoMutex goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3BtreeGetReserveNoMutex
func _sqlite3BtreeGetReserveNoMutex(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _sqlite3BtreeLeave goforj.dev/sqlite/internal/engine/sqlbase._sqlite3BtreeLeave
func _sqlite3BtreeLeave(tls *libc.TLS, p uintptr)

//go:linkname _pcache1Free goforj.dev/sqlite/internal/engine/sqlbase._pcache1Free
func _pcache1Free(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3OsFileSize goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3OsFileSize
func _sqlite3OsFileSize(tls *libc.TLS, id uintptr, pSize uintptr) (r int32)

//go:linkname _pcache1_g goforj.dev/sqlite/internal/engine/sqlbase._pcache1_g
var _pcache1_g TPCacheGlobal

//go:linkname _sqlite3StatusHighwater goforj.dev/sqlite/internal/engine/sqlbase._sqlite3StatusHighwater
func _sqlite3StatusHighwater(tls *libc.TLS, op int32, X int32)

//go:linkname _sqlite3StatusUp goforj.dev/sqlite/internal/engine/sqlbase._sqlite3StatusUp
func _sqlite3StatusUp(tls *libc.TLS, op int32, N int32)

//go:linkname _sqlite3Malloc goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Malloc
func _sqlite3Malloc(tls *libc.TLS, n Tu64) (r uintptr)

//go:linkname _pager_reset goforj.dev/sqlite/internal/engine/sqlpart10._pager_reset
func _pager_reset(tls *libc.TLS, pPager uintptr)

//go:linkname _numberOfCachePages goforj.dev/sqlite/internal/engine/sqlpart10._numberOfCachePages
func _numberOfCachePages(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _sqlite3PendingByte goforj.dev/sqlite/internal/engine/sqlbase._sqlite3PendingByte
var _sqlite3PendingByte int32

//go:linkname _pagerFixMaplimit goforj.dev/sqlite/internal/engine/sqlpart9._pagerFixMaplimit
func _pagerFixMaplimit(tls *libc.TLS, pPager uintptr)

//go:linkname _sqlite3OsFileControl goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3OsFileControl
func _sqlite3OsFileControl(tls *libc.TLS, id uintptr, op int32, pArg uintptr) (r int32)

//go:linkname Xsqlite3_initialize goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_initialize
func Xsqlite3_initialize(tls *libc.TLS) (r int32)

//go:linkname _mem0 goforj.dev/sqlite/internal/engine/sqlbase._mem0
var _mem0 TMem0Global

//go:linkname _sqlite3MallocZero goforj.dev/sqlite/internal/engine/sqlbase._sqlite3MallocZero
func _sqlite3MallocZero(tls *libc.TLS, n Tu64) (r uintptr)

//go:linkname _sqlite3MutexAlloc goforj.dev/sqlite/internal/engine/sqlbase._sqlite3MutexAlloc
func _sqlite3MutexAlloc(tls *libc.TLS, id int32) (r uintptr)

//go:linkname Xsqlite3_free goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_free
func Xsqlite3_free(tls *libc.TLS, p uintptr)

//go:linkname _aHardLimit goforj.dev/sqlite/internal/engine/sqlbase._aHardLimit
var _aHardLimit [15]int32

//go:linkname _sqlite3StdType goforj.dev/sqlite/internal/engine/sqlbase._sqlite3StdType
var _sqlite3StdType [6]uintptr

//go:linkname _sqlite3HashInit goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3HashInit
func _sqlite3HashInit(tls *libc.TLS, pNew unsafe.Pointer)

//go:linkname _createCollation goforj.dev/sqlite/internal/engine/sqlpart6._createCollation
func _createCollation(tls *libc.TLS, db uintptr, zName uintptr, enc Tu8, pCtx uintptr, __ccgo_fp_xCompare uintptr, __ccgo_fp_xDel uintptr) (r int32)

//go:linkname _sqlite3StrBINARY goforj.dev/sqlite/internal/engine/sqlbase._sqlite3StrBINARY
var _sqlite3StrBINARY [7]uint8

//go:linkname _sqlite3ReportError goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ReportError
func _sqlite3ReportError(tls *libc.TLS, iErr int32, lineno int32, zType uintptr) (r int32)

//go:linkname Xsqlite3_mprintf goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_mprintf
func Xsqlite3_mprintf(tls *libc.TLS, zFormat uintptr, va uintptr) (r uintptr)

//go:linkname _sqlite3CtypeMap goforj.dev/sqlite/internal/engine/sqlbase._sqlite3CtypeMap
var _sqlite3CtypeMap [256]uint8

//go:linkname _sqlite3HexToInt goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3HexToInt
func _sqlite3HexToInt(tls *libc.TLS, h int32) (r Tu8)

//go:linkname _aCacheMode goforj.dev/sqlite/internal/engine/sqlbase._aCacheMode
var _aCacheMode [3]struct {
	Fz    uintptr
	Fmode int32
}

//go:linkname _aOpenMode goforj.dev/sqlite/internal/engine/sqlbase._aOpenMode
var _aOpenMode [5]struct {
	Fz    uintptr
	Fmode int32
}

//go:linkname Xsqlite3_vfs_find goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_vfs_find
func Xsqlite3_vfs_find(tls *libc.TLS, zVfs uintptr) (r uintptr)

//go:linkname _databaseName goforj.dev/sqlite/internal/engine/sqlpart8._databaseName
func _databaseName(tls *libc.TLS, zName uintptr) (r uintptr)

//go:linkname _sqlite3OomFault goforj.dev/sqlite/internal/engine/sqlbase._sqlite3OomFault
func _sqlite3OomFault(tls *libc.TLS, db uintptr) (r uintptr)

//go:linkname _sqlite3ErrorWithMsg goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3ErrorWithMsg
func _sqlite3ErrorWithMsg(tls *libc.TLS, db uintptr, err_code int32, zFormat uintptr, va uintptr)

//go:linkname _sqlite3SharedCacheList goforj.dev/sqlite/internal/engine/sqlbase._sqlite3SharedCacheList
var _sqlite3SharedCacheList uintptr

//go:linkname _sqlite3PagerFilename goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3PagerFilename
func _sqlite3PagerFilename(tls *libc.TLS, pPager uintptr, nullIfMemDb int32) (r uintptr)

//go:linkname _sqlite3DbStrDup goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbStrDup
func _sqlite3DbStrDup(tls *libc.TLS, db uintptr, z uintptr) (r uintptr)

//go:linkname _sqlite3DbMallocRaw goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbMallocRaw
func _sqlite3DbMallocRaw(tls *libc.TLS, db uintptr, n Tu64) (r uintptr)

//go:linkname _sqlite3DbFree__ccgo_gp goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbFree__ccgo_gp
func _sqlite3DbFree__ccgo_gp(tls *libc.TLS, db unsafe.Pointer, p uintptr)

//go:linkname Xsqlite3_uri_boolean goforj.dev/sqlite/internal/engine/sqlpart8.Xsqlite3_uri_boolean
func Xsqlite3_uri_boolean(tls *libc.TLS, zFilename uintptr, zParam uintptr, bDflt int32) (r int32)

//go:linkname _sqlite3OsOpen goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3OsOpen
func _sqlite3OsOpen(tls *libc.TLS, pVfs uintptr, zPath uintptr, pFile uintptr, flags int32, pFlagsOut uintptr) (r int32)

//go:linkname _sqlite3OsDeviceCharacteristics goforj.dev/sqlite/internal/engine/sqlpart1._sqlite3OsDeviceCharacteristics
func _sqlite3OsDeviceCharacteristics(tls *libc.TLS, id uintptr) (r int32)

//go:linkname _sqlite3SectorSize goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3SectorSize
func _sqlite3SectorSize(tls *libc.TLS, pFile uintptr) (r int32)

//go:linkname _subjRequiresPage goforj.dev/sqlite/internal/engine/sqlpart10._subjRequiresPage
func _subjRequiresPage(tls *libc.TLS, pPg uintptr) (r int32)

//go:linkname _subjournalPage goforj.dev/sqlite/internal/engine/sqlpart10._subjournalPage
func _subjournalPage(tls *libc.TLS, pPg uintptr) (r int32)

//go:linkname _pagerWalFrames goforj.dev/sqlite/internal/engine/sqlpart10._pagerWalFrames
func _pagerWalFrames(tls *libc.TLS, pPager uintptr, pList uintptr, nTruncate TPgno, isCommit int32) (r int32)

//go:linkname _syncJournal goforj.dev/sqlite/internal/engine/sqlinit._syncJournal
func _syncJournal(tls *libc.TLS, pPager uintptr, newHdr int32) (r int32)

//go:linkname _sqlite3OsFileControlHint goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3OsFileControlHint
func _sqlite3OsFileControlHint(tls *libc.TLS, id uintptr, op int32, pArg uintptr)

//go:linkname _pager_write_changecounter goforj.dev/sqlite/internal/engine/sqlpart10._pager_write_changecounter
func _pager_write_changecounter(tls *libc.TLS, pPg uintptr)

//go:linkname _sqlite3OsWrite goforj.dev/sqlite/internal/engine/sqlbase._sqlite3OsWrite
func _sqlite3OsWrite(tls *libc.TLS, id uintptr, pBuf uintptr, amt int32, offset Ti64) (r int32)

//go:linkname _sqlite3PagerGet goforj.dev/sqlite/internal/engine/sqlbase._sqlite3PagerGet
func _sqlite3PagerGet(tls *libc.TLS, pPager uintptr, pgno TPgno, ppPage uintptr, flags int32) (r int32)

//go:linkname _sqlite3BitvecTestNotNull goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3BitvecTestNotNull
func _sqlite3BitvecTestNotNull(tls *libc.TLS, p uintptr, i Tu32) (r int32)

//go:linkname _MemJournalMethods goforj.dev/sqlite/internal/engine/sqlbase._MemJournalMethods
var _MemJournalMethods Tsqlite3_io_methods

//go:linkname _writeJournalHdr goforj.dev/sqlite/internal/engine/sqlpart1._writeJournalHdr
func _writeJournalHdr(tls *libc.TLS, pPager uintptr) (r int32)

//go:linkname _sqlite3BitvecDestroy goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3BitvecDestroy
func _sqlite3BitvecDestroy(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3PcacheMakeDirty goforj.dev/sqlite/internal/engine/sqlpart4._sqlite3PcacheMakeDirty
func _sqlite3PcacheMakeDirty(tls *libc.TLS, p uintptr)

//go:linkname _write32bits goforj.dev/sqlite/internal/engine/sqlpart10._write32bits
func _write32bits(tls *libc.TLS, fd uintptr, offset Ti64, val Tu32) (r int32)

//go:linkname _sqlite3BitvecSet goforj.dev/sqlite/internal/engine/sqlpart1._sqlite3BitvecSet
func _sqlite3BitvecSet(tls *libc.TLS, p uintptr, i Tu32) (r int32)

//go:linkname _addToSavepointBitvecs goforj.dev/sqlite/internal/engine/sqlpart10._addToSavepointBitvecs
func _addToSavepointBitvecs(tls *libc.TLS, pPager uintptr, pgno TPgno) (r int32)

//go:linkname _sqlite3PagerUnrefNotNull goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3PagerUnrefNotNull
func _sqlite3PagerUnrefNotNull(tls *libc.TLS, pPg uintptr)

//go:linkname _sqlite3PcacheFetchFinish goforj.dev/sqlite/internal/engine/sqlpart4._sqlite3PcacheFetchFinish
func _sqlite3PcacheFetchFinish(tls *libc.TLS, pCache uintptr, pgno TPgno, pPage uintptr) (r uintptr)

//go:linkname _sqlite3Put4byte goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Put4byte
func _sqlite3Put4byte(tls *libc.TLS, p unsafe.Pointer, v Tu32)

//go:linkname _sqlite3PcacheMakeClean goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3PcacheMakeClean
func _sqlite3PcacheMakeClean(tls *libc.TLS, p uintptr)

//go:linkname _pager_error goforj.dev/sqlite/internal/engine/sqlpart5._pager_error
func _pager_error(tls *libc.TLS, pPager uintptr, rc int32) (r int32)

//go:linkname _sqlite3OsClose goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3OsClose
func _sqlite3OsClose(tls *libc.TLS, pId uintptr)

//go:linkname _sqlite3WalFindFrame goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3WalFindFrame
func _sqlite3WalFindFrame(tls *libc.TLS, pWal uintptr, pgno TPgno, piRead uintptr) (r int32)

//go:linkname _sqlite3OsFetch goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3OsFetch
func _sqlite3OsFetch(tls *libc.TLS, id uintptr, iOff Ti64, iAmt int32, pp uintptr) (r int32)

//go:linkname _sqlite3OsUnfetch goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3OsUnfetch
func _sqlite3OsUnfetch(tls *libc.TLS, id uintptr, iOff Ti64, p uintptr) (r int32)

//go:linkname _sqlite3PcacheRelease goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3PcacheRelease
func _sqlite3PcacheRelease(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3BeginBenignMalloc goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3BeginBenignMalloc
func _sqlite3BeginBenignMalloc(tls *libc.TLS)

//go:linkname _sqlite3EndBenignMalloc goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3EndBenignMalloc
func _sqlite3EndBenignMalloc(tls *libc.TLS)

//go:linkname _sqlite3OsRead goforj.dev/sqlite/internal/engine/sqlbase._sqlite3OsRead
func _sqlite3OsRead(tls *libc.TLS, id uintptr, pBuf uintptr, amt int32, offset Ti64) (r int32)

//go:linkname _sqlite3PcacheDrop goforj.dev/sqlite/internal/engine/sqlpart4._sqlite3PcacheDrop
func _sqlite3PcacheDrop(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3JournalIsInMemory goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3JournalIsInMemory
func _sqlite3JournalIsInMemory(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _sqlite3OsTruncate goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3OsTruncate
func _sqlite3OsTruncate(tls *libc.TLS, id uintptr, size Ti64) (r int32)

//go:linkname _walSehTry goforj.dev/sqlite/internal/engine/sqlpart3._walSehTry
func _walSehTry(tls *libc.TLS, pWal uintptr, __ccgo_fp_xBody uintptr, pArg uintptr, __ccgo_fp_xOnFault uintptr) (r int32)

//go:linkname _walIndexHdr goforj.dev/sqlite/internal/engine/sqlpart8._walIndexHdr
func _walIndexHdr(tls *libc.TLS, pWal uintptr) (r uintptr)

//go:linkname _walFramePage goforj.dev/sqlite/internal/engine/sqlpart4._walFramePage
func _walFramePage(tls *libc.TLS, iFrame Tu32) (r int32)

//go:linkname _modernc_seh_inject goforj.dev/sqlite/internal/engine/sqlbase._modernc_seh_inject
func _modernc_seh_inject(tls *libc.TLS, pWal uintptr)

//go:linkname _walHashGet goforj.dev/sqlite/internal/engine/sqlpart10._walHashGet
func _walHashGet(tls *libc.TLS, pWal uintptr, iHash int32, pLoc uintptr) (r int32)

//go:linkname _sqlite3Get4byte goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Get4byte
func _sqlite3Get4byte(tls *libc.TLS, p unsafe.Pointer) (r Tu32)

//go:linkname _journalHdrOffset goforj.dev/sqlite/internal/engine/sqlpart10._journalHdrOffset
func _journalHdrOffset(tls *libc.TLS, pPager uintptr) (r Ti64)

//go:linkname _aJournalMagic goforj.dev/sqlite/internal/engine/sqlbase._aJournalMagic
var _aJournalMagic [8]uint8

//go:linkname _pager_end_transaction goforj.dev/sqlite/internal/engine/sqlinit._pager_end_transaction
func _pager_end_transaction(tls *libc.TLS, pPager uintptr, hasSuper int32, bCommit int32) (r int32)

//go:linkname _sqlite3OsAccess goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3OsAccess
func _sqlite3OsAccess(tls *libc.TLS, pVfs uintptr, zPath uintptr, flags int32, pResOut uintptr) (r int32)

//go:linkname _pager_truncate goforj.dev/sqlite/internal/engine/sqlinit._pager_truncate
func _pager_truncate(tls *libc.TLS, pPager uintptr, nPage TPgno) (r int32)

//go:linkname _sqlite3PagerSync goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3PagerSync
func _sqlite3PagerSync(tls *libc.TLS, pPager uintptr, zSuper uintptr) (r int32)

//go:linkname _sqlite3OsDelete goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3OsDelete
func _sqlite3OsDelete(tls *libc.TLS, pVfs uintptr, zPath uintptr, dirSync int32) (r int32)

//go:linkname Xsqlite3_log goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_log
func Xsqlite3_log(tls *libc.TLS, iErrCode int32, zFormat uintptr, va uintptr)

//go:linkname _pager_unlock goforj.dev/sqlite/internal/engine/sqlinit._pager_unlock
func _pager_unlock(tls *libc.TLS, pPager uintptr)

//go:linkname _btreeInitPage goforj.dev/sqlite/internal/engine/sqlpart8._btreeInitPage
func _btreeInitPage(tls *libc.TLS, pPage uintptr) (r int32)

//go:linkname _sqlite3WalCheckpoint goforj.dev/sqlite/internal/engine/sqlbase._sqlite3WalCheckpoint
func _sqlite3WalCheckpoint(tls *libc.TLS, pWal uintptr, db uintptr, eMode int32, __ccgo_fp_xBusy uintptr, pBusyArg uintptr, sync_flags int32, nBuf int32, zBuf uintptr, pnLog uintptr, pnCkpt uintptr) (r int32)

//go:linkname _walLimitSize goforj.dev/sqlite/internal/engine/sqlpart10._walLimitSize
func _walLimitSize(tls *libc.TLS, pWal uintptr, nMax Ti64)

//go:linkname _walIndexClose goforj.dev/sqlite/internal/engine/sqlpart4._walIndexClose
func _walIndexClose(tls *libc.TLS, pWal uintptr, isDelete int32)

//go:linkname _pagerSyncHotJournal goforj.dev/sqlite/internal/engine/sqlpart10._pagerSyncHotJournal
func _pagerSyncHotJournal(tls *libc.TLS, pPager uintptr) (r int32)

//go:linkname _sqlite3DbMallocZero goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbMallocZero
func _sqlite3DbMallocZero(tls *libc.TLS, db uintptr, n Tu64) (r uintptr)

//go:linkname _sqlite3BtreeSetCacheSize goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3BtreeSetCacheSize
func _sqlite3BtreeSetCacheSize(tls *libc.TLS, p uintptr, mxPage int32) (r int32)

//go:linkname _sqlite3Error goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3Error
func _sqlite3Error(tls *libc.TLS, db uintptr, err_code int32)

//go:linkname _sqlite3SchemaClear goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3SchemaClear
func _sqlite3SchemaClear(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3SetTextEncoding goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3SetTextEncoding
func _sqlite3SetTextEncoding(tls *libc.TLS, db uintptr, enc Tu8)

//go:linkname Xsqlite3_overload_function goforj.dev/sqlite/internal/engine/sqlpart6.Xsqlite3_overload_function
func Xsqlite3_overload_function(tls *libc.TLS, db uintptr, zName uintptr, nArg int32) (r int32)

//go:linkname Xsqlite3_errcode goforj.dev/sqlite/internal/engine/sqlpart3.Xsqlite3_errcode
func Xsqlite3_errcode(tls *libc.TLS, db uintptr) (r int32)

//go:linkname _sqlite3BuiltinExtensions goforj.dev/sqlite/internal/engine/sqlbase._sqlite3BuiltinExtensions
var _sqlite3BuiltinExtensions [5]uintptr

//go:linkname _sqlite3Autoext goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Autoext
var _sqlite3Autoext Tsqlite3AutoExtList

//go:linkname _sqlite3Apis goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Apis
var _sqlite3Apis Tsqlite3_api_routines

//go:linkname _setupLookaside goforj.dev/sqlite/internal/engine/sqlinit._setupLookaside
func _setupLookaside(tls *libc.TLS, db uintptr, pBuf uintptr, sz int32, cnt int32) (r int32)

//go:linkname Xsqlite3_wal_autocheckpoint goforj.dev/sqlite/internal/engine/sqlpart10.Xsqlite3_wal_autocheckpoint
func Xsqlite3_wal_autocheckpoint(tls *libc.TLS, db uintptr, nFrame int32) (r int32)

//go:linkname _sqlite3Close goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3Close
func _sqlite3Close(tls *libc.TLS, db uintptr, forceZombie int32) (r int32)

//go:linkname _sqlite3_prepare_v3__ccgo_gp goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3_prepare_v3__ccgo_gp
func _sqlite3_prepare_v3__ccgo_gp(tls *libc.TLS, db uintptr, zSql uintptr, nBytes int32, prepFlags uint32, ppStmt unsafe.Pointer, pzTail uintptr) (r int32)

//go:linkname _sqlite3VdbeMemSetNull goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeMemSetNull
func _sqlite3VdbeMemSetNull(tls *libc.TLS, pMem uintptr)

//go:linkname _valueFromValueList goforj.dev/sqlite/internal/engine/sqlpart10._valueFromValueList
func _valueFromValueList(tls *libc.TLS, pVal uintptr, ppOut uintptr, bNext int32) (r int32)

//go:linkname Xsqlite3_aggregate_context goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_aggregate_context
func Xsqlite3_aggregate_context(tls *libc.TLS, p uintptr, nByte int32) (r uintptr)

//go:linkname _aType goforj.dev/sqlite/internal/engine/sqlbase._aType
var _aType [64]Tu8

//go:linkname _sqlite3VdbeMemSetInt64 goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeMemSetInt64
func _sqlite3VdbeMemSetInt64(tls *libc.TLS, pMem uintptr, val Ti64)

//go:linkname _fts5InitVtab goforj.dev/sqlite/internal/engine/sqlpart3._fts5InitVtab
func _fts5InitVtab(tls *libc.TLS, bCreate int32, db uintptr, pAux uintptr, argc int32, argv uintptr, ppVTab uintptr, pzErr uintptr) (r int32)

//go:linkname _jsonParseReset goforj.dev/sqlite/internal/engine/sqlpart2._jsonParseReset
func _jsonParseReset(tls *libc.TLS, pParse unsafe.Pointer)

//go:linkname _jsonStringReset goforj.dev/sqlite/internal/engine/sqlpart5._jsonStringReset
func _jsonStringReset(tls *libc.TLS, p uintptr)

//go:linkname Xsqlite3_result_value goforj.dev/sqlite/internal/engine/sqlpart9.Xsqlite3_result_value
func Xsqlite3_result_value(tls *libc.TLS, pCtx uintptr, pValue uintptr)

//go:linkname _sqlite3VdbeMemRelease goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeMemRelease
func _sqlite3VdbeMemRelease(tls *libc.TLS, p uintptr)

//go:linkname Xsqlite3_strnicmp goforj.dev/sqlite/internal/engine/sqlpart2.Xsqlite3_strnicmp
func Xsqlite3_strnicmp(tls *libc.TLS, zLeft uintptr, zRight uintptr, N int32) (r int32)

//go:linkname _pcache1PinPage goforj.dev/sqlite/internal/engine/sqlbase._pcache1PinPage
func _pcache1PinPage(tls *libc.TLS, pPage uintptr) (r uintptr)

//go:linkname _pcache1RemoveFromHash goforj.dev/sqlite/internal/engine/sqlbase._pcache1RemoveFromHash
func _pcache1RemoveFromHash(tls *libc.TLS, pPage uintptr, freeFlag int32)

//go:linkname _pcache1FreePage goforj.dev/sqlite/internal/engine/sqlbase._pcache1FreePage
func _pcache1FreePage(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3VdbeMemSetDouble goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeMemSetDouble
func _sqlite3VdbeMemSetDouble(tls *libc.TLS, pMem uintptr, val float64)

//go:linkname Xsqlite3_mutex_free goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_mutex_free
func Xsqlite3_mutex_free(tls *libc.TLS, p uintptr)

//go:linkname _nodeBlobReset goforj.dev/sqlite/internal/engine/sqlpart2._nodeBlobReset
func _nodeBlobReset(tls *libc.TLS, pRtree uintptr)

//go:linkname _sqlite3Realloc goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Realloc
func _sqlite3Realloc(tls *libc.TLS, pOld uintptr, nBytes Tu64) (r uintptr)

//go:linkname _sqlite3BtreeRollback goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3BtreeRollback
func _sqlite3BtreeRollback(tls *libc.TLS, p uintptr, tripCode int32, writeOnly int32) (r int32)

//go:linkname _sqlite3ConnectionBlocked goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3ConnectionBlocked
func _sqlite3ConnectionBlocked(tls *libc.TLS, db uintptr, pBlocker uintptr)

//go:linkname Xsqlite3_context_db_handle goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_context_db_handle
func Xsqlite3_context_db_handle(tls *libc.TLS, p uintptr) (r uintptr)

//go:linkname _sqlite3ValueText goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ValueText
func _sqlite3ValueText(tls *libc.TLS, pVal uintptr, enc Tu8) (r uintptr)

//go:linkname _sqlite3BtreeTxnState goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3BtreeTxnState
func _sqlite3BtreeTxnState(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _sqlite3VtabEponymousTableClear goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3VtabEponymousTableClear
func _sqlite3VtabEponymousTableClear(tls *libc.TLS, db uintptr, pMod uintptr)

//go:linkname _sqlite3ExpirePreparedStatements goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3ExpirePreparedStatements
func _sqlite3ExpirePreparedStatements(tls *libc.TLS, db uintptr, iCode int32)

//go:linkname _sqlite3MPrintf goforj.dev/sqlite/internal/engine/sqlbase._sqlite3MPrintf
func _sqlite3MPrintf(tls *libc.TLS, db uintptr, zFormat uintptr, va uintptr) (r uintptr)

//go:linkname _sqlite3DbIsNamed goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3DbIsNamed
func _sqlite3DbIsNamed(tls *libc.TLS, db uintptr, iDb int32, zName uintptr) (r int32)

//go:linkname _sqlite3DbMallocRawNN goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbMallocRawNN
func _sqlite3DbMallocRawNN(tls *libc.TLS, db uintptr, n Tu64) (r uintptr)

//go:linkname _sqlite3DbRealloc goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbRealloc
func _sqlite3DbRealloc(tls *libc.TLS, db uintptr, p uintptr, n Tu64) (r uintptr)

//go:linkname Xsqlite3_result_error goforj.dev/sqlite/internal/engine/sqlpart4.Xsqlite3_result_error
func Xsqlite3_result_error(tls *libc.TLS, pCtx uintptr, z uintptr, n int32)

//go:linkname _sqlite3Init goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3Init
func _sqlite3Init(tls *libc.TLS, db uintptr, pzErrMsg uintptr) (r int32)

//go:linkname _sqlite3ResetAllSchemasOfConnection goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3ResetAllSchemasOfConnection
func _sqlite3ResetAllSchemasOfConnection(tls *libc.TLS, db uintptr)

//go:linkname Xsqlite3_result_error_code goforj.dev/sqlite/internal/engine/sqlpart2.Xsqlite3_result_error_code
func Xsqlite3_result_error_code(tls *libc.TLS, pCtx uintptr, errCode int32)

//go:linkname Xsqlite3_snprintf goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_snprintf
func Xsqlite3_snprintf(tls *libc.TLS, n int32, zBuf uintptr, zFormat uintptr, va uintptr) (r uintptr)

//go:linkname _sqlite3CollapseDatabaseArray goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3CollapseDatabaseArray
func _sqlite3CollapseDatabaseArray(tls *libc.TLS, db uintptr)

//go:linkname _aSpecial goforj.dev/sqlite/internal/engine/sqlbase._aSpecial
var _aSpecial [32]uint8

//go:linkname _jsonStringGrow goforj.dev/sqlite/internal/engine/sqlpart5._jsonStringGrow
func _jsonStringGrow(tls *libc.TLS, p uintptr, N Tu32) (r int32)

//go:linkname _sqlite3StrAccumInit goforj.dev/sqlite/internal/engine/sqlbase._sqlite3StrAccumInit
func _sqlite3StrAccumInit(tls *libc.TLS, p unsafe.Pointer, db uintptr, zBase uintptr, n int32, mx int32)

//go:linkname Xsqlite3_str_vappendf goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_str_vappendf
func Xsqlite3_str_vappendf(tls *libc.TLS, pAccum uintptr, fmt uintptr, ap Tva_list)

//go:linkname _sqlite3ValueBytes goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ValueBytes
func _sqlite3ValueBytes(tls *libc.TLS, pVal uintptr, enc Tu8) (r int32)

//go:linkname _jsonParseFree goforj.dev/sqlite/internal/engine/sqlpart2._jsonParseFree
func _jsonParseFree(tls *libc.TLS, pParse uintptr)

//go:linkname Xsqlite3_value_blob goforj.dev/sqlite/internal/engine/sqlpart2.Xsqlite3_value_blob
func Xsqlite3_value_blob(tls *libc.TLS, pVal uintptr) (r uintptr)

//go:linkname _jsonIsOk goforj.dev/sqlite/internal/engine/sqlbase._jsonIsOk
var _jsonIsOk [256]uint8

//go:linkname _sqlite3Utf8Trans1 goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Utf8Trans1
var _sqlite3Utf8Trans1 [64]uint8

//go:linkname _jsonBlobExpand goforj.dev/sqlite/internal/engine/sqlpart2._jsonBlobExpand
func _jsonBlobExpand(tls *libc.TLS, pParse uintptr, N Tu64) (r int32)

//go:linkname _jsonBlobAppendNode goforj.dev/sqlite/internal/engine/sqlpart2._jsonBlobAppendNode
func _jsonBlobAppendNode(tls *libc.TLS, pParse uintptr, eType Tu8, szPayload Tu64, aPayload uintptr)

//go:linkname _jsonIsSpace goforj.dev/sqlite/internal/engine/sqlbase._jsonIsSpace
var _jsonIsSpace [256]uint8

//go:linkname _jsonSpaces goforj.dev/sqlite/internal/engine/sqlbase._jsonSpaces
var _jsonSpaces [5]uint8

//go:linkname _aNanInfName goforj.dev/sqlite/internal/engine/sqlbase._aNanInfName
var _aNanInfName [5]TNanInfName

//go:linkname Xsqlite3_result_error_nomem goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_result_error_nomem
func Xsqlite3_result_error_nomem(tls *libc.TLS, pCtx uintptr)

//go:linkname _aType1 goforj.dev/sqlite/internal/engine/sqlbase._aType1
var _aType1 [8]Tu8

//go:linkname Xsqlite3_strglob goforj.dev/sqlite/internal/engine/sqlpart8.Xsqlite3_strglob
func Xsqlite3_strglob(tls *libc.TLS, zGlobPattern uintptr, zString uintptr) (r int32)

//go:linkname _emptyObject goforj.dev/sqlite/internal/engine/sqlbase._emptyObject
var _emptyObject [2]Tu8

//go:linkname _jsonBadPathError goforj.dev/sqlite/internal/engine/sqlpart2._jsonBadPathError
func _jsonBadPathError(tls *libc.TLS, ctx uintptr, zPath uintptr, rc int32) (r uintptr)

//go:linkname _jsonAppendRaw goforj.dev/sqlite/internal/engine/sqlpart5._jsonAppendRaw
func _jsonAppendRaw(tls *libc.TLS, p uintptr, zIn uintptr, N Tu32)

//go:linkname Xsqlite3_user_data goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_user_data
func Xsqlite3_user_data(tls *libc.TLS, p uintptr) (r uintptr)

//go:linkname _jsonStringInit goforj.dev/sqlite/internal/engine/sqlpart5._jsonStringInit
func _jsonStringInit(tls *libc.TLS, p uintptr, pCtx uintptr)

//go:linkname _jsonAppendChar goforj.dev/sqlite/internal/engine/sqlpart5._jsonAppendChar
func _jsonAppendChar(tls *libc.TLS, p uintptr, c uint8)

//go:linkname _jsonAppendRawNZ goforj.dev/sqlite/internal/engine/sqlpart5._jsonAppendRawNZ
func _jsonAppendRawNZ(tls *libc.TLS, p uintptr, zIn uintptr, N Tu32)

//go:linkname _setResultStrOrError goforj.dev/sqlite/internal/engine/sqlpart9._setResultStrOrError
func _setResultStrOrError(tls *libc.TLS, pCtx uintptr, z uintptr, n int32, enc Tu8, __ccgo_fp_xDel uintptr)

//go:linkname Xsqlite3_result_text64 goforj.dev/sqlite/internal/engine/sqlpart8.Xsqlite3_result_text64
func Xsqlite3_result_text64(tls *libc.TLS, pCtx uintptr, z uintptr, n Tsqlite3_uint64, __ccgo_fp_xDel uintptr, enc uint8)

//go:linkname Xsqlite3_result_subtype goforj.dev/sqlite/internal/engine/sqlpart6.Xsqlite3_result_subtype
func Xsqlite3_result_subtype(tls *libc.TLS, pCtx uintptr, eSubtype uint32)

//go:linkname _sqlite3DbStrNDup goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbStrNDup
func _sqlite3DbStrNDup(tls *libc.TLS, db uintptr, z uintptr, n Tu64) (r uintptr)

//go:linkname _sqlite3DecOrHexToI64 goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3DecOrHexToI64
func _sqlite3DecOrHexToI64(tls *libc.TLS, z uintptr, pOut uintptr) (r int32)

//go:linkname _sqlite3Fp10Convert2 goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Fp10Convert2
func _sqlite3Fp10Convert2(tls *libc.TLS, d Tu64, p int32) (r float64)

//go:linkname _sqlite3VdbeRealValue goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeRealValue
func _sqlite3VdbeRealValue(tls *libc.TLS, pMem uintptr) (r float64)

//go:linkname Xsqlite3_value_subtype goforj.dev/sqlite/internal/engine/sqlpart2.Xsqlite3_value_subtype
func Xsqlite3_value_subtype(tls *libc.TLS, pVal uintptr) (r uint32)

//go:linkname _sqlite3ParseObjectInit goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3ParseObjectInit
func _sqlite3ParseObjectInit(tls *libc.TLS, pParse uintptr, db uintptr)

//go:linkname _flags goforj.dev/sqlite/internal/engine/sqlbase._flags
var _flags int32

//go:linkname _sqlite3VMPrintf goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VMPrintf
func _sqlite3VMPrintf(tls *libc.TLS, db uintptr, zFormat uintptr, ap Tva_list) (r uintptr)

//go:linkname _sqlite3ParseObjectReset goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3ParseObjectReset
func _sqlite3ParseObjectReset(tls *libc.TLS, pParse unsafe.Pointer)

//go:linkname _sqlite3VdbeIntValue goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeIntValue
func _sqlite3VdbeIntValue(tls *libc.TLS, pMem uintptr) (r Ti64)

//go:linkname _sqlite3RCStrUnref goforj.dev/sqlite/internal/engine/sqlbase._sqlite3RCStrUnref
func _sqlite3RCStrUnref(tls *libc.TLS, z uintptr)

//go:linkname _emptyArray goforj.dev/sqlite/internal/engine/sqlbase._emptyArray
var _emptyArray uint8

//go:linkname _exprIsConst goforj.dev/sqlite/internal/engine/sqlpart7._exprIsConst
func _exprIsConst(tls *libc.TLS, pParse uintptr, p uintptr, initFlag int32) (r int32)

//go:linkname _sqlite3ExprAffinity goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3ExprAffinity
func _sqlite3ExprAffinity(tls *libc.TLS, pExpr uintptr) (r uint8)

//go:linkname _compare2pow63 goforj.dev/sqlite/internal/engine/sqlbase._compare2pow63
func _compare2pow63(tls *libc.TLS, zNum uintptr, incr int32) (r int32)

//go:linkname _jsonbType goforj.dev/sqlite/internal/engine/sqlbase._jsonbType
var _jsonbType [17]uintptr

//go:linkname _aFlagOp goforj.dev/sqlite/internal/engine/sqlbase._aFlagOp
var _aFlagOp [21]struct {
	Fop   int32
	Fmask Tu64
}

//go:linkname _sqlite3FaultSim goforj.dev/sqlite/internal/engine/sqlbase._sqlite3FaultSim
func _sqlite3FaultSim(tls *libc.TLS, iTest int32) (r int32)

//go:linkname _balance_deeper goforj.dev/sqlite/internal/engine/sqlpart0._balance_deeper
func _balance_deeper(tls *libc.TLS, pRoot uintptr, ppChild uintptr) (r int32)

//go:linkname _balance_quick goforj.dev/sqlite/internal/engine/sqlpart0._balance_quick
func _balance_quick(tls *libc.TLS, pParent uintptr, pPage uintptr, pSpace uintptr) (r int32)

//go:linkname _balance_nonroot goforj.dev/sqlite/internal/engine/sqlpart0._balance_nonroot
func _balance_nonroot(tls *libc.TLS, pParent uintptr, iParentIdx int32, aOvflSpace uintptr, isRoot int32, bBulk int32) (r1 int32)

//go:linkname _pagerUnlockDb goforj.dev/sqlite/internal/engine/sqlpart4._pagerUnlockDb
func _pagerUnlockDb(tls *libc.TLS, pPager uintptr, eLock int32) (r int32)

//go:linkname _sqlite3BinaryCompare goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3BinaryCompare
func _sqlite3BinaryCompare(tls *libc.TLS, NotUsed uintptr, nKey1 int32, pKey1 uintptr, nKey2 int32, pKey2 uintptr) (r int32)

//go:linkname _saveAllCursors goforj.dev/sqlite/internal/engine/sqlpart2._saveAllCursors
func _saveAllCursors(tls *libc.TLS, pBt uintptr, iRoot TPgno, pExcept uintptr) (r int32)

//go:linkname _newDatabase goforj.dev/sqlite/internal/engine/sqlpart8._newDatabase
func _newDatabase(tls *libc.TLS, pBt uintptr) (r int32)

//go:linkname _btreeSetNPage goforj.dev/sqlite/internal/engine/sqlpart10._btreeSetNPage
func _btreeSetNPage(tls *libc.TLS, pBt uintptr, pPage1 uintptr)

//go:linkname _pagerOpenWal goforj.dev/sqlite/internal/engine/sqlpart10._pagerOpenWal
func _pagerOpenWal(tls *libc.TLS, pPager uintptr) (r int32)

//go:linkname _sqlite3ExprSkipCollateAndLikely goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ExprSkipCollateAndLikely
func _sqlite3ExprSkipCollateAndLikely(tls *libc.TLS, pExpr uintptr) (r uintptr)

//go:linkname _sqlite3NameFromToken goforj.dev/sqlite/internal/engine/sqlbase._sqlite3NameFromToken
func _sqlite3NameFromToken(tls *libc.TLS, db uintptr, pName unsafe.Pointer) (r uintptr)

//go:linkname callback_sqlite3RCStrUnref goforj.dev/sqlite/internal/engine/sqlbase.callback_sqlite3RCStrUnref
func callback_sqlite3RCStrUnref() func(tls *libc.TLS, z uintptr)

//go:linkname callback_sqlite3RowSetClear goforj.dev/sqlite/internal/engine/sqlpart4.callback_sqlite3RowSetClear
func callback_sqlite3RowSetClear() func(tls *libc.TLS, pArg uintptr)

//go:linkname callback_sqlite3BinaryCompare goforj.dev/sqlite/internal/engine/sqlpart6.callback_sqlite3BinaryCompare
func callback_sqlite3BinaryCompare() func(tls *libc.TLS, NotUsed uintptr, nKey1 int32, pKey1 uintptr, nKey2 int32, pKey2 uintptr) (r int32)

const BTCF_Multiple = 32

const BTREE_AUTOVACUUM_FULL = 1

const BTREE_AUTOVACUUM_INCR = 2

const BTREE_AUTOVACUUM_NONE = 0

const CURSOR_INVALID = 1

const CURSOR_VALID = 0

const EXCLUSIVE_LOCK = 4

const JEACH_ATOM = 3

const JEACH_FULLKEY = 6

const JEACH_ID = 4

const JEACH_JSON = 8

const JEACH_KEY = 0

const JEACH_PARENT = 5

const JEACH_PATH = 7

const JEACH_TYPE = 2

const JEACH_VALUE = 1

const JEDIT_DEL = 1

const JSONB_ARRAY = 11

const JSONB_FALSE = 2

const JSONB_FLOAT = 5

const JSONB_FLOAT5 = 6

const JSONB_INT = 3

const JSONB_INT5 = 4

const JSONB_NULL = 0

const JSONB_OBJECT = 12

const JSONB_TEXT = 7

const JSONB_TEXT5 = 9

const JSONB_TEXTJ = 8

const JSONB_TEXTRAW = 10

const JSONB_TRUE = 1

const JSON_EDITABLE = 1

const JSON_INVALID_CHAR = 629145

const JSON_LOOKUP_ERROR = 4294967295

const JSON_LOOKUP_NOTARRAY = 4294967293

const JSON_LOOKUP_NOTFOUND = 4294967294

const JSON_LOOKUP_PATHERROR = 4294967291

const JSON_LOOKUP_TOODEEP = 4294967292

const JSON_MERGE_BADPATCH = 2

const JSON_MERGE_BADTARGET = 1

const JSON_MERGE_OK = 0

const JSON_MERGE_OOM = 3

const JSON_MERGE_TOODEEP = 4

const JSON_SUBTYPE = 74

const JSTRING_ERR = 8

const MEM_Int = 4

const OE_Cascade = 10

const OE_Restrict = 7

const OE_SetDflt = 9

const OE_SetNull = 8

const PAGER_ERROR = 6

const PAGER_GET_READONLY = 2

const PAGER_JOURNALMODE_MEMORY = 4

const PAGER_JOURNALMODE_OFF = 2

const PAGER_OPEN = 0

const PAGER_READER = 1

const PAGER_SYNCHRONOUS_FULL = 3

const PAGER_SYNCHRONOUS_OFF = 1

const PAGER_WRITER_CACHEMOD = 3

const PGHDR_MMAP = 32

const READ_LOCK = 1

const SAVEPOINT_ROLLBACK = 2

const SCHEMA_ROOT = 1

const SHARED_LOCK = 1

const SQLITE_ABORT = 4

const SQLITE_ACCESS_EXISTS = 0

const SQLITE_BLOB = 4

const SQLITE_BUSY = 5

const SQLITE_CANTOPEN = 14

const SQLITE_CHECKPOINT_PASSIVE = 0

const SQLITE_CONSTRAINT = 19

const SQLITE_CORRUPT = 11

const SQLITE_DBCONFIG_FP_DIGITS = 1023

const SQLITE_DBCONFIG_LOOKASIDE = 1001

const SQLITE_DBCONFIG_MAINDBNAME = 1000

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

const SQLITE_DEFAULT_PAGE_SIZE = 4096

const SQLITE_DEFAULT_WAL_AUTOCHECKPOINT = 1000

const SQLITE_DEFAULT_WORKER_THREADS = 0

const SQLITE_DONE = 101

const SQLITE_ERROR = 1

const SQLITE_FCNTL_BUSYHANDLER = 15

const SQLITE_FCNTL_HAS_MOVED = 20

const SQLITE_FCNTL_PDB = 30

const SQLITE_FCNTL_PERSIST_WAL = 10

const SQLITE_FCNTL_SIZE_HINT = 5

const SQLITE_FLOAT = 2

const SQLITE_FULL = 13

const SQLITE_INTEGER = 1

const SQLITE_LOCK_EXCLUSIVE = 4

const SQLITE_MAX_DEFAULT_PAGE_SIZE = 8192

const SQLITE_MAX_PAGE_COUNT = 4294967294

const SQLITE_MISUSE = 21

const SQLITE_MUTEX_FAST = 0

const SQLITE_MUTEX_RECURSIVE = 1

const SQLITE_MUTEX_STATIC_MAIN = 2

const SQLITE_MUTEX_STATIC_OPEN = 4

const SQLITE_NOMEM = 7

const SQLITE_NULL = 5

const SQLITE_N_KEYWORD = 147

const SQLITE_OK = 0

const SQLITE_OPEN_MAIN_DB = 256

const SQLITE_PERM = 3

const SQLITE_READONLY = 8

const SQLITE_STATE_BUSY = 109

const SQLITE_STATE_OPEN = 118

const SQLITE_STATE_SICK = 186

const SQLITE_STATUS_PAGECACHE_OVERFLOW = 2

const SQLITE_STATUS_PAGECACHE_SIZE = 7

const SQLITE_STATUS_PAGECACHE_USED = 1

const SQLITE_SYNC_FULL = 3

const SQLITE_SYNC_NORMAL = 2

const SQLITE_TEXT = 3

const SQLITE_THREADSAFE = 1

const SQLITE_TXN_NONE = 0

const SQLITE_UTF16BE = 3

const SQLITE_UTF16LE = 2

const SQLITE_UTF8 = 1

type TAuxData = struct {
	FiAuxOp     int32
	FiAuxArg    int32
	FpAux       uintptr
	FxDeleteAux uintptr
	FpNextAux   uintptr
}

type TBitmask = uint64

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

type TDbpageCursor = struct {
	Fbase   Tsqlite3_vtab_cursor
	Fpgno   TPgno
	FmxPgno TPgno
	FpPager uintptr
	FpPage1 uintptr
	FiDb    int32
	FszPage int32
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

type TFts5StructureLevel = struct {
	FnMerge int32
	FnSeg   int32
	FaSeg   uintptr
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

type TJsonCache = struct {
	Fdb    uintptr
	FnUsed int32
	Fa     [4]uintptr
}

type TJsonParse = struct {
	FaBlob        uintptr
	FnBlob        Tu32
	FnBlobAlloc   Tu32
	FzJson        uintptr
	Fdb           uintptr
	FnJson        int32
	FnJPRef       Tu32
	FiErr         Tu32
	FiDepth       Tu16
	FnErr         Tu8
	Foom          Tu8
	FbJsonIsRCStr Tu8
	FhasNonstd    Tu8
	FbReadOnly    Tu8
	FeEdit        Tu8
	Fdelta        int32
	FnIns         Tu32
	FiLabel       Tu32
	FaIns         uintptr
}

type TJsonPretty = struct {
	FpParse   uintptr
	FpOut     uintptr
	FzIndent  uintptr
	FszIndent Tu32
	FnIndent  Tu32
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

type TLookasideSlot = struct{ FpNext uintptr }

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

type TStrAccum = struct {
	Fdb          uintptr
	FzText       uintptr
	FnAlloc      Tu32
	FmxAlloc     Tu32
	FnChar       Tu32
	FaccError    Tu8
	FprintfFlags Tu8
}

type TToken = struct {
	Fz uintptr
	Fn uint32
}

type TTrigger = struct {
	FzName      uintptr
	Ftable      uintptr
	Fop         Tu8
	Ftr_tm      Tu8
	FbReturning Tu8
	FpWhen      uintptr
	FpColumns   uintptr
	FpSchema    uintptr
	FpTabSchema uintptr
	Fstep_list  uintptr
	FpNext      uintptr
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

type TWalSehUndo = struct {
	FxUndo    uintptr
	FpUndoCtx uintptr
	FiMax     TPgno
}

type Tbft = uint32

type Tfts5yyParser = struct {
	Ffts5yytos      uintptr
	FpParse         uintptr
	Ffts5yystackEnd uintptr
	Ffts5yystack    uintptr
	Ffts5yystk0     [100]Tfts5yyStackEntry
}

type Tfts5yyStackEntry = struct {
	Fstateno uint8
	Fmajor   uint8
	Fminor   Tfts5YYMINORTYPE
}

type Tht_slot = uint16

type Ti16 = int16

type Ti64 = int64

type Ti8 = int8

type Tsqlite3AutoExtList = struct {
	FnExt Tu32
	FaExt uintptr
}

type Tsqlite3InitInfo = struct {
	FnewTnum       TPgno
	FiDb           Tu8
	Fbusy          Tu8
	F__ccgo_align3 [2]byte
	F__ccgo8       uint8
	FazInit        uintptr
}

type Tsqlite3_api_routines = struct {
	Faggregate_context      uintptr
	Faggregate_count        uintptr
	Fbind_blob              uintptr
	Fbind_double            uintptr
	Fbind_int               uintptr
	Fbind_int64             uintptr
	Fbind_null              uintptr
	Fbind_parameter_count   uintptr
	Fbind_parameter_index   uintptr
	Fbind_parameter_name    uintptr
	Fbind_text              uintptr
	Fbind_text16            uintptr
	Fbind_value             uintptr
	Fbusy_handler           uintptr
	Fbusy_timeout           uintptr
	Fchanges                uintptr
	Fclose1                 uintptr
	Fcollation_needed       uintptr
	Fcollation_needed16     uintptr
	Fcolumn_blob            uintptr
	Fcolumn_bytes           uintptr
	Fcolumn_bytes16         uintptr
	Fcolumn_count           uintptr
	Fcolumn_database_name   uintptr
	Fcolumn_database_name16 uintptr
	Fcolumn_decltype        uintptr
	Fcolumn_decltype16      uintptr
	Fcolumn_double          uintptr
	Fcolumn_int             uintptr
	Fcolumn_int64           uintptr
	Fcolumn_name            uintptr
	Fcolumn_name16          uintptr
	Fcolumn_origin_name     uintptr
	Fcolumn_origin_name16   uintptr
	Fcolumn_table_name      uintptr
	Fcolumn_table_name16    uintptr
	Fcolumn_text            uintptr
	Fcolumn_text16          uintptr
	Fcolumn_type            uintptr
	Fcolumn_value           uintptr
	Fcommit_hook            uintptr
	Fcomplete               uintptr
	Fcomplete16             uintptr
	Fcreate_collation       uintptr
	Fcreate_collation16     uintptr
	Fcreate_function        uintptr
	Fcreate_function16      uintptr
	Fcreate_module          uintptr
	Fdata_count             uintptr
	Fdb_handle              uintptr
	Fdeclare_vtab           uintptr
	Fenable_shared_cache    uintptr
	Ferrcode                uintptr
	Ferrmsg                 uintptr
	Ferrmsg16               uintptr
	Fexec                   uintptr
	Fexpired                uintptr
	Ffinalize               uintptr
	Ffree                   uintptr
	Ffree_table             uintptr
	Fget_autocommit         uintptr
	Fget_auxdata            uintptr
	Fget_table              uintptr
	Fglobal_recover         uintptr
	Finterruptx             uintptr
	Flast_insert_rowid      uintptr
	Flibversion             uintptr
	Flibversion_number      uintptr
	Fmalloc                 uintptr
	Fmprintf                uintptr
	Fopen                   uintptr
	Fopen16                 uintptr
	Fprepare                uintptr
	Fprepare16              uintptr
	Fprofile                uintptr
	Fprogress_handler       uintptr
	Frealloc                uintptr
	Freset                  uintptr
	Fresult_blob            uintptr
	Fresult_double          uintptr
	Fresult_error           uintptr
	Fresult_error16         uintptr
	Fresult_int             uintptr
	Fresult_int64           uintptr
	Fresult_null            uintptr
	Fresult_text            uintptr
	Fresult_text16          uintptr
	Fresult_text16be        uintptr
	Fresult_text16le        uintptr
	Fresult_value           uintptr
	Frollback_hook          uintptr
	Fset_authorizer         uintptr
	Fset_auxdata            uintptr
	Fxsnprintf              uintptr
	Fstep                   uintptr
	Ftable_column_metadata  uintptr
	Fthread_cleanup         uintptr
	Ftotal_changes          uintptr
	Ftrace                  uintptr
	Ftransfer_bindings      uintptr
	Fupdate_hook            uintptr
	Fuser_data              uintptr
	Fvalue_blob             uintptr
	Fvalue_bytes            uintptr
	Fvalue_bytes16          uintptr
	Fvalue_double           uintptr
	Fvalue_int              uintptr
	Fvalue_int64            uintptr
	Fvalue_numeric_type     uintptr
	Fvalue_text             uintptr
	Fvalue_text16           uintptr
	Fvalue_text16be         uintptr
	Fvalue_text16le         uintptr
	Fvalue_type             uintptr
	Fvmprintf               uintptr
	Foverload_function      uintptr
	Fprepare_v2             uintptr
	Fprepare16_v2           uintptr
	Fclear_bindings         uintptr
	Fcreate_module_v2       uintptr
	Fbind_zeroblob          uintptr
	Fblob_bytes             uintptr
	Fblob_close             uintptr
	Fblob_open              uintptr
	Fblob_read              uintptr
	Fblob_write             uintptr
	Fcreate_collation_v2    uintptr
	Ffile_control           uintptr
	Fmemory_highwater       uintptr
	Fmemory_used            uintptr
	Fmutex_alloc            uintptr
	Fmutex_enter            uintptr
	Fmutex_free             uintptr
	Fmutex_leave            uintptr
	Fmutex_try              uintptr
	Fopen_v2                uintptr
	Frelease_memory         uintptr
	Fresult_error_nomem     uintptr
	Fresult_error_toobig    uintptr
	Fsleep                  uintptr
	Fsoft_heap_limit        uintptr
	Fvfs_find               uintptr
	Fvfs_register           uintptr
	Fvfs_unregister         uintptr
	Fxthreadsafe            uintptr
	Fresult_zeroblob        uintptr
	Fresult_error_code      uintptr
	Ftest_control           uintptr
	Frandomness             uintptr
	Fcontext_db_handle      uintptr
	Fextended_result_codes  uintptr
	Flimit                  uintptr
	Fnext_stmt              uintptr
	Fsql                    uintptr
	Fstatus                 uintptr
	Fbackup_finish          uintptr
	Fbackup_init            uintptr
	Fbackup_pagecount       uintptr
	Fbackup_remaining       uintptr
	Fbackup_step            uintptr
	Fcompileoption_get      uintptr
	Fcompileoption_used     uintptr
	Fcreate_function_v2     uintptr
	Fdb_config              uintptr
	Fdb_mutex               uintptr
	Fdb_status              uintptr
	Fextended_errcode       uintptr
	Flog                    uintptr
	Fsoft_heap_limit64      uintptr
	Fsourceid               uintptr
	Fstmt_status            uintptr
	Fstrnicmp               uintptr
	Funlock_notify          uintptr
	Fwal_autocheckpoint     uintptr
	Fwal_checkpoint         uintptr
	Fwal_hook               uintptr
	Fblob_reopen            uintptr
	Fvtab_config            uintptr
	Fvtab_on_conflict       uintptr
	Fclose_v2               uintptr
	Fdb_filename            uintptr
	Fdb_readonly            uintptr
	Fdb_release_memory      uintptr
	Ferrstr                 uintptr
	Fstmt_busy              uintptr
	Fstmt_readonly          uintptr
	Fstricmp                uintptr
	Furi_boolean            uintptr
	Furi_int64              uintptr
	Furi_parameter          uintptr
	Fxvsnprintf             uintptr
	Fwal_checkpoint_v2      uintptr
	Fauto_extension         uintptr
	Fbind_blob64            uintptr
	Fbind_text64            uintptr
	Fcancel_auto_extension  uintptr
	Fload_extension         uintptr
	Fmalloc64               uintptr
	Fmsize                  uintptr
	Frealloc64              uintptr
	Freset_auto_extension   uintptr
	Fresult_blob64          uintptr
	Fresult_text64          uintptr
	Fstrglob                uintptr
	Fvalue_dup              uintptr
	Fvalue_free             uintptr
	Fresult_zeroblob64      uintptr
	Fbind_zeroblob64        uintptr
	Fvalue_subtype          uintptr
	Fresult_subtype         uintptr
	Fstatus64               uintptr
	Fstrlike                uintptr
	Fdb_cacheflush          uintptr
	Fsystem_errno           uintptr
	Ftrace_v2               uintptr
	Fexpanded_sql           uintptr
	Fset_last_insert_rowid  uintptr
	Fprepare_v3             uintptr
	Fprepare16_v3           uintptr
	Fbind_pointer           uintptr
	Fresult_pointer         uintptr
	Fvalue_pointer          uintptr
	Fvtab_nochange          uintptr
	Fvalue_nochange         uintptr
	Fvtab_collation         uintptr
	Fkeyword_count          uintptr
	Fkeyword_name           uintptr
	Fkeyword_check          uintptr
	Fstr_new                uintptr
	Fstr_finish             uintptr
	Fstr_appendf            uintptr
	Fstr_vappendf           uintptr
	Fstr_append             uintptr
	Fstr_appendall          uintptr
	Fstr_appendchar         uintptr
	Fstr_reset              uintptr
	Fstr_errcode            uintptr
	Fstr_length             uintptr
	Fstr_value              uintptr
	Fcreate_window_function uintptr
	Fnormalized_sql         uintptr
	Fstmt_isexplain         uintptr
	Fvalue_frombind         uintptr
	Fdrop_modules           uintptr
	Fhard_heap_limit64      uintptr
	Furi_key                uintptr
	Ffilename_database      uintptr
	Ffilename_journal       uintptr
	Ffilename_wal           uintptr
	Fcreate_filename        uintptr
	Ffree_filename          uintptr
	Fdatabase_file_object   uintptr
	Ftxn_state              uintptr
	Fchanges64              uintptr
	Ftotal_changes64        uintptr
	Fautovacuum_pages       uintptr
	Ferror_offset           uintptr
	Fvtab_rhs_value         uintptr
	Fvtab_distinct          uintptr
	Fvtab_in                uintptr
	Fvtab_in_first          uintptr
	Fvtab_in_next           uintptr
	Fdeserialize            uintptr
	Fserialize              uintptr
	Fdb_name                uintptr
	Fvalue_encoding         uintptr
	Fis_interrupted         uintptr
	Fstmt_explain           uintptr
	Fget_clientdata         uintptr
	Fset_clientdata         uintptr
	Fsetlk_timeout          uintptr
	Fset_errmsg             uintptr
	Fdb_status64            uintptr
	Fstr_truncate           uintptr
	Fstr_free               uintptr
	Fcarray_bind            uintptr
	Fcarray_bind_v2         uintptr
	Fincomplete             uintptr
	Fresult_str             uintptr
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

type Tsqlite3_destructor_type = uintptr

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

type Tsqlite3_loadext_entry = uintptr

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

type TyDbMask = uint32

type TynVar = int16

const WAL_EXCLUSIVE_MODE = 1

const WAL_HDRSIZE = 32

const WAL_NORMAL_MODE = 0

func Xsqlite3_close(tls *libc.TLS, db uintptr) (r int32) {
	return _sqlite3Close(tls, db, 0)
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

func Xsqlite3_file_control(tls *libc.TLS, db uintptr, zDbName uintptr, op int32, pArg uintptr) (r int32) {
	var fd, pBtree, pPager uintptr
	var iNew, nSave, rc int32
	rc = int32(SQLITE_ERROR)
	Xsqlite3_mutex_enter(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	pBtree = _sqlite3DbNameToBtree(tls, db, zDbName)
	if pBtree != 0 {
		_sqlite3BtreeEnter(tls, pBtree)
		pPager = _sqlite3BtreePager(tls, pBtree)
		fd = _sqlite3PagerFile(tls, pPager)
		if op == 7 {
			*(*uintptr)(unsafe.Pointer(pArg)) = fd
			rc = SQLITE_OK
		} else {
			if op == 27 {
				*(*uintptr)(unsafe.Pointer(pArg)) = _sqlite3PagerVfs(tls, pPager)
				rc = SQLITE_OK
			} else {
				if op == 28 {
					*(*uintptr)(unsafe.Pointer(pArg)) = _sqlite3PagerJrnlFile(tls, pPager)
					rc = SQLITE_OK
				} else {
					if op == 35 {
						*(*uint32)(unsafe.Pointer(pArg)) = _sqlite3PagerDataVersion(tls, pPager)
						rc = SQLITE_OK
					} else {
						if op == 38 {
							iNew = *(*int32)(unsafe.Pointer(pArg))
							*(*int32)(unsafe.Pointer(pArg)) = _sqlite3BtreeGetRequestedReserve(tls, pBtree)
							if iNew >= 0 && iNew <= 255 {
								_sqlite3BtreeSetPageSize(tls, pBtree, 0, iNew, 0)
							}
							rc = SQLITE_OK
						} else {
							if op == 42 {
								_sqlite3BtreeClearCache(tls, pBtree)
								rc = SQLITE_OK
							} else {
								nSave = (*Tsqlite3)(unsafe.Pointer(db)).FbusyHandler.FnBusy
								rc = _sqlite3OsFileControl(tls, fd, op, pArg)
								(*Tsqlite3)(unsafe.Pointer(db)).FbusyHandler.FnBusy = nSave
							}
						}
					}
				}
			}
		}
		_sqlite3BtreeLeave(tls, pBtree)
	}
	Xsqlite3_mutex_leave(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	return rc
}

func Xsqlite3_free_filename(tls *libc.TLS, p uintptr) {
	if p == 0 {
		return
	}
	p = _databaseName(tls, p)
	Xsqlite3_free(tls, p-4)
}

func Xsqlite3_get_auxdata(tls *libc.TLS, pCtx uintptr, iArg int32) (r uintptr) {
	var pAuxData uintptr
	if (*Tsqlite3_context)(unsafe.Pointer(pCtx)).FpVdbe == 0 {
		return uintptr(0)
	}
	pAuxData = (*TVdbe)(unsafe.Pointer((*Tsqlite3_context)(unsafe.Pointer(pCtx)).FpVdbe)).FpAuxData
	for {
		if !(pAuxData != 0) {
			break
		}
		if (*TAuxData)(unsafe.Pointer(pAuxData)).FiAuxArg == iArg && ((*TAuxData)(unsafe.Pointer(pAuxData)).FiAuxOp == (*Tsqlite3_context)(unsafe.Pointer(pCtx)).FiOp || iArg < 0) {
			return (*TAuxData)(unsafe.Pointer(pAuxData)).FpAux
		}
		goto _1
	_1:
		;
		pAuxData = (*TAuxData)(unsafe.Pointer(pAuxData)).FpNextAux
	}
	return uintptr(0)
}

func Xsqlite3_hard_heap_limit64(tls *libc.TLS, n Tsqlite3_int64) (r Tsqlite3_int64) {
	var priorLimit Tsqlite3_int64
	var rc int32
	rc = Xsqlite3_initialize(tls)
	if rc != 0 {
		return int64(-int32(1))
	}
	Xsqlite3_mutex_enter(tls, _mem0.Fmutex)
	priorLimit = _mem0.FhardLimit
	if n >= 0 {
		_mem0.FhardLimit = n
		if n < _mem0.FalarmThreshold || _mem0.FalarmThreshold == 0 {
			_mem0.FalarmThreshold = n
		}
	}
	Xsqlite3_mutex_leave(tls, _mem0.Fmutex)
	return priorLimit
}

func Xsqlite3_keyword_count(tls *libc.TLS) (r int32) {
	return int32(SQLITE_N_KEYWORD)
}

func Xsqlite3_malloc64(tls *libc.TLS, n Tsqlite3_uint64) (r uintptr) {
	if Xsqlite3_initialize(tls) != 0 {
		return uintptr(0)
	}
	return _sqlite3Malloc(tls, n)
}

func Xsqlite3_mutex_try(tls *libc.TLS, p uintptr) (r int32) {
	var rc int32
	rc = SQLITE_OK
	if p != 0 {
		return (*(*func(*libc.TLS, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{_sqlite3Config.Fmutex.FxMutexTry})))(tls, p)
	}
	return rc
}

func Xsqlite3_next_stmt(tls *libc.TLS, pDb uintptr, pStmt uintptr) (r uintptr) {
	var pNext uintptr
	Xsqlite3_mutex_enter(tls, (*Tsqlite3)(unsafe.Pointer(pDb)).Fmutex)
	if pStmt == 0 {
		pNext = (*Tsqlite3)(unsafe.Pointer(pDb)).FpVdbe
	} else {
		pNext = (*TVdbe)(unsafe.Pointer(pStmt)).FpVNext
	}
	Xsqlite3_mutex_leave(tls, (*Tsqlite3)(unsafe.Pointer(pDb)).Fmutex)
	return pNext
}

func Xsqlite3_open_v2(tls *libc.TLS, filename uintptr, ppDb uintptr, flags int32, zVfs uintptr) int32 {
	return _sqlite3_open_v2__ccgo_gp(tls, filename, unsafe.Pointer(ppDb), flags, zVfs)
}

func Xsqlite3_prepare_v3(tls *libc.TLS, db uintptr, zSql uintptr, nBytes int32, prepFlags uint32, ppStmt uintptr, pzTail uintptr) int32 {
	return _sqlite3_prepare_v3__ccgo_gp(tls, db, zSql, nBytes, prepFlags, unsafe.Pointer(ppStmt), pzTail)
}

func Xsqlite3_result_blob(tls *libc.TLS, pCtx uintptr, z uintptr, n int32, __ccgo_fp_xDel uintptr) {
	_setResultStrOrError(tls, pCtx, z, n, uint8(0), __ccgo_fp_xDel)
}

func Xsqlite3_result_double(tls *libc.TLS, pCtx uintptr, rVal float64) {
	_sqlite3VdbeMemSetDouble(tls, (*Tsqlite3_context)(unsafe.Pointer(pCtx)).FpOut, rVal)
}

func Xsqlite3_result_int(tls *libc.TLS, pCtx uintptr, iVal int32) {
	_sqlite3VdbeMemSetInt64(tls, (*Tsqlite3_context)(unsafe.Pointer(pCtx)).FpOut, int64(iVal))
}

func Xsqlite3_result_int64(tls *libc.TLS, pCtx uintptr, iVal Ti64) {
	_sqlite3VdbeMemSetInt64(tls, (*Tsqlite3_context)(unsafe.Pointer(pCtx)).FpOut, iVal)
}

func Xsqlite3_result_null(tls *libc.TLS, pCtx uintptr) {
	_sqlite3VdbeMemSetNull(tls, (*Tsqlite3_context)(unsafe.Pointer(pCtx)).FpOut)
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

func Xsqlite3_value_int(tls *libc.TLS, pVal uintptr) (r int32) {
	return int32(_sqlite3VdbeIntValue(tls, pVal))
}

func Xsqlite3_value_int64(tls *libc.TLS, pVal uintptr) (r Tsqlite_int64) {
	return _sqlite3VdbeIntValue(tls, pVal)
}

func Xsqlite3_value_text(tls *libc.TLS, pVal uintptr) (r uintptr) {
	return _sqlite3ValueText(tls, pVal, uint8(SQLITE_UTF8))
}

func Xsqlite3_vtab_in_first(tls *libc.TLS, pVal uintptr, ppOut uintptr) (r int32) {
	return _valueFromValueList(tls, pVal, ppOut, 0)
}

func __ccgo_fp(f interface{}) uintptr {
	type iface [2]uintptr
	return (*iface)(unsafe.Pointer(&f))[1]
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

func _btreeLockCarefully(tls *libc.TLS, p uintptr) {
	var pLater uintptr
	if Xsqlite3_mutex_try(tls, (*TBtShared)(unsafe.Pointer((*TBtree)(unsafe.Pointer(p)).FpBt)).Fmutex) == SQLITE_OK {
		(*TBtShared)(unsafe.Pointer((*TBtree)(unsafe.Pointer(p)).FpBt)).Fdb = (*TBtree)(unsafe.Pointer(p)).Fdb
		(*TBtree)(unsafe.Pointer(p)).Flocked = uint8(1)
		return
	}
	pLater = (*TBtree)(unsafe.Pointer(p)).FpNext
	for {
		if !(pLater != 0) {
			break
		}
		if (*TBtree)(unsafe.Pointer(pLater)).Flocked != 0 {
			_unlockBtreeMutex(tls, pLater)
		}
		goto _1
	_1:
		;
		pLater = (*TBtree)(unsafe.Pointer(pLater)).FpNext
	}
	_lockBtreeMutex(tls, p)
	pLater = (*TBtree)(unsafe.Pointer(p)).FpNext
	for {
		if !(pLater != 0) {
			break
		}
		if (*TBtree)(unsafe.Pointer(pLater)).FwantToLock != 0 {
			_lockBtreeMutex(tls, pLater)
		}
		goto _2
	_2:
		;
		pLater = (*TBtree)(unsafe.Pointer(pLater)).FpNext
	}
}

func _btreePagecount(tls *libc.TLS, pBt uintptr) (r TPgno) {
	return (*TBtShared)(unsafe.Pointer(pBt)).FnPage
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

func _countStep(tls *libc.TLS, context uintptr, argc int32, argv uintptr) {
	var p uintptr
	p = Xsqlite3_aggregate_context(tls, context, int32(8))
	if (argc == 0 || int32(SQLITE_NULL) != Xsqlite3_value_type(tls, *(*uintptr)(unsafe.Pointer(argv)))) && p != 0 {
		(*TCountCtx)(unsafe.Pointer(p)).Fn = (*TCountCtx)(unsafe.Pointer(p)).Fn + 1
	}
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

func _dbpageClose(tls *libc.TLS, pCursor uintptr) (r int32) {
	var pCsr uintptr
	pCsr = pCursor
	if (*TDbpageCursor)(unsafe.Pointer(pCsr)).FpPage1 != 0 {
		_sqlite3PagerUnrefPageOne(tls, (*TDbpageCursor)(unsafe.Pointer(pCsr)).FpPage1)
	}
	Xsqlite3_free(tls, pCsr)
	return SQLITE_OK
}

func _dbpageNext(tls *libc.TLS, pCursor uintptr) (r int32) {
	var pCsr uintptr
	var rc int32
	rc = SQLITE_OK
	pCsr = pCursor
	(*TDbpageCursor)(unsafe.Pointer(pCsr)).Fpgno = (*TDbpageCursor)(unsafe.Pointer(pCsr)).Fpgno + 1
	return rc
}

func _dense_rankValueFunc(tls *libc.TLS, pCtx uintptr) {
	var p uintptr
	p = Xsqlite3_aggregate_context(tls, pCtx, int32(24))
	if p != 0 {
		if (*TCallCount)(unsafe.Pointer(p)).FnStep != 0 {
			(*TCallCount)(unsafe.Pointer(p)).FnValue = (*TCallCount)(unsafe.Pointer(p)).FnValue + 1
			(*TCallCount)(unsafe.Pointer(p)).FnStep = 0
		}
		Xsqlite3_result_int64(tls, pCtx, (*TCallCount)(unsafe.Pointer(p)).FnValue)
	}
}

func _freeSuperJournal(tls *libc.TLS, zSuper uintptr) {
	if zSuper != 0 {
		Xsqlite3_free(tls, zSuper+uintptr(18446744073709551612))
	}
}

func _fts5ConnectMethod(tls *libc.TLS, db uintptr, pAux uintptr, argc int32, argv uintptr, ppVtab uintptr, pzErr uintptr) (r int32) {
	return _fts5InitVtab(tls, 0, db, pAux, argc, argv, ppVtab, pzErr)
}

func _getPageError(tls *libc.TLS, pPager uintptr, pgno TPgno, ppPage uintptr, flags int32) (r int32) {
	_ = pgno
	_ = flags
	*(*uintptr)(unsafe.Pointer(ppPage)) = uintptr(0)
	return (*TPager)(unsafe.Pointer(pPager)).FerrCode
}

func _isFatalError(tls *libc.TLS, rc int32) (r int32) {
	return libc.BoolInt32(rc != SQLITE_OK && rc != 5 && rc != 6)
}

func _jrnlBufferSize(tls *libc.TLS, pPager uintptr) (r int32) {
	_ = pPager
	return 0
}

func _jsonCacheDeleteGeneric(tls *libc.TLS, p uintptr) {
	_jsonCacheDelete(tls, p)
}

func _jsonEachClose(tls *libc.TLS, cur uintptr) (r int32) {
	var p uintptr
	p = cur
	_jsonEachCursorReset(tls, p)
	_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer((*TJsonEachCursor)(unsafe.Pointer(p)).Fdb), cur)
	return SQLITE_OK
}

func _jsonIs4Hex(tls *libc.TLS, z uintptr) (r int32) {
	return libc.BoolInt32(_jsonIs2Hex(tls, z) != 0 && _jsonIs2Hex(tls, z+2) != 0)
}

func _jsonbArrayCount(tls *libc.TLS, pParse uintptr, iRoot Tu32) (r Tu32) {
	var i, iEnd, k, n, sz Tu32
	k = uint32(0)
	n = _jsonbPayloadSize(tls, unsafe.Pointer(pParse), iRoot, unsafe.Pointer(&sz))
	iEnd = iRoot + n + sz
	i = iRoot + n
	for {
		if !(n > 0 && i < iEnd) {
			break
		}
		n = _jsonbPayloadSizeSemiInline(tls, pParse, i, unsafe.Pointer(&sz))
		goto _1
	_1:
		;
		i = i + (sz + n)
		k = k + 1
	}
	return k
}

func _lockBtreeMutex(tls *libc.TLS, p uintptr) {
	Xsqlite3_mutex_enter(tls, (*TBtShared)(unsafe.Pointer((*TBtree)(unsafe.Pointer(p)).FpBt)).Fmutex)
	(*TBtShared)(unsafe.Pointer((*TBtree)(unsafe.Pointer(p)).FpBt)).Fdb = (*TBtree)(unsafe.Pointer(p)).Fdb
	(*TBtree)(unsafe.Pointer(p)).Flocked = uint8(1)
}

func _minMaxValueFinalize(tls *libc.TLS, context uintptr, bValue int32) {
	var pRes uintptr
	pRes = Xsqlite3_aggregate_context(tls, context, 0)
	if pRes != 0 {
		if (*Tsqlite3_value)(unsafe.Pointer(pRes)).Fflags != 0 {
			Xsqlite3_result_value(tls, context, pRes)
		}
		if bValue == 0 {
			_sqlite3VdbeMemRelease(tls, pRes)
		}
	}
}

func _nocaseCollatingFunc(tls *libc.TLS, NotUsed uintptr, nKey1 int32, pKey1 uintptr, nKey2 int32, pKey2 uintptr) (r1 int32) {
	var r, v1 int32
	if nKey1 < nKey2 {
		v1 = nKey1
	} else {
		v1 = nKey2
	}
	r = Xsqlite3_strnicmp(tls, pKey1, pKey2, v1)
	_ = NotUsed
	if 0 == r {
		r = nKey1 - nKey2
	}
	return r
}

func _out2PrereleaseWithClear(tls *libc.TLS, pOut uintptr) (r uintptr) {
	_sqlite3VdbeMemSetNull(tls, pOut)
	(*TMem)(unsafe.Pointer(pOut)).Fflags = uint16(MEM_Int)
	return pOut
}

func _pageReinit(tls *libc.TLS, pData uintptr) {
	var pPage uintptr
	pPage = _sqlite3PagerGetExtra(tls, pData)
	if (*TMemPage)(unsafe.Pointer(pPage)).FisInit != 0 {
		(*TMemPage)(unsafe.Pointer(pPage)).FisInit = uint8(0)
		if _sqlite3PagerPageRefcount(tls, pData) > 1 {
			_btreeInitPage(tls, pPage)
		}
	}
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

func _pagerOpentemp(tls *libc.TLS, pPager uintptr, pFile uintptr, vfsFlags int32) (r int32) {
	var rc int32
	vfsFlags = vfsFlags | int32(30)
	rc = _sqlite3OsOpen(tls, (*TPager)(unsafe.Pointer(pPager)).FpVfs, uintptr(0), pFile, vfsFlags, uintptr(0))
	return rc
}

func _pagerRollbackWal(tls *libc.TLS, pPager uintptr) (r int32) {
	var pList, pNext uintptr
	var rc int32
	(*TPager)(unsafe.Pointer(pPager)).FdbSize = (*TPager)(unsafe.Pointer(pPager)).FdbOrigSize
	rc = _sqlite3WalUndo(tls, (*TPager)(unsafe.Pointer(pPager)).FpWal, __ccgo_fp(_pagerUndoCallback), pPager)
	pList = _sqlite3PcacheDirtyList(tls, (*TPager)(unsafe.Pointer(pPager)).FpPCache)
	for pList != 0 && rc == SQLITE_OK {
		pNext = (*TPgHdr)(unsafe.Pointer(pList)).FpDirty
		rc = _pagerUndoCallback(tls, pPager, (*TPgHdr)(unsafe.Pointer(pList)).Fpgno)
		pList = pNext
	}
	return rc
}

func _pagerUndoCallback(tls *libc.TLS, pCtx uintptr, iPg TPgno) (r int32) {
	var pPager, pPg uintptr
	var rc int32
	rc = SQLITE_OK
	pPager = pCtx
	pPg = _sqlite3PagerLookup(tls, pPager, iPg)
	if pPg != 0 {
		if _sqlite3PcachePageRefcount(tls, pPg) == 1 {
			_sqlite3PcacheDrop(tls, pPg)
		} else {
			rc = _readDbPage(tls, pPg)
			if rc == SQLITE_OK {
				(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TPager)(unsafe.Pointer(pPager)).FxReiniter})))(tls, pPg)
			}
			_sqlite3PagerUnrefNotNull(tls, pPg)
		}
	}
	_sqlite3BackupRestart(tls, (*TPager)(unsafe.Pointer(pPager)).FpBackup)
	return rc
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

func _percent_rankValueFunc(tls *libc.TLS, pCtx uintptr) {
	var p uintptr
	var r float64
	p = Xsqlite3_aggregate_context(tls, pCtx, int32(24))
	if p != 0 {
		(*TCallCount)(unsafe.Pointer(p)).FnValue = (*TCallCount)(unsafe.Pointer(p)).FnStep
		if (*TCallCount)(unsafe.Pointer(p)).FnTotal > 1 {
			r = float64((*TCallCount)(unsafe.Pointer(p)).FnValue) / float64((*TCallCount)(unsafe.Pointer(p)).FnTotal-int64(1))
			Xsqlite3_result_double(tls, pCtx, r)
		} else {
			Xsqlite3_result_double(tls, pCtx, float64(0))
		}
	}
}

func _releasePage(tls *libc.TLS, pPage uintptr) {
	if pPage != 0 {
		_releasePageNotNull(tls, pPage)
	}
}

func _releasePageNotNull(tls *libc.TLS, pPage uintptr) {
	_sqlite3PagerUnrefNotNull(tls, (*TMemPage)(unsafe.Pointer(pPage)).FpDbPage)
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

func _rtreeEndTransaction(tls *libc.TLS, pVtab uintptr) (r int32) {
	var pRtree uintptr
	pRtree = pVtab
	(*TRtree)(unsafe.Pointer(pRtree)).FinWrTrans = uint8(0)
	_nodeBlobReset(tls, pRtree)
	return SQLITE_OK
}

func _sqlite3BackupRestart(tls *libc.TLS, pBackup uintptr) {
	var p uintptr
	p = pBackup
	for {
		if !(p != 0) {
			break
		}
		(*Tsqlite3_backup)(unsafe.Pointer(p)).FiNext = uint32(1)
		goto _1
	_1:
		;
		p = (*Tsqlite3_backup)(unsafe.Pointer(p)).FpNext
	}
}

func _sqlite3BackupUpdate(tls *libc.TLS, pBackup uintptr, iPage TPgno, aData uintptr) {
	if pBackup != 0 {
		_backupUpdate(tls, pBackup, iPage, aData)
	}
}

func _sqlite3BitvecCreate(tls *libc.TLS, iSize Tu32) (r uintptr) {
	var p uintptr
	p = _sqlite3MallocZero(tls, uint64(512))
	if p != 0 {
		(*TBitvec)(unsafe.Pointer(p)).FiSize = iSize
	}
	return p
}

func _sqlite3BitvecTest(tls *libc.TLS, p uintptr, i Tu32) (r int32) {
	return libc.BoolInt32(p != 0 && _sqlite3BitvecTestNotNull(tls, p, i) != 0)
}

func _sqlite3BtreeBeginStmt(tls *libc.TLS, p uintptr, iStatement int32) (r int32) {
	var pBt uintptr
	var rc int32
	pBt = (*TBtree)(unsafe.Pointer(p)).FpBt
	_sqlite3BtreeEnter(tls, p)
	rc = _sqlite3PagerOpenSavepoint(tls, (*TBtShared)(unsafe.Pointer(pBt)).FpPager, iStatement)
	_sqlite3BtreeLeave(tls, p)
	return rc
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

func _sqlite3BtreeCursorHasHint(tls *libc.TLS, pCsr uintptr, mask uint32) (r int32) {
	return libc.BoolInt32(uint32((*TBtCursor)(unsafe.Pointer(pCsr)).Fhints)&mask != 0)
}

func _sqlite3BtreeCursorUnpin(tls *libc.TLS, pCur uintptr) {
	var v1 uintptr
	v1 = pCur + 1
	*(*Tu8)(unsafe.Pointer(v1)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v1))) & int32(-65))
}

func _sqlite3BtreeEnter(tls *libc.TLS, p uintptr) {
	if !((*TBtree)(unsafe.Pointer(p)).Fsharable != 0) {
		return
	}
	(*TBtree)(unsafe.Pointer(p)).FwantToLock = (*TBtree)(unsafe.Pointer(p)).FwantToLock + 1
	if (*TBtree)(unsafe.Pointer(p)).Flocked != 0 {
		return
	}
	_btreeLockCarefully(tls, p)
}

func _sqlite3BtreeGetAutoVacuum(tls *libc.TLS, p uintptr) (r int32) {
	var rc, v1, v2 int32
	_sqlite3BtreeEnter(tls, p)
	if !((*TBtShared)(unsafe.Pointer((*TBtree)(unsafe.Pointer(p)).FpBt)).FautoVacuum != 0) {
		v1 = BTREE_AUTOVACUUM_NONE
	} else {
		if !((*TBtShared)(unsafe.Pointer((*TBtree)(unsafe.Pointer(p)).FpBt)).FincrVacuum != 0) {
			v2 = int32(BTREE_AUTOVACUUM_FULL)
		} else {
			v2 = int32(BTREE_AUTOVACUUM_INCR)
		}
		v1 = v2
	}
	rc = v1
	_sqlite3BtreeLeave(tls, p)
	return rc
}

func _sqlite3BtreeIsInBackup(tls *libc.TLS, p uintptr) (r int32) {
	return libc.BoolInt32((*TBtree)(unsafe.Pointer(p)).FnBackup != 0)
}

func _sqlite3BtreeLastPage(tls *libc.TLS, p uintptr) (r TPgno) {
	return _btreePagecount(tls, (*TBtree)(unsafe.Pointer(p)).FpBt)
}

func _sqlite3BtreeMaxPageCount(tls *libc.TLS, p uintptr, mxPage TPgno) (r TPgno) {
	var n TPgno
	_sqlite3BtreeEnter(tls, p)
	n = _sqlite3PagerMaxPageCount(tls, (*TBtShared)(unsafe.Pointer((*TBtree)(unsafe.Pointer(p)).FpBt)).FpPager, mxPage)
	_sqlite3BtreeLeave(tls, p)
	return n
}

func _sqlite3BtreeSchemaLocked(tls *libc.TLS, p uintptr) (r int32) {
	var rc int32
	_sqlite3BtreeEnter(tls, p)
	rc = _querySharedCacheTableLock(tls, p, uint32(SCHEMA_ROOT), uint8(READ_LOCK))
	_sqlite3BtreeLeave(tls, p)
	return rc
}

func _sqlite3BtreeSetPagerFlags(tls *libc.TLS, p uintptr, pgFlags uint32) (r int32) {
	var pBt uintptr
	pBt = (*TBtree)(unsafe.Pointer(p)).FpBt
	_sqlite3BtreeEnter(tls, p)
	_sqlite3PagerSetFlags(tls, (*TBtShared)(unsafe.Pointer(pBt)).FpPager, pgFlags)
	_sqlite3BtreeLeave(tls, p)
	return SQLITE_OK
}

func _sqlite3InvokeBusyHandler(tls *libc.TLS, p uintptr) (r int32) {
	var rc int32
	if (*TBusyHandler)(unsafe.Pointer(p)).FxBusyHandler == 0 || (*TBusyHandler)(unsafe.Pointer(p)).FnBusy < 0 {
		return 0
	}
	rc = (*(*func(*libc.TLS, uintptr, int32) int32)(unsafe.Pointer(&struct{ uintptr }{(*TBusyHandler)(unsafe.Pointer(p)).FxBusyHandler})))(tls, (*TBusyHandler)(unsafe.Pointer(p)).FpBusyArg, (*TBusyHandler)(unsafe.Pointer(p)).FnBusy)
	if rc == 0 {
		(*TBusyHandler)(unsafe.Pointer(p)).FnBusy = -int32(1)
	} else {
		(*TBusyHandler)(unsafe.Pointer(p)).FnBusy = (*TBusyHandler)(unsafe.Pointer(p)).FnBusy + 1
	}
	return rc
}

func _sqlite3MemJournalOpen(tls *libc.TLS, pJfd uintptr) {
	_sqlite3JournalOpen(tls, uintptr(0), uintptr(0), pJfd, 0, -int32(1))
}

func _sqlite3OsLock(tls *libc.TLS, id uintptr, lockType int32) (r int32) {
	return (*(*func(*libc.TLS, uintptr, int32) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_io_methods)(unsafe.Pointer((*Tsqlite3_file)(unsafe.Pointer(id)).FpMethods)).FxLock})))(tls, id, lockType)
}

func _sqlite3PageFree(tls *libc.TLS, p uintptr) {
	_pcache1Free(tls, p)
}

func _sqlite3PageMalloc(tls *libc.TLS, sz int32) (r uintptr) {
	return _pcache1Alloc(tls, sz)
}

func _sqlite3PagerDataVersion(tls *libc.TLS, pPager uintptr) (r Tu32) {
	return (*TPager)(unsafe.Pointer(pPager)).FiDataVersion
}

func _sqlite3PagerFile(tls *libc.TLS, pPager uintptr) (r uintptr) {
	return (*TPager)(unsafe.Pointer(pPager)).Ffd
}

func _sqlite3PagerFlush(tls *libc.TLS, pPager uintptr) (r int32) {
	var pList, pNext uintptr
	var rc int32
	rc = (*TPager)(unsafe.Pointer(pPager)).FerrCode
	if !((*TPager)(unsafe.Pointer(pPager)).FmemDb != 0) {
		pList = _sqlite3PcacheDirtyList(tls, (*TPager)(unsafe.Pointer(pPager)).FpPCache)
		for rc == SQLITE_OK && pList != 0 {
			pNext = (*TPgHdr)(unsafe.Pointer(pList)).FpDirty
			if (*TPgHdr)(unsafe.Pointer(pList)).FnRef == 0 {
				rc = _pagerStress(tls, pPager, pList)
			}
			pList = pNext
		}
	}
	return rc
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

func _sqlite3PagerJrnlFile(tls *libc.TLS, pPager uintptr) (r uintptr) {
	var v1 uintptr
	if (*TPager)(unsafe.Pointer(pPager)).FpWal != 0 {
		v1 = _sqlite3WalFile(tls, (*TPager)(unsafe.Pointer(pPager)).FpWal)
	} else {
		v1 = (*TPager)(unsafe.Pointer(pPager)).Fjfd
	}
	return v1
}

func _sqlite3PagerLookup(tls *libc.TLS, pPager uintptr, pgno TPgno) (r uintptr) {
	var pPage uintptr
	pPage = _sqlite3PcacheFetch(tls, (*TPager)(unsafe.Pointer(pPager)).FpPCache, pgno, 0)
	if pPage == 0 {
		return uintptr(0)
	}
	return _sqlite3PcacheFetchFinish(tls, (*TPager)(unsafe.Pointer(pPager)).FpPCache, pgno, pPage)
}

func _sqlite3PagerMaxPageCount(tls *libc.TLS, pPager uintptr, mxPage TPgno) (r TPgno) {
	if mxPage > 0 {
		(*TPager)(unsafe.Pointer(pPager)).FmxPgno = mxPage
	}
	return (*TPager)(unsafe.Pointer(pPager)).FmxPgno
}

func _sqlite3PagerOpenSavepoint(tls *libc.TLS, pPager uintptr, nSavepoint int32) (r int32) {
	if nSavepoint > (*TPager)(unsafe.Pointer(pPager)).FnSavepoint && (*TPager)(unsafe.Pointer(pPager)).FuseJournal != 0 {
		return _pagerOpenSavepoint(tls, pPager, nSavepoint)
	} else {
		return SQLITE_OK
	}
	return r
}

func _sqlite3PagerPageRefcount(tls *libc.TLS, pPage uintptr) (r int32) {
	return int32(_sqlite3PcachePageRefcount(tls, pPage))
}

func _sqlite3PagerSetMmapLimit(tls *libc.TLS, pPager uintptr, szMmap Tsqlite3_int64) {
	(*TPager)(unsafe.Pointer(pPager)).FszMmap = szMmap
	_pagerFixMaplimit(tls, pPager)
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

func _sqlite3PagerVfs(tls *libc.TLS, pPager uintptr) (r uintptr) {
	return (*TPager)(unsafe.Pointer(pPager)).FpVfs
}

func _sqlite3PcacheClose(tls *libc.TLS, pCache uintptr) {
	(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{_sqlite3Config.Fpcache2.FxDestroy})))(tls, (*TPCache)(unsafe.Pointer(pCache)).FpCache)
}

func _sqlite3PcacheDirtyList(tls *libc.TLS, pCache uintptr) (r uintptr) {
	var p uintptr
	p = (*TPCache)(unsafe.Pointer(pCache)).FpDirty
	for {
		if !(p != 0) {
			break
		}
		(*TPgHdr)(unsafe.Pointer(p)).FpDirty = (*TPgHdr)(unsafe.Pointer(p)).FpDirtyNext
		goto _1
	_1:
		;
		p = (*TPgHdr)(unsafe.Pointer(p)).FpDirtyNext
	}
	return _pcacheSortDirtyList(tls, (*TPCache)(unsafe.Pointer(pCache)).FpDirty)
}

func _sqlite3PcachePageRefcount(tls *libc.TLS, p uintptr) (r Ti64) {
	return (*TPgHdr)(unsafe.Pointer(p)).FnRef
}

func _sqlite3PcachePagecount(tls *libc.TLS, pCache uintptr) (r int32) {
	return (*(*func(*libc.TLS, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{_sqlite3Config.Fpcache2.FxPagecount})))(tls, (*TPCache)(unsafe.Pointer(pCache)).FpCache)
}

func _sqlite3PcacheRefCount(tls *libc.TLS, pCache uintptr) (r Ti64) {
	return (*TPCache)(unsafe.Pointer(pCache)).FnRefSum
}

func _sqlite3RCStrNew(tls *libc.TLS, N Tu64) (r uintptr) {
	var p uintptr
	p = Xsqlite3_malloc64(tls, N+8+1)
	if p == 0 {
		return uintptr(0)
	}
	(*TRCStr)(unsafe.Pointer(p)).FnRCRef = uint64(1)
	return p + 1*8
}

func _sqlite3RCStrRef(tls *libc.TLS, z uintptr) (r uintptr) {
	var p uintptr
	p = z
	p -= 8
	(*TRCStr)(unsafe.Pointer(p)).FnRCRef = (*TRCStr)(unsafe.Pointer(p)).FnRCRef + 1
	return z
}

func _sqlite3WalFile(tls *libc.TLS, pWal uintptr) (r uintptr) {
	return (*TWal)(unsafe.Pointer(pWal)).FpWalFd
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

func _subjournalPageIfRequired(tls *libc.TLS, pPg uintptr) (r int32) {
	if _subjRequiresPage(tls, pPg) != 0 {
		return _subjournalPage(tls, pPg)
	} else {
		return SQLITE_OK
	}
	return r
}

func _vdbeIncrMergerSetThreads(tls *libc.TLS, pIncr uintptr) {
	(*TIncrMerger)(unsafe.Pointer(pIncr)).FbUseThread = int32(1)
	(*TSortSubtask)(unsafe.Pointer((*TIncrMerger)(unsafe.Pointer(pIncr)).FpTask)).Ffile2.FiEof -= int64((*TIncrMerger)(unsafe.Pointer(pIncr)).FmxSz)
}

func _walSehCleanupHash(tls *libc.TLS, pWal uintptr, pNotUsed uintptr) (r int32) {
	_ = pNotUsed
	_walCleanupHash(tls, pWal)
	return SQLITE_OK
}

func _sqlite3BtreeOpen(tls *libc.TLS, pVfs uintptr, zFilename uintptr, db uintptr, ppBtree unsafe.Pointer, flags int32, vfsFlags int32) (r int32) {
	bp := tls.Alloc(112)
	defer tls.Free(112)
	var i, iDb, isMemdb, isTempDb, nFilename, nFullPathname, rc, v1 int32
	var mutexOpen, mutexShared, mutexShared1, p, pBt, pExisting, pFile, pSib, zFullPathname, v4 uintptr
	var nReserve Tu8
	var _ [100]uint8
	pBt = uintptr(0)
	mutexOpen = uintptr(0)
	rc = SQLITE_OK
	isTempDb = libc.BoolInt32(zFilename == 0 || int32(*(*uint8)(unsafe.Pointer(zFilename))) == 0)
	isMemdb = libc.BoolInt32(zFilename != 0 && libc.Xstrcmp(tls, zFilename, __ccgo_ts+4381) == 0 || isTempDb != 0 && _sqlite3TempInMemory(tls, db) != 0 || vfsFlags&128 != 0)
	if isMemdb != 0 {
		flags = flags | 2
	}
	if vfsFlags&256 != 0 && (isMemdb != 0 || isTempDb != 0) {
		vfsFlags = vfsFlags&int32(-257) | 512
	}
	p = _sqlite3MallocZero(tls, uint64(72))
	if !(p != 0) {
		return int32(SQLITE_NOMEM)
	}
	(*TBtree)(unsafe.Pointer(p)).FinTrans = uint8(TRANS_NONE)
	(*TBtree)(unsafe.Pointer(p)).Fdb = db
	(*TBtree)(unsafe.Pointer(p)).Flock.FpBtree = p
	(*TBtree)(unsafe.Pointer(p)).Flock.FiTable = uint32(1)
	if isTempDb == 0 && (isMemdb == 0 || vfsFlags&64 != 0) {
		if vfsFlags&131072 != 0 {
			nFilename = _sqlite3Strlen30(tls, zFilename) + 1
			nFullPathname = (*Tsqlite3_vfs)(unsafe.Pointer(pVfs)).FmxPathname + 1
			if nFullPathname > nFilename {
				v1 = nFullPathname
			} else {
				v1 = nFilename
			}
			zFullPathname = _sqlite3Malloc(tls, uint64(v1))
			(*TBtree)(unsafe.Pointer(p)).Fsharable = uint8(1)
			if !(zFullPathname != 0) {
				Xsqlite3_free(tls, p)
				return int32(SQLITE_NOMEM)
			}
			if isMemdb != 0 {
				libc.Xmemcpy(tls, zFullPathname, zFilename, uint64(nFilename))
			} else {
				rc = _sqlite3OsFullPathname(tls, pVfs, zFilename, nFullPathname, zFullPathname)
				if rc != 0 {
					if rc == int32(512) {
						rc = SQLITE_OK
					} else {
						Xsqlite3_free(tls, zFullPathname)
						Xsqlite3_free(tls, p)
						return rc
					}
				}
			}
			mutexOpen = _sqlite3MutexAlloc(tls, int32(SQLITE_MUTEX_STATIC_OPEN))
			Xsqlite3_mutex_enter(tls, mutexOpen)
			mutexShared = _sqlite3MutexAlloc(tls, int32(SQLITE_MUTEX_STATIC_MAIN))
			Xsqlite3_mutex_enter(tls, mutexShared)
			pBt = _sqlite3SharedCacheList
			for {
				if !(pBt != 0) {
					break
				}
				if 0 == libc.Xstrcmp(tls, zFullPathname, _sqlite3PagerFilename(tls, (*TBtShared)(unsafe.Pointer(pBt)).FpPager, 0)) && _sqlite3PagerVfs(tls, (*TBtShared)(unsafe.Pointer(pBt)).FpPager) == pVfs {
					iDb = (*Tsqlite3)(unsafe.Pointer(db)).FnDb - 1
					for {
						if !(iDb >= 0) {
							break
						}
						pExisting = (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb)*32))).FpBt
						if pExisting != 0 && (*TBtree)(unsafe.Pointer(pExisting)).FpBt == pBt {
							Xsqlite3_mutex_leave(tls, mutexShared)
							Xsqlite3_mutex_leave(tls, mutexOpen)
							Xsqlite3_free(tls, zFullPathname)
							Xsqlite3_free(tls, p)
							return int32(SQLITE_CONSTRAINT)
						}
						goto _3
					_3:
						;
						iDb = iDb - 1
					}
					(*TBtree)(unsafe.Pointer(p)).FpBt = pBt
					(*TBtShared)(unsafe.Pointer(pBt)).FnRef = (*TBtShared)(unsafe.Pointer(pBt)).FnRef + 1
					break
				}
				goto _2
			_2:
				;
				pBt = (*TBtShared)(unsafe.Pointer(pBt)).FpNext
			}
			Xsqlite3_mutex_leave(tls, mutexShared)
			Xsqlite3_free(tls, zFullPathname)
		}
	}
	if pBt == 0 {
		*(*[8]byte)(unsafe.Pointer(bp + 16)) = [8]byte{}
		pBt = _sqlite3MallocZero(tls, uint64(152))
		if pBt == 0 {
			rc = int32(SQLITE_NOMEM)
			goto btree_open_out
		}
		rc = _sqlite3PagerOpen(tls, pVfs, pBt, zFilename, int32(136), flags, vfsFlags, __ccgo_fp(_pageReinit))
		if rc == SQLITE_OK {
			_sqlite3PagerSetMmapLimit(tls, (*TBtShared)(unsafe.Pointer(pBt)).FpPager, (*Tsqlite3)(unsafe.Pointer(db)).FszMmap)
			rc = _sqlite3PagerReadFileheader(tls, (*TBtShared)(unsafe.Pointer(pBt)).FpPager, int32(100), bp)
		}
		if rc != SQLITE_OK {
			goto btree_open_out
		}
		(*TBtShared)(unsafe.Pointer(pBt)).FopenFlags = uint8(flags)
		(*TBtShared)(unsafe.Pointer(pBt)).Fdb = db
		_sqlite3PagerSetBusyHandler(tls, (*TBtShared)(unsafe.Pointer(pBt)).FpPager, __ccgo_fp(_btreeInvokeBusyHandler), pBt)
		(*TBtree)(unsafe.Pointer(p)).FpBt = pBt
		(*TBtShared)(unsafe.Pointer(pBt)).FpCursor = uintptr(0)
		(*TBtShared)(unsafe.Pointer(pBt)).FpPage1 = uintptr(0)
		if _sqlite3PagerIsreadonly(tls, (*TBtShared)(unsafe.Pointer(pBt)).FpPager) != 0 {
			v4 = pBt + 40
			*(*Tu16)(unsafe.Pointer(v4)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v4))) | int32(1))
		}
		(*TBtShared)(unsafe.Pointer(pBt)).FpageSize = uint32(int32((*(*[100]uint8)(unsafe.Pointer(bp)))[int32(16)])<<8 | int32((*(*[100]uint8)(unsafe.Pointer(bp)))[int32(17)])<<16)
		if (*TBtShared)(unsafe.Pointer(pBt)).FpageSize < 512 || (*TBtShared)(unsafe.Pointer(pBt)).FpageSize > 65536 || ((*TBtShared)(unsafe.Pointer(pBt)).FpageSize-1)&(*TBtShared)(unsafe.Pointer(pBt)).FpageSize != 0 {
			(*TBtShared)(unsafe.Pointer(pBt)).FpageSize = uint32(0)
			if zFilename != 0 && !(isMemdb != 0) {
				(*TBtShared)(unsafe.Pointer(pBt)).FautoVacuum = uint8(0)
				(*TBtShared)(unsafe.Pointer(pBt)).FincrVacuum = uint8(0)
			}
			nReserve = uint8(0)
		} else {
			nReserve = (*(*[100]uint8)(unsafe.Pointer(bp)))[int32(20)]
			v4 = pBt + 40
			*(*Tu16)(unsafe.Pointer(v4)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v4))) | int32(2))
			if _sqlite3Get4byte(tls, unsafe.Pointer(bp+52)) != 0 {
				v1 = int32(1)
			} else {
				v1 = 0
			}
			(*TBtShared)(unsafe.Pointer(pBt)).FautoVacuum = uint8(v1)
			if _sqlite3Get4byte(tls, unsafe.Pointer(bp+64)) != 0 {
				v1 = int32(1)
			} else {
				v1 = 0
			}
			(*TBtShared)(unsafe.Pointer(pBt)).FincrVacuum = uint8(v1)
		}
		rc = _sqlite3PagerSetPagesize(tls, (*TBtShared)(unsafe.Pointer(pBt)).FpPager, unsafe.Pointer(pBt+52), int32(nReserve))
		if rc != 0 {
			goto btree_open_out
		}
		(*TBtShared)(unsafe.Pointer(pBt)).FusableSize = (*TBtShared)(unsafe.Pointer(pBt)).FpageSize - uint32(nReserve)
		(*TBtShared)(unsafe.Pointer(pBt)).FnRef = int32(1)
		if (*TBtree)(unsafe.Pointer(p)).Fsharable != 0 {
			mutexShared1 = _sqlite3MutexAlloc(tls, int32(SQLITE_MUTEX_STATIC_MAIN))
			if libc.Bool(int32(SQLITE_THREADSAFE) != 0) && _sqlite3Config.FbCoreMutex != 0 {
				(*TBtShared)(unsafe.Pointer(pBt)).Fmutex = _sqlite3MutexAlloc(tls, SQLITE_MUTEX_FAST)
				if (*TBtShared)(unsafe.Pointer(pBt)).Fmutex == 0 {
					rc = int32(SQLITE_NOMEM)
					goto btree_open_out
				}
			}
			Xsqlite3_mutex_enter(tls, mutexShared1)
			(*TBtShared)(unsafe.Pointer(pBt)).FpNext = _sqlite3SharedCacheList
			_sqlite3SharedCacheList = pBt
			Xsqlite3_mutex_leave(tls, mutexShared1)
		}
	}
	if (*TBtree)(unsafe.Pointer(p)).Fsharable != 0 {
		i = 0
		for {
			if !(i < (*Tsqlite3)(unsafe.Pointer(db)).FnDb) {
				break
			}
			v4 = (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(i)*32))).FpBt
			pSib = v4
			if v4 != 0 && (*TBtree)(unsafe.Pointer(pSib)).Fsharable != 0 {
				for (*TBtree)(unsafe.Pointer(pSib)).FpPrev != 0 {
					pSib = (*TBtree)(unsafe.Pointer(pSib)).FpPrev
				}
				if uint64((*TBtree)(unsafe.Pointer(p)).FpBt) < uint64((*TBtree)(unsafe.Pointer(pSib)).FpBt) {
					(*TBtree)(unsafe.Pointer(p)).FpNext = pSib
					(*TBtree)(unsafe.Pointer(p)).FpPrev = uintptr(0)
					(*TBtree)(unsafe.Pointer(pSib)).FpPrev = p
				} else {
					for (*TBtree)(unsafe.Pointer(pSib)).FpNext != 0 && uint64((*TBtree)(unsafe.Pointer((*TBtree)(unsafe.Pointer(pSib)).FpNext)).FpBt) < uint64((*TBtree)(unsafe.Pointer(p)).FpBt) {
						pSib = (*TBtree)(unsafe.Pointer(pSib)).FpNext
					}
					(*TBtree)(unsafe.Pointer(p)).FpNext = (*TBtree)(unsafe.Pointer(pSib)).FpNext
					(*TBtree)(unsafe.Pointer(p)).FpPrev = pSib
					if (*TBtree)(unsafe.Pointer(p)).FpNext != 0 {
						(*TBtree)(unsafe.Pointer((*TBtree)(unsafe.Pointer(p)).FpNext)).FpPrev = p
					}
					(*TBtree)(unsafe.Pointer(pSib)).FpNext = p
				}
				break
			}
			goto _8
		_8:
			;
			i = i + 1
		}
	}
	*(*uintptr)(ppBtree) = p
	goto btree_open_out
btree_open_out:
	;
	if rc != SQLITE_OK {
		if pBt != 0 && (*TBtShared)(unsafe.Pointer(pBt)).FpPager != 0 {
			_sqlite3PagerClose(tls, (*TBtShared)(unsafe.Pointer(pBt)).FpPager, uintptr(0))
		}
		Xsqlite3_free(tls, pBt)
		Xsqlite3_free(tls, p)
		*(*uintptr)(ppBtree) = uintptr(0)
	} else {
		if _sqlite3BtreeSchema(tls, p, 0, uintptr(0)) == 0 {
			_sqlite3BtreeSetCacheSize(tls, p, -int32(2000))
		}
		pFile = _sqlite3PagerFile(tls, (*TBtShared)(unsafe.Pointer(pBt)).FpPager)
		if (*Tsqlite3_file)(unsafe.Pointer(pFile)).FpMethods != 0 {
			_sqlite3OsFileControlHint(tls, pFile, int32(SQLITE_FCNTL_PDB), pBt+8)
		}
	}
	if mutexOpen != 0 {
		Xsqlite3_mutex_leave(tls, mutexOpen)
	}
	return rc
}

func _attachFunc(tls *libc.TLS, context uintptr, NotUsed int32, argv uintptr) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var aNew, db, pNew, pNewBt, pNewSchema, pPager, pVfs, zErr, zFile, zName, zPath uintptr
	var flags uint32
	var i, iDb, rc int32
	var _ uintptr
	rc = 0
	db = Xsqlite3_context_db_handle(tls, context)
	zPath = uintptr(0)
	zErr = uintptr(0)
	pNew = uintptr(0)
	*(*uintptr)(unsafe.Pointer(bp)) = uintptr(0)
	_ = NotUsed
	zFile = Xsqlite3_value_text(tls, *(*uintptr)(unsafe.Pointer(argv)))
	zName = Xsqlite3_value_text(tls, *(*uintptr)(unsafe.Pointer(argv + 1*8)))
	if zFile == 0 {
		zFile = __ccgo_ts + 1732
	}
	if zName == 0 {
		zName = __ccgo_ts + 1732
	}
	if int32(uint32(*(*uint8)(unsafe.Pointer(db + 200 + 8))&0x8>>3)) != 0 {
		pNewBt = uintptr(0)
		pNew = (*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr((*Tsqlite3)(unsafe.Pointer(db)).Finit1.FiDb)*32
		if _sqlite3BtreeTxnState(tls, (*TDb)(unsafe.Pointer(pNew)).FpBt) != SQLITE_TXN_NONE || _sqlite3BtreeIsInBackup(tls, (*TDb)(unsafe.Pointer(pNew)).FpBt) != 0 {
			rc = int32(SQLITE_BUSY)
			goto attach_error
		}
		pVfs = Xsqlite3_vfs_find(tls, __ccgo_ts+4154)
		if pVfs == 0 {
			return
		}
		rc = _sqlite3BtreeOpen(tls, pVfs, __ccgo_ts+13362, db, unsafe.Pointer(&pNewBt), 0, int32(SQLITE_OPEN_MAIN_DB))
		if rc == SQLITE_OK {
			pNewSchema = _sqlite3SchemaGet(tls, db, pNewBt)
			if pNewSchema != 0 {
				_detachTempTriggers(tls, db, (*TDb)(unsafe.Pointer(pNew)).FpSchema)
				_sqlite3BtreeClose(tls, (*TDb)(unsafe.Pointer(pNew)).FpBt)
				(*TDb)(unsafe.Pointer(pNew)).FpBt = pNewBt
				(*TDb)(unsafe.Pointer(pNew)).FpSchema = pNewSchema
				if int32((*Tsqlite3)(unsafe.Pointer(db)).Finit1.FiDb) == 0 {
					_sqlite3VtabEponymousTableClearAll(tls, db)
				}
				_sqlite3ExpirePreparedStatements(tls, db, int32(1))
			} else {
				_sqlite3BtreeClose(tls, pNewBt)
				rc = int32(SQLITE_NOMEM)
			}
		}
		if rc != 0 {
			goto attach_error
		}
	} else {
		if (*Tsqlite3)(unsafe.Pointer(db)).FnDb >= *(*int32)(unsafe.Pointer(db + 136 + 7*4))+2 {
			*(*uintptr)(unsafe.Pointer(bp)) = _sqlite3MPrintf(tls, db, __ccgo_ts+13365, libc.VaList(bp+16, *(*int32)(unsafe.Pointer(db + 136 + 7*4))))
			goto attach_error
		}
		i = 0
		for {
			if !(i < (*Tsqlite3)(unsafe.Pointer(db)).FnDb) {
				break
			}
			if _sqlite3DbIsNamed(tls, db, i, zName) != 0 {
				*(*uintptr)(unsafe.Pointer(bp)) = _sqlite3MPrintf(tls, db, __ccgo_ts+13402, libc.VaList(bp+16, zName))
				goto attach_error
			}
			goto _1
		_1:
			;
			i = i + 1
		}
		if (*Tsqlite3)(unsafe.Pointer(db)).FaDb == db+704 {
			aNew = _sqlite3DbMallocRawNN(tls, db, uint64(96))
			if aNew == 0 {
				return
			}
			libc.Xmemcpy(tls, aNew, (*Tsqlite3)(unsafe.Pointer(db)).FaDb, uint64(64))
		} else {
			aNew = _sqlite3DbRealloc(tls, db, (*Tsqlite3)(unsafe.Pointer(db)).FaDb, uint64(32)*uint64(int64(1)+int64((*Tsqlite3)(unsafe.Pointer(db)).FnDb)))
			if aNew == 0 {
				return
			}
		}
		(*Tsqlite3)(unsafe.Pointer(db)).FaDb = aNew
		pNew = (*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr((*Tsqlite3)(unsafe.Pointer(db)).FnDb)*32
		*(*[32]byte)(unsafe.Pointer(pNew)) = [32]byte{}
		flags = (*Tsqlite3)(unsafe.Pointer(db)).FopenFlags
		rc = _sqlite3ParseUri(tls, (*Tsqlite3_vfs)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FpVfs)).FzName, zFile, unsafe.Pointer(&flags), unsafe.Pointer(&pVfs), unsafe.Pointer(&zPath), unsafe.Pointer(&zErr))
		if rc != SQLITE_OK {
			if rc == 7 {
				_sqlite3OomFault(tls, db)
			}
			Xsqlite3_result_error(tls, context, zErr, -int32(1))
			Xsqlite3_free(tls, zErr)
			return
		}
		if (*Tsqlite3)(unsafe.Pointer(db)).Fflags&uint64(137438953472) == 0 {
			flags = flags & uint32(4294967289)
			flags = flags | 1
		} else {
			if (*Tsqlite3)(unsafe.Pointer(db)).Fflags&uint64(68719476736) == 0 {
				flags = flags & uint32(4294967291)
			}
		}
		flags = flags | 256
		rc = _sqlite3BtreeOpen(tls, pVfs, zPath, db, unsafe.Pointer(pNew+8), 0, int32(flags))
		(*Tsqlite3)(unsafe.Pointer(db)).FnDb = (*Tsqlite3)(unsafe.Pointer(db)).FnDb + 1
		(*TDb)(unsafe.Pointer(pNew)).FzDbSName = _sqlite3DbStrDup(tls, db, zName)
	}
	(*Tsqlite3)(unsafe.Pointer(db)).FnoSharedCache = uint8(0)
	if rc == 19 {
		rc = int32(SQLITE_ERROR)
		*(*uintptr)(unsafe.Pointer(bp)) = _sqlite3MPrintf(tls, db, __ccgo_ts+13432, 0)
	} else {
		if rc == SQLITE_OK {
			(*TDb)(unsafe.Pointer(pNew)).FpSchema = _sqlite3SchemaGet(tls, db, (*TDb)(unsafe.Pointer(pNew)).FpBt)
			if !((*TDb)(unsafe.Pointer(pNew)).FpSchema != 0) {
				rc = int32(SQLITE_NOMEM)
			} else {
				if (*TSchema)(unsafe.Pointer((*TDb)(unsafe.Pointer(pNew)).FpSchema)).Ffile_format != 0 && int32((*TSchema)(unsafe.Pointer((*TDb)(unsafe.Pointer(pNew)).FpSchema)).Fenc) != int32((*Tsqlite3)(unsafe.Pointer(db)).Fenc) {
					*(*uintptr)(unsafe.Pointer(bp)) = _sqlite3MPrintf(tls, db, __ccgo_ts+13461, 0)
					rc = int32(SQLITE_ERROR)
				}
			}
			_sqlite3BtreeEnter(tls, (*TDb)(unsafe.Pointer(pNew)).FpBt)
			pPager = _sqlite3BtreePager(tls, (*TDb)(unsafe.Pointer(pNew)).FpBt)
			_sqlite3PagerLockingMode(tls, pPager, int32((*Tsqlite3)(unsafe.Pointer(db)).FdfltLockMode))
			_sqlite3BtreeSecureDelete(tls, (*TDb)(unsafe.Pointer(pNew)).FpBt, _sqlite3BtreeSecureDelete(tls, (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb))).FpBt, -int32(1)))
			_sqlite3BtreeSetPagerFlags(tls, (*TDb)(unsafe.Pointer(pNew)).FpBt, uint32(uint64(PAGER_SYNCHRONOUS_FULL)|(*Tsqlite3)(unsafe.Pointer(db)).Fflags&56))
			_sqlite3BtreeLeave(tls, (*TDb)(unsafe.Pointer(pNew)).FpBt)
		}
	}
	(*TDb)(unsafe.Pointer(pNew)).Fsafety_level = uint8(3)
	if rc == SQLITE_OK && (*TDb)(unsafe.Pointer(pNew)).FzDbSName == 0 {
		rc = int32(SQLITE_NOMEM)
	}
	Xsqlite3_free_filename(tls, zPath)
	if rc == SQLITE_OK {
		_sqlite3BtreeEnterAll(tls, db)
		(*Tsqlite3)(unsafe.Pointer(db)).Finit1.FiDb = uint8(0)
		*(*Tu32)(unsafe.Pointer(db + 44)) &= uint32(4294967279)
		if !(int32(uint32(*(*uint8)(unsafe.Pointer(db + 200 + 8))&0x8>>3)) != 0) {
			rc = _sqlite3Init(tls, db, bp)
		}
		_sqlite3BtreeLeaveAll(tls, db)
	}
	if rc != 0 {
		if !(int32(uint32(*(*uint8)(unsafe.Pointer(db + 200 + 8))&0x8>>3)) != 0) {
			iDb = (*Tsqlite3)(unsafe.Pointer(db)).FnDb - 1
			if (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb)*32))).FpBt != 0 {
				_sqlite3BtreeClose(tls, (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb)*32))).FpBt)
				(*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb)*32))).FpBt = uintptr(0)
				(*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb)*32))).FpSchema = uintptr(0)
			}
			_sqlite3ResetAllSchemasOfConnection(tls, db)
			(*Tsqlite3)(unsafe.Pointer(db)).FnDb = iDb
			if rc == 7 || rc == int32(3082) {
				_sqlite3OomFault(tls, db)
				_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), *(*uintptr)(unsafe.Pointer(bp)))
				*(*uintptr)(unsafe.Pointer(bp)) = _sqlite3MPrintf(tls, db, __ccgo_ts+1702, 0)
			} else {
				if *(*uintptr)(unsafe.Pointer(bp)) == 0 {
					*(*uintptr)(unsafe.Pointer(bp)) = _sqlite3MPrintf(tls, db, __ccgo_ts+13529, libc.VaList(bp+16, zFile))
				}
			}
		}
		goto attach_error
	}
	return
	goto attach_error
attach_error:
	;
	if *(*uintptr)(unsafe.Pointer(bp)) != 0 {
		Xsqlite3_result_error(tls, context, *(*uintptr)(unsafe.Pointer(bp)), -int32(1))
		_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), *(*uintptr)(unsafe.Pointer(bp)))
	}
	if rc != 0 {
		Xsqlite3_result_error_code(tls, context, rc)
	}
}

func _detachFunc(tls *libc.TLS, context uintptr, NotUsed int32, argv uintptr) {
	bp := tls.Alloc(144)
	defer tls.Free(144)
	var db, pDb, zName uintptr
	var i int32
	var _ [128]uint8
	zName = Xsqlite3_value_text(tls, *(*uintptr)(unsafe.Pointer(argv)))
	db = Xsqlite3_context_db_handle(tls, context)
	pDb = uintptr(0)
	_ = NotUsed
	if zName == 0 {
		zName = __ccgo_ts + 1732
	}
	i = 0
	for {
		if !(i < (*Tsqlite3)(unsafe.Pointer(db)).FnDb) {
			break
		}
		pDb = (*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(i)*32
		if (*TDb)(unsafe.Pointer(pDb)).FpBt == 0 {
			goto _1
		}
		if _sqlite3DbIsNamed(tls, db, i, zName) != 0 {
			break
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	if i >= (*Tsqlite3)(unsafe.Pointer(db)).FnDb {
		Xsqlite3_snprintf(tls, int32(128), bp, __ccgo_ts+13557, libc.VaList(bp+136, zName))
		goto detach_error
	}
	if i < 2 {
		Xsqlite3_snprintf(tls, int32(128), bp, __ccgo_ts+13578, libc.VaList(bp+136, zName))
		goto detach_error
	}
	if _sqlite3BtreeTxnState(tls, (*TDb)(unsafe.Pointer(pDb)).FpBt) != SQLITE_TXN_NONE || _sqlite3BtreeIsInBackup(tls, (*TDb)(unsafe.Pointer(pDb)).FpBt) != 0 {
		Xsqlite3_snprintf(tls, int32(128), bp, __ccgo_ts+13604, libc.VaList(bp+136, zName))
		goto detach_error
	}
	_detachTempTriggers(tls, db, (*TDb)(unsafe.Pointer(pDb)).FpSchema)
	_sqlite3BtreeClose(tls, (*TDb)(unsafe.Pointer(pDb)).FpBt)
	(*TDb)(unsafe.Pointer(pDb)).FpBt = uintptr(0)
	(*TDb)(unsafe.Pointer(pDb)).FpSchema = uintptr(0)
	_sqlite3CollapseDatabaseArray(tls, db)
	return
	goto detach_error
detach_error:
	;
	Xsqlite3_result_error(tls, context, bp, -int32(1))
}

func _jsonAppendControlChar(tls *libc.TLS, p uintptr, c Tu8) {
	if _aSpecial[c] != 0 {
		*(*uint8)(unsafe.Pointer((*TJsonString)(unsafe.Pointer(p)).FzBuf + uintptr((*TJsonString)(unsafe.Pointer(p)).FnUsed))) = uint8('\\')
		*(*uint8)(unsafe.Pointer((*TJsonString)(unsafe.Pointer(p)).FzBuf + uintptr((*TJsonString)(unsafe.Pointer(p)).FnUsed+1))) = _aSpecial[c]
		*(*Tu64)(unsafe.Pointer(p + 24)) += uint64(2)
	} else {
		*(*uint8)(unsafe.Pointer((*TJsonString)(unsafe.Pointer(p)).FzBuf + uintptr((*TJsonString)(unsafe.Pointer(p)).FnUsed))) = uint8('\\')
		*(*uint8)(unsafe.Pointer((*TJsonString)(unsafe.Pointer(p)).FzBuf + uintptr((*TJsonString)(unsafe.Pointer(p)).FnUsed+1))) = uint8('u')
		*(*uint8)(unsafe.Pointer((*TJsonString)(unsafe.Pointer(p)).FzBuf + uintptr((*TJsonString)(unsafe.Pointer(p)).FnUsed+2))) = uint8('0')
		*(*uint8)(unsafe.Pointer((*TJsonString)(unsafe.Pointer(p)).FzBuf + uintptr((*TJsonString)(unsafe.Pointer(p)).FnUsed+3))) = uint8('0')
		*(*uint8)(unsafe.Pointer((*TJsonString)(unsafe.Pointer(p)).FzBuf + uintptr((*TJsonString)(unsafe.Pointer(p)).FnUsed+4))) = *(*uint8)(unsafe.Pointer(__ccgo_ts + 26599 + uintptr(int32(c)>>4)))
		*(*uint8)(unsafe.Pointer((*TJsonString)(unsafe.Pointer(p)).FzBuf + uintptr((*TJsonString)(unsafe.Pointer(p)).FnUsed+5))) = *(*uint8)(unsafe.Pointer(__ccgo_ts + 26599 + uintptr(int32(c)&15)))
		*(*Tu64)(unsafe.Pointer(p + 24)) += uint64(6)
	}
}

func _jsonAppendPathName(tls *libc.TLS, p uintptr) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var i, k, n, sz Tu32
	var needQuote int32
	var z uintptr
	if int32((*TJsonEachCursor)(unsafe.Pointer(p)).FeType) == 11 {
		_jsonPrintf(tls, int32(30), p+56, __ccgo_ts+27126, libc.VaList(bp+8, (*(*TJsonParent)(unsafe.Pointer((*TJsonEachCursor)(unsafe.Pointer(p)).FaParent + uintptr((*TJsonEachCursor)(unsafe.Pointer(p)).FnParent-1)*24))).FiKey))
	} else {
		sz = uint32(0)
		needQuote = 0
		n = _jsonbPayloadSize(tls, unsafe.Pointer(p+192), (*TJsonEachCursor)(unsafe.Pointer(p)).Fi, unsafe.Pointer(&sz))
		k = (*TJsonEachCursor)(unsafe.Pointer(p)).Fi + n
		z = (*TJsonEachCursor)(unsafe.Pointer(p)).FsParse.FaBlob + uintptr(k)
		if sz == 0 || !(int32(_sqlite3CtypeMap[*(*uint8)(unsafe.Pointer(z))])&int32(2) != 0) {
			needQuote = int32(1)
		} else {
			i = uint32(0)
			for {
				if !(i < sz) {
					break
				}
				if !(int32(_sqlite3CtypeMap[*(*uint8)(unsafe.Pointer(z + uintptr(i)))])&int32(6) != 0) {
					needQuote = int32(1)
					break
				}
				goto _1
			_1:
				;
				i = i + 1
			}
		}
		if needQuote != 0 {
			_jsonPrintf(tls, int32(sz+4), p+56, __ccgo_ts+27133, libc.VaList(bp+8, sz, z))
		} else {
			_jsonPrintf(tls, int32(sz+2), p+56, __ccgo_ts+27141, libc.VaList(bp+8, sz, z))
		}
	}
}

func _jsonArrayLengthFunc(tls *libc.TLS, ctx uintptr, argc int32, argv uintptr) {
	var cnt Tsqlite3_int64
	var eErr Tu8
	var i Tu32
	var p, zPath, v1 uintptr
	cnt = 0
	eErr = uint8(0)
	p = _jsonParseFuncArg(tls, ctx, *(*uintptr)(unsafe.Pointer(argv)), uint32(0))
	if p == 0 {
		return
	}
	if argc == 2 {
		zPath = Xsqlite3_value_text(tls, *(*uintptr)(unsafe.Pointer(argv + 1*8)))
		if zPath == 0 {
			_jsonParseFree(tls, p)
			return
		}
		if int32(*(*uint8)(unsafe.Pointer(zPath))) == 36 {
			v1 = zPath + 1
		} else {
			v1 = __ccgo_ts + 26855
		}
		i = _jsonLookupStep(tls, p, uint32(0), v1, uint32(0))
		if i >= 4294967291 {
			if i == 4294967294 {
			} else {
				_jsonBadPathError(tls, ctx, zPath, int32(i))
			}
			eErr = uint8(1)
			i = uint32(0)
		}
	} else {
		i = uint32(0)
	}
	if int32(*(*Tu8)(unsafe.Pointer((*TJsonParse)(unsafe.Pointer(p)).FaBlob + uintptr(i))))&15 == 11 {
		cnt = int64(_jsonbArrayCount(tls, p, i))
	}
	if !(eErr != 0) {
		Xsqlite3_result_int64(tls, ctx, cnt)
	}
	_jsonParseFree(tls, p)
}

func _jsonEachFilter(tls *libc.TLS, cur uintptr, idxNum int32, idxStr uintptr, argc int32, argv uintptr) (r int32) {
	var i, n, sz, v1 Tu32
	var p, zRoot uintptr
	var v2 int32
	p = cur
	zRoot = uintptr(0)
	_ = idxStr
	_ = argc
	_jsonEachCursorReset(tls, p)
	if idxNum == 0 {
		return SQLITE_OK
	}
	*(*[72]byte)(unsafe.Pointer(p + 192)) = [72]byte{}
	(*TJsonEachCursor)(unsafe.Pointer(p)).FsParse.FnJPRef = uint32(1)
	(*TJsonEachCursor)(unsafe.Pointer(p)).FsParse.Fdb = (*TJsonEachCursor)(unsafe.Pointer(p)).Fdb
	if _jsonArgIsJsonb(tls, *(*uintptr)(unsafe.Pointer(argv)), unsafe.Pointer(p+192)) != 0 {
	} else {
		(*TJsonEachCursor)(unsafe.Pointer(p)).FsParse.FzJson = Xsqlite3_value_text(tls, *(*uintptr)(unsafe.Pointer(argv)))
		(*TJsonEachCursor)(unsafe.Pointer(p)).FsParse.FnJson = Xsqlite3_value_bytes(tls, *(*uintptr)(unsafe.Pointer(argv)))
		if (*TJsonEachCursor)(unsafe.Pointer(p)).FsParse.FzJson == 0 {
			v1 = uint32(0)
			(*TJsonEachCursor)(unsafe.Pointer(p)).FiEnd = v1
			(*TJsonEachCursor)(unsafe.Pointer(p)).Fi = v1
			return SQLITE_OK
		}
		if _jsonConvertTextToBlob(tls, p+192, uintptr(0)) != 0 {
			if (*TJsonEachCursor)(unsafe.Pointer(p)).FsParse.Foom != 0 {
				return int32(SQLITE_NOMEM)
			}
			return _jsonEachMalformedInput(tls, cur)
		}
	}
	if idxNum == 3 {
		zRoot = Xsqlite3_value_text(tls, *(*uintptr)(unsafe.Pointer(argv + 1*8)))
		if zRoot == 0 {
			return SQLITE_OK
		}
		if int32(*(*uint8)(unsafe.Pointer(zRoot))) != 36 {
			Xsqlite3_free(tls, (*Tsqlite3_vtab)(unsafe.Pointer((*Tsqlite3_vtab_cursor)(unsafe.Pointer(cur)).FpVtab)).FzErrMsg)
			(*Tsqlite3_vtab)(unsafe.Pointer((*Tsqlite3_vtab_cursor)(unsafe.Pointer(cur)).FpVtab)).FzErrMsg = _jsonBadPathError(tls, uintptr(0), zRoot, 0)
			_jsonEachCursorReset(tls, p)
			if (*Tsqlite3_vtab)(unsafe.Pointer((*Tsqlite3_vtab_cursor)(unsafe.Pointer(cur)).FpVtab)).FzErrMsg != 0 {
				v2 = int32(SQLITE_ERROR)
			} else {
				v2 = int32(SQLITE_NOMEM)
			}
			return v2
		}
		(*TJsonEachCursor)(unsafe.Pointer(p)).FnRoot = uint32(_sqlite3Strlen30(tls, zRoot))
		if int32(*(*uint8)(unsafe.Pointer(zRoot + 1))) == 0 {
			v1 = uint32(0)
			(*TJsonEachCursor)(unsafe.Pointer(p)).Fi = v1
			i = v1
			(*TJsonEachCursor)(unsafe.Pointer(p)).FeType = uint8(0)
		} else {
			i = _jsonLookupStep(tls, p+192, uint32(0), zRoot+1, uint32(0))
			if i >= 4294967291 {
				if i == 4294967294 {
					(*TJsonEachCursor)(unsafe.Pointer(p)).Fi = uint32(0)
					(*TJsonEachCursor)(unsafe.Pointer(p)).FeType = uint8(0)
					(*TJsonEachCursor)(unsafe.Pointer(p)).FiEnd = uint32(0)
					return SQLITE_OK
				}
				Xsqlite3_free(tls, (*Tsqlite3_vtab)(unsafe.Pointer((*Tsqlite3_vtab_cursor)(unsafe.Pointer(cur)).FpVtab)).FzErrMsg)
				(*Tsqlite3_vtab)(unsafe.Pointer((*Tsqlite3_vtab_cursor)(unsafe.Pointer(cur)).FpVtab)).FzErrMsg = _jsonBadPathError(tls, uintptr(0), zRoot, 0)
				_jsonEachCursorReset(tls, p)
				if (*Tsqlite3_vtab)(unsafe.Pointer((*Tsqlite3_vtab_cursor)(unsafe.Pointer(cur)).FpVtab)).FzErrMsg != 0 {
					v2 = int32(SQLITE_ERROR)
				} else {
					v2 = int32(SQLITE_NOMEM)
				}
				return v2
			}
			if (*TJsonEachCursor)(unsafe.Pointer(p)).FsParse.FiLabel != 0 {
				(*TJsonEachCursor)(unsafe.Pointer(p)).Fi = (*TJsonEachCursor)(unsafe.Pointer(p)).FsParse.FiLabel
				(*TJsonEachCursor)(unsafe.Pointer(p)).FeType = uint8(JSONB_OBJECT)
			} else {
				(*TJsonEachCursor)(unsafe.Pointer(p)).Fi = i
				(*TJsonEachCursor)(unsafe.Pointer(p)).FeType = uint8(JSONB_ARRAY)
			}
		}
		_jsonAppendRaw(tls, p+56, zRoot, (*TJsonEachCursor)(unsafe.Pointer(p)).FnRoot)
	} else {
		v1 = uint32(0)
		(*TJsonEachCursor)(unsafe.Pointer(p)).Fi = v1
		i = v1
		(*TJsonEachCursor)(unsafe.Pointer(p)).FeType = uint8(0)
		(*TJsonEachCursor)(unsafe.Pointer(p)).FnRoot = uint32(1)
		_jsonAppendRaw(tls, p+56, __ccgo_ts+27147, uint32(1))
	}
	(*TJsonEachCursor)(unsafe.Pointer(p)).FnParent = uint32(0)
	n = _jsonbPayloadSize(tls, unsafe.Pointer(p+192), i, unsafe.Pointer(&sz))
	(*TJsonEachCursor)(unsafe.Pointer(p)).FiEnd = i + n + sz
	if int32(*(*Tu8)(unsafe.Pointer((*TJsonEachCursor)(unsafe.Pointer(p)).FsParse.FaBlob + uintptr(i))))&15 >= 11 && !((*TJsonEachCursor)(unsafe.Pointer(p)).FbRecursive != 0) {
		(*TJsonEachCursor)(unsafe.Pointer(p)).Fi = i + n
		(*TJsonEachCursor)(unsafe.Pointer(p)).FeType = uint8(int32(*(*Tu8)(unsafe.Pointer((*TJsonEachCursor)(unsafe.Pointer(p)).FsParse.FaBlob + uintptr(i)))) & 15)
		(*TJsonEachCursor)(unsafe.Pointer(p)).FaParent = _sqlite3DbMallocZero(tls, (*TJsonEachCursor)(unsafe.Pointer(p)).Fdb, uint64(24))
		if (*TJsonEachCursor)(unsafe.Pointer(p)).FaParent == 0 {
			return int32(SQLITE_NOMEM)
		}
		(*TJsonEachCursor)(unsafe.Pointer(p)).FnParent = uint32(1)
		(*TJsonEachCursor)(unsafe.Pointer(p)).FnParentAlloc = uint32(1)
		(*(*TJsonParent)(unsafe.Pointer((*TJsonEachCursor)(unsafe.Pointer(p)).FaParent))).FiKey = 0
		(*(*TJsonParent)(unsafe.Pointer((*TJsonEachCursor)(unsafe.Pointer(p)).FaParent))).FiEnd = (*TJsonEachCursor)(unsafe.Pointer(p)).FiEnd
		(*(*TJsonParent)(unsafe.Pointer((*TJsonEachCursor)(unsafe.Pointer(p)).FaParent))).FiHead = (*TJsonEachCursor)(unsafe.Pointer(p)).Fi
		(*(*TJsonParent)(unsafe.Pointer((*TJsonEachCursor)(unsafe.Pointer(p)).FaParent))).FiValue = i
	}
	return SQLITE_OK
}

func _jsonExtractFunc(tls *libc.TLS, ctx uintptr, argc int32, argv uintptr) {
	bp := tls.Alloc(144)
	defer tls.Free(144)
	var flags, i, nPath int32
	var j Tu32
	var p, zPath uintptr
	var _ TJsonString
	p = uintptr(0)
	if argc < 2 {
		return
	}
	p = _jsonParseFuncArg(tls, ctx, *(*uintptr)(unsafe.Pointer(argv)), uint32(0))
	if p == 0 {
		return
	}
	flags = int32(int64(Xsqlite3_user_data(tls, ctx)))
	_jsonStringInit(tls, bp, ctx)
	if argc > 2 {
		_jsonAppendChar(tls, bp, uint8('['))
	}
	i = int32(1)
	for {
		if !(i < argc) {
			break
		}
		zPath = Xsqlite3_value_text(tls, *(*uintptr)(unsafe.Pointer(argv + uintptr(i)*8)))
		if zPath == 0 {
			goto json_extract_error
		}
		nPath = _sqlite3Strlen30(tls, zPath)
		if int32(*(*uint8)(unsafe.Pointer(zPath))) == 36 {
			j = _jsonLookupStep(tls, p, uint32(0), zPath+1, uint32(0))
		} else {
			if flags&3 != 0 {
				_jsonStringInit(tls, bp, ctx)
				if Xsqlite3_value_type(tls, *(*uintptr)(unsafe.Pointer(argv + uintptr(i)*8))) == 1 {
					_jsonAppendRawNZ(tls, bp, __ccgo_ts+26857, uint32(1))
					if int32(*(*uint8)(unsafe.Pointer(zPath))) == 45 {
						_jsonAppendRawNZ(tls, bp, __ccgo_ts+26859, uint32(1))
					}
					_jsonAppendRaw(tls, bp, zPath, uint32(nPath))
					_jsonAppendRawNZ(tls, bp, __ccgo_ts+5398, uint32(2))
				} else {
					if _jsonAllAlphanum(tls, zPath, nPath) != 0 {
						_jsonAppendRawNZ(tls, bp, __ccgo_ts+1767, uint32(1))
						_jsonAppendRaw(tls, bp, zPath, uint32(nPath))
					} else {
						if int32(*(*uint8)(unsafe.Pointer(zPath))) == 91 && nPath >= 3 && int32(*(*uint8)(unsafe.Pointer(zPath + uintptr(nPath-1)))) == 93 {
							_jsonAppendRaw(tls, bp, zPath, uint32(nPath))
						} else {
							_jsonAppendRawNZ(tls, bp, __ccgo_ts+26861, uint32(2))
							_jsonAppendRaw(tls, bp, zPath, uint32(nPath))
							_jsonAppendRawNZ(tls, bp, __ccgo_ts+1733, uint32(1))
						}
					}
				}
				_jsonStringTerminate(tls, bp)
				j = _jsonLookupStep(tls, p, uint32(0), (*(*TJsonString)(unsafe.Pointer(bp))).FzBuf, uint32(0))
				_jsonStringReset(tls, bp)
			} else {
				_jsonBadPathError(tls, ctx, zPath, 0)
				goto json_extract_error
			}
		}
		if j < (*TJsonParse)(unsafe.Pointer(p)).FnBlob {
			if argc == 2 {
				if flags&1 != 0 {
					_jsonStringInit(tls, bp, ctx)
					_jsonTranslateBlobToText(tls, p, j, bp)
					_jsonReturnString(tls, bp, uintptr(0), uintptr(0))
					_jsonStringReset(tls, bp)
					Xsqlite3_result_subtype(tls, ctx, uint32(JSON_SUBTYPE))
				} else {
					_jsonReturnFromBlob(tls, p, j, ctx, 0)
					if flags&int32(18) == 0 && int32(*(*Tu8)(unsafe.Pointer((*TJsonParse)(unsafe.Pointer(p)).FaBlob + uintptr(j))))&15 >= 11 {
						Xsqlite3_result_subtype(tls, ctx, uint32(JSON_SUBTYPE))
					}
				}
			} else {
				_jsonAppendSeparator(tls, bp)
				_jsonTranslateBlobToText(tls, p, j, bp)
			}
		} else {
			if j == 4294967294 {
				if argc == 2 {
					goto json_extract_error
				} else {
					_jsonAppendSeparator(tls, bp)
					_jsonAppendRawNZ(tls, bp, __ccgo_ts+1718, uint32(4))
				}
			} else {
				_jsonBadPathError(tls, ctx, zPath, int32(j))
				goto json_extract_error
			}
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	if argc > 2 {
		_jsonAppendChar(tls, bp, uint8(']'))
		_jsonReturnString(tls, bp, uintptr(0), uintptr(0))
		if flags&16 == 0 {
			Xsqlite3_result_subtype(tls, ctx, uint32(JSON_SUBTYPE))
		}
	}
	goto json_extract_error
json_extract_error:
	;
	_jsonStringReset(tls, bp)
	_jsonParseFree(tls, p)
	return
}

func _jsonLookupStep(tls *libc.TLS, pParse uintptr, iRoot Tu32, zPath uintptr, iLabel Tu32) (r Tu32) {
	bp := tls.Alloc(224)
	defer tls.Free(224)
	var i, iEnd, j, k, n, nIns, nKey, rc, sz, v Tu32
	var kk, nn Tu64
	var rawKey, rawLabel, v5 int32
	var x Tu8
	var zKey, zLabel, v4 uintptr
	var v3 Tu16
	var _ TJsonParse
	var _ TJsonParse
	var _ TJsonParse
	if int32(*(*uint8)(unsafe.Pointer(zPath))) == 0 {
		if (*TJsonParse)(unsafe.Pointer(pParse)).FeEdit != 0 && _jsonBlobMakeEditable(tls, pParse, (*TJsonParse)(unsafe.Pointer(pParse)).FnIns) != 0 {
			n = _jsonbPayloadSize(tls, unsafe.Pointer(pParse), iRoot, unsafe.Pointer(&sz))
			sz = sz + n
			if int32((*TJsonParse)(unsafe.Pointer(pParse)).FeEdit) == 1 {
				if iLabel > 0 {
					sz = sz + (iRoot - iLabel)
					iRoot = iLabel
				}
				_jsonBlobEdit(tls, pParse, iRoot, sz, uintptr(0), uint32(0))
			} else {
				if int32((*TJsonParse)(unsafe.Pointer(pParse)).FeEdit) == 3 {
				} else {
					if int32((*TJsonParse)(unsafe.Pointer(pParse)).FeEdit) == 5 {
						if int32(*(*uint8)(unsafe.Pointer(zPath + uintptr(18446744073709551615)))) != 93 {
							return uint32(JSON_LOOKUP_NOTARRAY)
						} else {
							_jsonBlobEdit(tls, pParse, iRoot, uint32(0), (*TJsonParse)(unsafe.Pointer(pParse)).FaIns, (*TJsonParse)(unsafe.Pointer(pParse)).FnIns)
						}
					} else {
						_jsonBlobEdit(tls, pParse, iRoot, sz, (*TJsonParse)(unsafe.Pointer(pParse)).FaIns, (*TJsonParse)(unsafe.Pointer(pParse)).FnIns)
					}
				}
			}
		}
		(*TJsonParse)(unsafe.Pointer(pParse)).FiLabel = iLabel
		return iRoot
	}
	if int32(*(*uint8)(unsafe.Pointer(zPath))) == 46 {
		rawKey = int32(1)
		x = *(*Tu8)(unsafe.Pointer((*TJsonParse)(unsafe.Pointer(pParse)).FaBlob + uintptr(iRoot)))
		zPath = zPath + 1
		if int32(*(*uint8)(unsafe.Pointer(zPath))) == 34 {
			zKey = zPath + 1
			i = uint32(1)
			for {
				if !(*(*uint8)(unsafe.Pointer(zPath + uintptr(i))) != 0 && int32(*(*uint8)(unsafe.Pointer(zPath + uintptr(i)))) != 34) {
					break
				}
				if int32(*(*uint8)(unsafe.Pointer(zPath + uintptr(i)))) == 92 && int32(*(*uint8)(unsafe.Pointer(zPath + uintptr(i+1)))) != 0 {
					i = i + 1
				}
				goto _1
			_1:
				;
				i = i + 1
			}
			nKey = i - 1
			if *(*uint8)(unsafe.Pointer(zPath + uintptr(i))) != 0 {
				i = i + 1
			} else {
				return uint32(JSON_LOOKUP_PATHERROR)
			}
			rawKey = libc.BoolInt32(libc.Xmemchr(tls, zKey, int32('\\'), uint64(nKey)) == 0)
		} else {
			zKey = zPath
			i = uint32(0)
			for {
				if !(*(*uint8)(unsafe.Pointer(zPath + uintptr(i))) != 0 && int32(*(*uint8)(unsafe.Pointer(zPath + uintptr(i)))) != 46 && int32(*(*uint8)(unsafe.Pointer(zPath + uintptr(i)))) != 91) {
					break
				}
				goto _2
			_2:
				;
				i = i + 1
			}
			nKey = i
			if nKey == 0 {
				return uint32(JSON_LOOKUP_PATHERROR)
			}
		}
		if int32(x)&15 != 12 {
			return uint32(JSON_LOOKUP_NOTFOUND)
		}
		n = _jsonbPayloadSize(tls, unsafe.Pointer(pParse), iRoot, unsafe.Pointer(&sz))
		j = iRoot + n
		iEnd = j + sz
		for j < iEnd {
			x = uint8(int32(*(*Tu8)(unsafe.Pointer((*TJsonParse)(unsafe.Pointer(pParse)).FaBlob + uintptr(j)))) & 15)
			if int32(x) < 7 || int32(x) > 10 {
				return uint32(JSON_LOOKUP_ERROR)
			}
			n = _jsonbPayloadSizeSemiInline(tls, pParse, j, unsafe.Pointer(&sz))
			if n == 0 {
				return uint32(JSON_LOOKUP_ERROR)
			}
			k = j + n
			if k+sz >= iEnd {
				return uint32(JSON_LOOKUP_ERROR)
			}
			zLabel = (*TJsonParse)(unsafe.Pointer(pParse)).FaBlob + uintptr(k)
			rawLabel = libc.BoolInt32(int32(x) == 7 || int32(x) == 10)
			if _jsonLabelCompare(tls, zKey, nKey, rawKey, zLabel, sz, rawLabel) != 0 {
				v = k + sz
				if int32(*(*Tu8)(unsafe.Pointer((*TJsonParse)(unsafe.Pointer(pParse)).FaBlob + uintptr(v))))&15 > 12 {
					return uint32(JSON_LOOKUP_ERROR)
				}
				n = _jsonbPayloadSize(tls, unsafe.Pointer(pParse), v, unsafe.Pointer(&sz))
				if n == 0 || v+n+sz > iEnd {
					return uint32(JSON_LOOKUP_ERROR)
				}
				v4 = pParse + 44
				*(*Tu16)(unsafe.Pointer(v4)) = *(*Tu16)(unsafe.Pointer(v4)) + 1
				v3 = *(*Tu16)(unsafe.Pointer(v4))
				if int32(v3) >= 1000 {
					return uint32(JSON_LOOKUP_TOODEEP)
				}
				rc = _jsonLookupStep(tls, pParse, v, zPath+uintptr(i), j)
				(*TJsonParse)(unsafe.Pointer(pParse)).FiDepth = (*TJsonParse)(unsafe.Pointer(pParse)).FiDepth - 1
				if (*TJsonParse)(unsafe.Pointer(pParse)).Fdelta != 0 {
					_jsonAfterEditSizeAdjust(tls, pParse, iRoot)
				}
				return rc
			}
			j = k + sz
			if int32(*(*Tu8)(unsafe.Pointer((*TJsonParse)(unsafe.Pointer(pParse)).FaBlob + uintptr(j))))&15 > 12 {
				return uint32(JSON_LOOKUP_ERROR)
			}
			n = _jsonbPayloadSizeSemiInline(tls, pParse, j, unsafe.Pointer(&sz))
			if n == 0 {
				return uint32(JSON_LOOKUP_ERROR)
			}
			j = j + (n + sz)
		}
		if j > iEnd {
			return uint32(JSON_LOOKUP_ERROR)
		}
		if int32((*TJsonParse)(unsafe.Pointer(pParse)).FeEdit) >= 3 {
			if int32((*TJsonParse)(unsafe.Pointer(pParse)).FeEdit) == 5 && Xsqlite3_strglob(tls, __ccgo_ts+26790, zPath+uintptr(i)) != 0 {
				return uint32(JSON_LOOKUP_NOTARRAY)
			}
			*(*[72]byte)(unsafe.Pointer(bp + 72)) = [72]byte{}
			(*(*TJsonParse)(unsafe.Pointer(bp + 72))).Fdb = (*TJsonParse)(unsafe.Pointer(pParse)).Fdb
			if rawKey != 0 {
				v5 = int32(JSONB_TEXTRAW)
			} else {
				v5 = int32(JSONB_TEXT5)
			}
			_jsonBlobAppendNode(tls, bp+72, uint8(v5), uint64(nKey), uintptr(0))
			v4 = pParse + 47
			*(*Tu8)(unsafe.Pointer(v4)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v4))) | int32((*(*TJsonParse)(unsafe.Pointer(bp + 72))).Foom))
			rc = _jsonCreateEditSubstructure(tls, pParse, bp, zPath+uintptr(i))
			if !(rc >= uint32(4294967291)) && _jsonBlobMakeEditable(tls, pParse, (*(*TJsonParse)(unsafe.Pointer(bp + 72))).FnBlob+nKey+(*(*TJsonParse)(unsafe.Pointer(bp))).FnBlob) != 0 {
				nIns = (*(*TJsonParse)(unsafe.Pointer(bp + 72))).FnBlob + nKey + (*(*TJsonParse)(unsafe.Pointer(bp))).FnBlob
				_jsonBlobEdit(tls, pParse, j, uint32(0), uintptr(0), nIns)
				if !((*TJsonParse)(unsafe.Pointer(pParse)).Foom != 0) {
					libc.Xmemcpy(tls, (*TJsonParse)(unsafe.Pointer(pParse)).FaBlob+uintptr(j), (*(*TJsonParse)(unsafe.Pointer(bp + 72))).FaBlob, uint64((*(*TJsonParse)(unsafe.Pointer(bp + 72))).FnBlob))
					k = j + (*(*TJsonParse)(unsafe.Pointer(bp + 72))).FnBlob
					libc.Xmemcpy(tls, (*TJsonParse)(unsafe.Pointer(pParse)).FaBlob+uintptr(k), zKey, uint64(nKey))
					k = k + nKey
					libc.Xmemcpy(tls, (*TJsonParse)(unsafe.Pointer(pParse)).FaBlob+uintptr(k), (*(*TJsonParse)(unsafe.Pointer(bp))).FaBlob, uint64((*(*TJsonParse)(unsafe.Pointer(bp))).FnBlob))
					if (*TJsonParse)(unsafe.Pointer(pParse)).Fdelta != 0 {
						_jsonAfterEditSizeAdjust(tls, pParse, iRoot)
					}
				}
			}
			_jsonParseReset(tls, unsafe.Pointer(bp))
			_jsonParseReset(tls, unsafe.Pointer(bp+72))
			return rc
		}
	} else {
		if int32(*(*uint8)(unsafe.Pointer(zPath))) == 91 {
			kk = uint64(0)
			x = uint8(int32(*(*Tu8)(unsafe.Pointer((*TJsonParse)(unsafe.Pointer(pParse)).FaBlob + uintptr(iRoot)))) & 15)
			if int32(x) != 11 {
				return uint32(JSON_LOOKUP_NOTFOUND)
			}
			n = _jsonbPayloadSize(tls, unsafe.Pointer(pParse), iRoot, unsafe.Pointer(&sz))
			i = uint32(1)
			for int32(_sqlite3CtypeMap[*(*uint8)(unsafe.Pointer(zPath + uintptr(i)))])&4 != 0 {
				if kk < 4294967295 {
					kk = kk*10 + uint64(*(*uint8)(unsafe.Pointer(zPath + uintptr(i)))) - 48
				}
				i = i + 1
			}
			if i < 2 || int32(*(*uint8)(unsafe.Pointer(zPath + uintptr(i)))) != 93 {
				if int32(*(*uint8)(unsafe.Pointer(zPath + 1))) == 35 {
					kk = uint64(_jsonbArrayCount(tls, pParse, iRoot))
					i = uint32(2)
					if int32(*(*uint8)(unsafe.Pointer(zPath + 2))) == 45 && int32(_sqlite3CtypeMap[*(*uint8)(unsafe.Pointer(zPath + 3))])&4 != 0 {
						nn = uint64(0)
						i = uint32(3)
						for cond := true; cond; cond = int32(_sqlite3CtypeMap[*(*uint8)(unsafe.Pointer(zPath + uintptr(i)))])&4 != 0 {
							if nn < 4294967295 {
								nn = nn*10 + uint64(*(*uint8)(unsafe.Pointer(zPath + uintptr(i)))) - 48
							}
							i = i + 1
						}
						if nn > kk {
							return uint32(JSON_LOOKUP_NOTFOUND)
						}
						kk = kk - nn
					}
					if int32(*(*uint8)(unsafe.Pointer(zPath + uintptr(i)))) != 93 {
						return uint32(JSON_LOOKUP_PATHERROR)
					}
				} else {
					return uint32(JSON_LOOKUP_PATHERROR)
				}
			}
			j = iRoot + n
			iEnd = j + sz
			for j < iEnd {
				if kk == 0 {
					v4 = pParse + 44
					*(*Tu16)(unsafe.Pointer(v4)) = *(*Tu16)(unsafe.Pointer(v4)) + 1
					v3 = *(*Tu16)(unsafe.Pointer(v4))
					if int32(v3) >= 1000 {
						return uint32(JSON_LOOKUP_TOODEEP)
					}
					rc = _jsonLookupStep(tls, pParse, j, zPath+uintptr(i+1), uint32(0))
					(*TJsonParse)(unsafe.Pointer(pParse)).FiDepth = (*TJsonParse)(unsafe.Pointer(pParse)).FiDepth - 1
					if (*TJsonParse)(unsafe.Pointer(pParse)).Fdelta != 0 {
						_jsonAfterEditSizeAdjust(tls, pParse, iRoot)
					}
					return rc
				}
				kk = kk - 1
				n = _jsonbPayloadSizeSemiInline(tls, pParse, j, unsafe.Pointer(&sz))
				if n == 0 {
					return uint32(JSON_LOOKUP_ERROR)
				}
				j = j + (n + sz)
			}
			if j > iEnd {
				return uint32(JSON_LOOKUP_ERROR)
			}
			if kk > 0 {
				return uint32(JSON_LOOKUP_NOTFOUND)
			}
			if int32((*TJsonParse)(unsafe.Pointer(pParse)).FeEdit) >= 3 {
				rc = _jsonCreateEditSubstructure(tls, pParse, bp+144, zPath+uintptr(i+1))
				if !(rc >= uint32(4294967291)) && _jsonBlobMakeEditable(tls, pParse, (*(*TJsonParse)(unsafe.Pointer(bp + 144))).FnBlob) != 0 {
					_jsonBlobEdit(tls, pParse, j, uint32(0), (*(*TJsonParse)(unsafe.Pointer(bp + 144))).FaBlob, (*(*TJsonParse)(unsafe.Pointer(bp + 144))).FnBlob)
				}
				_jsonParseReset(tls, unsafe.Pointer(bp+144))
				if (*TJsonParse)(unsafe.Pointer(pParse)).Fdelta != 0 {
					_jsonAfterEditSizeAdjust(tls, pParse, iRoot)
				}
				return rc
			}
		} else {
			return uint32(JSON_LOOKUP_PATHERROR)
		}
	}
	return uint32(JSON_LOOKUP_NOTFOUND)
}

func _jsonObjectFunc(tls *libc.TLS, ctx uintptr, argc int32, argv uintptr) {
	bp := tls.Alloc(144)
	defer tls.Free(144)
	var i int32
	var n Tu32
	var z uintptr
	var _ TJsonString
	if argc&1 != 0 {
		Xsqlite3_result_error(tls, ctx, __ccgo_ts+26864, -int32(1))
		return
	}
	_jsonStringInit(tls, bp, ctx)
	_jsonAppendChar(tls, bp, uint8('{'))
	i = 0
	for {
		if !(i < argc) {
			break
		}
		if Xsqlite3_value_type(tls, *(*uintptr)(unsafe.Pointer(argv + uintptr(i)*8))) != 3 {
			Xsqlite3_result_error(tls, ctx, __ccgo_ts+26915, -int32(1))
			_jsonStringReset(tls, bp)
			return
		}
		_jsonAppendSeparator(tls, bp)
		z = Xsqlite3_value_text(tls, *(*uintptr)(unsafe.Pointer(argv + uintptr(i)*8)))
		n = uint32(Xsqlite3_value_bytes(tls, *(*uintptr)(unsafe.Pointer(argv + uintptr(i)*8))))
		_jsonAppendString(tls, bp, z, n)
		_jsonAppendChar(tls, bp, uint8(':'))
		_jsonAppendSqlValue(tls, bp, *(*uintptr)(unsafe.Pointer(argv + uintptr(i+1)*8)))
		goto _1
	_1:
		;
		i = i + 2
	}
	_jsonAppendChar(tls, bp, uint8('}'))
	_jsonReturnString(tls, bp, uintptr(0), uintptr(0))
	Xsqlite3_result_subtype(tls, ctx, uint32(JSON_SUBTYPE))
}

func _jsonParseFuncArg(tls *libc.TLS, ctx uintptr, pArg uintptr, flgs Tu32) (r uintptr) {
	var db, p, pFromCache, zNew, v2 uintptr
	var eType, isRCStr, rc int32
	var nBlob, v1 Tu32
	p = uintptr(0)
	pFromCache = uintptr(0)
	eType = Xsqlite3_value_type(tls, pArg)
	if eType == 5 {
		return uintptr(0)
	}
	if flgs&4 == 0 {
		pFromCache = _jsonCacheSearch(tls, ctx, pArg)
	}
	if pFromCache != 0 {
		(*TJsonParse)(unsafe.Pointer(pFromCache)).FnJPRef = (*TJsonParse)(unsafe.Pointer(pFromCache)).FnJPRef + 1
		if flgs&1 == 0 {
			return pFromCache
		}
	}
	db = Xsqlite3_context_db_handle(tls, ctx)
	goto rebuild_from_cache
rebuild_from_cache:
	;
	p = _sqlite3DbMallocZero(tls, db, uint64(72))
	if p == 0 {
		goto json_pfa_oom
	}
	*(*[72]byte)(unsafe.Pointer(p)) = [72]byte{}
	(*TJsonParse)(unsafe.Pointer(p)).Fdb = db
	(*TJsonParse)(unsafe.Pointer(p)).FnJPRef = uint32(1)
	if pFromCache != 0 {
		nBlob = (*TJsonParse)(unsafe.Pointer(pFromCache)).FnBlob
		(*TJsonParse)(unsafe.Pointer(p)).FaBlob = _sqlite3DbMallocRaw(tls, db, uint64(nBlob))
		if (*TJsonParse)(unsafe.Pointer(p)).FaBlob == 0 {
			goto json_pfa_oom
		}
		libc.Xmemcpy(tls, (*TJsonParse)(unsafe.Pointer(p)).FaBlob, (*TJsonParse)(unsafe.Pointer(pFromCache)).FaBlob, uint64(nBlob))
		v1 = nBlob
		(*TJsonParse)(unsafe.Pointer(p)).FnBlob = v1
		(*TJsonParse)(unsafe.Pointer(p)).FnBlobAlloc = v1
		(*TJsonParse)(unsafe.Pointer(p)).FhasNonstd = (*TJsonParse)(unsafe.Pointer(pFromCache)).FhasNonstd
		_jsonParseFree(tls, pFromCache)
		return p
	}
	if eType == 4 {
		if _jsonArgIsJsonb(tls, pArg, unsafe.Pointer(p)) != 0 {
			if flgs&1 != 0 && _jsonBlobMakeEditable(tls, p, uint32(0)) == 0 {
				goto json_pfa_oom
			}
			return p
		}
	}
	(*TJsonParse)(unsafe.Pointer(p)).FzJson = Xsqlite3_value_text(tls, pArg)
	(*TJsonParse)(unsafe.Pointer(p)).FnJson = Xsqlite3_value_bytes(tls, pArg)
	if (*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed != 0 {
		goto json_pfa_oom
	}
	if (*TJsonParse)(unsafe.Pointer(p)).FnJson == 0 {
		goto json_pfa_malformed
	}
	if flgs&2 != 0 {
		v2 = uintptr(0)
	} else {
		v2 = ctx
	}
	if _jsonConvertTextToBlob(tls, p, v2) != 0 {
		if flgs&2 != 0 {
			(*TJsonParse)(unsafe.Pointer(p)).FnErr = uint8(1)
			return p
		} else {
			_jsonParseFree(tls, p)
			return uintptr(0)
		}
	} else {
		isRCStr = _sqlite3ValueIsOfClass(tls, pArg, __ccgo_fp(callback_sqlite3RCStrUnref()))
		if !(isRCStr != 0) {
			zNew = _sqlite3RCStrNew(tls, uint64((*TJsonParse)(unsafe.Pointer(p)).FnJson))
			if zNew == 0 {
				goto json_pfa_oom
			}
			libc.Xmemcpy(tls, zNew, (*TJsonParse)(unsafe.Pointer(p)).FzJson, uint64((*TJsonParse)(unsafe.Pointer(p)).FnJson))
			(*TJsonParse)(unsafe.Pointer(p)).FzJson = zNew
			*(*uint8)(unsafe.Pointer((*TJsonParse)(unsafe.Pointer(p)).FzJson + uintptr((*TJsonParse)(unsafe.Pointer(p)).FnJson))) = uint8(0)
		} else {
			_sqlite3RCStrRef(tls, (*TJsonParse)(unsafe.Pointer(p)).FzJson)
		}
		(*TJsonParse)(unsafe.Pointer(p)).FbJsonIsRCStr = uint8(1)
		rc = _jsonCacheInsert(tls, ctx, p)
		if rc == 7 {
			goto json_pfa_oom
		}
		if flgs&1 != 0 {
			pFromCache = p
			p = uintptr(0)
			goto rebuild_from_cache
		}
	}
	return p
	goto json_pfa_malformed
json_pfa_malformed:
	;
	if flgs&2 != 0 {
		(*TJsonParse)(unsafe.Pointer(p)).FnErr = uint8(1)
		return p
	} else {
		_jsonParseFree(tls, p)
		Xsqlite3_result_error(tls, ctx, __ccgo_ts+26645, -int32(1))
		return uintptr(0)
	}
	goto json_pfa_oom
json_pfa_oom:
	;
	_jsonParseFree(tls, pFromCache)
	_jsonParseFree(tls, p)
	Xsqlite3_result_error_nomem(tls, ctx)
	return uintptr(0)
}

func _jsonReturnFromBlob(tls *libc.TLS, pParse uintptr, i Tu32, pCtx uintptr, eMode int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var bNeg, rc int32
	var c, x uint8
	var db, z, z1, z2, zOut uintptr
	var iIn, iOut, n, nOut, sz, szEscape, v, v19, v20 Tu32
	var r, r1, v16 float64
	var v17 int64
	var _ Tsqlite3_int64
	db = Xsqlite3_context_db_handle(tls, pCtx)
	n = _jsonbPayloadSize(tls, unsafe.Pointer(pParse), i, unsafe.Pointer(&sz))
	if n == 0 {
		Xsqlite3_result_error(tls, pCtx, __ccgo_ts+26645, -int32(1))
		return
	}
	switch int32(*(*Tu8)(unsafe.Pointer((*TJsonParse)(unsafe.Pointer(pParse)).FaBlob + uintptr(i)))) & int32(15) {
	case JSONB_NULL:
		goto _1
	case int32(JSONB_TRUE):
		goto _2
	case int32(JSONB_FALSE):
		goto _3
	case int32(JSONB_INT):
		goto _4
	case int32(JSONB_INT5):
		goto _5
	case int32(JSONB_FLOAT):
		goto _6
	case int32(JSONB_FLOAT5):
		goto _7
	case int32(JSONB_TEXT):
		goto _8
	case int32(JSONB_TEXTRAW):
		goto _9
	case int32(JSONB_TEXTJ):
		goto _10
	case int32(JSONB_TEXT5):
		goto _11
	case int32(JSONB_OBJECT):
		goto _12
	case int32(JSONB_ARRAY):
		goto _13
	default:
		goto _14
	}
	goto _15
_1:
	;
	if sz != 0 {
		goto returnfromblob_malformed
	}
	Xsqlite3_result_null(tls, pCtx)
	goto _15
_2:
	;
	if sz != 0 {
		goto returnfromblob_malformed
	}
	Xsqlite3_result_int(tls, pCtx, int32(1))
	goto _15
_3:
	;
	if sz != 0 {
		goto returnfromblob_malformed
	}
	Xsqlite3_result_int(tls, pCtx, 0)
	goto _15
_5:
	;
_4:
	;
	*(*Tsqlite3_int64)(unsafe.Pointer(bp)) = 0
	bNeg = 0
	if sz == 0 {
		goto returnfromblob_malformed
	}
	x = *(*Tu8)(unsafe.Pointer((*TJsonParse)(unsafe.Pointer(pParse)).FaBlob + uintptr(i+n)))
	if int32(x) == 45 {
		if sz < 2 {
			goto returnfromblob_malformed
		}
		n = n + 1
		sz = sz - 1
		bNeg = int32(1)
	}
	z = _sqlite3DbStrNDup(tls, db, (*TJsonParse)(unsafe.Pointer(pParse)).FaBlob+uintptr(i+n), uint64(int32(sz)))
	if z == 0 {
		goto returnfromblob_oom
	}
	rc = _sqlite3DecOrHexToI64(tls, z, bp)
	_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), z)
	if rc == 0 {
		if *(*Tsqlite3_int64)(unsafe.Pointer(bp)) < 0 {
			r = float64(*(*Tsqlite3_uint64)(unsafe.Pointer(bp)))
			if bNeg != 0 {
				v16 = -r
			} else {
				v16 = r
			}
			Xsqlite3_result_double(tls, pCtx, v16)
		} else {
			if bNeg != 0 {
				v17 = -*(*Tsqlite3_int64)(unsafe.Pointer(bp))
			} else {
				v17 = *(*Tsqlite3_int64)(unsafe.Pointer(bp))
			}
			Xsqlite3_result_int64(tls, pCtx, v17)
		}
	} else {
		if rc == 3 && bNeg != 0 {
			Xsqlite3_result_int64(tls, pCtx, int64(-9223372036854775808))
		} else {
			if rc == 1 {
				goto returnfromblob_malformed
			} else {
				if bNeg != 0 {
					n = n - 1
					sz = sz + 1
				}
				goto to_double
			}
		}
	}
	goto _15
_7:
	;
_6:
	;
	if sz == 0 {
		goto returnfromblob_malformed
	}
	goto to_double
to_double:
	;
	z1 = _sqlite3DbStrNDup(tls, db, (*TJsonParse)(unsafe.Pointer(pParse)).FaBlob+uintptr(i+n), uint64(int32(sz)))
	if z1 == 0 {
		goto returnfromblob_oom
	}
	rc = _sqlite3AtoF(tls, z1, unsafe.Pointer(&r1))
	_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), z1)
	if rc <= 0 {
		goto returnfromblob_malformed
	}
	Xsqlite3_result_double(tls, pCtx, r1)
	goto _15
_9:
	;
_8:
	;
	Xsqlite3_result_text(tls, pCtx, (*TJsonParse)(unsafe.Pointer(pParse)).FaBlob+uintptr(i+n), int32(sz), uintptr(18446744073709551615))
	goto _15
_11:
	;
_10:
	;
	nOut = sz
	z2 = (*TJsonParse)(unsafe.Pointer(pParse)).FaBlob + uintptr(i+n)
	zOut = _sqlite3DbMallocRaw(tls, db, uint64(nOut)+1)
	if zOut == 0 {
		goto returnfromblob_oom
	}
	v19 = uint32(0)
	iOut = v19
	iIn = v19
	for {
		if !(iIn < sz) {
			break
		}
		c = *(*uint8)(unsafe.Pointer(z2 + uintptr(iIn)))
		if int32(c) == 92 {
			szEscape = _jsonUnescapeOneChar(tls, z2+uintptr(iIn), sz-iIn, unsafe.Pointer(&v))
			if v <= 127 {
				v20 = iOut
				iOut = iOut + 1
				*(*uint8)(unsafe.Pointer(zOut + uintptr(v20))) = uint8(v)
			} else {
				if v <= 2047 {
					v19 = iOut
					iOut = iOut + 1
					*(*uint8)(unsafe.Pointer(zOut + uintptr(v19))) = uint8(uint32(192) | v>>int32(6))
					v19 = iOut
					iOut = iOut + 1
					*(*uint8)(unsafe.Pointer(zOut + uintptr(v19))) = uint8(uint32(0x80) | v&63)
				} else {
					if v < 65536 {
						v19 = iOut
						iOut = iOut + 1
						*(*uint8)(unsafe.Pointer(zOut + uintptr(v19))) = uint8(uint32(0xe0) | v>>int32(12))
						v19 = iOut
						iOut = iOut + 1
						*(*uint8)(unsafe.Pointer(zOut + uintptr(v19))) = uint8(uint32(0x80) | v>>int32(6)&63)
						v19 = iOut
						iOut = iOut + 1
						*(*uint8)(unsafe.Pointer(zOut + uintptr(v19))) = uint8(uint32(0x80) | v&63)
					} else {
						if v == 629145 {
						} else {
							v19 = iOut
							iOut = iOut + 1
							*(*uint8)(unsafe.Pointer(zOut + uintptr(v19))) = uint8(uint32(0xf0) | v>>int32(18))
							v19 = iOut
							iOut = iOut + 1
							*(*uint8)(unsafe.Pointer(zOut + uintptr(v19))) = uint8(uint32(0x80) | v>>int32(12)&63)
							v19 = iOut
							iOut = iOut + 1
							*(*uint8)(unsafe.Pointer(zOut + uintptr(v19))) = uint8(uint32(0x80) | v>>int32(6)&63)
							v19 = iOut
							iOut = iOut + 1
							*(*uint8)(unsafe.Pointer(zOut + uintptr(v19))) = uint8(uint32(0x80) | v&63)
						}
					}
				}
			}
			iIn = iIn + (szEscape - 1)
		} else {
			v19 = iOut
			iOut = iOut + 1
			*(*uint8)(unsafe.Pointer(zOut + uintptr(v19))) = c
		}
		goto _18
	_18:
		;
		iIn = iIn + 1
	}
	*(*uint8)(unsafe.Pointer(zOut + uintptr(iOut))) = uint8(0)
	Xsqlite3_result_text(tls, pCtx, zOut, int32(iOut), __ccgo_fp(callback_sqlite3RowSetClear()))
	goto _15
_13:
	;
_12:
	;
	if eMode == 0 {
		if int32(int64(Xsqlite3_user_data(tls, pCtx)))&16 != 0 {
			eMode = int32(2)
		} else {
			eMode = int32(1)
		}
	}
	if eMode == 2 {
		Xsqlite3_result_blob(tls, pCtx, (*TJsonParse)(unsafe.Pointer(pParse)).FaBlob+uintptr(i), int32(sz+n), uintptr(18446744073709551615))
	} else {
		_jsonReturnTextJsonFromBlob(tls, pCtx, (*TJsonParse)(unsafe.Pointer(pParse)).FaBlob+uintptr(i), sz+n)
	}
	goto _15
_14:
	;
	goto returnfromblob_malformed
_15:
	;
	return
	goto returnfromblob_oom
returnfromblob_oom:
	;
	Xsqlite3_result_error_nomem(tls, pCtx)
	return
	goto returnfromblob_malformed
returnfromblob_malformed:
	;
	Xsqlite3_result_error(tls, pCtx, __ccgo_ts+26645, -int32(1))
	return
}

func _jsonTranslateBlobToPrettyText(tls *libc.TLS, pPretty unsafe.Pointer, i Tu32) (r Tu32) {
	tls.Alloc(16)
	defer tls.Free(16)
	var iEnd, j, n, sz Tu32
	var pOut, pParse, v1 uintptr
	pParse = *(*uintptr)(pPretty)
	pOut = *(*uintptr)(unsafe.Add(pPretty, 8))
	n = _jsonbPayloadSize(tls, unsafe.Pointer(pParse), i, unsafe.Pointer(&sz))
	if n == 0 {
		v1 = pOut + 33
		*(*Tu8)(unsafe.Pointer(v1)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v1))) | int32(2))
		return (*TJsonParse)(unsafe.Pointer(pParse)).FnBlob + 1
	}
	switch int32(*(*Tu8)(unsafe.Pointer((*TJsonParse)(unsafe.Pointer(pParse)).FaBlob + uintptr(i)))) & int32(15) {
	case int32(JSONB_ARRAY):
		j = i + n
		iEnd = j + sz
		_jsonAppendChar(tls, pOut, uint8('['))
		if j < iEnd {
			_jsonAppendChar(tls, pOut, uint8('\n'))
			*(*Tu32)(unsafe.Add(pPretty, 28)) = *(*Tu32)(unsafe.Add(pPretty, 28)) + 1
			if *(*Tu32)(unsafe.Add(pPretty, 28)) >= 1000 {
				_jsonStringTooDeep(tls, pOut)
			}
			for int32((*TJsonString)(unsafe.Pointer(pOut)).FeErr) == 0 {
				_jsonPrettyIndent(tls, pPretty)
				j = _jsonTranslateBlobToPrettyText(tls, pPretty, j)
				if j >= iEnd {
					if j > iEnd {
						v1 = pOut + 33
						*(*Tu8)(unsafe.Pointer(v1)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v1))) | int32(2))
					}
					break
				}
				_jsonAppendRawNZ(tls, pOut, __ccgo_ts+26784, uint32(2))
			}
			_jsonAppendChar(tls, pOut, uint8('\n'))
			*(*Tu32)(unsafe.Add(pPretty, 28)) = *(*Tu32)(unsafe.Add(pPretty, 28)) - 1
			_jsonPrettyIndent(tls, pPretty)
		}
		_jsonAppendChar(tls, pOut, uint8(']'))
		i = iEnd
	case int32(JSONB_OBJECT):
		j = i + n
		iEnd = j + sz
		_jsonAppendChar(tls, pOut, uint8('{'))
		if j < iEnd {
			_jsonAppendChar(tls, pOut, uint8('\n'))
			*(*Tu32)(unsafe.Add(pPretty, 28)) = *(*Tu32)(unsafe.Add(pPretty, 28)) + 1
			if *(*Tu32)(unsafe.Add(pPretty, 28)) >= 1000 {
				_jsonStringTooDeep(tls, pOut)
			}
			(*TJsonParse)(unsafe.Pointer(pParse)).FiDepth = uint16(*(*Tu32)(unsafe.Add(pPretty, 28)))
			for int32((*TJsonString)(unsafe.Pointer(pOut)).FeErr) == 0 {
				_jsonPrettyIndent(tls, pPretty)
				j = _jsonTranslateBlobToText(tls, pParse, j, pOut)
				if j > iEnd {
					v1 = pOut + 33
					*(*Tu8)(unsafe.Pointer(v1)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v1))) | int32(2))
					break
				}
				_jsonAppendRawNZ(tls, pOut, __ccgo_ts+26787, uint32(2))
				j = _jsonTranslateBlobToPrettyText(tls, pPretty, j)
				if j >= iEnd {
					break
				}
				_jsonAppendRawNZ(tls, pOut, __ccgo_ts+26784, uint32(2))
			}
			_jsonAppendChar(tls, pOut, uint8('\n'))
			*(*Tu32)(unsafe.Add(pPretty, 28)) = *(*Tu32)(unsafe.Add(pPretty, 28)) - 1
			_jsonPrettyIndent(tls, pPretty)
		}
		_jsonAppendChar(tls, pOut, uint8('}'))
		i = iEnd
	default:
		i = _jsonTranslateBlobToText(tls, pParse, i, pOut)
		break
	}
	return i
}

func _jsonTranslateBlobToText(tls *libc.TLS, pParse uintptr, i Tu32, pOut uintptr) (r Tu32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var bOverflow, x, v30, v31 int32
	var iEnd, j, k, k1, k2, n, sz, sz2 Tu32
	var u Tsqlite3_uint64
	var zIn, zIn1, zIn2, v1 uintptr
	var v25 Tu16
	n = _jsonbPayloadSizeInline(tls, pParse, i, unsafe.Pointer(&sz))
	if n == 0 {
		v1 = pOut + 33
		*(*Tu8)(unsafe.Pointer(v1)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v1))) | int32(2))
		return (*TJsonParse)(unsafe.Pointer(pParse)).FnBlob + 1
	}
	switch int32(*(*Tu8)(unsafe.Pointer((*TJsonParse)(unsafe.Pointer(pParse)).FaBlob + uintptr(i)))) & int32(15) {
	case JSONB_NULL:
		goto _2
	case int32(JSONB_TRUE):
		goto _3
	case int32(JSONB_FALSE):
		goto _4
	case int32(JSONB_FLOAT):
		goto _5
	case int32(JSONB_INT):
		goto _6
	case int32(JSONB_INT5):
		goto _7
	case int32(JSONB_FLOAT5):
		goto _8
	case int32(JSONB_TEXTJ):
		goto _9
	case int32(JSONB_TEXT):
		goto _10
	case int32(JSONB_TEXT5):
		goto _11
	case int32(JSONB_TEXTRAW):
		goto _12
	case int32(JSONB_ARRAY):
		goto _13
	case int32(JSONB_OBJECT):
		goto _14
	default:
		goto _15
	}
	goto _16
_2:
	;
	_jsonAppendRawNZ(tls, pOut, __ccgo_ts+1718, uint32(4))
	return i + 1
_3:
	;
	_jsonAppendRawNZ(tls, pOut, __ccgo_ts+8252, uint32(4))
	return i + 1
_4:
	;
	_jsonAppendRawNZ(tls, pOut, __ccgo_ts+8257, uint32(5))
	return i + 1
_6:
	;
_5:
	;
	if sz == 0 {
		goto malformed_jsonb
	}
	_jsonAppendRaw(tls, pOut, (*TJsonParse)(unsafe.Pointer(pParse)).FaBlob+uintptr(i+n), sz)
	goto _16
_7:
	;
	k = uint32(2)
	u = uint64(0)
	zIn = (*TJsonParse)(unsafe.Pointer(pParse)).FaBlob + uintptr(i+n)
	bOverflow = 0
	if sz == 0 {
		goto malformed_jsonb
	}
	if int32(*(*uint8)(unsafe.Pointer(zIn))) == 45 {
		_jsonAppendChar(tls, pOut, uint8('-'))
		k = k + 1
	} else {
		if int32(*(*uint8)(unsafe.Pointer(zIn))) == 43 {
			k = k + 1
		}
	}
	for {
		if !(k < sz) {
			break
		}
		if !(int32(_sqlite3CtypeMap[*(*uint8)(unsafe.Pointer(zIn + uintptr(k)))])&int32(8) != 0) {
			v1 = pOut + 33
			*(*Tu8)(unsafe.Pointer(v1)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v1))) | int32(2))
			break
		} else {
			if u>>int32(60) != 0 {
				bOverflow = int32(1)
			} else {
				u = u*16 + uint64(_sqlite3HexToInt(tls, int32(*(*uint8)(unsafe.Pointer(zIn + uintptr(k))))))
			}
		}
		goto _17
	_17:
		;
		k = k + 1
	}
	if bOverflow != 0 {
		v1 = __ccgo_ts + 26664
	} else {
		v1 = __ccgo_ts + 13119
	}
	_jsonPrintf(tls, int32(100), pOut, v1, libc.VaList(bp+8, u))
	goto _16
_8:
	;
	k1 = uint32(0)
	zIn1 = (*TJsonParse)(unsafe.Pointer(pParse)).FaBlob + uintptr(i+n)
	if sz == 0 {
		goto malformed_jsonb
	}
	if int32(*(*uint8)(unsafe.Pointer(zIn1))) == 45 {
		_jsonAppendChar(tls, pOut, uint8('-'))
		if sz <= 1 {
			goto malformed_jsonb
		}
		k1 = uint32(1)
	}
	if int32(*(*uint8)(unsafe.Pointer(zIn1 + uintptr(k1)))) == 46 {
		_jsonAppendChar(tls, pOut, uint8('0'))
	}
	for {
		if !(k1 < sz) {
			break
		}
		_jsonAppendChar(tls, pOut, *(*uint8)(unsafe.Pointer(zIn1 + uintptr(k1))))
		if int32(*(*uint8)(unsafe.Pointer(zIn1 + uintptr(k1)))) == 46 && (k1+1 == sz || !(int32(_sqlite3CtypeMap[*(*uint8)(unsafe.Pointer(zIn1 + uintptr(k1+1)))])&int32(4) != 0)) {
			_jsonAppendChar(tls, pOut, uint8('0'))
		}
		goto _20
	_20:
		;
		k1 = k1 + 1
	}
	goto _16
_10:
	;
_9:
	;
	if (*TJsonString)(unsafe.Pointer(pOut)).FnUsed+uint64(sz)+2 <= (*TJsonString)(unsafe.Pointer(pOut)).FnAlloc || _jsonStringGrow(tls, pOut, sz+2) == 0 {
		*(*uint8)(unsafe.Pointer((*TJsonString)(unsafe.Pointer(pOut)).FzBuf + uintptr((*TJsonString)(unsafe.Pointer(pOut)).FnUsed))) = uint8('"')
		libc.Xmemcpy(tls, (*TJsonString)(unsafe.Pointer(pOut)).FzBuf+uintptr((*TJsonString)(unsafe.Pointer(pOut)).FnUsed)+1, (*TJsonParse)(unsafe.Pointer(pParse)).FaBlob+uintptr(i+n), uint64(sz))
		*(*uint8)(unsafe.Pointer((*TJsonString)(unsafe.Pointer(pOut)).FzBuf + uintptr((*TJsonString)(unsafe.Pointer(pOut)).FnUsed+uint64(sz)+1))) = uint8('"')
		*(*Tu64)(unsafe.Pointer(pOut + 24)) += uint64(sz + 2)
	}
	goto _16
_11:
	;
	sz2 = sz
	zIn2 = (*TJsonParse)(unsafe.Pointer(pParse)).FaBlob + uintptr(i+n)
	_jsonAppendChar(tls, pOut, uint8('"'))
	for sz2 > 0 {
		k2 = uint32(0)
		for {
			if !(k2 < sz2 && (_jsonIsOk[*(*uint8)(unsafe.Pointer(zIn2 + uintptr(k2)))] != 0 || int32(*(*uint8)(unsafe.Pointer(zIn2 + uintptr(k2)))) == 39)) {
				break
			}
			goto _21
		_21:
			;
			k2 = k2 + 1
		}
		if k2 > 0 {
			_jsonAppendRawNZ(tls, pOut, zIn2, k2)
			if k2 >= sz2 {
				break
			}
			zIn2 = zIn2 + uintptr(k2)
			sz2 = sz2 - k2
		}
		if int32(*(*uint8)(unsafe.Pointer(zIn2))) == 34 {
			_jsonAppendRawNZ(tls, pOut, __ccgo_ts+26762, uint32(2))
			zIn2 = zIn2 + 1
			sz2 = sz2 - 1
			continue
		}
		if int32(*(*uint8)(unsafe.Pointer(zIn2))) <= 31 {
			if (*TJsonString)(unsafe.Pointer(pOut)).FnUsed+7 > (*TJsonString)(unsafe.Pointer(pOut)).FnAlloc && _jsonStringGrow(tls, pOut, uint32(7)) != 0 {
				break
			}
			_jsonAppendControlChar(tls, pOut, *(*uint8)(unsafe.Pointer(zIn2)))
			zIn2 = zIn2 + 1
			sz2 = sz2 - 1
			continue
		}
		if sz2 < 2 {
			v1 = pOut + 33
			*(*Tu8)(unsafe.Pointer(v1)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v1))) | int32(2))
			break
		}
		switch int32(*(*uint8)(unsafe.Pointer(zIn2 + 1))) {
		case int32('\''):
			_jsonAppendChar(tls, pOut, uint8('\''))
		case int32('v'):
			_jsonAppendRawNZ(tls, pOut, __ccgo_ts+26765, uint32(6))
		case int32('x'):
			if sz2 < 4 {
				v1 = pOut + 33
				*(*Tu8)(unsafe.Pointer(v1)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v1))) | int32(2))
				sz2 = uint32(2)
				break
			}
			_jsonAppendRawNZ(tls, pOut, __ccgo_ts+26772, uint32(4))
			_jsonAppendRawNZ(tls, pOut, zIn2+2, uint32(2))
			zIn2 = zIn2 + 2
			sz2 = sz2 - 2
		case int32('0'):
			_jsonAppendRawNZ(tls, pOut, __ccgo_ts+26777, uint32(6))
		case int32('\r'):
			if sz2 > 2 && int32(*(*uint8)(unsafe.Pointer(zIn2 + 2))) == 10 {
				zIn2 = zIn2 + 1
				sz2 = sz2 - 1
			}
		case int32('\n'):
		case int32(0xe2):
			if sz2 < 4 || int32(0x80) != int32(*(*uint8)(unsafe.Pointer(zIn2 + 2))) || int32(0xa8) != int32(*(*uint8)(unsafe.Pointer(zIn2 + 3))) && int32(0xa9) != int32(*(*uint8)(unsafe.Pointer(zIn2 + 3))) {
				v1 = pOut + 33
				*(*Tu8)(unsafe.Pointer(v1)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v1))) | int32(2))
				sz2 = uint32(2)
				break
			}
			zIn2 = zIn2 + 2
			sz2 = sz2 - 2
		default:
			_jsonAppendRawNZ(tls, pOut, zIn2, uint32(2))
			break
		}
		zIn2 = zIn2 + 2
		sz2 = sz2 - 2
	}
	_jsonAppendChar(tls, pOut, uint8('"'))
	goto _16
_12:
	;
	_jsonAppendString(tls, pOut, (*TJsonParse)(unsafe.Pointer(pParse)).FaBlob+uintptr(i+n), sz)
	goto _16
_13:
	;
	_jsonAppendChar(tls, pOut, uint8('['))
	j = i + n
	iEnd = j + sz
	v1 = pParse + 44
	*(*Tu16)(unsafe.Pointer(v1)) = *(*Tu16)(unsafe.Pointer(v1)) + 1
	v25 = *(*Tu16)(unsafe.Pointer(v1))
	if int32(v25) > 1000 {
		_jsonStringTooDeep(tls, pOut)
	}
	for j < iEnd && int32((*TJsonString)(unsafe.Pointer(pOut)).FeErr) == 0 {
		j = _jsonTranslateBlobToText(tls, pParse, j, pOut)
		_jsonAppendChar(tls, pOut, uint8(','))
	}
	(*TJsonParse)(unsafe.Pointer(pParse)).FiDepth = (*TJsonParse)(unsafe.Pointer(pParse)).FiDepth - 1
	if j > iEnd {
		v1 = pOut + 33
		*(*Tu8)(unsafe.Pointer(v1)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v1))) | int32(2))
	}
	if sz > 0 {
		_jsonStringTrimOneChar(tls, pOut)
	}
	_jsonAppendChar(tls, pOut, uint8(']'))
	goto _16
_14:
	;
	x = 0
	_jsonAppendChar(tls, pOut, uint8('{'))
	j = i + n
	iEnd = j + sz
	v1 = pParse + 44
	*(*Tu16)(unsafe.Pointer(v1)) = *(*Tu16)(unsafe.Pointer(v1)) + 1
	v25 = *(*Tu16)(unsafe.Pointer(v1))
	if int32(v25) > 1000 {
		_jsonStringTooDeep(tls, pOut)
	}
	for j < iEnd && int32((*TJsonString)(unsafe.Pointer(pOut)).FeErr) == 0 {
		j = _jsonTranslateBlobToText(tls, pParse, j, pOut)
		v31 = x
		x = x + 1
		if v31&1 != 0 {
			v30 = int32(',')
		} else {
			v30 = int32(':')
		}
		_jsonAppendChar(tls, pOut, uint8(v30))
	}
	(*TJsonParse)(unsafe.Pointer(pParse)).FiDepth = (*TJsonParse)(unsafe.Pointer(pParse)).FiDepth - 1
	if x&1 != 0 || j > iEnd {
		v1 = pOut + 33
		*(*Tu8)(unsafe.Pointer(v1)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v1))) | int32(2))
	}
	if sz > 0 {
		_jsonStringTrimOneChar(tls, pOut)
	}
	_jsonAppendChar(tls, pOut, uint8('}'))
	goto _16
_15:
	;
	goto malformed_jsonb
malformed_jsonb:
	;
	v1 = pOut + 33
	*(*Tu8)(unsafe.Pointer(v1)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v1))) | int32(2))
	goto _16
_16:
	;
	return i + n + sz
}

func _jsonTranslateTextToBlob(tls *libc.TLS, pParse uintptr, i Tu32) (r int32) {
	tls.Alloc(16)
	defer tls.Free(16)
	var c, cDelim uint8
	var iBlob, iStart, iThis, j, k1, v46 Tu32
	var k, nn, op, x, v48 int32
	var opcode, seenE, t Tu8
	var z, v41 uintptr
	var v40 Tu16
	z = (*TJsonParse)(unsafe.Pointer(pParse)).FzJson
	goto json_parse_restart
json_parse_restart:
	;
	switch int32(*(*uint8)(unsafe.Pointer(z + uintptr(i)))) {
	case int32('{'):
		goto _1
	case int32('['):
		goto _2
	case int32('"'):
		goto _3
	case int32('\''):
		goto _4
	case int32('t'):
		goto _5
	case int32('f'):
		goto _6
	case int32('.'):
		goto _7
	case int32('9'):
		goto _8
	case int32('8'):
		goto _9
	case int32('7'):
		goto _10
	case int32('6'):
		goto _11
	case int32('5'):
		goto _12
	case int32('4'):
		goto _13
	case int32('3'):
		goto _14
	case int32('2'):
		goto _15
	case int32('1'):
		goto _16
	case int32('0'):
		goto _17
	case int32('-'):
		goto _18
	case int32('+'):
		goto _19
	case int32('}'):
		goto _20
	case int32(']'):
		goto _21
	case int32(','):
		goto _22
	case int32(':'):
		goto _23
	case 0:
		goto _24
	case int32(0x20):
		goto _25
	case int32(0x0d):
		goto _26
	case int32(0x0a):
		goto _27
	case int32(0x09):
		goto _28
	case int32(0xef):
		goto _29
	case int32(0xe3):
		goto _30
	case int32(0xe2):
		goto _31
	case int32(0xe1):
		goto _32
	case int32(0xc2):
		goto _33
	case int32('/'):
		goto _34
	case int32(0x0c):
		goto _35
	case int32(0x0b):
		goto _36
	case int32('n'):
		goto _37
	default:
		goto _38
	}
	goto _39
_1:
	;
	iThis = (*TJsonParse)(unsafe.Pointer(pParse)).FnBlob
	_jsonBlobAppendNode(tls, pParse, uint8(JSONB_OBJECT), uint64(uint32((*TJsonParse)(unsafe.Pointer(pParse)).FnJson)-i), uintptr(0))
	v41 = pParse + 44
	*(*Tu16)(unsafe.Pointer(v41)) = *(*Tu16)(unsafe.Pointer(v41)) + 1
	v40 = *(*Tu16)(unsafe.Pointer(v41))
	if int32(v40) > 1000 {
		(*TJsonParse)(unsafe.Pointer(pParse)).FiErr = i
		return -int32(1)
	}
	iStart = (*TJsonParse)(unsafe.Pointer(pParse)).FnBlob
	j = i + 1
	for {
		iBlob = (*TJsonParse)(unsafe.Pointer(pParse)).FnBlob
		x = _jsonTranslateTextToBlob(tls, pParse, j)
		if x <= 0 {
			if x == -int32(2) {
				j = (*TJsonParse)(unsafe.Pointer(pParse)).FiErr
				if (*TJsonParse)(unsafe.Pointer(pParse)).FnBlob != iStart {
					(*TJsonParse)(unsafe.Pointer(pParse)).FhasNonstd = uint8(1)
				}
				break
			}
			j = j + uint32(_json5Whitespace(tls, z+uintptr(j)))
			op = int32(JSONB_TEXT)
			if int32(_sqlite3CtypeMap[*(*uint8)(unsafe.Pointer(z + uintptr(j)))])&66 != 0 || int32(*(*uint8)(unsafe.Pointer(z + uintptr(j)))) == 92 && _jsonIs4HexB(tls, z+uintptr(j+1), unsafe.Pointer(&op)) != 0 {
				k = int32(j + 1)
				for int32(_sqlite3CtypeMap[*(*uint8)(unsafe.Pointer(z + uintptr(k)))])&70 != 0 && _json5Whitespace(tls, z+uintptr(k)) == 0 || int32(*(*uint8)(unsafe.Pointer(z + uintptr(k)))) == 92 && _jsonIs4HexB(tls, z+uintptr(k+1), unsafe.Pointer(&op)) != 0 {
					k = k + 1
				}
				_jsonBlobAppendNode(tls, pParse, uint8(op), uint64(uint32(k)-j), z+uintptr(j))
				(*TJsonParse)(unsafe.Pointer(pParse)).FhasNonstd = uint8(1)
				x = k
			} else {
				if x != -int32(1) {
					(*TJsonParse)(unsafe.Pointer(pParse)).FiErr = j
				}
				return -int32(1)
			}
		}
		if (*TJsonParse)(unsafe.Pointer(pParse)).Foom != 0 {
			return -int32(1)
		}
		t = uint8(int32(*(*Tu8)(unsafe.Pointer((*TJsonParse)(unsafe.Pointer(pParse)).FaBlob + uintptr(iBlob)))) & 15)
		if int32(t) < 7 || int32(t) > 10 {
			(*TJsonParse)(unsafe.Pointer(pParse)).FiErr = j
			return -int32(1)
		}
		j = uint32(x)
		if int32(*(*uint8)(unsafe.Pointer(z + uintptr(j)))) == 58 {
			j = j + 1
		} else {
			if _jsonIsSpace[*(*uint8)(unsafe.Pointer(z + uintptr(j)))] != 0 {
				for cond := true; cond; cond = _jsonIsSpace[*(*uint8)(unsafe.Pointer(z + uintptr(j)))] != 0 {
					j = j + 1
				}
				if int32(*(*uint8)(unsafe.Pointer(z + uintptr(j)))) == 58 {
					j = j + 1
					goto parse_object_value
				}
			}
			x = _jsonTranslateTextToBlob(tls, pParse, j)
			if x != -int32(5) {
				if x != -int32(1) {
					(*TJsonParse)(unsafe.Pointer(pParse)).FiErr = j
				}
				return -int32(1)
			}
			j = (*TJsonParse)(unsafe.Pointer(pParse)).FiErr + 1
		}
		goto parse_object_value
	parse_object_value:
		;
		x = _jsonTranslateTextToBlob(tls, pParse, j)
		if x <= 0 {
			if x != -int32(1) {
				(*TJsonParse)(unsafe.Pointer(pParse)).FiErr = j
			}
			return -int32(1)
		}
		j = uint32(x)
		if int32(*(*uint8)(unsafe.Pointer(z + uintptr(j)))) == 44 {
			goto _42
		} else {
			if int32(*(*uint8)(unsafe.Pointer(z + uintptr(j)))) == 125 {
				break
			} else {
				if _jsonIsSpace[*(*uint8)(unsafe.Pointer(z + uintptr(j)))] != 0 {
					j = j + (uint32(1) + uint32(libc.Xstrspn(tls, z+uintptr(j+1), uintptr(unsafe.Pointer(&_jsonSpaces)))))
					if int32(*(*uint8)(unsafe.Pointer(z + uintptr(j)))) == 44 {
						goto _42
					} else {
						if int32(*(*uint8)(unsafe.Pointer(z + uintptr(j)))) == 125 {
							break
						}
					}
				}
				x = _jsonTranslateTextToBlob(tls, pParse, j)
				if x == -int32(4) {
					j = (*TJsonParse)(unsafe.Pointer(pParse)).FiErr
					goto _42
				}
				if x == -int32(2) {
					j = (*TJsonParse)(unsafe.Pointer(pParse)).FiErr
					break
				}
			}
		}
		(*TJsonParse)(unsafe.Pointer(pParse)).FiErr = j
		return -int32(1)
		goto _42
	_42:
		;
		j = j + 1
	}
	_jsonBlobChangePayloadSize(tls, pParse, iThis, (*TJsonParse)(unsafe.Pointer(pParse)).FnBlob-iStart)
	(*TJsonParse)(unsafe.Pointer(pParse)).FiDepth = (*TJsonParse)(unsafe.Pointer(pParse)).FiDepth - 1
	return int32(j + 1)
_2:
	;
	iThis = (*TJsonParse)(unsafe.Pointer(pParse)).FnBlob
	_jsonBlobAppendNode(tls, pParse, uint8(JSONB_ARRAY), uint64(uint32((*TJsonParse)(unsafe.Pointer(pParse)).FnJson)-i), uintptr(0))
	iStart = (*TJsonParse)(unsafe.Pointer(pParse)).FnBlob
	if (*TJsonParse)(unsafe.Pointer(pParse)).Foom != 0 {
		return -int32(1)
	}
	v41 = pParse + 44
	*(*Tu16)(unsafe.Pointer(v41)) = *(*Tu16)(unsafe.Pointer(v41)) + 1
	v40 = *(*Tu16)(unsafe.Pointer(v41))
	if int32(v40) > 1000 {
		(*TJsonParse)(unsafe.Pointer(pParse)).FiErr = i
		return -int32(1)
	}
	j = i + 1
	for {
		x = _jsonTranslateTextToBlob(tls, pParse, j)
		if x <= 0 {
			if x == -int32(3) {
				j = (*TJsonParse)(unsafe.Pointer(pParse)).FiErr
				if (*TJsonParse)(unsafe.Pointer(pParse)).FnBlob != iStart {
					(*TJsonParse)(unsafe.Pointer(pParse)).FhasNonstd = uint8(1)
				}
				break
			}
			if x != -int32(1) {
				(*TJsonParse)(unsafe.Pointer(pParse)).FiErr = j
			}
			return -int32(1)
		}
		j = uint32(x)
		if int32(*(*uint8)(unsafe.Pointer(z + uintptr(j)))) == 44 {
			goto _45
		} else {
			if int32(*(*uint8)(unsafe.Pointer(z + uintptr(j)))) == 93 {
				break
			} else {
				if _jsonIsSpace[*(*uint8)(unsafe.Pointer(z + uintptr(j)))] != 0 {
					j = j + (uint32(1) + uint32(libc.Xstrspn(tls, z+uintptr(j+1), uintptr(unsafe.Pointer(&_jsonSpaces)))))
					if int32(*(*uint8)(unsafe.Pointer(z + uintptr(j)))) == 44 {
						goto _45
					} else {
						if int32(*(*uint8)(unsafe.Pointer(z + uintptr(j)))) == 93 {
							break
						}
					}
				}
				x = _jsonTranslateTextToBlob(tls, pParse, j)
				if x == -int32(4) {
					j = (*TJsonParse)(unsafe.Pointer(pParse)).FiErr
					goto _45
				}
				if x == -int32(3) {
					j = (*TJsonParse)(unsafe.Pointer(pParse)).FiErr
					break
				}
			}
		}
		(*TJsonParse)(unsafe.Pointer(pParse)).FiErr = j
		return -int32(1)
		goto _45
	_45:
		;
		j = j + 1
	}
	_jsonBlobChangePayloadSize(tls, pParse, iThis, (*TJsonParse)(unsafe.Pointer(pParse)).FnBlob-iStart)
	(*TJsonParse)(unsafe.Pointer(pParse)).FiDepth = (*TJsonParse)(unsafe.Pointer(pParse)).FiDepth - 1
	return int32(j + 1)
_4:
	;
	(*TJsonParse)(unsafe.Pointer(pParse)).FhasNonstd = uint8(1)
	opcode = uint8(JSONB_TEXT)
	goto parse_string
_3:
	;
	opcode = uint8(JSONB_TEXT)
	goto parse_string
parse_string:
	;
	cDelim = *(*uint8)(unsafe.Pointer(z + uintptr(i)))
	j = i + 1
	for int32(1) != 0 {
		if _jsonIsOk[*(*uint8)(unsafe.Pointer(z + uintptr(j)))] != 0 {
			if !(_jsonIsOk[*(*uint8)(unsafe.Pointer(z + uintptr(j+1)))] != 0) {
				j = j + 1
			} else {
				if !(_jsonIsOk[*(*uint8)(unsafe.Pointer(z + uintptr(j+2)))] != 0) {
					j = j + 2
				} else {
					j = j + 3
					continue
				}
			}
		}
		c = *(*uint8)(unsafe.Pointer(z + uintptr(j)))
		if int32(c) == int32(cDelim) {
			break
		} else {
			if int32(c) == 92 {
				j = j + 1
				v46 = j
				c = *(*uint8)(unsafe.Pointer(z + uintptr(v46)))
				if int32(c) == 34 || int32(c) == 92 || int32(c) == 47 || int32(c) == 98 || int32(c) == 102 || int32(c) == 110 || int32(c) == 114 || int32(c) == 116 || int32(c) == 117 && _jsonIs4Hex(tls, z+uintptr(j+1)) != 0 {
					if int32(opcode) == 7 {
						opcode = uint8(JSONB_TEXTJ)
					}
				} else {
					if int32(c) == 39 || int32(c) == 118 || int32(c) == 10 || int32(c) == 48 && !(int32(_sqlite3CtypeMap[*(*uint8)(unsafe.Pointer(z + uintptr(j+1)))])&int32(4) != 0) || int32(0xe2) == int32(c) && int32(0x80) == int32(*(*uint8)(unsafe.Pointer(z + uintptr(j+1)))) && (int32(0xa8) == int32(*(*uint8)(unsafe.Pointer(z + uintptr(j+2)))) || int32(0xa9) == int32(*(*uint8)(unsafe.Pointer(z + uintptr(j+2))))) || int32(c) == 120 && _jsonIs2Hex(tls, z+uintptr(j+1)) != 0 {
						opcode = uint8(JSONB_TEXT5)
						(*TJsonParse)(unsafe.Pointer(pParse)).FhasNonstd = uint8(1)
					} else {
						if int32(c) == 13 {
							if int32(*(*uint8)(unsafe.Pointer(z + uintptr(j+1)))) == 10 {
								j = j + 1
							}
							opcode = uint8(JSONB_TEXT5)
							(*TJsonParse)(unsafe.Pointer(pParse)).FhasNonstd = uint8(1)
						} else {
							(*TJsonParse)(unsafe.Pointer(pParse)).FiErr = j
							return -int32(1)
						}
					}
				}
			} else {
				if int32(c) <= 31 {
					if int32(c) == 0 {
						(*TJsonParse)(unsafe.Pointer(pParse)).FiErr = j
						return -int32(1)
					}
					opcode = uint8(JSONB_TEXT5)
					(*TJsonParse)(unsafe.Pointer(pParse)).FhasNonstd = uint8(1)
				} else {
					if int32(c) == 34 {
						opcode = uint8(JSONB_TEXT5)
					}
				}
			}
		}
		j = j + 1
	}
	_jsonBlobAppendNode(tls, pParse, opcode, uint64(j-1-i), z+uintptr(i+1))
	return int32(j + 1)
_5:
	;
	if libc.Xstrncmp(tls, z+uintptr(i), __ccgo_ts+8252, uint64(4)) == 0 && !(int32(_sqlite3CtypeMap[*(*uint8)(unsafe.Pointer(z + uintptr(i+4)))])&int32(6) != 0) {
		_jsonBlobAppendOneByte(tls, pParse, uint8(JSONB_TRUE))
		return int32(i + 4)
	}
	(*TJsonParse)(unsafe.Pointer(pParse)).FiErr = i
	return -int32(1)
_6:
	;
	if libc.Xstrncmp(tls, z+uintptr(i), __ccgo_ts+8257, uint64(5)) == 0 && !(int32(_sqlite3CtypeMap[*(*uint8)(unsafe.Pointer(z + uintptr(i+5)))])&int32(6) != 0) {
		_jsonBlobAppendOneByte(tls, pParse, uint8(JSONB_FALSE))
		return int32(i + 5)
	}
	(*TJsonParse)(unsafe.Pointer(pParse)).FiErr = i
	return -int32(1)
_19:
	;
	(*TJsonParse)(unsafe.Pointer(pParse)).FhasNonstd = uint8(1)
	t = uint8(0x00)
	goto parse_number
_7:
	;
	if int32(_sqlite3CtypeMap[*(*uint8)(unsafe.Pointer(z + uintptr(i+1)))])&4 != 0 {
		(*TJsonParse)(unsafe.Pointer(pParse)).FhasNonstd = uint8(1)
		t = uint8(0x03)
		seenE = uint8(0)
		goto parse_number_2
	}
	(*TJsonParse)(unsafe.Pointer(pParse)).FiErr = i
	return -int32(1)
_18:
	;
_17:
	;
_16:
	;
_15:
	;
_14:
	;
_13:
	;
_12:
	;
_11:
	;
_10:
	;
_9:
	;
_8:
	;
	t = uint8(0x00)
	goto parse_number
parse_number:
	;
	seenE = uint8(0)
	c = *(*uint8)(unsafe.Pointer(z + uintptr(i)))
	if int32(c) <= 48 {
		if int32(c) == 48 {
			if (int32(*(*uint8)(unsafe.Pointer(z + uintptr(i+1)))) == 120 || int32(*(*uint8)(unsafe.Pointer(z + uintptr(i+1)))) == 88) && int32(_sqlite3CtypeMap[*(*uint8)(unsafe.Pointer(z + uintptr(i+2)))])&8 != 0 {
				(*TJsonParse)(unsafe.Pointer(pParse)).FhasNonstd = uint8(1)
				t = uint8(0x01)
				j = i + 3
				for {
					if !(int32(_sqlite3CtypeMap[*(*uint8)(unsafe.Pointer(z + uintptr(j)))])&8 != 0) {
						break
					}
					goto _47
				_47:
					;
					j = j + 1
				}
				goto parse_number_finish
			} else {
				if int32(_sqlite3CtypeMap[*(*uint8)(unsafe.Pointer(z + uintptr(i+1)))])&4 != 0 {
					(*TJsonParse)(unsafe.Pointer(pParse)).FiErr = i + 1
					return -int32(1)
				}
			}
		} else {
			if !(int32(_sqlite3CtypeMap[*(*uint8)(unsafe.Pointer(z + uintptr(i+1)))])&int32(4) != 0) {
				if (int32(*(*uint8)(unsafe.Pointer(z + uintptr(i+1)))) == 73 || int32(*(*uint8)(unsafe.Pointer(z + uintptr(i+1)))) == 105) && Xsqlite3_strnicmp(tls, z+uintptr(i+1), __ccgo_ts+26660, int32(3)) == 0 {
					(*TJsonParse)(unsafe.Pointer(pParse)).FhasNonstd = uint8(1)
					if int32(*(*uint8)(unsafe.Pointer(z + uintptr(i)))) == 45 {
						_jsonBlobAppendNode(tls, pParse, uint8(JSONB_FLOAT), uint64(6), __ccgo_ts+26743)
					} else {
						_jsonBlobAppendNode(tls, pParse, uint8(JSONB_FLOAT), uint64(5), __ccgo_ts+26750)
					}
					if Xsqlite3_strnicmp(tls, z+uintptr(i+4), __ccgo_ts+26756, int32(5)) == 0 {
						v48 = int32(9)
					} else {
						v48 = int32(4)
					}
					return int32(i + uint32(v48))
				}
				if int32(*(*uint8)(unsafe.Pointer(z + uintptr(i+1)))) == 46 {
					(*TJsonParse)(unsafe.Pointer(pParse)).FhasNonstd = uint8(1)
					t = uint8(int32(t) | int32(1))
					goto parse_number_2
				}
				(*TJsonParse)(unsafe.Pointer(pParse)).FiErr = i
				return -int32(1)
			}
			if int32(*(*uint8)(unsafe.Pointer(z + uintptr(i+1)))) == 48 {
				if int32(_sqlite3CtypeMap[*(*uint8)(unsafe.Pointer(z + uintptr(i+2)))])&4 != 0 {
					(*TJsonParse)(unsafe.Pointer(pParse)).FiErr = i + 1
					return -int32(1)
				} else {
					if (int32(*(*uint8)(unsafe.Pointer(z + uintptr(i+2)))) == 120 || int32(*(*uint8)(unsafe.Pointer(z + uintptr(i+2)))) == 88) && int32(_sqlite3CtypeMap[*(*uint8)(unsafe.Pointer(z + uintptr(i+3)))])&8 != 0 {
						(*TJsonParse)(unsafe.Pointer(pParse)).FhasNonstd = uint8(1)
						t = uint8(int32(t) | int32(1))
						j = i + 4
						for {
							if !(int32(_sqlite3CtypeMap[*(*uint8)(unsafe.Pointer(z + uintptr(j)))])&8 != 0) {
								break
							}
							goto _49
						_49:
							;
							j = j + 1
						}
						goto parse_number_finish
					}
				}
			}
		}
	}
	goto parse_number_2
parse_number_2:
	;
	j = i + 1
	for {
		c = *(*uint8)(unsafe.Pointer(z + uintptr(j)))
		if int32(_sqlite3CtypeMap[c])&4 != 0 {
			goto _50
		}
		if int32(c) == 46 {
			if int32(t)&2 != 0 {
				(*TJsonParse)(unsafe.Pointer(pParse)).FiErr = j
				return -int32(1)
			}
			t = uint8(int32(t) | int32(2))
			goto _50
		}
		if int32(c) == 101 || int32(c) == 69 {
			if int32(*(*uint8)(unsafe.Pointer(z + uintptr(j-1)))) < 48 {
				if int32(*(*uint8)(unsafe.Pointer(z + uintptr(j-1)))) == 46 && j-2 >= i && int32(_sqlite3CtypeMap[*(*uint8)(unsafe.Pointer(z + uintptr(j-2)))])&4 != 0 {
					(*TJsonParse)(unsafe.Pointer(pParse)).FhasNonstd = uint8(1)
					t = uint8(int32(t) | int32(1))
				} else {
					(*TJsonParse)(unsafe.Pointer(pParse)).FiErr = j
					return -int32(1)
				}
			}
			if seenE != 0 {
				(*TJsonParse)(unsafe.Pointer(pParse)).FiErr = j
				return -int32(1)
			}
			t = uint8(int32(t) | int32(2))
			seenE = uint8(1)
			c = *(*uint8)(unsafe.Pointer(z + uintptr(j+1)))
			if int32(c) == 43 || int32(c) == 45 {
				j = j + 1
				c = *(*uint8)(unsafe.Pointer(z + uintptr(j+1)))
			}
			if int32(c) < 48 || int32(c) > 57 {
				(*TJsonParse)(unsafe.Pointer(pParse)).FiErr = j
				return -int32(1)
			}
			goto _50
		}
		break
		goto _50
	_50:
		;
		j = j + 1
	}
	if int32(*(*uint8)(unsafe.Pointer(z + uintptr(j-1)))) < 48 {
		if int32(*(*uint8)(unsafe.Pointer(z + uintptr(j-1)))) == 46 && j-2 >= i && int32(_sqlite3CtypeMap[*(*uint8)(unsafe.Pointer(z + uintptr(j-2)))])&4 != 0 {
			(*TJsonParse)(unsafe.Pointer(pParse)).FhasNonstd = uint8(1)
			t = uint8(int32(t) | int32(1))
		} else {
			(*TJsonParse)(unsafe.Pointer(pParse)).FiErr = j
			return -int32(1)
		}
	}
	goto parse_number_finish
parse_number_finish:
	;
	if int32(*(*uint8)(unsafe.Pointer(z + uintptr(i)))) == 43 {
		i = i + 1
	}
	_jsonBlobAppendNode(tls, pParse, uint8(int32(JSONB_INT)+int32(t)), uint64(j-i), z+uintptr(i))
	return int32(j)
_20:
	;
	(*TJsonParse)(unsafe.Pointer(pParse)).FiErr = i
	return -int32(2)
_21:
	;
	(*TJsonParse)(unsafe.Pointer(pParse)).FiErr = i
	return -int32(3)
_22:
	;
	(*TJsonParse)(unsafe.Pointer(pParse)).FiErr = i
	return -int32(4)
_23:
	;
	(*TJsonParse)(unsafe.Pointer(pParse)).FiErr = i
	return -int32(5)
_24:
	;
	return 0
_28:
	;
_27:
	;
_26:
	;
_25:
	;
	i = i + (uint32(1) + uint32(libc.Xstrspn(tls, z+uintptr(i+1), uintptr(unsafe.Pointer(&_jsonSpaces)))))
	goto json_parse_restart
_36:
	;
_35:
	;
_34:
	;
_33:
	;
_32:
	;
_31:
	;
_30:
	;
_29:
	;
	j = uint32(_json5Whitespace(tls, z+uintptr(i)))
	if j > 0 {
		i = i + j
		(*TJsonParse)(unsafe.Pointer(pParse)).FhasNonstd = uint8(1)
		goto json_parse_restart
	}
	(*TJsonParse)(unsafe.Pointer(pParse)).FiErr = i
	return -int32(1)
_37:
	;
	if libc.Xstrncmp(tls, z+uintptr(i), __ccgo_ts+1718, uint64(4)) == 0 && !(int32(_sqlite3CtypeMap[*(*uint8)(unsafe.Pointer(z + uintptr(i+4)))])&int32(6) != 0) {
		_jsonBlobAppendOneByte(tls, pParse, uint8(JSONB_NULL))
		return int32(i + 4)
	}
_38:
	;
	c = *(*uint8)(unsafe.Pointer(z + uintptr(i)))
	k1 = uint32(0)
	for {
		if !(uint64(k1) < uint64(120)/uint64(24)) {
			break
		}
		if int32(c) != int32(_aNanInfName[k1].Fc1) && int32(c) != int32(_aNanInfName[k1].Fc2) {
			goto _51
		}
		nn = int32(_aNanInfName[k1].Fn)
		if Xsqlite3_strnicmp(tls, z+uintptr(i), _aNanInfName[k1].FzMatch, nn) != 0 {
			goto _51
		}
		if int32(_sqlite3CtypeMap[*(*uint8)(unsafe.Pointer(z + uintptr(i+uint32(nn))))])&6 != 0 {
			goto _51
		}
		if int32(_aNanInfName[k1].FeType) == 5 {
			_jsonBlobAppendNode(tls, pParse, uint8(JSONB_FLOAT), uint64(5), __ccgo_ts+26750)
		} else {
			_jsonBlobAppendOneByte(tls, pParse, uint8(JSONB_NULL))
		}
		(*TJsonParse)(unsafe.Pointer(pParse)).FhasNonstd = uint8(1)
		return int32(i + uint32(nn))
		goto _51
	_51:
		;
		k1 = k1 + 1
	}
	(*TJsonParse)(unsafe.Pointer(pParse)).FiErr = i
	return -int32(1)
_39:
	;
	return r
}

func _pagerIsSuperJrnlName(tls *libc.TLS, zSuper uintptr) (r int32) {
	var ii, nSuper int32
	nSuper = _sqlite3Strlen30(tls, zSuper)
	if nSuper < 12 {
		return 0
	}
	if libc.Xmemcmp(tls, zSuper+uintptr(nSuper-12), __ccgo_ts+4238, uint64(3)) != 0 {
		return 0
	}
	if int32(*(*uint8)(unsafe.Pointer(zSuper + uintptr(nSuper-3)))) != 57 {
		return 0
	}
	ii = nSuper - 9
	for {
		if !(ii < nSuper) {
			break
		}
		if int32(_sqlite3CtypeMap[*(*uint8)(unsafe.Pointer(zSuper + uintptr(ii)))])&8 == 0 {
			return 0
		}
		goto _1
	_1:
		;
		ii = ii + 1
	}
	return int32(1)
}

func _sqlite3PagerOpen(tls *libc.TLS, pVfs uintptr, ppPager uintptr, zFilename uintptr, nExtra int32, flags int32, vfsFlags int32, __ccgo_fp_xReinit uintptr) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var bImmutable, iDc, journalFileSize, memDb, memJM, nPathname, nUriByte, pcacheSize, rc, readOnly, tempFile, useJournal, v4 int32
	var pPtr, z, zPathname, zUri, v1 uintptr
	var szPageDflt Tu32
	var _ int32
	var _ uintptr
	*(*uintptr)(unsafe.Pointer(bp)) = uintptr(0)
	rc = SQLITE_OK
	tempFile = 0
	memDb = 0
	memJM = 0
	readOnly = 0
	zPathname = uintptr(0)
	nPathname = 0
	useJournal = libc.BoolInt32(flags&1 == 0)
	pcacheSize = _sqlite3PcacheSize(tls)
	szPageDflt = uint32(SQLITE_DEFAULT_PAGE_SIZE)
	zUri = uintptr(0)
	nUriByte = int32(1)
	journalFileSize = (_sqlite3JournalSize(tls, pVfs) + 7) & int32(-8)
	*(*uintptr)(unsafe.Pointer(ppPager)) = uintptr(0)
	if flags&2 != 0 {
		memDb = int32(1)
		if zFilename != 0 && *(*uint8)(unsafe.Pointer(zFilename)) != 0 {
			zPathname = _sqlite3DbStrDup(tls, uintptr(0), zFilename)
			if zPathname == 0 {
				return int32(SQLITE_NOMEM)
			}
			nPathname = _sqlite3Strlen30(tls, zPathname)
			zFilename = uintptr(0)
		}
	}
	if zFilename != 0 && *(*uint8)(unsafe.Pointer(zFilename)) != 0 {
		nPathname = (*Tsqlite3_vfs)(unsafe.Pointer(pVfs)).FmxPathname + 1
		zPathname = _sqlite3DbMallocRaw(tls, uintptr(0), uint64(int64(2)*int64(nPathname)))
		if zPathname == 0 {
			return int32(SQLITE_NOMEM)
		}
		*(*uint8)(unsafe.Pointer(zPathname)) = uint8(0)
		rc = _sqlite3OsFullPathname(tls, pVfs, zFilename, nPathname, zPathname)
		if rc != SQLITE_OK {
			if rc == int32(512) {
				if vfsFlags&16777216 != 0 {
					rc = int32(1550)
				} else {
					rc = SQLITE_OK
				}
			}
		}
		nPathname = _sqlite3Strlen30(tls, zPathname)
		v1 = zFilename + uintptr(_sqlite3Strlen30(tls, zFilename)+1)
		zUri = v1
		z = v1
		for *(*uint8)(unsafe.Pointer(z)) != 0 {
			z = z + uintptr(libc.Xstrlen(tls, z)+1)
			z = z + uintptr(libc.Xstrlen(tls, z)+1)
		}
		nUriByte = int32(t__predefined_ptrdiff_t(z+1) - int64(zUri))
		if rc == SQLITE_OK && nPathname+8 > (*Tsqlite3_vfs)(unsafe.Pointer(pVfs)).FmxPathname {
			rc = _sqlite3CantopenError(tls, int32(63984))
		}
		if rc != SQLITE_OK {
			_sqlite3DbFree__ccgo_gp(tls, nil, zPathname)
			return rc
		}
	}
	pPtr = _sqlite3MallocZero(tls, uint64(uint64(312)+uint64((pcacheSize+int32(7))&int32(-8))+uint64(((*Tsqlite3_vfs)(unsafe.Pointer(pVfs)).FszOsFile+int32(7))&int32(-8)))+uint64(journalFileSize)*2+8+4+uint64(nPathname)+1+uint64(nUriByte)+uint64(nPathname)+8+1+uint64(nPathname)+4+1+3)
	if !(pPtr != 0) {
		_sqlite3DbFree__ccgo_gp(tls, nil, zPathname)
		return int32(SQLITE_NOMEM)
	}
	*(*uintptr)(unsafe.Pointer(bp)) = pPtr
	pPtr = pPtr + uintptr(312)
	(*TPager)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp)))).FpPCache = pPtr
	pPtr = pPtr + uintptr((pcacheSize+int32(7))&int32(-8))
	(*TPager)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp)))).Ffd = pPtr
	pPtr = pPtr + uintptr(((*Tsqlite3_vfs)(unsafe.Pointer(pVfs)).FszOsFile+int32(7))&int32(-8))
	(*TPager)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp)))).Fsjfd = pPtr
	pPtr = pPtr + uintptr(journalFileSize)
	(*TPager)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp)))).Fjfd = pPtr
	pPtr = pPtr + uintptr(journalFileSize)
	libc.Xmemcpy(tls, pPtr, bp, uint64(__SIZEOF_POINTER__))
	pPtr = pPtr + 8
	pPtr = pPtr + 4
	(*TPager)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp)))).FzFilename = pPtr
	if nPathname > 0 {
		libc.Xmemcpy(tls, pPtr, zPathname, uint64(nPathname))
		pPtr = pPtr + uintptr(nPathname+1)
		if zUri != 0 {
			libc.Xmemcpy(tls, pPtr, zUri, uint64(nUriByte))
			pPtr = pPtr + uintptr(nUriByte)
		} else {
			pPtr = pPtr + 1
		}
	}
	if nPathname > 0 {
		(*TPager)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp)))).FzJournal = pPtr
		libc.Xmemcpy(tls, pPtr, zPathname, uint64(nPathname))
		pPtr = pPtr + uintptr(nPathname)
		libc.Xmemcpy(tls, pPtr, __ccgo_ts+4269, uint64(8))
		pPtr = pPtr + uintptr(9)
	} else {
		(*TPager)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp)))).FzJournal = uintptr(0)
	}
	if nPathname > 0 {
		(*TPager)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp)))).FzWal = pPtr
		libc.Xmemcpy(tls, pPtr, zPathname, uint64(nPathname))
		pPtr = pPtr + uintptr(nPathname)
		libc.Xmemcpy(tls, pPtr, __ccgo_ts+4278, uint64(4))
		pPtr = pPtr + uintptr(5)
	} else {
		(*TPager)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp)))).FzWal = uintptr(0)
	}
	if nPathname != 0 {
		_sqlite3DbFree__ccgo_gp(tls, nil, zPathname)
	}
	(*TPager)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp)))).FpVfs = pVfs
	(*TPager)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp)))).FvfsFlags = uint32(vfsFlags)
	if !(zFilename != 0 && *(*uint8)(unsafe.Pointer(zFilename)) != 0) {
		goto _2
	}
	*(*int32)(unsafe.Pointer(bp + 8)) = 0
	bImmutable = Xsqlite3_uri_boolean(tls, (*TPager)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp)))).FzFilename, __ccgo_ts+4283, 0)
	if bImmutable != 0 {
		vfsFlags = vfsFlags | 1
		vfsFlags = vfsFlags & int32(-7)
	}
	rc = _sqlite3OsOpen(tls, pVfs, (*TPager)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp)))).FzFilename, (*TPager)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp)))).Ffd, vfsFlags, bp+8)
	if bImmutable != 0 {
		goto act_like_temp_file
	}
	v4 = libc.BoolInt32(*(*int32)(unsafe.Pointer(bp + 8))&int32(128) != int32(0))
	memJM = v4
	(*TPager)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp)))).FmemVfs = uint8(v4)
	readOnly = libc.BoolInt32(*(*int32)(unsafe.Pointer(bp + 8))&1 != 0)
	if rc == SQLITE_OK {
		iDc = _sqlite3OsDeviceCharacteristics(tls, (*TPager)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp)))).Ffd)
		if !(readOnly != 0) {
			_setSectorSize(tls, *(*uintptr)(unsafe.Pointer(bp)))
			if szPageDflt < (*TPager)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp)))).FsectorSize {
				if (*TPager)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp)))).FsectorSize > 8192 {
					szPageDflt = uint32(SQLITE_MAX_DEFAULT_PAGE_SIZE)
				} else {
					szPageDflt = (*TPager)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp)))).FsectorSize
				}
			}
		}
		(*TPager)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp)))).FnoLock = uint8(Xsqlite3_uri_boolean(tls, (*TPager)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp)))).FzFilename, __ccgo_ts+4293, 0))
		if iDc&8192 != 0 {
			vfsFlags = vfsFlags | 1
			goto act_like_temp_file
		}
	}
	goto _3
_2:
	;
	goto act_like_temp_file
act_like_temp_file:
	;
	tempFile = int32(1)
	(*TPager)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp)))).FeState = uint8(PAGER_READER)
	(*TPager)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp)))).FeLock = uint8(EXCLUSIVE_LOCK)
	(*TPager)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp)))).FnoLock = uint8(1)
	readOnly = vfsFlags & 1
_3:
	;
	if rc == SQLITE_OK {
		rc = _sqlite3PagerSetPagesize(tls, *(*uintptr)(unsafe.Pointer(bp)), unsafe.Pointer(&szPageDflt), -int32(1))
	}
	if rc == SQLITE_OK {
		nExtra = (nExtra + 7) & int32(-8)
		if !(memDb != 0) {
			v1 = __ccgo_fp(_pagerStress)
		} else {
			v1 = uintptr(0)
		}
		rc = _sqlite3PcacheOpen(tls, int32(szPageDflt), nExtra, libc.BoolInt32(!(memDb != 0)), v1, *(*uintptr)(unsafe.Pointer(bp)), (*TPager)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp)))).FpPCache)
	}
	if rc != SQLITE_OK {
		_sqlite3OsClose(tls, (*TPager)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp)))).Ffd)
		_sqlite3PageFree(tls, (*TPager)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp)))).FpTmpSpace)
		Xsqlite3_free(tls, *(*uintptr)(unsafe.Pointer(bp)))
		return rc
	}
	(*TPager)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp)))).FuseJournal = uint8(useJournal)
	(*TPager)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp)))).FmxPgno = uint32(SQLITE_MAX_PAGE_COUNT)
	(*TPager)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp)))).FtempFile = uint8(tempFile)
	(*TPager)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp)))).FexclusiveMode = uint8(tempFile)
	(*TPager)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp)))).FchangeCountDone = (*TPager)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp)))).FtempFile
	(*TPager)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp)))).FmemDb = uint8(memDb)
	(*TPager)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp)))).FreadOnly = uint8(readOnly)
	_sqlite3PagerSetFlags(tls, *(*uintptr)(unsafe.Pointer(bp)), uint32(35))
	(*TPager)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp)))).FnExtra = uint16(nExtra)
	(*TPager)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp)))).FjournalSizeLimit = int64(-int32(1))
	_setSectorSize(tls, *(*uintptr)(unsafe.Pointer(bp)))
	if !(useJournal != 0) {
		(*TPager)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp)))).FjournalMode = uint8(PAGER_JOURNALMODE_OFF)
	} else {
		if memDb != 0 || memJM != 0 {
			(*TPager)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp)))).FjournalMode = uint8(PAGER_JOURNALMODE_MEMORY)
		}
	}
	(*TPager)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp)))).FxReiniter = __ccgo_fp_xReinit
	_setGetterMethod(tls, *(*uintptr)(unsafe.Pointer(bp)))
	*(*uintptr)(unsafe.Pointer(ppPager)) = *(*uintptr)(unsafe.Pointer(bp))
	return SQLITE_OK
}

func _sqlite3ParseUri(tls *libc.TLS, zDefaultVfs uintptr, zUri uintptr, pFlags unsafe.Pointer, ppVfs unsafe.Pointer, pzFile unsafe.Pointer, pzErrMsg unsafe.Pointer) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var aMode, z, zFile, zModeType, zOpt, zVal, zVfs uintptr
	var c, v2 uint8
	var eState, i, limit, mask, mode, octet, rc int32
	var flags uint32
	var iIn, iOut, nOpt, nUri, nVal, v3, v4 Ti64
	var nByte Tu64
	rc = SQLITE_OK
	flags = *(*uint32)(pFlags)
	zVfs = zDefaultVfs
	nUri = int64(libc.Xstrlen(tls, zUri))
	if (flags&64 != 0 || libc.AtomicLoadNUint8(uintptr(unsafe.Pointer(&_sqlite3Config))+6, int32(0)) != 0) && nUri >= 5 && libc.Xmemcmp(tls, zUri, __ccgo_ts+26284, uint64(5)) == 0 {
		iOut = 0
		nByte = uint64(nUri + 8)
		flags = flags | 64
		iIn = 0
		for {
			if !(iIn < nUri) {
				break
			}
			nByte = nByte + libc.BoolUint64(int32(*(*uint8)(unsafe.Pointer(zUri + uintptr(iIn)))) == int32(38))
			goto _1
		_1:
			;
			iIn = iIn + 1
		}
		zFile = Xsqlite3_malloc64(tls, nByte)
		if !(zFile != 0) {
			return int32(SQLITE_NOMEM)
		}
		*(*[4]byte)(unsafe.Pointer(zFile)) = [4]byte{}
		zFile = zFile + 4
		iIn = int64(5)
		if int32(*(*uint8)(unsafe.Pointer(zUri + 5))) == 47 && int32(*(*uint8)(unsafe.Pointer(zUri + 6))) == 47 {
			iIn = int64(7)
			for *(*uint8)(unsafe.Pointer(zUri + uintptr(iIn))) != 0 && int32(*(*uint8)(unsafe.Pointer(zUri + uintptr(iIn)))) != 47 {
				iIn = iIn + 1
			}
			if iIn != 7 && (iIn != 16 || libc.Xmemcmp(tls, __ccgo_ts+26290, zUri+7, uint64(9)) != 0) {
				*(*uintptr)(pzErrMsg) = Xsqlite3_mprintf(tls, __ccgo_ts+26300, libc.VaList(bp+8, int32(iIn-int64(7)), zUri+7))
				rc = int32(SQLITE_ERROR)
				goto parse_uri_out
			}
		}
		eState = 0
		for {
			v2 = *(*uint8)(unsafe.Pointer(zUri + uintptr(iIn)))
			c = v2
			if !(int32(v2) != 0 && int32(c) != 35) {
				break
			}
			iIn = iIn + 1
			if int32(c) == 37 && int32(_sqlite3CtypeMap[*(*uint8)(unsafe.Pointer(zUri + uintptr(iIn)))])&8 != 0 && int32(_sqlite3CtypeMap[*(*uint8)(unsafe.Pointer(zUri + uintptr(iIn+1)))])&8 != 0 {
				v3 = iIn
				iIn = iIn + 1
				octet = int32(_sqlite3HexToInt(tls, int32(*(*uint8)(unsafe.Pointer(zUri + uintptr(v3)))))) << 4
				v4 = iIn
				iIn = iIn + 1
				octet = octet + int32(_sqlite3HexToInt(tls, int32(*(*uint8)(unsafe.Pointer(zUri + uintptr(v4))))))
				if octet == 0 {
					for {
						v2 = *(*uint8)(unsafe.Pointer(zUri + uintptr(iIn)))
						c = v2
						if !(int32(v2) != 0 && int32(c) != 35 && (eState != 0 || int32(c) != 63) && (eState != 1 || int32(c) != 61 && int32(c) != 38) && (eState != 2 || int32(c) != 38)) {
							break
						}
						iIn = iIn + 1
					}
					continue
				}
				c = uint8(octet)
			} else {
				if eState == 1 && (int32(c) == 38 || int32(c) == 61) {
					if int32(*(*uint8)(unsafe.Pointer(zFile + uintptr(iOut-1)))) == 0 {
						for *(*uint8)(unsafe.Pointer(zUri + uintptr(iIn))) != 0 && int32(*(*uint8)(unsafe.Pointer(zUri + uintptr(iIn)))) != 35 && int32(*(*uint8)(unsafe.Pointer(zUri + uintptr(iIn-1)))) != 38 {
							iIn = iIn + 1
						}
						continue
					}
					if int32(c) == 38 {
						v3 = iOut
						iOut = iOut + 1
						*(*uint8)(unsafe.Pointer(zFile + uintptr(v3))) = uint8('\000')
					} else {
						eState = int32(2)
					}
					c = uint8(0)
				} else {
					if eState == 0 && int32(c) == 63 || eState == 2 && int32(c) == 38 {
						c = uint8(0)
						eState = int32(1)
					}
				}
			}
			v3 = iOut
			iOut = iOut + 1
			*(*uint8)(unsafe.Pointer(zFile + uintptr(v3))) = c
		}
		if eState == 1 {
			v3 = iOut
			iOut = iOut + 1
			*(*uint8)(unsafe.Pointer(zFile + uintptr(v3))) = uint8('\000')
		}
		*(*[4]byte)(unsafe.Pointer(zFile + uintptr(iOut))) = [4]byte{}
		zOpt = zFile + uintptr(libc.Xstrlen(tls, zFile)+1)
		for *(*uint8)(unsafe.Pointer(zOpt)) != 0 {
			nOpt = int64(libc.Xstrlen(tls, zOpt))
			zVal = zOpt + uintptr(nOpt+1)
			nVal = int64(libc.Xstrlen(tls, zVal))
			if nOpt == 3 && libc.Xmemcmp(tls, __ccgo_ts+26328, zOpt, uint64(3)) == 0 {
				zVfs = zVal
			} else {
				aMode = uintptr(0)
				zModeType = uintptr(0)
				mask = 0
				limit = 0
				if nOpt == 5 && libc.Xmemcmp(tls, __ccgo_ts+26332, zOpt, uint64(5)) == 0 {
					mask = int32(393216)
					aMode = uintptr(unsafe.Pointer(&_aCacheMode))
					limit = mask
					zModeType = __ccgo_ts + 26332
				}
				if nOpt == 4 && libc.Xmemcmp(tls, __ccgo_ts+26353, zOpt, uint64(4)) == 0 {
					mask = int32(135)
					aMode = uintptr(unsafe.Pointer(&_aOpenMode))
					limit = int32(uint32(mask) & flags)
					zModeType = __ccgo_ts + 3567
				}
				if aMode != 0 {
					mode = 0
					i = 0
					for {
						if !((*(*struct {
							Fz    uintptr
							Fmode int32
						})(unsafe.Pointer(aMode + uintptr(i)*16))).Fz != 0) {
							break
						}
						z = (*(*struct {
							Fz    uintptr
							Fmode int32
						})(unsafe.Pointer(aMode + uintptr(i)*16))).Fz
						if nVal == int64(libc.Xstrlen(tls, z)) && 0 == libc.Xmemcmp(tls, zVal, z, uint64(nVal)) {
							mode = (*(*struct {
								Fz    uintptr
								Fmode int32
							})(unsafe.Pointer(aMode + uintptr(i)*16))).Fmode
							break
						}
						goto _9
					_9:
						;
						i = i + 1
					}
					if mode == 0 {
						*(*uintptr)(pzErrMsg) = Xsqlite3_mprintf(tls, __ccgo_ts+26368, libc.VaList(bp+8, zModeType, zVal))
						rc = int32(SQLITE_ERROR)
						goto parse_uri_out
					}
					if mode&int32(-129) > limit {
						*(*uintptr)(pzErrMsg) = Xsqlite3_mprintf(tls, __ccgo_ts+26388, libc.VaList(bp+8, zModeType, zVal))
						rc = int32(SQLITE_PERM)
						goto parse_uri_out
					}
					flags = flags&uint32(^mask) | uint32(mode)
				}
			}
			zOpt = zVal + uintptr(nVal+1)
		}
	} else {
		zFile = Xsqlite3_malloc64(tls, uint64(nUri+8))
		if !(zFile != 0) {
			return int32(SQLITE_NOMEM)
		}
		*(*[4]byte)(unsafe.Pointer(zFile)) = [4]byte{}
		zFile = zFile + 4
		if nUri != 0 {
			libc.Xmemcpy(tls, zFile, zUri, uint64(nUri))
		}
		*(*[4]byte)(unsafe.Pointer(zFile + uintptr(nUri))) = [4]byte{}
		flags = flags & uint32(4294967231)
	}
	*(*uintptr)(ppVfs) = Xsqlite3_vfs_find(tls, zVfs)
	if *(*uintptr)(ppVfs) == 0 {
		*(*uintptr)(pzErrMsg) = Xsqlite3_mprintf(tls, __ccgo_ts+26412, libc.VaList(bp+8, zVfs))
		rc = int32(SQLITE_ERROR)
	}
	goto parse_uri_out
parse_uri_out:
	;
	if rc != SQLITE_OK {
		Xsqlite3_free_filename(tls, zFile)
		zFile = uintptr(0)
	}
	*(*uint32)(pFlags) = flags
	*(*uintptr)(pzFile) = zFile
	return rc
}

func _jsonConvertTextToBlob(tls *libc.TLS, pParse uintptr, pCtx uintptr) (r int32) {
	var i int32
	var zJson uintptr
	zJson = (*TJsonParse)(unsafe.Pointer(pParse)).FzJson
	i = _jsonTranslateTextToBlob(tls, pParse, uint32(0))
	if (*TJsonParse)(unsafe.Pointer(pParse)).Foom != 0 {
		i = -int32(1)
	}
	if i > 0 {
		for _jsonIsSpace[*(*uint8)(unsafe.Pointer(zJson + uintptr(i)))] != 0 {
			i = i + 1
		}
		if *(*uint8)(unsafe.Pointer(zJson + uintptr(i))) != 0 {
			i = i + _json5Whitespace(tls, zJson+uintptr(i))
			if *(*uint8)(unsafe.Pointer(zJson + uintptr(i))) != 0 {
				if pCtx != 0 {
					Xsqlite3_result_error(tls, pCtx, __ccgo_ts+26645, -int32(1))
				}
				_jsonParseReset(tls, unsafe.Pointer(pParse))
				return int32(1)
			}
			(*TJsonParse)(unsafe.Pointer(pParse)).FhasNonstd = uint8(1)
		}
	}
	if i <= 0 {
		if pCtx != 0 {
			if (*TJsonParse)(unsafe.Pointer(pParse)).Foom != 0 {
				Xsqlite3_result_error_nomem(tls, pCtx)
			} else {
				Xsqlite3_result_error(tls, pCtx, __ccgo_ts+26645, -int32(1))
			}
		}
		_jsonParseReset(tls, unsafe.Pointer(pParse))
		return int32(1)
	}
	return 0
}

func Xsqlite3_backup_init(tls *libc.TLS, pDestDb uintptr, zDestDb uintptr, pSrcDb uintptr, zSrcDb uintptr) (r uintptr) {
	var nDest int32
	var p, pDest uintptr
	Xsqlite3_mutex_enter(tls, (*Tsqlite3)(unsafe.Pointer(pSrcDb)).Fmutex)
	Xsqlite3_mutex_enter(tls, (*Tsqlite3)(unsafe.Pointer(pDestDb)).Fmutex)
	if pSrcDb == pDestDb {
		_sqlite3ErrorWithMsg(tls, pDestDb, int32(SQLITE_ERROR), __ccgo_ts+5262, 0)
		p = uintptr(0)
	} else {
		nDest = _sqlite3Strlen30(tls, zDestDb)
		p = _sqlite3MallocZero(tls, uint64(uint64(80)+uint64(nDest)+1))
		if !(p != 0) {
			_sqlite3Error(tls, pDestDb, int32(SQLITE_NOMEM))
		} else {
			(*Tsqlite3_backup)(unsafe.Pointer(p)).FzDestDb = p + 1*80
			libc.Xmemcpy(tls, (*Tsqlite3_backup)(unsafe.Pointer(p)).FzDestDb, zDestDb, uint64(nDest))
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

func _errlogFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	_ = argc
	_ = context
	Xsqlite3_log(tls, Xsqlite3_value_int(tls, *(*uintptr)(unsafe.Pointer(argv))), __ccgo_ts+3982, libc.VaList(bp+8, Xsqlite3_value_text(tls, *(*uintptr)(unsafe.Pointer(argv + 1*8)))))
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
			_sqlite3ErrorWithMsg(tls, pErrorDb, (*(*TParse)(unsafe.Pointer(bp))).Frc, __ccgo_ts+3982, libc.VaList(bp+448, (*(*TParse)(unsafe.Pointer(bp))).FzErrMsg))
			rc = int32(SQLITE_ERROR)
		}
		_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(pErrorDb), (*(*TParse)(unsafe.Pointer(bp))).FzErrMsg)
		_sqlite3ParseObjectReset(tls, unsafe.Pointer(bp))
		if rc != 0 {
			return uintptr(0)
		}
	}
	if i < 0 {
		_sqlite3ErrorWithMsg(tls, pErrorDb, int32(SQLITE_ERROR), __ccgo_ts+5211, libc.VaList(bp+448, zDb))
		return uintptr(0)
	}
	return (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(pDb)).FaDb + uintptr(i)*32))).FpBt
}

func _jsonAppendSqlValue(tls *libc.TLS, p uintptr, pValue uintptr) {
	bp := tls.Alloc(96)
	defer tls.Free(96)
	var n, n1 Tu32
	var z, z1 uintptr
	var _ TJsonParse
	switch Xsqlite3_value_type(tls, pValue) {
	case int32(SQLITE_NULL):
		_jsonAppendRawNZ(tls, p, __ccgo_ts+1718, uint32(4))
	case int32(SQLITE_FLOAT):
		_jsonPrintf(tls, int32(100), p, __ccgo_ts+16672, libc.VaList(bp+80, Xsqlite3_value_double(tls, pValue)))
	case int32(SQLITE_INTEGER):
		z = Xsqlite3_value_text(tls, pValue)
		n = uint32(Xsqlite3_value_bytes(tls, pValue))
		_jsonAppendRaw(tls, p, z, n)
	case int32(SQLITE_TEXT):
		z1 = Xsqlite3_value_text(tls, pValue)
		n1 = uint32(Xsqlite3_value_bytes(tls, pValue))
		if Xsqlite3_value_subtype(tls, pValue) == 74 {
			_jsonAppendRaw(tls, p, z1, n1)
		} else {
			_jsonAppendString(tls, p, z1, n1)
		}
	default:
		libc.Xmemset(tls, bp, 0, uint64(72))
		if _jsonArgIsJsonb(tls, pValue, unsafe.Pointer(bp)) != 0 {
			_jsonTranslateBlobToText(tls, bp, uint32(0), p)
		} else {
			if int32((*TJsonString)(unsafe.Pointer(p)).FeErr) == 0 {
				Xsqlite3_result_error(tls, (*TJsonString)(unsafe.Pointer(p)).FpCtx, __ccgo_ts+26616, -int32(1))
				(*TJsonString)(unsafe.Pointer(p)).FeErr = uint8(JSTRING_ERR)
				_jsonStringReset(tls, p)
			}
		}
		break
	}
}

func _jsonArrayCompute(tls *libc.TLS, ctx uintptr, isFinal int32) {
	var flags int32
	var pStr uintptr
	var v1 Tsqlite3_destructor_type
	flags = int32(int64(Xsqlite3_user_data(tls, ctx)))
	pStr = Xsqlite3_aggregate_context(tls, ctx, 0)
	if pStr != 0 {
		(*TJsonString)(unsafe.Pointer(pStr)).FpCtx = ctx
		_jsonAppendRawNZ(tls, pStr, __ccgo_ts+5398, uint32(2))
		_jsonStringTrimOneChar(tls, pStr)
		if (*TJsonString)(unsafe.Pointer(pStr)).FeErr != 0 {
			_jsonReturnString(tls, pStr, uintptr(0), uintptr(0))
			return
		} else {
			if flags&16 != 0 {
				_jsonReturnStringAsBlob(tls, pStr)
				if isFinal != 0 {
					if !((*TJsonString)(unsafe.Pointer(pStr)).FbStatic != 0) {
						_sqlite3RCStrUnref(tls, (*TJsonString)(unsafe.Pointer(pStr)).FzBuf)
					}
				} else {
					_jsonStringTrimOneChar(tls, pStr)
				}
				return
			} else {
				if isFinal != 0 {
					if (*TJsonString)(unsafe.Pointer(pStr)).FbStatic != 0 {
						v1 = uintptr(18446744073709551615)
					} else {
						v1 = __ccgo_fp(callback_sqlite3RCStrUnref())
					}
					Xsqlite3_result_text(tls, ctx, (*TJsonString)(unsafe.Pointer(pStr)).FzBuf, int32((*TJsonString)(unsafe.Pointer(pStr)).FnUsed), v1)
					(*TJsonString)(unsafe.Pointer(pStr)).FbStatic = uint8(1)
				} else {
					Xsqlite3_result_text(tls, ctx, (*TJsonString)(unsafe.Pointer(pStr)).FzBuf, int32((*TJsonString)(unsafe.Pointer(pStr)).FnUsed), uintptr(18446744073709551615))
					_jsonStringTrimOneChar(tls, pStr)
				}
			}
		}
	} else {
		if flags&16 != 0 {
			Xsqlite3_result_blob(tls, ctx, uintptr(unsafe.Pointer(&_emptyArray)), int32(1), uintptr(0))
		} else {
			Xsqlite3_result_text(tls, ctx, __ccgo_ts+27035, int32(2), uintptr(0))
		}
	}
	Xsqlite3_result_subtype(tls, ctx, uint32(JSON_SUBTYPE))
}

func _jsonPatchFunc(tls *libc.TLS, ctx uintptr, argc int32, argv uintptr) {
	var pPatch, pTarget uintptr
	var rc int32
	_ = argc
	pTarget = _jsonParseFuncArg(tls, ctx, *(*uintptr)(unsafe.Pointer(argv)), uint32(JSON_EDITABLE))
	if pTarget == 0 {
		return
	}
	pPatch = _jsonParseFuncArg(tls, ctx, *(*uintptr)(unsafe.Pointer(argv + 1*8)), uint32(0))
	if pPatch != 0 {
		rc = _jsonMergePatch(tls, pTarget, uint32(0), pPatch, uint32(0), uint32(0))
		if rc == JSON_MERGE_OK {
			_jsonReturnParse(tls, ctx, pTarget)
		} else {
			if rc == 3 {
				Xsqlite3_result_error_nomem(tls, ctx)
			} else {
				if rc == 4 {
					Xsqlite3_result_error(tls, ctx, __ccgo_ts+26578, -int32(1))
				} else {
					Xsqlite3_result_error(tls, ctx, __ccgo_ts+26645, -int32(1))
				}
			}
		}
		_jsonParseFree(tls, pPatch)
	}
	_jsonParseFree(tls, pTarget)
}

func _jsonPrettyFunc(tls *libc.TLS, ctx uintptr, argc int32, argv uintptr) {
	bp := tls.Alloc(176)
	defer tls.Free(176)
	var v1 uintptr
	var v2 bool
	var _ TJsonString
	var _ TJsonPretty
	*(*[32]byte)(unsafe.Pointer(bp + 136)) = [32]byte{}
	(*(*TJsonPretty)(unsafe.Pointer(bp + 136))).FpParse = _jsonParseFuncArg(tls, ctx, *(*uintptr)(unsafe.Pointer(argv)), uint32(0))
	if (*(*TJsonPretty)(unsafe.Pointer(bp + 136))).FpParse == 0 {
		return
	}
	(*(*TJsonPretty)(unsafe.Pointer(bp + 136))).FpOut = bp
	_jsonStringInit(tls, bp, ctx)
	if v2 = argc == 1; !v2 {
		v1 = Xsqlite3_value_text(tls, *(*uintptr)(unsafe.Pointer(argv + 1*8)))
		(*(*TJsonPretty)(unsafe.Pointer(bp + 136))).FzIndent = v1
	}
	if v2 || v1 == 0 {
		(*(*TJsonPretty)(unsafe.Pointer(bp + 136))).FzIndent = __ccgo_ts + 26973
		(*(*TJsonPretty)(unsafe.Pointer(bp + 136))).FszIndent = uint32(4)
	} else {
		(*(*TJsonPretty)(unsafe.Pointer(bp + 136))).FszIndent = uint32(libc.Xstrlen(tls, (*(*TJsonPretty)(unsafe.Pointer(bp + 136))).FzIndent))
	}
	_jsonTranslateBlobToPrettyText(tls, unsafe.Pointer(bp+136), uint32(0))
	_jsonReturnString(tls, bp, uintptr(0), uintptr(0))
	_jsonParseFree(tls, (*(*TJsonPretty)(unsafe.Pointer(bp + 136))).FpParse)
}

func _jsonReturnString(tls *libc.TLS, p uintptr, pParse uintptr, ctx uintptr) {
	var flags, rc int32
	_jsonStringTerminate(tls, p)
	if int32((*TJsonString)(unsafe.Pointer(p)).FeErr) == 0 {
		flags = int32(int64(Xsqlite3_user_data(tls, (*TJsonString)(unsafe.Pointer(p)).FpCtx)))
		if flags&16 != 0 {
			_jsonReturnStringAsBlob(tls, p)
		} else {
			if (*TJsonString)(unsafe.Pointer(p)).FbStatic != 0 {
				Xsqlite3_result_text64(tls, (*TJsonString)(unsafe.Pointer(p)).FpCtx, (*TJsonString)(unsafe.Pointer(p)).FzBuf, (*TJsonString)(unsafe.Pointer(p)).FnUsed, uintptr(18446744073709551615), uint8(SQLITE_UTF8))
			} else {
				if pParse != 0 && int32((*TJsonParse)(unsafe.Pointer(pParse)).FbJsonIsRCStr) == 0 && (*TJsonParse)(unsafe.Pointer(pParse)).FnBlobAlloc > 0 {
					(*TJsonParse)(unsafe.Pointer(pParse)).FzJson = _sqlite3RCStrRef(tls, (*TJsonString)(unsafe.Pointer(p)).FzBuf)
					(*TJsonParse)(unsafe.Pointer(pParse)).FnJson = int32((*TJsonString)(unsafe.Pointer(p)).FnUsed)
					(*TJsonParse)(unsafe.Pointer(pParse)).FbJsonIsRCStr = uint8(1)
					rc = _jsonCacheInsert(tls, ctx, pParse)
					if rc == 7 {
						Xsqlite3_result_error_nomem(tls, ctx)
						_jsonStringReset(tls, p)
						return
					}
				}
				Xsqlite3_result_text64(tls, (*TJsonString)(unsafe.Pointer(p)).FpCtx, _sqlite3RCStrRef(tls, (*TJsonString)(unsafe.Pointer(p)).FzBuf), (*TJsonString)(unsafe.Pointer(p)).FnUsed, __ccgo_fp(callback_sqlite3RCStrUnref()), uint8(SQLITE_UTF8))
			}
		}
	} else {
		if int32((*TJsonString)(unsafe.Pointer(p)).FeErr)&1 != 0 {
			Xsqlite3_result_error_nomem(tls, (*TJsonString)(unsafe.Pointer(p)).FpCtx)
		} else {
			if int32((*TJsonString)(unsafe.Pointer(p)).FeErr)&4 != 0 {
			} else {
				if int32((*TJsonString)(unsafe.Pointer(p)).FeErr)&2 != 0 {
					Xsqlite3_result_error(tls, (*TJsonString)(unsafe.Pointer(p)).FpCtx, __ccgo_ts+26645, -int32(1))
				}
			}
		}
	}
	_jsonStringReset(tls, p)
}

func _jsonStringTooDeep(tls *libc.TLS, p uintptr) {
	var v1 uintptr
	v1 = p + 33
	*(*Tu8)(unsafe.Pointer(v1)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v1))) | int32(4))
	Xsqlite3_result_error(tls, (*TJsonString)(unsafe.Pointer(p)).FpCtx, __ccgo_ts+26578, -int32(1))
	_jsonStringReset(tls, p)
}

func _jsonValidFunc(tls *libc.TLS, ctx uintptr, argc int32, argv uintptr) {
	bp := tls.Alloc(144)
	defer tls.Free(144)
	var f Ti64
	var flags, res Tu8
	var p uintptr
	var _ TJsonParse
	var _ TJsonParse
	flags = uint8(1)
	res = uint8(0)
	if argc == 2 {
		f = Xsqlite3_value_int64(tls, *(*uintptr)(unsafe.Pointer(argv + 1*8)))
		if f < 1 || f > 15 {
			Xsqlite3_result_error(tls, ctx, __ccgo_ts+26978, -int32(1))
			return
		}
		flags = uint8(f & 15)
	}
	switch Xsqlite3_value_type(tls, *(*uintptr)(unsafe.Pointer(argv))) {
	case int32(SQLITE_NULL):
		return
	case int32(SQLITE_BLOB):
		libc.Xmemset(tls, bp, 0, uint64(72))
		if _jsonArgIsJsonb(tls, *(*uintptr)(unsafe.Pointer(argv)), unsafe.Pointer(bp)) != 0 {
			if int32(flags)&4 != 0 {
				res = uint8(1)
			} else {
				if int32(flags)&8 != 0 {
					res = libc.BoolUint8(uint32(0) == _jsonbValidityCheck(tls, unsafe.Pointer(bp), uint32(0), (*(*TJsonParse)(unsafe.Pointer(bp))).FnBlob, uint32(1)))
				}
			}
			break
		}
		fallthrough
	default:
		if int32(flags)&3 == 0 {
			break
		}
		libc.Xmemset(tls, bp+72, 0, uint64(72))
		p = _jsonParseFuncArg(tls, ctx, *(*uintptr)(unsafe.Pointer(argv)), uint32(6))
		if p != 0 {
			if (*TJsonParse)(unsafe.Pointer(p)).Foom != 0 {
				Xsqlite3_result_error_nomem(tls, ctx)
			} else {
				if (*TJsonParse)(unsafe.Pointer(p)).FnErr != 0 {
				} else {
					if int32(flags)&2 != 0 || int32((*TJsonParse)(unsafe.Pointer(p)).FhasNonstd) == 0 {
						res = uint8(1)
					}
				}
			}
			_jsonParseFree(tls, p)
		} else {
			Xsqlite3_result_error_nomem(tls, ctx)
		}
		break
	}
	Xsqlite3_result_int(tls, ctx, int32(res))
}

func _openDatabase(tls *libc.TLS, zFilename uintptr, ppDb unsafe.Pointer, flags uint32, zVfs uintptr) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var db, zErrMsg, zOpen, v2 uintptr
	var i, isThreadsafe, rc int32
	var v1 uint32
	zOpen = uintptr(0)
	zErrMsg = uintptr(0)
	*(*uintptr)(ppDb) = uintptr(0)
	rc = Xsqlite3_initialize(tls)
	if rc != 0 {
		return rc
	}
	if int32(_sqlite3Config.FbCoreMutex) == 0 {
		isThreadsafe = 0
	} else {
		if flags&32768 != 0 {
			isThreadsafe = 0
		} else {
			if flags&65536 != 0 {
				isThreadsafe = int32(1)
			} else {
				isThreadsafe = int32(_sqlite3Config.FbFullMutex)
			}
		}
	}
	if flags&262144 != 0 {
		flags = flags & uint32(4294836223)
	} else {
		if _sqlite3Config.FsharedCacheEnabled != 0 {
			flags = flags | 131072
		}
	}
	flags = flags & uint32(4294312167)
	db = _sqlite3MallocZero(tls, uint64(872))
	if db == 0 {
		goto opendb_out
	}
	if isThreadsafe != 0 {
		(*Tsqlite3)(unsafe.Pointer(db)).Fmutex = _sqlite3MutexAlloc(tls, int32(SQLITE_MUTEX_RECURSIVE))
		if (*Tsqlite3)(unsafe.Pointer(db)).Fmutex == 0 {
			Xsqlite3_free(tls, db)
			db = uintptr(0)
			goto opendb_out
		}
		if isThreadsafe == 0 {
		}
	}
	Xsqlite3_mutex_enter(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	if flags&33554432 != 0 {
		v1 = uint32(0xffffffff)
	} else {
		v1 = uint32(0xff)
	}
	(*Tsqlite3)(unsafe.Pointer(db)).FerrMask = int32(v1)
	(*Tsqlite3)(unsafe.Pointer(db)).FnDb = int32(2)
	(*Tsqlite3)(unsafe.Pointer(db)).FeOpenState = uint8(SQLITE_STATE_BUSY)
	(*Tsqlite3)(unsafe.Pointer(db)).FaDb = db + 704
	(*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FbDisable = uint32(1)
	(*Tsqlite3)(unsafe.Pointer(db)).Flookaside.Fsz = uint16(0)
	(*Tsqlite3)(unsafe.Pointer(db)).FnFpDigit = uint8(17)
	libc.Xmemcpy(tls, db+136, uintptr(unsafe.Pointer(&_aHardLimit)), uint64(60))
	*(*int32)(unsafe.Pointer(db + 136 + 11*4)) = SQLITE_DEFAULT_WORKER_THREADS
	(*Tsqlite3)(unsafe.Pointer(db)).FautoCommit = uint8(1)
	(*Tsqlite3)(unsafe.Pointer(db)).FnextAutovac = int8(-int32(1))
	(*Tsqlite3)(unsafe.Pointer(db)).FszMmap = _sqlite3Config.FszMmap
	(*Tsqlite3)(unsafe.Pointer(db)).FnextPagesize = 0
	(*Tsqlite3)(unsafe.Pointer(db)).Finit1.FazInit = uintptr(unsafe.Pointer(&_sqlite3StdType))
	*(*Tu64)(unsafe.Pointer(db + 48)) |= uint64(484794728672)
	_sqlite3HashInit(tls, unsafe.Pointer(db+656))
	_sqlite3HashInit(tls, unsafe.Pointer(db+584))
	_createCollation(tls, db, uintptr(unsafe.Pointer(&_sqlite3StrBINARY)), uint8(SQLITE_UTF8), uintptr(0), __ccgo_fp(callback_sqlite3BinaryCompare()), uintptr(0))
	_createCollation(tls, db, uintptr(unsafe.Pointer(&_sqlite3StrBINARY)), uint8(SQLITE_UTF16BE), uintptr(0), __ccgo_fp(callback_sqlite3BinaryCompare()), uintptr(0))
	_createCollation(tls, db, uintptr(unsafe.Pointer(&_sqlite3StrBINARY)), uint8(SQLITE_UTF16LE), uintptr(0), __ccgo_fp(callback_sqlite3BinaryCompare()), uintptr(0))
	_createCollation(tls, db, __ccgo_ts+24111, uint8(SQLITE_UTF8), uintptr(0), __ccgo_fp(callback_nocaseCollatingFunc()), uintptr(0))
	_createCollation(tls, db, __ccgo_ts+26428, uint8(SQLITE_UTF8), uintptr(0), __ccgo_fp(callback_rtrimCollFunc()), uintptr(0))
	if (*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed != 0 {
		goto opendb_out
	}
	(*Tsqlite3)(unsafe.Pointer(db)).FopenFlags = flags
	if int32(1)<<(flags&7)&70 == 0 {
		rc = _sqlite3MisuseError(tls, int32(192394))
	} else {
		if zFilename == 0 {
			zFilename = __ccgo_ts + 4381
		}
		rc = _sqlite3ParseUri(tls, zVfs, zFilename, unsafe.Pointer(&flags), unsafe.Pointer(db), unsafe.Pointer(&zOpen), unsafe.Pointer(&zErrMsg))
	}
	if rc != SQLITE_OK {
		if rc == 7 {
			_sqlite3OomFault(tls, db)
		}
		if zErrMsg != 0 {
			v2 = __ccgo_ts + 3982
		} else {
			v2 = uintptr(0)
		}
		_sqlite3ErrorWithMsg(tls, db, rc, v2, libc.VaList(bp+8, zErrMsg))
		Xsqlite3_free(tls, zErrMsg)
		goto opendb_out
	}
	rc = _sqlite3BtreeOpen(tls, (*Tsqlite3)(unsafe.Pointer(db)).FpVfs, zOpen, db, unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb+8), 0, int32(flags|256))
	if rc != SQLITE_OK {
		if rc == int32(3082) {
			rc = int32(SQLITE_NOMEM)
		}
		_sqlite3Error(tls, db, rc)
		goto opendb_out
	}
	_sqlite3BtreeEnter(tls, (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb))).FpBt)
	(*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb))).FpSchema = _sqlite3SchemaGet(tls, db, (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb))).FpBt)
	if !((*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed != 0) {
		_sqlite3SetTextEncoding(tls, db, (*TSchema)(unsafe.Pointer((*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb))).FpSchema)).Fenc)
	}
	_sqlite3BtreeLeave(tls, (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb))).FpBt)
	(*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + 1*32))).FpSchema = _sqlite3SchemaGet(tls, db, uintptr(0))
	(*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb))).FzDbSName = __ccgo_ts + 6890
	(*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb))).Fsafety_level = uint8(3)
	(*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + 1*32))).FzDbSName = __ccgo_ts + 25430
	(*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + 1*32))).Fsafety_level = uint8(PAGER_SYNCHRONOUS_OFF)
	(*Tsqlite3)(unsafe.Pointer(db)).FeOpenState = uint8(SQLITE_STATE_OPEN)
	if (*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed != 0 {
		goto opendb_out
	}
	_sqlite3Error(tls, db, SQLITE_OK)
	_sqlite3RegisterPerConnectionBuiltinFunctions(tls, db)
	rc = Xsqlite3_errcode(tls, db)
	i = 0
	for {
		if !(rc == SQLITE_OK && i < int32(uint64(40)/uint64(8))) {
			break
		}
		rc = (*(*func(*libc.TLS, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{_sqlite3BuiltinExtensions[i]})))(tls, db)
		goto _3
	_3:
		;
		i = i + 1
	}
	if rc == SQLITE_OK {
		_sqlite3AutoLoadExtensions(tls, db)
		rc = Xsqlite3_errcode(tls, db)
		if rc != SQLITE_OK {
			goto opendb_out
		}
	}
	if rc != 0 {
		_sqlite3Error(tls, db, rc)
	}
	_setupLookaside(tls, db, uintptr(0), _sqlite3Config.FszLookaside, _sqlite3Config.FnLookaside)
	Xsqlite3_wal_autocheckpoint(tls, db, int32(SQLITE_DEFAULT_WAL_AUTOCHECKPOINT))
	goto opendb_out
opendb_out:
	;
	if db != 0 {
		Xsqlite3_mutex_leave(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	}
	rc = Xsqlite3_errcode(tls, db)
	if rc&255 == 7 {
		Xsqlite3_close(tls, db)
		db = uintptr(0)
	} else {
		if rc != SQLITE_OK {
			(*Tsqlite3)(unsafe.Pointer(db)).FeOpenState = uint8(SQLITE_STATE_SICK)
		}
	}
	*(*uintptr)(ppDb) = db
	Xsqlite3_free_filename(tls, zOpen)
	return rc
}

func _pager_playback(tls *libc.TLS, pPager uintptr, isHot int32) (r int32) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var mxPg TPgno
	var nPlayback, needPagerReset, rc int32
	var nRec, savedPageSize, u Tu32
	var pVfs, zSuper uintptr
	var _ int32
	var _ Ti64
	pVfs = (*TPager)(unsafe.Pointer(pPager)).FpVfs
	mxPg = uint32(0)
	*(*int32)(unsafe.Pointer(bp + 8)) = int32(1)
	zSuper = uintptr(0)
	nPlayback = 0
	savedPageSize = uint32((*TPager)(unsafe.Pointer(pPager)).FpageSize)
	rc = _sqlite3OsFileSize(tls, (*TPager)(unsafe.Pointer(pPager)).Fjfd, bp)
	if rc != SQLITE_OK {
		goto end_playback
	}
	rc = _readSuperJournal(tls, (*TPager)(unsafe.Pointer(pPager)).Fjfd, uint64(int64(1)+int64((*Tsqlite3_vfs)(unsafe.Pointer((*TPager)(unsafe.Pointer(pPager)).FpVfs)).FmxPathname)), unsafe.Pointer(&zSuper))
	if rc == SQLITE_OK && zSuper != 0 {
		rc = _sqlite3OsAccess(tls, pVfs, zSuper, SQLITE_ACCESS_EXISTS, bp+8)
	}
	if rc != SQLITE_OK || !(*(*int32)(unsafe.Pointer(bp + 8)) != 0) {
		goto end_playback
	}
	(*TPager)(unsafe.Pointer(pPager)).FjournalOff = 0
	needPagerReset = isHot
	for int32(1) != 0 {
		rc = _readJournalHdr(tls, pPager, isHot, *(*Ti64)(unsafe.Pointer(bp)), unsafe.Pointer(&nRec), unsafe.Pointer(&mxPg))
		if rc != SQLITE_OK {
			if rc == 101 {
				rc = SQLITE_OK
			}
			goto end_playback
		}
		if nRec == 4294967295 {
			nRec = uint32(int32((*(*Ti64)(unsafe.Pointer(bp)) - int64((*TPager)(unsafe.Pointer(pPager)).FsectorSize)) / ((*TPager)(unsafe.Pointer(pPager)).FpageSize + int64(8))))
		}
		if nRec == 0 && !(isHot != 0) && (*TPager)(unsafe.Pointer(pPager)).FjournalHdr+int64((*TPager)(unsafe.Pointer(pPager)).FsectorSize) == (*TPager)(unsafe.Pointer(pPager)).FjournalOff {
			nRec = uint32(int32((*(*Ti64)(unsafe.Pointer(bp)) - (*TPager)(unsafe.Pointer(pPager)).FjournalOff) / ((*TPager)(unsafe.Pointer(pPager)).FpageSize + int64(8))))
		}
		if (*TPager)(unsafe.Pointer(pPager)).FjournalOff == int64((*TPager)(unsafe.Pointer(pPager)).FsectorSize) {
			rc = _pager_truncate(tls, pPager, mxPg)
			if rc != SQLITE_OK {
				goto end_playback
			}
			(*TPager)(unsafe.Pointer(pPager)).FdbSize = mxPg
			if (*TPager)(unsafe.Pointer(pPager)).FmxPgno < mxPg {
				(*TPager)(unsafe.Pointer(pPager)).FmxPgno = mxPg
			}
		}
		u = uint32(0)
		for {
			if !(u < nRec) {
				break
			}
			if needPagerReset != 0 {
				_pager_reset(tls, pPager)
				needPagerReset = 0
			}
			rc = _pager_playback_one_page(tls, pPager, unsafe.Pointer(pPager+96), uintptr(0), int32(1), 0)
			if rc == SQLITE_OK {
				nPlayback = nPlayback + 1
			} else {
				if rc == 101 {
					(*TPager)(unsafe.Pointer(pPager)).FjournalOff = *(*Ti64)(unsafe.Pointer(bp))
					break
				} else {
					if rc == int32(522) {
						rc = SQLITE_OK
						goto end_playback
					} else {
						goto end_playback
					}
				}
			}
			goto _1
		_1:
			;
			u = u + 1
		}
	}
	goto end_playback
end_playback:
	;
	if rc == SQLITE_OK {
		rc = _sqlite3PagerSetPagesize(tls, pPager, unsafe.Pointer(&savedPageSize), -int32(1))
	}
	(*TPager)(unsafe.Pointer(pPager)).FchangeCountDone = (*TPager)(unsafe.Pointer(pPager)).FtempFile
	if rc == SQLITE_OK && (int32((*TPager)(unsafe.Pointer(pPager)).FeState) >= 4 || int32((*TPager)(unsafe.Pointer(pPager)).FeState) == PAGER_OPEN) {
		rc = _sqlite3PagerSync(tls, pPager, uintptr(0))
	}
	if rc == SQLITE_OK {
		rc = _pager_end_transaction(tls, pPager, libc.BoolInt32(zSuper != 0), 0)
	}
	if rc == SQLITE_OK && zSuper != 0 && *(*int32)(unsafe.Pointer(bp + 8)) != 0 {
		rc = _pager_delsuper(tls, pPager, zSuper)
	}
	if isHot != 0 && nPlayback != 0 {
		Xsqlite3_log(tls, int32(539), __ccgo_ts+4242, libc.VaList(bp+24, nPlayback, (*TPager)(unsafe.Pointer(pPager)).FzJournal))
	}
	_freeSuperJournal(tls, zSuper)
	_setSectorSize(tls, pPager)
	return rc
}

func _sqlite3AutoLoadExtensions(tls *libc.TLS, db uintptr) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var go1, rc, v2 int32
	var i Tu32
	var mutex, pThunk uintptr
	var xInit Tsqlite3_loadext_entry
	var v3 bool
	var _ uintptr
	go1 = int32(1)
	if _sqlite3Autoext.FnExt == 0 {
		return
	}
	i = uint32(0)
	for {
		if !(go1 != 0) {
			break
		}
		mutex = _sqlite3MutexAlloc(tls, int32(SQLITE_MUTEX_STATIC_MAIN))
		pThunk = uintptr(unsafe.Pointer(&_sqlite3Apis))
		Xsqlite3_mutex_enter(tls, mutex)
		if i >= _sqlite3Autoext.FnExt {
			xInit = uintptr(0)
			go1 = 0
		} else {
			xInit = *(*uintptr)(unsafe.Pointer(_sqlite3Autoext.FaExt + uintptr(i)*8))
		}
		Xsqlite3_mutex_leave(tls, mutex)
		*(*uintptr)(unsafe.Pointer(bp)) = uintptr(0)
		if v3 = xInit != 0; v3 {
			v2 = (*(*func(*libc.TLS, uintptr, uintptr, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{xInit})))(tls, db, bp, pThunk)
			rc = v2
		}
		if v3 && v2 != 0 {
			_sqlite3ErrorWithMsg(tls, db, rc, __ccgo_ts+17854, libc.VaList(bp+16, *(*uintptr)(unsafe.Pointer(bp))))
			go1 = 0
		}
		Xsqlite3_free(tls, *(*uintptr)(unsafe.Pointer(bp)))
		goto _1
	_1:
		;
		i = i + 1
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
			if i == 0 && 0 == Xsqlite3_stricmp(tls, __ccgo_ts+6890, zName) {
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

func _sqlite3OpenTempDatabase(tls *libc.TLS, pParse unsafe.Pointer) (r int32) {
	var db, pBt uintptr
	var rc int32
	db = *(*uintptr)(pParse)
	if (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + 1*32))).FpBt == 0 && !(*(*Tu8)(unsafe.Add(pParse, 329)) != 0) {
		rc = _sqlite3BtreeOpen(tls, (*Tsqlite3)(unsafe.Pointer(db)).FpVfs, uintptr(0), db, unsafe.Pointer(&pBt), 0, _flags)
		if rc != SQLITE_OK {
			_sqlite3ErrorMsg(tls, pParse, __ccgo_ts+16246, 0)
			*(*int32)(unsafe.Add(pParse, 24)) = rc
			return int32(1)
		}
		(*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + 1*32))).FpBt = pBt
		if int32(SQLITE_NOMEM) == _sqlite3BtreeSetPageSize(tls, pBt, (*Tsqlite3)(unsafe.Pointer(db)).FnextPagesize, 0, 0) {
			_sqlite3OomFault(tls, db)
			return int32(1)
		}
	}
	return 0
}

func _pagerAcquireMapPage(tls *libc.TLS, pPager uintptr, pgno TPgno, pData uintptr, ppPage unsafe.Pointer) (r int32) {
	var p, v1 uintptr
	if (*TPager)(unsafe.Pointer(pPager)).FpMmapFreelist != 0 {
		v1 = (*TPager)(unsafe.Pointer(pPager)).FpMmapFreelist
		p = v1
		*(*uintptr)(ppPage) = v1
		(*TPager)(unsafe.Pointer(pPager)).FpMmapFreelist = (*TPgHdr)(unsafe.Pointer(p)).FpDirty
		(*TPgHdr)(unsafe.Pointer(p)).FpDirty = uintptr(0)
		*(*[8]byte)(unsafe.Pointer((*TPgHdr)(unsafe.Pointer(p)).FpExtra)) = [8]byte{}
	} else {
		v1 = _sqlite3MallocZero(tls, uint64(80)+uint64((*TPager)(unsafe.Pointer(pPager)).FnExtra))
		p = v1
		*(*uintptr)(ppPage) = v1
		if p == 0 {
			_sqlite3OsUnfetch(tls, (*TPager)(unsafe.Pointer(pPager)).Ffd, int64(pgno-uint32(1))*(*TPager)(unsafe.Pointer(pPager)).FpageSize, pData)
			return int32(SQLITE_NOMEM)
		}
		(*TPgHdr)(unsafe.Pointer(p)).FpExtra = p + 1*80
		(*TPgHdr)(unsafe.Pointer(p)).Fflags = uint16(PGHDR_MMAP)
		(*TPgHdr)(unsafe.Pointer(p)).FnRef = int64(1)
		(*TPgHdr)(unsafe.Pointer(p)).FpPager = pPager
	}
	(*TPgHdr)(unsafe.Pointer(p)).Fpgno = pgno
	(*TPgHdr)(unsafe.Pointer(p)).FpData = pData
	(*TPager)(unsafe.Pointer(pPager)).FnMmapOut = (*TPager)(unsafe.Pointer(pPager)).FnMmapOut + 1
	return SQLITE_OK
}

func _getPageMMap(tls *libc.TLS, pPager uintptr, pgno TPgno, ppPage uintptr, flags int32) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var bMmapOk, rc int32
	var pPg uintptr
	var _ Tu32
	var _ uintptr
	rc = SQLITE_OK
	pPg = uintptr(0)
	*(*Tu32)(unsafe.Pointer(bp)) = uint32(0)
	bMmapOk = libc.BoolInt32(pgno > 1 && (int32((*TPager)(unsafe.Pointer(pPager)).FeState) == 1 || flags&2 != 0))
	if pgno <= 1 && pgno == 0 {
		return _sqlite3CorruptError(tls, int32(64841))
	}
	if bMmapOk != 0 && (*TPager)(unsafe.Pointer(pPager)).FpWal != 0 {
		rc = _sqlite3WalFindFrame(tls, (*TPager)(unsafe.Pointer(pPager)).FpWal, pgno, bp)
		if rc != SQLITE_OK {
			*(*uintptr)(unsafe.Pointer(ppPage)) = uintptr(0)
			return rc
		}
	}
	if bMmapOk != 0 && *(*Tu32)(unsafe.Pointer(bp)) == 0 {
		*(*uintptr)(unsafe.Pointer(bp + 8)) = uintptr(0)
		rc = _sqlite3OsFetch(tls, (*TPager)(unsafe.Pointer(pPager)).Ffd, int64(pgno-uint32(1))*(*TPager)(unsafe.Pointer(pPager)).FpageSize, int32((*TPager)(unsafe.Pointer(pPager)).FpageSize), bp+8)
		if rc == SQLITE_OK && *(*uintptr)(unsafe.Pointer(bp + 8)) != 0 {
			if int32((*TPager)(unsafe.Pointer(pPager)).FeState) > 1 || (*TPager)(unsafe.Pointer(pPager)).FtempFile != 0 {
				pPg = _sqlite3PagerLookup(tls, pPager, pgno)
			}
			if pPg == 0 {
				rc = _pagerAcquireMapPage(tls, pPager, pgno, *(*uintptr)(unsafe.Pointer(bp + 8)), unsafe.Pointer(&pPg))
			} else {
				_sqlite3OsUnfetch(tls, (*TPager)(unsafe.Pointer(pPager)).Ffd, int64(pgno-uint32(1))*(*TPager)(unsafe.Pointer(pPager)).FpageSize, *(*uintptr)(unsafe.Pointer(bp + 8)))
			}
			if pPg != 0 {
				*(*uintptr)(unsafe.Pointer(ppPage)) = pPg
				return SQLITE_OK
			}
		}
		if rc != SQLITE_OK {
			*(*uintptr)(unsafe.Pointer(ppPage)) = uintptr(0)
			return rc
		}
	}
	return _getPageNormal(tls, pPager, pgno, ppPage, flags)
}

func _actionName(tls *libc.TLS, action Tu8) (r uintptr) {
	var zName uintptr
	switch int32(action) {
	case int32(OE_SetNull):
		zName = __ccgo_ts + 19215
	case int32(OE_SetDflt):
		zName = __ccgo_ts + 19224
	case int32(OE_Cascade):
		zName = __ccgo_ts + 19236
	case int32(OE_Restrict):
		zName = __ccgo_ts + 19244
	default:
		zName = __ccgo_ts + 19253
		break
	}
	return zName
}

func _checkReadTransaction(tls *libc.TLS, db uintptr, p uintptr) (r int32) {
	if _sqlite3BtreeTxnState(tls, p) != SQLITE_TXN_NONE {
		_sqlite3ErrorWithMsg(tls, db, int32(SQLITE_ERROR), __ccgo_ts+5231, 0)
		return int32(SQLITE_ERROR)
	}
	return SQLITE_OK
}

func _jsonEachMalformedInput(tls *libc.TLS, cur uintptr) (r int32) {
	var v1 int32
	Xsqlite3_free(tls, (*Tsqlite3_vtab)(unsafe.Pointer((*Tsqlite3_vtab_cursor)(unsafe.Pointer(cur)).FpVtab)).FzErrMsg)
	(*Tsqlite3_vtab)(unsafe.Pointer((*Tsqlite3_vtab_cursor)(unsafe.Pointer(cur)).FpVtab)).FzErrMsg = Xsqlite3_mprintf(tls, __ccgo_ts+26645, 0)
	_jsonEachCursorReset(tls, cur)
	if (*Tsqlite3_vtab)(unsafe.Pointer((*Tsqlite3_vtab_cursor)(unsafe.Pointer(cur)).FpVtab)).FzErrMsg != 0 {
		v1 = int32(SQLITE_ERROR)
	} else {
		v1 = int32(SQLITE_NOMEM)
	}
	return v1
}

func _jsonbValidityCheck(tls *libc.TLS, pParse unsafe.Pointer, i Tu32, iEnd Tu32, iDepth Tu32) (r Tu32) {
	tls.Alloc(16)
	defer tls.Free(16)
	var c, cnt, j, k, n, sub, sub1, sz, szC Tu32
	var seen, x Tu8
	var z uintptr
	var v1 uint32
	if iDepth > 1000 {
		return i + 1
	}
	sz = uint32(0)
	n = _jsonbPayloadSize(tls, pParse, i, unsafe.Pointer(&sz))
	if n == 0 {
		return i + 1
	}
	if i+n+sz != iEnd {
		return i + 1
	}
	z = *(*uintptr)(pParse)
	x = uint8(int32(*(*Tu8)(unsafe.Pointer(z + uintptr(i)))) & 15)
	switch int32(x) {
	case JSONB_NULL:
		fallthrough
	case int32(JSONB_TRUE):
		fallthrough
	case int32(JSONB_FALSE):
		if n+sz == 1 {
			v1 = uint32(0)
		} else {
			v1 = i + 1
		}
		return v1
	case int32(JSONB_INT):
		if sz < 1 {
			return i + 1
		}
		j = i + n
		if int32(*(*Tu8)(unsafe.Pointer(z + uintptr(j)))) == 45 {
			j = j + 1
			if sz < 2 {
				return i + 1
			}
		}
		k = i + n + sz
		for j < k {
			if int32(_sqlite3CtypeMap[*(*Tu8)(unsafe.Pointer(z + uintptr(j)))])&4 != 0 {
				j = j + 1
			} else {
				return j + 1
			}
		}
		return uint32(0)
	case int32(JSONB_INT5):
		if sz < 3 {
			return i + 1
		}
		j = i + n
		if int32(*(*Tu8)(unsafe.Pointer(z + uintptr(j)))) == 45 {
			if sz < 4 {
				return i + 1
			}
			j = j + 1
		}
		if int32(*(*Tu8)(unsafe.Pointer(z + uintptr(j)))) != 48 {
			return i + 1
		}
		if int32(*(*Tu8)(unsafe.Pointer(z + uintptr(j+1)))) != 120 && int32(*(*Tu8)(unsafe.Pointer(z + uintptr(j+1)))) != 88 {
			return j + 2
		}
		j = j + 2
		k = i + n + sz
		for j < k {
			if int32(_sqlite3CtypeMap[*(*Tu8)(unsafe.Pointer(z + uintptr(j)))])&8 != 0 {
				j = j + 1
			} else {
				return j + 1
			}
		}
		return uint32(0)
	case int32(JSONB_FLOAT):
		fallthrough
	case int32(JSONB_FLOAT5):
		seen = uint8(0)
		if sz < 2 {
			return i + 1
		}
		j = i + n
		k = j + sz
		if int32(*(*Tu8)(unsafe.Pointer(z + uintptr(j)))) == 45 {
			j = j + 1
			if sz < 3 {
				return i + 1
			}
		}
		if int32(*(*Tu8)(unsafe.Pointer(z + uintptr(j)))) == 46 {
			if int32(x) == 5 {
				return j + 1
			}
			if !(int32(_sqlite3CtypeMap[*(*Tu8)(unsafe.Pointer(z + uintptr(j+1)))])&int32(4) != 0) {
				return j + 1
			}
			j = j + 2
			seen = uint8(1)
		} else {
			if int32(*(*Tu8)(unsafe.Pointer(z + uintptr(j)))) == 48 && int32(x) == 5 {
				if j+3 > k {
					return j + 1
				}
				if int32(*(*Tu8)(unsafe.Pointer(z + uintptr(j+1)))) != 46 && int32(*(*Tu8)(unsafe.Pointer(z + uintptr(j+1)))) != 101 && int32(*(*Tu8)(unsafe.Pointer(z + uintptr(j+1)))) != 69 {
					return j + 1
				}
				j = j + 1
			}
		}
		for {
			if !(j < k) {
				break
			}
			if int32(_sqlite3CtypeMap[*(*Tu8)(unsafe.Pointer(z + uintptr(j)))])&4 != 0 {
				goto _2
			}
			if int32(*(*Tu8)(unsafe.Pointer(z + uintptr(j)))) == 46 {
				if int32(seen) > 0 {
					return j + 1
				}
				if int32(x) == 5 && (j == k-1 || !(int32(_sqlite3CtypeMap[*(*Tu8)(unsafe.Pointer(z + uintptr(j+1)))])&int32(4) != 0)) {
					return j + 1
				}
				seen = uint8(1)
				goto _2
			}
			if int32(*(*Tu8)(unsafe.Pointer(z + uintptr(j)))) == 101 || int32(*(*Tu8)(unsafe.Pointer(z + uintptr(j)))) == 69 {
				if int32(seen) == 2 {
					return j + 1
				}
				if j == k-1 {
					return j + 1
				}
				if int32(*(*Tu8)(unsafe.Pointer(z + uintptr(j+1)))) == 43 || int32(*(*Tu8)(unsafe.Pointer(z + uintptr(j+1)))) == 45 {
					j = j + 1
					if j == k-1 {
						return j + 1
					}
				}
				seen = uint8(2)
				goto _2
			}
			return j + 1
			goto _2
		_2:
			;
			j = j + 1
		}
		if int32(seen) == 0 {
			return i + 1
		}
		return uint32(0)
	case int32(JSONB_TEXT):
		j = i + n
		k = j + sz
		for j < k {
			if !(_jsonIsOk[*(*Tu8)(unsafe.Pointer(z + uintptr(j)))] != 0) && int32(*(*Tu8)(unsafe.Pointer(z + uintptr(j)))) != 39 {
				return j + 1
			}
			j = j + 1
		}
		return uint32(0)
	case int32(JSONB_TEXTJ):
		fallthrough
	case int32(JSONB_TEXT5):
		j = i + n
		k = j + sz
		for j < k {
			if !(_jsonIsOk[*(*Tu8)(unsafe.Pointer(z + uintptr(j)))] != 0) && int32(*(*Tu8)(unsafe.Pointer(z + uintptr(j)))) != 39 {
				if int32(*(*Tu8)(unsafe.Pointer(z + uintptr(j)))) == 34 {
					if int32(x) == 8 {
						return j + 1
					}
				} else {
					if int32(*(*Tu8)(unsafe.Pointer(z + uintptr(j)))) <= 31 {
						if int32(x) == 8 {
							return j + 1
						}
					} else {
						if int32(*(*Tu8)(unsafe.Pointer(z + uintptr(j)))) != 92 || j+1 >= k {
							return j + 1
						} else {
							if libc.Xstrchr(tls, __ccgo_ts+26734, int32(*(*Tu8)(unsafe.Pointer(z + uintptr(j+1))))) != 0 {
								j = j + 1
							} else {
								if int32(*(*Tu8)(unsafe.Pointer(z + uintptr(j+1)))) == 117 {
									if j+5 >= k {
										return j + 1
									}
									if !(_jsonIs4Hex(tls, z+uintptr(j+2)) != 0) {
										return j + 1
									}
									j = j + 1
								} else {
									if int32(x) != 9 {
										return j + 1
									} else {
										c = uint32(0)
										szC = _jsonUnescapeOneChar(tls, z+uintptr(j), k-j, unsafe.Pointer(&c))
										if c == 629145 {
											return j + 1
										}
										j = j + (szC - 1)
									}
								}
							}
						}
					}
				}
			}
			j = j + 1
		}
		return uint32(0)
	case int32(JSONB_TEXTRAW):
		return uint32(0)
	case int32(JSONB_ARRAY):
		j = i + n
		k = j + sz
		for j < k {
			sz = uint32(0)
			n = _jsonbPayloadSize(tls, pParse, j, unsafe.Pointer(&sz))
			if n == 0 {
				return j + 1
			}
			if j+n+sz > k {
				return j + 1
			}
			sub = _jsonbValidityCheck(tls, pParse, j, j+n+sz, iDepth+1)
			if sub != 0 {
				return sub
			}
			j = j + (n + sz)
		}
		return uint32(0)
	case int32(JSONB_OBJECT):
		cnt = uint32(0)
		j = i + n
		k = j + sz
		for j < k {
			sz = uint32(0)
			n = _jsonbPayloadSize(tls, pParse, j, unsafe.Pointer(&sz))
			if n == 0 {
				return j + 1
			}
			if j+n+sz > k {
				return j + 1
			}
			if cnt&1 == 0 {
				x = uint8(int32(*(*Tu8)(unsafe.Pointer(z + uintptr(j)))) & 15)
				if int32(x) < 7 || int32(x) > 10 {
					return j + 1
				}
			}
			sub1 = _jsonbValidityCheck(tls, pParse, j, j+n+sz, iDepth+1)
			if sub1 != 0 {
				return sub1
			}
			cnt = cnt + 1
			j = j + (n + sz)
		}
		if cnt&1 != 0 {
			return j + 1
		}
		return uint32(0)
	default:
		return i + 1
	}
	return r
}

func _sqlite3CantopenError(tls *libc.TLS, lineno int32) (r int32) {
	return _sqlite3ReportError(tls, int32(SQLITE_CANTOPEN), lineno, __ccgo_ts+26489)
}

func _sqlite3CorruptError(tls *libc.TLS, lineno int32) (r int32) {
	return _sqlite3ReportError(tls, int32(SQLITE_CORRUPT), lineno, __ccgo_ts+26462)
}

func _sqlite3MisuseError(tls *libc.TLS, lineno int32) (r int32) {
	return _sqlite3ReportError(tls, int32(SQLITE_MISUSE), lineno, __ccgo_ts+26482)
}

func _sqlite3RegisterPerConnectionBuiltinFunctions(tls *libc.TLS, db uintptr) {
	var rc int32
	rc = Xsqlite3_overload_function(tls, db, __ccgo_ts+16712, int32(2))
	if rc == 7 {
		_sqlite3OomFault(tls, db)
	}
}

type TExpr = struct {
	Fop      Tu8
	FaffExpr uint8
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

type TJsonString = struct {
	FpCtx    uintptr
	FzBuf    uintptr
	FnAlloc  Tu64
	FnUsed   Tu64
	FbStatic Tu8
	FeErr    Tu8
	FzSpace  [100]uint8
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
	FdbFileVers        [16]uint8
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

func _exprListIsNoAffinity(tls *libc.TLS, pParse uintptr, pRow uintptr) (r int32) {
	var ii int32
	var pExpr uintptr
	if _sqlite3ExprListIsConstant(tls, pParse, pRow, 0) == 0 {
		return 0
	}
	ii = 0
	for {
		if !(ii < (*TExprList)(unsafe.Pointer(pRow)).FnExpr) {
			break
		}
		pExpr = (*(*TExprList_item)(unsafe.Pointer(pRow + 8 + uintptr(ii)*32))).FpExpr
		if 0 != int32(_sqlite3ExprAffinity(tls, pExpr)) {
			return 0
		}
		goto _1
	_1:
		;
		ii = ii + 1
	}
	return int32(1)
}

func _jsonAppendString(tls *libc.TLS, p uintptr, zIn uintptr, N Tu32) {
	var c Tu8
	var k Tu32
	var z, v2 uintptr
	var v1 Tu64
	z = zIn
	if z == 0 {
		return
	}
	if uint64(N)+(*TJsonString)(unsafe.Pointer(p)).FnUsed+2 >= (*TJsonString)(unsafe.Pointer(p)).FnAlloc && _jsonStringGrow(tls, p, N+2) != 0 {
		return
	}
	v2 = p + 24
	v1 = *(*Tu64)(unsafe.Pointer(v2))
	*(*Tu64)(unsafe.Pointer(v2)) = *(*Tu64)(unsafe.Pointer(v2)) + 1
	*(*uint8)(unsafe.Pointer((*TJsonString)(unsafe.Pointer(p)).FzBuf + uintptr(v1))) = uint8('"')
	for int32(1) != 0 {
		k = uint32(0)
		for int32(1) != 0 {
			if k+3 >= N {
				for k < N && _jsonIsOk[*(*Tu8)(unsafe.Pointer(z + uintptr(k)))] != 0 {
					k = k + 1
				}
				break
			}
			if !(_jsonIsOk[*(*Tu8)(unsafe.Pointer(z + uintptr(k)))] != 0) {
				break
			}
			if !(_jsonIsOk[*(*Tu8)(unsafe.Pointer(z + uintptr(k+1)))] != 0) {
				k = k + 1
				break
			}
			if !(_jsonIsOk[*(*Tu8)(unsafe.Pointer(z + uintptr(k+2)))] != 0) {
				k = k + 2
				break
			}
			if !(_jsonIsOk[*(*Tu8)(unsafe.Pointer(z + uintptr(k+3)))] != 0) {
				k = k + 3
				break
			} else {
				k = k + 4
			}
		}
		if k >= N {
			if k > 0 {
				libc.Xmemcpy(tls, (*TJsonString)(unsafe.Pointer(p)).FzBuf+uintptr((*TJsonString)(unsafe.Pointer(p)).FnUsed), z, uint64(k))
				*(*Tu64)(unsafe.Pointer(p + 24)) += uint64(k)
			}
			break
		}
		if k > 0 {
			libc.Xmemcpy(tls, (*TJsonString)(unsafe.Pointer(p)).FzBuf+uintptr((*TJsonString)(unsafe.Pointer(p)).FnUsed), z, uint64(k))
			*(*Tu64)(unsafe.Pointer(p + 24)) += uint64(k)
			z = z + uintptr(k)
			N = N - k
		}
		c = *(*Tu8)(unsafe.Pointer(z))
		if int32(c) == 34 || int32(c) == 92 {
			if (*TJsonString)(unsafe.Pointer(p)).FnUsed+uint64(N)+3 > (*TJsonString)(unsafe.Pointer(p)).FnAlloc && _jsonStringGrow(tls, p, N+3) != 0 {
				return
			}
			v2 = p + 24
			v1 = *(*Tu64)(unsafe.Pointer(v2))
			*(*Tu64)(unsafe.Pointer(v2)) = *(*Tu64)(unsafe.Pointer(v2)) + 1
			*(*uint8)(unsafe.Pointer((*TJsonString)(unsafe.Pointer(p)).FzBuf + uintptr(v1))) = uint8('\\')
			v2 = p + 24
			v1 = *(*Tu64)(unsafe.Pointer(v2))
			*(*Tu64)(unsafe.Pointer(v2)) = *(*Tu64)(unsafe.Pointer(v2)) + 1
			*(*uint8)(unsafe.Pointer((*TJsonString)(unsafe.Pointer(p)).FzBuf + uintptr(v1))) = c
		} else {
			if int32(c) == 39 {
				v2 = p + 24
				v1 = *(*Tu64)(unsafe.Pointer(v2))
				*(*Tu64)(unsafe.Pointer(v2)) = *(*Tu64)(unsafe.Pointer(v2)) + 1
				*(*uint8)(unsafe.Pointer((*TJsonString)(unsafe.Pointer(p)).FzBuf + uintptr(v1))) = c
			} else {
				if (*TJsonString)(unsafe.Pointer(p)).FnUsed+uint64(N)+7 > (*TJsonString)(unsafe.Pointer(p)).FnAlloc && _jsonStringGrow(tls, p, N+7) != 0 {
					return
				}
				_jsonAppendControlChar(tls, p, c)
			}
		}
		z = z + 1
		N = N - 1
	}
	v2 = p + 24
	v1 = *(*Tu64)(unsafe.Pointer(v2))
	*(*Tu64)(unsafe.Pointer(v2)) = *(*Tu64)(unsafe.Pointer(v2)) + 1
	*(*uint8)(unsafe.Pointer((*TJsonString)(unsafe.Pointer(p)).FzBuf + uintptr(v1))) = uint8('"')
}

func _jsonArrayFunc(tls *libc.TLS, ctx uintptr, argc int32, argv uintptr) {
	bp := tls.Alloc(144)
	defer tls.Free(144)
	var i int32
	var _ TJsonString
	_jsonStringInit(tls, bp, ctx)
	_jsonAppendChar(tls, bp, uint8('['))
	i = 0
	for {
		if !(i < argc) {
			break
		}
		_jsonAppendSeparator(tls, bp)
		_jsonAppendSqlValue(tls, bp, *(*uintptr)(unsafe.Pointer(argv + uintptr(i)*8)))
		goto _1
	_1:
		;
		i = i + 1
	}
	_jsonAppendChar(tls, bp, uint8(']'))
	_jsonReturnString(tls, bp, uintptr(0), uintptr(0))
	Xsqlite3_result_subtype(tls, ctx, uint32(JSON_SUBTYPE))
}

func _jsonCreateEditSubstructure(tls *libc.TLS, pParse uintptr, pIns uintptr, zTail uintptr) (r Tu32) {
	var rc int32
	var v1 uintptr
	*(*[72]byte)(unsafe.Pointer(pIns)) = [72]byte{}
	(*TJsonParse)(unsafe.Pointer(pIns)).Fdb = (*TJsonParse)(unsafe.Pointer(pParse)).Fdb
	if int32(*(*uint8)(unsafe.Pointer(zTail))) == 0 {
		(*TJsonParse)(unsafe.Pointer(pIns)).FaBlob = (*TJsonParse)(unsafe.Pointer(pParse)).FaIns
		(*TJsonParse)(unsafe.Pointer(pIns)).FnBlob = (*TJsonParse)(unsafe.Pointer(pParse)).FnIns
		rc = 0
	} else {
		(*TJsonParse)(unsafe.Pointer(pIns)).FnBlob = uint32(1)
		(*TJsonParse)(unsafe.Pointer(pIns)).FaBlob = uintptr(unsafe.Pointer(&_emptyObject)) + libc.BoolUintptr(int32(*(*uint8)(unsafe.Pointer(zTail))) == 46)
		(*TJsonParse)(unsafe.Pointer(pIns)).FeEdit = (*TJsonParse)(unsafe.Pointer(pParse)).FeEdit
		(*TJsonParse)(unsafe.Pointer(pIns)).FnIns = (*TJsonParse)(unsafe.Pointer(pParse)).FnIns
		(*TJsonParse)(unsafe.Pointer(pIns)).FaIns = (*TJsonParse)(unsafe.Pointer(pParse)).FaIns
		(*TJsonParse)(unsafe.Pointer(pIns)).FiDepth = uint16(int32((*TJsonParse)(unsafe.Pointer(pParse)).FiDepth) + 1)
		if int32((*TJsonParse)(unsafe.Pointer(pIns)).FiDepth) >= 1000 {
			return uint32(JSON_LOOKUP_TOODEEP)
		}
		rc = int32(_jsonLookupStep(tls, pIns, uint32(0), zTail, uint32(0)))
		(*TJsonParse)(unsafe.Pointer(pParse)).FiDepth = (*TJsonParse)(unsafe.Pointer(pParse)).FiDepth - 1
		v1 = pParse + 47
		*(*Tu8)(unsafe.Pointer(v1)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v1))) | int32((*TJsonParse)(unsafe.Pointer(pIns)).Foom))
	}
	return uint32(rc)
}

func _jsonEachColumn(tls *libc.TLS, cur uintptr, ctx uintptr, iColumn int32) (r int32) {
	var eType Tu8
	var i, i1, i2, j, n, n1 Tu32
	var nBase Tu64
	var p uintptr
	var x Ti64
	p = cur
	switch iColumn {
	case JEACH_KEY:
		if (*TJsonEachCursor)(unsafe.Pointer(p)).FnParent == 0 {
			if (*TJsonEachCursor)(unsafe.Pointer(p)).FnRoot == 1 {
				break
			}
			j = uint32(_jsonEachPathLength(tls, p))
			n = (*TJsonEachCursor)(unsafe.Pointer(p)).FnRoot - j
			if n == 0 {
				break
			} else {
				if int32(*(*uint8)(unsafe.Pointer((*TJsonEachCursor)(unsafe.Pointer(p)).Fpath.FzBuf + uintptr(j)))) == 91 {
					_sqlite3Atoi64(tls, (*TJsonEachCursor)(unsafe.Pointer(p)).Fpath.FzBuf+uintptr(j+1), unsafe.Pointer(&x), int32(n-1), uint8(SQLITE_UTF8))
					Xsqlite3_result_int64(tls, ctx, x)
				} else {
					if int32(*(*uint8)(unsafe.Pointer((*TJsonEachCursor)(unsafe.Pointer(p)).Fpath.FzBuf + uintptr(j+1)))) == 34 {
						Xsqlite3_result_text(tls, ctx, (*TJsonEachCursor)(unsafe.Pointer(p)).Fpath.FzBuf+uintptr(j+2), int32(n-3), uintptr(18446744073709551615))
					} else {
						Xsqlite3_result_text(tls, ctx, (*TJsonEachCursor)(unsafe.Pointer(p)).Fpath.FzBuf+uintptr(j+1), int32(n-1), uintptr(18446744073709551615))
					}
				}
			}
			break
		}
		if int32((*TJsonEachCursor)(unsafe.Pointer(p)).FeType) == 12 {
			_jsonReturnFromBlob(tls, p+192, (*TJsonEachCursor)(unsafe.Pointer(p)).Fi, ctx, int32(1))
		} else {
			Xsqlite3_result_int64(tls, ctx, (*(*TJsonParent)(unsafe.Pointer((*TJsonEachCursor)(unsafe.Pointer(p)).FaParent + uintptr((*TJsonEachCursor)(unsafe.Pointer(p)).FnParent-1)*24))).FiKey)
		}
	case int32(JEACH_VALUE):
		i = uint32(_jsonSkipLabel(tls, p))
		_jsonReturnFromBlob(tls, p+192, i, ctx, int32((*TJsonEachCursor)(unsafe.Pointer(p)).FeMode))
		if int32(*(*Tu8)(unsafe.Pointer((*TJsonEachCursor)(unsafe.Pointer(p)).FsParse.FaBlob + uintptr(i))))&15 >= 11 {
			Xsqlite3_result_subtype(tls, ctx, uint32(JSON_SUBTYPE))
		}
	case int32(JEACH_TYPE):
		i1 = uint32(_jsonSkipLabel(tls, p))
		eType = uint8(int32(*(*Tu8)(unsafe.Pointer((*TJsonEachCursor)(unsafe.Pointer(p)).FsParse.FaBlob + uintptr(i1)))) & 15)
		Xsqlite3_result_text(tls, ctx, _jsonbType[eType], -int32(1), uintptr(0))
	case int32(JEACH_ATOM):
		i2 = uint32(_jsonSkipLabel(tls, p))
		if int32(*(*Tu8)(unsafe.Pointer((*TJsonEachCursor)(unsafe.Pointer(p)).FsParse.FaBlob + uintptr(i2))))&15 < 11 {
			_jsonReturnFromBlob(tls, p+192, i2, ctx, int32(1))
		}
	case int32(JEACH_ID):
		Xsqlite3_result_int64(tls, ctx, int64((*TJsonEachCursor)(unsafe.Pointer(p)).Fi))
	case int32(JEACH_PARENT):
		if (*TJsonEachCursor)(unsafe.Pointer(p)).FnParent > 0 && (*TJsonEachCursor)(unsafe.Pointer(p)).FbRecursive != 0 {
			Xsqlite3_result_int64(tls, ctx, int64((*(*TJsonParent)(unsafe.Pointer((*TJsonEachCursor)(unsafe.Pointer(p)).FaParent + uintptr((*TJsonEachCursor)(unsafe.Pointer(p)).FnParent-1)*24))).FiHead))
		}
	case int32(JEACH_FULLKEY):
		nBase = (*TJsonEachCursor)(unsafe.Pointer(p)).Fpath.FnUsed
		if (*TJsonEachCursor)(unsafe.Pointer(p)).FnParent != 0 {
			_jsonAppendPathName(tls, p)
		}
		Xsqlite3_result_text64(tls, ctx, (*TJsonEachCursor)(unsafe.Pointer(p)).Fpath.FzBuf, (*TJsonEachCursor)(unsafe.Pointer(p)).Fpath.FnUsed, uintptr(18446744073709551615), uint8(SQLITE_UTF8))
		(*TJsonEachCursor)(unsafe.Pointer(p)).Fpath.FnUsed = nBase
	case int32(JEACH_PATH):
		n1 = uint32(_jsonEachPathLength(tls, p))
		Xsqlite3_result_text64(tls, ctx, (*TJsonEachCursor)(unsafe.Pointer(p)).Fpath.FzBuf, uint64(n1), uintptr(18446744073709551615), uint8(SQLITE_UTF8))
	default:
		Xsqlite3_result_text(tls, ctx, (*TJsonEachCursor)(unsafe.Pointer(p)).Fpath.FzBuf, int32((*TJsonEachCursor)(unsafe.Pointer(p)).FnRoot), uintptr(18446744073709551615))
	case int32(JEACH_JSON):
		if (*TJsonEachCursor)(unsafe.Pointer(p)).FsParse.FzJson == 0 {
			Xsqlite3_result_blob(tls, ctx, (*TJsonEachCursor)(unsafe.Pointer(p)).FsParse.FaBlob, int32((*TJsonEachCursor)(unsafe.Pointer(p)).FsParse.FnBlob), uintptr(18446744073709551615))
		} else {
			Xsqlite3_result_text(tls, ctx, (*TJsonEachCursor)(unsafe.Pointer(p)).FsParse.FzJson, -int32(1), uintptr(18446744073709551615))
		}
		break
	}
	return SQLITE_OK
}

func _jsonEachPathLength(tls *libc.TLS, p uintptr) (r int32) {
	var cSaved uint8
	var n, sz, x Tu32
	var z uintptr
	n = uint32((*TJsonEachCursor)(unsafe.Pointer(p)).Fpath.FnUsed)
	z = (*TJsonEachCursor)(unsafe.Pointer(p)).Fpath.FzBuf
	if (*TJsonEachCursor)(unsafe.Pointer(p)).FiRowid == 0 && (*TJsonEachCursor)(unsafe.Pointer(p)).FbRecursive != 0 && n >= 2 {
		for n > 1 {
			n = n - 1
			if int32(*(*uint8)(unsafe.Pointer(z + uintptr(n)))) == 91 || int32(*(*uint8)(unsafe.Pointer(z + uintptr(n)))) == 46 {
				sz = uint32(0)
				cSaved = *(*uint8)(unsafe.Pointer(z + uintptr(n)))
				*(*uint8)(unsafe.Pointer(z + uintptr(n))) = uint8(0)
				x = _jsonLookupStep(tls, p+192, uint32(0), z+1, uint32(0))
				*(*uint8)(unsafe.Pointer(z + uintptr(n))) = cSaved
				if x >= 4294967291 {
					continue
				}
				if x+_jsonbPayloadSize(tls, unsafe.Pointer(p+192), x, unsafe.Pointer(&sz)) == (*TJsonEachCursor)(unsafe.Pointer(p)).Fi {
					break
				}
			}
		}
	}
	return int32(n)
}

func _jsonErrorFunc(tls *libc.TLS, ctx uintptr, argc int32, argv uintptr) {
	bp := tls.Alloc(80)
	defer tls.Free(80)
	var iErrPos Ti64
	var k Tu32
	var _ TJsonParse
	iErrPos = 0
	_ = argc
	*(*[72]byte)(unsafe.Pointer(bp)) = [72]byte{}
	(*(*TJsonParse)(unsafe.Pointer(bp))).Fdb = Xsqlite3_context_db_handle(tls, ctx)
	if _jsonArgIsJsonb(tls, *(*uintptr)(unsafe.Pointer(argv)), unsafe.Pointer(bp)) != 0 {
		iErrPos = int64(_jsonbValidityCheck(tls, unsafe.Pointer(bp), uint32(0), (*(*TJsonParse)(unsafe.Pointer(bp))).FnBlob, uint32(1)))
	} else {
		(*(*TJsonParse)(unsafe.Pointer(bp))).FzJson = Xsqlite3_value_text(tls, *(*uintptr)(unsafe.Pointer(argv)))
		if (*(*TJsonParse)(unsafe.Pointer(bp))).FzJson == 0 {
			return
		}
		(*(*TJsonParse)(unsafe.Pointer(bp))).FnJson = Xsqlite3_value_bytes(tls, *(*uintptr)(unsafe.Pointer(argv)))
		if _jsonConvertTextToBlob(tls, bp, uintptr(0)) != 0 {
			if (*(*TJsonParse)(unsafe.Pointer(bp))).Foom != 0 {
				iErrPos = int64(-int32(1))
			} else {
				k = uint32(0)
				for {
					if !(k < (*(*TJsonParse)(unsafe.Pointer(bp))).FiErr && *(*uint8)(unsafe.Pointer((*(*TJsonParse)(unsafe.Pointer(bp))).FzJson + uintptr(k))) != 0) {
						break
					}
					if int32(*(*uint8)(unsafe.Pointer((*(*TJsonParse)(unsafe.Pointer(bp))).FzJson + uintptr(k))))&192 != 128 {
						iErrPos = iErrPos + 1
					}
					goto _1
				_1:
					;
					k = k + 1
				}
				iErrPos = iErrPos + 1
			}
		}
	}
	_jsonParseReset(tls, unsafe.Pointer(bp))
	if iErrPos < 0 {
		Xsqlite3_result_error_nomem(tls, ctx)
	} else {
		Xsqlite3_result_int64(tls, ctx, iErrPos)
	}
}

func _jsonRemoveFunc(tls *libc.TLS, ctx uintptr, argc int32, argv uintptr) {
	var i, v1 int32
	var p, zPath uintptr
	var rc Tu32
	zPath = uintptr(0)
	if argc < 1 {
		return
	}
	if argc > 1 {
		v1 = int32(JSON_EDITABLE)
	} else {
		v1 = 0
	}
	p = _jsonParseFuncArg(tls, ctx, *(*uintptr)(unsafe.Pointer(argv)), uint32(v1))
	if p == 0 {
		return
	}
	i = int32(1)
	for {
		if !(i < argc) {
			break
		}
		zPath = Xsqlite3_value_text(tls, *(*uintptr)(unsafe.Pointer(argv + uintptr(i)*8)))
		if zPath == 0 {
			goto json_remove_done
		}
		if int32(*(*uint8)(unsafe.Pointer(zPath))) != 36 {
			goto json_remove_patherror
		}
		if int32(*(*uint8)(unsafe.Pointer(zPath + 1))) == 0 {
			goto json_remove_done
		}
		(*TJsonParse)(unsafe.Pointer(p)).FeEdit = uint8(JEDIT_DEL)
		(*TJsonParse)(unsafe.Pointer(p)).Fdelta = 0
		rc = _jsonLookupStep(tls, p, uint32(0), zPath+1, uint32(0))
		if rc >= 4294967291 {
			if rc == 4294967294 {
				goto _2
			} else {
				_jsonBadPathError(tls, ctx, zPath, int32(rc))
			}
			goto json_remove_done
		}
		goto _2
	_2:
		;
		i = i + 1
	}
	_jsonReturnParse(tls, ctx, p)
	_jsonParseFree(tls, p)
	return
	goto json_remove_patherror
json_remove_patherror:
	;
	_jsonBadPathError(tls, ctx, zPath, 0)
	goto json_remove_done
json_remove_done:
	;
	_jsonParseFree(tls, p)
	return
}

func _pager_delsuper(tls *libc.TLS, pPager uintptr, zSuper uintptr) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var bSeen, c, flags, flags1, rc int32
	var pJournal, pSuper, pVfs, zFree, zJournal, zSuperJournal, zSuperPtr uintptr
	var v1, v2, v3 uint8
	var _ int32
	var _ Ti64
	pVfs = (*TPager)(unsafe.Pointer(pPager)).FpVfs
	zSuperJournal = uintptr(0)
	zFree = uintptr(0)
	bSeen = 0
	if _pagerIsSuperJrnlName(tls, zSuper) == 0 {
		return SQLITE_OK
	}
	pSuper = _sqlite3MallocZero(tls, uint64(int64(2)*int64((*Tsqlite3_vfs)(unsafe.Pointer(pVfs)).FszOsFile)))
	if !(pSuper != 0) {
		rc = int32(SQLITE_NOMEM)
		pJournal = uintptr(0)
	} else {
		flags = int32(16385)
		rc = _sqlite3OsOpen(tls, pVfs, zSuper, pSuper, flags, uintptr(0))
		pJournal = pSuper + uintptr((*Tsqlite3_vfs)(unsafe.Pointer(pVfs)).FszOsFile)
	}
	if rc != SQLITE_OK {
		goto delsuper_out
	}
	rc = _sqlite3OsFileSize(tls, pSuper, bp)
	if rc != SQLITE_OK {
		goto delsuper_out
	}
	zFree = _sqlite3Malloc(tls, uint64(int64(4)+*(*Ti64)(unsafe.Pointer(bp))+2))
	if !(zFree != 0) {
		rc = int32(SQLITE_NOMEM)
		goto delsuper_out
	} else {
	}
	v3 = uint8(0)
	*(*uint8)(unsafe.Pointer(zFree + 3)) = v3
	v2 = v3
	*(*uint8)(unsafe.Pointer(zFree + 2)) = v2
	v1 = v2
	*(*uint8)(unsafe.Pointer(zFree + 1)) = v1
	*(*uint8)(unsafe.Pointer(zFree)) = v1
	zSuperJournal = zFree + 4
	rc = _sqlite3OsRead(tls, pSuper, zSuperJournal, int32(*(*Ti64)(unsafe.Pointer(bp))), 0)
	if rc != SQLITE_OK {
		goto delsuper_out
	}
	*(*uint8)(unsafe.Pointer(zSuperJournal + uintptr(*(*Ti64)(unsafe.Pointer(bp))))) = uint8(0)
	*(*uint8)(unsafe.Pointer(zSuperJournal + uintptr(*(*Ti64)(unsafe.Pointer(bp))+1))) = uint8(0)
	zJournal = zSuperJournal
	for int64(zJournal)-int64(zSuperJournal) < *(*Ti64)(unsafe.Pointer(bp)) {
		if libc.Xstrcmp(tls, zJournal, (*TPager)(unsafe.Pointer(pPager)).FzJournal) == 0 {
			bSeen = int32(1)
		} else {
			rc = _sqlite3OsAccess(tls, pVfs, zJournal, SQLITE_ACCESS_EXISTS, bp+8)
			if rc != SQLITE_OK {
				goto delsuper_out
			}
			if *(*int32)(unsafe.Pointer(bp + 8)) != 0 {
				zSuperPtr = uintptr(0)
				flags1 = int32(16385)
				rc = _sqlite3OsOpen(tls, pVfs, zJournal, pJournal, flags1, uintptr(0))
				if rc != SQLITE_OK {
					goto delsuper_out
				}
				rc = _readSuperJournal(tls, pJournal, uint64(1)+uint64((*Tsqlite3_vfs)(unsafe.Pointer(pVfs)).FmxPathname), unsafe.Pointer(&zSuperPtr))
				_sqlite3OsClose(tls, pJournal)
				if rc != SQLITE_OK {
					goto delsuper_out
				}
				c = libc.BoolInt32(zSuperPtr != 0 && libc.Xstrcmp(tls, zSuperPtr, zSuper) == 0)
				_freeSuperJournal(tls, zSuperPtr)
				if c != 0 {
					goto delsuper_out
				}
			}
		}
		zJournal = zJournal + uintptr(_sqlite3Strlen30(tls, zJournal)+int32(1))
	}
	_sqlite3OsClose(tls, pSuper)
	if bSeen != 0 {
		rc = _sqlite3OsDelete(tls, pVfs, zSuper, 0)
	}
	goto delsuper_out
delsuper_out:
	;
	Xsqlite3_free(tls, zFree)
	if pSuper != 0 {
		_sqlite3OsClose(tls, pSuper)
		Xsqlite3_free(tls, pSuper)
	}
	return rc
}

func _readSuperJournal(tls *libc.TLS, pJrnl uintptr, nSuper Tu64, pzSuper unsafe.Pointer) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var cksum, len1, u Tu32
	var rc, v1, v2, v4, v6 int32
	var zOut uintptr
	var v3, v5, v7 bool
	var _ [8]uint8
	var _ Ti64
	zOut = uintptr(0)
	*(*uintptr)(pzSuper) = uintptr(0)
	v1 = _sqlite3OsFileSize(tls, pJrnl, bp)
	rc = v1
	if v3 = SQLITE_OK != v1 || *(*Ti64)(unsafe.Pointer(bp)) < 16; !v3 {
		v2 = _read32bits(tls, pJrnl, *(*Ti64)(unsafe.Pointer(bp))-16, unsafe.Pointer(&len1))
		rc = v2
	}
	if v5 = v3 || SQLITE_OK != v2 || uint64(len1) >= nSuper || int64(len1) > *(*Ti64)(unsafe.Pointer(bp))-16 || len1 == 0; !v5 {
		v4 = _read32bits(tls, pJrnl, *(*Ti64)(unsafe.Pointer(bp))-12, unsafe.Pointer(&cksum))
		rc = v4
	}
	if v7 = v5 || SQLITE_OK != v4; !v7 {
		v6 = _sqlite3OsRead(tls, pJrnl, bp+8, int32(8), *(*Ti64)(unsafe.Pointer(bp))-8)
		rc = v6
	}
	if v7 || SQLITE_OK != v6 {
		return rc
	}
	zOut = _sqlite3MallocZero(tls, uint64(uint32(4)+len1+2))
	if !(zOut != 0) {
		if libc.Xmemcmp(tls, bp+8, uintptr(unsafe.Pointer(&_aJournalMagic)), uint64(8)) != 0 {
			v1 = SQLITE_OK
		} else {
			v1 = int32(SQLITE_NOMEM)
		}
		rc = v1
	} else {
		zOut = zOut + 4
		v1 = _sqlite3OsRead(tls, pJrnl, zOut, int32(len1), *(*Ti64)(unsafe.Pointer(bp))-16-int64(len1))
		rc = v1
		if SQLITE_OK == v1 {
			u = uint32(0)
			for {
				if !(u < len1) {
					break
				}
				cksum = cksum - uint32(*(*uint8)(unsafe.Pointer(zOut + uintptr(u))))
				goto _10
			_10:
				;
				u = u + 1
			}
		}
		if rc != SQLITE_OK || !(_pagerIsSuperJrnlName(tls, zOut) != 0) || cksum != 0 || libc.Xmemcmp(tls, bp+8, uintptr(unsafe.Pointer(&_aJournalMagic)), uint64(8)) != 0 {
			_freeSuperJournal(tls, zOut)
			zOut = uintptr(0)
		}
	}
	*(*uintptr)(pzSuper) = zOut
	return rc
}

type TNanInfName = struct {
	Fc1     uint8
	Fc2     uint8
	Fn      uint8
	FeType  uint8
	FnRepl  uint8
	FzMatch uintptr
	FzRepl  uintptr
}

func Xsqlite3_vsnprintf(tls *libc.TLS, n int32, zBuf uintptr, zFormat uintptr, ap Tva_list) (r uintptr) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var _ TStrAccum
	if n <= 0 {
		return zBuf
	}
	_sqlite3StrAccumInit(tls, unsafe.Pointer(bp), uintptr(0), zBuf, n, 0)
	Xsqlite3_str_vappendf(tls, bp, zFormat, ap)
	*(*uint8)(unsafe.Pointer(zBuf + uintptr((*(*TStrAccum)(unsafe.Pointer(bp))).FnChar))) = uint8(0)
	return zBuf
}

func _fts5ConfigSkipWhitespace(tls *libc.TLS, pIn uintptr) (r uintptr) {
	var p uintptr
	p = pIn
	if p != 0 {
		for _fts5_iswhitespace(tls, *(*uint8)(unsafe.Pointer(p))) != 0 {
			p = p + 1
		}
	}
	return p
}

func _fts5_iswhitespace(tls *libc.TLS, x uint8) (r int32) {
	return libc.BoolInt32(int32(x) == 32)
}

func _json5Whitespace(tls *libc.TLS, zIn uintptr) (r int32) {
	var c, v3 uint8
	var c1 Tu8
	var j, j1, n int32
	var z uintptr
	n = 0
	z = zIn
	for int32(1) != 0 {
		switch int32(*(*Tu8)(unsafe.Pointer(z + uintptr(n)))) {
		case int32(0x09):
			fallthrough
		case int32(0x0a):
			fallthrough
		case int32(0x0b):
			fallthrough
		case int32(0x0c):
			fallthrough
		case int32(0x0d):
			fallthrough
		case int32(0x20):
			n = n + 1
		case int32('/'):
			if int32(*(*Tu8)(unsafe.Pointer(z + uintptr(n+1)))) == 42 && int32(*(*Tu8)(unsafe.Pointer(z + uintptr(n+2)))) != 0 {
				j = n + 3
				for {
					if !(int32(*(*Tu8)(unsafe.Pointer(z + uintptr(j)))) != 47 || int32(*(*Tu8)(unsafe.Pointer(z + uintptr(j-1)))) != 42) {
						break
					}
					if int32(*(*Tu8)(unsafe.Pointer(z + uintptr(j)))) == 0 {
						goto whitespace_done
					}
					goto _1
				_1:
					;
					j = j + 1
				}
				n = j + 1
				break
			} else {
				if int32(*(*Tu8)(unsafe.Pointer(z + uintptr(n+1)))) == 47 {
					j1 = n + 2
					for {
						v3 = *(*Tu8)(unsafe.Pointer(z + uintptr(j1)))
						c = v3
						if !(int32(v3) != 0) {
							break
						}
						if int32(c) == 10 || int32(c) == 13 {
							break
						}
						if int32(0xe2) == int32(c) && int32(0x80) == int32(*(*Tu8)(unsafe.Pointer(z + uintptr(j1+1)))) && (int32(0xa8) == int32(*(*Tu8)(unsafe.Pointer(z + uintptr(j1+2)))) || int32(0xa9) == int32(*(*Tu8)(unsafe.Pointer(z + uintptr(j1+2))))) {
							j1 = j1 + 2
							break
						}
						goto _2
					_2:
						;
						j1 = j1 + 1
					}
					n = j1
					if *(*Tu8)(unsafe.Pointer(z + uintptr(n))) != 0 {
						n = n + 1
					}
					break
				}
			}
			goto whitespace_done
		case int32(0xc2):
			if int32(*(*Tu8)(unsafe.Pointer(z + uintptr(n+1)))) == 160 {
				n = n + 2
				break
			}
			goto whitespace_done
		case int32(0xe1):
			if int32(*(*Tu8)(unsafe.Pointer(z + uintptr(n+1)))) == 154 && int32(*(*Tu8)(unsafe.Pointer(z + uintptr(n+2)))) == 128 {
				n = n + 3
				break
			}
			goto whitespace_done
		case int32(0xe2):
			if int32(*(*Tu8)(unsafe.Pointer(z + uintptr(n+1)))) == 128 {
				c1 = *(*Tu8)(unsafe.Pointer(z + uintptr(n+2)))
				if int32(c1) < 128 {
					goto whitespace_done
				}
				if int32(c1) <= 138 || int32(c1) == 168 || int32(c1) == 169 || int32(c1) == 175 {
					n = n + 3
					break
				}
			} else {
				if int32(*(*Tu8)(unsafe.Pointer(z + uintptr(n+1)))) == 129 && int32(*(*Tu8)(unsafe.Pointer(z + uintptr(n+2)))) == 159 {
					n = n + 3
					break
				}
			}
			goto whitespace_done
		case int32(0xe3):
			if int32(*(*Tu8)(unsafe.Pointer(z + uintptr(n+1)))) == 128 && int32(*(*Tu8)(unsafe.Pointer(z + uintptr(n+2)))) == 128 {
				n = n + 3
				break
			}
			goto whitespace_done
		case int32(0xef):
			if int32(*(*Tu8)(unsafe.Pointer(z + uintptr(n+1)))) == 187 && int32(*(*Tu8)(unsafe.Pointer(z + uintptr(n+2)))) == 191 {
				n = n + 3
				break
			}
			goto whitespace_done
		default:
			goto whitespace_done
		}
	}
	goto whitespace_done
whitespace_done:
	;
	return n
	return r
}

func _jsonAllAlphanum(tls *libc.TLS, z uintptr, n int32) (r int32) {
	var i int32
	i = 0
	for {
		if !(i < n && (int32(_sqlite3CtypeMap[*(*uint8)(unsafe.Pointer(z + uintptr(i)))])&6 != 0 || int32(*(*uint8)(unsafe.Pointer(z + uintptr(i)))) == 95)) {
			break
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	return libc.BoolInt32(i == n)
}

func _jsonAppendSeparator(tls *libc.TLS, p uintptr) {
	var c uint8
	if (*TJsonString)(unsafe.Pointer(p)).FnUsed == 0 {
		return
	}
	c = *(*uint8)(unsafe.Pointer((*TJsonString)(unsafe.Pointer(p)).FzBuf + uintptr((*TJsonString)(unsafe.Pointer(p)).FnUsed-1)))
	if int32(c) == 91 || int32(c) == 123 {
		return
	}
	_jsonAppendChar(tls, p, uint8(','))
}

func _jsonBytesToBypass(tls *libc.TLS, z uintptr, n Tu32) (r Tu32) {
	var i Tu32
	i = uint32(0)
	for i+1 < n {
		if int32(*(*uint8)(unsafe.Pointer(z + uintptr(i)))) != 92 {
			return i
		}
		if int32(*(*uint8)(unsafe.Pointer(z + uintptr(i+1)))) == 10 {
			i = i + 2
			continue
		}
		if int32(*(*uint8)(unsafe.Pointer(z + uintptr(i+1)))) == 13 {
			if i+2 < n && int32(*(*uint8)(unsafe.Pointer(z + uintptr(i+2)))) == 10 {
				i = i + 3
			} else {
				i = i + 2
			}
			continue
		}
		if int32(0xe2) == int32(*(*uint8)(unsafe.Pointer(z + uintptr(i+1)))) && i+3 < n && int32(0x80) == int32(*(*uint8)(unsafe.Pointer(z + uintptr(i+2)))) && (int32(0xa8) == int32(*(*uint8)(unsafe.Pointer(z + uintptr(i+3)))) || int32(0xa9) == int32(*(*uint8)(unsafe.Pointer(z + uintptr(i+3))))) {
			i = i + 4
			continue
		}
		break
	}
	return i
}

func _jsonHexToInt4(tls *libc.TLS, z uintptr) (r Tu32) {
	var v Tu32
	v = uint32(int32(_jsonHexToInt(tls, int32(*(*uint8)(unsafe.Pointer(z)))))<<12 + int32(_jsonHexToInt(tls, int32(*(*uint8)(unsafe.Pointer(z + 1)))))<<8 + int32(_jsonHexToInt(tls, int32(*(*uint8)(unsafe.Pointer(z + 2)))))<<4 + int32(_jsonHexToInt(tls, int32(*(*uint8)(unsafe.Pointer(z + 3))))))
	return v
}

func _jsonIs2Hex(tls *libc.TLS, z uintptr) (r int32) {
	return libc.BoolInt32(int32(_sqlite3CtypeMap[*(*uint8)(unsafe.Pointer(z))])&8 != 0 && int32(_sqlite3CtypeMap[*(*uint8)(unsafe.Pointer(z + 1))])&8 != 0)
}

func _jsonIs4HexB(tls *libc.TLS, z uintptr, pOp unsafe.Pointer) (r int32) {
	if int32(*(*uint8)(unsafe.Pointer(z))) != 117 {
		return 0
	}
	if !(_jsonIs4Hex(tls, z+1) != 0) {
		return 0
	}
	*(*int32)(pOp) = int32(JSONB_TEXTJ)
	return int32(1)
}

func _jsonLabelCompareEscaped(tls *libc.TLS, zLeft uintptr, nLeft Tu32, rawLeft int32, zRight uintptr, nRight Tu32, rawRight int32) (r int32) {
	var cLeft, cRight, n, n1 Tu32
	var sz, sz1 int32
	for int32(1) != 0 {
		if nLeft == 0 {
			cLeft = uint32(0)
		} else {
			if rawLeft != 0 || int32(*(*uint8)(unsafe.Pointer(zLeft))) != 92 {
				cLeft = uint32(*(*Tu8)(unsafe.Pointer(zLeft)))
				if cLeft >= 192 {
					sz = _sqlite3Utf8ReadLimited(tls, zLeft, int32(nLeft), unsafe.Pointer(&cLeft))
					zLeft = zLeft + uintptr(sz)
					nLeft = nLeft - uint32(sz)
				} else {
					zLeft = zLeft + 1
					nLeft = nLeft - 1
				}
			} else {
				n = _jsonUnescapeOneChar(tls, zLeft, nLeft, unsafe.Pointer(&cLeft))
				zLeft = zLeft + uintptr(n)
				nLeft = nLeft - n
			}
		}
		if nRight == 0 {
			cRight = uint32(0)
		} else {
			if rawRight != 0 || int32(*(*uint8)(unsafe.Pointer(zRight))) != 92 {
				cRight = uint32(*(*Tu8)(unsafe.Pointer(zRight)))
				if cRight >= 192 {
					sz1 = _sqlite3Utf8ReadLimited(tls, zRight, int32(nRight), unsafe.Pointer(&cRight))
					zRight = zRight + uintptr(sz1)
					nRight = nRight - uint32(sz1)
				} else {
					zRight = zRight + 1
					nRight = nRight - 1
				}
			} else {
				n1 = _jsonUnescapeOneChar(tls, zRight, nRight, unsafe.Pointer(&cRight))
				zRight = zRight + uintptr(n1)
				nRight = nRight - n1
			}
		}
		if cLeft != cRight {
			return 0
		}
		if cLeft == 0 {
			return int32(1)
		}
	}
	return r
}

func _jsonStringTerminate(tls *libc.TLS, p uintptr) (r int32) {
	_jsonAppendChar(tls, p, uint8(0))
	_jsonStringTrimOneChar(tls, p)
	return libc.BoolInt32(int32((*TJsonString)(unsafe.Pointer(p)).FeErr) == 0)
}

func _jsonUnescapeOneChar(tls *libc.TLS, z uintptr, n Tu32, piOut unsafe.Pointer) (r Tu32) {
	var nSkip, v, vlo, v1 Tu32
	var sz, v3 int32
	var v2 bool
	if n < 2 {
		*(*Tu32)(piOut) = uint32(JSON_INVALID_CHAR)
		return n
	}
	switch int32(*(*uint8)(unsafe.Pointer(z + 1))) {
	case int32('u'):
		if n < 6 {
			*(*Tu32)(piOut) = uint32(JSON_INVALID_CHAR)
			return n
		}
		v = _jsonHexToInt4(tls, z+2)
		if v2 = v&64512 == 55296 && n >= 12 && int32(*(*uint8)(unsafe.Pointer(z + 6))) == 92 && int32(*(*uint8)(unsafe.Pointer(z + 7))) == 117; v2 {
			v1 = _jsonHexToInt4(tls, z+8)
			vlo = v1
		}
		if v2 && v1&64512 == 56320 {
			*(*Tu32)(piOut) = v&1023<<10 + vlo&1023 + 65536
			return uint32(12)
		} else {
			*(*Tu32)(piOut) = v
			return uint32(6)
		}
		fallthrough
	case int32('b'):
		*(*Tu32)(piOut) = uint32('\b')
		return uint32(2)
	case int32('f'):
		*(*Tu32)(piOut) = uint32('\f')
		return uint32(2)
	case int32('n'):
		*(*Tu32)(piOut) = uint32('\n')
		return uint32(2)
	case int32('r'):
		*(*Tu32)(piOut) = uint32('\r')
		return uint32(2)
	case int32('t'):
		*(*Tu32)(piOut) = uint32('\t')
		return uint32(2)
	case int32('v'):
		*(*Tu32)(piOut) = uint32('\v')
		return uint32(2)
	case int32('0'):
		if n > 2 && int32(_sqlite3CtypeMap[*(*uint8)(unsafe.Pointer(z + 2))])&4 != 0 {
			v3 = int32(JSON_INVALID_CHAR)
		} else {
			v3 = 0
		}
		*(*Tu32)(piOut) = uint32(v3)
		return uint32(2)
	case int32('\''):
		fallthrough
	case int32('"'):
		fallthrough
	case int32('/'):
		fallthrough
	case int32('\\'):
		*(*Tu32)(piOut) = uint32(*(*uint8)(unsafe.Pointer(z + 1)))
		return uint32(2)
	case int32('x'):
		if n < 4 {
			*(*Tu32)(piOut) = uint32(JSON_INVALID_CHAR)
			return n
		}
		*(*Tu32)(piOut) = uint32(int32(_jsonHexToInt(tls, int32(*(*uint8)(unsafe.Pointer(z + 2)))))<<4 | int32(_jsonHexToInt(tls, int32(*(*uint8)(unsafe.Pointer(z + 3))))))
		return uint32(4)
	case int32(0xe2):
		fallthrough
	case int32('\r'):
		fallthrough
	case int32('\n'):
		nSkip = _jsonBytesToBypass(tls, z, n)
		if nSkip == 0 {
			*(*Tu32)(piOut) = uint32(JSON_INVALID_CHAR)
			return n
		} else {
			if nSkip == n {
				*(*Tu32)(piOut) = uint32(0)
				return n
			} else {
				if int32(*(*uint8)(unsafe.Pointer(z + uintptr(nSkip)))) == 92 {
					return nSkip + _jsonUnescapeOneChar(tls, z+uintptr(nSkip), n-nSkip, piOut)
				} else {
					sz = _sqlite3Utf8ReadLimited(tls, z+uintptr(nSkip), int32(n-nSkip), piOut)
					return nSkip + uint32(sz)
				}
			}
		}
		fallthrough
	default:
		*(*Tu32)(piOut) = uint32(JSON_INVALID_CHAR)
		return uint32(2)
	}
	return r
}

func _sqlite3Atoi64(tls *libc.TLS, zNum uintptr, pNum unsafe.Pointer, length int32, enc Tu8) (r int32) {
	var c, v3 uint32
	var i, incr, j, jj, neg, nonNum, rc, v6 int32
	var u Tu64
	var zEnd, zStart uintptr
	var v4 bool
	var v5 int64
	u = uint64(0)
	neg = 0
	c = uint32(0)
	nonNum = 0
	zEnd = zNum + uintptr(length)
	if int32(enc) == 1 {
		incr = int32(1)
	} else {
		incr = int32(2)
		length = length & int32(-2)
		i = int32(3) - int32(enc)
		for {
			if !(i < length && int32(*(*uint8)(unsafe.Pointer(zNum + uintptr(i)))) == 0) {
				break
			}
			goto _1
		_1:
			;
			i = i + 2
		}
		nonNum = libc.BoolInt32(i < length)
		zEnd = zNum + uintptr(i^1)
		zNum = zNum + uintptr(int32(enc)&int32(1))
	}
	for zNum < zEnd && int32(_sqlite3CtypeMap[*(*uint8)(unsafe.Pointer(zNum))])&1 != 0 {
		zNum = zNum + uintptr(incr)
	}
	if zNum < zEnd {
		if int32(*(*uint8)(unsafe.Pointer(zNum))) == 45 {
			neg = int32(1)
			zNum = zNum + uintptr(incr)
		} else {
			if int32(*(*uint8)(unsafe.Pointer(zNum))) == 43 {
				zNum = zNum + uintptr(incr)
			}
		}
	}
	zStart = zNum
	for zNum < zEnd && int32(*(*uint8)(unsafe.Pointer(zNum))) == 48 {
		zNum = zNum + uintptr(incr)
	}
	i = 0
	for {
		if v4 = zNum+uintptr(i) < zEnd; v4 {
			v3 = uint32(*(*uint8)(unsafe.Pointer(zNum + uintptr(i)))) - uint32(48)
			c = v3
		}
		if !(v4 && v3 <= 9) {
			break
		}
		u = u*10 + uint64(c)
		goto _2
	_2:
		;
		i = i + incr
	}
	if u > uint64(9223372036854775807) {
		if neg != 0 {
			v5 = int64(-9223372036854775808)
		} else {
			v5 = int64(9223372036854775807)
		}
		*(*Ti64)(pNum) = v5
	} else {
		if neg != 0 {
			*(*Ti64)(pNum) = -int64(u)
		} else {
			*(*Ti64)(pNum) = int64(u)
		}
	}
	rc = 0
	if i == 0 && zStart == zNum {
		rc = -int32(1)
	} else {
		if nonNum != 0 {
			rc = int32(1)
		} else {
			if zNum+uintptr(i) < zEnd {
				jj = i
				for cond := true; cond; cond = zNum+uintptr(jj) < zEnd {
					if !(int32(_sqlite3CtypeMap[*(*uint8)(unsafe.Pointer(zNum + uintptr(jj)))])&int32(1) != 0) {
						rc = int32(1)
						break
					}
					jj = jj + incr
				}
			}
		}
	}
	if i < int32(19)*incr {
		return rc
	} else {
		if i > int32(19)*incr {
			v6 = int32(1)
		} else {
			v6 = _compare2pow63(tls, zNum, incr)
		}
		j = v6
		if j < 0 {
			return rc
		} else {
			if neg != 0 {
				v5 = int64(-9223372036854775808)
			} else {
				v5 = int64(9223372036854775807)
			}
			*(*Ti64)(pNum) = v5
			if j > 0 {
				return int32(2)
			} else {
				if neg != 0 {
					v6 = rc
				} else {
					v6 = int32(3)
				}
				return v6
			}
		}
	}
	return r
}

func _sqlite3OsFullPathname(tls *libc.TLS, pVfs uintptr, zPath uintptr, nPathOut int32, zPathOut uintptr) (r int32) {
	*(*uint8)(unsafe.Pointer(zPathOut)) = uint8(0)
	return (*(*func(*libc.TLS, uintptr, uintptr, int32, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_vfs)(unsafe.Pointer(pVfs)).FxFullPathname})))(tls, pVfs, zPath, nPathOut, zPathOut)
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
			libc.Xmemcpy(tls, zOut, zIn, uint64(nCopy))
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

func _copyPayload(tls *libc.TLS, pPayload uintptr, pBuf uintptr, nByte int32, eOp int32, pDbPage uintptr) (r int32) {
	var rc int32
	if eOp != 0 {
		rc = _sqlite3PagerWrite(tls, pDbPage)
		if rc != SQLITE_OK {
			return rc
		}
		libc.Xmemcpy(tls, pPayload, pBuf, uint64(nByte))
	} else {
		libc.Xmemcpy(tls, pBuf, pPayload, uint64(nByte))
	}
	return SQLITE_OK
}

func _getPageNormal(tls *libc.TLS, pPager uintptr, pgno TPgno, ppPage uintptr, flags int32) (r int32) {
	var noContent Tu8
	var pBase, pPg, v1 uintptr
	var rc int32
	rc = SQLITE_OK
	if pgno == 0 {
		return _sqlite3CorruptError(tls, int32(64726))
	}
	pBase = _sqlite3PcacheFetch(tls, (*TPager)(unsafe.Pointer(pPager)).FpPCache, pgno, int32(3))
	if pBase == 0 {
		pPg = uintptr(0)
		rc = _sqlite3PcacheFetchStress(tls, (*TPager)(unsafe.Pointer(pPager)).FpPCache, pgno, unsafe.Pointer(&pBase))
		if rc != SQLITE_OK {
			goto pager_acquire_err
		}
		if pBase == 0 {
			rc = int32(SQLITE_NOMEM)
			goto pager_acquire_err
		}
	}
	v1 = _sqlite3PcacheFetchFinish(tls, (*TPager)(unsafe.Pointer(pPager)).FpPCache, pgno, pBase)
	*(*uintptr)(unsafe.Pointer(ppPage)) = v1
	pPg = v1
	noContent = libc.BoolUint8(flags&1 != 0)
	if (*TPgHdr)(unsafe.Pointer(pPg)).FpPager != 0 && !(noContent != 0) {
		*(*Tu32)(unsafe.Pointer(pPager + 248)) = *(*Tu32)(unsafe.Pointer(pPager + 248)) + 1
		return SQLITE_OK
	} else {
		if pgno == (*TPager)(unsafe.Pointer(pPager)).FlckPgno {
			rc = _sqlite3CorruptError(tls, int32(64758))
			goto pager_acquire_err
		}
		(*TPgHdr)(unsafe.Pointer(pPg)).FpPager = pPager
		if !((*Tsqlite3_file)(unsafe.Pointer((*TPager)(unsafe.Pointer(pPager)).Ffd)).FpMethods != uintptr(0)) || (*TPager)(unsafe.Pointer(pPager)).FdbSize < pgno || noContent != 0 {
			if pgno > (*TPager)(unsafe.Pointer(pPager)).FmxPgno {
				rc = int32(SQLITE_FULL)
				if pgno <= (*TPager)(unsafe.Pointer(pPager)).FdbSize {
					_sqlite3PcacheRelease(tls, pPg)
					pPg = uintptr(0)
				}
				goto pager_acquire_err
			}
			if noContent != 0 {
				_sqlite3BeginBenignMalloc(tls)
				if pgno <= (*TPager)(unsafe.Pointer(pPager)).FdbOrigSize {
					_sqlite3BitvecSet(tls, (*TPager)(unsafe.Pointer(pPager)).FpInJournal, pgno)
				}
				_addToSavepointBitvecs(tls, pPager, pgno)
				_sqlite3EndBenignMalloc(tls)
			}
			libc.Xmemset(tls, (*TPgHdr)(unsafe.Pointer(pPg)).FpData, 0, uint64((*TPager)(unsafe.Pointer(pPager)).FpageSize))
		} else {
			*(*Tu32)(unsafe.Pointer(pPager + 248 + 1*4)) = *(*Tu32)(unsafe.Pointer(pPager + 248 + 1*4)) + 1
			rc = _readDbPage(tls, pPg)
			if rc != SQLITE_OK {
				goto pager_acquire_err
			}
		}
	}
	return SQLITE_OK
	goto pager_acquire_err
pager_acquire_err:
	;
	if pPg != 0 {
		_sqlite3PcacheDrop(tls, pPg)
	}
	_pagerUnlockIfUnused(tls, pPager)
	*(*uintptr)(unsafe.Pointer(ppPage)) = uintptr(0)
	return rc
}

func _jsonBlobChangePayloadSize(tls *libc.TLS, pParse uintptr, i Tu32, szPayload Tu32) (r int32) {
	var a uintptr
	var delta int32
	var nExtra, nNeeded, szType Tu8
	var newSize Tu64
	if (*TJsonParse)(unsafe.Pointer(pParse)).Foom != 0 {
		return 0
	}
	a = (*TJsonParse)(unsafe.Pointer(pParse)).FaBlob + uintptr(i)
	szType = uint8(int32(*(*Tu8)(unsafe.Pointer(a))) >> 4)
	if int32(szType) <= 11 {
		nExtra = uint8(0)
	} else {
		if int32(szType) == 12 {
			nExtra = uint8(1)
		} else {
			if int32(szType) == 13 {
				nExtra = uint8(2)
			} else {
				if int32(szType) == 14 {
					nExtra = uint8(4)
				} else {
					nExtra = uint8(8)
				}
			}
		}
	}
	if szPayload <= 11 {
		nNeeded = uint8(0)
	} else {
		if szPayload <= 255 {
			nNeeded = uint8(1)
		} else {
			if szPayload <= 65535 {
				nNeeded = uint8(2)
			} else {
				nNeeded = uint8(4)
			}
		}
	}
	delta = int32(nNeeded) - int32(nExtra)
	if delta != 0 {
		newSize = uint64((*TJsonParse)(unsafe.Pointer(pParse)).FnBlob) + uint64(delta)
		if delta > 0 {
			if newSize > uint64((*TJsonParse)(unsafe.Pointer(pParse)).FnBlobAlloc) && _jsonBlobExpand(tls, pParse, newSize) != 0 {
				return 0
			}
			a = (*TJsonParse)(unsafe.Pointer(pParse)).FaBlob + uintptr(i)
			libc.Xmemmove(tls, a+uintptr(int32(1)+delta), a+1, uint64((*TJsonParse)(unsafe.Pointer(pParse)).FnBlob-(i+1)))
		} else {
			libc.Xmemmove(tls, a+1, a+uintptr(int32(1)-delta), uint64((*TJsonParse)(unsafe.Pointer(pParse)).FnBlob-(i+1-uint32(delta))))
		}
		(*TJsonParse)(unsafe.Pointer(pParse)).FnBlob = uint32(newSize)
	}
	if int32(nNeeded) == 0 {
		*(*Tu8)(unsafe.Pointer(a)) = uint8(uint32(int32(*(*Tu8)(unsafe.Pointer(a)))&int32(15)) | szPayload<<int32(4))
	} else {
		if int32(nNeeded) == 1 {
			*(*Tu8)(unsafe.Pointer(a)) = uint8(int32(*(*Tu8)(unsafe.Pointer(a)))&15 | 192)
			*(*Tu8)(unsafe.Pointer(a + 1)) = uint8(szPayload & 255)
		} else {
			if int32(nNeeded) == 2 {
				*(*Tu8)(unsafe.Pointer(a)) = uint8(int32(*(*Tu8)(unsafe.Pointer(a)))&15 | 208)
				*(*Tu8)(unsafe.Pointer(a + 1)) = uint8(szPayload >> int32(8) & 255)
				*(*Tu8)(unsafe.Pointer(a + 2)) = uint8(szPayload & 255)
			} else {
				*(*Tu8)(unsafe.Pointer(a)) = uint8(int32(*(*Tu8)(unsafe.Pointer(a)))&15 | 224)
				*(*Tu8)(unsafe.Pointer(a + 1)) = uint8(szPayload >> int32(24) & 255)
				*(*Tu8)(unsafe.Pointer(a + 2)) = uint8(szPayload >> int32(16) & 255)
				*(*Tu8)(unsafe.Pointer(a + 3)) = uint8(szPayload >> int32(8) & 255)
				*(*Tu8)(unsafe.Pointer(a + 4)) = uint8(szPayload & 255)
			}
		}
	}
	return delta
}

func _jsonBlobEdit(tls *libc.TLS, pParse uintptr, iDel Tu32, nDel Tu32, aIns uintptr, nIns Tu32) {
	var d Ti64
	var v1 uintptr
	d = int64(nIns) - int64(nDel)
	if d < 0 && d >= int64(-8) && aIns != 0 && _jsonBlobOverwrite(tls, (*TJsonParse)(unsafe.Pointer(pParse)).FaBlob+uintptr(iDel), aIns, nIns, uint32(int32(-d))) != 0 {
		return
	}
	if d != 0 {
		if int64((*TJsonParse)(unsafe.Pointer(pParse)).FnBlob)+d > int64((*TJsonParse)(unsafe.Pointer(pParse)).FnBlobAlloc) {
			_jsonBlobExpand(tls, pParse, uint64((*TJsonParse)(unsafe.Pointer(pParse)).FnBlob)+uint64(d))
			if (*TJsonParse)(unsafe.Pointer(pParse)).Foom != 0 {
				return
			}
		}
		libc.Xmemmove(tls, (*TJsonParse)(unsafe.Pointer(pParse)).FaBlob+uintptr(iDel+nIns), (*TJsonParse)(unsafe.Pointer(pParse)).FaBlob+uintptr(iDel+nDel), uint64((*TJsonParse)(unsafe.Pointer(pParse)).FnBlob-(iDel+nDel)))
		v1 = pParse + 8
		*(*Tu32)(unsafe.Pointer(v1)) = Tu32(int64(*(*Tu32)(unsafe.Pointer(v1))) + d)
		v1 = pParse + 52
		*(*int32)(unsafe.Pointer(v1)) = int32(int64(*(*int32)(unsafe.Pointer(v1))) + d)
	}
	if nIns != 0 && aIns != 0 {
		libc.Xmemcpy(tls, (*TJsonParse)(unsafe.Pointer(pParse)).FaBlob+uintptr(iDel), aIns, uint64(nIns))
	}
}

func _jsonBlobOverwrite(tls *libc.TLS, aOut uintptr, aIns uintptr, nIns Tu32, d Tu32) (r int32) {
	var i, szPayload Tu32
	var szHdr Tu8
	if int32(*(*Tu8)(unsafe.Pointer(aIns)))&15 <= 2 {
		return 0
	}
	switch int32(*(*Tu8)(unsafe.Pointer(aIns))) >> int32(4) {
	default:
		if int32(1)<<d&278 == 0 {
			return 0
		}
		i = d + 1
		szHdr = uint8(1)
	case int32(12):
		if int32(1)<<d&138 == 0 {
			return 0
		}
		i = d + 2
		szHdr = uint8(2)
	case int32(13):
		if d != 2 && d != 6 {
			return 0
		}
		i = d + 3
		szHdr = uint8(3)
	case int32(14):
		if d != 4 {
			return 0
		}
		i = uint32(9)
		szHdr = uint8(5)
	case int32(15):
		return 0
	}
	*(*Tu8)(unsafe.Pointer(aOut)) = uint8(int32(*(*Tu8)(unsafe.Pointer(aIns)))&15 | int32(_aType1[i-2]))
	libc.Xmemcpy(tls, aOut+uintptr(i), aIns+uintptr(szHdr), uint64(nIns-uint32(szHdr)))
	szPayload = nIns - uint32(szHdr)
	for int32(1) != 0 {
		i = i - 1
		*(*Tu8)(unsafe.Pointer(aOut + uintptr(i))) = uint8(szPayload & 255)
		if i == 1 {
			break
		}
		szPayload = szPayload >> 8
	}
	return int32(1)
}

func _jsonCacheInsert(tls *libc.TLS, ctx uintptr, pParse uintptr) (r int32) {
	var db, p uintptr
	p = Xsqlite3_get_auxdata(tls, ctx, -int32(429938))
	if p == 0 {
		db = Xsqlite3_context_db_handle(tls, ctx)
		p = _sqlite3DbMallocZero(tls, db, uint64(48))
		if p == 0 {
			return int32(SQLITE_NOMEM)
		}
		(*TJsonCache)(unsafe.Pointer(p)).Fdb = db
		Xsqlite3_set_auxdata(tls, ctx, -int32(429938), p, __ccgo_fp(_jsonCacheDeleteGeneric))
		p = Xsqlite3_get_auxdata(tls, ctx, -int32(429938))
		if p == 0 {
			return int32(SQLITE_NOMEM)
		}
	}
	if (*TJsonCache)(unsafe.Pointer(p)).FnUsed >= 4 {
		_jsonParseFree(tls, *(*uintptr)(unsafe.Pointer(p + 16)))
		libc.Xmemmove(tls, p+16, p+16+1*8, uint64(24))
		(*TJsonCache)(unsafe.Pointer(p)).FnUsed = int32(3)
	}
	(*TJsonParse)(unsafe.Pointer(pParse)).FeEdit = uint8(0)
	(*TJsonParse)(unsafe.Pointer(pParse)).FnJPRef = (*TJsonParse)(unsafe.Pointer(pParse)).FnJPRef + 1
	(*TJsonParse)(unsafe.Pointer(pParse)).FbReadOnly = uint8(1)
	*(*uintptr)(unsafe.Pointer(p + 16 + uintptr((*TJsonCache)(unsafe.Pointer(p)).FnUsed)*8)) = pParse
	(*TJsonCache)(unsafe.Pointer(p)).FnUsed = (*TJsonCache)(unsafe.Pointer(p)).FnUsed + 1
	return SQLITE_OK
}

func _jsonCacheSearch(tls *libc.TLS, ctx uintptr, pArg uintptr) (r uintptr) {
	var i, nJson int32
	var p, tmp, zJson uintptr
	if Xsqlite3_value_type(tls, pArg) != 3 {
		return uintptr(0)
	}
	zJson = Xsqlite3_value_text(tls, pArg)
	if zJson == 0 {
		return uintptr(0)
	}
	nJson = Xsqlite3_value_bytes(tls, pArg)
	p = Xsqlite3_get_auxdata(tls, ctx, -int32(429938))
	if p == 0 {
		return uintptr(0)
	}
	i = 0
	for {
		if !(i < (*TJsonCache)(unsafe.Pointer(p)).FnUsed) {
			break
		}
		if (*TJsonParse)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(p + 16 + uintptr(i)*8)))).FzJson == zJson {
			break
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	if i >= (*TJsonCache)(unsafe.Pointer(p)).FnUsed {
		i = 0
		for {
			if !(i < (*TJsonCache)(unsafe.Pointer(p)).FnUsed) {
				break
			}
			if (*TJsonParse)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(p + 16 + uintptr(i)*8)))).FnJson != nJson {
				goto _2
			}
			if libc.Xmemcmp(tls, (*TJsonParse)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(p + 16 + uintptr(i)*8)))).FzJson, zJson, uint64(nJson)) == 0 {
				break
			}
			goto _2
		_2:
			;
			i = i + 1
		}
	}
	if i < (*TJsonCache)(unsafe.Pointer(p)).FnUsed {
		if i < (*TJsonCache)(unsafe.Pointer(p)).FnUsed-1 {
			tmp = *(*uintptr)(unsafe.Pointer(p + 16 + uintptr(i)*8))
			libc.Xmemmove(tls, p+16+uintptr(i)*8, p+16+uintptr(i+1)*8, uint64((*TJsonCache)(unsafe.Pointer(p)).FnUsed-i-int32(1))*8)
			*(*uintptr)(unsafe.Pointer(p + 16 + uintptr((*TJsonCache)(unsafe.Pointer(p)).FnUsed-1)*8)) = tmp
			i = (*TJsonCache)(unsafe.Pointer(p)).FnUsed - 1
		}
		return *(*uintptr)(unsafe.Pointer(p + 16 + uintptr(i)*8))
	} else {
		return uintptr(0)
	}
	return r
}

func _jsonMergePatch(tls *libc.TLS, pTarget uintptr, iTarget Tu32, pPatch uintptr, iPatch Tu32, iDepth Tu32) (r int32) {
	tls.Alloc(16)
	defer tls.Free(16)
	var ePLabel, eTLabel, x Tu8
	var iPCursor, iPEnd, iPLabel, iPValue, iTCursor, iTEnd, iTEndBE, iTLabel, iTStart, iTValue, n, nPLabel, nPValue, nTLabel, nTValue, sz, szNew, szPLabel, szPValue, szPatch, szTLabel, szTValue, szTarget Tu32
	var isEqual, rc, rc1, savedDelta, savedDelta1, v1 int32
	sz = uint32(0)
	iTLabel = uint32(0)
	nTLabel = uint32(0)
	szTLabel = uint32(0)
	iTValue = uint32(0)
	nTValue = uint32(0)
	szTValue = uint32(0)
	x = uint8(int32(*(*Tu8)(unsafe.Pointer((*TJsonParse)(unsafe.Pointer(pPatch)).FaBlob + uintptr(iPatch)))) & 15)
	if int32(x) != 12 {
		n = _jsonbPayloadSize(tls, unsafe.Pointer(pPatch), iPatch, unsafe.Pointer(&sz))
		szPatch = n + sz
		sz = uint32(0)
		n = _jsonbPayloadSize(tls, unsafe.Pointer(pTarget), iTarget, unsafe.Pointer(&sz))
		szTarget = n + sz
		_jsonBlobEdit(tls, pTarget, iTarget, szTarget, (*TJsonParse)(unsafe.Pointer(pPatch)).FaBlob+uintptr(iPatch), szPatch)
		if (*TJsonParse)(unsafe.Pointer(pTarget)).Foom != 0 {
			v1 = int32(JSON_MERGE_OOM)
		} else {
			v1 = JSON_MERGE_OK
		}
		return v1
	}
	x = uint8(int32(*(*Tu8)(unsafe.Pointer((*TJsonParse)(unsafe.Pointer(pTarget)).FaBlob + uintptr(iTarget)))) & 15)
	if int32(x) != 12 {
		n = _jsonbPayloadSize(tls, unsafe.Pointer(pTarget), iTarget, unsafe.Pointer(&sz))
		_jsonBlobEdit(tls, pTarget, iTarget+n, sz, uintptr(0), uint32(0))
		x = *(*Tu8)(unsafe.Pointer((*TJsonParse)(unsafe.Pointer(pTarget)).FaBlob + uintptr(iTarget)))
		*(*Tu8)(unsafe.Pointer((*TJsonParse)(unsafe.Pointer(pTarget)).FaBlob + uintptr(iTarget))) = uint8(int32(x)&240 | 12)
	}
	n = _jsonbPayloadSize(tls, unsafe.Pointer(pPatch), iPatch, unsafe.Pointer(&sz))
	if n == 0 {
		return int32(JSON_MERGE_BADPATCH)
	}
	iPCursor = iPatch + n
	iPEnd = iPCursor + sz
	n = _jsonbPayloadSize(tls, unsafe.Pointer(pTarget), iTarget, unsafe.Pointer(&sz))
	if n == 0 {
		return int32(JSON_MERGE_BADTARGET)
	}
	iTStart = iTarget + n
	iTEndBE = iTStart + sz
	for iPCursor < iPEnd {
		iPLabel = iPCursor
		ePLabel = uint8(int32(*(*Tu8)(unsafe.Pointer((*TJsonParse)(unsafe.Pointer(pPatch)).FaBlob + uintptr(iPCursor)))) & 15)
		if int32(ePLabel) < 7 || int32(ePLabel) > 10 {
			return int32(JSON_MERGE_BADPATCH)
		}
		nPLabel = _jsonbPayloadSize(tls, unsafe.Pointer(pPatch), iPCursor, unsafe.Pointer(&szPLabel))
		if nPLabel == 0 {
			return int32(JSON_MERGE_BADPATCH)
		}
		iPValue = iPCursor + nPLabel + szPLabel
		if iPValue >= iPEnd {
			return int32(JSON_MERGE_BADPATCH)
		}
		nPValue = _jsonbPayloadSize(tls, unsafe.Pointer(pPatch), iPValue, unsafe.Pointer(&szPValue))
		if nPValue == 0 {
			return int32(JSON_MERGE_BADPATCH)
		}
		iPCursor = iPValue + nPValue + szPValue
		if iPCursor > iPEnd {
			return int32(JSON_MERGE_BADPATCH)
		}
		iTCursor = iTStart
		iTEnd = iTEndBE + uint32((*TJsonParse)(unsafe.Pointer(pTarget)).Fdelta)
		for iTCursor < iTEnd {
			iTLabel = iTCursor
			eTLabel = uint8(int32(*(*Tu8)(unsafe.Pointer((*TJsonParse)(unsafe.Pointer(pTarget)).FaBlob + uintptr(iTCursor)))) & 15)
			if int32(eTLabel) < 7 || int32(eTLabel) > 10 {
				return int32(JSON_MERGE_BADTARGET)
			}
			nTLabel = _jsonbPayloadSize(tls, unsafe.Pointer(pTarget), iTCursor, unsafe.Pointer(&szTLabel))
			if nTLabel == 0 {
				return int32(JSON_MERGE_BADTARGET)
			}
			iTValue = iTLabel + nTLabel + szTLabel
			if iTValue >= iTEnd {
				return int32(JSON_MERGE_BADTARGET)
			}
			nTValue = _jsonbPayloadSize(tls, unsafe.Pointer(pTarget), iTValue, unsafe.Pointer(&szTValue))
			if nTValue == 0 {
				return int32(JSON_MERGE_BADTARGET)
			}
			if iTValue+nTValue+szTValue > iTEnd {
				return int32(JSON_MERGE_BADTARGET)
			}
			isEqual = _jsonLabelCompare(tls, (*TJsonParse)(unsafe.Pointer(pPatch)).FaBlob+uintptr(iPLabel+nPLabel), szPLabel, libc.BoolInt32(int32(ePLabel) == 7 || int32(ePLabel) == 10), (*TJsonParse)(unsafe.Pointer(pTarget)).FaBlob+uintptr(iTLabel+nTLabel), szTLabel, libc.BoolInt32(int32(eTLabel) == 7 || int32(eTLabel) == 10))
			if isEqual != 0 {
				break
			}
			iTCursor = iTValue + nTValue + szTValue
		}
		x = uint8(int32(*(*Tu8)(unsafe.Pointer((*TJsonParse)(unsafe.Pointer(pPatch)).FaBlob + uintptr(iPValue)))) & 15)
		if iTCursor < iTEnd {
			if int32(x) == 0 {
				_jsonBlobEdit(tls, pTarget, iTLabel, nTLabel+szTLabel+nTValue+szTValue, uintptr(0), uint32(0))
				if (*TJsonParse)(unsafe.Pointer(pTarget)).Foom != 0 {
					return int32(JSON_MERGE_OOM)
				}
			} else {
				savedDelta = (*TJsonParse)(unsafe.Pointer(pTarget)).Fdelta
				(*TJsonParse)(unsafe.Pointer(pTarget)).Fdelta = 0
				if iDepth >= 1000 {
					return int32(JSON_MERGE_TOODEEP)
				}
				rc = _jsonMergePatch(tls, pTarget, iTValue, pPatch, iPValue, iDepth+1)
				if rc != 0 {
					return rc
				}
				*(*int32)(unsafe.Pointer(pTarget + 52)) += savedDelta
			}
		} else {
			if int32(x) > 0 {
				szNew = szPLabel + nPLabel
				if int32(*(*Tu8)(unsafe.Pointer((*TJsonParse)(unsafe.Pointer(pPatch)).FaBlob + uintptr(iPValue))))&15 != 12 {
					_jsonBlobEdit(tls, pTarget, iTEnd, uint32(0), uintptr(0), szPValue+nPValue+szNew)
					if (*TJsonParse)(unsafe.Pointer(pTarget)).Foom != 0 {
						return int32(JSON_MERGE_OOM)
					}
					libc.Xmemcpy(tls, (*TJsonParse)(unsafe.Pointer(pTarget)).FaBlob+uintptr(iTEnd), (*TJsonParse)(unsafe.Pointer(pPatch)).FaBlob+uintptr(iPLabel), uint64(szNew))
					libc.Xmemcpy(tls, (*TJsonParse)(unsafe.Pointer(pTarget)).FaBlob+uintptr(iTEnd+szNew), (*TJsonParse)(unsafe.Pointer(pPatch)).FaBlob+uintptr(iPValue), uint64(szPValue+nPValue))
				} else {
					_jsonBlobEdit(tls, pTarget, iTEnd, uint32(0), uintptr(0), szNew+1)
					if (*TJsonParse)(unsafe.Pointer(pTarget)).Foom != 0 {
						return int32(JSON_MERGE_OOM)
					}
					libc.Xmemcpy(tls, (*TJsonParse)(unsafe.Pointer(pTarget)).FaBlob+uintptr(iTEnd), (*TJsonParse)(unsafe.Pointer(pPatch)).FaBlob+uintptr(iPLabel), uint64(szNew))
					*(*Tu8)(unsafe.Pointer((*TJsonParse)(unsafe.Pointer(pTarget)).FaBlob + uintptr(iTEnd+szNew))) = uint8(0x00)
					savedDelta1 = (*TJsonParse)(unsafe.Pointer(pTarget)).Fdelta
					(*TJsonParse)(unsafe.Pointer(pTarget)).Fdelta = 0
					if iDepth >= 1000 {
						return int32(JSON_MERGE_TOODEEP)
					}
					rc1 = _jsonMergePatch(tls, pTarget, iTEnd+szNew, pPatch, iPValue, iDepth+1)
					if rc1 != 0 {
						return rc1
					}
					*(*int32)(unsafe.Pointer(pTarget + 52)) += savedDelta1
				}
			}
		}
	}
	if (*TJsonParse)(unsafe.Pointer(pTarget)).Fdelta != 0 {
		_jsonAfterEditSizeAdjust(tls, pTarget, iTarget)
	}
	if (*TJsonParse)(unsafe.Pointer(pTarget)).Foom != 0 {
		v1 = int32(JSON_MERGE_OOM)
	} else {
		v1 = JSON_MERGE_OK
	}
	return v1
}

func _jsonReturnStringAsBlob(tls *libc.TLS, pStr uintptr) {
	bp := tls.Alloc(80)
	defer tls.Free(80)
	var _ TJsonParse
	*(*[72]byte)(unsafe.Pointer(bp)) = [72]byte{}
	(*(*TJsonParse)(unsafe.Pointer(bp))).FzJson = (*TJsonString)(unsafe.Pointer(pStr)).FzBuf
	(*(*TJsonParse)(unsafe.Pointer(bp))).FnJson = int32((*TJsonString)(unsafe.Pointer(pStr)).FnUsed)
	(*(*TJsonParse)(unsafe.Pointer(bp))).Fdb = Xsqlite3_context_db_handle(tls, (*TJsonString)(unsafe.Pointer(pStr)).FpCtx)
	_jsonTranslateTextToBlob(tls, bp, uint32(0))
	if (*(*TJsonParse)(unsafe.Pointer(bp))).Foom != 0 {
		_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer((*(*TJsonParse)(unsafe.Pointer(bp))).Fdb), (*(*TJsonParse)(unsafe.Pointer(bp))).FaBlob)
		Xsqlite3_result_error_nomem(tls, (*TJsonString)(unsafe.Pointer(pStr)).FpCtx)
	} else {
		Xsqlite3_result_blob(tls, (*TJsonString)(unsafe.Pointer(pStr)).FpCtx, (*(*TJsonParse)(unsafe.Pointer(bp))).FaBlob, int32((*(*TJsonParse)(unsafe.Pointer(bp))).FnBlob), __ccgo_fp(callback_sqlite3RowSetClear()))
	}
}

func _pagerOpenSavepoint(tls *libc.TLS, pPager uintptr, nSavepoint int32) (r int32) {
	var aNew uintptr
	var ii, nCurrent, rc int32
	rc = SQLITE_OK
	nCurrent = (*TPager)(unsafe.Pointer(pPager)).FnSavepoint
	aNew = _sqlite3Realloc(tls, (*TPager)(unsafe.Pointer(pPager)).FaSavepoint, uint64(uint64(56)*uint64(nSavepoint)))
	if !(aNew != 0) {
		return int32(SQLITE_NOMEM)
	}
	libc.Xmemset(tls, aNew+uintptr(nCurrent)*56, 0, uint64(nSavepoint-nCurrent)*56)
	(*TPager)(unsafe.Pointer(pPager)).FaSavepoint = aNew
	ii = nCurrent
	for {
		if !(ii < nSavepoint) {
			break
		}
		(*(*TPagerSavepoint)(unsafe.Pointer(aNew + uintptr(ii)*56))).FnOrig = (*TPager)(unsafe.Pointer(pPager)).FdbSize
		if (*Tsqlite3_file)(unsafe.Pointer((*TPager)(unsafe.Pointer(pPager)).Fjfd)).FpMethods != 0 && (*TPager)(unsafe.Pointer(pPager)).FjournalOff > 0 {
			(*(*TPagerSavepoint)(unsafe.Pointer(aNew + uintptr(ii)*56))).FiOffset = (*TPager)(unsafe.Pointer(pPager)).FjournalOff
		} else {
			(*(*TPagerSavepoint)(unsafe.Pointer(aNew + uintptr(ii)*56))).FiOffset = int64((*TPager)(unsafe.Pointer(pPager)).FsectorSize)
		}
		(*(*TPagerSavepoint)(unsafe.Pointer(aNew + uintptr(ii)*56))).FiSubRec = (*TPager)(unsafe.Pointer(pPager)).FnSubRec
		(*(*TPagerSavepoint)(unsafe.Pointer(aNew + uintptr(ii)*56))).FpInSavepoint = _sqlite3BitvecCreate(tls, (*TPager)(unsafe.Pointer(pPager)).FdbSize)
		(*(*TPagerSavepoint)(unsafe.Pointer(aNew + uintptr(ii)*56))).FbTruncateOnRelease = int32(1)
		if !((*(*TPagerSavepoint)(unsafe.Pointer(aNew + uintptr(ii)*56))).FpInSavepoint != 0) {
			return int32(SQLITE_NOMEM)
		}
		if (*TPager)(unsafe.Pointer(pPager)).FpWal != 0 {
			_sqlite3WalSavepoint(tls, (*TPager)(unsafe.Pointer(pPager)).FpWal, aNew+uintptr(ii)*56+36)
		}
		(*TPager)(unsafe.Pointer(pPager)).FnSavepoint = ii + 1
		goto _1
	_1:
		;
		ii = ii + 1
	}
	return rc
}

func _pager_playback_one_page(tls *libc.TLS, pPager uintptr, pOffset unsafe.Pointer, pDone uintptr, isMainJrnl int32, isSavepnt int32) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var aData, jfd, pData, v1 uintptr
	var cksum Tu32
	var isSynced, rc, v2 int32
	var ofst Ti64
	var pgno TPgno
	var v3 bool
	var _ uintptr
	aData = (*TPager)(unsafe.Pointer(pPager)).FpTmpSpace
	if isMainJrnl != 0 {
		v1 = (*TPager)(unsafe.Pointer(pPager)).Fjfd
	} else {
		v1 = (*TPager)(unsafe.Pointer(pPager)).Fsjfd
	}
	jfd = v1
	rc = _read32bits(tls, jfd, *(*Ti64)(pOffset), unsafe.Pointer(&pgno))
	if rc != SQLITE_OK {
		return rc
	}
	rc = _sqlite3OsRead(tls, jfd, aData, int32((*TPager)(unsafe.Pointer(pPager)).FpageSize), *(*Ti64)(pOffset)+4)
	if rc != SQLITE_OK {
		return rc
	}
	*(*Ti64)(pOffset) += (*TPager)(unsafe.Pointer(pPager)).FpageSize + 4 + int64(isMainJrnl*4)
	if pgno == 0 || pgno == (*TPager)(unsafe.Pointer(pPager)).FlckPgno {
		return int32(SQLITE_DONE)
	}
	if pgno > (*TPager)(unsafe.Pointer(pPager)).FdbSize || _sqlite3BitvecTest(tls, pDone, pgno) != 0 {
		return SQLITE_OK
	}
	if isMainJrnl != 0 {
		rc = _read32bits(tls, jfd, *(*Ti64)(pOffset)-4, unsafe.Pointer(&cksum))
		if rc != 0 {
			return rc
		}
		if !(isSavepnt != 0) && _pager_cksum(tls, pPager, aData) != cksum {
			return int32(SQLITE_DONE)
		}
	}
	if v3 = pDone != 0; v3 {
		v2 = _sqlite3BitvecSet(tls, pDone, pgno)
		rc = v2
	}
	if v3 && v2 != SQLITE_OK {
		return rc
	}
	if pgno == 1 && int32((*TPager)(unsafe.Pointer(pPager)).FnReserve) != int32(*(*Tu8)(unsafe.Pointer(aData + 20))) {
		(*TPager)(unsafe.Pointer(pPager)).FnReserve = int16(*(*Tu8)(unsafe.Pointer(aData + 20)))
	}
	if (*TPager)(unsafe.Pointer(pPager)).FpWal != 0 {
		*(*uintptr)(unsafe.Pointer(bp)) = uintptr(0)
	} else {
		*(*uintptr)(unsafe.Pointer(bp)) = _sqlite3PagerLookup(tls, pPager, pgno)
	}
	if isMainJrnl != 0 {
		isSynced = libc.BoolInt32((*TPager)(unsafe.Pointer(pPager)).FnoSync != 0 || *(*Ti64)(pOffset) <= (*TPager)(unsafe.Pointer(pPager)).FjournalHdr)
	} else {
		isSynced = libc.BoolInt32(*(*uintptr)(unsafe.Pointer(bp)) == 0 || 0 == int32((*TPgHdr)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp)))).Fflags)&8)
	}
	if (*Tsqlite3_file)(unsafe.Pointer((*TPager)(unsafe.Pointer(pPager)).Ffd)).FpMethods != 0 && (int32((*TPager)(unsafe.Pointer(pPager)).FeState) >= 4 || int32((*TPager)(unsafe.Pointer(pPager)).FeState) == PAGER_OPEN) && isSynced != 0 {
		ofst = int64(pgno-uint32(1)) * (*TPager)(unsafe.Pointer(pPager)).FpageSize
		rc = _sqlite3OsWrite(tls, (*TPager)(unsafe.Pointer(pPager)).Ffd, aData, int32((*TPager)(unsafe.Pointer(pPager)).FpageSize), ofst)
		if pgno > (*TPager)(unsafe.Pointer(pPager)).FdbFileSize {
			(*TPager)(unsafe.Pointer(pPager)).FdbFileSize = pgno
		}
		if (*TPager)(unsafe.Pointer(pPager)).FpBackup != 0 {
			_sqlite3BackupUpdate(tls, (*TPager)(unsafe.Pointer(pPager)).FpBackup, pgno, aData)
		}
	} else {
		if !(isMainJrnl != 0) && *(*uintptr)(unsafe.Pointer(bp)) == 0 {
			v1 = pPager + 25
			*(*Tu8)(unsafe.Pointer(v1)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v1))) | int32(2))
			rc = _sqlite3PagerGet(tls, pPager, pgno, bp, int32(1))
			v1 = pPager + 25
			*(*Tu8)(unsafe.Pointer(v1)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v1))) & int32(-3))
			if rc != SQLITE_OK {
				return rc
			}
			_sqlite3PcacheMakeDirty(tls, *(*uintptr)(unsafe.Pointer(bp)))
		}
	}
	if *(*uintptr)(unsafe.Pointer(bp)) != 0 {
		pData = (*TPgHdr)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp)))).FpData
		libc.Xmemcpy(tls, pData, aData, uint64((*TPager)(unsafe.Pointer(pPager)).FpageSize))
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TPager)(unsafe.Pointer(pPager)).FxReiniter})))(tls, *(*uintptr)(unsafe.Pointer(bp)))
		if pgno == 1 {
			libc.Xmemcpy(tls, pPager+136, pData+24, uint64(16))
		}
		_sqlite3PcacheRelease(tls, *(*uintptr)(unsafe.Pointer(bp)))
	}
	return rc
}

func _pager_write_pagelist(tls *libc.TLS, pPager uintptr, pList uintptr) (r int32) {
	var offset Ti64
	var pData uintptr
	var pgno TPgno
	var rc int32
	var _ Tsqlite3_int64
	rc = SQLITE_OK
	if !((*Tsqlite3_file)(unsafe.Pointer((*TPager)(unsafe.Pointer(pPager)).Ffd)).FpMethods != uintptr(0)) {
		rc = _pagerOpentemp(tls, pPager, (*TPager)(unsafe.Pointer(pPager)).Ffd, int32((*TPager)(unsafe.Pointer(pPager)).FvfsFlags))
	}
	if rc == SQLITE_OK && (*TPager)(unsafe.Pointer(pPager)).FdbHintSize < (*TPager)(unsafe.Pointer(pPager)).FdbSize && ((*TPgHdr)(unsafe.Pointer(pList)).FpDirty != 0 || (*TPgHdr)(unsafe.Pointer(pList)).Fpgno > (*TPager)(unsafe.Pointer(pPager)).FdbHintSize) {
		bp := tls.Alloc(16)
		defer tls.Free(16)
		*(*Tsqlite3_int64)(unsafe.Pointer(bp)) = (*TPager)(unsafe.Pointer(pPager)).FpageSize * int64((*TPager)(unsafe.Pointer(pPager)).FdbSize)
		_sqlite3OsFileControlHint(tls, (*TPager)(unsafe.Pointer(pPager)).Ffd, int32(SQLITE_FCNTL_SIZE_HINT), bp)
		(*TPager)(unsafe.Pointer(pPager)).FdbHintSize = (*TPager)(unsafe.Pointer(pPager)).FdbSize
	}
	for rc == SQLITE_OK && pList != 0 {
		pgno = (*TPgHdr)(unsafe.Pointer(pList)).Fpgno
		if pgno <= (*TPager)(unsafe.Pointer(pPager)).FdbSize && 0 == int32((*TPgHdr)(unsafe.Pointer(pList)).Fflags)&16 {
			offset = int64(pgno-uint32(1)) * (*TPager)(unsafe.Pointer(pPager)).FpageSize
			if (*TPgHdr)(unsafe.Pointer(pList)).Fpgno == 1 {
				_pager_write_changecounter(tls, pList)
			}
			pData = (*TPgHdr)(unsafe.Pointer(pList)).FpData
			rc = _sqlite3OsWrite(tls, (*TPager)(unsafe.Pointer(pPager)).Ffd, pData, int32((*TPager)(unsafe.Pointer(pPager)).FpageSize), offset)
			if pgno == 1 {
				libc.Xmemcpy(tls, pPager+136, pData+24, uint64(16))
			}
			if pgno > (*TPager)(unsafe.Pointer(pPager)).FdbFileSize {
				(*TPager)(unsafe.Pointer(pPager)).FdbFileSize = pgno
			}
			*(*Tu32)(unsafe.Pointer(pPager + 248 + 2*4)) = *(*Tu32)(unsafe.Pointer(pPager + 248 + 2*4)) + 1
			_sqlite3BackupUpdate(tls, (*TPager)(unsafe.Pointer(pPager)).FpBackup, pgno, (*TPgHdr)(unsafe.Pointer(pList)).FpData)
		} else {
		}
		pList = (*TPgHdr)(unsafe.Pointer(pList)).FpDirty
	}
	return rc
}

func _readDbPage(tls *libc.TLS, pPg uintptr) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var dbFileVers, pPager uintptr
	var iOffset Ti64
	var rc int32
	var _ Tu32
	pPager = (*TPgHdr)(unsafe.Pointer(pPg)).FpPager
	rc = SQLITE_OK
	*(*Tu32)(unsafe.Pointer(bp)) = uint32(0)
	if (*TPager)(unsafe.Pointer(pPager)).FpWal != 0 {
		rc = _sqlite3WalFindFrame(tls, (*TPager)(unsafe.Pointer(pPager)).FpWal, (*TPgHdr)(unsafe.Pointer(pPg)).Fpgno, bp)
		if rc != 0 {
			return rc
		}
	}
	if *(*Tu32)(unsafe.Pointer(bp)) != 0 {
		rc = _sqlite3WalReadFrame(tls, (*TPager)(unsafe.Pointer(pPager)).FpWal, *(*Tu32)(unsafe.Pointer(bp)), int32((*TPager)(unsafe.Pointer(pPager)).FpageSize), (*TPgHdr)(unsafe.Pointer(pPg)).FpData)
	} else {
		iOffset = int64((*TPgHdr)(unsafe.Pointer(pPg)).Fpgno-uint32(1)) * (*TPager)(unsafe.Pointer(pPager)).FpageSize
		rc = _sqlite3OsRead(tls, (*TPager)(unsafe.Pointer(pPager)).Ffd, (*TPgHdr)(unsafe.Pointer(pPg)).FpData, int32((*TPager)(unsafe.Pointer(pPager)).FpageSize), iOffset)
		if rc == int32(522) {
			rc = SQLITE_OK
		}
	}
	if (*TPgHdr)(unsafe.Pointer(pPg)).Fpgno == 1 {
		if rc != 0 {
			libc.Xmemset(tls, pPager+136, int32(0xff), uint64(16))
		} else {
			dbFileVers = (*TPgHdr)(unsafe.Pointer(pPg)).FpData + 24
			libc.Xmemcpy(tls, pPager+136, dbFileVers, uint64(16))
		}
	}
	return rc
}

func _sqlite3JournalOpen(tls *libc.TLS, pVfs uintptr, zName uintptr, pJfd uintptr, flags int32, nSpill int32) (r int32) {
	var p uintptr
	p = pJfd
	*(*[80]byte)(unsafe.Pointer(p)) = [80]byte{}
	if nSpill == 0 {
		return _sqlite3OsOpen(tls, pVfs, zName, pJfd, flags, uintptr(0))
	}
	if nSpill > 0 {
		(*TMemJournal)(unsafe.Pointer(p)).FnChunkSize = nSpill
	} else {
		(*TMemJournal)(unsafe.Pointer(p)).FnChunkSize = int32(1016)
	}
	(*Tsqlite3_file)(unsafe.Pointer(pJfd)).FpMethods = uintptr(unsafe.Pointer(&_MemJournalMethods))
	(*TMemJournal)(unsafe.Pointer(p)).FnSpill = nSpill
	(*TMemJournal)(unsafe.Pointer(p)).Fflags = flags
	(*TMemJournal)(unsafe.Pointer(p)).FzJournal = zName
	(*TMemJournal)(unsafe.Pointer(p)).FpVfs = pVfs
	return SQLITE_OK
}

func _sqlite3PagerReadFileheader(tls *libc.TLS, pPager uintptr, N int32, pDest uintptr) (r int32) {
	var rc int32
	rc = SQLITE_OK
	libc.Xmemset(tls, pDest, 0, uint64(N))
	if (*Tsqlite3_file)(unsafe.Pointer((*TPager)(unsafe.Pointer(pPager)).Ffd)).FpMethods != 0 {
		rc = _sqlite3OsRead(tls, (*TPager)(unsafe.Pointer(pPager)).Ffd, pDest, N, 0)
		if rc == int32(522) {
			rc = SQLITE_OK
		}
	}
	return rc
}

func _sqlite3PagerSetPagesize(tls *libc.TLS, pPager uintptr, pPageSize unsafe.Pointer, nReserve int32) (r int32) {
	var pNew uintptr
	var pageSize Tu32
	var rc int32
	var _ Ti64
	rc = SQLITE_OK
	pageSize = *(*Tu32)(pPageSize)
	if (int32((*TPager)(unsafe.Pointer(pPager)).FmemDb) == 0 || (*TPager)(unsafe.Pointer(pPager)).FdbSize == 0) && _sqlite3PcacheRefCount(tls, (*TPager)(unsafe.Pointer(pPager)).FpPCache) == 0 && pageSize != 0 && pageSize != uint32((*TPager)(unsafe.Pointer(pPager)).FpageSize) {
		bp := tls.Alloc(16)
		defer tls.Free(16)
		pNew = uintptr(0)
		*(*Ti64)(unsafe.Pointer(bp)) = 0
		if int32((*TPager)(unsafe.Pointer(pPager)).FeState) > PAGER_OPEN && (*Tsqlite3_file)(unsafe.Pointer((*TPager)(unsafe.Pointer(pPager)).Ffd)).FpMethods != 0 {
			rc = _sqlite3OsFileSize(tls, (*TPager)(unsafe.Pointer(pPager)).Ffd, bp)
		}
		if rc == SQLITE_OK {
			pNew = _sqlite3PageMalloc(tls, int32(pageSize+8))
			if !(pNew != 0) {
				rc = int32(SQLITE_NOMEM)
			} else {
				*(*[8]byte)(unsafe.Pointer(pNew + uintptr(pageSize))) = [8]byte{}
			}
		}
		if rc == SQLITE_OK {
			_pager_reset(tls, pPager)
			rc = _sqlite3PcacheSetPageSize(tls, (*TPager)(unsafe.Pointer(pPager)).FpPCache, int32(pageSize))
		}
		if rc == SQLITE_OK {
			_sqlite3PageFree(tls, (*TPager)(unsafe.Pointer(pPager)).FpTmpSpace)
			(*TPager)(unsafe.Pointer(pPager)).FpTmpSpace = pNew
			(*TPager)(unsafe.Pointer(pPager)).FdbSize = uint32((*(*Ti64)(unsafe.Pointer(bp)) + int64(pageSize) - int64(1)) / int64(pageSize))
			(*TPager)(unsafe.Pointer(pPager)).FpageSize = int64(pageSize)
			(*TPager)(unsafe.Pointer(pPager)).FlckPgno = uint32(_sqlite3PendingByte)/pageSize + 1
		} else {
			_sqlite3PageFree(tls, pNew)
		}
	}
	*(*Tu32)(pPageSize) = uint32((*TPager)(unsafe.Pointer(pPager)).FpageSize)
	if rc == SQLITE_OK {
		if nReserve < 0 {
			nReserve = int32((*TPager)(unsafe.Pointer(pPager)).FnReserve)
		}
		(*TPager)(unsafe.Pointer(pPager)).FnReserve = int16(nReserve)
		_pagerFixMaplimit(tls, pPager)
	}
	return rc
}

func _sqlite3PcacheOpen(tls *libc.TLS, szPage int32, szExtra int32, bPurgeable int32, __ccgo_fp_xStress uintptr, pStress uintptr, p uintptr) (r int32) {
	*(*[80]byte)(unsafe.Pointer(p)) = [80]byte{}
	(*TPCache)(unsafe.Pointer(p)).FszPage = int32(1)
	(*TPCache)(unsafe.Pointer(p)).FszExtra = szExtra
	(*TPCache)(unsafe.Pointer(p)).FbPurgeable = uint8(bPurgeable)
	(*TPCache)(unsafe.Pointer(p)).FeCreate = uint8(2)
	(*TPCache)(unsafe.Pointer(p)).FxStress = __ccgo_fp_xStress
	(*TPCache)(unsafe.Pointer(p)).FpStress = pStress
	(*TPCache)(unsafe.Pointer(p)).FszCache = int32(100)
	(*TPCache)(unsafe.Pointer(p)).FszSpill = int32(1)
	return _sqlite3PcacheSetPageSize(tls, p, szPage)
}

func _sqlite3VdbeSorterInit(tls *libc.TLS, db uintptr, nField int32, pCsr uintptr) (r int32) {
	var i, nWorker, pgsz, rc, szKeyInfo, v2 int32
	var mxCache, sz Ti64
	var pBt, pKeyInfo, pSorter, pTask, v1 uintptr
	var szPma Tu32
	var v4 int64
	rc = SQLITE_OK
	if _sqlite3TempInMemory(tls, db) != 0 || int32(_sqlite3Config.FbCoreMutex) == 0 {
		nWorker = 0
	} else {
		nWorker = *(*int32)(unsafe.Pointer(db + 136 + 11*4))
	}
	szKeyInfo = int32(uint64(32) + uint64((*TKeyInfo)(unsafe.Pointer((*TVdbeCursor)(unsafe.Pointer(pCsr)).FpKeyInfo)).FnAllField)*uint64(8))
	sz = int64(uint64(96) + uint64(nWorker+int32(1))*uint64(104))
	pSorter = _sqlite3DbMallocZero(tls, db, uint64(sz+int64(szKeyInfo)))
	*(*uintptr)(unsafe.Pointer(pCsr + 48)) = pSorter
	if pSorter == 0 {
		rc = int32(SQLITE_NOMEM)
	} else {
		pBt = (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb))).FpBt
		v1 = pSorter + uintptr(sz)
		pKeyInfo = v1
		(*TVdbeSorter)(unsafe.Pointer(pSorter)).FpKeyInfo = v1
		libc.Xmemcpy(tls, pKeyInfo, (*TVdbeCursor)(unsafe.Pointer(pCsr)).FpKeyInfo, uint64(szKeyInfo))
		(*TKeyInfo)(unsafe.Pointer(pKeyInfo)).Fdb = uintptr(0)
		if nField != 0 && nWorker == 0 {
			(*TKeyInfo)(unsafe.Pointer(pKeyInfo)).FnKeyField = uint16(nField)
		}
		_sqlite3BtreeEnter(tls, pBt)
		v2 = _sqlite3BtreeGetPageSize(tls, pBt)
		pgsz = v2
		(*TVdbeSorter)(unsafe.Pointer(pSorter)).Fpgsz = v2
		_sqlite3BtreeLeave(tls, pBt)
		(*TVdbeSorter)(unsafe.Pointer(pSorter)).FnTask = uint8(nWorker + 1)
		(*TVdbeSorter)(unsafe.Pointer(pSorter)).FiPrev = uint8(nWorker - int32(1))
		(*TVdbeSorter)(unsafe.Pointer(pSorter)).FbUseThreads = libc.BoolUint8(int32((*TVdbeSorter)(unsafe.Pointer(pSorter)).FnTask) > int32(1))
		(*TVdbeSorter)(unsafe.Pointer(pSorter)).Fdb = db
		i = 0
		for {
			if !(i < int32((*TVdbeSorter)(unsafe.Pointer(pSorter)).FnTask)) {
				break
			}
			pTask = pSorter + 96 + uintptr(i)*104
			(*TSortSubtask)(unsafe.Pointer(pTask)).FpSorter = pSorter
			goto _3
		_3:
			;
			i = i + 1
		}
		if !(_sqlite3TempInMemory(tls, db) != 0) {
			szPma = _sqlite3Config.FszPma
			(*TVdbeSorter)(unsafe.Pointer(pSorter)).FmnPmaSize = int32(szPma * uint32(pgsz))
			mxCache = int64((*TSchema)(unsafe.Pointer((*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb))).FpSchema)).Fcache_size)
			if mxCache < 0 {
				mxCache = mxCache * -1024
			} else {
				mxCache = mxCache * int64(pgsz)
			}
			if mxCache < int64(536870912) {
				v4 = mxCache
			} else {
				v4 = int64(536870912)
			}
			mxCache = v4
			if (*TVdbeSorter)(unsafe.Pointer(pSorter)).FmnPmaSize > int32(mxCache) {
				v2 = (*TVdbeSorter)(unsafe.Pointer(pSorter)).FmnPmaSize
			} else {
				v2 = int32(mxCache)
			}
			(*TVdbeSorter)(unsafe.Pointer(pSorter)).FmxPmaSize = v2
			if int32(_sqlite3Config.FbSmallMalloc) == 0 {
				(*TVdbeSorter)(unsafe.Pointer(pSorter)).FnMemory = pgsz
				(*TVdbeSorter)(unsafe.Pointer(pSorter)).Flist.FaMemory = _sqlite3Malloc(tls, uint64(pgsz))
				if !((*TVdbeSorter)(unsafe.Pointer(pSorter)).Flist.FaMemory != 0) {
					rc = int32(SQLITE_NOMEM)
				}
			}
		}
		if int32((*TKeyInfo)(unsafe.Pointer(pKeyInfo)).FnAllField) < 13 && (*(*uintptr)(unsafe.Pointer(pKeyInfo + 32)) == 0 || *(*uintptr)(unsafe.Pointer(pKeyInfo + 32)) == (*Tsqlite3)(unsafe.Pointer(db)).FpDfltColl) && int32(*(*Tu8)(unsafe.Pointer((*TKeyInfo)(unsafe.Pointer(pKeyInfo)).FaSortFlags)))&2 == 0 {
			(*TVdbeSorter)(unsafe.Pointer(pSorter)).FtypeMask = uint8(7)
		}
	}
	return rc
}

func _sqlite3WalReadFrame(tls *libc.TLS, pWal uintptr, iRead Tu32, nOut int32, pOut uintptr) (r int32) {
	var iOffset Ti64
	var sz int32
	sz = int32((*TWal)(unsafe.Pointer(pWal)).Fhdr.FszPage)
	sz = sz&65024 + sz&1<<16
	if nOut > sz {
		libc.Xmemset(tls, pOut+uintptr(sz), 0, uint64(nOut-sz))
		nOut = sz
	}
	iOffset = int64(WAL_HDRSIZE) + int64(iRead-uint32(1))*int64(sz+int32(24)) + 24
	return _sqlite3OsRead(tls, (*TWal)(unsafe.Pointer(pWal)).FpWalFd, pOut, nOut, iOffset)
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
	libc.Xmemset(tls, (*(*TWalHashLoc)(unsafe.Pointer(bp))).FaPgno+uintptr(iLimit)*4, 0, uint64(nByte))
}

func Xsqlite3_db_config(tls *libc.TLS, db uintptr, op int32, va uintptr) (r int32) {
	var ap Tva_list
	var cnt, nIn, onoff, rc, sz int32
	var i uint32
	var oldFlags Tu64
	var pBuf, pOut, pRes uintptr
	Xsqlite3_mutex_enter(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	ap = va
	switch op {
	case int32(SQLITE_DBCONFIG_MAINDBNAME):
		(*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb))).FzDbSName = libc.VaUintptr(&ap)
		rc = SQLITE_OK
	case int32(SQLITE_DBCONFIG_LOOKASIDE):
		pBuf = libc.VaUintptr(&ap)
		sz = libc.VaInt32(&ap)
		cnt = libc.VaInt32(&ap)
		rc = _setupLookaside(tls, db, pBuf, sz, cnt)
	case int32(SQLITE_DBCONFIG_FP_DIGITS):
		nIn = libc.VaInt32(&ap)
		pOut = libc.VaUintptr(&ap)
		if nIn > 3 && nIn < 24 {
			(*Tsqlite3)(unsafe.Pointer(db)).FnFpDigit = uint8(nIn)
		}
		if pOut != 0 {
			*(*int32)(unsafe.Pointer(pOut)) = int32((*Tsqlite3)(unsafe.Pointer(db)).FnFpDigit)
		}
		rc = SQLITE_OK
	default:
		rc = int32(SQLITE_ERROR)
		i = uint32(0)
		for {
			if !(i < uint32(int32(uint64(336)/uint64(16)))) {
				break
			}
			if _aFlagOp[i].Fop == op {
				onoff = libc.VaInt32(&ap)
				pRes = libc.VaUintptr(&ap)
				oldFlags = (*Tsqlite3)(unsafe.Pointer(db)).Fflags
				if onoff > 0 {
					*(*Tu64)(unsafe.Pointer(db + 48)) |= _aFlagOp[i].Fmask
				} else {
					if onoff == 0 {
						*(*Tu64)(unsafe.Pointer(db + 48)) &= ^_aFlagOp[i].Fmask
					}
				}
				if oldFlags != (*Tsqlite3)(unsafe.Pointer(db)).Fflags {
					_sqlite3ExpirePreparedStatements(tls, db, 0)
				}
				if pRes != 0 {
					*(*int32)(unsafe.Pointer(pRes)) = libc.BoolInt32((*Tsqlite3)(unsafe.Pointer(db)).Fflags&_aFlagOp[i].Fmask != 0)
				}
				rc = SQLITE_OK
				break
			}
			goto _1
		_1:
			;
			i = i + 1
		}
		break
	}
	Xsqlite3_mutex_leave(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	return rc
}

func _balance(tls *libc.TLS, pCur uintptr) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var iIdx, iPage, rc, v1, v2 int32
	var pFree, pPage, pParent, pSpace uintptr
	var v3 bool
	var _ [13]Tu8
	rc = SQLITE_OK
	pFree = uintptr(0)
	for cond := true; cond; cond = rc == SQLITE_OK {
		pPage = (*TBtCursor)(unsafe.Pointer(pCur)).FpPage
		if (*TMemPage)(unsafe.Pointer(pPage)).FnFree < 0 && _btreeComputeFreeSpace(tls, pPage) != 0 {
			break
		}
		if int32((*TMemPage)(unsafe.Pointer(pPage)).FnOverflow) == 0 && (*TMemPage)(unsafe.Pointer(pPage)).FnFree*3 <= int32((*TBtShared)(unsafe.Pointer((*TBtCursor)(unsafe.Pointer(pCur)).FpBt)).FusableSize)*2 {
			break
		} else {
			v1 = int32((*TBtCursor)(unsafe.Pointer(pCur)).FiPage)
			iPage = v1
			if v1 == 0 {
				if v3 = (*TMemPage)(unsafe.Pointer(pPage)).FnOverflow != 0; v3 {
					v2 = _anotherValidCursor(tls, pCur)
					rc = v2
				}
				if v3 && v2 == SQLITE_OK {
					rc = _balance_deeper(tls, pPage, pCur+144+1*8)
					if rc == SQLITE_OK {
						(*TBtCursor)(unsafe.Pointer(pCur)).FiPage = int8(1)
						(*TBtCursor)(unsafe.Pointer(pCur)).Fix = uint16(0)
						*(*Tu16)(unsafe.Pointer(pCur + 88)) = uint16(0)
						*(*uintptr)(unsafe.Pointer(pCur + 144)) = pPage
						(*TBtCursor)(unsafe.Pointer(pCur)).FpPage = *(*uintptr)(unsafe.Pointer(pCur + 144 + 1*8))
					}
				} else {
					break
				}
			} else {
				if _sqlite3PagerPageRefcount(tls, (*TMemPage)(unsafe.Pointer(pPage)).FpDbPage) > 1 {
					rc = _sqlite3CorruptError(tls, int32(82352))
				} else {
					pParent = *(*uintptr)(unsafe.Pointer(pCur + 144 + uintptr(iPage-1)*8))
					iIdx = int32(*(*Tu16)(unsafe.Pointer(pCur + 88 + uintptr(iPage-1)*2)))
					rc = _sqlite3PagerWrite(tls, (*TMemPage)(unsafe.Pointer(pParent)).FpDbPage)
					if rc == SQLITE_OK && (*TMemPage)(unsafe.Pointer(pParent)).FnFree < 0 {
						rc = _btreeComputeFreeSpace(tls, pParent)
					}
					if rc == SQLITE_OK {
						if (*TMemPage)(unsafe.Pointer(pPage)).FintKeyLeaf != 0 && int32((*TMemPage)(unsafe.Pointer(pPage)).FnOverflow) == 1 && int32(*(*Tu16)(unsafe.Pointer(pPage + 28))) == int32((*TMemPage)(unsafe.Pointer(pPage)).FnCell) && (*TMemPage)(unsafe.Pointer(pParent)).Fpgno != 1 && int32((*TMemPage)(unsafe.Pointer(pParent)).FnCell) == iIdx {
							rc = _balance_quick(tls, pParent, pPage, bp)
						} else {
							pSpace = _sqlite3PageMalloc(tls, int32((*TBtShared)(unsafe.Pointer((*TBtCursor)(unsafe.Pointer(pCur)).FpBt)).FpageSize))
							rc = _balance_nonroot(tls, pParent, iIdx, pSpace, libc.BoolInt32(iPage == 1), int32((*TBtCursor)(unsafe.Pointer(pCur)).Fhints)&1)
							if pFree != 0 {
								_sqlite3PageFree(tls, pFree)
							}
							pFree = pSpace
						}
					}
					(*TMemPage)(unsafe.Pointer(pPage)).FnOverflow = uint8(0)
					_releasePage(tls, pPage)
					(*TBtCursor)(unsafe.Pointer(pCur)).FiPage = (*TBtCursor)(unsafe.Pointer(pCur)).FiPage - 1
					(*TBtCursor)(unsafe.Pointer(pCur)).FpPage = *(*uintptr)(unsafe.Pointer(pCur + 144 + uintptr((*TBtCursor)(unsafe.Pointer(pCur)).FiPage)*8))
				}
			}
		}
	}
	if pFree != 0 {
		_sqlite3PageFree(tls, pFree)
	}
	return rc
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

func _dbpageFilter(tls *libc.TLS, pCursor uintptr, idxNum int32, idxStr uintptr, argc int32, argv uintptr) (r int32) {
	var db, pBt, pCsr, pTab, zSchema uintptr
	var iPg Ti64
	var rc int32
	pCsr = pCursor
	pTab = (*Tsqlite3_vtab_cursor)(unsafe.Pointer(pCursor)).FpVtab
	db = (*TDbpageTable)(unsafe.Pointer(pTab)).Fdb
	_ = idxStr
	_ = argc
	(*TDbpageCursor)(unsafe.Pointer(pCsr)).Fpgno = uint32(1)
	(*TDbpageCursor)(unsafe.Pointer(pCsr)).FmxPgno = uint32(0)
	if idxNum&2 != 0 {
		zSchema = Xsqlite3_value_text(tls, *(*uintptr)(unsafe.Pointer(argv)))
		(*TDbpageCursor)(unsafe.Pointer(pCsr)).FiDb = _sqlite3FindDbName(tls, db, zSchema)
		if (*TDbpageCursor)(unsafe.Pointer(pCsr)).FiDb < 0 {
			return SQLITE_OK
		}
	} else {
		(*TDbpageCursor)(unsafe.Pointer(pCsr)).FiDb = 0
	}
	pBt = (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr((*TDbpageCursor)(unsafe.Pointer(pCsr)).FiDb)*32))).FpBt
	if pBt == 0 {
		return SQLITE_OK
	}
	(*TDbpageCursor)(unsafe.Pointer(pCsr)).FpPager = _sqlite3BtreePager(tls, pBt)
	(*TDbpageCursor)(unsafe.Pointer(pCsr)).FszPage = _sqlite3BtreeGetPageSize(tls, pBt)
	(*TDbpageCursor)(unsafe.Pointer(pCsr)).FmxPgno = _sqlite3BtreeLastPage(tls, pBt)
	if idxNum&1 != 0 {
		iPg = Xsqlite3_value_int64(tls, *(*uintptr)(unsafe.Pointer(argv + uintptr(idxNum>>1)*8)))
		if iPg < 1 || iPg > int64((*TDbpageCursor)(unsafe.Pointer(pCsr)).FmxPgno) {
			(*TDbpageCursor)(unsafe.Pointer(pCsr)).Fpgno = uint32(1)
			(*TDbpageCursor)(unsafe.Pointer(pCsr)).FmxPgno = uint32(0)
		} else {
			(*TDbpageCursor)(unsafe.Pointer(pCsr)).Fpgno = uint32(iPg)
			(*TDbpageCursor)(unsafe.Pointer(pCsr)).FmxPgno = (*TDbpageCursor)(unsafe.Pointer(pCsr)).Fpgno
		}
	} else {
	}
	if (*TDbpageCursor)(unsafe.Pointer(pCsr)).FpPage1 != 0 {
		_sqlite3PagerUnrefPageOne(tls, (*TDbpageCursor)(unsafe.Pointer(pCsr)).FpPage1)
	}
	rc = _sqlite3PagerGet(tls, (*TDbpageCursor)(unsafe.Pointer(pCsr)).FpPager, uint32(1), pCsr+24, 0)
	return rc
}

func _fts5IndexFindDeleteMerge(tls *libc.TLS, p uintptr, pStruct uintptr) (r int32) {
	var iRet, iSeg, ii, nBest, nPercent int32
	var nEntry, nTomb Ti64
	var pConfig, pLvl uintptr
	pConfig = (*TFts5Index)(unsafe.Pointer(p)).FpConfig
	iRet = -int32(1)
	if (*TFts5Config)(unsafe.Pointer(pConfig)).FbContentlessDelete != 0 && (*TFts5Config)(unsafe.Pointer(pConfig)).FnDeleteMerge > 0 {
		nBest = 0
		ii = 0
		for {
			if !(ii < (*TFts5Structure)(unsafe.Pointer(pStruct)).FnLevel) {
				break
			}
			pLvl = pStruct + 32 + uintptr(ii)*16
			nEntry = 0
			nTomb = 0
			iSeg = 0
			for {
				if !(iSeg < (*TFts5StructureLevel)(unsafe.Pointer(pLvl)).FnSeg) {
					break
				}
				nEntry = int64(uint64(nEntry) + (*(*TFts5StructureSegment)(unsafe.Pointer((*TFts5StructureLevel)(unsafe.Pointer(pLvl)).FaSeg + uintptr(iSeg)*56))).FnEntry)
				nTomb = int64(uint64(nTomb) + (*(*TFts5StructureSegment)(unsafe.Pointer((*TFts5StructureLevel)(unsafe.Pointer(pLvl)).FaSeg + uintptr(iSeg)*56))).FnEntryTombstone)
				goto _2
			_2:
				;
				iSeg = iSeg + 1
			}
			if nEntry > 0 {
				nPercent = int32(nTomb * 100 / nEntry)
				if nPercent >= (*TFts5Config)(unsafe.Pointer(pConfig)).FnDeleteMerge && nPercent > nBest {
					iRet = ii
					nBest = nPercent
				}
			}
			if (*TFts5StructureLevel)(unsafe.Pointer(pLvl)).FnMerge != 0 {
				break
			}
			goto _1
		_1:
			;
			ii = ii + 1
		}
	}
	return iRet
}

func _jsonAfterEditSizeAdjust(tls *libc.TLS, pParse uintptr, iRoot Tu32) {
	var nBlob, sz Tu32
	sz = uint32(0)
	nBlob = (*TJsonParse)(unsafe.Pointer(pParse)).FnBlob
	(*TJsonParse)(unsafe.Pointer(pParse)).FnBlob = (*TJsonParse)(unsafe.Pointer(pParse)).FnBlobAlloc
	_jsonbPayloadSize(tls, unsafe.Pointer(pParse), iRoot, unsafe.Pointer(&sz))
	(*TJsonParse)(unsafe.Pointer(pParse)).FnBlob = nBlob
	sz = sz + uint32((*TJsonParse)(unsafe.Pointer(pParse)).Fdelta)
	*(*int32)(unsafe.Pointer(pParse + 52)) += _jsonBlobChangePayloadSize(tls, pParse, iRoot, sz)
}

func _jsonArgIsJsonb(tls *libc.TLS, pArg uintptr, p unsafe.Pointer) (r int32) {
	var c, v1 Tu8
	var n, sz, v3 Tu32
	var v2, v4 bool
	sz = uint32(0)
	if Xsqlite3_value_type(tls, pArg) != 4 {
		return 0
	}
	*(*uintptr)(p) = Xsqlite3_value_blob(tls, pArg)
	*(*Tu32)(unsafe.Add(p, 8)) = uint32(Xsqlite3_value_bytes(tls, pArg))
	if v2 = *(*Tu32)(unsafe.Add(p, 8)) > 0 && *(*uintptr)(p) != 0; v2 {
		v1 = *(*Tu8)(unsafe.Pointer(*(*uintptr)(p)))
		c = v1
	}
	if v4 = v2 && int32(v1)&15 <= 12; v4 {
		v3 = _jsonbPayloadSize(tls, p, uint32(0), unsafe.Pointer(&sz))
		n = v3
	}
	if v4 && v3 > 0 && sz+n == *(*Tu32)(unsafe.Add(p, 8)) && (int32(c)&15 > 2 || sz == 0) && (sz > 7 || int32(c) != 123 && int32(c) != 91 && !(int32(_sqlite3CtypeMap[c])&int32(4) != 0) || _jsonbValidityCheck(tls, p, uint32(0), *(*Tu32)(unsafe.Add(p, 8)), uint32(1)) == 0) {
		return int32(1)
	}
	*(*uintptr)(p) = uintptr(0)
	*(*Tu32)(unsafe.Add(p, 8)) = uint32(0)
	return 0
}

func _jsonBlobExpandAndAppendOneByte(tls *libc.TLS, pParse uintptr, c Tu8) {
	var v1 Tu32
	var v2 uintptr
	_jsonBlobExpand(tls, pParse, uint64((*TJsonParse)(unsafe.Pointer(pParse)).FnBlob)+1)
	if int32((*TJsonParse)(unsafe.Pointer(pParse)).Foom) == 0 {
		v2 = pParse + 8
		v1 = *(*Tu32)(unsafe.Pointer(v2))
		*(*Tu32)(unsafe.Pointer(v2)) = *(*Tu32)(unsafe.Pointer(v2)) + 1
		*(*Tu8)(unsafe.Pointer((*TJsonParse)(unsafe.Pointer(pParse)).FaBlob + uintptr(v1))) = c
	}
}

func _jsonEachNext(tls *libc.TLS, cur uintptr) (r int32) {
	var i, i1, iVal, n, n1, sz, sz1 Tu32
	var levelChange, x Tu8
	var nNew Tu64
	var p, pNew, pParent, pParent1 uintptr
	var rc int32
	p = cur
	rc = SQLITE_OK
	if (*TJsonEachCursor)(unsafe.Pointer(p)).FbRecursive != 0 {
		levelChange = uint8(0)
		sz = uint32(0)
		i = uint32(_jsonSkipLabel(tls, p))
		x = uint8(int32(*(*Tu8)(unsafe.Pointer((*TJsonEachCursor)(unsafe.Pointer(p)).FsParse.FaBlob + uintptr(i)))) & 15)
		n = _jsonbPayloadSize(tls, unsafe.Pointer(p+192), i, unsafe.Pointer(&sz))
		if n == 0 {
			return _jsonEachMalformedInput(tls, cur)
		}
		if int32(x) == 12 || int32(x) == 11 {
			if (*TJsonEachCursor)(unsafe.Pointer(p)).FnParent >= (*TJsonEachCursor)(unsafe.Pointer(p)).FnParentAlloc {
				nNew = uint64((*TJsonEachCursor)(unsafe.Pointer(p)).FnParentAlloc*2 + 3)
				pNew = _sqlite3DbRealloc(tls, (*TJsonEachCursor)(unsafe.Pointer(p)).Fdb, (*TJsonEachCursor)(unsafe.Pointer(p)).FaParent, uint64(24)*nNew)
				if pNew == 0 {
					return int32(SQLITE_NOMEM)
				}
				(*TJsonEachCursor)(unsafe.Pointer(p)).FnParentAlloc = uint32(nNew)
				(*TJsonEachCursor)(unsafe.Pointer(p)).FaParent = pNew
			}
			levelChange = uint8(1)
			pParent = (*TJsonEachCursor)(unsafe.Pointer(p)).FaParent + uintptr((*TJsonEachCursor)(unsafe.Pointer(p)).FnParent)*24
			(*TJsonParent)(unsafe.Pointer(pParent)).FiHead = (*TJsonEachCursor)(unsafe.Pointer(p)).Fi
			(*TJsonParent)(unsafe.Pointer(pParent)).FiValue = i
			(*TJsonParent)(unsafe.Pointer(pParent)).FiEnd = i + n + sz
			(*TJsonParent)(unsafe.Pointer(pParent)).FiKey = int64(-int32(1))
			(*TJsonParent)(unsafe.Pointer(pParent)).FnPath = uint32((*TJsonEachCursor)(unsafe.Pointer(p)).Fpath.FnUsed)
			if (*TJsonEachCursor)(unsafe.Pointer(p)).FeType != 0 && (*TJsonEachCursor)(unsafe.Pointer(p)).FnParent != 0 {
				_jsonAppendPathName(tls, p)
				if (*TJsonEachCursor)(unsafe.Pointer(p)).Fpath.FeErr != 0 {
					rc = int32(SQLITE_NOMEM)
				}
			}
			(*TJsonEachCursor)(unsafe.Pointer(p)).FnParent = (*TJsonEachCursor)(unsafe.Pointer(p)).FnParent + 1
			(*TJsonEachCursor)(unsafe.Pointer(p)).Fi = i + n
		} else {
			(*TJsonEachCursor)(unsafe.Pointer(p)).Fi = i + n + sz
		}
		for (*TJsonEachCursor)(unsafe.Pointer(p)).FnParent > 0 && (*TJsonEachCursor)(unsafe.Pointer(p)).Fi >= (*(*TJsonParent)(unsafe.Pointer((*TJsonEachCursor)(unsafe.Pointer(p)).FaParent + uintptr((*TJsonEachCursor)(unsafe.Pointer(p)).FnParent-1)*24))).FiEnd {
			(*TJsonEachCursor)(unsafe.Pointer(p)).FnParent = (*TJsonEachCursor)(unsafe.Pointer(p)).FnParent - 1
			(*TJsonEachCursor)(unsafe.Pointer(p)).Fpath.FnUsed = uint64((*(*TJsonParent)(unsafe.Pointer((*TJsonEachCursor)(unsafe.Pointer(p)).FaParent + uintptr((*TJsonEachCursor)(unsafe.Pointer(p)).FnParent)*24))).FnPath)
			levelChange = uint8(1)
		}
		if levelChange != 0 {
			if (*TJsonEachCursor)(unsafe.Pointer(p)).FnParent > 0 {
				pParent1 = (*TJsonEachCursor)(unsafe.Pointer(p)).FaParent + uintptr((*TJsonEachCursor)(unsafe.Pointer(p)).FnParent-1)*24
				iVal = (*TJsonParent)(unsafe.Pointer(pParent1)).FiValue
				(*TJsonEachCursor)(unsafe.Pointer(p)).FeType = uint8(int32(*(*Tu8)(unsafe.Pointer((*TJsonEachCursor)(unsafe.Pointer(p)).FsParse.FaBlob + uintptr(iVal)))) & 15)
			} else {
				(*TJsonEachCursor)(unsafe.Pointer(p)).FeType = uint8(0)
			}
		}
	} else {
		sz1 = uint32(0)
		i1 = uint32(_jsonSkipLabel(tls, p))
		n1 = _jsonbPayloadSize(tls, unsafe.Pointer(p+192), i1, unsafe.Pointer(&sz1))
		if n1 == 0 {
			return _jsonEachMalformedInput(tls, cur)
		}
		(*TJsonEachCursor)(unsafe.Pointer(p)).Fi = i1 + n1 + sz1
	}
	if int32((*TJsonEachCursor)(unsafe.Pointer(p)).FeType) == 11 && (*TJsonEachCursor)(unsafe.Pointer(p)).FnParent != 0 {
		(*(*TJsonParent)(unsafe.Pointer((*TJsonEachCursor)(unsafe.Pointer(p)).FaParent + uintptr((*TJsonEachCursor)(unsafe.Pointer(p)).FnParent-1)*24))).FiKey = (*(*TJsonParent)(unsafe.Pointer((*TJsonEachCursor)(unsafe.Pointer(p)).FaParent + uintptr((*TJsonEachCursor)(unsafe.Pointer(p)).FnParent-1)*24))).FiKey + 1
	}
	(*TJsonEachCursor)(unsafe.Pointer(p)).FiRowid = (*TJsonEachCursor)(unsafe.Pointer(p)).FiRowid + 1
	return rc
}

func _jsonPrintf(tls *libc.TLS, N int32, p uintptr, zFormat uintptr, va uintptr) {
	var ap Tva_list
	if (*TJsonString)(unsafe.Pointer(p)).FnUsed+uint64(N) >= (*TJsonString)(unsafe.Pointer(p)).FnAlloc && _jsonStringGrow(tls, p, uint32(N)) != 0 {
		return
	}
	ap = va
	Xsqlite3_vsnprintf(tls, N, (*TJsonString)(unsafe.Pointer(p)).FzBuf+uintptr((*TJsonString)(unsafe.Pointer(p)).FnUsed), zFormat, ap)
	*(*Tu64)(unsafe.Pointer(p + 24)) += uint64(int32(libc.Xstrlen(tls, (*TJsonString)(unsafe.Pointer(p)).FzBuf+uintptr((*TJsonString)(unsafe.Pointer(p)).FnUsed))))
}

func _jsonReturnParse(tls *libc.TLS, ctx uintptr, p uintptr) {
	bp := tls.Alloc(144)
	defer tls.Free(144)
	var flgs int32
	var _ TJsonString
	if (*TJsonParse)(unsafe.Pointer(p)).Foom != 0 {
		Xsqlite3_result_error_nomem(tls, ctx)
		return
	}
	flgs = int32(int64(Xsqlite3_user_data(tls, ctx)))
	if flgs&16 != 0 {
		if (*TJsonParse)(unsafe.Pointer(p)).FnBlobAlloc > 0 && !((*TJsonParse)(unsafe.Pointer(p)).FbReadOnly != 0) {
			Xsqlite3_result_blob(tls, ctx, (*TJsonParse)(unsafe.Pointer(p)).FaBlob, int32((*TJsonParse)(unsafe.Pointer(p)).FnBlob), __ccgo_fp(callback_sqlite3RowSetClear()))
			(*TJsonParse)(unsafe.Pointer(p)).FnBlobAlloc = uint32(0)
		} else {
			Xsqlite3_result_blob(tls, ctx, (*TJsonParse)(unsafe.Pointer(p)).FaBlob, int32((*TJsonParse)(unsafe.Pointer(p)).FnBlob), uintptr(18446744073709551615))
		}
	} else {
		_jsonStringInit(tls, bp, ctx)
		(*TJsonParse)(unsafe.Pointer(p)).Fdelta = 0
		_jsonTranslateBlobToText(tls, p, uint32(0), bp)
		_jsonReturnString(tls, bp, p, ctx)
		Xsqlite3_result_subtype(tls, ctx, uint32(JSON_SUBTYPE))
	}
}

func _jsonSkipLabel(tls *libc.TLS, p uintptr) (r int32) {
	var n, sz Tu32
	if int32((*TJsonEachCursor)(unsafe.Pointer(p)).FeType) == 12 {
		sz = uint32(0)
		n = _jsonbPayloadSize(tls, unsafe.Pointer(p+192), (*TJsonEachCursor)(unsafe.Pointer(p)).Fi, unsafe.Pointer(&sz))
		sz = sz + ((*TJsonEachCursor)(unsafe.Pointer(p)).Fi + n)
		if sz >= (*TJsonEachCursor)(unsafe.Pointer(p)).FsParse.FnBlob {
			sz = (*TJsonEachCursor)(unsafe.Pointer(p)).Fi
		}
		return int32(sz)
	} else {
		return int32((*TJsonEachCursor)(unsafe.Pointer(p)).Fi)
	}
	return r
}

func _jsonbPayloadSize(tls *libc.TLS, pParse unsafe.Pointer, i Tu32, pSz unsafe.Pointer) (r Tu32) {
	var n, sz Tu32
	var x, v1 Tu8
	if i >= *(*Tu32)(unsafe.Add(pParse, 8)) {
		*(*Tu32)(pSz) = uint32(0)
		return uint32(0)
	} else {
		v1 = uint8(int32(*(*Tu8)(unsafe.Pointer(*(*uintptr)(pParse) + uintptr(i)))) >> int32(4))
		x = v1
		if int32(v1) <= 11 {
			sz = uint32(x)
			n = uint32(1)
		} else {
			if int32(x) == 12 {
				if i+1 >= *(*Tu32)(unsafe.Add(pParse, 8)) {
					*(*Tu32)(pSz) = uint32(0)
					return uint32(0)
				}
				sz = uint32(*(*Tu8)(unsafe.Pointer(*(*uintptr)(pParse) + uintptr(i+1))))
				n = uint32(2)
			} else {
				return _jsonbPayloadSizeWide(tls, pParse, i, pSz, x)
			}
		}
	}
	if int64(i)+int64(sz)+int64(n) > int64(*(*Tu32)(unsafe.Add(pParse, 8))) && int64(i)+int64(sz)+int64(n) > int64(*(*Tu32)(unsafe.Add(pParse, 8))-uint32(*(*int32)(unsafe.Add(pParse, 52)))) {
		*(*Tu32)(pSz) = uint32(0)
		return uint32(0)
	}
	*(*Tu32)(pSz) = sz
	return n
}

func _jsonbPayloadSizeWide(tls *libc.TLS, pParse unsafe.Pointer, i Tu32, pSz unsafe.Pointer, x Tu8) (r Tu32) {
	var n, sz Tu32
	if int32(x) == 13 {
		if i+2 >= *(*Tu32)(unsafe.Add(pParse, 8)) {
			*(*Tu32)(pSz) = uint32(0)
			return uint32(0)
		}
		sz = uint32(int32(*(*Tu8)(unsafe.Pointer(*(*uintptr)(pParse) + uintptr(i+1))))<<8 + int32(*(*Tu8)(unsafe.Pointer(*(*uintptr)(pParse) + uintptr(i+2)))))
		n = uint32(3)
	} else {
		if int32(x) == 14 {
			if i+4 >= *(*Tu32)(unsafe.Add(pParse, 8)) {
				*(*Tu32)(pSz) = uint32(0)
				return uint32(0)
			}
			sz = uint32(*(*Tu8)(unsafe.Pointer(*(*uintptr)(pParse) + uintptr(i+1))))<<int32(24) + uint32(int32(*(*Tu8)(unsafe.Pointer(*(*uintptr)(pParse) + uintptr(i+2))))<<int32(16)) + uint32(int32(*(*Tu8)(unsafe.Pointer(*(*uintptr)(pParse) + uintptr(i+3))))<<int32(8)) + uint32(*(*Tu8)(unsafe.Pointer(*(*uintptr)(pParse) + uintptr(i+4))))
			n = uint32(5)
		} else {
			if i+8 >= *(*Tu32)(unsafe.Add(pParse, 8)) || int32(*(*Tu8)(unsafe.Pointer(*(*uintptr)(pParse) + uintptr(i+1)))) != 0 || int32(*(*Tu8)(unsafe.Pointer(*(*uintptr)(pParse) + uintptr(i+2)))) != 0 || int32(*(*Tu8)(unsafe.Pointer(*(*uintptr)(pParse) + uintptr(i+3)))) != 0 || int32(*(*Tu8)(unsafe.Pointer(*(*uintptr)(pParse) + uintptr(i+4)))) != 0 {
				*(*Tu32)(pSz) = uint32(0)
				return uint32(0)
			}
			sz = uint32(*(*Tu8)(unsafe.Pointer(*(*uintptr)(pParse) + uintptr(i+5))))<<int32(24) + uint32(int32(*(*Tu8)(unsafe.Pointer(*(*uintptr)(pParse) + uintptr(i+6))))<<int32(16)) + uint32(int32(*(*Tu8)(unsafe.Pointer(*(*uintptr)(pParse) + uintptr(i+7))))<<int32(8)) + uint32(*(*Tu8)(unsafe.Pointer(*(*uintptr)(pParse) + uintptr(i+8))))
			n = uint32(9)
		}
	}
	if int64(i)+int64(sz)+int64(n) > int64(*(*Tu32)(unsafe.Add(pParse, 8))) && int64(i)+int64(sz)+int64(n) > int64(*(*Tu32)(unsafe.Add(pParse, 8))-uint32(*(*int32)(unsafe.Add(pParse, 52)))) {
		*(*Tu32)(pSz) = uint32(0)
		return uint32(0)
	}
	*(*Tu32)(pSz) = sz
	return n
}

func _out2Prerelease(tls *libc.TLS, p uintptr, pOp uintptr) (r uintptr) {
	var pOut uintptr
	pOut = (*TVdbe)(unsafe.Pointer(p)).FaMem + uintptr((*TVdbeOp)(unsafe.Pointer(pOp)).Fp2)*56
	if int32((*TMem)(unsafe.Pointer(pOut)).Fflags)&int32(36864) != 0 {
		return _out2PrereleaseWithClear(tls, pOut)
	} else {
		(*TMem)(unsafe.Pointer(pOut)).Fflags = uint16(MEM_Int)
		return pOut
	}
	return r
}

func _pagerPlaybackSavepoint(tls *libc.TLS, pPager uintptr, pSavepoint uintptr) (r int32) {
	var dummy, ii, ii1, nJRec Tu32
	var iHdrOff, offset, szJ Ti64
	var pDone uintptr
	var rc int32
	var v1 uint32
	var v2 int64
	rc = SQLITE_OK
	pDone = uintptr(0)
	if pSavepoint != 0 {
		pDone = _sqlite3BitvecCreate(tls, (*TPagerSavepoint)(unsafe.Pointer(pSavepoint)).FnOrig)
		if !(pDone != 0) {
			return int32(SQLITE_NOMEM)
		}
	}
	if pSavepoint != 0 {
		v1 = (*TPagerSavepoint)(unsafe.Pointer(pSavepoint)).FnOrig
	} else {
		v1 = (*TPager)(unsafe.Pointer(pPager)).FdbOrigSize
	}
	(*TPager)(unsafe.Pointer(pPager)).FdbSize = v1
	(*TPager)(unsafe.Pointer(pPager)).FchangeCountDone = (*TPager)(unsafe.Pointer(pPager)).FtempFile
	if !(pSavepoint != 0) && (*TPager)(unsafe.Pointer(pPager)).FpWal != 0 {
		return _pagerRollbackWal(tls, pPager)
	}
	szJ = (*TPager)(unsafe.Pointer(pPager)).FjournalOff
	if pSavepoint != 0 && !((*TPager)(unsafe.Pointer(pPager)).FpWal != uintptr(0)) {
		if (*TPagerSavepoint)(unsafe.Pointer(pSavepoint)).FiHdrOffset != 0 {
			v2 = (*TPagerSavepoint)(unsafe.Pointer(pSavepoint)).FiHdrOffset
		} else {
			v2 = szJ
		}
		iHdrOff = v2
		(*TPager)(unsafe.Pointer(pPager)).FjournalOff = (*TPagerSavepoint)(unsafe.Pointer(pSavepoint)).FiOffset
		for rc == SQLITE_OK && (*TPager)(unsafe.Pointer(pPager)).FjournalOff < iHdrOff {
			rc = _pager_playback_one_page(tls, pPager, unsafe.Pointer(pPager+96), pDone, int32(1), int32(1))
		}
	} else {
		(*TPager)(unsafe.Pointer(pPager)).FjournalOff = 0
	}
	for rc == SQLITE_OK && (*TPager)(unsafe.Pointer(pPager)).FjournalOff < szJ {
		nJRec = uint32(0)
		rc = _readJournalHdr(tls, pPager, 0, szJ, unsafe.Pointer(&nJRec), unsafe.Pointer(&dummy))
		if nJRec == 0 && (*TPager)(unsafe.Pointer(pPager)).FjournalHdr+int64((*TPager)(unsafe.Pointer(pPager)).FsectorSize) == (*TPager)(unsafe.Pointer(pPager)).FjournalOff {
			nJRec = uint32((szJ - (*TPager)(unsafe.Pointer(pPager)).FjournalOff) / ((*TPager)(unsafe.Pointer(pPager)).FpageSize + int64(8)))
		}
		ii = uint32(0)
		for {
			if !(rc == SQLITE_OK && ii < nJRec && (*TPager)(unsafe.Pointer(pPager)).FjournalOff < szJ) {
				break
			}
			rc = _pager_playback_one_page(tls, pPager, unsafe.Pointer(pPager+96), pDone, int32(1), int32(1))
			goto _3
		_3:
			;
			ii = ii + 1
		}
	}
	if pSavepoint != 0 {
		offset = int64((*TPagerSavepoint)(unsafe.Pointer(pSavepoint)).FiSubRec) * (int64(4) + (*TPager)(unsafe.Pointer(pPager)).FpageSize)
		if (*TPager)(unsafe.Pointer(pPager)).FpWal != 0 {
			rc = _sqlite3WalSavepointUndo(tls, (*TPager)(unsafe.Pointer(pPager)).FpWal, pSavepoint+36)
		}
		ii1 = (*TPagerSavepoint)(unsafe.Pointer(pSavepoint)).FiSubRec
		for {
			if !(rc == SQLITE_OK && ii1 < (*TPager)(unsafe.Pointer(pPager)).FnSubRec) {
				break
			}
			rc = _pager_playback_one_page(tls, pPager, unsafe.Pointer(&offset), pDone, 0, int32(1))
			goto _4
		_4:
			;
			ii1 = ii1 + 1
		}
	}
	_sqlite3BitvecDestroy(tls, pDone)
	if rc == SQLITE_OK {
		(*TPager)(unsafe.Pointer(pPager)).FjournalOff = szJ
	}
	return rc
}

func _pagerStress(tls *libc.TLS, p uintptr, pPg uintptr) (r int32) {
	var pPager uintptr
	var rc int32
	pPager = p
	rc = SQLITE_OK
	if (*TPager)(unsafe.Pointer(pPager)).FerrCode != 0 {
		return SQLITE_OK
	}
	if (*TPager)(unsafe.Pointer(pPager)).FdoNotSpill != 0 && (int32((*TPager)(unsafe.Pointer(pPager)).FdoNotSpill)&int32(3) != 0 || int32((*TPgHdr)(unsafe.Pointer(pPg)).Fflags)&8 != 0) {
		return SQLITE_OK
	}
	*(*Tu32)(unsafe.Pointer(pPager + 248 + 3*4)) = *(*Tu32)(unsafe.Pointer(pPager + 248 + 3*4)) + 1
	(*TPgHdr)(unsafe.Pointer(pPg)).FpDirty = uintptr(0)
	if (*TPager)(unsafe.Pointer(pPager)).FpWal != 0 {
		rc = _subjournalPageIfRequired(tls, pPg)
		if rc == SQLITE_OK {
			rc = _pagerWalFrames(tls, pPager, pPg, uint32(0), 0)
		}
	} else {
		if int32((*TPgHdr)(unsafe.Pointer(pPg)).Fflags)&8 != 0 || int32((*TPager)(unsafe.Pointer(pPager)).FeState) == 3 {
			rc = _syncJournal(tls, pPager, int32(1))
		}
		if rc == SQLITE_OK {
			rc = _pager_write_pagelist(tls, pPager, pPg)
		}
	}
	if rc == SQLITE_OK {
		_sqlite3PcacheMakeClean(tls, pPg)
	}
	return _pager_error(tls, pPager, rc)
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

func _pcache1FetchStage2(tls *libc.TLS, pCache uintptr, iKey uint32, createFlag int32) (r uintptr) {
	var h, nPinned uint32
	var pGroup, pOther, pPage uintptr
	pGroup = (*TPCache1)(unsafe.Pointer(pCache)).FpGroup
	pPage = uintptr(0)
	nPinned = (*TPCache1)(unsafe.Pointer(pCache)).FnPage - (*TPCache1)(unsafe.Pointer(pCache)).FnRecyclable
	if createFlag == 1 && (nPinned >= (*TPGroup)(unsafe.Pointer(pGroup)).FmxPinned || nPinned >= (*TPCache1)(unsafe.Pointer(pCache)).Fn90pct || _pcache1UnderMemoryPressure(tls, pCache) != 0 && (*TPCache1)(unsafe.Pointer(pCache)).FnRecyclable < nPinned) {
		return uintptr(0)
	}
	if (*TPCache1)(unsafe.Pointer(pCache)).FnPage >= (*TPCache1)(unsafe.Pointer(pCache)).FnHash {
		_pcache1ResizeHash(tls, pCache)
	}
	if (*TPCache1)(unsafe.Pointer(pCache)).FbPurgeable != 0 && !((*TPgHdr1)(unsafe.Pointer((*TPGroup)(unsafe.Pointer(pGroup)).Flru.FpLruPrev)).FisAnchor != 0) && ((*TPCache1)(unsafe.Pointer(pCache)).FnPage+1 >= (*TPCache1)(unsafe.Pointer(pCache)).FnMax || _pcache1UnderMemoryPressure(tls, pCache) != 0) {
		pPage = (*TPGroup)(unsafe.Pointer(pGroup)).Flru.FpLruPrev
		_pcache1RemoveFromHash(tls, pPage, 0)
		_pcache1PinPage(tls, pPage)
		pOther = (*TPgHdr1)(unsafe.Pointer(pPage)).FpCache
		if (*TPCache1)(unsafe.Pointer(pOther)).FszAlloc != (*TPCache1)(unsafe.Pointer(pCache)).FszAlloc {
			_pcache1FreePage(tls, pPage)
			pPage = uintptr(0)
		} else {
			*(*uint32)(unsafe.Pointer(pGroup + 20)) -= uint32((*TPCache1)(unsafe.Pointer(pOther)).FbPurgeable - (*TPCache1)(unsafe.Pointer(pCache)).FbPurgeable)
		}
	}
	if !(pPage != 0) {
		pPage = _pcache1AllocPage(tls, pCache, libc.BoolInt32(createFlag == 1))
	}
	if pPage != 0 {
		h = iKey & ((*TPCache1)(unsafe.Pointer(pCache)).FnHash - 1)
		(*TPCache1)(unsafe.Pointer(pCache)).FnPage = (*TPCache1)(unsafe.Pointer(pCache)).FnPage + 1
		(*TPgHdr1)(unsafe.Pointer(pPage)).FiKey = iKey
		(*TPgHdr1)(unsafe.Pointer(pPage)).FpNext = *(*uintptr)(unsafe.Pointer((*TPCache1)(unsafe.Pointer(pCache)).FapHash + uintptr(h)*8))
		(*TPgHdr1)(unsafe.Pointer(pPage)).FpCache = pCache
		(*TPgHdr1)(unsafe.Pointer(pPage)).FpLruNext = uintptr(0)
		*(*uintptr)(unsafe.Pointer((*TPgHdr1)(unsafe.Pointer(pPage)).Fpage.FpExtra)) = uintptr(0)
		*(*uintptr)(unsafe.Pointer((*TPCache1)(unsafe.Pointer(pCache)).FapHash + uintptr(h)*8)) = pPage
		if iKey > (*TPCache1)(unsafe.Pointer(pCache)).FiMaxKey {
			(*TPCache1)(unsafe.Pointer(pCache)).FiMaxKey = iKey
		}
	}
	return pPage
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

func _readJournalHdr(tls *libc.TLS, pPager uintptr, isHot int32, journalSize Ti64, pNRec unsafe.Pointer, pDbSize unsafe.Pointer) (r int32) {
	var iHdrOff Ti64
	var iPageSize, iSectorSize Tu32
	var rc, v1, v2, v4 int32
	var v3, v5 bool
	var _ [8]uint8
	(*TPager)(unsafe.Pointer(pPager)).FjournalOff = _journalHdrOffset(tls, pPager)
	if (*TPager)(unsafe.Pointer(pPager)).FjournalOff+int64((*TPager)(unsafe.Pointer(pPager)).FsectorSize) > journalSize {
		return int32(SQLITE_DONE)
	}
	iHdrOff = (*TPager)(unsafe.Pointer(pPager)).FjournalOff
	if isHot != 0 || iHdrOff != (*TPager)(unsafe.Pointer(pPager)).FjournalHdr {
		bp := tls.Alloc(16)
		defer tls.Free(16)
		rc = _sqlite3OsRead(tls, (*TPager)(unsafe.Pointer(pPager)).Fjfd, bp, int32(8), iHdrOff)
		if rc != 0 {
			return rc
		}
		if libc.Xmemcmp(tls, bp, uintptr(unsafe.Pointer(&_aJournalMagic)), uint64(8)) != 0 {
			return int32(SQLITE_DONE)
		}
	}
	v1 = _read32bits(tls, (*TPager)(unsafe.Pointer(pPager)).Fjfd, iHdrOff+8, pNRec)
	rc = v1
	if v3 = SQLITE_OK != v1; !v3 {
		v2 = _read32bits(tls, (*TPager)(unsafe.Pointer(pPager)).Fjfd, iHdrOff+12, unsafe.Pointer(pPager+56))
		rc = v2
	}
	if v5 = v3 || SQLITE_OK != v2; !v5 {
		v4 = _read32bits(tls, (*TPager)(unsafe.Pointer(pPager)).Fjfd, iHdrOff+16, pDbSize)
		rc = v4
	}
	if v5 || SQLITE_OK != v4 {
		return rc
	}
	if (*TPager)(unsafe.Pointer(pPager)).FjournalOff == 0 {
		v1 = _read32bits(tls, (*TPager)(unsafe.Pointer(pPager)).Fjfd, iHdrOff+20, unsafe.Pointer(&iSectorSize))
		rc = v1
		if v3 = SQLITE_OK != v1; !v3 {
			v2 = _read32bits(tls, (*TPager)(unsafe.Pointer(pPager)).Fjfd, iHdrOff+24, unsafe.Pointer(&iPageSize))
			rc = v2
		}
		if v3 || SQLITE_OK != v2 {
			return rc
		}
		if iPageSize == 0 {
			iPageSize = uint32((*TPager)(unsafe.Pointer(pPager)).FpageSize)
		}
		if iPageSize < 512 || iSectorSize < 32 || iPageSize > 65536 || iSectorSize > 65536 || (iPageSize-1)&iPageSize != 0 || (iSectorSize-1)&iSectorSize != 0 {
			return int32(SQLITE_DONE)
		}
		rc = _sqlite3PagerSetPagesize(tls, pPager, unsafe.Pointer(&iPageSize), -int32(1))
		(*TPager)(unsafe.Pointer(pPager)).FsectorSize = iSectorSize
	}
	*(*Ti64)(unsafe.Pointer(pPager + 96)) += int64((*TPager)(unsafe.Pointer(pPager)).FsectorSize)
	return rc
}

func _setSharedCacheTableLock(tls *libc.TLS, p uintptr, iTable TPgno, eLock Tu8) (r int32) {
	var pBt, pIter, pLock uintptr
	pBt = (*TBtree)(unsafe.Pointer(p)).FpBt
	pLock = uintptr(0)
	pIter = (*TBtShared)(unsafe.Pointer(pBt)).FpLock
	for {
		if !(pIter != 0) {
			break
		}
		if (*TBtLock)(unsafe.Pointer(pIter)).FiTable == iTable && (*TBtLock)(unsafe.Pointer(pIter)).FpBtree == p {
			pLock = pIter
			break
		}
		goto _1
	_1:
		;
		pIter = (*TBtLock)(unsafe.Pointer(pIter)).FpNext
	}
	if !(pLock != 0) {
		pLock = _sqlite3MallocZero(tls, uint64(24))
		if !(pLock != 0) {
			return int32(SQLITE_NOMEM)
		}
		(*TBtLock)(unsafe.Pointer(pLock)).FiTable = iTable
		(*TBtLock)(unsafe.Pointer(pLock)).FpBtree = p
		(*TBtLock)(unsafe.Pointer(pLock)).FpNext = (*TBtShared)(unsafe.Pointer(pBt)).FpLock
		(*TBtShared)(unsafe.Pointer(pBt)).FpLock = pLock
	}
	if int32(eLock) > int32((*TBtLock)(unsafe.Pointer(pLock)).FeLock) {
		(*TBtLock)(unsafe.Pointer(pLock)).FeLock = eLock
	}
	return SQLITE_OK
}

func _sqlite3BtreeSecureDelete(tls *libc.TLS, p uintptr, newFlag int32) (r int32) {
	var b int32
	var v1 uintptr
	if p == 0 {
		return 0
	}
	_sqlite3BtreeEnter(tls, p)
	if newFlag >= 0 {
		v1 = (*TBtree)(unsafe.Pointer(p)).FpBt + 40
		*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) & int32(-13))
		v1 = (*TBtree)(unsafe.Pointer(p)).FpBt + 40
		*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) | int32(uint16(int32(4)*newFlag)))
	}
	b = int32((*TBtShared)(unsafe.Pointer((*TBtree)(unsafe.Pointer(p)).FpBt)).FbtsFlags) & 12 / 4
	_sqlite3BtreeLeave(tls, p)
	return b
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

func _sqlite3PagerMemUsed(tls *libc.TLS, pPager uintptr) (r int32) {
	var perPageSize int32
	perPageSize = int32((*TPager)(unsafe.Pointer(pPager)).FpageSize + int64((*TPager)(unsafe.Pointer(pPager)).FnExtra) + int64(120))
	return int32(int64(perPageSize*_sqlite3PcachePagecount(tls, (*TPager)(unsafe.Pointer(pPager)).FpPCache)+_sqlite3MallocSize(tls, pPager)) + (*TPager)(unsafe.Pointer(pPager)).FpageSize)
}

func _sqlite3PagerSavepoint(tls *libc.TLS, pPager uintptr, op int32, iSavepoint int32) (r int32) {
	var ii, nNew, rc, v1 int32
	var pRel, pSavepoint, v3 uintptr
	var sz Ti64
	rc = (*TPager)(unsafe.Pointer(pPager)).FerrCode
	if rc == SQLITE_OK && iSavepoint < (*TPager)(unsafe.Pointer(pPager)).FnSavepoint {
		if op == 1 {
			v1 = 0
		} else {
			v1 = int32(1)
		}
		nNew = iSavepoint + v1
		ii = nNew
		for {
			if !(ii < (*TPager)(unsafe.Pointer(pPager)).FnSavepoint) {
				break
			}
			_sqlite3BitvecDestroy(tls, (*(*TPagerSavepoint)(unsafe.Pointer((*TPager)(unsafe.Pointer(pPager)).FaSavepoint + uintptr(ii)*56))).FpInSavepoint)
			goto _2
		_2:
			;
			ii = ii + 1
		}
		(*TPager)(unsafe.Pointer(pPager)).FnSavepoint = nNew
		if op == 1 {
			pRel = (*TPager)(unsafe.Pointer(pPager)).FaSavepoint + uintptr(nNew)*56
			if (*TPagerSavepoint)(unsafe.Pointer(pRel)).FbTruncateOnRelease != 0 && (*Tsqlite3_file)(unsafe.Pointer((*TPager)(unsafe.Pointer(pPager)).Fsjfd)).FpMethods != 0 {
				if _sqlite3JournalIsInMemory(tls, (*TPager)(unsafe.Pointer(pPager)).Fsjfd) != 0 {
					sz = ((*TPager)(unsafe.Pointer(pPager)).FpageSize + 4) * int64((*TPagerSavepoint)(unsafe.Pointer(pRel)).FiSubRec)
					rc = _sqlite3OsTruncate(tls, (*TPager)(unsafe.Pointer(pPager)).Fsjfd, sz)
				}
				(*TPager)(unsafe.Pointer(pPager)).FnSubRec = (*TPagerSavepoint)(unsafe.Pointer(pRel)).FiSubRec
			}
		} else {
			if (*TPager)(unsafe.Pointer(pPager)).FpWal != 0 || (*Tsqlite3_file)(unsafe.Pointer((*TPager)(unsafe.Pointer(pPager)).Fjfd)).FpMethods != 0 {
				if nNew == 0 {
					v3 = uintptr(0)
				} else {
					v3 = (*TPager)(unsafe.Pointer(pPager)).FaSavepoint + uintptr(nNew-1)*56
				}
				pSavepoint = v3
				rc = _pagerPlaybackSavepoint(tls, pPager, pSavepoint)
			}
		}
	}
	return rc
}

func _sqlite3PagerSetFlags(tls *libc.TLS, pPager uintptr, pgFlags uint32) {
	var level uint32
	var v1 int32
	var v2 uintptr
	level = pgFlags & 7
	if (*TPager)(unsafe.Pointer(pPager)).FtempFile != 0 || level == 1 {
		(*TPager)(unsafe.Pointer(pPager)).FnoSync = uint8(1)
		(*TPager)(unsafe.Pointer(pPager)).FfullSync = uint8(0)
		(*TPager)(unsafe.Pointer(pPager)).FextraSync = uint8(0)
	} else {
		(*TPager)(unsafe.Pointer(pPager)).FnoSync = uint8(0)
		if level >= 3 {
			v1 = int32(1)
		} else {
			v1 = 0
		}
		(*TPager)(unsafe.Pointer(pPager)).FfullSync = uint8(v1)
		if level == 4 {
			(*TPager)(unsafe.Pointer(pPager)).FextraSync = uint8(1)
		} else {
			(*TPager)(unsafe.Pointer(pPager)).FextraSync = uint8(0)
		}
	}
	if (*TPager)(unsafe.Pointer(pPager)).FnoSync != 0 {
		(*TPager)(unsafe.Pointer(pPager)).FsyncFlags = uint8(0)
	} else {
		if pgFlags&8 != 0 {
			(*TPager)(unsafe.Pointer(pPager)).FsyncFlags = uint8(SQLITE_SYNC_FULL)
		} else {
			(*TPager)(unsafe.Pointer(pPager)).FsyncFlags = uint8(SQLITE_SYNC_NORMAL)
		}
	}
	(*TPager)(unsafe.Pointer(pPager)).FwalSyncFlags = uint8(int32((*TPager)(unsafe.Pointer(pPager)).FsyncFlags) << int32(2))
	if (*TPager)(unsafe.Pointer(pPager)).FfullSync != 0 {
		v2 = pPager + 15
		*(*Tu8)(unsafe.Pointer(v2)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v2))) | int32((*TPager)(unsafe.Pointer(pPager)).FsyncFlags))
	}
	if pgFlags&16 != 0 && !((*TPager)(unsafe.Pointer(pPager)).FnoSync != 0) {
		v2 = pPager + 15
		*(*Tu8)(unsafe.Pointer(v2)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v2))) | int32(12))
	}
	if pgFlags&32 != 0 {
		v2 = pPager + 25
		*(*Tu8)(unsafe.Pointer(v2)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v2))) & int32(-2))
	} else {
		v2 = pPager + 25
		*(*Tu8)(unsafe.Pointer(v2)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v2))) | int32(1))
	}
}

func _sqlite3PcacheSetPageSize(tls *libc.TLS, pCache uintptr, szPage int32) (r int32) {
	var pNew uintptr
	if (*TPCache)(unsafe.Pointer(pCache)).FszPage != 0 {
		pNew = (*(*func(*libc.TLS, int32, int32, int32) uintptr)(unsafe.Pointer(&struct{ uintptr }{_sqlite3Config.Fpcache2.FxCreate})))(tls, szPage, int32(uint64((*TPCache)(unsafe.Pointer(pCache)).FszExtra)+uint64(80)), int32((*TPCache)(unsafe.Pointer(pCache)).FbPurgeable))
		if pNew == 0 {
			return int32(SQLITE_NOMEM)
		}
		(*(*func(*libc.TLS, uintptr, int32))(unsafe.Pointer(&struct{ uintptr }{_sqlite3Config.Fpcache2.FxCachesize})))(tls, pNew, _numberOfCachePages(tls, pCache))
		if (*TPCache)(unsafe.Pointer(pCache)).FpCache != 0 {
			(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{_sqlite3Config.Fpcache2.FxDestroy})))(tls, (*TPCache)(unsafe.Pointer(pCache)).FpCache)
		}
		(*TPCache)(unsafe.Pointer(pCache)).FpCache = pNew
		(*TPCache)(unsafe.Pointer(pCache)).FszPage = szPage
	}
	return SQLITE_OK
}

func _sqlite3SchemaGet(tls *libc.TLS, db uintptr, pBt uintptr) (r uintptr) {
	var p uintptr
	if pBt != 0 {
		p = _sqlite3BtreeSchema(tls, pBt, int32(120), __ccgo_fp(_sqlite3SchemaClear))
	} else {
		p = _sqlite3DbMallocZero(tls, uintptr(0), uint64(120))
	}
	if !(p != 0) {
		_sqlite3OomFault(tls, db)
	} else {
		if 0 == int32((*TSchema)(unsafe.Pointer(p)).Ffile_format) {
			_sqlite3HashInit(tls, unsafe.Pointer(p+8))
			_sqlite3HashInit(tls, unsafe.Pointer(p+32))
			_sqlite3HashInit(tls, unsafe.Pointer(p+56))
			_sqlite3HashInit(tls, unsafe.Pointer(p+80))
			(*TSchema)(unsafe.Pointer(p)).Fenc = uint8(SQLITE_UTF8)
		}
	}
	return p
}

func _sqlite3Strlen30(tls *libc.TLS, z uintptr) (r int32) {
	if z == 0 {
		return 0
	}
	return int32(0x3fffffff) & int32(libc.Xstrlen(tls, z))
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

func Xsqlite3_stmt_busy(tls *libc.TLS, pStmt uintptr) (r int32) {
	var v uintptr
	v = pStmt
	return libc.BoolInt32(v != 0 && int32((*TVdbe)(unsafe.Pointer(v)).FeVdbeState) == 2)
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

func _exprEvalRhsFirst(tls *libc.TLS, pExpr uintptr) (r int32) {
	if (*TExpr)(unsafe.Pointer((*TExpr)(unsafe.Pointer(pExpr)).FpLeft)).Fflags&uint32(4194304) != 0 && !((*TExpr)(unsafe.Pointer((*TExpr)(unsafe.Pointer(pExpr)).FpRight)).Fflags&uint32(4194304) != uint32(0)) {
		return int32(1)
	} else {
		return 0
	}
	return r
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

func _jsonHexToInt(tls *libc.TLS, h int32) (r Tu8) {
	h = h + int32(9)*(int32(1)&(h>>6))
	return uint8(h & int32(15))
}

func _jsonStringTrimOneChar(tls *libc.TLS, p uintptr) {
	if int32((*TJsonString)(unsafe.Pointer(p)).FeErr) == 0 {
		(*TJsonString)(unsafe.Pointer(p)).FnUsed = (*TJsonString)(unsafe.Pointer(p)).FnUsed - 1
	}
}

func _jsonbPayloadSizeInline(tls *libc.TLS, pParse uintptr, i Tu32, pSz unsafe.Pointer) (r Tu32) {
	var n, sz Tu32
	var x, v1 Tu8
	if i >= (*TJsonParse)(unsafe.Pointer(pParse)).FnBlob {
		*(*Tu32)(pSz) = uint32(0)
		return uint32(0)
	} else {
		v1 = uint8(int32(*(*Tu8)(unsafe.Pointer((*TJsonParse)(unsafe.Pointer(pParse)).FaBlob + uintptr(i)))) >> int32(4))
		x = v1
		if int32(v1) <= 11 {
			sz = uint32(x)
			n = uint32(1)
		} else {
			if int32(x) == 12 {
				if i+1 >= (*TJsonParse)(unsafe.Pointer(pParse)).FnBlob {
					*(*Tu32)(pSz) = uint32(0)
					return uint32(0)
				}
				sz = uint32(*(*Tu8)(unsafe.Pointer((*TJsonParse)(unsafe.Pointer(pParse)).FaBlob + uintptr(i+1))))
				n = uint32(2)
			} else {
				if int32(x) == 13 {
					if i+2 >= (*TJsonParse)(unsafe.Pointer(pParse)).FnBlob {
						*(*Tu32)(pSz) = uint32(0)
						return uint32(0)
					}
					sz = uint32(int32(*(*Tu8)(unsafe.Pointer((*TJsonParse)(unsafe.Pointer(pParse)).FaBlob + uintptr(i+1))))<<8 + int32(*(*Tu8)(unsafe.Pointer((*TJsonParse)(unsafe.Pointer(pParse)).FaBlob + uintptr(i+2)))))
					n = uint32(3)
				} else {
					if int32(x) == 14 {
						if i+4 >= (*TJsonParse)(unsafe.Pointer(pParse)).FnBlob {
							*(*Tu32)(pSz) = uint32(0)
							return uint32(0)
						}
						sz = uint32(*(*Tu8)(unsafe.Pointer((*TJsonParse)(unsafe.Pointer(pParse)).FaBlob + uintptr(i+1))))<<int32(24) + uint32(int32(*(*Tu8)(unsafe.Pointer((*TJsonParse)(unsafe.Pointer(pParse)).FaBlob + uintptr(i+2))))<<int32(16)) + uint32(int32(*(*Tu8)(unsafe.Pointer((*TJsonParse)(unsafe.Pointer(pParse)).FaBlob + uintptr(i+3))))<<int32(8)) + uint32(*(*Tu8)(unsafe.Pointer((*TJsonParse)(unsafe.Pointer(pParse)).FaBlob + uintptr(i+4))))
						n = uint32(5)
					} else {
						if i+8 >= (*TJsonParse)(unsafe.Pointer(pParse)).FnBlob || int32(*(*Tu8)(unsafe.Pointer((*TJsonParse)(unsafe.Pointer(pParse)).FaBlob + uintptr(i+1)))) != 0 || int32(*(*Tu8)(unsafe.Pointer((*TJsonParse)(unsafe.Pointer(pParse)).FaBlob + uintptr(i+2)))) != 0 || int32(*(*Tu8)(unsafe.Pointer((*TJsonParse)(unsafe.Pointer(pParse)).FaBlob + uintptr(i+3)))) != 0 || int32(*(*Tu8)(unsafe.Pointer((*TJsonParse)(unsafe.Pointer(pParse)).FaBlob + uintptr(i+4)))) != 0 {
							*(*Tu32)(pSz) = uint32(0)
							return uint32(0)
						}
						sz = uint32(*(*Tu8)(unsafe.Pointer((*TJsonParse)(unsafe.Pointer(pParse)).FaBlob + uintptr(i+5))))<<int32(24) + uint32(int32(*(*Tu8)(unsafe.Pointer((*TJsonParse)(unsafe.Pointer(pParse)).FaBlob + uintptr(i+6))))<<int32(16)) + uint32(int32(*(*Tu8)(unsafe.Pointer((*TJsonParse)(unsafe.Pointer(pParse)).FaBlob + uintptr(i+7))))<<int32(8)) + uint32(*(*Tu8)(unsafe.Pointer((*TJsonParse)(unsafe.Pointer(pParse)).FaBlob + uintptr(i+8))))
						n = uint32(9)
					}
				}
			}
		}
	}
	if int64(i)+int64(sz)+int64(n) > int64((*TJsonParse)(unsafe.Pointer(pParse)).FnBlob) && int64(i)+int64(sz)+int64(n) > int64((*TJsonParse)(unsafe.Pointer(pParse)).FnBlob-uint32((*TJsonParse)(unsafe.Pointer(pParse)).Fdelta)) {
		*(*Tu32)(pSz) = uint32(0)
		return uint32(0)
	}
	*(*Tu32)(pSz) = sz
	return n
}

func _jsonbPayloadSizeSemiInline(tls *libc.TLS, pParse uintptr, i Tu32, pSz unsafe.Pointer) (r Tu32) {
	var n, sz Tu32
	var x, v1 Tu8
	v1 = uint8(int32(*(*Tu8)(unsafe.Pointer((*TJsonParse)(unsafe.Pointer(pParse)).FaBlob + uintptr(i)))) >> int32(4))
	x = v1
	if int32(v1) <= 11 {
		sz = uint32(x)
		n = uint32(1)
	} else {
		if int32(x) == 12 {
			if i+1 >= (*TJsonParse)(unsafe.Pointer(pParse)).FnBlob {
				*(*Tu32)(pSz) = uint32(0)
				return uint32(0)
			}
			sz = uint32(*(*Tu8)(unsafe.Pointer((*TJsonParse)(unsafe.Pointer(pParse)).FaBlob + uintptr(i+1))))
			n = uint32(2)
		} else {
			return _jsonbPayloadSizeWide(tls, unsafe.Pointer(pParse), i, pSz, x)
		}
	}
	if int64(i)+int64(sz)+int64(n) > int64((*TJsonParse)(unsafe.Pointer(pParse)).FnBlob) && int64(i)+int64(sz)+int64(n) > int64((*TJsonParse)(unsafe.Pointer(pParse)).FnBlob-uint32((*TJsonParse)(unsafe.Pointer(pParse)).Fdelta)) {
		*(*Tu32)(pSz) = uint32(0)
		return uint32(0)
	}
	*(*Tu32)(pSz) = sz
	return n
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

func _rtrimCollFunc(tls *libc.TLS, pUser uintptr, nKey1 int32, pKey1 uintptr, nKey2 int32, pKey2 uintptr) (r int32) {
	var pK1, pK2 uintptr
	pK1 = pKey1
	pK2 = pKey2
	for nKey1 != 0 && int32(*(*Tu8)(unsafe.Pointer(pK1 + uintptr(nKey1-1)))) == 32 {
		nKey1 = nKey1 - 1
	}
	for nKey2 != 0 && int32(*(*Tu8)(unsafe.Pointer(pK2 + uintptr(nKey2-1)))) == 32 {
		nKey2 = nKey2 - 1
	}
	return _sqlite3BinaryCompare(tls, pUser, nKey1, pKey1, nKey2, pKey2)
}

func _setSectorSize(tls *libc.TLS, pPager uintptr) {
	if (*TPager)(unsafe.Pointer(pPager)).FtempFile != 0 || _sqlite3OsDeviceCharacteristics(tls, (*TPager)(unsafe.Pointer(pPager)).Ffd)&4096 != 0 {
		(*TPager)(unsafe.Pointer(pPager)).FsectorSize = uint32(512)
	} else {
		(*TPager)(unsafe.Pointer(pPager)).FsectorSize = uint32(_sqlite3SectorSize(tls, (*TPager)(unsafe.Pointer(pPager)).Ffd))
	}
}

func _sqlite3AtoF(tls *libc.TLS, zIn uintptr, pResult unsafe.Pointer) (r int32) {
	var d, esign, exp, mState, neg int32
	var s Tu64
	var v, v3, v4 uint32
	var z, v7 uintptr
	z = zIn
	neg = 0
	s = uint64(0)
	d = 0
	mState = 0
	goto start_of_text
start_of_text:
	;
	v3 = uint32(*(*uint8)(unsafe.Pointer(z))) - uint32(48)
	v = v3
	if !(v3 < 10) {
		goto _1
	}
	goto parse_integer_part
parse_integer_part:
	;
	mState = int32(1)
	s = uint64(v)
	z = z + 1
	for {
		v3 = uint32(*(*uint8)(unsafe.Pointer(z))) - uint32(48)
		v = v3
		if !(v3 < 10) {
			break
		}
		s = s*10 + uint64(v)
		z = z + 1
		if s >= uint64(18446744073709551606)/uint64(10) {
			mState = int32(9)
			for int32(_sqlite3CtypeMap[*(*uint8)(unsafe.Pointer(z))])&4 != 0 {
				z = z + 1
				d = d + 1
			}
			break
		}
	}
	goto _2
_1:
	;
	if int32(*(*uint8)(unsafe.Pointer(z))) == 45 {
		neg = int32(1)
		z = z + 1
		v3 = uint32(*(*uint8)(unsafe.Pointer(z))) - uint32(48)
		v = v3
		if v3 < 10 {
			goto parse_integer_part
		}
	} else {
		if int32(*(*uint8)(unsafe.Pointer(z))) == 43 {
			z = z + 1
			v3 = uint32(*(*uint8)(unsafe.Pointer(z))) - uint32(48)
			v = v3
			if v3 < 10 {
				goto parse_integer_part
			}
		} else {
			if int32(_sqlite3CtypeMap[*(*uint8)(unsafe.Pointer(z))])&1 != 0 {
				for cond := true; cond; cond = int32(_sqlite3CtypeMap[*(*uint8)(unsafe.Pointer(z))])&1 != 0 {
					z = z + 1
				}
				goto start_of_text
			} else {
				s = uint64(0)
			}
		}
	}
_2:
	;
	if int32(*(*uint8)(unsafe.Pointer(z))) == 46 {
		z = z + 1
		if int32(_sqlite3CtypeMap[*(*uint8)(unsafe.Pointer(z))])&4 != 0 {
			mState = mState | 1
			for {
				if s < uint64(18446744073709551606)/uint64(10) {
					s = s*10 + uint64(*(*uint8)(unsafe.Pointer(z))) - 48
					d = d - 1
				} else {
					mState = int32(11)
				}
				goto _8
			_8:
				;
				z = z + 1
				v7 = z
				if !(int32(_sqlite3CtypeMap[*(*uint8)(unsafe.Pointer(v7))])&4 != 0) {
					break
				}
			}
		} else {
			if mState == 0 {
				*(*float64)(pResult) = float64(0)
				return 0
			}
		}
		mState = mState | 2
	} else {
		if mState == 0 {
			*(*float64)(pResult) = float64(0)
			return 0
		}
	}
	if int32(*(*uint8)(unsafe.Pointer(z))) == 101 || int32(*(*uint8)(unsafe.Pointer(z))) == 69 {
		z = z + 1
		if int32(*(*uint8)(unsafe.Pointer(z))) == 45 {
			esign = -int32(1)
			z = z + 1
		} else {
			esign = int32(1)
			if int32(*(*uint8)(unsafe.Pointer(z))) == 43 {
				z = z + 1
			}
		}
		v3 = uint32(*(*uint8)(unsafe.Pointer(z))) - uint32(48)
		v = v3
		if v3 < 10 {
			exp = int32(v)
			z = z + 1
			mState = mState | 2
			for {
				v3 = uint32(*(*uint8)(unsafe.Pointer(z))) - uint32(48)
				v = v3
				if !(v3 < 10) {
					break
				}
				if exp < 10000 {
					v4 = uint32(exp*10) + v
				} else {
					v4 = uint32(10000)
				}
				exp = int32(v4)
				z = z + 1
			}
			d = d + esign*exp
		} else {
			z = z - 1
		}
	}
	if s == 0 {
		*(*float64)(pResult) = float64(0)
		mState = mState | 4
	} else {
		*(*float64)(pResult) = _sqlite3Fp10Convert2(tls, s, d)
	}
	if neg != 0 {
		*(*float64)(pResult) = -*(*float64)(pResult)
	}
	if int32(*(*uint8)(unsafe.Pointer(z))) == 0 {
		return mState
	}
	if int32(_sqlite3CtypeMap[*(*uint8)(unsafe.Pointer(z))])&1 != 0 {
		for cond := true; cond; cond = int32(_sqlite3CtypeMap[*(*uint8)(unsafe.Pointer(z))])&1 != 0 {
			z = z + 1
		}
		if int32(*(*uint8)(unsafe.Pointer(z))) == 0 {
			return mState
		}
	}
	return int32(uint32(0xfffffff0) | uint32(mState))
}

func _sqlite3BtreeClearCache(tls *libc.TLS, p uintptr) {
	var pBt uintptr
	pBt = (*TBtree)(unsafe.Pointer(p)).FpBt
	if int32((*TBtShared)(unsafe.Pointer(pBt)).FinTransaction) == TRANS_NONE {
		_sqlite3PagerClearCache(tls, (*TBtShared)(unsafe.Pointer(pBt)).FpPager)
	}
}

func _sqlite3BtreeEnterAll(tls *libc.TLS, db uintptr) {
	if int32((*Tsqlite3)(unsafe.Pointer(db)).FnoSharedCache) == 0 {
		_btreeEnterAll(tls, db)
	}
}

func _sqlite3BtreeGetPageSize(tls *libc.TLS, p uintptr) (r int32) {
	return int32((*TBtShared)(unsafe.Pointer((*TBtree)(unsafe.Pointer(p)).FpBt)).FpageSize)
}

func _sqlite3BtreeGetRequestedReserve(tls *libc.TLS, p uintptr) (r int32) {
	var n1, n2, v1 int32
	_sqlite3BtreeEnter(tls, p)
	n1 = int32((*TBtShared)(unsafe.Pointer((*TBtree)(unsafe.Pointer(p)).FpBt)).FnReserveWanted)
	n2 = _sqlite3BtreeGetReserveNoMutex(tls, p)
	_sqlite3BtreeLeave(tls, p)
	if n1 > n2 {
		v1 = n1
	} else {
		v1 = n2
	}
	return v1
}

func _sqlite3BtreeIsReadonly(tls *libc.TLS, p uintptr) (r int32) {
	return libc.BoolInt32(int32((*TBtShared)(unsafe.Pointer((*TBtree)(unsafe.Pointer(p)).FpBt)).FbtsFlags)&1 != 0)
}

func _sqlite3BtreeLeaveAll(tls *libc.TLS, db uintptr) {
	if int32((*Tsqlite3)(unsafe.Pointer(db)).FnoSharedCache) == 0 {
		_btreeLeaveAll(tls, db)
	}
}

func _sqlite3BtreeLockTable(tls *libc.TLS, p uintptr, iTab int32, isWriteLock Tu8) (r int32) {
	var lockType Tu8
	var rc int32
	rc = SQLITE_OK
	if (*TBtree)(unsafe.Pointer(p)).Fsharable != 0 {
		lockType = uint8(int32(READ_LOCK) + int32(isWriteLock))
		_sqlite3BtreeEnter(tls, p)
		rc = _querySharedCacheTableLock(tls, p, uint32(iTab), lockType)
		if rc == SQLITE_OK {
			rc = _setSharedCacheTableLock(tls, p, uint32(iTab), lockType)
		}
		_sqlite3BtreeLeave(tls, p)
	}
	return rc
}

func _sqlite3BtreeSavepoint(tls *libc.TLS, p uintptr, op int32, iSavepoint int32) (r int32) {
	var pBt uintptr
	var rc int32
	rc = SQLITE_OK
	if p != 0 && int32((*TBtree)(unsafe.Pointer(p)).FinTrans) == 2 {
		pBt = (*TBtree)(unsafe.Pointer(p)).FpBt
		_sqlite3BtreeEnter(tls, p)
		if op == 2 {
			rc = _saveAllCursors(tls, pBt, uint32(0), uintptr(0))
		}
		if rc == SQLITE_OK {
			rc = _sqlite3PagerSavepoint(tls, (*TBtShared)(unsafe.Pointer(pBt)).FpPager, op, iSavepoint)
		}
		if rc == SQLITE_OK {
			if iSavepoint < 0 && int32((*TBtShared)(unsafe.Pointer(pBt)).FbtsFlags)&16 != 0 {
				(*TBtShared)(unsafe.Pointer(pBt)).FnPage = uint32(0)
			}
			rc = _newDatabase(tls, pBt)
			_btreeSetNPage(tls, pBt, (*TBtShared)(unsafe.Pointer(pBt)).FpPage1)
		}
		_sqlite3BtreeLeave(tls, p)
	}
	return rc
}

func _sqlite3BtreeSchema(tls *libc.TLS, p uintptr, nBytes int32, __ccgo_fp_xFree uintptr) (r uintptr) {
	var pBt uintptr
	pBt = (*TBtree)(unsafe.Pointer(p)).FpBt
	_sqlite3BtreeEnter(tls, p)
	if !((*TBtShared)(unsafe.Pointer(pBt)).FpSchema != 0) && nBytes != 0 {
		(*TBtShared)(unsafe.Pointer(pBt)).FpSchema = _sqlite3DbMallocZero(tls, uintptr(0), uint64(nBytes))
		(*TBtShared)(unsafe.Pointer(pBt)).FxFreeSchema = __ccgo_fp_xFree
	}
	_sqlite3BtreeLeave(tls, p)
	return (*TBtShared)(unsafe.Pointer(pBt)).FpSchema
}

func _sqlite3BtreeSetAutoVacuum(tls *libc.TLS, p uintptr, autoVacuum int32) (r int32) {
	var av Tu8
	var pBt uintptr
	var rc, v1 int32
	var v2 bool
	pBt = (*TBtree)(unsafe.Pointer(p)).FpBt
	rc = SQLITE_OK
	av = uint8(autoVacuum)
	_sqlite3BtreeEnter(tls, p)
	if v2 = int32((*TBtShared)(unsafe.Pointer(pBt)).FbtsFlags)&2 != 0; v2 {
		if av != 0 {
			v1 = int32(1)
		} else {
			v1 = 0
		}
	}
	if v2 && v1 != int32((*TBtShared)(unsafe.Pointer(pBt)).FautoVacuum) {
		rc = int32(SQLITE_READONLY)
	} else {
		if av != 0 {
			v1 = int32(1)
		} else {
			v1 = 0
		}
		(*TBtShared)(unsafe.Pointer(pBt)).FautoVacuum = uint8(v1)
		if int32(av) == 2 {
			v1 = int32(1)
		} else {
			v1 = 0
		}
		(*TBtShared)(unsafe.Pointer(pBt)).FincrVacuum = uint8(v1)
	}
	_sqlite3BtreeLeave(tls, p)
	return rc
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

func _sqlite3PagerClearCache(tls *libc.TLS, pPager uintptr) {
	if int32((*TPager)(unsafe.Pointer(pPager)).FtempFile) == 0 {
		_pager_reset(tls, pPager)
	}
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

func _sqlite3PagerLockingMode(tls *libc.TLS, pPager uintptr, eMode int32) (r int32) {
	if eMode >= 0 && !((*TPager)(unsafe.Pointer(pPager)).FtempFile != 0) && !(_sqlite3WalHeapMemory(tls, (*TPager)(unsafe.Pointer(pPager)).FpWal) != 0) {
		(*TPager)(unsafe.Pointer(pPager)).FexclusiveMode = uint8(eMode)
	}
	return int32((*TPager)(unsafe.Pointer(pPager)).FexclusiveMode)
}

func _sqlite3PagerRollback(tls *libc.TLS, pPager uintptr) (r int32) {
	var eState, rc, rc2 int32
	rc = SQLITE_OK
	if int32((*TPager)(unsafe.Pointer(pPager)).FeState) == 6 {
		return (*TPager)(unsafe.Pointer(pPager)).FerrCode
	}
	if int32((*TPager)(unsafe.Pointer(pPager)).FeState) <= 1 {
		return SQLITE_OK
	}
	if (*TPager)(unsafe.Pointer(pPager)).FpWal != 0 {
		rc = _sqlite3PagerSavepoint(tls, pPager, int32(SAVEPOINT_ROLLBACK), -int32(1))
		rc2 = _pager_end_transaction(tls, pPager, int32((*TPager)(unsafe.Pointer(pPager)).FsetSuper), 0)
		if rc == SQLITE_OK {
			rc = rc2
		}
	} else {
		if !((*Tsqlite3_file)(unsafe.Pointer((*TPager)(unsafe.Pointer(pPager)).Fjfd)).FpMethods != uintptr(0)) || int32((*TPager)(unsafe.Pointer(pPager)).FeState) == 2 {
			eState = int32((*TPager)(unsafe.Pointer(pPager)).FeState)
			rc = _pager_end_transaction(tls, pPager, 0, 0)
			if !((*TPager)(unsafe.Pointer(pPager)).FmemDb != 0) && eState > 2 {
				(*TPager)(unsafe.Pointer(pPager)).FerrCode = int32(SQLITE_ABORT)
				(*TPager)(unsafe.Pointer(pPager)).FeState = uint8(PAGER_ERROR)
				_setGetterMethod(tls, pPager)
				return rc
			}
		} else {
			rc = _pager_playback(tls, pPager, 0)
		}
	}
	return _pager_error(tls, pPager, rc)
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

func _sqlite3PcacheFetch(tls *libc.TLS, pCache uintptr, pgno TPgno, createFlag int32) (r uintptr) {
	var eCreate int32
	var pRes uintptr
	eCreate = createFlag & int32((*TPCache)(unsafe.Pointer(pCache)).FeCreate)
	pRes = (*(*func(*libc.TLS, uintptr, uint32, int32) uintptr)(unsafe.Pointer(&struct{ uintptr }{_sqlite3Config.Fpcache2.FxFetch})))(tls, (*TPCache)(unsafe.Pointer(pCache)).FpCache, pgno, eCreate)
	return pRes
}

func _sqlite3PcacheFetchStress(tls *libc.TLS, pCache uintptr, pgno TPgno, ppPage unsafe.Pointer) (r int32) {
	var pPg uintptr
	var rc, v3 int32
	if int32((*TPCache)(unsafe.Pointer(pCache)).FeCreate) == 2 {
		return 0
	}
	if _sqlite3PcachePagecount(tls, pCache) > (*TPCache)(unsafe.Pointer(pCache)).FszSpill {
		pPg = (*TPCache)(unsafe.Pointer(pCache)).FpSynced
		for {
			if !(pPg != 0 && ((*TPgHdr)(unsafe.Pointer(pPg)).FnRef != 0 || int32((*TPgHdr)(unsafe.Pointer(pPg)).Fflags)&8 != 0)) {
				break
			}
			goto _1
		_1:
			;
			pPg = (*TPgHdr)(unsafe.Pointer(pPg)).FpDirtyPrev
		}
		(*TPCache)(unsafe.Pointer(pCache)).FpSynced = pPg
		if !(pPg != 0) {
			pPg = (*TPCache)(unsafe.Pointer(pCache)).FpDirtyTail
			for {
				if !(pPg != 0 && (*TPgHdr)(unsafe.Pointer(pPg)).FnRef != 0) {
					break
				}
				goto _2
			_2:
				;
				pPg = (*TPgHdr)(unsafe.Pointer(pPg)).FpDirtyPrev
			}
		}
		if pPg != 0 {
			rc = (*(*func(*libc.TLS, uintptr, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*TPCache)(unsafe.Pointer(pCache)).FxStress})))(tls, (*TPCache)(unsafe.Pointer(pCache)).FpStress, pPg)
			if rc != SQLITE_OK && rc != 5 {
				return rc
			}
		}
	}
	*(*uintptr)(ppPage) = (*(*func(*libc.TLS, uintptr, uint32, int32) uintptr)(unsafe.Pointer(&struct{ uintptr }{_sqlite3Config.Fpcache2.FxFetch})))(tls, (*TPCache)(unsafe.Pointer(pCache)).FpCache, pgno, int32(2))
	if *(*uintptr)(ppPage) == 0 {
		v3 = int32(SQLITE_NOMEM)
	} else {
		v3 = SQLITE_OK
	}
	return v3
}

func _sqlite3TempInMemory(tls *libc.TLS, db uintptr) (r int32) {
	return libc.BoolInt32(int32((*Tsqlite3)(unsafe.Pointer(db)).Ftemp_store) == 2)
}

func _sqlite3Utf8ReadLimited(tls *libc.TLS, z uintptr, n int32, piOut unsafe.Pointer) (r int32) {
	var c Tu32
	var i int32
	i = int32(1)
	c = uint32(*(*Tu8)(unsafe.Pointer(z)))
	if c >= 192 {
		c = uint32(_sqlite3Utf8Trans1[c-192])
		if n > 4 {
			n = int32(4)
		}
		for i < n && int32(*(*Tu8)(unsafe.Pointer(z + uintptr(i))))&192 == 128 {
			c = c<<int32(6) + uint32(int32(63)&int32(*(*Tu8)(unsafe.Pointer(z + uintptr(i)))))
			i = i + 1
		}
	}
	*(*Tu32)(piOut) = c
	return i
}

func _sqlite3ValueIsOfClass(tls *libc.TLS, pVal uintptr, __ccgo_fp_xFree uintptr) (r int32) {
	if pVal != 0 && int32((*Tsqlite3_value)(unsafe.Pointer(pVal)).Fflags)&int32(18) != 0 && int32((*Tsqlite3_value)(unsafe.Pointer(pVal)).Fflags)&4096 != 0 && (*Tsqlite3_value)(unsafe.Pointer(pVal)).FxDel == __ccgo_fp_xFree {
		return int32(1)
	} else {
		return 0
	}
	return r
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

func _sqlite3WalHeapMemory(tls *libc.TLS, pWal uintptr) (r int32) {
	return libc.BoolInt32(pWal != 0 && int32((*TWal)(unsafe.Pointer(pWal)).FexclusiveMode) == 2)
}

func _sqlite3_open_v2__ccgo_gp(tls *libc.TLS, filename uintptr, ppDb unsafe.Pointer, flags int32, zVfs uintptr) (r int32) {
	return _openDatabase(tls, filename, ppDb, uint32(flags), zVfs)
}

func _whereRightSubexprIsColumn(tls *libc.TLS, p uintptr) (r uintptr) {
	p = _sqlite3ExprSkipCollateAndLikely(tls, (*TExpr)(unsafe.Pointer(p)).FpRight)
	if p != 0 && int32((*TExpr)(unsafe.Pointer(p)).Fop) == 168 && !((*TExpr)(unsafe.Pointer(p)).Fflags&uint32(32) != uint32(0)) {
		return p
	}
	return uintptr(0)
}

func Xsqlite3_stmt_readonly(tls *libc.TLS, pStmt uintptr) (r int32) {
	var v1 int32
	if pStmt != 0 {
		v1 = int32(Tbft(*(*uint16)(unsafe.Pointer(pStmt + 200)) & 0x40 >> 6))
	} else {
		v1 = int32(1)
	}
	return v1
}

func _sqlite3SrcListIndexedBy(tls *libc.TLS, pParse uintptr, p uintptr, pIndexedBy uintptr) {
	var pItem uintptr
	if p != 0 && (*TToken)(unsafe.Pointer(pIndexedBy)).Fn > 0 {
		pItem = p + 8 + uintptr((*TSrcList)(unsafe.Pointer(p)).FnSrc-1)*80
		if (*TToken)(unsafe.Pointer(pIndexedBy)).Fn == 1 && !((*TToken)(unsafe.Pointer(pIndexedBy)).Fz != 0) {
			libc.SetBitFieldPtr32Uint32(pItem+24+4, uint32(1), 0, 0x1)
		} else {
			*(*uintptr)(unsafe.Pointer(pItem + 48)) = _sqlite3NameFromToken(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, unsafe.Pointer(pIndexedBy))
			libc.SetBitFieldPtr32Uint32(pItem+24+4, uint32(1), 1, 0x2)
		}
	}
}

func _jsonBlobMakeEditable(tls *libc.TLS, pParse uintptr, nExtra Tu32) (r int32) {
	var aOld uintptr
	var nSize Tu64
	if (*TJsonParse)(unsafe.Pointer(pParse)).Foom != 0 {
		return 0
	}
	if (*TJsonParse)(unsafe.Pointer(pParse)).FnBlobAlloc > 0 {
		return int32(1)
	}
	aOld = (*TJsonParse)(unsafe.Pointer(pParse)).FaBlob
	nSize = uint64((*TJsonParse)(unsafe.Pointer(pParse)).FnBlob + nExtra)
	(*TJsonParse)(unsafe.Pointer(pParse)).FaBlob = uintptr(0)
	if _jsonBlobExpand(tls, pParse, nSize) != 0 {
		return 0
	}
	libc.Xmemcpy(tls, (*TJsonParse)(unsafe.Pointer(pParse)).FaBlob, aOld, uint64((*TJsonParse)(unsafe.Pointer(pParse)).FnBlob))
	return int32(1)
}

func _jsonReturnTextJsonFromBlob(tls *libc.TLS, ctx uintptr, aBlob uintptr, nBlob Tu32) {
	bp := tls.Alloc(208)
	defer tls.Free(208)
	var _ TJsonString
	var _ TJsonParse
	if aBlob == 0 {
		return
	}
	*(*[72]byte)(unsafe.Pointer(bp)) = [72]byte{}
	(*(*TJsonParse)(unsafe.Pointer(bp))).FaBlob = aBlob
	(*(*TJsonParse)(unsafe.Pointer(bp))).FnBlob = nBlob
	_jsonStringInit(tls, bp+72, ctx)
	_jsonTranslateBlobToText(tls, bp, uint32(0), bp+72)
	_jsonReturnString(tls, bp+72, uintptr(0), uintptr(0))
}

func _pcacheSortDirtyList(tls *libc.TLS, pIn uintptr) (r uintptr) {
	bp := tls.Alloc(256)
	defer tls.Free(256)
	var i int32
	var p, v3 uintptr
	var _ [32]uintptr
	*(*[256]byte)(unsafe.Pointer(bp)) = [256]byte{}
	for pIn != 0 {
		p = pIn
		pIn = (*TPgHdr)(unsafe.Pointer(p)).FpDirty
		(*TPgHdr)(unsafe.Pointer(p)).FpDirty = uintptr(0)
		i = 0
		for {
			if !(i < int32(31)) {
				break
			}
			if (*(*[32]uintptr)(unsafe.Pointer(bp)))[i] == 0 {
				(*(*[32]uintptr)(unsafe.Pointer(bp)))[i] = p
				break
			} else {
				p = _pcacheMergeDirtyList(tls, (*(*[32]uintptr)(unsafe.Pointer(bp)))[i], p)
				(*(*[32]uintptr)(unsafe.Pointer(bp)))[i] = uintptr(0)
			}
			goto _1
		_1:
			;
			i = i + 1
		}
		if i == int32(31) {
			(*(*[32]uintptr)(unsafe.Pointer(bp)))[i] = _pcacheMergeDirtyList(tls, (*(*[32]uintptr)(unsafe.Pointer(bp)))[i], p)
		}
	}
	p = (*(*[32]uintptr)(unsafe.Pointer(bp)))[0]
	i = int32(1)
	for {
		if !(i < 32) {
			break
		}
		if (*(*[32]uintptr)(unsafe.Pointer(bp)))[i] == 0 {
			goto _2
		}
		if p != 0 {
			v3 = _pcacheMergeDirtyList(tls, p, (*(*[32]uintptr)(unsafe.Pointer(bp)))[i])
		} else {
			v3 = (*(*[32]uintptr)(unsafe.Pointer(bp)))[i]
		}
		p = v3
		goto _2
	_2:
		;
		i = i + 1
	}
	return p
}

func _sqlite3VdbeSwap(tls *libc.TLS, pA uintptr, pB uintptr) {
	var pTmp, ppTmp, zTmp uintptr
	var tmp TVdbe
	tmp = *(*TVdbe)(unsafe.Pointer(pA))
	*(*TVdbe)(unsafe.Pointer(pA)) = *(*TVdbe)(unsafe.Pointer(pB))
	*(*TVdbe)(unsafe.Pointer(pB)) = tmp
	pTmp = (*TVdbe)(unsafe.Pointer(pA)).FpVNext
	(*TVdbe)(unsafe.Pointer(pA)).FpVNext = (*TVdbe)(unsafe.Pointer(pB)).FpVNext
	(*TVdbe)(unsafe.Pointer(pB)).FpVNext = pTmp
	ppTmp = (*TVdbe)(unsafe.Pointer(pA)).FppVPrev
	(*TVdbe)(unsafe.Pointer(pA)).FppVPrev = (*TVdbe)(unsafe.Pointer(pB)).FppVPrev
	(*TVdbe)(unsafe.Pointer(pB)).FppVPrev = ppTmp
	zTmp = (*TVdbe)(unsafe.Pointer(pA)).FzSql
	(*TVdbe)(unsafe.Pointer(pA)).FzSql = (*TVdbe)(unsafe.Pointer(pB)).FzSql
	(*TVdbe)(unsafe.Pointer(pB)).FzSql = zTmp
	*(*Tu32)(unsafe.Pointer(pB + 284)) |= (*TVdbe)(unsafe.Pointer(pA)).Fexpmask
	*(*Tu32)(unsafe.Pointer(pB + 288)) |= (*TVdbe)(unsafe.Pointer(pA)).Fsmimask
	(*TVdbe)(unsafe.Pointer(pB)).FprepFlags = (*TVdbe)(unsafe.Pointer(pA)).FprepFlags
	libc.Xmemcpy(tls, pB+212, pA+212, uint64(36))
	*(*Tu32)(unsafe.Pointer(pB + 212 + 5*4)) = *(*Tu32)(unsafe.Pointer(pB + 212 + 5*4)) + 1
}

func _walSehUndo(tls *libc.TLS, pWal uintptr, p uintptr) (r int32) {
	var a uintptr
	var iFrame TPgno
	var rc int32
	a = p
	rc = SQLITE_OK
	libc.Xmemcpy(tls, pWal+72, _walIndexHdr(tls, pWal), uint64(48))
	iFrame = (*TWal)(unsafe.Pointer(pWal)).Fhdr.FmxFrame + 1
	for {
		if !(rc == SQLITE_OK && iFrame <= (*TWalSehUndo)(unsafe.Pointer(a)).FiMax) {
			break
		}
		rc = (*(*func(*libc.TLS, uintptr, TPgno) int32)(unsafe.Pointer(&struct{ uintptr }{(*TWalSehUndo)(unsafe.Pointer(a)).FxUndo})))(tls, (*TWalSehUndo)(unsafe.Pointer(a)).FpUndoCtx, _walFramePgno(tls, pWal, iFrame))
		goto _1
	_1:
		;
		iFrame = iFrame + 1
	}
	if (*TWalSehUndo)(unsafe.Pointer(a)).FiMax != (*TWal)(unsafe.Pointer(pWal)).Fhdr.FmxFrame {
		_walCleanupHash(tls, pWal)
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

type TExprList = struct {
	F__ccgo_align [0]uint64
	FnExpr        int32
	FnAlloc       int32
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

type TSrcList = struct {
	F__ccgo_align [0]uint64
	FnSrc         int32
	FnAlloc       Tu32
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

type Tfts5YYMINORTYPE = struct {
	Ffts5yy0     [0]TFts5Token
	Ffts5yy4     [0]int32
	Ffts5yy11    [0]uintptr
	Ffts5yy24    [0]uintptr
	Ffts5yy46    [0]uintptr
	Ffts5yy53    [0]uintptr
	Ffts5yyinit  int32
	F__ccgo_pad7 [12]byte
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

func Xsqlite3_db_cacheflush(tls *libc.TLS, db uintptr) (r int32) {
	var bSeenBusy, i, rc, v2 int32
	var pBt, pPager uintptr
	rc = SQLITE_OK
	bSeenBusy = 0
	Xsqlite3_mutex_enter(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	_sqlite3BtreeEnterAll(tls, db)
	i = 0
	for {
		if !(rc == SQLITE_OK && i < (*Tsqlite3)(unsafe.Pointer(db)).FnDb) {
			break
		}
		pBt = (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(i)*32))).FpBt
		if pBt != 0 && _sqlite3BtreeTxnState(tls, pBt) == 2 {
			pPager = _sqlite3BtreePager(tls, pBt)
			rc = _sqlite3PagerFlush(tls, pPager)
			if rc == 5 {
				bSeenBusy = int32(1)
				rc = SQLITE_OK
			}
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	_sqlite3BtreeLeaveAll(tls, db)
	Xsqlite3_mutex_leave(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	if rc == SQLITE_OK && bSeenBusy != 0 {
		v2 = int32(SQLITE_BUSY)
	} else {
		v2 = rc
	}
	return v2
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

func Xsqlite3_set_auxdata(tls *libc.TLS, pCtx uintptr, iArg int32, pAux uintptr, __ccgo_fp_xDelete uintptr) {
	var pAuxData, pVdbe uintptr
	pVdbe = (*Tsqlite3_context)(unsafe.Pointer(pCtx)).FpVdbe
	if pVdbe == 0 {
		goto failed
	}
	pAuxData = (*TVdbe)(unsafe.Pointer(pVdbe)).FpAuxData
	for {
		if !(pAuxData != 0) {
			break
		}
		if (*TAuxData)(unsafe.Pointer(pAuxData)).FiAuxArg == iArg && ((*TAuxData)(unsafe.Pointer(pAuxData)).FiAuxOp == (*Tsqlite3_context)(unsafe.Pointer(pCtx)).FiOp || iArg < 0) {
			break
		}
		goto _1
	_1:
		;
		pAuxData = (*TAuxData)(unsafe.Pointer(pAuxData)).FpNextAux
	}
	if pAuxData == 0 {
		pAuxData = _sqlite3DbMallocZero(tls, (*TVdbe)(unsafe.Pointer(pVdbe)).Fdb, uint64(32))
		if !(pAuxData != 0) {
			goto failed
		}
		(*TAuxData)(unsafe.Pointer(pAuxData)).FiAuxOp = (*Tsqlite3_context)(unsafe.Pointer(pCtx)).FiOp
		(*TAuxData)(unsafe.Pointer(pAuxData)).FiAuxArg = iArg
		(*TAuxData)(unsafe.Pointer(pAuxData)).FpNextAux = (*TVdbe)(unsafe.Pointer(pVdbe)).FpAuxData
		(*TVdbe)(unsafe.Pointer(pVdbe)).FpAuxData = pAuxData
		if (*Tsqlite3_context)(unsafe.Pointer(pCtx)).FisError == 0 {
			(*Tsqlite3_context)(unsafe.Pointer(pCtx)).FisError = -int32(1)
		}
	} else {
		if (*TAuxData)(unsafe.Pointer(pAuxData)).FxDeleteAux != 0 {
			(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TAuxData)(unsafe.Pointer(pAuxData)).FxDeleteAux})))(tls, (*TAuxData)(unsafe.Pointer(pAuxData)).FpAux)
		}
	}
	(*TAuxData)(unsafe.Pointer(pAuxData)).FpAux = pAux
	(*TAuxData)(unsafe.Pointer(pAuxData)).FxDeleteAux = __ccgo_fp_xDelete
	return
	goto failed
failed:
	;
	if __ccgo_fp_xDelete != 0 {
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{__ccgo_fp_xDelete})))(tls, pAux)
	}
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

const __SIZEOF_POINTER__ = 8

func _btreeInvokeBusyHandler(tls *libc.TLS, pArg uintptr) (r int32) {
	var pBt uintptr
	pBt = pArg
	return _sqlite3InvokeBusyHandler(tls, (*TBtShared)(unsafe.Pointer(pBt)).Fdb+680)
}

func _detachTempTriggers(tls *libc.TLS, db uintptr, pSchema uintptr) {
	var pEntry, pTrig uintptr
	pEntry = (*THash)(unsafe.Pointer((*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + 1*32))).FpSchema + 56)).Ffirst
	for pEntry != 0 {
		pTrig = (*THashElem)(unsafe.Pointer(pEntry)).Fdata
		if (*TTrigger)(unsafe.Pointer(pTrig)).FpTabSchema == pSchema {
			(*TTrigger)(unsafe.Pointer(pTrig)).FpTabSchema = (*TTrigger)(unsafe.Pointer(pTrig)).FpSchema
		}
		pEntry = (*THashElem)(unsafe.Pointer(pEntry)).Fnext
	}
}

func _freeTempSpace(tls *libc.TLS, pBt uintptr) {
	if (*TBtShared)(unsafe.Pointer(pBt)).FpTmpSpace != 0 {
		*(*uintptr)(unsafe.Pointer(pBt + 136)) -= uintptr(4)
		_sqlite3PageFree(tls, (*TBtShared)(unsafe.Pointer(pBt)).FpTmpSpace)
		(*TBtShared)(unsafe.Pointer(pBt)).FpTmpSpace = uintptr(0)
	}
}

func _jsonBlobAppendOneByte(tls *libc.TLS, pParse uintptr, c Tu8) {
	var v1 Tu32
	var v2 uintptr
	if (*TJsonParse)(unsafe.Pointer(pParse)).FnBlob >= (*TJsonParse)(unsafe.Pointer(pParse)).FnBlobAlloc {
		_jsonBlobExpandAndAppendOneByte(tls, pParse, c)
	} else {
		v2 = pParse + 8
		v1 = *(*Tu32)(unsafe.Pointer(v2))
		*(*Tu32)(unsafe.Pointer(v2)) = *(*Tu32)(unsafe.Pointer(v2)) + 1
		*(*Tu8)(unsafe.Pointer((*TJsonParse)(unsafe.Pointer(pParse)).FaBlob + uintptr(v1))) = c
	}
}

func _jsonCacheDelete(tls *libc.TLS, p uintptr) {
	var i int32
	i = 0
	for {
		if !(i < (*TJsonCache)(unsafe.Pointer(p)).FnUsed) {
			break
		}
		_jsonParseFree(tls, *(*uintptr)(unsafe.Pointer(p + 16 + uintptr(i)*8)))
		goto _1
	_1:
		;
		i = i + 1
	}
	_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer((*TJsonCache)(unsafe.Pointer(p)).Fdb), p)
}

func _jsonEachCursorReset(tls *libc.TLS, p uintptr) {
	_jsonParseReset(tls, unsafe.Pointer(p+192))
	_jsonStringReset(tls, p+56)
	_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer((*TJsonEachCursor)(unsafe.Pointer(p)).Fdb), (*TJsonEachCursor)(unsafe.Pointer(p)).FaParent)
	(*TJsonEachCursor)(unsafe.Pointer(p)).FiRowid = uint32(0)
	(*TJsonEachCursor)(unsafe.Pointer(p)).Fi = uint32(0)
	(*TJsonEachCursor)(unsafe.Pointer(p)).FaParent = uintptr(0)
	(*TJsonEachCursor)(unsafe.Pointer(p)).FnParent = uint32(0)
	(*TJsonEachCursor)(unsafe.Pointer(p)).FnParentAlloc = uint32(0)
	(*TJsonEachCursor)(unsafe.Pointer(p)).FiEnd = uint32(0)
	(*TJsonEachCursor)(unsafe.Pointer(p)).FeType = uint8(0)
}

func _jsonLabelCompare(tls *libc.TLS, zLeft uintptr, nLeft Tu32, rawLeft int32, zRight uintptr, nRight Tu32, rawRight int32) (r int32) {
	if rawLeft != 0 && rawRight != 0 {
		if nLeft != nRight {
			return 0
		}
		return libc.BoolInt32(libc.Xmemcmp(tls, zLeft, zRight, uint64(nLeft)) == 0)
	} else {
		return _jsonLabelCompareEscaped(tls, zLeft, nLeft, rawLeft, zRight, nRight, rawRight)
	}
	return r
}

func _jsonPrettyIndent(tls *libc.TLS, pPretty unsafe.Pointer) {
	var jj Tu32
	jj = uint32(0)
	for {
		if !(jj < *(*Tu32)(unsafe.Add(pPretty, 28))) {
			break
		}
		_jsonAppendRaw(tls, *(*uintptr)(unsafe.Add(pPretty, 8)), *(*uintptr)(unsafe.Add(pPretty, 16)), *(*Tu32)(unsafe.Add(pPretty, 24)))
		goto _1
	_1:
		;
		jj = jj + 1
	}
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

func _pcacheMergeDirtyList(tls *libc.TLS, pA uintptr, pB uintptr) (r uintptr) {
	var pTail unsafe.Pointer
	var result TPgHdr
	pTail = unsafe.Pointer(&result)
	for {
		if (*TPgHdr)(unsafe.Pointer(pA)).Fpgno < (*TPgHdr)(unsafe.Pointer(pB)).Fpgno {
			*(*uintptr)(unsafe.Add(pTail, 32)) = pA
			pTail = unsafe.Pointer(pA)
			pA = (*TPgHdr)(unsafe.Pointer(pA)).FpDirty
			if pA == 0 {
				*(*uintptr)(unsafe.Add(pTail, 32)) = pB
				break
			}
		} else {
			*(*uintptr)(unsafe.Add(pTail, 32)) = pB
			pTail = unsafe.Pointer(pB)
			pB = (*TPgHdr)(unsafe.Pointer(pB)).FpDirty
			if pB == 0 {
				*(*uintptr)(unsafe.Add(pTail, 32)) = pA
				break
			}
		}
		goto _1
	_1:
	}
	return result.FpDirty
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

func _sqlite3ErrorMsg(tls *libc.TLS, pParse unsafe.Pointer, zFormat uintptr, va uintptr) {
	var ap Tva_list
	var db, zMsg uintptr
	db = *(*uintptr)(pParse)
	(*Tsqlite3)(unsafe.Pointer(db)).FerrByteOffset = -int32(2)
	ap = va
	zMsg = _sqlite3VMPrintf(tls, db, zFormat, ap)
	if (*Tsqlite3)(unsafe.Pointer(db)).FerrByteOffset < -int32(1) {
		(*Tsqlite3)(unsafe.Pointer(db)).FerrByteOffset = -int32(1)
	}
	if (*Tsqlite3)(unsafe.Pointer(db)).FsuppressErr != 0 {
		_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), zMsg)
		if (*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed != 0 {
			*(*int32)(unsafe.Add(pParse, 52)) = *(*int32)(unsafe.Add(pParse, 52)) + 1
			*(*int32)(unsafe.Add(pParse, 24)) = int32(SQLITE_NOMEM)
		}
	} else {
		*(*int32)(unsafe.Add(pParse, 52)) = *(*int32)(unsafe.Add(pParse, 52)) + 1
		_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), *(*uintptr)(unsafe.Add(pParse, 8)))
		*(*uintptr)(unsafe.Add(pParse, 8)) = zMsg
		*(*int32)(unsafe.Add(pParse, 24)) = int32(SQLITE_ERROR)
		*(*uintptr)(unsafe.Add(pParse, 424)) = uintptr(0)
	}
}

func _sqlite3ExprListIsConstant(tls *libc.TLS, pParse uintptr, pList uintptr, bNoIs int32) (r int32) {
	var iInit, ii, v1 int32
	if bNoIs != 0 {
		v1 = int32(6)
	} else {
		v1 = int32(1)
	}
	iInit = v1
	ii = 0
	for {
		if !(ii < (*TExprList)(unsafe.Pointer(pList)).FnExpr) {
			break
		}
		if 0 == _exprIsConst(tls, pParse, (*(*TExprList_item)(unsafe.Pointer(pList + 8 + uintptr(ii)*32))).FpExpr, iInit) {
			return 0
		}
		goto _2
	_2:
		;
		ii = ii + 1
	}
	return int32(1)
}

func _sqlite3Fts5ParserAlloc(tls *libc.TLS, __ccgo_fp_mallocProc uintptr) (r uintptr) {
	var fts5yypParser uintptr
	fts5yypParser = (*(*func(*libc.TLS, Tu64) uintptr)(unsafe.Pointer(&struct{ uintptr }{__ccgo_fp_mallocProc})))(tls, uint64(2432))
	if fts5yypParser != 0 {
		_sqlite3Fts5ParserInit(tls, fts5yypParser)
	}
	return fts5yypParser
}

func _sqlite3Fts5ParserInit(tls *libc.TLS, fts5yypRawParser uintptr) {
	var fts5yypParser uintptr
	fts5yypParser = fts5yypRawParser
	(*Tfts5yyParser)(unsafe.Pointer(fts5yypParser)).Ffts5yystack = fts5yypParser + 32
	(*Tfts5yyParser)(unsafe.Pointer(fts5yypParser)).Ffts5yystackEnd = (*Tfts5yyParser)(unsafe.Pointer(fts5yypParser)).Ffts5yystack + uintptr(2376)
	(*Tfts5yyParser)(unsafe.Pointer(fts5yypParser)).Ffts5yytos = (*Tfts5yyParser)(unsafe.Pointer(fts5yypParser)).Ffts5yystack
	(*(*Tfts5yyStackEntry)(unsafe.Pointer((*Tfts5yyParser)(unsafe.Pointer(fts5yypParser)).Ffts5yystack))).Fstateno = uint8(0)
	(*(*Tfts5yyStackEntry)(unsafe.Pointer((*Tfts5yyParser)(unsafe.Pointer(fts5yypParser)).Ffts5yystack))).Fmajor = uint8(0)
}

func _sqlite3JournalSize(tls *libc.TLS, pVfs uintptr) (r int32) {
	var v1 int32
	if (*Tsqlite3_vfs)(unsafe.Pointer(pVfs)).FszOsFile > int32(80) {
		v1 = (*Tsqlite3_vfs)(unsafe.Pointer(pVfs)).FszOsFile
	} else {
		v1 = int32(80)
	}
	return v1
}

func _sqlite3PagerCacheStat(tls *libc.TLS, pPager uintptr, eStat int32, reset int32, pnVal unsafe.Pointer) {
	eStat = eStat - 7
	*(*Tu64)(pnVal) += uint64(*(*Tu32)(unsafe.Pointer(pPager + 248 + uintptr(eStat)*4)))
	if reset != 0 {
		*(*Tu32)(unsafe.Pointer(pPager + 248 + uintptr(eStat)*4)) = uint32(0)
	}
}

func _sqlite3PagerSetBusyHandler(tls *libc.TLS, pPager uintptr, __ccgo_fp_xBusyHandler uintptr, pBusyHandlerArg uintptr) {
	var ap uintptr
	(*TPager)(unsafe.Pointer(pPager)).FxBusyHandler = __ccgo_fp_xBusyHandler
	(*TPager)(unsafe.Pointer(pPager)).FpBusyHandlerArg = pBusyHandlerArg
	ap = pPager + 232
	_sqlite3OsFileControlHint(tls, (*TPager)(unsafe.Pointer(pPager)).Ffd, int32(SQLITE_FCNTL_BUSYHANDLER), ap)
}

func _sqlite3PcacheSize(tls *libc.TLS) (r int32) {
	return int32(80)
}

func _sqlite3VtabEponymousTableClearAll(tls *libc.TLS, db uintptr) {
	var pElem uintptr
	pElem = (*THash)(unsafe.Pointer(db + 584)).Ffirst
	for {
		if !(pElem != 0) {
			break
		}
		_sqlite3VtabEponymousTableClear(tls, db, (*THashElem)(unsafe.Pointer(pElem)).Fdata)
		goto _1
	_1:
		;
		pElem = (*THashElem)(unsafe.Pointer(pElem)).Fnext
	}
}

func _sqlite3WalSavepoint(tls *libc.TLS, pWal uintptr, aWalData uintptr) {
	*(*Tu32)(unsafe.Pointer(aWalData)) = (*TWal)(unsafe.Pointer(pWal)).Fhdr.FmxFrame
	*(*Tu32)(unsafe.Pointer(aWalData + 1*4)) = *(*Tu32)(unsafe.Pointer(pWal + 72 + 24))
	*(*Tu32)(unsafe.Pointer(aWalData + 2*4)) = *(*Tu32)(unsafe.Pointer(pWal + 72 + 24 + 1*4))
	*(*Tu32)(unsafe.Pointer(aWalData + 3*4)) = (*TWal)(unsafe.Pointer(pWal)).FnCkpt
}

func _sqlite3WalSavepointUndo(tls *libc.TLS, pWal uintptr, aWalData uintptr) (r int32) {
	var rc int32
	rc = SQLITE_OK
	if *(*Tu32)(unsafe.Pointer(aWalData + 3*4)) != (*TWal)(unsafe.Pointer(pWal)).FnCkpt {
		*(*Tu32)(unsafe.Pointer(aWalData)) = uint32(0)
		*(*Tu32)(unsafe.Pointer(aWalData + 3*4)) = (*TWal)(unsafe.Pointer(pWal)).FnCkpt
	}
	if *(*Tu32)(unsafe.Pointer(aWalData)) < (*TWal)(unsafe.Pointer(pWal)).Fhdr.FmxFrame {
		(*TWal)(unsafe.Pointer(pWal)).Fhdr.FmxFrame = *(*Tu32)(unsafe.Pointer(aWalData))
		*(*Tu32)(unsafe.Pointer(pWal + 72 + 24)) = *(*Tu32)(unsafe.Pointer(aWalData + 1*4))
		*(*Tu32)(unsafe.Pointer(pWal + 72 + 24 + 1*4)) = *(*Tu32)(unsafe.Pointer(aWalData + 2*4))
		rc = _walSehTry(tls, pWal, __ccgo_fp(_walSehCleanupHash), uintptr(0), uintptr(0))
		if (*TWal)(unsafe.Pointer(pWal)).FiReCksum > (*TWal)(unsafe.Pointer(pWal)).Fhdr.FmxFrame {
			(*TWal)(unsafe.Pointer(pWal)).FiReCksum = uint32(0)
		}
	}
	return rc
}

func _sqlite3WalUndo(tls *libc.TLS, pWal uintptr, __ccgo_fp_xUndo uintptr, pUndoCtx uintptr) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var rc int32
	var _ TWalSehUndo
	rc = SQLITE_OK
	if (*TWal)(unsafe.Pointer(pWal)).FwriteLock != 0 {
		(*(*TWalSehUndo)(unsafe.Pointer(bp))).FxUndo = __ccgo_fp_xUndo
		(*(*TWalSehUndo)(unsafe.Pointer(bp))).FpUndoCtx = pUndoCtx
		(*(*TWalSehUndo)(unsafe.Pointer(bp))).FiMax = (*TWal)(unsafe.Pointer(pWal)).Fhdr.FmxFrame
		rc = _walSehTry(tls, pWal, __ccgo_fp(_walSehUndo), bp, uintptr(0))
		(*TWal)(unsafe.Pointer(pWal)).FiReCksum = uint32(0)
	}
	return rc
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

func _walFramePgno(tls *libc.TLS, pWal uintptr, iFrame Tu32) (r Tu32) {
	var iHash int32
	iHash = _walFramePage(tls, iFrame)
	_modernc_seh_inject(tls, pWal)
	if iHash == 0 {
		return *(*Tu32)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer((*TWal)(unsafe.Pointer(pWal)).FapWiData)) + uintptr(uint64(136)/uint64(4)+uint64(iFrame)-1)*4))
	}
	return *(*Tu32)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer((*TWal)(unsafe.Pointer(pWal)).FapWiData + uintptr(iHash)*8)) + uintptr((uint64(iFrame-1)-(uint64(4096)-uint64(136)/uint64(4)))%4096)*4))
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

type TCountCtx = struct{ Fn Ti64 }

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

type TFilePoint = struct {
	FiOffset Tsqlite3_int64
	FpChunk  uintptr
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

type TFts5Structure = struct {
	FnRef          int32
	FnWriteCounter Tu64
	FnOriginCntr   Tu64
	FnSegment      int32
	FnLevel        int32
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

type TIncrMerger = struct {
	FpTask      uintptr
	FpMerger    uintptr
	FiStartOff  Ti64
	FmxSz       int32
	FbEof       int32
	FbUseThread int32
	FaFile      [2]TSorterFile
}

type TJsonEachCursor = struct {
	Fbase         Tsqlite3_vtab_cursor
	FiRowid       Tu32
	Fi            Tu32
	FiEnd         Tu32
	FnRoot        Tu32
	FeType        Tu8
	FbRecursive   Tu8
	FeMode        Tu8
	FnParent      Tu32
	FnParentAlloc Tu32
	FaParent      uintptr
	Fdb           uintptr
	Fpath         TJsonString
	FsParse       TJsonParse
}

type TJsonParent = struct {
	FiHead  Tu32
	FiValue Tu32
	FiEnd   Tu32
	FnPath  Tu32
	FiKey   Ti64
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

type TMemJournal = struct {
	FpMethod    uintptr
	FnChunkSize int32
	FnSpill     int32
	FpFirst     uintptr
	Fendpoint   TFilePoint
	Freadpoint  TFilePoint
	Fflags      int32
	FpVfs       uintptr
	FzJournal   uintptr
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

type TRCStr = struct{ FnRCRef Tu64 }

type TRtree = struct {
	Fbase          Tsqlite3_vtab
	Fdb            uintptr
	FiNodeSize     int32
	FnDim          Tu8
	FnDim2         Tu8
	FeCoordType    Tu8
	FnBytesPerCell Tu8
	FinWrTrans     Tu8
	FnAux          Tu16
	FnAuxNotNull   Tu8
	FiDepth        int32
	FzDb           uintptr
	FzName         uintptr
	FzNodeName     uintptr
	FnBusy         Tu32
	FnRowEst       Ti64
	FnCursor       Tu32
	FnNodeRef      Tu32
	FzReadAuxSql   uintptr
	FpDeleted      uintptr
	FpNodeBlob     uintptr
	FpWriteNode    uintptr
	FpDeleteNode   uintptr
	FpReadRowid    uintptr
	FpWriteRowid   uintptr
	FpDeleteRowid  uintptr
	FpReadParent   uintptr
	FpWriteParent  uintptr
	FpDeleteParent uintptr
	FpWriteAux     uintptr
	FaHash         [97]uintptr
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

func _setGetterMethod(tls *libc.TLS, pPager uintptr) {
	if (*TPager)(unsafe.Pointer(pPager)).FerrCode != 0 {
		(*TPager)(unsafe.Pointer(pPager)).FxGet = __ccgo_fp(_getPageError)
	} else {
		if (*TPager)(unsafe.Pointer(pPager)).FbUseFetch != 0 {
			(*TPager)(unsafe.Pointer(pPager)).FxGet = __ccgo_fp(_getPageMMap)
		} else {
			(*TPager)(unsafe.Pointer(pPager)).FxGet = __ccgo_fp(_getPageNormal)
		}
	}
}

func _sqlite3BtreeSetMmapLimit(tls *libc.TLS, p uintptr, szMmap Tsqlite3_int64) (r int32) {
	var pBt uintptr
	pBt = (*TBtree)(unsafe.Pointer(p)).FpBt
	_sqlite3BtreeEnter(tls, p)
	_sqlite3PagerSetMmapLimit(tls, (*TBtShared)(unsafe.Pointer(pBt)).FpPager, szMmap)
	_sqlite3BtreeLeave(tls, p)
	return SQLITE_OK
}

func _read32bits(tls *libc.TLS, fd uintptr, offset Ti64, pRes unsafe.Pointer) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var rc int32
	var _ [4]uint8
	rc = _sqlite3OsRead(tls, fd, bp, int32(4), offset)
	if rc == SQLITE_OK {
		*(*Tu32)(pRes) = _sqlite3Get4byte(tls, unsafe.Pointer(bp))
	}
	return rc
}

func _sqlite3BtreeUpdateMeta(tls *libc.TLS, p uintptr, idx int32, iMeta Tu32) (r int32) {
	var pBt, pP1 uintptr
	var rc int32
	pBt = (*TBtree)(unsafe.Pointer(p)).FpBt
	_sqlite3BtreeEnter(tls, p)
	pP1 = (*TMemPage)(unsafe.Pointer((*TBtShared)(unsafe.Pointer(pBt)).FpPage1)).FaData
	rc = _sqlite3PagerWrite(tls, (*TMemPage)(unsafe.Pointer((*TBtShared)(unsafe.Pointer(pBt)).FpPage1)).FpDbPage)
	if rc == SQLITE_OK {
		_sqlite3Put4byte(tls, unsafe.Pointer(pP1+uintptr(int32(36)+idx*4)), iMeta)
		if idx == 7 {
			(*TBtShared)(unsafe.Pointer(pBt)).FincrVacuum = uint8(iMeta)
		}
	}
	_sqlite3BtreeLeave(tls, p)
	return rc
}

func _sqlite3HeapNearlyFull(tls *libc.TLS) (r int32) {
	return libc.AtomicLoadNInt32(uintptr(unsafe.Pointer(&_mem0))+24, int32(0))
}
