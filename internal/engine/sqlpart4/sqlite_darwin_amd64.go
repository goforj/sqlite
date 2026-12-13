//go:build darwin && amd64

// Code generated from modernc.org/sqlite v1.63.0. DO NOT EDIT.
package sqlpart4

import (
	libc "modernc.org/libc"
	unsafe "unsafe"
)

var _ unsafe.Pointer

func callbackXsqlite3_bind_int() func(tls *libc.TLS, p uintptr, i int32, iValue int32) (r int32) {
	return Xsqlite3_bind_int
}
func callbackXsqlite3_changes() func(tls *libc.TLS, db uintptr) (r int32) { return Xsqlite3_changes }
func callbackXsqlite3_changes64() func(tls *libc.TLS, db uintptr) (r Tsqlite3_int64) {
	return Xsqlite3_changes64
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
func callbackXsqlite3_db_handle() func(tls *libc.TLS, pStmt uintptr) (r uintptr) {
	return Xsqlite3_db_handle
}
func callbackXsqlite3_db_mutex() func(tls *libc.TLS, db uintptr) (r uintptr) {
	return Xsqlite3_db_mutex
}
func callbackXsqlite3_load_extension() func(tls *libc.TLS, db uintptr, zFile uintptr, zProc uintptr, pzErrMsg uintptr) int32 {
	return Xsqlite3_load_extension
}
func callbackXsqlite3_prepare16_v2() func(tls *libc.TLS, db uintptr, zSql uintptr, nBytes int32, ppStmt uintptr, pzTail uintptr) (r int32) {
	return Xsqlite3_prepare16_v2
}
func callbackXsqlite3_prepare_v3() func(tls *libc.TLS, db uintptr, zSql uintptr, nBytes int32, prepFlags uint32, ppStmt uintptr, pzTail uintptr) int32 {
	return Xsqlite3_prepare_v3
}
func callbackXsqlite3_overload_function() func(tls *libc.TLS, db uintptr, zName uintptr, nArg int32) (r int32) {
	return Xsqlite3_overload_function
}
func callbackXsqlite3_strnicmp() func(tls *libc.TLS, zLeft uintptr, zRight uintptr, N int32) (r int32) {
	return Xsqlite3_strnicmp
}
func callbackXsqlite3_interrupt() func(tls *libc.TLS, db uintptr) { return Xsqlite3_interrupt }
func callbackXsqlite3_profile() func(tls *libc.TLS, db uintptr, __ccgo_fp_xProfile uintptr, pArg uintptr) (r uintptr) {
	return Xsqlite3_profile
}
func callbackXsqlite3_result_subtype() func(tls *libc.TLS, pCtx uintptr, eSubtype uint32) {
	return Xsqlite3_result_subtype
}
func callbackXsqlite3_trace_v2() func(tls *libc.TLS, db uintptr, mTrace uint32, __ccgo_fp_xTrace uintptr, pArg uintptr) (r int32) {
	return Xsqlite3_trace_v2
}

//go:linkname Xsqlite3_bind_int64 goforj.dev/sqlite/internal/engine/sqlpart2.Xsqlite3_bind_int64
func Xsqlite3_bind_int64(tls *libc.TLS, pStmt uintptr, i int32, iValue Tsqlite_int64) (r int32)

//go:linkname Xsqlite3_mutex_enter goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_mutex_enter
func Xsqlite3_mutex_enter(tls *libc.TLS, p uintptr)

//go:linkname Xsqlite3_mutex_leave goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_mutex_leave
func Xsqlite3_mutex_leave(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3Malloc goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Malloc
func _sqlite3Malloc(tls *libc.TLS, n Tu64) (r uintptr)

//go:linkname _sqlite3OomFault goforj.dev/sqlite/internal/engine/sqlbase._sqlite3OomFault
func _sqlite3OomFault(tls *libc.TLS, db uintptr) (r uintptr)

//go:linkname _sqlite3CreateFunc goforj.dev/sqlite/internal/engine/sqlbase._sqlite3CreateFunc
func _sqlite3CreateFunc(tls *libc.TLS, db uintptr, zFunctionName uintptr, nArg int32, enc int32, pUserData uintptr, __ccgo_fp_xSFunc uintptr, __ccgo_fp_xStep uintptr, __ccgo_fp_xFinal uintptr, __ccgo_fp_xValue uintptr, __ccgo_fp_xInverse uintptr, pDestructor uintptr) (r int32)

//go:linkname Xsqlite3_free goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_free
func Xsqlite3_free(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3ApiExit goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3ApiExit
func _sqlite3ApiExit(tls *libc.TLS, db uintptr, rc int32) (r int32)

//go:linkname Xsqlite3_mprintf goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_mprintf
func Xsqlite3_mprintf(tls *libc.TLS, zFormat uintptr, va uintptr) (r uintptr)

//go:linkname __ccgo_ts goforj.dev/sqlite/internal/engine/sqlbase.__ccgo_ts
var __ccgo_ts uintptr

//go:linkname _azEndings goforj.dev/sqlite/internal/engine/sqlbase._azEndings
var _azEndings [1]uintptr

//go:linkname Xsqlite3_initialize goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_initialize
func Xsqlite3_initialize(tls *libc.TLS) (r int32)

//go:linkname _sqlite3UpperToLower goforj.dev/sqlite/internal/engine/sqlbase._sqlite3UpperToLower
var _sqlite3UpperToLower [274]uint8

//go:linkname _sqlite3CtypeMap goforj.dev/sqlite/internal/engine/sqlbase._sqlite3CtypeMap
var _sqlite3CtypeMap [256]uint8

//go:linkname Xsqlite3_snprintf goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_snprintf
func Xsqlite3_snprintf(tls *libc.TLS, n int32, zBuf uintptr, zFormat uintptr, va uintptr) (r uintptr)

//go:linkname _sqlite3Apis goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Apis
var _sqlite3Apis Tsqlite3_api_routines

//go:linkname _sqlite3DbMallocZero goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbMallocZero
func _sqlite3DbMallocZero(tls *libc.TLS, db uintptr, n Tu64) (r uintptr)

//go:linkname _sqlite3DbFree__ccgo_gp goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbFree__ccgo_gp
func _sqlite3DbFree__ccgo_gp(tls *libc.TLS, db unsafe.Pointer, p uintptr)

//go:linkname _sqlite3SafetyCheckOk goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3SafetyCheckOk
func _sqlite3SafetyCheckOk(tls *libc.TLS, db uintptr) (r int32)

//go:linkname _sqlite3ReportError goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ReportError
func _sqlite3ReportError(tls *libc.TLS, iErr int32, lineno int32, zType uintptr) (r int32)

//go:linkname _sqlite3Utf16to8 goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3Utf16to8
func _sqlite3Utf16to8(tls *libc.TLS, db uintptr, z uintptr, nByte int32, enc Tu8) (r uintptr)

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

//go:linkname _sqlite3Error goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3Error
func _sqlite3Error(tls *libc.TLS, db uintptr, err_code int32)

//go:linkname _sqlite3ErrorClear goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3ErrorClear
func _sqlite3ErrorClear(tls *libc.TLS, db uintptr)

//go:linkname _sqlite3ParseObjectReset goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ParseObjectReset
func _sqlite3ParseObjectReset(tls *libc.TLS, pParse unsafe.Pointer)

//go:linkname _sqlite3ResetOneSchema goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ResetOneSchema
func _sqlite3ResetOneSchema(tls *libc.TLS, db uintptr, iDb int32)

//go:linkname _btreeLeaveAll goforj.dev/sqlite/internal/engine/sqlpart9._btreeLeaveAll
func _btreeLeaveAll(tls *libc.TLS, db uintptr)

//go:linkname _sqlite3Utf8CharLen goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3Utf8CharLen
func _sqlite3Utf8CharLen(tls *libc.TLS, zIn uintptr, nByte int32) (r1 int32)

//go:linkname _sqlite3Utf16ByteLen goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3Utf16ByteLen
func _sqlite3Utf16ByteLen(tls *libc.TLS, zIn uintptr, nByte int32, nChar int32) (r int32)

//go:linkname Xsqlite3_context_db_handle goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_context_db_handle
func Xsqlite3_context_db_handle(tls *libc.TLS, p uintptr) (r uintptr)

//go:linkname _sqlite3VdbeMemSetInt64 goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeMemSetInt64
func _sqlite3VdbeMemSetInt64(tls *libc.TLS, pMem uintptr, val Ti64)

//go:linkname Xsqlite3_aggregate_context goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_aggregate_context
func Xsqlite3_aggregate_context(tls *libc.TLS, p uintptr, nByte int32) (r uintptr)

//go:linkname _sqlite3FindIndex goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3FindIndex
func _sqlite3FindIndex(tls *libc.TLS, db uintptr, zName uintptr, zDb uintptr) (r uintptr)

//go:linkname _sqlite3StrICmp goforj.dev/sqlite/internal/engine/sqlbase._sqlite3StrICmp
func _sqlite3StrICmp(tls *libc.TLS, zLeft uintptr, zRight uintptr) (r int32)

//go:linkname _sqlite3HashFind goforj.dev/sqlite/internal/engine/sqlbase._sqlite3HashFind
func _sqlite3HashFind(tls *libc.TLS, pH unsafe.Pointer, pKey uintptr) (r uintptr)

//go:linkname _sqlite3PrimaryKeyIndex goforj.dev/sqlite/internal/engine/sqlbase._sqlite3PrimaryKeyIndex
func _sqlite3PrimaryKeyIndex(tls *libc.TLS, pTab uintptr) (r uintptr)

//go:linkname _sqlite3Fts5ExprPhraseCount goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3Fts5ExprPhraseCount
func _sqlite3Fts5ExprPhraseCount(tls *libc.TLS, pExpr uintptr) (r int32)

//go:linkname _fts5IsContentless goforj.dev/sqlite/internal/engine/sqlpart3._fts5IsContentless
func _fts5IsContentless(tls *libc.TLS, pTab uintptr, bIncludeUnindexed int32) (r int32)

//go:linkname _sqlite3Fts5ExprClearPoslists goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3Fts5ExprClearPoslists
func _sqlite3Fts5ExprClearPoslists(tls *libc.TLS, pExpr uintptr, bLive int32) (r uintptr)

//go:linkname _fts5SeekCursor goforj.dev/sqlite/internal/engine/sqlpart3._fts5SeekCursor
func _fts5SeekCursor(tls *libc.TLS, pCsr uintptr, bErrormsg int32) (r int32)

//go:linkname Xsqlite3_column_value goforj.dev/sqlite/internal/engine/sqlpart9.Xsqlite3_column_value
func Xsqlite3_column_value(tls *libc.TLS, pStmt uintptr, i int32) (r uintptr)

//go:linkname _sqlite3Fts5IsLocaleValue goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3Fts5IsLocaleValue
func _sqlite3Fts5IsLocaleValue(tls *libc.TLS, pConfig uintptr, pVal uintptr) (r int32)

//go:linkname Xsqlite3_value_blob goforj.dev/sqlite/internal/engine/sqlpart8.Xsqlite3_value_blob
func Xsqlite3_value_blob(tls *libc.TLS, pVal uintptr) (r uintptr)

//go:linkname _sqlite3ValueBytes goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ValueBytes
func _sqlite3ValueBytes(tls *libc.TLS, pVal uintptr, enc Tu8) (r int32)

//go:linkname _sqlite3ValueText goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ValueText
func _sqlite3ValueText(tls *libc.TLS, pVal uintptr, enc Tu8) (r uintptr)

//go:linkname Xsqlite3_column_text goforj.dev/sqlite/internal/engine/sqlpart9.Xsqlite3_column_text
func Xsqlite3_column_text(tls *libc.TLS, pStmt uintptr, i int32) (r uintptr)

//go:linkname Xsqlite3_column_bytes goforj.dev/sqlite/internal/engine/sqlpart9.Xsqlite3_column_bytes
func Xsqlite3_column_bytes(tls *libc.TLS, pStmt uintptr, i int32) (r int32)

//go:linkname Xsqlite3_stricmp goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_stricmp
func Xsqlite3_stricmp(tls *libc.TLS, zLeft uintptr, zRight uintptr) (r int32)

//go:linkname Xsqlite3_vmprintf goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_vmprintf
func Xsqlite3_vmprintf(tls *libc.TLS, zFormat uintptr, ap Tva_list) (r uintptr)

//go:linkname _sqlite3Realloc goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Realloc
func _sqlite3Realloc(tls *libc.TLS, pOld uintptr, nBytes Tu64) (r uintptr)

//go:linkname _colmask goforj.dev/sqlite/internal/engine/sqlbase._colmask
var _colmask int64

//go:linkname _fts5IndexReturn goforj.dev/sqlite/internal/engine/sqlbase._fts5IndexReturn
func _fts5IndexReturn(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _fts5ExprCheckPoslists goforj.dev/sqlite/internal/engine/sqlpart6._fts5ExprCheckPoslists
func _fts5ExprCheckPoslists(tls *libc.TLS, pNode uintptr, iRowid Ti64) (r int32)

//go:linkname _sqlite3Fts5PoslistReaderInit goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3Fts5PoslistReaderInit
func _sqlite3Fts5PoslistReaderInit(tls *libc.TLS, a uintptr, n int32, pIter uintptr) (r int32)

//go:linkname _sqlite3Fts5PoslistReaderNext goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3Fts5PoslistReaderNext
func _sqlite3Fts5PoslistReaderNext(tls *libc.TLS, pIter uintptr) (r int32)

//go:linkname _fts5ApiPhraseNext goforj.dev/sqlite/internal/engine/sqlpart9._fts5ApiPhraseNext
func _fts5ApiPhraseNext(tls *libc.TLS, pCtx uintptr, pIter uintptr, piCol uintptr, piOff uintptr)

//go:linkname _sqlite3Fts5IterNextFrom goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3Fts5IterNextFrom
func _sqlite3Fts5IterNextFrom(tls *libc.TLS, pIndexIter uintptr, iMatch Ti64) (r int32)

//go:linkname Xsqlite3_result_value goforj.dev/sqlite/internal/engine/sqlpart3.Xsqlite3_result_value
func Xsqlite3_result_value(tls *libc.TLS, pCtx uintptr, pValue uintptr)

//go:linkname Xsqlite3_errmsg goforj.dev/sqlite/internal/engine/sqlpart9.Xsqlite3_errmsg
func Xsqlite3_errmsg(tls *libc.TLS, db uintptr) (r uintptr)

//go:linkname Xsqlite3_reset goforj.dev/sqlite/internal/engine/sqlpart2.Xsqlite3_reset
func Xsqlite3_reset(tls *libc.TLS, pStmt uintptr) (r int32)

//go:linkname Xsqlite3_bind_null goforj.dev/sqlite/internal/engine/sqlpart3.Xsqlite3_bind_null
func Xsqlite3_bind_null(tls *libc.TLS, pStmt uintptr, i int32) (r int32)

//go:linkname Xsqlite3_step goforj.dev/sqlite/internal/engine/sqlpart2.Xsqlite3_step
func Xsqlite3_step(tls *libc.TLS, pStmt uintptr) (r int32)

//go:linkname Xsqlite3_last_insert_rowid goforj.dev/sqlite/internal/engine/sqlpart6.Xsqlite3_last_insert_rowid
func Xsqlite3_last_insert_rowid(tls *libc.TLS, db uintptr) (r Tsqlite_int64)

//go:linkname _sqlite3VdbeIntValue goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeIntValue
func _sqlite3VdbeIntValue(tls *libc.TLS, pMem uintptr) (r Ti64)

//go:linkname _fts5DataWrite goforj.dev/sqlite/internal/engine/sqlpart3._fts5DataWrite
func _fts5DataWrite(tls *libc.TLS, p uintptr, iRowid Ti64, pData uintptr, nData int32)

//go:linkname _sqlite3WalkExprNN goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3WalkExprNN
func _sqlite3WalkExprNN(tls *libc.TLS, pWalker uintptr, pExpr uintptr) (r int32)

//go:linkname Xsqlite3_bind_text goforj.dev/sqlite/internal/engine/sqlpart3.Xsqlite3_bind_text
func Xsqlite3_bind_text(tls *libc.TLS, pStmt uintptr, i int32, zData uintptr, nData int32, __ccgo_fp_xDel uintptr) (r int32)

//go:linkname Xsqlite3_bind_value goforj.dev/sqlite/internal/engine/sqlpart3.Xsqlite3_bind_value
func Xsqlite3_bind_value(tls *libc.TLS, pStmt uintptr, i int32, pValue uintptr) (r int32)

//go:linkname _sqlite3Fts5IndexSetCookie goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3Fts5IndexSetCookie
func _sqlite3Fts5IndexSetCookie(tls *libc.TLS, p uintptr, iNew int32) (r int32)

//go:linkname _fts5StorageLoadTotals goforj.dev/sqlite/internal/engine/sqlpart3._fts5StorageLoadTotals
func _fts5StorageLoadTotals(tls *libc.TLS, p uintptr, bCache int32) (r int32)

//go:linkname _sqlite3Fts5IndexBeginWrite goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3Fts5IndexBeginWrite
func _sqlite3Fts5IndexBeginWrite(tls *libc.TLS, p uintptr, bDelete int32, iRowid Ti64) (r int32)

//go:linkname Xsqlite3_column_blob goforj.dev/sqlite/internal/engine/sqlpart9.Xsqlite3_column_blob
func Xsqlite3_column_blob(tls *libc.TLS, pStmt uintptr, i int32) (r uintptr)

//go:linkname _fts5StorageDecodeSizeArray goforj.dev/sqlite/internal/engine/sqlpart2._fts5StorageDecodeSizeArray
func _fts5StorageDecodeSizeArray(tls *libc.TLS, aCol uintptr, nCol int32, aBlob uintptr, nBlob int32) (r int32)

//go:linkname Xsqlite3_column_int goforj.dev/sqlite/internal/engine/sqlpart9.Xsqlite3_column_int
func Xsqlite3_column_int(tls *libc.TLS, pStmt uintptr, i int32) (r int32)

//go:linkname _sqlite3Fts5IndexContentlessDelete goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3Fts5IndexContentlessDelete
func _sqlite3Fts5IndexContentlessDelete(tls *libc.TLS, p uintptr, iOrigin Ti64, iRowid Ti64) (r int32)

//go:linkname _aType goforj.dev/sqlite/internal/engine/sqlbase._aType
var _aType [64]Tu8

//go:linkname Xsqlite3_value_dup goforj.dev/sqlite/internal/engine/sqlpart8.Xsqlite3_value_dup
func Xsqlite3_value_dup(tls *libc.TLS, pOrig uintptr) (r uintptr)

//go:linkname _fts5StorageInsertCallback goforj.dev/sqlite/internal/engine/sqlpart11._fts5StorageInsertCallback
func _fts5StorageInsertCallback(tls *libc.TLS, pContext uintptr, tflags int32, pToken uintptr, nToken int32, iUnused1 int32, iUnused2 int32) (r int32)

//go:linkname _sqlite3ValueFree goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ValueFree
func _sqlite3ValueFree(tls *libc.TLS, v uintptr)

//go:linkname Xsqlite3_sql goforj.dev/sqlite/internal/engine/sqlpart5.Xsqlite3_sql
func Xsqlite3_sql(tls *libc.TLS, pStmt uintptr) (r uintptr)

//go:linkname _sqlite3VdbeSwap goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3VdbeSwap
func _sqlite3VdbeSwap(tls *libc.TLS, pA uintptr, pB uintptr)

//go:linkname _sqlite3TransferBindings goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3TransferBindings
func _sqlite3TransferBindings(tls *libc.TLS, pFromStmt uintptr, pToStmt uintptr) (r int32)

//go:linkname _sqlite3DbStrDup goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbStrDup
func _sqlite3DbStrDup(tls *libc.TLS, db uintptr, z uintptr) (r uintptr)

//go:linkname _sqlite3FunctionSearch goforj.dev/sqlite/internal/engine/sqlbase._sqlite3FunctionSearch
func _sqlite3FunctionSearch(tls *libc.TLS, h int32, zFunc uintptr) (r uintptr)

//go:linkname _sqlite3HashInsert goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3HashInsert
func _sqlite3HashInsert(tls *libc.TLS, pH uintptr, pKey uintptr, data uintptr) (r uintptr)

//go:linkname Xsqlite3_user_data goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_user_data
func Xsqlite3_user_data(tls *libc.TLS, p uintptr) (r uintptr)

//go:linkname Xsqlite3_result_error goforj.dev/sqlite/internal/engine/sqlpart9.Xsqlite3_result_error
func Xsqlite3_result_error(tls *libc.TLS, pCtx uintptr, z uintptr, n int32)

//go:linkname _sqlite3MPrintf goforj.dev/sqlite/internal/engine/sqlbase._sqlite3MPrintf
func _sqlite3MPrintf(tls *libc.TLS, db uintptr, zFormat uintptr, va uintptr) (r uintptr)

//go:linkname _azAlterType goforj.dev/sqlite/internal/engine/sqlbase._azAlterType
var _azAlterType [4]uintptr

//go:linkname _aAsciiTokenChar goforj.dev/sqlite/internal/engine/sqlbase._aAsciiTokenChar
var _aAsciiTokenChar [128]uint8

//go:linkname _sqlite3VdbeRealValue goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeRealValue
func _sqlite3VdbeRealValue(tls *libc.TLS, pMem uintptr) (r float64)

//go:linkname _sqlite3VdbeMemSetDouble goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeMemSetDouble
func _sqlite3VdbeMemSetDouble(tls *libc.TLS, pMem uintptr, val float64)

//go:linkname Xsqlite3_result_error_code goforj.dev/sqlite/internal/engine/sqlpart3.Xsqlite3_result_error_code
func Xsqlite3_result_error_code(tls *libc.TLS, pCtx uintptr, errCode int32)

//go:linkname _fts5_isopenquote goforj.dev/sqlite/internal/engine/sqlpart11._fts5_isopenquote
func _fts5_isopenquote(tls *libc.TLS, x int8) (r int32)

//go:linkname _fts5Dequote goforj.dev/sqlite/internal/engine/sqlpart3._fts5Dequote
func _fts5Dequote(tls *libc.TLS, z uintptr) (r int32)

//go:linkname _fts5ConfigSkipBareword goforj.dev/sqlite/internal/engine/sqlpart5._fts5ConfigSkipBareword
func _fts5ConfigSkipBareword(tls *libc.TLS, pIn uintptr) (r uintptr)

//go:linkname _fts5ConfigSkipWhitespace goforj.dev/sqlite/internal/engine/sqlpart1._fts5ConfigSkipWhitespace
func _fts5ConfigSkipWhitespace(tls *libc.TLS, pIn uintptr) (r uintptr)

//go:linkname _fts5ConfigSkipLiteral goforj.dev/sqlite/internal/engine/sqlpart2._fts5ConfigSkipLiteral
func _fts5ConfigSkipLiteral(tls *libc.TLS, pIn uintptr) (r uintptr)

//go:linkname _sqlite3Fts5Dequote goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3Fts5Dequote
func _sqlite3Fts5Dequote(tls *libc.TLS, z uintptr)

//go:linkname _fts5IndexPrepareStmt goforj.dev/sqlite/internal/engine/sqlpart9._fts5IndexPrepareStmt
func _fts5IndexPrepareStmt(tls *libc.TLS, p uintptr, ppStmt unsafe.Pointer, zSql uintptr) (r int32)

//go:linkname _fts5ExprIsspace goforj.dev/sqlite/internal/engine/sqlpart7._fts5ExprIsspace
func _fts5ExprIsspace(tls *libc.TLS, t int8) (r int32)

//go:linkname _sqlite3Fts5IsBareword goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3Fts5IsBareword
func _sqlite3Fts5IsBareword(tls *libc.TLS, t int8) (r int32)

//go:linkname _fts5LookaheadReaderInit goforj.dev/sqlite/internal/engine/sqlpart3._fts5LookaheadReaderInit
func _fts5LookaheadReaderInit(tls *libc.TLS, a uintptr, n int32, p uintptr) (r int32)

//go:linkname _fts5LookaheadReaderNext goforj.dev/sqlite/internal/engine/sqlpart3._fts5LookaheadReaderNext
func _fts5LookaheadReaderNext(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _fts5FreeCursorComponents goforj.dev/sqlite/internal/engine/sqlpart3._fts5FreeCursorComponents
func _fts5FreeCursorComponents(tls *libc.TLS, pCsr uintptr)

//go:linkname Xsqlite3_value_subtype goforj.dev/sqlite/internal/engine/sqlpart5.Xsqlite3_value_subtype
func Xsqlite3_value_subtype(tls *libc.TLS, pVal uintptr) (r uint32)

//go:linkname _sqlite3Fts5ParserAlloc goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3Fts5ParserAlloc
func _sqlite3Fts5ParserAlloc(tls *libc.TLS, __ccgo_fp_mallocProc uintptr) (r uintptr)

//go:linkname _sqlite3Fts5Parser goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3Fts5Parser
func _sqlite3Fts5Parser(tls *libc.TLS, fts5yyp uintptr, fts5yymajor int32, fts5yyminor TFts5Token, pParse uintptr)

//go:linkname _sqlite3Fts5ParserFree goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3Fts5ParserFree
func _sqlite3Fts5ParserFree(tls *libc.TLS, p uintptr, __ccgo_fp_freeProc uintptr)

//go:linkname _fts5MergeColset goforj.dev/sqlite/internal/engine/sqlpart6._fts5MergeColset
func _fts5MergeColset(tls *libc.TLS, pColset uintptr, pMerge uintptr)

//go:linkname _sqlite3Fts5ParseNodeFree goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3Fts5ParseNodeFree
func _sqlite3Fts5ParseNodeFree(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3Fts5ExprAnd goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3Fts5ExprAnd
func _sqlite3Fts5ExprAnd(tls *libc.TLS, pp1 uintptr, p2 uintptr) (r int32)

//go:linkname _fts5GetRowidLimit goforj.dev/sqlite/internal/engine/sqlpart3._fts5GetRowidLimit
func _fts5GetRowidLimit(tls *libc.TLS, pVal uintptr, iDefault Ti64) (r Ti64)

//go:linkname _fts5StructureRead goforj.dev/sqlite/internal/engine/sqlpart9._fts5StructureRead
func _fts5StructureRead(tls *libc.TLS, p uintptr) (r uintptr)

//go:linkname _fts5StructureRelease goforj.dev/sqlite/internal/engine/sqlpart2._fts5StructureRelease
func _fts5StructureRelease(tls *libc.TLS, pStruct uintptr)

//go:linkname _fts5CursorFirst goforj.dev/sqlite/internal/engine/sqlpart3._fts5CursorFirst
func _fts5CursorFirst(tls *libc.TLS, pTab uintptr, pCsr uintptr, bDesc int32) (r int32)

//go:linkname _fts5CursorParseRank goforj.dev/sqlite/internal/engine/sqlpart2._fts5CursorParseRank
func _fts5CursorParseRank(tls *libc.TLS, pConfig uintptr, pCsr uintptr, pRank uintptr) (r int32)

//go:linkname _fts5CursorFirstSorted goforj.dev/sqlite/internal/engine/sqlpart2._fts5CursorFirstSorted
func _fts5CursorFirstSorted(tls *libc.TLS, pTab uintptr, pCsr uintptr, bDesc int32) (r int32)

//go:linkname _fts5SetVtabError goforj.dev/sqlite/internal/engine/sqlpart3._fts5SetVtabError
func _fts5SetVtabError(tls *libc.TLS, p uintptr, zFormat uintptr, va uintptr)

//go:linkname _sqlite3Fts5StorageStmt goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3Fts5StorageStmt
func _sqlite3Fts5StorageStmt(tls *libc.TLS, p uintptr, eStmt int32, pp uintptr, pzErrMsg uintptr) (r int32)

//go:linkname _fts5StmtType goforj.dev/sqlite/internal/engine/sqlpart3._fts5StmtType
func _fts5StmtType(tls *libc.TLS, pCsr uintptr) (r int32)

//go:linkname _fts5NextMethod goforj.dev/sqlite/internal/engine/sqlpart3._fts5NextMethod
func _fts5NextMethod(tls *libc.TLS, pCursor uintptr) (r int32)

//go:linkname _sqlite3Fts5ExprFree goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3Fts5ExprFree
func _sqlite3Fts5ExprFree(tls *libc.TLS, p uintptr)

//go:linkname Xsqlite3_column_count goforj.dev/sqlite/internal/engine/sqlpart6.Xsqlite3_column_count
func Xsqlite3_column_count(tls *libc.TLS, pStmt uintptr) (r int32)

//go:linkname Xsqlite3_finalize goforj.dev/sqlite/internal/engine/sqlpart2.Xsqlite3_finalize
func Xsqlite3_finalize(tls *libc.TLS, pStmt uintptr) (r int32)

//go:linkname _fts5FindAuxiliary goforj.dev/sqlite/internal/engine/sqlpart7._fts5FindAuxiliary
func _fts5FindAuxiliary(tls *libc.TLS, pTab uintptr, zName uintptr) (r uintptr)

//go:linkname Xsqlite3_value_pointer goforj.dev/sqlite/internal/engine/sqlpart6.Xsqlite3_value_pointer
func Xsqlite3_value_pointer(tls *libc.TLS, pVal uintptr, zPType uintptr) (r uintptr)

//go:linkname Xsqlite3_value_numeric_type goforj.dev/sqlite/internal/engine/sqlpart3.Xsqlite3_value_numeric_type
func Xsqlite3_value_numeric_type(tls *libc.TLS, pVal uintptr) (r int32)

//go:linkname _setResultStrOrError goforj.dev/sqlite/internal/engine/sqlpart3._setResultStrOrError
func _setResultStrOrError(tls *libc.TLS, pCtx uintptr, z uintptr, n int32, enc Tu8, __ccgo_fp_xDel uintptr)

//go:linkname Xsqlite3_randomness goforj.dev/sqlite/internal/engine/sqlpart8.Xsqlite3_randomness
func Xsqlite3_randomness(tls *libc.TLS, N int32, pBuf uintptr)

//go:linkname _createModule goforj.dev/sqlite/internal/engine/sqlpart7._createModule
func _createModule(tls *libc.TLS, db uintptr, zName uintptr, pModule uintptr, pAux uintptr, __ccgo_fp_xDestroy uintptr) (r int32)

//go:linkname _fts5Mod goforj.dev/sqlite/internal/engine/sqlbase._fts5Mod
var _fts5Mod Tsqlite3_module

//go:linkname _aFts5UnicodeData goforj.dev/sqlite/internal/engine/sqlbase._aFts5UnicodeData
var _aFts5UnicodeData [1765]Tu16

//go:linkname _fts5Utf8Trans1 goforj.dev/sqlite/internal/engine/sqlbase._fts5Utf8Trans1
var _fts5Utf8Trans1 [64]uint8

//go:linkname _aFts5UnicodeBlock goforj.dev/sqlite/internal/engine/sqlbase._aFts5UnicodeBlock
var _aFts5UnicodeBlock [17]Tu16

//go:linkname _aFts5UnicodeMap goforj.dev/sqlite/internal/engine/sqlbase._aFts5UnicodeMap
var _aFts5UnicodeMap [1765]Tu16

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

//go:linkname _fts5Vocab goforj.dev/sqlite/internal/engine/sqlbase._fts5Vocab
var _fts5Vocab Tsqlite3_module

//go:linkname Xsqlite3_result_error_nomem goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_result_error_nomem
func Xsqlite3_result_error_nomem(tls *libc.TLS, pCtx uintptr)

//go:linkname _fts5DoclistIterInit goforj.dev/sqlite/internal/engine/sqlpart1._fts5DoclistIterInit
func _fts5DoclistIterInit(tls *libc.TLS, pBuf uintptr, pIter uintptr)

//go:linkname _sqlite3Fts5PoslistNext64 goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3Fts5PoslistNext64
func _sqlite3Fts5PoslistNext64(tls *libc.TLS, a uintptr, n int32, pi unsafe.Pointer, piOff unsafe.Pointer) (r int32)

//go:linkname _fts5IndexCorruptIdx goforj.dev/sqlite/internal/engine/sqlpart3._fts5IndexCorruptIdx
func _fts5IndexCorruptIdx(tls *libc.TLS, pIdx uintptr) (r int32)

//go:linkname _fts5DoclistIterNext goforj.dev/sqlite/internal/engine/sqlpart9._fts5DoclistIterNext
func _fts5DoclistIterNext(tls *libc.TLS, pIter uintptr)

//go:linkname _sqlite3Fts5BufferFree goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3Fts5BufferFree
func _sqlite3Fts5BufferFree(tls *libc.TLS, pBuf uintptr)

//go:linkname Xsqlite3_column_int64 goforj.dev/sqlite/internal/engine/sqlpart9.Xsqlite3_column_int64
func Xsqlite3_column_int64(tls *libc.TLS, pStmt uintptr, i int32) (r Tsqlite_int64)

//go:linkname _fts5DataRead goforj.dev/sqlite/internal/engine/sqlpart2._fts5DataRead
func _fts5DataRead(tls *libc.TLS, p uintptr, iRowid Ti64) (r uintptr)

//go:linkname Xsqlite3_declare_vtab goforj.dev/sqlite/internal/engine/sqlpart5.Xsqlite3_declare_vtab
func Xsqlite3_declare_vtab(tls *libc.TLS, db uintptr, zCreateTable uintptr) (r int32)

//go:linkname _fts5WriteDlidxGrow goforj.dev/sqlite/internal/engine/sqlpart9._fts5WriteDlidxGrow
func _fts5WriteDlidxGrow(tls *libc.TLS, p uintptr, pWriter unsafe.Pointer, nLvl int32) (r int32)

//go:linkname Xsqlite3_vtab_config goforj.dev/sqlite/internal/engine/sqlpart5.Xsqlite3_vtab_config
func Xsqlite3_vtab_config(tls *libc.TLS, db uintptr, op int32, va uintptr) (r int32)

//go:linkname _decodeIntArray goforj.dev/sqlite/internal/engine/sqlpart7._decodeIntArray
func _decodeIntArray(tls *libc.TLS, zIntArray uintptr, nOut int32, aOut uintptr, aLog uintptr, pIndex uintptr)

//go:linkname _pcache1_g goforj.dev/sqlite/internal/engine/sqlbase._pcache1_g
var _pcache1_g TPCacheGlobal

//go:linkname _sqlite3Config goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Config
var _sqlite3Config TSqlite3Config

//go:linkname _sqlite3MutexAlloc goforj.dev/sqlite/internal/engine/sqlbase._sqlite3MutexAlloc
func _sqlite3MutexAlloc(tls *libc.TLS, id int32) (r uintptr)

//go:linkname _sqlite3WalkSelect goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3WalkSelect
func _sqlite3WalkSelect(tls *libc.TLS, pWalker uintptr, p uintptr) (r int32)

//go:linkname _fts5ConfigMakeExprlist goforj.dev/sqlite/internal/engine/sqlpart9._fts5ConfigMakeExprlist
func _fts5ConfigMakeExprlist(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _sqlite3Fts5ConfigFree goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3Fts5ConfigFree
func _sqlite3Fts5ConfigFree(tls *libc.TLS, pConfig uintptr)

//go:linkname _fts5ExprPhraseFree goforj.dev/sqlite/internal/engine/sqlpart3._fts5ExprPhraseFree
func _fts5ExprPhraseFree(tls *libc.TLS, pPhrase uintptr)

//go:linkname _sqlite3Fts5ParseNearsetFree goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3Fts5ParseNearsetFree
func _sqlite3Fts5ParseNearsetFree(tls *libc.TLS, pNear uintptr)

//go:linkname _fts5ExprAssignXNext goforj.dev/sqlite/internal/engine/sqlpart3._fts5ExprAssignXNext
func _fts5ExprAssignXNext(tls *libc.TLS, pNode uintptr)

//go:linkname _fts5ExprAddChildren goforj.dev/sqlite/internal/engine/sqlpart2._fts5ExprAddChildren
func _fts5ExprAddChildren(tls *libc.TLS, p uintptr, pSub uintptr)

//go:linkname _fts5ParseTokenize goforj.dev/sqlite/internal/engine/sqlpart6._fts5ParseTokenize
func _fts5ParseTokenize(tls *libc.TLS, pContext uintptr, tflags int32, pToken uintptr, nToken int32, iUnused1 int32, iUnused2 int32) int32

//go:linkname Xsqlite3_value_nochange goforj.dev/sqlite/internal/engine/sqlpart6.Xsqlite3_value_nochange
func Xsqlite3_value_nochange(tls *libc.TLS, pVal uintptr) (r int32)

//go:linkname Xsqlite3_bind_blob goforj.dev/sqlite/internal/engine/sqlpart3.Xsqlite3_bind_blob
func Xsqlite3_bind_blob(tls *libc.TLS, pStmt uintptr, i int32, zData uintptr, nData int32, __ccgo_fp_xDel uintptr) (r int32)

//go:linkname _sqlite3Fts5TermsetNew goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3Fts5TermsetNew
func _sqlite3Fts5TermsetNew(tls *libc.TLS, pp unsafe.Pointer) (r int32)

//go:linkname _fts5StorageIntegrityCallback goforj.dev/sqlite/internal/engine/sqlpart11._fts5StorageIntegrityCallback
func _fts5StorageIntegrityCallback(tls *libc.TLS, pContext uintptr, tflags int32, pToken uintptr, nToken int32, iUnused1 int32, iUnused2 int32) (r int32)

//go:linkname _sqlite3Fts5TermsetFree goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3Fts5TermsetFree
func _sqlite3Fts5TermsetFree(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3Fts5IndexIntegrityCheck goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3Fts5IndexIntegrityCheck
func _sqlite3Fts5IndexIntegrityCheck(tls *libc.TLS, p uintptr, cksum Tu64, bUseCksum int32) (r int32)

//go:linkname _sqlite3Fts5StorageDeleteAll goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3Fts5StorageDeleteAll
func _sqlite3Fts5StorageDeleteAll(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _fts5StorageSaveTotals goforj.dev/sqlite/internal/engine/sqlpart9._fts5StorageSaveTotals
func _fts5StorageSaveTotals(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _sqlite3GetUInt32 goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3GetUInt32
func _sqlite3GetUInt32(tls *libc.TLS, z uintptr, pI uintptr) (r int32)

//go:linkname _sqlite3StdType goforj.dev/sqlite/internal/engine/sqlbase._sqlite3StdType
var _sqlite3StdType [6]uintptr

//go:linkname _sqlite3IndexHasDuplicateRootPage goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3IndexHasDuplicateRootPage
func _sqlite3IndexHasDuplicateRootPage(tls *libc.TLS, pIndex uintptr) (r int32)

//go:linkname _aKeyword goforj.dev/sqlite/internal/engine/sqlbase._aKeyword
var _aKeyword [7]struct {
	Fi     Tu8
	FnChar Tu8
	Fcode  Tu8
}

//go:linkname _zKeyText goforj.dev/sqlite/internal/engine/sqlbase._zKeyText
var _zKeyText [34]int8

//go:linkname _sqlite3SelectDup goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3SelectDup
func _sqlite3SelectDup(tls *libc.TLS, db uintptr, pDup uintptr, flags int32) (r uintptr)

//go:linkname _sqlite3DbMallocRawNN goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbMallocRawNN
func _sqlite3DbMallocRawNN(tls *libc.TLS, db uintptr, n Tu64) (r uintptr)

//go:linkname _sqlite3SelectDelete goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3SelectDelete
func _sqlite3SelectDelete(tls *libc.TLS, db unsafe.Pointer, p uintptr)

//go:linkname Xsqlite3_log goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_log
func Xsqlite3_log(tls *libc.TLS, iErrCode int32, zFormat uintptr, va uintptr)

//go:linkname Xsqlite3_str_appendchar goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_str_appendchar
func Xsqlite3_str_appendchar(tls *libc.TLS, p uintptr, N int32, c int8)

//go:linkname Xsqlite3_str_append goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_str_append
func Xsqlite3_str_append(tls *libc.TLS, p uintptr, z uintptr, N int32)

//go:linkname _sqlite3StrAccumSetError goforj.dev/sqlite/internal/engine/sqlbase._sqlite3StrAccumSetError
func _sqlite3StrAccumSetError(tls *libc.TLS, p unsafe.Pointer, eError Tu8)

//go:linkname _fts5CursorRowid goforj.dev/sqlite/internal/engine/sqlpart3._fts5CursorRowid
func _fts5CursorRowid(tls *libc.TLS, pCsr uintptr) (r Ti64)

//go:linkname _fts5ColumnSizeCb goforj.dev/sqlite/internal/engine/sqlpart6._fts5ColumnSizeCb
func _fts5ColumnSizeCb(tls *libc.TLS, pContext uintptr, tflags int32, pUnused uintptr, nUnused int32, iUnused1 int32, iUnused2 int32) (r int32)

//go:linkname _fts5ApiPhraseNextColumn goforj.dev/sqlite/internal/engine/sqlpart9._fts5ApiPhraseNextColumn
func _fts5ApiPhraseNextColumn(tls *libc.TLS, pCtx uintptr, pIter uintptr, piCol uintptr)

//go:linkname _sqlite3Fts5GetVarint32 goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3Fts5GetVarint32
func _sqlite3Fts5GetVarint32(tls *libc.TLS, p uintptr, v unsafe.Pointer) (r int32)

//go:linkname _zero goforj.dev/sqlite/internal/engine/sqlbase._zero
var _zero [4]Tu8

//go:linkname _prefixIterSetupTokendataCb goforj.dev/sqlite/internal/engine/sqlpart9._prefixIterSetupTokendataCb
func _prefixIterSetupTokendataCb(tls *libc.TLS, p uintptr, pCtx uintptr, p1 uintptr, pNew uintptr, nNew int32)

//go:linkname _sqlite3VdbeAddOp3 goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3VdbeAddOp3
func _sqlite3VdbeAddOp3(tls *libc.TLS, p uintptr, op int32, p1 int32, p2 int32, p3 int32) (r int32)

//go:linkname _sqlite3FkReferences goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3FkReferences
func _sqlite3FkReferences(tls *libc.TLS, pTab uintptr) (r uintptr)

//go:linkname Xsqlite3_clear_bindings goforj.dev/sqlite/internal/engine/sqlpart7.Xsqlite3_clear_bindings
func Xsqlite3_clear_bindings(tls *libc.TLS, pStmt uintptr) (r int32)

//go:linkname _geopolyFuncParam goforj.dev/sqlite/internal/engine/sqlpart6._geopolyFuncParam
func _geopolyFuncParam(tls *libc.TLS, pCtx uintptr, pVal uintptr, pRc unsafe.Pointer) (r uintptr)

//go:linkname _fts5ApiInvoke goforj.dev/sqlite/internal/engine/sqlpart7._fts5ApiInvoke
func _fts5ApiInvoke(tls *libc.TLS, pAux uintptr, pCsr uintptr, context uintptr, argc int32, argv uintptr)

//go:linkname _sqlite3Fts5IndexOpen goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3Fts5IndexOpen
func _sqlite3Fts5IndexOpen(tls *libc.TLS, pConfig uintptr, bCreate int32, pp uintptr, pzErr uintptr) (r int32)

//go:linkname _sqlite3Fts5StorageOpen goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3Fts5StorageOpen
func _sqlite3Fts5StorageOpen(tls *libc.TLS, pConfig uintptr, pIndex uintptr, bCreate int32, pp uintptr, pzErr uintptr) (r int32)

//go:linkname _sqlite3Fts5ConfigLoad goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3Fts5ConfigLoad
func _sqlite3Fts5ConfigLoad(tls *libc.TLS, pConfig uintptr, iCookie int32) (r int32)

//go:linkname _fts5FreeVtab goforj.dev/sqlite/internal/engine/sqlpart2._fts5FreeVtab
func _fts5FreeVtab(tls *libc.TLS, pTab uintptr)

//go:linkname _sqlite3BtreeSetPagerFlags goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3BtreeSetPagerFlags
func _sqlite3BtreeSetPagerFlags(tls *libc.TLS, p uintptr, pgFlags uint32) (r int32)

//go:linkname _sqlite3WalkExprList goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3WalkExprList
func _sqlite3WalkExprList(tls *libc.TLS, pWalker uintptr, p uintptr) (r int32)

//go:linkname callbackXsqlite3_free goforj.dev/sqlite/internal/engine/sqlbase.callbackXsqlite3_free
func callbackXsqlite3_free() func(tls *libc.TLS, p uintptr)

//go:linkname callback_fts5ExprNodeNext_STRING goforj.dev/sqlite/internal/engine/sqlpart3.callback_fts5ExprNodeNext_STRING
func callback_fts5ExprNodeNext_STRING() func(tls *libc.TLS, pExpr uintptr, pNode uintptr, bFromValid int32, iFrom Ti64) (r int32)

//go:linkname callback_fts5ExprNodeNext_TERM goforj.dev/sqlite/internal/engine/sqlpart3.callback_fts5ExprNodeNext_TERM
func callback_fts5ExprNodeNext_TERM() func(tls *libc.TLS, pExpr uintptr, pNode uintptr, bFromValid int32, iFrom Ti64) (r int32)

const BTREE_SCHEMA_VERSION = 1

const DBFLAG_EncodingFixed = 64

const FTS5_AND = 2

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

const FTS5_INSTTOKEN_SUBTYPE = 73

const FTS5_LCP = 7

const FTS5_LP = 10

const FTS5_MAX_PREFIX_INDEXES = 31

const FTS5_MAX_TOKEN_SIZE = 32768

const FTS5_MINUS = 6

const FTS5_NOT = 3

const FTS5_OR = 1

const FTS5_PATTERN_GLOB = 66

const FTS5_PATTERN_LIKE = 65

const FTS5_PATTERN_NONE = 0

const FTS5_PLAN_MATCH = 1

const FTS5_PLAN_ROWID = 6

const FTS5_PLAN_SCAN = 5

const FTS5_PLAN_SORTED_MATCH = 4

const FTS5_PLAN_SOURCE = 2

const FTS5_PLAN_SPECIAL = 3

const FTS5_PLUS = 14

const FTS5_RCP = 8

const FTS5_REMOVE_DIACRITICS_SIMPLE = 1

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

const FUNC_PERFECT_MATCH = 6

const JT_INNER = 1

const OE_None = 0

const OP_SetCookie = 101

const SQLITE_BUSY = 5

const SQLITE_CORRUPT = 11

const SQLITE_ERROR = 1

const SQLITE_FTS5_MAX_EXPR_DEPTH = 256

const SQLITE_MISMATCH = 20

const SQLITE_MISUSE = 21

const SQLITE_MUTEX_STATIC_LRU = 6

const SQLITE_MUTEX_STATIC_PMEM = 7

const SQLITE_NOMEM = 7

const SQLITE_OK = 0

const SQLITE_PREPARE_PERSISTENT = 1

const SQLITE_PREPARE_SAVESQL = 128

const SQLITE_RANGE = 25

const SQLITE_ROW = 100

const SQLITE_TOOBIG = 18

const SQLITE_UTF16LE = 2

const SQLITE_UTF8 = 1

const SQLITE_VTAB_CONSTRAINT_SUPPORT = 1

const SQLITE_VTAB_INNOCUOUS = 2

const TABTYP_NORM = 0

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

type TBitmask = uint64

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

type TFts5Auxdata = struct {
	FpAux    uintptr
	FpPtr    uintptr
	FxDelete uintptr
	FpNext   uintptr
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

type TFts5PageWriter = struct {
	Fpgno       int32
	FiPrevPgidx int32
	Fbuf        TFts5Buffer
	Fpgidx      TFts5Buffer
	Fterm       TFts5Buffer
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

type TFts5TokenizerModule = struct {
	FzName     uintptr
	FpUserData uintptr
	FbV2Native int32
	Fx1        Tfts5_tokenizer
	Fx2        Tfts5_tokenizer_v2
	FxDestroy  uintptr
	FpNext     uintptr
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

type TGeoPoly = struct {
	FnVertex int32
	Fhdr     [4]uint8
	Fa       [8]TGeoCoord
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

type THashElem = struct {
	Fnext uintptr
	Fprev uintptr
	Fdata uintptr
	FpKey uintptr
	Fh    uint32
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

const TK_AGG_COLUMN = 170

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

type TRtreeDValue = float64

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

type TSorterCompare = uintptr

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

type TTriggerStep = struct {
	Fop        Tu8
	Forconf    Tu8
	FpTrig     uintptr
	FpSelect   uintptr
	FpSrc      uintptr
	FpWhere    uintptr
	FpExprList uintptr
	FpIdList   uintptr
	FpUpsert   uintptr
	FzSpan     uintptr
	FpNext     uintptr
	FpLast     uintptr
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

type Trbu_vfs = struct {
	Fbase     Tsqlite3_vfs
	FpRealVfs uintptr
	Fmutex    uintptr
	FpRbu     uintptr
	FpMain    uintptr
	FpMainRbu uintptr
}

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

const WRC_Continue = 0

const WRC_Prune = 1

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

func Xsqlite3_db_handle(tls *libc.TLS, pStmt uintptr) (r uintptr) {
	var v1 uintptr
	if pStmt != 0 {
		v1 = (*TVdbe)(unsafe.Pointer(pStmt)).Fdb
	} else {
		v1 = uintptr(0)
	}
	return v1
}

func Xsqlite3_db_mutex(tls *libc.TLS, db uintptr) (r uintptr) {
	return (*Tsqlite3)(unsafe.Pointer(db)).Fmutex
}

func Xsqlite3_load_extension(tls *libc.TLS, db uintptr, zFile uintptr, zProc uintptr, pzErrMsg uintptr) int32 {
	return _sqlite3_load_extension__ccgo_gp(tls, db, zFile, zProc, unsafe.Pointer(pzErrMsg))
}

func Xsqlite3_malloc64(tls *libc.TLS, n Tsqlite3_uint64) (r uintptr) {
	if Xsqlite3_initialize(tls) != 0 {
		return uintptr(0)
	}
	return _sqlite3Malloc(tls, n)
}

func Xsqlite3_prepare16_v2(tls *libc.TLS, db uintptr, zSql uintptr, nBytes int32, ppStmt uintptr, pzTail uintptr) (r int32) {
	var rc int32
	rc = _sqlite3Prepare16(tls, db, zSql, nBytes&int32(-2), uint32(SQLITE_PREPARE_SAVESQL), ppStmt, pzTail)
	return rc
}

func Xsqlite3_prepare_v3(tls *libc.TLS, db uintptr, zSql uintptr, nBytes int32, prepFlags uint32, ppStmt uintptr, pzTail uintptr) int32 {
	return _sqlite3_prepare_v3__ccgo_gp(tls, db, zSql, nBytes, prepFlags, unsafe.Pointer(ppStmt), pzTail)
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

func Xsqlite3_result_int64(tls *libc.TLS, pCtx uintptr, iVal Ti64) {
	_sqlite3VdbeMemSetInt64(tls, (*Tsqlite3_context)(unsafe.Pointer(pCtx)).FpOut, iVal)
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

func __ccgo_fp(f interface{}) uintptr {
	type iface [2]uintptr
	return (*iface)(unsafe.Pointer(&f))[1]
}

func _changes(tls *libc.TLS, context uintptr, NotUsed int32, NotUsed2 uintptr) {
	var db uintptr
	db = Xsqlite3_context_db_handle(tls, context)
	_ = NotUsed
	_ = NotUsed2
	Xsqlite3_result_int64(tls, context, Xsqlite3_changes64(tls, db))
}

func _countFinalize(tls *libc.TLS, context uintptr) {
	var p uintptr
	var v1 int64
	p = Xsqlite3_aggregate_context(tls, context, 0)
	if p != 0 {
		v1 = (*TCountCtx)(unsafe.Pointer(p)).Fn
	} else {
		v1 = 0
	}
	Xsqlite3_result_int64(tls, context, v1)
}

func _dense_rankStepFunc(tls *libc.TLS, pCtx uintptr, nArg int32, apArg uintptr) {
	var p uintptr
	p = Xsqlite3_aggregate_context(tls, pCtx, int32(24))
	if p != 0 {
		(*TCallCount)(unsafe.Pointer(p)).FnStep = int64(1)
	}
	_ = nArg
	_ = apArg
}

func _findIndexOrPrimaryKey(tls *libc.TLS, db uintptr, zName uintptr, zDb uintptr) (r uintptr) {
	var pIdx, pTab uintptr
	pIdx = _sqlite3FindIndex(tls, db, zName, zDb)
	if pIdx == 0 {
		pTab = _sqlite3FindTable(tls, db, zName, zDb)
		if pTab != 0 && !((*TTable)(unsafe.Pointer(pTab)).FtabFlags&uint32(128) == uint32(0)) {
			pIdx = _sqlite3PrimaryKeyIndex(tls, pTab)
		}
	}
	return pIdx
}

func _fts5ApiGetAuxdata(tls *libc.TLS, pCtx uintptr, bClear int32) (r uintptr) {
	var pCsr, pData, pRet uintptr
	pCsr = pCtx
	pRet = uintptr(0)
	pData = (*TFts5Cursor)(unsafe.Pointer(pCsr)).FpAuxdata
	for {
		if !(pData != 0) {
			break
		}
		if (*TFts5Auxdata)(unsafe.Pointer(pData)).FpAux == (*TFts5Cursor)(unsafe.Pointer(pCsr)).FpAux {
			break
		}
		goto _1
	_1:
		;
		pData = (*TFts5Auxdata)(unsafe.Pointer(pData)).FpNext
	}
	if pData != 0 {
		pRet = (*TFts5Auxdata)(unsafe.Pointer(pData)).FpPtr
		if bClear != 0 {
			(*TFts5Auxdata)(unsafe.Pointer(pData)).FpPtr = uintptr(0)
			(*TFts5Auxdata)(unsafe.Pointer(pData)).FxDelete = uintptr(0)
		}
	}
	return pRet
}

func _fts5ApiInstCount(tls *libc.TLS, pCtx uintptr, pnInst uintptr) (r int32) {
	var pCsr uintptr
	var rc, v1 int32
	var v2 bool
	pCsr = pCtx
	rc = SQLITE_OK
	if v2 = (*TFts5Cursor)(unsafe.Pointer(pCsr)).Fcsrflags&8 == 0; !v2 {
		v1 = _fts5CacheInstArray(tls, pCsr)
		rc = v1
	}
	if v2 || SQLITE_OK == v1 {
		*(*int32)(unsafe.Pointer(pnInst)) = (*TFts5Cursor)(unsafe.Pointer(pCsr)).FnInstCount
	}
	return rc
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

func _fts5BufferSwap(tls *libc.TLS, p1 unsafe.Pointer, p2 uintptr) {
	var tmp TFts5Buffer
	tmp = *(*TFts5Buffer)(p1)
	*(*TFts5Buffer)(p1) = *(*TFts5Buffer)(unsafe.Pointer(p2))
	*(*TFts5Buffer)(unsafe.Pointer(p2)) = tmp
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

func _fts5DlidxIterEof(tls *libc.TLS, p uintptr, pIter uintptr) (r int32) {
	return libc.BoolInt32((*TFts5Index)(unsafe.Pointer(p)).Frc != SQLITE_OK || (*(*TFts5DlidxLvl)(unsafe.Pointer(pIter + 8))).FbEof != 0)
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

func _fts5ParseFree(tls *libc.TLS, p uintptr) {
	Xsqlite3_free(tls, p)
}

func _fts5ParseStringFromToken(tls *libc.TLS, pToken uintptr, pz unsafe.Pointer) (r int32) {
	var rc int32
	rc = SQLITE_OK
	*(*uintptr)(pz) = _sqlite3Fts5Strndup(tls, unsafe.Pointer(&rc), (*TFts5Token)(unsafe.Pointer(pToken)).Fp, (*TFts5Token)(unsafe.Pointer(pToken)).Fn)
	return rc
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

func _indexWhereClauseMightChange(tls *libc.TLS, pIdx uintptr, aXRef uintptr, chngRowid int32) (r int32) {
	if (*TIndex)(unsafe.Pointer(pIdx)).FpPartIdxWhere == 0 {
		return 0
	}
	return _sqlite3ExprReferencesUpdatedColumn(tls, (*TIndex)(unsafe.Pointer(pIdx)).FpPartIdxWhere, aXRef, chngRowid)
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

func _memdbGetLastError(tls *libc.TLS, pVfs uintptr, a int32, b uintptr) (r int32) {
	return (*(*func(*libc.TLS, uintptr, int32, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_vfs)(unsafe.Pointer((*Tsqlite3_vfs)(unsafe.Pointer(pVfs)).FpAppData)).FxGetLastError})))(tls, (*Tsqlite3_vfs)(unsafe.Pointer(pVfs)).FpAppData, a, b)
}

func _memdbSleep(tls *libc.TLS, pVfs uintptr, nMicro int32) (r int32) {
	return (*(*func(*libc.TLS, uintptr, int32) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_vfs)(unsafe.Pointer((*Tsqlite3_vfs)(unsafe.Pointer(pVfs)).FpAppData)).FxSleep})))(tls, (*Tsqlite3_vfs)(unsafe.Pointer(pVfs)).FpAppData, nMicro)
}

func _pragmaVtabEof(tls *libc.TLS, pVtabCursor uintptr) (r int32) {
	var pCsr uintptr
	pCsr = pVtabCursor
	return libc.BoolInt32((*TPragmaVtabCursor)(unsafe.Pointer(pCsr)).FpPragma == 0)
}

func _rbuVfsDlOpen(tls *libc.TLS, pVfs uintptr, zPath uintptr) (r uintptr) {
	var pRealVfs uintptr
	pRealVfs = (*Trbu_vfs)(unsafe.Pointer(pVfs)).FpRealVfs
	return (*(*func(*libc.TLS, uintptr, uintptr) uintptr)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_vfs)(unsafe.Pointer(pRealVfs)).FxDlOpen})))(tls, pRealVfs, zPath)
}

func _rbuVfsLock(tls *libc.TLS, pFile uintptr, eLock int32) (r int32) {
	var p, pRbu uintptr
	var rc int32
	p = pFile
	pRbu = (*Trbu_file)(unsafe.Pointer(p)).FpRbu
	rc = SQLITE_OK
	if eLock == 4 && ((*Trbu_file)(unsafe.Pointer(p)).FbNolock != 0 || pRbu != 0 && (*Tsqlite3rbu)(unsafe.Pointer(pRbu)).FeStage != 5) {
		rc = int32(SQLITE_BUSY)
	} else {
		rc = (*(*func(*libc.TLS, uintptr, int32) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_io_methods)(unsafe.Pointer((*Tsqlite3_file)(unsafe.Pointer((*Trbu_file)(unsafe.Pointer(p)).FpReal)).FpMethods)).FxLock})))(tls, (*Trbu_file)(unsafe.Pointer(p)).FpReal, eLock)
	}
	return rc
}

func _rbuVfsRandomness(tls *libc.TLS, pVfs uintptr, nByte int32, zBufOut uintptr) (r int32) {
	var pRealVfs uintptr
	pRealVfs = (*Trbu_vfs)(unsafe.Pointer(pVfs)).FpRealVfs
	return (*(*func(*libc.TLS, uintptr, int32, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_vfs)(unsafe.Pointer(pRealVfs)).FxRandomness})))(tls, pRealVfs, nByte, zBufOut)
}

func _rbuVfsSync(tls *libc.TLS, pFile uintptr, flags int32) (r int32) {
	var p uintptr
	p = pFile
	if (*Trbu_file)(unsafe.Pointer(p)).FpRbu != 0 && (*Tsqlite3rbu)(unsafe.Pointer((*Trbu_file)(unsafe.Pointer(p)).FpRbu)).FeStage == 3 {
		if (*Trbu_file)(unsafe.Pointer(p)).FopenFlags&256 != 0 {
			return int32(795)
		}
		return SQLITE_OK
	}
	return (*(*func(*libc.TLS, uintptr, int32) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_io_methods)(unsafe.Pointer((*Tsqlite3_file)(unsafe.Pointer((*Trbu_file)(unsafe.Pointer(p)).FpReal)).FpMethods)).FxSync})))(tls, (*Trbu_file)(unsafe.Pointer(p)).FpReal, flags)
}

func _rtreeBeginTransaction(tls *libc.TLS, pVtab uintptr) (r int32) {
	var pRtree uintptr
	pRtree = pVtab
	(*TRtree)(unsafe.Pointer(pRtree)).FinWrTrans = uint8(1)
	return SQLITE_OK
}

func _sqlite3Fts5ClearLocale(tls *libc.TLS, pConfig uintptr) {
	_sqlite3Fts5SetLocale(tls, pConfig, uintptr(0), 0)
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

func _sqlite3Fts5ExprCheckPoslists(tls *libc.TLS, pExpr uintptr, iRowid Ti64) {
	_fts5ExprCheckPoslists(tls, (*TFts5Expr)(unsafe.Pointer(pExpr)).FpRoot, iRowid)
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

func _sqlite3Fts5IndexLoadConfig(tls *libc.TLS, p uintptr) (r int32) {
	var pStruct uintptr
	pStruct = _fts5StructureRead(tls, p)
	_fts5StructureRelease(tls, pStruct)
	return _fts5IndexReturn(tls, p)
}

func _sqlite3Fts5IndexReads(tls *libc.TLS, p uintptr) (r int32) {
	return (*TFts5Index)(unsafe.Pointer(p)).FnRead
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

func _sqlite3OsDlClose(tls *libc.TLS, pVfs uintptr, pHandle uintptr) {
	(*(*func(*libc.TLS, uintptr, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_vfs)(unsafe.Pointer(pVfs)).FxDlClose})))(tls, pVfs, pHandle)
}

func _sqlite3OsDlError(tls *libc.TLS, pVfs uintptr, nByte int32, zBufOut uintptr) {
	(*(*func(*libc.TLS, uintptr, int32, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_vfs)(unsafe.Pointer(pVfs)).FxDlError})))(tls, pVfs, nByte, zBufOut)
}

func _sqlite3OsDlOpen(tls *libc.TLS, pVfs uintptr, zPath uintptr) (r uintptr) {
	return (*(*func(*libc.TLS, uintptr, uintptr) uintptr)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_vfs)(unsafe.Pointer(pVfs)).FxDlOpen})))(tls, pVfs, zPath)
}

func _sqlite3OsDlSym(tls *libc.TLS, pVfs uintptr, pHdle uintptr, zSym uintptr) (r uintptr) {
	return (*(*func(*libc.TLS, uintptr, uintptr, uintptr) uintptr)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_vfs)(unsafe.Pointer(pVfs)).FxDlSym})))(tls, pVfs, pHdle, zSym)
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

