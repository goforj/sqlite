//go:build linux && arm64

// Code generated from modernc.org/sqlite v1.63.0. DO NOT EDIT.
package sqlpart6

import (
	libc "modernc.org/libc"
	unsafe "unsafe"
)

var _ unsafe.Pointer

func callbackXsqlite3_close() func(tls *libc.TLS, db uintptr) (r int32)    { return Xsqlite3_close }
func callbackXsqlite3_close_v2() func(tls *libc.TLS, db uintptr) (r int32) { return Xsqlite3_close_v2 }
func callbackXsqlite3_column_type() func(tls *libc.TLS, pStmt uintptr, i int32) (r int32) {
	return Xsqlite3_column_type
}
func callbackXsqlite3_create_collation() func(tls *libc.TLS, db uintptr, zName uintptr, enc int32, pCtx uintptr, __ccgo_fp_xCompare uintptr) (r int32) {
	return Xsqlite3_create_collation
}
func callbackXsqlite3_create_function() func(tls *libc.TLS, db uintptr, zFunc uintptr, nArg int32, enc int32, p uintptr, __ccgo_fp_xSFunc uintptr, __ccgo_fp_xStep uintptr, __ccgo_fp_xFinal uintptr) (r int32) {
	return Xsqlite3_create_function
}
func callbackXsqlite3_create_function_v2() func(tls *libc.TLS, db uintptr, zFunc uintptr, nArg int32, enc int32, p uintptr, __ccgo_fp_xSFunc uintptr, __ccgo_fp_xStep uintptr, __ccgo_fp_xFinal uintptr, __ccgo_fp_xDestroy uintptr) (r int32) {
	return Xsqlite3_create_function_v2
}
func callbackXsqlite3_create_window_function() func(tls *libc.TLS, db uintptr, zFunc uintptr, nArg int32, enc int32, p uintptr, __ccgo_fp_xStep uintptr, __ccgo_fp_xFinal uintptr, __ccgo_fp_xValue uintptr, __ccgo_fp_xInverse uintptr, __ccgo_fp_xDestroy uintptr) (r int32) {
	return Xsqlite3_create_window_function
}
func callbackXsqlite3_db_mutex() func(tls *libc.TLS, db uintptr) (r uintptr) {
	return Xsqlite3_db_mutex
}
func callbackXsqlite3_last_insert_rowid() func(tls *libc.TLS, db uintptr) (r Tsqlite_int64) {
	return Xsqlite3_last_insert_rowid
}
func callbackXsqlite3_memory_highwater() func(tls *libc.TLS, resetFlag int32) (r Tsqlite3_int64) {
	return Xsqlite3_memory_highwater
}
func callbackXsqlite3_memory_used() func(tls *libc.TLS) (r Tsqlite3_int64) {
	return Xsqlite3_memory_used
}
func callbackXsqlite3_prepare16() func(tls *libc.TLS, db uintptr, zSql uintptr, nBytes int32, ppStmt uintptr, pzTail uintptr) (r int32) {
	return Xsqlite3_prepare16
}
func callbackXsqlite3_result_pointer() func(tls *libc.TLS, pCtx uintptr, pPtr uintptr, zPType uintptr, __ccgo_fp_xDestructor uintptr) {
	return Xsqlite3_result_pointer
}
func callbackXsqlite3_set_authorizer() func(tls *libc.TLS, db uintptr, __ccgo_fp_xAuth uintptr, pArg uintptr) (r int32) {
	return Xsqlite3_set_authorizer
}
func callbackXsqlite3_soft_heap_limit() func(tls *libc.TLS, n int32) { return Xsqlite3_soft_heap_limit }
func callbackXsqlite3_status() func(tls *libc.TLS, op int32, pCurrent uintptr, pHighwater uintptr, resetFlag int32) (r int32) {
	return Xsqlite3_status
}
func callbackXsqlite3_status64() func(tls *libc.TLS, op int32, pCurrent uintptr, pHighwater uintptr, resetFlag int32) int32 {
	return Xsqlite3_status64
}
func callbackXsqlite3_str_finish() func(tls *libc.TLS, p uintptr) (r uintptr) {
	return Xsqlite3_str_finish
}
func callbackXsqlite3_vtab_nochange() func(tls *libc.TLS, p uintptr) (r int32) {
	return Xsqlite3_vtab_nochange
}
func callback_sqlite3SelectWalkNoop() func(tls *libc.TLS, NotUsed uintptr, NotUsed2 uintptr) (r int32) {
	return _sqlite3SelectWalkNoop
}
func callbackXsqlite3_overload_function() func(tls *libc.TLS, db uintptr, zName uintptr, nArg int32) (r int32) {
	return Xsqlite3_overload_function
}
func callbackXsqlite3_create_collation16() func(tls *libc.TLS, db uintptr, zName uintptr, enc int32, pCtx uintptr, __ccgo_fp_xCompare uintptr) (r int32) {
	return Xsqlite3_create_collation16
}
func callbackXsqlite3_bind_pointer() func(tls *libc.TLS, pStmt uintptr, i int32, pPtr uintptr, zPTtype uintptr, __ccgo_fp_xDestructor uintptr) (r int32) {
	return Xsqlite3_bind_pointer
}
func callbackXsqlite3_value_pointer() func(tls *libc.TLS, pVal uintptr, zPType uintptr) (r uintptr) {
	return Xsqlite3_value_pointer
}
func callback_sqlite3BinaryCompare() func(tls *libc.TLS, NotUsed uintptr, nKey1 int32, pKey1 uintptr, nKey2 int32, pKey2 uintptr) (r int32) {
	return _sqlite3BinaryCompare
}
func callbackXsqlite3_column_count() func(tls *libc.TLS, pStmt uintptr) (r int32) {
	return Xsqlite3_column_count
}
func callbackXsqlite3_create_collation_v2() func(tls *libc.TLS, db uintptr, zName uintptr, enc int32, pCtx uintptr, __ccgo_fp_xCompare uintptr, __ccgo_fp_xDel uintptr) (r int32) {
	return Xsqlite3_create_collation_v2
}
func callbackXsqlite3_result_text16le() func(tls *libc.TLS, pCtx uintptr, z uintptr, n int32, __ccgo_fp_xDel uintptr) {
	return Xsqlite3_result_text16le
}
func callbackXsqlite3_value_nochange() func(tls *libc.TLS, pVal uintptr) (r int32) {
	return Xsqlite3_value_nochange
}
func callbackXsqlite3_vtab_config() func(tls *libc.TLS, db uintptr, op int32, va uintptr) (r int32) {
	return Xsqlite3_vtab_config
}
func callbackXsqlite3_expired() func(tls *libc.TLS, pStmt uintptr) (r int32) { return Xsqlite3_expired }
func callbackXsqlite3_interrupt() func(tls *libc.TLS, db uintptr)            { return Xsqlite3_interrupt }
func callbackXsqlite3_result_subtype() func(tls *libc.TLS, pCtx uintptr, eSubtype uint32) {
	return Xsqlite3_result_subtype
}
func callbackXsqlite3_vtab_collation() func(tls *libc.TLS, pIdxInfo uintptr, iCons int32) (r uintptr) {
	return Xsqlite3_vtab_collation
}
func callbackXsqlite3_vtab_rhs_value() func(tls *libc.TLS, pIdxInfo uintptr, iCons int32, ppVal uintptr) (r int32) {
	return Xsqlite3_vtab_rhs_value
}
func callbackXsqlite3_create_function16() func(tls *libc.TLS, db uintptr, zFunctionName uintptr, nArg int32, eTextRep int32, p uintptr, __ccgo_fp_xSFunc uintptr, __ccgo_fp_xStep uintptr, __ccgo_fp_xFinal uintptr) (r int32) {
	return Xsqlite3_create_function16
}
func callbackXsqlite3_soft_heap_limit64() func(tls *libc.TLS, n Tsqlite3_int64) (r Tsqlite3_int64) {
	return Xsqlite3_soft_heap_limit64
}

//go:linkname _sqlite3SafetyCheckSickOrOk goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3SafetyCheckSickOrOk
func _sqlite3SafetyCheckSickOrOk(tls *libc.TLS, db uintptr) (r int32)

//go:linkname _sqlite3ReportError goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ReportError
func _sqlite3ReportError(tls *libc.TLS, iErr int32, lineno int32, zType uintptr) (r int32)

//go:linkname __ccgo_ts goforj.dev/sqlite/internal/engine/sqlbase.__ccgo_ts
var __ccgo_ts uintptr

//go:linkname Xsqlite3_mutex_enter goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_mutex_enter
func Xsqlite3_mutex_enter(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3BtreeEnter goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3BtreeEnter
func _sqlite3BtreeEnter(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3VtabUnlock goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3VtabUnlock
func _sqlite3VtabUnlock(tls *libc.TLS, pVTab uintptr)

//go:linkname _sqlite3BtreeLeave goforj.dev/sqlite/internal/engine/sqlbase._sqlite3BtreeLeave
func _sqlite3BtreeLeave(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3DbFree__ccgo_gp goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbFree__ccgo_gp
func _sqlite3DbFree__ccgo_gp(tls *libc.TLS, db unsafe.Pointer, p uintptr)

//go:linkname _sqlite3ErrorWithMsg goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3ErrorWithMsg
func _sqlite3ErrorWithMsg(tls *libc.TLS, db uintptr, err_code int32, zFormat uintptr, va uintptr)

//go:linkname Xsqlite3_mutex_leave goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_mutex_leave
func Xsqlite3_mutex_leave(tls *libc.TLS, p uintptr)

//go:linkname Xsqlite3_free goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_free
func Xsqlite3_free(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3LeaveMutexAndCloseZombie goforj.dev/sqlite/internal/engine/sqlinit._sqlite3LeaveMutexAndCloseZombie
func _sqlite3LeaveMutexAndCloseZombie(tls *libc.TLS, db uintptr)

//go:linkname _aType goforj.dev/sqlite/internal/engine/sqlbase._aType
var _aType [64]Tu8

//go:linkname _columnMem goforj.dev/sqlite/internal/engine/sqlpart2._columnMem
func _columnMem(tls *libc.TLS, pStmt uintptr, i int32) (r uintptr)

//go:linkname _columnMallocFailure goforj.dev/sqlite/internal/engine/sqlpart2._columnMallocFailure
func _columnMallocFailure(tls *libc.TLS, pStmt uintptr)

//go:linkname _sqlite3HashFind goforj.dev/sqlite/internal/engine/sqlbase._sqlite3HashFind
func _sqlite3HashFind(tls *libc.TLS, pH unsafe.Pointer, pKey uintptr) (r uintptr)

//go:linkname _sqlite3DbMallocZero goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbMallocZero
func _sqlite3DbMallocZero(tls *libc.TLS, db uintptr, n Tu64) (r uintptr)

//go:linkname _sqlite3HashInsert goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3HashInsert
func _sqlite3HashInsert(tls *libc.TLS, pH uintptr, pKey uintptr, data uintptr) (r uintptr)

//go:linkname _sqlite3OomFault goforj.dev/sqlite/internal/engine/sqlbase._sqlite3OomFault
func _sqlite3OomFault(tls *libc.TLS, db uintptr) (r uintptr)

//go:linkname _sqlite3Error goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3Error
func _sqlite3Error(tls *libc.TLS, db uintptr, err_code int32)

//go:linkname _sqlite3ApiExit goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3ApiExit
func _sqlite3ApiExit(tls *libc.TLS, db uintptr, rc int32) (r int32)

//go:linkname _sqlite3Malloc goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Malloc
func _sqlite3Malloc(tls *libc.TLS, n Tu64) (r uintptr)

//go:linkname _sqlite3UpperToLower goforj.dev/sqlite/internal/engine/sqlbase._sqlite3UpperToLower
var _sqlite3UpperToLower [274]uint8

//go:linkname _sqlite3FunctionSearch goforj.dev/sqlite/internal/engine/sqlbase._sqlite3FunctionSearch
func _sqlite3FunctionSearch(tls *libc.TLS, h int32, zFunc uintptr) (r uintptr)

//go:linkname _statMutex goforj.dev/sqlite/internal/engine/sqlbase._statMutex
var _statMutex [10]uint8

//go:linkname _pcache1_g goforj.dev/sqlite/internal/engine/sqlbase._pcache1_g
var _pcache1_g TPCacheGlobal

//go:linkname _mem0 goforj.dev/sqlite/internal/engine/sqlbase._mem0
var _mem0 TMem0Global

//go:linkname _sqlite3Stat goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Stat
var _sqlite3Stat Tsqlite3StatType

//go:linkname _sqlite3Prepare16 goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3Prepare16
func _sqlite3Prepare16(tls *libc.TLS, db uintptr, zSql uintptr, nBytes int32, prepFlags Tu32, ppStmt uintptr, pzTail uintptr) (r int32)

//go:linkname _sqlite3VdbeMemRelease goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeMemRelease
func _sqlite3VdbeMemRelease(tls *libc.TLS, p uintptr)

//go:linkname _vdbeMemClear goforj.dev/sqlite/internal/engine/sqlbase._vdbeMemClear
func _vdbeMemClear(tls *libc.TLS, p uintptr)

//go:linkname Xsqlite3_initialize goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_initialize
func Xsqlite3_initialize(tls *libc.TLS) (r int32)

//go:linkname _sqlite3StatusValue goforj.dev/sqlite/internal/engine/sqlbase._sqlite3StatusValue
func _sqlite3StatusValue(tls *libc.TLS, op int32) (r Tsqlite3_int64)

//go:linkname _sqlite3PcacheReleaseMemory goforj.dev/sqlite/internal/engine/sqlbase._sqlite3PcacheReleaseMemory
func _sqlite3PcacheReleaseMemory(tls *libc.TLS, nReq int32) (r int32)

//go:linkname _sqlite3OomStr goforj.dev/sqlite/internal/engine/sqlbase._sqlite3OomStr
var _sqlite3OomStr Tsqlite3_str

//go:linkname _sqlite3StrAccumFinish goforj.dev/sqlite/internal/engine/sqlbase._sqlite3StrAccumFinish
func _sqlite3StrAccumFinish(tls *libc.TLS, p unsafe.Pointer) (r uintptr)

//go:linkname Xsqlite3_aggregate_context goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_aggregate_context
func Xsqlite3_aggregate_context(tls *libc.TLS, p uintptr, nByte int32) (r uintptr)

//go:linkname Xsqlite3_bind_int64 goforj.dev/sqlite/internal/engine/sqlpart2.Xsqlite3_bind_int64
func Xsqlite3_bind_int64(tls *libc.TLS, pStmt uintptr, i int32, iValue Tsqlite_int64) (r int32)

//go:linkname Xsqlite3_step goforj.dev/sqlite/internal/engine/sqlpart2.Xsqlite3_step
func Xsqlite3_step(tls *libc.TLS, pStmt uintptr) (r int32)

//go:linkname Xsqlite3_column_int64 goforj.dev/sqlite/internal/engine/sqlpart2.Xsqlite3_column_int64
func Xsqlite3_column_int64(tls *libc.TLS, pStmt uintptr, i int32) (r Tsqlite_int64)

//go:linkname Xsqlite3_blob_reopen goforj.dev/sqlite/internal/engine/sqlpart2.Xsqlite3_blob_reopen
func Xsqlite3_blob_reopen(tls *libc.TLS, pBlob uintptr, iRow Tsqlite3_int64) (r int32)

//go:linkname _nodeBlobReset goforj.dev/sqlite/internal/engine/sqlpart2._nodeBlobReset
func _nodeBlobReset(tls *libc.TLS, pRtree uintptr)

//go:linkname _sqlite3_blob_open__ccgo_gp goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3_blob_open__ccgo_gp
func _sqlite3_blob_open__ccgo_gp(tls *libc.TLS, db uintptr, zDb uintptr, zTable uintptr, zColumn uintptr, iRow Tsqlite_int64, wrFlag int32, ppBlob unsafe.Pointer) (r int32)

//go:linkname Xsqlite3_blob_bytes goforj.dev/sqlite/internal/engine/sqlpart2.Xsqlite3_blob_bytes
func Xsqlite3_blob_bytes(tls *libc.TLS, pBlob uintptr) (r int32)

//go:linkname _blobReadWrite goforj.dev/sqlite/internal/engine/sqlpart2._blobReadWrite
func _blobReadWrite(tls *libc.TLS, pBlob uintptr, z uintptr, n int32, iOffset int32, __ccgo_fp_xCall uintptr) (r int32)

//go:linkname _readInt16 goforj.dev/sqlite/internal/engine/sqlpart5._readInt16
func _readInt16(tls *libc.TLS, p uintptr) (r int32)

//go:linkname Xsqlite3_reset goforj.dev/sqlite/internal/engine/sqlpart2.Xsqlite3_reset
func Xsqlite3_reset(tls *libc.TLS, pStmt uintptr) (r int32)

//go:linkname Xsqlite3_stricmp goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_stricmp
func Xsqlite3_stricmp(tls *libc.TLS, zLeft uintptr, zRight uintptr) (r int32)

//go:linkname Xsqlite3_vmprintf goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_vmprintf
func Xsqlite3_vmprintf(tls *libc.TLS, zFormat uintptr, ap Tva_list) (r uintptr)

//go:linkname Xsqlite3_result_value goforj.dev/sqlite/internal/engine/sqlpart9.Xsqlite3_result_value
func Xsqlite3_result_value(tls *libc.TLS, pCtx uintptr, pValue uintptr)

//go:linkname _sqlite3VdbeIntValue goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeIntValue
func _sqlite3VdbeIntValue(tls *libc.TLS, pMem uintptr) (r Ti64)

//go:linkname _sqlite3ValueBytes goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ValueBytes
func _sqlite3ValueBytes(tls *libc.TLS, pVal uintptr, enc Tu8) (r int32)

//go:linkname Xsqlite3_value_blob goforj.dev/sqlite/internal/engine/sqlpart2.Xsqlite3_value_blob
func Xsqlite3_value_blob(tls *libc.TLS, pVal uintptr) (r uintptr)

//go:linkname Xsqlite3_result_error_nomem goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_result_error_nomem
func Xsqlite3_result_error_nomem(tls *libc.TLS, pCtx uintptr)

//go:linkname _sqlite3ValueText goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ValueText
func _sqlite3ValueText(tls *libc.TLS, pVal uintptr, enc Tu8) (r uintptr)

//go:linkname _geopolyIsSpace goforj.dev/sqlite/internal/engine/sqlbase._geopolyIsSpace
var _geopolyIsSpace [256]uint8

//go:linkname _sqlite3Realloc goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Realloc
func _sqlite3Realloc(tls *libc.TLS, pOld uintptr, nBytes Tu64) (r uintptr)

//go:linkname _sqlite3CtypeMap goforj.dev/sqlite/internal/engine/sqlbase._sqlite3CtypeMap
var _sqlite3CtypeMap [256]uint8

//go:linkname _sqlite3Fp10Convert2 goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Fp10Convert2
func _sqlite3Fp10Convert2(tls *libc.TLS, d Tu64, p int32) (r float64)

//go:linkname _setResultStrOrError goforj.dev/sqlite/internal/engine/sqlpart9._setResultStrOrError
func _setResultStrOrError(tls *libc.TLS, pCtx uintptr, z uintptr, n int32, enc Tu8, __ccgo_fp_xDel uintptr)

//go:linkname Xsqlite3_context_db_handle goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_context_db_handle
func Xsqlite3_context_db_handle(tls *libc.TLS, p uintptr) (r uintptr)

//go:linkname _sqlite3VdbeMemSetInt64 goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeMemSetInt64
func _sqlite3VdbeMemSetInt64(tls *libc.TLS, pMem uintptr, val Ti64)

//go:linkname Xsqlite3_bind_null goforj.dev/sqlite/internal/engine/sqlpart3.Xsqlite3_bind_null
func Xsqlite3_bind_null(tls *libc.TLS, pStmt uintptr, i int32) (r int32)

//go:linkname Xsqlite3_bind_blob goforj.dev/sqlite/internal/engine/sqlpart9.Xsqlite3_bind_blob
func Xsqlite3_bind_blob(tls *libc.TLS, pStmt uintptr, i int32, zData uintptr, nData int32, __ccgo_fp_xDel uintptr) (r int32)

//go:linkname _splitNodeStartree goforj.dev/sqlite/internal/engine/sqlbase._splitNodeStartree
func _splitNodeStartree(tls *libc.TLS, pRtree uintptr, aCell uintptr, nCell int32, pLeft uintptr, pRight uintptr, pBboxLeft uintptr, pBboxRight uintptr) (r int32)

//go:linkname _sqlite3ExprCollSeq goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3ExprCollSeq
func _sqlite3ExprCollSeq(tls *libc.TLS, pParse uintptr, pExpr uintptr) (r uintptr)

//go:linkname _sqlite3IsNaN goforj.dev/sqlite/internal/engine/sqlbase._sqlite3IsNaN
func _sqlite3IsNaN(tls *libc.TLS, _x float64) (r int32)

//go:linkname _sqlite3DbStrNDup goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbStrNDup
func _sqlite3DbStrNDup(tls *libc.TLS, db uintptr, z uintptr, n Tu64) (r uintptr)

//go:linkname _sqlite3ExprListDelete goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ExprListDelete
func _sqlite3ExprListDelete(tls *libc.TLS, db unsafe.Pointer, pList uintptr)

//go:linkname _sqlite3SafetyCheckOk goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3SafetyCheckOk
func _sqlite3SafetyCheckOk(tls *libc.TLS, db uintptr) (r int32)

//go:linkname Xsqlite3_stmt_isexplain goforj.dev/sqlite/internal/engine/sqlpart5.Xsqlite3_stmt_isexplain
func Xsqlite3_stmt_isexplain(tls *libc.TLS, pStmt uintptr) (r int32)

//go:linkname _sqlite3ErrorMsg goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ErrorMsg
func _sqlite3ErrorMsg(tls *libc.TLS, pParse unsafe.Pointer, zFormat uintptr, va uintptr)

//go:linkname _sqlite3BtreeSchemaLocked goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3BtreeSchemaLocked
func _sqlite3BtreeSchemaLocked(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _sqlite3RunParser goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3RunParser
func _sqlite3RunParser(tls *libc.TLS, pParse uintptr, zSql uintptr) (r int32)

//go:linkname _sqlite3VdbeSetSql goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3VdbeSetSql
func _sqlite3VdbeSetSql(tls *libc.TLS, p uintptr, z uintptr, n int32, prepFlags Tu8)

//go:linkname _schemaIsValid goforj.dev/sqlite/internal/engine/sqlpart0._schemaIsValid
func _schemaIsValid(tls *libc.TLS, pParse unsafe.Pointer)

//go:linkname _sqlite3VdbeFinalize goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3VdbeFinalize
func _sqlite3VdbeFinalize(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _sqlite3ErrorClear goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3ErrorClear
func _sqlite3ErrorClear(tls *libc.TLS, db uintptr)

//go:linkname _sqlite3ParseObjectReset goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3ParseObjectReset
func _sqlite3ParseObjectReset(tls *libc.TLS, pParse unsafe.Pointer)

//go:linkname _sqlite3HashInit goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3HashInit
func _sqlite3HashInit(tls *libc.TLS, pNew unsafe.Pointer)

//go:linkname _sqlite3HashClear goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3HashClear
func _sqlite3HashClear(tls *libc.TLS, pH unsafe.Pointer)

//go:linkname _sqlite3DeleteTrigger goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3DeleteTrigger
func _sqlite3DeleteTrigger(tls *libc.TLS, db unsafe.Pointer, pTrigger uintptr)

//go:linkname _sqlite3DeleteTable goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3DeleteTable
func _sqlite3DeleteTable(tls *libc.TLS, db unsafe.Pointer, pTable uintptr)

//go:linkname Xsqlite3_column_bytes goforj.dev/sqlite/internal/engine/sqlpart2.Xsqlite3_column_bytes
func Xsqlite3_column_bytes(tls *libc.TLS, pStmt uintptr, i int32) (r int32)

//go:linkname Xsqlite3_column_blob goforj.dev/sqlite/internal/engine/sqlpart2.Xsqlite3_column_blob
func Xsqlite3_column_blob(tls *libc.TLS, pStmt uintptr, i int32) (r uintptr)

//go:linkname Xsqlite3_mprintf goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_mprintf
func Xsqlite3_mprintf(tls *libc.TLS, zFormat uintptr, va uintptr) (r uintptr)

//go:linkname Xsqlite3_str_new goforj.dev/sqlite/internal/engine/sqlpart4.Xsqlite3_str_new
func Xsqlite3_str_new(tls *libc.TLS, db uintptr) (r uintptr)

//go:linkname Xsqlite3_str_append goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_str_append
func Xsqlite3_str_append(tls *libc.TLS, p uintptr, z uintptr, N int32)

//go:linkname Xsqlite3_str_vappendf goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_str_vappendf
func Xsqlite3_str_vappendf(tls *libc.TLS, pAccum uintptr, fmt uintptr, ap Tva_list)

//go:linkname Xsqlite3_str_errcode goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_str_errcode
func Xsqlite3_str_errcode(tls *libc.TLS, p uintptr) (r int32)

//go:linkname Xsqlite3_result_error_code goforj.dev/sqlite/internal/engine/sqlpart2.Xsqlite3_result_error_code
func Xsqlite3_result_error_code(tls *libc.TLS, pCtx uintptr, errCode int32)

//go:linkname _aFts5UnicodeData goforj.dev/sqlite/internal/engine/sqlbase._aFts5UnicodeData
var _aFts5UnicodeData [1765]Tu16

//go:linkname _fts5Utf8Trans1 goforj.dev/sqlite/internal/engine/sqlbase._fts5Utf8Trans1
var _fts5Utf8Trans1 [64]uint8

//go:linkname _aFts5UnicodeBlock goforj.dev/sqlite/internal/engine/sqlbase._aFts5UnicodeBlock
var _aFts5UnicodeBlock [17]Tu16

//go:linkname _aFts5UnicodeMap goforj.dev/sqlite/internal/engine/sqlbase._aFts5UnicodeMap
var _aFts5UnicodeMap [1765]Tu16

//go:linkname Xsqlite3_declare_vtab goforj.dev/sqlite/internal/engine/sqlpart5.Xsqlite3_declare_vtab
func Xsqlite3_declare_vtab(tls *libc.TLS, db uintptr, zCreateTable uintptr) (r int32)

//go:linkname _sqlite3StrICmp goforj.dev/sqlite/internal/engine/sqlbase._sqlite3StrICmp
func _sqlite3StrICmp(tls *libc.TLS, zLeft uintptr, zRight uintptr) (r int32)

//go:linkname _aAsciiTokenChar goforj.dev/sqlite/internal/engine/sqlbase._aAsciiTokenChar
var _aAsciiTokenChar [128]uint8

//go:linkname Xsqlite3_result_error goforj.dev/sqlite/internal/engine/sqlpart4.Xsqlite3_result_error
func Xsqlite3_result_error(tls *libc.TLS, pCtx uintptr, z uintptr, n int32)

//go:linkname Xsqlite3_value_numeric_type goforj.dev/sqlite/internal/engine/sqlpart4.Xsqlite3_value_numeric_type
func Xsqlite3_value_numeric_type(tls *libc.TLS, pVal uintptr) (r int32)

//go:linkname Xsqlite3_user_data goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_user_data
func Xsqlite3_user_data(tls *libc.TLS, p uintptr) (r uintptr)

//go:linkname Xsqlite3_randomness goforj.dev/sqlite/internal/engine/sqlpart5.Xsqlite3_randomness
func Xsqlite3_randomness(tls *libc.TLS, N int32, pBuf uintptr)

//go:linkname _createModule goforj.dev/sqlite/internal/engine/sqlpart9._createModule
func _createModule(tls *libc.TLS, db uintptr, zName uintptr, pModule uintptr, pAux uintptr, __ccgo_fp_xDestroy uintptr) (r int32)

//go:linkname _fts5Mod goforj.dev/sqlite/internal/engine/sqlbase._fts5Mod
var _fts5Mod Tsqlite3_module

//go:linkname _sqlite3VdbeRealValue goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeRealValue
func _sqlite3VdbeRealValue(tls *libc.TLS, pMem uintptr) (r float64)

//go:linkname _sqlite3VdbeMemSetDouble goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeMemSetDouble
func _sqlite3VdbeMemSetDouble(tls *libc.TLS, pMem uintptr, val float64)

//go:linkname _aEntry goforj.dev/sqlite/internal/engine/sqlbase._aEntry
var _aEntry [163]struct {
	FiCode  uint16
	Fflags  uint8
	FnRange uint8
}

//go:linkname _aiOff goforj.dev/sqlite/internal/engine/sqlbase._aiOff
var _aiOff [77]uint16

//go:linkname _fts5TriTokenize goforj.dev/sqlite/internal/engine/sqlpart1._fts5TriTokenize
func _fts5TriTokenize(tls *libc.TLS, pTok uintptr, pCtx uintptr, unusedFlags int32, pText uintptr, nText int32, __ccgo_fp_xToken uintptr) (r int32)

//go:linkname _fts5Vocab goforj.dev/sqlite/internal/engine/sqlbase._fts5Vocab
var _fts5Vocab Tsqlite3_module

//go:linkname _aMap goforj.dev/sqlite/internal/engine/sqlbase._aMap
var _aMap [5]uint8

//go:linkname _columnName goforj.dev/sqlite/internal/engine/sqlpart2._columnName
func _columnName(tls *libc.TLS, pStmt uintptr, N int32, useUtf16 int32, useType int32) (r uintptr)

//go:linkname Xsqlite3_finalize goforj.dev/sqlite/internal/engine/sqlpart2.Xsqlite3_finalize
func Xsqlite3_finalize(tls *libc.TLS, pStmt uintptr) (r int32)

//go:linkname Xsqlite3_bind_value goforj.dev/sqlite/internal/engine/sqlpart9.Xsqlite3_bind_value
func Xsqlite3_bind_value(tls *libc.TLS, pStmt uintptr, i int32, pValue uintptr) (r int32)

//go:linkname _rtreeRelease goforj.dev/sqlite/internal/engine/sqlpart5._rtreeRelease
func _rtreeRelease(tls *libc.TLS, pRtree uintptr)

//go:linkname _sqlite3BtreeClose goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3BtreeClose
func _sqlite3BtreeClose(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _aFunc goforj.dev/sqlite/internal/engine/sqlbase._aFunc
var _aFunc [12]struct {
	FxFunc uintptr
	FnArg  int8
	FbPure uint8
	FzName uintptr
}

//go:linkname _aAgg goforj.dev/sqlite/internal/engine/sqlbase._aAgg
var _aAgg [1]struct {
	FxStep  uintptr
	FxFinal uintptr
	FzName  uintptr
}

//go:linkname _geopolyModule goforj.dev/sqlite/internal/engine/sqlbase._geopolyModule
var _geopolyModule Tsqlite3_module

//go:linkname _sqlite3_exec__ccgo_gp goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3_exec__ccgo_gp
func _sqlite3_exec__ccgo_gp(tls *libc.TLS, db uintptr, zSql uintptr, __ccgo_fp_xCallback Tsqlite3_callback, pArg uintptr, pzErrMsg unsafe.Pointer) (r int32)

//go:linkname _rtreeModule goforj.dev/sqlite/internal/engine/sqlbase._rtreeModule
var _rtreeModule Tsqlite3_module

//go:linkname _sqlite3ExprAffinity goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3ExprAffinity
func _sqlite3ExprAffinity(tls *libc.TLS, pExpr uintptr) (r uint8)

//go:linkname _sqlite3WalkExpr goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3WalkExpr
func _sqlite3WalkExpr(tls *libc.TLS, pWalker uintptr, pExpr uintptr) (r int32)

//go:linkname _sqlite3DbReallocOrFree goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbReallocOrFree
func _sqlite3DbReallocOrFree(tls *libc.TLS, db uintptr, p uintptr, n Tu64) (r uintptr)

//go:linkname _sqlite3StrBINARY goforj.dev/sqlite/internal/engine/sqlbase._sqlite3StrBINARY
var _sqlite3StrBINARY [7]uint8

//go:linkname _sqlite3ExprDup goforj.dev/sqlite/internal/engine/sqlpart4._sqlite3ExprDup
func _sqlite3ExprDup(tls *libc.TLS, db uintptr, p uintptr, flags int32) (r uintptr)

//go:linkname _sqlite3TableColumnAffinity goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3TableColumnAffinity
func _sqlite3TableColumnAffinity(tls *libc.TLS, pTab uintptr, iCol int32) (r uint8)

//go:linkname _unixEpoch goforj.dev/sqlite/internal/engine/sqlbase._unixEpoch
var _unixEpoch int64

//go:linkname _sqlite3ExprCompare goforj.dev/sqlite/internal/engine/sqlpart4._sqlite3ExprCompare
func _sqlite3ExprCompare(tls *libc.TLS, pParse uintptr, pA uintptr, pB uintptr, iTab int32) (r int32)

//go:linkname _sqlite3WalkSelect goforj.dev/sqlite/internal/engine/sqlpart4._sqlite3WalkSelect
func _sqlite3WalkSelect(tls *libc.TLS, pWalker uintptr, p uintptr) (r int32)

//go:linkname _sqlite3_prepare_v3__ccgo_gp goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3_prepare_v3__ccgo_gp
func _sqlite3_prepare_v3__ccgo_gp(tls *libc.TLS, db uintptr, zSql uintptr, nBytes int32, prepFlags uint32, ppStmt unsafe.Pointer, pzTail uintptr) (r int32)

//go:linkname Xsqlite3_column_value goforj.dev/sqlite/internal/engine/sqlpart2.Xsqlite3_column_value
func Xsqlite3_column_value(tls *libc.TLS, pStmt uintptr, i int32) (r uintptr)

//go:linkname _aShift goforj.dev/sqlite/internal/engine/sqlbase._aShift
var _aShift [7]Tu8

//go:linkname _sqlite3VdbeRecordCompareWithSkip goforj.dev/sqlite/internal/engine/sqlpart0._sqlite3VdbeRecordCompareWithSkip
func _sqlite3VdbeRecordCompareWithSkip(tls *libc.TLS, nKey1 int32, pKey1 uintptr, pPKey2 unsafe.Pointer, bSkip int32) (r int32)

//go:linkname _sqlite3VdbeMemSetStr goforj.dev/sqlite/internal/engine/sqlpart4._sqlite3VdbeMemSetStr
func _sqlite3VdbeMemSetStr(tls *libc.TLS, pMem uintptr, z uintptr, n Ti64, enc Tu8, __ccgo_fp_xDel uintptr) (r int32)

//go:linkname _sqlite3VdbeChangeEncoding goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeChangeEncoding
func _sqlite3VdbeChangeEncoding(tls *libc.TLS, pMem uintptr, desiredEnc int32) (r int32)

//go:linkname Xsqlite3_malloc goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_malloc
func Xsqlite3_malloc(tls *libc.TLS, n int32) (r uintptr)

//go:linkname _exprIsConst goforj.dev/sqlite/internal/engine/sqlpart7._exprIsConst
func _exprIsConst(tls *libc.TLS, pParse uintptr, p uintptr, initFlag int32) (r int32)

//go:linkname _sqlite3DbMallocRawNN goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbMallocRawNN
func _sqlite3DbMallocRawNN(tls *libc.TLS, db uintptr, n Tu64) (r uintptr)

//go:linkname _sqlite3DbFreeNN goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbFreeNN
func _sqlite3DbFreeNN(tls *libc.TLS, db unsafe.Pointer, p uintptr)

//go:linkname _vdbeUnbind goforj.dev/sqlite/internal/engine/sqlpart2._vdbeUnbind
func _vdbeUnbind(tls *libc.TLS, p uintptr, i uint32) (r int32)

//go:linkname _sqlite3BeginBenignMalloc goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3BeginBenignMalloc
func _sqlite3BeginBenignMalloc(tls *libc.TLS)

//go:linkname _sqlite3BtreeRollback goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3BtreeRollback
func _sqlite3BtreeRollback(tls *libc.TLS, p uintptr, tripCode int32, writeOnly int32) (r int32)

//go:linkname _sqlite3EndBenignMalloc goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3EndBenignMalloc
func _sqlite3EndBenignMalloc(tls *libc.TLS)

//go:linkname _vdbeRecordCompareString goforj.dev/sqlite/internal/engine/sqlpart10._vdbeRecordCompareString
func _vdbeRecordCompareString(tls *libc.TLS, nKey1 int32, pKey1 uintptr, pPKey2 uintptr) (r int32)

//go:linkname _aSyscall goforj.dev/sqlite/internal/engine/sqlbase._aSyscall
var _aSyscall [29]Tunix_syscall

//go:linkname _moveToRoot goforj.dev/sqlite/internal/engine/sqlbase._moveToRoot
func _moveToRoot(tls *libc.TLS, pCur uintptr) (r int32)

//go:linkname _vdbeCompareMemString goforj.dev/sqlite/internal/engine/sqlpart0._vdbeCompareMemString
func _vdbeCompareMemString(tls *libc.TLS, pMem1 uintptr, pMem2 uintptr, pColl uintptr, prcErr unsafe.Pointer) (r int32)

//go:linkname _sqlite3ValueFromExpr goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3ValueFromExpr
func _sqlite3ValueFromExpr(tls *libc.TLS, db uintptr, pExpr uintptr, enc Tu8, affinity Tu8, ppVal unsafe.Pointer) (r int32)

//go:linkname _sqlite3VdbeFreeCursorNN goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3VdbeFreeCursorNN
func _sqlite3VdbeFreeCursorNN(tls *libc.TLS, p uintptr, pCx uintptr)

//go:linkname callback_sqlite3BtreePayloadChecked goforj.dev/sqlite/internal/engine/sqlpart2.callback_sqlite3BtreePayloadChecked
func callback_sqlite3BtreePayloadChecked() func(tls *libc.TLS, pCur uintptr, offset Tu32, amt Tu32, pBuf uintptr) (r int32)

//go:linkname callbackXsqlite3_free goforj.dev/sqlite/internal/engine/sqlbase.callbackXsqlite3_free
func callbackXsqlite3_free() func(tls *libc.TLS, p uintptr)

const COLNAME_NAME = 0

const CURSOR_VALID = 0

const EP_OuterON = 1

const FTS5_INSTTOKEN_SUBTYPE = 73

const FTS5_PATTERN_GLOB = 66

const FTS5_PATTERN_LIKE = 65

const FTS5_PATTERN_NONE = 0

const FTS5_REMOVE_DIACRITICS_SIMPLE = 1

const FTS5_TOKENIZE_AUX = 8

const FULLY_WITHIN = 2

const FUNC_PERFECT_MATCH = 6

const MEM_Null = 1

const NOT_WITHIN = 0

const PARTLY_WITHIN = 1

const RTREE_COORD_REAL32 = 0

const RTREE_EQ = 65

const RTREE_FALSE = 64

const RTREE_GE = 68

const RTREE_GT = 69

const RTREE_LE = 66

const RTREE_LT = 67

const RTREE_QUERY = 71

const RTREE_TRUE = 63

const SQLITE_ABORT = 4

const SQLITE_AFF_BLOB = 65

const SQLITE_AFF_NUMERIC = 67

const SQLITE_ANY = 5

const SQLITE_BUSY = 5

const SQLITE_CONSTRAINT = 19

const SQLITE_CORRUPT = 11

const SQLITE_ERROR = 1

const SQLITE_INDEX_SCAN_UNIQUE = 1

const SQLITE_MISUSE = 21

const SQLITE_NOMEM = 7

const SQLITE_NOTFOUND = 12

const SQLITE_NULL = 5

const SQLITE_OK = 0

const SQLITE_PREPARE_SAVESQL = 128

const SQLITE_RANGE = 25

const SQLITE_ROW = 100

const SQLITE_STATE_ZOMBIE = 167

const SQLITE_STATUS_MEMORY_USED = 0

const SQLITE_TOOBIG = 18

const SQLITE_TRACE_CLOSE = 8

const SQLITE_TXN_NONE = 0

const SQLITE_UTF16 = 4

const SQLITE_UTF16BE = 3

const SQLITE_UTF16LE = 2

const SQLITE_UTF8 = 1

const SQLITE_VTABRISK_High = 2

const SQLITE_VTABRISK_Low = 0

const SQLITE_VTAB_CONSTRAINT_SUPPORT = 1

const SQLITE_VTAB_DIRECTONLY = 3

const SQLITE_VTAB_INNOCUOUS = 2

const SQLITE_VTAB_USES_ALL_SCHEMAS = 4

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

type TCInstIter = struct {
	FpApi   uintptr
	FpFts   uintptr
	FiCol   int32
	FiInst  int32
	FnInst  int32
	FiStart int32
	FiEnd   int32
}

type TCollSeq = struct {
	FzName uintptr
	Fenc   Tu8
	FpUser uintptr
	FxCmp  uintptr
	FxDel  uintptr
}

type TCoveringIndexCheck = struct {
	FpIdx    uintptr
	FiTabCur int32
	FbExpr   Tu8
	FbUnidx  Tu8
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

const TF_HasNotNull = 2048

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

type TFts5Expr = struct {
	FpIndex       uintptr
	FpConfig      uintptr
	FpRoot        uintptr
	FbDesc        int32
	FnPhrase      int32
	FapExprPhrase uintptr
}

type TFts5ExprPhrase = struct {
	FpNode   uintptr
	Fposlist TFts5Buffer
	FnTerm   int32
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

type TFuncDestructor = struct {
	FnRef      int32
	FxDestroy  uintptr
	FpUserData uintptr
}

type TGeoCoord = float32

type TGeoParse = struct {
	Fz       uintptr
	FnVertex int32
	FnAlloc  int32
	FnErr    int32
	Fa       uintptr
}

type TGeoPoly = struct {
	FnVertex int32
	Fhdr     [4]uint8
	Fa       [8]TGeoCoord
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

type THiddenIndexInfo = struct {
	FpWC       uintptr
	FpParse    uintptr
	FeDistinct int32
	FmIn       Tu32
	FmHandleIn Tu32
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

type TIndexSample = struct {
	Fp     uintptr
	Fn     int32
	FanEq  uintptr
	FanLt  uintptr
	FanDLt uintptr
}

type TJsonEachConnection = struct {
	Fbase       Tsqlite3_vtab
	Fdb         uintptr
	FeMode      Tu8
	FbRecursive Tu8
}

const TK_BLOB = 155

const TK_COLUMN = 168

const TK_EQ = 54

const TK_FLOAT = 154

const TK_INTEGER = 156

const TK_STRING = 118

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

type TPorterContext = struct {
	FpCtx   uintptr
	FxToken uintptr
	FaBuf   uintptr
}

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

type TRecordCompare = uintptr

type TRtreeCheck = struct {
	Fdb            uintptr
	FzDb           uintptr
	FzTab          uintptr
	FbInt          int32
	FnDim          int32
	FpGetNode      uintptr
	FaCheckMapping [2]uintptr
	FnLeaf         int32
	FnNonLeaf      int32
	Frc            int32
	FzReport       uintptr
	FnErr          int32
}

type TRtreeCoord = struct {
	Fi [0]int32
	Fu [0]Tu32
	Ff TRtreeValue
}

type TRtreeDValue = float64

type TRtreeGeomCallback = struct {
	FxGeom       uintptr
	FxQueryFunc  uintptr
	FxDestructor uintptr
	FpContext    uintptr
}

type TRtreeValue = float32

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

type TVtabCtx = struct {
	FpVTable   uintptr
	FpTab      uintptr
	FpPrior    uintptr
	FbDeclared int32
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

type TWhereConst = struct {
	FpParse      uintptr
	FpOomFault   uintptr
	FnConst      int32
	FnChng       int32
	FbHasAffBlob int32
	FmExcludeOn  Tu32
	FapExpr      uintptr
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

type Tsqlite3StatType = struct {
	FnowValue [10]Tsqlite3StatValueType
	FmxValue  [10]Tsqlite3StatValueType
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

type Tsqlite3_pcache_page = struct {
	FpBuf   uintptr
	FpExtra uintptr
}

type Tsqlite3_rtree_dbl = float64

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

const WHERE_EXPRIDX = 67108864

const WHERE_IDX_ONLY = 64

const WRC_Abort = 2

const WRC_Continue = 0

const WRC_Prune = 1

func Xsqlite3_blob_read(tls *libc.TLS, pBlob uintptr, z uintptr, n int32, iOffset int32) (r int32) {
	return _blobReadWrite(tls, pBlob, z, n, iOffset, __ccgo_fp(callback_sqlite3BtreePayloadChecked()))
}

func Xsqlite3_close(tls *libc.TLS, db uintptr) (r int32) {
	return _sqlite3Close(tls, db, 0)
}

func Xsqlite3_close_v2(tls *libc.TLS, db uintptr) (r int32) {
	return _sqlite3Close(tls, db, int32(1))
}

func Xsqlite3_column_name(tls *libc.TLS, pStmt uintptr, N int32) (r uintptr) {
	return _columnName(tls, pStmt, N, 0, COLNAME_NAME)
}

func Xsqlite3_column_type(tls *libc.TLS, pStmt uintptr, i int32) (r int32) {
	var iType int32
	iType = Xsqlite3_value_type(tls, _columnMem(tls, pStmt, i))
	_columnMallocFailure(tls, pStmt)
	return iType
}

func Xsqlite3_create_collation(tls *libc.TLS, db uintptr, zName uintptr, enc int32, pCtx uintptr, __ccgo_fp_xCompare uintptr) (r int32) {
	return Xsqlite3_create_collation_v2(tls, db, zName, enc, pCtx, __ccgo_fp_xCompare, uintptr(0))
}

func Xsqlite3_create_function(tls *libc.TLS, db uintptr, zFunc uintptr, nArg int32, enc int32, p uintptr, __ccgo_fp_xSFunc uintptr, __ccgo_fp_xStep uintptr, __ccgo_fp_xFinal uintptr) (r int32) {
	return _createFunctionApi(tls, db, zFunc, nArg, enc, p, __ccgo_fp_xSFunc, __ccgo_fp_xStep, __ccgo_fp_xFinal, uintptr(0), uintptr(0), uintptr(0))
}

func Xsqlite3_create_function_v2(tls *libc.TLS, db uintptr, zFunc uintptr, nArg int32, enc int32, p uintptr, __ccgo_fp_xSFunc uintptr, __ccgo_fp_xStep uintptr, __ccgo_fp_xFinal uintptr, __ccgo_fp_xDestroy uintptr) (r int32) {
	return _createFunctionApi(tls, db, zFunc, nArg, enc, p, __ccgo_fp_xSFunc, __ccgo_fp_xStep, __ccgo_fp_xFinal, uintptr(0), uintptr(0), __ccgo_fp_xDestroy)
}

func Xsqlite3_create_module_v2(tls *libc.TLS, db uintptr, zName uintptr, pModule uintptr, pAux uintptr, __ccgo_fp_xDestroy uintptr) (r int32) {
	return _createModule(tls, db, zName, pModule, pAux, __ccgo_fp_xDestroy)
}

func Xsqlite3_create_window_function(tls *libc.TLS, db uintptr, zFunc uintptr, nArg int32, enc int32, p uintptr, __ccgo_fp_xStep uintptr, __ccgo_fp_xFinal uintptr, __ccgo_fp_xValue uintptr, __ccgo_fp_xInverse uintptr, __ccgo_fp_xDestroy uintptr) (r int32) {
	return _createFunctionApi(tls, db, zFunc, nArg, enc, p, uintptr(0), __ccgo_fp_xStep, __ccgo_fp_xFinal, __ccgo_fp_xValue, __ccgo_fp_xInverse, __ccgo_fp_xDestroy)
}

func Xsqlite3_db_mutex(tls *libc.TLS, db uintptr) (r uintptr) {
	return (*Tsqlite3)(unsafe.Pointer(db)).Fmutex
}

func Xsqlite3_last_insert_rowid(tls *libc.TLS, db uintptr) (r Tsqlite_int64) {
	var iRet Ti64
	Xsqlite3_mutex_enter(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	iRet = (*Tsqlite3)(unsafe.Pointer(db)).FlastRowid
	Xsqlite3_mutex_leave(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	return iRet
}

func Xsqlite3_malloc64(tls *libc.TLS, n Tsqlite3_uint64) (r uintptr) {
	if Xsqlite3_initialize(tls) != 0 {
		return uintptr(0)
	}
	return _sqlite3Malloc(tls, n)
}

func Xsqlite3_memory_highwater(tls *libc.TLS, resetFlag int32) (r Tsqlite3_int64) {
	var mx, res Tsqlite3_int64
	_sqlite3_status64__ccgo_gp(tls, SQLITE_STATUS_MEMORY_USED, unsafe.Pointer(&res), unsafe.Pointer(&mx), resetFlag)
	return mx
}

func Xsqlite3_memory_used(tls *libc.TLS) (r Tsqlite3_int64) {
	var mx, res Tsqlite3_int64
	_sqlite3_status64__ccgo_gp(tls, SQLITE_STATUS_MEMORY_USED, unsafe.Pointer(&res), unsafe.Pointer(&mx), 0)
	return res
}

func Xsqlite3_prepare16(tls *libc.TLS, db uintptr, zSql uintptr, nBytes int32, ppStmt uintptr, pzTail uintptr) (r int32) {
	var rc int32
	rc = _sqlite3Prepare16(tls, db, zSql, nBytes&int32(-2), uint32(0), ppStmt, pzTail)
	return rc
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

func Xsqlite3_result_int(tls *libc.TLS, pCtx uintptr, iVal int32) {
	_sqlite3VdbeMemSetInt64(tls, (*Tsqlite3_context)(unsafe.Pointer(pCtx)).FpOut, int64(iVal))
}

func Xsqlite3_result_int64(tls *libc.TLS, pCtx uintptr, iVal Ti64) {
	_sqlite3VdbeMemSetInt64(tls, (*Tsqlite3_context)(unsafe.Pointer(pCtx)).FpOut, iVal)
}

func Xsqlite3_result_pointer(tls *libc.TLS, pCtx uintptr, pPtr uintptr, zPType uintptr, __ccgo_fp_xDestructor uintptr) {
	var pOut uintptr
	pOut = (*Tsqlite3_context)(unsafe.Pointer(pCtx)).FpOut
	_sqlite3VdbeMemRelease(tls, pOut)
	(*TMem)(unsafe.Pointer(pOut)).Fflags = uint16(MEM_Null)
	_sqlite3VdbeMemSetPointer(tls, pOut, pPtr, zPType, __ccgo_fp_xDestructor)
}

func Xsqlite3_result_text(tls *libc.TLS, pCtx uintptr, z uintptr, n int32, __ccgo_fp_xDel uintptr) {
	_setResultStrOrError(tls, pCtx, z, n, uint8(SQLITE_UTF8), __ccgo_fp_xDel)
}

func Xsqlite3_set_authorizer(tls *libc.TLS, db uintptr, __ccgo_fp_xAuth uintptr, pArg uintptr) (r int32) {
	Xsqlite3_mutex_enter(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	(*Tsqlite3)(unsafe.Pointer(db)).FxAuth = __ccgo_fp_xAuth
	(*Tsqlite3)(unsafe.Pointer(db)).FpAuthArg = pArg
	_sqlite3ExpirePreparedStatements(tls, db, int32(1))
	Xsqlite3_mutex_leave(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	return SQLITE_OK
}

func Xsqlite3_soft_heap_limit(tls *libc.TLS, n int32) {
	if n < 0 {
		n = 0
	}
	Xsqlite3_soft_heap_limit64(tls, int64(n))
}

func Xsqlite3_status(tls *libc.TLS, op int32, pCurrent uintptr, pHighwater uintptr, resetFlag int32) (r int32) {
	var iCur, iHwtr Tsqlite3_int64
	var rc int32
	iCur = 0
	iHwtr = 0
	rc = _sqlite3_status64__ccgo_gp(tls, op, unsafe.Pointer(&iCur), unsafe.Pointer(&iHwtr), resetFlag)
	if rc == 0 {
		*(*int32)(unsafe.Pointer(pCurrent)) = int32(iCur)
		*(*int32)(unsafe.Pointer(pHighwater)) = int32(iHwtr)
	}
	return rc
}

func Xsqlite3_status64(tls *libc.TLS, op int32, pCurrent uintptr, pHighwater uintptr, resetFlag int32) int32 {
	return _sqlite3_status64__ccgo_gp(tls, op, unsafe.Pointer(pCurrent), unsafe.Pointer(pHighwater), resetFlag)
}

func Xsqlite3_str_appendf(tls *libc.TLS, p uintptr, zFormat uintptr, va uintptr) {
	var ap Tva_list
	ap = va
	Xsqlite3_str_vappendf(tls, p, zFormat, ap)
}

func Xsqlite3_str_finish(tls *libc.TLS, p uintptr) (r uintptr) {
	var z uintptr
	if p != 0 && p != uintptr(unsafe.Pointer(&_sqlite3OomStr)) {
		z = _sqlite3StrAccumFinish(tls, unsafe.Pointer(p))
		Xsqlite3_free(tls, p)
	} else {
		z = uintptr(0)
	}
	return z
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

func Xsqlite3_vtab_nochange(tls *libc.TLS, p uintptr) (r int32) {
	return Xsqlite3_value_nochange(tls, (*Tsqlite3_context)(unsafe.Pointer(p)).FpOut)
}

func __ccgo_fp(f interface{}) uintptr {
	type iface [2]uintptr
	return (*iface)(unsafe.Pointer(&f))[1]
}

func _btreeHeapInsert(tls *libc.TLS, aHeap uintptr, x Tu32) {
	var i, j, v1 Tu32
	var v2 uintptr
	v2 = aHeap
	*(*Tu32)(unsafe.Pointer(v2)) = *(*Tu32)(unsafe.Pointer(v2)) + 1
	v1 = *(*Tu32)(unsafe.Pointer(v2))
	i = v1
	*(*Tu32)(unsafe.Pointer(aHeap + uintptr(i)*4)) = x
	for {
		v1 = i / uint32(2)
		j = v1
		if !(v1 > 0 && *(*Tu32)(unsafe.Pointer(aHeap + uintptr(j)*4)) > *(*Tu32)(unsafe.Pointer(aHeap + uintptr(i)*4))) {
			break
		}
		x = *(*Tu32)(unsafe.Pointer(aHeap + uintptr(j)*4))
		*(*Tu32)(unsafe.Pointer(aHeap + uintptr(j)*4)) = *(*Tu32)(unsafe.Pointer(aHeap + uintptr(i)*4))
		*(*Tu32)(unsafe.Pointer(aHeap + uintptr(i)*4)) = x
		i = j
	}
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

func _dbpageBegin(tls *libc.TLS, pVtab uintptr) (r int32) {
	var pTab uintptr
	pTab = pVtab
	(*TDbpageTable)(unsafe.Pointer(pTab)).FpgnoTrunc = uint32(0)
	return SQLITE_OK
}

func _findLeafNode(tls *libc.TLS, pRtree uintptr, iRowid Ti64, ppLeaf unsafe.Pointer, piNode unsafe.Pointer) (r int32) {
	var iNode Ti64
	var rc int32
	*(*uintptr)(ppLeaf) = uintptr(0)
	Xsqlite3_bind_int64(tls, (*TRtree)(unsafe.Pointer(pRtree)).FpReadRowid, int32(1), iRowid)
	if Xsqlite3_step(tls, (*TRtree)(unsafe.Pointer(pRtree)).FpReadRowid) == 100 {
		iNode = Xsqlite3_column_int64(tls, (*TRtree)(unsafe.Pointer(pRtree)).FpReadRowid, 0)
		if piNode != nil {
			*(*Tsqlite3_int64)(piNode) = iNode
		}
		rc = _nodeAcquire(tls, pRtree, iNode, uintptr(0), ppLeaf)
		Xsqlite3_reset(tls, (*TRtree)(unsafe.Pointer(pRtree)).FpReadRowid)
	} else {
		rc = Xsqlite3_reset(tls, (*TRtree)(unsafe.Pointer(pRtree)).FpReadRowid)
	}
	return rc
}

func _fixLeafParent(tls *libc.TLS, pRtree uintptr, pLeaf uintptr) (r int32) {
	var iNode Ti64
	var pChild, pTest uintptr
	var rc, rc2 int32
	rc = SQLITE_OK
	pChild = pLeaf
	for rc == SQLITE_OK && (*TRtreeNode)(unsafe.Pointer(pChild)).FiNode != 1 && (*TRtreeNode)(unsafe.Pointer(pChild)).FpParent == 0 {
		rc2 = SQLITE_OK
		Xsqlite3_bind_int64(tls, (*TRtree)(unsafe.Pointer(pRtree)).FpReadParent, int32(1), (*TRtreeNode)(unsafe.Pointer(pChild)).FiNode)
		rc = Xsqlite3_step(tls, (*TRtree)(unsafe.Pointer(pRtree)).FpReadParent)
		if rc == 100 {
			iNode = Xsqlite3_column_int64(tls, (*TRtree)(unsafe.Pointer(pRtree)).FpReadParent, 0)
			pTest = pLeaf
			for {
				if !(pTest != 0 && (*TRtreeNode)(unsafe.Pointer(pTest)).FiNode != iNode) {
					break
				}
				goto _1
			_1:
				;
				pTest = (*TRtreeNode)(unsafe.Pointer(pTest)).FpParent
			}
			if pTest == 0 {
				rc2 = _nodeAcquire(tls, pRtree, iNode, uintptr(0), unsafe.Pointer(pChild))
			}
		}
		rc = Xsqlite3_reset(tls, (*TRtree)(unsafe.Pointer(pRtree)).FpReadParent)
		if rc == SQLITE_OK {
			rc = rc2
		}
		if rc == SQLITE_OK && !((*TRtreeNode)(unsafe.Pointer(pChild)).FpParent != 0) {
			rc = int32(267)
		}
		pChild = (*TRtreeNode)(unsafe.Pointer(pChild)).FpParent
	}
	return rc
}

func _fts5ApiColumnCount(tls *libc.TLS, pCtx uintptr) (r int32) {
	var pCsr uintptr
	pCsr = pCtx
	return (*TFts5Config)(unsafe.Pointer((*TFts5Table)(unsafe.Pointer((*TFts5Cursor)(unsafe.Pointer(pCsr)).Fbase.FpVtab)).FpConfig)).FnCol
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

func _fts5ApiUserData(tls *libc.TLS, pCtx uintptr) (r uintptr) {
	var pCsr uintptr
	pCsr = pCtx
	return (*TFts5Auxiliary)(unsafe.Pointer((*TFts5Cursor)(unsafe.Pointer(pCsr)).FpAux)).FpUserData
}

func _fts5AsciiDelete(tls *libc.TLS, p uintptr) {
	Xsqlite3_free(tls, p)
}

func _fts5ColumnSizeCb(tls *libc.TLS, pContext uintptr, tflags int32, pUnused uintptr, nUnused int32, iUnused1 int32, iUnused2 int32) (r int32) {
	var pCnt uintptr
	pCnt = pContext
	_ = pUnused
	_ = nUnused
	_ = iUnused1
	_ = iUnused2
	if tflags&1 == 0 {
		*(*int32)(unsafe.Pointer(pCnt)) = *(*int32)(unsafe.Pointer(pCnt)) + 1
	}
	return SQLITE_OK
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

func _geopolyBBoxFinal(tls *libc.TLS, context uintptr) {
	var p, pBBox uintptr
	pBBox = Xsqlite3_aggregate_context(tls, context, 0)
	if pBBox == 0 {
		return
	}
	p = _geopolyBBox(tls, context, uintptr(0), pBBox+4, nil)
	if p != 0 {
		Xsqlite3_result_blob(tls, context, p+4, int32(4)+int32(8)*(*TGeoPoly)(unsafe.Pointer(p)).FnVertex, uintptr(18446744073709551615))
		Xsqlite3_free(tls, p)
	}
}

func _geopolyBBoxFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr) {
	var p uintptr
	p = _geopolyBBox(tls, context, *(*uintptr)(unsafe.Pointer(argv)), uintptr(0), nil)
	_ = argc
	if p != 0 {
		Xsqlite3_result_blob(tls, context, p+4, int32(4)+int32(8)*(*TGeoPoly)(unsafe.Pointer(p)).FnVertex, uintptr(18446744073709551615))
		Xsqlite3_free(tls, p)
	}
}

func _geopolySwab32(tls *libc.TLS, a uintptr) {
	var t uint8
	t = *(*uint8)(unsafe.Pointer(a))
	*(*uint8)(unsafe.Pointer(a)) = *(*uint8)(unsafe.Pointer(a + 3))
	*(*uint8)(unsafe.Pointer(a + 3)) = t
	t = *(*uint8)(unsafe.Pointer(a + 1))
	*(*uint8)(unsafe.Pointer(a + 1)) = *(*uint8)(unsafe.Pointer(a + 2))
	*(*uint8)(unsafe.Pointer(a + 2)) = t
}

func _last_insert_rowid(tls *libc.TLS, context uintptr, NotUsed int32, NotUsed2 uintptr) {
	var db uintptr
	db = Xsqlite3_context_db_handle(tls, context)
	_ = NotUsed
	_ = NotUsed2
	Xsqlite3_result_int64(tls, context, Xsqlite3_last_insert_rowid(tls, db))
}

func _matchQuality(tls *libc.TLS, p uintptr, nArg int32, enc Tu8) (r int32) {
	var match, v1 int32
	if int32((*TFuncDef)(unsafe.Pointer(p)).FnArg) != nArg {
		if nArg == -int32(2) {
			if (*TFuncDef)(unsafe.Pointer(p)).FxSFunc == 0 {
				v1 = 0
			} else {
				v1 = int32(FUNC_PERFECT_MATCH)
			}
			return v1
		}
		if int32((*TFuncDef)(unsafe.Pointer(p)).FnArg) >= 0 {
			return 0
		}
		if int32((*TFuncDef)(unsafe.Pointer(p)).FnArg) < -int32(2) && nArg < -int32(2)-int32((*TFuncDef)(unsafe.Pointer(p)).FnArg) {
			return 0
		}
	}
	if int32((*TFuncDef)(unsafe.Pointer(p)).FnArg) == nArg {
		match = int32(4)
	} else {
		match = int32(1)
	}
	if uint32(enc) == (*TFuncDef)(unsafe.Pointer(p)).FfuncFlags&3 {
		match = match + 2
	} else {
		if uint32(enc)&(*TFuncDef)(unsafe.Pointer(p)).FfuncFlags&2 != 0 {
			match = match + 1
		}
	}
	return match
}

func _nodeParentIndex(tls *libc.TLS, pRtree uintptr, pNode uintptr, piIndex unsafe.Pointer) (r int32) {
	var pParent uintptr
	pParent = (*TRtreeNode)(unsafe.Pointer(pNode)).FpParent
	if pParent != 0 {
		return _nodeRowidIndex(tls, pRtree, pParent, (*TRtreeNode)(unsafe.Pointer(pNode)).FiNode, piIndex)
	} else {
		*(*int32)(piIndex) = -int32(1)
		return SQLITE_OK
	}
	return r
}

func _nodeReference(tls *libc.TLS, p uintptr) {
	if p != 0 {
		(*TRtreeNode)(unsafe.Pointer(p)).FnRef = (*TRtreeNode)(unsafe.Pointer(p)).FnRef + 1
	}
}

func _nodeRelease(tls *libc.TLS, pRtree uintptr, pNode uintptr) (r int32) {
	var rc int32
	rc = SQLITE_OK
	if pNode != 0 {
		(*TRtreeNode)(unsafe.Pointer(pNode)).FnRef = (*TRtreeNode)(unsafe.Pointer(pNode)).FnRef - 1
		if (*TRtreeNode)(unsafe.Pointer(pNode)).FnRef == 0 {
			(*TRtree)(unsafe.Pointer(pRtree)).FnNodeRef = (*TRtree)(unsafe.Pointer(pRtree)).FnNodeRef - 1
			if (*TRtreeNode)(unsafe.Pointer(pNode)).FiNode == 1 {
				(*TRtree)(unsafe.Pointer(pRtree)).FiDepth = -int32(1)
			}
			if (*TRtreeNode)(unsafe.Pointer(pNode)).FpParent != 0 {
				rc = _nodeRelease(tls, pRtree, (*TRtreeNode)(unsafe.Pointer(pNode)).FpParent)
			}
			if rc == SQLITE_OK {
				rc = _nodeWrite(tls, pRtree, pNode)
			}
			_nodeHashDelete(tls, pRtree, pNode)
			Xsqlite3_free(tls, pNode)
		}
	}
	return rc
}

func _nodeWrite(tls *libc.TLS, pRtree uintptr, pNode uintptr) (r int32) {
	var p uintptr
	var rc int32
	rc = SQLITE_OK
	if (*TRtreeNode)(unsafe.Pointer(pNode)).FisDirty != 0 {
		p = (*TRtree)(unsafe.Pointer(pRtree)).FpWriteNode
		if (*TRtreeNode)(unsafe.Pointer(pNode)).FiNode != 0 {
			Xsqlite3_bind_int64(tls, p, int32(1), (*TRtreeNode)(unsafe.Pointer(pNode)).FiNode)
		} else {
			Xsqlite3_bind_null(tls, p, int32(1))
		}
		Xsqlite3_bind_blob(tls, p, int32(2), (*TRtreeNode)(unsafe.Pointer(pNode)).FzData, (*TRtree)(unsafe.Pointer(pRtree)).FiNodeSize, uintptr(0))
		Xsqlite3_step(tls, p)
		(*TRtreeNode)(unsafe.Pointer(pNode)).FisDirty = 0
		rc = Xsqlite3_reset(tls, p)
		Xsqlite3_bind_null(tls, p, int32(2))
		if (*TRtreeNode)(unsafe.Pointer(pNode)).FiNode == 0 && rc == SQLITE_OK {
			(*TRtreeNode)(unsafe.Pointer(pNode)).FiNode = Xsqlite3_last_insert_rowid(tls, (*TRtree)(unsafe.Pointer(pRtree)).Fdb)
			if (*TRtreeNode)(unsafe.Pointer(pNode)).FiNode == 0 {
				rc = int32(267)
			} else {
				_nodeHashInsert(tls, pRtree, pNode)
			}
		}
	}
	return rc
}

func _parentWrite(tls *libc.TLS, pRtree uintptr, iNode Tsqlite3_int64, iPar Tsqlite3_int64) (r int32) {
	Xsqlite3_bind_int64(tls, (*TRtree)(unsafe.Pointer(pRtree)).FpWriteParent, int32(1), iNode)
	Xsqlite3_bind_int64(tls, (*TRtree)(unsafe.Pointer(pRtree)).FpWriteParent, int32(2), iPar)
	Xsqlite3_step(tls, (*TRtree)(unsafe.Pointer(pRtree)).FpWriteParent)
	return Xsqlite3_reset(tls, (*TRtree)(unsafe.Pointer(pRtree)).FpWriteParent)
}

func _rankStepFunc(tls *libc.TLS, pCtx uintptr, nArg int32, apArg uintptr) {
	var p uintptr
	p = Xsqlite3_aggregate_context(tls, pCtx, int32(24))
	if p != 0 {
		(*TCallCount)(unsafe.Pointer(p)).FnStep = (*TCallCount)(unsafe.Pointer(p)).FnStep + 1
		if (*TCallCount)(unsafe.Pointer(p)).FnValue == 0 {
			(*TCallCount)(unsafe.Pointer(p)).FnValue = (*TCallCount)(unsafe.Pointer(p)).FnStep
		}
	}
	_ = nArg
	_ = apArg
}

func _rankValueFunc(tls *libc.TLS, pCtx uintptr) {
	var p uintptr
	p = Xsqlite3_aggregate_context(tls, pCtx, int32(24))
	if p != 0 {
		Xsqlite3_result_int64(tls, pCtx, (*TCallCount)(unsafe.Pointer(p)).FnValue)
		(*TCallCount)(unsafe.Pointer(p)).FnValue = 0
	}
}

func _removeNode(tls *libc.TLS, pRtree uintptr, pNode uintptr, iHeight int32) (r int32) {
	tls.Alloc(16)
	defer tls.Free(16)
	var iCell, rc, rc2, v1 int32
	var pParent uintptr
	pParent = uintptr(0)
	rc = _nodeParentIndex(tls, pRtree, pNode, unsafe.Pointer(&iCell))
	if rc == SQLITE_OK {
		pParent = (*TRtreeNode)(unsafe.Pointer(pNode)).FpParent
		(*TRtreeNode)(unsafe.Pointer(pNode)).FpParent = uintptr(0)
		rc = _deleteCell(tls, pRtree, pParent, iCell, iHeight+1)
	}
	rc2 = _nodeRelease(tls, pRtree, pParent)
	if rc == SQLITE_OK {
		rc = rc2
	}
	if rc != SQLITE_OK {
		return rc
	}
	Xsqlite3_bind_int64(tls, (*TRtree)(unsafe.Pointer(pRtree)).FpDeleteNode, int32(1), (*TRtreeNode)(unsafe.Pointer(pNode)).FiNode)
	Xsqlite3_step(tls, (*TRtree)(unsafe.Pointer(pRtree)).FpDeleteNode)
	v1 = Xsqlite3_reset(tls, (*TRtree)(unsafe.Pointer(pRtree)).FpDeleteNode)
	rc = v1
	if SQLITE_OK != v1 {
		return rc
	}
	Xsqlite3_bind_int64(tls, (*TRtree)(unsafe.Pointer(pRtree)).FpDeleteParent, int32(1), (*TRtreeNode)(unsafe.Pointer(pNode)).FiNode)
	Xsqlite3_step(tls, (*TRtree)(unsafe.Pointer(pRtree)).FpDeleteParent)
	v1 = Xsqlite3_reset(tls, (*TRtree)(unsafe.Pointer(pRtree)).FpDeleteParent)
	rc = v1
	if SQLITE_OK != v1 {
		return rc
	}
	_nodeHashDelete(tls, pRtree, pNode)
	(*TRtreeNode)(unsafe.Pointer(pNode)).FiNode = int64(iHeight)
	(*TRtreeNode)(unsafe.Pointer(pNode)).FpNext = (*TRtree)(unsafe.Pointer(pRtree)).FpDeleted
	(*TRtreeNode)(unsafe.Pointer(pNode)).FnRef = (*TRtreeNode)(unsafe.Pointer(pNode)).FnRef + 1
	(*TRtree)(unsafe.Pointer(pRtree)).FpDeleted = pNode
	return SQLITE_OK
}

func _rowidWrite(tls *libc.TLS, pRtree uintptr, iRowid Tsqlite3_int64, iNode Tsqlite3_int64) (r int32) {
	Xsqlite3_bind_int64(tls, (*TRtree)(unsafe.Pointer(pRtree)).FpWriteRowid, int32(1), iRowid)
	Xsqlite3_bind_int64(tls, (*TRtree)(unsafe.Pointer(pRtree)).FpWriteRowid, int32(2), iNode)
	Xsqlite3_step(tls, (*TRtree)(unsafe.Pointer(pRtree)).FpWriteRowid)
	return Xsqlite3_reset(tls, (*TRtree)(unsafe.Pointer(pRtree)).FpWriteRowid)
}

func _rtreeInsertCell(tls *libc.TLS, pRtree uintptr, pNode uintptr, pCell uintptr, iHeight int32) (r int32) {
	var pChild uintptr
	var rc int32
	rc = SQLITE_OK
	if iHeight > 0 {
		pChild = _nodeHashLookup(tls, pRtree, (*TRtreeCell)(unsafe.Pointer(pCell)).FiRowid)
		if pChild != 0 {
			_nodeRelease(tls, pRtree, (*TRtreeNode)(unsafe.Pointer(pChild)).FpParent)
			_nodeReference(tls, pNode)
			(*TRtreeNode)(unsafe.Pointer(pChild)).FpParent = pNode
		}
	}
	if _nodeInsertCell(tls, pRtree, pNode, pCell) != 0 {
		rc = _SplitNode(tls, pRtree, pNode, pCell, iHeight)
	} else {
		rc = _AdjustTree(tls, pRtree, pNode, unsafe.Pointer(pCell))
		if rc == SQLITE_OK {
			if iHeight == 0 {
				rc = _rowidWrite(tls, pRtree, (*TRtreeCell)(unsafe.Pointer(pCell)).FiRowid, (*TRtreeNode)(unsafe.Pointer(pNode)).FiNode)
			} else {
				rc = _parentWrite(tls, pRtree, (*TRtreeCell)(unsafe.Pointer(pCell)).FiRowid, (*TRtreeNode)(unsafe.Pointer(pNode)).FiNode)
			}
		}
	}
	return rc
}

func _rtreeNewRowid(tls *libc.TLS, pRtree uintptr, piRowid unsafe.Pointer) (r int32) {
	var rc int32
	Xsqlite3_bind_null(tls, (*TRtree)(unsafe.Pointer(pRtree)).FpWriteRowid, int32(1))
	Xsqlite3_bind_null(tls, (*TRtree)(unsafe.Pointer(pRtree)).FpWriteRowid, int32(2))
	Xsqlite3_step(tls, (*TRtree)(unsafe.Pointer(pRtree)).FpWriteRowid)
	rc = Xsqlite3_reset(tls, (*TRtree)(unsafe.Pointer(pRtree)).FpWriteRowid)
	*(*Ti64)(piRowid) = Xsqlite3_last_insert_rowid(tls, (*TRtree)(unsafe.Pointer(pRtree)).Fdb)
	return rc
}

func _rtreeNext(tls *libc.TLS, pVtabCursor uintptr) (r int32) {
	var pCsr uintptr
	var rc int32
	pCsr = pVtabCursor
	rc = SQLITE_OK
	if (*TRtreeCursor)(unsafe.Pointer(pCsr)).FbAuxValid != 0 {
		(*TRtreeCursor)(unsafe.Pointer(pCsr)).FbAuxValid = uint8(0)
		Xsqlite3_reset(tls, (*TRtreeCursor)(unsafe.Pointer(pCsr)).FpReadAux)
	}
	_rtreeSearchPointPop(tls, pCsr)
	rc = _rtreeStepToLeaf(tls, pCsr)
	return rc
}

func _rtreeReference(tls *libc.TLS, pRtree uintptr) {
	(*TRtree)(unsafe.Pointer(pRtree)).FnBusy = (*TRtree)(unsafe.Pointer(pRtree)).FnBusy + 1
}

func _rtreeSavepoint(tls *libc.TLS, pVtab uintptr, iSavepoint int32) (r int32) {
	var iwt Tu8
	var pRtree uintptr
	pRtree = pVtab
	iwt = (*TRtree)(unsafe.Pointer(pRtree)).FinWrTrans
	_ = iSavepoint
	(*TRtree)(unsafe.Pointer(pRtree)).FinWrTrans = uint8(0)
	_nodeBlobReset(tls, pRtree)
	(*TRtree)(unsafe.Pointer(pRtree)).FinWrTrans = iwt
	return SQLITE_OK
}

func _rtreeValueInt32(tls *libc.TLS, pVal uintptr) (r int32) {
	var v64 Ti64
	v64 = Xsqlite3_value_int64(tls, pVal)
	if v64 > 2147483647 {
		return int32(2147483647)
	}
	if v64 < -int64(2147483648) {
		return int32(-2147483648)
	}
	return int32(v64)
}

func _sqlite3BinaryCompareCollSeq(tls *libc.TLS, pParse uintptr, pLeft uintptr, pRight uintptr) (r uintptr) {
	var pColl uintptr
	if (*TExpr)(unsafe.Pointer(pLeft)).Fflags&512 != 0 {
		pColl = _sqlite3ExprCollSeq(tls, pParse, pLeft)
	} else {
		if pRight != 0 && (*TExpr)(unsafe.Pointer(pRight)).Fflags&512 != 0 {
			pColl = _sqlite3ExprCollSeq(tls, pParse, pRight)
		} else {
			pColl = _sqlite3ExprCollSeq(tls, pParse, pLeft)
			if !(pColl != 0) {
				pColl = _sqlite3ExprCollSeq(tls, pParse, pRight)
			}
		}
	}
	return pColl
}

func _sqlite3BtreeIsInBackup(tls *libc.TLS, p uintptr) (r int32) {
	return libc.BoolInt32((*TBtree)(unsafe.Pointer(p)).FnBackup != 0)
}

func _sqlite3ExprIsConstant(tls *libc.TLS, pParse uintptr, p uintptr) (r int32) {
	return _exprIsConst(tls, pParse, p, int32(1))
}

func _sqlite3ExprIsVector(tls *libc.TLS, pExpr uintptr) (r int32) {
	return libc.BoolInt32(_sqlite3ExprVectorSize(tls, pExpr) > 1)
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

func _sqlite3IntFloatCompare(tls *libc.TLS, i Ti64, r float64) (r1 int32) {
	var y Ti64
	var v1 int32
	if _sqlite3IsNaN(tls, r) != 0 {
		return int32(1)
	} else {
		if r < -libc.Float64FromFloat64(9.223372036854776e+18) {
			return int32(1)
		}
		if r >= float64(9.223372036854776e+18) {
			return -int32(1)
		}
		y = int64(r)
		if i < y {
			return -int32(1)
		}
		if i > y {
			return int32(1)
		}
		if float64(i) < r {
			v1 = -int32(1)
		} else {
			v1 = libc.BoolInt32(float64(i) > r)
		}
		return v1
	}
	return r1
}

func _sqlite3IsBinary(tls *libc.TLS, p uintptr) (r int32) {
	return libc.BoolInt32(p == 0 || (*TCollSeq)(unsafe.Pointer(p)).FxCmp == __ccgo_fp(callback_sqlite3BinaryCompare()))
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

func _sqlite3MallocMutex(tls *libc.TLS) (r uintptr) {
	return _mem0.Fmutex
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

func _sqlite3NoopDestructor(tls *libc.TLS, p uintptr) {
	_ = p
}

func _sqlite3OsFileControl(tls *libc.TLS, id uintptr, op int32, pArg uintptr) (r int32) {
	if (*Tsqlite3_file)(unsafe.Pointer(id)).FpMethods == 0 {
		return int32(SQLITE_NOTFOUND)
	}
	return (*(*func(*libc.TLS, uintptr, int32, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_io_methods)(unsafe.Pointer((*Tsqlite3_file)(unsafe.Pointer(id)).FpMethods)).FxFileControl})))(tls, id, op, pArg)
}

func _sqlite3OsFileSize(tls *libc.TLS, id uintptr, pSize uintptr) (r int32) {
	return (*(*func(*libc.TLS, uintptr, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_io_methods)(unsafe.Pointer((*Tsqlite3_file)(unsafe.Pointer(id)).FpMethods)).FxFileSize})))(tls, id, pSize)
}

func _sqlite3Pcache1Mutex(tls *libc.TLS) (r uintptr) {
	return _pcache1_g.Fmutex
}

func _sqlite3SelectWalkNoop(tls *libc.TLS, NotUsed uintptr, NotUsed2 uintptr) (r int32) {
	_ = NotUsed
	_ = NotUsed2
	return WRC_Continue
}

func _sqlite3VdbeRecordCompare(tls *libc.TLS, nKey1 int32, pKey1 uintptr, pPKey2 uintptr) (r int32) {
	return _sqlite3VdbeRecordCompareWithSkip(tls, nKey1, pKey1, unsafe.Pointer(pPKey2), 0)
}

func _sqlite3VtabUnlockList(tls *libc.TLS, db uintptr) {
	var p, pNext uintptr
	p = (*Tsqlite3)(unsafe.Pointer(db)).FpDisconnect
	if p != 0 {
		(*Tsqlite3)(unsafe.Pointer(db)).FpDisconnect = uintptr(0)
		for cond := true; cond; cond = p != 0 {
			pNext = (*TVTable)(unsafe.Pointer(p)).FpNext
			_sqlite3VtabUnlock(tls, p)
			p = pNext
		}
	}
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

func _sqlite3_prepare_v2__ccgo_gp(tls *libc.TLS, db uintptr, zSql uintptr, nBytes int32, ppStmt unsafe.Pointer, pzTail unsafe.Pointer) (r int32) {
	var rc int32
	rc = _sqlite3LockAndPrepare(tls, db, zSql, nBytes, uint32(SQLITE_PREPARE_SAVESQL), uintptr(0), ppStmt, pzTail)
	return rc
}

func _updateMapping(tls *libc.TLS, pRtree uintptr, iRowid Ti64, pNode uintptr, iHeight int32) (r int32) {
	var p, pChild, xSetMapping, v1 uintptr
	if iHeight == 0 {
		v1 = __ccgo_fp(_rowidWrite)
	} else {
		v1 = __ccgo_fp(_parentWrite)
	}
	xSetMapping = v1
	if iHeight > 0 {
		pChild = _nodeHashLookup(tls, pRtree, iRowid)
		p = pNode
		for {
			if !(p != 0) {
				break
			}
			if p == pChild {
				return int32(267)
			}
			goto _2
		_2:
			;
			p = (*TRtreeNode)(unsafe.Pointer(p)).FpParent
		}
		if pChild != 0 {
			_nodeRelease(tls, pRtree, (*TRtreeNode)(unsafe.Pointer(pChild)).FpParent)
			_nodeReference(tls, pNode)
			(*TRtreeNode)(unsafe.Pointer(pChild)).FpParent = pNode
		}
	}
	if pNode == 0 {
		return int32(SQLITE_ERROR)
	}
	return (*(*func(*libc.TLS, uintptr, Tsqlite3_int64, Tsqlite3_int64) int32)(unsafe.Pointer(&struct{ uintptr }{xSetMapping})))(tls, pRtree, iRowid, (*TRtreeNode)(unsafe.Pointer(pNode)).FiNode)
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
	if nBytes >= 0 && (nBytes == 0 || int32(*(*uint8)(unsafe.Pointer(zSql + uintptr(nBytes-1)))) != 0) {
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

func _createCollation(tls *libc.TLS, db uintptr, zName uintptr, enc Tu8, pCtx uintptr, __ccgo_fp_xCompare uintptr, __ccgo_fp_xDel uintptr) (r int32) {
	var aColl, p, pColl uintptr
	var enc2, j int32
	enc2 = int32(enc)
	if enc2 == 4 || enc2 == 8 {
		enc2 = int32(SQLITE_UTF16LE)
	}
	if enc2 < 1 || enc2 > 3 {
		return _sqlite3MisuseError(tls, int32(191701))
	}
	pColl = _sqlite3FindCollSeq(tls, db, uint8(enc2), zName, 0)
	if pColl != 0 && (*TCollSeq)(unsafe.Pointer(pColl)).FxCmp != 0 {
		if (*Tsqlite3)(unsafe.Pointer(db)).FnVdbeActive != 0 {
			_sqlite3ErrorWithMsg(tls, db, int32(SQLITE_BUSY), __ccgo_ts+26216, 0)
			return int32(SQLITE_BUSY)
		}
		_sqlite3ExpirePreparedStatements(tls, db, 0)
		if int32((*TCollSeq)(unsafe.Pointer(pColl)).Fenc)&int32(-9) == enc2 {
			aColl = _sqlite3HashFind(tls, unsafe.Pointer(db+656), zName)
			j = 0
			for {
				if !(j < 3) {
					break
				}
				p = aColl + uintptr(j)*40
				if int32((*TCollSeq)(unsafe.Pointer(p)).Fenc) == int32((*TCollSeq)(unsafe.Pointer(pColl)).Fenc) {
					if (*TCollSeq)(unsafe.Pointer(p)).FxDel != 0 {
						(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TCollSeq)(unsafe.Pointer(p)).FxDel})))(tls, (*TCollSeq)(unsafe.Pointer(p)).FpUser)
					}
					(*TCollSeq)(unsafe.Pointer(p)).FxCmp = uintptr(0)
				}
				goto _1
			_1:
				;
				j = j + 1
			}
		}
	}
	pColl = _sqlite3FindCollSeq(tls, db, uint8(enc2), zName, int32(1))
	if pColl == 0 {
		return int32(SQLITE_NOMEM)
	}
	(*TCollSeq)(unsafe.Pointer(pColl)).FxCmp = __ccgo_fp_xCompare
	(*TCollSeq)(unsafe.Pointer(pColl)).FpUser = pCtx
	(*TCollSeq)(unsafe.Pointer(pColl)).FxDel = __ccgo_fp_xDel
	(*TCollSeq)(unsafe.Pointer(pColl)).Fenc = uint8(enc2 | int32(enc)&int32(8))
	_sqlite3Error(tls, db, SQLITE_OK)
	return SQLITE_OK
}

func _rtreeCheckNode(tls *libc.TLS, pCheck unsafe.Pointer, iDepth int32, aParent uintptr, iNode Ti64) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var aNode, pCell uintptr
	var i, nCell, nNode int32
	var iVal Ti64
	aNode = uintptr(0)
	nNode = 0
	aNode = _rtreeCheckGetNode(tls, pCheck, iNode, unsafe.Pointer(&nNode))
	if aNode != 0 {
		if nNode < 4 {
			_rtreeCheckAppendMsg(tls, pCheck, __ccgo_ts+29657, libc.VaList(bp+8, iNode, nNode))
		} else {
			if aParent == 0 {
				iDepth = _readInt16(tls, aNode)
				if iDepth > 40 {
					_rtreeCheckAppendMsg(tls, pCheck, __ccgo_ts+29691, libc.VaList(bp+8, iDepth))
					Xsqlite3_free(tls, aNode)
					return
				}
			}
			nCell = _readInt16(tls, aNode+2)
			if int32(4)+nCell*(int32(8)+*(*int32)(unsafe.Add(pCheck, 28))*2*4) > nNode {
				_rtreeCheckAppendMsg(tls, pCheck, __ccgo_ts+29721, libc.VaList(bp+8, iNode, nCell, nNode))
			} else {
				i = 0
				for {
					if !(i < nCell) {
						break
					}
					pCell = aNode + uintptr(int32(4)+i*(int32(8)+*(*int32)(unsafe.Add(pCheck, 28))*2*4))
					iVal = _readInt64(tls, unsafe.Pointer(pCell))
					_rtreeCheckCellCoord(tls, pCheck, iNode, i, pCell+8, aParent)
					if iDepth > 0 {
						_rtreeCheckMapping(tls, pCheck, 0, iVal, iNode)
						_rtreeCheckNode(tls, pCheck, iDepth-1, pCell+8, iVal)
						*(*int32)(unsafe.Add(pCheck, 60)) = *(*int32)(unsafe.Add(pCheck, 60)) + 1
					} else {
						_rtreeCheckMapping(tls, pCheck, int32(1), iVal, iNode)
						*(*int32)(unsafe.Add(pCheck, 56)) = *(*int32)(unsafe.Add(pCheck, 56)) + 1
					}
					goto _1
				_1:
					;
					i = i + 1
				}
			}
		}
		Xsqlite3_free(tls, aNode)
	}
}

func _rtreenode(tls *libc.TLS, ctx uintptr, nArg int32, apArg uintptr) {
	bp := tls.Alloc(1088)
	defer tls.Free(1088)
	var errCode, ii, jj, nData int32
	var nDim64 Ti64
	var pOut uintptr
	var _ TRtreeCell
	var _ TRtreeNode
	var _ TRtree
	_ = nArg
	*(*[40]byte)(unsafe.Pointer(bp)) = [40]byte{}
	*(*[976]byte)(unsafe.Pointer(bp + 40)) = [976]byte{}
	nDim64 = Xsqlite3_value_int64(tls, *(*uintptr)(unsafe.Pointer(apArg)))
	if nDim64 < 1 || nDim64 > 5 {
		return
	}
	(*(*TRtree)(unsafe.Pointer(bp + 40))).FnDim = uint8(nDim64)
	(*(*TRtree)(unsafe.Pointer(bp + 40))).FnDim2 = uint8(int32((*(*TRtree)(unsafe.Pointer(bp + 40))).FnDim) * 2)
	(*(*TRtree)(unsafe.Pointer(bp + 40))).FnBytesPerCell = uint8(int32(8) + int32(8)*int32((*(*TRtree)(unsafe.Pointer(bp + 40))).FnDim))
	(*(*TRtreeNode)(unsafe.Pointer(bp))).FzData = Xsqlite3_value_blob(tls, *(*uintptr)(unsafe.Pointer(apArg + 1*8)))
	if (*(*TRtreeNode)(unsafe.Pointer(bp))).FzData == 0 {
		return
	}
	nData = Xsqlite3_value_bytes(tls, *(*uintptr)(unsafe.Pointer(apArg + 1*8)))
	if nData < 4 {
		return
	}
	if nData < int32(4)+_readInt16(tls, (*TRtreeNode)(unsafe.Pointer(bp)).FzData+2)*int32((*(*TRtree)(unsafe.Pointer(bp + 40))).FnBytesPerCell) {
		return
	}
	pOut = Xsqlite3_str_new(tls, uintptr(0))
	ii = 0
	for {
		if !(ii < _readInt16(tls, (*TRtreeNode)(unsafe.Pointer(bp)).FzData+2)) {
			break
		}
		_nodeGetCell(tls, unsafe.Pointer(bp+40), unsafe.Pointer(bp), ii, unsafe.Pointer(bp+1016))
		if ii > 0 {
			Xsqlite3_str_append(tls, pOut, __ccgo_ts+11667, int32(1))
		}
		Xsqlite3_str_appendf(tls, pOut, __ccgo_ts+29193, libc.VaList(bp+1072, (*(*TRtreeCell)(unsafe.Pointer(bp + 1016))).FiRowid))
		jj = 0
		for {
			if !(jj < int32((*(*TRtree)(unsafe.Pointer(bp + 40))).FnDim2)) {
				break
			}
			Xsqlite3_str_appendf(tls, pOut, __ccgo_ts+29199, libc.VaList(bp+1072, float64(*(*TRtreeValue)(unsafe.Pointer(bp + 1016 + 8 + uintptr(jj)*4)))))
			goto _2
		_2:
			;
			jj = jj + 1
		}
		Xsqlite3_str_append(tls, pOut, __ccgo_ts+27038, int32(1))
		goto _1
	_1:
		;
		ii = ii + 1
	}
	errCode = Xsqlite3_str_errcode(tls, pOut)
	Xsqlite3_result_error_code(tls, ctx, errCode)
	Xsqlite3_result_text(tls, ctx, Xsqlite3_str_finish(tls, pOut), -int32(1), __ccgo_fp(callbackXsqlite3_free()))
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
			_sqlite3ErrorWithMsg(tls, db, int32(SQLITE_BUSY), __ccgo_ts+26081, 0)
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

func _fts5PorterStep1B(tls *libc.TLS, aBuf uintptr, pnBuf unsafe.Pointer) (r int32) {
	var nBuf, ret int32
	ret = 0
	nBuf = *(*int32)(pnBuf)
	switch int32(*(*uint8)(unsafe.Pointer(aBuf + uintptr(nBuf-2)))) {
	case int32('e'):
		if nBuf > 3 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42467, aBuf+uintptr(nBuf-3), uint64(3)) {
			if _fts5Porter_MGt0(tls, aBuf, nBuf-3) != 0 {
				libc.Xmemcpy(tls, aBuf+uintptr(nBuf-3), __ccgo_ts+42471, uint64(2))
				*(*int32)(pnBuf) = nBuf - 3 + 2
			}
		} else {
			if nBuf > 2 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42474, aBuf+uintptr(nBuf-2), uint64(2)) {
				if _fts5Porter_Vowel(tls, aBuf, nBuf-2) != 0 {
					*(*int32)(pnBuf) = nBuf - 2
					ret = int32(1)
				}
			}
		}
	case int32('n'):
		if nBuf > 3 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42477, aBuf+uintptr(nBuf-3), uint64(3)) {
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
	switch int32(*(*uint8)(unsafe.Pointer(aBuf + uintptr(nBuf-2)))) {
	case int32('a'):
		if nBuf > 2 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42281, aBuf+uintptr(nBuf-2), uint64(2)) {
			libc.Xmemcpy(tls, aBuf+uintptr(nBuf-2), __ccgo_ts+42261, uint64(3))
			*(*int32)(pnBuf) = nBuf - 2 + 3
			ret = int32(1)
		}
	case int32('b'):
		if nBuf > 2 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42284, aBuf+uintptr(nBuf-2), uint64(2)) {
			libc.Xmemcpy(tls, aBuf+uintptr(nBuf-2), __ccgo_ts+42287, uint64(3))
			*(*int32)(pnBuf) = nBuf - 2 + 3
			ret = int32(1)
		}
	case int32('i'):
		if nBuf > 2 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42291, aBuf+uintptr(nBuf-2), uint64(2)) {
			libc.Xmemcpy(tls, aBuf+uintptr(nBuf-2), __ccgo_ts+42277, uint64(3))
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
	switch int32(*(*uint8)(unsafe.Pointer(aBuf + uintptr(nBuf-2)))) {
	case int32('a'):
		if nBuf > 7 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42294, aBuf+uintptr(nBuf-7), uint64(7)) {
			if _fts5Porter_MGt0(tls, aBuf, nBuf-7) != 0 {
				libc.Xmemcpy(tls, aBuf+uintptr(nBuf-7), __ccgo_ts+42261, uint64(3))
				*(*int32)(pnBuf) = nBuf - 7 + 3
			}
		} else {
			if nBuf > 6 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42302, aBuf+uintptr(nBuf-6), uint64(6)) {
				if _fts5Porter_MGt0(tls, aBuf, nBuf-6) != 0 {
					libc.Xmemcpy(tls, aBuf+uintptr(nBuf-6), __ccgo_ts+42309, uint64(4))
					*(*int32)(pnBuf) = nBuf - 6 + 4
				}
			}
		}
	case int32('c'):
		if nBuf > 4 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42314, aBuf+uintptr(nBuf-4), uint64(4)) {
			if _fts5Porter_MGt0(tls, aBuf, nBuf-4) != 0 {
				libc.Xmemcpy(tls, aBuf+uintptr(nBuf-4), __ccgo_ts+42210, uint64(4))
				*(*int32)(pnBuf) = nBuf - 4 + 4
			}
		} else {
			if nBuf > 4 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42319, aBuf+uintptr(nBuf-4), uint64(4)) {
				if _fts5Porter_MGt0(tls, aBuf, nBuf-4) != 0 {
					libc.Xmemcpy(tls, aBuf+uintptr(nBuf-4), __ccgo_ts+42205, uint64(4))
					*(*int32)(pnBuf) = nBuf - 4 + 4
				}
			}
		}
	case int32('e'):
		if nBuf > 4 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42324, aBuf+uintptr(nBuf-4), uint64(4)) {
			if _fts5Porter_MGt0(tls, aBuf, nBuf-4) != 0 {
				libc.Xmemcpy(tls, aBuf+uintptr(nBuf-4), __ccgo_ts+42277, uint64(3))
				*(*int32)(pnBuf) = nBuf - 4 + 3
			}
		}
	case int32('g'):
		if nBuf > 4 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42329, aBuf+uintptr(nBuf-4), uint64(4)) {
			if _fts5Porter_MGt0(tls, aBuf, nBuf-4) != 0 {
				libc.Xmemcpy(tls, aBuf+uintptr(nBuf-4), __ccgo_ts+17278, uint64(3))
				*(*int32)(pnBuf) = nBuf - 4 + 3
			}
		}
	case int32('l'):
		if nBuf > 3 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42334, aBuf+uintptr(nBuf-3), uint64(3)) {
			if _fts5Porter_MGt0(tls, aBuf, nBuf-3) != 0 {
				libc.Xmemcpy(tls, aBuf+uintptr(nBuf-3), __ccgo_ts+42287, uint64(3))
				*(*int32)(pnBuf) = nBuf - 3 + 3
			}
		} else {
			if nBuf > 4 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42338, aBuf+uintptr(nBuf-4), uint64(4)) {
				if _fts5Porter_MGt0(tls, aBuf, nBuf-4) != 0 {
					libc.Xmemcpy(tls, aBuf+uintptr(nBuf-4), __ccgo_ts+42202, uint64(2))
					*(*int32)(pnBuf) = nBuf - 4 + 2
				}
			} else {
				if nBuf > 5 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42343, aBuf+uintptr(nBuf-5), uint64(5)) {
					if _fts5Porter_MGt0(tls, aBuf, nBuf-5) != 0 {
						libc.Xmemcpy(tls, aBuf+uintptr(nBuf-5), __ccgo_ts+42246, uint64(3))
						*(*int32)(pnBuf) = nBuf - 5 + 3
					}
				} else {
					if nBuf > 3 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42349, aBuf+uintptr(nBuf-3), uint64(3)) {
						if _fts5Porter_MGt0(tls, aBuf, nBuf-3) != 0 {
							libc.Xmemcpy(tls, aBuf+uintptr(nBuf-3), __ccgo_ts+42353, uint64(1))
							*(*int32)(pnBuf) = nBuf - 3 + 1
						}
					} else {
						if nBuf > 5 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42355, aBuf+uintptr(nBuf-5), uint64(5)) {
							if _fts5Porter_MGt0(tls, aBuf, nBuf-5) != 0 {
								libc.Xmemcpy(tls, aBuf+uintptr(nBuf-5), __ccgo_ts+42269, uint64(3))
								*(*int32)(pnBuf) = nBuf - 5 + 3
							}
						}
					}
				}
			}
		}
	case int32('o'):
		if nBuf > 7 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42361, aBuf+uintptr(nBuf-7), uint64(7)) {
			if _fts5Porter_MGt0(tls, aBuf, nBuf-7) != 0 {
				libc.Xmemcpy(tls, aBuf+uintptr(nBuf-7), __ccgo_ts+42277, uint64(3))
				*(*int32)(pnBuf) = nBuf - 7 + 3
			}
		} else {
			if nBuf > 5 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42369, aBuf+uintptr(nBuf-5), uint64(5)) {
				if _fts5Porter_MGt0(tls, aBuf, nBuf-5) != 0 {
					libc.Xmemcpy(tls, aBuf+uintptr(nBuf-5), __ccgo_ts+42261, uint64(3))
					*(*int32)(pnBuf) = nBuf - 5 + 3
				}
			} else {
				if nBuf > 4 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42375, aBuf+uintptr(nBuf-4), uint64(4)) {
					if _fts5Porter_MGt0(tls, aBuf, nBuf-4) != 0 {
						libc.Xmemcpy(tls, aBuf+uintptr(nBuf-4), __ccgo_ts+42261, uint64(3))
						*(*int32)(pnBuf) = nBuf - 4 + 3
					}
				}
			}
		}
	case int32('s'):
		if nBuf > 5 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42380, aBuf+uintptr(nBuf-5), uint64(5)) {
			if _fts5Porter_MGt0(tls, aBuf, nBuf-5) != 0 {
				libc.Xmemcpy(tls, aBuf+uintptr(nBuf-5), __ccgo_ts+42202, uint64(2))
				*(*int32)(pnBuf) = nBuf - 5 + 2
			}
		} else {
			if nBuf > 7 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42386, aBuf+uintptr(nBuf-7), uint64(7)) {
				if _fts5Porter_MGt0(tls, aBuf, nBuf-7) != 0 {
					libc.Xmemcpy(tls, aBuf+uintptr(nBuf-7), __ccgo_ts+42273, uint64(3))
					*(*int32)(pnBuf) = nBuf - 7 + 3
				}
			} else {
				if nBuf > 7 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42394, aBuf+uintptr(nBuf-7), uint64(7)) {
					if _fts5Porter_MGt0(tls, aBuf, nBuf-7) != 0 {
						libc.Xmemcpy(tls, aBuf+uintptr(nBuf-7), __ccgo_ts+42402, uint64(3))
						*(*int32)(pnBuf) = nBuf - 7 + 3
					}
				} else {
					if nBuf > 7 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42406, aBuf+uintptr(nBuf-7), uint64(7)) {
						if _fts5Porter_MGt0(tls, aBuf, nBuf-7) != 0 {
							libc.Xmemcpy(tls, aBuf+uintptr(nBuf-7), __ccgo_ts+42269, uint64(3))
							*(*int32)(pnBuf) = nBuf - 7 + 3
						}
					}
				}
			}
		}
	case int32('t'):
		if nBuf > 5 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42414, aBuf+uintptr(nBuf-5), uint64(5)) {
			if _fts5Porter_MGt0(tls, aBuf, nBuf-5) != 0 {
				libc.Xmemcpy(tls, aBuf+uintptr(nBuf-5), __ccgo_ts+42202, uint64(2))
				*(*int32)(pnBuf) = nBuf - 5 + 2
			}
		} else {
			if nBuf > 5 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42420, aBuf+uintptr(nBuf-5), uint64(5)) {
				if _fts5Porter_MGt0(tls, aBuf, nBuf-5) != 0 {
					libc.Xmemcpy(tls, aBuf+uintptr(nBuf-5), __ccgo_ts+42273, uint64(3))
					*(*int32)(pnBuf) = nBuf - 5 + 3
				}
			} else {
				if nBuf > 6 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42426, aBuf+uintptr(nBuf-6), uint64(6)) {
					if _fts5Porter_MGt0(tls, aBuf, nBuf-6) != 0 {
						libc.Xmemcpy(tls, aBuf+uintptr(nBuf-6), __ccgo_ts+42287, uint64(3))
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
	switch int32(*(*uint8)(unsafe.Pointer(aBuf + uintptr(nBuf-2)))) {
	case int32('a'):
		if nBuf > 4 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42433, aBuf+uintptr(nBuf-4), uint64(4)) {
			if _fts5Porter_MGt0(tls, aBuf, nBuf-4) != 0 {
				libc.Xmemcpy(tls, aBuf+uintptr(nBuf-4), __ccgo_ts+42218, uint64(2))
				*(*int32)(pnBuf) = nBuf - 4 + 2
			}
		}
	case int32('s'):
		if nBuf > 4 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42438, aBuf+uintptr(nBuf-4), uint64(4)) {
			if _fts5Porter_MGt0(tls, aBuf, nBuf-4) != 0 {
				*(*int32)(pnBuf) = nBuf - 4
			}
		}
	case int32('t'):
		if nBuf > 5 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42443, aBuf+uintptr(nBuf-5), uint64(5)) {
			if _fts5Porter_MGt0(tls, aBuf, nBuf-5) != 0 {
				libc.Xmemcpy(tls, aBuf+uintptr(nBuf-5), __ccgo_ts+42218, uint64(2))
				*(*int32)(pnBuf) = nBuf - 5 + 2
			}
		} else {
			if nBuf > 5 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42449, aBuf+uintptr(nBuf-5), uint64(5)) {
				if _fts5Porter_MGt0(tls, aBuf, nBuf-5) != 0 {
					libc.Xmemcpy(tls, aBuf+uintptr(nBuf-5), __ccgo_ts+42218, uint64(2))
					*(*int32)(pnBuf) = nBuf - 5 + 2
				}
			}
		}
	case int32('u'):
		if nBuf > 3 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42402, aBuf+uintptr(nBuf-3), uint64(3)) {
			if _fts5Porter_MGt0(tls, aBuf, nBuf-3) != 0 {
				*(*int32)(pnBuf) = nBuf - 3
			}
		}
	case int32('v'):
		if nBuf > 5 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42455, aBuf+uintptr(nBuf-5), uint64(5)) {
			if _fts5Porter_MGt0(tls, aBuf, nBuf-5) != 0 {
				*(*int32)(pnBuf) = nBuf - 5
			}
		}
	case int32('z'):
		if nBuf > 5 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42461, aBuf+uintptr(nBuf-5), uint64(5)) {
			if _fts5Porter_MGt0(tls, aBuf, nBuf-5) != 0 {
				libc.Xmemcpy(tls, aBuf+uintptr(nBuf-5), __ccgo_ts+42202, uint64(2))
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
	switch int32(*(*uint8)(unsafe.Pointer(aBuf + uintptr(nBuf-2)))) {
	case int32('a'):
		if nBuf > 2 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42202, aBuf+uintptr(nBuf-2), uint64(2)) {
			if _fts5Porter_MGt1(tls, aBuf, nBuf-2) != 0 {
				*(*int32)(pnBuf) = nBuf - 2
			}
		}
	case int32('c'):
		if nBuf > 4 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42205, aBuf+uintptr(nBuf-4), uint64(4)) {
			if _fts5Porter_MGt1(tls, aBuf, nBuf-4) != 0 {
				*(*int32)(pnBuf) = nBuf - 4
			}
		} else {
			if nBuf > 4 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42210, aBuf+uintptr(nBuf-4), uint64(4)) {
				if _fts5Porter_MGt1(tls, aBuf, nBuf-4) != 0 {
					*(*int32)(pnBuf) = nBuf - 4
				}
			}
		}
	case int32('e'):
		if nBuf > 2 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42215, aBuf+uintptr(nBuf-2), uint64(2)) {
			if _fts5Porter_MGt1(tls, aBuf, nBuf-2) != 0 {
				*(*int32)(pnBuf) = nBuf - 2
			}
		}
	case int32('i'):
		if nBuf > 2 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42218, aBuf+uintptr(nBuf-2), uint64(2)) {
			if _fts5Porter_MGt1(tls, aBuf, nBuf-2) != 0 {
				*(*int32)(pnBuf) = nBuf - 2
			}
		}
	case int32('l'):
		if nBuf > 4 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42221, aBuf+uintptr(nBuf-4), uint64(4)) {
			if _fts5Porter_MGt1(tls, aBuf, nBuf-4) != 0 {
				*(*int32)(pnBuf) = nBuf - 4
			}
		} else {
			if nBuf > 4 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42226, aBuf+uintptr(nBuf-4), uint64(4)) {
				if _fts5Porter_MGt1(tls, aBuf, nBuf-4) != 0 {
					*(*int32)(pnBuf) = nBuf - 4
				}
			}
		}
	case int32('n'):
		if nBuf > 3 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42231, aBuf+uintptr(nBuf-3), uint64(3)) {
			if _fts5Porter_MGt1(tls, aBuf, nBuf-3) != 0 {
				*(*int32)(pnBuf) = nBuf - 3
			}
		} else {
			if nBuf > 5 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42235, aBuf+uintptr(nBuf-5), uint64(5)) {
				if _fts5Porter_MGt1(tls, aBuf, nBuf-5) != 0 {
					*(*int32)(pnBuf) = nBuf - 5
				}
			} else {
				if nBuf > 4 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42241, aBuf+uintptr(nBuf-4), uint64(4)) {
					if _fts5Porter_MGt1(tls, aBuf, nBuf-4) != 0 {
						*(*int32)(pnBuf) = nBuf - 4
					}
				} else {
					if nBuf > 3 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42246, aBuf+uintptr(nBuf-3), uint64(3)) {
						if _fts5Porter_MGt1(tls, aBuf, nBuf-3) != 0 {
							*(*int32)(pnBuf) = nBuf - 3
						}
					}
				}
			}
		}
	case int32('o'):
		if nBuf > 3 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42250, aBuf+uintptr(nBuf-3), uint64(3)) {
			if _fts5Porter_MGt1_and_S_or_T(tls, aBuf, nBuf-3) != 0 {
				*(*int32)(pnBuf) = nBuf - 3
			}
		} else {
			if nBuf > 2 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42254, aBuf+uintptr(nBuf-2), uint64(2)) {
				if _fts5Porter_MGt1(tls, aBuf, nBuf-2) != 0 {
					*(*int32)(pnBuf) = nBuf - 2
				}
			}
		}
	case int32('s'):
		if nBuf > 3 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42257, aBuf+uintptr(nBuf-3), uint64(3)) {
			if _fts5Porter_MGt1(tls, aBuf, nBuf-3) != 0 {
				*(*int32)(pnBuf) = nBuf - 3
			}
		}
	case int32('t'):
		if nBuf > 3 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42261, aBuf+uintptr(nBuf-3), uint64(3)) {
			if _fts5Porter_MGt1(tls, aBuf, nBuf-3) != 0 {
				*(*int32)(pnBuf) = nBuf - 3
			}
		} else {
			if nBuf > 3 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42265, aBuf+uintptr(nBuf-3), uint64(3)) {
				if _fts5Porter_MGt1(tls, aBuf, nBuf-3) != 0 {
					*(*int32)(pnBuf) = nBuf - 3
				}
			}
		}
	case int32('u'):
		if nBuf > 3 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42269, aBuf+uintptr(nBuf-3), uint64(3)) {
			if _fts5Porter_MGt1(tls, aBuf, nBuf-3) != 0 {
				*(*int32)(pnBuf) = nBuf - 3
			}
		}
	case int32('v'):
		if nBuf > 3 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42273, aBuf+uintptr(nBuf-3), uint64(3)) {
			if _fts5Porter_MGt1(tls, aBuf, nBuf-3) != 0 {
				*(*int32)(pnBuf) = nBuf - 3
			}
		}
	case int32('z'):
		if nBuf > 3 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42277, aBuf+uintptr(nBuf-3), uint64(3)) {
			if _fts5Porter_MGt1(tls, aBuf, nBuf-3) != 0 {
				*(*int32)(pnBuf) = nBuf - 3
			}
		}
		break
	}
	return ret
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
				if 0 == Xsqlite3_stricmp(tls, *(*uintptr)(unsafe.Pointer(azArg + uintptr(i)*8)), __ccgo_ts+42481) {
					if int32(*(*uint8)(unsafe.Pointer(zArg))) != 48 && int32(*(*uint8)(unsafe.Pointer(zArg))) != 49 || *(*uint8)(unsafe.Pointer(zArg + 1)) != 0 {
						rc = int32(SQLITE_ERROR)
					} else {
						(*TTrigramTokenizer)(unsafe.Pointer(pNew)).FbFold = libc.BoolInt32(int32(*(*uint8)(unsafe.Pointer(zArg))) == 48)
					}
				} else {
					if 0 == Xsqlite3_stricmp(tls, *(*uintptr)(unsafe.Pointer(azArg + uintptr(i)*8)), __ccgo_ts+42167) {
						if int32(*(*uint8)(unsafe.Pointer(zArg))) != 48 && int32(*(*uint8)(unsafe.Pointer(zArg))) != 49 && int32(*(*uint8)(unsafe.Pointer(zArg))) != 50 || *(*uint8)(unsafe.Pointer(zArg + 1)) != 0 {
							rc = int32(SQLITE_ERROR)
						} else {
							if int32(*(*uint8)(unsafe.Pointer(zArg))) != 48 {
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
			zCat = __ccgo_ts + 42147
			*(*[192]byte)(unsafe.Pointer(p)) = [192]byte{}
			(*TUnicode61Tokenizer)(unsafe.Pointer(p)).FeRemoveDiacritic = int32(FTS5_REMOVE_DIACRITICS_SIMPLE)
			(*TUnicode61Tokenizer)(unsafe.Pointer(p)).FnFold = int32(64)
			(*TUnicode61Tokenizer)(unsafe.Pointer(p)).FaFold = Xsqlite3_malloc64(tls, uint64(uint64((*TUnicode61Tokenizer)(unsafe.Pointer(p)).FnFold)*1))
			if (*TUnicode61Tokenizer)(unsafe.Pointer(p)).FaFold == 0 {
				rc = int32(SQLITE_NOMEM)
			}
			i = 0
			for {
				if !(rc == SQLITE_OK && i < nArg) {
					break
				}
				if 0 == Xsqlite3_stricmp(tls, *(*uintptr)(unsafe.Pointer(azArg + uintptr(i)*8)), __ccgo_ts+42156) {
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
				if 0 == Xsqlite3_stricmp(tls, *(*uintptr)(unsafe.Pointer(azArg + uintptr(i)*8)), __ccgo_ts+42167) {
					if int32(*(*uint8)(unsafe.Pointer(zArg))) != 48 && int32(*(*uint8)(unsafe.Pointer(zArg))) != 49 && int32(*(*uint8)(unsafe.Pointer(zArg))) != 50 || *(*uint8)(unsafe.Pointer(zArg + 1)) != 0 {
						rc = int32(SQLITE_ERROR)
					} else {
						(*TUnicode61Tokenizer)(unsafe.Pointer(p)).FeRemoveDiacritic = int32(*(*uint8)(unsafe.Pointer(zArg))) - 48
					}
				} else {
					if 0 == Xsqlite3_stricmp(tls, *(*uintptr)(unsafe.Pointer(azArg + uintptr(i)*8)), __ccgo_ts+42125) {
						rc = _fts5UnicodeAddExceptions(tls, p, zArg, int32(1))
					} else {
						if 0 == Xsqlite3_stricmp(tls, *(*uintptr)(unsafe.Pointer(azArg + uintptr(i)*8)), __ccgo_ts+42136) {
							rc = _fts5UnicodeAddExceptions(tls, p, zArg, 0)
						} else {
							if 0 == Xsqlite3_stricmp(tls, *(*uintptr)(unsafe.Pointer(azArg + uintptr(i)*8)), __ccgo_ts+42156) {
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

func _geopolySvgFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var cSep uint8
	var db, p, x, z uintptr
	var i int32
	if argc < 1 {
		return
	}
	p = _geopolyFuncParam(tls, context, *(*uintptr)(unsafe.Pointer(argv)), nil)
	if p != 0 {
		db = Xsqlite3_context_db_handle(tls, context)
		x = Xsqlite3_str_new(tls, db)
		cSep = uint8('\'')
		Xsqlite3_str_appendf(tls, x, __ccgo_ts+30040, 0)
		i = 0
		for {
			if !(i < (*TGeoPoly)(unsafe.Pointer(p)).FnVertex) {
				break
			}
			Xsqlite3_str_appendf(tls, x, __ccgo_ts+30058, libc.VaList(bp+8, int32(cSep), float64(*(*TGeoCoord)(unsafe.Pointer(p + 8 + uintptr(i*2)*4))), float64(*(*TGeoCoord)(unsafe.Pointer(p + 8 + uintptr(i*2+1)*4)))))
			cSep = uint8(' ')
			goto _1
		_1:
			;
			i = i + 1
		}
		Xsqlite3_str_appendf(tls, x, __ccgo_ts+30066, libc.VaList(bp+8, float64(*(*TGeoCoord)(unsafe.Pointer(p + 8 + uintptr(0)))), float64(*(*TGeoCoord)(unsafe.Pointer(p + 8 + uintptr(4))))))
		i = int32(1)
		for {
			if !(i < argc) {
				break
			}
			z = Xsqlite3_value_text(tls, *(*uintptr)(unsafe.Pointer(argv + uintptr(i)*8)))
			if z != 0 && *(*uint8)(unsafe.Pointer(z)) != 0 {
				Xsqlite3_str_appendf(tls, x, __ccgo_ts+30074, libc.VaList(bp+8, z))
			}
			goto _2
		_2:
			;
			i = i + 1
		}
		Xsqlite3_str_appendf(tls, x, __ccgo_ts+30078, 0)
		Xsqlite3_result_text(tls, context, Xsqlite3_str_finish(tls, x), -int32(1), __ccgo_fp(callbackXsqlite3_free()))
		Xsqlite3_free(tls, p)
	}
}

func _jsonEachConnect(tls *libc.TLS, db uintptr, pAux uintptr, argc int32, argv uintptr, ppVtab uintptr, pzErr uintptr) (r int32) {
	var pNew uintptr
	var rc, v1 int32
	_ = pzErr
	_ = argc
	_ = pAux
	rc = Xsqlite3_declare_vtab(tls, db, __ccgo_ts+27043)
	if rc == SQLITE_OK {
		pNew = _sqlite3DbMallocZero(tls, db, uint64(40))
		*(*uintptr)(unsafe.Pointer(ppVtab)) = pNew
		if pNew == 0 {
			return int32(SQLITE_NOMEM)
		}
		Xsqlite3_vtab_config(tls, db, int32(SQLITE_VTAB_INNOCUOUS), 0)
		(*TJsonEachConnection)(unsafe.Pointer(pNew)).Fdb = db
		if int32(*(*uint8)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(argv)) + 4))) == 98 {
			v1 = int32(2)
		} else {
			v1 = int32(1)
		}
		(*TJsonEachConnection)(unsafe.Pointer(pNew)).FeMode = uint8(v1)
		(*TJsonEachConnection)(unsafe.Pointer(pNew)).FbRecursive = libc.BoolUint8(int32(*(*uint8)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(argv)) + uintptr(int32(4)+int32((*TJsonEachConnection)(unsafe.Pointer(pNew)).FeMode))))) == 116)
	}
	return rc
}

func _getTempStore(tls *libc.TLS, z uintptr) (r int32) {
	if int32(*(*uint8)(unsafe.Pointer(z))) >= 48 && int32(*(*uint8)(unsafe.Pointer(z))) <= 50 {
		return int32(*(*uint8)(unsafe.Pointer(z))) - 48
	} else {
		if _sqlite3StrICmp(tls, z, __ccgo_ts+18105) == 0 {
			return int32(1)
		} else {
			if _sqlite3StrICmp(tls, z, __ccgo_ts+19146) == 0 {
				return int32(2)
			} else {
				return 0
			}
		}
	}
	return r
}

func _dbpageConnect(tls *libc.TLS, db uintptr, pAux uintptr, argc int32, argv uintptr, ppVtab uintptr, pzErr uintptr) (r int32) {
	var pTab uintptr
	var rc int32
	pTab = uintptr(0)
	rc = SQLITE_OK
	_ = pAux
	_ = argc
	_ = argv
	_ = pzErr
	Xsqlite3_vtab_config(tls, db, int32(SQLITE_VTAB_DIRECTONLY), 0)
	Xsqlite3_vtab_config(tls, db, int32(SQLITE_VTAB_USES_ALL_SCHEMAS), 0)
	rc = Xsqlite3_declare_vtab(tls, db, __ccgo_ts+35223)
	if rc == SQLITE_OK {
		pTab = Xsqlite3_malloc64(tls, uint64(40))
		if pTab == 0 {
			rc = int32(SQLITE_NOMEM)
		}
	}
	if rc == SQLITE_OK {
		*(*[40]byte)(unsafe.Pointer(pTab)) = [40]byte{}
		(*TDbpageTable)(unsafe.Pointer(pTab)).Fdb = db
	}
	*(*uintptr)(unsafe.Pointer(ppVtab)) = pTab
	return rc
}

func _deserializeGeometry(tls *libc.TLS, pValue uintptr, pCons uintptr) (r int32) {
	var pBlob, pInfo, pSrc uintptr
	pSrc = Xsqlite3_value_pointer(tls, pValue, __ccgo_ts+27676)
	if pSrc == 0 {
		return int32(SQLITE_ERROR)
	}
	pInfo = Xsqlite3_malloc64(tls, uint64(112)+uint64((*TRtreeMatchArg)(unsafe.Pointer(pSrc)).FiSize))
	if !(pInfo != 0) {
		return int32(SQLITE_NOMEM)
	}
	*(*[112]byte)(unsafe.Pointer(pInfo)) = [112]byte{}
	pBlob = pInfo + 1*112
	libc.Xmemcpy(tls, pBlob, pSrc, uint64((*TRtreeMatchArg)(unsafe.Pointer(pSrc)).FiSize))
	(*Tsqlite3_rtree_query_info)(unsafe.Pointer(pInfo)).FpContext = (*TRtreeMatchArg)(unsafe.Pointer(pBlob)).Fcb.FpContext
	(*Tsqlite3_rtree_query_info)(unsafe.Pointer(pInfo)).FnParam = (*TRtreeMatchArg)(unsafe.Pointer(pBlob)).FnParam
	(*Tsqlite3_rtree_query_info)(unsafe.Pointer(pInfo)).FaParam = pBlob + 56
	(*Tsqlite3_rtree_query_info)(unsafe.Pointer(pInfo)).FapSqlParam = (*TRtreeMatchArg)(unsafe.Pointer(pBlob)).FapSqlParam
	if (*TRtreeMatchArg)(unsafe.Pointer(pBlob)).Fcb.FxGeom != 0 {
		*(*uintptr)(unsafe.Pointer(pCons + 8)) = (*TRtreeMatchArg)(unsafe.Pointer(pBlob)).Fcb.FxGeom
	} else {
		(*TRtreeConstraint)(unsafe.Pointer(pCons)).Fop = int32(RTREE_QUERY)
		*(*uintptr)(unsafe.Pointer(pCons + 8)) = (*TRtreeMatchArg)(unsafe.Pointer(pBlob)).Fcb.FxQueryFunc
	}
	(*TRtreeConstraint)(unsafe.Pointer(pCons)).FpInfo = pInfo
	return SQLITE_OK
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
				if 0 == Xsqlite3_stricmp(tls, *(*uintptr)(unsafe.Pointer(azArg + uintptr(i)*8)), __ccgo_ts+42125) {
					_fts5AsciiAddExceptions(tls, p, zArg, int32(1))
				} else {
					if 0 == Xsqlite3_stricmp(tls, *(*uintptr)(unsafe.Pointer(azArg + uintptr(i)*8)), __ccgo_ts+42136) {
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
		z = __ccgo_ts + 37545
		Xsqlite3_result_error(tls, pCtx, z, -int32(1))
		return
	}
	eType = Xsqlite3_value_numeric_type(tls, *(*uintptr)(unsafe.Pointer(apVal)))
	if eType != 1 {
		z1 = __ccgo_ts + 37601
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
		*(*uintptr)(unsafe.Add(p, 96)) = Xsqlite3_mprintf(tls, __ccgo_ts+37440, libc.VaList(bp+8, *(*uintptr)(unsafe.Add(p, 96)), n, z))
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
		zErr = __ccgo_ts + 37447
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
		Xsqlite3_result_text(tls, pCtx, __ccgo_ts+1732, -int32(1), uintptr(0))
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
		rc = Xsqlite3_create_module_v2(tls, db, __ccgo_ts+41007, uintptr(unsafe.Pointer(&_fts5Mod)), p, __ccgo_fp(_fts5ModuleDestroy))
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
			rc = Xsqlite3_create_function(tls, db, __ccgo_ts+41007, int32(1), int32(SQLITE_UTF8), p, __ccgo_fp(_fts5Fts5Func), uintptr(0), uintptr(0))
		}
		if rc == SQLITE_OK {
			rc = Xsqlite3_create_function(tls, db, __ccgo_ts+41012, 0, int32(2099201), p, __ccgo_fp(_fts5SourceIdFunc), uintptr(0), uintptr(0))
		}
		if rc == SQLITE_OK {
			rc = Xsqlite3_create_function(tls, db, __ccgo_ts+41027, int32(2), int32(19922945), p, __ccgo_fp(_fts5LocaleFunc), uintptr(0), uintptr(0))
		}
		if rc == SQLITE_OK {
			rc = Xsqlite3_create_function(tls, db, __ccgo_ts+41039, int32(1), int32(18874369), p, __ccgo_fp(_fts5InsttokenFunc), uintptr(0), uintptr(0))
		}
	}
	return rc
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
	zBase = __ccgo_ts + 42185
	*(*uintptr)(unsafe.Pointer(bp + 8)) = uintptr(0)
	for nArg > 0 {
		if Xsqlite3_stricmp(tls, *(*uintptr)(unsafe.Pointer(azArg)), __ccgo_ts+42195) == 0 {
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
		zErr = __ccgo_ts + 37497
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

func _geopolyUpdate(tls *libc.TLS, pVtab uintptr, nData int32, aData uintptr, pRowid uintptr) (r int32) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var coordChange, jj, nChange, newRowidValid, oldRowidValid, rc, rc2, steprc int32
	var newRowid, oldRowid Ti64
	var p, pLeaf, pRtree, pUp, v3 uintptr
	var v1 int64
	var v4 bool
	var _ TRtreeCell
	pRtree = pVtab
	rc = SQLITE_OK
	coordChange = 0
	if (*TRtree)(unsafe.Pointer(pRtree)).FnNodeRef != 0 {
		return int32(518)
	}
	_rtreeReference(tls, pRtree)
	oldRowidValid = libc.BoolInt32(Xsqlite3_value_type(tls, *(*uintptr)(unsafe.Pointer(aData))) != 5)
	if oldRowidValid != 0 {
		v1 = Xsqlite3_value_int64(tls, *(*uintptr)(unsafe.Pointer(aData)))
	} else {
		v1 = 0
	}
	oldRowid = v1
	newRowidValid = libc.BoolInt32(nData > 1 && Xsqlite3_value_type(tls, *(*uintptr)(unsafe.Pointer(aData + 1*8))) != 5)
	if newRowidValid != 0 {
		v1 = Xsqlite3_value_int64(tls, *(*uintptr)(unsafe.Pointer(aData + 1*8)))
	} else {
		v1 = 0
	}
	newRowid = v1
	(*(*TRtreeCell)(unsafe.Pointer(bp))).FiRowid = newRowid
	if nData > 1 && (!(oldRowidValid != 0) || !(Xsqlite3_value_nochange(tls, *(*uintptr)(unsafe.Pointer(aData + 2*8))) != 0) || oldRowid != newRowid) {
		_geopolyBBox(tls, uintptr(0), *(*uintptr)(unsafe.Pointer(aData + 2*8)), bp+8, unsafe.Pointer(&rc))
		if rc != 0 {
			if rc == 1 {
				(*Tsqlite3_vtab)(unsafe.Pointer(pVtab)).FzErrMsg = Xsqlite3_mprintf(tls, __ccgo_ts+30169, 0)
			}
			goto geopoly_update_end
		}
		coordChange = int32(1)
		if newRowidValid != 0 && (!(oldRowidValid != 0) || oldRowid != newRowid) {
			Xsqlite3_bind_int64(tls, (*TRtree)(unsafe.Pointer(pRtree)).FpReadRowid, int32(1), (*(*TRtreeCell)(unsafe.Pointer(bp))).FiRowid)
			steprc = Xsqlite3_step(tls, (*TRtree)(unsafe.Pointer(pRtree)).FpReadRowid)
			rc = Xsqlite3_reset(tls, (*TRtree)(unsafe.Pointer(pRtree)).FpReadRowid)
			if int32(SQLITE_ROW) == steprc {
				if Xsqlite3_vtab_on_conflict(tls, (*TRtree)(unsafe.Pointer(pRtree)).Fdb) == 5 {
					rc = _rtreeDeleteRowid(tls, pRtree, (*(*TRtreeCell)(unsafe.Pointer(bp))).FiRowid)
				} else {
					rc = _rtreeConstraintError(tls, pRtree, 0)
				}
			}
		}
	}
	if rc == SQLITE_OK && (nData == 1 || coordChange != 0 && oldRowidValid != 0) {
		rc = _rtreeDeleteRowid(tls, pRtree, oldRowid)
	}
	if rc == SQLITE_OK && nData > 1 && coordChange != 0 {
		pLeaf = uintptr(0)
		if !(newRowidValid != 0) {
			rc = _rtreeNewRowid(tls, pRtree, unsafe.Pointer(bp))
		}
		*(*Tsqlite_int64)(unsafe.Pointer(pRowid)) = (*(*TRtreeCell)(unsafe.Pointer(bp))).FiRowid
		if rc == SQLITE_OK {
			rc = _ChooseLeaf(tls, pRtree, unsafe.Pointer(bp), 0, unsafe.Pointer(&pLeaf))
		}
		if rc == SQLITE_OK {
			rc = _rtreeInsertCell(tls, pRtree, pLeaf, bp, 0)
			rc2 = _nodeRelease(tls, pRtree, pLeaf)
			if rc == SQLITE_OK {
				rc = rc2
			}
		}
	}
	if rc == SQLITE_OK && nData > 1 {
		pUp = (*TRtree)(unsafe.Pointer(pRtree)).FpWriteAux
		nChange = 0
		Xsqlite3_bind_int64(tls, pUp, int32(1), (*(*TRtreeCell)(unsafe.Pointer(bp))).FiRowid)
		if Xsqlite3_value_nochange(tls, *(*uintptr)(unsafe.Pointer(aData + 2*8))) != 0 {
			Xsqlite3_bind_null(tls, pUp, int32(2))
		} else {
			p = uintptr(0)
			if v4 = Xsqlite3_value_type(tls, *(*uintptr)(unsafe.Pointer(aData + 2*8))) == 3; v4 {
				v3 = _geopolyFuncParam(tls, uintptr(0), *(*uintptr)(unsafe.Pointer(aData + 2*8)), unsafe.Pointer(&rc))
				p = v3
			}
			if v4 && v3 != 0 && rc == SQLITE_OK {
				Xsqlite3_bind_blob(tls, pUp, int32(2), p+4, int32(4)+int32(8)*(*TGeoPoly)(unsafe.Pointer(p)).FnVertex, uintptr(18446744073709551615))
			} else {
				Xsqlite3_bind_value(tls, pUp, int32(2), *(*uintptr)(unsafe.Pointer(aData + 2*8)))
			}
			Xsqlite3_free(tls, p)
			nChange = int32(1)
		}
		jj = int32(1)
		for {
			if !(jj < nData-2) {
				break
			}
			nChange = nChange + 1
			Xsqlite3_bind_value(tls, pUp, jj+2, *(*uintptr)(unsafe.Pointer(aData + uintptr(jj+2)*8)))
			goto _5
		_5:
			;
			jj = jj + 1
		}
		if nChange != 0 {
			Xsqlite3_step(tls, pUp)
			rc = Xsqlite3_reset(tls, pUp)
		}
	}
	goto geopoly_update_end
geopoly_update_end:
	;
	_rtreeRelease(tls, pRtree)
	return rc
}

func _invalidateTempStorage(tls *libc.TLS, pParse uintptr) (r int32) {
	var db uintptr
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	if (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + 1*32))).FpBt != 0 {
		if !((*Tsqlite3)(unsafe.Pointer(db)).FautoCommit != 0) || _sqlite3BtreeTxnState(tls, (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + 1*32))).FpBt) != SQLITE_TXN_NONE {
			_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+19153, 0)
			return int32(SQLITE_ERROR)
		}
		_sqlite3BtreeClose(tls, (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + 1*32))).FpBt)
		(*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + 1*32))).FpBt = uintptr(0)
		_sqlite3ResetAllSchemasOfConnection(tls, db)
	}
	return SQLITE_OK
}

func _nodeAcquire(tls *libc.TLS, pRtree uintptr, iNode Ti64, pParent uintptr, ppNode unsafe.Pointer) (r int32) {
	var pBlob, pNode, v1 uintptr
	var rc int32
	rc = SQLITE_OK
	pNode = uintptr(0)
	v1 = _nodeHashLookup(tls, pRtree, iNode)
	pNode = v1
	if v1 != 0 {
		if pParent != 0 && pParent != (*TRtreeNode)(unsafe.Pointer(pNode)).FpParent {
			return int32(267)
		}
		(*TRtreeNode)(unsafe.Pointer(pNode)).FnRef = (*TRtreeNode)(unsafe.Pointer(pNode)).FnRef + 1
		*(*uintptr)(ppNode) = pNode
		return SQLITE_OK
	}
	if (*TRtree)(unsafe.Pointer(pRtree)).FpNodeBlob != 0 {
		pBlob = (*TRtree)(unsafe.Pointer(pRtree)).FpNodeBlob
		(*TRtree)(unsafe.Pointer(pRtree)).FpNodeBlob = uintptr(0)
		rc = Xsqlite3_blob_reopen(tls, pBlob, iNode)
		(*TRtree)(unsafe.Pointer(pRtree)).FpNodeBlob = pBlob
		if rc != 0 {
			_nodeBlobReset(tls, pRtree)
			if rc == 7 {
				return int32(SQLITE_NOMEM)
			}
		}
	}
	if (*TRtree)(unsafe.Pointer(pRtree)).FpNodeBlob == 0 {
		rc = _sqlite3_blob_open__ccgo_gp(tls, (*TRtree)(unsafe.Pointer(pRtree)).Fdb, (*TRtree)(unsafe.Pointer(pRtree)).FzDb, (*TRtree)(unsafe.Pointer(pRtree)).FzNodeName, __ccgo_ts+27589, iNode, 0, unsafe.Pointer(pRtree+120))
	}
	if rc != 0 {
		*(*uintptr)(ppNode) = uintptr(0)
		if rc == 1 {
			rc = int32(267)
		}
	} else {
		if iNode <= 0 {
			rc = int32(267)
		} else {
			if (*TRtree)(unsafe.Pointer(pRtree)).FiNodeSize == Xsqlite3_blob_bytes(tls, (*TRtree)(unsafe.Pointer(pRtree)).FpNodeBlob) {
				pNode = Xsqlite3_malloc64(tls, uint64(uint64(40)+uint64((*TRtree)(unsafe.Pointer(pRtree)).FiNodeSize)))
				if !(pNode != 0) {
					rc = int32(SQLITE_NOMEM)
				} else {
					(*TRtreeNode)(unsafe.Pointer(pNode)).FpParent = pParent
					(*TRtreeNode)(unsafe.Pointer(pNode)).FzData = pNode + 1*40
					(*TRtreeNode)(unsafe.Pointer(pNode)).FnRef = int32(1)
					(*TRtree)(unsafe.Pointer(pRtree)).FnNodeRef = (*TRtree)(unsafe.Pointer(pRtree)).FnNodeRef + 1
					(*TRtreeNode)(unsafe.Pointer(pNode)).FiNode = iNode
					(*TRtreeNode)(unsafe.Pointer(pNode)).FisDirty = 0
					(*TRtreeNode)(unsafe.Pointer(pNode)).FpNext = uintptr(0)
					rc = Xsqlite3_blob_read(tls, (*TRtree)(unsafe.Pointer(pRtree)).FpNodeBlob, (*TRtreeNode)(unsafe.Pointer(pNode)).FzData, (*TRtree)(unsafe.Pointer(pRtree)).FiNodeSize, 0)
				}
			}
		}
	}
	if rc == SQLITE_OK && pNode != 0 && iNode == 1 {
		(*TRtree)(unsafe.Pointer(pRtree)).FiDepth = _readInt16(tls, (*TRtreeNode)(unsafe.Pointer(pNode)).FzData)
		if (*TRtree)(unsafe.Pointer(pRtree)).FiDepth >= 40 {
			rc = int32(267)
		}
	}
	if pNode != 0 && rc == SQLITE_OK {
		if _readInt16(tls, (*TRtreeNode)(unsafe.Pointer(pNode)).FzData+2) > ((*TRtree)(unsafe.Pointer(pRtree)).FiNodeSize-4)/int32((*TRtree)(unsafe.Pointer(pRtree)).FnBytesPerCell) {
			rc = int32(267)
		}
	}
	if rc == SQLITE_OK {
		if pNode != 0 {
			_nodeReference(tls, pParent)
			_nodeHashInsert(tls, pRtree, pNode)
		} else {
			rc = int32(267)
		}
		*(*uintptr)(ppNode) = pNode
	} else {
		_nodeBlobReset(tls, pRtree)
		if pNode != 0 {
			(*TRtree)(unsafe.Pointer(pRtree)).FnNodeRef = (*TRtree)(unsafe.Pointer(pRtree)).FnNodeRef - 1
			Xsqlite3_free(tls, pNode)
		}
		*(*uintptr)(ppNode) = uintptr(0)
	}
	return rc
}

func _roundFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var n Ti64
	var r, v1 float64
	var zBuf uintptr
	n = 0
	if argc == 2 {
		if int32(SQLITE_NULL) == Xsqlite3_value_type(tls, *(*uintptr)(unsafe.Pointer(argv + 1*8))) {
			return
		}
		n = Xsqlite3_value_int64(tls, *(*uintptr)(unsafe.Pointer(argv + 1*8)))
		if n > 30 {
			n = int64(30)
		}
		if n < 0 {
			n = 0
		}
	}
	if Xsqlite3_value_type(tls, *(*uintptr)(unsafe.Pointer(argv))) == 5 {
		return
	}
	r = Xsqlite3_value_double(tls, *(*uintptr)(unsafe.Pointer(argv)))
	if r < -libc.Float64FromFloat64(4.503599627370496e+15) || r > +libc.Float64FromFloat64(4.503599627370496e+15) {
	} else {
		if n == 0 {
			if r < libc.Float64FromInt32(0) {
				v1 = -libc.Float64FromFloat64(0.5)
			} else {
				v1 = +libc.Float64FromFloat64(0.5)
			}
			r = float64(int64(r + v1))
		} else {
			zBuf = Xsqlite3_mprintf(tls, __ccgo_ts+16588, libc.VaList(bp+8, int32(n), r))
			if zBuf == 0 {
				Xsqlite3_result_error_nomem(tls, context)
				return
			}
			_sqlite3AtoF(tls, zBuf, unsafe.Pointer(&r))
			Xsqlite3_free(tls, zBuf)
		}
	}
	Xsqlite3_result_double(tls, context, r)
}

func _rtreeCheckAppendMsg(tls *libc.TLS, pCheck unsafe.Pointer, zFmt uintptr, va uintptr) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var ap Tva_list
	var z, v1 uintptr
	ap = va
	if *(*int32)(unsafe.Add(pCheck, 64)) == SQLITE_OK && *(*int32)(unsafe.Add(pCheck, 80)) < 100 {
		z = Xsqlite3_vmprintf(tls, zFmt, ap)
		if z == 0 {
			*(*int32)(unsafe.Add(pCheck, 64)) = int32(SQLITE_NOMEM)
		} else {
			if *(*uintptr)(unsafe.Add(pCheck, 72)) != 0 {
				v1 = __ccgo_ts + 4394
			} else {
				v1 = __ccgo_ts + 1732
			}
			*(*uintptr)(unsafe.Add(pCheck, 72)) = Xsqlite3_mprintf(tls, __ccgo_ts+29236, libc.VaList(bp+8, *(*uintptr)(unsafe.Add(pCheck, 72)), v1, z))
			if *(*uintptr)(unsafe.Add(pCheck, 72)) == 0 {
				*(*int32)(unsafe.Add(pCheck, 64)) = int32(SQLITE_NOMEM)
			}
		}
		*(*int32)(unsafe.Add(pCheck, 80)) = *(*int32)(unsafe.Add(pCheck, 80)) + 1
	}
}

func _rtreeCheckCellCoord(tls *libc.TLS, pCheck unsafe.Pointer, iNode Ti64, iCell int32, pCell uintptr, pParent uintptr) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var c1, c2, p1, p2 TRtreeCoord
	var i, v2, v3 int32
	var v5 bool
	i = 0
	for {
		if !(i < *(*int32)(unsafe.Add(pCheck, 28))) {
			break
		}
		_readCoord(tls, pCell+uintptr(int32(8)*i), unsafe.Pointer(&c1))
		_readCoord(tls, pCell+uintptr(int32(4)*(int32(2)*i+1)), unsafe.Pointer(&c2))
		if *(*int32)(unsafe.Add(pCheck, 24)) != 0 {
			v2 = libc.BoolInt32(*(*int32)(unsafe.Pointer(&c1)) > *(*int32)(unsafe.Pointer(&c2)))
		} else {
			v2 = libc.BoolInt32(*(*TRtreeValue)(unsafe.Pointer(&c1)) > *(*TRtreeValue)(unsafe.Pointer(&c2)))
		}
		if v2 != 0 {
			_rtreeCheckAppendMsg(tls, pCheck, __ccgo_ts+29542, libc.VaList(bp+8, i, iCell, iNode))
		}
		if pParent != 0 {
			_readCoord(tls, pParent+uintptr(int32(8)*i), unsafe.Pointer(&p1))
			_readCoord(tls, pParent+uintptr(int32(4)*(int32(2)*i+1)), unsafe.Pointer(&p2))
			if *(*int32)(unsafe.Add(pCheck, 24)) != 0 {
				v2 = libc.BoolInt32(*(*int32)(unsafe.Pointer(&c1)) < *(*int32)(unsafe.Pointer(&p1)))
			} else {
				v2 = libc.BoolInt32(*(*TRtreeValue)(unsafe.Pointer(&c1)) < *(*TRtreeValue)(unsafe.Pointer(&p1)))
			}
			if v5 = v2 != 0; !v5 {
				if *(*int32)(unsafe.Add(pCheck, 24)) != 0 {
					v3 = libc.BoolInt32(*(*int32)(unsafe.Pointer(&c2)) > *(*int32)(unsafe.Pointer(&p2)))
				} else {
					v3 = libc.BoolInt32(*(*TRtreeValue)(unsafe.Pointer(&c2)) > *(*TRtreeValue)(unsafe.Pointer(&p2)))
				}
			}
			if v5 || v3 != 0 {
				_rtreeCheckAppendMsg(tls, pCheck, __ccgo_ts+29590, libc.VaList(bp+8, i, iCell, iNode))
			}
		}
		goto _1
	_1:
		;
		i = i + 1
	}
}

func _rtreeCheckCount(tls *libc.TLS, pCheck unsafe.Pointer, zTbl uintptr, nExpect Ti64) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var nActual Ti64
	var pCount uintptr
	if *(*int32)(unsafe.Add(pCheck, 64)) == SQLITE_OK {
		pCount = _rtreeCheckPrepare(tls, pCheck, __ccgo_ts+29776, libc.VaList(bp+8, *(*uintptr)(unsafe.Add(pCheck, 8)), *(*uintptr)(unsafe.Add(pCheck, 16)), zTbl))
		if pCount != 0 {
			if Xsqlite3_step(tls, pCount) == 100 {
				nActual = Xsqlite3_column_int64(tls, pCount, 0)
				if nActual != nExpect {
					_rtreeCheckAppendMsg(tls, pCheck, __ccgo_ts+29807, libc.VaList(bp+8, zTbl, nExpect, nActual))
				}
			}
			*(*int32)(unsafe.Add(pCheck, 64)) = Xsqlite3_finalize(tls, pCount)
		}
	}
}

func _rtreeCheckGetNode(tls *libc.TLS, pCheck unsafe.Pointer, iNode Ti64, pnNode unsafe.Pointer) (r uintptr) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var nNode int32
	var pNode, pRet uintptr
	pRet = uintptr(0)
	if *(*int32)(unsafe.Add(pCheck, 64)) == SQLITE_OK && *(*uintptr)(unsafe.Add(pCheck, 32)) == 0 {
		*(*uintptr)(unsafe.Add(pCheck, 32)) = _rtreeCheckPrepare(tls, pCheck, __ccgo_ts+29243, libc.VaList(bp+8, *(*uintptr)(unsafe.Add(pCheck, 8)), *(*uintptr)(unsafe.Add(pCheck, 16))))
	}
	if *(*int32)(unsafe.Add(pCheck, 64)) == SQLITE_OK {
		Xsqlite3_bind_int64(tls, *(*uintptr)(unsafe.Add(pCheck, 32)), int32(1), iNode)
		if Xsqlite3_step(tls, *(*uintptr)(unsafe.Add(pCheck, 32))) == 100 {
			nNode = Xsqlite3_column_bytes(tls, *(*uintptr)(unsafe.Add(pCheck, 32)), 0)
			pNode = Xsqlite3_column_blob(tls, *(*uintptr)(unsafe.Add(pCheck, 32)), 0)
			pRet = Xsqlite3_malloc64(tls, uint64(nNode))
			if pRet == 0 {
				*(*int32)(unsafe.Add(pCheck, 64)) = int32(SQLITE_NOMEM)
			} else {
				libc.Xmemcpy(tls, pRet, pNode, uint64(nNode))
				*(*int32)(pnNode) = nNode
			}
		}
		_rtreeCheckReset(tls, pCheck, *(*uintptr)(unsafe.Add(pCheck, 32)))
		if *(*int32)(unsafe.Add(pCheck, 64)) == SQLITE_OK && pRet == 0 {
			_rtreeCheckAppendMsg(tls, pCheck, __ccgo_ts+29288, libc.VaList(bp+8, iNode))
		}
	}
	return pRet
}

func _rtreeCheckMapping(tls *libc.TLS, pCheck unsafe.Pointer, bLeaf int32, iKey Ti64, iVal Ti64) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var azSql [2]uintptr
	var ii Ti64
	var pStmt, v1 uintptr
	var rc int32
	azSql = [2]uintptr{0: __ccgo_ts + 29320, 1: __ccgo_ts + 29374}
	if *(*uintptr)(unsafe.Add(unsafe.Add(pCheck, 40), uintptr(bLeaf)*8)) == 0 {
		*(*uintptr)(unsafe.Add(unsafe.Add(pCheck, 40), uintptr(bLeaf)*8)) = _rtreeCheckPrepare(tls, pCheck, azSql[bLeaf], libc.VaList(bp+8, *(*uintptr)(unsafe.Add(pCheck, 8)), *(*uintptr)(unsafe.Add(pCheck, 16))))
	}
	if *(*int32)(unsafe.Add(pCheck, 64)) != SQLITE_OK {
		return
	}
	pStmt = *(*uintptr)(unsafe.Add(unsafe.Add(pCheck, 40), uintptr(bLeaf)*8))
	Xsqlite3_bind_int64(tls, pStmt, int32(1), iKey)
	rc = Xsqlite3_step(tls, pStmt)
	if rc == 101 {
		if bLeaf != 0 {
			v1 = __ccgo_ts + 29422
		} else {
			v1 = __ccgo_ts + 29430
		}
		_rtreeCheckAppendMsg(tls, pCheck, __ccgo_ts+29439, libc.VaList(bp+8, iKey, iVal, v1))
	} else {
		if rc == 100 {
			ii = Xsqlite3_column_int64(tls, pStmt, 0)
			if ii != iVal {
				if bLeaf != 0 {
					v1 = __ccgo_ts + 29422
				} else {
					v1 = __ccgo_ts + 29430
				}
				_rtreeCheckAppendMsg(tls, pCheck, __ccgo_ts+29484, libc.VaList(bp+8, iKey, ii, v1, iKey, iVal))
			}
		}
	}
	_rtreeCheckReset(tls, pCheck, pStmt)
}

func _rtreeCheckTable(tls *libc.TLS, db uintptr, zDb uintptr, zTab uintptr, pzReport unsafe.Pointer) (r int32) {
	bp := tls.Alloc(112)
	defer tls.Free(112)
	var nAux, rc int32
	var pStmt uintptr
	var _ TRtreeCheck
	pStmt = uintptr(0)
	nAux = 0
	*(*[88]byte)(unsafe.Pointer(bp)) = [88]byte{}
	(*(*TRtreeCheck)(unsafe.Pointer(bp))).Fdb = db
	(*(*TRtreeCheck)(unsafe.Pointer(bp))).FzDb = zDb
	(*(*TRtreeCheck)(unsafe.Pointer(bp))).FzTab = zTab
	pStmt = _rtreeCheckPrepare(tls, unsafe.Pointer(bp), __ccgo_ts+29874, libc.VaList(bp+96, zDb, zTab))
	if pStmt != 0 {
		nAux = Xsqlite3_column_count(tls, pStmt) - 2
		Xsqlite3_finalize(tls, pStmt)
	} else {
		if (*(*TRtreeCheck)(unsafe.Pointer(bp))).Frc != 7 {
			(*(*TRtreeCheck)(unsafe.Pointer(bp))).Frc = SQLITE_OK
		}
	}
	pStmt = _rtreeCheckPrepare(tls, unsafe.Pointer(bp), __ccgo_ts+27690, libc.VaList(bp+96, zDb, zTab))
	if pStmt != 0 {
		(*(*TRtreeCheck)(unsafe.Pointer(bp))).FnDim = (Xsqlite3_column_count(tls, pStmt) - 1 - nAux) / 2
		if (*(*TRtreeCheck)(unsafe.Pointer(bp))).FnDim < 1 {
			_rtreeCheckAppendMsg(tls, unsafe.Pointer(bp), __ccgo_ts+29902, 0)
		} else {
			if int32(SQLITE_ROW) == Xsqlite3_step(tls, pStmt) {
				(*(*TRtreeCheck)(unsafe.Pointer(bp))).FbInt = libc.BoolInt32(Xsqlite3_column_type(tls, pStmt, int32(1)) == 1)
			}
		}
		rc = Xsqlite3_finalize(tls, pStmt)
		if rc != 11 {
			(*(*TRtreeCheck)(unsafe.Pointer(bp))).Frc = rc
		}
	}
	if (*(*TRtreeCheck)(unsafe.Pointer(bp))).FnDim >= 1 {
		if (*(*TRtreeCheck)(unsafe.Pointer(bp))).Frc == SQLITE_OK {
			_rtreeCheckNode(tls, unsafe.Pointer(bp), 0, uintptr(0), int64(1))
		}
		_rtreeCheckCount(tls, unsafe.Pointer(bp), __ccgo_ts+29933, int64((*(*TRtreeCheck)(unsafe.Pointer(bp))).FnLeaf))
		_rtreeCheckCount(tls, unsafe.Pointer(bp), __ccgo_ts+29940, int64((*(*TRtreeCheck)(unsafe.Pointer(bp))).FnNonLeaf))
	}
	Xsqlite3_finalize(tls, (*(*TRtreeCheck)(unsafe.Pointer(bp))).FpGetNode)
	Xsqlite3_finalize(tls, *(*uintptr)(unsafe.Pointer(bp + 40)))
	Xsqlite3_finalize(tls, *(*uintptr)(unsafe.Pointer(bp + 40 + 1*8)))
	*(*uintptr)(pzReport) = (*(*TRtreeCheck)(unsafe.Pointer(bp))).FzReport
	return (*(*TRtreeCheck)(unsafe.Pointer(bp))).Frc
}

func _rtreecheck(tls *libc.TLS, ctx uintptr, nArg int32, apArg uintptr) {
	var rc int32
	var zDb, zReport, zTab, v1 uintptr
	if nArg != 1 && nArg != 2 {
		Xsqlite3_result_error(tls, ctx, __ccgo_ts+29967, -int32(1))
	} else {
		zReport = uintptr(0)
		zDb = Xsqlite3_value_text(tls, *(*uintptr)(unsafe.Pointer(apArg)))
		if nArg == 1 {
			zTab = zDb
			zDb = __ccgo_ts + 6890
		} else {
			zTab = Xsqlite3_value_text(tls, *(*uintptr)(unsafe.Pointer(apArg + 1*8)))
		}
		rc = _rtreeCheckTable(tls, Xsqlite3_context_db_handle(tls, ctx), zDb, zTab, unsafe.Pointer(&zReport))
		if rc == SQLITE_OK {
			if zReport != 0 {
				v1 = zReport
			} else {
				v1 = __ccgo_ts + 19902
			}
			Xsqlite3_result_text(tls, ctx, v1, -int32(1), uintptr(18446744073709551615))
		} else {
			Xsqlite3_result_error_code(tls, ctx, rc)
		}
		Xsqlite3_free(tls, zReport)
	}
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
	}{0: {FzFunc: __ccgo_ts + 37659, FxFunc: __ccgo_fp(_fts5SnippetFunction)}, 1: {FzFunc: __ccgo_ts + 37667, FxFunc: __ccgo_fp(_fts5HighlightFunction)}, 2: {FzFunc: __ccgo_ts + 37677, FxFunc: __ccgo_fp(_fts5Bm25Function)}, 3: {FzFunc: __ccgo_ts + 37682, FxFunc: __ccgo_fp(_fts5GetLocaleFunction)}}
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
		_sqlite3Fts5ConfigErrmsg(tls, pConfig, __ccgo_ts+40734, libc.VaList(bp+8, *(*uintptr)(unsafe.Pointer(azArg))))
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
				_sqlite3Fts5ConfigErrmsg(tls, pConfig, __ccgo_ts+40756, 0)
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
	}{0: {FzName: __ccgo_ts + 42185, Fx: Tfts5_tokenizer{FxCreate: __ccgo_fp(_fts5UnicodeCreate), FxDelete: __ccgo_fp(_fts5UnicodeDelete), FxTokenize: __ccgo_fp(_fts5UnicodeTokenize)}}, 1: {FzName: __ccgo_ts + 42504, Fx: Tfts5_tokenizer{FxCreate: __ccgo_fp(_fts5AsciiCreate), FxDelete: __ccgo_fp(_fts5AsciiDelete), FxTokenize: __ccgo_fp(_fts5AsciiTokenize)}}, 2: {FzName: __ccgo_ts + 42496, Fx: Tfts5_tokenizer{FxCreate: __ccgo_fp(_fts5TriCreate), FxDelete: __ccgo_fp(_fts5TriDelete), FxTokenize: __ccgo_fp(_fts5TriTokenize)}}}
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
		rc = (*(*func(*libc.TLS, uintptr, uintptr, uintptr, uintptr, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tfts5_api)(unsafe.Pointer(pApi)).FxCreateTokenizer_v2})))(tls, pApi, __ccgo_ts+42195, pApi, bp+96, uintptr(0))
	}
	return rc
}

func _sqlite3VdbeMemSetPointer(tls *libc.TLS, pMem uintptr, pPtr uintptr, zPType uintptr, __ccgo_fp_xDestructor uintptr) {
	var v1 uintptr
	_vdbeMemClear(tls, pMem)
	if zPType != 0 {
		v1 = zPType
	} else {
		v1 = __ccgo_ts + 1732
	}
	*(*uintptr)(unsafe.Pointer(pMem)) = v1
	(*TMem)(unsafe.Pointer(pMem)).Fz = pPtr
	(*TMem)(unsafe.Pointer(pMem)).Fflags = uint16(6657)
	(*TMem)(unsafe.Pointer(pMem)).FeSubtype = uint8('p')
	if __ccgo_fp_xDestructor != 0 {
		v1 = __ccgo_fp_xDestructor
	} else {
		v1 = __ccgo_fp(_sqlite3NoopDestructor)
	}
	(*TMem)(unsafe.Pointer(pMem)).FxDel = v1
}

func _sqlite3_geopoly_init(tls *libc.TLS, db uintptr) (r int32) {
	var enc, rc int32
	var i uint32
	rc = SQLITE_OK
	i = uint32(0)
	for {
		if !(uint64(i) < uint64(288)/uint64(24) && rc == SQLITE_OK) {
			break
		}
		if _aFunc[i].FbPure != 0 {
			enc = int32(2099201)
		} else {
			enc = int32(524289)
		}
		rc = Xsqlite3_create_function(tls, db, _aFunc[i].FzName, int32(_aFunc[i].FnArg), enc, uintptr(0), _aFunc[i].FxFunc, uintptr(0), uintptr(0))
		goto _1
	_1:
		;
		i = i + 1
	}
	i = uint32(0)
	for {
		if !(uint64(i) < uint64(24)/uint64(24) && rc == SQLITE_OK) {
			break
		}
		rc = Xsqlite3_create_function(tls, db, _aAgg[i].FzName, int32(1), int32(2099201), uintptr(0), uintptr(0), _aAgg[i].FxStep, _aAgg[i].FxFinal)
		goto _2
	_2:
		;
		i = i + 1
	}
	if rc == SQLITE_OK {
		rc = Xsqlite3_create_module_v2(tls, db, __ccgo_ts+30402, uintptr(unsafe.Pointer(&_geopolyModule)), uintptr(0), uintptr(0))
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
	zCopy = Xsqlite3_mprintf(tls, __ccgo_ts+3982, libc.VaList(bp+8, zName))
	if zCopy == 0 {
		return int32(SQLITE_NOMEM)
	}
	return Xsqlite3_create_function_v2(tls, db, zName, nArg, int32(SQLITE_UTF8), zCopy, __ccgo_fp(_sqlite3InvalidFunction), uintptr(0), uintptr(0), __ccgo_fp(callbackXsqlite3_free()))
}

func _fts5Fts5Func(tls *libc.TLS, pCtx uintptr, nArg int32, apArg uintptr) {
	var pGlobal, ppApi uintptr
	pGlobal = Xsqlite3_user_data(tls, pCtx)
	_ = nArg
	ppApi = Xsqlite3_value_pointer(tls, *(*uintptr)(unsafe.Pointer(apArg)), __ccgo_ts+40787)
	if ppApi != 0 {
		*(*uintptr)(unsafe.Pointer(ppApi)) = pGlobal
	}
}

func _fts5SourceIdFunc(tls *libc.TLS, pCtx uintptr, nArg int32, apUnused uintptr) {
	_ = nArg
	_ = apUnused
	Xsqlite3_result_text(tls, pCtx, __ccgo_ts+40800, -int32(1), uintptr(18446744073709551615))
}

func _fts5ValueToText(tls *libc.TLS, pVal uintptr) (r uintptr) {
	var zRet, v1 uintptr
	zRet = Xsqlite3_value_text(tls, pVal)
	if zRet != 0 {
		v1 = zRet
	} else {
		v1 = __ccgo_ts + 1732
	}
	return v1
}

func _fts5VocabIsBinary(tls *libc.TLS, pInfo uintptr, iCons int32) (r int32) {
	return libc.BoolInt32(0 == Xsqlite3_stricmp(tls, __ccgo_ts+42712, Xsqlite3_vtab_collation(tls, pInfo, iCons)))
}

func _rtreeConstraintError(tls *libc.TLS, pRtree uintptr, iCol int32) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var pStmt, zCol, zCol1, zCol2, zSql uintptr
	var rc, v1 int32
	pStmt = uintptr(0)
	zSql = Xsqlite3_mprintf(tls, __ccgo_ts+27690, libc.VaList(bp+8, (*TRtree)(unsafe.Pointer(pRtree)).FzDb, (*TRtree)(unsafe.Pointer(pRtree)).FzName))
	if zSql != 0 {
		rc = _sqlite3_prepare_v2__ccgo_gp(tls, (*TRtree)(unsafe.Pointer(pRtree)).Fdb, zSql, -int32(1), unsafe.Pointer(&pStmt), nil)
	} else {
		rc = int32(SQLITE_NOMEM)
	}
	Xsqlite3_free(tls, zSql)
	if rc == SQLITE_OK {
		if iCol == 0 {
			zCol = Xsqlite3_column_name(tls, pStmt, 0)
			(*TRtree)(unsafe.Pointer(pRtree)).Fbase.FzErrMsg = Xsqlite3_mprintf(tls, __ccgo_ts+27710, libc.VaList(bp+8, (*TRtree)(unsafe.Pointer(pRtree)).FzName, zCol))
		} else {
			zCol1 = Xsqlite3_column_name(tls, pStmt, iCol)
			zCol2 = Xsqlite3_column_name(tls, pStmt, iCol+1)
			(*TRtree)(unsafe.Pointer(pRtree)).Fbase.FzErrMsg = Xsqlite3_mprintf(tls, __ccgo_ts+27742, libc.VaList(bp+8, (*TRtree)(unsafe.Pointer(pRtree)).FzName, zCol1, zCol2))
		}
	}
	Xsqlite3_finalize(tls, pStmt)
	if rc == SQLITE_OK {
		v1 = int32(SQLITE_CONSTRAINT)
	} else {
		v1 = rc
	}
	return v1
}

func _rtreeIntegrity(tls *libc.TLS, pVtab uintptr, zSchema uintptr, zName uintptr, isQuick int32, pzErr uintptr) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var pRtree uintptr
	var rc int32
	pRtree = pVtab
	_ = zSchema
	_ = zName
	_ = isQuick
	rc = _rtreeCheckTable(tls, (*TRtree)(unsafe.Pointer(pRtree)).Fdb, (*TRtree)(unsafe.Pointer(pRtree)).FzDb, (*TRtree)(unsafe.Pointer(pRtree)).FzName, unsafe.Pointer(pzErr))
	if rc == SQLITE_OK && *(*uintptr)(unsafe.Pointer(pzErr)) != 0 {
		*(*uintptr)(unsafe.Pointer(pzErr)) = Xsqlite3_mprintf(tls, __ccgo_ts+29948, libc.VaList(bp+8, (*TRtree)(unsafe.Pointer(pRtree)).FzDb, (*TRtree)(unsafe.Pointer(pRtree)).FzName, *(*uintptr)(unsafe.Pointer(pzErr))))
		if *(*uintptr)(unsafe.Pointer(pzErr)) == 0 {
			rc = int32(SQLITE_NOMEM)
		}
	}
	return rc
}

func _rtreeRename(tls *libc.TLS, pVtab uintptr, zNewName uintptr) (r int32) {
	bp := tls.Alloc(80)
	defer tls.Free(80)
	var pRtree, zSql uintptr
	var rc int32
	pRtree = pVtab
	rc = int32(SQLITE_NOMEM)
	zSql = Xsqlite3_mprintf(tls, __ccgo_ts+27779, libc.VaList(bp+8, (*TRtree)(unsafe.Pointer(pRtree)).FzDb, (*TRtree)(unsafe.Pointer(pRtree)).FzName, zNewName, (*TRtree)(unsafe.Pointer(pRtree)).FzDb, (*TRtree)(unsafe.Pointer(pRtree)).FzName, zNewName, (*TRtree)(unsafe.Pointer(pRtree)).FzDb, (*TRtree)(unsafe.Pointer(pRtree)).FzName, zNewName))
	if zSql != 0 {
		_nodeBlobReset(tls, pRtree)
		rc = _sqlite3_exec__ccgo_gp(tls, (*TRtree)(unsafe.Pointer(pRtree)).Fdb, zSql, uintptr(0), uintptr(0), nil)
		Xsqlite3_free(tls, zSql)
	}
	return rc
}

func _rtreedepth(tls *libc.TLS, ctx uintptr, nArg int32, apArg uintptr) {
	var zBlob uintptr
	_ = nArg
	if Xsqlite3_value_type(tls, *(*uintptr)(unsafe.Pointer(apArg))) != 4 || Xsqlite3_value_bytes(tls, *(*uintptr)(unsafe.Pointer(apArg))) < 2 {
		Xsqlite3_result_error(tls, ctx, __ccgo_ts+29203, -int32(1))
	} else {
		zBlob = Xsqlite3_value_blob(tls, *(*uintptr)(unsafe.Pointer(apArg)))
		if zBlob != 0 {
			Xsqlite3_result_int(tls, ctx, _readInt16(tls, zBlob))
		} else {
			Xsqlite3_result_error_nomem(tls, ctx)
		}
	}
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
		_sqlite3ErrorWithMsg(tls, db, int32(SQLITE_BUSY), __ccgo_ts+25457, 0)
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
	return _sqlite3ReportError(tls, int32(SQLITE_CORRUPT), lineno, __ccgo_ts+26462)
}

func _sqlite3Fts5ParserFallback(tls *libc.TLS, iToken int32) (r int32) {
	_ = iToken
	return 0
}

func _sqlite3Fts5TokenizerPreload(tls *libc.TLS, p uintptr) (r int32) {
	return libc.BoolInt32((*TFts5TokenizerConfig)(unsafe.Pointer(p)).FnArg >= 1 && 0 == Xsqlite3_stricmp(tls, *(*uintptr)(unsafe.Pointer((*TFts5TokenizerConfig)(unsafe.Pointer(p)).FazArg)), __ccgo_ts+42496))
}

func _sqlite3Fts5VocabInit(tls *libc.TLS, pGlobal uintptr, db uintptr) (r int32) {
	var p uintptr
	p = pGlobal
	return Xsqlite3_create_module_v2(tls, db, __ccgo_ts+42827, uintptr(unsafe.Pointer(&_fts5Vocab)), p, uintptr(0))
}

func _sqlite3InvalidFunction(tls *libc.TLS, context uintptr, NotUsed int32, NotUsed2 uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var zErr, zName uintptr
	zName = Xsqlite3_user_data(tls, context)
	_ = NotUsed
	_ = NotUsed2
	zErr = Xsqlite3_mprintf(tls, __ccgo_ts+26144, libc.VaList(bp+8, zName))
	Xsqlite3_result_error(tls, context, zErr, -int32(1))
	Xsqlite3_free(tls, zErr)
}

func _sqlite3MisuseError(tls *libc.TLS, lineno int32) (r int32) {
	return _sqlite3ReportError(tls, int32(SQLITE_MISUSE), lineno, __ccgo_ts+26482)
}

func _sqlite3RtreeInit(tls *libc.TLS, db uintptr) (r int32) {
	var c, c1 uintptr
	var rc, utf8 int32
	utf8 = int32(SQLITE_UTF8)
	rc = Xsqlite3_create_function(tls, db, __ccgo_ts+30410, int32(2), utf8, uintptr(0), __ccgo_fp(_rtreenode), uintptr(0), uintptr(0))
	if rc == SQLITE_OK {
		rc = Xsqlite3_create_function(tls, db, __ccgo_ts+30420, int32(1), utf8, uintptr(0), __ccgo_fp(_rtreedepth), uintptr(0), uintptr(0))
	}
	if rc == SQLITE_OK {
		rc = Xsqlite3_create_function(tls, db, __ccgo_ts+30431, -int32(1), utf8, uintptr(0), __ccgo_fp(_rtreecheck), uintptr(0), uintptr(0))
	}
	if rc == SQLITE_OK {
		c = uintptr(0)
		rc = Xsqlite3_create_module_v2(tls, db, __ccgo_ts+30154, uintptr(unsafe.Pointer(&_rtreeModule)), c, uintptr(0))
	}
	if rc == SQLITE_OK {
		c1 = uintptr(1)
		rc = Xsqlite3_create_module_v2(tls, db, __ccgo_ts+30442, uintptr(unsafe.Pointer(&_rtreeModule)), c1, uintptr(0))
	}
	if rc == SQLITE_OK {
		rc = _sqlite3_geopoly_init(tls, db)
	}
	return rc
}

type TColumn = struct {
	FzCnName  uintptr
	F__ccgo8  uint8
	Faffinity uint8
	FszEst    Tu8
	FhName    Tu8
	FiDflt    Tu16
	FcolFlags Tu16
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

type Tsqlite3rbu = struct {
	FeStage         int32
	FdbMain         uintptr
	FdbRbu          uintptr
	FzTarget        uintptr
	FzRbu           uintptr
	FzState         uintptr
	FzStateDb       [5]uint8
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

func _comparisonAffinity(tls *libc.TLS, pExpr unsafe.Pointer) (r uint8) {
	var aff uint8
	aff = _sqlite3ExprAffinity(tls, *(*uintptr)(unsafe.Add(pExpr, 16)))
	if *(*uintptr)(unsafe.Add(pExpr, 24)) != 0 {
		aff = _sqlite3CompareAffinity(tls, *(*uintptr)(unsafe.Add(pExpr, 24)), aff)
	} else {
		if *(*Tu32)(unsafe.Add(pExpr, 4))&4096 != 0 {
			aff = _sqlite3CompareAffinity(tls, (*(*TExprList_item)(unsafe.Pointer((*TSelect)(unsafe.Pointer(*(*uintptr)(unsafe.Add(pExpr, 32)))).FpEList + 8))).FpExpr, aff)
		} else {
			if int32(aff) == 0 {
				aff = uint8(SQLITE_AFF_BLOB)
			}
		}
	}
	return aff
}

func _constInsert(tls *libc.TLS, pConst unsafe.Pointer, pColumn uintptr, pValue uintptr, pExpr uintptr) {
	var i int32
	var pE2 uintptr
	if (*TExpr)(unsafe.Pointer(pColumn)).Fflags&uint32(32) != 0 {
		return
	}
	if int32(_sqlite3ExprAffinity(tls, pValue)) != 0 {
		return
	}
	if !(_sqlite3IsBinary(tls, _sqlite3ExprCompareCollSeq(tls, *(*uintptr)(pConst), unsafe.Pointer(pExpr))) != 0) {
		return
	}
	if _sqlite3ExprCanReturnSubtype(tls, *(*uintptr)(pConst), pValue) != 0 {
		return
	}
	i = 0
	for {
		if !(i < *(*int32)(unsafe.Add(pConst, 16))) {
			break
		}
		pE2 = *(*uintptr)(unsafe.Pointer(*(*uintptr)(unsafe.Add(pConst, 32)) + uintptr(i*2)*8))
		if (*TExpr)(unsafe.Pointer(pE2)).FiTable == (*TExpr)(unsafe.Pointer(pColumn)).FiTable && int32((*TExpr)(unsafe.Pointer(pE2)).FiColumn) == int32((*TExpr)(unsafe.Pointer(pColumn)).FiColumn) {
			return
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	if int32(_sqlite3ExprAffinity(tls, pColumn)) <= 65 {
		*(*int32)(unsafe.Add(pConst, 24)) = int32(1)
	}
	*(*int32)(unsafe.Add(pConst, 16)) = *(*int32)(unsafe.Add(pConst, 16)) + 1
	*(*uintptr)(unsafe.Add(pConst, 32)) = _sqlite3DbReallocOrFree(tls, (*TParse)(unsafe.Pointer(*(*uintptr)(pConst))).Fdb, *(*uintptr)(unsafe.Add(pConst, 32)), uint64(uint64(*(*int32)(unsafe.Add(pConst, 16))*2)*8))
	if *(*uintptr)(unsafe.Add(pConst, 32)) == 0 {
		*(*int32)(unsafe.Add(pConst, 16)) = 0
	} else {
		*(*uintptr)(unsafe.Pointer(*(*uintptr)(unsafe.Add(pConst, 32)) + uintptr(*(*int32)(unsafe.Add(pConst, 16))*2-2)*8)) = pColumn
		*(*uintptr)(unsafe.Pointer(*(*uintptr)(unsafe.Add(pConst, 32)) + uintptr(*(*int32)(unsafe.Add(pConst, 16))*2-1)*8)) = pValue
	}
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
	if zLocale == 0 || int32(*(*uint8)(unsafe.Pointer(zLocale))) == 0 {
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

func _fts5PorterCb(tls *libc.TLS, pCtx uintptr, tflags int32, pToken uintptr, nToken int32, iStart int32, iEnd int32) (r int32) {
	var aBuf, p uintptr
	var c uint8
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
			c = *(*uint8)(unsafe.Pointer(aBuf + uintptr(nBuf-1)))
			if _fts5PorterIsVowel(tls, c, 0) == 0 && int32(c) != 108 && int32(c) != 115 && int32(c) != 122 && int32(c) == int32(*(*uint8)(unsafe.Pointer(aBuf + uintptr(nBuf-2)))) {
				nBuf = nBuf - 1
			} else {
				if _fts5Porter_MEq1(tls, aBuf, nBuf) != 0 && _fts5Porter_Ostar(tls, aBuf, nBuf) != 0 {
					v1 = nBuf
					nBuf = nBuf + 1
					*(*uint8)(unsafe.Pointer(aBuf + uintptr(v1))) = uint8('e')
				}
			}
		}
	}
	if int32(*(*uint8)(unsafe.Pointer(aBuf + uintptr(nBuf-1)))) == 121 && _fts5Porter_Vowel(tls, aBuf, nBuf-1) != 0 {
		*(*uint8)(unsafe.Pointer(aBuf + uintptr(nBuf-1))) = uint8('i')
	}
	_fts5PorterStep2(tls, aBuf, unsafe.Pointer(&nBuf))
	_fts5PorterStep3(tls, aBuf, unsafe.Pointer(&nBuf))
	_fts5PorterStep4(tls, aBuf, unsafe.Pointer(&nBuf))
	if int32(*(*uint8)(unsafe.Pointer(aBuf + uintptr(nBuf-1)))) == 101 {
		if _fts5Porter_MGt1(tls, aBuf, nBuf-1) != 0 || _fts5Porter_MEq1(tls, aBuf, nBuf-1) != 0 && !(_fts5Porter_Ostar(tls, aBuf, nBuf-1) != 0) {
			nBuf = nBuf - 1
		}
	}
	if nBuf > 1 && int32(*(*uint8)(unsafe.Pointer(aBuf + uintptr(nBuf-1)))) == 108 && int32(*(*uint8)(unsafe.Pointer(aBuf + uintptr(nBuf-2)))) == 108 && _fts5Porter_MGt1(tls, aBuf, nBuf-1) != 0 {
		nBuf = nBuf - 1
	}
	return (*(*func(*libc.TLS, uintptr, int32, uintptr, int32, int32, int32) int32)(unsafe.Pointer(&struct{ uintptr }{(*TPorterContext)(unsafe.Pointer(p)).FxToken})))(tls, (*TPorterContext)(unsafe.Pointer(p)).FpCtx, tflags, aBuf, nBuf, iStart, iEnd)
	goto pass_through
pass_through:
	;
	return (*(*func(*libc.TLS, uintptr, int32, uintptr, int32, int32, int32) int32)(unsafe.Pointer(&struct{ uintptr }{(*TPorterContext)(unsafe.Pointer(p)).FxToken})))(tls, (*TPorterContext)(unsafe.Pointer(p)).FpCtx, tflags, pToken, nToken, iStart, iEnd)
	return r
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
			*(*uint8)(unsafe.Pointer(v3)) = uint8(iCode & uint32(255))
		} else {
			if iCode < 2048 {
				v3 = zOut
				zOut = zOut + 1
				*(*uint8)(unsafe.Pointer(v3)) = uint8(int32(0xC0) + int32(uint8(iCode>>int32(6)&uint32(31))))
				v3 = zOut
				zOut = zOut + 1
				*(*uint8)(unsafe.Pointer(v3)) = uint8(int32(0x80) + int32(uint8(iCode&uint32(63))))
			} else {
				if iCode < 65536 {
					v3 = zOut
					zOut = zOut + 1
					*(*uint8)(unsafe.Pointer(v3)) = uint8(int32(0xE0) + int32(uint8(iCode>>int32(12)&uint32(15))))
					v3 = zOut
					zOut = zOut + 1
					*(*uint8)(unsafe.Pointer(v3)) = uint8(int32(0x80) + int32(uint8(iCode>>int32(6)&uint32(63))))
					v3 = zOut
					zOut = zOut + 1
					*(*uint8)(unsafe.Pointer(v3)) = uint8(int32(0x80) + int32(uint8(iCode&uint32(63))))
				} else {
					v3 = zOut
					zOut = zOut + 1
					*(*uint8)(unsafe.Pointer(v3)) = uint8(int32(0xF0) + int32(uint8(iCode>>int32(18)&uint32(7))))
					v3 = zOut
					zOut = zOut + 1
					*(*uint8)(unsafe.Pointer(v3)) = uint8(int32(0x80) + int32(uint8(iCode>>int32(12)&uint32(63))))
					v3 = zOut
					zOut = zOut + 1
					*(*uint8)(unsafe.Pointer(v3)) = uint8(int32(0x80) + int32(uint8(iCode>>int32(6)&uint32(63))))
					v3 = zOut
					zOut = zOut + 1
					*(*uint8)(unsafe.Pointer(v3)) = uint8(int32(0x80) + int32(uint8(iCode&uint32(63))))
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
		*(*uint8)(unsafe.Pointer(v3)) = uint8(int32(*(*uint8)(unsafe.Pointer(zCsr))) + 32)
	} else {
		v3 = zOut
		zOut = zOut + 1
		*(*uint8)(unsafe.Pointer(v3)) = *(*uint8)(unsafe.Pointer(zCsr))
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

func _geopolyParseJson(tls *libc.TLS, z uintptr, pRc unsafe.Pointer) (r uintptr) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var aNew, pOut, v1 uintptr
	var c uint8
	var ii, rc int32
	var v2 bool
	var _ TGeoParse
	var _ int32
	rc = SQLITE_OK
	*(*[32]byte)(unsafe.Pointer(bp)) = [32]byte{}
	(*(*TGeoParse)(unsafe.Pointer(bp))).Fz = z
	if int32(_geopolySkipSpace(tls, unsafe.Pointer(bp))) == 91 {
		(*(*TGeoParse)(unsafe.Pointer(bp))).Fz = (*(*TGeoParse)(unsafe.Pointer(bp))).Fz + 1
		for int32(_geopolySkipSpace(tls, unsafe.Pointer(bp))) == 91 {
			ii = 0
			(*(*TGeoParse)(unsafe.Pointer(bp))).Fz = (*(*TGeoParse)(unsafe.Pointer(bp))).Fz + 1
			if (*(*TGeoParse)(unsafe.Pointer(bp))).FnVertex >= (*(*TGeoParse)(unsafe.Pointer(bp))).FnAlloc {
				(*(*TGeoParse)(unsafe.Pointer(bp))).FnAlloc = (*(*TGeoParse)(unsafe.Pointer(bp))).FnAlloc*2 + 16
				aNew = Xsqlite3_realloc64(tls, (*(*TGeoParse)(unsafe.Pointer(bp))).Fa, uint64(uint64((*(*TGeoParse)(unsafe.Pointer(bp))).FnAlloc)*4*2))
				if aNew == 0 {
					rc = int32(SQLITE_NOMEM)
					(*(*TGeoParse)(unsafe.Pointer(bp))).FnErr = (*(*TGeoParse)(unsafe.Pointer(bp))).FnErr + 1
					break
				}
				(*(*TGeoParse)(unsafe.Pointer(bp))).Fa = aNew
			}
			for {
				if ii <= 1 {
					v1 = (*(*TGeoParse)(unsafe.Pointer(bp))).Fa + uintptr((*(*TGeoParse)(unsafe.Pointer(bp))).FnVertex*2+ii)*4
				} else {
					v1 = uintptr(0)
				}
				if !(_geopolyParseNumber(tls, unsafe.Pointer(bp), v1) != 0) {
					break
				}
				ii = ii + 1
				if ii == 2 {
					(*(*TGeoParse)(unsafe.Pointer(bp))).FnVertex = (*(*TGeoParse)(unsafe.Pointer(bp))).FnVertex + 1
				}
				c = _geopolySkipSpace(tls, unsafe.Pointer(bp))
				(*(*TGeoParse)(unsafe.Pointer(bp))).Fz = (*(*TGeoParse)(unsafe.Pointer(bp))).Fz + 1
				if int32(c) == 44 {
					continue
				}
				if int32(c) == 93 && ii >= 2 {
					break
				}
				(*(*TGeoParse)(unsafe.Pointer(bp))).FnErr = (*(*TGeoParse)(unsafe.Pointer(bp))).FnErr + 1
				rc = int32(SQLITE_ERROR)
				goto parse_json_err
			}
			if int32(_geopolySkipSpace(tls, unsafe.Pointer(bp))) == 44 {
				(*(*TGeoParse)(unsafe.Pointer(bp))).Fz = (*(*TGeoParse)(unsafe.Pointer(bp))).Fz + 1
				continue
			}
			break
		}
		if v2 = int32(_geopolySkipSpace(tls, unsafe.Pointer(bp))) == 93 && (*(*TGeoParse)(unsafe.Pointer(bp))).FnVertex >= 4 && (*(*TGeoParse)(unsafe.Pointer(bp))).FnVertex < 16777216 && *(*TGeoCoord)(unsafe.Pointer((*(*TGeoParse)(unsafe.Pointer(bp))).Fa)) == *(*TGeoCoord)(unsafe.Pointer((*(*TGeoParse)(unsafe.Pointer(bp))).Fa + uintptr((*(*TGeoParse)(unsafe.Pointer(bp))).FnVertex*2-2)*4)) && *(*TGeoCoord)(unsafe.Pointer((*(*TGeoParse)(unsafe.Pointer(bp))).Fa + 1*4)) == *(*TGeoCoord)(unsafe.Pointer((*(*TGeoParse)(unsafe.Pointer(bp))).Fa + uintptr((*(*TGeoParse)(unsafe.Pointer(bp))).FnVertex*2-1)*4)); v2 {
			(*(*TGeoParse)(unsafe.Pointer(bp))).Fz = (*(*TGeoParse)(unsafe.Pointer(bp))).Fz + 1
		}
		if v2 && int32(_geopolySkipSpace(tls, unsafe.Pointer(bp))) == int32(0) {
			*(*int32)(unsafe.Pointer(bp + 32)) = int32(1)
			(*(*TGeoParse)(unsafe.Pointer(bp))).FnVertex = (*(*TGeoParse)(unsafe.Pointer(bp))).FnVertex - 1
			pOut = Xsqlite3_malloc64(tls, uint64(40)+uint64(8)*uint64(int64((*(*TGeoParse)(unsafe.Pointer(bp))).FnVertex)-int64(4)))
			*(*int32)(unsafe.Pointer(bp + 32)) = int32(1)
			if pOut == 0 {
				goto parse_json_err
			}
			(*TGeoPoly)(unsafe.Pointer(pOut)).FnVertex = (*(*TGeoParse)(unsafe.Pointer(bp))).FnVertex
			libc.Xmemcpy(tls, pOut+8, (*(*TGeoParse)(unsafe.Pointer(bp))).Fa, uint64((*(*TGeoParse)(unsafe.Pointer(bp))).FnVertex*2)*4)
			*(*uint8)(unsafe.Pointer(pOut + 4)) = *(*uint8)(unsafe.Pointer(bp + 32))
			*(*uint8)(unsafe.Pointer(pOut + 4 + 1)) = uint8((*(*TGeoParse)(unsafe.Pointer(bp))).FnVertex >> 16 & 255)
			*(*uint8)(unsafe.Pointer(pOut + 4 + 2)) = uint8((*(*TGeoParse)(unsafe.Pointer(bp))).FnVertex >> 8 & 255)
			*(*uint8)(unsafe.Pointer(pOut + 4 + 3)) = uint8((*(*TGeoParse)(unsafe.Pointer(bp))).FnVertex & 255)
			Xsqlite3_free(tls, (*(*TGeoParse)(unsafe.Pointer(bp))).Fa)
			if pRc != nil {
				*(*int32)(pRc) = SQLITE_OK
			}
			return pOut
		} else {
			(*(*TGeoParse)(unsafe.Pointer(bp))).FnErr = (*(*TGeoParse)(unsafe.Pointer(bp))).FnErr + 1
			rc = int32(SQLITE_ERROR)
		}
	}
	goto parse_json_err
parse_json_err:
	;
	if pRc != nil {
		*(*int32)(pRc) = rc
	}
	Xsqlite3_free(tls, (*(*TGeoParse)(unsafe.Pointer(bp))).Fa)
	return uintptr(0)
}

func _indexInAffinityOk(tls *libc.TLS, pParse uintptr, pTerm uintptr, idxaff Tu8) (r uintptr) {
	var iField int32
	var inexpr TExpr
	var pRet, v1 uintptr
	var pX unsafe.Pointer
	pX = unsafe.Pointer((*TWhereTerm)(unsafe.Pointer(pTerm)).FpExpr)
	if _sqlite3ExprIsVector(tls, *(*uintptr)(unsafe.Add(pX, 16))) != 0 {
		iField = (*(*struct {
			FleftColumn int32
			FiField     int32
		})(unsafe.Pointer(pTerm + 32))).FiField - 1
		inexpr.Fflags = uint32(0)
		inexpr.Fop = uint8(TK_EQ)
		inexpr.FpLeft = (*(*TExprList_item)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(*(*uintptr)(unsafe.Add(pX, 16)) + 32)) + 8 + uintptr(iField)*32))).FpExpr
		inexpr.FpRight = (*(*TExprList_item)(unsafe.Pointer((*TSelect)(unsafe.Pointer(*(*uintptr)(unsafe.Add(pX, 32)))).FpEList + 8 + uintptr(iField)*32))).FpExpr
		pX = unsafe.Pointer(&inexpr)
	}
	if _sqlite3IndexAffinityOk(tls, pX, idxaff) != 0 {
		pRet = _sqlite3ExprCompareCollSeq(tls, pParse, pX)
		if pRet != 0 {
			v1 = (*TCollSeq)(unsafe.Pointer(pRet)).FzName
		} else {
			v1 = uintptr(unsafe.Pointer(&_sqlite3StrBINARY))
		}
		return v1
	}
	return uintptr(0)
}

func _propagateConstantExprRewrite(tls *libc.TLS, pWalker uintptr, pExpr uintptr) (r int32) {
	var pConst uintptr
	pConst = *(*uintptr)(unsafe.Pointer(pWalker + 40))
	if (*TWhereConst)(unsafe.Pointer(pConst)).FbHasAffBlob != 0 {
		if int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) >= 54 && int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) <= 58 || int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 45 {
			_propagateConstantExprRewriteOne(tls, pConst, (*TExpr)(unsafe.Pointer(pExpr)).FpLeft, 0)
			if *(*Tu8)(unsafe.Pointer((*TWhereConst)(unsafe.Pointer(pConst)).FpOomFault)) != 0 {
				return int32(WRC_Prune)
			}
			if int32(_sqlite3ExprAffinity(tls, (*TExpr)(unsafe.Pointer(pExpr)).FpLeft)) != 66 {
				_propagateConstantExprRewriteOne(tls, pConst, (*TExpr)(unsafe.Pointer(pExpr)).FpRight, 0)
			}
		}
	}
	return _propagateConstantExprRewriteOne(tls, pConst, pExpr, (*TWhereConst)(unsafe.Pointer(pConst)).FbHasAffBlob)
}

func _propagateConstantExprRewriteOne(tls *libc.TLS, pConst uintptr, pExpr uintptr, bIgnoreAffBlob int32) (r int32) {
	var i int32
	var pColumn uintptr
	if *(*Tu8)(unsafe.Pointer((*TWhereConst)(unsafe.Pointer(pConst)).FpOomFault)) != 0 {
		return int32(WRC_Prune)
	}
	if int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) != 168 {
		return WRC_Continue
	}
	if (*TExpr)(unsafe.Pointer(pExpr)).Fflags&(uint32(32)|(*TWhereConst)(unsafe.Pointer(pConst)).FmExcludeOn) != 0 {
		return WRC_Continue
	}
	i = 0
	for {
		if !(i < (*TWhereConst)(unsafe.Pointer(pConst)).FnConst) {
			break
		}
		pColumn = *(*uintptr)(unsafe.Pointer((*TWhereConst)(unsafe.Pointer(pConst)).FapExpr + uintptr(i*2)*8))
		if pColumn == pExpr {
			goto _1
		}
		if (*TExpr)(unsafe.Pointer(pColumn)).FiTable != (*TExpr)(unsafe.Pointer(pExpr)).FiTable {
			goto _1
		}
		if int32((*TExpr)(unsafe.Pointer(pColumn)).FiColumn) != int32((*TExpr)(unsafe.Pointer(pExpr)).FiColumn) {
			goto _1
		}
		if bIgnoreAffBlob != 0 && int32(_sqlite3ExprAffinity(tls, pColumn)) <= 65 {
			break
		}
		(*TWhereConst)(unsafe.Pointer(pConst)).FnChng = (*TWhereConst)(unsafe.Pointer(pConst)).FnChng + 1
		*(*Tu32)(unsafe.Pointer(pExpr + 4)) &= uint32(4286578687)
		*(*Tu32)(unsafe.Pointer(pExpr + 4)) |= uint32(32)
		(*TExpr)(unsafe.Pointer(pExpr)).FpLeft = _sqlite3ExprDup(tls, (*TParse)(unsafe.Pointer((*TWhereConst)(unsafe.Pointer(pConst)).FpParse)).Fdb, *(*uintptr)(unsafe.Pointer((*TWhereConst)(unsafe.Pointer(pConst)).FapExpr + uintptr(i*2+1)*8)), 0)
		if (*Tsqlite3)(unsafe.Pointer((*TParse)(unsafe.Pointer((*TWhereConst)(unsafe.Pointer(pConst)).FpParse)).Fdb)).FmallocFailed != 0 {
			return int32(WRC_Prune)
		}
		break
		goto _1
	_1:
		;
		i = i + 1
	}
	return int32(WRC_Prune)
}

func _rtreeFilter(tls *libc.TLS, pVtabCursor uintptr, idxNum int32, idxStr uintptr, argc int32, argv uintptr) (r int32) {
	var eType, eType1, iCell, ii, rc int32
	var iNode, iRowid Ti64
	var iVal Tsqlite3_int64
	var p, p1, pCsr, pLeaf, pNew, pRoot, pRtree uintptr
	pRtree = (*Tsqlite3_vtab_cursor)(unsafe.Pointer(pVtabCursor)).FpVtab
	pCsr = pVtabCursor
	pRoot = uintptr(0)
	rc = SQLITE_OK
	iCell = 0
	_rtreeReference(tls, pRtree)
	_resetCursor(tls, pCsr)
	(*TRtreeCursor)(unsafe.Pointer(pCsr)).FiStrategy = idxNum
	if idxNum == 1 {
		iRowid = Xsqlite3_value_int64(tls, *(*uintptr)(unsafe.Pointer(argv)))
		iNode = 0
		eType = Xsqlite3_value_numeric_type(tls, *(*uintptr)(unsafe.Pointer(argv)))
		if eType == 1 || eType == 2 && 0 == _sqlite3IntFloatCompare(tls, iRowid, Xsqlite3_value_double(tls, *(*uintptr)(unsafe.Pointer(argv)))) {
			rc = _findLeafNode(tls, pRtree, iRowid, unsafe.Pointer(&pLeaf), unsafe.Pointer(&iNode))
		} else {
			rc = SQLITE_OK
			pLeaf = uintptr(0)
		}
		if rc == SQLITE_OK && pLeaf != 0 {
			p = _rtreeSearchPointNew(tls, pCsr, float64(0), uint8(0))
			*(*uintptr)(unsafe.Pointer(pCsr + 88)) = pLeaf
			(*TRtreeSearchPoint)(unsafe.Pointer(p)).Fid = iNode
			(*TRtreeSearchPoint)(unsafe.Pointer(p)).FeWithin = uint8(PARTLY_WITHIN)
			rc = _nodeRowidIndex(tls, pRtree, pLeaf, iRowid, unsafe.Pointer(&iCell))
			(*TRtreeSearchPoint)(unsafe.Pointer(p)).FiCell = uint8(iCell)
		} else {
			(*TRtreeCursor)(unsafe.Pointer(pCsr)).FatEOF = uint8(1)
		}
	} else {
		rc = _nodeAcquire(tls, pRtree, int64(1), uintptr(0), unsafe.Pointer(&pRoot))
		if rc == SQLITE_OK && argc > 0 {
			(*TRtreeCursor)(unsafe.Pointer(pCsr)).FaConstraint = Xsqlite3_malloc64(tls, uint64(uint64(24)*uint64(argc)))
			(*TRtreeCursor)(unsafe.Pointer(pCsr)).FnConstraint = argc
			if !((*TRtreeCursor)(unsafe.Pointer(pCsr)).FaConstraint != 0) {
				rc = int32(SQLITE_NOMEM)
			} else {
				libc.Xmemset(tls, (*TRtreeCursor)(unsafe.Pointer(pCsr)).FaConstraint, 0, uint64(24)*uint64(argc))
				libc.Xmemset(tls, pCsr+128, 0, uint64(4)*uint64((*TRtree)(unsafe.Pointer(pRtree)).FiDepth+int32(1)))
				ii = 0
				for {
					if !(ii < argc) {
						break
					}
					p1 = (*TRtreeCursor)(unsafe.Pointer(pCsr)).FaConstraint + uintptr(ii)*24
					eType1 = Xsqlite3_value_numeric_type(tls, *(*uintptr)(unsafe.Pointer(argv + uintptr(ii)*8)))
					(*TRtreeConstraint)(unsafe.Pointer(p1)).Fop = int32(*(*uint8)(unsafe.Pointer(idxStr + uintptr(ii*2))))
					(*TRtreeConstraint)(unsafe.Pointer(p1)).FiCoord = int32(*(*uint8)(unsafe.Pointer(idxStr + uintptr(ii*2+1)))) - 48
					if (*TRtreeConstraint)(unsafe.Pointer(p1)).Fop >= 70 {
						rc = _deserializeGeometry(tls, *(*uintptr)(unsafe.Pointer(argv + uintptr(ii)*8)), p1)
						if rc != SQLITE_OK {
							break
						}
						(*Tsqlite3_rtree_query_info)(unsafe.Pointer((*TRtreeConstraint)(unsafe.Pointer(p1)).FpInfo)).FnCoord = int32((*TRtree)(unsafe.Pointer(pRtree)).FnDim2)
						(*Tsqlite3_rtree_query_info)(unsafe.Pointer((*TRtreeConstraint)(unsafe.Pointer(p1)).FpInfo)).FanQueue = pCsr + 128
						(*Tsqlite3_rtree_query_info)(unsafe.Pointer((*TRtreeConstraint)(unsafe.Pointer(p1)).FpInfo)).FmxLevel = (*TRtree)(unsafe.Pointer(pRtree)).FiDepth + 1
					} else {
						if eType1 == 1 {
							iVal = Xsqlite3_value_int64(tls, *(*uintptr)(unsafe.Pointer(argv + uintptr(ii)*8)))
							*(*TRtreeDValue)(unsafe.Pointer(p1 + 8)) = float64(iVal)
							if iVal >= int64(281474976710656) || iVal <= int64(-281474976710656) {
								if (*TRtreeConstraint)(unsafe.Pointer(p1)).Fop == 67 {
									(*TRtreeConstraint)(unsafe.Pointer(p1)).Fop = int32(RTREE_LE)
								}
								if (*TRtreeConstraint)(unsafe.Pointer(p1)).Fop == 69 {
									(*TRtreeConstraint)(unsafe.Pointer(p1)).Fop = int32(RTREE_GE)
								}
							}
						} else {
							if eType1 == 2 {
								*(*TRtreeDValue)(unsafe.Pointer(p1 + 8)) = Xsqlite3_value_double(tls, *(*uintptr)(unsafe.Pointer(argv + uintptr(ii)*8)))
							} else {
								*(*TRtreeDValue)(unsafe.Pointer(p1 + 8)) = float64(0)
								if eType1 == 5 {
									(*TRtreeConstraint)(unsafe.Pointer(p1)).Fop = int32(RTREE_FALSE)
								} else {
									if (*TRtreeConstraint)(unsafe.Pointer(p1)).Fop == 67 || (*TRtreeConstraint)(unsafe.Pointer(p1)).Fop == 66 {
										(*TRtreeConstraint)(unsafe.Pointer(p1)).Fop = int32(RTREE_TRUE)
									} else {
										(*TRtreeConstraint)(unsafe.Pointer(p1)).Fop = int32(RTREE_FALSE)
									}
								}
							}
						}
					}
					goto _1
				_1:
					;
					ii = ii + 1
				}
			}
		}
		if rc == SQLITE_OK {
			pNew = _rtreeSearchPointNew(tls, pCsr, float64(0), uint8((*TRtree)(unsafe.Pointer(pRtree)).FiDepth+int32(1)))
			if pNew == 0 {
				return int32(SQLITE_NOMEM)
			}
			(*TRtreeSearchPoint)(unsafe.Pointer(pNew)).Fid = int64(1)
			(*TRtreeSearchPoint)(unsafe.Pointer(pNew)).FiCell = uint8(0)
			(*TRtreeSearchPoint)(unsafe.Pointer(pNew)).FeWithin = uint8(PARTLY_WITHIN)
			*(*uintptr)(unsafe.Pointer(pCsr + 88)) = pRoot
			pRoot = uintptr(0)
			rc = _rtreeStepToLeaf(tls, pCsr)
		}
	}
	_nodeRelease(tls, pRtree, pRoot)
	_rtreeRelease(tls, pRtree)
	return rc
}

func _sqlite3FindFunction(tls *libc.TLS, db uintptr, zName uintptr, nArg int32, enc Tu8, createFlag Tu8) (r uintptr) {
	var bestScore, h, nName, score, score1 int32
	var p, pBest, pOther, z, v1 uintptr
	var v2 bool
	pBest = uintptr(0)
	bestScore = 0
	nName = _sqlite3Strlen30(tls, zName)
	p = _sqlite3HashFind(tls, unsafe.Pointer(db+632), zName)
	for p != 0 {
		score = _matchQuality(tls, p, nArg, enc)
		if score > bestScore {
			pBest = p
			bestScore = score
		}
		p = (*TFuncDef)(unsafe.Pointer(p)).FpNext
	}
	if !(createFlag != 0) && (pBest == 0 || (*Tsqlite3)(unsafe.Pointer(db)).FmDbFlags&2 != 0) {
		bestScore = 0
		h = (int32(_sqlite3UpperToLower[*(*uint8)(unsafe.Pointer(zName))]) + nName) % 23
		p = _sqlite3FunctionSearch(tls, h, zName)
		for p != 0 {
			score1 = _matchQuality(tls, p, nArg, enc)
			if score1 > bestScore {
				pBest = p
				bestScore = score1
			}
			p = (*TFuncDef)(unsafe.Pointer(p)).FpNext
		}
	}
	if v2 = createFlag != 0 && bestScore < 6; v2 {
		v1 = _sqlite3DbMallocZero(tls, db, uint64(uint64(72)+uint64(nName)+1))
		pBest = v1
	}
	if v2 && v1 != 0 {
		(*TFuncDef)(unsafe.Pointer(pBest)).FzName = pBest + 1*72
		(*TFuncDef)(unsafe.Pointer(pBest)).FnArg = int16(uint16(nArg))
		(*TFuncDef)(unsafe.Pointer(pBest)).FfuncFlags = uint32(enc)
		libc.Xmemcpy(tls, pBest+1*72, zName, uint64(nName+1))
		z = (*TFuncDef)(unsafe.Pointer(pBest)).FzName
		for {
			if !(*(*Tu8)(unsafe.Pointer(z)) != 0) {
				break
			}
			*(*Tu8)(unsafe.Pointer(z)) = _sqlite3UpperToLower[*(*Tu8)(unsafe.Pointer(z))]
			goto _3
		_3:
			;
			z = z + 1
		}
		pOther = _sqlite3HashInsert(tls, db+632, (*TFuncDef)(unsafe.Pointer(pBest)).FzName, pBest)
		if pOther == pBest {
			_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), pBest)
			_sqlite3OomFault(tls, db)
			return uintptr(0)
		} else {
			(*TFuncDef)(unsafe.Pointer(pBest)).FpNext = pOther
		}
	}
	if pBest != 0 && ((*TFuncDef)(unsafe.Pointer(pBest)).FxSFunc != 0 || createFlag != 0) {
		return pBest
	}
	return uintptr(0)
}

func _unicodeSetCategories(tls *libc.TLS, p uintptr, zCat uintptr) (r int32) {
	var z uintptr
	z = zCat
	for *(*uint8)(unsafe.Pointer(z)) != 0 {
		for int32(*(*uint8)(unsafe.Pointer(z))) == 32 || int32(*(*uint8)(unsafe.Pointer(z))) == 9 {
			z = z + 1
		}
		if *(*uint8)(unsafe.Pointer(z)) != 0 && _sqlite3Fts5UnicodeCatParse(tls, z, p+160) != 0 {
			return int32(SQLITE_ERROR)
		}
		for int32(*(*uint8)(unsafe.Pointer(z))) != 32 && int32(*(*uint8)(unsafe.Pointer(z))) != 9 && int32(*(*uint8)(unsafe.Pointer(z))) != 0 {
			z = z + 1
		}
	}
	_sqlite3Fts5UnicodeAscii(tls, p+160, p)
	return SQLITE_OK
}

func _whereRangeVectorLen(tls *libc.TLS, pParse uintptr, iCur int32, pIdx uintptr, nEq int32, pTerm uintptr) (r int32) {
	var aff, idxaff uint8
	var i, nCmp, v1 int32
	var pColl, pLhs, pRhs, t uintptr
	nCmp = _sqlite3ExprVectorSize(tls, (*TExpr)(unsafe.Pointer((*TWhereTerm)(unsafe.Pointer(pTerm)).FpExpr)).FpLeft)
	if nCmp < int32((*TIndex)(unsafe.Pointer(pIdx)).FnColumn)-nEq {
		v1 = nCmp
	} else {
		v1 = int32((*TIndex)(unsafe.Pointer(pIdx)).FnColumn) - nEq
	}
	nCmp = v1
	i = int32(1)
	for {
		if !(i < nCmp) {
			break
		}
		idxaff = uint8(0)
		pLhs = (*(*TExprList_item)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer((*TExpr)(unsafe.Pointer((*TWhereTerm)(unsafe.Pointer(pTerm)).FpExpr)).FpLeft + 32)) + 8 + uintptr(i)*32))).FpExpr
		pRhs = (*TExpr)(unsafe.Pointer((*TWhereTerm)(unsafe.Pointer(pTerm)).FpExpr)).FpRight
		if (*TExpr)(unsafe.Pointer(pRhs)).Fflags&4096 != 0 {
			pRhs = (*(*TExprList_item)(unsafe.Pointer((*TSelect)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pRhs + 32)))).FpEList + 8 + uintptr(i)*32))).FpExpr
		} else {
			pRhs = (*(*TExprList_item)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pRhs + 32)) + 8 + uintptr(i)*32))).FpExpr
		}
		if int32((*TExpr)(unsafe.Pointer(pLhs)).Fop) != 168 || (*TExpr)(unsafe.Pointer(pLhs)).FiTable != iCur || int32((*TExpr)(unsafe.Pointer(pLhs)).FiColumn) != int32(*(*Ti16)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FaiColumn + uintptr(i+nEq)*2))) || int32(*(*Tu8)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FaSortOrder + uintptr(i+nEq)))) != int32(*(*Tu8)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FaSortOrder + uintptr(nEq)))) {
			break
		}
		aff = _sqlite3CompareAffinity(tls, pRhs, _sqlite3ExprAffinity(tls, pLhs))
		idxaff = _sqlite3TableColumnAffinity(tls, (*TIndex)(unsafe.Pointer(pIdx)).FpTable, int32((*TExpr)(unsafe.Pointer(pLhs)).FiColumn))
		if int32(aff) != int32(idxaff) {
			break
		}
		if (*TExpr)(unsafe.Pointer((*TWhereTerm)(unsafe.Pointer(pTerm)).FpExpr)).Fflags&uint32(1024) != 0 {
			t = pRhs
			pRhs = pLhs
			pLhs = t
		}
		pColl = _sqlite3BinaryCompareCollSeq(tls, pParse, pLhs, pRhs)
		if pColl == 0 {
			break
		}
		if _sqlite3StrICmp(tls, (*TCollSeq)(unsafe.Pointer(pColl)).FzName, *(*uintptr)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FazColl + uintptr(i+nEq)*8))) != 0 {
			break
		}
		goto _2
	_2:
		;
		i = i + 1
	}
	return i
}

type TPorterTokenizer = struct {
	Ftokenizer_v2 Tfts5_tokenizer_v2
	FpTokenizer   uintptr
	FaBuf         [128]uint8
}

func _asciiFold(tls *libc.TLS, aOut uintptr, aIn uintptr, nByte int32) {
	var c uint8
	var i int32
	i = 0
	for {
		if !(i < nByte) {
			break
		}
		c = *(*uint8)(unsafe.Pointer(aIn + uintptr(i)))
		if int32(c) >= 65 && int32(c) <= 90 {
			c = uint8(int32(c) + int32(32))
		}
		*(*uint8)(unsafe.Pointer(aOut + uintptr(i))) = c
		goto _1
	_1:
		;
		i = i + 1
	}
}

func _fts5AsciiAddExceptions(tls *libc.TLS, p uintptr, zArg uintptr, bTokenChars int32) {
	var i int32
	i = 0
	for {
		if !(*(*uint8)(unsafe.Pointer(zArg + uintptr(i))) != 0) {
			break
		}
		if int32(*(*uint8)(unsafe.Pointer(zArg + uintptr(i))))&128 == 0 {
			*(*uint8)(unsafe.Pointer(p + uintptr(int32(*(*uint8)(unsafe.Pointer(zArg + uintptr(i))))))) = uint8(bTokenChars)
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
	var _ [64]uint8
	p = pTokenizer
	rc = SQLITE_OK
	is = 0
	nFold = int32(64)
	pFold = bp
	a = p
	_ = iUnused
	for is < nText && rc == SQLITE_OK {
		for is < nText && (int32(*(*uint8)(unsafe.Pointer(pText + uintptr(is))))&128 == 0 && int32(*(*uint8)(unsafe.Pointer(a + uintptr(int32(*(*uint8)(unsafe.Pointer(pText + uintptr(is)))))))) == 0) {
			is = is + 1
		}
		if is == nText {
			break
		}
		ie = is + 1
		for ie < nText && (int32(*(*uint8)(unsafe.Pointer(pText + uintptr(ie))))&128 != 0 || *(*uint8)(unsafe.Pointer(a + uintptr(int32(*(*uint8)(unsafe.Pointer(pText + uintptr(ie))))))) != 0) {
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

func _fts5ExprIsspace(tls *libc.TLS, t uint8) (r int32) {
	return libc.BoolInt32(int32(t) == 32 || int32(t) == 9 || int32(t) == 10 || int32(t) == 13)
}

func _fts5PorterGobbleVC(tls *libc.TLS, zStem uintptr, nStem int32, bPrevCons int32) (r int32) {
	var bCons, i, v2 int32
	bCons = bPrevCons
	i = 0
	for {
		if !(i < nStem) {
			break
		}
		v2 = libc.BoolInt32(!(_fts5PorterIsVowel(tls, *(*uint8)(unsafe.Pointer(zStem + uintptr(i))), bCons) != 0))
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
		v2 = libc.BoolInt32(!(_fts5PorterIsVowel(tls, *(*uint8)(unsafe.Pointer(zStem + uintptr(i))), bCons) != 0))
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

func _fts5PorterIsVowel(tls *libc.TLS, c uint8, bYIsVowel int32) (r int32) {
	return libc.BoolInt32(int32(c) == 97 || int32(c) == 101 || int32(c) == 105 || int32(c) == 111 || int32(c) == 117 || bYIsVowel != 0 && int32(c) == 121)
}

func _fts5PorterStep1A(tls *libc.TLS, aBuf uintptr, pnBuf unsafe.Pointer) {
	var nBuf int32
	nBuf = *(*int32)(pnBuf)
	if int32(*(*uint8)(unsafe.Pointer(aBuf + uintptr(nBuf-1)))) == 115 {
		if int32(*(*uint8)(unsafe.Pointer(aBuf + uintptr(nBuf-2)))) == 101 {
			if nBuf > 4 && int32(*(*uint8)(unsafe.Pointer(aBuf + uintptr(nBuf-4)))) == 115 && int32(*(*uint8)(unsafe.Pointer(aBuf + uintptr(nBuf-3)))) == 115 || nBuf > 3 && int32(*(*uint8)(unsafe.Pointer(aBuf + uintptr(nBuf-3)))) == 105 {
				*(*int32)(pnBuf) = nBuf - 2
			} else {
				*(*int32)(pnBuf) = nBuf - 1
			}
		} else {
			if int32(*(*uint8)(unsafe.Pointer(aBuf + uintptr(nBuf-2)))) != 115 {
				*(*int32)(pnBuf) = nBuf - 1
			}
		}
	}
}

func _fts5Porter_MGt1_and_S_or_T(tls *libc.TLS, zStem uintptr, nStem int32) (r int32) {
	return libc.BoolInt32((int32(*(*uint8)(unsafe.Pointer(zStem + uintptr(nStem-1)))) == 115 || int32(*(*uint8)(unsafe.Pointer(zStem + uintptr(nStem-1)))) == 116) && _fts5Porter_MGt1(tls, zStem, nStem) != 0)
}

func _fts5Porter_Ostar(tls *libc.TLS, zStem uintptr, nStem int32) (r int32) {
	var bCons, i, mask int32
	if int32(*(*uint8)(unsafe.Pointer(zStem + uintptr(nStem-1)))) == 119 || int32(*(*uint8)(unsafe.Pointer(zStem + uintptr(nStem-1)))) == 120 || int32(*(*uint8)(unsafe.Pointer(zStem + uintptr(nStem-1)))) == 121 {
		return 0
	} else {
		mask = 0
		bCons = 0
		i = 0
		for {
			if !(i < nStem) {
				break
			}
			bCons = libc.BoolInt32(!(_fts5PorterIsVowel(tls, *(*uint8)(unsafe.Pointer(zStem + uintptr(i))), bCons) != 0))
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
		if _fts5PorterIsVowel(tls, *(*uint8)(unsafe.Pointer(zStem + uintptr(i))), libc.BoolInt32(i > 0)) != 0 {
			return int32(1)
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	return 0
}

func _fts5SentenceFinderCb(tls *libc.TLS, pContext uintptr, tflags int32, pToken uintptr, nToken int32, iStartOff int32, iEndOff int32) (r int32) {
	var c uint8
	var i, rc int32
	var p uintptr
	rc = SQLITE_OK
	_ = pToken
	_ = nToken
	_ = iEndOff
	if tflags&1 == 0 {
		p = pContext
		if (*TFts5SFinder)(unsafe.Pointer(p)).FiPos > 0 {
			c = uint8(0)
			i = iStartOff - 1
			for {
				if !(i >= 0) {
					break
				}
				c = *(*uint8)(unsafe.Pointer((*TFts5SFinder)(unsafe.Pointer(p)).FzDoc + uintptr(i)))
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

func _geopolyParseNumber(tls *libc.TLS, p unsafe.Pointer, pVal uintptr) (r1 int32) {
	var c uint8
	var j, seenDP, seenE, v2 int32
	var r float64
	var z uintptr
	c = _geopolySkipSpace(tls, p)
	z = *(*uintptr)(p)
	j = 0
	seenDP = 0
	seenE = 0
	if int32(c) == 45 {
		j = int32(1)
		c = *(*uint8)(unsafe.Pointer(z + uintptr(j)))
	}
	if int32(c) == 48 && int32(*(*uint8)(unsafe.Pointer(z + uintptr(j+1)))) >= 48 && int32(*(*uint8)(unsafe.Pointer(z + uintptr(j+1)))) <= 57 {
		return 0
	}
	for {
		c = *(*uint8)(unsafe.Pointer(z + uintptr(j)))
		if int32(_sqlite3CtypeMap[c])&4 != 0 {
			goto _1
		}
		if int32(c) == 46 {
			if int32(*(*uint8)(unsafe.Pointer(z + uintptr(j-1)))) == 45 {
				return 0
			}
			if seenDP != 0 {
				return 0
			}
			seenDP = int32(1)
			goto _1
		}
		if int32(c) == 101 || int32(c) == 69 {
			if int32(*(*uint8)(unsafe.Pointer(z + uintptr(j-1)))) < 48 {
				return 0
			}
			if seenE != 0 {
				return -int32(1)
			}
			v2 = int32(1)
			seenE = v2
			seenDP = v2
			c = *(*uint8)(unsafe.Pointer(z + uintptr(j+1)))
			if int32(c) == 43 || int32(c) == 45 {
				j = j + 1
				c = *(*uint8)(unsafe.Pointer(z + uintptr(j+1)))
			}
			if int32(c) < 48 || int32(c) > 57 {
				return 0
			}
			goto _1
		}
		break
		goto _1
	_1:
		;
		j = j + 1
	}
	if int32(*(*uint8)(unsafe.Pointer(z + uintptr(j-1)))) < 48 {
		return 0
	}
	if pVal != 0 {
		_sqlite3AtoF(tls, *(*uintptr)(p), unsafe.Pointer(&r))
		*(*TGeoCoord)(unsafe.Pointer(pVal)) = float32(r)
	}
	*(*uintptr)(p) += uintptr(j)
	return int32(1)
}

func _geopolySkipSpace(tls *libc.TLS, p unsafe.Pointer) (r uint8) {
	for _geopolyIsSpace[*(*uint8)(unsafe.Pointer(*(*uintptr)(p)))] != 0 {
		*(*uintptr)(p) = *(*uintptr)(p) + 1
	}
	return *(*uint8)(unsafe.Pointer(*(*uintptr)(p)))
}

func _isAllZero(tls *libc.TLS, z uintptr, n int32) (r int32) {
	var i int32
	i = 0
	for {
		if !(i < n) {
			break
		}
		if *(*uint8)(unsafe.Pointer(z + uintptr(i))) != 0 {
			return 0
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	return int32(1)
}

func _sqlite3CompareAffinity(tls *libc.TLS, pExpr uintptr, aff2 uint8) (r uint8) {
	var aff1 uint8
	var v1 int32
	aff1 = _sqlite3ExprAffinity(tls, pExpr)
	if int32(aff1) > 64 && int32(aff2) > 64 {
		if int32(aff1) >= 67 || int32(aff2) >= 67 {
			return uint8(SQLITE_AFF_NUMERIC)
		} else {
			return uint8(SQLITE_AFF_BLOB)
		}
	} else {
		if int32(aff1) <= 64 {
			v1 = int32(aff2)
		} else {
			v1 = int32(aff1)
		}
		return uint8(v1 | 64)
	}
	return r
}

func _sqlite3Fts5UnicodeCatParse(tls *libc.TLS, zCat uintptr, aArray uintptr) (r int32) {
	*(*Tu8)(unsafe.Pointer(aArray)) = uint8(1)
	switch int32(*(*uint8)(unsafe.Pointer(zCat))) {
	case int32('C'):
		switch int32(*(*uint8)(unsafe.Pointer(zCat + 1))) {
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
		switch int32(*(*uint8)(unsafe.Pointer(zCat + 1))) {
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
		switch int32(*(*uint8)(unsafe.Pointer(zCat + 1))) {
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
		switch int32(*(*uint8)(unsafe.Pointer(zCat + 1))) {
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
		switch int32(*(*uint8)(unsafe.Pointer(zCat + 1))) {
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
		switch int32(*(*uint8)(unsafe.Pointer(zCat + 1))) {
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
		switch int32(*(*uint8)(unsafe.Pointer(zCat + 1))) {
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

func _sqlite3IndexAffinityOk(tls *libc.TLS, pExpr unsafe.Pointer, idx_affinity uint8) (r int32) {
	var aff uint8
	aff = _comparisonAffinity(tls, pExpr)
	if int32(aff) < 66 {
		return int32(1)
	}
	if int32(aff) == 66 {
		return libc.BoolInt32(int32(idx_affinity) == 66)
	}
	return libc.BoolInt32(int32(idx_affinity) >= 67)
}

type Tsuseconds_t = int64

func _unixCurrentTimeInt64__ccgo_gp(tls *libc.TLS, NotUsed uintptr, piNow unsafe.Pointer) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var rc int32
	var _ Ttimeval
	rc = SQLITE_OK
	libc.Xgettimeofday(tls, bp, uintptr(0))
	*(*Tsqlite3_int64)(piNow) = _unixEpoch + int64(1000)*(*(*Ttimeval)(unsafe.Pointer(bp))).Ftv_sec + (*(*Ttimeval)(unsafe.Pointer(bp))).Ftv_usec/1000
	_ = NotUsed
	return rc
}

func _SplitNode(tls *libc.TLS, pRtree uintptr, pNode uintptr, pCell uintptr, iHeight int32) (r int32) {
	bp := tls.Alloc(96)
	defer tls.Free(96)
	var aCell, aiUsed, pLeft, pParent, pRight uintptr
	var i, iCell, nCell, newCellIsRight, rc, v2, v3 int32
	var iRowid, iRowid1 Ti64
	var v4, v5 bool
	var _ TRtreeCell
	var _ TRtreeCell
	newCellIsRight = 0
	rc = SQLITE_OK
	nCell = _readInt16(tls, (*TRtreeNode)(unsafe.Pointer(pNode)).FzData+2)
	pLeft = uintptr(0)
	pRight = uintptr(0)
	aCell = Xsqlite3_malloc64(tls, uint64(uint64(52)*uint64(nCell+int32(1))))
	if !(aCell != 0) {
		rc = int32(SQLITE_NOMEM)
		goto splitnode_out
	}
	aiUsed = aCell + uintptr(nCell+1)*48
	libc.Xmemset(tls, aiUsed, 0, uint64(4)*uint64(nCell+int32(1)))
	i = 0
	for {
		if !(i < nCell) {
			break
		}
		_nodeGetCell(tls, unsafe.Pointer(pRtree), unsafe.Pointer(pNode), i, unsafe.Pointer(aCell+uintptr(i)*48))
		goto _1
	_1:
		;
		i = i + 1
	}
	_nodeZero(tls, pRtree, pNode)
	libc.Xmemcpy(tls, aCell+uintptr(nCell)*48, pCell, uint64(48))
	nCell = nCell + 1
	if (*TRtreeNode)(unsafe.Pointer(pNode)).FiNode == 1 {
		pRight = _nodeNew(tls, pRtree, pNode)
		pLeft = _nodeNew(tls, pRtree, pNode)
		(*TRtree)(unsafe.Pointer(pRtree)).FiDepth = (*TRtree)(unsafe.Pointer(pRtree)).FiDepth + 1
		(*TRtreeNode)(unsafe.Pointer(pNode)).FisDirty = int32(1)
		_writeInt16(tls, (*TRtreeNode)(unsafe.Pointer(pNode)).FzData, (*TRtree)(unsafe.Pointer(pRtree)).FiDepth)
	} else {
		pLeft = pNode
		pRight = _nodeNew(tls, pRtree, (*TRtreeNode)(unsafe.Pointer(pLeft)).FpParent)
		(*TRtreeNode)(unsafe.Pointer(pLeft)).FnRef = (*TRtreeNode)(unsafe.Pointer(pLeft)).FnRef + 1
	}
	if !(pLeft != 0) || !(pRight != 0) {
		rc = int32(SQLITE_NOMEM)
		goto splitnode_out
	}
	libc.Xmemset(tls, (*TRtreeNode)(unsafe.Pointer(pLeft)).FzData, 0, uint64((*TRtree)(unsafe.Pointer(pRtree)).FiNodeSize))
	libc.Xmemset(tls, (*TRtreeNode)(unsafe.Pointer(pRight)).FzData, 0, uint64((*TRtree)(unsafe.Pointer(pRtree)).FiNodeSize))
	rc = _splitNodeStartree(tls, pRtree, aCell, nCell, pLeft, pRight, bp, bp+48)
	if rc != SQLITE_OK {
		goto splitnode_out
	}
	v2 = _nodeWrite(tls, pRtree, pRight)
	rc = v2
	if v5 = SQLITE_OK != v2; !v5 {
		if v4 = 0 == (*TRtreeNode)(unsafe.Pointer(pLeft)).FiNode; v4 {
			v3 = _nodeWrite(tls, pRtree, pLeft)
			rc = v3
		}
	}
	if v5 || v4 && SQLITE_OK != v3 {
		goto splitnode_out
	}
	(*(*TRtreeCell)(unsafe.Pointer(bp + 48))).FiRowid = (*TRtreeNode)(unsafe.Pointer(pRight)).FiNode
	(*(*TRtreeCell)(unsafe.Pointer(bp))).FiRowid = (*TRtreeNode)(unsafe.Pointer(pLeft)).FiNode
	if (*TRtreeNode)(unsafe.Pointer(pNode)).FiNode == 1 {
		rc = _rtreeInsertCell(tls, pRtree, (*TRtreeNode)(unsafe.Pointer(pLeft)).FpParent, bp, iHeight+1)
		if rc != SQLITE_OK {
			goto splitnode_out
		}
	} else {
		pParent = (*TRtreeNode)(unsafe.Pointer(pLeft)).FpParent
		rc = _nodeParentIndex(tls, pRtree, pLeft, unsafe.Pointer(&iCell))
		if rc == SQLITE_OK {
			_nodeOverwriteCell(tls, pRtree, pParent, unsafe.Pointer(bp), iCell)
			rc = _AdjustTree(tls, pRtree, pParent, unsafe.Pointer(bp))
		}
		if rc != SQLITE_OK {
			goto splitnode_out
		}
	}
	v2 = _rtreeInsertCell(tls, pRtree, (*TRtreeNode)(unsafe.Pointer(pRight)).FpParent, bp+48, iHeight+1)
	rc = v2
	if v2 != 0 {
		goto splitnode_out
	}
	i = 0
	for {
		if !(i < _readInt16(tls, (*TRtreeNode)(unsafe.Pointer(pRight)).FzData+2)) {
			break
		}
		iRowid = _nodeGetRowid(tls, unsafe.Pointer(pRtree), unsafe.Pointer(pRight), i)
		rc = _updateMapping(tls, pRtree, iRowid, pRight, iHeight)
		if iRowid == (*TRtreeCell)(unsafe.Pointer(pCell)).FiRowid {
			newCellIsRight = int32(1)
		}
		if rc != SQLITE_OK {
			goto splitnode_out
		}
		goto _7
	_7:
		;
		i = i + 1
	}
	if (*TRtreeNode)(unsafe.Pointer(pNode)).FiNode == 1 {
		i = 0
		for {
			if !(i < _readInt16(tls, (*TRtreeNode)(unsafe.Pointer(pLeft)).FzData+2)) {
				break
			}
			iRowid1 = _nodeGetRowid(tls, unsafe.Pointer(pRtree), unsafe.Pointer(pLeft), i)
			rc = _updateMapping(tls, pRtree, iRowid1, pLeft, iHeight)
			if rc != SQLITE_OK {
				goto splitnode_out
			}
			goto _8
		_8:
			;
			i = i + 1
		}
	} else {
		if newCellIsRight == 0 {
			rc = _updateMapping(tls, pRtree, (*TRtreeCell)(unsafe.Pointer(pCell)).FiRowid, pLeft, iHeight)
		}
	}
	goto splitnode_out
splitnode_out:
	;
	_nodeRelease(tls, pRtree, pRight)
	_nodeRelease(tls, pRtree, pLeft)
	Xsqlite3_free(tls, aCell)
	return rc
}

func _whereIsCoveringIndex(tls *libc.TLS, pWInfo uintptr, pIdx uintptr, iTabCur int32) (r Tu32) {
	bp := tls.Alloc(64)
	defer tls.Free(64)
	var i, rc int32
	var _ TCoveringIndexCheck
	var _ TWalker
	if (*TWhereInfo)(unsafe.Pointer(pWInfo)).FpSelect == 0 {
		return uint32(0)
	}
	if int32(uint32(*(*uint16)(unsafe.Pointer(pIdx + 100))&0x800>>11)) == 0 {
		i = 0
		for {
			if !(i < int32((*TIndex)(unsafe.Pointer(pIdx)).FnColumn)) {
				break
			}
			if int32(*(*Ti16)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FaiColumn + uintptr(i)*2))) >= int32(63) {
				break
			}
			goto _1
		_1:
			;
			i = i + 1
		}
		if i >= int32((*TIndex)(unsafe.Pointer(pIdx)).FnColumn) {
			return uint32(0)
		}
	}
	(*(*TCoveringIndexCheck)(unsafe.Pointer(bp))).FpIdx = pIdx
	(*(*TCoveringIndexCheck)(unsafe.Pointer(bp))).FiTabCur = iTabCur
	(*(*TCoveringIndexCheck)(unsafe.Pointer(bp))).FbExpr = uint8(0)
	(*(*TCoveringIndexCheck)(unsafe.Pointer(bp))).FbUnidx = uint8(0)
	*(*[48]byte)(unsafe.Pointer(bp + 16)) = [48]byte{}
	(*(*TWalker)(unsafe.Pointer(bp + 16))).FxExprCallback = __ccgo_fp(_whereIsCoveringIndexWalkCallback)
	(*(*TWalker)(unsafe.Pointer(bp + 16))).FxSelectCallback = __ccgo_fp(callback_sqlite3SelectWalkNoop())
	*(*uintptr)(unsafe.Add(unsafe.Pointer(&(*(*TWalker)(unsafe.Pointer(bp + 16))).Fu), 0)) = bp
	_sqlite3WalkSelect(tls, bp+16, (*TWhereInfo)(unsafe.Pointer(pWInfo)).FpSelect)
	if (*(*TCoveringIndexCheck)(unsafe.Pointer(bp))).FbUnidx != 0 {
		rc = 0
	} else {
		if (*(*TCoveringIndexCheck)(unsafe.Pointer(bp))).FbExpr != 0 {
			rc = int32(WHERE_EXPRIDX)
		} else {
			rc = int32(WHERE_IDX_ONLY)
		}
	}
	return uint32(rc)
}

func _geopolyColumn(tls *libc.TLS, cur uintptr, ctx uintptr, i int32) (r int32) {
	var p, pCsr, pNode, pRtree uintptr
	var rc int32
	pRtree = (*Tsqlite3_vtab_cursor)(unsafe.Pointer(cur)).FpVtab
	pCsr = cur
	p = _rtreeSearchPointFirst(tls, pCsr)
	rc = SQLITE_OK
	pNode = _rtreeNodeOfFirstSearchPoint(tls, pCsr, unsafe.Pointer(&rc))
	if rc != 0 {
		return rc
	}
	if p == 0 {
		return SQLITE_OK
	}
	if i == 0 && Xsqlite3_vtab_nochange(tls, ctx) != 0 {
		return SQLITE_OK
	}
	if i <= int32((*TRtree)(unsafe.Pointer(pRtree)).FnAux) {
		if !((*TRtreeCursor)(unsafe.Pointer(pCsr)).FbAuxValid != 0) {
			if (*TRtreeCursor)(unsafe.Pointer(pCsr)).FpReadAux == 0 {
				rc = _sqlite3_prepare_v3__ccgo_gp(tls, (*TRtree)(unsafe.Pointer(pRtree)).Fdb, (*TRtree)(unsafe.Pointer(pRtree)).FzReadAuxSql, -int32(1), uint32(0), unsafe.Pointer(pCsr+56), uintptr(0))
				if rc != 0 {
					return rc
				}
			}
			Xsqlite3_bind_int64(tls, (*TRtreeCursor)(unsafe.Pointer(pCsr)).FpReadAux, int32(1), _nodeGetRowid(tls, unsafe.Pointer(pRtree), unsafe.Pointer(pNode), int32((*TRtreeSearchPoint)(unsafe.Pointer(p)).FiCell)))
			rc = Xsqlite3_step(tls, (*TRtreeCursor)(unsafe.Pointer(pCsr)).FpReadAux)
			if rc == 100 {
				(*TRtreeCursor)(unsafe.Pointer(pCsr)).FbAuxValid = uint8(1)
			} else {
				Xsqlite3_reset(tls, (*TRtreeCursor)(unsafe.Pointer(pCsr)).FpReadAux)
				if rc == 101 {
					rc = SQLITE_OK
				}
				return rc
			}
		}
		Xsqlite3_result_value(tls, ctx, Xsqlite3_column_value(tls, (*TRtreeCursor)(unsafe.Pointer(pCsr)).FpReadAux, i+2))
	}
	return SQLITE_OK
}

func _nodeGetCell(tls *libc.TLS, pRtree unsafe.Pointer, pNode unsafe.Pointer, iCell int32, pCell unsafe.Pointer) {
	var ii int32
	var pCoord unsafe.Pointer
	var pData uintptr
	ii = 0
	*(*Ti64)(pCell) = _nodeGetRowid(tls, pRtree, pNode, iCell)
	pData = *(*uintptr)(unsafe.Add(pNode, 24)) + uintptr(int32(12)+int32(*(*Tu8)(unsafe.Add(pRtree, 39)))*iCell)
	pCoord = unsafe.Add(pCell, 8)
	for cond := true; cond; cond = ii < int32(*(*Tu8)(unsafe.Add(pRtree, 37))) {
		_readCoord(tls, pData, unsafe.Add(pCoord, uintptr(ii)*4))
		_readCoord(tls, pData+4, unsafe.Add(pCoord, uintptr(ii+1)*4))
		pData = pData + 8
		ii = ii + 2
	}
}

func _nodeGetRowid(tls *libc.TLS, pRtree unsafe.Pointer, pNode unsafe.Pointer, iCell int32) (r Ti64) {
	return _readInt64(tls, unsafe.Pointer(*(*uintptr)(unsafe.Add(pNode, 24))+uintptr(int32(4)+int32(*(*Tu8)(unsafe.Add(pRtree, 39)))*iCell)))
}

func _rtreeColumn(tls *libc.TLS, cur uintptr, ctx uintptr, i int32) (r int32) {
	var c TRtreeCoord
	var p, pCsr, pNode, pRtree uintptr
	var rc int32
	pRtree = (*Tsqlite3_vtab_cursor)(unsafe.Pointer(cur)).FpVtab
	pCsr = cur
	p = _rtreeSearchPointFirst(tls, pCsr)
	rc = SQLITE_OK
	pNode = _rtreeNodeOfFirstSearchPoint(tls, pCsr, unsafe.Pointer(&rc))
	if rc != 0 {
		return rc
	}
	if p == 0 {
		return SQLITE_OK
	}
	if int32((*TRtreeSearchPoint)(unsafe.Pointer(p)).FiCell) >= _readInt16(tls, (*TRtreeNode)(unsafe.Pointer(pNode)).FzData+2) {
		return int32(SQLITE_ABORT)
	}
	if i == 0 {
		Xsqlite3_result_int64(tls, ctx, _nodeGetRowid(tls, unsafe.Pointer(pRtree), unsafe.Pointer(pNode), int32((*TRtreeSearchPoint)(unsafe.Pointer(p)).FiCell)))
	} else {
		if i <= int32((*TRtree)(unsafe.Pointer(pRtree)).FnDim2) {
			_nodeGetCoord(tls, pRtree, pNode, int32((*TRtreeSearchPoint)(unsafe.Pointer(p)).FiCell), i-1, unsafe.Pointer(&c))
			if int32((*TRtree)(unsafe.Pointer(pRtree)).FeCoordType) == RTREE_COORD_REAL32 {
				Xsqlite3_result_double(tls, ctx, float64(*(*TRtreeValue)(unsafe.Pointer(&c))))
			} else {
				Xsqlite3_result_int(tls, ctx, *(*int32)(unsafe.Pointer(&c)))
			}
		} else {
			if !((*TRtreeCursor)(unsafe.Pointer(pCsr)).FbAuxValid != 0) {
				if (*TRtreeCursor)(unsafe.Pointer(pCsr)).FpReadAux == 0 {
					rc = _sqlite3_prepare_v3__ccgo_gp(tls, (*TRtree)(unsafe.Pointer(pRtree)).Fdb, (*TRtree)(unsafe.Pointer(pRtree)).FzReadAuxSql, -int32(1), uint32(0), unsafe.Pointer(pCsr+56), uintptr(0))
					if rc != 0 {
						return rc
					}
				}
				Xsqlite3_bind_int64(tls, (*TRtreeCursor)(unsafe.Pointer(pCsr)).FpReadAux, int32(1), _nodeGetRowid(tls, unsafe.Pointer(pRtree), unsafe.Pointer(pNode), int32((*TRtreeSearchPoint)(unsafe.Pointer(p)).FiCell)))
				rc = Xsqlite3_step(tls, (*TRtreeCursor)(unsafe.Pointer(pCsr)).FpReadAux)
				if rc == 100 {
					(*TRtreeCursor)(unsafe.Pointer(pCsr)).FbAuxValid = uint8(1)
				} else {
					Xsqlite3_reset(tls, (*TRtreeCursor)(unsafe.Pointer(pCsr)).FpReadAux)
					if rc == 101 {
						rc = SQLITE_OK
					}
					return rc
				}
			}
			Xsqlite3_result_value(tls, ctx, Xsqlite3_column_value(tls, (*TRtreeCursor)(unsafe.Pointer(pCsr)).FpReadAux, i-int32((*TRtree)(unsafe.Pointer(pRtree)).FnDim2)+1))
		}
	}
	return SQLITE_OK
}

func _sqlite3AddNotNull(tls *libc.TLS, pParse uintptr, onError int32) {
	var p, pCol, pIdx uintptr
	p = (*TParse)(unsafe.Pointer(pParse)).FpNewTable
	if p == 0 || int32((*TTable)(unsafe.Pointer(p)).FnCol) < 1 {
		return
	}
	pCol = (*TTable)(unsafe.Pointer(p)).FaCol + uintptr(int32((*TTable)(unsafe.Pointer(p)).FnCol)-1)*16
	libc.SetBitFieldPtr8Uint32(pCol+8, uint32(uint8(onError)), 0, 0xf)
	*(*Tu32)(unsafe.Pointer(p + 48)) |= uint32(TF_HasNotNull)
	if int32((*TColumn)(unsafe.Pointer(pCol)).FcolFlags)&8 != 0 {
		pIdx = (*TTable)(unsafe.Pointer(p)).FpIndex
		for {
			if !(pIdx != 0) {
				break
			}
			if int32(*(*Ti16)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FaiColumn))) == int32((*TTable)(unsafe.Pointer(p)).FnCol)-1 {
				libc.SetBitFieldPtr16Uint32(pIdx+100, uint32(1), 3, 0x8)
			}
			goto _1
		_1:
			;
			pIdx = (*TIndex)(unsafe.Pointer(pIdx)).FpNext
		}
	}
}

func _sqlite3ExpirePreparedStatements(tls *libc.TLS, db uintptr, iCode int32) {
	var p uintptr
	p = (*Tsqlite3)(unsafe.Pointer(db)).FpVdbe
	for {
		if !(p != 0) {
			break
		}
		libc.SetBitFieldPtr16Uint32(p+200, uint32(iCode+int32(1)), 0, 0x3)
		goto _1
	_1:
		;
		p = (*TVdbe)(unsafe.Pointer(p)).FpVNext
	}
}

func _sqlite3ExprCanBeNull(tls *libc.TLS, p uintptr) (r int32) {
	var op Tu8
	for int32((*TExpr)(unsafe.Pointer(p)).Fop) == 173 || int32((*TExpr)(unsafe.Pointer(p)).Fop) == 174 {
		p = (*TExpr)(unsafe.Pointer(p)).FpLeft
	}
	op = (*TExpr)(unsafe.Pointer(p)).Fop
	if int32(op) == 176 {
		op = (*TExpr)(unsafe.Pointer(p)).Fop2
	}
	switch int32(op) {
	case int32(TK_INTEGER):
		fallthrough
	case int32(TK_STRING):
		fallthrough
	case int32(TK_FLOAT):
		fallthrough
	case int32(TK_BLOB):
		return 0
	case int32(TK_COLUMN):
		return libc.BoolInt32((*TExpr)(unsafe.Pointer(p)).Fflags&uint32(2097152) != 0 || *(*uintptr)(unsafe.Pointer(p + 64)) == 0 || int32((*TExpr)(unsafe.Pointer(p)).FiColumn) >= 0 && (*TTable)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(p + 64)))).FaCol != 0 && int32((*TExpr)(unsafe.Pointer(p)).FiColumn) < int32((*TTable)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(p + 64)))).FnCol) && int32(uint32(*(*uint8)(unsafe.Pointer((*TTable)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(p + 64)))).FaCol + uintptr((*TExpr)(unsafe.Pointer(p)).FiColumn)*16 + 8))&0xf>>0)) == 0)
	default:
		return int32(1)
	}
	return r
}

func _sqlite3WhereOrderByLimitOptLabel(tls *libc.TLS, pWInfo uintptr) (r int32) {
	var pInner uintptr
	var v1 int32
	if !(int32(uint32(*(*uint8)(unsafe.Pointer(pWInfo + 68))&0x4>>2)) != 0) {
		return (*TWhereInfo)(unsafe.Pointer(pWInfo)).FiContinue
	}
	pInner = pWInfo + 856 + uintptr(int32((*TWhereInfo)(unsafe.Pointer(pWInfo)).FnLevel)-1)*112
	if (*TWhereLevel)(unsafe.Pointer(pInner)).FpRJ != 0 {
		v1 = (*TWhereInfo)(unsafe.Pointer(pWInfo)).FiContinue
	} else {
		v1 = (*TWhereLevel)(unsafe.Pointer(pInner)).FaddrNxt
	}
	return v1
}

func _vdbeRecordCompareInt(tls *libc.TLS, nKey1 int32, pKey1 uintptr, pPKey2 uintptr) (r int32) {
	var aKey uintptr
	var lhs, v Ti64
	var res, serial_type int32
	aKey = pKey1 + uintptr(int32(*(*Tu8)(unsafe.Pointer(pKey1)))&63)
	serial_type = int32(*(*Tu8)(unsafe.Pointer(pKey1 + 1)))
	if uint32(serial_type-int32(1)) <= 5 {
		lhs = int64(_sqlite3Get8byte(tls, unsafe.Pointer(aKey))) >> _aShift[serial_type]
	} else {
		if serial_type == 8 || serial_type == 9 {
			lhs = int64(serial_type - 8)
		} else {
			return _sqlite3VdbeRecordCompare(tls, nKey1, pKey1, pPKey2)
		}
	}
	v = *(*Ti64)(unsafe.Pointer(pPKey2 + 16))
	if v > lhs {
		res = int32((*TUnpackedRecord)(unsafe.Pointer(pPKey2)).Fr1)
	} else {
		if v < lhs {
			res = int32((*TUnpackedRecord)(unsafe.Pointer(pPKey2)).Fr2)
		} else {
			if int32((*TUnpackedRecord)(unsafe.Pointer(pPKey2)).FnField) > 1 {
				res = _sqlite3VdbeRecordCompareWithSkip(tls, nKey1, pKey1, unsafe.Pointer(pPKey2), int32(1))
			} else {
				res = int32((*TUnpackedRecord)(unsafe.Pointer(pPKey2)).Fdefault_rc)
				(*TUnpackedRecord)(unsafe.Pointer(pPKey2)).FeqSeen = uint8(1)
			}
		}
	}
	return res
}

func _whereIsCoveringIndexWalkCallback(tls *libc.TLS, pWalk uintptr, pExpr uintptr) (r int32) {
	var aiColumn, pCk, pIdx uintptr
	var i int32
	var nColumn Tu16
	pCk = *(*uintptr)(unsafe.Pointer(pWalk + 40))
	pIdx = (*TCoveringIndexCheck)(unsafe.Pointer(pCk)).FpIdx
	if int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 168 || int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 170 {
		if (*TExpr)(unsafe.Pointer(pExpr)).FiTable != (*TCoveringIndexCheck)(unsafe.Pointer(pCk)).FiTabCur {
			return WRC_Continue
		}
		pIdx = (*TCoveringIndexCheck)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pWalk + 40)))).FpIdx
		aiColumn = (*TIndex)(unsafe.Pointer(pIdx)).FaiColumn
		nColumn = (*TIndex)(unsafe.Pointer(pIdx)).FnColumn
		i = 0
		for {
			if !(i < int32(nColumn)) {
				break
			}
			if int32(*(*Ti16)(unsafe.Pointer(aiColumn + uintptr(i)*2))) == int32((*TExpr)(unsafe.Pointer(pExpr)).FiColumn) {
				return WRC_Continue
			}
			goto _1
		_1:
			;
			i = i + 1
		}
		(*TCoveringIndexCheck)(unsafe.Pointer(pCk)).FbUnidx = uint8(1)
		return int32(WRC_Abort)
	} else {
		if int32(uint32(*(*uint16)(unsafe.Pointer(pIdx + 100))&0x800>>11)) != 0 && _exprIsCoveredByIndex(tls, pExpr, pIdx, (*TCoveringIndexCheck)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pWalk + 40)))).FiTabCur) != 0 {
			(*TCoveringIndexCheck)(unsafe.Pointer(pCk)).FbExpr = uint8(1)
			return int32(WRC_Prune)
		}
	}
	return WRC_Continue
}

func _rtreeStepToLeaf(tls *libc.TLS, pCur uintptr) (r int32) {
	var eInt, eWithin, ii, nCell, nConstraint, rc int32
	var p, pCellData, pConstraint, pNode, pRtree, v1 uintptr
	var rScore Tsqlite3_rtree_dbl
	var x TRtreeSearchPoint
	pRtree = (*TRtreeCursor)(unsafe.Pointer(pCur)).Fbase.FpVtab
	rc = SQLITE_OK
	nConstraint = (*TRtreeCursor)(unsafe.Pointer(pCur)).FnConstraint
	eInt = libc.BoolInt32(int32((*TRtree)(unsafe.Pointer(pRtree)).FeCoordType) == 1)
	for {
		v1 = _rtreeSearchPointFirst(tls, pCur)
		p = v1
		if !(v1 != 0 && int32((*TRtreeSearchPoint)(unsafe.Pointer(p)).FiLevel) > 0) {
			break
		}
		pNode = _rtreeNodeOfFirstSearchPoint(tls, pCur, unsafe.Pointer(&rc))
		if rc != 0 {
			return rc
		}
		nCell = _readInt16(tls, (*TRtreeNode)(unsafe.Pointer(pNode)).FzData+2)
		if nCell > 51 {
			return int32(267)
		}
		pCellData = (*TRtreeNode)(unsafe.Pointer(pNode)).FzData + uintptr(int32(4)+int32((*TRtree)(unsafe.Pointer(pRtree)).FnBytesPerCell)*int32((*TRtreeSearchPoint)(unsafe.Pointer(p)).FiCell))
		for int32((*TRtreeSearchPoint)(unsafe.Pointer(p)).FiCell) < nCell {
			rScore = float64(int32(-1))
			eWithin = int32(FULLY_WITHIN)
			ii = 0
			for {
				if !(ii < nConstraint) {
					break
				}
				pConstraint = (*TRtreeCursor)(unsafe.Pointer(pCur)).FaConstraint + uintptr(ii)*24
				if (*TRtreeConstraint)(unsafe.Pointer(pConstraint)).Fop >= 70 {
					rc = _rtreeCallbackConstraint(tls, pConstraint, eInt, pCellData, p, unsafe.Pointer(&rScore), unsafe.Pointer(&eWithin))
					if rc != 0 {
						return rc
					}
				} else {
					if int32((*TRtreeSearchPoint)(unsafe.Pointer(p)).FiLevel) == 1 {
						_rtreeLeafConstraint(tls, pConstraint, eInt, pCellData, unsafe.Pointer(&eWithin))
					} else {
						_rtreeNonleafConstraint(tls, pConstraint, eInt, pCellData, unsafe.Pointer(&eWithin))
					}
				}
				if eWithin == NOT_WITHIN {
					(*TRtreeSearchPoint)(unsafe.Pointer(p)).FiCell = (*TRtreeSearchPoint)(unsafe.Pointer(p)).FiCell + 1
					pCellData = pCellData + uintptr((*TRtree)(unsafe.Pointer(pRtree)).FnBytesPerCell)
					break
				}
				goto _2
			_2:
				;
				ii = ii + 1
			}
			if eWithin == NOT_WITHIN {
				continue
			}
			(*TRtreeSearchPoint)(unsafe.Pointer(p)).FiCell = (*TRtreeSearchPoint)(unsafe.Pointer(p)).FiCell + 1
			x.FiLevel = uint8(int32((*TRtreeSearchPoint)(unsafe.Pointer(p)).FiLevel) - 1)
			if x.FiLevel != 0 {
				x.Fid = _readInt64(tls, unsafe.Pointer(pCellData))
				ii = 0
				for {
					if !(ii < (*TRtreeCursor)(unsafe.Pointer(pCur)).FnPoint) {
						break
					}
					if (*(*TRtreeSearchPoint)(unsafe.Pointer((*TRtreeCursor)(unsafe.Pointer(pCur)).FaPoint + uintptr(ii)*24))).Fid == x.Fid {
						return int32(267)
					}
					goto _3
				_3:
					;
					ii = ii + 1
				}
				x.FiCell = uint8(0)
			} else {
				x.Fid = (*TRtreeSearchPoint)(unsafe.Pointer(p)).Fid
				x.FiCell = uint8(int32((*TRtreeSearchPoint)(unsafe.Pointer(p)).FiCell) - 1)
			}
			if int32((*TRtreeSearchPoint)(unsafe.Pointer(p)).FiCell) >= nCell {
				_rtreeSearchPointPop(tls, pCur)
			}
			if rScore < float64(0) {
				rScore = float64(0)
			}
			p = _rtreeSearchPointNew(tls, pCur, rScore, x.FiLevel)
			if p == 0 {
				return int32(SQLITE_NOMEM)
			}
			(*TRtreeSearchPoint)(unsafe.Pointer(p)).FeWithin = uint8(eWithin)
			(*TRtreeSearchPoint)(unsafe.Pointer(p)).Fid = x.Fid
			(*TRtreeSearchPoint)(unsafe.Pointer(p)).FiCell = x.FiCell
			break
		}
		if int32((*TRtreeSearchPoint)(unsafe.Pointer(p)).FiCell) >= nCell {
			_rtreeSearchPointPop(tls, pCur)
		}
	}
	(*TRtreeCursor)(unsafe.Pointer(pCur)).FatEOF = libc.BoolUint8(p == 0)
	return SQLITE_OK
}

func Xsqlite3_create_collation16(tls *libc.TLS, db uintptr, zName uintptr, enc int32, pCtx uintptr, __ccgo_fp_xCompare uintptr) (r int32) {
	var rc int32
	var zName8 uintptr
	rc = SQLITE_OK
	Xsqlite3_mutex_enter(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	zName8 = _sqlite3Utf16to8(tls, db, zName, -int32(1), uint8(SQLITE_UTF16LE))
	if zName8 != 0 {
		rc = _createCollation(tls, db, zName8, uint8(enc), pCtx, __ccgo_fp_xCompare, uintptr(0))
		_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), zName8)
	}
	rc = _sqlite3ApiExit(tls, db, rc)
	Xsqlite3_mutex_leave(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	return rc
}

func _readInt64(tls *libc.TLS, p unsafe.Pointer) (r Ti64) {
	return int64(_sqlite3Get8byte(tls, p))
}

func _rtreeCallbackConstraint(tls *libc.TLS, pConstraint uintptr, eInt int32, pCellData uintptr, pSearch uintptr, prScore unsafe.Pointer, peWithin unsafe.Pointer) (r int32) {
	bp := tls.Alloc(96)
	defer tls.Free(96)
	var c TRtreeCoord
	var nCoord, rc, v2 int32
	var pInfo uintptr
	var v1 Tsqlite3_rtree_dbl
	var _ [10]Tsqlite3_rtree_dbl
	var _ int32
	pInfo = (*TRtreeConstraint)(unsafe.Pointer(pConstraint)).FpInfo
	nCoord = (*Tsqlite3_rtree_query_info)(unsafe.Pointer(pInfo)).FnCoord
	if (*TRtreeConstraint)(unsafe.Pointer(pConstraint)).Fop == 71 && int32((*TRtreeSearchPoint)(unsafe.Pointer(pSearch)).FiLevel) == 1 {
		(*Tsqlite3_rtree_query_info)(unsafe.Pointer(pInfo)).FiRowid = _readInt64(tls, unsafe.Pointer(pCellData))
	}
	pCellData = pCellData + 8
	if eInt == 0 {
		switch nCoord {
		case int32(10):
			_readCoord(tls, pCellData+36, unsafe.Pointer(&c))
			(*(*[10]Tsqlite3_rtree_dbl)(unsafe.Pointer(bp)))[int32(9)] = float64(*(*TRtreeValue)(unsafe.Pointer(&c)))
			_readCoord(tls, pCellData+32, unsafe.Pointer(&c))
			(*(*[10]Tsqlite3_rtree_dbl)(unsafe.Pointer(bp)))[int32(8)] = float64(*(*TRtreeValue)(unsafe.Pointer(&c)))
			fallthrough
		case int32(8):
			_readCoord(tls, pCellData+28, unsafe.Pointer(&c))
			(*(*[10]Tsqlite3_rtree_dbl)(unsafe.Pointer(bp)))[int32(7)] = float64(*(*TRtreeValue)(unsafe.Pointer(&c)))
			_readCoord(tls, pCellData+24, unsafe.Pointer(&c))
			(*(*[10]Tsqlite3_rtree_dbl)(unsafe.Pointer(bp)))[int32(6)] = float64(*(*TRtreeValue)(unsafe.Pointer(&c)))
			fallthrough
		case int32(6):
			_readCoord(tls, pCellData+20, unsafe.Pointer(&c))
			(*(*[10]Tsqlite3_rtree_dbl)(unsafe.Pointer(bp)))[int32(5)] = float64(*(*TRtreeValue)(unsafe.Pointer(&c)))
			_readCoord(tls, pCellData+16, unsafe.Pointer(&c))
			(*(*[10]Tsqlite3_rtree_dbl)(unsafe.Pointer(bp)))[int32(4)] = float64(*(*TRtreeValue)(unsafe.Pointer(&c)))
			fallthrough
		case int32(4):
			_readCoord(tls, pCellData+12, unsafe.Pointer(&c))
			(*(*[10]Tsqlite3_rtree_dbl)(unsafe.Pointer(bp)))[int32(3)] = float64(*(*TRtreeValue)(unsafe.Pointer(&c)))
			_readCoord(tls, pCellData+8, unsafe.Pointer(&c))
			(*(*[10]Tsqlite3_rtree_dbl)(unsafe.Pointer(bp)))[int32(2)] = float64(*(*TRtreeValue)(unsafe.Pointer(&c)))
			fallthrough
		default:
			_readCoord(tls, pCellData+4, unsafe.Pointer(&c))
			(*(*[10]Tsqlite3_rtree_dbl)(unsafe.Pointer(bp)))[int32(1)] = float64(*(*TRtreeValue)(unsafe.Pointer(&c)))
			_readCoord(tls, pCellData, unsafe.Pointer(&c))
			(*(*[10]Tsqlite3_rtree_dbl)(unsafe.Pointer(bp)))[0] = float64(*(*TRtreeValue)(unsafe.Pointer(&c)))
		}
	} else {
		switch nCoord {
		case int32(10):
			_readCoord(tls, pCellData+36, unsafe.Pointer(&c))
			(*(*[10]Tsqlite3_rtree_dbl)(unsafe.Pointer(bp)))[int32(9)] = float64(*(*int32)(unsafe.Pointer(&c)))
			_readCoord(tls, pCellData+32, unsafe.Pointer(&c))
			(*(*[10]Tsqlite3_rtree_dbl)(unsafe.Pointer(bp)))[int32(8)] = float64(*(*int32)(unsafe.Pointer(&c)))
			fallthrough
		case int32(8):
			_readCoord(tls, pCellData+28, unsafe.Pointer(&c))
			(*(*[10]Tsqlite3_rtree_dbl)(unsafe.Pointer(bp)))[int32(7)] = float64(*(*int32)(unsafe.Pointer(&c)))
			_readCoord(tls, pCellData+24, unsafe.Pointer(&c))
			(*(*[10]Tsqlite3_rtree_dbl)(unsafe.Pointer(bp)))[int32(6)] = float64(*(*int32)(unsafe.Pointer(&c)))
			fallthrough
		case int32(6):
			_readCoord(tls, pCellData+20, unsafe.Pointer(&c))
			(*(*[10]Tsqlite3_rtree_dbl)(unsafe.Pointer(bp)))[int32(5)] = float64(*(*int32)(unsafe.Pointer(&c)))
			_readCoord(tls, pCellData+16, unsafe.Pointer(&c))
			(*(*[10]Tsqlite3_rtree_dbl)(unsafe.Pointer(bp)))[int32(4)] = float64(*(*int32)(unsafe.Pointer(&c)))
			fallthrough
		case int32(4):
			_readCoord(tls, pCellData+12, unsafe.Pointer(&c))
			(*(*[10]Tsqlite3_rtree_dbl)(unsafe.Pointer(bp)))[int32(3)] = float64(*(*int32)(unsafe.Pointer(&c)))
			_readCoord(tls, pCellData+8, unsafe.Pointer(&c))
			(*(*[10]Tsqlite3_rtree_dbl)(unsafe.Pointer(bp)))[int32(2)] = float64(*(*int32)(unsafe.Pointer(&c)))
			fallthrough
		default:
			_readCoord(tls, pCellData+4, unsafe.Pointer(&c))
			(*(*[10]Tsqlite3_rtree_dbl)(unsafe.Pointer(bp)))[int32(1)] = float64(*(*int32)(unsafe.Pointer(&c)))
			_readCoord(tls, pCellData, unsafe.Pointer(&c))
			(*(*[10]Tsqlite3_rtree_dbl)(unsafe.Pointer(bp)))[0] = float64(*(*int32)(unsafe.Pointer(&c)))
		}
	}
	if (*TRtreeConstraint)(unsafe.Pointer(pConstraint)).Fop == 70 {
		*(*int32)(unsafe.Pointer(bp + 80)) = 0
		rc = (*(*func(*libc.TLS, uintptr, int32, uintptr, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{*(*uintptr)(unsafe.Pointer(&(*TRtreeConstraint)(unsafe.Pointer(pConstraint)).Fu))})))(tls, pInfo, nCoord, bp, bp+80)
		if *(*int32)(unsafe.Pointer(bp + 80)) == 0 {
			*(*int32)(peWithin) = NOT_WITHIN
		}
		*(*Tsqlite3_rtree_dbl)(prScore) = float64(0)
	} else {
		(*Tsqlite3_rtree_query_info)(unsafe.Pointer(pInfo)).FaCoord = bp
		(*Tsqlite3_rtree_query_info)(unsafe.Pointer(pInfo)).FiLevel = int32((*TRtreeSearchPoint)(unsafe.Pointer(pSearch)).FiLevel) - 1
		v1 = (*TRtreeSearchPoint)(unsafe.Pointer(pSearch)).FrScore
		(*Tsqlite3_rtree_query_info)(unsafe.Pointer(pInfo)).FrParentScore = v1
		(*Tsqlite3_rtree_query_info)(unsafe.Pointer(pInfo)).FrScore = v1
		v2 = int32((*TRtreeSearchPoint)(unsafe.Pointer(pSearch)).FeWithin)
		(*Tsqlite3_rtree_query_info)(unsafe.Pointer(pInfo)).FeParentWithin = v2
		(*Tsqlite3_rtree_query_info)(unsafe.Pointer(pInfo)).FeWithin = v2
		rc = (*(*func(*libc.TLS, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{*(*uintptr)(unsafe.Pointer(&(*TRtreeConstraint)(unsafe.Pointer(pConstraint)).Fu))})))(tls, pInfo)
		if (*Tsqlite3_rtree_query_info)(unsafe.Pointer(pInfo)).FeWithin < *(*int32)(peWithin) {
			*(*int32)(peWithin) = (*Tsqlite3_rtree_query_info)(unsafe.Pointer(pInfo)).FeWithin
		}
		if (*Tsqlite3_rtree_query_info)(unsafe.Pointer(pInfo)).FrScore < *(*Tsqlite3_rtree_dbl)(prScore) || *(*Tsqlite3_rtree_dbl)(prScore) < float64(0) {
			*(*Tsqlite3_rtree_dbl)(prScore) = (*Tsqlite3_rtree_query_info)(unsafe.Pointer(pInfo)).FrScore
		}
	}
	return rc
}

func _rtreeRowid(tls *libc.TLS, pVtabCursor uintptr, pRowid uintptr) (r int32) {
	var p, pCsr, pNode uintptr
	var rc int32
	pCsr = pVtabCursor
	p = _rtreeSearchPointFirst(tls, pCsr)
	rc = SQLITE_OK
	pNode = _rtreeNodeOfFirstSearchPoint(tls, pCsr, unsafe.Pointer(&rc))
	if rc == SQLITE_OK && p != 0 {
		if int32((*TRtreeSearchPoint)(unsafe.Pointer(p)).FiCell) >= _readInt16(tls, (*TRtreeNode)(unsafe.Pointer(pNode)).FzData+2) {
			rc = int32(SQLITE_ABORT)
		} else {
			*(*Tsqlite_int64)(unsafe.Pointer(pRowid)) = _nodeGetRowid(tls, unsafe.Pointer((*TRtreeCursor)(unsafe.Pointer(pCsr)).Fbase.FpVtab), unsafe.Pointer(pNode), int32((*TRtreeSearchPoint)(unsafe.Pointer(p)).FiCell))
		}
	}
	return rc
}

func _writeInt64(tls *libc.TLS, p uintptr, i Ti64) (r int32) {
	*(*Tu8)(unsafe.Pointer(p)) = uint8(i >> int32(56) & 255)
	*(*Tu8)(unsafe.Pointer(p + 1)) = uint8(i >> int32(48) & 255)
	*(*Tu8)(unsafe.Pointer(p + 2)) = uint8(i >> int32(40) & 255)
	*(*Tu8)(unsafe.Pointer(p + 3)) = uint8(i >> int32(32) & 255)
	*(*Tu8)(unsafe.Pointer(p + 4)) = uint8(i >> int32(24) & 255)
	*(*Tu8)(unsafe.Pointer(p + 5)) = uint8(i >> int32(16) & 255)
	*(*Tu8)(unsafe.Pointer(p + 6)) = uint8(i >> int32(8) & 255)
	*(*Tu8)(unsafe.Pointer(p + 7)) = uint8(i >> int32(0) & 255)
	return int32(8)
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

func _SortByDimension(tls *libc.TLS, pRtree uintptr, aIdx uintptr, nIdx int32, iDim int32, aCell uintptr, aSpare uintptr) {
	var aLeft, aRight uintptr
	var iLeft, iRight, nLeft, nRight int32
	var xleft1, xleft2, xright1, xright2 TRtreeDValue
	var v1, v2, v3, v4 float64
	if nIdx > 1 {
		iLeft = 0
		iRight = 0
		nLeft = nIdx / 2
		nRight = nIdx - nLeft
		aLeft = aIdx
		aRight = aIdx + uintptr(nLeft)*4
		_SortByDimension(tls, pRtree, aLeft, nLeft, iDim, aCell, aSpare)
		_SortByDimension(tls, pRtree, aRight, nRight, iDim, aCell, aSpare)
		libc.Xmemcpy(tls, aSpare, aLeft, uint64(4)*uint64(nLeft))
		aLeft = aSpare
		for iLeft < nLeft || iRight < nRight {
			if int32((*TRtree)(unsafe.Pointer(pRtree)).FeCoordType) == RTREE_COORD_REAL32 {
				v1 = float64(*(*TRtreeValue)(unsafe.Pointer(aCell + uintptr(*(*int32)(unsafe.Pointer(aLeft + uintptr(iLeft)*4)))*48 + 8 + uintptr(iDim*2)*4)))
			} else {
				v1 = float64(*(*int32)(unsafe.Pointer(aCell + uintptr(*(*int32)(unsafe.Pointer(aLeft + uintptr(iLeft)*4)))*48 + 8 + uintptr(iDim*2)*4)))
			}
			xleft1 = v1
			if int32((*TRtree)(unsafe.Pointer(pRtree)).FeCoordType) == RTREE_COORD_REAL32 {
				v2 = float64(*(*TRtreeValue)(unsafe.Pointer(aCell + uintptr(*(*int32)(unsafe.Pointer(aLeft + uintptr(iLeft)*4)))*48 + 8 + uintptr(iDim*2+1)*4)))
			} else {
				v2 = float64(*(*int32)(unsafe.Pointer(aCell + uintptr(*(*int32)(unsafe.Pointer(aLeft + uintptr(iLeft)*4)))*48 + 8 + uintptr(iDim*2+1)*4)))
			}
			xleft2 = v2
			if int32((*TRtree)(unsafe.Pointer(pRtree)).FeCoordType) == RTREE_COORD_REAL32 {
				v3 = float64(*(*TRtreeValue)(unsafe.Pointer(aCell + uintptr(*(*int32)(unsafe.Pointer(aRight + uintptr(iRight)*4)))*48 + 8 + uintptr(iDim*2)*4)))
			} else {
				v3 = float64(*(*int32)(unsafe.Pointer(aCell + uintptr(*(*int32)(unsafe.Pointer(aRight + uintptr(iRight)*4)))*48 + 8 + uintptr(iDim*2)*4)))
			}
			xright1 = v3
			if int32((*TRtree)(unsafe.Pointer(pRtree)).FeCoordType) == RTREE_COORD_REAL32 {
				v4 = float64(*(*TRtreeValue)(unsafe.Pointer(aCell + uintptr(*(*int32)(unsafe.Pointer(aRight + uintptr(iRight)*4)))*48 + 8 + uintptr(iDim*2+1)*4)))
			} else {
				v4 = float64(*(*int32)(unsafe.Pointer(aCell + uintptr(*(*int32)(unsafe.Pointer(aRight + uintptr(iRight)*4)))*48 + 8 + uintptr(iDim*2+1)*4)))
			}
			xright2 = v4
			if iLeft != nLeft && (iRight == nRight || xleft1 < xright1 || xleft1 == xright1 && xleft2 < xright2) {
				*(*int32)(unsafe.Pointer(aIdx + uintptr(iLeft+iRight)*4)) = *(*int32)(unsafe.Pointer(aLeft + uintptr(iLeft)*4))
				iLeft = iLeft + 1
			} else {
				*(*int32)(unsafe.Pointer(aIdx + uintptr(iLeft+iRight)*4)) = *(*int32)(unsafe.Pointer(aRight + uintptr(iRight)*4))
				iRight = iRight + 1
			}
		}
	}
}

func _findCollSeqEntry(tls *libc.TLS, db uintptr, zName uintptr, create int32) (r uintptr) {
	var nName int32
	var pColl, pDel uintptr
	pColl = _sqlite3HashFind(tls, unsafe.Pointer(db+656), zName)
	if uintptr(0) == pColl && create != 0 {
		nName = _sqlite3Strlen30(tls, zName) + 1
		pColl = _sqlite3DbMallocZero(tls, db, uint64(uint64(120)+uint64(nName)))
		if pColl != 0 {
			pDel = uintptr(0)
			(*(*TCollSeq)(unsafe.Pointer(pColl))).FzName = pColl + 3*40
			(*(*TCollSeq)(unsafe.Pointer(pColl))).Fenc = uint8(SQLITE_UTF8)
			(*(*TCollSeq)(unsafe.Pointer(pColl + 1*40))).FzName = pColl + 3*40
			(*(*TCollSeq)(unsafe.Pointer(pColl + 1*40))).Fenc = uint8(SQLITE_UTF16LE)
			(*(*TCollSeq)(unsafe.Pointer(pColl + 2*40))).FzName = pColl + 3*40
			(*(*TCollSeq)(unsafe.Pointer(pColl + 2*40))).Fenc = uint8(SQLITE_UTF16BE)
			libc.Xmemcpy(tls, (*(*TCollSeq)(unsafe.Pointer(pColl))).FzName, zName, uint64(nName))
			pDel = _sqlite3HashInsert(tls, db+656, (*(*TCollSeq)(unsafe.Pointer(pColl))).FzName, pColl)
			if pDel != 0 {
				_sqlite3OomFault(tls, db)
				_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), pDel)
				pColl = uintptr(0)
			}
		}
	}
	return pColl
}

func _freeSpace(tls *libc.TLS, pPage uintptr, iStart int32, iSize int32) (r int32) {
	var data, pTmp, v2 uintptr
	var hdr Tu8
	var iEnd, iFreeBlk, iOrigSize, iPtr, iPtrEnd, nFrag, x, v1 int32
	nFrag = 0
	iOrigSize = iSize
	iEnd = iStart + iSize
	data = (*TMemPage)(unsafe.Pointer(pPage)).FaData
	hdr = (*TMemPage)(unsafe.Pointer(pPage)).FhdrOffset
	iPtr = int32(hdr) + 1
	if int32(*(*uint8)(unsafe.Pointer(data + uintptr(iPtr+1)))) == 0 && int32(*(*uint8)(unsafe.Pointer(data + uintptr(iPtr)))) == 0 {
		iFreeBlk = 0
	} else {
		for {
			v1 = int32(*(*uint8)(unsafe.Pointer(data + uintptr(iPtr))))<<int32(8) | int32(*(*uint8)(unsafe.Pointer(data + uintptr(iPtr) + 1)))
			iFreeBlk = v1
			if !(v1 < iStart) {
				break
			}
			if iFreeBlk <= iPtr {
				if iFreeBlk == 0 {
					break
				}
				return _sqlite3CorruptError(tls, int32(75121))
			}
			iPtr = iFreeBlk
		}
		if iFreeBlk > int32((*TBtShared)(unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FpBt)).FusableSize)-4 {
			return _sqlite3CorruptError(tls, int32(75126))
		}
		if iFreeBlk != 0 && iEnd+3 >= iFreeBlk {
			nFrag = iFreeBlk - iEnd
			if iEnd > iFreeBlk {
				return _sqlite3CorruptError(tls, int32(75138))
			}
			iEnd = iFreeBlk + (int32(*(*uint8)(unsafe.Pointer(data + uintptr(iFreeBlk+2))))<<8 | int32(*(*uint8)(unsafe.Pointer(data + uintptr(iFreeBlk+2) + 1))))
			if iEnd > int32((*TBtShared)(unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FpBt)).FusableSize) {
				return _sqlite3CorruptError(tls, int32(75141))
			}
			iSize = iEnd - iStart
			iFreeBlk = int32(*(*uint8)(unsafe.Pointer(data + uintptr(iFreeBlk))))<<8 | int32(*(*uint8)(unsafe.Pointer(data + uintptr(iFreeBlk) + 1)))
		}
		if iPtr > int32(hdr)+1 {
			iPtrEnd = iPtr + (int32(*(*uint8)(unsafe.Pointer(data + uintptr(iPtr+2))))<<8 | int32(*(*uint8)(unsafe.Pointer(data + uintptr(iPtr+2) + 1))))
			if iPtrEnd+3 >= iStart {
				if iPtrEnd > iStart {
					return _sqlite3CorruptError(tls, int32(75154))
				}
				nFrag = nFrag + (iStart - iPtrEnd)
				iSize = iEnd - iPtr
				iStart = iPtr
			}
		}
		if nFrag > int32(*(*uint8)(unsafe.Pointer(data + uintptr(int32(hdr)+7)))) {
			return _sqlite3CorruptError(tls, int32(75160))
		}
		v2 = data + uintptr(int32(hdr)+7)
		*(*uint8)(unsafe.Pointer(v2)) = uint8(int32(*(*uint8)(unsafe.Pointer(v2))) - int32(uint8(nFrag)))
	}
	pTmp = data + uintptr(int32(hdr)+5)
	x = int32(*(*Tu8)(unsafe.Pointer(pTmp)))<<8 | int32(*(*Tu8)(unsafe.Pointer(pTmp + 1)))
	if int32((*TBtShared)(unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FpBt)).FbtsFlags)&12 != 0 {
		libc.Xmemset(tls, data+uintptr(iStart), 0, uint64(iSize))
	}
	if iStart <= x {
		if iStart < x {
			return _sqlite3CorruptError(tls, int32(75174))
		}
		if iPtr != int32(hdr)+1 {
			return _sqlite3CorruptError(tls, int32(75175))
		}
		*(*uint8)(unsafe.Pointer(data + uintptr(int32(hdr)+1))) = uint8(iFreeBlk >> int32(8))
		*(*uint8)(unsafe.Pointer(data + uintptr(int32(hdr)+1) + 1)) = uint8(iFreeBlk)
		*(*uint8)(unsafe.Pointer(data + uintptr(int32(hdr)+5))) = uint8(iEnd >> int32(8))
		*(*uint8)(unsafe.Pointer(data + uintptr(int32(hdr)+5) + 1)) = uint8(iEnd)
	} else {
		*(*uint8)(unsafe.Pointer(data + uintptr(iPtr))) = uint8(iStart >> int32(8))
		*(*uint8)(unsafe.Pointer(data + uintptr(iPtr) + 1)) = uint8(iStart)
		*(*uint8)(unsafe.Pointer(data + uintptr(iStart))) = uint8(iFreeBlk >> int32(8))
		*(*uint8)(unsafe.Pointer(data + uintptr(iStart) + 1)) = uint8(iFreeBlk)
		*(*uint8)(unsafe.Pointer(data + uintptr(iStart+2))) = uint8(int32(uint16(iSize)) >> int32(8))
		*(*uint8)(unsafe.Pointer(data + uintptr(iStart+2) + 1)) = uint8(uint16(iSize))
	}
	*(*int32)(unsafe.Pointer(pPage + 20)) += iOrigSize
	return SQLITE_OK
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

func _fts5UnicodeAddExceptions(tls *libc.TLS, p uintptr, z uintptr, bTokenChars int32) (r int32) {
	var aNew, zCsr, zTerm, v1 uintptr
	var bToken, i, n, nNew, rc int32
	var iCode Tu32
	rc = SQLITE_OK
	n = int32(libc.Xstrlen(tls, z))
	if n > 0 {
		aNew = Xsqlite3_realloc64(tls, (*TUnicode61Tokenizer)(unsafe.Pointer(p)).FaiException, uint64(uint64(n+(*TUnicode61Tokenizer)(unsafe.Pointer(p)).FnException)*4))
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

func _geopolyBBox(tls *libc.TLS, context uintptr, pPoly uintptr, aCoord uintptr, pRc unsafe.Pointer) (r1 uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var mnX, mnY, mxX, mxY, v3 float32
	var p, pOut uintptr
	var r float64
	var _ int32
	pOut = uintptr(0)
	if pPoly == 0 && aCoord != 0 {
		p = uintptr(0)
		mnX = *(*TRtreeValue)(unsafe.Pointer(aCoord))
		mxX = *(*TRtreeValue)(unsafe.Pointer(aCoord + 1*4))
		mnY = *(*TRtreeValue)(unsafe.Pointer(aCoord + 2*4))
		mxY = *(*TRtreeValue)(unsafe.Pointer(aCoord + 3*4))
		goto geopolyBboxFill
	} else {
		p = _geopolyFuncParam(tls, context, pPoly, pRc)
	}
	if !(p != 0) {
		goto _1
	}
	v3 = *(*TGeoCoord)(unsafe.Pointer(p + 8 + uintptr(0)))
	mxX = v3
	mnX = v3
	v3 = *(*TGeoCoord)(unsafe.Pointer(p + 8 + uintptr(4)))
	mxY = v3
	mnY = v3
	*(*int32)(unsafe.Pointer(bp)) = int32(1)
	for {
		if !(*(*int32)(unsafe.Pointer(bp)) < (*TGeoPoly)(unsafe.Pointer(p)).FnVertex) {
			break
		}
		r = float64(*(*TGeoCoord)(unsafe.Pointer(p + 8 + uintptr(*(*int32)(unsafe.Pointer(bp))*2)*4)))
		if r < float64(mnX) {
			mnX = float32(r)
		} else {
			if r > float64(mxX) {
				mxX = float32(r)
			}
		}
		r = float64(*(*TGeoCoord)(unsafe.Pointer(p + 8 + uintptr(*(*int32)(unsafe.Pointer(bp))*2+1)*4)))
		if r < float64(mnY) {
			mnY = float32(r)
		} else {
			if r > float64(mxY) {
				mxY = float32(r)
			}
		}
		goto _5
	_5:
		;
		*(*int32)(unsafe.Pointer(bp)) = *(*int32)(unsafe.Pointer(bp)) + 1
	}
	if pRc != nil {
		*(*int32)(pRc) = SQLITE_OK
	}
	if !(aCoord == 0) {
		goto _6
	}
	goto geopolyBboxFill
geopolyBboxFill:
	;
	pOut = Xsqlite3_realloc64(tls, p, uint64(40))
	if pOut == 0 {
		Xsqlite3_free(tls, p)
		if context != 0 {
			Xsqlite3_result_error_nomem(tls, context)
		}
		if pRc != nil {
			*(*int32)(pRc) = int32(SQLITE_NOMEM)
		}
		return uintptr(0)
	}
	(*TGeoPoly)(unsafe.Pointer(pOut)).FnVertex = int32(4)
	*(*int32)(unsafe.Pointer(bp)) = int32(1)
	*(*uint8)(unsafe.Pointer(pOut + 4)) = *(*uint8)(unsafe.Pointer(bp))
	*(*uint8)(unsafe.Pointer(pOut + 4 + 1)) = uint8(0)
	*(*uint8)(unsafe.Pointer(pOut + 4 + 2)) = uint8(0)
	*(*uint8)(unsafe.Pointer(pOut + 4 + 3)) = uint8(4)
	*(*TGeoCoord)(unsafe.Pointer(pOut + 8 + uintptr(0))) = mnX
	*(*TGeoCoord)(unsafe.Pointer(pOut + 8 + uintptr(4))) = mnY
	*(*TGeoCoord)(unsafe.Pointer(pOut + 8 + uintptr(8))) = mxX
	*(*TGeoCoord)(unsafe.Pointer(pOut + 8 + uintptr(12))) = mnY
	*(*TGeoCoord)(unsafe.Pointer(pOut + 8 + uintptr(16))) = mxX
	*(*TGeoCoord)(unsafe.Pointer(pOut + 8 + uintptr(20))) = mxY
	*(*TGeoCoord)(unsafe.Pointer(pOut + 8 + uintptr(24))) = mnX
	*(*TGeoCoord)(unsafe.Pointer(pOut + 8 + uintptr(28))) = mxY
	goto _7
_6:
	;
	Xsqlite3_free(tls, p)
	*(*TRtreeValue)(unsafe.Pointer(aCoord)) = mnX
	*(*TRtreeValue)(unsafe.Pointer(aCoord + 1*4)) = mxX
	*(*TRtreeValue)(unsafe.Pointer(aCoord + 2*4)) = mnY
	*(*TRtreeValue)(unsafe.Pointer(aCoord + 3*4)) = mxY
_7:
	;
	goto _2
_1:
	;
	if aCoord != 0 {
		libc.Xmemset(tls, aCoord, 0, uint64(16))
	}
_2:
	;
	return pOut
}

func _geopolyFilter(tls *libc.TLS, pVtabCursor uintptr, idxNum int32, idxStr uintptr, argc int32, argv uintptr) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var iCell, rc int32
	var iNode, iRowid Ti64
	var p, p1, pCsr, pLeaf, pNew, pRoot, pRtree, v1 uintptr
	var _ [4]TRtreeCoord
	pRtree = (*Tsqlite3_vtab_cursor)(unsafe.Pointer(pVtabCursor)).FpVtab
	pCsr = pVtabCursor
	pRoot = uintptr(0)
	rc = SQLITE_OK
	iCell = 0
	_ = idxStr
	_rtreeReference(tls, pRtree)
	_resetCursor(tls, pCsr)
	(*TRtreeCursor)(unsafe.Pointer(pCsr)).FiStrategy = idxNum
	if idxNum == 1 {
		iRowid = Xsqlite3_value_int64(tls, *(*uintptr)(unsafe.Pointer(argv)))
		iNode = 0
		rc = _findLeafNode(tls, pRtree, iRowid, unsafe.Pointer(&pLeaf), unsafe.Pointer(&iNode))
		if rc == SQLITE_OK && pLeaf != 0 {
			p = _rtreeSearchPointNew(tls, pCsr, float64(0), uint8(0))
			*(*uintptr)(unsafe.Pointer(pCsr + 88)) = pLeaf
			(*TRtreeSearchPoint)(unsafe.Pointer(p)).Fid = iNode
			(*TRtreeSearchPoint)(unsafe.Pointer(p)).FeWithin = uint8(PARTLY_WITHIN)
			rc = _nodeRowidIndex(tls, pRtree, pLeaf, iRowid, unsafe.Pointer(&iCell))
			(*TRtreeSearchPoint)(unsafe.Pointer(p)).FiCell = uint8(iCell)
		} else {
			(*TRtreeCursor)(unsafe.Pointer(pCsr)).FatEOF = uint8(1)
		}
	} else {
		rc = _nodeAcquire(tls, pRtree, int64(1), uintptr(0), unsafe.Pointer(&pRoot))
		if rc == SQLITE_OK && idxNum <= 3 {
			_geopolyBBox(tls, uintptr(0), *(*uintptr)(unsafe.Pointer(argv)), bp, unsafe.Pointer(&rc))
			if rc != 0 {
				goto geopoly_filter_end
			}
			v1 = Xsqlite3_malloc(tls, int32(96))
			p1 = v1
			(*TRtreeCursor)(unsafe.Pointer(pCsr)).FaConstraint = v1
			(*TRtreeCursor)(unsafe.Pointer(pCsr)).FnConstraint = int32(4)
			if p1 == 0 {
				rc = int32(SQLITE_NOMEM)
			} else {
				libc.Xmemset(tls, (*TRtreeCursor)(unsafe.Pointer(pCsr)).FaConstraint, 0, uint64(96))
				libc.Xmemset(tls, pCsr+128, 0, uint64(4)*uint64((*TRtree)(unsafe.Pointer(pRtree)).FiDepth+int32(1)))
				if idxNum == 2 {
					(*TRtreeConstraint)(unsafe.Pointer(p1)).Fop = int32('B')
					(*TRtreeConstraint)(unsafe.Pointer(p1)).FiCoord = 0
					*(*TRtreeDValue)(unsafe.Pointer(p1 + 8)) = float64(*(*TRtreeValue)(unsafe.Pointer(bp + 1*4)))
					p1 += 24
					(*TRtreeConstraint)(unsafe.Pointer(p1)).Fop = int32('D')
					(*TRtreeConstraint)(unsafe.Pointer(p1)).FiCoord = int32(1)
					*(*TRtreeDValue)(unsafe.Pointer(p1 + 8)) = float64(*(*TRtreeValue)(unsafe.Pointer(bp)))
					p1 += 24
					(*TRtreeConstraint)(unsafe.Pointer(p1)).Fop = int32('B')
					(*TRtreeConstraint)(unsafe.Pointer(p1)).FiCoord = int32(2)
					*(*TRtreeDValue)(unsafe.Pointer(p1 + 8)) = float64(*(*TRtreeValue)(unsafe.Pointer(bp + 3*4)))
					p1 += 24
					(*TRtreeConstraint)(unsafe.Pointer(p1)).Fop = int32('D')
					(*TRtreeConstraint)(unsafe.Pointer(p1)).FiCoord = int32(3)
					*(*TRtreeDValue)(unsafe.Pointer(p1 + 8)) = float64(*(*TRtreeValue)(unsafe.Pointer(bp + 2*4)))
				} else {
					(*TRtreeConstraint)(unsafe.Pointer(p1)).Fop = int32('D')
					(*TRtreeConstraint)(unsafe.Pointer(p1)).FiCoord = 0
					*(*TRtreeDValue)(unsafe.Pointer(p1 + 8)) = float64(*(*TRtreeValue)(unsafe.Pointer(bp)))
					p1 += 24
					(*TRtreeConstraint)(unsafe.Pointer(p1)).Fop = int32('B')
					(*TRtreeConstraint)(unsafe.Pointer(p1)).FiCoord = int32(1)
					*(*TRtreeDValue)(unsafe.Pointer(p1 + 8)) = float64(*(*TRtreeValue)(unsafe.Pointer(bp + 1*4)))
					p1 += 24
					(*TRtreeConstraint)(unsafe.Pointer(p1)).Fop = int32('D')
					(*TRtreeConstraint)(unsafe.Pointer(p1)).FiCoord = int32(2)
					*(*TRtreeDValue)(unsafe.Pointer(p1 + 8)) = float64(*(*TRtreeValue)(unsafe.Pointer(bp + 2*4)))
					p1 += 24
					(*TRtreeConstraint)(unsafe.Pointer(p1)).Fop = int32('B')
					(*TRtreeConstraint)(unsafe.Pointer(p1)).FiCoord = int32(3)
					*(*TRtreeDValue)(unsafe.Pointer(p1 + 8)) = float64(*(*TRtreeValue)(unsafe.Pointer(bp + 3*4)))
				}
			}
		}
		if rc == SQLITE_OK {
			pNew = _rtreeSearchPointNew(tls, pCsr, float64(0), uint8((*TRtree)(unsafe.Pointer(pRtree)).FiDepth+int32(1)))
			if pNew == 0 {
				rc = int32(SQLITE_NOMEM)
				goto geopoly_filter_end
			}
			(*TRtreeSearchPoint)(unsafe.Pointer(pNew)).Fid = int64(1)
			(*TRtreeSearchPoint)(unsafe.Pointer(pNew)).FiCell = uint8(0)
			(*TRtreeSearchPoint)(unsafe.Pointer(pNew)).FeWithin = uint8(PARTLY_WITHIN)
			*(*uintptr)(unsafe.Pointer(pCsr + 88)) = pRoot
			pRoot = uintptr(0)
			rc = _rtreeStepToLeaf(tls, pCsr)
		}
	}
	goto geopoly_filter_end
geopoly_filter_end:
	;
	_nodeRelease(tls, pRtree, pRoot)
	_rtreeRelease(tls, pRtree)
	return rc
}

func _geopolyFuncParam(tls *libc.TLS, pCtx uintptr, pVal uintptr, pRc unsafe.Pointer) (r uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var a, p, zJson, v4 uintptr
	var ii, nByte, nVertex, v1 int32
	var v2 bool
	var _ int32
	p = uintptr(0)
	if v2 = Xsqlite3_value_type(tls, pVal) == 4; v2 {
		v1 = Xsqlite3_value_bytes(tls, pVal)
		nByte = v1
	}
	if v2 && v1 >= int32(28) {
		a = Xsqlite3_value_blob(tls, pVal)
		if a == 0 {
			if pCtx != 0 {
				Xsqlite3_result_error_nomem(tls, pCtx)
			}
			return uintptr(0)
		}
		nVertex = int32(*(*uint8)(unsafe.Pointer(a + 1)))<<16 + int32(*(*uint8)(unsafe.Pointer(a + 2)))<<8 + int32(*(*uint8)(unsafe.Pointer(a + 3)))
		if (int32(*(*uint8)(unsafe.Pointer(a))) == 0 || int32(*(*uint8)(unsafe.Pointer(a))) == 1) && uint64(nVertex*2)*4+4 == uint64(uint32(nByte)) {
			p = Xsqlite3_malloc64(tls, uint64(uint64(40)+uint64((nVertex-1)*2)*4))
			if p == 0 {
				if pRc != nil {
					*(*int32)(pRc) = int32(SQLITE_NOMEM)
				}
				if pCtx != 0 {
					Xsqlite3_result_error_nomem(tls, pCtx)
				}
			} else {
				*(*int32)(unsafe.Pointer(bp)) = int32(1)
				(*TGeoPoly)(unsafe.Pointer(p)).FnVertex = nVertex
				libc.Xmemcpy(tls, p+4, a, uint64(nByte))
				if int32(*(*uint8)(unsafe.Pointer(a))) != int32(*(*uint8)(unsafe.Pointer(bp))) {
					ii = 0
					for {
						if !(ii < nVertex) {
							break
						}
						_geopolySwab32(tls, p+8+uintptr(ii*2)*4)
						_geopolySwab32(tls, p+8+uintptr(ii*2+1)*4)
						goto _3
					_3:
						;
						ii = ii + 1
					}
					v4 = p + 4
					*(*uint8)(unsafe.Pointer(v4)) = uint8(int32(*(*uint8)(unsafe.Pointer(v4))) ^ int32(1))
				}
			}
		}
		if pRc != nil {
			*(*int32)(pRc) = SQLITE_OK
		}
		return p
	} else {
		if Xsqlite3_value_type(tls, pVal) == 3 {
			zJson = Xsqlite3_value_text(tls, pVal)
			if zJson == 0 {
				if pRc != nil {
					*(*int32)(pRc) = int32(SQLITE_NOMEM)
				}
				return uintptr(0)
			}
			return _geopolyParseJson(tls, zJson, pRc)
		} else {
			if pRc != nil {
				*(*int32)(pRc) = int32(SQLITE_ERROR)
			}
			return uintptr(0)
		}
	}
	return r
}

func _nodeDeleteCell(tls *libc.TLS, pRtree uintptr, pNode uintptr, iCell int32) {
	var nByte int32
	var pDst, pSrc uintptr
	pDst = (*TRtreeNode)(unsafe.Pointer(pNode)).FzData + uintptr(int32(4)+int32((*TRtree)(unsafe.Pointer(pRtree)).FnBytesPerCell)*iCell)
	pSrc = pDst + uintptr((*TRtree)(unsafe.Pointer(pRtree)).FnBytesPerCell)
	nByte = (_readInt16(tls, (*TRtreeNode)(unsafe.Pointer(pNode)).FzData+2) - iCell - 1) * int32((*TRtree)(unsafe.Pointer(pRtree)).FnBytesPerCell)
	libc.Xmemmove(tls, pDst, pSrc, uint64(nByte))
	_writeInt16(tls, (*TRtreeNode)(unsafe.Pointer(pNode)).FzData+2, _readInt16(tls, (*TRtreeNode)(unsafe.Pointer(pNode)).FzData+2)-1)
	(*TRtreeNode)(unsafe.Pointer(pNode)).FisDirty = int32(1)
}

func _nodeNew(tls *libc.TLS, pRtree uintptr, pParent uintptr) (r uintptr) {
	var pNode uintptr
	pNode = Xsqlite3_malloc64(tls, uint64(uint64(40)+uint64((*TRtree)(unsafe.Pointer(pRtree)).FiNodeSize)))
	if pNode != 0 {
		libc.Xmemset(tls, pNode, 0, uint64(40)+uint64((*TRtree)(unsafe.Pointer(pRtree)).FiNodeSize))
		(*TRtreeNode)(unsafe.Pointer(pNode)).FzData = pNode + 1*40
		(*TRtreeNode)(unsafe.Pointer(pNode)).FnRef = int32(1)
		(*TRtree)(unsafe.Pointer(pRtree)).FnNodeRef = (*TRtree)(unsafe.Pointer(pRtree)).FnNodeRef + 1
		(*TRtreeNode)(unsafe.Pointer(pNode)).FpParent = pParent
		(*TRtreeNode)(unsafe.Pointer(pNode)).FisDirty = int32(1)
		_nodeReference(tls, pParent)
	}
	return pNode
}

func _nodeZero(tls *libc.TLS, pRtree uintptr, p uintptr) {
	libc.Xmemset(tls, (*TRtreeNode)(unsafe.Pointer(p)).FzData+2, 0, uint64((*TRtree)(unsafe.Pointer(pRtree)).FiNodeSize-2))
	(*TRtreeNode)(unsafe.Pointer(p)).FisDirty = int32(1)
}

func _propagateConstants(tls *libc.TLS, pParse uintptr, p uintptr) (r int32) {
	bp := tls.Alloc(96)
	defer tls.Free(96)
	var nChng int32
	var _ TWalker
	var _ TWhereConst
	nChng = 0
	(*(*TWhereConst)(unsafe.Pointer(bp))).FpParse = pParse
	(*(*TWhereConst)(unsafe.Pointer(bp))).FpOomFault = (*TParse)(unsafe.Pointer(pParse)).Fdb + 103
	for cond := true; cond; cond = (*(*TWhereConst)(unsafe.Pointer(bp))).FnChng != 0 {
		(*(*TWhereConst)(unsafe.Pointer(bp))).FnConst = 0
		(*(*TWhereConst)(unsafe.Pointer(bp))).FnChng = 0
		(*(*TWhereConst)(unsafe.Pointer(bp))).FapExpr = uintptr(0)
		(*(*TWhereConst)(unsafe.Pointer(bp))).FbHasAffBlob = 0
		if (*TSelect)(unsafe.Pointer(p)).FpSrc != 0 && (*TSrcList)(unsafe.Pointer((*TSelect)(unsafe.Pointer(p)).FpSrc)).FnSrc > 0 && int32((*(*TSrcItem)(unsafe.Pointer((*TSelect)(unsafe.Pointer(p)).FpSrc + 8))).Ffg.Fjointype)&64 != 0 {
			(*(*TWhereConst)(unsafe.Pointer(bp))).FmExcludeOn = uint32(3)
		} else {
			(*(*TWhereConst)(unsafe.Pointer(bp))).FmExcludeOn = uint32(EP_OuterON)
		}
		_findConstInWhere(tls, unsafe.Pointer(bp), (*TSelect)(unsafe.Pointer(p)).FpWhere)
		if (*(*TWhereConst)(unsafe.Pointer(bp))).FnConst != 0 {
			*(*[48]byte)(unsafe.Pointer(bp + 40)) = [48]byte{}
			(*(*TWalker)(unsafe.Pointer(bp + 40))).FpParse = pParse
			(*(*TWalker)(unsafe.Pointer(bp + 40))).FxExprCallback = __ccgo_fp(_propagateConstantExprRewrite)
			(*(*TWalker)(unsafe.Pointer(bp + 40))).FxSelectCallback = __ccgo_fp(callback_sqlite3SelectWalkNoop())
			(*(*TWalker)(unsafe.Pointer(bp + 40))).FxSelectCallback2 = uintptr(0)
			(*(*TWalker)(unsafe.Pointer(bp + 40))).FwalkerDepth = 0
			*(*uintptr)(unsafe.Add(unsafe.Pointer(&(*(*TWalker)(unsafe.Pointer(bp + 40))).Fu), 0)) = bp
			_sqlite3WalkExpr(tls, bp+40, (*TSelect)(unsafe.Pointer(p)).FpWhere)
			_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer((*TParse)(unsafe.Pointer((*(*TWhereConst)(unsafe.Pointer(bp))).FpParse)).Fdb), (*(*TWhereConst)(unsafe.Pointer(bp))).FapExpr)
			nChng = nChng + (*(*TWhereConst)(unsafe.Pointer(bp))).FnChng
		}
	}
	return nChng
}

func _rtreeUpdate(tls *libc.TLS, pVtab uintptr, nData int32, aData uintptr, pRowid uintptr) (r int32) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var bHaveRowid, ii, jj, nn, rc, rc2, steprc int32
	var pLeaf, pRtree, pUp uintptr
	var _ TRtreeCell
	pRtree = pVtab
	rc = SQLITE_OK
	bHaveRowid = 0
	if (*TRtree)(unsafe.Pointer(pRtree)).FnNodeRef != 0 {
		return int32(518)
	}
	_rtreeReference(tls, pRtree)
	*(*[48]byte)(unsafe.Pointer(bp)) = [48]byte{}
	if nData > 1 {
		nn = nData - 4
		if nn > int32((*TRtree)(unsafe.Pointer(pRtree)).FnDim2) {
			nn = int32((*TRtree)(unsafe.Pointer(pRtree)).FnDim2)
		}
		if int32((*TRtree)(unsafe.Pointer(pRtree)).FeCoordType) == RTREE_COORD_REAL32 {
			ii = 0
			for {
				if !(ii < nn) {
					break
				}
				*(*TRtreeValue)(unsafe.Pointer(bp + 8 + uintptr(ii)*4)) = _rtreeValueDown(tls, *(*uintptr)(unsafe.Pointer(aData + uintptr(ii+3)*8)))
				*(*TRtreeValue)(unsafe.Pointer(bp + 8 + uintptr(ii+1)*4)) = _rtreeValueUp(tls, *(*uintptr)(unsafe.Pointer(aData + uintptr(ii+4)*8)))
				if *(*TRtreeValue)(unsafe.Pointer(bp + 8 + uintptr(ii)*4)) > *(*TRtreeValue)(unsafe.Pointer(bp + 8 + uintptr(ii+1)*4)) {
					rc = _rtreeConstraintError(tls, pRtree, ii+1)
					goto constraint
				}
				goto _1
			_1:
				;
				ii = ii + 2
			}
		} else {
			ii = 0
			for {
				if !(ii < nn) {
					break
				}
				*(*int32)(unsafe.Pointer(bp + 8 + uintptr(ii)*4)) = _rtreeValueInt32(tls, *(*uintptr)(unsafe.Pointer(aData + uintptr(ii+3)*8)))
				*(*int32)(unsafe.Pointer(bp + 8 + uintptr(ii+1)*4)) = _rtreeValueInt32(tls, *(*uintptr)(unsafe.Pointer(aData + uintptr(ii+4)*8)))
				if *(*int32)(unsafe.Pointer(bp + 8 + uintptr(ii)*4)) > *(*int32)(unsafe.Pointer(bp + 8 + uintptr(ii+1)*4)) {
					rc = _rtreeConstraintError(tls, pRtree, ii+1)
					goto constraint
				}
				goto _2
			_2:
				;
				ii = ii + 2
			}
		}
		if Xsqlite3_value_type(tls, *(*uintptr)(unsafe.Pointer(aData + 2*8))) != 5 {
			(*(*TRtreeCell)(unsafe.Pointer(bp))).FiRowid = Xsqlite3_value_int64(tls, *(*uintptr)(unsafe.Pointer(aData + 2*8)))
			if Xsqlite3_value_type(tls, *(*uintptr)(unsafe.Pointer(aData))) == 5 || Xsqlite3_value_int64(tls, *(*uintptr)(unsafe.Pointer(aData))) != (*(*TRtreeCell)(unsafe.Pointer(bp))).FiRowid {
				Xsqlite3_bind_int64(tls, (*TRtree)(unsafe.Pointer(pRtree)).FpReadRowid, int32(1), (*(*TRtreeCell)(unsafe.Pointer(bp))).FiRowid)
				steprc = Xsqlite3_step(tls, (*TRtree)(unsafe.Pointer(pRtree)).FpReadRowid)
				rc = Xsqlite3_reset(tls, (*TRtree)(unsafe.Pointer(pRtree)).FpReadRowid)
				if int32(SQLITE_ROW) == steprc {
					if Xsqlite3_vtab_on_conflict(tls, (*TRtree)(unsafe.Pointer(pRtree)).Fdb) == 5 {
						rc = _rtreeDeleteRowid(tls, pRtree, (*(*TRtreeCell)(unsafe.Pointer(bp))).FiRowid)
					} else {
						rc = _rtreeConstraintError(tls, pRtree, 0)
						goto constraint
					}
				}
			}
			bHaveRowid = int32(1)
		}
	}
	if Xsqlite3_value_type(tls, *(*uintptr)(unsafe.Pointer(aData))) != 5 {
		rc = _rtreeDeleteRowid(tls, pRtree, Xsqlite3_value_int64(tls, *(*uintptr)(unsafe.Pointer(aData))))
	}
	if rc == SQLITE_OK && nData > 1 {
		pLeaf = uintptr(0)
		if bHaveRowid == 0 {
			rc = _rtreeNewRowid(tls, pRtree, unsafe.Pointer(bp))
		}
		*(*Tsqlite_int64)(unsafe.Pointer(pRowid)) = (*(*TRtreeCell)(unsafe.Pointer(bp))).FiRowid
		if rc == SQLITE_OK {
			rc = _ChooseLeaf(tls, pRtree, unsafe.Pointer(bp), 0, unsafe.Pointer(&pLeaf))
		}
		if rc == SQLITE_OK {
			rc = _rtreeInsertCell(tls, pRtree, pLeaf, bp, 0)
			rc2 = _nodeRelease(tls, pRtree, pLeaf)
			if rc == SQLITE_OK {
				rc = rc2
			}
		}
		if rc == SQLITE_OK && (*TRtree)(unsafe.Pointer(pRtree)).FnAux != 0 {
			pUp = (*TRtree)(unsafe.Pointer(pRtree)).FpWriteAux
			Xsqlite3_bind_int64(tls, pUp, int32(1), *(*Tsqlite_int64)(unsafe.Pointer(pRowid)))
			jj = 0
			for {
				if !(jj < int32((*TRtree)(unsafe.Pointer(pRtree)).FnAux)) {
					break
				}
				Xsqlite3_bind_value(tls, pUp, jj+2, *(*uintptr)(unsafe.Pointer(aData + uintptr(int32((*TRtree)(unsafe.Pointer(pRtree)).FnDim2)+3+jj)*8)))
				goto _3
			_3:
				;
				jj = jj + 1
			}
			Xsqlite3_step(tls, pUp)
			rc = Xsqlite3_reset(tls, pUp)
		}
	}
	goto constraint
constraint:
	;
	_rtreeRelease(tls, pRtree)
	return rc
}

func _sqlite3ExprCanReturnSubtype(tls *libc.TLS, pParse uintptr, pExpr uintptr) (r int32) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var _ TWalker
	*(*[48]byte)(unsafe.Pointer(bp)) = [48]byte{}
	(*(*TWalker)(unsafe.Pointer(bp))).FpParse = pParse
	(*(*TWalker)(unsafe.Pointer(bp))).FxExprCallback = __ccgo_fp(_exprNodeCanReturnSubtype)
	_sqlite3WalkExpr(tls, bp, pExpr)
	return int32((*(*TWalker)(unsafe.Pointer(bp))).FeCode)
}

func _sqlite3Fts5ExprClearPoslists(tls *libc.TLS, pExpr uintptr, bLive int32) (r uintptr) {
	var i int32
	var pBuf, pNode, pRet uintptr
	pRet = Xsqlite3_malloc64(tls, uint64(uint64(16)*uint64((*TFts5Expr)(unsafe.Pointer(pExpr)).FnPhrase)))
	if pRet != 0 {
		libc.Xmemset(tls, pRet, 0, uint64(16)*uint64((*TFts5Expr)(unsafe.Pointer(pExpr)).FnPhrase))
		i = 0
		for {
			if !(i < (*TFts5Expr)(unsafe.Pointer(pExpr)).FnPhrase) {
				break
			}
			pBuf = *(*uintptr)(unsafe.Pointer((*TFts5Expr)(unsafe.Pointer(pExpr)).FapExprPhrase + uintptr(i)*8)) + 8
			pNode = (*TFts5ExprPhrase)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer((*TFts5Expr)(unsafe.Pointer(pExpr)).FapExprPhrase + uintptr(i)*8)))).FpNode
			if bLive != 0 && ((*TFts5Buffer)(unsafe.Pointer(pBuf)).Fn == 0 || (*TFts5ExprNode)(unsafe.Pointer(pNode)).FiRowid != (*TFts5ExprNode)(unsafe.Pointer((*TFts5Expr)(unsafe.Pointer(pExpr)).FpRoot)).FiRowid || (*TFts5ExprNode)(unsafe.Pointer(pNode)).FbEof != 0) {
				(*(*TFts5PoslistPopulator)(unsafe.Pointer(pRet + uintptr(i)*16))).FbMiss = int32(1)
			} else {
				(*TFts5Buffer)(unsafe.Pointer(pBuf)).Fn = 0
			}
			goto _1
		_1:
			;
			i = i + 1
		}
	}
	return pRet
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

func _sqlite3SchemaClear(tls *libc.TLS, p uintptr) {
	bp := tls.Alloc(928)
	defer tls.Free(928)
	var pElem, pSchema, pTab, v3 uintptr
	var _ THash
	var _ THash
	var _ Tsqlite3
	pSchema = p
	*(*[872]byte)(unsafe.Pointer(bp + 48)) = [872]byte{}
	*(*THash)(unsafe.Pointer(bp)) = (*TSchema)(unsafe.Pointer(pSchema)).FtblHash
	*(*THash)(unsafe.Pointer(bp + 24)) = (*TSchema)(unsafe.Pointer(pSchema)).FtrigHash
	_sqlite3HashInit(tls, unsafe.Pointer(pSchema+56))
	_sqlite3HashClear(tls, unsafe.Pointer(pSchema+32))
	pElem = (*THash)(unsafe.Pointer(bp + 24)).Ffirst
	for {
		if !(pElem != 0) {
			break
		}
		_sqlite3DeleteTrigger(tls, unsafe.Pointer(bp+48), (*THashElem)(unsafe.Pointer(pElem)).Fdata)
		goto _1
	_1:
		;
		pElem = (*THashElem)(unsafe.Pointer(pElem)).Fnext
	}
	_sqlite3HashClear(tls, unsafe.Pointer(bp+24))
	_sqlite3HashInit(tls, unsafe.Pointer(pSchema+8))
	pElem = (*THash)(unsafe.Pointer(bp)).Ffirst
	for {
		if !(pElem != 0) {
			break
		}
		pTab = (*THashElem)(unsafe.Pointer(pElem)).Fdata
		_sqlite3DeleteTable(tls, unsafe.Pointer(bp+48), pTab)
		goto _2
	_2:
		;
		pElem = (*THashElem)(unsafe.Pointer(pElem)).Fnext
	}
	_sqlite3HashClear(tls, unsafe.Pointer(bp))
	_sqlite3HashClear(tls, unsafe.Pointer(pSchema+80))
	(*TSchema)(unsafe.Pointer(pSchema)).FpSeqTab = uintptr(0)
	if int32((*TSchema)(unsafe.Pointer(pSchema)).FschemaFlags)&1 != 0 {
		(*TSchema)(unsafe.Pointer(pSchema)).FiGeneration = (*TSchema)(unsafe.Pointer(pSchema)).FiGeneration + 1
	}
	v3 = pSchema + 114
	*(*Tu16)(unsafe.Pointer(v3)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v3))) & int32(-10))
}

func _whereLoopResize(tls *libc.TLS, db uintptr, p uintptr, n int32) (r int32) {
	var paNew uintptr
	if int32((*TWhereLoop)(unsafe.Pointer(p)).FnLSlot) >= n {
		return SQLITE_OK
	}
	n = (n + 7) & int32(-8)
	paNew = _sqlite3DbMallocRawNN(tls, db, uint64(uint64(8)*uint64(n)))
	if paNew == 0 {
		return int32(SQLITE_NOMEM)
	}
	libc.Xmemcpy(tls, paNew, (*TWhereLoop)(unsafe.Pointer(p)).FaLTerm, uint64(8)*uint64((*TWhereLoop)(unsafe.Pointer(p)).FnLSlot))
	if (*TWhereLoop)(unsafe.Pointer(p)).FaLTerm != p+80 {
		_sqlite3DbFreeNN(tls, unsafe.Pointer(db), (*TWhereLoop)(unsafe.Pointer(p)).FaLTerm)
	}
	(*TWhereLoop)(unsafe.Pointer(p)).FaLTerm = paNew
	(*TWhereLoop)(unsafe.Pointer(p)).FnLSlot = uint16(n)
	return SQLITE_OK
}

func Xsqlite3_bind_pointer(tls *libc.TLS, pStmt uintptr, i int32, pPtr uintptr, zPTtype uintptr, __ccgo_fp_xDestructor uintptr) (r int32) {
	var p uintptr
	var rc int32
	p = pStmt
	rc = _vdbeUnbind(tls, p, uint32(i-int32(1)))
	if rc == SQLITE_OK {
		_sqlite3VdbeMemSetPointer(tls, (*TVdbe)(unsafe.Pointer(p)).FaVar+uintptr(i-1)*56, pPtr, zPTtype, __ccgo_fp_xDestructor)
		Xsqlite3_mutex_leave(tls, (*Tsqlite3)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).Fdb)).Fmutex)
	} else {
		if __ccgo_fp_xDestructor != 0 {
			(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{__ccgo_fp_xDestructor})))(tls, pPtr)
		}
	}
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

func _exprIsCoveredByIndex(tls *libc.TLS, pExpr uintptr, pIdx uintptr, iTabCur int32) (r int32) {
	var i int32
	i = 0
	for {
		if !(i < int32((*TIndex)(unsafe.Pointer(pIdx)).FnColumn)) {
			break
		}
		if int32(*(*Ti16)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FaiColumn + uintptr(i)*2))) == -int32(2) && _sqlite3ExprCompare(tls, uintptr(0), pExpr, (*(*TExprList_item)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FaColExpr + 8 + uintptr(i)*32))).FpExpr, iTabCur) == 0 {
			return int32(1)
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	return 0
}

func _exprNodeCanReturnSubtype(tls *libc.TLS, pWalker uintptr, pExpr uintptr) (r int32) {
	var db, pDef uintptr
	var n, v1 int32
	if int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 158 || int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 173 || int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 114 || int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 36 {
		return WRC_Continue
	}
	if int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) != 172 && int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) != 169 {
		return int32(WRC_Prune)
	}
	db = (*TParse)(unsafe.Pointer((*TWalker)(unsafe.Pointer(pWalker)).FpParse)).Fdb
	if *(*uintptr)(unsafe.Pointer(pExpr + 32)) != 0 {
		v1 = (*TExprList)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pExpr + 32)))).FnExpr
	} else {
		v1 = 0
	}
	n = v1
	pDef = _sqlite3FindFunction(tls, db, *(*uintptr)(unsafe.Pointer(pExpr + 8)), n, (*Tsqlite3)(unsafe.Pointer(db)).Fenc, uint8(0))
	if (*TFuncDef)(unsafe.Pointer(pDef)).FfuncFlags&16777216 != 0 {
		(*TWalker)(unsafe.Pointer(pWalker)).FeCode = uint16(1)
		return int32(WRC_Abort)
	}
	return WRC_Continue
}

func _findConstInWhere(tls *libc.TLS, pConst unsafe.Pointer, pExpr uintptr) {
	var pLeft, pRight uintptr
	if pExpr == 0 {
		return
	}
	if (*TExpr)(unsafe.Pointer(pExpr)).Fflags&*(*Tu32)(unsafe.Add(pConst, 28)) != 0 {
		return
	}
	if int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 44 {
		_findConstInWhere(tls, pConst, (*TExpr)(unsafe.Pointer(pExpr)).FpRight)
		_findConstInWhere(tls, pConst, (*TExpr)(unsafe.Pointer(pExpr)).FpLeft)
		return
	}
	if int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) != 54 {
		return
	}
	pRight = (*TExpr)(unsafe.Pointer(pExpr)).FpRight
	pLeft = (*TExpr)(unsafe.Pointer(pExpr)).FpLeft
	if int32((*TExpr)(unsafe.Pointer(pRight)).Fop) == 168 && _sqlite3ExprIsConstant(tls, *(*uintptr)(pConst), pLeft) != 0 {
		_constInsert(tls, pConst, pRight, pLeft, pExpr)
	}
	if int32((*TExpr)(unsafe.Pointer(pLeft)).Fop) == 168 && _sqlite3ExprIsConstant(tls, *(*uintptr)(pConst), pRight) != 0 {
		_constInsert(tls, pConst, pLeft, pRight, pExpr)
	}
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
		aNew = Xsqlite3_realloc64(tls, (*TFts5SFinder)(unsafe.Pointer(p)).FaFirst, uint64(uint64(nNew)*4))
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

func _fts5UnicodeIsAlnum(tls *libc.TLS, p uintptr, iCode int32) (r int32) {
	return int32(*(*uint8)(unsafe.Pointer(p + 160 + uintptr(_sqlite3Fts5UnicodeCategory(tls, uint32(iCode)))))) ^ _fts5UnicodeIsException(tls, p, iCode)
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

func _initAvgEq(tls *libc.TLS, pIdx uintptr) {
	var aSample, pFinal uintptr
	var avgEq, nRow, sumEq TtRowcnt
	var i, iCol, nCol, nSample int32
	var nDist100, nSum100 Ti64
	if pIdx != 0 {
		aSample = (*TIndex)(unsafe.Pointer(pIdx)).FaSample
		pFinal = aSample + uintptr((*TIndex)(unsafe.Pointer(pIdx)).FnSample-1)*40
		nCol = int32(1)
		if (*TIndex)(unsafe.Pointer(pIdx)).FnSampleCol > 1 {
			nCol = (*TIndex)(unsafe.Pointer(pIdx)).FnSampleCol - 1
			*(*TtRowcnt)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FaAvgEq + uintptr(nCol)*8)) = uint64(1)
		}
		iCol = 0
		for {
			if !(iCol < nCol) {
				break
			}
			nSample = (*TIndex)(unsafe.Pointer(pIdx)).FnSample
			sumEq = uint64(0)
			avgEq = uint64(0)
			nSum100 = 0
			if !((*TIndex)(unsafe.Pointer(pIdx)).FaiRowEst != 0) || iCol >= int32((*TIndex)(unsafe.Pointer(pIdx)).FnKeyCol) || *(*TtRowcnt)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FaiRowEst + uintptr(iCol+1)*8)) == 0 {
				nRow = *(*TtRowcnt)(unsafe.Pointer((*TIndexSample)(unsafe.Pointer(pFinal)).FanLt + uintptr(iCol)*8))
				nDist100 = int64(uint64(100) * *(*TtRowcnt)(unsafe.Pointer((*TIndexSample)(unsafe.Pointer(pFinal)).FanDLt + uintptr(iCol)*8)))
				nSample = nSample - 1
			} else {
				nRow = *(*TtRowcnt)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FaiRowEst))
				nDist100 = int64(uint64(100) * *(*TtRowcnt)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FaiRowEst)) / *(*TtRowcnt)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FaiRowEst + uintptr(iCol+1)*8)))
			}
			(*TIndex)(unsafe.Pointer(pIdx)).FnRowEst0 = nRow
			i = 0
			for {
				if !(i < nSample) {
					break
				}
				if i == (*TIndex)(unsafe.Pointer(pIdx)).FnSample-1 || *(*TtRowcnt)(unsafe.Pointer((*(*TIndexSample)(unsafe.Pointer(aSample + uintptr(i)*40))).FanDLt + uintptr(iCol)*8)) != *(*TtRowcnt)(unsafe.Pointer((*(*TIndexSample)(unsafe.Pointer(aSample + uintptr(i+1)*40))).FanDLt + uintptr(iCol)*8)) {
					sumEq = sumEq + *(*TtRowcnt)(unsafe.Pointer((*(*TIndexSample)(unsafe.Pointer(aSample + uintptr(i)*40))).FanEq + uintptr(iCol)*8))
					nSum100 = nSum100 + 100
				}
				goto _2
			_2:
				;
				i = i + 1
			}
			if nDist100 > nSum100 && sumEq < nRow {
				avgEq = uint64(100) * (nRow - sumEq) / uint64(nDist100-nSum100)
			}
			if avgEq == 0 {
				avgEq = uint64(1)
			}
			*(*TtRowcnt)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FaAvgEq + uintptr(iCol)*8)) = avgEq
			goto _1
		_1:
			;
			iCol = iCol + 1
		}
	}
}

func _nodeHashInsert(tls *libc.TLS, pRtree uintptr, pNode uintptr) {
	var iHash int32
	iHash = int32(_nodeHash(tls, (*TRtreeNode)(unsafe.Pointer(pNode)).FiNode))
	(*TRtreeNode)(unsafe.Pointer(pNode)).FpNext = *(*uintptr)(unsafe.Pointer(pRtree + 200 + uintptr(iHash)*8))
	*(*uintptr)(unsafe.Pointer(pRtree + 200 + uintptr(iHash)*8)) = pNode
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

func _rtreeEnqueue(tls *libc.TLS, pCur uintptr, rScore TRtreeDValue, iLevel Tu8) (r uintptr) {
	var i, j, nNew, v1 int32
	var pNew, pParent, v2 uintptr
	if (*TRtreeCursor)(unsafe.Pointer(pCur)).FnPoint >= (*TRtreeCursor)(unsafe.Pointer(pCur)).FnPointAlloc {
		nNew = (*TRtreeCursor)(unsafe.Pointer(pCur)).FnPointAlloc*2 + 8
		pNew = Xsqlite3_realloc64(tls, (*TRtreeCursor)(unsafe.Pointer(pCur)).FaPoint, uint64(uint64(nNew)*24))
		if pNew == 0 {
			return uintptr(0)
		}
		(*TRtreeCursor)(unsafe.Pointer(pCur)).FaPoint = pNew
		(*TRtreeCursor)(unsafe.Pointer(pCur)).FnPointAlloc = nNew
	}
	v2 = pCur + 36
	v1 = *(*int32)(unsafe.Pointer(v2))
	*(*int32)(unsafe.Pointer(v2)) = *(*int32)(unsafe.Pointer(v2)) + 1
	i = v1
	pNew = (*TRtreeCursor)(unsafe.Pointer(pCur)).FaPoint + uintptr(i)*24
	(*TRtreeSearchPoint)(unsafe.Pointer(pNew)).FrScore = rScore
	(*TRtreeSearchPoint)(unsafe.Pointer(pNew)).FiLevel = iLevel
	for i > 0 {
		j = (i - 1) / 2
		pParent = (*TRtreeCursor)(unsafe.Pointer(pCur)).FaPoint + uintptr(j)*24
		if _rtreeSearchPointCompare(tls, pNew, pParent) >= 0 {
			break
		}
		_rtreeSearchPointSwap(tls, pCur, j, i)
		i = j
		pNew = pParent
	}
	return pNew
}

func _rtreeNodeOfFirstSearchPoint(tls *libc.TLS, pCur uintptr, pRC unsafe.Pointer) (r uintptr) {
	var id Tsqlite3_int64
	var ii int32
	var v1 int64
	ii = int32(1) - int32((*TRtreeCursor)(unsafe.Pointer(pCur)).FbPoint)
	if *(*uintptr)(unsafe.Pointer(pCur + 88 + uintptr(ii)*8)) == 0 {
		if ii != 0 {
			v1 = (*(*TRtreeSearchPoint)(unsafe.Pointer((*TRtreeCursor)(unsafe.Pointer(pCur)).FaPoint))).Fid
		} else {
			v1 = (*TRtreeCursor)(unsafe.Pointer(pCur)).FsPoint.Fid
		}
		id = v1
		*(*int32)(pRC) = _nodeAcquire(tls, (*TRtreeCursor)(unsafe.Pointer(pCur)).Fbase.FpVtab, id, uintptr(0), unsafe.Pointer(pCur+88+uintptr(ii)*8))
	}
	return *(*uintptr)(unsafe.Pointer(pCur + 88 + uintptr(ii)*8))
}

func _rtreeSearchPointNew(tls *libc.TLS, pCur uintptr, rScore TRtreeDValue, iLevel Tu8) (r uintptr) {
	var ii int32
	var pFirst, pNew uintptr
	pFirst = _rtreeSearchPointFirst(tls, pCur)
	*(*Tu32)(unsafe.Pointer(pCur + 128 + uintptr(iLevel)*4)) = *(*Tu32)(unsafe.Pointer(pCur + 128 + uintptr(iLevel)*4)) + 1
	if pFirst == 0 || (*TRtreeSearchPoint)(unsafe.Pointer(pFirst)).FrScore > rScore || (*TRtreeSearchPoint)(unsafe.Pointer(pFirst)).FrScore == rScore && int32((*TRtreeSearchPoint)(unsafe.Pointer(pFirst)).FiLevel) > int32(iLevel) {
		if (*TRtreeCursor)(unsafe.Pointer(pCur)).FbPoint != 0 {
			pNew = _rtreeEnqueue(tls, pCur, rScore, iLevel)
			if pNew == 0 {
				return uintptr(0)
			}
			ii = int32((int64(pNew)-int64((*TRtreeCursor)(unsafe.Pointer(pCur)).FaPoint))/24) + 1
			if ii < 5 {
				*(*uintptr)(unsafe.Pointer(pCur + 88 + uintptr(ii)*8)) = *(*uintptr)(unsafe.Pointer(pCur + 88))
			} else {
				_nodeRelease(tls, (*TRtreeCursor)(unsafe.Pointer(pCur)).Fbase.FpVtab, *(*uintptr)(unsafe.Pointer(pCur + 88)))
			}
			*(*uintptr)(unsafe.Pointer(pCur + 88)) = uintptr(0)
			*(*TRtreeSearchPoint)(unsafe.Pointer(pNew)) = (*TRtreeCursor)(unsafe.Pointer(pCur)).FsPoint
		}
		(*TRtreeCursor)(unsafe.Pointer(pCur)).FsPoint.FrScore = rScore
		(*TRtreeCursor)(unsafe.Pointer(pCur)).FsPoint.FiLevel = iLevel
		(*TRtreeCursor)(unsafe.Pointer(pCur)).FbPoint = uint8(1)
		return pCur + 64
	} else {
		return _rtreeEnqueue(tls, pCur, rScore, iLevel)
	}
	return r
}

func _rtreeSearchPointPop(tls *libc.TLS, p uintptr) {
	var i, j, k, n, v1 int32
	var v2 uintptr
	i = int32(1) - int32((*TRtreeCursor)(unsafe.Pointer(p)).FbPoint)
	if *(*uintptr)(unsafe.Pointer(p + 88 + uintptr(i)*8)) != 0 {
		_nodeRelease(tls, (*TRtreeCursor)(unsafe.Pointer(p)).Fbase.FpVtab, *(*uintptr)(unsafe.Pointer(p + 88 + uintptr(i)*8)))
		*(*uintptr)(unsafe.Pointer(p + 88 + uintptr(i)*8)) = uintptr(0)
	}
	if (*TRtreeCursor)(unsafe.Pointer(p)).FbPoint != 0 {
		*(*Tu32)(unsafe.Pointer(p + 128 + uintptr((*TRtreeCursor)(unsafe.Pointer(p)).FsPoint.FiLevel)*4)) = *(*Tu32)(unsafe.Pointer(p + 128 + uintptr((*TRtreeCursor)(unsafe.Pointer(p)).FsPoint.FiLevel)*4)) - 1
		(*TRtreeCursor)(unsafe.Pointer(p)).FbPoint = uint8(0)
	} else {
		if (*TRtreeCursor)(unsafe.Pointer(p)).FnPoint != 0 {
			*(*Tu32)(unsafe.Pointer(p + 128 + uintptr((*(*TRtreeSearchPoint)(unsafe.Pointer((*TRtreeCursor)(unsafe.Pointer(p)).FaPoint))).FiLevel)*4)) = *(*Tu32)(unsafe.Pointer(p + 128 + uintptr((*(*TRtreeSearchPoint)(unsafe.Pointer((*TRtreeCursor)(unsafe.Pointer(p)).FaPoint))).FiLevel)*4)) - 1
			v2 = p + 36
			*(*int32)(unsafe.Pointer(v2)) = *(*int32)(unsafe.Pointer(v2)) - 1
			v1 = *(*int32)(unsafe.Pointer(v2))
			n = v1
			*(*TRtreeSearchPoint)(unsafe.Pointer((*TRtreeCursor)(unsafe.Pointer(p)).FaPoint)) = *(*TRtreeSearchPoint)(unsafe.Pointer((*TRtreeCursor)(unsafe.Pointer(p)).FaPoint + uintptr(n)*24))
			if n < int32(4) {
				*(*uintptr)(unsafe.Pointer(p + 88 + 1*8)) = *(*uintptr)(unsafe.Pointer(p + 88 + uintptr(n+1)*8))
				*(*uintptr)(unsafe.Pointer(p + 88 + uintptr(n+1)*8)) = uintptr(0)
			}
			i = 0
			for {
				v1 = i*int32(2) + int32(1)
				j = v1
				if !(v1 < n) {
					break
				}
				k = j + 1
				if k < n && _rtreeSearchPointCompare(tls, (*TRtreeCursor)(unsafe.Pointer(p)).FaPoint+uintptr(k)*24, (*TRtreeCursor)(unsafe.Pointer(p)).FaPoint+uintptr(j)*24) < 0 {
					if _rtreeSearchPointCompare(tls, (*TRtreeCursor)(unsafe.Pointer(p)).FaPoint+uintptr(k)*24, (*TRtreeCursor)(unsafe.Pointer(p)).FaPoint+uintptr(i)*24) < 0 {
						_rtreeSearchPointSwap(tls, p, i, k)
						i = k
					} else {
						break
					}
				} else {
					if _rtreeSearchPointCompare(tls, (*TRtreeCursor)(unsafe.Pointer(p)).FaPoint+uintptr(j)*24, (*TRtreeCursor)(unsafe.Pointer(p)).FaPoint+uintptr(i)*24) < 0 {
						_rtreeSearchPointSwap(tls, p, i, j)
						i = j
					} else {
						break
					}
				}
			}
		}
	}
}

func _sqlite3BinaryCompare(tls *libc.TLS, NotUsed uintptr, nKey1 int32, pKey1 uintptr, nKey2 int32, pKey2 uintptr) (r int32) {
	var n, rc, v1 int32
	_ = NotUsed
	if nKey1 < nKey2 {
		v1 = nKey1
	} else {
		v1 = nKey2
	}
	n = v1
	rc = libc.Xmemcmp(tls, pKey1, pKey2, uint64(n))
	if rc == 0 {
		rc = nKey1 - nKey2
	}
	return rc
}

func _sqlite3BlobCompare(tls *libc.TLS, pB1 uintptr, pB2 uintptr) (r int32) {
	var c, n1, n2, v1 int32
	n1 = (*TMem)(unsafe.Pointer(pB1)).Fn
	n2 = (*TMem)(unsafe.Pointer(pB2)).Fn
	if (int32((*TMem)(unsafe.Pointer(pB1)).Fflags)|int32((*TMem)(unsafe.Pointer(pB2)).Fflags))&1024 != 0 {
		if int32((*TMem)(unsafe.Pointer(pB1)).Fflags)&int32((*TMem)(unsafe.Pointer(pB2)).Fflags)&1024 != 0 {
			return *(*int32)(unsafe.Pointer(&(*TMem)(unsafe.Pointer(pB1)).Fu)) - *(*int32)(unsafe.Pointer(&(*TMem)(unsafe.Pointer(pB2)).Fu))
		} else {
			if int32((*TMem)(unsafe.Pointer(pB1)).Fflags)&1024 != 0 {
				if !(_isAllZero(tls, (*TMem)(unsafe.Pointer(pB2)).Fz, (*TMem)(unsafe.Pointer(pB2)).Fn) != 0) {
					return -int32(1)
				}
				return *(*int32)(unsafe.Pointer(&(*TMem)(unsafe.Pointer(pB1)).Fu)) - n2
			} else {
				if !(_isAllZero(tls, (*TMem)(unsafe.Pointer(pB1)).Fz, (*TMem)(unsafe.Pointer(pB1)).Fn) != 0) {
					return int32(1)
				}
				return n1 - *(*int32)(unsafe.Pointer(&(*TMem)(unsafe.Pointer(pB2)).Fu))
			}
		}
	}
	if n1 > n2 {
		v1 = n2
	} else {
		v1 = n1
	}
	c = libc.Xmemcmp(tls, (*TMem)(unsafe.Pointer(pB1)).Fz, (*TMem)(unsafe.Pointer(pB2)).Fz, uint64(v1))
	if c != 0 {
		return c
	}
	return n1 - n2
}

func _sqlite3ExprCompareCollSeq(tls *libc.TLS, pParse uintptr, p unsafe.Pointer) (r uintptr) {
	if *(*Tu32)(unsafe.Add(p, 4))&uint32(1024) != 0 {
		return _sqlite3BinaryCompareCollSeq(tls, pParse, *(*uintptr)(unsafe.Add(p, 24)), *(*uintptr)(unsafe.Add(p, 16)))
	} else {
		return _sqlite3BinaryCompareCollSeq(tls, pParse, *(*uintptr)(unsafe.Add(p, 16)), *(*uintptr)(unsafe.Add(p, 24)))
	}
	return r
}

func _sqlite3ExprVectorSize(tls *libc.TLS, pExpr uintptr) (r int32) {
	var op Tu8
	op = (*TExpr)(unsafe.Pointer(pExpr)).Fop
	if int32(op) == 176 {
		op = (*TExpr)(unsafe.Pointer(pExpr)).Fop2
	}
	if int32(op) == 177 {
		return (*TExprList)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pExpr + 32)))).FnExpr
	} else {
		if int32(op) == 139 {
			return (*TExprList)(unsafe.Pointer((*TSelect)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pExpr + 32)))).FpEList)).FnExpr
		} else {
			return int32(1)
		}
	}
	return r
}

func _sqlite3FindCollSeq(tls *libc.TLS, db uintptr, enc Tu8, zName uintptr, create int32) (r uintptr) {
	var pColl uintptr
	if zName != 0 {
		pColl = _findCollSeqEntry(tls, db, zName, create)
		if pColl != 0 {
			pColl = pColl + uintptr(int32(enc)-1)*40
		}
	} else {
		pColl = (*Tsqlite3)(unsafe.Pointer(db)).FpDfltColl
	}
	return pColl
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

func _sqlite3ResetAllSchemasOfConnection(tls *libc.TLS, db uintptr) {
	var i int32
	var pDb, v2 uintptr
	_sqlite3BtreeEnterAll(tls, db)
	i = 0
	for {
		if !(i < (*Tsqlite3)(unsafe.Pointer(db)).FnDb) {
			break
		}
		pDb = (*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(i)*32
		if (*TDb)(unsafe.Pointer(pDb)).FpSchema != 0 {
			if (*Tsqlite3)(unsafe.Pointer(db)).FnSchemaLock == 0 {
				_sqlite3SchemaClear(tls, (*TDb)(unsafe.Pointer(pDb)).FpSchema)
			} else {
				v2 = (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(i)*32))).FpSchema + 114
				*(*Tu16)(unsafe.Pointer(v2)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v2))) | int32(8))
			}
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	*(*Tu32)(unsafe.Pointer(db + 44)) &= uint32(4294967278)
	_sqlite3VtabUnlockList(tls, db)
	_sqlite3BtreeLeaveAll(tls, db)
	if (*Tsqlite3)(unsafe.Pointer(db)).FnSchemaLock == 0 {
		_sqlite3CollapseDatabaseArray(tls, db)
	}
}

func _sqlite3ResetOneSchema(tls *libc.TLS, db uintptr, iDb int32) {
	var i int32
	var v1 uintptr
	if iDb >= 0 {
		v1 = (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb)*32))).FpSchema + 114
		*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) | int32(8))
		v1 = (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + 1*32))).FpSchema + 114
		*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) | int32(8))
		*(*Tu32)(unsafe.Pointer(db + 44)) &= uint32(4294967279)
	}
	if (*Tsqlite3)(unsafe.Pointer(db)).FnSchemaLock == 0 {
		i = 0
		for {
			if !(i < (*Tsqlite3)(unsafe.Pointer(db)).FnDb) {
				break
			}
			if int32((*TSchema)(unsafe.Pointer((*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(i)*32))).FpSchema)).FschemaFlags)&8 == 8 {
				_sqlite3SchemaClear(tls, (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(i)*32))).FpSchema)
				*(*Tu32)(unsafe.Pointer(db + 44)) &= uint32(4294967279)
			}
			goto _3
		_3:
			;
			i = i + 1
		}
	}
}

func _sqlite3RollbackAll(tls *libc.TLS, db uintptr, tripCode int32) {
	var i, inTrans, schemaChange int32
	var p uintptr
	inTrans = 0
	_sqlite3BeginBenignMalloc(tls)
	_sqlite3BtreeEnterAll(tls, db)
	schemaChange = libc.BoolInt32((*Tsqlite3)(unsafe.Pointer(db)).FmDbFlags&1 != 0 && int32((*Tsqlite3)(unsafe.Pointer(db)).Finit1.Fbusy) == 0)
	i = 0
	for {
		if !(i < (*Tsqlite3)(unsafe.Pointer(db)).FnDb) {
			break
		}
		p = (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(i)*32))).FpBt
		if p != 0 {
			if _sqlite3BtreeTxnState(tls, p) == 2 {
				inTrans = int32(1)
			}
			_sqlite3BtreeRollback(tls, p, tripCode, libc.BoolInt32(!(schemaChange != 0)))
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	_sqlite3VtabRollback(tls, db)
	_sqlite3EndBenignMalloc(tls)
	if schemaChange != 0 {
		_sqlite3ExpirePreparedStatements(tls, db, 0)
		_sqlite3ResetAllSchemasOfConnection(tls, db)
	}
	_sqlite3BtreeLeaveAll(tls, db)
	(*Tsqlite3)(unsafe.Pointer(db)).FnDeferredCons = 0
	(*Tsqlite3)(unsafe.Pointer(db)).FnDeferredImmCons = 0
	*(*Tu64)(unsafe.Pointer(db + 48)) &= uint64(18446744065119092735)
	if (*Tsqlite3)(unsafe.Pointer(db)).FxRollbackCallback != 0 && (inTrans != 0 || !((*Tsqlite3)(unsafe.Pointer(db)).FautoCommit != 0)) {
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3)(unsafe.Pointer(db)).FxRollbackCallback})))(tls, (*Tsqlite3)(unsafe.Pointer(db)).FpRollbackArg)
	}
}

func _sqlite3Strlen30(tls *libc.TLS, z uintptr) (r int32) {
	if z == 0 {
		return 0
	}
	return int32(0x3fffffff) & int32(libc.Xstrlen(tls, z))
}

func _sqlite3VdbeDeleteAuxData(tls *libc.TLS, db uintptr, pp uintptr, iOp int32, mask int32) {
	var pAux uintptr
	for *(*uintptr)(unsafe.Pointer(pp)) != 0 {
		pAux = *(*uintptr)(unsafe.Pointer(pp))
		if iOp < 0 || (*TAuxData)(unsafe.Pointer(pAux)).FiAuxOp == iOp && (*TAuxData)(unsafe.Pointer(pAux)).FiAuxArg >= 0 && ((*TAuxData)(unsafe.Pointer(pAux)).FiAuxArg > 31 || !(uint32(mask)&(uint32(1)<<(*TAuxData)(unsafe.Pointer(pAux)).FiAuxArg) != 0)) {
			if (*TAuxData)(unsafe.Pointer(pAux)).FxDeleteAux != 0 {
				(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TAuxData)(unsafe.Pointer(pAux)).FxDeleteAux})))(tls, (*TAuxData)(unsafe.Pointer(pAux)).FpAux)
			}
			*(*uintptr)(unsafe.Pointer(pp)) = (*TAuxData)(unsafe.Pointer(pAux)).FpNextAux
			_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), pAux)
		} else {
			pp = pAux + 24
		}
	}
}

func _sqlite3VdbeFindCompare(tls *libc.TLS, p uintptr) (r TRecordCompare) {
	var flags int32
	if int32((*TKeyInfo)(unsafe.Pointer((*TUnpackedRecord)(unsafe.Pointer(p)).FpKeyInfo)).FnAllField) <= 13 {
		flags = int32((*(*TMem)(unsafe.Pointer((*TUnpackedRecord)(unsafe.Pointer(p)).FaMem))).Fflags)
		if *(*Tu8)(unsafe.Pointer((*TKeyInfo)(unsafe.Pointer((*TUnpackedRecord)(unsafe.Pointer(p)).FpKeyInfo)).FaSortFlags)) != 0 {
			if int32(*(*Tu8)(unsafe.Pointer((*TKeyInfo)(unsafe.Pointer((*TUnpackedRecord)(unsafe.Pointer(p)).FpKeyInfo)).FaSortFlags)))&2 != 0 {
				return __ccgo_fp(_sqlite3VdbeRecordCompare)
			}
			(*TUnpackedRecord)(unsafe.Pointer(p)).Fr1 = int8(1)
			(*TUnpackedRecord)(unsafe.Pointer(p)).Fr2 = int8(-int32(1))
		} else {
			(*TUnpackedRecord)(unsafe.Pointer(p)).Fr1 = int8(-int32(1))
			(*TUnpackedRecord)(unsafe.Pointer(p)).Fr2 = int8(1)
		}
		if flags&4 != 0 {
			*(*Ti64)(unsafe.Pointer(p + 16)) = *(*Ti64)(unsafe.Pointer((*TUnpackedRecord)(unsafe.Pointer(p)).FaMem))
			return __ccgo_fp(_vdbeRecordCompareInt)
		}
		if flags&int32(57) == 0 && _sqlite3IsBinary(tls, *(*uintptr)(unsafe.Pointer((*TUnpackedRecord)(unsafe.Pointer(p)).FpKeyInfo + 32))) != 0 {
			*(*uintptr)(unsafe.Pointer(p + 16)) = (*(*TMem)(unsafe.Pointer((*TUnpackedRecord)(unsafe.Pointer(p)).FaMem))).Fz
			(*TUnpackedRecord)(unsafe.Pointer(p)).Fn = (*(*TMem)(unsafe.Pointer((*TUnpackedRecord)(unsafe.Pointer(p)).FaMem))).Fn
			return __ccgo_fp(_vdbeRecordCompareString)
		}
	}
	return __ccgo_fp(_sqlite3VdbeRecordCompare)
}

func _sqlite3VectorFieldSubexpr(tls *libc.TLS, pVector uintptr, i int32) (r uintptr) {
	if _sqlite3ExprIsVector(tls, pVector) != 0 {
		if int32((*TExpr)(unsafe.Pointer(pVector)).Fop) == 139 || int32((*TExpr)(unsafe.Pointer(pVector)).Fop2) == 139 {
			return (*(*TExprList_item)(unsafe.Pointer((*TSelect)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pVector + 32)))).FpEList + 8 + uintptr(i)*32))).FpExpr
		} else {
			return (*(*TExprList_item)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pVector + 32)) + 8 + uintptr(i)*32))).FpExpr
		}
	}
	return pVector
}

func _sqlite3VtabRollback(tls *libc.TLS, db uintptr) (r int32) {
	_callFinaliser(tls, db, int32(136))
	return SQLITE_OK
}

func _sqlite3_status64__ccgo_gp(tls *libc.TLS, op int32, pCurrent unsafe.Pointer, pHighwater unsafe.Pointer, resetFlag int32) (r int32) {
	var pMutex, v1 uintptr
	if op < 0 || op >= int32(uint64(80)/uint64(8)) {
		return _sqlite3MisuseError(tls, int32(25455))
	}
	if _statMutex[op] != 0 {
		v1 = _sqlite3Pcache1Mutex(tls)
	} else {
		v1 = _sqlite3MallocMutex(tls)
	}
	pMutex = v1
	Xsqlite3_mutex_enter(tls, pMutex)
	*(*Tsqlite3_int64)(pCurrent) = *(*Tsqlite3StatValueType)(unsafe.Pointer(uintptr(unsafe.Pointer(&_sqlite3Stat)) + uintptr(op)*8))
	*(*Tsqlite3_int64)(pHighwater) = *(*Tsqlite3StatValueType)(unsafe.Pointer(uintptr(unsafe.Pointer(&_sqlite3Stat)) + 80 + uintptr(op)*8))
	if resetFlag != 0 {
		*(*Tsqlite3StatValueType)(unsafe.Pointer(uintptr(unsafe.Pointer(&_sqlite3Stat)) + 80 + uintptr(op)*8)) = *(*Tsqlite3StatValueType)(unsafe.Pointer(uintptr(unsafe.Pointer(&_sqlite3Stat)) + uintptr(op)*8))
	}
	Xsqlite3_mutex_leave(tls, pMutex)
	return SQLITE_OK
}

func _whereLoopFindLesser(tls *libc.TLS, ppPrev uintptr, pTemplate uintptr) (r uintptr) {
	var p uintptr
	p = *(*uintptr)(unsafe.Pointer(ppPrev))
	for {
		if !(p != 0) {
			break
		}
		if int32((*TWhereLoop)(unsafe.Pointer(p)).FiTab) != int32((*TWhereLoop)(unsafe.Pointer(pTemplate)).FiTab) || int32((*TWhereLoop)(unsafe.Pointer(p)).FiSortIdx) != int32((*TWhereLoop)(unsafe.Pointer(pTemplate)).FiSortIdx) {
			goto _1
		}
		if (*TWhereLoop)(unsafe.Pointer(p)).FwsFlags&16384 != 0 && int32((*TWhereLoop)(unsafe.Pointer(pTemplate)).FnSkip) == 0 && (*TWhereLoop)(unsafe.Pointer(pTemplate)).FwsFlags&512 != 0 && (*TWhereLoop)(unsafe.Pointer(pTemplate)).FwsFlags&1 != 0 && (*TWhereLoop)(unsafe.Pointer(p)).Fprereq&(*TWhereLoop)(unsafe.Pointer(pTemplate)).Fprereq == (*TWhereLoop)(unsafe.Pointer(pTemplate)).Fprereq {
			break
		}
		if (*TWhereLoop)(unsafe.Pointer(p)).Fprereq&(*TWhereLoop)(unsafe.Pointer(pTemplate)).Fprereq == (*TWhereLoop)(unsafe.Pointer(p)).Fprereq && int32((*TWhereLoop)(unsafe.Pointer(p)).FrSetup) <= int32((*TWhereLoop)(unsafe.Pointer(pTemplate)).FrSetup) && int32((*TWhereLoop)(unsafe.Pointer(p)).FrRun) <= int32((*TWhereLoop)(unsafe.Pointer(pTemplate)).FrRun) && int32((*TWhereLoop)(unsafe.Pointer(p)).FnOut) <= int32((*TWhereLoop)(unsafe.Pointer(pTemplate)).FnOut) {
			return uintptr(0)
		}
		if (*TWhereLoop)(unsafe.Pointer(p)).Fprereq&(*TWhereLoop)(unsafe.Pointer(pTemplate)).Fprereq == (*TWhereLoop)(unsafe.Pointer(pTemplate)).Fprereq && int32((*TWhereLoop)(unsafe.Pointer(p)).FrRun) >= int32((*TWhereLoop)(unsafe.Pointer(pTemplate)).FrRun) && int32((*TWhereLoop)(unsafe.Pointer(p)).FnOut) >= int32((*TWhereLoop)(unsafe.Pointer(pTemplate)).FnOut) {
			break
		}
		goto _1
	_1:
		;
		ppPrev = p + 72
		p = *(*uintptr)(unsafe.Pointer(ppPrev))
	}
	return ppPrev
}

type Ttimeval = struct {
	Ftv_sec  Ttime_t
	Ftv_usec Tsuseconds_t
}

func _cellArea(tls *libc.TLS, pRtree uintptr, p unsafe.Pointer) (r TRtreeDValue) {
	var area TRtreeDValue
	area = libc.Float64FromInt32(1)
	if int32((*TRtree)(unsafe.Pointer(pRtree)).FeCoordType) == RTREE_COORD_REAL32 {
		switch int32((*TRtree)(unsafe.Pointer(pRtree)).FnDim) {
		case int32(5):
			area = float64(*(*TRtreeValue)(unsafe.Add(p, 44)) - *(*TRtreeValue)(unsafe.Add(p, 40)))
			fallthrough
		case int32(4):
			area = TRtreeDValue(area * float64(*(*TRtreeValue)(unsafe.Add(p, 36))-*(*TRtreeValue)(unsafe.Add(p, 32))))
			fallthrough
		case int32(3):
			area = TRtreeDValue(area * float64(*(*TRtreeValue)(unsafe.Add(p, 28))-*(*TRtreeValue)(unsafe.Add(p, 24))))
			fallthrough
		case int32(2):
			area = TRtreeDValue(area * float64(*(*TRtreeValue)(unsafe.Add(p, 20))-*(*TRtreeValue)(unsafe.Add(p, 16))))
			fallthrough
		default:
			area = TRtreeDValue(area * float64(*(*TRtreeValue)(unsafe.Add(p, 12))-*(*TRtreeValue)(unsafe.Add(p, 8))))
		}
	} else {
		switch int32((*TRtree)(unsafe.Pointer(pRtree)).FnDim) {
		case int32(5):
			area = float64(int64(*(*int32)(unsafe.Add(p, 44))) - int64(*(*int32)(unsafe.Add(p, 40))))
			fallthrough
		case int32(4):
			area = TRtreeDValue(area * float64(int64(*(*int32)(unsafe.Add(p, 36)))-int64(*(*int32)(unsafe.Add(p, 32)))))
			fallthrough
		case int32(3):
			area = TRtreeDValue(area * float64(int64(*(*int32)(unsafe.Add(p, 28)))-int64(*(*int32)(unsafe.Add(p, 24)))))
			fallthrough
		case int32(2):
			area = TRtreeDValue(area * float64(int64(*(*int32)(unsafe.Add(p, 20)))-int64(*(*int32)(unsafe.Add(p, 16)))))
			fallthrough
		default:
			area = TRtreeDValue(area * float64(int64(*(*int32)(unsafe.Add(p, 12)))-int64(*(*int32)(unsafe.Add(p, 8)))))
		}
	}
	return area
}

func _cellOverlap(tls *libc.TLS, pRtree uintptr, p unsafe.Pointer, aCell unsafe.Pointer, nCell int32) (r TRtreeDValue) {
	var ii, jj int32
	var o, overlap, x1, x2 TRtreeDValue
	var v3, v4, v5, v6, v7 float64
	overlap = float64(0)
	ii = 0
	for {
		if !(ii < nCell) {
			break
		}
		o = libc.Float64FromInt32(1)
		jj = 0
		for {
			if !(jj < int32((*TRtree)(unsafe.Pointer(pRtree)).FnDim2)) {
				break
			}
			if int32((*TRtree)(unsafe.Pointer(pRtree)).FeCoordType) == RTREE_COORD_REAL32 {
				v4 = float64(*(*TRtreeValue)(unsafe.Add(unsafe.Add(p, 8), uintptr(jj)*4)))
			} else {
				v4 = float64(*(*int32)(unsafe.Add(unsafe.Add(p, 8), uintptr(jj)*4)))
			}
			if int32((*TRtree)(unsafe.Pointer(pRtree)).FeCoordType) == RTREE_COORD_REAL32 {
				v5 = float64(*(*TRtreeValue)(unsafe.Add(unsafe.Add(unsafe.Add(aCell, uintptr(ii)*48), 8), uintptr(jj)*4)))
			} else {
				v5 = float64(*(*int32)(unsafe.Add(unsafe.Add(unsafe.Add(aCell, uintptr(ii)*48), 8), uintptr(jj)*4)))
			}
			if v4 > v5 {
				if int32((*TRtree)(unsafe.Pointer(pRtree)).FeCoordType) == RTREE_COORD_REAL32 {
					v6 = float64(*(*TRtreeValue)(unsafe.Add(unsafe.Add(p, 8), uintptr(jj)*4)))
				} else {
					v6 = float64(*(*int32)(unsafe.Add(unsafe.Add(p, 8), uintptr(jj)*4)))
				}
				v3 = v6
			} else {
				if int32((*TRtree)(unsafe.Pointer(pRtree)).FeCoordType) == RTREE_COORD_REAL32 {
					v7 = float64(*(*TRtreeValue)(unsafe.Add(unsafe.Add(unsafe.Add(aCell, uintptr(ii)*48), 8), uintptr(jj)*4)))
				} else {
					v7 = float64(*(*int32)(unsafe.Add(unsafe.Add(unsafe.Add(aCell, uintptr(ii)*48), 8), uintptr(jj)*4)))
				}
				v3 = v7
			}
			x1 = v3
			if int32((*TRtree)(unsafe.Pointer(pRtree)).FeCoordType) == RTREE_COORD_REAL32 {
				v4 = float64(*(*TRtreeValue)(unsafe.Add(unsafe.Add(p, 8), uintptr(jj+1)*4)))
			} else {
				v4 = float64(*(*int32)(unsafe.Add(unsafe.Add(p, 8), uintptr(jj+1)*4)))
			}
			if int32((*TRtree)(unsafe.Pointer(pRtree)).FeCoordType) == RTREE_COORD_REAL32 {
				v5 = float64(*(*TRtreeValue)(unsafe.Add(unsafe.Add(unsafe.Add(aCell, uintptr(ii)*48), 8), uintptr(jj+1)*4)))
			} else {
				v5 = float64(*(*int32)(unsafe.Add(unsafe.Add(unsafe.Add(aCell, uintptr(ii)*48), 8), uintptr(jj+1)*4)))
			}
			if v4 < v5 {
				if int32((*TRtree)(unsafe.Pointer(pRtree)).FeCoordType) == RTREE_COORD_REAL32 {
					v6 = float64(*(*TRtreeValue)(unsafe.Add(unsafe.Add(p, 8), uintptr(jj+1)*4)))
				} else {
					v6 = float64(*(*int32)(unsafe.Add(unsafe.Add(p, 8), uintptr(jj+1)*4)))
				}
				v3 = v6
			} else {
				if int32((*TRtree)(unsafe.Pointer(pRtree)).FeCoordType) == RTREE_COORD_REAL32 {
					v7 = float64(*(*TRtreeValue)(unsafe.Add(unsafe.Add(unsafe.Add(aCell, uintptr(ii)*48), 8), uintptr(jj+1)*4)))
				} else {
					v7 = float64(*(*int32)(unsafe.Add(unsafe.Add(unsafe.Add(aCell, uintptr(ii)*48), 8), uintptr(jj+1)*4)))
				}
				v3 = v7
			}
			x2 = v3
			if x2 < x1 {
				o = libc.Float64FromInt32(0)
				break
			} else {
				o = TRtreeDValue(o * (x2 - x1))
			}
			goto _2
		_2:
			;
			jj = jj + 2
		}
		overlap = overlap + o
		goto _1
	_1:
		;
		ii = ii + 1
	}
	return overlap
}

func Xsqlite3_vtab_on_conflict(tls *libc.TLS, db uintptr) (r int32) {
	return int32(_aMap[int32((*Tsqlite3)(unsafe.Pointer(db)).FvtabOnConflict)-1])
}

type Tunix_syscall = struct {
	FzName    uintptr
	FpCurrent Tsqlite3_syscall_ptr
	FpDefault Tsqlite3_syscall_ptr
}

func Xsqlite3_column_count(tls *libc.TLS, pStmt uintptr) (r int32) {
	var pVm uintptr
	pVm = pStmt
	if pVm == 0 {
		return 0
	}
	return int32((*TVdbe)(unsafe.Pointer(pVm)).FnResColumn)
}

func Xsqlite3_create_collation_v2(tls *libc.TLS, db uintptr, zName uintptr, enc int32, pCtx uintptr, __ccgo_fp_xCompare uintptr, __ccgo_fp_xDel uintptr) (r int32) {
	var rc int32
	Xsqlite3_mutex_enter(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	rc = _createCollation(tls, db, zName, uint8(enc), pCtx, __ccgo_fp_xCompare, __ccgo_fp_xDel)
	rc = _sqlite3ApiExit(tls, db, rc)
	Xsqlite3_mutex_leave(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	return rc
}

func Xsqlite3_result_text16le(tls *libc.TLS, pCtx uintptr, z uintptr, n int32, __ccgo_fp_xDel uintptr) {
	_setResultStrOrError(tls, pCtx, z, int32(uint64(n)&uint64(18446744073709551614)), uint8(SQLITE_UTF16LE), __ccgo_fp_xDel)
}

func Xsqlite3_value_nochange(tls *libc.TLS, pVal uintptr) (r int32) {
	return libc.BoolInt32(int32((*Tsqlite3_value)(unsafe.Pointer(pVal)).Fflags)&int32(1025) == int32(1025))
}

func Xsqlite3_value_type(tls *libc.TLS, pVal uintptr) (r int32) {
	return int32(_aType[int32((*Tsqlite3_value)(unsafe.Pointer(pVal)).Fflags)&63])
}

func Xsqlite3_vtab_config(tls *libc.TLS, db uintptr, op int32, va uintptr) (r int32) {
	var ap Tva_list
	var p uintptr
	var rc int32
	rc = SQLITE_OK
	Xsqlite3_mutex_enter(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	p = (*Tsqlite3)(unsafe.Pointer(db)).FpVtabCtx
	if !(p != 0) {
		rc = _sqlite3MisuseError(tls, int32(164384))
	} else {
		ap = va
		switch op {
		case int32(SQLITE_VTAB_CONSTRAINT_SUPPORT):
			(*TVTable)(unsafe.Pointer((*TVtabCtx)(unsafe.Pointer(p)).FpVTable)).FbConstraint = uint8(libc.VaInt32(&ap))
		case int32(SQLITE_VTAB_INNOCUOUS):
			(*TVTable)(unsafe.Pointer((*TVtabCtx)(unsafe.Pointer(p)).FpVTable)).FeVtabRisk = uint8(SQLITE_VTABRISK_Low)
		case int32(SQLITE_VTAB_DIRECTONLY):
			(*TVTable)(unsafe.Pointer((*TVtabCtx)(unsafe.Pointer(p)).FpVTable)).FeVtabRisk = uint8(SQLITE_VTABRISK_High)
		case int32(SQLITE_VTAB_USES_ALL_SCHEMAS):
			(*TVTable)(unsafe.Pointer((*TVtabCtx)(unsafe.Pointer(p)).FpVTable)).FbAllSchemas = uint8(1)
		default:
			rc = _sqlite3MisuseError(tls, int32(164406))
			break
		}
	}
	if rc != SQLITE_OK {
		_sqlite3Error(tls, db, rc)
	}
	Xsqlite3_mutex_leave(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	return rc
}

func _cellContains(tls *libc.TLS, pRtree uintptr, p1 unsafe.Pointer, p2 unsafe.Pointer) (r int32) {
	var a1, a11, a2, a21 unsafe.Pointer
	var ii int32
	if int32((*TRtree)(unsafe.Pointer(pRtree)).FeCoordType) == 1 {
		ii = 0
		for {
			if !(ii < int32((*TRtree)(unsafe.Pointer(pRtree)).FnDim2)) {
				break
			}
			a1 = unsafe.Add(unsafe.Add(p1, 8), uintptr(ii)*4)
			a2 = unsafe.Add(unsafe.Add(p2, 8), uintptr(ii)*4)
			if *(*int32)(a2) < *(*int32)(a1) || *(*int32)(unsafe.Add(a2, 4)) > *(*int32)(unsafe.Add(a1, 4)) {
				return 0
			}
			goto _1
		_1:
			;
			ii = ii + 2
		}
	} else {
		ii = 0
		for {
			if !(ii < int32((*TRtree)(unsafe.Pointer(pRtree)).FnDim2)) {
				break
			}
			a11 = unsafe.Add(unsafe.Add(p1, 8), uintptr(ii)*4)
			a21 = unsafe.Add(unsafe.Add(p2, 8), uintptr(ii)*4)
			if *(*TRtreeValue)(a21) < *(*TRtreeValue)(a11) || *(*TRtreeValue)(unsafe.Add(a21, 4)) > *(*TRtreeValue)(unsafe.Add(a11, 4)) {
				return 0
			}
			goto _2
		_2:
			;
			ii = ii + 2
		}
	}
	return int32(1)
}

func _cellMargin(tls *libc.TLS, pRtree uintptr, p unsafe.Pointer) (r TRtreeDValue) {
	var ii int32
	var margin TRtreeDValue
	var v1, v2 float64
	margin = libc.Float64FromInt32(0)
	ii = int32((*TRtree)(unsafe.Pointer(pRtree)).FnDim2) - 2
	for cond := true; cond; cond = ii >= 0 {
		if int32((*TRtree)(unsafe.Pointer(pRtree)).FeCoordType) == RTREE_COORD_REAL32 {
			v1 = float64(*(*TRtreeValue)(unsafe.Add(unsafe.Add(p, 8), uintptr(ii+1)*4)))
		} else {
			v1 = float64(*(*int32)(unsafe.Add(unsafe.Add(p, 8), uintptr(ii+1)*4)))
		}
		if int32((*TRtree)(unsafe.Pointer(pRtree)).FeCoordType) == RTREE_COORD_REAL32 {
			v2 = float64(*(*TRtreeValue)(unsafe.Add(unsafe.Add(p, 8), uintptr(ii)*4)))
		} else {
			v2 = float64(*(*int32)(unsafe.Add(unsafe.Add(p, 8), uintptr(ii)*4)))
		}
		margin = margin + (v1 - v2)
		ii = ii - 2
	}
	return margin
}

func _cellUnion(tls *libc.TLS, pRtree uintptr, p1 unsafe.Pointer, p2 unsafe.Pointer) {
	var ii, v3 int32
	var v1 TRtreeValue
	ii = 0
	if int32((*TRtree)(unsafe.Pointer(pRtree)).FeCoordType) == RTREE_COORD_REAL32 {
		for cond := true; cond; cond = ii < int32((*TRtree)(unsafe.Pointer(pRtree)).FnDim2) {
			if *(*TRtreeValue)(unsafe.Add(unsafe.Add(p1, 8), uintptr(ii)*4)) < *(*TRtreeValue)(unsafe.Add(unsafe.Add(p2, 8), uintptr(ii)*4)) {
				v1 = *(*TRtreeValue)(unsafe.Add(unsafe.Add(p1, 8), uintptr(ii)*4))
			} else {
				v1 = *(*TRtreeValue)(unsafe.Add(unsafe.Add(p2, 8), uintptr(ii)*4))
			}
			*(*TRtreeValue)(unsafe.Add(unsafe.Add(p1, 8), uintptr(ii)*4)) = v1
			if *(*TRtreeValue)(unsafe.Add(unsafe.Add(p1, 8), uintptr(ii+1)*4)) > *(*TRtreeValue)(unsafe.Add(unsafe.Add(p2, 8), uintptr(ii+1)*4)) {
				v1 = *(*TRtreeValue)(unsafe.Add(unsafe.Add(p1, 8), uintptr(ii+1)*4))
			} else {
				v1 = *(*TRtreeValue)(unsafe.Add(unsafe.Add(p2, 8), uintptr(ii+1)*4))
			}
			*(*TRtreeValue)(unsafe.Add(unsafe.Add(p1, 8), uintptr(ii+1)*4)) = v1
			ii = ii + 2
		}
	} else {
		for cond := true; cond; cond = ii < int32((*TRtree)(unsafe.Pointer(pRtree)).FnDim2) {
			if *(*int32)(unsafe.Add(unsafe.Add(p1, 8), uintptr(ii)*4)) < *(*int32)(unsafe.Add(unsafe.Add(p2, 8), uintptr(ii)*4)) {
				v3 = *(*int32)(unsafe.Add(unsafe.Add(p1, 8), uintptr(ii)*4))
			} else {
				v3 = *(*int32)(unsafe.Add(unsafe.Add(p2, 8), uintptr(ii)*4))
			}
			*(*int32)(unsafe.Add(unsafe.Add(p1, 8), uintptr(ii)*4)) = v3
			if *(*int32)(unsafe.Add(unsafe.Add(p1, 8), uintptr(ii+1)*4)) > *(*int32)(unsafe.Add(unsafe.Add(p2, 8), uintptr(ii+1)*4)) {
				v3 = *(*int32)(unsafe.Add(unsafe.Add(p1, 8), uintptr(ii+1)*4))
			} else {
				v3 = *(*int32)(unsafe.Add(unsafe.Add(p2, 8), uintptr(ii+1)*4))
			}
			*(*int32)(unsafe.Add(unsafe.Add(p1, 8), uintptr(ii+1)*4)) = v3
			ii = ii + 2
		}
	}
}

func _changeTempStorage(tls *libc.TLS, pParse uintptr, zStorageType uintptr) (r int32) {
	var db uintptr
	var ts int32
	ts = _getTempStore(tls, zStorageType)
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	if int32((*Tsqlite3)(unsafe.Pointer(db)).Ftemp_store) == ts {
		return SQLITE_OK
	}
	if _invalidateTempStorage(tls, pParse) != SQLITE_OK {
		return int32(SQLITE_ERROR)
	}
	(*Tsqlite3)(unsafe.Pointer(db)).Ftemp_store = uint8(ts)
	return SQLITE_OK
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

func _deleteCell(tls *libc.TLS, pRtree uintptr, pNode uintptr, iCell int32, iHeight int32) (r int32) {
	var pParent uintptr
	var rc, v1 int32
	v1 = _fixLeafParent(tls, pRtree, pNode)
	rc = v1
	if SQLITE_OK != v1 {
		return rc
	}
	_nodeDeleteCell(tls, pRtree, pNode, iCell)
	pParent = (*TRtreeNode)(unsafe.Pointer(pNode)).FpParent
	if pParent != 0 {
		if _readInt16(tls, (*TRtreeNode)(unsafe.Pointer(pNode)).FzData+2) < ((*TRtree)(unsafe.Pointer(pRtree)).FiNodeSize-4)/int32((*TRtree)(unsafe.Pointer(pRtree)).FnBytesPerCell)/3 {
			rc = _removeNode(tls, pRtree, pNode, iHeight)
		} else {
			rc = _fixBoundingBox(tls, pRtree, pNode)
		}
	}
	return rc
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

func _fts5VocabBestIndexMethod(tls *libc.TLS, pUnused uintptr, pInfo uintptr) (r int32) {
	var i, iTermEq, iTermGe, iTermLe, idxNum, nArg, v2 int32
	var p uintptr
	iTermEq = -int32(1)
	iTermGe = -int32(1)
	iTermLe = -int32(1)
	idxNum = int32((*Tsqlite3_index_info)(unsafe.Pointer(pInfo)).FcolUsed)
	nArg = 0
	_ = pUnused
	i = 0
	for {
		if !(i < (*Tsqlite3_index_info)(unsafe.Pointer(pInfo)).FnConstraint) {
			break
		}
		p = (*Tsqlite3_index_info)(unsafe.Pointer(pInfo)).FaConstraint + uintptr(i)*12
		if int32((*Tsqlite3_index_constraint)(unsafe.Pointer(p)).Fusable) == 0 {
			goto _1
		}
		if (*Tsqlite3_index_constraint)(unsafe.Pointer(p)).FiColumn == 0 && _fts5VocabIsBinary(tls, pInfo, i) != 0 {
			if int32((*Tsqlite3_index_constraint)(unsafe.Pointer(p)).Fop) == 2 {
				iTermEq = i
			}
			if int32((*Tsqlite3_index_constraint)(unsafe.Pointer(p)).Fop) == 8 {
				iTermLe = i
			}
			if int32((*Tsqlite3_index_constraint)(unsafe.Pointer(p)).Fop) == 16 {
				iTermLe = i
			}
			if int32((*Tsqlite3_index_constraint)(unsafe.Pointer(p)).Fop) == 32 {
				iTermGe = i
			}
			if int32((*Tsqlite3_index_constraint)(unsafe.Pointer(p)).Fop) == 4 {
				iTermGe = i
			}
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	if iTermEq >= 0 {
		idxNum = idxNum | 256
		nArg = nArg + 1
		v2 = nArg
		(*(*Tsqlite3_index_constraint_usage)(unsafe.Pointer((*Tsqlite3_index_info)(unsafe.Pointer(pInfo)).FaConstraintUsage + uintptr(iTermEq)*8))).FargvIndex = v2
		(*Tsqlite3_index_info)(unsafe.Pointer(pInfo)).FestimatedCost = libc.Float64FromInt32(100)
	} else {
		(*Tsqlite3_index_info)(unsafe.Pointer(pInfo)).FestimatedCost = libc.Float64FromInt32(1000000)
		if iTermGe >= 0 {
			idxNum = idxNum | 512
			nArg = nArg + 1
			v2 = nArg
			(*(*Tsqlite3_index_constraint_usage)(unsafe.Pointer((*Tsqlite3_index_info)(unsafe.Pointer(pInfo)).FaConstraintUsage + uintptr(iTermGe)*8))).FargvIndex = v2
			(*Tsqlite3_index_info)(unsafe.Pointer(pInfo)).FestimatedCost = (*Tsqlite3_index_info)(unsafe.Pointer(pInfo)).FestimatedCost / libc.Float64FromInt32(2)
		}
		if iTermLe >= 0 {
			idxNum = idxNum | 1024
			nArg = nArg + 1
			v2 = nArg
			(*(*Tsqlite3_index_constraint_usage)(unsafe.Pointer((*Tsqlite3_index_info)(unsafe.Pointer(pInfo)).FaConstraintUsage + uintptr(iTermLe)*8))).FargvIndex = v2
			(*Tsqlite3_index_info)(unsafe.Pointer(pInfo)).FestimatedCost = (*Tsqlite3_index_info)(unsafe.Pointer(pInfo)).FestimatedCost / libc.Float64FromInt32(2)
		}
	}
	if (*Tsqlite3_index_info)(unsafe.Pointer(pInfo)).FnOrderBy == 1 && (*(*Tsqlite3_index_orderby)(unsafe.Pointer((*Tsqlite3_index_info)(unsafe.Pointer(pInfo)).FaOrderBy))).FiColumn == 0 && int32((*(*Tsqlite3_index_orderby)(unsafe.Pointer((*Tsqlite3_index_info)(unsafe.Pointer(pInfo)).FaOrderBy))).Fdesc) == 0 {
		(*Tsqlite3_index_info)(unsafe.Pointer(pInfo)).ForderByConsumed = int32(1)
	}
	(*Tsqlite3_index_info)(unsafe.Pointer(pInfo)).FidxNum = idxNum
	return SQLITE_OK
}

func _jsonEachBestIndex(tls *libc.TLS, tab uintptr, pIdxInfo uintptr) (r int32) {
	var aIdx [2]int32
	var i, iCol, iMask, idxMask, unusableMask, v1 int32
	var pConstraint uintptr
	unusableMask = 0
	idxMask = 0
	_ = tab
	v1 = int32(-1)
	aIdx[int32(1)] = v1
	aIdx[0] = v1
	pConstraint = (*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FaConstraint
	i = 0
	for {
		if !(i < (*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FnConstraint) {
			break
		}
		if (*Tsqlite3_index_constraint)(unsafe.Pointer(pConstraint)).FiColumn < 8 {
			goto _2
		}
		iCol = (*Tsqlite3_index_constraint)(unsafe.Pointer(pConstraint)).FiColumn - 8
		iMask = int32(1) << iCol
		if int32((*Tsqlite3_index_constraint)(unsafe.Pointer(pConstraint)).Fusable) == 0 {
			unusableMask = unusableMask | iMask
		} else {
			if int32((*Tsqlite3_index_constraint)(unsafe.Pointer(pConstraint)).Fop) == 2 {
				aIdx[iCol] = i
				idxMask = idxMask | iMask
			}
		}
		goto _2
	_2:
		;
		i = i + 1
		pConstraint += 12
	}
	if (*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FnOrderBy > 0 && (*(*Tsqlite3_index_orderby)(unsafe.Pointer((*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FaOrderBy))).FiColumn < 0 && int32((*(*Tsqlite3_index_orderby)(unsafe.Pointer((*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FaOrderBy))).Fdesc) == 0 {
		(*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).ForderByConsumed = int32(1)
	}
	if unusableMask & ^idxMask != 0 {
		return int32(SQLITE_CONSTRAINT)
	}
	if aIdx[0] < 0 {
		(*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FidxNum = 0
	} else {
		(*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FestimatedCost = float64(1)
		i = aIdx[0]
		(*(*Tsqlite3_index_constraint_usage)(unsafe.Pointer((*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FaConstraintUsage + uintptr(i)*8))).FargvIndex = int32(1)
		(*(*Tsqlite3_index_constraint_usage)(unsafe.Pointer((*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FaConstraintUsage + uintptr(i)*8))).Fomit = uint8(1)
		if aIdx[int32(1)] < 0 {
			(*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FidxNum = int32(1)
		} else {
			i = aIdx[int32(1)]
			(*(*Tsqlite3_index_constraint_usage)(unsafe.Pointer((*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FaConstraintUsage + uintptr(i)*8))).FargvIndex = int32(2)
			(*(*Tsqlite3_index_constraint_usage)(unsafe.Pointer((*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FaConstraintUsage + uintptr(i)*8))).Fomit = uint8(1)
			(*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FidxNum = int32(3)
		}
	}
	return SQLITE_OK
}

func _nodeGetCoord(tls *libc.TLS, pRtree uintptr, pNode uintptr, iCell int32, iCoord int32, pCoord unsafe.Pointer) {
	_readCoord(tls, (*TRtreeNode)(unsafe.Pointer(pNode)).FzData+uintptr(int32(12)+int32((*TRtree)(unsafe.Pointer(pRtree)).FnBytesPerCell)*iCell+int32(4)*iCoord), pCoord)
}

func _nodeHash(tls *libc.TLS, iNode Ti64) (r uint32) {
	return uint32(iNode) % 97
}

func _nodeInsertCell(tls *libc.TLS, pRtree uintptr, pNode uintptr, pCell uintptr) (r int32) {
	var nCell, nMaxCell int32
	nMaxCell = ((*TRtree)(unsafe.Pointer(pRtree)).FiNodeSize - 4) / int32((*TRtree)(unsafe.Pointer(pRtree)).FnBytesPerCell)
	nCell = _readInt16(tls, (*TRtreeNode)(unsafe.Pointer(pNode)).FzData+2)
	if nCell < nMaxCell {
		_nodeOverwriteCell(tls, pRtree, pNode, unsafe.Pointer(pCell), nCell)
		_writeInt16(tls, (*TRtreeNode)(unsafe.Pointer(pNode)).FzData+2, nCell+1)
		(*TRtreeNode)(unsafe.Pointer(pNode)).FisDirty = int32(1)
	}
	return libc.BoolInt32(nCell == nMaxCell)
}

func _nodeOverwriteCell(tls *libc.TLS, pRtree uintptr, pNode uintptr, pCell unsafe.Pointer, iCell int32) {
	var ii int32
	var p uintptr
	p = (*TRtreeNode)(unsafe.Pointer(pNode)).FzData + uintptr(int32(4)+int32((*TRtree)(unsafe.Pointer(pRtree)).FnBytesPerCell)*iCell)
	p = p + uintptr(_writeInt64(tls, p, *(*Ti64)(pCell)))
	ii = 0
	for {
		if !(ii < int32((*TRtree)(unsafe.Pointer(pRtree)).FnDim2)) {
			break
		}
		p = p + uintptr(_writeCoord(tls, p, unsafe.Add(unsafe.Add(pCell, 8), uintptr(ii)*4)))
		goto _1
	_1:
		;
		ii = ii + 1
	}
	(*TRtreeNode)(unsafe.Pointer(pNode)).FisDirty = int32(1)
}

func _pcache1Pagecount(tls *libc.TLS, p uintptr) (r int32) {
	var n int32
	var pCache uintptr
	pCache = p
	Xsqlite3_mutex_enter(tls, (*TPGroup)(unsafe.Pointer((*TPCache1)(unsafe.Pointer(pCache)).FpGroup)).Fmutex)
	n = int32((*TPCache1)(unsafe.Pointer(pCache)).FnPage)
	Xsqlite3_mutex_leave(tls, (*TPGroup)(unsafe.Pointer((*TPCache1)(unsafe.Pointer(pCache)).FpGroup)).Fmutex)
	return n
}

func _posixOpen(tls *libc.TLS, zFile uintptr, flags int32, mode int32) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	return libc.Xopen(tls, zFile, flags, libc.VaList(bp+8, mode))
}

func _rtreeClose(tls *libc.TLS, cur uintptr) (r int32) {
	var pCsr, pRtree uintptr
	pRtree = (*Tsqlite3_vtab_cursor)(unsafe.Pointer(cur)).FpVtab
	pCsr = cur
	_resetCursor(tls, pCsr)
	Xsqlite3_finalize(tls, (*TRtreeCursor)(unsafe.Pointer(pCsr)).FpReadAux)
	Xsqlite3_free(tls, pCsr)
	(*TRtree)(unsafe.Pointer(pRtree)).FnCursor = (*TRtree)(unsafe.Pointer(pRtree)).FnCursor - 1
	if (*TRtree)(unsafe.Pointer(pRtree)).FnCursor == 0 && int32((*TRtree)(unsafe.Pointer(pRtree)).FinWrTrans) == 0 {
		_nodeBlobReset(tls, pRtree)
	}
	return SQLITE_OK
}

func _rtreeSearchPointCompare(tls *libc.TLS, pA uintptr, pB uintptr) (r int32) {
	if (*TRtreeSearchPoint)(unsafe.Pointer(pA)).FrScore < (*TRtreeSearchPoint)(unsafe.Pointer(pB)).FrScore {
		return -int32(1)
	}
	if (*TRtreeSearchPoint)(unsafe.Pointer(pA)).FrScore > (*TRtreeSearchPoint)(unsafe.Pointer(pB)).FrScore {
		return int32(1)
	}
	if int32((*TRtreeSearchPoint)(unsafe.Pointer(pA)).FiLevel) < int32((*TRtreeSearchPoint)(unsafe.Pointer(pB)).FiLevel) {
		return -int32(1)
	}
	if int32((*TRtreeSearchPoint)(unsafe.Pointer(pA)).FiLevel) > int32((*TRtreeSearchPoint)(unsafe.Pointer(pB)).FiLevel) {
		return int32(1)
	}
	return 0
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

func _sqlite3BtreeEnterAll(tls *libc.TLS, db uintptr) {
	if int32((*Tsqlite3)(unsafe.Pointer(db)).FnoSharedCache) == 0 {
		_btreeEnterAll(tls, db)
	}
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

func _sqlite3BtreeLeaveAll(tls *libc.TLS, db uintptr) {
	if int32((*Tsqlite3)(unsafe.Pointer(db)).FnoSharedCache) == 0 {
		_btreeLeaveAll(tls, db)
	}
}

func _sqlite3BtreeTxnState(tls *libc.TLS, p uintptr) (r int32) {
	var v1 int32
	if p != 0 {
		v1 = int32((*TBtree)(unsafe.Pointer(p)).FinTrans)
	} else {
		v1 = 0
	}
	return v1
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

func _sqlite3MemCompare(tls *libc.TLS, pMem1 uintptr, pMem2 uintptr, pColl uintptr) (r int32) {
	var combined_flags, f1, f2 int32
	f1 = int32((*TMem)(unsafe.Pointer(pMem1)).Fflags)
	f2 = int32((*TMem)(unsafe.Pointer(pMem2)).Fflags)
	combined_flags = f1 | f2
	if combined_flags&1 != 0 {
		return f2&1 - f1&1
	}
	if combined_flags&int32(44) != 0 {
		if f1&f2&int32(36) != 0 {
			if *(*Ti64)(unsafe.Pointer(pMem1)) < *(*Ti64)(unsafe.Pointer(pMem2)) {
				return -int32(1)
			}
			if *(*Ti64)(unsafe.Pointer(pMem1)) > *(*Ti64)(unsafe.Pointer(pMem2)) {
				return int32(1)
			}
			return 0
		}
		if f1&f2&8 != 0 {
			if *(*float64)(unsafe.Pointer(pMem1)) < *(*float64)(unsafe.Pointer(pMem2)) {
				return -int32(1)
			}
			if *(*float64)(unsafe.Pointer(pMem1)) > *(*float64)(unsafe.Pointer(pMem2)) {
				return int32(1)
			}
			return 0
		}
		if f1&int32(36) != 0 {
			if f2&8 != 0 {
				return _sqlite3IntFloatCompare(tls, *(*Ti64)(unsafe.Pointer(pMem1)), *(*float64)(unsafe.Pointer(pMem2)))
			} else {
				if f2&int32(36) != 0 {
					if *(*Ti64)(unsafe.Pointer(pMem1)) < *(*Ti64)(unsafe.Pointer(pMem2)) {
						return -int32(1)
					}
					if *(*Ti64)(unsafe.Pointer(pMem1)) > *(*Ti64)(unsafe.Pointer(pMem2)) {
						return int32(1)
					}
					return 0
				} else {
					return -int32(1)
				}
			}
		}
		if f1&8 != 0 {
			if f2&int32(36) != 0 {
				return -_sqlite3IntFloatCompare(tls, *(*Ti64)(unsafe.Pointer(pMem2)), *(*float64)(unsafe.Pointer(pMem1)))
			} else {
				return -int32(1)
			}
		}
		return int32(1)
	}
	if combined_flags&2 != 0 {
		if f1&2 == 0 {
			return int32(1)
		}
		if f2&2 == 0 {
			return -int32(1)
		}
		if pColl != 0 {
			return _vdbeCompareMemString(tls, pMem1, pMem2, pColl, nil)
		}
	}
	return _sqlite3BlobCompare(tls, pMem1, pMem2)
}

func _sqlite3VdbeBooleanValue(tls *libc.TLS, pMem uintptr, ifNull int32) (r int32) {
	if int32((*TMem)(unsafe.Pointer(pMem)).Fflags)&int32(36) != 0 {
		return libc.BoolInt32(*(*Ti64)(unsafe.Pointer(pMem)) != 0)
	}
	if int32((*TMem)(unsafe.Pointer(pMem)).Fflags)&1 != 0 {
		return ifNull
	}
	return libc.BoolInt32(_sqlite3VdbeRealValue(tls, pMem) != float64(0))
}

func _unixCurrentTime(tls *libc.TLS, NotUsed uintptr, prNow uintptr) (r int32) {
	var i Tsqlite3_int64
	var rc int32
	i = 0
	_ = NotUsed
	rc = _unixCurrentTimeInt64__ccgo_gp(tls, uintptr(0), unsafe.Pointer(&i))
	*(*float64)(unsafe.Pointer(prNow)) = float64(i) / float64(8.64e+07)
	return rc
}

func _writeInt16(tls *libc.TLS, p uintptr, i int32) {
	*(*Tu8)(unsafe.Pointer(p)) = uint8(i >> 8 & 255)
	*(*Tu8)(unsafe.Pointer(p + 1)) = uint8(i >> 0 & 255)
}

func _rtreeLeafConstraint(tls *libc.TLS, p uintptr, eInt int32, pCellData uintptr, peWithin unsafe.Pointer) {
	var bp uint32
	var xN TRtreeDValue
	var v1 Tsqlite3_rtree_dbl
	var _ TRtreeCoord
	pCellData = pCellData + uintptr(int32(8)+(*TRtreeConstraint)(unsafe.Pointer(p)).FiCoord*4)
	*(*[4]byte)(unsafe.Pointer(&bp)) = *(*[4]byte)(unsafe.Pointer(pCellData))
	*(*Tu32)(unsafe.Pointer(&*(*TRtreeCoord)(unsafe.Pointer(&bp)))) = *(*Tu32)(unsafe.Pointer(&*(*TRtreeCoord)(unsafe.Pointer(&bp))))>>int32(24)&255 | *(*Tu32)(unsafe.Pointer(&*(*TRtreeCoord)(unsafe.Pointer(&bp))))>>int32(8)&65280 | *(*Tu32)(unsafe.Pointer(&*(*TRtreeCoord)(unsafe.Pointer(&bp))))&255<<24 | *(*Tu32)(unsafe.Pointer(&*(*TRtreeCoord)(unsafe.Pointer(&bp))))&65280<<8
	if eInt != 0 {
		v1 = float64(*(*int32)(unsafe.Pointer(&*(*TRtreeCoord)(unsafe.Pointer(&bp)))))
	} else {
		v1 = float64(*(*TRtreeValue)(unsafe.Pointer(&*(*TRtreeCoord)(unsafe.Pointer(&bp)))))
	}
	xN = v1
	switch (*TRtreeConstraint)(unsafe.Pointer(p)).Fop {
	case int32(RTREE_TRUE):
		return
	case int32(RTREE_FALSE):
	case int32(RTREE_LE):
		if xN <= *(*TRtreeDValue)(unsafe.Pointer(p + 8)) {
			return
		}
	case int32(RTREE_LT):
		if xN < *(*TRtreeDValue)(unsafe.Pointer(p + 8)) {
			return
		}
	case int32(RTREE_GE):
		if xN >= *(*TRtreeDValue)(unsafe.Pointer(p + 8)) {
			return
		}
	case int32(RTREE_GT):
		if xN > *(*TRtreeDValue)(unsafe.Pointer(p + 8)) {
			return
		}
	default:
		if xN == *(*TRtreeDValue)(unsafe.Pointer(p + 8)) {
			return
		}
		break
	}
	*(*int32)(peWithin) = NOT_WITHIN
}

func _rtreeNonleafConstraint(tls *libc.TLS, p uintptr, eInt int32, pCellData uintptr, peWithin unsafe.Pointer) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var val, v1 Tsqlite3_rtree_dbl
	var _ TRtreeCoord
	var _ TRtreeCoord
	var _ TRtreeCoord
	var _ TRtreeCoord
	pCellData = pCellData + uintptr(int32(8)+int32(4)*((*TRtreeConstraint)(unsafe.Pointer(p)).FiCoord&254))
	switch (*TRtreeConstraint)(unsafe.Pointer(p)).Fop {
	case int32(RTREE_TRUE):
		return
	case int32(RTREE_FALSE):
	case int32(RTREE_EQ):
		libc.Xmemcpy(tls, bp, pCellData, uint64(4))
		*(*Tu32)(unsafe.Pointer(&*(*TRtreeCoord)(unsafe.Pointer(bp)))) = *(*Tu32)(unsafe.Pointer(&*(*TRtreeCoord)(unsafe.Pointer(bp))))>>int32(24)&255 | *(*Tu32)(unsafe.Pointer(&*(*TRtreeCoord)(unsafe.Pointer(bp))))>>int32(8)&65280 | *(*Tu32)(unsafe.Pointer(&*(*TRtreeCoord)(unsafe.Pointer(bp))))&255<<24 | *(*Tu32)(unsafe.Pointer(&*(*TRtreeCoord)(unsafe.Pointer(bp))))&65280<<8
		if eInt != 0 {
			v1 = float64(*(*int32)(unsafe.Pointer(&*(*TRtreeCoord)(unsafe.Pointer(bp)))))
		} else {
			v1 = float64(*(*TRtreeValue)(unsafe.Pointer(&*(*TRtreeCoord)(unsafe.Pointer(bp)))))
		}
		val = v1
		if *(*TRtreeDValue)(unsafe.Pointer(p + 8)) >= val {
			pCellData = pCellData + 4
			libc.Xmemcpy(tls, bp+4, pCellData, uint64(4))
			*(*Tu32)(unsafe.Pointer(&*(*TRtreeCoord)(unsafe.Pointer(bp + 4)))) = *(*Tu32)(unsafe.Pointer(&*(*TRtreeCoord)(unsafe.Pointer(bp + 4))))>>int32(24)&255 | *(*Tu32)(unsafe.Pointer(&*(*TRtreeCoord)(unsafe.Pointer(bp + 4))))>>int32(8)&65280 | *(*Tu32)(unsafe.Pointer(&*(*TRtreeCoord)(unsafe.Pointer(bp + 4))))&255<<24 | *(*Tu32)(unsafe.Pointer(&*(*TRtreeCoord)(unsafe.Pointer(bp + 4))))&65280<<8
			if eInt != 0 {
				v1 = float64(*(*int32)(unsafe.Pointer(&*(*TRtreeCoord)(unsafe.Pointer(bp + 4)))))
			} else {
				v1 = float64(*(*TRtreeValue)(unsafe.Pointer(&*(*TRtreeCoord)(unsafe.Pointer(bp + 4)))))
			}
			val = v1
			if *(*TRtreeDValue)(unsafe.Pointer(p + 8)) <= val {
				return
			}
		}
	case int32(RTREE_LE):
		fallthrough
	case int32(RTREE_LT):
		libc.Xmemcpy(tls, bp+8, pCellData, uint64(4))
		*(*Tu32)(unsafe.Pointer(&*(*TRtreeCoord)(unsafe.Pointer(bp + 8)))) = *(*Tu32)(unsafe.Pointer(&*(*TRtreeCoord)(unsafe.Pointer(bp + 8))))>>int32(24)&255 | *(*Tu32)(unsafe.Pointer(&*(*TRtreeCoord)(unsafe.Pointer(bp + 8))))>>int32(8)&65280 | *(*Tu32)(unsafe.Pointer(&*(*TRtreeCoord)(unsafe.Pointer(bp + 8))))&255<<24 | *(*Tu32)(unsafe.Pointer(&*(*TRtreeCoord)(unsafe.Pointer(bp + 8))))&65280<<8
		if eInt != 0 {
			v1 = float64(*(*int32)(unsafe.Pointer(&*(*TRtreeCoord)(unsafe.Pointer(bp + 8)))))
		} else {
			v1 = float64(*(*TRtreeValue)(unsafe.Pointer(&*(*TRtreeCoord)(unsafe.Pointer(bp + 8)))))
		}
		val = v1
		if *(*TRtreeDValue)(unsafe.Pointer(p + 8)) >= val {
			return
		}
	default:
		pCellData = pCellData + 4
		libc.Xmemcpy(tls, bp+12, pCellData, uint64(4))
		*(*Tu32)(unsafe.Pointer(&*(*TRtreeCoord)(unsafe.Pointer(bp + 12)))) = *(*Tu32)(unsafe.Pointer(&*(*TRtreeCoord)(unsafe.Pointer(bp + 12))))>>int32(24)&255 | *(*Tu32)(unsafe.Pointer(&*(*TRtreeCoord)(unsafe.Pointer(bp + 12))))>>int32(8)&65280 | *(*Tu32)(unsafe.Pointer(&*(*TRtreeCoord)(unsafe.Pointer(bp + 12))))&255<<24 | *(*Tu32)(unsafe.Pointer(&*(*TRtreeCoord)(unsafe.Pointer(bp + 12))))&65280<<8
		if eInt != 0 {
			v1 = float64(*(*int32)(unsafe.Pointer(&*(*TRtreeCoord)(unsafe.Pointer(bp + 12)))))
		} else {
			v1 = float64(*(*TRtreeValue)(unsafe.Pointer(&*(*TRtreeCoord)(unsafe.Pointer(bp + 12)))))
		}
		val = v1
		if *(*TRtreeDValue)(unsafe.Pointer(p + 8)) <= val {
			return
		}
		break
	}
	*(*int32)(peWithin) = NOT_WITHIN
}

func Xsqlite3_expired(tls *libc.TLS, pStmt uintptr) (r int32) {
	var iRet int32
	var p uintptr
	iRet = int32(1)
	if pStmt != 0 {
		p = pStmt
		Xsqlite3_mutex_enter(tls, (*Tsqlite3)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).Fdb)).Fmutex)
		iRet = int32(Tbft(*(*uint16)(unsafe.Pointer(p + 200)) & 0x3 >> 0))
		Xsqlite3_mutex_leave(tls, (*Tsqlite3)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).Fdb)).Fmutex)
	}
	return iRet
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

func _geopolyBBoxStep(tls *libc.TLS, context uintptr, argc int32, argv uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var pBBox uintptr
	var rc int32
	var _ [4]TRtreeCoord
	rc = SQLITE_OK
	_ = argc
	_geopolyBBox(tls, context, *(*uintptr)(unsafe.Pointer(argv)), bp, unsafe.Pointer(&rc))
	if rc == SQLITE_OK {
		pBBox = Xsqlite3_aggregate_context(tls, context, int32(20))
		if pBBox == 0 {
			return
		}
		if libc.AtomicLoadPInt32(pBBox) == 0 {
			libc.AtomicStorePInt32(pBBox, int32(1))
			libc.Xmemcpy(tls, pBBox+4, bp, uint64(16))
		} else {
			if *(*TRtreeValue)(unsafe.Pointer(bp)) < *(*TRtreeValue)(unsafe.Pointer(pBBox + 4)) {
				*(*TRtreeCoord)(unsafe.Pointer(pBBox + 4)) = (*(*[4]TRtreeCoord)(unsafe.Pointer(bp)))[0]
			}
			if *(*TRtreeValue)(unsafe.Pointer(bp + 1*4)) > *(*TRtreeValue)(unsafe.Pointer(pBBox + 4 + 1*4)) {
				*(*TRtreeCoord)(unsafe.Pointer(pBBox + 4 + 1*4)) = (*(*[4]TRtreeCoord)(unsafe.Pointer(bp)))[int32(1)]
			}
			if *(*TRtreeValue)(unsafe.Pointer(bp + 2*4)) < *(*TRtreeValue)(unsafe.Pointer(pBBox + 4 + 2*4)) {
				*(*TRtreeCoord)(unsafe.Pointer(pBBox + 4 + 2*4)) = (*(*[4]TRtreeCoord)(unsafe.Pointer(bp)))[int32(2)]
			}
			if *(*TRtreeValue)(unsafe.Pointer(bp + 3*4)) > *(*TRtreeValue)(unsafe.Pointer(pBBox + 4 + 3*4)) {
				*(*TRtreeCoord)(unsafe.Pointer(pBBox + 4 + 3*4)) = (*(*[4]TRtreeCoord)(unsafe.Pointer(bp)))[int32(3)]
			}
		}
	}
}

func _resetCursor(tls *libc.TLS, pCsr uintptr) {
	var i, ii int32
	var pInfo, pRtree, pStmt uintptr
	pRtree = (*TRtreeCursor)(unsafe.Pointer(pCsr)).Fbase.FpVtab
	if (*TRtreeCursor)(unsafe.Pointer(pCsr)).FaConstraint != 0 {
		i = 0
		for {
			if !(i < (*TRtreeCursor)(unsafe.Pointer(pCsr)).FnConstraint) {
				break
			}
			pInfo = (*(*TRtreeConstraint)(unsafe.Pointer((*TRtreeCursor)(unsafe.Pointer(pCsr)).FaConstraint + uintptr(i)*24))).FpInfo
			if pInfo != 0 {
				if (*Tsqlite3_rtree_query_info)(unsafe.Pointer(pInfo)).FxDelUser != 0 {
					(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_rtree_query_info)(unsafe.Pointer(pInfo)).FxDelUser})))(tls, (*Tsqlite3_rtree_query_info)(unsafe.Pointer(pInfo)).FpUser)
				}
				Xsqlite3_free(tls, pInfo)
			}
			goto _1
		_1:
			;
			i = i + 1
		}
		Xsqlite3_free(tls, (*TRtreeCursor)(unsafe.Pointer(pCsr)).FaConstraint)
		(*TRtreeCursor)(unsafe.Pointer(pCsr)).FaConstraint = uintptr(0)
	}
	ii = 0
	for {
		if !(ii < 5) {
			break
		}
		_nodeRelease(tls, pRtree, *(*uintptr)(unsafe.Pointer(pCsr + 88 + uintptr(ii)*8)))
		goto _2
	_2:
		;
		ii = ii + 1
	}
	Xsqlite3_free(tls, (*TRtreeCursor)(unsafe.Pointer(pCsr)).FaPoint)
	pStmt = (*TRtreeCursor)(unsafe.Pointer(pCsr)).FpReadAux
	*(*[296]byte)(unsafe.Pointer(pCsr)) = [296]byte{}
	(*TRtreeCursor)(unsafe.Pointer(pCsr)).Fbase.FpVtab = pRtree
	(*TRtreeCursor)(unsafe.Pointer(pCsr)).FpReadAux = pStmt
	Xsqlite3_reset(tls, pStmt)
}

func _rtreeValueDown(tls *libc.TLS, v uintptr) (r TRtreeValue) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var d float64
	var v1 uint32
	var _ float32
	var _ uint32
	d = Xsqlite3_value_double(tls, v)
	*(*float32)(unsafe.Pointer(bp)) = float32(d)
	if float64(*(*float32)(unsafe.Pointer(bp))) > d {
		libc.Xmemcpy(tls, bp+4, bp, uint64(4))
		if *(*uint32)(unsafe.Pointer(bp + 4))&2147483648 != 0 {
			v1 = *(*uint32)(unsafe.Pointer(bp + 4)) + 1
		} else {
			v1 = *(*uint32)(unsafe.Pointer(bp + 4)) - 1
		}
		*(*uint32)(unsafe.Pointer(bp + 4)) = v1
		libc.Xmemcpy(tls, bp, bp+4, uint64(4))
	}
	return *(*float32)(unsafe.Pointer(bp))
}

func _rtreeValueUp(tls *libc.TLS, v uintptr) (r TRtreeValue) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var d float64
	var v1 uint32
	var _ float32
	var _ uint32
	d = Xsqlite3_value_double(tls, v)
	*(*float32)(unsafe.Pointer(bp)) = float32(d)
	if float64(*(*float32)(unsafe.Pointer(bp))) < d {
		libc.Xmemcpy(tls, bp+4, bp, uint64(4))
		if *(*uint32)(unsafe.Pointer(bp + 4))&2147483648 != 0 {
			v1 = *(*uint32)(unsafe.Pointer(bp + 4)) - 1
		} else {
			v1 = *(*uint32)(unsafe.Pointer(bp + 4)) + 1
		}
		*(*uint32)(unsafe.Pointer(bp + 4)) = v1
		libc.Xmemcpy(tls, bp, bp+4, uint64(4))
	}
	return *(*float32)(unsafe.Pointer(bp))
}

func _sqlite3CollapseDatabaseArray(tls *libc.TLS, db uintptr) {
	var i, j, v2 int32
	var pDb uintptr
	v2 = int32(2)
	j = v2
	i = v2
	for {
		if !(i < (*Tsqlite3)(unsafe.Pointer(db)).FnDb) {
			break
		}
		pDb = (*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(i)*32
		if (*TDb)(unsafe.Pointer(pDb)).FpBt == 0 {
			_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), (*TDb)(unsafe.Pointer(pDb)).FzDbSName)
			(*TDb)(unsafe.Pointer(pDb)).FzDbSName = uintptr(0)
			goto _1
		}
		if j < i {
			*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(j)*32)) = *(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(i)*32))
		}
		j = j + 1
		goto _1
	_1:
		;
		i = i + 1
	}
	(*Tsqlite3)(unsafe.Pointer(db)).FnDb = j
	if (*Tsqlite3)(unsafe.Pointer(db)).FnDb <= 2 && (*Tsqlite3)(unsafe.Pointer(db)).FaDb != db+704 {
		libc.Xmemcpy(tls, db+704, (*Tsqlite3)(unsafe.Pointer(db)).FaDb, uint64(64))
		_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), (*Tsqlite3)(unsafe.Pointer(db)).FaDb)
		(*Tsqlite3)(unsafe.Pointer(db)).FaDb = db + 704
	}
}

func _sqlite3Utf16to8(tls *libc.TLS, db uintptr, z uintptr, nByte int32, enc Tu8) (r uintptr) {
	bp := tls.Alloc(64)
	defer tls.Free(64)
	var _ TMem
	*(*[56]byte)(unsafe.Pointer(bp)) = [56]byte{}
	(*(*TMem)(unsafe.Pointer(bp))).Fdb = db
	_sqlite3VdbeMemSetStr(tls, bp, z, int64(nByte), enc, uintptr(0))
	_sqlite3VdbeChangeEncoding(tls, bp, int32(SQLITE_UTF8))
	if (*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed != 0 {
		_sqlite3VdbeMemRelease(tls, bp)
		(*(*TMem)(unsafe.Pointer(bp))).Fz = uintptr(0)
	}
	return (*(*TMem)(unsafe.Pointer(bp))).Fz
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

type TSrcList = struct {
	F__ccgo_align [0]uint64
	FnSrc         int32
	FnAlloc       Tu32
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

type Tsqlite3StatValueType = int64

func Xsqlite3_interrupt(tls *libc.TLS, db uintptr) {
	libc.AtomicStoreNInt32(db+440, int32(1), int32(0))
}

func Xsqlite3_result_subtype(tls *libc.TLS, pCtx uintptr, eSubtype uint32) {
	var pOut, v1 uintptr
	pOut = (*Tsqlite3_context)(unsafe.Pointer(pCtx)).FpOut
	(*TMem)(unsafe.Pointer(pOut)).FeSubtype = uint8(eSubtype & 255)
	v1 = pOut + 20
	*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) | int32(2048))
}

func Xsqlite3_vtab_collation(tls *libc.TLS, pIdxInfo uintptr, iCons int32) (r uintptr) {
	var iTerm int32
	var pC, pHidden, pX, zRet, v1 uintptr
	pHidden = pIdxInfo + 1*96
	zRet = uintptr(0)
	if iCons >= 0 && iCons < (*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FnConstraint {
		pC = uintptr(0)
		iTerm = (*(*Tsqlite3_index_constraint)(unsafe.Pointer((*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FaConstraint + uintptr(iCons)*12))).FiTermOffset
		pX = (*TWhereTerm)(unsafe.Pointer(_termFromWhereClause(tls, (*THiddenIndexInfo)(unsafe.Pointer(pHidden)).FpWC, iTerm))).FpExpr
		if (*TExpr)(unsafe.Pointer(pX)).FpLeft != 0 {
			pC = _sqlite3ExprCompareCollSeq(tls, (*THiddenIndexInfo)(unsafe.Pointer(pHidden)).FpParse, unsafe.Pointer(pX))
		}
		if pC != 0 {
			v1 = (*TCollSeq)(unsafe.Pointer(pC)).FzName
		} else {
			v1 = uintptr(unsafe.Pointer(&_sqlite3StrBINARY))
		}
		zRet = v1
	}
	return zRet
}

func Xsqlite3_vtab_rhs_value(tls *libc.TLS, pIdxInfo uintptr, iCons int32, ppVal uintptr) (r int32) {
	var pH, pTerm, pVal uintptr
	var rc int32
	pH = pIdxInfo + 1*96
	pVal = uintptr(0)
	rc = SQLITE_OK
	if iCons < 0 || iCons >= (*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FnConstraint {
		rc = _sqlite3MisuseError(tls, int32(174731))
	} else {
		if *(*uintptr)(unsafe.Pointer(pH + 32 + uintptr(iCons)*8)) == 0 {
			pTerm = _termFromWhereClause(tls, (*THiddenIndexInfo)(unsafe.Pointer(pH)).FpWC, (*(*Tsqlite3_index_constraint)(unsafe.Pointer((*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FaConstraint + uintptr(iCons)*12))).FiTermOffset)
			rc = _sqlite3ValueFromExpr(tls, (*TParse)(unsafe.Pointer((*THiddenIndexInfo)(unsafe.Pointer(pH)).FpParse)).Fdb, (*TExpr)(unsafe.Pointer((*TWhereTerm)(unsafe.Pointer(pTerm)).FpExpr)).FpRight, (*Tsqlite3)(unsafe.Pointer((*TParse)(unsafe.Pointer((*THiddenIndexInfo)(unsafe.Pointer(pH)).FpParse)).Fdb)).Fenc, uint8(SQLITE_AFF_BLOB), unsafe.Pointer(pH+32+uintptr(iCons)*8))
		}
		pVal = *(*uintptr)(unsafe.Pointer(pH + 32 + uintptr(iCons)*8))
	}
	*(*uintptr)(unsafe.Pointer(ppVal)) = pVal
	if rc == SQLITE_OK && pVal == 0 {
		rc = int32(SQLITE_NOTFOUND)
	}
	return rc
}

func _btreeEnterAll(tls *libc.TLS, db uintptr) {
	var i int32
	var p uintptr
	var skipOk Tu8
	skipOk = uint8(1)
	i = 0
	for {
		if !(i < (*Tsqlite3)(unsafe.Pointer(db)).FnDb) {
			break
		}
		p = (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(i)*32))).FpBt
		if p != 0 && (*TBtree)(unsafe.Pointer(p)).Fsharable != 0 {
			_sqlite3BtreeEnter(tls, p)
			skipOk = uint8(0)
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	(*Tsqlite3)(unsafe.Pointer(db)).FnoSharedCache = skipOk
}

func _btreeLeaveAll(tls *libc.TLS, db uintptr) {
	var i int32
	var p uintptr
	i = 0
	for {
		if !(i < (*Tsqlite3)(unsafe.Pointer(db)).FnDb) {
			break
		}
		p = (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(i)*32))).FpBt
		if p != 0 {
			_sqlite3BtreeLeave(tls, p)
		}
		goto _1
	_1:
		;
		i = i + 1
	}
}

func _callFinaliser(tls *libc.TLS, db uintptr, offset int32) {
	var aVTrans, p, pVTab, x uintptr
	var i int32
	if (*Tsqlite3)(unsafe.Pointer(db)).FaVTrans != 0 {
		aVTrans = (*Tsqlite3)(unsafe.Pointer(db)).FaVTrans
		(*Tsqlite3)(unsafe.Pointer(db)).FaVTrans = uintptr(0)
		i = 0
		for {
			if !(i < (*Tsqlite3)(unsafe.Pointer(db)).FnVTrans) {
				break
			}
			pVTab = *(*uintptr)(unsafe.Pointer(aVTrans + uintptr(i)*8))
			p = (*TVTable)(unsafe.Pointer(pVTab)).FpVtab
			if p != 0 {
				x = *(*uintptr)(unsafe.Pointer((*Tsqlite3_vtab)(unsafe.Pointer(p)).FpModule + uintptr(offset)))
				if x != 0 {
					(*(*func(*libc.TLS, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{x})))(tls, p)
				}
			}
			(*TVTable)(unsafe.Pointer(pVTab)).FiSavepoint = 0
			_sqlite3VtabUnlock(tls, pVTab)
			goto _1
		_1:
			;
			i = i + 1
		}
		_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), aVTrans)
		(*Tsqlite3)(unsafe.Pointer(db)).FnVTrans = 0
	}
}

func _closeCursorsInFrame(tls *libc.TLS, p uintptr) {
	var i int32
	var pC uintptr
	i = 0
	for {
		if !(i < (*TVdbe)(unsafe.Pointer(p)).FnCursor) {
			break
		}
		pC = *(*uintptr)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FapCsr + uintptr(i)*8))
		if pC != 0 {
			_sqlite3VdbeFreeCursorNN(tls, p, pC)
			*(*uintptr)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FapCsr + uintptr(i)*8)) = uintptr(0)
		}
		goto _1
	_1:
		;
		i = i + 1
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

func _createFunctionApi(tls *libc.TLS, db uintptr, zFunc uintptr, nArg int32, enc int32, p uintptr, __ccgo_fp_xSFunc uintptr, __ccgo_fp_xStep uintptr, __ccgo_fp_xFinal uintptr, __ccgo_fp_xValue uintptr, __ccgo_fp_xInverse uintptr, __ccgo_fp_xDestroy uintptr) (r int32) {
	var pArg uintptr
	var rc int32
	rc = int32(SQLITE_ERROR)
	pArg = uintptr(0)
	Xsqlite3_mutex_enter(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	if __ccgo_fp_xDestroy != 0 {
		pArg = _sqlite3Malloc(tls, uint64(24))
		if !(pArg != 0) {
			_sqlite3OomFault(tls, db)
			(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{__ccgo_fp_xDestroy})))(tls, p)
			goto out
		}
		(*TFuncDestructor)(unsafe.Pointer(pArg)).FnRef = 0
		(*TFuncDestructor)(unsafe.Pointer(pArg)).FxDestroy = __ccgo_fp_xDestroy
		(*TFuncDestructor)(unsafe.Pointer(pArg)).FpUserData = p
	}
	rc = _sqlite3CreateFunc(tls, db, zFunc, nArg, enc, p, __ccgo_fp_xSFunc, __ccgo_fp_xStep, __ccgo_fp_xFinal, __ccgo_fp_xValue, __ccgo_fp_xInverse, pArg)
	if pArg != 0 && (*TFuncDestructor)(unsafe.Pointer(pArg)).FnRef == 0 {
		(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{__ccgo_fp_xDestroy})))(tls, p)
		Xsqlite3_free(tls, pArg)
	}
	goto out
out:
	;
	rc = _sqlite3ApiExit(tls, db, rc)
	Xsqlite3_mutex_leave(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	return rc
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

func _nodeHashDelete(tls *libc.TLS, pRtree uintptr, pNode uintptr) {
	var pp uintptr
	if (*TRtreeNode)(unsafe.Pointer(pNode)).FiNode != 0 {
		pp = pRtree + 200 + uintptr(_nodeHash(tls, (*TRtreeNode)(unsafe.Pointer(pNode)).FiNode))*8
		for {
			if !(*(*uintptr)(unsafe.Pointer(pp)) != pNode) {
				break
			}
			goto _1
		_1:
			;
			pp = *(*uintptr)(unsafe.Pointer(pp)) + 32
		}
		*(*uintptr)(unsafe.Pointer(pp)) = (*TRtreeNode)(unsafe.Pointer(pNode)).FpNext
		(*TRtreeNode)(unsafe.Pointer(pNode)).FpNext = uintptr(0)
	}
}

func _nodeHashLookup(tls *libc.TLS, pRtree uintptr, iNode Ti64) (r uintptr) {
	var p uintptr
	p = *(*uintptr)(unsafe.Pointer(pRtree + 200 + uintptr(_nodeHash(tls, iNode))*8))
	for {
		if !(p != 0 && (*TRtreeNode)(unsafe.Pointer(p)).FiNode != iNode) {
			break
		}
		goto _1
	_1:
		;
		p = (*TRtreeNode)(unsafe.Pointer(p)).FpNext
	}
	return p
}

func _rtreeCheckPrepare(tls *libc.TLS, pCheck unsafe.Pointer, zFmt uintptr, va uintptr) (r uintptr) {
	var ap Tva_list
	var pRet, z uintptr
	pRet = uintptr(0)
	ap = va
	z = Xsqlite3_vmprintf(tls, zFmt, ap)
	if *(*int32)(unsafe.Add(pCheck, 64)) == SQLITE_OK {
		if z == 0 {
			*(*int32)(unsafe.Add(pCheck, 64)) = int32(SQLITE_NOMEM)
		} else {
			*(*int32)(unsafe.Add(pCheck, 64)) = _sqlite3_prepare_v2__ccgo_gp(tls, *(*uintptr)(pCheck), z, -int32(1), unsafe.Pointer(&pRet), nil)
		}
	}
	Xsqlite3_free(tls, z)
	return pRet
}

func _rtreeCheckReset(tls *libc.TLS, pCheck unsafe.Pointer, pStmt uintptr) {
	var rc int32
	rc = Xsqlite3_reset(tls, pStmt)
	if *(*int32)(unsafe.Add(pCheck, 64)) == SQLITE_OK {
		*(*int32)(unsafe.Add(pCheck, 64)) = rc
	}
}

func _rtreeSearchPointFirst(tls *libc.TLS, pCur uintptr) (r uintptr) {
	var v1, v2 uintptr
	if (*TRtreeCursor)(unsafe.Pointer(pCur)).FbPoint != 0 {
		v1 = pCur + 64
	} else {
		if (*TRtreeCursor)(unsafe.Pointer(pCur)).FnPoint != 0 {
			v2 = (*TRtreeCursor)(unsafe.Pointer(pCur)).FaPoint
		} else {
			v2 = uintptr(0)
		}
		v1 = v2
	}
	return v1
}

func _rtreeSearchPointSwap(tls *libc.TLS, p uintptr, i int32, j int32) {
	var pTemp uintptr
	var t TRtreeSearchPoint
	t = *(*TRtreeSearchPoint)(unsafe.Pointer((*TRtreeCursor)(unsafe.Pointer(p)).FaPoint + uintptr(i)*24))
	*(*TRtreeSearchPoint)(unsafe.Pointer((*TRtreeCursor)(unsafe.Pointer(p)).FaPoint + uintptr(i)*24)) = *(*TRtreeSearchPoint)(unsafe.Pointer((*TRtreeCursor)(unsafe.Pointer(p)).FaPoint + uintptr(j)*24))
	*(*TRtreeSearchPoint)(unsafe.Pointer((*TRtreeCursor)(unsafe.Pointer(p)).FaPoint + uintptr(j)*24)) = t
	i = i + 1
	j = j + 1
	if i < 5 {
		if j >= 5 {
			_nodeRelease(tls, (*TRtreeCursor)(unsafe.Pointer(p)).Fbase.FpVtab, *(*uintptr)(unsafe.Pointer(p + 88 + uintptr(i)*8)))
			*(*uintptr)(unsafe.Pointer(p + 88 + uintptr(i)*8)) = uintptr(0)
		} else {
			pTemp = *(*uintptr)(unsafe.Pointer(p + 88 + uintptr(i)*8))
			*(*uintptr)(unsafe.Pointer(p + 88 + uintptr(i)*8)) = *(*uintptr)(unsafe.Pointer(p + 88 + uintptr(j)*8))
			*(*uintptr)(unsafe.Pointer(p + 88 + uintptr(j)*8)) = pTemp
		}
	}
}

func _sqlite3Fts5SetLocale(tls *libc.TLS, pConfig uintptr, zLocale uintptr, nLocale int32) {
	var pT uintptr
	pT = pConfig + 128
	(*TFts5TokenizerConfig)(unsafe.Pointer(pT)).FpLocale = zLocale
	(*TFts5TokenizerConfig)(unsafe.Pointer(pT)).FnLocale = nLocale
}

func _sqlite3VdbeFrameRestore(tls *libc.TLS, pFrame uintptr) (r int32) {
	var v uintptr
	v = (*TVdbeFrame)(unsafe.Pointer(pFrame)).Fv
	_closeCursorsInFrame(tls, v)
	(*TVdbe)(unsafe.Pointer(v)).FaOp = (*TVdbeFrame)(unsafe.Pointer(pFrame)).FaOp
	(*TVdbe)(unsafe.Pointer(v)).FnOp = (*TVdbeFrame)(unsafe.Pointer(pFrame)).FnOp
	(*TVdbe)(unsafe.Pointer(v)).FaMem = (*TVdbeFrame)(unsafe.Pointer(pFrame)).FaMem
	(*TVdbe)(unsafe.Pointer(v)).FnMem = (*TVdbeFrame)(unsafe.Pointer(pFrame)).FnMem
	(*TVdbe)(unsafe.Pointer(v)).FapCsr = (*TVdbeFrame)(unsafe.Pointer(pFrame)).FapCsr
	(*TVdbe)(unsafe.Pointer(v)).FnCursor = (*TVdbeFrame)(unsafe.Pointer(pFrame)).FnCursor
	(*Tsqlite3)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(v)).Fdb)).FlastRowid = (*TVdbeFrame)(unsafe.Pointer(pFrame)).FlastRowid
	(*TVdbe)(unsafe.Pointer(v)).FnChange = (*TVdbeFrame)(unsafe.Pointer(pFrame)).FnChange
	(*Tsqlite3)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(v)).Fdb)).FnChange = (*TVdbeFrame)(unsafe.Pointer(pFrame)).FnDbChange
	_sqlite3VdbeDeleteAuxData(tls, (*TVdbe)(unsafe.Pointer(v)).Fdb, v+304, -int32(1), 0)
	(*TVdbe)(unsafe.Pointer(v)).FpAuxData = (*TVdbeFrame)(unsafe.Pointer(pFrame)).FpAuxData
	(*TVdbeFrame)(unsafe.Pointer(pFrame)).FpAuxData = uintptr(0)
	return (*TVdbeFrame)(unsafe.Pointer(pFrame)).Fpc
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

func _termFromWhereClause(tls *libc.TLS, pWC uintptr, iTerm int32) (r uintptr) {
	var p uintptr
	p = pWC
	for {
		if !(p != 0) {
			break
		}
		if iTerm < (*TWhereClause)(unsafe.Pointer(p)).FnTerm {
			return (*TWhereClause)(unsafe.Pointer(p)).Fa + uintptr(iTerm)*56
		}
		iTerm = iTerm - (*TWhereClause)(unsafe.Pointer(p)).FnTerm
		goto _1
	_1:
		;
		p = (*TWhereClause)(unsafe.Pointer(p)).FpOuter
	}
	return uintptr(0)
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

type TFts5PoslistPopulator = struct {
	Fwriter TFts5PoslistWriter
	FbOk    int32
	FbMiss  int32
}

type TFts5PoslistWriter = struct{ FiPrev Ti64 }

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

type TRtreeCell = struct {
	FiRowid Ti64
	FaCoord [10]TRtreeCoord
}

type TRtreeConstraint = struct {
	FiCoord int32
	Fop     int32
	Fu      struct {
		FxGeom      [0]uintptr
		FxQueryFunc [0]uintptr
		FrValue     TRtreeDValue
	}
	FpInfo uintptr
}

type TRtreeCursor = struct {
	Fbase        Tsqlite3_vtab_cursor
	FatEOF       Tu8
	FbPoint      Tu8
	FbAuxValid   Tu8
	FiStrategy   int32
	FnConstraint int32
	FaConstraint uintptr
	FnPointAlloc int32
	FnPoint      int32
	FmxLevel     int32
	FaPoint      uintptr
	FpReadAux    uintptr
	FsPoint      TRtreeSearchPoint
	FaNode       [5]uintptr
	FanQueue     [42]Tu32
}

type TRtreeMatchArg = struct {
	FiSize      Tu32
	Fcb         TRtreeGeomCallback
	FnParam     int32
	FapSqlParam uintptr
}

type TRtreeNode = struct {
	FpParent uintptr
	FiNode   Ti64
	FnRef    int32
	FisDirty int32
	FzData   uintptr
	FpNext   uintptr
}

type TRtreeSearchPoint = struct {
	FrScore  TRtreeDValue
	Fid      Tsqlite3_int64
	FiLevel  Tu8
	FeWithin Tu8
	FiCell   Tu8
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

type Tsqlite3_rtree_query_info = struct {
	FpContext      uintptr
	FnParam        int32
	FaParam        uintptr
	FpUser         uintptr
	FxDelUser      uintptr
	FaCoord        uintptr
	FanQueue       uintptr
	FnCoord        int32
	FiLevel        int32
	FmxLevel       int32
	FiRowid        Tsqlite3_int64
	FrParentScore  Tsqlite3_rtree_dbl
	FeParentWithin int32
	FeWithin       int32
	FrScore        Tsqlite3_rtree_dbl
	FapSqlParam    uintptr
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

func Xsqlite3_create_function16(tls *libc.TLS, db uintptr, zFunctionName uintptr, nArg int32, eTextRep int32, p uintptr, __ccgo_fp_xSFunc uintptr, __ccgo_fp_xStep uintptr, __ccgo_fp_xFinal uintptr) (r int32) {
	var rc int32
	var zFunc8 uintptr
	Xsqlite3_mutex_enter(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	zFunc8 = _sqlite3Utf16to8(tls, db, zFunctionName, -int32(1), uint8(SQLITE_UTF16LE))
	rc = _sqlite3CreateFunc(tls, db, zFunc8, nArg, eTextRep, p, __ccgo_fp_xSFunc, __ccgo_fp_xStep, __ccgo_fp_xFinal, uintptr(0), uintptr(0), uintptr(0))
	_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), zFunc8)
	rc = _sqlite3ApiExit(tls, db, rc)
	Xsqlite3_mutex_leave(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	return rc
}

func _AdjustTree(tls *libc.TLS, pRtree uintptr, pNode uintptr, pCell unsafe.Pointer) (r int32) {
	var cell TRtreeCell
	var cnt, iCell, rc int32
	var p, pParent uintptr
	p = pNode
	cnt = 0
	for (*TRtreeNode)(unsafe.Pointer(p)).FpParent != 0 {
		pParent = (*TRtreeNode)(unsafe.Pointer(p)).FpParent
		cnt = cnt + 1
		if cnt > 100 {
			return int32(267)
		}
		rc = _nodeParentIndex(tls, pRtree, p, unsafe.Pointer(&iCell))
		if rc != SQLITE_OK {
			return int32(267)
		}
		_nodeGetCell(tls, unsafe.Pointer(pRtree), unsafe.Pointer(pParent), iCell, unsafe.Pointer(&cell))
		if !(_cellContains(tls, pRtree, unsafe.Pointer(&cell), pCell) != 0) {
			_cellUnion(tls, pRtree, unsafe.Pointer(&cell), pCell)
			_nodeOverwriteCell(tls, pRtree, pParent, unsafe.Pointer(&cell), iCell)
		}
		p = pParent
	}
	return SQLITE_OK
}

func _ChooseLeaf(tls *libc.TLS, pRtree uintptr, pCell unsafe.Pointer, iHeight int32, ppLeaf unsafe.Pointer) (r int32) {
	var area, area1, fMinArea, fMinGrowth, growth TRtreeDValue
	var bFound, iCell, ii, nCell, rc int32
	var cell, cell1 TRtreeCell
	var iBest Tsqlite3_int64
	var pChild, pNode uintptr
	pNode = uintptr(0)
	rc = _nodeAcquire(tls, pRtree, int64(1), uintptr(0), unsafe.Pointer(&pNode))
	ii = 0
	for {
		if !(rc == SQLITE_OK && ii < (*TRtree)(unsafe.Pointer(pRtree)).FiDepth-iHeight) {
			break
		}
		iBest = 0
		bFound = 0
		fMinGrowth = float64(0)
		fMinArea = float64(0)
		nCell = _readInt16(tls, (*TRtreeNode)(unsafe.Pointer(pNode)).FzData+2)
		pChild = uintptr(0)
		iCell = 0
		for {
			if !(iCell < nCell) {
				break
			}
			_nodeGetCell(tls, unsafe.Pointer(pRtree), unsafe.Pointer(pNode), iCell, unsafe.Pointer(&cell))
			if _cellContains(tls, pRtree, unsafe.Pointer(&cell), pCell) != 0 {
				area = _cellArea(tls, pRtree, unsafe.Pointer(&cell))
				if bFound == 0 || area < fMinArea {
					iBest = cell.FiRowid
					fMinArea = area
					bFound = int32(1)
				}
			}
			goto _2
		_2:
			;
			iCell = iCell + 1
		}
		if !(bFound != 0) {
			iCell = 0
			for {
				if !(iCell < nCell) {
					break
				}
				_nodeGetCell(tls, unsafe.Pointer(pRtree), unsafe.Pointer(pNode), iCell, unsafe.Pointer(&cell1))
				area1 = _cellArea(tls, pRtree, unsafe.Pointer(&cell1))
				_cellUnion(tls, pRtree, unsafe.Pointer(&cell1), pCell)
				growth = _cellArea(tls, pRtree, unsafe.Pointer(&cell1)) - area1
				if iCell == 0 || growth < fMinGrowth || growth == fMinGrowth && area1 < fMinArea {
					fMinGrowth = growth
					fMinArea = area1
					iBest = cell1.FiRowid
				}
				goto _3
			_3:
				;
				iCell = iCell + 1
			}
		}
		rc = _nodeAcquire(tls, pRtree, iBest, pNode, unsafe.Pointer(&pChild))
		_nodeRelease(tls, pRtree, pNode)
		pNode = pChild
		goto _1
	_1:
		;
		ii = ii + 1
	}
	*(*uintptr)(ppLeaf) = pNode
	return rc
}

func _fixBoundingBox(tls *libc.TLS, pRtree uintptr, pNode uintptr) (r int32) {
	tls.Alloc(16)
	defer tls.Free(16)
	var box, cell TRtreeCell
	var ii, nCell, rc int32
	var pParent uintptr
	pParent = (*TRtreeNode)(unsafe.Pointer(pNode)).FpParent
	rc = SQLITE_OK
	if pParent != 0 {
		nCell = _readInt16(tls, (*TRtreeNode)(unsafe.Pointer(pNode)).FzData+2)
		_nodeGetCell(tls, unsafe.Pointer(pRtree), unsafe.Pointer(pNode), 0, unsafe.Pointer(&box))
		ii = int32(1)
		for {
			if !(ii < nCell) {
				break
			}
			_nodeGetCell(tls, unsafe.Pointer(pRtree), unsafe.Pointer(pNode), ii, unsafe.Pointer(&cell))
			_cellUnion(tls, pRtree, unsafe.Pointer(&box), unsafe.Pointer(&cell))
			goto _1
		_1:
			;
			ii = ii + 1
		}
		box.FiRowid = (*TRtreeNode)(unsafe.Pointer(pNode)).FiNode
		rc = _nodeParentIndex(tls, pRtree, pNode, unsafe.Pointer(&ii))
		if rc == SQLITE_OK {
			_nodeOverwriteCell(tls, pRtree, pParent, unsafe.Pointer(&box), ii)
			rc = _fixBoundingBox(tls, pRtree, pParent)
		}
	}
	return rc
}

func _nodeRowidIndex(tls *libc.TLS, pRtree uintptr, pNode uintptr, iRowid Ti64, piIndex unsafe.Pointer) (r int32) {
	var ii, nCell int32
	nCell = _readInt16(tls, (*TRtreeNode)(unsafe.Pointer(pNode)).FzData+2)
	ii = 0
	for {
		if !(ii < nCell) {
			break
		}
		if _nodeGetRowid(tls, unsafe.Pointer(pRtree), unsafe.Pointer(pNode), ii) == iRowid {
			*(*int32)(piIndex) = ii
			return SQLITE_OK
		}
		goto _1
	_1:
		;
		ii = ii + 1
	}
	return int32(267)
}

func _readCoord(tls *libc.TLS, p uintptr, pCoord unsafe.Pointer) {
	*(*Tu32)(pCoord) = uint32(*(*Tu8)(unsafe.Pointer(p)))<<int32(24) + uint32(*(*Tu8)(unsafe.Pointer(p + 1)))<<int32(16) + uint32(*(*Tu8)(unsafe.Pointer(p + 2)))<<int32(8) + uint32(*(*Tu8)(unsafe.Pointer(p + 3)))<<int32(0)
}

func _reinsertNodeContent(tls *libc.TLS, pRtree uintptr, pNode uintptr) (r int32) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var ii, nCell, rc, rc2 int32
	var pInsert uintptr
	var _ TRtreeCell
	rc = SQLITE_OK
	nCell = _readInt16(tls, (*TRtreeNode)(unsafe.Pointer(pNode)).FzData+2)
	ii = 0
	for {
		if !(rc == SQLITE_OK && ii < nCell) {
			break
		}
		_nodeGetCell(tls, unsafe.Pointer(pRtree), unsafe.Pointer(pNode), ii, unsafe.Pointer(bp))
		rc = _ChooseLeaf(tls, pRtree, unsafe.Pointer(bp), int32((*TRtreeNode)(unsafe.Pointer(pNode)).FiNode), unsafe.Pointer(&pInsert))
		if rc == SQLITE_OK {
			rc = _rtreeInsertCell(tls, pRtree, pInsert, bp, int32((*TRtreeNode)(unsafe.Pointer(pNode)).FiNode))
			rc2 = _nodeRelease(tls, pRtree, pInsert)
			if rc == SQLITE_OK {
				rc = rc2
			}
		}
		goto _1
	_1:
		;
		ii = ii + 1
	}
	return rc
}

func _rtreeDeleteRowid(tls *libc.TLS, pRtree uintptr, iDelete Tsqlite3_int64) (r int32) {
	var iCell, rc, rc2, rc21 int32
	var iChild Ti64
	var pChild, pLeaf, pRoot uintptr
	pLeaf = uintptr(0)
	pRoot = uintptr(0)
	rc = _nodeAcquire(tls, pRtree, int64(1), uintptr(0), unsafe.Pointer(&pRoot))
	if rc == SQLITE_OK {
		rc = _findLeafNode(tls, pRtree, iDelete, unsafe.Pointer(&pLeaf), nil)
	}
	if rc == SQLITE_OK && pLeaf != 0 {
		rc = _nodeRowidIndex(tls, pRtree, pLeaf, iDelete, unsafe.Pointer(&iCell))
		if rc == SQLITE_OK {
			rc = _deleteCell(tls, pRtree, pLeaf, iCell, 0)
		}
		rc2 = _nodeRelease(tls, pRtree, pLeaf)
		if rc == SQLITE_OK {
			rc = rc2
		}
	}
	if rc == SQLITE_OK {
		Xsqlite3_bind_int64(tls, (*TRtree)(unsafe.Pointer(pRtree)).FpDeleteRowid, int32(1), iDelete)
		Xsqlite3_step(tls, (*TRtree)(unsafe.Pointer(pRtree)).FpDeleteRowid)
		rc = Xsqlite3_reset(tls, (*TRtree)(unsafe.Pointer(pRtree)).FpDeleteRowid)
	}
	if rc == SQLITE_OK && (*TRtree)(unsafe.Pointer(pRtree)).FiDepth > 0 && _readInt16(tls, (*TRtreeNode)(unsafe.Pointer(pRoot)).FzData+2) == 1 {
		pChild = uintptr(0)
		iChild = _nodeGetRowid(tls, unsafe.Pointer(pRtree), unsafe.Pointer(pRoot), 0)
		rc = _nodeAcquire(tls, pRtree, iChild, pRoot, unsafe.Pointer(&pChild))
		if rc == SQLITE_OK {
			rc = _removeNode(tls, pRtree, pChild, (*TRtree)(unsafe.Pointer(pRtree)).FiDepth-1)
		}
		rc21 = _nodeRelease(tls, pRtree, pChild)
		if rc == SQLITE_OK {
			rc = rc21
		}
		if rc == SQLITE_OK {
			(*TRtree)(unsafe.Pointer(pRtree)).FiDepth = (*TRtree)(unsafe.Pointer(pRtree)).FiDepth - 1
			_writeInt16(tls, (*TRtreeNode)(unsafe.Pointer(pRoot)).FzData, (*TRtree)(unsafe.Pointer(pRtree)).FiDepth)
			(*TRtreeNode)(unsafe.Pointer(pRoot)).FisDirty = int32(1)
		}
	}
	pLeaf = (*TRtree)(unsafe.Pointer(pRtree)).FpDeleted
	for {
		if !(pLeaf != 0) {
			break
		}
		if rc == SQLITE_OK {
			rc = _reinsertNodeContent(tls, pRtree, pLeaf)
		}
		(*TRtree)(unsafe.Pointer(pRtree)).FpDeleted = (*TRtreeNode)(unsafe.Pointer(pLeaf)).FpNext
		(*TRtree)(unsafe.Pointer(pRtree)).FnNodeRef = (*TRtree)(unsafe.Pointer(pRtree)).FnNodeRef - 1
		Xsqlite3_free(tls, pLeaf)
		goto _1
	_1:
		;
		pLeaf = (*TRtree)(unsafe.Pointer(pRtree)).FpDeleted
	}
	if rc == SQLITE_OK {
		rc = _nodeRelease(tls, pRtree, pRoot)
	} else {
		_nodeRelease(tls, pRtree, pRoot)
	}
	return rc
}

func _sqlite3Get8byte(tls *libc.TLS, p unsafe.Pointer) (r Tu64) {
	return uint64(*(*Tu8)(p))<<int32(56) + uint64(*(*Tu8)(unsafe.Add(p, 1)))<<int32(48) + uint64(*(*Tu8)(unsafe.Add(p, 2)))<<int32(40) + uint64(*(*Tu8)(unsafe.Add(p, 3)))<<int32(32) + uint64(*(*Tu8)(unsafe.Add(p, 4)))<<int32(24) + uint64(*(*Tu8)(unsafe.Add(p, 5)))<<int32(16) + uint64(*(*Tu8)(unsafe.Add(p, 6)))<<int32(8) + uint64(*(*Tu8)(unsafe.Add(p, 7)))<<int32(0)
}

func _writeCoord(tls *libc.TLS, p uintptr, pCoord unsafe.Pointer) (r int32) {
	var i Tu32
	i = *(*Tu32)(pCoord)
	*(*Tu8)(unsafe.Pointer(p)) = uint8(i >> int32(24) & 255)
	*(*Tu8)(unsafe.Pointer(p + 1)) = uint8(i >> int32(16) & 255)
	*(*Tu8)(unsafe.Pointer(p + 2)) = uint8(i >> int32(8) & 255)
	*(*Tu8)(unsafe.Pointer(p + 3)) = uint8(i >> int32(0) & 255)
	return int32(4)
}

func Xsqlite3_soft_heap_limit64(tls *libc.TLS, n Tsqlite3_int64) (r Tsqlite3_int64) {
	var excess, nUsed, priorLimit Tsqlite3_int64
	var rc int32
	rc = Xsqlite3_initialize(tls)
	if rc != 0 {
		return int64(-int32(1))
	}
	Xsqlite3_mutex_enter(tls, _mem0.Fmutex)
	priorLimit = _mem0.FalarmThreshold
	if n < 0 {
		Xsqlite3_mutex_leave(tls, _mem0.Fmutex)
		return priorLimit
	}
	if _mem0.FhardLimit > 0 && (n > _mem0.FhardLimit || n == 0) {
		n = _mem0.FhardLimit
	}
	_mem0.FalarmThreshold = n
	nUsed = _sqlite3StatusValue(tls, SQLITE_STATUS_MEMORY_USED)
	libc.AtomicStoreNInt32(uintptr(unsafe.Pointer(&_mem0))+24, libc.BoolInt32(n > 0 && n <= nUsed), int32(0))
	Xsqlite3_mutex_leave(tls, _mem0.Fmutex)
	excess = Xsqlite3_memory_used(tls) - n
	if excess > 0 {
		Xsqlite3_release_memory(tls, int32(excess&int64(2147483647)))
	}
	return priorLimit
}
