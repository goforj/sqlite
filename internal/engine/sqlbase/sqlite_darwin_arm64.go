//go:build darwin && arm64

// Code generated from modernc.org/sqlite v1.63.0. DO NOT EDIT.
package sqlbase

import (
	libc "modernc.org/libc"
	types "modernc.org/libc/sys/types"
	reflect "reflect"
	sync "sync"
	atomic "sync/atomic"
	unsafe "unsafe"
)

var _ unsafe.Pointer

func callbackXsqlite3_context_db_handle() func(tls *libc.TLS, p uintptr) (r uintptr) {
	return Xsqlite3_context_db_handle
}
func callbackXsqlite3_free() func(tls *libc.TLS, p uintptr) { return Xsqlite3_free }
func callbackXsqlite3_log() func(tls *libc.TLS, iErrCode int32, zFormat uintptr, va uintptr) {
	return Xsqlite3_log
}
func callbackXsqlite3_malloc64() func(tls *libc.TLS, n Tsqlite3_uint64) (r uintptr) {
	return Xsqlite3_malloc64
}
func callbackXsqlite3_mprintf() func(tls *libc.TLS, zFormat uintptr, va uintptr) (r uintptr) {
	return Xsqlite3_mprintf
}
func callbackXsqlite3_mutex_enter() func(tls *libc.TLS, p uintptr) { return Xsqlite3_mutex_enter }
func callbackXsqlite3_mutex_free() func(tls *libc.TLS, p uintptr)  { return Xsqlite3_mutex_free }
func callbackXsqlite3_mutex_leave() func(tls *libc.TLS, p uintptr) { return Xsqlite3_mutex_leave }
func callbackXsqlite3_realloc64() func(tls *libc.TLS, pOld uintptr, n Tsqlite3_uint64) (r uintptr) {
	return Xsqlite3_realloc64
}
func callbackXsqlite3_release_memory() func(tls *libc.TLS, n int32) (r int32) {
	return Xsqlite3_release_memory
}
func callbackXsqlite3_result_double() func(tls *libc.TLS, pCtx uintptr, rVal float64) {
	return Xsqlite3_result_double
}
func callbackXsqlite3_result_error_nomem() func(tls *libc.TLS, pCtx uintptr) {
	return Xsqlite3_result_error_nomem
}
func callbackXsqlite3_result_int() func(tls *libc.TLS, pCtx uintptr, iVal int32) {
	return Xsqlite3_result_int
}
func callbackXsqlite3_result_int64() func(tls *libc.TLS, pCtx uintptr, iVal Ti64) {
	return Xsqlite3_result_int64
}
func callbackXsqlite3_str_appendall() func(tls *libc.TLS, p uintptr, z uintptr) {
	return Xsqlite3_str_appendall
}
func callbackXsqlite3_str_appendf() func(tls *libc.TLS, p uintptr, zFormat uintptr, va uintptr) {
	return Xsqlite3_str_appendf
}
func callbackXsqlite3_stricmp() func(tls *libc.TLS, zLeft uintptr, zRight uintptr) (r int32) {
	return Xsqlite3_stricmp
}
func callbackXsqlite3_user_data() func(tls *libc.TLS, p uintptr) (r uintptr) {
	return Xsqlite3_user_data
}
func callbackXsqlite3_value_bytes() func(tls *libc.TLS, pVal uintptr) (r int32) {
	return Xsqlite3_value_bytes
}
func callbackXsqlite3_value_double() func(tls *libc.TLS, pVal uintptr) (r float64) {
	return Xsqlite3_value_double
}
func callbackXsqlite3_value_int() func(tls *libc.TLS, pVal uintptr) (r int32) {
	return Xsqlite3_value_int
}
func callbackXsqlite3_value_int64() func(tls *libc.TLS, pVal uintptr) (r Tsqlite_int64) {
	return Xsqlite3_value_int64
}
func callbackXsqlite3_value_text() func(tls *libc.TLS, pVal uintptr) (r uintptr) {
	return Xsqlite3_value_text
}
func callbackXsqlite3_vfs_find() func(tls *libc.TLS, zVfs uintptr) (r uintptr) {
	return Xsqlite3_vfs_find
}
func callbackXsqlite3_vfs_register() func(tls *libc.TLS, pVfs uintptr, makeDflt int32) (r int32) {
	return Xsqlite3_vfs_register
}
func callback_sqlite3RCStrUnref() func(tls *libc.TLS, z uintptr) { return _sqlite3RCStrUnref }
func callbackXsqlite3_sourceid() func(tls *libc.TLS) (r uintptr) { return Xsqlite3_sourceid }
func callbackXsqlite3_str_append() func(tls *libc.TLS, p uintptr, z uintptr, N int32) {
	return Xsqlite3_str_append
}
func callbackXsqlite3_str_vappendf() func(tls *libc.TLS, pAccum uintptr, fmt uintptr, ap Tva_list) {
	return Xsqlite3_str_vappendf
}
func callbackXsqlite3_str_appendchar() func(tls *libc.TLS, p uintptr, N int32, c int8) {
	return Xsqlite3_str_appendchar
}
func callbackXsqlite3_aggregate_context() func(tls *libc.TLS, p uintptr, nByte int32) (r uintptr) {
	return Xsqlite3_aggregate_context
}
func callbackXsqlite3_malloc() func(tls *libc.TLS, n int32) (r uintptr) { return Xsqlite3_malloc }
func callbackXsqlite3_msize() func(tls *libc.TLS, p uintptr) (r Tsqlite3_uint64) {
	return Xsqlite3_msize
}
func callbackXsqlite3_str_errcode() func(tls *libc.TLS, p uintptr) (r int32) {
	return Xsqlite3_str_errcode
}
func callbackXsqlite3_str_length() func(tls *libc.TLS, p uintptr) (r int32) {
	return Xsqlite3_str_length
}
func callbackXsqlite3_value_type() func(tls *libc.TLS, pVal uintptr) (r int32) {
	return Xsqlite3_value_type
}
func callbackXsqlite3_vmprintf() func(tls *libc.TLS, zFormat uintptr, ap Tva_list) (r uintptr) {
	return Xsqlite3_vmprintf
}
func callbackXsqlite3_snprintf() func(tls *libc.TLS, n int32, zBuf uintptr, zFormat uintptr, va uintptr) (r uintptr) {
	return Xsqlite3_snprintf
}
func callbackXsqlite3_str_value() func(tls *libc.TLS, p uintptr) (r uintptr) {
	return Xsqlite3_str_value
}

//go:linkname sehInWalIndex goforj.dev/sqlite/internal/engine/sqlpart8.sehInWalIndex
func sehInWalIndex(pWal uintptr, addr uintptr) bool

//go:linkname _afpSetLock goforj.dev/sqlite/internal/engine/sqlpart8._afpSetLock
func _afpSetLock(tls *libc.TLS, path uintptr, pFile uintptr, offset uint64, length uint64, setLockFlag int32) (r int32)

//go:linkname _closePendingFds goforj.dev/sqlite/internal/engine/sqlpart8._closePendingFds
func _closePendingFds(tls *libc.TLS, pFile uintptr)

//go:linkname _sqlite3TouchRegister goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3TouchRegister
func _sqlite3TouchRegister(tls *libc.TLS, pParse uintptr, iReg int32)

//go:linkname _sqlite3GetVdbe goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3GetVdbe
func _sqlite3GetVdbe(tls *libc.TLS, pParse uintptr) (r uintptr)

//go:linkname Xsqlite3_strlike goforj.dev/sqlite/internal/engine/sqlpart10.Xsqlite3_strlike
func Xsqlite3_strlike(tls *libc.TLS, zPattern uintptr, zStr uintptr, esc uint32) (r int32)

//go:linkname _sqlite3VdbeAddOp4 goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3VdbeAddOp4
func _sqlite3VdbeAddOp4(tls *libc.TLS, p uintptr, op int32, p1 int32, p2 int32, p3 int32, zP4 uintptr, p4type int32) (r int32)

//go:linkname _sqlite3TableLock goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3TableLock
func _sqlite3TableLock(tls *libc.TLS, pParse uintptr, iDb int32, iTab TPgno, isWriteLock Tu8, zName uintptr)

//go:linkname _sqlite3OpenTable goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3OpenTable
func _sqlite3OpenTable(tls *libc.TLS, pParse uintptr, iCur int32, iDb int32, pTab uintptr, opcode int32)

//go:linkname _sqlite3VdbeAddOp3 goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3VdbeAddOp3
func _sqlite3VdbeAddOp3(tls *libc.TLS, p uintptr, op int32, p1 int32, p2 int32, p3 int32) (r int32)

//go:linkname _sqlite3VdbeSetP4KeyInfo goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3VdbeSetP4KeyInfo
func _sqlite3VdbeSetP4KeyInfo(tls *libc.TLS, pParse uintptr, pIdx uintptr)

//go:linkname _sqlite3VdbeAddFunctionCall goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3VdbeAddFunctionCall
func _sqlite3VdbeAddFunctionCall(tls *libc.TLS, pParse uintptr, p1 int32, p2 int32, p3 int32, nArg int32, pFunc uintptr, eCallCtx int32) (r int32)

//go:linkname _sqlite3LocateCollSeq goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3LocateCollSeq
func _sqlite3LocateCollSeq(tls *libc.TLS, pParse uintptr, zName uintptr) (r uintptr)

//go:linkname _sqlite3VdbeResolveLabel goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3VdbeResolveLabel
func _sqlite3VdbeResolveLabel(tls *libc.TLS, v uintptr, x int32)

//go:linkname _sqlite3TableColumnToIndex goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3TableColumnToIndex
func _sqlite3TableColumnToIndex(tls *libc.TLS, pIdx uintptr, iCol int32) (r int32)

//go:linkname _sqlite3VdbeAddOp4Int goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3VdbeAddOp4Int
func _sqlite3VdbeAddOp4Int(tls *libc.TLS, p uintptr, op int32, p1 int32, p2 int32, p3 int32, p4 int32) (r int32)

//go:linkname _callStatGet goforj.dev/sqlite/internal/engine/sqlpart10._callStatGet
func _callStatGet(tls *libc.TLS, pParse uintptr, regStat int32, iParam int32, regOut int32)

//go:linkname _sqlite3VdbeChangeP4 goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3VdbeChangeP4
func _sqlite3VdbeChangeP4(tls *libc.TLS, p uintptr, addr int32, _zP4 uintptr, n int32)

//go:linkname _sqlite3ClearTempRegCache goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3ClearTempRegCache
func _sqlite3ClearTempRegCache(tls *libc.TLS, pParse uintptr)

//go:linkname _sqlite3ExprCodeLoadIndexColumn goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3ExprCodeLoadIndexColumn
func _sqlite3ExprCodeLoadIndexColumn(tls *libc.TLS, pParse uintptr, pIdx uintptr, iTabCur int32, iIdxCol int32, regOut int32)

//go:linkname _sqlite3SubqueryDetach goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3SubqueryDetach
func _sqlite3SubqueryDetach(tls *libc.TLS, db uintptr, pItem uintptr) (r uintptr)

//go:linkname _sqlite3SrcListDelete goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3SrcListDelete
func _sqlite3SrcListDelete(tls *libc.TLS, db unsafe.Pointer, pList uintptr)

//go:linkname _sqlite3ParserAddCleanup goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ParserAddCleanup
func _sqlite3ParserAddCleanup(tls *libc.TLS, pParse uintptr, __ccgo_fp_xCleanup uintptr, pPtr uintptr) (r uintptr)

//go:linkname _sqlite3ExprDup goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3ExprDup
func _sqlite3ExprDup(tls *libc.TLS, db uintptr, p uintptr, flags int32) (r uintptr)

//go:linkname _sqlite3ExprListAppend goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3ExprListAppend
func _sqlite3ExprListAppend(tls *libc.TLS, pParse uintptr, pList uintptr, pExpr uintptr) (r uintptr)

//go:linkname _sqlite3PExpr goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3PExpr
func _sqlite3PExpr(tls *libc.TLS, pParse uintptr, op int32, pLeft uintptr, pRight uintptr) (r uintptr)

//go:linkname _sqlite3PExprAddSelect goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3PExprAddSelect
func _sqlite3PExprAddSelect(tls *libc.TLS, pParse uintptr, pExpr uintptr, pSelect uintptr)

//go:linkname _sqlite3ExprDelete goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ExprDelete
func _sqlite3ExprDelete(tls *libc.TLS, db unsafe.Pointer, p uintptr)

//go:linkname _renumberCursors goforj.dev/sqlite/internal/engine/sqlpart10._renumberCursors
func _renumberCursors(tls *libc.TLS, pParse uintptr, p uintptr, iExcept int32, aCsrMap uintptr)

//go:linkname _sqlite3SrcListAppendList goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3SrcListAppendList
func _sqlite3SrcListAppendList(tls *libc.TLS, pParse uintptr, p1 uintptr, p2 uintptr) (r uintptr)

//go:linkname _recomputeColumnsUsed goforj.dev/sqlite/internal/engine/sqlpart10._recomputeColumnsUsed
func _recomputeColumnsUsed(tls *libc.TLS, pSelect uintptr, pSrcItem uintptr)

//go:linkname _unixFileLock goforj.dev/sqlite/internal/engine/sqlpart8._unixFileLock
func _unixFileLock(tls *libc.TLS, pFile uintptr, pLock uintptr) (r int32)

//go:linkname _sqliteErrorFromPosixError goforj.dev/sqlite/internal/engine/sqlpart8._sqliteErrorFromPosixError
func _sqliteErrorFromPosixError(tls *libc.TLS, posixError int32, sqliteIOErr int32) (r int32)

//go:linkname _robust_open goforj.dev/sqlite/internal/engine/sqlpart8._robust_open
func _robust_open(tls *libc.TLS, z uintptr, f int32, m Tmode_t) (r int32)

//go:linkname _robust_close goforj.dev/sqlite/internal/engine/sqlpart8._robust_close
func _robust_close(tls *libc.TLS, pFile uintptr, h int32, lineno int32)

//go:linkname _unixSleep goforj.dev/sqlite/internal/engine/sqlpart8._unixSleep
func _unixSleep(tls *libc.TLS, NotUsed uintptr, microseconds int32) (r int32)

//go:linkname _sqlite3FindFunction goforj.dev/sqlite/internal/engine/sqlpart4._sqlite3FindFunction
func _sqlite3FindFunction(tls *libc.TLS, db uintptr, zName uintptr, nArg int32, enc Tu8, createFlag Tu8) (r uintptr)

//go:linkname _sqlite3ErrorWithMsg goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3ErrorWithMsg
func _sqlite3ErrorWithMsg(tls *libc.TLS, db uintptr, err_code int32, zFormat uintptr, va uintptr)

//go:linkname _sqlite3ExpirePreparedStatements goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3ExpirePreparedStatements
func _sqlite3ExpirePreparedStatements(tls *libc.TLS, db uintptr, iCode int32)

//go:linkname _functionDestroy goforj.dev/sqlite/internal/engine/sqlpart8._functionDestroy
func _functionDestroy(tls *libc.TLS, db uintptr, p uintptr)

//go:linkname _sqlite3ExprVectorSize goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3ExprVectorSize
func _sqlite3ExprVectorSize(tls *libc.TLS, pExpr uintptr) (r int32)

//go:linkname _sqlite3ExprForVectorField goforj.dev/sqlite/internal/engine/sqlinit._sqlite3ExprForVectorField
func _sqlite3ExprForVectorField(tls *libc.TLS, pParse uintptr, pVector uintptr, iField int32, nField int32) (r uintptr)

//go:linkname _sqlite3ExprUnmapAndDelete goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3ExprUnmapAndDelete
func _sqlite3ExprUnmapAndDelete(tls *libc.TLS, pParse uintptr, p uintptr)

//go:linkname _sqlite3IdListDelete goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3IdListDelete
func _sqlite3IdListDelete(tls *libc.TLS, db unsafe.Pointer, pList uintptr)

//go:linkname Xsqlite3_mutex_alloc goforj.dev/sqlite/internal/engine/sqlpart8.Xsqlite3_mutex_alloc
func Xsqlite3_mutex_alloc(tls *libc.TLS, id int32) (r uintptr)

//go:linkname Xsqlite3_uri_boolean goforj.dev/sqlite/internal/engine/sqlpart7.Xsqlite3_uri_boolean
func Xsqlite3_uri_boolean(tls *libc.TLS, zFilename uintptr, zParam uintptr, bDflt int32) (r int32)

//go:linkname _unixLogErrorAtLine goforj.dev/sqlite/internal/engine/sqlpart8._unixLogErrorAtLine
func _unixLogErrorAtLine(tls *libc.TLS, errcode int32, zFunc uintptr, zPath uintptr, iLine int32) (r int32)

//go:linkname _robustFchown goforj.dev/sqlite/internal/engine/sqlpart8._robustFchown
func _robustFchown(tls *libc.TLS, fd int32, uid Tuid_t, gid Tgid_t) (r int32)

//go:linkname _unixLockSharedMemory goforj.dev/sqlite/internal/engine/sqlpart8._unixLockSharedMemory
func _unixLockSharedMemory(tls *libc.TLS, pDbFd uintptr, pShmNode uintptr) (r int32)

//go:linkname _unixShmPurge goforj.dev/sqlite/internal/engine/sqlpart8._unixShmPurge
func _unixShmPurge(tls *libc.TLS, pFd uintptr)

//go:linkname _sqlite3WhereExprListUsage goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3WhereExprListUsage
func _sqlite3WhereExprListUsage(tls *libc.TLS, pMaskSet uintptr, pList uintptr) (r TBitmask)

//go:linkname _unixIsSharingShmNode goforj.dev/sqlite/internal/engine/sqlpart8._unixIsSharingShmNode
func _unixIsSharingShmNode(tls *libc.TLS, pFile uintptr) (r int32)

//go:linkname _sqlite3ExprAffinity goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ExprAffinity
func _sqlite3ExprAffinity(tls *libc.TLS, pExpr uintptr) (r int8)

//go:linkname _sqlite3ExprCollSeqMatch goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3ExprCollSeqMatch
func _sqlite3ExprCollSeqMatch(tls *libc.TLS, pParse uintptr, pE1 uintptr, pE2 uintptr) (r int32)

//go:linkname _geopolySine goforj.dev/sqlite/internal/engine/sqlpart4._geopolySine
func _geopolySine(tls *libc.TLS, r float64) (r1 float64)

//go:linkname _setResultStrOrError goforj.dev/sqlite/internal/engine/sqlpart3._setResultStrOrError
func _setResultStrOrError(tls *libc.TLS, pCtx uintptr, z uintptr, n int32, enc Tu8, __ccgo_fp_xDel uintptr)

//go:linkname _btreeComputeFreeSpace goforj.dev/sqlite/internal/engine/sqlpart8._btreeComputeFreeSpace
func _btreeComputeFreeSpace(tls *libc.TLS, pPage uintptr) (r int32)

//go:linkname _anotherValidCursor goforj.dev/sqlite/internal/engine/sqlpart8._anotherValidCursor
func _anotherValidCursor(tls *libc.TLS, pCur uintptr) (r int32)

//go:linkname _balance_deeper goforj.dev/sqlite/internal/engine/sqlpart0._balance_deeper
func _balance_deeper(tls *libc.TLS, pRoot uintptr, ppChild uintptr) (r int32)

//go:linkname _sqlite3PagerWrite goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3PagerWrite
func _sqlite3PagerWrite(tls *libc.TLS, pPg uintptr) (r int32)

//go:linkname _balance_quick goforj.dev/sqlite/internal/engine/sqlpart0._balance_quick
func _balance_quick(tls *libc.TLS, pParent uintptr, pPage uintptr, pSpace uintptr) (r int32)

//go:linkname _pcache1Alloc goforj.dev/sqlite/internal/engine/sqlpart8._pcache1Alloc
func _pcache1Alloc(tls *libc.TLS, nByte int32) (r uintptr)

//go:linkname _balance_nonroot goforj.dev/sqlite/internal/engine/sqlpart0._balance_nonroot
func _balance_nonroot(tls *libc.TLS, pParent uintptr, iParentIdx int32, aOvflSpace uintptr, isRoot int32, bBulk int32) (r1 int32)

//go:linkname _sqlite3PagerUnrefNotNull goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3PagerUnrefNotNull
func _sqlite3PagerUnrefNotNull(tls *libc.TLS, pPg uintptr)

//go:linkname _pcache1UnderMemoryPressure goforj.dev/sqlite/internal/engine/sqlpart8._pcache1UnderMemoryPressure
func _pcache1UnderMemoryPressure(tls *libc.TLS, pCache uintptr) (r int32)

//go:linkname _pcache1ResizeHash goforj.dev/sqlite/internal/engine/sqlpart8._pcache1ResizeHash
func _pcache1ResizeHash(tls *libc.TLS, p uintptr)

//go:linkname _pcache1AllocPage goforj.dev/sqlite/internal/engine/sqlpart8._pcache1AllocPage
func _pcache1AllocPage(tls *libc.TLS, pCache uintptr, benignMalloc int32) (r uintptr)

//go:linkname _sqlite3WhereGetMask goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3WhereGetMask
func _sqlite3WhereGetMask(tls *libc.TLS, pMaskSet uintptr, iCursor int32) (r TBitmask)

//go:linkname _sqlite3WhereExprUsageNN goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3WhereExprUsageNN
func _sqlite3WhereExprUsageNN(tls *libc.TLS, pMaskSet uintptr, p uintptr) (r TBitmask)

//go:linkname _exprSelectUsage goforj.dev/sqlite/internal/engine/sqlinit._exprSelectUsage
func _exprSelectUsage(tls *libc.TLS, pMaskSet uintptr, pS uintptr) (r TBitmask)

//go:linkname _sqlite3WhereExprUsage goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3WhereExprUsage
func _sqlite3WhereExprUsage(tls *libc.TLS, pMaskSet uintptr, p uintptr) (r TBitmask)

//go:linkname _sqlite3ExprIfFalse goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ExprIfFalse
func _sqlite3ExprIfFalse(tls *libc.TLS, pParse uintptr, pExpr uintptr, dest int32, jumpIfNull int32)

//go:linkname _sqlite3ExprCodeExprList goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3ExprCodeExprList
func _sqlite3ExprCodeExprList(tls *libc.TLS, pParse uintptr, pList uintptr, target int32, srcReg int32, flags Tu8) (r int32)

//go:linkname _codeDistinct goforj.dev/sqlite/internal/engine/sqlpart9._codeDistinct
func _codeDistinct(tls *libc.TLS, pParse uintptr, eTnctType int32, iTab int32, addrRepeat int32, pEList uintptr, regElem int32) (r int32)

//go:linkname _sqlite3ExprCollSeq goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3ExprCollSeq
func _sqlite3ExprCollSeq(tls *libc.TLS, pParse uintptr, pExpr uintptr) (r uintptr)

//go:linkname _sqlite3VdbeAppendP4 goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3VdbeAppendP4
func _sqlite3VdbeAppendP4(tls *libc.TLS, p uintptr, pP4 uintptr, n int32)

//go:linkname _sqlite3ExprCode goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3ExprCode
func _sqlite3ExprCode(tls *libc.TLS, pParse uintptr, pExpr uintptr, target int32)

//go:linkname _sqlite3VdbeJumpHereOrPopInst goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3VdbeJumpHereOrPopInst
func _sqlite3VdbeJumpHereOrPopInst(tls *libc.TLS, p uintptr, addr int32)

//go:linkname _sqlite3BinaryCompareCollSeq goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3BinaryCompareCollSeq
func _sqlite3BinaryCompareCollSeq(tls *libc.TLS, pParse uintptr, pLeft uintptr, pRight uintptr) (r uintptr)

//go:linkname _sqlite3BeginWriteOperation goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3BeginWriteOperation
func _sqlite3BeginWriteOperation(tls *libc.TLS, pParse uintptr, setStatement int32, iDb int32)

//go:linkname _openStatTable goforj.dev/sqlite/internal/engine/sqlinit._openStatTable
func _openStatTable(tls *libc.TLS, pParse uintptr, iDb int32, iStatCur int32, zWhere uintptr, zWhereType uintptr)

//go:linkname _sqlite3FirstAvailableRegister goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3FirstAvailableRegister
func _sqlite3FirstAvailableRegister(tls *libc.TLS, pParse uintptr, iMin int32) (r int32)

//go:linkname _loadAnalysis goforj.dev/sqlite/internal/engine/sqlpart10._loadAnalysis
func _loadAnalysis(tls *libc.TLS, pParse uintptr, iDb int32)

//go:linkname callback_sqlite3ExprDeleteGeneric goforj.dev/sqlite/internal/engine/sqlpart7.callback_sqlite3ExprDeleteGeneric
func callback_sqlite3ExprDeleteGeneric() func(tls *libc.TLS, db uintptr, p uintptr)

//go:linkname callback_sqlite3ExprListDeleteGeneric goforj.dev/sqlite/internal/engine/sqlpart7.callback_sqlite3ExprListDeleteGeneric
func callback_sqlite3ExprListDeleteGeneric() func(tls *libc.TLS, db uintptr, pList uintptr)

//go:linkname callback_sqlite3SelectDeleteGeneric goforj.dev/sqlite/internal/engine/sqlpart7.callback_sqlite3SelectDeleteGeneric
func callback_sqlite3SelectDeleteGeneric() func(tls *libc.TLS, db uintptr, p uintptr)

var mutexMethods = Sqlite3_mutex_methods{FxMutexInit: *(*uintptr)(unsafe.Pointer(&struct{ f func(*libc.TLS) int32 }{mutexInit})), FxMutexEnd: *(*uintptr)(unsafe.Pointer(&struct{ f func(*libc.TLS) int32 }{mutexEnd})), FxMutexAlloc: *(*uintptr)(unsafe.Pointer(&struct {
	f func(*libc.TLS, int32) uintptr
}{mutexAlloc})), FxMutexFree: *(*uintptr)(unsafe.Pointer(&struct{ f func(*libc.TLS, uintptr) }{mutexFree})), FxMutexEnter: *(*uintptr)(unsafe.Pointer(&struct{ f func(*libc.TLS, uintptr) }{mutexEnter})), FxMutexTry: *(*uintptr)(unsafe.Pointer(&struct {
	f func(*libc.TLS, uintptr) int32
}{mutexTry})), FxMutexLeave: *(*uintptr)(unsafe.Pointer(&struct{ f func(*libc.TLS, uintptr) }{mutexLeave})), FxMutexHeld: *(*uintptr)(unsafe.Pointer(&struct {
	f func(*libc.TLS, uintptr) int32
}{mutexHeld})), FxMutexNotheld: *(*uintptr)(unsafe.Pointer(&struct {
	f func(*libc.TLS, uintptr) int32
}{mutexNotheld}))}

var mutexApp10 mutex

var mutexApp20 mutex

var mutexApp30 mutex

var mutexLRU0 mutex

var mutexMaster0 mutex

var mutexMem0 mutex

var mutexOpen0 mutex

var mutexPMem0 mutex

var mutexPRNG0 mutex

var mutexVFS10 mutex

var mutexVFS20 mutex

var mutexVFS30 mutex

var mutexApp1 = uintptr(unsafe.Pointer(&mutexApp10))

var mutexApp2 = uintptr(unsafe.Pointer(&mutexApp20))

var mutexApp3 = uintptr(unsafe.Pointer(&mutexApp30))

var mutexLRU = uintptr(unsafe.Pointer(&mutexLRU0))

var mutexMaster = uintptr(unsafe.Pointer(&mutexMaster0))

var mutexMem = uintptr(unsafe.Pointer(&mutexMem0))

var mutexOpen = uintptr(unsafe.Pointer(&mutexOpen0))

var mutexPMem = uintptr(unsafe.Pointer(&mutexPMem0))

var mutexPRNG = uintptr(unsafe.Pointer(&mutexPRNG0))

var mutexVFS1 = uintptr(unsafe.Pointer(&mutexVFS10))

var mutexVFS2 = uintptr(unsafe.Pointer(&mutexVFS20))

var mutexVFS3 = uintptr(unsafe.Pointer(&mutexVFS30))

type mutex struct {
	sync.Mutex
	cnt       int32
	id        int32
	recursive bool
}

func mutexInit(tls *libc.TLS) int32 {
	return SQLITE_OK
}

func mutexEnd(tls *libc.TLS) int32 {
	return SQLITE_OK
}

func mutexAlloc(tls *libc.TLS, typ int32) (r uintptr) {
	switch typ {
	case SQLITE_MUTEX_FAST:
		r = libc.Xcalloc(tls, 1, types.Size_t(unsafe.Sizeof(mutex{})))
		return r
	case SQLITE_MUTEX_RECURSIVE:
		r = libc.Xcalloc(tls, 1, types.Size_t(unsafe.Sizeof(mutex{})))
		(*mutex)(unsafe.Pointer(r)).recursive = true
		return r
	case SQLITE_MUTEX_STATIC_MASTER:
		return mutexMaster
	case SQLITE_MUTEX_STATIC_MEM:
		return mutexMem
	case SQLITE_MUTEX_STATIC_OPEN:
		return mutexOpen
	case SQLITE_MUTEX_STATIC_PRNG:
		return mutexPRNG
	case SQLITE_MUTEX_STATIC_LRU:
		return mutexLRU
	case SQLITE_MUTEX_STATIC_PMEM:
		return mutexPMem
	case SQLITE_MUTEX_STATIC_APP1:
		return mutexApp1
	case SQLITE_MUTEX_STATIC_APP2:
		return mutexApp2
	case SQLITE_MUTEX_STATIC_APP3:
		return mutexApp3
	case SQLITE_MUTEX_STATIC_VFS1:
		return mutexVFS1
	case SQLITE_MUTEX_STATIC_VFS2:
		return mutexVFS2
	case SQLITE_MUTEX_STATIC_VFS3:
		return mutexVFS3
	default:
		return 0
	}
}

func mutexFree(tls *libc.TLS, m uintptr) {
	libc.Xfree(tls, m)
}

func mutexEnter(tls *libc.TLS, m uintptr) {
	if m == 0 {
		return
	}
	if !(*mutex)(unsafe.Pointer(m)).recursive {
		(*mutex)(unsafe.Pointer(m)).Lock()
		atomic.StoreInt32(&(*mutex)(unsafe.Pointer(m)).id, tls.ID)
		return
	}
	if atomic.LoadInt32(&(*mutex)(unsafe.Pointer(m)).id) == tls.ID {
		(*mutex)(unsafe.Pointer(m)).cnt++
		return
	}
	(*mutex)(unsafe.Pointer(m)).Lock()
	atomic.StoreInt32(&(*mutex)(unsafe.Pointer(m)).id, tls.ID)
	(*mutex)(unsafe.Pointer(m)).cnt = 1
}

func mutexTry(tls *libc.TLS, m uintptr) int32 {
	if m == 0 {
		return SQLITE_OK
	}
	if !(*mutex)(unsafe.Pointer(m)).recursive {
		if (*mutex)(unsafe.Pointer(m)).TryLock() {
			atomic.StoreInt32(&(*mutex)(unsafe.Pointer(m)).id, tls.ID)
			return SQLITE_OK
		}
		return SQLITE_BUSY
	}
	if atomic.LoadInt32(&(*mutex)(unsafe.Pointer(m)).id) == tls.ID {
		(*mutex)(unsafe.Pointer(m)).cnt++
		return SQLITE_OK
	}
	if (*mutex)(unsafe.Pointer(m)).TryLock() {
		atomic.StoreInt32(&(*mutex)(unsafe.Pointer(m)).id, tls.ID)
		(*mutex)(unsafe.Pointer(m)).cnt = 1
		return SQLITE_OK
	}
	return SQLITE_BUSY
}

func mutexLeave(tls *libc.TLS, m uintptr) {
	if m == 0 {
		return
	}
	if !(*mutex)(unsafe.Pointer(m)).recursive {
		atomic.StoreInt32(&(*mutex)(unsafe.Pointer(m)).id, 0)
		(*mutex)(unsafe.Pointer(m)).Unlock()
		return
	}
	(*mutex)(unsafe.Pointer(m)).cnt--
	if (*mutex)(unsafe.Pointer(m)).cnt == 0 {
		atomic.StoreInt32(&(*mutex)(unsafe.Pointer(m)).id, 0)
		(*mutex)(unsafe.Pointer(m)).Unlock()
	}
}

func mutexHeld(tls *libc.TLS, m uintptr) int32 {
	if m == 0 {
		return 1
	}
	return libc.Bool32(atomic.LoadInt32(&(*mutex)(unsafe.Pointer(m)).id) == tls.ID)
}

func mutexNotheld(tls *libc.TLS, m uintptr) int32 {
	if m == 0 {
		return 1
	}
	return libc.Bool32(atomic.LoadInt32(&(*mutex)(unsafe.Pointer(m)).id) != tls.ID)
}

type sehFaultAddr interface{ Addr() uintptr }

type sehInjected struct{}

var sehFaultSim atomic.Int32

func _modernc_seh_inject(tls *libc.TLS, pWal uintptr) {
	if sehFaultSim.Load() <= 0 {
		return
	}
	if sehFaultSim.Add(-1) == 0 {
		panic(sehInjected{})
	}
}

func sehCaught(pWal uintptr, e any) (addr uintptr, ok bool) {
	switch x := e.(type) {
	case sehInjected:
		return 0, true
	case sehFaultAddr:
		addr = x.Addr()
		return addr, sehInWalIndex(pWal, addr)
	}
	return 0, false
}

var sehLogFmt struct {
	once sync.Once
	z    uintptr
}

func sehLog(tls *libc.TLS, addr uintptr) {
	sehLogFmt.once.Do(func() {
		sehLogFmt.z, _ = libc.CString("SEH emulation: memory fault at %p in the wal-index mapping, returning SQLITE_IOERR_IN_PAGE")
	})
	if sehLogFmt.z == 0 {
		return
	}
	va := libc.NewVaList(addr)
	Xsqlite3_log(tls, SQLITE_IOERR_IN_PAGE, sehLogFmt.z, va)
	libc.Xfree(tls, va)
}

const BTREE_APPLICATION_ID = 8

const BTREE_DATA_VERSION = 15

const BTREE_DEFAULT_CACHE_SIZE = 3

const BTREE_INCR_VACUUM = 7

const BTREE_LARGEST_ROOT_PAGE = 4

const BTREE_SCHEMA_VERSION = 1

const BTREE_TEXT_ENCODING = 5

const BTREE_USER_VERSION = 6

const EP_Commuted = 1024

const JEDIT_AINS = 5

const JEDIT_INS = 3

const JEDIT_SET = 4

const JSONB_ARRAY = 11

const JSONB_FLOAT = 5

const JSONB_OBJECT = 12

const JT_INNER = 1

const JT_NATURAL = 4

const JT_OUTER = 32

const LOOKASIDE_SMALL = 128

const MEM_Agg = 32768

const MEM_Blob = 16

const MEM_Int = 4

const MEM_Null = 1

const MEM_Real = 8

const NO_LOCK = 0

const OE_Abort = 2

const OE_None = 0

const OPFLAG_APPEND = 8

const OP_AddImm = 87

const OP_AggStep = 163

const OP_Cast = 89

const OP_Close = 123

const OP_CollSeq = 86

const OP_Column = 95

const OP_Copy = 81

const OP_Count = 99

const OP_Ge = 58

const OP_GetSubtype = 182

const OP_Goto = 9

const OP_Gt = 55

const OP_Halt = 71

const OP_IdxGE = 45

const OP_IdxGT = 41

const OP_IdxInsert = 139

const OP_IdxLE = 40

const OP_IdxLT = 42

const OP_IdxRowid = 143

const OP_If = 16

const OP_IfNot = 17

const OP_IfNotZero = 61

const OP_IfPos = 60

const OP_Insert = 129

const OP_Integer = 72

const OP_IsNull = 51

const OP_Last = 31

const OP_MakeRecord = 98

const OP_Ne = 53

const OP_NewRowid = 128

const OP_Next = 39

const OP_Noop = 188

const OP_NotExists = 30

const OP_NotFound = 27

const OP_NotNull = 52

const OP_Null = 76

const OP_OpenRead = 113

const OP_Prev = 38

const OP_ReadCookie = 100

const OP_ResultRow = 85

const OP_Rewind = 35

const OP_Rowid = 136

const OP_SeekGE = 23

const OP_SeekGT = 24

const OP_SeekLE = 22

const OP_SeekLT = 21

const OP_Sequence = 127

const OP_SetCookie = 101

const OP_String8 = 118

const OP_Subtract = 108

const OP_TableLock = 170

const OP_Transaction = 2

const PARSE_MODE_NORMAL = 0

const PENDING_LOCK = 3

const PragFlg_NeedSchema = 1

const PragFlg_NoColumns = 2

const PragFlg_NoColumns1 = 4

const PragFlg_Result0 = 16

const PragTyp_ANALYSIS_LIMIT = 1

const PragTyp_AUTO_VACUUM = 3

const PragTyp_BUSY_TIMEOUT = 5

const PragTyp_CACHE_SIZE = 6

const PragTyp_CACHE_SPILL = 7

const PragTyp_CASE_SENSITIVE_LIKE = 8

const PragTyp_COLLATION_LIST = 9

const PragTyp_COMPILE_OPTIONS = 10

const PragTyp_DATABASE_LIST = 12

const PragTyp_DEFAULT_CACHE_SIZE = 13

const PragTyp_ENCODING = 14

const PragTyp_FLAG = 4

const PragTyp_FOREIGN_KEY_CHECK = 15

const PragTyp_FOREIGN_KEY_LIST = 16

const PragTyp_FUNCTION_LIST = 17

const PragTyp_HARD_HEAP_LIMIT = 18

const PragTyp_HEADER_VALUE = 2

const PragTyp_INCREMENTAL_VACUUM = 19

const PragTyp_INDEX_INFO = 20

const PragTyp_INDEX_LIST = 21

const PragTyp_INTEGRITY_CHECK = 22

const PragTyp_JOURNAL_MODE = 23

const PragTyp_JOURNAL_SIZE_LIMIT = 24

const PragTyp_LOCKING_MODE = 26

const PragTyp_LOCK_PROXY_FILE = 25

const PragTyp_MMAP_SIZE = 28

const PragTyp_MODULE_LIST = 29

const PragTyp_OPTIMIZE = 30

const PragTyp_PAGE_COUNT = 27

const PragTyp_PAGE_SIZE = 31

const PragTyp_PRAGMA_LIST = 32

const PragTyp_SECURE_DELETE = 33

const PragTyp_SHRINK_MEMORY = 34

const PragTyp_SOFT_HEAP_LIMIT = 35

const PragTyp_SYNCHRONOUS = 36

const PragTyp_TABLE_INFO = 37

const PragTyp_TABLE_LIST = 38

const PragTyp_TEMP_STORE = 39

const PragTyp_TEMP_STORE_DIRECTORY = 40

const PragTyp_THREADS = 41

const PragTyp_WAL_AUTOCHECKPOINT = 42

const PragTyp_WAL_CHECKPOINT = 43

const SESSIONS_STRM_CHUNK_SIZE = 1024

const SF_Aggregate = 8

const SHARED_LOCK = 1

const SHARED_SIZE = 510

const SQLITE_ABORT = 4

const SQLITE_AFF_BLOB = 65

const SQLITE_AFF_INTEGER = 68

const SQLITE_AFF_NUMERIC = 67

const SQLITE_AFF_REAL = 69

const SQLITE_AFF_TEXT = 66

const SQLITE_ALLOW_COVERING_INDEX_SCAN = 1

const SQLITE_ANALYZE = 28

const SQLITE_ANY = 5

const SQLITE_AUTH = 23

const SQLITE_AutoIndex = 32768

const SQLITE_BUSY = 5

const SQLITE_CANTOPEN = 14

const SQLITE_CONFIG_COVERING_INDEX_SCAN = 20

const SQLITE_CONFIG_GETMALLOC = 5

const SQLITE_CONFIG_GETMUTEX = 11

const SQLITE_CONFIG_GETPCACHE = 15

const SQLITE_CONFIG_GETPCACHE2 = 19

const SQLITE_CONFIG_LOG = 16

const SQLITE_CONFIG_LOOKASIDE = 13

const SQLITE_CONFIG_MALLOC = 4

const SQLITE_CONFIG_MEMDB_MAXSIZE = 29

const SQLITE_CONFIG_MEMSTATUS = 9

const SQLITE_CONFIG_MMAP_SIZE = 22

const SQLITE_CONFIG_MULTITHREAD = 2

const SQLITE_CONFIG_MUTEX = 10

const SQLITE_CONFIG_PAGECACHE = 7

const SQLITE_CONFIG_PCACHE = 14

const SQLITE_CONFIG_PCACHE2 = 18

const SQLITE_CONFIG_PCACHE_HDRSZ = 24

const SQLITE_CONFIG_PMASZ = 25

const SQLITE_CONFIG_ROWID_IN_VIEW = 30

const SQLITE_CONFIG_SERIALIZED = 3

const SQLITE_CONFIG_SINGLETHREAD = 1

const SQLITE_CONFIG_SMALL_MALLOC = 27

const SQLITE_CONFIG_STMTJRNL_SPILL = 26

const SQLITE_CONFIG_URI = 17

const SQLITE_CONSTRAINT = 19

const SQLITE_CORRUPT = 11

const SQLITE_CREATE_TABLE = 2

const SQLITE_CREATE_TEMP_TABLE = 4

const SQLITE_CREATE_TEMP_VIEW = 6

const SQLITE_CREATE_VIEW = 8

const SQLITE_CellSizeCk = 2097152

const SQLITE_CkptFullFSync = 16

const SQLITE_DBCONFIG_DEFENSIVE = 1010

const SQLITE_DBCONFIG_DQS_DDL = 1014

const SQLITE_DBCONFIG_DQS_DML = 1013

const SQLITE_DBCONFIG_ENABLE_ATTACH_CREATE = 1020

const SQLITE_DBCONFIG_ENABLE_ATTACH_WRITE = 1021

const SQLITE_DBCONFIG_ENABLE_COMMENTS = 1022

const SQLITE_DBCONFIG_ENABLE_FKEY = 1002

const SQLITE_DBCONFIG_ENABLE_FTS3_TOKENIZER = 1004

const SQLITE_DBCONFIG_ENABLE_LOAD_EXTENSION = 1005

const SQLITE_DBCONFIG_ENABLE_QPSG = 1007

const SQLITE_DBCONFIG_ENABLE_TRIGGER = 1003

const SQLITE_DBCONFIG_ENABLE_VIEW = 1015

const SQLITE_DBCONFIG_LEGACY_ALTER_TABLE = 1012

const SQLITE_DBCONFIG_LEGACY_FILE_FORMAT = 1016

const SQLITE_DBCONFIG_NO_CKPT_ON_CLOSE = 1006

const SQLITE_DBCONFIG_RESET_DATABASE = 1009

const SQLITE_DBCONFIG_REVERSE_SCANORDER = 1019

const SQLITE_DBCONFIG_STMT_SCANSTATUS = 1018

const SQLITE_DBCONFIG_TRIGGER_EQP = 1008

const SQLITE_DBCONFIG_TRUSTED_SCHEMA = 1017

const SQLITE_DBCONFIG_WRITABLE_SCHEMA = 1011

const SQLITE_DEFAULT_MMAP_SIZE = 0

const SQLITE_DEFAULT_PCACHE_INITSZ = 20

const SQLITE_DEFAULT_SORTERREF_SIZE = 2147483647

const SQLITE_DENY = 1

const SQLITE_Defensive = 268435456

const SQLITE_DeferFKs = 524288

const SQLITE_DqsDDL = 536870912

const SQLITE_DqsDML = 1073741824

const SQLITE_ECEL_DUP = 1

const SQLITE_ERROR = 1

const SQLITE_EnableQPSG = 8388608

const SQLITE_EnableTrigger = 262144

const SQLITE_EnableView = 2147483648

const SQLITE_FAIL = 3

const SQLITE_FP_PRECISION_LIMIT = 100000000

const SQLITE_ForeignKeys = 16384

const SQLITE_Fts3Tokenizer = 4194304

const SQLITE_FullColNames = 4

const SQLITE_FullFSync = 8

const SQLITE_IGNORE = 2

const SQLITE_INDEX_CONSTRAINT_GLOB = 66

const SQLITE_INDEX_CONSTRAINT_LIKE = 65

const SQLITE_INDEX_CONSTRAINT_MATCH = 64

const SQLITE_INDEX_CONSTRAINT_REGEXP = 67

const SQLITE_INDEX_SCAN_HEX = 2

const SQLITE_IOERR_IN_PAGE = 8714

const SQLITE_IgnoreChecks = 512

const SQLITE_JUMPIFNULL = 16

const SQLITE_LegacyAlter = 67108864

const SQLITE_LegacyFileFmt = 2

const SQLITE_LoadExtension = 65536

const SQLITE_MAX_ATTACHED = 10

const SQLITE_MAX_COLUMN = 2000

const SQLITE_MAX_COMPOUND_SELECT = 500

const SQLITE_MAX_EXPR_DEPTH = 1000

const SQLITE_MAX_FUNCTION_ARG = 1000

const SQLITE_MAX_LENGTH = 1000000000

const SQLITE_MAX_LIKE_PATTERN_LENGTH = 50000

const SQLITE_MAX_PARSER_DEPTH = 2500

const SQLITE_MAX_SCHEMA = 10000000

const SQLITE_MAX_SQL_LENGTH = 1000000000

const SQLITE_MAX_TRIGGER_DEPTH = 1000

const SQLITE_MAX_TRIGGER_STEPS = 65000

const SQLITE_MAX_VARIABLE_NUMBER = 32766

const SQLITE_MAX_VDBE_OP = 250000000

const SQLITE_MAX_WORKER_THREADS = 8

const SQLITE_MEMDB_DEFAULT_MAXSIZE = 1073741824

const SQLITE_MISUSE = 21

const SQLITE_MUTEX_FAST = 0

const SQLITE_MUTEX_RECURSIVE = 1

const SQLITE_MUTEX_STATIC_APP1 = 8

const SQLITE_MUTEX_STATIC_APP2 = 9

const SQLITE_MUTEX_STATIC_APP3 = 10

const SQLITE_MUTEX_STATIC_LRU = 6

const SQLITE_MUTEX_STATIC_MAIN = 2

const SQLITE_MUTEX_STATIC_MASTER = 2

const SQLITE_MUTEX_STATIC_MEM = 3

const SQLITE_MUTEX_STATIC_OPEN = 4

const SQLITE_MUTEX_STATIC_PMEM = 7

const SQLITE_MUTEX_STATIC_PRNG = 5

const SQLITE_MUTEX_STATIC_VFS1 = 11

const SQLITE_MUTEX_STATIC_VFS2 = 12

const SQLITE_MUTEX_STATIC_VFS3 = 13

const SQLITE_NOMEM = 7

const SQLITE_NULLEQ = 128

const SQLITE_NoCkptOnClose = 2048

const SQLITE_NullCallback = 256

const SQLITE_OK = 0

const SQLITE_OPEN_MEMORY = 128

const SQLITE_OPEN_PRIVATECACHE = 262144

const SQLITE_OPEN_READONLY = 1

const SQLITE_OPEN_READWRITE = 2

const SQLITE_OPEN_SHAREDCACHE = 131072

const SQLITE_PRINTF_INTERNAL = 1

const SQLITE_PRINT_BUF_SIZE = 70

const SQLITE_QueryOnly = 1048576

const SQLITE_REPLACE = 5

const SQLITE_ROLLBACK = 1

const SQLITE_RecTriggers = 8192

const SQLITE_ResetDatabase = 33554432

const SQLITE_ReverseOrder = 4096

const SQLITE_SORTER_PMASZ = 250

const SQLITE_STATUS_MALLOC_COUNT = 9

const SQLITE_STATUS_MALLOC_SIZE = 5

const SQLITE_STATUS_MEMORY_USED = 0

const SQLITE_STATUS_PAGECACHE_OVERFLOW = 2

const SQLITE_STATUS_PAGECACHE_USED = 1

const SQLITE_SYNC_FULL = 3

const SQLITE_SYNC_NORMAL = 2

const SQLITE_ShortColNames = 64

const SQLITE_StmtScanStatus = 1024

const SQLITE_TOOBIG = 18

const SQLITE_TriggerEQP = 16777216

const SQLITE_TrustedSchema = 128

const SQLITE_U64_DIGITS = 20

const SQLITE_UTF16 = 4

const SQLITE_UTF16BE = 3

const SQLITE_UTF16LE = 2

const SQLITE_UTF8 = 1

const STAT_GET_NDLT = 4

const STAT_GET_NEQ = 2

const STAT_GET_NLT = 3

const STAT_GET_ROWID = 1

const STAT_GET_STAT1 = 0

type Sqlite3_mutex_methods = sqlite3_mutex_methods

type TAggInfo = struct {
	FdirectMode     Tu8
	FuseSortingIdx  Tu8
	FnSortingColumn Tu32
	FsortingIdx     int32
	FsortingIdxPTab int32
	FiFirstReg      int32
	FpGroupBy       uintptr
	FaCol           uintptr
	FnColumn        int32
	FnAccumulator   int32
	FaFunc          uintptr
	FnFunc          int32
	FselId          Tu32
}

type TAggInfo_col = struct {
	FpTab          uintptr
	FpCExpr        uintptr
	FiTable        int32
	FiColumn       int32
	FiSorterColumn int32
}

type TAggInfo_func = struct {
	FpFExpr      uintptr
	FpFunc       uintptr
	FiDistinct   int32
	FiDistAddr   int32
	FiOBTab      int32
	FbOBPayload  Tu8
	FbOBUnique   Tu8
	FbUseSubtype Tu8
}

type TBenignMallocHooks = struct {
	FxBenignBegin uintptr
	FxBenignEnd   uintptr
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

type TFuncDefHash = struct{ Fa [23]uintptr }

type TFuncDestructor = struct {
	FnRef      int32
	FxDestroy  uintptr
	FpUserData uintptr
}

type TGeoCoord = float32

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

type TIdList_item = struct{ FzName uintptr }

const TK_AND = 44

const TK_CREATE = 17

const TK_GE = 58

const TK_INTEGER = 156

const TK_LE = 56

const TK_PLUS = 107

const TK_SELECT = 139

const TK_TABLE = 16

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

type TMemFS = struct {
	FnMemStore  int32
	FapMemStore uintptr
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

type TOp = struct {
	Fopcode Tu8
	Fp4type int8
	Fp5     Tu16
	Fp1     int32
	Fp2     int32
	Fp3     int32
	Fp4     Tp4union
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

type TPrintfArguments = struct {
	FnArg  int32
	FnUsed int32
	FapArg uintptr
}

type TSelect = struct {
	Fop         Tu8
	FnSelectRow TLogEst
	FselFlags   Tu32
	FiLimit     int32
	FiOffset    int32
	FselId      Tu32
	FpEList     uintptr
	FpSrc       uintptr
	FpWhere     uintptr
	FpGroupBy   uintptr
	FpHaving    uintptr
	FpOrderBy   uintptr
	FpPrior     uintptr
	FpNext      uintptr
	FpLimit     uintptr
	FpWith      uintptr
	FpWin       uintptr
	FpWinDefn   uintptr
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

type TSubquery = struct {
	FpSelect     uintptr
	FaddrFillSub int32
	FregReturn   int32
	FregResult   int32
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

type TVdbeOp = struct {
	Fopcode Tu8
	Fp4type int8
	Fp5     Tu16
	Fp1     int32
	Fp2     int32
	Fp3     int32
	Fp4     Tp4union
}

type TVdbeOpList = struct {
	Fopcode Tu8
	Fp1     int8
	Fp2     int8
	Fp3     int8
}

type TWalker = struct {
	FpParse           uintptr
	FxExprCallback    uintptr
	FxSelectCallback  uintptr
	FxSelectCallback2 uintptr
	FwalkerDepth      int32
	FeCode            Tu16
	FmWFlags          Tu16
	Fu                struct {
		Fn           [0]int32
		FiCur        [0]int32
		Fsz          [0]int32
		FpSrcList    [0]uintptr
		FpCCurHint   [0]uintptr
		FpRefSrcList [0]uintptr
		FaiCol       [0]uintptr
		FpIdxCover   [0]uintptr
		FpGroupBy    [0]uintptr
		FpSelect     [0]uintptr
		FpRewrite    [0]uintptr
		FpConst      [0]uintptr
		FpRename     [0]uintptr
		FpTab        [0]uintptr
		FpCovIdxCk   [0]uintptr
		FpSrcItem    [0]uintptr
		FpFix        [0]uintptr
		FaMem        [0]uintptr
		FpCheckOnCtx [0]uintptr
		FpNC         uintptr
	}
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

type TcompareInfo = struct {
	FmatchAll Tu8
	FmatchOne Tu8
	FmatchSet Tu8
	FnoCase   Tu8
}

type TetByte = uint8

type Ti16 = int16

type Ti64 = int64

type Ti8 = int8

type Toff_t = int64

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

type Tsqlite3PrngType = struct {
	Fs   [16]Tu32
	Fout [64]Tu8
	Fn   Tu8
}

type Tsqlite3StatType = struct {
	FnowValue [10]Tsqlite3StatValueType
	FmxValue  [10]Tsqlite3StatValueType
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

type Tsqlite3_str = struct {
	Fdb          uintptr
	FzText       uintptr
	FnAlloc      Tu32
	FmxAlloc     Tu32
	FnChar       Tu32
	FaccError    Tu8
	FprintfFlags Tu8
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

type Tsqlite3_xauth = uintptr

type Tsqlite_int64 = int64

type Tsqlite_uint64 = uint64

type TtRowcnt = uint64

type Tu16 = uint16

type Tu32 = uint32

type Tu64 = uint64

type Tu8 = uint8

type Tva_list = uintptr

type TyDbMask = uint32

type TynVar = int16

const WRC_Continue = 0

func Xsqlite3_context_db_handle(tls *libc.TLS, p uintptr) (r uintptr) {
	return (*TMem)(unsafe.Pointer((*Tsqlite3_context)(unsafe.Pointer(p)).FpOut)).Fdb
}

func Xsqlite3_free(tls *libc.TLS, p uintptr) {
	if p == 0 {
		return
	}
	if _sqlite3Config.FbMemstat != 0 {
		Xsqlite3_mutex_enter(tls, _mem0.Fmutex)
		_sqlite3StatusDown(tls, SQLITE_STATUS_MEMORY_USED, _sqlite3MallocSize(tls, p))
		_sqlite3StatusDown(tls, int32(SQLITE_STATUS_MALLOC_COUNT), int32(1))
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{_sqlite3Config.Fm.FxFree})))(tls, p)
		Xsqlite3_mutex_leave(tls, _mem0.Fmutex)
	} else {
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{_sqlite3Config.Fm.FxFree})))(tls, p)
	}
}

func Xsqlite3_log(tls *libc.TLS, iErrCode int32, zFormat uintptr, va uintptr) {
	var ap Tva_list
	if _sqlite3Config.FxLog != 0 {
		ap = va
		_renderLogMsg(tls, iErrCode, zFormat, ap)
	}
}

func Xsqlite3_malloc64(tls *libc.TLS, n Tsqlite3_uint64) (r uintptr) {
	if Xsqlite3_initialize(tls) != 0 {
		return uintptr(0)
	}
	return _sqlite3Malloc(tls, n)
}

func Xsqlite3_mprintf(tls *libc.TLS, zFormat uintptr, va uintptr) (r uintptr) {
	var ap Tva_list
	var z uintptr
	if Xsqlite3_initialize(tls) != 0 {
		return uintptr(0)
	}
	ap = va
	z = Xsqlite3_vmprintf(tls, zFormat, ap)
	return z
}

func Xsqlite3_mutex_enter(tls *libc.TLS, p uintptr) {
	if p != 0 {
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{_sqlite3Config.Fmutex.FxMutexEnter})))(tls, p)
	}
}

func Xsqlite3_mutex_free(tls *libc.TLS, p uintptr) {
	if p != 0 {
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{_sqlite3Config.Fmutex.FxMutexFree})))(tls, p)
	}
}

func Xsqlite3_mutex_leave(tls *libc.TLS, p uintptr) {
	if p != 0 {
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{_sqlite3Config.Fmutex.FxMutexLeave})))(tls, p)
	}
}

func Xsqlite3_realloc64(tls *libc.TLS, pOld uintptr, n Tsqlite3_uint64) (r uintptr) {
	if Xsqlite3_initialize(tls) != 0 {
		return uintptr(0)
	}
	return _sqlite3Realloc(tls, pOld, n)
}

func Xsqlite3_release_memory(tls *libc.TLS, n int32) (r int32) {
	return _sqlite3PcacheReleaseMemory(tls, n)
}

func Xsqlite3_result_blob(tls *libc.TLS, pCtx uintptr, z uintptr, n int32, __ccgo_fp_xDel uintptr) {
	_setResultStrOrError(tls, pCtx, z, n, uint8(0), __ccgo_fp_xDel)
}

func Xsqlite3_result_double(tls *libc.TLS, pCtx uintptr, rVal float64) {
	_sqlite3VdbeMemSetDouble(tls, (*Tsqlite3_context)(unsafe.Pointer(pCtx)).FpOut, rVal)
}

func Xsqlite3_result_error_nomem(tls *libc.TLS, pCtx uintptr) {
	_sqlite3VdbeMemSetNull(tls, (*Tsqlite3_context)(unsafe.Pointer(pCtx)).FpOut)
	(*Tsqlite3_context)(unsafe.Pointer(pCtx)).FisError = int32(SQLITE_NOMEM)
	_sqlite3OomFault(tls, (*TMem)(unsafe.Pointer((*Tsqlite3_context)(unsafe.Pointer(pCtx)).FpOut)).Fdb)
}

func Xsqlite3_result_int(tls *libc.TLS, pCtx uintptr, iVal int32) {
	_sqlite3VdbeMemSetInt64(tls, (*Tsqlite3_context)(unsafe.Pointer(pCtx)).FpOut, int64(iVal))
}

func Xsqlite3_result_int64(tls *libc.TLS, pCtx uintptr, iVal Ti64) {
	_sqlite3VdbeMemSetInt64(tls, (*Tsqlite3_context)(unsafe.Pointer(pCtx)).FpOut, iVal)
}

func Xsqlite3_str_appendall(tls *libc.TLS, p uintptr, z uintptr) {
	Xsqlite3_str_append(tls, p, z, _sqlite3Strlen30(tls, z))
}

func Xsqlite3_str_appendf(tls *libc.TLS, p uintptr, zFormat uintptr, va uintptr) {
	var ap Tva_list
	ap = va
	Xsqlite3_str_vappendf(tls, p, zFormat, ap)
}

func Xsqlite3_stricmp(tls *libc.TLS, zLeft uintptr, zRight uintptr) (r int32) {
	var v1 int32
	if zLeft == 0 {
		if zRight != 0 {
			v1 = -int32(1)
		} else {
			v1 = 0
		}
		return v1
	} else {
		if zRight == 0 {
			return int32(1)
		}
	}
	return _sqlite3StrICmp(tls, zLeft, zRight)
}

func Xsqlite3_user_data(tls *libc.TLS, p uintptr) (r uintptr) {
	return (*TFuncDef)(unsafe.Pointer((*Tsqlite3_context)(unsafe.Pointer(p)).FpFunc)).FpUserData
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

func Xsqlite3_vfs_find(tls *libc.TLS, zVfs uintptr) (r uintptr) {
	var mutex, pVfs uintptr
	var rc int32
	pVfs = uintptr(0)
	rc = Xsqlite3_initialize(tls)
	if rc != 0 {
		return uintptr(0)
	}
	mutex = _sqlite3MutexAlloc(tls, int32(SQLITE_MUTEX_STATIC_MAIN))
	Xsqlite3_mutex_enter(tls, mutex)
	pVfs = _vfsList
	for {
		if !(pVfs != 0) {
			break
		}
		if zVfs == 0 {
			break
		}
		if libc.Xstrcmp(tls, zVfs, (*Tsqlite3_vfs)(unsafe.Pointer(pVfs)).FzName) == 0 {
			break
		}
		goto _1
	_1:
		;
		pVfs = (*Tsqlite3_vfs)(unsafe.Pointer(pVfs)).FpNext
	}
	Xsqlite3_mutex_leave(tls, mutex)
	return pVfs
}

func Xsqlite3_vfs_register(tls *libc.TLS, pVfs uintptr, makeDflt int32) (r int32) {
	var mutex uintptr
	var rc int32
	rc = Xsqlite3_initialize(tls)
	if rc != 0 {
		return rc
	}
	mutex = _sqlite3MutexAlloc(tls, int32(SQLITE_MUTEX_STATIC_MAIN))
	Xsqlite3_mutex_enter(tls, mutex)
	_vfsUnlink(tls, pVfs)
	if makeDflt != 0 || _vfsList == 0 {
		(*Tsqlite3_vfs)(unsafe.Pointer(pVfs)).FpNext = _vfsList
		_vfsList = pVfs
	} else {
		(*Tsqlite3_vfs)(unsafe.Pointer(pVfs)).FpNext = (*Tsqlite3_vfs)(unsafe.Pointer(_vfsList)).FpNext
		(*Tsqlite3_vfs)(unsafe.Pointer(_vfsList)).FpNext = pVfs
	}
	Xsqlite3_mutex_leave(tls, mutex)
	return SQLITE_OK
}

var _E = int32(256)

var _E1 = int32(256)

var _MemJournalMethods = Tsqlite3_io_methods{FiVersion: int32(1)}

var _S1 = int32(1)

func __ccgo_fp(f interface{}) uintptr {
	type iface [2]uintptr
	return (*iface)(unsafe.Pointer(&f))[1]
}

var __ccgo_ts = (*reflect.StringHeader)(unsafe.Pointer(&__ccgo_ts1)).Data

var _a = [8]TLogEst{1: int16(2), 2: int16(3), 3: int16(5), 4: int16(6), 5: int16(7), 6: int16(8), 7: int16(9)}

var _aAsciiTokenChar = [128]uint8{48: uint8(1), 49: uint8(1), 50: uint8(1), 51: uint8(1), 52: uint8(1), 53: uint8(1), 54: uint8(1), 55: uint8(1), 56: uint8(1), 57: uint8(1), 65: uint8(1), 66: uint8(1), 67: uint8(1), 68: uint8(1), 69: uint8(1), 70: uint8(1), 71: uint8(1), 72: uint8(1), 73: uint8(1), 74: uint8(1), 75: uint8(1), 76: uint8(1), 77: uint8(1), 78: uint8(1), 79: uint8(1), 80: uint8(1), 81: uint8(1), 82: uint8(1), 83: uint8(1), 84: uint8(1), 85: uint8(1), 86: uint8(1), 87: uint8(1), 88: uint8(1), 89: uint8(1), 90: uint8(1), 97: uint8(1), 98: uint8(1), 99: uint8(1), 100: uint8(1), 101: uint8(1), 102: uint8(1), 103: uint8(1), 104: uint8(1), 105: uint8(1), 106: uint8(1), 107: uint8(1), 108: uint8(1), 109: uint8(1), 110: uint8(1), 111: uint8(1), 112: uint8(1), 113: uint8(1), 114: uint8(1), 115: uint8(1), 116: uint8(1), 117: uint8(1), 118: uint8(1), 119: uint8(1), 120: uint8(1), 121: uint8(1), 122: uint8(1)}

var _aCode = [4]Tu8{0: uint8(SQLITE_CREATE_TABLE), 1: uint8(SQLITE_CREATE_TEMP_TABLE), 2: uint8(SQLITE_CREATE_VIEW), 3: uint8(SQLITE_CREATE_TEMP_VIEW)}

var _aCopy = [10]uint8{0: uint8(BTREE_SCHEMA_VERSION), 1: uint8(1), 2: uint8(BTREE_DEFAULT_CACHE_SIZE), 4: uint8(BTREE_TEXT_ENCODING), 6: uint8(BTREE_USER_VERSION), 8: uint8(BTREE_APPLICATION_ID)}

var _aEditType = [3]Tu8{0: uint8(JEDIT_INS), 1: uint8(JEDIT_SET), 2: uint8(JEDIT_AINS)}

var _aEnc = [3]Tu8{0: uint8(SQLITE_UTF16BE), 1: uint8(SQLITE_UTF16LE), 2: uint8(SQLITE_UTF8)}

var _aEndOp = [4]Tu8{0: uint8(OP_IdxGE), 1: uint8(OP_IdxGT), 2: uint8(OP_IdxLE), 3: uint8(OP_IdxLT)}

var _aEntry = [163]struct {
	FiCode  uint16
	Fflags  uint8
	FnRange uint8
}{0: {FiCode: uint16(65), Fflags: uint8(14), FnRange: uint8(26)}, 1: {FiCode: uint16(181), Fflags: uint8(64), FnRange: uint8(1)}, 2: {FiCode: uint16(192), Fflags: uint8(14), FnRange: uint8(23)}, 3: {FiCode: uint16(216), Fflags: uint8(14), FnRange: uint8(7)}, 4: {FiCode: uint16(256), Fflags: uint8(1), FnRange: uint8(48)}, 5: {FiCode: uint16(306), Fflags: uint8(1), FnRange: uint8(6)}, 6: {FiCode: uint16(313), Fflags: uint8(1), FnRange: uint8(16)}, 7: {FiCode: uint16(330), Fflags: uint8(1), FnRange: uint8(46)}, 8: {FiCode: uint16(376), Fflags: uint8(116), FnRange: uint8(1)}, 9: {FiCode: uint16(377), Fflags: uint8(1), FnRange: uint8(6)}, 10: {FiCode: uint16(383), Fflags: uint8(104), FnRange: uint8(1)}, 11: {FiCode: uint16(385), Fflags: uint8(50), FnRange: uint8(1)}, 12: {FiCode: uint16(386), Fflags: uint8(1), FnRange: uint8(4)}, 13: {FiCode: uint16(390), Fflags: uint8(44), FnRange: uint8(1)}, 14: {FiCode: uint16(391), FnRange: uint8(1)}, 15: {FiCode: uint16(393), Fflags: uint8(42), FnRange: uint8(2)}, 16: {FiCode: uint16(395), FnRange: uint8(1)}, 17: {FiCode: uint16(398), Fflags: uint8(32), FnRange: uint8(1)}, 18: {FiCode: uint16(399), Fflags: uint8(38), FnRange: uint8(1)}, 19: {FiCode: uint16(400), Fflags: uint8(40), FnRange: uint8(1)}, 20: {FiCode: uint16(401), FnRange: uint8(1)}, 21: {FiCode: uint16(403), Fflags: uint8(42), FnRange: uint8(1)}, 22: {FiCode: uint16(404), Fflags: uint8(46), FnRange: uint8(1)}, 23: {FiCode: uint16(406), Fflags: uint8(52), FnRange: uint8(1)}, 24: {FiCode: uint16(407), Fflags: uint8(48), FnRange: uint8(1)}, 25: {FiCode: uint16(408), FnRange: uint8(1)}, 26: {FiCode: uint16(412), Fflags: uint8(52), FnRange: uint8(1)}, 27: {FiCode: uint16(413), Fflags: uint8(54), FnRange: uint8(1)}, 28: {FiCode: uint16(415), Fflags: uint8(56), FnRange: uint8(1)}, 29: {FiCode: uint16(416), Fflags: uint8(1), FnRange: uint8(6)}, 30: {FiCode: uint16(422), Fflags: uint8(60), FnRange: uint8(1)}, 31: {FiCode: uint16(423), FnRange: uint8(1)}, 32: {FiCode: uint16(425), Fflags: uint8(60), FnRange: uint8(1)}, 33: {FiCode: uint16(428), FnRange: uint8(1)}, 34: {FiCode: uint16(430), Fflags: uint8(60), FnRange: uint8(1)}, 35: {FiCode: uint16(431), FnRange: uint8(1)}, 36: {FiCode: uint16(433), Fflags: uint8(58), FnRange: uint8(2)}, 37: {FiCode: uint16(435), Fflags: uint8(1), FnRange: uint8(4)}, 38: {FiCode: uint16(439), Fflags: uint8(62), FnRange: uint8(1)}, 39: {FiCode: uint16(440), FnRange: uint8(1)}, 40: {FiCode: uint16(444), FnRange: uint8(1)}, 41: {FiCode: uint16(452), Fflags: uint8(2), FnRange: uint8(1)}, 42: {FiCode: uint16(453), FnRange: uint8(1)}, 43: {FiCode: uint16(455), Fflags: uint8(2), FnRange: uint8(1)}, 44: {FiCode: uint16(456), FnRange: uint8(1)}, 45: {FiCode: uint16(458), Fflags: uint8(2), FnRange: uint8(1)}, 46: {FiCode: uint16(459), Fflags: uint8(1), FnRange: uint8(18)}, 47: {FiCode: uint16(478), Fflags: uint8(1), FnRange: uint8(18)}, 48: {FiCode: uint16(497), Fflags: uint8(2), FnRange: uint8(1)}, 49: {FiCode: uint16(498), Fflags: uint8(1), FnRange: uint8(4)}, 50: {FiCode: uint16(502), Fflags: uint8(122), FnRange: uint8(1)}, 51: {FiCode: uint16(503), Fflags: uint8(134), FnRange: uint8(1)}, 52: {FiCode: uint16(504), Fflags: uint8(1), FnRange: uint8(40)}, 53: {FiCode: uint16(544), Fflags: uint8(110), FnRange: uint8(1)}, 54: {FiCode: uint16(546), Fflags: uint8(1), FnRange: uint8(18)}, 55: {FiCode: uint16(570), Fflags: uint8(70), FnRange: uint8(1)}, 56: {FiCode: uint16(571), FnRange: uint8(1)}, 57: {FiCode: uint16(573), Fflags: uint8(108), FnRange: uint8(1)}, 58: {FiCode: uint16(574), Fflags: uint8(68), FnRange: uint8(1)}, 59: {FiCode: uint16(577), FnRange: uint8(1)}, 60: {FiCode: uint16(579), Fflags: uint8(106), FnRange: uint8(1)}, 61: {FiCode: uint16(580), Fflags: uint8(28), FnRange: uint8(1)}, 62: {FiCode: uint16(581), Fflags: uint8(30), FnRange: uint8(1)}, 63: {FiCode: uint16(582), Fflags: uint8(1), FnRange: uint8(10)}, 64: {FiCode: uint16(837), Fflags: uint8(36), FnRange: uint8(1)}, 65: {FiCode: uint16(880), Fflags: uint8(1), FnRange: uint8(4)}, 66: {FiCode: uint16(886), FnRange: uint8(1)}, 67: {FiCode: uint16(902), Fflags: uint8(18), FnRange: uint8(1)}, 68: {FiCode: uint16(904), Fflags: uint8(16), FnRange: uint8(3)}, 69: {FiCode: uint16(908), Fflags: uint8(26), FnRange: uint8(1)}, 70: {FiCode: uint16(910), Fflags: uint8(24), FnRange: uint8(2)}, 71: {FiCode: uint16(913), Fflags: uint8(14), FnRange: uint8(17)}, 72: {FiCode: uint16(931), Fflags: uint8(14), FnRange: uint8(9)}, 73: {FiCode: uint16(962), FnRange: uint8(1)}, 74: {FiCode: uint16(975), Fflags: uint8(4), FnRange: uint8(1)}, 75: {FiCode: uint16(976), Fflags: uint8(140), FnRange: uint8(1)}, 76: {FiCode: uint16(977), Fflags: uint8(142), FnRange: uint8(1)}, 77: {FiCode: uint16(981), Fflags: uint8(146), FnRange: uint8(1)}, 78: {FiCode: uint16(982), Fflags: uint8(144), FnRange: uint8(1)}, 79: {FiCode: uint16(984), Fflags: uint8(1), FnRange: uint8(24)}, 80: {FiCode: uint16(1008), Fflags: uint8(136), FnRange: uint8(1)}, 81: {FiCode: uint16(1009), Fflags: uint8(138), FnRange: uint8(1)}, 82: {FiCode: uint16(1012), Fflags: uint8(130), FnRange: uint8(1)}, 83: {FiCode: uint16(1013), Fflags: uint8(128), FnRange: uint8(1)}, 84: {FiCode: uint16(1015), FnRange: uint8(1)}, 85: {FiCode: uint16(1017), Fflags: uint8(152), FnRange: uint8(1)}, 86: {FiCode: uint16(1018), FnRange: uint8(1)}, 87: {FiCode: uint16(1021), Fflags: uint8(110), FnRange: uint8(3)}, 88: {FiCode: uint16(1024), Fflags: uint8(34), FnRange: uint8(16)}, 89: {FiCode: uint16(1040), Fflags: uint8(14), FnRange: uint8(32)}, 90: {FiCode: uint16(1120), Fflags: uint8(1), FnRange: uint8(34)}, 91: {FiCode: uint16(1162), Fflags: uint8(1), FnRange: uint8(54)}, 92: {FiCode: uint16(1216), Fflags: uint8(6), FnRange: uint8(1)}, 93: {FiCode: uint16(1217), Fflags: uint8(1), FnRange: uint8(14)}, 94: {FiCode: uint16(1232), Fflags: uint8(1), FnRange: uint8(88)}, 95: {FiCode: uint16(1329), Fflags: uint8(22), FnRange: uint8(38)}, 96: {FiCode: uint16(4256), Fflags: uint8(66), FnRange: uint8(38)}, 97: {FiCode: uint16(4295), Fflags: uint8(66), FnRange: uint8(1)}, 98: {FiCode: uint16(4301), Fflags: uint8(66), FnRange: uint8(1)}, 99: {FiCode: uint16(7680), Fflags: uint8(1), FnRange: uint8(150)}, 100: {FiCode: uint16(7835), Fflags: uint8(132), FnRange: uint8(1)}, 101: {FiCode: uint16(7838), Fflags: uint8(96), FnRange: uint8(1)}, 102: {FiCode: uint16(7840), Fflags: uint8(1), FnRange: uint8(96)}, 103: {FiCode: uint16(7944), Fflags: uint8(150), FnRange: uint8(8)}, 104: {FiCode: uint16(7960), Fflags: uint8(150), FnRange: uint8(6)}, 105: {FiCode: uint16(7976), Fflags: uint8(150), FnRange: uint8(8)}, 106: {FiCode: uint16(7992), Fflags: uint8(150), FnRange: uint8(8)}, 107: {FiCode: uint16(8008), Fflags: uint8(150), FnRange: uint8(6)}, 108: {FiCode: uint16(8025), Fflags: uint8(151), FnRange: uint8(8)}, 109: {FiCode: uint16(8040), Fflags: uint8(150), FnRange: uint8(8)}, 110: {FiCode: uint16(8072), Fflags: uint8(150), FnRange: uint8(8)}, 111: {FiCode: uint16(8088), Fflags: uint8(150), FnRange: uint8(8)}, 112: {FiCode: uint16(8104), Fflags: uint8(150), FnRange: uint8(8)}, 113: {FiCode: uint16(8120), Fflags: uint8(150), FnRange: uint8(2)}, 114: {FiCode: uint16(8122), Fflags: uint8(126), FnRange: uint8(2)}, 115: {FiCode: uint16(8124), Fflags: uint8(148), FnRange: uint8(1)}, 116: {FiCode: uint16(8126), Fflags: uint8(100), FnRange: uint8(1)}, 117: {FiCode: uint16(8136), Fflags: uint8(124), FnRange: uint8(4)}, 118: {FiCode: uint16(8140), Fflags: uint8(148), FnRange: uint8(1)}, 119: {FiCode: uint16(8152), Fflags: uint8(150), FnRange: uint8(2)}, 120: {FiCode: uint16(8154), Fflags: uint8(120), FnRange: uint8(2)}, 121: {FiCode: uint16(8168), Fflags: uint8(150), FnRange: uint8(2)}, 122: {FiCode: uint16(8170), Fflags: uint8(118), FnRange: uint8(2)}, 123: {FiCode: uint16(8172), Fflags: uint8(152), FnRange: uint8(1)}, 124: {FiCode: uint16(8184), Fflags: uint8(112), FnRange: uint8(2)}, 125: {FiCode: uint16(8186), Fflags: uint8(114), FnRange: uint8(2)}, 126: {FiCode: uint16(8188), Fflags: uint8(148), FnRange: uint8(1)}, 127: {FiCode: uint16(8486), Fflags: uint8(98), FnRange: uint8(1)}, 128: {FiCode: uint16(8490), Fflags: uint8(92), FnRange: uint8(1)}, 129: {FiCode: uint16(8491), Fflags: uint8(94), FnRange: uint8(1)}, 130: {FiCode: uint16(8498), Fflags: uint8(12), FnRange: uint8(1)}, 131: {FiCode: uint16(8544), Fflags: uint8(8), FnRange: uint8(16)}, 132: {FiCode: uint16(8579), FnRange: uint8(1)}, 133: {FiCode: uint16(9398), Fflags: uint8(10), FnRange: uint8(26)}, 134: {FiCode: uint16(11264), Fflags: uint8(22), FnRange: uint8(47)}, 135: {FiCode: uint16(11360), FnRange: uint8(1)}, 136: {FiCode: uint16(11362), Fflags: uint8(88), FnRange: uint8(1)}, 137: {FiCode: uint16(11363), Fflags: uint8(102), FnRange: uint8(1)}, 138: {FiCode: uint16(11364), Fflags: uint8(90), FnRange: uint8(1)}, 139: {FiCode: uint16(11367), Fflags: uint8(1), FnRange: uint8(6)}, 140: {FiCode: uint16(11373), Fflags: uint8(84), FnRange: uint8(1)}, 141: {FiCode: uint16(11374), Fflags: uint8(86), FnRange: uint8(1)}, 142: {FiCode: uint16(11375), Fflags: uint8(80), FnRange: uint8(1)}, 143: {FiCode: uint16(11376), Fflags: uint8(82), FnRange: uint8(1)}, 144: {FiCode: uint16(11378), FnRange: uint8(1)}, 145: {FiCode: uint16(11381), FnRange: uint8(1)}, 146: {FiCode: uint16(11390), Fflags: uint8(78), FnRange: uint8(2)}, 147: {FiCode: uint16(11392), Fflags: uint8(1), FnRange: uint8(100)}, 148: {FiCode: uint16(11499), Fflags: uint8(1), FnRange: uint8(4)}, 149: {FiCode: uint16(11506), FnRange: uint8(1)}, 150: {FiCode: uint16(42560), Fflags: uint8(1), FnRange: uint8(46)}, 151: {FiCode: uint16(42624), Fflags: uint8(1), FnRange: uint8(24)}, 152: {FiCode: uint16(42786), Fflags: uint8(1), FnRange: uint8(14)}, 153: {FiCode: uint16(42802), Fflags: uint8(1), FnRange: uint8(62)}, 154: {FiCode: uint16(42873), Fflags: uint8(1), FnRange: uint8(4)}, 155: {FiCode: uint16(42877), Fflags: uint8(76), FnRange: uint8(1)}, 156: {FiCode: uint16(42878), Fflags: uint8(1), FnRange: uint8(10)}, 157: {FiCode: uint16(42891), FnRange: uint8(1)}, 158: {FiCode: uint16(42893), Fflags: uint8(74), FnRange: uint8(1)}, 159: {FiCode: uint16(42896), Fflags: uint8(1), FnRange: uint8(4)}, 160: {FiCode: uint16(42912), Fflags: uint8(1), FnRange: uint8(10)}, 161: {FiCode: uint16(42922), Fflags: uint8(72), FnRange: uint8(1)}, 162: {FiCode: uint16(65313), Fflags: uint8(14), FnRange: uint8(26)}}

var _aFts5UnicodeBlock = [17]Tu16{1: uint16(1471), 2: uint16(1753), 3: uint16(1760), 4: uint16(1760), 5: uint16(1760), 6: uint16(1760), 7: uint16(1760), 8: uint16(1760), 9: uint16(1760), 10: uint16(1760), 11: uint16(1760), 12: uint16(1760), 13: uint16(1760), 14: uint16(1760), 15: uint16(1763), 16: uint16(1765)}

var _aFts5UnicodeData = [1765]Tu16{1025, 61, 117, 55, 117, 54, 50, 53, 57, 53, 49, 85, 333, 85, 121, 85, 841, 54, 53, 50, 56, 48, 56, 837, 54, 57, 50, 57, 1057, 61, 53, 151, 58, 53, 56, 58, 39, 52, 57, 34, 58, 56, 58, 57, 79, 56, 37, 85, 56, 47, 39, 51, 111, 53, 745, 57, 233, 773, 57, 261, 1822, 37, 542, 37, 1534, 222, 69, 73, 37, 126, 126, 73, 69, 137, 37, 73, 37, 105, 101, 73, 37, 73, 37, 190, 158, 37, 126, 126, 73, 37, 126, 94, 37, 39, 94, 69, 135, 41, 40, 37, 41, 40, 37, 41, 40, 37, 542, 37, 606, 37, 41, 40, 37, 126, 73, 37, 1886, 197, 73, 37, 73, 69, 126, 105, 37, 286, 2181, 39, 869, 582, 152, 390, 472, 166, 248, 38, 56, 38, 568, 3596, 158, 38, 56, 94, 38, 101, 53, 88, 41, 53, 105, 41, 73, 37, 553, 297, 1125, 94, 37, 105, 101, 798, 133, 94, 57, 126, 94, 37, 1641, 1541, 1118, 58, 172, 75, 1790, 478, 37, 2846, 1225, 38, 213, 1253, 53, 49, 55, 1452, 49, 44, 53, 76, 53, 76, 53, 44, 871, 103, 85, 162, 121, 85, 55, 85, 90, 364, 53, 85, 1031, 38, 327, 684, 333, 149, 71, 44, 3175, 53, 39, 236, 34, 58, 204, 70, 76, 58, 140, 71, 333, 103, 90, 39, 469, 34, 39, 44, 967, 876, 2855, 364, 39, 333, 1063, 300, 70, 58, 117, 38, 711, 140, 38, 300, 38, 108, 38, 172, 501, 807, 108, 53, 39, 359, 876, 108, 42, 1735, 44, 42, 44, 39, 106, 268, 138, 44, 74, 39, 236, 327, 76, 85, 333, 53, 38, 199, 231, 44, 74, 263, 71, 711, 231, 39, 135, 44, 39, 106, 140, 74, 74, 44, 39, 42, 71, 103, 76, 333, 71, 87, 207, 58, 55, 76, 42, 199, 71, 711, 231, 71, 71, 71, 44, 106, 76, 76, 108, 44, 135, 39, 333, 76, 103, 44, 76, 42, 295, 103, 711, 231, 71, 167, 44, 39, 106, 172, 76, 42, 74, 44, 39, 71, 76, 333, 53, 55, 44, 74, 263, 71, 711, 231, 71, 167, 44, 39, 42, 44, 42, 140, 74, 74, 44, 44, 42, 71, 103, 76, 333, 58, 39, 207, 44, 39, 199, 103, 135, 71, 39, 71, 71, 103, 391, 74, 44, 74, 106, 106, 44, 39, 42, 333, 111, 218, 55, 58, 106, 263, 103, 743, 327, 167, 39, 108, 138, 108, 140, 76, 71, 71, 76, 333, 239, 58, 74, 263, 103, 743, 327, 167, 44, 39, 42, 44, 170, 44, 74, 74, 76, 74, 39, 71, 76, 333, 71, 74, 263, 103, 1319, 39, 106, 140, 106, 106, 44, 39, 42, 71, 76, 333, 207, 58, 199, 74, 583, 775, 295, 39, 231, 44, 106, 108, 44, 266, 74, 53, 1543, 44, 71, 236, 55, 199, 38, 268, 53, 333, 85, 71, 39, 71, 39, 39, 135, 231, 103, 39, 39, 71, 135, 44, 71, 204, 76, 39, 167, 38, 204, 333, 135, 39, 122, 501, 58, 53, 122, 76, 218, 333, 335, 58, 44, 58, 44, 58, 44, 54, 50, 54, 50, 74, 263, 1159, 460, 42, 172, 53, 76, 167, 364, 1164, 282, 44, 218, 90, 181, 154, 85, 1383, 74, 140, 42, 204, 42, 76, 74, 76, 39, 333, 213, 199, 74, 76, 135, 108, 39, 106, 71, 234, 103, 140, 423, 44, 74, 76, 202, 44, 39, 42, 333, 106, 44, 90, 1225, 41, 41, 1383, 53, 38, 10631, 135, 231, 39, 135, 1319, 135, 1063, 135, 231, 39, 135, 487, 1831, 135, 2151, 108, 309, 655, 519, 346, 2727, 49, 19847, 85, 551, 61, 839, 54, 50, 2407, 117, 110, 423, 135, 108, 583, 108, 85, 583, 76, 423, 103, 76, 1671, 76, 42, 236, 266, 44, 74, 364, 117, 38, 117, 55, 39, 44, 333, 335, 213, 49, 149, 108, 61, 333, 1127, 38, 1671, 1319, 44, 39, 2247, 935, 108, 138, 76, 106, 74, 44, 202, 108, 58, 85, 333, 967, 167, 1415, 554, 231, 74, 333, 47, 1114, 743, 76, 106, 85, 1703, 42, 44, 42, 236, 44, 42, 44, 74, 268, 202, 332, 44, 333, 333, 245, 38, 213, 140, 42, 1511, 44, 42, 172, 42, 44, 170, 44, 74, 231, 333, 245, 346, 300, 314, 76, 42, 967, 42, 140, 74, 76, 42, 44, 74, 71, 333, 1415, 44, 42, 76, 106, 44, 42, 108, 74, 149, 1159, 266, 268, 74, 76, 181, 333, 103, 333, 967, 198, 85, 277, 108, 53, 428, 42, 236, 135, 44, 135, 74, 44, 71, 1413, 2022, 421, 38, 1093, 1190, 1260, 140, 4830, 261, 3166, 261, 265, 197, 201, 261, 265, 261, 265, 197, 201, 261, 41, 41, 41, 94, 229, 265, 453, 261, 264, 261, 264, 261, 264, 165, 69, 137, 40, 56, 37, 120, 101, 69, 137, 40, 120, 133, 69, 137, 120, 261, 169, 120, 101, 69, 137, 40, 88, 381, 162, 209, 85, 52, 51, 54, 84, 51, 54, 52, 277, 59, 60, 162, 61, 309, 52, 51, 149, 80, 117, 57, 54, 50, 373, 57, 53, 48, 341, 61, 162, 194, 47, 38, 207, 121, 54, 50, 38, 335, 121, 54, 50, 422, 855, 428, 139, 44, 107, 396, 90, 41, 154, 41, 90, 37, 105, 69, 105, 37, 58, 41, 90, 57, 169, 218, 41, 58, 41, 58, 41, 58, 137, 58, 37, 137, 37, 135, 37, 90, 69, 73, 185, 94, 101, 58, 57, 90, 37, 58, 527, 1134, 94, 142, 47, 185, 186, 89, 154, 57, 90, 57, 90, 57, 250, 57, 1018, 89, 90, 57, 58, 57, 1018, 8601, 282, 153, 666, 89, 250, 54, 50, 2618, 57, 986, 825, 1306, 217, 602, 1274, 378, 1935, 2522, 719, 5882, 57, 314, 57, 1754, 281, 3578, 57, 4634, 3322, 54, 50, 54, 50, 54, 50, 54, 50, 54, 50, 54, 50, 54, 50, 975, 1434, 185, 54, 50, 1017, 54, 50, 54, 50, 54, 50, 54, 50, 54, 50, 537, 8218, 4217, 54, 50, 54, 50, 54, 50, 54, 50, 54, 50, 54, 50, 54, 50, 54, 50, 54, 50, 54, 50, 54, 50, 2041, 54, 50, 54, 50, 1049, 54, 50, 8281, 1562, 697, 90, 217, 346, 1513, 1509, 126, 73, 69, 254, 105, 37, 94, 37, 94, 165, 70, 105, 37, 3166, 37, 218, 158, 108, 94, 149, 47, 85, 1221, 37, 37, 1799, 38, 53, 44, 743, 231, 231, 231, 231, 231, 231, 231, 231, 1036, 85, 52, 51, 52, 51, 117, 52, 51, 53, 52, 51, 309, 49, 85, 49, 53, 52, 51, 85, 52, 51, 54, 50, 54, 50, 54, 50, 54, 50, 181, 38, 341, 81, 858, 2874, 6874, 410, 61, 117, 58, 38, 39, 46, 54, 50, 54, 50, 54, 50, 54, 50, 54, 50, 90, 54, 50, 54, 50, 54, 50, 54, 50, 49, 54, 82, 58, 302, 140, 74, 49, 166, 90, 110, 38, 39, 53, 90, 2759, 76, 88, 70, 39, 49, 2887, 53, 102, 39, 1319, 3015, 90, 143, 346, 871, 1178, 519, 1018, 335, 986, 271, 58, 495, 1050, 335, 1274, 495, 2042, 8218, 39, 39, 2074, 39, 39, 679, 38, 36583, 1786, 1287, 198, 85, 8583, 38, 117, 519, 333, 71, 1502, 39, 44, 107, 53, 332, 53, 38, 798, 44, 2247, 334, 76, 213, 760, 294, 88, 478, 69, 2014, 38, 261, 190, 350, 38, 88, 158, 158, 382, 70, 37, 231, 44, 103, 44, 135, 44, 743, 74, 76, 42, 154, 207, 90, 55, 58, 1671, 149, 74, 1607, 522, 44, 85, 333, 588, 199, 117, 39, 333, 903, 268, 85, 743, 364, 74, 53, 935, 108, 42, 1511, 44, 74, 140, 74, 44, 138, 437, 38, 333, 85, 1319, 204, 74, 76, 74, 76, 103, 44, 263, 44, 42, 333, 149, 519, 38, 199, 122, 39, 42, 1543, 44, 39, 108, 71, 76, 167, 76, 39, 44, 39, 71, 38, 85, 359, 42, 76, 74, 85, 39, 70, 42, 44, 199, 199, 199, 231, 231, 1127, 74, 44, 74, 44, 74, 53, 42, 44, 333, 39, 39, 743, 1575, 36, 68, 68, 36, 63, 63, 11719, 3399, 229, 165, 39, 44, 327, 57, 423, 167, 39, 71, 71, 3463, 536, 11623, 54, 50, 2055, 1735, 391, 55, 58, 524, 245, 54, 50, 53, 236, 53, 81, 80, 54, 50, 54, 50, 54, 50, 54, 50, 54, 50, 54, 50, 54, 50, 54, 50, 85, 54, 50, 149, 112, 117, 149, 49, 54, 50, 54, 50, 54, 50, 117, 57, 49, 121, 53, 55, 85, 167, 4327, 34, 117, 55, 117, 54, 50, 53, 57, 53, 49, 85, 333, 85, 121, 85, 841, 54, 53, 50, 56, 48, 56, 837, 54, 57, 50, 57, 54, 50, 53, 54, 50, 85, 327, 38, 1447, 70, 999, 199, 199, 199, 103, 87, 57, 56, 58, 87, 58, 153, 90, 98, 90, 391, 839, 615, 71, 487, 455, 3943, 117, 1455, 314, 1710, 143, 570, 47, 410, 1466, 44, 935, 1575, 999, 143, 551, 46, 263, 46, 967, 53, 1159, 263, 53, 174, 1289, 1285, 2503, 333, 199, 39, 1415, 71, 39, 743, 53, 271, 711, 207, 53, 839, 53, 1799, 71, 39, 108, 76, 140, 135, 103, 871, 108, 44, 271, 309, 935, 79, 53, 1735, 245, 711, 271, 615, 271, 2343, 1007, 42, 44, 42, 1703, 492, 245, 655, 333, 76, 42, 1447, 106, 140, 74, 76, 85, 34, 149, 807, 333, 108, 1159, 172, 42, 268, 333, 149, 76, 42, 1543, 106, 300, 74, 135, 149, 333, 1383, 44, 42, 44, 74, 204, 42, 44, 333, 28135, 3182, 149, 34279, 18215, 2215, 39, 1482, 140, 422, 71, 7898, 1274, 1946, 74, 108, 122, 202, 258, 268, 90, 236, 986, 140, 1562, 2138, 108, 58, 2810, 591, 841, 837, 841, 229, 581, 841, 837, 41, 73, 41, 73, 137, 265, 133, 37, 229, 357, 841, 837, 73, 137, 265, 233, 837, 73, 137, 169, 41, 233, 837, 841, 837, 841, 837, 841, 837, 841, 837, 841, 837, 841, 901, 809, 57, 805, 57, 197, 809, 57, 805, 57, 197, 809, 57, 805, 57, 197, 809, 57, 805, 57, 197, 809, 57, 805, 57, 197, 94, 1613, 135, 871, 71, 39, 39, 327, 135, 39, 39, 39, 39, 39, 39, 103, 71, 39, 39, 39, 39, 39, 39, 71, 39, 135, 231, 135, 135, 39, 327, 551, 103, 167, 551, 89, 1434, 3226, 506, 474, 506, 506, 367, 1018, 1946, 1402, 954, 1402, 314, 90, 1082, 218, 2266, 666, 1210, 186, 570, 2042, 58, 5850, 154, 2010, 154, 794, 2266, 378, 2266, 3738, 39, 39, 39, 39, 39, 39, 17351, 34, 3074, 7692, 63, 63}

var _aFts5UnicodeMap = [1765]Tu16{0, 32, 33, 36, 37, 40, 41, 42, 43, 44, 45, 46, 48, 58, 60, 63, 65, 91, 92, 93, 94, 95, 96, 97, 123, 124, 125, 126, 127, 160, 161, 162, 166, 167, 168, 169, 170, 171, 172, 173, 174, 175, 176, 177, 178, 180, 181, 182, 184, 185, 186, 187, 188, 191, 192, 215, 216, 223, 247, 248, 256, 312, 313, 329, 330, 377, 383, 385, 387, 388, 391, 394, 396, 398, 402, 403, 405, 406, 409, 412, 414, 415, 417, 418, 423, 427, 428, 431, 434, 436, 437, 440, 442, 443, 444, 446, 448, 452, 453, 454, 455, 456, 457, 458, 459, 460, 461, 477, 478, 496, 497, 498, 499, 500, 503, 505, 506, 564, 570, 572, 573, 575, 577, 580, 583, 584, 592, 660, 661, 688, 706, 710, 722, 736, 741, 748, 749, 750, 751, 768, 880, 884, 885, 886, 890, 891, 894, 900, 902, 903, 904, 908, 910, 912, 913, 931, 940, 975, 977, 978, 981, 984, 1008, 1012, 1014, 1015, 1018, 1020, 1021, 1072, 1120, 1154, 1155, 1160, 1162, 1217, 1231, 1232, 1329, 1369, 1370, 1377, 1417, 1418, 1423, 1425, 1470, 1471, 1472, 1473, 1475, 1476, 1478, 1479, 1488, 1520, 1523, 1536, 1542, 1545, 1547, 1548, 1550, 1552, 1563, 1566, 1568, 1600, 1601, 1611, 1632, 1642, 1646, 1648, 1649, 1748, 1749, 1750, 1757, 1758, 1759, 1765, 1767, 1769, 1770, 1774, 1776, 1786, 1789, 1791, 1792, 1807, 1808, 1809, 1810, 1840, 1869, 1958, 1969, 1984, 1994, 2027, 2036, 2038, 2039, 2042, 2048, 2070, 2074, 2075, 2084, 2085, 2088, 2089, 2096, 2112, 2137, 2142, 2208, 2210, 2276, 2304, 2307, 2308, 2362, 2363, 2364, 2365, 2366, 2369, 2377, 2381, 2382, 2384, 2385, 2392, 2402, 2404, 2406, 2416, 2417, 2418, 2425, 2433, 2434, 2437, 2447, 2451, 2474, 2482, 2486, 2492, 2493, 2494, 2497, 2503, 2507, 2509, 2510, 2519, 2524, 2527, 2530, 2534, 2544, 2546, 2548, 2554, 2555, 2561, 2563, 2565, 2575, 2579, 2602, 2610, 2613, 2616, 2620, 2622, 2625, 2631, 2635, 2641, 2649, 2654, 2662, 2672, 2674, 2677, 2689, 2691, 2693, 2703, 2707, 2730, 2738, 2741, 2748, 2749, 2750, 2753, 2759, 2761, 2763, 2765, 2768, 2784, 2786, 2790, 2800, 2801, 2817, 2818, 2821, 2831, 2835, 2858, 2866, 2869, 2876, 2877, 2878, 2879, 2880, 2881, 2887, 2891, 2893, 2902, 2903, 2908, 2911, 2914, 2918, 2928, 2929, 2930, 2946, 2947, 2949, 2958, 2962, 2969, 2972, 2974, 2979, 2984, 2990, 3006, 3008, 3009, 3014, 3018, 3021, 3024, 3031, 3046, 3056, 3059, 3065, 3066, 3073, 3077, 3086, 3090, 3114, 3125, 3133, 3134, 3137, 3142, 3146, 3157, 3160, 3168, 3170, 3174, 3192, 3199, 3202, 3205, 3214, 3218, 3242, 3253, 3260, 3261, 3262, 3263, 3264, 3270, 3271, 3274, 3276, 3285, 3294, 3296, 3298, 3302, 3313, 3330, 3333, 3342, 3346, 3389, 3390, 3393, 3398, 3402, 3405, 3406, 3415, 3424, 3426, 3430, 3440, 3449, 3450, 3458, 3461, 3482, 3507, 3517, 3520, 3530, 3535, 3538, 3542, 3544, 3570, 3572, 3585, 3633, 3634, 3636, 3647, 3648, 3654, 3655, 3663, 3664, 3674, 3713, 3716, 3719, 3722, 3725, 3732, 3737, 3745, 3749, 3751, 3754, 3757, 3761, 3762, 3764, 3771, 3773, 3776, 3782, 3784, 3792, 3804, 3840, 3841, 3844, 3859, 3860, 3861, 3864, 3866, 3872, 3882, 3892, 3893, 3894, 3895, 3896, 3897, 3898, 3899, 3900, 3901, 3902, 3904, 3913, 3953, 3967, 3968, 3973, 3974, 3976, 3981, 3993, 4030, 4038, 4039, 4046, 4048, 4053, 4057, 4096, 4139, 4141, 4145, 4146, 4152, 4153, 4155, 4157, 4159, 4160, 4170, 4176, 4182, 4184, 4186, 4190, 4193, 4194, 4197, 4199, 4206, 4209, 4213, 4226, 4227, 4229, 4231, 4237, 4238, 4239, 4240, 4250, 4253, 4254, 4256, 4295, 4301, 4304, 4347, 4348, 4349, 4682, 4688, 4696, 4698, 4704, 4746, 4752, 4786, 4792, 4800, 4802, 4808, 4824, 4882, 4888, 4957, 4960, 4969, 4992, 5008, 5024, 5120, 5121, 5741, 5743, 5760, 5761, 5787, 5788, 5792, 5867, 5870, 5888, 5902, 5906, 5920, 5938, 5941, 5952, 5970, 5984, 5998, 6002, 6016, 6068, 6070, 6071, 6078, 6086, 6087, 6089, 6100, 6103, 6104, 6107, 6108, 6109, 6112, 6128, 6144, 6150, 6151, 6155, 6158, 6160, 6176, 6211, 6212, 6272, 6313, 6314, 6320, 6400, 6432, 6435, 6439, 6441, 6448, 6450, 6451, 6457, 6464, 6468, 6470, 6480, 6512, 6528, 6576, 6593, 6600, 6608, 6618, 6622, 6656, 6679, 6681, 6686, 6688, 6741, 6742, 6743, 6744, 6752, 6753, 6754, 6755, 6757, 6765, 6771, 6783, 6784, 6800, 6816, 6823, 6824, 6912, 6916, 6917, 6964, 6965, 6966, 6971, 6972, 6973, 6978, 6979, 6981, 6992, 7002, 7009, 7019, 7028, 7040, 7042, 7043, 7073, 7074, 7078, 7080, 7082, 7083, 7084, 7086, 7088, 7098, 7142, 7143, 7144, 7146, 7149, 7150, 7151, 7154, 7164, 7168, 7204, 7212, 7220, 7222, 7227, 7232, 7245, 7248, 7258, 7288, 7294, 7360, 7376, 7379, 7380, 7393, 7394, 7401, 7405, 7406, 7410, 7412, 7413, 7424, 7468, 7531, 7544, 7545, 7579, 7616, 7676, 7680, 7830, 7838, 7936, 7944, 7952, 7960, 7968, 7976, 7984, 7992, 8000, 8008, 8016, 8025, 8027, 8029, 8031, 8033, 8040, 8048, 8064, 8072, 8080, 8088, 8096, 8104, 8112, 8118, 8120, 8124, 8125, 8126, 8127, 8130, 8134, 8136, 8140, 8141, 8144, 8150, 8152, 8157, 8160, 8168, 8173, 8178, 8182, 8184, 8188, 8189, 8192, 8203, 8208, 8214, 8216, 8217, 8218, 8219, 8221, 8222, 8223, 8224, 8232, 8233, 8234, 8239, 8240, 8249, 8250, 8251, 8255, 8257, 8260, 8261, 8262, 8263, 8274, 8275, 8276, 8277, 8287, 8288, 8298, 8304, 8305, 8308, 8314, 8317, 8318, 8319, 8320, 8330, 8333, 8334, 8336, 8352, 8400, 8413, 8417, 8418, 8421, 8448, 8450, 8451, 8455, 8456, 8458, 8459, 8462, 8464, 8467, 8468, 8469, 8470, 8472, 8473, 8478, 8484, 8485, 8486, 8487, 8488, 8489, 8490, 8494, 8495, 8496, 8500, 8501, 8505, 8506, 8508, 8510, 8512, 8517, 8519, 8522, 8523, 8524, 8526, 8527, 8528, 8544, 8579, 8581, 8585, 8592, 8597, 8602, 8604, 8608, 8609, 8611, 8612, 8614, 8615, 8622, 8623, 8654, 8656, 8658, 8659, 8660, 8661, 8692, 8960, 8968, 8972, 8992, 8994, 9001, 9002, 9003, 9084, 9085, 9115, 9140, 9180, 9186, 9216, 9280, 9312, 9372, 9450, 9472, 9655, 9656, 9665, 9666, 9720, 9728, 9839, 9840, 9985, 10088, 10089, 10090, 10091, 10092, 10093, 10094, 10095, 10096, 10097, 10098, 10099, 10100, 10101, 10102, 10132, 10176, 10181, 10182, 10183, 10214, 10215, 10216, 10217, 10218, 10219, 10220, 10221, 10222, 10223, 10224, 10240, 10496, 10627, 10628, 10629, 10630, 10631, 10632, 10633, 10634, 10635, 10636, 10637, 10638, 10639, 10640, 10641, 10642, 10643, 10644, 10645, 10646, 10647, 10648, 10649, 10712, 10713, 10714, 10715, 10716, 10748, 10749, 10750, 11008, 11056, 11077, 11079, 11088, 11264, 11312, 11360, 11363, 11365, 11367, 11374, 11377, 11378, 11380, 11381, 11383, 11388, 11390, 11393, 11394, 11492, 11493, 11499, 11503, 11506, 11513, 11517, 11518, 11520, 11559, 11565, 11568, 11631, 11632, 11647, 11648, 11680, 11688, 11696, 11704, 11712, 11720, 11728, 11736, 11744, 11776, 11778, 11779, 11780, 11781, 11782, 11785, 11786, 11787, 11788, 11789, 11790, 11799, 11800, 11802, 11803, 11804, 11805, 11806, 11808, 11809, 11810, 11811, 11812, 11813, 11814, 11815, 11816, 11817, 11818, 11823, 11824, 11834, 11904, 11931, 12032, 12272, 12288, 12289, 12292, 12293, 12294, 12295, 12296, 12297, 12298, 12299, 12300, 12301, 12302, 12303, 12304, 12305, 12306, 12308, 12309, 12310, 12311, 12312, 12313, 12314, 12315, 12316, 12317, 12318, 12320, 12321, 12330, 12334, 12336, 12337, 12342, 12344, 12347, 12348, 12349, 12350, 12353, 12441, 12443, 12445, 12447, 12448, 12449, 12539, 12540, 12543, 12549, 12593, 12688, 12690, 12694, 12704, 12736, 12784, 12800, 12832, 12842, 12872, 12880, 12881, 12896, 12928, 12938, 12977, 12992, 13056, 13312, 19893, 19904, 19968, 40908, 40960, 40981, 40982, 42128, 42192, 42232, 42238, 42240, 42508, 42509, 42512, 42528, 42538, 42560, 42606, 42607, 42608, 42611, 42612, 42622, 42623, 42624, 42655, 42656, 42726, 42736, 42738, 42752, 42775, 42784, 42786, 42800, 42802, 42864, 42865, 42873, 42878, 42888, 42889, 42891, 42896, 42912, 43000, 43002, 43003, 43010, 43011, 43014, 43015, 43019, 43020, 43043, 43045, 43047, 43048, 43056, 43062, 43064, 43065, 43072, 43124, 43136, 43138, 43188, 43204, 43214, 43216, 43232, 43250, 43256, 43259, 43264, 43274, 43302, 43310, 43312, 43335, 43346, 43359, 43360, 43392, 43395, 43396, 43443, 43444, 43446, 43450, 43452, 43453, 43457, 43471, 43472, 43486, 43520, 43561, 43567, 43569, 43571, 43573, 43584, 43587, 43588, 43596, 43597, 43600, 43612, 43616, 43632, 43633, 43639, 43642, 43643, 43648, 43696, 43697, 43698, 43701, 43703, 43705, 43710, 43712, 43713, 43714, 43739, 43741, 43742, 43744, 43755, 43756, 43758, 43760, 43762, 43763, 43765, 43766, 43777, 43785, 43793, 43808, 43816, 43968, 44003, 44005, 44006, 44008, 44009, 44011, 44012, 44013, 44016, 44032, 55203, 55216, 55243, 55296, 56191, 56319, 57343, 57344, 63743, 63744, 64112, 64256, 64275, 64285, 64286, 64287, 64297, 64298, 64312, 64318, 64320, 64323, 64326, 64434, 64467, 64830, 64831, 64848, 64914, 65008, 65020, 65021, 65024, 65040, 65047, 65048, 65049, 65056, 65072, 65073, 65075, 65077, 65078, 65079, 65080, 65081, 65082, 65083, 65084, 65085, 65086, 65087, 65088, 65089, 65090, 65091, 65092, 65093, 65095, 65096, 65097, 65101, 65104, 65108, 65112, 65113, 65114, 65115, 65116, 65117, 65118, 65119, 65122, 65123, 65124, 65128, 65129, 65130, 65136, 65142, 65279, 65281, 65284, 65285, 65288, 65289, 65290, 65291, 65292, 65293, 65294, 65296, 65306, 65308, 65311, 65313, 65339, 65340, 65341, 65342, 65343, 65344, 65345, 65371, 65372, 65373, 65374, 65375, 65376, 65377, 65378, 65379, 65380, 65382, 65392, 65393, 65438, 65440, 65474, 65482, 65490, 65498, 65504, 65506, 65507, 65508, 65509, 65512, 65513, 65517, 65529, 65532, 0, 13, 40, 60, 63, 80, 128, 256, 263, 311, 320, 373, 377, 394, 400, 464, 509, 640, 672, 768, 800, 816, 833, 834, 842, 896, 927, 928, 968, 976, 977, 1024, 1064, 1104, 1184, 2048, 2056, 2058, 2103, 2108, 2111, 2135, 2136, 2304, 2326, 2335, 2336, 2367, 2432, 2494, 2560, 2561, 2565, 2572, 2576, 2581, 2585, 2616, 2623, 2624, 2640, 2656, 2685, 2687, 2816, 2873, 2880, 2904, 2912, 2936, 3072, 3680, 4096, 4097, 4098, 4099, 4152, 4167, 4178, 4198, 4224, 4226, 4227, 4272, 4275, 4279, 4281, 4283, 4285, 4286, 4304, 4336, 4352, 4355, 4391, 4396, 4397, 4406, 4416, 4480, 4482, 4483, 4531, 4534, 4543, 4545, 4549, 4560, 5760, 5803, 5804, 5805, 5806, 5808, 5814, 5815, 5824, 8192, 9216, 9328, 12288, 26624, 28416, 28496, 28497, 28559, 28563, 45056, 53248, 53504, 53545, 53605, 53607, 53610, 53613, 53619, 53627, 53635, 53637, 53644, 53674, 53678, 53760, 53826, 53829, 54016, 54112, 54272, 54298, 54324, 54350, 54358, 54376, 54402, 54428, 54430, 54434, 54437, 54441, 54446, 54454, 54459, 54461, 54469, 54480, 54506, 54532, 54535, 54541, 54550, 54558, 54584, 54587, 54592, 54598, 54602, 54610, 54636, 54662, 54688, 54714, 54740, 54766, 54792, 54818, 54844, 54870, 54896, 54922, 54952, 54977, 54978, 55003, 55004, 55010, 55035, 55036, 55061, 55062, 55068, 55093, 55094, 55119, 55120, 55126, 55151, 55152, 55177, 55178, 55184, 55209, 55210, 55235, 55236, 55242, 55246, 60928, 60933, 60961, 60964, 60967, 60969, 60980, 60985, 60987, 60994, 60999, 61001, 61003, 61005, 61009, 61012, 61015, 61017, 61019, 61021, 61023, 61025, 61028, 61031, 61036, 61044, 61049, 61054, 61056, 61067, 61089, 61093, 61099, 61168, 61440, 61488, 61600, 61617, 61633, 61649, 61696, 61712, 61744, 61808, 61926, 61968, 62016, 62032, 62208, 62256, 62263, 62336, 62368, 62406, 62432, 62464, 62528, 62530, 62713, 62720, 62784, 62800, 62971, 63045, 63104, 63232, 0, 42710, 42752, 46900, 46912, 47133, 63488, 1, 32, 256, 0, 65533}

var _aHardLimit = [15]int32{0: int32(SQLITE_MAX_LENGTH), 1: int32(SQLITE_MAX_SQL_LENGTH), 2: int32(SQLITE_MAX_COLUMN), 3: int32(SQLITE_MAX_EXPR_DEPTH), 4: int32(SQLITE_MAX_COMPOUND_SELECT), 5: int32(SQLITE_MAX_VDBE_OP), 6: int32(SQLITE_MAX_FUNCTION_ARG), 7: int32(SQLITE_MAX_ATTACHED), 8: int32(SQLITE_MAX_LIKE_PATTERN_LENGTH), 9: int32(SQLITE_MAX_VARIABLE_NUMBER), 10: int32(SQLITE_MAX_TRIGGER_DEPTH), 11: int32(SQLITE_MAX_WORKER_THREADS), 12: int32(SQLITE_MAX_PARSER_DEPTH), 13: int32(SQLITE_MAX_SCHEMA), 14: int32(SQLITE_MAX_TRIGGER_STEPS)}

var _aJournalMagic = [8]uint8{0: uint8(0xd9), 1: uint8(0xd5), 2: uint8(0x05), 3: uint8(0xf9), 4: uint8(0x20), 5: uint8(0xa1), 6: uint8(0x63), 7: uint8(0xd7)}

var _aKWCode = [148]uint8{0, 99, 117, 162, 39, 59, 41, 125, 68, 33, 133, 63, 64, 48, 2, 66, 164, 38, 24, 139, 16, 119, 160, 11, 132, 161, 92, 129, 21, 21, 43, 51, 83, 13, 138, 95, 52, 19, 67, 122, 48, 137, 6, 28, 116, 119, 163, 72, 9, 20, 120, 152, 70, 69, 131, 78, 90, 96, 40, 148, 48, 5, 119, 126, 124, 3, 26, 82, 119, 14, 32, 49, 153, 93, 147, 35, 31, 121, 158, 114, 17, 101, 8, 144, 128, 47, 4, 30, 71, 98, 7, 141, 45, 130, 140, 81, 97, 159, 150, 73, 27, 29, 100, 44, 134, 88, 127, 15, 50, 36, 61, 10, 37, 119, 101, 101, 86, 89, 42, 85, 167, 74, 84, 87, 143, 119, 149, 18, 146, 75, 94, 166, 151, 119, 12, 77, 76, 91, 135, 145, 79, 80, 165, 62, 34, 65, 136, 123}

var _aKWHash = [127]uint8{84, 92, 134, 82, 105, 29, 0, 0, 94, 0, 85, 72, 0, 53, 35, 86, 15, 0, 42, 97, 54, 89, 135, 19, 0, 0, 140, 0, 40, 129, 0, 22, 107, 0, 9, 0, 0, 123, 80, 0, 78, 6, 0, 65, 103, 147, 0, 136, 115, 0, 0, 48, 0, 90, 24, 0, 17, 0, 27, 70, 23, 26, 5, 60, 142, 110, 122, 0, 73, 91, 71, 145, 61, 120, 74, 0, 49, 0, 11, 41, 0, 113, 0, 0, 0, 109, 10, 111, 116, 125, 14, 50, 124, 0, 100, 0, 18, 121, 144, 56, 130, 139, 88, 83, 37, 30, 126, 0, 0, 108, 51, 131, 128, 0, 34, 0, 0, 132, 0, 98, 38, 39, 0, 20, 45, 117, 93}

var _aKWLen = [148]uint8{0, 7, 7, 5, 4, 6, 4, 5, 3, 6, 7, 3, 6, 6, 7, 7, 3, 8, 2, 6, 5, 4, 4, 3, 10, 4, 7, 6, 9, 4, 2, 6, 5, 9, 9, 4, 7, 3, 2, 4, 4, 6, 11, 6, 2, 7, 5, 5, 9, 6, 10, 4, 6, 2, 3, 7, 5, 9, 6, 6, 4, 5, 5, 10, 6, 5, 7, 4, 5, 7, 6, 7, 7, 6, 5, 7, 3, 7, 4, 7, 6, 12, 9, 4, 6, 5, 4, 7, 6, 12, 8, 8, 2, 6, 6, 7, 6, 4, 5, 9, 5, 5, 6, 3, 4, 9, 13, 2, 2, 4, 6, 6, 8, 5, 17, 12, 7, 9, 4, 4, 6, 7, 5, 9, 4, 4, 5, 2, 5, 8, 6, 4, 9, 5, 8, 4, 3, 9, 5, 5, 6, 4, 6, 2, 2, 9, 3, 7}

var _aKWNext = [148]uint8{5: uint8(4), 7: uint8(43), 10: uint8(106), 11: uint8(114), 15: uint8(2), 18: uint8(143), 22: uint8(13), 27: uint8(141), 30: uint8(119), 31: uint8(52), 34: uint8(137), 35: uint8(12), 38: uint8(62), 40: uint8(138), 42: uint8(133), 45: uint8(36), 48: uint8(28), 49: uint8(77), 54: uint8(59), 56: uint8(47), 67: uint8(69), 73: uint8(146), 74: uint8(3), 76: uint8(58), 78: uint8(1), 79: uint8(75), 83: uint8(31), 89: uint8(127), 91: uint8(104), 93: uint8(64), 94: uint8(66), 95: uint8(63), 101: uint8(46), 103: uint8(16), 104: uint8(8), 115: uint8(81), 116: uint8(101), 118: uint8(112), 119: uint8(21), 120: uint8(7), 121: uint8(67), 123: uint8(79), 124: uint8(96), 125: uint8(118), 128: uint8(68), 131: uint8(99), 132: uint8(44), 134: uint8(55), 136: uint8(76), 138: uint8(95), 139: uint8(32), 140: uint8(33), 141: uint8(57), 142: uint8(25), 144: uint8(102), 147: uint8(87)}

var _aKWOffset = [148]uint16{0, 0, 2, 2, 8, 9, 14, 16, 20, 23, 25, 25, 29, 33, 36, 41, 46, 48, 53, 54, 59, 62, 65, 67, 69, 78, 81, 86, 90, 90, 94, 99, 101, 105, 111, 119, 123, 123, 123, 126, 129, 132, 137, 142, 146, 147, 152, 156, 160, 168, 174, 181, 184, 184, 187, 189, 195, 198, 206, 211, 216, 219, 222, 226, 236, 239, 244, 244, 248, 252, 259, 265, 271, 277, 277, 283, 284, 288, 295, 299, 306, 312, 324, 333, 335, 341, 346, 348, 355, 359, 370, 377, 378, 385, 391, 397, 402, 408, 412, 415, 424, 429, 433, 439, 441, 444, 453, 455, 457, 466, 470, 476, 482, 490, 495, 495, 495, 511, 520, 523, 527, 532, 539, 544, 553, 557, 560, 565, 567, 571, 579, 585, 588, 597, 602, 610, 610, 614, 623, 628, 633, 639, 642, 645, 648, 650, 655, 659}

var _aKeyword1 = [3]Tu8{0: uint8(TK_CREATE), 1: uint8(TK_TABLE)}

var _aLen = [10]Tu8{1: uint8(1), 2: uint8(2), 3: uint8(3), 4: uint8(4), 5: uint8(6), 6: uint8(8)}

var _aMJNeeded = [6]Tu8{0: uint8(1), 1: uint8(1), 3: uint8(1)}

var _aMask = [12]uint8{0: uint8(0x10), 1: uint8(0x01), 2: uint8(0x01), 3: uint8(0x01), 4: uint8(0x01), 5: uint8(0x01), 6: uint8(0x01), 7: uint8(0x2), 8: uint8(0x01), 9: uint8(0x01), 10: uint8(0x10), 11: uint8(0x10)}

var _aMx = [6]Tu16{0: uint16(12), 1: uint16(14), 2: uint16(24), 3: uint16(31), 4: uint16(59), 5: uint16(14712)}

var _aNull = [1]Tu8{}

var _aOp1 = [5]int32{0: int32(OP_Ge), 1: int32(OP_Ge), 2: int32(OP_Gt), 3: int32(OP_Ge), 4: int32(OP_Ge)}

var _aScaleLo = [26]uint32{0: uint32(0x205b896d), 1: uint32(0x52064cad), 2: uint32(0xaf2af2b8), 3: uint32(0x5a7744a7), 4: uint32(0xaf39a475), 5: uint32(0xbd8d794e), 6: uint32(0x547eb47b), 7: uint32(0x0cb4a5a3), 8: uint32(0x92f34d62), 9: uint32(0x3a6a07f9), 10: uint32(0xfae27299), 11: uint32(0xaa97e14c), 12: uint32(0x775ea265), 13: uint32(0xcccccccc), 15: uint32(0x999090b6), 16: uint32(0x69a028bb), 17: uint32(0xe80e6f48), 18: uint32(0x5ec05dd0), 19: uint32(0x14588f14), 20: uint32(0x8f1668c9), 21: uint32(0x6d953e2c), 22: uint32(0x4abdaf10), 23: uint32(0xbc633b39), 24: uint32(0x0a862f81), 25: uint32(0x6c07a2c2)}

var _aShift = [7]Tu8{1: uint8(56), 2: uint8(48), 3: uint8(40), 4: uint8(32), 5: uint8(16)}

var _aShift1 = [8]Tu8{1: uint8(56), 2: uint8(48), 3: uint8(40), 4: uint8(32), 5: uint8(16)}

var _aStart = [2]Tu8{0: uint8(OP_Rewind), 1: uint8(OP_Last)}

var _aStartOp = [8]Tu8{2: uint8(OP_Rewind), 3: uint8(OP_Last), 4: uint8(OP_SeekGT), 5: uint8(OP_SeekLT), 6: uint8(OP_SeekGE), 7: uint8(OP_SeekLE)}

var _aStdTypeMask = [6]uint8{0: uint8(0x1f), 1: uint8(0x18), 2: uint8(0x11), 3: uint8(0x11), 4: uint8(0x13), 5: uint8(0x14)}

var _aStep = [2]Tu8{0: uint8(OP_Next), 1: uint8(OP_Prev)}

var _aType = [64]Tu8{4, 5, 3, 5, 1, 5, 1, 5, 2, 5, 2, 5, 1, 5, 1, 5, 4, 5, 3, 5, 1, 5, 1, 5, 2, 5, 2, 5, 1, 5, 1, 5, 2, 5, 2, 5, 2, 5, 2, 5, 2, 5, 2, 5, 2, 5, 2, 5, 4, 5, 3, 5, 2, 5, 2, 5, 2, 5, 2, 5, 2, 5, 2, 5}

var _aType1 = [8]Tu8{0: uint8(0xc0), 1: uint8(0xd0), 3: uint8(0xe0), 7: uint8(0xf0)}

var _aVal = [5]TLogEst{0: int16(33), 1: int16(32), 2: int16(30), 3: int16(28), 4: int16(26)}

var _aZero = [4]Tu32{}

var _aiClass = [256]uint8{29, 28, 28, 28, 28, 28, 28, 28, 28, 7, 7, 28, 7, 7, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 7, 15, 8, 5, 4, 22, 24, 8, 17, 18, 21, 20, 23, 11, 26, 16, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 5, 19, 12, 14, 13, 6, 5, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 0, 2, 2, 9, 28, 28, 28, 2, 8, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 0, 2, 2, 28, 10, 28, 25, 28, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 30, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27}

var _aiOff = [77]uint16{1, 2, 8, 15, 16, 26, 28, 32, 37, 38, 40, 48, 63, 64, 69, 71, 79, 80, 116, 202, 203, 205, 206, 207, 209, 210, 211, 213, 214, 217, 218, 219, 775, 7264, 10792, 10795, 23228, 23256, 30204, 54721, 54753, 54754, 54756, 54787, 54793, 54809, 57153, 57274, 57921, 58019, 58363, 61722, 65268, 65341, 65373, 65406, 65408, 65410, 65415, 65424, 65436, 65439, 65450, 65462, 65472, 65476, 65478, 65480, 65482, 65488, 65506, 65511, 65514, 65521, 65527, 65528, 65529}

var _and_logic = [9]uint8{4: uint8(1), 5: uint8(2), 7: uint8(2), 8: uint8(2)}

var _autoInc = [12]TVdbeOpList{0: {Fopcode: uint8(OP_Null)}, 1: {Fopcode: uint8(OP_Rewind), Fp2: int8(10)}, 2: {Fopcode: uint8(OP_Column)}, 3: {Fopcode: uint8(OP_Ne), Fp2: int8(9)}, 4: {Fopcode: uint8(OP_Rowid)}, 5: {Fopcode: uint8(OP_Column), Fp2: int8(1)}, 6: {Fopcode: uint8(OP_AddImm)}, 7: {Fopcode: uint8(OP_Copy)}, 8: {Fopcode: uint8(OP_Goto), Fp2: int8(11)}, 9: {Fopcode: uint8(OP_Next), Fp2: int8(2)}, 10: {Fopcode: uint8(OP_Integer)}, 11: {Fopcode: uint8(OP_Close)}}

var _autoIncEnd = [5]TVdbeOpList{0: {Fopcode: uint8(OP_NotNull), Fp2: int8(2)}, 1: {Fopcode: uint8(OP_NewRowid)}, 2: {Fopcode: uint8(OP_MakeRecord), Fp2: int8(2)}, 3: {Fopcode: uint8(OP_Insert)}, 4: {Fopcode: uint8(OP_Close)}}

var _azExplainColNames16data = [60]Tu16{97, 100, 100, 114, 0, 111, 112, 99, 111, 100, 101, 0, 112, 49, 0, 112, 50, 0, 112, 51, 0, 112, 52, 0, 112, 53, 0, 99, 111, 109, 109, 101, 110, 116, 0, 105, 100, 0, 112, 97, 114, 101, 110, 116, 0, 110, 111, 116, 117, 115, 101, 100, 0, 100, 101, 116, 97, 105, 108}

var _chacha20_init = [4]Tu32{0: uint32(0x61707865), 1: uint32(0x3320646e), 2: uint32(0x79622d32), 3: uint32(0x6b206574)}

var _colmask = int64(9223372032559808512)

func _countLeadingZeros(tls *libc.TLS, m Tu64) (r int32) {
	var n int32
	n = 0
	if m <= 4294967295 {
		n = n + 32
		m = m << 32
	}
	if m <= 281474976710655 {
		n = n + 16
		m = m << 16
	}
	if m <= 72057594037927935 {
		n = n + 8
		m = m << 8
	}
	if m <= 1152921504606846975 {
		n = n + 4
		m = m << 4
	}
	if m <= 4611686018427387903 {
		n = n + 2
		m = m << 2
	}
	if m <= 9223372036854775807 {
		n = n + 1
	}
	return n
}

func _dbMallocRawFinish(tls *libc.TLS, db uintptr, n Tu64) (r uintptr) {
	var p uintptr
	p = _sqlite3Malloc(tls, n)
	if !(p != 0) {
		_sqlite3OomFault(tls, db)
	}
	return p
}

var _dbpage_module = Tsqlite3_module{FiVersion: int32(2)}

var _dbstat_module = Tsqlite3_module{}

var _defaultMethods = Tsqlite3_mem_methods{}

var _defaultMethods1 = Tsqlite3_pcache_methods2{FiVersion: int32(1)}

var _delays = [12]Tu8{0: uint8(1), 1: uint8(2), 2: uint8(5), 3: uint8(10), 4: uint8(15), 5: uint8(20), 6: uint8(25), 7: uint8(25), 8: uint8(25), 9: uint8(50), 10: uint8(50), 11: uint8(100)}

var _dummy TVdbeOp

var _emptyArray = uint8(0x0b)

var _emptyObject = [2]Tu8{0: uint8(JSONB_ARRAY), 1: uint8(JSONB_OBJECT)}

var _emptyObject1 = uint8(0x0c)

var _endCode = [7]TVdbeOpList{0: {Fopcode: uint8(OP_AddImm), Fp1: int8(1)}, 1: {Fopcode: uint8(OP_IfNotZero), Fp1: int8(1), Fp2: int8(4)}, 2: {Fopcode: uint8(OP_String8), Fp2: int8(3)}, 3: {Fopcode: uint8(OP_ResultRow), Fp1: int8(3), Fp2: int8(1)}, 4: {Fopcode: uint8(OP_Halt)}, 5: {Fopcode: uint8(OP_String8), Fp2: int8(3)}, 6: {Fopcode: uint8(OP_Goto), Fp2: int8(3)}}

var _fakeCursor Tu8

var _flags = int32(542)

func _fts5IndexReturn(tls *libc.TLS, p uintptr) (r int32) {
	var rc int32
	rc = (*TFts5Index)(unsafe.Pointer(p)).Frc
	(*TFts5Index)(unsafe.Pointer(p)).Frc = SQLITE_OK
	return rc
}

var _fts5Mod = Tsqlite3_module{FiVersion: int32(4)}

var _fts5Utf8Trans1 = [64]uint8{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 0, 1, 2, 3, 4, 5, 6, 7, 0, 1, 2, 3, 0, 1}

var _fts5Vocab = Tsqlite3_module{FiVersion: int32(2)}

var _fts5yyRuleInfoLhs = [28]uint8{0: uint8(16), 1: uint8(20), 2: uint8(20), 3: uint8(20), 4: uint8(20), 5: uint8(21), 6: uint8(21), 7: uint8(17), 8: uint8(17), 9: uint8(17), 10: uint8(17), 11: uint8(17), 12: uint8(17), 13: uint8(19), 14: uint8(19), 15: uint8(18), 16: uint8(18), 17: uint8(22), 18: uint8(22), 19: uint8(22), 20: uint8(23), 21: uint8(23), 22: uint8(25), 23: uint8(25), 24: uint8(24), 25: uint8(24), 26: uint8(26), 27: uint8(26)}

var _fts5yyRuleInfoNRhs = [28]int8{0: int8(-int32(1)), 1: int8(-int32(4)), 2: int8(-int32(3)), 3: int8(-int32(1)), 4: int8(-int32(2)), 5: int8(-int32(2)), 6: int8(-int32(1)), 7: int8(-int32(3)), 8: int8(-int32(3)), 9: int8(-int32(3)), 10: int8(-int32(5)), 11: int8(-int32(3)), 12: int8(-int32(1)), 13: int8(-int32(1)), 14: int8(-int32(2)), 15: int8(-int32(1)), 16: int8(-int32(3)), 17: int8(-int32(1)), 18: int8(-int32(2)), 19: int8(-int32(5)), 20: int8(-int32(1)), 21: int8(-int32(2)), 23: int8(-int32(2)), 24: int8(-int32(4)), 25: int8(-int32(2)), 26: int8(-int32(1))}

var _fts5yy_action = [105]uint8{81, 20, 96, 6, 28, 99, 98, 26, 26, 18, 96, 6, 28, 17, 98, 56, 26, 19, 96, 6, 28, 14, 98, 14, 26, 31, 92, 96, 6, 28, 108, 98, 25, 26, 21, 96, 6, 28, 78, 98, 58, 26, 29, 96, 6, 28, 107, 98, 22, 26, 24, 16, 12, 11, 1, 13, 13, 24, 16, 23, 11, 33, 34, 13, 97, 8, 27, 32, 98, 7, 26, 3, 4, 5, 3, 4, 5, 3, 83, 4, 5, 3, 63, 5, 3, 62, 12, 2, 86, 13, 9, 30, 10, 10, 54, 57, 75, 78, 78, 53, 57, 15, 82, 82, 71}

var _fts5yy_default = [35]uint8{80, 80, 80, 80, 80, 80, 95, 80, 80, 105, 80, 110, 110, 80, 110, 110, 80, 80, 80, 80, 80, 91, 80, 80, 80, 101, 100, 80, 80, 90, 103, 80, 80, 104, 80}

var _fts5yy_lookahead = [121]uint8{16, 17, 18, 19, 20, 22, 22, 24, 24, 17, 18, 19, 20, 7, 22, 9, 24, 17, 18, 19, 20, 9, 22, 9, 24, 13, 17, 18, 19, 20, 26, 22, 24, 24, 17, 18, 19, 20, 15, 22, 9, 24, 17, 18, 19, 20, 26, 22, 21, 24, 6, 7, 9, 9, 10, 12, 12, 6, 7, 21, 9, 24, 25, 12, 18, 5, 20, 14, 22, 5, 24, 3, 1, 2, 3, 1, 2, 3, 0, 1, 2, 3, 11, 2, 3, 11, 9, 10, 5, 12, 23, 24, 10, 10, 8, 9, 9, 15, 15, 8, 9, 9, 27, 27, 11, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27, 27}

var _fts5yy_reduce_ofst = [18]int8{0: int8(-int32(16)), 1: int8(-int32(8)), 3: int8(9), 4: int8(17), 5: int8(25), 6: int8(46), 7: int8(-int32(17)), 8: int8(-int32(17)), 9: int8(37), 10: int8(67), 11: int8(4), 12: int8(4), 13: int8(8), 14: int8(4), 15: int8(20), 16: int8(27), 17: int8(38)}

var _fts5yy_shift_ofst = [35]uint8{44, 44, 44, 44, 44, 44, 51, 77, 43, 12, 14, 83, 82, 14, 23, 23, 31, 31, 71, 74, 78, 81, 86, 91, 6, 53, 53, 60, 64, 68, 53, 87, 92, 53, 93}

var _geopolyModule = Tsqlite3_module{FiVersion: int32(3)}

var _getCacheSize = [9]TVdbeOpList{0: {Fopcode: uint8(OP_Transaction)}, 1: {Fopcode: uint8(OP_ReadCookie), Fp2: int8(1), Fp3: int8(BTREE_DEFAULT_CACHE_SIZE)}, 2: {Fopcode: uint8(OP_IfPos), Fp1: int8(1), Fp2: int8(8)}, 3: {Fopcode: uint8(OP_Integer), Fp2: int8(2)}, 4: {Fopcode: uint8(OP_Subtract), Fp1: int8(1), Fp2: int8(2), Fp3: int8(1)}, 5: {Fopcode: uint8(OP_IfPos), Fp1: int8(1), Fp2: int8(8)}, 6: {Fopcode: uint8(OP_Integer), Fp2: int8(1)}, 7: {Fopcode: uint8(OP_Noop)}, 8: {Fopcode: uint8(OP_ResultRow), Fp1: int8(1), Fp2: int8(1)}}

var _globInfo = TcompareInfo{FmatchAll: uint8('*'), FmatchOne: uint8('?'), FmatchSet: uint8('[')}

var _iCode = [128]uint8{66: uint8(1), 67: uint8(2), 68: uint8(3), 70: uint8(1), 71: uint8(2), 74: uint8(2), 75: uint8(2), 76: uint8(4), 77: uint8(5), 78: uint8(5), 80: uint8(1), 81: uint8(2), 82: uint8(6), 83: uint8(2), 84: uint8(3), 86: uint8(1), 88: uint8(2), 90: uint8(2), 98: uint8(1), 99: uint8(2), 100: uint8(3), 102: uint8(1), 103: uint8(2), 106: uint8(2), 107: uint8(2), 108: uint8(4), 109: uint8(5), 110: uint8(5), 112: uint8(1), 113: uint8(2), 114: uint8(6), 115: uint8(2), 116: uint8(3), 118: uint8(1), 120: uint8(2), 122: uint8(2)}

var _iExplainColNames16 = [12]Tu8{1: uint8(5), 2: uint8(12), 3: uint8(15), 4: uint8(18), 5: uint8(21), 6: uint8(24), 7: uint8(27), 8: uint8(35), 9: uint8(38), 10: uint8(45), 11: uint8(53)}

var _iLength = [8]Tu8{0: uint8(2), 1: uint8(2), 2: uint8(3), 3: uint8(5), 4: uint8(3), 5: uint8(4), 6: uint8(5), 7: uint8(4)}

var _iLn int32

var _iLn1 int32

var _iLn11 int32

var _iLn2 int32

var _iLn21 int32

var _iLn3 int32

var _iOffset = [8]Tu8{1: uint8(1), 2: uint8(2), 3: uint8(4), 4: uint8(9), 5: uint8(12), 6: uint8(15), 7: uint8(20)}

var _iValue = [8]Tu8{0: uint8(1), 4: uint8(1), 5: uint8(1), 6: uint8(3), 7: uint8(2)}

var _jsonEachModule = Tsqlite3_module{}

var _lenOne = [1]uint32{0: uint32(1)}

var _likeInfoAlt = TcompareInfo{FmatchAll: uint8('%'), FmatchOne: uint8('_')}

var _likeInfoNorm = TcompareInfo{FmatchAll: uint8('%'), FmatchOne: uint8('_'), FnoCase: uint8(1)}

var _mAnytimeConfigOption = uint64(16842752)

var _mem0 = TMem0Global{}

func _memIntValue(tls *libc.TLS, pMem uintptr) (r Ti64) {
	var value Ti64
	value = 0
	_sqlite3Atoi64(tls, (*TMem)(unsafe.Pointer(pMem)).Fz, unsafe.Pointer(&value), (*TMem)(unsafe.Pointer(pMem)).Fn, (*TMem)(unsafe.Pointer(pMem)).Fenc)
	return value
}

var _memdb_g TMemFS

var _memdb_io_methods = Tsqlite3_io_methods{FiVersion: int32(3)}

var _misuse = [34]Tu16{98, 97, 100, 32, 112, 97, 114, 97, 109, 101, 116, 101, 114, 32, 111, 114, 32, 111, 116, 104, 101, 114, 32, 65, 80, 73, 32, 109, 105, 115, 117, 115, 101}

var _nullElement = THashElem{}

var _nullMem = TMem{Fflags: uint16(1)}

var _openBlob = [6]TVdbeOpList{0: {Fopcode: uint8(OP_TableLock)}, 1: {Fopcode: uint8(OP_OpenRead)}, 2: {Fopcode: uint8(OP_NotExists), Fp2: int8(5), Fp3: int8(1)}, 3: {Fopcode: uint8(OP_Column), Fp3: int8(1)}, 4: {Fopcode: uint8(OP_ResultRow), Fp1: int8(1)}, 5: {Fopcode: uint8(OP_Halt)}}

var _ops = [2]Tu8{0: uint8(TK_GE), 1: uint8(TK_LE)}

var _or_logic = [9]uint8{1: uint8(1), 2: uint8(2), 3: uint8(1), 4: uint8(1), 5: uint8(1), 6: uint8(2), 7: uint8(1), 8: uint8(2)}

var _outOfMem = [14]Tu16{0: uint16('o'), 1: uint16('u'), 2: uint16('t'), 3: uint16(' '), 4: uint16('o'), 5: uint16('f'), 6: uint16(' '), 7: uint16('m'), 8: uint16('e'), 9: uint16('m'), 10: uint16('o'), 11: uint16('r'), 12: uint16('y')}

func _pcache1FreePage(tls *libc.TLS, p uintptr) {
	var pCache uintptr
	pCache = (*TPgHdr1)(unsafe.Pointer(p)).FpCache
	if (*TPgHdr1)(unsafe.Pointer(p)).FisBulkLocal != 0 {
		(*TPgHdr1)(unsafe.Pointer(p)).FpNext = (*TPCache1)(unsafe.Pointer(pCache)).FpFree
		(*TPCache1)(unsafe.Pointer(pCache)).FpFree = p
	} else {
		_pcache1Free(tls, (*TPgHdr1)(unsafe.Pointer(p)).Fpage.FpBuf)
	}
	*(*uint32)(unsafe.Pointer((*TPCache1)(unsafe.Pointer(pCache)).FpnPurgeable)) = *(*uint32)(unsafe.Pointer((*TPCache1)(unsafe.Pointer(pCache)).FpnPurgeable)) - 1
}

func _pcache1MemSize(tls *libc.TLS, p uintptr) (r int32) {
	var iSize int32
	if p >= _pcache1_g.FpStart && p < _pcache1_g.FpEnd {
		return _pcache1_g.FszSlot
	} else {
		iSize = _sqlite3MallocSize(tls, p)
		return iSize
	}
	return r
}

func _pcache1PinPage(tls *libc.TLS, pPage uintptr) (r uintptr) {
	(*TPgHdr1)(unsafe.Pointer((*TPgHdr1)(unsafe.Pointer(pPage)).FpLruPrev)).FpLruNext = (*TPgHdr1)(unsafe.Pointer(pPage)).FpLruNext
	(*TPgHdr1)(unsafe.Pointer((*TPgHdr1)(unsafe.Pointer(pPage)).FpLruNext)).FpLruPrev = (*TPgHdr1)(unsafe.Pointer(pPage)).FpLruPrev
	(*TPgHdr1)(unsafe.Pointer(pPage)).FpLruNext = uintptr(0)
	(*TPCache1)(unsafe.Pointer((*TPgHdr1)(unsafe.Pointer(pPage)).FpCache)).FnRecyclable = (*TPCache1)(unsafe.Pointer((*TPgHdr1)(unsafe.Pointer(pPage)).FpCache)).FnRecyclable - 1
	return pPage
}

var _pcache1_g TPCacheGlobal

func _powerOfTen(tls *libc.TLS, p int32, pLo unsafe.Pointer) (r Tu64) {
	var g, n int32
	var lo Tu32
	var s, x Tu64
	if p < 0 {
		if p == -int32(1) {
			*(*Tu32)(pLo) = _aScaleLo[int32(13)]
			return _aScale[int32(13)]
		}
		g = p / 27
		n = p % 27
		if n != 0 {
			g = g - 1
			n = n + 27
		}
	} else {
		if p < 27 {
			*(*Tu32)(pLo) = uint32(0)
			return _aBase[p]
		} else {
			g = p / 27
			n = p % 27
		}
	}
	s = _aScale[g+13]
	if n == 0 {
		*(*Tu32)(pLo) = _aScaleLo[g+13]
		return s
	}
	x = _sqlite3Multiply160(tls, s, _aScaleLo[g+13], _aBase[n], unsafe.Pointer(&lo))
	if uint64(9223372036854775808)&x == 0 {
		x = x<<1 | uint64(lo>>int32(31)&uint32(1))
		lo = lo<<int32(1) | 1
	}
	*(*Tu32)(pLo) = lo
	return x
}

var _pragmaVtabModule = Tsqlite3_module{}

func _pwr10to2(tls *libc.TLS, p int32) (r int32) {
	return p * 108853 >> 15
}

func _pwr2to10(tls *libc.TLS, p int32) (r int32) {
	return p * 78913 >> 18
}

var _rbuvfs_io_methods = Tsqlite3_io_methods{FiVersion: int32(2)}

var _rbuvfs_io_methods1 = Tsqlite3_io_methods{FiVersion: int32(1)}

var _readCookie = [3]TVdbeOpList{0: {Fopcode: uint8(OP_Transaction)}, 1: {Fopcode: uint8(OP_ReadCookie), Fp2: int8(1)}, 2: {Fopcode: uint8(OP_ResultRow), Fp1: int8(1), Fp2: int8(1)}}

func _releasePage(tls *libc.TLS, pPage uintptr) {
	if pPage != 0 {
		_releasePageNotNull(tls, pPage)
	}
}

func _releasePageNotNull(tls *libc.TLS, pPage uintptr) {
	_sqlite3PagerUnrefNotNull(tls, (*TMemPage)(unsafe.Pointer(pPage)).FpDbPage)
}

var _rtreeModule = Tsqlite3_module{FiVersion: int32(4)}

var _sFts5Api = TFts5ExtensionApi{FiVersion: int32(4)}

var _sMutex = Tsqlite3_mutex_methods{}

var _sessions_strm_chunk_size = int32(SESSIONS_STRM_CHUNK_SIZE)

var _setCookie = [2]TVdbeOpList{0: {Fopcode: uint8(OP_Transaction), Fp2: int8(1)}, 1: {Fopcode: uint8(OP_SetCookie)}}

var _setMeta6 = [5]TVdbeOpList{0: {Fopcode: uint8(OP_Transaction), Fp2: int8(1)}, 1: {Fopcode: uint8(OP_ReadCookie), Fp2: int8(1), Fp3: int8(BTREE_LARGEST_ROOT_PAGE)}, 2: {Fopcode: uint8(OP_If), Fp1: int8(1)}, 3: {Fopcode: uint8(OP_Halt), Fp2: int8(OE_Abort)}, 4: {Fopcode: uint8(OP_SetCookie), Fp2: int8(BTREE_INCR_VACUUM)}}

var _sqlite3Apis = Tsqlite3_api_routines{}

var _sqlite3Autoext = Tsqlite3AutoExtList{}

var _sqlite3BlockedList = uintptr(0)

func _sqlite3BtreeLeave(tls *libc.TLS, p uintptr) {
	if (*TBtree)(unsafe.Pointer(p)).Fsharable != 0 {
		(*TBtree)(unsafe.Pointer(p)).FwantToLock = (*TBtree)(unsafe.Pointer(p)).FwantToLock - 1
		if (*TBtree)(unsafe.Pointer(p)).FwantToLock == 0 {
			_unlockBtreeMutex(tls, p)
		}
	}
}

func _sqlite3BtreePager(tls *libc.TLS, p uintptr) (r uintptr) {
	return (*TBtShared)(unsafe.Pointer((*TBtree)(unsafe.Pointer(p)).FpBt)).FpPager
}

var _sqlite3BuiltinExtensions = [5]uintptr{}

var _sqlite3BuiltinFunctions TFuncDefHash

var _sqlite3CtypeMap = [256]uint8{0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 1, 1, 1, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 128, 0, 64, 0, 0, 128, 0, 0, 0, 0, 0, 0, 0, 0, 12, 12, 12, 12, 12, 12, 12, 12, 12, 12, 0, 0, 0, 0, 0, 0, 0, 10, 10, 10, 10, 10, 10, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 128, 0, 0, 0, 64, 128, 42, 42, 42, 42, 42, 42, 34, 34, 34, 34, 34, 34, 34, 34, 34, 34, 34, 34, 34, 34, 34, 34, 34, 34, 34, 34, 0, 0, 0, 0, 0, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64, 64}

func _sqlite3DbFree__ccgo_gp(tls *libc.TLS, db unsafe.Pointer, p uintptr) {
	if p != 0 {
		_sqlite3DbFreeNN(tls, db, p)
	}
}

func _sqlite3DbMallocRaw(tls *libc.TLS, db uintptr, n Tu64) (r uintptr) {
	var p uintptr
	if db != 0 {
		return _sqlite3DbMallocRawNN(tls, db, n)
	}
	p = _sqlite3Malloc(tls, n)
	return p
}

func _sqlite3DbReallocOrFree(tls *libc.TLS, db uintptr, p uintptr, n Tu64) (r uintptr) {
	var pNew uintptr
	pNew = _sqlite3DbRealloc(tls, db, p, n)
	if !(pNew != 0) {
		_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), p)
	}
	return pNew
}

func _sqlite3ErrorToParser(tls *libc.TLS, db uintptr, errCode int32) (r int32) {
	var pParse, v1 uintptr
	var v2 bool
	if v2 = db == 0; !v2 {
		v1 = (*Tsqlite3)(unsafe.Pointer(db)).FpParse
		pParse = v1
	}
	if v2 || v1 == 0 {
		return errCode
	}
	(*TParse)(unsafe.Pointer(pParse)).Frc = errCode
	(*TParse)(unsafe.Pointer(pParse)).FnErr = (*TParse)(unsafe.Pointer(pParse)).FnErr + 1
	return errCode
}

func _sqlite3ExprDeferredDelete(tls *libc.TLS, pParse uintptr, pExpr uintptr) (r int32) {
	return libc.BoolInt32(uintptr(0) == _sqlite3ParserAddCleanup(tls, pParse, __ccgo_fp(callback_sqlite3ExprDeleteGeneric()), pExpr))
}

func _sqlite3FaultSim(tls *libc.TLS, iTest int32) (r int32) {
	var xCallback uintptr
	var v1 int32
	xCallback = _sqlite3Config.FxTestCallback
	if xCallback != 0 {
		v1 = (*(*func(*libc.TLS, int32) int32)(unsafe.Pointer(&struct{ uintptr }{xCallback})))(tls, iTest)
	} else {
		v1 = SQLITE_OK
	}
	return v1
}

func _sqlite3HashFind(tls *libc.TLS, pH unsafe.Pointer, pKey uintptr) (r uintptr) {
	return (*THashElem)(unsafe.Pointer(_findElementWithHash(tls, pH, pKey, nil))).Fdata
}

var _sqlite3Hooks = TBenignMallocHooks{}

func _sqlite3MPrintf(tls *libc.TLS, db uintptr, zFormat uintptr, va uintptr) (r uintptr) {
	var ap Tva_list
	var z uintptr
	ap = va
	z = _sqlite3VMPrintf(tls, db, zFormat, ap)
	return z
}

func _sqlite3MallocAlarm(tls *libc.TLS, nByte int32) {
	if _mem0.FalarmThreshold <= 0 {
		return
	}
	Xsqlite3_mutex_leave(tls, _mem0.Fmutex)
	Xsqlite3_release_memory(tls, nByte)
	Xsqlite3_mutex_enter(tls, _mem0.Fmutex)
}

func _sqlite3MallocSize(tls *libc.TLS, p uintptr) (r int32) {
	return (*(*func(*libc.TLS, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{_sqlite3Config.Fm.FxSize})))(tls, p)
}

func _sqlite3MemRealValueNoRC(tls *libc.TLS, pMem uintptr) (r1 float64) {
	var r float64
	_sqlite3MemRealValueRC(tls, unsafe.Pointer(pMem), unsafe.Pointer(&r))
	return r
}

func _sqlite3MemSetDefault(tls *libc.TLS) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	Xsqlite3_config(tls, int32(SQLITE_CONFIG_MALLOC), libc.VaList(bp+8, uintptr(unsafe.Pointer(&_defaultMethods))))
}

func _sqlite3Multiply160(tls *libc.TLS, a Tu64, aLo Tu32, b Tu64, pLo unsafe.Pointer) (r Tu64) {
	var r1, r2, r3, r4, x0, x0y0, x0y1, x1, x1y0, x1y1, x2, x2y0, x2y1, y0, y1 Tu64
	x2 = a >> 32
	x1 = a & 4294967295
	x0 = uint64(aLo)
	y1 = b >> 32
	y0 = b & 4294967295
	x2y1 = x2 * y1
	r4 = x2y1 >> 32
	x2y0 = x2 * y0
	x1y1 = x1 * y1
	r3 = x2y1&4294967295 + x2y0>>int32(32) + x1y1>>int32(32)
	x1y0 = x1 * y0
	x0y1 = x0 * y1
	r2 = x2y0&4294967295 + x1y1&4294967295 + x1y0>>int32(32) + x0y1>>int32(32)
	x0y0 = x0 * y0
	r1 = x1y0&4294967295 + x0y1&4294967295 + x0y0>>int32(32)
	r2 = r2 + r1>>32
	r3 = r3 + r2>>32
	*(*Tu32)(pLo) = uint32(r2 & 4294967295)
	return r4<<int32(32) + r3
}

func _sqlite3MutexAlloc(tls *libc.TLS, id int32) (r uintptr) {
	if !(_sqlite3Config.FbCoreMutex != 0) {
		return uintptr(0)
	}
	return (*(*func(*libc.TLS, int32) uintptr)(unsafe.Pointer(&struct{ uintptr }{_sqlite3Config.Fmutex.FxMutexAlloc})))(tls, id)
}

func _sqlite3NoopMutex(tls *libc.TLS) (r uintptr) {
	return uintptr(unsafe.Pointer(&_sMutex))
}

var _sqlite3OomStr = Tsqlite3_str{FaccError: uint8(SQLITE_NOMEM)}

var _sqlite3OpcodeProperty = [191]uint8{0, 0, 0, 0, 16, 0, 65, 0, 129, 1, 1, 129, 131, 131, 1, 1, 3, 3, 1, 18, 1, 201, 201, 201, 201, 73, 73, 73, 73, 201, 73, 193, 1, 65, 65, 193, 1, 1, 65, 65, 65, 65, 65, 38, 38, 65, 9, 35, 11, 129, 1, 3, 3, 11, 11, 11, 11, 11, 11, 1, 3, 3, 3, 1, 65, 1, 0, 0, 2, 2, 8, 0, 16, 16, 16, 0, 16, 0, 16, 16, 0, 0, 16, 16, 0, 0, 0, 2, 2, 2, 0, 0, 18, 30, 32, 64, 0, 0, 0, 16, 16, 0, 64, 38, 38, 38, 38, 38, 38, 38, 38, 38, 38, 64, 0, 18, 64, 64, 16, 64, 0, 0, 0, 64, 0, 64, 64, 16, 16, 0, 0, 0, 0, 0, 64, 0, 80, 0, 64, 4, 4, 0, 64, 80, 64, 16, 0, 0, 16, 0, 0, 0, 0, 0, 16, 0, 0, 6, 16, 0, 4, 26, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 64, 16, 80, 64, 0, 16, 16, 2, 18, 18}

func _sqlite3OsInit(tls *libc.TLS) (r int32) {
	var p uintptr
	p = Xsqlite3_malloc(tls, int32(10))
	if p == 0 {
		return int32(SQLITE_NOMEM)
	}
	Xsqlite3_free(tls, p)
	return Xsqlite3_os_init(tls)
}

func _sqlite3OsRead(tls *libc.TLS, id uintptr, pBuf uintptr, amt int32, offset Ti64) (r int32) {
	return (*(*func(*libc.TLS, uintptr, uintptr, int32, Tsqlite3_int64) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_io_methods)(unsafe.Pointer((*Tsqlite3_file)(unsafe.Pointer(id)).FpMethods)).FxRead})))(tls, id, pBuf, amt, offset)
}

func _sqlite3OsWrite(tls *libc.TLS, id uintptr, pBuf uintptr, amt int32, offset Ti64) (r int32) {
	return (*(*func(*libc.TLS, uintptr, uintptr, int32, Tsqlite3_int64) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_io_methods)(unsafe.Pointer((*Tsqlite3_file)(unsafe.Pointer(id)).FpMethods)).FxWrite})))(tls, id, pBuf, amt, offset)
}

func _sqlite3PCacheSetDefault(tls *libc.TLS) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	Xsqlite3_config(tls, int32(SQLITE_CONFIG_PCACHE2), libc.VaList(bp+8, uintptr(unsafe.Pointer(&_defaultMethods1))))
}

func _sqlite3PageFree(tls *libc.TLS, p uintptr) {
	_pcache1Free(tls, p)
}

func _sqlite3PageMalloc(tls *libc.TLS, sz int32) (r uintptr) {
	return _pcache1Alloc(tls, sz)
}

func _sqlite3PagerGet(tls *libc.TLS, pPager uintptr, pgno TPgno, ppPage uintptr, flags int32) (r int32) {
	return (*(*func(*libc.TLS, uintptr, TPgno, uintptr, int32) int32)(unsafe.Pointer(&struct{ uintptr }{(*TPager)(unsafe.Pointer(pPager)).FxGet})))(tls, pPager, pgno, ppPage, flags)
}

func _sqlite3PagerPageRefcount(tls *libc.TLS, pPage uintptr) (r int32) {
	return int32(_sqlite3PcachePageRefcount(tls, pPage))
}

func _sqlite3PcacheInitialize(tls *libc.TLS) (r int32) {
	if _sqlite3Config.Fpcache2.FxInit == 0 {
		_sqlite3PCacheSetDefault(tls)
	}
	return (*(*func(*libc.TLS, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{_sqlite3Config.Fpcache2.FxInit})))(tls, _sqlite3Config.Fpcache2.FpArg)
}

func _sqlite3PcachePageRefcount(tls *libc.TLS, p uintptr) (r Ti64) {
	return (*TPgHdr)(unsafe.Pointer(p)).FnRef
}

var _sqlite3PendingByte = int32(0x40000000)

var _sqlite3Prng Tsqlite3PrngType

func _sqlite3RCStrUnref(tls *libc.TLS, z uintptr) {
	var p uintptr
	p = z
	p -= 8
	if (*TRCStr)(unsafe.Pointer(p)).FnRCRef >= 2 {
		(*TRCStr)(unsafe.Pointer(p)).FnRCRef = (*TRCStr)(unsafe.Pointer(p)).FnRCRef - 1
	} else {
		Xsqlite3_free(tls, p)
	}
}

func _sqlite3RealToI64(tls *libc.TLS, r float64) (r1 Ti64) {
	if r < -libc.Float64FromFloat64(9.223372036854775e+18) {
		return int64(-9223372036854775808)
	}
	if r > +libc.Float64FromFloat64(9.223372036854775e+18) {
		return int64(9223372036854775807)
	}
	return int64(r)
}

func _sqlite3ReleaseTempRange(tls *libc.TLS, pParse uintptr, iReg int32, nReg int32) {
	if nReg == 1 {
		_sqlite3ReleaseTempReg(tls, pParse, iReg)
		return
	}
	if nReg > (*TParse)(unsafe.Pointer(pParse)).FnRangeReg {
		(*TParse)(unsafe.Pointer(pParse)).FnRangeReg = nReg
		(*TParse)(unsafe.Pointer(pParse)).FiRangeReg = iReg
	}
}

var _sqlite3SavedPrng Tsqlite3PrngType

var _sqlite3SharedCacheList = uintptr(0)

var _sqlite3SmallTypeSizes = [128]Tu8{0, 1, 2, 3, 4, 6, 8, 8, 0, 0, 0, 0, 0, 0, 1, 1, 2, 2, 3, 3, 4, 4, 5, 5, 6, 6, 7, 7, 8, 8, 9, 9, 10, 10, 11, 11, 12, 12, 13, 13, 14, 14, 15, 15, 16, 16, 17, 17, 18, 18, 19, 19, 20, 20, 21, 21, 22, 22, 23, 23, 24, 24, 25, 25, 26, 26, 27, 27, 28, 28, 29, 29, 30, 30, 31, 31, 32, 32, 33, 33, 34, 34, 35, 35, 36, 36, 37, 37, 38, 38, 39, 39, 40, 40, 41, 41, 42, 42, 43, 43, 44, 44, 45, 45, 46, 46, 47, 47, 48, 48, 49, 49, 50, 50, 51, 51, 52, 52, 53, 53, 54, 54, 55, 55, 56, 56, 57, 57}

var _sqlite3Stat = Tsqlite3StatType{}

var _sqlite3StdTypeLen = [6]uint8{0: uint8(3), 1: uint8(4), 2: uint8(3), 3: uint8(7), 4: uint8(4), 5: uint8(4)}

var _sqlite3TreeTrace = uint32(0)

var _sqlite3UpperToLower = [274]uint8{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112, 113, 114, 115, 116, 117, 118, 119, 120, 121, 122, 91, 92, 93, 94, 95, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112, 113, 114, 115, 116, 117, 118, 119, 120, 121, 122, 123, 124, 125, 126, 127, 128, 129, 130, 131, 132, 133, 134, 135, 136, 137, 138, 139, 140, 141, 142, 143, 144, 145, 146, 147, 148, 149, 150, 151, 152, 153, 154, 155, 156, 157, 158, 159, 160, 161, 162, 163, 164, 165, 166, 167, 168, 169, 170, 171, 172, 173, 174, 175, 176, 177, 178, 179, 180, 181, 182, 183, 184, 185, 186, 187, 188, 189, 190, 191, 192, 193, 194, 195, 196, 197, 198, 199, 200, 201, 202, 203, 204, 205, 206, 207, 208, 209, 210, 211, 212, 213, 214, 215, 216, 217, 218, 219, 220, 221, 222, 223, 224, 225, 226, 227, 228, 229, 230, 231, 232, 233, 234, 235, 236, 237, 238, 239, 240, 241, 242, 243, 244, 245, 246, 247, 248, 249, 250, 251, 252, 253, 254, 255, 1, 0, 0, 1, 1, 0, 0, 1, 0, 1, 0, 1, 1, 0, 1, 0, 0, 1}

var _sqlite3Utf8Trans1 = [64]uint8{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 0, 1, 2, 3, 4, 5, 6, 7, 0, 1, 2, 3, 0, 1}

func _sqlite3ValueFree(tls *libc.TLS, v uintptr) {
	if !(v != 0) {
		return
	}
	_sqlite3VdbeMemRelease(tls, v)
	_sqlite3DbFreeNN(tls, unsafe.Pointer((*TMem)(unsafe.Pointer(v)).Fdb), v)
}

func _sqlite3VdbeAddOp0(tls *libc.TLS, p uintptr, op int32) (r int32) {
	return _sqlite3VdbeAddOp3(tls, p, op, 0, 0, 0)
}

func _sqlite3VdbeAddOp1(tls *libc.TLS, p uintptr, op int32, p1 int32) (r int32) {
	return _sqlite3VdbeAddOp3(tls, p, op, p1, 0, 0)
}

func _sqlite3VdbeAddOp2(tls *libc.TLS, p uintptr, op int32, p1 int32, p2 int32) (r int32) {
	return _sqlite3VdbeAddOp3(tls, p, op, p1, p2, 0)
}

func _sqlite3VdbeChangeP2(tls *libc.TLS, p uintptr, addr int32, val int32) {
	(*TVdbeOp)(unsafe.Pointer(_sqlite3VdbeGetOp(tls, p, addr))).Fp2 = val
}

func _sqlite3VdbeCurrentAddr(tls *libc.TLS, p uintptr) (r int32) {
	return (*TVdbe)(unsafe.Pointer(p)).FnOp
}

func _sqlite3VdbeGoto(tls *libc.TLS, p uintptr, iDest int32) (r int32) {
	return _sqlite3VdbeAddOp3(tls, p, int32(OP_Goto), 0, iDest, 0)
}

func _sqlite3VdbeJumpHere(tls *libc.TLS, p uintptr, addr int32) {
	_sqlite3VdbeChangeP2(tls, p, addr, (*TVdbe)(unsafe.Pointer(p)).FnOp)
}

func _sqlite3VdbeLoadString(tls *libc.TLS, p uintptr, iDest int32, zStr uintptr) (r int32) {
	return _sqlite3VdbeAddOp4(tls, p, int32(OP_String8), 0, iDest, 0, zStr, 0)
}

func _sqlite3VdbeMemSetDouble(tls *libc.TLS, pMem uintptr, val float64) {
	_sqlite3VdbeMemSetNull(tls, pMem)
	if !(_sqlite3IsNaN(tls, val) != 0) {
		*(*float64)(unsafe.Pointer(pMem)) = val
		(*TMem)(unsafe.Pointer(pMem)).Fflags = uint16(MEM_Real)
	}
}

var _sqlite3WhereTrace = uint32(0)

var _sqlite3aEQb = uintptr(unsafe.Pointer(&_sqlite3UpperToLower)) + uintptr(209)

var _sqlite3aGTb = uintptr(unsafe.Pointer(&_sqlite3UpperToLower)) + uintptr(215)

var _sqlite3aLTb = uintptr(unsafe.Pointer(&_sqlite3UpperToLower)) + uintptr(203)

var _statemap = [8]Tu8{2: uint8(1), 3: uint8(1), 4: uint8(1), 5: uint8(3), 6: uint8(2), 7: uint8(1)}

var _totals = [12]Tu8{1: uint8(1), 2: uint8(3), 3: uint8(8), 4: uint8(18), 5: uint8(33), 6: uint8(53), 7: uint8(78), 8: uint8(103), 9: uint8(128), 10: uint8(178), 11: uint8(228)}

var _trans = [8][8]Tu8{0: {0: uint8(1), 2: uint8(2), 3: uint8(3), 4: uint8(4), 5: uint8(2), 6: uint8(2), 7: uint8(2)}, 1: {0: uint8(1), 1: uint8(1), 2: uint8(2), 3: uint8(3), 4: uint8(4), 5: uint8(2), 6: uint8(2), 7: uint8(2)}, 2: {0: uint8(1), 1: uint8(2), 2: uint8(2), 3: uint8(2), 4: uint8(2), 5: uint8(2), 6: uint8(2), 7: uint8(2)}, 3: {0: uint8(1), 1: uint8(3), 2: uint8(3), 3: uint8(2), 4: uint8(4), 5: uint8(2), 6: uint8(2), 7: uint8(2)}, 4: {0: uint8(1), 1: uint8(4), 2: uint8(2), 3: uint8(2), 4: uint8(2), 5: uint8(4), 6: uint8(5), 7: uint8(2)}, 5: {0: uint8(6), 1: uint8(5), 2: uint8(5), 3: uint8(5), 4: uint8(5), 5: uint8(5), 6: uint8(5), 7: uint8(5)}, 6: {0: uint8(6), 1: uint8(6), 2: uint8(5), 3: uint8(5), 4: uint8(5), 5: uint8(5), 6: uint8(5), 7: uint8(7)}, 7: {0: uint8(1), 1: uint8(7), 2: uint8(5), 3: uint8(5), 4: uint8(5), 5: uint8(5), 6: uint8(5), 7: uint8(5)}}

func _unlockBtreeMutex(tls *libc.TLS, p uintptr) {
	var pBt uintptr
	pBt = (*TBtree)(unsafe.Pointer(p)).FpBt
	Xsqlite3_mutex_leave(tls, (*TBtShared)(unsafe.Pointer(pBt)).Fmutex)
	(*TBtree)(unsafe.Pointer(p)).Flocked = uint8(0)
}

func _valueBytes(tls *libc.TLS, pVal uintptr, enc Tu8) (r int32) {
	var v1 int32
	if _valueToText(tls, pVal, enc) != 0 {
		v1 = (*Tsqlite3_value)(unsafe.Pointer(pVal)).Fn
	} else {
		v1 = 0
	}
	return v1
}

func _vdbeReleaseAndSetInt64(tls *libc.TLS, pMem uintptr, val Ti64) {
	_sqlite3VdbeMemSetNull(tls, pMem)
	*(*Ti64)(unsafe.Pointer(pMem)) = val
	(*TMem)(unsafe.Pointer(pMem)).Fflags = uint16(MEM_Int)
}

var _vfsFlags = int32(1054)

var _vfsList = uintptr(0)

func _vfsUnlink(tls *libc.TLS, pVfs uintptr) {
	var p uintptr
	if pVfs == 0 {
	} else {
		if _vfsList == pVfs {
			_vfsList = (*Tsqlite3_vfs)(unsafe.Pointer(pVfs)).FpNext
		} else {
			if _vfsList != 0 {
				p = _vfsList
				for (*Tsqlite3_vfs)(unsafe.Pointer(p)).FpNext != 0 && (*Tsqlite3_vfs)(unsafe.Pointer(p)).FpNext != pVfs {
					p = (*Tsqlite3_vfs)(unsafe.Pointer(p)).FpNext
				}
				if (*Tsqlite3_vfs)(unsafe.Pointer(p)).FpNext == pVfs {
					(*Tsqlite3_vfs)(unsafe.Pointer(p)).FpNext = (*Tsqlite3_vfs)(unsafe.Pointer(pVfs)).FpNext
				}
			}
		}
	}
}

var _vfs_template = Tsqlite3_vfs{FiVersion: int32(1)}

var _x = [32]uint8{10, 10, 9, 9, 8, 8, 7, 7, 7, 6, 6, 6, 5, 5, 5, 4, 4, 4, 4, 3, 3, 3, 3, 3, 3, 2, 2, 2, 2, 2, 2, 2}

var _yyFallback = [187]uint16{2: uint16(60), 3: uint16(60), 4: uint16(60), 5: uint16(60), 7: uint16(60), 8: uint16(60), 9: uint16(60), 11: uint16(60), 12: uint16(60), 13: uint16(60), 14: uint16(60), 18: uint16(60), 21: uint16(60), 26: uint16(60), 27: uint16(60), 28: uint16(60), 29: uint16(60), 30: uint16(60), 31: uint16(60), 32: uint16(60), 33: uint16(60), 34: uint16(60), 35: uint16(60), 36: uint16(60), 37: uint16(60), 38: uint16(60), 39: uint16(60), 40: uint16(60), 41: uint16(60), 42: uint16(60), 47: uint16(60), 48: uint16(60), 61: uint16(60), 62: uint16(60), 63: uint16(60), 64: uint16(60), 65: uint16(60), 66: uint16(60), 67: uint16(60), 68: uint16(60), 69: uint16(60), 70: uint16(60), 71: uint16(60), 72: uint16(60), 73: uint16(60), 74: uint16(60), 75: uint16(60), 76: uint16(60), 77: uint16(60), 78: uint16(60), 79: uint16(60), 80: uint16(60), 81: uint16(60), 82: uint16(60), 83: uint16(60), 84: uint16(60), 85: uint16(60), 86: uint16(60), 87: uint16(60), 88: uint16(60), 89: uint16(60), 90: uint16(60), 91: uint16(60), 92: uint16(60), 93: uint16(60), 94: uint16(60), 95: uint16(60), 96: uint16(60), 97: uint16(60), 98: uint16(60), 99: uint16(60), 100: uint16(60), 101: uint16(60)}

var _yyRuleInfoLhs = [412]uint16{191, 191, 190, 192, 193, 193, 193, 193, 192, 192, 192, 192, 192, 197, 199, 201, 201, 200, 200, 198, 198, 205, 205, 207, 207, 208, 210, 210, 210, 211, 215, 216, 217, 217, 217, 217, 217, 217, 217, 217, 217, 217, 217, 217, 217, 226, 226, 222, 222, 224, 224, 227, 227, 227, 227, 228, 228, 228, 228, 228, 225, 225, 229, 229, 229, 204, 231, 232, 232, 232, 232, 232, 235, 220, 220, 236, 236, 237, 237, 192, 239, 239, 192, 192, 192, 206, 206, 206, 241, 244, 244, 244, 242, 242, 254, 242, 256, 256, 245, 245, 245, 257, 246, 246, 246, 258, 258, 247, 247, 260, 260, 259, 259, 259, 259, 259, 202, 202, 240, 240, 265, 265, 265, 265, 261, 261, 261, 261, 262, 262, 262, 267, 263, 263, 251, 251, 233, 233, 221, 221, 221, 268, 268, 268, 249, 249, 250, 250, 252, 252, 252, 252, 192, 248, 248, 270, 270, 270, 270, 192, 271, 271, 271, 271, 192, 192, 274, 274, 274, 274, 274, 274, 275, 272, 272, 273, 273, 266, 266, 219, 219, 219, 219, 218, 218, 218, 219, 219, 219, 219, 219, 219, 219, 219, 219, 218, 219, 219, 219, 219, 219, 219, 219, 219, 219, 277, 219, 219, 219, 219, 219, 219, 219, 219, 219, 219, 219, 219, 278, 278, 219, 279, 279, 219, 219, 219, 219, 219, 219, 282, 282, 283, 283, 281, 264, 255, 255, 280, 280, 192, 284, 284, 223, 223, 234, 234, 285, 285, 192, 192, 192, 286, 286, 192, 192, 192, 192, 192, 213, 214, 192, 288, 290, 290, 290, 291, 291, 291, 293, 293, 289, 289, 295, 295, 294, 294, 294, 294, 219, 219, 238, 238, 238, 192, 192, 192, 297, 297, 192, 192, 192, 192, 192, 192, 298, 192, 192, 192, 192, 192, 192, 192, 192, 192, 300, 302, 303, 303, 304, 269, 269, 307, 307, 307, 306, 308, 243, 243, 309, 310, 311, 311, 311, 311, 311, 312, 312, 312, 316, 318, 318, 319, 319, 317, 317, 320, 320, 321, 321, 321, 253, 276, 276, 276, 315, 315, 314, 218, 187, 188, 188, 189, 189, 189, 194, 194, 194, 196, 196, 192, 205, 203, 203, 195, 195, 210, 211, 212, 212, 209, 209, 217, 217, 217, 204, 230, 230, 231, 235, 237, 241, 242, 257, 258, 267, 275, 219, 277, 281, 264, 287, 287, 287, 287, 287, 213, 292, 292, 295, 296, 296, 299, 299, 301, 301, 302, 305, 305, 305, 269, 309, 311}

var _yyRuleInfoNRhs = [412]int8{-1, -3, -1, -3, 0, -1, -1, -1, -2, -2, -2, -3, -5, -6, -1, 0, -3, -1, 0, -5, -2, 0, -3, -2, -1, -2, 0, -4, -6, -2, 0, 0, -2, -3, -4, -4, -4, -3, -3, -5, -2, -4, -4, -1, -2, -3, -4, 0, -1, 0, -2, -2, -3, -3, -3, -2, -2, -1, -1, -2, -3, -2, 0, -2, -2, 0, -1, -2, -7, -5, -5, -10, 0, 0, -3, 0, -2, -1, -1, -4, -2, 0, -9, -4, -1, -3, -4, -1, -3, -1, -2, -1, -9, -10, -4, -1, -5, -5, -1, -1, 0, 0, -5, -3, -5, -2, 0, 0, -2, -2, 0, -5, -6, -8, -6, -6, 0, -2, -1, -3, -1, -3, -3, -5, -1, -2, -3, -4, -2, -4, 0, 0, -3, -2, 0, -3, -5, -3, -1, -1, 0, -2, -2, 0, 0, -3, 0, -2, 0, -2, -4, -4, -6, 0, -2, 0, -2, -2, -4, -9, -5, -7, -3, -5, -7, -8, 0, -2, -12, -9, -5, -8, -2, -2, -1, 0, -3, -3, -1, -3, -1, -3, -5, -1, -1, -1, -1, -3, -6, -5, -8, -4, -6, -9, -5, -1, -5, -3, -3, -3, -3, -3, -3, -3, -3, -2, -3, -5, -2, -3, -3, -4, -6, -5, -2, -2, -2, -3, -1, -2, -5, -1, -2, -5, -3, -5, -5, -4, -5, -5, -4, -2, 0, 0, 0, -3, -1, 0, -3, -12, -1, 0, 0, -3, -5, -3, 0, -2, -4, -2, -3, -2, 0, -3, -5, -6, -5, -6, -2, -2, -5, -11, -1, -2, 0, -1, -1, -3, 0, -2, -3, -2, -3, -2, -9, -8, -6, -3, -4, -6, -1, -1, -1, -4, -6, -3, 0, -2, -1, -3, -1, -3, -6, -2, -7, -6, -8, -6, -9, -10, -11, -9, -1, -4, -8, 0, -1, -3, -1, -2, -3, -1, -2, -3, -6, -1, -1, -3, -3, -5, -5, -6, -4, -5, -2, 0, -3, -6, -1, -1, -2, -1, -2, -2, -2, 0, -2, -2, -2, -1, -2, -2, -1, -1, -4, -2, -5, -1, -1, -2, -1, -1, -2, -3, 0, -1, -2, -1, 0, -2, -1, -4, -2, -1, -1, -1, -1, -1, -1, -2, 0, -2, -4, -2, -2, -3, -1, 0, -1, -1, -1, -1, -2, -1, -1, 0, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, 0, -3, 0, -1, 0, 0, -1, -1, -3, -2, 0, -4, -2, 0, -1, -1}

var _yy_action = [2379]uint16{134, 131, 238, 290, 290, 1353, 593, 1332, 478, 1606, 593, 1315, 593, 7, 593, 1353, 590, 593, 579, 424, 1566, 134, 131, 238, 1318, 541, 478, 477, 575, 84, 84, 1005, 303, 84, 84, 51, 51, 63, 63, 1006, 84, 84, 498, 141, 142, 93, 442, 1254, 1254, 1085, 1088, 1075, 1075, 139, 139, 140, 140, 140, 140, 424, 296, 296, 498, 296, 296, 567, 553, 296, 296, 1306, 574, 1358, 1358, 590, 542, 579, 590, 574, 579, 548, 590, 1304, 579, 141, 142, 93, 576, 1254, 1254, 1085, 1088, 1075, 1075, 139, 139, 140, 140, 140, 140, 399, 478, 395, 6, 138, 138, 138, 138, 137, 137, 136, 136, 136, 135, 132, 463, 44, 342, 593, 305, 1127, 1280, 1, 1, 599, 2, 1284, 598, 1200, 1284, 1200, 330, 424, 158, 330, 1613, 158, 390, 116, 308, 1366, 51, 51, 1366, 138, 138, 138, 138, 137, 137, 136, 136, 136, 135, 132, 463, 141, 142, 93, 515, 1254, 1254, 1085, 1088, 1075, 1075, 139, 139, 140, 140, 140, 140, 1230, 329, 584, 296, 296, 212, 296, 296, 568, 568, 488, 143, 1072, 1072, 1086, 1089, 590, 1195, 579, 590, 340, 579, 140, 140, 140, 140, 133, 392, 564, 536, 1195, 250, 425, 1195, 250, 137, 137, 136, 136, 136, 135, 132, 463, 291, 138, 138, 138, 138, 137, 137, 136, 136, 136, 135, 132, 463, 966, 1230, 1231, 1230, 412, 965, 467, 412, 424, 467, 489, 357, 1611, 391, 138, 138, 138, 138, 137, 137, 136, 136, 136, 135, 132, 463, 463, 134, 131, 238, 555, 1076, 141, 142, 93, 593, 1254, 1254, 1085, 1088, 1075, 1075, 139, 139, 140, 140, 140, 140, 1317, 134, 131, 238, 424, 549, 1597, 1531, 333, 97, 83, 83, 140, 140, 140, 140, 138, 138, 138, 138, 137, 137, 136, 136, 136, 135, 132, 463, 141, 142, 93, 1657, 1254, 1254, 1085, 1088, 1075, 1075, 139, 139, 140, 140, 140, 140, 138, 138, 138, 138, 137, 137, 136, 136, 136, 135, 132, 463, 591, 1230, 958, 958, 138, 138, 138, 138, 137, 137, 136, 136, 136, 135, 132, 463, 44, 398, 547, 1306, 136, 136, 136, 135, 132, 463, 386, 593, 442, 595, 145, 595, 138, 138, 138, 138, 137, 137, 136, 136, 136, 135, 132, 463, 500, 1230, 112, 550, 460, 459, 51, 51, 424, 296, 296, 479, 334, 1259, 1230, 1231, 1230, 1599, 1261, 388, 312, 444, 590, 246, 579, 546, 1260, 271, 235, 329, 584, 551, 141, 142, 93, 429, 1254, 1254, 1085, 1088, 1075, 1075, 139, 139, 140, 140, 140, 140, 22, 22, 1230, 1262, 424, 1262, 216, 296, 296, 98, 1230, 1231, 1230, 264, 884, 45, 528, 525, 524, 1041, 590, 1269, 579, 421, 420, 393, 523, 44, 141, 142, 93, 498, 1254, 1254, 1085, 1088, 1075, 1075, 139, 139, 140, 140, 140, 140, 138, 138, 138, 138, 137, 137, 136, 136, 136, 135, 132, 463, 593, 1611, 561, 1230, 1231, 1230, 23, 264, 515, 200, 528, 525, 524, 127, 585, 509, 4, 355, 487, 506, 523, 593, 498, 84, 84, 134, 131, 238, 329, 584, 588, 1627, 138, 138, 138, 138, 137, 137, 136, 136, 136, 135, 132, 463, 19, 19, 435, 1230, 1460, 297, 297, 311, 424, 1565, 464, 1631, 599, 2, 1284, 437, 574, 1107, 590, 330, 579, 158, 582, 489, 357, 573, 593, 592, 1366, 409, 1274, 1230, 141, 142, 93, 1364, 1254, 1254, 1085, 1088, 1075, 1075, 139, 139, 140, 140, 140, 140, 389, 84, 84, 1062, 567, 1230, 313, 1523, 593, 125, 125, 970, 1230, 1231, 1230, 296, 296, 126, 46, 464, 594, 464, 296, 296, 1050, 1230, 218, 439, 590, 1604, 579, 84, 84, 7, 403, 590, 515, 579, 325, 417, 1230, 1231, 1230, 250, 138, 138, 138, 138, 137, 137, 136, 136, 136, 135, 132, 463, 1050, 1050, 1052, 1053, 35, 1275, 1230, 1231, 1230, 424, 1370, 993, 574, 371, 414, 274, 412, 1597, 467, 1302, 552, 451, 590, 543, 579, 1530, 1230, 1231, 1230, 1214, 201, 409, 1174, 141, 142, 93, 223, 1254, 1254, 1085, 1088, 1075, 1075, 139, 139, 140, 140, 140, 140, 296, 296, 1250, 593, 424, 296, 296, 236, 529, 296, 296, 515, 100, 590, 1600, 579, 48, 1605, 590, 1230, 579, 7, 590, 577, 579, 904, 84, 84, 141, 142, 93, 496, 1254, 1254, 1085, 1088, 1075, 1075, 139, 139, 140, 140, 140, 140, 138, 138, 138, 138, 137, 137, 136, 136, 136, 135, 132, 463, 1365, 1230, 296, 296, 1250, 115, 1275, 326, 233, 539, 1062, 40, 282, 127, 585, 590, 4, 579, 329, 584, 1230, 1231, 1230, 1598, 593, 388, 904, 1051, 1356, 1356, 588, 1050, 138, 138, 138, 138, 137, 137, 136, 136, 136, 135, 132, 463, 185, 593, 1230, 19, 19, 1230, 971, 1597, 424, 1651, 464, 129, 908, 1195, 1230, 1231, 1230, 1325, 443, 1050, 1050, 1052, 582, 1603, 149, 149, 1195, 7, 5, 1195, 1687, 410, 141, 142, 93, 1536, 1254, 1254, 1085, 1088, 1075, 1075, 139, 139, 140, 140, 140, 140, 1214, 397, 593, 1062, 424, 1536, 1538, 50, 901, 125, 125, 1230, 1231, 1230, 1230, 1231, 1230, 126, 1230, 464, 594, 464, 515, 1230, 1050, 84, 84, 3, 141, 142, 93, 924, 1254, 1254, 1085, 1088, 1075, 1075, 139, 139, 140, 140, 140, 140, 138, 138, 138, 138, 137, 137, 136, 136, 136, 135, 132, 463, 1050, 1050, 1052, 1053, 35, 442, 457, 532, 433, 1230, 1062, 1361, 540, 540, 1598, 925, 388, 7, 1129, 1230, 1231, 1230, 1129, 1536, 1230, 1231, 1230, 1051, 570, 1214, 593, 1050, 138, 138, 138, 138, 137, 137, 136, 136, 136, 135, 132, 463, 6, 185, 1195, 1230, 231, 593, 382, 992, 424, 151, 151, 510, 1213, 557, 482, 1195, 381, 160, 1195, 1050, 1050, 1052, 1230, 1231, 1230, 422, 593, 447, 84, 84, 593, 217, 141, 142, 93, 593, 1254, 1254, 1085, 1088, 1075, 1075, 139, 139, 140, 140, 140, 140, 1214, 19, 19, 593, 424, 19, 19, 442, 1063, 442, 19, 19, 1230, 1231, 1230, 515, 445, 458, 1597, 386, 315, 1175, 1685, 556, 1685, 450, 84, 84, 141, 142, 93, 505, 1254, 1254, 1085, 1088, 1075, 1075, 139, 139, 140, 140, 140, 140, 138, 138, 138, 138, 137, 137, 136, 136, 136, 135, 132, 463, 442, 1147, 454, 1597, 362, 1041, 593, 462, 1460, 1233, 47, 1393, 324, 565, 565, 115, 1148, 449, 7, 460, 459, 307, 375, 354, 593, 113, 593, 329, 584, 19, 19, 1149, 138, 138, 138, 138, 137, 137, 136, 136, 136, 135, 132, 463, 209, 1173, 563, 19, 19, 19, 19, 49, 424, 944, 1175, 1686, 1046, 1686, 218, 355, 484, 343, 210, 945, 569, 562, 1262, 1233, 1262, 490, 314, 423, 424, 1598, 1206, 388, 141, 142, 93, 440, 1254, 1254, 1085, 1088, 1075, 1075, 139, 139, 140, 140, 140, 140, 352, 316, 531, 316, 141, 142, 93, 549, 1254, 1254, 1085, 1088, 1075, 1075, 139, 139, 140, 140, 140, 140, 446, 10, 1598, 274, 388, 915, 281, 299, 383, 534, 378, 533, 269, 593, 1206, 587, 587, 587, 374, 293, 1579, 991, 1173, 302, 138, 138, 138, 138, 137, 137, 136, 136, 136, 135, 132, 463, 53, 53, 520, 1250, 593, 1147, 1576, 431, 138, 138, 138, 138, 137, 137, 136, 136, 136, 135, 132, 463, 1148, 301, 593, 1577, 593, 1307, 431, 54, 54, 593, 268, 593, 461, 461, 461, 1149, 347, 492, 424, 135, 132, 463, 1146, 1195, 474, 68, 68, 69, 69, 550, 332, 287, 21, 21, 55, 55, 1195, 581, 424, 1195, 309, 1250, 141, 142, 93, 119, 1254, 1254, 1085, 1088, 1075, 1075, 139, 139, 140, 140, 140, 140, 593, 237, 480, 1476, 141, 142, 93, 593, 1254, 1254, 1085, 1088, 1075, 1075, 139, 139, 140, 140, 140, 140, 344, 430, 346, 70, 70, 494, 991, 1132, 1132, 512, 56, 56, 1269, 593, 268, 593, 369, 374, 593, 481, 215, 384, 1624, 481, 138, 138, 138, 138, 137, 137, 136, 136, 136, 135, 132, 463, 71, 71, 72, 72, 225, 73, 73, 593, 138, 138, 138, 138, 137, 137, 136, 136, 136, 135, 132, 463, 586, 431, 593, 872, 873, 874, 593, 911, 593, 1602, 74, 74, 593, 7, 1460, 242, 593, 306, 424, 1578, 472, 306, 364, 219, 367, 75, 75, 430, 345, 57, 57, 58, 58, 432, 187, 59, 59, 593, 424, 61, 61, 1475, 141, 142, 93, 123, 1254, 1254, 1085, 1088, 1075, 1075, 139, 139, 140, 140, 140, 140, 424, 570, 62, 62, 141, 142, 93, 911, 1254, 1254, 1085, 1088, 1075, 1075, 139, 139, 140, 140, 140, 140, 161, 384, 1624, 1474, 141, 130, 93, 441, 1254, 1254, 1085, 1088, 1075, 1075, 139, 139, 140, 140, 140, 140, 267, 266, 265, 1460, 138, 138, 138, 138, 137, 137, 136, 136, 136, 135, 132, 463, 593, 1336, 593, 1269, 1460, 384, 1624, 231, 138, 138, 138, 138, 137, 137, 136, 136, 136, 135, 132, 463, 593, 163, 593, 76, 76, 77, 77, 593, 138, 138, 138, 138, 137, 137, 136, 136, 136, 135, 132, 463, 475, 593, 483, 78, 78, 20, 20, 1249, 424, 491, 79, 79, 495, 422, 295, 235, 1574, 38, 511, 896, 422, 335, 240, 422, 147, 147, 112, 593, 424, 593, 101, 222, 991, 142, 93, 455, 1254, 1254, 1085, 1088, 1075, 1075, 139, 139, 140, 140, 140, 140, 593, 39, 148, 148, 80, 80, 93, 551, 1254, 1254, 1085, 1088, 1075, 1075, 139, 139, 140, 140, 140, 140, 328, 923, 922, 64, 64, 502, 1656, 1005, 933, 896, 124, 422, 121, 254, 593, 1006, 593, 226, 593, 127, 585, 164, 4, 16, 138, 138, 138, 138, 137, 137, 136, 136, 136, 135, 132, 463, 588, 81, 81, 65, 65, 82, 82, 593, 138, 138, 138, 138, 137, 137, 136, 136, 136, 135, 132, 463, 593, 226, 237, 966, 464, 593, 298, 593, 965, 593, 66, 66, 593, 1170, 593, 411, 582, 353, 469, 115, 593, 471, 169, 173, 173, 593, 44, 991, 174, 174, 89, 89, 67, 67, 593, 85, 85, 150, 150, 1114, 1043, 593, 273, 86, 86, 1062, 593, 503, 171, 171, 593, 125, 125, 497, 593, 273, 336, 152, 152, 126, 1335, 464, 594, 464, 146, 146, 1050, 593, 545, 172, 172, 593, 1054, 165, 165, 256, 339, 156, 156, 127, 585, 1586, 4, 329, 584, 499, 358, 273, 115, 348, 155, 155, 930, 931, 153, 153, 588, 1114, 1050, 1050, 1052, 1053, 35, 1554, 521, 593, 270, 1008, 1009, 9, 593, 372, 593, 115, 593, 168, 593, 115, 593, 1110, 464, 270, 996, 964, 273, 129, 1645, 1214, 154, 154, 1054, 1404, 582, 88, 88, 90, 90, 87, 87, 52, 52, 60, 60, 1405, 504, 537, 559, 1179, 961, 507, 129, 558, 127, 585, 1126, 4, 1126, 1125, 894, 1125, 162, 1062, 963, 359, 129, 1401, 363, 125, 125, 588, 366, 368, 370, 1349, 1334, 126, 1333, 464, 594, 464, 377, 387, 1050, 1391, 1414, 1618, 1459, 1387, 1399, 208, 580, 1464, 1314, 464, 243, 516, 1305, 1293, 1384, 1292, 1294, 1638, 288, 170, 228, 582, 12, 408, 321, 322, 241, 323, 245, 1446, 1050, 1050, 1052, 1053, 35, 559, 304, 350, 351, 501, 560, 127, 585, 1441, 4, 1451, 1434, 310, 1450, 526, 1062, 1332, 415, 380, 232, 1527, 125, 125, 588, 1214, 1396, 356, 1526, 583, 126, 1397, 464, 594, 464, 1641, 535, 1050, 1581, 1395, 1269, 1583, 1582, 213, 402, 277, 214, 227, 464, 1573, 239, 1571, 1266, 1394, 434, 198, 100, 224, 96, 183, 582, 191, 485, 193, 486, 194, 195, 196, 519, 1050, 1050, 1052, 1053, 35, 559, 113, 252, 413, 1447, 558, 493, 13, 1455, 416, 1453, 1452, 14, 202, 1521, 1062, 1532, 508, 258, 106, 514, 125, 125, 99, 1214, 1543, 289, 260, 206, 126, 365, 464, 594, 464, 361, 517, 1050, 261, 448, 1295, 262, 418, 1352, 1351, 108, 1350, 1655, 1654, 1343, 915, 419, 1322, 233, 452, 319, 379, 1321, 453, 1623, 320, 1320, 275, 1653, 544, 276, 1609, 1608, 1342, 1050, 1050, 1052, 1053, 35, 1630, 1218, 466, 385, 456, 300, 1419, 144, 1418, 570, 407, 407, 406, 284, 404, 11, 1508, 881, 396, 120, 127, 585, 394, 4, 1214, 327, 114, 1375, 1374, 220, 247, 400, 338, 401, 554, 42, 1224, 588, 596, 283, 337, 285, 286, 188, 597, 1290, 1285, 175, 1558, 176, 1559, 1557, 1556, 159, 317, 229, 177, 868, 230, 91, 465, 464, 221, 331, 468, 1165, 470, 473, 94, 244, 95, 249, 189, 582, 1124, 1122, 341, 427, 190, 178, 1249, 179, 43, 192, 947, 349, 428, 1138, 197, 251, 180, 181, 436, 102, 182, 438, 103, 104, 199, 248, 1140, 253, 1062, 105, 255, 1137, 166, 24, 125, 125, 257, 1264, 273, 360, 513, 259, 126, 15, 464, 594, 464, 204, 883, 1050, 518, 263, 373, 381, 92, 585, 1130, 4, 203, 205, 426, 107, 522, 25, 26, 329, 584, 913, 572, 527, 376, 588, 926, 530, 109, 184, 318, 167, 110, 27, 538, 1050, 1050, 1052, 1053, 35, 1211, 1091, 17, 476, 111, 1181, 234, 292, 1180, 464, 294, 207, 994, 129, 1201, 272, 1000, 28, 1197, 29, 30, 582, 1199, 1205, 1214, 31, 1204, 32, 1186, 41, 566, 33, 1105, 211, 8, 115, 1092, 1090, 1094, 34, 278, 578, 1095, 117, 122, 118, 1145, 36, 18, 128, 1062, 1055, 895, 957, 37, 589, 125, 125, 279, 186, 280, 1646, 157, 405, 126, 1220, 464, 594, 464, 1218, 466, 1050, 1219, 300, 1281, 1281, 1281, 1281, 407, 407, 406, 284, 404, 1281, 1281, 881, 1281, 300, 1281, 1281, 571, 1281, 407, 407, 406, 284, 404, 1281, 247, 881, 338, 1281, 1281, 1050, 1050, 1052, 1053, 35, 337, 1281, 1281, 1281, 247, 1281, 338, 1281, 1281, 1281, 1281, 1281, 1281, 1281, 337, 1281, 1281, 1281, 1281, 1281, 1281, 1281, 1281, 1281, 1214, 1281, 1281, 1281, 1281, 1281, 1281, 249, 1281, 1281, 1281, 1281, 1281, 1281, 1281, 178, 1281, 1281, 43, 1281, 1281, 249, 1281, 1281, 1281, 1281, 1281, 1281, 1281, 178, 1281, 1281, 43, 1281, 1281, 248, 1281, 1281, 1281, 1281, 1281, 1281, 1281, 1281, 1281, 1281, 1281, 1281, 1281, 248, 1281, 1281, 1281, 1281, 1281, 1281, 1281, 1281, 1281, 1281, 1281, 1281, 1281, 1281, 1281, 1281, 1281, 1281, 1281, 1281, 426, 1281, 1281, 1281, 1281, 329, 584, 1281, 1281, 1281, 1281, 1281, 1281, 1281, 426, 1281, 1281, 1281, 1281, 329, 584, 1281, 1281, 1281, 1281, 1281, 1281, 1281, 1281, 476, 1281, 1281, 1281, 1281, 1281, 1281, 1281, 1281, 1281, 1281, 1281, 1281, 1281, 476}

var _yy_default = [600]uint16{1691, 1691, 1691, 1516, 1279, 1392, 1279, 1279, 1279, 1279, 1516, 1516, 1516, 1279, 1279, 1279, 1279, 1279, 1279, 1422, 1422, 1568, 1312, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1515, 1279, 1279, 1279, 1279, 1607, 1607, 1279, 1279, 1279, 1279, 1279, 1592, 1591, 1279, 1279, 1279, 1431, 1279, 1279, 1279, 1438, 1279, 1279, 1279, 1279, 1279, 1517, 1518, 1279, 1279, 1279, 1279, 1567, 1569, 1533, 1445, 1444, 1443, 1442, 1551, 1410, 1436, 1429, 1433, 1512, 1513, 1511, 1670, 1518, 1517, 1279, 1432, 1480, 1496, 1479, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1488, 1495, 1494, 1493, 1502, 1492, 1489, 1482, 1481, 1483, 1484, 1303, 1300, 1354, 1279, 1279, 1279, 1279, 1279, 1485, 1312, 1473, 1472, 1471, 1279, 1499, 1486, 1498, 1497, 1575, 1644, 1643, 1534, 1279, 1279, 1279, 1279, 1279, 1279, 1607, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1412, 1607, 1607, 1279, 1312, 1607, 1607, 1308, 1413, 1413, 1308, 1308, 1416, 1587, 1383, 1383, 1383, 1383, 1392, 1383, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1572, 1570, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1388, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1637, 1683, 1279, 1546, 1368, 1388, 1388, 1388, 1388, 1390, 1369, 1367, 1382, 1313, 1286, 1683, 1683, 1448, 1437, 1389, 1437, 1680, 1435, 1448, 1448, 1435, 1448, 1389, 1680, 1329, 1659, 1324, 1422, 1422, 1422, 1412, 1412, 1412, 1412, 1416, 1416, 1514, 1389, 1382, 1279, 1355, 1683, 1355, 1355, 1398, 1398, 1682, 1682, 1398, 1534, 1667, 1457, 1357, 1363, 1363, 1363, 1363, 1398, 1297, 1435, 1667, 1667, 1435, 1457, 1357, 1435, 1357, 1435, 1398, 1297, 1550, 1678, 1398, 1297, 1524, 1398, 1297, 1398, 1297, 1524, 1355, 1355, 1355, 1344, 1279, 1279, 1524, 1355, 1329, 1355, 1344, 1355, 1355, 1625, 1279, 1528, 1528, 1524, 1398, 1617, 1617, 1425, 1425, 1430, 1416, 1519, 1398, 1279, 1430, 1428, 1426, 1435, 1347, 1640, 1640, 1636, 1636, 1636, 1688, 1688, 1587, 1652, 1312, 1312, 1312, 1312, 1652, 1331, 1331, 1313, 1313, 1312, 1652, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1647, 1279, 1279, 1535, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1402, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1593, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1462, 1279, 1282, 1584, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1439, 1440, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1454, 1279, 1279, 1279, 1449, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1403, 1279, 1279, 1279, 1279, 1279, 1279, 1549, 1548, 1279, 1279, 1400, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1327, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1427, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1622, 1417, 1279, 1279, 1279, 1279, 1671, 1279, 1279, 1279, 1279, 1377, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1279, 1663, 1371, 1463, 1279, 1466, 1301, 1279, 1291, 1279, 1279}

var _yy_lookahead = [2566]uint16{277, 278, 279, 241, 242, 225, 195, 227, 195, 312, 195, 218, 195, 316, 195, 235, 254, 195, 256, 19, 297, 277, 278, 279, 218, 206, 213, 214, 206, 218, 219, 31, 206, 218, 219, 218, 219, 218, 219, 39, 218, 219, 195, 43, 44, 45, 195, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 19, 241, 242, 195, 241, 242, 195, 255, 241, 242, 195, 255, 237, 238, 254, 255, 256, 254, 255, 256, 264, 254, 207, 256, 43, 44, 45, 264, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 251, 287, 253, 215, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112, 113, 114, 82, 265, 195, 271, 11, 187, 188, 189, 190, 191, 192, 190, 87, 192, 89, 197, 19, 199, 197, 317, 199, 319, 25, 271, 206, 218, 219, 206, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112, 113, 114, 43, 44, 45, 195, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 60, 139, 140, 241, 242, 289, 241, 242, 309, 310, 294, 70, 47, 48, 49, 50, 254, 77, 256, 254, 195, 256, 55, 56, 57, 58, 59, 221, 88, 109, 90, 269, 240, 93, 269, 107, 108, 109, 110, 111, 112, 113, 114, 215, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112, 113, 114, 136, 117, 118, 119, 298, 141, 300, 298, 19, 300, 129, 130, 317, 318, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112, 113, 114, 114, 277, 278, 279, 146, 122, 43, 44, 45, 195, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 218, 277, 278, 279, 19, 19, 195, 286, 23, 68, 218, 219, 55, 56, 57, 58, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112, 113, 114, 43, 44, 45, 232, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112, 113, 114, 135, 60, 137, 138, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112, 113, 114, 82, 281, 206, 195, 109, 110, 111, 112, 113, 114, 195, 195, 195, 205, 22, 207, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112, 113, 114, 195, 60, 116, 117, 107, 108, 218, 219, 19, 241, 242, 121, 23, 116, 117, 118, 119, 306, 121, 308, 206, 234, 254, 15, 256, 195, 129, 259, 260, 139, 140, 145, 43, 44, 45, 200, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 218, 219, 60, 154, 19, 156, 265, 241, 242, 24, 117, 118, 119, 120, 21, 73, 123, 124, 125, 74, 254, 61, 256, 107, 108, 221, 133, 82, 43, 44, 45, 195, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112, 113, 114, 195, 317, 318, 117, 118, 119, 22, 120, 195, 22, 123, 124, 125, 19, 20, 284, 22, 128, 81, 288, 133, 195, 195, 218, 219, 277, 278, 279, 139, 140, 36, 195, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112, 113, 114, 218, 219, 62, 60, 195, 241, 242, 271, 19, 240, 60, 189, 190, 191, 192, 233, 255, 124, 254, 197, 256, 199, 72, 129, 130, 264, 195, 195, 206, 22, 23, 60, 43, 44, 45, 206, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 195, 218, 219, 101, 195, 60, 271, 162, 195, 107, 108, 109, 117, 118, 119, 241, 242, 115, 73, 117, 118, 119, 241, 242, 122, 60, 195, 266, 254, 312, 256, 218, 219, 316, 203, 254, 195, 256, 255, 208, 117, 118, 119, 269, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112, 113, 114, 154, 155, 156, 157, 158, 102, 117, 118, 119, 19, 242, 144, 255, 23, 206, 24, 298, 195, 300, 206, 195, 264, 254, 206, 256, 240, 117, 118, 119, 183, 22, 22, 23, 43, 44, 45, 151, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 241, 242, 60, 195, 19, 241, 242, 195, 23, 241, 242, 195, 152, 254, 310, 256, 243, 312, 254, 60, 256, 316, 254, 206, 256, 60, 218, 219, 43, 44, 45, 272, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112, 113, 114, 240, 60, 241, 242, 118, 25, 102, 255, 166, 167, 101, 22, 26, 19, 20, 254, 22, 256, 139, 140, 117, 118, 119, 306, 195, 308, 117, 118, 237, 238, 36, 122, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112, 113, 114, 195, 195, 60, 218, 219, 60, 109, 195, 19, 217, 60, 25, 23, 77, 117, 118, 119, 225, 233, 154, 155, 156, 72, 312, 218, 219, 90, 316, 22, 93, 303, 304, 43, 44, 45, 195, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 183, 195, 195, 101, 19, 213, 214, 243, 23, 107, 108, 117, 118, 119, 117, 118, 119, 115, 60, 117, 118, 119, 195, 60, 122, 218, 219, 22, 43, 44, 45, 35, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112, 113, 114, 154, 155, 156, 157, 158, 195, 255, 67, 195, 60, 101, 240, 311, 312, 306, 75, 308, 316, 29, 117, 118, 119, 33, 287, 117, 118, 119, 118, 146, 183, 195, 122, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112, 113, 114, 215, 195, 77, 60, 25, 195, 122, 144, 19, 218, 219, 66, 23, 88, 246, 90, 132, 25, 93, 154, 155, 156, 117, 118, 119, 257, 195, 131, 218, 219, 195, 265, 43, 44, 45, 195, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 183, 218, 219, 195, 19, 218, 219, 195, 23, 195, 218, 219, 117, 118, 119, 195, 233, 255, 195, 195, 233, 22, 23, 146, 25, 233, 218, 219, 43, 44, 45, 294, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112, 113, 114, 195, 12, 234, 195, 240, 74, 195, 255, 195, 60, 243, 262, 263, 311, 312, 25, 27, 19, 316, 107, 108, 265, 24, 265, 195, 150, 195, 139, 140, 218, 219, 42, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112, 113, 114, 233, 102, 67, 218, 219, 218, 219, 243, 19, 64, 22, 23, 23, 25, 195, 128, 129, 130, 233, 74, 233, 86, 154, 118, 156, 130, 265, 208, 19, 306, 95, 308, 43, 44, 45, 266, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 153, 230, 96, 232, 43, 44, 45, 19, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 114, 22, 306, 24, 308, 127, 120, 121, 122, 123, 124, 125, 126, 195, 147, 212, 213, 214, 132, 23, 195, 25, 102, 100, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112, 113, 114, 218, 219, 19, 60, 195, 12, 210, 211, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112, 113, 114, 27, 134, 195, 195, 195, 210, 211, 218, 219, 195, 47, 195, 212, 213, 214, 42, 16, 130, 19, 112, 113, 114, 23, 77, 195, 218, 219, 218, 219, 117, 163, 164, 218, 219, 218, 219, 90, 64, 19, 93, 153, 118, 43, 44, 45, 160, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 195, 119, 272, 276, 43, 44, 45, 195, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 78, 116, 80, 218, 219, 116, 144, 128, 129, 130, 218, 219, 61, 195, 47, 195, 16, 132, 195, 263, 195, 314, 315, 267, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112, 113, 114, 218, 219, 218, 219, 151, 218, 219, 195, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112, 113, 114, 210, 211, 195, 7, 8, 9, 195, 60, 195, 312, 218, 219, 195, 316, 195, 120, 195, 263, 19, 195, 125, 267, 78, 24, 80, 218, 219, 116, 162, 218, 219, 218, 219, 301, 302, 218, 219, 195, 19, 218, 219, 276, 43, 44, 45, 160, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 19, 146, 218, 219, 43, 44, 45, 118, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 165, 314, 315, 276, 43, 44, 45, 266, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 128, 129, 130, 195, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112, 113, 114, 195, 228, 195, 61, 195, 314, 315, 25, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112, 113, 114, 195, 22, 195, 218, 219, 218, 219, 195, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112, 113, 114, 195, 195, 246, 218, 219, 218, 219, 25, 19, 246, 218, 219, 246, 257, 259, 260, 195, 22, 266, 60, 257, 195, 120, 257, 218, 219, 116, 195, 19, 195, 150, 151, 25, 44, 45, 266, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 195, 54, 218, 219, 218, 219, 45, 145, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 246, 121, 122, 218, 219, 19, 23, 31, 25, 118, 159, 257, 161, 24, 195, 39, 195, 143, 195, 19, 20, 22, 22, 24, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112, 113, 114, 36, 218, 219, 218, 219, 218, 219, 195, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112, 113, 114, 195, 143, 119, 136, 60, 195, 22, 195, 141, 195, 218, 219, 195, 23, 195, 25, 72, 23, 131, 25, 195, 134, 23, 218, 219, 195, 82, 144, 218, 219, 218, 219, 218, 219, 195, 218, 219, 218, 219, 60, 23, 195, 25, 218, 219, 101, 195, 117, 218, 219, 195, 107, 108, 23, 195, 25, 195, 218, 219, 115, 228, 117, 118, 119, 218, 219, 122, 195, 19, 218, 219, 195, 60, 218, 219, 142, 195, 218, 219, 19, 20, 195, 22, 139, 140, 23, 23, 25, 25, 195, 218, 219, 7, 8, 218, 219, 36, 118, 154, 155, 156, 157, 158, 195, 23, 195, 25, 84, 85, 49, 195, 23, 195, 25, 195, 23, 195, 25, 195, 23, 60, 25, 23, 23, 25, 25, 142, 183, 218, 219, 118, 195, 72, 218, 219, 218, 219, 218, 219, 218, 219, 218, 219, 195, 195, 146, 86, 98, 23, 195, 25, 91, 19, 20, 154, 22, 156, 154, 23, 156, 25, 101, 23, 195, 25, 195, 195, 107, 108, 36, 195, 195, 195, 195, 228, 115, 195, 117, 118, 119, 195, 195, 122, 261, 195, 321, 195, 195, 195, 258, 238, 195, 195, 60, 299, 291, 195, 195, 258, 195, 195, 195, 290, 244, 216, 72, 245, 193, 258, 258, 299, 258, 299, 274, 154, 155, 156, 157, 158, 86, 247, 295, 248, 295, 91, 19, 20, 270, 22, 274, 270, 248, 274, 222, 101, 227, 274, 221, 231, 221, 107, 108, 36, 183, 262, 247, 221, 283, 115, 262, 117, 118, 119, 198, 116, 122, 220, 262, 61, 220, 220, 251, 247, 142, 251, 245, 60, 202, 299, 202, 38, 262, 202, 22, 152, 151, 296, 43, 72, 236, 18, 239, 202, 239, 239, 239, 18, 154, 155, 156, 157, 158, 86, 150, 201, 248, 275, 91, 248, 273, 236, 248, 275, 275, 273, 236, 248, 101, 286, 202, 201, 159, 63, 107, 108, 296, 183, 293, 202, 201, 22, 115, 202, 117, 118, 119, 292, 223, 122, 201, 65, 202, 201, 223, 220, 220, 22, 220, 226, 226, 229, 127, 223, 220, 166, 24, 285, 220, 222, 114, 315, 285, 220, 202, 220, 307, 92, 320, 320, 229, 154, 155, 156, 157, 158, 0, 1, 2, 223, 83, 5, 268, 149, 268, 146, 10, 11, 12, 13, 14, 22, 280, 17, 202, 159, 19, 20, 251, 22, 183, 282, 148, 252, 252, 250, 30, 249, 32, 248, 147, 25, 13, 36, 204, 196, 40, 196, 6, 302, 194, 194, 194, 209, 215, 209, 215, 215, 215, 224, 224, 216, 209, 4, 216, 215, 3, 60, 22, 122, 19, 122, 19, 125, 22, 15, 22, 71, 16, 72, 23, 23, 140, 305, 152, 79, 25, 131, 82, 143, 20, 16, 305, 1, 143, 145, 131, 131, 62, 54, 131, 37, 54, 54, 152, 99, 117, 34, 101, 54, 24, 1, 5, 22, 107, 108, 116, 76, 25, 162, 41, 142, 115, 24, 117, 118, 119, 116, 20, 122, 19, 126, 23, 132, 19, 20, 69, 22, 69, 22, 134, 22, 68, 22, 22, 139, 140, 60, 141, 68, 24, 36, 28, 97, 22, 37, 68, 23, 150, 34, 22, 154, 155, 156, 157, 158, 23, 23, 22, 163, 25, 23, 142, 23, 98, 60, 23, 22, 144, 25, 76, 34, 117, 34, 89, 34, 34, 72, 87, 76, 183, 34, 94, 34, 23, 22, 24, 34, 23, 25, 44, 25, 23, 23, 23, 22, 22, 25, 11, 143, 25, 143, 23, 22, 22, 22, 101, 23, 23, 136, 22, 25, 107, 108, 142, 25, 142, 142, 23, 15, 115, 1, 117, 118, 119, 1, 2, 122, 1, 5, 322, 322, 322, 322, 10, 11, 12, 13, 14, 322, 322, 17, 322, 5, 322, 322, 141, 322, 10, 11, 12, 13, 14, 322, 30, 17, 32, 322, 322, 154, 155, 156, 157, 158, 40, 322, 322, 322, 30, 322, 32, 322, 322, 322, 322, 322, 322, 322, 40, 322, 322, 322, 322, 322, 322, 322, 322, 322, 183, 322, 322, 322, 322, 322, 322, 71, 322, 322, 322, 322, 322, 322, 322, 79, 322, 322, 82, 322, 322, 71, 322, 322, 322, 322, 322, 322, 322, 79, 322, 322, 82, 322, 322, 99, 322, 322, 322, 322, 322, 322, 322, 322, 322, 322, 322, 322, 322, 99, 322, 322, 322, 322, 322, 322, 322, 322, 322, 322, 322, 322, 322, 322, 322, 322, 322, 322, 322, 322, 134, 322, 322, 322, 322, 139, 140, 322, 322, 322, 322, 322, 322, 322, 134, 322, 322, 322, 322, 139, 140, 322, 322, 322, 322, 322, 322, 322, 322, 163, 322, 322, 322, 322, 322, 322, 322, 322, 322, 322, 322, 322, 322, 163, 322, 322, 322, 322, 322, 322, 322, 322, 322, 322, 322, 322, 322, 322, 322, 322, 322, 322, 322, 322, 322, 322, 322, 322, 322, 322, 322, 322, 322, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187, 187}

var _yy_reduce_ofst = [424]int16{-67, 345, -64, -178, -181, 143, 435, -78, -183, 163, -185, 284, 384, -174, 189, 352, 440, 444, 493, -23, 227, -277, -1, 305, 561, 755, 759, 764, -189, 839, 857, 354, 484, 859, 631, 67, 734, 780, -187, 616, 581, 730, 891, 449, 588, 795, 836, -238, 287, -238, 287, -256, -256, -256, -256, -256, -256, -256, -256, -256, -256, -256, -256, -256, -256, -256, -256, -256, -256, -256, -256, -256, -256, -256, -256, -256, -256, -256, -256, -256, -256, -256, -256, -256, -256, -256, -256, -256, -256, -256, -256, 205, 582, 715, 958, 985, 1003, 1005, 1010, 1012, 1059, 1066, 1092, 1094, 1097, 1122, 1137, 1141, 1143, 1147, 1151, 1172, 1249, 1251, 1269, 1271, 1276, 1290, 1316, 1318, 1337, 1371, 1373, 1375, 1400, 1413, 1418, 1420, 1422, 1425, 1427, 1433, 1438, 1447, 1454, 1459, 1463, 1467, 1480, 1484, 1518, 1523, 1525, 1527, 1529, 1531, -256, -256, -256, -256, -256, -256, -256, -256, -256, -256, -256, 155, 210, -220, 86, -130, 943, 996, 402, -256, -113, 981, 1095, 1135, 395, -256, -256, -256, -256, 568, 568, 568, -4, -153, -133, 259, 306, -166, 523, -303, -126, 503, 503, -37, -149, 164, 690, 292, 412, 492, 651, 784, 332, 786, 841, 1149, 833, 1236, 792, 162, 796, 1253, 777, 288, 381, 380, 709, 487, 1027, 972, 1030, 1084, 991, 1120, -152, 1062, 692, 1240, 1247, 1250, 1239, 1306, -207, -194, 57, 180, 74, 315, 355, 376, 452, 488, 630, 693, 965, 1004, 1025, 1099, 1154, 1289, 1305, 1310, 1469, 1489, 984, 1494, 1502, 1516, 1544, 1556, 1557, 1562, 1576, 1578, 1579, 1583, 1584, 1585, 1586, 1217, 1440, 1554, 1589, 1593, 1594, 1530, 1597, 1599, 1600, 1539, 1472, 1601, 1560, 1604, 355, 1605, 1609, 1610, 1612, 1613, 1614, 1503, 1512, 1520, 1567, 1548, 1558, 1559, 1561, 1530, 1567, 1567, 1569, 1596, 1622, 1519, 1521, 1547, 1565, 1581, 1568, 1534, 1582, 1563, 1566, 1591, 1570, 1606, 1536, 1619, 1615, 1616, 1624, 1626, 1633, 1590, 1595, 1603, 1617, 1618, 1621, 1572, 1623, 1628, 1663, 1644, 1577, 1647, 1648, 1673, 1675, 1588, 1627, 1678, 1630, 1629, 1634, 1651, 1650, 1652, 1653, 1654, 1688, 1701, 1655, 1635, 1636, 1658, 1639, 1672, 1661, 1677, 1666, 1715, 1717, 1632, 1642, 1724, 1726, 1712, 1728, 1736, 1737, 1739, 1718, 1722, 1723, 1725, 1719, 1720, 1721, 1727, 1731, 1734, 1735, 1738, 1740, 1742, 1643, 1656, 1669, 1674, 1753, 1759, 1645, 1646, 1711, 1713, 1748, 1744, 1709, 1789, 1716, 1749, 1752, 1755, 1758, 1807, 1816, 1818, 1823, 1824, 1825, 1745, 1754, 1714, 1811, 1806, 1808, 1809, 1810, 1813, 1802, 1803, 1812, 1815, 1817, 1820}

var _yy_shift_ofst = [600]uint16{2201, 1973, 2215, 1552, 1552, 33, 368, 1668, 1741, 1814, 726, 726, 726, 265, 33, 33, 33, 33, 33, 0, 0, 216, 1349, 726, 726, 726, 726, 726, 726, 726, 726, 726, 726, 726, 726, 726, 726, 726, 272, 272, 111, 111, 316, 365, 516, 867, 867, 916, 916, 916, 916, 40, 112, 260, 364, 408, 512, 617, 661, 765, 809, 913, 957, 1061, 1081, 1195, 1215, 1329, 1349, 1349, 1349, 1349, 1349, 1349, 1349, 1349, 1349, 1349, 1349, 1349, 1349, 1349, 1349, 1349, 1349, 1349, 1369, 1349, 1473, 1493, 1493, 473, 1974, 2082, 726, 726, 726, 726, 726, 726, 726, 726, 726, 726, 726, 726, 726, 726, 726, 726, 726, 726, 726, 726, 726, 726, 726, 726, 726, 726, 726, 726, 726, 726, 726, 726, 726, 726, 726, 726, 726, 726, 726, 726, 726, 726, 726, 726, 726, 726, 726, 726, 726, 726, 726, 726, 138, 232, 232, 232, 232, 232, 232, 232, 188, 99, 242, 718, 416, 1159, 867, 867, 940, 940, 867, 1103, 417, 574, 574, 574, 611, 139, 139, 2379, 2379, 1026, 1026, 1026, 536, 466, 466, 466, 466, 1017, 1017, 849, 718, 971, 1060, 867, 867, 867, 867, 867, 867, 867, 867, 867, 867, 867, 867, 867, 867, 867, 867, 867, 867, 867, 261, 712, 712, 867, 108, 1142, 1142, 977, 1108, 1108, 977, 977, 1243, 2379, 2379, 2379, 2379, 2379, 2379, 2379, 641, 789, 789, 635, 366, 721, 673, 782, 494, 787, 829, 867, 867, 867, 867, 867, 867, 867, 867, 867, 867, 867, 959, 867, 867, 867, 867, 867, 867, 867, 867, 867, 867, 867, 867, 867, 867, 820, 820, 820, 867, 867, 867, 1136, 867, 867, 867, 1119, 1007, 867, 1169, 867, 867, 867, 867, 867, 867, 867, 867, 1225, 1153, 869, 196, 618, 618, 618, 618, 1491, 196, 196, 91, 339, 1326, 1386, 383, 1163, 1364, 1426, 1364, 1538, 903, 1163, 1163, 903, 1163, 1426, 1538, 1018, 1535, 1241, 1528, 1528, 1528, 1394, 1394, 1394, 1394, 762, 762, 1403, 1466, 1475, 1551, 1746, 1805, 1746, 1746, 1729, 1729, 1840, 1840, 1729, 1730, 1732, 1859, 1842, 1870, 1870, 1870, 1870, 1729, 1876, 1751, 1732, 1732, 1751, 1859, 1842, 1751, 1842, 1751, 1729, 1876, 1760, 1857, 1729, 1876, 1906, 1729, 1876, 1729, 1876, 1906, 1746, 1746, 1746, 1873, 1922, 1922, 1906, 1746, 1822, 1746, 1873, 1746, 1746, 1786, 1929, 1843, 1843, 1906, 1729, 1872, 1872, 1894, 1894, 1831, 1836, 1966, 1729, 1833, 1831, 1851, 1860, 1751, 1983, 1996, 1996, 2009, 2009, 2009, 2379, 2379, 2379, 2379, 2379, 2379, 2379, 2379, 2379, 2379, 2379, 2379, 2379, 2379, 2379, 136, 1063, 1196, 530, 636, 1274, 1300, 1443, 1598, 1495, 1479, 967, 1083, 1602, 463, 1625, 1638, 1670, 1541, 1671, 1689, 1696, 1277, 1432, 1693, 808, 1700, 1607, 1657, 1587, 1704, 1707, 1631, 1708, 1733, 1608, 1611, 1743, 1747, 1620, 1592, 2026, 2030, 2013, 1914, 2018, 1916, 2020, 2019, 2021, 1915, 2027, 2029, 2024, 2025, 1909, 1899, 1923, 2028, 2028, 1913, 2037, 1917, 2042, 2059, 1918, 1932, 2028, 1933, 2003, 2031, 2028, 1919, 2012, 2015, 2016, 2022, 1936, 1956, 2040, 2053, 2077, 2074, 2058, 1967, 1924, 2034, 2060, 2036, 2008, 2046, 1946, 1978, 2066, 2075, 2078, 1968, 1972, 2084, 2041, 2086, 2088, 2076, 2089, 2048, 2054, 2093, 2023, 2091, 2099, 2055, 2085, 2101, 2092, 1975, 2105, 2110, 2111, 2112, 2115, 2113, 2043, 1997, 2117, 2120, 2032, 2114, 2122, 2001, 2121, 2116, 2118, 2119, 2124, 2062, 2071, 2068, 2123, 2080, 2065, 2126, 2138, 2140, 2139, 2141, 2143, 2130, 2033, 2035, 2142, 2121, 2146, 2147, 2148, 2150, 2149, 2152, 2156, 2151, 2164, 2158, 2159, 2161, 2162, 2160, 2165, 2163, 2050, 2049, 2051, 2052, 2167, 2172, 2181, 2197, 2204}

var _zValue = [256]int8{-1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, -1, -1, -1, -1, -1, -1, -1, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, -1, -1, -1, -1, 36, -1, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, -1, -1, -1, 63, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1}

var _zero = [4]Tu8{}

var _zeroItem = TExprList_item{}

var _zerobyte Tu8

const etCHARX = 8

const etDECIMAL = 16

const etDYNSTRING = 6

const etESCAPE_J = 18

const etESCAPE_Q = 10

const etESCAPE_j = 17

const etESCAPE_q = 9

const etESCAPE_w = 14

const etEXP = 2

const etFLOAT = 1

const etGENERIC = 3

const etINVALID = 19

const etORDINAL = 15

const etPERCENT = 7

const etPOINTER = 13

const etRADIX = 0

const etSIZE = 4

const etSRCITEM = 12

const etSTRING = 5

const etTOKEN = 11

var mu sync.Mutex

type sqlite3_mutex_methods = Tsqlite3_mutex_methods

const PROXY_HOSTIDLEN = 16

type TafpLockingContext = struct {
	Freserved int32
	FdbPath   uintptr
}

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

func Xsqlite3_os_init(tls *libc.TLS) (r int32) {
	var i uint32
	i = uint32(0)
	for {
		if !(uint64(i) < uint64(1512)/uint64(168)) {
			break
		}
		Xsqlite3_vfs_register(tls, uintptr(unsafe.Pointer(&_aVfs))+uintptr(i)*168, libc.BoolInt32(i == 0))
		goto _1
	_1:
		;
		i = i + 1
	}
	_unixBigLock = _sqlite3MutexAlloc(tls, int32(SQLITE_MUTEX_STATIC_VFS1))
	return SQLITE_OK
}

func Xsqlite3_sourceid(tls *libc.TLS) (r uintptr) {
	return __ccgo_ts + 43202
}

func Xsqlite3_str_append(tls *libc.TLS, p uintptr, z uintptr, N int32) {
	if (*Tsqlite3_str)(unsafe.Pointer(p)).FnChar+uint32(N) >= (*Tsqlite3_str)(unsafe.Pointer(p)).FnAlloc {
		_enlargeAndAppend(tls, p, z, N)
	} else {
		if N != 0 {
			*(*Tu32)(unsafe.Pointer(p + 24)) += uint32(N)
			libc.X__builtin___memcpy_chk(tls, (*Tsqlite3_str)(unsafe.Pointer(p)).FzText+uintptr((*Tsqlite3_str)(unsafe.Pointer(p)).FnChar-uint32(N)), z, uint64(N), ^t__predefined_size_t(0))
		}
	}
}

func Xsqlite3_str_vappendf(tls *libc.TLS, pAccum uintptr, fmt uintptr, ap Tva_list) {
	bp := tls.Alloc(128)
	defer tls.Free(128)
	var adj, c, e2, exp, iRound, idx, ii, j, nOut, needQuote, nn2, nn3, x, v2, v3 int32
	var bArgList, base Tu8
	var bufpt, cset, escarg, escarg1, infop, pArgList, pExpr, pItem, pSel, pToken, pre, z, zExtra, zOut, zz, v4 uintptr
	var cThousand, done, flag_alternateform, flag_altform2, flag_dp, flag_leftjustify, flag_long, flag_prefix, flag_rtz, flag_zeropad, xtype, v5, v6, v7, v8, v9 TetByte
	var ch, px, wx uint32
	var ch1, v93 uint8
	var ch2, prefix, q, x1, v56 int8
	var i, i1, iStart, ii1, ix, j1, j2, k, length, n2, nBack, nCopyBytes, nCtrl, nPad, nPrior, nn, nn1, precision, px1, szBufNeeded, v, width, v60 Ti64
	var len1, n1, sp Tsqlite3_int64
	var longvalue Tsqlite_uint64
	var n Tu64
	var realvalue float64
	var v12 bool
	var v18 int64
	var _ [70]int8
	var _ TFpDecode
	xtype = uint8(etINVALID)
	zExtra = uintptr(0)
	pArgList = uintptr(0)
	bufpt = uintptr(0)
	if int32((*Tsqlite3_str)(unsafe.Pointer(pAccum)).FprintfFlags)&2 != 0 {
		pArgList = libc.VaUintptr(&ap)
		bArgList = uint8(1)
	} else {
		bArgList = uint8(0)
	}
	for {
		v2 = int32(*(*int8)(unsafe.Pointer(fmt)))
		c = v2
		if !(v2 != 0) {
			break
		}
		if c != 37 {
			bufpt = fmt
			fmt = libc.Xstrchr(tls, fmt, int32('%'))
			if fmt == 0 {
				fmt = bufpt + uintptr(libc.Xstrlen(tls, bufpt))
			}
			_sqlite3StrAppend64(tls, pAccum, bufpt, int64(fmt)-int64(bufpt))
			if int32(*(*int8)(unsafe.Pointer(fmt))) == 0 {
				break
			}
		}
		fmt = fmt + 1
		v4 = fmt
		v2 = int32(*(*int8)(unsafe.Pointer(v4)))
		c = v2
		if v2 == 0 {
			Xsqlite3_str_append(tls, pAccum, __ccgo_ts+1714, int32(1))
			break
		}
		v9 = uint8(0)
		flag_zeropad = v9
		v8 = v9
		flag_altform2 = v8
		v7 = v8
		flag_alternateform = v7
		v6 = v7
		cThousand = v6
		v5 = v6
		flag_prefix = v5
		flag_leftjustify = v5
		done = uint8(0)
		width = 0
		flag_long = uint8(0)
		precision = int64(-int32(1))
		for {
			switch c {
			case int32('-'):
				flag_leftjustify = uint8(1)
			case int32('+'):
				flag_prefix = uint8('+')
			case int32(' '):
				flag_prefix = uint8(' ')
			case int32('#'):
				flag_alternateform = uint8(1)
			case int32('!'):
				flag_altform2 = uint8(1)
			case int32('0'):
				flag_zeropad = uint8(1)
			case int32(','):
				cThousand = uint8(',')
			default:
				done = uint8(1)
			case int32('l'):
				flag_long = uint8(1)
				fmt = fmt + 1
				v4 = fmt
				c = int32(*(*int8)(unsafe.Pointer(v4)))
				if c == 108 {
					fmt = fmt + 1
					v4 = fmt
					c = int32(*(*int8)(unsafe.Pointer(v4)))
					flag_long = uint8(2)
				}
				done = uint8(1)
			case int32('1'):
				fallthrough
			case int32('2'):
				fallthrough
			case int32('3'):
				fallthrough
			case int32('4'):
				fallthrough
			case int32('5'):
				fallthrough
			case int32('6'):
				fallthrough
			case int32('7'):
				fallthrough
			case int32('8'):
				fallthrough
			case int32('9'):
				wx = uint32(c - 48)
				for {
					fmt = fmt + 1
					v4 = fmt
					v2 = int32(*(*int8)(unsafe.Pointer(v4)))
					c = v2
					if !(v2 >= 48 && c <= 57) {
						break
					}
					wx = wx*10 + uint32(c) - 48
				}
				width = int64(wx & 2147483647)
				if c != 46 && c != 108 {
					done = uint8(1)
				} else {
					fmt = fmt - 1
				}
			case int32('*'):
				if bArgList != 0 {
					width = int64(int32(_getIntArg(tls, pArgList)))
				} else {
					width = int64(libc.VaInt32(&ap))
				}
				if width < 0 {
					flag_leftjustify = uint8(1)
					if width >= -2147483647 {
						v18 = -width
					} else {
						v18 = 0
					}
					width = v18
				}
				v2 = int32(*(*int8)(unsafe.Pointer(fmt + 1)))
				c = v2
				if v2 != 46 && c != 108 {
					fmt = fmt + 1
					v4 = fmt
					c = int32(*(*int8)(unsafe.Pointer(v4)))
					done = uint8(1)
				}
			case int32('.'):
				fmt = fmt + 1
				v4 = fmt
				c = int32(*(*int8)(unsafe.Pointer(v4)))
				if c == 42 {
					if bArgList != 0 {
						precision = int64(int32(_getIntArg(tls, pArgList)))
					} else {
						precision = int64(libc.VaInt32(&ap))
					}
					if precision < 0 {
						if precision >= -2147483647 {
							v18 = -precision
						} else {
							v18 = int64(-int32(1))
						}
						precision = v18
					}
					fmt = fmt + 1
					v4 = fmt
					c = int32(*(*int8)(unsafe.Pointer(v4)))
				} else {
					px = uint32(0)
					for c >= 48 && c <= 57 {
						px = px*10 + uint32(c) - 48
						fmt = fmt + 1
						v4 = fmt
						c = int32(*(*int8)(unsafe.Pointer(v4)))
					}
					precision = int64(px & 2147483647)
				}
				if c == 108 {
					fmt = fmt - 1
				} else {
					done = uint8(1)
				}
				break
			}
			goto _13
		_13:
			;
			if v12 = !(done != 0); v12 {
				fmt = fmt + 1
				v4 = fmt
				v2 = int32(*(*int8)(unsafe.Pointer(v4)))
				c = v2
			}
			if !(v12 && v2 != 0) {
				break
			}
		}
		idx = int32(uint32(c) % 25)
		if v12 = int32(_fmtinfo[idx].Ffmttype) == c; !v12 {
			v2 = int32(_fmtinfo[idx].FiNxt)
			idx = v2
		}
		if v12 || int32(_fmtinfo[v2].Ffmttype) == c {
			infop = uintptr(unsafe.Pointer(&_fmtinfo)) + uintptr(idx)*7
			xtype = (*Tet_info)(unsafe.Pointer(infop)).Ftype1
		} else {
			infop = uintptr(unsafe.Pointer(&_fmtinfo))
			xtype = uint8(etINVALID)
		}
		switch int32(xtype) {
		case int32(etPOINTER):
			goto _27
		case etRADIX:
			goto _28
		case int32(etORDINAL):
			goto _29
		case int32(etDECIMAL):
			goto _30
		case int32(etGENERIC):
			goto _31
		case int32(etEXP):
			goto _32
		case int32(etFLOAT):
			goto _33
		case int32(etSIZE):
			goto _34
		case int32(etPERCENT):
			goto _35
		case int32(etCHARX):
			goto _36
		case int32(etDYNSTRING):
			goto _37
		case int32(etSTRING):
			goto _38
		case int32(etESCAPE_J):
			goto _39
		case int32(etESCAPE_j):
			goto _40
		case int32(etESCAPE_w):
			goto _41
		case int32(etESCAPE_Q):
			goto _42
		case int32(etESCAPE_q):
			goto _43
		case int32(etTOKEN):
			goto _44
		case int32(etSRCITEM):
			goto _45
		default:
			goto _46
		}
		goto _47
	_27:
		;
		flag_long = uint8(2)
	_29:
		;
	_28:
		;
		cThousand = uint8(0)
	_30:
		;
		if int32((*Tet_info)(unsafe.Pointer(infop)).Fflags)&1 != 0 {
			if bArgList != 0 {
				v = _getIntArg(tls, pArgList)
			} else {
				if flag_long != 0 {
					if int32(flag_long) == 2 {
						v = libc.VaInt64(&ap)
					} else {
						v = int64(libc.VaInt64(&ap))
					}
				} else {
					v = int64(libc.VaInt32(&ap))
				}
			}
			if v < 0 {
				longvalue = uint64(^v)
				longvalue = longvalue + 1
				prefix = int8('-')
			} else {
				longvalue = uint64(v)
				prefix = int8(flag_prefix)
			}
		} else {
			if bArgList != 0 {
				longvalue = uint64(_getIntArg(tls, pArgList))
			} else {
				if flag_long != 0 {
					if int32(flag_long) == 2 {
						longvalue = libc.VaUint64(&ap)
					} else {
						longvalue = uint64(libc.VaUint64(&ap))
					}
				} else {
					longvalue = uint64(libc.VaUint32(&ap))
				}
			}
			prefix = 0
		}
		if longvalue == 0 {
			flag_alternateform = uint8(0)
		}
		if flag_zeropad != 0 && precision < width-libc.BoolInt64(int32(prefix) != int32(0)) {
			precision = width - libc.BoolInt64(int32(prefix) != int32(0))
		}
		if precision < int64(int32(60)-int32(70)/int32(3)) {
			nOut = int32(SQLITE_PRINT_BUF_SIZE)
			zOut = bp
		} else {
			n = uint64(precision) + 10
			if cThousand != 0 {
				n = n + uint64(precision/3)
			}
			v4 = _printfTempBuf(tls, pAccum, int64(n))
			zExtra = v4
			zOut = v4
			if zOut == 0 {
				return
			}
			nOut = int32(n)
		}
		bufpt = zOut + uintptr(nOut-1)
		if int32(xtype) == 15 {
			x = int32(longvalue % uint64(10))
			if x >= 4 || longvalue/10%10 == 1 {
				x = 0
			}
			bufpt = bufpt - 1
			v4 = bufpt
			*(*int8)(unsafe.Pointer(v4)) = _zOrd[x*2+1]
			bufpt = bufpt - 1
			v4 = bufpt
			*(*int8)(unsafe.Pointer(v4)) = _zOrd[x*2]
		}
		cset = uintptr(unsafe.Pointer(&_aDigits)) + uintptr((*Tet_info)(unsafe.Pointer(infop)).Fcharset)
		base = (*Tet_info)(unsafe.Pointer(infop)).Fbase
		for cond := true; cond; cond = longvalue > 0 {
			bufpt = bufpt - 1
			v4 = bufpt
			*(*int8)(unsafe.Pointer(v4)) = *(*int8)(unsafe.Pointer(cset + uintptr(longvalue%uint64(base))))
			longvalue = longvalue / uint64(base)
		}
		length = t__predefined_ptrdiff_t(zOut+uintptr(nOut-1)) - int64(bufpt)
		if precision > length {
			nn = precision - length
			bufpt = bufpt - uintptr(nn)
			libc.X__builtin___memset_chk(tls, bufpt, int32('0'), uint64(nn), ^t__predefined_size_t(0))
			length = precision
		}
		if cThousand != 0 {
			nn1 = (length - 1) / 3
			ix = (length-1)%3 + 1
			bufpt = bufpt - uintptr(nn1)
			ii = 0
			for {
				if !(nn1 > 0) {
					break
				}
				*(*int8)(unsafe.Pointer(bufpt + uintptr(ii))) = *(*int8)(unsafe.Pointer(bufpt + uintptr(int64(ii)+nn1)))
				ix = ix - 1
				if ix == 0 {
					ii = ii + 1
					v2 = ii
					*(*int8)(unsafe.Pointer(bufpt + uintptr(v2))) = int8(cThousand)
					nn1 = nn1 - 1
					ix = int64(3)
				}
				goto _52
			_52:
				;
				ii = ii + 1
			}
		}
		if prefix != 0 {
			bufpt = bufpt - 1
			v4 = bufpt
			*(*int8)(unsafe.Pointer(v4)) = prefix
		}
		if flag_alternateform != 0 && (*Tet_info)(unsafe.Pointer(infop)).Fprefix != 0 {
			pre = uintptr(unsafe.Pointer(&_aPrefix)) + uintptr((*Tet_info)(unsafe.Pointer(infop)).Fprefix)
			for {
				v56 = *(*int8)(unsafe.Pointer(pre))
				x1 = v56
				if !(int32(v56) != 0) {
					break
				}
				bufpt = bufpt - 1
				v4 = bufpt
				*(*int8)(unsafe.Pointer(v4)) = x1
				goto _55
			_55:
				;
				pre = pre + 1
			}
		}
		length = t__predefined_ptrdiff_t(zOut+uintptr(nOut-1)) - int64(bufpt)
		goto _47
	_33:
		;
	_32:
		;
	_31:
		;
		if bArgList != 0 {
			realvalue = _getDoubleArg(tls, pArgList)
		} else {
			realvalue = libc.VaFloat64(&ap)
		}
		if precision < 0 {
			precision = int64(6)
		}
		if precision > 100000000 {
			precision = int64(SQLITE_FP_PRECISION_LIMIT)
		}
		if int32(xtype) == 1 {
			iRound = int32(-precision)
		} else {
			if int32(xtype) == 3 {
				if precision == 0 {
					precision = int64(1)
				}
				iRound = int32(precision)
			} else {
				iRound = int32(precision + 1)
			}
		}
		if flag_altform2 != 0 {
			v2 = int32(20)
		} else {
			v2 = int32(16)
		}
		_sqlite3FpDecode(tls, bp+72, realvalue, iRound, v2)
		if (*(*TFpDecode)(unsafe.Pointer(bp + 72))).FisSpecial != 0 {
			if int32((*(*TFpDecode)(unsafe.Pointer(bp + 72))).FisSpecial) == 2 {
				if flag_zeropad != 0 {
					bufpt = __ccgo_ts + 1716
					length = int64(4)
				} else {
					bufpt = __ccgo_ts + 1721
					length = int64(3)
				}
				goto _47
			} else {
				if flag_zeropad != 0 {
					*(*int8)(unsafe.Pointer((*(*TFpDecode)(unsafe.Pointer(bp + 72))).Fz)) = int8('9')
					(*(*TFpDecode)(unsafe.Pointer(bp + 72))).FiDP = int32(1000)
					(*(*TFpDecode)(unsafe.Pointer(bp + 72))).Fn = int32(1)
				} else {
					libc.X__builtin___memcpy_chk(tls, bp, __ccgo_ts+1725, uint64(5), ^t__predefined_size_t(0))
					bufpt = bp
					if int32((*(*TFpDecode)(unsafe.Pointer(bp + 72))).Fsign) == 45 {
					} else {
						if flag_prefix != 0 {
							(*(*[70]int8)(unsafe.Pointer(bp)))[0] = int8(flag_prefix)
						} else {
							bufpt = bufpt + 1
						}
					}
					length = int64(libc.Xstrlen(tls, bufpt))
					goto _47
				}
			}
		}
		if int32((*(*TFpDecode)(unsafe.Pointer(bp + 72))).Fsign) == 45 {
			if flag_alternateform != 0 && !(flag_prefix != 0) && int32(xtype) == 1 && (*(*TFpDecode)(unsafe.Pointer(bp + 72))).FiDP <= iRound {
				prefix = 0
			} else {
				prefix = int8('-')
			}
		} else {
			prefix = int8(flag_prefix)
		}
		exp = (*(*TFpDecode)(unsafe.Pointer(bp + 72))).FiDP - 1
		if int32(xtype) == 3 {
			precision = precision - 1
			flag_rtz = libc.BoolUint8(!(flag_alternateform != 0))
			if exp < -int32(4) || int64(exp) > precision {
				xtype = uint8(etEXP)
			} else {
				precision = precision - int64(exp)
				xtype = uint8(etFLOAT)
			}
		} else {
			flag_rtz = flag_altform2
		}
		if int32(xtype) == 2 {
			e2 = 0
		} else {
			e2 = (*(*TFpDecode)(unsafe.Pointer(bp + 72))).FiDP - 1
		}
		if e2 > 0 {
			v2 = e2
		} else {
			v2 = 0
		}
		szBufNeeded = int64(v2) + precision + width + 10
		if cThousand != 0 && e2 > 0 {
			szBufNeeded = szBufNeeded + int64((e2+2)/3)
		}
		if szBufNeeded+int64((*Tsqlite3_str)(unsafe.Pointer(pAccum)).FnChar) >= int64((*Tsqlite3_str)(unsafe.Pointer(pAccum)).FnAlloc) {
			if (*Tsqlite3_str)(unsafe.Pointer(pAccum)).FmxAlloc == 0 && int32((*Tsqlite3_str)(unsafe.Pointer(pAccum)).FaccError) == 0 {
				bufpt = Xsqlite3_malloc64(tls, uint64(szBufNeeded))
				if bufpt == 0 {
					_sqlite3StrAccumSetError(tls, unsafe.Pointer(pAccum), uint8(SQLITE_NOMEM))
					return
				}
				zExtra = bufpt
			} else {
				if int64(_sqlite3StrAccumEnlarge(tls, pAccum, szBufNeeded)) < szBufNeeded {
					v60 = int64(0)
					length = v60
					width = v60
					goto _47
				} else {
					bufpt = (*Tsqlite3_str)(unsafe.Pointer(pAccum)).FzText + uintptr((*Tsqlite3_str)(unsafe.Pointer(pAccum)).FnChar)
				}
			}
		} else {
			bufpt = (*Tsqlite3_str)(unsafe.Pointer(pAccum)).FzText + uintptr((*Tsqlite3_str)(unsafe.Pointer(pAccum)).FnChar)
		}
		zOut = bufpt
		if precision > 0 {
			v2 = int32(1)
		} else {
			v2 = 0
		}
		flag_dp = uint8(v2 | int32(flag_alternateform) | int32(flag_altform2))
		if prefix != 0 {
			v4 = bufpt
			bufpt = bufpt + 1
			*(*int8)(unsafe.Pointer(v4)) = prefix
		}
		j = 0
		if e2 < 0 {
			v4 = bufpt
			bufpt = bufpt + 1
			*(*int8)(unsafe.Pointer(v4)) = int8('0')
		} else {
			if cThousand != 0 {
				for {
					if !(e2 >= 0) {
						break
					}
					v4 = bufpt
					bufpt = bufpt + 1
					if j < (*(*TFpDecode)(unsafe.Pointer(bp + 72))).Fn {
						v3 = j
						j = j + 1
						v2 = int32(*(*int8)(unsafe.Pointer((*(*TFpDecode)(unsafe.Pointer(bp + 72))).Fz + uintptr(v3))))
					} else {
						v2 = int32('0')
					}
					*(*int8)(unsafe.Pointer(v4)) = int8(v2)
					if e2%3 == 0 && e2 > 1 {
						v4 = bufpt
						bufpt = bufpt + 1
						*(*int8)(unsafe.Pointer(v4)) = int8(',')
					}
					goto _64
				_64:
					;
					e2 = e2 - 1
				}
			} else {
				j = e2 + 1
				if j > (*(*TFpDecode)(unsafe.Pointer(bp + 72))).Fn {
					j = (*(*TFpDecode)(unsafe.Pointer(bp + 72))).Fn
				}
				libc.X__builtin___memcpy_chk(tls, bufpt, (*(*TFpDecode)(unsafe.Pointer(bp + 72))).Fz, uint64(j), ^t__predefined_size_t(0))
				bufpt = bufpt + uintptr(j)
				e2 = e2 - j
				if e2 >= 0 {
					libc.X__builtin___memset_chk(tls, bufpt, int32('0'), uint64(e2+1), ^t__predefined_size_t(0))
					bufpt = bufpt + uintptr(e2+1)
					e2 = -int32(1)
				}
			}
		}
		if flag_dp != 0 {
			v4 = bufpt
			bufpt = bufpt + 1
			*(*int8)(unsafe.Pointer(v4)) = int8('.')
		}
		if e2 < -int32(1) && precision > 0 {
			nn2 = -int32(1) - e2
			if int64(nn2) > precision {
				nn2 = int32(precision)
			}
			libc.X__builtin___memset_chk(tls, bufpt, int32('0'), uint64(nn2), ^t__predefined_size_t(0))
			bufpt = bufpt + uintptr(nn2)
			precision = precision - int64(nn2)
		}
		if precision > 0 {
			nn3 = (*(*TFpDecode)(unsafe.Pointer(bp + 72))).Fn - j
			if int64(nn3) > precision {
				nn3 = int32(precision)
			}
			if nn3 > 0 {
				libc.X__builtin___memcpy_chk(tls, bufpt, (*(*TFpDecode)(unsafe.Pointer(bp + 72))).Fz+uintptr(j), uint64(nn3), ^t__predefined_size_t(0))
				bufpt = bufpt + uintptr(nn3)
				precision = precision - int64(nn3)
			}
			if precision > 0 && !(flag_rtz != 0) {
				libc.X__builtin___memset_chk(tls, bufpt, int32('0'), uint64(precision), ^t__predefined_size_t(0))
				bufpt = bufpt + uintptr(precision)
			}
		}
		if flag_rtz != 0 && flag_dp != 0 {
			for int32(*(*int8)(unsafe.Pointer(bufpt + uintptr(18446744073709551615)))) == 48 {
				bufpt = bufpt - 1
				v4 = bufpt
				*(*int8)(unsafe.Pointer(v4)) = 0
			}
			if int32(*(*int8)(unsafe.Pointer(bufpt + uintptr(18446744073709551615)))) == 46 {
				if flag_altform2 != 0 {
					v4 = bufpt
					bufpt = bufpt + 1
					*(*int8)(unsafe.Pointer(v4)) = int8('0')
				} else {
					bufpt = bufpt - 1
					v4 = bufpt
					*(*int8)(unsafe.Pointer(v4)) = 0
				}
			}
		}
		if int32(xtype) == 2 {
			exp = (*(*TFpDecode)(unsafe.Pointer(bp + 72))).FiDP - 1
			v4 = bufpt
			bufpt = bufpt + 1
			*(*int8)(unsafe.Pointer(v4)) = _aDigits[(*Tet_info)(unsafe.Pointer(infop)).Fcharset]
			if exp < 0 {
				v4 = bufpt
				bufpt = bufpt + 1
				*(*int8)(unsafe.Pointer(v4)) = int8('-')
				exp = -exp
			} else {
				v4 = bufpt
				bufpt = bufpt + 1
				*(*int8)(unsafe.Pointer(v4)) = int8('+')
			}
			if exp >= 100 {
				v4 = bufpt
				bufpt = bufpt + 1
				*(*int8)(unsafe.Pointer(v4)) = int8(exp/int32(100) + int32(48))
				exp = exp % 100
			}
			v4 = bufpt
			bufpt = bufpt + 1
			*(*int8)(unsafe.Pointer(v4)) = int8(exp/int32(10) + int32(48))
			v4 = bufpt
			bufpt = bufpt + 1
			*(*int8)(unsafe.Pointer(v4)) = int8(exp%int32(10) + int32(48))
		}
		length = int64(bufpt) - int64(zOut)
		if length < width {
			nPad = width - length
			if flag_leftjustify != 0 {
				libc.X__builtin___memset_chk(tls, bufpt, int32(' '), uint64(nPad), ^t__predefined_size_t(0))
			} else {
				if !(flag_zeropad != 0) {
					libc.X__builtin___memmove_chk(tls, zOut+uintptr(nPad), zOut, uint64(length), ^t__predefined_size_t(0))
					libc.X__builtin___memset_chk(tls, zOut, int32(' '), uint64(nPad), ^t__predefined_size_t(0))
				} else {
					adj = libc.BoolInt32(int32(prefix) != 0)
					libc.X__builtin___memmove_chk(tls, zOut+uintptr(nPad)+uintptr(adj), zOut+uintptr(adj), uint64(length-int64(adj)), ^t__predefined_size_t(0))
					libc.X__builtin___memset_chk(tls, zOut+uintptr(adj), int32('0'), uint64(nPad), ^t__predefined_size_t(0))
				}
			}
			length = width
		}
		if zExtra == 0 {
			v4 = pAccum + 24
			*(*Tu32)(unsafe.Pointer(v4)) = Tu32(int64(*(*Tu32)(unsafe.Pointer(v4))) + length)
			*(*int8)(unsafe.Pointer(zOut + uintptr(length))) = 0
			goto _1
		} else {
			*(*int8)(unsafe.Pointer(bufpt)) = 0
			bufpt = zExtra
			goto _47
		}
	_34:
		;
		if !(bArgList != 0) {
			*(*int32)(unsafe.Pointer(libc.VaUintptr(&ap))) = int32((*Tsqlite3_str)(unsafe.Pointer(pAccum)).FnChar)
		}
		v60 = int64(0)
		width = v60
		length = v60
		goto _47
	_35:
		;
		(*(*[70]int8)(unsafe.Pointer(bp)))[0] = int8('%')
		bufpt = bp
		length = int64(1)
		goto _47
	_36:
		;
		if bArgList != 0 {
			bufpt = _getTextArg(tls, pArgList)
			length = int64(1)
			if bufpt != 0 {
				v4 = bufpt
				bufpt = bufpt + 1
				v2 = int32(*(*int8)(unsafe.Pointer(v4)))
				c = v2
				(*(*[70]int8)(unsafe.Pointer(bp)))[0] = int8(v2)
				if c&192 == 192 {
					for length < 4 && int32(*(*int8)(unsafe.Pointer(bufpt)))&192 == 128 {
						v60 = length
						length = length + 1
						v4 = bufpt
						bufpt = bufpt + 1
						(*(*[70]int8)(unsafe.Pointer(bp)))[v60] = *(*int8)(unsafe.Pointer(v4))
					}
				}
			} else {
				(*(*[70]int8)(unsafe.Pointer(bp)))[0] = 0
			}
		} else {
			ch = libc.VaUint32(&ap)
			length = int64(_sqlite3AppendOneUtf8Character(tls, unsafe.Pointer(bp), ch))
		}
		if precision > 1 {
			nPrior = int64(1)
			width = width - (precision - 1)
			if width > 1 && !(flag_leftjustify != 0) {
				_sqlite3StrAppendchar64(tls, pAccum, width-1, int8(' '))
				width = 0
			}
			_sqlite3StrAppend64(tls, pAccum, bp, length)
			precision = precision - 1
			for precision > 1 {
				if nPrior > precision-1 {
					nPrior = precision - 1
				}
				nCopyBytes = length * nPrior
				if _sqlite3StrAccumEnlargeIfNeeded(tls, pAccum, nCopyBytes) != 0 {
					break
				}
				Xsqlite3_str_append(tls, pAccum, (*Tsqlite3_str)(unsafe.Pointer(pAccum)).FzText+uintptr(int64((*Tsqlite3_str)(unsafe.Pointer(pAccum)).FnChar)-nCopyBytes), int32(nCopyBytes))
				precision = precision - nPrior
				nPrior = nPrior * 2
			}
		}
		bufpt = bp
		flag_altform2 = uint8(1)
		goto adjust_width_for_utf8
	_38:
		;
	_37:
		;
		if bArgList != 0 {
			bufpt = _getTextArg(tls, pArgList)
			xtype = uint8(etSTRING)
		} else {
			bufpt = libc.VaUintptr(&ap)
		}
		if bufpt == 0 {
			bufpt = __ccgo_ts + 1730
		} else {
			if int32(xtype) == 6 {
				if (*Tsqlite3_str)(unsafe.Pointer(pAccum)).FnChar == 0 && (*Tsqlite3_str)(unsafe.Pointer(pAccum)).FmxAlloc != 0 && width == 0 && precision < 0 && int32((*Tsqlite3_str)(unsafe.Pointer(pAccum)).FaccError) == 0 {
					(*Tsqlite3_str)(unsafe.Pointer(pAccum)).FzText = bufpt
					(*Tsqlite3_str)(unsafe.Pointer(pAccum)).FnAlloc = uint32(_sqlite3DbMallocSize(tls, unsafe.Pointer((*Tsqlite3_str)(unsafe.Pointer(pAccum)).Fdb), bufpt))
					(*Tsqlite3_str)(unsafe.Pointer(pAccum)).FnChar = uint32(int32(0x7fffffff) & int32(libc.Xstrlen(tls, bufpt)))
					v4 = pAccum + 29
					*(*Tu8)(unsafe.Pointer(v4)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v4))) | int32(4))
					length = 0
					goto _47
				}
				zExtra = bufpt
			}
		}
		if precision >= 0 {
			if flag_altform2 != 0 {
				z = bufpt
				for {
					v60 = precision
					precision = precision - 1
					if !(v60 > 0 && *(*uint8)(unsafe.Pointer(z)) != 0) {
						break
					}
					v4 = z
					z = z + 1
					if int32(*(*uint8)(unsafe.Pointer(v4))) >= 192 {
						for int32(*(*uint8)(unsafe.Pointer(z)))&192 == 128 {
							z = z + 1
						}
					}
				}
				length = int64(z) - int64(bufpt)
			} else {
				length = 0
				for {
					if !(length < precision && *(*int8)(unsafe.Pointer(bufpt + uintptr(length))) != 0) {
						break
					}
					goto _88
				_88:
					;
					length = length + 1
				}
			}
		} else {
			length = int64(libc.Xstrlen(tls, bufpt))
		}
		goto adjust_width_for_utf8
	adjust_width_for_utf8:
		;
		if flag_altform2 != 0 && width > 0 {
			ii1 = length - 1
			for ii1 >= 0 {
				v60 = ii1
				ii1 = ii1 - 1
				if int32(*(*int8)(unsafe.Pointer(bufpt + uintptr(v60))))&192 == 128 {
					width = width + 1
				}
			}
		}
		goto _47
	_40:
		;
	_39:
		;
		if bArgList != 0 {
			escarg = _getTextArg(tls, pArgList)
		} else {
			escarg = libc.VaUintptr(&ap)
		}
		iStart = int64(Xsqlite3_str_length(tls, pAccum))
		if escarg == 0 {
			if int32(xtype) == 18 {
				Xsqlite3_str_append(tls, pAccum, __ccgo_ts+1716, int32(4))
			}
		} else {
			if int32(xtype) == 18 {
				Xsqlite3_str_append(tls, pAccum, __ccgo_ts+1731, int32(1))
			}
			px1 = precision
			if px1 < 0 {
				px1 = int64(0x7fffffff)
			} else {
				if flag_altform2 != 0 {
					i = 0
					for {
						if !(i < px1 && *(*int8)(unsafe.Pointer(escarg + uintptr(i))) != 0) {
							break
						}
						if int32(*(*int8)(unsafe.Pointer(escarg + uintptr(i))))&192 == 128 {
							px1 = px1 + 1
						}
						goto _90
					_90:
						;
						i = i + 1
					}
					if i == px1 {
						for int32(*(*int8)(unsafe.Pointer(escarg + uintptr(px1))))&192 == 128 {
							px1 = px1 + 1
						}
					}
				}
			}
			v60 = int64(0)
			j1 = v60
			i = v60
			for {
				if !(i < px1) {
					break
				}
				v93 = *(*Tu8)(unsafe.Pointer(escarg + uintptr(i)))
				ch1 = v93
				if int32(v93) <= 31 || int32(ch1) == 34 || int32(ch1) == 92 {
					if j1 < i {
						_sqlite3StrAppend64(tls, pAccum, escarg+uintptr(j1), i-j1)
					}
					j1 = i + 1
					if int32(ch1) == 0 {
						break
					}
					Xsqlite3_str_appendchar(tls, pAccum, int32(1), int8('\\'))
					if int32(ch1) > 31 {
						Xsqlite3_str_appendchar(tls, pAccum, int32(1), int8(ch1))
					} else {
						if uint32(1)<<ch1&14080 != 0 {
							ch1 = uint8(*(*int8)(unsafe.Pointer(__ccgo_ts + 1733 + uintptr(int32(ch1)-8))))
							Xsqlite3_str_appendchar(tls, pAccum, int32(1), int8(ch1))
						} else {
							Xsqlite3_str_append(tls, pAccum, __ccgo_ts+1740, int32(3))
							Xsqlite3_str_appendchar(tls, pAccum, int32(1), _aHex[int32(ch1)>>4])
							Xsqlite3_str_appendchar(tls, pAccum, int32(1), _aHex[int32(ch1)&15])
						}
					}
				}
				goto _91
			_91:
				;
				i = i + 1
			}
			if j1 < i {
				_sqlite3StrAppend64(tls, pAccum, escarg+uintptr(j1), i-j1)
			}
			if int32(xtype) == 18 {
				Xsqlite3_str_append(tls, pAccum, __ccgo_ts+1731, int32(1))
			}
		}
		if width > 0 && Xsqlite3_str_errcode(tls, pAccum) == SQLITE_OK {
			n1 = int64(Xsqlite3_str_length(tls, pAccum)) - iStart
			len1 = n1
			if flag_altform2 != 0 && n1 > 0 {
				zz = Xsqlite3_str_value(tls, pAccum)
				i = iStart
				for {
					if !(*(*int8)(unsafe.Pointer(zz + uintptr(i))) != 0) {
						break
					}
					if int32(*(*int8)(unsafe.Pointer(zz + uintptr(i))))&192 == 128 {
						len1 = len1 - 1
					}
					goto _94
				_94:
					;
					i = i + 1
				}
			}
			if width > len1 {
				sp = width - len1
				_sqlite3StrAppendchar64(tls, pAccum, int64(int32(sp)), int8(' '))
				if !(flag_leftjustify != 0) && n1 > 0 && Xsqlite3_str_errcode(tls, pAccum) == 0 {
					zz = Xsqlite3_str_value(tls, pAccum)
					zz = zz + uintptr(iStart)
					libc.X__builtin___memmove_chk(tls, zz+uintptr(sp), zz, uint64(n1), ^t__predefined_size_t(0))
					libc.X__builtin___memset_chk(tls, zz, int32(' '), uint64(sp), ^t__predefined_size_t(0))
				}
			}
		}
		goto _1
	_43:
		;
	_42:
		;
	_41:
		;
		needQuote = 0
		if bArgList != 0 {
			escarg1 = _getTextArg(tls, pArgList)
		} else {
			escarg1 = libc.VaUintptr(&ap)
		}
		if escarg1 == 0 {
			if int32(xtype) == 10 {
				v4 = __ccgo_ts + 1744
			} else {
				v4 = __ccgo_ts + 1749
			}
			escarg1 = v4
		} else {
			if int32(xtype) == 10 {
				needQuote = int32(1)
			}
		}
		if int32(xtype) == 14 {
			q = int8('"')
			flag_alternateform = uint8(0)
		} else {
			q = int8('\'')
		}
		k = precision
		v60 = int64(0)
		n2 = v60
		i1 = v60
		for {
			if v12 = k != 0; v12 {
				v56 = *(*int8)(unsafe.Pointer(escarg1 + uintptr(i1)))
				ch2 = v56
			}
			if !(v12 && int32(v56) != 0) {
				break
			}
			if int32(ch2) == int32(q) {
				n2 = n2 + 1
			}
			if flag_altform2 != 0 && int32(ch2)&192 == 192 {
				for int32(*(*int8)(unsafe.Pointer(escarg1 + uintptr(i1+1))))&192 == 128 {
					i1 = i1 + 1
				}
			}
			goto _96
		_96:
			;
			i1 = i1 + 1
			k = k - 1
		}
		if flag_alternateform != 0 {
			nBack = 0
			nCtrl = 0
			k = 0
			for {
				if !(k < i1) {
					break
				}
				if int32(*(*int8)(unsafe.Pointer(escarg1 + uintptr(k)))) == 92 {
					nBack = nBack + 1
				} else {
					if int32(*(*Tu8)(unsafe.Pointer(escarg1 + uintptr(k)))) <= 31 {
						nCtrl = nCtrl + 1
					}
				}
				goto _100
			_100:
				;
				k = k + 1
			}
			if nCtrl != 0 || int32(xtype) == 9 {
				n2 = n2 + (nBack + int64(5)*nCtrl)
				if int32(xtype) == 10 {
					n2 = n2 + 10
					needQuote = int32(2)
				}
			} else {
				flag_alternateform = uint8(0)
			}
		}
		n2 = n2 + (i1 + 3)
		if n2 > 70 {
			v4 = _printfTempBuf(tls, pAccum, n2)
			zExtra = v4
			bufpt = v4
			if bufpt == 0 {
				return
			}
		} else {
			bufpt = bp
		}
		j2 = 0
		if needQuote != 0 {
			if needQuote == 2 {
				libc.X__builtin___memcpy_chk(tls, bufpt+uintptr(j2), __ccgo_ts+1756, uint64(8), ^t__predefined_size_t(0))
				j2 = j2 + 8
			} else {
				v60 = j2
				j2 = j2 + 1
				*(*int8)(unsafe.Pointer(bufpt + uintptr(v60))) = int8('\'')
			}
		}
		k = i1
		if flag_alternateform != 0 {
			i1 = 0
			for {
				if !(i1 < k) {
					break
				}
				v60 = j2
				j2 = j2 + 1
				v56 = *(*int8)(unsafe.Pointer(escarg1 + uintptr(i1)))
				ch2 = v56
				*(*int8)(unsafe.Pointer(bufpt + uintptr(v60))) = v56
				if int32(ch2) == int32(q) {
					v60 = j2
					j2 = j2 + 1
					*(*int8)(unsafe.Pointer(bufpt + uintptr(v60))) = ch2
				} else {
					if int32(ch2) == 92 {
						v60 = j2
						j2 = j2 + 1
						*(*int8)(unsafe.Pointer(bufpt + uintptr(v60))) = int8('\\')
					} else {
						if int32(uint8(ch2)) <= 31 {
							*(*int8)(unsafe.Pointer(bufpt + uintptr(j2-1))) = int8('\\')
							v60 = j2
							j2 = j2 + 1
							*(*int8)(unsafe.Pointer(bufpt + uintptr(v60))) = int8('u')
							v60 = j2
							j2 = j2 + 1
							*(*int8)(unsafe.Pointer(bufpt + uintptr(v60))) = int8('0')
							v60 = j2
							j2 = j2 + 1
							*(*int8)(unsafe.Pointer(bufpt + uintptr(v60))) = int8('0')
							v60 = j2
							j2 = j2 + 1
							if int32(ch2) >= 16 {
								v2 = int32('1')
							} else {
								v2 = int32('0')
							}
							*(*int8)(unsafe.Pointer(bufpt + uintptr(v60))) = int8(v2)
							v60 = j2
							j2 = j2 + 1
							*(*int8)(unsafe.Pointer(bufpt + uintptr(v60))) = _aHex[int32(ch2)&15]
						}
					}
				}
				goto _103
			_103:
				;
				i1 = i1 + 1
			}
		} else {
			i1 = 0
			for {
				if !(i1 < k) {
					break
				}
				v60 = j2
				j2 = j2 + 1
				v56 = *(*int8)(unsafe.Pointer(escarg1 + uintptr(i1)))
				ch2 = v56
				*(*int8)(unsafe.Pointer(bufpt + uintptr(v60))) = v56
				if int32(ch2) == int32(q) {
					v60 = j2
					j2 = j2 + 1
					*(*int8)(unsafe.Pointer(bufpt + uintptr(v60))) = ch2
				}
				goto _114
			_114:
				;
				i1 = i1 + 1
			}
		}
		if needQuote != 0 {
			v60 = j2
			j2 = j2 + 1
			*(*int8)(unsafe.Pointer(bufpt + uintptr(v60))) = int8('\'')
			if needQuote == 2 {
				v60 = j2
				j2 = j2 + 1
				*(*int8)(unsafe.Pointer(bufpt + uintptr(v60))) = int8(')')
			}
		}
		*(*int8)(unsafe.Pointer(bufpt + uintptr(j2))) = 0
		length = j2
		goto adjust_width_for_utf8
	_44:
		;
		if int32((*Tsqlite3_str)(unsafe.Pointer(pAccum)).FprintfFlags)&1 == 0 {
			return
		}
		if flag_alternateform != 0 {
			pExpr = libc.VaUintptr(&ap)
			if pExpr != 0 && !((*TExpr)(unsafe.Pointer(pExpr)).Fflags&uint32(2048) != uint32(0)) {
				Xsqlite3_str_appendall(tls, pAccum, *(*uintptr)(unsafe.Pointer(pExpr + 8)))
				_sqlite3RecordErrorOffsetOfExpr(tls, (*Tsqlite3_str)(unsafe.Pointer(pAccum)).Fdb, pExpr)
			}
		} else {
			pToken = libc.VaUintptr(&ap)
			if pToken != 0 && (*TToken)(unsafe.Pointer(pToken)).Fn != 0 {
				Xsqlite3_str_append(tls, pAccum, (*TToken)(unsafe.Pointer(pToken)).Fz, int32((*TToken)(unsafe.Pointer(pToken)).Fn))
				_sqlite3RecordErrorByteOffset(tls, (*Tsqlite3_str)(unsafe.Pointer(pAccum)).Fdb, (*TToken)(unsafe.Pointer(pToken)).Fz)
			}
		}
		v60 = int64(0)
		width = v60
		length = v60
		goto _47
	_45:
		;
		if int32((*Tsqlite3_str)(unsafe.Pointer(pAccum)).FprintfFlags)&1 == 0 {
			return
		}
		pItem = libc.VaUintptr(&ap)
		if (*TSrcItem)(unsafe.Pointer(pItem)).FzAlias != 0 && !(flag_altform2 != 0) {
			Xsqlite3_str_appendall(tls, pAccum, (*TSrcItem)(unsafe.Pointer(pItem)).FzAlias)
		} else {
			if (*TSrcItem)(unsafe.Pointer(pItem)).FzName != 0 {
				if int32(*(*uint32)(unsafe.Pointer(pItem + 24 + 4))&0x10000>>16) == 0 && int32(*(*uint32)(unsafe.Pointer(pItem + 24 + 4))&0x4>>2) == 0 && *(*uintptr)(unsafe.Pointer(pItem + 72)) != 0 {
					Xsqlite3_str_appendall(tls, pAccum, *(*uintptr)(unsafe.Pointer(pItem + 72)))
					Xsqlite3_str_append(tls, pAccum, __ccgo_ts+1765, int32(1))
				}
				Xsqlite3_str_appendall(tls, pAccum, (*TSrcItem)(unsafe.Pointer(pItem)).FzName)
			} else {
				if (*TSrcItem)(unsafe.Pointer(pItem)).FzAlias != 0 {
					Xsqlite3_str_appendall(tls, pAccum, (*TSrcItem)(unsafe.Pointer(pItem)).FzAlias)
				} else {
					if int32(*(*uint32)(unsafe.Pointer(pItem + 24 + 4))&0x4>>2) != 0 {
						pSel = (*TSubquery)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pItem + 72)))).FpSelect
						if (*TSelect)(unsafe.Pointer(pSel)).FselFlags&2048 != 0 {
							Xsqlite3_str_appendf(tls, pAccum, __ccgo_ts+1767, libc.VaList(bp+120, (*TSelect)(unsafe.Pointer(pSel)).FselId))
						} else {
							if (*TSelect)(unsafe.Pointer(pSel)).FselFlags&1024 != 0 {
								Xsqlite3_str_appendf(tls, pAccum, __ccgo_ts+1777, libc.VaList(bp+120, *(*Tu32)(unsafe.Pointer(&(*TSrcItem)(unsafe.Pointer(pItem)).Fu1))))
							} else {
								Xsqlite3_str_appendf(tls, pAccum, __ccgo_ts+1798, libc.VaList(bp+120, (*TSelect)(unsafe.Pointer(pSel)).FselId))
							}
						}
					}
				}
			}
		}
		v60 = int64(0)
		width = v60
		length = v60
		goto _47
	_46:
		;
		return
	_47:
		;
		width = width - length
		if width > 0 {
			if !(flag_leftjustify != 0) {
				_sqlite3StrAppendchar64(tls, pAccum, width, int8(' '))
			}
			_sqlite3StrAppend64(tls, pAccum, bufpt, length)
			if flag_leftjustify != 0 {
				_sqlite3StrAppendchar64(tls, pAccum, width, int8(' '))
			}
		} else {
			_sqlite3StrAppend64(tls, pAccum, bufpt, length)
		}
		if zExtra != 0 {
			_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer((*Tsqlite3_str)(unsafe.Pointer(pAccum)).Fdb), zExtra)
			zExtra = uintptr(0)
		}
		goto _1
	_1:
		;
		fmt = fmt + 1
	}
}

var __ccgo_ts1 = "ATOMIC_INTRINSICS=1\x00COMPILER=clang-21.0.0\x00DEFAULT_AUTOVACUUM\x00DEFAULT_CACHE_SIZE=-2000\x00DEFAULT_FILE_FORMAT=4\x00DEFAULT_JOURNAL_SIZE_LIMIT=-1\x00DEFAULT_MEMSTATUS=0\x00DEFAULT_MMAP_SIZE=0\x00DEFAULT_PAGE_SIZE=4096\x00DEFAULT_PCACHE_INITSZ=20\x00DEFAULT_RECURSIVE_TRIGGERS\x00DEFAULT_SECTOR_SIZE=4096\x00DEFAULT_SYNCHRONOUS=2\x00DEFAULT_WAL_AUTOCHECKPOINT=1000\x00DEFAULT_WAL_SYNCHRONOUS=2\x00DEFAULT_WORKER_THREADS=0\x00DIRECT_OVERFLOW_READ\x00DISABLE_INTRINSIC\x00ENABLE_COLUMN_METADATA\x00ENABLE_DBPAGE_VTAB\x00ENABLE_DBSTAT_VTAB\x00ENABLE_FTS5\x00ENABLE_GEOPOLY\x00ENABLE_MATH_FUNCTIONS\x00ENABLE_MEMORY_MANAGEMENT\x00ENABLE_OFFSET_SQL_FUNC\x00ENABLE_PREUPDATE_HOOK\x00ENABLE_RBU\x00ENABLE_RTREE\x00ENABLE_SESSION\x00ENABLE_SNAPSHOT\x00ENABLE_STAT4\x00ENABLE_UNLOCK_NOTIFY\x00LIKE_DOESNT_MATCH_BLOBS\x00MALLOC_SOFT_LIMIT=1024\x00MAX_ATTACHED=10\x00MAX_COLUMN=2000\x00MAX_COMPOUND_SELECT=500\x00MAX_DEFAULT_PAGE_SIZE=8192\x00MAX_EXPR_DEPTH=1000\x00MAX_FUNCTION_ARG=1000\x00MAX_LENGTH=1000000000\x00MAX_LIKE_PATTERN_LENGTH=50000\x00MAX_MMAP_SIZE=0x7fff0000\x00MAX_PAGE_COUNT=0xfffffffe\x00MAX_PAGE_SIZE=65536\x00MAX_SCHEMA=10000000\x00MAX_SQL_LENGTH=1000000000\x00MAX_TRIGGER_DEPTH=1000\x00MAX_VARIABLE_NUMBER=32766\x00MAX_VDBE_OP=250000000\x00MAX_WORKER_THREADS=8\x00MUTEX_NOOP\x00SOUNDEX\x00SYSTEM_MALLOC\x00TEMP_STORE=1\x00THREADSAFE=1\x00ANY\x00BLOB\x00INT\x00INTEGER\x00REAL\x00TEXT\x0020b:20e\x0020c:20e\x0020e\x0040f-21a-21d\x00now\x00subsec\x00subsecond\x00local time unavailable\x00auto\x00ceiling\x00end of \x00month\x00year\x00day\x00floor\x00julianday\x00localtime\x00unixepoch\x00utc\x00weekday \x00start of \x0040f\x0050f\x0040f-20a-20d\x0050f-20a-20d\x00%02d\x00%2d\x00%06.3f\x00%04d-%02d-%02d\x00%04d\x00%03d\x00%.16g\x00PM\x00pm\x00AM\x00am\x00%02d:%02d\x00%.3f\x00%lld\x00%02d:%02d:%02d\x00%c%04d-%02d-%02d %02d:%02d:%06.3f\x00date\x00time\x00datetime\x00strftime\x00timediff\x00current_time\x00current_timestamp\x00current_date\x00failed to allocate %u bytes of memory\x00failed memory resize %u to %u bytes\x00out of memory\x00%\x00null\x00NaN\x00-Inf\x00\x00\"\x00btn?fr\x00u00\x00NULL\x00(NULL)\x00unistr('\x00.\x00(join-%u)\x00%u-ROW VALUES CLAUSE\x00(subquery-%u)\x00unrecognized token: \"%s\"\x00922337203685477580\x00+- \n\t0123456789\x000\x00API call with %s database connection pointer\x00unopened\x00invalid\x00Savepoint\x00AutoCommit\x00Transaction\x00Checkpoint\x00JournalMode\x00Vacuum\x00VFilter\x00VUpdate\x00Init\x00Goto\x00Gosub\x00InitCoroutine\x00Yield\x00MustBeInt\x00Jump\x00Once\x00If\x00IfNot\x00IsType\x00Not\x00IfNullRow\x00SeekLT\x00SeekLE\x00SeekGE\x00SeekGT\x00IfNoHope\x00NoConflict\x00NotFound\x00Found\x00SeekRowid\x00NotExists\x00Last\x00IfSizeBetween\x00SorterSort\x00Sort\x00Rewind\x00IfEmpty\x00SorterNext\x00Prev\x00Next\x00IdxLE\x00IdxGT\x00IdxLT\x00Or\x00And\x00IdxGE\x00IFindKey\x00RowSetRead\x00RowSetTest\x00Program\x00FkIfZero\x00IsNull\x00NotNull\x00Ne\x00Eq\x00Gt\x00Le\x00Lt\x00Ge\x00ElseEq\x00IfPos\x00IfNotZero\x00DecrJumpZero\x00IncrVacuum\x00VNext\x00Filter\x00PureFunc\x00Function\x00Return\x00EndCoroutine\x00HaltIfNull\x00Halt\x00Integer\x00Int64\x00String\x00BeginSubrtn\x00Null\x00SoftNull\x00Blob\x00Variable\x00Move\x00Copy\x00SCopy\x00IntCopy\x00FkCheck\x00ResultRow\x00CollSeq\x00AddImm\x00RealAffinity\x00Cast\x00Permutation\x00Compare\x00IsTrue\x00ZeroOrNull\x00Offset\x00Column\x00TypeCheck\x00Affinity\x00MakeRecord\x00Count\x00ReadCookie\x00SetCookie\x00ReopenIdx\x00BitAnd\x00BitOr\x00ShiftLeft\x00ShiftRight\x00Add\x00Subtract\x00Multiply\x00Divide\x00Remainder\x00Concat\x00OpenRead\x00OpenWrite\x00BitNot\x00OpenDup\x00OpenAutoindex\x00String8\x00OpenEphemeral\x00SorterOpen\x00SequenceTest\x00OpenPseudo\x00Close\x00ColumnsUsed\x00SeekScan\x00SeekHit\x00Sequence\x00NewRowid\x00Insert\x00RowCell\x00Delete\x00ResetCount\x00SorterCompare\x00SorterData\x00RowData\x00Rowid\x00NullRow\x00SeekEnd\x00IdxInsert\x00SorterInsert\x00IdxDelete\x00DeferredSeek\x00IdxRowid\x00FinishSeek\x00Destroy\x00Clear\x00ResetSorter\x00CreateBtree\x00SqlExec\x00ParseSchema\x00LoadAnalysis\x00DropTable\x00DropIndex\x00Real\x00DropTrigger\x00IntegrityCk\x00RowSetAdd\x00Param\x00FkCounter\x00MemMax\x00OffsetLimit\x00AggInverse\x00AggStep\x00AggStep1\x00AggValue\x00AggFinal\x00Expire\x00CursorLock\x00CursorUnlock\x00TableLock\x00VBegin\x00VCreate\x00VDestroy\x00VOpen\x00VCheck\x00VInitIn\x00VColumn\x00VRename\x00Pagecount\x00MaxPgcnt\x00ClrSubtype\x00GetSubtype\x00SetSubtype\x00FilterAdd\x00Trace\x00CursorHint\x00ReleaseReg\x00Noop\x00Explain\x00Abortable\x00open\x00close\x00access\x00getcwd\x00stat\x00fstat\x00ftruncate\x00fcntl\x00read\x00pread\x00pread64\x00write\x00pwrite\x00pwrite64\x00fchmod\x00fallocate\x00unlink\x00openDirectory\x00mkdir\x00rmdir\x00fchown\x00geteuid\x00mmap\x00munmap\x00mremap\x00getpagesize\x00readlink\x00lstat\x00ioctl\x00attempt to open \"%s\" as file descriptor %d\x00/dev/null\x00os_unix.c:%d: (%d) %s(%s) - %s\x00S\x00cannot fstat db file %s\x00file unlinked while open: %s\x00multiple links to file: %s\x00file renamed while open: %s\x00%s\x00full_fsync\x00%s-shm\x00readonly_shm\x00hfs\x00ufs\x00afpfs\x00smbfs\x00webdav\x00nfs\x00psow\x00unix-excl\x00%s.lock\x00SQLITE_TMPDIR\x00TMPDIR\x00/var/tmp\x00/usr/tmp\x00/tmp\x00%s/etilqs_%llx%c\x00modeof\x00msdos\x00exfat\x00SQLITE_FORCE_PROXY_LOCKING\x00:auto:\x00fsync\x00/dev/urandom\x00sqliteplocks\x00/\x00dummy\x00break\x00path error (len %d)\x00read error (len %d)\x00create failed (%d)\x00write failed (%d)\x00rename failed (%d)\x00broke stale lock on %s\n\x00failed to break stale lock on %s, %s\n\x00-conch\x00.lock\x00:auto: (not held)\x00unix\x00unix-none\x00unix-dotfile\x00unix-posix\x00unix-flock\x00unix-afp\x00unix-nfs\x00unix-proxy\x00memdb\x00memdb(%p,%lld)\x00PRAGMA \"%w\".page_count\x00BEGIN IMMEDIATE; COMMIT;\x00ATTACH x AS %Q\x00-mj\x00recovered %d pages from %s\x00-journal\x00-wal\x00immutable\x00nolock\x00PRAGMA table_list\x00recovered %d frames from WAL file %s\x00cannot limit WAL size: %s\x00:memory:\x00@  \x00\n\x00invalid page number %u\x002nd reference to page %u\x00Failed to read ptrmap key=%u\x00Bad ptr map entry key=%u expected=(%u,%u) got=(%u,%u)\x00failed to get page %u\x00freelist leaf count too big on page %u\x00size\x00overflow list length\x00%s is %u but should be %u\x00Tree %u page %u: \x00unable to get the page. error code=%d\x00btree depth exceeds %d\x00btreeInitPage() returns error code %d\x00free space corruption\x00Tree %u page %u cell %u: \x00Tree %u page %u right child: \x00Offset %u out of range %u..%u\x00Extends off end of page\x00Bad cell header size\x00Rowid %lld out of order\x00Child page depth differs\x00Multiple uses for byte %u of page %u\x00Fragmentation of %u bytes reported as %u on page %u\x00Freelist: \x00max rootpage (%u) disagrees with header (%u)\x00incremental_vacuum enabled with a max rootpage of zero\x00Page %u: never used\x00Page %u: pointer map referenced\x00unknown database %s\x00destination database is in use\x00source and destination must be distinct\x00.0\x00%!.*g\x00-\x00%s%s\x00k(%d\x00BINARY\x00B\x00N.\x00,%s%s%s\x00)\x00?\x008\x0016LE\x0016BE\x00%.18s-%s\x00%s(%d)\x00%d\x00(blob)\x00vtab:%p\x00%c%u\x00]\x00program\x00subrtnsig:%d,%s\x00%.4c%s%.16c\x00MJ delete: %s\x00MJ collide: %s\x00-mj%06X9%02X\x00FOREIGN KEY constraint failed\x00a CHECK constraint\x00a generated column\x00an index\x00non-deterministic use of %s() in %s\x00API called with finalized prepared statement\x00API called with NULL prepared statement\x00string or blob too big\x00addr\x00opcode\x00p1\x00p2\x00p3\x00p4\x00p5\x00comment\x00id\x00parent\x00notused\x00detail\x00bind on a busy prepared statement: [%s]\x00-- \x00%!.15g\x00'%.*q'\x00zeroblob(%d)\x00x'\x00%02x\x00'\x00/* %s */ \x00/* unknown trigger */ \x00statement aborts at %d: %s; [%s%s]\x00NOT NULL\x00UNIQUE\x00CHECK\x00FOREIGN KEY\x00%s constraint failed\x00%z: %s\x00cannot store %s value in %s column %s.%s\x00cannot open savepoint - SQL statements in progress\x00no such savepoint: %s\x00cannot release savepoint - SQL statements in progress\x00cannot commit transaction - SQL statements in progress\x00cannot start a transaction within a transaction\x00cannot rollback - no transaction is active\x00cannot commit - no transaction is active\x00database schema has changed\x00index corruption\x00sqlite_master\x00SELECT*FROM\"%w\".%s WHERE %s ORDER BY rowid\x00triggers nested too deep\x00into\x00out of\x00cannot change %s wal mode from within a transaction\x00database table is locked: %s\x00ValueList\x00-- %s\x00real\x00integer\x00cannot open value of type %s\x00no such rowid: %lld\x00cannot open virtual table: %s\x00cannot open table without rowid: %s\x00cannot open table with generated columns: %s\x00cannot open view: %s\x00no such column: \"%s\"\x00foreign key\x00indexed\x00cannot open %s column for writing\x00sqlite_\x00sqlite_temp_master\x00sqlite_temp_schema\x00sqlite_schema\x00main\x00*\x00new\x00old\x00excluded\x00misuse of aliased aggregate %s\x00misuse of aliased window function %s\x00row value misused\x00double-quoted string literal: \"%w\"\x00coalesce\x00no such column\x00ambiguous column name\x00%s: %s.%s.%s\x00%s: %s.%s\x00%s: \"%s\" - should this be a string literal in single-quotes?\x00%s: %s\x00partial index WHERE clauses\x00index expressions\x00CHECK constraints\x00generated columns\x00%s prohibited in %s\x00the \".\" operator\x00second argument to %#T() must be a constant between 0.0 and 1.0\x00not authorized to use function: %#T\x00non-deterministic functions\x00%#T() may not be used as a window function\x00window\x00aggregate\x00misuse of %s function %#T()\x00no such function: %#T\x00wrong number of arguments to function %#T()\x00FILTER may not be used with non-aggregate %#T()\x00subqueries\x00parameters\x00%r %s BY term out of range - should be between 1 and %d\x00too many terms in ORDER BY clause\x00ORDER\x00%r ORDER BY term does not match any column in the result set\x00too many terms in %s BY clause\x00HAVING clause on a non-aggregate query\x00GROUP\x00aggregate functions are not allowed in the GROUP BY clause\x00Expression tree is too large (maximum depth %d)\x00s\x00IN(...) element has %d term%s - expected %d\x00too many arguments on function %T\x00ORDER BY may not be used with non-aggregate %#T()\x00unsafe use of %#T()\x00variable number must be between ?1 and ?%d\x00too many SQL variables\x00%d columns assigned %d values\x00too many columns in %s\x00true\x00false\x00_ROWID_\x00ROWID\x00OID\x00USING ROWID SEARCH ON TABLE %s FOR IN-OPERATOR\x00USING INDEX %s FOR IN-OPERATOR\x00sub-select returns %d columns - expected %d\x00REUSE LIST SUBQUERY %d\x00CORRELATED \x00%sLIST SUBQUERY %d\x00REUSE SUBQUERY %d\x00%sSCALAR SUBQUERY %d\x000x\x00hex literal too big: %s%#T\x00generated column loop on \"%s\"\x00blob\x00text\x00numeric\x00flexnum\x00none\x00misuse of aggregate: %#T()\x00unknown function: %#T()\x00RAISE() may only be used within a trigger-program\x00more than %d aggregate terms\x00table %s may not be altered\x00SELECT 1 FROM \"%w\".sqlite_master WHERE name NOT LIKE 'sqliteX_%%' ESCAPE 'X' AND sql NOT LIKE 'create virtual%%' AND sqlite_rename_test(%Q, sql, type, name, %d, %Q, %d)=NULL \x00SELECT 1 FROM temp.sqlite_master WHERE name NOT LIKE 'sqliteX_%%' ESCAPE 'X' AND sql NOT LIKE 'create virtual%%' AND sqlite_rename_test(%Q, sql, type, name, 1, %Q, %d)=NULL \x00UPDATE \"%w\".sqlite_master SET sql = sqlite_rename_quotefix(%Q, sql)WHERE name NOT LIKE 'sqliteX_%%' ESCAPE 'X' AND sql NOT LIKE 'create virtual%%'\x00UPDATE temp.sqlite_master SET sql = sqlite_rename_quotefix('temp', sql)WHERE name NOT LIKE 'sqliteX_%%' ESCAPE 'X' AND sql NOT LIKE 'create virtual%%'\x00there is already another table or index with this name: %s\x00table\x00view %s may not be altered\x00UPDATE \"%w\".sqlite_master SET sql = sqlite_rename_table(%Q, type, name, sql, %Q, %Q, %d) WHERE (type!='index' OR tbl_name=%Q COLLATE nocase)AND   name NOT LIKE 'sqliteX_%%' ESCAPE 'X'\x00UPDATE %Q.sqlite_master SET tbl_name = %Q, name = CASE WHEN type='table' THEN %Q WHEN name LIKE 'sqliteX_autoindex%%' ESCAPE 'X'      AND type='index' THEN 'sqlite_autoindex_' || %Q || substr(name,%d+18) ELSE name END WHERE tbl_name=%Q COLLATE nocase AND (type='table' OR type='index' OR type='trigger');\x00sqlite_sequence\x00UPDATE \"%w\".sqlite_sequence set name = %Q WHERE name = %Q\x00UPDATE sqlite_temp_schema SET sql = sqlite_rename_table(%Q, type, name, sql, %Q, %Q, 1), tbl_name = CASE WHEN tbl_name=%Q COLLATE nocase AND   sqlite_rename_test(%Q, sql, type, name, 1, 'after rename', 0) THEN %Q ELSE tbl_name END WHERE type IN ('view', 'trigger')\x00after rename\x00SELECT raise(ABORT,%Q) FROM \"%w\".\"%w\"\x00cannot %s rowid alias: %s\x00Cannot add a PRIMARY KEY column\x00Cannot add a UNIQUE column\x00add\x00Cannot add a REFERENCES column with non-NULL default value\x00Cannot add a NOT NULL column with default value NULL\x00Cannot add a column with non-constant default\x00cannot add a STORED column\x00UPDATE \"%w\".sqlite_master SET sql = printf('%%.%ds, ',sql) || %Q || substr(sql,1+length(printf('%%.%ds',sql))) WHERE type = 'table' AND name = %Q\x00SELECT CASE WHEN quick_check GLOB 'CHECK*' THEN raise(ABORT,'CHECK constraint failed') WHEN quick_check GLOB 'non-* value in*' THEN raise(ABORT,'type mismatch on DEFAULT') ELSE raise(ABORT,'NOT NULL constraint failed') END  FROM pragma_quick_check(%Q,%Q) WHERE quick_check GLOB 'CHECK*' OR quick_check GLOB 'NULL*' OR quick_check GLOB 'non-* value in*'\x00virtual tables may not be altered\x00Cannot add a column to a view\x00sqlite_altertab_%s\x00view\x00virtual table\x00rename columns of\x00drop column from\x00edit constraints of\x00cannot %s %s \"%s\"\x00no such column: \"%T\"\x00rename from\x00rename to\x00UPDATE \"%w\".sqlite_master SET sql = sqlite_rename_column(sql, type, name, %Q, %Q, %d, %Q, %d, %d) WHERE name NOT LIKE 'sqliteX_%%' ESCAPE 'X'  AND (type != 'index' OR tbl_name = %Q)\x00UPDATE temp.sqlite_master SET sql = sqlite_rename_column(sql, type, name, %Q, %Q, %d, %Q, %d, 1) WHERE type IN ('trigger', 'view')\x00 \x00error in %s %s%s%s: %s\x00CREATE \x00\"%w\" \x00%Q%s\x00%.*s%s\x00drop\x00PRIMARY KEY\x00cannot drop %s column: \"%s\"\x00cannot drop column \"%s\": no other columns exist\x00UPDATE \"%w\".sqlite_master SET sql = sqlite_drop_column(%d, sql, %d) WHERE (type=='table' AND tbl_name=%Q COLLATE nocase)\x00after drop column\x00constraint may not be dropped: %s\x00no such constraint: %s\x00%.*s%s%s\x00,\x00 %s%s\x00no such column: %s\x00%Q\x00UPDATE \"%w\".sqlite_master SET sql = sqlite_drop_constraint(sql, %s) WHERE type='table' AND tbl_name=%Q COLLATE nocase\x00%.*s\x00SELECT sqlite_fail('constraint failed', %d) FROM %Q.%Q AS x WHERE x.%.*s IS NULL\x00UPDATE \"%w\".sqlite_master SET sql = sqlite_add_constraint(sqlite_drop_constraint(sql, %d), %.*Q, %d) WHERE type='table' AND tbl_name=%Q COLLATE nocase\x00SELECT sqlite_fail('constraint %q already exists', %d) FROM \"%w\".sqlite_master WHERE type='table' AND tbl_name=%Q COLLATE nocase AND sqlite_find_constraint(sql, %Q)\x00SELECT sqlite_fail('constraint failed', %d) FROM %Q.%Q WHERE (%.*s) IS FALSE\x00UPDATE \"%w\".sqlite_master SET sql = sqlite_add_constraint(sql, %.*Q, -1) WHERE type='table' AND tbl_name=%Q COLLATE nocase\x00sqlite_rename_column\x00sqlite_rename_table\x00sqlite_rename_test\x00sqlite_drop_column\x00sqlite_rename_quotefix\x00sqlite_drop_constraint\x00sqlite_fail\x00sqlite_add_constraint\x00sqlite_find_constraint\x00sqlite_stat1\x00tbl,idx,stat\x00sqlite_stat4\x00tbl,idx,neq,nlt,ndlt,sample\x00sqlite_stat3\x00CREATE TABLE %Q.%s(%s)\x00DELETE FROM %Q.%s WHERE %s=%Q\x00DELETE FROM %Q.%s\x00stat_init\x00stat_push\x00%llu\x00 %llu\x00%llu \x00stat_get\x00sqlite\\_%\x00BBB\x00idx\x00tbl\x00unordered*\x00sz=[0-9]*\x00noskipscan*\x00SELECT idx,count(*) FROM %Q.sqlite_stat4 GROUP BY idx COLLATE nocase\x00SELECT idx,neq,nlt,ndlt,sample FROM %Q.sqlite_stat4\x00SELECT tbl,idx,stat FROM %Q.sqlite_stat1\x00x\x00\x00too many attached databases - max %d\x00database %s is already in use\x00database is already attached\x00attached databases must use the same text encoding as main database\x00unable to open database: %s\x00no such database: %s\x00cannot detach database %s\x00database %s is locked\x00sqlite_detach\x00sqlite_attach\x00%s cannot use variables\x00%s %T cannot reference objects in database %s\x00authorizer malfunction\x00%s.%s\x00%s.%z\x00access to %z is prohibited\x00not authorized\x00pragma_\x00json\x00no such view\x00no such table\x00corrupt database\x00unknown database %T\x00object name reserved for internal use: %s\x00temporary table name must be unqualified\x00%s %T already exists\x00there is already an index named %s\x00cannot use RETURNING in a trigger\x00sqlite_returning_%p\x00too many columns on %s\x00always\x00generated\x00duplicate column name: %s\x00default value of column [%s] is not constant\x00cannot use DEFAULT on a generated column\x00generated columns cannot be part of the PRIMARY KEY\x00table \"%s\" has more than one primary key\x00AUTOINCREMENT is only allowed on an INTEGER PRIMARY KEY\x00virtual tables cannot use computed columns\x00virtual\x00stored\x00error in generated column \"%s\"\x00\n  \x00,\n  \x00\n)\x00CREATE TABLE \x00 TEXT\x00 NUM\x00 INT\x00 REAL\x00unknown datatype for %s.%s: \"%s\"\x00missing datatype for %s.%s\x00AUTOINCREMENT not allowed on WITHOUT ROWID tables\x00PRIMARY KEY missing on table %s\x00must have at least one non-generated column\x00TABLE\x00VIEW\x00CREATE %s %.*s\x00UPDATE %Q.sqlite_master SET type='%s', name=%Q, tbl_name=%Q, rootpage=#%d, sql=%Q WHERE rowid=#%d\x00CREATE TABLE %Q.sqlite_sequence(name,seq)\x00tbl_name='%q' AND type!='trigger'\x00SELECT*FROM\"%w\".\"%w\"\x00parameters are not allowed in views\x00view %s is circularly defined\x00corrupt schema\x00UPDATE %Q.sqlite_master SET rootpage=%d WHERE #%d AND rootpage=#%d\x00sqlite_stat%d\x00DELETE FROM %Q.sqlite_sequence WHERE name=%Q\x00DELETE FROM %Q.sqlite_master WHERE tbl_name=%Q and type!='trigger'\x00table %s may not be dropped\x00use DROP TABLE to delete table %s\x00use DROP VIEW to delete view %s\x00foreign key on %s should reference only one column of table %T\x00number of columns in foreign key does not match the number of columns in the referenced table\x00unknown column \"%s\" in foreign key definition\x00FIRST\x00LAST\x00unsupported use of NULLS %s\x00index\x00cannot create a TEMP index on non-TEMP table \"%s\"\x00table %s may not be indexed\x00views may not be indexed\x00virtual tables may not be indexed\x00there is already a table named %s\x00index %s already exists\x00sqlite_autoindex_%s_%d\x00expressions prohibited in PRIMARY KEY and UNIQUE constraints\x00conflicting ON CONFLICT clauses specified\x00invalid rootpage\x00 UNIQUE\x00CREATE%s INDEX %.*s\x00INSERT INTO %Q.sqlite_master VALUES('index',%Q,%Q,#%d,%Q);\x00name='%q' AND type='index'\x00no such index: %S\x00index associated with UNIQUE or PRIMARY KEY constraint cannot be dropped\x00DELETE FROM %Q.sqlite_master WHERE name=%Q AND type='index'\x00too many FROM clause terms, max: %d\x00ON\x00USING\x00a JOIN clause is required before %s\x00BEGIN\x00ROLLBACK\x00COMMIT\x00RELEASE\x00unable to open a temporary database file for storing temporary tables\x00index '%q'\x00, \x00%s.rowid\x00expressions\x00unable to identify the object to be reindexed\x00duplicate WITH table name: %s\x00no such collation sequence: %s\x00unsafe use of virtual table \"%s\"\x00table %s may not be modified\x00cannot modify %s because it is a view\x00rows deleted\x00integer overflow\x00%!.*f\x00LIKE or GLOB pattern too complex\x00ESCAPE expression must be a single character\x00%!0.17g\x00%#Q\x00invalid Unicode escape\x00?000\x00MATCH\x00like\x00implies_nonnull_row\x00expr_compare\x00expr_implies_expr\x00affinity\x00soundex\x00load_extension\x00sqlite_compileoption_used\x00sqlite_compileoption_get\x00unlikely\x00likelihood\x00likely\x00sqlite_offset\x00ltrim\x00rtrim\x00trim\x00min\x00max\x00typeof\x00subtype\x00length\x00octet_length\x00instr\x00printf\x00format\x00unicode\x00char\x00abs\x00round\x00upper\x00lower\x00hex\x00unhex\x00concat\x00concat_ws\x00ifnull\x00random\x00randomblob\x00nullif\x00sqlite_version\x00sqlite_source_id\x00sqlite_log\x00unistr\x00quote\x00unistr_quote\x00last_insert_rowid\x00changes\x00total_changes\x00replace\x00zeroblob\x00substr\x00substring\x00sum\x00total\x00avg\x00count\x00group_concat\x00string_agg\x00glob\x00ceil\x00trunc\x00ln\x00log\x00log10\x00log2\x00exp\x00pow\x00power\x00mod\x00acos\x00asin\x00atan\x00atan2\x00cos\x00sin\x00tan\x00cosh\x00sinh\x00tanh\x00acosh\x00asinh\x00atanh\x00sqrt\x00radians\x00degrees\x00pi\x00sign\x00iif\x00if\x00foreign key mismatch - \"%w\" referencing \"%w\"\x00cannot INSERT into generated column \"%s\"\x00table %S has no column named %s\x00SCAN %S\x00table %S has %d columns but %d values were supplied\x00%d values for %d columns\x00UPSERT not implemented for virtual table \"%s\"\x00cannot UPSERT a view\x00rows inserted\x00dylib\x00sqlite3_extension_init\x00sqlite3_\x00lib\x00_init\x00no entry point [%s] in shared library [%s]\x00error during initialization: %s\x00unable to open shared library [%.*s]\x00automatic extension loading failed: %s\x00seq\x00from\x00to\x00on_update\x00on_delete\x00match\x00cid\x00name\x00type\x00notnull\x00dflt_value\x00pk\x00hidden\x00builtin\x00enc\x00narg\x00flags\x00schema\x00ncol\x00wr\x00strict\x00seqno\x00desc\x00coll\x00key\x00unique\x00origin\x00partial\x00wdth\x00hght\x00flgs\x00rowid\x00fkid\x00busy\x00checkpointed\x00file\x00database\x00status\x00cache_size\x00timeout\x00analysis_limit\x00application_id\x00auto_vacuum\x00automatic_index\x00busy_timeout\x00cache_spill\x00case_sensitive_like\x00cell_size_check\x00checkpoint_fullfsync\x00collation_list\x00compile_options\x00count_changes\x00data_version\x00database_list\x00default_cache_size\x00defer_foreign_keys\x00empty_result_callbacks\x00encoding\x00foreign_key_check\x00foreign_key_list\x00foreign_keys\x00freelist_count\x00full_column_names\x00fullfsync\x00function_list\x00hard_heap_limit\x00ignore_check_constraints\x00incremental_vacuum\x00index_info\x00index_list\x00index_xinfo\x00integrity_check\x00journal_mode\x00journal_size_limit\x00legacy_alter_table\x00lock_proxy_file\x00locking_mode\x00max_page_count\x00mmap_size\x00module_list\x00optimize\x00page_count\x00page_size\x00pragma_list\x00query_only\x00quick_check\x00read_uncommitted\x00recursive_triggers\x00reverse_unordered_selects\x00schema_version\x00secure_delete\x00short_column_names\x00shrink_memory\x00soft_heap_limit\x00synchronous\x00table_info\x00table_list\x00table_xinfo\x00temp_store\x00temp_store_directory\x00threads\x00trusted_schema\x00user_version\x00wal_autocheckpoint\x00wal_checkpoint\x00writable_schema\x00exclusive\x00normal\x00full\x00incremental\x00memory\x00temporary storage cannot be changed from within a transaction\x00SET NULL\x00SET DEFAULT\x00CASCADE\x00RESTRICT\x00NO ACTION\x00delete\x00persist\x00off\x00truncate\x00wal\x00utf8\x00utf16le\x00utf16be\x00w\x00a\x00sissii\x00-%T\x00fast\x00not a writable directory\x00failed to set lock proxy file\x00Safety level may not be changed inside a transaction\x00reset\x00issisii\x00issisi\x00SELECT*FROM\"%w\"\x00shadow\x00sssiii\x00iisX\x00isiX\x00c\x00u\x00isisi\x00iss\x00is\x00iissssss\x00NONE\x00siX\x00*** in database %s ***\n\x00wrong # of entries in index \x00row not in PRIMARY KEY order for %s\x00NULL value in %s.%s\x00non-%s value in %s.%s\x00NUMERIC value in %s.%s\x00C\x00TEXT value in %s.%s\x00CHECK constraint failed in %s\x00index %s stores an imprecise floating-point value for row \x00row \x00 missing from index \x00rowid not at end-of-record for row \x00 of index \x00 values differ from index \x00non-unique entry in index \x00ok\x00UTF8\x00UTF-8\x00UTF-16le\x00UTF-16be\x00UTF16le\x00UTF16be\x00UTF-16\x00UTF16\x00unsupported encoding: %s\x00restart\x00noop\x00ANALYZE \"%w\".\"%w\"\x00CREATE TABLE x\x00%c\"%s\"\x00(\"%s\"\x00,arg HIDDEN\x00,schema HIDDEN\x00PRAGMA \x00%Q.\x00=%Q\x00rename\x00drop column\x00add column\x00drop constraint\x00error in %s %s after %s: %s\x00malformed database schema (%s)\x00%z - %s\x00orphan index\x00too many schema objects\x001\x00CREATE TABLE x(type text,name text,tbl_name text,rootpage int,sql text)\x00unsupported file format\x00SELECT*FROM\"%w\".%s ORDER BY rowid\x00database schema is locked: %s\x00statement too long\x00unknown join type: %T%s%T%s%T\x00a NATURAL join may not have an ON or USING clause\x00cannot join using column %s - column not present in both tables\x00ambiguous reference to %s in USING()\x00CREATE BLOOM FILTER\x00UNION ALL\x00INTERSECT\x00EXCEPT\x00UNION\x00USE TEMP B-TREE FOR %s\x00LAST TERM OF \x00USE TEMP B-TREE FOR %sORDER BY\x00USE TEMP B-TREE FOR LAST %d TERMS OF ORDER BY\x00column%d\x00%.*z:%u\x00NUM\x00VIEWs and/or subqueries nested too deep\x00cannot use window functions in recursive queries\x00recursive aggregate queries not supported\x00SETUP\x00RECURSIVE STEP\x00SCAN %d CONSTANT ROW%s\x00COMPOUND QUERY\x00LEFT-MOST SUBQUERY\x00all VALUES must have the same number of terms\x00SELECTs to the left and right of %s do not have the same number of result columns\x00MERGE (%s)\x00LEFT\x00RIGHT\x00no such index: %s\x00'%s' is not a function\x00no such index: \"%s\"\x00multiple references to recursive table: %s\x00circular reference: %s\x00table %s has %d values for %d columns\x00multiple recursive references: %s\x00recursive reference in a subquery: %s\x00%!S\x00too many references to \"%s\": max 65535\x00access to view \"%s\" prohibited\x00..%s\x00%s.%s.%s\x00no such table: %s\x00no tables specified\x00too many columns in result set\x00DISTINCT aggregates must have exactly one argument\x00USE TEMP B-TREE FOR %s(DISTINCT)\x00USE TEMP B-TREE FOR %s(ORDER BY)\x00 USING COVERING INDEX \x00SCAN %s%s%s\x00table-function argument\x00ON clause\x00%s references tables to its right\x00target object/alias may not appear in FROM clause: %s\x00expected %d columns for '%s' but got %d\x00CO-ROUTINE %!S\x00MATERIALIZE %!S\x00DISTINCT\x00GROUP BY\x00sqlite3_get_table() called with two or more incompatible queries\x00temporary trigger may not have qualified name\x00trigger\x00cannot create triggers on virtual tables\x00cannot create triggers on shadow tables\x00trigger %T already exists\x00cannot create trigger on system table\x00BEFORE\x00AFTER\x00cannot create %s trigger on view: %S\x00cannot create INSTEAD OF trigger on table: %S\x00trigger \"%w\" contains too many steps\x00trigger \"%s\" may not write to shadow table \"%s\"\x00INSERT INTO %Q.sqlite_master VALUES('trigger',%Q,%Q,0,'CREATE TRIGGER %q')\x00type='trigger' AND name='%q'\x00qualified table names are not allowed on INSERT, UPDATE, and DELETE statements within triggers\x00no such trigger: %S\x00DELETE FROM %Q.sqlite_master WHERE name=%Q AND type='trigger'\x00DELETE\x00UPDATE\x00%s RETURNING is not available on virtual tables\x00RETURNING may not use \"TABLE.*\" wildcards\x00-- TRIGGER %s\x00cannot UPDATE generated column \"%s\"\x00rows updated\x00%r \x00%sON CONFLICT clause does not match any PRIMARY KEY or UNIQUE constraint\x00CRE\x00INS\x00cannot VACUUM from within a transaction\x00cannot VACUUM - SQL statements in progress\x00non-text filename\x00vacuum_%016llx\x00ATTACH %Q AS %s\x00output file already exists\x00reserve\x00SELECT sql FROM \"%w\".sqlite_schema WHERE type='table'AND name<>'sqlite_sequence' AND coalesce(rootpage,1)>0\x00SELECT sql FROM \"%w\".sqlite_schema WHERE type='index'\x00SELECT'INSERT INTO %s.'||quote(name)||' SELECT*FROM\"%w\".'||quote(name)FROM %s.sqlite_schema WHERE type='table'AND coalesce(rootpage,1)>0\x00INSERT INTO %s.sqlite_schema SELECT*FROM \"%w\".sqlite_schema WHERE type IN('view','trigger') OR(type='table'AND rootpage=0)\x00CREATE VIRTUAL TABLE %T\x00UPDATE %Q.sqlite_master SET type='table', name=%Q, tbl_name=%Q, rootpage=0, sql=%Q WHERE rowid=#%d\x00name=%Q AND sql=%Q\x00vtable constructor called recursively: %s\x00vtable constructor failed: %s\x00vtable constructor did not declare schema: %s\x00no such module: %s\x00syntax error\x00<expr>\x00 AND \x00(\x00 (\x00%s=?\x00ANY(%s)\x00>\x00<\x00SEARCH\x00SCAN\x00 EXISTS\x00%s %S%s\x00AUTOMATIC PARTIAL COVERING INDEX\x00AUTOMATIC COVERING INDEX\x00COVERING INDEX %s\x00INDEX %s\x00 USING \x00 USING INTEGER PRIMARY KEY (%s\x00>? AND %s\x00%c?)\x00 VIRTUAL TABLE INDEX \x000x%x:%s\x00%d:%s\x00 LEFT-JOIN\x00BLOOM FILTER ON %S (\x00rowid=?\x00MULTI-INDEX OR\x00INDEX %d\x00RIGHT-JOIN %s\x00too many RIGHT JOINs\x00regexp\x00NOCASE\x00too many arguments on %s() - max %d\x00automatic index on %s(%s)\x00auto-index\x00%s.xBestIndex malfunction\x00abbreviated query algorithm search\x00no query solution\x00at most %d tables in a join\x00SCAN CONSTANT ROW\x00internal query planner error\x00second argument to nth_value must be a positive integer\x00argument of ntile must be a positive integer\x00no such window: %s\x00RANGE with offset PRECEDING/FOLLOWING requires one ORDER BY expression\x00FILTER clause may only be used with aggregate window functions\x00misuse of aggregate: %s()\x00unsupported frame specification\x00PARTITION clause\x00ORDER BY clause\x00frame specification\x00cannot override %s of window: %s\x00DISTINCT is not supported for window functions\x00frame starting offset must be a non-negative integer\x00frame ending offset must be a non-negative integer\x00frame starting offset must be a non-negative number\x00frame ending offset must be a non-negative number\x00near \"%T\": syntax error\x00ORDER BY\x00LIMIT\x00%s clause should come after %s not before\x00too many terms in compound SELECT\x00syntax error after column name \"%.*s\"\x00Recursion limit\x00unknown table option: %.*s\x00set list\x00the INDEXED BY clause is not allowed on UPDATE or DELETE statements within triggers\x00the NOT INDEXED clause is not allowed on UPDATE or DELETE statements within triggers\x00incomplete input\x00unrecognized token: \"%T\"\x00%s in \"%s\"\x00create\x00temp\x00temporary\x00end\x00explain\x00unable to close due to unfinalized statements or unfinished backups\x00not an error\x00SQL logic error\x00access permission denied\x00query aborted\x00database is locked\x00database table is locked\x00attempt to write a readonly database\x00interrupted\x00disk I/O error\x00database disk image is malformed\x00unknown operation\x00database or disk is full\x00unable to open database file\x00locking protocol\x00constraint failed\x00datatype mismatch\x00bad parameter or other API misuse\x00authorization denied\x00column index out of range\x00file is not a database\x00notification message\x00warning message\x00unknown error\x00abort due to ROLLBACK\x00another row available\x00no more rows available\x00unable to delete/modify user-function due to active statements\x00unable to use function %s in the requested context\x00unknown database: %s\x00unable to delete/modify collation sequence due to active statements\x00file:\x00localhost\x00invalid uri authority: %.*s\x00vfs\x00cache\x00shared\x00private\x00mode\x00ro\x00rw\x00rwc\x00no such %s mode: %s\x00%s mode not allowed: %s\x00no such vfs: %s\x00RTRIM\x00\x00\x00\x00%s at line %d of [%.10s]\x00database corruption\x00misuse\x00cannot open file\x00no such table column: %s.%s\x00SQLITE_\x00database is deadlocked\x00array\x00object\x00JSON nested too deep\x000123456789abcdef\x00JSON cannot hold BLOB values\x00malformed JSON\x00inf\x009.0e999\x00infinity\x00QNaN\x00SNaN\x00json_%s() needs an odd number of arguments\x00\"\\/bfnrt\x00-9e999\x009e999\x00inity\x00\\\"\x00\\u000b\x00\\u00\x00\\u0000\x00,\n\x00: \x00*]\x00not an array element: %Q\x00JSON path too deep\x00bad JSON path: %Q\x00@\x00[\x00#\x00.\"\x00json_object() requires an even number of arguments\x00json_object() labels must be TEXT\x00insert\x00set\x00array_insert\x00    \x00FLAGS parameter to json_valid() must be between 1 and 15\x00[]\x00}\x00{}\x00CREATE TABLE x(key,value,type,atom,id,parent,fullkey,path,json HIDDEN,root HIDDEN)\x00[%lld]\x00.\"%.*s\"\x00.%.*s\x00$\x00jsonb\x00json_array\x00jsonb_array\x00json_array_insert\x00jsonb_array_insert\x00json_array_length\x00json_error_position\x00json_extract\x00jsonb_extract\x00->\x00->>\x00json_insert\x00jsonb_insert\x00json_object\x00jsonb_object\x00json_patch\x00jsonb_patch\x00json_pretty\x00json_quote\x00json_remove\x00jsonb_remove\x00json_replace\x00jsonb_replace\x00json_set\x00jsonb_set\x00json_type\x00json_valid\x00json_group_array\x00jsonb_group_array\x00json_group_object\x00jsonb_group_object\x00json_each\x00json_tree\x00jsonb_each\x00jsonb_tree\x00data\x00DROP TABLE '%q'.'%q_node';DROP TABLE '%q'.'%q_rowid';DROP TABLE '%q'.'%q_parent';\x00RtreeMatchArg\x00SELECT * FROM %Q.%Q\x00UNIQUE constraint failed: %s.%s\x00rtree constraint failed: %s.(%s<=%s)\x00ALTER TABLE %Q.'%q_node'   RENAME TO \"%w_node\";ALTER TABLE %Q.'%q_parent' RENAME TO \"%w_parent\";ALTER TABLE %Q.'%q_rowid'  RENAME TO \"%w_rowid\";\x00SELECT stat FROM %Q.sqlite_stat1 WHERE tbl = '%q_rowid'\x00node\x00INSERT OR REPLACE INTO '%q'.'%q_node' VALUES(?1, ?2)\x00DELETE FROM '%q'.'%q_node' WHERE nodeno = ?1\x00SELECT nodeno FROM '%q'.'%q_rowid' WHERE rowid = ?1\x00INSERT OR REPLACE INTO '%q'.'%q_rowid' VALUES(?1, ?2)\x00DELETE FROM '%q'.'%q_rowid' WHERE rowid = ?1\x00SELECT parentnode FROM '%q'.'%q_parent' WHERE nodeno = ?1\x00INSERT OR REPLACE INTO '%q'.'%q_parent' VALUES(?1, ?2)\x00DELETE FROM '%q'.'%q_parent' WHERE nodeno = ?1\x00CREATE TABLE \"%w\".\"%w_rowid\"(rowid INTEGER PRIMARY KEY,nodeno\x00,a%d\x00);CREATE TABLE \"%w\".\"%w_node\"(nodeno INTEGER PRIMARY KEY,data);\x00CREATE TABLE \"%w\".\"%w_parent\"(nodeno INTEGER PRIMARY KEY,parentnode);\x00INSERT INTO \"%w\".\"%w_node\"VALUES(1,zeroblob(%d))\x00INSERT INTO\"%w\".\"%w_rowid\"(rowid,nodeno)VALUES(?1,?2)ON CONFLICT(rowid)DO UPDATE SET nodeno=excluded.nodeno\x00SELECT * FROM \"%w\".\"%w_rowid\" WHERE rowid=?1\x00UPDATE \"%w\".\"%w_rowid\"SET \x00a%d=coalesce(?%d,a%d)\x00a%d=?%d\x00 WHERE rowid=?1\x00PRAGMA %Q.page_size\x00SELECT length(data) FROM '%q'.'%q_node' WHERE nodeno = 1\x00undersize RTree blobs in \"%q_node\"\x00Wrong number of columns for an rtree table\x00Too few columns for an rtree table\x00Too many columns for an rtree table\x00Auxiliary rtree columns must be last\x00_node\x00CREATE TABLE x(%.*s INT\x00,%.*s\x00,%.*s REAL\x00,%.*s INT\x00);\x00{%lld\x00 %g\x00Invalid argument to rtreedepth()\x00%z%s%z\x00SELECT data FROM %Q.'%q_node' WHERE nodeno=?\x00Node %lld missing from database\x00SELECT parentnode FROM %Q.'%q_parent' WHERE nodeno=?1\x00SELECT nodeno FROM %Q.'%q_rowid' WHERE rowid=?1\x00%_rowid\x00%_parent\x00Mapping (%lld -> %lld) missing from %s table\x00Found (%lld -> %lld) in %s table, expected (%lld -> %lld)\x00Dimension %d of cell %d on node %lld is corrupt\x00Dimension %d of cell %d on node %lld is corrupt relative to parent\x00Node %lld is too small (%d bytes)\x00Rtree depth out of range (%d)\x00Node %lld is too small for cell count of %d (%d bytes)\x00SELECT count(*) FROM %Q.'%q%s'\x00Wrong number of entries in %%%s table - expected %lld, actual %lld\x00SELECT * FROM %Q.'%q_rowid'\x00Schema corrupt or not an rtree\x00_rowid\x00_parent\x00In RTree %s.%s:\n%z\x00wrong number of arguments to function rtreecheck()\x00[%!g,%!g],\x00[%!g,%!g]]\x00<polyline points=\x00%c%g,%g\x00 %g,%g'\x00 %s\x00></polyline>\x00Too many columns for a geopoly table\x00CREATE TABLE x(_shape\x00,%s\x00rtree\x00fullscan\x00_shape does not contain a valid polygon\x00geopoly_overlap\x00geopoly_within\x00geopoly_area\x00geopoly_blob\x00geopoly_json\x00geopoly_svg\x00geopoly_contains_point\x00geopoly_debug\x00geopoly_bbox\x00geopoly_xform\x00geopoly_regular\x00geopoly_ccw\x00geopoly_group_bbox\x00geopoly\x00rtreenode\x00rtreedepth\x00rtreecheck\x00rtree_i32\x00corrupt fossil delta\x00DROP TRIGGER IF EXISTS temp.rbu_insert_tr;DROP TRIGGER IF EXISTS temp.rbu_update1_tr;DROP TRIGGER IF EXISTS temp.rbu_update2_tr;DROP TRIGGER IF EXISTS temp.rbu_delete_tr;\x00AND rootpage!=0 AND rootpage IS NOT NULL\x00SELECT rbu_target_name(name, type='view') AS target, name FROM sqlite_schema WHERE type IN ('table', 'view') AND target IS NOT NULL  %s ORDER BY name\x00SELECT name, rootpage, sql IS NULL OR substr(8, 6)=='UNIQUE'   FROM main.sqlite_schema   WHERE type='index' AND tbl_name = ?\x00SELECT  (sql COLLATE nocase BETWEEN 'CREATE VIRTUAL' AND 'CREATE VIRTUAM'), rootpage  FROM sqlite_schema WHERE name=%Q\x00PRAGMA index_list=%Q\x00SELECT rootpage FROM sqlite_schema WHERE name = %Q\x00PRAGMA table_info=%Q\x00PRAGMA main.index_list = %Q\x00PRAGMA main.index_xinfo = %Q\x00SELECT * FROM '%q'\x00rbu_\x00rbu_rowid\x00may not have\x00requires\x00table %q %s rbu_rowid column\x00PRAGMA table_xinfo(%Q)\x00generated columns not supported: %s.%s\x00column missing from %q: %s\x00%z%s\"%w\"\x00%z%s%s\"%w\"%s\x00SELECT max(_rowid_) FROM \"%s%w\"\x00 WHERE _rowid_ > %lld \x00 DESC\x00quote(\x00||','||\x00SELECT %s FROM \"%s%w\" ORDER BY %s LIMIT 1\x00 WHERE (%s) > (%s) \x00_rowid_\x00%z%s \"%w\" COLLATE %Q\x00%z%s \"rbu_imp_%d%w\" COLLATE %Q DESC\x00%z%s quote(\"rbu_imp_%d%w\")\x00SELECT %s FROM \"rbu_imp_%w\" ORDER BY %s LIMIT 1\x00%z%s%s\x00(%s) > (%s)\x00%z%s(%.*s) COLLATE %Q\x00%z%s\"%w\" COLLATE %Q\x00%z%s\"rbu_imp_%d%w\"%s\x00%z%s\"rbu_imp_%d%w\" %s COLLATE %Q\x00%z%s\"rbu_imp_%d%w\" IS ?\x00%z%s%s.\"%w\"\x00%z%sNULL\x00%z, %s._rowid_\x00_rowid_ = ?%d\x00%z%sc%d=?%d\x00_rowid_ = (SELECT id FROM rbu_imposter2 WHERE %z)\x00%z%s\"%w\"=?%d\x00invalid rbu_control value\x00%z%s\"%w\"=rbu_delta(\"%w\", ?%d)\x00%z%s\"%w\"=rbu_fossil_delta(\"%w\", ?%d)\x00PRIMARY KEY(\x00%z%s\"%w\"%s\x00%z)\x00SELECT name FROM sqlite_schema WHERE rootpage = ?\x00%z%sc%d %s COLLATE %Q\x00%z%sc%d%s\x00%z, id INTEGER\x00CREATE TABLE rbu_imposter2(%z, PRIMARY KEY(%z)) WITHOUT ROWID\x00PRIMARY KEY \x00 NOT NULL\x00%z%s\"%w\" %s %sCOLLATE %Q%s\x00%z, %z\x00 WITHOUT ROWID\x00CREATE TABLE \"rbu_imp_%w\"(%z)%s\x00INSERT INTO %s.'rbu_tmp_%q'(rbu_control,%s%s) VALUES(%z)\x00SELECT trim(sql) FROM sqlite_schema WHERE type='index' AND name=?\x00 LIMIT -1 OFFSET %d\x00CREATE TABLE \"rbu_imp_%w\"( %s, PRIMARY KEY( %s ) ) WITHOUT ROWID\x00INSERT INTO \"rbu_imp_%w\" VALUES(%s)\x00DELETE FROM \"rbu_imp_%w\" WHERE %s\x00AND\x00WHERE\x00SELECT %s, 0 AS rbu_control FROM '%q' %s %s %s ORDER BY %s%s\x00SELECT %s, rbu_control FROM %s.'rbu_tmp_%q' %s ORDER BY %s%s\x00SELECT %s, rbu_control FROM %s.'rbu_tmp_%q' %s UNION ALL SELECT %s, rbu_control FROM '%q' %s %s typeof(rbu_control)='integer' AND rbu_control!=1 ORDER BY %s%s\x00rbu_imp_\x00, _rowid_\x00INSERT INTO \"%s%w\"(%s%s) VALUES(%s)\x00DELETE FROM \"%s%w\" WHERE %s\x00, rbu_rowid\x00, 0 AS rbu_rowid\x00CREATE TABLE IF NOT EXISTS %s.'rbu_tmp_%q' AS SELECT *%s FROM '%q' WHERE 0;\x00CREATE TEMP TRIGGER rbu_delete_tr BEFORE DELETE ON \"%s%w\" BEGIN   SELECT rbu_tmp_insert(3, %s);END;CREATE TEMP TRIGGER rbu_update1_tr BEFORE UPDATE ON \"%s%w\" BEGIN   SELECT rbu_tmp_insert(3, %s);END;CREATE TEMP TRIGGER rbu_update2_tr AFTER UPDATE ON \"%s%w\" BEGIN   SELECT rbu_tmp_insert(4, %s);END;\x00CREATE TEMP TRIGGER rbu_insert_tr AFTER INSERT ON \"%s%w\" BEGIN   SELECT rbu_tmp_insert(0, %s);END;\x00,_rowid_ \x00,rbu_rowid\x000 AS \x00SELECT %s,%s rbu_control%s FROM '%q'%s %s %s %s\x00UPDATE \"%s%w\" SET %s WHERE %s\x00SELECT k, v FROM %s.rbu_state\x00file:///%s-vacuum?modeof=%s\x00ATTACH %Q AS stat\x00CREATE TABLE IF NOT EXISTS %s.rbu_state(k INTEGER PRIMARY KEY, v)\x00cannot vacuum wal mode database\x00&\x00file:%s-vactmp?rbu_memory=1%s%s\x00rbu_tmp_insert\x00rbu_fossil_delta\x00rbu_target_name\x00SELECT * FROM sqlite_schema\x00rbu vfs not found\x00PRAGMA main.wal_checkpoint=restart\x00rbu_exclusive_checkpoint\x00%s-oal\x00%s-wal\x00PRAGMA schema_version\x00PRAGMA schema_version = %d\x00INSERT OR REPLACE INTO %s.rbu_state(k, v) VALUES (%d, %d), (%d, %Q), (%d, %Q), (%d, %d), (%d, %lld), (%d, %lld), (%d, %lld), (%d, %lld), (%d, %lld), (%d, %Q)  \x00PRAGMA main.%s\x00PRAGMA main.%s = %d\x00PRAGMA writable_schema=1\x00SELECT sql FROM sqlite_schema WHERE sql!='' AND rootpage!=0 AND name!='sqlite_sequence'  ORDER BY type DESC\x00SELECT * FROM sqlite_schema WHERE rootpage=0 OR rootpage IS NULL\x00INSERT INTO sqlite_schema VALUES(?,?,?,?,?)\x00PRAGMA writable_schema=0\x00DELETE FROM %s.'rbu_tmp_%q'\x00rbu_state mismatch error\x00rbu_vfs_%d\x00SELECT count(*) FROM sqlite_schema WHERE type='index' AND tbl_name = %Q\x00rbu_index_cnt\x00SELECT 1 FROM sqlite_schema WHERE tbl_name = 'rbu_count'\x00SELECT sum(cnt * (1 + rbu_index_cnt(rbu_target_name(tbl))))FROM rbu_count\x00cannot update wal mode database\x00vacuum\x00update\x00database modified during rbu %s\x00BEGIN IMMEDIATE\x00PRAGMA journal_mode=off\x00-vactmp\x00DELETE FROM stat.rbu_state\x00rbu/zipvfs setup error\x00rbu(%s)/%z\x00rbu_memory\x00overflow\x00%s%.3x+%.6x\x00%s%.3x/\x00internal\x00leaf\x00corrupted\x00SELECT * FROM (SELECT 'sqlite_schema' AS name,1 AS rootpage,'table' AS type UNION ALL SELECT name,rootpage,type FROM \"%w\".sqlite_schema WHERE rootpage!=0)\x00WHERE name=%Q\x00 ORDER BY name\x00dbstat\x00CREATE TABLE x(pgno INTEGER PRIMARY KEY, data BLOB, schema HIDDEN)\x00read-only\x00cannot delete\x00cannot insert\x00no such schema\x00bad page number\x00bad page value\x00failed to open transaction\x00sqlite_dbpage\x00SELECT 0, 'tbl',  '', 0, '', 1, 0     UNION ALL SELECT 1, 'idx',  '', 0, '', 2, 0     UNION ALL SELECT 2, 'stat', '', 0, '', 0, 0\x00PRAGMA '%q'.table_xinfo('%q')\x00SELECT\x00%z%s\"%w\".\"%w\".\"%w\"=\"%w\".\"%w\".\"%w\"\x00%z%s\"%w\".\"%w\".\"%w\" IS NOT \"%w\".\"%w\".\"%w\"\x00 OR \x00_rowid_, *\x00SELECT %s FROM \"%w\".\"%w\" WHERE NOT EXISTS (  SELECT 1 FROM \"%w\".\"%w\" WHERE %s)\x00%z%s\"%w\".\"%w\".\"%w\"\x00SELECT %s,%s FROM \"%w\".\"%w\", \"%w\".\"%w\" WHERE %s AND (%z)\x00SELECT * FROM %Q.sqlite_schema\x00no such table: %s.%s\x00table schemas do not match\x00, 1\x00 AND (?6 OR ?3 IS stat)\x00tbl, idx\x00?1, (CASE WHEN ?2=X'' THEN NULL ELSE ?2 END)\x00tbl, ?2, stat\x00?%d\x00 AND (?%d OR ?%d IS %w.%w)\x00SELECT %s%s FROM %Q.%Q WHERE (%s) IS (%s)\x00SAVEPOINT changeset\x00RELEASE changeset\x00UPDATE main.\x00 SET \x00 = ?\x00 WHERE \x00idx IS CASE WHEN length(?4)=0 AND typeof(?4)='blob' THEN NULL ELSE ?4 END \x00 IS ?\x00DELETE FROM main.\x00 AND (?\x00AND \x00INSERT INTO main.\x00) VALUES(?\x00, ?\x00INSERT INTO main.sqlite_stat1 VALUES(?1, CASE WHEN length(?2)=0 AND typeof(?2)='blob' THEN NULL ELSE ?2 END, ?3)\x00DELETE FROM main.sqlite_stat1 WHERE tbl=?1 AND idx IS CASE WHEN length(?2)=0 AND typeof(?2)='blob' THEN NULL ELSE ?2 END AND (?4 OR stat IS ?3)\x00SAVEPOINT replace_op\x00RELEASE replace_op\x00PRAGMA main.index_list(%Q)\x00PRAGMA main.index_xinfo(%Q)\x00 IS ?%d\x00CAST(random() AS TEXT)\x00unhex(hex(random()))\x00random()\x00 = \x00 = ?%d\x00UPDATE main.\"%w\" SET %s WHERE %s\x00SAVEPOINT update_op\x00ROLLBACK TO update_op\x00RELEASE update_op\x00SAVEPOINT changeset_apply\x00PRAGMA defer_foreign_keys = 1\x00sqlite3changeset_apply(): no such table: %s\x00sqlite3changeset_apply(): table %s has %d columns, expected %d or more\x00sqlite3changeset_apply(): primary key mismatch for table %s\x00PRAGMA defer_foreign_keys = 0\x00RELEASE changeset_apply\x00ROLLBACK TO changeset_apply\x00undefined\x00invalid change: %s value in PK of old.* record\x00invalid change: defined value in PK of new.* record\x00un\x00invalid change: column %d - old.* value is %sdefined but new.* is %sdefined\x00invalid change: column %d is undefined\x00invalid change: null value in PK\x00fts5: parser stack overflow\x00fts5: syntax error near \"%.*s\"\x00%z%.*s\x00wrong number of arguments to function highlight()\x00wrong number of arguments to function snippet()\x00wrong number of arguments to function fts5_get_locale()\x00non-integer argument passed to function fts5_get_locale()\x00snippet\x00highlight\x00bm25\x00fts5_get_locale\x00prefix\x00malformed prefix=... directive\x00too many prefix indexes (max %d)\x00prefix length out of range (max 999)\x00tokenize\x00multiple tokenize=... directives\x00parse error in tokenize directive\x00content\x00multiple content=... directives\x00%Q.%Q\x00contentless_delete\x00malformed contentless_delete=... directive\x00contentless_unindexed\x00content_rowid\x00multiple content_rowid=... directives\x00columnsize\x00malformed columnsize=... directive\x00locale\x00malformed locale=... directive\x00columns\x00malformed detail=... directive\x00tokendata\x00malformed tokendata=... directive\x00unrecognized option: \"%.*s\"\x00rank\x00reserved fts5 column name: %s\x00unindexed\x00unrecognized column option: %s\x00T.%Q\x00, T.%Q\x00, T.c%d\x00, NULL\x00, T.l%d\x00reserved fts5 table name: %s\x00parse error in \"%s\"\x00contentless_delete=1 requires a contentless table\x00contentless_delete=1 is incompatible with columnsize=0\x00contentless_unindexed=1 requires a contentless table\x00docsize\x00%Q.'%q_%s'\x00CREATE TABLE x(\x00%z%s%Q\x00%z, %Q HIDDEN, %s HIDDEN)\x00pgsz\x00hashsize\x00automerge\x00usermerge\x00crisismerge\x00deletemerge\x00secure-delete\x00insttoken\x00SELECT k, v FROM %Q.'%q_config'\x00version\x00invalid fts5 file format (found %d, expected %d or %d) - run 'rebuild'\x00unterminated string\x00fts5: syntax error near \"%.1s\"\x00OR\x00NOT\x00NEAR\x00expected integer, got \"%.*s\"\x00fts5: column queries are not supported (detail=none)\x00phrase\x00fts5: %s queries are not supported (detail!=full)\x00fts5 expression tree is too large (maximum depth %d)\x00fts5: corruption found reading blob %lld from table \"%s\"\x00fts5: corruption on page %d, segment %d, table \"%s\"\x00fts5: corruption in table \"%s\"\x00block\x00REPLACE INTO '%q'.'%q_data'(id, block) VALUES(?,?)\x00DELETE FROM '%q'.'%q_data' WHERE id>=? AND id<=?\x00DELETE FROM '%q'.'%q_idx' WHERE segid=?\x00\xff\x00\x00\x01\x00fts5: corrupt structure record for table \"%s\"\x00PRAGMA %Q.data_version\x00SELECT pgno FROM '%q'.'%q_idx' WHERE segid=? AND term<=? ORDER BY term DESC LIMIT 1\x00SELECT pgno FROM '%q'.'%q_idx' WHERE segid=? AND term>? ORDER BY term ASC LIMIT 1\x00INSERT INTO '%q'.'%q_idx'(segid,term,pgno) VALUES(?,?,?)\x00DELETE FROM '%q'.'%q_idx' WHERE (segid, (pgno/2)) = (?1, ?2)\x00REPLACE INTO %Q.'%q_config' VALUES ('version', %d)\x00%s_data\x00id INTEGER PRIMARY KEY, block BLOB\x00segid, term, pgno, PRIMARY KEY(segid, term)\x00\x00\x00SELECT segid, term, (pgno>>1), (pgno&1) FROM %Q.'%q_idx' WHERE segid=%d ORDER BY 1, 2\x00\x00\x00\x00\x00\x00fts5: checksum mismatch for table \"%s\"\x00recursively defined fts5 content table\x00DESC\x00ASC\x00SELECT rowid, rank FROM %Q.%Q ORDER BY %s(\"%w\"%s%s) %s\x00reads\x00unknown special query: %.*s\x00SELECT %s\x00no such function: %s\x00parse error in rank function: %s\x00%s: table does not support scanning\x00fts5: missing row %lld from content table %s\x00delete-all\x00'delete-all' may only be used with a contentless or external content fts5 table\x00rebuild\x00'rebuild' may not be used with a contentless fts5 table\x00merge\x00integrity-check\x00flush\x00%s a subset of columns on fts5 contentless-delete table: %s\x00%s contentless fts5 table: %s\x00cannot UPDATE\x00'delete' may not be used with a contentless_delete=1 table\x00cannot DELETE from contentless fts5 table: %s\x00fts5_locale() requires locale=1\x00no such cursor: %lld\x00no such tokenizer: %s\x00error in tokenizer constructor\x00fts5_api_ptr\x00fts5: 2026-10-16 14:45:20 555e07ef33f69a0957d24d8e555b702464a131d6f1607f4c3c1e4551e8e6ca76\x00config\x00malformed inverted index for FTS5 table %s.%s\x00unable to validate the inverted index for FTS5 table %s.%s: %s\x00fts5\x00fts5_source_id\x00fts5_locale\x00fts5_insttoken\x00SELECT %s FROM %s T WHERE T.%Q >= ? AND T.%Q <= ? ORDER BY T.%Q ASC\x00SELECT %s FROM %s T WHERE T.%Q <= ? AND T.%Q >= ? ORDER BY T.%Q DESC\x00SELECT %s FROM %s T WHERE T.%Q=?\x00INSERT INTO %Q.'%q_content' VALUES(%s)\x00REPLACE INTO %Q.'%q_content' VALUES(%s)\x00DELETE FROM %Q.'%q_content' WHERE id=?\x00REPLACE INTO %Q.'%q_docsize' VALUES(?,?%s)\x00DELETE FROM %Q.'%q_docsize' WHERE id=?\x00SELECT sz%s FROM %Q.'%q_docsize' WHERE id=?\x00REPLACE INTO %Q.'%q_config' VALUES(?,?)\x00SELECT %s FROM %s AS T\x00%z%s?%d\x00%z,?%d\x00,?\x00,origin\x00DROP TABLE IF EXISTS %Q.'%q_data';DROP TABLE IF EXISTS %Q.'%q_idx';DROP TABLE IF EXISTS %Q.'%q_config';\x00DROP TABLE IF EXISTS %Q.'%q_docsize';\x00DROP TABLE IF EXISTS %Q.'%q_content';\x00ALTER TABLE %Q.'%q_%s' RENAME TO '%q_%s';\x00CREATE TABLE %Q.'%q_%q'(%s)%s\x00fts5: error creating shadow table %q_%s: %s\x00id INTEGER PRIMARY KEY\x00, c%d\x00, l%d\x00id INTEGER PRIMARY KEY, sz BLOB\x00id INTEGER PRIMARY KEY, sz BLOB, origin INTEGER\x00k PRIMARY KEY, v\x00DELETE FROM %Q.'%q_data';DELETE FROM %Q.'%q_idx';\x00DELETE FROM %Q.'%q_docsize';\x00DELETE FROM %Q.'%q_content';\x00SELECT count(*) FROM %Q.'%q_%s'\x00tokenchars\x00separators\x00L* N* Co\x00categories\x00remove_diacritics\x00unicode61\x00porter\x00al\x00ance\x00ence\x00er\x00ic\x00able\x00ible\x00ant\x00ement\x00ment\x00ent\x00ion\x00ou\x00ism\x00ate\x00iti\x00ous\x00ive\x00ize\x00at\x00bl\x00ble\x00iz\x00ational\x00tional\x00tion\x00enci\x00anci\x00izer\x00logi\x00bli\x00alli\x00entli\x00eli\x00e\x00ousli\x00ization\x00ation\x00ator\x00alism\x00iveness\x00fulness\x00ful\x00ousness\x00aliti\x00iviti\x00biliti\x00ical\x00ness\x00icate\x00iciti\x00ative\x00alize\x00eed\x00ee\x00ed\x00ing\x00case_sensitive\x00trigram\x00ascii\x00col\x00row\x00instance\x00fts5vocab: unknown table type: %Q\x00CREATE TABlE vocab(term, col, doc, cnt)\x00CREATE TABlE vocab(term, doc, cnt)\x00CREATE TABlE vocab(term, doc, col, offset)\x00wrong number of vtable arguments\x00binary\x00recursive definition for %s.%s\x00SELECT t.%Q FROM %Q.%Q AS t WHERE t.%Q MATCH '*id'\x00no such fts5 table: %s.%s\x00fts5vocab\x002026-10-16 14:45:20 555e07ef33f69a0957d24d8e555b702464a131d6f1607f4c3c1e4551e8e6ca76\x00"

var _aAgg = [1]struct {
	FxStep  uintptr
	FxFinal uintptr
	FzName  uintptr
}{0: {FzName: __ccgo_ts + 30750}}

var _aAlterTableFuncs = [9]TFuncDef{0: {FnArg: int16(9), FfuncFlags: uint32(8652801), FzName: __ccgo_ts + 13086}, 1: {FnArg: int16(7), FfuncFlags: uint32(8652801), FzName: __ccgo_ts + 13107}, 2: {FnArg: int16(7), FfuncFlags: uint32(8652801), FzName: __ccgo_ts + 13127}, 3: {FnArg: int16(3), FfuncFlags: uint32(8652801), FzName: __ccgo_ts + 13146}, 4: {FnArg: int16(2), FfuncFlags: uint32(8652801), FzName: __ccgo_ts + 13165}, 5: {FnArg: int16(2), FfuncFlags: uint32(8652801), FzName: __ccgo_ts + 13188}, 6: {FnArg: int16(2), FfuncFlags: uint32(8652801), FzName: __ccgo_ts + 13211}, 7: {FnArg: int16(3), FfuncFlags: uint32(8652801), FzName: __ccgo_ts + 13223}, 8: {FnArg: int16(2), FfuncFlags: uint32(8652801), FzName: __ccgo_ts + 13245}}

var _aBuiltinFunc = [106]TFuncDef{0: {FnArg: int16(2), FfuncFlags: uint32(12863489), FpUserData: uintptr(1), FzName: __ccgo_ts + 17043}, 1: {FnArg: int16(2), FfuncFlags: uint32(12863489), FpUserData: uintptr(3), FzName: __ccgo_ts + 17063}, 2: {FnArg: int16(2), FfuncFlags: uint32(12863489), FpUserData: uintptr(2), FzName: __ccgo_ts + 17076}, 3: {FnArg: int16(1), FfuncFlags: uint32(12863489), FpUserData: uintptr(4), FzName: __ccgo_ts + 17094}, 4: {FnArg: int16(1), FfuncFlags: uint32(8390657), FzName: __ccgo_ts + 17103}, 5: {FnArg: int16(1), FfuncFlags: uint32(11010049), FzName: __ccgo_ts + 17111}, 6: {FnArg: int16(2), FfuncFlags: uint32(11010049), FzName: __ccgo_ts + 17111}, 7: {FnArg: int16(1), FfuncFlags: uint32(8396801), FzName: __ccgo_ts + 17126}, 8: {FnArg: int16(1), FfuncFlags: uint32(8396801), FzName: __ccgo_ts + 17152}, 9: {FnArg: int16(1), FfuncFlags: uint32(12585985), FpUserData: uintptr(99), FzName: __ccgo_ts + 17177}, 10: {FnArg: int16(2), FfuncFlags: uint32(12585985), FpUserData: uintptr(99), FzName: __ccgo_ts + 17186}, 11: {FnArg: int16(1), FfuncFlags: uint32(12585985), FpUserData: uintptr(99), FzName: __ccgo_ts + 17197}, 12: {FnArg: int16(1), FfuncFlags: uint32(12584961), FpUserData: uintptr(6), FzName: __ccgo_ts + 17204}, 13: {FnArg: int16(1), FfuncFlags: uint32(8390657), FpUserData: uintptr(1), FzName: __ccgo_ts + 17218}, 14: {FnArg: int16(2), FfuncFlags: uint32(8390657), FpUserData: uintptr(1), FzName: __ccgo_ts + 17218}, 15: {FnArg: int16(1), FfuncFlags: uint32(8390657), FpUserData: uintptr(2), FzName: __ccgo_ts + 17224}, 16: {FnArg: int16(2), FfuncFlags: uint32(8390657), FpUserData: uintptr(2), FzName: __ccgo_ts + 17224}, 17: {FnArg: int16(1), FfuncFlags: uint32(8390657), FpUserData: uintptr(3), FzName: __ccgo_ts + 17230}, 18: {FnArg: int16(2), FfuncFlags: uint32(8390657), FpUserData: uintptr(3), FzName: __ccgo_ts + 17230}, 19: {FnArg: int16(-int32(3)), FfuncFlags: uint32(8390689), FzName: __ccgo_ts + 17235}, 20: {FnArg: int16(1), FfuncFlags: uint32(142610465), FzName: __ccgo_ts + 17235}, 21: {FnArg: int16(-int32(3)), FfuncFlags: uint32(8390689), FpUserData: uintptr(1), FzName: __ccgo_ts + 17239}, 22: {FnArg: int16(1), FfuncFlags: uint32(142610465), FpUserData: uintptr(1), FzName: __ccgo_ts + 17239}, 23: {FnArg: int16(1), FfuncFlags: uint32(8390785), FzName: __ccgo_ts + 17243}, 24: {FnArg: int16(1), FfuncFlags: uint32(9439361), FzName: __ccgo_ts + 17250}, 25: {FnArg: int16(1), FfuncFlags: uint32(8390721), FzName: __ccgo_ts + 17258}, 26: {FnArg: int16(1), FfuncFlags: uint32(8390849), FzName: __ccgo_ts + 17265}, 27: {FnArg: int16(2), FfuncFlags: uint32(8390657), FzName: __ccgo_ts + 17278}, 28: {FnArg: int16(-int32(1)), FfuncFlags: uint32(8390657), FzName: __ccgo_ts + 17284}, 29: {FnArg: int16(-int32(1)), FfuncFlags: uint32(8390657), FzName: __ccgo_ts + 17291}, 30: {FnArg: int16(1), FfuncFlags: uint32(8390657), FzName: __ccgo_ts + 17298}, 31: {FnArg: int16(-int32(1)), FfuncFlags: uint32(8390657), FzName: __ccgo_ts + 17306}, 32: {FnArg: int16(1), FfuncFlags: uint32(8390657), FzName: __ccgo_ts + 17311}, 33: {FnArg: int16(1), FfuncFlags: uint32(8390657), FzName: __ccgo_ts + 17315}, 34: {FnArg: int16(2), FfuncFlags: uint32(8390657), FzName: __ccgo_ts + 17315}, 35: {FnArg: int16(1), FfuncFlags: uint32(8390657), FzName: __ccgo_ts + 17321}, 36: {FnArg: int16(1), FfuncFlags: uint32(8390657), FzName: __ccgo_ts + 17327}, 37: {FnArg: int16(1), FfuncFlags: uint32(8390657), FzName: __ccgo_ts + 17333}, 38: {FnArg: int16(1), FfuncFlags: uint32(8390657), FzName: __ccgo_ts + 17337}, 39: {FnArg: int16(2), FfuncFlags: uint32(8390657), FzName: __ccgo_ts + 17337}, 40: {FnArg: int16(-int32(3)), FfuncFlags: uint32(8390657), FzName: __ccgo_ts + 17343}, 41: {FnArg: int16(-int32(4)), FfuncFlags: uint32(8390657), FzName: __ccgo_ts + 17350}, 42: {FnArg: int16(2), FfuncFlags: uint32(12584961), FzName: __ccgo_ts + 17360}, 43: {FfuncFlags: uint32(8388609), FzName: __ccgo_ts + 17367}, 44: {FnArg: int16(1), FfuncFlags: uint32(8388609), FzName: __ccgo_ts + 17374}, 45: {FnArg: int16(2), FfuncFlags: uint32(8390689), FzName: __ccgo_ts + 17385}, 46: {FfuncFlags: uint32(8396801), FzName: __ccgo_ts + 17392}, 47: {FfuncFlags: uint32(8396801), FzName: __ccgo_ts + 17407}, 48: {FnArg: int16(2), FfuncFlags: uint32(11010049), FzName: __ccgo_ts + 17424}, 49: {FnArg: int16(1), FfuncFlags: uint32(8390657), FzName: __ccgo_ts + 17435}, 50: {FnArg: int16(1), FfuncFlags: uint32(8390657), FzName: __ccgo_ts + 17442}, 51: {FnArg: int16(1), FfuncFlags: uint32(8390657), FpUserData: uintptr(1), FzName: __ccgo_ts + 17448}, 52: {FfuncFlags: uint32(8388609), FzName: __ccgo_ts + 17461}, 53: {FfuncFlags: uint32(8388609), FzName: __ccgo_ts + 17479}, 54: {FfuncFlags: uint32(8388609), FzName: __ccgo_ts + 17487}, 55: {FnArg: int16(3), FfuncFlags: uint32(8390657), FzName: __ccgo_ts + 17501}, 56: {FnArg: int16(1), FfuncFlags: uint32(8390657), FzName: __ccgo_ts + 17509}, 57: {FnArg: int16(2), FfuncFlags: uint32(8390657), FzName: __ccgo_ts + 17518}, 58: {FnArg: int16(3), FfuncFlags: uint32(8390657), FzName: __ccgo_ts + 17518}, 59: {FnArg: int16(2), FfuncFlags: uint32(8390657), FzName: __ccgo_ts + 17525}, 60: {FnArg: int16(3), FfuncFlags: uint32(8390657), FzName: __ccgo_ts + 17525}, 61: {FnArg: int16(1), FfuncFlags: uint32(8388609), FzName: __ccgo_ts + 17535}, 62: {FnArg: int16(1), FfuncFlags: uint32(8388609), FzName: __ccgo_ts + 17539}, 63: {FnArg: int16(1), FfuncFlags: uint32(8388609), FzName: __ccgo_ts + 17545}, 64: {FfuncFlags: uint32(142606593), FzName: __ccgo_ts + 17549}, 65: {FnArg: int16(1), FfuncFlags: uint32(142606337), FzName: __ccgo_ts + 17549}, 66: {FnArg: int16(1), FfuncFlags: uint32(8388609), FzName: __ccgo_ts + 17555}, 67: {FnArg: int16(2), FfuncFlags: uint32(8388609), FzName: __ccgo_ts + 17555}, 68: {FnArg: int16(2), FfuncFlags: uint32(8388609), FzName: __ccgo_ts + 17568}, 69: {FnArg: int16(2), FfuncFlags: uint32(8390669), FpUserData: uintptr(unsafe.Pointer(&_globInfo)), FzName: __ccgo_ts + 17579}, 70: {FnArg: int16(2), FfuncFlags: uint32(8390661), FpUserData: uintptr(unsafe.Pointer(&_likeInfoNorm)), FzName: __ccgo_ts + 17038}, 71: {FnArg: int16(3), FfuncFlags: uint32(8390661), FpUserData: uintptr(unsafe.Pointer(&_likeInfoNorm)), FzName: __ccgo_ts + 17038}, 72: {FnArg: int16(1), FfuncFlags: uint32(8390657), FzName: __ccgo_ts + 17584}, 73: {FnArg: int16(1), FfuncFlags: uint32(8390657), FzName: __ccgo_ts + 1295}, 74: {FnArg: int16(1), FfuncFlags: uint32(8390657), FzName: __ccgo_ts + 1326}, 75: {FnArg: int16(1), FfuncFlags: uint32(8390657), FzName: __ccgo_ts + 17589}, 76: {FnArg: int16(1), FfuncFlags: uint32(8390657), FzName: __ccgo_ts + 17595}, 77: {FnArg: int16(1), FfuncFlags: uint32(8390657), FpUserData: uintptr(1), FzName: __ccgo_ts + 17598}, 78: {FnArg: int16(1), FfuncFlags: uint32(8390657), FpUserData: uintptr(1), FzName: __ccgo_ts + 17602}, 79: {FnArg: int16(1), FfuncFlags: uint32(8390657), FpUserData: uintptr(2), FzName: __ccgo_ts + 17608}, 80: {FnArg: int16(2), FfuncFlags: uint32(8390657), FzName: __ccgo_ts + 17598}, 81: {FnArg: int16(1), FfuncFlags: uint32(8390657), FzName: __ccgo_ts + 17613}, 82: {FnArg: int16(2), FfuncFlags: uint32(8390657), FzName: __ccgo_ts + 17617}, 83: {FnArg: int16(2), FfuncFlags: uint32(8390657), FzName: __ccgo_ts + 17621}, 84: {FnArg: int16(2), FfuncFlags: uint32(8390657), FzName: __ccgo_ts + 17627}, 85: {FnArg: int16(1), FfuncFlags: uint32(8390657), FzName: __ccgo_ts + 17631}, 86: {FnArg: int16(1), FfuncFlags: uint32(8390657), FzName: __ccgo_ts + 17636}, 87: {FnArg: int16(1), FfuncFlags: uint32(8390657), FzName: __ccgo_ts + 17641}, 88: {FnArg: int16(2), FfuncFlags: uint32(8390657), FzName: __ccgo_ts + 17646}, 89: {FnArg: int16(1), FfuncFlags: uint32(8390657), FzName: __ccgo_ts + 17652}, 90: {FnArg: int16(1), FfuncFlags: uint32(8390657), FzName: __ccgo_ts + 17656}, 91: {FnArg: int16(1), FfuncFlags: uint32(8390657), FzName: __ccgo_ts + 17660}, 92: {FnArg: int16(1), FfuncFlags: uint32(8390657), FzName: __ccgo_ts + 17664}, 93: {FnArg: int16(1), FfuncFlags: uint32(8390657), FzName: __ccgo_ts + 17669}, 94: {FnArg: int16(1), FfuncFlags: uint32(8390657), FzName: __ccgo_ts + 17674}, 95: {FnArg: int16(1), FfuncFlags: uint32(8390657), FzName: __ccgo_ts + 17679}, 96: {FnArg: int16(1), FfuncFlags: uint32(8390657), FzName: __ccgo_ts + 17685}, 97: {FnArg: int16(1), FfuncFlags: uint32(8390657), FzName: __ccgo_ts + 17691}, 98: {FnArg: int16(1), FfuncFlags: uint32(8390657), FzName: __ccgo_ts + 17697}, 99: {FnArg: int16(1), FfuncFlags: uint32(8390657), FzName: __ccgo_ts + 17702}, 100: {FnArg: int16(1), FfuncFlags: uint32(8390657), FzName: __ccgo_ts + 17710}, 101: {FfuncFlags: uint32(8390657), FzName: __ccgo_ts + 17718}, 102: {FnArg: int16(1), FfuncFlags: uint32(8390657), FzName: __ccgo_ts + 17721}, 103: {FnArg: int16(-int32(4)), FfuncFlags: uint32(12584961), FzName: __ccgo_ts + 7355}, 104: {FnArg: int16(-int32(4)), FfuncFlags: uint32(12584961), FpUserData: uintptr(5), FzName: __ccgo_ts + 17726}, 105: {FnArg: int16(-int32(4)), FfuncFlags: uint32(12584961), FpUserData: uintptr(5), FzName: __ccgo_ts + 17730}}

var _aCacheMode = [3]struct {
	Fz    uintptr
	Fmode int32
}{0: {Fz: __ccgo_ts + 26705, Fmode: int32(SQLITE_OPEN_SHAREDCACHE)}, 1: {Fz: __ccgo_ts + 26712, Fmode: int32(SQLITE_OPEN_PRIVATECACHE)}, 2: {}}

var _aFunc = [12]struct {
	FxFunc uintptr
	FnArg  int8
	FbPure uint8
	FzName uintptr
}{0: {FnArg: int8(1), FbPure: uint8(1), FzName: __ccgo_ts + 30607}, 1: {FnArg: int8(1), FbPure: uint8(1), FzName: __ccgo_ts + 30620}, 2: {FnArg: int8(1), FbPure: uint8(1), FzName: __ccgo_ts + 30633}, 3: {FnArg: int8(-int32(1)), FbPure: uint8(1), FzName: __ccgo_ts + 30646}, 4: {FnArg: int8(2), FbPure: uint8(1), FzName: __ccgo_ts + 30592}, 5: {FnArg: int8(3), FbPure: uint8(1), FzName: __ccgo_ts + 30658}, 6: {FnArg: int8(2), FbPure: uint8(1), FzName: __ccgo_ts + 30576}, 7: {FnArg: int8(1), FzName: __ccgo_ts + 30681}, 8: {FnArg: int8(1), FbPure: uint8(1), FzName: __ccgo_ts + 30695}, 9: {FnArg: int8(7), FbPure: uint8(1), FzName: __ccgo_ts + 30708}, 10: {FnArg: int8(4), FbPure: uint8(1), FzName: __ccgo_ts + 30722}, 11: {FnArg: int8(1), FbPure: uint8(1), FzName: __ccgo_ts + 30738}}

var _aJsonFunc = [36]TFuncDef{0: {FnArg: int16(1), FfuncFlags: uint32(25200641), FzName: __ccgo_ts + 14129}, 1: {FnArg: int16(1), FfuncFlags: uint32(8423425), FpUserData: uintptr(16), FzName: __ccgo_ts + 27516}, 2: {FnArg: int16(-int32(1)), FfuncFlags: uint32(26216449), FzName: __ccgo_ts + 27522}, 3: {FnArg: int16(-int32(1)), FfuncFlags: uint32(26216449), FpUserData: uintptr(16), FzName: __ccgo_ts + 27533}, 4: {FnArg: int16(-int32(1)), FfuncFlags: uint32(26249217), FpUserData: uintptr(8), FzName: __ccgo_ts + 27545}, 5: {FnArg: int16(-int32(1)), FfuncFlags: uint32(9472001), FpUserData: uintptr(24), FzName: __ccgo_ts + 27563}, 6: {FnArg: int16(1), FfuncFlags: uint32(8423425), FzName: __ccgo_ts + 27582}, 7: {FnArg: int16(2), FfuncFlags: uint32(8423425), FzName: __ccgo_ts + 27582}, 8: {FnArg: int16(1), FfuncFlags: uint32(8423425), FzName: __ccgo_ts + 27600}, 9: {FnArg: int16(-int32(1)), FfuncFlags: uint32(25200641), FzName: __ccgo_ts + 27620}, 10: {FnArg: int16(-int32(1)), FfuncFlags: uint32(8423425), FpUserData: uintptr(16), FzName: __ccgo_ts + 27633}, 11: {FnArg: int16(2), FfuncFlags: uint32(25200641), FpUserData: uintptr(1), FzName: __ccgo_ts + 27647}, 12: {FnArg: int16(2), FfuncFlags: uint32(8423425), FpUserData: uintptr(2), FzName: __ccgo_ts + 27650}, 13: {FnArg: int16(-int32(1)), FfuncFlags: uint32(26249217), FzName: __ccgo_ts + 27654}, 14: {FnArg: int16(-int32(1)), FfuncFlags: uint32(9472001), FpUserData: uintptr(16), FzName: __ccgo_ts + 27666}, 15: {FnArg: int16(-int32(1)), FfuncFlags: uint32(26216449), FzName: __ccgo_ts + 27679}, 16: {FnArg: int16(-int32(1)), FfuncFlags: uint32(26216449), FpUserData: uintptr(16), FzName: __ccgo_ts + 27691}, 17: {FnArg: int16(2), FfuncFlags: uint32(25200641), FzName: __ccgo_ts + 27704}, 18: {FnArg: int16(2), FfuncFlags: uint32(8423425), FpUserData: uintptr(16), FzName: __ccgo_ts + 27715}, 19: {FnArg: int16(1), FfuncFlags: uint32(8423425), FzName: __ccgo_ts + 27727}, 20: {FnArg: int16(2), FfuncFlags: uint32(8423425), FzName: __ccgo_ts + 27727}, 21: {FnArg: int16(1), FfuncFlags: uint32(26216449), FzName: __ccgo_ts + 27739}, 22: {FnArg: int16(-int32(1)), FfuncFlags: uint32(25200641), FzName: __ccgo_ts + 27750}, 23: {FnArg: int16(-int32(1)), FfuncFlags: uint32(8423425), FpUserData: uintptr(16), FzName: __ccgo_ts + 27762}, 24: {FnArg: int16(-int32(1)), FfuncFlags: uint32(26249217), FzName: __ccgo_ts + 27775}, 25: {FnArg: int16(-int32(1)), FfuncFlags: uint32(9472001), FpUserData: uintptr(16), FzName: __ccgo_ts + 27788}, 26: {FnArg: int16(-int32(1)), FfuncFlags: uint32(26249217), FpUserData: uintptr(4), FzName: __ccgo_ts + 27802}, 27: {FnArg: int16(-int32(1)), FfuncFlags: uint32(9472001), FpUserData: uintptr(20), FzName: __ccgo_ts + 27811}, 28: {FnArg: int16(1), FfuncFlags: uint32(8423425), FzName: __ccgo_ts + 27821}, 29: {FnArg: int16(2), FfuncFlags: uint32(8423425), FzName: __ccgo_ts + 27821}, 30: {FnArg: int16(1), FfuncFlags: uint32(8423425), FzName: __ccgo_ts + 27831}, 31: {FnArg: int16(2), FfuncFlags: uint32(8423425), FzName: __ccgo_ts + 27831}, 32: {FnArg: int16(1), FfuncFlags: uint32(26216449), FzName: __ccgo_ts + 27842}, 33: {FnArg: int16(1), FfuncFlags: uint32(26216449), FpUserData: uintptr(16), FzName: __ccgo_ts + 27859}, 34: {FnArg: int16(2), FfuncFlags: uint32(26216449), FzName: __ccgo_ts + 27877}, 35: {FnArg: int16(2), FfuncFlags: uint32(26216449), FpUserData: uintptr(16), FzName: __ccgo_ts + 27895}}

var _aMap = [6]struct {
	FzFilesystem uintptr
	FpMethods    uintptr
}{0: {FzFilesystem: __ccgo_ts + 3992, FpMethods: uintptr(unsafe.Pointer(&_posixIoMethods))}, 1: {FzFilesystem: __ccgo_ts + 3996, FpMethods: uintptr(unsafe.Pointer(&_posixIoMethods))}, 2: {FzFilesystem: __ccgo_ts + 4000, FpMethods: uintptr(unsafe.Pointer(&_afpIoMethods))}, 3: {FzFilesystem: __ccgo_ts + 4006, FpMethods: uintptr(unsafe.Pointer(&_afpIoMethods))}, 4: {FzFilesystem: __ccgo_ts + 4012, FpMethods: uintptr(unsafe.Pointer(&_nolockIoMethods))}, 5: {}}

var _aMap1 = [5]uint8{0: uint8(SQLITE_ROLLBACK), 1: uint8(SQLITE_ABORT), 2: uint8(SQLITE_FAIL), 3: uint8(SQLITE_IGNORE), 4: uint8(SQLITE_REPLACE)}

var _aMsg = [29]uintptr{0: __ccgo_ts + 25892, 1: __ccgo_ts + 25905, 3: __ccgo_ts + 25921, 4: __ccgo_ts + 25946, 5: __ccgo_ts + 25960, 6: __ccgo_ts + 25979, 7: __ccgo_ts + 1700, 8: __ccgo_ts + 26004, 9: __ccgo_ts + 26041, 10: __ccgo_ts + 26053, 11: __ccgo_ts + 26068, 12: __ccgo_ts + 26101, 13: __ccgo_ts + 26119, 14: __ccgo_ts + 26144, 15: __ccgo_ts + 26173, 17: __ccgo_ts + 6645, 18: __ccgo_ts + 5996, 19: __ccgo_ts + 26190, 20: __ccgo_ts + 26208, 21: __ccgo_ts + 26226, 23: __ccgo_ts + 26260, 25: __ccgo_ts + 26281, 26: __ccgo_ts + 26307, 27: __ccgo_ts + 26330, 28: __ccgo_ts + 26351}

var _aNanInfName = [5]TNanInfName{0: {Fc1: int8('i'), Fc2: int8('I'), Fn: int8(3), FeType: int8(JSONB_FLOAT), FnRepl: int8(7), FzMatch: __ccgo_ts + 27027, FzRepl: __ccgo_ts + 27031}, 1: {Fc1: int8('i'), Fc2: int8('I'), Fn: int8(8), FeType: int8(JSONB_FLOAT), FnRepl: int8(7), FzMatch: __ccgo_ts + 27039, FzRepl: __ccgo_ts + 27031}, 2: {Fc1: int8('n'), Fc2: int8('N'), Fn: int8(3), FnRepl: int8(4), FzMatch: __ccgo_ts + 1721, FzRepl: __ccgo_ts + 1716}, 3: {Fc1: int8('q'), Fc2: int8('Q'), Fn: int8(4), FnRepl: int8(4), FzMatch: __ccgo_ts + 27048, FzRepl: __ccgo_ts + 1716}, 4: {Fc1: int8('s'), Fc2: int8('S'), Fn: int8(4), FnRepl: int8(4), FzMatch: __ccgo_ts + 27053, FzRepl: __ccgo_ts + 1716}}

var _aOp = [4]struct {
	FzOp uintptr
	FeOp uint8
}{0: {FzOp: __ccgo_ts + 18248, FeOp: uint8(SQLITE_INDEX_CONSTRAINT_MATCH)}, 1: {FzOp: __ccgo_ts + 17579, FeOp: uint8(SQLITE_INDEX_CONSTRAINT_GLOB)}, 2: {FzOp: __ccgo_ts + 17038, FeOp: uint8(SQLITE_INDEX_CONSTRAINT_LIKE)}, 3: {FzOp: __ccgo_ts + 24471, FeOp: uint8(SQLITE_INDEX_CONSTRAINT_REGEXP)}}

var _aOpenMode = [5]struct {
	Fz    uintptr
	Fmode int32
}{0: {Fz: __ccgo_ts + 26725, Fmode: int32(SQLITE_OPEN_READONLY)}, 1: {Fz: __ccgo_ts + 26728, Fmode: int32(SQLITE_OPEN_READWRITE)}, 2: {Fz: __ccgo_ts + 26731, Fmode: int32(6)}, 3: {Fz: __ccgo_ts + 19485, Fmode: int32(SQLITE_OPEN_MEMORY)}, 4: {}}

var _aPragmaName = [67]TPragmaName{0: {FzName: __ccgo_ts + 18468, FePragTyp: uint8(PragTyp_ANALYSIS_LIMIT), FmPragFlg: uint8(PragFlg_Result0)}, 1: {FzName: __ccgo_ts + 18483, FePragTyp: uint8(PragTyp_HEADER_VALUE), FmPragFlg: uint8(20), FiArg: uint64(BTREE_APPLICATION_ID)}, 2: {FzName: __ccgo_ts + 18498, FePragTyp: uint8(PragTyp_AUTO_VACUUM), FmPragFlg: uint8(149)}, 3: {FzName: __ccgo_ts + 18510, FePragTyp: uint8(PragTyp_FLAG), FmPragFlg: uint8(20), FiArg: uint64(SQLITE_AutoIndex)}, 4: {FzName: __ccgo_ts + 18526, FePragTyp: uint8(PragTyp_BUSY_TIMEOUT), FmPragFlg: uint8(PragFlg_Result0), FiPragCName: uint8(56), FnPragCName: uint8(1)}, 5: {FzName: __ccgo_ts + 18449, FePragTyp: uint8(PragTyp_CACHE_SIZE), FmPragFlg: uint8(149)}, 6: {FzName: __ccgo_ts + 18539, FePragTyp: uint8(PragTyp_CACHE_SPILL), FmPragFlg: uint8(148)}, 7: {FzName: __ccgo_ts + 18551, FePragTyp: uint8(PragTyp_CASE_SENSITIVE_LIKE), FmPragFlg: uint8(PragFlg_NoColumns)}, 8: {FzName: __ccgo_ts + 18571, FePragTyp: uint8(PragTyp_FLAG), FmPragFlg: uint8(20), FiArg: uint64(SQLITE_CellSizeCk)}, 9: {FzName: __ccgo_ts + 18587, FePragTyp: uint8(PragTyp_FLAG), FmPragFlg: uint8(20), FiArg: uint64(SQLITE_CkptFullFSync)}, 10: {FzName: __ccgo_ts + 18608, FePragTyp: uint8(PragTyp_COLLATION_LIST), FmPragFlg: uint8(PragFlg_Result0), FiPragCName: uint8(33), FnPragCName: uint8(2)}, 11: {FzName: __ccgo_ts + 18623, FePragTyp: uint8(PragTyp_COMPILE_OPTIONS), FmPragFlg: uint8(PragFlg_Result0)}, 12: {FzName: __ccgo_ts + 18639, FePragTyp: uint8(PragTyp_FLAG), FmPragFlg: uint8(20), FiArg: uint64(4294967296)}, 13: {FzName: __ccgo_ts + 18653, FePragTyp: uint8(PragTyp_HEADER_VALUE), FmPragFlg: uint8(24), FiArg: uint64(BTREE_DATA_VERSION)}, 14: {FzName: __ccgo_ts + 18666, FePragTyp: uint8(PragTyp_DATABASE_LIST), FmPragFlg: uint8(PragFlg_Result0), FiPragCName: uint8(50), FnPragCName: uint8(3)}, 15: {FzName: __ccgo_ts + 18680, FePragTyp: uint8(PragTyp_DEFAULT_CACHE_SIZE), FmPragFlg: uint8(149), FiPragCName: uint8(55), FnPragCName: uint8(1)}, 16: {FzName: __ccgo_ts + 18699, FePragTyp: uint8(PragTyp_FLAG), FmPragFlg: uint8(20), FiArg: uint64(SQLITE_DeferFKs)}, 17: {FzName: __ccgo_ts + 18718, FePragTyp: uint8(PragTyp_FLAG), FmPragFlg: uint8(20), FiArg: uint64(SQLITE_NullCallback)}, 18: {FzName: __ccgo_ts + 18741, FePragTyp: uint8(PragTyp_ENCODING), FmPragFlg: uint8(20)}, 19: {FzName: __ccgo_ts + 18750, FePragTyp: uint8(PragTyp_FOREIGN_KEY_CHECK), FmPragFlg: uint8(113), FiPragCName: uint8(43), FnPragCName: uint8(4)}, 20: {FzName: __ccgo_ts + 18768, FePragTyp: uint8(PragTyp_FOREIGN_KEY_LIST), FmPragFlg: uint8(97), FnPragCName: uint8(8)}, 21: {FzName: __ccgo_ts + 18785, FePragTyp: uint8(PragTyp_FLAG), FmPragFlg: uint8(20), FiArg: uint64(SQLITE_ForeignKeys)}, 22: {FzName: __ccgo_ts + 18798, FePragTyp: uint8(PragTyp_HEADER_VALUE), FmPragFlg: uint8(24)}, 23: {FzName: __ccgo_ts + 18813, FePragTyp: uint8(PragTyp_FLAG), FmPragFlg: uint8(20), FiArg: uint64(SQLITE_FullColNames)}, 24: {FzName: __ccgo_ts + 18831, FePragTyp: uint8(PragTyp_FLAG), FmPragFlg: uint8(20), FiArg: uint64(SQLITE_FullFSync)}, 25: {FzName: __ccgo_ts + 18841, FePragTyp: uint8(PragTyp_FUNCTION_LIST), FmPragFlg: uint8(PragFlg_Result0), FiPragCName: uint8(15), FnPragCName: uint8(6)}, 26: {FzName: __ccgo_ts + 18855, FePragTyp: uint8(PragTyp_HARD_HEAP_LIMIT), FmPragFlg: uint8(PragFlg_Result0)}, 27: {FzName: __ccgo_ts + 18871, FePragTyp: uint8(PragTyp_FLAG), FmPragFlg: uint8(20), FiArg: uint64(SQLITE_IgnoreChecks)}, 28: {FzName: __ccgo_ts + 18896, FePragTyp: uint8(PragTyp_INCREMENTAL_VACUUM), FmPragFlg: uint8(3)}, 29: {FzName: __ccgo_ts + 18915, FePragTyp: uint8(PragTyp_INDEX_INFO), FmPragFlg: uint8(97), FiPragCName: uint8(27), FnPragCName: uint8(3)}, 30: {FzName: __ccgo_ts + 18926, FePragTyp: uint8(PragTyp_INDEX_LIST), FmPragFlg: uint8(97), FiPragCName: uint8(33), FnPragCName: uint8(5)}, 31: {FzName: __ccgo_ts + 18937, FePragTyp: uint8(PragTyp_INDEX_INFO), FmPragFlg: uint8(97), FiPragCName: uint8(27), FnPragCName: uint8(6), FiArg: uint64(1)}, 32: {FzName: __ccgo_ts + 18949, FePragTyp: uint8(PragTyp_INTEGRITY_CHECK), FmPragFlg: uint8(113)}, 33: {FzName: __ccgo_ts + 18965, FePragTyp: uint8(PragTyp_JOURNAL_MODE), FmPragFlg: uint8(145)}, 34: {FzName: __ccgo_ts + 18978, FePragTyp: uint8(PragTyp_JOURNAL_SIZE_LIMIT), FmPragFlg: uint8(144)}, 35: {FzName: __ccgo_ts + 18997, FePragTyp: uint8(PragTyp_FLAG), FmPragFlg: uint8(20), FiArg: uint64(SQLITE_LegacyAlter)}, 36: {FzName: __ccgo_ts + 19016, FePragTyp: uint8(PragTyp_LOCK_PROXY_FILE), FmPragFlg: uint8(PragFlg_NoColumns1)}, 37: {FzName: __ccgo_ts + 19032, FePragTyp: uint8(PragTyp_LOCKING_MODE), FmPragFlg: uint8(144)}, 38: {FzName: __ccgo_ts + 19045, FePragTyp: uint8(PragTyp_PAGE_COUNT), FmPragFlg: uint8(145)}, 39: {FzName: __ccgo_ts + 19060, FePragTyp: uint8(PragTyp_MMAP_SIZE)}, 40: {FzName: __ccgo_ts + 19070, FePragTyp: uint8(PragTyp_MODULE_LIST), FmPragFlg: uint8(PragFlg_Result0), FiPragCName: uint8(9), FnPragCName: uint8(1)}, 41: {FzName: __ccgo_ts + 19082, FePragTyp: uint8(PragTyp_OPTIMIZE), FmPragFlg: uint8(33)}, 42: {FzName: __ccgo_ts + 19091, FePragTyp: uint8(PragTyp_PAGE_COUNT), FmPragFlg: uint8(145)}, 43: {FzName: __ccgo_ts + 19102, FePragTyp: uint8(PragTyp_PAGE_SIZE), FmPragFlg: uint8(148)}, 44: {FzName: __ccgo_ts + 19112, FePragTyp: uint8(PragTyp_PRAGMA_LIST), FmPragFlg: uint8(PragFlg_Result0), FiPragCName: uint8(9), FnPragCName: uint8(1)}, 45: {FzName: __ccgo_ts + 19124, FePragTyp: uint8(PragTyp_FLAG), FmPragFlg: uint8(20), FiArg: uint64(SQLITE_QueryOnly)}, 46: {FzName: __ccgo_ts + 19135, FePragTyp: uint8(PragTyp_INTEGRITY_CHECK), FmPragFlg: uint8(113)}, 47: {FzName: __ccgo_ts + 19147, FePragTyp: uint8(PragTyp_FLAG), FmPragFlg: uint8(20), FiArg: uint64(17179869184)}, 48: {FzName: __ccgo_ts + 19164, FePragTyp: uint8(PragTyp_FLAG), FmPragFlg: uint8(20), FiArg: uint64(SQLITE_RecTriggers)}, 49: {FzName: __ccgo_ts + 19183, FePragTyp: uint8(PragTyp_FLAG), FmPragFlg: uint8(20), FiArg: uint64(SQLITE_ReverseOrder)}, 50: {FzName: __ccgo_ts + 19209, FePragTyp: uint8(PragTyp_HEADER_VALUE), FmPragFlg: uint8(20), FiArg: uint64(BTREE_SCHEMA_VERSION)}, 51: {FzName: __ccgo_ts + 19224, FePragTyp: uint8(PragTyp_SECURE_DELETE), FmPragFlg: uint8(PragFlg_Result0)}, 52: {FzName: __ccgo_ts + 19238, FePragTyp: uint8(PragTyp_FLAG), FmPragFlg: uint8(20), FiArg: uint64(SQLITE_ShortColNames)}, 53: {FzName: __ccgo_ts + 19257, FePragTyp: uint8(PragTyp_SHRINK_MEMORY), FmPragFlg: uint8(PragFlg_NoColumns)}, 54: {FzName: __ccgo_ts + 19271, FePragTyp: uint8(PragTyp_SOFT_HEAP_LIMIT), FmPragFlg: uint8(PragFlg_Result0)}, 55: {FzName: __ccgo_ts + 19287, FePragTyp: uint8(PragTyp_SYNCHRONOUS), FmPragFlg: uint8(149)}, 56: {FzName: __ccgo_ts + 19299, FePragTyp: uint8(PragTyp_TABLE_INFO), FmPragFlg: uint8(97), FiPragCName: uint8(8), FnPragCName: uint8(6)}, 57: {FzName: __ccgo_ts + 19310, FePragTyp: uint8(PragTyp_TABLE_LIST), FmPragFlg: uint8(33), FiPragCName: uint8(21), FnPragCName: uint8(6)}, 58: {FzName: __ccgo_ts + 19321, FePragTyp: uint8(PragTyp_TABLE_INFO), FmPragFlg: uint8(97), FiPragCName: uint8(8), FnPragCName: uint8(7), FiArg: uint64(1)}, 59: {FzName: __ccgo_ts + 19333, FePragTyp: uint8(PragTyp_TEMP_STORE), FmPragFlg: uint8(20)}, 60: {FzName: __ccgo_ts + 19344, FePragTyp: uint8(PragTyp_TEMP_STORE_DIRECTORY), FmPragFlg: uint8(PragFlg_NoColumns1)}, 61: {FzName: __ccgo_ts + 19365, FePragTyp: uint8(PragTyp_THREADS), FmPragFlg: uint8(PragFlg_Result0)}, 62: {FzName: __ccgo_ts + 19373, FePragTyp: uint8(PragTyp_FLAG), FmPragFlg: uint8(20), FiArg: uint64(SQLITE_TrustedSchema)}, 63: {FzName: __ccgo_ts + 19388, FePragTyp: uint8(PragTyp_HEADER_VALUE), FmPragFlg: uint8(20), FiArg: uint64(BTREE_USER_VERSION)}, 64: {FzName: __ccgo_ts + 19401, FePragTyp: uint8(PragTyp_WAL_AUTOCHECKPOINT)}, 65: {FzName: __ccgo_ts + 19420, FePragTyp: uint8(PragTyp_WAL_CHECKPOINT), FmPragFlg: uint8(PragFlg_NeedSchema), FiPragCName: uint8(47), FnPragCName: uint8(3)}, 66: {FzName: __ccgo_ts + 19435, FePragTyp: uint8(PragTyp_FLAG), FmPragFlg: uint8(20), FiArg: uint64(134217729)}}

var _aTable = [3]struct {
	FzName uintptr
	FzCols uintptr
}{0: {FzName: __ccgo_ts + 13268, FzCols: __ccgo_ts + 13281}, 1: {FzName: __ccgo_ts + 13294, FzCols: __ccgo_ts + 13307}, 2: {FzName: __ccgo_ts + 13335}}

var _aVfs = [9]Tsqlite3_vfs{0: {FiVersion: int32(3), FszOsFile: int32(128), FmxPathname: int32(MAX_PATHNAME), FzName: __ccgo_ts + 4395}, 1: {FiVersion: int32(3), FszOsFile: int32(128), FmxPathname: int32(MAX_PATHNAME), FzName: __ccgo_ts + 4400}, 2: {FiVersion: int32(3), FszOsFile: int32(128), FmxPathname: int32(MAX_PATHNAME), FzName: __ccgo_ts + 4410}, 3: {FiVersion: int32(3), FszOsFile: int32(128), FmxPathname: int32(MAX_PATHNAME), FzName: __ccgo_ts + 4028}, 4: {FiVersion: int32(3), FszOsFile: int32(128), FmxPathname: int32(MAX_PATHNAME), FzName: __ccgo_ts + 4423}, 5: {FiVersion: int32(3), FszOsFile: int32(128), FmxPathname: int32(MAX_PATHNAME), FzName: __ccgo_ts + 4434}, 6: {FiVersion: int32(3), FszOsFile: int32(128), FmxPathname: int32(MAX_PATHNAME), FzName: __ccgo_ts + 4445}, 7: {FiVersion: int32(3), FszOsFile: int32(128), FmxPathname: int32(MAX_PATHNAME), FzName: __ccgo_ts + 4454}, 8: {FiVersion: int32(3), FszOsFile: int32(128), FmxPathname: int32(MAX_PATHNAME), FzName: __ccgo_ts + 4463}}

var _afpIoFinder = uintptr(0)

var _afpIoMethods = Tsqlite3_io_methods{FiVersion: int32(1)}

func _afpUnlock(tls *libc.TLS, id uintptr, eFileLock int32) (r int32) {
	var context, pFile, pInode uintptr
	var rc, sharedLockByte, skipShared int32
	var sharedLockByte1 uint64
	rc = SQLITE_OK
	pFile = id
	context = (*TunixFile)(unsafe.Pointer(pFile)).FlockingContext
	skipShared = 0
	if int32((*TunixFile)(unsafe.Pointer(pFile)).FeFileLock) <= eFileLock {
		return SQLITE_OK
	}
	pInode = (*TunixFile)(unsafe.Pointer(pFile)).FpInode
	Xsqlite3_mutex_enter(tls, (*TunixInodeInfo)(unsafe.Pointer(pInode)).FpLockMutex)
	if int32((*TunixFile)(unsafe.Pointer(pFile)).FeFileLock) > 1 {
		if int32((*TunixFile)(unsafe.Pointer(pFile)).FeFileLock) == 4 {
			rc = _afpSetLock(tls, (*TafpLockingContext)(unsafe.Pointer(context)).FdbPath, pFile, uint64(_sqlite3PendingByte+int32(2)), uint64(SHARED_SIZE), 0)
			if rc == SQLITE_OK && (eFileLock == 1 || (*TunixInodeInfo)(unsafe.Pointer(pInode)).FnShared > 1) {
				sharedLockByte = int32(uint64(_sqlite3PendingByte+int32(2)) + (*TunixInodeInfo)(unsafe.Pointer(pInode)).FsharedByte)
				rc = _afpSetLock(tls, (*TafpLockingContext)(unsafe.Pointer(context)).FdbPath, pFile, uint64(sharedLockByte), uint64(1), int32(1))
			} else {
				skipShared = int32(1)
			}
		}
		if rc == SQLITE_OK && int32((*TunixFile)(unsafe.Pointer(pFile)).FeFileLock) >= 3 {
			rc = _afpSetLock(tls, (*TafpLockingContext)(unsafe.Pointer(context)).FdbPath, pFile, uint64(_sqlite3PendingByte), uint64(1), 0)
		}
		if rc == SQLITE_OK && int32((*TunixFile)(unsafe.Pointer(pFile)).FeFileLock) >= 2 && (*TafpLockingContext)(unsafe.Pointer(context)).Freserved != 0 {
			rc = _afpSetLock(tls, (*TafpLockingContext)(unsafe.Pointer(context)).FdbPath, pFile, uint64(_sqlite3PendingByte+int32(1)), uint64(1), 0)
			if !(rc != 0) {
				(*TafpLockingContext)(unsafe.Pointer(context)).Freserved = 0
			}
		}
		if rc == SQLITE_OK && (eFileLock == 1 || (*TunixInodeInfo)(unsafe.Pointer(pInode)).FnShared > 1) {
			(*TunixInodeInfo)(unsafe.Pointer(pInode)).FeFileLock = uint8(SHARED_LOCK)
		}
	}
	if rc == SQLITE_OK && eFileLock == NO_LOCK {
		sharedLockByte1 = uint64(_sqlite3PendingByte+int32(2)) + (*TunixInodeInfo)(unsafe.Pointer(pInode)).FsharedByte
		(*TunixInodeInfo)(unsafe.Pointer(pInode)).FnShared = (*TunixInodeInfo)(unsafe.Pointer(pInode)).FnShared - 1
		if (*TunixInodeInfo)(unsafe.Pointer(pInode)).FnShared == 0 {
			if !(skipShared != 0) {
				rc = _afpSetLock(tls, (*TafpLockingContext)(unsafe.Pointer(context)).FdbPath, pFile, sharedLockByte1, uint64(1), 0)
			}
			if !(rc != 0) {
				(*TunixInodeInfo)(unsafe.Pointer(pInode)).FeFileLock = uint8(NO_LOCK)
				(*TunixFile)(unsafe.Pointer(pFile)).FeFileLock = uint8(NO_LOCK)
			}
		}
		if rc == SQLITE_OK {
			(*TunixInodeInfo)(unsafe.Pointer(pInode)).FnLock = (*TunixInodeInfo)(unsafe.Pointer(pInode)).FnLock - 1
			if (*TunixInodeInfo)(unsafe.Pointer(pInode)).FnLock == 0 {
				_closePendingFds(tls, pFile)
			}
		}
	}
	Xsqlite3_mutex_leave(tls, (*TunixInodeInfo)(unsafe.Pointer(pInode)).FpLockMutex)
	if rc == SQLITE_OK {
		(*TunixFile)(unsafe.Pointer(pFile)).FeFileLock = uint8(eFileLock)
	}
	return rc
}

func _analyzeOneTable(tls *libc.TLS, pParse uintptr, pTab uintptr, pOnlyIdx uintptr, iStatCur int32, iMem int32, iTab int32) {
	var aGotoChng, db, pColl, pIdx, pPk, pStat1, pX, v, zIdxName uintptr
	var addrGotoEnd, addrIsNull, addrNext, addrNextRow, doOnce, endDistinctTest, i, iDb, iIdxCur, iTabCur, j, j1, j2, j3, jZeroRows, k, mxCol, nCol, nColTest, nColX, regChng, regCol, regDLt, regEq, regIdxname, regKey, regLt, regNewRowid, regPrev, regRowid, regSample, regSampleRowid, regStat, regStat1, regTabname, regTemp, regTemp2, v1, v2, v3, v4, v5, v6, v7, v8, v9 int32
	var needTableCnt, seekOp Tu8
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	jZeroRows = -int32(1)
	needTableCnt = uint8(1)
	v1 = iMem
	iMem = iMem + 1
	regNewRowid = v1
	v2 = iMem
	iMem = iMem + 1
	regStat = v2
	v3 = iMem
	iMem = iMem + 1
	regChng = v3
	v4 = iMem
	iMem = iMem + 1
	regRowid = v4
	v5 = iMem
	iMem = iMem + 1
	regTemp = v5
	v6 = iMem
	iMem = iMem + 1
	regTemp2 = v6
	v7 = iMem
	iMem = iMem + 1
	regTabname = v7
	v8 = iMem
	iMem = iMem + 1
	regIdxname = v8
	v9 = iMem
	iMem = iMem + 1
	regStat1 = v9
	regPrev = iMem
	doOnce = int32(1)
	pStat1 = uintptr(0)
	_sqlite3TouchRegister(tls, pParse, iMem)
	v = _sqlite3GetVdbe(tls, pParse)
	if v == 0 || pTab == 0 {
		return
	}
	if !(int32((*TTable)(unsafe.Pointer(pTab)).FeTabType) == int32(0)) {
		return
	}
	if Xsqlite3_strlike(tls, __ccgo_ts+13465, (*TTable)(unsafe.Pointer(pTab)).FzName, uint32('\\')) == 0 {
		return
	}
	iDb = _sqlite3SchemaToIndex(tls, db, (*TTable)(unsafe.Pointer(pTab)).FpSchema)
	if _sqlite3AuthCheck(tls, pParse, int32(SQLITE_ANALYZE), (*TTable)(unsafe.Pointer(pTab)).FzName, uintptr(0), (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb)*32))).FzDbSName) != 0 {
		return
	}
	if (*Tsqlite3)(unsafe.Pointer(db)).FxPreUpdateCallback != 0 {
		pStat1 = _sqlite3DbMallocZero(tls, db, uint64(133))
		if pStat1 == 0 {
			return
		}
		(*TTable)(unsafe.Pointer(pStat1)).FzName = pStat1 + 1*120
		libc.X__builtin___memcpy_chk(tls, (*TTable)(unsafe.Pointer(pStat1)).FzName, __ccgo_ts+13268, uint64(13), ^t__predefined_size_t(0))
		(*TTable)(unsafe.Pointer(pStat1)).FnCol = int16(3)
		(*TTable)(unsafe.Pointer(pStat1)).FiPKey = int16(-int32(1))
		_sqlite3VdbeAddOp4(tls, (*TParse)(unsafe.Pointer(pParse)).FpVdbe, int32(OP_Noop), 0, 0, 0, pStat1, -int32(7))
	}
	_sqlite3TableLock(tls, pParse, iDb, (*TTable)(unsafe.Pointer(pTab)).Ftnum, uint8(0), (*TTable)(unsafe.Pointer(pTab)).FzName)
	v1 = iTab
	iTab = iTab + 1
	iTabCur = v1
	v1 = iTab
	iTab = iTab + 1
	iIdxCur = v1
	if (*TParse)(unsafe.Pointer(pParse)).FnTab > iTab {
		v1 = (*TParse)(unsafe.Pointer(pParse)).FnTab
	} else {
		v1 = iTab
	}
	(*TParse)(unsafe.Pointer(pParse)).FnTab = v1
	_sqlite3OpenTable(tls, pParse, iTabCur, iDb, pTab, int32(OP_OpenRead))
	_sqlite3VdbeLoadString(tls, v, regTabname, (*TTable)(unsafe.Pointer(pTab)).FzName)
	pIdx = (*TTable)(unsafe.Pointer(pTab)).FpIndex
	for {
		if !(pIdx != 0) {
			break
		}
		if pOnlyIdx != 0 && pOnlyIdx != pIdx {
			goto _13
		}
		if (*TIndex)(unsafe.Pointer(pIdx)).FpPartIdxWhere == 0 {
			needTableCnt = uint8(0)
		}
		if !((*TTable)(unsafe.Pointer(pTab)).FtabFlags&uint32(128) == uint32(0)) && int32(uint32(*(*uint16)(unsafe.Pointer(pIdx + 100))&0x3>>0)) == 2 {
			nCol = int32((*TIndex)(unsafe.Pointer(pIdx)).FnKeyCol)
			zIdxName = (*TTable)(unsafe.Pointer(pTab)).FzName
			nColTest = nCol - 1
		} else {
			nCol = int32((*TIndex)(unsafe.Pointer(pIdx)).FnColumn)
			zIdxName = (*TIndex)(unsafe.Pointer(pIdx)).FzName
			if int32(uint32(*(*uint16)(unsafe.Pointer(pIdx + 100))&0x8>>3)) != 0 {
				v1 = int32((*TIndex)(unsafe.Pointer(pIdx)).FnKeyCol) - 1
			} else {
				v1 = nCol - 1
			}
			nColTest = v1
		}
		_sqlite3VdbeLoadString(tls, v, regIdxname, zIdxName)
		_sqlite3TouchRegister(tls, pParse, regPrev+nColTest)
		_sqlite3VdbeAddOp3(tls, v, int32(OP_OpenRead), iIdxCur, int32((*TIndex)(unsafe.Pointer(pIdx)).Ftnum), iDb)
		_sqlite3VdbeSetP4KeyInfo(tls, pParse, pIdx)
		_sqlite3VdbeAddOp2(tls, v, int32(OP_Integer), (*Tsqlite3)(unsafe.Pointer(db)).FnAnalysisLimit, regTemp2)
		_sqlite3VdbeAddOp2(tls, v, int32(OP_Integer), nCol, regStat+1)
		_sqlite3VdbeAddOp2(tls, v, int32(OP_Integer), int32((*TIndex)(unsafe.Pointer(pIdx)).FnKeyCol), regRowid)
		_sqlite3VdbeAddOp3(tls, v, int32(OP_Count), iIdxCur, regTemp, libc.BoolInt32((*Tsqlite3)(unsafe.Pointer(db)).FdbOptFlags&uint32(2048) != 0))
		_sqlite3VdbeAddFunctionCall(tls, pParse, 0, regStat+1, regStat, int32(4), uintptr(unsafe.Pointer(&_statInitFuncdef)), 0)
		addrGotoEnd = _sqlite3VdbeAddOp1(tls, v, int32(OP_Rewind), iIdxCur)
		_sqlite3VdbeAddOp2(tls, v, int32(OP_Integer), 0, regChng)
		addrNextRow = _sqlite3VdbeCurrentAddr(tls, v)
		if nColTest > 0 {
			endDistinctTest = _sqlite3VdbeMakeLabel(tls, unsafe.Pointer(pParse))
			aGotoChng = _sqlite3DbMallocRawNN(tls, db, uint64(uint64(4)*uint64(nColTest)))
			if aGotoChng == 0 {
				goto _13
			}
			_sqlite3VdbeAddOp0(tls, v, int32(OP_Goto))
			addrNextRow = _sqlite3VdbeCurrentAddr(tls, v)
			if nColTest == 1 && int32((*TIndex)(unsafe.Pointer(pIdx)).FnKeyCol) == 1 && int32((*TIndex)(unsafe.Pointer(pIdx)).FonError) != OE_None {
				_sqlite3VdbeAddOp2(tls, v, int32(OP_NotNull), regPrev, endDistinctTest)
			}
			i = 0
			for {
				if !(i < nColTest) {
					break
				}
				pColl = _sqlite3LocateCollSeq(tls, pParse, *(*uintptr)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FazColl + uintptr(i)*8)))
				_sqlite3VdbeAddOp2(tls, v, int32(OP_Integer), i, regChng)
				_sqlite3VdbeAddOp3(tls, v, int32(OP_Column), iIdxCur, i, regTemp)
				*(*int32)(unsafe.Pointer(aGotoChng + uintptr(i)*4)) = _sqlite3VdbeAddOp4(tls, v, int32(OP_Ne), regTemp, 0, regPrev+i, pColl, -int32(2))
				_sqlite3VdbeChangeP5(tls, v, uint16(SQLITE_NULLEQ))
				goto _15
			_15:
				;
				i = i + 1
			}
			_sqlite3VdbeAddOp2(tls, v, int32(OP_Integer), nColTest, regChng)
			_sqlite3VdbeGoto(tls, v, endDistinctTest)
			_sqlite3VdbeJumpHere(tls, v, addrNextRow-1)
			i = 0
			for {
				if !(i < nColTest) {
					break
				}
				_sqlite3VdbeJumpHere(tls, v, *(*int32)(unsafe.Pointer(aGotoChng + uintptr(i)*4)))
				_sqlite3VdbeAddOp3(tls, v, int32(OP_Column), iIdxCur, i, regPrev+i)
				goto _16
			_16:
				;
				i = i + 1
			}
			_sqlite3VdbeResolveLabel(tls, v, endDistinctTest)
			_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), aGotoChng)
		}
		if (*Tsqlite3)(unsafe.Pointer(db)).FdbOptFlags&uint32(2048) == 0 {
			if (*TTable)(unsafe.Pointer(pTab)).FtabFlags&128 == 0 {
				_sqlite3VdbeAddOp2(tls, v, int32(OP_IdxRowid), iIdxCur, regRowid)
			} else {
				pPk = _sqlite3PrimaryKeyIndex(tls, (*TIndex)(unsafe.Pointer(pIdx)).FpTable)
				regKey = _sqlite3GetTempRange(tls, pParse, int32((*TIndex)(unsafe.Pointer(pPk)).FnKeyCol))
				j = 0
				for {
					if !(j < int32((*TIndex)(unsafe.Pointer(pPk)).FnKeyCol)) {
						break
					}
					k = _sqlite3TableColumnToIndex(tls, pIdx, int32(*(*Ti16)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pPk)).FaiColumn + uintptr(j)*2))))
					_sqlite3VdbeAddOp3(tls, v, int32(OP_Column), iIdxCur, k, regKey+j)
					goto _17
				_17:
					;
					j = j + 1
				}
				_sqlite3VdbeAddOp3(tls, v, int32(OP_MakeRecord), regKey, int32((*TIndex)(unsafe.Pointer(pPk)).FnKeyCol), regRowid)
				_sqlite3ReleaseTempRange(tls, pParse, regKey, int32((*TIndex)(unsafe.Pointer(pPk)).FnKeyCol))
			}
		}
		_sqlite3VdbeAddFunctionCall(tls, pParse, int32(1), regStat, regTemp, int32(3), uintptr(unsafe.Pointer(&_statPushFuncdef)), 0)
		if (*Tsqlite3)(unsafe.Pointer(db)).FnAnalysisLimit != 0 {
			j1 = _sqlite3VdbeAddOp1(tls, v, int32(OP_IsNull), regTemp)
			j2 = _sqlite3VdbeAddOp1(tls, v, int32(OP_If), regTemp)
			j3 = _sqlite3VdbeAddOp4Int(tls, v, int32(OP_SeekGT), iIdxCur, 0, regPrev, int32(1))
			_sqlite3VdbeJumpHere(tls, v, j1)
			_sqlite3VdbeAddOp2(tls, v, int32(OP_Next), iIdxCur, addrNextRow)
			_sqlite3VdbeJumpHere(tls, v, j2)
			_sqlite3VdbeJumpHere(tls, v, j3)
		} else {
			_sqlite3VdbeAddOp2(tls, v, int32(OP_Next), iIdxCur, addrNextRow)
		}
		if (*TIndex)(unsafe.Pointer(pIdx)).FpPartIdxWhere != 0 {
			_sqlite3VdbeJumpHere(tls, v, addrGotoEnd)
			addrGotoEnd = 0
		}
		_callStatGet(tls, pParse, regStat, STAT_GET_STAT1, regStat1)
		_sqlite3VdbeAddOp4(tls, v, int32(OP_MakeRecord), regTabname, int32(3), regTemp, __ccgo_ts+13475, 0)
		_sqlite3VdbeAddOp2(tls, v, int32(OP_NewRowid), iStatCur, regNewRowid)
		_sqlite3VdbeAddOp3(tls, v, int32(OP_Insert), iStatCur, regTemp, regNewRowid)
		_sqlite3VdbeChangeP4(tls, v, -int32(1), pStat1, -int32(5))
		_sqlite3VdbeChangeP5(tls, v, uint16(OPFLAG_APPEND))
		if (*Tsqlite3)(unsafe.Pointer(db)).FdbOptFlags&uint32(2048) == 0 && (*Tsqlite3)(unsafe.Pointer(db)).FnAnalysisLimit == 0 {
			regEq = regStat1
			regLt = regStat1 + 1
			regDLt = regStat1 + 2
			regSample = regStat1 + 3
			regCol = regStat1 + 4
			regSampleRowid = regCol + nCol
			if (*TTable)(unsafe.Pointer(pTab)).FtabFlags&128 == 0 {
				v1 = int32(OP_NotExists)
			} else {
				v1 = int32(OP_NotFound)
			}
			seekOp = uint8(v1)
			if addrGotoEnd == 0 {
				_sqlite3VdbeAddOp2(tls, v, int32(OP_Cast), regStat1, int32(SQLITE_AFF_INTEGER))
				addrGotoEnd = _sqlite3VdbeAddOp1(tls, v, int32(OP_IfNot), regStat1)
			}
			if doOnce != 0 {
				mxCol = nCol
				pX = (*TTable)(unsafe.Pointer(pTab)).FpIndex
				for {
					if !(pX != 0) {
						break
					}
					if !((*TTable)(unsafe.Pointer(pTab)).FtabFlags&uint32(128) == uint32(0)) && int32(uint32(*(*uint16)(unsafe.Pointer(pX + 100))&0x3>>0)) == 2 {
						nColX = int32((*TIndex)(unsafe.Pointer(pX)).FnKeyCol)
					} else {
						nColX = int32((*TIndex)(unsafe.Pointer(pX)).FnColumn)
					}
					if nColX > mxCol {
						mxCol = nColX
					}
					goto _19
				_19:
					;
					pX = (*TIndex)(unsafe.Pointer(pX)).FpNext
				}
				_sqlite3TouchRegister(tls, pParse, regCol+mxCol)
				doOnce = 0
				_sqlite3ClearTempRegCache(tls, pParse)
			}
			addrNext = _sqlite3VdbeCurrentAddr(tls, v)
			_callStatGet(tls, pParse, regStat, int32(STAT_GET_ROWID), regSampleRowid)
			addrIsNull = _sqlite3VdbeAddOp1(tls, v, int32(OP_IsNull), regSampleRowid)
			_callStatGet(tls, pParse, regStat, int32(STAT_GET_NEQ), regEq)
			_callStatGet(tls, pParse, regStat, int32(STAT_GET_NLT), regLt)
			_callStatGet(tls, pParse, regStat, int32(STAT_GET_NDLT), regDLt)
			_sqlite3VdbeAddOp4Int(tls, v, int32(seekOp), iTabCur, addrNext, regSampleRowid, 0)
			i = 0
			for {
				if !(i < nCol) {
					break
				}
				_sqlite3ExprCodeLoadIndexColumn(tls, pParse, pIdx, iTabCur, i, regCol+i)
				goto _20
			_20:
				;
				i = i + 1
			}
			_sqlite3VdbeAddOp3(tls, v, int32(OP_MakeRecord), regCol, nCol, regSample)
			_sqlite3VdbeAddOp3(tls, v, int32(OP_MakeRecord), regTabname, int32(6), regTemp)
			_sqlite3VdbeAddOp2(tls, v, int32(OP_NewRowid), iStatCur+1, regNewRowid)
			_sqlite3VdbeAddOp3(tls, v, int32(OP_Insert), iStatCur+1, regTemp, regNewRowid)
			_sqlite3VdbeAddOp2(tls, v, int32(OP_Goto), int32(1), addrNext)
			_sqlite3VdbeJumpHere(tls, v, addrIsNull)
		}
		if addrGotoEnd != 0 {
			_sqlite3VdbeJumpHere(tls, v, addrGotoEnd)
		}
		goto _13
	_13:
		;
		pIdx = (*TIndex)(unsafe.Pointer(pIdx)).FpNext
	}
	if pOnlyIdx == 0 && needTableCnt != 0 {
		_sqlite3VdbeAddOp2(tls, v, int32(OP_Count), iTabCur, regStat1)
		jZeroRows = _sqlite3VdbeAddOp1(tls, v, int32(OP_IfNot), regStat1)
		_sqlite3VdbeAddOp2(tls, v, int32(OP_Null), 0, regIdxname)
		_sqlite3VdbeAddOp4(tls, v, int32(OP_MakeRecord), regTabname, int32(3), regTemp, __ccgo_ts+13475, 0)
		_sqlite3VdbeAddOp2(tls, v, int32(OP_NewRowid), iStatCur, regNewRowid)
		_sqlite3VdbeAddOp3(tls, v, int32(OP_Insert), iStatCur, regTemp, regNewRowid)
		_sqlite3VdbeChangeP5(tls, v, uint16(OPFLAG_APPEND))
		_sqlite3VdbeChangeP4(tls, v, -int32(1), pStat1, -int32(5))
		_sqlite3VdbeJumpHere(tls, v, jZeroRows)
	}
}

var _attach_func = TFuncDef{FnArg: int16(3), FfuncFlags: uint32(SQLITE_UTF8), FzName: __ccgo_ts + 13960}

var _autolockIoFinder = uintptr(0)

var _az = [3]uintptr{0: __ccgo_ts + 16536, 1: __ccgo_ts + 16558, 2: __ccgo_ts + 16542}

var _azAlterType = [4]uintptr{0: __ccgo_ts + 20459, 1: __ccgo_ts + 20466, 2: __ccgo_ts + 20478, 3: __ccgo_ts + 20489}

var _azEnc = [4]uintptr{1: __ccgo_ts + 19634, 2: __ccgo_ts + 19639, 3: __ccgo_ts + 19647}

var _azEndings = [1]uintptr{0: __ccgo_ts + 18017}

var _azErr = [5]uintptr{0: __ccgo_ts + 25157, 1: __ccgo_ts + 25210, 2: __ccgo_ts + 24712, 3: __ccgo_ts + 25261, 4: __ccgo_ts + 25313}

var _azExplainColNames8 = [12]uintptr{0: __ccgo_ts + 6019, 1: __ccgo_ts + 6024, 2: __ccgo_ts + 6031, 3: __ccgo_ts + 6034, 4: __ccgo_ts + 6037, 5: __ccgo_ts + 6040, 6: __ccgo_ts + 6043, 7: __ccgo_ts + 6046, 8: __ccgo_ts + 6054, 9: __ccgo_ts + 6057, 10: __ccgo_ts + 6064, 11: __ccgo_ts + 6072}

var _azFormat = [2]uintptr{0: __ccgo_ts + 29536, 1: __ccgo_ts + 29547}

var _azInsType = [3]uintptr{0: __ccgo_ts + 27316, 1: __ccgo_ts + 27323, 2: __ccgo_ts + 27327}

var _azModeName = [6]uintptr{0: __ccgo_ts + 19602, 1: __ccgo_ts + 19609, 2: __ccgo_ts + 19617, 3: __ccgo_ts + 19621, 4: __ccgo_ts + 19485, 5: __ccgo_ts + 19630}

var _azModule = [4]uintptr{0: __ccgo_ts + 27914, 1: __ccgo_ts + 27924, 2: __ccgo_ts + 27934, 3: __ccgo_ts + 27945}

var _azName1 = [3]uintptr{0: __ccgo_ts + 28347, 1: __ccgo_ts + 6057, 2: __ccgo_ts + 18399}

var _azName2 = [5]uintptr{0: __ccgo_ts + 41256, 1: __ccgo_ts + 38247, 2: __ccgo_ts + 27956, 3: __ccgo_ts + 38942, 4: __ccgo_ts + 13479}

var _azOne = [1]uintptr{0: __ccgo_ts + 11987}

var _azSql = [8]uintptr{0: __ccgo_ts + 28352, 1: __ccgo_ts + 28405, 2: __ccgo_ts + 28450, 3: __ccgo_ts + 28502, 4: __ccgo_ts + 28556, 5: __ccgo_ts + 28601, 6: __ccgo_ts + 28659, 7: __ccgo_ts + 28714}

var _azType = [4]uintptr{0: __ccgo_ts + 6228, 1: __ccgo_ts + 6237, 2: __ccgo_ts + 6244, 3: __ccgo_ts + 6250}

var _azType1 = [6]uintptr{0: __ccgo_ts + 1730, 1: __ccgo_ts + 14807, 2: __ccgo_ts + 14813, 3: __ccgo_ts + 14818, 4: __ccgo_ts + 14823, 5: __ccgo_ts + 14813}

var _azType2 = [5]uintptr{0: __ccgo_ts + 6886, 1: __ccgo_ts + 6881, 2: __ccgo_ts + 8881, 3: __ccgo_ts + 8876, 4: __ccgo_ts + 1716}

func _countOfViewOptimization(tls *libc.TLS, pParse uintptr, p uintptr) (r int32) {
	var db, pCount, pExpr, pFrom, pPrior, pSub, pTerm, v1 uintptr
	if (*TSelect)(unsafe.Pointer(p)).FselFlags&8 == 0 {
		return 0
	}
	if (*TExprList)(unsafe.Pointer((*TSelect)(unsafe.Pointer(p)).FpEList)).FnExpr != 1 {
		return 0
	}
	if (*TSelect)(unsafe.Pointer(p)).FpWhere != 0 {
		return 0
	}
	if (*TSelect)(unsafe.Pointer(p)).FpHaving != 0 {
		return 0
	}
	if (*TSelect)(unsafe.Pointer(p)).FpGroupBy != 0 {
		return 0
	}
	if (*TSelect)(unsafe.Pointer(p)).FpOrderBy != 0 {
		return 0
	}
	pExpr = (*(*TExprList_item)(unsafe.Pointer((*TSelect)(unsafe.Pointer(p)).FpEList + 8))).FpExpr
	if int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) != 169 {
		return 0
	}
	if Xsqlite3_stricmp(tls, *(*uintptr)(unsafe.Pointer(pExpr + 8)), __ccgo_ts+17549) != 0 {
		return 0
	}
	if *(*uintptr)(unsafe.Pointer(pExpr + 32)) != 0 {
		return 0
	}
	if (*TSrcList)(unsafe.Pointer((*TSelect)(unsafe.Pointer(p)).FpSrc)).FnSrc != 1 {
		return 0
	}
	if (*TExpr)(unsafe.Pointer(pExpr)).Fflags&uint32(16777216) != 0 {
		return 0
	}
	pFrom = (*TSelect)(unsafe.Pointer(p)).FpSrc + 8
	if int32(*(*uint32)(unsafe.Pointer(pFrom + 24 + 4))&0x4>>2) == 0 {
		return 0
	}
	if (*TSelect)(unsafe.Pointer(p)).FselFlags&536870912 != 0 {
		return 0
	}
	pSub = (*TSubquery)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pFrom + 72)))).FpSelect
	if (*TSelect)(unsafe.Pointer(pSub)).FpPrior == 0 {
		return 0
	}
	if (*TSelect)(unsafe.Pointer(pSub)).FselFlags&67108864 != 0 {
		return 0
	}
	for cond := true; cond; cond = pSub != 0 {
		if int32((*TSelect)(unsafe.Pointer(pSub)).Fop) != 136 && (*TSelect)(unsafe.Pointer(pSub)).FpPrior != 0 {
			return 0
		}
		if (*TSelect)(unsafe.Pointer(pSub)).FpWhere != 0 {
			return 0
		}
		if (*TSelect)(unsafe.Pointer(pSub)).FpLimit != 0 {
			return 0
		}
		if (*TSelect)(unsafe.Pointer(pSub)).FselFlags&uint32(9) != 0 {
			return 0
		}
		pSub = (*TSelect)(unsafe.Pointer(pSub)).FpPrior
	}
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	pCount = pExpr
	pExpr = uintptr(0)
	pSub = _sqlite3SubqueryDetach(tls, db, pFrom)
	_sqlite3SrcListDelete(tls, unsafe.Pointer(db), (*TSelect)(unsafe.Pointer(p)).FpSrc)
	(*TSelect)(unsafe.Pointer(p)).FpSrc = _sqlite3DbMallocZero(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, uint64(88))
	for pSub != 0 {
		pPrior = (*TSelect)(unsafe.Pointer(pSub)).FpPrior
		(*TSelect)(unsafe.Pointer(pSub)).FpPrior = uintptr(0)
		(*TSelect)(unsafe.Pointer(pSub)).FpNext = uintptr(0)
		*(*Tu32)(unsafe.Pointer(pSub + 4)) |= uint32(SF_Aggregate)
		*(*Tu32)(unsafe.Pointer(pSub + 4)) &= uint32(4294967039)
		(*TSelect)(unsafe.Pointer(pSub)).FnSelectRow = 0
		_sqlite3ParserAddCleanup(tls, pParse, __ccgo_fp(callback_sqlite3ExprListDeleteGeneric()), (*TSelect)(unsafe.Pointer(pSub)).FpEList)
		if pPrior != 0 {
			v1 = _sqlite3ExprDup(tls, db, pCount, 0)
		} else {
			v1 = pCount
		}
		pTerm = v1
		(*TSelect)(unsafe.Pointer(pSub)).FpEList = _sqlite3ExprListAppend(tls, pParse, uintptr(0), pTerm)
		pTerm = _sqlite3PExpr(tls, pParse, int32(TK_SELECT), uintptr(0), uintptr(0))
		_sqlite3PExprAddSelect(tls, pParse, pTerm, pSub)
		if pExpr == 0 {
			pExpr = pTerm
		} else {
			pExpr = _sqlite3PExpr(tls, pParse, int32(TK_PLUS), pTerm, pExpr)
		}
		if (*TParse)(unsafe.Pointer(pParse)).FnErr != 0 {
			_sqlite3ExprDelete(tls, unsafe.Pointer(db), pExpr)
			pExpr = uintptr(0)
		}
		pSub = pPrior
	}
	(*(*TExprList_item)(unsafe.Pointer((*TSelect)(unsafe.Pointer(p)).FpEList + 8))).FpExpr = pExpr
	*(*Tu32)(unsafe.Pointer(p + 4)) &= uint32(4294967287)
	return int32(1)
}

func _createAggContext(tls *libc.TLS, p uintptr, nByte int32) (r uintptr) {
	var pMem uintptr
	pMem = (*Tsqlite3_context)(unsafe.Pointer(p)).FpMem
	if nByte <= 0 {
		_sqlite3VdbeMemSetNull(tls, pMem)
		(*TMem)(unsafe.Pointer(pMem)).Fz = uintptr(0)
	} else {
		_sqlite3VdbeMemClearAndResize(tls, pMem, nByte)
		(*TMem)(unsafe.Pointer(pMem)).Fflags = uint16(MEM_Agg)
		*(*uintptr)(unsafe.Pointer(pMem)) = (*Tsqlite3_context)(unsafe.Pointer(p)).FpFunc
		if (*TMem)(unsafe.Pointer(pMem)).Fz != 0 {
			libc.X__builtin___memset_chk(tls, (*TMem)(unsafe.Pointer(pMem)).Fz, 0, uint64(nByte), ^t__predefined_size_t(0))
		}
	}
	return (*TMem)(unsafe.Pointer(pMem)).Fz
}

func _dbReallocFinish(tls *libc.TLS, db uintptr, p uintptr, n Tu64) (r uintptr) {
	var pNew uintptr
	pNew = uintptr(0)
	if int32((*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed) == 0 {
		if _isLookaside(tls, db, p) != 0 {
			pNew = _sqlite3DbMallocRawNN(tls, db, n)
			if pNew != 0 {
				libc.X__builtin___memcpy_chk(tls, pNew, p, uint64(_lookasideMallocSize(tls, db, p)), ^t__predefined_size_t(0))
				_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), p)
			}
		} else {
			pNew = _sqlite3Realloc(tls, p, n)
			if !(pNew != 0) {
				_sqlite3OomFault(tls, db)
			}
		}
	}
	return pNew
}

var _detach_func = TFuncDef{FnArg: int16(1), FfuncFlags: uint32(SQLITE_UTF8), FzName: __ccgo_ts + 13946}

var _encnames = [4]uintptr{0: __ccgo_ts + 5665, 1: __ccgo_ts + 5667, 2: __ccgo_ts + 5669, 3: __ccgo_ts + 5674}

var _encnames1 = [9]struct {
	FzName uintptr
	Fenc   Tu8
}{0: {FzName: __ccgo_ts + 20274, Fenc: uint8(SQLITE_UTF8)}, 1: {FzName: __ccgo_ts + 20279, Fenc: uint8(SQLITE_UTF8)}, 2: {FzName: __ccgo_ts + 20285, Fenc: uint8(SQLITE_UTF16LE)}, 3: {FzName: __ccgo_ts + 20294, Fenc: uint8(SQLITE_UTF16BE)}, 4: {FzName: __ccgo_ts + 20303, Fenc: uint8(SQLITE_UTF16LE)}, 5: {FzName: __ccgo_ts + 20311, Fenc: uint8(SQLITE_UTF16BE)}, 6: {FzName: __ccgo_ts + 20319}, 7: {FzName: __ccgo_ts + 20326}, 8: {}}

func _enlargeAndAppend(tls *libc.TLS, p uintptr, z uintptr, N int32) {
	N = _sqlite3StrAccumEnlarge(tls, p, int64(N))
	if N > 0 {
		libc.X__builtin___memcpy_chk(tls, (*TStrAccum)(unsafe.Pointer(p)).FzText+uintptr((*TStrAccum)(unsafe.Pointer(p)).FnChar), z, uint64(N), ^t__predefined_size_t(0))
		*(*Tu32)(unsafe.Pointer(p + 24)) += uint32(N)
	}
}

func _existsToJoin(tls *libc.TLS, pParse uintptr, p uintptr, pWhere uintptr) {
	var aCsrMap, db, pRight, pSub, pSubWhere uintptr
	if (*TParse)(unsafe.Pointer(pParse)).FnErr == 0 && pWhere != 0 && !((*TExpr)(unsafe.Pointer(pWhere)).Fflags&uint32(3) != uint32(0)) && (*TSelect)(unsafe.Pointer(p)).FpSrc != 0 && (*TSrcList)(unsafe.Pointer((*TSelect)(unsafe.Pointer(p)).FpSrc)).FnSrc < int32(64) && ((*TSelect)(unsafe.Pointer(p)).FpLimit == 0 || (*TExpr)(unsafe.Pointer((*TSelect)(unsafe.Pointer(p)).FpLimit)).FpRight == 0) {
		if int32((*TExpr)(unsafe.Pointer(pWhere)).Fop) == 44 {
			pRight = (*TExpr)(unsafe.Pointer(pWhere)).FpRight
			_existsToJoin(tls, pParse, p, (*TExpr)(unsafe.Pointer(pWhere)).FpLeft)
			_existsToJoin(tls, pParse, p, pRight)
		} else {
			if int32((*TExpr)(unsafe.Pointer(pWhere)).Fop) == 20 {
				pSub = *(*uintptr)(unsafe.Pointer(pWhere + 32))
				pSubWhere = (*TSelect)(unsafe.Pointer(pSub)).FpWhere
				if (*TSrcList)(unsafe.Pointer((*TSelect)(unsafe.Pointer(pSub)).FpSrc)).FnSrc == 1 && (*TSelect)(unsafe.Pointer(pSub)).FselFlags&8 == 0 && !(int32(*(*uint32)(unsafe.Pointer((*TSelect)(unsafe.Pointer(pSub)).FpSrc + 8 + 24 + 4))&0x4>>2) != 0) && (*TSelect)(unsafe.Pointer(pSub)).FpLimit == 0 && (*TSelect)(unsafe.Pointer(pSub)).FpPrior == 0 {
					db = (*TParse)(unsafe.Pointer(pParse)).Fdb
					aCsrMap = _sqlite3DbMallocZero(tls, db, uint64(uint64((*TParse)(unsafe.Pointer(pParse)).FnTab+int32(2))*4))
					if aCsrMap == 0 {
						return
					}
					*(*int32)(unsafe.Pointer(aCsrMap)) = (*TParse)(unsafe.Pointer(pParse)).FnTab + 1
					_renumberCursors(tls, pParse, pSub, -int32(1), aCsrMap)
					_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), aCsrMap)
					*(*[72]byte)(unsafe.Pointer(pWhere)) = [72]byte{}
					(*TExpr)(unsafe.Pointer(pWhere)).Fop = uint8(TK_INTEGER)
					*(*int32)(unsafe.Pointer(&(*TExpr)(unsafe.Pointer(pWhere)).Fu)) = int32(1)
					*(*Tu32)(unsafe.Pointer(pWhere + 4)) |= uint32(2048)
					libc.SetBitFieldPtr32Uint32((*TSelect)(unsafe.Pointer(pSub)).FpSrc+8+24+4, uint32(1), 18, 0x40000)
					(*TSelect)(unsafe.Pointer(p)).FpSrc = _sqlite3SrcListAppendList(tls, pParse, (*TSelect)(unsafe.Pointer(p)).FpSrc, (*TSelect)(unsafe.Pointer(pSub)).FpSrc)
					if pSubWhere != 0 {
						(*TSelect)(unsafe.Pointer(p)).FpWhere = _sqlite3PExpr(tls, pParse, int32(TK_AND), (*TSelect)(unsafe.Pointer(p)).FpWhere, pSubWhere)
						(*TSelect)(unsafe.Pointer(pSub)).FpWhere = uintptr(0)
					}
					(*TSelect)(unsafe.Pointer(pSub)).FpSrc = uintptr(0)
					_sqlite3ParserAddCleanup(tls, pParse, __ccgo_fp(callback_sqlite3SelectDeleteGeneric()), pSub)
					_recomputeColumnsUsed(tls, p, (*TSelect)(unsafe.Pointer(p)).FpSrc+8+uintptr((*TSrcList)(unsafe.Pointer((*TSelect)(unsafe.Pointer(p)).FpSrc)).FnSrc-1)*80)
				}
			}
		}
	}
}

var _flockIoFinder = uintptr(0)

var _flockIoMethods = Tsqlite3_io_methods{FiVersion: int32(1)}

var _jsonbType = [17]uintptr{0: __ccgo_ts + 1716, 1: __ccgo_ts + 8572, 2: __ccgo_ts + 8577, 3: __ccgo_ts + 6886, 4: __ccgo_ts + 6886, 5: __ccgo_ts + 6881, 6: __ccgo_ts + 6881, 7: __ccgo_ts + 8881, 8: __ccgo_ts + 8881, 9: __ccgo_ts + 8881, 10: __ccgo_ts + 8881, 11: __ccgo_ts + 26932, 12: __ccgo_ts + 26938, 13: __ccgo_ts + 1730, 14: __ccgo_ts + 1730, 15: __ccgo_ts + 1730, 16: __ccgo_ts + 1730}

var _memdb_vfs = Tsqlite3_vfs{FiVersion: int32(2), FmxPathname: int32(1024), FzName: __ccgo_ts + 4474}

var _nfsIoFinder = uintptr(0)

var _nfsIoMethods = Tsqlite3_io_methods{FiVersion: int32(1)}

func _posixUnlock(tls *libc.TLS, id uintptr, eFileLock int32, handleNFSUnlock int32) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var divSize, v1 Toff_t
	var pFile, pInode uintptr
	var rc, tErrno int32
	var _ Tflock
	pFile = id
	rc = SQLITE_OK
	if int32((*TunixFile)(unsafe.Pointer(pFile)).FeFileLock) <= eFileLock {
		return SQLITE_OK
	}
	pInode = (*TunixFile)(unsafe.Pointer(pFile)).FpInode
	Xsqlite3_mutex_enter(tls, (*TunixInodeInfo)(unsafe.Pointer(pInode)).FpLockMutex)
	if int32((*TunixFile)(unsafe.Pointer(pFile)).FeFileLock) > 1 {
		if eFileLock == 1 {
			if handleNFSUnlock != 0 {
				divSize = int64(509)
				(*(*Tflock)(unsafe.Pointer(bp))).Fl_type = int16(F_UNLCK)
				(*(*Tflock)(unsafe.Pointer(bp))).Fl_whence = SEEK_SET
				(*(*Tflock)(unsafe.Pointer(bp))).Fl_start = int64(_sqlite3PendingByte + int32(2))
				(*(*Tflock)(unsafe.Pointer(bp))).Fl_len = divSize
				if _unixFileLock(tls, pFile, bp) == -int32(1) {
					tErrno = *(*int32)(unsafe.Pointer(libc.X__error(tls)))
					rc = int32(2058)
					_storeLastErrno(tls, pFile, tErrno)
					goto end_unlock
				}
				(*(*Tflock)(unsafe.Pointer(bp))).Fl_type = int16(F_RDLCK)
				(*(*Tflock)(unsafe.Pointer(bp))).Fl_whence = SEEK_SET
				(*(*Tflock)(unsafe.Pointer(bp))).Fl_start = int64(_sqlite3PendingByte + int32(2))
				(*(*Tflock)(unsafe.Pointer(bp))).Fl_len = divSize
				if _unixFileLock(tls, pFile, bp) == -int32(1) {
					tErrno = *(*int32)(unsafe.Pointer(libc.X__error(tls)))
					rc = _sqliteErrorFromPosixError(tls, tErrno, int32(2314))
					if rc != SQLITE_OK && rc != 5 {
						_storeLastErrno(tls, pFile, tErrno)
					}
					goto end_unlock
				}
				(*(*Tflock)(unsafe.Pointer(bp))).Fl_type = int16(F_UNLCK)
				(*(*Tflock)(unsafe.Pointer(bp))).Fl_whence = SEEK_SET
				(*(*Tflock)(unsafe.Pointer(bp))).Fl_start = int64(_sqlite3PendingByte+int32(2)) + divSize
				(*(*Tflock)(unsafe.Pointer(bp))).Fl_len = int64(SHARED_SIZE) - divSize
				if _unixFileLock(tls, pFile, bp) == -int32(1) {
					tErrno = *(*int32)(unsafe.Pointer(libc.X__error(tls)))
					rc = int32(2058)
					_storeLastErrno(tls, pFile, tErrno)
					goto end_unlock
				}
			} else {
				(*(*Tflock)(unsafe.Pointer(bp))).Fl_type = int16(F_RDLCK)
				(*(*Tflock)(unsafe.Pointer(bp))).Fl_whence = SEEK_SET
				(*(*Tflock)(unsafe.Pointer(bp))).Fl_start = int64(_sqlite3PendingByte + int32(2))
				(*(*Tflock)(unsafe.Pointer(bp))).Fl_len = int64(SHARED_SIZE)
				if _unixFileLock(tls, pFile, bp) != 0 {
					rc = int32(2314)
					_storeLastErrno(tls, pFile, *(*int32)(unsafe.Pointer(libc.X__error(tls))))
					goto end_unlock
				}
			}
		}
		(*(*Tflock)(unsafe.Pointer(bp))).Fl_type = int16(F_UNLCK)
		(*(*Tflock)(unsafe.Pointer(bp))).Fl_whence = SEEK_SET
		(*(*Tflock)(unsafe.Pointer(bp))).Fl_start = int64(_sqlite3PendingByte)
		(*(*Tflock)(unsafe.Pointer(bp))).Fl_len = int64(2)
		if _unixFileLock(tls, pFile, bp) == 0 {
			(*TunixInodeInfo)(unsafe.Pointer(pInode)).FeFileLock = uint8(SHARED_LOCK)
		} else {
			rc = int32(2058)
			_storeLastErrno(tls, pFile, *(*int32)(unsafe.Pointer(libc.X__error(tls))))
			goto end_unlock
		}
	}
	if eFileLock == NO_LOCK {
		(*TunixInodeInfo)(unsafe.Pointer(pInode)).FnShared = (*TunixInodeInfo)(unsafe.Pointer(pInode)).FnShared - 1
		if (*TunixInodeInfo)(unsafe.Pointer(pInode)).FnShared == 0 {
			(*(*Tflock)(unsafe.Pointer(bp))).Fl_type = int16(F_UNLCK)
			(*(*Tflock)(unsafe.Pointer(bp))).Fl_whence = SEEK_SET
			v1 = int64(0)
			(*(*Tflock)(unsafe.Pointer(bp))).Fl_len = v1
			(*(*Tflock)(unsafe.Pointer(bp))).Fl_start = v1
			if _unixFileLock(tls, pFile, bp) == 0 {
				(*TunixInodeInfo)(unsafe.Pointer(pInode)).FeFileLock = uint8(NO_LOCK)
			} else {
				rc = int32(2058)
				_storeLastErrno(tls, pFile, *(*int32)(unsafe.Pointer(libc.X__error(tls))))
				(*TunixInodeInfo)(unsafe.Pointer(pInode)).FeFileLock = uint8(NO_LOCK)
				(*TunixFile)(unsafe.Pointer(pFile)).FeFileLock = uint8(NO_LOCK)
			}
		}
		(*TunixInodeInfo)(unsafe.Pointer(pInode)).FnLock = (*TunixInodeInfo)(unsafe.Pointer(pInode)).FnLock - 1
		if (*TunixInodeInfo)(unsafe.Pointer(pInode)).FnLock == 0 {
			(*TunixInodeInfo)(unsafe.Pointer(pInode)).FhLock = 0
			(*TunixInodeInfo)(unsafe.Pointer(pInode)).FbLockIsReadOnly = uint8(0)
			_closePendingFds(tls, pFile)
		}
	}
	goto end_unlock
end_unlock:
	;
	Xsqlite3_mutex_leave(tls, (*TunixInodeInfo)(unsafe.Pointer(pInode)).FpLockMutex)
	if rc == SQLITE_OK {
		(*TunixFile)(unsafe.Pointer(pFile)).FeFileLock = uint8(eFileLock)
	}
	return rc
}

var _pragCName = [57]uintptr{0: __ccgo_ts + 6054, 1: __ccgo_ts + 18216, 2: __ccgo_ts + 9771, 3: __ccgo_ts + 18220, 4: __ccgo_ts + 18225, 5: __ccgo_ts + 18228, 6: __ccgo_ts + 18238, 7: __ccgo_ts + 18248, 8: __ccgo_ts + 18254, 9: __ccgo_ts + 18258, 10: __ccgo_ts + 18263, 11: __ccgo_ts + 18268, 12: __ccgo_ts + 18276, 13: __ccgo_ts + 18287, 14: __ccgo_ts + 18290, 15: __ccgo_ts + 18258, 16: __ccgo_ts + 18297, 17: __ccgo_ts + 18263, 18: __ccgo_ts + 18305, 19: __ccgo_ts + 18309, 20: __ccgo_ts + 18314, 21: __ccgo_ts + 18320, 22: __ccgo_ts + 18258, 23: __ccgo_ts + 18263, 24: __ccgo_ts + 18327, 25: __ccgo_ts + 18332, 26: __ccgo_ts + 18335, 27: __ccgo_ts + 18342, 28: __ccgo_ts + 18254, 29: __ccgo_ts + 18258, 30: __ccgo_ts + 18348, 31: __ccgo_ts + 18353, 32: __ccgo_ts + 18358, 33: __ccgo_ts + 18216, 34: __ccgo_ts + 18258, 35: __ccgo_ts + 18362, 36: __ccgo_ts + 18369, 37: __ccgo_ts + 18376, 38: __ccgo_ts + 13483, 39: __ccgo_ts + 13479, 40: __ccgo_ts + 18384, 41: __ccgo_ts + 18389, 42: __ccgo_ts + 18394, 43: __ccgo_ts + 9771, 44: __ccgo_ts + 18399, 45: __ccgo_ts + 6057, 46: __ccgo_ts + 18405, 47: __ccgo_ts + 18410, 48: __ccgo_ts + 17598, 49: __ccgo_ts + 18415, 50: __ccgo_ts + 18216, 51: __ccgo_ts + 18258, 52: __ccgo_ts + 18428, 53: __ccgo_ts + 18433, 54: __ccgo_ts + 18442, 55: __ccgo_ts + 18449, 56: __ccgo_ts + 18460}

func _proxyBreakConchLock(tls *libc.TLS, pFile uintptr, myHostID uintptr) (r int32) {
	bp := tls.Alloc(2160)
	defer tls.Free(2160)
	var cPath, conchFile, pCtx uintptr
	var fd, rc int32
	var pathLen, readLen Tsize_t
	var _ [1041]int8
	var _ [64]int8
	var _ [1024]int8
	pCtx = (*TunixFile)(unsafe.Pointer(pFile)).FlockingContext
	conchFile = (*TproxyLockingContext)(unsafe.Pointer(pCtx)).FconchFile
	cPath = (*TproxyLockingContext)(unsafe.Pointer(pCtx)).FconchFilePath
	readLen = uint64(0)
	pathLen = uint64(0)
	*(*[64]int8)(unsafe.Pointer(bp + 2065)) = [64]int8{}
	fd = -int32(1)
	rc = -int32(1)
	_ = myHostID
	pathLen = libc.Xstrlcpy(tls, bp, cPath, uint64(PATH_MAX))
	if pathLen > 1024 || pathLen < 6 || libc.Xstrlcpy(tls, bp+uintptr(pathLen-5), __ccgo_ts+4200, uint64(6)) != 5 {
		Xsqlite3_snprintf(tls, int32(64), bp+2065, __ccgo_ts+4206, libc.VaList(bp+2144, int32(pathLen)))
		goto end_breaklock
	}
	readLen = uint64((*(*func(*libc.TLS, int32, uintptr, Tsize_t, Toff_t) Tssize_t)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(9)].FpCurrent})))(tls, (*TunixFile)(unsafe.Pointer(conchFile)).Fh, bp+1024, uint64(1041), 0))
	if readLen < uint64(17) {
		Xsqlite3_snprintf(tls, int32(64), bp+2065, __ccgo_ts+4226, libc.VaList(bp+2144, int32(readLen)))
		goto end_breaklock
	}
	fd = _robust_open(tls, bp, int32(2818), uint16(0))
	if fd < 0 {
		Xsqlite3_snprintf(tls, int32(64), bp+2065, __ccgo_ts+4246, libc.VaList(bp+2144, *(*int32)(unsafe.Pointer(libc.X__error(tls)))))
		goto end_breaklock
	}
	if (*(*func(*libc.TLS, int32, uintptr, Tsize_t, Toff_t) Tssize_t)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(12)].FpCurrent})))(tls, fd, bp+1024, readLen, 0) != int64(readLen) {
		Xsqlite3_snprintf(tls, int32(64), bp+2065, __ccgo_ts+4265, libc.VaList(bp+2144, *(*int32)(unsafe.Pointer(libc.X__error(tls)))))
		goto end_breaklock
	}
	if libc.Xrename(tls, bp, cPath) != 0 {
		Xsqlite3_snprintf(tls, int32(64), bp+2065, __ccgo_ts+4283, libc.VaList(bp+2144, *(*int32)(unsafe.Pointer(libc.X__error(tls)))))
		goto end_breaklock
	}
	rc = 0
	libc.Xfprintf(tls, libc.X__stderrp, __ccgo_ts+4302, libc.VaList(bp+2144, cPath))
	_robust_close(tls, pFile, (*TunixFile)(unsafe.Pointer(conchFile)).Fh, int32(48499))
	(*TunixFile)(unsafe.Pointer(conchFile)).Fh = fd
	(*TunixFile)(unsafe.Pointer(conchFile)).FopenFlags = int32(514)
	goto end_breaklock
end_breaklock:
	;
	if rc != 0 {
		if fd >= 0 {
			(*(*func(*libc.TLS, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(16)].FpCurrent})))(tls, bp)
			_robust_close(tls, pFile, fd, int32(48507))
		}
		libc.Xfprintf(tls, libc.X__stderrp, __ccgo_ts+4326, libc.VaList(bp+2144, cPath, bp+2065))
	}
	return rc
}

func _proxyConchLock(tls *libc.TLS, pFile uintptr, myHostID uintptr, lockType int32) (r int32) {
	bp := tls.Alloc(1216)
	defer tls.Free(1216)
	var conchFile, pCtx uintptr
	var len1, nTries, rc int32
	var _ Tstat
	var _ Ttimespec
	var _ [1041]int8
	pCtx = (*TunixFile)(unsafe.Pointer(pFile)).FlockingContext
	conchFile = (*TproxyLockingContext)(unsafe.Pointer(pCtx)).FconchFile
	rc = SQLITE_OK
	nTries = 0
	*(*[16]byte)(unsafe.Pointer(bp)) = [16]byte{}
	for cond := true; cond; cond = rc == 5 && nTries < 3 {
		rc = (*(*func(*libc.TLS, uintptr, int32) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_io_methods)(unsafe.Pointer((*TunixFile)(unsafe.Pointer(conchFile)).FpMethod)).FxLock})))(tls, conchFile, lockType)
		nTries = nTries + 1
		if rc == 5 {
			if (*(*func(*libc.TLS, int32, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(5)].FpCurrent})))(tls, (*TunixFile)(unsafe.Pointer(conchFile)).Fh, bp+16) != 0 {
				_storeLastErrno(tls, pFile, *(*int32)(unsafe.Pointer(libc.X__error(tls))))
				return int32(3850)
			}
			if nTries == 1 {
				*(*Ttimespec)(unsafe.Pointer(bp)) = (*(*Tstat)(unsafe.Pointer(bp + 16))).Fst_mtimespec
				_unixSleep(tls, uintptr(0), int32(500000))
				continue
			}
			if (*(*Ttimespec)(unsafe.Pointer(bp))).Ftv_sec != (*(*Tstat)(unsafe.Pointer(bp + 16))).Fst_mtimespec.Ftv_sec || (*(*Ttimespec)(unsafe.Pointer(bp))).Ftv_nsec != (*(*Tstat)(unsafe.Pointer(bp + 16))).Fst_mtimespec.Ftv_nsec {
				return int32(SQLITE_BUSY)
			}
			if nTries == 2 {
				len1 = int32((*(*func(*libc.TLS, int32, uintptr, Tsize_t, Toff_t) Tssize_t)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(9)].FpCurrent})))(tls, (*TunixFile)(unsafe.Pointer(conchFile)).Fh, bp+160, uint64(1041), 0))
				if len1 < 0 {
					_storeLastErrno(tls, pFile, *(*int32)(unsafe.Pointer(libc.X__error(tls))))
					return int32(3850)
				}
				if len1 > int32(17) && int32((*(*[1041]int8)(unsafe.Pointer(bp + 160)))[0]) == int32(2) {
					if 0 != libc.Xmemcmp(tls, bp+160+1, myHostID, uint64(PROXY_HOSTIDLEN)) {
						return int32(SQLITE_BUSY)
					}
				} else {
					return int32(SQLITE_BUSY)
				}
				_unixSleep(tls, uintptr(0), int32(10000000))
				continue
			}
			if 0 == _proxyBreakConchLock(tls, pFile, myHostID) {
				rc = SQLITE_OK
				if lockType == 4 {
					rc = (*(*func(*libc.TLS, uintptr, int32) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_io_methods)(unsafe.Pointer((*TunixFile)(unsafe.Pointer(conchFile)).FpMethod)).FxLock})))(tls, conchFile, int32(SHARED_LOCK))
				}
				if !(rc != 0) {
					rc = (*(*func(*libc.TLS, uintptr, int32) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_io_methods)(unsafe.Pointer((*TunixFile)(unsafe.Pointer(conchFile)).FpMethod)).FxLock})))(tls, conchFile, lockType)
				}
			}
		}
	}
	return rc
}

var _proxyIoFinder = uintptr(0)

var _proxyIoMethods = Tsqlite3_io_methods{FiVersion: int32(1)}

func _realAuthCheck(tls *libc.TLS, pParse uintptr, code int32, zArg1 uintptr, zArg2 uintptr, zArg3 uintptr) (r int32) {
	var db uintptr
	var rc int32
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	if int32((*TParse)(unsafe.Pointer(pParse)).FeParseMode) != PARSE_MODE_NORMAL {
		return SQLITE_OK
	}
	rc = (*(*func(*libc.TLS, uintptr, int32, uintptr, uintptr, uintptr, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3)(unsafe.Pointer(db)).FxAuth})))(tls, (*Tsqlite3)(unsafe.Pointer(db)).FpAuthArg, code, zArg1, zArg2, zArg3, (*TParse)(unsafe.Pointer(pParse)).FzAuthContext)
	if rc == 1 {
		_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+14106, 0)
		(*TParse)(unsafe.Pointer(pParse)).Frc = int32(SQLITE_AUTH)
	} else {
		if rc != SQLITE_OK && rc != 2 {
			rc = int32(SQLITE_DENY)
			_sqliteAuthBadReturnCode(tls, pParse)
		}
	}
	return rc
}

func _sqlite3CantopenError(tls *libc.TLS, lineno int32) (r int32) {
	return _sqlite3ReportError(tls, int32(SQLITE_CANTOPEN), lineno, __ccgo_ts+26856)
}

func _sqlite3CorruptError(tls *libc.TLS, lineno int32) (r int32) {
	return _sqlite3ReportError(tls, int32(SQLITE_CORRUPT), lineno, __ccgo_ts+26829)
}

func _sqlite3CreateFunc(tls *libc.TLS, db uintptr, zFunctionName uintptr, nArg int32, enc int32, pUserData uintptr, __ccgo_fp_xSFunc uintptr, __ccgo_fp_xStep uintptr, __ccgo_fp_xFinal uintptr, __ccgo_fp_xValue uintptr, __ccgo_fp_xInverse uintptr, pDestructor uintptr) (r int32) {
	var extraFlags, rc int32
	var p, v1 uintptr
	if zFunctionName == 0 || __ccgo_fp_xSFunc != 0 && __ccgo_fp_xFinal != 0 || libc.BoolInt32(__ccgo_fp_xFinal == 0) != libc.BoolInt32(__ccgo_fp_xStep == 0) || libc.BoolInt32(__ccgo_fp_xValue == 0) != libc.BoolInt32(__ccgo_fp_xInverse == 0) || (nArg < -int32(1) || nArg > 1000) || int32(255) < _sqlite3Strlen30(tls, zFunctionName) {
		return _sqlite3MisuseError(tls, int32(190761))
	}
	extraFlags = enc & int32(54003712)
	enc = enc & int32(7)
	extraFlags = extraFlags ^ 2097152
	switch enc {
	case int32(SQLITE_UTF16):
		enc = int32(SQLITE_UTF16LE)
	case int32(SQLITE_ANY):
		rc = _sqlite3CreateFunc(tls, db, zFunctionName, nArg, int32(SQLITE_UTF8)|extraFlags^2097152, pUserData, __ccgo_fp_xSFunc, __ccgo_fp_xStep, __ccgo_fp_xFinal, __ccgo_fp_xValue, __ccgo_fp_xInverse, pDestructor)
		if rc == SQLITE_OK {
			rc = _sqlite3CreateFunc(tls, db, zFunctionName, nArg, int32(SQLITE_UTF16LE)|extraFlags^2097152, pUserData, __ccgo_fp_xSFunc, __ccgo_fp_xStep, __ccgo_fp_xFinal, __ccgo_fp_xValue, __ccgo_fp_xInverse, pDestructor)
		}
		if rc != SQLITE_OK {
			return rc
		}
		enc = int32(SQLITE_UTF16BE)
	case int32(SQLITE_UTF8):
		fallthrough
	case int32(SQLITE_UTF16LE):
		fallthrough
	case int32(SQLITE_UTF16BE):
	default:
		enc = int32(SQLITE_UTF8)
		break
	}
	p = _sqlite3FindFunction(tls, db, zFunctionName, nArg, uint8(enc), uint8(0))
	if p != 0 && (*TFuncDef)(unsafe.Pointer(p)).FfuncFlags&3 == uint32(enc) && int32((*TFuncDef)(unsafe.Pointer(p)).FnArg) == nArg {
		if (*Tsqlite3)(unsafe.Pointer(db)).FnVdbeActive != 0 {
			_sqlite3ErrorWithMsg(tls, db, int32(SQLITE_BUSY), __ccgo_ts+26448, 0)
			return int32(SQLITE_BUSY)
		} else {
			_sqlite3ExpirePreparedStatements(tls, db, 0)
		}
	} else {
		if __ccgo_fp_xSFunc == 0 && __ccgo_fp_xFinal == 0 {
			return SQLITE_OK
		}
	}
	p = _sqlite3FindFunction(tls, db, zFunctionName, nArg, uint8(enc), uint8(1))
	if !(p != 0) {
		return int32(SQLITE_NOMEM)
	}
	_functionDestroy(tls, db, p)
	if pDestructor != 0 {
		(*TFuncDestructor)(unsafe.Pointer(pDestructor)).FnRef = (*TFuncDestructor)(unsafe.Pointer(pDestructor)).FnRef + 1
	}
	*(*uintptr)(unsafe.Pointer(p + 64)) = pDestructor
	(*TFuncDef)(unsafe.Pointer(p)).FfuncFlags = (*TFuncDef)(unsafe.Pointer(p)).FfuncFlags&3 | uint32(extraFlags)
	if __ccgo_fp_xSFunc != 0 {
		v1 = __ccgo_fp_xSFunc
	} else {
		v1 = __ccgo_fp_xStep
	}
	(*TFuncDef)(unsafe.Pointer(p)).FxSFunc = v1
	(*TFuncDef)(unsafe.Pointer(p)).FxFinalize = __ccgo_fp_xFinal
	(*TFuncDef)(unsafe.Pointer(p)).FxValue = __ccgo_fp_xValue
	(*TFuncDef)(unsafe.Pointer(p)).FxInverse = __ccgo_fp_xInverse
	(*TFuncDef)(unsafe.Pointer(p)).FpUserData = pUserData
	(*TFuncDef)(unsafe.Pointer(p)).FnArg = int16(uint16(nArg))
	return SQLITE_OK
}

func _sqlite3DbMallocZero(tls *libc.TLS, db uintptr, n Tu64) (r uintptr) {
	var p uintptr
	p = _sqlite3DbMallocRaw(tls, db, n)
	if p != 0 {
		libc.X__builtin___memset_chk(tls, p, 0, n, ^t__predefined_size_t(0))
	}
	return p
}

func _sqlite3DbStrDup(tls *libc.TLS, db uintptr, z uintptr) (r uintptr) {
	var n Tsize_t
	var zNew uintptr
	if z == 0 {
		return uintptr(0)
	}
	n = libc.Xstrlen(tls, z) + 1
	zNew = _sqlite3DbMallocRaw(tls, db, n)
	if zNew != 0 {
		libc.X__builtin___memcpy_chk(tls, zNew, z, n, ^t__predefined_size_t(0))
	}
	return zNew
}

func _sqlite3DbStrNDup(tls *libc.TLS, db uintptr, z uintptr, n Tu64) (r uintptr) {
	var zNew, v1 uintptr
	if z != 0 {
		v1 = _sqlite3DbMallocRawNN(tls, db, n+1)
	} else {
		v1 = uintptr(0)
	}
	zNew = v1
	if zNew != 0 {
		libc.X__builtin___memcpy_chk(tls, zNew, z, n, ^t__predefined_size_t(0))
		*(*int8)(unsafe.Pointer(zNew + uintptr(n))) = 0
	}
	return zNew
}

func _sqlite3ExprListAppendVector(tls *libc.TLS, pParse uintptr, pList uintptr, pColumns uintptr, pExpr uintptr) (r uintptr) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var db, pFirst, pSubExpr uintptr
	var i, iFirst, n, v1 int32
	var v3 bool
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	if pList != 0 {
		v1 = (*TExprList)(unsafe.Pointer(pList)).FnExpr
	} else {
		v1 = 0
	}
	iFirst = v1
	if pColumns == 0 {
		goto vector_append_error
	}
	if pExpr == 0 {
		goto vector_append_error
	}
	if v3 = int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) != 139; v3 {
		v1 = _sqlite3ExprVectorSize(tls, pExpr)
		n = v1
	}
	if v3 && (*TIdList)(unsafe.Pointer(pColumns)).FnId != v1 {
		_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+8519, libc.VaList(bp+8, (*TIdList)(unsafe.Pointer(pColumns)).FnId, n))
		goto vector_append_error
	}
	i = 0
	for {
		if !(i < (*TIdList)(unsafe.Pointer(pColumns)).FnId) {
			break
		}
		pSubExpr = _sqlite3ExprForVectorField(tls, pParse, pExpr, i, (*TIdList)(unsafe.Pointer(pColumns)).FnId)
		if pSubExpr == 0 {
			goto _4
		}
		pList = _sqlite3ExprListAppend(tls, pParse, pList, pSubExpr)
		if pList != 0 {
			(*(*TExprList_item)(unsafe.Pointer(pList + 8 + uintptr((*TExprList)(unsafe.Pointer(pList)).FnExpr-1)*32))).FzEName = (*(*TIdList_item)(unsafe.Pointer(pColumns + 8 + uintptr(i)*8))).FzName
			(*(*TIdList_item)(unsafe.Pointer(pColumns + 8 + uintptr(i)*8))).FzName = uintptr(0)
		}
		goto _4
	_4:
		;
		i = i + 1
	}
	if !((*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed != 0) && int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 139 && pList != 0 {
		pFirst = (*(*TExprList_item)(unsafe.Pointer(pList + 8 + uintptr(iFirst)*32))).FpExpr
		(*TExpr)(unsafe.Pointer(pFirst)).FpRight = pExpr
		pExpr = uintptr(0)
		(*TExpr)(unsafe.Pointer(pFirst)).FiTable = (*TIdList)(unsafe.Pointer(pColumns)).FnId
	}
	goto vector_append_error
vector_append_error:
	;
	_sqlite3ExprUnmapAndDelete(tls, pParse, pExpr)
	_sqlite3IdListDelete(tls, unsafe.Pointer(db), pColumns)
	return pList
}

func _sqlite3Fp10Convert2(tls *libc.TLS, d Tu64, p int32) (r float64) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var adj, b, e, lp, s int32
	var hi, lo, pwr10h, sticky, u, x Tu64
	var mid1, mid2, pwr10l Tu32
	var _ Tu64
	var _ float64
	if p < -int32(348) {
		return float64(0)
	}
	if p > int32(347) {
		return float64(libc.X__builtin_huge_valf(tls))
	}
	b = int32(64) - _countLeadingZeros(tls, d)
	lp = _pwr10to2(tls, p)
	e = int32(53) - b - lp
	if e > 1074 {
		if e >= 1130 {
			return float64(0)
		}
		e = int32(1074)
	}
	s = -(e - (int32(64) - b) + lp + 3)
	pwr10h = _powerOfTen(tls, p, unsafe.Pointer(&pwr10l))
	if pwr10l != 0 {
		pwr10h = pwr10h + 1
		pwr10l = ^pwr10l
	}
	x = d << (int32(64) - b)
	hi = _sqlite3Multiply128(tls, x, pwr10h, unsafe.Pointer(&lo))
	mid1 = uint32(lo >> 32)
	sticky = uint64(1)
	if hi&(uint64(1)<<s-1) == 0 {
		mid2 = uint32(_sqlite3Multiply128(tls, x, uint64(pwr10l)<<32, unsafe.Pointer(&lo)) >> 32)
		sticky = libc.BoolUint64(mid1-mid2 > uint32(1))
		hi = hi - libc.BoolUint64(mid1 < mid2)
	}
	u = hi>>s | sticky
	adj = libc.BoolInt32(u >= uint64(36028797018963966))
	if adj != 0 {
		u = u>>adj | u&1
		e = e - adj
	}
	*(*Tu64)(unsafe.Pointer(bp)) = (u + 1 + u>>int32(2)&1) >> 2
	if e <= -int32(972) {
		return float64(libc.X__builtin_huge_valf(tls))
	}
	if *(*Tu64)(unsafe.Pointer(bp))&uint64(4503599627370496) != 0 {
		*(*Tu64)(unsafe.Pointer(bp)) = *(*Tu64)(unsafe.Pointer(bp))&uint64(18442240474082181119) | uint64(int32(1075)-e)<<int32(52)
	}
	libc.X__builtin___memcpy_chk(tls, bp+8, bp, uint64(8), ^t__predefined_size_t(0))
	return *(*float64)(unsafe.Pointer(bp + 8))
}

func _sqlite3FpDecode(tls *libc.TLS, p uintptr, _r float64, iRound int32, mxRound int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	*(*float64)(unsafe.Pointer(bp)) = _r
	var e, exp, i, j, jj, jj1, kk, kk1, kk2, n, nn, v1 int32
	var v2, v21 Tu64
	var z, zBuf uintptr
	var _ Tu64
	exp = 0
	(*TFpDecode)(unsafe.Pointer(p)).FisSpecial = 0
	if *(*float64)(unsafe.Pointer(bp)) < float64(0) {
		(*TFpDecode)(unsafe.Pointer(p)).Fsign = int8('-')
		*(*float64)(unsafe.Pointer(bp)) = -*(*float64)(unsafe.Pointer(bp))
	} else {
		if *(*float64)(unsafe.Pointer(bp)) == float64(0) {
			(*TFpDecode)(unsafe.Pointer(p)).Fsign = int8('+')
			(*TFpDecode)(unsafe.Pointer(p)).Fn = int32(1)
			(*TFpDecode)(unsafe.Pointer(p)).FiDP = int32(1)
			(*TFpDecode)(unsafe.Pointer(p)).Fz = __ccgo_ts + 1872
			return
		} else {
			(*TFpDecode)(unsafe.Pointer(p)).Fsign = int8('+')
		}
	}
	libc.X__builtin___memcpy_chk(tls, bp+8, bp, uint64(8), ^t__predefined_size_t(0))
	e = int32(*(*Tu64)(unsafe.Pointer(bp + 8)) >> int32(52) & 2047)
	if e == 2047 {
		(*TFpDecode)(unsafe.Pointer(p)).FisSpecial = int8(int32(1) + libc.BoolInt32(*(*Tu64)(unsafe.Pointer(bp + 8)) != 9218868437227405312))
		(*TFpDecode)(unsafe.Pointer(p)).Fn = 0
		(*TFpDecode)(unsafe.Pointer(p)).FiDP = 0
		(*TFpDecode)(unsafe.Pointer(p)).Fz = p + 16
		return
	}
	*(*Tu64)(unsafe.Pointer(bp + 8)) = *(*Tu64)(unsafe.Pointer(bp + 8)) & 4503599627370495
	if e == 0 {
		nn = _countLeadingZeros(tls, *(*Tu64)(unsafe.Pointer(bp + 8)))
		*(*Tu64)(unsafe.Pointer(bp + 8)) = *(*Tu64)(unsafe.Pointer(bp + 8)) << uint64(nn)
		e = -int32(1074) - nn
	} else {
		*(*Tu64)(unsafe.Pointer(bp + 8)) = *(*Tu64)(unsafe.Pointer(bp + 8))<<int32(11) | uint64(9223372036854775808)
		e = e - 1086
	}
	if iRound <= 0 || iRound >= 18 {
		v1 = int32(18)
	} else {
		v1 = iRound + 1
	}
	_sqlite3Fp2Convert10(tls, *(*Tu64)(unsafe.Pointer(bp + 8)), e, v1, unsafe.Pointer(bp+8), unsafe.Pointer(&exp))
	zBuf = p + 16
	i = int32(SQLITE_U64_DIGITS)
	for *(*Tu64)(unsafe.Pointer(bp + 8)) >= 10 {
		kk = int32(*(*Tu64)(unsafe.Pointer(bp + 8)) % 100 * 2)
		*(*Tu16)(unsafe.Pointer(zBuf + uintptr(i-2))) = *(*Tu16)(unsafe.Pointer(uintptr(unsafe.Pointer(&_sqlite3DigitPairs)) + uintptr(kk)))
		i = i - 2
		*(*Tu64)(unsafe.Pointer(bp + 8)) = *(*Tu64)(unsafe.Pointer(bp + 8)) / 100
	}
	if *(*Tu64)(unsafe.Pointer(bp + 8)) != 0 {
		i = i - 1
		v1 = i
		*(*int8)(unsafe.Pointer(zBuf + uintptr(v1))) = int8(*(*Tu64)(unsafe.Pointer(bp + 8)) + 48)
	}
	n = int32(SQLITE_U64_DIGITS) - i
	(*TFpDecode)(unsafe.Pointer(p)).FiDP = n + exp
	if iRound <= 0 {
		iRound = (*TFpDecode)(unsafe.Pointer(p)).FiDP - iRound
		if iRound == 0 && int32(*(*int8)(unsafe.Pointer(zBuf + uintptr(i)))) >= 53 {
			iRound = int32(1)
			i = i - 1
			v1 = i
			*(*int8)(unsafe.Pointer(zBuf + uintptr(v1))) = int8('0')
			n = n + 1
			(*TFpDecode)(unsafe.Pointer(p)).FiDP = (*TFpDecode)(unsafe.Pointer(p)).FiDP + 1
		}
	}
	z = zBuf + uintptr(i)
	if iRound > 0 && (iRound < n || n > mxRound) {
		if iRound > mxRound {
			iRound = mxRound
		}
		if iRound == 17 {
			if int32(*(*int8)(unsafe.Pointer(z + 15))) == 57 && int32(*(*int8)(unsafe.Pointer(z + 14))) == 57 {
				jj = int32(14)
				for {
					if !(jj > 0 && int32(*(*int8)(unsafe.Pointer(z + uintptr(jj-1)))) == 57) {
						break
					}
					goto _4
				_4:
					;
					jj = jj - 1
				}
				if jj == 0 {
					v2 = uint64(1)
				} else {
					v2 = uint64(int32(*(*int8)(unsafe.Pointer(z))) - 48)
					kk1 = int32(1)
					for {
						if !(kk1 < jj) {
							break
						}
						v2 = v2*10 + uint64(*(*int8)(unsafe.Pointer(z + uintptr(kk1)))) - 48
						goto _5
					_5:
						;
						kk1 = kk1 + 1
					}
					v2 = v2 + 1
				}
				if *(*float64)(unsafe.Pointer(bp)) == _sqlite3Fp10Convert2(tls, v2, exp+n-jj) {
					iRound = jj + 1
				}
			} else {
				if (*TFpDecode)(unsafe.Pointer(p)).FiDP >= n || int32(*(*int8)(unsafe.Pointer(z + 15))) == 48 && int32(*(*int8)(unsafe.Pointer(z + 14))) == 48 && int32(*(*int8)(unsafe.Pointer(z + 13))) == 48 {
					jj1 = int32(13)
					for {
						if !(int32(*(*int8)(unsafe.Pointer(z + uintptr(jj1-1)))) == 48) {
							break
						}
						goto _6
					_6:
						;
						jj1 = jj1 - 1
					}
					v21 = uint64(int32(*(*int8)(unsafe.Pointer(z))) - 48)
					kk2 = int32(1)
					for {
						if !(kk2 < jj1) {
							break
						}
						v21 = v21*10 + uint64(*(*int8)(unsafe.Pointer(z + uintptr(kk2)))) - 48
						goto _7
					_7:
						;
						kk2 = kk2 + 1
					}
					if *(*float64)(unsafe.Pointer(bp)) == _sqlite3Fp10Convert2(tls, v21, exp+n-jj1) {
						iRound = jj1 + 1
					}
				}
			}
		}
		n = iRound
		if int32(*(*int8)(unsafe.Pointer(z + uintptr(iRound)))) >= 53 {
			j = iRound - 1
			for int32(1) != 0 {
				*(*int8)(unsafe.Pointer(z + uintptr(j))) = *(*int8)(unsafe.Pointer(z + uintptr(j))) + 1
				if int32(*(*int8)(unsafe.Pointer(z + uintptr(j)))) <= 57 {
					break
				}
				*(*int8)(unsafe.Pointer(z + uintptr(j))) = int8('0')
				if j == 0 {
					z = z - 1
					*(*int8)(unsafe.Pointer(z)) = int8('1')
					n = n + 1
					(*TFpDecode)(unsafe.Pointer(p)).FiDP = (*TFpDecode)(unsafe.Pointer(p)).FiDP + 1
					break
				} else {
					j = j - 1
				}
			}
		}
	}
	for int32(*(*int8)(unsafe.Pointer(z + uintptr(n-1)))) == 48 {
		n = n - 1
	}
	(*TFpDecode)(unsafe.Pointer(p)).Fn = n
	(*TFpDecode)(unsafe.Pointer(p)).Fz = z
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
			libc.X__builtin___memset_chk(tls, pRet, 0, uint64(nByte), ^t__predefined_size_t(0))
		}
	}
	return pRet
}

func _sqlite3Initialize(tls *libc.TLS) (r int32) {
	var pMainMtx uintptr
	var rc int32
	rc = _sqlite3MutexInit(tls)
	if rc != 0 {
		return rc
	}
	pMainMtx = _sqlite3MutexAlloc(tls, int32(SQLITE_MUTEX_STATIC_MAIN))
	Xsqlite3_mutex_enter(tls, pMainMtx)
	_sqlite3Config.FisMutexInit = int32(1)
	if !(_sqlite3Config.FisMallocInit != 0) {
		rc = _sqlite3MallocInit(tls)
	}
	if rc == SQLITE_OK {
		_sqlite3Config.FisMallocInit = int32(1)
		if !(_sqlite3Config.FpInitMutex != 0) {
			_sqlite3Config.FpInitMutex = _sqlite3MutexAlloc(tls, int32(SQLITE_MUTEX_RECURSIVE))
			if _sqlite3Config.FbCoreMutex != 0 && !(_sqlite3Config.FpInitMutex != 0) {
				rc = int32(SQLITE_NOMEM)
			}
		}
	}
	if rc == SQLITE_OK {
		_sqlite3Config.FnRefInitMutex = _sqlite3Config.FnRefInitMutex + 1
	}
	Xsqlite3_mutex_leave(tls, pMainMtx)
	if rc != SQLITE_OK {
		return rc
	}
	Xsqlite3_mutex_enter(tls, _sqlite3Config.FpInitMutex)
	if libc.AtomicLoadPInt32(uintptr(unsafe.Pointer(&_sqlite3Config))+340) == 0 && _sqlite3Config.FinProgress == 0 {
		_sqlite3Config.FinProgress = int32(1)
		*(*[184]byte)(unsafe.Pointer(uintptr(unsafe.Pointer(&_sqlite3BuiltinFunctions)))) = [184]byte{}
		_sqlite3RegisterBuiltinFunctions(tls)
		if _sqlite3Config.FisPCacheInit == 0 {
			rc = _sqlite3PcacheInitialize(tls)
		}
		if rc == SQLITE_OK {
			_sqlite3Config.FisPCacheInit = int32(1)
			rc = _sqlite3OsInit(tls)
		}
		if rc == SQLITE_OK {
			rc = _sqlite3MemdbInit(tls)
		}
		if rc == SQLITE_OK {
			_sqlite3PCacheBufferSetup(tls, _sqlite3Config.FpPage, _sqlite3Config.FszPage, _sqlite3Config.FnPage)
		}
		if rc == SQLITE_OK {
			libc.AtomicStorePInt32(uintptr(unsafe.Pointer(&_sqlite3Config))+340, int32(1))
		}
		_sqlite3Config.FinProgress = 0
	}
	Xsqlite3_mutex_leave(tls, _sqlite3Config.FpInitMutex)
	Xsqlite3_mutex_enter(tls, pMainMtx)
	_sqlite3Config.FnRefInitMutex = _sqlite3Config.FnRefInitMutex - 1
	if _sqlite3Config.FnRefInitMutex <= 0 {
		Xsqlite3_mutex_free(tls, _sqlite3Config.FpInitMutex)
		_sqlite3Config.FpInitMutex = uintptr(0)
	}
	Xsqlite3_mutex_leave(tls, pMainMtx)
	return rc
}

func _sqlite3Int64ToText(tls *libc.TLS, v Ti64, zOut uintptr) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var i, kk, v2 int32
	var x Tu64
	var v1 uint64
	var _ struct {
		FforceAlignment [0]Tu16
		Fa              [21]int8
		F__ccgo_pad2    [1]byte
	}
	if v > 0 {
		x = uint64(v)
	} else {
		if v == 0 {
			*(*int8)(unsafe.Pointer(zOut)) = int8('0')
			*(*int8)(unsafe.Pointer(zOut + 1)) = 0
			return int32(1)
		} else {
			if v == int64(-9223372036854775808) {
				v1 = uint64(9223372036854775808)
			} else {
				v1 = uint64(-v)
			}
			x = v1
		}
	}
	i = int32(20)
	*(*int8)(unsafe.Pointer(bp + uintptr(i))) = 0
	for x >= 10 {
		kk = int32(x % 100 * 2)
		*(*Tu16)(unsafe.Pointer(bp + uintptr(i-2))) = *(*Tu16)(unsafe.Pointer(uintptr(unsafe.Pointer(&_sqlite3DigitPairs)) + uintptr(kk)))
		i = i - 2
		x = x / 100
	}
	if x != 0 {
		i = i - 1
		v2 = i
		*(*int8)(unsafe.Pointer(bp + uintptr(v2))) = int8(x + 48)
	}
	if v < 0 {
		i = i - 1
		v2 = i
		*(*int8)(unsafe.Pointer(bp + uintptr(v2))) = int8('-')
	}
	libc.X__builtin___memcpy_chk(tls, zOut, bp+uintptr(i), uint64(21)-uint64(i), ^t__predefined_size_t(0))
	return int32(uint64(20) - uint64(i))
}

func _sqlite3IsNaN(tls *libc.TLS, _x float64) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	*(*float64)(unsafe.Pointer(bp)) = _x
	var rc int32
	var _ Tu64
	libc.X__builtin___memcpy_chk(tls, bp+8, bp, uint64(8), ^t__predefined_size_t(0))
	rc = libc.BoolInt32(*(*Tu64)(unsafe.Pointer(bp + 8))&uint64(9218868437227405312) == uint64(9218868437227405312) && *(*Tu64)(unsafe.Pointer(bp + 8))&uint64(4503599627370495) != 0)
	return rc
}

func _sqlite3MallocInit(tls *libc.TLS) (r int32) {
	var rc int32
	if _sqlite3Config.Fm.FxMalloc == 0 {
		_sqlite3MemSetDefault(tls)
	}
	_mem0.Fmutex = _sqlite3MutexAlloc(tls, int32(SQLITE_MUTEX_STATIC_MEM))
	if _sqlite3Config.FpPage == 0 || _sqlite3Config.FszPage < 512 || _sqlite3Config.FnPage <= 0 {
		_sqlite3Config.FpPage = uintptr(0)
		_sqlite3Config.FszPage = 0
	}
	rc = (*(*func(*libc.TLS, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{_sqlite3Config.Fm.FxInit})))(tls, _sqlite3Config.Fm.FpAppData)
	if rc != SQLITE_OK {
		*(*[32]byte)(unsafe.Pointer(uintptr(unsafe.Pointer(&_mem0)))) = [32]byte{}
	}
	return rc
}

func _sqlite3MallocZero(tls *libc.TLS, n Tu64) (r uintptr) {
	var p uintptr
	p = _sqlite3Malloc(tls, n)
	if p != 0 {
		libc.X__builtin___memset_chk(tls, p, 0, n, ^t__predefined_size_t(0))
	}
	return p
}

func _sqlite3MisuseError(tls *libc.TLS, lineno int32) (r int32) {
	return _sqlite3ReportError(tls, int32(SQLITE_MISUSE), lineno, __ccgo_ts+26849)
}

func _sqlite3ReportError(tls *libc.TLS, iErr int32, lineno int32, zType uintptr) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	Xsqlite3_log(tls, iErr, __ccgo_ts+26804, libc.VaList(bp+8, zType, lineno, uintptr(20)+Xsqlite3_sourceid(tls)))
	return iErr
}

func _sqlite3StrAccumEnlarge(tls *libc.TLS, p uintptr, N Ti64) (r int32) {
	var szNew Ti64
	var zNew, zOld, v1 uintptr
	if (*TStrAccum)(unsafe.Pointer(p)).FaccError != 0 {
		return 0
	}
	if (*TStrAccum)(unsafe.Pointer(p)).FmxAlloc == 0 {
		_sqlite3StrAccumSetError(tls, unsafe.Pointer(p), uint8(SQLITE_TOOBIG))
		return int32((*TStrAccum)(unsafe.Pointer(p)).FnAlloc - (*TStrAccum)(unsafe.Pointer(p)).FnChar - 1)
	} else {
		if int32((*TStrAccum)(unsafe.Pointer(p)).FprintfFlags)&4 != 0 {
			v1 = (*TStrAccum)(unsafe.Pointer(p)).FzText
		} else {
			v1 = uintptr(0)
		}
		zOld = v1
		szNew = int64((*TStrAccum)(unsafe.Pointer(p)).FnChar) + N + 1
		if szNew+int64((*TStrAccum)(unsafe.Pointer(p)).FnChar) <= int64((*TStrAccum)(unsafe.Pointer(p)).FmxAlloc) {
			szNew = szNew + int64((*TStrAccum)(unsafe.Pointer(p)).FnChar)
		}
		if szNew > int64((*TStrAccum)(unsafe.Pointer(p)).FmxAlloc) {
			_sqlite3_str_reset__ccgo_gp(tls, unsafe.Pointer(p))
			_sqlite3StrAccumSetError(tls, unsafe.Pointer(p), uint8(SQLITE_TOOBIG))
			return 0
		} else {
			(*TStrAccum)(unsafe.Pointer(p)).FnAlloc = uint32(int32(szNew))
		}
		if (*TStrAccum)(unsafe.Pointer(p)).Fdb != 0 {
			zNew = _sqlite3DbRealloc(tls, (*TStrAccum)(unsafe.Pointer(p)).Fdb, zOld, uint64((*TStrAccum)(unsafe.Pointer(p)).FnAlloc))
		} else {
			zNew = _sqlite3Realloc(tls, zOld, uint64((*TStrAccum)(unsafe.Pointer(p)).FnAlloc))
		}
		if zNew != 0 {
			if !(int32((*TStrAccum)(unsafe.Pointer(p)).FprintfFlags)&int32(4) != int32(0)) && (*TStrAccum)(unsafe.Pointer(p)).FnChar > 0 {
				libc.X__builtin___memcpy_chk(tls, zNew, (*TStrAccum)(unsafe.Pointer(p)).FzText, uint64((*TStrAccum)(unsafe.Pointer(p)).FnChar), ^t__predefined_size_t(0))
			}
			(*TStrAccum)(unsafe.Pointer(p)).FzText = zNew
			(*TStrAccum)(unsafe.Pointer(p)).FnAlloc = uint32(_sqlite3DbMallocSize(tls, unsafe.Pointer((*TStrAccum)(unsafe.Pointer(p)).Fdb), zNew))
			v1 = p + 29
			*(*Tu8)(unsafe.Pointer(v1)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v1))) | int32(4))
		} else {
			_sqlite3_str_reset__ccgo_gp(tls, unsafe.Pointer(p))
			_sqlite3StrAccumSetError(tls, unsafe.Pointer(p), uint8(SQLITE_NOMEM))
			return 0
		}
	}
	return int32(N)
}

func _sqlite3StrAppend64(tls *libc.TLS, p uintptr, z uintptr, N Ti64) {
	var v1 uintptr
	if int64((*Tsqlite3_str)(unsafe.Pointer(p)).FnChar)+N >= int64((*Tsqlite3_str)(unsafe.Pointer(p)).FnAlloc) {
		_enlargeAndAppend(tls, p, z, int32(N))
	} else {
		if N != 0 {
			v1 = p + 24
			*(*Tu32)(unsafe.Pointer(v1)) = Tu32(int64(*(*Tu32)(unsafe.Pointer(v1))) + N)
			libc.X__builtin___memcpy_chk(tls, (*Tsqlite3_str)(unsafe.Pointer(p)).FzText+uintptr(int64((*Tsqlite3_str)(unsafe.Pointer(p)).FnChar)-N), z, uint64(N), ^t__predefined_size_t(0))
		}
	}
}

func _sqlite3VdbeMemExpandBlob(tls *libc.TLS, pMem uintptr) (r int32) {
	var nByte int32
	var v1 uintptr
	nByte = (*TMem)(unsafe.Pointer(pMem)).Fn + *(*int32)(unsafe.Pointer(&(*TMem)(unsafe.Pointer(pMem)).Fu))
	if nByte <= 0 {
		if int32((*TMem)(unsafe.Pointer(pMem)).Fflags)&16 == 0 {
			return SQLITE_OK
		}
		nByte = int32(1)
	}
	if _sqlite3VdbeMemGrow(tls, pMem, nByte, int32(1)) != 0 {
		return int32(SQLITE_NOMEM)
	}
	libc.X__builtin___memset_chk(tls, (*TMem)(unsafe.Pointer(pMem)).Fz+uintptr((*TMem)(unsafe.Pointer(pMem)).Fn), 0, uint64(*(*int32)(unsafe.Pointer(&(*TMem)(unsafe.Pointer(pMem)).Fu))), ^t__predefined_size_t(0))
	*(*int32)(unsafe.Pointer(pMem + 16)) += *(*int32)(unsafe.Pointer(&(*TMem)(unsafe.Pointer(pMem)).Fu))
	v1 = pMem + 20
	*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) & int32(-1537))
	return SQLITE_OK
}

func _sqlite3VdbeMemFinalize(tls *libc.TLS, pMem uintptr, pFunc uintptr) (r int32) {
	bp := tls.Alloc(112)
	defer tls.Free(112)
	var _ Tsqlite3_context
	var _ TMem
	*(*[48]byte)(unsafe.Pointer(bp)) = [48]byte{}
	*(*[56]byte)(unsafe.Pointer(bp + 48)) = [56]byte{}
	(*(*TMem)(unsafe.Pointer(bp + 48))).Fflags = uint16(MEM_Null)
	(*(*TMem)(unsafe.Pointer(bp + 48))).Fdb = (*TMem)(unsafe.Pointer(pMem)).Fdb
	(*(*Tsqlite3_context)(unsafe.Pointer(bp))).FpOut = bp + 48
	(*(*Tsqlite3_context)(unsafe.Pointer(bp))).FpMem = pMem
	(*(*Tsqlite3_context)(unsafe.Pointer(bp))).FpFunc = pFunc
	(*(*Tsqlite3_context)(unsafe.Pointer(bp))).Fenc = (*Tsqlite3)(unsafe.Pointer((*(*TMem)(unsafe.Pointer(bp + 48))).Fdb)).Fenc
	(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TFuncDef)(unsafe.Pointer(pFunc)).FxFinalize})))(tls, bp)
	if (*TMem)(unsafe.Pointer(pMem)).FszMalloc > 0 {
		_sqlite3DbFreeNN(tls, unsafe.Pointer((*TMem)(unsafe.Pointer(pMem)).Fdb), (*TMem)(unsafe.Pointer(pMem)).FzMalloc)
	}
	libc.X__builtin___memcpy_chk(tls, pMem, bp+48, uint64(56), ^t__predefined_size_t(0))
	return (*(*Tsqlite3_context)(unsafe.Pointer(bp))).FisError
}

func _sqlite3VdbeMemGrow(tls *libc.TLS, pMem uintptr, n int32, bPreserve int32) (r int32) {
	var v1 uintptr
	if (*TMem)(unsafe.Pointer(pMem)).FszMalloc > 0 && bPreserve != 0 && (*TMem)(unsafe.Pointer(pMem)).Fz == (*TMem)(unsafe.Pointer(pMem)).FzMalloc {
		if (*TMem)(unsafe.Pointer(pMem)).Fdb != 0 {
			v1 = _sqlite3DbReallocOrFree(tls, (*TMem)(unsafe.Pointer(pMem)).Fdb, (*TMem)(unsafe.Pointer(pMem)).Fz, uint64(n))
			(*TMem)(unsafe.Pointer(pMem)).FzMalloc = v1
			(*TMem)(unsafe.Pointer(pMem)).Fz = v1
		} else {
			(*TMem)(unsafe.Pointer(pMem)).FzMalloc = _sqlite3Realloc(tls, (*TMem)(unsafe.Pointer(pMem)).Fz, uint64(n))
			if (*TMem)(unsafe.Pointer(pMem)).FzMalloc == 0 {
				Xsqlite3_free(tls, (*TMem)(unsafe.Pointer(pMem)).Fz)
			}
			(*TMem)(unsafe.Pointer(pMem)).Fz = (*TMem)(unsafe.Pointer(pMem)).FzMalloc
		}
		bPreserve = 0
	} else {
		if (*TMem)(unsafe.Pointer(pMem)).FszMalloc > 0 {
			_sqlite3DbFreeNN(tls, unsafe.Pointer((*TMem)(unsafe.Pointer(pMem)).Fdb), (*TMem)(unsafe.Pointer(pMem)).FzMalloc)
		}
		(*TMem)(unsafe.Pointer(pMem)).FzMalloc = _sqlite3DbMallocRaw(tls, (*TMem)(unsafe.Pointer(pMem)).Fdb, uint64(n))
	}
	if (*TMem)(unsafe.Pointer(pMem)).FzMalloc == 0 {
		_sqlite3VdbeMemSetNull(tls, pMem)
		(*TMem)(unsafe.Pointer(pMem)).Fz = uintptr(0)
		(*TMem)(unsafe.Pointer(pMem)).FszMalloc = 0
		return int32(SQLITE_NOMEM)
	} else {
		(*TMem)(unsafe.Pointer(pMem)).FszMalloc = _sqlite3DbMallocSize(tls, unsafe.Pointer((*TMem)(unsafe.Pointer(pMem)).Fdb), (*TMem)(unsafe.Pointer(pMem)).FzMalloc)
	}
	if bPreserve != 0 && (*TMem)(unsafe.Pointer(pMem)).Fz != 0 {
		libc.X__builtin___memcpy_chk(tls, (*TMem)(unsafe.Pointer(pMem)).FzMalloc, (*TMem)(unsafe.Pointer(pMem)).Fz, uint64((*TMem)(unsafe.Pointer(pMem)).Fn), ^t__predefined_size_t(0))
	}
	if int32((*TMem)(unsafe.Pointer(pMem)).Fflags)&4096 != 0 {
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TMem)(unsafe.Pointer(pMem)).FxDel})))(tls, (*TMem)(unsafe.Pointer(pMem)).Fz)
	}
	(*TMem)(unsafe.Pointer(pMem)).Fz = (*TMem)(unsafe.Pointer(pMem)).FzMalloc
	v1 = pMem + 20
	*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) & int32(-28673))
	return SQLITE_OK
}

func _sqliteAuthBadReturnCode(tls *libc.TLS, pParse uintptr) {
	_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+14044, 0)
	(*TParse)(unsafe.Pointer(pParse)).Frc = int32(SQLITE_ERROR)
}

var _statGetFuncdef = TFuncDef{FnArg: int16(2), FfuncFlags: uint32(SQLITE_UTF8), FzName: __ccgo_ts + 13456}

var _statInitFuncdef = TFuncDef{FnArg: int16(4), FfuncFlags: uint32(SQLITE_UTF8), FzName: __ccgo_ts + 13419}

var _statPushFuncdef = TFuncDef{FnArg: int16(3), FfuncFlags: uint32(SQLITE_UTF8), FzName: __ccgo_ts + 13429}

func _strAccumFinishRealloc(tls *libc.TLS, p unsafe.Pointer) (r uintptr) {
	var zText uintptr
	var v1 unsafe.Pointer
	zText = _sqlite3DbMallocRaw(tls, *(*uintptr)(p), uint64(1)+uint64(*(*Tu32)(unsafe.Add(p, 24))))
	if zText != 0 {
		libc.X__builtin___memcpy_chk(tls, zText, *(*uintptr)(unsafe.Add(p, 8)), uint64(*(*Tu32)(unsafe.Add(p, 24))+1), ^t__predefined_size_t(0))
		v1 = unsafe.Add(p, 29)
		*(*Tu8)(v1) = Tu8(int32(*(*Tu8)(v1)) | int32(4))
	} else {
		_sqlite3StrAccumSetError(tls, p, uint8(SQLITE_NOMEM))
	}
	*(*uintptr)(unsafe.Add(p, 8)) = zText
	return zText
}

var _tkCoalesce = TToken{Fz: __ccgo_ts + 7355, Fn: uint32(8)}

func _unixOpenSharedMemory(tls *libc.TLS, pDbFd uintptr) (r int32) {
	bp := tls.Alloc(160)
	defer tls.Free(160)
	var nShmFilename, rc int32
	var p, pInode, pShmNode, zBasePath, zShm, v1 uintptr
	var _ Tstat
	p = uintptr(0)
	rc = SQLITE_OK
	p = Xsqlite3_malloc64(tls, uint64(24))
	if p == 0 {
		return int32(SQLITE_NOMEM)
	}
	*(*[24]byte)(unsafe.Pointer(p)) = [24]byte{}
	_unixEnterMutex(tls)
	pInode = (*TunixFile)(unsafe.Pointer(pDbFd)).FpInode
	pShmNode = (*TunixInodeInfo)(unsafe.Pointer(pInode)).FpShmNode
	if pShmNode == 0 {
		zBasePath = (*TunixFile)(unsafe.Pointer(pDbFd)).FzPath
		if (*(*func(*libc.TLS, int32, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(5)].FpCurrent})))(tls, (*TunixFile)(unsafe.Pointer(pDbFd)).Fh, bp) != 0 {
			rc = int32(1802)
			goto shm_open_err
		}
		nShmFilename = int32(6) + int32(libc.Xstrlen(tls, zBasePath))
		pShmNode = Xsqlite3_malloc64(tls, uint64(uint64(96)+uint64(nShmFilename)))
		if pShmNode == 0 {
			rc = int32(SQLITE_NOMEM)
			goto shm_open_err
		}
		libc.X__builtin___memset_chk(tls, pShmNode, 0, uint64(96)+uint64(nShmFilename), ^t__predefined_size_t(0))
		v1 = pShmNode + 1*96
		(*TunixShmNode)(unsafe.Pointer(pShmNode)).FzFilename = v1
		zShm = v1
		Xsqlite3_snprintf(tls, nShmFilename, zShm, __ccgo_ts+3972, libc.VaList(bp+152, zBasePath))
		(*TunixShmNode)(unsafe.Pointer(pShmNode)).FhShm = -int32(1)
		(*TunixInodeInfo)(unsafe.Pointer((*TunixFile)(unsafe.Pointer(pDbFd)).FpInode)).FpShmNode = pShmNode
		(*TunixShmNode)(unsafe.Pointer(pShmNode)).FpInode = (*TunixFile)(unsafe.Pointer(pDbFd)).FpInode
		if _sqlite3Config.FbCoreMutex != 0 {
			(*TunixShmNode)(unsafe.Pointer(pShmNode)).FpShmMutex = Xsqlite3_mutex_alloc(tls, SQLITE_MUTEX_FAST)
			if (*TunixShmNode)(unsafe.Pointer(pShmNode)).FpShmMutex == 0 {
				rc = int32(SQLITE_NOMEM)
				goto shm_open_err
			}
		}
		if int32((*TunixInodeInfo)(unsafe.Pointer(pInode)).FbProcessLock) == 0 {
			if 0 == Xsqlite3_uri_boolean(tls, (*TunixFile)(unsafe.Pointer(pDbFd)).FzPath, __ccgo_ts+3979, 0) {
				(*TunixShmNode)(unsafe.Pointer(pShmNode)).FhShm = _robust_open(tls, zShm, int32(770), uint16(int32((*(*Tstat)(unsafe.Pointer(bp))).Fst_mode)&int32(511)))
			}
			if (*TunixShmNode)(unsafe.Pointer(pShmNode)).FhShm < 0 {
				(*TunixShmNode)(unsafe.Pointer(pShmNode)).FhShm = _robust_open(tls, zShm, int32(256), uint16(int32((*(*Tstat)(unsafe.Pointer(bp))).Fst_mode)&int32(511)))
				if (*TunixShmNode)(unsafe.Pointer(pShmNode)).FhShm < 0 {
					rc = _unixLogErrorAtLine(tls, _sqlite3CantopenError(tls, int32(45843)), __ccgo_ts+3554, zShm, int32(45843))
					goto shm_open_err
				}
				(*TunixShmNode)(unsafe.Pointer(pShmNode)).FisReadonly = uint8(1)
			}
			_robustFchown(tls, (*TunixShmNode)(unsafe.Pointer(pShmNode)).FhShm, (*(*Tstat)(unsafe.Pointer(bp))).Fst_uid, (*(*Tstat)(unsafe.Pointer(bp))).Fst_gid)
			rc = _unixLockSharedMemory(tls, pDbFd, pShmNode)
			if rc != SQLITE_OK && rc != int32(1288) {
				goto shm_open_err
			}
		}
	}
	(*TunixShm)(unsafe.Pointer(p)).FpShmNode = pShmNode
	(*TunixShmNode)(unsafe.Pointer(pShmNode)).FnRef = (*TunixShmNode)(unsafe.Pointer(pShmNode)).FnRef + 1
	(*TunixFile)(unsafe.Pointer(pDbFd)).FpShm = p
	_unixLeaveMutex(tls)
	Xsqlite3_mutex_enter(tls, (*TunixShmNode)(unsafe.Pointer(pShmNode)).FpShmMutex)
	(*TunixShm)(unsafe.Pointer(p)).FpNext = (*TunixShmNode)(unsafe.Pointer(pShmNode)).FpFirst
	(*TunixShmNode)(unsafe.Pointer(pShmNode)).FpFirst = p
	Xsqlite3_mutex_leave(tls, (*TunixShmNode)(unsafe.Pointer(pShmNode)).FpShmMutex)
	return rc
	goto shm_open_err
shm_open_err:
	;
	_unixShmPurge(tls, pDbFd)
	Xsqlite3_free(tls, p)
	_unixLeaveMutex(tls)
	return rc
}

func _vdbeMemRenderNum(tls *libc.TLS, sz int32, zBuf uintptr, p uintptr) {
	bp := tls.Alloc(64)
	defer tls.Free(64)
	var v1 int32
	var _ TStrAccum
	if int32((*TMem)(unsafe.Pointer(p)).Fflags)&int32(36) != 0 {
		(*TMem)(unsafe.Pointer(p)).Fn = _sqlite3Int64ToText(tls, *(*Ti64)(unsafe.Pointer(p)), zBuf)
		if int32((*TMem)(unsafe.Pointer(p)).Fflags)&32 != 0 {
			libc.X__builtin___memcpy_chk(tls, zBuf+uintptr((*TMem)(unsafe.Pointer(p)).Fn), __ccgo_ts+5622, uint64(3), ^t__predefined_size_t(0))
			*(*int32)(unsafe.Pointer(p + 16)) += int32(2)
		}
	} else {
		_sqlite3StrAccumInit(tls, unsafe.Pointer(bp), uintptr(0), zBuf, sz, 0)
		if (*TMem)(unsafe.Pointer(p)).Fdb != 0 {
			v1 = int32((*Tsqlite3)(unsafe.Pointer((*TMem)(unsafe.Pointer(p)).Fdb)).FnFpDigit)
		} else {
			v1 = int32(17)
		}
		Xsqlite3_str_appendf(tls, bp, __ccgo_ts+5625, libc.VaList(bp+40, v1, *(*float64)(unsafe.Pointer(p))))
		*(*int8)(unsafe.Pointer(zBuf + uintptr((*(*TStrAccum)(unsafe.Pointer(bp))).FnChar))) = 0
		(*TMem)(unsafe.Pointer(p)).Fn = int32((*(*TStrAccum)(unsafe.Pointer(bp))).FnChar)
	}
}

func _whereOmitNoopJoin(tls *libc.TLS, pWInfo uintptr, notReady TBitmask) (r TBitmask) {
	var hasRightJoin, i, nByte int32
	var m1, tabUsed TBitmask
	var pEnd, pItem, pLoop, pTerm, v4 uintptr
	tabUsed = _sqlite3WhereExprListUsage(tls, pWInfo+592, (*TWhereInfo)(unsafe.Pointer(pWInfo)).FpResultSet)
	if (*TWhereInfo)(unsafe.Pointer(pWInfo)).FpOrderBy != 0 {
		tabUsed = tabUsed | _sqlite3WhereExprListUsage(tls, pWInfo+592, (*TWhereInfo)(unsafe.Pointer(pWInfo)).FpOrderBy)
	}
	hasRightJoin = libc.BoolInt32(int32((*(*TSrcItem)(unsafe.Pointer((*TWhereInfo)(unsafe.Pointer(pWInfo)).FpTabList + 8))).Ffg.Fjointype)&64 != 0)
	i = int32((*TWhereInfo)(unsafe.Pointer(pWInfo)).FnLevel) - 1
	for {
		if !(i >= 1) {
			break
		}
		pLoop = (*(*TWhereLevel)(unsafe.Pointer(pWInfo + 856 + uintptr(i)*112))).FpWLoop
		pItem = (*TWhereInfo)(unsafe.Pointer(pWInfo)).FpTabList + 8 + uintptr((*TWhereLoop)(unsafe.Pointer(pLoop)).FiTab)*80
		if int32((*TSrcItem)(unsafe.Pointer(pItem)).Ffg.Fjointype)&int32(24) != 8 {
			goto _1
		}
		if int32((*TWhereInfo)(unsafe.Pointer(pWInfo)).FwctrlFlags)&256 == 0 && (*TWhereLoop)(unsafe.Pointer(pLoop)).FwsFlags&4096 == 0 {
			goto _1
		}
		if tabUsed&(*TWhereLoop)(unsafe.Pointer(pLoop)).FmaskSelf != 0 {
			goto _1
		}
		pEnd = (*TWhereInfo)(unsafe.Pointer(pWInfo)).FsWC.Fa + uintptr((*TWhereInfo)(unsafe.Pointer(pWInfo)).FsWC.FnTerm)*56
		pTerm = (*TWhereInfo)(unsafe.Pointer(pWInfo)).FsWC.Fa
		for {
			if !(pTerm < pEnd) {
				break
			}
			if (*TWhereTerm)(unsafe.Pointer(pTerm)).FprereqAll&(*TWhereLoop)(unsafe.Pointer(pLoop)).FmaskSelf != 0 {
				if !((*TExpr)(unsafe.Pointer((*TWhereTerm)(unsafe.Pointer(pTerm)).FpExpr)).Fflags&uint32(1) != uint32(0)) || *(*int32)(unsafe.Pointer((*TWhereTerm)(unsafe.Pointer(pTerm)).FpExpr + 52)) != (*TSrcItem)(unsafe.Pointer(pItem)).FiCursor {
					break
				}
			}
			if hasRightJoin != 0 && (*TExpr)(unsafe.Pointer((*TWhereTerm)(unsafe.Pointer(pTerm)).FpExpr)).Fflags&uint32(2) != 0 && *(*int32)(unsafe.Pointer((*TWhereTerm)(unsafe.Pointer(pTerm)).FpExpr + 52)) == (*TSrcItem)(unsafe.Pointer(pItem)).FiCursor {
				break
			}
			goto _2
		_2:
			;
			pTerm += 56
		}
		if pTerm < pEnd {
			goto _1
		}
		m1 = uint64(1)<<i - 1
		(*TWhereInfo)(unsafe.Pointer(pWInfo)).FrevMask = m1&(*TWhereInfo)(unsafe.Pointer(pWInfo)).FrevMask | (*TWhereInfo)(unsafe.Pointer(pWInfo)).FrevMask>>int32(1) & ^m1
		notReady = notReady & ^(*TWhereLoop)(unsafe.Pointer(pLoop)).FmaskSelf
		pTerm = (*TWhereInfo)(unsafe.Pointer(pWInfo)).FsWC.Fa
		for {
			if !(pTerm < pEnd) {
				break
			}
			if (*TWhereTerm)(unsafe.Pointer(pTerm)).FprereqAll&(*TWhereLoop)(unsafe.Pointer(pLoop)).FmaskSelf != 0 {
				v4 = pTerm + 18
				*(*Tu16)(unsafe.Pointer(v4)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v4))) | int32(4))
				(*TWhereTerm)(unsafe.Pointer(pTerm)).FprereqAll = uint64(0)
			}
			goto _3
		_3:
			;
			pTerm += 56
		}
		if i != int32((*TWhereInfo)(unsafe.Pointer(pWInfo)).FnLevel)-1 {
			nByte = int32(uint64(int32((*TWhereInfo)(unsafe.Pointer(pWInfo)).FnLevel)-int32(1)-i) * 112)
			libc.X__builtin___memmove_chk(tls, pWInfo+856+uintptr(i)*112, pWInfo+856+uintptr(i+1)*112, uint64(nByte), ^t__predefined_size_t(0))
		}
		(*TWhereInfo)(unsafe.Pointer(pWInfo)).FnLevel = (*TWhereInfo)(unsafe.Pointer(pWInfo)).FnLevel - 1
		goto _1
	_1:
		;
		i = i - 1
	}
	return notReady
}

type t__darwin_ino64_t = uint64

type t__darwin_time_t = int64

var _aBase = [27]Tu64{0: uint64(9223372036854775808), 1: uint64(11529215046068469760), 2: uint64(14411518807585587200), 3: uint64(18014398509481984000), 4: uint64(11258999068426240000), 5: uint64(14073748835532800000), 6: uint64(17592186044416000000), 7: uint64(10995116277760000000), 8: uint64(13743895347200000000), 9: uint64(17179869184000000000), 10: uint64(10737418240000000000), 11: uint64(13421772800000000000), 12: uint64(16777216000000000000), 13: uint64(10485760000000000000), 14: uint64(13107200000000000000), 15: uint64(16384000000000000000), 16: uint64(10240000000000000000), 17: uint64(12800000000000000000), 18: uint64(16000000000000000000), 19: uint64(10000000000000000000), 20: uint64(12500000000000000000), 21: uint64(15625000000000000000), 22: uint64(9765625000000000000), 23: uint64(12207031250000000000), 24: uint64(15258789062500000000), 25: uint64(9536743164062500000), 26: uint64(11920928955078125000)}

var _aScale = [26]Tu64{0: uint64(9244100769003082158), 1: uint64(14934650266808366570), 2: uint64(12064114410120881697), 3: uint64(9745314011399999080), 4: uint64(15744403932561434696), 5: uint64(12718228212127407596), 6: uint64(10273702932711667006), 7: uint64(16598062275523971834), 8: uint64(13407807929942597099), 9: uint64(10830740992659433045), 10: uint64(17498005798264095394), 11: uint64(14134776518227074636), 12: uint64(11417981541647679048), 13: uint64(14757395258967641292), 14: uint64(14901161193847656250), 15: uint64(12037062152420224081), 16: uint64(9723461371658033917), 17: uint64(15709099088952724969), 18: uint64(12689709186578246116), 19: uint64(10250665447337476733), 20: uint64(16560843210556190337), 21: uint64(13377742608693866209), 22: uint64(10806454419566533849), 23: uint64(17458768723248864463), 24: uint64(14103081061443981063), 25: uint64(11392378155556871081)}

func _sqlite3OomFault(tls *libc.TLS, db uintptr) (r uintptr) {
	var pParse uintptr
	if int32((*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed) == 0 && int32((*Tsqlite3)(unsafe.Pointer(db)).FbBenignMalloc) == 0 {
		(*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed = uint8(1)
		if (*Tsqlite3)(unsafe.Pointer(db)).FnVdbeExec > 0 {
			libc.AtomicStoreNInt32(db+440, int32(1), int32(0))
		}
		(*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FbDisable = (*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FbDisable + 1
		(*Tsqlite3)(unsafe.Pointer(db)).Flookaside.Fsz = uint16(0)
		if (*Tsqlite3)(unsafe.Pointer(db)).FpParse != 0 {
			_sqlite3ErrorMsg(tls, unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FpParse), __ccgo_ts+1700, 0)
			(*TParse)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FpParse)).Frc = int32(SQLITE_NOMEM)
			pParse = (*TParse)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FpParse)).FpOuterParse
			for {
				if !(pParse != 0) {
					break
				}
				(*TParse)(unsafe.Pointer(pParse)).FnErr = (*TParse)(unsafe.Pointer(pParse)).FnErr + 1
				(*TParse)(unsafe.Pointer(pParse)).Frc = int32(SQLITE_NOMEM)
				goto _1
			_1:
				;
				pParse = (*TParse)(unsafe.Pointer(pParse)).FpOuterParse
			}
		}
	}
	return uintptr(0)
}

var _aDateTimeFuncs = [10]TFuncDef{0: {FnArg: int16(-int32(1)), FfuncFlags: uint32(8398849), FpUserData: uintptr(unsafe.Pointer(&_sqlite3Config)), FzName: __ccgo_ts + 1332}, 1: {FnArg: int16(-int32(1)), FfuncFlags: uint32(8398849), FpUserData: uintptr(unsafe.Pointer(&_sqlite3Config)), FzName: __ccgo_ts + 1352}, 2: {FnArg: int16(-int32(1)), FfuncFlags: uint32(8398849), FpUserData: uintptr(unsafe.Pointer(&_sqlite3Config)), FzName: __ccgo_ts + 1545}, 3: {FnArg: int16(-int32(1)), FfuncFlags: uint32(8398849), FpUserData: uintptr(unsafe.Pointer(&_sqlite3Config)), FzName: __ccgo_ts + 1550}, 4: {FnArg: int16(-int32(1)), FfuncFlags: uint32(8398849), FpUserData: uintptr(unsafe.Pointer(&_sqlite3Config)), FzName: __ccgo_ts + 1555}, 5: {FnArg: int16(-int32(1)), FfuncFlags: uint32(8398849), FpUserData: uintptr(unsafe.Pointer(&_sqlite3Config)), FzName: __ccgo_ts + 1564}, 6: {FnArg: int16(2), FfuncFlags: uint32(8398849), FpUserData: uintptr(unsafe.Pointer(&_sqlite3Config)), FzName: __ccgo_ts + 1573}, 7: {FfuncFlags: uint32(8396801), FzName: __ccgo_ts + 1582}, 8: {FfuncFlags: uint32(8396801), FzName: __ccgo_ts + 1595}, 9: {FfuncFlags: uint32(8396801), FzName: __ccgo_ts + 1613}}

var _aSyscall = [29]Tunix_syscall{0: {FzName: __ccgo_ts + 3554}, 1: {FzName: __ccgo_ts + 3559}, 2: {FzName: __ccgo_ts + 3565}, 3: {FzName: __ccgo_ts + 3572}, 4: {FzName: __ccgo_ts + 3579}, 5: {FzName: __ccgo_ts + 3584}, 6: {FzName: __ccgo_ts + 3590}, 7: {FzName: __ccgo_ts + 3600}, 8: {FzName: __ccgo_ts + 3606}, 9: {FzName: __ccgo_ts + 3611}, 10: {FzName: __ccgo_ts + 3617}, 11: {FzName: __ccgo_ts + 3625}, 12: {FzName: __ccgo_ts + 3631}, 13: {FzName: __ccgo_ts + 3638}, 14: {FzName: __ccgo_ts + 3647}, 15: {FzName: __ccgo_ts + 3654}, 16: {FzName: __ccgo_ts + 3664}, 17: {FzName: __ccgo_ts + 3671}, 18: {FzName: __ccgo_ts + 3685}, 19: {FzName: __ccgo_ts + 3691}, 20: {FzName: __ccgo_ts + 3697}, 21: {FzName: __ccgo_ts + 3704}, 22: {FzName: __ccgo_ts + 3712}, 23: {FzName: __ccgo_ts + 3717}, 24: {FzName: __ccgo_ts + 3724}, 25: {FzName: __ccgo_ts + 3731}, 26: {FzName: __ccgo_ts + 3743}, 27: {FzName: __ccgo_ts + 3752}, 28: {FzName: __ccgo_ts + 3758}}

var _azName = [191]uintptr{0: __ccgo_ts + 1936, 1: __ccgo_ts + 1946, 2: __ccgo_ts + 1957, 3: __ccgo_ts + 1969, 4: __ccgo_ts + 1980, 5: __ccgo_ts + 1992, 6: __ccgo_ts + 1999, 7: __ccgo_ts + 2007, 8: __ccgo_ts + 2015, 9: __ccgo_ts + 2020, 10: __ccgo_ts + 2025, 11: __ccgo_ts + 2031, 12: __ccgo_ts + 2045, 13: __ccgo_ts + 2051, 14: __ccgo_ts + 2061, 15: __ccgo_ts + 2066, 16: __ccgo_ts + 2071, 17: __ccgo_ts + 2074, 18: __ccgo_ts + 2080, 19: __ccgo_ts + 2087, 20: __ccgo_ts + 2091, 21: __ccgo_ts + 2101, 22: __ccgo_ts + 2108, 23: __ccgo_ts + 2115, 24: __ccgo_ts + 2122, 25: __ccgo_ts + 2129, 26: __ccgo_ts + 2138, 27: __ccgo_ts + 2149, 28: __ccgo_ts + 2158, 29: __ccgo_ts + 2164, 30: __ccgo_ts + 2174, 31: __ccgo_ts + 2184, 32: __ccgo_ts + 2189, 33: __ccgo_ts + 2203, 34: __ccgo_ts + 2214, 35: __ccgo_ts + 2219, 36: __ccgo_ts + 2226, 37: __ccgo_ts + 2234, 38: __ccgo_ts + 2245, 39: __ccgo_ts + 2250, 40: __ccgo_ts + 2255, 41: __ccgo_ts + 2261, 42: __ccgo_ts + 2267, 43: __ccgo_ts + 2273, 44: __ccgo_ts + 2276, 45: __ccgo_ts + 2280, 46: __ccgo_ts + 2286, 47: __ccgo_ts + 2295, 48: __ccgo_ts + 2306, 49: __ccgo_ts + 2317, 50: __ccgo_ts + 2325, 51: __ccgo_ts + 2334, 52: __ccgo_ts + 2341, 53: __ccgo_ts + 2349, 54: __ccgo_ts + 2352, 55: __ccgo_ts + 2355, 56: __ccgo_ts + 2358, 57: __ccgo_ts + 2361, 58: __ccgo_ts + 2364, 59: __ccgo_ts + 2367, 60: __ccgo_ts + 2374, 61: __ccgo_ts + 2380, 62: __ccgo_ts + 2390, 63: __ccgo_ts + 2403, 64: __ccgo_ts + 2414, 65: __ccgo_ts + 2420, 66: __ccgo_ts + 2427, 67: __ccgo_ts + 2436, 68: __ccgo_ts + 2445, 69: __ccgo_ts + 2452, 70: __ccgo_ts + 2465, 71: __ccgo_ts + 2476, 72: __ccgo_ts + 2481, 73: __ccgo_ts + 2489, 74: __ccgo_ts + 2495, 75: __ccgo_ts + 2502, 76: __ccgo_ts + 2514, 77: __ccgo_ts + 2519, 78: __ccgo_ts + 2528, 79: __ccgo_ts + 2533, 80: __ccgo_ts + 2542, 81: __ccgo_ts + 2547, 82: __ccgo_ts + 2552, 83: __ccgo_ts + 2558, 84: __ccgo_ts + 2566, 85: __ccgo_ts + 2574, 86: __ccgo_ts + 2584, 87: __ccgo_ts + 2592, 88: __ccgo_ts + 2599, 89: __ccgo_ts + 2612, 90: __ccgo_ts + 2617, 91: __ccgo_ts + 2629, 92: __ccgo_ts + 2637, 93: __ccgo_ts + 2644, 94: __ccgo_ts + 2655, 95: __ccgo_ts + 2662, 96: __ccgo_ts + 2669, 97: __ccgo_ts + 2679, 98: __ccgo_ts + 2688, 99: __ccgo_ts + 2699, 100: __ccgo_ts + 2705, 101: __ccgo_ts + 2716, 102: __ccgo_ts + 2726, 103: __ccgo_ts + 2736, 104: __ccgo_ts + 2743, 105: __ccgo_ts + 2749, 106: __ccgo_ts + 2759, 107: __ccgo_ts + 2770, 108: __ccgo_ts + 2774, 109: __ccgo_ts + 2783, 110: __ccgo_ts + 2792, 111: __ccgo_ts + 2799, 112: __ccgo_ts + 2809, 113: __ccgo_ts + 2816, 114: __ccgo_ts + 2825, 115: __ccgo_ts + 2835, 116: __ccgo_ts + 2842, 117: __ccgo_ts + 2850, 118: __ccgo_ts + 2864, 119: __ccgo_ts + 2872, 120: __ccgo_ts + 2886, 121: __ccgo_ts + 2897, 122: __ccgo_ts + 2910, 123: __ccgo_ts + 2921, 124: __ccgo_ts + 2927, 125: __ccgo_ts + 2939, 126: __ccgo_ts + 2948, 127: __ccgo_ts + 2956, 128: __ccgo_ts + 2965, 129: __ccgo_ts + 2974, 130: __ccgo_ts + 2981, 131: __ccgo_ts + 2989, 132: __ccgo_ts + 2996, 133: __ccgo_ts + 3007, 134: __ccgo_ts + 3021, 135: __ccgo_ts + 3032, 136: __ccgo_ts + 3040, 137: __ccgo_ts + 3046, 138: __ccgo_ts + 3054, 139: __ccgo_ts + 3062, 140: __ccgo_ts + 3072, 141: __ccgo_ts + 3085, 142: __ccgo_ts + 3095, 143: __ccgo_ts + 3108, 144: __ccgo_ts + 3117, 145: __ccgo_ts + 3128, 146: __ccgo_ts + 3136, 147: __ccgo_ts + 3142, 148: __ccgo_ts + 3154, 149: __ccgo_ts + 3166, 150: __ccgo_ts + 3174, 151: __ccgo_ts + 3186, 152: __ccgo_ts + 3199, 153: __ccgo_ts + 3209, 154: __ccgo_ts + 3219, 155: __ccgo_ts + 3224, 156: __ccgo_ts + 3236, 157: __ccgo_ts + 3248, 158: __ccgo_ts + 3258, 159: __ccgo_ts + 3264, 160: __ccgo_ts + 3274, 161: __ccgo_ts + 3281, 162: __ccgo_ts + 3293, 163: __ccgo_ts + 3304, 164: __ccgo_ts + 3312, 165: __ccgo_ts + 3321, 166: __ccgo_ts + 3330, 167: __ccgo_ts + 3339, 168: __ccgo_ts + 3346, 169: __ccgo_ts + 3357, 170: __ccgo_ts + 3370, 171: __ccgo_ts + 3380, 172: __ccgo_ts + 3387, 173: __ccgo_ts + 3395, 174: __ccgo_ts + 3404, 175: __ccgo_ts + 3410, 176: __ccgo_ts + 3417, 177: __ccgo_ts + 3425, 178: __ccgo_ts + 3433, 179: __ccgo_ts + 3441, 180: __ccgo_ts + 3451, 181: __ccgo_ts + 3460, 182: __ccgo_ts + 3471, 183: __ccgo_ts + 3482, 184: __ccgo_ts + 3493, 185: __ccgo_ts + 3503, 186: __ccgo_ts + 3509, 187: __ccgo_ts + 3520, 188: __ccgo_ts + 3531, 189: __ccgo_ts + 3536, 190: __ccgo_ts + 3544}

func _unixLock(tls *libc.TLS, id uintptr, eFileLock int32) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var pFile, pInode uintptr
	var rc, tErrno, v1 int32
	var _ Tflock
	rc = SQLITE_OK
	pFile = id
	tErrno = 0
	if int32((*TunixFile)(unsafe.Pointer(pFile)).FeFileLock) >= eFileLock {
		return SQLITE_OK
	}
	pInode = (*TunixFile)(unsafe.Pointer(pFile)).FpInode
	Xsqlite3_mutex_enter(tls, (*TunixInodeInfo)(unsafe.Pointer(pInode)).FpLockMutex)
	if int32((*TunixFile)(unsafe.Pointer(pFile)).FeFileLock) != int32((*TunixInodeInfo)(unsafe.Pointer(pInode)).FeFileLock) && (int32((*TunixInodeInfo)(unsafe.Pointer(pInode)).FeFileLock) >= 3 || eFileLock > 1) {
		rc = int32(SQLITE_BUSY)
		goto end_lock
	}
	if eFileLock == 1 && (int32((*TunixInodeInfo)(unsafe.Pointer(pInode)).FeFileLock) == 1 || int32((*TunixInodeInfo)(unsafe.Pointer(pInode)).FeFileLock) == 2) {
		(*TunixFile)(unsafe.Pointer(pFile)).FeFileLock = uint8(SHARED_LOCK)
		(*TunixInodeInfo)(unsafe.Pointer(pInode)).FnShared = (*TunixInodeInfo)(unsafe.Pointer(pInode)).FnShared + 1
		(*TunixInodeInfo)(unsafe.Pointer(pInode)).FnLock = (*TunixInodeInfo)(unsafe.Pointer(pInode)).FnLock + 1
		goto end_lock
	}
	(*(*Tflock)(unsafe.Pointer(bp))).Fl_len = int64(1)
	(*(*Tflock)(unsafe.Pointer(bp))).Fl_whence = SEEK_SET
	if eFileLock == 1 || eFileLock == 4 && int32((*TunixFile)(unsafe.Pointer(pFile)).FeFileLock) == 2 {
		if eFileLock == 1 {
			v1 = int32(F_RDLCK)
		} else {
			v1 = int32(F_WRLCK)
		}
		(*(*Tflock)(unsafe.Pointer(bp))).Fl_type = int16(v1)
		(*(*Tflock)(unsafe.Pointer(bp))).Fl_start = int64(_sqlite3PendingByte)
		if _unixFileLock(tls, pFile, bp) != 0 {
			tErrno = *(*int32)(unsafe.Pointer(libc.X__error(tls)))
			rc = _sqliteErrorFromPosixError(tls, tErrno, int32(3850))
			if rc != 5 {
				_storeLastErrno(tls, pFile, tErrno)
			}
			goto end_lock
		} else {
			if eFileLock == 4 {
				(*TunixFile)(unsafe.Pointer(pFile)).FeFileLock = uint8(PENDING_LOCK)
				(*TunixInodeInfo)(unsafe.Pointer(pInode)).FeFileLock = uint8(PENDING_LOCK)
			}
		}
	}
	if eFileLock == 1 {
		(*(*Tflock)(unsafe.Pointer(bp))).Fl_start = int64(_sqlite3PendingByte + int32(2))
		(*(*Tflock)(unsafe.Pointer(bp))).Fl_len = int64(SHARED_SIZE)
		if _unixFileLock(tls, pFile, bp) != 0 {
			tErrno = *(*int32)(unsafe.Pointer(libc.X__error(tls)))
			rc = _sqliteErrorFromPosixError(tls, tErrno, int32(3850))
		}
		(*(*Tflock)(unsafe.Pointer(bp))).Fl_start = int64(_sqlite3PendingByte)
		(*(*Tflock)(unsafe.Pointer(bp))).Fl_len = int64(1)
		(*(*Tflock)(unsafe.Pointer(bp))).Fl_type = int16(F_UNLCK)
		if _unixFileLock(tls, pFile, bp) != 0 && rc == SQLITE_OK {
			tErrno = *(*int32)(unsafe.Pointer(libc.X__error(tls)))
			rc = int32(2058)
		}
		if rc != 0 {
			if rc != 5 {
				_storeLastErrno(tls, pFile, tErrno)
			}
			goto end_lock
		} else {
			(*TunixFile)(unsafe.Pointer(pFile)).FeFileLock = uint8(SHARED_LOCK)
			(*TunixInodeInfo)(unsafe.Pointer(pInode)).FnLock = (*TunixInodeInfo)(unsafe.Pointer(pInode)).FnLock + 1
			(*TunixInodeInfo)(unsafe.Pointer(pInode)).FnShared = int32(1)
			if (*TunixInodeInfo)(unsafe.Pointer(pInode)).FhLock == 0 {
				(*TunixInodeInfo)(unsafe.Pointer(pInode)).FhLock = (*TunixFile)(unsafe.Pointer(pFile)).Fh
				(*TunixInodeInfo)(unsafe.Pointer(pInode)).FbLockIsReadOnly = libc.BoolUint8(int32((*TunixFile)(unsafe.Pointer(pFile)).FctrlFlags)&2 != 0)
			}
		}
	} else {
		if eFileLock == 4 && (*TunixInodeInfo)(unsafe.Pointer(pInode)).FnShared > 1 {
			rc = int32(SQLITE_BUSY)
		} else {
			if _unixIsSharingShmNode(tls, pFile) != 0 {
				rc = int32(SQLITE_BUSY)
			} else {
				(*(*Tflock)(unsafe.Pointer(bp))).Fl_type = int16(F_WRLCK)
				if eFileLock == 2 {
					(*(*Tflock)(unsafe.Pointer(bp))).Fl_start = int64(_sqlite3PendingByte + int32(1))
					(*(*Tflock)(unsafe.Pointer(bp))).Fl_len = int64(1)
				} else {
					(*(*Tflock)(unsafe.Pointer(bp))).Fl_start = int64(_sqlite3PendingByte + int32(2))
					(*(*Tflock)(unsafe.Pointer(bp))).Fl_len = int64(SHARED_SIZE)
				}
				if _unixFileLock(tls, pFile, bp) != 0 {
					tErrno = *(*int32)(unsafe.Pointer(libc.X__error(tls)))
					rc = _sqliteErrorFromPosixError(tls, tErrno, int32(3850))
					if rc != 5 {
						_storeLastErrno(tls, pFile, tErrno)
					}
				}
			}
		}
	}
	if rc == SQLITE_OK {
		(*TunixFile)(unsafe.Pointer(pFile)).FeFileLock = uint8(eFileLock)
		(*TunixInodeInfo)(unsafe.Pointer(pInode)).FeFileLock = uint8(eFileLock)
	}
	goto end_lock
end_lock:
	;
	Xsqlite3_mutex_leave(tls, (*TunixInodeInfo)(unsafe.Pointer(pInode)).FpLockMutex)
	return rc
}

func Xsqlite3_config(tls *libc.TLS, op int32, va uintptr) (r int32) {
	var ap Tva_list
	var bOpenUri, rc int32
	var mxMmap, szMmap Tsqlite3_int64
	var pLogArg, pVal, xLog uintptr
	rc = SQLITE_OK
	if libc.AtomicLoadPInt32(uintptr(unsafe.Pointer(&_sqlite3Config))+340) != 0 {
		if op < 0 || op > 63 || uint64(1)<<op&_mAnytimeConfigOption == 0 {
			return _sqlite3MisuseError(tls, int32(189227))
		}
	}
	ap = va
	switch op {
	case int32(SQLITE_CONFIG_SINGLETHREAD):
		_sqlite3Config.FbCoreMutex = uint8(0)
		_sqlite3Config.FbFullMutex = uint8(0)
	case int32(SQLITE_CONFIG_MULTITHREAD):
		_sqlite3Config.FbCoreMutex = uint8(1)
		_sqlite3Config.FbFullMutex = uint8(0)
	case int32(SQLITE_CONFIG_SERIALIZED):
		_sqlite3Config.FbCoreMutex = uint8(1)
		_sqlite3Config.FbFullMutex = uint8(1)
	case int32(SQLITE_CONFIG_MUTEX):
		_sqlite3Config.Fmutex = *(*Tsqlite3_mutex_methods)(unsafe.Pointer(libc.VaUintptr(&ap)))
	case int32(SQLITE_CONFIG_GETMUTEX):
		*(*Tsqlite3_mutex_methods)(unsafe.Pointer(libc.VaUintptr(&ap))) = _sqlite3Config.Fmutex
	case int32(SQLITE_CONFIG_MALLOC):
		_sqlite3Config.Fm = *(*Tsqlite3_mem_methods)(unsafe.Pointer(libc.VaUintptr(&ap)))
	case int32(SQLITE_CONFIG_GETMALLOC):
		if _sqlite3Config.Fm.FxMalloc == 0 {
			_sqlite3MemSetDefault(tls)
		}
		*(*Tsqlite3_mem_methods)(unsafe.Pointer(libc.VaUintptr(&ap))) = _sqlite3Config.Fm
	case int32(SQLITE_CONFIG_MEMSTATUS):
		_sqlite3Config.FbMemstat = libc.VaInt32(&ap)
	case int32(SQLITE_CONFIG_SMALL_MALLOC):
		_sqlite3Config.FbSmallMalloc = libc.BoolUint8(libc.VaInt32(&ap) != 0)
	case int32(SQLITE_CONFIG_PAGECACHE):
		_sqlite3Config.FpPage = libc.VaUintptr(&ap)
		_sqlite3Config.FszPage = libc.VaInt32(&ap)
		_sqlite3Config.FnPage = libc.VaInt32(&ap)
	case int32(SQLITE_CONFIG_PCACHE_HDRSZ):
		*(*int32)(unsafe.Pointer(libc.VaUintptr(&ap))) = _sqlite3HeaderSizeBtree(tls) + _sqlite3HeaderSizePcache(tls) + _sqlite3HeaderSizePcache1(tls)
	case int32(SQLITE_CONFIG_PCACHE):
	case int32(SQLITE_CONFIG_GETPCACHE):
		rc = int32(SQLITE_ERROR)
	case int32(SQLITE_CONFIG_PCACHE2):
		_sqlite3Config.Fpcache2 = *(*Tsqlite3_pcache_methods2)(unsafe.Pointer(libc.VaUintptr(&ap)))
	case int32(SQLITE_CONFIG_GETPCACHE2):
		if _sqlite3Config.Fpcache2.FxInit == 0 {
			_sqlite3PCacheSetDefault(tls)
		}
		*(*Tsqlite3_pcache_methods2)(unsafe.Pointer(libc.VaUintptr(&ap))) = _sqlite3Config.Fpcache2
		break
		fallthrough
	case int32(SQLITE_CONFIG_LOOKASIDE):
		_sqlite3Config.FszLookaside = libc.VaInt32(&ap)
		_sqlite3Config.FnLookaside = libc.VaInt32(&ap)
		break
		fallthrough
	case int32(SQLITE_CONFIG_LOG):
		xLog = libc.VaUintptr(&ap)
		pLogArg = libc.VaUintptr(&ap)
		libc.AtomicStoreNUintptr(uintptr(unsafe.Pointer(&_sqlite3Config))+376, xLog, int32(0))
		libc.AtomicStoreNUintptr(uintptr(unsafe.Pointer(&_sqlite3Config))+384, pLogArg, int32(0))
		break
		fallthrough
	case int32(SQLITE_CONFIG_URI):
		bOpenUri = libc.VaInt32(&ap)
		libc.AtomicStoreNUint8(uintptr(unsafe.Pointer(&_sqlite3Config))+6, uint8(bOpenUri), int32(0))
	case int32(SQLITE_CONFIG_COVERING_INDEX_SCAN):
		_sqlite3Config.FbUseCis = uint8(libc.VaInt32(&ap))
	case int32(SQLITE_CONFIG_MMAP_SIZE):
		szMmap = libc.VaInt64(&ap)
		mxMmap = libc.VaInt64(&ap)
		if mxMmap < 0 || mxMmap > 2147418112 {
			mxMmap = int64(SQLITE_MAX_MMAP_SIZE)
		}
		if szMmap < 0 {
			szMmap = SQLITE_DEFAULT_MMAP_SIZE
		}
		if szMmap > mxMmap {
			szMmap = mxMmap
		}
		_sqlite3Config.FmxMmap = mxMmap
		_sqlite3Config.FszMmap = szMmap
	case int32(SQLITE_CONFIG_PMASZ):
		_sqlite3Config.FszPma = libc.VaUint32(&ap)
	case int32(SQLITE_CONFIG_STMTJRNL_SPILL):
		_sqlite3Config.FnStmtSpill = libc.VaInt32(&ap)
	case int32(SQLITE_CONFIG_MEMDB_MAXSIZE):
		_sqlite3Config.FmxMemdbSize = libc.VaInt64(&ap)
	case int32(SQLITE_CONFIG_ROWID_IN_VIEW):
		pVal = libc.VaUintptr(&ap)
		*(*int32)(unsafe.Pointer(pVal)) = 0
	default:
		rc = int32(SQLITE_ERROR)
		break
	}
	return rc
}

const PATH_MAX = 1024

func Xsqlite3_str_appendchar(tls *libc.TLS, p uintptr, N int32, c int8) {
	var v1 int32
	var v2 bool
	var v4 Tu32
	var v5 uintptr
	if v2 = int64((*Tsqlite3_str)(unsafe.Pointer(p)).FnChar)+int64(N) >= int64((*Tsqlite3_str)(unsafe.Pointer(p)).FnAlloc); v2 {
		v1 = _sqlite3StrAccumEnlarge(tls, p, int64(N))
		N = v1
	}
	if v2 && v1 <= 0 {
		return
	}
	for {
		v1 = N
		N = N - 1
		if !(v1 > 0) {
			break
		}
		v5 = p + 24
		v4 = *(*Tu32)(unsafe.Pointer(v5))
		*(*Tu32)(unsafe.Pointer(v5)) = *(*Tu32)(unsafe.Pointer(v5)) + 1
		*(*int8)(unsafe.Pointer((*Tsqlite3_str)(unsafe.Pointer(p)).FzText + uintptr(v4))) = c
	}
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

func _sqlite3StrAccumFinish(tls *libc.TLS, p unsafe.Pointer) (r uintptr) {
	if *(*uintptr)(unsafe.Add(p, 8)) != 0 {
		*(*int8)(unsafe.Pointer(*(*uintptr)(unsafe.Add(p, 8)) + uintptr(*(*Tu32)(unsafe.Add(p, 24))))) = 0
		if *(*Tu32)(unsafe.Add(p, 20)) > 0 && !(int32(*(*Tu8)(unsafe.Add(p, 29)))&int32(4) != int32(0)) {
			return _strAccumFinishRealloc(tls, p)
		}
	}
	return *(*uintptr)(unsafe.Add(p, 8))
}

func _sqlite3StrAppendchar64(tls *libc.TLS, p uintptr, N Ti64, c int8) {
	var v1 Ti64
	var v2 bool
	var v4 Tu32
	var v5 uintptr
	if v2 = int64((*Tsqlite3_str)(unsafe.Pointer(p)).FnChar)+N >= int64((*Tsqlite3_str)(unsafe.Pointer(p)).FnAlloc); v2 {
		v1 = int64(_sqlite3StrAccumEnlarge(tls, p, N))
		N = v1
	}
	if v2 && v1 <= 0 {
		return
	}
	for {
		v1 = N
		N = N - 1
		if !(v1 > 0) {
			break
		}
		v5 = p + 24
		v4 = *(*Tu32)(unsafe.Pointer(v5))
		*(*Tu32)(unsafe.Pointer(v5)) = *(*Tu32)(unsafe.Pointer(v5)) + 1
		*(*int8)(unsafe.Pointer((*Tsqlite3_str)(unsafe.Pointer(p)).FzText + uintptr(v4))) = c
	}
}

func _sqlite3VMPrintf(tls *libc.TLS, db uintptr, zFormat uintptr, ap Tva_list) (r uintptr) {
	bp := tls.Alloc(112)
	defer tls.Free(112)
	var z uintptr
	var _ TStrAccum
	var _ [70]int8
	_sqlite3StrAccumInit(tls, unsafe.Pointer(bp+72), db, bp, int32(70), *(*int32)(unsafe.Pointer(db + 136)))
	(*(*TStrAccum)(unsafe.Pointer(bp + 72))).FprintfFlags = uint8(SQLITE_PRINTF_INTERNAL)
	Xsqlite3_str_vappendf(tls, bp+72, zFormat, ap)
	z = _sqlite3StrAccumFinish(tls, unsafe.Pointer(bp+72))
	if int32((*(*TStrAccum)(unsafe.Pointer(bp + 72))).FaccError) == 7 {
		_sqlite3OomFault(tls, db)
	}
	return z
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

func _sqlite3AppendOneUtf8Character(tls *libc.TLS, zOut unsafe.Pointer, v Tu32) (r int32) {
	if v < 128 {
		*(*int8)(zOut) = int8(uint8(v & uint32(255)))
		return int32(1)
	}
	if v < 2048 {
		*(*int8)(zOut) = int8(int32(0xc0) + int32(uint8(v>>int32(6)&uint32(31))))
		*(*int8)(unsafe.Add(zOut, 1)) = int8(int32(0x80) + int32(uint8(v&uint32(63))))
		return int32(2)
	}
	if v < 65536 {
		*(*int8)(zOut) = int8(int32(0xe0) + int32(uint8(v>>int32(12)&uint32(15))))
		*(*int8)(unsafe.Add(zOut, 1)) = int8(int32(0x80) + int32(uint8(v>>int32(6)&uint32(63))))
		*(*int8)(unsafe.Add(zOut, 2)) = int8(int32(0x80) + int32(uint8(v&uint32(63))))
		return int32(3)
	}
	*(*int8)(zOut) = int8(int32(0xf0) + int32(uint8(v>>int32(18)&uint32(7))))
	*(*int8)(unsafe.Add(zOut, 1)) = int8(int32(0x80) + int32(uint8(v>>int32(12)&uint32(63))))
	*(*int8)(unsafe.Add(zOut, 2)) = int8(int32(0x80) + int32(uint8(v>>int32(6)&uint32(63))))
	*(*int8)(unsafe.Add(zOut, 3)) = int8(int32(0x80) + int32(uint8(v&uint32(63))))
	return int32(4)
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

func _sqlite3Dequote(tls *libc.TLS, z uintptr) {
	var i, j, v2 int32
	var quote int8
	if z == 0 {
		return
	}
	quote = *(*int8)(unsafe.Pointer(z))
	if !(int32(_sqlite3CtypeMap[uint8(quote)])&int32(128) != 0) {
		return
	}
	if int32(quote) == 91 {
		quote = int8(']')
	}
	i = int32(1)
	j = int32(0)
	for {
		if int32(*(*int8)(unsafe.Pointer(z + uintptr(i)))) == int32(quote) {
			if int32(*(*int8)(unsafe.Pointer(z + uintptr(i+1)))) == int32(quote) {
				v2 = j
				j = j + 1
				*(*int8)(unsafe.Pointer(z + uintptr(v2))) = quote
				i = i + 1
			} else {
				break
			}
		} else {
			v2 = j
			j = j + 1
			*(*int8)(unsafe.Pointer(z + uintptr(v2))) = *(*int8)(unsafe.Pointer(z + uintptr(i)))
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	*(*int8)(unsafe.Pointer(z + uintptr(j))) = 0
}

func _strHash(tls *libc.TLS, z uintptr) (r uint32) {
	var h uint32
	var v1 uintptr
	h = uint32(0)
	for *(*int8)(unsafe.Pointer(z)) != 0 {
		v1 = z
		z = z + 1
		h = h + uint32(int32(0xdf)&int32(uint8(*(*int8)(unsafe.Pointer(v1)))))
		h = h * 2654435761
	}
	return h
}

func _termIsEquivalence(tls *libc.TLS, pParse uintptr, pExpr uintptr, pSrc uintptr) (r int32) {
	var aff1, aff2 int8
	if !((*Tsqlite3)(unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb)).FdbOptFlags&uint32(128) == uint32(0)) {
		return 0
	}
	if int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) != 54 && int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) != 45 {
		return 0
	}
	if (*TExpr)(unsafe.Pointer(pExpr)).Fflags&uint32(513) != 0 {
		return 0
	}
	if int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 45 && (*TSrcList)(unsafe.Pointer(pSrc)).FnSrc >= 2 && int32((*(*TSrcItem)(unsafe.Pointer(pSrc + 8))).Ffg.Fjointype)&64 != 0 {
		return 0
	}
	aff1 = _sqlite3ExprAffinity(tls, (*TExpr)(unsafe.Pointer(pExpr)).FpLeft)
	aff2 = _sqlite3ExprAffinity(tls, (*TExpr)(unsafe.Pointer(pExpr)).FpRight)
	if int32(aff1) != int32(aff2) && (!(int32(aff1) >= int32(67)) || !(int32(aff2) >= int32(67))) {
		return 0
	}
	if !(_sqlite3ExprCollSeqMatch(tls, pParse, (*TExpr)(unsafe.Pointer(pExpr)).FpLeft, (*TExpr)(unsafe.Pointer(pExpr)).FpRight) != 0) {
		return 0
	}
	return int32(1)
}

type Tdev_t = int32

type Tflock = struct {
	Fl_start  Toff_t
	Fl_len    Toff_t
	Fl_pid    Tpid_t
	Fl_type   int16
	Fl_whence int16
}

const F_WRLCK = 3

type t__int32_t = int32

type t__int64_t = int64

type t__uint32_t = uint32

const F_RDLCK = 1

var _randomnessPid = int32(0)

func _sqlite3DefaultMutex(tls *libc.TLS) (r uintptr) {
	return _sqlite3NoopMutex(tls)
}

type Tblksize_t = int32

func _sqlite3Get4byte(tls *libc.TLS, p unsafe.Pointer) (r Tu32) {
	return uint32(*(*Tu8)(p))<<24 | uint32(int32(*(*Tu8)(unsafe.Add(p, 1)))<<int32(16)) | uint32(int32(*(*Tu8)(unsafe.Add(p, 2)))<<int32(8)) | uint32(*(*Tu8)(unsafe.Add(p, 3)))
}

func _geopolyRegularFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var n Ti64
	var p uintptr
	var r, rAngle, x, y float64
	var _ int32
	x = Xsqlite3_value_double(tls, *(*uintptr)(unsafe.Pointer(argv)))
	y = Xsqlite3_value_double(tls, *(*uintptr)(unsafe.Pointer(argv + 1*8)))
	r = Xsqlite3_value_double(tls, *(*uintptr)(unsafe.Pointer(argv + 2*8)))
	n = Xsqlite3_value_int64(tls, *(*uintptr)(unsafe.Pointer(argv + 3*8)))
	_ = argc
	if n < 3 || r <= float64(0) || r >= float64(1e+300) {
		return
	}
	if n > 1000 {
		n = int64(1000)
	}
	p = Xsqlite3_malloc64(tls, uint64(40)+uint64((n-1)*2)*4)
	if p == 0 {
		Xsqlite3_result_error_nomem(tls, context)
		return
	}
	*(*int32)(unsafe.Pointer(bp)) = int32(1)
	*(*uint8)(unsafe.Pointer(p + 4)) = *(*uint8)(unsafe.Pointer(bp))
	*(*uint8)(unsafe.Pointer(p + 4 + 1)) = uint8(0)
	*(*uint8)(unsafe.Pointer(p + 4 + 2)) = uint8(n >> int32(8) & 255)
	*(*uint8)(unsafe.Pointer(p + 4 + 3)) = uint8(n & 255)
	*(*int32)(unsafe.Pointer(bp)) = 0
	for {
		if !(int64(*(*int32)(unsafe.Pointer(bp))) < n) {
			break
		}
		rAngle = float64(float64(libc.Float64FromFloat64(2)*libc.Float64FromFloat64(3.141592653589793))*float64(*(*int32)(unsafe.Pointer(bp)))) / float64(n)
		*(*TGeoCoord)(unsafe.Pointer(p + 8 + uintptr(*(*int32)(unsafe.Pointer(bp))*2)*4)) = float32(x - float64(r*_geopolySine(tls, rAngle-float64(libc.Float64FromFloat64(0.5)*libc.Float64FromFloat64(3.141592653589793)))))
		*(*TGeoCoord)(unsafe.Pointer(p + 8 + uintptr(*(*int32)(unsafe.Pointer(bp))*2+1)*4)) = float32(y + float64(r*_geopolySine(tls, rAngle)))
		goto _1
	_1:
		;
		*(*int32)(unsafe.Pointer(bp)) = *(*int32)(unsafe.Pointer(bp)) + 1
	}
	Xsqlite3_result_blob(tls, context, p+4, int32(int64(4)+int64(8)*n), uintptr(18446744073709551615))
	Xsqlite3_free(tls, p)
}

func _agginfoPersistExprCb(tls *libc.TLS, pWalker uintptr, pExpr uintptr) (r int32) {
	var db, pAggInfo, pParse uintptr
	var iAgg int32
	if !((*TExpr)(unsafe.Pointer(pExpr)).Fflags&uint32(81920) != uint32(0)) && (*TExpr)(unsafe.Pointer(pExpr)).FpAggInfo != 0 {
		pAggInfo = (*TExpr)(unsafe.Pointer(pExpr)).FpAggInfo
		iAgg = int32((*TExpr)(unsafe.Pointer(pExpr)).FiAgg)
		pParse = (*TWalker)(unsafe.Pointer(pWalker)).FpParse
		db = (*TParse)(unsafe.Pointer(pParse)).Fdb
		if int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) != 169 {
			if iAgg < (*TAggInfo)(unsafe.Pointer(pAggInfo)).FnColumn && (*(*TAggInfo_col)(unsafe.Pointer((*TAggInfo)(unsafe.Pointer(pAggInfo)).FaCol + uintptr(iAgg)*32))).FpCExpr == pExpr {
				pExpr = _sqlite3ExprDup(tls, db, pExpr, 0)
				if pExpr != 0 && !(_sqlite3ExprDeferredDelete(tls, pParse, pExpr) != 0) {
					(*(*TAggInfo_col)(unsafe.Pointer((*TAggInfo)(unsafe.Pointer(pAggInfo)).FaCol + uintptr(iAgg)*32))).FpCExpr = pExpr
				}
			}
		} else {
			if iAgg < (*TAggInfo)(unsafe.Pointer(pAggInfo)).FnFunc && (*(*TAggInfo_func)(unsafe.Pointer((*TAggInfo)(unsafe.Pointer(pAggInfo)).FaFunc + uintptr(iAgg)*32))).FpFExpr == pExpr {
				pExpr = _sqlite3ExprDup(tls, db, pExpr, 0)
				if pExpr != 0 && !(_sqlite3ExprDeferredDelete(tls, pParse, pExpr) != 0) {
					(*(*TAggInfo_func)(unsafe.Pointer((*TAggInfo)(unsafe.Pointer(pAggInfo)).FaFunc + uintptr(iAgg)*32))).FpFExpr = pExpr
				}
			}
		}
	}
	return WRC_Continue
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

func _sqlite3AlterFunctions(tls *libc.TLS) {
	_sqlite3InsertBuiltinFuncs(tls, uintptr(unsafe.Pointer(&_aAlterTableFuncs)), int32(uint64(648)/uint64(72)))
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

func _sqlite3ExprSkipCollateAndLikely(tls *libc.TLS, pExpr uintptr) (r uintptr) {
	for pExpr != 0 && (*TExpr)(unsafe.Pointer(pExpr)).Fflags&uint32(532480) != 0 {
		if (*TExpr)(unsafe.Pointer(pExpr)).Fflags&uint32(524288) != 0 {
			pExpr = (*(*TExprList_item)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pExpr + 32)) + 8))).FpExpr
		} else {
			if int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 114 {
				pExpr = (*TExpr)(unsafe.Pointer(pExpr)).FpLeft
			} else {
				break
			}
		}
	}
	return pExpr
}

func _sqlite3GetTempReg(tls *libc.TLS, pParse uintptr) (r int32) {
	var v1 int32
	var v2 uintptr
	var v3 Tu8
	if int32((*TParse)(unsafe.Pointer(pParse)).FnTempReg) == 0 {
		v2 = pParse + 60
		*(*int32)(unsafe.Pointer(v2)) = *(*int32)(unsafe.Pointer(v2)) + 1
		v1 = *(*int32)(unsafe.Pointer(v2))
		return v1
	}
	v2 = pParse + 31
	*(*Tu8)(unsafe.Pointer(v2)) = *(*Tu8)(unsafe.Pointer(v2)) - 1
	v3 = *(*Tu8)(unsafe.Pointer(v2))
	return *(*int32)(unsafe.Pointer(pParse + 176 + uintptr(v3)*4))
}

func _sqlite3HeaderSizeBtree(tls *libc.TLS) (r int32) {
	return int32(136)
}

func _sqlite3HeaderSizePcache(tls *libc.TLS) (r int32) {
	return int32(80)
}

func _sqlite3HeaderSizePcache1(tls *libc.TLS) (r int32) {
	return int32(56)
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

func _sqlite3MemdbInit(tls *libc.TLS) (r int32) {
	var pLower uintptr
	var sz uint32
	pLower = Xsqlite3_vfs_find(tls, uintptr(0))
	if pLower == 0 {
		return int32(SQLITE_ERROR)
	}
	sz = uint32((*Tsqlite3_vfs)(unsafe.Pointer(pLower)).FszOsFile)
	_memdb_vfs.FpAppData = pLower
	if uint64(sz) < 24 {
		sz = uint32(24)
	}
	_memdb_vfs.FszOsFile = int32(sz)
	return Xsqlite3_vfs_register(tls, uintptr(unsafe.Pointer(&_memdb_vfs)), 0)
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

func _sqlite3RecordErrorOffsetOfExpr(tls *libc.TLS, db uintptr, pExpr uintptr) {
	for pExpr != 0 {
		if (*TExpr)(unsafe.Pointer(pExpr)).Fflags&uint32(81920) != 0 {
			return
		}
		if (*TExpr)(unsafe.Pointer(pExpr)).Fflags&uint32(3) != 0 || *(*int32)(unsafe.Pointer(pExpr + 52)) <= 0 {
			pExpr = (*TExpr)(unsafe.Pointer(pExpr)).FpLeft
		} else {
			break
		}
	}
	if pExpr == 0 {
		return
	}
	if (*TExpr)(unsafe.Pointer(pExpr)).Fflags&uint32(1073741824) != 0 {
		return
	}
	(*Tsqlite3)(unsafe.Pointer(db)).FerrByteOffset = *(*int32)(unsafe.Pointer(pExpr + 52))
}

func _sqlite3RegisterBuiltinFunctions(tls *libc.TLS) {
	_sqlite3AlterFunctions(tls)
	_sqlite3WindowFunctions(tls)
	_sqlite3RegisterDateTimeFunctions(tls)
	_sqlite3RegisterJsonFunctions(tls)
	_sqlite3InsertBuiltinFuncs(tls, uintptr(unsafe.Pointer(&_aBuiltinFunc)), int32(uint64(7632)/uint64(72)))
}

func _sqlite3RegisterDateTimeFunctions(tls *libc.TLS) {
	_sqlite3InsertBuiltinFuncs(tls, uintptr(unsafe.Pointer(&_aDateTimeFuncs)), int32(uint64(720)/uint64(72)))
}

func _sqlite3RegisterJsonFunctions(tls *libc.TLS) {
	_sqlite3InsertBuiltinFuncs(tls, uintptr(unsafe.Pointer(&_aJsonFunc)), int32(uint64(2592)/uint64(72)))
}

func _sqlite3ReleaseTempReg(tls *libc.TLS, pParse uintptr, iReg int32) {
	var v1 Tu8
	var v2 uintptr
	if iReg != 0 {
		if int32((*TParse)(unsafe.Pointer(pParse)).FnTempReg) < int32(uint64(32)/uint64(4)) {
			v2 = pParse + 31
			v1 = *(*Tu8)(unsafe.Pointer(v2))
			*(*Tu8)(unsafe.Pointer(v2)) = *(*Tu8)(unsafe.Pointer(v2)) + 1
			*(*int32)(unsafe.Pointer(pParse + 176 + uintptr(v1)*4)) = iReg
		}
	}
}

func _sqlite3StrAccumInit(tls *libc.TLS, p unsafe.Pointer, db uintptr, zBase uintptr, n int32, mx int32) {
	*(*uintptr)(unsafe.Add(p, 8)) = zBase
	*(*uintptr)(p) = db
	*(*Tu32)(unsafe.Add(p, 16)) = uint32(n)
	*(*Tu32)(unsafe.Add(p, 20)) = uint32(mx)
	*(*Tu32)(unsafe.Add(p, 24)) = uint32(0)
	*(*Tu8)(unsafe.Add(p, 28)) = uint8(0)
	*(*Tu8)(unsafe.Add(p, 29)) = uint8(0)
}

func _sqlite3StrAccumSetError(tls *libc.TLS, p unsafe.Pointer, eError Tu8) {
	*(*Tu8)(unsafe.Add(p, 28)) = eError
	if *(*Tu32)(unsafe.Add(p, 20)) != 0 {
		_sqlite3_str_reset__ccgo_gp(tls, p)
	}
	if int32(eError) == 18 {
		_sqlite3ErrorToParser(tls, *(*uintptr)(p), int32(eError))
	}
}

func _sqlite3Strlen30(tls *libc.TLS, z uintptr) (r int32) {
	if z == 0 {
		return 0
	}
	return int32(0x3fffffff) & int32(libc.Xstrlen(tls, z))
}

func _sqlite3VdbeMemMakeWriteable(tls *libc.TLS, pMem uintptr) (r int32) {
	var rc, v1 int32
	var v2 uintptr
	if int32((*TMem)(unsafe.Pointer(pMem)).Fflags)&int32(18) != 0 {
		if int32((*TMem)(unsafe.Pointer(pMem)).Fflags)&1024 != 0 {
			v1 = _sqlite3VdbeMemExpandBlob(tls, pMem)
		} else {
			v1 = 0
		}
		if v1 != 0 {
			return int32(SQLITE_NOMEM)
		}
		if (*TMem)(unsafe.Pointer(pMem)).FszMalloc == 0 || (*TMem)(unsafe.Pointer(pMem)).Fz != (*TMem)(unsafe.Pointer(pMem)).FzMalloc {
			rc = _vdbeMemAddTerminator(tls, pMem)
			if rc != 0 {
				return rc
			}
		}
	}
	v2 = pMem + 20
	*(*Tu16)(unsafe.Pointer(v2)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v2))) & int32(-16385))
	return SQLITE_OK
}

func _sqlite3VdbeMemStringify(tls *libc.TLS, pMem uintptr, enc Tu8, bForce Tu8) (r int32) {
	var nByte int32
	var v1 uintptr
	nByte = int32(32)
	if _sqlite3VdbeMemClearAndResize(tls, pMem, nByte) != 0 {
		(*TMem)(unsafe.Pointer(pMem)).Fenc = uint8(0)
		return int32(SQLITE_NOMEM)
	}
	_vdbeMemRenderNum(tls, nByte, (*TMem)(unsafe.Pointer(pMem)).Fz, pMem)
	(*TMem)(unsafe.Pointer(pMem)).Fenc = uint8(SQLITE_UTF8)
	v1 = pMem + 20
	*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) | int32(514))
	if bForce != 0 {
		v1 = pMem + 20
		*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) & int32(-45))
	}
	_sqlite3VdbeChangeEncoding(tls, pMem, int32(enc))
	return SQLITE_OK
}

func _sqlite3VdbeMemTranslate(tls *libc.TLS, pMem uintptr, desiredEnc Tu8) (r int32) {
	var c uint32
	var c2, c21, rc int32
	var len1 Tsqlite3_int64
	var temp Tu8
	var z, zIn, zOut, zTerm, v1, v2 uintptr
	if int32((*TMem)(unsafe.Pointer(pMem)).Fenc) != 1 && int32(desiredEnc) != 1 {
		rc = _sqlite3VdbeMemMakeWriteable(tls, pMem)
		if rc != SQLITE_OK {
			return int32(SQLITE_NOMEM)
		}
		zIn = (*TMem)(unsafe.Pointer(pMem)).Fz
		zTerm = zIn + uintptr((*TMem)(unsafe.Pointer(pMem)).Fn&int32(-2))
		for zIn < zTerm {
			temp = *(*uint8)(unsafe.Pointer(zIn))
			*(*uint8)(unsafe.Pointer(zIn)) = *(*uint8)(unsafe.Pointer(zIn + uintptr(1)))
			zIn = zIn + 1
			v1 = zIn
			zIn = zIn + 1
			*(*uint8)(unsafe.Pointer(v1)) = temp
		}
		(*TMem)(unsafe.Pointer(pMem)).Fenc = desiredEnc
		goto translate_out
	}
	if int32(desiredEnc) == 1 {
		*(*int32)(unsafe.Pointer(pMem + 16)) &= int32(-2)
		len1 = int64(2)*int64((*TMem)(unsafe.Pointer(pMem)).Fn) + 1
	} else {
		len1 = int64(2)*int64((*TMem)(unsafe.Pointer(pMem)).Fn) + 2
	}
	zIn = (*TMem)(unsafe.Pointer(pMem)).Fz
	zTerm = zIn + uintptr((*TMem)(unsafe.Pointer(pMem)).Fn)
	zOut = _sqlite3DbMallocRaw(tls, (*TMem)(unsafe.Pointer(pMem)).Fdb, uint64(len1))
	if !(zOut != 0) {
		return int32(SQLITE_NOMEM)
	}
	z = zOut
	if int32((*TMem)(unsafe.Pointer(pMem)).Fenc) == 1 {
		if int32(desiredEnc) == 2 {
			for zIn < zTerm {
				v1 = zIn
				zIn = zIn + 1
				c = uint32(*(*uint8)(unsafe.Pointer(v1)))
				if c >= 192 {
					c = uint32(_sqlite3Utf8Trans1[c-192])
					for zIn < zTerm && int32(*(*uint8)(unsafe.Pointer(zIn)))&192 == 128 {
						v1 = zIn
						zIn = zIn + 1
						c = c<<6 + uint32(int32(63)&int32(*(*uint8)(unsafe.Pointer(v1))))
					}
					if c < 128 || c&4294965248 == 55296 {
						c = uint32(0xFFFD)
					}
				}
				if c <= 65535 {
					v1 = z
					z = z + 1
					*(*uint8)(unsafe.Pointer(v1)) = uint8(c & uint32(255))
					v1 = z
					z = z + 1
					*(*uint8)(unsafe.Pointer(v1)) = uint8(c >> int32(8) & uint32(255))
				} else {
					v1 = z
					z = z + 1
					*(*uint8)(unsafe.Pointer(v1)) = uint8(c>>int32(10)&uint32(63) + (c-uint32(65536))>>int32(10)&uint32(192))
					v1 = z
					z = z + 1
					*(*uint8)(unsafe.Pointer(v1)) = uint8(uint32(216) + (c-uint32(65536))>>int32(18)&uint32(3))
					v1 = z
					z = z + 1
					*(*uint8)(unsafe.Pointer(v1)) = uint8(c & uint32(255))
					v1 = z
					z = z + 1
					*(*uint8)(unsafe.Pointer(v1)) = uint8(uint32(220) + c>>int32(8)&uint32(3))
				}
			}
		} else {
			for zIn < zTerm {
				v1 = zIn
				zIn = zIn + 1
				c = uint32(*(*uint8)(unsafe.Pointer(v1)))
				if c >= 192 {
					c = uint32(_sqlite3Utf8Trans1[c-192])
					for zIn < zTerm && int32(*(*uint8)(unsafe.Pointer(zIn)))&192 == 128 {
						v1 = zIn
						zIn = zIn + 1
						c = c<<6 + uint32(int32(63)&int32(*(*uint8)(unsafe.Pointer(v1))))
					}
					if c < 128 || c&4294965248 == 55296 {
						c = uint32(0xFFFD)
					}
				}
				if c <= 65535 {
					v1 = z
					z = z + 1
					*(*uint8)(unsafe.Pointer(v1)) = uint8(c >> int32(8) & uint32(255))
					v1 = z
					z = z + 1
					*(*uint8)(unsafe.Pointer(v1)) = uint8(c & uint32(255))
				} else {
					v1 = z
					z = z + 1
					*(*uint8)(unsafe.Pointer(v1)) = uint8(uint32(216) + (c-uint32(65536))>>int32(18)&uint32(3))
					v1 = z
					z = z + 1
					*(*uint8)(unsafe.Pointer(v1)) = uint8(c>>int32(10)&uint32(63) + (c-uint32(65536))>>int32(10)&uint32(192))
					v1 = z
					z = z + 1
					*(*uint8)(unsafe.Pointer(v1)) = uint8(uint32(220) + c>>int32(8)&uint32(3))
					v1 = z
					z = z + 1
					*(*uint8)(unsafe.Pointer(v1)) = uint8(c & uint32(255))
				}
			}
		}
		(*TMem)(unsafe.Pointer(pMem)).Fn = int32(int64(z) - int64(zOut))
		v1 = z
		z = z + 1
		*(*uint8)(unsafe.Pointer(v1)) = uint8(0)
	} else {
		if int32((*TMem)(unsafe.Pointer(pMem)).Fenc) == 2 {
			for zIn < zTerm {
				v1 = zIn
				zIn = zIn + 1
				c = uint32(*(*uint8)(unsafe.Pointer(v1)))
				v1 = zIn
				zIn = zIn + 1
				c = c + uint32(int32(*(*uint8)(unsafe.Pointer(v1)))<<8)
				if c >= 55296 && c < 57344 {
					if zIn < zTerm {
						v1 = zIn
						zIn = zIn + 1
						c2 = int32(*(*uint8)(unsafe.Pointer(v1)))
						v2 = zIn
						zIn = zIn + 1
						c2 = c2 + int32(*(*uint8)(unsafe.Pointer(v2)))<<8
						c = uint32(c2&int32(1023)) + c&63<<10 + (c&960+64)<<10
					}
				}
				if c < 128 {
					v1 = z
					z = z + 1
					*(*uint8)(unsafe.Pointer(v1)) = uint8(c & uint32(255))
				} else {
					if c < 2048 {
						v1 = z
						z = z + 1
						*(*uint8)(unsafe.Pointer(v1)) = uint8(int32(0xC0) + int32(uint8(c>>int32(6)&uint32(31))))
						v1 = z
						z = z + 1
						*(*uint8)(unsafe.Pointer(v1)) = uint8(int32(0x80) + int32(uint8(c&uint32(63))))
					} else {
						if c < 65536 {
							v1 = z
							z = z + 1
							*(*uint8)(unsafe.Pointer(v1)) = uint8(int32(0xE0) + int32(uint8(c>>int32(12)&uint32(15))))
							v1 = z
							z = z + 1
							*(*uint8)(unsafe.Pointer(v1)) = uint8(int32(0x80) + int32(uint8(c>>int32(6)&uint32(63))))
							v1 = z
							z = z + 1
							*(*uint8)(unsafe.Pointer(v1)) = uint8(int32(0x80) + int32(uint8(c&uint32(63))))
						} else {
							v1 = z
							z = z + 1
							*(*uint8)(unsafe.Pointer(v1)) = uint8(int32(0xF0) + int32(uint8(c>>int32(18)&uint32(7))))
							v1 = z
							z = z + 1
							*(*uint8)(unsafe.Pointer(v1)) = uint8(int32(0x80) + int32(uint8(c>>int32(12)&uint32(63))))
							v1 = z
							z = z + 1
							*(*uint8)(unsafe.Pointer(v1)) = uint8(int32(0x80) + int32(uint8(c>>int32(6)&uint32(63))))
							v1 = z
							z = z + 1
							*(*uint8)(unsafe.Pointer(v1)) = uint8(int32(0x80) + int32(uint8(c&uint32(63))))
						}
					}
				}
			}
		} else {
			for zIn < zTerm {
				v1 = zIn
				zIn = zIn + 1
				c = uint32(int32(*(*uint8)(unsafe.Pointer(v1))) << 8)
				v1 = zIn
				zIn = zIn + 1
				c = c + uint32(*(*uint8)(unsafe.Pointer(v1)))
				if c >= 55296 && c < 57344 {
					if zIn < zTerm {
						v1 = zIn
						zIn = zIn + 1
						c21 = int32(*(*uint8)(unsafe.Pointer(v1))) << 8
						v2 = zIn
						zIn = zIn + 1
						c21 = c21 + int32(*(*uint8)(unsafe.Pointer(v2)))
						c = uint32(c21&int32(1023)) + c&63<<10 + (c&960+64)<<10
					}
				}
				if c < 128 {
					v1 = z
					z = z + 1
					*(*uint8)(unsafe.Pointer(v1)) = uint8(c & uint32(255))
				} else {
					if c < 2048 {
						v1 = z
						z = z + 1
						*(*uint8)(unsafe.Pointer(v1)) = uint8(int32(0xC0) + int32(uint8(c>>int32(6)&uint32(31))))
						v1 = z
						z = z + 1
						*(*uint8)(unsafe.Pointer(v1)) = uint8(int32(0x80) + int32(uint8(c&uint32(63))))
					} else {
						if c < 65536 {
							v1 = z
							z = z + 1
							*(*uint8)(unsafe.Pointer(v1)) = uint8(int32(0xE0) + int32(uint8(c>>int32(12)&uint32(15))))
							v1 = z
							z = z + 1
							*(*uint8)(unsafe.Pointer(v1)) = uint8(int32(0x80) + int32(uint8(c>>int32(6)&uint32(63))))
							v1 = z
							z = z + 1
							*(*uint8)(unsafe.Pointer(v1)) = uint8(int32(0x80) + int32(uint8(c&uint32(63))))
						} else {
							v1 = z
							z = z + 1
							*(*uint8)(unsafe.Pointer(v1)) = uint8(int32(0xF0) + int32(uint8(c>>int32(18)&uint32(7))))
							v1 = z
							z = z + 1
							*(*uint8)(unsafe.Pointer(v1)) = uint8(int32(0x80) + int32(uint8(c>>int32(12)&uint32(63))))
							v1 = z
							z = z + 1
							*(*uint8)(unsafe.Pointer(v1)) = uint8(int32(0x80) + int32(uint8(c>>int32(6)&uint32(63))))
							v1 = z
							z = z + 1
							*(*uint8)(unsafe.Pointer(v1)) = uint8(int32(0x80) + int32(uint8(c&uint32(63))))
						}
					}
				}
			}
		}
		(*TMem)(unsafe.Pointer(pMem)).Fn = int32(int64(z) - int64(zOut))
	}
	*(*uint8)(unsafe.Pointer(z)) = uint8(0)
	c = uint32(int32(514) | int32((*TMem)(unsafe.Pointer(pMem)).Fflags)&int32(2111))
	_sqlite3VdbeMemRelease(tls, pMem)
	(*TMem)(unsafe.Pointer(pMem)).Fflags = uint16(c)
	(*TMem)(unsafe.Pointer(pMem)).Fenc = desiredEnc
	(*TMem)(unsafe.Pointer(pMem)).Fz = zOut
	(*TMem)(unsafe.Pointer(pMem)).FzMalloc = (*TMem)(unsafe.Pointer(pMem)).Fz
	(*TMem)(unsafe.Pointer(pMem)).FszMalloc = _sqlite3DbMallocSize(tls, unsafe.Pointer((*TMem)(unsafe.Pointer(pMem)).Fdb), (*TMem)(unsafe.Pointer(pMem)).Fz)
	goto translate_out
translate_out:
	;
	return SQLITE_OK
	return r
}

func _sqlite3WhereExprUsageFull(tls *libc.TLS, pMaskSet uintptr, p uintptr) (r TBitmask) {
	var mask TBitmask
	var v1 uint64
	if int32((*TExpr)(unsafe.Pointer(p)).Fop) == 179 {
		v1 = _sqlite3WhereGetMask(tls, pMaskSet, (*TExpr)(unsafe.Pointer(p)).FiTable)
	} else {
		v1 = uint64(0)
	}
	mask = v1
	if (*TExpr)(unsafe.Pointer(p)).FpLeft != 0 {
		mask = mask | _sqlite3WhereExprUsageNN(tls, pMaskSet, (*TExpr)(unsafe.Pointer(p)).FpLeft)
	}
	if (*TExpr)(unsafe.Pointer(p)).FpRight != 0 {
		mask = mask | _sqlite3WhereExprUsageNN(tls, pMaskSet, (*TExpr)(unsafe.Pointer(p)).FpRight)
	} else {
		if (*TExpr)(unsafe.Pointer(p)).Fflags&4096 != 0 {
			if (*TExpr)(unsafe.Pointer(p)).Fflags&uint32(64) != 0 {
				(*TWhereMaskSet)(unsafe.Pointer(pMaskSet)).FbVarSelect = int32(1)
			}
			mask = mask | _exprSelectUsage(tls, pMaskSet, *(*uintptr)(unsafe.Pointer(p + 32)))
		} else {
			if *(*uintptr)(unsafe.Pointer(p + 32)) != 0 {
				mask = mask | _sqlite3WhereExprListUsage(tls, pMaskSet, *(*uintptr)(unsafe.Pointer(p + 32)))
			}
		}
	}
	if (int32((*TExpr)(unsafe.Pointer(p)).Fop) == 172 || int32((*TExpr)(unsafe.Pointer(p)).Fop) == 169) && (*TExpr)(unsafe.Pointer(p)).Fflags&16777216 != 0 {
		mask = mask | _sqlite3WhereExprListUsage(tls, pMaskSet, (*TWindow)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(p + 64)))).FpPartition)
		mask = mask | _sqlite3WhereExprListUsage(tls, pMaskSet, (*TWindow)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(p + 64)))).FpOrderBy)
		mask = mask | _sqlite3WhereExprUsage(tls, pMaskSet, (*TWindow)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(p + 64)))).FpFilter)
	}
	return mask
}

func _sqlite3WindowFunctions(tls *libc.TLS) {
	_sqlite3InsertBuiltinFuncs(tls, uintptr(unsafe.Pointer(&_aWindowFuncs)), int32(uint64(1080)/uint64(72)))
}

func _sqlite3_str_reset__ccgo_gp(tls *libc.TLS, p unsafe.Pointer) {
	var v1 unsafe.Pointer
	if int32(*(*Tu8)(unsafe.Add(p, 29)))&4 != 0 {
		_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(*(*uintptr)(p)), *(*uintptr)(unsafe.Add(p, 8)))
		v1 = unsafe.Add(p, 29)
		*(*Tu8)(v1) = Tu8(int32(*(*Tu8)(v1)) & int32(-5))
	} else {
		if uintptr(p) == uintptr(unsafe.Pointer(&_sqlite3OomStr)) {
			return
		}
	}
	*(*Tu32)(unsafe.Add(p, 16)) = uint32(0)
	*(*Tu32)(unsafe.Add(p, 24)) = uint32(0)
	*(*uintptr)(unsafe.Add(p, 8)) = uintptr(0)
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

func _updateAccumulator(tls *libc.TLS, pParse uintptr, regAcc int32, pAggInfo uintptr, eDistinctType int32) {
	var addrHitTest, addrNext, i, j, jj, kk, nArg, regAgg, regAggSz, regBase, regDistinct, regHit, v2 int32
	var pC, pColl, pF, pFilter, pItem, pList, pOBList, v, v3 uintptr
	v = (*TParse)(unsafe.Pointer(pParse)).FpVdbe
	regHit = 0
	addrHitTest = 0
	if (*TParse)(unsafe.Pointer(pParse)).FnErr != 0 {
		return
	}
	(*TAggInfo)(unsafe.Pointer(pAggInfo)).FdirectMode = uint8(1)
	i = 0
	pF = (*TAggInfo)(unsafe.Pointer(pAggInfo)).FaFunc
	for {
		if !(i < (*TAggInfo)(unsafe.Pointer(pAggInfo)).FnFunc) {
			break
		}
		addrNext = 0
		regAggSz = 0
		regDistinct = 0
		pList = *(*uintptr)(unsafe.Pointer((*TAggInfo_func)(unsafe.Pointer(pF)).FpFExpr + 32))
		if (*TExpr)(unsafe.Pointer((*TAggInfo_func)(unsafe.Pointer(pF)).FpFExpr)).Fflags&uint32(16777216) != 0 {
			pFilter = (*TWindow)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer((*TAggInfo_func)(unsafe.Pointer(pF)).FpFExpr + 64)))).FpFilter
			if (*TAggInfo)(unsafe.Pointer(pAggInfo)).FnAccumulator != 0 && (*TFuncDef)(unsafe.Pointer((*TAggInfo_func)(unsafe.Pointer(pF)).FpFunc)).FfuncFlags&32 != 0 && regAcc != 0 {
				if regHit == 0 {
					v3 = pParse + 60
					*(*int32)(unsafe.Pointer(v3)) = *(*int32)(unsafe.Pointer(v3)) + 1
					v2 = *(*int32)(unsafe.Pointer(v3))
					regHit = v2
				}
				_sqlite3VdbeAddOp2(tls, v, int32(OP_Copy), regAcc, regHit)
			}
			addrNext = _sqlite3VdbeMakeLabel(tls, unsafe.Pointer(pParse))
			_sqlite3ExprIfFalse(tls, pParse, pFilter, addrNext, int32(SQLITE_JUMPIFNULL))
		}
		if (*TAggInfo_func)(unsafe.Pointer(pF)).FiOBTab >= 0 {
			nArg = (*TExprList)(unsafe.Pointer(pList)).FnExpr
			pOBList = *(*uintptr)(unsafe.Pointer((*TExpr)(unsafe.Pointer((*TAggInfo_func)(unsafe.Pointer(pF)).FpFExpr)).FpLeft + 32))
			regAggSz = (*TExprList)(unsafe.Pointer(pOBList)).FnExpr
			if !((*TAggInfo_func)(unsafe.Pointer(pF)).FbOBUnique != 0) {
				regAggSz = regAggSz + 1
			}
			if (*TAggInfo_func)(unsafe.Pointer(pF)).FbOBPayload != 0 {
				regAggSz = regAggSz + nArg
			}
			if (*TAggInfo_func)(unsafe.Pointer(pF)).FbUseSubtype != 0 {
				regAggSz = regAggSz + nArg
			}
			regAggSz = regAggSz + 1
			regAgg = _sqlite3GetTempRange(tls, pParse, regAggSz)
			regDistinct = regAgg
			_sqlite3ExprCodeExprList(tls, pParse, pOBList, regAgg, 0, uint8(SQLITE_ECEL_DUP))
			jj = (*TExprList)(unsafe.Pointer(pOBList)).FnExpr
			if !((*TAggInfo_func)(unsafe.Pointer(pF)).FbOBUnique != 0) {
				_sqlite3VdbeAddOp2(tls, v, int32(OP_Sequence), (*TAggInfo_func)(unsafe.Pointer(pF)).FiOBTab, regAgg+jj)
				jj = jj + 1
			}
			if (*TAggInfo_func)(unsafe.Pointer(pF)).FbOBPayload != 0 {
				regDistinct = regAgg + jj
				_sqlite3ExprCodeExprList(tls, pParse, pList, regDistinct, 0, uint8(SQLITE_ECEL_DUP))
				jj = jj + nArg
			}
			if (*TAggInfo_func)(unsafe.Pointer(pF)).FbUseSubtype != 0 {
				if (*TAggInfo_func)(unsafe.Pointer(pF)).FbOBPayload != 0 {
					v2 = regDistinct
				} else {
					v2 = regAgg
				}
				regBase = v2
				kk = 0
				for {
					if !(kk < nArg) {
						break
					}
					_sqlite3VdbeAddOp2(tls, v, int32(OP_GetSubtype), regBase+kk, regAgg+jj)
					goto _5
				_5:
					;
					kk = kk + 1
					jj = jj + 1
				}
			}
		} else {
			if pList != 0 {
				nArg = (*TExprList)(unsafe.Pointer(pList)).FnExpr
				regAgg = _sqlite3GetTempRange(tls, pParse, nArg)
				regDistinct = regAgg
				_sqlite3ExprCodeExprList(tls, pParse, pList, regAgg, 0, uint8(SQLITE_ECEL_DUP))
			} else {
				nArg = 0
				regAgg = 0
			}
		}
		if (*TAggInfo_func)(unsafe.Pointer(pF)).FiDistinct >= 0 && pList != 0 {
			if addrNext == 0 {
				addrNext = _sqlite3VdbeMakeLabel(tls, unsafe.Pointer(pParse))
			}
			(*TAggInfo_func)(unsafe.Pointer(pF)).FiDistinct = _codeDistinct(tls, pParse, eDistinctType, (*TAggInfo_func)(unsafe.Pointer(pF)).FiDistinct, addrNext, pList, regDistinct)
		}
		if (*TAggInfo_func)(unsafe.Pointer(pF)).FiOBTab >= 0 {
			_sqlite3VdbeAddOp3(tls, v, int32(OP_MakeRecord), regAgg, regAggSz-1, regAgg+regAggSz-1)
			_sqlite3VdbeAddOp4Int(tls, v, int32(OP_IdxInsert), (*TAggInfo_func)(unsafe.Pointer(pF)).FiOBTab, regAgg+regAggSz-1, regAgg, regAggSz-1)
			_sqlite3ReleaseTempRange(tls, pParse, regAgg, regAggSz)
		} else {
			if (*TFuncDef)(unsafe.Pointer((*TAggInfo_func)(unsafe.Pointer(pF)).FpFunc)).FfuncFlags&32 != 0 {
				pColl = uintptr(0)
				j = 0
				pItem = pList + 8
				for {
					if !(!(pColl != 0) && j < nArg) {
						break
					}
					pColl = _sqlite3ExprCollSeq(tls, pParse, (*TExprList_item)(unsafe.Pointer(pItem)).FpExpr)
					goto _6
				_6:
					;
					j = j + 1
					pItem += 32
				}
				if !(pColl != 0) {
					pColl = (*Tsqlite3)(unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb)).FpDfltColl
				}
				if regHit == 0 && (*TAggInfo)(unsafe.Pointer(pAggInfo)).FnAccumulator != 0 {
					v3 = pParse + 60
					*(*int32)(unsafe.Pointer(v3)) = *(*int32)(unsafe.Pointer(v3)) + 1
					v2 = *(*int32)(unsafe.Pointer(v3))
					regHit = v2
				}
				_sqlite3VdbeAddOp4(tls, v, int32(OP_CollSeq), regHit, 0, 0, pColl, -int32(2))
			}
			_sqlite3VdbeAddOp3(tls, v, int32(OP_AggStep), 0, regAgg, (*TAggInfo)(unsafe.Pointer(pAggInfo)).FiFirstReg+(*TAggInfo)(unsafe.Pointer(pAggInfo)).FnColumn+i)
			_sqlite3VdbeAppendP4(tls, v, (*TAggInfo_func)(unsafe.Pointer(pF)).FpFunc, -int32(8))
			_sqlite3VdbeChangeP5(tls, v, uint16(nArg))
			_sqlite3ReleaseTempRange(tls, pParse, regAgg, nArg)
		}
		if addrNext != 0 {
			_sqlite3VdbeResolveLabel(tls, v, addrNext)
		}
		if (*TParse)(unsafe.Pointer(pParse)).FnErr != 0 {
			return
		}
		goto _1
	_1:
		;
		i = i + 1
		pF += 32
	}
	if regHit == 0 && (*TAggInfo)(unsafe.Pointer(pAggInfo)).FnAccumulator != 0 {
		regHit = regAcc
	}
	if regHit != 0 {
		addrHitTest = _sqlite3VdbeAddOp1(tls, v, int32(OP_If), regHit)
	}
	i = 0
	pC = (*TAggInfo)(unsafe.Pointer(pAggInfo)).FaCol
	for {
		if !(i < (*TAggInfo)(unsafe.Pointer(pAggInfo)).FnAccumulator) {
			break
		}
		_sqlite3ExprCode(tls, pParse, (*TAggInfo_col)(unsafe.Pointer(pC)).FpCExpr, (*TAggInfo)(unsafe.Pointer(pAggInfo)).FiFirstReg+i)
		if (*TParse)(unsafe.Pointer(pParse)).FnErr != 0 {
			return
		}
		goto _9
	_9:
		;
		i = i + 1
		pC += 32
	}
	(*TAggInfo)(unsafe.Pointer(pAggInfo)).FdirectMode = uint8(0)
	if addrHitTest != 0 {
		_sqlite3VdbeJumpHereOrPopInst(tls, v, addrHitTest)
	}
}

func _valueToText(tls *libc.TLS, pVal uintptr, enc Tu8) (r uintptr) {
	var v1 int32
	var v2 uintptr
	if int32((*Tsqlite3_value)(unsafe.Pointer(pVal)).Fflags)&int32(18) != 0 {
		if int32((*Tsqlite3_value)(unsafe.Pointer(pVal)).Fflags)&1024 != 0 {
			v1 = _sqlite3VdbeMemExpandBlob(tls, pVal)
		} else {
			v1 = 0
		}
		if v1 != 0 {
			return uintptr(0)
		}
		v2 = pVal + 20
		*(*Tu16)(unsafe.Pointer(v2)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v2))) | int32(2))
		if int32((*Tsqlite3_value)(unsafe.Pointer(pVal)).Fenc) != int32(enc)&int32(-9) {
			_sqlite3VdbeChangeEncoding(tls, pVal, int32(enc)&int32(-9))
		}
		if int32(enc)&8 != 0 && int32(1) == int32(1)&int32(int64((*Tsqlite3_value)(unsafe.Pointer(pVal)).Fz)) {
			if _sqlite3VdbeMemMakeWriteable(tls, pVal) != SQLITE_OK {
				return uintptr(0)
			}
		}
		_sqlite3VdbeMemNulTerminate(tls, pVal)
	} else {
		_sqlite3VdbeMemStringify(tls, pVal, enc, uint8(0))
	}
	if int32((*Tsqlite3_value)(unsafe.Pointer(pVal)).Fenc) == int32(enc)&int32(-9) {
		return (*Tsqlite3_value)(unsafe.Pointer(pVal)).Fz
	} else {
		return uintptr(0)
	}
	return r
}

func _vdbeMemClearExternAndSetNull(tls *libc.TLS, p uintptr) {
	if int32((*TMem)(unsafe.Pointer(p)).Fflags)&32768 != 0 {
		_sqlite3VdbeMemFinalize(tls, p, *(*uintptr)(unsafe.Pointer(p)))
	}
	if int32((*TMem)(unsafe.Pointer(p)).Fflags)&4096 != 0 {
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TMem)(unsafe.Pointer(p)).FxDel})))(tls, (*TMem)(unsafe.Pointer(p)).Fz)
	}
	(*TMem)(unsafe.Pointer(p)).Fflags = uint16(MEM_Null)
}

type TunixFileId = struct {
	Fdev Tdev_t
	Fino Tu64
}

var _aFlagOp = [21]struct {
	Fop   int32
	Fmask Tu64
}{0: {Fop: int32(SQLITE_DBCONFIG_ENABLE_FKEY), Fmask: uint64(SQLITE_ForeignKeys)}, 1: {Fop: int32(SQLITE_DBCONFIG_ENABLE_TRIGGER), Fmask: uint64(SQLITE_EnableTrigger)}, 2: {Fop: int32(SQLITE_DBCONFIG_ENABLE_VIEW), Fmask: uint64(SQLITE_EnableView)}, 3: {Fop: int32(SQLITE_DBCONFIG_ENABLE_FTS3_TOKENIZER), Fmask: uint64(SQLITE_Fts3Tokenizer)}, 4: {Fop: int32(SQLITE_DBCONFIG_ENABLE_LOAD_EXTENSION), Fmask: uint64(SQLITE_LoadExtension)}, 5: {Fop: int32(SQLITE_DBCONFIG_NO_CKPT_ON_CLOSE), Fmask: uint64(SQLITE_NoCkptOnClose)}, 6: {Fop: int32(SQLITE_DBCONFIG_ENABLE_QPSG), Fmask: uint64(SQLITE_EnableQPSG)}, 7: {Fop: int32(SQLITE_DBCONFIG_TRIGGER_EQP), Fmask: uint64(SQLITE_TriggerEQP)}, 8: {Fop: int32(SQLITE_DBCONFIG_RESET_DATABASE), Fmask: uint64(SQLITE_ResetDatabase)}, 9: {Fop: int32(SQLITE_DBCONFIG_DEFENSIVE), Fmask: uint64(SQLITE_Defensive)}, 10: {Fop: int32(SQLITE_DBCONFIG_WRITABLE_SCHEMA), Fmask: uint64(134217729)}, 11: {Fop: int32(SQLITE_DBCONFIG_LEGACY_ALTER_TABLE), Fmask: uint64(SQLITE_LegacyAlter)}, 12: {Fop: int32(SQLITE_DBCONFIG_DQS_DDL), Fmask: uint64(SQLITE_DqsDDL)}, 13: {Fop: int32(SQLITE_DBCONFIG_DQS_DML), Fmask: uint64(SQLITE_DqsDML)}, 14: {Fop: int32(SQLITE_DBCONFIG_LEGACY_FILE_FORMAT), Fmask: uint64(SQLITE_LegacyFileFmt)}, 15: {Fop: int32(SQLITE_DBCONFIG_TRUSTED_SCHEMA), Fmask: uint64(SQLITE_TrustedSchema)}, 16: {Fop: int32(SQLITE_DBCONFIG_STMT_SCANSTATUS), Fmask: uint64(SQLITE_StmtScanStatus)}, 17: {Fop: int32(SQLITE_DBCONFIG_REVERSE_SCANORDER), Fmask: uint64(SQLITE_ReverseOrder)}, 18: {Fop: int32(SQLITE_DBCONFIG_ENABLE_ATTACH_CREATE), Fmask: uint64(68719476736)}, 19: {Fop: int32(SQLITE_DBCONFIG_ENABLE_ATTACH_WRITE), Fmask: uint64(137438953472)}, 20: {Fop: int32(SQLITE_DBCONFIG_ENABLE_COMMENTS), Fmask: uint64(274877906944)}}

const F_UNLCK = 2

const MAX_PATHNAME = 512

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

func Xsqlite3_aggregate_context(tls *libc.TLS, p uintptr, nByte int32) (r uintptr) {
	if int32((*TMem)(unsafe.Pointer((*Tsqlite3_context)(unsafe.Pointer(p)).FpMem)).Fflags)&32768 == 0 {
		return _createAggContext(tls, p, nByte)
	} else {
		return (*TMem)(unsafe.Pointer((*Tsqlite3_context)(unsafe.Pointer(p)).FpMem)).Fz
	}
	return r
}

func Xsqlite3_malloc(tls *libc.TLS, n int32) (r uintptr) {
	var v1 uintptr
	if Xsqlite3_initialize(tls) != 0 {
		return uintptr(0)
	}
	if n <= 0 {
		v1 = uintptr(0)
	} else {
		v1 = _sqlite3Malloc(tls, uint64(n))
	}
	return v1
}

func Xsqlite3_msize(tls *libc.TLS, p uintptr) (r Tsqlite3_uint64) {
	var v1 int32
	if p != 0 {
		v1 = (*(*func(*libc.TLS, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{_sqlite3Config.Fm.FxSize})))(tls, p)
	} else {
		v1 = 0
	}
	return uint64(v1)
}

func Xsqlite3_str_errcode(tls *libc.TLS, p uintptr) (r int32) {
	var v1 int32
	if p != 0 {
		v1 = int32((*Tsqlite3_str)(unsafe.Pointer(p)).FaccError)
	} else {
		v1 = int32(SQLITE_NOMEM)
	}
	return v1
}

func Xsqlite3_str_length(tls *libc.TLS, p uintptr) (r int32) {
	var v1 uint32
	if p != 0 {
		v1 = (*Tsqlite3_str)(unsafe.Pointer(p)).FnChar
	} else {
		v1 = uint32(0)
	}
	return int32(v1)
}

func Xsqlite3_value_type(tls *libc.TLS, pVal uintptr) (r int32) {
	return int32(_aType[int32((*Tsqlite3_value)(unsafe.Pointer(pVal)).Fflags)&63])
}

var _aFlag = [2]Tu16{0: uint16(16400), 1: uint16(16386)}

var _aFlag1 = [2]Tu16{0: uint16(MEM_Blob), 1: uint16(514)}

var _aKeyword = [7]struct {
	Fi     Tu8
	FnChar Tu8
	Fcode  Tu8
}{0: {FnChar: uint8(7), Fcode: uint8(JT_NATURAL)}, 1: {Fi: uint8(6), FnChar: uint8(4), Fcode: uint8(40)}, 2: {Fi: uint8(10), FnChar: uint8(5), Fcode: uint8(JT_OUTER)}, 3: {Fi: uint8(14), FnChar: uint8(5), Fcode: uint8(48)}, 4: {Fi: uint8(19), FnChar: uint8(4), Fcode: uint8(56)}, 5: {Fi: uint8(23), FnChar: uint8(5), Fcode: uint8(JT_INNER)}, 6: {Fi: uint8(28), FnChar: uint8(5), Fcode: uint8(3)}}

var _aWindowFuncs = [15]TFuncDef{0: {FfuncFlags: uint32(8454145), FzName: uintptr(unsafe.Pointer(&_row_numberName))}, 1: {FfuncFlags: uint32(8454145), FzName: uintptr(unsafe.Pointer(&_dense_rankName))}, 2: {FfuncFlags: uint32(8454145), FzName: uintptr(unsafe.Pointer(&_rankName))}, 3: {FfuncFlags: uint32(8454145), FzName: uintptr(unsafe.Pointer(&_percent_rankName))}, 4: {FfuncFlags: uint32(8454145), FzName: uintptr(unsafe.Pointer(&_cume_distName))}, 5: {FnArg: int16(1), FfuncFlags: uint32(8454145), FzName: uintptr(unsafe.Pointer(&_ntileName))}, 6: {FnArg: int16(1), FfuncFlags: uint32(8454145), FzName: uintptr(unsafe.Pointer(&_last_valueName))}, 7: {FnArg: int16(2), FfuncFlags: uint32(8454145), FzName: uintptr(unsafe.Pointer(&_nth_valueName))}, 8: {FnArg: int16(1), FfuncFlags: uint32(8454145), FzName: uintptr(unsafe.Pointer(&_first_valueName))}, 9: {FnArg: int16(1), FfuncFlags: uint32(8454145), FzName: uintptr(unsafe.Pointer(&_leadName))}, 10: {FnArg: int16(2), FfuncFlags: uint32(8454145), FzName: uintptr(unsafe.Pointer(&_leadName))}, 11: {FnArg: int16(3), FfuncFlags: uint32(8454145), FzName: uintptr(unsafe.Pointer(&_leadName))}, 12: {FnArg: int16(1), FfuncFlags: uint32(8454145), FzName: uintptr(unsafe.Pointer(&_lagName))}, 13: {FnArg: int16(2), FfuncFlags: uint32(8454145), FzName: uintptr(unsafe.Pointer(&_lagName))}, 14: {FnArg: int16(3), FfuncFlags: uint32(8454145), FzName: uintptr(unsafe.Pointer(&_lagName))}}

var _dotlockIoFinder = uintptr(0)

var _dotlockIoMethods = Tsqlite3_io_methods{FiVersion: int32(1)}

func _exprCommute(tls *libc.TLS, pParse uintptr, pExpr uintptr) (r Tu16) {
	var t uintptr
	if int32((*TExpr)(unsafe.Pointer((*TExpr)(unsafe.Pointer(pExpr)).FpLeft)).Fop) == 177 || int32((*TExpr)(unsafe.Pointer((*TExpr)(unsafe.Pointer(pExpr)).FpRight)).Fop) == 177 || _sqlite3BinaryCompareCollSeq(tls, pParse, (*TExpr)(unsafe.Pointer(pExpr)).FpLeft, (*TExpr)(unsafe.Pointer(pExpr)).FpRight) != _sqlite3BinaryCompareCollSeq(tls, pParse, (*TExpr)(unsafe.Pointer(pExpr)).FpRight, (*TExpr)(unsafe.Pointer(pExpr)).FpLeft) {
		*(*Tu32)(unsafe.Pointer(pExpr + 4)) ^= uint32(EP_Commuted)
	}
	t = (*TExpr)(unsafe.Pointer(pExpr)).FpRight
	(*TExpr)(unsafe.Pointer(pExpr)).FpRight = (*TExpr)(unsafe.Pointer(pExpr)).FpLeft
	(*TExpr)(unsafe.Pointer(pExpr)).FpLeft = t
	if int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) >= 55 {
		(*TExpr)(unsafe.Pointer(pExpr)).Fop = uint8(int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) - 55 ^ 2 + 55)
	}
	return uint16(0)
}

var _inodeList = uintptr(0)

func _lookasideMallocSize(tls *libc.TLS, db uintptr, p uintptr) (r int32) {
	var v1 int32
	if p < (*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FpMiddle {
		v1 = int32((*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FszTrue)
	} else {
		v1 = int32(LOOKASIDE_SMALL)
	}
	return v1
}

var _moderncFdatasync = int32(0)

var _nolockIoFinder = uintptr(0)

var _nolockIoMethods = Tsqlite3_io_methods{FiVersion: int32(3)}

var _pgsz = int32(4096)

var _posixIoFinder = uintptr(0)

var _posixIoMethods = Tsqlite3_io_methods{FiVersion: int32(3)}

func _printfTempBuf(tls *libc.TLS, pAccum uintptr, n Tsqlite3_int64) (r uintptr) {
	var z uintptr
	if (*Tsqlite3_str)(unsafe.Pointer(pAccum)).FaccError != 0 {
		return uintptr(0)
	}
	if n > int64((*Tsqlite3_str)(unsafe.Pointer(pAccum)).FnAlloc) && n > int64((*Tsqlite3_str)(unsafe.Pointer(pAccum)).FmxAlloc) {
		_sqlite3StrAccumSetError(tls, unsafe.Pointer(pAccum), uint8(SQLITE_TOOBIG))
		return uintptr(0)
	}
	z = Xsqlite3_malloc(tls, int32(n))
	if z == 0 {
		_sqlite3StrAccumSetError(tls, unsafe.Pointer(pAccum), uint8(SQLITE_NOMEM))
	}
	return z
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

func _sqlite3AuthCheck(tls *libc.TLS, pParse uintptr, code int32, zArg1 uintptr, zArg2 uintptr, zArg3 uintptr) (r int32) {
	if (*Tsqlite3)(unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb)).FxAuth != 0 && int32((*Tsqlite3)(unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb)).Finit1.Fbusy) == 0 {
		return _realAuthCheck(tls, pParse, code, zArg1, zArg2, zArg3)
	} else {
		return SQLITE_OK
	}
	return r
}

func _sqlite3Fp2Convert10(tls *libc.TLS, m Tu64, e int32, n int32, pD unsafe.Pointer, pP unsafe.Pointer) {
	var d1, h Tu64
	var d2 Tu32
	var p int32
	p = n - 1 - _pwr2to10(tls, e+63)
	h = _sqlite3Multiply128(tls, m, _powerOfTen(tls, p, unsafe.Pointer(&d2)), unsafe.Pointer(&d1))
	if n == 18 {
		h = h >> uint64(-(e + _pwr10to2(tls, p) + int32(2)))
		*(*Tu64)(pD) = (h + h<<int32(1)&2) >> 1
	} else {
		*(*Tu64)(pD) = h >> -(e + _pwr10to2(tls, p) + 1)
	}
	*(*int32)(pP) = -p
}

func _sqlite3Malloc(tls *libc.TLS, n Tu64) (r uintptr) {
	var p uintptr
	if n == 0 || n > 2147483391 {
		p = uintptr(0)
	} else {
		if _sqlite3Config.FbMemstat != 0 {
			Xsqlite3_mutex_enter(tls, _mem0.Fmutex)
			_mallocWithAlarm(tls, int32(n), unsafe.Pointer(&p))
			Xsqlite3_mutex_leave(tls, _mem0.Fmutex)
		} else {
			p = (*(*func(*libc.TLS, int32) uintptr)(unsafe.Pointer(&struct{ uintptr }{_sqlite3Config.Fm.FxMalloc})))(tls, int32(n))
		}
	}
	return p
}

func _sqlite3PcacheReleaseMemory(tls *libc.TLS, nReq int32) (r int32) {
	var nFree int32
	var p, v1 uintptr
	var v2 bool
	nFree = 0
	if _sqlite3Config.FpPage == 0 {
		Xsqlite3_mutex_enter(tls, (*TPGroup)(unsafe.Pointer(uintptr(unsafe.Pointer(&_pcache1_g)))).Fmutex)
		for {
			if v2 = nReq < 0 || nFree < nReq; v2 {
				v1 = _pcache1_g.Fgrp.Flru.FpLruPrev
				p = v1
			}
			if !(v2 && v1 != 0 && int32((*TPgHdr1)(unsafe.Pointer(p)).FisAnchor) == 0) {
				break
			}
			nFree = nFree + _pcache1MemSize(tls, (*TPgHdr1)(unsafe.Pointer(p)).Fpage.FpBuf)
			_pcache1PinPage(tls, p)
			_pcache1RemoveFromHash(tls, p, int32(1))
		}
		Xsqlite3_mutex_leave(tls, (*TPGroup)(unsafe.Pointer(uintptr(unsafe.Pointer(&_pcache1_g)))).Fmutex)
	}
	return nFree
}

func _sqlite3Realloc(tls *libc.TLS, pOld uintptr, nBytes Tu64) (r uintptr) {
	var nDiff, nNew, nOld int32
	var nUsed, v1 Tsqlite3_int64
	var pNew uintptr
	var v2 bool
	if pOld == 0 {
		return _sqlite3Malloc(tls, nBytes)
	}
	if nBytes == 0 {
		Xsqlite3_free(tls, pOld)
		return uintptr(0)
	}
	if nBytes > 2147483391 {
		return uintptr(0)
	}
	nOld = _sqlite3MallocSize(tls, pOld)
	nNew = (*(*func(*libc.TLS, int32) int32)(unsafe.Pointer(&struct{ uintptr }{_sqlite3Config.Fm.FxRoundup})))(tls, int32(nBytes))
	if nOld == nNew {
		pNew = pOld
	} else {
		if _sqlite3Config.FbMemstat != 0 {
			Xsqlite3_mutex_enter(tls, _mem0.Fmutex)
			_sqlite3StatusHighwater(tls, int32(SQLITE_STATUS_MALLOC_SIZE), int32(nBytes))
			nDiff = nNew - nOld
			if v2 = nDiff > 0; v2 {
				v1 = _sqlite3StatusValue(tls, SQLITE_STATUS_MEMORY_USED)
				nUsed = v1
			}
			if v2 && v1 >= _mem0.FalarmThreshold-int64(nDiff) {
				_sqlite3MallocAlarm(tls, nDiff)
				if _mem0.FhardLimit > 0 && nUsed >= _mem0.FhardLimit-int64(nDiff) {
					Xsqlite3_mutex_leave(tls, _mem0.Fmutex)
					return uintptr(0)
				}
			}
			pNew = (*(*func(*libc.TLS, uintptr, int32) uintptr)(unsafe.Pointer(&struct{ uintptr }{_sqlite3Config.Fm.FxRealloc})))(tls, pOld, nNew)
			if pNew == 0 && _mem0.FalarmThreshold > 0 {
				_sqlite3MallocAlarm(tls, int32(nBytes))
				pNew = (*(*func(*libc.TLS, uintptr, int32) uintptr)(unsafe.Pointer(&struct{ uintptr }{_sqlite3Config.Fm.FxRealloc})))(tls, pOld, nNew)
			}
			if pNew != 0 {
				nNew = _sqlite3MallocSize(tls, pNew)
				_sqlite3StatusUp(tls, SQLITE_STATUS_MEMORY_USED, nNew-nOld)
			}
			Xsqlite3_mutex_leave(tls, _mem0.Fmutex)
		} else {
			pNew = (*(*func(*libc.TLS, uintptr, int32) uintptr)(unsafe.Pointer(&struct{ uintptr }{_sqlite3Config.Fm.FxRealloc})))(tls, pOld, nNew)
		}
	}
	return pNew
}

func _sqlite3StrAccumEnlargeIfNeeded(tls *libc.TLS, p uintptr, N Ti64) (r int32) {
	if N+int64((*TStrAccum)(unsafe.Pointer(p)).FnChar) >= int64((*TStrAccum)(unsafe.Pointer(p)).FnAlloc) {
		_sqlite3StrAccumEnlarge(tls, p, N)
	}
	return int32((*TStrAccum)(unsafe.Pointer(p)).FaccError)
}

func _sqlite3StrICmp(tls *libc.TLS, zLeft uintptr, zRight uintptr) (r int32) {
	var a, b uintptr
	var c, x int32
	a = zLeft
	b = zRight
	for {
		c = int32(*(*uint8)(unsafe.Pointer(a)))
		x = int32(*(*uint8)(unsafe.Pointer(b)))
		if c == x {
			if c == 0 {
				break
			}
		} else {
			c = int32(_sqlite3UpperToLower[c]) - int32(_sqlite3UpperToLower[x])
			if c != 0 {
				break
			}
		}
		a = a + 1
		b = b + 1
		goto _1
	_1:
	}
	return c
}

func _sqlite3ValueBytes(tls *libc.TLS, pVal uintptr, enc Tu8) (r int32) {
	var p uintptr
	p = pVal
	if int32((*TMem)(unsafe.Pointer(p)).Fflags)&2 != 0 && int32((*Tsqlite3_value)(unsafe.Pointer(pVal)).Fenc) == int32(enc) {
		return (*TMem)(unsafe.Pointer(p)).Fn
	}
	if int32((*TMem)(unsafe.Pointer(p)).Fflags)&2 != 0 && int32(enc) != 1 && int32((*Tsqlite3_value)(unsafe.Pointer(pVal)).Fenc) != 1 {
		return (*TMem)(unsafe.Pointer(p)).Fn
	}
	if int32((*TMem)(unsafe.Pointer(p)).Fflags)&16 != 0 {
		if int32((*TMem)(unsafe.Pointer(p)).Fflags)&1024 != 0 {
			return (*TMem)(unsafe.Pointer(p)).Fn + *(*int32)(unsafe.Pointer(&(*TMem)(unsafe.Pointer(p)).Fu))
		} else {
			return (*TMem)(unsafe.Pointer(p)).Fn
		}
	}
	if int32((*TMem)(unsafe.Pointer(p)).Fflags)&1 != 0 {
		return 0
	}
	return _valueBytes(tls, pVal, enc)
}

func _sqlite3ValueText(tls *libc.TLS, pVal uintptr, enc Tu8) (r uintptr) {
	if !(pVal != 0) {
		return uintptr(0)
	}
	if int32((*Tsqlite3_value)(unsafe.Pointer(pVal)).Fflags)&int32(514) == int32(514) && int32((*Tsqlite3_value)(unsafe.Pointer(pVal)).Fenc) == int32(enc) {
		return (*Tsqlite3_value)(unsafe.Pointer(pVal)).Fz
	}
	if int32((*Tsqlite3_value)(unsafe.Pointer(pVal)).Fflags)&1 != 0 {
		return uintptr(0)
	}
	return _valueToText(tls, pVal, enc)
}

func _sqlite3VdbeChangeEncoding(tls *libc.TLS, pMem uintptr, desiredEnc int32) (r int32) {
	var rc int32
	if !(int32((*TMem)(unsafe.Pointer(pMem)).Fflags)&int32(2) != 0) {
		(*TMem)(unsafe.Pointer(pMem)).Fenc = uint8(desiredEnc)
		return SQLITE_OK
	}
	if int32((*TMem)(unsafe.Pointer(pMem)).Fenc) == desiredEnc {
		return SQLITE_OK
	}
	rc = _sqlite3VdbeMemTranslate(tls, pMem, uint8(desiredEnc))
	return rc
}

func _sqlite3VdbeIntValue(tls *libc.TLS, pMem uintptr) (r Ti64) {
	var flags int32
	flags = int32((*TMem)(unsafe.Pointer(pMem)).Fflags)
	if flags&int32(36) != 0 {
		return *(*Ti64)(unsafe.Pointer(pMem))
	} else {
		if flags&8 != 0 {
			return _sqlite3RealToI64(tls, *(*float64)(unsafe.Pointer(pMem)))
		} else {
			if flags&int32(18) != 0 && (*TMem)(unsafe.Pointer(pMem)).Fz != 0 {
				return _memIntValue(tls, pMem)
			} else {
				return 0
			}
		}
	}
	return r
}

func _sqlite3VdbeMemNulTerminate(tls *libc.TLS, pMem uintptr) (r int32) {
	if int32((*TMem)(unsafe.Pointer(pMem)).Fflags)&int32(514) != 2 {
		return SQLITE_OK
	} else {
		return _vdbeMemAddTerminator(tls, pMem)
	}
	return r
}

func _sqlite3VdbeMemRelease(tls *libc.TLS, p uintptr) {
	if int32((*TMem)(unsafe.Pointer(p)).Fflags)&int32(36864) != 0 || (*TMem)(unsafe.Pointer(p)).FszMalloc != 0 {
		_vdbeMemClear(tls, p)
	}
}

func _sqlite3VdbeMemSetInt64(tls *libc.TLS, pMem uintptr, val Ti64) {
	if int32((*TMem)(unsafe.Pointer(pMem)).Fflags)&int32(36864) != 0 {
		_vdbeReleaseAndSetInt64(tls, pMem, val)
	} else {
		*(*Ti64)(unsafe.Pointer(pMem)) = val
		(*TMem)(unsafe.Pointer(pMem)).Fflags = uint16(MEM_Int)
	}
}

func _sqlite3VdbeMemSetNull(tls *libc.TLS, pMem uintptr) {
	if int32((*TMem)(unsafe.Pointer(pMem)).Fflags)&int32(36864) != 0 {
		_vdbeMemClearExternAndSetNull(tls, pMem)
	} else {
		(*TMem)(unsafe.Pointer(pMem)).Fflags = uint16(MEM_Null)
	}
}

func _sqlite3VdbeRealValue(tls *libc.TLS, pMem uintptr) (r float64) {
	if int32((*TMem)(unsafe.Pointer(pMem)).Fflags)&8 != 0 {
		return *(*float64)(unsafe.Pointer(pMem))
	} else {
		if int32((*TMem)(unsafe.Pointer(pMem)).Fflags)&int32(36) != 0 {
			return float64(*(*Ti64)(unsafe.Pointer(pMem)))
		} else {
			if int32((*TMem)(unsafe.Pointer(pMem)).Fflags)&int32(18) != 0 {
				return _sqlite3MemRealValueNoRC(tls, pMem)
			} else {
				return libc.Float64FromInt32(0)
			}
		}
	}
	return r
}

func _storeLastErrno(tls *libc.TLS, pFile uintptr, error1 int32) {
	(*TunixFile)(unsafe.Pointer(pFile)).FlastErrno = error1
}

var _unixBigLock = uintptr(0)

func _unixEnterMutex(tls *libc.TLS) {
	Xsqlite3_mutex_enter(tls, _unixBigLock)
}

var _unixEpoch = int64(210866760000000)

func _unixLeaveMutex(tls *libc.TLS) {
	Xsqlite3_mutex_leave(tls, _unixBigLock)
}

func _vdbeMemClear(tls *libc.TLS, p uintptr) {
	if int32((*TMem)(unsafe.Pointer(p)).Fflags)&int32(36864) != 0 {
		_vdbeMemClearExternAndSetNull(tls, p)
	}
	if (*TMem)(unsafe.Pointer(p)).FszMalloc != 0 {
		_sqlite3DbFreeNN(tls, unsafe.Pointer((*TMem)(unsafe.Pointer(p)).Fdb), (*TMem)(unsafe.Pointer(p)).FzMalloc)
		(*TMem)(unsafe.Pointer(p)).FszMalloc = 0
	}
	(*TMem)(unsafe.Pointer(p)).Fz = uintptr(0)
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

func Xsqlite3_vmprintf(tls *libc.TLS, zFormat uintptr, ap Tva_list) (r uintptr) {
	bp := tls.Alloc(112)
	defer tls.Free(112)
	var z uintptr
	var _ TStrAccum
	var _ [70]int8
	if Xsqlite3_initialize(tls) != 0 {
		return uintptr(0)
	}
	_sqlite3StrAccumInit(tls, unsafe.Pointer(bp+72), uintptr(0), bp, int32(70), int32(SQLITE_MAX_LENGTH))
	Xsqlite3_str_vappendf(tls, bp+72, zFormat, ap)
	z = _sqlite3StrAccumFinish(tls, unsafe.Pointer(bp+72))
	return z
}

func _renderLogMsg(tls *libc.TLS, iErrCode int32, zFormat uintptr, ap Tva_list) {
	bp := tls.Alloc(736)
	defer tls.Free(736)
	var _ TStrAccum
	var _ [700]int8
	_sqlite3StrAccumInit(tls, unsafe.Pointer(bp), uintptr(0), bp+32, int32(700), 0)
	Xsqlite3_str_vappendf(tls, bp, zFormat, ap)
	(*(*func(*libc.TLS, uintptr, int32, uintptr))(unsafe.Pointer(&struct{ uintptr }{_sqlite3Config.FxLog})))(tls, _sqlite3Config.FpLogArg, iErrCode, _sqlite3StrAccumFinish(tls, unsafe.Pointer(bp)))
}

func _sqlite3InsertBuiltinFuncs(tls *libc.TLS, aDef uintptr, nDef int32) {
	var h, i, nName int32
	var pOther, zName uintptr
	i = 0
	for {
		if !(i < nDef) {
			break
		}
		zName = (*(*TFuncDef)(unsafe.Pointer(aDef + uintptr(i)*72))).FzName
		nName = _sqlite3Strlen30(tls, zName)
		h = (int32(*(*int8)(unsafe.Pointer(zName))) + nName) % 23
		pOther = _sqlite3FunctionSearch(tls, h, zName)
		if pOther != 0 {
			(*(*TFuncDef)(unsafe.Pointer(aDef + uintptr(i)*72))).FpNext = (*TFuncDef)(unsafe.Pointer(pOther)).FpNext
			(*TFuncDef)(unsafe.Pointer(pOther)).FpNext = aDef + uintptr(i)*72
		} else {
			(*(*TFuncDef)(unsafe.Pointer(aDef + uintptr(i)*72))).FpNext = uintptr(0)
			*(*uintptr)(unsafe.Pointer(aDef + uintptr(i)*72 + 64)) = *(*uintptr)(unsafe.Pointer(uintptr(unsafe.Pointer(&_sqlite3BuiltinFunctions)) + uintptr(h)*8))
			*(*uintptr)(unsafe.Pointer(uintptr(unsafe.Pointer(&_sqlite3BuiltinFunctions)) + uintptr(h)*8)) = aDef + uintptr(i)*72
		}
		goto _1
	_1:
		;
		i = i + 1
	}
}

func _vdbeMemAddTerminator(tls *libc.TLS, pMem uintptr) (r int32) {
	var v1 uintptr
	if _sqlite3VdbeMemGrow(tls, pMem, (*TMem)(unsafe.Pointer(pMem)).Fn+3, int32(1)) != 0 {
		return int32(SQLITE_NOMEM)
	}
	*(*int8)(unsafe.Pointer((*TMem)(unsafe.Pointer(pMem)).Fz + uintptr((*TMem)(unsafe.Pointer(pMem)).Fn))) = 0
	*(*int8)(unsafe.Pointer((*TMem)(unsafe.Pointer(pMem)).Fz + uintptr((*TMem)(unsafe.Pointer(pMem)).Fn+1))) = 0
	*(*int8)(unsafe.Pointer((*TMem)(unsafe.Pointer(pMem)).Fz + uintptr((*TMem)(unsafe.Pointer(pMem)).Fn+2))) = 0
	v1 = pMem + 20
	*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) | int32(512))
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

func Xsqlite3_initialize(tls *libc.TLS) (r int32) {
	if libc.AtomicLoadPInt32(uintptr(unsafe.Pointer(&_sqlite3Config))+340) != 0 {
		return SQLITE_OK
	} else {
		return _sqlite3Initialize(tls)
	}
	return r
}

func _sqlite3MutexInit(tls *libc.TLS) (r int32) {
	mu.Lock()
	defer mu.Unlock()
	var pFrom, pTo uintptr
	var rc int32
	rc = SQLITE_OK
	if !(_sqlite3Config.Fmutex.FxMutexAlloc != 0) {
		pTo = uintptr(unsafe.Pointer(&_sqlite3Config)) + 96
		if _sqlite3Config.FbCoreMutex != 0 {
			pFrom = _sqlite3DefaultMutex(tls)
		} else {
			pFrom = _sqlite3NoopMutex(tls)
		}
		(*Tsqlite3_mutex_methods)(unsafe.Pointer(pTo)).FxMutexInit = (*Tsqlite3_mutex_methods)(unsafe.Pointer(pFrom)).FxMutexInit
		(*Tsqlite3_mutex_methods)(unsafe.Pointer(pTo)).FxMutexEnd = (*Tsqlite3_mutex_methods)(unsafe.Pointer(pFrom)).FxMutexEnd
		(*Tsqlite3_mutex_methods)(unsafe.Pointer(pTo)).FxMutexFree = (*Tsqlite3_mutex_methods)(unsafe.Pointer(pFrom)).FxMutexFree
		(*Tsqlite3_mutex_methods)(unsafe.Pointer(pTo)).FxMutexEnter = (*Tsqlite3_mutex_methods)(unsafe.Pointer(pFrom)).FxMutexEnter
		(*Tsqlite3_mutex_methods)(unsafe.Pointer(pTo)).FxMutexTry = (*Tsqlite3_mutex_methods)(unsafe.Pointer(pFrom)).FxMutexTry
		(*Tsqlite3_mutex_methods)(unsafe.Pointer(pTo)).FxMutexLeave = (*Tsqlite3_mutex_methods)(unsafe.Pointer(pFrom)).FxMutexLeave
		(*Tsqlite3_mutex_methods)(unsafe.Pointer(pTo)).FxMutexHeld = (*Tsqlite3_mutex_methods)(unsafe.Pointer(pFrom)).FxMutexHeld
		(*Tsqlite3_mutex_methods)(unsafe.Pointer(pTo)).FxMutexNotheld = (*Tsqlite3_mutex_methods)(unsafe.Pointer(pFrom)).FxMutexNotheld
		(*Tsqlite3_mutex_methods)(unsafe.Pointer(pTo)).FxMutexAlloc = (*Tsqlite3_mutex_methods)(unsafe.Pointer(pFrom)).FxMutexAlloc
	}
	rc = (*(*func(*libc.TLS) int32)(unsafe.Pointer(&struct{ uintptr }{_sqlite3Config.Fmutex.FxMutexInit})))(tls)
	return rc
}

func _sqlite3MayAbort(tls *libc.TLS, pParse uintptr) {
	var pToplevel, v1 uintptr
	if (*TParse)(unsafe.Pointer(pParse)).FpToplevel != 0 {
		v1 = (*TParse)(unsafe.Pointer(pParse)).FpToplevel
	} else {
		v1 = pParse
	}
	pToplevel = v1
	libc.SetBitFieldPtr16Uint32(pToplevel+40, uint32(1), 1, 0x2)
}

func _sqlite3PrimaryKeyIndex(tls *libc.TLS, pTab uintptr) (r uintptr) {
	var p uintptr
	p = (*TTable)(unsafe.Pointer(pTab)).FpIndex
	for {
		if !(p != 0 && !(int32(uint32(*(*uint16)(unsafe.Pointer(p + 100))&0x3>>0)) == int32(2))) {
			break
		}
		goto _1
	_1:
		;
		p = (*TIndex)(unsafe.Pointer(p)).FpNext
	}
	return p
}

type TExprList = struct {
	F__ccgo_align [0]uint64
	FnExpr        int32
	FnAlloc       int32
}

type TIdList = struct {
	F__ccgo_align [0]uint64
	FnId          int32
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

type Tsize_t = uint64

type Tsqlite3StatValueType = int64

type Tssize_t = int64

func _analyzeDatabase(tls *libc.TLS, pParse uintptr, iDb int32) {
	var db, k, pSchema, pTab uintptr
	var iMem, iStatCur, iTab int32
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	pSchema = (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb)*32))).FpSchema
	_sqlite3BeginWriteOperation(tls, pParse, 0, iDb)
	iStatCur = (*TParse)(unsafe.Pointer(pParse)).FnTab
	*(*int32)(unsafe.Pointer(pParse + 56)) += int32(3)
	_openStatTable(tls, pParse, iDb, iStatCur, uintptr(0), uintptr(0))
	iMem = (*TParse)(unsafe.Pointer(pParse)).FnMem + 1
	iTab = (*TParse)(unsafe.Pointer(pParse)).FnTab
	k = (*THash)(unsafe.Pointer(pSchema + 8)).Ffirst
	for {
		if !(k != 0) {
			break
		}
		pTab = (*THashElem)(unsafe.Pointer(k)).Fdata
		_analyzeOneTable(tls, pParse, pTab, uintptr(0), iStatCur, iMem, iTab)
		iMem = _sqlite3FirstAvailableRegister(tls, pParse, iMem)
		goto _1
	_1:
		;
		k = (*THashElem)(unsafe.Pointer(k)).Fnext
	}
	_loadAnalysis(tls, pParse, iDb)
}

func _findElementWithHash(tls *libc.TLS, pH unsafe.Pointer, pKey uintptr, pHash unsafe.Pointer) (r uintptr) {
	var count, h uint32
	var elem uintptr
	var pEntry unsafe.Pointer
	h = _strHash(tls, pKey)
	if *(*uintptr)(unsafe.Add(pH, 16)) != 0 {
		pEntry = unsafe.Pointer(*(*uintptr)(unsafe.Add(pH, 16)) + uintptr(h%*(*uint32)(pH))*16)
		elem = *(*uintptr)(unsafe.Add(pEntry, 8))
		count = *(*uint32)(pEntry)
	} else {
		elem = *(*uintptr)(unsafe.Add(pH, 8))
		count = *(*uint32)(unsafe.Add(pH, 4))
	}
	if pHash != nil {
		*(*uint32)(pHash) = h
	}
	for count != 0 {
		if h == (*THashElem)(unsafe.Pointer(elem)).Fh && _sqlite3StrICmp(tls, (*THashElem)(unsafe.Pointer(elem)).FpKey, pKey) == 0 {
			return elem
		}
		elem = (*THashElem)(unsafe.Pointer(elem)).Fnext
		count = count - 1
	}
	return uintptr(unsafe.Pointer(&_nullElement))
}

func _getDoubleArg(tls *libc.TLS, p uintptr) (r float64) {
	var v1 int32
	var v2 uintptr
	if (*TPrintfArguments)(unsafe.Pointer(p)).FnArg <= (*TPrintfArguments)(unsafe.Pointer(p)).FnUsed {
		return float64(0)
	}
	v2 = p + 4
	v1 = *(*int32)(unsafe.Pointer(v2))
	*(*int32)(unsafe.Pointer(v2)) = *(*int32)(unsafe.Pointer(v2)) + 1
	return Xsqlite3_value_double(tls, *(*uintptr)(unsafe.Pointer((*TPrintfArguments)(unsafe.Pointer(p)).FapArg + uintptr(v1)*8)))
}

func _getIntArg(tls *libc.TLS, p uintptr) (r Tsqlite3_int64) {
	var v1 int32
	var v2 uintptr
	if (*TPrintfArguments)(unsafe.Pointer(p)).FnArg <= (*TPrintfArguments)(unsafe.Pointer(p)).FnUsed {
		return 0
	}
	v2 = p + 4
	v1 = *(*int32)(unsafe.Pointer(v2))
	*(*int32)(unsafe.Pointer(v2)) = *(*int32)(unsafe.Pointer(v2)) + 1
	return Xsqlite3_value_int64(tls, *(*uintptr)(unsafe.Pointer((*TPrintfArguments)(unsafe.Pointer(p)).FapArg + uintptr(v1)*8)))
}

func _getTextArg(tls *libc.TLS, p uintptr) (r uintptr) {
	var v1 int32
	var v2 uintptr
	if (*TPrintfArguments)(unsafe.Pointer(p)).FnArg <= (*TPrintfArguments)(unsafe.Pointer(p)).FnUsed {
		return uintptr(0)
	}
	v2 = p + 4
	v1 = *(*int32)(unsafe.Pointer(v2))
	*(*int32)(unsafe.Pointer(v2)) = *(*int32)(unsafe.Pointer(v2)) + 1
	return Xsqlite3_value_text(tls, *(*uintptr)(unsafe.Pointer((*TPrintfArguments)(unsafe.Pointer(p)).FapArg + uintptr(v1)*8)))
}

func _isLookaside(tls *libc.TLS, db uintptr, p uintptr) (r int32) {
	return libc.BoolInt32(uint64(p) >= uint64((*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FpStart) && uint64(p) < uint64((*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FpTrueEnd))
}

func _measureAllocationSize(tls *libc.TLS, db unsafe.Pointer, p uintptr) {
	*(*int32)(unsafe.Pointer(*(*uintptr)(unsafe.Add(db, 808)))) += _sqlite3DbMallocSize(tls, db, p)
}

func _pcache1Free(tls *libc.TLS, p uintptr) {
	var nFreed int32
	var pSlot uintptr
	if p == 0 {
		return
	}
	if uint64(p) >= uint64(_pcache1_g.FpStart) && uint64(p) < uint64(_pcache1_g.FpEnd) {
		Xsqlite3_mutex_enter(tls, _pcache1_g.Fmutex)
		_sqlite3StatusDown(tls, int32(SQLITE_STATUS_PAGECACHE_USED), int32(1))
		pSlot = p
		(*TPgFreeslot)(unsafe.Pointer(pSlot)).FpNext = _pcache1_g.FpFree
		_pcache1_g.FpFree = pSlot
		_pcache1_g.FnFreeSlot = _pcache1_g.FnFreeSlot + 1
		libc.AtomicStoreNInt32(uintptr(unsafe.Pointer(&_pcache1_g))+140, libc.BoolInt32(_pcache1_g.FnFreeSlot < _pcache1_g.FnReserve), int32(0))
		Xsqlite3_mutex_leave(tls, _pcache1_g.Fmutex)
	} else {
		nFreed = 0
		nFreed = _sqlite3MallocSize(tls, p)
		Xsqlite3_mutex_enter(tls, _pcache1_g.Fmutex)
		_sqlite3StatusDown(tls, int32(SQLITE_STATUS_PAGECACHE_OVERFLOW), nFreed)
		Xsqlite3_mutex_leave(tls, _pcache1_g.Fmutex)
		Xsqlite3_free(tls, p)
	}
}

func _pcache1RemoveFromHash(tls *libc.TLS, pPage uintptr, freeFlag int32) {
	var h uint32
	var pCache, pp uintptr
	pCache = (*TPgHdr1)(unsafe.Pointer(pPage)).FpCache
	h = (*TPgHdr1)(unsafe.Pointer(pPage)).FiKey & ((*TPCache1)(unsafe.Pointer(pCache)).FnHash - 1)
	pp = (*TPCache1)(unsafe.Pointer(pCache)).FapHash + uintptr(h)*8
	for {
		if !(*(*uintptr)(unsafe.Pointer(pp)) != pPage) {
			break
		}
		goto _1
	_1:
		;
		pp = *(*uintptr)(unsafe.Pointer(pp)) + 24
	}
	*(*uintptr)(unsafe.Pointer(pp)) = (*TPgHdr1)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pp)))).FpNext
	(*TPCache1)(unsafe.Pointer(pCache)).FnPage = (*TPCache1)(unsafe.Pointer(pCache)).FnPage - 1
	if freeFlag != 0 {
		_pcache1FreePage(tls, pPage)
	}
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

func _sqlite3DbMallocRawNN(tls *libc.TLS, db uintptr, n Tu64) (r uintptr) {
	var pBuf, v1 uintptr
	if n > uint64((*Tsqlite3)(unsafe.Pointer(db)).Flookaside.Fsz) {
		if !((*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FbDisable != 0) {
			*(*Tu32)(unsafe.Pointer(db + 448 + 16 + 1*4)) = *(*Tu32)(unsafe.Pointer(db + 448 + 16 + 1*4)) + 1
		} else {
			if (*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed != 0 {
				return uintptr(0)
			}
		}
		return _dbMallocRawFinish(tls, db, n)
	}
	if n <= 128 {
		v1 = (*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FpSmallFree
		pBuf = v1
		if v1 != 0 {
			(*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FpSmallFree = (*TLookasideSlot)(unsafe.Pointer(pBuf)).FpNext
			*(*Tu32)(unsafe.Pointer(db + 448 + 16)) = *(*Tu32)(unsafe.Pointer(db + 448 + 16)) + 1
			return pBuf
		} else {
			v1 = (*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FpSmallInit
			pBuf = v1
			if v1 != 0 {
				(*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FpSmallInit = (*TLookasideSlot)(unsafe.Pointer(pBuf)).FpNext
				*(*Tu32)(unsafe.Pointer(db + 448 + 16)) = *(*Tu32)(unsafe.Pointer(db + 448 + 16)) + 1
				return pBuf
			}
		}
	}
	v1 = (*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FpFree
	pBuf = v1
	if v1 != 0 {
		(*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FpFree = (*TLookasideSlot)(unsafe.Pointer(pBuf)).FpNext
		*(*Tu32)(unsafe.Pointer(db + 448 + 16)) = *(*Tu32)(unsafe.Pointer(db + 448 + 16)) + 1
		return pBuf
	} else {
		v1 = (*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FpInit
		pBuf = v1
		if v1 != 0 {
			(*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FpInit = (*TLookasideSlot)(unsafe.Pointer(pBuf)).FpNext
			*(*Tu32)(unsafe.Pointer(db + 448 + 16)) = *(*Tu32)(unsafe.Pointer(db + 448 + 16)) + 1
			return pBuf
		} else {
			*(*Tu32)(unsafe.Pointer(db + 448 + 16 + 2*4)) = *(*Tu32)(unsafe.Pointer(db + 448 + 16 + 2*4)) + 1
		}
	}
	return _dbMallocRawFinish(tls, db, n)
}

func _sqlite3DbRealloc(tls *libc.TLS, db uintptr, p uintptr, n Tu64) (r uintptr) {
	if p == 0 {
		return _sqlite3DbMallocRawNN(tls, db, n)
	}
	if uint64(p) < uint64((*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FpEnd) {
		if uint64(p) >= uint64((*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FpMiddle) {
			if n <= 128 {
				return p
			}
		} else {
			if uint64(p) >= uint64((*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FpStart) {
				if n <= uint64((*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FszTrue) {
					return p
				}
			}
		}
	}
	return _dbReallocFinish(tls, db, p, n)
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

func _sqlite3FunctionSearch(tls *libc.TLS, h int32, zFunc uintptr) (r uintptr) {
	var p uintptr
	p = *(*uintptr)(unsafe.Pointer(uintptr(unsafe.Pointer(&_sqlite3BuiltinFunctions)) + uintptr(h)*8))
	for {
		if !(p != 0) {
			break
		}
		if _sqlite3StrICmp(tls, (*TFuncDef)(unsafe.Pointer(p)).FzName, zFunc) == 0 {
			return p
		}
		goto _1
	_1:
		;
		p = *(*uintptr)(unsafe.Pointer(p + 64))
	}
	return uintptr(0)
}

func _sqlite3GetTempRange(tls *libc.TLS, pParse uintptr, nReg int32) (r int32) {
	var i, n int32
	if nReg == 1 {
		return _sqlite3GetTempReg(tls, pParse)
	}
	i = (*TParse)(unsafe.Pointer(pParse)).FiRangeReg
	n = (*TParse)(unsafe.Pointer(pParse)).FnRangeReg
	if nReg <= n {
		*(*int32)(unsafe.Pointer(pParse + 48)) += nReg
		*(*int32)(unsafe.Pointer(pParse + 44)) -= nReg
	} else {
		i = (*TParse)(unsafe.Pointer(pParse)).FnMem + 1
		*(*int32)(unsafe.Pointer(pParse + 60)) += nReg
	}
	return i
}

func _sqlite3NameFromToken(tls *libc.TLS, db uintptr, pName unsafe.Pointer) (r uintptr) {
	var zName uintptr
	if pName != nil {
		zName = _sqlite3DbStrNDup(tls, db, *(*uintptr)(pName), uint64(*(*uint32)(unsafe.Add(pName, 8))))
		_sqlite3Dequote(tls, zName)
	} else {
		zName = uintptr(0)
	}
	return zName
}

func _sqlite3PCacheBufferSetup(tls *libc.TLS, pBuf uintptr, sz int32, n int32) {
	var p uintptr
	var v1 int32
	if libc.AtomicLoadPInt32(uintptr(unsafe.Pointer(&_pcache1_g))+80) != 0 {
		if pBuf == 0 {
			v1 = int32(0)
			n = v1
			sz = v1
		}
		if n == 0 {
			sz = 0
		}
		sz = sz & int32(-8)
		_pcache1_g.FszSlot = sz
		v1 = n
		_pcache1_g.FnFreeSlot = v1
		_pcache1_g.FnSlot = v1
		if n > 90 {
			v1 = int32(10)
		} else {
			v1 = n/10 + 1
		}
		_pcache1_g.FnReserve = v1
		_pcache1_g.FpStart = pBuf
		_pcache1_g.FpFree = uintptr(0)
		libc.AtomicStoreNInt32(uintptr(unsafe.Pointer(&_pcache1_g))+140, int32(0), int32(0))
		for {
			v1 = n
			n = n - 1
			if !(v1 != 0) {
				break
			}
			p = pBuf
			(*TPgFreeslot)(unsafe.Pointer(p)).FpNext = _pcache1_g.FpFree
			_pcache1_g.FpFree = p
			pBuf = pBuf + uintptr(sz)
		}
		_pcache1_g.FpEnd = pBuf
	}
}

func _sqlite3RecordErrorByteOffset(tls *libc.TLS, db uintptr, z uintptr) {
	var pParse, zEnd, zText uintptr
	if db == 0 {
		return
	}
	if (*Tsqlite3)(unsafe.Pointer(db)).FerrByteOffset != -int32(2) {
		return
	}
	pParse = (*Tsqlite3)(unsafe.Pointer(db)).FpParse
	if pParse == 0 {
		return
	}
	zText = (*TParse)(unsafe.Pointer(pParse)).FzTail
	if zText == 0 {
		return
	}
	zEnd = zText + uintptr(libc.Xstrlen(tls, zText))
	if uint64(z) >= uint64(zText) && uint64(z) < uint64(zEnd) {
		(*Tsqlite3)(unsafe.Pointer(db)).FerrByteOffset = int32(int64(z) - int64(zText))
	}
}

func _sqlite3SchemaToIndex(tls *libc.TLS, db uintptr, pSchema uintptr) (r int32) {
	var i int32
	i = -int32(32768)
	if pSchema != 0 {
		i = 0
		for {
			if !(int32(1) != 0) {
				break
			}
			if (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(i)*32))).FpSchema == pSchema {
				break
			}
			goto _1
		_1:
			;
			i = i + 1
		}
	}
	return i
}

func _sqlite3StatusDown(tls *libc.TLS, op int32, N int32) {
	*(*Tsqlite3StatValueType)(unsafe.Pointer(uintptr(unsafe.Pointer(&_sqlite3Stat)) + uintptr(op)*8)) -= int64(N)
}

func _sqlite3StatusHighwater(tls *libc.TLS, op int32, X int32) {
	var newValue Tsqlite3StatValueType
	newValue = int64(X)
	if newValue > *(*Tsqlite3StatValueType)(unsafe.Pointer(uintptr(unsafe.Pointer(&_sqlite3Stat)) + 80 + uintptr(op)*8)) {
		*(*Tsqlite3StatValueType)(unsafe.Pointer(uintptr(unsafe.Pointer(&_sqlite3Stat)) + 80 + uintptr(op)*8)) = newValue
	}
}

func _sqlite3StatusUp(tls *libc.TLS, op int32, N int32) {
	*(*Tsqlite3StatValueType)(unsafe.Pointer(uintptr(unsafe.Pointer(&_sqlite3Stat)) + uintptr(op)*8)) += int64(N)
	if *(*Tsqlite3StatValueType)(unsafe.Pointer(uintptr(unsafe.Pointer(&_sqlite3Stat)) + uintptr(op)*8)) > *(*Tsqlite3StatValueType)(unsafe.Pointer(uintptr(unsafe.Pointer(&_sqlite3Stat)) + 80 + uintptr(op)*8)) {
		*(*Tsqlite3StatValueType)(unsafe.Pointer(uintptr(unsafe.Pointer(&_sqlite3Stat)) + 80 + uintptr(op)*8)) = *(*Tsqlite3StatValueType)(unsafe.Pointer(uintptr(unsafe.Pointer(&_sqlite3Stat)) + uintptr(op)*8))
	}
}

func _sqlite3StatusValue(tls *libc.TLS, op int32) (r Tsqlite3_int64) {
	return *(*Tsqlite3StatValueType)(unsafe.Pointer(uintptr(unsafe.Pointer(&_sqlite3Stat)) + uintptr(op)*8))
}

func _sqlite3VdbeChangeP5(tls *libc.TLS, p uintptr, p5 Tu16) {
	if (*TVdbe)(unsafe.Pointer(p)).FnOp > 0 {
		(*(*TOp)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FaOp + uintptr((*TVdbe)(unsafe.Pointer(p)).FnOp-1)*24))).Fp5 = p5
	}
}

func _sqlite3VdbeGetOp(tls *libc.TLS, p uintptr, addr int32) (r uintptr) {
	if (*Tsqlite3)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).Fdb)).FmallocFailed != 0 {
		return uintptr(unsafe.Pointer(&_dummy))
	} else {
		return (*TVdbe)(unsafe.Pointer(p)).FaOp + uintptr(addr)*24
	}
	return r
}

func _sqlite3VdbeMakeLabel(tls *libc.TLS, pParse unsafe.Pointer) (r int32) {
	var v1 int32
	var v2 unsafe.Pointer
	v2 = unsafe.Add(pParse, 76)
	*(*int32)(v2) = *(*int32)(v2) - 1
	v1 = *(*int32)(v2)
	return v1
}

func _sqlite3VdbeMemClearAndResize(tls *libc.TLS, pMem uintptr, szNew int32) (r int32) {
	var v1 uintptr
	if (*TMem)(unsafe.Pointer(pMem)).FszMalloc < szNew {
		return _sqlite3VdbeMemGrow(tls, pMem, szNew, 0)
	}
	(*TMem)(unsafe.Pointer(pMem)).Fz = (*TMem)(unsafe.Pointer(pMem)).FzMalloc
	v1 = pMem + 20
	*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) & int32(45))
	return SQLITE_OK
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

type TMemValue = struct {
	Fi      [0]Ti64
	FnZero  [0]int32
	FzPType [0]uintptr
	FpDef   [0]uintptr
	Fr      float64
}

type TPragmaName = struct {
	FzName      uintptr
	FePragTyp   Tu8
	FmPragFlg   Tu8
	FiPragCName Tu8
	FnPragCName Tu8
	FiArg       Tu64
}

type TRCStr = struct{ FnRCRef Tu64 }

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

type TWhereLevel = struct {
	FiLeftJoin   int32
	FiTabCur     int32
	FiIdxCur     int32
	FaddrBrk     int32
	FaddrHalt    int32
	FaddrNxt     int32
	FaddrSkip    int32
	FaddrCont    int32
	FaddrFirst   int32
	FaddrBody    int32
	FregBignull  int32
	FaddrBignull int32
	FregFilter   int32
	FpRJ         uintptr
	FiFrom       Tu8
	Fop          Tu8
	Fp3          Tu8
	Fp5          Tu8
	Fp1          int32
	Fp2          int32
	Fu           struct {
		FpCoveringIdx [0]uintptr
		Fin           struct {
			FnIn     int32
			FaInLoop uintptr
		}
	}
	FpWLoop   uintptr
	FnotReady TBitmask
}

type TWhereLoop = struct {
	Fprereq   TBitmask
	FmaskSelf TBitmask
	FiTab     Tu8
	FiSortIdx Tu8
	FrSetup   TLogEst
	FrRun     TLogEst
	FnOut     TLogEst
	Fu        struct {
		Fvtab [0]struct {
			FidxNum    int32
			F__ccgo4   uint8
			FisOrdered Ti8
			FomitMask  Tu16
			FidxStr    uintptr
			FmHandleIn Tu32
		}
		Fbtree struct {
			FnEq          Tu16
			FnBtm         Tu16
			FnTop         Tu16
			FnDistinctCol Tu16
			FpIndex       uintptr
			FpOrderBy     uintptr
		}
	}
	FwsFlags     Tu32
	FnLTerm      Tu16
	FnSkip       Tu16
	FnLSlot      Tu16
	FaLTerm      uintptr
	FpNextLoop   uintptr
	FaLTermSpace [3]uintptr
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

type Tpid_t = int32

func _compare2pow63(tls *libc.TLS, zNum uintptr, incr int32) (r int32) {
	var c, i int32
	var pow63 uintptr
	c = 0
	pow63 = __ccgo_ts + 1837
	i = 0
	for {
		if !(c == 0 && i < 18) {
			break
		}
		c = (int32(*(*int8)(unsafe.Pointer(zNum + uintptr(i*incr)))) - int32(*(*int8)(unsafe.Pointer(pow63 + uintptr(i))))) * 10
		goto _1
	_1:
		;
		i = i + 1
	}
	if c == 0 {
		c = int32(*(*int8)(unsafe.Pointer(zNum + uintptr(int32(18)*incr)))) - 56
	}
	return c
}

type Tmode_t = uint16

var _azTypes = [5]uintptr{0: __ccgo_ts + 1192, 1: __ccgo_ts + 1204, 2: __ccgo_ts + 1209, 3: __ccgo_ts + 1187, 4: __ccgo_ts + 1744}

var _sqlite3StdType = [6]uintptr{0: __ccgo_ts + 1183, 1: __ccgo_ts + 1187, 2: __ccgo_ts + 1192, 3: __ccgo_ts + 1196, 4: __ccgo_ts + 1204, 5: __ccgo_ts + 1209}

var _sqlite3azCompileOpt = [57]uintptr{0: __ccgo_ts, 1: __ccgo_ts + 20, 2: __ccgo_ts + 42, 3: __ccgo_ts + 61, 4: __ccgo_ts + 86, 5: __ccgo_ts + 108, 6: __ccgo_ts + 138, 7: __ccgo_ts + 158, 8: __ccgo_ts + 178, 9: __ccgo_ts + 201, 10: __ccgo_ts + 226, 11: __ccgo_ts + 253, 12: __ccgo_ts + 278, 13: __ccgo_ts + 300, 14: __ccgo_ts + 332, 15: __ccgo_ts + 358, 16: __ccgo_ts + 383, 17: __ccgo_ts + 404, 18: __ccgo_ts + 422, 19: __ccgo_ts + 445, 20: __ccgo_ts + 464, 21: __ccgo_ts + 483, 22: __ccgo_ts + 495, 23: __ccgo_ts + 510, 24: __ccgo_ts + 532, 25: __ccgo_ts + 557, 26: __ccgo_ts + 580, 27: __ccgo_ts + 602, 28: __ccgo_ts + 613, 29: __ccgo_ts + 626, 30: __ccgo_ts + 641, 31: __ccgo_ts + 657, 32: __ccgo_ts + 670, 33: __ccgo_ts + 691, 34: __ccgo_ts + 715, 35: __ccgo_ts + 738, 36: __ccgo_ts + 754, 37: __ccgo_ts + 770, 38: __ccgo_ts + 794, 39: __ccgo_ts + 821, 40: __ccgo_ts + 841, 41: __ccgo_ts + 863, 42: __ccgo_ts + 885, 43: __ccgo_ts + 915, 44: __ccgo_ts + 940, 45: __ccgo_ts + 966, 46: __ccgo_ts + 986, 47: __ccgo_ts + 1006, 48: __ccgo_ts + 1032, 49: __ccgo_ts + 1055, 50: __ccgo_ts + 1081, 51: __ccgo_ts + 1103, 52: __ccgo_ts + 1124, 53: __ccgo_ts + 1135, 54: __ccgo_ts + 1143, 55: __ccgo_ts + 1157, 56: __ccgo_ts + 1170}

const SQLITE_MAX_MMAP_SIZE = 2147418112

var _sqlite3Config = TSqlite3Config{FbCoreMutex: uint8(1), FbFullMutex: libc.BoolUint8(true), FbUseCis: uint8(SQLITE_ALLOW_COVERING_INDEX_SCAN), FbExtraSchemaChecks: uint8(1), FmxStrlen: int32(0x7ffffffe), FszLookaside: int32(1200), FnLookaside: int32(40), FnStmtSpill: int32(65536), FmxMmap: int64(SQLITE_MAX_MMAP_SIZE), FnPage: int32(SQLITE_DEFAULT_PCACHE_INITSZ), FszPma: uint32(SQLITE_SORTER_PMASZ), FmxMemdbSize: int64(SQLITE_MEMDB_DEFAULT_MAXSIZE), FiOnceResetThreshold: int32(0x7ffffffe), FszSorterRef: uint32(SQLITE_DEFAULT_SORTERREF_SIZE)}

type TFpDecode = struct {
	Fn         int32
	FiDP       int32
	Fz         uintptr
	FzBuf      [21]int8
	Fsign      int8
	FisSpecial int8
}

type TNanInfName = struct {
	Fc1     int8
	Fc2     int8
	Fn      int8
	FeType  int8
	FnRepl  int8
	FzMatch uintptr
	FzRepl  uintptr
}

type Tet_info = struct {
	Ffmttype int8
	Fbase    TetByte
	Fflags   TetByte
	Ftype1   TetByte
	Fcharset TetByte
	Fprefix  TetByte
	FiNxt    int8
}

func Xsqlite3_snprintf(tls *libc.TLS, n int32, zBuf uintptr, zFormat uintptr, va uintptr) (r uintptr) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var ap Tva_list
	var _ TStrAccum
	if n <= 0 {
		return zBuf
	}
	_sqlite3StrAccumInit(tls, unsafe.Pointer(bp), uintptr(0), zBuf, n, 0)
	ap = va
	Xsqlite3_str_vappendf(tls, bp, zFormat, ap)
	*(*int8)(unsafe.Pointer(zBuf + uintptr((*(*TStrAccum)(unsafe.Pointer(bp))).FnChar))) = 0
	return zBuf
}

func Xsqlite3_str_value(tls *libc.TLS, p uintptr) (r uintptr) {
	if p == 0 || (*Tsqlite3_str)(unsafe.Pointer(p)).FnChar == 0 {
		return uintptr(0)
	}
	*(*int8)(unsafe.Pointer((*Tsqlite3_str)(unsafe.Pointer(p)).FzText + uintptr((*Tsqlite3_str)(unsafe.Pointer(p)).FnChar))) = 0
	return (*Tsqlite3_str)(unsafe.Pointer(p)).FzText
}

var _aDigits = [33]int8{48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 65, 66, 67, 68, 69, 70, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 97, 98, 99, 100, 101, 102}

var _aHex = [17]int8{'0', '1', '2', '3', '4', '5', '6', '7', '8', '9', 'a', 'b', 'c', 'd', 'e', 'f'}

var _aPrefix = [7]int8{'-', 'x', '0', 0, 'X', '0'}

var _aSpecial = [32]int8{8: int8('b'), 9: int8('t'), 10: int8('n'), 12: int8('f'), 13: int8('r')}

var _aXformType = [6]struct {
	FnName  Tu8
	FzName  [7]int8
	FrLimit float32
	FrXform float32
}{0: {FnName: uint8(6), FzName: [7]int8{'s', 'e', 'c', 'o', 'n', 'd'}, FrLimit: float32(4.6427e+14), FrXform: float32(1)}, 1: {FnName: uint8(6), FzName: [7]int8{'m', 'i', 'n', 'u', 't', 'e'}, FrLimit: float32(7.7379e+12), FrXform: float32(60)}, 2: {FnName: uint8(4), FzName: [7]int8{'h', 'o', 'u', 'r'}, FrLimit: float32(1.2897e+11), FrXform: float32(3600)}, 3: {FnName: uint8(3), FzName: [7]int8{'d', 'a', 'y'}, FrLimit: float32(5.373485e+06), FrXform: float32(86400)}, 4: {FnName: uint8(5), FzName: [7]int8{'m', 'o', 'n', 't', 'h'}, FrLimit: float32(176546), FrXform: float32(2.592e+06)}, 5: {FnName: uint8(4), FzName: [7]int8{'y', 'e', 'a', 'r'}, FrLimit: float32(14713), FrXform: float32(3.1536e+07)}}

var _cume_distName = [10]int8{'c', 'u', 'm', 'e', '_', 'd', 'i', 's', 't'}

var _dense_rankName = [11]int8{'d', 'e', 'n', 's', 'e', '_', 'r', 'a', 'n', 'k'}

var _first_valueName = [12]int8{'f', 'i', 'r', 's', 't', '_', 'v', 'a', 'l', 'u', 'e'}

var _fmtinfo = [25]Tet_info{0: {Ffmttype: int8('d'), Fbase: uint8(10), Fflags: uint8(1), Ftype1: uint8(etDECIMAL)}, 1: {Ffmttype: int8('e'), Fflags: uint8(1), Ftype1: uint8(etEXP), Fcharset: uint8(30)}, 2: {Ffmttype: int8('f'), Fflags: uint8(1), Ftype1: uint8(etFLOAT)}, 3: {Ffmttype: int8('g'), Fflags: uint8(1), Ftype1: uint8(etGENERIC), Fcharset: uint8(30)}, 4: {Ffmttype: int8('j'), Ftype1: uint8(etESCAPE_j)}, 5: {Ffmttype: int8('i'), Fbase: uint8(10), Fflags: uint8(1), Ftype1: uint8(etDECIMAL)}, 6: {Ffmttype: int8('Q'), Fflags: uint8(4), Ftype1: uint8(etESCAPE_Q), FiNxt: int8(4)}, 7: {Ffmttype: int8('p'), Fbase: uint8(16), Ftype1: uint8(etPOINTER), Fprefix: uint8(1)}, 8: {Ffmttype: int8('S'), Ftype1: uint8(etSRCITEM)}, 9: {Ffmttype: int8('T'), Ftype1: uint8(etTOKEN)}, 10: {Ffmttype: int8('n'), Ftype1: uint8(etSIZE)}, 11: {Ffmttype: int8('o'), Fbase: uint8(8), Fprefix: uint8(2)}, 12: {Ffmttype: int8('%'), Ftype1: uint8(etPERCENT), FiNxt: int8(7)}, 13: {Ffmttype: int8('q'), Fflags: uint8(4), Ftype1: uint8(etESCAPE_q), FiNxt: int8(16)}, 14: {Ffmttype: int8('r'), Fbase: uint8(10), Fflags: uint8(1), Ftype1: uint8(etORDINAL)}, 15: {Ffmttype: int8('s'), Fflags: uint8(4), Ftype1: uint8(etSTRING)}, 16: {Ffmttype: int8('X'), Fbase: uint8(16), Fprefix: uint8(4)}, 17: {Ffmttype: int8('u'), Fbase: uint8(10), Ftype1: uint8(etDECIMAL)}, 18: {Ffmttype: int8('w'), Fflags: uint8(4), Ftype1: uint8(etESCAPE_w)}, 19: {Ffmttype: int8('E'), Fflags: uint8(1), Ftype1: uint8(etEXP), Fcharset: uint8(14), FiNxt: int8(18)}, 20: {Ffmttype: int8('x'), Fbase: uint8(16), Fcharset: uint8(16), Fprefix: uint8(1)}, 21: {Ffmttype: int8('G'), Fflags: uint8(1), Ftype1: uint8(etGENERIC), Fcharset: uint8(14)}, 22: {Ffmttype: int8('z'), Fflags: uint8(4), Ftype1: uint8(etDYNSTRING)}, 23: {Ffmttype: int8('J'), Ftype1: uint8(etESCAPE_J)}, 24: {Ffmttype: int8('c'), Ftype1: uint8(etCHARX), FiNxt: int8(23)}}

var _geopolyIsSpace = [256]int8{9: int8(1), 10: int8(1), 13: int8(1), 32: int8(1)}

var _hexdigits = [16]int8{0: int8('0'), 1: int8('1'), 2: int8('2'), 3: int8('3'), 4: int8('4'), 5: int8('5'), 6: int8('6'), 7: int8('7'), 8: int8('8'), 9: int8('9'), 10: int8('A'), 11: int8('B'), 12: int8('C'), 13: int8('D'), 14: int8('E'), 15: int8('F')}

var _jsonIsOk = [256]int8{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 1, 0, 1, 1, 1, 1, 0, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 0, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1}

var _jsonIsSpace = [256]int8{9: int8(1), 10: int8(1), 13: int8(1), 32: int8(1)}

var _jsonSpaces = [5]int8{9, 10, 13, ' '}

var _lagName = [4]int8{'l', 'a', 'g'}

var _last_valueName = [11]int8{'l', 'a', 's', 't', '_', 'v', 'a', 'l', 'u', 'e'}

var _leadName = [5]int8{'l', 'e', 'a', 'd'}

var _nth_valueName = [10]int8{'n', 't', 'h', '_', 'v', 'a', 'l', 'u', 'e'}

var _ntileName = [6]int8{'n', 't', 'i', 'l', 'e'}

var _nullRow = [6]int8{0: int8(6)}

var _percent_rankName = [13]int8{'p', 'e', 'r', 'c', 'e', 'n', 't', '_', 'r', 'a', 'n', 'k'}

var _rankName = [5]int8{'r', 'a', 'n', 'k'}

var _row_numberName = [11]int8{'r', 'o', 'w', '_', 'n', 'u', 'm', 'b', 'e', 'r'}

var _sqlite3DigitPairs = *(*struct {
	FforceAlignment [0]int16
	Fa              [201]int8
	F__ccgo_pad2    [1]byte
})(unsafe.Pointer(&struct {
	f [201]int8
	_ [1]byte
}{f: [201]int8{48, 48, 48, 49, 48, 50, 48, 51, 48, 52, 48, 53, 48, 54, 48, 55, 48, 56, 48, 57, 49, 48, 49, 49, 49, 50, 49, 51, 49, 52, 49, 53, 49, 54, 49, 55, 49, 56, 49, 57, 50, 48, 50, 49, 50, 50, 50, 51, 50, 52, 50, 53, 50, 54, 50, 55, 50, 56, 50, 57, 51, 48, 51, 49, 51, 50, 51, 51, 51, 52, 51, 53, 51, 54, 51, 55, 51, 56, 51, 57, 52, 48, 52, 49, 52, 50, 52, 51, 52, 52, 52, 53, 52, 54, 52, 55, 52, 56, 52, 57, 53, 48, 53, 49, 53, 50, 53, 51, 53, 52, 53, 53, 53, 54, 53, 55, 53, 56, 53, 57, 54, 48, 54, 49, 54, 50, 54, 51, 54, 52, 54, 53, 54, 54, 54, 55, 54, 56, 54, 57, 55, 48, 55, 49, 55, 50, 55, 51, 55, 52, 55, 53, 55, 54, 55, 55, 55, 56, 55, 57, 56, 48, 56, 49, 56, 50, 56, 51, 56, 52, 56, 53, 56, 54, 56, 55, 56, 56, 56, 57, 57, 48, 57, 49, 57, 50, 57, 51, 57, 52, 57, 53, 57, 54, 57, 55, 57, 56, 57, 57}}))

var _sqlite3StdTypeAffinity = [6]int8{0: int8(SQLITE_AFF_NUMERIC), 1: int8(SQLITE_AFF_BLOB), 2: int8(SQLITE_AFF_INTEGER), 3: int8(SQLITE_AFF_INTEGER), 4: int8(SQLITE_AFF_REAL), 5: int8(SQLITE_AFF_TEXT)}

var _sqlite3StrBINARY = [7]int8{'B', 'I', 'N', 'A', 'R', 'Y'}

var _statMutex = [10]int8{1: int8(1), 2: int8(1), 7: int8(1)}

var _zAff = [10]int8{'B', 0, 'C', 0, 'D', 0, 'E', 0, 'F'}

var _zDbstatSchema = [258]int8{67, 82, 69, 65, 84, 69, 32, 84, 65, 66, 76, 69, 32, 120, 40, 32, 110, 97, 109, 101, 32, 32, 32, 32, 32, 32, 32, 84, 69, 88, 84, 44, 32, 112, 97, 116, 104, 32, 32, 32, 32, 32, 32, 32, 84, 69, 88, 84, 44, 32, 112, 97, 103, 101, 110, 111, 32, 32, 32, 32, 32, 73, 78, 84, 69, 71, 69, 82, 44, 32, 112, 97, 103, 101, 116, 121, 112, 101, 32, 32, 32, 84, 69, 88, 84, 44, 32, 110, 99, 101, 108, 108, 32, 32, 32, 32, 32, 32, 73, 78, 84, 69, 71, 69, 82, 44, 32, 112, 97, 121, 108, 111, 97, 100, 32, 32, 32, 32, 73, 78, 84, 69, 71, 69, 82, 44, 32, 117, 110, 117, 115, 101, 100, 32, 32, 32, 32, 32, 73, 78, 84, 69, 71, 69, 82, 44, 32, 109, 120, 95, 112, 97, 121, 108, 111, 97, 100, 32, 73, 78, 84, 69, 71, 69, 82, 44, 32, 112, 103, 111, 102, 102, 115, 101, 116, 32, 32, 32, 73, 78, 84, 69, 71, 69, 82, 44, 32, 112, 103, 115, 105, 122, 101, 32, 32, 32, 32, 32, 73, 78, 84, 69, 71, 69, 82, 44, 32, 115, 99, 104, 101, 109, 97, 32, 32, 32, 32, 32, 84, 69, 88, 84, 32, 72, 73, 68, 68, 69, 78, 44, 32, 97, 103, 103, 114, 101, 103, 97, 116, 101, 32, 32, 66, 79, 79, 76, 69, 65, 78, 32, 72, 73, 68, 68, 69, 78, 41}

var _zFake = [8]int8{}

var _zKWText = [666]int8{82, 69, 73, 78, 68, 69, 88, 69, 68, 69, 83, 67, 65, 80, 69, 65, 67, 72, 69, 67, 75, 69, 89, 66, 69, 70, 79, 82, 69, 73, 71, 78, 79, 82, 69, 71, 69, 88, 80, 76, 65, 73, 78, 83, 84, 69, 65, 68, 68, 65, 84, 65, 66, 65, 83, 69, 76, 69, 67, 84, 65, 66, 76, 69, 70, 84, 72, 69, 78, 68, 69, 70, 69, 82, 82, 65, 66, 76, 69, 76, 83, 69, 88, 67, 76, 85, 68, 69, 76, 69, 84, 69, 77, 80, 79, 82, 65, 82, 89, 73, 83, 78, 85, 76, 76, 83, 65, 86, 69, 80, 79, 73, 78, 84, 69, 82, 83, 69, 67, 84, 73, 69, 83, 78, 79, 84, 78, 85, 76, 76, 73, 75, 69, 88, 67, 69, 80, 84, 82, 65, 78, 83, 65, 67, 84, 73, 79, 78, 65, 84, 85, 82, 65, 76, 84, 69, 82, 65, 73, 83, 69, 88, 67, 76, 85, 83, 73, 86, 69, 88, 73, 83, 84, 83, 67, 79, 78, 83, 84, 82, 65, 73, 78, 84, 79, 70, 70, 83, 69, 84, 82, 73, 71, 71, 69, 82, 65, 78, 71, 69, 78, 69, 82, 65, 84, 69, 68, 69, 84, 65, 67, 72, 65, 86, 73, 78, 71, 76, 79, 66, 69, 71, 73, 78, 78, 69, 82, 69, 70, 69, 82, 69, 78, 67, 69, 83, 85, 78, 73, 81, 85, 69, 82, 89, 87, 73, 84, 72, 79, 85, 84, 69, 82, 69, 76, 69, 65, 83, 69, 65, 84, 84, 65, 67, 72, 66, 69, 84, 87, 69, 69, 78, 79, 84, 72, 73, 78, 71, 82, 79, 85, 80, 83, 67, 65, 83, 67, 65, 68, 69, 70, 65, 85, 76, 84, 67, 65, 83, 69, 67, 79, 76, 76, 65, 84, 69, 67, 82, 69, 65, 84, 69, 67, 85, 82, 82, 69, 78, 84, 95, 68, 65, 84, 69, 73, 77, 77, 69, 68, 73, 65, 84, 69, 74, 79, 73, 78, 83, 69, 82, 84, 77, 65, 84, 67, 72, 80, 76, 65, 78, 65, 76, 89, 90, 69, 80, 82, 65, 71, 77, 65, 84, 69, 82, 73, 65, 76, 73, 90, 69, 68, 69, 70, 69, 82, 82, 69, 68, 73, 83, 84, 73, 78, 67, 84, 85, 80, 68, 65, 84, 69, 86, 65, 76, 85, 69, 83, 86, 73, 82, 84, 85, 65, 76, 87, 65, 89, 83, 87, 72, 69, 78, 87, 72, 69, 82, 69, 67, 85, 82, 83, 73, 86, 69, 65, 66, 79, 82, 84, 65, 70, 84, 69, 82, 69, 78, 65, 77, 69, 65, 78, 68, 82, 79, 80, 65, 82, 84, 73, 84, 73, 79, 78, 65, 85, 84, 79, 73, 78, 67, 82, 69, 77, 69, 78, 84, 67, 65, 83, 84, 67, 79, 76, 85, 77, 78, 67, 79, 77, 77, 73, 84, 67, 79, 78, 70, 76, 73, 67, 84, 67, 82, 79, 83, 83, 67, 85, 82, 82, 69, 78, 84, 95, 84, 73, 77, 69, 83, 84, 65, 77, 80, 82, 69, 67, 69, 68, 73, 78, 71, 70, 65, 73, 76, 65, 83, 84, 70, 73, 76, 84, 69, 82, 69, 80, 76, 65, 67, 69, 70, 73, 82, 83, 84, 70, 79, 76, 76, 79, 87, 73, 78, 71, 70, 82, 79, 77, 70, 85, 76, 76, 73, 77, 73, 84, 73, 70, 79, 82, 68, 69, 82, 69, 83, 84, 82, 73, 67, 84, 79, 84, 72, 69, 82, 83, 79, 86, 69, 82, 69, 84, 85, 82, 78, 73, 78, 71, 82, 73, 71, 72, 84, 82, 79, 76, 76, 66, 65, 67, 75, 82, 79, 87, 83, 85, 78, 66, 79, 85, 78, 68, 69, 68, 85, 78, 73, 79, 78, 85, 83, 73, 78, 71, 86, 65, 67, 85, 85, 77, 86, 73, 69, 87, 73, 78, 68, 79, 87, 66, 89, 73, 78, 73, 84, 73, 65, 76, 76, 89, 80, 82, 73, 77, 65, 82, 89}

var _zKeyText = [34]int8{110, 97, 116, 117, 114, 97, 108, 101, 102, 116, 111, 117, 116, 101, 114, 105, 103, 104, 116, 102, 117, 108, 108, 105, 110, 110, 101, 114, 99, 114, 111, 115, 115}

var _zMagicHeader = [16]int8{'S', 'Q', 'L', 'i', 't', 'e', ' ', 'f', 'o', 'r', 'm', 'a', 't', ' ', '3'}

var _zOrd = [9]int8{'t', 'h', 's', 't', 'n', 'd', 'r', 'd'}

var _zText = [25]int8{'o', 'n', 'o', 'f', 'f', 'a', 'l', 's', 'e', 'y', 'e', 's', 't', 'r', 'u', 'e', 'x', 't', 'r', 'a', 'f', 'u', 'l', 'l'}

var _zeroHdr = [28]int8{}

const SEEK_SET = 0

func _sqlite3Put4byte(tls *libc.TLS, p unsafe.Pointer, v Tu32) {
	*(*uint8)(p) = uint8(v >> int32(24))
	*(*uint8)(unsafe.Add(p, 1)) = uint8(v >> int32(16))
	*(*uint8)(unsafe.Add(p, 2)) = uint8(v >> int32(8))
	*(*uint8)(unsafe.Add(p, 3)) = uint8(v)
}

func _mallocWithAlarm(tls *libc.TLS, n int32, pp unsafe.Pointer) {
	var nFull int32
	var nUsed Tsqlite3_int64
	var p uintptr
	nFull = (*(*func(*libc.TLS, int32) int32)(unsafe.Pointer(&struct{ uintptr }{_sqlite3Config.Fm.FxRoundup})))(tls, n)
	_sqlite3StatusHighwater(tls, int32(SQLITE_STATUS_MALLOC_SIZE), n)
	if _mem0.FalarmThreshold > 0 {
		nUsed = _sqlite3StatusValue(tls, SQLITE_STATUS_MEMORY_USED)
		if nUsed >= _mem0.FalarmThreshold-int64(nFull) {
			libc.AtomicStoreNInt32(uintptr(unsafe.Pointer(&_mem0))+24, int32(1), int32(0))
			_sqlite3MallocAlarm(tls, nFull)
			if _mem0.FhardLimit != 0 {
				nUsed = _sqlite3StatusValue(tls, SQLITE_STATUS_MEMORY_USED)
				if nUsed >= _mem0.FhardLimit-int64(nFull) {
					*(*uintptr)(pp) = uintptr(0)
					return
				}
			}
		} else {
			libc.AtomicStoreNInt32(uintptr(unsafe.Pointer(&_mem0))+24, int32(0), int32(0))
		}
	}
	p = (*(*func(*libc.TLS, int32) uintptr)(unsafe.Pointer(&struct{ uintptr }{_sqlite3Config.Fm.FxMalloc})))(tls, nFull)
	if p == 0 && _mem0.FalarmThreshold > 0 {
		_sqlite3MallocAlarm(tls, nFull)
		p = (*(*func(*libc.TLS, int32) uintptr)(unsafe.Pointer(&struct{ uintptr }{_sqlite3Config.Fm.FxMalloc})))(tls, nFull)
	}
	if p != 0 {
		nFull = _sqlite3MallocSize(tls, p)
		_sqlite3StatusUp(tls, SQLITE_STATUS_MEMORY_USED, nFull)
		_sqlite3StatusUp(tls, int32(SQLITE_STATUS_MALLOC_COUNT), int32(1))
	}
	*(*uintptr)(pp) = p
}

var _S = int32(1)

func _sqlite3Multiply128(tls *libc.TLS, a Tu64, b Tu64, pLo unsafe.Pointer) (r Tu64) {
	var a0, a0b0, a0b1, a1, a1b0, a1b1, b0, b1, t Tu64
	a0 = uint64(uint32(a))
	a1 = a >> 32
	b0 = uint64(uint32(b))
	b1 = b >> 32
	a0b0 = a0 * b0
	a1b1 = a1 * b1
	a0b1 = a0 * b1
	a1b0 = a1 * b0
	t = a0b0>>int32(32) + uint64(uint32(a0b1)) + uint64(uint32(a1b0))
	*(*Tu64)(pLo) = a0b0&4294967295 | t<<int32(32)
	return a1b1 + a0b1>>int32(32) + a1b0>>int32(32) + t>>int32(32)
}