func _sqlite3VdbeDb(tls *libc.TLS, v uintptr) (r uintptr) {
	return (*TVdbe)(unsafe.Pointer(v)).Fdb
}

func _sqlite3VdbePrepareFlags(tls *libc.TLS, v uintptr) (r Tu8) {
	return (*TVdbe)(unsafe.Pointer(v)).FprepFlags
}

func _sqlite3VdbeResetStepResult(tls *libc.TLS, p uintptr) {
	(*TVdbe)(unsafe.Pointer(p)).Frc = SQLITE_OK
}

func _sqlite3VtabImportErrmsg(tls *libc.TLS, p uintptr, pVtab uintptr) {
	var db uintptr
	if (*Tsqlite3_vtab)(unsafe.Pointer(pVtab)).FzErrMsg != 0 {
		db = (*TVdbe)(unsafe.Pointer(p)).Fdb
		_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), (*TVdbe)(unsafe.Pointer(p)).FzErrMsg)
		(*TVdbe)(unsafe.Pointer(p)).FzErrMsg = _sqlite3DbStrDup(tls, db, (*Tsqlite3_vtab)(unsafe.Pointer(pVtab)).FzErrMsg)
		Xsqlite3_free(tls, (*Tsqlite3_vtab)(unsafe.Pointer(pVtab)).FzErrMsg)
		(*Tsqlite3_vtab)(unsafe.Pointer(pVtab)).FzErrMsg = uintptr(0)
	}
}

