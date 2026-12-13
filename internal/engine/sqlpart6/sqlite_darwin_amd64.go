//go:build darwin && amd64

// Code generated from modernc.org/sqlite v1.63.0. DO NOT EDIT.
package sqlpart6

import (
	libc "modernc.org/libc"
	unsafe "unsafe"
)

var _ unsafe.Pointer

func callbackXsqlite3_bind_parameter_count() func(tls *libc.TLS, pStmt uintptr) (r int32) {
	return Xsqlite3_bind_parameter_count
}
func callbackXsqlite3_column_name() func(tls *libc.TLS, pStmt uintptr, N int32) (r uintptr) {
	return Xsqlite3_column_name
}
func callbackXsqlite3_column_type() func(tls *libc.TLS, pStmt uintptr, i int32) (r int32) {
	return Xsqlite3_column_type
}
func callbackXsqlite3_exec() func(tls *libc.TLS, db uintptr, zSql uintptr, __ccgo_fp_xCallback Tsqlite3_callback, pArg uintptr, pzErrMsg uintptr) int32 {
	return Xsqlite3_exec
}
func callbackXsqlite3_last_insert_rowid() func(tls *libc.TLS, db uintptr) (r Tsqlite_int64) {
	return Xsqlite3_last_insert_rowid
}
func callbackXsqlite3_mutex_try() func(tls *libc.TLS, p uintptr) (r int32) { return Xsqlite3_mutex_try }
func callbackXsqlite3_prepare16() func(tls *libc.TLS, db uintptr, zSql uintptr, nBytes int32, ppStmt uintptr, pzTail uintptr) (r int32) {
	return Xsqlite3_prepare16
}
func callbackXsqlite3_system_errno() func(tls *libc.TLS, db uintptr) (r int32) {
	return Xsqlite3_system_errno
}
func callbackXsqlite3_vtab_nochange() func(tls *libc.TLS, p uintptr) (r int32) {
	return Xsqlite3_vtab_nochange
}
func callback_sqlite3DbFree() func(tls *libc.TLS, db uintptr, p uintptr) { return _sqlite3DbFree }
func callbackXsqlite3_vtab_on_conflict() func(tls *libc.TLS, db uintptr) (r int32) {
	return Xsqlite3_vtab_on_conflict
}
func callback_resolveExprStep() func(tls *libc.TLS, pWalker uintptr, pExpr uintptr) (r int32) {
	return _resolveExprStep
}
func callbackXsqlite3_value_pointer() func(tls *libc.TLS, pVal uintptr, zPType uintptr) (r uintptr) {
	return Xsqlite3_value_pointer
}
func callbackXsqlite3_column_count() func(tls *libc.TLS, pStmt uintptr) (r int32) {
	return Xsqlite3_column_count
}
func callbackXsqlite3_data_count() func(tls *libc.TLS, pStmt uintptr) (r int32) {
	return Xsqlite3_data_count
}
func callbackXsqlite3_stmt_busy() func(tls *libc.TLS, pStmt uintptr) (r int32) {
	return Xsqlite3_stmt_busy
}
func callbackXsqlite3_value_frombind() func(tls *libc.TLS, pVal uintptr) (r int32) {
	return Xsqlite3_value_frombind
}
func callbackXsqlite3_value_nochange() func(tls *libc.TLS, pVal uintptr) (r int32) {
	return Xsqlite3_value_nochange
}
func callbackXsqlite3_expired() func(tls *libc.TLS, pStmt uintptr) (r int32) { return Xsqlite3_expired }
func callbackXsqlite3_transfer_bindings() func(tls *libc.TLS, pFromStmt uintptr, pToStmt uintptr) (r int32) {
	return Xsqlite3_transfer_bindings
}
func callbackXsqlite3_auto_extension() func(tls *libc.TLS, __ccgo_fp_xInit uintptr) (r int32) {
	return Xsqlite3_auto_extension
}
func callbackXsqlite3_limit() func(tls *libc.TLS, db uintptr, limitId int32, newLimit int32) (r int32) {
	return Xsqlite3_limit
}

//go:linkname _columnName goforj.dev/sqlite/internal/engine/sqlpart9._columnName
func _columnName(tls *libc.TLS, pStmt uintptr, N int32, useUtf16 int32, useType int32) (r uintptr)

//go:linkname _aType goforj.dev/sqlite/internal/engine/sqlbase._aType
var _aType [64]Tu8

//go:linkname _columnMem goforj.dev/sqlite/internal/engine/sqlpart9._columnMem
func _columnMem(tls *libc.TLS, pStmt uintptr, i int32) (r uintptr)

//go:linkname _columnMallocFailure goforj.dev/sqlite/internal/engine/sqlpart9._columnMallocFailure
func _columnMallocFailure(tls *libc.TLS, pStmt uintptr)

//go:linkname _sqlite3_exec__ccgo_gp goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3_exec__ccgo_gp
func _sqlite3_exec__ccgo_gp(tls *libc.TLS, db uintptr, zSql uintptr, __ccgo_fp_xCallback Tsqlite3_callback, pArg uintptr, pzErrMsg unsafe.Pointer) (r int32)

//go:linkname Xsqlite3_mutex_enter goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_mutex_enter
func Xsqlite3_mutex_enter(tls *libc.TLS, p uintptr)

//go:linkname Xsqlite3_mutex_leave goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_mutex_leave
func Xsqlite3_mutex_leave(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3Config goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Config
var _sqlite3Config TSqlite3Config

//go:linkname _sqlite3Prepare16 goforj.dev/sqlite/internal/engine/sqlpart4._sqlite3Prepare16
func _sqlite3Prepare16(tls *libc.TLS, db uintptr, zSql uintptr, nBytes int32, prepFlags Tu32, ppStmt uintptr, pzTail uintptr) (r int32)

//go:linkname _sqlite3WritableSchema goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3WritableSchema
func _sqlite3WritableSchema(tls *libc.TLS, db uintptr) (r int32)

//go:linkname _unlockBtreeMutex goforj.dev/sqlite/internal/engine/sqlbase._unlockBtreeMutex
func _unlockBtreeMutex(tls *libc.TLS, p uintptr)

//go:linkname Xsqlite3_aggregate_context goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_aggregate_context
func Xsqlite3_aggregate_context(tls *libc.TLS, p uintptr, nByte int32) (r uintptr)

//go:linkname _sqlite3VdbeMemSetDouble goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeMemSetDouble
func _sqlite3VdbeMemSetDouble(tls *libc.TLS, pMem uintptr, val float64)

//go:linkname _sqlite3ReportError goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ReportError
func _sqlite3ReportError(tls *libc.TLS, iErr int32, lineno int32, zType uintptr) (r int32)

//go:linkname __ccgo_ts goforj.dev/sqlite/internal/engine/sqlbase.__ccgo_ts
var __ccgo_ts uintptr

//go:linkname _sqlite3GetVarint goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3GetVarint
func _sqlite3GetVarint(tls *libc.TLS, p uintptr, v unsafe.Pointer) (r Tu8)

//go:linkname Xsqlite3_bind_int64 goforj.dev/sqlite/internal/engine/sqlpart2.Xsqlite3_bind_int64
func Xsqlite3_bind_int64(tls *libc.TLS, pStmt uintptr, i int32, iValue Tsqlite_int64) (r int32)

//go:linkname Xsqlite3_step goforj.dev/sqlite/internal/engine/sqlpart2.Xsqlite3_step
func Xsqlite3_step(tls *libc.TLS, pStmt uintptr) (r int32)

//go:linkname Xsqlite3_column_int64 goforj.dev/sqlite/internal/engine/sqlpart9.Xsqlite3_column_int64
func Xsqlite3_column_int64(tls *libc.TLS, pStmt uintptr, i int32) (r Tsqlite_int64)

//go:linkname Xsqlite3_blob_reopen goforj.dev/sqlite/internal/engine/sqlpart2.Xsqlite3_blob_reopen
func Xsqlite3_blob_reopen(tls *libc.TLS, pBlob uintptr, iRow Tsqlite3_int64) (r int32)

//go:linkname _nodeBlobReset goforj.dev/sqlite/internal/engine/sqlpart3._nodeBlobReset
func _nodeBlobReset(tls *libc.TLS, pRtree uintptr)

//go:linkname _sqlite3_blob_open__ccgo_gp goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3_blob_open__ccgo_gp
func _sqlite3_blob_open__ccgo_gp(tls *libc.TLS, db uintptr, zDb uintptr, zTable uintptr, zColumn uintptr, iRow Tsqlite_int64, wrFlag int32, ppBlob unsafe.Pointer) (r int32)

//go:linkname Xsqlite3_blob_bytes goforj.dev/sqlite/internal/engine/sqlpart2.Xsqlite3_blob_bytes
func Xsqlite3_blob_bytes(tls *libc.TLS, pBlob uintptr) (r int32)

//go:linkname Xsqlite3_initialize goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_initialize
func Xsqlite3_initialize(tls *libc.TLS) (r int32)

//go:linkname _sqlite3Malloc goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Malloc
func _sqlite3Malloc(tls *libc.TLS, n Tu64) (r uintptr)

//go:linkname _blobReadWrite goforj.dev/sqlite/internal/engine/sqlpart2._blobReadWrite
func _blobReadWrite(tls *libc.TLS, pBlob uintptr, z uintptr, n int32, iOffset int32, __ccgo_fp_xCall uintptr) (r int32)

//go:linkname _readInt16 goforj.dev/sqlite/internal/engine/sqlpart1._readInt16
func _readInt16(tls *libc.TLS, p uintptr) (r int32)

//go:linkname Xsqlite3_free goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_free
func Xsqlite3_free(tls *libc.TLS, p uintptr)

//go:linkname Xsqlite3_reset goforj.dev/sqlite/internal/engine/sqlpart2.Xsqlite3_reset
func Xsqlite3_reset(tls *libc.TLS, pStmt uintptr) (r int32)

//go:linkname _fts5ParseTokenize__ccgo_gp goforj.dev/sqlite/internal/engine/sqlpart4._fts5ParseTokenize__ccgo_gp
func _fts5ParseTokenize__ccgo_gp(tls *libc.TLS, pContext unsafe.Pointer, tflags int32, pToken uintptr, nToken int32, iUnused1 int32, iUnused2 int32) (r int32)

//go:linkname _sqlite3ValueBytes goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ValueBytes
func _sqlite3ValueBytes(tls *libc.TLS, pVal uintptr, enc Tu8) (r int32)

//go:linkname Xsqlite3_value_blob goforj.dev/sqlite/internal/engine/sqlpart8.Xsqlite3_value_blob
func Xsqlite3_value_blob(tls *libc.TLS, pVal uintptr) (r uintptr)

//go:linkname Xsqlite3_result_error_nomem goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_result_error_nomem
func Xsqlite3_result_error_nomem(tls *libc.TLS, pCtx uintptr)

//go:linkname _sqlite3ValueText goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ValueText
func _sqlite3ValueText(tls *libc.TLS, pVal uintptr, enc Tu8) (r uintptr)

//go:linkname _geopolyIsSpace goforj.dev/sqlite/internal/engine/sqlbase._geopolyIsSpace
var _geopolyIsSpace [256]int8

//go:linkname _sqlite3Realloc goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Realloc
func _sqlite3Realloc(tls *libc.TLS, pOld uintptr, nBytes Tu64) (r uintptr)

//go:linkname _sqlite3CtypeMap goforj.dev/sqlite/internal/engine/sqlbase._sqlite3CtypeMap
var _sqlite3CtypeMap [256]uint8

//go:linkname _sqlite3Fp10Convert2 goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Fp10Convert2
func _sqlite3Fp10Convert2(tls *libc.TLS, d Tu64, p int32) (r float64)

//go:linkname _setResultStrOrError goforj.dev/sqlite/internal/engine/sqlpart3._setResultStrOrError
func _setResultStrOrError(tls *libc.TLS, pCtx uintptr, z uintptr, n int32, enc Tu8, __ccgo_fp_xDel uintptr)

//go:linkname Xsqlite3_context_db_handle goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_context_db_handle
func Xsqlite3_context_db_handle(tls *libc.TLS, p uintptr) (r uintptr)

//go:linkname _sqlite3VdbeMemSetInt64 goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeMemSetInt64
func _sqlite3VdbeMemSetInt64(tls *libc.TLS, pMem uintptr, val Ti64)

//go:linkname Xsqlite3_bind_null goforj.dev/sqlite/internal/engine/sqlpart3.Xsqlite3_bind_null
func Xsqlite3_bind_null(tls *libc.TLS, pStmt uintptr, i int32) (r int32)

//go:linkname Xsqlite3_bind_blob goforj.dev/sqlite/internal/engine/sqlpart3.Xsqlite3_bind_blob
func Xsqlite3_bind_blob(tls *libc.TLS, pStmt uintptr, i int32, zData uintptr, nData int32, __ccgo_fp_xDel uintptr) (r int32)

//go:linkname _sqlite3VdbeIntValue goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeIntValue
func _sqlite3VdbeIntValue(tls *libc.TLS, pMem uintptr) (r Ti64)

//go:linkname _sqlite3MallocZero goforj.dev/sqlite/internal/engine/sqlbase._sqlite3MallocZero
func _sqlite3MallocZero(tls *libc.TLS, n Tu64) (r uintptr)

//go:linkname _sqlite3BtreeLeave goforj.dev/sqlite/internal/engine/sqlbase._sqlite3BtreeLeave
func _sqlite3BtreeLeave(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3ExprDeleteNN goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ExprDeleteNN
func _sqlite3ExprDeleteNN(tls *libc.TLS, db unsafe.Pointer, p uintptr)

//go:linkname _sqlite3IdListDelete goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3IdListDelete
func _sqlite3IdListDelete(tls *libc.TLS, db unsafe.Pointer, pList uintptr)

//go:linkname _sqlite3DbFree__ccgo_gp goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbFree__ccgo_gp
func _sqlite3DbFree__ccgo_gp(tls *libc.TLS, db unsafe.Pointer, p uintptr)

//go:linkname _sqlite3IsNaN goforj.dev/sqlite/internal/engine/sqlbase._sqlite3IsNaN
func _sqlite3IsNaN(tls *libc.TLS, _x float64) (r int32)

//go:linkname _sqlite3DbMallocZero goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbMallocZero
func _sqlite3DbMallocZero(tls *libc.TLS, db uintptr, n Tu64) (r uintptr)

//go:linkname _sqlite3ErrorMsg goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ErrorMsg
func _sqlite3ErrorMsg(tls *libc.TLS, pParse unsafe.Pointer, zFormat uintptr, va uintptr)

//go:linkname _sqlite3SrcListAppend goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3SrcListAppend
func _sqlite3SrcListAppend(tls *libc.TLS, pParse uintptr, pList uintptr, pTable uintptr, pDatabase uintptr) (r uintptr)

//go:linkname _sqlite3RenameTokenMap goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3RenameTokenMap
func _sqlite3RenameTokenMap(tls *libc.TLS, pParse uintptr, pPtr uintptr, pToken unsafe.Pointer) (r uintptr)

//go:linkname _sqlite3DbStrNDup goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbStrNDup
func _sqlite3DbStrNDup(tls *libc.TLS, db uintptr, z uintptr, n Tu64) (r uintptr)

//go:linkname _sqlite3Dequote goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Dequote
func _sqlite3Dequote(tls *libc.TLS, z uintptr)

//go:linkname _sqlite3SrcItemAttachSubquery goforj.dev/sqlite/internal/engine/sqlpart4._sqlite3SrcItemAttachSubquery
func _sqlite3SrcItemAttachSubquery(tls *libc.TLS, pParse uintptr, pItem uintptr, pSelect uintptr, dupSelect int32) (r int32)

//go:linkname _sqlite3SelectDelete goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3SelectDelete
func _sqlite3SelectDelete(tls *libc.TLS, db unsafe.Pointer, p uintptr)

//go:linkname _sqlite3SrcListDelete goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3SrcListDelete
func _sqlite3SrcListDelete(tls *libc.TLS, db unsafe.Pointer, pList uintptr)

//go:linkname _sqlite3ExprListAppend goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3ExprListAppend
func _sqlite3ExprListAppend(tls *libc.TLS, pParse uintptr, pList uintptr, pExpr uintptr) (r uintptr)

//go:linkname _sqlite3Expr goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3Expr
func _sqlite3Expr(tls *libc.TLS, db uintptr, op int32, zToken uintptr) (r uintptr)

//go:linkname _sqlite3WalkExprList goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3WalkExprList
func _sqlite3WalkExprList(tls *libc.TLS, pWalker uintptr, p uintptr) (r int32)

//go:linkname _sqlite3WalkExpr goforj.dev/sqlite/internal/engine/sqlpart4._sqlite3WalkExpr
func _sqlite3WalkExpr(tls *libc.TLS, pWalker uintptr, pExpr uintptr) (r int32)

//go:linkname _sqlite3ParserAddCleanup goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ParserAddCleanup
func _sqlite3ParserAddCleanup(tls *libc.TLS, pParse uintptr, __ccgo_fp_xCleanup uintptr, pPtr uintptr) (r uintptr)

//go:linkname _sqlite3WithDelete goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3WithDelete
func _sqlite3WithDelete(tls *libc.TLS, db unsafe.Pointer, pWith uintptr)

//go:linkname _sqlite3SrcListAssignCursors goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3SrcListAssignCursors
func _sqlite3SrcListAssignCursors(tls *libc.TLS, pParse uintptr, pList uintptr)

//go:linkname _sqlite3DbStrDup goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbStrDup
func _sqlite3DbStrDup(tls *libc.TLS, db uintptr, z uintptr) (r uintptr)

//go:linkname _sqlite3MPrintf goforj.dev/sqlite/internal/engine/sqlbase._sqlite3MPrintf
func _sqlite3MPrintf(tls *libc.TLS, db uintptr, zFormat uintptr, va uintptr) (r uintptr)

//go:linkname _sqlite3ColumnsFromExprList goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3ColumnsFromExprList
func _sqlite3ColumnsFromExprList(tls *libc.TLS, pParse uintptr, pEList uintptr, pnCol uintptr, paCol uintptr) (r int32)

//go:linkname _sqlite3StrICmp goforj.dev/sqlite/internal/engine/sqlbase._sqlite3StrICmp
func _sqlite3StrICmp(tls *libc.TLS, zLeft uintptr, zRight uintptr) (r int32)

//go:linkname _sqlite3LocateTableItem goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3LocateTableItem
func _sqlite3LocateTableItem(tls *libc.TLS, pParse uintptr, flags Tu32, p uintptr) (r uintptr)

//go:linkname _sqlite3ViewGetColumnNames goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ViewGetColumnNames
func _sqlite3ViewGetColumnNames(tls *libc.TLS, pParse uintptr, pTable uintptr) (r int32)

//go:linkname _sqlite3ColumnIndex goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3ColumnIndex
func _sqlite3ColumnIndex(tls *libc.TLS, pTab uintptr, zCol uintptr) (r int32)

//go:linkname _sqlite3DbRealloc goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbRealloc
func _sqlite3DbRealloc(tls *libc.TLS, db uintptr, p uintptr, n Tu64) (r uintptr)

//go:linkname _sqlite3ExprAlloc goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3ExprAlloc
func _sqlite3ExprAlloc(tls *libc.TLS, db uintptr, op int32, pToken unsafe.Pointer, dequote int32) (r uintptr)

//go:linkname _sqlite3IdListIndex goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3IdListIndex
func _sqlite3IdListIndex(tls *libc.TLS, pList uintptr, zName uintptr) (r int32)

//go:linkname _sqlite3ExprListDelete goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ExprListDelete
func _sqlite3ExprListDelete(tls *libc.TLS, db unsafe.Pointer, pList uintptr)

//go:linkname _sqlite3ExprSetHeightAndFlags goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3ExprSetHeightAndFlags
func _sqlite3ExprSetHeightAndFlags(tls *libc.TLS, pParse uintptr, p uintptr)

//go:linkname _tkCoalesce goforj.dev/sqlite/internal/engine/sqlbase._tkCoalesce
var _tkCoalesce TToken

//go:linkname _sqlite3PExpr goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3PExpr
func _sqlite3PExpr(tls *libc.TLS, pParse uintptr, op int32, pLeft uintptr, pRight uintptr) (r uintptr)

//go:linkname _sqlite3ExprAnd goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3ExprAnd
func _sqlite3ExprAnd(tls *libc.TLS, pParse uintptr, pLeft uintptr, pRight uintptr) (r uintptr)

//go:linkname _sqlite3SetJoinExpr goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3SetJoinExpr
func _sqlite3SetJoinExpr(tls *libc.TLS, p uintptr, iTable int32, joinFlag Tu32)

//go:linkname _sqlite3SchemaToIndex goforj.dev/sqlite/internal/engine/sqlbase._sqlite3SchemaToIndex
func _sqlite3SchemaToIndex(tls *libc.TLS, db uintptr, pSchema uintptr) (r int32)

//go:linkname Xsqlite3_strnicmp goforj.dev/sqlite/internal/engine/sqlpart4.Xsqlite3_strnicmp
func Xsqlite3_strnicmp(tls *libc.TLS, zLeft uintptr, zRight uintptr, N int32) (r int32)

//go:linkname _sqlite3IsRowid goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3IsRowid
func _sqlite3IsRowid(tls *libc.TLS, z uintptr) (r int32)

//go:linkname _sqlite3RenameTokenRemap goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3RenameTokenRemap
func _sqlite3RenameTokenRemap(tls *libc.TLS, pParse uintptr, pTo uintptr, pFrom uintptr)

//go:linkname _sqlite3SubqueryColumnTypes goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3SubqueryColumnTypes
func _sqlite3SubqueryColumnTypes(tls *libc.TLS, pParse uintptr, pTab uintptr, pSelect uintptr, aff int8)

//go:linkname _azType2 goforj.dev/sqlite/internal/engine/sqlbase._azType2
var _azType2 [5]uintptr

//go:linkname _aMap1 goforj.dev/sqlite/internal/engine/sqlbase._aMap1
var _aMap1 [5]uint8

//go:linkname _sqlite3FindDbName goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3FindDbName
func _sqlite3FindDbName(tls *libc.TLS, db uintptr, zName uintptr) (r int32)

//go:linkname _fts5DlidxLvlNext goforj.dev/sqlite/internal/engine/sqlpart9._fts5DlidxLvlNext
func _fts5DlidxLvlNext(tls *libc.TLS, pLvl uintptr) (r int32)

//go:linkname _fts5DataRead goforj.dev/sqlite/internal/engine/sqlpart2._fts5DataRead
func _fts5DataRead(tls *libc.TLS, p uintptr, iRowid Ti64) (r uintptr)

//go:linkname Xsqlite3_malloc goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_malloc
func Xsqlite3_malloc(tls *libc.TLS, n int32) (r uintptr)

//go:linkname Xsqlite3_finalize goforj.dev/sqlite/internal/engine/sqlpart2.Xsqlite3_finalize
func Xsqlite3_finalize(tls *libc.TLS, pStmt uintptr) (r int32)

//go:linkname Xsqlite3_mprintf goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_mprintf
func Xsqlite3_mprintf(tls *libc.TLS, zFormat uintptr, va uintptr) (r uintptr)

//go:linkname _sqlite3SafetyCheckOk goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3SafetyCheckOk
func _sqlite3SafetyCheckOk(tls *libc.TLS, db uintptr) (r int32)

//go:linkname _btreeEnterAll goforj.dev/sqlite/internal/engine/sqlpart9._btreeEnterAll
func _btreeEnterAll(tls *libc.TLS, db uintptr)

//go:linkname Xsqlite3_stmt_isexplain goforj.dev/sqlite/internal/engine/sqlpart11.Xsqlite3_stmt_isexplain
func Xsqlite3_stmt_isexplain(tls *libc.TLS, pStmt uintptr) (r int32)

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

//go:linkname Xsqlite3_bind_value goforj.dev/sqlite/internal/engine/sqlpart3.Xsqlite3_bind_value
func Xsqlite3_bind_value(tls *libc.TLS, pStmt uintptr, i int32, pValue uintptr) (r int32)

//go:linkname _sqlite3TableColumnToStorage goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3TableColumnToStorage
func _sqlite3TableColumnToStorage(tls *libc.TLS, pTab uintptr, iCol Ti16) (r Ti16)

//go:linkname Xsqlite3_stricmp goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_stricmp
func Xsqlite3_stricmp(tls *libc.TLS, zLeft uintptr, zRight uintptr) (r int32)

//go:linkname _sqlite3ExprVectorSize goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3ExprVectorSize
func _sqlite3ExprVectorSize(tls *libc.TLS, pExpr uintptr) (r int32)

//go:linkname _sqlite3ExprDup goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3ExprDup
func _sqlite3ExprDup(tls *libc.TLS, db uintptr, p uintptr, flags int32) (r uintptr)

//go:linkname _sqlite3ExprDelete goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ExprDelete
func _sqlite3ExprDelete(tls *libc.TLS, db unsafe.Pointer, p uintptr)

//go:linkname _sqlite3ExprAddCollateString goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3ExprAddCollateString
func _sqlite3ExprAddCollateString(tls *libc.TLS, pParse uintptr, pExpr uintptr, zC uintptr) (r uintptr)

//go:linkname Xsqlite3_log goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_log
func Xsqlite3_log(tls *libc.TLS, iErrCode int32, zFormat uintptr, va uintptr)

//go:linkname _sqlite3ExprIdToTrueFalse goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3ExprIdToTrueFalse
func _sqlite3ExprIdToTrueFalse(tls *libc.TLS, pExpr uintptr) (r int32)

//go:linkname _sqlite3RecordErrorOffsetOfExpr goforj.dev/sqlite/internal/engine/sqlbase._sqlite3RecordErrorOffsetOfExpr
func _sqlite3RecordErrorOffsetOfExpr(tls *libc.TLS, db uintptr, pExpr uintptr)

//go:linkname _sqlite3AuthReadCol goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3AuthReadCol
func _sqlite3AuthReadCol(tls *libc.TLS, pParse uintptr, zTab uintptr, zCol uintptr, iDb int32) (r int32)

//go:linkname _sqlite3PagerWrite goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3PagerWrite
func _sqlite3PagerWrite(tls *libc.TLS, pPg uintptr) (r int32)

//go:linkname _zMagicHeader goforj.dev/sqlite/internal/engine/sqlbase._zMagicHeader
var _zMagicHeader [16]int8

//go:linkname _sqlite3Put4byte goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Put4byte
func _sqlite3Put4byte(tls *libc.TLS, p unsafe.Pointer, v Tu32)

//go:linkname Xsqlite3_result_error goforj.dev/sqlite/internal/engine/sqlpart9.Xsqlite3_result_error
func Xsqlite3_result_error(tls *libc.TLS, pCtx uintptr, z uintptr, n int32)

//go:linkname _sqlite3DbMallocRawNN goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbMallocRawNN
func _sqlite3DbMallocRawNN(tls *libc.TLS, db uintptr, n Tu64) (r uintptr)

//go:linkname _sqlite3ExprListDup goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3ExprListDup
func _sqlite3ExprListDup(tls *libc.TLS, db uintptr, p uintptr, flags int32) (r uintptr)

//go:linkname _sqlite3SrcListDup goforj.dev/sqlite/internal/engine/sqlinit._sqlite3SrcListDup
func _sqlite3SrcListDup(tls *libc.TLS, db uintptr, p uintptr, flags int32) (r uintptr)

//go:linkname _sqlite3WindowDup goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3WindowDup
func _sqlite3WindowDup(tls *libc.TLS, db uintptr, pOwner uintptr, p uintptr) (r uintptr)

//go:linkname _exprCompareVariable goforj.dev/sqlite/internal/engine/sqlpart10._exprCompareVariable
func _exprCompareVariable(tls *libc.TLS, pParse uintptr, pVar uintptr, pExpr uintptr) (r int32)

//go:linkname _sqlite3ExprListCompare goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3ExprListCompare
func _sqlite3ExprListCompare(tls *libc.TLS, pA uintptr, pB uintptr, iTab int32) (r int32)

//go:linkname _sqlite3FindFunction goforj.dev/sqlite/internal/engine/sqlpart4._sqlite3FindFunction
func _sqlite3FindFunction(tls *libc.TLS, db uintptr, zName uintptr, nArg int32, enc Tu8, createFlag Tu8) (r uintptr)

//go:linkname _sqlite3AuthCheck goforj.dev/sqlite/internal/engine/sqlbase._sqlite3AuthCheck
func _sqlite3AuthCheck(tls *libc.TLS, pParse uintptr, code int32, zArg1 uintptr, zArg2 uintptr, zArg3 uintptr) (r int32)

//go:linkname _row_numberName goforj.dev/sqlite/internal/engine/sqlbase._row_numberName
var _row_numberName [11]int8

//go:linkname _dense_rankName goforj.dev/sqlite/internal/engine/sqlbase._dense_rankName
var _dense_rankName [11]int8

//go:linkname _rankName goforj.dev/sqlite/internal/engine/sqlbase._rankName
var _rankName [5]int8

//go:linkname _percent_rankName goforj.dev/sqlite/internal/engine/sqlbase._percent_rankName
var _percent_rankName [13]int8

//go:linkname _cume_distName goforj.dev/sqlite/internal/engine/sqlbase._cume_distName
var _cume_distName [10]int8

//go:linkname _ntileName goforj.dev/sqlite/internal/engine/sqlbase._ntileName
var _ntileName [6]int8

//go:linkname _leadName goforj.dev/sqlite/internal/engine/sqlbase._leadName
var _leadName [5]int8

//go:linkname _lagName goforj.dev/sqlite/internal/engine/sqlbase._lagName
var _lagName [4]int8

//go:linkname _sqlite3ExprInt32 goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3ExprInt32
func _sqlite3ExprInt32(tls *libc.TLS, db uintptr, iVal int32) (r uintptr)

//go:linkname _sqlite3DbNNFreeNN goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3DbNNFreeNN
func _sqlite3DbNNFreeNN(tls *libc.TLS, db unsafe.Pointer, p uintptr)

//go:linkname _sqlite3ExprSkipCollateAndLikely goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ExprSkipCollateAndLikely
func _sqlite3ExprSkipCollateAndLikely(tls *libc.TLS, pExpr uintptr) (r uintptr)

//go:linkname Xsqlite3_vmprintf goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_vmprintf
func Xsqlite3_vmprintf(tls *libc.TLS, zFormat uintptr, ap Tva_list) (r uintptr)

//go:linkname Xsqlite3_column_bytes goforj.dev/sqlite/internal/engine/sqlpart9.Xsqlite3_column_bytes
func Xsqlite3_column_bytes(tls *libc.TLS, pStmt uintptr, i int32) (r int32)

//go:linkname Xsqlite3_column_blob goforj.dev/sqlite/internal/engine/sqlpart9.Xsqlite3_column_blob
func Xsqlite3_column_blob(tls *libc.TLS, pStmt uintptr, i int32) (r uintptr)

//go:linkname Xsqlite3_value_numeric_type goforj.dev/sqlite/internal/engine/sqlpart3.Xsqlite3_value_numeric_type
func Xsqlite3_value_numeric_type(tls *libc.TLS, pVal uintptr) (r int32)

//go:linkname _sqlite3VdbeRealValue goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeRealValue
func _sqlite3VdbeRealValue(tls *libc.TLS, pMem uintptr) (r float64)

//go:linkname Xsqlite3_result_error_code goforj.dev/sqlite/internal/engine/sqlpart3.Xsqlite3_result_error_code
func Xsqlite3_result_error_code(tls *libc.TLS, pCtx uintptr, errCode int32)

//go:linkname Xsqlite3_str_new goforj.dev/sqlite/internal/engine/sqlpart3.Xsqlite3_str_new
func Xsqlite3_str_new(tls *libc.TLS, db uintptr) (r uintptr)

//go:linkname Xsqlite3_str_append goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_str_append
func Xsqlite3_str_append(tls *libc.TLS, p uintptr, z uintptr, N int32)

//go:linkname Xsqlite3_str_vappendf goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_str_vappendf
func Xsqlite3_str_vappendf(tls *libc.TLS, pAccum uintptr, fmt uintptr, ap Tva_list)

//go:linkname Xsqlite3_str_errcode goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_str_errcode
func Xsqlite3_str_errcode(tls *libc.TLS, p uintptr) (r int32)

//go:linkname Xsqlite3_str_finish goforj.dev/sqlite/internal/engine/sqlpart3.Xsqlite3_str_finish
func Xsqlite3_str_finish(tls *libc.TLS, p uintptr) (r uintptr)

//go:linkname _sqlite3DbMallocRaw goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbMallocRaw
func _sqlite3DbMallocRaw(tls *libc.TLS, db uintptr, n Tu64) (r uintptr)

//go:linkname _sqlite3Fts5PoslistNext64 goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3Fts5PoslistNext64
func _sqlite3Fts5PoslistNext64(tls *libc.TLS, a uintptr, n int32, pi unsafe.Pointer, piOff unsafe.Pointer) (r int32)

//go:linkname Xsqlite3_create_function goforj.dev/sqlite/internal/engine/sqlpart4.Xsqlite3_create_function
func Xsqlite3_create_function(tls *libc.TLS, db uintptr, zFunc uintptr, nArg int32, enc int32, p uintptr, __ccgo_fp_xSFunc uintptr, __ccgo_fp_xStep uintptr, __ccgo_fp_xFinal uintptr) (r int32)

//go:linkname _createModule goforj.dev/sqlite/internal/engine/sqlpart7._createModule
func _createModule(tls *libc.TLS, db uintptr, zName uintptr, pModule uintptr, pAux uintptr, __ccgo_fp_xDestroy uintptr) (r int32)

//go:linkname _rtreeModule goforj.dev/sqlite/internal/engine/sqlbase._rtreeModule
var _rtreeModule Tsqlite3_module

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

//go:linkname _sqlite3SelectOpName goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3SelectOpName
func _sqlite3SelectOpName(tls *libc.TLS, id int32) (r uintptr)

//go:linkname _sqlite3VdbeMemRelease goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeMemRelease
func _sqlite3VdbeMemRelease(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3_prepare_v3__ccgo_gp goforj.dev/sqlite/internal/engine/sqlpart4._sqlite3_prepare_v3__ccgo_gp
func _sqlite3_prepare_v3__ccgo_gp(tls *libc.TLS, db uintptr, zSql uintptr, nBytes int32, prepFlags uint32, ppStmt unsafe.Pointer, pzTail uintptr) (r int32)

//go:linkname Xsqlite3_result_value goforj.dev/sqlite/internal/engine/sqlpart3.Xsqlite3_result_value
func Xsqlite3_result_value(tls *libc.TLS, pCtx uintptr, pValue uintptr)

//go:linkname Xsqlite3_column_value goforj.dev/sqlite/internal/engine/sqlpart9.Xsqlite3_column_value
func Xsqlite3_column_value(tls *libc.TLS, pStmt uintptr, i int32) (r uintptr)

//go:linkname _aFlag goforj.dev/sqlite/internal/engine/sqlbase._aFlag
var _aFlag [2]Tu16

//go:linkname _fts5MultiIterNext goforj.dev/sqlite/internal/engine/sqlpart9._fts5MultiIterNext
func _fts5MultiIterNext(tls *libc.TLS, p uintptr, pIter uintptr, bFrom int32, iFrom Ti64)

//go:linkname _fts5IndexReturn goforj.dev/sqlite/internal/engine/sqlbase._fts5IndexReturn
func _fts5IndexReturn(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _querySharedCacheTableLock goforj.dev/sqlite/internal/engine/sqlpart8._querySharedCacheTableLock
func _querySharedCacheTableLock(tls *libc.TLS, p uintptr, iTab TPgno, eLock Tu8) (r int32)

//go:linkname _saveAllCursors goforj.dev/sqlite/internal/engine/sqlpart2._saveAllCursors
func _saveAllCursors(tls *libc.TLS, pBt uintptr, iRoot TPgno, pExcept uintptr) (r int32)

//go:linkname _sqlite3PagerSavepoint goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3PagerSavepoint
func _sqlite3PagerSavepoint(tls *libc.TLS, pPager uintptr, op int32, iSavepoint int32) (r int32)

//go:linkname _btreeSetNPage goforj.dev/sqlite/internal/engine/sqlpart8._btreeSetNPage
func _btreeSetNPage(tls *libc.TLS, pBt uintptr, pPage1 uintptr)

//go:linkname _vdbeCompareMemString goforj.dev/sqlite/internal/engine/sqlpart0._vdbeCompareMemString
func _vdbeCompareMemString(tls *libc.TLS, pMem1 uintptr, pMem2 uintptr, pColl uintptr, prcErr unsafe.Pointer) (r int32)

//go:linkname _triggerStepAllocate goforj.dev/sqlite/internal/engine/sqlpart5._triggerStepAllocate
func _triggerStepAllocate(tls *libc.TLS, pParse uintptr, op Tu8, pTabList uintptr, zStart uintptr, zEnd uintptr) (r uintptr)

//go:linkname _sqlite3SelectNew goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3SelectNew
func _sqlite3SelectNew(tls *libc.TLS, pParse uintptr, pEList uintptr, pSrc uintptr, pWhere uintptr, pGroupBy uintptr, pHaving uintptr, pOrderBy uintptr, selFlags Tu32, pLimit uintptr) (r uintptr)

//go:linkname _sqlite3SrcListAppendList goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3SrcListAppendList
func _sqlite3SrcListAppendList(tls *libc.TLS, pParse uintptr, p1 uintptr, p2 uintptr) (r uintptr)

//go:linkname _sqlite3DeleteTable goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3DeleteTable
func _sqlite3DeleteTable(tls *libc.TLS, db unsafe.Pointer, pTable uintptr)

//go:linkname _sqlite3MutexAlloc goforj.dev/sqlite/internal/engine/sqlbase._sqlite3MutexAlloc
func _sqlite3MutexAlloc(tls *libc.TLS, id int32) (r uintptr)

//go:linkname _sqlite3Autoext goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Autoext
var _sqlite3Autoext Tsqlite3AutoExtList

//go:linkname _aHardLimit goforj.dev/sqlite/internal/engine/sqlbase._aHardLimit
var _aHardLimit [15]int32

//go:linkname _fts5VocabInstanceNewTerm goforj.dev/sqlite/internal/engine/sqlpart9._fts5VocabInstanceNewTerm
func _fts5VocabInstanceNewTerm(tls *libc.TLS, pCsr uintptr) (r int32)

//go:linkname _pagerFixMaplimit goforj.dev/sqlite/internal/engine/sqlpart8._pagerFixMaplimit
func _pagerFixMaplimit(tls *libc.TLS, pPager uintptr)

//go:linkname callback_sqlite3BtreePayloadChecked goforj.dev/sqlite/internal/engine/sqlpart2.callback_sqlite3BtreePayloadChecked
func callback_sqlite3BtreePayloadChecked() func(tls *libc.TLS, pCur uintptr, offset Tu32, amt Tu32, pBuf uintptr) (r int32)

//go:linkname callback_sqlite3ExprDeleteGeneric goforj.dev/sqlite/internal/engine/sqlpart7.callback_sqlite3ExprDeleteGeneric
func callback_sqlite3ExprDeleteGeneric() func(tls *libc.TLS, db uintptr, p uintptr)

//go:linkname callbackXsqlite3_free goforj.dev/sqlite/internal/engine/sqlbase.callbackXsqlite3_free
func callbackXsqlite3_free() func(tls *libc.TLS, p uintptr)

//go:linkname callback_sqlite3ExprListDeleteGeneric goforj.dev/sqlite/internal/engine/sqlpart7.callback_sqlite3ExprListDeleteGeneric
func callback_sqlite3ExprListDeleteGeneric() func(tls *libc.TLS, db uintptr, pList uintptr)

//go:linkname callback_sqlite3ExprWalkNoop goforj.dev/sqlite/internal/engine/sqlpart2.callback_sqlite3ExprWalkNoop
func callback_sqlite3ExprWalkNoop() func(tls *libc.TLS, NotUsed uintptr, NotUsed2 uintptr) (r int32)

//go:linkname callback_resolveSelectStep goforj.dev/sqlite/internal/engine/sqlpart1.callback_resolveSelectStep
func callback_resolveSelectStep() func(tls *libc.TLS, pWalker uintptr, p uintptr) (r int32)

//go:linkname callback_sqlite3SelectWalkNoop goforj.dev/sqlite/internal/engine/sqlpart2.callback_sqlite3SelectWalkNoop
func callback_sqlite3SelectWalkNoop() func(tls *libc.TLS, NotUsed uintptr, NotUsed2 uintptr) (r int32)

const BTREE_AUTOVACUUM_FULL = 1

const BTREE_AUTOVACUUM_INCR = 2

const BTREE_AUTOVACUUM_NONE = 0

const COLNAME_NAME = 0

const CURSOR_INVALID = 1

const ENAME_NAME = 0

const ENAME_ROWID = 3

const ENAME_TAB = 2

const EP_InnerON = 2

const EP_IntValue = 2048

const EP_OuterON = 1

const EXCLUDED_TABLE_NUMBER = 2

const EXPRDUP_REDUCE = 1

const FTS5_AND = 2

const FTS5_OR = 1

const FTS5_STRING = 9

const FTS5_TERM = 4

const FULLY_WITHIN = 2

const MEM_Int = 4

const MEM_Null = 1

const MEM_Real = 8

const NC_AllowAgg = 1

const NC_HasWin = 32768

const NC_Subquery = 64

const NOT_WITHIN = 0

const PARSE_MODE_UNMAP = 3

const PARTLY_WITHIN = 1

const READ_LOCK = 1

const RTREE_COORD_REAL32 = 0

const RTREE_EQ = 65

const RTREE_FALSE = 64

const RTREE_GE = 68

const RTREE_GT = 69

const RTREE_LE = 66

const RTREE_LT = 67

const RTREE_QUERY = 71

const RTREE_TRUE = 63

const SF_ComplexResult = 262144

const SF_Converted = 65536

const SF_CopyCte = 67108864

const SF_Correlated = 536870912

const SF_Expanded = 64

const SF_HasTypeInfo = 128

const SF_MultiPart = 33554432

const SF_NestedFrom = 2048

const SF_OnToWhere = 1073741824

const SF_Recursive = 8192

const SQLITE_ABORT = 4

const SQLITE_AFF_DEFER = 88

const SQLITE_AFF_INTEGER = 68

const SQLITE_AFF_NONE = 64

const SQLITE_CONSTRAINT = 19

const SQLITE_CORRUPT = 11

const SQLITE_DEFAULT_SECTOR_SIZE = 4096

const SQLITE_ERROR = 1

const SQLITE_FUNCTION = 31

const SQLITE_IGNORE = 2

const SQLITE_IOCAP_POWERSAFE_OVERWRITE = 4096

const SQLITE_IOCAP_SUBPAGE_READ = 32768

const SQLITE_LIMIT_LENGTH = 0

const SQLITE_MIN_LENGTH = 30

const SQLITE_MISUSE = 21

const SQLITE_MUTEX_STATIC_MAIN = 2

const SQLITE_NOMEM = 7

const SQLITE_NULL = 5

const SQLITE_OK = 0

const SQLITE_PREPARE_SAVESQL = 128

const SQLITE_READONLY = 8

const SQLITE_ROW = 100

const SQLITE_ShortColNames = 64

const SQLITE_TOOBIG = 18

const SQLITE_UTF8 = 1

const SQLITE_WARNING = 28

const TABTYP_VIEW = 2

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

type TCheckOnCtx = struct {
	FpSrc     uintptr
	FiJoin    int32
	FbFuncArg int32
	FpParent  uintptr
}

type TCte = struct {
	FzName   uintptr
	FpCols   uintptr
	FpSelect uintptr
	FzCteErr uintptr
	FpUse    uintptr
	FeM10d   Tu8
}

type TCteUse = struct {
	FnUse    int32
	FaddrM9e int32
	FregRtn  int32
	FiCur    int32
	FnRowEst TLogEst
	FeM10d   Tu8
}

type TDb = struct {
	FzDbSName     uintptr
	FpBt          uintptr
	Fsafety_level Tu8
	FbSyncSet     Tu8
	FpSchema      uintptr
}

type TDbFixer = struct {
	FpParse  uintptr
	Fw       TWalker
	FpSchema uintptr
	FbTemp   Tu8
	FzDb     uintptr
	FzType   uintptr
	FpName   uintptr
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

type TFts5Buffer = struct {
	Fp      uintptr
	Fn      int32
	FnSpace int32
}

type TFts5CResult = struct {
	FiFirst  Tu16
	FbTermEq Tu8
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

type TIdList_item = struct{ FzName uintptr }

const TK_AGG_FUNCTION = 169

const TK_ASTERISK = 180

const TK_BETWEEN = 49

const TK_BLOB = 155

const TK_COLUMN = 168

const TK_CURRENT = 86

const TK_DOT = 142

const TK_EQ = 54

const TK_EXISTS = 20

const TK_FLOAT = 154

const TK_FOLLOWING = 87

const TK_FUNCTION = 172

const TK_GE = 58

const TK_GROUPS = 93

const TK_GT = 55

const TK_ID = 60

const TK_IN = 50

const TK_INTEGER = 156

const TK_IS = 45

const TK_ISNOT = 46

const TK_ISNULL = 51

const TK_LE = 56

const TK_LT = 57

const TK_NE = 53

const TK_NOTNULL = 52

const TK_NULL = 122

const TK_ORDER = 146

const TK_RANGE = 90

const TK_REGISTER = 176

const TK_ROW = 76

const TK_ROWS = 77

const TK_SELECT = 139

const TK_STRING = 118

const TK_TRIGGER = 78

const TK_TRUTH = 175

const TK_UNBOUNDED = 91

const TK_UPDATE = 130

const TK_VARIABLE = 157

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

type TNameContext = struct {
	FpParse   uintptr
	FpSrcList uintptr
	FuNC      struct {
		FpAggInfo [0]uintptr
		FpUpsert  [0]uintptr
		FiBaseReg [0]int32
		FpEList   uintptr
	}
	FpNext         uintptr
	FnRef          int32
	FnNcErr        int32
	FncFlags       int32
	FnNestedSelect Tu32
	FpWinSelect    uintptr
}

type TOnOrUsing = struct {
	FpOn    uintptr
	FpUsing uintptr
}

type TPgno = uint32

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

type TWith = struct {
	FnCte   int32
	FbView  int32
	FpOuter uintptr
}

type Tbft = uint32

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

type Tsqlite3_rtree_dbl = float64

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

const WRC_Abort = 2

const WRC_Continue = 0

const WRC_Prune = 1

func Xsqlite3_bind_parameter_count(tls *libc.TLS, pStmt uintptr) (r int32) {
	var p uintptr
	var v1 int32
	p = pStmt
	if p != 0 {
		v1 = int32((*TVdbe)(unsafe.Pointer(p)).FnVar)
	} else {
		v1 = 0
	}
	return v1
}

func Xsqlite3_blob_read(tls *libc.TLS, pBlob uintptr, z uintptr, n int32, iOffset int32) (r int32) {
	return _blobReadWrite(tls, pBlob, z, n, iOffset, __ccgo_fp(callback_sqlite3BtreePayloadChecked()))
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

func Xsqlite3_create_module_v2(tls *libc.TLS, db uintptr, zName uintptr, pModule uintptr, pAux uintptr, __ccgo_fp_xDestroy uintptr) (r int32) {
	return _createModule(tls, db, zName, pModule, pAux, __ccgo_fp_xDestroy)
}

func Xsqlite3_exec(tls *libc.TLS, db uintptr, zSql uintptr, __ccgo_fp_xCallback Tsqlite3_callback, pArg uintptr, pzErrMsg uintptr) int32 {
	return _sqlite3_exec__ccgo_gp(tls, db, zSql, __ccgo_fp_xCallback, pArg, unsafe.Pointer(pzErrMsg))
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

func Xsqlite3_mutex_try(tls *libc.TLS, p uintptr) (r int32) {
	var rc int32
	rc = SQLITE_OK
	if p != 0 {
		return (*(*func(*libc.TLS, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{_sqlite3Config.Fmutex.FxMutexTry})))(tls, p)
	}
	return rc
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

func Xsqlite3_result_text(tls *libc.TLS, pCtx uintptr, z uintptr, n int32, __ccgo_fp_xDel uintptr) {
	_setResultStrOrError(tls, pCtx, z, n, uint8(SQLITE_UTF8), __ccgo_fp_xDel)
}

func Xsqlite3_str_appendf(tls *libc.TLS, p uintptr, zFormat uintptr, va uintptr) {
	var ap Tva_list
	ap = va
	Xsqlite3_str_vappendf(tls, p, zFormat, ap)
}

func Xsqlite3_system_errno(tls *libc.TLS, db uintptr) (r int32) {
	var iRet int32
	iRet = 0
	if db != 0 {
		Xsqlite3_mutex_enter(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
		iRet = (*Tsqlite3)(unsafe.Pointer(db)).FiSysErrno
		Xsqlite3_mutex_leave(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	}
	return iRet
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

func _areDoubleQuotedStringsEnabled(tls *libc.TLS, db uintptr, pTopNC uintptr) (r int32) {
	if (*Tsqlite3)(unsafe.Pointer(db)).Finit1.Fbusy != 0 {
		return int32(1)
	}
	if (*TNameContext)(unsafe.Pointer(pTopNC)).FncFlags&65536 != 0 {
		if _sqlite3WritableSchema(tls, db) != 0 && (*Tsqlite3)(unsafe.Pointer(db)).Fflags&1073741824 != 0 {
			return int32(1)
		}
		return libc.BoolInt32((*Tsqlite3)(unsafe.Pointer(db)).Fflags&536870912 != 0)
	} else {
		return libc.BoolInt32((*Tsqlite3)(unsafe.Pointer(db)).Fflags&1073741824 != 0)
	}
	return r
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

func _countStep(tls *libc.TLS, context uintptr, argc int32, argv uintptr) {
	var p uintptr
	p = Xsqlite3_aggregate_context(tls, context, int32(8))
	if (argc == 0 || int32(SQLITE_NULL) != Xsqlite3_value_type(tls, *(*uintptr)(unsafe.Pointer(argv)))) && p != 0 {
		(*TCountCtx)(unsafe.Pointer(p)).Fn = (*TCountCtx)(unsafe.Pointer(p)).Fn + 1
	}
}

func _cume_distValueFunc(tls *libc.TLS, pCtx uintptr) {
	var p uintptr
	var r float64
	p = Xsqlite3_aggregate_context(tls, pCtx, 0)
	if p != 0 {
		r = float64((*TCallCount)(unsafe.Pointer(p)).FnStep) / float64((*TCallCount)(unsafe.Pointer(p)).FnTotal)
		Xsqlite3_result_double(tls, pCtx, r)
	}
}

func _decodeFlags(tls *libc.TLS, pPage uintptr, flagByte int32) (r int32) {
	var pBt uintptr
	pBt = (*TMemPage)(unsafe.Pointer(pPage)).FpBt
	(*TMemPage)(unsafe.Pointer(pPage)).Fmax1bytePayload = (*TBtShared)(unsafe.Pointer(pBt)).Fmax1bytePayload
	if flagByte >= int32(10) {
		(*TMemPage)(unsafe.Pointer(pPage)).FchildPtrSize = uint8(0)
		(*TMemPage)(unsafe.Pointer(pPage)).Fleaf = uint8(1)
		if flagByte == int32(13) {
			(*TMemPage)(unsafe.Pointer(pPage)).FintKeyLeaf = uint8(1)
			(*TMemPage)(unsafe.Pointer(pPage)).FxCellSize = __ccgo_fp(_cellSizePtrTableLeaf)
			(*TMemPage)(unsafe.Pointer(pPage)).FxParseCell = __ccgo_fp(_btreeParseCellPtr)
			(*TMemPage)(unsafe.Pointer(pPage)).FintKey = uint8(1)
			(*TMemPage)(unsafe.Pointer(pPage)).FmaxLocal = (*TBtShared)(unsafe.Pointer(pBt)).FmaxLeaf
			(*TMemPage)(unsafe.Pointer(pPage)).FminLocal = (*TBtShared)(unsafe.Pointer(pBt)).FminLeaf
		} else {
			if flagByte == int32(10) {
				(*TMemPage)(unsafe.Pointer(pPage)).FintKey = uint8(0)
				(*TMemPage)(unsafe.Pointer(pPage)).FintKeyLeaf = uint8(0)
				(*TMemPage)(unsafe.Pointer(pPage)).FxCellSize = __ccgo_fp(_cellSizePtrIdxLeaf)
				(*TMemPage)(unsafe.Pointer(pPage)).FxParseCell = __ccgo_fp(_btreeParseCellPtrIndex)
				(*TMemPage)(unsafe.Pointer(pPage)).FmaxLocal = (*TBtShared)(unsafe.Pointer(pBt)).FmaxLocal
				(*TMemPage)(unsafe.Pointer(pPage)).FminLocal = (*TBtShared)(unsafe.Pointer(pBt)).FminLocal
			} else {
				(*TMemPage)(unsafe.Pointer(pPage)).FintKey = uint8(0)
				(*TMemPage)(unsafe.Pointer(pPage)).FintKeyLeaf = uint8(0)
				(*TMemPage)(unsafe.Pointer(pPage)).FxCellSize = __ccgo_fp(_cellSizePtrIdxLeaf)
				(*TMemPage)(unsafe.Pointer(pPage)).FxParseCell = __ccgo_fp(_btreeParseCellPtrIndex)
				return _sqlite3CorruptError(tls, int32(75230))
			}
		}
	} else {
		(*TMemPage)(unsafe.Pointer(pPage)).FchildPtrSize = uint8(4)
		(*TMemPage)(unsafe.Pointer(pPage)).Fleaf = uint8(0)
		if flagByte == 2 {
			(*TMemPage)(unsafe.Pointer(pPage)).FintKey = uint8(0)
			(*TMemPage)(unsafe.Pointer(pPage)).FintKeyLeaf = uint8(0)
			(*TMemPage)(unsafe.Pointer(pPage)).FxCellSize = __ccgo_fp(_cellSizePtr)
			(*TMemPage)(unsafe.Pointer(pPage)).FxParseCell = __ccgo_fp(_btreeParseCellPtrIndex)
			(*TMemPage)(unsafe.Pointer(pPage)).FmaxLocal = (*TBtShared)(unsafe.Pointer(pBt)).FmaxLocal
			(*TMemPage)(unsafe.Pointer(pPage)).FminLocal = (*TBtShared)(unsafe.Pointer(pBt)).FminLocal
		} else {
			if flagByte == int32(5) {
				(*TMemPage)(unsafe.Pointer(pPage)).FintKeyLeaf = uint8(0)
				(*TMemPage)(unsafe.Pointer(pPage)).FxCellSize = __ccgo_fp(_cellSizePtrNoPayload)
				(*TMemPage)(unsafe.Pointer(pPage)).FxParseCell = __ccgo_fp(_btreeParseCellPtrNoPayload)
				(*TMemPage)(unsafe.Pointer(pPage)).FintKey = uint8(1)
				(*TMemPage)(unsafe.Pointer(pPage)).FmaxLocal = (*TBtShared)(unsafe.Pointer(pBt)).FmaxLeaf
				(*TMemPage)(unsafe.Pointer(pPage)).FminLocal = (*TBtShared)(unsafe.Pointer(pBt)).FminLeaf
			} else {
				(*TMemPage)(unsafe.Pointer(pPage)).FintKey = uint8(0)
				(*TMemPage)(unsafe.Pointer(pPage)).FintKeyLeaf = uint8(0)
				(*TMemPage)(unsafe.Pointer(pPage)).FxCellSize = __ccgo_fp(_cellSizePtr)
				(*TMemPage)(unsafe.Pointer(pPage)).FxParseCell = __ccgo_fp(_btreeParseCellPtrIndex)
				return _sqlite3CorruptError(tls, int32(75254))
			}
		}
	}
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

func _findRightmost(tls *libc.TLS, p uintptr) (r uintptr) {
	for (*TSelect)(unsafe.Pointer(p)).FpNext != 0 {
		p = (*TSelect)(unsafe.Pointer(p)).FpNext
	}
	return p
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

func _fts5DataRelease(tls *libc.TLS, pData uintptr) {
	Xsqlite3_free(tls, pData)
}

func _fts5MergeColset(tls *libc.TLS, pColset uintptr, pMerge uintptr) {
	var iDiff, iIn, iMerge, iOut, v1 int32
	iIn = 0
	iMerge = 0
	iOut = 0
	for iIn < (*TFts5Colset)(unsafe.Pointer(pColset)).FnCol && iMerge < (*TFts5Colset)(unsafe.Pointer(pMerge)).FnCol {
		iDiff = *(*int32)(unsafe.Pointer(pColset + 4 + uintptr(iIn)*4)) - *(*int32)(unsafe.Pointer(pMerge + 4 + uintptr(iMerge)*4))
		if iDiff == 0 {
			v1 = iOut
			iOut = iOut + 1
			*(*int32)(unsafe.Pointer(pColset + 4 + uintptr(v1)*4)) = *(*int32)(unsafe.Pointer(pMerge + 4 + uintptr(iMerge)*4))
			iMerge = iMerge + 1
			iIn = iIn + 1
		} else {
			if iDiff > 0 {
				iMerge = iMerge + 1
			} else {
				iIn = iIn + 1
			}
		}
	}
	(*TFts5Colset)(unsafe.Pointer(pColset)).FnCol = iOut
}

func _fts5ParseTokenize(tls *libc.TLS, pContext uintptr, tflags int32, pToken uintptr, nToken int32, iUnused1 int32, iUnused2 int32) int32 {
	return _fts5ParseTokenize__ccgo_gp(tls, unsafe.Pointer(pContext), tflags, pToken, nToken, iUnused1, iUnused2)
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

func _lockBtreeMutex(tls *libc.TLS, p uintptr) {
	Xsqlite3_mutex_enter(tls, (*TBtShared)(unsafe.Pointer((*TBtree)(unsafe.Pointer(p)).FpBt)).Fmutex)
	(*TBtShared)(unsafe.Pointer((*TBtree)(unsafe.Pointer(p)).FpBt)).Fdb = (*TBtree)(unsafe.Pointer(p)).Fdb
	(*TBtree)(unsafe.Pointer(p)).Flocked = uint8(1)
}

func _memdbCurrentTimeInt64(tls *libc.TLS, pVfs uintptr, p uintptr) (r int32) {
	return (*(*func(*libc.TLS, uintptr, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_vfs)(unsafe.Pointer((*Tsqlite3_vfs)(unsafe.Pointer(pVfs)).FpAppData)).FxCurrentTimeInt64})))(tls, (*Tsqlite3_vfs)(unsafe.Pointer(pVfs)).FpAppData, p)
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

func _percent_rankStepFunc(tls *libc.TLS, pCtx uintptr, nArg int32, apArg uintptr) {
	var p uintptr
	_ = nArg
	_ = apArg
	p = Xsqlite3_aggregate_context(tls, pCtx, int32(24))
	if p != 0 {
		(*TCallCount)(unsafe.Pointer(p)).FnTotal = (*TCallCount)(unsafe.Pointer(p)).FnTotal + 1
	}
}

func _rbuVfsDelete(tls *libc.TLS, pVfs uintptr, zPath uintptr, dirSync int32) (r int32) {
	var pRealVfs uintptr
	pRealVfs = (*Trbu_vfs)(unsafe.Pointer(pVfs)).FpRealVfs
	return (*(*func(*libc.TLS, uintptr, uintptr, int32) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_vfs)(unsafe.Pointer(pRealVfs)).FxDelete})))(tls, pRealVfs, zPath, dirSync)
}

func _rbuVfsSectorSize(tls *libc.TLS, pFile uintptr) (r int32) {
	var p uintptr
	p = pFile
	return (*(*func(*libc.TLS, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_io_methods)(unsafe.Pointer((*Tsqlite3_file)(unsafe.Pointer((*Trbu_file)(unsafe.Pointer(p)).FpReal)).FpMethods)).FxSectorSize})))(tls, (*Trbu_file)(unsafe.Pointer(p)).FpReal)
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

func _row_numberStepFunc(tls *libc.TLS, pCtx uintptr, nArg int32, apArg uintptr) {
	var p uintptr
	p = Xsqlite3_aggregate_context(tls, pCtx, int32(8))
	if p != 0 {
		*(*Ti64)(unsafe.Pointer(p)) = *(*Ti64)(unsafe.Pointer(p)) + 1
	}
	_ = nArg
	_ = apArg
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

func _sqlite3BitvecCreate(tls *libc.TLS, iSize Tu32) (r uintptr) {
	var p uintptr
	p = _sqlite3MallocZero(tls, uint64(512))
	if p != 0 {
		(*TBitvec)(unsafe.Pointer(p)).FiSize = iSize
	}
	return p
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

func _sqlite3BtreeMaxPageCount(tls *libc.TLS, p uintptr, mxPage TPgno) (r TPgno) {
	var n TPgno
	_sqlite3BtreeEnter(tls, p)
	n = _sqlite3PagerMaxPageCount(tls, (*TBtShared)(unsafe.Pointer((*TBtree)(unsafe.Pointer(p)).FpBt)).FpPager, mxPage)
	_sqlite3BtreeLeave(tls, p)
	return n
}

func _sqlite3ClearOnOrUsing(tls *libc.TLS, db uintptr, p uintptr) {
	if p == 0 {
	} else {
		if (*TOnOrUsing)(unsafe.Pointer(p)).FpOn != 0 {
			_sqlite3ExprDeleteNN(tls, unsafe.Pointer(db), (*TOnOrUsing)(unsafe.Pointer(p)).FpOn)
		} else {
			if (*TOnOrUsing)(unsafe.Pointer(p)).FpUsing != 0 {
				_sqlite3IdListDelete(tls, unsafe.Pointer(db), (*TOnOrUsing)(unsafe.Pointer(p)).FpUsing)
			}
		}
	}
}

func _sqlite3DbFree(tls *libc.TLS, db uintptr, p uintptr) {
	_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), p)
}

func _sqlite3ExprDeferredDelete(tls *libc.TLS, pParse uintptr, pExpr uintptr) (r int32) {
	return libc.BoolInt32(uintptr(0) == _sqlite3ParserAddCleanup(tls, pParse, __ccgo_fp(callback_sqlite3ExprDeleteGeneric()), pExpr))
}

func _sqlite3IndexHasDuplicateRootPage(tls *libc.TLS, pIndex uintptr) (r int32) {
	var p uintptr
	p = (*TTable)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIndex)).FpTable)).FpIndex
	for {
		if !(p != 0) {
			break
		}
		if (*TIndex)(unsafe.Pointer(p)).Ftnum == (*TIndex)(unsafe.Pointer(pIndex)).Ftnum && p != pIndex {
			return int32(1)
		}
		goto _1
	_1:
		;
		p = (*TIndex)(unsafe.Pointer(p)).FpNext
	}
	return 0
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

func _sqlite3PagerSetMmapLimit(tls *libc.TLS, pPager uintptr, szMmap Tsqlite3_int64) {
	(*TPager)(unsafe.Pointer(pPager)).FszMmap = szMmap
	_pagerFixMaplimit(tls, pPager)
}

func _sqlite3SelectPopWith(tls *libc.TLS, pWalker uintptr, p uintptr) {
	var pParse, pWith uintptr
	pParse = (*TWalker)(unsafe.Pointer(pWalker)).FpParse
	if (*TParse)(unsafe.Pointer(pParse)).FpWith != 0 && (*TSelect)(unsafe.Pointer(p)).FpPrior == 0 {
		pWith = (*TSelect)(unsafe.Pointer(_findRightmost(tls, p))).FpWith
		if pWith != 0 {
			(*TParse)(unsafe.Pointer(pParse)).FpWith = (*TWith)(unsafe.Pointer(pWith)).FpOuter
		}
	}
}

func _sqlite3SelectPrep(tls *libc.TLS, pParse uintptr, p uintptr, pOuterNC uintptr) {
	if (*Tsqlite3)(unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb)).FmallocFailed != 0 {
		return
	}
	if (*TSelect)(unsafe.Pointer(p)).FselFlags&128 != 0 {
		return
	}
	_sqlite3SelectExpand(tls, pParse, p)
	if (*TParse)(unsafe.Pointer(pParse)).FnErr != 0 {
		return
	}
	_sqlite3ResolveSelectNames(tls, pParse, p, pOuterNC)
	if (*TParse)(unsafe.Pointer(pParse)).FnErr != 0 {
		return
	}
	_sqlite3SelectAddTypeInfo(tls, pParse, p)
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

func _sqlite3WalkSelect(tls *libc.TLS, pWalker uintptr, p uintptr) (r int32) {
	var rc int32
	if p == 0 {
		return WRC_Continue
	}
	if (*TWalker)(unsafe.Pointer(pWalker)).FxSelectCallback == 0 {
		return WRC_Continue
	}
	for cond := true; cond; cond = p != 0 {
		rc = (*(*func(*libc.TLS, uintptr, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*TWalker)(unsafe.Pointer(pWalker)).FxSelectCallback})))(tls, pWalker, p)
		if rc != 0 {
			return rc & 2
		}
		if _sqlite3WalkSelectExpr(tls, pWalker, p) != 0 || _sqlite3WalkSelectFrom(tls, pWalker, p) != 0 {
			return int32(WRC_Abort)
		}
		if (*TWalker)(unsafe.Pointer(pWalker)).FxSelectCallback2 != 0 {
			(*(*func(*libc.TLS, uintptr, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TWalker)(unsafe.Pointer(pWalker)).FxSelectCallback2})))(tls, pWalker, p)
		}
		p = (*TSelect)(unsafe.Pointer(p)).FpPrior
	}
	return WRC_Continue
}

func _sqlite3WalkWinDefnDummyCallback(tls *libc.TLS, pWalker uintptr, p uintptr) {
	_ = pWalker
	_ = p
}

func _sqlite3WithDeleteGeneric(tls *libc.TLS, db uintptr, pWith uintptr) {
	_sqlite3WithDelete(tls, unsafe.Pointer(db), pWith)
}

func _sqlite3WithPush(tls *libc.TLS, pParse uintptr, pWith uintptr, bFree Tu8) (r uintptr) {
	if pWith != 0 {
		if bFree != 0 {
			pWith = _sqlite3ParserAddCleanup(tls, pParse, __ccgo_fp(_sqlite3WithDeleteGeneric), pWith)
			if pWith == 0 {
				return uintptr(0)
			}
		}
		if (*TParse)(unsafe.Pointer(pParse)).FnErr == 0 {
			(*TWith)(unsafe.Pointer(pWith)).FpOuter = (*TParse)(unsafe.Pointer(pParse)).FpWith
			(*TParse)(unsafe.Pointer(pParse)).FpWith = pWith
		}
	}
	return pWith
}

func _sqlite3_prepare_v2__ccgo_gp(tls *libc.TLS, db uintptr, zSql uintptr, nBytes int32, ppStmt unsafe.Pointer, pzTail unsafe.Pointer) (r int32) {
	var rc int32
	rc = _sqlite3LockAndPrepare(tls, db, zSql, nBytes, uint32(SQLITE_PREPARE_SAVESQL), uintptr(0), ppStmt, pzTail)
	return rc
}

func _typeofFunc(tls *libc.TLS, context uintptr, NotUsed int32, argv uintptr) {
	var i int32
	i = Xsqlite3_value_type(tls, *(*uintptr)(unsafe.Pointer(argv))) - 1
	_ = NotUsed
	Xsqlite3_result_text(tls, context, _azType2[i], -int32(1), uintptr(0))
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

func _walkWindowList(tls *libc.TLS, pWalker uintptr, pList uintptr, bOneOnly int32) (r int32) {
	var pWin uintptr
	var rc int32
	pWin = pList
	for {
		if !(pWin != 0) {
			break
		}
		rc = _sqlite3WalkExprList(tls, pWalker, (*TWindow)(unsafe.Pointer(pWin)).FpOrderBy)
		if rc != 0 {
			return int32(WRC_Abort)
		}
		rc = _sqlite3WalkExprList(tls, pWalker, (*TWindow)(unsafe.Pointer(pWin)).FpPartition)
		if rc != 0 {
			return int32(WRC_Abort)
		}
		rc = _sqlite3WalkExpr(tls, pWalker, (*TWindow)(unsafe.Pointer(pWin)).FpFilter)
		if rc != 0 {
			return int32(WRC_Abort)
		}
		rc = _sqlite3WalkExpr(tls, pWalker, (*TWindow)(unsafe.Pointer(pWin)).FpStart)
		if rc != 0 {
			return int32(WRC_Abort)
		}
		rc = _sqlite3WalkExpr(tls, pWalker, (*TWindow)(unsafe.Pointer(pWin)).FpEnd)
		if rc != 0 {
			return int32(WRC_Abort)
		}
		if bOneOnly != 0 {
			break
		}
		goto _1
	_1:
		;
		pWin = (*TWindow)(unsafe.Pointer(pWin)).FpNextWin
	}
	return WRC_Continue
}

func _whereLoopIsNoBetter(tls *libc.TLS, pCandidate uintptr, pBaseline uintptr) (r int32) {
	if (*TWhereLoop)(unsafe.Pointer(pCandidate)).FwsFlags&512 == 0 {
		return int32(1)
	}
	if (*TWhereLoop)(unsafe.Pointer(pBaseline)).FwsFlags&512 == 0 {
		return int32(1)
	}
	if int32((*TIndex)(unsafe.Pointer((*(*struct {
		FnEq          Tu16
		FnBtm         Tu16
		FnTop         Tu16
		FnDistinctCol Tu16
		FpIndex       uintptr
		FpOrderBy     uintptr
	})(unsafe.Pointer(pCandidate + 24))).FpIndex)).FszIdxRow) < int32((*TIndex)(unsafe.Pointer((*(*struct {
		FnEq          Tu16
		FnBtm         Tu16
		FnTop         Tu16
		FnDistinctCol Tu16
		FpIndex       uintptr
		FpOrderBy     uintptr
	})(unsafe.Pointer(pBaseline + 24))).FpIndex)).FszIdxRow) {
		return 0
	}
	return int32(1)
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

func Xsqlite3_vtab_on_conflict(tls *libc.TLS, db uintptr) (r int32) {
	return int32(_aMap1[int32((*Tsqlite3)(unsafe.Pointer(db)).FvtabOnConflict)-1])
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
		libc.X__builtin___memcpy_chk(tls, aSpare, aLeft, uint64(4)*uint64(nLeft), ^t__predefined_size_t(0))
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
	libc.X__builtin___memset_chk(tls, aiUsed, 0, uint64(4)*uint64(nCell+int32(1)), ^t__predefined_size_t(0))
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
	libc.X__builtin___memcpy_chk(tls, aCell+uintptr(nCell)*48, pCell, uint64(48), ^t__predefined_size_t(0))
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
	libc.X__builtin___memset_chk(tls, (*TRtreeNode)(unsafe.Pointer(pLeft)).FzData, 0, uint64((*TRtree)(unsafe.Pointer(pRtree)).FiNodeSize), ^t__predefined_size_t(0))
	libc.X__builtin___memset_chk(tls, (*TRtreeNode)(unsafe.Pointer(pRight)).FzData, 0, uint64((*TRtree)(unsafe.Pointer(pRtree)).FiNodeSize), ^t__predefined_size_t(0))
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

func _cannotBeFunction(tls *libc.TLS, pParse uintptr, pFrom uintptr) (r int32) {
	if int32(*(*uint32)(unsafe.Pointer(pFrom + 24 + 4))&0x8>>3) != 0 {
		bp := tls.Alloc(16)
		defer tls.Free(16)
		_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+21536, libc.VaList(bp+8, (*TSrcItem)(unsafe.Pointer(pFrom)).FzName))
		return int32(1)
	}
	return 0
}

func _checkSubqueryNestingDepth(tls *libc.TLS, pParse uintptr) (r int32) {
	if (*TParse)(unsafe.Pointer(pParse)).FnNestSel >= *(*int32)(unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb + 136 + 3*4)) {
		_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+21159, 0)
		return int32(1)
	}
	return 0
}

func _convertCompoundSelectToSubquery(tls *libc.TLS, pWalker uintptr, p uintptr) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var a, db, pNew, pNewSrc, pParse, pX uintptr
	var i int32
	var _ TToken
	if (*TSelect)(unsafe.Pointer(p)).FpPrior == 0 {
		return WRC_Continue
	}
	if (*TSelect)(unsafe.Pointer(p)).FpOrderBy == 0 {
		return WRC_Continue
	}
	pX = p
	for {
		if !(pX != 0 && (int32((*TSelect)(unsafe.Pointer(pX)).Fop) == 136 || int32((*TSelect)(unsafe.Pointer(pX)).Fop) == 139)) {
			break
		}
		goto _1
	_1:
		;
		pX = (*TSelect)(unsafe.Pointer(pX)).FpPrior
	}
	if pX == 0 {
		return WRC_Continue
	}
	a = (*TSelect)(unsafe.Pointer(p)).FpOrderBy + 8
	if *(*Tu16)(unsafe.Pointer(a + 24)) != 0 {
		return WRC_Continue
	}
	i = (*TExprList)(unsafe.Pointer((*TSelect)(unsafe.Pointer(p)).FpOrderBy)).FnExpr - 1
	for {
		if !(i >= 0) {
			break
		}
		if (*TExpr)(unsafe.Pointer((*(*TExprList_item)(unsafe.Pointer(a + uintptr(i)*32))).FpExpr)).Fflags&512 != 0 {
			break
		}
		goto _2
	_2:
		;
		i = i - 1
	}
	if i < 0 {
		return WRC_Continue
	}
	pParse = (*TWalker)(unsafe.Pointer(pWalker)).FpParse
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	pNew = _sqlite3DbMallocZero(tls, db, uint64(120))
	if pNew == 0 {
		return int32(WRC_Abort)
	}
	*(*[16]byte)(unsafe.Pointer(bp)) = [16]byte{}
	pNewSrc = _sqlite3SrcListAppendFromTerm(tls, pParse, uintptr(0), uintptr(0), uintptr(0), unsafe.Pointer(bp), pNew, uintptr(0))
	if (*TParse)(unsafe.Pointer(pParse)).FnErr != 0 {
		_sqlite3SrcListDelete(tls, unsafe.Pointer(db), pNewSrc)
		return int32(WRC_Abort)
	}
	*(*TSelect)(unsafe.Pointer(pNew)) = *(*TSelect)(unsafe.Pointer(p))
	(*TSelect)(unsafe.Pointer(p)).FpSrc = pNewSrc
	(*TSelect)(unsafe.Pointer(p)).FpEList = _sqlite3ExprListAppend(tls, pParse, uintptr(0), _sqlite3Expr(tls, db, int32(TK_ASTERISK), uintptr(0)))
	(*TSelect)(unsafe.Pointer(p)).Fop = uint8(TK_SELECT)
	(*TSelect)(unsafe.Pointer(p)).FpWhere = uintptr(0)
	(*TSelect)(unsafe.Pointer(pNew)).FpGroupBy = uintptr(0)
	(*TSelect)(unsafe.Pointer(pNew)).FpHaving = uintptr(0)
	(*TSelect)(unsafe.Pointer(pNew)).FpOrderBy = uintptr(0)
	(*TSelect)(unsafe.Pointer(p)).FpPrior = uintptr(0)
	(*TSelect)(unsafe.Pointer(p)).FpNext = uintptr(0)
	(*TSelect)(unsafe.Pointer(p)).FpWith = uintptr(0)
	(*TSelect)(unsafe.Pointer(p)).FpWinDefn = uintptr(0)
	*(*Tu32)(unsafe.Pointer(p + 4)) &= uint32(4294967039)
	*(*Tu32)(unsafe.Pointer(p + 4)) |= uint32(SF_Converted)
	(*TSelect)(unsafe.Pointer((*TSelect)(unsafe.Pointer(pNew)).FpPrior)).FpNext = pNew
	(*TSelect)(unsafe.Pointer(pNew)).FpLimit = uintptr(0)
	return WRC_Continue
}

func _deserializeGeometry(tls *libc.TLS, pValue uintptr, pCons uintptr) (r int32) {
	var pBlob, pInfo, pSrc uintptr
	pSrc = Xsqlite3_value_pointer(tls, pValue, __ccgo_ts+28043)
	if pSrc == 0 {
		return int32(SQLITE_ERROR)
	}
	pInfo = Xsqlite3_malloc64(tls, uint64(112)+uint64((*TRtreeMatchArg)(unsafe.Pointer(pSrc)).FiSize))
	if !(pInfo != 0) {
		return int32(SQLITE_NOMEM)
	}
	*(*[112]byte)(unsafe.Pointer(pInfo)) = [112]byte{}
	pBlob = pInfo + 1*112
	libc.X__builtin___memcpy_chk(tls, pBlob, pSrc, uint64((*TRtreeMatchArg)(unsafe.Pointer(pSrc)).FiSize), ^t__predefined_size_t(0))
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

func _fixExprCb(tls *libc.TLS, p uintptr, pExpr uintptr) (r int32) {
	var pFix uintptr
	pFix = *(*uintptr)(unsafe.Pointer(p + 40))
	if !((*TDbFixer)(unsafe.Pointer(pFix)).FbTemp != 0) {
		*(*Tu32)(unsafe.Pointer(pExpr + 4)) |= uint32(1073741824)
	}
	if int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 157 {
		bp := tls.Alloc(16)
		defer tls.Free(16)
		if (*Tsqlite3)(unsafe.Pointer((*TParse)(unsafe.Pointer((*TDbFixer)(unsafe.Pointer(pFix)).FpParse)).Fdb)).Finit1.Fbusy != 0 {
			(*TExpr)(unsafe.Pointer(pExpr)).Fop = uint8(TK_NULL)
		} else {
			_sqlite3ErrorMsg(tls, unsafe.Pointer((*TDbFixer)(unsafe.Pointer(pFix)).FpParse), __ccgo_ts+13974, libc.VaList(bp+8, (*TDbFixer)(unsafe.Pointer(pFix)).FzType))
			return int32(WRC_Abort)
		}
	}
	return WRC_Continue
}

func _fixSelectCb(tls *libc.TLS, p uintptr, pSelect uintptr) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var db, pFix, pItem, pList uintptr
	var i, iDb int32
	pFix = *(*uintptr)(unsafe.Pointer(p + 40))
	db = (*TParse)(unsafe.Pointer((*TDbFixer)(unsafe.Pointer(pFix)).FpParse)).Fdb
	iDb = _sqlite3FindDbName(tls, db, (*TDbFixer)(unsafe.Pointer(pFix)).FzDb)
	pList = (*TSelect)(unsafe.Pointer(pSelect)).FpSrc
	if pList == 0 {
		return WRC_Continue
	}
	i = 0
	pItem = pList + 8
	for {
		if !(i < (*TSrcList)(unsafe.Pointer(pList)).FnSrc) {
			break
		}
		if int32((*TDbFixer)(unsafe.Pointer(pFix)).FbTemp) == 0 && int32(*(*uint32)(unsafe.Pointer(pItem + 24 + 4))&0x4>>2) == 0 {
			if int32(*(*uint32)(unsafe.Pointer(pItem + 24 + 4))&0x10000>>16) == 0 && *(*uintptr)(unsafe.Pointer(pItem + 72)) != 0 {
				if iDb != _sqlite3FindDbName(tls, db, *(*uintptr)(unsafe.Pointer(pItem + 72))) {
					_sqlite3ErrorMsg(tls, unsafe.Pointer((*TDbFixer)(unsafe.Pointer(pFix)).FpParse), __ccgo_ts+13998, libc.VaList(bp+8, (*TDbFixer)(unsafe.Pointer(pFix)).FzType, (*TDbFixer)(unsafe.Pointer(pFix)).FpName, *(*uintptr)(unsafe.Pointer(pItem + 72))))
					return int32(WRC_Abort)
				}
				_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), *(*uintptr)(unsafe.Pointer(pItem + 72)))
				libc.SetBitFieldPtr32Uint32(pItem+24+4, uint32(1), 10, 0x400)
				libc.SetBitFieldPtr32Uint32(pItem+24+4, uint32(1), 17, 0x20000)
			}
			*(*uintptr)(unsafe.Pointer(pItem + 72)) = (*TDbFixer)(unsafe.Pointer(pFix)).FpSchema
			libc.SetBitFieldPtr32Uint32(pItem+24+4, uint32(1), 8, 0x100)
			libc.SetBitFieldPtr32Uint32(pItem+24+4, uint32(1), 16, 0x10000)
		}
		if int32(*(*uint32)(unsafe.Pointer(pList + 8 + uintptr(i)*80 + 24 + 4))&0x800>>11) == 0 && _sqlite3WalkExpr(tls, pFix+8, *(*uintptr)(unsafe.Pointer(pList + 8 + uintptr(i)*80 + 64))) != 0 {
			return int32(WRC_Abort)
		}
		goto _1
	_1:
		;
		i = i + 1
		pItem += 80
	}
	if (*TSelect)(unsafe.Pointer(pSelect)).FpWith != 0 {
		i = 0
		for {
			if !(i < (*TWith)(unsafe.Pointer((*TSelect)(unsafe.Pointer(pSelect)).FpWith)).FnCte) {
				break
			}
			if _sqlite3WalkSelect(tls, p, (*(*TCte)(unsafe.Pointer((*TSelect)(unsafe.Pointer(pSelect)).FpWith + 16 + uintptr(i)*48))).FpSelect) != 0 {
				return int32(WRC_Abort)
			}
			goto _2
		_2:
			;
			i = i + 1
		}
	}
	return WRC_Continue
}

func _fts5DlidxIterNextR(tls *libc.TLS, p uintptr, pIter uintptr, iLvl int32) (r int32) {
	var pLvl uintptr
	pLvl = pIter + 8 + uintptr(iLvl)*32
	if _fts5DlidxLvlNext(tls, pLvl) != 0 {
		if iLvl+1 < (*TFts5DlidxIter)(unsafe.Pointer(pIter)).FnLvl {
			_fts5DlidxIterNextR(tls, p, pIter, iLvl+1)
			if (*(*TFts5DlidxLvl)(unsafe.Pointer(pLvl + 1*32))).FbEof == 0 {
				_fts5DataRelease(tls, (*TFts5DlidxLvl)(unsafe.Pointer(pLvl)).FpData)
				*(*[32]byte)(unsafe.Pointer(pLvl)) = [32]byte{}
				(*TFts5DlidxLvl)(unsafe.Pointer(pLvl)).FpData = _fts5DataRead(tls, p, int64((*TFts5DlidxIter)(unsafe.Pointer(pIter)).FiSegid)<<int32(37)+int64(68719476736)+int64(iLvl)<<int32(31)+int64((*(*TFts5DlidxLvl)(unsafe.Pointer(pLvl + 1*32))).FiLeafPgno))
				if (*TFts5DlidxLvl)(unsafe.Pointer(pLvl)).FpData != 0 {
					_fts5DlidxLvlNext(tls, pLvl)
				}
			}
		}
	}
	return (*(*TFts5DlidxLvl)(unsafe.Pointer(pIter + 8))).FbEof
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
		libc.X__builtin___memset_chk(tls, aCoord, 0, uint64(16), ^t__predefined_size_t(0))
	}
_2:
	;
	return pOut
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
			libc.X__builtin___memcpy_chk(tls, pBBox+4, bp, uint64(16), ^t__predefined_size_t(0))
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
				libc.X__builtin___memset_chk(tls, (*TRtreeCursor)(unsafe.Pointer(pCsr)).FaConstraint, 0, uint64(96), ^t__predefined_size_t(0))
				libc.X__builtin___memset_chk(tls, pCsr+128, 0, uint64(4)*uint64((*TRtree)(unsafe.Pointer(pRtree)).FiDepth+int32(1)), ^t__predefined_size_t(0))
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
				libc.X__builtin___memcpy_chk(tls, p+4, a, uint64(nByte), ^t__predefined_size_t(0))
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

func _geopolyParseJson(tls *libc.TLS, z uintptr, pRc unsafe.Pointer) (r uintptr) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var aNew, pOut, v1 uintptr
	var c int8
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
			libc.X__builtin___memcpy_chk(tls, pOut+8, (*(*TGeoParse)(unsafe.Pointer(bp))).Fa, uint64((*(*TGeoParse)(unsafe.Pointer(bp))).FnVertex*2)*4, ^t__predefined_size_t(0))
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
				(*Tsqlite3_vtab)(unsafe.Pointer(pVtab)).FzErrMsg = Xsqlite3_mprintf(tls, __ccgo_ts+30536, 0)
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

func _groupConcatInverse(tls *libc.TLS, context uintptr, argc int32, argv uintptr) {
	var nVS int32
	var pGCC uintptr
	_ = argc
	if Xsqlite3_value_type(tls, *(*uintptr)(unsafe.Pointer(argv))) == 5 {
		return
	}
	pGCC = Xsqlite3_aggregate_context(tls, context, int32(48))
	if pGCC != 0 {
		Xsqlite3_value_text(tls, *(*uintptr)(unsafe.Pointer(argv)))
		nVS = Xsqlite3_value_bytes(tls, *(*uintptr)(unsafe.Pointer(argv)))
		*(*int32)(unsafe.Pointer(pGCC + 32)) -= int32(1)
		if (*TGroupConcatCtx)(unsafe.Pointer(pGCC)).FpnSepLengths != 0 {
			if (*TGroupConcatCtx)(unsafe.Pointer(pGCC)).FnAccum > 0 {
				nVS = nVS + *(*int32)(unsafe.Pointer((*TGroupConcatCtx)(unsafe.Pointer(pGCC)).FpnSepLengths))
				libc.X__builtin___memmove_chk(tls, (*TGroupConcatCtx)(unsafe.Pointer(pGCC)).FpnSepLengths, (*TGroupConcatCtx)(unsafe.Pointer(pGCC)).FpnSepLengths+uintptr(1)*4, uint64((*TGroupConcatCtx)(unsafe.Pointer(pGCC)).FnAccum-int32(1))*4, ^t__predefined_size_t(0))
			}
		} else {
			nVS = nVS + (*TGroupConcatCtx)(unsafe.Pointer(pGCC)).FnFirstSepLength
		}
		if nVS >= int32((*TGroupConcatCtx)(unsafe.Pointer(pGCC)).Fstr.FnChar) {
			(*TGroupConcatCtx)(unsafe.Pointer(pGCC)).Fstr.FnChar = uint32(0)
		} else {
			(*TGroupConcatCtx)(unsafe.Pointer(pGCC)).Fstr.FnChar -= uint32(nVS)
			libc.X__builtin___memmove_chk(tls, (*TGroupConcatCtx)(unsafe.Pointer(pGCC)).Fstr.FzText, (*TGroupConcatCtx)(unsafe.Pointer(pGCC)).Fstr.FzText+uintptr(nVS), uint64((*TGroupConcatCtx)(unsafe.Pointer(pGCC)).Fstr.FnChar), ^t__predefined_size_t(0))
		}
		if (*TGroupConcatCtx)(unsafe.Pointer(pGCC)).Fstr.FnChar == 0 {
			(*TGroupConcatCtx)(unsafe.Pointer(pGCC)).Fstr.FmxAlloc = uint32(0)
			Xsqlite3_free(tls, (*TGroupConcatCtx)(unsafe.Pointer(pGCC)).FpnSepLengths)
			(*TGroupConcatCtx)(unsafe.Pointer(pGCC)).FpnSepLengths = uintptr(0)
		}
	}
}

func _incrAggFunctionDepth(tls *libc.TLS, pExpr uintptr, N int32) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var _ TWalker
	if N > 0 {
		*(*[48]byte)(unsafe.Pointer(bp)) = [48]byte{}
		(*(*TWalker)(unsafe.Pointer(bp))).FxExprCallback = __ccgo_fp(_incrAggDepth)
		*(*int32)(unsafe.Add(unsafe.Pointer(&(*(*TWalker)(unsafe.Pointer(bp))).Fu), 0)) = N
		_sqlite3WalkExpr(tls, bp, pExpr)
	}
}

func _isValidSchemaTableName(tls *libc.TLS, zTab uintptr, pTab uintptr, zDb uintptr) (r int32) {
	var zLegacy uintptr
	if Xsqlite3_strnicmp(tls, zTab, __ccgo_ts+7150, int32(7)) != 0 {
		return 0
	}
	zLegacy = (*TTable)(unsafe.Pointer(pTab)).FzName
	if libc.Xstrcmp(tls, zLegacy+7, __ccgo_ts+7158+7) == 0 {
		if _sqlite3StrICmp(tls, zTab+7, __ccgo_ts+7177+7) == 0 {
			return int32(1)
		}
		if zDb == 0 {
			return 0
		}
		if _sqlite3StrICmp(tls, zTab+7, __ccgo_ts+6690+7) == 0 {
			return int32(1)
		}
		if _sqlite3StrICmp(tls, zTab+7, __ccgo_ts+7196+7) == 0 {
			return int32(1)
		}
	} else {
		if _sqlite3StrICmp(tls, zTab+7, __ccgo_ts+7196+7) == 0 {
			return int32(1)
		}
	}
	return 0
}

func _jsonGroupInverse(tls *libc.TLS, ctx uintptr, argc int32, argv uintptr) {
	var c, v2 int8
	var i uint32
	var inStr, nNest int32
	var pStr, z uintptr
	var v3 bool
	inStr = 0
	nNest = 0
	_ = argc
	_ = argv
	pStr = Xsqlite3_aggregate_context(tls, ctx, 0)
	if !(pStr != 0) {
		return
	}
	z = (*TJsonString)(unsafe.Pointer(pStr)).FzBuf
	i = uint32(1)
	for {
		if v3 = uint64(i) < (*TJsonString)(unsafe.Pointer(pStr)).FnUsed; v3 {
			v2 = *(*int8)(unsafe.Pointer(z + uintptr(i)))
			c = v2
		}
		if !(v3 && (int32(v2) != 44 || inStr != 0 || nNest != 0)) {
			break
		}
		if int32(c) == 34 {
			inStr = libc.BoolInt32(!(inStr != 0))
		} else {
			if int32(c) == 92 {
				i = i + 1
			} else {
				if !(inStr != 0) {
					if int32(c) == 123 || int32(c) == 91 {
						nNest = nNest + 1
					}
					if int32(c) == 125 || int32(c) == 93 {
						nNest = nNest - 1
					}
				}
			}
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	if uint64(i) < (*TJsonString)(unsafe.Pointer(pStr)).FnUsed {
		*(*Tu64)(unsafe.Pointer(pStr + 24)) -= uint64(i)
		libc.X__builtin___memmove_chk(tls, z+1, z+uintptr(i+1), (*TJsonString)(unsafe.Pointer(pStr)).FnUsed-1, ^t__predefined_size_t(0))
		*(*int8)(unsafe.Pointer(z + uintptr((*TJsonString)(unsafe.Pointer(pStr)).FnUsed))) = 0
	} else {
		(*TJsonString)(unsafe.Pointer(pStr)).FnUsed = uint64(1)
	}
}

func _lookupName(tls *libc.TLS, pParse uintptr, zDb uintptr, zTab uintptr, pRight uintptr, pNC uintptr, pExpr uintptr) (r int32) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var bRowid, cnt, cntTab, eNewExprOp, hit, i, iCol, j, nSubquery, op, v4 int32
	var db, pEList, pFJMatch, pItem, pMatch, pOrig, pSchema, pSel, pSrcList, pTab, pTopNC, pUpsert, zAs, zCol, zErr, v8 uintptr
	var v5 uint32
	cnt = 0
	cntTab = 0
	nSubquery = 0
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	pMatch = uintptr(0)
	pTopNC = pNC
	pSchema = uintptr(0)
	eNewExprOp = int32(TK_COLUMN)
	pTab = uintptr(0)
	pFJMatch = uintptr(0)
	zCol = *(*uintptr)(unsafe.Pointer(pRight + 8))
	(*TExpr)(unsafe.Pointer(pExpr)).FiTable = -int32(1)
	if zDb != 0 {
		if (*TNameContext)(unsafe.Pointer(pNC)).FncFlags&int32(6) != 0 {
			zDb = uintptr(0)
		} else {
			i = 0
			for {
				if !(i < (*Tsqlite3)(unsafe.Pointer(db)).FnDb) {
					break
				}
				if _sqlite3StrICmp(tls, (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(i)*32))).FzDbSName, zDb) == 0 {
					pSchema = (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(i)*32))).FpSchema
					break
				}
				goto _1
			_1:
				;
				i = i + 1
			}
			if i == (*Tsqlite3)(unsafe.Pointer(db)).FnDb && _sqlite3StrICmp(tls, __ccgo_ts+7210, zDb) == 0 {
				pSchema = (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb))).FpSchema
				zDb = (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb))).FzDbSName
			}
		}
	}
	for cond := true; cond; cond = pNC != 0 {
		pSrcList = (*TNameContext)(unsafe.Pointer(pNC)).FpSrcList
		if pSrcList != 0 {
			i = 0
			pItem = pSrcList + 8
			for {
				if !(i < (*TSrcList)(unsafe.Pointer(pSrcList)).FnSrc) {
					break
				}
				pTab = (*TSrcItem)(unsafe.Pointer(pItem)).FpSTab
				if int32(*(*uint32)(unsafe.Pointer(pItem + 24 + 4))&0x4000>>14) != 0 {
					hit = 0
					pSel = (*TSubquery)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pItem + 72)))).FpSelect
					pEList = (*TSelect)(unsafe.Pointer(pSel)).FpEList
					j = 0
					for {
						if !(j < (*TExprList)(unsafe.Pointer(pEList)).FnExpr) {
							break
						}
						bRowid = 0
						if !(_sqlite3MatchEName(tls, pEList+8+uintptr(j)*32, zCol, zTab, zDb, unsafe.Pointer(&bRowid)) != 0) {
							goto _3
						}
						if bRowid == 0 {
							if cnt > 0 {
								if int32(*(*uint32)(unsafe.Pointer(pItem + 24 + 4))&0x800>>11) == 0 || _sqlite3IdListIndex(tls, *(*uintptr)(unsafe.Pointer(pItem + 64)), zCol) < 0 || pMatch == pItem {
									_sqlite3ExprListDelete(tls, unsafe.Pointer(db), pFJMatch)
									pFJMatch = uintptr(0)
								} else {
									if int32((*TSrcItem)(unsafe.Pointer(pItem)).Ffg.Fjointype)&16 == 0 {
										goto _3
									} else {
										if int32((*TSrcItem)(unsafe.Pointer(pItem)).Ffg.Fjointype)&8 == 0 {
											cnt = 0
											_sqlite3ExprListDelete(tls, unsafe.Pointer(db), pFJMatch)
											pFJMatch = uintptr(0)
										} else {
											_extendFJMatch(tls, pParse, unsafe.Pointer(&pFJMatch), pMatch, (*TExpr)(unsafe.Pointer(pExpr)).FiColumn)
										}
									}
								}
							}
							cnt = cnt + 1
							hit = int32(1)
						} else {
							if cnt > 0 {
								goto _3
							}
						}
						cntTab = cntTab + 1
						pMatch = pItem
						(*TExpr)(unsafe.Pointer(pExpr)).FiColumn = int16(j)
						libc.SetBitFieldPtr16Uint32(pEList+8+uintptr(j)*32+16+4, uint32(1), 6, 0x40)
						if int32(uint32(*(*uint16)(unsafe.Pointer(pEList + 8 + uintptr(j)*32 + 16 + 4))&0x80>>7)) != 0 {
							break
						}
						goto _3
					_3:
						;
						j = j + 1
					}
					if hit != 0 || zTab == 0 {
						goto _2
					}
				}
				if zTab != 0 {
					if zDb != 0 {
						if (*TTable)(unsafe.Pointer(pTab)).FpSchema != pSchema {
							goto _2
						}
						if pSchema == 0 && libc.Xstrcmp(tls, zDb, __ccgo_ts+7215) != 0 {
							goto _2
						}
					}
					if (*TSrcItem)(unsafe.Pointer(pItem)).FzAlias != 0 {
						if _sqlite3StrICmp(tls, zTab, (*TSrcItem)(unsafe.Pointer(pItem)).FzAlias) != 0 {
							goto _2
						}
					} else {
						if _sqlite3StrICmp(tls, zTab, (*TTable)(unsafe.Pointer(pTab)).FzName) != 0 {
							if (*TTable)(unsafe.Pointer(pTab)).Ftnum != 1 {
								goto _2
							}
							if !(_isValidSchemaTableName(tls, zTab, pTab, zDb) != 0) {
								goto _2
							}
						}
					}
					if int32((*TParse)(unsafe.Pointer(pParse)).FeParseMode) >= 2 && (*TSrcItem)(unsafe.Pointer(pItem)).FzAlias != 0 {
						_sqlite3RenameTokenRemap(tls, pParse, uintptr(0), pExpr+64)
					}
				}
				j = _sqlite3ColumnIndex(tls, pTab, zCol)
				if j >= 0 {
					if cnt > 0 {
						if int32(*(*uint32)(unsafe.Pointer(pItem + 24 + 4))&0x800>>11) == 0 || _sqlite3IdListIndex(tls, *(*uintptr)(unsafe.Pointer(pItem + 64)), zCol) < 0 {
							_sqlite3ExprListDelete(tls, unsafe.Pointer(db), pFJMatch)
							pFJMatch = uintptr(0)
						} else {
							if int32((*TSrcItem)(unsafe.Pointer(pItem)).Ffg.Fjointype)&16 == 0 {
								goto _2
							} else {
								if int32((*TSrcItem)(unsafe.Pointer(pItem)).Ffg.Fjointype)&8 == 0 {
									cnt = 0
									_sqlite3ExprListDelete(tls, unsafe.Pointer(db), pFJMatch)
									pFJMatch = uintptr(0)
								} else {
									_extendFJMatch(tls, pParse, unsafe.Pointer(&pFJMatch), pMatch, (*TExpr)(unsafe.Pointer(pExpr)).FiColumn)
								}
							}
						}
					}
					cnt = cnt + 1
					pMatch = pItem
					if j == int32((*TTable)(unsafe.Pointer(pTab)).FiPKey) {
						v4 = -int32(1)
					} else {
						v4 = int32(int16(j))
					}
					(*TExpr)(unsafe.Pointer(pExpr)).FiColumn = int16(v4)
					if int32(*(*uint32)(unsafe.Pointer(pItem + 24 + 4))&0x4000>>14) != 0 {
						_sqlite3SrcItemColumnUsed(tls, pItem, j)
					}
				}
				if 0 == cnt && (*TTable)(unsafe.Pointer(pTab)).FtabFlags&512 == 0 {
					cntTab = cntTab + 1
					pMatch = pItem
				}
				goto _2
			_2:
				;
				i = i + 1
				pItem += 80
			}
			if pMatch != 0 {
				(*TExpr)(unsafe.Pointer(pExpr)).FiTable = (*TSrcItem)(unsafe.Pointer(pMatch)).FiCursor
				*(*uintptr)(unsafe.Pointer(pExpr + 64)) = (*TSrcItem)(unsafe.Pointer(pMatch)).FpSTab
				if int32((*TSrcItem)(unsafe.Pointer(pMatch)).Ffg.Fjointype)&int32(72) != 0 {
					*(*Tu32)(unsafe.Pointer(pExpr + 4)) |= uint32(2097152)
				}
				pSchema = (*TTable)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pExpr + 64)))).FpSchema
			}
		}
		if cnt == 0 && zDb == 0 {
			pTab = uintptr(0)
			if (*TParse)(unsafe.Pointer(pParse)).FpTriggerTab != 0 {
				op = int32((*TParse)(unsafe.Pointer(pParse)).FeTriggerOp)
				if int32(Tbft(*(*uint16)(unsafe.Pointer(pParse + 40))&0x8>>3)) != 0 {
					if (*TNameContext)(unsafe.Pointer(pNC)).FncFlags&1024 != 0 && (zTab == 0 || _sqlite3StrICmp(tls, zTab, (*TTable)(unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).FpTriggerTab)).FzName) == 0 || _isValidSchemaTableName(tls, zTab, (*TParse)(unsafe.Pointer(pParse)).FpTriggerTab, uintptr(0)) != 0) {
						(*TExpr)(unsafe.Pointer(pExpr)).FiTable = libc.BoolInt32(op != 129)
						pTab = (*TParse)(unsafe.Pointer(pParse)).FpTriggerTab
					}
				} else {
					if op != 129 && zTab != 0 && _sqlite3StrICmp(tls, __ccgo_ts+7217, zTab) == 0 {
						(*TExpr)(unsafe.Pointer(pExpr)).FiTable = int32(1)
						pTab = (*TParse)(unsafe.Pointer(pParse)).FpTriggerTab
					} else {
						if op != 128 && zTab != 0 && _sqlite3StrICmp(tls, __ccgo_ts+7221, zTab) == 0 {
							(*TExpr)(unsafe.Pointer(pExpr)).FiTable = 0
							pTab = (*TParse)(unsafe.Pointer(pParse)).FpTriggerTab
						}
					}
				}
			}
			if (*TNameContext)(unsafe.Pointer(pNC)).FncFlags&512 != 0 && zTab != 0 {
				pUpsert = *(*uintptr)(unsafe.Pointer(pNC + 16))
				if pUpsert != 0 && _sqlite3StrICmp(tls, __ccgo_ts+7225, zTab) == 0 {
					pTab = (*(*TSrcItem)(unsafe.Pointer((*TUpsert)(unsafe.Pointer(pUpsert)).FpUpsertSrc + 8))).FpSTab
					(*TExpr)(unsafe.Pointer(pExpr)).FiTable = int32(EXCLUDED_TABLE_NUMBER)
				}
			}
			if pTab != 0 {
				pSchema = (*TTable)(unsafe.Pointer(pTab)).FpSchema
				cntTab = cntTab + 1
				iCol = _sqlite3ColumnIndex(tls, pTab, zCol)
				if iCol >= 0 {
					if int32((*TTable)(unsafe.Pointer(pTab)).FiPKey) == iCol {
						iCol = -int32(1)
					}
				} else {
					if _sqlite3IsRowid(tls, zCol) != 0 && (*TTable)(unsafe.Pointer(pTab)).FtabFlags&512 == 0 {
						iCol = -int32(1)
					} else {
						iCol = int32((*TTable)(unsafe.Pointer(pTab)).FnCol)
					}
				}
				if iCol < int32((*TTable)(unsafe.Pointer(pTab)).FnCol) {
					cnt = cnt + 1
					pMatch = uintptr(0)
					if (*TExpr)(unsafe.Pointer(pExpr)).FiTable == 2 {
						if int32((*TParse)(unsafe.Pointer(pParse)).FeParseMode) >= 2 {
							(*TExpr)(unsafe.Pointer(pExpr)).FiColumn = int16(iCol)
							*(*uintptr)(unsafe.Pointer(pExpr + 64)) = pTab
							eNewExprOp = int32(TK_COLUMN)
						} else {
							(*TExpr)(unsafe.Pointer(pExpr)).FiTable = (*TUpsert)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pNC + 16)))).FregData + int32(_sqlite3TableColumnToStorage(tls, pTab, int16(iCol)))
							eNewExprOp = int32(TK_REGISTER)
						}
					} else {
						*(*uintptr)(unsafe.Pointer(pExpr + 64)) = pTab
						if int32(Tbft(*(*uint16)(unsafe.Pointer(pParse + 40))&0x8>>3)) != 0 {
							eNewExprOp = int32(TK_REGISTER)
							(*TExpr)(unsafe.Pointer(pExpr)).Fop2 = uint8(TK_COLUMN)
							(*TExpr)(unsafe.Pointer(pExpr)).FiColumn = int16(iCol)
							(*TExpr)(unsafe.Pointer(pExpr)).FiTable = *(*int32)(unsafe.Pointer(&(*TNameContext)(unsafe.Pointer(pNC)).FuNC)) + (int32((*TTable)(unsafe.Pointer(pTab)).FnCol)+1)*(*TExpr)(unsafe.Pointer(pExpr)).FiTable + int32(_sqlite3TableColumnToStorage(tls, pTab, int16(iCol))) + 1
						} else {
							(*TExpr)(unsafe.Pointer(pExpr)).FiColumn = int16(iCol)
							eNewExprOp = int32(TK_TRIGGER)
							if iCol < 0 {
								(*TExpr)(unsafe.Pointer(pExpr)).FaffExpr = int8(SQLITE_AFF_INTEGER)
							} else {
								if (*TExpr)(unsafe.Pointer(pExpr)).FiTable == 0 {
									if iCol >= 32 {
										v5 = uint32(0xffffffff)
									} else {
										v5 = uint32(1) << iCol
									}
									*(*Tu32)(unsafe.Pointer(pParse + 232)) |= v5
								} else {
									if iCol >= 32 {
										v5 = uint32(0xffffffff)
									} else {
										v5 = uint32(1) << iCol
									}
									*(*Tu32)(unsafe.Pointer(pParse + 236)) |= v5
								}
							}
						}
					}
				}
			}
		}
		if cnt == 0 && cntTab >= 1 && pMatch != 0 && (*TNameContext)(unsafe.Pointer(pNC)).FncFlags&int32(40) == 0 && _sqlite3IsRowid(tls, zCol) != 0 && ((*TTable)(unsafe.Pointer((*TSrcItem)(unsafe.Pointer(pMatch)).FpSTab)).FtabFlags&512 == 0 || int32(*(*uint32)(unsafe.Pointer(pMatch + 24 + 4))&0x4000>>14) != 0) {
			cnt = cntTab
			if int32(*(*uint32)(unsafe.Pointer(pMatch + 24 + 4))&0x4000>>14) == 0 {
				(*TExpr)(unsafe.Pointer(pExpr)).FiColumn = int16(-int32(1))
			}
			(*TExpr)(unsafe.Pointer(pExpr)).FaffExpr = int8(SQLITE_AFF_INTEGER)
		}
		if cnt == 0 && (*TNameContext)(unsafe.Pointer(pNC)).FncFlags&128 != 0 && zTab == 0 {
			pEList = *(*uintptr)(unsafe.Pointer(pNC + 16))
			j = 0
			for {
				if !(j < (*TExprList)(unsafe.Pointer(pEList)).FnExpr) {
					break
				}
				zAs = (*(*TExprList_item)(unsafe.Pointer(pEList + 8 + uintptr(j)*32))).FzEName
				if int32(uint32(*(*uint16)(unsafe.Pointer(pEList + 8 + uintptr(j)*32 + 16 + 4))&0x3>>0)) == ENAME_NAME && Xsqlite3_stricmp(tls, zAs, zCol) == 0 {
					pOrig = (*(*TExprList_item)(unsafe.Pointer(pEList + 8 + uintptr(j)*32))).FpExpr
					if (*TNameContext)(unsafe.Pointer(pNC)).FncFlags&1 == 0 && (*TExpr)(unsafe.Pointer(pOrig)).Fflags&uint32(16) != 0 {
						_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+7234, libc.VaList(bp+8, zAs))
						return int32(WRC_Abort)
					}
					if (*TExpr)(unsafe.Pointer(pOrig)).Fflags&uint32(32768) != 0 && ((*TNameContext)(unsafe.Pointer(pNC)).FncFlags&16384 == 0 || pNC != pTopNC) {
						_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+7265, libc.VaList(bp+8, zAs))
						return int32(WRC_Abort)
					}
					if _sqlite3ExprVectorSize(tls, pOrig) != 1 {
						_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+7302, 0)
						return int32(WRC_Abort)
					}
					_resolveAlias(tls, pParse, pEList, j, pExpr, nSubquery)
					cnt = int32(1)
					pMatch = uintptr(0)
					if int32((*TParse)(unsafe.Pointer(pParse)).FeParseMode) >= 2 {
						_sqlite3RenameTokenRemap(tls, pParse, uintptr(0), pExpr)
					}
					goto lookupname_end
				}
				goto _7
			_7:
				;
				j = j + 1
			}
		}
		if cnt != 0 {
			break
		}
		pNC = (*TNameContext)(unsafe.Pointer(pNC)).FpNext
		nSubquery = nSubquery + 1
	}
	if cnt == 0 && zTab == 0 {
		if (*TExpr)(unsafe.Pointer(pExpr)).Fflags&uint32(128) != 0 && _areDoubleQuotedStringsEnabled(tls, db, pTopNC) != 0 {
			Xsqlite3_log(tls, int32(SQLITE_WARNING), __ccgo_ts+7320, libc.VaList(bp+8, zCol))
			(*TExpr)(unsafe.Pointer(pExpr)).Fop = uint8(TK_STRING)
			*(*[8]byte)(unsafe.Pointer(pExpr + 64)) = [8]byte{}
			return int32(WRC_Prune)
		}
		if _sqlite3ExprIdToTrueFalse(tls, pExpr) != 0 {
			return int32(WRC_Prune)
		}
	}
	if cnt != 1 {
		if pFJMatch != 0 {
			if (*TExprList)(unsafe.Pointer(pFJMatch)).FnExpr == cnt-1 {
				if (*TExpr)(unsafe.Pointer(pExpr)).Fflags&uint32(8388608) != 0 {
					*(*Tu32)(unsafe.Pointer(pExpr + 4)) &= uint32(4286578687)
				} else {
					_sqlite3ExprDelete(tls, unsafe.Pointer(db), (*TExpr)(unsafe.Pointer(pExpr)).FpLeft)
					(*TExpr)(unsafe.Pointer(pExpr)).FpLeft = uintptr(0)
					_sqlite3ExprDelete(tls, unsafe.Pointer(db), (*TExpr)(unsafe.Pointer(pExpr)).FpRight)
					(*TExpr)(unsafe.Pointer(pExpr)).FpRight = uintptr(0)
				}
				_extendFJMatch(tls, pParse, unsafe.Pointer(&pFJMatch), pMatch, (*TExpr)(unsafe.Pointer(pExpr)).FiColumn)
				(*TExpr)(unsafe.Pointer(pExpr)).Fop = uint8(TK_FUNCTION)
				*(*uintptr)(unsafe.Pointer(pExpr + 8)) = __ccgo_ts + 7355
				*(*uintptr)(unsafe.Pointer(pExpr + 32)) = pFJMatch
				(*TExpr)(unsafe.Pointer(pExpr)).FaffExpr = int8(SQLITE_AFF_DEFER)
				cnt = int32(1)
				goto lookupname_end
			} else {
				_sqlite3ExprListDelete(tls, unsafe.Pointer(db), pFJMatch)
				pFJMatch = uintptr(0)
			}
		}
		if cnt == 0 {
			v8 = __ccgo_ts + 7364
		} else {
			v8 = __ccgo_ts + 7379
		}
		zErr = v8
		if zDb != 0 {
			_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+7401, libc.VaList(bp+8, zErr, zDb, zTab, zCol))
		} else {
			if zTab != 0 {
				_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+7414, libc.VaList(bp+8, zErr, zTab, zCol))
			} else {
				if cnt == 0 && (*TExpr)(unsafe.Pointer(pRight)).Fflags&uint32(128) != 0 {
					_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+7424, libc.VaList(bp+8, zErr, zCol))
				} else {
					_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+7485, libc.VaList(bp+8, zErr, zCol))
				}
			}
		}
		_sqlite3RecordErrorOffsetOfExpr(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, pExpr)
		libc.SetBitFieldPtr16Uint32(pParse+40, uint32(1), 8, 0x100)
		(*TNameContext)(unsafe.Pointer(pTopNC)).FnNcErr = (*TNameContext)(unsafe.Pointer(pTopNC)).FnNcErr + 1
		eNewExprOp = int32(TK_NULL)
	}
	if !((*TExpr)(unsafe.Pointer(pExpr)).Fflags&uint32(8454144) != uint32(0)) {
		_sqlite3ExprDelete(tls, unsafe.Pointer(db), (*TExpr)(unsafe.Pointer(pExpr)).FpLeft)
		(*TExpr)(unsafe.Pointer(pExpr)).FpLeft = uintptr(0)
		_sqlite3ExprDelete(tls, unsafe.Pointer(db), (*TExpr)(unsafe.Pointer(pExpr)).FpRight)
		(*TExpr)(unsafe.Pointer(pExpr)).FpRight = uintptr(0)
		*(*Tu32)(unsafe.Pointer(pExpr + 4)) |= uint32(8388608)
	}
	if pMatch != 0 {
		if int32((*TExpr)(unsafe.Pointer(pExpr)).FiColumn) >= 0 {
			*(*TBitmask)(unsafe.Pointer(pMatch + 40)) |= _sqlite3ExprColUsed(tls, pExpr)
		} else {
			libc.SetBitFieldPtr32Uint32(pMatch+24+4, uint32(1), 15, 0x8000)
		}
	}
	(*TExpr)(unsafe.Pointer(pExpr)).Fop = uint8(eNewExprOp)
	goto lookupname_end
lookupname_end:
	;
	if cnt == 1 {
		if (*Tsqlite3)(unsafe.Pointer(db)).FxAuth != 0 {
			if pFJMatch != 0 {
				i = 0
				for {
					if !(i < (*TExprList)(unsafe.Pointer(pFJMatch)).FnExpr) {
						break
					}
					_sqlite3AuthRead(tls, pParse, (*(*TExprList_item)(unsafe.Pointer(pFJMatch + 8 + uintptr(i)*32))).FpExpr, pSchema, (*TNameContext)(unsafe.Pointer(pNC)).FpSrcList)
					goto _9
				_9:
					;
					i = i + 1
				}
			} else {
				if int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 168 || int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 78 {
					_sqlite3AuthRead(tls, pParse, pExpr, pSchema, (*TNameContext)(unsafe.Pointer(pNC)).FpSrcList)
				}
			}
		}
		for {
			(*TNameContext)(unsafe.Pointer(pTopNC)).FnRef = (*TNameContext)(unsafe.Pointer(pTopNC)).FnRef + 1
			if pTopNC == pNC {
				break
			}
			pTopNC = (*TNameContext)(unsafe.Pointer(pTopNC)).FpNext
			goto _10
		_10:
		}
		return int32(WRC_Prune)
	} else {
		return int32(WRC_Abort)
	}
	return r
}

func _newDatabase(tls *libc.TLS, pBt uintptr) (r int32) {
	var data, pP1, v1 uintptr
	var rc int32
	if (*TBtShared)(unsafe.Pointer(pBt)).FnPage > 0 {
		return SQLITE_OK
	}
	pP1 = (*TBtShared)(unsafe.Pointer(pBt)).FpPage1
	data = (*TMemPage)(unsafe.Pointer(pP1)).FaData
	rc = _sqlite3PagerWrite(tls, (*TMemPage)(unsafe.Pointer(pP1)).FpDbPage)
	if rc != 0 {
		return rc
	}
	libc.X__builtin___memcpy_chk(tls, data, uintptr(unsafe.Pointer(&_zMagicHeader)), uint64(16), ^t__predefined_size_t(0))
	*(*uint8)(unsafe.Pointer(data + 16)) = uint8((*TBtShared)(unsafe.Pointer(pBt)).FpageSize >> int32(8) & uint32(255))
	*(*uint8)(unsafe.Pointer(data + 17)) = uint8((*TBtShared)(unsafe.Pointer(pBt)).FpageSize >> int32(16) & uint32(255))
	*(*uint8)(unsafe.Pointer(data + 18)) = uint8(1)
	*(*uint8)(unsafe.Pointer(data + 19)) = uint8(1)
	*(*uint8)(unsafe.Pointer(data + 20)) = uint8((*TBtShared)(unsafe.Pointer(pBt)).FpageSize - (*TBtShared)(unsafe.Pointer(pBt)).FusableSize)
	*(*uint8)(unsafe.Pointer(data + 21)) = uint8(64)
	*(*uint8)(unsafe.Pointer(data + 22)) = uint8(32)
	*(*uint8)(unsafe.Pointer(data + 23)) = uint8(32)
	libc.X__builtin___memset_chk(tls, data+24, 0, uint64(76), ^t__predefined_size_t(0))
	_zeroPage(tls, pP1, int32(13))
	v1 = pBt + 40
	*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) | int32(2))
	_sqlite3Put4byte(tls, unsafe.Pointer(data+uintptr(52)), uint32((*TBtShared)(unsafe.Pointer(pBt)).FautoVacuum))
	_sqlite3Put4byte(tls, unsafe.Pointer(data+uintptr(64)), uint32((*TBtShared)(unsafe.Pointer(pBt)).FincrVacuum))
	(*TBtShared)(unsafe.Pointer(pBt)).FnPage = uint32(1)
	*(*uint8)(unsafe.Pointer(data + 31)) = uint8(1)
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
		rc = _sqlite3_blob_open__ccgo_gp(tls, (*TRtree)(unsafe.Pointer(pRtree)).Fdb, (*TRtree)(unsafe.Pointer(pRtree)).FzDb, (*TRtree)(unsafe.Pointer(pRtree)).FzNodeName, __ccgo_ts+27956, iNode, 0, unsafe.Pointer(pRtree+120))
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

func _nodeDeleteCell(tls *libc.TLS, pRtree uintptr, pNode uintptr, iCell int32) {
	var nByte int32
	var pDst, pSrc uintptr
	pDst = (*TRtreeNode)(unsafe.Pointer(pNode)).FzData + uintptr(int32(4)+int32((*TRtree)(unsafe.Pointer(pRtree)).FnBytesPerCell)*iCell)
	pSrc = pDst + uintptr((*TRtree)(unsafe.Pointer(pRtree)).FnBytesPerCell)
	nByte = (_readInt16(tls, (*TRtreeNode)(unsafe.Pointer(pNode)).FzData+2) - iCell - 1) * int32((*TRtree)(unsafe.Pointer(pRtree)).FnBytesPerCell)
	libc.X__builtin___memmove_chk(tls, pDst, pSrc, uint64(nByte), ^t__predefined_size_t(0))
	_writeInt16(tls, (*TRtreeNode)(unsafe.Pointer(pNode)).FzData+2, _readInt16(tls, (*TRtreeNode)(unsafe.Pointer(pNode)).FzData+2)-1)
	(*TRtreeNode)(unsafe.Pointer(pNode)).FisDirty = int32(1)
}

func _nodeNew(tls *libc.TLS, pRtree uintptr, pParent uintptr) (r uintptr) {
	var pNode uintptr
	pNode = Xsqlite3_malloc64(tls, uint64(uint64(40)+uint64((*TRtree)(unsafe.Pointer(pRtree)).FiNodeSize)))
	if pNode != 0 {
		libc.X__builtin___memset_chk(tls, pNode, 0, uint64(40)+uint64((*TRtree)(unsafe.Pointer(pRtree)).FiNodeSize), ^t__predefined_size_t(0))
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
	libc.X__builtin___memset_chk(tls, (*TRtreeNode)(unsafe.Pointer(p)).FzData+2, 0, uint64((*TRtree)(unsafe.Pointer(pRtree)).FiNodeSize-2), ^t__predefined_size_t(0))
	(*TRtreeNode)(unsafe.Pointer(p)).FisDirty = int32(1)
}

func _notValidImpl(tls *libc.TLS, pParse uintptr, pNC uintptr, zMsg uintptr, pExpr uintptr, pError uintptr) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var zIn uintptr
	zIn = __ccgo_ts + 7492
	if (*TNameContext)(unsafe.Pointer(pNC)).FncFlags&32 != 0 {
		zIn = __ccgo_ts + 7520
	} else {
		if (*TNameContext)(unsafe.Pointer(pNC)).FncFlags&4 != 0 {
			zIn = __ccgo_ts + 7538
		} else {
			if (*TNameContext)(unsafe.Pointer(pNC)).FncFlags&8 != 0 {
				zIn = __ccgo_ts + 7556
			}
		}
	}
	_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+7574, libc.VaList(bp+8, zMsg, zIn))
	if pExpr != 0 {
		(*TExpr)(unsafe.Pointer(pExpr)).Fop = uint8(TK_NULL)
	}
	_sqlite3RecordErrorOffsetOfExpr(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, pError)
}

func _ntileStepFunc(tls *libc.TLS, pCtx uintptr, nArg int32, apArg uintptr) {
	var p uintptr
	_ = nArg
	p = Xsqlite3_aggregate_context(tls, pCtx, int32(24))
	if p != 0 {
		if (*TNtileCtx)(unsafe.Pointer(p)).FnTotal == 0 {
			(*TNtileCtx)(unsafe.Pointer(p)).FnParam = Xsqlite3_value_int64(tls, *(*uintptr)(unsafe.Pointer(apArg)))
			if (*TNtileCtx)(unsafe.Pointer(p)).FnParam <= 0 {
				Xsqlite3_result_error(tls, pCtx, __ccgo_ts+24768, -int32(1))
			}
		}
		(*TNtileCtx)(unsafe.Pointer(p)).FnTotal = (*TNtileCtx)(unsafe.Pointer(p)).FnTotal + 1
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
	libc.X__builtin___memset_chk(tls, aNew+uintptr(nCurrent)*56, 0, uint64(nSavepoint-nCurrent)*56, ^t__predefined_size_t(0))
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

func _pragmaVtabOpen(tls *libc.TLS, pVtab uintptr, ppCursor uintptr) (r int32) {
	var pCsr uintptr
	pCsr = Xsqlite3_malloc(tls, int32(40))
	if pCsr == 0 {
		return int32(SQLITE_NOMEM)
	}
	*(*[40]byte)(unsafe.Pointer(pCsr)) = [40]byte{}
	(*TPragmaVtabCursor)(unsafe.Pointer(pCsr)).Fbase.FpVtab = pVtab
	*(*uintptr)(unsafe.Pointer(ppCursor)) = pCsr
	return SQLITE_OK
}

func _renameWalkWith(tls *libc.TLS, pWalker uintptr, pSelect uintptr) {
	bp := tls.Alloc(64)
	defer tls.Free(64)
	var i int32
	var p, pCopy, pParse, pWith uintptr
	var _ TNameContext
	pWith = (*TSelect)(unsafe.Pointer(pSelect)).FpWith
	if pWith != 0 {
		pParse = (*TWalker)(unsafe.Pointer(pWalker)).FpParse
		pCopy = uintptr(0)
		if (*TSelect)(unsafe.Pointer((*(*TCte)(unsafe.Pointer(pWith + 16))).FpSelect)).FselFlags&64 == 0 {
			pCopy = _sqlite3WithDup(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, pWith)
			pCopy = _sqlite3WithPush(tls, pParse, pCopy, uint8(1))
		}
		i = 0
		for {
			if !(i < (*TWith)(unsafe.Pointer(pWith)).FnCte) {
				break
			}
			p = (*(*TCte)(unsafe.Pointer(pWith + 16 + uintptr(i)*48))).FpSelect
			*(*[56]byte)(unsafe.Pointer(bp)) = [56]byte{}
			(*(*TNameContext)(unsafe.Pointer(bp))).FpParse = pParse
			if pCopy != 0 {
				_sqlite3SelectPrep(tls, (*(*TNameContext)(unsafe.Pointer(bp))).FpParse, p, bp)
			}
			if (*Tsqlite3)(unsafe.Pointer((*TParse)(unsafe.Pointer((*(*TNameContext)(unsafe.Pointer(bp))).FpParse)).Fdb)).FmallocFailed != 0 {
				return
			}
			_sqlite3WalkSelect(tls, pWalker, p)
			_sqlite3RenameExprlistUnmap(tls, pParse, (*(*TCte)(unsafe.Pointer(pWith + 16 + uintptr(i)*48))).FpCols)
			goto _1
		_1:
			;
			i = i + 1
		}
		if pCopy != 0 && (*TParse)(unsafe.Pointer(pParse)).FpWith == pCopy {
			(*TParse)(unsafe.Pointer(pParse)).FpWith = (*TWith)(unsafe.Pointer(pCopy)).FpOuter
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

func _resolveAlias(tls *libc.TLS, pParse uintptr, pEList uintptr, iCol int32, pExpr uintptr, nSubquery int32) {
	bp := tls.Alloc(80)
	defer tls.Free(80)
	var db, pDup, pOrig uintptr
	var _ TExpr
	pOrig = (*(*TExprList_item)(unsafe.Pointer(pEList + 8 + uintptr(iCol)*32))).FpExpr
	if (*TExpr)(unsafe.Pointer(pExpr)).FpAggInfo != 0 {
		return
	}
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	pDup = _sqlite3ExprDup(tls, db, pOrig, 0)
	if (*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed != 0 {
		_sqlite3ExprDelete(tls, unsafe.Pointer(db), pDup)
		pDup = uintptr(0)
	} else {
		_incrAggFunctionDepth(tls, pDup, nSubquery)
		if int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 114 {
			pDup = _sqlite3ExprAddCollateString(tls, pParse, pDup, *(*uintptr)(unsafe.Pointer(pExpr + 8)))
		}
		libc.X__builtin___memcpy_chk(tls, bp, pDup, uint64(72), ^t__predefined_size_t(0))
		libc.X__builtin___memcpy_chk(tls, pDup, pExpr, uint64(72), ^t__predefined_size_t(0))
		libc.X__builtin___memcpy_chk(tls, pExpr, bp, uint64(72), ^t__predefined_size_t(0))
		if (*TExpr)(unsafe.Pointer(pExpr)).Fflags&uint32(16777216) != 0 {
			if *(*uintptr)(unsafe.Pointer(pExpr + 64)) != 0 {
				(*TWindow)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pExpr + 64)))).FpOwner = pExpr
			}
		}
		_sqlite3ExprDeferredDelete(tls, pParse, pDup)
	}
}

func _resolveExprStep(tls *libc.TLS, pWalker uintptr, pExpr uintptr) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var anRef [8]int32
	var auth, i, is_agg, n, nLeft, nRef, nRight, no_such_func, rc, savedAllowFlags, wrong_num_args, v5 int32
	var enc Tu8
	var p, pDef, pItem, pLeft, pList, pNC, pNC2, pParse, pRight, pRight1, pSel, pSrcList, pWin, zDb, zId, zTable, zType, v4 uintptr
	pNC = *(*uintptr)(unsafe.Pointer(pWalker + 40))
	pParse = (*TNameContext)(unsafe.Pointer(pNC)).FpParse
	switch int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) {
	case int32(TK_ROW):
		pSrcList = (*TNameContext)(unsafe.Pointer(pNC)).FpSrcList
		pItem = pSrcList + 8
		(*TExpr)(unsafe.Pointer(pExpr)).Fop = uint8(TK_COLUMN)
		*(*uintptr)(unsafe.Pointer(pExpr + 64)) = (*TSrcItem)(unsafe.Pointer(pItem)).FpSTab
		(*TExpr)(unsafe.Pointer(pExpr)).FiTable = (*TSrcItem)(unsafe.Pointer(pItem)).FiCursor
		(*TExpr)(unsafe.Pointer(pExpr)).FiColumn = (*TExpr)(unsafe.Pointer(pExpr)).FiColumn - 1
		(*TExpr)(unsafe.Pointer(pExpr)).FaffExpr = int8(SQLITE_AFF_INTEGER)
		break
		fallthrough
	case int32(TK_NOTNULL):
		fallthrough
	case int32(TK_ISNULL):
		i = 0
		p = pNC
		for {
			if !(p != 0 && i < int32(uint64(32)/uint64(4))) {
				break
			}
			anRef[i] = (*TNameContext)(unsafe.Pointer(p)).FnRef
			goto _1
		_1:
			;
			p = (*TNameContext)(unsafe.Pointer(p)).FpNext
			i = i + 1
		}
		_sqlite3WalkExpr(tls, pWalker, (*TExpr)(unsafe.Pointer(pExpr)).FpLeft)
		if int32((*TParse)(unsafe.Pointer(pParse)).FeParseMode) >= 2 {
			return int32(WRC_Prune)
		}
		if _sqlite3ExprCanBeNull(tls, (*TExpr)(unsafe.Pointer(pExpr)).FpLeft) != 0 {
			return int32(WRC_Prune)
		}
		i = 0
		p = pNC
		for {
			if !(p != 0) {
				break
			}
			if (*TNameContext)(unsafe.Pointer(p)).FncFlags&1048576 == 0 {
				return int32(WRC_Prune)
			}
			goto _2
		_2:
			;
			p = (*TNameContext)(unsafe.Pointer(p)).FpNext
			i = i + 1
		}
		*(*int32)(unsafe.Pointer(&(*TExpr)(unsafe.Pointer(pExpr)).Fu)) = libc.BoolInt32(int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 52)
		*(*Tu32)(unsafe.Pointer(pExpr + 4)) |= uint32(EP_IntValue)
		(*TExpr)(unsafe.Pointer(pExpr)).Fop = uint8(TK_INTEGER)
		i = 0
		p = pNC
		for {
			if !(p != 0 && i < int32(uint64(32)/uint64(4))) {
				break
			}
			(*TNameContext)(unsafe.Pointer(p)).FnRef = anRef[i]
			goto _3
		_3:
			;
			p = (*TNameContext)(unsafe.Pointer(p)).FpNext
			i = i + 1
		}
		_sqlite3ExprDelete(tls, unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb), (*TExpr)(unsafe.Pointer(pExpr)).FpLeft)
		(*TExpr)(unsafe.Pointer(pExpr)).FpLeft = uintptr(0)
		return int32(WRC_Prune)
		fallthrough
	case int32(TK_ID):
		fallthrough
	case int32(TK_DOT):
		if int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 60 {
			zDb = uintptr(0)
			zTable = uintptr(0)
			pRight = pExpr
		} else {
			pLeft = (*TExpr)(unsafe.Pointer(pExpr)).FpLeft
			if (*TNameContext)(unsafe.Pointer(pNC)).FncFlags&int32(40) != 0 {
				_notValidImpl(tls, pParse, pNC, __ccgo_ts+7594, uintptr(0), pExpr)
			}
			pRight = (*TExpr)(unsafe.Pointer(pExpr)).FpRight
			if int32((*TExpr)(unsafe.Pointer(pRight)).Fop) == 60 {
				zDb = uintptr(0)
			} else {
				zDb = *(*uintptr)(unsafe.Pointer(pLeft + 8))
				pLeft = (*TExpr)(unsafe.Pointer(pRight)).FpLeft
				pRight = (*TExpr)(unsafe.Pointer(pRight)).FpRight
			}
			zTable = *(*uintptr)(unsafe.Pointer(pLeft + 8))
			if int32((*TParse)(unsafe.Pointer(pParse)).FeParseMode) >= 2 {
				_sqlite3RenameTokenRemap(tls, pParse, pExpr, pRight)
				_sqlite3RenameTokenRemap(tls, pParse, pExpr+64, pLeft)
			}
		}
		return _lookupName(tls, pParse, zDb, zTable, pRight, pNC, pExpr)
		fallthrough
	case int32(TK_FUNCTION):
		no_such_func = 0
		wrong_num_args = 0
		is_agg = 0
		enc = (*Tsqlite3)(unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb)).Fenc
		savedAllowFlags = (*TNameContext)(unsafe.Pointer(pNC)).FncFlags & int32(16385)
		if (*TExpr)(unsafe.Pointer(pExpr)).Fflags&uint32(16777216) != 0 && int32((*TWindow)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pExpr + 64)))).FeFrmType) != 167 {
			v4 = *(*uintptr)(unsafe.Pointer(pExpr + 64))
		} else {
			v4 = uintptr(0)
		}
		pWin = v4
		pList = *(*uintptr)(unsafe.Pointer(pExpr + 32))
		if pList != 0 {
			v5 = (*TExprList)(unsafe.Pointer(pList)).FnExpr
		} else {
			v5 = 0
		}
		n = v5
		zId = *(*uintptr)(unsafe.Pointer(pExpr + 8))
		pDef = _sqlite3FindFunction(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, zId, n, enc, uint8(0))
		if pDef == 0 {
			pDef = _sqlite3FindFunction(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, zId, -int32(2), enc, uint8(0))
			if pDef == 0 {
				no_such_func = int32(1)
			} else {
				wrong_num_args = int32(1)
			}
		} else {
			is_agg = libc.BoolInt32((*TFuncDef)(unsafe.Pointer(pDef)).FxFinalize != 0)
			if (*TFuncDef)(unsafe.Pointer(pDef)).FfuncFlags&1024 != 0 {
				*(*Tu32)(unsafe.Pointer(pExpr + 4)) |= uint32(524288)
				if n == 2 {
					(*TExpr)(unsafe.Pointer(pExpr)).FiTable = _exprProbability(tls, (*(*TExprList_item)(unsafe.Pointer(pList + 8 + 1*32))).FpExpr)
					if (*TExpr)(unsafe.Pointer(pExpr)).FiTable < 0 {
						_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+7611, libc.VaList(bp+8, pExpr))
						(*TNameContext)(unsafe.Pointer(pNC)).FnNcErr = (*TNameContext)(unsafe.Pointer(pNC)).FnNcErr + 1
					}
				} else {
					if int32(*(*int8)(unsafe.Pointer((*TFuncDef)(unsafe.Pointer(pDef)).FzName))) == 117 {
						v5 = int32(8388608)
					} else {
						v5 = int32(125829120)
					}
					(*TExpr)(unsafe.Pointer(pExpr)).FiTable = v5
				}
			}
			auth = _sqlite3AuthCheck(tls, pParse, int32(SQLITE_FUNCTION), uintptr(0), (*TFuncDef)(unsafe.Pointer(pDef)).FzName, uintptr(0))
			if auth != SQLITE_OK {
				if auth == 1 {
					_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+7675, libc.VaList(bp+8, pExpr))
					(*TNameContext)(unsafe.Pointer(pNC)).FnNcErr = (*TNameContext)(unsafe.Pointer(pNC)).FnNcErr + 1
				}
				(*TExpr)(unsafe.Pointer(pExpr)).Fop = uint8(TK_NULL)
				return int32(WRC_Prune)
			}
			if (*TFuncDef)(unsafe.Pointer(pDef)).FfuncFlags&1048576 != 0 || (*TExpr)(unsafe.Pointer(pExpr)).Fflags&uint32(2147483648) != 0 {
				_resolveSetExprSubtypeArg(tls, pList)
			}
			if (*TFuncDef)(unsafe.Pointer(pDef)).FfuncFlags&uint32(10240) != 0 {
				*(*Tu32)(unsafe.Pointer(pExpr + 4)) |= uint32(1048576)
			}
			if (*TFuncDef)(unsafe.Pointer(pDef)).FfuncFlags&2048 == 0 {
				if (*TNameContext)(unsafe.Pointer(pNC)).FncFlags&int32(42) != 0 {
					_notValidImpl(tls, pParse, pNC, __ccgo_ts+7711, uintptr(0), pExpr)
				}
			} else {
				(*TExpr)(unsafe.Pointer(pExpr)).Fop2 = uint8((*TNameContext)(unsafe.Pointer(pNC)).FncFlags & 46)
			}
			if (*TFuncDef)(unsafe.Pointer(pDef)).FfuncFlags&262144 != 0 && int32((*TParse)(unsafe.Pointer(pParse)).Fnested) == 0 && (*Tsqlite3)(unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb)).FmDbFlags&32 == 0 {
				no_such_func = int32(2)
				pDef = uintptr(0)
			} else {
				if (*TFuncDef)(unsafe.Pointer(pDef)).FfuncFlags&uint32(2621440) != 0 && !(int32((*TParse)(unsafe.Pointer(pParse)).FeParseMode) >= int32(2)) {
					if (*TNameContext)(unsafe.Pointer(pNC)).FncFlags&262144 != 0 {
						*(*Tu32)(unsafe.Pointer(pExpr + 4)) |= uint32(1073741824)
					}
					_sqlite3ExprFunctionUsable(tls, pParse, pExpr, pDef)
				}
			}
		}
		if 0 == libc.BoolInt32(int32((*TParse)(unsafe.Pointer(pParse)).FeParseMode) >= 2) {
			if pDef != 0 && (*TFuncDef)(unsafe.Pointer(pDef)).FxValue == 0 && pWin != 0 {
				_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+7739, libc.VaList(bp+8, pExpr))
				(*TNameContext)(unsafe.Pointer(pNC)).FnNcErr = (*TNameContext)(unsafe.Pointer(pNC)).FnNcErr + 1
			} else {
				if is_agg != 0 && (*TNameContext)(unsafe.Pointer(pNC)).FncFlags&1 == 0 || is_agg != 0 && (*TFuncDef)(unsafe.Pointer(pDef)).FfuncFlags&65536 != 0 && !(pWin != 0) || is_agg != 0 && pWin != 0 && (*TNameContext)(unsafe.Pointer(pNC)).FncFlags&16384 == 0 {
					if (*TFuncDef)(unsafe.Pointer(pDef)).FfuncFlags&65536 != 0 || pWin != 0 {
						zType = __ccgo_ts + 7782
					} else {
						zType = __ccgo_ts + 7789
					}
					_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+7799, libc.VaList(bp+8, zType, pExpr))
					(*TNameContext)(unsafe.Pointer(pNC)).FnNcErr = (*TNameContext)(unsafe.Pointer(pNC)).FnNcErr + 1
					is_agg = 0
				} else {
					if no_such_func != 0 && (int32((*Tsqlite3)(unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb)).Finit1.Fbusy) == 0 || no_such_func == 2 && int32((*Tsqlite3)(unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb)).Finit1.Fbusy) == 2) {
						_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+7827, libc.VaList(bp+8, pExpr))
						(*TNameContext)(unsafe.Pointer(pNC)).FnNcErr = (*TNameContext)(unsafe.Pointer(pNC)).FnNcErr + 1
					} else {
						if wrong_num_args != 0 {
							_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+7849, libc.VaList(bp+8, pExpr))
							(*TNameContext)(unsafe.Pointer(pNC)).FnNcErr = (*TNameContext)(unsafe.Pointer(pNC)).FnNcErr + 1
						} else {
							if is_agg == 0 && (*TExpr)(unsafe.Pointer(pExpr)).Fflags&uint32(16777216) != 0 {
								_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+7893, libc.VaList(bp+8, pExpr))
								(*TNameContext)(unsafe.Pointer(pNC)).FnNcErr = (*TNameContext)(unsafe.Pointer(pNC)).FnNcErr + 1
							} else {
								if is_agg == 0 && (*TExpr)(unsafe.Pointer(pExpr)).FpLeft != 0 {
									_sqlite3ExprOrderByAggregateError(tls, pParse, pExpr)
									(*TNameContext)(unsafe.Pointer(pNC)).FnNcErr = (*TNameContext)(unsafe.Pointer(pNC)).FnNcErr + 1
								}
							}
						}
					}
				}
			}
			if is_agg != 0 {
				if !(pWin != 0) {
					v5 = int32(NC_AllowAgg)
				} else {
					v5 = 0
				}
				*(*int32)(unsafe.Pointer(pNC + 40)) &= ^(int32(16384) | v5)
			}
		} else {
			if (*TExpr)(unsafe.Pointer(pExpr)).Fflags&uint32(16777216) != 0 || (*TExpr)(unsafe.Pointer(pExpr)).FpLeft != 0 {
				is_agg = int32(1)
			}
		}
		_sqlite3WalkExprList(tls, pWalker, pList)
		if is_agg != 0 {
			if (*TExpr)(unsafe.Pointer(pExpr)).FpLeft != 0 {
				_sqlite3WalkExprList(tls, pWalker, *(*uintptr)(unsafe.Pointer((*TExpr)(unsafe.Pointer(pExpr)).FpLeft + 32)))
			}
			if pWin != 0 && (*TParse)(unsafe.Pointer(pParse)).FnErr == 0 {
				pSel = (*TNameContext)(unsafe.Pointer(pNC)).FpWinSelect
				if libc.BoolInt32(int32((*TParse)(unsafe.Pointer(pParse)).FeParseMode) >= 2) == 0 {
					if pSel != 0 {
						v4 = (*TSelect)(unsafe.Pointer(pSel)).FpWinDefn
					} else {
						v4 = uintptr(0)
					}
					_sqlite3WindowUpdate(tls, pParse, v4, pWin, pDef)
					if (*Tsqlite3)(unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb)).FmallocFailed != 0 {
						break
					}
				}
				_sqlite3WalkExprList(tls, pWalker, (*TWindow)(unsafe.Pointer(pWin)).FpPartition)
				_sqlite3WalkExprList(tls, pWalker, (*TWindow)(unsafe.Pointer(pWin)).FpOrderBy)
				_sqlite3WalkExpr(tls, pWalker, (*TWindow)(unsafe.Pointer(pWin)).FpFilter)
				_sqlite3WindowLink(tls, pSel, pWin)
				*(*int32)(unsafe.Pointer(pNC + 40)) |= int32(NC_HasWin)
			} else {
				(*TExpr)(unsafe.Pointer(pExpr)).Fop = uint8(TK_AGG_FUNCTION)
				(*TExpr)(unsafe.Pointer(pExpr)).Fop2 = uint8(0)
				if (*TExpr)(unsafe.Pointer(pExpr)).Fflags&uint32(16777216) != 0 {
					_sqlite3WalkExpr(tls, pWalker, (*TWindow)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pExpr + 64)))).FpFilter)
				}
				pNC2 = pNC
				for pNC2 != 0 && _sqlite3ReferencesSrcList(tls, pParse, pExpr, (*TNameContext)(unsafe.Pointer(pNC2)).FpSrcList) == 0 {
					v4 = pExpr + 2
					*(*Tu8)(unsafe.Pointer(v4)) = Tu8(uint32(*(*Tu8)(unsafe.Pointer(v4))) + (uint32(1) + (*TNameContext)(unsafe.Pointer(pNC2)).FnNestedSelect))
					pNC2 = (*TNameContext)(unsafe.Pointer(pNC2)).FpNext
				}
				if pNC2 != 0 && pDef != 0 {
					v4 = pExpr + 2
					*(*Tu8)(unsafe.Pointer(v4)) = Tu8(uint32(*(*Tu8)(unsafe.Pointer(v4))) + (*TNameContext)(unsafe.Pointer(pNC2)).FnNestedSelect)
					v4 = pNC2 + 40
					*(*int32)(unsafe.Pointer(v4)) = int32(uint32(*(*int32)(unsafe.Pointer(v4))) | (uint32(16) | ((*TFuncDef)(unsafe.Pointer(pDef)).FfuncFlags^uint32(134217728))&uint32(134221824)))
				}
			}
			*(*int32)(unsafe.Pointer(pNC + 40)) |= savedAllowFlags
		}
		return int32(WRC_Prune)
	case int32(TK_EXISTS):
		fallthrough
	case int32(TK_SELECT):
		fallthrough
	case int32(TK_IN):
		if (*TExpr)(unsafe.Pointer(pExpr)).Fflags&4096 != 0 {
			nRef = (*TNameContext)(unsafe.Pointer(pNC)).FnRef
			if int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 20 {
				libc.SetBitFieldPtr16Uint32(pParse+40, uint32(1), 4, 0x10)
			}
			if (*TNameContext)(unsafe.Pointer(pNC)).FncFlags&46 != 0 {
				_notValidImpl(tls, pParse, pNC, __ccgo_ts+7941, pExpr, pExpr)
			} else {
				_sqlite3WalkSelect(tls, pWalker, *(*uintptr)(unsafe.Pointer(pExpr + 32)))
			}
			if nRef != (*TNameContext)(unsafe.Pointer(pNC)).FnRef {
				*(*Tu32)(unsafe.Pointer(pExpr + 4)) |= uint32(64)
				*(*Tu32)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pExpr + 32)) + 4)) |= uint32(SF_Correlated)
			}
			*(*int32)(unsafe.Pointer(pNC + 40)) |= int32(NC_Subquery)
		}
	case int32(TK_VARIABLE):
		if (*TNameContext)(unsafe.Pointer(pNC)).FncFlags&int32(46) != 0 {
			_notValidImpl(tls, pParse, pNC, __ccgo_ts+7952, pExpr, pExpr)
		}
	case int32(TK_IS):
		fallthrough
	case int32(TK_ISNOT):
		pRight1 = _sqlite3ExprSkipCollateAndLikely(tls, (*TExpr)(unsafe.Pointer(pExpr)).FpRight)
		if pRight1 != 0 && (int32((*TExpr)(unsafe.Pointer(pRight1)).Fop) == 60 || int32((*TExpr)(unsafe.Pointer(pRight1)).Fop) == 171) {
			rc = _resolveExprStep(tls, pWalker, pRight1)
			if rc == 2 {
				return int32(WRC_Abort)
			}
			if int32((*TExpr)(unsafe.Pointer(pRight1)).Fop) == 171 {
				(*TExpr)(unsafe.Pointer(pExpr)).Fop2 = (*TExpr)(unsafe.Pointer(pExpr)).Fop
				(*TExpr)(unsafe.Pointer(pExpr)).Fop = uint8(TK_TRUTH)
				return WRC_Continue
			}
		}
		fallthrough
	case int32(TK_BETWEEN):
		fallthrough
	case int32(TK_EQ):
		fallthrough
	case int32(TK_NE):
		fallthrough
	case int32(TK_LT):
		fallthrough
	case int32(TK_LE):
		fallthrough
	case int32(TK_GT):
		fallthrough
	case int32(TK_GE):
		if (*Tsqlite3)(unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb)).FmallocFailed != 0 {
			break
		}
		nLeft = _sqlite3ExprVectorSize(tls, (*TExpr)(unsafe.Pointer(pExpr)).FpLeft)
		if int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 49 {
			nRight = _sqlite3ExprVectorSize(tls, (*(*TExprList_item)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pExpr + 32)) + 8))).FpExpr)
			if nRight == nLeft {
				nRight = _sqlite3ExprVectorSize(tls, (*(*TExprList_item)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pExpr + 32)) + 8 + 1*32))).FpExpr)
			}
		} else {
			nRight = _sqlite3ExprVectorSize(tls, (*TExpr)(unsafe.Pointer(pExpr)).FpRight)
		}
		if nLeft != nRight {
			_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+7302, 0)
			_sqlite3RecordErrorOffsetOfExpr(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, pExpr)
		}
		break
	}
	if (*TParse)(unsafe.Pointer(pParse)).FnErr != 0 {
		v5 = int32(WRC_Abort)
	} else {
		v5 = WRC_Continue
	}
	return v5
}

func _resolveFromTermToCte(tls *libc.TLS, pParse uintptr, pWalker uintptr, pFrom uintptr) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var bMayRecursive, i, iRecTab, rc, v3 int32
	var db, pCte, pCteUse, pEList, pItem, pLeft, pRecTerm, pSavedWith, pSel, pSrc, pTab, pWith, v1 uintptr
	if (*TParse)(unsafe.Pointer(pParse)).FpWith == 0 {
		return 0
	}
	if (*TParse)(unsafe.Pointer(pParse)).FnErr != 0 {
		return 0
	}
	if int32(*(*uint32)(unsafe.Pointer(pFrom + 24 + 4))&0x10000>>16) == 0 && *(*uintptr)(unsafe.Pointer(pFrom + 72)) != 0 {
		return 0
	}
	if int32(*(*uint32)(unsafe.Pointer(pFrom + 24 + 4))&0x400>>10) != 0 {
		return 0
	}
	pCte = _searchWith(tls, (*TParse)(unsafe.Pointer(pParse)).FpWith, pFrom, unsafe.Pointer(&pWith))
	if pCte != 0 {
		db = (*TParse)(unsafe.Pointer(pParse)).Fdb
		iRecTab = -int32(1)
		if (*TCte)(unsafe.Pointer(pCte)).FzCteErr != 0 {
			_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), (*TCte)(unsafe.Pointer(pCte)).FzCteErr, libc.VaList(bp+8, (*TCte)(unsafe.Pointer(pCte)).FzName))
			return int32(2)
		}
		if _cannotBeFunction(tls, pParse, pFrom) != 0 {
			return int32(2)
		}
		pTab = _sqlite3DbMallocZero(tls, db, uint64(120))
		if pTab == 0 {
			return int32(2)
		}
		pCteUse = (*TCte)(unsafe.Pointer(pCte)).FpUse
		if pCteUse == 0 {
			v1 = _sqlite3DbMallocZero(tls, db, uint64(20))
			pCteUse = v1
			(*TCte)(unsafe.Pointer(pCte)).FpUse = v1
			if pCteUse == 0 || _sqlite3ParserAddCleanup(tls, pParse, __ccgo_fp(callback_sqlite3DbFree()), pCteUse) == 0 {
				_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), pTab)
				return int32(2)
			}
			(*TCteUse)(unsafe.Pointer(pCteUse)).FeM10d = (*TCte)(unsafe.Pointer(pCte)).FeM10d
		}
		(*TSrcItem)(unsafe.Pointer(pFrom)).FpSTab = pTab
		(*TTable)(unsafe.Pointer(pTab)).FnTabRef = uint32(1)
		(*TTable)(unsafe.Pointer(pTab)).FzName = _sqlite3DbStrDup(tls, db, (*TCte)(unsafe.Pointer(pCte)).FzName)
		(*TTable)(unsafe.Pointer(pTab)).FiPKey = int16(-int32(1))
		(*TTable)(unsafe.Pointer(pTab)).FnRowLogEst = int16(200)
		*(*Tu32)(unsafe.Pointer(pTab + 48)) |= uint32(16896)
		_sqlite3SrcItemAttachSubquery(tls, pParse, pFrom, (*TCte)(unsafe.Pointer(pCte)).FpSelect, int32(1))
		if (*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed != 0 {
			return int32(2)
		}
		pSel = (*TSubquery)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pFrom + 72)))).FpSelect
		*(*Tu32)(unsafe.Pointer(pSel + 4)) |= uint32(SF_CopyCte)
		if int32(*(*uint32)(unsafe.Pointer(pFrom + 24 + 4))&0x2>>1) != 0 {
			_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+21559, libc.VaList(bp+8, *(*uintptr)(unsafe.Pointer(pFrom + 48))))
			return int32(2)
		}
		libc.SetBitFieldPtr32Uint32(pFrom+24+4, uint32(1), 9, 0x200)
		*(*uintptr)(unsafe.Pointer(pFrom + 56)) = pCteUse
		(*TCteUse)(unsafe.Pointer(pCteUse)).FnUse = (*TCteUse)(unsafe.Pointer(pCteUse)).FnUse + 1
		pRecTerm = pSel
		bMayRecursive = libc.BoolInt32(int32((*TSelect)(unsafe.Pointer(pSel)).Fop) == 136 || int32((*TSelect)(unsafe.Pointer(pSel)).Fop) == 135)
		for bMayRecursive != 0 && int32((*TSelect)(unsafe.Pointer(pRecTerm)).Fop) == int32((*TSelect)(unsafe.Pointer(pSel)).Fop) {
			pSrc = (*TSelect)(unsafe.Pointer(pRecTerm)).FpSrc
			i = 0
			for {
				if !(i < (*TSrcList)(unsafe.Pointer(pSrc)).FnSrc) {
					break
				}
				pItem = pSrc + 8 + uintptr(i)*80
				if (*TSrcItem)(unsafe.Pointer(pItem)).FzName != 0 && !(int32(*(*uint32)(unsafe.Pointer(pItem + 24 + 4))&0x20000>>17) != 0) && !(int32(*(*uint32)(unsafe.Pointer(pItem + 24 + 4))&0x4>>2) != 0) && (int32(*(*uint32)(unsafe.Pointer(pItem + 24 + 4))&0x10000>>16) != 0 || *(*uintptr)(unsafe.Pointer(pItem + 72)) == 0) && 0 == _sqlite3StrICmp(tls, (*TSrcItem)(unsafe.Pointer(pItem)).FzName, (*TCte)(unsafe.Pointer(pCte)).FzName) {
					(*TSrcItem)(unsafe.Pointer(pItem)).FpSTab = pTab
					(*TTable)(unsafe.Pointer(pTab)).FnTabRef = (*TTable)(unsafe.Pointer(pTab)).FnTabRef + 1
					libc.SetBitFieldPtr32Uint32(pItem+24+4, uint32(1), 7, 0x80)
					if (*TSelect)(unsafe.Pointer(pRecTerm)).FselFlags&8192 != 0 {
						_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+21579, libc.VaList(bp+8, (*TCte)(unsafe.Pointer(pCte)).FzName))
						return int32(2)
					}
					*(*Tu32)(unsafe.Pointer(pRecTerm + 4)) |= uint32(SF_Recursive)
					if iRecTab < 0 {
						v1 = pParse + 56
						v3 = *(*int32)(unsafe.Pointer(v1))
						*(*int32)(unsafe.Pointer(v1)) = *(*int32)(unsafe.Pointer(v1)) + 1
						iRecTab = v3
					}
					(*TSrcItem)(unsafe.Pointer(pItem)).FiCursor = iRecTab
				}
				goto _2
			_2:
				;
				i = i + 1
			}
			if (*TSelect)(unsafe.Pointer(pRecTerm)).FselFlags&8192 == 0 {
				break
			}
			pRecTerm = (*TSelect)(unsafe.Pointer(pRecTerm)).FpPrior
		}
		if (*TParse)(unsafe.Pointer(pParse)).FnTab >= *(*int32)(unsafe.Pointer(db + 136 + 3*4)) {
			(*TParse)(unsafe.Pointer(pParse)).FnNestSel = (*TParse)(unsafe.Pointer(pParse)).FnTab
		}
		(*TParse)(unsafe.Pointer(pParse)).FnNestSel = (*TParse)(unsafe.Pointer(pParse)).FnNestSel + 1
		if _checkSubqueryNestingDepth(tls, pParse) != 0 {
			return int32(2)
		}
		(*TCte)(unsafe.Pointer(pCte)).FzCteErr = __ccgo_ts + 21622
		pSavedWith = (*TParse)(unsafe.Pointer(pParse)).FpWith
		(*TParse)(unsafe.Pointer(pParse)).FpWith = pWith
		if (*TSelect)(unsafe.Pointer(pSel)).FselFlags&8192 != 0 {
			(*TSelect)(unsafe.Pointer(pRecTerm)).FpWith = (*TSelect)(unsafe.Pointer(pSel)).FpWith
			rc = _sqlite3WalkSelect(tls, pWalker, pRecTerm)
			(*TSelect)(unsafe.Pointer(pRecTerm)).FpWith = uintptr(0)
			if rc != 0 {
				(*TParse)(unsafe.Pointer(pParse)).FpWith = pSavedWith
				return int32(2)
			}
		} else {
			if _sqlite3WalkSelect(tls, pWalker, pSel) != 0 {
				(*TParse)(unsafe.Pointer(pParse)).FpWith = pSavedWith
				return int32(2)
			}
		}
		(*TParse)(unsafe.Pointer(pParse)).FpWith = pWith
		(*TParse)(unsafe.Pointer(pParse)).FnNestSel = (*TParse)(unsafe.Pointer(pParse)).FnNestSel - 1
		pLeft = pSel
		for {
			if !((*TSelect)(unsafe.Pointer(pLeft)).FpPrior != 0) {
				break
			}
			goto _5
		_5:
			;
			pLeft = (*TSelect)(unsafe.Pointer(pLeft)).FpPrior
		}
		pEList = (*TSelect)(unsafe.Pointer(pLeft)).FpEList
		if (*TCte)(unsafe.Pointer(pCte)).FpCols != 0 {
			if pEList != 0 && (*TExprList)(unsafe.Pointer(pEList)).FnExpr != (*TExprList)(unsafe.Pointer((*TCte)(unsafe.Pointer(pCte)).FpCols)).FnExpr {
				_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+21645, libc.VaList(bp+8, (*TCte)(unsafe.Pointer(pCte)).FzName, (*TExprList)(unsafe.Pointer(pEList)).FnExpr, (*TExprList)(unsafe.Pointer((*TCte)(unsafe.Pointer(pCte)).FpCols)).FnExpr))
				(*TParse)(unsafe.Pointer(pParse)).FpWith = pSavedWith
				return int32(2)
			}
			pEList = (*TCte)(unsafe.Pointer(pCte)).FpCols
		}
		_sqlite3ColumnsFromExprList(tls, pParse, pEList, pTab+54, pTab+8)
		if bMayRecursive != 0 {
			if (*TSelect)(unsafe.Pointer(pSel)).FselFlags&8192 != 0 {
				(*TCte)(unsafe.Pointer(pCte)).FzCteErr = __ccgo_ts + 21683
			} else {
				(*TCte)(unsafe.Pointer(pCte)).FzCteErr = __ccgo_ts + 21717
			}
			_sqlite3WalkSelect(tls, pWalker, pSel)
		}
		(*TCte)(unsafe.Pointer(pCte)).FzCteErr = uintptr(0)
		(*TParse)(unsafe.Pointer(pParse)).FpWith = pSavedWith
		return int32(1)
	}
	return 0
}

func _resolveOutOfRangeError(tls *libc.TLS, pParse uintptr, zType uintptr, i int32, mx int32, pError uintptr) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+7963, libc.VaList(bp+8, i, zType, mx))
	_sqlite3RecordErrorOffsetOfExpr(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, pError)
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
				v1 = __ccgo_ts + 4714
			} else {
				v1 = __ccgo_ts + 1730
			}
			*(*uintptr)(unsafe.Add(pCheck, 72)) = Xsqlite3_mprintf(tls, __ccgo_ts+29603, libc.VaList(bp+8, *(*uintptr)(unsafe.Add(pCheck, 72)), v1, z))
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
			_rtreeCheckAppendMsg(tls, pCheck, __ccgo_ts+29909, libc.VaList(bp+8, i, iCell, iNode))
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
				_rtreeCheckAppendMsg(tls, pCheck, __ccgo_ts+29957, libc.VaList(bp+8, i, iCell, iNode))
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
		pCount = _rtreeCheckPrepare(tls, pCheck, __ccgo_ts+30143, libc.VaList(bp+8, *(*uintptr)(unsafe.Add(pCheck, 8)), *(*uintptr)(unsafe.Add(pCheck, 16)), zTbl))
		if pCount != 0 {
			if Xsqlite3_step(tls, pCount) == 100 {
				nActual = Xsqlite3_column_int64(tls, pCount, 0)
				if nActual != nExpect {
					_rtreeCheckAppendMsg(tls, pCheck, __ccgo_ts+30174, libc.VaList(bp+8, zTbl, nExpect, nActual))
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
		*(*uintptr)(unsafe.Add(pCheck, 32)) = _rtreeCheckPrepare(tls, pCheck, __ccgo_ts+29610, libc.VaList(bp+8, *(*uintptr)(unsafe.Add(pCheck, 8)), *(*uintptr)(unsafe.Add(pCheck, 16))))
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
				libc.X__builtin___memcpy_chk(tls, pRet, pNode, uint64(nNode), ^t__predefined_size_t(0))
				*(*int32)(pnNode) = nNode
			}
		}
		_rtreeCheckReset(tls, pCheck, *(*uintptr)(unsafe.Add(pCheck, 32)))
		if *(*int32)(unsafe.Add(pCheck, 64)) == SQLITE_OK && pRet == 0 {
			_rtreeCheckAppendMsg(tls, pCheck, __ccgo_ts+29655, libc.VaList(bp+8, iNode))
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
	azSql = [2]uintptr{0: __ccgo_ts + 29687, 1: __ccgo_ts + 29741}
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
			v1 = __ccgo_ts + 29789
		} else {
			v1 = __ccgo_ts + 29797
		}
		_rtreeCheckAppendMsg(tls, pCheck, __ccgo_ts+29806, libc.VaList(bp+8, iKey, iVal, v1))
	} else {
		if rc == 100 {
			ii = Xsqlite3_column_int64(tls, pStmt, 0)
			if ii != iVal {
				if bLeaf != 0 {
					v1 = __ccgo_ts + 29789
				} else {
					v1 = __ccgo_ts + 29797
				}
				_rtreeCheckAppendMsg(tls, pCheck, __ccgo_ts+29851, libc.VaList(bp+8, iKey, ii, v1, iKey, iVal))
			}
		}
	}
	_rtreeCheckReset(tls, pCheck, pStmt)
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
			_rtreeCheckAppendMsg(tls, pCheck, __ccgo_ts+30024, libc.VaList(bp+8, iNode, nNode))
		} else {
			if aParent == 0 {
				iDepth = _readInt16(tls, aNode)
				if iDepth > 40 {
					_rtreeCheckAppendMsg(tls, pCheck, __ccgo_ts+30058, libc.VaList(bp+8, iDepth))
					Xsqlite3_free(tls, aNode)
					return
				}
			}
			nCell = _readInt16(tls, aNode+2)
			if int32(4)+nCell*(int32(8)+*(*int32)(unsafe.Add(pCheck, 28))*2*4) > nNode {
				_rtreeCheckAppendMsg(tls, pCheck, __ccgo_ts+30088, libc.VaList(bp+8, iNode, nCell, nNode))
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
	pStmt = _rtreeCheckPrepare(tls, unsafe.Pointer(bp), __ccgo_ts+30241, libc.VaList(bp+96, zDb, zTab))
	if pStmt != 0 {
		nAux = Xsqlite3_column_count(tls, pStmt) - 2
		Xsqlite3_finalize(tls, pStmt)
	} else {
		if (*(*TRtreeCheck)(unsafe.Pointer(bp))).Frc != 7 {
			(*(*TRtreeCheck)(unsafe.Pointer(bp))).Frc = SQLITE_OK
		}
	}
	pStmt = _rtreeCheckPrepare(tls, unsafe.Pointer(bp), __ccgo_ts+28057, libc.VaList(bp+96, zDb, zTab))
	if pStmt != 0 {
		(*(*TRtreeCheck)(unsafe.Pointer(bp))).FnDim = (Xsqlite3_column_count(tls, pStmt) - 1 - nAux) / 2
		if (*(*TRtreeCheck)(unsafe.Pointer(bp))).FnDim < 1 {
			_rtreeCheckAppendMsg(tls, unsafe.Pointer(bp), __ccgo_ts+30269, 0)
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
		_rtreeCheckCount(tls, unsafe.Pointer(bp), __ccgo_ts+30300, int64((*(*TRtreeCheck)(unsafe.Pointer(bp))).FnLeaf))
		_rtreeCheckCount(tls, unsafe.Pointer(bp), __ccgo_ts+30307, int64((*(*TRtreeCheck)(unsafe.Pointer(bp))).FnNonLeaf))
	}
	Xsqlite3_finalize(tls, (*(*TRtreeCheck)(unsafe.Pointer(bp))).FpGetNode)
	Xsqlite3_finalize(tls, *(*uintptr)(unsafe.Pointer(bp + 40)))
	Xsqlite3_finalize(tls, *(*uintptr)(unsafe.Pointer(bp + 40 + 1*8)))
	*(*uintptr)(pzReport) = (*(*TRtreeCheck)(unsafe.Pointer(bp))).FzReport
	return (*(*TRtreeCheck)(unsafe.Pointer(bp))).Frc
}

func _rtreeConstraintError(tls *libc.TLS, pRtree uintptr, iCol int32) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var pStmt, zCol, zCol1, zCol2, zSql uintptr
	var rc, v1 int32
	pStmt = uintptr(0)
	zSql = Xsqlite3_mprintf(tls, __ccgo_ts+28057, libc.VaList(bp+8, (*TRtree)(unsafe.Pointer(pRtree)).FzDb, (*TRtree)(unsafe.Pointer(pRtree)).FzName))
	if zSql != 0 {
		rc = _sqlite3_prepare_v2__ccgo_gp(tls, (*TRtree)(unsafe.Pointer(pRtree)).Fdb, zSql, -int32(1), unsafe.Pointer(&pStmt), nil)
	} else {
		rc = int32(SQLITE_NOMEM)
	}
	Xsqlite3_free(tls, zSql)
	if rc == SQLITE_OK {
		if iCol == 0 {
			zCol = Xsqlite3_column_name(tls, pStmt, 0)
			(*TRtree)(unsafe.Pointer(pRtree)).Fbase.FzErrMsg = Xsqlite3_mprintf(tls, __ccgo_ts+28077, libc.VaList(bp+8, (*TRtree)(unsafe.Pointer(pRtree)).FzName, zCol))
		} else {
			zCol1 = Xsqlite3_column_name(tls, pStmt, iCol)
			zCol2 = Xsqlite3_column_name(tls, pStmt, iCol+1)
			(*TRtree)(unsafe.Pointer(pRtree)).Fbase.FzErrMsg = Xsqlite3_mprintf(tls, __ccgo_ts+28109, libc.VaList(bp+8, (*TRtree)(unsafe.Pointer(pRtree)).FzName, zCol1, zCol2))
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

func _rtreeDestroy(tls *libc.TLS, pVtab uintptr) (r int32) {
	bp := tls.Alloc(64)
	defer tls.Free(64)
	var pRtree, zCreate uintptr
	var rc int32
	pRtree = pVtab
	zCreate = Xsqlite3_mprintf(tls, __ccgo_ts+27961, libc.VaList(bp+8, (*TRtree)(unsafe.Pointer(pRtree)).FzDb, (*TRtree)(unsafe.Pointer(pRtree)).FzName, (*TRtree)(unsafe.Pointer(pRtree)).FzDb, (*TRtree)(unsafe.Pointer(pRtree)).FzName, (*TRtree)(unsafe.Pointer(pRtree)).FzDb, (*TRtree)(unsafe.Pointer(pRtree)).FzName))
	if !(zCreate != 0) {
		rc = int32(SQLITE_NOMEM)
	} else {
		_nodeBlobReset(tls, pRtree)
		rc = _sqlite3_exec__ccgo_gp(tls, (*TRtree)(unsafe.Pointer(pRtree)).Fdb, zCreate, uintptr(0), uintptr(0), nil)
		Xsqlite3_free(tls, zCreate)
	}
	if rc == SQLITE_OK {
		_rtreeRelease(tls, pRtree)
	}
	return rc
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
				libc.X__builtin___memset_chk(tls, (*TRtreeCursor)(unsafe.Pointer(pCsr)).FaConstraint, 0, uint64(24)*uint64(argc), ^t__predefined_size_t(0))
				libc.X__builtin___memset_chk(tls, pCsr+128, 0, uint64(4)*uint64((*TRtree)(unsafe.Pointer(pRtree)).FiDepth+int32(1)), ^t__predefined_size_t(0))
				ii = 0
				for {
					if !(ii < argc) {
						break
					}
					p1 = (*TRtreeCursor)(unsafe.Pointer(pCsr)).FaConstraint + uintptr(ii)*24
					eType1 = Xsqlite3_value_numeric_type(tls, *(*uintptr)(unsafe.Pointer(argv + uintptr(ii)*8)))
					(*TRtreeConstraint)(unsafe.Pointer(p1)).Fop = int32(*(*int8)(unsafe.Pointer(idxStr + uintptr(ii*2))))
					(*TRtreeConstraint)(unsafe.Pointer(p1)).FiCoord = int32(*(*int8)(unsafe.Pointer(idxStr + uintptr(ii*2+1)))) - 48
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
		*(*uintptr)(unsafe.Pointer(pzErr)) = Xsqlite3_mprintf(tls, __ccgo_ts+30315, libc.VaList(bp+8, (*TRtree)(unsafe.Pointer(pRtree)).FzDb, (*TRtree)(unsafe.Pointer(pRtree)).FzName, *(*uintptr)(unsafe.Pointer(pzErr))))
		if *(*uintptr)(unsafe.Pointer(pzErr)) == 0 {
			rc = int32(SQLITE_NOMEM)
		}
	}
	return rc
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
		libc.X__builtin___memcpy_chk(tls, bp, pCellData, uint64(4), ^t__predefined_size_t(0))
		*(*Tu32)(unsafe.Pointer(&*(*TRtreeCoord)(unsafe.Pointer(bp)))) = *(*Tu32)(unsafe.Pointer(&*(*TRtreeCoord)(unsafe.Pointer(bp))))>>int32(24)&255 | *(*Tu32)(unsafe.Pointer(&*(*TRtreeCoord)(unsafe.Pointer(bp))))>>int32(8)&65280 | *(*Tu32)(unsafe.Pointer(&*(*TRtreeCoord)(unsafe.Pointer(bp))))&255<<24 | *(*Tu32)(unsafe.Pointer(&*(*TRtreeCoord)(unsafe.Pointer(bp))))&65280<<8
		if eInt != 0 {
			v1 = float64(*(*int32)(unsafe.Pointer(&*(*TRtreeCoord)(unsafe.Pointer(bp)))))
		} else {
			v1 = float64(*(*TRtreeValue)(unsafe.Pointer(&*(*TRtreeCoord)(unsafe.Pointer(bp)))))
		}
		val = v1
		if *(*TRtreeDValue)(unsafe.Pointer(p + 8)) >= val {
			pCellData = pCellData + 4
			libc.X__builtin___memcpy_chk(tls, bp+4, pCellData, uint64(4), ^t__predefined_size_t(0))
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
		libc.X__builtin___memcpy_chk(tls, bp+8, pCellData, uint64(4), ^t__predefined_size_t(0))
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
		libc.X__builtin___memcpy_chk(tls, bp+12, pCellData, uint64(4), ^t__predefined_size_t(0))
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
		libc.X__builtin___memcpy_chk(tls, bp+4, bp, uint64(4), ^t__predefined_size_t(0))
		if *(*uint32)(unsafe.Pointer(bp + 4))&2147483648 != 0 {
			v1 = *(*uint32)(unsafe.Pointer(bp + 4)) + 1
		} else {
			v1 = *(*uint32)(unsafe.Pointer(bp + 4)) - 1
		}
		*(*uint32)(unsafe.Pointer(bp + 4)) = v1
		libc.X__builtin___memcpy_chk(tls, bp, bp+4, uint64(4), ^t__predefined_size_t(0))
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
		libc.X__builtin___memcpy_chk(tls, bp+4, bp, uint64(4), ^t__predefined_size_t(0))
		if *(*uint32)(unsafe.Pointer(bp + 4))&2147483648 != 0 {
			v1 = *(*uint32)(unsafe.Pointer(bp + 4)) - 1
		} else {
			v1 = *(*uint32)(unsafe.Pointer(bp + 4)) + 1
		}
		*(*uint32)(unsafe.Pointer(bp + 4)) = v1
		libc.X__builtin___memcpy_chk(tls, bp, bp+4, uint64(4), ^t__predefined_size_t(0))
	}
	return *(*float32)(unsafe.Pointer(bp))
}

func _rtreecheck(tls *libc.TLS, ctx uintptr, nArg int32, apArg uintptr) {
	var rc int32
	var zDb, zReport, zTab, v1 uintptr
	if nArg != 1 && nArg != 2 {
		Xsqlite3_result_error(tls, ctx, __ccgo_ts+30334, -int32(1))
	} else {
		zReport = uintptr(0)
		zDb = Xsqlite3_value_text(tls, *(*uintptr)(unsafe.Pointer(apArg)))
		if nArg == 1 {
			zTab = zDb
			zDb = __ccgo_ts + 7210
		} else {
			zTab = Xsqlite3_value_text(tls, *(*uintptr)(unsafe.Pointer(apArg + 1*8)))
		}
		rc = _rtreeCheckTable(tls, Xsqlite3_context_db_handle(tls, ctx), zDb, zTab, unsafe.Pointer(&zReport))
		if rc == SQLITE_OK {
			if zReport != 0 {
				v1 = zReport
			} else {
				v1 = __ccgo_ts + 20271
			}
			Xsqlite3_result_text(tls, ctx, v1, -int32(1), uintptr(18446744073709551615))
		} else {
			Xsqlite3_result_error_code(tls, ctx, rc)
		}
		Xsqlite3_free(tls, zReport)
	}
}

func _rtreedepth(tls *libc.TLS, ctx uintptr, nArg int32, apArg uintptr) {
	var zBlob uintptr
	_ = nArg
	if Xsqlite3_value_type(tls, *(*uintptr)(unsafe.Pointer(apArg))) != 4 || Xsqlite3_value_bytes(tls, *(*uintptr)(unsafe.Pointer(apArg))) < 2 {
		Xsqlite3_result_error(tls, ctx, __ccgo_ts+29570, -int32(1))
	} else {
		zBlob = Xsqlite3_value_blob(tls, *(*uintptr)(unsafe.Pointer(apArg)))
		if zBlob != 0 {
			Xsqlite3_result_int(tls, ctx, _readInt16(tls, zBlob))
		} else {
			Xsqlite3_result_error_nomem(tls, ctx)
		}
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
			Xsqlite3_str_append(tls, pOut, __ccgo_ts+11987, int32(1))
		}
		Xsqlite3_str_appendf(tls, pOut, __ccgo_ts+29560, libc.VaList(bp+1072, (*(*TRtreeCell)(unsafe.Pointer(bp + 1016))).FiRowid))
		jj = 0
		for {
			if !(jj < int32((*(*TRtree)(unsafe.Pointer(bp + 40))).FnDim2)) {
				break
			}
			Xsqlite3_str_appendf(tls, pOut, __ccgo_ts+29566, libc.VaList(bp+1072, float64(*(*TRtreeValue)(unsafe.Pointer(bp + 1016 + 8 + uintptr(jj)*4)))))
			goto _2
		_2:
			;
			jj = jj + 1
		}
		Xsqlite3_str_append(tls, pOut, __ccgo_ts+27405, int32(1))
		goto _1
	_1:
		;
		ii = ii + 1
	}
	errCode = Xsqlite3_str_errcode(tls, pOut)
	Xsqlite3_result_error_code(tls, ctx, errCode)
	Xsqlite3_result_text(tls, ctx, Xsqlite3_str_finish(tls, pOut), -int32(1), __ccgo_fp(callbackXsqlite3_free()))
}

func _selectCheckOnClausesExpr(tls *libc.TLS, pWalker uintptr, pExpr uintptr) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var iTab, ii, nSrc int32
	var pCtx, pSrc, v3 uintptr
	pCtx = *(*uintptr)(unsafe.Pointer(pWalker + 40))
	if (*TExpr)(unsafe.Pointer(pExpr)).Fflags&uint32(1) != 0 || (*TExpr)(unsafe.Pointer(pExpr)).Fflags&uint32(2) != 0 && int32((*(*TSrcItem)(unsafe.Pointer((*TCheckOnCtx)(unsafe.Pointer(pCtx)).FpSrc + 8))).Ffg.Fjointype)&64 != 0 {
		if (*TCheckOnCtx)(unsafe.Pointer(pCtx)).FiJoin < 0 {
			(*TCheckOnCtx)(unsafe.Pointer(pCtx)).FiJoin = *(*int32)(unsafe.Pointer(pExpr + 52))
			_sqlite3WalkExprNN(tls, pWalker, pExpr)
			(*TCheckOnCtx)(unsafe.Pointer(pCtx)).FiJoin = -int32(1)
			return int32(WRC_Prune)
		}
	}
	if int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 168 {
		iTab = (*TExpr)(unsafe.Pointer(pExpr)).FiTable
		for cond := true; cond; cond = pCtx != 0 {
			pSrc = (*TCheckOnCtx)(unsafe.Pointer(pCtx)).FpSrc
			nSrc = (*TSrcList)(unsafe.Pointer(pSrc)).FnSrc
			ii = 0
			for {
				if !(ii < nSrc && (*(*TSrcItem)(unsafe.Pointer(pSrc + 8 + uintptr(ii)*80))).FiCursor != iTab) {
					break
				}
				goto _1
			_1:
				;
				ii = ii + 1
			}
			if ii < nSrc {
				if (*TCheckOnCtx)(unsafe.Pointer(pCtx)).FiJoin >= 0 {
					ii = ii - 1
					for {
						if !(ii >= 0 && (*(*TSrcItem)(unsafe.Pointer(pSrc + 8 + uintptr(ii)*80))).FiCursor != (*TCheckOnCtx)(unsafe.Pointer(pCtx)).FiJoin) {
							break
						}
						goto _2
					_2:
						;
						ii = ii - 1
					}
					if ii >= 0 {
						if (*TCheckOnCtx)(unsafe.Pointer(pCtx)).FbFuncArg != 0 {
							v3 = __ccgo_ts + 22064
						} else {
							v3 = __ccgo_ts + 22088
						}
						_sqlite3ErrorMsg(tls, unsafe.Pointer((*TWalker)(unsafe.Pointer(pWalker)).FpParse), __ccgo_ts+22098, libc.VaList(bp+8, v3))
						return int32(WRC_Abort)
					}
				}
				break
			}
			pCtx = (*TCheckOnCtx)(unsafe.Pointer(pCtx)).FpParent
		}
	}
	return WRC_Continue
}

func _selectCheckOnClausesSelect(tls *libc.TLS, pWalker uintptr, pSelect uintptr) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var pCtx uintptr
	var _ TCheckOnCtx
	pCtx = *(*uintptr)(unsafe.Pointer(pWalker + 40))
	if (*TSelect)(unsafe.Pointer(pSelect)).FpSrc == (*TCheckOnCtx)(unsafe.Pointer(pCtx)).FpSrc || (*TSrcList)(unsafe.Pointer((*TSelect)(unsafe.Pointer(pSelect)).FpSrc)).FnSrc == 0 {
		return WRC_Continue
	} else {
		*(*[24]byte)(unsafe.Pointer(bp)) = [24]byte{}
		(*(*TCheckOnCtx)(unsafe.Pointer(bp))).FpSrc = (*TSelect)(unsafe.Pointer(pSelect)).FpSrc
		(*(*TCheckOnCtx)(unsafe.Pointer(bp))).FpParent = pCtx
		(*(*TCheckOnCtx)(unsafe.Pointer(bp))).FiJoin = -int32(1)
		*(*uintptr)(unsafe.Pointer(pWalker + 40)) = bp
		_sqlite3WalkSelect(tls, pWalker, pSelect)
		*(*uintptr)(unsafe.Pointer(pWalker + 40)) = pCtx
		*(*Tu32)(unsafe.Pointer(pSelect + 4)) &= uint32(3221225471)
		return int32(WRC_Prune)
	}
	return r
}

func _selectExpander(tls *libc.TLS, pWalker uintptr, p uintptr) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var a, db, pE, pEList, pExpr, pFrom, pLeft, pNestedFrom, pNew, pParse, pRight, pSel, pTab, pTab1, pTabList, pUsing, pX, pX1, zName, zSchemaName, zTName, zTabName, zUName, v2 uintptr
	var eCodeOrig Tu8
	var elistFlags Tu32
	var flags, i, iDb, iErrOfst, ii, j, k, longNames, nAdd, rc, tableSeen, v1 int32
	var nCol Ti16
	var selFlags Tu16
	pParse = (*TWalker)(unsafe.Pointer(pWalker)).FpParse
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	selFlags = uint16((*TSelect)(unsafe.Pointer(p)).FselFlags)
	elistFlags = uint32(0)
	*(*Tu32)(unsafe.Pointer(p + 4)) |= uint32(SF_Expanded)
	if (*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed != 0 {
		return int32(WRC_Abort)
	}
	if int32(selFlags)&64 != 0 {
		return int32(WRC_Prune)
	}
	if (*TWalker)(unsafe.Pointer(pWalker)).FeCode != 0 {
		v2 = pParse + 132
		*(*int32)(unsafe.Pointer(v2)) = *(*int32)(unsafe.Pointer(v2)) + 1
		v1 = *(*int32)(unsafe.Pointer(v2))
		(*TSelect)(unsafe.Pointer(p)).FselId = uint32(v1)
	}
	pTabList = (*TSelect)(unsafe.Pointer(p)).FpSrc
	pEList = (*TSelect)(unsafe.Pointer(p)).FpEList
	if (*TParse)(unsafe.Pointer(pParse)).FpWith != 0 && (*TSelect)(unsafe.Pointer(p)).FselFlags&2097152 != 0 {
		if (*TSelect)(unsafe.Pointer(p)).FpWith == 0 {
			(*TSelect)(unsafe.Pointer(p)).FpWith = _sqlite3DbMallocZero(tls, db, uint64(64))
			if (*TSelect)(unsafe.Pointer(p)).FpWith == 0 {
				return int32(WRC_Abort)
			}
		}
		(*TWith)(unsafe.Pointer((*TSelect)(unsafe.Pointer(p)).FpWith)).FbView = int32(1)
	}
	_sqlite3WithPush(tls, pParse, (*TSelect)(unsafe.Pointer(p)).FpWith, uint8(0))
	_sqlite3SrcListAssignCursors(tls, pParse, pTabList)
	i = 0
	pFrom = pTabList + 8
	for {
		if !(i < (*TSrcList)(unsafe.Pointer(pTabList)).FnSrc) {
			break
		}
		if (*TSrcItem)(unsafe.Pointer(pFrom)).FpSTab != 0 {
			goto _3
		}
		if (*TSrcItem)(unsafe.Pointer(pFrom)).FzName == 0 {
			pSel = (*TSubquery)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pFrom + 72)))).FpSelect
			if _sqlite3WalkSelect(tls, pWalker, pSel) != 0 {
				return int32(WRC_Abort)
			}
			if _sqlite3ExpandSubquery(tls, pParse, pFrom) != 0 {
				return int32(WRC_Abort)
			}
		} else {
			v1 = _resolveFromTermToCte(tls, pParse, pWalker, pFrom)
			rc = v1
			if v1 != 0 {
				if rc > 1 {
					return int32(WRC_Abort)
				}
				pTab = (*TSrcItem)(unsafe.Pointer(pFrom)).FpSTab
			} else {
				v2 = _sqlite3LocateTableItem(tls, pParse, uint32(0), pFrom)
				pTab = v2
				(*TSrcItem)(unsafe.Pointer(pFrom)).FpSTab = v2
				if pTab == 0 {
					return int32(WRC_Abort)
				}
				if (*TTable)(unsafe.Pointer(pTab)).FnTabRef >= 65535 {
					_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+21759, libc.VaList(bp+8, (*TTable)(unsafe.Pointer(pTab)).FzName))
					(*TSrcItem)(unsafe.Pointer(pFrom)).FpSTab = uintptr(0)
					return int32(WRC_Abort)
				}
				(*TTable)(unsafe.Pointer(pTab)).FnTabRef = (*TTable)(unsafe.Pointer(pTab)).FnTabRef + 1
				if !(int32((*TTable)(unsafe.Pointer(pTab)).FeTabType) == int32(1)) && _cannotBeFunction(tls, pParse, pFrom) != 0 {
					return int32(WRC_Abort)
				}
				if !(int32((*TTable)(unsafe.Pointer(pTab)).FeTabType) == int32(0)) {
					eCodeOrig = uint8((*TWalker)(unsafe.Pointer(pWalker)).FeCode)
					if _sqlite3ViewGetColumnNames(tls, pParse, pTab) != 0 {
						return int32(WRC_Abort)
					}
					if int32((*TTable)(unsafe.Pointer(pTab)).FeTabType) == 2 {
						if (*Tsqlite3)(unsafe.Pointer(db)).Fflags&2147483648 == 0 && (*TTable)(unsafe.Pointer(pTab)).FpSchema != (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + 1*32))).FpSchema {
							_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+21798, libc.VaList(bp+8, (*TTable)(unsafe.Pointer(pTab)).FzName))
						}
						_sqlite3SrcItemAttachSubquery(tls, pParse, pFrom, (*(*struct{ FpSelect uintptr })(unsafe.Pointer(&(*TTable)(unsafe.Pointer(pTab)).Fu))).FpSelect, int32(1))
					} else {
						if int32((*TTable)(unsafe.Pointer(pTab)).FeTabType) == 1 && (int32(*(*uint32)(unsafe.Pointer(pFrom + 24 + 4))&0x100>>8) != 0 || int32((*TParse)(unsafe.Pointer(pParse)).FprepFlags)&32 != 0) && (*(*struct {
							FnArg  int32
							FazArg uintptr
							Fp     uintptr
						})(unsafe.Pointer(pTab + 64))).Fp != 0 && int32((*TVTable)(unsafe.Pointer((*(*struct {
							FnArg  int32
							FazArg uintptr
							Fp     uintptr
						})(unsafe.Pointer(pTab + 64))).Fp)).FeVtabRisk) > libc.BoolInt32((*Tsqlite3)(unsafe.Pointer(db)).Fflags&128 != 0) {
							_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+16778, libc.VaList(bp+8, (*TTable)(unsafe.Pointer(pTab)).FzName))
						}
					}
					nCol = (*TTable)(unsafe.Pointer(pTab)).FnCol
					(*TTable)(unsafe.Pointer(pTab)).FnCol = int16(-int32(1))
					(*TWalker)(unsafe.Pointer(pWalker)).FeCode = uint16(1)
					if int32(*(*uint32)(unsafe.Pointer(pFrom + 24 + 4))&0x4>>2) != 0 {
						_sqlite3WalkSelect(tls, pWalker, (*TSubquery)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pFrom + 72)))).FpSelect)
					}
					(*TWalker)(unsafe.Pointer(pWalker)).FeCode = uint16(eCodeOrig)
					(*TTable)(unsafe.Pointer(pTab)).FnCol = nCol
				}
			}
		}
		if int32(*(*uint32)(unsafe.Pointer(pFrom + 24 + 4))&0x2>>1) != 0 && _sqlite3IndexedByLookup(tls, pParse, pFrom) != 0 {
			return int32(WRC_Abort)
		}
		goto _3
	_3:
		;
		i = i + 1
		pFrom += 80
	}
	if (*TParse)(unsafe.Pointer(pParse)).FnErr != 0 || _sqlite3ProcessJoin(tls, pParse, p) != 0 {
		return int32(WRC_Abort)
	}
	k = 0
	for {
		if !(k < (*TExprList)(unsafe.Pointer(pEList)).FnExpr) {
			break
		}
		pE = (*(*TExprList_item)(unsafe.Pointer(pEList + 8 + uintptr(k)*32))).FpExpr
		if int32((*TExpr)(unsafe.Pointer(pE)).Fop) == 180 {
			break
		}
		if int32((*TExpr)(unsafe.Pointer(pE)).Fop) == 142 && int32((*TExpr)(unsafe.Pointer((*TExpr)(unsafe.Pointer(pE)).FpRight)).Fop) == 180 {
			break
		}
		elistFlags = elistFlags | (*TExpr)(unsafe.Pointer(pE)).Fflags
		goto _6
	_6:
		;
		k = k + 1
	}
	if k < (*TExprList)(unsafe.Pointer(pEList)).FnExpr {
		a = pEList + 8
		pNew = uintptr(0)
		flags = int32((*Tsqlite3)(unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb)).Fflags)
		longNames = libc.BoolInt32(flags&4 != 0 && flags&64 == 0)
		k = 0
		for {
			if !(k < (*TExprList)(unsafe.Pointer(pEList)).FnExpr) {
				break
			}
			pE = (*(*TExprList_item)(unsafe.Pointer(a + uintptr(k)*32))).FpExpr
			elistFlags = elistFlags | (*TExpr)(unsafe.Pointer(pE)).Fflags
			pRight = (*TExpr)(unsafe.Pointer(pE)).FpRight
			if int32((*TExpr)(unsafe.Pointer(pE)).Fop) != 180 && (int32((*TExpr)(unsafe.Pointer(pE)).Fop) != 142 || int32((*TExpr)(unsafe.Pointer(pRight)).Fop) != 180) {
				pNew = _sqlite3ExprListAppend(tls, pParse, pNew, (*(*TExprList_item)(unsafe.Pointer(a + uintptr(k)*32))).FpExpr)
				if pNew != 0 {
					(*(*TExprList_item)(unsafe.Pointer(pNew + 8 + uintptr((*TExprList)(unsafe.Pointer(pNew)).FnExpr-1)*32))).FzEName = (*(*TExprList_item)(unsafe.Pointer(a + uintptr(k)*32))).FzEName
					libc.SetBitFieldPtr16Uint32(pNew+8+uintptr((*TExprList)(unsafe.Pointer(pNew)).FnExpr-1)*32+16+4, uint32(int32(uint32(*(*uint16)(unsafe.Pointer(a + uintptr(k)*32 + 16 + 4))&0x3>>0))), 0, 0x3)
					(*(*TExprList_item)(unsafe.Pointer(a + uintptr(k)*32))).FzEName = uintptr(0)
				}
				(*(*TExprList_item)(unsafe.Pointer(a + uintptr(k)*32))).FpExpr = uintptr(0)
			} else {
				tableSeen = 0
				zTName = uintptr(0)
				if int32((*TExpr)(unsafe.Pointer(pE)).Fop) == 142 {
					zTName = *(*uintptr)(unsafe.Pointer((*TExpr)(unsafe.Pointer(pE)).FpLeft + 8))
					iErrOfst = *(*int32)(unsafe.Pointer((*TExpr)(unsafe.Pointer(pE)).FpRight + 52))
				} else {
					iErrOfst = *(*int32)(unsafe.Pointer(pE + 52))
				}
				i = 0
				pFrom = pTabList + 8
				for {
					if !(i < (*TSrcList)(unsafe.Pointer(pTabList)).FnSrc) {
						break
					}
					pTab1 = (*TSrcItem)(unsafe.Pointer(pFrom)).FpSTab
					zSchemaName = uintptr(0)
					v2 = (*TSrcItem)(unsafe.Pointer(pFrom)).FzAlias
					zTabName = v2
					if v2 == 0 {
						zTabName = (*TTable)(unsafe.Pointer(pTab1)).FzName
					}
					if (*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed != 0 {
						break
					}
					if int32(*(*uint32)(unsafe.Pointer(pFrom + 24 + 4))&0x4000>>14) != 0 {
						pNestedFrom = (*TSelect)(unsafe.Pointer((*TSubquery)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pFrom + 72)))).FpSelect)).FpEList
					} else {
						if zTName != 0 && _sqlite3StrICmp(tls, zTName, zTabName) != 0 {
							goto _8
						}
						pNestedFrom = uintptr(0)
						iDb = _sqlite3SchemaToIndex(tls, db, (*TTable)(unsafe.Pointer(pTab1)).FpSchema)
						if iDb >= 0 {
							v2 = (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb)*32))).FzDbSName
						} else {
							v2 = __ccgo_ts + 7215
						}
						zSchemaName = v2
					}
					if i+1 < (*TSrcList)(unsafe.Pointer(pTabList)).FnSrc && int32(*(*uint32)(unsafe.Pointer(pFrom + 1*80 + 24 + 4))&0x800>>11) != 0 && int32(selFlags)&2048 != 0 {
						pUsing = *(*uintptr)(unsafe.Pointer(pFrom + 1*80 + 64))
						ii = 0
						for {
							if !(ii < (*TIdList)(unsafe.Pointer(pUsing)).FnId) {
								break
							}
							zUName = (*(*TIdList_item)(unsafe.Pointer(pUsing + 8 + uintptr(ii)*8))).FzName
							pRight = _sqlite3Expr(tls, db, int32(TK_ID), zUName)
							_sqlite3ExprSetErrorOffset(tls, pRight, iErrOfst)
							pNew = _sqlite3ExprListAppend(tls, pParse, pNew, pRight)
							if pNew != 0 {
								pX = pNew + 8 + uintptr((*TExprList)(unsafe.Pointer(pNew)).FnExpr-1)*32
								(*TExprList_item)(unsafe.Pointer(pX)).FzEName = _sqlite3MPrintf(tls, db, __ccgo_ts+21829, libc.VaList(bp+8, zUName))
								libc.SetBitFieldPtr16Uint32(pX+16+4, uint32(2), 0, 0x3)
								libc.SetBitFieldPtr16Uint32(pX+16+4, uint32(1), 7, 0x80)
							}
							goto _11
						_11:
							;
							ii = ii + 1
						}
					} else {
						pUsing = uintptr(0)
					}
					nAdd = int32((*TTable)(unsafe.Pointer(pTab1)).FnCol)
					if (*TTable)(unsafe.Pointer(pTab1)).FtabFlags&512 == 0 && int32(selFlags)&2048 != 0 {
						nAdd = nAdd + 1
					}
					j = 0
					for {
						if !(j < nAdd) {
							break
						}
						if j == int32((*TTable)(unsafe.Pointer(pTab1)).FnCol) {
							zName = _sqlite3RowidAlias(tls, pTab1)
							if zName == 0 {
								goto _12
							}
						} else {
							zName = (*(*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer(pTab1)).FaCol + uintptr(j)*16))).FzCnName
							if pNestedFrom != 0 && int32(uint32(*(*uint16)(unsafe.Pointer(pNestedFrom + 8 + uintptr(j)*32 + 16 + 4))&0x3>>0)) == 3 {
								goto _12
							}
							if zTName != 0 && pNestedFrom != 0 && _sqlite3MatchEName(tls, pNestedFrom+8+uintptr(j)*32, uintptr(0), zTName, uintptr(0), nil) == 0 {
								goto _12
							}
							if (*TSelect)(unsafe.Pointer(p)).FselFlags&131072 == 0 && int32((*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer(pTab1)).FaCol+uintptr(j)*16)).FcolFlags)&2 != 0 {
								goto _12
							}
							if int32((*(*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer(pTab1)).FaCol + uintptr(j)*16))).FcolFlags)&1024 != 0 && zTName == 0 && int32(selFlags)&2048 == 0 {
								goto _12
							}
						}
						tableSeen = int32(1)
						if i > 0 && zTName == 0 && int32(selFlags)&2048 == 0 {
							if int32(*(*uint32)(unsafe.Pointer(pFrom + 24 + 4))&0x800>>11) != 0 && _sqlite3IdListIndex(tls, *(*uintptr)(unsafe.Pointer(pFrom + 64)), zName) >= 0 {
								goto _12
							}
						}
						pRight = _sqlite3Expr(tls, db, int32(TK_ID), zName)
						if (*TSrcList)(unsafe.Pointer(pTabList)).FnSrc > 1 && (int32((*TSrcItem)(unsafe.Pointer(pFrom)).Ffg.Fjointype)&64 == 0 || zTName != 0 || int32(selFlags)&2048 != 0 || !(_inAnyUsingClause(tls, zName, pFrom, (*TSrcList)(unsafe.Pointer(pTabList)).FnSrc-i-1) != 0)) || int32((*TParse)(unsafe.Pointer(pParse)).FeParseMode) >= 2 {
							pLeft = _sqlite3Expr(tls, db, int32(TK_ID), zTabName)
							pExpr = _sqlite3PExpr(tls, pParse, int32(TK_DOT), pLeft, pRight)
							if int32((*TParse)(unsafe.Pointer(pParse)).FeParseMode) >= 2 && (*TExpr)(unsafe.Pointer(pE)).FpLeft != 0 {
								_sqlite3RenameTokenRemap(tls, pParse, pLeft, (*TExpr)(unsafe.Pointer(pE)).FpLeft)
							}
							if zSchemaName != 0 {
								pLeft = _sqlite3Expr(tls, db, int32(TK_ID), zSchemaName)
								pExpr = _sqlite3PExpr(tls, pParse, int32(TK_DOT), pLeft, pExpr)
							}
						} else {
							pExpr = pRight
						}
						_sqlite3ExprSetErrorOffset(tls, pExpr, iErrOfst)
						pNew = _sqlite3ExprListAppend(tls, pParse, pNew, pExpr)
						if pNew == 0 {
							break
						}
						pX1 = pNew + 8 + uintptr((*TExprList)(unsafe.Pointer(pNew)).FnExpr-1)*32
						if int32(selFlags)&2048 != 0 && !(int32((*TParse)(unsafe.Pointer(pParse)).FeParseMode) >= int32(2)) {
							if pNestedFrom != 0 && libc.Bool(libc.Bool(!(int32(0) != 0)) || j < (*TExprList)(unsafe.Pointer(pNestedFrom)).FnExpr) {
								(*TExprList_item)(unsafe.Pointer(pX1)).FzEName = _sqlite3DbStrDup(tls, db, (*(*TExprList_item)(unsafe.Pointer(pNestedFrom + 8 + uintptr(j)*32))).FzEName)
							} else {
								(*TExprList_item)(unsafe.Pointer(pX1)).FzEName = _sqlite3MPrintf(tls, db, __ccgo_ts+21834, libc.VaList(bp+8, zSchemaName, zTabName, zName))
							}
							if j == int32((*TTable)(unsafe.Pointer(pTab1)).FnCol) {
								v1 = int32(ENAME_ROWID)
							} else {
								v1 = int32(ENAME_TAB)
							}
							libc.SetBitFieldPtr16Uint32(pX1+16+4, uint32(v1), 0, 0x3)
							if int32(*(*uint32)(unsafe.Pointer(pFrom + 24 + 4))&0x800>>11) != 0 && _sqlite3IdListIndex(tls, *(*uintptr)(unsafe.Pointer(pFrom + 64)), zName) >= 0 || pUsing != 0 && _sqlite3IdListIndex(tls, pUsing, zName) >= 0 || j < int32((*TTable)(unsafe.Pointer(pTab1)).FnCol) && int32((*(*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer(pTab1)).FaCol + uintptr(j)*16))).FcolFlags)&1024 != 0 {
								libc.SetBitFieldPtr16Uint32(pX1+16+4, uint32(1), 8, 0x100)
							}
						} else {
							if longNames != 0 {
								(*TExprList_item)(unsafe.Pointer(pX1)).FzEName = _sqlite3MPrintf(tls, db, __ccgo_ts+14067, libc.VaList(bp+8, zTabName, zName))
								libc.SetBitFieldPtr16Uint32(pX1+16+4, uint32(0), 0, 0x3)
							} else {
								(*TExprList_item)(unsafe.Pointer(pX1)).FzEName = _sqlite3DbStrDup(tls, db, zName)
								libc.SetBitFieldPtr16Uint32(pX1+16+4, uint32(0), 0, 0x3)
							}
						}
						goto _12
					_12:
						;
						j = j + 1
					}
					goto _8
				_8:
					;
					i = i + 1
					pFrom += 80
				}
				if !(tableSeen != 0) {
					if zTName != 0 {
						_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+21843, libc.VaList(bp+8, zTName))
					} else {
						_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+21861, 0)
					}
				}
			}
			goto _7
		_7:
			;
			k = k + 1
		}
		_sqlite3ExprListDelete(tls, unsafe.Pointer(db), pEList)
		(*TSelect)(unsafe.Pointer(p)).FpEList = pNew
	}
	if (*TSelect)(unsafe.Pointer(p)).FpEList != 0 {
		if (*TExprList)(unsafe.Pointer((*TSelect)(unsafe.Pointer(p)).FpEList)).FnExpr > *(*int32)(unsafe.Pointer(db + 136 + 2*4)) {
			_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+21881, 0)
			return int32(WRC_Abort)
		}
		if elistFlags&uint32(4194312) != 0 {
			*(*Tu32)(unsafe.Pointer(p + 4)) |= uint32(SF_ComplexResult)
		}
	}
	return WRC_Continue
}

func _splitNodeStartree(tls *libc.TLS, pRtree uintptr, aCell uintptr, nCell int32, pLeft uintptr, pRight uintptr, pBboxLeft uintptr, pBboxRight uintptr) (r int32) {
	bp := tls.Alloc(96)
	defer tls.Free(96)
	var aSpare, aaSorted, pBbox, pCell, pTarget, v7, v8 uintptr
	var area, fBestArea, fBestMargin, fBestOverlap, margin, overlap TRtreeDValue
	var iBestDim, iBestLeft, iBestSplit, ii, jj, kk, nLeft int32
	var nByte Tsqlite3_int64
	var _ TRtreeCell
	var _ TRtreeCell
	iBestDim = 0
	iBestSplit = 0
	fBestMargin = float64(0)
	nByte = int64(uint64(int32((*TRtree)(unsafe.Pointer(pRtree)).FnDim)+int32(1)) * (uint64(8) + uint64(nCell)*4))
	aaSorted = Xsqlite3_malloc64(tls, uint64(nByte))
	if !(aaSorted != 0) {
		return int32(SQLITE_NOMEM)
	}
	aSpare = aaSorted + uintptr((*TRtree)(unsafe.Pointer(pRtree)).FnDim)*8 + uintptr(int32((*TRtree)(unsafe.Pointer(pRtree)).FnDim)*nCell)*4
	libc.X__builtin___memset_chk(tls, aaSorted, 0, uint64(nByte), ^t__predefined_size_t(0))
	ii = 0
	for {
		if !(ii < int32((*TRtree)(unsafe.Pointer(pRtree)).FnDim)) {
			break
		}
		*(*uintptr)(unsafe.Pointer(aaSorted + uintptr(ii)*8)) = aaSorted + uintptr((*TRtree)(unsafe.Pointer(pRtree)).FnDim)*8 + uintptr(ii*nCell)*4
		jj = 0
		for {
			if !(jj < nCell) {
				break
			}
			*(*int32)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(aaSorted + uintptr(ii)*8)) + uintptr(jj)*4)) = jj
			goto _2
		_2:
			;
			jj = jj + 1
		}
		_SortByDimension(tls, pRtree, *(*uintptr)(unsafe.Pointer(aaSorted + uintptr(ii)*8)), nCell, ii, aCell, aSpare)
		goto _1
	_1:
		;
		ii = ii + 1
	}
	ii = 0
	for {
		if !(ii < int32((*TRtree)(unsafe.Pointer(pRtree)).FnDim)) {
			break
		}
		margin = float64(0)
		fBestOverlap = float64(0)
		fBestArea = float64(0)
		iBestLeft = 0
		nLeft = ((*TRtree)(unsafe.Pointer(pRtree)).FiNodeSize - 4) / int32((*TRtree)(unsafe.Pointer(pRtree)).FnBytesPerCell) / 3
		for {
			if !(nLeft <= nCell-((*TRtree)(unsafe.Pointer(pRtree)).FiNodeSize-4)/int32((*TRtree)(unsafe.Pointer(pRtree)).FnBytesPerCell)/3) {
				break
			}
			libc.X__builtin___memcpy_chk(tls, bp, aCell+uintptr(*(*int32)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(aaSorted + uintptr(ii)*8)))))*48, uint64(48), ^t__predefined_size_t(0))
			libc.X__builtin___memcpy_chk(tls, bp+48, aCell+uintptr(*(*int32)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(aaSorted + uintptr(ii)*8)) + uintptr(nCell-1)*4)))*48, uint64(48), ^t__predefined_size_t(0))
			kk = int32(1)
			for {
				if !(kk < nCell-1) {
					break
				}
				if kk < nLeft {
					_cellUnion(tls, pRtree, unsafe.Pointer(bp), unsafe.Pointer(aCell+uintptr(*(*int32)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(aaSorted + uintptr(ii)*8)) + uintptr(kk)*4)))*48))
				} else {
					_cellUnion(tls, pRtree, unsafe.Pointer(bp+48), unsafe.Pointer(aCell+uintptr(*(*int32)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(aaSorted + uintptr(ii)*8)) + uintptr(kk)*4)))*48))
				}
				goto _5
			_5:
				;
				kk = kk + 1
			}
			margin = margin + _cellMargin(tls, pRtree, unsafe.Pointer(bp))
			margin = margin + _cellMargin(tls, pRtree, unsafe.Pointer(bp+48))
			overlap = _cellOverlap(tls, pRtree, unsafe.Pointer(bp), unsafe.Pointer(bp+48), int32(1))
			area = _cellArea(tls, pRtree, unsafe.Pointer(bp)) + _cellArea(tls, pRtree, unsafe.Pointer(bp+48))
			if nLeft == ((*TRtree)(unsafe.Pointer(pRtree)).FiNodeSize-4)/int32((*TRtree)(unsafe.Pointer(pRtree)).FnBytesPerCell)/3 || overlap < fBestOverlap || overlap == fBestOverlap && area < fBestArea {
				iBestLeft = nLeft
				fBestOverlap = overlap
				fBestArea = area
			}
			goto _4
		_4:
			;
			nLeft = nLeft + 1
		}
		if ii == 0 || margin < fBestMargin {
			iBestDim = ii
			fBestMargin = margin
			iBestSplit = iBestLeft
		}
		goto _3
	_3:
		;
		ii = ii + 1
	}
	libc.X__builtin___memcpy_chk(tls, pBboxLeft, aCell+uintptr(*(*int32)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(aaSorted + uintptr(iBestDim)*8)))))*48, uint64(48), ^t__predefined_size_t(0))
	libc.X__builtin___memcpy_chk(tls, pBboxRight, aCell+uintptr(*(*int32)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(aaSorted + uintptr(iBestDim)*8)) + uintptr(iBestSplit)*4)))*48, uint64(48), ^t__predefined_size_t(0))
	ii = 0
	for {
		if !(ii < nCell) {
			break
		}
		if ii < iBestSplit {
			v7 = pLeft
		} else {
			v7 = pRight
		}
		pTarget = v7
		if ii < iBestSplit {
			v8 = pBboxLeft
		} else {
			v8 = pBboxRight
		}
		pBbox = v8
		pCell = aCell + uintptr(*(*int32)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(aaSorted + uintptr(iBestDim)*8)) + uintptr(ii)*4)))*48
		_nodeInsertCell(tls, pRtree, pTarget, pCell)
		_cellUnion(tls, pRtree, unsafe.Pointer(pBbox), unsafe.Pointer(pCell))
		goto _6
	_6:
		;
		ii = ii + 1
	}
	Xsqlite3_free(tls, aaSorted)
	return SQLITE_OK
}

func _sqlite3AuthRead(tls *libc.TLS, pParse uintptr, pExpr uintptr, pSchema uintptr, pTabList uintptr) {
	var iCol, iDb, iSrc int32
	var pTab, zCol uintptr
	pTab = uintptr(0)
	iDb = _sqlite3SchemaToIndex(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, pSchema)
	if iDb < 0 {
		return
	}
	if int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 78 {
		pTab = (*TParse)(unsafe.Pointer(pParse)).FpTriggerTab
	} else {
		iSrc = 0
		for {
			if !(iSrc < (*TSrcList)(unsafe.Pointer(pTabList)).FnSrc) {
				break
			}
			if (*TExpr)(unsafe.Pointer(pExpr)).FiTable == (*(*TSrcItem)(unsafe.Pointer(pTabList + 8 + uintptr(iSrc)*80))).FiCursor {
				pTab = (*(*TSrcItem)(unsafe.Pointer(pTabList + 8 + uintptr(iSrc)*80))).FpSTab
				break
			}
			goto _1
		_1:
			;
			iSrc = iSrc + 1
		}
	}
	iCol = int32((*TExpr)(unsafe.Pointer(pExpr)).FiColumn)
	if pTab == 0 {
		return
	}
	if iCol >= 0 {
		zCol = (*(*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer(pTab)).FaCol + uintptr(iCol)*16))).FzCnName
	} else {
		if int32((*TTable)(unsafe.Pointer(pTab)).FiPKey) >= 0 {
			zCol = (*(*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer(pTab)).FaCol + uintptr((*TTable)(unsafe.Pointer(pTab)).FiPKey)*16))).FzCnName
		} else {
			zCol = __ccgo_ts + 8591
		}
	}
	if int32(SQLITE_IGNORE) == _sqlite3AuthReadCol(tls, pParse, (*TTable)(unsafe.Pointer(pTab)).FzName, zCol, iDb) {
		(*TExpr)(unsafe.Pointer(pExpr)).Fop = uint8(TK_NULL)
	}
}

func _sqlite3BitvecSet(tls *libc.TLS, p uintptr, i Tu32) (r int32) {
	var aiValues, v1 uintptr
	var bin, h, v2 Tu32
	var j uint32
	var rc int32
	if p == 0 {
		return SQLITE_OK
	}
	i = i - 1
	for uint64((*TBitvec)(unsafe.Pointer(p)).FiSize) > uint64(500)/uint64(8)*uint64(8)/uint64(1)*uint64(8) && (*TBitvec)(unsafe.Pointer(p)).FiDivisor != 0 {
		bin = i / (*TBitvec)(unsafe.Pointer(p)).FiDivisor
		i = i % (*TBitvec)(unsafe.Pointer(p)).FiDivisor
		if *(*uintptr)(unsafe.Pointer(p + 16 + uintptr(bin)*8)) == 0 {
			*(*uintptr)(unsafe.Pointer(p + 16 + uintptr(bin)*8)) = _sqlite3BitvecCreate(tls, (*TBitvec)(unsafe.Pointer(p)).FiDivisor)
			if *(*uintptr)(unsafe.Pointer(p + 16 + uintptr(bin)*8)) == 0 {
				return int32(SQLITE_NOMEM)
			}
		}
		p = *(*uintptr)(unsafe.Pointer(p + 16 + uintptr(bin)*8))
	}
	if uint64((*TBitvec)(unsafe.Pointer(p)).FiSize) <= uint64(500)/uint64(8)*uint64(8)/uint64(1)*uint64(8) {
		v1 = p + 16 + uintptr(i/8)
		*(*Tu8)(unsafe.Pointer(v1)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v1))) | int32(1)<<(i&uint32(7)))
		return SQLITE_OK
	}
	v2 = i
	i = i + 1
	h = uint32(uint64(v2*uint32(1)) % (uint64(500) / uint64(8) * uint64(8) / uint64(4)))
	if !(*(*Tu32)(unsafe.Pointer(p + 16 + uintptr(h)*4)) != 0) {
		if uint64((*TBitvec)(unsafe.Pointer(p)).FnSet) < uint64(500)/uint64(8)*uint64(8)/uint64(4)-uint64(1) {
			goto bitvec_set_end
		} else {
			goto bitvec_set_rehash
		}
	}
	for cond := true; cond; cond = *(*Tu32)(unsafe.Pointer(p + 16 + uintptr(h)*4)) != 0 {
		if *(*Tu32)(unsafe.Pointer(p + 16 + uintptr(h)*4)) == i {
			return SQLITE_OK
		}
		h = h + 1
		if uint64(h) >= uint64(500)/uint64(8)*uint64(8)/uint64(4) {
			h = uint32(0)
		}
	}
	goto bitvec_set_rehash
bitvec_set_rehash:
	;
	if uint64((*TBitvec)(unsafe.Pointer(p)).FnSet) >= uint64(500)/uint64(8)*uint64(8)/uint64(4)/uint64(2) {
		aiValues = _sqlite3DbMallocRaw(tls, uintptr(0), uint64(496))
		if aiValues == 0 {
			return int32(SQLITE_NOMEM)
		} else {
			libc.X__builtin___memcpy_chk(tls, aiValues, p+16, uint64(496), ^t__predefined_size_t(0))
			*(*[496]byte)(unsafe.Pointer(p + 16)) = [496]byte{}
			(*TBitvec)(unsafe.Pointer(p)).FiDivisor = (*TBitvec)(unsafe.Pointer(p)).FiSize / uint32(uint64(500)/uint64(8)*uint64(8)/uint64(8))
			if (*TBitvec)(unsafe.Pointer(p)).FiSize%uint32(uint64(500)/uint64(8)*uint64(8)/uint64(8)) != 0 {
				(*TBitvec)(unsafe.Pointer(p)).FiDivisor = (*TBitvec)(unsafe.Pointer(p)).FiDivisor + 1
			}
			if uint64((*TBitvec)(unsafe.Pointer(p)).FiDivisor) < uint64(500)/uint64(8)*uint64(8)/uint64(1)*uint64(8) {
				(*TBitvec)(unsafe.Pointer(p)).FiDivisor = uint32(uint64(500) / uint64(8) * uint64(8) / uint64(1) * uint64(8))
			}
			rc = _sqlite3BitvecSet(tls, p, i)
			j = uint32(0)
			for {
				if !(uint64(j) < uint64(500)/uint64(8)*uint64(8)/uint64(4)) {
					break
				}
				if *(*Tu32)(unsafe.Pointer(aiValues + uintptr(j)*4)) != 0 {
					rc = rc | _sqlite3BitvecSet(tls, p, *(*Tu32)(unsafe.Pointer(aiValues + uintptr(j)*4)))
				}
				goto _3
			_3:
				;
				j = j + 1
			}
			_sqlite3DbFree__ccgo_gp(tls, nil, aiValues)
			return rc
		}
	}
	goto bitvec_set_end
bitvec_set_end:
	;
	(*TBitvec)(unsafe.Pointer(p)).FnSet = (*TBitvec)(unsafe.Pointer(p)).FnSet + 1
	*(*Tu32)(unsafe.Pointer(p + 16 + uintptr(h)*4)) = i
	return SQLITE_OK
}

func _sqlite3CorruptError(tls *libc.TLS, lineno int32) (r int32) {
	return _sqlite3ReportError(tls, int32(SQLITE_CORRUPT), lineno, __ccgo_ts+26829)
}

func _sqlite3ExpandSubquery(tls *libc.TLS, pParse uintptr, pFrom uintptr) (r int32) {
	var pSel, pTab, v1 uintptr
	var v2 int32
	pSel = (*TSubquery)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pFrom + 72)))).FpSelect
	v1 = _sqlite3DbMallocZero(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, uint64(120))
	pTab = v1
	(*TSrcItem)(unsafe.Pointer(pFrom)).FpSTab = v1
	if pTab == 0 {
		return int32(SQLITE_NOMEM)
	}
	(*TTable)(unsafe.Pointer(pTab)).FnTabRef = uint32(1)
	if (*TSrcItem)(unsafe.Pointer(pFrom)).FzAlias != 0 {
		(*TTable)(unsafe.Pointer(pTab)).FzName = _sqlite3DbStrDup(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, (*TSrcItem)(unsafe.Pointer(pFrom)).FzAlias)
	} else {
		bp := tls.Alloc(16)
		defer tls.Free(16)
		(*TTable)(unsafe.Pointer(pTab)).FzName = _sqlite3MPrintf(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, __ccgo_ts+21755, libc.VaList(bp+8, pFrom))
	}
	for (*TSelect)(unsafe.Pointer(pSel)).FpPrior != 0 {
		pSel = (*TSelect)(unsafe.Pointer(pSel)).FpPrior
	}
	_sqlite3ColumnsFromExprList(tls, pParse, (*TSelect)(unsafe.Pointer(pSel)).FpEList, pTab+54, pTab+8)
	(*TTable)(unsafe.Pointer(pTab)).FiPKey = int16(-int32(1))
	(*TTable)(unsafe.Pointer(pTab)).FeTabType = uint8(TABTYP_VIEW)
	(*TTable)(unsafe.Pointer(pTab)).FnRowLogEst = int16(200)
	*(*Tu32)(unsafe.Pointer(pTab + 48)) |= uint32(16896)
	if (*TParse)(unsafe.Pointer(pParse)).FnErr != 0 {
		v2 = int32(SQLITE_ERROR)
	} else {
		v2 = SQLITE_OK
	}
	return v2
}

func _sqlite3ExprAddFunctionOrderBy(tls *libc.TLS, pParse uintptr, pExpr uintptr, pOrderBy uintptr) {
	var db, pOB uintptr
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	if pOrderBy == 0 {
		return
	}
	if pExpr == 0 {
		_sqlite3ExprListDelete(tls, unsafe.Pointer(db), pOrderBy)
		return
	}
	if *(*uintptr)(unsafe.Pointer(pExpr + 32)) == 0 || (*TExprList)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pExpr + 32)))).FnExpr == 0 {
		_sqlite3ParserAddCleanup(tls, pParse, __ccgo_fp(callback_sqlite3ExprListDeleteGeneric()), pOrderBy)
		return
	}
	if (*TExpr)(unsafe.Pointer(pExpr)).Fflags&uint32(16777216) != 0 && int32((*TWindow)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pExpr + 64)))).FeFrmType) != 167 {
		_sqlite3ExprOrderByAggregateError(tls, pParse, pExpr)
		_sqlite3ExprListDelete(tls, unsafe.Pointer(db), pOrderBy)
		return
	}
	if (*TExprList)(unsafe.Pointer(pOrderBy)).FnExpr > *(*int32)(unsafe.Pointer(db + 136 + 2*4)) {
		_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+8019, 0)
		_sqlite3ExprListDelete(tls, unsafe.Pointer(db), pOrderBy)
		return
	}
	pOB = _sqlite3ExprAlloc(tls, db, int32(TK_ORDER), nil, 0)
	if pOB == 0 {
		_sqlite3ExprListDelete(tls, unsafe.Pointer(db), pOrderBy)
		return
	}
	*(*uintptr)(unsafe.Pointer(pOB + 32)) = pOrderBy
	(*TExpr)(unsafe.Pointer(pExpr)).FpLeft = pOB
	*(*Tu32)(unsafe.Pointer(pOB + 4)) |= uint32(131072)
}

func _sqlite3ExprFunction(tls *libc.TLS, pParse uintptr, pList uintptr, pToken uintptr, eDistinct int32) (r uintptr) {
	var db, pNew uintptr
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	pNew = _sqlite3ExprAlloc(tls, db, int32(TK_FUNCTION), unsafe.Pointer(pToken), int32(1))
	if pNew == 0 {
		_sqlite3ExprListDelete(tls, unsafe.Pointer(db), pList)
		return uintptr(0)
	}
	*(*int32)(unsafe.Pointer(pNew + 52)) = int32(int64((*TToken)(unsafe.Pointer(pToken)).Fz) - int64((*TParse)(unsafe.Pointer(pParse)).FzTail))
	if pList != 0 && (*TExprList)(unsafe.Pointer(pList)).FnExpr > *(*int32)(unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb + 136 + 6*4)) && !((*TParse)(unsafe.Pointer(pParse)).Fnested != 0) {
		bp := tls.Alloc(16)
		defer tls.Free(16)
		_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+8349, libc.VaList(bp+8, pToken))
	}
	*(*uintptr)(unsafe.Pointer(pNew + 32)) = pList
	*(*Tu32)(unsafe.Pointer(pNew + 4)) |= uint32(8)
	_sqlite3ExprSetHeightAndFlags(tls, pParse, pNew)
	if eDistinct == 1 {
		*(*Tu32)(unsafe.Pointer(pNew + 4)) |= uint32(4)
	}
	return pNew
}

func _sqlite3ExprFunctionUsable(tls *libc.TLS, pParse uintptr, pExpr uintptr, pDef uintptr) {
	if (*TExpr)(unsafe.Pointer(pExpr)).Fflags&uint32(1073741824) != 0 || int32((*TParse)(unsafe.Pointer(pParse)).FprepFlags)&32 != 0 {
		bp := tls.Alloc(16)
		defer tls.Free(16)
		if (*TFuncDef)(unsafe.Pointer(pDef)).FfuncFlags&524288 != 0 || (*Tsqlite3)(unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb)).Fflags&128 == 0 {
			_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+8433, libc.VaList(bp+8, pExpr))
		}
	}
}

func _sqlite3ExprOrderByAggregateError(tls *libc.TLS, pParse uintptr, p uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+8383, libc.VaList(bp+8, p))
}

func _sqlite3Fts5BufferFree(tls *libc.TLS, pBuf uintptr) {
	Xsqlite3_free(tls, (*TFts5Buffer)(unsafe.Pointer(pBuf)).Fp)
	*(*[16]byte)(unsafe.Pointer(pBuf)) = [16]byte{}
}

func _sqlite3Fts5ExprClearPoslists(tls *libc.TLS, pExpr uintptr, bLive int32) (r uintptr) {
	var i int32
	var pBuf, pNode, pRet uintptr
	pRet = Xsqlite3_malloc64(tls, uint64(uint64(16)*uint64((*TFts5Expr)(unsafe.Pointer(pExpr)).FnPhrase)))
	if pRet != 0 {
		libc.X__builtin___memset_chk(tls, pRet, 0, uint64(16)*uint64((*TFts5Expr)(unsafe.Pointer(pExpr)).FnPhrase), ^t__predefined_size_t(0))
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

func _sqlite3Fts5PoslistReaderInit(tls *libc.TLS, a uintptr, n int32, pIter uintptr) (r int32) {
	*(*[32]byte)(unsafe.Pointer(pIter)) = [32]byte{}
	(*TFts5PoslistReader)(unsafe.Pointer(pIter)).Fa = a
	(*TFts5PoslistReader)(unsafe.Pointer(pIter)).Fn = n
	_sqlite3Fts5PoslistReaderNext(tls, pIter)
	return int32((*TFts5PoslistReader)(unsafe.Pointer(pIter)).FbEof)
}

func _sqlite3IndexedByLookup(tls *libc.TLS, pParse uintptr, pFrom uintptr) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var pIdx, pTab, zIndexedBy uintptr
	pTab = (*TSrcItem)(unsafe.Pointer(pFrom)).FpSTab
	zIndexedBy = *(*uintptr)(unsafe.Pointer(pFrom + 48))
	pIdx = (*TTable)(unsafe.Pointer(pTab)).FpIndex
	for {
		if !(pIdx != 0 && _sqlite3StrICmp(tls, (*TIndex)(unsafe.Pointer(pIdx)).FzName, zIndexedBy) != 0) {
			break
		}
		goto _1
	_1:
		;
		pIdx = (*TIndex)(unsafe.Pointer(pIdx)).FpNext
	}
	if !(pIdx != 0) {
		_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+21518, libc.VaList(bp+8, zIndexedBy, 0))
		libc.SetBitFieldPtr16Uint32(pParse+40, uint32(1), 8, 0x100)
		return int32(SQLITE_ERROR)
	}
	*(*uintptr)(unsafe.Pointer(pFrom + 56)) = pIdx
	return SQLITE_OK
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

func _sqlite3ProcessJoin(tls *libc.TLS, pParse uintptr, p uintptr) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var bSeenTFunc, i, iLeft, iLeftCol, iRightCol, j, v2 int32
	var db, pE1, pE2, pEq, pFuncArgs, pLeft, pList, pRight, pRightTab, pSrc, pUsing, zName, zName1 uintptr
	var joinType Tu32
	bSeenTFunc = 0
	pSrc = (*TSelect)(unsafe.Pointer(p)).FpSrc
	pLeft = pSrc + 8
	pRight = pLeft + 1*80
	i = 0
	for {
		if !(i < (*TSrcList)(unsafe.Pointer(pSrc)).FnSrc-1) {
			break
		}
		pRightTab = (*TSrcItem)(unsafe.Pointer(pRight)).FpSTab
		if (*TSrcItem)(unsafe.Pointer(pLeft)).FpSTab == 0 || pRightTab == 0 {
			goto _1
		}
		if int32((*TSrcItem)(unsafe.Pointer(pRight)).Ffg.Fjointype)&32 != 0 {
			v2 = int32(EP_OuterON)
		} else {
			v2 = int32(EP_InnerON)
		}
		joinType = uint32(v2)
		if int32((*TSrcItem)(unsafe.Pointer(pRight)).Ffg.Fjointype)&4 != 0 {
			pUsing = uintptr(0)
			if int32(*(*uint32)(unsafe.Pointer(pRight + 24 + 4))&0x800>>11) != 0 || *(*uintptr)(unsafe.Pointer(pRight + 64)) != 0 {
				_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+20820, libc.VaList(bp+8, 0))
				return int32(1)
			}
			j = 0
			for {
				if !(j < int32((*TTable)(unsafe.Pointer(pRightTab)).FnCol)) {
					break
				}
				if int32((*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer(pRightTab)).FaCol+uintptr(j)*16)).FcolFlags)&2 != 0 {
					goto _3
				}
				zName = (*(*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer(pRightTab)).FaCol + uintptr(j)*16))).FzCnName
				if _tableAndColumnIndex(tls, pSrc, 0, i, zName, nil, nil, int32(1)) != 0 {
					pUsing = _sqlite3IdListAppend(tls, pParse, pUsing, uintptr(0))
					if pUsing != 0 {
						(*(*TIdList_item)(unsafe.Pointer(pUsing + 8 + uintptr((*TIdList)(unsafe.Pointer(pUsing)).FnId-1)*8))).FzName = _sqlite3DbStrDup(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, zName)
					}
				}
				goto _3
			_3:
				;
				j = j + 1
			}
			if pUsing != 0 {
				libc.SetBitFieldPtr32Uint32(pRight+24+4, uint32(1), 11, 0x800)
				libc.SetBitFieldPtr32Uint32(pRight+24+4, uint32(1), 13, 0x2000)
				*(*uintptr)(unsafe.Pointer(pRight + 64)) = pUsing
			}
			if (*TParse)(unsafe.Pointer(pParse)).FnErr != 0 {
				return int32(1)
			}
		}
		if int32(*(*uint32)(unsafe.Pointer(pRight + 24 + 4))&0x800>>11) != 0 {
			pList = *(*uintptr)(unsafe.Pointer(pRight + 64))
			db = (*TParse)(unsafe.Pointer(pParse)).Fdb
			j = 0
			for {
				if !(j < (*TIdList)(unsafe.Pointer(pList)).FnId) {
					break
				}
				zName1 = (*(*TIdList_item)(unsafe.Pointer(pList + 8 + uintptr(j)*8))).FzName
				iRightCol = _sqlite3ColumnIndex(tls, pRightTab, zName1)
				if iRightCol < 0 || _tableAndColumnIndex(tls, pSrc, 0, i, zName1, unsafe.Pointer(&iLeft), unsafe.Pointer(&iLeftCol), int32(*(*uint32)(unsafe.Pointer(pRight + 24 + 4))&0x2000>>13)) == 0 {
					_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+20870, libc.VaList(bp+8, zName1))
					return int32(1)
				}
				pE1 = _sqlite3CreateColumnExpr(tls, db, pSrc, iLeft, iLeftCol)
				_sqlite3SrcItemColumnUsed(tls, pSrc+8+uintptr(iLeft)*80, iLeftCol)
				if int32((*(*TSrcItem)(unsafe.Pointer(pSrc + 8))).Ffg.Fjointype)&64 != 0 && (*TParse)(unsafe.Pointer(pParse)).FnErr == 0 {
					pFuncArgs = uintptr(0)
					*(*Tu32)(unsafe.Pointer(pE1 + 4)) |= uint32(2097152)
					for _tableAndColumnIndex(tls, pSrc, iLeft+1, i, zName1, unsafe.Pointer(&iLeft), unsafe.Pointer(&iLeftCol), int32(*(*uint32)(unsafe.Pointer(pRight + 24 + 4))&0x2000>>13)) != 0 {
						if int32(*(*uint32)(unsafe.Pointer(pSrc + 8 + uintptr(iLeft)*80 + 24 + 4))&0x800>>11) == 0 || _sqlite3IdListIndex(tls, *(*uintptr)(unsafe.Pointer(pSrc + 8 + uintptr(iLeft)*80 + 64)), zName1) < 0 {
							_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+20934, libc.VaList(bp+8, zName1))
							break
						}
						pFuncArgs = _sqlite3ExprListAppend(tls, pParse, pFuncArgs, pE1)
						pE1 = _sqlite3CreateColumnExpr(tls, db, pSrc, iLeft, iLeftCol)
						_sqlite3SrcItemColumnUsed(tls, pSrc+8+uintptr(iLeft)*80, iLeftCol)
					}
					if pFuncArgs != 0 {
						pFuncArgs = _sqlite3ExprListAppend(tls, pParse, pFuncArgs, pE1)
						pE1 = _sqlite3ExprFunction(tls, pParse, pFuncArgs, uintptr(unsafe.Pointer(&_tkCoalesce)), 0)
						if pE1 != 0 {
							(*TExpr)(unsafe.Pointer(pE1)).FaffExpr = int8(SQLITE_AFF_DEFER)
						}
					}
				} else {
					if int32((*(*TSrcItem)(unsafe.Pointer(pSrc + 8 + uintptr(i+1)*80))).Ffg.Fjointype)&8 != 0 && (*TParse)(unsafe.Pointer(pParse)).FnErr == 0 {
						*(*Tu32)(unsafe.Pointer(pE1 + 4)) |= uint32(2097152)
					}
				}
				pE2 = _sqlite3CreateColumnExpr(tls, db, pSrc, i+1, iRightCol)
				_sqlite3SrcItemColumnUsed(tls, pRight, iRightCol)
				pEq = _sqlite3PExpr(tls, pParse, int32(TK_EQ), pE1, pE2)
				if pEq != 0 {
					*(*Tu32)(unsafe.Pointer(pEq + 4)) |= joinType
					*(*int32)(unsafe.Pointer(pEq + 52)) = (*TExpr)(unsafe.Pointer(pE2)).FiTable
				}
				(*TSelect)(unsafe.Pointer(p)).FpWhere = _sqlite3ExprAnd(tls, pParse, (*TSelect)(unsafe.Pointer(p)).FpWhere, pEq)
				goto _4
			_4:
				;
				j = j + 1
			}
		} else {
			if *(*uintptr)(unsafe.Pointer(pRight + 64)) != 0 {
				_sqlite3SetJoinExpr(tls, *(*uintptr)(unsafe.Pointer(pRight + 64)), (*TSrcItem)(unsafe.Pointer(pRight)).FiCursor, joinType)
				(*TSelect)(unsafe.Pointer(p)).FpWhere = _sqlite3ExprAnd(tls, pParse, (*TSelect)(unsafe.Pointer(p)).FpWhere, *(*uintptr)(unsafe.Pointer(pRight + 64)))
				*(*uintptr)(unsafe.Pointer(pRight + 64)) = uintptr(0)
				libc.SetBitFieldPtr32Uint32(pRight+24+4, uint32(1), 12, 0x1000)
				*(*Tu32)(unsafe.Pointer(p + 4)) |= uint32(SF_OnToWhere)
			}
		}
		if bSeenTFunc == 0 {
			bSeenTFunc = libc.BoolInt32(int32(*(*uint32)(unsafe.Pointer(pLeft + 24 + 4))&0x8>>3) != 0 && *(*uintptr)(unsafe.Pointer(pLeft + 48)) != 0)
		}
		if int32(*(*uint32)(unsafe.Pointer(pRight + 24 + 4))&0x8>>3) != 0 && joinType == 1 && *(*uintptr)(unsafe.Pointer(pRight + 48)) != 0 || bSeenTFunc != 0 && joinType == 1 {
			*(*Tu32)(unsafe.Pointer(p + 4)) |= uint32(SF_OnToWhere)
		}
		goto _1
	_1:
		;
		i = i + 1
		pRight += 80
		pLeft += 80
	}
	return 0
}

func _sqlite3ReferencesSrcList(tls *libc.TLS, pParse uintptr, pExpr uintptr, pSrcList uintptr) (r int32) {
	bp := tls.Alloc(80)
	defer tls.Free(80)
	var _ TWalker
	var _ TRefSrcList
	*(*[48]byte)(unsafe.Pointer(bp)) = [48]byte{}
	*(*[32]byte)(unsafe.Pointer(bp + 48)) = [32]byte{}
	(*(*TWalker)(unsafe.Pointer(bp))).FxExprCallback = __ccgo_fp(_exprRefToSrcList)
	(*(*TWalker)(unsafe.Pointer(bp))).FxSelectCallback = __ccgo_fp(_selectRefEnter)
	(*(*TWalker)(unsafe.Pointer(bp))).FxSelectCallback2 = __ccgo_fp(_selectRefLeave)
	*(*uintptr)(unsafe.Add(unsafe.Pointer(&(*(*TWalker)(unsafe.Pointer(bp))).Fu), 0)) = bp + 48
	(*(*TRefSrcList)(unsafe.Pointer(bp + 48))).Fdb = (*TParse)(unsafe.Pointer(pParse)).Fdb
	(*(*TRefSrcList)(unsafe.Pointer(bp + 48))).FpRef = pSrcList
	_sqlite3WalkExprList(tls, bp, *(*uintptr)(unsafe.Pointer(pExpr + 32)))
	if (*TExpr)(unsafe.Pointer(pExpr)).FpLeft != 0 {
		_sqlite3WalkExprList(tls, bp, *(*uintptr)(unsafe.Pointer((*TExpr)(unsafe.Pointer(pExpr)).FpLeft + 32)))
	}
	if (*TExpr)(unsafe.Pointer(pExpr)).Fflags&uint32(16777216) != 0 {
		_sqlite3WalkExpr(tls, bp, (*TWindow)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pExpr + 64)))).FpFilter)
	}
	if (*(*TRefSrcList)(unsafe.Pointer(bp + 48))).FaiExclude != 0 {
		_sqlite3DbNNFreeNN(tls, unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb), (*(*TRefSrcList)(unsafe.Pointer(bp + 48))).FaiExclude)
	}
	if int32((*(*TWalker)(unsafe.Pointer(bp))).FeCode)&1 != 0 {
		return int32(1)
	} else {
		if (*(*TWalker)(unsafe.Pointer(bp))).FeCode != 0 {
			return 0
		} else {
			return -int32(1)
		}
	}
	return r
}

func _sqlite3RenameExprUnmap(tls *libc.TLS, pParse uintptr, pExpr uintptr) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var eMode Tu8
	var _ TWalker
	eMode = (*TParse)(unsafe.Pointer(pParse)).FeParseMode
	*(*[48]byte)(unsafe.Pointer(bp)) = [48]byte{}
	(*(*TWalker)(unsafe.Pointer(bp))).FpParse = pParse
	(*(*TWalker)(unsafe.Pointer(bp))).FxExprCallback = __ccgo_fp(_renameUnmapExprCb)
	(*(*TWalker)(unsafe.Pointer(bp))).FxSelectCallback = __ccgo_fp(_renameUnmapSelectCb)
	(*TParse)(unsafe.Pointer(pParse)).FeParseMode = uint8(PARSE_MODE_UNMAP)
	_sqlite3WalkExpr(tls, bp, pExpr)
	(*TParse)(unsafe.Pointer(pParse)).FeParseMode = eMode
}

func _sqlite3RenameExprlistUnmap(tls *libc.TLS, pParse uintptr, pEList uintptr) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var i int32
	var _ TWalker
	if pEList != 0 {
		*(*[48]byte)(unsafe.Pointer(bp)) = [48]byte{}
		(*(*TWalker)(unsafe.Pointer(bp))).FpParse = pParse
		(*(*TWalker)(unsafe.Pointer(bp))).FxExprCallback = __ccgo_fp(_renameUnmapExprCb)
		_sqlite3WalkExprList(tls, bp, pEList)
		i = 0
		for {
			if !(i < (*TExprList)(unsafe.Pointer(pEList)).FnExpr) {
				break
			}
			if int32(uint32(*(*uint16)(unsafe.Pointer(pEList + 8 + uintptr(i)*32 + 16 + 4))&0x3>>0)) == ENAME_NAME {
				_sqlite3RenameTokenRemap(tls, pParse, uintptr(0), (*(*TExprList_item)(unsafe.Pointer(pEList + 8 + uintptr(i)*32))).FzEName)
			}
			goto _1
		_1:
			;
			i = i + 1
		}
	}
}

func _sqlite3ResolveOrderGroupBy(tls *libc.TLS, pParse uintptr, pSelect uintptr, pOrderBy uintptr, zType uintptr) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var db, pEList, pItem uintptr
	var i int32
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	if pOrderBy == 0 || (*Tsqlite3)(unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb)).FmallocFailed != 0 || int32((*TParse)(unsafe.Pointer(pParse)).FeParseMode) >= 2 {
		return 0
	}
	if (*TExprList)(unsafe.Pointer(pOrderBy)).FnExpr > *(*int32)(unsafe.Pointer(db + 136 + 2*4)) {
		_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+8120, libc.VaList(bp+8, zType))
		return int32(1)
	}
	pEList = (*TSelect)(unsafe.Pointer(pSelect)).FpEList
	i = 0
	pItem = pOrderBy + 8
	for {
		if !(i < (*TExprList)(unsafe.Pointer(pOrderBy)).FnExpr) {
			break
		}
		if (*(*struct {
			FiOrderByCol Tu16
			FiAlias      Tu16
		})(unsafe.Pointer(pItem + 24))).FiOrderByCol != 0 {
			if int32((*(*struct {
				FiOrderByCol Tu16
				FiAlias      Tu16
			})(unsafe.Pointer(pItem + 24))).FiOrderByCol) > (*TExprList)(unsafe.Pointer(pEList)).FnExpr {
				_resolveOutOfRangeError(tls, pParse, zType, i+1, (*TExprList)(unsafe.Pointer(pEList)).FnExpr, uintptr(0))
				return int32(1)
			}
			_resolveAlias(tls, pParse, pEList, int32((*(*struct {
				FiOrderByCol Tu16
				FiAlias      Tu16
			})(unsafe.Pointer(pItem + 24))).FiOrderByCol)-1, (*TExprList_item)(unsafe.Pointer(pItem)).FpExpr, 0)
		}
		goto _1
	_1:
		;
		i = i + 1
		pItem += 32
	}
	return 0
}

func _sqlite3RowidAlias(tls *libc.TLS, pTab uintptr) (r uintptr) {
	var azOpt [3]uintptr
	var ii int32
	azOpt = [3]uintptr{0: __ccgo_ts + 8583, 1: __ccgo_ts + 8591, 2: __ccgo_ts + 8597}
	ii = 0
	for {
		if !(ii < int32(uint64(24)/uint64(8))) {
			break
		}
		if _sqlite3ColumnIndex(tls, pTab, azOpt[ii]) < 0 {
			return azOpt[ii]
		}
		goto _1
	_1:
		;
		ii = ii + 1
	}
	return uintptr(0)
}

func _sqlite3RtreeInit(tls *libc.TLS, db uintptr) (r int32) {
	var c, c1 uintptr
	var rc, utf8 int32
	utf8 = int32(SQLITE_UTF8)
	rc = Xsqlite3_create_function(tls, db, __ccgo_ts+30777, int32(2), utf8, uintptr(0), __ccgo_fp(_rtreenode), uintptr(0), uintptr(0))
	if rc == SQLITE_OK {
		rc = Xsqlite3_create_function(tls, db, __ccgo_ts+30787, int32(1), utf8, uintptr(0), __ccgo_fp(_rtreedepth), uintptr(0), uintptr(0))
	}
	if rc == SQLITE_OK {
		rc = Xsqlite3_create_function(tls, db, __ccgo_ts+30798, -int32(1), utf8, uintptr(0), __ccgo_fp(_rtreecheck), uintptr(0), uintptr(0))
	}
	if rc == SQLITE_OK {
		c = uintptr(0)
		rc = Xsqlite3_create_module_v2(tls, db, __ccgo_ts+30521, uintptr(unsafe.Pointer(&_rtreeModule)), c, uintptr(0))
	}
	if rc == SQLITE_OK {
		c1 = uintptr(1)
		rc = Xsqlite3_create_module_v2(tls, db, __ccgo_ts+30809, uintptr(unsafe.Pointer(&_rtreeModule)), c1, uintptr(0))
	}
	if rc == SQLITE_OK {
		rc = _sqlite3_geopoly_init(tls, db)
	}
	return rc
}

func _sqlite3SelectCheckOnClauses(tls *libc.TLS, pParse uintptr, pSelect uintptr) {
	bp := tls.Alloc(80)
	defer tls.Free(80)
	var ii, jj int32
	var pItem, pItem2 uintptr
	var _ TCheckOnCtx
	var _ TWalker
	*(*[48]byte)(unsafe.Pointer(bp)) = [48]byte{}
	(*(*TWalker)(unsafe.Pointer(bp))).FpParse = pParse
	(*(*TWalker)(unsafe.Pointer(bp))).FxExprCallback = __ccgo_fp(_selectCheckOnClausesExpr)
	(*(*TWalker)(unsafe.Pointer(bp))).FxSelectCallback = __ccgo_fp(_selectCheckOnClausesSelect)
	*(*uintptr)(unsafe.Add(unsafe.Pointer(&(*(*TWalker)(unsafe.Pointer(bp))).Fu), 0)) = bp + 48
	*(*[24]byte)(unsafe.Pointer(bp + 48)) = [24]byte{}
	(*(*TCheckOnCtx)(unsafe.Pointer(bp + 48))).FpSrc = (*TSelect)(unsafe.Pointer(pSelect)).FpSrc
	(*(*TCheckOnCtx)(unsafe.Pointer(bp + 48))).FiJoin = -int32(1)
	_sqlite3WalkExpr(tls, bp, (*TSelect)(unsafe.Pointer(pSelect)).FpWhere)
	*(*Tu32)(unsafe.Pointer(pSelect + 4)) &= uint32(3221225471)
	(*(*TCheckOnCtx)(unsafe.Pointer(bp + 48))).FbFuncArg = int32(1)
	ii = 0
	for {
		if !(ii < (*TSrcList)(unsafe.Pointer((*TSelect)(unsafe.Pointer(pSelect)).FpSrc)).FnSrc) {
			break
		}
		pItem = (*TSelect)(unsafe.Pointer(pSelect)).FpSrc + 8 + uintptr(ii)*80
		if int32(*(*uint32)(unsafe.Pointer(pItem + 24 + 4))&0x8>>3) != 0 {
			(*(*TCheckOnCtx)(unsafe.Pointer(bp + 48))).FiJoin = -int32(1)
			if int32((*TSrcItem)(unsafe.Pointer(pItem)).Ffg.Fjointype)&int32(80) != 0 {
				(*(*TCheckOnCtx)(unsafe.Pointer(bp + 48))).FiJoin = (*TSrcItem)(unsafe.Pointer(pItem)).FiCursor
			} else {
				jj = ii + 1
				for {
					if !(jj < (*TSrcList)(unsafe.Pointer((*TSelect)(unsafe.Pointer(pSelect)).FpSrc)).FnSrc) {
						break
					}
					pItem2 = (*TSelect)(unsafe.Pointer(pSelect)).FpSrc + 8 + uintptr(jj)*80
					if int32((*TSrcItem)(unsafe.Pointer(pItem2)).Ffg.Fjointype)&32 != 0 {
						(*(*TCheckOnCtx)(unsafe.Pointer(bp + 48))).FiJoin = (*(*TSrcItem)(unsafe.Pointer(pItem2 + uintptr(18446744073709551536)))).FiCursor
						break
					}
					goto _2
				_2:
					;
					jj = jj + 1
				}
			}
			if (*(*TCheckOnCtx)(unsafe.Pointer(bp + 48))).FiJoin >= 0 {
				_sqlite3WalkExprList(tls, bp, *(*uintptr)(unsafe.Pointer(pItem + 48)))
			}
		}
		goto _1
	_1:
		;
		ii = ii + 1
	}
}

func _sqlite3SelectWrongNumTermsError(tls *libc.TLS, pParse uintptr, p uintptr) {
	if (*TSelect)(unsafe.Pointer(p)).FselFlags&512 != 0 {
		_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+21368, 0)
	} else {
		bp := tls.Alloc(16)
		defer tls.Free(16)
		_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+21414, libc.VaList(bp+8, _sqlite3SelectOpName(tls, int32((*TSelect)(unsafe.Pointer(p)).Fop))))
	}
}

func _sqlite3SrcListAppendFromTerm(tls *libc.TLS, pParse uintptr, p uintptr, pTable uintptr, pDatabase uintptr, pAlias unsafe.Pointer, pSubquery uintptr, pOnUsing uintptr) (r uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var db, pItem, pToken, v1 uintptr
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	if !(p != 0) && pOnUsing != 0 && ((*TOnOrUsing)(unsafe.Pointer(pOnUsing)).FpOn != 0 || (*TOnOrUsing)(unsafe.Pointer(pOnUsing)).FpUsing != 0) {
		if (*TOnOrUsing)(unsafe.Pointer(pOnUsing)).FpOn != 0 {
			v1 = __ccgo_ts + 16491
		} else {
			v1 = __ccgo_ts + 16494
		}
		_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+16500, libc.VaList(bp+8, v1))
		goto append_from_error
	}
	p = _sqlite3SrcListAppend(tls, pParse, p, pTable, pDatabase)
	if p == 0 {
		goto append_from_error
	}
	pItem = p + 8 + uintptr((*TSrcList)(unsafe.Pointer(p)).FnSrc-1)*80
	if int32((*TParse)(unsafe.Pointer(pParse)).FeParseMode) >= 2 && (*TSrcItem)(unsafe.Pointer(pItem)).FzName != 0 {
		if pDatabase != 0 && (*TToken)(unsafe.Pointer(pDatabase)).Fz != 0 {
			v1 = pDatabase
		} else {
			v1 = pTable
		}
		pToken = v1
		_sqlite3RenameTokenMap(tls, pParse, (*TSrcItem)(unsafe.Pointer(pItem)).FzName, unsafe.Pointer(pToken))
	}
	if *(*uint32)(unsafe.Add(pAlias, 8)) != 0 {
		(*TSrcItem)(unsafe.Pointer(pItem)).FzAlias = _sqlite3NameFromToken(tls, db, pAlias)
	}
	if pSubquery != 0 {
		if _sqlite3SrcItemAttachSubquery(tls, pParse, pItem, pSubquery, 0) != 0 {
			if (*TSelect)(unsafe.Pointer(pSubquery)).FselFlags&2048 != 0 {
				libc.SetBitFieldPtr32Uint32(pItem+24+4, uint32(1), 14, 0x4000)
			}
		}
	}
	if pOnUsing == 0 {
		*(*uintptr)(unsafe.Pointer(pItem + 64)) = uintptr(0)
	} else {
		if (*TOnOrUsing)(unsafe.Pointer(pOnUsing)).FpUsing != 0 {
			libc.SetBitFieldPtr32Uint32(pItem+24+4, uint32(1), 11, 0x800)
			*(*uintptr)(unsafe.Pointer(pItem + 64)) = (*TOnOrUsing)(unsafe.Pointer(pOnUsing)).FpUsing
		} else {
			*(*uintptr)(unsafe.Pointer(pItem + 64)) = (*TOnOrUsing)(unsafe.Pointer(pOnUsing)).FpOn
		}
	}
	return p
	goto append_from_error
append_from_error:
	;
	_sqlite3ClearOnOrUsing(tls, db, pOnUsing)
	_sqlite3SelectDelete(tls, unsafe.Pointer(db), pSubquery)
	return uintptr(0)
}

func _sqlite3VdbeMemMove(tls *libc.TLS, pTo uintptr, pFrom uintptr) {
	_sqlite3VdbeMemRelease(tls, pTo)
	libc.X__builtin___memcpy_chk(tls, pTo, pFrom, uint64(56), ^t__predefined_size_t(0))
	(*TMem)(unsafe.Pointer(pFrom)).Fflags = uint16(MEM_Null)
	(*TMem)(unsafe.Pointer(pFrom)).FszMalloc = 0
}

func _sqlite3VdbeSerialGet7(tls *libc.TLS, buf uintptr, pMem uintptr) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var _ Tu64
	*(*Tu64)(unsafe.Pointer(bp)) = _sqlite3Get8byte(tls, unsafe.Pointer(buf))
	libc.X__builtin___memcpy_chk(tls, pMem, bp, uint64(8), ^t__predefined_size_t(0))
	if *(*Tu64)(unsafe.Pointer(bp))&uint64(9218868437227405312) == uint64(9218868437227405312) && *(*Tu64)(unsafe.Pointer(bp))&uint64(4503599627370495) != 0 {
		(*TMem)(unsafe.Pointer(pMem)).Fflags = uint16(MEM_Null)
		return int32(1)
	}
	(*TMem)(unsafe.Pointer(pMem)).Fflags = uint16(MEM_Real)
	return 0
}

func _sqlite3WindowChain(tls *libc.TLS, pParse uintptr, pWin uintptr, pList uintptr) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var db, pExist, zErr uintptr
	if (*TWindow)(unsafe.Pointer(pWin)).FzBase != 0 {
		db = (*TParse)(unsafe.Pointer(pParse)).Fdb
		pExist = _windowFind(tls, pParse, pList, (*TWindow)(unsafe.Pointer(pWin)).FzBase)
		if pExist != 0 {
			zErr = uintptr(0)
			if (*TWindow)(unsafe.Pointer(pWin)).FpPartition != 0 {
				zErr = __ccgo_ts + 25024
			} else {
				if (*TWindow)(unsafe.Pointer(pExist)).FpOrderBy != 0 && (*TWindow)(unsafe.Pointer(pWin)).FpOrderBy != 0 {
					zErr = __ccgo_ts + 25041
				} else {
					if int32((*TWindow)(unsafe.Pointer(pExist)).FbImplicitFrame) == 0 {
						zErr = __ccgo_ts + 25057
					}
				}
			}
			if zErr != 0 {
				_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+25077, libc.VaList(bp+8, zErr, (*TWindow)(unsafe.Pointer(pWin)).FzBase))
			} else {
				(*TWindow)(unsafe.Pointer(pWin)).FpPartition = _sqlite3ExprListDup(tls, db, (*TWindow)(unsafe.Pointer(pExist)).FpPartition, 0)
				if (*TWindow)(unsafe.Pointer(pExist)).FpOrderBy != 0 {
					(*TWindow)(unsafe.Pointer(pWin)).FpOrderBy = _sqlite3ExprListDup(tls, db, (*TWindow)(unsafe.Pointer(pExist)).FpOrderBy, 0)
				}
				_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), (*TWindow)(unsafe.Pointer(pWin)).FzBase)
				(*TWindow)(unsafe.Pointer(pWin)).FzBase = uintptr(0)
			}
		}
	}
}

func _sqlite3WindowUpdate(tls *libc.TLS, pParse uintptr, pList uintptr, pWin uintptr, pFunc uintptr) {
	var aUp [8]struct {
		FzFunc    uintptr
		FeFrmType int32
		FeStart   int32
		FeEnd     int32
	}
	var db, p, v2 uintptr
	var i int32
	if (*TWindow)(unsafe.Pointer(pWin)).FzName != 0 && int32((*TWindow)(unsafe.Pointer(pWin)).FeFrmType) == 0 {
		p = _windowFind(tls, pParse, pList, (*TWindow)(unsafe.Pointer(pWin)).FzName)
		if p == 0 {
			return
		}
		(*TWindow)(unsafe.Pointer(pWin)).FpPartition = _sqlite3ExprListDup(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, (*TWindow)(unsafe.Pointer(p)).FpPartition, 0)
		(*TWindow)(unsafe.Pointer(pWin)).FpOrderBy = _sqlite3ExprListDup(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, (*TWindow)(unsafe.Pointer(p)).FpOrderBy, 0)
		(*TWindow)(unsafe.Pointer(pWin)).FpStart = _sqlite3ExprDup(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, (*TWindow)(unsafe.Pointer(p)).FpStart, 0)
		(*TWindow)(unsafe.Pointer(pWin)).FpEnd = _sqlite3ExprDup(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, (*TWindow)(unsafe.Pointer(p)).FpEnd, 0)
		(*TWindow)(unsafe.Pointer(pWin)).FeStart = (*TWindow)(unsafe.Pointer(p)).FeStart
		(*TWindow)(unsafe.Pointer(pWin)).FeEnd = (*TWindow)(unsafe.Pointer(p)).FeEnd
		(*TWindow)(unsafe.Pointer(pWin)).FeFrmType = (*TWindow)(unsafe.Pointer(p)).FeFrmType
		(*TWindow)(unsafe.Pointer(pWin)).FeExclude = (*TWindow)(unsafe.Pointer(p)).FeExclude
	} else {
		_sqlite3WindowChain(tls, pParse, pWin, pList)
	}
	if int32((*TWindow)(unsafe.Pointer(pWin)).FeFrmType) == 90 && ((*TWindow)(unsafe.Pointer(pWin)).FpStart != 0 || (*TWindow)(unsafe.Pointer(pWin)).FpEnd != 0) && ((*TWindow)(unsafe.Pointer(pWin)).FpOrderBy == 0 || (*TExprList)(unsafe.Pointer((*TWindow)(unsafe.Pointer(pWin)).FpOrderBy)).FnExpr != 1) {
		_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+24832, 0)
	} else {
		if (*TFuncDef)(unsafe.Pointer(pFunc)).FfuncFlags&65536 != 0 {
			db = (*TParse)(unsafe.Pointer(pParse)).Fdb
			if (*TWindow)(unsafe.Pointer(pWin)).FpFilter != 0 {
				_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+24903, 0)
			} else {
				aUp = [8]struct {
					FzFunc    uintptr
					FeFrmType int32
					FeStart   int32
					FeEnd     int32
				}{0: {FzFunc: uintptr(unsafe.Pointer(&_row_numberName)), FeFrmType: int32(TK_ROWS), FeStart: int32(TK_UNBOUNDED), FeEnd: int32(TK_CURRENT)}, 1: {FzFunc: uintptr(unsafe.Pointer(&_dense_rankName)), FeFrmType: int32(TK_RANGE), FeStart: int32(TK_UNBOUNDED), FeEnd: int32(TK_CURRENT)}, 2: {FzFunc: uintptr(unsafe.Pointer(&_rankName)), FeFrmType: int32(TK_RANGE), FeStart: int32(TK_UNBOUNDED), FeEnd: int32(TK_CURRENT)}, 3: {FzFunc: uintptr(unsafe.Pointer(&_percent_rankName)), FeFrmType: int32(TK_GROUPS), FeStart: int32(TK_CURRENT), FeEnd: int32(TK_UNBOUNDED)}, 4: {FzFunc: uintptr(unsafe.Pointer(&_cume_distName)), FeFrmType: int32(TK_GROUPS), FeStart: int32(TK_FOLLOWING), FeEnd: int32(TK_UNBOUNDED)}, 5: {FzFunc: uintptr(unsafe.Pointer(&_ntileName)), FeFrmType: int32(TK_ROWS), FeStart: int32(TK_CURRENT), FeEnd: int32(TK_UNBOUNDED)}, 6: {FzFunc: uintptr(unsafe.Pointer(&_leadName)), FeFrmType: int32(TK_ROWS), FeStart: int32(TK_UNBOUNDED), FeEnd: int32(TK_UNBOUNDED)}, 7: {FzFunc: uintptr(unsafe.Pointer(&_lagName)), FeFrmType: int32(TK_ROWS), FeStart: int32(TK_UNBOUNDED), FeEnd: int32(TK_CURRENT)}}
				i = 0
				for {
					if !(i < int32(uint64(192)/uint64(24))) {
						break
					}
					if (*TFuncDef)(unsafe.Pointer(pFunc)).FzName == aUp[i].FzFunc {
						_sqlite3ExprDelete(tls, unsafe.Pointer(db), (*TWindow)(unsafe.Pointer(pWin)).FpStart)
						_sqlite3ExprDelete(tls, unsafe.Pointer(db), (*TWindow)(unsafe.Pointer(pWin)).FpEnd)
						v2 = uintptr(0)
						(*TWindow)(unsafe.Pointer(pWin)).FpStart = v2
						(*TWindow)(unsafe.Pointer(pWin)).FpEnd = v2
						(*TWindow)(unsafe.Pointer(pWin)).FeFrmType = uint8(aUp[i].FeFrmType)
						(*TWindow)(unsafe.Pointer(pWin)).FeStart = uint8(aUp[i].FeStart)
						(*TWindow)(unsafe.Pointer(pWin)).FeEnd = uint8(aUp[i].FeEnd)
						(*TWindow)(unsafe.Pointer(pWin)).FeExclude = uint8(0)
						if int32((*TWindow)(unsafe.Pointer(pWin)).FeStart) == 87 {
							(*TWindow)(unsafe.Pointer(pWin)).FpStart = _sqlite3ExprInt32(tls, db, int32(1))
						}
						break
					}
					goto _1
				_1:
					;
					i = i + 1
				}
			}
		}
	}
	(*TWindow)(unsafe.Pointer(pWin)).FpWFunc = pFunc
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
		rc = Xsqlite3_create_module_v2(tls, db, __ccgo_ts+30769, uintptr(unsafe.Pointer(&_geopolyModule)), uintptr(0), uintptr(0))
	}
	return rc
}

func _windowFind(tls *libc.TLS, pParse uintptr, pList uintptr, zName uintptr) (r uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var p uintptr
	p = pList
	for {
		if !(p != 0) {
			break
		}
		if _sqlite3StrICmp(tls, (*TWindow)(unsafe.Pointer(p)).FzName, zName) == 0 {
			break
		}
		goto _1
	_1:
		;
		p = (*TWindow)(unsafe.Pointer(p)).FpNextWin
	}
	if p == 0 {
		_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+24813, libc.VaList(bp+8, zName))
	}
	return p
}

func _zeroPage(tls *libc.TLS, pPage uintptr, flags int32) {
	var data, pBt uintptr
	var first, hdr, v1 int32
	data = (*TMemPage)(unsafe.Pointer(pPage)).FaData
	pBt = (*TMemPage)(unsafe.Pointer(pPage)).FpBt
	hdr = int32((*TMemPage)(unsafe.Pointer(pPage)).FhdrOffset)
	if int32((*TBtShared)(unsafe.Pointer(pBt)).FbtsFlags)&12 != 0 {
		libc.X__builtin___memset_chk(tls, data+uintptr(hdr), 0, uint64((*TBtShared)(unsafe.Pointer(pBt)).FusableSize-uint32(hdr)), ^t__predefined_size_t(0))
	}
	*(*uint8)(unsafe.Pointer(data + uintptr(hdr))) = uint8(int8(flags))
	if flags&8 == 0 {
		v1 = int32(12)
	} else {
		v1 = int32(8)
	}
	first = hdr + v1
	*(*[4]byte)(unsafe.Pointer(data + uintptr(hdr+1))) = [4]byte{}
	*(*uint8)(unsafe.Pointer(data + uintptr(hdr+7))) = uint8(0)
	*(*uint8)(unsafe.Pointer(data + uintptr(hdr+5))) = uint8((*TBtShared)(unsafe.Pointer(pBt)).FusableSize >> int32(8))
	*(*uint8)(unsafe.Pointer(data + uintptr(hdr+5) + 1)) = uint8((*TBtShared)(unsafe.Pointer(pBt)).FusableSize)
	(*TMemPage)(unsafe.Pointer(pPage)).FnFree = int32(uint16((*TBtShared)(unsafe.Pointer(pBt)).FusableSize - uint32(first)))
	_decodeFlags(tls, pPage, flags)
	(*TMemPage)(unsafe.Pointer(pPage)).FcellOffset = uint16(first)
	(*TMemPage)(unsafe.Pointer(pPage)).FaDataEnd = data + uintptr((*TBtShared)(unsafe.Pointer(pBt)).FpageSize)
	(*TMemPage)(unsafe.Pointer(pPage)).FaCellIdx = data + uintptr(first)
	(*TMemPage)(unsafe.Pointer(pPage)).FaDataOfst = data + uintptr((*TMemPage)(unsafe.Pointer(pPage)).FchildPtrSize)
	(*TMemPage)(unsafe.Pointer(pPage)).FnOverflow = uint8(0)
	(*TMemPage)(unsafe.Pointer(pPage)).FmaskPage = uint16((*TBtShared)(unsafe.Pointer(pBt)).FpageSize - uint32(1))
	(*TMemPage)(unsafe.Pointer(pPage)).FnCell = uint16(0)
	(*TMemPage)(unsafe.Pointer(pPage)).FisInit = uint8(1)
}

func _setDeviceCharacteristics(tls *libc.TLS, pFd uintptr) {
	if (*TunixFile)(unsafe.Pointer(pFd)).FsectorSize == 0 {
		if int32((*TunixFile)(unsafe.Pointer(pFd)).FctrlFlags)&16 != 0 {
			*(*int32)(unsafe.Pointer(pFd + 116)) |= int32(SQLITE_IOCAP_POWERSAFE_OVERWRITE)
		}
		*(*int32)(unsafe.Pointer(pFd + 116)) |= int32(SQLITE_IOCAP_SUBPAGE_READ)
		(*TunixFile)(unsafe.Pointer(pFd)).FsectorSize = int32(SQLITE_DEFAULT_SECTOR_SIZE)
	}
}

func _fts5IndexCharlen(tls *libc.TLS, pIn uintptr, nIn int32) (r int32) {
	var i, nChar, v1 int32
	nChar = 0
	i = 0
	for i < nIn {
		v1 = i
		i = i + 1
		if int32(uint8(*(*int8)(unsafe.Pointer(pIn + uintptr(v1))))) >= 192 {
			for i < nIn && int32(*(*int8)(unsafe.Pointer(pIn + uintptr(i))))&192 == 128 {
				i = i + 1
			}
		}
		nChar = nChar + 1
	}
	return nChar
}

func _geopolyParseNumber(tls *libc.TLS, p unsafe.Pointer, pVal uintptr) (r1 int32) {
	var c int8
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
		c = int8(*(*uint8)(unsafe.Pointer(z + uintptr(j))))
	}
	if int32(c) == 48 && int32(*(*uint8)(unsafe.Pointer(z + uintptr(j+1)))) >= 48 && int32(*(*uint8)(unsafe.Pointer(z + uintptr(j+1)))) <= 57 {
		return 0
	}
	for {
		c = int8(*(*uint8)(unsafe.Pointer(z + uintptr(j))))
		if int32(_sqlite3CtypeMap[uint8(c)])&4 != 0 {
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
			c = int8(*(*uint8)(unsafe.Pointer(z + uintptr(j+1))))
			if int32(c) == 43 || int32(c) == 45 {
				j = j + 1
				c = int8(*(*uint8)(unsafe.Pointer(z + uintptr(j+1))))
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

func _geopolySkipSpace(tls *libc.TLS, p unsafe.Pointer) (r int8) {
	for _geopolyIsSpace[*(*uint8)(unsafe.Pointer(*(*uintptr)(p)))] != 0 {
		*(*uintptr)(p) = *(*uintptr)(p) + 1
	}
	return int8(*(*uint8)(unsafe.Pointer(*(*uintptr)(p))))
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

func _renameUnmapSelectCb(tls *libc.TLS, pWalker uintptr, p uintptr) (r int32) {
	var i int32
	var pList, pParse, pSrc uintptr
	pParse = (*TWalker)(unsafe.Pointer(pWalker)).FpParse
	if (*TParse)(unsafe.Pointer(pParse)).FnErr != 0 {
		return int32(WRC_Abort)
	}
	if (*TSelect)(unsafe.Pointer(p)).FselFlags&uint32(69206016) != 0 {
		return int32(WRC_Prune)
	}
	if (*TSelect)(unsafe.Pointer(p)).FpEList != 0 {
		pList = (*TSelect)(unsafe.Pointer(p)).FpEList
		i = 0
		for {
			if !(i < (*TExprList)(unsafe.Pointer(pList)).FnExpr) {
				break
			}
			if (*(*TExprList_item)(unsafe.Pointer(pList + 8 + uintptr(i)*32))).FzEName != 0 && int32(uint32(*(*uint16)(unsafe.Pointer(pList + 8 + uintptr(i)*32 + 16 + 4))&0x3>>0)) == ENAME_NAME {
				_sqlite3RenameTokenRemap(tls, pParse, uintptr(0), (*(*TExprList_item)(unsafe.Pointer(pList + 8 + uintptr(i)*32))).FzEName)
			}
			goto _1
		_1:
			;
			i = i + 1
		}
	}
	if (*TSelect)(unsafe.Pointer(p)).FpSrc != 0 {
		pSrc = (*TSelect)(unsafe.Pointer(p)).FpSrc
		i = 0
		for {
			if !(i < (*TSrcList)(unsafe.Pointer(pSrc)).FnSrc) {
				break
			}
			_sqlite3RenameTokenRemap(tls, pParse, uintptr(0), (*(*TSrcItem)(unsafe.Pointer(pSrc + 8 + uintptr(i)*80))).FzName)
			if int32(*(*uint32)(unsafe.Pointer(pSrc + 8 + uintptr(i)*80 + 24 + 4))&0x800>>11) == 0 {
				_sqlite3WalkExpr(tls, pWalker, *(*uintptr)(unsafe.Pointer(pSrc + 8 + uintptr(i)*80 + 64)))
			} else {
				_unmapColumnIdlistNames(tls, pParse, *(*uintptr)(unsafe.Pointer(pSrc + 8 + uintptr(i)*80 + 64)))
			}
			goto _2
		_2:
			;
			i = i + 1
		}
	}
	_renameWalkWith(tls, pWalker, p)
	return WRC_Continue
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

func _btreeCellSizeCheck(tls *libc.TLS, pPage uintptr) (r int32) {
	var cellOffset, i, iCellFirst, iCellLast, pc, sz, usableSize int32
	var data uintptr
	iCellFirst = int32((*TMemPage)(unsafe.Pointer(pPage)).FcellOffset) + int32(2)*int32((*TMemPage)(unsafe.Pointer(pPage)).FnCell)
	usableSize = int32((*TBtShared)(unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FpBt)).FusableSize)
	iCellLast = usableSize - 4
	data = (*TMemPage)(unsafe.Pointer(pPage)).FaData
	cellOffset = int32((*TMemPage)(unsafe.Pointer(pPage)).FcellOffset)
	if !((*TMemPage)(unsafe.Pointer(pPage)).Fleaf != 0) {
		iCellLast = iCellLast - 1
	}
	i = 0
	for {
		if !(i < int32((*TMemPage)(unsafe.Pointer(pPage)).FnCell)) {
			break
		}
		pc = int32(*(*Tu8)(unsafe.Pointer(data + uintptr(cellOffset+i*2))))<<8 | int32(*(*Tu8)(unsafe.Pointer(data + uintptr(cellOffset+i*2) + 1)))
		if pc < iCellFirst || pc > iCellLast {
			return _sqlite3CorruptError(tls, int32(75374))
		}
		sz = int32((*(*func(*libc.TLS, uintptr, uintptr) Tu16)(unsafe.Pointer(&struct{ uintptr }{(*TMemPage)(unsafe.Pointer(pPage)).FxCellSize})))(tls, pPage, data+uintptr(pc)))
		if pc+sz > usableSize {
			return _sqlite3CorruptError(tls, int32(75379))
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	return SQLITE_OK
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

func _btreeParseCellAdjustSizeForOverflow(tls *libc.TLS, pPage uintptr, pCell uintptr, pInfo uintptr) {
	var maxLocal, minLocal, surplus int32
	minLocal = int32((*TMemPage)(unsafe.Pointer(pPage)).FminLocal)
	maxLocal = int32((*TMemPage)(unsafe.Pointer(pPage)).FmaxLocal)
	surplus = int32(uint32(minLocal) + ((*TCellInfo)(unsafe.Pointer(pInfo)).FnPayload-uint32(minLocal))%((*TBtShared)(unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FpBt)).FusableSize-4))
	if surplus <= maxLocal {
		(*TCellInfo)(unsafe.Pointer(pInfo)).FnLocal = uint16(surplus)
	} else {
		(*TCellInfo)(unsafe.Pointer(pInfo)).FnLocal = uint16(minLocal)
	}
	(*TCellInfo)(unsafe.Pointer(pInfo)).FnSize = uint16(int32(uint16(t__predefined_ptrdiff_t((*TCellInfo)(unsafe.Pointer(pInfo)).FpPayload+uintptr((*TCellInfo)(unsafe.Pointer(pInfo)).FnLocal))-int64(pCell))) + 4)
}

func _btreeParseCellPtr(tls *libc.TLS, pPage uintptr, pCell uintptr, pInfo uintptr) {
	var bp uint64
	var nPayload Tu64
	var pEnd, pIter, v1 uintptr
	var x, v2 Tu8
	var _ Tu64
	pIter = pCell
	nPayload = uint64(*(*Tu8)(unsafe.Pointer(pIter)))
	if nPayload >= 128 {
		pEnd = pIter + 8
		nPayload = nPayload & 127
		for cond := true; cond; cond = int32(*(*Tu8)(unsafe.Pointer(pIter))) >= 128 && pIter < pEnd {
			pIter = pIter + 1
			v1 = pIter
			nPayload = nPayload<<int32(7) | uint64(int32(*(*Tu8)(unsafe.Pointer(v1)))&int32(127))
		}
		nPayload = nPayload & 4294967295
	}
	pIter = pIter + 1
	*(*Tu64)(unsafe.Pointer(&bp)) = uint64(*(*Tu8)(unsafe.Pointer(pIter)))
	if *(*Tu64)(unsafe.Pointer(&bp)) >= 128 {
		pIter = pIter + 1
		v1 = pIter
		v2 = *(*Tu8)(unsafe.Pointer(v1))
		x = v2
		*(*Tu64)(unsafe.Pointer(&bp)) = *(*Tu64)(unsafe.Pointer(&bp))<<int32(7) ^ uint64(v2)
		if int32(x) >= 128 {
			pIter = pIter + 1
			v1 = pIter
			v2 = *(*Tu8)(unsafe.Pointer(v1))
			x = v2
			*(*Tu64)(unsafe.Pointer(&bp)) = *(*Tu64)(unsafe.Pointer(&bp))<<int32(7) ^ uint64(v2)
			if int32(x) >= 128 {
				pIter = pIter + 1
				v1 = pIter
				v2 = *(*Tu8)(unsafe.Pointer(v1))
				x = v2
				*(*Tu64)(unsafe.Pointer(&bp)) = *(*Tu64)(unsafe.Pointer(&bp))<<int32(7) ^ 270548992 ^ uint64(v2)
				if int32(x) >= 128 {
					pIter = pIter + 1
					v1 = pIter
					v2 = *(*Tu8)(unsafe.Pointer(v1))
					x = v2
					*(*Tu64)(unsafe.Pointer(&bp)) = *(*Tu64)(unsafe.Pointer(&bp))<<int32(7) ^ 16384 ^ uint64(v2)
					if int32(x) >= 128 {
						pIter = pIter + 1
						v1 = pIter
						v2 = *(*Tu8)(unsafe.Pointer(v1))
						x = v2
						*(*Tu64)(unsafe.Pointer(&bp)) = *(*Tu64)(unsafe.Pointer(&bp))<<int32(7) ^ 16384 ^ uint64(v2)
						if int32(x) >= 128 {
							pIter = pIter + 1
							v1 = pIter
							v2 = *(*Tu8)(unsafe.Pointer(v1))
							x = v2
							*(*Tu64)(unsafe.Pointer(&bp)) = *(*Tu64)(unsafe.Pointer(&bp))<<int32(7) ^ 16384 ^ uint64(v2)
							if int32(x) >= 128 {
								pIter = pIter + 1
								v1 = pIter
								v2 = *(*Tu8)(unsafe.Pointer(v1))
								x = v2
								*(*Tu64)(unsafe.Pointer(&bp)) = *(*Tu64)(unsafe.Pointer(&bp))<<int32(7) ^ 16384 ^ uint64(v2)
								if int32(x) >= 128 {
									pIter = pIter + 1
									v1 = pIter
									*(*Tu64)(unsafe.Pointer(&bp)) = *(*Tu64)(unsafe.Pointer(&bp))<<int32(8) ^ 32768 ^ uint64(*(*Tu8)(unsafe.Pointer(v1)))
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
	pIter = pIter + 1
	(*TCellInfo)(unsafe.Pointer(pInfo)).FnKey = *(*Ti64)(unsafe.Pointer(&bp))
	(*TCellInfo)(unsafe.Pointer(pInfo)).FnPayload = uint32(nPayload)
	(*TCellInfo)(unsafe.Pointer(pInfo)).FpPayload = pIter
	if nPayload <= uint64((*TMemPage)(unsafe.Pointer(pPage)).FmaxLocal) {
		(*TCellInfo)(unsafe.Pointer(pInfo)).FnSize = uint16(int32(uint16(nPayload)) + int32(uint16(int64(pIter)-int64(pCell))))
		if int32((*TCellInfo)(unsafe.Pointer(pInfo)).FnSize) < 4 {
			(*TCellInfo)(unsafe.Pointer(pInfo)).FnSize = uint16(4)
		}
		(*TCellInfo)(unsafe.Pointer(pInfo)).FnLocal = uint16(nPayload)
	} else {
		_btreeParseCellAdjustSizeForOverflow(tls, pPage, pCell, pInfo)
	}
}

func _btreeParseCellPtrIndex(tls *libc.TLS, pPage uintptr, pCell uintptr, pInfo uintptr) {
	var nPayload Tu32
	var pEnd, pIter, v1 uintptr
	pIter = pCell + uintptr((*TMemPage)(unsafe.Pointer(pPage)).FchildPtrSize)
	nPayload = uint32(*(*Tu8)(unsafe.Pointer(pIter)))
	if nPayload >= 128 {
		pEnd = pIter + 8
		nPayload = nPayload & 127
		for cond := true; cond; cond = int32(*(*Tu8)(unsafe.Pointer(pIter))) >= 128 && pIter < pEnd {
			pIter = pIter + 1
			v1 = pIter
			nPayload = nPayload<<int32(7) | uint32(int32(*(*Tu8)(unsafe.Pointer(v1)))&int32(127))
		}
	}
	pIter = pIter + 1
	(*TCellInfo)(unsafe.Pointer(pInfo)).FnKey = int64(nPayload)
	(*TCellInfo)(unsafe.Pointer(pInfo)).FnPayload = nPayload
	(*TCellInfo)(unsafe.Pointer(pInfo)).FpPayload = pIter
	if nPayload <= uint32((*TMemPage)(unsafe.Pointer(pPage)).FmaxLocal) {
		(*TCellInfo)(unsafe.Pointer(pInfo)).FnSize = uint16(int32(uint16(nPayload)) + int32(uint16(int64(pIter)-int64(pCell))))
		if int32((*TCellInfo)(unsafe.Pointer(pInfo)).FnSize) < 4 {
			(*TCellInfo)(unsafe.Pointer(pInfo)).FnSize = uint16(4)
		}
		(*TCellInfo)(unsafe.Pointer(pInfo)).FnLocal = uint16(nPayload)
	} else {
		_btreeParseCellAdjustSizeForOverflow(tls, pPage, pCell, pInfo)
	}
}

func _cellSizePtr(tls *libc.TLS, pPage uintptr, pCell uintptr) (r Tu16) {
	var minLocal int32
	var nSize Tu32
	var pEnd, pIter, v1 uintptr
	pIter = pCell + 4
	nSize = uint32(*(*Tu8)(unsafe.Pointer(pIter)))
	if nSize >= 128 {
		pEnd = pIter + 8
		nSize = nSize & 127
		for cond := true; cond; cond = int32(*(*Tu8)(unsafe.Pointer(pIter))) >= 128 && pIter < pEnd {
			pIter = pIter + 1
			v1 = pIter
			nSize = nSize<<int32(7) | uint32(int32(*(*Tu8)(unsafe.Pointer(v1)))&int32(127))
		}
	}
	pIter = pIter + 1
	if nSize <= uint32((*TMemPage)(unsafe.Pointer(pPage)).FmaxLocal) {
		nSize = nSize + uint32(int64(pIter)-int64(pCell))
	} else {
		minLocal = int32((*TMemPage)(unsafe.Pointer(pPage)).FminLocal)
		nSize = uint32(minLocal) + (nSize-uint32(minLocal))%((*TBtShared)(unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FpBt)).FusableSize-4)
		if nSize > uint32((*TMemPage)(unsafe.Pointer(pPage)).FmaxLocal) {
			nSize = uint32(minLocal)
		}
		nSize = nSize + uint32(int32(4)+int32(uint16(int64(pIter)-int64(pCell))))
	}
	return uint16(nSize)
}

func _cellSizePtrIdxLeaf(tls *libc.TLS, pPage uintptr, pCell uintptr) (r Tu16) {
	var minLocal int32
	var nSize Tu32
	var pEnd, pIter, v1 uintptr
	pIter = pCell
	nSize = uint32(*(*Tu8)(unsafe.Pointer(pIter)))
	if nSize >= 128 {
		pEnd = pIter + 8
		nSize = nSize & 127
		for cond := true; cond; cond = int32(*(*Tu8)(unsafe.Pointer(pIter))) >= 128 && pIter < pEnd {
			pIter = pIter + 1
			v1 = pIter
			nSize = nSize<<int32(7) | uint32(int32(*(*Tu8)(unsafe.Pointer(v1)))&int32(127))
		}
	}
	pIter = pIter + 1
	if nSize <= uint32((*TMemPage)(unsafe.Pointer(pPage)).FmaxLocal) {
		nSize = nSize + uint32(int64(pIter)-int64(pCell))
		if nSize < 4 {
			nSize = uint32(4)
		}
	} else {
		minLocal = int32((*TMemPage)(unsafe.Pointer(pPage)).FminLocal)
		nSize = uint32(minLocal) + (nSize-uint32(minLocal))%((*TBtShared)(unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FpBt)).FusableSize-4)
		if nSize > uint32((*TMemPage)(unsafe.Pointer(pPage)).FmaxLocal) {
			nSize = uint32(minLocal)
		}
		nSize = nSize + uint32(int32(4)+int32(uint16(int64(pIter)-int64(pCell))))
	}
	return uint16(nSize)
}

func _cellSizePtrNoPayload(tls *libc.TLS, pPage uintptr, pCell uintptr) (r Tu16) {
	var pEnd, pIter, v1 uintptr
	pIter = pCell + 4
	_ = pPage
	pEnd = pIter + 9
	for {
		v1 = pIter
		pIter = pIter + 1
		if !(int32(*(*Tu8)(unsafe.Pointer(v1)))&128 != 0 && pIter < pEnd) {
			break
		}
	}
	return uint16(int64(pIter) - int64(pCell))
}

func _cellSizePtrTableLeaf(tls *libc.TLS, pPage uintptr, pCell uintptr) (r Tu16) {
	var minLocal int32
	var nSize Tu32
	var pEnd, pIter, v1, v11, v13, v2, v3, v5, v7, v9 uintptr
	var v10, v12, v14, v16, v4, v6, v8 bool
	pIter = pCell
	nSize = uint32(*(*Tu8)(unsafe.Pointer(pIter)))
	if nSize >= 128 {
		pEnd = pIter + 8
		nSize = nSize & 127
		for cond := true; cond; cond = int32(*(*Tu8)(unsafe.Pointer(pIter))) >= 128 && pIter < pEnd {
			pIter = pIter + 1
			v1 = pIter
			nSize = nSize<<int32(7) | uint32(int32(*(*Tu8)(unsafe.Pointer(v1)))&int32(127))
		}
	}
	pIter = pIter + 1
	v1 = pIter
	pIter = pIter + 1
	if v4 = int32(*(*Tu8)(unsafe.Pointer(v1)))&128 != 0; v4 {
		v2 = pIter
		pIter = pIter + 1
	}
	if v6 = v4 && int32(*(*Tu8)(unsafe.Pointer(v2)))&128 != 0; v6 {
		v3 = pIter
		pIter = pIter + 1
	}
	if v8 = v6 && int32(*(*Tu8)(unsafe.Pointer(v3)))&128 != 0; v8 {
		v5 = pIter
		pIter = pIter + 1
	}
	if v10 = v8 && int32(*(*Tu8)(unsafe.Pointer(v5)))&128 != 0; v10 {
		v7 = pIter
		pIter = pIter + 1
	}
	if v12 = v10 && int32(*(*Tu8)(unsafe.Pointer(v7)))&128 != 0; v12 {
		v9 = pIter
		pIter = pIter + 1
	}
	if v14 = v12 && int32(*(*Tu8)(unsafe.Pointer(v9)))&128 != 0; v14 {
		v11 = pIter
		pIter = pIter + 1
	}
	if v16 = v14 && int32(*(*Tu8)(unsafe.Pointer(v11)))&128 != 0; v16 {
		v13 = pIter
		pIter = pIter + 1
	}
	if v16 && int32(*(*Tu8)(unsafe.Pointer(v13)))&128 != 0 {
		pIter = pIter + 1
	}
	if nSize <= uint32((*TMemPage)(unsafe.Pointer(pPage)).FmaxLocal) {
		nSize = nSize + uint32(int64(pIter)-int64(pCell))
		if nSize < 4 {
			nSize = uint32(4)
		}
	} else {
		minLocal = int32((*TMemPage)(unsafe.Pointer(pPage)).FminLocal)
		nSize = uint32(minLocal) + (nSize-uint32(minLocal))%((*TBtShared)(unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FpBt)).FusableSize-4)
		if nSize > uint32((*TMemPage)(unsafe.Pointer(pPage)).FmaxLocal) {
			nSize = uint32(minLocal)
		}
		nSize = nSize + uint32(int32(4)+int32(uint16(int64(pIter)-int64(pCell))))
	}
	return uint16(nSize)
}

func _exprRefToSrcList(tls *libc.TLS, pWalker uintptr, pExpr uintptr) (r int32) {
	var i, nSrc, v1 int32
	var p, pSrc, v3 uintptr
	if int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 168 || int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 170 {
		p = *(*uintptr)(unsafe.Pointer(pWalker + 40))
		pSrc = (*TRefSrcList)(unsafe.Pointer(p)).FpRef
		if pSrc != 0 {
			v1 = (*TSrcList)(unsafe.Pointer(pSrc)).FnSrc
		} else {
			v1 = 0
		}
		nSrc = v1
		i = 0
		for {
			if !(i < nSrc) {
				break
			}
			if (*TExpr)(unsafe.Pointer(pExpr)).FiTable == (*(*TSrcItem)(unsafe.Pointer(pSrc + 8 + uintptr(i)*80))).FiCursor {
				v3 = pWalker + 36
				*(*Tu16)(unsafe.Pointer(v3)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v3))) | int32(1))
				return WRC_Continue
			}
			goto _2
		_2:
			;
			i = i + 1
		}
		i = 0
		for {
			if !(int64(i) < (*TRefSrcList)(unsafe.Pointer(p)).FnExclude && *(*int32)(unsafe.Pointer((*TRefSrcList)(unsafe.Pointer(p)).FaiExclude + uintptr(i)*4)) != (*TExpr)(unsafe.Pointer(pExpr)).FiTable) {
				break
			}
			goto _4
		_4:
			;
			i = i + 1
		}
		if int64(i) >= (*TRefSrcList)(unsafe.Pointer(p)).FnExclude {
			v3 = pWalker + 36
			*(*Tu16)(unsafe.Pointer(v3)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v3))) | int32(2))
		}
	}
	return WRC_Continue
}

func _extendFJMatch(tls *libc.TLS, pParse uintptr, ppList unsafe.Pointer, pMatch uintptr, iColumn Ti16) {
	var pNew uintptr
	pNew = _sqlite3ExprAlloc(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, int32(TK_COLUMN), nil, 0)
	if pNew != 0 {
		(*TExpr)(unsafe.Pointer(pNew)).FiTable = (*TSrcItem)(unsafe.Pointer(pMatch)).FiCursor
		(*TExpr)(unsafe.Pointer(pNew)).FiColumn = iColumn
		*(*uintptr)(unsafe.Pointer(pNew + 64)) = (*TSrcItem)(unsafe.Pointer(pMatch)).FpSTab
		*(*Tu32)(unsafe.Pointer(pNew + 4)) |= uint32(2097152)
		*(*uintptr)(ppList) = _sqlite3ExprListAppend(tls, pParse, *(*uintptr)(ppList), pNew)
	}
}

func _gatherSelectWindowsCallback(tls *libc.TLS, pWalker uintptr, pExpr uintptr) (r int32) {
	var pSelect, pWin uintptr
	if int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 172 && (*TExpr)(unsafe.Pointer(pExpr)).Fflags&uint32(16777216) != 0 {
		pSelect = *(*uintptr)(unsafe.Pointer(pWalker + 40))
		pWin = *(*uintptr)(unsafe.Pointer(pExpr + 64))
		_sqlite3WindowLink(tls, pSelect, pWin)
	}
	return WRC_Continue
}

func _incrAggDepth(tls *libc.TLS, pWalker uintptr, pExpr uintptr) (r int32) {
	var v1 uintptr
	if int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 169 {
		v1 = pExpr + 2
		*(*Tu8)(unsafe.Pointer(v1)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v1))) + *(*int32)(unsafe.Pointer(&(*TWalker)(unsafe.Pointer(pWalker)).Fu)))
	}
	return WRC_Continue
}

func _nodeHashInsert(tls *libc.TLS, pRtree uintptr, pNode uintptr) {
	var iHash int32
	iHash = int32(_nodeHash(tls, (*TRtreeNode)(unsafe.Pointer(pNode)).FiNode))
	(*TRtreeNode)(unsafe.Pointer(pNode)).FpNext = *(*uintptr)(unsafe.Pointer(pRtree + 200 + uintptr(iHash)*8))
	*(*uintptr)(unsafe.Pointer(pRtree + 200 + uintptr(iHash)*8)) = pNode
}

func _renameUnmapExprCb(tls *libc.TLS, pWalker uintptr, pExpr uintptr) (r int32) {
	var pParse uintptr
	pParse = (*TWalker)(unsafe.Pointer(pWalker)).FpParse
	_sqlite3RenameTokenRemap(tls, pParse, uintptr(0), pExpr)
	if (*TExpr)(unsafe.Pointer(pExpr)).Fflags&uint32(50331648) == 0 {
		_sqlite3RenameTokenRemap(tls, pParse, uintptr(0), pExpr+64)
	}
	return WRC_Continue
}

func _resolveSetExprSubtypeArg(tls *libc.TLS, pList uintptr) {
	var ii, nn, v1 int32
	var pExpr uintptr
	if pList != 0 {
		v1 = (*TExprList)(unsafe.Pointer(pList)).FnExpr
	} else {
		v1 = 0
	}
	nn = v1
	ii = 0
	for {
		if !(ii < nn) {
			break
		}
		pExpr = (*(*TExprList_item)(unsafe.Pointer(pList + 8 + uintptr(ii)*32))).FpExpr
		for int32(1) != 0 {
			*(*Tu32)(unsafe.Pointer(pExpr + 4)) |= uint32(2147483648)
			if int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 139 {
				_resolveSetExprSubtypeArg(tls, (*TSelect)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pExpr + 32)))).FpEList)
				break
			}
			if int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 173 {
				pExpr = (*TExpr)(unsafe.Pointer(pExpr)).FpLeft
			} else {
				break
			}
		}
		goto _2
	_2:
		;
		ii = ii + 1
	}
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

func _selectRefEnter(tls *libc.TLS, pWalker uintptr, pSelect uintptr) (r int32) {
	var i, j Ti64
	var p, pSrc, piNew uintptr
	p = *(*uintptr)(unsafe.Pointer(pWalker + 40))
	pSrc = (*TSelect)(unsafe.Pointer(pSelect)).FpSrc
	if (*TSrcList)(unsafe.Pointer(pSrc)).FnSrc == 0 {
		return WRC_Continue
	}
	j = (*TRefSrcList)(unsafe.Pointer(p)).FnExclude
	*(*Ti64)(unsafe.Pointer(p + 16)) += int64((*TSrcList)(unsafe.Pointer(pSrc)).FnSrc)
	piNew = _sqlite3DbRealloc(tls, (*TRefSrcList)(unsafe.Pointer(p)).Fdb, (*TRefSrcList)(unsafe.Pointer(p)).FaiExclude, uint64((*TRefSrcList)(unsafe.Pointer(p)).FnExclude)*4)
	if piNew == 0 {
		(*TRefSrcList)(unsafe.Pointer(p)).FnExclude = 0
		return int32(WRC_Abort)
	} else {
		(*TRefSrcList)(unsafe.Pointer(p)).FaiExclude = piNew
	}
	i = 0
	for {
		if !(i < int64((*TSrcList)(unsafe.Pointer(pSrc)).FnSrc)) {
			break
		}
		*(*int32)(unsafe.Pointer((*TRefSrcList)(unsafe.Pointer(p)).FaiExclude + uintptr(j)*4)) = (*(*TSrcItem)(unsafe.Pointer(pSrc + 8 + uintptr(i)*80))).FiCursor
		goto _1
	_1:
		;
		i = i + 1
		j = j + 1
	}
	return WRC_Continue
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

func _sqlite3CreateColumnExpr(tls *libc.TLS, db uintptr, pSrc uintptr, iSrc int32, iCol int32) (r uintptr) {
	var p, pItem, pTab, v1 uintptr
	var v2 uint64
	var v3 int32
	p = _sqlite3ExprAlloc(tls, db, int32(TK_COLUMN), nil, 0)
	if p != 0 {
		pItem = pSrc + 8 + uintptr(iSrc)*80
		v1 = (*TSrcItem)(unsafe.Pointer(pItem)).FpSTab
		*(*uintptr)(unsafe.Pointer(p + 64)) = v1
		pTab = v1
		(*TExpr)(unsafe.Pointer(p)).FiTable = (*TSrcItem)(unsafe.Pointer(pItem)).FiCursor
		if int32((*TTable)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(p + 64)))).FiPKey) == iCol {
			(*TExpr)(unsafe.Pointer(p)).FiColumn = int16(-int32(1))
		} else {
			(*TExpr)(unsafe.Pointer(p)).FiColumn = int16(iCol)
			if (*TTable)(unsafe.Pointer(pTab)).FtabFlags&96 != 0 && int32((*(*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer(pTab)).FaCol + uintptr(iCol)*16))).FcolFlags)&96 != 0 {
				if int32((*TTable)(unsafe.Pointer(pTab)).FnCol) >= 64 {
					v2 = uint64(18446744073709551615)
				} else {
					v2 = uint64(1)<<(*TTable)(unsafe.Pointer(pTab)).FnCol - 1
				}
				(*TSrcItem)(unsafe.Pointer(pItem)).FcolUsed = v2
			} else {
				if iCol >= int32(64) {
					v3 = int32(63)
				} else {
					v3 = iCol
				}
				*(*TBitmask)(unsafe.Pointer(pItem + 40)) |= uint64(1) << v3
			}
		}
	}
	return p
}

func _sqlite3ExprColUsed(tls *libc.TLS, pExpr uintptr) (r TBitmask) {
	var n int32
	var pExTab uintptr
	var v1 uint64
	n = int32((*TExpr)(unsafe.Pointer(pExpr)).FiColumn)
	pExTab = *(*uintptr)(unsafe.Pointer(pExpr + 64))
	if (*TTable)(unsafe.Pointer(pExTab)).FtabFlags&96 != 0 && int32((*(*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer(pExTab)).FaCol + uintptr(n)*16))).FcolFlags)&96 != 0 {
		if int32((*TTable)(unsafe.Pointer(pExTab)).FnCol) >= int32(64) {
			v1 = uint64(18446744073709551615)
		} else {
			v1 = uint64(1)<<(*TTable)(unsafe.Pointer(pExTab)).FnCol - 1
		}
		return v1
	} else {
		if n >= int32(64) {
			n = int32(63)
		}
		return uint64(1) << n
	}
	return r
}

func _sqlite3ExprCompare(tls *libc.TLS, pParse uintptr, pA uintptr, pB uintptr, iTab int32) (r int32) {
	var combinedFlags Tu32
	var v1 int32
	if pA == 0 || pB == 0 {
		if pB == pA {
			v1 = 0
		} else {
			v1 = int32(2)
		}
		return v1
	}
	if pParse != 0 && int32((*TExpr)(unsafe.Pointer(pA)).Fop) == 157 {
		return _exprCompareVariable(tls, pParse, pA, pB)
	}
	combinedFlags = (*TExpr)(unsafe.Pointer(pA)).Fflags | (*TExpr)(unsafe.Pointer(pB)).Fflags
	if combinedFlags&2048 != 0 {
		if (*TExpr)(unsafe.Pointer(pA)).Fflags&(*TExpr)(unsafe.Pointer(pB)).Fflags&2048 != 0 && *(*int32)(unsafe.Pointer(&(*TExpr)(unsafe.Pointer(pA)).Fu)) == *(*int32)(unsafe.Pointer(&(*TExpr)(unsafe.Pointer(pB)).Fu)) {
			return 0
		}
		return int32(2)
	}
	if int32((*TExpr)(unsafe.Pointer(pA)).Fop) != int32((*TExpr)(unsafe.Pointer(pB)).Fop) || int32((*TExpr)(unsafe.Pointer(pA)).Fop) == 72 {
		if int32((*TExpr)(unsafe.Pointer(pA)).Fop) == 114 && _sqlite3ExprCompare(tls, pParse, (*TExpr)(unsafe.Pointer(pA)).FpLeft, pB, iTab) < 2 {
			return int32(1)
		}
		if int32((*TExpr)(unsafe.Pointer(pB)).Fop) == 114 && _sqlite3ExprCompare(tls, pParse, pA, (*TExpr)(unsafe.Pointer(pB)).FpLeft, iTab) < 2 {
			return int32(1)
		}
		if int32((*TExpr)(unsafe.Pointer(pA)).Fop) == 170 && int32((*TExpr)(unsafe.Pointer(pB)).Fop) == 168 && (*TExpr)(unsafe.Pointer(pB)).FiTable < 0 && (*TExpr)(unsafe.Pointer(pA)).FiTable == iTab {
		} else {
			return int32(2)
		}
	}
	if *(*uintptr)(unsafe.Pointer(pA + 8)) != 0 {
		if int32((*TExpr)(unsafe.Pointer(pA)).Fop) == 172 || int32((*TExpr)(unsafe.Pointer(pA)).Fop) == 169 {
			if _sqlite3StrICmp(tls, *(*uintptr)(unsafe.Pointer(pA + 8)), *(*uintptr)(unsafe.Pointer(pB + 8))) != 0 {
				return int32(2)
			}
			if libc.BoolInt32((*TExpr)(unsafe.Pointer(pA)).Fflags&uint32(16777216) != 0) != libc.BoolInt32((*TExpr)(unsafe.Pointer(pB)).Fflags&uint32(16777216) != 0) {
				return int32(2)
			}
			if (*TExpr)(unsafe.Pointer(pA)).Fflags&uint32(16777216) != 0 {
				if _sqlite3WindowCompare(tls, pParse, *(*uintptr)(unsafe.Pointer(pA + 64)), *(*uintptr)(unsafe.Pointer(pB + 64)), int32(1)) != 0 {
					return int32(2)
				}
			}
		} else {
			if int32((*TExpr)(unsafe.Pointer(pA)).Fop) == 122 {
				return 0
			} else {
				if int32((*TExpr)(unsafe.Pointer(pA)).Fop) == 114 {
					if Xsqlite3_stricmp(tls, *(*uintptr)(unsafe.Pointer(pA + 8)), *(*uintptr)(unsafe.Pointer(pB + 8))) != 0 {
						return int32(2)
					}
				} else {
					if *(*uintptr)(unsafe.Pointer(pB + 8)) != 0 && int32((*TExpr)(unsafe.Pointer(pA)).Fop) != 168 && int32((*TExpr)(unsafe.Pointer(pA)).Fop) != 170 && libc.Xstrcmp(tls, *(*uintptr)(unsafe.Pointer(pA + 8)), *(*uintptr)(unsafe.Pointer(pB + 8))) != 0 {
						return int32(2)
					}
				}
			}
		}
	}
	if (*TExpr)(unsafe.Pointer(pA)).Fflags&uint32(1028) != (*TExpr)(unsafe.Pointer(pB)).Fflags&uint32(1028) {
		return int32(2)
	}
	if combinedFlags&65536 == 0 {
		if combinedFlags&4096 != 0 {
			return int32(2)
		}
		if combinedFlags&32 == 0 && _sqlite3ExprCompare(tls, pParse, (*TExpr)(unsafe.Pointer(pA)).FpLeft, (*TExpr)(unsafe.Pointer(pB)).FpLeft, iTab) != 0 {
			return int32(2)
		}
		if _sqlite3ExprCompare(tls, pParse, (*TExpr)(unsafe.Pointer(pA)).FpRight, (*TExpr)(unsafe.Pointer(pB)).FpRight, iTab) != 0 {
			return int32(2)
		}
		if _sqlite3ExprListCompare(tls, *(*uintptr)(unsafe.Pointer(pA + 32)), *(*uintptr)(unsafe.Pointer(pB + 32)), iTab) != 0 {
			return int32(2)
		}
		if int32((*TExpr)(unsafe.Pointer(pA)).Fop) != 118 && int32((*TExpr)(unsafe.Pointer(pA)).Fop) != 171 && combinedFlags&16384 == 0 {
			if int32((*TExpr)(unsafe.Pointer(pA)).FiColumn) != int32((*TExpr)(unsafe.Pointer(pB)).FiColumn) {
				return int32(2)
			}
			if int32((*TExpr)(unsafe.Pointer(pA)).Fop2) != int32((*TExpr)(unsafe.Pointer(pB)).Fop2) && int32((*TExpr)(unsafe.Pointer(pA)).Fop) == 175 {
				return int32(2)
			}
			if int32((*TExpr)(unsafe.Pointer(pA)).Fop) != 50 && (*TExpr)(unsafe.Pointer(pA)).FiTable != (*TExpr)(unsafe.Pointer(pB)).FiTable && (*TExpr)(unsafe.Pointer(pA)).FiTable != iTab {
				return int32(2)
			}
		}
	}
	return 0
}

func _sqlite3ExprSetErrorOffset(tls *libc.TLS, pExpr uintptr, iOfst int32) {
	if pExpr == 0 {
		return
	}
	if (*TExpr)(unsafe.Pointer(pExpr)).Fflags&uint32(3) != 0 {
		return
	}
	*(*int32)(unsafe.Pointer(pExpr + 52)) = iOfst
}

func _sqlite3Fts5IterNextScan(tls *libc.TLS, pIndexIter uintptr) (r int32) {
	var p, pIter, pSeg uintptr
	pIter = pIndexIter
	p = (*TFts5Iter)(unsafe.Pointer(pIter)).FpIndex
	_fts5MultiIterNext(tls, p, pIter, 0, 0)
	if (*TFts5Index)(unsafe.Pointer(p)).Frc == SQLITE_OK {
		pSeg = pIter + 104 + uintptr((*(*TFts5CResult)(unsafe.Pointer((*TFts5Iter)(unsafe.Pointer(pIter)).FaFirst + 1*4))).FiFirst)*128
		if (*TFts5SegIter)(unsafe.Pointer(pSeg)).FpLeaf != 0 && int32(*(*Tu8)(unsafe.Pointer((*TFts5SegIter)(unsafe.Pointer(pSeg)).Fterm.Fp))) != 48 {
			_fts5DataRelease(tls, (*TFts5SegIter)(unsafe.Pointer(pSeg)).FpLeaf)
			(*TFts5SegIter)(unsafe.Pointer(pSeg)).FpLeaf = uintptr(0)
			(*TFts5Iter)(unsafe.Pointer(pIter)).Fbase.FbEof = uint8(1)
		}
	}
	return _fts5IndexReturn(tls, (*TFts5Iter)(unsafe.Pointer(pIter)).FpIndex)
}

func _sqlite3Fts5PoslistReaderNext(tls *libc.TLS, pIter uintptr) (r int32) {
	if _sqlite3Fts5PoslistNext64(tls, (*TFts5PoslistReader)(unsafe.Pointer(pIter)).Fa, (*TFts5PoslistReader)(unsafe.Pointer(pIter)).Fn, unsafe.Pointer(pIter+12), unsafe.Pointer(pIter+24)) != 0 {
		(*TFts5PoslistReader)(unsafe.Pointer(pIter)).FbEof = uint8(1)
	}
	return int32((*TFts5PoslistReader)(unsafe.Pointer(pIter)).FbEof)
}

func _sqlite3IdListAppend(tls *libc.TLS, pParse uintptr, pList uintptr, pToken uintptr) (r uintptr) {
	var db, pNew, v2 uintptr
	var i, v1 int32
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	if pList == 0 {
		pList = _sqlite3DbMallocZero(tls, db, uint64(16))
		if pList == 0 {
			return uintptr(0)
		}
	} else {
		pNew = _sqlite3DbRealloc(tls, db, pList, uint64(uint64(8)+uint64((*TIdList)(unsafe.Pointer(pList)).FnId+int32(1))*uint64(8)))
		if pNew == 0 {
			_sqlite3IdListDelete(tls, unsafe.Pointer(db), pList)
			return uintptr(0)
		}
		pList = pNew
	}
	v2 = pList
	v1 = *(*int32)(unsafe.Pointer(v2))
	*(*int32)(unsafe.Pointer(v2)) = *(*int32)(unsafe.Pointer(v2)) + 1
	i = v1
	(*(*TIdList_item)(unsafe.Pointer(pList + 8 + uintptr(i)*8))).FzName = _sqlite3NameFromToken(tls, db, unsafe.Pointer(pToken))
	if int32((*TParse)(unsafe.Pointer(pParse)).FeParseMode) >= 2 && (*(*TIdList_item)(unsafe.Pointer(pList + 8 + uintptr(i)*8))).FzName != 0 {
		_sqlite3RenameTokenMap(tls, pParse, (*(*TIdList_item)(unsafe.Pointer(pList + 8 + uintptr(i)*8))).FzName, unsafe.Pointer(pToken))
	}
	return pList
}

func _sqlite3SelectDup(tls *libc.TLS, db uintptr, pDup uintptr, flags int32) (r uintptr) {
	tls.Alloc(16)
	defer tls.Free(16)
	var p, pNew, pNext, pRet uintptr
	var pp unsafe.Pointer
	pRet = uintptr(0)
	pNext = uintptr(0)
	pp = unsafe.Pointer(&pRet)
	p = pDup
	for {
		if !(p != 0) {
			break
		}
		pNew = _sqlite3DbMallocRawNN(tls, db, uint64(120))
		if pNew == 0 {
			break
		}
		(*TSelect)(unsafe.Pointer(pNew)).FpEList = _sqlite3ExprListDup(tls, db, (*TSelect)(unsafe.Pointer(p)).FpEList, flags)
		(*TSelect)(unsafe.Pointer(pNew)).FpSrc = _sqlite3SrcListDup(tls, db, (*TSelect)(unsafe.Pointer(p)).FpSrc, flags)
		(*TSelect)(unsafe.Pointer(pNew)).FpWhere = _sqlite3ExprDup(tls, db, (*TSelect)(unsafe.Pointer(p)).FpWhere, flags)
		(*TSelect)(unsafe.Pointer(pNew)).FpGroupBy = _sqlite3ExprListDup(tls, db, (*TSelect)(unsafe.Pointer(p)).FpGroupBy, flags)
		(*TSelect)(unsafe.Pointer(pNew)).FpHaving = _sqlite3ExprDup(tls, db, (*TSelect)(unsafe.Pointer(p)).FpHaving, flags)
		(*TSelect)(unsafe.Pointer(pNew)).FpOrderBy = _sqlite3ExprListDup(tls, db, (*TSelect)(unsafe.Pointer(p)).FpOrderBy, flags)
		(*TSelect)(unsafe.Pointer(pNew)).Fop = (*TSelect)(unsafe.Pointer(p)).Fop
		(*TSelect)(unsafe.Pointer(pNew)).FpNext = pNext
		(*TSelect)(unsafe.Pointer(pNew)).FpPrior = uintptr(0)
		(*TSelect)(unsafe.Pointer(pNew)).FpLimit = _sqlite3ExprDup(tls, db, (*TSelect)(unsafe.Pointer(p)).FpLimit, flags)
		(*TSelect)(unsafe.Pointer(pNew)).FiLimit = 0
		(*TSelect)(unsafe.Pointer(pNew)).FiOffset = 0
		(*TSelect)(unsafe.Pointer(pNew)).FselFlags = (*TSelect)(unsafe.Pointer(p)).FselFlags
		(*TSelect)(unsafe.Pointer(pNew)).FnSelectRow = (*TSelect)(unsafe.Pointer(p)).FnSelectRow
		(*TSelect)(unsafe.Pointer(pNew)).FpWith = _sqlite3WithDup(tls, db, (*TSelect)(unsafe.Pointer(p)).FpWith)
		(*TSelect)(unsafe.Pointer(pNew)).FpWin = uintptr(0)
		(*TSelect)(unsafe.Pointer(pNew)).FpWinDefn = _sqlite3WindowListDup(tls, db, (*TSelect)(unsafe.Pointer(p)).FpWinDefn)
		if (*TSelect)(unsafe.Pointer(p)).FpWin != 0 && int32((*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed) == 0 {
			_gatherSelectWindows(tls, pNew)
		}
		(*TSelect)(unsafe.Pointer(pNew)).FselId = (*TSelect)(unsafe.Pointer(p)).FselId
		if (*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed != 0 {
			(*TSelect)(unsafe.Pointer(pNew)).FpNext = uintptr(0)
			_sqlite3SelectDelete(tls, unsafe.Pointer(db), pNew)
			break
		}
		*(*uintptr)(pp) = pNew
		pp = unsafe.Pointer(pNew + 72)
		pNext = pNew
		goto _1
	_1:
		;
		p = (*TSelect)(unsafe.Pointer(p)).FpPrior
	}
	return pRet
}

func _sqlite3WalkExprNN(tls *libc.TLS, pWalker uintptr, pExpr uintptr) (r int32) {
	var rc int32
	for int32(1) != 0 {
		rc = (*(*func(*libc.TLS, uintptr, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*TWalker)(unsafe.Pointer(pWalker)).FxExprCallback})))(tls, pWalker, pExpr)
		if rc != 0 {
			return rc & 2
		}
		if !((*TExpr)(unsafe.Pointer(pExpr)).Fflags&uint32(8454144) != uint32(0)) {
			if (*TExpr)(unsafe.Pointer(pExpr)).FpLeft != 0 && _sqlite3WalkExprNN(tls, pWalker, (*TExpr)(unsafe.Pointer(pExpr)).FpLeft) != 0 {
				return int32(WRC_Abort)
			}
			if (*TExpr)(unsafe.Pointer(pExpr)).FpRight != 0 {
				pExpr = (*TExpr)(unsafe.Pointer(pExpr)).FpRight
				continue
			} else {
				if (*TExpr)(unsafe.Pointer(pExpr)).Fflags&4096 != 0 {
					if _sqlite3WalkSelect(tls, pWalker, *(*uintptr)(unsafe.Pointer(pExpr + 32))) != 0 {
						return int32(WRC_Abort)
					}
				} else {
					if *(*uintptr)(unsafe.Pointer(pExpr + 32)) != 0 {
						if _sqlite3WalkExprList(tls, pWalker, *(*uintptr)(unsafe.Pointer(pExpr + 32))) != 0 {
							return int32(WRC_Abort)
						}
					}
					if (*TExpr)(unsafe.Pointer(pExpr)).Fflags&uint32(16777216) != 0 {
						if _walkWindowList(tls, pWalker, *(*uintptr)(unsafe.Pointer(pExpr + 64)), int32(1)) != 0 {
							return int32(WRC_Abort)
						}
					}
				}
			}
		}
		break
	}
	return WRC_Continue
}

func _sqlite3WithDup(tls *libc.TLS, db uintptr, p uintptr) (r uintptr) {
	var i int32
	var nByte Tsqlite3_int64
	var pRet uintptr
	pRet = uintptr(0)
	if p != 0 {
		nByte = int64(uint64(16) + uint64((*TWith)(unsafe.Pointer(p)).FnCte)*uint64(48))
		pRet = _sqlite3DbMallocZero(tls, db, uint64(nByte))
		if pRet != 0 {
			(*TWith)(unsafe.Pointer(pRet)).FnCte = (*TWith)(unsafe.Pointer(p)).FnCte
			i = 0
			for {
				if !(i < (*TWith)(unsafe.Pointer(p)).FnCte) {
					break
				}
				(*(*TCte)(unsafe.Pointer(pRet + 16 + uintptr(i)*48))).FpSelect = _sqlite3SelectDup(tls, db, (*(*TCte)(unsafe.Pointer(p + 16 + uintptr(i)*48))).FpSelect, 0)
				(*(*TCte)(unsafe.Pointer(pRet + 16 + uintptr(i)*48))).FpCols = _sqlite3ExprListDup(tls, db, (*(*TCte)(unsafe.Pointer(p + 16 + uintptr(i)*48))).FpCols, 0)
				(*(*TCte)(unsafe.Pointer(pRet + 16 + uintptr(i)*48))).FzName = _sqlite3DbStrDup(tls, db, (*(*TCte)(unsafe.Pointer(p + 16 + uintptr(i)*48))).FzName)
				(*(*TCte)(unsafe.Pointer(pRet + 16 + uintptr(i)*48))).FeM10d = (*(*TCte)(unsafe.Pointer(p + 16 + uintptr(i)*48))).FeM10d
				goto _1
			_1:
				;
				i = i + 1
			}
		}
	}
	return pRet
}

func _statColumn(tls *libc.TLS, pCursor uintptr, ctx uintptr, i int32) (r int32) {
	var db, pCsr uintptr
	var iDb int32
	pCsr = pCursor
	switch i {
	case 0:
		Xsqlite3_result_text(tls, ctx, (*TStatCursor)(unsafe.Pointer(pCsr)).FzName, -int32(1), uintptr(18446744073709551615))
	case int32(1):
		if !((*TStatCursor)(unsafe.Pointer(pCsr)).FisAgg != 0) {
			Xsqlite3_result_text(tls, ctx, (*TStatCursor)(unsafe.Pointer(pCsr)).FzPath, -int32(1), uintptr(18446744073709551615))
		}
	case int32(2):
		if (*TStatCursor)(unsafe.Pointer(pCsr)).FisAgg != 0 {
			Xsqlite3_result_int64(tls, ctx, int64((*TStatCursor)(unsafe.Pointer(pCsr)).FnPage))
		} else {
			Xsqlite3_result_int64(tls, ctx, int64((*TStatCursor)(unsafe.Pointer(pCsr)).FiPageno))
		}
	case int32(3):
		if !((*TStatCursor)(unsafe.Pointer(pCsr)).FisAgg != 0) {
			Xsqlite3_result_text(tls, ctx, (*TStatCursor)(unsafe.Pointer(pCsr)).FzPagetype, -int32(1), uintptr(0))
		}
	case int32(4):
		Xsqlite3_result_int64(tls, ctx, int64((*TStatCursor)(unsafe.Pointer(pCsr)).FnCell))
	case int32(5):
		Xsqlite3_result_int64(tls, ctx, (*TStatCursor)(unsafe.Pointer(pCsr)).FnPayload)
	case int32(6):
		Xsqlite3_result_int64(tls, ctx, (*TStatCursor)(unsafe.Pointer(pCsr)).FnUnused)
	case int32(7):
		Xsqlite3_result_int64(tls, ctx, int64((*TStatCursor)(unsafe.Pointer(pCsr)).FnMxPayload))
	case int32(8):
		if !((*TStatCursor)(unsafe.Pointer(pCsr)).FisAgg != 0) {
			Xsqlite3_result_int64(tls, ctx, (*TStatCursor)(unsafe.Pointer(pCsr)).FiOffset)
		}
	case int32(9):
		Xsqlite3_result_int64(tls, ctx, (*TStatCursor)(unsafe.Pointer(pCsr)).FszPage)
	case int32(10):
		db = Xsqlite3_context_db_handle(tls, ctx)
		iDb = (*TStatCursor)(unsafe.Pointer(pCsr)).FiDb
		Xsqlite3_result_text(tls, ctx, (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb)*32))).FzDbSName, -int32(1), uintptr(0))
	default:
		Xsqlite3_result_int(tls, ctx, int32((*TStatCursor)(unsafe.Pointer(pCsr)).FisAgg))
		break
	}
	return SQLITE_OK
}

func _tableAndColumnIndex(tls *libc.TLS, pSrc uintptr, iStart int32, iEnd int32, zCol uintptr, piTab unsafe.Pointer, piCol unsafe.Pointer, bIgnoreHidden int32) (r int32) {
	var i, iCol int32
	i = iStart
	for {
		if !(i <= iEnd) {
			break
		}
		iCol = _sqlite3ColumnIndex(tls, (*(*TSrcItem)(unsafe.Pointer(pSrc + 8 + uintptr(i)*80))).FpSTab, zCol)
		if iCol >= 0 && (bIgnoreHidden == 0 || libc.BoolInt32(int32((*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer((*(*TSrcItem)(unsafe.Pointer(pSrc + 8 + uintptr(i)*80))).FpSTab)).FaCol+uintptr(iCol)*16)).FcolFlags)&2 != 0) == 0) {
			if piTab != nil {
				_sqlite3SrcItemColumnUsed(tls, pSrc+8+uintptr(i)*80, iCol)
				*(*int32)(piTab) = i
				*(*int32)(piCol) = iCol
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

func _exprProbability(tls *libc.TLS, p uintptr) (r1 int32) {
	var r float64
	r = -libc.Float64FromFloat64(1)
	if int32((*TExpr)(unsafe.Pointer(p)).Fop) != 154 {
		return -int32(1)
	}
	_sqlite3AtoF(tls, *(*uintptr)(unsafe.Pointer(p + 8)), unsafe.Pointer(&r))
	if r > float64(1) {
		return -int32(1)
	}
	return int32(float64(r * libc.Float64FromFloat64(1.34217728e+08)))
}

func Xsqlite3_column_count(tls *libc.TLS, pStmt uintptr) (r int32) {
	var pVm uintptr
	pVm = pStmt
	if pVm == 0 {
		return 0
	}
	return int32((*TVdbe)(unsafe.Pointer(pVm)).FnResColumn)
}

func Xsqlite3_data_count(tls *libc.TLS, pStmt uintptr) (r int32) {
	var pVm uintptr
	pVm = pStmt
	if pVm == 0 || (*TVdbe)(unsafe.Pointer(pVm)).FpResultRow == 0 {
		return 0
	}
	return int32((*TVdbe)(unsafe.Pointer(pVm)).FnResColumn)
}

func Xsqlite3_stmt_busy(tls *libc.TLS, pStmt uintptr) (r int32) {
	var v uintptr
	v = pStmt
	return libc.BoolInt32(v != 0 && int32((*TVdbe)(unsafe.Pointer(v)).FeVdbeState) == 2)
}

func Xsqlite3_value_frombind(tls *libc.TLS, pVal uintptr) (r int32) {
	return libc.BoolInt32(int32((*Tsqlite3_value)(unsafe.Pointer(pVal)).Fflags)&64 != 0)
}

func Xsqlite3_value_nochange(tls *libc.TLS, pVal uintptr) (r int32) {
	return libc.BoolInt32(int32((*Tsqlite3_value)(unsafe.Pointer(pVal)).Fflags)&int32(1025) == int32(1025))
}

func Xsqlite3_value_type(tls *libc.TLS, pVal uintptr) (r int32) {
	return int32(_aType[int32((*Tsqlite3_value)(unsafe.Pointer(pVal)).Fflags)&63])
}

func _btreeInitPage(tls *libc.TLS, pPage uintptr) (r int32) {
	var data, pBt uintptr
	pBt = (*TMemPage)(unsafe.Pointer(pPage)).FpBt
	data = (*TMemPage)(unsafe.Pointer(pPage)).FaData + uintptr((*TMemPage)(unsafe.Pointer(pPage)).FhdrOffset)
	if _decodeFlags(tls, pPage, int32(*(*Tu8)(unsafe.Pointer(data)))) != 0 {
		return _sqlite3CorruptError(tls, int32(75411))
	}
	(*TMemPage)(unsafe.Pointer(pPage)).FmaskPage = uint16((*TBtShared)(unsafe.Pointer(pBt)).FpageSize - uint32(1))
	(*TMemPage)(unsafe.Pointer(pPage)).FnOverflow = uint8(0)
	(*TMemPage)(unsafe.Pointer(pPage)).FcellOffset = uint16(int32((*TMemPage)(unsafe.Pointer(pPage)).FhdrOffset) + int32(8) + int32((*TMemPage)(unsafe.Pointer(pPage)).FchildPtrSize))
	(*TMemPage)(unsafe.Pointer(pPage)).FaCellIdx = data + uintptr((*TMemPage)(unsafe.Pointer(pPage)).FchildPtrSize) + 8
	(*TMemPage)(unsafe.Pointer(pPage)).FaDataEnd = (*TMemPage)(unsafe.Pointer(pPage)).FaData + uintptr((*TBtShared)(unsafe.Pointer(pBt)).FpageSize)
	(*TMemPage)(unsafe.Pointer(pPage)).FaDataOfst = (*TMemPage)(unsafe.Pointer(pPage)).FaData + uintptr((*TMemPage)(unsafe.Pointer(pPage)).FchildPtrSize)
	(*TMemPage)(unsafe.Pointer(pPage)).FnCell = uint16(int32(*(*Tu8)(unsafe.Pointer(data + 3)))<<int32(8) | int32(*(*Tu8)(unsafe.Pointer(data + 3 + 1))))
	if uint32((*TMemPage)(unsafe.Pointer(pPage)).FnCell) > ((*TBtShared)(unsafe.Pointer(pBt)).FpageSize-8)/6 {
		return _sqlite3CorruptError(tls, int32(75425))
	}
	(*TMemPage)(unsafe.Pointer(pPage)).FnFree = -int32(1)
	(*TMemPage)(unsafe.Pointer(pPage)).FisInit = uint8(1)
	if (*Tsqlite3)(unsafe.Pointer((*TBtShared)(unsafe.Pointer(pBt)).Fdb)).Fflags&2097152 != 0 {
		return _btreeCellSizeCheck(tls, pPage)
	}
	return SQLITE_OK
}

func _btreeParseCellPtrNoPayload(tls *libc.TLS, pPage uintptr, pCell uintptr, pInfo uintptr) {
	_ = pPage
	(*TCellInfo)(unsafe.Pointer(pInfo)).FnSize = uint16(int32(4) + int32(_sqlite3GetVarint(tls, pCell+4, unsafe.Pointer(pInfo))))
	(*TCellInfo)(unsafe.Pointer(pInfo)).FnPayload = uint32(0)
	(*TCellInfo)(unsafe.Pointer(pInfo)).FnLocal = uint16(0)
	(*TCellInfo)(unsafe.Pointer(pInfo)).FpPayload = uintptr(0)
	return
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

func _dbpageRowid(tls *libc.TLS, pCursor uintptr, pRowid uintptr) (r int32) {
	var pCsr uintptr
	pCsr = pCursor
	*(*Tsqlite_int64)(unsafe.Pointer(pRowid)) = int64((*TDbpageCursor)(unsafe.Pointer(pCsr)).Fpgno)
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

func _invalidateIncrblobCursors(tls *libc.TLS, pBtree uintptr, pgnoRoot TPgno, iRow Ti64, isClearTable int32) {
	var p uintptr
	(*TBtree)(unsafe.Pointer(pBtree)).FhasIncrblobCur = uint8(0)
	p = (*TBtShared)(unsafe.Pointer((*TBtree)(unsafe.Pointer(pBtree)).FpBt)).FpCursor
	for {
		if !(p != 0) {
			break
		}
		if int32((*TBtCursor)(unsafe.Pointer(p)).FcurFlags)&16 != 0 {
			(*TBtree)(unsafe.Pointer(pBtree)).FhasIncrblobCur = uint8(1)
			if (*TBtCursor)(unsafe.Pointer(p)).FpgnoRoot == pgnoRoot && (isClearTable != 0 || (*TBtCursor)(unsafe.Pointer(p)).Finfo.FnKey == iRow) {
				(*TBtCursor)(unsafe.Pointer(p)).FeState = uint8(CURSOR_INVALID)
			}
		}
		goto _1
	_1:
		;
		p = (*TBtCursor)(unsafe.Pointer(p)).FpNext
	}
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

func _sqlite3TriggerUpdateStep(tls *libc.TLS, pParse uintptr, pTabList uintptr, pFrom uintptr, pEList uintptr, pWhere uintptr, orconf Tu8, zStart uintptr, zEnd uintptr) (r uintptr) {
	var as TToken
	var db, pFromDup, pSub, pTriggerStep uintptr
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	pTriggerStep = _triggerStepAllocate(tls, pParse, uint8(TK_UPDATE), pTabList, zStart, zEnd)
	if pTriggerStep != 0 {
		pFromDup = uintptr(0)
		if int32((*TParse)(unsafe.Pointer(pParse)).FeParseMode) >= 2 {
			(*TTriggerStep)(unsafe.Pointer(pTriggerStep)).FpExprList = pEList
			(*TTriggerStep)(unsafe.Pointer(pTriggerStep)).FpWhere = pWhere
			pFromDup = pFrom
			pEList = uintptr(0)
			pWhere = uintptr(0)
			pFrom = uintptr(0)
		} else {
			(*TTriggerStep)(unsafe.Pointer(pTriggerStep)).FpExprList = _sqlite3ExprListDup(tls, db, pEList, int32(EXPRDUP_REDUCE))
			(*TTriggerStep)(unsafe.Pointer(pTriggerStep)).FpWhere = _sqlite3ExprDup(tls, db, pWhere, int32(EXPRDUP_REDUCE))
			pFromDup = _sqlite3SrcListDup(tls, db, pFrom, int32(EXPRDUP_REDUCE))
		}
		(*TTriggerStep)(unsafe.Pointer(pTriggerStep)).Forconf = orconf
		if pFromDup != 0 && !(int32((*TParse)(unsafe.Pointer(pParse)).FeParseMode) >= int32(2)) {
			as = TToken{}
			pSub = _sqlite3SelectNew(tls, pParse, uintptr(0), pFromDup, uintptr(0), uintptr(0), uintptr(0), uintptr(0), uint32(SF_NestedFrom), uintptr(0))
			pFromDup = _sqlite3SrcListAppendFromTerm(tls, pParse, uintptr(0), uintptr(0), uintptr(0), unsafe.Pointer(&as), pSub, uintptr(0))
		}
		if pFromDup != 0 && (*TTriggerStep)(unsafe.Pointer(pTriggerStep)).FpSrc != 0 {
			(*TTriggerStep)(unsafe.Pointer(pTriggerStep)).FpSrc = _sqlite3SrcListAppendList(tls, pParse, (*TTriggerStep)(unsafe.Pointer(pTriggerStep)).FpSrc, pFromDup)
		} else {
			_sqlite3SrcListDelete(tls, unsafe.Pointer(db), pFromDup)
		}
	}
	_sqlite3ExprListDelete(tls, unsafe.Pointer(db), pEList)
	_sqlite3ExprDelete(tls, unsafe.Pointer(db), pWhere)
	_sqlite3SrcListDelete(tls, unsafe.Pointer(db), pFrom)
	return pTriggerStep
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

func _sqlite3WalkSelectExpr(tls *libc.TLS, pWalker uintptr, p uintptr) (r int32) {
	var pParse, v1 uintptr
	var rc int32
	var v2 bool
	if _sqlite3WalkExprList(tls, pWalker, (*TSelect)(unsafe.Pointer(p)).FpEList) != 0 {
		return int32(WRC_Abort)
	}
	if _sqlite3WalkExpr(tls, pWalker, (*TSelect)(unsafe.Pointer(p)).FpWhere) != 0 {
		return int32(WRC_Abort)
	}
	if _sqlite3WalkExprList(tls, pWalker, (*TSelect)(unsafe.Pointer(p)).FpGroupBy) != 0 {
		return int32(WRC_Abort)
	}
	if _sqlite3WalkExpr(tls, pWalker, (*TSelect)(unsafe.Pointer(p)).FpHaving) != 0 {
		return int32(WRC_Abort)
	}
	if _sqlite3WalkExprList(tls, pWalker, (*TSelect)(unsafe.Pointer(p)).FpOrderBy) != 0 {
		return int32(WRC_Abort)
	}
	if _sqlite3WalkExpr(tls, pWalker, (*TSelect)(unsafe.Pointer(p)).FpLimit) != 0 {
		return int32(WRC_Abort)
	}
	if (*TSelect)(unsafe.Pointer(p)).FpWinDefn != 0 {
		if v2 = (*TWalker)(unsafe.Pointer(pWalker)).FxSelectCallback2 == __ccgo_fp(_sqlite3WalkWinDefnDummyCallback); !v2 {
			v1 = (*TWalker)(unsafe.Pointer(pWalker)).FpParse
			pParse = v1
		}
		if v2 || v1 != 0 && int32((*TParse)(unsafe.Pointer(pParse)).FeParseMode) >= 2 || (*TWalker)(unsafe.Pointer(pWalker)).FxSelectCallback2 == __ccgo_fp(_sqlite3SelectPopWith) {
			rc = _walkWindowList(tls, pWalker, (*TSelect)(unsafe.Pointer(p)).FpWinDefn, 0)
			return rc
		}
	}
	return WRC_Continue
}

func _sqlite3WindowCompare(tls *libc.TLS, pParse uintptr, p1 uintptr, p2 uintptr, bFilter int32) (r int32) {
	var res, v1 int32
	if p1 == 0 || p2 == 0 {
		return int32(1)
	}
	if int32((*TWindow)(unsafe.Pointer(p1)).FeFrmType) != int32((*TWindow)(unsafe.Pointer(p2)).FeFrmType) {
		return int32(1)
	}
	if int32((*TWindow)(unsafe.Pointer(p1)).FeStart) != int32((*TWindow)(unsafe.Pointer(p2)).FeStart) {
		return int32(1)
	}
	if int32((*TWindow)(unsafe.Pointer(p1)).FeEnd) != int32((*TWindow)(unsafe.Pointer(p2)).FeEnd) {
		return int32(1)
	}
	if int32((*TWindow)(unsafe.Pointer(p1)).FeExclude) != int32((*TWindow)(unsafe.Pointer(p2)).FeExclude) {
		return int32(1)
	}
	if _sqlite3ExprCompare(tls, pParse, (*TWindow)(unsafe.Pointer(p1)).FpStart, (*TWindow)(unsafe.Pointer(p2)).FpStart, -int32(1)) != 0 {
		return int32(1)
	}
	if _sqlite3ExprCompare(tls, pParse, (*TWindow)(unsafe.Pointer(p1)).FpEnd, (*TWindow)(unsafe.Pointer(p2)).FpEnd, -int32(1)) != 0 {
		return int32(1)
	}
	v1 = _sqlite3ExprListCompare(tls, (*TWindow)(unsafe.Pointer(p1)).FpPartition, (*TWindow)(unsafe.Pointer(p2)).FpPartition, -int32(1))
	res = v1
	if v1 != 0 {
		return res
	}
	v1 = _sqlite3ExprListCompare(tls, (*TWindow)(unsafe.Pointer(p1)).FpOrderBy, (*TWindow)(unsafe.Pointer(p2)).FpOrderBy, -int32(1))
	res = v1
	if v1 != 0 {
		return res
	}
	if bFilter != 0 {
		v1 = _sqlite3ExprCompare(tls, pParse, (*TWindow)(unsafe.Pointer(p1)).FpFilter, (*TWindow)(unsafe.Pointer(p2)).FpFilter, -int32(1))
		res = v1
		if v1 != 0 {
			return res
		}
	}
	return 0
}

func _unixDeviceCharacteristics(tls *libc.TLS, id uintptr) (r int32) {
	var pFd uintptr
	pFd = id
	_setDeviceCharacteristics(tls, pFd)
	return (*TunixFile)(unsafe.Pointer(pFd)).FdeviceCharacteristics
}

func _unixSectorSize(tls *libc.TLS, id uintptr) (r int32) {
	var pFd uintptr
	pFd = id
	_setDeviceCharacteristics(tls, pFd)
	return (*TunixFile)(unsafe.Pointer(pFd)).FsectorSize
}

func _writeInt16(tls *libc.TLS, p uintptr, i int32) {
	*(*Tu8)(unsafe.Pointer(p)) = uint8(i >> 8 & 255)
	*(*Tu8)(unsafe.Pointer(p + 1)) = uint8(i >> 0 & 255)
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

func _selectAddSubqueryTypeInfo(tls *libc.TLS, pWalker uintptr, p uintptr) {
	var i int32
	var pFrom, pParse, pSel, pTab, pTabList uintptr
	if (*TSelect)(unsafe.Pointer(p)).FselFlags&128 != 0 {
		return
	}
	*(*Tu32)(unsafe.Pointer(p + 4)) |= uint32(SF_HasTypeInfo)
	pParse = (*TWalker)(unsafe.Pointer(pWalker)).FpParse
	pTabList = (*TSelect)(unsafe.Pointer(p)).FpSrc
	i = 0
	pFrom = pTabList + 8
	for {
		if !(i < (*TSrcList)(unsafe.Pointer(pTabList)).FnSrc) {
			break
		}
		pTab = (*TSrcItem)(unsafe.Pointer(pFrom)).FpSTab
		if (*TTable)(unsafe.Pointer(pTab)).FtabFlags&16384 != 0 && int32(*(*uint32)(unsafe.Pointer(pFrom + 24 + 4))&0x4>>2) != 0 {
			pSel = (*TSubquery)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pFrom + 72)))).FpSelect
			_sqlite3SubqueryColumnTypes(tls, pParse, pTab, pSel, int8(SQLITE_AFF_NONE))
		}
		goto _1
	_1:
		;
		i = i + 1
		pFrom += 80
	}
}

func _sqlite3MatchEName(tls *libc.TLS, pItem uintptr, zCol uintptr, zTab uintptr, zDb uintptr, pbRowid unsafe.Pointer) (r int32) {
	var eEName, n int32
	var zSpan uintptr
	eEName = int32(uint32(*(*uint16)(unsafe.Pointer(pItem + 16 + 4)) & 0x3 >> 0))
	if eEName != 2 && (eEName != 3 || pbRowid == nil) {
		return 0
	}
	zSpan = (*TExprList_item)(unsafe.Pointer(pItem)).FzEName
	n = 0
	for {
		if !(*(*int8)(unsafe.Pointer(zSpan + uintptr(n))) != 0 && int32(*(*int8)(unsafe.Pointer(zSpan + uintptr(n)))) != 46) {
			break
		}
		goto _1
	_1:
		;
		n = n + 1
	}
	if zDb != 0 && (Xsqlite3_strnicmp(tls, zSpan, zDb, n) != 0 || int32(*(*int8)(unsafe.Pointer(zDb + uintptr(n)))) != 0) {
		return 0
	}
	zSpan = zSpan + uintptr(n+1)
	n = 0
	for {
		if !(*(*int8)(unsafe.Pointer(zSpan + uintptr(n))) != 0 && int32(*(*int8)(unsafe.Pointer(zSpan + uintptr(n)))) != 46) {
			break
		}
		goto _2
	_2:
		;
		n = n + 1
	}
	if zTab != 0 && (Xsqlite3_strnicmp(tls, zSpan, zTab, n) != 0 || int32(*(*int8)(unsafe.Pointer(zTab + uintptr(n)))) != 0) {
		return 0
	}
	zSpan = zSpan + uintptr(n+1)
	if zCol != 0 {
		if eEName == 2 && _sqlite3StrICmp(tls, zSpan, zCol) != 0 {
			return 0
		}
		if eEName == 3 && _sqlite3IsRowid(tls, zCol) == 0 {
			return 0
		}
	}
	if eEName == 3 {
		*(*int32)(pbRowid) = int32(1)
	}
	return int32(1)
}

func _sqlite3ResultSetOfSelect(tls *libc.TLS, pParse uintptr, pSelect uintptr, aff int8) (r uintptr) {
	var db, pTab uintptr
	var savedFlags Tu64
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	(*TParse)(unsafe.Pointer(pParse)).FnNestSel = (*TParse)(unsafe.Pointer(pParse)).FnNestSel + 1
	if _checkSubqueryNestingDepth(tls, pParse) != 0 {
		return uintptr(0)
	}
	savedFlags = (*Tsqlite3)(unsafe.Pointer(db)).Fflags
	*(*Tu64)(unsafe.Pointer(db + 48)) &= uint64(18446744073709551611)
	*(*Tu64)(unsafe.Pointer(db + 48)) |= uint64(SQLITE_ShortColNames)
	_sqlite3SelectPrep(tls, pParse, pSelect, uintptr(0))
	(*Tsqlite3)(unsafe.Pointer(db)).Fflags = savedFlags
	if (*TParse)(unsafe.Pointer(pParse)).FnErr != 0 {
		return uintptr(0)
	}
	for (*TSelect)(unsafe.Pointer(pSelect)).FpPrior != 0 {
		pSelect = (*TSelect)(unsafe.Pointer(pSelect)).FpPrior
	}
	pTab = _sqlite3DbMallocZero(tls, db, uint64(120))
	if pTab == 0 {
		return uintptr(0)
	}
	(*TTable)(unsafe.Pointer(pTab)).FnTabRef = uint32(1)
	(*TTable)(unsafe.Pointer(pTab)).FzName = uintptr(0)
	(*TTable)(unsafe.Pointer(pTab)).FnRowLogEst = int16(200)
	_sqlite3ColumnsFromExprList(tls, pParse, (*TSelect)(unsafe.Pointer(pSelect)).FpEList, pTab+54, pTab+8)
	_sqlite3SubqueryColumnTypes(tls, pParse, pTab, pSelect, aff)
	(*TTable)(unsafe.Pointer(pTab)).FiPKey = int16(-int32(1))
	if (*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed != 0 {
		_sqlite3DeleteTable(tls, unsafe.Pointer(db), pTab)
		return uintptr(0)
	}
	(*TParse)(unsafe.Pointer(pParse)).FnNestSel = (*TParse)(unsafe.Pointer(pParse)).FnNestSel - 1
	return pTab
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

func Xsqlite3_transfer_bindings(tls *libc.TLS, pFromStmt uintptr, pToStmt uintptr) (r int32) {
	var pFrom, pTo uintptr
	pFrom = pFromStmt
	pTo = pToStmt
	if int32((*TVdbe)(unsafe.Pointer(pFrom)).FnVar) != int32((*TVdbe)(unsafe.Pointer(pTo)).FnVar) {
		return int32(SQLITE_ERROR)
	}
	if (*TVdbe)(unsafe.Pointer(pTo)).Fexpmask != 0 {
		libc.SetBitFieldPtr16Uint32(pTo+200, uint32(1), 0, 0x3)
	}
	if (*TVdbe)(unsafe.Pointer(pFrom)).Fexpmask != 0 {
		libc.SetBitFieldPtr16Uint32(pFrom+200, uint32(1), 0, 0x3)
	}
	return _sqlite3TransferBindings(tls, pFromStmt, pToStmt)
}

func _inAnyUsingClause(tls *libc.TLS, zName uintptr, pBase uintptr, N int32) (r int32) {
	for N > 0 {
		N = N - 1
		pBase += 80
		if int32(*(*uint32)(unsafe.Pointer(pBase + 24 + 4))&0x800>>11) == 0 {
			continue
		}
		if *(*uintptr)(unsafe.Pointer(pBase + 64)) == 0 {
			continue
		}
		if _sqlite3IdListIndex(tls, *(*uintptr)(unsafe.Pointer(pBase + 64)), zName) >= 0 {
			return int32(1)
		}
	}
	return 0
}

func _indexColumnNotNull(tls *libc.TLS, pIdx uintptr, iCol int32) (r int32) {
	var j int32
	j = int32(*(*Ti16)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FaiColumn + uintptr(iCol)*2)))
	if j >= 0 {
		return int32(uint32(*(*uint8)(unsafe.Pointer((*TTable)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FpTable)).FaCol + uintptr(j)*16 + 8)) & 0xf >> 0))
	} else {
		if j == -int32(1) {
			return int32(1)
		} else {
			return 0
		}
	}
	return r
}

func _sameSrcAlias(tls *libc.TLS, p0 uintptr, pSrc uintptr) (r int32) {
	var i int32
	var p1 uintptr
	i = 0
	for {
		if !(i < (*TSrcList)(unsafe.Pointer(pSrc)).FnSrc) {
			break
		}
		p1 = pSrc + 8 + uintptr(i)*80
		if p1 == p0 {
			goto _1
		}
		if (*TSrcItem)(unsafe.Pointer(p0)).FpSTab == (*TSrcItem)(unsafe.Pointer(p1)).FpSTab && 0 == Xsqlite3_stricmp(tls, (*TSrcItem)(unsafe.Pointer(p0)).FzAlias, (*TSrcItem)(unsafe.Pointer(p1)).FzAlias) {
			return int32(1)
		}
		if int32(*(*uint32)(unsafe.Pointer(p1 + 24 + 4))&0x4>>2) != 0 && (*TSelect)(unsafe.Pointer((*TSubquery)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(p1 + 72)))).FpSelect)).FselFlags&2048 != 0 && _sameSrcAlias(tls, p0, (*TSelect)(unsafe.Pointer((*TSubquery)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(p1 + 72)))).FpSelect)).FpSrc) != 0 {
			return int32(1)
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	return 0
}

func _sqlite3SelectExpand(tls *libc.TLS, pParse uintptr, pSelect uintptr) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var _ TWalker
	(*(*TWalker)(unsafe.Pointer(bp))).FxExprCallback = __ccgo_fp(callback_sqlite3ExprWalkNoop())
	(*(*TWalker)(unsafe.Pointer(bp))).FpParse = pParse
	if int32(Tbft(*(*uint16)(unsafe.Pointer(pParse + 40))&0x4>>2)) != 0 {
		(*(*TWalker)(unsafe.Pointer(bp))).FxSelectCallback = __ccgo_fp(_convertCompoundSelectToSubquery)
		(*(*TWalker)(unsafe.Pointer(bp))).FxSelectCallback2 = uintptr(0)
		_sqlite3WalkSelect(tls, bp, pSelect)
	}
	(*(*TWalker)(unsafe.Pointer(bp))).FxSelectCallback = __ccgo_fp(_selectExpander)
	(*(*TWalker)(unsafe.Pointer(bp))).FxSelectCallback2 = __ccgo_fp(_sqlite3SelectPopWith)
	(*(*TWalker)(unsafe.Pointer(bp))).FeCode = uint16(0)
	_sqlite3WalkSelect(tls, bp, pSelect)
}

func _sqlite3SrcItemColumnUsed(tls *libc.TLS, pItem uintptr, iCol int32) {
	var pResults uintptr
	if int32(*(*uint32)(unsafe.Pointer(pItem + 24 + 4))&0x4000>>14) != 0 {
		pResults = (*TSelect)(unsafe.Pointer((*TSubquery)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pItem + 72)))).FpSelect)).FpEList
		libc.SetBitFieldPtr16Uint32(pResults+8+uintptr(iCol)*32+16+4, uint32(1), 6, 0x40)
	}
}

func _sqlite3SrcListLookup(tls *libc.TLS, pParse uintptr, pSrc uintptr) (r uintptr) {
	var pItem, pTab uintptr
	pItem = pSrc + 8
	pTab = _sqlite3LocateTableItem(tls, pParse, uint32(0), pItem)
	if (*TSrcItem)(unsafe.Pointer(pItem)).FpSTab != 0 {
		_sqlite3DeleteTable(tls, unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb), (*TSrcItem)(unsafe.Pointer(pItem)).FpSTab)
	}
	(*TSrcItem)(unsafe.Pointer(pItem)).FpSTab = pTab
	libc.SetBitFieldPtr32Uint32(pItem+24+4, uint32(1), 10, 0x400)
	if pTab != 0 {
		(*TTable)(unsafe.Pointer(pTab)).FnTabRef = (*TTable)(unsafe.Pointer(pTab)).FnTabRef + 1
		if int32(*(*uint32)(unsafe.Pointer(pItem + 24 + 4))&0x2>>1) != 0 && _sqlite3IndexedByLookup(tls, pParse, pItem) != 0 {
			pTab = uintptr(0)
		}
	}
	return pTab
}

func _sqlite3WalkSelectFrom(tls *libc.TLS, pWalker uintptr, p uintptr) (r int32) {
	var i int32
	var pItem, pSrc uintptr
	pSrc = (*TSelect)(unsafe.Pointer(p)).FpSrc
	if pSrc != 0 {
		i = (*TSrcList)(unsafe.Pointer(pSrc)).FnSrc
		pItem = pSrc + 8
		for {
			if !(i > 0) {
				break
			}
			if int32(*(*uint32)(unsafe.Pointer(pItem + 24 + 4))&0x4>>2) != 0 && _sqlite3WalkSelect(tls, pWalker, (*TSubquery)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pItem + 72)))).FpSelect) != 0 {
				return int32(WRC_Abort)
			}
			if int32(*(*uint32)(unsafe.Pointer(pItem + 24 + 4))&0x8>>3) != 0 && _sqlite3WalkExprList(tls, pWalker, *(*uintptr)(unsafe.Pointer(pItem + 48))) != 0 {
				return int32(WRC_Abort)
			}
			goto _1
		_1:
			;
			i = i - 1
			pItem += 80
		}
	}
	return WRC_Continue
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

type TFts5DlidxIter = struct {
	F__ccgo_align [0]uint64
	FnLvl         int32
	FiSegid       int32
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

func Xsqlite3_auto_extension(tls *libc.TLS, __ccgo_fp_xInit uintptr) (r int32) {
	var aNew, mutex uintptr
	var i Tu32
	var nByte Tu64
	var rc int32
	rc = SQLITE_OK
	rc = Xsqlite3_initialize(tls)
	if rc != 0 {
		return rc
	} else {
		mutex = _sqlite3MutexAlloc(tls, int32(SQLITE_MUTEX_STATIC_MAIN))
		Xsqlite3_mutex_enter(tls, mutex)
		i = uint32(0)
		for {
			if !(i < _sqlite3Autoext.FnExt) {
				break
			}
			if *(*uintptr)(unsafe.Pointer(_sqlite3Autoext.FaExt + uintptr(i)*8)) == __ccgo_fp_xInit {
				break
			}
			goto _1
		_1:
			;
			i = i + 1
		}
		if i == _sqlite3Autoext.FnExt {
			nByte = uint64(_sqlite3Autoext.FnExt+uint32(1)) * 8
			aNew = Xsqlite3_realloc64(tls, _sqlite3Autoext.FaExt, nByte)
			if aNew == 0 {
				rc = int32(SQLITE_NOMEM)
			} else {
				_sqlite3Autoext.FaExt = aNew
				*(*uintptr)(unsafe.Pointer(_sqlite3Autoext.FaExt + uintptr(_sqlite3Autoext.FnExt)*8)) = __ccgo_fp_xInit
				_sqlite3Autoext.FnExt = _sqlite3Autoext.FnExt + 1
			}
		}
		Xsqlite3_mutex_leave(tls, mutex)
		return rc
	}
	return r
}

func Xsqlite3_limit(tls *libc.TLS, db uintptr, limitId int32, newLimit int32) (r int32) {
	var oldLimit int32
	if limitId < 0 || limitId >= int32(15) {
		return -int32(1)
	}
	Xsqlite3_mutex_enter(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	oldLimit = *(*int32)(unsafe.Pointer(db + 136 + uintptr(limitId)*4))
	if newLimit >= 0 {
		if newLimit > _aHardLimit[limitId] {
			newLimit = _aHardLimit[limitId]
		} else {
			if newLimit < 30 && limitId == SQLITE_LIMIT_LENGTH {
				newLimit = int32(SQLITE_MIN_LENGTH)
			}
		}
		*(*int32)(unsafe.Pointer(db + 136 + uintptr(limitId)*4)) = newLimit
	}
	Xsqlite3_mutex_leave(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	return oldLimit
}

func _fts5ExprCheckPoslists(tls *libc.TLS, pNode uintptr, iRowid Ti64) (r int32) {
	var bRet, i, i1 int32
	(*TFts5ExprNode)(unsafe.Pointer(pNode)).FiRowid = iRowid
	(*TFts5ExprNode)(unsafe.Pointer(pNode)).FbEof = 0
	switch (*TFts5ExprNode)(unsafe.Pointer(pNode)).FeType {
	case 0:
		fallthrough
	case int32(FTS5_TERM):
		fallthrough
	case int32(FTS5_STRING):
		return libc.BoolInt32((*TFts5ExprPhrase)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer((*TFts5ExprNode)(unsafe.Pointer(pNode)).FpNear + 24)))).Fposlist.Fn > 0)
	case int32(FTS5_AND):
		i = 0
		for {
			if !(i < (*TFts5ExprNode)(unsafe.Pointer(pNode)).FnChild) {
				break
			}
			if _fts5ExprCheckPoslists(tls, *(*uintptr)(unsafe.Pointer(pNode + 48 + uintptr(i)*8)), iRowid) == 0 {
				_fts5ExprClearPoslists(tls, pNode)
				return 0
			}
			goto _1
		_1:
			;
			i = i + 1
		}
	case int32(FTS5_OR):
		bRet = 0
		i1 = 0
		for {
			if !(i1 < (*TFts5ExprNode)(unsafe.Pointer(pNode)).FnChild) {
				break
			}
			if _fts5ExprCheckPoslists(tls, *(*uintptr)(unsafe.Pointer(pNode + 48 + uintptr(i1)*8)), iRowid) != 0 {
				bRet = int32(1)
			}
			goto _2
		_2:
			;
			i1 = i1 + 1
		}
		return bRet
	default:
		if 0 == _fts5ExprCheckPoslists(tls, *(*uintptr)(unsafe.Pointer(pNode + 48)), iRowid) || 0 != _fts5ExprCheckPoslists(tls, *(*uintptr)(unsafe.Pointer(pNode + 48 + 1*8)), iRowid) {
			_fts5ExprClearPoslists(tls, pNode)
			return 0
		}
		break
	}
	return int32(1)
}

func _fts5ExprClearPoslists(tls *libc.TLS, pNode uintptr) {
	var i int32
	if (*TFts5ExprNode)(unsafe.Pointer(pNode)).FeType == 4 || (*TFts5ExprNode)(unsafe.Pointer(pNode)).FeType == 9 {
		(*TFts5ExprPhrase)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer((*TFts5ExprNode)(unsafe.Pointer(pNode)).FpNear + 24)))).Fposlist.Fn = 0
	} else {
		i = 0
		for {
			if !(i < (*TFts5ExprNode)(unsafe.Pointer(pNode)).FnChild) {
				break
			}
			_fts5ExprClearPoslists(tls, *(*uintptr)(unsafe.Pointer(pNode + 48 + uintptr(i)*8)))
			goto _1
		_1:
			;
			i = i + 1
		}
	}
}

func _fts5VocabInstanceNext(tls *libc.TLS, pCsr uintptr) (r int32) {
	var eDetail, rc int32
	var pIter, po, pp uintptr
	eDetail = (*TFts5Config)(unsafe.Pointer((*TFts5Table)(unsafe.Pointer((*TFts5VocabCursor)(unsafe.Pointer(pCsr)).FpFts5)).FpConfig)).FeDetail
	rc = SQLITE_OK
	pIter = (*TFts5VocabCursor)(unsafe.Pointer(pCsr)).FpIter
	pp = pCsr + 112
	po = pCsr + 120
	for eDetail == 1 || _sqlite3Fts5PoslistNext64(tls, (*TFts5IndexIter)(unsafe.Pointer(pIter)).FpData, (*TFts5IndexIter)(unsafe.Pointer(pIter)).FnData, unsafe.Pointer(po), unsafe.Pointer(pp)) != 0 {
		(*TFts5VocabCursor)(unsafe.Pointer(pCsr)).FiInstPos = 0
		(*TFts5VocabCursor)(unsafe.Pointer(pCsr)).FiInstOff = 0
		rc = _sqlite3Fts5IterNextScan(tls, (*TFts5VocabCursor)(unsafe.Pointer(pCsr)).FpIter)
		if rc == SQLITE_OK {
			rc = _fts5VocabInstanceNewTerm(tls, pCsr)
			if (*TFts5VocabCursor)(unsafe.Pointer(pCsr)).FbEof != 0 || eDetail == 1 {
				break
			}
		}
		if rc != 0 {
			(*TFts5VocabCursor)(unsafe.Pointer(pCsr)).FbEof = int32(1)
			break
		}
	}
	return rc
}

func _gatherSelectWindows(tls *libc.TLS, p uintptr) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var _ TWalker
	(*(*TWalker)(unsafe.Pointer(bp))).FxExprCallback = __ccgo_fp(_gatherSelectWindowsCallback)
	(*(*TWalker)(unsafe.Pointer(bp))).FxSelectCallback = __ccgo_fp(_gatherSelectWindowsSelectCallback)
	(*(*TWalker)(unsafe.Pointer(bp))).FxSelectCallback2 = uintptr(0)
	(*(*TWalker)(unsafe.Pointer(bp))).FpParse = uintptr(0)
	*(*uintptr)(unsafe.Add(unsafe.Pointer(&(*(*TWalker)(unsafe.Pointer(bp))).Fu), 0)) = p
	_sqlite3WalkSelect(tls, bp, p)
}

func _gatherSelectWindowsSelectCallback(tls *libc.TLS, pWalker uintptr, p uintptr) (r int32) {
	var v1 int32
	if p == *(*uintptr)(unsafe.Pointer(pWalker + 40)) {
		v1 = WRC_Continue
	} else {
		v1 = int32(WRC_Prune)
	}
	return v1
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

func _rtreeRelease(tls *libc.TLS, pRtree uintptr) {
	var i int32
	var pNext uintptr
	(*TRtree)(unsafe.Pointer(pRtree)).FnBusy = (*TRtree)(unsafe.Pointer(pRtree)).FnBusy - 1
	if (*TRtree)(unsafe.Pointer(pRtree)).FnBusy == 0 {
		(*TRtree)(unsafe.Pointer(pRtree)).FinWrTrans = uint8(0)
		_nodeBlobReset(tls, pRtree)
		if (*TRtree)(unsafe.Pointer(pRtree)).FnNodeRef != 0 {
			i = 0
			for {
				if !(i < 97) {
					break
				}
				for *(*uintptr)(unsafe.Pointer(pRtree + 200 + uintptr(i)*8)) != 0 {
					pNext = (*TRtreeNode)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pRtree + 200 + uintptr(i)*8)))).FpNext
					Xsqlite3_free(tls, *(*uintptr)(unsafe.Pointer(pRtree + 200 + uintptr(i)*8)))
					*(*uintptr)(unsafe.Pointer(pRtree + 200 + uintptr(i)*8)) = pNext
				}
				goto _1
			_1:
				;
				i = i + 1
			}
		}
		Xsqlite3_finalize(tls, (*TRtree)(unsafe.Pointer(pRtree)).FpWriteNode)
		Xsqlite3_finalize(tls, (*TRtree)(unsafe.Pointer(pRtree)).FpDeleteNode)
		Xsqlite3_finalize(tls, (*TRtree)(unsafe.Pointer(pRtree)).FpReadRowid)
		Xsqlite3_finalize(tls, (*TRtree)(unsafe.Pointer(pRtree)).FpWriteRowid)
		Xsqlite3_finalize(tls, (*TRtree)(unsafe.Pointer(pRtree)).FpDeleteRowid)
		Xsqlite3_finalize(tls, (*TRtree)(unsafe.Pointer(pRtree)).FpReadParent)
		Xsqlite3_finalize(tls, (*TRtree)(unsafe.Pointer(pRtree)).FpWriteParent)
		Xsqlite3_finalize(tls, (*TRtree)(unsafe.Pointer(pRtree)).FpDeleteParent)
		Xsqlite3_finalize(tls, (*TRtree)(unsafe.Pointer(pRtree)).FpWriteAux)
		Xsqlite3_free(tls, (*TRtree)(unsafe.Pointer(pRtree)).FzReadAuxSql)
		Xsqlite3_free(tls, pRtree)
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

func _searchWith(tls *libc.TLS, pWith uintptr, pItem uintptr, ppContext unsafe.Pointer) (r uintptr) {
	var i int32
	var p, zName uintptr
	zName = (*TSrcItem)(unsafe.Pointer(pItem)).FzName
	p = pWith
	for {
		if !(p != 0) {
			break
		}
		i = 0
		for {
			if !(i < (*TWith)(unsafe.Pointer(p)).FnCte) {
				break
			}
			if _sqlite3StrICmp(tls, zName, (*(*TCte)(unsafe.Pointer(p + 16 + uintptr(i)*48))).FzName) == 0 {
				*(*uintptr)(ppContext) = p
				return p + 16 + uintptr(i)*48
			}
			goto _2
		_2:
			;
			i = i + 1
		}
		if (*TWith)(unsafe.Pointer(p)).FbView != 0 {
			break
		}
		goto _1
	_1:
		;
		p = (*TWith)(unsafe.Pointer(p)).FpOuter
	}
	return uintptr(0)
}

func _selectRefLeave(tls *libc.TLS, pWalker uintptr, pSelect uintptr) {
	var p, pSrc uintptr
	p = *(*uintptr)(unsafe.Pointer(pWalker + 40))
	pSrc = (*TSelect)(unsafe.Pointer(pSelect)).FpSrc
	if (*TRefSrcList)(unsafe.Pointer(p)).FnExclude != 0 {
		*(*Ti64)(unsafe.Pointer(p + 16)) -= int64((*TSrcList)(unsafe.Pointer(pSrc)).FnSrc)
	}
}

func _sqlite3FixInit(tls *libc.TLS, pFix uintptr, pParse uintptr, iDb int32, zType uintptr, pName uintptr) {
	var db uintptr
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	(*TDbFixer)(unsafe.Pointer(pFix)).FpParse = pParse
	(*TDbFixer)(unsafe.Pointer(pFix)).FzDb = (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb)*32))).FzDbSName
	(*TDbFixer)(unsafe.Pointer(pFix)).FpSchema = (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb)*32))).FpSchema
	(*TDbFixer)(unsafe.Pointer(pFix)).FzType = zType
	(*TDbFixer)(unsafe.Pointer(pFix)).FpName = pName
	(*TDbFixer)(unsafe.Pointer(pFix)).FbTemp = libc.BoolUint8(iDb == int32(1))
	(*TDbFixer)(unsafe.Pointer(pFix)).Fw.FpParse = pParse
	(*TDbFixer)(unsafe.Pointer(pFix)).Fw.FxExprCallback = __ccgo_fp(_fixExprCb)
	(*TDbFixer)(unsafe.Pointer(pFix)).Fw.FxSelectCallback = __ccgo_fp(_fixSelectCb)
	(*TDbFixer)(unsafe.Pointer(pFix)).Fw.FxSelectCallback2 = __ccgo_fp(_sqlite3WalkWinDefnDummyCallback)
	(*TDbFixer)(unsafe.Pointer(pFix)).Fw.FwalkerDepth = 0
	(*TDbFixer)(unsafe.Pointer(pFix)).Fw.FeCode = uint16(0)
	*(*uintptr)(unsafe.Pointer(pFix + 8 + 40)) = pFix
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

func _sqlite3ResolveSelectNames(tls *libc.TLS, pParse uintptr, p uintptr, pOuterNC uintptr) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var _ TWalker
	(*(*TWalker)(unsafe.Pointer(bp))).FxExprCallback = __ccgo_fp(callback_resolveExprStep())
	(*(*TWalker)(unsafe.Pointer(bp))).FxSelectCallback = __ccgo_fp(callback_resolveSelectStep())
	(*(*TWalker)(unsafe.Pointer(bp))).FxSelectCallback2 = uintptr(0)
	(*(*TWalker)(unsafe.Pointer(bp))).FpParse = pParse
	*(*uintptr)(unsafe.Add(unsafe.Pointer(&(*(*TWalker)(unsafe.Pointer(bp))).Fu), 0)) = pOuterNC
	_sqlite3WalkSelect(tls, bp, p)
}

func _sqlite3SelectAddTypeInfo(tls *libc.TLS, pParse uintptr, pSelect uintptr) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var _ TWalker
	(*(*TWalker)(unsafe.Pointer(bp))).FxSelectCallback = __ccgo_fp(callback_sqlite3SelectWalkNoop())
	(*(*TWalker)(unsafe.Pointer(bp))).FxSelectCallback2 = __ccgo_fp(_selectAddSubqueryTypeInfo)
	(*(*TWalker)(unsafe.Pointer(bp))).FxExprCallback = __ccgo_fp(callback_sqlite3ExprWalkNoop())
	(*(*TWalker)(unsafe.Pointer(bp))).FpParse = pParse
	_sqlite3WalkSelect(tls, bp, pSelect)
}

func _sqlite3TransferBindings(tls *libc.TLS, pFromStmt uintptr, pToStmt uintptr) (r int32) {
	var i int32
	var pFrom, pTo uintptr
	pFrom = pFromStmt
	pTo = pToStmt
	Xsqlite3_mutex_enter(tls, (*Tsqlite3)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(pTo)).Fdb)).Fmutex)
	i = 0
	for {
		if !(i < int32((*TVdbe)(unsafe.Pointer(pFrom)).FnVar)) {
			break
		}
		_sqlite3VdbeMemMove(tls, (*TVdbe)(unsafe.Pointer(pTo)).FaVar+uintptr(i)*56, (*TVdbe)(unsafe.Pointer(pFrom)).FaVar+uintptr(i)*56)
		goto _1
	_1:
		;
		i = i + 1
	}
	Xsqlite3_mutex_leave(tls, (*Tsqlite3)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(pTo)).Fdb)).Fmutex)
	return SQLITE_OK
}

func _sqlite3WalSavepoint(tls *libc.TLS, pWal uintptr, aWalData uintptr) {
	*(*Tu32)(unsafe.Pointer(aWalData)) = (*TWal)(unsafe.Pointer(pWal)).Fhdr.FmxFrame
	*(*Tu32)(unsafe.Pointer(aWalData + 1*4)) = *(*Tu32)(unsafe.Pointer(pWal + 72 + 24))
	*(*Tu32)(unsafe.Pointer(aWalData + 2*4)) = *(*Tu32)(unsafe.Pointer(pWal + 72 + 24 + 1*4))
	*(*Tu32)(unsafe.Pointer(aWalData + 3*4)) = (*TWal)(unsafe.Pointer(pWal)).FnCkpt
}

func _sqlite3WindowLink(tls *libc.TLS, pSel uintptr, pWin uintptr) {
	if pSel != 0 {
		if uintptr(0) == (*TSelect)(unsafe.Pointer(pSel)).FpWin || 0 == _sqlite3WindowCompare(tls, uintptr(0), (*TSelect)(unsafe.Pointer(pSel)).FpWin, pWin, 0) {
			(*TWindow)(unsafe.Pointer(pWin)).FpNextWin = (*TSelect)(unsafe.Pointer(pSel)).FpWin
			if (*TSelect)(unsafe.Pointer(pSel)).FpWin != 0 {
				(*TWindow)(unsafe.Pointer((*TSelect)(unsafe.Pointer(pSel)).FpWin)).FppThis = pWin + 64
			}
			(*TSelect)(unsafe.Pointer(pSel)).FpWin = pWin
			(*TWindow)(unsafe.Pointer(pWin)).FppThis = pSel + 104
		} else {
			if _sqlite3ExprListCompare(tls, (*TWindow)(unsafe.Pointer(pWin)).FpPartition, (*TWindow)(unsafe.Pointer((*TSelect)(unsafe.Pointer(pSel)).FpWin)).FpPartition, -int32(1)) != 0 {
				*(*Tu32)(unsafe.Pointer(pSel + 4)) |= uint32(SF_MultiPart)
			}
		}
	}
}

func _sqlite3WindowListDup(tls *libc.TLS, db uintptr, p uintptr) (r uintptr) {
	var pRet, pWin uintptr
	var pp unsafe.Pointer
	pRet = uintptr(0)
	pp = unsafe.Pointer(&pRet)
	pWin = p
	for {
		if !(pWin != 0) {
			break
		}
		*(*uintptr)(pp) = _sqlite3WindowDup(tls, db, uintptr(0), pWin)
		if *(*uintptr)(pp) == 0 {
			break
		}
		pp = unsafe.Pointer(*(*uintptr)(pp) + 64)
		goto _1
	_1:
		;
		pWin = (*TWindow)(unsafe.Pointer(pWin)).FpNextWin
	}
	return pRet
}

func _unmapColumnIdlistNames(tls *libc.TLS, pParse uintptr, pIdList uintptr) {
	var ii int32
	ii = 0
	for {
		if !(ii < (*TIdList)(unsafe.Pointer(pIdList)).FnId) {
			break
		}
		_sqlite3RenameTokenRemap(tls, pParse, uintptr(0), (*(*TIdList_item)(unsafe.Pointer(pIdList + 8 + uintptr(ii)*8))).FzName)
		goto _1
	_1:
		;
		ii = ii + 1
	}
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

type TFts5DlidxLvl = struct {
	FpData     uintptr
	FiOff      int32
	FbEof      int32
	FiFirstOff int32
	FiLeafPgno int32
	FiRowid    Ti64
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

type TFts5VocabCursor = struct {
	Fbase     Tsqlite3_vtab_cursor
	FpStmt    uintptr
	FpFts5    uintptr
	FbEof     int32
	FpIter    uintptr
	FpStruct  uintptr
	FnLeTerm  int32
	FzLeTerm  uintptr
	FcolUsed  int32
	FiCol     int32
	FaCnt     uintptr
	FaDoc     uintptr
	Frowid    Ti64
	Fterm     TFts5Buffer
	FiInstPos Ti64
	FiInstOff int32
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

type TPagerSavepoint = struct {
	FiOffset            Ti64
	FiHdrOffset         Ti64
	FpInSavepoint       uintptr
	FnOrig              TPgno
	FiSubRec            TPgno
	FbTruncateOnRelease int32
	FaWalData           [4]Tu32
}

type TPragmaVtabCursor = struct {
	Fbase    Tsqlite3_vtab_cursor
	FpPragma uintptr
	FiRowid  Tsqlite_int64
	FazArg   [2]uintptr
}

type TRefSrcList = struct {
	Fdb        uintptr
	FpRef      uintptr
	FnExclude  Ti64
	FaiExclude uintptr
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

func _sqlite3BtreeSetMmapLimit(tls *libc.TLS, p uintptr, szMmap Tsqlite3_int64) (r int32) {
	var pBt uintptr
	pBt = (*TBtree)(unsafe.Pointer(p)).FpBt
	_sqlite3BtreeEnter(tls, p)
	_sqlite3PagerSetMmapLimit(tls, (*TBtShared)(unsafe.Pointer(pBt)).FpPager, szMmap)
	_sqlite3BtreeLeave(tls, p)
	return SQLITE_OK
}

func _isAllZero(tls *libc.TLS, z uintptr, n int32) (r int32) {
	var i int32
	i = 0
	for {
		if !(i < n) {
			break
		}
		if *(*int8)(unsafe.Pointer(z + uintptr(i))) != 0 {
			return 0
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	return int32(1)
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
