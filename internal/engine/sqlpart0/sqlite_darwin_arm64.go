//go:build darwin && arm64

// Code generated from modernc.org/sqlite v1.63.0. DO NOT EDIT.
package sqlpart0

import (
	libc "modernc.org/libc"
	unsafe "unsafe"
)

var _ unsafe.Pointer

//go:linkname _sqlite3PagerGet goforj.dev/sqlite/internal/engine/sqlbase._sqlite3PagerGet
func _sqlite3PagerGet(tls *libc.TLS, pPager uintptr, pgno TPgno, ppPage uintptr, flags int32) (r int32)

//go:linkname _btreePageFromDbPage goforj.dev/sqlite/internal/engine/sqlpart8._btreePageFromDbPage
func _btreePageFromDbPage(tls *libc.TLS, pDbPage uintptr, pgno TPgno, pBt uintptr) (r uintptr)

//go:linkname _sqlite3PagerUnrefNotNull goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3PagerUnrefNotNull
func _sqlite3PagerUnrefNotNull(tls *libc.TLS, pPg uintptr)

//go:linkname _sqlite3ReportError goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ReportError
func _sqlite3ReportError(tls *libc.TLS, iErr int32, lineno int32, zType uintptr) (r int32)

//go:linkname __ccgo_ts goforj.dev/sqlite/internal/engine/sqlbase.__ccgo_ts
var __ccgo_ts uintptr

//go:linkname _freePage2 goforj.dev/sqlite/internal/engine/sqlpart8._freePage2
func _freePage2(tls *libc.TLS, pBt uintptr, pMemPage uintptr, iPage TPgno) (r int32)

//go:linkname _sqlite3BtreeEnter goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3BtreeEnter
func _sqlite3BtreeEnter(tls *libc.TLS, p uintptr)

//go:linkname _invalidateAllOverflowCache goforj.dev/sqlite/internal/engine/sqlpart2._invalidateAllOverflowCache
func _invalidateAllOverflowCache(tls *libc.TLS, pBt uintptr)

//go:linkname _sqlite3BtreeLeave goforj.dev/sqlite/internal/engine/sqlbase._sqlite3BtreeLeave
func _sqlite3BtreeLeave(tls *libc.TLS, p uintptr)

//go:linkname _ptrmapPageno goforj.dev/sqlite/internal/engine/sqlpart2._ptrmapPageno
func _ptrmapPageno(tls *libc.TLS, pBt uintptr, pgno TPgno) (r TPgno)

//go:linkname _sqlite3PendingByte goforj.dev/sqlite/internal/engine/sqlbase._sqlite3PendingByte
var _sqlite3PendingByte int32

//go:linkname _sqlite3PagerWrite goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3PagerWrite
func _sqlite3PagerWrite(tls *libc.TLS, pPg uintptr) (r int32)

//go:linkname _sqlite3Put4byte goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Put4byte
func _sqlite3Put4byte(tls *libc.TLS, p unsafe.Pointer, v Tu32)

//go:linkname _btreeGetHasContent goforj.dev/sqlite/internal/engine/sqlpart5._btreeGetHasContent
func _btreeGetHasContent(tls *libc.TLS, pBt uintptr, pgno TPgno) (r int32)

//go:linkname _saveAllCursors goforj.dev/sqlite/internal/engine/sqlpart2._saveAllCursors
func _saveAllCursors(tls *libc.TLS, pBt uintptr, iRoot TPgno, pExcept uintptr) (r int32)

//go:linkname _relocatePage goforj.dev/sqlite/internal/engine/sqlpart8._relocatePage
func _relocatePage(tls *libc.TLS, pBt uintptr, pDbPage uintptr, eType Tu8, iPtrPage TPgno, iFreePage TPgno, isCommit int32) (r int32)

//go:linkname _sqlite3BtreeUpdateMeta goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3BtreeUpdateMeta
func _sqlite3BtreeUpdateMeta(tls *libc.TLS, p uintptr, idx int32, iMeta Tu32) (r int32)

//go:linkname _zeroPage goforj.dev/sqlite/internal/engine/sqlpart6._zeroPage
func _zeroPage(tls *libc.TLS, pPage uintptr, flags int32)

//go:linkname _getCellInfo goforj.dev/sqlite/internal/engine/sqlpart2._getCellInfo
func _getCellInfo(tls *libc.TLS, pCur uintptr)

//go:linkname _copyPayload goforj.dev/sqlite/internal/engine/sqlpart1._copyPayload
func _copyPayload(tls *libc.TLS, pPayload uintptr, pBuf uintptr, nByte int32, eOp int32, pDbPage uintptr) (r int32)

//go:linkname _sqlite3MallocSize goforj.dev/sqlite/internal/engine/sqlbase._sqlite3MallocSize
func _sqlite3MallocSize(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _sqlite3FaultSim goforj.dev/sqlite/internal/engine/sqlbase._sqlite3FaultSim
func _sqlite3FaultSim(tls *libc.TLS, iTest int32) (r int32)

//go:linkname _sqlite3Realloc goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Realloc
func _sqlite3Realloc(tls *libc.TLS, pOld uintptr, nBytes Tu64) (r uintptr)

//go:linkname _sqlite3PagerDirectReadOk goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3PagerDirectReadOk
func _sqlite3PagerDirectReadOk(tls *libc.TLS, pPager uintptr, pgno TPgno) (r int32)

//go:linkname _sqlite3OsRead goforj.dev/sqlite/internal/engine/sqlbase._sqlite3OsRead
func _sqlite3OsRead(tls *libc.TLS, id uintptr, pBuf uintptr, amt int32, offset Ti64) (r int32)

//go:linkname _btreeInitPage goforj.dev/sqlite/internal/engine/sqlpart6._btreeInitPage
func _btreeInitPage(tls *libc.TLS, pPage uintptr) (r int32)

//go:linkname _btreeComputeFreeSpace goforj.dev/sqlite/internal/engine/sqlpart8._btreeComputeFreeSpace
func _btreeComputeFreeSpace(tls *libc.TLS, pPage uintptr) (r int32)

//go:linkname _freeSpace goforj.dev/sqlite/internal/engine/sqlpart2._freeSpace
func _freeSpace(tls *libc.TLS, pPage uintptr, iStart int32, iSize int32) (r int32)

//go:linkname _sqlite3DbMallocRaw goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbMallocRaw
func _sqlite3DbMallocRaw(tls *libc.TLS, db uintptr, n Tu64) (r uintptr)

//go:linkname _sqlite3PcacheMove goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3PcacheMove
func _sqlite3PcacheMove(tls *libc.TLS, p uintptr, newPgno TPgno)

//go:linkname _sqlite3PutVarint goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3PutVarint
func _sqlite3PutVarint(tls *libc.TLS, p unsafe.Pointer, v Tu64) (r int32)

//go:linkname _defragmentPage goforj.dev/sqlite/internal/engine/sqlpart2._defragmentPage
func _defragmentPage(tls *libc.TLS, pPage uintptr, nMaxFrag int32) (r int32)

//go:linkname _sqlite3Config goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Config
var _sqlite3Config TSqlite3Config

//go:linkname Xsqlite3_free goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_free
func Xsqlite3_free(tls *libc.TLS, p uintptr)

//go:linkname _checkOom goforj.dev/sqlite/internal/engine/sqlpart8._checkOom
func _checkOom(tls *libc.TLS, pCheck unsafe.Pointer)

//go:linkname _checkAppendMsg goforj.dev/sqlite/internal/engine/sqlpart8._checkAppendMsg
func _checkAppendMsg(tls *libc.TLS, pCheck uintptr, zFormat uintptr, va uintptr)

//go:linkname _checkProgress goforj.dev/sqlite/internal/engine/sqlpart8._checkProgress
func _checkProgress(tls *libc.TLS, pCheck uintptr)

//go:linkname _checkRef goforj.dev/sqlite/internal/engine/sqlpart8._checkRef
func _checkRef(tls *libc.TLS, pCheck uintptr, iPage TPgno) (r int32)

//go:linkname _checkList goforj.dev/sqlite/internal/engine/sqlpart8._checkList
func _checkList(tls *libc.TLS, pCheck uintptr, isFreeList int32, iPage TPgno, N Tu32)

//go:linkname _btreeHeapInsert goforj.dev/sqlite/internal/engine/sqlpart11._btreeHeapInsert
func _btreeHeapInsert(tls *libc.TLS, aHeap uintptr, x Tu32)

//go:linkname _sqlite3VdbeFindCompare goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3VdbeFindCompare
func _sqlite3VdbeFindCompare(tls *libc.TLS, p uintptr) (r TRecordCompare)

//go:linkname _cursorOnLastPage goforj.dev/sqlite/internal/engine/sqlpart1._cursorOnLastPage
func _cursorOnLastPage(tls *libc.TLS, pCur uintptr) (r int32)

//go:linkname _indexCellCompare goforj.dev/sqlite/internal/engine/sqlpart4._indexCellCompare
func _indexCellCompare(tls *libc.TLS, pPage uintptr, idx int32, pIdxKey uintptr, __ccgo_fp_xRecordCompare TRecordCompare) (r int32)

//go:linkname _moveToRoot goforj.dev/sqlite/internal/engine/sqlpart2._moveToRoot
func _moveToRoot(tls *libc.TLS, pCur uintptr) (r int32)

//go:linkname _sqlite3Malloc goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Malloc
func _sqlite3Malloc(tls *libc.TLS, n Tu64) (r uintptr)

//go:linkname _sqlite3SmallTypeSizes goforj.dev/sqlite/internal/engine/sqlbase._sqlite3SmallTypeSizes
var _sqlite3SmallTypeSizes [128]Tu8

//go:linkname _sqlite3VdbeSerialGet7 goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3VdbeSerialGet7
func _sqlite3VdbeSerialGet7(tls *libc.TLS, buf uintptr, pMem uintptr) (r int32)

//go:linkname _sqlite3IntFloatCompare goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3IntFloatCompare
func _sqlite3IntFloatCompare(tls *libc.TLS, i Ti64, r float64) (r1 int32)

//go:linkname _vdbeRecordDecodeInt goforj.dev/sqlite/internal/engine/sqlpart7._vdbeRecordDecodeInt
func _vdbeRecordDecodeInt(tls *libc.TLS, serial_type Tu32, aKey uintptr) (r Ti64)

//go:linkname _sqlite3VdbeSerialGet goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3VdbeSerialGet
func _sqlite3VdbeSerialGet(tls *libc.TLS, buf uintptr, serial_type Tu32, pMem uintptr)

//go:linkname _sqlite3VdbeMemInit goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3VdbeMemInit
func _sqlite3VdbeMemInit(tls *libc.TLS, pMem unsafe.Pointer, db uintptr, flags Tu16)

//go:linkname _sqlite3VdbeMemShallowCopy goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3VdbeMemShallowCopy
func _sqlite3VdbeMemShallowCopy(tls *libc.TLS, pTo uintptr, pFrom uintptr, srcType int32)

//go:linkname _sqlite3ValueText goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ValueText
func _sqlite3ValueText(tls *libc.TLS, pVal uintptr, enc Tu8) (r uintptr)

//go:linkname _vdbeMemClear goforj.dev/sqlite/internal/engine/sqlbase._vdbeMemClear
func _vdbeMemClear(tls *libc.TLS, p uintptr)

//go:linkname _isAllZero goforj.dev/sqlite/internal/engine/sqlpart6._isAllZero
func _isAllZero(tls *libc.TLS, z uintptr, n int32) (r int32)

//go:linkname _sqlite3VarintLen goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3VarintLen
func _sqlite3VarintLen(tls *libc.TLS, v Tu64) (r int32)

//go:linkname _invalidateIncrblobCursors goforj.dev/sqlite/internal/engine/sqlpart6._invalidateIncrblobCursors
func _invalidateIncrblobCursors(tls *libc.TLS, pBtree uintptr, pgnoRoot TPgno, iRow Ti64, isClearTable int32)

//go:linkname _sqlite3BtreeNext goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3BtreeNext
func _sqlite3BtreeNext(tls *libc.TLS, pCur uintptr, flags int32) (r int32)

//go:linkname _sqlite3VarintValue goforj.dev/sqlite/internal/engine/sqlpart4._sqlite3VarintValue
func _sqlite3VarintValue(tls *libc.TLS, p uintptr) (r Ti64)

//go:linkname _moveToChild goforj.dev/sqlite/internal/engine/sqlpart2._moveToChild
func _moveToChild(tls *libc.TLS, pCur uintptr, newPgno Tu32) (r int32)

//go:linkname _sqlite3VdbeAllocUnpackedRecord goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3VdbeAllocUnpackedRecord
func _sqlite3VdbeAllocUnpackedRecord(tls *libc.TLS, pKeyInfo uintptr) (r uintptr)

//go:linkname _sqlite3VdbeRecordUnpack goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3VdbeRecordUnpack
func _sqlite3VdbeRecordUnpack(tls *libc.TLS, nKey int32, pKey uintptr, p uintptr)

//go:linkname _btreePageLookup goforj.dev/sqlite/internal/engine/sqlpart8._btreePageLookup
func _btreePageLookup(tls *libc.TLS, pBt uintptr, pgno TPgno) (r uintptr)

//go:linkname _balance goforj.dev/sqlite/internal/engine/sqlbase._balance
func _balance(tls *libc.TLS, pCur uintptr) (r int32)

//go:linkname _btreeReleaseAllCursorPages goforj.dev/sqlite/internal/engine/sqlpart7._btreeReleaseAllCursorPages
func _btreeReleaseAllCursorPages(tls *libc.TLS, pCur uintptr)

//go:linkname _sqlite3StrAccumInit goforj.dev/sqlite/internal/engine/sqlbase._sqlite3StrAccumInit
func _sqlite3StrAccumInit(tls *libc.TLS, p unsafe.Pointer, db uintptr, zBase uintptr, n int32, mx int32)

//go:linkname _sqlite3MallocZero goforj.dev/sqlite/internal/engine/sqlbase._sqlite3MallocZero
func _sqlite3MallocZero(tls *libc.TLS, n Tu64) (r uintptr)

//go:linkname _setPageReferenced goforj.dev/sqlite/internal/engine/sqlpart8._setPageReferenced
func _setPageReferenced(tls *libc.TLS, pCheck unsafe.Pointer, iPg TPgno)

//go:linkname _sqlite3VdbeMemSetInt64 goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeMemSetInt64
func _sqlite3VdbeMemSetInt64(tls *libc.TLS, pMem uintptr, val Ti64)

//go:linkname _getPageReferenced goforj.dev/sqlite/internal/engine/sqlpart8._getPageReferenced
func _getPageReferenced(tls *libc.TLS, pCheck unsafe.Pointer, iPg TPgno) (r int32)

//go:linkname _sqlite3_str_reset__ccgo_gp goforj.dev/sqlite/internal/engine/sqlbase._sqlite3_str_reset__ccgo_gp
func _sqlite3_str_reset__ccgo_gp(tls *libc.TLS, p unsafe.Pointer)

//go:linkname _sqlite3StrAccumFinish goforj.dev/sqlite/internal/engine/sqlbase._sqlite3StrAccumFinish
func _sqlite3StrAccumFinish(tls *libc.TLS, p unsafe.Pointer) (r uintptr)

//go:linkname _btreePayloadToLocal goforj.dev/sqlite/internal/engine/sqlpart11._btreePayloadToLocal
func _btreePayloadToLocal(tls *libc.TLS, pPage uintptr, nPayload Ti64) (r int32)

//go:linkname _sqlite3SetString goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3SetString
func _sqlite3SetString(tls *libc.TLS, pz uintptr, db uintptr, zNew uintptr)

//go:linkname _aType goforj.dev/sqlite/internal/engine/sqlbase._aType
var _aType [64]Tu8

//go:linkname _sqlite3PagerIsMemdb goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3PagerIsMemdb
func _sqlite3PagerIsMemdb(tls *libc.TLS, pPager uintptr) (r int32)

//go:linkname _sqlite3BtreePager goforj.dev/sqlite/internal/engine/sqlbase._sqlite3BtreePager
func _sqlite3BtreePager(tls *libc.TLS, p uintptr) (r uintptr)

//go:linkname Xsqlite3_randomness goforj.dev/sqlite/internal/engine/sqlpart8.Xsqlite3_randomness
func Xsqlite3_randomness(tls *libc.TLS, N int32, pBuf uintptr)

//go:linkname Xsqlite3_snprintf goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_snprintf
func Xsqlite3_snprintf(tls *libc.TLS, n int32, zBuf uintptr, zFormat uintptr, va uintptr) (r uintptr)

//go:linkname _execSqlF goforj.dev/sqlite/internal/engine/sqlpart7._execSqlF
func _execSqlF(tls *libc.TLS, db uintptr, pzErrMsg uintptr, zSql uintptr, va uintptr) (r int32)

//go:linkname _sqlite3BtreeGetRequestedReserve goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3BtreeGetRequestedReserve
func _sqlite3BtreeGetRequestedReserve(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _sqlite3OsFileSize goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3OsFileSize
func _sqlite3OsFileSize(tls *libc.TLS, id uintptr, pSize uintptr) (r int32)

//go:linkname _sqlite3BtreeGetFilename goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3BtreeGetFilename
func _sqlite3BtreeGetFilename(tls *libc.TLS, p uintptr) (r uintptr)

//go:linkname Xsqlite3_uri_int64 goforj.dev/sqlite/internal/engine/sqlpart8.Xsqlite3_uri_int64
func Xsqlite3_uri_int64(tls *libc.TLS, zFilename uintptr, zParam uintptr, bDflt Tsqlite3_int64) (r Tsqlite3_int64)

//go:linkname _sqlite3BtreeSetCacheSize goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3BtreeSetCacheSize
func _sqlite3BtreeSetCacheSize(tls *libc.TLS, p uintptr, mxPage int32) (r int32)

//go:linkname _sqlite3BtreeSetSpillSize goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3BtreeSetSpillSize
func _sqlite3BtreeSetSpillSize(tls *libc.TLS, p uintptr, mxPage int32) (r int32)

//go:linkname _sqlite3BtreeSetPagerFlags goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3BtreeSetPagerFlags
func _sqlite3BtreeSetPagerFlags(tls *libc.TLS, p uintptr, pgFlags uint32) (r int32)

//go:linkname _execSql goforj.dev/sqlite/internal/engine/sqlpart7._execSql
func _execSql(tls *libc.TLS, db uintptr, pzErrMsg uintptr, zSql uintptr) (r int32)

//go:linkname _sqlite3ConnectionBlocked goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3ConnectionBlocked
func _sqlite3ConnectionBlocked(tls *libc.TLS, db uintptr, pBlocker uintptr)

//go:linkname _querySharedCacheTableLock goforj.dev/sqlite/internal/engine/sqlpart8._querySharedCacheTableLock
func _querySharedCacheTableLock(tls *libc.TLS, p uintptr, iTab TPgno, eLock Tu8) (r int32)

//go:linkname _btreeInvokeBusyHandler goforj.dev/sqlite/internal/engine/sqlpart11._btreeInvokeBusyHandler
func _btreeInvokeBusyHandler(tls *libc.TLS, pArg uintptr) (r int32)

//go:linkname _lockBtree goforj.dev/sqlite/internal/engine/sqlpart8._lockBtree
func _lockBtree(tls *libc.TLS, pBt uintptr) (r int32)

//go:linkname _sqlite3PagerBegin goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3PagerBegin
func _sqlite3PagerBegin(tls *libc.TLS, pPager uintptr, exFlag int32, subjInMemory int32) (r int32)

//go:linkname _newDatabase goforj.dev/sqlite/internal/engine/sqlpart6._newDatabase
func _newDatabase(tls *libc.TLS, pBt uintptr) (r int32)

//go:linkname _unlockBtreeIfUnused goforj.dev/sqlite/internal/engine/sqlpart2._unlockBtreeIfUnused
func _unlockBtreeIfUnused(tls *libc.TLS, pBt uintptr)

//go:linkname _sqlite3PagerOpenSavepoint goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3PagerOpenSavepoint
func _sqlite3PagerOpenSavepoint(tls *libc.TLS, pPager uintptr, nSavepoint int32) (r int32)

//go:linkname _sqlite3BtreeSetPageSize goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3BtreeSetPageSize
func _sqlite3BtreeSetPageSize(tls *libc.TLS, p uintptr, pageSize int32, nReserve int32, iFix int32) (r int32)

//go:linkname _sqlite3BtreeGetPageSize goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3BtreeGetPageSize
func _sqlite3BtreeGetPageSize(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _sqlite3BtreeGetAutoVacuum goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3BtreeGetAutoVacuum
func _sqlite3BtreeGetAutoVacuum(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _sqlite3BtreeSetAutoVacuum goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3BtreeSetAutoVacuum
func _sqlite3BtreeSetAutoVacuum(tls *libc.TLS, p uintptr, autoVacuum int32) (r int32)

//go:linkname _aCopy goforj.dev/sqlite/internal/engine/sqlbase._aCopy
var _aCopy [10]uint8

//go:linkname _sqlite3BtreeCopyFile goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3BtreeCopyFile
func _sqlite3BtreeCopyFile(tls *libc.TLS, pTo uintptr, pFrom uintptr) (r int32)

//go:linkname _sqlite3BtreeCommit goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3BtreeCommit
func _sqlite3BtreeCommit(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _sqlite3BtreeClose goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3BtreeClose
func _sqlite3BtreeClose(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _sqlite3ResetAllSchemasOfConnection goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3ResetAllSchemasOfConnection
func _sqlite3ResetAllSchemasOfConnection(tls *libc.TLS, db uintptr)

//go:linkname _sqlite3VdbeEnter goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3VdbeEnter
func _sqlite3VdbeEnter(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3VdbeSetChanges goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3VdbeSetChanges
func _sqlite3VdbeSetChanges(tls *libc.TLS, db uintptr, nChange Ti64)

//go:linkname _sqlite3VdbeFrameRestore goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3VdbeFrameRestore
func _sqlite3VdbeFrameRestore(tls *libc.TLS, pFrame uintptr) (r int32)

//go:linkname _sqlite3VdbeError goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3VdbeError
func _sqlite3VdbeError(tls *libc.TLS, p uintptr, zFormat uintptr, va uintptr)

//go:linkname _azType goforj.dev/sqlite/internal/engine/sqlbase._azType
var _azType [4]uintptr

//go:linkname _sqlite3MPrintf goforj.dev/sqlite/internal/engine/sqlbase._sqlite3MPrintf
func _sqlite3MPrintf(tls *libc.TLS, db uintptr, zFormat uintptr, va uintptr) (r uintptr)

//go:linkname _sqlite3VdbeLogAbort goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3VdbeLogAbort
func _sqlite3VdbeLogAbort(tls *libc.TLS, p uintptr, rc int32, pOp uintptr, aOp uintptr)

//go:linkname _sqlite3VdbeHalt goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3VdbeHalt
func _sqlite3VdbeHalt(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _out2Prerelease goforj.dev/sqlite/internal/engine/sqlpart5._out2Prerelease
func _out2Prerelease(tls *libc.TLS, p uintptr, pOp uintptr) (r uintptr)

//go:linkname _sqlite3VdbeMemSetStr goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3VdbeMemSetStr
func _sqlite3VdbeMemSetStr(tls *libc.TLS, pMem uintptr, z uintptr, n Ti64, enc Tu8, __ccgo_fp_xDel uintptr) (r int32)

//go:linkname _sqlite3VdbeChangeEncoding goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeChangeEncoding
func _sqlite3VdbeChangeEncoding(tls *libc.TLS, pMem uintptr, desiredEnc int32) (r int32)

//go:linkname _sqlite3VdbeMemSetNull goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeMemSetNull
func _sqlite3VdbeMemSetNull(tls *libc.TLS, pMem uintptr)

//go:linkname _sqlite3VdbeMemSetZeroBlob goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3VdbeMemSetZeroBlob
func _sqlite3VdbeMemSetZeroBlob(tls *libc.TLS, pMem uintptr, n int32)

//go:linkname _sqlite3VdbeMemExpandBlob goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeMemExpandBlob
func _sqlite3VdbeMemExpandBlob(tls *libc.TLS, pMem uintptr) (r int32)

//go:linkname _sqlite3VdbeMemTooBig goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3VdbeMemTooBig
func _sqlite3VdbeMemTooBig(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _sqlite3VdbeMemMove goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3VdbeMemMove
func _sqlite3VdbeMemMove(tls *libc.TLS, pTo uintptr, pFrom uintptr)

//go:linkname _sqlite3VdbeMemMakeWriteable goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeMemMakeWriteable
func _sqlite3VdbeMemMakeWriteable(tls *libc.TLS, pMem uintptr) (r int32)

//go:linkname _sqlite3VdbeCheckFkImmediate goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3VdbeCheckFkImmediate
func _sqlite3VdbeCheckFkImmediate(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _sqlite3VdbeMemStringify goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeMemStringify
func _sqlite3VdbeMemStringify(tls *libc.TLS, pMem uintptr, enc Tu8, bForce Tu8) (r int32)

//go:linkname _sqlite3VdbeMemGrow goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeMemGrow
func _sqlite3VdbeMemGrow(tls *libc.TLS, pMem uintptr, n int32, bPreserve int32) (r int32)

//go:linkname _numericType goforj.dev/sqlite/internal/engine/sqlpart11._numericType
func _numericType(tls *libc.TLS, pMem uintptr) (r Tu16)

//go:linkname _sqlite3VdbeRealValue goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeRealValue
func _sqlite3VdbeRealValue(tls *libc.TLS, pMem uintptr) (r float64)

//go:linkname _sqlite3VdbeIntValue goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeIntValue
func _sqlite3VdbeIntValue(tls *libc.TLS, pMem uintptr) (r Ti64)

//go:linkname _sqlite3IsNaN goforj.dev/sqlite/internal/engine/sqlbase._sqlite3IsNaN
func _sqlite3IsNaN(tls *libc.TLS, _x float64) (r int32)

//go:linkname _sqlite3VdbeMemIntegerify goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3VdbeMemIntegerify
func _sqlite3VdbeMemIntegerify(tls *libc.TLS, pMem uintptr) (r int32)

//go:linkname _sqlite3RealToI64 goforj.dev/sqlite/internal/engine/sqlbase._sqlite3RealToI64
func _sqlite3RealToI64(tls *libc.TLS, r float64) (r1 Ti64)

//go:linkname _applyAffinity goforj.dev/sqlite/internal/engine/sqlpart3._applyAffinity
func _applyAffinity(tls *libc.TLS, pRec uintptr, affinity int8, enc Tu8)

//go:linkname _sqlite3VdbeMemRealify goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3VdbeMemRealify
func _sqlite3VdbeMemRealify(tls *libc.TLS, pMem uintptr) (r int32)

//go:linkname _sqlite3VdbeMemCast goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3VdbeMemCast
func _sqlite3VdbeMemCast(tls *libc.TLS, pMem uintptr, aff Tu8, encoding Tu8) (r int32)

//go:linkname _sqlite3aGTb goforj.dev/sqlite/internal/engine/sqlbase._sqlite3aGTb
var _sqlite3aGTb uintptr

//go:linkname _sqlite3aLTb goforj.dev/sqlite/internal/engine/sqlbase._sqlite3aLTb
var _sqlite3aLTb uintptr

//go:linkname _sqlite3aEQb goforj.dev/sqlite/internal/engine/sqlbase._sqlite3aEQb
var _sqlite3aEQb uintptr

//go:linkname Xsqlite3_msize goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_msize
func Xsqlite3_msize(tls *libc.TLS, p uintptr) (r Tsqlite3_uint64)

//go:linkname _sqlite3CtypeMap goforj.dev/sqlite/internal/engine/sqlbase._sqlite3CtypeMap
var _sqlite3CtypeMap [256]uint8

//go:linkname _sqlite3Fp10Convert2 goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Fp10Convert2
func _sqlite3Fp10Convert2(tls *libc.TLS, d Tu64, p int32) (r float64)

//go:linkname _sqlite3DbStrNDup goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbStrNDup
func _sqlite3DbStrNDup(tls *libc.TLS, db uintptr, z uintptr, n Tu64) (r uintptr)

//go:linkname _sqlite3RealSameAsInt goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3RealSameAsInt
func _sqlite3RealSameAsInt(tls *libc.TLS, _r1 float64, i Tsqlite3_int64) (r int32)

//go:linkname _compare2pow63 goforj.dev/sqlite/internal/engine/sqlbase._compare2pow63
func _compare2pow63(tls *libc.TLS, zNum uintptr, incr int32) (r int32)

//go:linkname _sqlite3MemCompare goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3MemCompare
func _sqlite3MemCompare(tls *libc.TLS, pMem1 uintptr, pMem2 uintptr, pColl uintptr) (r int32)

//go:linkname _sqlite3VdbeBooleanValue goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3VdbeBooleanValue
func _sqlite3VdbeBooleanValue(tls *libc.TLS, pMem uintptr, ifNull int32) (r int32)

//go:linkname _and_logic goforj.dev/sqlite/internal/engine/sqlbase._and_logic
var _and_logic [9]uint8

//go:linkname _or_logic goforj.dev/sqlite/internal/engine/sqlbase._or_logic
var _or_logic [9]uint8

//go:linkname _aMask goforj.dev/sqlite/internal/engine/sqlbase._aMask
var _aMask [12]uint8

//go:linkname _sqlite3BtreeOffset goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3BtreeOffset
func _sqlite3BtreeOffset(tls *libc.TLS, pCur uintptr) (r Ti64)

//go:linkname _sqlite3VdbeHandleMovedCursor goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3VdbeHandleMovedCursor
func _sqlite3VdbeHandleMovedCursor(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _sqlite3VdbeMemFromBtreeZeroOffset goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3VdbeMemFromBtreeZeroOffset
func _sqlite3VdbeMemFromBtreeZeroOffset(tls *libc.TLS, pCur uintptr, amt Tu32, pMem uintptr) (r int32)

//go:linkname _sqlite3VdbeMemRelease goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeMemRelease
func _sqlite3VdbeMemRelease(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3Get8byte goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3Get8byte
func _sqlite3Get8byte(tls *libc.TLS, p unsafe.Pointer) (r Tu64)

//go:linkname _aFlag1 goforj.dev/sqlite/internal/engine/sqlbase._aFlag1
var _aFlag1 [2]Tu16

//go:linkname _vdbeColumnFromOverflow goforj.dev/sqlite/internal/engine/sqlpart2._vdbeColumnFromOverflow
func _vdbeColumnFromOverflow(tls *libc.TLS, pC uintptr, iCol int32, t Tu32, iOffset Ti64, cacheStatus Tu32, colCacheCtr Tu32, pDest uintptr) (r int32)

//go:linkname _azTypes goforj.dev/sqlite/internal/engine/sqlbase._azTypes
var _azTypes [5]uintptr

//go:linkname _sqlite3StdType goforj.dev/sqlite/internal/engine/sqlbase._sqlite3StdType
var _sqlite3StdType [6]uintptr

//go:linkname _sqlite3VdbeMemClearAndResize goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeMemClearAndResize
func _sqlite3VdbeMemClearAndResize(tls *libc.TLS, pMem uintptr, szNew int32) (r int32)

//go:linkname _sqlite3BSwap64 goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3BSwap64
func _sqlite3BSwap64(tls *libc.TLS, x Tu64) (r Tu64)

//go:linkname _aShift1 goforj.dev/sqlite/internal/engine/sqlbase._aShift1
var _aShift1 [8]Tu8

//go:linkname _sqlite3BtreeRowCountEst goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3BtreeRowCountEst
func _sqlite3BtreeRowCountEst(tls *libc.TLS, pCur uintptr) (r Ti64)

//go:linkname _moveToParent goforj.dev/sqlite/internal/engine/sqlpart2._moveToParent
func _moveToParent(tls *libc.TLS, pCur uintptr)

//go:linkname _sqlite3VtabSavepoint goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3VtabSavepoint
func _sqlite3VtabSavepoint(tls *libc.TLS, db uintptr, op int32, iSavepoint int32) (r int32)

//go:linkname _sqlite3DbMallocRawNN goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbMallocRawNN
func _sqlite3DbMallocRawNN(tls *libc.TLS, db uintptr, n Tu64) (r uintptr)

//go:linkname _sqlite3StrICmp goforj.dev/sqlite/internal/engine/sqlbase._sqlite3StrICmp
func _sqlite3StrICmp(tls *libc.TLS, zLeft uintptr, zRight uintptr) (r int32)

//go:linkname _sqlite3VdbeCheckFkDeferred goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3VdbeCheckFkDeferred
func _sqlite3VdbeCheckFkDeferred(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _sqlite3BtreeTripAllCursors goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3BtreeTripAllCursors
func _sqlite3BtreeTripAllCursors(tls *libc.TLS, pBtree uintptr, errCode int32, writeOnly int32) (r int32)

//go:linkname _sqlite3BtreeSavepoint goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3BtreeSavepoint
func _sqlite3BtreeSavepoint(tls *libc.TLS, p uintptr, op int32, iSavepoint int32) (r int32)

//go:linkname _sqlite3ExpirePreparedStatements goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3ExpirePreparedStatements
func _sqlite3ExpirePreparedStatements(tls *libc.TLS, db uintptr, iCode int32)

//go:linkname _sqlite3RollbackAll goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3RollbackAll
func _sqlite3RollbackAll(tls *libc.TLS, db uintptr, tripCode int32)

//go:linkname _sqlite3CloseSavepoints goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3CloseSavepoints
func _sqlite3CloseSavepoints(tls *libc.TLS, db uintptr)

//go:linkname _sqlite3BtreeBeginStmt goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3BtreeBeginStmt
func _sqlite3BtreeBeginStmt(tls *libc.TLS, p uintptr, iStatement int32) (r int32)

//go:linkname _sqlite3DbStrDup goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbStrDup
func _sqlite3DbStrDup(tls *libc.TLS, db uintptr, z uintptr) (r uintptr)

//go:linkname _sqlite3ResetOneSchema goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ResetOneSchema
func _sqlite3ResetOneSchema(tls *libc.TLS, db uintptr, iDb int32)

//go:linkname _sqlite3FkClearTriggerCache goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3FkClearTriggerCache
func _sqlite3FkClearTriggerCache(tls *libc.TLS, db uintptr, iDb int32)

//go:linkname _sqlite3BtreeClearCursor goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3BtreeClearCursor
func _sqlite3BtreeClearCursor(tls *libc.TLS, pCur uintptr)

//go:linkname _allocateCursor goforj.dev/sqlite/internal/engine/sqlpart2._allocateCursor
func _allocateCursor(tls *libc.TLS, p uintptr, iCur int32, nField int32, eCurType Tu8) (r uintptr)

//go:linkname _sqlite3BtreeCursor goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3BtreeCursor
func _sqlite3BtreeCursor(tls *libc.TLS, p uintptr, iTable TPgno, wrFlag int32, pKeyInfo uintptr, pCur uintptr) (r int32)

//go:linkname _sqlite3BtreeOpen goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3BtreeOpen
func _sqlite3BtreeOpen(tls *libc.TLS, pVfs uintptr, zFilename uintptr, db uintptr, ppBtree unsafe.Pointer, flags int32, vfsFlags int32) (r int32)

//go:linkname _vfsFlags goforj.dev/sqlite/internal/engine/sqlbase._vfsFlags
var _vfsFlags int32

//go:linkname _sqlite3VdbeSorterInit goforj.dev/sqlite/internal/engine/sqlinit._sqlite3VdbeSorterInit
func _sqlite3VdbeSorterInit(tls *libc.TLS, db uintptr, nField int32, pCsr uintptr) (r int32)

//go:linkname _fakeCursor goforj.dev/sqlite/internal/engine/sqlbase._fakeCursor
var _fakeCursor Tu8

//go:linkname _sqlite3VdbeFreeCursorNN goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3VdbeFreeCursorNN
func _sqlite3VdbeFreeCursorNN(tls *libc.TLS, p uintptr, pCx uintptr)

//go:linkname _moveToRightmost goforj.dev/sqlite/internal/engine/sqlpart2._moveToRightmost
func _moveToRightmost(tls *libc.TLS, pCur uintptr) (r int32)

//go:linkname _sqlite3BtreeCursorHasHint goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3BtreeCursorHasHint
func _sqlite3BtreeCursorHasHint(tls *libc.TLS, pCsr uintptr, mask uint32) (r int32)

//go:linkname _sqlite3BtreePrevious goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3BtreePrevious
func _sqlite3BtreePrevious(tls *libc.TLS, pCur uintptr, flags int32) (r int32)

//go:linkname _sqlite3VdbePreUpdateHook goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3VdbePreUpdateHook
func _sqlite3VdbePreUpdateHook(tls *libc.TLS, v uintptr, pCsr uintptr, op int32, zDb uintptr, pTab uintptr, iKey1 Ti64, iReg int32, iBlobWrite int32)

//go:linkname _saveCursorKey goforj.dev/sqlite/internal/engine/sqlpart2._saveCursorKey
func _saveCursorKey(tls *libc.TLS, pCur uintptr) (r int32)

//go:linkname _sqlite3VdbeSorterRowkey goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3VdbeSorterRowkey
func _sqlite3VdbeSorterRowkey(tls *libc.TLS, pCsr uintptr, pOut uintptr) (r int32)

//go:linkname _sqlite3VtabImportErrmsg goforj.dev/sqlite/internal/engine/sqlpart4._sqlite3VtabImportErrmsg
func _sqlite3VtabImportErrmsg(tls *libc.TLS, p uintptr, pVtab uintptr)

//go:linkname _sqlite3VdbeCursorRestore goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3VdbeCursorRestore
func _sqlite3VdbeCursorRestore(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _moveToLeftmost goforj.dev/sqlite/internal/engine/sqlpart2._moveToLeftmost
func _moveToLeftmost(tls *libc.TLS, pCur uintptr) (r int32)

//go:linkname _sqlite3LogEst goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3LogEst
func _sqlite3LogEst(tls *libc.TLS, x Tu64) (r TLogEst)

//go:linkname _vdbeSorterSort goforj.dev/sqlite/internal/engine/sqlpart2._vdbeSorterSort
func _vdbeSorterSort(tls *libc.TLS, pTask uintptr, pList uintptr) (r int32)

//go:linkname _vdbeSorterFlushPMA goforj.dev/sqlite/internal/engine/sqlpart2._vdbeSorterFlushPMA
func _vdbeSorterFlushPMA(tls *libc.TLS, pSorter uintptr) (r int32)

//go:linkname _vdbeSorterJoinAll goforj.dev/sqlite/internal/engine/sqlpart2._vdbeSorterJoinAll
func _vdbeSorterJoinAll(tls *libc.TLS, pSorter uintptr, rcin int32) (r int32)

//go:linkname _vdbeSorterSetupMerge goforj.dev/sqlite/internal/engine/sqlpart10._vdbeSorterSetupMerge
func _vdbeSorterSetupMerge(tls *libc.TLS, pSorter uintptr) (r int32)

//go:linkname _sqlite3VdbeSorterNext goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3VdbeSorterNext
func _sqlite3VdbeSorterNext(tls *libc.TLS, db uintptr, pCsr uintptr) (r int32)

//go:linkname _sqlite3VdbeSorterWrite goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3VdbeSorterWrite
func _sqlite3VdbeSorterWrite(tls *libc.TLS, pCsr uintptr, pVal uintptr) (r int32)

//go:linkname _vdbeSkipField goforj.dev/sqlite/internal/engine/sqlpart1._vdbeSkipField
func _vdbeSkipField(tls *libc.TLS, mask TBitmask, iCol int32, pMem1 uintptr, pMem2 uintptr, bIntegrity int32) (r int32)

//go:linkname _sqlite3WritableSchema goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3WritableSchema
func _sqlite3WritableSchema(tls *libc.TLS, db uintptr) (r int32)

//go:linkname _sqlite3RootPageMoved goforj.dev/sqlite/internal/engine/sqlpart4._sqlite3RootPageMoved
func _sqlite3RootPageMoved(tls *libc.TLS, db uintptr, iDb int32, iFrom TPgno, iTo TPgno)

//go:linkname _sqlite3VdbeSorterReset goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3VdbeSorterReset
func _sqlite3VdbeSorterReset(tls *libc.TLS, db uintptr, pSorter uintptr)

//go:linkname _sqlite3BtreeClearTableOfCursor goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3BtreeClearTableOfCursor
func _sqlite3BtreeClearTableOfCursor(tls *libc.TLS, pCur uintptr) (r int32)

//go:linkname _sqlite3SafetyCheckOk goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3SafetyCheckOk
func _sqlite3SafetyCheckOk(tls *libc.TLS, db uintptr) (r int32)

//go:linkname Xsqlite3_mutex_enter goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_mutex_enter
func Xsqlite3_mutex_enter(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3Error goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3Error
func _sqlite3Error(tls *libc.TLS, db uintptr, err_code int32)

//go:linkname _btreeEnterAll goforj.dev/sqlite/internal/engine/sqlpart9._btreeEnterAll
func _btreeEnterAll(tls *libc.TLS, db uintptr)

//go:linkname Xsqlite3_stmt_isexplain goforj.dev/sqlite/internal/engine/sqlpart11.Xsqlite3_stmt_isexplain
func Xsqlite3_stmt_isexplain(tls *libc.TLS, pStmt uintptr) (r int32)

//go:linkname _sqlite3ErrorMsg goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ErrorMsg
func _sqlite3ErrorMsg(tls *libc.TLS, pParse unsafe.Pointer, zFormat uintptr, va uintptr)

//go:linkname _sqlite3BtreeSchemaLocked goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3BtreeSchemaLocked
func _sqlite3BtreeSchemaLocked(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _sqlite3ErrorWithMsg goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3ErrorWithMsg
func _sqlite3ErrorWithMsg(tls *libc.TLS, db uintptr, err_code int32, zFormat uintptr, va uintptr)

//go:linkname _sqlite3VtabUnlockList goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3VtabUnlockList
func _sqlite3VtabUnlockList(tls *libc.TLS, db uintptr)

//go:linkname _sqlite3ApiExit goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3ApiExit
func _sqlite3ApiExit(tls *libc.TLS, db uintptr, rc int32) (r int32)

//go:linkname _sqlite3RunParser goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3RunParser
func _sqlite3RunParser(tls *libc.TLS, pParse uintptr, zSql uintptr) (r int32)

//go:linkname _sqlite3VdbeSetSql goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3VdbeSetSql
func _sqlite3VdbeSetSql(tls *libc.TLS, p uintptr, z uintptr, n int32, prepFlags Tu8)

//go:linkname _sqlite3BtreeTxnState goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3BtreeTxnState
func _sqlite3BtreeTxnState(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _sqlite3OomFault goforj.dev/sqlite/internal/engine/sqlbase._sqlite3OomFault
func _sqlite3OomFault(tls *libc.TLS, db uintptr) (r uintptr)

//go:linkname _sqlite3VdbeFinalize goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3VdbeFinalize
func _sqlite3VdbeFinalize(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _sqlite3ErrorClear goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3ErrorClear
func _sqlite3ErrorClear(tls *libc.TLS, db uintptr)

//go:linkname _sqlite3ParseObjectReset goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ParseObjectReset
func _sqlite3ParseObjectReset(tls *libc.TLS, pParse unsafe.Pointer)

//go:linkname _btreeLeaveAll goforj.dev/sqlite/internal/engine/sqlpart9._btreeLeaveAll
func _btreeLeaveAll(tls *libc.TLS, db uintptr)

//go:linkname Xsqlite3_mutex_leave goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_mutex_leave
func Xsqlite3_mutex_leave(tls *libc.TLS, p uintptr)

//go:linkname Xsqlite3_step goforj.dev/sqlite/internal/engine/sqlpart2.Xsqlite3_step
func Xsqlite3_step(tls *libc.TLS, pStmt uintptr) (r int32)

//go:linkname Xsqlite3_column_count goforj.dev/sqlite/internal/engine/sqlpart6.Xsqlite3_column_count
func Xsqlite3_column_count(tls *libc.TLS, pStmt uintptr) (r int32)

//go:linkname _columnName goforj.dev/sqlite/internal/engine/sqlpart9._columnName
func _columnName(tls *libc.TLS, pStmt uintptr, N int32, useUtf16 int32, useType int32) (r uintptr)

//go:linkname Xsqlite3_column_text goforj.dev/sqlite/internal/engine/sqlpart9.Xsqlite3_column_text
func Xsqlite3_column_text(tls *libc.TLS, pStmt uintptr, i int32) (r uintptr)

//go:linkname Xsqlite3_column_type goforj.dev/sqlite/internal/engine/sqlpart6.Xsqlite3_column_type
func Xsqlite3_column_type(tls *libc.TLS, pStmt uintptr, i int32) (r int32)

//go:linkname Xsqlite3_errmsg goforj.dev/sqlite/internal/engine/sqlpart9.Xsqlite3_errmsg
func Xsqlite3_errmsg(tls *libc.TLS, db uintptr) (r uintptr)

//go:linkname _sqlite3SchemaClear goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3SchemaClear
func _sqlite3SchemaClear(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3InitOne goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3InitOne
func _sqlite3InitOne(tls *libc.TLS, db uintptr, iDb int32, pzErrMsg uintptr, mFlags Tu32) (r int32)

//go:linkname _sqlite3AnalysisLoad goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3AnalysisLoad
func _sqlite3AnalysisLoad(tls *libc.TLS, db uintptr, iDb int32) (r int32)

//go:linkname _sqlite3UnlinkAndDeleteTable goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3UnlinkAndDeleteTable
func _sqlite3UnlinkAndDeleteTable(tls *libc.TLS, db uintptr, iDb int32, zTabName uintptr)

//go:linkname _sqlite3UnlinkAndDeleteIndex goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3UnlinkAndDeleteIndex
func _sqlite3UnlinkAndDeleteIndex(tls *libc.TLS, db uintptr, iDb int32, zIdxName uintptr)

//go:linkname _sqlite3UnlinkAndDeleteTrigger goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3UnlinkAndDeleteTrigger
func _sqlite3UnlinkAndDeleteTrigger(tls *libc.TLS, db uintptr, iDb int32, zName uintptr)

//go:linkname _sqlite3VdbeMemSetRowSet goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3VdbeMemSetRowSet
func _sqlite3VdbeMemSetRowSet(tls *libc.TLS, pMem uintptr) (r int32)

//go:linkname _sqlite3RowSetInsert goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3RowSetInsert
func _sqlite3RowSetInsert(tls *libc.TLS, p uintptr, rowid Ti64)

//go:linkname _rowSetEntrySort goforj.dev/sqlite/internal/engine/sqlpart9._rowSetEntrySort
func _rowSetEntrySort(tls *libc.TLS, pIn uintptr) (r uintptr)

//go:linkname _sqlite3RowSetClear goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3RowSetClear
func _sqlite3RowSetClear(tls *libc.TLS, pArg uintptr)

//go:linkname _sqlite3RowSetTest goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3RowSetTest
func _sqlite3RowSetTest(tls *libc.TLS, pRowSet uintptr, iBatch int32, iRowid Tsqlite3_int64) (r int32)

//go:linkname _sqlite3DbMallocZero goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbMallocZero
func _sqlite3DbMallocZero(tls *libc.TLS, db uintptr, n Tu64) (r uintptr)

//go:linkname _sqlite3VdbeFrameMemDel goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3VdbeFrameMemDel
func _sqlite3VdbeFrameMemDel(tls *libc.TLS, pArg uintptr)

//go:linkname _sqlite3VdbeMemAggValue goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3VdbeMemAggValue
func _sqlite3VdbeMemAggValue(tls *libc.TLS, pAccum uintptr, pOut uintptr, pFunc uintptr) (r int32)

//go:linkname _sqlite3VdbeMemFinalize goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeMemFinalize
func _sqlite3VdbeMemFinalize(tls *libc.TLS, pMem uintptr, pFunc uintptr) (r int32)

//go:linkname _sqlite3Checkpoint goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3Checkpoint
func _sqlite3Checkpoint(tls *libc.TLS, db uintptr, iDb int32, eMode int32, pnLog uintptr, pnCkpt uintptr) (r int32)

//go:linkname _sqlite3PagerOkToChangeJournalMode goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3PagerOkToChangeJournalMode
func _sqlite3PagerOkToChangeJournalMode(tls *libc.TLS, pPager uintptr) (r int32)

//go:linkname _sqlite3PagerFilename goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3PagerFilename
func _sqlite3PagerFilename(tls *libc.TLS, pPager uintptr, nullIfMemDb int32) (r uintptr)

//go:linkname _sqlite3PagerWalSupported goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3PagerWalSupported
func _sqlite3PagerWalSupported(tls *libc.TLS, pPager uintptr) (r int32)

//go:linkname _sqlite3PagerCloseWal goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3PagerCloseWal
func _sqlite3PagerCloseWal(tls *libc.TLS, pPager uintptr, db uintptr) (r int32)

//go:linkname _sqlite3PagerSetJournalMode goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3PagerSetJournalMode
func _sqlite3PagerSetJournalMode(tls *libc.TLS, pPager uintptr, eMode int32) (r int32)

//go:linkname _sqlite3BtreeSetVersion goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3BtreeSetVersion
func _sqlite3BtreeSetVersion(tls *libc.TLS, pBtree uintptr, iVersion int32) (r int32)

//go:linkname _azModeName goforj.dev/sqlite/internal/engine/sqlbase._azModeName
var _azModeName [6]uintptr

//go:linkname _sqlite3BtreeIncrVacuum goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3BtreeIncrVacuum
func _sqlite3BtreeIncrVacuum(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _sqlite3BtreeCursorPin goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3BtreeCursorPin
func _sqlite3BtreeCursorPin(tls *libc.TLS, pCur uintptr)

//go:linkname _sqlite3BtreeCursorUnpin goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3BtreeCursorUnpin
func _sqlite3BtreeCursorUnpin(tls *libc.TLS, pCur uintptr)

//go:linkname _sqlite3BtreeLockTable goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3BtreeLockTable
func _sqlite3BtreeLockTable(tls *libc.TLS, p uintptr, iTab int32, isWriteLock Tu8) (r int32)

//go:linkname _sqlite3VtabBegin goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3VtabBegin
func _sqlite3VtabBegin(tls *libc.TLS, db uintptr, pVTab uintptr) (r int32)

//go:linkname _sqlite3VdbeMemCopy goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3VdbeMemCopy
func _sqlite3VdbeMemCopy(tls *libc.TLS, pTo uintptr, pFrom uintptr) (r int32)

//go:linkname _sqlite3VtabCallCreate goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3VtabCallCreate
func _sqlite3VtabCallCreate(tls *libc.TLS, db uintptr, iDb int32, zTab uintptr, pzErr uintptr) (r int32)

//go:linkname _sqlite3VtabCallDestroy goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3VtabCallDestroy
func _sqlite3VtabCallDestroy(tls *libc.TLS, db uintptr, iDb int32, zTab uintptr) (r int32)

//go:linkname _sqlite3VtabUnlock goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3VtabUnlock
func _sqlite3VtabUnlock(tls *libc.TLS, pVTab uintptr)

//go:linkname Xsqlite3_initialize goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_initialize
func Xsqlite3_initialize(tls *libc.TLS) (r int32)

//go:linkname _sqlite3VdbeMemSetPointer goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3VdbeMemSetPointer
func _sqlite3VdbeMemSetPointer(tls *libc.TLS, pMem uintptr, pPtr uintptr, zPType uintptr, __ccgo_fp_xDestructor uintptr)

//go:linkname _sqlite3BtreeMaxPageCount goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3BtreeMaxPageCount
func _sqlite3BtreeMaxPageCount(tls *libc.TLS, p uintptr, mxPage TPgno) (r TPgno)

//go:linkname _sqlite3VdbeDeleteAuxData goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3VdbeDeleteAuxData
func _sqlite3VdbeDeleteAuxData(tls *libc.TLS, db uintptr, pp uintptr, iOp int32, mask int32)

//go:linkname _filterHash goforj.dev/sqlite/internal/engine/sqlpart3._filterHash
func _filterHash(tls *libc.TLS, aMem uintptr, pOp uintptr) (r Tu64)

//go:linkname _sqlite3VdbeExpandSql goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3VdbeExpandSql
func _sqlite3VdbeExpandSql(tls *libc.TLS, p uintptr, zRawSql uintptr) (r uintptr)

//go:linkname _sqlite3ErrStr goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3ErrStr
func _sqlite3ErrStr(tls *libc.TLS, rc int32) (r uintptr)

//go:linkname _sqlite3SystemError goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3SystemError
func _sqlite3SystemError(tls *libc.TLS, db uintptr, rc int32)

//go:linkname _vdbeLeave goforj.dev/sqlite/internal/engine/sqlpart11._vdbeLeave
func _vdbeLeave(tls *libc.TLS, p uintptr)

//go:linkname callbackXsqlite3_free goforj.dev/sqlite/internal/engine/sqlbase.callbackXsqlite3_free
func callbackXsqlite3_free() func(tls *libc.TLS, p uintptr)

//go:linkname callback_sqlite3InitCallback goforj.dev/sqlite/internal/engine/sqlpart7.callback_sqlite3InitCallback
func callback_sqlite3InitCallback() func(tls *libc.TLS, pInit uintptr, argc int32, argv uintptr, NotUsed uintptr) int32

//go:linkname callback_sqlite3VdbeValueListFree goforj.dev/sqlite/internal/engine/sqlpart10.callback_sqlite3VdbeValueListFree
func callback_sqlite3VdbeValueListFree() func(tls *libc.TLS, pToDelete uintptr)

//go:linkname callback_sqlite3RCStrUnref goforj.dev/sqlite/internal/engine/sqlbase.callback_sqlite3RCStrUnref
func callback_sqlite3RCStrUnref() func(tls *libc.TLS, z uintptr)

const BTALLOC_ANY = 0

const BTALLOC_EXACT = 1

const BTALLOC_LE = 2

const BTCURSOR_MAX_DEPTH = 20

const BTREE_AUXDELETE = 4

const BTREE_BLOBKEY = 2

const BTREE_LARGEST_ROOT_PAGE = 4

const BTREE_SCHEMA_VERSION = 1

const BTREE_SEEK_EQ = 2

const BTREE_WRCSR = 4

const CACHE_STALE = 0

const COLNAME_NAME = 0

const COLTYPE_BLOB = 2

const COLTYPE_INT = 3

const COLTYPE_INTEGER = 4

const COLTYPE_REAL = 5

const COLTYPE_TEXT = 6

const CURSOR_INVALID = 1

const CURSOR_REQUIRESEEK = 3

const CURSOR_SKIPNEXT = 2

const CURSOR_VALID = 0

const CURTYPE_BTREE = 0

const CURTYPE_PSEUDO = 3

const CURTYPE_SORTER = 1

const CURTYPE_VTAB = 2

const DBFLAG_SchemaChange = 1

const DBFLAG_VacuumInto = 8

const LOOKASIDE_SMALL = 128

const MEM_Blob = 16

const MEM_Ephem = 16384

const MEM_Int = 4

const MEM_Null = 1

const MEM_Real = 8

const MEM_Static = 8192

const MEM_Str = 2

const MEM_Undefined = 0

const OE_Abort = 2

const OP_Add = 107

const OP_AddImm = 87

const OP_Affinity = 97

const OP_AggFinal = 166

const OP_AggInverse = 162

const OP_AggStep = 163

const OP_AggStep1 = 164

const OP_AggValue = 165

const OP_And = 44

const OP_AutoCommit = 1

const OP_BeginSubrtn = 75

const OP_BitAnd = 103

const OP_BitNot = 115

const OP_BitOr = 104

const OP_Blob = 78

const OP_Cast = 89

const OP_Checkpoint = 3

const OP_Clear = 146

const OP_Close = 123

const OP_ClrSubtype = 181

const OP_CollSeq = 86

const OP_Column = 95

const OP_Compare = 91

const OP_Concat = 112

const OP_Copy = 81

const OP_Count = 99

const OP_CreateBtree = 148

const OP_CursorLock = 168

const OP_CursorUnlock = 169

const OP_DecrJumpZero = 62

const OP_DeferredSeek = 142

const OP_Delete = 131

const OP_Destroy = 145

const OP_Divide = 110

const OP_DropIndex = 153

const OP_DropTable = 152

const OP_DropTrigger = 155

const OP_ElseEq = 59

const OP_EndCoroutine = 69

const OP_Eq = 54

const OP_Expire = 167

const OP_Filter = 65

const OP_FilterAdd = 184

const OP_FinishSeek = 144

const OP_FkCheck = 84

const OP_FkCounter = 159

const OP_FkIfZero = 50

const OP_Found = 28

const OP_Function = 67

const OP_Ge = 58

const OP_GetSubtype = 182

const OP_Gosub = 10

const OP_Goto = 9

const OP_Gt = 55

const OP_Halt = 71

const OP_HaltIfNull = 70

const OP_IFindKey = 46

const OP_IdxDelete = 141

const OP_IdxGE = 45

const OP_IdxGT = 41

const OP_IdxInsert = 139

const OP_IdxLE = 40

const OP_IdxLT = 42

const OP_IdxRowid = 143

const OP_If = 16

const OP_IfEmpty = 36

const OP_IfNoHope = 25

const OP_IfNot = 17

const OP_IfNotZero = 61

const OP_IfNullRow = 20

const OP_IfPos = 60

const OP_IfSizeBetween = 32

const OP_IncrVacuum = 63

const OP_Init = 8

const OP_InitCoroutine = 11

const OP_Insert = 129

const OP_Int64 = 73

const OP_IntCopy = 83

const OP_Integer = 72

const OP_IntegrityCk = 156

const OP_IsNull = 51

const OP_IsTrue = 92

const OP_IsType = 18

const OP_JournalMode = 4

const OP_Jump = 14

const OP_Last = 31

const OP_Le = 56

const OP_LoadAnalysis = 151

const OP_Lt = 57

const OP_MakeRecord = 98

const OP_MaxPgcnt = 180

const OP_MemMax = 160

const OP_Move = 80

const OP_Multiply = 109

const OP_MustBeInt = 13

const OP_Ne = 53

const OP_NewRowid = 128

const OP_Next = 39

const OP_NoConflict = 26

const OP_Not = 19

const OP_NotExists = 30

const OP_NotFound = 27

const OP_NotNull = 52

const OP_Null = 76

const OP_NullRow = 137

const OP_Offset = 94

const OP_OffsetLimit = 161

const OP_Once = 15

const OP_OpenAutoindex = 117

const OP_OpenDup = 116

const OP_OpenEphemeral = 119

const OP_OpenPseudo = 122

const OP_OpenRead = 113

const OP_OpenWrite = 114

const OP_Or = 43

const OP_Pagecount = 179

const OP_Param = 158

const OP_ParseSchema = 150

const OP_Permutation = 90

const OP_Prev = 38

const OP_Program = 49

const OP_PureFunc = 66

const OP_ReadCookie = 100

const OP_Real = 154

const OP_RealAffinity = 88

const OP_Remainder = 111

const OP_ReopenIdx = 102

const OP_ResetCount = 132

const OP_ResetSorter = 147

const OP_ResultRow = 85

const OP_Return = 68

const OP_Rewind = 35

const OP_RowCell = 130

const OP_RowData = 135

const OP_RowSetAdd = 157

const OP_RowSetRead = 47

const OP_RowSetTest = 48

const OP_Rowid = 136

const OP_SCopy = 82

const OP_Savepoint = 0

const OP_SeekEnd = 138

const OP_SeekGE = 23

const OP_SeekGT = 24

const OP_SeekHit = 126

const OP_SeekLE = 22

const OP_SeekLT = 21

const OP_SeekRowid = 29

const OP_SeekScan = 125

const OP_Sequence = 127

const OP_SequenceTest = 121

const OP_SetCookie = 101

const OP_SetSubtype = 183

const OP_ShiftLeft = 105

const OP_ShiftRight = 106

const OP_SoftNull = 77

const OP_Sort = 34

const OP_SorterCompare = 133

const OP_SorterData = 134

const OP_SorterInsert = 140

const OP_SorterNext = 37

const OP_SorterOpen = 120

const OP_SorterSort = 33

const OP_SqlExec = 149

const OP_String = 74

const OP_String8 = 118

const OP_Subtract = 108

const OP_TableLock = 170

const OP_Trace = 185

const OP_Transaction = 2

const OP_TypeCheck = 96

const OP_VBegin = 171

const OP_VCheck = 175

const OP_VColumn = 177

const OP_VCreate = 172

const OP_VDestroy = 173

const OP_VFilter = 6

const OP_VInitIn = 176

const OP_VNext = 64

const OP_VOpen = 174

const OP_VRename = 178

const OP_VUpdate = 7

const OP_Vacuum = 5

const OP_Variable = 79

const OP_Yield = 12

const OP_ZeroOrNull = 93

const P4_NOTUSED = 0

const PAGER_GET_NOCONTENT = 1

const PAGER_GET_READONLY = 2

const PAGER_JOURNALMODE_OFF = 2

const PAGER_SYNCHRONOUS_OFF = 1

const PTRMAP_BTREE = 5

const PTRMAP_OVERFLOW1 = 3

const PTRMAP_OVERFLOW2 = 4

const PTRMAP_ROOTPAGE = 1

const READ_LOCK = 1

const SAVEPOINT_BEGIN = 0

const SCHEMA_ROOT = 1

const SQLITE_ABORT = 4

const SQLITE_AFF_NUMERIC = 67

const SQLITE_BUSY = 5

const SQLITE_CORRUPT = 11

const SQLITE_DELETE = 9

const SQLITE_DONE = 101

const SQLITE_ERROR = 1

const SQLITE_FULL = 13

const SQLITE_INSERT = 18

const SQLITE_INTERRUPT = 9

const SQLITE_IOERR = 10

const SQLITE_LOCKED = 6

const SQLITE_LegacyAlter = 67108864

const SQLITE_MAX_LENGTH = 1000000000

const SQLITE_MISMATCH = 20

const SQLITE_MISUSE = 21

const SQLITE_NOMEM = 7

const SQLITE_OK = 0

const SQLITE_PREPARE_SAVESQL = 128

const SQLITE_PRINTF_INTERNAL = 1

const SQLITE_READONLY = 8

const SQLITE_RESULT_SUBTYPE = 16777216

const SQLITE_ROW = 100

const SQLITE_SCHEMA = 17

const SQLITE_TOOBIG = 18

const SQLITE_TRACE_ROW = 4

const SQLITE_TRACE_STMT = 1

const SQLITE_TXN_NONE = 0

const SQLITE_UPDATE = 23

const SQLITE_UTF8 = 1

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

type TCellArray = struct {
	FnCell  int32
	FpRef   uintptr
	FapCell uintptr
	FszCell uintptr
	FapEnd  [6]uintptr
	FixNx   [6]int32
}

type TCollSeq = struct {
	FzName uintptr
	Fenc   Tu8
	FpUser uintptr
	FxCmp  uintptr
	FxDel  uintptr
}

type TDb = struct {
	FzDbSName     uintptr
	FpBt          uintptr
	Fsafety_level Tu8
	FbSyncSet     Tu8
	FpSchema      uintptr
}

type TFuncDef = struct {
	FnArg      Ti16
	FfuncFlags Tu32
	FpUserData uintptr
	FpNext     uintptr
	FxSFunc    uintptr
	FxFinalize uintptr
	FxValue    uintptr
	FxInverse  uintptr
	FzName     uintptr
	Fu         struct {
		FpDestructor [0]uintptr
		FpHash       uintptr
	}
}

type THash = struct {
	Fhtsize uint32
	Fcount  uint32
	Ffirst  uintptr
	Fht     uintptr
}

type TInitData = struct {
	Fdb         uintptr
	FpzErrMsg   uintptr
	FiDb        int32
	Frc         int32
	FmInitFlags Tu32
	FnInitRow   Tu32
	FmxPage     TPgno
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

const TRANS_WRITE = 2

type TRecordCompare = uintptr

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

type TSubProgram = struct {
	FaOp   uintptr
	FnOp   int32
	FnMem  int32
	FnCsr  int32
	FaOnce uintptr
	Ftoken uintptr
	FpNext uintptr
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

type TValueList = struct {
	FpCsr uintptr
	FpOut uintptr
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

type Tbft = uint32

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

type Tsqlite3_uint64 = uint64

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

type TyDbMask = uint32

type TynVar = int16

func Xsqlite3_column_name(tls *libc.TLS, pStmt uintptr, N int32) (r uintptr) {
	return _columnName(tls, pStmt, N, 0, COLNAME_NAME)
}

func Xsqlite3_malloc64(tls *libc.TLS, n Tsqlite3_uint64) (r uintptr) {
	if Xsqlite3_initialize(tls) != 0 {
		return uintptr(0)
	}
	return _sqlite3Malloc(tls, n)
}

func Xsqlite3_value_text(tls *libc.TLS, pVal uintptr) (r uintptr) {
	return _sqlite3ValueText(tls, pVal, uint8(SQLITE_UTF8))
}

func __ccgo_fp(f interface{}) uintptr {
	type iface [2]uintptr
	return (*iface)(unsafe.Pointer(&f))[1]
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

func _btreeGetUnusedPage(tls *libc.TLS, pBt uintptr, pgno TPgno, ppPage unsafe.Pointer, flags int32) (r int32) {
	var rc int32
	rc = _btreeGetPage(tls, pBt, pgno, ppPage, flags)
	if rc == SQLITE_OK {
		if _sqlite3PagerPageRefcount(tls, (*TMemPage)(unsafe.Pointer(*(*uintptr)(ppPage))).FpDbPage) > 1 {
			_releasePage(tls, *(*uintptr)(ppPage))
			*(*uintptr)(ppPage) = uintptr(0)
			return _sqlite3CorruptError(tls, int32(75640))
		}
		(*TMemPage)(unsafe.Pointer(*(*uintptr)(ppPage))).FisInit = uint8(0)
	} else {
		*(*uintptr)(ppPage) = uintptr(0)
	}
	return rc
}

func _btreeHeapPull(tls *libc.TLS, aHeap uintptr, pOut unsafe.Pointer) (r int32) {
	var i, j, x, v1 Tu32
	v1 = *(*Tu32)(unsafe.Pointer(aHeap))
	x = v1
	if v1 == 0 {
		return 0
	}
	*(*Tu32)(pOut) = *(*Tu32)(unsafe.Pointer(aHeap + 1*4))
	*(*Tu32)(unsafe.Pointer(aHeap + 1*4)) = *(*Tu32)(unsafe.Pointer(aHeap + uintptr(x)*4))
	*(*Tu32)(unsafe.Pointer(aHeap + uintptr(x)*4)) = uint32(0xffffffff)
	*(*Tu32)(unsafe.Pointer(aHeap)) = *(*Tu32)(unsafe.Pointer(aHeap)) - 1
	i = uint32(1)
	for {
		v1 = i * uint32(2)
		j = v1
		if !(v1 <= *(*Tu32)(unsafe.Pointer(aHeap))) {
			break
		}
		if *(*Tu32)(unsafe.Pointer(aHeap + uintptr(j)*4)) > *(*Tu32)(unsafe.Pointer(aHeap + uintptr(j+1)*4)) {
			j = j + 1
		}
		if *(*Tu32)(unsafe.Pointer(aHeap + uintptr(i)*4)) < *(*Tu32)(unsafe.Pointer(aHeap + uintptr(j)*4)) {
			break
		}
		x = *(*Tu32)(unsafe.Pointer(aHeap + uintptr(i)*4))
		*(*Tu32)(unsafe.Pointer(aHeap + uintptr(i)*4)) = *(*Tu32)(unsafe.Pointer(aHeap + uintptr(j)*4))
		*(*Tu32)(unsafe.Pointer(aHeap + uintptr(j)*4)) = x
		i = j
	}
	return int32(1)
}

func _btreeLast(tls *libc.TLS, pCur uintptr, pRes unsafe.Pointer) (r int32) {
	var rc int32
	var v1 uintptr
	rc = _moveToRoot(tls, pCur)
	if rc == SQLITE_OK {
		*(*int32)(pRes) = 0
		rc = _moveToRightmost(tls, pCur)
		if rc == SQLITE_OK {
			v1 = pCur + 1
			*(*Tu8)(unsafe.Pointer(v1)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v1))) | int32(8))
		} else {
			v1 = pCur + 1
			*(*Tu8)(unsafe.Pointer(v1)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v1))) & int32(-9))
		}
	} else {
		if rc == 16 {
			*(*int32)(pRes) = int32(1)
			rc = SQLITE_OK
		}
	}
	return rc
}

func _btreePagecount(tls *libc.TLS, pBt uintptr) (r TPgno) {
	return (*TBtShared)(unsafe.Pointer(pBt)).FnPage
}

func _freePage(tls *libc.TLS, pPage uintptr, pRC unsafe.Pointer) {
	if *(*int32)(pRC) == SQLITE_OK {
		*(*int32)(pRC) = _freePage2(tls, (*TMemPage)(unsafe.Pointer(pPage)).FpBt, pPage, (*TMemPage)(unsafe.Pointer(pPage)).Fpgno)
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

func _sqlite3AbsInt32(tls *libc.TLS, x int32) (r int32) {
	if x >= 0 {
		return x
	}
	if x == int32(-2147483648) {
		return int32(0x7fffffff)
	}
	return -x
}

func _sqlite3AddInt64(tls *libc.TLS, pA unsafe.Pointer, iB Ti64) (r int32) {
	var iA Ti64
	iA = *(*Ti64)(pA)
	if iB >= 0 {
		if iA > 0 && int64(9223372036854775807)-iA < iB {
			return int32(1)
		}
	} else {
		if iA < 0 && -(iA+int64(9223372036854775807)) > iB+1 {
			return int32(1)
		}
	}
	*(*Ti64)(pA) += iB
	return 0
}

func _sqlite3BtreeCreateTable(tls *libc.TLS, p uintptr, piTable unsafe.Pointer, flags int32) (r int32) {
	var rc int32
	_sqlite3BtreeEnter(tls, p)
	rc = _btreeCreateTable(tls, p, piTable, flags)
	_sqlite3BtreeLeave(tls, p)
	return rc
}

func _sqlite3BtreeCursorHintFlags(tls *libc.TLS, pCur uintptr, x uint32) {
	(*TBtCursor)(unsafe.Pointer(pCur)).Fhints = uint8(x)
}

func _sqlite3BtreeFakeValidCursor(tls *libc.TLS) (r uintptr) {
	return uintptr(unsafe.Pointer(&_fakeCursor))
}

func _sqlite3BtreeFirst(tls *libc.TLS, pCur uintptr, pRes unsafe.Pointer) (r int32) {
	var rc int32
	rc = _moveToRoot(tls, pCur)
	if rc == SQLITE_OK {
		*(*int32)(pRes) = 0
		rc = _moveToLeftmost(tls, pCur)
	} else {
		if rc == 16 {
			*(*int32)(pRes) = int32(1)
			rc = SQLITE_OK
		}
	}
	return rc
}

func _sqlite3BtreeIntegerKey(tls *libc.TLS, pCur uintptr) (r Ti64) {
	_getCellInfo(tls, pCur)
	return (*TBtCursor)(unsafe.Pointer(pCur)).Finfo.FnKey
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

func _sqlite3DbFree__ccgo_gp(tls *libc.TLS, db unsafe.Pointer, p uintptr) {
	if p != 0 {
		_sqlite3DbFreeNN(tls, db, p)
	}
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

func _sqlite3MulInt64(tls *libc.TLS, pA unsafe.Pointer, iB Ti64) (r int32) {
	var iA Ti64
	iA = *(*Ti64)(pA)
	if iB > 0 {
		if iA > int64(9223372036854775807)/iB {
			return int32(1)
		}
		if iA < int64(-9223372036854775808)/iB {
			return int32(1)
		}
	} else {
		if iB < 0 {
			if iA > 0 {
				if iB < int64(-9223372036854775808)/iA {
					return int32(1)
				}
			} else {
				if iA < 0 {
					if iB == int64(-9223372036854775808) {
						return int32(1)
					}
					if iA == int64(-9223372036854775808) {
						return int32(1)
					}
					if -iA > int64(9223372036854775807)/-iB {
						return int32(1)
					}
				}
			}
		}
	}
	*(*Ti64)(pA) = iA * iB
	return 0
}

func _sqlite3PagerDataVersion(tls *libc.TLS, pPager uintptr) (r Tu32) {
	return (*TPager)(unsafe.Pointer(pPager)).FiDataVersion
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

func _sqlite3PagerPageRefcount(tls *libc.TLS, pPage uintptr) (r int32) {
	return int32(_sqlite3PcachePageRefcount(tls, pPage))
}

func _sqlite3PagerRekey(tls *libc.TLS, pPg uintptr, iNew TPgno, flags Tu16) {
	(*TDbPage)(unsafe.Pointer(pPg)).Fflags = flags
	_sqlite3PcacheMove(tls, pPg, iNew)
}

func _sqlite3PagerTempSpace(tls *libc.TLS, pPager uintptr) (r uintptr) {
	return (*TPager)(unsafe.Pointer(pPager)).FpTmpSpace
}

func _sqlite3PagerUnref(tls *libc.TLS, pPg uintptr) {
	if pPg != 0 {
		_sqlite3PagerUnrefNotNull(tls, pPg)
	}
}

func _sqlite3PcachePageRefcount(tls *libc.TLS, p uintptr) (r Ti64) {
	return (*TPgHdr)(unsafe.Pointer(p)).FnRef
}

func _sqlite3SubInt64(tls *libc.TLS, pA unsafe.Pointer, iB Ti64) (r int32) {
	if iB == int64(-9223372036854775808) {
		if *(*Ti64)(pA) >= 0 {
			return int32(1)
		}
		*(*Ti64)(pA) -= iB
		return 0
	} else {
		return _sqlite3AddInt64(tls, pA, -iB)
	}
	return r
}

func _sqlite3VdbeFreeCursor(tls *libc.TLS, p uintptr, pCx uintptr) {
	if pCx != 0 {
		_sqlite3VdbeFreeCursorNN(tls, p, pCx)
	}
}

func _sqlite3VdbeLeave(tls *libc.TLS, p uintptr) {
	if (*TVdbe)(unsafe.Pointer(p)).FlockMask == 0 {
		return
	}
	_vdbeLeave(tls, p)
}

func _sqlite3VdbeMemReleaseMalloc(tls *libc.TLS, p uintptr) {
	if (*TMem)(unsafe.Pointer(p)).FszMalloc != 0 {
		_vdbeMemClear(tls, p)
	}
}

func _sqlite3VdbeOneByteSerialTypeLen(tls *libc.TLS, serial_type Tu8) (r Tu8) {
	return _sqlite3SmallTypeSizes[serial_type]
}

func _sqlite3VdbeRecordCompare(tls *libc.TLS, nKey1 int32, pKey1 uintptr, pPKey2 uintptr) (r int32) {
	return _sqlite3VdbeRecordCompareWithSkip(tls, nKey1, pKey1, unsafe.Pointer(pPKey2), 0)
}

func _sqlite3VdbeSerialTypeLen(tls *libc.TLS, serial_type Tu32) (r Tu32) {
	if serial_type >= 128 {
		return (serial_type - 12) / 2
	} else {
		return uint32(_sqlite3SmallTypeSizes[serial_type])
	}
	return r
}

func _sqlite3VtabLock(tls *libc.TLS, pVTab uintptr) {
	(*TVTable)(unsafe.Pointer(pVTab)).FnRef = (*TVTable)(unsafe.Pointer(pVTab)).FnRef + 1
}

func _sqlite3_prepare_v2__ccgo_gp(tls *libc.TLS, db uintptr, zSql uintptr, nBytes int32, ppStmt unsafe.Pointer, pzTail unsafe.Pointer) (r int32) {
	var rc int32
	rc = _sqlite3LockAndPrepare(tls, db, zSql, nBytes, uint32(SQLITE_PREPARE_SAVESQL), uintptr(0), ppStmt, pzTail)
	return rc
}

func _vdbeMemTypeName(tls *libc.TLS, pMem uintptr) (r uintptr) {
	return _azTypes[Xsqlite3_value_type(tls, pMem)-1]
}

func _accessPayload(tls *libc.TLS, pCur uintptr, offset Tu32, amt Tu32, pBuf uintptr, eOp int32) (r int32) {
	var a, a1, iIdx, rc, v2 int32
	var aNew, aPayload, aWrite, fd, pBt, pBufStart, pPage, v1 uintptr
	var nOvfl Ti64
	var nextPage TPgno
	var ovflSize Tu32
	var _ [4]Tu8
	var _ uintptr
	rc = SQLITE_OK
	iIdx = 0
	pPage = (*TBtCursor)(unsafe.Pointer(pCur)).FpPage
	pBt = (*TBtCursor)(unsafe.Pointer(pCur)).FpBt
	pBufStart = pBuf
	if int32((*TBtCursor)(unsafe.Pointer(pCur)).Fix) >= int32((*TMemPage)(unsafe.Pointer(pPage)).FnCell) {
		return _sqlite3CorruptError(tls, int32(78321))
	}
	_getCellInfo(tls, pCur)
	aPayload = (*TBtCursor)(unsafe.Pointer(pCur)).Finfo.FpPayload
	if uint64(int64(aPayload)-int64((*TMemPage)(unsafe.Pointer(pPage)).FaData)) > uint64((*TBtShared)(unsafe.Pointer(pBt)).FusableSize-uint32((*TBtCursor)(unsafe.Pointer(pCur)).Finfo.FnLocal)) {
		return _sqlite3CorruptError(tls, int32(78336))
	}
	if offset < uint32((*TBtCursor)(unsafe.Pointer(pCur)).Finfo.FnLocal) {
		a = int32(amt)
		if uint32(a)+offset > uint32((*TBtCursor)(unsafe.Pointer(pCur)).Finfo.FnLocal) {
			a = int32(uint32((*TBtCursor)(unsafe.Pointer(pCur)).Finfo.FnLocal) - offset)
		}
		rc = _copyPayload(tls, aPayload+uintptr(offset), pBuf, a, eOp, (*TMemPage)(unsafe.Pointer(pPage)).FpDbPage)
		offset = uint32(0)
		pBuf = pBuf + uintptr(a)
		amt = amt - uint32(a)
	} else {
		offset = offset - uint32((*TBtCursor)(unsafe.Pointer(pCur)).Finfo.FnLocal)
	}
	if rc == SQLITE_OK && amt > 0 {
		bp := tls.Alloc(16)
		defer tls.Free(16)
		ovflSize = (*TBtShared)(unsafe.Pointer(pBt)).FusableSize - 4
		nextPage = _sqlite3Get4byte(tls, unsafe.Pointer(aPayload+uintptr((*TBtCursor)(unsafe.Pointer(pCur)).Finfo.FnLocal)))
		if int32((*TBtCursor)(unsafe.Pointer(pCur)).FcurFlags)&4 == 0 {
			nOvfl = int64((*TBtCursor)(unsafe.Pointer(pCur)).Finfo.FnPayload)
			nOvfl = (nOvfl - int64((*TBtCursor)(unsafe.Pointer(pCur)).Finfo.FnLocal) + int64(ovflSize) - 1) / int64(ovflSize)
			if (*TBtCursor)(unsafe.Pointer(pCur)).FaOverflow == 0 || nOvfl*int64(4) > int64(_sqlite3MallocSize(tls, (*TBtCursor)(unsafe.Pointer(pCur)).FaOverflow)) {
				if _sqlite3FaultSim(tls, int32(413)) != 0 {
					aNew = uintptr(0)
				} else {
					aNew = _sqlite3Realloc(tls, (*TBtCursor)(unsafe.Pointer(pCur)).FaOverflow, uint64(nOvfl*2)*4)
				}
				if aNew == 0 {
					return int32(SQLITE_NOMEM)
				} else {
					(*TBtCursor)(unsafe.Pointer(pCur)).FaOverflow = aNew
				}
			}
			libc.X__builtin___memset_chk(tls, (*TBtCursor)(unsafe.Pointer(pCur)).FaOverflow, 0, uint64(uint64(nOvfl)*4), ^t__predefined_size_t(0))
			v1 = pCur + 1
			*(*Tu8)(unsafe.Pointer(v1)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v1))) | int32(4))
		} else {
			if *(*TPgno)(unsafe.Pointer((*TBtCursor)(unsafe.Pointer(pCur)).FaOverflow + uintptr(offset/ovflSize)*4)) != 0 {
				iIdx = int32(offset / ovflSize)
				nextPage = *(*TPgno)(unsafe.Pointer((*TBtCursor)(unsafe.Pointer(pCur)).FaOverflow + uintptr(iIdx)*4))
				offset = offset % ovflSize
			}
		}
		for nextPage != 0 {
			if nextPage > (*TBtShared)(unsafe.Pointer(pBt)).FnPage {
				return _sqlite3CorruptError(tls, int32(78409))
			}
			*(*TPgno)(unsafe.Pointer((*TBtCursor)(unsafe.Pointer(pCur)).FaOverflow + uintptr(iIdx)*4)) = nextPage
			if offset >= ovflSize {
				if *(*TPgno)(unsafe.Pointer((*TBtCursor)(unsafe.Pointer(pCur)).FaOverflow + uintptr(iIdx+1)*4)) != 0 {
					nextPage = *(*TPgno)(unsafe.Pointer((*TBtCursor)(unsafe.Pointer(pCur)).FaOverflow + uintptr(iIdx+1)*4))
				} else {
					rc = _getOverflowPage(tls, pBt, nextPage, nil, unsafe.Pointer(&nextPage))
				}
				offset = offset - ovflSize
			} else {
				a1 = int32(amt)
				if uint32(a1)+offset > ovflSize {
					a1 = int32(ovflSize - offset)
				}
				if eOp == 0 && offset == 0 && _sqlite3PagerDirectReadOk(tls, (*TBtShared)(unsafe.Pointer(pBt)).FpPager, nextPage) != 0 && pBuf+uintptr(18446744073709551612) >= pBufStart {
					fd = _sqlite3PagerFile(tls, (*TBtShared)(unsafe.Pointer(pBt)).FpPager)
					aWrite = pBuf + uintptr(18446744073709551612)
					libc.X__builtin___memcpy_chk(tls, bp, aWrite, uint64(4), ^t__predefined_size_t(0))
					rc = _sqlite3OsRead(tls, fd, aWrite, a1+4, int64((*TBtShared)(unsafe.Pointer(pBt)).FpageSize)*int64(nextPage-uint32(1)))
					nextPage = _sqlite3Get4byte(tls, unsafe.Pointer(aWrite))
					libc.X__builtin___memcpy_chk(tls, aWrite, bp, uint64(4), ^t__predefined_size_t(0))
				} else {
					if eOp == 0 {
						v2 = int32(PAGER_GET_READONLY)
					} else {
						v2 = 0
					}
					rc = _sqlite3PagerGet(tls, (*TBtShared)(unsafe.Pointer(pBt)).FpPager, nextPage, bp+8, v2)
					if rc == SQLITE_OK {
						if eOp != 0 && (_sqlite3PagerPageRefcount(tls, *(*uintptr)(unsafe.Pointer(bp + 8))) != 1 || (*TMemPage)(unsafe.Pointer(_sqlite3PagerGetExtra(tls, *(*uintptr)(unsafe.Pointer(bp + 8))))).FisInit != 0) && _sqlite3FaultSim(tls, int32(411)) == SQLITE_OK {
							_sqlite3PagerUnref(tls, *(*uintptr)(unsafe.Pointer(bp + 8)))
							return _sqlite3CorruptError(tls, int32(78481))
						}
						aPayload = _sqlite3PagerGetData(tls, *(*uintptr)(unsafe.Pointer(bp + 8)))
						nextPage = _sqlite3Get4byte(tls, unsafe.Pointer(aPayload))
						rc = _copyPayload(tls, aPayload+uintptr(offset+4), pBuf, a1, eOp, *(*uintptr)(unsafe.Pointer(bp + 8)))
						_sqlite3PagerUnref(tls, *(*uintptr)(unsafe.Pointer(bp + 8)))
						offset = uint32(0)
					}
				}
				amt = amt - uint32(a1)
				if amt == 0 {
					return rc
				}
				pBuf = pBuf + uintptr(a1)
			}
			if rc != 0 {
				break
			}
			iIdx = iIdx + 1
		}
	}
	if rc == SQLITE_OK && amt > 0 {
		return _sqlite3CorruptError(tls, int32(78501))
	}
	return rc
}

func _allocateBtreePage(tls *libc.TLS, pBt uintptr, ppPage unsafe.Pointer, pPgno unsafe.Pointer, nearby TPgno, eMode Tu8) (r int32) {
	var aData, pNewTrunk, pPage1, pPg, pPrevTrunk, pTrunk uintptr
	var bNoContent, d2, dist, noContent, rc, v5 int32
	var closest, i, k, n, nSearch, v1 Tu32
	var eType, searchList Tu8
	var iNewTrunk, iPage, iTrunk, mxPage TPgno
	var v2 bool
	pTrunk = uintptr(0)
	pPrevTrunk = uintptr(0)
	pPage1 = (*TBtShared)(unsafe.Pointer(pBt)).FpPage1
	mxPage = _btreePagecount(tls, pBt)
	n = _sqlite3Get4byte(tls, unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage1)).FaData+36))
	if n >= mxPage {
		return _sqlite3CorruptError(tls, int32(79716))
	}
	if n > 0 {
		searchList = uint8(0)
		nSearch = uint32(0)
		if int32(eMode) == 1 {
			if nearby <= mxPage {
				rc = _ptrmapGet(tls, pBt, nearby, unsafe.Pointer(&eType), nil)
				if rc != 0 {
					return rc
				}
				if int32(eType) == 2 {
					searchList = uint8(1)
				}
			}
		} else {
			if int32(eMode) == 2 {
				searchList = uint8(1)
			}
		}
		rc = _sqlite3PagerWrite(tls, (*TMemPage)(unsafe.Pointer(pPage1)).FpDbPage)
		if rc != 0 {
			return rc
		}
		_sqlite3Put4byte(tls, unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage1)).FaData+36), n-1)
		for cond := true; cond; cond = searchList != 0 {
			pPrevTrunk = pTrunk
			if pPrevTrunk != 0 {
				iTrunk = _sqlite3Get4byte(tls, unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPrevTrunk)).FaData))
			} else {
				iTrunk = _sqlite3Get4byte(tls, unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage1)).FaData+32))
			}
			if v2 = iTrunk > mxPage; !v2 {
				v1 = nSearch
				nSearch = nSearch + 1
			}
			if v2 || v1 > n {
				rc = _sqlite3CorruptError(tls, int32(79772))
			} else {
				rc = _btreeGetUnusedPage(tls, pBt, iTrunk, unsafe.Pointer(&pTrunk), 0)
			}
			if rc != 0 {
				pTrunk = uintptr(0)
				goto end_allocate_page
			}
			k = _sqlite3Get4byte(tls, unsafe.Pointer((*TMemPage)(unsafe.Pointer(pTrunk)).FaData+4))
			if k == 0 && !(searchList != 0) {
				rc = _sqlite3PagerWrite(tls, (*TMemPage)(unsafe.Pointer(pTrunk)).FpDbPage)
				if rc != 0 {
					goto end_allocate_page
				}
				*(*TPgno)(pPgno) = iTrunk
				libc.X__builtin___memcpy_chk(tls, (*TMemPage)(unsafe.Pointer(pPage1)).FaData+32, (*TMemPage)(unsafe.Pointer(pTrunk)).FaData, uint64(4), ^t__predefined_size_t(0))
				*(*uintptr)(ppPage) = pTrunk
				pTrunk = uintptr(0)
			} else {
				if k > (*TBtShared)(unsafe.Pointer(pBt)).FusableSize/uint32(4)-uint32(2) {
					rc = _sqlite3CorruptError(tls, int32(79801))
					goto end_allocate_page
				} else {
					if searchList != 0 && (nearby == iTrunk || iTrunk < nearby && int32(eMode) == 2) {
						*(*TPgno)(pPgno) = iTrunk
						*(*uintptr)(ppPage) = pTrunk
						searchList = uint8(0)
						rc = _sqlite3PagerWrite(tls, (*TMemPage)(unsafe.Pointer(pTrunk)).FpDbPage)
						if rc != 0 {
							goto end_allocate_page
						}
						if k == 0 {
							if !(pPrevTrunk != 0) {
								libc.X__builtin___memcpy_chk(tls, (*TMemPage)(unsafe.Pointer(pPage1)).FaData+32, (*TMemPage)(unsafe.Pointer(pTrunk)).FaData, uint64(4), ^t__predefined_size_t(0))
							} else {
								rc = _sqlite3PagerWrite(tls, (*TMemPage)(unsafe.Pointer(pPrevTrunk)).FpDbPage)
								if rc != SQLITE_OK {
									goto end_allocate_page
								}
								libc.X__builtin___memcpy_chk(tls, (*TMemPage)(unsafe.Pointer(pPrevTrunk)).FaData, (*TMemPage)(unsafe.Pointer(pTrunk)).FaData, uint64(4), ^t__predefined_size_t(0))
							}
						} else {
							iNewTrunk = _sqlite3Get4byte(tls, unsafe.Pointer((*TMemPage)(unsafe.Pointer(pTrunk)).FaData+8))
							if iNewTrunk > mxPage {
								rc = _sqlite3CorruptError(tls, int32(79835))
								goto end_allocate_page
							}
							rc = _btreeGetUnusedPage(tls, pBt, iNewTrunk, unsafe.Pointer(&pNewTrunk), 0)
							if rc != SQLITE_OK {
								goto end_allocate_page
							}
							rc = _sqlite3PagerWrite(tls, (*TMemPage)(unsafe.Pointer(pNewTrunk)).FpDbPage)
							if rc != SQLITE_OK {
								_releasePage(tls, pNewTrunk)
								goto end_allocate_page
							}
							libc.X__builtin___memcpy_chk(tls, (*TMemPage)(unsafe.Pointer(pNewTrunk)).FaData, (*TMemPage)(unsafe.Pointer(pTrunk)).FaData, uint64(4), ^t__predefined_size_t(0))
							_sqlite3Put4byte(tls, unsafe.Pointer((*TMemPage)(unsafe.Pointer(pNewTrunk)).FaData+4), k-1)
							libc.X__builtin___memcpy_chk(tls, (*TMemPage)(unsafe.Pointer(pNewTrunk)).FaData+8, (*TMemPage)(unsafe.Pointer(pTrunk)).FaData+12, uint64((k-1)*4), ^t__predefined_size_t(0))
							_releasePage(tls, pNewTrunk)
							if !(pPrevTrunk != 0) {
								_sqlite3Put4byte(tls, unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage1)).FaData+32), iNewTrunk)
							} else {
								rc = _sqlite3PagerWrite(tls, (*TMemPage)(unsafe.Pointer(pPrevTrunk)).FpDbPage)
								if rc != 0 {
									goto end_allocate_page
								}
								_sqlite3Put4byte(tls, unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPrevTrunk)).FaData), iNewTrunk)
							}
						}
						pTrunk = uintptr(0)
					} else {
						if k > 0 {
							aData = (*TMemPage)(unsafe.Pointer(pTrunk)).FaData
							if nearby > 0 {
								closest = uint32(0)
								if int32(eMode) == 2 {
									i = uint32(0)
									for {
										if !(i < k) {
											break
										}
										iPage = _sqlite3Get4byte(tls, unsafe.Pointer(aData+uintptr(uint32(8)+i*4)))
										if iPage <= nearby {
											closest = i
											break
										}
										goto _3
									_3:
										;
										i = i + 1
									}
								} else {
									dist = _sqlite3AbsInt32(tls, int32(_sqlite3Get4byte(tls, unsafe.Pointer(aData+8))-nearby))
									i = uint32(1)
									for {
										if !(i < k) {
											break
										}
										d2 = _sqlite3AbsInt32(tls, int32(_sqlite3Get4byte(tls, unsafe.Pointer(aData+uintptr(uint32(8)+i*4)))-nearby))
										if d2 < dist {
											closest = i
											dist = d2
										}
										goto _4
									_4:
										;
										i = i + 1
									}
								}
							} else {
								closest = uint32(0)
							}
							iPage = _sqlite3Get4byte(tls, unsafe.Pointer(aData+uintptr(uint32(8)+closest*4)))
							if iPage > mxPage || iPage < 2 {
								rc = _sqlite3CorruptError(tls, int32(79900))
								goto end_allocate_page
							}
							if !(searchList != 0) || (iPage == nearby || iPage < nearby && int32(eMode) == 2) {
								*(*TPgno)(pPgno) = iPage
								rc = _sqlite3PagerWrite(tls, (*TMemPage)(unsafe.Pointer(pTrunk)).FpDbPage)
								if rc != 0 {
									goto end_allocate_page
								}
								if closest < k-1 {
									libc.X__builtin___memcpy_chk(tls, aData+uintptr(uint32(8)+closest*4), aData+uintptr(uint32(4)+k*4), uint64(4), ^t__predefined_size_t(0))
								}
								_sqlite3Put4byte(tls, unsafe.Pointer(aData+4), k-1)
								if !(_btreeGetHasContent(tls, pBt, *(*TPgno)(pPgno)) != 0) {
									v5 = int32(PAGER_GET_NOCONTENT)
								} else {
									v5 = 0
								}
								noContent = v5
								rc = _btreeGetUnusedPage(tls, pBt, *(*TPgno)(pPgno), ppPage, noContent)
								if rc == SQLITE_OK {
									rc = _sqlite3PagerWrite(tls, (*TMemPage)(unsafe.Pointer(*(*uintptr)(ppPage))).FpDbPage)
									if rc != SQLITE_OK {
										_releasePage(tls, *(*uintptr)(ppPage))
										*(*uintptr)(ppPage) = uintptr(0)
									}
								}
								searchList = uint8(0)
							}
						}
					}
				}
			}
			_releasePage(tls, pPrevTrunk)
			pPrevTrunk = uintptr(0)
		}
	} else {
		if 0 == int32((*TBtShared)(unsafe.Pointer(pBt)).FbDoTruncate) {
			v5 = int32(PAGER_GET_NOCONTENT)
		} else {
			v5 = 0
		}
		bNoContent = v5
		rc = _sqlite3PagerWrite(tls, (*TMemPage)(unsafe.Pointer((*TBtShared)(unsafe.Pointer(pBt)).FpPage1)).FpDbPage)
		if rc != 0 {
			return rc
		}
		(*TBtShared)(unsafe.Pointer(pBt)).FnPage = (*TBtShared)(unsafe.Pointer(pBt)).FnPage + 1
		if (*TBtShared)(unsafe.Pointer(pBt)).FnPage == uint32(_sqlite3PendingByte)/(*TBtShared)(unsafe.Pointer(pBt)).FpageSize+uint32(1) {
			(*TBtShared)(unsafe.Pointer(pBt)).FnPage = (*TBtShared)(unsafe.Pointer(pBt)).FnPage + 1
		}
		if (*TBtShared)(unsafe.Pointer(pBt)).FautoVacuum != 0 && _ptrmapPageno(tls, pBt, (*TBtShared)(unsafe.Pointer(pBt)).FnPage) == (*TBtShared)(unsafe.Pointer(pBt)).FnPage {
			pPg = uintptr(0)
			rc = _btreeGetUnusedPage(tls, pBt, (*TBtShared)(unsafe.Pointer(pBt)).FnPage, unsafe.Pointer(&pPg), bNoContent)
			if rc == SQLITE_OK {
				rc = _sqlite3PagerWrite(tls, (*TMemPage)(unsafe.Pointer(pPg)).FpDbPage)
				_releasePage(tls, pPg)
			}
			if rc != 0 {
				return rc
			}
			(*TBtShared)(unsafe.Pointer(pBt)).FnPage = (*TBtShared)(unsafe.Pointer(pBt)).FnPage + 1
			if (*TBtShared)(unsafe.Pointer(pBt)).FnPage == uint32(_sqlite3PendingByte)/(*TBtShared)(unsafe.Pointer(pBt)).FpageSize+uint32(1) {
				(*TBtShared)(unsafe.Pointer(pBt)).FnPage = (*TBtShared)(unsafe.Pointer(pBt)).FnPage + 1
			}
		}
		_sqlite3Put4byte(tls, unsafe.Pointer(uintptr(28)+(*TMemPage)(unsafe.Pointer((*TBtShared)(unsafe.Pointer(pBt)).FpPage1)).FaData), (*TBtShared)(unsafe.Pointer(pBt)).FnPage)
		*(*TPgno)(pPgno) = (*TBtShared)(unsafe.Pointer(pBt)).FnPage
		rc = _btreeGetUnusedPage(tls, pBt, *(*TPgno)(pPgno), ppPage, bNoContent)
		if rc != 0 {
			return rc
		}
		rc = _sqlite3PagerWrite(tls, (*TMemPage)(unsafe.Pointer(*(*uintptr)(ppPage))).FpDbPage)
		if rc != SQLITE_OK {
			_releasePage(tls, *(*uintptr)(ppPage))
			*(*uintptr)(ppPage) = uintptr(0)
		}
	}
	goto end_allocate_page
end_allocate_page:
	;
	_releasePage(tls, pTrunk)
	_releasePage(tls, pPrevTrunk)
	return rc
}

func _balance_deeper(tls *libc.TLS, pRoot uintptr, ppChild uintptr) (r int32) {
	var pBt, pChild uintptr
	var pgnoChild TPgno
	var rc int32
	pChild = uintptr(0)
	pgnoChild = uint32(0)
	pBt = (*TMemPage)(unsafe.Pointer(pRoot)).FpBt
	rc = _sqlite3PagerWrite(tls, (*TMemPage)(unsafe.Pointer(pRoot)).FpDbPage)
	if rc == SQLITE_OK {
		rc = _allocateBtreePage(tls, pBt, unsafe.Pointer(&pChild), unsafe.Pointer(&pgnoChild), (*TMemPage)(unsafe.Pointer(pRoot)).Fpgno, uint8(0))
		_copyNodeContent(tls, pRoot, pChild, unsafe.Pointer(&rc))
		if (*TBtShared)(unsafe.Pointer(pBt)).FautoVacuum != 0 {
			_ptrmapPut(tls, pBt, pgnoChild, uint8(PTRMAP_BTREE), (*TMemPage)(unsafe.Pointer(pRoot)).Fpgno, unsafe.Pointer(&rc))
		}
	}
	if rc != 0 {
		*(*uintptr)(unsafe.Pointer(ppChild)) = uintptr(0)
		_releasePage(tls, pChild)
		return rc
	}
	libc.X__builtin___memcpy_chk(tls, pChild+28, pRoot+28, uint64((*TMemPage)(unsafe.Pointer(pRoot)).FnOverflow)*2, ^t__predefined_size_t(0))
	libc.X__builtin___memcpy_chk(tls, pChild+40, pRoot+40, uint64((*TMemPage)(unsafe.Pointer(pRoot)).FnOverflow)*8, ^t__predefined_size_t(0))
	(*TMemPage)(unsafe.Pointer(pChild)).FnOverflow = (*TMemPage)(unsafe.Pointer(pRoot)).FnOverflow
	_zeroPage(tls, pRoot, int32(*(*Tu8)(unsafe.Pointer((*TMemPage)(unsafe.Pointer(pChild)).FaData)))&int32(-9))
	_sqlite3Put4byte(tls, unsafe.Pointer((*TMemPage)(unsafe.Pointer(pRoot)).FaData+uintptr(int32((*TMemPage)(unsafe.Pointer(pRoot)).FhdrOffset)+8)), pgnoChild)
	*(*uintptr)(unsafe.Pointer(ppChild)) = pChild
	return SQLITE_OK
}

func _balance_nonroot(tls *libc.TLS, pParent uintptr, iParentIdx int32, aOvflSpace uintptr, isRoot int32, bBulk int32) (r1 int32) {
	bp := tls.Alloc(192)
	defer tls.Free(192)
	var aData, aSpace1, p, pBt, pCell, pCell1, pNew, pNew1, pNew2, pOld, pOld1, pOld2, pRight, pSrcEnd, pTemp, pTemp1, piCell, piEnd, v17 uintptr
	var aPgno [5]TPgno
	var apDiv [2]uintptr
	var apNew [5]uintptr
	var cntNew, cntOld [5]int32
	var cntOldNext, d, i, iB, iNew, iNew1, iOff, iOld, iOld1, iOvflSpace, iPg, iSpace1, j, k, leafData, limit, nMaxCells, nNew, nNewCell, nOld, nxDiv, pageFlags, r, rc, sz1, sz2, szD, szLeft, szR, szRight, usableSpace, v1 int32
	var fgA, fgB, leafCorrection, maskPage, sz Tu16
	var key Tu32
	var pgno, pgnoA, pgnoB, pgnoTemp TPgno
	var szScratch Tu64
	var v13, v14 bool
	var v18 uint32
	var _ [5]Tu8
	var _ [3]uintptr
	var _ TCellArray
	var _ TCellInfo
	var _ [5]int32
	nMaxCells = 0
	nNew = 0
	rc = SQLITE_OK
	iSpace1 = 0
	iOvflSpace = 0
	*(*[5]byte)(unsafe.Pointer(bp + 45)) = [5]byte{}
	libc.X__builtin___memset_chk(tls, bp+56, 0, uint64(100), ^t__predefined_size_t(0))
	*(*int32)(unsafe.Pointer(bp + 56 + 80 + uintptr(20))) = int32(0x7fffffff)
	pBt = (*TMemPage)(unsafe.Pointer(pParent)).FpBt
	if !(aOvflSpace != 0) {
		return int32(SQLITE_NOMEM)
	}
	i = int32((*TMemPage)(unsafe.Pointer(pParent)).FnOverflow) + int32((*TMemPage)(unsafe.Pointer(pParent)).FnCell)
	if i < 2 {
		nxDiv = 0
	} else {
		if iParentIdx == 0 {
			nxDiv = 0
		} else {
			if iParentIdx == i {
				nxDiv = i - 2 + bBulk
			} else {
				nxDiv = iParentIdx - 1
			}
		}
		i = int32(2) - bBulk
	}
	nOld = i + 1
	if i+nxDiv-int32((*TMemPage)(unsafe.Pointer(pParent)).FnOverflow) == int32((*TMemPage)(unsafe.Pointer(pParent)).FnCell) {
		pRight = (*TMemPage)(unsafe.Pointer(pParent)).FaData + uintptr(int32((*TMemPage)(unsafe.Pointer(pParent)).FhdrOffset)+8)
	} else {
		pRight = (*TMemPage)(unsafe.Pointer(pParent)).FaData + uintptr(int32((*TMemPage)(unsafe.Pointer(pParent)).FmaskPage)&(int32(*(*Tu8)(unsafe.Pointer((*TMemPage)(unsafe.Pointer(pParent)).FaCellIdx + uintptr(int32(2)*(i+nxDiv-int32((*TMemPage)(unsafe.Pointer(pParent)).FnOverflow))))))<<int32(8)|int32(*(*Tu8)(unsafe.Pointer((*TMemPage)(unsafe.Pointer(pParent)).FaCellIdx + uintptr(int32(2)*(i+nxDiv-int32((*TMemPage)(unsafe.Pointer(pParent)).FnOverflow))) + 1)))))
	}
	pgno = _sqlite3Get4byte(tls, unsafe.Pointer(pRight))
	for int32(1) != 0 {
		if rc == SQLITE_OK {
			rc = _getAndInitPage(tls, pBt, pgno, unsafe.Pointer(bp+uintptr(i)*8), 0)
		}
		if rc != 0 {
			libc.X__builtin___memset_chk(tls, bp, 0, uint64(i+int32(1))*8, ^t__predefined_size_t(0))
			goto balance_cleanup
		}
		if (*TMemPage)(unsafe.Pointer((*(*[3]uintptr)(unsafe.Pointer(bp)))[i])).FnFree < 0 {
			rc = _btreeComputeFreeSpace(tls, (*(*[3]uintptr)(unsafe.Pointer(bp)))[i])
			if rc != 0 {
				libc.X__builtin___memset_chk(tls, bp, 0, uint64(i)*8, ^t__predefined_size_t(0))
				goto balance_cleanup
			}
		}
		nMaxCells = nMaxCells + (int32((*TMemPage)(unsafe.Pointer((*(*[3]uintptr)(unsafe.Pointer(bp)))[i])).FnCell) + int32(uint64(32)/uint64(8)))
		v1 = i
		i = i - 1
		if v1 == 0 {
			break
		}
		if (*TMemPage)(unsafe.Pointer(pParent)).FnOverflow != 0 && i+nxDiv == int32(*(*Tu16)(unsafe.Pointer(pParent + 28))) {
			apDiv[i] = *(*uintptr)(unsafe.Pointer(pParent + 40))
			pgno = _sqlite3Get4byte(tls, unsafe.Pointer(apDiv[i]))
			(*(*[5]int32)(unsafe.Pointer(bp + 24)))[i] = int32((*(*func(*libc.TLS, uintptr, uintptr) Tu16)(unsafe.Pointer(&struct{ uintptr }{(*TMemPage)(unsafe.Pointer(pParent)).FxCellSize})))(tls, pParent, apDiv[i]))
			(*TMemPage)(unsafe.Pointer(pParent)).FnOverflow = uint8(0)
		} else {
			apDiv[i] = (*TMemPage)(unsafe.Pointer(pParent)).FaData + uintptr(int32((*TMemPage)(unsafe.Pointer(pParent)).FmaskPage)&(int32(*(*Tu8)(unsafe.Pointer((*TMemPage)(unsafe.Pointer(pParent)).FaCellIdx + uintptr(int32(2)*(i+nxDiv-int32((*TMemPage)(unsafe.Pointer(pParent)).FnOverflow))))))<<int32(8)|int32(*(*Tu8)(unsafe.Pointer((*TMemPage)(unsafe.Pointer(pParent)).FaCellIdx + uintptr(int32(2)*(i+nxDiv-int32((*TMemPage)(unsafe.Pointer(pParent)).FnOverflow))) + 1)))))
			pgno = _sqlite3Get4byte(tls, unsafe.Pointer(apDiv[i]))
			(*(*[5]int32)(unsafe.Pointer(bp + 24)))[i] = int32((*(*func(*libc.TLS, uintptr, uintptr) Tu16)(unsafe.Pointer(&struct{ uintptr }{(*TMemPage)(unsafe.Pointer(pParent)).FxCellSize})))(tls, pParent, apDiv[i]))
			if int32((*TBtShared)(unsafe.Pointer(pBt)).FbtsFlags)&12 != 0 {
				iOff = int32(int64(apDiv[i])) - int32(int64((*TMemPage)(unsafe.Pointer(pParent)).FaData))
				if iOff+(*(*[5]int32)(unsafe.Pointer(bp + 24)))[i] <= int32((*TBtShared)(unsafe.Pointer(pBt)).FusableSize) {
					libc.X__builtin___memcpy_chk(tls, aOvflSpace+uintptr(iOff), apDiv[i], uint64((*(*[5]int32)(unsafe.Pointer(bp + 24)))[i]), ^t__predefined_size_t(0))
					apDiv[i] = aOvflSpace + uintptr(int64(apDiv[i])-int64((*TMemPage)(unsafe.Pointer(pParent)).FaData))
				}
			}
			_dropCell(tls, pParent, i+nxDiv-int32((*TMemPage)(unsafe.Pointer(pParent)).FnOverflow), (*(*[5]int32)(unsafe.Pointer(bp + 24)))[i], unsafe.Pointer(&rc))
		}
	}
	nMaxCells = (nMaxCells + 3) & int32(-4)
	szScratch = uint64(uint64(nMaxCells)*8 + uint64(nMaxCells)*2 + uint64((*TBtShared)(unsafe.Pointer(pBt)).FpageSize))
	(*(*TCellArray)(unsafe.Pointer(bp + 56))).FapCell = _sqlite3DbMallocRaw(tls, uintptr(0), szScratch)
	if (*(*TCellArray)(unsafe.Pointer(bp + 56))).FapCell == 0 {
		rc = int32(SQLITE_NOMEM)
		goto balance_cleanup
	}
	(*(*TCellArray)(unsafe.Pointer(bp + 56))).FszCell = (*(*TCellArray)(unsafe.Pointer(bp + 56))).FapCell + uintptr(nMaxCells)*8
	aSpace1 = (*(*TCellArray)(unsafe.Pointer(bp + 56))).FszCell + uintptr(nMaxCells)*2
	(*(*TCellArray)(unsafe.Pointer(bp + 56))).FpRef = (*(*[3]uintptr)(unsafe.Pointer(bp)))[0]
	leafCorrection = uint16(int32((*TMemPage)(unsafe.Pointer((*(*TCellArray)(unsafe.Pointer(bp + 56))).FpRef)).Fleaf) * 4)
	leafData = int32((*TMemPage)(unsafe.Pointer((*(*TCellArray)(unsafe.Pointer(bp + 56))).FpRef)).FintKeyLeaf)
	i = 0
	for {
		if !(i < nOld) {
			break
		}
		pOld = (*(*[3]uintptr)(unsafe.Pointer(bp)))[i]
		limit = int32((*TMemPage)(unsafe.Pointer(pOld)).FnCell)
		aData = (*TMemPage)(unsafe.Pointer(pOld)).FaData
		maskPage = (*TMemPage)(unsafe.Pointer(pOld)).FmaskPage
		piCell = aData + uintptr((*TMemPage)(unsafe.Pointer(pOld)).FcellOffset)
		if int32(*(*Tu8)(unsafe.Pointer((*TMemPage)(unsafe.Pointer(pOld)).FaData))) != int32(*(*Tu8)(unsafe.Pointer((*TMemPage)(unsafe.Pointer((*(*[3]uintptr)(unsafe.Pointer(bp)))[0])).FaData))) {
			rc = _sqlite3CorruptError(tls, int32(81619))
			goto balance_cleanup
		}
		libc.X__builtin___memset_chk(tls, (*(*TCellArray)(unsafe.Pointer(bp + 56))).FszCell+uintptr((*(*TCellArray)(unsafe.Pointer(bp + 56))).FnCell)*2, 0, uint64(2)*uint64(limit+int32((*TMemPage)(unsafe.Pointer(pOld)).FnOverflow)), ^t__predefined_size_t(0))
		if int32((*TMemPage)(unsafe.Pointer(pOld)).FnOverflow) > 0 {
			if limit < int32(*(*Tu16)(unsafe.Pointer(pOld + 28))) {
				rc = _sqlite3CorruptError(tls, int32(81643))
				goto balance_cleanup
			}
			limit = int32(*(*Tu16)(unsafe.Pointer(pOld + 28)))
			j = 0
			for {
				if !(j < limit) {
					break
				}
				*(*uintptr)(unsafe.Pointer((*(*TCellArray)(unsafe.Pointer(bp + 56))).FapCell + uintptr((*(*TCellArray)(unsafe.Pointer(bp + 56))).FnCell)*8)) = aData + uintptr(int32(maskPage)&(int32(*(*Tu8)(unsafe.Pointer(piCell)))<<int32(8)|int32(*(*Tu8)(unsafe.Pointer(piCell + 1)))))
				piCell = piCell + 2
				(*(*TCellArray)(unsafe.Pointer(bp + 56))).FnCell = (*(*TCellArray)(unsafe.Pointer(bp + 56))).FnCell + 1
				goto _3
			_3:
				;
				j = j + 1
			}
			k = 0
			for {
				if !(k < int32((*TMemPage)(unsafe.Pointer(pOld)).FnOverflow)) {
					break
				}
				*(*uintptr)(unsafe.Pointer((*(*TCellArray)(unsafe.Pointer(bp + 56))).FapCell + uintptr((*(*TCellArray)(unsafe.Pointer(bp + 56))).FnCell)*8)) = *(*uintptr)(unsafe.Pointer(pOld + 40 + uintptr(k)*8))
				(*(*TCellArray)(unsafe.Pointer(bp + 56))).FnCell = (*(*TCellArray)(unsafe.Pointer(bp + 56))).FnCell + 1
				goto _4
			_4:
				;
				k = k + 1
			}
		}
		piEnd = aData + uintptr((*TMemPage)(unsafe.Pointer(pOld)).FcellOffset) + uintptr(int32(2)*int32((*TMemPage)(unsafe.Pointer(pOld)).FnCell))
		for piCell < piEnd {
			*(*uintptr)(unsafe.Pointer((*(*TCellArray)(unsafe.Pointer(bp + 56))).FapCell + uintptr((*(*TCellArray)(unsafe.Pointer(bp + 56))).FnCell)*8)) = aData + uintptr(int32(maskPage)&(int32(*(*Tu8)(unsafe.Pointer(piCell)))<<int32(8)|int32(*(*Tu8)(unsafe.Pointer(piCell + 1)))))
			piCell = piCell + 2
			(*(*TCellArray)(unsafe.Pointer(bp + 56))).FnCell = (*(*TCellArray)(unsafe.Pointer(bp + 56))).FnCell + 1
		}
		cntOld[i] = (*(*TCellArray)(unsafe.Pointer(bp + 56))).FnCell
		if i < nOld-1 && !(leafData != 0) {
			sz = uint16((*(*[5]int32)(unsafe.Pointer(bp + 24)))[i])
			*(*Tu16)(unsafe.Pointer((*(*TCellArray)(unsafe.Pointer(bp + 56))).FszCell + uintptr((*(*TCellArray)(unsafe.Pointer(bp + 56))).FnCell)*2)) = sz
			pTemp = aSpace1 + uintptr(iSpace1)
			iSpace1 = iSpace1 + int32(sz)
			libc.X__builtin___memcpy_chk(tls, pTemp, apDiv[i], uint64(sz), ^t__predefined_size_t(0))
			*(*uintptr)(unsafe.Pointer((*(*TCellArray)(unsafe.Pointer(bp + 56))).FapCell + uintptr((*(*TCellArray)(unsafe.Pointer(bp + 56))).FnCell)*8)) = pTemp + uintptr(leafCorrection)
			*(*Tu16)(unsafe.Pointer((*(*TCellArray)(unsafe.Pointer(bp + 56))).FszCell + uintptr((*(*TCellArray)(unsafe.Pointer(bp + 56))).FnCell)*2)) = uint16(int32(*(*Tu16)(unsafe.Pointer((*(*TCellArray)(unsafe.Pointer(bp + 56))).FszCell + uintptr((*(*TCellArray)(unsafe.Pointer(bp + 56))).FnCell)*2))) - int32(leafCorrection))
			if !((*TMemPage)(unsafe.Pointer(pOld)).Fleaf != 0) {
				libc.X__builtin___memcpy_chk(tls, *(*uintptr)(unsafe.Pointer((*(*TCellArray)(unsafe.Pointer(bp + 56))).FapCell + uintptr((*(*TCellArray)(unsafe.Pointer(bp + 56))).FnCell)*8)), (*TMemPage)(unsafe.Pointer(pOld)).FaData+8, uint64(4), ^t__predefined_size_t(0))
			} else {
				for int32(*(*Tu16)(unsafe.Pointer((*(*TCellArray)(unsafe.Pointer(bp + 56))).FszCell + uintptr((*(*TCellArray)(unsafe.Pointer(bp + 56))).FnCell)*2))) < 4 {
					v1 = iSpace1
					iSpace1 = iSpace1 + 1
					*(*Tu8)(unsafe.Pointer(aSpace1 + uintptr(v1))) = uint8(0x00)
					*(*Tu16)(unsafe.Pointer((*(*TCellArray)(unsafe.Pointer(bp + 56))).FszCell + uintptr((*(*TCellArray)(unsafe.Pointer(bp + 56))).FnCell)*2)) = *(*Tu16)(unsafe.Pointer((*(*TCellArray)(unsafe.Pointer(bp + 56))).FszCell + uintptr((*(*TCellArray)(unsafe.Pointer(bp + 56))).FnCell)*2)) + 1
				}
			}
			(*(*TCellArray)(unsafe.Pointer(bp + 56))).FnCell = (*(*TCellArray)(unsafe.Pointer(bp + 56))).FnCell + 1
		}
		goto _2
	_2:
		;
		i = i + 1
	}
	usableSpace = int32((*TBtShared)(unsafe.Pointer(pBt)).FusableSize - 12 + uint32(leafCorrection))
	v1 = int32(0)
	k = v1
	i = v1
	for {
		if !(i < nOld) {
			break
		}
		p = (*(*[3]uintptr)(unsafe.Pointer(bp)))[i]
		*(*uintptr)(unsafe.Pointer(bp + 56 + 32 + uintptr(k)*8)) = (*TMemPage)(unsafe.Pointer(p)).FaDataEnd
		*(*int32)(unsafe.Pointer(bp + 56 + 80 + uintptr(k)*4)) = cntOld[i]
		if k != 0 && *(*int32)(unsafe.Pointer(bp + 56 + 80 + uintptr(k)*4)) == *(*int32)(unsafe.Pointer(bp + 56 + 80 + uintptr(k-1)*4)) {
			k = k - 1
		}
		if !(leafData != 0) {
			k = k + 1
			*(*uintptr)(unsafe.Pointer(bp + 56 + 32 + uintptr(k)*8)) = (*TMemPage)(unsafe.Pointer(pParent)).FaDataEnd
			*(*int32)(unsafe.Pointer(bp + 56 + 80 + uintptr(k)*4)) = cntOld[i] + 1
		}
		(*(*[5]int32)(unsafe.Pointer(bp + 24)))[i] = usableSpace - (*TMemPage)(unsafe.Pointer(p)).FnFree
		j = 0
		for {
			if !(j < int32((*TMemPage)(unsafe.Pointer(p)).FnOverflow)) {
				break
			}
			*(*int32)(unsafe.Pointer(bp + 24 + uintptr(i)*4)) += int32(2) + int32((*(*func(*libc.TLS, uintptr, uintptr) Tu16)(unsafe.Pointer(&struct{ uintptr }{(*TMemPage)(unsafe.Pointer(p)).FxCellSize})))(tls, p, *(*uintptr)(unsafe.Pointer(p + 40 + uintptr(j)*8))))
			goto _8
		_8:
			;
			j = j + 1
		}
		cntNew[i] = cntOld[i]
		goto _6
	_6:
		;
		i = i + 1
		k = k + 1
	}
	k = nOld
	i = 0
	for {
		if !(i < k) {
			break
		}
		for (*(*[5]int32)(unsafe.Pointer(bp + 24)))[i] > usableSpace {
			if i+1 >= k {
				k = i + 2
				if k > int32(5) {
					rc = _sqlite3CorruptError(tls, int32(81744))
					goto balance_cleanup
				}
				(*(*[5]int32)(unsafe.Pointer(bp + 24)))[k-1] = 0
				cntNew[k-1] = (*(*TCellArray)(unsafe.Pointer(bp + 56))).FnCell
			}
			sz1 = int32(2) + int32(_cachedCellSize(tls, unsafe.Pointer(bp+56), cntNew[i]-1))
			*(*int32)(unsafe.Pointer(bp + 24 + uintptr(i)*4)) -= sz1
			if !(leafData != 0) {
				if cntNew[i] < (*(*TCellArray)(unsafe.Pointer(bp + 56))).FnCell {
					sz1 = int32(2) + int32(_cachedCellSize(tls, unsafe.Pointer(bp+56), cntNew[i]))
				} else {
					sz1 = 0
				}
			}
			*(*int32)(unsafe.Pointer(bp + 24 + uintptr(i+1)*4)) += sz1
			cntNew[i] = cntNew[i] - 1
		}
		for cntNew[i] < (*(*TCellArray)(unsafe.Pointer(bp + 56))).FnCell {
			sz1 = int32(2) + int32(_cachedCellSize(tls, unsafe.Pointer(bp+56), cntNew[i]))
			if (*(*[5]int32)(unsafe.Pointer(bp + 24)))[i]+sz1 > usableSpace {
				break
			}
			*(*int32)(unsafe.Pointer(bp + 24 + uintptr(i)*4)) += sz1
			cntNew[i] = cntNew[i] + 1
			if !(leafData != 0) {
				if cntNew[i] < (*(*TCellArray)(unsafe.Pointer(bp + 56))).FnCell {
					sz1 = int32(2) + int32(_cachedCellSize(tls, unsafe.Pointer(bp+56), cntNew[i]))
				} else {
					sz1 = 0
				}
			}
			*(*int32)(unsafe.Pointer(bp + 24 + uintptr(i+1)*4)) -= sz1
		}
		if cntNew[i] >= (*(*TCellArray)(unsafe.Pointer(bp + 56))).FnCell {
			k = i + 1
		} else {
			if i > 0 {
				v1 = cntNew[i-1]
			} else {
				v1 = 0
			}
			if cntNew[i] <= v1 {
				rc = _sqlite3CorruptError(tls, int32(81777))
				goto balance_cleanup
			}
		}
		goto _9
	_9:
		;
		i = i + 1
	}
	i = k - 1
	for {
		if !(i > 0) {
			break
		}
		szRight = (*(*[5]int32)(unsafe.Pointer(bp + 24)))[i]
		szLeft = (*(*[5]int32)(unsafe.Pointer(bp + 24)))[i-1]
		r = cntNew[i-1] - 1
		d = r + 1 - leafData
		_cachedCellSize(tls, unsafe.Pointer(bp+56), d)
		for cond := true; cond; cond = r >= 0 {
			szR = int32(_cachedCellSize(tls, unsafe.Pointer(bp+56), r))
			szD = int32(*(*Tu16)(unsafe.Pointer((*(*TCellArray)(unsafe.Pointer(bp + 56))).FszCell + uintptr(d)*2)))
			if v14 = szRight != 0; v14 {
				if v13 = bBulk != 0; !v13 {
					if i == k-1 {
						v1 = 0
					} else {
						v1 = int32(2)
					}
				}
			}
			if v14 && (v13 || szRight+szD+2 > szLeft-(szR+v1)) {
				break
			}
			szRight = szRight + (szD + 2)
			szLeft = szLeft - (szR + 2)
			cntNew[i-1] = r
			r = r - 1
			d = d - 1
		}
		(*(*[5]int32)(unsafe.Pointer(bp + 24)))[i] = szRight
		(*(*[5]int32)(unsafe.Pointer(bp + 24)))[i-1] = szLeft
		if i > 1 {
			v1 = cntNew[i-2]
		} else {
			v1 = 0
		}
		if cntNew[i-1] <= v1 {
			rc = _sqlite3CorruptError(tls, int32(81821))
			goto balance_cleanup
		}
		goto _11
	_11:
		;
		i = i - 1
	}
	pageFlags = int32(*(*Tu8)(unsafe.Pointer((*TMemPage)(unsafe.Pointer((*(*[3]uintptr)(unsafe.Pointer(bp)))[0])).FaData)))
	i = 0
	for {
		if !(i < k) {
			break
		}
		if i < nOld {
			v17 = (*(*[3]uintptr)(unsafe.Pointer(bp)))[i]
			apNew[i] = v17
			pNew = v17
			(*(*[3]uintptr)(unsafe.Pointer(bp)))[i] = uintptr(0)
			rc = _sqlite3PagerWrite(tls, (*TMemPage)(unsafe.Pointer(pNew)).FpDbPage)
			nNew = nNew + 1
			if _sqlite3PagerPageRefcount(tls, (*TMemPage)(unsafe.Pointer(pNew)).FpDbPage) != int32(1)+libc.BoolInt32(i == iParentIdx-nxDiv) && rc == SQLITE_OK {
				rc = _sqlite3CorruptError(tls, int32(81854))
			}
			if rc != 0 {
				goto balance_cleanup
			}
		} else {
			if bBulk != 0 {
				v18 = uint32(1)
			} else {
				v18 = pgno
			}
			rc = _allocateBtreePage(tls, pBt, unsafe.Pointer(&pNew), unsafe.Pointer(&pgno), v18, uint8(0))
			if rc != 0 {
				goto balance_cleanup
			}
			_zeroPage(tls, pNew, pageFlags)
			apNew[i] = pNew
			nNew = nNew + 1
			cntOld[i] = (*(*TCellArray)(unsafe.Pointer(bp + 56))).FnCell
			if (*TBtShared)(unsafe.Pointer(pBt)).FautoVacuum != 0 {
				_ptrmapPut(tls, pBt, (*TMemPage)(unsafe.Pointer(pNew)).Fpgno, uint8(PTRMAP_BTREE), (*TMemPage)(unsafe.Pointer(pParent)).Fpgno, unsafe.Pointer(&rc))
				if rc != SQLITE_OK {
					goto balance_cleanup
				}
			}
		}
		goto _16
	_16:
		;
		i = i + 1
	}
	i = 0
	for {
		if !(i < nNew) {
			break
		}
		aPgno[i] = (*TMemPage)(unsafe.Pointer(apNew[i])).Fpgno
		goto _19
	_19:
		;
		i = i + 1
	}
	i = 0
	for {
		if !(i < nNew-1) {
			break
		}
		iB = i
		j = i + 1
		for {
			if !(j < nNew) {
				break
			}
			if (*TMemPage)(unsafe.Pointer(apNew[j])).Fpgno < (*TMemPage)(unsafe.Pointer(apNew[iB])).Fpgno {
				iB = j
			}
			goto _21
		_21:
			;
			j = j + 1
		}
		if iB != i {
			pgnoA = (*TMemPage)(unsafe.Pointer(apNew[i])).Fpgno
			pgnoB = (*TMemPage)(unsafe.Pointer(apNew[iB])).Fpgno
			pgnoTemp = uint32(_sqlite3PendingByte)/(*TBtShared)(unsafe.Pointer(pBt)).FpageSize + 1
			fgA = (*TDbPage)(unsafe.Pointer((*TMemPage)(unsafe.Pointer(apNew[i])).FpDbPage)).Fflags
			fgB = (*TDbPage)(unsafe.Pointer((*TMemPage)(unsafe.Pointer(apNew[iB])).FpDbPage)).Fflags
			_sqlite3PagerRekey(tls, (*TMemPage)(unsafe.Pointer(apNew[i])).FpDbPage, pgnoTemp, fgB)
			_sqlite3PagerRekey(tls, (*TMemPage)(unsafe.Pointer(apNew[iB])).FpDbPage, pgnoA, fgA)
			_sqlite3PagerRekey(tls, (*TMemPage)(unsafe.Pointer(apNew[i])).FpDbPage, pgnoB, fgB)
			(*TMemPage)(unsafe.Pointer(apNew[i])).Fpgno = pgnoB
			(*TMemPage)(unsafe.Pointer(apNew[iB])).Fpgno = pgnoA
		}
		goto _20
	_20:
		;
		i = i + 1
	}
	_sqlite3Put4byte(tls, unsafe.Pointer(pRight), (*TMemPage)(unsafe.Pointer(apNew[nNew-1])).Fpgno)
	if pageFlags&8 == 0 && nOld != nNew {
		if nNew > nOld {
			pOld1 = apNew[nOld-1]
		} else {
			pOld1 = (*(*[3]uintptr)(unsafe.Pointer(bp)))[nOld-1]
		}
		libc.X__builtin___memcpy_chk(tls, (*TMemPage)(unsafe.Pointer(apNew[nNew-1])).FaData+8, (*TMemPage)(unsafe.Pointer(pOld1)).FaData+8, uint64(4), ^t__predefined_size_t(0))
	}
	if (*TBtShared)(unsafe.Pointer(pBt)).FautoVacuum != 0 {
		v17 = apNew[0]
		pOld2 = v17
		pNew1 = v17
		cntOldNext = int32((*TMemPage)(unsafe.Pointer(pNew1)).FnCell) + int32((*TMemPage)(unsafe.Pointer(pNew1)).FnOverflow)
		iNew = 0
		iOld = 0
		i = 0
		for {
			if !(i < (*(*TCellArray)(unsafe.Pointer(bp + 56))).FnCell) {
				break
			}
			pCell = *(*uintptr)(unsafe.Pointer((*(*TCellArray)(unsafe.Pointer(bp + 56))).FapCell + uintptr(i)*8))
			for i == cntOldNext {
				iOld = iOld + 1
				if iOld < nNew {
					v17 = apNew[iOld]
				} else {
					v17 = (*(*[3]uintptr)(unsafe.Pointer(bp)))[iOld]
				}
				pOld2 = v17
				cntOldNext = cntOldNext + (int32((*TMemPage)(unsafe.Pointer(pOld2)).FnCell) + int32((*TMemPage)(unsafe.Pointer(pOld2)).FnOverflow) + libc.BoolInt32(!(leafData != 0)))
			}
			if i == cntNew[iNew] {
				iNew = iNew + 1
				v1 = iNew
				pNew1 = apNew[v1]
				if !(leafData != 0) {
					goto _23
				}
			}
			if iOld >= nNew || (*TMemPage)(unsafe.Pointer(pNew1)).Fpgno != aPgno[iOld] || !(uint64(pCell) >= uint64((*TMemPage)(unsafe.Pointer(pOld2)).FaData) && uint64(pCell) < uint64((*TMemPage)(unsafe.Pointer(pOld2)).FaDataEnd)) {
				if !(leafCorrection != 0) {
					_ptrmapPut(tls, pBt, _sqlite3Get4byte(tls, unsafe.Pointer(pCell)), uint8(PTRMAP_BTREE), (*TMemPage)(unsafe.Pointer(pNew1)).Fpgno, unsafe.Pointer(&rc))
				}
				if int32(_cachedCellSize(tls, unsafe.Pointer(bp+56), i)) > int32((*TMemPage)(unsafe.Pointer(pNew1)).FminLocal) {
					_ptrmapPutOvflPtr(tls, pNew1, pOld2, pCell, unsafe.Pointer(&rc))
				}
				if rc != 0 {
					goto balance_cleanup
				}
			}
			goto _23
		_23:
			;
			i = i + 1
		}
	}
	i = 0
	for {
		if !(i < nNew-1) {
			break
		}
		pNew2 = apNew[i]
		j = cntNew[i]
		pCell1 = *(*uintptr)(unsafe.Pointer((*(*TCellArray)(unsafe.Pointer(bp + 56))).FapCell + uintptr(j)*8))
		sz2 = int32(*(*Tu16)(unsafe.Pointer((*(*TCellArray)(unsafe.Pointer(bp + 56))).FszCell + uintptr(j)*2))) + int32(leafCorrection)
		pTemp1 = aOvflSpace + uintptr(iOvflSpace)
		if !((*TMemPage)(unsafe.Pointer(pNew2)).Fleaf != 0) {
			libc.X__builtin___memcpy_chk(tls, (*TMemPage)(unsafe.Pointer(pNew2)).FaData+8, pCell1, uint64(4), ^t__predefined_size_t(0))
		} else {
			if leafData != 0 {
				j = j - 1
				(*(*func(*libc.TLS, uintptr, uintptr, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TMemPage)(unsafe.Pointer(pNew2)).FxParseCell})))(tls, pNew2, *(*uintptr)(unsafe.Pointer((*(*TCellArray)(unsafe.Pointer(bp + 56))).FapCell + uintptr(j)*8)), bp+160)
				pCell1 = pTemp1
				sz2 = int32(4) + _sqlite3PutVarint(tls, unsafe.Pointer(pCell1+4), uint64((*(*TCellInfo)(unsafe.Pointer(bp + 160))).FnKey))
				pTemp1 = uintptr(0)
			} else {
				pCell1 = pCell1 - 4
				if int32(*(*Tu16)(unsafe.Pointer((*(*TCellArray)(unsafe.Pointer(bp + 56))).FszCell + uintptr(j)*2))) == 4 {
					sz2 = int32((*(*func(*libc.TLS, uintptr, uintptr) Tu16)(unsafe.Pointer(&struct{ uintptr }{(*TMemPage)(unsafe.Pointer(pParent)).FxCellSize})))(tls, pParent, pCell1))
				}
			}
		}
		iOvflSpace = iOvflSpace + sz2
		k = 0
		for {
			if !(*(*int32)(unsafe.Pointer(bp + 56 + 80 + uintptr(k)*4)) <= j) {
				break
			}
			goto _27
		_27:
			;
			k = k + 1
		}
		pSrcEnd = *(*uintptr)(unsafe.Pointer(bp + 56 + 32 + uintptr(k)*8))
		if uint64(pCell1) < uint64(pSrcEnd) && uint64(pCell1+uintptr(sz2)) > uint64(pSrcEnd) {
			rc = _sqlite3CorruptError(tls, int32(82060))
			goto balance_cleanup
		}
		rc = _insertCell(tls, pParent, nxDiv+i, pCell1, sz2, pTemp1, (*TMemPage)(unsafe.Pointer(pNew2)).Fpgno)
		if rc != SQLITE_OK {
			goto balance_cleanup
		}
		goto _26
	_26:
		;
		i = i + 1
	}
	i = int32(1) - nNew
	for {
		if !(i < nNew) {
			break
		}
		if i < 0 {
			v1 = -i
		} else {
			v1 = i
		}
		iPg = v1
		if (*(*[5]Tu8)(unsafe.Pointer(bp + 45)))[iPg] != 0 {
			goto _28
		}
		if i >= 0 || cntOld[iPg-1] >= cntNew[iPg-1] {
			if iPg == 0 {
				v1 = int32(0)
				iOld1 = v1
				iNew1 = v1
				nNewCell = cntNew[0]
			} else {
				if iPg < nOld {
					v1 = cntOld[iPg-1] + libc.BoolInt32(!(leafData != 0))
				} else {
					v1 = (*(*TCellArray)(unsafe.Pointer(bp + 56))).FnCell
				}
				iOld1 = v1
				iNew1 = cntNew[iPg-1] + libc.BoolInt32(!(leafData != 0))
				nNewCell = cntNew[iPg] - iNew1
			}
			rc = _editPage(tls, apNew[iPg], iOld1, iNew1, nNewCell, unsafe.Pointer(bp+56))
			if rc != 0 {
				goto balance_cleanup
			}
			(*(*[5]Tu8)(unsafe.Pointer(bp + 45)))[iPg] = (*(*[5]Tu8)(unsafe.Pointer(bp + 45)))[iPg] + 1
			(*TMemPage)(unsafe.Pointer(apNew[iPg])).FnFree = usableSpace - (*(*[5]int32)(unsafe.Pointer(bp + 24)))[iPg]
		}
		goto _28
	_28:
		;
		i = i + 1
	}
	if isRoot != 0 && int32((*TMemPage)(unsafe.Pointer(pParent)).FnCell) == 0 && int32((*TMemPage)(unsafe.Pointer(pParent)).FhdrOffset) <= (*TMemPage)(unsafe.Pointer(apNew[0])).FnFree {
		rc = _defragmentPage(tls, apNew[0], -int32(1))
		_copyNodeContent(tls, apNew[0], pParent, unsafe.Pointer(&rc))
		_freePage(tls, apNew[0], unsafe.Pointer(&rc))
	} else {
		if (*TBtShared)(unsafe.Pointer(pBt)).FautoVacuum != 0 && !(leafCorrection != 0) {
			i = 0
			for {
				if !(i < nNew) {
					break
				}
				key = _sqlite3Get4byte(tls, unsafe.Pointer((*TMemPage)(unsafe.Pointer(apNew[i])).FaData+8))
				_ptrmapPut(tls, pBt, key, uint8(PTRMAP_BTREE), (*TMemPage)(unsafe.Pointer(apNew[i])).Fpgno, unsafe.Pointer(&rc))
				goto _32
			_32:
				;
				i = i + 1
			}
		}
	}
	i = nNew
	for {
		if !(i < nOld) {
			break
		}
		_freePage(tls, (*(*[3]uintptr)(unsafe.Pointer(bp)))[i], unsafe.Pointer(&rc))
		goto _33
	_33:
		;
		i = i + 1
	}
	goto balance_cleanup
balance_cleanup:
	;
	_sqlite3DbFree__ccgo_gp(tls, nil, (*(*TCellArray)(unsafe.Pointer(bp + 56))).FapCell)
	i = 0
	for {
		if !(i < nOld) {
			break
		}
		_releasePage(tls, (*(*[3]uintptr)(unsafe.Pointer(bp)))[i])
		goto _34
	_34:
		;
		i = i + 1
	}
	i = 0
	for {
		if !(i < nNew) {
			break
		}
		_releasePage(tls, apNew[i])
		goto _35
	_35:
		;
		i = i + 1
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

func _checkPtrmap(tls *libc.TLS, pCheck uintptr, iChild TPgno, eType Tu8, iParent TPgno) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var ePtrmapType Tu8
	var iPtrmapParent TPgno
	var rc int32
	rc = _ptrmapGet(tls, (*TIntegrityCk)(unsafe.Pointer(pCheck)).FpBt, iChild, unsafe.Pointer(&ePtrmapType), unsafe.Pointer(&iPtrmapParent))
	if rc != SQLITE_OK {
		if rc == 7 || rc == int32(3082) {
			_checkOom(tls, unsafe.Pointer(pCheck))
		}
		_checkAppendMsg(tls, pCheck, __ccgo_ts+4764, libc.VaList(bp+8, iChild))
		return
	}
	if int32(ePtrmapType) != int32(eType) || iPtrmapParent != iParent {
		_checkAppendMsg(tls, pCheck, __ccgo_ts+4793, libc.VaList(bp+8, iChild, int32(eType), iParent, int32(ePtrmapType), iPtrmapParent))
	}
}

func _checkTreePage(tls *libc.TLS, pCheck uintptr, iPage TPgno, piMinKey unsafe.Pointer, maxKey Ti64) (r int32) {
	bp := tls.Alloc(64)
	defer tls.Free(64)
	var cellStart, d2, depth, doCoverageCheck, hdr, i, j, keyCanBeEqual, nCell, nFrag, pgno, rc, saved_v1, saved_v2, size1, v1 int32
	var contentOffset, nPage, pc, prev, size, usableSize, x Tu32
	var data, heap, pBt, pCell, pCellIdx, pPage, saved_zPfx uintptr
	var pgnoOvfl TPgno
	var savedIsInit Tu8
	var _ TCellInfo
	pPage = uintptr(0)
	depth = -int32(1)
	doCoverageCheck = int32(1)
	keyCanBeEqual = int32(1)
	heap = uintptr(0)
	prev = uint32(0)
	saved_zPfx = (*TIntegrityCk)(unsafe.Pointer(pCheck)).FzPfx
	saved_v1 = int32((*TIntegrityCk)(unsafe.Pointer(pCheck)).Fv1)
	saved_v2 = (*TIntegrityCk)(unsafe.Pointer(pCheck)).Fv2
	savedIsInit = uint8(0)
	_checkProgress(tls, pCheck)
	if (*TIntegrityCk)(unsafe.Pointer(pCheck)).FmxErr == 0 {
		return 0
	}
	pBt = (*TIntegrityCk)(unsafe.Pointer(pCheck)).FpBt
	usableSize = (*TBtShared)(unsafe.Pointer(pBt)).FusableSize
	if iPage == 0 {
		return 0
	}
	if _checkRef(tls, pCheck, iPage) != 0 {
		return 0
	}
	(*TIntegrityCk)(unsafe.Pointer(pCheck)).FzPfx = __ccgo_ts + 4960
	(*TIntegrityCk)(unsafe.Pointer(pCheck)).Fv1 = iPage
	(*TIntegrityCk)(unsafe.Pointer(pCheck)).FnAbove = (*TIntegrityCk)(unsafe.Pointer(pCheck)).FnAbove + 1
	v1 = _btreeGetPage(tls, pBt, iPage, unsafe.Pointer(&pPage), 0)
	rc = v1
	if v1 != 0 {
		_checkAppendMsg(tls, pCheck, __ccgo_ts+4978, libc.VaList(bp+32, rc))
		if rc == int32(3082) {
			(*TIntegrityCk)(unsafe.Pointer(pCheck)).Frc = int32(SQLITE_NOMEM)
		}
		goto end_of_check
	}
	if int32((*TIntegrityCk)(unsafe.Pointer(pCheck)).FnAbove) > 20 {
		_checkAppendMsg(tls, pCheck, __ccgo_ts+5016, libc.VaList(bp+32, int32(BTCURSOR_MAX_DEPTH)))
		goto end_of_check
	}
	savedIsInit = (*TMemPage)(unsafe.Pointer(pPage)).FisInit
	(*TMemPage)(unsafe.Pointer(pPage)).FisInit = uint8(0)
	v1 = _btreeInitPage(tls, pPage)
	rc = v1
	if v1 != 0 {
		_checkAppendMsg(tls, pCheck, __ccgo_ts+5039, libc.VaList(bp+32, rc))
		goto end_of_check
	}
	v1 = _btreeComputeFreeSpace(tls, pPage)
	rc = v1
	if v1 != 0 {
		_checkAppendMsg(tls, pCheck, __ccgo_ts+5077, libc.VaList(bp+32, rc))
		goto end_of_check
	}
	data = (*TMemPage)(unsafe.Pointer(pPage)).FaData
	hdr = int32((*TMemPage)(unsafe.Pointer(pPage)).FhdrOffset)
	(*TIntegrityCk)(unsafe.Pointer(pCheck)).FzPfx = __ccgo_ts + 5099
	contentOffset = uint32((int32(*(*Tu8)(unsafe.Pointer(data + uintptr(hdr+5))))<<int32(8)|int32(*(*Tu8)(unsafe.Pointer(data + uintptr(hdr+5) + 1)))-int32(1))&int32(65535) + int32(1))
	nCell = int32(*(*Tu8)(unsafe.Pointer(data + uintptr(hdr+3))))<<8 | int32(*(*Tu8)(unsafe.Pointer(data + uintptr(hdr+3) + 1)))
	if (*TMemPage)(unsafe.Pointer(pPage)).Fleaf != 0 || int32((*TMemPage)(unsafe.Pointer(pPage)).FintKey) == 0 {
		*(*Ti64)(unsafe.Pointer(pCheck + 120)) += int64(nCell)
	}
	cellStart = hdr + 12 - int32(4)*int32((*TMemPage)(unsafe.Pointer(pPage)).Fleaf)
	pCellIdx = data + uintptr(cellStart+int32(2)*(nCell-1))
	if !((*TMemPage)(unsafe.Pointer(pPage)).Fleaf != 0) {
		pgno = int32(_sqlite3Get4byte(tls, unsafe.Pointer(data+uintptr(hdr+8))))
		if (*TBtShared)(unsafe.Pointer(pBt)).FautoVacuum != 0 {
			(*TIntegrityCk)(unsafe.Pointer(pCheck)).FzPfx = __ccgo_ts + 5125
			_checkPtrmap(tls, pCheck, uint32(pgno), uint8(PTRMAP_BTREE), iPage)
		}
		depth = _checkTreePage(tls, pCheck, uint32(pgno), unsafe.Pointer(&maxKey), maxKey)
		keyCanBeEqual = 0
	} else {
		heap = (*TIntegrityCk)(unsafe.Pointer(pCheck)).Fheap
		*(*Tu32)(unsafe.Pointer(heap)) = uint32(0)
	}
	i = nCell - 1
	for {
		if !(i >= 0 && (*TIntegrityCk)(unsafe.Pointer(pCheck)).FmxErr != 0) {
			break
		}
		(*TIntegrityCk)(unsafe.Pointer(pCheck)).Fv2 = i
		pc = uint32(int32(*(*Tu8)(unsafe.Pointer(pCellIdx)))<<int32(8) | int32(*(*Tu8)(unsafe.Pointer(pCellIdx + 1))))
		pCellIdx = pCellIdx - 2
		if pc < contentOffset || pc > usableSize-4 {
			_checkAppendMsg(tls, pCheck, __ccgo_ts+5155, libc.VaList(bp+32, pc, contentOffset, usableSize-4))
			doCoverageCheck = 0
			goto _4
		}
		pCell = data + uintptr(pc)
		(*(*func(*libc.TLS, uintptr, uintptr, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TMemPage)(unsafe.Pointer(pPage)).FxParseCell})))(tls, pPage, pCell, bp)
		if pc+uint32((*(*TCellInfo)(unsafe.Pointer(bp))).FnSize) > usableSize {
			_checkAppendMsg(tls, pCheck, __ccgo_ts+5185, 0)
			doCoverageCheck = 0
			goto _4
		}
		if (*(*TCellInfo)(unsafe.Pointer(bp))).FnPayload != 0 && int32(*(*Tu8)(unsafe.Pointer((*(*TCellInfo)(unsafe.Pointer(bp))).FpPayload))) < 2 {
			_checkAppendMsg(tls, pCheck, __ccgo_ts+5209, 0)
			doCoverageCheck = 0
			goto _4
		}
		if (*TMemPage)(unsafe.Pointer(pPage)).FintKey != 0 {
			if keyCanBeEqual != 0 {
				v1 = libc.BoolInt32((*(*TCellInfo)(unsafe.Pointer(bp))).FnKey > maxKey)
			} else {
				v1 = libc.BoolInt32((*(*TCellInfo)(unsafe.Pointer(bp))).FnKey >= maxKey)
			}
			if v1 != 0 {
				_checkAppendMsg(tls, pCheck, __ccgo_ts+5230, libc.VaList(bp+32, (*(*TCellInfo)(unsafe.Pointer(bp))).FnKey))
			}
			maxKey = (*(*TCellInfo)(unsafe.Pointer(bp))).FnKey
			keyCanBeEqual = 0
		}
		if (*(*TCellInfo)(unsafe.Pointer(bp))).FnPayload > uint32((*(*TCellInfo)(unsafe.Pointer(bp))).FnLocal) {
			nPage = ((*(*TCellInfo)(unsafe.Pointer(bp))).FnPayload - uint32((*(*TCellInfo)(unsafe.Pointer(bp))).FnLocal) + usableSize - 5) / (usableSize - 4)
			pgnoOvfl = _sqlite3Get4byte(tls, unsafe.Pointer(pCell+uintptr(int32((*(*TCellInfo)(unsafe.Pointer(bp))).FnSize)-4)))
			if (*TBtShared)(unsafe.Pointer(pBt)).FautoVacuum != 0 {
				_checkPtrmap(tls, pCheck, pgnoOvfl, uint8(PTRMAP_OVERFLOW1), iPage)
			}
			_checkList(tls, pCheck, 0, pgnoOvfl, nPage)
		}
		if !((*TMemPage)(unsafe.Pointer(pPage)).Fleaf != 0) {
			pgno = int32(_sqlite3Get4byte(tls, unsafe.Pointer(pCell)))
			if (*TBtShared)(unsafe.Pointer(pBt)).FautoVacuum != 0 {
				_checkPtrmap(tls, pCheck, uint32(pgno), uint8(PTRMAP_BTREE), iPage)
			}
			d2 = _checkTreePage(tls, pCheck, uint32(pgno), unsafe.Pointer(&maxKey), maxKey)
			keyCanBeEqual = 0
			if d2 != depth {
				_checkAppendMsg(tls, pCheck, __ccgo_ts+5254, 0)
				depth = d2
			}
		} else {
			_btreeHeapInsert(tls, heap, pc<<int32(16)|(pc+uint32((*(*TCellInfo)(unsafe.Pointer(bp))).FnSize)-1))
		}
		goto _4
	_4:
		;
		i = i - 1
	}
	*(*Ti64)(piMinKey) = maxKey
	(*TIntegrityCk)(unsafe.Pointer(pCheck)).FzPfx = uintptr(0)
	if doCoverageCheck != 0 && (*TIntegrityCk)(unsafe.Pointer(pCheck)).FmxErr > 0 {
		if !((*TMemPage)(unsafe.Pointer(pPage)).Fleaf != 0) {
			heap = (*TIntegrityCk)(unsafe.Pointer(pCheck)).Fheap
			*(*Tu32)(unsafe.Pointer(heap)) = uint32(0)
			i = nCell - 1
			for {
				if !(i >= 0) {
					break
				}
				pc = uint32(int32(*(*Tu8)(unsafe.Pointer(data + uintptr(cellStart+i*2))))<<int32(8) | int32(*(*Tu8)(unsafe.Pointer(data + uintptr(cellStart+i*2) + 1))))
				size = uint32((*(*func(*libc.TLS, uintptr, uintptr) Tu16)(unsafe.Pointer(&struct{ uintptr }{(*TMemPage)(unsafe.Pointer(pPage)).FxCellSize})))(tls, pPage, data+uintptr(pc)))
				_btreeHeapInsert(tls, heap, pc<<int32(16)|(pc+size-1))
				goto _6
			_6:
				;
				i = i - 1
			}
		}
		i = int32(*(*Tu8)(unsafe.Pointer(data + uintptr(hdr+1))))<<8 | int32(*(*Tu8)(unsafe.Pointer(data + uintptr(hdr+1) + 1)))
		for i > 0 {
			size1 = int32(*(*Tu8)(unsafe.Pointer(data + uintptr(i+2))))<<8 | int32(*(*Tu8)(unsafe.Pointer(data + uintptr(i+2) + 1)))
			_btreeHeapInsert(tls, heap, uint32(i)<<int32(16)|uint32(i+size1-int32(1)))
			j = int32(*(*Tu8)(unsafe.Pointer(data + uintptr(i))))<<8 | int32(*(*Tu8)(unsafe.Pointer(data + uintptr(i) + 1)))
			i = j
		}
		nFrag = 0
		prev = contentOffset - 1
		for _btreeHeapPull(tls, heap, unsafe.Pointer(&x)) != 0 {
			if prev&65535 >= x>>int32(16) {
				_checkAppendMsg(tls, pCheck, __ccgo_ts+5279, libc.VaList(bp+32, x>>16, iPage))
				break
			} else {
				nFrag = int32(uint32(nFrag) + (x>>int32(16) - prev&uint32(65535) - uint32(1)))
				prev = x
			}
		}
		nFrag = int32(uint32(nFrag) + (usableSize - prev&uint32(65535) - uint32(1)))
		if *(*Tu32)(unsafe.Pointer(heap)) == 0 && nFrag != int32(*(*Tu8)(unsafe.Pointer(data + uintptr(hdr+7)))) {
			_checkAppendMsg(tls, pCheck, __ccgo_ts+5316, libc.VaList(bp+32, nFrag, int32(*(*Tu8)(unsafe.Pointer(data + uintptr(hdr+7)))), iPage))
		}
	}
	goto end_of_check
end_of_check:
	;
	if !(doCoverageCheck != 0) {
		(*TMemPage)(unsafe.Pointer(pPage)).FisInit = savedIsInit
	}
	_releasePage(tls, pPage)
	(*TIntegrityCk)(unsafe.Pointer(pCheck)).FzPfx = saved_zPfx
	(*TIntegrityCk)(unsafe.Pointer(pCheck)).Fv1 = uint32(saved_v1)
	(*TIntegrityCk)(unsafe.Pointer(pCheck)).Fv2 = saved_v2
	(*TIntegrityCk)(unsafe.Pointer(pCheck)).FnAbove = (*TIntegrityCk)(unsafe.Pointer(pCheck)).FnAbove - 1
	return depth + 1
}

func _copyNodeContent(tls *libc.TLS, pFrom uintptr, pTo uintptr, pRC unsafe.Pointer) {
	var aFrom, aTo, pBt uintptr
	var iData, iFromHdr, iToHdr, rc, v1 int32
	if *(*int32)(pRC) == SQLITE_OK {
		pBt = (*TMemPage)(unsafe.Pointer(pFrom)).FpBt
		aFrom = (*TMemPage)(unsafe.Pointer(pFrom)).FaData
		aTo = (*TMemPage)(unsafe.Pointer(pTo)).FaData
		iFromHdr = int32((*TMemPage)(unsafe.Pointer(pFrom)).FhdrOffset)
		if (*TMemPage)(unsafe.Pointer(pTo)).Fpgno == 1 {
			v1 = int32(100)
		} else {
			v1 = 0
		}
		iToHdr = v1
		iData = int32(*(*Tu8)(unsafe.Pointer(aFrom + uintptr(iFromHdr+5))))<<8 | int32(*(*Tu8)(unsafe.Pointer(aFrom + uintptr(iFromHdr+5) + 1)))
		libc.X__builtin___memcpy_chk(tls, aTo+uintptr(iData), aFrom+uintptr(iData), uint64((*TBtShared)(unsafe.Pointer(pBt)).FusableSize-uint32(iData)), ^t__predefined_size_t(0))
		libc.X__builtin___memcpy_chk(tls, aTo+uintptr(iToHdr), aFrom+uintptr(iFromHdr), uint64(int32((*TMemPage)(unsafe.Pointer(pFrom)).FcellOffset)+int32(2)*int32((*TMemPage)(unsafe.Pointer(pFrom)).FnCell)), ^t__predefined_size_t(0))
		(*TMemPage)(unsafe.Pointer(pTo)).FisInit = uint8(0)
		rc = _btreeInitPage(tls, pTo)
		if rc == SQLITE_OK {
			rc = _btreeComputeFreeSpace(tls, pTo)
		}
		if rc != SQLITE_OK {
			*(*int32)(pRC) = rc
			return
		}
		if (*TBtShared)(unsafe.Pointer(pBt)).FautoVacuum != 0 {
			*(*int32)(pRC) = _setChildPtrmaps(tls, pTo)
		}
	}
}

func _dropCell(tls *libc.TLS, pPage uintptr, idx int32, sz int32, pRC unsafe.Pointer) {
	var data, ptr uintptr
	var hdr, rc int32
	var pc Tu32
	if *(*int32)(pRC) != 0 {
		return
	}
	data = (*TMemPage)(unsafe.Pointer(pPage)).FaData
	ptr = (*TMemPage)(unsafe.Pointer(pPage)).FaCellIdx + uintptr(int32(2)*idx)
	pc = uint32(int32(*(*Tu8)(unsafe.Pointer(ptr)))<<int32(8) | int32(*(*Tu8)(unsafe.Pointer(ptr + 1))))
	hdr = int32((*TMemPage)(unsafe.Pointer(pPage)).FhdrOffset)
	if pc+uint32(sz) > (*TBtShared)(unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FpBt)).FusableSize {
		*(*int32)(pRC) = _sqlite3CorruptError(tls, int32(80467))
		return
	}
	rc = _freeSpace(tls, pPage, int32(pc), sz)
	if rc != 0 {
		*(*int32)(pRC) = rc
		return
	}
	(*TMemPage)(unsafe.Pointer(pPage)).FnCell = (*TMemPage)(unsafe.Pointer(pPage)).FnCell - 1
	if int32((*TMemPage)(unsafe.Pointer(pPage)).FnCell) == 0 {
		*(*[4]byte)(unsafe.Pointer(data + uintptr(hdr+1))) = [4]byte{}
		*(*Tu8)(unsafe.Pointer(data + uintptr(hdr+7))) = uint8(0)
		*(*Tu8)(unsafe.Pointer(data + uintptr(hdr+5))) = uint8((*TBtShared)(unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FpBt)).FusableSize >> int32(8))
		*(*Tu8)(unsafe.Pointer(data + uintptr(hdr+5) + 1)) = uint8((*TBtShared)(unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FpBt)).FusableSize)
		(*TMemPage)(unsafe.Pointer(pPage)).FnFree = int32((*TBtShared)(unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FpBt)).FusableSize - uint32((*TMemPage)(unsafe.Pointer(pPage)).FhdrOffset) - uint32((*TMemPage)(unsafe.Pointer(pPage)).FchildPtrSize) - 8)
	} else {
		libc.X__builtin___memmove_chk(tls, ptr, ptr+2, uint64(int32(2)*(int32((*TMemPage)(unsafe.Pointer(pPage)).FnCell)-idx)), ^t__predefined_size_t(0))
		*(*Tu8)(unsafe.Pointer(data + uintptr(hdr+3))) = uint8(int32((*TMemPage)(unsafe.Pointer(pPage)).FnCell) >> int32(8))
		*(*Tu8)(unsafe.Pointer(data + uintptr(hdr+3) + 1)) = uint8((*TMemPage)(unsafe.Pointer(pPage)).FnCell)
		*(*int32)(unsafe.Pointer(pPage + 20)) += int32(2)
	}
}

func _editPage(tls *libc.TLS, pPg uintptr, iOld int32, iNew int32, nNew int32, pCArray unsafe.Pointer) (r int32) {
	var aData, pBegin, pCellptr, pData uintptr
	var hdr, i, iCell, iNewEnd, iOldEnd, nAdd, nCell, nShift, nTail, v1 int32
	aData = (*TMemPage)(unsafe.Pointer(pPg)).FaData
	hdr = int32((*TMemPage)(unsafe.Pointer(pPg)).FhdrOffset)
	pBegin = (*TMemPage)(unsafe.Pointer(pPg)).FaCellIdx + uintptr(nNew*2)
	nCell = int32((*TMemPage)(unsafe.Pointer(pPg)).FnCell)
	iOldEnd = iOld + int32((*TMemPage)(unsafe.Pointer(pPg)).FnCell) + int32((*TMemPage)(unsafe.Pointer(pPg)).FnOverflow)
	iNewEnd = iNew + nNew
	if iOld < iNew {
		nShift = _pageFreeArray(tls, pPg, iOld, iNew-iOld, pCArray)
		if nShift > nCell {
			return _sqlite3CorruptError(tls, int32(81077))
		}
		libc.X__builtin___memmove_chk(tls, (*TMemPage)(unsafe.Pointer(pPg)).FaCellIdx, (*TMemPage)(unsafe.Pointer(pPg)).FaCellIdx+uintptr(nShift*2), uint64(nCell*2), ^t__predefined_size_t(0))
		nCell = nCell - nShift
	}
	if iNewEnd < iOldEnd {
		nTail = _pageFreeArray(tls, pPg, iNewEnd, iOldEnd-iNewEnd, pCArray)
		nCell = nCell - nTail
	}
	pData = aData + uintptr(int32(*(*Tu8)(unsafe.Pointer(aData + uintptr(hdr+5))))<<int32(8)|int32(*(*Tu8)(unsafe.Pointer(aData + uintptr(hdr+5) + 1))))
	if pData < pBegin {
		goto editpage_fail
	}
	if pData > (*TMemPage)(unsafe.Pointer(pPg)).FaDataEnd {
		goto editpage_fail
	}
	if iNew < iOld {
		if nNew < iOld-iNew {
			v1 = nNew
		} else {
			v1 = iOld - iNew
		}
		nAdd = v1
		pCellptr = (*TMemPage)(unsafe.Pointer(pPg)).FaCellIdx
		libc.X__builtin___memmove_chk(tls, pCellptr+uintptr(nAdd*2), pCellptr, uint64(nCell*2), ^t__predefined_size_t(0))
		if _pageInsertArray(tls, pPg, pBegin, unsafe.Pointer(&pData), pCellptr, iNew, nAdd, pCArray) != 0 {
			goto editpage_fail
		}
		nCell = nCell + nAdd
	}
	i = 0
	for {
		if !(i < int32((*TMemPage)(unsafe.Pointer(pPg)).FnOverflow)) {
			break
		}
		iCell = iOld + int32(*(*Tu16)(unsafe.Pointer(pPg + 28 + uintptr(i)*2))) - iNew
		if iCell >= 0 && iCell < nNew {
			pCellptr = (*TMemPage)(unsafe.Pointer(pPg)).FaCellIdx + uintptr(iCell*2)
			if nCell > iCell {
				libc.X__builtin___memmove_chk(tls, pCellptr+2, pCellptr, uint64((nCell-iCell)*2), ^t__predefined_size_t(0))
			}
			nCell = nCell + 1
			_cachedCellSize(tls, pCArray, iCell+iNew)
			if _pageInsertArray(tls, pPg, pBegin, unsafe.Pointer(&pData), pCellptr, iCell+iNew, int32(1), pCArray) != 0 {
				goto editpage_fail
			}
		}
		goto _2
	_2:
		;
		i = i + 1
	}
	pCellptr = (*TMemPage)(unsafe.Pointer(pPg)).FaCellIdx + uintptr(nCell*2)
	if _pageInsertArray(tls, pPg, pBegin, unsafe.Pointer(&pData), pCellptr, iNew+nCell, nNew-nCell, pCArray) != 0 {
		goto editpage_fail
	}
	(*TMemPage)(unsafe.Pointer(pPg)).FnCell = uint16(nNew)
	(*TMemPage)(unsafe.Pointer(pPg)).FnOverflow = uint8(0)
	*(*Tu8)(unsafe.Pointer(aData + uintptr(hdr+3))) = uint8(int32((*TMemPage)(unsafe.Pointer(pPg)).FnCell) >> int32(8))
	*(*Tu8)(unsafe.Pointer(aData + uintptr(hdr+3) + 1)) = uint8((*TMemPage)(unsafe.Pointer(pPg)).FnCell)
	*(*Tu8)(unsafe.Pointer(aData + uintptr(hdr+5))) = uint8((int64(pData) - int64(aData)) >> int32(8))
	*(*Tu8)(unsafe.Pointer(aData + uintptr(hdr+5) + 1)) = uint8(int64(pData) - int64(aData))
	return SQLITE_OK
	goto editpage_fail
editpage_fail:
	;
	if nNew < 1 {
		return _sqlite3CorruptError(tls, int32(81155))
	}
	_populateCellCache(tls, pCArray, iNew, nNew)
	return _rebuildPage(tls, pCArray, iNew, nNew, pPg)
}

func _fillInCell(tls *libc.TLS, pPage uintptr, pCell uintptr, pX unsafe.Pointer, pnSize unsafe.Pointer) (r int32) {
	var eType Tu8
	var mn, n, nHeader, nPayload, nSrc, rc, spaceLeft, v1 int32
	var pBt, pOvfl, pPayload, pPrior, pSrc, pToRelease uintptr
	var pgnoOvfl, pgnoPtrmap TPgno
	nHeader = int32((*TMemPage)(unsafe.Pointer(pPage)).FchildPtrSize)
	if (*TMemPage)(unsafe.Pointer(pPage)).FintKey != 0 {
		nPayload = *(*int32)(unsafe.Add(pX, 36)) + *(*int32)(unsafe.Add(pX, 40))
		pSrc = *(*uintptr)(unsafe.Add(pX, 16))
		nSrc = *(*int32)(unsafe.Add(pX, 36))
		if uint32(nPayload) < uint32(128) {
			*(*uint8)(unsafe.Pointer(pCell + uintptr(nHeader))) = uint8(nPayload)
			v1 = int32(1)
		} else {
			v1 = _sqlite3PutVarint(tls, unsafe.Pointer(pCell+uintptr(nHeader)), uint64(nPayload))
		}
		nHeader = nHeader + int32(uint8(v1))
		nHeader = nHeader + _sqlite3PutVarint(tls, unsafe.Pointer(pCell+uintptr(nHeader)), *(*Tu64)(unsafe.Add(pX, 8)))
	} else {
		v1 = int32(*(*Tsqlite3_int64)(unsafe.Add(pX, 8)))
		nPayload = v1
		nSrc = v1
		pSrc = *(*uintptr)(pX)
		if uint32(nPayload) < uint32(128) {
			*(*uint8)(unsafe.Pointer(pCell + uintptr(nHeader))) = uint8(nPayload)
			v1 = int32(1)
		} else {
			v1 = _sqlite3PutVarint(tls, unsafe.Pointer(pCell+uintptr(nHeader)), uint64(nPayload))
		}
		nHeader = nHeader + int32(uint8(v1))
	}
	pPayload = pCell + uintptr(nHeader)
	if nPayload <= int32((*TMemPage)(unsafe.Pointer(pPage)).FmaxLocal) {
		n = nHeader + nPayload
		if n < 4 {
			n = int32(4)
			*(*uint8)(unsafe.Pointer(pPayload + uintptr(nPayload))) = uint8(0)
		}
		*(*int32)(pnSize) = n
		libc.X__builtin___memcpy_chk(tls, pPayload, pSrc, uint64(nSrc), ^t__predefined_size_t(0))
		libc.X__builtin___memset_chk(tls, pPayload+uintptr(nSrc), 0, uint64(nPayload-nSrc), ^t__predefined_size_t(0))
		return SQLITE_OK
	}
	mn = int32((*TMemPage)(unsafe.Pointer(pPage)).FminLocal)
	n = int32(uint32(mn) + uint32(nPayload-mn)%((*TBtShared)(unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FpBt)).FusableSize-4))
	if n > int32((*TMemPage)(unsafe.Pointer(pPage)).FmaxLocal) {
		n = mn
	}
	spaceLeft = n
	*(*int32)(pnSize) = n + nHeader + 4
	pPrior = pCell + uintptr(nHeader+n)
	pToRelease = uintptr(0)
	pgnoOvfl = uint32(0)
	pBt = (*TMemPage)(unsafe.Pointer(pPage)).FpBt
	for int32(1) != 0 {
		n = nPayload
		if n > spaceLeft {
			n = spaceLeft
		}
		if nSrc >= n {
			libc.X__builtin___memcpy_chk(tls, pPayload, pSrc, uint64(n), ^t__predefined_size_t(0))
		} else {
			if nSrc > 0 {
				n = nSrc
				libc.X__builtin___memcpy_chk(tls, pPayload, pSrc, uint64(n), ^t__predefined_size_t(0))
			} else {
				libc.X__builtin___memset_chk(tls, pPayload, 0, uint64(n), ^t__predefined_size_t(0))
			}
		}
		nPayload = nPayload - n
		if nPayload <= 0 {
			break
		}
		pPayload = pPayload + uintptr(n)
		pSrc = pSrc + uintptr(n)
		nSrc = nSrc - n
		spaceLeft = spaceLeft - n
		if spaceLeft == 0 {
			pOvfl = uintptr(0)
			pgnoPtrmap = pgnoOvfl
			if (*TBtShared)(unsafe.Pointer(pBt)).FautoVacuum != 0 {
				for cond := true; cond; cond = _ptrmapPageno(tls, pBt, pgnoOvfl) == pgnoOvfl || pgnoOvfl == uint32(_sqlite3PendingByte)/(*TBtShared)(unsafe.Pointer(pBt)).FpageSize+uint32(1) {
					pgnoOvfl = pgnoOvfl + 1
				}
			}
			rc = _allocateBtreePage(tls, pBt, unsafe.Pointer(&pOvfl), unsafe.Pointer(&pgnoOvfl), pgnoOvfl, uint8(0))
			if (*TBtShared)(unsafe.Pointer(pBt)).FautoVacuum != 0 && rc == SQLITE_OK {
				if pgnoPtrmap != 0 {
					v1 = int32(PTRMAP_OVERFLOW2)
				} else {
					v1 = int32(PTRMAP_OVERFLOW1)
				}
				eType = uint8(v1)
				_ptrmapPut(tls, pBt, pgnoOvfl, eType, pgnoPtrmap, unsafe.Pointer(&rc))
				if rc != 0 {
					_releasePage(tls, pOvfl)
				}
			}
			if rc != 0 {
				_releasePage(tls, pToRelease)
				return rc
			}
			_sqlite3Put4byte(tls, unsafe.Pointer(pPrior), pgnoOvfl)
			_releasePage(tls, pToRelease)
			pToRelease = pOvfl
			pPrior = (*TMemPage)(unsafe.Pointer(pOvfl)).FaData
			_sqlite3Put4byte(tls, unsafe.Pointer(pPrior), uint32(0))
			pPayload = (*TMemPage)(unsafe.Pointer(pOvfl)).FaData + 4
			spaceLeft = int32((*TBtShared)(unsafe.Pointer(pBt)).FusableSize - 4)
		}
	}
	_releasePage(tls, pToRelease)
	return SQLITE_OK
}

func _insertCell(tls *libc.TLS, pPage uintptr, i int32, pCell uintptr, sz int32, pTemp uintptr, iChild TPgno) (r int32) {
	var data, pIns, v2 uintptr
	var idx, j, rc, rc2 int32
	var v1 Tu8
	idx = 0
	if (*TMemPage)(unsafe.Pointer(pPage)).FnOverflow != 0 || sz+2 > (*TMemPage)(unsafe.Pointer(pPage)).FnFree {
		if pTemp != 0 {
			libc.X__builtin___memcpy_chk(tls, pTemp, pCell, uint64(sz), ^t__predefined_size_t(0))
			pCell = pTemp
		}
		_sqlite3Put4byte(tls, unsafe.Pointer(pCell), iChild)
		v2 = pPage + 12
		v1 = *(*Tu8)(unsafe.Pointer(v2))
		*(*Tu8)(unsafe.Pointer(v2)) = *(*Tu8)(unsafe.Pointer(v2)) + 1
		j = int32(v1)
		*(*uintptr)(unsafe.Pointer(pPage + 40 + uintptr(j)*8)) = pCell
		*(*Tu16)(unsafe.Pointer(pPage + 28 + uintptr(j)*2)) = uint16(i)
	} else {
		rc = _sqlite3PagerWrite(tls, (*TMemPage)(unsafe.Pointer(pPage)).FpDbPage)
		if rc != SQLITE_OK {
			return rc
		}
		data = (*TMemPage)(unsafe.Pointer(pPage)).FaData
		rc = _allocateSpace(tls, pPage, sz, unsafe.Pointer(&idx))
		if rc != 0 {
			return rc
		}
		*(*int32)(unsafe.Pointer(pPage + 20)) -= int32(uint16(int32(2) + sz))
		libc.X__builtin___memcpy_chk(tls, data+uintptr(idx+4), pCell+4, uint64(sz-4), ^t__predefined_size_t(0))
		_sqlite3Put4byte(tls, unsafe.Pointer(data+uintptr(idx)), iChild)
		pIns = (*TMemPage)(unsafe.Pointer(pPage)).FaCellIdx + uintptr(i*2)
		libc.X__builtin___memmove_chk(tls, pIns+2, pIns, uint64(int32(2)*(int32((*TMemPage)(unsafe.Pointer(pPage)).FnCell)-i)), ^t__predefined_size_t(0))
		*(*Tu8)(unsafe.Pointer(pIns)) = uint8(idx >> int32(8))
		*(*Tu8)(unsafe.Pointer(pIns + 1)) = uint8(idx)
		(*TMemPage)(unsafe.Pointer(pPage)).FnCell = (*TMemPage)(unsafe.Pointer(pPage)).FnCell + 1
		v2 = data + uintptr(int32((*TMemPage)(unsafe.Pointer(pPage)).FhdrOffset)+4)
		*(*Tu8)(unsafe.Pointer(v2)) = *(*Tu8)(unsafe.Pointer(v2)) + 1
		v1 = *(*Tu8)(unsafe.Pointer(v2))
		if int32(v1) == 0 {
			*(*Tu8)(unsafe.Pointer(data + uintptr(int32((*TMemPage)(unsafe.Pointer(pPage)).FhdrOffset)+3))) = *(*Tu8)(unsafe.Pointer(data + uintptr(int32((*TMemPage)(unsafe.Pointer(pPage)).FhdrOffset)+3))) + 1
		}
		if (*TBtShared)(unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FpBt)).FautoVacuum != 0 {
			rc2 = SQLITE_OK
			_ptrmapPutOvflPtr(tls, pPage, pPage, pCell, unsafe.Pointer(&rc2))
			if rc2 != 0 {
				return rc2
			}
		}
	}
	return SQLITE_OK
}

func _insertCellFast(tls *libc.TLS, pPage uintptr, i int32, pCell uintptr, sz int32) (r int32) {
	var data, pIns, v2 uintptr
	var idx, j, rc, rc2 int32
	var v1 Tu8
	idx = 0
	if sz+2 > (*TMemPage)(unsafe.Pointer(pPage)).FnFree {
		v2 = pPage + 12
		v1 = *(*Tu8)(unsafe.Pointer(v2))
		*(*Tu8)(unsafe.Pointer(v2)) = *(*Tu8)(unsafe.Pointer(v2)) + 1
		j = int32(v1)
		*(*uintptr)(unsafe.Pointer(pPage + 40 + uintptr(j)*8)) = pCell
		*(*Tu16)(unsafe.Pointer(pPage + 28 + uintptr(j)*2)) = uint16(i)
	} else {
		rc = _sqlite3PagerWrite(tls, (*TMemPage)(unsafe.Pointer(pPage)).FpDbPage)
		if rc != SQLITE_OK {
			return rc
		}
		data = (*TMemPage)(unsafe.Pointer(pPage)).FaData
		rc = _allocateSpace(tls, pPage, sz, unsafe.Pointer(&idx))
		if rc != 0 {
			return rc
		}
		*(*int32)(unsafe.Pointer(pPage + 20)) -= int32(uint16(int32(2) + sz))
		libc.X__builtin___memcpy_chk(tls, data+uintptr(idx), pCell, uint64(sz), ^t__predefined_size_t(0))
		pIns = (*TMemPage)(unsafe.Pointer(pPage)).FaCellIdx + uintptr(i*2)
		libc.X__builtin___memmove_chk(tls, pIns+2, pIns, uint64(int32(2)*(int32((*TMemPage)(unsafe.Pointer(pPage)).FnCell)-i)), ^t__predefined_size_t(0))
		*(*Tu8)(unsafe.Pointer(pIns)) = uint8(idx >> int32(8))
		*(*Tu8)(unsafe.Pointer(pIns + 1)) = uint8(idx)
		(*TMemPage)(unsafe.Pointer(pPage)).FnCell = (*TMemPage)(unsafe.Pointer(pPage)).FnCell + 1
		v2 = data + uintptr(int32((*TMemPage)(unsafe.Pointer(pPage)).FhdrOffset)+4)
		*(*Tu8)(unsafe.Pointer(v2)) = *(*Tu8)(unsafe.Pointer(v2)) + 1
		v1 = *(*Tu8)(unsafe.Pointer(v2))
		if int32(v1) == 0 {
			*(*Tu8)(unsafe.Pointer(data + uintptr(int32((*TMemPage)(unsafe.Pointer(pPage)).FhdrOffset)+3))) = *(*Tu8)(unsafe.Pointer(data + uintptr(int32((*TMemPage)(unsafe.Pointer(pPage)).FhdrOffset)+3))) + 1
		}
		if (*TBtShared)(unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FpBt)).FautoVacuum != 0 {
			rc2 = SQLITE_OK
			_ptrmapPutOvflPtr(tls, pPage, pPage, pCell, unsafe.Pointer(&rc2))
			if rc2 != 0 {
				return rc2
			}
		}
	}
	return SQLITE_OK
}

func _pageFindSlot(tls *libc.TLS, pPg uintptr, nByte int32, pRc unsafe.Pointer) (r uintptr) {
	var aData, pTmp, v2 uintptr
	var hdr, iAddr, maxPC, pc, size, x, v1 int32
	hdr = int32((*TMemPage)(unsafe.Pointer(pPg)).FhdrOffset)
	aData = (*TMemPage)(unsafe.Pointer(pPg)).FaData
	iAddr = hdr + 1
	pTmp = aData + uintptr(iAddr)
	pc = int32(*(*Tu8)(unsafe.Pointer(pTmp)))<<8 | int32(*(*Tu8)(unsafe.Pointer(pTmp + 1)))
	maxPC = int32((*TBtShared)(unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPg)).FpBt)).FusableSize - uint32(nByte))
	for pc <= maxPC {
		pTmp = aData + uintptr(pc+2)
		size = int32(*(*Tu8)(unsafe.Pointer(pTmp)))<<8 | int32(*(*Tu8)(unsafe.Pointer(pTmp + 1)))
		v1 = size - nByte
		x = v1
		if v1 >= 0 {
			if x < 4 {
				if int32(*(*Tu8)(unsafe.Pointer(aData + uintptr(hdr+7)))) > 57 {
					return uintptr(0)
				}
				libc.X__builtin___memcpy_chk(tls, aData+uintptr(iAddr), aData+uintptr(pc), uint64(2), ^t__predefined_size_t(0))
				v2 = aData + uintptr(hdr+7)
				*(*Tu8)(unsafe.Pointer(v2)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v2))) + int32(uint8(x)))
				return aData + uintptr(pc)
			} else {
				if x+pc > maxPC {
					*(*int32)(pRc) = _sqlite3CorruptError(tls, int32(74952))
					return uintptr(0)
				} else {
					*(*Tu8)(unsafe.Pointer(aData + uintptr(pc+2))) = uint8(x >> int32(8))
					*(*Tu8)(unsafe.Pointer(aData + uintptr(pc+2) + 1)) = uint8(x)
				}
			}
			return aData + uintptr(pc+x)
		}
		iAddr = pc
		pTmp = aData + uintptr(pc)
		pc = int32(*(*Tu8)(unsafe.Pointer(pTmp)))<<8 | int32(*(*Tu8)(unsafe.Pointer(pTmp + 1)))
		if pc <= iAddr {
			if pc != 0 {
				*(*int32)(pRc) = _sqlite3CorruptError(tls, int32(74967))
			}
			return uintptr(0)
		}
	}
	if pc > maxPC+nByte-4 {
		*(*int32)(pRc) = _sqlite3CorruptError(tls, int32(74974))
	}
	return uintptr(0)
}

func _pageInsertArray(tls *libc.TLS, pPg uintptr, pBegin uintptr, ppData unsafe.Pointer, pCellptr uintptr, iFirst int32, nCell int32, pCArray unsafe.Pointer) (r int32) {
	var aData, pData, pEnd, pSlot, v2 uintptr
	var i, iEnd, k, rc, sz int32
	var v3 bool
	i = iFirst
	aData = (*TMemPage)(unsafe.Pointer(pPg)).FaData
	pData = *(*uintptr)(ppData)
	iEnd = iFirst + nCell
	if iEnd <= iFirst {
		return 0
	}
	k = 0
	for {
		if !(*(*int32)(unsafe.Add(unsafe.Add(pCArray, 80), uintptr(k)*4)) <= i) {
			break
		}
		goto _1
	_1:
		;
		k = k + 1
	}
	pEnd = *(*uintptr)(unsafe.Add(unsafe.Add(pCArray, 32), uintptr(k)*8))
	for int32(1) != 0 {
		sz = int32(*(*Tu16)(unsafe.Pointer(*(*uintptr)(unsafe.Add(pCArray, 24)) + uintptr(i)*2)))
		if v3 = int32(*(*Tu8)(unsafe.Pointer(aData + 1))) == 0 && int32(*(*Tu8)(unsafe.Pointer(aData + 2))) == 0; !v3 {
			v2 = _pageFindSlot(tls, pPg, sz, unsafe.Pointer(&rc))
			pSlot = v2
		}
		if v3 || v2 == 0 {
			if int64(pData)-int64(pBegin) < int64(sz) {
				return int32(1)
			}
			pData = pData - uintptr(sz)
			pSlot = pData
		}
		if uint64(*(*uintptr)(unsafe.Pointer(*(*uintptr)(unsafe.Add(pCArray, 16)) + uintptr(i)*8))+uintptr(sz)) > uint64(pEnd) && uint64(*(*uintptr)(unsafe.Pointer(*(*uintptr)(unsafe.Add(pCArray, 16)) + uintptr(i)*8))) < uint64(pEnd) {
			_sqlite3CorruptError(tls, int32(80955))
			return int32(1)
		}
		libc.X__builtin___memmove_chk(tls, pSlot, *(*uintptr)(unsafe.Pointer(*(*uintptr)(unsafe.Add(pCArray, 16)) + uintptr(i)*8)), uint64(sz), ^t__predefined_size_t(0))
		*(*Tu8)(unsafe.Pointer(pCellptr)) = uint8((int64(pSlot) - int64(aData)) >> int32(8))
		*(*Tu8)(unsafe.Pointer(pCellptr + 1)) = uint8(int64(pSlot) - int64(aData))
		pCellptr = pCellptr + 2
		i = i + 1
		if i >= iEnd {
			break
		}
		if *(*int32)(unsafe.Add(unsafe.Add(pCArray, 80), uintptr(k)*4)) <= i {
			k = k + 1
			pEnd = *(*uintptr)(unsafe.Add(unsafe.Add(pCArray, 32), uintptr(k)*8))
		}
	}
	*(*uintptr)(ppData) = pData
	return 0
}

func _rebuildPage(tls *libc.TLS, pCArray unsafe.Pointer, iFirst int32, nCell int32, pPg uintptr) (r int32) {
	var aData, pCell, pCellptr, pData, pEnd, pSrcEnd, pTmp uintptr
	var hdr, i, iEnd, k, usableSize int32
	var j Tu32
	var sz Tu16
	hdr = int32((*TMemPage)(unsafe.Pointer(pPg)).FhdrOffset)
	aData = (*TMemPage)(unsafe.Pointer(pPg)).FaData
	usableSize = int32((*TBtShared)(unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPg)).FpBt)).FusableSize)
	pEnd = aData + uintptr(usableSize)
	i = iFirst
	iEnd = i + nCell
	pCellptr = (*TMemPage)(unsafe.Pointer(pPg)).FaCellIdx
	pTmp = _sqlite3PagerTempSpace(tls, (*TBtShared)(unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPg)).FpBt)).FpPager)
	j = uint32(int32(*(*Tu8)(unsafe.Pointer(aData + uintptr(hdr+5))))<<int32(8) | int32(*(*Tu8)(unsafe.Pointer(aData + uintptr(hdr+5) + 1))))
	if j > uint32(usableSize) {
		j = uint32(0)
	}
	libc.X__builtin___memcpy_chk(tls, pTmp+uintptr(j), aData+uintptr(j), uint64(uint32(usableSize)-j), ^t__predefined_size_t(0))
	k = 0
	for {
		if !(*(*int32)(unsafe.Add(unsafe.Add(pCArray, 80), uintptr(k)*4)) <= i) {
			break
		}
		goto _1
	_1:
		;
		k = k + 1
	}
	pSrcEnd = *(*uintptr)(unsafe.Add(unsafe.Add(pCArray, 32), uintptr(k)*8))
	pData = pEnd
	for int32(1) != 0 {
		pCell = *(*uintptr)(unsafe.Pointer(*(*uintptr)(unsafe.Add(pCArray, 16)) + uintptr(i)*8))
		sz = *(*Tu16)(unsafe.Pointer(*(*uintptr)(unsafe.Add(pCArray, 24)) + uintptr(i)*2))
		if uint64(pCell) >= uint64(aData+uintptr(j)) && uint64(pCell) < uint64(pEnd) {
			if uint64(pCell+uintptr(sz)) > uint64(pEnd) {
				return _sqlite3CorruptError(tls, int32(80857))
			}
			pCell = pTmp + uintptr(int64(pCell)-int64(aData))
		} else {
			if uint64(pCell+uintptr(sz)) > uint64(pSrcEnd) && uint64(pCell) < uint64(pSrcEnd) {
				return _sqlite3CorruptError(tls, int32(80862))
			}
		}
		pData = pData - uintptr(sz)
		*(*Tu8)(unsafe.Pointer(pCellptr)) = uint8((int64(pData) - int64(aData)) >> int32(8))
		*(*Tu8)(unsafe.Pointer(pCellptr + 1)) = uint8(int64(pData) - int64(aData))
		pCellptr = pCellptr + 2
		if pData < pCellptr {
			return _sqlite3CorruptError(tls, int32(80868))
		}
		libc.X__builtin___memmove_chk(tls, pData, pCell, uint64(sz), ^t__predefined_size_t(0))
		i = i + 1
		if i >= iEnd {
			break
		}
		if *(*int32)(unsafe.Add(unsafe.Add(pCArray, 80), uintptr(k)*4)) <= i {
			k = k + 1
			pSrcEnd = *(*uintptr)(unsafe.Add(unsafe.Add(pCArray, 32), uintptr(k)*8))
		}
	}
	(*TMemPage)(unsafe.Pointer(pPg)).FnCell = uint16(nCell)
	(*TMemPage)(unsafe.Pointer(pPg)).FnOverflow = uint8(0)
	*(*Tu8)(unsafe.Pointer(aData + uintptr(hdr+1))) = uint8(0)
	*(*Tu8)(unsafe.Pointer(aData + uintptr(hdr+1) + 1)) = uint8(0)
	*(*Tu8)(unsafe.Pointer(aData + uintptr(hdr+3))) = uint8(int32((*TMemPage)(unsafe.Pointer(pPg)).FnCell) >> int32(8))
	*(*Tu8)(unsafe.Pointer(aData + uintptr(hdr+3) + 1)) = uint8((*TMemPage)(unsafe.Pointer(pPg)).FnCell)
	*(*Tu8)(unsafe.Pointer(aData + uintptr(hdr+5))) = uint8((int64(pData) - int64(aData)) >> int32(8))
	*(*Tu8)(unsafe.Pointer(aData + uintptr(hdr+5) + 1)) = uint8(int64(pData) - int64(aData))
	*(*Tu8)(unsafe.Pointer(aData + uintptr(hdr+7))) = uint8(0x00)
	return SQLITE_OK
}

func _sqlite3BtreeIndexMoveto(tls *libc.TLS, pCur uintptr, pIdxKey uintptr, pRes unsafe.Pointer) (r int32) {
	var c, c1, idx, lwr, nCell, nOverrun, rc, upr, v1 int32
	var chldPg TPgno
	var pCell, pCellBody, pCellKey, pPage, v3 uintptr
	var xRecordCompare TRecordCompare
	var v10 Ti8
	var v2 bool
	xRecordCompare = _sqlite3VdbeFindCompare(tls, pIdxKey)
	(*TUnpackedRecord)(unsafe.Pointer(pIdxKey)).FerrCode = uint8(0)
	if int32((*TBtCursor)(unsafe.Pointer(pCur)).FeState) == CURSOR_VALID && (*TMemPage)(unsafe.Pointer((*TBtCursor)(unsafe.Pointer(pCur)).FpPage)).Fleaf != 0 && _cursorOnLastPage(tls, pCur) != 0 {
		if v2 = int32((*TBtCursor)(unsafe.Pointer(pCur)).Fix) == int32((*TMemPage)(unsafe.Pointer((*TBtCursor)(unsafe.Pointer(pCur)).FpPage)).FnCell)-1; v2 {
			v1 = _indexCellCompare(tls, (*TBtCursor)(unsafe.Pointer(pCur)).FpPage, int32((*TBtCursor)(unsafe.Pointer(pCur)).Fix), pIdxKey, xRecordCompare)
			c = v1
		}
		if v2 && v1 <= 0 && int32((*TUnpackedRecord)(unsafe.Pointer(pIdxKey)).FerrCode) == SQLITE_OK {
			*(*int32)(pRes) = c
			return SQLITE_OK
		}
		if int32((*TBtCursor)(unsafe.Pointer(pCur)).FiPage) > 0 && _indexCellCompare(tls, (*TBtCursor)(unsafe.Pointer(pCur)).FpPage, 0, pIdxKey, xRecordCompare) <= 0 && int32((*TUnpackedRecord)(unsafe.Pointer(pIdxKey)).FerrCode) == SQLITE_OK {
			v3 = pCur + 1
			*(*Tu8)(unsafe.Pointer(v3)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v3))) & int32(-13))
			if !((*TMemPage)(unsafe.Pointer((*TBtCursor)(unsafe.Pointer(pCur)).FpPage)).FisInit != 0) {
				return _sqlite3CorruptError(tls, int32(79268))
			}
			goto bypass_moveto_root
		}
		(*TUnpackedRecord)(unsafe.Pointer(pIdxKey)).FerrCode = uint8(SQLITE_OK)
	}
	rc = _moveToRoot(tls, pCur)
	if rc != 0 {
		if rc == 16 {
			*(*int32)(pRes) = -int32(1)
			return SQLITE_OK
		}
		return rc
	}
	goto bypass_moveto_root
bypass_moveto_root:
	;
	for {
		pPage = (*TBtCursor)(unsafe.Pointer(pCur)).FpPage
		lwr = 0
		upr = int32((*TMemPage)(unsafe.Pointer(pPage)).FnCell) - 1
		idx = upr >> 1
		for {
			pCell = (*TMemPage)(unsafe.Pointer(pPage)).FaDataOfst + uintptr(int32((*TMemPage)(unsafe.Pointer(pPage)).FmaskPage)&(int32(*(*Tu8)(unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FaCellIdx + uintptr(int32(2)*idx))))<<int32(8)|int32(*(*Tu8)(unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FaCellIdx + uintptr(int32(2)*idx) + 1)))))
			nCell = int32(*(*Tu8)(unsafe.Pointer(pCell)))
			if nCell <= int32((*TMemPage)(unsafe.Pointer(pPage)).Fmax1bytePayload) {
				if pCell+uintptr(nCell) >= (*TMemPage)(unsafe.Pointer(pPage)).FaDataEnd {
					rc = _sqlite3CorruptError(tls, int32(79327))
					goto moveto_index_finish
				}
				c1 = (*(*func(*libc.TLS, int32, uintptr, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{xRecordCompare})))(tls, nCell, pCell+1, pIdxKey)
			} else {
				if v2 = !(int32(*(*Tu8)(unsafe.Pointer(pCell + 1)))&int32(128) != 0); v2 {
					v1 = nCell&int32(127)<<int32(7) + int32(*(*Tu8)(unsafe.Pointer(pCell + 1)))
					nCell = v1
				}
				if v2 && v1 <= int32((*TMemPage)(unsafe.Pointer(pPage)).FmaxLocal) && pCell+uintptr(nCell) < (*TMemPage)(unsafe.Pointer(pPage)).FaDataEnd {
					c1 = (*(*func(*libc.TLS, int32, uintptr, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{xRecordCompare})))(tls, nCell, pCell+2, pIdxKey)
				} else {
					pCellBody = pCell - uintptr((*TMemPage)(unsafe.Pointer(pPage)).FchildPtrSize)
					nOverrun = int32(18)
					(*(*func(*libc.TLS, uintptr, uintptr, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TMemPage)(unsafe.Pointer(pPage)).FxParseCell})))(tls, pPage, pCellBody, pCur+48)
					nCell = int32((*TBtCursor)(unsafe.Pointer(pCur)).Finfo.FnKey)
					if nCell < 2 || uint32(nCell)/(*TBtShared)(unsafe.Pointer((*TBtCursor)(unsafe.Pointer(pCur)).FpBt)).FusableSize > (*TBtShared)(unsafe.Pointer((*TBtCursor)(unsafe.Pointer(pCur)).FpBt)).FnPage {
						rc = _sqlite3CorruptError(tls, int32(79358))
						goto moveto_index_finish
					}
					pCellKey = _sqlite3Malloc(tls, uint64(nCell)+uint64(nOverrun))
					if pCellKey == 0 {
						rc = int32(SQLITE_NOMEM)
						goto moveto_index_finish
					}
					(*TBtCursor)(unsafe.Pointer(pCur)).Fix = uint16(idx)
					rc = _accessPayload(tls, pCur, uint32(0), uint32(nCell), pCellKey, 0)
					libc.X__builtin___memset_chk(tls, pCellKey+uintptr(nCell), 0, uint64(nOverrun), ^t__predefined_size_t(0))
					v3 = pCur + 1
					*(*Tu8)(unsafe.Pointer(v3)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v3))) & int32(-5))
					if rc != 0 {
						Xsqlite3_free(tls, pCellKey)
						goto moveto_index_finish
					}
					c1 = _sqlite3VdbeRecordCompare(tls, nCell, pCellKey, pIdxKey)
					Xsqlite3_free(tls, pCellKey)
				}
			}
			if c1 < 0 {
				lwr = idx + 1
			} else {
				if c1 > 0 {
					upr = idx - 1
				} else {
					*(*int32)(pRes) = 0
					rc = SQLITE_OK
					(*TBtCursor)(unsafe.Pointer(pCur)).Fix = uint16(idx)
					if (*TUnpackedRecord)(unsafe.Pointer(pIdxKey)).FerrCode != 0 {
						rc = _sqlite3CorruptError(tls, int32(79390))
					}
					goto moveto_index_finish
				}
			}
			if lwr > upr {
				break
			}
			idx = (lwr + upr) >> 1
			goto _5
		_5:
		}
		if (*TMemPage)(unsafe.Pointer(pPage)).Fleaf != 0 {
			(*TBtCursor)(unsafe.Pointer(pCur)).Fix = uint16(idx)
			*(*int32)(pRes) = c1
			rc = SQLITE_OK
			goto moveto_index_finish
		}
		if lwr >= int32((*TMemPage)(unsafe.Pointer(pPage)).FnCell) {
			chldPg = _sqlite3Get4byte(tls, unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FaData+uintptr(int32((*TMemPage)(unsafe.Pointer(pPage)).FhdrOffset)+8)))
		} else {
			chldPg = _sqlite3Get4byte(tls, unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FaData+uintptr(int32((*TMemPage)(unsafe.Pointer(pPage)).FmaskPage)&(int32(*(*Tu8)(unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FaCellIdx + uintptr(int32(2)*lwr))))<<int32(8)|int32(*(*Tu8)(unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FaCellIdx + uintptr(int32(2)*lwr) + 1)))))))
		}
		(*TBtCursor)(unsafe.Pointer(pCur)).Finfo.FnSize = uint16(0)
		v3 = pCur + 1
		*(*Tu8)(unsafe.Pointer(v3)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v3))) & int32(-7))
		if int32((*TBtCursor)(unsafe.Pointer(pCur)).FiPage) >= int32(19) {
			return _sqlite3CorruptError(tls, int32(79421))
		}
		*(*Tu16)(unsafe.Pointer(pCur + 88 + uintptr((*TBtCursor)(unsafe.Pointer(pCur)).FiPage)*2)) = uint16(lwr)
		*(*uintptr)(unsafe.Pointer(pCur + 144 + uintptr((*TBtCursor)(unsafe.Pointer(pCur)).FiPage)*8)) = (*TBtCursor)(unsafe.Pointer(pCur)).FpPage
		(*TBtCursor)(unsafe.Pointer(pCur)).Fix = uint16(0)
		(*TBtCursor)(unsafe.Pointer(pCur)).FiPage = (*TBtCursor)(unsafe.Pointer(pCur)).FiPage + 1
		rc = _getAndInitPage(tls, (*TBtCursor)(unsafe.Pointer(pCur)).FpBt, chldPg, unsafe.Pointer(pCur+136), int32((*TBtCursor)(unsafe.Pointer(pCur)).FcurPagerFlags))
		if rc == SQLITE_OK && (int32((*TMemPage)(unsafe.Pointer((*TBtCursor)(unsafe.Pointer(pCur)).FpPage)).FnCell) < 1 || int32((*TMemPage)(unsafe.Pointer((*TBtCursor)(unsafe.Pointer(pCur)).FpPage)).FintKey) != int32((*TBtCursor)(unsafe.Pointer(pCur)).FcurIntKey)) {
			_releasePage(tls, (*TBtCursor)(unsafe.Pointer(pCur)).FpPage)
			rc = _sqlite3CorruptError(tls, int32(79432))
		}
		if rc != 0 {
			v3 = pCur + 84
			*(*Ti8)(unsafe.Pointer(v3)) = *(*Ti8)(unsafe.Pointer(v3)) - 1
			v10 = *(*Ti8)(unsafe.Pointer(v3))
			(*TBtCursor)(unsafe.Pointer(pCur)).FpPage = *(*uintptr)(unsafe.Pointer(pCur + 144 + uintptr(v10)*8))
			break
		}
		goto _4
	_4:
	}
	goto moveto_index_finish
moveto_index_finish:
	;
	(*TBtCursor)(unsafe.Pointer(pCur)).Finfo.FnSize = uint16(0)
	return rc
}

func _sqlite3BtreeInsert(tls *libc.TLS, pCur uintptr, pX unsafe.Pointer, flags int32, seekResult int32) (r int32) {
	bp := tls.Alloc(96)
	defer tls.Free(96)
	var idx, loc, rc, szNew int32
	var newCell, oldCell, p, pPage, v1 uintptr
	var ovfl TPgno
	var x2 TBtreePayload
	var v2 Tu16
	var _ TCellInfo
	var _ TCellInfo
	var _ TUnpackedRecord
	loc = seekResult
	szNew = 0
	p = (*TBtCursor)(unsafe.Pointer(pCur)).FpBtree
	newCell = uintptr(0)
	if int32((*TBtCursor)(unsafe.Pointer(pCur)).FcurFlags)&32 != 0 {
		rc = _saveAllCursors(tls, (*TBtree)(unsafe.Pointer(p)).FpBt, (*TBtCursor)(unsafe.Pointer(pCur)).FpgnoRoot, pCur)
		if rc != 0 {
			return rc
		}
		if loc != 0 && int32((*TBtCursor)(unsafe.Pointer(pCur)).FiPage) < 0 {
			return _sqlite3CorruptError(tls, int32(82625))
		}
	}
	if int32((*TBtCursor)(unsafe.Pointer(pCur)).FeState) >= 3 {
		rc = _moveToRoot(tls, pCur)
		if rc != 0 && rc != 16 {
			return rc
		}
	}
	if (*TBtCursor)(unsafe.Pointer(pCur)).FpKeyInfo == 0 {
		if (*TBtree)(unsafe.Pointer(p)).FhasIncrblobCur != 0 {
			_invalidateIncrblobCursors(tls, p, (*TBtCursor)(unsafe.Pointer(pCur)).FpgnoRoot, *(*Tsqlite3_int64)(unsafe.Add(pX, 8)), 0)
		}
		if int32((*TBtCursor)(unsafe.Pointer(pCur)).FcurFlags)&2 != 0 && *(*Tsqlite3_int64)(unsafe.Add(pX, 8)) == (*TBtCursor)(unsafe.Pointer(pCur)).Finfo.FnKey {
			if int32((*TBtCursor)(unsafe.Pointer(pCur)).Finfo.FnSize) != 0 && (*TBtCursor)(unsafe.Pointer(pCur)).Finfo.FnPayload == uint32(*(*int32)(unsafe.Add(pX, 36)))+uint32(*(*int32)(unsafe.Add(pX, 40))) {
				return _btreeOverwriteCell(tls, pCur, pX)
			}
		} else {
			if loc == 0 {
				rc = _sqlite3BtreeTableMoveto(tls, pCur, *(*Tsqlite3_int64)(unsafe.Add(pX, 8)), libc.BoolInt32(flags&8 != 0), unsafe.Pointer(&loc))
				if rc != 0 {
					return rc
				}
			}
		}
	} else {
		if loc == 0 && flags&2 == 0 {
			if *(*Tu16)(unsafe.Add(pX, 32)) != 0 {
				(*(*TUnpackedRecord)(unsafe.Pointer(bp))).FpKeyInfo = (*TBtCursor)(unsafe.Pointer(pCur)).FpKeyInfo
				(*(*TUnpackedRecord)(unsafe.Pointer(bp))).FaMem = *(*uintptr)(unsafe.Add(pX, 24))
				(*(*TUnpackedRecord)(unsafe.Pointer(bp))).FnField = *(*Tu16)(unsafe.Add(pX, 32))
				(*(*TUnpackedRecord)(unsafe.Pointer(bp))).Fdefault_rc = 0
				(*(*TUnpackedRecord)(unsafe.Pointer(bp))).FeqSeen = uint8(0)
				rc = _sqlite3BtreeIndexMoveto(tls, pCur, bp, unsafe.Pointer(&loc))
			} else {
				rc = _btreeMoveto(tls, pCur, *(*uintptr)(pX), *(*Tsqlite3_int64)(unsafe.Add(pX, 8)), libc.BoolInt32(flags&8 != 0), unsafe.Pointer(&loc))
			}
			if rc != 0 {
				return rc
			}
		}
		if loc == 0 {
			_getCellInfo(tls, pCur)
			if (*TBtCursor)(unsafe.Pointer(pCur)).Finfo.FnKey == *(*Tsqlite3_int64)(unsafe.Add(pX, 8)) {
				x2.FpData = *(*uintptr)(pX)
				x2.FnData = int32(*(*Tsqlite3_int64)(unsafe.Add(pX, 8)))
				x2.FnZero = 0
				return _btreeOverwriteCell(tls, pCur, unsafe.Pointer(&x2))
			}
		}
	}
	pPage = (*TBtCursor)(unsafe.Pointer(pCur)).FpPage
	if (*TMemPage)(unsafe.Pointer(pPage)).FnFree < 0 {
		if int32((*TBtCursor)(unsafe.Pointer(pCur)).FeState) > 1 {
			rc = _sqlite3CorruptError(tls, int32(82748))
		} else {
			rc = _btreeComputeFreeSpace(tls, pPage)
		}
		if rc != 0 {
			return rc
		}
	}
	newCell = (*TBtShared)(unsafe.Pointer((*TBtree)(unsafe.Pointer(p)).FpBt)).FpTmpSpace
	if flags&128 != 0 {
		rc = SQLITE_OK
		szNew = (*TBtShared)(unsafe.Pointer((*TBtree)(unsafe.Pointer(p)).FpBt)).FnPreformatSize
		if szNew < 4 {
			szNew = int32(4)
			*(*uint8)(unsafe.Pointer(newCell + 3)) = uint8(0)
		}
		if (*TBtShared)(unsafe.Pointer((*TBtree)(unsafe.Pointer(p)).FpBt)).FautoVacuum != 0 && szNew > int32((*TMemPage)(unsafe.Pointer(pPage)).FmaxLocal) {
			(*(*func(*libc.TLS, uintptr, uintptr, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TMemPage)(unsafe.Pointer(pPage)).FxParseCell})))(tls, pPage, newCell, bp+40)
			if (*(*TCellInfo)(unsafe.Pointer(bp + 40))).FnPayload != uint32((*(*TCellInfo)(unsafe.Pointer(bp + 40))).FnLocal) {
				ovfl = _sqlite3Get4byte(tls, unsafe.Pointer(newCell+uintptr(szNew-4)))
				_ptrmapPut(tls, (*TBtree)(unsafe.Pointer(p)).FpBt, ovfl, uint8(PTRMAP_OVERFLOW1), (*TMemPage)(unsafe.Pointer(pPage)).Fpgno, unsafe.Pointer(&rc))
				if rc != 0 {
					goto end_insert
				}
			}
		}
	} else {
		rc = _fillInCell(tls, pPage, newCell, pX, unsafe.Pointer(&szNew))
		if rc != 0 {
			goto end_insert
		}
	}
	idx = int32((*TBtCursor)(unsafe.Pointer(pCur)).Fix)
	(*TBtCursor)(unsafe.Pointer(pCur)).Finfo.FnSize = uint16(0)
	if loc == 0 {
		if idx >= int32((*TMemPage)(unsafe.Pointer(pPage)).FnCell) {
			return _sqlite3CorruptError(tls, int32(82790))
		}
		rc = _sqlite3PagerWrite(tls, (*TMemPage)(unsafe.Pointer(pPage)).FpDbPage)
		if rc != 0 {
			goto end_insert
		}
		oldCell = (*TMemPage)(unsafe.Pointer(pPage)).FaData + uintptr(int32((*TMemPage)(unsafe.Pointer(pPage)).FmaskPage)&(int32(*(*Tu8)(unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FaCellIdx + uintptr(int32(2)*idx))))<<int32(8)|int32(*(*Tu8)(unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FaCellIdx + uintptr(int32(2)*idx) + 1)))))
		if !((*TMemPage)(unsafe.Pointer(pPage)).Fleaf != 0) {
			libc.X__builtin___memcpy_chk(tls, newCell, oldCell, uint64(4), ^t__predefined_size_t(0))
		}
		(*(*func(*libc.TLS, uintptr, uintptr, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TMemPage)(unsafe.Pointer(pPage)).FxParseCell})))(tls, pPage, oldCell, bp+64)
		if uint32((*(*TCellInfo)(unsafe.Pointer(bp + 64))).FnLocal) != (*(*TCellInfo)(unsafe.Pointer(bp + 64))).FnPayload {
			rc = _clearCellOverflow(tls, pPage, oldCell, unsafe.Pointer(bp+64))
		} else {
			rc = SQLITE_OK
		}
		v1 = pCur + 1
		*(*Tu8)(unsafe.Pointer(v1)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v1))) & int32(-5))
		if int32((*(*TCellInfo)(unsafe.Pointer(bp + 64))).FnSize) == szNew && uint32((*(*TCellInfo)(unsafe.Pointer(bp + 64))).FnLocal) == (*(*TCellInfo)(unsafe.Pointer(bp + 64))).FnPayload && (!((*TBtShared)(unsafe.Pointer((*TBtree)(unsafe.Pointer(p)).FpBt)).FautoVacuum != 0) || szNew < int32((*TMemPage)(unsafe.Pointer(pPage)).FminLocal)) {
			if oldCell < (*TMemPage)(unsafe.Pointer(pPage)).FaData+uintptr((*TMemPage)(unsafe.Pointer(pPage)).FhdrOffset)+10 {
				return _sqlite3CorruptError(tls, int32(82817))
			}
			if oldCell+uintptr(szNew) > (*TMemPage)(unsafe.Pointer(pPage)).FaDataEnd {
				return _sqlite3CorruptError(tls, int32(82820))
			}
			libc.X__builtin___memcpy_chk(tls, oldCell, newCell, uint64(szNew), ^t__predefined_size_t(0))
			return SQLITE_OK
		}
		_dropCell(tls, pPage, idx, int32((*(*TCellInfo)(unsafe.Pointer(bp + 64))).FnSize), unsafe.Pointer(&rc))
		if rc != 0 {
			goto end_insert
		}
	} else {
		if loc < 0 && int32((*TMemPage)(unsafe.Pointer(pPage)).FnCell) > 0 {
			v1 = pCur + 86
			*(*Tu16)(unsafe.Pointer(v1)) = *(*Tu16)(unsafe.Pointer(v1)) + 1
			v2 = *(*Tu16)(unsafe.Pointer(v1))
			idx = int32(v2)
			v1 = pCur + 1
			*(*Tu8)(unsafe.Pointer(v1)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v1))) & int32(-7))
		} else {
		}
	}
	rc = _insertCellFast(tls, pPage, idx, newCell, szNew)
	if (*TMemPage)(unsafe.Pointer(pPage)).FnOverflow != 0 {
		v1 = pCur + 1
		*(*Tu8)(unsafe.Pointer(v1)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v1))) & int32(-7))
		rc = _balance(tls, pCur)
		(*TMemPage)(unsafe.Pointer((*TBtCursor)(unsafe.Pointer(pCur)).FpPage)).FnOverflow = uint8(0)
		(*TBtCursor)(unsafe.Pointer(pCur)).FeState = uint8(CURSOR_INVALID)
		if flags&2 != 0 && rc == SQLITE_OK {
			_btreeReleaseAllCursorPages(tls, pCur)
			if (*TBtCursor)(unsafe.Pointer(pCur)).FpKeyInfo != 0 {
				(*TBtCursor)(unsafe.Pointer(pCur)).FpKey = _sqlite3Malloc(tls, uint64(*(*Tsqlite3_int64)(unsafe.Add(pX, 8))))
				if (*TBtCursor)(unsafe.Pointer(pCur)).FpKey == 0 {
					rc = int32(SQLITE_NOMEM)
				} else {
					libc.X__builtin___memcpy_chk(tls, (*TBtCursor)(unsafe.Pointer(pCur)).FpKey, *(*uintptr)(pX), uint64(*(*Tsqlite3_int64)(unsafe.Add(pX, 8))), ^t__predefined_size_t(0))
				}
			}
			(*TBtCursor)(unsafe.Pointer(pCur)).FeState = uint8(CURSOR_REQUIRESEEK)
			(*TBtCursor)(unsafe.Pointer(pCur)).FnKey = *(*Tsqlite3_int64)(unsafe.Add(pX, 8))
		}
	}
	goto end_insert
end_insert:
	;
	return rc
	return r
}

func _sqlite3BtreeIntegrityCheck(tls *libc.TLS, db uintptr, p uintptr, aRoot uintptr, aCnt uintptr, nRoot int32, mxErr int32, pnErr unsafe.Pointer, pzOut unsafe.Pointer) (r int32) {
	bp := tls.Alloc(256)
	defer tls.Free(256)
	var bCkFreelist, bPartial int32
	var i, mx, mxInHdr TPgno
	var notUsed Ti64
	var pBt uintptr
	var savedDbFlags Tu64
	var _ TIntegrityCk
	var _ [100]int8
	pBt = (*TBtree)(unsafe.Pointer(p)).FpBt
	savedDbFlags = (*Tsqlite3)(unsafe.Pointer((*TBtShared)(unsafe.Pointer(pBt)).Fdb)).Fflags
	bPartial = 0
	bCkFreelist = int32(1)
	if *(*TPgno)(unsafe.Pointer(aRoot)) == 0 {
		bPartial = int32(1)
		if *(*TPgno)(unsafe.Pointer(aRoot + 1*4)) != 1 {
			bCkFreelist = 0
		}
	}
	_sqlite3BtreeEnter(tls, p)
	*(*[128]byte)(unsafe.Pointer(bp)) = [128]byte{}
	(*(*TIntegrityCk)(unsafe.Pointer(bp))).Fdb = db
	(*(*TIntegrityCk)(unsafe.Pointer(bp))).FpBt = pBt
	(*(*TIntegrityCk)(unsafe.Pointer(bp))).FpPager = (*TBtShared)(unsafe.Pointer(pBt)).FpPager
	(*(*TIntegrityCk)(unsafe.Pointer(bp))).FnCkPage = _btreePagecount(tls, (*(*TIntegrityCk)(unsafe.Pointer(bp))).FpBt)
	(*(*TIntegrityCk)(unsafe.Pointer(bp))).FmxErr = mxErr
	_sqlite3StrAccumInit(tls, unsafe.Pointer(bp+72), uintptr(0), bp+128, int32(100), int32(SQLITE_MAX_LENGTH))
	(*(*TIntegrityCk)(unsafe.Pointer(bp))).FerrMsg.FprintfFlags = uint8(SQLITE_PRINTF_INTERNAL)
	if (*(*TIntegrityCk)(unsafe.Pointer(bp))).FnCkPage == 0 {
		goto integrity_ck_cleanup
	}
	(*(*TIntegrityCk)(unsafe.Pointer(bp))).FaPgRef = _sqlite3MallocZero(tls, uint64((*(*TIntegrityCk)(unsafe.Pointer(bp))).FnCkPage/8+1))
	if !((*(*TIntegrityCk)(unsafe.Pointer(bp))).FaPgRef != 0) {
		_checkOom(tls, unsafe.Pointer(bp))
		goto integrity_ck_cleanup
	}
	(*(*TIntegrityCk)(unsafe.Pointer(bp))).Fheap = _sqlite3Malloc(tls, uint64((*TBtShared)(unsafe.Pointer(pBt)).FpageSize*2))
	if (*(*TIntegrityCk)(unsafe.Pointer(bp))).Fheap == 0 {
		_checkOom(tls, unsafe.Pointer(bp))
		goto integrity_ck_cleanup
	}
	i = uint32(_sqlite3PendingByte)/(*TBtShared)(unsafe.Pointer(pBt)).FpageSize + uint32(1)
	if i <= (*(*TIntegrityCk)(unsafe.Pointer(bp))).FnCkPage {
		_setPageReferenced(tls, unsafe.Pointer(bp), i)
	}
	if bCkFreelist != 0 {
		(*(*TIntegrityCk)(unsafe.Pointer(bp))).FzPfx = __ccgo_ts + 5368
		_checkList(tls, bp, int32(1), _sqlite3Get4byte(tls, unsafe.Pointer((*TMemPage)(unsafe.Pointer((*TBtShared)(unsafe.Pointer(pBt)).FpPage1)).FaData+32)), _sqlite3Get4byte(tls, unsafe.Pointer((*TMemPage)(unsafe.Pointer((*TBtShared)(unsafe.Pointer(pBt)).FpPage1)).FaData+36)))
		(*(*TIntegrityCk)(unsafe.Pointer(bp))).FzPfx = uintptr(0)
	}
	if !(bPartial != 0) {
		if (*TBtShared)(unsafe.Pointer(pBt)).FautoVacuum != 0 {
			mx = uint32(0)
			i = uint32(0)
			for {
				if !(int32(i) < nRoot) {
					break
				}
				if mx < *(*TPgno)(unsafe.Pointer(aRoot + uintptr(i)*4)) {
					mx = *(*TPgno)(unsafe.Pointer(aRoot + uintptr(i)*4))
				}
				goto _1
			_1:
				;
				i = i + 1
			}
			mxInHdr = _sqlite3Get4byte(tls, unsafe.Pointer((*TMemPage)(unsafe.Pointer((*TBtShared)(unsafe.Pointer(pBt)).FpPage1)).FaData+52))
			if mx != mxInHdr {
				_checkAppendMsg(tls, bp, __ccgo_ts+5379, libc.VaList(bp+240, mx, mxInHdr))
			}
		} else {
			if _sqlite3Get4byte(tls, unsafe.Pointer((*TMemPage)(unsafe.Pointer((*TBtShared)(unsafe.Pointer(pBt)).FpPage1)).FaData+64)) != 0 {
				_checkAppendMsg(tls, bp, __ccgo_ts+5424, 0)
			}
		}
	}
	*(*Tu64)(unsafe.Pointer((*TBtShared)(unsafe.Pointer(pBt)).Fdb + 48)) &= uint64(18446744073707454463)
	i = uint32(0)
	for {
		if !(int32(i) < nRoot && (*(*TIntegrityCk)(unsafe.Pointer(bp))).FmxErr != 0) {
			break
		}
		(*(*TIntegrityCk)(unsafe.Pointer(bp))).FnRow = 0
		if *(*TPgno)(unsafe.Pointer(aRoot + uintptr(i)*4)) != 0 {
			if (*TBtShared)(unsafe.Pointer(pBt)).FautoVacuum != 0 && *(*TPgno)(unsafe.Pointer(aRoot + uintptr(i)*4)) > 1 && !(bPartial != 0) {
				_checkPtrmap(tls, bp, *(*TPgno)(unsafe.Pointer(aRoot + uintptr(i)*4)), uint8(PTRMAP_ROOTPAGE), uint32(0))
			}
			(*(*TIntegrityCk)(unsafe.Pointer(bp))).Fv0 = *(*TPgno)(unsafe.Pointer(aRoot + uintptr(i)*4))
			_checkTreePage(tls, bp, *(*TPgno)(unsafe.Pointer(aRoot + uintptr(i)*4)), unsafe.Pointer(&notUsed), int64(9223372036854775807))
		}
		_sqlite3MemSetArrayInt64(tls, aCnt, int32(i), (*(*TIntegrityCk)(unsafe.Pointer(bp))).FnRow)
		goto _2
	_2:
		;
		i = i + 1
	}
	(*Tsqlite3)(unsafe.Pointer((*TBtShared)(unsafe.Pointer(pBt)).Fdb)).Fflags = savedDbFlags
	if !(bPartial != 0) {
		i = uint32(1)
		for {
			if !(i <= (*(*TIntegrityCk)(unsafe.Pointer(bp))).FnCkPage && (*(*TIntegrityCk)(unsafe.Pointer(bp))).FmxErr != 0) {
				break
			}
			if _getPageReferenced(tls, unsafe.Pointer(bp), i) == 0 && (_ptrmapPageno(tls, pBt, i) != i || !((*TBtShared)(unsafe.Pointer(pBt)).FautoVacuum != 0)) {
				_checkAppendMsg(tls, bp, __ccgo_ts+5479, libc.VaList(bp+240, i))
			}
			if _getPageReferenced(tls, unsafe.Pointer(bp), i) != 0 && (_ptrmapPageno(tls, pBt, i) == i && (*TBtShared)(unsafe.Pointer(pBt)).FautoVacuum != 0) {
				_checkAppendMsg(tls, bp, __ccgo_ts+5499, libc.VaList(bp+240, i))
			}
			goto _3
		_3:
			;
			i = i + 1
		}
	}
	goto integrity_ck_cleanup
integrity_ck_cleanup:
	;
	Xsqlite3_free(tls, (*(*TIntegrityCk)(unsafe.Pointer(bp))).Fheap)
	Xsqlite3_free(tls, (*(*TIntegrityCk)(unsafe.Pointer(bp))).FaPgRef)
	*(*int32)(pnErr) = (*(*TIntegrityCk)(unsafe.Pointer(bp))).FnErr
	if (*(*TIntegrityCk)(unsafe.Pointer(bp))).FnErr == 0 {
		_sqlite3_str_reset__ccgo_gp(tls, unsafe.Pointer(bp+72))
		*(*uintptr)(pzOut) = uintptr(0)
	} else {
		*(*uintptr)(pzOut) = _sqlite3StrAccumFinish(tls, unsafe.Pointer(bp+72))
	}
	_sqlite3BtreeLeave(tls, p)
	return (*(*TIntegrityCk)(unsafe.Pointer(bp))).Frc
}

func _sqlite3BtreeTransferRow(tls *libc.TLS, pDest uintptr, pSrc uintptr, iKey Ti64) (r int32) {
	var aIn, aOut, pBt, pNew, pPageOut, pPgnoOut, pSrcPager, v1 uintptr
	var nCopy, rc int32
	var nIn, nOut, nRem Tu32
	var ovflIn, pgnoNew TPgno
	var v2 uint32
	var _ uintptr
	pBt = (*TBtCursor)(unsafe.Pointer(pDest)).FpBt
	aOut = (*TBtShared)(unsafe.Pointer(pBt)).FpTmpSpace
	_getCellInfo(tls, pSrc)
	if (*TBtCursor)(unsafe.Pointer(pSrc)).Finfo.FnPayload < 128 {
		v1 = aOut
		aOut = aOut + 1
		*(*Tu8)(unsafe.Pointer(v1)) = uint8((*TBtCursor)(unsafe.Pointer(pSrc)).Finfo.FnPayload)
	} else {
		aOut = aOut + uintptr(_sqlite3PutVarint(tls, unsafe.Pointer(aOut), uint64((*TBtCursor)(unsafe.Pointer(pSrc)).Finfo.FnPayload)))
	}
	if (*TBtCursor)(unsafe.Pointer(pDest)).FpKeyInfo == 0 {
		aOut = aOut + uintptr(_sqlite3PutVarint(tls, unsafe.Pointer(aOut), uint64(iKey)))
	}
	nIn = uint32((*TBtCursor)(unsafe.Pointer(pSrc)).Finfo.FnLocal)
	aIn = (*TBtCursor)(unsafe.Pointer(pSrc)).Finfo.FpPayload
	if aIn+uintptr(nIn) > (*TMemPage)(unsafe.Pointer((*TBtCursor)(unsafe.Pointer(pSrc)).FpPage)).FaDataEnd {
		return _sqlite3CorruptError(tls, int32(82922))
	}
	nRem = (*TBtCursor)(unsafe.Pointer(pSrc)).Finfo.FnPayload
	if nIn == nRem && nIn < uint32((*TMemPage)(unsafe.Pointer((*TBtCursor)(unsafe.Pointer(pDest)).FpPage)).FmaxLocal) {
		libc.X__builtin___memcpy_chk(tls, aOut, aIn, uint64(nIn), ^t__predefined_size_t(0))
		(*TBtShared)(unsafe.Pointer(pBt)).FnPreformatSize = int32(nIn + uint32(int32(int64(aOut)-int64((*TBtShared)(unsafe.Pointer(pBt)).FpTmpSpace))))
		return SQLITE_OK
	} else {
		bp := tls.Alloc(16)
		defer tls.Free(16)
		rc = SQLITE_OK
		pSrcPager = (*TBtShared)(unsafe.Pointer((*TBtCursor)(unsafe.Pointer(pSrc)).FpBt)).FpPager
		pPgnoOut = uintptr(0)
		ovflIn = uint32(0)
		*(*uintptr)(unsafe.Pointer(bp)) = uintptr(0)
		pPageOut = uintptr(0)
		nOut = uint32(_btreePayloadToLocal(tls, (*TBtCursor)(unsafe.Pointer(pDest)).FpPage, int64((*TBtCursor)(unsafe.Pointer(pSrc)).Finfo.FnPayload)))
		(*TBtShared)(unsafe.Pointer(pBt)).FnPreformatSize = int32(nOut) + int32(int64(aOut)-int64((*TBtShared)(unsafe.Pointer(pBt)).FpTmpSpace))
		if nOut < (*TBtCursor)(unsafe.Pointer(pSrc)).Finfo.FnPayload {
			pPgnoOut = aOut + uintptr(nOut)
			*(*int32)(unsafe.Pointer(pBt + 144)) += int32(4)
		}
		if nRem > nIn {
			if aIn+uintptr(nIn)+4 > (*TMemPage)(unsafe.Pointer((*TBtCursor)(unsafe.Pointer(pSrc)).FpPage)).FaDataEnd {
				return _sqlite3CorruptError(tls, int32(82947))
			}
			ovflIn = _sqlite3Get4byte(tls, unsafe.Pointer((*TBtCursor)(unsafe.Pointer(pSrc)).Finfo.FpPayload+uintptr(nIn)))
		}
		for cond := true; cond; cond = nRem > 0 && rc == SQLITE_OK {
			nRem = nRem - nOut
			for cond := true; cond; cond = rc == SQLITE_OK && nOut > 0 {
				if nIn > 0 {
					if nOut < nIn {
						v2 = nOut
					} else {
						v2 = nIn
					}
					nCopy = int32(v2)
					libc.X__builtin___memcpy_chk(tls, aOut, aIn, uint64(nCopy), ^t__predefined_size_t(0))
					nOut = nOut - uint32(nCopy)
					nIn = nIn - uint32(nCopy)
					aOut = aOut + uintptr(nCopy)
					aIn = aIn + uintptr(nCopy)
				}
				if nOut > 0 {
					_sqlite3PagerUnref(tls, *(*uintptr)(unsafe.Pointer(bp)))
					*(*uintptr)(unsafe.Pointer(bp)) = uintptr(0)
					rc = _sqlite3PagerGet(tls, pSrcPager, ovflIn, bp, int32(PAGER_GET_READONLY))
					if rc == SQLITE_OK {
						aIn = _sqlite3PagerGetData(tls, *(*uintptr)(unsafe.Pointer(bp)))
						ovflIn = _sqlite3Get4byte(tls, unsafe.Pointer(aIn))
						aIn = aIn + 4
						nIn = (*TBtShared)(unsafe.Pointer((*TBtCursor)(unsafe.Pointer(pSrc)).FpBt)).FusableSize - 4
					}
				}
			}
			if rc == SQLITE_OK && nRem > 0 && pPgnoOut != 0 {
				pgnoNew = uint32(0)
				pNew = uintptr(0)
				rc = _allocateBtreePage(tls, pBt, unsafe.Pointer(&pNew), unsafe.Pointer(&pgnoNew), uint32(0), uint8(0))
				_sqlite3Put4byte(tls, unsafe.Pointer(pPgnoOut), pgnoNew)
				if (*TBtShared)(unsafe.Pointer(pBt)).FautoVacuum != 0 && pPageOut != 0 {
					_ptrmapPut(tls, pBt, pgnoNew, uint8(PTRMAP_OVERFLOW2), (*TMemPage)(unsafe.Pointer(pPageOut)).Fpgno, unsafe.Pointer(&rc))
				}
				_releasePage(tls, pPageOut)
				pPageOut = pNew
				if pPageOut != 0 {
					pPgnoOut = (*TMemPage)(unsafe.Pointer(pPageOut)).FaData
					_sqlite3Put4byte(tls, unsafe.Pointer(pPgnoOut), uint32(0))
					aOut = pPgnoOut + 4
					if (*TBtShared)(unsafe.Pointer(pBt)).FusableSize-4 < nRem {
						v2 = (*TBtShared)(unsafe.Pointer(pBt)).FusableSize - 4
					} else {
						v2 = nRem
					}
					nOut = v2
				}
			}
		}
		_releasePage(tls, pPageOut)
		_sqlite3PagerUnref(tls, *(*uintptr)(unsafe.Pointer(bp)))
		return rc
	}
	return r
}

func _sqlite3CorruptError(tls *libc.TLS, lineno int32) (r int32) {
	return _sqlite3ReportError(tls, int32(SQLITE_CORRUPT), lineno, __ccgo_ts+26829)
}

func _sqlite3MisuseError(tls *libc.TLS, lineno int32) (r int32) {
	return _sqlite3ReportError(tls, int32(SQLITE_MISUSE), lineno, __ccgo_ts+26849)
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

func _sqlite3RunVacuum(tls *libc.TLS, pzErrMsg uintptr, db uintptr, iDb int32, pOut uintptr) (r int32) {
	bp := tls.Alloc(96)
	defer tls.Free(96)
	var i, isMemDb, nDb, nNew, nRes, rc, v1 int32
	var id, pDb, pMain, pTemp, zDbMain, zFilename, zOut uintptr
	var meta, pgflags, saved_mDbFlags, saved_openFlags Tu32
	var saved_flags Tu64
	var saved_mTrace Tu8
	var saved_nChange, saved_nTotalChange Ti64
	var _ Tu64
	var _ Ti64
	var _ [42]int8
	rc = SQLITE_OK
	pDb = uintptr(0)
	pgflags = uint32(PAGER_SYNCHRONOUS_OFF)
	if !((*Tsqlite3)(unsafe.Pointer(db)).FautoCommit != 0) {
		_sqlite3SetString(tls, pzErrMsg, db, __ccgo_ts+23253)
		return int32(SQLITE_ERROR)
	}
	if (*Tsqlite3)(unsafe.Pointer(db)).FnVdbeActive > 1 {
		_sqlite3SetString(tls, pzErrMsg, db, __ccgo_ts+23293)
		return int32(SQLITE_ERROR)
	}
	saved_openFlags = (*Tsqlite3)(unsafe.Pointer(db)).FopenFlags
	if pOut != 0 {
		if Xsqlite3_value_type(tls, pOut) != 3 {
			_sqlite3SetString(tls, pzErrMsg, db, __ccgo_ts+23336)
			return int32(SQLITE_ERROR)
		}
		zOut = Xsqlite3_value_text(tls, pOut)
		*(*uint32)(unsafe.Pointer(db + 76)) &= uint32(4294967294)
		*(*uint32)(unsafe.Pointer(db + 76)) |= uint32(6)
	} else {
		zOut = __ccgo_ts + 1730
	}
	saved_flags = (*Tsqlite3)(unsafe.Pointer(db)).Fflags
	saved_mDbFlags = (*Tsqlite3)(unsafe.Pointer(db)).FmDbFlags
	saved_nChange = (*Tsqlite3)(unsafe.Pointer(db)).FnChange
	saved_nTotalChange = (*Tsqlite3)(unsafe.Pointer(db)).FnTotalChange
	saved_mTrace = (*Tsqlite3)(unsafe.Pointer(db)).FmTrace
	*(*Tu64)(unsafe.Pointer(db + 48)) |= uint64(481036337665)
	*(*Tu32)(unsafe.Pointer(db + 44)) |= uint32(6)
	*(*Tu64)(unsafe.Pointer(db + 48)) &= uint64(18446744069146128383)
	(*Tsqlite3)(unsafe.Pointer(db)).FmTrace = uint8(0)
	zDbMain = (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb)*32))).FzDbSName
	pMain = (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb)*32))).FpBt
	isMemDb = _sqlite3PagerIsMemdb(tls, _sqlite3BtreePager(tls, pMain))
	Xsqlite3_randomness(tls, int32(8), bp)
	Xsqlite3_snprintf(tls, int32(42), bp+8, __ccgo_ts+23354, libc.VaList(bp+72, *(*Tu64)(unsafe.Pointer(bp))))
	nDb = (*Tsqlite3)(unsafe.Pointer(db)).FnDb
	rc = _execSqlF(tls, db, pzErrMsg, __ccgo_ts+23369, libc.VaList(bp+72, zOut, bp+8))
	(*Tsqlite3)(unsafe.Pointer(db)).FopenFlags = saved_openFlags
	if rc != SQLITE_OK {
		goto end_of_vacuum
	}
	pDb = (*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(nDb)*32
	pTemp = (*TDb)(unsafe.Pointer(pDb)).FpBt
	nRes = _sqlite3BtreeGetRequestedReserve(tls, pMain)
	if pOut != 0 {
		id = _sqlite3PagerFile(tls, _sqlite3BtreePager(tls, pTemp))
		*(*Ti64)(unsafe.Pointer(bp + 56)) = 0
		if (*Tsqlite3_file)(unsafe.Pointer(id)).FpMethods != 0 && (_sqlite3OsFileSize(tls, id, bp+56) != SQLITE_OK || *(*Ti64)(unsafe.Pointer(bp + 56)) > 0) {
			rc = int32(SQLITE_ERROR)
			_sqlite3SetString(tls, pzErrMsg, db, __ccgo_ts+23385)
			goto end_of_vacuum
		}
		*(*Tu32)(unsafe.Pointer(db + 44)) |= uint32(DBFLAG_VacuumInto)
		pgflags = uint32(uint64((*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb)*32))).Fsafety_level) | (*Tsqlite3)(unsafe.Pointer(db)).Fflags&56)
		zFilename = _sqlite3BtreeGetFilename(tls, pTemp)
		if zFilename != 0 {
			nNew = int32(Xsqlite3_uri_int64(tls, zFilename, __ccgo_ts+23412, int64(nRes)))
			if nNew >= 0 && nNew <= 255 {
				nRes = nNew
			}
		}
	}
	_sqlite3BtreeSetCacheSize(tls, pTemp, (*TSchema)(unsafe.Pointer((*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb)*32))).FpSchema)).Fcache_size)
	_sqlite3BtreeSetSpillSize(tls, pTemp, _sqlite3BtreeSetSpillSize(tls, pMain, 0))
	_sqlite3BtreeSetPagerFlags(tls, pTemp, pgflags|32)
	rc = _execSql(tls, db, pzErrMsg, __ccgo_ts+16536)
	if rc != SQLITE_OK {
		goto end_of_vacuum
	}
	if pOut == 0 {
		v1 = int32(2)
	} else {
		v1 = 0
	}
	rc = _sqlite3BtreeBeginTrans(tls, pMain, v1, nil)
	if rc != SQLITE_OK {
		goto end_of_vacuum
	}
	if _sqlite3PagerGetJournalMode(tls, _sqlite3BtreePager(tls, pMain)) == 5 && pOut == 0 {
		(*Tsqlite3)(unsafe.Pointer(db)).FnextPagesize = 0
	}
	if _sqlite3BtreeSetPageSize(tls, pTemp, _sqlite3BtreeGetPageSize(tls, pMain), nRes, 0) != 0 || !(isMemDb != 0) && _sqlite3BtreeSetPageSize(tls, pTemp, (*Tsqlite3)(unsafe.Pointer(db)).FnextPagesize, nRes, 0) != 0 || (*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed != 0 {
		rc = int32(SQLITE_NOMEM)
		goto end_of_vacuum
	}
	if int32((*Tsqlite3)(unsafe.Pointer(db)).FnextAutovac) >= 0 {
		v1 = int32((*Tsqlite3)(unsafe.Pointer(db)).FnextAutovac)
	} else {
		v1 = _sqlite3BtreeGetAutoVacuum(tls, pMain)
	}
	_sqlite3BtreeSetAutoVacuum(tls, pTemp, v1)
	(*Tsqlite3)(unsafe.Pointer(db)).Finit1.FiDb = uint8(nDb)
	rc = _execSqlF(tls, db, pzErrMsg, __ccgo_ts+23420, libc.VaList(bp+72, zDbMain))
	if rc != SQLITE_OK {
		goto end_of_vacuum
	}
	rc = _execSqlF(tls, db, pzErrMsg, __ccgo_ts+23528, libc.VaList(bp+72, zDbMain))
	if rc != SQLITE_OK {
		goto end_of_vacuum
	}
	(*Tsqlite3)(unsafe.Pointer(db)).Finit1.FiDb = uint8(0)
	rc = _execSqlF(tls, db, pzErrMsg, __ccgo_ts+23582, libc.VaList(bp+72, bp+8, zDbMain, bp+8))
	*(*Tu32)(unsafe.Pointer(db + 44)) &= uint32(4294967291)
	if rc != SQLITE_OK {
		goto end_of_vacuum
	}
	rc = _execSqlF(tls, db, pzErrMsg, __ccgo_ts+23719, libc.VaList(bp+72, bp+8, zDbMain))
	if rc != 0 {
		goto end_of_vacuum
	}
	i = 0
	for {
		if !(i < int32(uint64(10)/uint64(1))) {
			break
		}
		_sqlite3BtreeGetMeta(tls, pMain, int32(_aCopy[i]), unsafe.Pointer(&meta))
		rc = _sqlite3BtreeUpdateMeta(tls, pTemp, int32(_aCopy[i]), meta+uint32(_aCopy[i+1]))
		if rc != SQLITE_OK {
			goto end_of_vacuum
		}
		goto _3
	_3:
		;
		i = i + 2
	}
	if pOut == 0 {
		rc = _sqlite3BtreeCopyFile(tls, pMain, pTemp)
	}
	if rc != SQLITE_OK {
		goto end_of_vacuum
	}
	rc = _sqlite3BtreeCommit(tls, pTemp)
	if rc != SQLITE_OK {
		goto end_of_vacuum
	}
	if pOut == 0 {
		_sqlite3BtreeSetAutoVacuum(tls, pMain, _sqlite3BtreeGetAutoVacuum(tls, pTemp))
	}
	if pOut == 0 {
		nRes = _sqlite3BtreeGetRequestedReserve(tls, pTemp)
		rc = _sqlite3BtreeSetPageSize(tls, pMain, _sqlite3BtreeGetPageSize(tls, pTemp), nRes, int32(1))
	}
	goto end_of_vacuum
end_of_vacuum:
	;
	(*Tsqlite3)(unsafe.Pointer(db)).Finit1.FiDb = uint8(0)
	(*Tsqlite3)(unsafe.Pointer(db)).FmDbFlags = saved_mDbFlags
	(*Tsqlite3)(unsafe.Pointer(db)).Fflags = saved_flags
	(*Tsqlite3)(unsafe.Pointer(db)).FnChange = saved_nChange
	(*Tsqlite3)(unsafe.Pointer(db)).FnTotalChange = saved_nTotalChange
	(*Tsqlite3)(unsafe.Pointer(db)).FmTrace = saved_mTrace
	_sqlite3BtreeSetPageSize(tls, pMain, -int32(1), 0, int32(1))
	(*Tsqlite3)(unsafe.Pointer(db)).FautoCommit = uint8(1)
	if pDb != 0 {
		_sqlite3BtreeClose(tls, (*TDb)(unsafe.Pointer(pDb)).FpBt)
		(*TDb)(unsafe.Pointer(pDb)).FpBt = uintptr(0)
		(*TDb)(unsafe.Pointer(pDb)).FpSchema = uintptr(0)
	}
	_sqlite3ResetAllSchemasOfConnection(tls, db)
	return rc
}

func _sqlite3VdbeExec(tls *libc.TLS, p uintptr) (r int32) {
	bp := tls.Alloc(624)
	defer tls.Free(624)
	var aCol, aMem, aOffset, aOp, aPermute, aRoot, apArg, apArg1, db, pArgc, pBt, pBt1, pBt2, pBt3, pC, pC1, pC10, pC11, pC12, pC13, pC14, pC15, pC16, pC17, pC18, pC19, pC2, pC20, pC21, pC22, pC23, pC24, pC25, pC26, pC27, pC28, pC29, pC3, pC30, pC31, pC32, pC33, pC34, pC4, pC5, pC6, pC7, pC8, pC9, pCaller, pColl, pCrsr, pCrsr1, pCrsr2, pCrsr3, pCrsr4, pCrsr5, pCrsr6, pCrsr7, pCrsr8, pCtx, pCtx1, pCtx2, pCur, pCur1, pCur2, pCur3, pCur4, pCur5, pCx, pCx1, pCx2, pCx3, pData, pData0, pDb, pDb1, pDb2, pDb3, pDest, pDest1, pDest2, pEnd, pFrame, pFrame1, pFrame2, pFrame3, pFrame4, pIdxKey, pIn, pIn1, pIn2, pIn3, pKey, pKeyInfo, pKeyInfo1, pKeyInfo2, pLast, pMem, pMem1, pMem2, pMem3, pMem4, pModule, pModule1, pModule2, pModule3, pModule4, pModule5, pModule6, pName, pNew, pOp, pOrig, pOut, pPager, pProgram, pQuery, pRec, pReg, pRhs, pRt, pSavepoint, pSrc, pTab, pTab1, pTab2, pTab3, pTabCur, pTmp, pVCur1, pVTab, pVar, pVtab, pVtab1, pVtab2, pVtab3, pVtab4, pVtab5, pVtab6, pVtab7, pX, pX1, pnErr, t1, z, z1, z2, z3, zAffinity, zAffinity1, zData, zDb, zDb1, zEndHdr, zErr, zErr1, zFilename, zHdr, zHdr1, zName, zPayload, zSchema, zSql, zTab, zTrace, v190, v193 uintptr
	var affinity int8
	var alreadyExists, bRev, c, c1, c2, cnt, cnt1, desiredAutoCommit, eNew, eOld, eqOnly, exists, i, i1, i2, i4, i5, i6, i7, i8, i9, iCompare, iCookie, iDb, iDb1, iDb2, iDb3, iMeta, iMeta1, iMoved, iQuery, iRollback, iSavepoint, iSet, ii1, ii2, isLegacy, isSchemaChange, isTransaction, len1, n, n1, n2, n4, nArg, nArg1, nCol, nErr, nField, nField1, nField2, nHdr, nKeyCol, nMem, nName, nRoot, nStep, nVarint, oc, opflags, p1, p11, p12, p13, p2, p21, pcDest, pcx, rc, res, res1, res10, res11, res12, res13, res14, res2, res21, res3, res4, res5, res6, res7, res8, res9, savedAnalysisLimit, seekResult, v11, v21, wrFlag, v189, v192 int32
	var colCacheCtr, iAddr, iMap, iPrior, idx, len11, n3, p22, p23, serialType, serial_type, t, v216, v217 Tu32
	var encoding, isWriteLock, mTrace, op, p5, resetSchemaOnFault, vtabOnConflict, v229 Tu8
	var flags1, flags11, flags2, flags3, flags31, newType, nullFlag, type1, type2, typeMask, v191 Tu16
	var h, h1, nAlloc, nData, nProgressLimit, nVmStep, offset64, uu Tu64
	var i3, iA, iB, iB1, iKey, iKey1, iKey2, nByte, nByte1, nByte2, nCellKey, nChange, nEntry, nZero, rowid, sz, val, x4, v256 Ti64
	var ix, v207 Tsqlite3_int64
	var newMax, v214 uint32
	var pgno TPgno
	var r1, r4 TUnpackedRecord
	var rA, rB float64
	var x1 TMem
	var x2, x3 TBtreePayload
	var xAuth Tsqlite3_xauth
	var v205 int64
	var v208 bool
	var _ [3]int32
	var _ Ti64
	var _ Tu64
	var _ TInitData
	var _ TMem
	var _ TFuncDef
	var _ uintptr
	var _ TUnpackedRecord
	var _ TUnpackedRecord
	var _ TUnpackedRecord
	var _ TUnpackedRecord
	var _ Tsqlite_int64
	var _ Tsqlite3_context
	var _ TMem
	var _ TMem
	var _ Tu64
	var _ Ti64
	var _ Ti64
	var _ Tu64
	var _ Tu64
	var _ uintptr
	aOp = (*TVdbe)(unsafe.Pointer(p)).FaOp
	pOp = aOp
	rc = SQLITE_OK
	db = (*TVdbe)(unsafe.Pointer(p)).Fdb
	resetSchemaOnFault = uint8(0)
	encoding = (*Tsqlite3)(unsafe.Pointer(db)).Fenc
	iCompare = 0
	nVmStep = uint64(0)
	aMem = (*TVdbe)(unsafe.Pointer(p)).FaMem
	pIn1 = uintptr(0)
	pIn2 = uintptr(0)
	pIn3 = uintptr(0)
	pOut = uintptr(0)
	colCacheCtr = uint32(0)
	if (*TVdbe)(unsafe.Pointer(p)).FlockMask != 0 {
		_sqlite3VdbeEnter(tls, p)
	}
	if (*Tsqlite3)(unsafe.Pointer(db)).FxProgress != 0 {
		iPrior = *(*Tu32)(unsafe.Pointer(p + 212 + 4*4))
		nProgressLimit = uint64((*Tsqlite3)(unsafe.Pointer(db)).FnProgressOps - iPrior%(*Tsqlite3)(unsafe.Pointer(db)).FnProgressOps)
	} else {
		nProgressLimit = uint64(18446744073709551615)
	}
	if (*TVdbe)(unsafe.Pointer(p)).Frc == 7 {
		goto no_mem
	}
	(*TVdbe)(unsafe.Pointer(p)).Frc = SQLITE_OK
	(*TVdbe)(unsafe.Pointer(p)).FiCurrentTime = 0
	(*Tsqlite3)(unsafe.Pointer(db)).FbusyHandler.FnBusy = 0
	if libc.AtomicLoadNInt32(db+440, int32(0)) != 0 {
		goto abort_due_to_interrupt
	}
	pOp = aOp + uintptr((*TVdbe)(unsafe.Pointer(p)).Fpc)*24
	for {
		if !(int32(1) != 0) {
			break
		}
		nVmStep = nVmStep + 1
		switch int32((*TOp)(unsafe.Pointer(pOp)).Fopcode) {
		case int32(OP_Goto):
			goto _2
		case int32(OP_Gosub):
			goto _3
		case int32(OP_Return):
			goto _4
		case int32(OP_InitCoroutine):
			goto _5
		case int32(OP_EndCoroutine):
			goto _6
		case int32(OP_Yield):
			goto _7
		case int32(OP_HaltIfNull):
			goto _8
		case int32(OP_Halt):
			goto _9
		case int32(OP_Integer):
			goto _10
		case int32(OP_Int64):
			goto _11
		case int32(OP_Real):
			goto _12
		case int32(OP_String8):
			goto _13
		case int32(OP_String):
			goto _14
		case int32(OP_Null):
			goto _15
		case int32(OP_BeginSubrtn):
			goto _16
		case int32(OP_SoftNull):
			goto _17
		case int32(OP_Blob):
			goto _18
		case int32(OP_Variable):
			goto _19
		case int32(OP_Move):
			goto _20
		case int32(OP_Copy):
			goto _21
		case int32(OP_SCopy):
			goto _22
		case int32(OP_IntCopy):
			goto _23
		case int32(OP_FkCheck):
			goto _24
		case int32(OP_ResultRow):
			goto _25
		case int32(OP_Concat):
			goto _26
		case int32(OP_Remainder):
			goto _27
		case int32(OP_Divide):
			goto _28
		case int32(OP_Multiply):
			goto _29
		case int32(OP_Subtract):
			goto _30
		case int32(OP_Add):
			goto _31
		case int32(OP_CollSeq):
			goto _32
		case int32(OP_ShiftRight):
			goto _33
		case int32(OP_ShiftLeft):
			goto _34
		case int32(OP_BitOr):
			goto _35
		case int32(OP_BitAnd):
			goto _36
		case int32(OP_AddImm):
			goto _37
		case int32(OP_MustBeInt):
			goto _38
		case int32(OP_RealAffinity):
			goto _39
		case int32(OP_Cast):
			goto _40
		case int32(OP_Ge):
			goto _41
		case int32(OP_Gt):
			goto _42
		case int32(OP_Le):
			goto _43
		case int32(OP_Lt):
			goto _44
		case int32(OP_Ne):
			goto _45
		case int32(OP_Eq):
			goto _46
		case int32(OP_ElseEq):
			goto _47
		case int32(OP_Permutation):
			goto _48
		case int32(OP_Compare):
			goto _49
		case int32(OP_Jump):
			goto _50
		case int32(OP_Or):
			goto _51
		case int32(OP_And):
			goto _52
		case int32(OP_IsTrue):
			goto _53
		case int32(OP_Not):
			goto _54
		case int32(OP_BitNot):
			goto _55
		case int32(OP_Once):
			goto _56
		case int32(OP_If):
			goto _57
		case int32(OP_IfNot):
			goto _58
		case int32(OP_IsNull):
			goto _59
		case int32(OP_IsType):
			goto _60
		case int32(OP_ZeroOrNull):
			goto _61
		case int32(OP_NotNull):
			goto _62
		case int32(OP_IfNullRow):
			goto _63
		case int32(OP_Offset):
			goto _64
		case int32(OP_Column):
			goto _65
		case int32(OP_TypeCheck):
			goto _66
		case int32(OP_Affinity):
			goto _67
		case int32(OP_MakeRecord):
			goto _68
		case int32(OP_Count):
			goto _69
		case OP_Savepoint:
			goto _70
		case int32(OP_AutoCommit):
			goto _71
		case int32(OP_Transaction):
			goto _72
		case int32(OP_ReadCookie):
			goto _73
		case int32(OP_SetCookie):
			goto _74
		case int32(OP_OpenWrite):
			goto _75
		case int32(OP_OpenRead):
			goto _76
		case int32(OP_ReopenIdx):
			goto _77
		case int32(OP_OpenDup):
			goto _78
		case int32(OP_OpenEphemeral):
			goto _79
		case int32(OP_OpenAutoindex):
			goto _80
		case int32(OP_SorterOpen):
			goto _81
		case int32(OP_SequenceTest):
			goto _82
		case int32(OP_OpenPseudo):
			goto _83
		case int32(OP_Close):
			goto _84
		case int32(OP_SeekGT):
			goto _85
		case int32(OP_SeekGE):
			goto _86
		case int32(OP_SeekLE):
			goto _87
		case int32(OP_SeekLT):
			goto _88
		case int32(OP_SeekScan):
			goto _89
		case int32(OP_SeekHit):
			goto _90
		case int32(OP_IfNoHope):
			goto _91
		case int32(OP_Found):
			goto _92
		case int32(OP_NotFound):
			goto _93
		case int32(OP_NoConflict):
			goto _94
		case int32(OP_NotExists):
			goto _95
		case int32(OP_SeekRowid):
			goto _96
		case int32(OP_Sequence):
			goto _97
		case int32(OP_NewRowid):
			goto _98
		case int32(OP_Insert):
			goto _99
		case int32(OP_RowCell):
			goto _100
		case int32(OP_Delete):
			goto _101
		case int32(OP_ResetCount):
			goto _102
		case int32(OP_SorterCompare):
			goto _103
		case int32(OP_SorterData):
			goto _104
		case int32(OP_RowData):
			goto _105
		case int32(OP_Rowid):
			goto _106
		case int32(OP_NullRow):
			goto _107
		case int32(OP_Last):
			goto _108
		case int32(OP_SeekEnd):
			goto _109
		case int32(OP_IfSizeBetween):
			goto _110
		case int32(OP_Sort):
			goto _111
		case int32(OP_SorterSort):
			goto _112
		case int32(OP_Rewind):
			goto _113
		case int32(OP_IfEmpty):
			goto _114
		case int32(OP_Prev):
			goto _115
		case int32(OP_Next):
			goto _116
		case int32(OP_SorterNext):
			goto _117
		case int32(OP_IdxInsert):
			goto _118
		case int32(OP_SorterInsert):
			goto _119
		case int32(OP_IdxDelete):
			goto _120
		case int32(OP_IdxRowid):
			goto _121
		case int32(OP_DeferredSeek):
			goto _122
		case int32(OP_FinishSeek):
			goto _123
		case int32(OP_IdxGE):
			goto _124
		case int32(OP_IdxLT):
			goto _125
		case int32(OP_IdxGT):
			goto _126
		case int32(OP_IdxLE):
			goto _127
		case int32(OP_Destroy):
			goto _128
		case int32(OP_Clear):
			goto _129
		case int32(OP_ResetSorter):
			goto _130
		case int32(OP_CreateBtree):
			goto _131
		case int32(OP_SqlExec):
			goto _132
		case int32(OP_ParseSchema):
			goto _133
		case int32(OP_LoadAnalysis):
			goto _134
		case int32(OP_DropTable):
			goto _135
		case int32(OP_DropIndex):
			goto _136
		case int32(OP_DropTrigger):
			goto _137
		case int32(OP_IntegrityCk):
			goto _138
		case int32(OP_IFindKey):
			goto _139
		case int32(OP_RowSetAdd):
			goto _140
		case int32(OP_RowSetRead):
			goto _141
		case int32(OP_RowSetTest):
			goto _142
		case int32(OP_Program):
			goto _143
		case int32(OP_Param):
			goto _144
		case int32(OP_FkCounter):
			goto _145
		case int32(OP_FkIfZero):
			goto _146
		case int32(OP_MemMax):
			goto _147
		case int32(OP_IfPos):
			goto _148
		case int32(OP_OffsetLimit):
			goto _149
		case int32(OP_IfNotZero):
			goto _150
		case int32(OP_DecrJumpZero):
			goto _151
		case int32(OP_AggStep):
			goto _152
		case int32(OP_AggInverse):
			goto _153
		case int32(OP_AggStep1):
			goto _154
		case int32(OP_AggFinal):
			goto _155
		case int32(OP_AggValue):
			goto _156
		case int32(OP_Checkpoint):
			goto _157
		case int32(OP_JournalMode):
			goto _158
		case int32(OP_Vacuum):
			goto _159
		case int32(OP_IncrVacuum):
			goto _160
		case int32(OP_Expire):
			goto _161
		case int32(OP_CursorLock):
			goto _162
		case int32(OP_CursorUnlock):
			goto _163
		case int32(OP_TableLock):
			goto _164
		case int32(OP_VBegin):
			goto _165
		case int32(OP_VCreate):
			goto _166
		case int32(OP_VDestroy):
			goto _167
		case int32(OP_VOpen):
			goto _168
		case int32(OP_VCheck):
			goto _169
		case int32(OP_VInitIn):
			goto _170
		case int32(OP_VFilter):
			goto _171
		case int32(OP_VColumn):
			goto _172
		case int32(OP_VNext):
			goto _173
		case int32(OP_VRename):
			goto _174
		case int32(OP_VUpdate):
			goto _175
		case int32(OP_Pagecount):
			goto _176
		case int32(OP_MaxPgcnt):
			goto _177
		case int32(OP_Function):
			goto _178
		case int32(OP_PureFunc):
			goto _179
		case int32(OP_ClrSubtype):
			goto _180
		case int32(OP_GetSubtype):
			goto _181
		case int32(OP_SetSubtype):
			goto _182
		case int32(OP_FilterAdd):
			goto _183
		case int32(OP_Filter):
			goto _184
		case int32(OP_Init):
			goto _185
		case int32(OP_Trace):
			goto _186
		default:
			goto _187
		}
		goto _188
	_2:
		;
		goto jump_to_p2_and_check_for_interrupt
	jump_to_p2_and_check_for_interrupt:
		;
		pOp = aOp + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp2-1)*24
		goto check_for_interrupt
	check_for_interrupt:
		;
		if libc.AtomicLoadNInt32(db+440, int32(0)) != 0 {
			goto abort_due_to_interrupt
		}
		for nVmStep >= nProgressLimit && (*Tsqlite3)(unsafe.Pointer(db)).FxProgress != 0 {
			nProgressLimit = nProgressLimit + uint64((*Tsqlite3)(unsafe.Pointer(db)).FnProgressOps)
			if (*(*func(*libc.TLS, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3)(unsafe.Pointer(db)).FxProgress})))(tls, (*Tsqlite3)(unsafe.Pointer(db)).FpProgressArg) != 0 {
				nProgressLimit = uint64(18446744073709551615)
				rc = int32(SQLITE_INTERRUPT)
				goto abort_due_to_error
			}
		}
		goto _188
	_3:
		;
		pIn1 = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*56
		(*TMem)(unsafe.Pointer(pIn1)).Fflags = uint16(MEM_Int)
		*(*Ti64)(unsafe.Pointer(pIn1)) = int64(int32((int64(pOp) - int64(aOp)) / 24))
		goto jump_to_p2_and_check_for_interrupt
	_4:
		;
		pIn1 = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*56
		if int32((*TMem)(unsafe.Pointer(pIn1)).Fflags)&4 != 0 {
			if (*TOp)(unsafe.Pointer(pOp)).Fp3 != 0 {
			}
			pOp = aOp + uintptr(*(*Ti64)(unsafe.Pointer(pIn1)))*24
		} else {
			if (*TOp)(unsafe.Pointer(pOp)).Fp3 != 0 {
			}
		}
		goto _188
	_5:
		;
		pOut = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*56
		*(*Ti64)(unsafe.Pointer(pOut)) = int64((*TOp)(unsafe.Pointer(pOp)).Fp3 - 1)
		(*TMem)(unsafe.Pointer(pOut)).Fflags = uint16(MEM_Int)
		if (*TOp)(unsafe.Pointer(pOp)).Fp2 == 0 {
			goto _188
		}
		goto jump_to_p2
	jump_to_p2:
		;
		pOp = aOp + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp2-1)*24
		goto _188
	_6:
		;
		pIn1 = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*56
		pCaller = aOp + uintptr(*(*Ti64)(unsafe.Pointer(pIn1)))*24
		*(*Ti64)(unsafe.Pointer(pIn1)) = int64(int32((int64(pOp)-int64((*TVdbe)(unsafe.Pointer(p)).FaOp))/24) - 1)
		pOp = aOp + uintptr((*TVdbeOp)(unsafe.Pointer(pCaller)).Fp2-1)*24
		goto _188
	_7:
		;
		pIn1 = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*56
		(*TMem)(unsafe.Pointer(pIn1)).Fflags = uint16(MEM_Int)
		pcDest = int32(*(*Ti64)(unsafe.Pointer(pIn1)))
		*(*Ti64)(unsafe.Pointer(pIn1)) = int64(int32((int64(pOp) - int64(aOp)) / 24))
		pOp = aOp + uintptr(pcDest)*24
		goto _188
	_8:
		;
		pIn3 = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp3)*56
		if int32((*TMem)(unsafe.Pointer(pIn3)).Fflags)&1 == 0 {
			goto _188
		}
	_9:
		;
		if (*TVdbe)(unsafe.Pointer(p)).FpFrame != 0 && (*TOp)(unsafe.Pointer(pOp)).Fp1 == SQLITE_OK {
			pFrame = (*TVdbe)(unsafe.Pointer(p)).FpFrame
			(*TVdbe)(unsafe.Pointer(p)).FpFrame = (*TVdbeFrame)(unsafe.Pointer(pFrame)).FpParent
			(*TVdbe)(unsafe.Pointer(p)).FnFrame = (*TVdbe)(unsafe.Pointer(p)).FnFrame - 1
			_sqlite3VdbeSetChanges(tls, db, (*TVdbe)(unsafe.Pointer(p)).FnChange)
			pcx = _sqlite3VdbeFrameRestore(tls, pFrame)
			if (*TOp)(unsafe.Pointer(pOp)).Fp2 == 4 {
				pcx = (*(*TOp)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FaOp + uintptr(pcx)*24))).Fp2 - 1
			}
			aOp = (*TVdbe)(unsafe.Pointer(p)).FaOp
			aMem = (*TVdbe)(unsafe.Pointer(p)).FaMem
			pOp = aOp + uintptr(pcx)*24
			goto _188
		}
		(*TVdbe)(unsafe.Pointer(p)).Frc = (*TOp)(unsafe.Pointer(pOp)).Fp1
		(*TVdbe)(unsafe.Pointer(p)).FerrorAction = uint8((*TOp)(unsafe.Pointer(pOp)).Fp2)
		if (*TVdbe)(unsafe.Pointer(p)).Frc != 0 {
			if (*TOp)(unsafe.Pointer(pOp)).Fp3 > 0 && int32((*TOp)(unsafe.Pointer(pOp)).Fp4type) == P4_NOTUSED {
				zErr = _sqlite3ValueText(tls, aMem+uintptr((*TOp)(unsafe.Pointer(pOp)).Fp3)*56, uint8(SQLITE_UTF8))
				_sqlite3VdbeError(tls, p, __ccgo_ts+3958, libc.VaList(bp+592, zErr))
			} else {
				if (*TOp)(unsafe.Pointer(pOp)).Fp5 != 0 {
					_sqlite3VdbeError(tls, p, __ccgo_ts+6262, libc.VaList(bp+592, _azType[int32((*TOp)(unsafe.Pointer(pOp)).Fp5)-1]))
					if *(*uintptr)(unsafe.Pointer(pOp + 16)) != 0 {
						(*TVdbe)(unsafe.Pointer(p)).FzErrMsg = _sqlite3MPrintf(tls, db, __ccgo_ts+6283, libc.VaList(bp+592, (*TVdbe)(unsafe.Pointer(p)).FzErrMsg, *(*uintptr)(unsafe.Pointer(pOp + 16))))
					}
				} else {
					_sqlite3VdbeError(tls, p, __ccgo_ts+3958, libc.VaList(bp+592, *(*uintptr)(unsafe.Pointer(pOp + 16))))
				}
			}
			_sqlite3VdbeLogAbort(tls, p, (*TOp)(unsafe.Pointer(pOp)).Fp1, pOp, aOp)
		}
		rc = _sqlite3VdbeHalt(tls, p)
		if rc == 5 {
			(*TVdbe)(unsafe.Pointer(p)).Frc = int32(SQLITE_BUSY)
		} else {
			if (*TVdbe)(unsafe.Pointer(p)).Frc != 0 {
				v189 = int32(SQLITE_ERROR)
			} else {
				v189 = int32(SQLITE_DONE)
			}
			rc = v189
		}
		goto vdbe_return
	_10:
		;
		pOut = _out2Prerelease(tls, p, pOp)
		*(*Ti64)(unsafe.Pointer(pOut)) = int64((*TOp)(unsafe.Pointer(pOp)).Fp1)
		goto _188
	_11:
		;
		pOut = _out2Prerelease(tls, p, pOp)
		*(*Ti64)(unsafe.Pointer(pOut)) = int64(uint64(uint32((*TOp)(unsafe.Pointer(pOp)).Fp3))<<int32(32) | uint64(uint32((*TOp)(unsafe.Pointer(pOp)).Fp1)))
		goto _188
	_12:
		;
		pOut = _out2Prerelease(tls, p, pOp)
		(*TMem)(unsafe.Pointer(pOut)).Fflags = uint16(MEM_Real)
		*(*Tu64)(unsafe.Pointer(bp)) = uint64(int64(uint64(uint32((*TOp)(unsafe.Pointer(pOp)).Fp3))<<int32(32) | uint64(uint32((*TOp)(unsafe.Pointer(pOp)).Fp1))))
		libc.X__builtin___memcpy_chk(tls, pOut, bp, uint64(8), ^t__predefined_size_t(0))
		goto _188
	_13:
		;
		pOut = _out2Prerelease(tls, p, pOp)
		(*TOp)(unsafe.Pointer(pOp)).Fp1 = _sqlite3Strlen30(tls, *(*uintptr)(unsafe.Pointer(pOp + 16)))
		if int32(encoding) != 1 {
			rc = _sqlite3VdbeMemSetStr(tls, pOut, *(*uintptr)(unsafe.Pointer(pOp + 16)), int64(-int32(1)), uint8(SQLITE_UTF8), uintptr(0))
			if rc != 0 {
				goto too_big
			}
			if SQLITE_OK != _sqlite3VdbeChangeEncoding(tls, pOut, int32(encoding)) {
				goto no_mem
			}
			(*TMem)(unsafe.Pointer(pOut)).FszMalloc = 0
			v190 = pOut + 20
			*(*Tu16)(unsafe.Pointer(v190)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v190))) | int32(8192))
			if int32((*TOp)(unsafe.Pointer(pOp)).Fp4type) == -int32(7) {
				_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), *(*uintptr)(unsafe.Pointer(pOp + 16)))
			}
			(*TOp)(unsafe.Pointer(pOp)).Fp4type = int8(-7)
			*(*uintptr)(unsafe.Pointer(pOp + 16)) = (*TMem)(unsafe.Pointer(pOut)).Fz
			(*TOp)(unsafe.Pointer(pOp)).Fp1 = (*TMem)(unsafe.Pointer(pOut)).Fn
		}
		if (*TOp)(unsafe.Pointer(pOp)).Fp1 > *(*int32)(unsafe.Pointer(db + 136)) {
			goto too_big
		}
		(*TOp)(unsafe.Pointer(pOp)).Fopcode = uint8(OP_String)
	_14:
		;
		pOut = _out2Prerelease(tls, p, pOp)
		(*TMem)(unsafe.Pointer(pOut)).Fflags = uint16(8706)
		(*TMem)(unsafe.Pointer(pOut)).Fz = *(*uintptr)(unsafe.Pointer(pOp + 16))
		(*TMem)(unsafe.Pointer(pOut)).Fn = (*TOp)(unsafe.Pointer(pOp)).Fp1
		(*TMem)(unsafe.Pointer(pOut)).Fenc = encoding
		goto _188
	_16:
		;
	_15:
		;
		pOut = _out2Prerelease(tls, p, pOp)
		cnt = (*TOp)(unsafe.Pointer(pOp)).Fp3 - (*TOp)(unsafe.Pointer(pOp)).Fp2
		if (*TOp)(unsafe.Pointer(pOp)).Fp1 != 0 {
			v189 = int32(257)
		} else {
			v189 = int32(MEM_Null)
		}
		v191 = uint16(v189)
		nullFlag = v191
		(*TMem)(unsafe.Pointer(pOut)).Fflags = v191
		(*TMem)(unsafe.Pointer(pOut)).Fn = 0
		for cnt > 0 {
			pOut += 56
			_sqlite3VdbeMemSetNull(tls, pOut)
			(*TMem)(unsafe.Pointer(pOut)).Fflags = nullFlag
			(*TMem)(unsafe.Pointer(pOut)).Fn = 0
			cnt = cnt - 1
		}
		goto _188
	_17:
		;
		pOut = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*56
		(*TMem)(unsafe.Pointer(pOut)).Fflags = uint16(int32((*TMem)(unsafe.Pointer(pOut)).Fflags)&int32(-64) | 1)
		goto _188
	_18:
		;
		pOut = _out2Prerelease(tls, p, pOp)
		if *(*uintptr)(unsafe.Pointer(pOp + 16)) == 0 {
			_sqlite3VdbeMemSetZeroBlob(tls, pOut, (*TOp)(unsafe.Pointer(pOp)).Fp1)
			if _sqlite3VdbeMemExpandBlob(tls, pOut) != 0 {
				goto no_mem
			}
		} else {
			_sqlite3VdbeMemSetStr(tls, pOut, *(*uintptr)(unsafe.Pointer(pOp + 16)), int64((*TOp)(unsafe.Pointer(pOp)).Fp1), uint8(0), uintptr(0))
		}
		(*TMem)(unsafe.Pointer(pOut)).Fenc = encoding
		goto _188
	_19:
		;
		pVar = (*TVdbe)(unsafe.Pointer(p)).FaVar + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1-1)*56
		if _sqlite3VdbeMemTooBig(tls, pVar) != 0 {
			goto too_big
		}
		pOut = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp2)*56
		if int32((*TMem)(unsafe.Pointer(pOut)).Fflags)&int32(36864) != 0 {
			_sqlite3VdbeMemSetNull(tls, pOut)
		}
		libc.X__builtin___memcpy_chk(tls, pOut, pVar, uint64(24), ^t__predefined_size_t(0))
		v190 = pOut + 20
		*(*Tu16)(unsafe.Pointer(v190)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v190))) & int32(-20481))
		v190 = pOut + 20
		*(*Tu16)(unsafe.Pointer(v190)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v190))) | int32(8256))
		goto _188
	_20:
		;
		n = (*TOp)(unsafe.Pointer(pOp)).Fp3
		p1 = (*TOp)(unsafe.Pointer(pOp)).Fp1
		p2 = (*TOp)(unsafe.Pointer(pOp)).Fp2
		pIn1 = aMem + uintptr(p1)*56
		pOut = aMem + uintptr(p2)*56
		for {
			_sqlite3VdbeMemMove(tls, pOut, pIn1)
			if int32((*TMem)(unsafe.Pointer(pOut)).Fflags)&16384 != 0 && _sqlite3VdbeMemMakeWriteable(tls, pOut) != 0 {
				goto no_mem
			}
			pIn1 += 56
			pOut += 56
			goto _196
		_196:
			;
			n = n - 1
			v189 = n
			if !(v189 != 0) {
				break
			}
		}
		goto _188
	_21:
		;
		n1 = (*TOp)(unsafe.Pointer(pOp)).Fp3
		pIn1 = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*56
		pOut = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp2)*56
		for int32(1) != 0 {
			_sqlite3VdbeMemShallowCopy(tls, pOut, pIn1, int32(MEM_Ephem))
			if int32((*TMem)(unsafe.Pointer(pOut)).Fflags)&16384 != 0 && _sqlite3VdbeMemMakeWriteable(tls, pOut) != 0 {
				goto no_mem
			}
			if int32((*TMem)(unsafe.Pointer(pOut)).Fflags)&2048 != 0 && int32((*TOp)(unsafe.Pointer(pOp)).Fp5)&2 != 0 {
				v190 = pOut + 20
				*(*Tu16)(unsafe.Pointer(v190)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v190))) & int32(-2049))
			}
			v189 = n1
			n1 = n1 - 1
			if v189 == 0 {
				break
			}
			pOut += 56
			pIn1 += 56
		}
		goto _188
	_22:
		;
		pIn1 = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*56
		pOut = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp2)*56
		_sqlite3VdbeMemShallowCopy(tls, pOut, pIn1, int32(MEM_Ephem))
		goto _188
	_23:
		;
		pIn1 = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*56
		pOut = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp2)*56
		_sqlite3VdbeMemSetInt64(tls, pOut, *(*Ti64)(unsafe.Pointer(pIn1)))
		goto _188
	_24:
		;
		v189 = _sqlite3VdbeCheckFkImmediate(tls, p)
		rc = v189
		if v189 != SQLITE_OK {
			goto abort_due_to_error
		}
		goto _188
	_25:
		;
		(*TVdbe)(unsafe.Pointer(p)).FcacheCtr = (*TVdbe)(unsafe.Pointer(p)).FcacheCtr + 2 | 1
		(*TVdbe)(unsafe.Pointer(p)).FpResultRow = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*56
		if (*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed != 0 {
			goto no_mem
		}
		if int32((*Tsqlite3)(unsafe.Pointer(db)).FmTrace)&4 != 0 {
			(*(*func(*libc.TLS, Tu32, uintptr, uintptr, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{*(*uintptr)(unsafe.Pointer(&(*Tsqlite3)(unsafe.Pointer(db)).Ftrace))})))(tls, uint32(SQLITE_TRACE_ROW), (*Tsqlite3)(unsafe.Pointer(db)).FpTraceArg, p, uintptr(0))
		}
		(*TVdbe)(unsafe.Pointer(p)).Fpc = int32((int64(pOp)-int64(aOp))/24) + 1
		rc = int32(SQLITE_ROW)
		goto vdbe_return
	_26:
		;
		pIn1 = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*56
		pIn2 = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp2)*56
		pOut = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp3)*56
		flags1 = (*TMem)(unsafe.Pointer(pIn1)).Fflags
		if (int32(flags1)|int32((*TMem)(unsafe.Pointer(pIn2)).Fflags))&1 != 0 {
			_sqlite3VdbeMemSetNull(tls, pOut)
			goto _188
		}
		if int32(flags1)&int32(18) == 0 {
			if _sqlite3VdbeMemStringify(tls, pIn1, encoding, uint8(0)) != 0 {
				goto no_mem
			}
			flags1 = uint16(int32((*TMem)(unsafe.Pointer(pIn1)).Fflags) & int32(-3))
		} else {
			if int32(flags1)&1024 != 0 {
				if _sqlite3VdbeMemExpandBlob(tls, pIn1) != 0 {
					goto no_mem
				}
				flags1 = uint16(int32((*TMem)(unsafe.Pointer(pIn1)).Fflags) & int32(-3))
			}
		}
		flags2 = (*TMem)(unsafe.Pointer(pIn2)).Fflags
		if int32(flags2)&int32(18) == 0 {
			if _sqlite3VdbeMemStringify(tls, pIn2, encoding, uint8(0)) != 0 {
				goto no_mem
			}
			flags2 = uint16(int32((*TMem)(unsafe.Pointer(pIn2)).Fflags) & int32(-3))
		} else {
			if int32(flags2)&1024 != 0 {
				if _sqlite3VdbeMemExpandBlob(tls, pIn2) != 0 {
					goto no_mem
				}
				flags2 = uint16(int32((*TMem)(unsafe.Pointer(pIn2)).Fflags) & int32(-3))
			}
		}
		nByte = int64((*TMem)(unsafe.Pointer(pIn1)).Fn)
		nByte = nByte + int64((*TMem)(unsafe.Pointer(pIn2)).Fn)
		if nByte > int64(*(*int32)(unsafe.Pointer(db + 136))) {
			goto too_big
		}
		if _sqlite3VdbeMemGrow(tls, pOut, int32(nByte)+2, libc.BoolInt32(pOut == pIn2)) != 0 {
			goto no_mem
		}
		(*TMem)(unsafe.Pointer(pOut)).Fflags = uint16(int32((*TMem)(unsafe.Pointer(pOut)).Fflags)&int32(-3520) | 2)
		if pOut != pIn2 {
			libc.X__builtin___memcpy_chk(tls, (*TMem)(unsafe.Pointer(pOut)).Fz, (*TMem)(unsafe.Pointer(pIn2)).Fz, uint64((*TMem)(unsafe.Pointer(pIn2)).Fn), ^t__predefined_size_t(0))
			(*TMem)(unsafe.Pointer(pIn2)).Fflags = flags2
		}
		libc.X__builtin___memcpy_chk(tls, (*TMem)(unsafe.Pointer(pOut)).Fz+uintptr((*TMem)(unsafe.Pointer(pIn2)).Fn), (*TMem)(unsafe.Pointer(pIn1)).Fz, uint64((*TMem)(unsafe.Pointer(pIn1)).Fn), ^t__predefined_size_t(0))
		(*TMem)(unsafe.Pointer(pIn1)).Fflags = flags1
		if int32(encoding) > 1 {
			nByte = nByte & int64(-2)
		}
		*(*int8)(unsafe.Pointer((*TMem)(unsafe.Pointer(pOut)).Fz + uintptr(nByte))) = 0
		*(*int8)(unsafe.Pointer((*TMem)(unsafe.Pointer(pOut)).Fz + uintptr(nByte+1))) = 0
		v190 = pOut + 20
		*(*Tu16)(unsafe.Pointer(v190)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v190))) | int32(512))
		(*TMem)(unsafe.Pointer(pOut)).Fn = int32(nByte)
		(*TMem)(unsafe.Pointer(pOut)).Fenc = encoding
		goto _188
	_31:
		;
	_30:
		;
	_29:
		;
	_28:
		;
	_27:
		;
		pIn1 = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*56
		type1 = (*TMem)(unsafe.Pointer(pIn1)).Fflags
		pIn2 = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp2)*56
		type2 = (*TMem)(unsafe.Pointer(pIn2)).Fflags
		pOut = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp3)*56
		if !(int32(type1)&int32(type2)&4 != 0) {
			goto _201
		}
		goto int_math
	int_math:
		;
		iA = *(*Ti64)(unsafe.Pointer(pIn1))
		iB = *(*Ti64)(unsafe.Pointer(pIn2))
		switch int32((*TOp)(unsafe.Pointer(pOp)).Fopcode) {
		case int32(OP_Add):
			if _sqlite3AddInt64(tls, unsafe.Pointer(&iB), iA) != 0 {
				goto fp_math
			}
		case int32(OP_Subtract):
			if _sqlite3SubInt64(tls, unsafe.Pointer(&iB), iA) != 0 {
				goto fp_math
			}
		case int32(OP_Multiply):
			if _sqlite3MulInt64(tls, unsafe.Pointer(&iB), iA) != 0 {
				goto fp_math
			}
		case int32(OP_Divide):
			if iA == 0 {
				goto arithmetic_result_is_null
			}
			if iA == -1 && iB == int64(-9223372036854775808) {
				goto fp_math
			}
			iB = iB / iA
		default:
			if iA == 0 {
				goto arithmetic_result_is_null
			}
			if iA == -1 {
				iA = int64(1)
			}
			iB = iB % iA
			break
		}
		*(*Ti64)(unsafe.Pointer(pOut)) = iB
		(*TMem)(unsafe.Pointer(pOut)).Fflags = uint16(int32((*TMem)(unsafe.Pointer(pOut)).Fflags)&int32(-3520) | 4)
		goto _202
	_201:
		;
		if !((int32(type1)|int32(type2))&1 != 0) {
			goto _203
		}
		goto arithmetic_result_is_null
		goto _204
	_203:
		;
		type1 = _numericType(tls, pIn1)
		type2 = _numericType(tls, pIn2)
		if int32(type1)&int32(type2)&4 != 0 {
			goto int_math
		}
		goto fp_math
	fp_math:
		;
		rA = _sqlite3VdbeRealValue(tls, pIn1)
		rB = _sqlite3VdbeRealValue(tls, pIn2)
		switch int32((*TOp)(unsafe.Pointer(pOp)).Fopcode) {
		case int32(OP_Add):
			rB = rB + rA
		case int32(OP_Subtract):
			rB = rB - rA
		case int32(OP_Multiply):
			rB = float64(rB * rA)
		case int32(OP_Divide):
			if rA == libc.Float64FromInt32(0) {
				goto arithmetic_result_is_null
			}
			rB = rB / rA
		default:
			iA = _sqlite3VdbeIntValue(tls, pIn1)
			iB = _sqlite3VdbeIntValue(tls, pIn2)
			if iA == 0 {
				goto arithmetic_result_is_null
			}
			if iA == -1 {
				iA = int64(1)
			}
			rB = float64(iB % iA)
			break
		}
		if _sqlite3IsNaN(tls, rB) != 0 {
			goto arithmetic_result_is_null
		}
		*(*float64)(unsafe.Pointer(pOut)) = rB
		(*TMem)(unsafe.Pointer(pOut)).Fflags = uint16(int32((*TMem)(unsafe.Pointer(pOut)).Fflags)&int32(-3520) | 8)
	_204:
		;
	_202:
		;
		goto _188
		goto arithmetic_result_is_null
	arithmetic_result_is_null:
		;
		_sqlite3VdbeMemSetNull(tls, pOut)
		goto _188
	_32:
		;
		if (*TOp)(unsafe.Pointer(pOp)).Fp1 != 0 {
			_sqlite3VdbeMemSetInt64(tls, aMem+uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*56, 0)
		}
		goto _188
	_36:
		;
	_35:
		;
	_34:
		;
	_33:
		;
		pIn1 = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*56
		pIn2 = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp2)*56
		pOut = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp3)*56
		if (int32((*TMem)(unsafe.Pointer(pIn1)).Fflags)|int32((*TMem)(unsafe.Pointer(pIn2)).Fflags))&1 != 0 {
			_sqlite3VdbeMemSetNull(tls, pOut)
			goto _188
		}
		*(*Ti64)(unsafe.Pointer(bp + 8)) = _sqlite3VdbeIntValue(tls, pIn2)
		iB1 = _sqlite3VdbeIntValue(tls, pIn1)
		op = (*TOp)(unsafe.Pointer(pOp)).Fopcode
		if int32(op) == 103 {
			*(*Ti64)(unsafe.Pointer(bp + 8)) = *(*Ti64)(unsafe.Pointer(bp + 8)) & iB1
		} else {
			if int32(op) == 104 {
				*(*Ti64)(unsafe.Pointer(bp + 8)) = *(*Ti64)(unsafe.Pointer(bp + 8)) | iB1
			} else {
				if iB1 != 0 {
					if iB1 < 0 {
						op = uint8(int32(211) - int32(op))
						if iB1 > int64(-64) {
							v205 = -iB1
						} else {
							v205 = int64(64)
						}
						iB1 = v205
					}
					if iB1 >= 64 {
						if *(*Ti64)(unsafe.Pointer(bp + 8)) >= 0 || int32(op) == 105 {
							v189 = 0
						} else {
							v189 = -int32(1)
						}
						*(*Ti64)(unsafe.Pointer(bp + 8)) = int64(v189)
					} else {
						libc.X__builtin___memcpy_chk(tls, bp+16, bp+8, uint64(8), ^t__predefined_size_t(0))
						if int32(op) == 105 {
							*(*Tu64)(unsafe.Pointer(bp + 16)) = *(*Tu64)(unsafe.Pointer(bp + 16)) << uint64(iB1)
						} else {
							*(*Tu64)(unsafe.Pointer(bp + 16)) = *(*Tu64)(unsafe.Pointer(bp + 16)) >> uint64(iB1)
							if *(*Ti64)(unsafe.Pointer(bp + 8)) < 0 {
								*(*Tu64)(unsafe.Pointer(bp + 16)) = *(*Tu64)(unsafe.Pointer(bp + 16)) | uint64(18446744073709551615)<<(int64(64)-iB1)
							}
						}
						libc.X__builtin___memcpy_chk(tls, bp+8, bp+16, uint64(8), ^t__predefined_size_t(0))
					}
				}
			}
		}
		*(*Ti64)(unsafe.Pointer(pOut)) = *(*Ti64)(unsafe.Pointer(bp + 8))
		(*TMem)(unsafe.Pointer(pOut)).Fflags = uint16(int32((*TMem)(unsafe.Pointer(pOut)).Fflags)&int32(-3520) | 4)
		goto _188
	_37:
		;
		pIn1 = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*56
		_sqlite3VdbeMemIntegerify(tls, pIn1)
		*(*Tu64)(unsafe.Pointer(pIn1)) += uint64((*TOp)(unsafe.Pointer(pOp)).Fp2)
		goto _188
	_38:
		;
		pIn1 = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*56
		if int32((*TMem)(unsafe.Pointer(pIn1)).Fflags)&4 == 0 {
			if int32((*TMem)(unsafe.Pointer(pIn1)).Fflags)&8 != 0 {
				if v208 = *(*float64)(unsafe.Pointer(pIn1)) >= -libc.Float64FromFloat64(9.223372036854776e+18) && *(*float64)(unsafe.Pointer(pIn1)) < +libc.Float64FromFloat64(9.223372036854776e+18); v208 {
					v207 = _sqlite3RealToI64(tls, *(*float64)(unsafe.Pointer(pIn1)))
					ix = v207
				}
				if v208 && float64(v207) == *(*float64)(unsafe.Pointer(pIn1)) {
					*(*Ti64)(unsafe.Pointer(pIn1)) = ix
					(*TMem)(unsafe.Pointer(pIn1)).Fflags = uint16(int32((*TMem)(unsafe.Pointer(pIn1)).Fflags)&int32(-3520) | 4)
				}
			} else {
				_applyAffinity(tls, pIn1, int8(SQLITE_AFF_NUMERIC), encoding)
			}
			if int32((*TMem)(unsafe.Pointer(pIn1)).Fflags)&4 == 0 {
				if (*TOp)(unsafe.Pointer(pOp)).Fp2 == 0 {
					rc = int32(SQLITE_MISMATCH)
					goto abort_due_to_error
				} else {
					goto jump_to_p2
				}
			}
		}
		(*TMem)(unsafe.Pointer(pIn1)).Fflags = uint16(int32((*TMem)(unsafe.Pointer(pIn1)).Fflags)&int32(-3520) | 4)
		goto _188
	_39:
		;
		pIn1 = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*56
		if int32((*TMem)(unsafe.Pointer(pIn1)).Fflags)&int32(36) != 0 {
			_sqlite3VdbeMemRealify(tls, pIn1)
		}
		goto _188
	_40:
		;
		pIn1 = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*56
		if int32((*TMem)(unsafe.Pointer(pIn1)).Fflags)&1024 != 0 {
			v189 = _sqlite3VdbeMemExpandBlob(tls, pIn1)
		} else {
			v189 = 0
		}
		rc = v189
		if rc != 0 {
			goto abort_due_to_error
		}
		rc = _sqlite3VdbeMemCast(tls, pIn1, uint8((*TOp)(unsafe.Pointer(pOp)).Fp2), encoding)
		if rc != 0 {
			goto abort_due_to_error
		}
		goto _188
	_46:
		;
	_45:
		;
	_44:
		;
	_43:
		;
	_42:
		;
	_41:
		;
		pIn1 = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*56
		pIn3 = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp3)*56
		flags11 = (*TMem)(unsafe.Pointer(pIn1)).Fflags
		flags3 = (*TMem)(unsafe.Pointer(pIn3)).Fflags
		if int32(flags11)&int32(flags3)&4 != 0 {
			if *(*Ti64)(unsafe.Pointer(pIn3)) > *(*Ti64)(unsafe.Pointer(pIn1)) {
				if *(*uint8)(unsafe.Pointer(_sqlite3aGTb + uintptr((*TOp)(unsafe.Pointer(pOp)).Fopcode))) != 0 {
					goto jump_to_p2
				}
				iCompare = int32(1)
			} else {
				if *(*Ti64)(unsafe.Pointer(pIn3)) < *(*Ti64)(unsafe.Pointer(pIn1)) {
					if *(*uint8)(unsafe.Pointer(_sqlite3aLTb + uintptr((*TOp)(unsafe.Pointer(pOp)).Fopcode))) != 0 {
						goto jump_to_p2
					}
					iCompare = -int32(1)
				} else {
					if *(*uint8)(unsafe.Pointer(_sqlite3aEQb + uintptr((*TOp)(unsafe.Pointer(pOp)).Fopcode))) != 0 {
						goto jump_to_p2
					}
					iCompare = 0
				}
			}
			goto _188
		}
		if (int32(flags11)|int32(flags3))&1 != 0 {
			if int32((*TOp)(unsafe.Pointer(pOp)).Fp5)&128 != 0 {
				if int32(flags11)&int32(flags3)&1 != 0 && int32(flags3)&256 == 0 {
					res = 0
				} else {
					if int32(flags3)&1 != 0 {
						v189 = -int32(1)
					} else {
						v189 = int32(1)
					}
					res = v189
				}
			} else {
				if int32((*TOp)(unsafe.Pointer(pOp)).Fp5)&16 != 0 {
					goto jump_to_p2
				}
				iCompare = int32(1)
				goto _188
			}
		} else {
			affinity = int8(int32((*TOp)(unsafe.Pointer(pOp)).Fp5) & 71)
			if int32(affinity) >= 67 {
				if (int32(flags11)|int32(flags3))&2 != 0 {
					if int32(flags11)&int32(46) == 2 {
						_applyNumericAffinity(tls, unsafe.Pointer(pIn1), 0)
						flags3 = (*TMem)(unsafe.Pointer(pIn3)).Fflags
					}
					if int32(flags3)&int32(46) == 2 {
						_applyNumericAffinity(tls, unsafe.Pointer(pIn3), 0)
					}
				}
			} else {
				if int32(affinity) == 66 && (int32(flags11)|int32(flags3))&2 != 0 {
					if int32(flags11)&2 != 0 {
						v190 = pIn1 + 20
						*(*Tu16)(unsafe.Pointer(v190)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v190))) & int32(-45))
					} else {
						if int32(flags11)&int32(44) != 0 {
							_sqlite3VdbeMemStringify(tls, pIn1, encoding, uint8(1))
							flags11 = uint16(int32((*TMem)(unsafe.Pointer(pIn1)).Fflags)&int32(-3520) | int32(flags11)&3519)
							if pIn1 == pIn3 {
								flags3 = uint16(int32(flags11) | 2)
							}
						}
					}
					if int32(flags3)&2 != 0 {
						v190 = pIn3 + 20
						*(*Tu16)(unsafe.Pointer(v190)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v190))) & int32(-45))
					} else {
						if int32(flags3)&int32(44) != 0 {
							_sqlite3VdbeMemStringify(tls, pIn3, encoding, uint8(1))
							flags3 = uint16(int32((*TMem)(unsafe.Pointer(pIn3)).Fflags)&int32(-3520) | int32(flags3)&3519)
						}
					}
				}
			}
			res = _sqlite3MemCompare(tls, pIn3, pIn1, *(*uintptr)(unsafe.Pointer(pOp + 16)))
		}
		if res < 0 {
			res21 = int32(*(*uint8)(unsafe.Pointer(_sqlite3aLTb + uintptr((*TOp)(unsafe.Pointer(pOp)).Fopcode))))
		} else {
			if res == 0 {
				res21 = int32(*(*uint8)(unsafe.Pointer(_sqlite3aEQb + uintptr((*TOp)(unsafe.Pointer(pOp)).Fopcode))))
			} else {
				res21 = int32(*(*uint8)(unsafe.Pointer(_sqlite3aGTb + uintptr((*TOp)(unsafe.Pointer(pOp)).Fopcode))))
			}
		}
		iCompare = res
		(*TMem)(unsafe.Pointer(pIn3)).Fflags = flags3
		(*TMem)(unsafe.Pointer(pIn1)).Fflags = flags11
		if res21 != 0 {
			goto jump_to_p2
		}
		goto _188
	_47:
		;
		if iCompare == 0 {
			goto jump_to_p2
		}
		goto _188
	_48:
		;
		goto _188
	_49:
		;
		if int32((*TOp)(unsafe.Pointer(pOp)).Fp5)&1 == 0 {
			aPermute = uintptr(0)
		} else {
			aPermute = *(*uintptr)(unsafe.Pointer(pOp + uintptr(18446744073709551592) + 16)) + uintptr(1)*4
		}
		n2 = (*TOp)(unsafe.Pointer(pOp)).Fp3
		pKeyInfo = *(*uintptr)(unsafe.Pointer(pOp + 16))
		p11 = (*TOp)(unsafe.Pointer(pOp)).Fp1
		p21 = (*TOp)(unsafe.Pointer(pOp)).Fp2
		i = 0
		for {
			if !(i < n2) {
				break
			}
			if aPermute != 0 {
				v214 = *(*Tu32)(unsafe.Pointer(aPermute + uintptr(i)*4))
			} else {
				v214 = uint32(i)
			}
			idx = v214
			pColl = *(*uintptr)(unsafe.Pointer(pKeyInfo + 32 + uintptr(i)*8))
			bRev = int32(*(*Tu8)(unsafe.Pointer((*TKeyInfo)(unsafe.Pointer(pKeyInfo)).FaSortFlags + uintptr(i)))) & 1
			iCompare = _sqlite3MemCompare(tls, aMem+uintptr(uint32(p11)+idx)*56, aMem+uintptr(uint32(p21)+idx)*56, pColl)
			if iCompare != 0 {
				if int32(*(*Tu8)(unsafe.Pointer((*TKeyInfo)(unsafe.Pointer(pKeyInfo)).FaSortFlags + uintptr(i))))&2 != 0 && (int32((*(*TMem)(unsafe.Pointer(aMem + uintptr(uint32(p11)+idx)*56))).Fflags)&1 != 0 || int32((*(*TMem)(unsafe.Pointer(aMem + uintptr(uint32(p21)+idx)*56))).Fflags)&1 != 0) {
					iCompare = -iCompare
				}
				if bRev != 0 {
					iCompare = -iCompare
				}
				break
			}
			goto _213
		_213:
			;
			i = i + 1
		}
		goto _188
	_50:
		;
		if iCompare < 0 {
			pOp = aOp + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1-1)*24
		} else {
			if iCompare == 0 {
				pOp = aOp + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp2-1)*24
			} else {
				pOp = aOp + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp3-1)*24
			}
		}
		goto _188
	_52:
		;
	_51:
		;
		v11 = _sqlite3VdbeBooleanValue(tls, aMem+uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*56, int32(2))
		v21 = _sqlite3VdbeBooleanValue(tls, aMem+uintptr((*TOp)(unsafe.Pointer(pOp)).Fp2)*56, int32(2))
		if int32((*TOp)(unsafe.Pointer(pOp)).Fopcode) == 44 {
			v11 = int32(_and_logic[v11*3+v21])
		} else {
			v11 = int32(_or_logic[v11*3+v21])
		}
		pOut = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp3)*56
		if v11 == 2 {
			(*TMem)(unsafe.Pointer(pOut)).Fflags = uint16(int32((*TMem)(unsafe.Pointer(pOut)).Fflags)&int32(-3520) | 1)
		} else {
			*(*Ti64)(unsafe.Pointer(pOut)) = int64(v11)
			(*TMem)(unsafe.Pointer(pOut)).Fflags = uint16(int32((*TMem)(unsafe.Pointer(pOut)).Fflags)&int32(-3520) | 4)
		}
		goto _188
	_53:
		;
		_sqlite3VdbeMemSetInt64(tls, aMem+uintptr((*TOp)(unsafe.Pointer(pOp)).Fp2)*56, int64(_sqlite3VdbeBooleanValue(tls, aMem+uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*56, (*TOp)(unsafe.Pointer(pOp)).Fp3)^(*TOp)(unsafe.Pointer(pOp)).Fp4.Fi))
		goto _188
	_54:
		;
		pIn1 = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*56
		pOut = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp2)*56
		if int32((*TMem)(unsafe.Pointer(pIn1)).Fflags)&1 == 0 {
			_sqlite3VdbeMemSetInt64(tls, pOut, libc.BoolInt64(!(_sqlite3VdbeBooleanValue(tls, pIn1, 0) != 0)))
		} else {
			_sqlite3VdbeMemSetNull(tls, pOut)
		}
		goto _188
	_55:
		;
		pIn1 = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*56
		pOut = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp2)*56
		_sqlite3VdbeMemSetNull(tls, pOut)
		if int32((*TMem)(unsafe.Pointer(pIn1)).Fflags)&1 == 0 {
			(*TMem)(unsafe.Pointer(pOut)).Fflags = uint16(MEM_Int)
			*(*Ti64)(unsafe.Pointer(pOut)) = ^_sqlite3VdbeIntValue(tls, pIn1)
		}
		goto _188
	_56:
		;
		if (*TVdbe)(unsafe.Pointer(p)).FpFrame != 0 {
			iAddr = uint32(int32((int64(pOp) - int64((*TVdbe)(unsafe.Pointer(p)).FaOp)) / 24))
			if int32(*(*Tu8)(unsafe.Pointer((*TVdbeFrame)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FpFrame)).FaOnce + uintptr(iAddr/8))))&(int32(1)<<(iAddr&7)) != 0 {
				goto jump_to_p2
			}
			v190 = (*TVdbeFrame)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FpFrame)).FaOnce + uintptr(iAddr/8)
			*(*Tu8)(unsafe.Pointer(v190)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v190))) | int32(1)<<(iAddr&uint32(7)))
		} else {
			if (*(*TOp)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FaOp))).Fp1 == (*TOp)(unsafe.Pointer(pOp)).Fp1 {
				goto jump_to_p2
			}
		}
		(*TOp)(unsafe.Pointer(pOp)).Fp1 = (*(*TOp)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FaOp))).Fp1
		goto _188
	_57:
		;
		c = _sqlite3VdbeBooleanValue(tls, aMem+uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*56, (*TOp)(unsafe.Pointer(pOp)).Fp3)
		if c != 0 {
			goto jump_to_p2
		}
		goto _188
	_58:
		;
		c1 = libc.BoolInt32(!(_sqlite3VdbeBooleanValue(tls, aMem+uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*56, libc.BoolInt32(!((*TOp)(unsafe.Pointer(pOp)).Fp3 != 0))) != 0))
		if c1 != 0 {
			goto jump_to_p2
		}
		goto _188
	_59:
		;
		pIn1 = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*56
		if int32((*TMem)(unsafe.Pointer(pIn1)).Fflags)&1 != 0 {
			goto jump_to_p2
		}
		goto _188
	_60:
		;
		if (*TOp)(unsafe.Pointer(pOp)).Fp1 >= 0 {
			pC = *(*uintptr)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FapCsr + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*8))
			if (*TOp)(unsafe.Pointer(pOp)).Fp3 < int32((*TVdbeCursor)(unsafe.Pointer(pC)).FnHdrParsed) {
				serialType = *(*Tu32)(unsafe.Pointer(pC + 120 + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp3)*4))
				if serialType >= 12 {
					if serialType&1 != 0 {
						typeMask = uint16(0x04)
					} else {
						typeMask = uint16(0x08)
					}
				} else {
					typeMask = uint16(_aMask[serialType])
				}
			} else {
				typeMask = uint16(int32(1) << ((*TOp)(unsafe.Pointer(pOp)).Fp4.Fi - 1))
			}
		} else {
			typeMask = uint16(int32(1) << (Xsqlite3_value_type(tls, aMem+uintptr((*TOp)(unsafe.Pointer(pOp)).Fp3)*56) - 1))
		}
		if int32(typeMask)&int32((*TOp)(unsafe.Pointer(pOp)).Fp5) != 0 {
			goto jump_to_p2
		}
		goto _188
	_61:
		;
		if int32((*(*TMem)(unsafe.Pointer(aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*56))).Fflags)&1 != 0 || int32((*(*TMem)(unsafe.Pointer(aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp3)*56))).Fflags)&1 != 0 {
			_sqlite3VdbeMemSetNull(tls, aMem+uintptr((*TOp)(unsafe.Pointer(pOp)).Fp2)*56)
		} else {
			_sqlite3VdbeMemSetInt64(tls, aMem+uintptr((*TOp)(unsafe.Pointer(pOp)).Fp2)*56, 0)
		}
		goto _188
	_62:
		;
		pIn1 = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*56
		if int32((*TMem)(unsafe.Pointer(pIn1)).Fflags)&1 == 0 {
			goto jump_to_p2
		}
		goto _188
	_63:
		;
		pC1 = *(*uintptr)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FapCsr + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*8))
		if pC1 != 0 && (*TVdbeCursor)(unsafe.Pointer(pC1)).FnullRow != 0 {
			_sqlite3VdbeMemSetNull(tls, aMem+uintptr((*TOp)(unsafe.Pointer(pOp)).Fp3)*56)
			goto jump_to_p2
		}
		goto _188
	_64:
		;
		pC2 = *(*uintptr)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FapCsr + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*8))
		pOut = (*TVdbe)(unsafe.Pointer(p)).FaMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp3)*56
		if pC2 == 0 || int32((*TVdbeCursor)(unsafe.Pointer(pC2)).FeCurType) != CURTYPE_BTREE {
			_sqlite3VdbeMemSetNull(tls, pOut)
		} else {
			if (*TVdbeCursor)(unsafe.Pointer(pC2)).FdeferredMoveto != 0 {
				rc = _sqlite3VdbeFinishMoveto(tls, pC2)
				if rc != 0 {
					goto abort_due_to_error
				}
			}
			if _sqlite3BtreeEof(tls, *(*uintptr)(unsafe.Pointer(pC2 + 48))) != 0 {
				_sqlite3VdbeMemSetNull(tls, pOut)
			} else {
				_sqlite3VdbeMemSetInt64(tls, pOut, _sqlite3BtreeOffset(tls, *(*uintptr)(unsafe.Pointer(pC2 + 48))))
			}
		}
		goto _188
	_65:
		;
		pC3 = *(*uintptr)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FapCsr + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*8))
		p22 = uint32((*TOp)(unsafe.Pointer(pOp)).Fp2)
		goto op_column_restart
	op_column_restart:
		;
		aOffset = (*TVdbeCursor)(unsafe.Pointer(pC3)).FaOffset
		if (*TVdbeCursor)(unsafe.Pointer(pC3)).FcacheStatus != (*TVdbe)(unsafe.Pointer(p)).FcacheCtr {
			if (*TVdbeCursor)(unsafe.Pointer(pC3)).FnullRow != 0 {
				if int32((*TVdbeCursor)(unsafe.Pointer(pC3)).FeCurType) == 3 && (*TVdbeCursor)(unsafe.Pointer(pC3)).FseekResult > 0 {
					pReg = aMem + uintptr((*TVdbeCursor)(unsafe.Pointer(pC3)).FseekResult)*56
					v216 = uint32((*TMem)(unsafe.Pointer(pReg)).Fn)
					(*TVdbeCursor)(unsafe.Pointer(pC3)).FszRow = v216
					(*TVdbeCursor)(unsafe.Pointer(pC3)).FpayloadSize = v216
					(*TVdbeCursor)(unsafe.Pointer(pC3)).FaRow = (*TMem)(unsafe.Pointer(pReg)).Fz
				} else {
					pDest = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp3)*56
					_sqlite3VdbeMemSetNull(tls, pDest)
					goto op_column_out
				}
			} else {
				pCrsr = *(*uintptr)(unsafe.Pointer(pC3 + 48))
				if (*TVdbeCursor)(unsafe.Pointer(pC3)).FdeferredMoveto != 0 {
					if v208 = *(*uintptr)(unsafe.Pointer(pC3 + 16)) != 0; v208 {
						v216 = *(*Tu32)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pC3 + 16)) + uintptr(uint32(1)+p22)*4))
						iMap = v216
					}
					if v208 && v216 > 0 {
						pC3 = (*TVdbeCursor)(unsafe.Pointer(pC3)).FpAltCursor
						p22 = iMap - 1
						goto op_column_restart
					}
					rc = _sqlite3VdbeFinishMoveto(tls, pC3)
					if rc != 0 {
						goto abort_due_to_error
					}
				} else {
					if _sqlite3BtreeCursorHasMoved(tls, pCrsr) != 0 {
						rc = _sqlite3VdbeHandleMovedCursor(tls, pC3)
						if rc != 0 {
							goto abort_due_to_error
						}
						goto op_column_restart
					}
				}
				(*TVdbeCursor)(unsafe.Pointer(pC3)).FpayloadSize = _sqlite3BtreePayloadSize(tls, pCrsr)
				(*TVdbeCursor)(unsafe.Pointer(pC3)).FaRow = _sqlite3BtreePayloadFetch(tls, pCrsr, unsafe.Pointer(pC3+108))
			}
			(*TVdbeCursor)(unsafe.Pointer(pC3)).FcacheStatus = (*TVdbe)(unsafe.Pointer(p)).FcacheCtr
			v216 = uint32(*(*Tu8)(unsafe.Pointer((*TVdbeCursor)(unsafe.Pointer(pC3)).FaRow)))
			*(*Tu32)(unsafe.Pointer(aOffset)) = v216
			if v216 < 128 {
				(*TVdbeCursor)(unsafe.Pointer(pC3)).FiHdrOffset = uint32(1)
			} else {
				(*TVdbeCursor)(unsafe.Pointer(pC3)).FiHdrOffset = uint32(_sqlite3GetVarint32(tls, (*TVdbeCursor)(unsafe.Pointer(pC3)).FaRow, unsafe.Pointer(aOffset)))
			}
			(*TVdbeCursor)(unsafe.Pointer(pC3)).FnHdrParsed = uint16(0)
			if (*TVdbeCursor)(unsafe.Pointer(pC3)).FszRow < *(*Tu32)(unsafe.Pointer(aOffset)) {
				(*TVdbeCursor)(unsafe.Pointer(pC3)).FaRow = uintptr(0)
				(*TVdbeCursor)(unsafe.Pointer(pC3)).FszRow = uint32(0)
				if *(*Tu32)(unsafe.Pointer(aOffset)) > 98307 || *(*Tu32)(unsafe.Pointer(aOffset)) > (*TVdbeCursor)(unsafe.Pointer(pC3)).FpayloadSize {
					goto op_column_corrupt
				}
			} else {
				zData = (*TVdbeCursor)(unsafe.Pointer(pC3)).FaRow
				goto op_column_read_header
			}
		} else {
			if _sqlite3BtreeCursorHasMoved(tls, *(*uintptr)(unsafe.Pointer(pC3 + 48))) != 0 {
				rc = _sqlite3VdbeHandleMovedCursor(tls, pC3)
				if rc != 0 {
					goto abort_due_to_error
				}
				goto op_column_restart
			}
		}
		if !(uint32((*TVdbeCursor)(unsafe.Pointer(pC3)).FnHdrParsed) <= p22) {
			goto _220
		}
		if !((*TVdbeCursor)(unsafe.Pointer(pC3)).FiHdrOffset < *(*Tu32)(unsafe.Pointer(aOffset))) {
			goto _222
		}
		if (*TVdbeCursor)(unsafe.Pointer(pC3)).FaRow == 0 {
			*(*[56]byte)(unsafe.Pointer(bp + 24)) = [56]byte{}
			rc = _sqlite3VdbeMemFromBtreeZeroOffset(tls, *(*uintptr)(unsafe.Pointer(pC3 + 48)), *(*Tu32)(unsafe.Pointer(aOffset)), bp+24)
			if rc != SQLITE_OK {
				goto abort_due_to_error
			}
			zData = (*(*TMem)(unsafe.Pointer(bp + 24))).Fz
		} else {
			zData = (*TVdbeCursor)(unsafe.Pointer(pC3)).FaRow
		}
		goto op_column_read_header
	op_column_read_header:
		;
		i1 = int32((*TVdbeCursor)(unsafe.Pointer(pC3)).FnHdrParsed)
		offset64 = uint64(*(*Tu32)(unsafe.Pointer(aOffset + uintptr(i1)*4)))
		zHdr = zData + uintptr((*TVdbeCursor)(unsafe.Pointer(pC3)).FiHdrOffset)
		zEndHdr = zData + uintptr(*(*Tu32)(unsafe.Pointer(aOffset)))
		for cond := true; cond; cond = uint32(i1) <= p22 && zHdr < zEndHdr {
			v217 = uint32(*(*Tu8)(unsafe.Pointer(zHdr)))
			t = v217
			v216 = v217
			*(*Tu32)(unsafe.Pointer(pC3 + 120 + uintptr(i1)*4)) = v216
			if v216 < 128 {
				zHdr = zHdr + 1
				offset64 = offset64 + uint64(_sqlite3VdbeOneByteSerialTypeLen(tls, uint8(t)))
			} else {
				zHdr = zHdr + uintptr(_sqlite3GetVarint32(tls, zHdr, unsafe.Pointer(&t)))
				*(*Tu32)(unsafe.Pointer(pC3 + 120 + uintptr(i1)*4)) = t
				offset64 = offset64 + uint64(_sqlite3VdbeSerialTypeLen(tls, t))
			}
			i1 = i1 + 1
			v189 = i1
			*(*Tu32)(unsafe.Pointer(aOffset + uintptr(v189)*4)) = uint32(offset64 & uint64(4294967295))
		}
		if zHdr >= zEndHdr && (zHdr > zEndHdr || offset64 != uint64((*TVdbeCursor)(unsafe.Pointer(pC3)).FpayloadSize)) || offset64 > uint64((*TVdbeCursor)(unsafe.Pointer(pC3)).FpayloadSize) {
			if *(*Tu32)(unsafe.Pointer(aOffset)) == 0 {
				i1 = 0
				zHdr = zEndHdr
			} else {
				if (*TVdbeCursor)(unsafe.Pointer(pC3)).FaRow == 0 {
					_sqlite3VdbeMemRelease(tls, bp+24)
				}
				goto op_column_corrupt
			}
		}
		(*TVdbeCursor)(unsafe.Pointer(pC3)).FnHdrParsed = uint16(i1)
		(*TVdbeCursor)(unsafe.Pointer(pC3)).FiHdrOffset = uint32(int64(zHdr) - int64(zData))
		if (*TVdbeCursor)(unsafe.Pointer(pC3)).FaRow == 0 {
			_sqlite3VdbeMemRelease(tls, bp+24)
		}
		goto _223
	_222:
		;
		t = uint32(0)
	_223:
		;
		if uint32((*TVdbeCursor)(unsafe.Pointer(pC3)).FnHdrParsed) <= p22 {
			pDest = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp3)*56
			if int32((*TOp)(unsafe.Pointer(pOp)).Fp4type) == -int32(11) {
				_sqlite3VdbeMemShallowCopy(tls, pDest, *(*uintptr)(unsafe.Pointer(pOp + 16)), int32(MEM_Static))
			} else {
				_sqlite3VdbeMemSetNull(tls, pDest)
			}
			goto op_column_out
		}
		goto _221
	_220:
		;
		t = *(*Tu32)(unsafe.Pointer(pC3 + 120 + uintptr(p22)*4))
	_221:
		;
		pDest = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp3)*56
		if int32((*TMem)(unsafe.Pointer(pDest)).Fflags)&int32(36864) != 0 {
			_sqlite3VdbeMemSetNull(tls, pDest)
		}
		if (*TVdbeCursor)(unsafe.Pointer(pC3)).FszRow >= *(*Tu32)(unsafe.Pointer(aOffset + uintptr(p22+1)*4)) {
			zData = (*TVdbeCursor)(unsafe.Pointer(pC3)).FaRow + uintptr(*(*Tu32)(unsafe.Pointer(aOffset + uintptr(p22)*4)))
			switch t {
			case uint32(0):
				fallthrough
			case uint32(11):
				(*TMem)(unsafe.Pointer(pDest)).Fflags = uint16(MEM_Null)
			case uint32(1):
				*(*Ti64)(unsafe.Pointer(pDest)) = int64(int8(*(*Tu8)(unsafe.Pointer(zData))))
				(*TMem)(unsafe.Pointer(pDest)).Fflags = uint16(MEM_Int)
			case uint32(2):
				*(*Ti64)(unsafe.Pointer(pDest)) = int64(int32(256)*int32(int8(*(*Tu8)(unsafe.Pointer(zData)))) | int32(*(*Tu8)(unsafe.Pointer(zData + 1))))
				(*TMem)(unsafe.Pointer(pDest)).Fflags = uint16(MEM_Int)
			case uint32(3):
				*(*Ti64)(unsafe.Pointer(pDest)) = int64(int32(65536)*int32(int8(*(*Tu8)(unsafe.Pointer(zData)))) | int32(*(*Tu8)(unsafe.Pointer(zData + 1)))<<int32(8) | int32(*(*Tu8)(unsafe.Pointer(zData + 2))))
				(*TMem)(unsafe.Pointer(pDest)).Fflags = uint16(MEM_Int)
			case uint32(4):
				*(*Ti64)(unsafe.Pointer(pDest)) = int64(int32(uint32(*(*Tu8)(unsafe.Pointer(zData)))<<int32(24) | uint32(int32(*(*Tu8)(unsafe.Pointer(zData + 1)))<<int32(16)) | uint32(int32(*(*Tu8)(unsafe.Pointer(zData + 2)))<<int32(8)) | uint32(*(*Tu8)(unsafe.Pointer(zData + 3)))))
				(*TMem)(unsafe.Pointer(pDest)).Fflags = uint16(MEM_Int)
			case uint32(5):
				*(*Ti64)(unsafe.Pointer(pDest)) = int64(uint32(*(*Tu8)(unsafe.Pointer(zData + uintptr(2))))<<int32(24)|uint32(int32(*(*Tu8)(unsafe.Pointer(zData + uintptr(2) + 1)))<<int32(16))|uint32(int32(*(*Tu8)(unsafe.Pointer(zData + uintptr(2) + 2)))<<int32(8))|uint32(*(*Tu8)(unsafe.Pointer(zData + uintptr(2) + 3)))) + int64(4294967296)*int64(int32(256)*int32(int8(*(*Tu8)(unsafe.Pointer(zData))))|int32(*(*Tu8)(unsafe.Pointer(zData + 1))))
				(*TMem)(unsafe.Pointer(pDest)).Fflags = uint16(MEM_Int)
			case uint32(6):
				*(*Ti64)(unsafe.Pointer(pDest)) = int64(_sqlite3Get8byte(tls, unsafe.Pointer(zData)))
				(*TMem)(unsafe.Pointer(pDest)).Fflags = uint16(MEM_Int)
			case uint32(7):
				*(*Tu64)(unsafe.Pointer(bp + 80)) = _sqlite3Get8byte(tls, unsafe.Pointer(zData))
				if *(*Tu64)(unsafe.Pointer(bp + 80))&uint64(9218868437227405312) == uint64(9218868437227405312) && *(*Tu64)(unsafe.Pointer(bp + 80))&uint64(4503599627370495) != 0 {
					v189 = int32(MEM_Null)
				} else {
					v189 = int32(MEM_Real)
				}
				(*TMem)(unsafe.Pointer(pDest)).Fflags = uint16(v189)
				libc.X__builtin___memcpy_chk(tls, pDest, bp+80, uint64(8), ^t__predefined_size_t(0))
			case uint32(8):
				fallthrough
			case uint32(9):
				*(*Ti64)(unsafe.Pointer(pDest)) = int64(t - 8)
				(*TMem)(unsafe.Pointer(pDest)).Fflags = uint16(MEM_Int)
			case uint32(10):
				(*TMem)(unsafe.Pointer(pDest)).Fflags = uint16(1025)
				*(*int32)(unsafe.Pointer(&(*TMem)(unsafe.Pointer(pDest)).Fu)) = 0
				(*TMem)(unsafe.Pointer(pDest)).Fn = 0
			default:
				v189 = int32((t - uint32(12)) / uint32(2))
				len1 = v189
				(*TMem)(unsafe.Pointer(pDest)).Fn = v189
				(*TMem)(unsafe.Pointer(pDest)).Fenc = encoding
				if (*TMem)(unsafe.Pointer(pDest)).FszMalloc < len1+2 {
					if len1 > *(*int32)(unsafe.Pointer(db + 136)) {
						goto too_big
					}
					(*TMem)(unsafe.Pointer(pDest)).Fflags = uint16(MEM_Null)
					if _sqlite3VdbeMemGrow(tls, pDest, len1+2, 0) != 0 {
						goto no_mem
					}
				} else {
					(*TMem)(unsafe.Pointer(pDest)).Fz = (*TMem)(unsafe.Pointer(pDest)).FzMalloc
				}
				libc.X__builtin___memcpy_chk(tls, (*TMem)(unsafe.Pointer(pDest)).Fz, zData, uint64(len1), ^t__predefined_size_t(0))
				*(*int8)(unsafe.Pointer((*TMem)(unsafe.Pointer(pDest)).Fz + uintptr(len1))) = 0
				*(*int8)(unsafe.Pointer((*TMem)(unsafe.Pointer(pDest)).Fz + uintptr(len1+1))) = 0
				(*TMem)(unsafe.Pointer(pDest)).Fflags = _aFlag1[t&1]
			}
		} else {
			(*TMem)(unsafe.Pointer(pDest)).Fenc = encoding
			v229 = uint8(int32((*TOp)(unsafe.Pointer(pOp)).Fp5) & int32(192))
			p5 = v229
			if int32(v229) != 0 && (int32(p5) == 128 || t >= 12 && (t&1 == 0 || int32(p5) == 192)) || _sqlite3VdbeSerialTypeLen(tls, t) == 0 {
				_sqlite3VdbeSerialGet(tls, uintptr(unsafe.Pointer(&_sqlite3CtypeMap)), t, pDest)
			} else {
				rc = _vdbeColumnFromOverflow(tls, pC3, int32(p22), t, int64(*(*Tu32)(unsafe.Pointer(aOffset + uintptr(p22)*4))), (*TVdbe)(unsafe.Pointer(p)).FcacheCtr, colCacheCtr, pDest)
				if rc != 0 {
					if rc == 7 {
						goto no_mem
					}
					if rc == 18 {
						goto too_big
					}
					goto abort_due_to_error
				}
			}
		}
		goto op_column_out
	op_column_out:
		;
		goto _188
		goto op_column_corrupt
	op_column_corrupt:
		;
		if (*(*TOp)(unsafe.Pointer(aOp))).Fp3 > 0 {
			pOp = aOp + uintptr((*(*TOp)(unsafe.Pointer(aOp))).Fp3-1)*24
			goto _188
		} else {
			rc = _sqlite3CorruptError(tls, int32(100093))
			goto abort_due_to_error
		}
	_66:
		;
		pTab = *(*uintptr)(unsafe.Pointer(pOp + 16))
		aCol = (*TTable)(unsafe.Pointer(pTab)).FaCol
		pIn1 = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*56
		if (*TOp)(unsafe.Pointer(pOp)).Fp3 < 2 {
			i2 = 0
			nCol = int32((*TTable)(unsafe.Pointer(pTab)).FnCol)
		} else {
			i2 = (*TOp)(unsafe.Pointer(pOp)).Fp3 - 2
			nCol = i2 + 1
		}
		for {
			if !(i2 < nCol) {
				break
			}
			if int32((*(*TColumn)(unsafe.Pointer(aCol + uintptr(i2)*16))).FcolFlags)&96 != 0 && (*TOp)(unsafe.Pointer(pOp)).Fp3 < 2 {
				if int32((*(*TColumn)(unsafe.Pointer(aCol + uintptr(i2)*16))).FcolFlags)&32 != 0 {
					goto _230
				}
				if (*TOp)(unsafe.Pointer(pOp)).Fp3 != 0 {
					pIn1 += 56
					goto _230
				}
			}
			_applyAffinity(tls, pIn1, (*(*TColumn)(unsafe.Pointer(aCol + uintptr(i2)*16))).Faffinity, encoding)
			if int32((*TMem)(unsafe.Pointer(pIn1)).Fflags)&1 == 0 {
				switch int32(uint32(*(*uint8)(unsafe.Pointer(aCol + uintptr(i2)*16 + 8)) & 0xf0 >> 4)) {
				case int32(COLTYPE_BLOB):
					if int32((*TMem)(unsafe.Pointer(pIn1)).Fflags)&16 == 0 {
						goto vdbe_type_error
					}
				case int32(COLTYPE_INTEGER):
					fallthrough
				case int32(COLTYPE_INT):
					if int32((*TMem)(unsafe.Pointer(pIn1)).Fflags)&4 == 0 {
						goto vdbe_type_error
					}
				case int32(COLTYPE_TEXT):
					if int32((*TMem)(unsafe.Pointer(pIn1)).Fflags)&2 == 0 {
						goto vdbe_type_error
					}
				case int32(COLTYPE_REAL):
					if int32((*TMem)(unsafe.Pointer(pIn1)).Fflags)&4 != 0 {
						if *(*Ti64)(unsafe.Pointer(pIn1)) <= 140737488355327 && *(*Ti64)(unsafe.Pointer(pIn1)) >= -int64(140737488355328) {
							v190 = pIn1 + 20
							*(*Tu16)(unsafe.Pointer(v190)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v190))) | int32(32))
							v190 = pIn1 + 20
							*(*Tu16)(unsafe.Pointer(v190)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v190))) & int32(-5))
						} else {
							*(*float64)(unsafe.Pointer(pIn1)) = float64(*(*Ti64)(unsafe.Pointer(pIn1)))
							v190 = pIn1 + 20
							*(*Tu16)(unsafe.Pointer(v190)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v190))) | int32(8))
							v190 = pIn1 + 20
							*(*Tu16)(unsafe.Pointer(v190)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v190))) & int32(-5))
						}
					} else {
						if int32((*TMem)(unsafe.Pointer(pIn1)).Fflags)&int32(40) == 0 {
							goto vdbe_type_error
						}
					}
				default:
					break
				}
			}
			pIn1 += 56
			goto _230
		_230:
			;
			i2 = i2 + 1
		}
		goto _188
		goto vdbe_type_error
	vdbe_type_error:
		;
		_sqlite3VdbeError(tls, p, __ccgo_ts+6290, libc.VaList(bp+592, _vdbeMemTypeName(tls, pIn1), _sqlite3StdType[int32(uint32(*(*uint8)(unsafe.Pointer(aCol + uintptr(i2)*16 + 8))&0xf0>>4))-1], (*TTable)(unsafe.Pointer(pTab)).FzName, (*(*TColumn)(unsafe.Pointer(aCol + uintptr(i2)*16))).FzCnName))
		rc = int32(3091)
		goto abort_due_to_error
	_67:
		;
		zAffinity = *(*uintptr)(unsafe.Pointer(pOp + 16))
		pIn1 = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*56
		for int32(1) != 0 {
			_applyAffinity(tls, pIn1, *(*int8)(unsafe.Pointer(zAffinity)), encoding)
			if int32(*(*int8)(unsafe.Pointer(zAffinity))) == 69 && int32((*TMem)(unsafe.Pointer(pIn1)).Fflags)&4 != 0 {
				*(*float64)(unsafe.Pointer(pIn1)) = float64(*(*Ti64)(unsafe.Pointer(pIn1)))
				v190 = pIn1 + 20
				*(*Tu16)(unsafe.Pointer(v190)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v190))) | int32(8))
				v190 = pIn1 + 20
				*(*Tu16)(unsafe.Pointer(v190)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v190))) & int32(-7))
			}
			zAffinity = zAffinity + 1
			if int32(*(*int8)(unsafe.Pointer(zAffinity))) == 0 {
				break
			}
			pIn1 += 56
		}
		goto _188
	_68:
		;
		nData = uint64(0)
		nHdr = 0
		nZero = 0
		nField = (*TOp)(unsafe.Pointer(pOp)).Fp1
		zAffinity1 = *(*uintptr)(unsafe.Pointer(pOp + 16))
		pData0 = aMem + uintptr(nField)*56
		nField = (*TOp)(unsafe.Pointer(pOp)).Fp2
		pLast = pData0 + uintptr(nField-1)*56
		pOut = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp3)*56
		if zAffinity1 != 0 {
			pRec = pData0
			for cond := true; cond; cond = *(*int8)(unsafe.Pointer(zAffinity1)) != 0 {
				_applyAffinity(tls, pRec, *(*int8)(unsafe.Pointer(zAffinity1)), encoding)
				if int32(*(*int8)(unsafe.Pointer(zAffinity1))) == 69 && int32((*TMem)(unsafe.Pointer(pRec)).Fflags)&4 != 0 {
					v190 = pRec + 20
					*(*Tu16)(unsafe.Pointer(v190)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v190))) | int32(32))
					v190 = pRec + 20
					*(*Tu16)(unsafe.Pointer(v190)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v190))) & int32(-5))
				}
				zAffinity1 = zAffinity1 + 1
				pRec += 56
			}
		}
		pRec = pLast
		for cond := true; cond; cond = int32(1) != 0 {
			if int32((*TMem)(unsafe.Pointer(pRec)).Fflags)&1 != 0 {
				if int32((*TMem)(unsafe.Pointer(pRec)).Fflags)&1024 != 0 {
					(*TMem)(unsafe.Pointer(pRec)).FuTemp = uint32(10)
				} else {
					(*TMem)(unsafe.Pointer(pRec)).FuTemp = uint32(0)
				}
				nHdr = nHdr + 1
			} else {
				if int32((*TMem)(unsafe.Pointer(pRec)).Fflags)&int32(36) != 0 {
					i3 = *(*Ti64)(unsafe.Pointer(pRec))
					if i3 < 0 {
						uu = uint64(^i3)
					} else {
						uu = uint64(i3)
					}
					nHdr = nHdr + 1
					if uu <= 127 {
						if i3&1 == i3 && int32((*TVdbe)(unsafe.Pointer(p)).FminWriteFileFormat) >= 4 {
							(*TMem)(unsafe.Pointer(pRec)).FuTemp = uint32(8) + uint32(uu)
						} else {
							nData = nData + 1
							(*TMem)(unsafe.Pointer(pRec)).FuTemp = uint32(1)
						}
					} else {
						if uu <= 32767 {
							nData = nData + 2
							(*TMem)(unsafe.Pointer(pRec)).FuTemp = uint32(2)
						} else {
							if uu <= 8388607 {
								nData = nData + 3
								(*TMem)(unsafe.Pointer(pRec)).FuTemp = uint32(3)
							} else {
								if uu <= 2147483647 {
									nData = nData + 4
									(*TMem)(unsafe.Pointer(pRec)).FuTemp = uint32(4)
								} else {
									if uu <= 140737488355327 {
										nData = nData + 6
										(*TMem)(unsafe.Pointer(pRec)).FuTemp = uint32(5)
									} else {
										nData = nData + 8
										if int32((*TMem)(unsafe.Pointer(pRec)).Fflags)&32 != 0 {
											*(*float64)(unsafe.Pointer(pRec)) = float64(*(*Ti64)(unsafe.Pointer(pRec)))
											v190 = pRec + 20
											*(*Tu16)(unsafe.Pointer(v190)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v190))) & int32(-33))
											v190 = pRec + 20
											*(*Tu16)(unsafe.Pointer(v190)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v190))) | int32(8))
											(*TMem)(unsafe.Pointer(pRec)).FuTemp = uint32(7)
										} else {
											(*TMem)(unsafe.Pointer(pRec)).FuTemp = uint32(6)
										}
									}
								}
							}
						}
					}
				} else {
					if int32((*TMem)(unsafe.Pointer(pRec)).Fflags)&8 != 0 {
						nHdr = nHdr + 1
						nData = nData + 8
						(*TMem)(unsafe.Pointer(pRec)).FuTemp = uint32(7)
					} else {
						len11 = uint32((*TMem)(unsafe.Pointer(pRec)).Fn)
						serial_type = len11*2 + 12 + libc.BoolUint32(int32((*TMem)(unsafe.Pointer(pRec)).Fflags)&int32(2) != int32(0))
						if int32((*TMem)(unsafe.Pointer(pRec)).Fflags)&1024 != 0 {
							serial_type = serial_type + uint32(*(*int32)(unsafe.Pointer(&(*TMem)(unsafe.Pointer(pRec)).Fu)))*2
							if nData != 0 {
								if _sqlite3VdbeMemExpandBlob(tls, pRec) != 0 {
									goto no_mem
								}
								len11 = len11 + uint32(*(*int32)(unsafe.Pointer(&(*TMem)(unsafe.Pointer(pRec)).Fu)))
							} else {
								nZero = nZero + int64(*(*int32)(unsafe.Pointer(&(*TMem)(unsafe.Pointer(pRec)).Fu)))
							}
						}
						nData = nData + uint64(len11)
						nHdr = nHdr + _sqlite3VarintLen(tls, uint64(serial_type))
						(*TMem)(unsafe.Pointer(pRec)).FuTemp = serial_type
					}
				}
			}
			if pRec == pData0 {
				break
			}
			pRec -= 56
		}
		if nHdr <= 126 {
			nHdr = nHdr + 1
		} else {
			nVarint = _sqlite3VarintLen(tls, uint64(nHdr))
			nHdr = nHdr + nVarint
			if nVarint < _sqlite3VarintLen(tls, uint64(nHdr)) {
				nHdr = nHdr + 1
			}
		}
		nByte1 = int64(uint64(nHdr) + nData)
		if nByte1+nZero <= int64((*TMem)(unsafe.Pointer(pOut)).FszMalloc-7) {
			(*TMem)(unsafe.Pointer(pOut)).Fz = (*TMem)(unsafe.Pointer(pOut)).FzMalloc
		} else {
			if nByte1+nZero > int64(*(*int32)(unsafe.Pointer(db + 136))) {
				goto too_big
			}
			if _sqlite3VdbeMemClearAndResize(tls, pOut, int32(nByte1)+7) != 0 {
				goto no_mem
			}
		}
		(*TMem)(unsafe.Pointer(pOut)).Fn = int32(nByte1)
		(*TMem)(unsafe.Pointer(pOut)).Fflags = uint16(MEM_Blob)
		if nZero != 0 {
			*(*int32)(unsafe.Pointer(&(*TMem)(unsafe.Pointer(pOut)).Fu)) = int32(nZero)
			v190 = pOut + 20
			*(*Tu16)(unsafe.Pointer(v190)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v190))) | int32(1024))
		}
		zHdr1 = (*TMem)(unsafe.Pointer(pOut)).Fz
		zPayload = zHdr1 + uintptr(nHdr)
		if nHdr < 128 {
			v190 = zHdr1
			zHdr1 = zHdr1 + 1
			*(*Tu8)(unsafe.Pointer(v190)) = uint8(nHdr)
		} else {
			zHdr1 = zHdr1 + uintptr(_sqlite3PutVarint(tls, unsafe.Pointer(zHdr1), uint64(nHdr)))
		}
		pRec = pData0
		for int32(1) != 0 {
			serial_type = (*TMem)(unsafe.Pointer(pRec)).FuTemp
			if serial_type <= 7 {
				v190 = zHdr1
				zHdr1 = zHdr1 + 1
				*(*Tu8)(unsafe.Pointer(v190)) = uint8(serial_type)
				if serial_type == 0 {
				} else {
					if serial_type == 7 {
						libc.X__builtin___memcpy_chk(tls, bp+88, pRec, uint64(8), ^t__predefined_size_t(0))
					} else {
						*(*Tu64)(unsafe.Pointer(bp + 88)) = uint64(*(*Ti64)(unsafe.Pointer(pRec)))
					}
					len11 = uint32(_sqlite3SmallTypeSizes[serial_type])
					*(*Tu64)(unsafe.Pointer(bp + 88)) = _sqlite3BSwap64(tls, *(*Tu64)(unsafe.Pointer(bp + 88)))
					if int32(7) != 0 {
						*(*Tu64)(unsafe.Pointer(bp + 88)) = *(*Tu64)(unsafe.Pointer(bp + 88)) >> uint64(_aShift1[serial_type])
						libc.X__builtin___memcpy_chk(tls, zPayload, bp+88, uint64(8), ^t__predefined_size_t(0))
					} else {
						libc.X__builtin___memcpy_chk(tls, zPayload, bp+88+8-uintptr(len11), uint64(len11), ^t__predefined_size_t(0))
					}
					zPayload = zPayload + uintptr(len11)
				}
			} else {
				if serial_type < 128 {
					v190 = zHdr1
					zHdr1 = zHdr1 + 1
					*(*Tu8)(unsafe.Pointer(v190)) = uint8(serial_type)
					if serial_type >= 14 && (*TMem)(unsafe.Pointer(pRec)).Fn > 0 {
						libc.X__builtin___memcpy_chk(tls, zPayload, (*TMem)(unsafe.Pointer(pRec)).Fz, uint64((*TMem)(unsafe.Pointer(pRec)).Fn), ^t__predefined_size_t(0))
						zPayload = zPayload + uintptr((*TMem)(unsafe.Pointer(pRec)).Fn)
					}
				} else {
					zHdr1 = zHdr1 + uintptr(_sqlite3PutVarint(tls, unsafe.Pointer(zHdr1), uint64(serial_type)))
					if (*TMem)(unsafe.Pointer(pRec)).Fn != 0 {
						libc.X__builtin___memcpy_chk(tls, zPayload, (*TMem)(unsafe.Pointer(pRec)).Fz, uint64((*TMem)(unsafe.Pointer(pRec)).Fn), ^t__predefined_size_t(0))
						zPayload = zPayload + uintptr((*TMem)(unsafe.Pointer(pRec)).Fn)
					}
				}
			}
			if pRec == pLast {
				break
			}
			pRec += 56
		}
		goto _188
	_69:
		;
		pCrsr1 = *(*uintptr)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FapCsr + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*8)) + 48))
		if (*TOp)(unsafe.Pointer(pOp)).Fp3 != 0 {
			nEntry = _sqlite3BtreeRowCountEst(tls, pCrsr1)
		} else {
			nEntry = 0
			rc = _sqlite3BtreeCount(tls, db, pCrsr1, unsafe.Pointer(&nEntry))
			if rc != 0 {
				goto abort_due_to_error
			}
		}
		pOut = _out2Prerelease(tls, p, pOp)
		*(*Ti64)(unsafe.Pointer(pOut)) = nEntry
		goto check_for_interrupt
	_70:
		;
		p12 = (*TOp)(unsafe.Pointer(pOp)).Fp1
		zName = *(*uintptr)(unsafe.Pointer(pOp + 16))
		if p12 == SAVEPOINT_BEGIN {
			if (*Tsqlite3)(unsafe.Pointer(db)).FnVdbeWrite > 0 {
				_sqlite3VdbeError(tls, p, __ccgo_ts+6331, 0)
				rc = int32(SQLITE_BUSY)
			} else {
				nName = _sqlite3Strlen30(tls, zName)
				rc = _sqlite3VtabSavepoint(tls, db, SAVEPOINT_BEGIN, (*Tsqlite3)(unsafe.Pointer(db)).FnStatement+(*Tsqlite3)(unsafe.Pointer(db)).FnSavepoint)
				if rc != SQLITE_OK {
					goto abort_due_to_error
				}
				pNew = _sqlite3DbMallocRawNN(tls, db, uint64(uint64(32)+uint64(nName)+1))
				if pNew != 0 {
					(*TSavepoint)(unsafe.Pointer(pNew)).FzName = pNew + 1*32
					libc.X__builtin___memcpy_chk(tls, (*TSavepoint)(unsafe.Pointer(pNew)).FzName, zName, uint64(nName+1), ^t__predefined_size_t(0))
					if (*Tsqlite3)(unsafe.Pointer(db)).FautoCommit != 0 {
						(*Tsqlite3)(unsafe.Pointer(db)).FautoCommit = uint8(0)
						(*Tsqlite3)(unsafe.Pointer(db)).FisTransactionSavepoint = uint8(1)
					} else {
						(*Tsqlite3)(unsafe.Pointer(db)).FnSavepoint = (*Tsqlite3)(unsafe.Pointer(db)).FnSavepoint + 1
					}
					(*TSavepoint)(unsafe.Pointer(pNew)).FpNext = (*Tsqlite3)(unsafe.Pointer(db)).FpSavepoint
					(*Tsqlite3)(unsafe.Pointer(db)).FpSavepoint = pNew
					(*TSavepoint)(unsafe.Pointer(pNew)).FnDeferredCons = (*Tsqlite3)(unsafe.Pointer(db)).FnDeferredCons
					(*TSavepoint)(unsafe.Pointer(pNew)).FnDeferredImmCons = (*Tsqlite3)(unsafe.Pointer(db)).FnDeferredImmCons
				}
			}
		} else {
			iSavepoint = 0
			pSavepoint = (*Tsqlite3)(unsafe.Pointer(db)).FpSavepoint
			for {
				if !(pSavepoint != 0 && _sqlite3StrICmp(tls, (*TSavepoint)(unsafe.Pointer(pSavepoint)).FzName, zName) != 0) {
					break
				}
				iSavepoint = iSavepoint + 1
				goto _245
			_245:
				;
				pSavepoint = (*TSavepoint)(unsafe.Pointer(pSavepoint)).FpNext
			}
			if !(pSavepoint != 0) {
				_sqlite3VdbeError(tls, p, __ccgo_ts+6382, libc.VaList(bp+592, zName))
				rc = int32(SQLITE_ERROR)
			} else {
				if (*Tsqlite3)(unsafe.Pointer(db)).FnVdbeWrite > 0 && p12 == 1 {
					_sqlite3VdbeError(tls, p, __ccgo_ts+6404, 0)
					rc = int32(SQLITE_BUSY)
				} else {
					isTransaction = libc.BoolInt32((*TSavepoint)(unsafe.Pointer(pSavepoint)).FpNext == 0 && (*Tsqlite3)(unsafe.Pointer(db)).FisTransactionSavepoint != 0)
					if isTransaction != 0 && p12 == 1 {
						v189 = _sqlite3VdbeCheckFkDeferred(tls, p)
						rc = v189
						if v189 != SQLITE_OK {
							goto vdbe_return
						}
						(*Tsqlite3)(unsafe.Pointer(db)).FautoCommit = uint8(1)
						if _sqlite3VdbeHalt(tls, p) == 5 {
							(*TVdbe)(unsafe.Pointer(p)).Fpc = int32((int64(pOp) - int64(aOp)) / 24)
							(*Tsqlite3)(unsafe.Pointer(db)).FautoCommit = uint8(0)
							v189 = int32(5)
							rc = v189
							(*TVdbe)(unsafe.Pointer(p)).Frc = v189
							goto vdbe_return
						}
						rc = (*TVdbe)(unsafe.Pointer(p)).Frc
						if rc != 0 {
							(*Tsqlite3)(unsafe.Pointer(db)).FautoCommit = uint8(0)
						} else {
							(*Tsqlite3)(unsafe.Pointer(db)).FisTransactionSavepoint = uint8(0)
						}
					} else {
						iSavepoint = (*Tsqlite3)(unsafe.Pointer(db)).FnSavepoint - iSavepoint - 1
						if p12 == 2 {
							isSchemaChange = libc.BoolInt32((*Tsqlite3)(unsafe.Pointer(db)).FmDbFlags&1 != 0)
							ii1 = 0
							for {
								if !(ii1 < (*Tsqlite3)(unsafe.Pointer(db)).FnDb) {
									break
								}
								rc = _sqlite3BtreeTripAllCursors(tls, (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(ii1)*32))).FpBt, int32(516), libc.BoolInt32(isSchemaChange == 0))
								if rc != SQLITE_OK {
									goto abort_due_to_error
								}
								goto _248
							_248:
								;
								ii1 = ii1 + 1
							}
						} else {
							isSchemaChange = 0
						}
						ii1 = 0
						for {
							if !(ii1 < (*Tsqlite3)(unsafe.Pointer(db)).FnDb) {
								break
							}
							rc = _sqlite3BtreeSavepoint(tls, (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(ii1)*32))).FpBt, p12, iSavepoint)
							if rc != SQLITE_OK {
								goto abort_due_to_error
							}
							goto _249
						_249:
							;
							ii1 = ii1 + 1
						}
						if isSchemaChange != 0 {
							_sqlite3ExpirePreparedStatements(tls, db, 0)
							_sqlite3ResetAllSchemasOfConnection(tls, db)
							*(*Tu32)(unsafe.Pointer(db + 44)) |= uint32(DBFLAG_SchemaChange)
						}
					}
					if rc != 0 {
						goto abort_due_to_error
					}
					for (*Tsqlite3)(unsafe.Pointer(db)).FpSavepoint != pSavepoint {
						pTmp = (*Tsqlite3)(unsafe.Pointer(db)).FpSavepoint
						(*Tsqlite3)(unsafe.Pointer(db)).FpSavepoint = (*TSavepoint)(unsafe.Pointer(pTmp)).FpNext
						_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), pTmp)
						(*Tsqlite3)(unsafe.Pointer(db)).FnSavepoint = (*Tsqlite3)(unsafe.Pointer(db)).FnSavepoint - 1
					}
					if p12 == 1 {
						(*Tsqlite3)(unsafe.Pointer(db)).FpSavepoint = (*TSavepoint)(unsafe.Pointer(pSavepoint)).FpNext
						_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), pSavepoint)
						if !(isTransaction != 0) {
							(*Tsqlite3)(unsafe.Pointer(db)).FnSavepoint = (*Tsqlite3)(unsafe.Pointer(db)).FnSavepoint - 1
						}
					} else {
						(*Tsqlite3)(unsafe.Pointer(db)).FnDeferredCons = (*TSavepoint)(unsafe.Pointer(pSavepoint)).FnDeferredCons
						(*Tsqlite3)(unsafe.Pointer(db)).FnDeferredImmCons = (*TSavepoint)(unsafe.Pointer(pSavepoint)).FnDeferredImmCons
					}
					if !(isTransaction != 0) || p12 == 2 {
						rc = _sqlite3VtabSavepoint(tls, db, p12, iSavepoint)
						if rc != SQLITE_OK {
							goto abort_due_to_error
						}
					}
				}
			}
		}
		if rc != 0 {
			goto abort_due_to_error
		}
		if int32((*TVdbe)(unsafe.Pointer(p)).FeVdbeState) == 3 {
			rc = int32(SQLITE_DONE)
			goto vdbe_return
		}
		goto _188
	_71:
		;
		desiredAutoCommit = (*TOp)(unsafe.Pointer(pOp)).Fp1
		iRollback = (*TOp)(unsafe.Pointer(pOp)).Fp2
		if desiredAutoCommit != int32((*Tsqlite3)(unsafe.Pointer(db)).FautoCommit) {
			if iRollback != 0 {
				_sqlite3RollbackAll(tls, db, int32(516))
				(*Tsqlite3)(unsafe.Pointer(db)).FautoCommit = uint8(1)
			} else {
				if desiredAutoCommit != 0 && (*Tsqlite3)(unsafe.Pointer(db)).FnVdbeWrite > 0 {
					_sqlite3VdbeError(tls, p, __ccgo_ts+6458, 0)
					rc = int32(SQLITE_BUSY)
					goto abort_due_to_error
				} else {
					v189 = _sqlite3VdbeCheckFkDeferred(tls, p)
					rc = v189
					if v189 != SQLITE_OK {
						goto vdbe_return
					} else {
						(*Tsqlite3)(unsafe.Pointer(db)).FautoCommit = uint8(desiredAutoCommit)
					}
				}
			}
			if _sqlite3VdbeHalt(tls, p) == 5 {
				(*TVdbe)(unsafe.Pointer(p)).Fpc = int32((int64(pOp) - int64(aOp)) / 24)
				(*Tsqlite3)(unsafe.Pointer(db)).FautoCommit = uint8(int32(1) - desiredAutoCommit)
				v189 = int32(5)
				rc = v189
				(*TVdbe)(unsafe.Pointer(p)).Frc = v189
				goto vdbe_return
			}
			_sqlite3CloseSavepoints(tls, db)
			if (*TVdbe)(unsafe.Pointer(p)).Frc == SQLITE_OK {
				rc = int32(SQLITE_DONE)
			} else {
				rc = int32(SQLITE_ERROR)
			}
			goto vdbe_return
		} else {
			if !(desiredAutoCommit != 0) {
				v190 = __ccgo_ts + 6513
			} else {
				if iRollback != 0 {
					v193 = __ccgo_ts + 6561
				} else {
					v193 = __ccgo_ts + 6604
				}
				v190 = v193
			}
			_sqlite3VdbeError(tls, p, v190, 0)
			rc = int32(SQLITE_ERROR)
			goto abort_due_to_error
		}
	_72:
		;
		iMeta = 0
		if (*TOp)(unsafe.Pointer(pOp)).Fp2 != 0 && (*Tsqlite3)(unsafe.Pointer(db)).Fflags&uint64(8590983168) != 0 {
			if (*Tsqlite3)(unsafe.Pointer(db)).Fflags&1048576 != 0 {
				rc = int32(SQLITE_READONLY)
			} else {
				rc = int32(SQLITE_CORRUPT)
			}
			goto abort_due_to_error
		}
		pDb = (*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*32
		pBt = (*TDb)(unsafe.Pointer(pDb)).FpBt
		if pBt != 0 {
			rc = _sqlite3BtreeBeginTrans(tls, pBt, (*TOp)(unsafe.Pointer(pOp)).Fp2, unsafe.Pointer(&iMeta))
			if rc != SQLITE_OK {
				if rc&255 == 5 {
					(*TVdbe)(unsafe.Pointer(p)).Fpc = int32((int64(pOp) - int64(aOp)) / 24)
					(*TVdbe)(unsafe.Pointer(p)).Frc = rc
					goto vdbe_return
				}
				goto abort_due_to_error
			}
			if int32(Tbft(*(*uint16)(unsafe.Pointer(p + 200))&0x20>>5)) != 0 && (*TOp)(unsafe.Pointer(pOp)).Fp2 != 0 && (int32((*Tsqlite3)(unsafe.Pointer(db)).FautoCommit) == 0 || (*Tsqlite3)(unsafe.Pointer(db)).FnVdbeRead > 1) {
				if (*TVdbe)(unsafe.Pointer(p)).FiStatement == 0 {
					(*Tsqlite3)(unsafe.Pointer(db)).FnStatement = (*Tsqlite3)(unsafe.Pointer(db)).FnStatement + 1
					(*TVdbe)(unsafe.Pointer(p)).FiStatement = (*Tsqlite3)(unsafe.Pointer(db)).FnSavepoint + (*Tsqlite3)(unsafe.Pointer(db)).FnStatement
				}
				rc = _sqlite3VtabSavepoint(tls, db, SAVEPOINT_BEGIN, (*TVdbe)(unsafe.Pointer(p)).FiStatement-1)
				if rc == SQLITE_OK {
					rc = _sqlite3BtreeBeginStmt(tls, pBt, (*TVdbe)(unsafe.Pointer(p)).FiStatement)
				}
				(*TVdbe)(unsafe.Pointer(p)).FnStmtDefCons = (*Tsqlite3)(unsafe.Pointer(db)).FnDeferredCons
				(*TVdbe)(unsafe.Pointer(p)).FnStmtDefImmCons = (*Tsqlite3)(unsafe.Pointer(db)).FnDeferredImmCons
			}
		}
		if rc == SQLITE_OK && (*TOp)(unsafe.Pointer(pOp)).Fp5 != 0 && (iMeta != (*TOp)(unsafe.Pointer(pOp)).Fp3 || (*TSchema)(unsafe.Pointer((*TDb)(unsafe.Pointer(pDb)).FpSchema)).FiGeneration != (*TOp)(unsafe.Pointer(pOp)).Fp4.Fi) {
			_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), (*TVdbe)(unsafe.Pointer(p)).FzErrMsg)
			(*TVdbe)(unsafe.Pointer(p)).FzErrMsg = _sqlite3DbStrDup(tls, db, __ccgo_ts+6645)
			if (*TSchema)(unsafe.Pointer((*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*32))).FpSchema)).Fschema_cookie != iMeta {
				_sqlite3ResetOneSchema(tls, db, (*TOp)(unsafe.Pointer(pOp)).Fp1)
			}
			libc.SetBitFieldPtr16Uint32(p+200, uint32(1), 0, 0x3)
			rc = int32(SQLITE_SCHEMA)
			libc.SetBitFieldPtr16Uint32(p+200, uint32(0), 4, 0x10)
		}
		if rc != 0 {
			goto abort_due_to_error
		}
		goto _188
	_73:
		;
		iDb = (*TOp)(unsafe.Pointer(pOp)).Fp1
		iCookie = (*TOp)(unsafe.Pointer(pOp)).Fp3
		_sqlite3BtreeGetMeta(tls, (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb)*32))).FpBt, iCookie, unsafe.Pointer(&iMeta1))
		pOut = _out2Prerelease(tls, p, pOp)
		*(*Ti64)(unsafe.Pointer(pOut)) = int64(iMeta1)
		goto _188
	_74:
		;
		pDb1 = (*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*32
		rc = _sqlite3BtreeUpdateMeta(tls, (*TDb)(unsafe.Pointer(pDb1)).FpBt, (*TOp)(unsafe.Pointer(pOp)).Fp2, uint32((*TOp)(unsafe.Pointer(pOp)).Fp3))
		if (*TOp)(unsafe.Pointer(pOp)).Fp2 == 1 {
			*(*Tu32)(unsafe.Pointer((*TDb)(unsafe.Pointer(pDb1)).FpSchema)) = *(*Tu32)(unsafe.Pointer(pOp + 12)) - uint32((*TOp)(unsafe.Pointer(pOp)).Fp5)
			*(*Tu32)(unsafe.Pointer(db + 44)) |= uint32(DBFLAG_SchemaChange)
			_sqlite3FkClearTriggerCache(tls, db, (*TOp)(unsafe.Pointer(pOp)).Fp1)
		} else {
			if (*TOp)(unsafe.Pointer(pOp)).Fp2 == 2 {
				(*TSchema)(unsafe.Pointer((*TDb)(unsafe.Pointer(pDb1)).FpSchema)).Ffile_format = uint8((*TOp)(unsafe.Pointer(pOp)).Fp3)
			}
		}
		if (*TOp)(unsafe.Pointer(pOp)).Fp1 == 1 {
			_sqlite3ExpirePreparedStatements(tls, db, 0)
			libc.SetBitFieldPtr16Uint32(p+200, uint32(0), 0, 0x3)
		}
		if rc != 0 {
			goto abort_due_to_error
		}
		goto _188
	_77:
		;
		pCur = *(*uintptr)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FapCsr + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*8))
		if pCur != 0 && (*TVdbeCursor)(unsafe.Pointer(pCur)).FpgnoRoot == uint32((*TOp)(unsafe.Pointer(pOp)).Fp2) {
			_sqlite3BtreeClearCursor(tls, *(*uintptr)(unsafe.Pointer(pCur + 48)))
			goto open_cursor_set_hints
		}
	_76:
		;
	_75:
		;
		if int32(Tbft(*(*uint16)(unsafe.Pointer(p + 200))&0x3>>0)) == 1 {
			rc = int32(516)
			goto abort_due_to_error
		}
		nField1 = 0
		pKeyInfo1 = uintptr(0)
		p23 = uint32((*TOp)(unsafe.Pointer(pOp)).Fp2)
		iDb1 = (*TOp)(unsafe.Pointer(pOp)).Fp3
		pDb2 = (*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb1)*32
		pX = (*TDb)(unsafe.Pointer(pDb2)).FpBt
		if int32((*TOp)(unsafe.Pointer(pOp)).Fopcode) == 114 {
			wrFlag = int32(BTREE_WRCSR) | int32((*TOp)(unsafe.Pointer(pOp)).Fp5)&8
			if int32((*TSchema)(unsafe.Pointer((*TDb)(unsafe.Pointer(pDb2)).FpSchema)).Ffile_format) < int32((*TVdbe)(unsafe.Pointer(p)).FminWriteFileFormat) {
				(*TVdbe)(unsafe.Pointer(p)).FminWriteFileFormat = (*TSchema)(unsafe.Pointer((*TDb)(unsafe.Pointer(pDb2)).FpSchema)).Ffile_format
			}
			if int32((*TOp)(unsafe.Pointer(pOp)).Fp5)&16 != 0 {
				pIn2 = aMem + uintptr(p23)*56
				_sqlite3VdbeMemIntegerify(tls, pIn2)
				p23 = uint32(int32(*(*Ti64)(unsafe.Pointer(pIn2))))
			}
		} else {
			wrFlag = 0
		}
		if int32((*TOp)(unsafe.Pointer(pOp)).Fp4type) == -int32(9) {
			pKeyInfo1 = *(*uintptr)(unsafe.Pointer(pOp + 16))
			nField1 = int32((*TKeyInfo)(unsafe.Pointer(pKeyInfo1)).FnAllField)
		} else {
			if int32((*TOp)(unsafe.Pointer(pOp)).Fp4type) == -int32(3) {
				nField1 = (*TOp)(unsafe.Pointer(pOp)).Fp4.Fi
			}
		}
		pCur = _allocateCursor(tls, p, (*TOp)(unsafe.Pointer(pOp)).Fp1, nField1, uint8(CURTYPE_BTREE))
		if pCur == 0 {
			goto no_mem
		}
		(*TVdbeCursor)(unsafe.Pointer(pCur)).FiDb = int8(iDb1)
		(*TVdbeCursor)(unsafe.Pointer(pCur)).FnullRow = uint8(1)
		libc.SetBitFieldPtr8Uint32(pCur+8, uint32(1), 2, 0x4)
		(*TVdbeCursor)(unsafe.Pointer(pCur)).FpgnoRoot = p23
		rc = _sqlite3BtreeCursor(tls, pX, p23, wrFlag, pKeyInfo1, *(*uintptr)(unsafe.Pointer(pCur + 48)))
		(*TVdbeCursor)(unsafe.Pointer(pCur)).FpKeyInfo = pKeyInfo1
		(*TVdbeCursor)(unsafe.Pointer(pCur)).FisTable = libc.BoolUint8(int32((*TOp)(unsafe.Pointer(pOp)).Fp4type) != -int32(9))
		goto open_cursor_set_hints
	open_cursor_set_hints:
		;
		_sqlite3BtreeCursorHintFlags(tls, *(*uintptr)(unsafe.Pointer(pCur + 48)), uint32(int32((*TOp)(unsafe.Pointer(pOp)).Fp5)&int32(3)))
		if rc != 0 {
			goto abort_due_to_error
		}
		goto _188
	_78:
		;
		pOrig = *(*uintptr)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FapCsr + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp2)*8))
		pCx = _allocateCursor(tls, p, (*TOp)(unsafe.Pointer(pOp)).Fp1, int32((*TVdbeCursor)(unsafe.Pointer(pOrig)).FnField), uint8(CURTYPE_BTREE))
		if pCx == 0 {
			goto no_mem
		}
		(*TVdbeCursor)(unsafe.Pointer(pCx)).FnullRow = uint8(1)
		libc.SetBitFieldPtr8Uint32(pCx+8, uint32(1), 0, 0x1)
		(*TVdbeCursor)(unsafe.Pointer(pCx)).FpKeyInfo = (*TVdbeCursor)(unsafe.Pointer(pOrig)).FpKeyInfo
		(*TVdbeCursor)(unsafe.Pointer(pCx)).FisTable = (*TVdbeCursor)(unsafe.Pointer(pOrig)).FisTable
		(*TVdbeCursor)(unsafe.Pointer(pCx)).FpgnoRoot = (*TVdbeCursor)(unsafe.Pointer(pOrig)).FpgnoRoot
		libc.SetBitFieldPtr8Uint32(pCx+8, uint32(int32(TBool(*(*uint8)(unsafe.Pointer(pOrig + 8))&0x4>>2))), 2, 0x4)
		*(*uintptr)(unsafe.Pointer(pCx + 16)) = *(*uintptr)(unsafe.Pointer(pOrig + 16))
		libc.SetBitFieldPtr8Uint32(pCx+8, uint32(1), 3, 0x8)
		libc.SetBitFieldPtr8Uint32(pOrig+8, uint32(1), 3, 0x8)
		rc = _sqlite3BtreeCursor(tls, *(*uintptr)(unsafe.Pointer(pCx + 16)), (*TVdbeCursor)(unsafe.Pointer(pCx)).FpgnoRoot, int32(BTREE_WRCSR), (*TVdbeCursor)(unsafe.Pointer(pCx)).FpKeyInfo, *(*uintptr)(unsafe.Pointer(pCx + 48)))
		goto _188
	_80:
		;
	_79:
		;
		if (*TOp)(unsafe.Pointer(pOp)).Fp3 > 0 {
			(*(*TMem)(unsafe.Pointer(aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp3)*56))).Fn = 0
			(*(*TMem)(unsafe.Pointer(aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp3)*56))).Fz = __ccgo_ts + 1730
		}
		pCx1 = *(*uintptr)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FapCsr + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*8))
		if pCx1 != 0 && !(int32(TBool(*(*uint8)(unsafe.Pointer(pCx1 + 8))&0x8>>3)) != 0) && (*TOp)(unsafe.Pointer(pOp)).Fp2 <= int32((*TVdbeCursor)(unsafe.Pointer(pCx1)).FnField) {
			(*TVdbeCursor)(unsafe.Pointer(pCx1)).FseqCount = 0
			(*TVdbeCursor)(unsafe.Pointer(pCx1)).FcacheStatus = uint32(CACHE_STALE)
			rc = _sqlite3BtreeClearTable(tls, *(*uintptr)(unsafe.Pointer(pCx1 + 16)), int32((*TVdbeCursor)(unsafe.Pointer(pCx1)).FpgnoRoot), nil)
		} else {
			pCx1 = _allocateCursor(tls, p, (*TOp)(unsafe.Pointer(pOp)).Fp1, (*TOp)(unsafe.Pointer(pOp)).Fp2, uint8(CURTYPE_BTREE))
			if pCx1 == 0 {
				goto no_mem
			}
			libc.SetBitFieldPtr8Uint32(pCx1+8, uint32(1), 0, 0x1)
			rc = _sqlite3BtreeOpen(tls, (*Tsqlite3)(unsafe.Pointer(db)).FpVfs, uintptr(0), db, unsafe.Pointer(pCx1+16), int32(5)|int32((*TOp)(unsafe.Pointer(pOp)).Fp5), _vfsFlags)
			if rc == SQLITE_OK {
				rc = _sqlite3BtreeBeginTrans(tls, *(*uintptr)(unsafe.Pointer(pCx1 + 16)), int32(1), nil)
				if rc == SQLITE_OK {
					v193 = *(*uintptr)(unsafe.Pointer(pOp + 16))
					pKeyInfo2 = v193
					v190 = v193
					(*TVdbeCursor)(unsafe.Pointer(pCx1)).FpKeyInfo = v190
					if v190 != 0 {
						rc = _sqlite3BtreeCreateTable(tls, *(*uintptr)(unsafe.Pointer(pCx1 + 16)), unsafe.Pointer(pCx1+68), int32(BTREE_BLOBKEY)|int32((*TOp)(unsafe.Pointer(pOp)).Fp5))
						if rc == SQLITE_OK {
							rc = _sqlite3BtreeCursor(tls, *(*uintptr)(unsafe.Pointer(pCx1 + 16)), (*TVdbeCursor)(unsafe.Pointer(pCx1)).FpgnoRoot, int32(BTREE_WRCSR), pKeyInfo2, *(*uintptr)(unsafe.Pointer(pCx1 + 48)))
						}
						(*TVdbeCursor)(unsafe.Pointer(pCx1)).FisTable = uint8(0)
					} else {
						(*TVdbeCursor)(unsafe.Pointer(pCx1)).FpgnoRoot = uint32(SCHEMA_ROOT)
						rc = _sqlite3BtreeCursor(tls, *(*uintptr)(unsafe.Pointer(pCx1 + 16)), uint32(SCHEMA_ROOT), int32(BTREE_WRCSR), uintptr(0), *(*uintptr)(unsafe.Pointer(pCx1 + 48)))
						(*TVdbeCursor)(unsafe.Pointer(pCx1)).FisTable = uint8(1)
					}
				}
				libc.SetBitFieldPtr8Uint32(pCx1+8, libc.BoolUint32(int32((*TOp)(unsafe.Pointer(pOp)).Fp5) != int32(8)), 2, 0x4)
				if rc != 0 {
					_sqlite3BtreeClose(tls, *(*uintptr)(unsafe.Pointer(pCx1 + 16)))
					*(*uintptr)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FapCsr + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*8)) = uintptr(0)
				} else {
				}
			}
		}
		if rc != 0 {
			goto abort_due_to_error
		}
		(*TVdbeCursor)(unsafe.Pointer(pCx1)).FnullRow = uint8(1)
		goto _188
	_81:
		;
		pCx2 = _allocateCursor(tls, p, (*TOp)(unsafe.Pointer(pOp)).Fp1, (*TOp)(unsafe.Pointer(pOp)).Fp2, uint8(CURTYPE_SORTER))
		if pCx2 == 0 {
			goto no_mem
		}
		(*TVdbeCursor)(unsafe.Pointer(pCx2)).FpKeyInfo = *(*uintptr)(unsafe.Pointer(pOp + 16))
		rc = _sqlite3VdbeSorterInit(tls, db, (*TOp)(unsafe.Pointer(pOp)).Fp3, pCx2)
		if rc != 0 {
			goto abort_due_to_error
		}
		goto _188
	_82:
		;
		pC4 = *(*uintptr)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FapCsr + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*8))
		v190 = pC4 + 24
		v256 = *(*Ti64)(unsafe.Pointer(v190))
		*(*Ti64)(unsafe.Pointer(v190)) = *(*Ti64)(unsafe.Pointer(v190)) + 1
		if v256 == 0 {
			goto jump_to_p2
		}
		goto _188
	_83:
		;
		pCx3 = _allocateCursor(tls, p, (*TOp)(unsafe.Pointer(pOp)).Fp1, (*TOp)(unsafe.Pointer(pOp)).Fp3, uint8(CURTYPE_PSEUDO))
		if pCx3 == 0 {
			goto no_mem
		}
		(*TVdbeCursor)(unsafe.Pointer(pCx3)).FnullRow = uint8(1)
		(*TVdbeCursor)(unsafe.Pointer(pCx3)).FseekResult = (*TOp)(unsafe.Pointer(pOp)).Fp2
		(*TVdbeCursor)(unsafe.Pointer(pCx3)).FisTable = uint8(1)
		*(*uintptr)(unsafe.Pointer(pCx3 + 48)) = _sqlite3BtreeFakeValidCursor(tls)
		goto _188
	_84:
		;
		_sqlite3VdbeFreeCursor(tls, p, *(*uintptr)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FapCsr + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*8)))
		*(*uintptr)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FapCsr + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*8)) = uintptr(0)
		goto _188
	_88:
		;
	_87:
		;
	_86:
		;
	_85:
		;
		pC5 = *(*uintptr)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FapCsr + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*8))
		oc = int32((*TOp)(unsafe.Pointer(pOp)).Fopcode)
		eqOnly = 0
		(*TVdbeCursor)(unsafe.Pointer(pC5)).FnullRow = uint8(0)
		(*TVdbeCursor)(unsafe.Pointer(pC5)).FdeferredMoveto = uint8(0)
		(*TVdbeCursor)(unsafe.Pointer(pC5)).FcacheStatus = uint32(CACHE_STALE)
		if (*TVdbeCursor)(unsafe.Pointer(pC5)).FisTable != 0 {
			pIn3 = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp3)*56
			flags31 = (*TMem)(unsafe.Pointer(pIn3)).Fflags
			if int32(flags31)&int32(46) == 2 {
				_applyNumericAffinity(tls, unsafe.Pointer(pIn3), 0)
			}
			iKey = _sqlite3VdbeIntValue(tls, pIn3)
			newType = (*TMem)(unsafe.Pointer(pIn3)).Fflags
			(*TMem)(unsafe.Pointer(pIn3)).Fflags = flags31
			if int32(newType)&int32(36) == 0 {
				if int32(newType)&8 == 0 {
					if int32(newType)&1 != 0 || oc >= 23 {
						goto jump_to_p2
					} else {
						rc = _sqlite3BtreeLast(tls, *(*uintptr)(unsafe.Pointer(pC5 + 48)), unsafe.Pointer(&res1))
						if rc != SQLITE_OK {
							goto abort_due_to_error
						}
						goto seek_not_found
					}
				}
				c2 = _sqlite3IntFloatCompare(tls, iKey, *(*float64)(unsafe.Pointer(pIn3)))
				if c2 > 0 {
					if oc&1 == int32(0) {
						oc = oc - 1
					}
				} else {
					if c2 < 0 {
						if oc&1 == int32(1) {
							oc = oc + 1
						}
					}
				}
			}
			rc = _sqlite3BtreeTableMoveto(tls, *(*uintptr)(unsafe.Pointer(pC5 + 48)), int64(uint64(iKey)), 0, unsafe.Pointer(&res1))
			(*TVdbeCursor)(unsafe.Pointer(pC5)).FmovetoTarget = iKey
			if rc != SQLITE_OK {
				goto abort_due_to_error
			}
		} else {
			if _sqlite3BtreeCursorHasHint(tls, *(*uintptr)(unsafe.Pointer(pC5 + 48)), uint32(BTREE_SEEK_EQ)) != 0 {
				eqOnly = int32(1)
			}
			nField2 = (*TOp)(unsafe.Pointer(pOp)).Fp4.Fi
			(*(*TUnpackedRecord)(unsafe.Pointer(bp + 96))).FpKeyInfo = (*TVdbeCursor)(unsafe.Pointer(pC5)).FpKeyInfo
			(*(*TUnpackedRecord)(unsafe.Pointer(bp + 96))).FnField = uint16(nField2)
			if int32(1)&(oc-21) != 0 {
				v189 = -int32(1)
			} else {
				v189 = int32(1)
			}
			(*(*TUnpackedRecord)(unsafe.Pointer(bp + 96))).Fdefault_rc = int8(v189)
			(*(*TUnpackedRecord)(unsafe.Pointer(bp + 96))).FaMem = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp3)*56
			(*(*TUnpackedRecord)(unsafe.Pointer(bp + 96))).FeqSeen = uint8(0)
			rc = _sqlite3BtreeIndexMoveto(tls, *(*uintptr)(unsafe.Pointer(pC5 + 48)), bp+96, unsafe.Pointer(&res1))
			if rc != SQLITE_OK {
				goto abort_due_to_error
			}
			if eqOnly != 0 && int32((*(*TUnpackedRecord)(unsafe.Pointer(bp + 96))).FeqSeen) == 0 {
				goto seek_not_found
			}
		}
		if oc >= 23 {
			if res1 < 0 || res1 == 0 && oc == 24 {
				res1 = 0
				rc = _sqlite3BtreeNext(tls, *(*uintptr)(unsafe.Pointer(pC5 + 48)), 0)
				if rc != SQLITE_OK {
					if rc == 101 {
						rc = SQLITE_OK
						res1 = int32(1)
					} else {
						goto abort_due_to_error
					}
				}
			} else {
				res1 = 0
			}
		} else {
			if res1 > 0 || res1 == 0 && oc == 21 {
				res1 = 0
				rc = _sqlite3BtreePrevious(tls, *(*uintptr)(unsafe.Pointer(pC5 + 48)), 0)
				if rc != SQLITE_OK {
					if rc == 101 {
						rc = SQLITE_OK
						res1 = int32(1)
					} else {
						goto abort_due_to_error
					}
				}
			} else {
				res1 = _sqlite3BtreeEof(tls, *(*uintptr)(unsafe.Pointer(pC5 + 48)))
			}
		}
		goto seek_not_found
	seek_not_found:
		;
		if res1 != 0 {
			goto jump_to_p2
		} else {
			if eqOnly != 0 {
				pOp += 24
			}
		}
		goto _188
	_89:
		;
		pC6 = *(*uintptr)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FapCsr + uintptr((*(*TOp)(unsafe.Pointer(pOp + 1*24))).Fp1)*8))
		if !(_sqlite3BtreeCursorIsValidNN(tls, *(*uintptr)(unsafe.Pointer(pC6 + 48))) != 0) {
			goto _188
		}
		nStep = (*TOp)(unsafe.Pointer(pOp)).Fp1
		r1.FpKeyInfo = (*TVdbeCursor)(unsafe.Pointer(pC6)).FpKeyInfo
		r1.FnField = uint16(*(*int32)(unsafe.Pointer(pOp + 1*24 + 16)))
		r1.Fdefault_rc = 0
		r1.FaMem = aMem + uintptr((*(*TOp)(unsafe.Pointer(pOp + 1*24))).Fp3)*56
		res2 = 0
	_260:
		;
		if !(int32(1) != 0) {
			goto _259
		}
		rc = _sqlite3VdbeIdxKeyCompare(tls, db, pC6, unsafe.Pointer(&r1), unsafe.Pointer(&res2))
		if rc != 0 {
			goto abort_due_to_error
		}
		if !(res2 > 0 && int32((*TOp)(unsafe.Pointer(pOp)).Fp5) == 0) {
			goto _261
		}
		goto seekscan_search_fail
	seekscan_search_fail:
		;
		pOp += 24
		goto jump_to_p2
	_261:
		;
		if res2 >= 0 {
			goto jump_to_p2
			goto _259
		}
		if nStep <= 0 {
			goto _259
		}
		nStep = nStep - 1
		(*TVdbeCursor)(unsafe.Pointer(pC6)).FcacheStatus = uint32(CACHE_STALE)
		rc = _sqlite3BtreeNext(tls, *(*uintptr)(unsafe.Pointer(pC6 + 48)), 0)
		if rc != 0 {
			if rc == 101 {
				rc = SQLITE_OK
				goto seekscan_search_fail
			} else {
				goto abort_due_to_error
			}
		}
		goto _260
	_259:
		;
		goto _188
	_90:
		;
		pC7 = *(*uintptr)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FapCsr + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*8))
		if int32((*TVdbeCursor)(unsafe.Pointer(pC7)).FseekHit) < (*TOp)(unsafe.Pointer(pOp)).Fp2 {
			(*TVdbeCursor)(unsafe.Pointer(pC7)).FseekHit = uint16((*TOp)(unsafe.Pointer(pOp)).Fp2)
		} else {
			if int32((*TVdbeCursor)(unsafe.Pointer(pC7)).FseekHit) > (*TOp)(unsafe.Pointer(pOp)).Fp3 {
				(*TVdbeCursor)(unsafe.Pointer(pC7)).FseekHit = uint16((*TOp)(unsafe.Pointer(pOp)).Fp3)
			}
		}
		goto _188
	_91:
		;
		pC8 = *(*uintptr)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FapCsr + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*8))
		if int32((*TVdbeCursor)(unsafe.Pointer(pC8)).FseekHit) >= (*TOp)(unsafe.Pointer(pOp)).Fp4.Fi {
			goto _188
		}
	_94:
		;
	_93:
		;
	_92:
		;
		pC9 = *(*uintptr)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FapCsr + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*8))
		(*(*TUnpackedRecord)(unsafe.Pointer(bp + 136))).FaMem = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp3)*56
		(*(*TUnpackedRecord)(unsafe.Pointer(bp + 136))).FnField = uint16((*TOp)(unsafe.Pointer(pOp)).Fp4.Fi)
		if int32((*(*TUnpackedRecord)(unsafe.Pointer(bp + 136))).FnField) > 0 {
			(*(*TUnpackedRecord)(unsafe.Pointer(bp + 136))).FpKeyInfo = (*TVdbeCursor)(unsafe.Pointer(pC9)).FpKeyInfo
			(*(*TUnpackedRecord)(unsafe.Pointer(bp + 136))).Fdefault_rc = 0
			rc = _sqlite3BtreeIndexMoveto(tls, *(*uintptr)(unsafe.Pointer(pC9 + 48)), bp+136, unsafe.Pointer(pC9+36))
		} else {
			if int32((*TMem)(unsafe.Pointer((*(*TUnpackedRecord)(unsafe.Pointer(bp + 136))).FaMem)).Fflags)&1024 != 0 {
				v189 = _sqlite3VdbeMemExpandBlob(tls, (*(*TUnpackedRecord)(unsafe.Pointer(bp + 136))).FaMem)
			} else {
				v189 = 0
			}
			rc = v189
			if rc != 0 {
				goto no_mem
			}
			pIdxKey = _sqlite3VdbeAllocUnpackedRecord(tls, (*TVdbeCursor)(unsafe.Pointer(pC9)).FpKeyInfo)
			if pIdxKey == 0 {
				goto no_mem
			}
			_sqlite3VdbeRecordUnpack(tls, (*TMem)(unsafe.Pointer((*(*TUnpackedRecord)(unsafe.Pointer(bp + 136))).FaMem)).Fn, (*TMem)(unsafe.Pointer((*(*TUnpackedRecord)(unsafe.Pointer(bp + 136))).FaMem)).Fz, pIdxKey)
			(*TUnpackedRecord)(unsafe.Pointer(pIdxKey)).Fdefault_rc = 0
			rc = _sqlite3BtreeIndexMoveto(tls, *(*uintptr)(unsafe.Pointer(pC9 + 48)), pIdxKey, unsafe.Pointer(pC9+36))
			_sqlite3DbFreeNN(tls, unsafe.Pointer(db), pIdxKey)
		}
		if rc != SQLITE_OK {
			goto abort_due_to_error
		}
		alreadyExists = libc.BoolInt32((*TVdbeCursor)(unsafe.Pointer(pC9)).FseekResult == 0)
		(*TVdbeCursor)(unsafe.Pointer(pC9)).FnullRow = uint8(int32(1) - alreadyExists)
		(*TVdbeCursor)(unsafe.Pointer(pC9)).FdeferredMoveto = uint8(0)
		(*TVdbeCursor)(unsafe.Pointer(pC9)).FcacheStatus = uint32(CACHE_STALE)
		if int32((*TOp)(unsafe.Pointer(pOp)).Fopcode) == 28 {
			if alreadyExists != 0 {
				goto jump_to_p2
			}
		} else {
			if !(alreadyExists != 0) {
				goto jump_to_p2
			}
			if int32((*TOp)(unsafe.Pointer(pOp)).Fopcode) == 26 {
				ii2 = 0
				for {
					if !(ii2 < int32((*(*TUnpackedRecord)(unsafe.Pointer(bp + 136))).FnField)) {
						break
					}
					if int32((*(*TMem)(unsafe.Pointer((*(*TUnpackedRecord)(unsafe.Pointer(bp + 136))).FaMem + uintptr(ii2)*56))).Fflags)&1 != 0 {
						goto jump_to_p2
					}
					goto _263
				_263:
					;
					ii2 = ii2 + 1
				}
			}
			if int32((*TOp)(unsafe.Pointer(pOp)).Fopcode) == 25 {
				(*TVdbeCursor)(unsafe.Pointer(pC9)).FseekHit = uint16((*TOp)(unsafe.Pointer(pOp)).Fp4.Fi)
			}
		}
		goto _188
	_96:
		;
		pIn3 = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp3)*56
		if int32((*TMem)(unsafe.Pointer(pIn3)).Fflags)&int32(36) == 0 {
			x1 = *(*TMem)(unsafe.Pointer(pIn3))
			if int32(x1.Fflags)&2 != 0 {
				_applyNumericAffinity(tls, unsafe.Pointer(&x1), int32(1))
			}
			if int32(x1.Fflags)&4 != 0 {
				iKey1 = *(*Ti64)(unsafe.Add(unsafe.Pointer(&x1.Fu), 0))
			} else {
				if v208 = int32(x1.Fflags)&8 == 0 || *(*float64)(unsafe.Add(unsafe.Pointer(&x1.Fu), 0)) < -libc.Float64FromFloat64(9.223372036854776e+18) || *(*float64)(unsafe.Add(unsafe.Pointer(&x1.Fu), 0)) > float64(9.223372036854775e+18); !v208 {
					v256 = _sqlite3RealToI64(tls, *(*float64)(unsafe.Add(unsafe.Pointer(&x1.Fu), 0)))
					iKey1 = v256
				}
				if v208 || float64(v256) != *(*float64)(unsafe.Add(unsafe.Pointer(&x1.Fu), 0)) {
					goto jump_to_p2
				}
			}
			goto notExistsWithKey
		}
	_95:
		;
		pIn3 = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp3)*56
		iKey1 = *(*Ti64)(unsafe.Pointer(pIn3))
		goto notExistsWithKey
	notExistsWithKey:
		;
		pC10 = *(*uintptr)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FapCsr + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*8))
		pCrsr2 = *(*uintptr)(unsafe.Pointer(pC10 + 48))
		res3 = 0
		rc = _sqlite3BtreeTableMoveto(tls, pCrsr2, iKey1, 0, unsafe.Pointer(&res3))
		(*TVdbeCursor)(unsafe.Pointer(pC10)).FmovetoTarget = iKey1
		(*TVdbeCursor)(unsafe.Pointer(pC10)).FnullRow = uint8(0)
		(*TVdbeCursor)(unsafe.Pointer(pC10)).FcacheStatus = uint32(CACHE_STALE)
		(*TVdbeCursor)(unsafe.Pointer(pC10)).FdeferredMoveto = uint8(0)
		(*TVdbeCursor)(unsafe.Pointer(pC10)).FseekResult = res3
		if res3 != 0 {
			if (*TOp)(unsafe.Pointer(pOp)).Fp2 == 0 {
				rc = _sqlite3CorruptError(tls, int32(102391))
			} else {
				goto jump_to_p2
			}
		}
		if rc != 0 {
			goto abort_due_to_error
		}
		goto _188
	_97:
		;
		pOut = _out2Prerelease(tls, p, pOp)
		v190 = *(*uintptr)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FapCsr + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*8)) + 24
		v256 = *(*Ti64)(unsafe.Pointer(v190))
		*(*Ti64)(unsafe.Pointer(v190)) = *(*Ti64)(unsafe.Pointer(v190)) + 1
		*(*Ti64)(unsafe.Pointer(pOut)) = v256
		goto _188
	_98:
		;
		*(*Ti64)(unsafe.Pointer(bp + 176)) = 0
		res4 = 0
		pOut = _out2Prerelease(tls, p, pOp)
		pC11 = *(*uintptr)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FapCsr + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*8))
		if !(int32(TBool(*(*uint8)(unsafe.Pointer(pC11 + 8))&0x2>>1)) != 0) {
			rc = _sqlite3BtreeLast(tls, *(*uintptr)(unsafe.Pointer(pC11 + 48)), unsafe.Pointer(&res4))
			if rc != SQLITE_OK {
				goto abort_due_to_error
			}
			if res4 != 0 {
				*(*Ti64)(unsafe.Pointer(bp + 176)) = int64(1)
			} else {
				*(*Ti64)(unsafe.Pointer(bp + 176)) = _sqlite3BtreeIntegerKey(tls, *(*uintptr)(unsafe.Pointer(pC11 + 48)))
				if *(*Ti64)(unsafe.Pointer(bp + 176)) >= int64(9223372036854775807) {
					libc.SetBitFieldPtr8Uint32(pC11+8, uint32(1), 1, 0x2)
				} else {
					*(*Ti64)(unsafe.Pointer(bp + 176)) = *(*Ti64)(unsafe.Pointer(bp + 176)) + 1
				}
			}
		}
		if (*TOp)(unsafe.Pointer(pOp)).Fp3 != 0 {
			if (*TVdbe)(unsafe.Pointer(p)).FpFrame != 0 {
				pFrame1 = (*TVdbe)(unsafe.Pointer(p)).FpFrame
				for {
					if !((*TVdbeFrame)(unsafe.Pointer(pFrame1)).FpParent != 0) {
						break
					}
					goto _268
				_268:
					;
					pFrame1 = (*TVdbeFrame)(unsafe.Pointer(pFrame1)).FpParent
				}
				pMem = (*TVdbeFrame)(unsafe.Pointer(pFrame1)).FaMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp3)*56
			} else {
				pMem = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp3)*56
			}
			_sqlite3VdbeMemIntegerify(tls, pMem)
			if *(*Ti64)(unsafe.Pointer(pMem)) == int64(9223372036854775807) || int32(TBool(*(*uint8)(unsafe.Pointer(pC11 + 8))&0x2>>1)) != 0 {
				rc = int32(SQLITE_FULL)
				goto abort_due_to_error
			}
			if *(*Ti64)(unsafe.Pointer(bp + 176)) < *(*Ti64)(unsafe.Pointer(pMem))+1 {
				*(*Ti64)(unsafe.Pointer(bp + 176)) = *(*Ti64)(unsafe.Pointer(pMem)) + 1
			}
			*(*Ti64)(unsafe.Pointer(pMem)) = *(*Ti64)(unsafe.Pointer(bp + 176))
		}
		if int32(TBool(*(*uint8)(unsafe.Pointer(pC11 + 8))&0x2>>1)) != 0 {
			cnt1 = 0
			for {
				Xsqlite3_randomness(tls, int32(8), bp+176)
				*(*Ti64)(unsafe.Pointer(bp + 176)) = *(*Ti64)(unsafe.Pointer(bp + 176)) & int64(4611686018427387903)
				*(*Ti64)(unsafe.Pointer(bp + 176)) = *(*Ti64)(unsafe.Pointer(bp + 176)) + 1
				goto _272
			_272:
				;
				v189 = _sqlite3BtreeTableMoveto(tls, *(*uintptr)(unsafe.Pointer(pC11 + 48)), int64(uint64(*(*Ti64)(unsafe.Pointer(bp + 176)))), 0, unsafe.Pointer(&res4))
				rc = v189
				if v208 = v189 == SQLITE_OK && res4 == 0; v208 {
					cnt1 = cnt1 + 1
					v192 = cnt1
				}
				if !(v208 && v192 < 100) {
					break
				}
			}
			if rc != 0 {
				goto abort_due_to_error
			}
			if res4 == 0 {
				rc = int32(SQLITE_FULL)
				goto abort_due_to_error
			}
		}
		(*TVdbeCursor)(unsafe.Pointer(pC11)).FdeferredMoveto = uint8(0)
		(*TVdbeCursor)(unsafe.Pointer(pC11)).FcacheStatus = uint32(CACHE_STALE)
		*(*Ti64)(unsafe.Pointer(pOut)) = *(*Ti64)(unsafe.Pointer(bp + 176))
		goto _188
	_99:
		;
		pData = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp2)*56
		pC12 = *(*uintptr)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FapCsr + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*8))
		pKey = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp3)*56
		x2.FnKey = *(*Ti64)(unsafe.Pointer(pKey))
		if int32((*TOp)(unsafe.Pointer(pOp)).Fp4type) == -int32(5) && ((*Tsqlite3)(unsafe.Pointer(db)).FxPreUpdateCallback != 0 || (*Tsqlite3)(unsafe.Pointer(db)).FxUpdateCallback != 0) {
			zDb = (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr((*TVdbeCursor)(unsafe.Pointer(pC12)).FiDb)*32))).FzDbSName
			pTab1 = *(*uintptr)(unsafe.Pointer(pOp + 16))
		} else {
			pTab1 = uintptr(0)
			zDb = uintptr(0)
		}
		if pTab1 != 0 {
			if (*Tsqlite3)(unsafe.Pointer(db)).FxPreUpdateCallback != 0 && !(int32((*TOp)(unsafe.Pointer(pOp)).Fp5)&int32(4) != 0) {
				_sqlite3VdbePreUpdateHook(tls, p, pC12, int32(SQLITE_INSERT), zDb, pTab1, x2.FnKey, (*TOp)(unsafe.Pointer(pOp)).Fp2, -int32(1))
			}
			if (*Tsqlite3)(unsafe.Pointer(db)).FxUpdateCallback == 0 || (*TTable)(unsafe.Pointer(pTab1)).FaCol == 0 {
				pTab1 = uintptr(0)
			}
		}
		if int32((*TOp)(unsafe.Pointer(pOp)).Fp5)&64 != 0 {
			goto _188
		}
		if int32((*TOp)(unsafe.Pointer(pOp)).Fp5)&1 != 0 {
			(*TVdbe)(unsafe.Pointer(p)).FnChange = (*TVdbe)(unsafe.Pointer(p)).FnChange + 1
			if int32((*TOp)(unsafe.Pointer(pOp)).Fp5)&32 != 0 {
				(*Tsqlite3)(unsafe.Pointer(db)).FlastRowid = x2.FnKey
			}
		}
		x2.FpData = (*TMem)(unsafe.Pointer(pData)).Fz
		x2.FnData = (*TMem)(unsafe.Pointer(pData)).Fn
		if int32((*TOp)(unsafe.Pointer(pOp)).Fp5)&16 != 0 {
			v189 = (*TVdbeCursor)(unsafe.Pointer(pC12)).FseekResult
		} else {
			v189 = 0
		}
		seekResult = v189
		if int32((*TMem)(unsafe.Pointer(pData)).Fflags)&1024 != 0 {
			x2.FnZero = *(*int32)(unsafe.Pointer(&(*TMem)(unsafe.Pointer(pData)).Fu))
		} else {
			x2.FnZero = 0
		}
		x2.FpKey = uintptr(0)
		rc = _sqlite3BtreeInsert(tls, *(*uintptr)(unsafe.Pointer(pC12 + 48)), unsafe.Pointer(&x2), int32((*TOp)(unsafe.Pointer(pOp)).Fp5)&int32(138), seekResult)
		(*TVdbeCursor)(unsafe.Pointer(pC12)).FdeferredMoveto = uint8(0)
		(*TVdbeCursor)(unsafe.Pointer(pC12)).FcacheStatus = uint32(CACHE_STALE)
		colCacheCtr = colCacheCtr + 1
		if rc != 0 {
			goto abort_due_to_error
		}
		if pTab1 != 0 {
			if int32((*TOp)(unsafe.Pointer(pOp)).Fp5)&4 != 0 {
				v189 = int32(SQLITE_UPDATE)
			} else {
				v189 = int32(SQLITE_INSERT)
			}
			(*(*func(*libc.TLS, uintptr, int32, uintptr, uintptr, Tsqlite_int64))(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3)(unsafe.Pointer(db)).FxUpdateCallback})))(tls, (*Tsqlite3)(unsafe.Pointer(db)).FpUpdateArg, v189, zDb, (*TTable)(unsafe.Pointer(pTab1)).FzName, x2.FnKey)
		}
		goto _188
	_100:
		;
		pDest1 = *(*uintptr)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FapCsr + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*8))
		pSrc = *(*uintptr)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FapCsr + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp2)*8))
		if (*TOp)(unsafe.Pointer(pOp)).Fp3 != 0 {
			v205 = *(*Ti64)(unsafe.Pointer(aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp3)*56))
		} else {
			v205 = 0
		}
		iKey2 = v205
		rc = _sqlite3BtreeTransferRow(tls, *(*uintptr)(unsafe.Pointer(pDest1 + 48)), *(*uintptr)(unsafe.Pointer(pSrc + 48)), iKey2)
		if rc != SQLITE_OK {
			goto abort_due_to_error
		}
		goto _188
	_101:
		;
		opflags = (*TOp)(unsafe.Pointer(pOp)).Fp2
		pC13 = *(*uintptr)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FapCsr + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*8))
		if int32((*TOp)(unsafe.Pointer(pOp)).Fp4type) == -int32(5) && ((*Tsqlite3)(unsafe.Pointer(db)).FxPreUpdateCallback != 0 || (*Tsqlite3)(unsafe.Pointer(db)).FxUpdateCallback != 0) {
			zDb1 = (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr((*TVdbeCursor)(unsafe.Pointer(pC13)).FiDb)*32))).FzDbSName
			pTab2 = *(*uintptr)(unsafe.Pointer(pOp + 16))
			if int32((*TOp)(unsafe.Pointer(pOp)).Fp5)&2 != 0 && (*TVdbeCursor)(unsafe.Pointer(pC13)).FisTable != 0 {
				(*TVdbeCursor)(unsafe.Pointer(pC13)).FmovetoTarget = _sqlite3BtreeIntegerKey(tls, *(*uintptr)(unsafe.Pointer(pC13 + 48)))
			}
		} else {
			zDb1 = uintptr(0)
			pTab2 = uintptr(0)
		}
		if (*Tsqlite3)(unsafe.Pointer(db)).FxPreUpdateCallback != 0 && pTab2 != 0 {
			if opflags&4 != 0 {
				v189 = int32(SQLITE_UPDATE)
			} else {
				v189 = int32(SQLITE_DELETE)
			}
			_sqlite3VdbePreUpdateHook(tls, p, pC13, v189, zDb1, pTab2, (*TVdbeCursor)(unsafe.Pointer(pC13)).FmovetoTarget, (*TOp)(unsafe.Pointer(pOp)).Fp3, -int32(1))
		}
		if opflags&64 != 0 {
			goto _188
		}
		rc = _sqlite3BtreeDelete(tls, *(*uintptr)(unsafe.Pointer(pC13 + 48)), uint8((*TOp)(unsafe.Pointer(pOp)).Fp5))
		(*TVdbeCursor)(unsafe.Pointer(pC13)).FcacheStatus = uint32(CACHE_STALE)
		colCacheCtr = colCacheCtr + 1
		(*TVdbeCursor)(unsafe.Pointer(pC13)).FseekResult = 0
		if rc != 0 {
			goto abort_due_to_error
		}
		if opflags&1 != 0 {
			(*TVdbe)(unsafe.Pointer(p)).FnChange = (*TVdbe)(unsafe.Pointer(p)).FnChange + 1
			if (*Tsqlite3)(unsafe.Pointer(db)).FxUpdateCallback != 0 && pTab2 != 0 && (*TTable)(unsafe.Pointer(pTab2)).FtabFlags&128 == 0 {
				(*(*func(*libc.TLS, uintptr, int32, uintptr, uintptr, Tsqlite_int64))(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3)(unsafe.Pointer(db)).FxUpdateCallback})))(tls, (*Tsqlite3)(unsafe.Pointer(db)).FpUpdateArg, int32(SQLITE_DELETE), zDb1, (*TTable)(unsafe.Pointer(pTab2)).FzName, (*TVdbeCursor)(unsafe.Pointer(pC13)).FmovetoTarget)
			}
		}
		goto _188
	_102:
		;
		_sqlite3VdbeSetChanges(tls, db, (*TVdbe)(unsafe.Pointer(p)).FnChange)
		(*TVdbe)(unsafe.Pointer(p)).FnChange = 0
		goto _188
	_103:
		;
		pC14 = *(*uintptr)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FapCsr + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*8))
		pIn3 = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp3)*56
		nKeyCol = (*TOp)(unsafe.Pointer(pOp)).Fp4.Fi
		res5 = 0
		rc = _sqlite3VdbeSorterCompare(tls, pC14, pIn3, nKeyCol, unsafe.Pointer(&res5))
		if rc != 0 {
			goto abort_due_to_error
		}
		if res5 != 0 {
			goto jump_to_p2
		}
		goto _188
	_104:
		;
		pOut = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp2)*56
		pC15 = *(*uintptr)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FapCsr + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*8))
		rc = _sqlite3VdbeSorterRowkey(tls, pC15, pOut)
		if rc != 0 {
			goto abort_due_to_error
		}
		(*TVdbeCursor)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FapCsr + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp3)*8)))).FcacheStatus = uint32(CACHE_STALE)
		goto _188
	_105:
		;
		pOut = _out2Prerelease(tls, p, pOp)
		pC16 = *(*uintptr)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FapCsr + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*8))
		pCrsr3 = *(*uintptr)(unsafe.Pointer(pC16 + 48))
		n3 = _sqlite3BtreePayloadSize(tls, pCrsr3)
		if n3 > uint32(*(*int32)(unsafe.Pointer(db + 136))) {
			goto too_big
		}
		rc = _sqlite3VdbeMemFromBtreeZeroOffset(tls, pCrsr3, n3, pOut)
		if rc != 0 {
			goto abort_due_to_error
		}
		if !((*TOp)(unsafe.Pointer(pOp)).Fp3 != 0) {
			if int32((*TMem)(unsafe.Pointer(pOut)).Fflags)&16384 != 0 && _sqlite3VdbeMemMakeWriteable(tls, pOut) != 0 {
				goto no_mem
			}
		}
		goto _188
	_106:
		;
		pOut = _out2Prerelease(tls, p, pOp)
		pC17 = *(*uintptr)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FapCsr + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*8))
		if (*TVdbeCursor)(unsafe.Pointer(pC17)).FnullRow != 0 {
			(*TMem)(unsafe.Pointer(pOut)).Fflags = uint16(MEM_Null)
			goto _188
		} else {
			if (*TVdbeCursor)(unsafe.Pointer(pC17)).FdeferredMoveto != 0 {
				*(*Ti64)(unsafe.Pointer(bp + 184)) = (*TVdbeCursor)(unsafe.Pointer(pC17)).FmovetoTarget
			} else {
				if int32((*TVdbeCursor)(unsafe.Pointer(pC17)).FeCurType) == 2 {
					pVtab = (*Tsqlite3_vtab_cursor)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pC17 + 48)))).FpVtab
					pModule = (*Tsqlite3_vtab)(unsafe.Pointer(pVtab)).FpModule
					rc = (*(*func(*libc.TLS, uintptr, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_module)(unsafe.Pointer(pModule)).FxRowid})))(tls, *(*uintptr)(unsafe.Pointer(pC17 + 48)), bp+184)
					_sqlite3VtabImportErrmsg(tls, p, pVtab)
					if rc != 0 {
						goto abort_due_to_error
					}
				} else {
					rc = _sqlite3VdbeCursorRestore(tls, pC17)
					if rc != 0 {
						goto abort_due_to_error
					}
					if (*TVdbeCursor)(unsafe.Pointer(pC17)).FnullRow != 0 {
						(*TMem)(unsafe.Pointer(pOut)).Fflags = uint16(MEM_Null)
						goto _188
					}
					*(*Ti64)(unsafe.Pointer(bp + 184)) = _sqlite3BtreeIntegerKey(tls, *(*uintptr)(unsafe.Pointer(pC17 + 48)))
				}
			}
		}
		*(*Ti64)(unsafe.Pointer(pOut)) = *(*Ti64)(unsafe.Pointer(bp + 184))
		goto _188
	_107:
		;
		pC18 = *(*uintptr)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FapCsr + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*8))
		if pC18 == 0 {
			pC18 = _allocateCursor(tls, p, (*TOp)(unsafe.Pointer(pOp)).Fp1, int32(1), uint8(CURTYPE_PSEUDO))
			if pC18 == 0 {
				goto no_mem
			}
			(*TVdbeCursor)(unsafe.Pointer(pC18)).FseekResult = 0
			(*TVdbeCursor)(unsafe.Pointer(pC18)).FisTable = uint8(1)
			libc.SetBitFieldPtr8Uint32(pC18+8, uint32(1), 3, 0x8)
			*(*uintptr)(unsafe.Pointer(pC18 + 48)) = _sqlite3BtreeFakeValidCursor(tls)
		}
		(*TVdbeCursor)(unsafe.Pointer(pC18)).FnullRow = libc.BoolUint8((*TOp)(unsafe.Pointer(pOp)).Fp2 == int32(0))
		(*TVdbeCursor)(unsafe.Pointer(pC18)).FcacheStatus = uint32(CACHE_STALE)
		if int32((*TVdbeCursor)(unsafe.Pointer(pC18)).FeCurType) == CURTYPE_BTREE {
			_sqlite3BtreeClearCursor(tls, *(*uintptr)(unsafe.Pointer(pC18 + 48)))
		}
		goto _188
	_109:
		;
	_108:
		;
		pC19 = *(*uintptr)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FapCsr + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*8))
		pCrsr4 = *(*uintptr)(unsafe.Pointer(pC19 + 48))
		res6 = 0
		if int32((*TOp)(unsafe.Pointer(pOp)).Fopcode) == 138 {
			(*TVdbeCursor)(unsafe.Pointer(pC19)).FseekResult = -int32(1)
			if _sqlite3BtreeCursorIsValidNN(tls, pCrsr4) != 0 {
				goto _188
			}
		}
		rc = _sqlite3BtreeLast(tls, pCrsr4, unsafe.Pointer(&res6))
		(*TVdbeCursor)(unsafe.Pointer(pC19)).FnullRow = uint8(res6)
		(*TVdbeCursor)(unsafe.Pointer(pC19)).FdeferredMoveto = uint8(0)
		(*TVdbeCursor)(unsafe.Pointer(pC19)).FcacheStatus = uint32(CACHE_STALE)
		if rc != 0 {
			goto abort_due_to_error
		}
		if (*TOp)(unsafe.Pointer(pOp)).Fp2 > 0 {
			if res6 != 0 {
				goto jump_to_p2
			}
		}
		goto _188
	_110:
		;
		pC20 = *(*uintptr)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FapCsr + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*8))
		pCrsr5 = *(*uintptr)(unsafe.Pointer(pC20 + 48))
		rc = _sqlite3BtreeFirst(tls, pCrsr5, unsafe.Pointer(&res7))
		if rc != 0 {
			goto abort_due_to_error
		}
		if res7 != 0 {
			sz = int64(-int32(1))
		} else {
			sz = _sqlite3BtreeRowCountEst(tls, pCrsr5)
			sz = int64(_sqlite3LogEst(tls, uint64(sz)))
		}
		res7 = libc.BoolInt32(sz >= int64((*TOp)(unsafe.Pointer(pOp)).Fp3) && sz <= int64((*TOp)(unsafe.Pointer(pOp)).Fp4.Fi))
		if res7 != 0 {
			goto jump_to_p2
		}
		goto _188
	_112:
		;
	_111:
		;
		*(*Tu32)(unsafe.Pointer(p + 212 + 2*4)) = *(*Tu32)(unsafe.Pointer(p + 212 + 2*4)) + 1
	_113:
		;
		pC21 = *(*uintptr)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FapCsr + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*8))
		res8 = int32(1)
		if int32((*TVdbeCursor)(unsafe.Pointer(pC21)).FeCurType) == 1 {
			rc = _sqlite3VdbeSorterRewind(tls, pC21, unsafe.Pointer(&res8))
		} else {
			pCrsr6 = *(*uintptr)(unsafe.Pointer(pC21 + 48))
			rc = _sqlite3BtreeFirst(tls, pCrsr6, unsafe.Pointer(&res8))
			(*TVdbeCursor)(unsafe.Pointer(pC21)).FdeferredMoveto = uint8(0)
			(*TVdbeCursor)(unsafe.Pointer(pC21)).FcacheStatus = uint32(CACHE_STALE)
		}
		if rc != 0 {
			goto abort_due_to_error
		}
		(*TVdbeCursor)(unsafe.Pointer(pC21)).FnullRow = uint8(res8)
		if (*TOp)(unsafe.Pointer(pOp)).Fp2 > 0 {
			if res8 != 0 {
				goto jump_to_p2
			}
		}
		goto _188
	_114:
		;
		pC22 = *(*uintptr)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FapCsr + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*8))
		pCrsr7 = *(*uintptr)(unsafe.Pointer(pC22 + 48))
		rc = _sqlite3BtreeIsEmpty(tls, pCrsr7, unsafe.Pointer(&res9))
		if rc != 0 {
			goto abort_due_to_error
		}
		if res9 != 0 {
			goto jump_to_p2
		}
		goto _188
	_117:
		;
		pC23 = *(*uintptr)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FapCsr + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*8))
		rc = _sqlite3VdbeSorterNext(tls, db, pC23)
		goto next_tail
	_115:
		;
		pC23 = *(*uintptr)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FapCsr + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*8))
		rc = _sqlite3BtreePrevious(tls, *(*uintptr)(unsafe.Pointer(pC23 + 48)), (*TOp)(unsafe.Pointer(pOp)).Fp3)
		goto next_tail
	_116:
		;
		pC23 = *(*uintptr)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FapCsr + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*8))
		rc = _sqlite3BtreeNext(tls, *(*uintptr)(unsafe.Pointer(pC23 + 48)), (*TOp)(unsafe.Pointer(pOp)).Fp3)
		goto next_tail
	next_tail:
		;
		(*TVdbeCursor)(unsafe.Pointer(pC23)).FcacheStatus = uint32(CACHE_STALE)
		if rc == SQLITE_OK {
			(*TVdbeCursor)(unsafe.Pointer(pC23)).FnullRow = uint8(0)
			*(*Tu32)(unsafe.Pointer(p + 212 + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp5)*4)) = *(*Tu32)(unsafe.Pointer(p + 212 + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp5)*4)) + 1
			goto jump_to_p2_and_check_for_interrupt
		}
		if rc != 101 {
			goto abort_due_to_error
		}
		rc = SQLITE_OK
		(*TVdbeCursor)(unsafe.Pointer(pC23)).FnullRow = uint8(1)
		goto check_for_interrupt
	_118:
		;
		pC24 = *(*uintptr)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FapCsr + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*8))
		pIn2 = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp2)*56
		if int32((*TOp)(unsafe.Pointer(pOp)).Fp5)&1 != 0 {
			(*TVdbe)(unsafe.Pointer(p)).FnChange = (*TVdbe)(unsafe.Pointer(p)).FnChange + 1
		}
		if int32((*TMem)(unsafe.Pointer(pIn2)).Fflags)&1024 != 0 {
			v189 = _sqlite3VdbeMemExpandBlob(tls, pIn2)
		} else {
			v189 = 0
		}
		rc = v189
		if rc != 0 {
			goto abort_due_to_error
		}
		x3.FnKey = int64((*TMem)(unsafe.Pointer(pIn2)).Fn)
		x3.FpKey = (*TMem)(unsafe.Pointer(pIn2)).Fz
		x3.FaMem = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp3)*56
		x3.FnMem = uint16((*TOp)(unsafe.Pointer(pOp)).Fp4.Fi)
		if int32((*TOp)(unsafe.Pointer(pOp)).Fp5)&16 != 0 {
			v189 = (*TVdbeCursor)(unsafe.Pointer(pC24)).FseekResult
		} else {
			v189 = 0
		}
		rc = _sqlite3BtreeInsert(tls, *(*uintptr)(unsafe.Pointer(pC24 + 48)), unsafe.Pointer(&x3), int32((*TOp)(unsafe.Pointer(pOp)).Fp5)&int32(138), v189)
		(*TVdbeCursor)(unsafe.Pointer(pC24)).FcacheStatus = uint32(CACHE_STALE)
		if rc != 0 {
			goto abort_due_to_error
		}
		goto _188
	_119:
		;
		pC25 = *(*uintptr)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FapCsr + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*8))
		pIn2 = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp2)*56
		if int32((*TMem)(unsafe.Pointer(pIn2)).Fflags)&1024 != 0 {
			v189 = _sqlite3VdbeMemExpandBlob(tls, pIn2)
		} else {
			v189 = 0
		}
		rc = v189
		if rc != 0 {
			goto abort_due_to_error
		}
		rc = _sqlite3VdbeSorterWrite(tls, pC25, pIn2)
		if rc != 0 {
			goto abort_due_to_error
		}
		goto _188
	_120:
		;
		pC26 = *(*uintptr)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FapCsr + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*8))
		pCrsr8 = *(*uintptr)(unsafe.Pointer(pC26 + 48))
		(*(*TUnpackedRecord)(unsafe.Pointer(bp + 192))).FpKeyInfo = (*TVdbeCursor)(unsafe.Pointer(pC26)).FpKeyInfo
		(*(*TUnpackedRecord)(unsafe.Pointer(bp + 192))).FnField = (*TOp)(unsafe.Pointer(pOp)).Fp5
		(*(*TUnpackedRecord)(unsafe.Pointer(bp + 192))).Fdefault_rc = 0
		(*(*TUnpackedRecord)(unsafe.Pointer(bp + 192))).FaMem = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp2)*56
		rc = _sqlite3BtreeIndexMoveto(tls, pCrsr8, bp+192, unsafe.Pointer(&res10))
		if rc != 0 {
			goto abort_due_to_error
		}
		if res10 != 0 {
			rc = _sqlite3VdbeFindIndexKey(tls, pCrsr8, *(*uintptr)(unsafe.Pointer(pOp + 16)), bp+192, unsafe.Pointer(&res10), 0)
			if rc != SQLITE_OK {
				goto abort_due_to_error
			}
			if res10 != 0 {
				if !(_sqlite3WritableSchema(tls, db) != 0) {
					rc = _sqlite3ReportError(tls, int32(779), int32(103516), __ccgo_ts+6673)
					goto abort_due_to_error
				}
				(*TVdbeCursor)(unsafe.Pointer(pC26)).FcacheStatus = uint32(CACHE_STALE)
				(*TVdbeCursor)(unsafe.Pointer(pC26)).FseekResult = 0
				goto _188
			}
		}
		if (*TOp)(unsafe.Pointer(pOp)).Fp3 != 0 && _vdbeIndexKeyCompare(tls, pCrsr8, aMem+uintptr((*TOp)(unsafe.Pointer(pOp)).Fp3)*56, unsafe.Pointer(&rc)) != 0 {
			if rc != 0 {
				goto abort_due_to_error
			}
			_sqlite3VdbeMemSetNull(tls, aMem+uintptr((*TOp)(unsafe.Pointer(pOp)).Fp3)*56)
			goto _188
		}
		rc = _sqlite3BtreeDelete(tls, pCrsr8, uint8(BTREE_AUXDELETE))
		if rc != 0 {
			goto abort_due_to_error
		}
		(*TVdbeCursor)(unsafe.Pointer(pC26)).FcacheStatus = uint32(CACHE_STALE)
		(*TVdbeCursor)(unsafe.Pointer(pC26)).FseekResult = 0
		goto _188
	_122:
		;
	_121:
		;
		pC27 = *(*uintptr)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FapCsr + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*8))
		rc = _sqlite3VdbeCursorRestore(tls, pC27)
		if rc != SQLITE_OK {
			goto abort_due_to_error
		}
		if !((*TVdbeCursor)(unsafe.Pointer(pC27)).FnullRow != 0) {
			rowid = 0
			rc = _sqlite3VdbeIdxRowid(tls, db, *(*uintptr)(unsafe.Pointer(pC27 + 48)), unsafe.Pointer(&rowid))
			if rc != SQLITE_OK {
				goto abort_due_to_error
			}
			if int32((*TOp)(unsafe.Pointer(pOp)).Fopcode) == 142 {
				pTabCur = *(*uintptr)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FapCsr + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp3)*8))
				(*TVdbeCursor)(unsafe.Pointer(pTabCur)).FnullRow = uint8(0)
				(*TVdbeCursor)(unsafe.Pointer(pTabCur)).FmovetoTarget = rowid
				(*TVdbeCursor)(unsafe.Pointer(pTabCur)).FdeferredMoveto = uint8(1)
				(*TVdbeCursor)(unsafe.Pointer(pTabCur)).FcacheStatus = uint32(CACHE_STALE)
				*(*uintptr)(unsafe.Pointer(pTabCur + 16)) = *(*uintptr)(unsafe.Pointer(pOp + 16))
				(*TVdbeCursor)(unsafe.Pointer(pTabCur)).FpAltCursor = pC27
			} else {
				pOut = _out2Prerelease(tls, p, pOp)
				*(*Ti64)(unsafe.Pointer(pOut)) = rowid
			}
		} else {
			_sqlite3VdbeMemSetNull(tls, aMem+uintptr((*TOp)(unsafe.Pointer(pOp)).Fp2)*56)
		}
		goto _188
	_123:
		;
		pC28 = *(*uintptr)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FapCsr + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*8))
		if (*TVdbeCursor)(unsafe.Pointer(pC28)).FdeferredMoveto != 0 {
			rc = _sqlite3VdbeFinishMoveto(tls, pC28)
			if rc != 0 {
				goto abort_due_to_error
			}
		}
		goto _188
	_127:
		;
	_126:
		;
	_125:
		;
	_124:
		;
		pC29 = *(*uintptr)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FapCsr + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*8))
		r4.FpKeyInfo = (*TVdbeCursor)(unsafe.Pointer(pC29)).FpKeyInfo
		r4.FnField = uint16((*TOp)(unsafe.Pointer(pOp)).Fp4.Fi)
		if int32((*TOp)(unsafe.Pointer(pOp)).Fopcode) < 42 {
			r4.Fdefault_rc = int8(-int32(1))
		} else {
			r4.Fdefault_rc = 0
		}
		r4.FaMem = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp3)*56
		nCellKey = 0
		pCur1 = *(*uintptr)(unsafe.Pointer(pC29 + 48))
		nCellKey = int64(_sqlite3BtreePayloadSize(tls, pCur1))
		if nCellKey <= 0 || nCellKey > 2147483647 {
			rc = _sqlite3CorruptError(tls, int32(103740))
			goto abort_due_to_error
		}
		_sqlite3VdbeMemInit(tls, unsafe.Pointer(bp+232), db, uint16(0))
		rc = _sqlite3VdbeMemFromBtreeZeroOffset(tls, pCur1, uint32(nCellKey), bp+232)
		if rc != 0 {
			goto abort_due_to_error
		}
		res11 = _sqlite3VdbeRecordCompareWithSkip(tls, (*(*TMem)(unsafe.Pointer(bp + 232))).Fn, (*(*TMem)(unsafe.Pointer(bp + 232))).Fz, unsafe.Pointer(&r4), 0)
		_sqlite3VdbeMemReleaseMalloc(tls, bp+232)
		if int32((*TOp)(unsafe.Pointer(pOp)).Fopcode)&1 == int32(0) {
			res11 = -res11
		} else {
			res11 = res11 + 1
		}
		if res11 > 0 {
			goto jump_to_p2
		}
		goto _188
	_128:
		;
		pOut = _out2Prerelease(tls, p, pOp)
		(*TMem)(unsafe.Pointer(pOut)).Fflags = uint16(MEM_Null)
		if (*Tsqlite3)(unsafe.Pointer(db)).FnVdbeRead > (*Tsqlite3)(unsafe.Pointer(db)).FnVDestroy+1 {
			rc = int32(SQLITE_LOCKED)
			(*TVdbe)(unsafe.Pointer(p)).FerrorAction = uint8(OE_Abort)
			goto abort_due_to_error
		} else {
			iDb2 = (*TOp)(unsafe.Pointer(pOp)).Fp3
			iMoved = 0
			rc = _sqlite3BtreeDropTable(tls, (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb2)*32))).FpBt, (*TOp)(unsafe.Pointer(pOp)).Fp1, unsafe.Pointer(&iMoved))
			(*TMem)(unsafe.Pointer(pOut)).Fflags = uint16(MEM_Int)
			*(*Ti64)(unsafe.Pointer(pOut)) = int64(iMoved)
			if rc != 0 {
				goto abort_due_to_error
			}
			if iMoved != 0 {
				_sqlite3RootPageMoved(tls, db, iDb2, uint32(iMoved), uint32((*TOp)(unsafe.Pointer(pOp)).Fp1))
				resetSchemaOnFault = uint8(iDb2 + 1)
			}
		}
		goto _188
	_129:
		;
		nChange = 0
		rc = _sqlite3BtreeClearTable(tls, (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp2)*32))).FpBt, int32(uint32((*TOp)(unsafe.Pointer(pOp)).Fp1)), unsafe.Pointer(&nChange))
		if (*TOp)(unsafe.Pointer(pOp)).Fp3 != 0 {
			*(*Ti64)(unsafe.Pointer(p + 56)) += nChange
			if (*TOp)(unsafe.Pointer(pOp)).Fp3 > 0 {
				*(*Ti64)(unsafe.Pointer(aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp3)*56)) += nChange
			}
		}
		if rc != 0 {
			goto abort_due_to_error
		}
		goto _188
	_130:
		;
		pC30 = *(*uintptr)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FapCsr + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*8))
		if int32((*TVdbeCursor)(unsafe.Pointer(pC30)).FeCurType) == 1 {
			_sqlite3VdbeSorterReset(tls, db, *(*uintptr)(unsafe.Pointer(pC30 + 48)))
		} else {
			rc = _sqlite3BtreeClearTableOfCursor(tls, *(*uintptr)(unsafe.Pointer(pC30 + 48)))
			if rc != 0 {
				goto abort_due_to_error
			}
		}
		goto _188
	_131:
		;
		pOut = _out2Prerelease(tls, p, pOp)
		pgno = uint32(0)
		pDb3 = (*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*32
		rc = _sqlite3BtreeCreateTable(tls, (*TDb)(unsafe.Pointer(pDb3)).FpBt, unsafe.Pointer(&pgno), (*TOp)(unsafe.Pointer(pOp)).Fp3)
		if rc != 0 {
			goto abort_due_to_error
		}
		*(*Ti64)(unsafe.Pointer(pOut)) = int64(pgno)
		goto _188
	_132:
		;
		(*Tsqlite3)(unsafe.Pointer(db)).FnSqlExec = (*Tsqlite3)(unsafe.Pointer(db)).FnSqlExec + 1
		zErr1 = uintptr(0)
		xAuth = (*Tsqlite3)(unsafe.Pointer(db)).FxAuth
		mTrace = (*Tsqlite3)(unsafe.Pointer(db)).FmTrace
		savedAnalysisLimit = (*Tsqlite3)(unsafe.Pointer(db)).FnAnalysisLimit
		if (*TOp)(unsafe.Pointer(pOp)).Fp1&1 != 0 {
			(*Tsqlite3)(unsafe.Pointer(db)).FxAuth = uintptr(0)
			(*Tsqlite3)(unsafe.Pointer(db)).FmTrace = uint8(0)
		}
		if (*TOp)(unsafe.Pointer(pOp)).Fp1&2 != 0 {
			(*Tsqlite3)(unsafe.Pointer(db)).FnAnalysisLimit = (*TOp)(unsafe.Pointer(pOp)).Fp2
		}
		rc = _sqlite3_exec__ccgo_gp(tls, db, *(*uintptr)(unsafe.Pointer(pOp + 16)), uintptr(0), uintptr(0), unsafe.Pointer(&zErr1))
		(*Tsqlite3)(unsafe.Pointer(db)).FnSqlExec = (*Tsqlite3)(unsafe.Pointer(db)).FnSqlExec - 1
		(*Tsqlite3)(unsafe.Pointer(db)).FxAuth = xAuth
		(*Tsqlite3)(unsafe.Pointer(db)).FmTrace = mTrace
		(*Tsqlite3)(unsafe.Pointer(db)).FnAnalysisLimit = savedAnalysisLimit
		if zErr1 != 0 || rc != 0 {
			_sqlite3VdbeError(tls, p, __ccgo_ts+3958, libc.VaList(bp+592, zErr1))
			Xsqlite3_free(tls, zErr1)
			if rc == 7 {
				goto no_mem
			}
			goto abort_due_to_error
		}
		goto _188
	_133:
		;
		iDb3 = (*TOp)(unsafe.Pointer(pOp)).Fp1
		if *(*uintptr)(unsafe.Pointer(pOp + 16)) == 0 {
			_sqlite3SchemaClear(tls, (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb3)*32))).FpSchema)
			*(*Tu32)(unsafe.Pointer(db + 44)) &= uint32(4294967279)
			rc = _sqlite3InitOne(tls, db, iDb3, p+168, uint32((*TOp)(unsafe.Pointer(pOp)).Fp5))
			*(*Tu32)(unsafe.Pointer(db + 44)) |= uint32(DBFLAG_SchemaChange)
			libc.SetBitFieldPtr16Uint32(p+200, uint32(0), 0, 0x3)
		} else {
			zSchema = __ccgo_ts + 6690
			(*(*TInitData)(unsafe.Pointer(bp + 288))).Fdb = db
			(*(*TInitData)(unsafe.Pointer(bp + 288))).FiDb = iDb3
			(*(*TInitData)(unsafe.Pointer(bp + 288))).FpzErrMsg = p + 168
			(*(*TInitData)(unsafe.Pointer(bp + 288))).FmInitFlags = uint32(0)
			(*(*TInitData)(unsafe.Pointer(bp + 288))).FmxPage = _sqlite3BtreeLastPage(tls, (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb3)*32))).FpBt)
			zSql = _sqlite3MPrintf(tls, db, __ccgo_ts+6704, libc.VaList(bp+592, (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb3)*32))).FzDbSName, zSchema, *(*uintptr)(unsafe.Pointer(pOp + 16))))
			if zSql == 0 {
				rc = int32(SQLITE_NOMEM)
			} else {
				(*Tsqlite3)(unsafe.Pointer(db)).Finit1.Fbusy = uint8(1)
				(*(*TInitData)(unsafe.Pointer(bp + 288))).Frc = SQLITE_OK
				(*(*TInitData)(unsafe.Pointer(bp + 288))).FnInitRow = uint32(0)
				rc = _sqlite3_exec__ccgo_gp(tls, db, zSql, __ccgo_fp(callback_sqlite3InitCallback()), bp+288, nil)
				if rc == SQLITE_OK {
					rc = (*(*TInitData)(unsafe.Pointer(bp + 288))).Frc
				}
				if rc == SQLITE_OK && (*(*TInitData)(unsafe.Pointer(bp + 288))).FnInitRow == 0 {
					rc = _sqlite3CorruptError(tls, int32(104042))
				}
				_sqlite3DbFreeNN(tls, unsafe.Pointer(db), zSql)
				(*Tsqlite3)(unsafe.Pointer(db)).Finit1.Fbusy = uint8(0)
			}
		}
		if rc != 0 {
			_sqlite3ResetAllSchemasOfConnection(tls, db)
			if rc == 7 {
				goto no_mem
			}
			goto abort_due_to_error
		}
		goto _188
	_134:
		;
		rc = _sqlite3AnalysisLoad(tls, db, (*TOp)(unsafe.Pointer(pOp)).Fp1)
		if rc != 0 {
			goto abort_due_to_error
		}
		goto _188
	_135:
		;
		_sqlite3UnlinkAndDeleteTable(tls, db, (*TOp)(unsafe.Pointer(pOp)).Fp1, *(*uintptr)(unsafe.Pointer(pOp + 16)))
		goto _188
	_136:
		;
		_sqlite3UnlinkAndDeleteIndex(tls, db, (*TOp)(unsafe.Pointer(pOp)).Fp1, *(*uintptr)(unsafe.Pointer(pOp + 16)))
		goto _188
	_137:
		;
		_sqlite3UnlinkAndDeleteTrigger(tls, db, (*TOp)(unsafe.Pointer(pOp)).Fp1, *(*uintptr)(unsafe.Pointer(pOp + 16)))
		goto _188
	_138:
		;
		nRoot = (*TOp)(unsafe.Pointer(pOp)).Fp2
		aRoot = *(*uintptr)(unsafe.Pointer(pOp + 16))
		pnErr = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*56
		pIn1 = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1+1)*56
		rc = _sqlite3BtreeIntegrityCheck(tls, db, (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp5)*32))).FpBt, aRoot+1*4, aMem+uintptr((*TOp)(unsafe.Pointer(pOp)).Fp3)*56, nRoot, int32(*(*Ti64)(unsafe.Pointer(pnErr)))+1, unsafe.Pointer(&nErr), unsafe.Pointer(&z))
		_sqlite3VdbeMemSetNull(tls, pIn1)
		if nErr == 0 {
		} else {
			if rc != 0 {
				Xsqlite3_free(tls, z)
				goto abort_due_to_error
			} else {
				*(*Ti64)(unsafe.Pointer(pnErr)) -= int64(nErr - 1)
				_sqlite3VdbeMemSetStr(tls, pIn1, z, int64(-int32(1)), uint8(SQLITE_UTF8), __ccgo_fp(callbackXsqlite3_free()))
			}
		}
		_sqlite3VdbeChangeEncoding(tls, pIn1, int32(encoding))
		goto check_for_interrupt
	_139:
		;
		pC31 = *(*uintptr)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FapCsr + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*8))
		*(*[40]byte)(unsafe.Pointer(bp + 328)) = [40]byte{}
		(*(*TUnpackedRecord)(unsafe.Pointer(bp + 328))).FaMem = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp3)*56
		(*(*TUnpackedRecord)(unsafe.Pointer(bp + 328))).FnField = (*TIndex)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pOp + 16)))).FnColumn
		(*(*TUnpackedRecord)(unsafe.Pointer(bp + 328))).FpKeyInfo = (*TVdbeCursor)(unsafe.Pointer(pC31)).FpKeyInfo
		rc = _sqlite3VdbeFindIndexKey(tls, *(*uintptr)(unsafe.Pointer(pC31 + 48)), *(*uintptr)(unsafe.Pointer(pOp + 16)), bp+328, unsafe.Pointer(&res12), int32(1))
		if rc != 0 || res12 != 0 {
			rc = SQLITE_OK
			goto jump_to_p2
		}
		(*TVdbeCursor)(unsafe.Pointer(pC31)).FnullRow = uint8(0)
		goto _188
	_140:
		;
		pIn1 = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*56
		pIn2 = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp2)*56
		if int32((*TMem)(unsafe.Pointer(pIn1)).Fflags)&16 == 0 {
			if _sqlite3VdbeMemSetRowSet(tls, pIn1) != 0 {
				goto no_mem
			}
		}
		_sqlite3RowSetInsert(tls, (*TMem)(unsafe.Pointer(pIn1)).Fz, *(*Ti64)(unsafe.Pointer(pIn2)))
		goto _188
	_141:
		;
		pIn1 = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*56
		if int32((*TMem)(unsafe.Pointer(pIn1)).Fflags)&16 == 0 || _sqlite3RowSetNext(tls, (*TMem)(unsafe.Pointer(pIn1)).Fz, unsafe.Pointer(&val)) == 0 {
			_sqlite3VdbeMemSetNull(tls, pIn1)
			goto jump_to_p2_and_check_for_interrupt
		} else {
			_sqlite3VdbeMemSetInt64(tls, aMem+uintptr((*TOp)(unsafe.Pointer(pOp)).Fp3)*56, val)
		}
		goto check_for_interrupt
	_142:
		;
		pIn1 = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*56
		pIn3 = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp3)*56
		iSet = (*TOp)(unsafe.Pointer(pOp)).Fp4.Fi
		if int32((*TMem)(unsafe.Pointer(pIn1)).Fflags)&16 == 0 {
			if _sqlite3VdbeMemSetRowSet(tls, pIn1) != 0 {
				goto no_mem
			}
		}
		if iSet != 0 {
			exists = _sqlite3RowSetTest(tls, (*TMem)(unsafe.Pointer(pIn1)).Fz, iSet, *(*Ti64)(unsafe.Pointer(pIn3)))
			if exists != 0 {
				goto jump_to_p2
			}
		}
		if iSet >= 0 {
			_sqlite3RowSetInsert(tls, (*TMem)(unsafe.Pointer(pIn1)).Fz, *(*Ti64)(unsafe.Pointer(pIn3)))
		}
		goto _188
	_143:
		;
		pProgram = *(*uintptr)(unsafe.Pointer(pOp + 16))
		pRt = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp3)*56
		if (*TOp)(unsafe.Pointer(pOp)).Fp5 != 0 {
			t1 = (*TSubProgram)(unsafe.Pointer(pProgram)).Ftoken
			pFrame2 = (*TVdbe)(unsafe.Pointer(p)).FpFrame
			for {
				if !(pFrame2 != 0 && (*TVdbeFrame)(unsafe.Pointer(pFrame2)).Ftoken != t1) {
					break
				}
				goto _280
			_280:
				;
				pFrame2 = (*TVdbeFrame)(unsafe.Pointer(pFrame2)).FpParent
			}
			if pFrame2 != 0 {
				goto _188
			}
		}
		if (*TVdbe)(unsafe.Pointer(p)).FnFrame >= *(*int32)(unsafe.Pointer(db + 136 + 10*4)) {
			rc = int32(SQLITE_ERROR)
			_sqlite3VdbeError(tls, p, __ccgo_ts+6747, 0)
			goto abort_due_to_error
		}
		if int32((*TMem)(unsafe.Pointer(pRt)).Fflags)&16 == 0 {
			nMem = (*TSubProgram)(unsafe.Pointer(pProgram)).FnMem + (*TSubProgram)(unsafe.Pointer(pProgram)).FnCsr
			if (*TSubProgram)(unsafe.Pointer(pProgram)).FnCsr == 0 {
				nMem = nMem + 1
			}
			nByte2 = int64(uint64(uint64(112)+uint64(nMem)*56+uint64((*TSubProgram)(unsafe.Pointer(pProgram)).FnCsr)*8) + uint64((int64(7)+int64((*TSubProgram)(unsafe.Pointer(pProgram)).FnOp))/8))
			pFrame2 = _sqlite3DbMallocZero(tls, db, uint64(nByte2))
			if !(pFrame2 != 0) {
				goto no_mem
			}
			_sqlite3VdbeMemRelease(tls, pRt)
			(*TMem)(unsafe.Pointer(pRt)).Fflags = uint16(4112)
			(*TMem)(unsafe.Pointer(pRt)).Fz = pFrame2
			(*TMem)(unsafe.Pointer(pRt)).Fn = int32(nByte2)
			(*TMem)(unsafe.Pointer(pRt)).FxDel = __ccgo_fp(_sqlite3VdbeFrameMemDel)
			(*TVdbeFrame)(unsafe.Pointer(pFrame2)).Fv = p
			(*TVdbeFrame)(unsafe.Pointer(pFrame2)).FnChildMem = nMem
			(*TVdbeFrame)(unsafe.Pointer(pFrame2)).FnChildCsr = (*TSubProgram)(unsafe.Pointer(pProgram)).FnCsr
			(*TVdbeFrame)(unsafe.Pointer(pFrame2)).Fpc = int32((int64(pOp) - int64(aOp)) / 24)
			(*TVdbeFrame)(unsafe.Pointer(pFrame2)).FaMem = (*TVdbe)(unsafe.Pointer(p)).FaMem
			(*TVdbeFrame)(unsafe.Pointer(pFrame2)).FnMem = (*TVdbe)(unsafe.Pointer(p)).FnMem
			(*TVdbeFrame)(unsafe.Pointer(pFrame2)).FapCsr = (*TVdbe)(unsafe.Pointer(p)).FapCsr
			(*TVdbeFrame)(unsafe.Pointer(pFrame2)).FnCursor = (*TVdbe)(unsafe.Pointer(p)).FnCursor
			(*TVdbeFrame)(unsafe.Pointer(pFrame2)).FaOp = (*TVdbe)(unsafe.Pointer(p)).FaOp
			(*TVdbeFrame)(unsafe.Pointer(pFrame2)).FnOp = (*TVdbe)(unsafe.Pointer(p)).FnOp
			(*TVdbeFrame)(unsafe.Pointer(pFrame2)).Ftoken = (*TSubProgram)(unsafe.Pointer(pProgram)).Ftoken
			pEnd = pFrame2 + uintptr(112) + uintptr((*TVdbeFrame)(unsafe.Pointer(pFrame2)).FnChildMem)*56
			pMem1 = pFrame2 + uintptr(112)
			for {
				if !(pMem1 != pEnd) {
					break
				}
				(*TMem)(unsafe.Pointer(pMem1)).Fflags = uint16(MEM_Undefined)
				(*TMem)(unsafe.Pointer(pMem1)).Fdb = db
				goto _281
			_281:
				;
				pMem1 += 56
			}
		} else {
			pFrame2 = (*TMem)(unsafe.Pointer(pRt)).Fz
		}
		(*TVdbe)(unsafe.Pointer(p)).FnFrame = (*TVdbe)(unsafe.Pointer(p)).FnFrame + 1
		(*TVdbeFrame)(unsafe.Pointer(pFrame2)).FpParent = (*TVdbe)(unsafe.Pointer(p)).FpFrame
		(*TVdbeFrame)(unsafe.Pointer(pFrame2)).FlastRowid = (*Tsqlite3)(unsafe.Pointer(db)).FlastRowid
		(*TVdbeFrame)(unsafe.Pointer(pFrame2)).FnChange = (*TVdbe)(unsafe.Pointer(p)).FnChange
		(*TVdbeFrame)(unsafe.Pointer(pFrame2)).FnDbChange = (*Tsqlite3)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).Fdb)).FnChange
		(*TVdbeFrame)(unsafe.Pointer(pFrame2)).FpAuxData = (*TVdbe)(unsafe.Pointer(p)).FpAuxData
		(*TVdbe)(unsafe.Pointer(p)).FpAuxData = uintptr(0)
		(*TVdbe)(unsafe.Pointer(p)).FnChange = 0
		(*TVdbe)(unsafe.Pointer(p)).FpFrame = pFrame2
		v190 = pFrame2 + uintptr(112)
		aMem = v190
		(*TVdbe)(unsafe.Pointer(p)).FaMem = v190
		(*TVdbe)(unsafe.Pointer(p)).FnMem = (*TVdbeFrame)(unsafe.Pointer(pFrame2)).FnChildMem
		(*TVdbe)(unsafe.Pointer(p)).FnCursor = int32(uint16((*TVdbeFrame)(unsafe.Pointer(pFrame2)).FnChildCsr))
		(*TVdbe)(unsafe.Pointer(p)).FapCsr = aMem + uintptr((*TVdbe)(unsafe.Pointer(p)).FnMem)*56
		(*TVdbeFrame)(unsafe.Pointer(pFrame2)).FaOnce = (*TVdbe)(unsafe.Pointer(p)).FapCsr + uintptr((*TSubProgram)(unsafe.Pointer(pProgram)).FnCsr)*8
		libc.X__builtin___memset_chk(tls, (*TVdbeFrame)(unsafe.Pointer(pFrame2)).FaOnce, 0, uint64(((*TSubProgram)(unsafe.Pointer(pProgram)).FnOp+7)/8), ^t__predefined_size_t(0))
		v190 = (*TSubProgram)(unsafe.Pointer(pProgram)).FaOp
		aOp = v190
		(*TVdbe)(unsafe.Pointer(p)).FaOp = v190
		(*TVdbe)(unsafe.Pointer(p)).FnOp = (*TSubProgram)(unsafe.Pointer(pProgram)).FnOp
		pOp = aOp + uintptr(18446744073709551592)
		goto check_for_interrupt
	_144:
		;
		pOut = _out2Prerelease(tls, p, pOp)
		pFrame3 = (*TVdbe)(unsafe.Pointer(p)).FpFrame
		pIn = (*TVdbeFrame)(unsafe.Pointer(pFrame3)).FaMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1+(*(*TOp)(unsafe.Pointer((*TVdbeFrame)(unsafe.Pointer(pFrame3)).FaOp + uintptr((*TVdbeFrame)(unsafe.Pointer(pFrame3)).Fpc)*24))).Fp1)*56
		_sqlite3VdbeMemShallowCopy(tls, pOut, pIn, int32(MEM_Ephem))
		goto _188
	_145:
		;
		if (*TOp)(unsafe.Pointer(pOp)).Fp1 != 0 {
			*(*Ti64)(unsafe.Pointer(db + 792)) += int64((*TOp)(unsafe.Pointer(pOp)).Fp2)
		} else {
			if (*Tsqlite3)(unsafe.Pointer(db)).Fflags&524288 != 0 {
				*(*Ti64)(unsafe.Pointer(db + 800)) += int64((*TOp)(unsafe.Pointer(pOp)).Fp2)
			} else {
				*(*Ti64)(unsafe.Pointer(p + 80)) += int64((*TOp)(unsafe.Pointer(pOp)).Fp2)
			}
		}
		goto _188
	_146:
		;
		if (*TOp)(unsafe.Pointer(pOp)).Fp1 != 0 {
			if (*Tsqlite3)(unsafe.Pointer(db)).FnDeferredCons == 0 && (*Tsqlite3)(unsafe.Pointer(db)).FnDeferredImmCons == 0 {
				goto jump_to_p2
			}
		} else {
			if (*TVdbe)(unsafe.Pointer(p)).FnFkConstraint == 0 && (*Tsqlite3)(unsafe.Pointer(db)).FnDeferredImmCons == 0 {
				goto jump_to_p2
			}
		}
		goto _188
	_147:
		;
		if (*TVdbe)(unsafe.Pointer(p)).FpFrame != 0 {
			pFrame4 = (*TVdbe)(unsafe.Pointer(p)).FpFrame
			for {
				if !((*TVdbeFrame)(unsafe.Pointer(pFrame4)).FpParent != 0) {
					break
				}
				goto _284
			_284:
				;
				pFrame4 = (*TVdbeFrame)(unsafe.Pointer(pFrame4)).FpParent
			}
			pIn1 = (*TVdbeFrame)(unsafe.Pointer(pFrame4)).FaMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*56
		} else {
			pIn1 = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*56
		}
		_sqlite3VdbeMemIntegerify(tls, pIn1)
		pIn2 = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp2)*56
		_sqlite3VdbeMemIntegerify(tls, pIn2)
		if *(*Ti64)(unsafe.Pointer(pIn1)) < *(*Ti64)(unsafe.Pointer(pIn2)) {
			*(*Ti64)(unsafe.Pointer(pIn1)) = *(*Ti64)(unsafe.Pointer(pIn2))
		}
		goto _188
	_148:
		;
		pIn1 = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*56
		if *(*Ti64)(unsafe.Pointer(pIn1)) > 0 {
			*(*Ti64)(unsafe.Pointer(pIn1)) -= int64((*TOp)(unsafe.Pointer(pOp)).Fp3)
			goto jump_to_p2
		}
		goto _188
	_149:
		;
		pIn1 = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*56
		pIn3 = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp3)*56
		pOut = _out2Prerelease(tls, p, pOp)
		x4 = *(*Ti64)(unsafe.Pointer(pIn1))
		if v208 = x4 <= 0; !v208 {
			if *(*Ti64)(unsafe.Pointer(pIn3)) > 0 {
				v205 = *(*Ti64)(unsafe.Pointer(pIn3))
			} else {
				v205 = 0
			}
		}
		if v208 || _sqlite3AddInt64(tls, unsafe.Pointer(&x4), v205) != 0 {
			*(*Ti64)(unsafe.Pointer(pOut)) = int64(-int32(1))
		} else {
			*(*Ti64)(unsafe.Pointer(pOut)) = x4
		}
		goto _188
	_150:
		;
		pIn1 = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*56
		if *(*Ti64)(unsafe.Pointer(pIn1)) != 0 {
			if *(*Ti64)(unsafe.Pointer(pIn1)) > 0 {
				*(*Ti64)(unsafe.Pointer(pIn1)) = *(*Ti64)(unsafe.Pointer(pIn1)) - 1
			}
			goto jump_to_p2
		}
		goto _188
	_151:
		;
		pIn1 = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*56
		if *(*Ti64)(unsafe.Pointer(pIn1)) > int64(-9223372036854775808) {
			*(*Ti64)(unsafe.Pointer(pIn1)) = *(*Ti64)(unsafe.Pointer(pIn1)) - 1
		}
		if *(*Ti64)(unsafe.Pointer(pIn1)) == 0 {
			goto jump_to_p2
		}
		goto _188
	_153:
		;
	_152:
		;
		n4 = int32((*TOp)(unsafe.Pointer(pOp)).Fp5)
		nAlloc = uint64(uint64(48) + uint64(n4)*uint64(8))
		pCtx = _sqlite3DbMallocRawNN(tls, db, nAlloc+56)
		if pCtx == 0 {
			goto no_mem
		}
		(*Tsqlite3_context)(unsafe.Pointer(pCtx)).FpOut = pCtx + uintptr(nAlloc)
		_sqlite3VdbeMemInit(tls, unsafe.Pointer((*Tsqlite3_context)(unsafe.Pointer(pCtx)).FpOut), db, uint16(MEM_Null))
		(*Tsqlite3_context)(unsafe.Pointer(pCtx)).FpMem = uintptr(0)
		(*Tsqlite3_context)(unsafe.Pointer(pCtx)).FpFunc = *(*uintptr)(unsafe.Pointer(pOp + 16))
		(*Tsqlite3_context)(unsafe.Pointer(pCtx)).FiOp = int32((int64(pOp) - int64(aOp)) / 24)
		(*Tsqlite3_context)(unsafe.Pointer(pCtx)).FpVdbe = p
		(*Tsqlite3_context)(unsafe.Pointer(pCtx)).FskipFlag = uint8(0)
		(*Tsqlite3_context)(unsafe.Pointer(pCtx)).FisError = 0
		(*Tsqlite3_context)(unsafe.Pointer(pCtx)).Fenc = encoding
		(*Tsqlite3_context)(unsafe.Pointer(pCtx)).Fargc = uint16(n4)
		(*TOp)(unsafe.Pointer(pOp)).Fp4type = int8(-14)
		*(*uintptr)(unsafe.Pointer(pOp + 16)) = pCtx
		(*TOp)(unsafe.Pointer(pOp)).Fopcode = uint8(OP_AggStep1)
	_154:
		;
		pCtx1 = *(*uintptr)(unsafe.Pointer(pOp + 16))
		pMem2 = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp3)*56
		if (*Tsqlite3_context)(unsafe.Pointer(pCtx1)).FpMem != pMem2 {
			(*Tsqlite3_context)(unsafe.Pointer(pCtx1)).FpMem = pMem2
			i4 = int32((*Tsqlite3_context)(unsafe.Pointer(pCtx1)).Fargc) - 1
			for {
				if !(i4 >= 0) {
					break
				}
				*(*uintptr)(unsafe.Pointer(pCtx1 + 48 + uintptr(i4)*8)) = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp2+i4)*56
				goto _287
			_287:
				;
				i4 = i4 - 1
			}
		}
		(*TMem)(unsafe.Pointer(pMem2)).Fn = (*TMem)(unsafe.Pointer(pMem2)).Fn + 1
		if (*TOp)(unsafe.Pointer(pOp)).Fp1 != 0 {
			(*(*func(*libc.TLS, uintptr, int32, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TFuncDef)(unsafe.Pointer((*Tsqlite3_context)(unsafe.Pointer(pCtx1)).FpFunc)).FxInverse})))(tls, pCtx1, int32((*Tsqlite3_context)(unsafe.Pointer(pCtx1)).Fargc), pCtx1+48)
		} else {
			(*(*func(*libc.TLS, uintptr, int32, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TFuncDef)(unsafe.Pointer((*Tsqlite3_context)(unsafe.Pointer(pCtx1)).FpFunc)).FxSFunc})))(tls, pCtx1, int32((*Tsqlite3_context)(unsafe.Pointer(pCtx1)).Fargc), pCtx1+48)
		}
		if (*Tsqlite3_context)(unsafe.Pointer(pCtx1)).FisError != 0 {
			if (*Tsqlite3_context)(unsafe.Pointer(pCtx1)).FisError > 0 {
				_sqlite3VdbeError(tls, p, __ccgo_ts+3958, libc.VaList(bp+592, Xsqlite3_value_text(tls, (*Tsqlite3_context)(unsafe.Pointer(pCtx1)).FpOut)))
				rc = (*Tsqlite3_context)(unsafe.Pointer(pCtx1)).FisError
			}
			if (*Tsqlite3_context)(unsafe.Pointer(pCtx1)).FskipFlag != 0 {
				i4 = (*(*TOp)(unsafe.Pointer(pOp + uintptr(18446744073709551592)))).Fp1
				if i4 != 0 {
					_sqlite3VdbeMemSetInt64(tls, aMem+uintptr(i4)*56, int64(1))
				}
				(*Tsqlite3_context)(unsafe.Pointer(pCtx1)).FskipFlag = uint8(0)
			}
			_sqlite3VdbeMemRelease(tls, (*Tsqlite3_context)(unsafe.Pointer(pCtx1)).FpOut)
			(*TMem)(unsafe.Pointer((*Tsqlite3_context)(unsafe.Pointer(pCtx1)).FpOut)).Fflags = uint16(MEM_Null)
			(*Tsqlite3_context)(unsafe.Pointer(pCtx1)).FisError = 0
			if rc != 0 {
				goto abort_due_to_error
			}
		}
		goto _188
	_156:
		;
	_155:
		;
		pMem3 = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*56
		if (*TOp)(unsafe.Pointer(pOp)).Fp3 != 0 {
			rc = _sqlite3VdbeMemAggValue(tls, pMem3, aMem+uintptr((*TOp)(unsafe.Pointer(pOp)).Fp3)*56, *(*uintptr)(unsafe.Pointer(pOp + 16)))
			pMem3 = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp3)*56
		} else {
			rc = _sqlite3VdbeMemFinalize(tls, pMem3, *(*uintptr)(unsafe.Pointer(pOp + 16)))
		}
		if rc != 0 {
			_sqlite3VdbeError(tls, p, __ccgo_ts+3958, libc.VaList(bp+592, Xsqlite3_value_text(tls, pMem3)))
			goto abort_due_to_error
		}
		_sqlite3VdbeChangeEncoding(tls, pMem3, int32(encoding))
		goto _188
	_157:
		;
		(*(*[3]int32)(unsafe.Pointer(bp + 368)))[0] = 0
		v189 = int32(-1)
		(*(*[3]int32)(unsafe.Pointer(bp + 368)))[int32(2)] = v189
		(*(*[3]int32)(unsafe.Pointer(bp + 368)))[int32(1)] = v189
		rc = _sqlite3Checkpoint(tls, db, (*TOp)(unsafe.Pointer(pOp)).Fp1, (*TOp)(unsafe.Pointer(pOp)).Fp2, bp+368+1*4, bp+368+2*4)
		if rc != 0 {
			if rc != 5 {
				goto abort_due_to_error
			}
			rc = SQLITE_OK
			(*(*[3]int32)(unsafe.Pointer(bp + 368)))[0] = int32(1)
		}
		i5 = 0
		pMem4 = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp3)*56
		for {
			if !(i5 < 3) {
				break
			}
			_sqlite3VdbeMemSetInt64(tls, pMem4, int64((*(*[3]int32)(unsafe.Pointer(bp + 368)))[i5]))
			goto _289
		_289:
			;
			i5 = i5 + 1
			pMem4 += 56
		}
		goto _188
	_158:
		;
		pOut = _out2Prerelease(tls, p, pOp)
		eNew = (*TOp)(unsafe.Pointer(pOp)).Fp3
		pBt1 = (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*32))).FpBt
		pPager = _sqlite3BtreePager(tls, pBt1)
		eOld = _sqlite3PagerGetJournalMode(tls, pPager)
		if eNew == -int32(1) {
			eNew = eOld
		}
		if !(_sqlite3PagerOkToChangeJournalMode(tls, pPager) != 0) {
			eNew = eOld
		}
		zFilename = _sqlite3PagerFilename(tls, pPager, int32(1))
		if eNew == 5 && (_sqlite3Strlen30(tls, zFilename) == 0 || !(_sqlite3PagerWalSupported(tls, pPager) != 0)) {
			eNew = eOld
		}
		if eNew != eOld && (eOld == 5 || eNew == 5) {
			if !((*Tsqlite3)(unsafe.Pointer(db)).FautoCommit != 0) || (*Tsqlite3)(unsafe.Pointer(db)).FnVdbeRead > 1 {
				rc = int32(SQLITE_ERROR)
				if eNew == 5 {
					v190 = __ccgo_ts + 6772
				} else {
					v190 = __ccgo_ts + 6777
				}
				_sqlite3VdbeError(tls, p, __ccgo_ts+6784, libc.VaList(bp+592, v190))
				goto abort_due_to_error
			} else {
				if eOld == 5 {
					rc = _sqlite3PagerCloseWal(tls, pPager, db)
					if rc == SQLITE_OK {
						_sqlite3PagerSetJournalMode(tls, pPager, eNew)
					}
				} else {
					if eOld == 4 {
						_sqlite3PagerSetJournalMode(tls, pPager, int32(PAGER_JOURNALMODE_OFF))
					}
				}
				if rc == SQLITE_OK {
					if eNew == 5 {
						v189 = int32(2)
					} else {
						v189 = int32(1)
					}
					rc = _sqlite3BtreeSetVersion(tls, pBt1, v189)
				}
			}
		}
		if rc != 0 {
			eNew = eOld
		}
		eNew = _sqlite3PagerSetJournalMode(tls, pPager, eNew)
		(*TMem)(unsafe.Pointer(pOut)).Fflags = uint16(8706)
		(*TMem)(unsafe.Pointer(pOut)).Fz = _sqlite3JournalModename(tls, eNew)
		(*TMem)(unsafe.Pointer(pOut)).Fn = _sqlite3Strlen30(tls, (*TMem)(unsafe.Pointer(pOut)).Fz)
		(*TMem)(unsafe.Pointer(pOut)).Fenc = uint8(SQLITE_UTF8)
		_sqlite3VdbeChangeEncoding(tls, pOut, int32(encoding))
		if rc != 0 {
			goto abort_due_to_error
		}
		goto _188
	_159:
		;
		if (*TOp)(unsafe.Pointer(pOp)).Fp2 != 0 {
			v190 = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp2)*56
		} else {
			v190 = uintptr(0)
		}
		rc = _sqlite3RunVacuum(tls, p+168, db, (*TOp)(unsafe.Pointer(pOp)).Fp1, v190)
		if rc != 0 {
			goto abort_due_to_error
		}
		goto _188
	_160:
		;
		pBt2 = (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*32))).FpBt
		rc = _sqlite3BtreeIncrVacuum(tls, pBt2)
		if rc != 0 {
			if rc != 101 {
				goto abort_due_to_error
			}
			rc = SQLITE_OK
			goto jump_to_p2
		}
		goto _188
	_161:
		;
		if !((*TOp)(unsafe.Pointer(pOp)).Fp1 != 0) {
			_sqlite3ExpirePreparedStatements(tls, db, (*TOp)(unsafe.Pointer(pOp)).Fp2)
		} else {
			libc.SetBitFieldPtr16Uint32(p+200, uint32((*TOp)(unsafe.Pointer(pOp)).Fp2+int32(1)), 0, 0x3)
		}
		goto _188
	_162:
		;
		pC32 = *(*uintptr)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FapCsr + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*8))
		_sqlite3BtreeCursorPin(tls, *(*uintptr)(unsafe.Pointer(pC32 + 48)))
		goto _188
	_163:
		;
		pC33 = *(*uintptr)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FapCsr + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*8))
		_sqlite3BtreeCursorUnpin(tls, *(*uintptr)(unsafe.Pointer(pC33 + 48)))
		goto _188
	_164:
		;
		isWriteLock = uint8((*TOp)(unsafe.Pointer(pOp)).Fp3)
		if isWriteLock != 0 || uint64(0) == (*Tsqlite3)(unsafe.Pointer(db)).Fflags&uint64(17179869184) {
			p13 = (*TOp)(unsafe.Pointer(pOp)).Fp1
			rc = _sqlite3BtreeLockTable(tls, (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(p13)*32))).FpBt, (*TOp)(unsafe.Pointer(pOp)).Fp2, isWriteLock)
			if rc != 0 {
				if rc&255 == 6 {
					z1 = *(*uintptr)(unsafe.Pointer(pOp + 16))
					_sqlite3VdbeError(tls, p, __ccgo_ts+6836, libc.VaList(bp+592, z1))
				}
				goto abort_due_to_error
			}
		}
		goto _188
	_165:
		;
		pVTab = *(*uintptr)(unsafe.Pointer(pOp + 16))
		rc = _sqlite3VtabBegin(tls, db, pVTab)
		if pVTab != 0 {
			_sqlite3VtabImportErrmsg(tls, p, (*TVTable)(unsafe.Pointer(pVTab)).FpVtab)
		}
		if rc != 0 {
			goto abort_due_to_error
		}
		goto _188
	_166:
		;
		*(*[56]byte)(unsafe.Pointer(bp + 384)) = [56]byte{}
		(*(*TMem)(unsafe.Pointer(bp + 384))).Fdb = db
		rc = _sqlite3VdbeMemCopy(tls, bp+384, aMem+uintptr((*TOp)(unsafe.Pointer(pOp)).Fp2)*56)
		zTab = Xsqlite3_value_text(tls, bp+384)
		if zTab != 0 {
			rc = _sqlite3VtabCallCreate(tls, db, (*TOp)(unsafe.Pointer(pOp)).Fp1, zTab, p+168)
		}
		_sqlite3VdbeMemRelease(tls, bp+384)
		if rc != 0 {
			goto abort_due_to_error
		}
		goto _188
	_167:
		;
		(*Tsqlite3)(unsafe.Pointer(db)).FnVDestroy = (*Tsqlite3)(unsafe.Pointer(db)).FnVDestroy + 1
		rc = _sqlite3VtabCallDestroy(tls, db, (*TOp)(unsafe.Pointer(pOp)).Fp1, *(*uintptr)(unsafe.Pointer(pOp + 16)))
		(*Tsqlite3)(unsafe.Pointer(db)).FnVDestroy = (*Tsqlite3)(unsafe.Pointer(db)).FnVDestroy - 1
		if rc != 0 {
			goto abort_due_to_error
		}
		goto _188
	_168:
		;
		pCur2 = *(*uintptr)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FapCsr + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*8))
		if pCur2 != 0 && int32((*TVdbeCursor)(unsafe.Pointer(pCur2)).FeCurType) == 2 && (*Tsqlite3_vtab_cursor)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pCur2 + 48)))).FpVtab == (*TVTable)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pOp + 16)))).FpVtab {
			goto _188
		}
		*(*uintptr)(unsafe.Pointer(bp + 440)) = uintptr(0)
		pVtab1 = (*TVTable)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pOp + 16)))).FpVtab
		if pVtab1 == 0 || (*Tsqlite3_vtab)(unsafe.Pointer(pVtab1)).FpModule == 0 {
			rc = int32(SQLITE_LOCKED)
			goto abort_due_to_error
		}
		pModule1 = (*Tsqlite3_vtab)(unsafe.Pointer(pVtab1)).FpModule
		rc = (*(*func(*libc.TLS, uintptr, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_module)(unsafe.Pointer(pModule1)).FxOpen})))(tls, pVtab1, bp+440)
		_sqlite3VtabImportErrmsg(tls, p, pVtab1)
		if rc != 0 {
			goto abort_due_to_error
		}
		(*Tsqlite3_vtab_cursor)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 440)))).FpVtab = pVtab1
		pCur2 = _allocateCursor(tls, p, (*TOp)(unsafe.Pointer(pOp)).Fp1, 0, uint8(CURTYPE_VTAB))
		if pCur2 != 0 {
			*(*uintptr)(unsafe.Pointer(pCur2 + 48)) = *(*uintptr)(unsafe.Pointer(bp + 440))
			(*Tsqlite3_vtab)(unsafe.Pointer(pVtab1)).FnRef = (*Tsqlite3_vtab)(unsafe.Pointer(pVtab1)).FnRef + 1
		} else {
			(*(*func(*libc.TLS, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_module)(unsafe.Pointer(pModule1)).FxClose})))(tls, *(*uintptr)(unsafe.Pointer(bp + 440)))
			goto no_mem
		}
		goto _188
	_169:
		;
		*(*uintptr)(unsafe.Pointer(bp + 448)) = uintptr(0)
		pOut = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp2)*56
		_sqlite3VdbeMemSetNull(tls, pOut)
		pTab3 = *(*uintptr)(unsafe.Pointer(pOp + 16))
		if (*(*struct {
			FnArg  int32
			FazArg uintptr
			Fp     uintptr
		})(unsafe.Pointer(pTab3 + 64))).Fp == 0 {
			goto _188
		}
		pVtab2 = (*TVTable)(unsafe.Pointer((*(*struct {
			FnArg  int32
			FazArg uintptr
			Fp     uintptr
		})(unsafe.Pointer(pTab3 + 64))).Fp)).FpVtab
		pModule2 = (*Tsqlite3_vtab)(unsafe.Pointer(pVtab2)).FpModule
		_sqlite3VtabLock(tls, (*(*struct {
			FnArg  int32
			FazArg uintptr
			Fp     uintptr
		})(unsafe.Pointer(pTab3 + 64))).Fp)
		rc = (*(*func(*libc.TLS, uintptr, uintptr, uintptr, int32, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_module)(unsafe.Pointer(pModule2)).FxIntegrity})))(tls, pVtab2, (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*32))).FzDbSName, (*TTable)(unsafe.Pointer(pTab3)).FzName, (*TOp)(unsafe.Pointer(pOp)).Fp3, bp+448)
		_sqlite3VtabUnlock(tls, (*(*struct {
			FnArg  int32
			FazArg uintptr
			Fp     uintptr
		})(unsafe.Pointer(pTab3 + 64))).Fp)
		if rc != 0 {
			Xsqlite3_free(tls, *(*uintptr)(unsafe.Pointer(bp + 448)))
			goto abort_due_to_error
		}
		if *(*uintptr)(unsafe.Pointer(bp + 448)) != 0 {
			_sqlite3VdbeMemSetStr(tls, pOut, *(*uintptr)(unsafe.Pointer(bp + 448)), int64(-int32(1)), uint8(SQLITE_UTF8), __ccgo_fp(callbackXsqlite3_free()))
		}
		goto _188
	_170:
		;
		pC34 = *(*uintptr)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FapCsr + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*8))
		pRhs = Xsqlite3_malloc64(tls, uint64(16))
		if pRhs == 0 {
			goto no_mem
		}
		(*TValueList)(unsafe.Pointer(pRhs)).FpCsr = *(*uintptr)(unsafe.Pointer(pC34 + 48))
		(*TValueList)(unsafe.Pointer(pRhs)).FpOut = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp3)*56
		pOut = _out2Prerelease(tls, p, pOp)
		(*TMem)(unsafe.Pointer(pOut)).Fflags = uint16(MEM_Null)
		_sqlite3VdbeMemSetPointer(tls, pOut, pRhs, __ccgo_ts+6865, __ccgo_fp(callback_sqlite3VdbeValueListFree()))
		goto _188
	_171:
		;
		pQuery = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp3)*56
		pArgc = pQuery + 1*56
		pCur3 = *(*uintptr)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FapCsr + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*8))
		pVCur1 = *(*uintptr)(unsafe.Pointer(pCur3 + 48))
		pVtab3 = (*Tsqlite3_vtab_cursor)(unsafe.Pointer(pVCur1)).FpVtab
		pModule3 = (*Tsqlite3_vtab)(unsafe.Pointer(pVtab3)).FpModule
		nArg = int32(*(*Ti64)(unsafe.Pointer(pArgc)))
		iQuery = int32(*(*Ti64)(unsafe.Pointer(pQuery)))
		apArg = (*TVdbe)(unsafe.Pointer(p)).FapArg
		i6 = 0
		for {
			if !(i6 < nArg) {
				break
			}
			*(*uintptr)(unsafe.Pointer(apArg + uintptr(i6)*8)) = pArgc + uintptr(i6+1)*56
			goto _293
		_293:
			;
			i6 = i6 + 1
		}
		rc = (*(*func(*libc.TLS, uintptr, int32, uintptr, int32, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_module)(unsafe.Pointer(pModule3)).FxFilter})))(tls, pVCur1, iQuery, *(*uintptr)(unsafe.Pointer(pOp + 16)), nArg, apArg)
		_sqlite3VtabImportErrmsg(tls, p, pVtab3)
		if rc != 0 {
			goto abort_due_to_error
		}
		res13 = (*(*func(*libc.TLS, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_module)(unsafe.Pointer(pModule3)).FxEof})))(tls, pVCur1)
		(*TVdbeCursor)(unsafe.Pointer(pCur3)).FnullRow = uint8(0)
		if res13 != 0 {
			goto jump_to_p2
		}
		goto _188
	_172:
		;
		pCur4 = *(*uintptr)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FapCsr + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*8))
		pDest2 = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp3)*56
		if (*TVdbeCursor)(unsafe.Pointer(pCur4)).FnullRow != 0 {
			_sqlite3VdbeMemSetNull(tls, pDest2)
			goto _188
		}
		pVtab4 = (*Tsqlite3_vtab_cursor)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pCur4 + 48)))).FpVtab
		pModule4 = (*Tsqlite3_vtab)(unsafe.Pointer(pVtab4)).FpModule
		*(*[48]byte)(unsafe.Pointer(bp + 456)) = [48]byte{}
		(*(*Tsqlite3_context)(unsafe.Pointer(bp + 456))).FpOut = pDest2
		(*(*Tsqlite3_context)(unsafe.Pointer(bp + 456))).Fenc = encoding
		(*(*TFuncDef)(unsafe.Pointer(bp + 504))).FpUserData = uintptr(0)
		(*(*TFuncDef)(unsafe.Pointer(bp + 504))).FfuncFlags = uint32(SQLITE_RESULT_SUBTYPE)
		(*(*Tsqlite3_context)(unsafe.Pointer(bp + 456))).FpFunc = bp + 504
		if int32((*TOp)(unsafe.Pointer(pOp)).Fp5)&1 != 0 {
			_sqlite3VdbeMemSetNull(tls, pDest2)
			(*TMem)(unsafe.Pointer(pDest2)).Fflags = uint16(1025)
			*(*int32)(unsafe.Pointer(&(*TMem)(unsafe.Pointer(pDest2)).Fu)) = 0
		} else {
			(*TMem)(unsafe.Pointer(pDest2)).Fflags = uint16(int32((*TMem)(unsafe.Pointer(pDest2)).Fflags)&int32(-3520) | 1)
		}
		rc = (*(*func(*libc.TLS, uintptr, uintptr, int32) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_module)(unsafe.Pointer(pModule4)).FxColumn})))(tls, *(*uintptr)(unsafe.Pointer(pCur4 + 48)), bp+456, (*TOp)(unsafe.Pointer(pOp)).Fp2)
		_sqlite3VtabImportErrmsg(tls, p, pVtab4)
		if (*(*Tsqlite3_context)(unsafe.Pointer(bp + 456))).FisError > 0 {
			_sqlite3VdbeError(tls, p, __ccgo_ts+3958, libc.VaList(bp+592, Xsqlite3_value_text(tls, pDest2)))
			rc = (*(*Tsqlite3_context)(unsafe.Pointer(bp + 456))).FisError
		}
		_sqlite3VdbeChangeEncoding(tls, pDest2, int32(encoding))
		if rc != 0 {
			goto abort_due_to_error
		}
		goto _188
	_173:
		;
		pCur5 = *(*uintptr)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FapCsr + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*8))
		if (*TVdbeCursor)(unsafe.Pointer(pCur5)).FnullRow != 0 {
			goto _188
		}
		pVtab5 = (*Tsqlite3_vtab_cursor)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pCur5 + 48)))).FpVtab
		pModule5 = (*Tsqlite3_vtab)(unsafe.Pointer(pVtab5)).FpModule
		rc = (*(*func(*libc.TLS, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_module)(unsafe.Pointer(pModule5)).FxNext})))(tls, *(*uintptr)(unsafe.Pointer(pCur5 + 48)))
		_sqlite3VtabImportErrmsg(tls, p, pVtab5)
		if rc != 0 {
			goto abort_due_to_error
		}
		res14 = (*(*func(*libc.TLS, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_module)(unsafe.Pointer(pModule5)).FxEof})))(tls, *(*uintptr)(unsafe.Pointer(pCur5 + 48)))
		if !(res14 != 0) {
			goto jump_to_p2_and_check_for_interrupt
		}
		goto check_for_interrupt
	_174:
		;
		isLegacy = int32((*Tsqlite3)(unsafe.Pointer(db)).Fflags & uint64(67108864))
		*(*Tu64)(unsafe.Pointer(db + 48)) |= uint64(SQLITE_LegacyAlter)
		pVtab6 = (*TVTable)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pOp + 16)))).FpVtab
		pName = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*56
		rc = _sqlite3VdbeChangeEncoding(tls, pName, int32(SQLITE_UTF8))
		if rc != 0 {
			goto abort_due_to_error
		}
		rc = (*(*func(*libc.TLS, uintptr, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_module)(unsafe.Pointer((*Tsqlite3_vtab)(unsafe.Pointer(pVtab6)).FpModule)).FxRename})))(tls, pVtab6, (*TMem)(unsafe.Pointer(pName)).Fz)
		if isLegacy == 0 {
			*(*Tu64)(unsafe.Pointer(db + 48)) &= uint64(18446744073642442751)
		}
		_sqlite3VtabImportErrmsg(tls, p, pVtab6)
		libc.SetBitFieldPtr16Uint32(p+200, uint32(0), 0, 0x3)
		if rc != 0 {
			goto abort_due_to_error
		}
		goto _188
	_175:
		;
		*(*Tsqlite_int64)(unsafe.Pointer(bp + 576)) = 0
		if (*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed != 0 {
			goto no_mem
		}
		pVtab7 = (*TVTable)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pOp + 16)))).FpVtab
		if pVtab7 == 0 || (*Tsqlite3_vtab)(unsafe.Pointer(pVtab7)).FpModule == 0 {
			rc = int32(SQLITE_LOCKED)
			goto abort_due_to_error
		}
		pModule6 = (*Tsqlite3_vtab)(unsafe.Pointer(pVtab7)).FpModule
		nArg1 = (*TOp)(unsafe.Pointer(pOp)).Fp2
		if (*Tsqlite3_module)(unsafe.Pointer(pModule6)).FxUpdate != 0 {
			vtabOnConflict = (*Tsqlite3)(unsafe.Pointer(db)).FvtabOnConflict
			apArg1 = (*TVdbe)(unsafe.Pointer(p)).FapArg
			pX1 = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp3)*56
			i7 = 0
			for {
				if !(i7 < nArg1) {
					break
				}
				*(*uintptr)(unsafe.Pointer(apArg1 + uintptr(i7)*8)) = pX1
				pX1 += 56
				goto _294
			_294:
				;
				i7 = i7 + 1
			}
			(*Tsqlite3)(unsafe.Pointer(db)).FvtabOnConflict = uint8((*TOp)(unsafe.Pointer(pOp)).Fp5)
			rc = (*(*func(*libc.TLS, uintptr, int32, uintptr, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_module)(unsafe.Pointer(pModule6)).FxUpdate})))(tls, pVtab7, nArg1, apArg1, bp+576)
			(*Tsqlite3)(unsafe.Pointer(db)).FvtabOnConflict = vtabOnConflict
			_sqlite3VtabImportErrmsg(tls, p, pVtab7)
			if rc == SQLITE_OK && (*TOp)(unsafe.Pointer(pOp)).Fp1 != 0 {
				(*Tsqlite3)(unsafe.Pointer(db)).FlastRowid = *(*Tsqlite_int64)(unsafe.Pointer(bp + 576))
			}
			if rc&255 == 19 && (*TVTable)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pOp + 16)))).FbConstraint != 0 {
				if int32((*TOp)(unsafe.Pointer(pOp)).Fp5) == 4 {
					rc = SQLITE_OK
				} else {
					if int32((*TOp)(unsafe.Pointer(pOp)).Fp5) == 5 {
						v189 = int32(OE_Abort)
					} else {
						v189 = int32((*TOp)(unsafe.Pointer(pOp)).Fp5)
					}
					(*TVdbe)(unsafe.Pointer(p)).FerrorAction = uint8(v189)
				}
			} else {
				(*TVdbe)(unsafe.Pointer(p)).FnChange = (*TVdbe)(unsafe.Pointer(p)).FnChange + 1
			}
			if rc != 0 {
				goto abort_due_to_error
			}
		}
		goto _188
	_176:
		;
		pOut = _out2Prerelease(tls, p, pOp)
		*(*Ti64)(unsafe.Pointer(pOut)) = int64(_sqlite3BtreeLastPage(tls, (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*32))).FpBt))
		goto _188
	_177:
		;
		pOut = _out2Prerelease(tls, p, pOp)
		pBt3 = (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*32))).FpBt
		newMax = uint32(0)
		if (*TOp)(unsafe.Pointer(pOp)).Fp3 != 0 {
			newMax = _sqlite3BtreeLastPage(tls, pBt3)
			if newMax < uint32((*TOp)(unsafe.Pointer(pOp)).Fp3) {
				newMax = uint32((*TOp)(unsafe.Pointer(pOp)).Fp3)
			}
		}
		*(*Ti64)(unsafe.Pointer(pOut)) = int64(_sqlite3BtreeMaxPageCount(tls, pBt3, newMax))
		goto _188
	_179:
		;
	_178:
		;
		pCtx2 = *(*uintptr)(unsafe.Pointer(pOp + 16))
		pOut = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp3)*56
		if (*Tsqlite3_context)(unsafe.Pointer(pCtx2)).FpOut != pOut {
			(*Tsqlite3_context)(unsafe.Pointer(pCtx2)).FpVdbe = p
			(*Tsqlite3_context)(unsafe.Pointer(pCtx2)).FpOut = pOut
			(*Tsqlite3_context)(unsafe.Pointer(pCtx2)).Fenc = encoding
			i8 = int32((*Tsqlite3_context)(unsafe.Pointer(pCtx2)).Fargc) - 1
			for {
				if !(i8 >= 0) {
					break
				}
				*(*uintptr)(unsafe.Pointer(pCtx2 + 48 + uintptr(i8)*8)) = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp2+i8)*56
				goto _296
			_296:
				;
				i8 = i8 - 1
			}
		}
		(*TMem)(unsafe.Pointer(pOut)).Fflags = uint16(int32((*TMem)(unsafe.Pointer(pOut)).Fflags)&int32(-3520) | 1)
		(*(*func(*libc.TLS, uintptr, int32, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TFuncDef)(unsafe.Pointer((*Tsqlite3_context)(unsafe.Pointer(pCtx2)).FpFunc)).FxSFunc})))(tls, pCtx2, int32((*Tsqlite3_context)(unsafe.Pointer(pCtx2)).Fargc), pCtx2+48)
		if (*Tsqlite3_context)(unsafe.Pointer(pCtx2)).FisError != 0 {
			if (*Tsqlite3_context)(unsafe.Pointer(pCtx2)).FisError > 0 {
				_sqlite3VdbeError(tls, p, __ccgo_ts+3958, libc.VaList(bp+592, Xsqlite3_value_text(tls, pOut)))
				rc = (*Tsqlite3_context)(unsafe.Pointer(pCtx2)).FisError
			}
			_sqlite3VdbeDeleteAuxData(tls, db, p+304, (*Tsqlite3_context)(unsafe.Pointer(pCtx2)).FiOp, (*TOp)(unsafe.Pointer(pOp)).Fp1)
			(*Tsqlite3_context)(unsafe.Pointer(pCtx2)).FisError = 0
			if rc != 0 {
				goto abort_due_to_error
			}
		}
		goto _188
	_180:
		;
		pIn1 = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*56
		v190 = pIn1 + 20
		*(*Tu16)(unsafe.Pointer(v190)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v190))) & int32(-2049))
		goto _188
	_181:
		;
		pIn1 = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*56
		pOut = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp2)*56
		if int32((*TMem)(unsafe.Pointer(pIn1)).Fflags)&2048 != 0 {
			_sqlite3VdbeMemSetInt64(tls, pOut, int64((*TMem)(unsafe.Pointer(pIn1)).FeSubtype))
		} else {
			_sqlite3VdbeMemSetNull(tls, pOut)
		}
		goto _188
	_182:
		;
		pIn1 = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*56
		pOut = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp2)*56
		if int32((*TMem)(unsafe.Pointer(pIn1)).Fflags)&1 != 0 {
			v190 = pOut + 20
			*(*Tu16)(unsafe.Pointer(v190)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v190))) & int32(-2049))
		} else {
			v190 = pOut + 20
			*(*Tu16)(unsafe.Pointer(v190)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v190))) | int32(2048))
			(*TMem)(unsafe.Pointer(pOut)).FeSubtype = uint8(*(*Ti64)(unsafe.Pointer(pIn1)) & int64(255))
		}
		goto _188
	_183:
		;
		pIn1 = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*56
		h = _filterHash(tls, aMem, pOp)
		h = h % uint64((*TMem)(unsafe.Pointer(pIn1)).Fn*int32(8))
		v190 = (*TMem)(unsafe.Pointer(pIn1)).Fz + uintptr(h/8)
		*(*int8)(unsafe.Pointer(v190)) = int8(int32(*(*int8)(unsafe.Pointer(v190))) | int32(1)<<(h&uint64(7)))
		goto _188
	_184:
		;
		pIn1 = aMem + uintptr((*TOp)(unsafe.Pointer(pOp)).Fp1)*56
		h1 = _filterHash(tls, aMem, pOp)
		h1 = h1 % uint64((*TMem)(unsafe.Pointer(pIn1)).Fn*int32(8))
		if int32(*(*int8)(unsafe.Pointer((*TMem)(unsafe.Pointer(pIn1)).Fz + uintptr(h1/8))))&(int32(1)<<(h1&7)) == 0 {
			*(*Tu32)(unsafe.Pointer(p + 212 + 8*4)) = *(*Tu32)(unsafe.Pointer(p + 212 + 8*4)) + 1
			goto jump_to_p2
		} else {
			*(*Tu32)(unsafe.Pointer(p + 212 + 7*4)) = *(*Tu32)(unsafe.Pointer(p + 212 + 7*4)) + 1
		}
		goto _188
	_186:
		;
	_185:
		;
		if v208 = int32((*Tsqlite3)(unsafe.Pointer(db)).FmTrace)&int32(65) != 0 && int32((*TVdbe)(unsafe.Pointer(p)).FminWriteFileFormat) != 254; v208 {
			if *(*uintptr)(unsafe.Pointer(pOp + 16)) != 0 {
				v193 = *(*uintptr)(unsafe.Pointer(pOp + 16))
			} else {
				v193 = (*TVdbe)(unsafe.Pointer(p)).FzSql
			}
			v190 = v193
			zTrace = v190
		}
		if v208 && v190 != 0 {
			if int32((*Tsqlite3)(unsafe.Pointer(db)).FmTrace)&64 != 0 {
				z2 = _sqlite3VdbeExpandSql(tls, p, zTrace)
				(*(*func(*libc.TLS, uintptr, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3)(unsafe.Pointer(db)).Ftrace.FxLegacy})))(tls, (*Tsqlite3)(unsafe.Pointer(db)).FpTraceArg, z2)
				Xsqlite3_free(tls, z2)
			} else {
				if (*Tsqlite3)(unsafe.Pointer(db)).FnVdbeExec > 1 {
					z3 = _sqlite3MPrintf(tls, db, __ccgo_ts+6875, libc.VaList(bp+592, zTrace))
					(*(*func(*libc.TLS, Tu32, uintptr, uintptr, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{*(*uintptr)(unsafe.Pointer(&(*Tsqlite3)(unsafe.Pointer(db)).Ftrace))})))(tls, uint32(SQLITE_TRACE_STMT), (*Tsqlite3)(unsafe.Pointer(db)).FpTraceArg, p, z3)
					_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), z3)
				} else {
					(*(*func(*libc.TLS, Tu32, uintptr, uintptr, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{*(*uintptr)(unsafe.Pointer(&(*Tsqlite3)(unsafe.Pointer(db)).Ftrace))})))(tls, uint32(SQLITE_TRACE_STMT), (*Tsqlite3)(unsafe.Pointer(db)).FpTraceArg, p, zTrace)
				}
			}
		}
		if (*TOp)(unsafe.Pointer(pOp)).Fp1 >= _sqlite3Config.FiOnceResetThreshold {
			if int32((*TOp)(unsafe.Pointer(pOp)).Fopcode) == 185 {
				goto _188
			}
			i9 = int32(1)
			for {
				if !(i9 < (*TVdbe)(unsafe.Pointer(p)).FnOp) {
					break
				}
				if int32((*(*TOp)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FaOp + uintptr(i9)*24))).Fopcode) == 15 {
					(*(*TOp)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FaOp + uintptr(i9)*24))).Fp1 = 0
				}
				goto _304
			_304:
				;
				i9 = i9 + 1
			}
			(*TOp)(unsafe.Pointer(pOp)).Fp1 = 0
		}
		(*TOp)(unsafe.Pointer(pOp)).Fp1 = (*TOp)(unsafe.Pointer(pOp)).Fp1 + 1
		*(*Tu32)(unsafe.Pointer(p + 212 + 6*4)) = *(*Tu32)(unsafe.Pointer(p + 212 + 6*4)) + 1
		goto jump_to_p2
	_187:
		;
		goto _188
	_188:
		;
		goto _1
	_1:
		;
		pOp += 24
	}
	goto abort_due_to_error
abort_due_to_error:
	;
	if (*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed != 0 {
		rc = int32(SQLITE_NOMEM)
	} else {
		if rc == int32(8458) {
			rc = _sqlite3CorruptError(tls, int32(106178))
		}
	}
	if (*TVdbe)(unsafe.Pointer(p)).FzErrMsg == 0 && rc != int32(3082) {
		_sqlite3VdbeError(tls, p, __ccgo_ts+3958, libc.VaList(bp+592, _sqlite3ErrStr(tls, rc)))
	}
	(*TVdbe)(unsafe.Pointer(p)).Frc = rc
	_sqlite3SystemError(tls, db, rc)
	_sqlite3VdbeLogAbort(tls, p, rc, pOp, aOp)
	if int32((*TVdbe)(unsafe.Pointer(p)).FeVdbeState) == 2 {
		_sqlite3VdbeHalt(tls, p)
	}
	if rc == int32(3082) {
		_sqlite3OomFault(tls, db)
	}
	if rc == 11 && int32((*Tsqlite3)(unsafe.Pointer(db)).FautoCommit) == 0 {
		*(*Tu64)(unsafe.Pointer(db + 48)) |= uint64(8589934592)
	}
	rc = int32(SQLITE_ERROR)
	if int32(resetSchemaOnFault) > 0 {
		_sqlite3ResetOneSchema(tls, db, int32(resetSchemaOnFault)-1)
	}
	goto vdbe_return
vdbe_return:
	;
	for nVmStep >= nProgressLimit && (*Tsqlite3)(unsafe.Pointer(db)).FxProgress != 0 {
		nProgressLimit = nProgressLimit + uint64((*Tsqlite3)(unsafe.Pointer(db)).FnProgressOps)
		if (*(*func(*libc.TLS, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3)(unsafe.Pointer(db)).FxProgress})))(tls, (*Tsqlite3)(unsafe.Pointer(db)).FpProgressArg) != 0 {
			nProgressLimit = uint64(18446744073709551615)
			rc = int32(SQLITE_INTERRUPT)
			goto abort_due_to_error
		}
	}
	*(*Tu32)(unsafe.Pointer(p + 212 + 4*4)) += uint32(int32(nVmStep))
	if (*TVdbe)(unsafe.Pointer(p)).FlockMask != 0 {
		_sqlite3VdbeLeave(tls, p)
	}
	return rc
	goto too_big
too_big:
	;
	_sqlite3VdbeError(tls, p, __ccgo_ts+5996, 0)
	rc = int32(SQLITE_TOOBIG)
	goto abort_due_to_error
	goto no_mem
no_mem:
	;
	_sqlite3OomFault(tls, db)
	_sqlite3VdbeError(tls, p, __ccgo_ts+1700, 0)
	rc = int32(SQLITE_NOMEM)
	goto abort_due_to_error
	goto abort_due_to_interrupt
abort_due_to_interrupt:
	;
	rc = int32(SQLITE_INTERRUPT)
	goto abort_due_to_error
	return r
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

func _vdbeIsMatchingIndexKey(tls *libc.TLS, pCur uintptr, bInt int32, mask TBitmask, p uintptr, piRes unsafe.Pointer) (r int32) {
	bp := tls.Alloc(64)
	defer tls.Free(64)
	var aRec uintptr
	var iSerial, idxHdr, idxRec, nRec, szHdr Tu32
	var ii, nCol, nSerial, rc, res, v1 int32
	var _ TMem
	aRec = uintptr(0)
	nRec = uint32(0)
	rc = SQLITE_OK
	*(*[56]byte)(unsafe.Pointer(bp)) = [56]byte{}
	(*(*TMem)(unsafe.Pointer(bp))).Fenc = (*TKeyInfo)(unsafe.Pointer((*TUnpackedRecord)(unsafe.Pointer(p)).FpKeyInfo)).Fenc
	(*(*TMem)(unsafe.Pointer(bp))).Fdb = (*TKeyInfo)(unsafe.Pointer((*TUnpackedRecord)(unsafe.Pointer(p)).FpKeyInfo)).Fdb
	nRec = _sqlite3BtreePayloadSize(tls, pCur)
	if nRec > 2147483647 {
		return _sqlite3CorruptError(tls, int32(93316))
	}
	aRec = _sqlite3MallocZero(tls, uint64(nRec+5))
	if aRec == 0 {
		rc = int32(SQLITE_NOMEM)
	} else {
		rc = _sqlite3BtreePayload(tls, pCur, uint32(0), nRec, aRec)
	}
	if rc == SQLITE_OK {
		szHdr = uint32(0)
		idxHdr = uint32(0)
		if int32(*(*Tu8)(unsafe.Pointer(aRec))) < int32(128) {
			szHdr = uint32(*(*Tu8)(unsafe.Pointer(aRec)))
			v1 = int32(1)
		} else {
			v1 = int32(_sqlite3GetVarint32(tls, aRec, unsafe.Pointer(&szHdr)))
		}
		idxHdr = uint32(uint8(v1))
		if szHdr > 98307 {
			rc = int32(SQLITE_CORRUPT)
		} else {
			res = 0
			idxRec = szHdr
			ii = 0
			nCol = int32((*TKeyInfo)(unsafe.Pointer((*TUnpackedRecord)(unsafe.Pointer(p)).FpKeyInfo)).FnAllField)
			ii = 0
			for {
				if !(ii < nCol && rc == SQLITE_OK) {
					break
				}
				iSerial = uint32(0)
				nSerial = 0
				if idxHdr >= szHdr {
					rc = _sqlite3CorruptError(tls, int32(93347))
					break
				}
				if int32(*(*Tu8)(unsafe.Pointer(aRec + uintptr(idxHdr)))) < int32(128) {
					iSerial = uint32(*(*Tu8)(unsafe.Pointer(aRec + uintptr(idxHdr))))
					v1 = int32(1)
				} else {
					v1 = int32(_sqlite3GetVarint32(tls, aRec+uintptr(idxHdr), unsafe.Pointer(&iSerial)))
				}
				idxHdr = idxHdr + uint32(uint8(v1))
				nSerial = int32(_sqlite3VdbeSerialTypeLen(tls, iSerial))
				if idxRec+uint32(nSerial) > nRec {
					rc = _sqlite3CorruptError(tls, int32(93353))
				} else {
					_sqlite3VdbeSerialGet(tls, aRec+uintptr(idxRec), iSerial, bp)
					if _vdbeSkipField(tls, mask, ii, (*TUnpackedRecord)(unsafe.Pointer(p)).FaMem+uintptr(ii)*56, bp, bInt) == 0 {
						res = _sqlite3MemCompare(tls, bp, (*TUnpackedRecord)(unsafe.Pointer(p)).FaMem+uintptr(ii)*56, *(*uintptr)(unsafe.Pointer((*TUnpackedRecord)(unsafe.Pointer(p)).FpKeyInfo + 32 + uintptr(ii)*8)))
						if res != 0 {
							break
						}
					}
				}
				idxRec = idxRec + _sqlite3VdbeSerialTypeLen(tls, iSerial)
				goto _2
			_2:
				;
				ii = ii + 1
			}
			*(*int32)(piRes) = res
		}
	}
	Xsqlite3_free(tls, aRec)
	return rc
}

func _sqlite3_exec__ccgo_gp(tls *libc.TLS, db uintptr, zSql uintptr, __ccgo_fp_xCallback Tsqlite3_callback, pArg uintptr, pzErrMsg unsafe.Pointer) (r int32) {
	var azCols, azVals, pStmt, zLeftover uintptr
	var callbackIsInit, i, nCol, rc int32
	rc = SQLITE_OK
	pStmt = uintptr(0)
	azCols = uintptr(0)
	if !(_sqlite3SafetyCheckOk(tls, db) != 0) {
		return _sqlite3MisuseError(tls, int32(143270))
	}
	if zSql == 0 {
		zSql = __ccgo_ts + 1730
	}
	Xsqlite3_mutex_enter(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	_sqlite3Error(tls, db, SQLITE_OK)
	for rc == SQLITE_OK && *(*int8)(unsafe.Pointer(zSql)) != 0 {
		nCol = 0
		azVals = uintptr(0)
		pStmt = uintptr(0)
		rc = _sqlite3_prepare_v2__ccgo_gp(tls, db, zSql, -int32(1), unsafe.Pointer(&pStmt), unsafe.Pointer(&zLeftover))
		if rc != SQLITE_OK {
			continue
		}
		if !(pStmt != 0) {
			zSql = zLeftover
			continue
		}
		callbackIsInit = 0
		for int32(1) != 0 {
			rc = Xsqlite3_step(tls, pStmt)
			if __ccgo_fp_xCallback != 0 && (int32(SQLITE_ROW) == rc || int32(SQLITE_DONE) == rc && !(callbackIsInit != 0) && (*Tsqlite3)(unsafe.Pointer(db)).Fflags&256 != 0) {
				if !(callbackIsInit != 0) {
					nCol = Xsqlite3_column_count(tls, pStmt)
					azCols = _sqlite3DbMallocRaw(tls, db, uint64(uint64(int32(2)*nCol+int32(1))*8))
					if azCols == 0 {
						goto exec_out
					}
					i = 0
					for {
						if !(i < nCol) {
							break
						}
						*(*uintptr)(unsafe.Pointer(azCols + uintptr(i)*8)) = Xsqlite3_column_name(tls, pStmt, i)
						goto _1
					_1:
						;
						i = i + 1
					}
					callbackIsInit = int32(1)
				}
				if rc == 100 {
					azVals = azCols + uintptr(nCol)*8
					i = 0
					for {
						if !(i < nCol) {
							break
						}
						*(*uintptr)(unsafe.Pointer(azVals + uintptr(i)*8)) = Xsqlite3_column_text(tls, pStmt, i)
						if !(*(*uintptr)(unsafe.Pointer(azVals + uintptr(i)*8)) != 0) && Xsqlite3_column_type(tls, pStmt, i) != 5 {
							_sqlite3OomFault(tls, db)
							goto exec_out
						}
						goto _2
					_2:
						;
						i = i + 1
					}
					*(*uintptr)(unsafe.Pointer(azVals + uintptr(i)*8)) = uintptr(0)
				}
				if (*(*func(*libc.TLS, uintptr, int32, uintptr, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{__ccgo_fp_xCallback})))(tls, pArg, nCol, azVals, azCols) != 0 {
					rc = int32(SQLITE_ABORT)
					_sqlite3VdbeFinalize(tls, pStmt)
					pStmt = uintptr(0)
					_sqlite3Error(tls, db, int32(SQLITE_ABORT))
					goto exec_out
				}
			}
			if rc != 100 {
				rc = _sqlite3VdbeFinalize(tls, pStmt)
				pStmt = uintptr(0)
				zSql = zLeftover
				for int32(_sqlite3CtypeMap[uint8(*(*int8)(unsafe.Pointer(zSql)))])&1 != 0 {
					zSql = zSql + 1
				}
				break
			}
		}
		_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), azCols)
		azCols = uintptr(0)
	}
	goto exec_out
exec_out:
	;
	if pStmt != 0 {
		_sqlite3VdbeFinalize(tls, pStmt)
	}
	_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), azCols)
	rc = _sqlite3ApiExit(tls, db, rc)
	if rc != SQLITE_OK && pzErrMsg != nil {
		*(*uintptr)(pzErrMsg) = _sqlite3DbStrDup(tls, uintptr(0), Xsqlite3_errmsg(tls, db))
		if *(*uintptr)(pzErrMsg) == 0 {
			rc = int32(SQLITE_NOMEM)
			_sqlite3Error(tls, db, int32(SQLITE_NOMEM))
		}
	} else {
		if pzErrMsg != nil {
			*(*uintptr)(pzErrMsg) = uintptr(0)
		}
	}
	Xsqlite3_mutex_leave(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	return rc
}

func _sqlite3MemRealValueRCSlowPath(tls *libc.TLS, pMem unsafe.Pointer, pValue unsafe.Pointer) (r int32) {
	var i, j, n, rc, v2 int32
	var z, zCopy, zCopy1 uintptr
	rc = SQLITE_OK
	*(*float64)(pValue) = float64(0)
	if int32(*(*Tu8)(unsafe.Add(pMem, 22))) == 1 {
		zCopy = _sqlite3DbStrNDup(tls, *(*uintptr)(unsafe.Add(pMem, 24)), *(*uintptr)(unsafe.Add(pMem, 8)), uint64(*(*int32)(unsafe.Add(pMem, 16))))
		if zCopy != 0 {
			rc = _sqlite3AtoF(tls, zCopy, pValue)
			_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(*(*uintptr)(unsafe.Add(pMem, 24))), zCopy)
		}
		return rc
	} else {
		n = *(*int32)(unsafe.Add(pMem, 16)) & int32(-2)
		zCopy1 = _sqlite3DbMallocRaw(tls, *(*uintptr)(unsafe.Add(pMem, 24)), uint64(n/2+2))
		if zCopy1 != 0 {
			z = *(*uintptr)(unsafe.Add(pMem, 8))
			if int32(*(*Tu8)(unsafe.Add(pMem, 22))) == 2 {
				v2 = int32(0)
				j = v2
				i = v2
				for {
					if !(i < n-1) {
						break
					}
					*(*int8)(unsafe.Pointer(zCopy1 + uintptr(j))) = *(*int8)(unsafe.Pointer(z + uintptr(i)))
					if int32(*(*int8)(unsafe.Pointer(z + uintptr(i+1)))) != 0 {
						break
					}
					goto _1
				_1:
					;
					i = i + 2
					j = j + 1
				}
			} else {
				v2 = int32(0)
				j = v2
				i = v2
				for {
					if !(i < n-1) {
						break
					}
					if int32(*(*int8)(unsafe.Pointer(z + uintptr(i)))) != 0 {
						break
					}
					*(*int8)(unsafe.Pointer(zCopy1 + uintptr(j))) = *(*int8)(unsafe.Pointer(z + uintptr(i+1)))
					goto _3
				_3:
					;
					i = i + 2
					j = j + 1
				}
			}
			*(*int8)(unsafe.Pointer(zCopy1 + uintptr(j))) = 0
			rc = _sqlite3AtoF(tls, zCopy1, pValue)
			if i < n {
				rc = -int32(100)
			}
			_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(*(*uintptr)(unsafe.Add(pMem, 24))), zCopy1)
		}
		return rc
	}
	return r
}

func _sqlite3VdbeMemZeroTerminateIfAble(tls *libc.TLS, pMem unsafe.Pointer) (r int32) {
	var v1 unsafe.Pointer
	if int32(*(*Tu16)(unsafe.Add(pMem, 20)))&int32(25090) != 2 {
		return 0
	}
	if int32(*(*Tu8)(unsafe.Add(pMem, 22))) != 1 {
		return 0
	}
	if int32(*(*Tu16)(unsafe.Add(pMem, 20)))&4096 != 0 {
		if *(*uintptr)(unsafe.Add(pMem, 48)) == __ccgo_fp(callbackXsqlite3_free()) && Xsqlite3_msize(tls, *(*uintptr)(unsafe.Add(pMem, 8))) >= uint64(*(*int32)(unsafe.Add(pMem, 16))+int32(1)) {
			*(*int8)(unsafe.Pointer(*(*uintptr)(unsafe.Add(pMem, 8)) + uintptr(*(*int32)(unsafe.Add(pMem, 16))))) = 0
			v1 = unsafe.Add(pMem, 20)
			*(*Tu16)(v1) = Tu16(int32(*(*Tu16)(v1)) | int32(512))
			return int32(1)
		}
		if *(*uintptr)(unsafe.Add(pMem, 48)) == __ccgo_fp(callback_sqlite3RCStrUnref()) {
			v1 = unsafe.Add(pMem, 20)
			*(*Tu16)(v1) = Tu16(int32(*(*Tu16)(v1)) | int32(512))
			return int32(1)
		}
	} else {
		if *(*int32)(unsafe.Add(pMem, 32)) >= *(*int32)(unsafe.Add(pMem, 16))+1 {
			*(*int8)(unsafe.Pointer(*(*uintptr)(unsafe.Add(pMem, 8)) + uintptr(*(*int32)(unsafe.Add(pMem, 16))))) = 0
			v1 = unsafe.Add(pMem, 20)
			*(*Tu16)(v1) = Tu16(int32(*(*Tu16)(v1)) | int32(512))
			return int32(1)
		}
	}
	return 0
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
			if !(i < length && int32(*(*int8)(unsafe.Pointer(zNum + uintptr(i)))) == 0) {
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
	for zNum < zEnd && int32(_sqlite3CtypeMap[uint8(*(*int8)(unsafe.Pointer(zNum)))])&1 != 0 {
		zNum = zNum + uintptr(incr)
	}
	if zNum < zEnd {
		if int32(*(*int8)(unsafe.Pointer(zNum))) == 45 {
			neg = int32(1)
			zNum = zNum + uintptr(incr)
		} else {
			if int32(*(*int8)(unsafe.Pointer(zNum))) == 43 {
				zNum = zNum + uintptr(incr)
			}
		}
	}
	zStart = zNum
	for zNum < zEnd && int32(*(*int8)(unsafe.Pointer(zNum))) == 48 {
		zNum = zNum + uintptr(incr)
	}
	i = 0
	for {
		if v4 = zNum+uintptr(i) < zEnd; v4 {
			v3 = uint32(*(*int8)(unsafe.Pointer(zNum + uintptr(i)))) - uint32(48)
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
					if !(int32(_sqlite3CtypeMap[uint8(*(*int8)(unsafe.Pointer(zNum + uintptr(jj))))])&int32(1) != 0) {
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

func _balance_quick(tls *libc.TLS, pParent uintptr, pPage uintptr, pSpace uintptr) (r int32) {
	bp := tls.Alloc(128)
	defer tls.Free(128)
	var pBt, pNew, pOut, pStop, v1, v3 uintptr
	var pgnoNew TPgno
	var rc int32
	var v2 Tu8
	var _ TCellArray
	var _ uintptr
	var _ Tu16
	pBt = (*TMemPage)(unsafe.Pointer(pPage)).FpBt
	if int32((*TMemPage)(unsafe.Pointer(pPage)).FnCell) == 0 {
		return _sqlite3CorruptError(tls, int32(81195))
	}
	rc = _allocateBtreePage(tls, pBt, unsafe.Pointer(&pNew), unsafe.Pointer(&pgnoNew), uint32(0), uint8(0))
	if rc == SQLITE_OK {
		pOut = pSpace + 4
		*(*uintptr)(unsafe.Pointer(bp)) = *(*uintptr)(unsafe.Pointer(pPage + 40))
		*(*Tu16)(unsafe.Pointer(bp + 8)) = (*(*func(*libc.TLS, uintptr, uintptr) Tu16)(unsafe.Pointer(&struct{ uintptr }{(*TMemPage)(unsafe.Pointer(pPage)).FxCellSize})))(tls, pPage, *(*uintptr)(unsafe.Pointer(bp)))
		_zeroPage(tls, pNew, int32(13))
		(*(*TCellArray)(unsafe.Pointer(bp + 16))).FnCell = int32(1)
		(*(*TCellArray)(unsafe.Pointer(bp + 16))).FpRef = pPage
		(*(*TCellArray)(unsafe.Pointer(bp + 16))).FapCell = bp
		(*(*TCellArray)(unsafe.Pointer(bp + 16))).FszCell = bp + 8
		*(*uintptr)(unsafe.Pointer(bp + 16 + 32)) = (*TMemPage)(unsafe.Pointer(pPage)).FaDataEnd
		*(*int32)(unsafe.Pointer(bp + 16 + 80)) = int32(2)
		*(*int32)(unsafe.Pointer(bp + 16 + 80 + uintptr(20))) = int32(0x7fffffff)
		rc = _rebuildPage(tls, unsafe.Pointer(bp+16), 0, int32(1), pNew)
		if rc != 0 {
			_releasePage(tls, pNew)
			return rc
		}
		(*TMemPage)(unsafe.Pointer(pNew)).FnFree = int32((*TBtShared)(unsafe.Pointer(pBt)).FusableSize - uint32((*TMemPage)(unsafe.Pointer(pNew)).FcellOffset) - 2 - uint32(*(*Tu16)(unsafe.Pointer(bp + 8))))
		if (*TBtShared)(unsafe.Pointer(pBt)).FautoVacuum != 0 {
			_ptrmapPut(tls, pBt, pgnoNew, uint8(PTRMAP_BTREE), (*TMemPage)(unsafe.Pointer(pParent)).Fpgno, unsafe.Pointer(&rc))
			if int32(*(*Tu16)(unsafe.Pointer(bp + 8))) > int32((*TMemPage)(unsafe.Pointer(pNew)).FminLocal) {
				_ptrmapPutOvflPtr(tls, pNew, pNew, *(*uintptr)(unsafe.Pointer(bp)), unsafe.Pointer(&rc))
			}
		}
		*(*uintptr)(unsafe.Pointer(bp)) = (*TMemPage)(unsafe.Pointer(pPage)).FaData + uintptr(int32((*TMemPage)(unsafe.Pointer(pPage)).FmaskPage)&(int32(*(*Tu8)(unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FaCellIdx + uintptr(int32(2)*(int32((*TMemPage)(unsafe.Pointer(pPage)).FnCell)-1)))))<<int32(8)|int32(*(*Tu8)(unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FaCellIdx + uintptr(int32(2)*(int32((*TMemPage)(unsafe.Pointer(pPage)).FnCell)-1)) + 1)))))
		pStop = *(*uintptr)(unsafe.Pointer(bp)) + 9
		for {
			v1 = *(*uintptr)(unsafe.Pointer(bp))
			*(*uintptr)(unsafe.Pointer(bp)) = *(*uintptr)(unsafe.Pointer(bp)) + 1
			if !(int32(*(*Tu8)(unsafe.Pointer(v1)))&128 != 0 && *(*uintptr)(unsafe.Pointer(bp)) < pStop) {
				break
			}
		}
		pStop = *(*uintptr)(unsafe.Pointer(bp)) + 9
		for {
			v1 = *(*uintptr)(unsafe.Pointer(bp))
			*(*uintptr)(unsafe.Pointer(bp)) = *(*uintptr)(unsafe.Pointer(bp)) + 1
			v2 = *(*Tu8)(unsafe.Pointer(v1))
			v3 = pOut
			pOut = pOut + 1
			*(*Tu8)(unsafe.Pointer(v3)) = v2
			if !(int32(v2)&128 != 0 && *(*uintptr)(unsafe.Pointer(bp)) < pStop) {
				break
			}
		}
		if rc == SQLITE_OK {
			rc = _insertCell(tls, pParent, int32((*TMemPage)(unsafe.Pointer(pParent)).FnCell), pSpace, int32(int64(pOut)-int64(pSpace)), uintptr(0), (*TMemPage)(unsafe.Pointer(pPage)).Fpgno)
		}
		_sqlite3Put4byte(tls, unsafe.Pointer((*TMemPage)(unsafe.Pointer(pParent)).FaData+uintptr(int32((*TMemPage)(unsafe.Pointer(pParent)).FhdrOffset)+8)), pgnoNew)
		_releasePage(tls, pNew)
	}
	return rc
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

func _clearCellOverflow(tls *libc.TLS, pPage uintptr, pCell uintptr, pInfo unsafe.Pointer) (r int32) {
	var iNext, ovflPgno TPgno
	var nOvfl, rc, v1 int32
	var ovflPageSize Tu32
	var pBt, pOvfl, v2 uintptr
	var v3 bool
	if pCell+uintptr(*(*Tu16)(unsafe.Add(pInfo, 22))) > (*TMemPage)(unsafe.Pointer(pPage)).FaDataEnd {
		return _sqlite3CorruptError(tls, int32(80174))
	}
	ovflPgno = _sqlite3Get4byte(tls, unsafe.Pointer(pCell+uintptr(*(*Tu16)(unsafe.Add(pInfo, 22)))-uintptr(4)))
	pBt = (*TMemPage)(unsafe.Pointer(pPage)).FpBt
	ovflPageSize = (*TBtShared)(unsafe.Pointer(pBt)).FusableSize - 4
	nOvfl = int32((*(*Tu32)(unsafe.Add(pInfo, 16)) - uint32(*(*Tu16)(unsafe.Add(pInfo, 20))) + ovflPageSize - 1) / ovflPageSize)
	for {
		v1 = nOvfl
		nOvfl = nOvfl - 1
		if !(v1 != 0) {
			break
		}
		iNext = uint32(0)
		pOvfl = uintptr(0)
		if ovflPgno < 2 || ovflPgno > _btreePagecount(tls, pBt) {
			return _sqlite3CorruptError(tls, int32(80191))
		}
		if nOvfl != 0 {
			rc = _getOverflowPage(tls, pBt, ovflPgno, unsafe.Pointer(&pOvfl), unsafe.Pointer(&iNext))
			if rc != 0 {
				return rc
			}
		}
		if v3 = pOvfl != 0; !v3 {
			v2 = _btreePageLookup(tls, pBt, ovflPgno)
			pOvfl = v2
		}
		if (v3 || v2 != 0) && _sqlite3PagerPageRefcount(tls, (*TMemPage)(unsafe.Pointer(pOvfl)).FpDbPage) != 1 {
			rc = _sqlite3CorruptError(tls, int32(80211))
		} else {
			rc = _freePage2(tls, pBt, pOvfl, ovflPgno)
		}
		if pOvfl != 0 {
			_sqlite3PagerUnref(tls, (*TMemPage)(unsafe.Pointer(pOvfl)).FpDbPage)
		}
		if rc != 0 {
			return rc
		}
		ovflPgno = iNext
	}
	return SQLITE_OK
}

func _ptrmapPutOvflPtr(tls *libc.TLS, pPage uintptr, pSrc uintptr, pCell uintptr, pRC unsafe.Pointer) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var ovfl TPgno
	var _ TCellInfo
	if *(*int32)(pRC) != 0 {
		return
	}
	(*(*func(*libc.TLS, uintptr, uintptr, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TMemPage)(unsafe.Pointer(pPage)).FxParseCell})))(tls, pPage, pCell, bp)
	if uint32((*(*TCellInfo)(unsafe.Pointer(bp))).FnLocal) < (*(*TCellInfo)(unsafe.Pointer(bp))).FnPayload {
		if uint64(pCell) < uint64((*TMemPage)(unsafe.Pointer(pSrc)).FaDataEnd) && uint64(pCell+uintptr((*(*TCellInfo)(unsafe.Pointer(bp))).FnLocal)) > uint64((*TMemPage)(unsafe.Pointer(pSrc)).FaDataEnd) {
			*(*int32)(pRC) = _sqlite3CorruptError(tls, int32(74764))
			return
		}
		ovfl = _sqlite3Get4byte(tls, unsafe.Pointer(pCell+uintptr(int32((*(*TCellInfo)(unsafe.Pointer(bp))).FnSize)-4)))
		_ptrmapPut(tls, (*TMemPage)(unsafe.Pointer(pPage)).FpBt, ovfl, uint8(PTRMAP_OVERFLOW1), (*TMemPage)(unsafe.Pointer(pPage)).Fpgno, pRC)
	}
}

func _sqlite3BtreeCount(tls *libc.TLS, db uintptr, pCur uintptr, pnEntry unsafe.Pointer) (r int32) {
	var iIdx, rc int32
	var nEntry Ti64
	var pPage uintptr
	nEntry = 0
	rc = _moveToRoot(tls, pCur)
	if rc == 16 {
		*(*Ti64)(pnEntry) = 0
		return SQLITE_OK
	}
	for rc == SQLITE_OK && !(libc.AtomicLoadNInt32(db+440, int32(0)) != 0) {
		pPage = (*TBtCursor)(unsafe.Pointer(pCur)).FpPage
		if (*TMemPage)(unsafe.Pointer(pPage)).Fleaf != 0 || !((*TMemPage)(unsafe.Pointer(pPage)).FintKey != 0) {
			nEntry = nEntry + int64((*TMemPage)(unsafe.Pointer(pPage)).FnCell)
		}
		if (*TMemPage)(unsafe.Pointer(pPage)).Fleaf != 0 {
			for cond := true; cond; cond = int32((*TBtCursor)(unsafe.Pointer(pCur)).Fix) >= int32((*TMemPage)(unsafe.Pointer((*TBtCursor)(unsafe.Pointer(pCur)).FpPage)).FnCell) {
				if int32((*TBtCursor)(unsafe.Pointer(pCur)).FiPage) == 0 {
					*(*Ti64)(pnEntry) = nEntry
					return _moveToRoot(tls, pCur)
				}
				_moveToParent(tls, pCur)
			}
			(*TBtCursor)(unsafe.Pointer(pCur)).Fix = (*TBtCursor)(unsafe.Pointer(pCur)).Fix + 1
			pPage = (*TBtCursor)(unsafe.Pointer(pCur)).FpPage
		}
		iIdx = int32((*TBtCursor)(unsafe.Pointer(pCur)).Fix)
		if iIdx == int32((*TMemPage)(unsafe.Pointer(pPage)).FnCell) {
			rc = _moveToChild(tls, pCur, _sqlite3Get4byte(tls, unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FaData+uintptr(int32((*TMemPage)(unsafe.Pointer(pPage)).FhdrOffset)+8))))
		} else {
			rc = _moveToChild(tls, pCur, _sqlite3Get4byte(tls, unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FaData+uintptr(int32((*TMemPage)(unsafe.Pointer(pPage)).FmaskPage)&(int32(*(*Tu8)(unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FaCellIdx + uintptr(int32(2)*iIdx))))<<int32(8)|int32(*(*Tu8)(unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FaCellIdx + uintptr(int32(2)*iIdx) + 1))))))))
		}
	}
	return rc
}

func _sqlite3BtreeDelete(tls *libc.TLS, pCur uintptr, flags Tu8) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var bPreserve Tu8
	var iCellDepth, iCellIdx, nCell, rc int32
	var n TPgno
	var p, pBt, pCell, pLeaf, pPage, pTmp, v2 uintptr
	var v1 Ti8
	var _ TCellInfo
	p = (*TBtCursor)(unsafe.Pointer(pCur)).FpBtree
	pBt = (*TBtree)(unsafe.Pointer(p)).FpBt
	if int32((*TBtCursor)(unsafe.Pointer(pCur)).FeState) != CURSOR_VALID {
		if int32((*TBtCursor)(unsafe.Pointer(pCur)).FeState) >= 3 {
			rc = _btreeRestoreCursorPosition(tls, pCur)
			if rc != 0 || int32((*TBtCursor)(unsafe.Pointer(pCur)).FeState) != CURSOR_VALID {
				return rc
			}
		} else {
			return _sqlite3CorruptError(tls, int32(83043))
		}
	}
	iCellDepth = int32((*TBtCursor)(unsafe.Pointer(pCur)).FiPage)
	iCellIdx = int32((*TBtCursor)(unsafe.Pointer(pCur)).Fix)
	pPage = (*TBtCursor)(unsafe.Pointer(pCur)).FpPage
	if int32((*TMemPage)(unsafe.Pointer(pPage)).FnCell) <= iCellIdx {
		return _sqlite3CorruptError(tls, int32(83052))
	}
	pCell = (*TMemPage)(unsafe.Pointer(pPage)).FaData + uintptr(int32((*TMemPage)(unsafe.Pointer(pPage)).FmaskPage)&(int32(*(*Tu8)(unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FaCellIdx + uintptr(int32(2)*iCellIdx))))<<int32(8)|int32(*(*Tu8)(unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FaCellIdx + uintptr(int32(2)*iCellIdx) + 1)))))
	if (*TMemPage)(unsafe.Pointer(pPage)).FnFree < 0 && _btreeComputeFreeSpace(tls, pPage) != 0 {
		return _sqlite3CorruptError(tls, int32(83056))
	}
	if pCell < (*TMemPage)(unsafe.Pointer(pPage)).FaCellIdx+uintptr((*TMemPage)(unsafe.Pointer(pPage)).FnCell) {
		return _sqlite3CorruptError(tls, int32(83059))
	}
	bPreserve = libc.BoolUint8(int32(flags)&2 != 0)
	if bPreserve != 0 {
		if !((*TMemPage)(unsafe.Pointer(pPage)).Fleaf != 0) || (*TMemPage)(unsafe.Pointer(pPage)).FnFree+int32((*(*func(*libc.TLS, uintptr, uintptr) Tu16)(unsafe.Pointer(&struct{ uintptr }{(*TMemPage)(unsafe.Pointer(pPage)).FxCellSize})))(tls, pPage, pCell))+2 > int32((*TBtShared)(unsafe.Pointer(pBt)).FusableSize*uint32(2)/uint32(3)) || int32((*TMemPage)(unsafe.Pointer(pPage)).FnCell) == 1 {
			rc = _saveCursorKey(tls, pCur)
			if rc != 0 {
				return rc
			}
		} else {
			bPreserve = uint8(2)
		}
	}
	if !((*TMemPage)(unsafe.Pointer(pPage)).Fleaf != 0) {
		rc = _sqlite3BtreePrevious(tls, pCur, 0)
		if rc != 0 {
			return rc
		}
	}
	if int32((*TBtCursor)(unsafe.Pointer(pCur)).FcurFlags)&32 != 0 {
		rc = _saveAllCursors(tls, pBt, (*TBtCursor)(unsafe.Pointer(pCur)).FpgnoRoot, pCur)
		if rc != 0 {
			return rc
		}
	}
	if (*TBtCursor)(unsafe.Pointer(pCur)).FpKeyInfo == 0 && (*TBtree)(unsafe.Pointer(p)).FhasIncrblobCur != 0 {
		_invalidateIncrblobCursors(tls, p, (*TBtCursor)(unsafe.Pointer(pCur)).FpgnoRoot, (*TBtCursor)(unsafe.Pointer(pCur)).Finfo.FnKey, 0)
	}
	rc = _sqlite3PagerWrite(tls, (*TMemPage)(unsafe.Pointer(pPage)).FpDbPage)
	if rc != 0 {
		return rc
	}
	(*(*func(*libc.TLS, uintptr, uintptr, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TMemPage)(unsafe.Pointer(pPage)).FxParseCell})))(tls, pPage, pCell, bp)
	if uint32((*(*TCellInfo)(unsafe.Pointer(bp))).FnLocal) != (*(*TCellInfo)(unsafe.Pointer(bp))).FnPayload {
		rc = _clearCellOverflow(tls, pPage, pCell, unsafe.Pointer(bp))
	} else {
		rc = SQLITE_OK
	}
	_dropCell(tls, pPage, iCellIdx, int32((*(*TCellInfo)(unsafe.Pointer(bp))).FnSize), unsafe.Pointer(&rc))
	if rc != 0 {
		return rc
	}
	if !((*TMemPage)(unsafe.Pointer(pPage)).Fleaf != 0) {
		pLeaf = (*TBtCursor)(unsafe.Pointer(pCur)).FpPage
		if (*TMemPage)(unsafe.Pointer(pLeaf)).FnFree < 0 {
			rc = _btreeComputeFreeSpace(tls, pLeaf)
			if rc != 0 {
				return rc
			}
		}
		if iCellDepth < int32((*TBtCursor)(unsafe.Pointer(pCur)).FiPage)-1 {
			n = (*TMemPage)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pCur + 144 + uintptr(iCellDepth+1)*8)))).Fpgno
		} else {
			n = (*TMemPage)(unsafe.Pointer((*TBtCursor)(unsafe.Pointer(pCur)).FpPage)).Fpgno
		}
		pCell = (*TMemPage)(unsafe.Pointer(pLeaf)).FaData + uintptr(int32((*TMemPage)(unsafe.Pointer(pLeaf)).FmaskPage)&(int32(*(*Tu8)(unsafe.Pointer((*TMemPage)(unsafe.Pointer(pLeaf)).FaCellIdx + uintptr(int32(2)*(int32((*TMemPage)(unsafe.Pointer(pLeaf)).FnCell)-1)))))<<int32(8)|int32(*(*Tu8)(unsafe.Pointer((*TMemPage)(unsafe.Pointer(pLeaf)).FaCellIdx + uintptr(int32(2)*(int32((*TMemPage)(unsafe.Pointer(pLeaf)).FnCell)-1)) + 1)))))
		if pCell < (*TMemPage)(unsafe.Pointer(pLeaf)).FaData+4 {
			return _sqlite3CorruptError(tls, int32(83150))
		}
		nCell = int32((*(*func(*libc.TLS, uintptr, uintptr) Tu16)(unsafe.Pointer(&struct{ uintptr }{(*TMemPage)(unsafe.Pointer(pLeaf)).FxCellSize})))(tls, pLeaf, pCell))
		pTmp = (*TBtShared)(unsafe.Pointer(pBt)).FpTmpSpace
		rc = _sqlite3PagerWrite(tls, (*TMemPage)(unsafe.Pointer(pLeaf)).FpDbPage)
		if rc == SQLITE_OK {
			rc = _insertCell(tls, pPage, iCellIdx, pCell-4, nCell+4-libc.BoolInt32(int32(*(*uint8)(unsafe.Pointer(pCell))) == 2), pTmp, n)
		}
		_dropCell(tls, pLeaf, int32((*TMemPage)(unsafe.Pointer(pLeaf)).FnCell)-1, nCell, unsafe.Pointer(&rc))
		if rc != 0 {
			return rc
		}
	}
	if (*TMemPage)(unsafe.Pointer((*TBtCursor)(unsafe.Pointer(pCur)).FpPage)).FnFree*3 <= int32((*TBtShared)(unsafe.Pointer((*TBtCursor)(unsafe.Pointer(pCur)).FpBt)).FusableSize)*2 {
		rc = SQLITE_OK
	} else {
		rc = _balance(tls, pCur)
	}
	if rc == SQLITE_OK && int32((*TBtCursor)(unsafe.Pointer(pCur)).FiPage) > iCellDepth {
		_releasePageNotNull(tls, (*TBtCursor)(unsafe.Pointer(pCur)).FpPage)
		(*TBtCursor)(unsafe.Pointer(pCur)).FiPage = (*TBtCursor)(unsafe.Pointer(pCur)).FiPage - 1
		for int32((*TBtCursor)(unsafe.Pointer(pCur)).FiPage) > iCellDepth {
			v2 = pCur + 84
			v1 = *(*Ti8)(unsafe.Pointer(v2))
			*(*Ti8)(unsafe.Pointer(v2)) = *(*Ti8)(unsafe.Pointer(v2)) - 1
			_releasePage(tls, *(*uintptr)(unsafe.Pointer(pCur + 144 + uintptr(v1)*8)))
		}
		(*TBtCursor)(unsafe.Pointer(pCur)).FpPage = *(*uintptr)(unsafe.Pointer(pCur + 144 + uintptr((*TBtCursor)(unsafe.Pointer(pCur)).FiPage)*8))
		rc = _balance(tls, pCur)
	}
	if rc == SQLITE_OK {
		if int32(bPreserve) > 1 {
			(*TBtCursor)(unsafe.Pointer(pCur)).FeState = uint8(CURSOR_SKIPNEXT)
			if iCellIdx >= int32((*TMemPage)(unsafe.Pointer(pPage)).FnCell) {
				(*TBtCursor)(unsafe.Pointer(pCur)).FskipNext = -int32(1)
				(*TBtCursor)(unsafe.Pointer(pCur)).Fix = uint16(int32((*TMemPage)(unsafe.Pointer(pPage)).FnCell) - 1)
			} else {
				(*TBtCursor)(unsafe.Pointer(pCur)).FskipNext = int32(1)
			}
		} else {
			rc = _moveToRoot(tls, pCur)
			if bPreserve != 0 {
				_btreeReleaseAllCursorPages(tls, pCur)
				(*TBtCursor)(unsafe.Pointer(pCur)).FeState = uint8(CURSOR_REQUIRESEEK)
			}
			if rc == 16 {
				rc = SQLITE_OK
			}
		}
	}
	return rc
}

func _clearDatabasePage(tls *libc.TLS, pBt uintptr, pgno TPgno, freePageFlag int32, pnChange unsafe.Pointer) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var hdr, i, rc, v2 int32
	var pCell, pPage uintptr
	var _ TCellInfo
	if pgno > _btreePagecount(tls, pBt) {
		return _sqlite3CorruptError(tls, int32(83413))
	}
	if freePageFlag>>1 > 20 {
		return _sqlite3CorruptError(tls, int32(83416))
	}
	rc = _getAndInitPage(tls, pBt, pgno, unsafe.Pointer(&pPage), 0)
	if rc != 0 {
		return rc
	}
	if int32((*TBtShared)(unsafe.Pointer(pBt)).FopenFlags)&4 == 0 && _sqlite3PagerPageRefcount(tls, (*TMemPage)(unsafe.Pointer(pPage)).FpDbPage) != int32(1)+libc.BoolInt32(pgno == 1) {
		rc = _sqlite3CorruptError(tls, int32(83423))
		goto cleardatabasepage_out
	}
	hdr = int32((*TMemPage)(unsafe.Pointer(pPage)).FhdrOffset)
	i = 0
	for {
		if !(i < int32((*TMemPage)(unsafe.Pointer(pPage)).FnCell)) {
			break
		}
		pCell = (*TMemPage)(unsafe.Pointer(pPage)).FaData + uintptr(int32((*TMemPage)(unsafe.Pointer(pPage)).FmaskPage)&(int32(*(*Tu8)(unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FaCellIdx + uintptr(int32(2)*i))))<<int32(8)|int32(*(*Tu8)(unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FaCellIdx + uintptr(int32(2)*i) + 1)))))
		if !((*TMemPage)(unsafe.Pointer(pPage)).Fleaf != 0) {
			rc = _clearDatabasePage(tls, pBt, _sqlite3Get4byte(tls, unsafe.Pointer(pCell)), freePageFlag+2|1, pnChange)
			if rc != 0 {
				goto cleardatabasepage_out
			}
		}
		(*(*func(*libc.TLS, uintptr, uintptr, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TMemPage)(unsafe.Pointer(pPage)).FxParseCell})))(tls, pPage, pCell, bp)
		if uint32((*(*TCellInfo)(unsafe.Pointer(bp))).FnLocal) != (*(*TCellInfo)(unsafe.Pointer(bp))).FnPayload {
			rc = _clearCellOverflow(tls, pPage, pCell, unsafe.Pointer(bp))
		} else {
			rc = SQLITE_OK
		}
		if rc != 0 {
			goto cleardatabasepage_out
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	if !((*TMemPage)(unsafe.Pointer(pPage)).Fleaf != 0) {
		rc = _clearDatabasePage(tls, pBt, _sqlite3Get4byte(tls, unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FaData+uintptr(hdr+8))), freePageFlag+2|1, pnChange)
		if rc != 0 {
			goto cleardatabasepage_out
		}
		if (*TMemPage)(unsafe.Pointer(pPage)).FintKey != 0 {
			pnChange = nil
		}
	}
	if pnChange != nil {
		*(*Ti64)(pnChange) += int64((*TMemPage)(unsafe.Pointer(pPage)).FnCell)
	}
	if freePageFlag&1 != 0 {
		_freePage(tls, pPage, unsafe.Pointer(&rc))
	} else {
		v2 = _sqlite3PagerWrite(tls, (*TMemPage)(unsafe.Pointer(pPage)).FpDbPage)
		rc = v2
		if v2 == 0 {
			_zeroPage(tls, pPage, int32(*(*Tu8)(unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FaData + uintptr(hdr))))|8)
		}
	}
	goto cleardatabasepage_out
cleardatabasepage_out:
	;
	_releasePage(tls, pPage)
	return rc
}

func _getOverflowPage(tls *libc.TLS, pBt uintptr, ovfl TPgno, ppPage unsafe.Pointer, pPgnoNext unsafe.Pointer) (r int32) {
	var eType Tu8
	var iGuess, next, pgno TPgno
	var pPage uintptr
	var rc, v1 int32
	next = uint32(0)
	pPage = uintptr(0)
	rc = SQLITE_OK
	if (*TBtShared)(unsafe.Pointer(pBt)).FautoVacuum != 0 {
		iGuess = ovfl + 1
		for _ptrmapPageno(tls, pBt, iGuess) == iGuess || iGuess == uint32(_sqlite3PendingByte)/(*TBtShared)(unsafe.Pointer(pBt)).FpageSize+uint32(1) {
			iGuess = iGuess + 1
		}
		if iGuess <= _btreePagecount(tls, pBt) {
			rc = _ptrmapGet(tls, pBt, iGuess, unsafe.Pointer(&eType), unsafe.Pointer(&pgno))
			if rc == SQLITE_OK && int32(eType) == 4 && pgno == ovfl {
				next = iGuess
				rc = int32(SQLITE_DONE)
			}
		}
	}
	if rc == SQLITE_OK {
		if ppPage == nil {
			v1 = int32(PAGER_GET_READONLY)
		} else {
			v1 = 0
		}
		rc = _btreeGetPage(tls, pBt, ovfl, unsafe.Pointer(&pPage), v1)
		if rc == SQLITE_OK {
			next = _sqlite3Get4byte(tls, unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FaData))
		}
	}
	*(*TPgno)(pPgnoNext) = next
	if ppPage != nil {
		*(*uintptr)(ppPage) = pPage
	} else {
		_releasePage(tls, pPage)
	}
	if rc == 101 {
		v1 = SQLITE_OK
	} else {
		v1 = rc
	}
	return v1
}

func _incrVacuumStep(tls *libc.TLS, pBt uintptr, nFin TPgno, iLastPg TPgno, bCommit int32) (r int32) {
	var dbSize, iFreePg, iFreePg1, iNear, iPtrPage, nFreeList TPgno
	var eMode, eType Tu8
	var pFreePg, pFreePg1, pLastPg uintptr
	var rc int32
	if !(_ptrmapPageno(tls, pBt, iLastPg) == iLastPg) && iLastPg != uint32(_sqlite3PendingByte)/(*TBtShared)(unsafe.Pointer(pBt)).FpageSize+uint32(1) {
		nFreeList = _sqlite3Get4byte(tls, unsafe.Pointer((*TMemPage)(unsafe.Pointer((*TBtShared)(unsafe.Pointer(pBt)).FpPage1)).FaData+36))
		if nFreeList == 0 {
			return int32(SQLITE_DONE)
		}
		rc = _ptrmapGet(tls, pBt, iLastPg, unsafe.Pointer(&eType), unsafe.Pointer(&iPtrPage))
		if rc != SQLITE_OK {
			return rc
		}
		if int32(eType) == 1 {
			return _sqlite3CorruptError(tls, int32(77235))
		}
		if int32(eType) == 2 {
			if bCommit == 0 {
				rc = _allocateBtreePage(tls, pBt, unsafe.Pointer(&pFreePg), unsafe.Pointer(&iFreePg), iLastPg, uint8(BTALLOC_EXACT))
				if rc != SQLITE_OK {
					return rc
				}
				_releasePage(tls, pFreePg)
			}
		} else {
			eMode = uint8(BTALLOC_ANY)
			iNear = uint32(0)
			rc = _btreeGetPage(tls, pBt, iLastPg, unsafe.Pointer(&pLastPg), 0)
			if rc != SQLITE_OK {
				return rc
			}
			if bCommit == 0 {
				eMode = uint8(BTALLOC_LE)
				iNear = nFin
			}
			for cond := true; cond; cond = bCommit != 0 && iFreePg1 > nFin {
				dbSize = _btreePagecount(tls, pBt)
				rc = _allocateBtreePage(tls, pBt, unsafe.Pointer(&pFreePg1), unsafe.Pointer(&iFreePg1), iNear, eMode)
				if rc != SQLITE_OK {
					_releasePage(tls, pLastPg)
					return rc
				}
				_releasePage(tls, pFreePg1)
				if iFreePg1 > dbSize {
					_releasePage(tls, pLastPg)
					return _sqlite3CorruptError(tls, int32(77287))
				}
			}
			rc = _relocatePage(tls, pBt, pLastPg, eType, iPtrPage, iFreePg1, bCommit)
			_releasePage(tls, pLastPg)
			if rc != SQLITE_OK {
				return rc
			}
		}
	}
	if bCommit == 0 {
		for cond := true; cond; cond = iLastPg == uint32(_sqlite3PendingByte)/(*TBtShared)(unsafe.Pointer(pBt)).FpageSize+uint32(1) || _ptrmapPageno(tls, pBt, iLastPg) == iLastPg {
			iLastPg = iLastPg - 1
		}
		(*TBtShared)(unsafe.Pointer(pBt)).FbDoTruncate = uint8(1)
		(*TBtShared)(unsafe.Pointer(pBt)).FnPage = iLastPg
	}
	return SQLITE_OK
}

func _ptrmapGet(tls *libc.TLS, pBt uintptr, key TPgno, pEType unsafe.Pointer, pPgno unsafe.Pointer) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var iPtrmap, offset, rc int32
	var pPtrmap uintptr
	var _ uintptr
	iPtrmap = int32(_ptrmapPageno(tls, pBt, key))
	rc = _sqlite3PagerGet(tls, (*TBtShared)(unsafe.Pointer(pBt)).FpPager, uint32(iPtrmap), bp, 0)
	if rc != 0 {
		return rc
	}
	pPtrmap = _sqlite3PagerGetData(tls, *(*uintptr)(unsafe.Pointer(bp)))
	offset = int32(uint32(5) * (key - uint32(iPtrmap) - uint32(1)))
	if offset < 0 {
		_sqlite3PagerUnref(tls, *(*uintptr)(unsafe.Pointer(bp)))
		return _sqlite3CorruptError(tls, int32(74311))
	}
	*(*Tu8)(pEType) = *(*Tu8)(unsafe.Pointer(pPtrmap + uintptr(offset)))
	if pPgno != nil {
		*(*TPgno)(pPgno) = _sqlite3Get4byte(tls, unsafe.Pointer(pPtrmap+uintptr(offset+1)))
	}
	_sqlite3PagerUnref(tls, *(*uintptr)(unsafe.Pointer(bp)))
	if int32(*(*Tu8)(pEType)) < 1 || int32(*(*Tu8)(pEType)) > 5 {
		return _sqlite3CorruptError(tls, int32(74319))
	}
	return SQLITE_OK
}

func _setChildPtrmaps(tls *libc.TLS, pPage uintptr) (r int32) {
	var childPgno, childPgno1, pgno TPgno
	var i, nCell, rc, v1 int32
	var pBt, pCell uintptr
	pBt = (*TMemPage)(unsafe.Pointer(pPage)).FpBt
	pgno = (*TMemPage)(unsafe.Pointer(pPage)).Fpgno
	if (*TMemPage)(unsafe.Pointer(pPage)).FisInit != 0 {
		v1 = SQLITE_OK
	} else {
		v1 = _btreeInitPage(tls, pPage)
	}
	rc = v1
	if rc != SQLITE_OK {
		return rc
	}
	nCell = int32((*TMemPage)(unsafe.Pointer(pPage)).FnCell)
	i = 0
	for {
		if !(i < nCell) {
			break
		}
		pCell = (*TMemPage)(unsafe.Pointer(pPage)).FaData + uintptr(int32((*TMemPage)(unsafe.Pointer(pPage)).FmaskPage)&(int32(*(*Tu8)(unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FaCellIdx + uintptr(int32(2)*i))))<<int32(8)|int32(*(*Tu8)(unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FaCellIdx + uintptr(int32(2)*i) + 1)))))
		_ptrmapPutOvflPtr(tls, pPage, pPage, pCell, unsafe.Pointer(&rc))
		if !((*TMemPage)(unsafe.Pointer(pPage)).Fleaf != 0) {
			childPgno = _sqlite3Get4byte(tls, unsafe.Pointer(pCell))
			_ptrmapPut(tls, pBt, childPgno, uint8(PTRMAP_BTREE), pgno, unsafe.Pointer(&rc))
		}
		goto _2
	_2:
		;
		i = i + 1
	}
	if !((*TMemPage)(unsafe.Pointer(pPage)).Fleaf != 0) {
		childPgno1 = _sqlite3Get4byte(tls, unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FaData+uintptr(int32((*TMemPage)(unsafe.Pointer(pPage)).FhdrOffset)+8)))
		_ptrmapPut(tls, pBt, childPgno1, uint8(PTRMAP_BTREE), pgno, unsafe.Pointer(&rc))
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

func _sqlite3BtreeTableMoveto(tls *libc.TLS, pCur uintptr, intKey Ti64, biasRight int32, pRes unsafe.Pointer) (r int32) {
	var c, idx, lwr, rc, upr int32
	var chldPg TPgno
	var nCellKey Ti64
	var pCell, pPage, v3 uintptr
	if int32((*TBtCursor)(unsafe.Pointer(pCur)).FeState) == CURSOR_VALID && int32((*TBtCursor)(unsafe.Pointer(pCur)).FcurFlags)&2 != 0 {
		if (*TBtCursor)(unsafe.Pointer(pCur)).Finfo.FnKey == intKey {
			*(*int32)(pRes) = 0
			return SQLITE_OK
		}
		if (*TBtCursor)(unsafe.Pointer(pCur)).Finfo.FnKey < intKey {
			if int32((*TBtCursor)(unsafe.Pointer(pCur)).FcurFlags)&8 != 0 {
				*(*int32)(pRes) = -int32(1)
				return SQLITE_OK
			}
			if (*TBtCursor)(unsafe.Pointer(pCur)).Finfo.FnKey+1 == intKey {
				*(*int32)(pRes) = 0
				rc = _sqlite3BtreeNext(tls, pCur, 0)
				if rc == SQLITE_OK {
					_getCellInfo(tls, pCur)
					if (*TBtCursor)(unsafe.Pointer(pCur)).Finfo.FnKey == intKey {
						return SQLITE_OK
					}
				} else {
					if rc != 101 {
						return rc
					}
				}
			}
		}
	}
	rc = _moveToRoot(tls, pCur)
	if rc != 0 {
		if rc == 16 {
			*(*int32)(pRes) = -int32(1)
			return SQLITE_OK
		}
		return rc
	}
	for {
		pPage = (*TBtCursor)(unsafe.Pointer(pCur)).FpPage
		lwr = 0
		upr = int32((*TMemPage)(unsafe.Pointer(pPage)).FnCell) - 1
		idx = upr >> (int32(1) - biasRight)
		for {
			pCell = (*TMemPage)(unsafe.Pointer(pPage)).FaDataOfst + uintptr(int32((*TMemPage)(unsafe.Pointer(pPage)).FmaskPage)&(int32(*(*Tu8)(unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FaCellIdx + uintptr(int32(2)*idx))))<<int32(8)|int32(*(*Tu8)(unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FaCellIdx + uintptr(int32(2)*idx) + 1)))))
			if (*TMemPage)(unsafe.Pointer(pPage)).FintKeyLeaf != 0 {
				for {
					v3 = pCell
					pCell = pCell + 1
					if !(int32(0x80) <= int32(*(*Tu8)(unsafe.Pointer(v3)))) {
						break
					}
					if pCell >= (*TMemPage)(unsafe.Pointer(pPage)).FaDataEnd {
						return _sqlite3CorruptError(tls, int32(79073))
					}
				}
			}
			nCellKey = _sqlite3VarintValue(tls, pCell)
			if nCellKey < intKey {
				lwr = idx + 1
				if lwr > upr {
					c = -int32(1)
					break
				}
			} else {
				if nCellKey > intKey {
					upr = idx - 1
					if lwr > upr {
						c = int32(1)
						break
					}
				} else {
					(*TBtCursor)(unsafe.Pointer(pCur)).Fix = uint16(idx)
					if !((*TMemPage)(unsafe.Pointer(pPage)).Fleaf != 0) {
						lwr = idx
						goto moveto_table_next_layer
					} else {
						v3 = pCur + 1
						*(*Tu8)(unsafe.Pointer(v3)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v3))) | int32(2))
						(*TBtCursor)(unsafe.Pointer(pCur)).Finfo.FnKey = nCellKey
						(*TBtCursor)(unsafe.Pointer(pCur)).Finfo.FnSize = uint16(0)
						*(*int32)(pRes) = 0
						return SQLITE_OK
					}
				}
			}
			idx = (lwr + upr) >> 1
			goto _2
		_2:
		}
		if (*TMemPage)(unsafe.Pointer(pPage)).Fleaf != 0 {
			(*TBtCursor)(unsafe.Pointer(pCur)).Fix = uint16(idx)
			*(*int32)(pRes) = c
			rc = SQLITE_OK
			goto moveto_table_finish
		}
		goto moveto_table_next_layer
	moveto_table_next_layer:
		;
		if lwr >= int32((*TMemPage)(unsafe.Pointer(pPage)).FnCell) {
			chldPg = _sqlite3Get4byte(tls, unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FaData+uintptr(int32((*TMemPage)(unsafe.Pointer(pPage)).FhdrOffset)+8)))
		} else {
			chldPg = _sqlite3Get4byte(tls, unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FaData+uintptr(int32((*TMemPage)(unsafe.Pointer(pPage)).FmaskPage)&(int32(*(*Tu8)(unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FaCellIdx + uintptr(int32(2)*lwr))))<<int32(8)|int32(*(*Tu8)(unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FaCellIdx + uintptr(int32(2)*lwr) + 1)))))))
		}
		(*TBtCursor)(unsafe.Pointer(pCur)).Fix = uint16(lwr)
		rc = _moveToChild(tls, pCur, chldPg)
		if rc != 0 {
			break
		}
		goto _1
	_1:
	}
	goto moveto_table_finish
moveto_table_finish:
	;
	(*TBtCursor)(unsafe.Pointer(pCur)).Finfo.FnSize = uint16(0)
	return rc
}

func _sqlite3Get4byte(tls *libc.TLS, p unsafe.Pointer) (r Tu32) {
	return uint32(*(*Tu8)(p))<<24 | uint32(int32(*(*Tu8)(unsafe.Add(p, 1)))<<int32(16)) | uint32(int32(*(*Tu8)(unsafe.Add(p, 2)))<<int32(8)) | uint32(*(*Tu8)(unsafe.Add(p, 3)))
}

func _allocateSpace(tls *libc.TLS, pPage uintptr, nByte int32, pIdx unsafe.Pointer) (r int32) {
	var data, pSpace, pTmp uintptr
	var g2, gap, hdr, rc, top, v1 int32
	hdr = int32((*TMemPage)(unsafe.Pointer(pPage)).FhdrOffset)
	data = (*TMemPage)(unsafe.Pointer(pPage)).FaData
	rc = SQLITE_OK
	gap = int32((*TMemPage)(unsafe.Pointer(pPage)).FcellOffset) + int32(2)*int32((*TMemPage)(unsafe.Pointer(pPage)).FnCell)
	pTmp = data + uintptr(hdr+5)
	top = int32(*(*Tu8)(unsafe.Pointer(pTmp)))<<8 | int32(*(*Tu8)(unsafe.Pointer(pTmp + 1)))
	if gap > top {
		if top == 0 && (*TBtShared)(unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FpBt)).FusableSize == 65536 {
			top = int32(65536)
		} else {
			return _sqlite3CorruptError(tls, int32(75022))
		}
	} else {
		if top > int32((*TBtShared)(unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FpBt)).FusableSize) {
			return _sqlite3CorruptError(tls, int32(75025))
		}
	}
	if (*(*Tu8)(unsafe.Pointer(data + uintptr(hdr+2))) != 0 || *(*Tu8)(unsafe.Pointer(data + uintptr(hdr+1))) != 0) && gap+2 <= top {
		pSpace = _pageFindSlot(tls, pPage, nByte, unsafe.Pointer(&rc))
		if pSpace != 0 {
			v1 = int32(int64(pSpace) - int64(data))
			g2 = v1
			*(*int32)(pIdx) = v1
			if g2 <= gap {
				return _sqlite3CorruptError(tls, int32(75042))
			} else {
				return SQLITE_OK
			}
		} else {
			if rc != 0 {
				return rc
			}
		}
	}
	if gap+2+nByte > top {
		if int32(4) < (*TMemPage)(unsafe.Pointer(pPage)).FnFree-(int32(2)+nByte) {
			v1 = int32(4)
		} else {
			v1 = (*TMemPage)(unsafe.Pointer(pPage)).FnFree - (int32(2) + nByte)
		}
		rc = _defragmentPage(tls, pPage, v1)
		if rc != 0 {
			return rc
		}
		top = (int32(*(*Tu8)(unsafe.Pointer(data + uintptr(hdr+5))))<<int32(8)|int32(*(*Tu8)(unsafe.Pointer(data + uintptr(hdr+5) + 1)))-1)&65535 + 1
	}
	top = top - nByte
	*(*Tu8)(unsafe.Pointer(data + uintptr(hdr+5))) = uint8(top >> int32(8))
	*(*Tu8)(unsafe.Pointer(data + uintptr(hdr+5) + 1)) = uint8(top)
	*(*int32)(pIdx) = top
	return SQLITE_OK
}

func _btreeOverwriteCell(tls *libc.TLS, pCur uintptr, pX unsafe.Pointer) (r int32) {
	var nTotal int32
	var pPage uintptr
	nTotal = *(*int32)(unsafe.Add(pX, 36)) + *(*int32)(unsafe.Add(pX, 40))
	pPage = (*TBtCursor)(unsafe.Pointer(pCur)).FpPage
	if (*TBtCursor)(unsafe.Pointer(pCur)).Finfo.FpPayload+uintptr((*TBtCursor)(unsafe.Pointer(pCur)).Finfo.FnLocal) > (*TMemPage)(unsafe.Pointer(pPage)).FaDataEnd || (*TBtCursor)(unsafe.Pointer(pCur)).Finfo.FpPayload < (*TMemPage)(unsafe.Pointer(pPage)).FaData+uintptr((*TMemPage)(unsafe.Pointer(pPage)).FcellOffset) {
		return _sqlite3CorruptError(tls, int32(82544))
	}
	if int32((*TBtCursor)(unsafe.Pointer(pCur)).Finfo.FnLocal) == nTotal {
		return _btreeOverwriteContent(tls, pPage, (*TBtCursor)(unsafe.Pointer(pCur)).Finfo.FpPayload, pX, 0, int32((*TBtCursor)(unsafe.Pointer(pCur)).Finfo.FnLocal))
	} else {
		return _btreeOverwriteOverflowCell(tls, pCur, pX)
	}
	return r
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

func _pageFreeArray(tls *libc.TLS, pPg uintptr, iFirst int32, nCell int32, pCArray unsafe.Pointer) (r int32) {
	var aAfter, aOfst [10]int32
	var aData, pCell, pEnd, pStart uintptr
	var i, iAfter, iEnd, iOfst, j, nFree, nRet, sz int32
	aData = (*TMemPage)(unsafe.Pointer(pPg)).FaData
	pEnd = aData + uintptr((*TBtShared)(unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPg)).FpBt)).FusableSize)
	pStart = aData + uintptr(int32((*TMemPage)(unsafe.Pointer(pPg)).FhdrOffset)+8+int32((*TMemPage)(unsafe.Pointer(pPg)).FchildPtrSize))
	nRet = 0
	iEnd = iFirst + nCell
	nFree = 0
	i = iFirst
	for {
		if !(i < iEnd) {
			break
		}
		pCell = *(*uintptr)(unsafe.Pointer(*(*uintptr)(unsafe.Add(pCArray, 16)) + uintptr(i)*8))
		if uint64(pCell) >= uint64(pStart) && uint64(pCell) < uint64(pEnd) {
			sz = int32(*(*Tu16)(unsafe.Pointer(*(*uintptr)(unsafe.Add(pCArray, 24)) + uintptr(i)*2)))
			iOfst = int32(uint16(int64(pCell) - int64(aData)))
			iAfter = iOfst + sz
			j = 0
			for {
				if !(j < nFree) {
					break
				}
				if aOfst[j] == iAfter {
					aOfst[j] = iOfst
					break
				} else {
					if aAfter[j] == iOfst {
						aAfter[j] = iAfter
						break
					}
				}
				goto _2
			_2:
				;
				j = j + 1
			}
			if j >= nFree {
				if nFree >= int32(uint64(40)/uint64(4)) {
					j = 0
					for {
						if !(j < nFree) {
							break
						}
						_freeSpace(tls, pPg, aOfst[j], aAfter[j]-aOfst[j])
						goto _3
					_3:
						;
						j = j + 1
					}
					nFree = 0
				}
				aOfst[nFree] = iOfst
				aAfter[nFree] = iAfter
				if aData+uintptr(iAfter) > pEnd {
					return 0
				}
				nFree = nFree + 1
			}
			nRet = nRet + 1
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	j = 0
	for {
		if !(j < nFree) {
			break
		}
		_freeSpace(tls, pPg, aOfst[j], aAfter[j]-aOfst[j])
		goto _4
	_4:
		;
		j = j + 1
	}
	return nRet
}

func _populateCellCache(tls *libc.TLS, p unsafe.Pointer, idx int32, N int32) {
	var pRef, szCell uintptr
	pRef = *(*uintptr)(unsafe.Add(p, 8))
	szCell = *(*uintptr)(unsafe.Add(p, 24))
	for N > 0 {
		if int32(*(*Tu16)(unsafe.Pointer(szCell + uintptr(idx)*2))) == 0 {
			*(*Tu16)(unsafe.Pointer(szCell + uintptr(idx)*2)) = (*(*func(*libc.TLS, uintptr, uintptr) Tu16)(unsafe.Pointer(&struct{ uintptr }{(*TMemPage)(unsafe.Pointer(pRef)).FxCellSize})))(tls, pRef, *(*uintptr)(unsafe.Pointer(*(*uintptr)(unsafe.Add(p, 16)) + uintptr(idx)*8)))
		} else {
		}
		idx = idx + 1
		N = N - 1
	}
}

func _schemaIsValid(tls *libc.TLS, pParse unsafe.Pointer) {
	var cookie, iDb, openedTransaction, rc int32
	var db, pBt uintptr
	db = *(*uintptr)(pParse)
	iDb = 0
	for {
		if !(iDb < (*Tsqlite3)(unsafe.Pointer(db)).FnDb) {
			break
		}
		openedTransaction = 0
		pBt = (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb)*32))).FpBt
		if pBt == 0 {
			goto _1
		}
		if _sqlite3BtreeTxnState(tls, pBt) == SQLITE_TXN_NONE {
			rc = _sqlite3BtreeBeginTrans(tls, pBt, 0, nil)
			if rc == 7 || rc == int32(3082) {
				_sqlite3OomFault(tls, db)
				*(*int32)(unsafe.Add(pParse, 24)) = int32(SQLITE_NOMEM)
			}
			if rc != SQLITE_OK {
				return
			}
			openedTransaction = int32(1)
		}
		_sqlite3BtreeGetMeta(tls, pBt, int32(BTREE_SCHEMA_VERSION), unsafe.Pointer(&cookie))
		if cookie != (*TSchema)(unsafe.Pointer((*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb)*32))).FpSchema)).Fschema_cookie {
			if int32((*TSchema)(unsafe.Pointer((*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb)*32))).FpSchema)).FschemaFlags)&1 == 1 {
				*(*int32)(unsafe.Add(pParse, 24)) = int32(SQLITE_SCHEMA)
			}
			_sqlite3ResetOneSchema(tls, db, iDb)
		}
		if openedTransaction != 0 {
			_sqlite3BtreeCommit(tls, pBt)
		}
		goto _1
	_1:
		;
		iDb = iDb + 1
	}
}

func _sqlite3DbMallocSize(tls *libc.TLS, db unsafe.Pointer, p uintptr) (r int32) {
	if db != nil {
		if uint64(p) < uint64(*(*uintptr)(unsafe.Add(db, 536))) {
			if uint64(p) >= uint64(*(*uintptr)(unsafe.Add(db, 512))) {
				return int32(LOOKASIDE_SMALL)
			}
			if uint64(p) >= uint64(*(*uintptr)(unsafe.Add(db, 520))) {
				return int32(*(*Tu16)(unsafe.Add(db, 454)))
			}
		}
	}
	return (*(*func(*libc.TLS, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{_sqlite3Config.Fm.FxSize})))(tls, p)
}

func _sqlite3GetVarint(tls *libc.TLS, p uintptr, v unsafe.Pointer) (r Tu8) {
	var iKey Tu64
	var pStart, v2 uintptr
	var x, v1 Tu8
	iKey = uint64(*(*uint8)(unsafe.Pointer(p)))
	pStart = p
	if iKey >= 128 {
		p = p + 1
		v2 = p
		v1 = *(*uint8)(unsafe.Pointer(v2))
		x = v1
		iKey = iKey<<int32(7) ^ uint64(v1)
		if int32(x) >= 128 {
			p = p + 1
			v2 = p
			v1 = *(*uint8)(unsafe.Pointer(v2))
			x = v1
			iKey = iKey<<int32(7) ^ uint64(v1)
			if int32(x) >= 128 {
				p = p + 1
				v2 = p
				v1 = *(*uint8)(unsafe.Pointer(v2))
				x = v1
				iKey = iKey<<int32(7) ^ 270548992 ^ uint64(v1)
				if int32(x) >= 128 {
					p = p + 1
					v2 = p
					v1 = *(*uint8)(unsafe.Pointer(v2))
					x = v1
					iKey = iKey<<int32(7) ^ 16384 ^ uint64(v1)
					if int32(x) >= 128 {
						p = p + 1
						v2 = p
						v1 = *(*uint8)(unsafe.Pointer(v2))
						x = v1
						iKey = iKey<<int32(7) ^ 16384 ^ uint64(v1)
						if int32(x) >= 128 {
							p = p + 1
							v2 = p
							v1 = *(*uint8)(unsafe.Pointer(v2))
							x = v1
							iKey = iKey<<int32(7) ^ 16384 ^ uint64(v1)
							if int32(x) >= 128 {
								p = p + 1
								v2 = p
								v1 = *(*uint8)(unsafe.Pointer(v2))
								x = v1
								iKey = iKey<<int32(7) ^ 16384 ^ uint64(v1)
								if int32(x) >= 128 {
									p = p + 1
									v2 = p
									iKey = iKey<<int32(8) ^ 32768 ^ uint64(*(*uint8)(unsafe.Pointer(v2)))
								}
							}
						}
					}
				}
			} else {
				iKey = iKey ^ 2113536
			}
		} else {
			iKey = iKey ^ 16384
		}
	}
	*(*Tu64)(v) = iKey
	return uint8(int32(uint8(int64(p)-int64(pStart))) + 1)
}

func _sqlite3JournalModename(tls *libc.TLS, eMode int32) (r uintptr) {
	if eMode == int32(uint64(48)/uint64(8)) {
		return uintptr(0)
	}
	return _azModeName[eMode]
}

func _sqlite3MemRealValueRC(tls *libc.TLS, pMem unsafe.Pointer, pValue unsafe.Pointer) (r int32) {
	if *(*uintptr)(unsafe.Add(pMem, 8)) == 0 {
		*(*float64)(pValue) = float64(0)
		return 0
	} else {
		if int32(*(*Tu8)(unsafe.Add(pMem, 22))) == 1 && (int32(*(*Tu16)(unsafe.Add(pMem, 20)))&512 != 0 || _sqlite3VdbeMemZeroTerminateIfAble(tls, pMem) != 0) {
			return _sqlite3AtoF(tls, *(*uintptr)(unsafe.Add(pMem, 8)), pValue)
		} else {
			if *(*int32)(unsafe.Add(pMem, 16)) == 0 {
				*(*float64)(pValue) = float64(0)
				return 0
			} else {
				return _sqlite3MemRealValueRCSlowPath(tls, pMem, pValue)
			}
		}
	}
	return r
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

func _sqlite3Strlen30(tls *libc.TLS, z uintptr) (r int32) {
	if z == 0 {
		return 0
	}
	return int32(0x3fffffff) & int32(libc.Xstrlen(tls, z))
}

func _sqlite3VdbeFindIndexKey(tls *libc.TLS, pCur uintptr, pIdx uintptr, p uintptr, pRes unsafe.Pointer, bIntegrity int32) (r int32) {
	var iCol, ii, nStep, rc, res, v2 int32
	var mask TBitmask
	nStep = 0
	res = int32(1)
	rc = SQLITE_OK
	ii = 0
	mask = uint64(0)
	ii = 0
	for {
		if int32((*TIndex)(unsafe.Pointer(pIdx)).FnColumn) < int32(64) {
			v2 = int32((*TIndex)(unsafe.Pointer(pIdx)).FnColumn)
		} else {
			v2 = int32(64)
		}
		if !(ii < v2) {
			break
		}
		iCol = int32(*(*Ti16)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FaiColumn + uintptr(ii)*2)))
		if iCol == -int32(2) || iCol >= 0 && int32((*(*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FpTable)).FaCol + uintptr(iCol)*16))).FcolFlags)&32 != 0 {
			mask = mask | uint64(1)<<ii
		}
		goto _1
	_1:
		;
		ii = ii + 1
	}
	if mask != 0 {
		ii = 0
		for {
			if !(_sqlite3BtreeEof(tls, pCur) == 0 && ii < 10) {
				break
			}
			rc = _sqlite3BtreePrevious(tls, pCur, 0)
			goto _3
		_3:
			;
			ii = ii + 1
		}
		if rc == 101 {
			rc = _sqlite3BtreeFirst(tls, pCur, unsafe.Pointer(&res))
			nStep = -int32(1)
		} else {
			nStep = int32(20)
		}
		for _sqlite3BtreeCursorIsValidNN(tls, pCur) != 0 {
			ii = 0
			for {
				if !(rc == SQLITE_OK && (ii < nStep || nStep < 0)) {
					break
				}
				rc = _vdbeIsMatchingIndexKey(tls, pCur, bIntegrity, mask, p, unsafe.Pointer(&res))
				if res == 0 || rc != SQLITE_OK {
					break
				}
				rc = _sqlite3BtreeNext(tls, pCur, 0)
				goto _4
			_4:
				;
				ii = ii + 1
			}
			if rc == 101 {
				rc = SQLITE_OK
			}
			if nStep < 0 || rc != SQLITE_OK || res == 0 || bIntegrity != 0 {
				break
			}
			nStep = -int32(1)
			rc = _sqlite3BtreeFirst(tls, pCur, unsafe.Pointer(&res))
		}
	}
	*(*int32)(pRes) = res
	return rc
}

func _sqlite3VdbeIdxKeyCompare(tls *libc.TLS, db uintptr, pC uintptr, pUnpacked unsafe.Pointer, res unsafe.Pointer) (r int32) {
	bp := tls.Alloc(64)
	defer tls.Free(64)
	var nCellKey Ti64
	var pCur uintptr
	var rc int32
	var _ TMem
	nCellKey = 0
	pCur = *(*uintptr)(unsafe.Pointer(pC + 48))
	nCellKey = int64(_sqlite3BtreePayloadSize(tls, pCur))
	if nCellKey <= 0 || nCellKey > 2147483647 {
		*(*int32)(res) = 0
		return _sqlite3CorruptError(tls, int32(93131))
	}
	_sqlite3VdbeMemInit(tls, unsafe.Pointer(bp), db, uint16(0))
	rc = _sqlite3VdbeMemFromBtreeZeroOffset(tls, pCur, uint32(nCellKey), bp)
	if rc != 0 {
		return rc
	}
	*(*int32)(res) = _sqlite3VdbeRecordCompareWithSkip(tls, (*(*TMem)(unsafe.Pointer(bp))).Fn, (*(*TMem)(unsafe.Pointer(bp))).Fz, pUnpacked, 0)
	_sqlite3VdbeMemReleaseMalloc(tls, bp)
	return SQLITE_OK
}

func _sqlite3VdbeIdxRowid(tls *libc.TLS, db uintptr, pCur uintptr, rowid unsafe.Pointer) (r int32) {
	bp := tls.Alloc(112)
	defer tls.Free(112)
	var lenRowid, szHdr, typeRowid Tu32
	var nCellKey Ti64
	var rc int32
	var _ TMem
	var _ TMem
	nCellKey = 0
	nCellKey = int64(_sqlite3BtreePayloadSize(tls, pCur))
	_sqlite3VdbeMemInit(tls, unsafe.Pointer(bp), db, uint16(0))
	rc = _sqlite3VdbeMemFromBtreeZeroOffset(tls, pCur, uint32(nCellKey), bp)
	if rc != 0 {
		return rc
	}
	szHdr = uint32(*(*Tu8)(unsafe.Pointer((*(*TMem)(unsafe.Pointer(bp))).Fz)))
	if szHdr >= 128 {
		_sqlite3GetVarint32(tls, (*(*TMem)(unsafe.Pointer(bp))).Fz, unsafe.Pointer(&szHdr))
	}
	if szHdr < 3 || szHdr > uint32((*(*TMem)(unsafe.Pointer(bp))).Fn) {
		goto idx_rowid_corruption
	}
	typeRowid = uint32(*(*Tu8)(unsafe.Pointer((*(*TMem)(unsafe.Pointer(bp))).Fz + uintptr(szHdr-1))))
	if typeRowid >= 128 {
		_sqlite3GetVarint32(tls, (*(*TMem)(unsafe.Pointer(bp))).Fz+uintptr(szHdr-1), unsafe.Pointer(&typeRowid))
	}
	if typeRowid < 1 || typeRowid > 9 || typeRowid == 7 {
		goto idx_rowid_corruption
	}
	lenRowid = uint32(_sqlite3SmallTypeSizes[typeRowid])
	if uint32((*(*TMem)(unsafe.Pointer(bp))).Fn) < szHdr+lenRowid {
		goto idx_rowid_corruption
	}
	_sqlite3VdbeSerialGet(tls, (*(*TMem)(unsafe.Pointer(bp))).Fz+uintptr(uint32((*(*TMem)(unsafe.Pointer(bp))).Fn)-lenRowid), typeRowid, bp+56)
	*(*Ti64)(rowid) = *(*Ti64)(unsafe.Add(unsafe.Pointer(&(*(*TMem)(unsafe.Pointer(bp + 56))).Fu), 0))
	_sqlite3VdbeMemReleaseMalloc(tls, bp)
	return SQLITE_OK
	goto idx_rowid_corruption
idx_rowid_corruption:
	;
	_sqlite3VdbeMemReleaseMalloc(tls, bp)
	return _sqlite3CorruptError(tls, int32(93098))
}

func _sqlite3VdbeIntegerAffinity(tls *libc.TLS, pMem unsafe.Pointer) {
	var ix Ti64
	if int32(*(*Tu16)(unsafe.Add(pMem, 20)))&32 != 0 {
		*(*Tu16)(unsafe.Add(pMem, 20)) = uint16(int32(*(*Tu16)(unsafe.Add(pMem, 20)))&int32(-3520) | 4)
	} else {
		ix = _sqlite3RealToI64(tls, *(*float64)(pMem))
		if *(*float64)(pMem) == float64(ix) && ix > int64(-9223372036854775808) && ix < int64(9223372036854775807) {
			*(*Ti64)(pMem) = ix
			*(*Tu16)(unsafe.Add(pMem, 20)) = uint16(int32(*(*Tu16)(unsafe.Add(pMem, 20)))&int32(-3520) | 4)
		}
	}
}

func _sqlite3VdbeRecordCompareWithSkip(tls *libc.TLS, nKey1 int32, pKey1 uintptr, pPKey2 unsafe.Pointer, bSkip int32) (r int32) {
	bp := tls.Alloc(64)
	defer tls.Free(64)
	var aKey1, pKeyInfo, pRhs, v4 uintptr
	var d1, idx1, s1, serial_type, szHdr1, v1 Tu32
	var i, nCmp, nCmp1, nStr, rc, sortFlags, v2 int32
	var lhs, rhs Ti64
	var v5 bool
	var _ TMem
	rc = 0
	pRhs = *(*uintptr)(unsafe.Add(pPKey2, 8))
	aKey1 = pKey1
	if bSkip != 0 {
		s1 = uint32(*(*uint8)(unsafe.Pointer(aKey1 + 1)))
		if s1 < 128 {
			idx1 = uint32(2)
		} else {
			idx1 = uint32(int32(1) + int32(_sqlite3GetVarint32(tls, aKey1+1, unsafe.Pointer(&s1))))
		}
		szHdr1 = uint32(*(*uint8)(unsafe.Pointer(aKey1)))
		d1 = szHdr1 + _sqlite3VdbeSerialTypeLen(tls, s1)
		i = int32(1)
		pRhs += 56
	} else {
		v1 = uint32(*(*uint8)(unsafe.Pointer(aKey1)))
		szHdr1 = v1
		if v1 < 128 {
			idx1 = uint32(1)
		} else {
			idx1 = uint32(_sqlite3GetVarint32(tls, aKey1, unsafe.Pointer(&szHdr1)))
		}
		d1 = szHdr1
		i = 0
	}
	if d1 > uint32(nKey1) {
		*(*Tu8)(unsafe.Add(pPKey2, 31)) = uint8(_sqlite3CorruptError(tls, int32(92637)))
		return 0
	}
	for int32(1) != 0 {
		if int32((*TMem)(unsafe.Pointer(pRhs)).Fflags)&int32(36) != 0 {
			serial_type = uint32(*(*uint8)(unsafe.Pointer(aKey1 + uintptr(idx1))))
			if serial_type >= 10 {
				if serial_type == 10 {
					v2 = -int32(1)
				} else {
					v2 = int32(1)
				}
				rc = v2
			} else {
				if serial_type == 0 {
					rc = -int32(1)
				} else {
					if serial_type == 7 {
						_sqlite3VdbeSerialGet7(tls, aKey1+uintptr(d1), bp)
						rc = -_sqlite3IntFloatCompare(tls, *(*Ti64)(unsafe.Pointer(pRhs)), *(*float64)(unsafe.Add(unsafe.Pointer(&(*(*TMem)(unsafe.Pointer(bp))).Fu), 0)))
					} else {
						lhs = _vdbeRecordDecodeInt(tls, serial_type, aKey1+uintptr(d1))
						rhs = *(*Ti64)(unsafe.Pointer(pRhs))
						if lhs < rhs {
							rc = -int32(1)
						} else {
							if lhs > rhs {
								rc = int32(1)
							}
						}
					}
				}
			}
		} else {
			if int32((*TMem)(unsafe.Pointer(pRhs)).Fflags)&8 != 0 {
				serial_type = uint32(*(*uint8)(unsafe.Pointer(aKey1 + uintptr(idx1))))
				if serial_type >= 10 {
					if serial_type == 10 {
						v2 = -int32(1)
					} else {
						v2 = int32(1)
					}
					rc = v2
				} else {
					if serial_type == 0 {
						rc = -int32(1)
					} else {
						if serial_type == 7 {
							if _sqlite3VdbeSerialGet7(tls, aKey1+uintptr(d1), bp) != 0 {
								rc = -int32(1)
							} else {
								if *(*float64)(unsafe.Add(unsafe.Pointer(&(*(*TMem)(unsafe.Pointer(bp))).Fu), 0)) < *(*float64)(unsafe.Pointer(pRhs)) {
									rc = -int32(1)
								} else {
									if *(*float64)(unsafe.Add(unsafe.Pointer(&(*(*TMem)(unsafe.Pointer(bp))).Fu), 0)) > *(*float64)(unsafe.Pointer(pRhs)) {
										rc = int32(1)
									} else {
									}
								}
							}
						} else {
							_sqlite3VdbeSerialGet(tls, aKey1+uintptr(d1), serial_type, bp)
							rc = _sqlite3IntFloatCompare(tls, *(*Ti64)(unsafe.Add(unsafe.Pointer(&(*(*TMem)(unsafe.Pointer(bp))).Fu), 0)), *(*float64)(unsafe.Pointer(pRhs)))
						}
					}
				}
			} else {
				if int32((*TMem)(unsafe.Pointer(pRhs)).Fflags)&2 != 0 {
					serial_type = uint32(*(*uint8)(unsafe.Pointer(aKey1 + uintptr(idx1))))
					if serial_type >= 128 {
						_sqlite3GetVarint32(tls, aKey1+uintptr(idx1), unsafe.Pointer(&serial_type))
					}
					if serial_type < 12 {
						rc = -int32(1)
					} else {
						if !(serial_type&uint32(1) != 0) {
							rc = int32(1)
						} else {
							(*(*TMem)(unsafe.Pointer(bp))).Fn = int32((serial_type - 12) / 2)
							if v5 = d1+uint32((*(*TMem)(unsafe.Pointer(bp))).Fn) > uint32(nKey1); !v5 {
								v4 = *(*uintptr)(pPKey2)
								pKeyInfo = v4
							}
							if v5 || int32((*TKeyInfo)(unsafe.Pointer(v4)).FnAllField) <= i {
								*(*Tu8)(unsafe.Add(pPKey2, 31)) = uint8(_sqlite3CorruptError(tls, int32(92718)))
								return 0
							} else {
								if *(*uintptr)(unsafe.Pointer(pKeyInfo + 32 + uintptr(i)*8)) != 0 {
									(*(*TMem)(unsafe.Pointer(bp))).Fenc = (*TKeyInfo)(unsafe.Pointer(pKeyInfo)).Fenc
									(*(*TMem)(unsafe.Pointer(bp))).Fdb = (*TKeyInfo)(unsafe.Pointer(pKeyInfo)).Fdb
									(*(*TMem)(unsafe.Pointer(bp))).Fflags = uint16(MEM_Str)
									(*(*TMem)(unsafe.Pointer(bp))).Fz = aKey1 + uintptr(d1)
									rc = _vdbeCompareMemString(tls, bp, pRhs, *(*uintptr)(unsafe.Pointer(pKeyInfo + 32 + uintptr(i)*8)), unsafe.Add(pPKey2, 31))
								} else {
									if (*(*TMem)(unsafe.Pointer(bp))).Fn < (*TMem)(unsafe.Pointer(pRhs)).Fn {
										v2 = (*(*TMem)(unsafe.Pointer(bp))).Fn
									} else {
										v2 = (*TMem)(unsafe.Pointer(pRhs)).Fn
									}
									nCmp = v2
									rc = libc.Xmemcmp(tls, aKey1+uintptr(d1), (*TMem)(unsafe.Pointer(pRhs)).Fz, uint64(nCmp))
									if rc == 0 {
										rc = (*(*TMem)(unsafe.Pointer(bp))).Fn - (*TMem)(unsafe.Pointer(pRhs)).Fn
									}
								}
							}
						}
					}
				} else {
					if int32((*TMem)(unsafe.Pointer(pRhs)).Fflags)&16 != 0 {
						serial_type = uint32(*(*uint8)(unsafe.Pointer(aKey1 + uintptr(idx1))))
						if serial_type >= 128 {
							_sqlite3GetVarint32(tls, aKey1+uintptr(idx1), unsafe.Pointer(&serial_type))
						}
						if serial_type < 12 || serial_type&1 != 0 {
							rc = -int32(1)
						} else {
							nStr = int32((serial_type - 12) / 2)
							if d1+uint32(nStr) > uint32(nKey1) {
								*(*Tu8)(unsafe.Add(pPKey2, 31)) = uint8(_sqlite3CorruptError(tls, int32(92748)))
								return 0
							} else {
								if int32((*TMem)(unsafe.Pointer(pRhs)).Fflags)&1024 != 0 {
									if !(_isAllZero(tls, aKey1+uintptr(d1), nStr) != 0) {
										rc = int32(1)
									} else {
										rc = nStr - *(*int32)(unsafe.Pointer(&(*TMem)(unsafe.Pointer(pRhs)).Fu))
									}
								} else {
									if nStr < (*TMem)(unsafe.Pointer(pRhs)).Fn {
										v2 = nStr
									} else {
										v2 = (*TMem)(unsafe.Pointer(pRhs)).Fn
									}
									nCmp1 = v2
									rc = libc.Xmemcmp(tls, aKey1+uintptr(d1), (*TMem)(unsafe.Pointer(pRhs)).Fz, uint64(nCmp1))
									if rc == 0 {
										rc = nStr - (*TMem)(unsafe.Pointer(pRhs)).Fn
									}
								}
							}
						}
					} else {
						serial_type = uint32(*(*uint8)(unsafe.Pointer(aKey1 + uintptr(idx1))))
						if serial_type == 0 || serial_type == 10 || serial_type == 7 && _sqlite3VdbeSerialGet7(tls, aKey1+uintptr(d1), bp) != 0 {
						} else {
							rc = int32(1)
						}
					}
				}
			}
		}
		if rc != 0 {
			sortFlags = int32(*(*Tu8)(unsafe.Pointer((*TKeyInfo)(unsafe.Pointer(*(*uintptr)(pPKey2))).FaSortFlags + uintptr(i))))
			if sortFlags != 0 {
				if sortFlags&2 == 0 || sortFlags&1 != libc.BoolInt32(serial_type == 0 || int32((*TMem)(unsafe.Pointer(pRhs)).Fflags)&1 != 0) {
					rc = -rc
				}
			}
			return rc
		}
		i = i + 1
		if i == int32(*(*Tu16)(unsafe.Add(pPKey2, 28))) {
			break
		}
		pRhs += 56
		d1 = d1 + _sqlite3VdbeSerialTypeLen(tls, serial_type)
		if d1 > uint32(nKey1) {
			break
		}
		idx1 = idx1 + uint32(_sqlite3VarintLen(tls, uint64(serial_type)))
		if idx1 >= szHdr1 {
			*(*Tu8)(unsafe.Add(pPKey2, 31)) = uint8(_sqlite3CorruptError(tls, int32(92799)))
			return 0
		}
	}
	*(*Tu8)(unsafe.Add(pPKey2, 34)) = uint8(1)
	return int32(*(*Ti8)(unsafe.Add(pPKey2, 30)))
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

func Xsqlite3_value_type(tls *libc.TLS, pVal uintptr) (r int32) {
	return int32(_aType[int32((*Tsqlite3_value)(unsafe.Pointer(pVal)).Fflags)&63])
}

func _btreeCreateTable(tls *libc.TLS, p uintptr, piTable unsafe.Pointer, createTabFlags int32) (r int32) {
	var eType Tu8
	var iPtrPage, pgnoMove, pgnoRoot TPgno
	var pBt, pPageMove, pRoot uintptr
	var ptfFlags, rc int32
	pBt = (*TBtree)(unsafe.Pointer(p)).FpBt
	if (*TBtShared)(unsafe.Pointer(pBt)).FautoVacuum != 0 {
		_invalidateAllOverflowCache(tls, pBt)
		_sqlite3BtreeGetMeta(tls, p, int32(BTREE_LARGEST_ROOT_PAGE), unsafe.Pointer(&pgnoRoot))
		if pgnoRoot > _btreePagecount(tls, pBt) {
			return _sqlite3CorruptError(tls, int32(83266))
		}
		pgnoRoot = pgnoRoot + 1
		for pgnoRoot == _ptrmapPageno(tls, pBt, pgnoRoot) || pgnoRoot == uint32(_sqlite3PendingByte)/(*TBtShared)(unsafe.Pointer(pBt)).FpageSize+uint32(1) {
			pgnoRoot = pgnoRoot + 1
		}
		rc = _allocateBtreePage(tls, pBt, unsafe.Pointer(&pPageMove), unsafe.Pointer(&pgnoMove), pgnoRoot, uint8(BTALLOC_EXACT))
		if rc != SQLITE_OK {
			return rc
		}
		if pgnoMove != pgnoRoot {
			eType = uint8(0)
			iPtrPage = uint32(0)
			rc = _saveAllCursors(tls, pBt, uint32(0), uintptr(0))
			_releasePage(tls, pPageMove)
			if rc != SQLITE_OK {
				return rc
			}
			rc = _btreeGetPage(tls, pBt, pgnoRoot, unsafe.Pointer(&pRoot), 0)
			if rc != SQLITE_OK {
				return rc
			}
			rc = _ptrmapGet(tls, pBt, pgnoRoot, unsafe.Pointer(&eType), unsafe.Pointer(&iPtrPage))
			if int32(eType) == 1 || int32(eType) == 2 {
				rc = _sqlite3CorruptError(tls, int32(83314))
			}
			if rc != SQLITE_OK {
				_releasePage(tls, pRoot)
				return rc
			}
			rc = _relocatePage(tls, pBt, pRoot, eType, iPtrPage, pgnoMove, 0)
			_releasePage(tls, pRoot)
			if rc != SQLITE_OK {
				return rc
			}
			rc = _btreeGetPage(tls, pBt, pgnoRoot, unsafe.Pointer(&pRoot), 0)
			if rc != SQLITE_OK {
				return rc
			}
			rc = _sqlite3PagerWrite(tls, (*TMemPage)(unsafe.Pointer(pRoot)).FpDbPage)
			if rc != SQLITE_OK {
				_releasePage(tls, pRoot)
				return rc
			}
		} else {
			pRoot = pPageMove
		}
		_ptrmapPut(tls, pBt, pgnoRoot, uint8(PTRMAP_ROOTPAGE), uint32(0), unsafe.Pointer(&rc))
		if rc != 0 {
			_releasePage(tls, pRoot)
			return rc
		}
		rc = _sqlite3BtreeUpdateMeta(tls, p, int32(4), pgnoRoot)
		if rc != 0 {
			_releasePage(tls, pRoot)
			return rc
		}
	} else {
		rc = _allocateBtreePage(tls, pBt, unsafe.Pointer(&pRoot), unsafe.Pointer(&pgnoRoot), uint32(1), uint8(0))
		if rc != 0 {
			return rc
		}
	}
	if createTabFlags&1 != 0 {
		ptfFlags = int32(13)
	} else {
		ptfFlags = int32(10)
	}
	_zeroPage(tls, pRoot, ptfFlags)
	_sqlite3PagerUnref(tls, (*TMemPage)(unsafe.Pointer(pRoot)).FpDbPage)
	*(*TPgno)(piTable) = pgnoRoot
	return SQLITE_OK
}

func _btreeDropTable(tls *libc.TLS, p uintptr, iTable TPgno, piMoved unsafe.Pointer) (r int32) {
	var maxRootPgno TPgno
	var pBt, pMove, pPage uintptr
	var rc int32
	pPage = uintptr(0)
	pBt = (*TBtree)(unsafe.Pointer(p)).FpBt
	if iTable > _btreePagecount(tls, pBt) {
		return _sqlite3CorruptError(tls, int32(83529))
	}
	rc = _sqlite3BtreeClearTable(tls, p, int32(iTable), nil)
	if rc != 0 {
		return rc
	}
	rc = _btreeGetPage(tls, pBt, iTable, unsafe.Pointer(&pPage), 0)
	if rc != 0 {
		_releasePage(tls, pPage)
		return rc
	}
	*(*int32)(piMoved) = 0
	if (*TBtShared)(unsafe.Pointer(pBt)).FautoVacuum != 0 {
		_sqlite3BtreeGetMeta(tls, p, int32(BTREE_LARGEST_ROOT_PAGE), unsafe.Pointer(&maxRootPgno))
		if iTable == maxRootPgno {
			_freePage(tls, pPage, unsafe.Pointer(&rc))
			_releasePage(tls, pPage)
			if rc != SQLITE_OK {
				return rc
			}
		} else {
			_releasePage(tls, pPage)
			rc = _btreeGetPage(tls, pBt, maxRootPgno, unsafe.Pointer(&pMove), 0)
			if rc != SQLITE_OK {
				return rc
			}
			rc = _relocatePage(tls, pBt, pMove, uint8(PTRMAP_ROOTPAGE), uint32(0), iTable, 0)
			_releasePage(tls, pMove)
			if rc != SQLITE_OK {
				return rc
			}
			pMove = uintptr(0)
			rc = _btreeGetPage(tls, pBt, maxRootPgno, unsafe.Pointer(&pMove), 0)
			if rc == SQLITE_OK {
				rc = _sqlite3PagerWrite(tls, (*TMemPage)(unsafe.Pointer(pMove)).FpDbPage)
			}
			_freePage(tls, pMove, unsafe.Pointer(&rc))
			_releasePage(tls, pMove)
			if rc != SQLITE_OK {
				return rc
			}
			*(*int32)(piMoved) = int32(maxRootPgno)
		}
		maxRootPgno = maxRootPgno - 1
		for maxRootPgno == uint32(_sqlite3PendingByte)/(*TBtShared)(unsafe.Pointer(pBt)).FpageSize+uint32(1) || _ptrmapPageno(tls, pBt, maxRootPgno) == maxRootPgno {
			maxRootPgno = maxRootPgno - 1
		}
		rc = _sqlite3BtreeUpdateMeta(tls, p, int32(4), maxRootPgno)
	} else {
		_freePage(tls, pPage, unsafe.Pointer(&rc))
		_releasePage(tls, pPage)
	}
	return rc
}

func _btreeMoveto(tls *libc.TLS, pCur uintptr, pKey uintptr, nKey Ti64, bias int32, pRes unsafe.Pointer) (r int32) {
	var pIdxKey, pKeyInfo uintptr
	var rc int32
	if pKey != 0 {
		pKeyInfo = (*TBtCursor)(unsafe.Pointer(pCur)).FpKeyInfo
		pIdxKey = _sqlite3VdbeAllocUnpackedRecord(tls, pKeyInfo)
		if pIdxKey == 0 {
			return int32(SQLITE_NOMEM)
		}
		_sqlite3VdbeRecordUnpack(tls, int32(nKey), pKey, pIdxKey)
		if int32((*TUnpackedRecord)(unsafe.Pointer(pIdxKey)).FnField) == 0 || int32((*TUnpackedRecord)(unsafe.Pointer(pIdxKey)).FnField) > int32((*TKeyInfo)(unsafe.Pointer(pKeyInfo)).FnAllField) {
			rc = _sqlite3CorruptError(tls, int32(74033))
		} else {
			rc = _sqlite3BtreeIndexMoveto(tls, pCur, pIdxKey, pRes)
		}
		_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer((*TKeyInfo)(unsafe.Pointer((*TBtCursor)(unsafe.Pointer(pCur)).FpKeyInfo)).Fdb), pIdxKey)
	} else {
		pIdxKey = uintptr(0)
		rc = _sqlite3BtreeTableMoveto(tls, pCur, nKey, bias, pRes)
	}
	return rc
}

func _btreeRestoreCursorPosition(tls *libc.TLS, pCur uintptr) (r int32) {
	tls.Alloc(16)
	defer tls.Free(16)
	var rc, skipNext int32
	skipNext = 0
	if int32((*TBtCursor)(unsafe.Pointer(pCur)).FeState) == 4 {
		return (*TBtCursor)(unsafe.Pointer(pCur)).FskipNext
	}
	(*TBtCursor)(unsafe.Pointer(pCur)).FeState = uint8(CURSOR_INVALID)
	if _sqlite3FaultSim(tls, int32(410)) != 0 {
		rc = int32(SQLITE_IOERR)
	} else {
		rc = _btreeMoveto(tls, pCur, (*TBtCursor)(unsafe.Pointer(pCur)).FpKey, (*TBtCursor)(unsafe.Pointer(pCur)).FnKey, 0, unsafe.Pointer(&skipNext))
	}
	if rc == SQLITE_OK {
		Xsqlite3_free(tls, (*TBtCursor)(unsafe.Pointer(pCur)).FpKey)
		(*TBtCursor)(unsafe.Pointer(pCur)).FpKey = uintptr(0)
		if skipNext != 0 {
			(*TBtCursor)(unsafe.Pointer(pCur)).FskipNext = skipNext
		}
		if (*TBtCursor)(unsafe.Pointer(pCur)).FskipNext != 0 && int32((*TBtCursor)(unsafe.Pointer(pCur)).FeState) == CURSOR_VALID {
			(*TBtCursor)(unsafe.Pointer(pCur)).FeState = uint8(CURSOR_SKIPNEXT)
		}
	}
	return rc
}

func _getAndInitPage(tls *libc.TLS, pBt uintptr, pgno TPgno, ppPage unsafe.Pointer, bReadOnly int32) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var pPage uintptr
	var rc int32
	var _ uintptr
	if pgno > _btreePagecount(tls, pBt) {
		*(*uintptr)(ppPage) = uintptr(0)
		return _sqlite3CorruptError(tls, int32(75568))
	}
	rc = _sqlite3PagerGet(tls, (*TBtShared)(unsafe.Pointer(pBt)).FpPager, pgno, bp, bReadOnly)
	if rc != 0 {
		*(*uintptr)(ppPage) = uintptr(0)
		return rc
	}
	pPage = _sqlite3PagerGetExtra(tls, *(*uintptr)(unsafe.Pointer(bp)))
	if int32((*TMemPage)(unsafe.Pointer(pPage)).FisInit) == 0 {
		_btreePageFromDbPage(tls, *(*uintptr)(unsafe.Pointer(bp)), pgno, pBt)
		rc = _btreeInitPage(tls, pPage)
		if rc != SQLITE_OK {
			_releasePage(tls, pPage)
			*(*uintptr)(ppPage) = uintptr(0)
			return rc
		}
	}
	*(*uintptr)(ppPage) = pPage
	return SQLITE_OK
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

func _sqlite3BtreeClearTable(tls *libc.TLS, p uintptr, iTable int32, pnChange unsafe.Pointer) (r int32) {
	var pBt uintptr
	var rc int32
	pBt = (*TBtree)(unsafe.Pointer(p)).FpBt
	_sqlite3BtreeEnter(tls, p)
	rc = _saveAllCursors(tls, pBt, uint32(iTable), uintptr(0))
	if SQLITE_OK == rc {
		if (*TBtree)(unsafe.Pointer(p)).FhasIncrblobCur != 0 {
			_invalidateIncrblobCursors(tls, p, uint32(iTable), 0, int32(1))
		}
		rc = _clearDatabasePage(tls, pBt, uint32(iTable), 0, pnChange)
	}
	_sqlite3BtreeLeave(tls, p)
	return rc
}

func _sqlite3BtreeCursorHasMoved(tls *libc.TLS, pCur uintptr) (r int32) {
	return libc.BoolInt32(CURSOR_VALID != int32(*(*Tu8)(unsafe.Pointer(pCur))))
}

func _sqlite3BtreeCursorIsValidNN(tls *libc.TLS, pCur uintptr) (r int32) {
	return libc.BoolInt32(int32((*TBtCursor)(unsafe.Pointer(pCur)).FeState) == CURSOR_VALID)
}

func _sqlite3BtreeDropTable(tls *libc.TLS, p uintptr, iTable int32, piMoved unsafe.Pointer) (r int32) {
	var rc int32
	_sqlite3BtreeEnter(tls, p)
	rc = _btreeDropTable(tls, p, uint32(iTable), piMoved)
	_sqlite3BtreeLeave(tls, p)
	return rc
}

func _sqlite3BtreeEnterAll(tls *libc.TLS, db uintptr) {
	if int32((*Tsqlite3)(unsafe.Pointer(db)).FnoSharedCache) == 0 {
		_btreeEnterAll(tls, db)
	}
}

func _sqlite3BtreeEof(tls *libc.TLS, pCur uintptr) (r int32) {
	return libc.BoolInt32(CURSOR_VALID != int32((*TBtCursor)(unsafe.Pointer(pCur)).FeState))
}

func _sqlite3BtreeIsEmpty(tls *libc.TLS, pCur uintptr, pRes unsafe.Pointer) (r int32) {
	var rc int32
	if int32((*TBtCursor)(unsafe.Pointer(pCur)).FeState) == CURSOR_VALID {
		*(*int32)(pRes) = 0
		return SQLITE_OK
	}
	rc = _moveToRoot(tls, pCur)
	if rc == 16 {
		*(*int32)(pRes) = int32(1)
		rc = SQLITE_OK
	} else {
		*(*int32)(pRes) = 0
	}
	return rc
}

func _sqlite3BtreeLast(tls *libc.TLS, pCur uintptr, pRes unsafe.Pointer) (r int32) {
	if CURSOR_VALID == int32((*TBtCursor)(unsafe.Pointer(pCur)).FeState) && int32((*TBtCursor)(unsafe.Pointer(pCur)).FcurFlags)&8 != 0 {
		*(*int32)(pRes) = 0
		return SQLITE_OK
	}
	return _btreeLast(tls, pCur, pRes)
}

func _sqlite3BtreeLeaveAll(tls *libc.TLS, db uintptr) {
	if int32((*Tsqlite3)(unsafe.Pointer(db)).FnoSharedCache) == 0 {
		_btreeLeaveAll(tls, db)
	}
}

func _sqlite3GetVarint32(tls *libc.TLS, p uintptr, v unsafe.Pointer) (r Tu8) {
	var n Tu8
	var v64 Tu64
	if int32(*(*uint8)(unsafe.Pointer(p + 1)))&128 == 0 {
		*(*Tu32)(v) = uint32(int32(*(*uint8)(unsafe.Pointer(p)))&127<<7 | int32(*(*uint8)(unsafe.Pointer(p + 1))))
		return uint8(2)
	}
	if int32(*(*uint8)(unsafe.Pointer(p + 2)))&128 == 0 {
		*(*Tu32)(v) = uint32(int32(*(*uint8)(unsafe.Pointer(p)))&127<<14 | int32(*(*uint8)(unsafe.Pointer(p + 1)))&127<<7 | int32(*(*uint8)(unsafe.Pointer(p + 2))))
		return uint8(3)
	}
	n = _sqlite3GetVarint(tls, p, unsafe.Pointer(&v64))
	if v64&uint64(4294967295) != v64 {
		*(*Tu32)(v) = uint32(0xffffffff)
	} else {
		*(*Tu32)(v) = uint32(v64)
	}
	return n
}

func _sqlite3PagerGetJournalMode(tls *libc.TLS, pPager uintptr) (r int32) {
	return int32((*TPager)(unsafe.Pointer(pPager)).FjournalMode)
}

func _sqlite3TempInMemory(tls *libc.TLS, db uintptr) (r int32) {
	return libc.BoolInt32(int32((*Tsqlite3)(unsafe.Pointer(db)).Ftemp_store) == 2)
}

func _vdbeCompareMemString(tls *libc.TLS, pMem1 uintptr, pMem2 uintptr, pColl uintptr, prcErr unsafe.Pointer) (r int32) {
	if int32((*TMem)(unsafe.Pointer(pMem1)).Fenc) == int32((*TCollSeq)(unsafe.Pointer(pColl)).Fenc) {
		return (*(*func(*libc.TLS, uintptr, int32, uintptr, int32, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*TCollSeq)(unsafe.Pointer(pColl)).FxCmp})))(tls, (*TCollSeq)(unsafe.Pointer(pColl)).FpUser, (*TMem)(unsafe.Pointer(pMem1)).Fn, (*TMem)(unsafe.Pointer(pMem1)).Fz, (*TMem)(unsafe.Pointer(pMem2)).Fn, (*TMem)(unsafe.Pointer(pMem2)).Fz)
	} else {
		return _vdbeCompareMemStringWithEncodingChange(tls, pMem1, pMem2, pColl, prcErr)
	}
	return r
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

func _alsoAnInt(tls *libc.TLS, pRec unsafe.Pointer, rValue float64, piValue unsafe.Pointer) (r int32) {
	var iValue Ti64
	iValue = _sqlite3RealToI64(tls, rValue)
	if _sqlite3RealSameAsInt(tls, rValue, iValue) != 0 {
		*(*Ti64)(piValue) = iValue
		return int32(1)
	}
	return libc.BoolInt32(0 == _sqlite3Atoi64(tls, *(*uintptr)(unsafe.Add(pRec, 8)), piValue, *(*int32)(unsafe.Add(pRec, 16)), *(*Tu8)(unsafe.Add(pRec, 22))))
}

func _applyNumericAffinity(tls *libc.TLS, pRec unsafe.Pointer, bTryForInt int32) {
	var rValue float64
	var rc int32
	var v1 unsafe.Pointer
	rc = _sqlite3MemRealValueRC(tls, pRec, unsafe.Pointer(&rValue))
	if rc <= 0 {
		return
	}
	if rc&2 == 0 && _alsoAnInt(tls, pRec, rValue, pRec) != 0 {
		v1 = unsafe.Add(pRec, 20)
		*(*Tu16)(v1) = Tu16(int32(*(*Tu16)(v1)) | int32(4))
	} else {
		*(*float64)(pRec) = rValue
		v1 = unsafe.Add(pRec, 20)
		*(*Tu16)(v1) = Tu16(int32(*(*Tu16)(v1)) | int32(8))
		if bTryForInt != 0 {
			_sqlite3VdbeIntegerAffinity(tls, pRec)
		}
	}
	v1 = unsafe.Add(pRec, 20)
	*(*Tu16)(v1) = Tu16(int32(*(*Tu16)(v1)) & int32(-3))
}

func _cachedCellSize(tls *libc.TLS, p unsafe.Pointer, N int32) (r Tu16) {
	if *(*Tu16)(unsafe.Pointer(*(*uintptr)(unsafe.Add(p, 24)) + uintptr(N)*2)) != 0 {
		return *(*Tu16)(unsafe.Pointer(*(*uintptr)(unsafe.Add(p, 24)) + uintptr(N)*2))
	}
	return _computeCellSize(tls, p, N)
}

func _computeCellSize(tls *libc.TLS, p unsafe.Pointer, N int32) (r Tu16) {
	*(*Tu16)(unsafe.Pointer(*(*uintptr)(unsafe.Add(p, 24)) + uintptr(N)*2)) = (*(*func(*libc.TLS, uintptr, uintptr) Tu16)(unsafe.Pointer(&struct{ uintptr }{(*TMemPage)(unsafe.Pointer(*(*uintptr)(unsafe.Add(p, 8)))).FxCellSize})))(tls, *(*uintptr)(unsafe.Add(p, 8)), *(*uintptr)(unsafe.Pointer(*(*uintptr)(unsafe.Add(p, 16)) + uintptr(N)*8)))
	return *(*Tu16)(unsafe.Pointer(*(*uintptr)(unsafe.Add(p, 24)) + uintptr(N)*2))
}

func _measureAllocationSize(tls *libc.TLS, db unsafe.Pointer, p uintptr) {
	*(*int32)(unsafe.Pointer(*(*uintptr)(unsafe.Add(db, 808)))) += _sqlite3DbMallocSize(tls, db, p)
}

func _sqlite3DbFreeNN(tls *libc.TLS, db unsafe.Pointer, p uintptr) {
	var pBuf, pBuf1 uintptr
	if db != nil {
		if uint64(p) < uint64(*(*uintptr)(unsafe.Add(db, 528))) {
			if uint64(p) >= uint64(*(*uintptr)(unsafe.Add(db, 512))) {
				pBuf = p
				(*TLookasideSlot)(unsafe.Pointer(pBuf)).FpNext = *(*uintptr)(unsafe.Add(db, 504))
				*(*uintptr)(unsafe.Add(db, 504)) = pBuf
				return
			}
			if uint64(p) >= uint64(*(*uintptr)(unsafe.Add(db, 520))) {
				pBuf1 = p
				(*TLookasideSlot)(unsafe.Pointer(pBuf1)).FpNext = *(*uintptr)(unsafe.Add(db, 488))
				*(*uintptr)(unsafe.Add(db, 488)) = pBuf1
				return
			}
		}
		if *(*uintptr)(unsafe.Add(db, 808)) != 0 {
			_measureAllocationSize(tls, db, p)
			return
		}
	}
	Xsqlite3_free(tls, p)
}

func _sqlite3MemSetArrayInt64(tls *libc.TLS, aMem uintptr, iIdx int32, val Ti64) {
	_sqlite3VdbeMemSetInt64(tls, aMem+uintptr(iIdx)*56, val)
}

func _sqlite3VdbeFinishMoveto(tls *libc.TLS, p uintptr) (r int32) {
	var rc, res int32
	rc = _sqlite3BtreeTableMoveto(tls, *(*uintptr)(unsafe.Pointer(p + 48)), (*TVdbeCursor)(unsafe.Pointer(p)).FmovetoTarget, 0, unsafe.Pointer(&res))
	if rc != 0 {
		return rc
	}
	if res != 0 {
		return _sqlite3CorruptError(tls, int32(91715))
	}
	(*TVdbeCursor)(unsafe.Pointer(p)).FdeferredMoveto = uint8(0)
	(*TVdbeCursor)(unsafe.Pointer(p)).FcacheStatus = uint32(CACHE_STALE)
	return SQLITE_OK
}

func _vdbeCompareMemStringWithEncodingChange(tls *libc.TLS, pMem1 uintptr, pMem2 uintptr, pColl uintptr, prcErr unsafe.Pointer) (r int32) {
	bp := tls.Alloc(112)
	defer tls.Free(112)
	var rc int32
	var v1, v2 uintptr
	var _ TMem
	var _ TMem
	_sqlite3VdbeMemInit(tls, unsafe.Pointer(bp), (*TMem)(unsafe.Pointer(pMem1)).Fdb, uint16(MEM_Null))
	_sqlite3VdbeMemInit(tls, unsafe.Pointer(bp+56), (*TMem)(unsafe.Pointer(pMem1)).Fdb, uint16(MEM_Null))
	_sqlite3VdbeMemShallowCopy(tls, bp, pMem1, int32(MEM_Ephem))
	_sqlite3VdbeMemShallowCopy(tls, bp+56, pMem2, int32(MEM_Ephem))
	v1 = _sqlite3ValueText(tls, bp, (*TCollSeq)(unsafe.Pointer(pColl)).Fenc)
	v2 = _sqlite3ValueText(tls, bp+56, (*TCollSeq)(unsafe.Pointer(pColl)).Fenc)
	if v1 == 0 || v2 == 0 {
		if prcErr != nil {
			*(*Tu8)(prcErr) = uint8(SQLITE_NOMEM)
		}
		rc = 0
	} else {
		rc = (*(*func(*libc.TLS, uintptr, int32, uintptr, int32, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*TCollSeq)(unsafe.Pointer(pColl)).FxCmp})))(tls, (*TCollSeq)(unsafe.Pointer(pColl)).FpUser, (*(*TMem)(unsafe.Pointer(bp))).Fn, v1, (*(*TMem)(unsafe.Pointer(bp + 56))).Fn, v2)
	}
	_sqlite3VdbeMemReleaseMalloc(tls, bp)
	_sqlite3VdbeMemReleaseMalloc(tls, bp+56)
	return rc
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

type TBtreePayload = struct {
	FpKey  uintptr
	FnKey  Tsqlite3_int64
	FpData uintptr
	FaMem  uintptr
	FnMem  Tu16
	FnData int32
	FnZero int32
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

type TMemValue = struct {
	Fi      [0]Ti64
	FnZero  [0]int32
	FzPType [0]uintptr
	FpDef   [0]uintptr
	Fr      float64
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

type TRowSetEntry = struct {
	Fv      Ti64
	FpRight uintptr
	FpLeft  uintptr
}

type TSavepoint = struct {
	FzName            uintptr
	FnDeferredCons    Ti64
	FnDeferredImmCons Ti64
	FpNext            uintptr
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

type TVdbeFrame = struct {
	Fv         uintptr
	FpParent   uintptr
	FaOp       uintptr
	FaMem      uintptr
	FapCsr     uintptr
	FaOnce     uintptr
	Ftoken     uintptr
	FlastRowid Ti64
	FpAuxData  uintptr
	FnCursor   int32
	Fpc        int32
	FnOp       int32
	FnMem      int32
	FnChildMem int32
	FnChildCsr int32
	FnChange   Ti64
	FnDbChange Ti64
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

func _sqlite3BtreeGetMeta(tls *libc.TLS, p uintptr, idx int32, pMeta unsafe.Pointer) {
	var pBt uintptr
	pBt = (*TBtree)(unsafe.Pointer(p)).FpBt
	_sqlite3BtreeEnter(tls, p)
	if idx == 15 {
		*(*Tu32)(pMeta) = _sqlite3PagerDataVersion(tls, (*TBtShared)(unsafe.Pointer(pBt)).FpPager) + (*TBtree)(unsafe.Pointer(p)).FiBDataVersion
	} else {
		*(*Tu32)(pMeta) = _sqlite3Get4byte(tls, unsafe.Pointer((*TMemPage)(unsafe.Pointer((*TBtShared)(unsafe.Pointer(pBt)).FpPage1)).FaData+uintptr(int32(36)+idx*4)))
	}
	_sqlite3BtreeLeave(tls, p)
}