func _sqlite3WalkExpr(tls *libc.TLS, pWalker uintptr, pExpr uintptr) (r int32) {
	var v1 int32
	if pExpr != 0 {
		v1 = _sqlite3WalkExprNN(tls, pWalker, pExpr)
	} else {
		v1 = WRC_Continue
	}
	return v1
}

func _sqlite3_load_extension__ccgo_gp(tls *libc.TLS, db uintptr, zFile uintptr, zProc uintptr, pzErrMsg unsafe.Pointer) (r int32) {
	var rc int32
	Xsqlite3_mutex_enter(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	rc = _sqlite3LoadExtension(tls, db, zFile, zProc, pzErrMsg)
	rc = _sqlite3ApiExit(tls, db, rc)
	Xsqlite3_mutex_leave(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	return rc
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

func _vdbeIncrMergerSetThreads(tls *libc.TLS, pIncr uintptr) {
	(*TIncrMerger)(unsafe.Pointer(pIncr)).FbUseThread = int32(1)
	(*TSortSubtask)(unsafe.Pointer((*TIncrMerger)(unsafe.Pointer(pIncr)).FpTask)).Ffile2.FiEof -= int64((*TIncrMerger)(unsafe.Pointer(pIncr)).FmxSz)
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
	zCopy = Xsqlite3_mprintf(tls, __ccgo_ts+3958, libc.VaList(bp+8, zName))
	if zCopy == 0 {
		return int32(SQLITE_NOMEM)
	}
	return Xsqlite3_create_function_v2(tls, db, zName, nArg, int32(SQLITE_UTF8), zCopy, __ccgo_fp(_sqlite3InvalidFunction), uintptr(0), uintptr(0), __ccgo_fp(callbackXsqlite3_free()))
}

func _aggregateConvertIndexedExprRefToColumn(tls *libc.TLS, pAggInfo uintptr) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var i int32
	var _ TWalker
	*(*[48]byte)(unsafe.Pointer(bp)) = [48]byte{}
	(*(*TWalker)(unsafe.Pointer(bp))).FxExprCallback = __ccgo_fp(_aggregateIdxEprRefToColCallback)
	i = 0
	for {
		if !(i < (*TAggInfo)(unsafe.Pointer(pAggInfo)).FnFunc) {
			break
		}
		_sqlite3WalkExpr(tls, bp, (*(*TAggInfo_func)(unsafe.Pointer((*TAggInfo)(unsafe.Pointer(pAggInfo)).FaFunc + uintptr(i)*32))).FpFExpr)
		goto _1
	_1:
		;
		i = i + 1
	}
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
				*(*uintptr)(unsafe.Pointer(*(*uintptr)(unsafe.Add(pData, 8)))) = _sqlite3MPrintf(tls, db, __ccgo_ts+20505, libc.VaList(bp+8, *(*uintptr)(unsafe.Pointer(azObj)), *(*uintptr)(unsafe.Pointer(azObj + 1*8)), _azAlterType[*(*Tu32)(unsafe.Add(pData, 24))&7-1], zExtra))
				*(*int32)(unsafe.Add(pData, 20)) = int32(SQLITE_ERROR)
			} else {
				if (*Tsqlite3)(unsafe.Pointer(db)).Fflags&1 != 0 {
					*(*int32)(unsafe.Add(pData, 20)) = _sqlite3CorruptError(tls, int32(148895))
				} else {
					if *(*uintptr)(unsafe.Pointer(azObj + 1*8)) != 0 {
						v1 = *(*uintptr)(unsafe.Pointer(azObj + 1*8))
					} else {
						v1 = __ccgo_ts + 5665
					}
					zObj = v1
					z = _sqlite3MPrintf(tls, db, __ccgo_ts+20533, libc.VaList(bp+8, zObj))
					if zExtra != 0 && *(*int8)(unsafe.Pointer(zExtra)) != 0 {
						z = _sqlite3MPrintf(tls, db, __ccgo_ts+20564, libc.VaList(bp+8, z, zExtra))
					}
					*(*uintptr)(unsafe.Pointer(*(*uintptr)(unsafe.Add(pData, 8)))) = z
					*(*int32)(unsafe.Add(pData, 20)) = _sqlite3CorruptError(tls, int32(148902))
				}
			}
		}
	}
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
			libc.X__builtin___memcpy_chk(tls, p, uintptr(unsafe.Pointer(&_aAsciiTokenChar)), uint64(128), ^t__predefined_size_t(0))
			i = 0
			for {
				if !(rc == SQLITE_OK && i < nArg) {
					break
				}
				zArg = *(*uintptr)(unsafe.Pointer(azArg + uintptr(i+1)*8))
				if 0 == Xsqlite3_stricmp(tls, *(*uintptr)(unsafe.Pointer(azArg + uintptr(i)*8)), __ccgo_ts+42490) {
					_fts5AsciiAddExceptions(tls, p, zArg, int32(1))
				} else {
					if 0 == Xsqlite3_stricmp(tls, *(*uintptr)(unsafe.Pointer(azArg + uintptr(i)*8)), __ccgo_ts+42501) {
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
		libc.X__builtin___memset_chk(tls, aFreq, 0, uint64(8)*uint64((*TFts5Bm25Data)(unsafe.Pointer(pData)).FnPhrase), ^t__predefined_size_t(0))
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
			libc.X__builtin___memset_chk(tls, p, 0, uint64(nByte), ^t__predefined_size_t(0))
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

func _fts5CloneColset(tls *libc.TLS, pRc unsafe.Pointer, pOrig uintptr) (r uintptr) {
	var nByte Tsqlite3_int64
	var pRet uintptr
	if pOrig != 0 {
		nByte = int64(uint64(8) * uint64(((*TFts5Colset)(unsafe.Pointer(pOrig)).FnCol+int32(2))/int32(2)))
		pRet = _sqlite3Fts5MallocZero(tls, pRc, nByte)
		if pRet != 0 {
			libc.X__builtin___memcpy_chk(tls, pRet, pOrig, uint64(nByte), ^t__predefined_size_t(0))
		}
	} else {
		pRet = uintptr(0)
	}
	return pRet
}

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
		libc.X__builtin___memcpy_chk(tls, zOut, zIn, uint64(nIn+int64(1)), ^t__predefined_size_t(0))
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

func _fts5ConfigParseColumn(tls *libc.TLS, p uintptr, zCol uintptr, zArg uintptr, pzErr uintptr, pbUnindexed unsafe.Pointer) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var rc, v1 int32
	var v2 uintptr
	rc = SQLITE_OK
	if 0 == Xsqlite3_stricmp(tls, zCol, __ccgo_ts+38624) || 0 == Xsqlite3_stricmp(tls, zCol, __ccgo_ts+18399) {
		*(*uintptr)(unsafe.Pointer(pzErr)) = Xsqlite3_mprintf(tls, __ccgo_ts+38629, libc.VaList(bp+8, zCol))
		rc = int32(SQLITE_ERROR)
	} else {
		if zArg != 0 {
			if 0 == Xsqlite3_stricmp(tls, zArg, __ccgo_ts+38659) {
				*(*Tu8)(unsafe.Pointer((*TFts5Config)(unsafe.Pointer(p)).FabUnindexed + uintptr((*TFts5Config)(unsafe.Pointer(p)).FnCol))) = uint8(1)
				*(*int32)(pbUnindexed) = int32(1)
			} else {
				*(*uintptr)(unsafe.Pointer(pzErr)) = Xsqlite3_mprintf(tls, __ccgo_ts+38669, libc.VaList(bp+8, zArg))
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

func _fts5ConfigParseSpecial(tls *libc.TLS, pConfig uintptr, zCmd uintptr, zArg uintptr, pzErr uintptr) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var aDetail [4]TFts5Enum
	var azArg, p, p1, p2, pSpace uintptr
	var bFirst, nByte, nCmd, nPre, rc, v2 int32
	var nArg Tsqlite3_int64
	rc = SQLITE_OK
	nCmd = int32(libc.Xstrlen(tls, zCmd))
	if Xsqlite3_strnicmp(tls, __ccgo_ts+38063, zCmd, nCmd) == 0 {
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
				*(*uintptr)(unsafe.Pointer(pzErr)) = Xsqlite3_mprintf(tls, __ccgo_ts+38070, 0)
				rc = int32(SQLITE_ERROR)
				break
			}
			if (*TFts5Config)(unsafe.Pointer(pConfig)).FnPrefix == 31 {
				*(*uintptr)(unsafe.Pointer(pzErr)) = Xsqlite3_mprintf(tls, __ccgo_ts+38101, libc.VaList(bp+8, int32(FTS5_MAX_PREFIX_INDEXES)))
				rc = int32(SQLITE_ERROR)
				break
			}
			for int32(*(*int8)(unsafe.Pointer(p))) >= 48 && int32(*(*int8)(unsafe.Pointer(p))) <= 57 && nPre < 1000 {
				nPre = nPre*10 + (int32(*(*int8)(unsafe.Pointer(p))) - 48)
				p = p + 1
			}
			if nPre <= 0 || nPre >= 1000 {
				*(*uintptr)(unsafe.Pointer(pzErr)) = Xsqlite3_mprintf(tls, __ccgo_ts+38134, 0)
				rc = int32(SQLITE_ERROR)
				break
			}
			*(*int32)(unsafe.Pointer((*TFts5Config)(unsafe.Pointer(pConfig)).FaPrefix + uintptr((*TFts5Config)(unsafe.Pointer(pConfig)).FnPrefix)*4)) = nPre
			(*TFts5Config)(unsafe.Pointer(pConfig)).FnPrefix = (*TFts5Config)(unsafe.Pointer(pConfig)).FnPrefix + 1
			bFirst = 0
		}
		return rc
	}
	if Xsqlite3_strnicmp(tls, __ccgo_ts+38171, zCmd, nCmd) == 0 {
		p1 = zArg
		nArg = int64(libc.Xstrlen(tls, zArg) + 1)
		azArg = _sqlite3Fts5MallocZero(tls, unsafe.Pointer(&rc), int64(uint64(10)*uint64(nArg)))
		if azArg != 0 {
			pSpace = azArg + uintptr(nArg)*8
			if (*TFts5Config)(unsafe.Pointer(pConfig)).Ft.FazArg != 0 {
				*(*uintptr)(unsafe.Pointer(pzErr)) = Xsqlite3_mprintf(tls, __ccgo_ts+38180, 0)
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
						libc.X__builtin___memcpy_chk(tls, pSpace, p2, uint64(int64(p1)-int64(p2)), ^t__predefined_size_t(0))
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
					*(*uintptr)(unsafe.Pointer(pzErr)) = Xsqlite3_mprintf(tls, __ccgo_ts+38213, 0)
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
	if Xsqlite3_strnicmp(tls, __ccgo_ts+38247, zCmd, nCmd) == 0 {
		if (*TFts5Config)(unsafe.Pointer(pConfig)).FeContent != FTS5_CONTENT_NORMAL {
			*(*uintptr)(unsafe.Pointer(pzErr)) = Xsqlite3_mprintf(tls, __ccgo_ts+38255, 0)
			rc = int32(SQLITE_ERROR)
		} else {
			if *(*int8)(unsafe.Pointer(zArg)) != 0 {
				(*TFts5Config)(unsafe.Pointer(pConfig)).FeContent = int32(FTS5_CONTENT_EXTERNAL)
				(*TFts5Config)(unsafe.Pointer(pConfig)).FzContent = _sqlite3Fts5Mprintf(tls, unsafe.Pointer(&rc), __ccgo_ts+38287, libc.VaList(bp+8, (*TFts5Config)(unsafe.Pointer(pConfig)).FzDb, zArg))
			} else {
				(*TFts5Config)(unsafe.Pointer(pConfig)).FeContent = int32(FTS5_CONTENT_NONE)
			}
		}
		return rc
	}
	if Xsqlite3_strnicmp(tls, __ccgo_ts+38293, zCmd, nCmd) == 0 {
		if int32(*(*int8)(unsafe.Pointer(zArg))) != 48 && int32(*(*int8)(unsafe.Pointer(zArg))) != 49 || int32(*(*int8)(unsafe.Pointer(zArg + 1))) != 0 {
			*(*uintptr)(unsafe.Pointer(pzErr)) = Xsqlite3_mprintf(tls, __ccgo_ts+38312, 0)
			rc = int32(SQLITE_ERROR)
		} else {
			(*TFts5Config)(unsafe.Pointer(pConfig)).FbContentlessDelete = libc.BoolInt32(int32(*(*int8)(unsafe.Pointer(zArg))) == 49)
		}
		return rc
	}
	if Xsqlite3_strnicmp(tls, __ccgo_ts+38355, zCmd, nCmd) == 0 {
		if int32(*(*int8)(unsafe.Pointer(zArg))) != 48 && int32(*(*int8)(unsafe.Pointer(zArg))) != 49 || int32(*(*int8)(unsafe.Pointer(zArg + 1))) != 0 {
			*(*uintptr)(unsafe.Pointer(pzErr)) = Xsqlite3_mprintf(tls, __ccgo_ts+38312, 0)
			rc = int32(SQLITE_ERROR)
		} else {
			(*TFts5Config)(unsafe.Pointer(pConfig)).FbContentlessUnindexed = libc.BoolInt32(int32(*(*int8)(unsafe.Pointer(zArg))) == 49)
		}
		return rc
	}
	if Xsqlite3_strnicmp(tls, __ccgo_ts+38377, zCmd, nCmd) == 0 {
		if (*TFts5Config)(unsafe.Pointer(pConfig)).FzContentRowid != 0 {
			*(*uintptr)(unsafe.Pointer(pzErr)) = Xsqlite3_mprintf(tls, __ccgo_ts+38391, 0)
			rc = int32(SQLITE_ERROR)
		} else {
			(*TFts5Config)(unsafe.Pointer(pConfig)).FzContentRowid = _sqlite3Fts5Strndup(tls, unsafe.Pointer(&rc), zArg, -int32(1))
		}
		return rc
	}
	if Xsqlite3_strnicmp(tls, __ccgo_ts+38429, zCmd, nCmd) == 0 {
		if int32(*(*int8)(unsafe.Pointer(zArg))) != 48 && int32(*(*int8)(unsafe.Pointer(zArg))) != 49 || int32(*(*int8)(unsafe.Pointer(zArg + 1))) != 0 {
			*(*uintptr)(unsafe.Pointer(pzErr)) = Xsqlite3_mprintf(tls, __ccgo_ts+38440, 0)
			rc = int32(SQLITE_ERROR)
		} else {
			(*TFts5Config)(unsafe.Pointer(pConfig)).FbColumnsize = libc.BoolInt32(int32(*(*int8)(unsafe.Pointer(zArg))) == 49)
		}
		return rc
	}
	if Xsqlite3_strnicmp(tls, __ccgo_ts+38475, zCmd, nCmd) == 0 {
		if int32(*(*int8)(unsafe.Pointer(zArg))) != 48 && int32(*(*int8)(unsafe.Pointer(zArg))) != 49 || int32(*(*int8)(unsafe.Pointer(zArg + 1))) != 0 {
			*(*uintptr)(unsafe.Pointer(pzErr)) = Xsqlite3_mprintf(tls, __ccgo_ts+38482, 0)
			rc = int32(SQLITE_ERROR)
		} else {
			(*TFts5Config)(unsafe.Pointer(pConfig)).FbLocale = libc.BoolInt32(int32(*(*int8)(unsafe.Pointer(zArg))) == 49)
		}
		return rc
	}
	if Xsqlite3_strnicmp(tls, __ccgo_ts+6072, zCmd, nCmd) == 0 {
		aDetail = [4]TFts5Enum{0: {FzName: __ccgo_ts + 8902, FeVal: int32(FTS5_DETAIL_NONE)}, 1: {FzName: __ccgo_ts + 19468}, 2: {FzName: __ccgo_ts + 38513, FeVal: int32(FTS5_DETAIL_COLUMNS)}, 3: {}}
		v2 = _fts5ConfigSetEnum(tls, unsafe.Pointer(&aDetail), zArg, pConfig+116)
		rc = v2
		if v2 != 0 {
			*(*uintptr)(unsafe.Pointer(pzErr)) = Xsqlite3_mprintf(tls, __ccgo_ts+38521, 0)
		}
		return rc
	}
	if Xsqlite3_strnicmp(tls, __ccgo_ts+38552, zCmd, nCmd) == 0 {
		if int32(*(*int8)(unsafe.Pointer(zArg))) != 48 && int32(*(*int8)(unsafe.Pointer(zArg))) != 49 || int32(*(*int8)(unsafe.Pointer(zArg + 1))) != 0 {
			*(*uintptr)(unsafe.Pointer(pzErr)) = Xsqlite3_mprintf(tls, __ccgo_ts+38562, 0)
			rc = int32(SQLITE_ERROR)
		} else {
			(*TFts5Config)(unsafe.Pointer(pConfig)).FbTokendata = libc.BoolInt32(int32(*(*int8)(unsafe.Pointer(zArg))) == 49)
		}
		return rc
	}
	*(*uintptr)(unsafe.Pointer(pzErr)) = Xsqlite3_mprintf(tls, __ccgo_ts+38596, libc.VaList(bp+8, nCmd, zCmd))
	return int32(SQLITE_ERROR)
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
			libc.X__builtin___memset_chk(tls, pAux, 0, uint64(nByte), ^t__predefined_size_t(0))
			(*TFts5Auxiliary)(unsafe.Pointer(pAux)).FzFunc = pAux + 1*48
			libc.X__builtin___memcpy_chk(tls, (*TFts5Auxiliary)(unsafe.Pointer(pAux)).FzFunc, zName, uint64(nName), ^t__predefined_size_t(0))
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
		zSql = Xsqlite3_mprintf(tls, __ccgo_ts+39655, libc.VaList(bp+8, (*TFts5Config)(unsafe.Pointer(pConfig)).FzDb, (*TFts5Config)(unsafe.Pointer(pConfig)).FzName))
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
		_fts5IndexPrepareStmt(tls, p, unsafe.Pointer(p+104), Xsqlite3_mprintf(tls, __ccgo_ts+39704, libc.VaList(bp+8, (*TFts5Config)(unsafe.Pointer(pConfig)).FzDb, (*TFts5Config)(unsafe.Pointer(pConfig)).FzName)))
	}
	if (*TFts5Index)(unsafe.Pointer(p)).Frc == SQLITE_OK {
		Xsqlite3_bind_int(tls, (*TFts5Index)(unsafe.Pointer(p)).FpIdxDeleter, int32(1), iSegid)
		Xsqlite3_step(tls, (*TFts5Index)(unsafe.Pointer(p)).FpIdxDeleter)
		(*TFts5Index)(unsafe.Pointer(p)).Frc = Xsqlite3_reset(tls, (*TFts5Index)(unsafe.Pointer(p)).FpIdxDeleter)
	}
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
				_sqlite3Fts5ParseError(tls, pParse, __ccgo_ts+39203, 0)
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
			_sqlite3Fts5ParseError(tls, pParse, __ccgo_ts+39223, libc.VaList(bp+8, z))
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
		if (*TFts5Token)(unsafe.Pointer(pToken)).Fn == 2 && libc.Xmemcmp(tls, (*TFts5Token)(unsafe.Pointer(pToken)).Fp, __ccgo_ts+39254, uint64(2)) == 0 {
			tok = int32(FTS5_OR)
		}
		if (*TFts5Token)(unsafe.Pointer(pToken)).Fn == 3 && libc.Xmemcmp(tls, (*TFts5Token)(unsafe.Pointer(pToken)).Fp, __ccgo_ts+39257, uint64(3)) == 0 {
			tok = int32(FTS5_NOT)
		}
		if (*TFts5Token)(unsafe.Pointer(pToken)).Fn == 3 && libc.Xmemcmp(tls, (*TFts5Token)(unsafe.Pointer(pToken)).Fp, __ccgo_ts+32996, uint64(3)) == 0 {
			tok = int32(FTS5_AND)
		}
		break
	}
	*(*uintptr)(pz) = (*TFts5Token)(unsafe.Pointer(pToken)).Fp + uintptr((*TFts5Token)(unsafe.Pointer(pToken)).Fn)
	return tok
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
	libc.X__builtin___memset_chk(tls, aIter, 0, uint64(32)*uint64((*TFts5ExprPhrase)(unsafe.Pointer(pPhrase)).FnTerm), ^t__predefined_size_t(0))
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
				libc.X__builtin___memcpy_chk(tls, aNew, aIter, uint64(32)*uint64(nIter), ^t__predefined_size_t(0))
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
		*(*uintptr)(pzText) = _sqlite3Fts5Mprintf(tls, unsafe.Pointer(&rc), __ccgo_ts+12484, libc.VaList(bp+8, nText, pText))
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
		libc.X__builtin___memset_chk(tls, pCsr+32, 0, uint64(184)-uint64(int64(pCsr+32)-int64(pCsr)), ^t__predefined_size_t(0))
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
				zText = __ccgo_ts + 1730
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
				_fts5SetVtabError(tls, pTab, __ccgo_ts+40573, libc.VaList(bp+8, (*TFts5Config)(unsafe.Pointer(pConfig)).FzName))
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
		zSql = _sqlite3Fts5Mprintf(tls, unsafe.Pointer(&rc), __ccgo_ts+40509, libc.VaList(bp+8, zRankArgs))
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
			(*TFts5FullTable)(unsafe.Pointer(pTab)).Fp.Fbase.FzErrMsg = Xsqlite3_mprintf(tls, __ccgo_ts+40519, libc.VaList(bp+8, zRank))
			rc = int32(SQLITE_ERROR)
		}
	}
	(*TFts5Cursor)(unsafe.Pointer(pCsr)).FpRank = pAux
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

func _fts5Fts5Func(tls *libc.TLS, pCtx uintptr, nArg int32, apArg uintptr) {
	var pGlobal, ppApi uintptr
	pGlobal = Xsqlite3_user_data(tls, pCtx)
	_ = nArg
	ppApi = Xsqlite3_value_pointer(tls, *(*uintptr)(unsafe.Pointer(apArg)), __ccgo_ts+41152)
	if ppApi != 0 {
		*(*uintptr)(unsafe.Pointer(ppApi)) = pGlobal
	}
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
		z = __ccgo_ts + 37910
		Xsqlite3_result_error(tls, pCtx, z, -int32(1))
		return
	}
	eType = Xsqlite3_value_numeric_type(tls, *(*uintptr)(unsafe.Pointer(apVal)))
	if eType != 1 {
		z1 = __ccgo_ts + 37966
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
		*(*uintptr)(unsafe.Add(p, 96)) = Xsqlite3_mprintf(tls, __ccgo_ts+37805, libc.VaList(bp+8, *(*uintptr)(unsafe.Add(p, 96)), n, z))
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
		zErr = __ccgo_ts + 37812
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

func _fts5IndexCorruptRowid(tls *libc.TLS, pIdx uintptr, iRowid Ti64) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	(*TFts5Index)(unsafe.Pointer(pIdx)).Frc = int32(267)
	_sqlite3Fts5ConfigErrmsg(tls, (*TFts5Index)(unsafe.Pointer(pIdx)).FpConfig, __ccgo_ts+39458, libc.VaList(bp+8, iRowid, (*TFts5Config)(unsafe.Pointer((*TFts5Index)(unsafe.Pointer(pIdx)).FpConfig)).FzName))
	return int32(267)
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
		rc = Xsqlite3_create_module_v2(tls, db, __ccgo_ts+41372, uintptr(unsafe.Pointer(&_fts5Mod)), p, __ccgo_fp(_fts5ModuleDestroy))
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
			rc = Xsqlite3_create_function(tls, db, __ccgo_ts+41372, int32(1), int32(SQLITE_UTF8), p, __ccgo_fp(_fts5Fts5Func), uintptr(0), uintptr(0))
		}
		if rc == SQLITE_OK {
			rc = Xsqlite3_create_function(tls, db, __ccgo_ts+41377, 0, int32(2099201), p, __ccgo_fp(_fts5SourceIdFunc), uintptr(0), uintptr(0))
		}
		if rc == SQLITE_OK {
			rc = Xsqlite3_create_function(tls, db, __ccgo_ts+41392, int32(2), int32(19922945), p, __ccgo_fp(_fts5LocaleFunc), uintptr(0), uintptr(0))
		}
		if rc == SQLITE_OK {
			rc = Xsqlite3_create_function(tls, db, __ccgo_ts+41404, int32(1), int32(18874369), p, __ccgo_fp(_fts5InsttokenFunc), uintptr(0), uintptr(0))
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
		libc.X__builtin___memcpy_chk(tls, pCsr, p+96, uint64(16), ^t__predefined_size_t(0))
		pCsr = pCsr + uintptr(16)
		libc.X__builtin___memcpy_chk(tls, pCsr, zLocale, uint64(nLocale), ^t__predefined_size_t(0))
		pCsr = pCsr + uintptr(nLocale)
		v1 = pCsr
		pCsr = pCsr + 1
		*(*Tu8)(unsafe.Pointer(v1)) = uint8(0x00)
		if zText != 0 {
			libc.X__builtin___memcpy_chk(tls, pCsr, zText, uint64(nText), ^t__predefined_size_t(0))
		}
		Xsqlite3_result_blob(tls, pCtx, pBlob, int32(nBlob), __ccgo_fp(callbackXsqlite3_free()))
	}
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
	libc.X__builtin___memset_chk(tls, bp, 0, uint64(64)*uint64(nBuf+int32(1)), ^t__predefined_size_t(0))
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
			libc.X__builtin___memcpy_chk(tls, (*TFts5Buffer)(unsafe.Pointer(bp+1024)).Fp+uintptr((*TFts5Buffer)(unsafe.Pointer(bp+1024)).Fn), (*(*TFts5Buffer)(unsafe.Pointer(bp + 1040))).Fp, uint64((*(*TFts5Buffer)(unsafe.Pointer(bp + 1040))).Fn), ^t__predefined_size_t(0))
			*(*int32)(unsafe.Pointer(bp + 1024 + 8)) += (*(*TFts5Buffer)(unsafe.Pointer(bp + 1040))).Fn
			if nTail > 0 {
				libc.X__builtin___memcpy_chk(tls, (*TFts5Buffer)(unsafe.Pointer(bp+1024)).Fp+uintptr((*TFts5Buffer)(unsafe.Pointer(bp+1024)).Fn), (*TPrefixMerger)(unsafe.Pointer(pHead)).FaPos+uintptr((*TPrefixMerger)(unsafe.Pointer(pHead)).FiOff), uint64(nTail), ^t__predefined_size_t(0))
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
			libc.X__builtin___memcpy_chk(tls, (*TFts5Buffer)(unsafe.Pointer(bp+1024)).Fp+uintptr((*TFts5Buffer)(unsafe.Pointer(bp+1024)).Fn), (*TFts5DoclistIter)(unsafe.Pointer(pI)).FaPoslist, uint64((*TFts5DoclistIter)(unsafe.Pointer(pI)).FnPoslist+(*TFts5DoclistIter)(unsafe.Pointer(pI)).FnSize), ^t__predefined_size_t(0))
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
		libc.X__builtin___memcpy_chk(tls, (*TFts5TokenizerModule)(unsafe.Pointer(pNew)).FzName, zName, uint64(nName), ^t__predefined_size_t(0))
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
			libc.X__builtin___memset_chk(tls, pSyn, 0, uint64(nByte), ^t__predefined_size_t(0))
			(*TFts5ExprTerm)(unsafe.Pointer(pSyn)).FpTerm = pSyn + 40 + 16
			v1 = nToken
			(*TFts5ExprTerm)(unsafe.Pointer(pSyn)).FnQueryTerm = v1
			(*TFts5ExprTerm)(unsafe.Pointer(pSyn)).FnFullTerm = v1
			libc.X__builtin___memcpy_chk(tls, (*TFts5ExprTerm)(unsafe.Pointer(pSyn)).FpTerm, pToken, uint64(nToken), ^t__predefined_size_t(0))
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
					libc.X__builtin___memset_chk(tls, pNew, 0, uint64(72), ^t__predefined_size_t(0))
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
	libc.X__builtin___memcpy_chk(tls, aBuf, pToken, uint64(nBuf), ^t__predefined_size_t(0))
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
	zBase = __ccgo_ts + 42550
	*(*uintptr)(unsafe.Pointer(bp + 8)) = uintptr(0)
	for nArg > 0 {
		if Xsqlite3_stricmp(tls, *(*uintptr)(unsafe.Pointer(azArg)), __ccgo_ts+42560) == 0 {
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
		libc.X__builtin___memcpy_chk(tls, pRet, *(*uintptr)(unsafe.Pointer(bp + 8)), uint64(32), ^t__predefined_size_t(0))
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
		if nBuf > 3 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42832, aBuf+uintptr(nBuf-3), uint64(3)) {
			if _fts5Porter_MGt0(tls, aBuf, nBuf-3) != 0 {
				libc.X__builtin___memcpy_chk(tls, aBuf+uintptr(nBuf-3), __ccgo_ts+42836, uint64(2), ^t__predefined_size_t(0))
				*(*int32)(pnBuf) = nBuf - 3 + 2
			}
		} else {
			if nBuf > 2 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42839, aBuf+uintptr(nBuf-2), uint64(2)) {
				if _fts5Porter_Vowel(tls, aBuf, nBuf-2) != 0 {
					*(*int32)(pnBuf) = nBuf - 2
					ret = int32(1)
				}
			}
		}
	case int32('n'):
		if nBuf > 3 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42842, aBuf+uintptr(nBuf-3), uint64(3)) {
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
		if nBuf > 2 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42646, aBuf+uintptr(nBuf-2), uint64(2)) {
			libc.X__builtin___memcpy_chk(tls, aBuf+uintptr(nBuf-2), __ccgo_ts+42626, uint64(3), ^t__predefined_size_t(0))
			*(*int32)(pnBuf) = nBuf - 2 + 3
			ret = int32(1)
		}
	case int32('b'):
		if nBuf > 2 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42649, aBuf+uintptr(nBuf-2), uint64(2)) {
			libc.X__builtin___memcpy_chk(tls, aBuf+uintptr(nBuf-2), __ccgo_ts+42652, uint64(3), ^t__predefined_size_t(0))
			*(*int32)(pnBuf) = nBuf - 2 + 3
			ret = int32(1)
		}
	case int32('i'):
		if nBuf > 2 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42656, aBuf+uintptr(nBuf-2), uint64(2)) {
			libc.X__builtin___memcpy_chk(tls, aBuf+uintptr(nBuf-2), __ccgo_ts+42642, uint64(3), ^t__predefined_size_t(0))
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
		if nBuf > 7 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42659, aBuf+uintptr(nBuf-7), uint64(7)) {
			if _fts5Porter_MGt0(tls, aBuf, nBuf-7) != 0 {
				libc.X__builtin___memcpy_chk(tls, aBuf+uintptr(nBuf-7), __ccgo_ts+42626, uint64(3), ^t__predefined_size_t(0))
				*(*int32)(pnBuf) = nBuf - 7 + 3
			}
		} else {
			if nBuf > 6 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42667, aBuf+uintptr(nBuf-6), uint64(6)) {
				if _fts5Porter_MGt0(tls, aBuf, nBuf-6) != 0 {
					libc.X__builtin___memcpy_chk(tls, aBuf+uintptr(nBuf-6), __ccgo_ts+42674, uint64(4), ^t__predefined_size_t(0))
					*(*int32)(pnBuf) = nBuf - 6 + 4
				}
			}
		}
	case int32('c'):
		if nBuf > 4 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42679, aBuf+uintptr(nBuf-4), uint64(4)) {
			if _fts5Porter_MGt0(tls, aBuf, nBuf-4) != 0 {
				libc.X__builtin___memcpy_chk(tls, aBuf+uintptr(nBuf-4), __ccgo_ts+42575, uint64(4), ^t__predefined_size_t(0))
				*(*int32)(pnBuf) = nBuf - 4 + 4
			}
		} else {
			if nBuf > 4 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42684, aBuf+uintptr(nBuf-4), uint64(4)) {
				if _fts5Porter_MGt0(tls, aBuf, nBuf-4) != 0 {
					libc.X__builtin___memcpy_chk(tls, aBuf+uintptr(nBuf-4), __ccgo_ts+42570, uint64(4), ^t__predefined_size_t(0))
					*(*int32)(pnBuf) = nBuf - 4 + 4
				}
			}
		}
	case int32('e'):
		if nBuf > 4 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42689, aBuf+uintptr(nBuf-4), uint64(4)) {
			if _fts5Porter_MGt0(tls, aBuf, nBuf-4) != 0 {
				libc.X__builtin___memcpy_chk(tls, aBuf+uintptr(nBuf-4), __ccgo_ts+42642, uint64(3), ^t__predefined_size_t(0))
				*(*int32)(pnBuf) = nBuf - 4 + 3
			}
		}
	case int32('g'):
		if nBuf > 4 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42694, aBuf+uintptr(nBuf-4), uint64(4)) {
			if _fts5Porter_MGt0(tls, aBuf, nBuf-4) != 0 {
				libc.X__builtin___memcpy_chk(tls, aBuf+uintptr(nBuf-4), __ccgo_ts+17598, uint64(3), ^t__predefined_size_t(0))
				*(*int32)(pnBuf) = nBuf - 4 + 3
			}
		}
	case int32('l'):
		if nBuf > 3 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42699, aBuf+uintptr(nBuf-3), uint64(3)) {
			if _fts5Porter_MGt0(tls, aBuf, nBuf-3) != 0 {
				libc.X__builtin___memcpy_chk(tls, aBuf+uintptr(nBuf-3), __ccgo_ts+42652, uint64(3), ^t__predefined_size_t(0))
				*(*int32)(pnBuf) = nBuf - 3 + 3
			}
		} else {
			if nBuf > 4 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42703, aBuf+uintptr(nBuf-4), uint64(4)) {
				if _fts5Porter_MGt0(tls, aBuf, nBuf-4) != 0 {
					libc.X__builtin___memcpy_chk(tls, aBuf+uintptr(nBuf-4), __ccgo_ts+42567, uint64(2), ^t__predefined_size_t(0))
					*(*int32)(pnBuf) = nBuf - 4 + 2
				}
			} else {
				if nBuf > 5 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42708, aBuf+uintptr(nBuf-5), uint64(5)) {
					if _fts5Porter_MGt0(tls, aBuf, nBuf-5) != 0 {
						libc.X__builtin___memcpy_chk(tls, aBuf+uintptr(nBuf-5), __ccgo_ts+42611, uint64(3), ^t__predefined_size_t(0))
						*(*int32)(pnBuf) = nBuf - 5 + 3
					}
				} else {
					if nBuf > 3 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42714, aBuf+uintptr(nBuf-3), uint64(3)) {
						if _fts5Porter_MGt0(tls, aBuf, nBuf-3) != 0 {
							libc.X__builtin___memcpy_chk(tls, aBuf+uintptr(nBuf-3), __ccgo_ts+42718, uint64(1), ^t__predefined_size_t(0))
							*(*int32)(pnBuf) = nBuf - 3 + 1
						}
					} else {
						if nBuf > 5 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42720, aBuf+uintptr(nBuf-5), uint64(5)) {
							if _fts5Porter_MGt0(tls, aBuf, nBuf-5) != 0 {
								libc.X__builtin___memcpy_chk(tls, aBuf+uintptr(nBuf-5), __ccgo_ts+42634, uint64(3), ^t__predefined_size_t(0))
								*(*int32)(pnBuf) = nBuf - 5 + 3
							}
						}
					}
				}
			}
		}
	case int32('o'):
		if nBuf > 7 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42726, aBuf+uintptr(nBuf-7), uint64(7)) {
			if _fts5Porter_MGt0(tls, aBuf, nBuf-7) != 0 {
				libc.X__builtin___memcpy_chk(tls, aBuf+uintptr(nBuf-7), __ccgo_ts+42642, uint64(3), ^t__predefined_size_t(0))
				*(*int32)(pnBuf) = nBuf - 7 + 3
			}
		} else {
			if nBuf > 5 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42734, aBuf+uintptr(nBuf-5), uint64(5)) {
				if _fts5Porter_MGt0(tls, aBuf, nBuf-5) != 0 {
					libc.X__builtin___memcpy_chk(tls, aBuf+uintptr(nBuf-5), __ccgo_ts+42626, uint64(3), ^t__predefined_size_t(0))
					*(*int32)(pnBuf) = nBuf - 5 + 3
				}
			} else {
				if nBuf > 4 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42740, aBuf+uintptr(nBuf-4), uint64(4)) {
					if _fts5Porter_MGt0(tls, aBuf, nBuf-4) != 0 {
						libc.X__builtin___memcpy_chk(tls, aBuf+uintptr(nBuf-4), __ccgo_ts+42626, uint64(3), ^t__predefined_size_t(0))
						*(*int32)(pnBuf) = nBuf - 4 + 3
					}
				}
			}
		}
	case int32('s'):
		if nBuf > 5 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42745, aBuf+uintptr(nBuf-5), uint64(5)) {
			if _fts5Porter_MGt0(tls, aBuf, nBuf-5) != 0 {
				libc.X__builtin___memcpy_chk(tls, aBuf+uintptr(nBuf-5), __ccgo_ts+42567, uint64(2), ^t__predefined_size_t(0))
				*(*int32)(pnBuf) = nBuf - 5 + 2
			}
		} else {
			if nBuf > 7 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42751, aBuf+uintptr(nBuf-7), uint64(7)) {
				if _fts5Porter_MGt0(tls, aBuf, nBuf-7) != 0 {
					libc.X__builtin___memcpy_chk(tls, aBuf+uintptr(nBuf-7), __ccgo_ts+42638, uint64(3), ^t__predefined_size_t(0))
					*(*int32)(pnBuf) = nBuf - 7 + 3
				}
			} else {
				if nBuf > 7 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42759, aBuf+uintptr(nBuf-7), uint64(7)) {
					if _fts5Porter_MGt0(tls, aBuf, nBuf-7) != 0 {
						libc.X__builtin___memcpy_chk(tls, aBuf+uintptr(nBuf-7), __ccgo_ts+42767, uint64(3), ^t__predefined_size_t(0))
						*(*int32)(pnBuf) = nBuf - 7 + 3
					}
				} else {
					if nBuf > 7 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42771, aBuf+uintptr(nBuf-7), uint64(7)) {
						if _fts5Porter_MGt0(tls, aBuf, nBuf-7) != 0 {
							libc.X__builtin___memcpy_chk(tls, aBuf+uintptr(nBuf-7), __ccgo_ts+42634, uint64(3), ^t__predefined_size_t(0))
							*(*int32)(pnBuf) = nBuf - 7 + 3
						}
					}
				}
			}
		}
	case int32('t'):
		if nBuf > 5 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42779, aBuf+uintptr(nBuf-5), uint64(5)) {
			if _fts5Porter_MGt0(tls, aBuf, nBuf-5) != 0 {
				libc.X__builtin___memcpy_chk(tls, aBuf+uintptr(nBuf-5), __ccgo_ts+42567, uint64(2), ^t__predefined_size_t(0))
				*(*int32)(pnBuf) = nBuf - 5 + 2
			}
		} else {
			if nBuf > 5 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42785, aBuf+uintptr(nBuf-5), uint64(5)) {
				if _fts5Porter_MGt0(tls, aBuf, nBuf-5) != 0 {
					libc.X__builtin___memcpy_chk(tls, aBuf+uintptr(nBuf-5), __ccgo_ts+42638, uint64(3), ^t__predefined_size_t(0))
					*(*int32)(pnBuf) = nBuf - 5 + 3
				}
			} else {
				if nBuf > 6 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42791, aBuf+uintptr(nBuf-6), uint64(6)) {
					if _fts5Porter_MGt0(tls, aBuf, nBuf-6) != 0 {
						libc.X__builtin___memcpy_chk(tls, aBuf+uintptr(nBuf-6), __ccgo_ts+42652, uint64(3), ^t__predefined_size_t(0))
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
		if nBuf > 4 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42798, aBuf+uintptr(nBuf-4), uint64(4)) {
			if _fts5Porter_MGt0(tls, aBuf, nBuf-4) != 0 {
				libc.X__builtin___memcpy_chk(tls, aBuf+uintptr(nBuf-4), __ccgo_ts+42583, uint64(2), ^t__predefined_size_t(0))
				*(*int32)(pnBuf) = nBuf - 4 + 2
			}
		}
	case int32('s'):
		if nBuf > 4 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42803, aBuf+uintptr(nBuf-4), uint64(4)) {
			if _fts5Porter_MGt0(tls, aBuf, nBuf-4) != 0 {
				*(*int32)(pnBuf) = nBuf - 4
			}
		}
	case int32('t'):
		if nBuf > 5 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42808, aBuf+uintptr(nBuf-5), uint64(5)) {
			if _fts5Porter_MGt0(tls, aBuf, nBuf-5) != 0 {
				libc.X__builtin___memcpy_chk(tls, aBuf+uintptr(nBuf-5), __ccgo_ts+42583, uint64(2), ^t__predefined_size_t(0))
				*(*int32)(pnBuf) = nBuf - 5 + 2
			}
		} else {
			if nBuf > 5 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42814, aBuf+uintptr(nBuf-5), uint64(5)) {
				if _fts5Porter_MGt0(tls, aBuf, nBuf-5) != 0 {
					libc.X__builtin___memcpy_chk(tls, aBuf+uintptr(nBuf-5), __ccgo_ts+42583, uint64(2), ^t__predefined_size_t(0))
					*(*int32)(pnBuf) = nBuf - 5 + 2
				}
			}
		}
	case int32('u'):
		if nBuf > 3 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42767, aBuf+uintptr(nBuf-3), uint64(3)) {
			if _fts5Porter_MGt0(tls, aBuf, nBuf-3) != 0 {
				*(*int32)(pnBuf) = nBuf - 3
			}
		}
	case int32('v'):
		if nBuf > 5 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42820, aBuf+uintptr(nBuf-5), uint64(5)) {
			if _fts5Porter_MGt0(tls, aBuf, nBuf-5) != 0 {
				*(*int32)(pnBuf) = nBuf - 5
			}
		}
	case int32('z'):
		if nBuf > 5 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42826, aBuf+uintptr(nBuf-5), uint64(5)) {
			if _fts5Porter_MGt0(tls, aBuf, nBuf-5) != 0 {
				libc.X__builtin___memcpy_chk(tls, aBuf+uintptr(nBuf-5), __ccgo_ts+42567, uint64(2), ^t__predefined_size_t(0))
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
		if nBuf > 2 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42567, aBuf+uintptr(nBuf-2), uint64(2)) {
			if _fts5Porter_MGt1(tls, aBuf, nBuf-2) != 0 {
				*(*int32)(pnBuf) = nBuf - 2
			}
		}
	case int32('c'):
		if nBuf > 4 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42570, aBuf+uintptr(nBuf-4), uint64(4)) {
			if _fts5Porter_MGt1(tls, aBuf, nBuf-4) != 0 {
				*(*int32)(pnBuf) = nBuf - 4
			}
		} else {
			if nBuf > 4 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42575, aBuf+uintptr(nBuf-4), uint64(4)) {
				if _fts5Porter_MGt1(tls, aBuf, nBuf-4) != 0 {
					*(*int32)(pnBuf) = nBuf - 4
				}
			}
		}
	case int32('e'):
		if nBuf > 2 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42580, aBuf+uintptr(nBuf-2), uint64(2)) {
			if _fts5Porter_MGt1(tls, aBuf, nBuf-2) != 0 {
				*(*int32)(pnBuf) = nBuf - 2
			}
		}
	case int32('i'):
		if nBuf > 2 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42583, aBuf+uintptr(nBuf-2), uint64(2)) {
			if _fts5Porter_MGt1(tls, aBuf, nBuf-2) != 0 {
				*(*int32)(pnBuf) = nBuf - 2
			}
		}
	case int32('l'):
		if nBuf > 4 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42586, aBuf+uintptr(nBuf-4), uint64(4)) {
			if _fts5Porter_MGt1(tls, aBuf, nBuf-4) != 0 {
				*(*int32)(pnBuf) = nBuf - 4
			}
		} else {
			if nBuf > 4 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42591, aBuf+uintptr(nBuf-4), uint64(4)) {
				if _fts5Porter_MGt1(tls, aBuf, nBuf-4) != 0 {
					*(*int32)(pnBuf) = nBuf - 4
				}
			}
		}
	case int32('n'):
		if nBuf > 3 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42596, aBuf+uintptr(nBuf-3), uint64(3)) {
			if _fts5Porter_MGt1(tls, aBuf, nBuf-3) != 0 {
				*(*int32)(pnBuf) = nBuf - 3
			}
		} else {
			if nBuf > 5 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42600, aBuf+uintptr(nBuf-5), uint64(5)) {
				if _fts5Porter_MGt1(tls, aBuf, nBuf-5) != 0 {
					*(*int32)(pnBuf) = nBuf - 5
				}
			} else {
				if nBuf > 4 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42606, aBuf+uintptr(nBuf-4), uint64(4)) {
					if _fts5Porter_MGt1(tls, aBuf, nBuf-4) != 0 {
						*(*int32)(pnBuf) = nBuf - 4
					}
				} else {
					if nBuf > 3 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42611, aBuf+uintptr(nBuf-3), uint64(3)) {
						if _fts5Porter_MGt1(tls, aBuf, nBuf-3) != 0 {
							*(*int32)(pnBuf) = nBuf - 3
						}
					}
				}
			}
		}
	case int32('o'):
		if nBuf > 3 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42615, aBuf+uintptr(nBuf-3), uint64(3)) {
			if _fts5Porter_MGt1_and_S_or_T(tls, aBuf, nBuf-3) != 0 {
				*(*int32)(pnBuf) = nBuf - 3
			}
		} else {
			if nBuf > 2 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42619, aBuf+uintptr(nBuf-2), uint64(2)) {
				if _fts5Porter_MGt1(tls, aBuf, nBuf-2) != 0 {
					*(*int32)(pnBuf) = nBuf - 2
				}
			}
		}
	case int32('s'):
		if nBuf > 3 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42622, aBuf+uintptr(nBuf-3), uint64(3)) {
			if _fts5Porter_MGt1(tls, aBuf, nBuf-3) != 0 {
				*(*int32)(pnBuf) = nBuf - 3
			}
		}
	case int32('t'):
		if nBuf > 3 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42626, aBuf+uintptr(nBuf-3), uint64(3)) {
			if _fts5Porter_MGt1(tls, aBuf, nBuf-3) != 0 {
				*(*int32)(pnBuf) = nBuf - 3
			}
		} else {
			if nBuf > 3 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42630, aBuf+uintptr(nBuf-3), uint64(3)) {
				if _fts5Porter_MGt1(tls, aBuf, nBuf-3) != 0 {
					*(*int32)(pnBuf) = nBuf - 3
				}
			}
		}
	case int32('u'):
		if nBuf > 3 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42634, aBuf+uintptr(nBuf-3), uint64(3)) {
			if _fts5Porter_MGt1(tls, aBuf, nBuf-3) != 0 {
				*(*int32)(pnBuf) = nBuf - 3
			}
		}
	case int32('v'):
		if nBuf > 3 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42638, aBuf+uintptr(nBuf-3), uint64(3)) {
			if _fts5Porter_MGt1(tls, aBuf, nBuf-3) != 0 {
				*(*int32)(pnBuf) = nBuf - 3
			}
		}
	case int32('z'):
		if nBuf > 3 && 0 == libc.Xmemcmp(tls, __ccgo_ts+42642, aBuf+uintptr(nBuf-3), uint64(3)) {
			if _fts5Porter_MGt1(tls, aBuf, nBuf-3) != 0 {
				*(*int32)(pnBuf) = nBuf - 3
			}
		}
		break
	}
	return ret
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

func _fts5PrepareStatement(tls *libc.TLS, ppStmt uintptr, pConfig uintptr, zFmt uintptr, va uintptr) (r int32) {
	var ap Tva_list
	var pRet, zSql uintptr
	var rc int32
	pRet = uintptr(0)
	ap = va
	zSql = Xsqlite3_vmprintf(tls, zFmt, ap)
	if zSql == 0 {
		rc = int32(SQLITE_NOMEM)
	} else {
		bp := tls.Alloc(16)
		defer tls.Free(16)
		rc = _sqlite3_prepare_v3__ccgo_gp(tls, (*TFts5Config)(unsafe.Pointer(pConfig)).Fdb, zSql, -int32(1), uint32(SQLITE_PREPARE_PERSISTENT), unsafe.Pointer(&pRet), uintptr(0))
		if rc != SQLITE_OK {
			_sqlite3Fts5ConfigErrmsg(tls, pConfig, __ccgo_ts+3958, libc.VaList(bp+8, Xsqlite3_errmsg(tls, (*TFts5Config)(unsafe.Pointer(pConfig)).Fdb)))
		}
		Xsqlite3_free(tls, zSql)
	}
	*(*uintptr)(unsafe.Pointer(ppStmt)) = pRet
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
		zErr = __ccgo_ts + 37862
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
				libc.X__builtin___memset_chk(tls, aSeen, 0, uint64(nPhrase), ^t__predefined_size_t(0))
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
						libc.X__builtin___memset_chk(tls, aSeen, 0, uint64(nPhrase), ^t__predefined_size_t(0))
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

func _fts5SourceIdFunc(tls *libc.TLS, pCtx uintptr, nArg int32, apUnused uintptr) {
	_ = nArg
	_ = apUnused
	Xsqlite3_result_text(tls, pCtx, __ccgo_ts+41165, -int32(1), uintptr(18446744073709551615))
}

func _fts5SpecialMatch(tls *libc.TLS, pTab uintptr, pCsr uintptr, zQuery uintptr) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var n, rc int32
	var z uintptr
	rc = SQLITE_OK
	z = zQuery
	for int32(*(*int8)(unsafe.Pointer(z))) == 32 {
		z = z + 1
	}
	n = 0
	for {
		if !(*(*int8)(unsafe.Pointer(z + uintptr(n))) != 0 && int32(*(*int8)(unsafe.Pointer(z + uintptr(n)))) != 32) {
			break
		}
		goto _1
	_1:
		;
		n = n + 1
	}
	(*TFts5Cursor)(unsafe.Pointer(pCsr)).FePlan = int32(FTS5_PLAN_SPECIAL)
	if n == 5 && 0 == Xsqlite3_strnicmp(tls, __ccgo_ts+40475, z, n) {
		(*TFts5Cursor)(unsafe.Pointer(pCsr)).FiSpecial = int64(_sqlite3Fts5IndexReads(tls, (*TFts5FullTable)(unsafe.Pointer(pTab)).Fp.FpIndex))
	} else {
		if n == 2 && 0 == Xsqlite3_strnicmp(tls, __ccgo_ts+6054, z, n) {
			(*TFts5Cursor)(unsafe.Pointer(pCsr)).FiSpecial = (*TFts5Cursor)(unsafe.Pointer(pCsr)).FiCsrId
		} else {
			(*TFts5FullTable)(unsafe.Pointer(pTab)).Fp.Fbase.FzErrMsg = Xsqlite3_mprintf(tls, __ccgo_ts+40481, libc.VaList(bp+8, n, z))
			rc = int32(SQLITE_ERROR)
		}
	}
	return rc
}

func _fts5StorageCount(tls *libc.TLS, p uintptr, zSuffix uintptr, pnRow unsafe.Pointer) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var pCnt, pConfig, zSql uintptr
	var rc int32
	pConfig = (*TFts5Storage)(unsafe.Pointer(p)).FpConfig
	zSql = Xsqlite3_mprintf(tls, __ccgo_ts+42458, libc.VaList(bp+8, (*TFts5Config)(unsafe.Pointer(pConfig)).FzDb, (*TFts5Config)(unsafe.Pointer(pConfig)).FzName, zSuffix))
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

func _fts5StorageGetStmt(tls *libc.TLS, p uintptr, eStmt int32, ppStmt unsafe.Pointer, pzErrMsg uintptr) (r int32) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var azStmt [12]uintptr
	var f, i, rc int32
	var pC, zBind, zSql, v2 uintptr
	rc = SQLITE_OK
	if *(*uintptr)(unsafe.Pointer(p + 48 + uintptr(eStmt)*8)) == 0 {
		azStmt = [12]uintptr{0: __ccgo_ts + 41419, 1: __ccgo_ts + 41487, 2: __ccgo_ts + 41556, 3: __ccgo_ts + 41556, 4: __ccgo_ts + 41589, 5: __ccgo_ts + 41628, 6: __ccgo_ts + 41668, 7: __ccgo_ts + 41707, 8: __ccgo_ts + 41750, 9: __ccgo_ts + 41789, 10: __ccgo_ts + 41833, 11: __ccgo_ts + 41873}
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
						v2 = __ccgo_ts + 12336
					} else {
						v2 = __ccgo_ts + 1730
					}
					zBind = _sqlite3Fts5Mprintf(tls, unsafe.Pointer(&rc), __ccgo_ts+41896, libc.VaList(bp+8, zBind, v2, i+1))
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
						zBind = _sqlite3Fts5Mprintf(tls, unsafe.Pointer(&rc), __ccgo_ts+41904, libc.VaList(bp+8, zBind, (*TFts5Config)(unsafe.Pointer(pC)).FnCol+i+2))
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
				v2 = __ccgo_ts + 41911
			} else {
				v2 = __ccgo_ts + 1730
			}
			zSql = Xsqlite3_mprintf(tls, azStmt[eStmt], libc.VaList(bp+8, (*TFts5Config)(unsafe.Pointer(pC)).FzDb, (*TFts5Config)(unsafe.Pointer(pC)).FzName, v2))
		case int32(FTS5_STMT_LOOKUP_DOCSIZE):
			if (*TFts5Config)(unsafe.Pointer(pC)).FbContentlessDelete != 0 {
				v2 = __ccgo_ts + 41914
			} else {
				v2 = __ccgo_ts + 1730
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
				*(*uintptr)(unsafe.Pointer(pzErrMsg)) = Xsqlite3_mprintf(tls, __ccgo_ts+3958, libc.VaList(bp+8, Xsqlite3_errmsg(tls, (*TFts5Config)(unsafe.Pointer(pC)).Fdb)))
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
				if 0 == Xsqlite3_stricmp(tls, *(*uintptr)(unsafe.Pointer(azArg + uintptr(i)*8)), __ccgo_ts+42846) {
					if int32(*(*int8)(unsafe.Pointer(zArg))) != 48 && int32(*(*int8)(unsafe.Pointer(zArg))) != 49 || *(*int8)(unsafe.Pointer(zArg + 1)) != 0 {
						rc = int32(SQLITE_ERROR)
					} else {
						(*TTrigramTokenizer)(unsafe.Pointer(pNew)).FbFold = libc.BoolInt32(int32(*(*int8)(unsafe.Pointer(zArg))) == 48)
					}
				} else {
					if 0 == Xsqlite3_stricmp(tls, *(*uintptr)(unsafe.Pointer(azArg + uintptr(i)*8)), __ccgo_ts+42532) {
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

func _fts5TrimSegments(tls *libc.TLS, p uintptr, pIter uintptr) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var i, iId, iOff, nDiff int32
	var iLeafRowid Ti64
	var pData, pSeg uintptr
	var _ [4]Tu8
	var _ TFts5Buffer
	*(*[16]byte)(unsafe.Pointer(bp)) = [16]byte{}
	i = 0
	for {
		if !(i < (*TFts5Iter)(unsafe.Pointer(pIter)).FnSeg && (*TFts5Index)(unsafe.Pointer(p)).Frc == SQLITE_OK) {
			break
		}
		pSeg = pIter + 104 + uintptr(i)*128
		if (*TFts5SegIter)(unsafe.Pointer(pSeg)).FpSeg == 0 {
		} else {
			if (*TFts5SegIter)(unsafe.Pointer(pSeg)).FpLeaf == 0 {
				(*TFts5StructureSegment)(unsafe.Pointer((*TFts5SegIter)(unsafe.Pointer(pSeg)).FpSeg)).FpgnoLast = 0
				(*TFts5StructureSegment)(unsafe.Pointer((*TFts5SegIter)(unsafe.Pointer(pSeg)).FpSeg)).FpgnoFirst = 0
			} else {
				iOff = (*TFts5SegIter)(unsafe.Pointer(pSeg)).FiTermLeafOffset
				iId = (*TFts5StructureSegment)(unsafe.Pointer((*TFts5SegIter)(unsafe.Pointer(pSeg)).FpSeg)).FiSegid
				*(*[4]Tu8)(unsafe.Pointer(bp + 16)) = [4]Tu8{}
				iLeafRowid = int64(iId)<<int32(37) + int64(0) + int64(0) + int64((*TFts5SegIter)(unsafe.Pointer(pSeg)).FiTermLeafPgno)
				pData = _fts5LeafRead(tls, p, iLeafRowid)
				if pData != 0 {
					if iOff > (*TFts5Data)(unsafe.Pointer(pData)).FszLeaf {
						_fts5IndexCorruptRowid(tls, p, iLeafRowid)
					} else {
						_sqlite3Fts5BufferZero(tls, unsafe.Pointer(bp))
						if !(uint32((*TFts5Buffer)(unsafe.Pointer(bp)).Fn)+uint32((*TFts5Data)(unsafe.Pointer(pData)).Fnn) <= uint32((*TFts5Buffer)(unsafe.Pointer(bp)).FnSpace)) {
							_sqlite3Fts5BufferSize(tls, unsafe.Pointer(p+60), unsafe.Pointer(bp), uint32((*TFts5Data)(unsafe.Pointer(pData)).Fnn+(*TFts5Buffer)(unsafe.Pointer(bp)).Fn))
						}
						_sqlite3Fts5BufferAppendBlob(tls, unsafe.Pointer(p+60), bp, uint32(4), bp+16)
						_sqlite3Fts5BufferAppendVarint(tls, unsafe.Pointer(p+60), unsafe.Pointer(bp), int64((*TFts5SegIter)(unsafe.Pointer(pSeg)).Fterm.Fn))
						_sqlite3Fts5BufferAppendBlob(tls, unsafe.Pointer(p+60), bp, uint32((*TFts5SegIter)(unsafe.Pointer(pSeg)).Fterm.Fn), (*TFts5SegIter)(unsafe.Pointer(pSeg)).Fterm.Fp)
						_sqlite3Fts5BufferAppendBlob(tls, unsafe.Pointer(p+60), bp, uint32((*TFts5Data)(unsafe.Pointer(pData)).FszLeaf-iOff), (*TFts5Data)(unsafe.Pointer(pData)).Fp+uintptr(iOff))
						if (*TFts5Index)(unsafe.Pointer(p)).Frc == SQLITE_OK {
							_fts5PutU16(tls, (*(*TFts5Buffer)(unsafe.Pointer(bp))).Fp+2, uint16((*(*TFts5Buffer)(unsafe.Pointer(bp))).Fn))
						}
						_sqlite3Fts5BufferAppendVarint(tls, unsafe.Pointer(p+60), unsafe.Pointer(bp), int64(4))
						if (*TFts5SegIter)(unsafe.Pointer(pSeg)).FiLeafPgno == (*TFts5SegIter)(unsafe.Pointer(pSeg)).FiTermLeafPgno && (*TFts5SegIter)(unsafe.Pointer(pSeg)).FiEndofDoclist < (*TFts5Data)(unsafe.Pointer(pData)).FszLeaf && (*TFts5SegIter)(unsafe.Pointer(pSeg)).FiPgidxOff <= (*TFts5Data)(unsafe.Pointer(pData)).Fnn {
							nDiff = (*TFts5Data)(unsafe.Pointer(pData)).FszLeaf - (*TFts5SegIter)(unsafe.Pointer(pSeg)).FiEndofDoclist
							_sqlite3Fts5BufferAppendVarint(tls, unsafe.Pointer(p+60), unsafe.Pointer(bp), int64((*(*TFts5Buffer)(unsafe.Pointer(bp))).Fn)-1-int64(nDiff)-4)
							_sqlite3Fts5BufferAppendBlob(tls, unsafe.Pointer(p+60), bp, uint32((*TFts5Data)(unsafe.Pointer(pData)).Fnn-(*TFts5SegIter)(unsafe.Pointer(pSeg)).FiPgidxOff), (*TFts5Data)(unsafe.Pointer(pData)).Fp+uintptr((*TFts5SegIter)(unsafe.Pointer(pSeg)).FiPgidxOff))
						}
						(*TFts5StructureSegment)(unsafe.Pointer((*TFts5SegIter)(unsafe.Pointer(pSeg)).FpSeg)).FpgnoFirst = (*TFts5SegIter)(unsafe.Pointer(pSeg)).FiTermLeafPgno
						_fts5DataDelete(tls, p, int64(iId)<<int32(37)+int64(0)+int64(0)+int64(1), iLeafRowid)
						_fts5DataWrite(tls, p, iLeafRowid, (*(*TFts5Buffer)(unsafe.Pointer(bp))).Fp, (*(*TFts5Buffer)(unsafe.Pointer(bp))).Fn)
					}
					_fts5DataRelease(tls, pData)
				}
			}
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	_sqlite3Fts5BufferFree(tls, bp)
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
						libc.X__builtin___memmove_chk(tls, aNew+uintptr(i+1)*4, aNew+uintptr(i)*4, uint64(nNew-i)*4, ^t__predefined_size_t(0))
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
			zCat = __ccgo_ts + 42512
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
				if 0 == Xsqlite3_stricmp(tls, *(*uintptr)(unsafe.Pointer(azArg + uintptr(i)*8)), __ccgo_ts+42521) {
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
				if 0 == Xsqlite3_stricmp(tls, *(*uintptr)(unsafe.Pointer(azArg + uintptr(i)*8)), __ccgo_ts+42532) {
					if int32(*(*int8)(unsafe.Pointer(zArg))) != 48 && int32(*(*int8)(unsafe.Pointer(zArg))) != 49 && int32(*(*int8)(unsafe.Pointer(zArg))) != 50 || *(*int8)(unsafe.Pointer(zArg + 1)) != 0 {
						rc = int32(SQLITE_ERROR)
					} else {
						(*TUnicode61Tokenizer)(unsafe.Pointer(p)).FeRemoveDiacritic = int32(*(*int8)(unsafe.Pointer(zArg))) - 48
					}
				} else {
					if 0 == Xsqlite3_stricmp(tls, *(*uintptr)(unsafe.Pointer(azArg + uintptr(i)*8)), __ccgo_ts+42490) {
						rc = _fts5UnicodeAddExceptions(tls, p, zArg, int32(1))
					} else {
						if 0 == Xsqlite3_stricmp(tls, *(*uintptr)(unsafe.Pointer(azArg + uintptr(i)*8)), __ccgo_ts+42501) {
							rc = _fts5UnicodeAddExceptions(tls, p, zArg, 0)
						} else {
							if 0 == Xsqlite3_stricmp(tls, *(*uintptr)(unsafe.Pointer(azArg + uintptr(i)*8)), __ccgo_ts+42521) {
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
		libc.X__builtin___memcpy_chk(tls, aFold, (*TUnicode61Tokenizer)(unsafe.Pointer(p)).FaFold, uint64(nFold), ^t__predefined_size_t(0))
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

func _fts5VocabInitVtab(tls *libc.TLS, db uintptr, pAux uintptr, argc int32, argv uintptr, ppVTab uintptr, pzErr uintptr) (r int32) {
	var azSchema [3]uintptr
	var bDb, eType, rc int32
	var nByte, nDb, nTab Ti64
	var pRet, zDb, zTab, zType, v1, v2, v3 uintptr
	azSchema = [3]uintptr{0: __ccgo_ts + 42926, 1: __ccgo_ts + 42966, 2: __ccgo_ts + 43001}
	pRet = uintptr(0)
	rc = SQLITE_OK
	bDb = libc.BoolInt32(argc == 6 && libc.Xstrlen(tls, *(*uintptr)(unsafe.Pointer(argv + 1*8))) == 4 && libc.Xmemcmp(tls, __ccgo_ts+25797, *(*uintptr)(unsafe.Pointer(argv + 1*8)), uint64(4)) == 0)
	if argc != 5 && bDb == 0 {
		*(*uintptr)(unsafe.Pointer(pzErr)) = Xsqlite3_mprintf(tls, __ccgo_ts+43044, 0)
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
			libc.X__builtin___memcpy_chk(tls, (*TFts5VocabTable)(unsafe.Pointer(pRet)).FzFts5Tbl, zTab, uint64(nTab), ^t__predefined_size_t(0))
			libc.X__builtin___memcpy_chk(tls, (*TFts5VocabTable)(unsafe.Pointer(pRet)).FzFts5Db, zDb, uint64(nDb), ^t__predefined_size_t(0))
			_sqlite3Fts5Dequote(tls, (*TFts5VocabTable)(unsafe.Pointer(pRet)).FzFts5Tbl)
			_sqlite3Fts5Dequote(tls, (*TFts5VocabTable)(unsafe.Pointer(pRet)).FzFts5Db)
		}
	}
	*(*uintptr)(unsafe.Pointer(ppVTab)) = pRet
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
		if Xsqlite3_stricmp(tls, zCopy, __ccgo_ts+42875) == 0 {
			*(*int32)(peType) = FTS5_VOCAB_COL
		} else {
			if Xsqlite3_stricmp(tls, zCopy, __ccgo_ts+42879) == 0 {
				*(*int32)(peType) = int32(FTS5_VOCAB_ROW)
			} else {
				if Xsqlite3_stricmp(tls, zCopy, __ccgo_ts+42883) == 0 {
					*(*int32)(peType) = int32(FTS5_VOCAB_INSTANCE)
				} else {
					*(*uintptr)(unsafe.Pointer(pzErr)) = Xsqlite3_mprintf(tls, __ccgo_ts+42892, libc.VaList(bp+8, zCopy))
					rc = int32(SQLITE_ERROR)
				}
			}
		}
		Xsqlite3_free(tls, zCopy)
	}
	return rc
}

func _fts5WriteInit(tls *libc.TLS, p uintptr, pWriter uintptr, iSegid int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var nBuffer int32
	var pConfig uintptr
	nBuffer = (*TFts5Config)(unsafe.Pointer((*TFts5Index)(unsafe.Pointer(p)).FpConfig)).Fpgsz + 20
	*(*[120]byte)(unsafe.Pointer(pWriter)) = [120]byte{}
	(*TFts5SegWriter)(unsafe.Pointer(pWriter)).FiSegid = iSegid
	_fts5WriteDlidxGrow(tls, p, unsafe.Pointer(pWriter), int32(1))
	(*TFts5SegWriter)(unsafe.Pointer(pWriter)).Fwriter.Fpgno = int32(1)
	(*TFts5SegWriter)(unsafe.Pointer(pWriter)).FbFirstTermInPage = uint8(1)
	(*TFts5SegWriter)(unsafe.Pointer(pWriter)).FiBtPage = int32(1)
	_sqlite3Fts5BufferSize(tls, unsafe.Pointer(p+60), unsafe.Pointer(pWriter+8+24), uint32(nBuffer))
	_sqlite3Fts5BufferSize(tls, unsafe.Pointer(p+60), unsafe.Pointer(pWriter+8+8), uint32(nBuffer))
	if (*TFts5Index)(unsafe.Pointer(p)).FpIdxWriter == 0 {
		pConfig = (*TFts5Index)(unsafe.Pointer(p)).FpConfig
		_fts5IndexPrepareStmt(tls, p, unsafe.Pointer(p+96), Xsqlite3_mprintf(tls, __ccgo_ts+39984, libc.VaList(bp+8, (*TFts5Config)(unsafe.Pointer(pConfig)).FzDb, (*TFts5Config)(unsafe.Pointer(pConfig)).FzName)))
	}
	if (*TFts5Index)(unsafe.Pointer(p)).Frc == SQLITE_OK {
		*(*[4]byte)(unsafe.Pointer((*TFts5SegWriter)(unsafe.Pointer(pWriter)).Fwriter.Fbuf.Fp)) = [4]byte{}
		(*TFts5SegWriter)(unsafe.Pointer(pWriter)).Fwriter.Fbuf.Fn = int32(4)
		Xsqlite3_bind_int(tls, (*TFts5Index)(unsafe.Pointer(p)).FpIdxWriter, int32(1), (*TFts5SegWriter)(unsafe.Pointer(pWriter)).FiSegid)
	}
}

func _jsonEachConnect(tls *libc.TLS, db uintptr, pAux uintptr, argc int32, argv uintptr, ppVtab uintptr, pzErr uintptr) (r int32) {
	var pNew uintptr
	var rc, v1 int32
	_ = pzErr
	_ = argc
	_ = pAux
	rc = Xsqlite3_declare_vtab(tls, db, __ccgo_ts+27410)
	if rc == SQLITE_OK {
		pNew = _sqlite3DbMallocZero(tls, db, uint64(40))
		*(*uintptr)(unsafe.Pointer(ppVtab)) = pNew
		if pNew == 0 {
			return int32(SQLITE_NOMEM)
		}
		Xsqlite3_vtab_config(tls, db, int32(SQLITE_VTAB_INNOCUOUS), 0)
		(*TJsonEachConnection)(unsafe.Pointer(pNew)).Fdb = db
		if int32(*(*int8)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(argv)) + 4))) == 98 {
			v1 = int32(2)
		} else {
			v1 = int32(1)
		}
		(*TJsonEachConnection)(unsafe.Pointer(pNew)).FeMode = uint8(v1)
		(*TJsonEachConnection)(unsafe.Pointer(pNew)).FbRecursive = libc.BoolUint8(int32(*(*int8)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(argv)) + uintptr(int32(4)+int32((*TJsonEachConnection)(unsafe.Pointer(pNew)).FeMode))))) == 116)
	}
	return rc
}

func _loadExt(tls *libc.TLS, context uintptr, argc int32, argv uintptr) {
	var db, zErrMsg, zFile, zProc uintptr
	zFile = Xsqlite3_value_text(tls, *(*uintptr)(unsafe.Pointer(argv)))
	db = Xsqlite3_context_db_handle(tls, context)
	zErrMsg = uintptr(0)
	if (*Tsqlite3)(unsafe.Pointer(db)).Fflags&131072 == 0 {
		Xsqlite3_result_error(tls, context, __ccgo_ts+14106, -int32(1))
		return
	}
	if argc == 2 {
		zProc = Xsqlite3_value_text(tls, *(*uintptr)(unsafe.Pointer(argv + 1*8)))
	} else {
		zProc = uintptr(0)
	}
	if zFile != 0 && _sqlite3_load_extension__ccgo_gp(tls, db, zFile, zProc, unsafe.Pointer(&zErrMsg)) != 0 {
		Xsqlite3_result_error(tls, context, zErrMsg, -int32(1))
		Xsqlite3_free(tls, zErrMsg)
	}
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
			libc.X__builtin___memcpy_chk(tls, (*TIndexSample)(unsafe.Pointer(pSample)).Fp, Xsqlite3_column_blob(tls, pStmt, int32(4)), uint64((*TIndexSample)(unsafe.Pointer(pSample)).Fn), ^t__predefined_size_t(0))
		}
		(*TIndex)(unsafe.Pointer(pIdx1)).FnSample = (*TIndex)(unsafe.Pointer(pIdx1)).FnSample + 1
	}
	rc = Xsqlite3_finalize(tls, pStmt)
	if rc == SQLITE_OK {
		_initAvgEq(tls, pPrevIdx)
	}
	return rc
}

func _pcache1Init(tls *libc.TLS, NotUsed uintptr) (r int32) {
	_ = NotUsed
	*(*[144]byte)(unsafe.Pointer(uintptr(unsafe.Pointer(&_pcache1_g)))) = [144]byte{}
	_pcache1_g.FseparateCache = 0
	if _sqlite3Config.FbCoreMutex != 0 {
		_pcache1_g.Fgrp.Fmutex = _sqlite3MutexAlloc(tls, int32(SQLITE_MUTEX_STATIC_LRU))
		_pcache1_g.Fmutex = _sqlite3MutexAlloc(tls, int32(SQLITE_MUTEX_STATIC_PMEM))
	}
	if _pcache1_g.FseparateCache != 0 && _sqlite3Config.FnPage != 0 && _sqlite3Config.FpPage == 0 {
		_pcache1_g.FnInitPage = _sqlite3Config.FnPage
	} else {
		_pcache1_g.FnInitPage = 0
	}
	_pcache1_g.Fgrp.FmxPinned = uint32(10)
	libc.AtomicStorePInt32(uintptr(unsafe.Pointer(&_pcache1_g))+80, int32(1))
	return SQLITE_OK
}

func _rtreeOpen(tls *libc.TLS, pVTab uintptr, ppCursor uintptr) (r int32) {
	var pCsr, pRtree uintptr
	var rc int32
	rc = int32(SQLITE_NOMEM)
	pRtree = pVTab
	pCsr = Xsqlite3_malloc64(tls, uint64(296))
	if pCsr != 0 {
		*(*[296]byte)(unsafe.Pointer(pCsr)) = [296]byte{}
		(*TRtreeCursor)(unsafe.Pointer(pCsr)).Fbase.FpVtab = pVTab
		rc = SQLITE_OK
		(*TRtree)(unsafe.Pointer(pRtree)).FnCursor = (*TRtree)(unsafe.Pointer(pRtree)).FnCursor + 1
	}
	*(*uintptr)(unsafe.Pointer(ppCursor)) = pCsr
	return rc
}

func _sqlite3CorruptError(tls *libc.TLS, lineno int32) (r int32) {
	return _sqlite3ReportError(tls, int32(SQLITE_CORRUPT), lineno, __ccgo_ts+26829)
}

func _sqlite3ExprReferencesUpdatedColumn(tls *libc.TLS, pExpr uintptr, aiChng uintptr, chngRowid int32) (r int32) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var v1 uintptr
	var _ TWalker
	*(*[48]byte)(unsafe.Pointer(bp)) = [48]byte{}
	(*(*TWalker)(unsafe.Pointer(bp))).FeCode = uint16(0)
	(*(*TWalker)(unsafe.Pointer(bp))).FxExprCallback = __ccgo_fp(_checkConstraintExprNode)
	*(*uintptr)(unsafe.Add(unsafe.Pointer(&(*(*TWalker)(unsafe.Pointer(bp))).Fu), 0)) = aiChng
	_sqlite3WalkExpr(tls, bp, pExpr)
	if !(chngRowid != 0) {
		v1 = bp + 36
		*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) & int32(-3))
	}
	return libc.BoolInt32(int32((*(*TWalker)(unsafe.Pointer(bp))).FeCode) != 0)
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
		h = (int32(_sqlite3UpperToLower[uint8(*(*int8)(unsafe.Pointer(zName)))]) + nName) % 23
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
		libc.X__builtin___memcpy_chk(tls, pBest+1*72, zName, uint64(nName+1), ^t__predefined_size_t(0))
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

func _sqlite3FindTable(tls *libc.TLS, db uintptr, zName uintptr, zDatabase uintptr) (r uintptr) {
	var i int32
	var p uintptr
	p = uintptr(0)
	if zDatabase != 0 {
		i = 0
		for {
			if !(i < (*Tsqlite3)(unsafe.Pointer(db)).FnDb) {
				break
			}
			if _sqlite3StrICmp(tls, zDatabase, (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(i)*32))).FzDbSName) == 0 {
				break
			}
			goto _1
		_1:
			;
			i = i + 1
		}
		if i >= (*Tsqlite3)(unsafe.Pointer(db)).FnDb {
			if _sqlite3StrICmp(tls, zDatabase, __ccgo_ts+7210) == 0 {
				i = 0
			} else {
				return uintptr(0)
			}
		}
		p = _sqlite3HashFind(tls, unsafe.Pointer((*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(i)*32))).FpSchema+8), zName)
		if p == 0 && Xsqlite3_strnicmp(tls, zName, __ccgo_ts+7150, int32(7)) == 0 {
			if i == 1 {
				if _sqlite3StrICmp(tls, zName+7, __ccgo_ts+7177+7) == 0 || _sqlite3StrICmp(tls, zName+7, __ccgo_ts+7196+7) == 0 || _sqlite3StrICmp(tls, zName+7, __ccgo_ts+6690+7) == 0 {
					p = _sqlite3HashFind(tls, unsafe.Pointer((*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + 1*32))).FpSchema+8), __ccgo_ts+7158)
				}
			} else {
				if _sqlite3StrICmp(tls, zName+7, __ccgo_ts+7196+7) == 0 {
					p = _sqlite3HashFind(tls, unsafe.Pointer((*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(i)*32))).FpSchema+8), __ccgo_ts+6690)
				}
			}
		}
	} else {
		p = _sqlite3HashFind(tls, unsafe.Pointer((*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + 1*32))).FpSchema+8), zName)
		if p != 0 {
			return p
		}
		p = _sqlite3HashFind(tls, unsafe.Pointer((*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb))).FpSchema+8), zName)
		if p != 0 {
			return p
		}
		i = int32(2)
		for {
			if !(i < (*Tsqlite3)(unsafe.Pointer(db)).FnDb) {
				break
			}
			p = _sqlite3HashFind(tls, unsafe.Pointer((*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(i)*32))).FpSchema+8), zName)
			if p != 0 {
				break
			}
			goto _2
		_2:
			;
			i = i + 1
		}
		if p == 0 && Xsqlite3_strnicmp(tls, zName, __ccgo_ts+7150, int32(7)) == 0 {
			if _sqlite3StrICmp(tls, zName+7, __ccgo_ts+7196+7) == 0 {
				p = _sqlite3HashFind(tls, unsafe.Pointer((*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb))).FpSchema+8), __ccgo_ts+6690)
			} else {
				if _sqlite3StrICmp(tls, zName+7, __ccgo_ts+7177+7) == 0 {
					p = _sqlite3HashFind(tls, unsafe.Pointer((*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + 1*32))).FpSchema+8), __ccgo_ts+7158)
				}
			}
		}
	}
	return p
}

func _sqlite3FixSrcList(tls *libc.TLS, pFix uintptr, pList uintptr) (r int32) {
	bp := tls.Alloc(128)
	defer tls.Free(128)
	var res int32
	var _ TSelect
	res = 0
	if pList != 0 {
		*(*[120]byte)(unsafe.Pointer(bp)) = [120]byte{}
		(*(*TSelect)(unsafe.Pointer(bp))).FpSrc = pList
		res = _sqlite3WalkSelect(tls, pFix+8, bp)
	}
	return res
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
	}{0: {FzFunc: __ccgo_ts + 38024, FxFunc: __ccgo_fp(_fts5SnippetFunction)}, 1: {FzFunc: __ccgo_ts + 38032, FxFunc: __ccgo_fp(_fts5HighlightFunction)}, 2: {FzFunc: __ccgo_ts + 38042, FxFunc: __ccgo_fp(_fts5Bm25Function)}, 3: {FzFunc: __ccgo_ts + 38047, FxFunc: __ccgo_fp(_fts5GetLocaleFunction)}}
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
		libc.X__builtin___memcpy_chk(tls, (*TFts5Buffer)(unsafe.Pointer(pBuf)).Fp+uintptr((*TFts5Buffer)(unsafe.Pointer(pBuf)).Fn), pData, uint64(nData), ^t__predefined_size_t(0))
		v2 = pBuf + 8
		*(*int32)(unsafe.Pointer(v2)) = int32(uint32(*(*int32)(unsafe.Pointer(v2))) + nData)
	}
}

func _sqlite3Fts5ConfigDeclareVtab(tls *libc.TLS, pConfig uintptr) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var i, rc int32
	var zSep, zSql, v2 uintptr
	rc = SQLITE_OK
	zSql = _sqlite3Fts5Mprintf(tls, unsafe.Pointer(&rc), __ccgo_ts+38961, 0)
	i = 0
	for {
		if !(zSql != 0 && i < (*TFts5Config)(unsafe.Pointer(pConfig)).FnCol) {
			break
		}
		if i == 0 {
			v2 = __ccgo_ts + 1730
		} else {
			v2 = __ccgo_ts + 16647
		}
		zSep = v2
		zSql = _sqlite3Fts5Mprintf(tls, unsafe.Pointer(&rc), __ccgo_ts+38977, libc.VaList(bp+8, zSql, zSep, *(*uintptr)(unsafe.Pointer((*TFts5Config)(unsafe.Pointer(pConfig)).FazCol + uintptr(i)*8))))
		goto _1
	_1:
		;
		i = i + 1
	}
	zSql = _sqlite3Fts5Mprintf(tls, unsafe.Pointer(&rc), __ccgo_ts+38984, libc.VaList(bp+8, zSql, (*TFts5Config)(unsafe.Pointer(pConfig)).FzName, __ccgo_ts+38624))
	if zSql != 0 {
		rc = Xsqlite3_declare_vtab(tls, (*TFts5Config)(unsafe.Pointer(pConfig)).Fdb, zSql)
		Xsqlite3_free(tls, zSql)
	}
	return rc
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
	if rc == SQLITE_OK && Xsqlite3_stricmp(tls, (*TFts5Config)(unsafe.Pointer(pRet)).FzName, __ccgo_ts+38624) == 0 {
		*(*uintptr)(unsafe.Pointer(pzErr)) = Xsqlite3_mprintf(tls, __ccgo_ts+38735, libc.VaList(bp+8, (*TFts5Config)(unsafe.Pointer(pRet)).FzName))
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
				*(*uintptr)(unsafe.Pointer(pzErr)) = Xsqlite3_mprintf(tls, __ccgo_ts+38764, libc.VaList(bp+8, zOrig))
				rc = int32(SQLITE_ERROR)
			} else {
				if bOption != 0 {
					if zOne != 0 {
						v1 = zOne
					} else {
						v1 = __ccgo_ts + 1730
					}
					if zTwo != 0 {
						v2 = zTwo
					} else {
						v2 = __ccgo_ts + 1730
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
		*(*uintptr)(unsafe.Pointer(pzErr)) = Xsqlite3_mprintf(tls, __ccgo_ts+38784, 0)
		rc = int32(SQLITE_ERROR)
	}
	if rc == SQLITE_OK && (*TFts5Config)(unsafe.Pointer(pRet)).FbContentlessDelete != 0 && (*TFts5Config)(unsafe.Pointer(pRet)).FbColumnsize == 0 {
		*(*uintptr)(unsafe.Pointer(pzErr)) = Xsqlite3_mprintf(tls, __ccgo_ts+38834, 0)
		rc = int32(SQLITE_ERROR)
	}
	if rc == SQLITE_OK && (*TFts5Config)(unsafe.Pointer(pRet)).FbContentlessUnindexed != 0 && (*TFts5Config)(unsafe.Pointer(pRet)).FeContent != 1 {
		*(*uintptr)(unsafe.Pointer(pzErr)) = Xsqlite3_mprintf(tls, __ccgo_ts+38889, 0)
		rc = int32(SQLITE_ERROR)
	}
	if rc == SQLITE_OK && (*TFts5Config)(unsafe.Pointer(pRet)).FzContent == 0 {
		zTail = uintptr(0)
		if (*TFts5Config)(unsafe.Pointer(pRet)).FeContent == FTS5_CONTENT_NORMAL {
			zTail = __ccgo_ts + 38247
		} else {
			if bUnindexed != 0 && (*TFts5Config)(unsafe.Pointer(pRet)).FbContentlessUnindexed != 0 {
				(*TFts5Config)(unsafe.Pointer(pRet)).FeContent = int32(FTS5_CONTENT_UNINDEXED)
				zTail = __ccgo_ts + 38247
			} else {
				if (*TFts5Config)(unsafe.Pointer(pRet)).FbColumnsize != 0 {
					zTail = __ccgo_ts + 38942
				}
			}
		}
		if zTail != 0 {
			(*TFts5Config)(unsafe.Pointer(pRet)).FzContent = _sqlite3Fts5Mprintf(tls, unsafe.Pointer(&rc), __ccgo_ts+38950, libc.VaList(bp+8, (*TFts5Config)(unsafe.Pointer(pRet)).FzDb, (*TFts5Config)(unsafe.Pointer(pRet)).FzName, zTail))
		}
	}
	if rc == SQLITE_OK && (*TFts5Config)(unsafe.Pointer(pRet)).FzContentRowid == 0 {
		(*TFts5Config)(unsafe.Pointer(pRet)).FzContentRowid = _sqlite3Fts5Strndup(tls, unsafe.Pointer(&rc), __ccgo_ts+18399, -int32(1))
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
				libc.X__builtin___memcpy_chk(tls, pColset, pColsetOrig, uint64(nByte), ^t__predefined_size_t(0))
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
		_sqlite3Fts5ConfigErrmsg(tls, pConfig, __ccgo_ts+41099, libc.VaList(bp+8, *(*uintptr)(unsafe.Pointer(azArg))))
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
				_sqlite3Fts5ConfigErrmsg(tls, pConfig, __ccgo_ts+41121, 0)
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
			libc.X__builtin___memset_chk(tls, pRet, 0, uint64(nByte), ^t__predefined_size_t(0))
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
				libc.X__builtin___memset_chk(tls, pRet, 0, uint64(nByte), ^t__predefined_size_t(0))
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
								v2 = __ccgo_ts + 39348
							} else {
								v2 = __ccgo_ts + 39261
							}
							_sqlite3Fts5ParseError(tls, pParse, __ccgo_ts+39355, libc.VaList(bp+8, v2))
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
						_sqlite3Fts5ParseError(tls, pParse, __ccgo_ts+39405, libc.VaList(bp+8, int32(SQLITE_FTS5_MAX_EXPR_DEPTH)))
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

func _sqlite3Fts5ParseSetColset(tls *libc.TLS, pParse unsafe.Pointer, pExpr uintptr, pColset uintptr) {
	var pFree uintptr
	pFree = pColset
	if (*TFts5Config)(unsafe.Pointer(*(*uintptr)(pParse))).FeDetail == 1 {
		_sqlite3Fts5ParseError(tls, pParse, __ccgo_ts+39295, 0)
	} else {
		_fts5ParseSetColset(tls, pParse, pExpr, pColset, unsafe.Pointer(&pFree))
	}
	Xsqlite3_free(tls, pFree)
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

func _sqlite3Fts5ParserFallback(tls *libc.TLS, iToken int32) (r int32) {
	_ = iToken
	return 0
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
	libc.X__builtin___memset_chk(tls, aTotalSize, 0, uint64(8)*uint64((*TFts5Config)(unsafe.Pointer(pConfig)).FnCol), ^t__predefined_size_t(0))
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
			rc = _fts5StorageCount(tls, p, __ccgo_ts+38247, unsafe.Pointer(&nRow))
			if rc == SQLITE_OK && nRow != (*TFts5Storage)(unsafe.Pointer(p)).FnTotalRow {
				rc = int32(267)
			}
		}
		if rc == SQLITE_OK && (*TFts5Config)(unsafe.Pointer(pConfig)).FbColumnsize != 0 {
			nRow1 = 0
			rc = _fts5StorageCount(tls, p, __ccgo_ts+38942, unsafe.Pointer(&nRow1))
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

func _sqlite3Fts5Strndup(tls *libc.TLS, pRc unsafe.Pointer, pIn uintptr, nIn int32) (r uintptr) {
	var zRet uintptr
	zRet = uintptr(0)
	if *(*int32)(pRc) == SQLITE_OK {
		if nIn < 0 {
			nIn = int32(libc.Xstrlen(tls, pIn))
		}
		zRet = Xsqlite3_malloc64(tls, uint64(int64(nIn)+1))
		if zRet != 0 {
			libc.X__builtin___memcpy_chk(tls, zRet, pIn, uint64(nIn), ^t__predefined_size_t(0))
			*(*int8)(unsafe.Pointer(zRet + uintptr(nIn))) = int8('\000')
		} else {
			*(*int32)(pRc) = int32(SQLITE_NOMEM)
		}
	}
	return zRet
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
	}{0: {FzName: __ccgo_ts + 42550, Fx: Tfts5_tokenizer{FxCreate: __ccgo_fp(_fts5UnicodeCreate), FxDelete: __ccgo_fp(_fts5UnicodeDelete), FxTokenize: __ccgo_fp(_fts5UnicodeTokenize)}}, 1: {FzName: __ccgo_ts + 42869, Fx: Tfts5_tokenizer{FxCreate: __ccgo_fp(_fts5AsciiCreate), FxDelete: __ccgo_fp(_fts5AsciiDelete), FxTokenize: __ccgo_fp(_fts5AsciiTokenize)}}, 2: {FzName: __ccgo_ts + 42861, Fx: Tfts5_tokenizer{FxCreate: __ccgo_fp(_fts5TriCreate), FxDelete: __ccgo_fp(_fts5TriDelete), FxTokenize: __ccgo_fp(_fts5TriTokenize)}}}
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
		rc = (*(*func(*libc.TLS, uintptr, uintptr, uintptr, uintptr, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tfts5_api)(unsafe.Pointer(pApi)).FxCreateTokenizer_v2})))(tls, pApi, __ccgo_ts+42560, pApi, bp+96, uintptr(0))
	}
	return rc
}

func _sqlite3Fts5TokenizerPreload(tls *libc.TLS, p uintptr) (r int32) {
	return libc.BoolInt32((*TFts5TokenizerConfig)(unsafe.Pointer(p)).FnArg >= 1 && 0 == Xsqlite3_stricmp(tls, *(*uintptr)(unsafe.Pointer((*TFts5TokenizerConfig)(unsafe.Pointer(p)).FazArg)), __ccgo_ts+42861))
}

func _sqlite3Fts5VocabInit(tls *libc.TLS, pGlobal uintptr, db uintptr) (r int32) {
	var p uintptr
	p = pGlobal
	return Xsqlite3_create_module_v2(tls, db, __ccgo_ts+43192, uintptr(unsafe.Pointer(&_fts5Vocab)), p, uintptr(0))
}

func _sqlite3IndexBloomable(tls *libc.TLS, pIdx uintptr, N int32) (r int32) {
	var i int32
	i = 0
	for {
		if !(i < N) {
			break
		}
		if _sqlite3StrICmp(tls, *(*uintptr)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FazColl + uintptr(i)*8)), __ccgo_ts+5643) != 0 {
			return 0
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	return int32(1)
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
					_corruptSchema(tls, pData, argv, __ccgo_ts+16173)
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
					_corruptSchema(tls, pData, argv, __ccgo_ts+20572)
				} else {
					if _sqlite3GetUInt32(tls, *(*uintptr)(unsafe.Pointer(argv + 3*8)), pIndex+88) == 0 || (*TIndex)(unsafe.Pointer(pIndex)).Ftnum < 2 || (*TIndex)(unsafe.Pointer(pIndex)).Ftnum > *(*TPgno)(unsafe.Add(pData, 32)) || _sqlite3IndexHasDuplicateRootPage(tls, pIndex) != 0 {
						if _sqlite3Config.FbExtraSchemaChecks != 0 {
							_corruptSchema(tls, pData, argv, __ccgo_ts+16173)
						}
					}
				}
			}
		}
	}
	if *(*uintptr)(unsafe.Pointer(*(*uintptr)(unsafe.Add(pData, 8)))) == 0 {
		pX = (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb)*32))).FpSchema
		if (*TSchema)(unsafe.Pointer(pX)).FtblHash.Fcount+(*TSchema)(unsafe.Pointer(pX)).FidxHash.Fcount+(*TSchema)(unsafe.Pointer(pX)).FtrigHash.Fcount > uint32(*(*int32)(unsafe.Pointer(db + 136 + 13*4))) {
			*(*uintptr)(unsafe.Pointer(*(*uintptr)(unsafe.Add(pData, 8)))) = _sqlite3MPrintf(tls, db, __ccgo_ts+20585, 0)
			*(*int32)(unsafe.Add(pData, 20)) = int32(SQLITE_ERROR)
			return int32(1)
		}
	}
	return 0
}

func _sqlite3InvalidFunction(tls *libc.TLS, context uintptr, NotUsed int32, NotUsed2 uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var zErr, zName uintptr
	zName = Xsqlite3_user_data(tls, context)
	_ = NotUsed
	_ = NotUsed2
	zErr = Xsqlite3_mprintf(tls, __ccgo_ts+26511, libc.VaList(bp+8, zName))
	Xsqlite3_result_error(tls, context, zErr, -int32(1))
	Xsqlite3_free(tls, zErr)
}

func _sqlite3JoinType(tls *libc.TLS, pParse uintptr, pA uintptr, pB uintptr, pC uintptr) (r int32) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var apAll [3]uintptr
	var i, j, jointype int32
	var p, zSp1, zSp2 uintptr
	jointype = 0
	apAll[0] = pA
	apAll[int32(1)] = pB
	apAll[int32(2)] = pC
	i = 0
	for {
		if !(i < 3 && apAll[i] != 0) {
			break
		}
		p = apAll[i]
		j = 0
		for {
			if !(j < int32(uint64(21)/uint64(3))) {
				break
			}
			if (*TToken)(unsafe.Pointer(p)).Fn == uint32(_aKeyword[j].FnChar) && Xsqlite3_strnicmp(tls, (*TToken)(unsafe.Pointer(p)).Fz, uintptr(unsafe.Pointer(&_zKeyText))+uintptr(_aKeyword[j].Fi), int32((*TToken)(unsafe.Pointer(p)).Fn)) == 0 {
				jointype = jointype | int32(_aKeyword[j].Fcode)
				break
			}
			goto _2
		_2:
			;
			j = j + 1
		}
		if j >= int32(uint64(21)/uint64(3)) {
			jointype = jointype | 128
			break
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	if jointype&int32(33) == int32(33) || jointype&128 != 0 || jointype&int32(56) == 32 {
		zSp1 = __ccgo_ts + 11987
		zSp2 = __ccgo_ts + 11987
		if pB == 0 {
			zSp1 = zSp1 + 1
		}
		if pC == 0 {
			zSp2 = zSp2 + 1
		}
		_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+20790, libc.VaList(bp+8, pA, zSp1, pB, zSp2, pC))
		jointype = int32(JT_INNER)
	}
	return jointype
}

func _sqlite3LoadExtension(tls *libc.TLS, db uintptr, zFile uintptr, zProc uintptr, pzErrMsg unsafe.Pointer) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var aHandle, handle, pVfs, zAltEntry, zAltFile, zEntry, v1 uintptr
	var c, cnt, iEntry, iFile, ii, ncFile, rc, v3, v8 int32
	var nMsg Tu64
	var xInit Tsqlite3_loadext_entry
	var v4 bool
	var _ uintptr
	pVfs = (*Tsqlite3)(unsafe.Pointer(db)).FpVfs
	*(*uintptr)(unsafe.Pointer(bp)) = uintptr(0)
	zAltEntry = uintptr(0)
	nMsg = uint64(libc.Xstrlen(tls, zFile))
	if pzErrMsg != nil {
		*(*uintptr)(pzErrMsg) = uintptr(0)
	}
	if (*Tsqlite3)(unsafe.Pointer(db)).Fflags&65536 == 0 {
		if pzErrMsg != nil {
			*(*uintptr)(pzErrMsg) = Xsqlite3_mprintf(tls, __ccgo_ts+14106, 0)
		}
		return int32(SQLITE_ERROR)
	}
	if zProc != 0 {
		v1 = zProc
	} else {
		v1 = __ccgo_ts + 18023
	}
	zEntry = v1
	if nMsg > 1024 {
		goto extension_not_found
	}
	if nMsg == 0 {
		goto extension_not_found
	}
	handle = _sqlite3OsDlOpen(tls, pVfs, zFile)
	ii = 0
	for {
		if !(ii < int32(uint64(8)/uint64(8)) && handle == 0) {
			break
		}
		zAltFile = Xsqlite3_mprintf(tls, __ccgo_ts+14067, libc.VaList(bp+16, zFile, _azEndings[ii]))
		if zAltFile == 0 {
			return int32(SQLITE_NOMEM)
		}
		if nMsg+uint64(libc.Xstrlen(tls, _azEndings[ii]))+1 <= 1024 {
			handle = _sqlite3OsDlOpen(tls, pVfs, zAltFile)
		}
		Xsqlite3_free(tls, zAltFile)
		goto _2
	_2:
		;
		ii = ii + 1
	}
	if handle == 0 {
		goto extension_not_found
	}
	xInit = _sqlite3OsDlSym(tls, pVfs, handle, zEntry)
	if xInit == 0 && zProc == 0 {
		ncFile = _sqlite3Strlen30(tls, zFile)
		cnt = 0
		zAltEntry = Xsqlite3_malloc64(tls, uint64(ncFile+30))
		if zAltEntry == 0 {
			_sqlite3OsDlClose(tls, pVfs, handle)
			return int32(SQLITE_NOMEM)
		}
		for {
			libc.X__builtin___memcpy_chk(tls, zAltEntry, __ccgo_ts+18046, uint64(8), ^t__predefined_size_t(0))
			iFile = ncFile - 1
			for {
				if !(iFile >= 0 && !(int32(*(*int8)(unsafe.Pointer(zFile + uintptr(iFile)))) == int32(47))) {
					break
				}
				goto _6
			_6:
				;
				iFile = iFile - 1
			}
			iFile = iFile + 1
			if Xsqlite3_strnicmp(tls, zFile+uintptr(iFile), __ccgo_ts+18055, int32(3)) == 0 {
				iFile = iFile + 3
			}
			iEntry = int32(8)
			for {
				v3 = int32(*(*int8)(unsafe.Pointer(zFile + uintptr(iFile))))
				c = v3
				if !(v3 != 0 && c != 46) {
					break
				}
				if int32(_sqlite3CtypeMap[uint8(c)])&2 != 0 || cnt != 0 && int32(_sqlite3CtypeMap[uint8(c)])&4 != 0 {
					v8 = iEntry
					iEntry = iEntry + 1
					*(*int8)(unsafe.Pointer(zAltEntry + uintptr(v8))) = int8(_sqlite3UpperToLower[uint32(c)])
				}
				goto _7
			_7:
				;
				iFile = iFile + 1
			}
			libc.X__builtin___memcpy_chk(tls, zAltEntry+uintptr(iEntry), __ccgo_ts+18059, uint64(6), ^t__predefined_size_t(0))
			zEntry = zAltEntry
			xInit = _sqlite3OsDlSym(tls, pVfs, handle, zEntry)
			goto _5
		_5:
			;
			if v4 = xInit == 0; v4 {
				cnt = cnt + 1
				v3 = cnt
			}
			if !(v4 && v3 < 2) {
				break
			}
		}
	}
	if xInit == 0 {
		if pzErrMsg != nil {
			nMsg = nMsg + uint64(libc.Xstrlen(tls, zEntry)+300)
			v1 = Xsqlite3_malloc64(tls, nMsg)
			*(*uintptr)(unsafe.Pointer(bp)) = v1
			*(*uintptr)(pzErrMsg) = v1
			if *(*uintptr)(unsafe.Pointer(bp)) != 0 {
				Xsqlite3_snprintf(tls, int32(nMsg), *(*uintptr)(unsafe.Pointer(bp)), __ccgo_ts+18065, libc.VaList(bp+16, zEntry, zFile))
				_sqlite3OsDlError(tls, pVfs, int32(nMsg-1), *(*uintptr)(unsafe.Pointer(bp)))
			}
		}
		_sqlite3OsDlClose(tls, pVfs, handle)
		Xsqlite3_free(tls, zAltEntry)
		return int32(SQLITE_ERROR)
	}
	Xsqlite3_free(tls, zAltEntry)
	rc = (*(*func(*libc.TLS, uintptr, uintptr, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{xInit})))(tls, db, bp, uintptr(unsafe.Pointer(&_sqlite3Apis)))
	if rc != 0 {
		if rc == int32(256) {
			return SQLITE_OK
		}
		if pzErrMsg != nil {
			*(*uintptr)(pzErrMsg) = Xsqlite3_mprintf(tls, __ccgo_ts+18108, libc.VaList(bp+16, *(*uintptr)(unsafe.Pointer(bp))))
		}
		Xsqlite3_free(tls, *(*uintptr)(unsafe.Pointer(bp)))
		_sqlite3OsDlClose(tls, pVfs, handle)
		return int32(SQLITE_ERROR)
	}
	aHandle = _sqlite3DbMallocZero(tls, db, uint64(uint64(8)*uint64((*Tsqlite3)(unsafe.Pointer(db)).FnExtension+int32(1))))
	if aHandle == 0 {
		return int32(SQLITE_NOMEM)
	}
	if (*Tsqlite3)(unsafe.Pointer(db)).FnExtension > 0 {
		libc.X__builtin___memcpy_chk(tls, aHandle, (*Tsqlite3)(unsafe.Pointer(db)).FaExtension, uint64(8)*uint64((*Tsqlite3)(unsafe.Pointer(db)).FnExtension), ^t__predefined_size_t(0))
	}
	_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), (*Tsqlite3)(unsafe.Pointer(db)).FaExtension)
	(*Tsqlite3)(unsafe.Pointer(db)).FaExtension = aHandle
	v1 = db + 244
	v3 = *(*int32)(unsafe.Pointer(v1))
	*(*int32)(unsafe.Pointer(v1)) = *(*int32)(unsafe.Pointer(v1)) + 1
	*(*uintptr)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaExtension + uintptr(v3)*8)) = handle
	return SQLITE_OK
	goto extension_not_found
extension_not_found:
	;
	if pzErrMsg != nil {
		nMsg = nMsg + 300
		v1 = Xsqlite3_malloc64(tls, nMsg)
		*(*uintptr)(unsafe.Pointer(bp)) = v1
		*(*uintptr)(pzErrMsg) = v1
		if *(*uintptr)(unsafe.Pointer(bp)) != 0 {
			Xsqlite3_snprintf(tls, int32(nMsg), *(*uintptr)(unsafe.Pointer(bp)), __ccgo_ts+18140, libc.VaList(bp+16, int32(FILENAME_MAX), zFile))
			_sqlite3OsDlError(tls, pVfs, int32(nMsg-1), *(*uintptr)(unsafe.Pointer(bp)))
		}
	}
	return int32(SQLITE_ERROR)
}

func _sqlite3MisuseError(tls *libc.TLS, lineno int32) (r int32) {
	return _sqlite3ReportError(tls, int32(SQLITE_MISUSE), lineno, __ccgo_ts+26849)
}

func _sqlite3PreferredTableName(tls *libc.TLS, zName uintptr) (r uintptr) {
	if Xsqlite3_strnicmp(tls, zName, __ccgo_ts+7150, int32(7)) == 0 {
		if _sqlite3StrICmp(tls, zName+7, __ccgo_ts+6690+7) == 0 {
			return __ccgo_ts + 7196
		}
		if _sqlite3StrICmp(tls, zName+7, __ccgo_ts+7158+7) == 0 {
			return __ccgo_ts + 7177
		}
	}
	return zName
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

func _sqlite3SrcItemAttachSubquery(tls *libc.TLS, pParse uintptr, pItem uintptr, pSelect uintptr, dupSelect int32) (r int32) {
	var p, v1 uintptr
	if int32(*(*uint32)(unsafe.Pointer(pItem + 24 + 4))&0x10000>>16) != 0 {
		*(*uintptr)(unsafe.Pointer(pItem + 72)) = uintptr(0)
		libc.SetBitFieldPtr32Uint32(pItem+24+4, uint32(0), 16, 0x10000)
	} else {
		if *(*uintptr)(unsafe.Pointer(pItem + 72)) != 0 {
			_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb), *(*uintptr)(unsafe.Pointer(pItem + 72)))
			*(*uintptr)(unsafe.Pointer(pItem + 72)) = uintptr(0)
		}
	}
	if dupSelect != 0 {
		pSelect = _sqlite3SelectDup(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, pSelect, 0)
		if pSelect == 0 {
			return 0
		}
	}
	v1 = _sqlite3DbMallocRawNN(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, uint64(24))
	*(*uintptr)(unsafe.Pointer(pItem + 72)) = v1
	p = v1
	if p == 0 {
		_sqlite3SelectDelete(tls, unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb), pSelect)
		return 0
	}
	libc.SetBitFieldPtr32Uint32(pItem+24+4, uint32(1), 2, 0x4)
	(*TSubquery)(unsafe.Pointer(p)).FpSelect = pSelect
	libc.X__builtin___memset_chk(tls, p+8, 0, uint64(16), ^t__predefined_size_t(0))
	return int32(1)
}

func _statOpen(tls *libc.TLS, pVTab uintptr, ppCursor uintptr) (r int32) {
	var pCsr, pTab uintptr
	pTab = pVTab
	pCsr = Xsqlite3_malloc64(tls, uint64(2152))
	if pCsr == 0 {
		return int32(SQLITE_NOMEM)
	} else {
		libc.X__builtin___memset_chk(tls, pCsr, 0, uint64(2152), ^t__predefined_size_t(0))
		(*TStatCursor)(unsafe.Pointer(pCsr)).Fbase.FpVtab = pVTab
		(*TStatCursor)(unsafe.Pointer(pCsr)).FiDb = (*TStatTable)(unsafe.Pointer(pTab)).FiDb
	}
	*(*uintptr)(unsafe.Pointer(ppCursor)) = pCsr
	return SQLITE_OK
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
		Xsqlite3_log(tls, int32(SQLITE_NOMEM), __ccgo_ts+1664, libc.VaList(bp+8, _sqlite3MemSize(tls, pPrior), nByte))
	}
	return p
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

const FILENAME_MAX = 1024

func _isSimpleCount(tls *libc.TLS, p uintptr, pAggInfo uintptr) (r uintptr) {
	var pExpr, pTab uintptr
	if (*TSelect)(unsafe.Pointer(p)).FpWhere != 0 || (*TExprList)(unsafe.Pointer((*TSelect)(unsafe.Pointer(p)).FpEList)).FnExpr != 1 || (*TSrcList)(unsafe.Pointer((*TSelect)(unsafe.Pointer(p)).FpSrc)).FnSrc != 1 || int32(*(*uint32)(unsafe.Pointer((*TSelect)(unsafe.Pointer(p)).FpSrc + 8 + 24 + 4))&0x4>>2) != 0 || (*TAggInfo)(unsafe.Pointer(pAggInfo)).FnFunc != 1 || (*TSelect)(unsafe.Pointer(p)).FpHaving != 0 {
		return uintptr(0)
	}
	pTab = (*(*TSrcItem)(unsafe.Pointer((*TSelect)(unsafe.Pointer(p)).FpSrc + 8))).FpSTab
	if !(int32((*TTable)(unsafe.Pointer(pTab)).FeTabType) == int32(0)) {
		return uintptr(0)
	}
	pExpr = (*(*TExprList_item)(unsafe.Pointer((*TSelect)(unsafe.Pointer(p)).FpEList + 8))).FpExpr
	if int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) != 169 {
		return uintptr(0)
	}
	if (*TExpr)(unsafe.Pointer(pExpr)).FpAggInfo != pAggInfo {
		return uintptr(0)
	}
	if (*TFuncDef)(unsafe.Pointer((*(*TAggInfo_func)(unsafe.Pointer((*TAggInfo)(unsafe.Pointer(pAggInfo)).FaFunc))).FpFunc)).FfuncFlags&256 == 0 {
		return uintptr(0)
	}
	if (*TExpr)(unsafe.Pointer(pExpr)).Fflags&uint32(16777220) != 0 {
		return uintptr(0)
	}
	return pTab
}

func _indexCellCompare(tls *libc.TLS, pPage uintptr, idx int32, pIdxKey uintptr, __ccgo_fp_xRecordCompare TRecordCompare) (r int32) {
	var c, nCell, v1 int32
	var pCell uintptr
	var v2 bool
	pCell = (*TMemPage)(unsafe.Pointer(pPage)).FaDataOfst + uintptr(int32((*TMemPage)(unsafe.Pointer(pPage)).FmaskPage)&(int32(*(*Tu8)(unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FaCellIdx + uintptr(int32(2)*idx))))<<int32(8)|int32(*(*Tu8)(unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FaCellIdx + uintptr(int32(2)*idx) + 1)))))
	nCell = int32(*(*Tu8)(unsafe.Pointer(pCell)))
	if nCell <= int32((*TMemPage)(unsafe.Pointer(pPage)).Fmax1bytePayload) {
		if pCell+uintptr(nCell) >= (*TMemPage)(unsafe.Pointer(pPage)).FaDataEnd {
			return int32(99)
		}
		c = (*(*func(*libc.TLS, int32, uintptr, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{__ccgo_fp_xRecordCompare})))(tls, nCell, pCell+1, pIdxKey)
	} else {
		if v2 = !(int32(*(*Tu8)(unsafe.Pointer(pCell + 1)))&int32(128) != 0); v2 {
			v1 = nCell&int32(127)<<int32(7) + int32(*(*Tu8)(unsafe.Pointer(pCell + 1)))
			nCell = v1
		}
		if v2 && v1 <= int32((*TMemPage)(unsafe.Pointer(pPage)).FmaxLocal) {
			if pCell+uintptr(nCell) >= (*TMemPage)(unsafe.Pointer(pPage)).FaDataEnd {
				return int32(99)
			}
			c = (*(*func(*libc.TLS, int32, uintptr, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{__ccgo_fp_xRecordCompare})))(tls, nCell, pCell+2, pIdxKey)
		} else {
			c = int32(99)
		}
	}
	return c
}

func _aggregateIdxEprRefToColCallback(tls *libc.TLS, pWalker uintptr, pExpr uintptr) (r int32) {
	var pAggInfo, pCol uintptr
	_ = pWalker
	if (*TExpr)(unsafe.Pointer(pExpr)).FpAggInfo == 0 {
		return WRC_Continue
	}
	if int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 170 {
		return WRC_Continue
	}
	if int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 169 {
		return WRC_Continue
	}
	if int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 179 {
		return WRC_Continue
	}
	pAggInfo = (*TExpr)(unsafe.Pointer(pExpr)).FpAggInfo
	if int32((*TExpr)(unsafe.Pointer(pExpr)).FiAgg) >= (*TAggInfo)(unsafe.Pointer(pAggInfo)).FnColumn {
		return WRC_Continue
	}
	pCol = (*TAggInfo)(unsafe.Pointer(pAggInfo)).FaCol + uintptr((*TExpr)(unsafe.Pointer(pExpr)).FiAgg)*32
	(*TExpr)(unsafe.Pointer(pExpr)).Fop = uint8(TK_AGG_COLUMN)
	(*TExpr)(unsafe.Pointer(pExpr)).FiTable = (*TAggInfo_col)(unsafe.Pointer(pCol)).FiTable
	(*TExpr)(unsafe.Pointer(pExpr)).FiColumn = int16((*TAggInfo_col)(unsafe.Pointer(pCol)).FiColumn)
	*(*Tu32)(unsafe.Pointer(pExpr + 4)) &= uint32(4294434303)
	return int32(WRC_Prune)
}

func _checkConstraintExprNode(tls *libc.TLS, pWalker uintptr, pExpr uintptr) (r int32) {
	var v1 uintptr
	if int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 168 {
		if int32((*TExpr)(unsafe.Pointer(pExpr)).FiColumn) >= 0 {
			if *(*int32)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pWalker + 40)) + uintptr((*TExpr)(unsafe.Pointer(pExpr)).FiColumn)*4)) >= 0 {
				v1 = pWalker + 36
				*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) | int32(1))
			}
		} else {
			v1 = pWalker + 36
			*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) | int32(2))
		}
	}
	return WRC_Continue
}

func _fkParentIsModified(tls *libc.TLS, pTab uintptr, p uintptr, aChange uintptr, bChngRowid int32) (r int32) {
	var i, iKey int32
	var pCol, zKey uintptr
	i = 0
	for {
		if !(i < (*TFKey)(unsafe.Pointer(p)).FnCol) {
			break
		}
		zKey = (*(*TsColMap)(unsafe.Pointer(p + 64 + uintptr(i)*16))).FzCol
		iKey = 0
		for {
			if !(iKey < int32((*TTable)(unsafe.Pointer(pTab)).FnCol)) {
				break
			}
			if *(*int32)(unsafe.Pointer(aChange + uintptr(iKey)*4)) >= 0 || iKey == int32((*TTable)(unsafe.Pointer(pTab)).FiPKey) && bChngRowid != 0 {
				pCol = (*TTable)(unsafe.Pointer(pTab)).FaCol + uintptr(iKey)*16
				if zKey != 0 {
					if 0 == _sqlite3StrICmp(tls, (*TColumn)(unsafe.Pointer(pCol)).FzCnName, zKey) {
						return int32(1)
					}
				} else {
					if int32((*TColumn)(unsafe.Pointer(pCol)).FcolFlags)&1 != 0 {
						return int32(1)
					}
				}
			}
			goto _2
		_2:
			;
			iKey = iKey + 1
		}
		goto _1
	_1:
		;
		i = i + 1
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

func _fts5UnicodeIsAlnum(tls *libc.TLS, p uintptr, iCode int32) (r int32) {
	return int32(*(*uint8)(unsafe.Pointer(p + 160 + uintptr(_sqlite3Fts5UnicodeCategory(tls, uint32(iCode)))))) ^ _fts5UnicodeIsException(tls, p, iCode)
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

func _prefixIterSetupCb(tls *libc.TLS, p uintptr, pCtx uintptr, p1 uintptr, pNew uintptr, nNew int32) {
	var i, i1, iStore, nMerge int32
	var pSetup uintptr
	pSetup = pCtx
	nMerge = (*TPrefixSetupCtx)(unsafe.Pointer(pSetup)).FnMerge
	if (*TFts5Iter)(unsafe.Pointer(p1)).Fbase.FnData > 0 {
		if (*TFts5Iter)(unsafe.Pointer(p1)).Fbase.FiRowid <= (*TPrefixSetupCtx)(unsafe.Pointer(pSetup)).FiLastRowid && (*TPrefixSetupCtx)(unsafe.Pointer(pSetup)).Fdoclist.Fn > 0 {
			i = 0
			for {
				if !((*TFts5Index)(unsafe.Pointer(p)).Frc == SQLITE_OK && (*TPrefixSetupCtx)(unsafe.Pointer(pSetup)).Fdoclist.Fn != 0) {
					break
				}
				i1 = i * nMerge
				iStore = i1
				for {
					if !(iStore < i1+nMerge) {
						break
					}
					if (*(*TFts5Buffer)(unsafe.Pointer((*TPrefixSetupCtx)(unsafe.Pointer(pSetup)).FaBuf + uintptr(iStore)*16))).Fn == 0 {
						_fts5BufferSwap(tls, unsafe.Pointer(pSetup+48), (*TPrefixSetupCtx)(unsafe.Pointer(pSetup)).FaBuf+uintptr(iStore)*16)
						_sqlite3Fts5BufferZero(tls, unsafe.Pointer(pSetup+48))
						break
					}
					goto _2
				_2:
					;
					iStore = iStore + 1
				}
				if iStore == i1+nMerge {
					(*(*func(*libc.TLS, uintptr, uintptr, int32, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TPrefixSetupCtx)(unsafe.Pointer(pSetup)).FxMerge})))(tls, p, pSetup+48, nMerge, (*TPrefixSetupCtx)(unsafe.Pointer(pSetup)).FaBuf+uintptr(i1)*16)
					iStore = i1
					for {
						if !(iStore < i1+nMerge) {
							break
						}
						_sqlite3Fts5BufferZero(tls, unsafe.Pointer((*TPrefixSetupCtx)(unsafe.Pointer(pSetup)).FaBuf+uintptr(iStore)*16))
						goto _3
					_3:
						;
						iStore = iStore + 1
					}
				}
				goto _1
			_1:
				;
				i = i + 1
			}
			(*TPrefixSetupCtx)(unsafe.Pointer(pSetup)).FiLastRowid = 0
		}
		(*(*func(*libc.TLS, uintptr, Tu64, uintptr, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TPrefixSetupCtx)(unsafe.Pointer(pSetup)).FxAppend})))(tls, p, uint64((*TFts5Iter)(unsafe.Pointer(p1)).Fbase.FiRowid)-uint64((*TPrefixSetupCtx)(unsafe.Pointer(pSetup)).FiLastRowid), p1, pSetup+48)
		(*TPrefixSetupCtx)(unsafe.Pointer(pSetup)).FiLastRowid = (*TFts5Iter)(unsafe.Pointer(p1)).Fbase.FiRowid
	}
	if (*TPrefixSetupCtx)(unsafe.Pointer(pSetup)).FpTokendata != 0 {
		_prefixIterSetupTokendataCb(tls, p, (*TPrefixSetupCtx)(unsafe.Pointer(pSetup)).FpTokendata, p1, pNew, nNew)
	}
}

func _sqlite3ChangeCookie(tls *libc.TLS, pParse uintptr, iDb int32) {
	var db, v uintptr
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	v = (*TParse)(unsafe.Pointer(pParse)).FpVdbe
	_sqlite3VdbeAddOp3(tls, v, int32(OP_SetCookie), iDb, int32(BTREE_SCHEMA_VERSION), int32(uint32(1)+uint32((*TSchema)(unsafe.Pointer((*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb)*32))).FpSchema)).Fschema_cookie)))
}

func _sqlite3FkRequired(tls *libc.TLS, pParse uintptr, pTab uintptr, aChange uintptr, chngRowid int32) (r int32) {
	var bHaveFK, eRet, v3 int32
	var p uintptr
	eRet = int32(1)
	bHaveFK = 0
	if (*Tsqlite3)(unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb)).Fflags&16384 != 0 && int32((*TTable)(unsafe.Pointer(pTab)).FeTabType) == TABTYP_NORM {
		if !(aChange != 0) {
			bHaveFK = libc.BoolInt32(_sqlite3FkReferences(tls, pTab) != 0 || (*(*struct {
				FaddColOffset int32
				FpFKey        uintptr
				FpDfltList    uintptr
			})(unsafe.Pointer(pTab + 64))).FpFKey != 0)
		} else {
			p = (*(*struct {
				FaddColOffset int32
				FpFKey        uintptr
				FpDfltList    uintptr
			})(unsafe.Pointer(pTab + 64))).FpFKey
			for {
				if !(p != 0) {
					break
				}
				if _fkChildIsModified(tls, pTab, p, aChange, chngRowid) != 0 {
					if 0 == Xsqlite3_stricmp(tls, (*TTable)(unsafe.Pointer(pTab)).FzName, (*TFKey)(unsafe.Pointer(p)).FzTo) {
						eRet = int32(2)
					}
					bHaveFK = int32(1)
				}
				goto _1
			_1:
				;
				p = (*TFKey)(unsafe.Pointer(p)).FpNextFrom
			}
			p = _sqlite3FkReferences(tls, pTab)
			for {
				if !(p != 0) {
					break
				}
				if _fkParentIsModified(tls, pTab, p, aChange, chngRowid) != 0 {
					if (*Tsqlite3)(unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb)).Fflags&uint64(34359738368) == 0 && int32(*(*Tu8)(unsafe.Pointer(p + 45 + 1))) != OE_None {
						return int32(2)
					}
					bHaveFK = int32(1)
				}
				goto _2
			_2:
				;
				p = (*TFKey)(unsafe.Pointer(p)).FpNextTo
			}
		}
	}
	if bHaveFK != 0 {
		v3 = eRet
	} else {
		v3 = 0
	}
	return v3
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

func _sqlite3Strlen30(tls *libc.TLS, z uintptr) (r int32) {
	if z == 0 {
		return 0
	}
	return int32(0x3fffffff) & int32(libc.Xstrlen(tls, z))
}

func _whereLoopCheaperProperSubset(tls *libc.TLS, pX uintptr, pY uintptr) (r int32) {
	var i, j int32
	if int32((*TWhereLoop)(unsafe.Pointer(pX)).FrRun) > int32((*TWhereLoop)(unsafe.Pointer(pY)).FrRun) && int32((*TWhereLoop)(unsafe.Pointer(pX)).FnOut) > int32((*TWhereLoop)(unsafe.Pointer(pY)).FnOut) {
		return 0
	}
	if int32((*(*struct {
		FnEq          Tu16
		FnBtm         Tu16
		FnTop         Tu16
		FnDistinctCol Tu16
		FpIndex       uintptr
		FpOrderBy     uintptr
	})(unsafe.Pointer(pX + 24))).FnEq) < int32((*(*struct {
		FnEq          Tu16
		FnBtm         Tu16
		FnTop         Tu16
		FnDistinctCol Tu16
		FpIndex       uintptr
		FpOrderBy     uintptr
	})(unsafe.Pointer(pY + 24))).FnEq) && (*(*struct {
		FnEq          Tu16
		FnBtm         Tu16
		FnTop         Tu16
		FnDistinctCol Tu16
		FpIndex       uintptr
		FpOrderBy     uintptr
	})(unsafe.Pointer(pX + 24))).FpIndex == (*(*struct {
		FnEq          Tu16
		FnBtm         Tu16
		FnTop         Tu16
		FnDistinctCol Tu16
		FpIndex       uintptr
		FpOrderBy     uintptr
	})(unsafe.Pointer(pY + 24))).FpIndex && int32((*TWhereLoop)(unsafe.Pointer(pX)).FnSkip) == 0 && int32((*TWhereLoop)(unsafe.Pointer(pY)).FnSkip) == 0 {
		return int32(1)
	}
	if int32((*TWhereLoop)(unsafe.Pointer(pX)).FnLTerm)-int32((*TWhereLoop)(unsafe.Pointer(pX)).FnSkip) >= int32((*TWhereLoop)(unsafe.Pointer(pY)).FnLTerm)-int32((*TWhereLoop)(unsafe.Pointer(pY)).FnSkip) {
		return 0
	}
	if int32((*TWhereLoop)(unsafe.Pointer(pY)).FnSkip) > int32((*TWhereLoop)(unsafe.Pointer(pX)).FnSkip) {
		return 0
	}
	i = int32((*TWhereLoop)(unsafe.Pointer(pX)).FnLTerm) - 1
	for {
		if !(i >= 0) {
			break
		}
		if *(*uintptr)(unsafe.Pointer((*TWhereLoop)(unsafe.Pointer(pX)).FaLTerm + uintptr(i)*8)) == 0 {
			goto _1
		}
		j = int32((*TWhereLoop)(unsafe.Pointer(pY)).FnLTerm) - 1
		for {
			if !(j >= 0) {
				break
			}
			if *(*uintptr)(unsafe.Pointer((*TWhereLoop)(unsafe.Pointer(pY)).FaLTerm + uintptr(j)*8)) == *(*uintptr)(unsafe.Pointer((*TWhereLoop)(unsafe.Pointer(pX)).FaLTerm + uintptr(i)*8)) {
				break
			}
			goto _2
		_2:
			;
			j = j - 1
		}
		if j < 0 {
			return 0
		}
		goto _1
	_1:
		;
		i = i - 1
	}
	if (*TWhereLoop)(unsafe.Pointer(pX)).FwsFlags&64 != 0 && (*TWhereLoop)(unsafe.Pointer(pY)).FwsFlags&64 == 0 {
		return 0
	}
	return int32(1)
}

func Xsqlite3_strnicmp(tls *libc.TLS, zLeft uintptr, zRight uintptr, N int32) (r int32) {
	var a, b uintptr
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
	a = zLeft
	b = zRight
	for {
		v1 = N
		N = N - 1
		if !(v1 > 0 && int32(*(*uint8)(unsafe.Pointer(a))) != 0 && int32(_sqlite3UpperToLower[*(*uint8)(unsafe.Pointer(a))]) == int32(_sqlite3UpperToLower[*(*uint8)(unsafe.Pointer(b))])) {
			break
		}
		a = a + 1
		b = b + 1
	}
	if N < 0 {
		v1 = 0
	} else {
		v1 = int32(_sqlite3UpperToLower[*(*uint8)(unsafe.Pointer(a))]) - int32(_sqlite3UpperToLower[*(*uint8)(unsafe.Pointer(b))])
	}
	return v1
}

func Xsqlite3_value_type(tls *libc.TLS, pVal uintptr) (r int32) {
	return int32(_aType[int32((*Tsqlite3_value)(unsafe.Pointer(pVal)).Fflags)&63])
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

func _fts5GetU16(tls *libc.TLS, aIn uintptr) (r Tu16) {
	return uint16(int32(uint16(*(*Tu8)(unsafe.Pointer(aIn))))<<8 + int32(*(*Tu8)(unsafe.Pointer(aIn + 1))))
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

func _fts5ParseAlloc(tls *libc.TLS, t Tu64) (r uintptr) {
	return Xsqlite3_malloc64(tls, uint64(int64(t)))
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

func _jsonEachRowid(tls *libc.TLS, cur uintptr, pRowid uintptr) (r int32) {
	var p uintptr
	p = cur
	*(*Tsqlite_int64)(unsafe.Pointer(pRowid)) = int64((*TJsonEachCursor)(unsafe.Pointer(p)).FiRowid)
	return SQLITE_OK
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

func _rtreeEof(tls *libc.TLS, cur uintptr) (r int32) {
	var pCsr uintptr
	pCsr = cur
	return int32((*TRtreeCursor)(unsafe.Pointer(pCsr)).FatEOF)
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

func _sqlite3VarintValue(tls *libc.TLS, p uintptr) (r Ti64) {
	var bp uint64
	var x, v1 Tu8
	var v2 uintptr
	var _ Tu64
	*(*Tu64)(unsafe.Pointer(&bp)) = uint64(*(*uint8)(unsafe.Pointer(p)))
	if *(*Tu64)(unsafe.Pointer(&bp)) >= 128 {
		p = p + 1
		v2 = p
		v1 = *(*uint8)(unsafe.Pointer(v2))
		x = v1
		*(*Tu64)(unsafe.Pointer(&bp)) = *(*Tu64)(unsafe.Pointer(&bp))<<int32(7) ^ uint64(v1)
		if int32(x) >= 128 {
			p = p + 1
			v2 = p
			v1 = *(*uint8)(unsafe.Pointer(v2))
			x = v1
			*(*Tu64)(unsafe.Pointer(&bp)) = *(*Tu64)(unsafe.Pointer(&bp))<<int32(7) ^ uint64(v1)
			if int32(x) >= 128 {
				p = p + 1
				v2 = p
				v1 = *(*uint8)(unsafe.Pointer(v2))
				x = v1
				*(*Tu64)(unsafe.Pointer(&bp)) = *(*Tu64)(unsafe.Pointer(&bp))<<int32(7) ^ 270548992 ^ uint64(v1)
				if int32(x) >= 128 {
					p = p + 1
					v2 = p
					v1 = *(*uint8)(unsafe.Pointer(v2))
					x = v1
					*(*Tu64)(unsafe.Pointer(&bp)) = *(*Tu64)(unsafe.Pointer(&bp))<<int32(7) ^ 16384 ^ uint64(v1)
					if int32(x) >= 128 {
						p = p + 1
						v2 = p
						v1 = *(*uint8)(unsafe.Pointer(v2))
						x = v1
						*(*Tu64)(unsafe.Pointer(&bp)) = *(*Tu64)(unsafe.Pointer(&bp))<<int32(7) ^ 16384 ^ uint64(v1)
						if int32(x) >= 128 {
							p = p + 1
							v2 = p
							v1 = *(*uint8)(unsafe.Pointer(v2))
							x = v1
							*(*Tu64)(unsafe.Pointer(&bp)) = *(*Tu64)(unsafe.Pointer(&bp))<<int32(7) ^ 16384 ^ uint64(v1)
							if int32(x) >= 128 {
								p = p + 1
								v2 = p
								v1 = *(*uint8)(unsafe.Pointer(v2))
								x = v1
								*(*Tu64)(unsafe.Pointer(&bp)) = *(*Tu64)(unsafe.Pointer(&bp))<<int32(7) ^ 16384 ^ uint64(v1)
								if int32(x) >= 128 {
									p = p + 1
									v2 = p
									*(*Tu64)(unsafe.Pointer(&bp)) = *(*Tu64)(unsafe.Pointer(&bp))<<int32(8) ^ 32768 ^ uint64(*(*uint8)(unsafe.Pointer(v2)))
								}
							}
						}
					}
				}
			} else {
				*(*Tu64)(unsafe.Pointer(&bp)) = *(*Tu64)(unsafe.Pointer(&bp)) ^ 2113536
			}
		} else {
			*(*Tu64)(unsafe.Pointer(&bp)) = *(*Tu64)(unsafe.Pointer(&bp)) ^ 16384
		}
	}
	return *(*Ti64)(unsafe.Pointer(&bp))
}

func _sqlite3WhereLoopBloomable(tls *libc.TLS, pLoop uintptr) (r int32) {
	if (*TWhereLoop)(unsafe.Pointer(pLoop)).FwsFlags&256 != 0 {
		return int32(1)
	}
	if (*TWhereLoop)(unsafe.Pointer(pLoop)).FwsFlags&512 == 0 {
		return 0
	}
	return _sqlite3IndexBloomable(tls, (*(*struct {
		FnEq          Tu16
		FnBtm         Tu16
		FnTop         Tu16
		FnDistinctCol Tu16
		FpIndex       uintptr
		FpOrderBy     uintptr
	})(unsafe.Pointer(pLoop + 24))).FpIndex, int32((*(*struct {
		FnEq          Tu16
		FnBtm         Tu16
		FnTop         Tu16
		FnDistinctCol Tu16
		FpIndex       uintptr
		FpOrderBy     uintptr
	})(unsafe.Pointer(pLoop + 24))).FnEq))
}

func _whereLoopAdjustCost(tls *libc.TLS, p uintptr, pTemplate uintptr) {
	var v2 int32
	if (*TWhereLoop)(unsafe.Pointer(pTemplate)).FwsFlags&512 == 0 {
		return
	}
	for {
		if !(p != 0) {
			break
		}
		if int32((*TWhereLoop)(unsafe.Pointer(p)).FiTab) != int32((*TWhereLoop)(unsafe.Pointer(pTemplate)).FiTab) {
			goto _1
		}
		if (*TWhereLoop)(unsafe.Pointer(p)).FwsFlags&512 == 0 {
			goto _1
		}
		if _whereLoopCheaperProperSubset(tls, p, pTemplate) != 0 {
			if int32((*TWhereLoop)(unsafe.Pointer(p)).FrRun) < int32((*TWhereLoop)(unsafe.Pointer(pTemplate)).FrRun) {
				v2 = int32((*TWhereLoop)(unsafe.Pointer(p)).FrRun)
			} else {
				v2 = int32((*TWhereLoop)(unsafe.Pointer(pTemplate)).FrRun)
			}
			(*TWhereLoop)(unsafe.Pointer(pTemplate)).FrRun = int16(v2)
			if int32((*TWhereLoop)(unsafe.Pointer(p)).FnOut)-1 < int32((*TWhereLoop)(unsafe.Pointer(pTemplate)).FnOut) {
				v2 = int32((*TWhereLoop)(unsafe.Pointer(p)).FnOut) - 1
			} else {
				v2 = int32((*TWhereLoop)(unsafe.Pointer(pTemplate)).FnOut)
			}
			(*TWhereLoop)(unsafe.Pointer(pTemplate)).FnOut = int16(v2)
		} else {
			if _whereLoopCheaperProperSubset(tls, pTemplate, p) != 0 {
				if int32((*TWhereLoop)(unsafe.Pointer(p)).FrRun) > int32((*TWhereLoop)(unsafe.Pointer(pTemplate)).FrRun) {
					v2 = int32((*TWhereLoop)(unsafe.Pointer(p)).FrRun)
				} else {
					v2 = int32((*TWhereLoop)(unsafe.Pointer(pTemplate)).FrRun)
				}
				(*TWhereLoop)(unsafe.Pointer(pTemplate)).FrRun = int16(v2)
				if int32((*TWhereLoop)(unsafe.Pointer(p)).FnOut)+1 > int32((*TWhereLoop)(unsafe.Pointer(pTemplate)).FnOut) {
					v2 = int32((*TWhereLoop)(unsafe.Pointer(p)).FnOut) + 1
				} else {
					v2 = int32((*TWhereLoop)(unsafe.Pointer(pTemplate)).FnOut)
				}
				(*TWhereLoop)(unsafe.Pointer(pTemplate)).FnOut = int16(v2)
			}
		}
		goto _1
	_1:
		;
		p = (*TWhereLoop)(unsafe.Pointer(p)).FpNextLoop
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

type TJsonString = struct {
	FpCtx    uintptr
	FzBuf    uintptr
	FnAlloc  Tu64
	FnUsed   Tu64
	FbStatic Tu8
	FeErr    Tu8
	FzSpace  [100]int8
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

func _geopolyXformFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr) {
	var A, B, C, D, E, F float64
	var ii int32
	var p uintptr
	var x0, x1, y0, y1 TGeoCoord
	p = _geopolyFuncParam(tls, context, *(*uintptr)(unsafe.Pointer(argv)), nil)
	A = Xsqlite3_value_double(tls, *(*uintptr)(unsafe.Pointer(argv + 1*8)))
	B = Xsqlite3_value_double(tls, *(*uintptr)(unsafe.Pointer(argv + 2*8)))
	C = Xsqlite3_value_double(tls, *(*uintptr)(unsafe.Pointer(argv + 3*8)))
	D = Xsqlite3_value_double(tls, *(*uintptr)(unsafe.Pointer(argv + 4*8)))
	E = Xsqlite3_value_double(tls, *(*uintptr)(unsafe.Pointer(argv + 5*8)))
	F = Xsqlite3_value_double(tls, *(*uintptr)(unsafe.Pointer(argv + 6*8)))
	_ = argc
	if p != 0 {
		ii = 0
		for {
			if !(ii < (*TGeoPoly)(unsafe.Pointer(p)).FnVertex) {
				break
			}
			x0 = *(*TGeoCoord)(unsafe.Pointer(p + 8 + uintptr(ii*2)*4))
			y0 = *(*TGeoCoord)(unsafe.Pointer(p + 8 + uintptr(ii*2+1)*4))
			x1 = float32(float64(A*float64(x0)) + float64(B*float64(y0)) + E)
			y1 = float32(float64(C*float64(x0)) + float64(D*float64(y0)) + F)
			*(*TGeoCoord)(unsafe.Pointer(p + 8 + uintptr(ii*2)*4)) = x1
			*(*TGeoCoord)(unsafe.Pointer(p + 8 + uintptr(ii*2+1)*4)) = y1
			goto _1
		_1:
			;
			ii = ii + 1
		}
		Xsqlite3_result_blob(tls, context, p+4, int32(4)+int32(8)*(*TGeoPoly)(unsafe.Pointer(p)).FnVertex, uintptr(18446744073709551615))
		Xsqlite3_free(tls, p)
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

func Xsqlite3_interrupt(tls *libc.TLS, db uintptr) {
	libc.AtomicStoreNInt32(db+440, int32(1), int32(0))
}

func Xsqlite3_profile(tls *libc.TLS, db uintptr, __ccgo_fp_xProfile uintptr, pArg uintptr) (r uintptr) {
	var pOld, v1 uintptr
	Xsqlite3_mutex_enter(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	pOld = (*Tsqlite3)(unsafe.Pointer(db)).FpProfileArg
	(*Tsqlite3)(unsafe.Pointer(db)).FxProfile = __ccgo_fp_xProfile
	(*Tsqlite3)(unsafe.Pointer(db)).FpProfileArg = pArg
	v1 = db + 110
	*(*Tu8)(unsafe.Pointer(v1)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v1))) & int32(15))
	if (*Tsqlite3)(unsafe.Pointer(db)).FxProfile != 0 {
		v1 = db + 110
		*(*Tu8)(unsafe.Pointer(v1)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v1))) | int32(128))
	}
	Xsqlite3_mutex_leave(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	return pOld
}

func Xsqlite3_result_subtype(tls *libc.TLS, pCtx uintptr, eSubtype uint32) {
	var pOut, v1 uintptr
	pOut = (*Tsqlite3_context)(unsafe.Pointer(pCtx)).FpOut
	(*TMem)(unsafe.Pointer(pOut)).FeSubtype = uint8(eSubtype & 255)
	v1 = pOut + 20
	*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) | int32(2048))
}

func Xsqlite3_trace_v2(tls *libc.TLS, db uintptr, mTrace uint32, __ccgo_fp_xTrace uintptr, pArg uintptr) (r int32) {
	Xsqlite3_mutex_enter(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	if mTrace == 0 {
		__ccgo_fp_xTrace = uintptr(0)
	}
	if __ccgo_fp_xTrace == 0 {
		mTrace = uint32(0)
	}
	(*Tsqlite3)(unsafe.Pointer(db)).FmTrace = uint8(mTrace)
	*(*uintptr)(unsafe.Pointer(db + 256)) = __ccgo_fp_xTrace
	(*Tsqlite3)(unsafe.Pointer(db)).FpTraceArg = pArg
	Xsqlite3_mutex_leave(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	return SQLITE_OK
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

func _fkChildIsModified(tls *libc.TLS, pTab uintptr, p uintptr, aChange uintptr, bChngRowid int32) (r int32) {
	var i, iChildKey int32
	i = 0
	for {
		if !(i < (*TFKey)(unsafe.Pointer(p)).FnCol) {
			break
		}
		iChildKey = (*(*TsColMap)(unsafe.Pointer(p + 64 + uintptr(i)*16))).FiFrom
		if *(*int32)(unsafe.Pointer(aChange + uintptr(iChildKey)*4)) >= 0 {
			return int32(1)
		}
		if iChildKey == int32((*TTable)(unsafe.Pointer(pTab)).FiPKey) && bChngRowid != 0 {
			return int32(1)
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	return 0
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

func _indexColumnIsBeingUpdated(tls *libc.TLS, pIdx uintptr, iCol int32, aXRef uintptr, chngRowid int32) (r int32) {
	var iIdxCol Ti16
	iIdxCol = *(*Ti16)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FaiColumn + uintptr(iCol)*2))
	if int32(iIdxCol) >= 0 {
		return libc.BoolInt32(*(*int32)(unsafe.Pointer(aXRef + uintptr(iIdxCol)*4)) >= 0)
	}
	return _sqlite3ExprReferencesUpdatedColumn(tls, (*(*TExprList_item)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FaColExpr + 8 + uintptr(iCol)*32))).FpExpr, aXRef, chngRowid)
}

func _setAllPagerFlags(tls *libc.TLS, db uintptr) {
	var n, v1 int32
	var pDb uintptr
	if (*Tsqlite3)(unsafe.Pointer(db)).FautoCommit != 0 {
		pDb = (*Tsqlite3)(unsafe.Pointer(db)).FaDb
		n = (*Tsqlite3)(unsafe.Pointer(db)).FnDb
		for {
			v1 = n
			n = n - 1
			if !(v1 > 0) {
				break
			}
			if (*TDb)(unsafe.Pointer(pDb)).FpBt != 0 {
				_sqlite3BtreeSetPagerFlags(tls, (*TDb)(unsafe.Pointer(pDb)).FpBt, uint32(uint64((*TDb)(unsafe.Pointer(pDb)).Fsafety_level)|(*Tsqlite3)(unsafe.Pointer(db)).Fflags&56))
			}
			pDb += 32
		}
	}
}

func _sqlite3AuthContextPop(tls *libc.TLS, pContext unsafe.Pointer) {
	if *(*uintptr)(unsafe.Add(pContext, 8)) != 0 {
		(*TParse)(unsafe.Pointer(*(*uintptr)(unsafe.Add(pContext, 8)))).FzAuthContext = *(*uintptr)(pContext)
		*(*uintptr)(unsafe.Add(pContext, 8)) = uintptr(0)
	}
}

func _sqlite3FixTriggerStep(tls *libc.TLS, pFix uintptr, pStep uintptr) (r int32) {
	var pUp uintptr
	for pStep != 0 {
		if _sqlite3WalkSelect(tls, pFix+8, (*TTriggerStep)(unsafe.Pointer(pStep)).FpSelect) != 0 || _sqlite3WalkExpr(tls, pFix+8, (*TTriggerStep)(unsafe.Pointer(pStep)).FpWhere) != 0 || _sqlite3WalkExprList(tls, pFix+8, (*TTriggerStep)(unsafe.Pointer(pStep)).FpExprList) != 0 || _sqlite3FixSrcList(tls, pFix, (*TTriggerStep)(unsafe.Pointer(pStep)).FpSrc) != 0 {
			return int32(1)
		}
		pUp = (*TTriggerStep)(unsafe.Pointer(pStep)).FpUpsert
		for {
			if !(pUp != 0) {
				break
			}
			if _sqlite3WalkExprList(tls, pFix+8, (*TUpsert)(unsafe.Pointer(pUp)).FpUpsertTarget) != 0 || _sqlite3WalkExpr(tls, pFix+8, (*TUpsert)(unsafe.Pointer(pUp)).FpUpsertTargetWhere) != 0 || _sqlite3WalkExprList(tls, pFix+8, (*TUpsert)(unsafe.Pointer(pUp)).FpUpsertSet) != 0 || _sqlite3WalkExpr(tls, pFix+8, (*TUpsert)(unsafe.Pointer(pUp)).FpUpsertWhere) != 0 {
				return int32(1)
			}
			goto _1
		_1:
			;
			pUp = (*TUpsert)(unsafe.Pointer(pUp)).FpNextUpsert
		}
		pStep = (*TTriggerStep)(unsafe.Pointer(pStep)).FpNext
	}
	return 0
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

func _sqlite3Fts5SetLocale(tls *libc.TLS, pConfig uintptr, zLocale uintptr, nLocale int32) {
	var pT uintptr
	pT = pConfig + 128
	(*TFts5TokenizerConfig)(unsafe.Pointer(pT)).FpLocale = zLocale
	(*TFts5TokenizerConfig)(unsafe.Pointer(pT)).FnLocale = nLocale
}

func _sqlite3RootPageMoved(tls *libc.TLS, db uintptr, iDb int32, iFrom TPgno, iTo TPgno) {
	var pDb, pElem, pHash, pIdx, pTab uintptr
	pDb = (*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb)*32
	pHash = (*TDb)(unsafe.Pointer(pDb)).FpSchema + 8
	pElem = (*THash)(unsafe.Pointer(pHash)).Ffirst
	for {
		if !(pElem != 0) {
			break
		}
		pTab = (*THashElem)(unsafe.Pointer(pElem)).Fdata
		if (*TTable)(unsafe.Pointer(pTab)).Ftnum == iFrom {
			(*TTable)(unsafe.Pointer(pTab)).Ftnum = iTo
		}
		goto _1
	_1:
		;
		pElem = (*THashElem)(unsafe.Pointer(pElem)).Fnext
	}
	pHash = (*TDb)(unsafe.Pointer(pDb)).FpSchema + 32
	pElem = (*THash)(unsafe.Pointer(pHash)).Ffirst
	for {
		if !(pElem != 0) {
			break
		}
		pIdx = (*THashElem)(unsafe.Pointer(pElem)).Fdata
		if (*TIndex)(unsafe.Pointer(pIdx)).Ftnum == iFrom {
			(*TIndex)(unsafe.Pointer(pIdx)).Ftnum = iTo
		}
		goto _2
	_2:
		;
		pElem = (*THashElem)(unsafe.Pointer(pElem)).Fnext
	}
}

type t__predefined_size_t = uint64

type TCallCount = struct {
	FnValue Ti64
	FnStep  Ti64
	FnTotal Ti64
}

type TCountCtx = struct{ Fn Ti64 }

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

type TFts5DlidxLvl = struct {
	FpData     uintptr
	FiOff      int32
	FbEof      int32
	FiFirstOff int32
	FiLeafPgno int32
	FiRowid    Ti64
}

type TFts5DlidxWriter = struct {
	Fpgno       int32
	FbPrevValid int32
	FiPrev      Ti64
	Fbuf        TFts5Buffer
}

type TFts5DoclistIter = struct {
	FaEof     uintptr
	FiRowid   Ti64
	FaPoslist uintptr
	FnPoslist int32
	FnSize    int32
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

type TFts5PoslistPopulator = struct {
	Fwriter TFts5PoslistWriter
	FbOk    int32
	FbMiss  int32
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

type TPrefixSetupCtx = struct {
	FxMerge     uintptr
	FxAppend    uintptr
	FiLastRowid Ti64
	FnMerge     int32
	FaBuf       uintptr
	FnBuf       int32
	Fdoclist    TFts5Buffer
	FpTokendata uintptr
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

type TRtreeSearchPoint = struct {
	FrScore  TRtreeDValue
	Fid      Tsqlite3_int64
	FiLevel  Tu8
	FeWithin Tu8
	FiCell   Tu8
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

func _fts5ExprCountChar(tls *libc.TLS, z uintptr, nByte int32) (r int32) {
	var ii, nRet int32
	nRet = 0
	ii = 0
	for {
		if !(ii < nByte) {
			break
		}
		if int32(*(*int8)(unsafe.Pointer(z + uintptr(ii))))&192 != 128 {
			nRet = nRet + 1
		}
		goto _1
	_1:
		;
		ii = ii + 1
	}
	return nRet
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

func _geopolySine(tls *libc.TLS, r float64) (r1 float64) {
	var r2, r3, r5 float64
	if r >= float64(libc.Float64FromFloat64(1.5)*libc.Float64FromFloat64(3.141592653589793)) {
		r = r - float64(libc.Float64FromFloat64(2)*libc.Float64FromFloat64(3.141592653589793))
	}
	if r >= float64(libc.Float64FromFloat64(0.5)*libc.Float64FromFloat64(3.141592653589793)) {
		return -_geopolySine(tls, r-float64(3.141592653589793))
	} else {
		r2 = float64(r * r)
		r3 = float64(r2 * r)
		r5 = float64(r3 * r2)
		return float64(float64(0.9996949)*r) - float64(float64(0.16567)*r3) + float64(float64(0.0075134)*r5)
	}
	return r1
}
