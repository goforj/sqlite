//go:build linux && amd64

// Code generated from modernc.org/sqlite v1.63.0. DO NOT EDIT.
package sqlpart11

import (
	libc "modernc.org/libc"
	unsafe "unsafe"
)

var _ unsafe.Pointer

func callbackXsqlite3_collation_needed() func(tls *libc.TLS, db uintptr, pCollNeededArg uintptr, __ccgo_fp_xCollNeeded uintptr) (r int32) {
	return Xsqlite3_collation_needed
}
func callbackXsqlite3_commit_hook() func(tls *libc.TLS, db uintptr, __ccgo_fp_xCallback uintptr, pArg uintptr) (r uintptr) {
	return Xsqlite3_commit_hook
}
func callbackXsqlite3_get_auxdata() func(tls *libc.TLS, pCtx uintptr, iArg int32) (r uintptr) {
	return Xsqlite3_get_auxdata
}
func callbackXsqlite3_keyword_count() func(tls *libc.TLS) (r int32)   { return Xsqlite3_keyword_count }
func callbackXsqlite3_result_null() func(tls *libc.TLS, pCtx uintptr) { return Xsqlite3_result_null }
func callbackXsqlite3_result_pointer() func(tls *libc.TLS, pCtx uintptr, pPtr uintptr, zPType uintptr, __ccgo_fp_xDestructor uintptr) {
	return Xsqlite3_result_pointer
}
func callbackXsqlite3_str_reset() func(tls *libc.TLS, p uintptr) { return Xsqlite3_str_reset }
func callback_sqlite3VdbeValueListFree() func(tls *libc.TLS, pToDelete uintptr) {
	return _sqlite3VdbeValueListFree
}
func callbackXsqlite3_stmt_explain() func(tls *libc.TLS, pStmt uintptr, eMode int32) (r int32) {
	return Xsqlite3_stmt_explain
}
func callbackXsqlite3_set_clientdata() func(tls *libc.TLS, db uintptr, zName uintptr, pData uintptr, __ccgo_fp_xDestructor uintptr) (r int32) {
	return Xsqlite3_set_clientdata
}
func callbackXsqlite3_bind_pointer() func(tls *libc.TLS, pStmt uintptr, i int32, pPtr uintptr, zPTtype uintptr, __ccgo_fp_xDestructor uintptr) (r int32) {
	return Xsqlite3_bind_pointer
}
func callbackXsqlite3_value_frombind() func(tls *libc.TLS, pVal uintptr) (r int32) {
	return Xsqlite3_value_frombind
}
func callbackXsqlite3_clear_bindings() func(tls *libc.TLS, pStmt uintptr) (r int32) {
	return Xsqlite3_clear_bindings
}
func callbackXsqlite3_stmt_readonly() func(tls *libc.TLS, pStmt uintptr) (r int32) {
	return Xsqlite3_stmt_readonly
}
func callbackXsqlite3_set_auxdata() func(tls *libc.TLS, pCtx uintptr, iArg int32, pAux uintptr, __ccgo_fp_xDelete uintptr) {
	return Xsqlite3_set_auxdata
}
func callbackXsqlite3_trace_v2() func(tls *libc.TLS, db uintptr, mTrace uint32, __ccgo_fp_xTrace uintptr, pArg uintptr) (r int32) {
	return Xsqlite3_trace_v2
}
func callbackXsqlite3_vsnprintf() func(tls *libc.TLS, n int32, zBuf uintptr, zFormat uintptr, ap Tva_list) (r uintptr) {
	return Xsqlite3_vsnprintf
}

//go:linkname Xsqlite3_mutex_enter goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_mutex_enter
func Xsqlite3_mutex_enter(tls *libc.TLS, p uintptr)

//go:linkname Xsqlite3_mutex_leave goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_mutex_leave
func Xsqlite3_mutex_leave(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3VdbeMemSetNull goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeMemSetNull
func _sqlite3VdbeMemSetNull(tls *libc.TLS, pMem uintptr)

//go:linkname _sqlite3VdbeMemRelease goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeMemRelease
func _sqlite3VdbeMemRelease(tls *libc.TLS, p uintptr)

//go:linkname _vdbeMemClear goforj.dev/sqlite/internal/engine/sqlbase._vdbeMemClear
func _vdbeMemClear(tls *libc.TLS, p uintptr)

//go:linkname __ccgo_ts goforj.dev/sqlite/internal/engine/sqlbase.__ccgo_ts
var __ccgo_ts uintptr

//go:linkname _sqlite3_str_reset__ccgo_gp goforj.dev/sqlite/internal/engine/sqlbase._sqlite3_str_reset__ccgo_gp
func _sqlite3_str_reset__ccgo_gp(tls *libc.TLS, p unsafe.Pointer)

//go:linkname Xsqlite3_aggregate_context goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_aggregate_context
func Xsqlite3_aggregate_context(tls *libc.TLS, p uintptr, nByte int32) (r uintptr)

//go:linkname _fts5VocabInitVtab goforj.dev/sqlite/internal/engine/sqlpart4._fts5VocabInitVtab
func _fts5VocabInitVtab(tls *libc.TLS, db uintptr, pAux uintptr, argc int32, argv uintptr, ppVTab uintptr, pzErr uintptr) (r int32)

//go:linkname _geopolyFuncParam goforj.dev/sqlite/internal/engine/sqlpart6._geopolyFuncParam
func _geopolyFuncParam(tls *libc.TLS, pCtx uintptr, pVal uintptr, pRc unsafe.Pointer) (r uintptr)

//go:linkname _sqlite3VdbeMemSetDouble goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeMemSetDouble
func _sqlite3VdbeMemSetDouble(tls *libc.TLS, pMem uintptr, val float64)

//go:linkname Xsqlite3_free goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_free
func Xsqlite3_free(tls *libc.TLS, p uintptr)

//go:linkname _setResultStrOrError goforj.dev/sqlite/internal/engine/sqlpart3._setResultStrOrError
func _setResultStrOrError(tls *libc.TLS, pCtx uintptr, z uintptr, n int32, enc Tu8, __ccgo_fp_xDel uintptr)

//go:linkname _sqlite3VdbeAddOp3 goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3VdbeAddOp3
func _sqlite3VdbeAddOp3(tls *libc.TLS, p uintptr, op int32, p1 int32, p2 int32, p3 int32) (r int32)

//go:linkname _jsonParseReset goforj.dev/sqlite/internal/engine/sqlpart3._jsonParseReset
func _jsonParseReset(tls *libc.TLS, pParse unsafe.Pointer)

//go:linkname _jsonStringReset goforj.dev/sqlite/internal/engine/sqlpart6._jsonStringReset
func _jsonStringReset(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3DbFree__ccgo_gp goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbFree__ccgo_gp
func _sqlite3DbFree__ccgo_gp(tls *libc.TLS, db unsafe.Pointer, p uintptr)

//go:linkname Xsqlite3_result_value goforj.dev/sqlite/internal/engine/sqlpart3.Xsqlite3_result_value
func Xsqlite3_result_value(tls *libc.TLS, pCtx uintptr, pValue uintptr)

//go:linkname _moveToRoot goforj.dev/sqlite/internal/engine/sqlpart2._moveToRoot
func _moveToRoot(tls *libc.TLS, pCur uintptr) (r int32)

//go:linkname _moveToLeftmost goforj.dev/sqlite/internal/engine/sqlpart2._moveToLeftmost
func _moveToLeftmost(tls *libc.TLS, pCur uintptr) (r int32)

//go:linkname _a goforj.dev/sqlite/internal/engine/sqlbase._a
var _a [8]TLogEst

//go:linkname Xsqlite3_initialize goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_initialize
func Xsqlite3_initialize(tls *libc.TLS) (r int32)

//go:linkname _sqlite3Malloc goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Malloc
func _sqlite3Malloc(tls *libc.TLS, n Tu64) (r uintptr)

//go:linkname _sqlite3ExprSkipCollate goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3ExprSkipCollate
func _sqlite3ExprSkipCollate(tls *libc.TLS, pExpr uintptr) (r uintptr)

//go:linkname _sqlite3DbMallocZero goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbMallocZero
func _sqlite3DbMallocZero(tls *libc.TLS, db uintptr, n Tu64) (r uintptr)

//go:linkname _sqlite3KeyInfoOfIndex goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3KeyInfoOfIndex
func _sqlite3KeyInfoOfIndex(tls *libc.TLS, pParse uintptr, pIdx uintptr) (r uintptr)

//go:linkname _sqlite3DbFreeNN goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbFreeNN
func _sqlite3DbFreeNN(tls *libc.TLS, db unsafe.Pointer, p uintptr)

//go:linkname _sqlite3ValueNew goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3ValueNew
func _sqlite3ValueNew(tls *libc.TLS, db uintptr) (r uintptr)

//go:linkname _sqlite3VdbeReprepareOnBind goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3VdbeReprepareOnBind
func _sqlite3VdbeReprepareOnBind(tls *libc.TLS, v uintptr, iVar int32, bSmallint int32)

//go:linkname _sqlite3VdbeMemCopy goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3VdbeMemCopy
func _sqlite3VdbeMemCopy(tls *libc.TLS, pTo uintptr, pFrom uintptr) (r int32)

//go:linkname _applyAffinity goforj.dev/sqlite/internal/engine/sqlpart3._applyAffinity
func _applyAffinity(tls *libc.TLS, pRec uintptr, affinity int8, enc Tu8)

//go:linkname _sqlite3AffinityType goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3AffinityType
func _sqlite3AffinityType(tls *libc.TLS, zIn uintptr, pCol uintptr) (r int8)

//go:linkname _sqlite3VdbeMemExpandBlob goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeMemExpandBlob
func _sqlite3VdbeMemExpandBlob(tls *libc.TLS, pMem uintptr) (r int32)

//go:linkname _sqlite3VdbeMemCast goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3VdbeMemCast
func _sqlite3VdbeMemCast(tls *libc.TLS, pMem uintptr, aff Tu8, encoding Tu8) (r int32)

//go:linkname _sqlite3VdbeMemSetInt64 goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeMemSetInt64
func _sqlite3VdbeMemSetInt64(tls *libc.TLS, pMem uintptr, val Ti64)

//go:linkname _sqlite3DecOrHexToI64 goforj.dev/sqlite/internal/engine/sqlpart1._sqlite3DecOrHexToI64
func _sqlite3DecOrHexToI64(tls *libc.TLS, z uintptr, pOut uintptr) (r int32)

//go:linkname _sqlite3MPrintf goforj.dev/sqlite/internal/engine/sqlbase._sqlite3MPrintf
func _sqlite3MPrintf(tls *libc.TLS, db uintptr, zFormat uintptr, va uintptr) (r uintptr)

//go:linkname _sqlite3ValueSetStr goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3ValueSetStr
func _sqlite3ValueSetStr(tls *libc.TLS, v uintptr, n int32, z uintptr, enc Tu8, __ccgo_fp_xDel uintptr)

//go:linkname _sqlite3CtypeMap goforj.dev/sqlite/internal/engine/sqlbase._sqlite3CtypeMap
var _sqlite3CtypeMap [256]uint8

//go:linkname _sqlite3Fp10Convert2 goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Fp10Convert2
func _sqlite3Fp10Convert2(tls *libc.TLS, d Tu64, p int32) (r float64)

//go:linkname _sqlite3VdbeChangeEncoding goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeChangeEncoding
func _sqlite3VdbeChangeEncoding(tls *libc.TLS, pMem uintptr, desiredEnc int32) (r int32)

//go:linkname _sqlite3VdbeMemNumerify goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3VdbeMemNumerify
func _sqlite3VdbeMemNumerify(tls *libc.TLS, pMem uintptr) (r int32)

//go:linkname _sqlite3VdbeMemSetStr goforj.dev/sqlite/internal/engine/sqlpart1._sqlite3VdbeMemSetStr
func _sqlite3VdbeMemSetStr(tls *libc.TLS, pMem uintptr, z uintptr, n Ti64, enc Tu8, __ccgo_fp_xDel uintptr) (r int32)

//go:linkname _sqlite3HexToBlob goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3HexToBlob
func _sqlite3HexToBlob(tls *libc.TLS, db uintptr, z uintptr, n int32) (r uintptr)

//go:linkname _sqlite3FindFunction goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3FindFunction
func _sqlite3FindFunction(tls *libc.TLS, db uintptr, zName uintptr, nArg int32, enc Tu8, createFlag Tu8) (r uintptr)

//go:linkname _sqlite3VMPrintf goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VMPrintf
func _sqlite3VMPrintf(tls *libc.TLS, db uintptr, zFormat uintptr, ap Tva_list) (r uintptr)

//go:linkname _sqlite3ValueText goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ValueText
func _sqlite3ValueText(tls *libc.TLS, pVal uintptr, enc Tu8) (r uintptr)

//go:linkname _sqlite3VdbeMemTooBig goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3VdbeMemTooBig
func _sqlite3VdbeMemTooBig(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _sqlite3ValueFree goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ValueFree
func _sqlite3ValueFree(tls *libc.TLS, v uintptr)

//go:linkname _sqlite3OomFault goforj.dev/sqlite/internal/engine/sqlbase._sqlite3OomFault
func _sqlite3OomFault(tls *libc.TLS, db uintptr) (r uintptr)

//go:linkname _sqlite3VdbeGetOp goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeGetOp
func _sqlite3VdbeGetOp(tls *libc.TLS, p uintptr, addr int32) (r uintptr)

//go:linkname _sqlite3CodeVerifySchema goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3CodeVerifySchema
func _sqlite3CodeVerifySchema(tls *libc.TLS, pParse uintptr, iDb int32)

//go:linkname _sqlite3BeginWriteOperation goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3BeginWriteOperation
func _sqlite3BeginWriteOperation(tls *libc.TLS, pParse uintptr, setStatement int32, iDb int32)

//go:linkname _sqlite3VdbeMemRealify goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3VdbeMemRealify
func _sqlite3VdbeMemRealify(tls *libc.TLS, pMem uintptr) (r int32)

//go:linkname _sqlite3VdbeIntValue goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeIntValue
func _sqlite3VdbeIntValue(tls *libc.TLS, pMem uintptr) (r Ti64)

//go:linkname _aSpecial goforj.dev/sqlite/internal/engine/sqlbase._aSpecial
var _aSpecial [32]int8

//go:linkname _jsonStringGrow goforj.dev/sqlite/internal/engine/sqlpart6._jsonStringGrow
func _jsonStringGrow(tls *libc.TLS, p uintptr, N Tu32) (r int32)

//go:linkname _sqlite3StrAccumInit goforj.dev/sqlite/internal/engine/sqlbase._sqlite3StrAccumInit
func _sqlite3StrAccumInit(tls *libc.TLS, p unsafe.Pointer, db uintptr, zBase uintptr, n int32, mx int32)

//go:linkname Xsqlite3_str_vappendf goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_str_vappendf
func Xsqlite3_str_vappendf(tls *libc.TLS, pAccum uintptr, fmt uintptr, ap Tva_list)

//go:linkname _aType goforj.dev/sqlite/internal/engine/sqlbase._aType
var _aType [64]Tu8

//go:linkname _sqlite3ValueBytes goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ValueBytes
func _sqlite3ValueBytes(tls *libc.TLS, pVal uintptr, enc Tu8) (r int32)

//go:linkname Xsqlite3_context_db_handle goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_context_db_handle
func Xsqlite3_context_db_handle(tls *libc.TLS, p uintptr) (r uintptr)

//go:linkname _sqlite3DbMallocRaw goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbMallocRaw
func _sqlite3DbMallocRaw(tls *libc.TLS, db uintptr, n Tu64) (r uintptr)

//go:linkname _jsonParseFree goforj.dev/sqlite/internal/engine/sqlpart3._jsonParseFree
func _jsonParseFree(tls *libc.TLS, pParse uintptr)

//go:linkname Xsqlite3_value_blob goforj.dev/sqlite/internal/engine/sqlpart8.Xsqlite3_value_blob
func Xsqlite3_value_blob(tls *libc.TLS, pVal uintptr) (r uintptr)

//go:linkname _jsonIsOk goforj.dev/sqlite/internal/engine/sqlbase._jsonIsOk
var _jsonIsOk [256]int8

//go:linkname _sqlite3Utf8Trans1 goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Utf8Trans1
var _sqlite3Utf8Trans1 [64]uint8

//go:linkname _jsonBlobExpand goforj.dev/sqlite/internal/engine/sqlpart3._jsonBlobExpand
func _jsonBlobExpand(tls *libc.TLS, pParse uintptr, N Tu64) (r int32)

//go:linkname _jsonBlobAppendNode goforj.dev/sqlite/internal/engine/sqlpart3._jsonBlobAppendNode
func _jsonBlobAppendNode(tls *libc.TLS, pParse uintptr, eType Tu8, szPayload Tu64, aPayload uintptr)

//go:linkname _jsonIsSpace goforj.dev/sqlite/internal/engine/sqlbase._jsonIsSpace
var _jsonIsSpace [256]int8

//go:linkname _jsonSpaces goforj.dev/sqlite/internal/engine/sqlbase._jsonSpaces
var _jsonSpaces [5]int8

//go:linkname Xsqlite3_strnicmp goforj.dev/sqlite/internal/engine/sqlpart8.Xsqlite3_strnicmp
func Xsqlite3_strnicmp(tls *libc.TLS, zLeft uintptr, zRight uintptr, N int32) (r int32)

//go:linkname _aNanInfName goforj.dev/sqlite/internal/engine/sqlbase._aNanInfName
var _aNanInfName [5]TNanInfName

//go:linkname Xsqlite3_result_error goforj.dev/sqlite/internal/engine/sqlpart2.Xsqlite3_result_error
func Xsqlite3_result_error(tls *libc.TLS, pCtx uintptr, z uintptr, n int32)

//go:linkname Xsqlite3_result_error_nomem goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_result_error_nomem
func Xsqlite3_result_error_nomem(tls *libc.TLS, pCtx uintptr)

//go:linkname _aType1 goforj.dev/sqlite/internal/engine/sqlbase._aType1
var _aType1 [8]Tu8

//go:linkname Xsqlite3_strglob goforj.dev/sqlite/internal/engine/sqlpart8.Xsqlite3_strglob
func Xsqlite3_strglob(tls *libc.TLS, zGlobPattern uintptr, zString uintptr) (r int32)

//go:linkname _emptyObject goforj.dev/sqlite/internal/engine/sqlbase._emptyObject
var _emptyObject [2]Tu8

//go:linkname _jsonBadPathError goforj.dev/sqlite/internal/engine/sqlpart3._jsonBadPathError
func _jsonBadPathError(tls *libc.TLS, ctx uintptr, zPath uintptr, rc int32) (r uintptr)

//go:linkname Xsqlite3_mprintf goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_mprintf
func Xsqlite3_mprintf(tls *libc.TLS, zFormat uintptr, va uintptr) (r uintptr)

//go:linkname _jsonAppendRaw goforj.dev/sqlite/internal/engine/sqlpart6._jsonAppendRaw
func _jsonAppendRaw(tls *libc.TLS, p uintptr, zIn uintptr, N Tu32)

//go:linkname Xsqlite3_user_data goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_user_data
func Xsqlite3_user_data(tls *libc.TLS, p uintptr) (r uintptr)

//go:linkname _jsonStringInit goforj.dev/sqlite/internal/engine/sqlpart6._jsonStringInit
func _jsonStringInit(tls *libc.TLS, p uintptr, pCtx uintptr)

//go:linkname _jsonAppendChar goforj.dev/sqlite/internal/engine/sqlpart6._jsonAppendChar
func _jsonAppendChar(tls *libc.TLS, p uintptr, c int8)

//go:linkname _jsonAppendRawNZ goforj.dev/sqlite/internal/engine/sqlpart6._jsonAppendRawNZ
func _jsonAppendRawNZ(tls *libc.TLS, p uintptr, zIn uintptr, N Tu32)

//go:linkname _jsonStringTrimOneChar goforj.dev/sqlite/internal/engine/sqlpart6._jsonStringTrimOneChar
func _jsonStringTrimOneChar(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3HexToInt goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3HexToInt
func _sqlite3HexToInt(tls *libc.TLS, h int32) (r Tu8)

//go:linkname Xsqlite3_result_text64 goforj.dev/sqlite/internal/engine/sqlpart8.Xsqlite3_result_text64
func Xsqlite3_result_text64(tls *libc.TLS, pCtx uintptr, z uintptr, n Tsqlite3_uint64, __ccgo_fp_xDel uintptr, enc uint8)

//go:linkname Xsqlite3_result_subtype goforj.dev/sqlite/internal/engine/sqlpart6.Xsqlite3_result_subtype
func Xsqlite3_result_subtype(tls *libc.TLS, pCtx uintptr, eSubtype uint32)

//go:linkname _sqlite3DbStrNDup goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbStrNDup
func _sqlite3DbStrNDup(tls *libc.TLS, db uintptr, z uintptr, n Tu64) (r uintptr)

//go:linkname _sqlite3RCStrUnref goforj.dev/sqlite/internal/engine/sqlbase._sqlite3RCStrUnref
func _sqlite3RCStrUnref(tls *libc.TLS, z uintptr)

//go:linkname _emptyObject1 goforj.dev/sqlite/internal/engine/sqlbase._emptyObject1
var _emptyObject1 uint8

//go:linkname _sqlite3VdbeRealValue goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeRealValue
func _sqlite3VdbeRealValue(tls *libc.TLS, pMem uintptr) (r float64)

//go:linkname Xsqlite3_value_subtype goforj.dev/sqlite/internal/engine/sqlpart3.Xsqlite3_value_subtype
func Xsqlite3_value_subtype(tls *libc.TLS, pVal uintptr) (r uint32)

//go:linkname _sqlite3SchemaToIndex goforj.dev/sqlite/internal/engine/sqlbase._sqlite3SchemaToIndex
func _sqlite3SchemaToIndex(tls *libc.TLS, db uintptr, pSchema uintptr) (r int32)

//go:linkname _sqlite3ColumnExpr goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3ColumnExpr
func _sqlite3ColumnExpr(tls *libc.TLS, pTab uintptr, pCol uintptr) (r uintptr)

//go:linkname _sqlite3FindTable goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3FindTable
func _sqlite3FindTable(tls *libc.TLS, db uintptr, zName uintptr, zDatabase uintptr) (r uintptr)

//go:linkname _sqlite3AuthCheck goforj.dev/sqlite/internal/engine/sqlbase._sqlite3AuthCheck
func _sqlite3AuthCheck(tls *libc.TLS, pParse uintptr, code int32, zArg1 uintptr, zArg2 uintptr, zArg3 uintptr) (r int32)

//go:linkname _isRowidAlias goforj.dev/sqlite/internal/engine/sqlpart5._isRowidAlias
func _isRowidAlias(tls *libc.TLS, pParse uintptr, pTab uintptr, zCol uintptr, zOp uintptr) (r int32)

//go:linkname _sqlite3NestedParse goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3NestedParse
func _sqlite3NestedParse(tls *libc.TLS, pParse uintptr, zFormat uintptr, va uintptr)

//go:linkname _sqlite3GetVdbe goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3GetVdbe
func _sqlite3GetVdbe(tls *libc.TLS, pParse uintptr) (r uintptr)

//go:linkname _sqlite3GetTempReg goforj.dev/sqlite/internal/engine/sqlbase._sqlite3GetTempReg
func _sqlite3GetTempReg(tls *libc.TLS, pParse uintptr) (r int32)

//go:linkname _sqlite3VdbeUsesBtree goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3VdbeUsesBtree
func _sqlite3VdbeUsesBtree(tls *libc.TLS, p uintptr, i int32)

//go:linkname _sqlite3ReleaseTempReg goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ReleaseTempReg
func _sqlite3ReleaseTempReg(tls *libc.TLS, pParse uintptr, iReg int32)

//go:linkname _renameReloadSchema goforj.dev/sqlite/internal/engine/sqlpart5._renameReloadSchema
func _renameReloadSchema(tls *libc.TLS, pParse uintptr, iDb int32, p5 Tu16)

//go:linkname _sqlite3PrimaryKeyIndex goforj.dev/sqlite/internal/engine/sqlbase._sqlite3PrimaryKeyIndex
func _sqlite3PrimaryKeyIndex(tls *libc.TLS, pTab uintptr) (r uintptr)

//go:linkname _sqlite3VdbeAddOp4 goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3VdbeAddOp4
func _sqlite3VdbeAddOp4(tls *libc.TLS, p uintptr, op int32, p1 int32, p2 int32, p3 int32, zP4 uintptr, p4type int32) (r int32)

//go:linkname _sqlite3MayAbort goforj.dev/sqlite/internal/engine/sqlbase._sqlite3MayAbort
func _sqlite3MayAbort(tls *libc.TLS, pParse uintptr)

//go:linkname _sqlite3SrcListDup goforj.dev/sqlite/internal/engine/sqlpart1._sqlite3SrcListDup
func _sqlite3SrcListDup(tls *libc.TLS, db uintptr, p uintptr, flags int32) (r uintptr)

//go:linkname _sqlite3Update goforj.dev/sqlite/internal/engine/sqlpart1._sqlite3Update
func _sqlite3Update(tls *libc.TLS, pParse uintptr, pTabList uintptr, pChanges uintptr, pWhere uintptr, onError int32, pOrderBy uintptr, pLimit uintptr, pUpsert uintptr)

//go:linkname _sqlite3ExprListDup goforj.dev/sqlite/internal/engine/sqlinit._sqlite3ExprListDup
func _sqlite3ExprListDup(tls *libc.TLS, db uintptr, p uintptr, flags int32) (r uintptr)

//go:linkname _sqlite3ExprDup goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3ExprDup
func _sqlite3ExprDup(tls *libc.TLS, db uintptr, p uintptr, flags int32) (r uintptr)

//go:linkname _constraintCompatibleWithOuterJoin goforj.dev/sqlite/internal/engine/sqlpart4._constraintCompatibleWithOuterJoin
func _constraintCompatibleWithOuterJoin(tls *libc.TLS, pTerm uintptr, pSrc uintptr) (r int32)

//go:linkname _exprIsConst goforj.dev/sqlite/internal/engine/sqlpart7._exprIsConst
func _exprIsConst(tls *libc.TLS, pParse uintptr, p uintptr, initFlag int32) (r int32)

//go:linkname _sqlite3ColumnColl goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3ColumnColl
func _sqlite3ColumnColl(tls *libc.TLS, pCol uintptr) (r uintptr)

//go:linkname _sqlite3StrBINARY goforj.dev/sqlite/internal/engine/sqlbase._sqlite3StrBINARY
var _sqlite3StrBINARY [7]int8

//go:linkname Xsqlite3_stricmp goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_stricmp
func Xsqlite3_stricmp(tls *libc.TLS, zLeft uintptr, zRight uintptr) (r int32)

//go:linkname _sqlite3ExprVectorSize goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ExprVectorSize
func _sqlite3ExprVectorSize(tls *libc.TLS, pExpr uintptr) (r int32)

//go:linkname _sqlite3WhereGetMask goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3WhereGetMask
func _sqlite3WhereGetMask(tls *libc.TLS, pMaskSet uintptr, iCursor int32) (r TBitmask)

//go:linkname _whereLoopResize goforj.dev/sqlite/internal/engine/sqlpart9._whereLoopResize
func _whereLoopResize(tls *libc.TLS, db uintptr, p uintptr, n int32) (r int32)

//go:linkname _freeIndexInfo goforj.dev/sqlite/internal/engine/sqlpart5._freeIndexInfo
func _freeIndexInfo(tls *libc.TLS, db uintptr, pIdxInfo uintptr)

//go:linkname _termFromWhereClause goforj.dev/sqlite/internal/engine/sqlpart7._termFromWhereClause
func _termFromWhereClause(tls *libc.TLS, pWC uintptr, iTerm int32) (r uintptr)

//go:linkname _sqlite3GetVTable goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3GetVTable
func _sqlite3GetVTable(tls *libc.TLS, db uintptr, pTab uintptr) (r uintptr)

//go:linkname _sqlite3ErrStr goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3ErrStr
func _sqlite3ErrStr(tls *libc.TLS, rc int32) (r uintptr)

//go:linkname _freeIdxStr goforj.dev/sqlite/internal/engine/sqlpart5._freeIdxStr
func _freeIdxStr(tls *libc.TLS, pIdxInfo uintptr)

//go:linkname _sqlite3LogEstFromDouble goforj.dev/sqlite/internal/engine/sqlpart4._sqlite3LogEstFromDouble
func _sqlite3LogEstFromDouble(tls *libc.TLS, _x float64) (r TLogEst)

//go:linkname _whereLoopAdjustCost goforj.dev/sqlite/internal/engine/sqlpart6._whereLoopAdjustCost
func _whereLoopAdjustCost(tls *libc.TLS, p uintptr, pTemplate uintptr)

//go:linkname _whereLoopFindLesser goforj.dev/sqlite/internal/engine/sqlpart7._whereLoopFindLesser
func _whereLoopFindLesser(tls *libc.TLS, ppPrev uintptr, pTemplate uintptr) (r uintptr)

//go:linkname _sqlite3DbMallocRawNN goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbMallocRawNN
func _sqlite3DbMallocRawNN(tls *libc.TLS, db uintptr, n Tu64) (r uintptr)

//go:linkname _whereLoopInit goforj.dev/sqlite/internal/engine/sqlpart8._whereLoopInit
func _whereLoopInit(tls *libc.TLS, p uintptr)

//go:linkname _whereLoopClear goforj.dev/sqlite/internal/engine/sqlpart8._whereLoopClear
func _whereLoopClear(tls *libc.TLS, db uintptr, p uintptr)

//go:linkname _sqlite3DbNNFreeNN goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3DbNNFreeNN
func _sqlite3DbNNFreeNN(tls *libc.TLS, db unsafe.Pointer, p uintptr)

//go:linkname _whereLoopXfer goforj.dev/sqlite/internal/engine/sqlpart8._whereLoopXfer
func _whereLoopXfer(tls *libc.TLS, db uintptr, pTo uintptr, pFrom uintptr) (r int32)

//go:linkname _termCanDriveIndex goforj.dev/sqlite/internal/engine/sqlpart5._termCanDriveIndex
func _termCanDriveIndex(tls *libc.TLS, pTerm uintptr, pSrc uintptr, notReady TBitmask) (r int32)

//go:linkname _sqlite3LogEstAdd goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3LogEstAdd
func _sqlite3LogEstAdd(tls *libc.TLS, a TLogEst, b TLogEst) (r TLogEst)

//go:linkname _whereUsablePartialIndex goforj.dev/sqlite/internal/engine/sqlpart9._whereUsablePartialIndex
func _whereUsablePartialIndex(tls *libc.TLS, iTab int32, jointype Tu8, pWC uintptr, pWhere uintptr) (r int32)

//go:linkname _sqlite3ExprSkipCollateAndLikely goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ExprSkipCollateAndLikely
func _sqlite3ExprSkipCollateAndLikely(tls *libc.TLS, pExpr uintptr) (r uintptr)

//go:linkname _sqlite3ExprCompareSkip goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3ExprCompareSkip
func _sqlite3ExprCompareSkip(tls *libc.TLS, pA uintptr, pB uintptr, iTab int32) (r int32)

//go:linkname _whereLoopOutputAdjust goforj.dev/sqlite/internal/engine/sqlpart1._whereLoopOutputAdjust
func _whereLoopOutputAdjust(tls *libc.TLS, pWC uintptr, pLoop uintptr, nRow TLogEst)

//go:linkname _sqlite3IsBinary goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3IsBinary
func _sqlite3IsBinary(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _sqlite3ExprCompareCollSeq goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ExprCompareCollSeq
func _sqlite3ExprCompareCollSeq(tls *libc.TLS, pParse uintptr, p unsafe.Pointer) (r uintptr)

//go:linkname _sqlite3ParserAddCleanup goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3ParserAddCleanup
func _sqlite3ParserAddCleanup(tls *libc.TLS, pParse uintptr, __ccgo_fp_xCleanup uintptr, pPtr uintptr) (r uintptr)

//go:linkname _whereIsCoveringIndex goforj.dev/sqlite/internal/engine/sqlpart7._whereIsCoveringIndex
func _whereIsCoveringIndex(tls *libc.TLS, pWInfo uintptr, pIdx uintptr, iTabCur int32) (r Tu32)

//go:linkname _sqlite3FaultSim goforj.dev/sqlite/internal/engine/sqlbase._sqlite3FaultSim
func _sqlite3FaultSim(tls *libc.TLS, iTest int32) (r int32)

//go:linkname _sqlite3Config goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Config
var _sqlite3Config TSqlite3Config

//go:linkname _sqlite3ExprCoveredByIndex goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3ExprCoveredByIndex
func _sqlite3ExprCoveredByIndex(tls *libc.TLS, pExpr uintptr, iCur int32, pIdx uintptr) (r int32)

//go:linkname _sqlite3ExprAffinity goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3ExprAffinity
func _sqlite3ExprAffinity(tls *libc.TLS, pExpr uintptr) (r int8)

//go:linkname _indexInAffinityOk goforj.dev/sqlite/internal/engine/sqlpart7._indexInAffinityOk
func _indexInAffinityOk(tls *libc.TLS, pParse uintptr, pTerm uintptr, idxaff Tu8) (r uintptr)

//go:linkname _sqlite3IndexAffinityOk goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3IndexAffinityOk
func _sqlite3IndexAffinityOk(tls *libc.TLS, pExpr unsafe.Pointer, idx_affinity int8) (r int32)

//go:linkname _sqlite3StrICmp goforj.dev/sqlite/internal/engine/sqlbase._sqlite3StrICmp
func _sqlite3StrICmp(tls *libc.TLS, zLeft uintptr, zRight uintptr) (r int32)

//go:linkname _indexColumnNotNull goforj.dev/sqlite/internal/engine/sqlpart8._indexColumnNotNull
func _indexColumnNotNull(tls *libc.TLS, pIdx uintptr, iCol int32) (r int32)

//go:linkname _whereRangeVectorLen goforj.dev/sqlite/internal/engine/sqlpart7._whereRangeVectorLen
func _whereRangeVectorLen(tls *libc.TLS, pParse uintptr, iCur int32, pIdx uintptr, nEq int32, pTerm uintptr) (r int32)

//go:linkname _sqlite3VdbeRecordCompareWithSkip goforj.dev/sqlite/internal/engine/sqlpart0._sqlite3VdbeRecordCompareWithSkip
func _sqlite3VdbeRecordCompareWithSkip(tls *libc.TLS, nKey1 int32, pKey1 uintptr, pPKey2 unsafe.Pointer, bSkip int32) (r int32)

//go:linkname _sqlite3IndexColumnAffinity goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3IndexColumnAffinity
func _sqlite3IndexColumnAffinity(tls *libc.TLS, db uintptr, pIdx uintptr, iCol int32) (r int8)

//go:linkname _sqlite3LocateCollSeq goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3LocateCollSeq
func _sqlite3LocateCollSeq(tls *libc.TLS, pParse uintptr, zName uintptr) (r uintptr)

//go:linkname _sqlite3ReportError goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ReportError
func _sqlite3ReportError(tls *libc.TLS, iErr int32, lineno int32, zType uintptr) (r int32)

//go:linkname _sqlite3SmallTypeSizes goforj.dev/sqlite/internal/engine/sqlbase._sqlite3SmallTypeSizes
var _sqlite3SmallTypeSizes [128]Tu8

//go:linkname _sqlite3VdbeSerialGet goforj.dev/sqlite/internal/engine/sqlpart4._sqlite3VdbeSerialGet
func _sqlite3VdbeSerialGet(tls *libc.TLS, buf uintptr, serial_type Tu32, pMem uintptr)

//go:linkname _sqlite3MemCompare goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3MemCompare
func _sqlite3MemCompare(tls *libc.TLS, pMem1 uintptr, pMem2 uintptr, pColl uintptr) (r int32)

//go:linkname _whereRangeAdjust goforj.dev/sqlite/internal/engine/sqlpart5._whereRangeAdjust
func _whereRangeAdjust(tls *libc.TLS, pTerm uintptr, nNew TLogEst) (r TLogEst)

//go:linkname _sqlite3LogEstToInt goforj.dev/sqlite/internal/engine/sqlpart4._sqlite3LogEstToInt
func _sqlite3LogEstToInt(tls *libc.TLS, x TLogEst) (r Tu64)

//go:linkname _sqlite3ProgressCheck goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ProgressCheck
func _sqlite3ProgressCheck(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3Stat4ProbeFree goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3Stat4ProbeFree
func _sqlite3Stat4ProbeFree(tls *libc.TLS, pRec uintptr)

//go:linkname Xsqlite3_log goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_log
func Xsqlite3_log(tls *libc.TLS, iErrCode int32, zFormat uintptr, va uintptr)

//go:linkname _emptyArray goforj.dev/sqlite/internal/engine/sqlbase._emptyArray
var _emptyArray uint8

//go:linkname _sqlite3MallocZero goforj.dev/sqlite/internal/engine/sqlbase._sqlite3MallocZero
func _sqlite3MallocZero(tls *libc.TLS, n Tu64) (r uintptr)

//go:linkname _aMutex goforj.dev/sqlite/internal/engine/sqlbase._aMutex
var _aMutex [12]struct {
	FaSpacer     [0][128]int8
	Fm           Tsqlite3_mutex
	F__ccgo_pad2 [88]byte
}

//go:linkname _azEnc goforj.dev/sqlite/internal/engine/sqlbase._azEnc
var _azEnc [4]uintptr

//go:linkname _compare2pow63 goforj.dev/sqlite/internal/engine/sqlbase._compare2pow63
func _compare2pow63(tls *libc.TLS, zNum uintptr, incr int32) (r int32)

//go:linkname _jsonbType goforj.dev/sqlite/internal/engine/sqlbase._jsonbType
var _jsonbType [17]uintptr

//go:linkname _sqlite3ColumnExprAuth goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ColumnExprAuth
func _sqlite3ColumnExprAuth(tls *libc.TLS, pTab uintptr, pCol uintptr, pParse uintptr) (r uintptr)

//go:linkname _sqlite3VdbeAppendP4 goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3VdbeAppendP4
func _sqlite3VdbeAppendP4(tls *libc.TLS, p uintptr, pP4 uintptr, n int32)

//go:linkname _sqlite3BtreeGetPageSize goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3BtreeGetPageSize
func _sqlite3BtreeGetPageSize(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _sqlite3Get4byte goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Get4byte
func _sqlite3Get4byte(tls *libc.TLS, p unsafe.Pointer) (r Tu32)

//go:linkname _sqlite3BtreeEnter goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3BtreeEnter
func _sqlite3BtreeEnter(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3BtreeGetReserveNoMutex goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3BtreeGetReserveNoMutex
func _sqlite3BtreeGetReserveNoMutex(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _sqlite3BtreeLeave goforj.dev/sqlite/internal/engine/sqlbase._sqlite3BtreeLeave
func _sqlite3BtreeLeave(tls *libc.TLS, p uintptr)

//go:linkname _getLocalPayload goforj.dev/sqlite/internal/engine/sqlpart4._getLocalPayload
func _getLocalPayload(tls *libc.TLS, nUsable int32, flags Tu8, nTotal int32) (r int32)

//go:linkname _sqlite3PagerGet goforj.dev/sqlite/internal/engine/sqlbase._sqlite3PagerGet
func _sqlite3PagerGet(tls *libc.TLS, pPager uintptr, pgno TPgno, ppPage uintptr, flags int32) (r int32)

//go:linkname _sqlite3BtreePager goforj.dev/sqlite/internal/engine/sqlbase._sqlite3BtreePager
func _sqlite3BtreePager(tls *libc.TLS, p uintptr) (r uintptr)

//go:linkname _sqlite3PagerUnrefNotNull goforj.dev/sqlite/internal/engine/sqlpart4._sqlite3PagerUnrefNotNull
func _sqlite3PagerUnrefNotNull(tls *libc.TLS, pPg uintptr)

//go:linkname _statClearCells goforj.dev/sqlite/internal/engine/sqlpart2._statClearCells
func _statClearCells(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3Reprepare goforj.dev/sqlite/internal/engine/sqlpart4._sqlite3Reprepare
func _sqlite3Reprepare(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _sqlite3StdType goforj.dev/sqlite/internal/engine/sqlbase._sqlite3StdType
var _sqlite3StdType [6]uintptr

//go:linkname _sqlite3VarintLen goforj.dev/sqlite/internal/engine/sqlpart4._sqlite3VarintLen
func _sqlite3VarintLen(tls *libc.TLS, v Tu64) (r int32)

//go:linkname _mem0 goforj.dev/sqlite/internal/engine/sqlbase._mem0
var _mem0 TMem0Global

//go:linkname _vdbeSorterFlushPMA goforj.dev/sqlite/internal/engine/sqlpart4._vdbeSorterFlushPMA
func _vdbeSorterFlushPMA(tls *libc.TLS, pSorter uintptr) (r int32)

//go:linkname _sqlite3Realloc goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Realloc
func _sqlite3Realloc(tls *libc.TLS, pOld uintptr, nBytes Tu64) (r uintptr)

//go:linkname _sqlite3BtreeNext goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3BtreeNext
func _sqlite3BtreeNext(tls *libc.TLS, pCur uintptr, flags int32) (r int32)

//go:linkname _getCellInfo goforj.dev/sqlite/internal/engine/sqlpart4._getCellInfo
func _getCellInfo(tls *libc.TLS, pCur uintptr)

//go:linkname _sqlite3VdbeMemFromBtreeZeroOffset goforj.dev/sqlite/internal/engine/sqlpart4._sqlite3VdbeMemFromBtreeZeroOffset
func _sqlite3VdbeMemFromBtreeZeroOffset(tls *libc.TLS, pCur uintptr, amt Tu32, pMem uintptr) (r int32)

//go:linkname _sqlite3VdbeMemMakeWriteable goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeMemMakeWriteable
func _sqlite3VdbeMemMakeWriteable(tls *libc.TLS, pMem uintptr) (r int32)

//go:linkname _accessPayload goforj.dev/sqlite/internal/engine/sqlpart0._accessPayload
func _accessPayload(tls *libc.TLS, pCur uintptr, offset Tu32, amt Tu32, pBuf uintptr, eOp int32) (r int32)

//go:linkname _vdbeSkipField goforj.dev/sqlite/internal/engine/sqlpart7._vdbeSkipField
func _vdbeSkipField(tls *libc.TLS, mask TBitmask, iCol int32, pMem1 uintptr, pMem2 uintptr, bIntegrity int32) (r int32)

//go:linkname _sqlite3OsRead goforj.dev/sqlite/internal/engine/sqlbase._sqlite3OsRead
func _sqlite3OsRead(tls *libc.TLS, id uintptr, pBuf uintptr, amt int32, offset Ti64) (r int32)

//go:linkname _sqlite3WhereMalloc goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3WhereMalloc
func _sqlite3WhereMalloc(tls *libc.TLS, pWInfo uintptr, nByte Tu64) (r uintptr)

//go:linkname _sqlite3ExprDelete goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ExprDelete
func _sqlite3ExprDelete(tls *libc.TLS, db unsafe.Pointer, p uintptr)

//go:linkname _vdbeUnbind goforj.dev/sqlite/internal/engine/sqlpart2._vdbeUnbind
func _vdbeUnbind(tls *libc.TLS, p uintptr, i uint32) (r int32)

//go:linkname _sqlite3GetTempRange goforj.dev/sqlite/internal/engine/sqlbase._sqlite3GetTempRange
func _sqlite3GetTempRange(tls *libc.TLS, pParse uintptr, nReg int32) (r int32)

//go:linkname _sqlite3VdbeChangeP5 goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeChangeP5
func _sqlite3VdbeChangeP5(tls *libc.TLS, p uintptr, p5 Tu16)

//go:linkname _sqlite3ReleaseTempRange goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ReleaseTempRange
func _sqlite3ReleaseTempRange(tls *libc.TLS, pParse uintptr, iReg int32, nReg int32)

//go:linkname _sqlite3DbRealloc goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbRealloc
func _sqlite3DbRealloc(tls *libc.TLS, db uintptr, p uintptr, n Tu64) (r uintptr)

//go:linkname _prefixIterSetupTokendataCb goforj.dev/sqlite/internal/engine/sqlpart9._prefixIterSetupTokendataCb
func _prefixIterSetupTokendataCb(tls *libc.TLS, p uintptr, pCtx uintptr, p1 uintptr, pNew uintptr, nNew int32)

//go:linkname _sqlite3DbStrDup goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbStrDup
func _sqlite3DbStrDup(tls *libc.TLS, db uintptr, z uintptr) (r uintptr)

//go:linkname _sqlite3VdbeChangeP4 goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3VdbeChangeP4
func _sqlite3VdbeChangeP4(tls *libc.TLS, p uintptr, addr int32, _zP4 uintptr, n int32)

//go:linkname _sqlite3BtreePrevious goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3BtreePrevious
func _sqlite3BtreePrevious(tls *libc.TLS, pCur uintptr, flags int32) (r int32)

//go:linkname _sqlite3VdbeMemInit goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3VdbeMemInit
func _sqlite3VdbeMemInit(tls *libc.TLS, pMem unsafe.Pointer, db uintptr, flags Tu16)

//go:linkname _vdbeIncrSwap goforj.dev/sqlite/internal/engine/sqlpart4._vdbeIncrSwap
func _vdbeIncrSwap(tls *libc.TLS, pIncr uintptr) (r int32)

//go:linkname _vdbePmaReaderSeek goforj.dev/sqlite/internal/engine/sqlpart4._vdbePmaReaderSeek
func _vdbePmaReaderSeek(tls *libc.TLS, pTask uintptr, pReadr uintptr, pFile uintptr, iOff Ti64) (r int32)

//go:linkname _vdbePmaReaderClear goforj.dev/sqlite/internal/engine/sqlpart4._vdbePmaReaderClear
func _vdbePmaReaderClear(tls *libc.TLS, pReadr uintptr)

//go:linkname _vdbeSorterCompareTail goforj.dev/sqlite/internal/engine/sqlpart4._vdbeSorterCompareTail
func _vdbeSorterCompareTail(tls *libc.TLS, pTask uintptr, pbKey2Cached uintptr, pKey1 uintptr, nKey1 int32, pKey2 uintptr, nKey2 int32) (r int32)

//go:linkname _vdbeMergeEngineNew goforj.dev/sqlite/internal/engine/sqlpart4._vdbeMergeEngineNew
func _vdbeMergeEngineNew(tls *libc.TLS, nReader int32) (r uintptr)

//go:linkname _vdbeSorterTreeDepth goforj.dev/sqlite/internal/engine/sqlpart1._vdbeSorterTreeDepth
func _vdbeSorterTreeDepth(tls *libc.TLS, nPMA int32) (r int32)

//go:linkname _vdbeMergeEngineFree goforj.dev/sqlite/internal/engine/sqlpart4._vdbeMergeEngineFree
func _vdbeMergeEngineFree(tls *libc.TLS, pMerger uintptr)

//go:linkname _vdbeSorterAddToTree goforj.dev/sqlite/internal/engine/sqlpart4._vdbeSorterAddToTree
func _vdbeSorterAddToTree(tls *libc.TLS, pTask uintptr, nDepth int32, iSeq int32, pRoot uintptr, pLeaf uintptr) (r int32)

//go:linkname _vdbeIncrMergerNew goforj.dev/sqlite/internal/engine/sqlpart4._vdbeIncrMergerNew
func _vdbeIncrMergerNew(tls *libc.TLS, pTask uintptr, pMerger uintptr, ppOut unsafe.Pointer) (r int32)

//go:linkname _vdbeSorterGetCompare goforj.dev/sqlite/internal/engine/sqlpart4._vdbeSorterGetCompare
func _vdbeSorterGetCompare(tls *libc.TLS, p uintptr) (r TSorterCompare)

//go:linkname _vdbeSortAllocUnpacked goforj.dev/sqlite/internal/engine/sqlpart4._vdbeSortAllocUnpacked
func _vdbeSortAllocUnpacked(tls *libc.TLS, pTask uintptr) (r int32)

//go:linkname _vdbeIncrMergerSetThreads goforj.dev/sqlite/internal/engine/sqlpart1._vdbeIncrMergerSetThreads
func _vdbeIncrMergerSetThreads(tls *libc.TLS, pIncr uintptr)

//go:linkname _vdbePmaReaderIncrInit goforj.dev/sqlite/internal/engine/sqlpart4._vdbePmaReaderIncrInit
func _vdbePmaReaderIncrInit(tls *libc.TLS, pReadr uintptr, eMode int32) (r int32)

//go:linkname _vdbePmaReaderIncrMergeInit goforj.dev/sqlite/internal/engine/sqlpart4._vdbePmaReaderIncrMergeInit
func _vdbePmaReaderIncrMergeInit(tls *libc.TLS, pReadr uintptr, eMode int32) (r int32)

//go:linkname _vdbeMergeEngineInit goforj.dev/sqlite/internal/engine/sqlpart4._vdbeMergeEngineInit
func _vdbeMergeEngineInit(tls *libc.TLS, pTask uintptr, pMerger uintptr, eMode int32) (r int32)

//go:linkname _sqlite3VdbeGetBoundValue goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3VdbeGetBoundValue
func _sqlite3VdbeGetBoundValue(tls *libc.TLS, v uintptr, iVar int32, aff Tu8) (r uintptr)

//go:linkname _sqlite3ExprCollSeq goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3ExprCollSeq
func _sqlite3ExprCollSeq(tls *libc.TLS, pParse uintptr, pExpr uintptr) (r uintptr)

//go:linkname _azName2 goforj.dev/sqlite/internal/engine/sqlbase._azName2
var _azName2 [5]uintptr

//go:linkname _sqlite3BtreeSetPagerFlags goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3BtreeSetPagerFlags
func _sqlite3BtreeSetPagerFlags(tls *libc.TLS, p uintptr, pgFlags uint32) (r int32)

//go:linkname _sqlite3WhereExprUsage goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3WhereExprUsage
func _sqlite3WhereExprUsage(tls *libc.TLS, pMaskSet uintptr, p uintptr) (r TBitmask)

//go:linkname callback_sqlite3RCStrUnref goforj.dev/sqlite/internal/engine/sqlbase.callback_sqlite3RCStrUnref
func callback_sqlite3RCStrUnref() func(tls *libc.TLS, z uintptr)

//go:linkname callback_sqlite3RowSetClear goforj.dev/sqlite/internal/engine/sqlpart3.callback_sqlite3RowSetClear
func callback_sqlite3RowSetClear() func(tls *libc.TLS, pArg uintptr)

//go:linkname callback_whereIndexedExprCleanup goforj.dev/sqlite/internal/engine/sqlpart8.callback_whereIndexedExprCleanup
func callback_whereIndexedExprCleanup() func(tls *libc.TLS, db uintptr, pObject uintptr)

const BTREE_FILE_FORMAT = 2

const CURSOR_INVALID = 1

const CURSOR_VALID = 0

const ENAME_NAME = 0

const INCRINIT_NORMAL = 0

const INCRINIT_ROOT = 2

const INCRINIT_TASK = 1

const INITFLAG_AlterAdd = 3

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

const MEM_Null = 1

const MEM_Real = 8

const OE_Abort = 2

const OE_None = 0

const OE_Replace = 5

const OPFLAG_USESEEKRESULT = 16

const OP_AddImm = 87

const OP_Affinity = 97

const OP_AggFinal = 166

const OP_AggStep = 163

const OP_AutoCommit = 1

const OP_Column = 95

const OP_Copy = 81

const OP_EndCoroutine = 69

const OP_Eq = 54

const OP_Found = 28

const OP_Halt = 71

const OP_IdxInsert = 139

const OP_IdxRowid = 143

const OP_IfPos = 60

const OP_Integer = 72

const OP_MakeRecord = 98

const OP_Ne = 53

const OP_Next = 39

const OP_Null = 76

const OP_ReadCookie = 100

const OP_RealAffinity = 88

const OP_ResultRow = 85

const OP_Rewind = 35

const OP_SeekRowid = 29

const OP_SetCookie = 101

const OP_SetSubtype = 183

const OP_String8 = 118

const OP_TypeCheck = 96

const SORTER_MAX_MERGE_COUNT = 16

const SQLITE_AFF_BLOB = 65

const SQLITE_AFF_NUMERIC = 67

const SQLITE_ALTER_TABLE = 26

const SQLITE_BLOB = 4

const SQLITE_BUSY = 5

const SQLITE_CORRUPT = 11

const SQLITE_DONE = 101

const SQLITE_ERROR = 1

const SQLITE_FLOAT = 2

const SQLITE_INDEX_CONSTRAINT_IS = 72

const SQLITE_INDEX_CONSTRAINT_ISNULL = 71

const SQLITE_INTEGER = 1

const SQLITE_MISUSE = 21

const SQLITE_MUTEX_FAST = 0

const SQLITE_MUTEX_RECURSIVE = 1

const SQLITE_NOMEM = 7

const SQLITE_NOTFOUND = 12

const SQLITE_NULL = 5

const SQLITE_NULLEQ = 128

const SQLITE_N_KEYWORD = 147

const SQLITE_OK = 0

const SQLITE_QUERY_PLANNER_LIMIT = 20000

const SQLITE_QUERY_PLANNER_LIMIT_INCR = 1000

const SQLITE_RANGE = 25

const SQLITE_TEXT = 3

const SQLITE_TOOBIG = 18

const SQLITE_TRANSACTION = 22

const SQLITE_UTF8 = 1

const SQLITE_WARNING = 28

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

type TDbClientData = struct {
	FpNext       uintptr
	FpData       uintptr
	FxDestructor uintptr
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

const TF_MaybeReanalyze = 256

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

type TFts5ExprTerm = struct {
	FbPrefix    Tu8
	FbFirst     Tu8
	FpTerm      uintptr
	FnQueryTerm int32
	FnFullTerm  int32
	FpIter      uintptr
	FpSynonym   uintptr
}

type TFts5StructureLevel = struct {
	FnMerge int32
	FnSeg   int32
	FaSeg   uintptr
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

type THiddenIndexInfo = struct {
	FpWC       uintptr
	FpParse    uintptr
	FeDistinct int32
	FmIn       Tu32
	FmHandleIn Tu32
}

type TIdList_item = struct{ FzName uintptr }

type TIndexSample = struct {
	Fp     uintptr
	Fn     int32
	FanEq  uintptr
	FanLt  uintptr
	FanDLt uintptr
}

type TIndexedExpr = struct {
	FpExpr         uintptr
	FiDataCur      int32
	FiIdxCur       int32
	FiIdxCol       int32
	FbMaybeNullRow Tu8
	Faff           Tu8
	FpIENext       uintptr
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

const TK_AND = 44

type TKeyInfo = struct {
	FnRef       Tu32
	Fenc        Tu8
	FnKeyField  Tu16
	FnAllField  Tu16
	Fdb         uintptr
	FaSortFlags uintptr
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

type TMergeEngine = struct {
	FnTree  int32
	FpTask  uintptr
	FaTree  uintptr
	FaReadr uintptr
}

type TPgno = uint32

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

type TSorterRecord = struct {
	FnVal int32
	Fu    struct {
		FiNext [0]int32
		FpNext uintptr
	}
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

type TValueList = struct {
	FpCsr uintptr
	FpOut uintptr
}

type TValueNewStat4Ctx = struct {
	FpParse uintptr
	FpIdx   uintptr
	FppRec  uintptr
	FiVal   int32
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

type TWhereLoopBuilder = struct {
	FpWInfo     uintptr
	FpWC        uintptr
	FpNew       uintptr
	FpOrSet     uintptr
	FpRec       uintptr
	FnRecValid  int32
	FbldFlags1  uint8
	FbldFlags2  uint8
	FiPlanLimit uint32
}

type TWhereMaskSet = struct {
	FbVarSelect int32
	Fn          int32
	Fix         [64]int32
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

type Tsqlite3InitInfo = struct {
	FnewTnum       TPgno
	FiDb           Tu8
	Fbusy          Tu8
	F__ccgo_align3 [2]byte
	F__ccgo8       uint8
	FazInit        uintptr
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

const WHERE_AUTO_INDEX = 16384

const WHERE_COLUMN_EQ = 1

const WHERE_COLUMN_IN = 4

const WHERE_COLUMN_NULL = 8

const WHERE_COROUTINE = 33554432

const WHERE_DISTINCT_ORDERED = 2

const WHERE_DISTINCT_UNIQUE = 1

const WHERE_IDX_ONLY = 64

const WHERE_INDEXED = 512

const WHERE_IN_SEEKSCAN = 1048576

const WHERE_IPK = 256

const WHERE_MULTI_OR = 8192

const WHERE_ONEROW = 4096

const WHERE_SKIPSCAN = 32768

const WHERE_TOP_LIMIT = 16

const WHERE_TRANSCONS = 2097152

const WHERE_UNQ_WANTED = 65536

const WHERE_VIRTUALTABLE = 1024

const WO_EQ = 2

const WO_IN = 1

func Xsqlite3_collation_needed(tls *libc.TLS, db uintptr, pCollNeededArg uintptr, __ccgo_fp_xCollNeeded uintptr) (r int32) {
	Xsqlite3_mutex_enter(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	(*Tsqlite3)(unsafe.Pointer(db)).FxCollNeeded = __ccgo_fp_xCollNeeded
	(*Tsqlite3)(unsafe.Pointer(db)).FxCollNeeded16 = uintptr(0)
	(*Tsqlite3)(unsafe.Pointer(db)).FpCollNeededArg = pCollNeededArg
	Xsqlite3_mutex_leave(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	return SQLITE_OK
}

func Xsqlite3_commit_hook(tls *libc.TLS, db uintptr, __ccgo_fp_xCallback uintptr, pArg uintptr) (r uintptr) {
	var pOld uintptr
	Xsqlite3_mutex_enter(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	pOld = (*Tsqlite3)(unsafe.Pointer(db)).FpCommitArg
	(*Tsqlite3)(unsafe.Pointer(db)).FxCommitCallback = __ccgo_fp_xCallback
	(*Tsqlite3)(unsafe.Pointer(db)).FpCommitArg = pArg
	Xsqlite3_mutex_leave(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	return pOld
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

func Xsqlite3_keyword_count(tls *libc.TLS) (r int32) {
	return int32(SQLITE_N_KEYWORD)
}

func Xsqlite3_malloc64(tls *libc.TLS, n Tsqlite3_uint64) (r uintptr) {
	if Xsqlite3_initialize(tls) != 0 {
		return uintptr(0)
	}
	return _sqlite3Malloc(tls, n)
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

func Xsqlite3_str_reset(tls *libc.TLS, p uintptr) {
	_sqlite3_str_reset__ccgo_gp(tls, unsafe.Pointer(p))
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

func __ccgo_fp(f interface{}) uintptr {
	type iface [2]uintptr
	return (*iface)(unsafe.Pointer(&f))[1]
}

func _allConstraintsUsed(tls *libc.TLS, aUsage uintptr, nCons int32) (r int32) {
	var ii int32
	ii = 0
	for {
		if !(ii < nCons) {
			break
		}
		if (*(*Tsqlite3_index_constraint_usage)(unsafe.Pointer(aUsage + uintptr(ii)*8))).FargvIndex <= 0 {
			return 0
		}
		goto _1
	_1:
		;
		ii = ii + 1
	}
	return int32(1)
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

func _cume_distInvFunc(tls *libc.TLS, pCtx uintptr, nArg int32, apArg uintptr) {
	var p uintptr
	_ = nArg
	_ = apArg
	p = Xsqlite3_aggregate_context(tls, pCtx, int32(24))
	(*TCallCount)(unsafe.Pointer(p)).FnStep = (*TCallCount)(unsafe.Pointer(p)).FnStep + 1
}

func _dbpageEof(tls *libc.TLS, pCursor uintptr) (r int32) {
	var pCsr uintptr
	pCsr = pCursor
	return libc.BoolInt32((*TDbpageCursor)(unsafe.Pointer(pCsr)).Fpgno > (*TDbpageCursor)(unsafe.Pointer(pCsr)).FmxPgno)
}

func _fts5ApiQueryToken(tls *libc.TLS, pCtx uintptr, iPhrase int32, iToken int32, ppOut uintptr, pnOut uintptr) (r int32) {
	var pCsr uintptr
	pCsr = pCtx
	return _sqlite3Fts5ExprQueryToken(tls, (*TFts5Cursor)(unsafe.Pointer(pCsr)).FpExpr, iPhrase, iToken, ppOut, pnOut)
}

func _fts5BufferSwap(tls *libc.TLS, p1 unsafe.Pointer, p2 uintptr) {
	var tmp TFts5Buffer
	tmp = *(*TFts5Buffer)(p1)
	*(*TFts5Buffer)(p1) = *(*TFts5Buffer)(unsafe.Pointer(p2))
	*(*TFts5Buffer)(unsafe.Pointer(p2)) = tmp
}

func _fts5VocabConnectMethod(tls *libc.TLS, db uintptr, pAux uintptr, argc int32, argv uintptr, ppVtab uintptr, pzErr uintptr) (r int32) {
	return _fts5VocabInitVtab(tls, db, pAux, argc, argv, ppVtab, pzErr)
}

func _fts5VocabRowidMethod(tls *libc.TLS, pCursor uintptr, pRowid uintptr) (r int32) {
	var pCsr uintptr
	pCsr = pCursor
	*(*Tsqlite_int64)(unsafe.Pointer(pRowid)) = (*TFts5VocabCursor)(unsafe.Pointer(pCsr)).Frowid
	return SQLITE_OK
}

func _geopolyAreaFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr) {
	var p uintptr
	p = _geopolyFuncParam(tls, context, *(*uintptr)(unsafe.Pointer(argv)), nil)
	_ = argc
	if p != 0 {
		Xsqlite3_result_double(tls, context, _geopolyArea(tls, p))
		Xsqlite3_free(tls, p)
	}
}

func _geopolyCcwFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr) {
	var ii, jj int32
	var p uintptr
	var t TGeoCoord
	p = _geopolyFuncParam(tls, context, *(*uintptr)(unsafe.Pointer(argv)), nil)
	_ = argc
	if p != 0 {
		if _geopolyArea(tls, p) < float64(0) {
			ii = int32(1)
			jj = (*TGeoPoly)(unsafe.Pointer(p)).FnVertex - int32(1)
			for {
				if !(ii < jj) {
					break
				}
				t = *(*TGeoCoord)(unsafe.Pointer(p + 8 + uintptr(ii*2)*4))
				*(*TGeoCoord)(unsafe.Pointer(p + 8 + uintptr(ii*2)*4)) = *(*TGeoCoord)(unsafe.Pointer(p + 8 + uintptr(jj*2)*4))
				*(*TGeoCoord)(unsafe.Pointer(p + 8 + uintptr(jj*2)*4)) = t
				t = *(*TGeoCoord)(unsafe.Pointer(p + 8 + uintptr(ii*2+1)*4))
				*(*TGeoCoord)(unsafe.Pointer(p + 8 + uintptr(ii*2+1)*4)) = *(*TGeoCoord)(unsafe.Pointer(p + 8 + uintptr(jj*2+1)*4))
				*(*TGeoCoord)(unsafe.Pointer(p + 8 + uintptr(jj*2+1)*4)) = t
				goto _1
			_1:
				;
				ii = ii + 1
				jj = jj - 1
			}
		}
		Xsqlite3_result_blob(tls, context, p+4, int32(4)+int32(8)*(*TGeoPoly)(unsafe.Pointer(p)).FnVertex, uintptr(18446744073709551615))
		Xsqlite3_free(tls, p)
	}
}

func _integrityCheckResultRow(tls *libc.TLS, v uintptr) (r int32) {
	var addr int32
	_sqlite3VdbeAddOp2(tls, v, int32(OP_ResultRow), int32(3), int32(1))
	addr = _sqlite3VdbeAddOp3(tls, v, int32(OP_IfPos), int32(1), _sqlite3VdbeCurrentAddr(tls, v)+2, int32(1))
	_sqlite3VdbeAddOp0(tls, v, int32(OP_Halt))
	return addr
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

func _last_valueValueFunc(tls *libc.TLS, pCtx uintptr) {
	var p uintptr
	p = Xsqlite3_aggregate_context(tls, pCtx, 0)
	if p != 0 && (*TLastValueCtx)(unsafe.Pointer(p)).FpVal != 0 {
		Xsqlite3_result_value(tls, pCtx, (*TLastValueCtx)(unsafe.Pointer(p)).FpVal)
	}
}

func _memdbAccess(tls *libc.TLS, pVfs uintptr, zPath uintptr, flags int32, pResOut uintptr) (r int32) {
	_ = pVfs
	_ = zPath
	_ = flags
	*(*int32)(unsafe.Pointer(pResOut)) = 0
	return SQLITE_OK
}

func _memdbGetLastError(tls *libc.TLS, pVfs uintptr, a int32, b uintptr) (r int32) {
	return (*(*func(*libc.TLS, uintptr, int32, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_vfs)(unsafe.Pointer((*Tsqlite3_vfs)(unsafe.Pointer(pVfs)).FpAppData)).FxGetLastError})))(tls, (*Tsqlite3_vfs)(unsafe.Pointer(pVfs)).FpAppData, a, b)
}

func _memdbSleep(tls *libc.TLS, pVfs uintptr, nMicro int32) (r int32) {
	return (*(*func(*libc.TLS, uintptr, int32) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_vfs)(unsafe.Pointer((*Tsqlite3_vfs)(unsafe.Pointer(pVfs)).FpAppData)).FxSleep})))(tls, (*Tsqlite3_vfs)(unsafe.Pointer(pVfs)).FpAppData, nMicro)
}

func _putVarint64(tls *libc.TLS, p unsafe.Pointer, v Tu64) (r int32) {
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

func _rbuVfsDlClose(tls *libc.TLS, pVfs uintptr, pHandle uintptr) {
	var pRealVfs uintptr
	pRealVfs = (*Trbu_vfs)(unsafe.Pointer(pVfs)).FpRealVfs
	(*(*func(*libc.TLS, uintptr, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_vfs)(unsafe.Pointer(pRealVfs)).FxDlClose})))(tls, pRealVfs, pHandle)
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

func _sqlite3BtreePayload(tls *libc.TLS, pCur uintptr, offset Tu32, amt Tu32, pBuf uintptr) (r int32) {
	return _accessPayload(tls, pCur, offset, amt, pBuf, 0)
}

func _sqlite3BtreePayloadSize(tls *libc.TLS, pCur uintptr) (r Tu32) {
	_getCellInfo(tls, pCur)
	return (*TBtCursor)(unsafe.Pointer(pCur)).Finfo.FnPayload
}

func _sqlite3ExprIsConstant(tls *libc.TLS, pParse uintptr, p uintptr) (r int32) {
	return _exprIsConst(tls, pParse, p, int32(1))
}

func _sqlite3ExprIsVector(tls *libc.TLS, pExpr uintptr) (r int32) {
	return libc.BoolInt32(_sqlite3ExprVectorSize(tls, pExpr) > 1)
}

func _sqlite3LogEst(tls *libc.TLS, x Tu64) (r TLogEst) {
	var y TLogEst
	y = int16(40)
	if x < 8 {
		if x < 2 {
			return 0
		}
		for x < 8 {
			y = int16(int32(y) - int32(10))
			x = x << 1
		}
	} else {
		for x > 255 {
			y = int16(int32(y) + int32(40))
			x = x >> 4
		}
		for x > 15 {
			y = int16(int32(y) + int32(10))
			x = x >> 1
		}
	}
	return int16(int32(_a[x&7]) + int32(y) - 10)
}

func _sqlite3NoopDestructor(tls *libc.TLS, p uintptr) {
	_ = p
}

func _sqlite3PagerGetData(tls *libc.TLS, pPg uintptr) (r uintptr) {
	return (*TDbPage)(unsafe.Pointer(pPg)).FpData
}

func _sqlite3PagerUnref(tls *libc.TLS, pPg uintptr) {
	if pPg != 0 {
		_sqlite3PagerUnrefNotNull(tls, pPg)
	}
}

func _sqlite3PutVarint(tls *libc.TLS, p unsafe.Pointer, v Tu64) (r int32) {
	if v <= 127 {
		*(*uint8)(p) = uint8(v & 127)
		return int32(1)
	}
	if v <= 16383 {
		*(*uint8)(p) = uint8(v>>int32(7)&127 | 128)
		*(*uint8)(unsafe.Add(p, 1)) = uint8(v & 127)
		return int32(2)
	}
	return _putVarint64(tls, p, v)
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

func _sqlite3Stat4ValueFromExpr(tls *libc.TLS, pParse uintptr, pExpr uintptr, affinity Tu8, ppVal unsafe.Pointer) (r int32) {
	return _stat4ValueFromExpr(tls, pParse, pExpr, affinity, nil, ppVal)
}

func _sqlite3UpsertOfIndex(tls *libc.TLS, pUpsert uintptr, pIdx uintptr) (r uintptr) {
	for pUpsert != 0 && (*TUpsert)(unsafe.Pointer(pUpsert)).FpUpsertTarget != 0 && (*TUpsert)(unsafe.Pointer(pUpsert)).FpUpsertIdx != pIdx {
		pUpsert = (*TUpsert)(unsafe.Pointer(pUpsert)).FpNextUpsert
	}
	return pUpsert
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

func _sqlite3VdbeDb(tls *libc.TLS, v uintptr) (r uintptr) {
	return (*TVdbe)(unsafe.Pointer(v)).Fdb
}

func _sqlite3VdbeEndCoroutine(tls *libc.TLS, v uintptr, regYield int32) {
	_sqlite3VdbeAddOp1(tls, v, int32(OP_EndCoroutine), regYield)
	(*TParse)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(v)).FpParse)).FnTempReg = uint8(0)
	(*TParse)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(v)).FpParse)).FnRangeReg = 0
}

func _sqlite3VdbeGetLastOp(tls *libc.TLS, p uintptr) (r uintptr) {
	return _sqlite3VdbeGetOp(tls, p, (*TVdbe)(unsafe.Pointer(p)).FnOp-1)
}

func _sqlite3VdbeJumpHere(tls *libc.TLS, p uintptr, addr int32) {
	_sqlite3VdbeChangeP2(tls, p, addr, (*TVdbe)(unsafe.Pointer(p)).FnOp)
}

func _sqlite3VdbeJumpHereOrPopInst(tls *libc.TLS, p uintptr, addr int32) {
	if addr == (*TVdbe)(unsafe.Pointer(p)).FnOp-1 {
		(*TVdbe)(unsafe.Pointer(p)).FnOp = (*TVdbe)(unsafe.Pointer(p)).FnOp - 1
	} else {
		_sqlite3VdbeChangeP2(tls, p, addr, (*TVdbe)(unsafe.Pointer(p)).FnOp)
	}
}

func _sqlite3VdbeMemReleaseMalloc(tls *libc.TLS, p uintptr) {
	if (*TMem)(unsafe.Pointer(p)).FszMalloc != 0 {
		_vdbeMemClear(tls, p)
	}
}

func _sqlite3VdbeParser(tls *libc.TLS, p uintptr) (r uintptr) {
	return (*TVdbe)(unsafe.Pointer(p)).FpParse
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

func _sqlite3VdbeValueListFree(tls *libc.TLS, pToDelete uintptr) {
	Xsqlite3_free(tls, pToDelete)
}

func _sqlite3VtabUsesAllSchemas(tls *libc.TLS, pParse uintptr) {
	var i, nDb int32
	nDb = (*Tsqlite3)(unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb)).FnDb
	i = 0
	for {
		if !(i < nDb) {
			break
		}
		_sqlite3CodeVerifySchema(tls, pParse, i)
		goto _1
	_1:
		;
		i = i + 1
	}
	if (*TParse)(unsafe.Pointer(pParse)).FwriteMask != 0 {
		i = 0
		for {
			if !(i < nDb) {
				break
			}
			_sqlite3BeginWriteOperation(tls, pParse, 0, i)
			goto _2
		_2:
			;
			i = i + 1
		}
	}
}

func _whereLoopDelete(tls *libc.TLS, db uintptr, p uintptr) {
	_whereLoopClear(tls, db, p)
	_sqlite3DbNNFreeNN(tls, unsafe.Pointer(db), p)
}

func _windowExprGtZero(tls *libc.TLS, pParse uintptr, pExpr uintptr) (r int32) {
	var db, pVal uintptr
	var ret int32
	ret = 0
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	pVal = uintptr(0)
	_sqlite3ValueFromExpr(tls, db, pExpr, (*Tsqlite3)(unsafe.Pointer(db)).Fenc, uint8(SQLITE_AFF_NUMERIC), unsafe.Pointer(&pVal))
	if pVal != 0 && Xsqlite3_value_int(tls, pVal) > 0 {
		ret = int32(1)
	}
	_sqlite3ValueFree(tls, pVal)
	return ret
}

func _jsonAppendControlChar(tls *libc.TLS, p uintptr, c Tu8) {
	if _aSpecial[c] != 0 {
		*(*int8)(unsafe.Pointer((*TJsonString)(unsafe.Pointer(p)).FzBuf + uintptr((*TJsonString)(unsafe.Pointer(p)).FnUsed))) = int8('\\')
		*(*int8)(unsafe.Pointer((*TJsonString)(unsafe.Pointer(p)).FzBuf + uintptr((*TJsonString)(unsafe.Pointer(p)).FnUsed+1))) = _aSpecial[c]
		*(*Tu64)(unsafe.Pointer(p + 24)) += uint64(2)
	} else {
		*(*int8)(unsafe.Pointer((*TJsonString)(unsafe.Pointer(p)).FzBuf + uintptr((*TJsonString)(unsafe.Pointer(p)).FnUsed))) = int8('\\')
		*(*int8)(unsafe.Pointer((*TJsonString)(unsafe.Pointer(p)).FzBuf + uintptr((*TJsonString)(unsafe.Pointer(p)).FnUsed+1))) = int8('u')
		*(*int8)(unsafe.Pointer((*TJsonString)(unsafe.Pointer(p)).FzBuf + uintptr((*TJsonString)(unsafe.Pointer(p)).FnUsed+2))) = int8('0')
		*(*int8)(unsafe.Pointer((*TJsonString)(unsafe.Pointer(p)).FzBuf + uintptr((*TJsonString)(unsafe.Pointer(p)).FnUsed+3))) = int8('0')
		*(*int8)(unsafe.Pointer((*TJsonString)(unsafe.Pointer(p)).FzBuf + uintptr((*TJsonString)(unsafe.Pointer(p)).FnUsed+4))) = *(*int8)(unsafe.Pointer(__ccgo_ts + 26599 + uintptr(int32(c)>>4)))
		*(*int8)(unsafe.Pointer((*TJsonString)(unsafe.Pointer(p)).FzBuf + uintptr((*TJsonString)(unsafe.Pointer(p)).FnUsed+5))) = *(*int8)(unsafe.Pointer(__ccgo_ts + 26599 + uintptr(int32(c)&15)))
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
		if sz == 0 || !(int32(_sqlite3CtypeMap[uint8(*(*int8)(unsafe.Pointer(z)))])&int32(2) != 0) {
			needQuote = int32(1)
		} else {
			i = uint32(0)
			for {
				if !(i < sz) {
					break
				}
				if !(int32(_sqlite3CtypeMap[uint8(*(*int8)(unsafe.Pointer(z + uintptr(i))))])&int32(6) != 0) {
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
		if int32(*(*int8)(unsafe.Pointer(zPath))) == 36 {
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
		if int32(*(*int8)(unsafe.Pointer(zRoot))) != 36 {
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
		if int32(*(*int8)(unsafe.Pointer(zRoot + 1))) == 0 {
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
		_jsonAppendChar(tls, bp, int8('['))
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
		if int32(*(*int8)(unsafe.Pointer(zPath))) == 36 {
			j = _jsonLookupStep(tls, p, uint32(0), zPath+1, uint32(0))
		} else {
			if flags&3 != 0 {
				_jsonStringInit(tls, bp, ctx)
				if Xsqlite3_value_type(tls, *(*uintptr)(unsafe.Pointer(argv + uintptr(i)*8))) == 1 {
					_jsonAppendRawNZ(tls, bp, __ccgo_ts+26857, uint32(1))
					if int32(*(*int8)(unsafe.Pointer(zPath))) == 45 {
						_jsonAppendRawNZ(tls, bp, __ccgo_ts+26859, uint32(1))
					}
					_jsonAppendRaw(tls, bp, zPath, uint32(nPath))
					_jsonAppendRawNZ(tls, bp, __ccgo_ts+5398, uint32(2))
				} else {
					if _jsonAllAlphanum(tls, zPath, nPath) != 0 {
						_jsonAppendRawNZ(tls, bp, __ccgo_ts+1767, uint32(1))
						_jsonAppendRaw(tls, bp, zPath, uint32(nPath))
					} else {
						if int32(*(*int8)(unsafe.Pointer(zPath))) == 91 && nPath >= 3 && int32(*(*int8)(unsafe.Pointer(zPath + uintptr(nPath-1)))) == 93 {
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
		_jsonAppendChar(tls, bp, int8(']'))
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
	if int32(*(*int8)(unsafe.Pointer(zPath))) == 0 {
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
						if int32(*(*int8)(unsafe.Pointer(zPath + uintptr(18446744073709551615)))) != 93 {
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
	if int32(*(*int8)(unsafe.Pointer(zPath))) == 46 {
		rawKey = int32(1)
		x = *(*Tu8)(unsafe.Pointer((*TJsonParse)(unsafe.Pointer(pParse)).FaBlob + uintptr(iRoot)))
		zPath = zPath + 1
		if int32(*(*int8)(unsafe.Pointer(zPath))) == 34 {
			zKey = zPath + 1
			i = uint32(1)
			for {
				if !(*(*int8)(unsafe.Pointer(zPath + uintptr(i))) != 0 && int32(*(*int8)(unsafe.Pointer(zPath + uintptr(i)))) != 34) {
					break
				}
				if int32(*(*int8)(unsafe.Pointer(zPath + uintptr(i)))) == 92 && int32(*(*int8)(unsafe.Pointer(zPath + uintptr(i+1)))) != 0 {
					i = i + 1
				}
				goto _1
			_1:
				;
				i = i + 1
			}
			nKey = i - 1
			if *(*int8)(unsafe.Pointer(zPath + uintptr(i))) != 0 {
				i = i + 1
			} else {
				return uint32(JSON_LOOKUP_PATHERROR)
			}
			rawKey = libc.BoolInt32(libc.Xmemchr(tls, zKey, int32('\\'), uint64(nKey)) == 0)
		} else {
			zKey = zPath
			i = uint32(0)
			for {
				if !(*(*int8)(unsafe.Pointer(zPath + uintptr(i))) != 0 && int32(*(*int8)(unsafe.Pointer(zPath + uintptr(i)))) != 46 && int32(*(*int8)(unsafe.Pointer(zPath + uintptr(i)))) != 91) {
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
		if int32(*(*int8)(unsafe.Pointer(zPath))) == 91 {
			kk = uint64(0)
			x = uint8(int32(*(*Tu8)(unsafe.Pointer((*TJsonParse)(unsafe.Pointer(pParse)).FaBlob + uintptr(iRoot)))) & 15)
			if int32(x) != 11 {
				return uint32(JSON_LOOKUP_NOTFOUND)
			}
			n = _jsonbPayloadSize(tls, unsafe.Pointer(pParse), iRoot, unsafe.Pointer(&sz))
			i = uint32(1)
			for int32(_sqlite3CtypeMap[uint8(*(*int8)(unsafe.Pointer(zPath + uintptr(i))))])&4 != 0 {
				if kk < 4294967295 {
					kk = kk*10 + uint64(*(*int8)(unsafe.Pointer(zPath + uintptr(i)))) - 48
				}
				i = i + 1
			}
			if i < 2 || int32(*(*int8)(unsafe.Pointer(zPath + uintptr(i)))) != 93 {
				if int32(*(*int8)(unsafe.Pointer(zPath + 1))) == 35 {
					kk = uint64(_jsonbArrayCount(tls, pParse, iRoot))
					i = uint32(2)
					if int32(*(*int8)(unsafe.Pointer(zPath + 2))) == 45 && int32(_sqlite3CtypeMap[uint8(*(*int8)(unsafe.Pointer(zPath + 3)))])&4 != 0 {
						nn = uint64(0)
						i = uint32(3)
						for cond := true; cond; cond = int32(_sqlite3CtypeMap[uint8(*(*int8)(unsafe.Pointer(zPath + uintptr(i))))])&4 != 0 {
							if nn < 4294967295 {
								nn = nn*10 + uint64(*(*int8)(unsafe.Pointer(zPath + uintptr(i)))) - 48
							}
							i = i + 1
						}
						if nn > kk {
							return uint32(JSON_LOOKUP_NOTFOUND)
						}
						kk = kk - nn
					}
					if int32(*(*int8)(unsafe.Pointer(zPath + uintptr(i)))) != 93 {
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

func _jsonObjectCompute(tls *libc.TLS, ctx uintptr, isFinal int32) {
	bp := tls.Alloc(144)
	defer tls.Free(144)
	var c int8
	var flags, inStr int32
	var i, j, v2, v3 Tu64
	var pOgStr, pStr uintptr
	var v8 Tsqlite3_destructor_type
	var _ TJsonString
	flags = int32(int64(Xsqlite3_user_data(tls, ctx)))
	pStr = Xsqlite3_aggregate_context(tls, ctx, 0)
	if pStr != 0 {
		pOgStr = pStr
		_jsonAppendRawNZ(tls, pOgStr, __ccgo_ts+27038, uint32(2))
		_jsonStringTrimOneChar(tls, pOgStr)
		(*TJsonString)(unsafe.Pointer(pStr)).FpCtx = ctx
		if (*TJsonString)(unsafe.Pointer(pStr)).FeErr != 0 {
			_jsonReturnString(tls, pStr, uintptr(0), uintptr(0))
			return
		}
		if int32(*(*int8)(unsafe.Pointer((*TJsonString)(unsafe.Pointer(pStr)).FzBuf))) != 123 {
			inStr = 0
			if !(isFinal != 0) {
				_jsonStringInit(tls, bp, ctx)
				_jsonAppendRawNZ(tls, bp, (*TJsonString)(unsafe.Pointer(pStr)).FzBuf, uint32((*TJsonString)(unsafe.Pointer(pStr)).FnUsed+1))
				pStr = bp
				if (*TJsonString)(unsafe.Pointer(pStr)).FeErr != 0 {
					_jsonReturnString(tls, pStr, uintptr(0), uintptr(0))
					return
				}
				_jsonStringTrimOneChar(tls, pStr)
			}
			*(*int8)(unsafe.Pointer((*TJsonString)(unsafe.Pointer(pStr)).FzBuf)) = int8('{')
			v2 = uint64(1)
			j = v2
			i = v2
			for {
				if !(i < (*TJsonString)(unsafe.Pointer(pStr)).FnUsed) {
					break
				}
				c = *(*int8)(unsafe.Pointer((*TJsonString)(unsafe.Pointer(pStr)).FzBuf + uintptr(i)))
				if int32(c) == 34 {
					inStr = libc.BoolInt32(!(inStr != 0))
					v2 = j
					j = j + 1
					*(*int8)(unsafe.Pointer((*TJsonString)(unsafe.Pointer(pStr)).FzBuf + uintptr(v2))) = int8('"')
				} else {
					if int32(c) == 92 {
						v2 = j
						j = j + 1
						*(*int8)(unsafe.Pointer((*TJsonString)(unsafe.Pointer(pStr)).FzBuf + uintptr(v2))) = int8('\\')
						v2 = j
						j = j + 1
						i = i + 1
						v3 = i
						*(*int8)(unsafe.Pointer((*TJsonString)(unsafe.Pointer(pStr)).FzBuf + uintptr(v2))) = *(*int8)(unsafe.Pointer((*TJsonString)(unsafe.Pointer(pStr)).FzBuf + uintptr(v3)))
					} else {
						if int32(c) == 64 && !(inStr != 0) {
							if int32(*(*int8)(unsafe.Pointer((*TJsonString)(unsafe.Pointer(pStr)).FzBuf + uintptr(i+1)))) == 44 {
								i = i + 1
							} else {
								if int32(*(*int8)(unsafe.Pointer((*TJsonString)(unsafe.Pointer(pStr)).FzBuf + uintptr(j-1)))) == 44 {
									j = j - 1
								}
							}
						} else {
							v2 = j
							j = j + 1
							*(*int8)(unsafe.Pointer((*TJsonString)(unsafe.Pointer(pStr)).FzBuf + uintptr(v2))) = c
						}
					}
				}
				goto _1
			_1:
				;
				i = i + 1
			}
			*(*int8)(unsafe.Pointer((*TJsonString)(unsafe.Pointer(pStr)).FzBuf + uintptr(j))) = 0
			(*TJsonString)(unsafe.Pointer(pStr)).FnUsed = j
		}
		if flags&16 != 0 {
			_jsonReturnStringAsBlob(tls, pStr)
			if isFinal != 0 {
				if !((*TJsonString)(unsafe.Pointer(pStr)).FbStatic != 0) {
					_sqlite3RCStrUnref(tls, (*TJsonString)(unsafe.Pointer(pStr)).FzBuf)
				}
			} else {
				_jsonStringTrimOneChar(tls, pOgStr)
			}
		} else {
			if isFinal != 0 {
				if (*TJsonString)(unsafe.Pointer(pStr)).FbStatic != 0 {
					v8 = uintptr(18446744073709551615)
				} else {
					v8 = __ccgo_fp(callback_sqlite3RCStrUnref())
				}
				Xsqlite3_result_text(tls, ctx, (*TJsonString)(unsafe.Pointer(pStr)).FzBuf, int32((*TJsonString)(unsafe.Pointer(pStr)).FnUsed), v8)
				(*TJsonString)(unsafe.Pointer(pStr)).FbStatic = uint8(1)
			} else {
				Xsqlite3_result_text(tls, ctx, (*TJsonString)(unsafe.Pointer(pStr)).FzBuf, int32((*TJsonString)(unsafe.Pointer(pStr)).FnUsed), uintptr(18446744073709551615))
				_jsonStringTrimOneChar(tls, pOgStr)
			}
		}
		if pStr != pOgStr {
			_jsonStringReset(tls, pStr)
		}
	} else {
		if flags&16 != 0 {
			Xsqlite3_result_blob(tls, ctx, uintptr(unsafe.Pointer(&_emptyObject1)), int32(1), uintptr(0))
		} else {
			Xsqlite3_result_text(tls, ctx, __ccgo_ts+27040, int32(2), uintptr(0))
		}
	}
	Xsqlite3_result_subtype(tls, ctx, uint32(JSON_SUBTYPE))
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
	_jsonAppendChar(tls, bp, int8('{'))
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
		_jsonAppendChar(tls, bp, int8(':'))
		_jsonAppendSqlValue(tls, bp, *(*uintptr)(unsafe.Pointer(argv + uintptr(i+1)*8)))
		goto _1
	_1:
		;
		i = i + 2
	}
	_jsonAppendChar(tls, bp, int8('}'))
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
			*(*int8)(unsafe.Pointer((*TJsonParse)(unsafe.Pointer(p)).FzJson + uintptr((*TJsonParse)(unsafe.Pointer(p)).FnJson))) = 0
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
	var c, x int8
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
	x = int8(*(*Tu8)(unsafe.Pointer((*TJsonParse)(unsafe.Pointer(pParse)).FaBlob + uintptr(i+n))))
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
		c = *(*int8)(unsafe.Pointer(z2 + uintptr(iIn)))
		if int32(c) == 92 {
			szEscape = _jsonUnescapeOneChar(tls, z2+uintptr(iIn), sz-iIn, unsafe.Pointer(&v))
			if v <= 127 {
				v20 = iOut
				iOut = iOut + 1
				*(*int8)(unsafe.Pointer(zOut + uintptr(v20))) = int8(v)
			} else {
				if v <= 2047 {
					v19 = iOut
					iOut = iOut + 1
					*(*int8)(unsafe.Pointer(zOut + uintptr(v19))) = int8(uint32(192) | v>>int32(6))
					v19 = iOut
					iOut = iOut + 1
					*(*int8)(unsafe.Pointer(zOut + uintptr(v19))) = int8(uint32(0x80) | v&63)
				} else {
					if v < 65536 {
						v19 = iOut
						iOut = iOut + 1
						*(*int8)(unsafe.Pointer(zOut + uintptr(v19))) = int8(uint32(0xe0) | v>>int32(12))
						v19 = iOut
						iOut = iOut + 1
						*(*int8)(unsafe.Pointer(zOut + uintptr(v19))) = int8(uint32(0x80) | v>>int32(6)&63)
						v19 = iOut
						iOut = iOut + 1
						*(*int8)(unsafe.Pointer(zOut + uintptr(v19))) = int8(uint32(0x80) | v&63)
					} else {
						if v == 629145 {
						} else {
							v19 = iOut
							iOut = iOut + 1
							*(*int8)(unsafe.Pointer(zOut + uintptr(v19))) = int8(uint32(0xf0) | v>>int32(18))
							v19 = iOut
							iOut = iOut + 1
							*(*int8)(unsafe.Pointer(zOut + uintptr(v19))) = int8(uint32(0x80) | v>>int32(12)&63)
							v19 = iOut
							iOut = iOut + 1
							*(*int8)(unsafe.Pointer(zOut + uintptr(v19))) = int8(uint32(0x80) | v>>int32(6)&63)
							v19 = iOut
							iOut = iOut + 1
							*(*int8)(unsafe.Pointer(zOut + uintptr(v19))) = int8(uint32(0x80) | v&63)
						}
					}
				}
			}
			iIn = iIn + (szEscape - 1)
		} else {
			v19 = iOut
			iOut = iOut + 1
			*(*int8)(unsafe.Pointer(zOut + uintptr(v19))) = c
		}
		goto _18
	_18:
		;
		iIn = iIn + 1
	}
	*(*int8)(unsafe.Pointer(zOut + uintptr(iOut))) = 0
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
		_jsonAppendChar(tls, pOut, int8('['))
		if j < iEnd {
			_jsonAppendChar(tls, pOut, int8('\n'))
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
			_jsonAppendChar(tls, pOut, int8('\n'))
			*(*Tu32)(unsafe.Add(pPretty, 28)) = *(*Tu32)(unsafe.Add(pPretty, 28)) - 1
			_jsonPrettyIndent(tls, pPretty)
		}
		_jsonAppendChar(tls, pOut, int8(']'))
		i = iEnd
	case int32(JSONB_OBJECT):
		j = i + n
		iEnd = j + sz
		_jsonAppendChar(tls, pOut, int8('{'))
		if j < iEnd {
			_jsonAppendChar(tls, pOut, int8('\n'))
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
			_jsonAppendChar(tls, pOut, int8('\n'))
			*(*Tu32)(unsafe.Add(pPretty, 28)) = *(*Tu32)(unsafe.Add(pPretty, 28)) - 1
			_jsonPrettyIndent(tls, pPretty)
		}
		_jsonAppendChar(tls, pOut, int8('}'))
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
	if int32(*(*int8)(unsafe.Pointer(zIn))) == 45 {
		_jsonAppendChar(tls, pOut, int8('-'))
		k = k + 1
	} else {
		if int32(*(*int8)(unsafe.Pointer(zIn))) == 43 {
			k = k + 1
		}
	}
	for {
		if !(k < sz) {
			break
		}
		if !(int32(_sqlite3CtypeMap[uint8(*(*int8)(unsafe.Pointer(zIn + uintptr(k))))])&int32(8) != 0) {
			v1 = pOut + 33
			*(*Tu8)(unsafe.Pointer(v1)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v1))) | int32(2))
			break
		} else {
			if u>>int32(60) != 0 {
				bOverflow = int32(1)
			} else {
				u = u*16 + uint64(_sqlite3HexToInt(tls, int32(*(*int8)(unsafe.Pointer(zIn + uintptr(k))))))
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
	if int32(*(*int8)(unsafe.Pointer(zIn1))) == 45 {
		_jsonAppendChar(tls, pOut, int8('-'))
		if sz <= 1 {
			goto malformed_jsonb
		}
		k1 = uint32(1)
	}
	if int32(*(*int8)(unsafe.Pointer(zIn1 + uintptr(k1)))) == 46 {
		_jsonAppendChar(tls, pOut, int8('0'))
	}
	for {
		if !(k1 < sz) {
			break
		}
		_jsonAppendChar(tls, pOut, *(*int8)(unsafe.Pointer(zIn1 + uintptr(k1))))
		if int32(*(*int8)(unsafe.Pointer(zIn1 + uintptr(k1)))) == 46 && (k1+1 == sz || !(int32(_sqlite3CtypeMap[uint8(*(*int8)(unsafe.Pointer(zIn1 + uintptr(k1+1))))])&int32(4) != 0)) {
			_jsonAppendChar(tls, pOut, int8('0'))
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
		*(*int8)(unsafe.Pointer((*TJsonString)(unsafe.Pointer(pOut)).FzBuf + uintptr((*TJsonString)(unsafe.Pointer(pOut)).FnUsed))) = int8('"')
		libc.Xmemcpy(tls, (*TJsonString)(unsafe.Pointer(pOut)).FzBuf+uintptr((*TJsonString)(unsafe.Pointer(pOut)).FnUsed)+1, (*TJsonParse)(unsafe.Pointer(pParse)).FaBlob+uintptr(i+n), uint64(sz))
		*(*int8)(unsafe.Pointer((*TJsonString)(unsafe.Pointer(pOut)).FzBuf + uintptr((*TJsonString)(unsafe.Pointer(pOut)).FnUsed+uint64(sz)+1))) = int8('"')
		*(*Tu64)(unsafe.Pointer(pOut + 24)) += uint64(sz + 2)
	}
	goto _16
_11:
	;
	sz2 = sz
	zIn2 = (*TJsonParse)(unsafe.Pointer(pParse)).FaBlob + uintptr(i+n)
	_jsonAppendChar(tls, pOut, int8('"'))
	for sz2 > 0 {
		k2 = uint32(0)
		for {
			if !(k2 < sz2 && (_jsonIsOk[uint8(*(*int8)(unsafe.Pointer(zIn2 + uintptr(k2))))] != 0 || int32(*(*int8)(unsafe.Pointer(zIn2 + uintptr(k2)))) == 39)) {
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
		if int32(*(*int8)(unsafe.Pointer(zIn2))) == 34 {
			_jsonAppendRawNZ(tls, pOut, __ccgo_ts+26762, uint32(2))
			zIn2 = zIn2 + 1
			sz2 = sz2 - 1
			continue
		}
		if int32(*(*int8)(unsafe.Pointer(zIn2))) <= 31 {
			if (*TJsonString)(unsafe.Pointer(pOut)).FnUsed+7 > (*TJsonString)(unsafe.Pointer(pOut)).FnAlloc && _jsonStringGrow(tls, pOut, uint32(7)) != 0 {
				break
			}
			_jsonAppendControlChar(tls, pOut, uint8(*(*int8)(unsafe.Pointer(zIn2))))
			zIn2 = zIn2 + 1
			sz2 = sz2 - 1
			continue
		}
		if sz2 < 2 {
			v1 = pOut + 33
			*(*Tu8)(unsafe.Pointer(v1)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v1))) | int32(2))
			break
		}
		switch int32(uint8(*(*int8)(unsafe.Pointer(zIn2 + 1)))) {
		case int32('\''):
			_jsonAppendChar(tls, pOut, int8('\''))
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
			if sz2 > 2 && int32(*(*int8)(unsafe.Pointer(zIn2 + 2))) == 10 {
				zIn2 = zIn2 + 1
				sz2 = sz2 - 1
			}
		case int32('\n'):
		case int32(0xe2):
			if sz2 < 4 || int32(0x80) != int32(uint8(*(*int8)(unsafe.Pointer(zIn2 + 2)))) || int32(0xa8) != int32(uint8(*(*int8)(unsafe.Pointer(zIn2 + 3)))) && int32(0xa9) != int32(uint8(*(*int8)(unsafe.Pointer(zIn2 + 3)))) {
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
	_jsonAppendChar(tls, pOut, int8('"'))
	goto _16
_12:
	;
	_jsonAppendString(tls, pOut, (*TJsonParse)(unsafe.Pointer(pParse)).FaBlob+uintptr(i+n), sz)
	goto _16
_13:
	;
	_jsonAppendChar(tls, pOut, int8('['))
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
		_jsonAppendChar(tls, pOut, int8(','))
	}
	(*TJsonParse)(unsafe.Pointer(pParse)).FiDepth = (*TJsonParse)(unsafe.Pointer(pParse)).FiDepth - 1
	if j > iEnd {
		v1 = pOut + 33
		*(*Tu8)(unsafe.Pointer(v1)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v1))) | int32(2))
	}
	if sz > 0 {
		_jsonStringTrimOneChar(tls, pOut)
	}
	_jsonAppendChar(tls, pOut, int8(']'))
	goto _16
_14:
	;
	x = 0
	_jsonAppendChar(tls, pOut, int8('{'))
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
		_jsonAppendChar(tls, pOut, int8(v30))
	}
	(*TJsonParse)(unsafe.Pointer(pParse)).FiDepth = (*TJsonParse)(unsafe.Pointer(pParse)).FiDepth - 1
	if x&1 != 0 || j > iEnd {
		v1 = pOut + 33
		*(*Tu8)(unsafe.Pointer(v1)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v1))) | int32(2))
	}
	if sz > 0 {
		_jsonStringTrimOneChar(tls, pOut)
	}
	_jsonAppendChar(tls, pOut, int8('}'))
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
	var c, cDelim int8
	var iBlob, iStart, iThis, j, k1, v46 Tu32
	var k, nn, op, x, v48 int32
	var opcode, seenE, t Tu8
	var z, v41 uintptr
	var v40 Tu16
	z = (*TJsonParse)(unsafe.Pointer(pParse)).FzJson
	goto json_parse_restart
json_parse_restart:
	;
	switch int32(uint8(*(*int8)(unsafe.Pointer(z + uintptr(i))))) {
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
			if int32(_sqlite3CtypeMap[uint8(*(*int8)(unsafe.Pointer(z + uintptr(j))))])&66 != 0 || int32(*(*int8)(unsafe.Pointer(z + uintptr(j)))) == 92 && _jsonIs4HexB(tls, z+uintptr(j+1), unsafe.Pointer(&op)) != 0 {
				k = int32(j + 1)
				for int32(_sqlite3CtypeMap[uint8(*(*int8)(unsafe.Pointer(z + uintptr(k))))])&70 != 0 && _json5Whitespace(tls, z+uintptr(k)) == 0 || int32(*(*int8)(unsafe.Pointer(z + uintptr(k)))) == 92 && _jsonIs4HexB(tls, z+uintptr(k+1), unsafe.Pointer(&op)) != 0 {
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
		if int32(*(*int8)(unsafe.Pointer(z + uintptr(j)))) == 58 {
			j = j + 1
		} else {
			if _jsonIsSpace[uint8(*(*int8)(unsafe.Pointer(z + uintptr(j))))] != 0 {
				for cond := true; cond; cond = _jsonIsSpace[uint8(*(*int8)(unsafe.Pointer(z + uintptr(j))))] != 0 {
					j = j + 1
				}
				if int32(*(*int8)(unsafe.Pointer(z + uintptr(j)))) == 58 {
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
		if int32(*(*int8)(unsafe.Pointer(z + uintptr(j)))) == 44 {
			goto _42
		} else {
			if int32(*(*int8)(unsafe.Pointer(z + uintptr(j)))) == 125 {
				break
			} else {
				if _jsonIsSpace[uint8(*(*int8)(unsafe.Pointer(z + uintptr(j))))] != 0 {
					j = j + (uint32(1) + uint32(libc.Xstrspn(tls, z+uintptr(j+1), uintptr(unsafe.Pointer(&_jsonSpaces)))))
					if int32(*(*int8)(unsafe.Pointer(z + uintptr(j)))) == 44 {
						goto _42
					} else {
						if int32(*(*int8)(unsafe.Pointer(z + uintptr(j)))) == 125 {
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
		if int32(*(*int8)(unsafe.Pointer(z + uintptr(j)))) == 44 {
			goto _45
		} else {
			if int32(*(*int8)(unsafe.Pointer(z + uintptr(j)))) == 93 {
				break
			} else {
				if _jsonIsSpace[uint8(*(*int8)(unsafe.Pointer(z + uintptr(j))))] != 0 {
					j = j + (uint32(1) + uint32(libc.Xstrspn(tls, z+uintptr(j+1), uintptr(unsafe.Pointer(&_jsonSpaces)))))
					if int32(*(*int8)(unsafe.Pointer(z + uintptr(j)))) == 44 {
						goto _45
					} else {
						if int32(*(*int8)(unsafe.Pointer(z + uintptr(j)))) == 93 {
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
	cDelim = *(*int8)(unsafe.Pointer(z + uintptr(i)))
	j = i + 1
	for int32(1) != 0 {
		if _jsonIsOk[uint8(*(*int8)(unsafe.Pointer(z + uintptr(j))))] != 0 {
			if !(_jsonIsOk[uint8(*(*int8)(unsafe.Pointer(z + uintptr(j+1))))] != 0) {
				j = j + 1
			} else {
				if !(_jsonIsOk[uint8(*(*int8)(unsafe.Pointer(z + uintptr(j+2))))] != 0) {
					j = j + 2
				} else {
					j = j + 3
					continue
				}
			}
		}
		c = *(*int8)(unsafe.Pointer(z + uintptr(j)))
		if int32(c) == int32(cDelim) {
			break
		} else {
			if int32(c) == 92 {
				j = j + 1
				v46 = j
				c = *(*int8)(unsafe.Pointer(z + uintptr(v46)))
				if int32(c) == 34 || int32(c) == 92 || int32(c) == 47 || int32(c) == 98 || int32(c) == 102 || int32(c) == 110 || int32(c) == 114 || int32(c) == 116 || int32(c) == 117 && _jsonIs4Hex(tls, z+uintptr(j+1)) != 0 {
					if int32(opcode) == 7 {
						opcode = uint8(JSONB_TEXTJ)
					}
				} else {
					if int32(c) == 39 || int32(c) == 118 || int32(c) == 10 || int32(c) == 48 && !(int32(_sqlite3CtypeMap[uint8(*(*int8)(unsafe.Pointer(z + uintptr(j+1))))])&int32(4) != 0) || int32(0xe2) == int32(uint8(c)) && int32(0x80) == int32(uint8(*(*int8)(unsafe.Pointer(z + uintptr(j+1))))) && (int32(0xa8) == int32(uint8(*(*int8)(unsafe.Pointer(z + uintptr(j+2))))) || int32(0xa9) == int32(uint8(*(*int8)(unsafe.Pointer(z + uintptr(j+2)))))) || int32(c) == 120 && _jsonIs2Hex(tls, z+uintptr(j+1)) != 0 {
						opcode = uint8(JSONB_TEXT5)
						(*TJsonParse)(unsafe.Pointer(pParse)).FhasNonstd = uint8(1)
					} else {
						if int32(c) == 13 {
							if int32(*(*int8)(unsafe.Pointer(z + uintptr(j+1)))) == 10 {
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
	if libc.Xstrncmp(tls, z+uintptr(i), __ccgo_ts+8252, uint64(4)) == 0 && !(int32(_sqlite3CtypeMap[uint8(*(*int8)(unsafe.Pointer(z + uintptr(i+4))))])&int32(6) != 0) {
		_jsonBlobAppendOneByte(tls, pParse, uint8(JSONB_TRUE))
		return int32(i + 4)
	}
	(*TJsonParse)(unsafe.Pointer(pParse)).FiErr = i
	return -int32(1)
_6:
	;
	if libc.Xstrncmp(tls, z+uintptr(i), __ccgo_ts+8257, uint64(5)) == 0 && !(int32(_sqlite3CtypeMap[uint8(*(*int8)(unsafe.Pointer(z + uintptr(i+5))))])&int32(6) != 0) {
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
	if int32(_sqlite3CtypeMap[uint8(*(*int8)(unsafe.Pointer(z + uintptr(i+1))))])&4 != 0 {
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
	c = *(*int8)(unsafe.Pointer(z + uintptr(i)))
	if int32(c) <= 48 {
		if int32(c) == 48 {
			if (int32(*(*int8)(unsafe.Pointer(z + uintptr(i+1)))) == 120 || int32(*(*int8)(unsafe.Pointer(z + uintptr(i+1)))) == 88) && int32(_sqlite3CtypeMap[uint8(*(*int8)(unsafe.Pointer(z + uintptr(i+2))))])&8 != 0 {
				(*TJsonParse)(unsafe.Pointer(pParse)).FhasNonstd = uint8(1)
				t = uint8(0x01)
				j = i + 3
				for {
					if !(int32(_sqlite3CtypeMap[uint8(*(*int8)(unsafe.Pointer(z + uintptr(j))))])&8 != 0) {
						break
					}
					goto _47
				_47:
					;
					j = j + 1
				}
				goto parse_number_finish
			} else {
				if int32(_sqlite3CtypeMap[uint8(*(*int8)(unsafe.Pointer(z + uintptr(i+1))))])&4 != 0 {
					(*TJsonParse)(unsafe.Pointer(pParse)).FiErr = i + 1
					return -int32(1)
				}
			}
		} else {
			if !(int32(_sqlite3CtypeMap[uint8(*(*int8)(unsafe.Pointer(z + uintptr(i+1))))])&int32(4) != 0) {
				if (int32(*(*int8)(unsafe.Pointer(z + uintptr(i+1)))) == 73 || int32(*(*int8)(unsafe.Pointer(z + uintptr(i+1)))) == 105) && Xsqlite3_strnicmp(tls, z+uintptr(i+1), __ccgo_ts+26660, int32(3)) == 0 {
					(*TJsonParse)(unsafe.Pointer(pParse)).FhasNonstd = uint8(1)
					if int32(*(*int8)(unsafe.Pointer(z + uintptr(i)))) == 45 {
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
				if int32(*(*int8)(unsafe.Pointer(z + uintptr(i+1)))) == 46 {
					(*TJsonParse)(unsafe.Pointer(pParse)).FhasNonstd = uint8(1)
					t = uint8(int32(t) | int32(1))
					goto parse_number_2
				}
				(*TJsonParse)(unsafe.Pointer(pParse)).FiErr = i
				return -int32(1)
			}
			if int32(*(*int8)(unsafe.Pointer(z + uintptr(i+1)))) == 48 {
				if int32(_sqlite3CtypeMap[uint8(*(*int8)(unsafe.Pointer(z + uintptr(i+2))))])&4 != 0 {
					(*TJsonParse)(unsafe.Pointer(pParse)).FiErr = i + 1
					return -int32(1)
				} else {
					if (int32(*(*int8)(unsafe.Pointer(z + uintptr(i+2)))) == 120 || int32(*(*int8)(unsafe.Pointer(z + uintptr(i+2)))) == 88) && int32(_sqlite3CtypeMap[uint8(*(*int8)(unsafe.Pointer(z + uintptr(i+3))))])&8 != 0 {
						(*TJsonParse)(unsafe.Pointer(pParse)).FhasNonstd = uint8(1)
						t = uint8(int32(t) | int32(1))
						j = i + 4
						for {
							if !(int32(_sqlite3CtypeMap[uint8(*(*int8)(unsafe.Pointer(z + uintptr(j))))])&8 != 0) {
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
		c = *(*int8)(unsafe.Pointer(z + uintptr(j)))
		if int32(_sqlite3CtypeMap[uint8(c)])&4 != 0 {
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
			if int32(*(*int8)(unsafe.Pointer(z + uintptr(j-1)))) < 48 {
				if int32(*(*int8)(unsafe.Pointer(z + uintptr(j-1)))) == 46 && j-2 >= i && int32(_sqlite3CtypeMap[uint8(*(*int8)(unsafe.Pointer(z + uintptr(j-2))))])&4 != 0 {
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
			c = *(*int8)(unsafe.Pointer(z + uintptr(j+1)))
			if int32(c) == 43 || int32(c) == 45 {
				j = j + 1
				c = *(*int8)(unsafe.Pointer(z + uintptr(j+1)))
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
	if int32(*(*int8)(unsafe.Pointer(z + uintptr(j-1)))) < 48 {
		if int32(*(*int8)(unsafe.Pointer(z + uintptr(j-1)))) == 46 && j-2 >= i && int32(_sqlite3CtypeMap[uint8(*(*int8)(unsafe.Pointer(z + uintptr(j-2))))])&4 != 0 {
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
	if int32(*(*int8)(unsafe.Pointer(z + uintptr(i)))) == 43 {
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
	if libc.Xstrncmp(tls, z+uintptr(i), __ccgo_ts+1718, uint64(4)) == 0 && !(int32(_sqlite3CtypeMap[uint8(*(*int8)(unsafe.Pointer(z + uintptr(i+4))))])&int32(6) != 0) {
		_jsonBlobAppendOneByte(tls, pParse, uint8(JSONB_NULL))
		return int32(i + 4)
	}
_38:
	;
	c = *(*int8)(unsafe.Pointer(z + uintptr(i)))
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
		if int32(_sqlite3CtypeMap[uint8(*(*int8)(unsafe.Pointer(z + uintptr(i+uint32(nn)))))])&6 != 0 {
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

func _sqlite3AlterFinishAddColumn(tls *libc.TLS, pParse uintptr, pColDef uintptr) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var db, pCol, pDflt, pNew, pTab, pVal, v, zCol, zDb, zEnd, zTab, v1 uintptr
	var iDb, r1, rc int32
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	if (*TParse)(unsafe.Pointer(pParse)).FnErr != 0 {
		return
	}
	pNew = (*TParse)(unsafe.Pointer(pParse)).FpNewTable
	iDb = _sqlite3SchemaToIndex(tls, db, (*TTable)(unsafe.Pointer(pNew)).FpSchema)
	zDb = (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb)*32))).FzDbSName
	zTab = (*TTable)(unsafe.Pointer(pNew)).FzName + 16
	pCol = (*TTable)(unsafe.Pointer(pNew)).FaCol + uintptr(int32((*TTable)(unsafe.Pointer(pNew)).FnCol)-1)*16
	pDflt = _sqlite3ColumnExpr(tls, pNew, pCol)
	pTab = _sqlite3FindTable(tls, db, zTab, zDb)
	if _sqlite3AuthCheck(tls, pParse, int32(SQLITE_ALTER_TABLE), zDb, (*TTable)(unsafe.Pointer(pTab)).FzName, uintptr(0)) != 0 {
		return
	}
	if int32((*TColumn)(unsafe.Pointer(pCol)).FcolFlags)&1 != 0 {
		_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+10389, 0)
		return
	}
	if (*TTable)(unsafe.Pointer(pNew)).FpIndex != 0 {
		_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+10421, 0)
		return
	}
	if _isRowidAlias(tls, pParse, pTab, (*TColumn)(unsafe.Pointer(pCol)).FzCnName, __ccgo_ts+10448) != 0 {
		return
	}
	if int32((*TColumn)(unsafe.Pointer(pCol)).FcolFlags)&96 == 0 {
		if pDflt != 0 && int32((*TExpr)(unsafe.Pointer((*TExpr)(unsafe.Pointer(pDflt)).FpLeft)).Fop) == 122 {
			pDflt = uintptr(0)
		}
		if (*Tsqlite3)(unsafe.Pointer(db)).Fflags&16384 != 0 && (*(*struct {
			FaddColOffset int32
			FpFKey        uintptr
			FpDfltList    uintptr
		})(unsafe.Pointer(pNew + 64))).FpFKey != 0 && pDflt != 0 {
			_sqlite3ErrorIfNotEmpty(tls, pParse, zDb, zTab, __ccgo_ts+10452)
		}
		if int32(uint32(*(*uint8)(unsafe.Pointer(pCol + 8))&0xf>>0)) != 0 && !(pDflt != 0) {
			_sqlite3ErrorIfNotEmpty(tls, pParse, zDb, zTab, __ccgo_ts+10511)
		}
		if pDflt != 0 {
			pVal = uintptr(0)
			rc = _sqlite3ValueFromExpr(tls, db, pDflt, uint8(SQLITE_UTF8), uint8(SQLITE_AFF_BLOB), unsafe.Pointer(&pVal))
			if rc != SQLITE_OK {
				return
			}
			if !(pVal != 0) {
				_sqlite3ErrorIfNotEmpty(tls, pParse, zDb, zTab, __ccgo_ts+10564)
			}
			_sqlite3ValueFree(tls, pVal)
		}
	} else {
		if int32((*TColumn)(unsafe.Pointer(pCol)).FcolFlags)&64 != 0 {
			_sqlite3ErrorIfNotEmpty(tls, pParse, zDb, zTab, __ccgo_ts+10610)
		}
	}
	zCol = _sqlite3DbStrNDup(tls, db, (*TToken)(unsafe.Pointer(pColDef)).Fz, uint64((*TToken)(unsafe.Pointer(pColDef)).Fn))
	if zCol != 0 {
		zEnd = zCol + uintptr((*TToken)(unsafe.Pointer(pColDef)).Fn-1)
		for zEnd > zCol && (int32(*(*int8)(unsafe.Pointer(zEnd))) == 59 || int32(_sqlite3CtypeMap[uint8(*(*int8)(unsafe.Pointer(zEnd)))])&1 != 0) {
			v1 = zEnd
			zEnd = zEnd - 1
			*(*int8)(unsafe.Pointer(v1)) = int8('\000')
		}
		_sqlite3NestedParse(tls, pParse, __ccgo_ts+10637, libc.VaList(bp+8, zDb, (*(*struct {
			FaddColOffset int32
			FpFKey        uintptr
			FpDfltList    uintptr
		})(unsafe.Pointer(pNew + 64))).FaddColOffset, zCol, (*(*struct {
			FaddColOffset int32
			FpFKey        uintptr
			FpDfltList    uintptr
		})(unsafe.Pointer(pNew + 64))).FaddColOffset, zTab))
		_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), zCol)
	}
	v = _sqlite3GetVdbe(tls, pParse)
	if v != 0 {
		r1 = _sqlite3GetTempReg(tls, pParse)
		_sqlite3VdbeAddOp3(tls, v, int32(OP_ReadCookie), iDb, r1, int32(BTREE_FILE_FORMAT))
		_sqlite3VdbeUsesBtree(tls, v, iDb)
		_sqlite3VdbeAddOp2(tls, v, int32(OP_AddImm), r1, -int32(2))
		_sqlite3VdbeAddOp2(tls, v, int32(OP_IfPos), r1, _sqlite3VdbeCurrentAddr(tls, v)+2)
		_sqlite3VdbeAddOp3(tls, v, int32(OP_SetCookie), iDb, int32(BTREE_FILE_FORMAT), int32(3))
		_sqlite3ReleaseTempReg(tls, pParse, r1)
		_renameReloadSchema(tls, pParse, iDb, uint16(INITFLAG_AlterAdd))
		if (*TTable)(unsafe.Pointer(pNew)).FpCheck != 0 || int32(uint32(*(*uint8)(unsafe.Pointer(pCol + 8))&0xf>>0)) != 0 && int32((*TColumn)(unsafe.Pointer(pCol)).FcolFlags)&96 != 0 || (*TTable)(unsafe.Pointer(pTab)).FtabFlags&65536 != 0 {
			libc.SetBitFieldPtr16Uint32(pParse+40, uint32(1), 5, 0x20)
			_sqlite3NestedParse(tls, pParse, __ccgo_ts+10783, libc.VaList(bp+8, zTab, zDb))
		}
	}
}

func _sqlite3UpsertDoUpdate(tls *libc.TLS, pParse uintptr, pUpsert uintptr, pTab uintptr, pIdx uintptr, iCur int32) {
	var db, pPk, pSrc, pTop, v uintptr
	var i, iDataCur, iPk, iStorage, k, nPk, regRowid int32
	v = (*TParse)(unsafe.Pointer(pParse)).FpVdbe
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	pTop = pUpsert
	iDataCur = (*TUpsert)(unsafe.Pointer(pUpsert)).FiDataCur
	pUpsert = _sqlite3UpsertOfIndex(tls, pTop, pIdx)
	if pIdx != 0 && iCur != iDataCur {
		if (*TTable)(unsafe.Pointer(pTab)).FtabFlags&128 == 0 {
			regRowid = _sqlite3GetTempReg(tls, pParse)
			_sqlite3VdbeAddOp2(tls, v, int32(OP_IdxRowid), iCur, regRowid)
			_sqlite3VdbeAddOp3(tls, v, int32(OP_SeekRowid), iDataCur, 0, regRowid)
			_sqlite3ReleaseTempReg(tls, pParse, regRowid)
		} else {
			pPk = _sqlite3PrimaryKeyIndex(tls, pTab)
			nPk = int32((*TIndex)(unsafe.Pointer(pPk)).FnKeyCol)
			iPk = (*TParse)(unsafe.Pointer(pParse)).FnMem + 1
			*(*int32)(unsafe.Pointer(pParse + 60)) += nPk
			i = 0
			for {
				if !(i < nPk) {
					break
				}
				k = _sqlite3TableColumnToIndex(tls, pIdx, int32(*(*Ti16)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pPk)).FaiColumn + uintptr(i)*2))))
				_sqlite3VdbeAddOp3(tls, v, int32(OP_Column), iCur, k, iPk+i)
				goto _1
			_1:
				;
				i = i + 1
			}
			i = _sqlite3VdbeAddOp4Int(tls, v, int32(OP_Found), iDataCur, 0, iPk, nPk)
			_sqlite3VdbeAddOp4(tls, v, int32(OP_Halt), int32(SQLITE_CORRUPT), int32(OE_Abort), 0, __ccgo_ts+13841, -int32(1))
			_sqlite3MayAbort(tls, pParse)
			_sqlite3VdbeJumpHere(tls, v, i)
		}
	}
	pSrc = _sqlite3SrcListDup(tls, db, (*TUpsert)(unsafe.Pointer(pTop)).FpUpsertSrc, 0)
	i = 0
	for {
		if !(i < int32((*TTable)(unsafe.Pointer(pTab)).FnCol)) {
			break
		}
		if int32((*(*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer(pTab)).FaCol + uintptr(i)*16))).Faffinity) == 69 {
			iStorage = (*TUpsert)(unsafe.Pointer(pTop)).FregData + int32(_sqlite3TableColumnToStorage(tls, pTab, int16(i)))
			_sqlite3VdbeAddOp1(tls, v, int32(OP_RealAffinity), iStorage)
		}
		goto _2
	_2:
		;
		i = i + 1
	}
	_sqlite3Update(tls, pParse, pSrc, _sqlite3ExprListDup(tls, db, (*TUpsert)(unsafe.Pointer(pUpsert)).FpUpsertSet, 0), _sqlite3ExprDup(tls, db, (*TUpsert)(unsafe.Pointer(pUpsert)).FpUpsertWhere, 0), int32(OE_Abort), uintptr(0), uintptr(0), pUpsert)
}

func _valueFromExpr(tls *libc.TLS, db uintptr, pExpr uintptr, enc Tu8, affinity Tu8, ppVal unsafe.Pointer, pCtx unsafe.Pointer) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var aff Tu8
	var nVal, negInt, op, rc, v1 int32
	var pLeft, pVal, zNeg, zVal, v3 uintptr
	var _ Ti64
	zVal = uintptr(0)
	pVal = uintptr(0)
	negInt = int32(1)
	zNeg = __ccgo_ts + 1732
	rc = SQLITE_OK
	for {
		v1 = int32((*TExpr)(unsafe.Pointer(pExpr)).Fop)
		op = v1
		if !(v1 == 173 || op == 181) {
			break
		}
		pExpr = (*TExpr)(unsafe.Pointer(pExpr)).FpLeft
	}
	if op == 176 {
		op = int32((*TExpr)(unsafe.Pointer(pExpr)).Fop2)
	}
	if op == 36 {
		aff = uint8(_sqlite3AffinityType(tls, *(*uintptr)(unsafe.Pointer(pExpr + 8)), uintptr(0)))
		rc = _valueFromExpr(tls, db, (*TExpr)(unsafe.Pointer(pExpr)).FpLeft, enc, aff, ppVal, pCtx)
		if *(*uintptr)(ppVal) != 0 {
			if int32((*Tsqlite3_value)(unsafe.Pointer(*(*uintptr)(ppVal))).Fflags)&1024 != 0 {
				v1 = _sqlite3VdbeMemExpandBlob(tls, *(*uintptr)(ppVal))
			} else {
				v1 = 0
			}
			rc = v1
			_sqlite3VdbeMemCast(tls, *(*uintptr)(ppVal), aff, enc)
			_sqlite3ValueApplyAffinity(tls, *(*uintptr)(ppVal), affinity, enc)
		}
		return rc
	}
	if op == 174 {
		pLeft = (*TExpr)(unsafe.Pointer(pExpr)).FpLeft
		if int32((*TExpr)(unsafe.Pointer(pLeft)).Fop) == 156 || int32((*TExpr)(unsafe.Pointer(pLeft)).Fop) == 154 {
			if (*TExpr)(unsafe.Pointer(pLeft)).Fflags&uint32(2048) != 0 || int32(*(*int8)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pLeft + 8))))) != 48 || int32(*(*int8)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pLeft + 8)) + 1)))&int32(-33) != 88 {
				pExpr = pLeft
				op = int32((*TExpr)(unsafe.Pointer(pExpr)).Fop)
				negInt = -int32(1)
				zNeg = __ccgo_ts + 5311
			}
		}
	}
	if op == 118 || op == 154 || op == 156 {
		pVal = _valueNew(tls, db, pCtx)
		if pVal == 0 {
			goto no_mem
		}
		if (*TExpr)(unsafe.Pointer(pExpr)).Fflags&uint32(2048) != 0 {
			_sqlite3VdbeMemSetInt64(tls, pVal, int64(*(*int32)(unsafe.Pointer(&(*TExpr)(unsafe.Pointer(pExpr)).Fu)))*int64(negInt))
		} else {
			if op == 156 && 0 == _sqlite3DecOrHexToI64(tls, *(*uintptr)(unsafe.Pointer(pExpr + 8)), bp) {
				_sqlite3VdbeMemSetInt64(tls, pVal, *(*Ti64)(unsafe.Pointer(bp))*int64(negInt))
			} else {
				zVal = _sqlite3MPrintf(tls, db, __ccgo_ts+5313, libc.VaList(bp+16, zNeg, *(*uintptr)(unsafe.Pointer(pExpr + 8))))
				if zVal == 0 {
					goto no_mem
				}
				_sqlite3ValueSetStr(tls, pVal, -int32(1), zVal, uint8(SQLITE_UTF8), __ccgo_fp(callback_sqlite3RowSetClear()))
			}
		}
		if int32(affinity) == 65 {
			if op == 154 {
				_sqlite3AtoF(tls, (*Tsqlite3_value)(unsafe.Pointer(pVal)).Fz, unsafe.Pointer(pVal))
				(*Tsqlite3_value)(unsafe.Pointer(pVal)).Fflags = uint16(MEM_Real)
			} else {
				if op == 156 {
					_sqlite3ValueApplyAffinity(tls, pVal, uint8(SQLITE_AFF_NUMERIC), uint8(SQLITE_UTF8))
				}
			}
		} else {
			_sqlite3ValueApplyAffinity(tls, pVal, affinity, uint8(SQLITE_UTF8))
		}
		if int32((*Tsqlite3_value)(unsafe.Pointer(pVal)).Fflags)&int32(44) != 0 {
			v3 = pVal + 20
			*(*Tu16)(unsafe.Pointer(v3)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v3))) & int32(-3))
		}
		if int32(enc) != 1 {
			rc = _sqlite3VdbeChangeEncoding(tls, pVal, int32(enc))
		}
	} else {
		if op == 174 {
			if SQLITE_OK == _valueFromExpr(tls, db, (*TExpr)(unsafe.Pointer(pExpr)).FpLeft, enc, affinity, unsafe.Pointer(&pVal), pCtx) && pVal != 0 {
				_sqlite3VdbeMemNumerify(tls, pVal)
				if int32((*Tsqlite3_value)(unsafe.Pointer(pVal)).Fflags)&8 != 0 {
					*(*float64)(unsafe.Pointer(pVal)) = -*(*float64)(unsafe.Pointer(pVal))
				} else {
					if *(*Ti64)(unsafe.Pointer(pVal)) == int64(-9223372036854775808) {
						*(*float64)(unsafe.Pointer(pVal)) = -float64(int64(-9223372036854775808))
						(*Tsqlite3_value)(unsafe.Pointer(pVal)).Fflags = uint16(int32((*Tsqlite3_value)(unsafe.Pointer(pVal)).Fflags)&int32(-3520) | 8)
					} else {
						*(*Ti64)(unsafe.Pointer(pVal)) = -*(*Ti64)(unsafe.Pointer(pVal))
					}
				}
				_sqlite3ValueApplyAffinity(tls, pVal, affinity, enc)
			}
		} else {
			if op == 122 {
				pVal = _valueNew(tls, db, pCtx)
				if pVal == 0 {
					goto no_mem
				}
				_sqlite3VdbeMemSetNull(tls, pVal)
			} else {
				if op == 155 {
					pVal = _valueNew(tls, db, pCtx)
					if !(pVal != 0) {
						goto no_mem
					}
					zVal = *(*uintptr)(unsafe.Pointer(pExpr + 8)) + 2
					nVal = _sqlite3Strlen30(tls, zVal) - 1
					_sqlite3VdbeMemSetStr(tls, pVal, _sqlite3HexToBlob(tls, db, zVal, nVal), int64(nVal/2), uint8(0), __ccgo_fp(callback_sqlite3RowSetClear()))
				} else {
					if op == 172 && pCtx != nil {
						rc = _valueFromFunction(tls, db, pExpr, enc, affinity, unsafe.Pointer(&pVal), pCtx)
					} else {
						if op == 171 {
							pVal = _valueNew(tls, db, pCtx)
							if pVal != 0 {
								(*Tsqlite3_value)(unsafe.Pointer(pVal)).Fflags = uint16(MEM_Int)
								*(*Ti64)(unsafe.Pointer(pVal)) = libc.BoolInt64(int32(*(*int8)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pExpr + 8)) + 4))) == 0)
								_sqlite3ValueApplyAffinity(tls, pVal, affinity, enc)
							}
						}
					}
				}
			}
		}
	}
	*(*uintptr)(ppVal) = pVal
	return rc
	goto no_mem
no_mem:
	;
	if pCtx == nil || (*TParse)(unsafe.Pointer(*(*uintptr)(pCtx))).FnErr == 0 {
		_sqlite3OomFault(tls, db)
	}
	_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), zVal)
	if pCtx == nil {
		_sqlite3ValueFree(tls, pVal)
	}
	return int32(SQLITE_NOMEM)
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
		for _jsonIsSpace[uint8(*(*int8)(unsafe.Pointer(zJson + uintptr(i))))] != 0 {
			i = i + 1
		}
		if *(*int8)(unsafe.Pointer(zJson + uintptr(i))) != 0 {
			i = i + _json5Whitespace(tls, zJson+uintptr(i))
			if *(*int8)(unsafe.Pointer(zJson + uintptr(i))) != 0 {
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

func _allocateIndexInfo(tls *libc.TLS, pWInfo uintptr, pWC uintptr, mUnusable TBitmask, pSrc uintptr, pmNoOmit unsafe.Pointer) (r uintptr) {
	var bSortByGroup, eDistinct, i, iCol, j, n, nLast, nOrderBy, nTerm, v10 int32
	var mNoOmit, op Tu16
	var p, pE2, pExpr, pExpr1, pHidden, pIdxCons, pIdxInfo, pIdxOrderBy, pOrderBy, pParse, pPk, pTab, pTerm, pUsage, zColl, v3 uintptr
	var v12 uint32
	var v7 bool
	pParse = (*TWhereInfo)(unsafe.Pointer(pWInfo)).FpParse
	mNoOmit = uint16(0)
	eDistinct = 0
	pOrderBy = (*TWhereInfo)(unsafe.Pointer(pWInfo)).FpOrderBy
	pTab = (*TSrcItem)(unsafe.Pointer(pSrc)).FpSTab
	p = pWC
	nTerm = int32(0)
	for {
		if !(p != 0) {
			break
		}
		i = 0
		pTerm = (*TWhereClause)(unsafe.Pointer(p)).Fa
		for {
			if !(i < (*TWhereClause)(unsafe.Pointer(p)).FnTerm) {
				break
			}
			v3 = pTerm + 18
			*(*Tu16)(unsafe.Pointer(v3)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v3))) & int32(-65))
			if (*TWhereTerm)(unsafe.Pointer(pTerm)).FleftCursor != (*TSrcItem)(unsafe.Pointer(pSrc)).FiCursor {
				goto _2
			}
			if (*TWhereTerm)(unsafe.Pointer(pTerm)).FprereqRight&mUnusable != 0 {
				goto _2
			}
			if int32((*TWhereTerm)(unsafe.Pointer(pTerm)).FeOperator)&int32(-2049) == 0 {
				goto _2
			}
			if int32((*TWhereTerm)(unsafe.Pointer(pTerm)).FwtFlags)&128 != 0 {
				goto _2
			}
			if int32((*TSrcItem)(unsafe.Pointer(pSrc)).Ffg.Fjointype)&int32(88) != 0 && !(_constraintCompatibleWithOuterJoin(tls, pTerm, pSrc) != 0) {
				goto _2
			}
			nTerm = nTerm + 1
			v3 = pTerm + 18
			*(*Tu16)(unsafe.Pointer(v3)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v3))) | int32(64))
			goto _2
		_2:
			;
			i = i + 1
			pTerm += 56
		}
		goto _1
	_1:
		;
		p = (*TWhereClause)(unsafe.Pointer(p)).FpOuter
	}
	nOrderBy = 0
	if pOrderBy != 0 {
		n = (*TExprList)(unsafe.Pointer(pOrderBy)).FnExpr
		i = 0
		for {
			if !(i < n) {
				break
			}
			pExpr = (*(*TExprList_item)(unsafe.Pointer(pOrderBy + 8 + uintptr(i)*32))).FpExpr
			if _sqlite3ExprIsConstant(tls, uintptr(0), pExpr) != 0 {
				goto _5
			}
			if int32((*(*TExprList_item)(unsafe.Pointer(pOrderBy + 8 + uintptr(i)*32))).Ffg.FsortFlags)&2 != 0 {
				break
			}
			if int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 168 && (*TExpr)(unsafe.Pointer(pExpr)).FiTable == (*TSrcItem)(unsafe.Pointer(pSrc)).FiCursor {
				goto _5
			}
			if v7 = int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 114; v7 {
				v3 = (*TExpr)(unsafe.Pointer(pExpr)).FpLeft
				pE2 = v3
			}
			if v7 && int32((*TExpr)(unsafe.Pointer(v3)).Fop) == 168 && (*TExpr)(unsafe.Pointer(pE2)).FiTable == (*TSrcItem)(unsafe.Pointer(pSrc)).FiCursor {
				(*TExpr)(unsafe.Pointer(pExpr)).FiColumn = (*TExpr)(unsafe.Pointer(pE2)).FiColumn
				if int32((*TExpr)(unsafe.Pointer(pE2)).FiColumn) < 0 {
					goto _5
				}
				zColl = _sqlite3ColumnColl(tls, (*TTable)(unsafe.Pointer(pTab)).FaCol+uintptr((*TExpr)(unsafe.Pointer(pE2)).FiColumn)*16)
				if zColl == 0 {
					zColl = uintptr(unsafe.Pointer(&_sqlite3StrBINARY))
				}
				if Xsqlite3_stricmp(tls, *(*uintptr)(unsafe.Pointer(pExpr + 8)), zColl) == 0 {
					goto _5
				}
			}
			break
			goto _5
		_5:
			;
			i = i + 1
		}
		if i == n {
			bSortByGroup = libc.BoolInt32(int32((*TWhereInfo)(unsafe.Pointer(pWInfo)).FwctrlFlags)&512 != 0)
			nOrderBy = n
			if int32((*TWhereInfo)(unsafe.Pointer(pWInfo)).FwctrlFlags)&128 != 0 && !(int32(*(*uint32)(unsafe.Pointer(pSrc + 24 + 4))&0x8000>>15) != 0) {
				eDistinct = int32(2) + bSortByGroup
			} else {
				if int32((*TWhereInfo)(unsafe.Pointer(pWInfo)).FwctrlFlags)&64 != 0 {
					eDistinct = int32(1) - bSortByGroup
				} else {
					if int32((*TWhereInfo)(unsafe.Pointer(pWInfo)).FwctrlFlags)&256 != 0 {
						eDistinct = int32(3)
					}
				}
			}
		}
	}
	pIdxInfo = _sqlite3DbMallocZero(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, uint64(uint64(96)+uint64(20)*uint64(nTerm)+uint64(8)*uint64(nOrderBy)+(uint64(32)+uint64(nTerm)*8)))
	if pIdxInfo == 0 {
		_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+1702, 0)
		return uintptr(0)
	}
	pHidden = pIdxInfo + 1*96
	pIdxCons = pHidden + 32 + uintptr(nTerm)*8
	pIdxOrderBy = pIdxCons + uintptr(nTerm)*12
	pUsage = pIdxOrderBy + uintptr(nOrderBy)*8
	(*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FaConstraint = pIdxCons
	(*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FaOrderBy = pIdxOrderBy
	(*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FaConstraintUsage = pUsage
	(*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FcolUsed = uint64(int64((*TSrcItem)(unsafe.Pointer(pSrc)).FcolUsed))
	if libc.BoolInt32((*TTable)(unsafe.Pointer(pTab)).FtabFlags&128 == 0) == 0 {
		pPk = _sqlite3PrimaryKeyIndex(tls, pTab)
		i = 0
		for {
			if !(i < int32((*TIndex)(unsafe.Pointer(pPk)).FnKeyCol)) {
				break
			}
			iCol = int32(*(*Ti16)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pPk)).FaiColumn + uintptr(i)*2)))
			if iCol >= int32(63) {
				iCol = int32(63)
			}
			*(*Tsqlite3_uint64)(unsafe.Pointer(pIdxInfo + 88)) |= uint64(1) << iCol
			goto _8
		_8:
			;
			i = i + 1
		}
	}
	(*THiddenIndexInfo)(unsafe.Pointer(pHidden)).FpWC = pWC
	(*THiddenIndexInfo)(unsafe.Pointer(pHidden)).FpParse = pParse
	(*THiddenIndexInfo)(unsafe.Pointer(pHidden)).FeDistinct = eDistinct
	(*THiddenIndexInfo)(unsafe.Pointer(pHidden)).FmIn = uint32(0)
	p = pWC
	v10 = int32(0)
	j = v10
	i = v10
	for {
		if !(p != 0) {
			break
		}
		nLast = i + (*TWhereClause)(unsafe.Pointer(p)).FnTerm
		pTerm = (*TWhereClause)(unsafe.Pointer(p)).Fa
		for {
			if !(i < nLast) {
				break
			}
			if int32((*TWhereTerm)(unsafe.Pointer(pTerm)).FwtFlags)&64 == 0 {
				goto _11
			}
			(*(*Tsqlite3_index_constraint)(unsafe.Pointer(pIdxCons + uintptr(j)*12))).FiColumn = (*(*struct {
				FleftColumn int32
				FiField     int32
			})(unsafe.Pointer(pTerm + 32))).FleftColumn
			(*(*Tsqlite3_index_constraint)(unsafe.Pointer(pIdxCons + uintptr(j)*12))).FiTermOffset = i
			op = uint16(int32((*TWhereTerm)(unsafe.Pointer(pTerm)).FeOperator) & 16383)
			if int32(op) == 1 {
				if int32((*TWhereTerm)(unsafe.Pointer(pTerm)).FwtFlags)&32768 == 0 {
					if j <= 31 {
						v12 = uint32(1) << j
					} else {
						v12 = uint32(0)
					}
					*(*Tu32)(unsafe.Pointer(pHidden + 20)) |= v12
				}
				op = uint16(WO_EQ)
			}
			if int32(op) == 64 {
				(*(*Tsqlite3_index_constraint)(unsafe.Pointer(pIdxCons + uintptr(j)*12))).Fop = (*TWhereTerm)(unsafe.Pointer(pTerm)).FeMatchOp
			} else {
				if int32(op)&int32(384) != 0 {
					if int32(op) == 256 {
						(*(*Tsqlite3_index_constraint)(unsafe.Pointer(pIdxCons + uintptr(j)*12))).Fop = uint8(SQLITE_INDEX_CONSTRAINT_ISNULL)
					} else {
						(*(*Tsqlite3_index_constraint)(unsafe.Pointer(pIdxCons + uintptr(j)*12))).Fop = uint8(SQLITE_INDEX_CONSTRAINT_IS)
					}
				} else {
					(*(*Tsqlite3_index_constraint)(unsafe.Pointer(pIdxCons + uintptr(j)*12))).Fop = uint8(op)
					if int32(op)&int32(60) != 0 && _sqlite3ExprIsVector(tls, (*TExpr)(unsafe.Pointer((*TWhereTerm)(unsafe.Pointer(pTerm)).FpExpr)).FpRight) != 0 {
						if j < 16 {
							mNoOmit = uint16(int32(mNoOmit) | int32(1)<<j)
						}
						if int32(op) == int32(16) {
							(*(*Tsqlite3_index_constraint)(unsafe.Pointer(pIdxCons + uintptr(j)*12))).Fop = uint8(8)
						}
						if int32(op) == int32(4) {
							(*(*Tsqlite3_index_constraint)(unsafe.Pointer(pIdxCons + uintptr(j)*12))).Fop = uint8(32)
						}
					}
				}
			}
			j = j + 1
			goto _11
		_11:
			;
			i = i + 1
			pTerm += 56
		}
		goto _9
	_9:
		;
		p = (*TWhereClause)(unsafe.Pointer(p)).FpOuter
	}
	(*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FnConstraint = j
	v10 = int32(0)
	j = v10
	i = v10
	for {
		if !(i < nOrderBy) {
			break
		}
		pExpr1 = (*(*TExprList_item)(unsafe.Pointer(pOrderBy + 8 + uintptr(i)*32))).FpExpr
		if _sqlite3ExprIsConstant(tls, uintptr(0), pExpr1) != 0 {
			goto _13
		}
		(*(*Tsqlite3_index_orderby)(unsafe.Pointer(pIdxOrderBy + uintptr(j)*8))).FiColumn = int32((*TExpr)(unsafe.Pointer(pExpr1)).FiColumn)
		(*(*Tsqlite3_index_orderby)(unsafe.Pointer(pIdxOrderBy + uintptr(j)*8))).Fdesc = uint8(int32((*(*TExprList_item)(unsafe.Pointer(pOrderBy + 8 + uintptr(i)*32))).Ffg.FsortFlags) & 1)
		j = j + 1
		goto _13
	_13:
		;
		i = i + 1
	}
	(*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FnOrderBy = j
	*(*Tu16)(pmNoOmit) = mNoOmit
	return pIdxInfo
}

func _whereLoopAddAll(tls *libc.TLS, pBuilder unsafe.Pointer) (r int32) {
	var bFirstPastRJ, hasRightCrossJoin, i, iTab, rc int32
	var db, p, pEnd, pItem, pNew, pTabList, pTerm, pWC, pWInfo uintptr
	var mPrereq, mPrior, mUnusable TBitmask
	pWInfo = *(*uintptr)(pBuilder)
	mPrereq = uint64(0)
	mPrior = uint64(0)
	pTabList = (*TWhereInfo)(unsafe.Pointer(pWInfo)).FpTabList
	pEnd = pTabList + 8 + uintptr((*TWhereInfo)(unsafe.Pointer(pWInfo)).FnLevel)*80
	db = (*TParse)(unsafe.Pointer((*TWhereInfo)(unsafe.Pointer(pWInfo)).FpParse)).Fdb
	rc = SQLITE_OK
	bFirstPastRJ = 0
	hasRightCrossJoin = 0
	pNew = *(*uintptr)(unsafe.Add(pBuilder, 16))
	*(*uint32)(unsafe.Add(pBuilder, 48)) = uint32(SQLITE_QUERY_PLANNER_LIMIT)
	iTab = 0
	pItem = pTabList + 8
	for {
		if !(pItem < pEnd) {
			break
		}
		mUnusable = uint64(0)
		(*TWhereLoop)(unsafe.Pointer(pNew)).FiTab = uint8(iTab)
		*(*uint32)(unsafe.Add(pBuilder, 48)) += uint32(SQLITE_QUERY_PLANNER_LIMIT_INCR)
		(*TWhereLoop)(unsafe.Pointer(pNew)).FmaskSelf = _sqlite3WhereGetMask(tls, pWInfo+592, (*TSrcItem)(unsafe.Pointer(pItem)).FiCursor)
		if bFirstPastRJ != 0 || int32((*TSrcItem)(unsafe.Pointer(pItem)).Ffg.Fjointype)&int32(98) != 0 {
			if int32((*TSrcItem)(unsafe.Pointer(pItem)).Ffg.Fjointype)&int32(66) != 0 {
				hasRightCrossJoin = int32(1)
			}
			mPrereq = mPrereq | mPrior
			bFirstPastRJ = libc.BoolInt32(int32((*TSrcItem)(unsafe.Pointer(pItem)).Ffg.Fjointype)&16 != 0)
		} else {
			if int32(*(*uint32)(unsafe.Pointer(pItem + 24 + 4))&0x40000>>18) != 0 {
				pWC = pWInfo + 104
				i = (*TWhereClause)(unsafe.Pointer(pWC)).FnBase
				pTerm = (*TWhereClause)(unsafe.Pointer(pWC)).Fa
				for {
					if !(i > 0) {
						break
					}
					if (*TWhereLoop)(unsafe.Pointer(pNew)).FmaskSelf&(*TWhereTerm)(unsafe.Pointer(pTerm)).FprereqAll != 0 {
						mPrereq = mPrereq | (*TWhereTerm)(unsafe.Pointer(pTerm)).FprereqAll&((*TWhereLoop)(unsafe.Pointer(pNew)).FmaskSelf-1)
					}
					goto _2
				_2:
					;
					i = i - 1
					pTerm += 56
				}
			} else {
				if !(hasRightCrossJoin != 0) {
					mPrereq = uint64(0)
				}
			}
		}
		if int32((*TTable)(unsafe.Pointer((*TSrcItem)(unsafe.Pointer(pItem)).FpSTab)).FeTabType) == 1 {
			p = pItem + 1*80
			for {
				if !(p < pEnd) {
					break
				}
				if int32((*TSrcItem)(unsafe.Pointer(p)).Ffg.Fjointype)&int32(34) != 0 {
					mUnusable = mUnusable | _sqlite3WhereGetMask(tls, pWInfo+592, (*TSrcItem)(unsafe.Pointer(p)).FiCursor)
				}
				goto _3
			_3:
				;
				p += 80
			}
			rc = _whereLoopAddVirtual(tls, pBuilder, mPrereq, mUnusable)
		} else {
			rc = _whereLoopAddBtree(tls, pBuilder, mPrereq)
		}
		if rc == SQLITE_OK && (*TWhereClause)(unsafe.Pointer(*(*uintptr)(unsafe.Add(pBuilder, 8)))).FhasOr != 0 {
			rc = _whereLoopAddOr(tls, pBuilder, mPrereq, mUnusable)
		}
		mPrior = mPrior | (*TWhereLoop)(unsafe.Pointer(pNew)).FmaskSelf
		if rc != 0 || (*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed != 0 {
			if rc == 101 {
				Xsqlite3_log(tls, int32(SQLITE_WARNING), __ccgo_ts+24217, 0)
				rc = SQLITE_OK
			} else {
				break
			}
		}
		goto _1
	_1:
		;
		iTab = iTab + 1
		pItem += 80
	}
	_whereLoopClear(tls, db, pNew)
	return rc
}

func _whereLoopAddVirtualOne(tls *libc.TLS, pBuilder unsafe.Pointer, mPrereq TBitmask, mUsable TBitmask, mExclude Tu16, pIdxInfo uintptr, mNoOmit Tu16, pbIn unsafe.Pointer, pbRetryLimit unsafe.Pointer) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var i, iTerm, j, mxTerm, nConstraint, rc, v3 int32
	var pHidden, pIdxCons, pNew, pParse, pSrc, pTerm, pTerm1, pUsage, pWC, v4 uintptr
	var v5 bool
	var v7 uint32
	pWC = *(*uintptr)(unsafe.Add(pBuilder, 8))
	pHidden = pIdxInfo + 1*96
	pUsage = (*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FaConstraintUsage
	rc = SQLITE_OK
	pNew = *(*uintptr)(unsafe.Add(pBuilder, 16))
	pParse = (*TWhereInfo)(unsafe.Pointer(*(*uintptr)(pBuilder))).FpParse
	pSrc = (*TWhereInfo)(unsafe.Pointer(*(*uintptr)(pBuilder))).FpTabList + 8 + uintptr((*TWhereLoop)(unsafe.Pointer(pNew)).FiTab)*80
	nConstraint = (*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FnConstraint
	*(*int32)(pbIn) = 0
	(*TWhereLoop)(unsafe.Pointer(pNew)).Fprereq = mPrereq
	pIdxCons = *(*uintptr)(unsafe.Pointer(pIdxInfo + 8))
	i = 0
	for {
		if !(i < nConstraint) {
			break
		}
		pTerm = _termFromWhereClause(tls, pWC, (*Tsqlite3_index_constraint)(unsafe.Pointer(pIdxCons)).FiTermOffset)
		(*Tsqlite3_index_constraint)(unsafe.Pointer(pIdxCons)).Fusable = uint8(0)
		if (*TWhereTerm)(unsafe.Pointer(pTerm)).FprereqRight&mUsable == (*TWhereTerm)(unsafe.Pointer(pTerm)).FprereqRight && int32((*TWhereTerm)(unsafe.Pointer(pTerm)).FeOperator)&int32(mExclude) == 0 && (pbRetryLimit != nil || !(_isLimitTerm(tls, pTerm) != 0)) {
			(*Tsqlite3_index_constraint)(unsafe.Pointer(pIdxCons)).Fusable = uint8(1)
		}
		goto _1
	_1:
		;
		i = i + 1
		pIdxCons += 12
	}
	libc.Xmemset(tls, pUsage, 0, uint64(8)*uint64(nConstraint))
	(*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FidxStr = uintptr(0)
	(*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FidxNum = 0
	(*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).ForderByConsumed = 0
	(*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FestimatedCost = libc.Float64FromFloat64(1e+99) / libc.Float64FromInt32(2)
	(*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FestimatedRows = int64(25)
	(*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FidxFlags = 0
	(*THiddenIndexInfo)(unsafe.Pointer(pHidden)).FmHandleIn = uint32(0)
	rc = _vtabBestIndex(tls, pParse, (*TSrcItem)(unsafe.Pointer(pSrc)).FpSTab, pIdxInfo)
	if rc != 0 {
		if rc == 19 {
			_freeIdxStr(tls, pIdxInfo)
			return SQLITE_OK
		}
		return rc
	}
	mxTerm = -int32(1)
	libc.Xmemset(tls, (*TWhereLoop)(unsafe.Pointer(pNew)).FaLTerm, 0, uint64(8)*uint64(nConstraint))
	*(*[24]byte)(unsafe.Pointer(pNew + 24)) = [24]byte{}
	pIdxCons = *(*uintptr)(unsafe.Pointer(pIdxInfo + 8))
	i = 0
	for {
		if !(i < nConstraint) {
			break
		}
		v3 = (*(*Tsqlite3_index_constraint_usage)(unsafe.Pointer(pUsage + uintptr(i)*8))).FargvIndex - int32(1)
		iTerm = v3
		if v3 >= 0 {
			j = (*Tsqlite3_index_constraint)(unsafe.Pointer(pIdxCons)).FiTermOffset
			if v5 = iTerm >= nConstraint || j < 0; !v5 {
				v4 = _termFromWhereClause(tls, pWC, j)
				pTerm1 = v4
			}
			if v5 || v4 == 0 || *(*uintptr)(unsafe.Pointer((*TWhereLoop)(unsafe.Pointer(pNew)).FaLTerm + uintptr(iTerm)*8)) != 0 || int32((*Tsqlite3_index_constraint)(unsafe.Pointer(pIdxCons)).Fusable) == 0 {
				_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+24191, libc.VaList(bp+8, (*TTable)(unsafe.Pointer((*TSrcItem)(unsafe.Pointer(pSrc)).FpSTab)).FzName))
				_freeIdxStr(tls, pIdxInfo)
				return int32(SQLITE_ERROR)
			}
			*(*TBitmask)(unsafe.Pointer(pNew)) |= (*TWhereTerm)(unsafe.Pointer(pTerm1)).FprereqRight
			*(*uintptr)(unsafe.Pointer((*TWhereLoop)(unsafe.Pointer(pNew)).FaLTerm + uintptr(iTerm)*8)) = pTerm1
			if iTerm > mxTerm {
				mxTerm = iTerm
			}
			if (*(*Tsqlite3_index_constraint_usage)(unsafe.Pointer(pUsage + uintptr(i)*8))).Fomit != 0 {
				if i < 16 && int32(1)<<i&int32(mNoOmit) == 0 {
					v4 = pNew + 24 + 6
					*(*Tu16)(unsafe.Pointer(v4)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v4))) | int32(1)<<iTerm)
				} else {
				}
				if int32((*TWhereTerm)(unsafe.Pointer(pTerm1)).FeMatchOp) == 74 {
					libc.SetBitFieldPtr8Uint32(pNew+24+4, uint32(1), 1, 0x2)
				}
			}
			if i <= 31 {
				v7 = uint32(1) << i
			} else {
				v7 = uint32(0)
			}
			if v7&(*THiddenIndexInfo)(unsafe.Pointer(pHidden)).FmHandleIn != 0 {
				(*(*struct {
					FidxNum    int32
					F__ccgo4   uint8
					FisOrdered Ti8
					FomitMask  Tu16
					FidxStr    uintptr
					FmHandleIn Tu32
				})(unsafe.Pointer(pNew + 24))).FmHandleIn |= uint32(1) << iTerm
			} else {
				if int32((*TWhereTerm)(unsafe.Pointer(pTerm1)).FeOperator)&1 != 0 {
					(*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).ForderByConsumed = 0
					*(*int32)(unsafe.Pointer(pIdxInfo + 80)) &= int32(-2)
					*(*int32)(pbIn) = int32(1)
				}
			}
			if _isLimitTerm(tls, pTerm1) != 0 && (*(*int32)(pbIn) != 0 || !(_allConstraintsUsed(tls, pUsage, i) != 0)) {
				_freeIdxStr(tls, pIdxInfo)
				*(*int32)(pbRetryLimit) = int32(1)
				return SQLITE_OK
			}
		}
		goto _2
	_2:
		;
		i = i + 1
		pIdxCons += 12
	}
	(*TWhereLoop)(unsafe.Pointer(pNew)).FnLTerm = uint16(mxTerm + 1)
	i = 0
	for {
		if !(i <= mxTerm) {
			break
		}
		if *(*uintptr)(unsafe.Pointer((*TWhereLoop)(unsafe.Pointer(pNew)).FaLTerm + uintptr(i)*8)) == 0 {
			_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+24191, libc.VaList(bp+8, (*TTable)(unsafe.Pointer((*TSrcItem)(unsafe.Pointer(pSrc)).FpSTab)).FzName))
			_freeIdxStr(tls, pIdxInfo)
			return int32(SQLITE_ERROR)
		}
		goto _8
	_8:
		;
		i = i + 1
	}
	(*(*struct {
		FidxNum    int32
		F__ccgo4   uint8
		FisOrdered Ti8
		FomitMask  Tu16
		FidxStr    uintptr
		FmHandleIn Tu32
	})(unsafe.Pointer(pNew + 24))).FidxNum = (*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FidxNum
	libc.SetBitFieldPtr8Uint32(pNew+24+4, uint32((*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FneedToFreeIdxStr), 0, 0x1)
	(*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FneedToFreeIdxStr = 0
	(*(*struct {
		FidxNum    int32
		F__ccgo4   uint8
		FisOrdered Ti8
		FomitMask  Tu16
		FidxStr    uintptr
		FmHandleIn Tu32
	})(unsafe.Pointer(pNew + 24))).FidxStr = (*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FidxStr
	if (*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).ForderByConsumed != 0 {
		v3 = (*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FnOrderBy
	} else {
		v3 = 0
	}
	(*(*struct {
		FidxNum    int32
		F__ccgo4   uint8
		FisOrdered Ti8
		FomitMask  Tu16
		FidxStr    uintptr
		FmHandleIn Tu32
	})(unsafe.Pointer(pNew + 24))).FisOrdered = int8(v3)
	libc.SetBitFieldPtr8Uint32(pNew+24+4, libc.BoolUint32((*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FidxFlags&int32(2) != int32(0)), 2, 0x4)
	(*TWhereLoop)(unsafe.Pointer(pNew)).FrSetup = 0
	(*TWhereLoop)(unsafe.Pointer(pNew)).FrRun = _sqlite3LogEstFromDouble(tls, (*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FestimatedCost)
	(*TWhereLoop)(unsafe.Pointer(pNew)).FnOut = _sqlite3LogEst(tls, uint64((*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FestimatedRows))
	if (*Tsqlite3_index_info)(unsafe.Pointer(pIdxInfo)).FidxFlags&1 != 0 {
		*(*Tu32)(unsafe.Pointer(pNew + 48)) |= uint32(WHERE_ONEROW)
	} else {
		*(*Tu32)(unsafe.Pointer(pNew + 48)) &= uint32(4294963199)
	}
	rc = _whereLoopInsert(tls, pBuilder, pNew)
	if int32(Tu32(*(*uint8)(unsafe.Pointer(pNew + 24 + 4))&0x1>>0)) != 0 {
		Xsqlite3_free(tls, (*(*struct {
			FidxNum    int32
			F__ccgo4   uint8
			FisOrdered Ti8
			FomitMask  Tu16
			FidxStr    uintptr
			FmHandleIn Tu32
		})(unsafe.Pointer(pNew + 24))).FidxStr)
		libc.SetBitFieldPtr8Uint32(pNew+24+4, uint32(0), 0, 0x1)
	}
	return rc
}

type Tpthread_mutex_t = struct {
	F__u struct {
		F__vi [0][10]int32
		F__p  [0][5]uintptr
		F__i  [10]int32
	}
}

func _errlogFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	_ = argc
	_ = context
	Xsqlite3_log(tls, Xsqlite3_value_int(tls, *(*uintptr)(unsafe.Pointer(argv))), __ccgo_ts+3982, libc.VaList(bp+8, Xsqlite3_value_text(tls, *(*uintptr)(unsafe.Pointer(argv + 1*8)))))
}

func _explainIndexColumnName(tls *libc.TLS, pIdx uintptr, i int32) (r uintptr) {
	i = int32(*(*Ti16)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FaiColumn + uintptr(i)*2)))
	if i == -int32(2) {
		return __ccgo_ts + 23767
	}
	if i == -int32(1) {
		return __ccgo_ts + 18076
	}
	return (*(*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FpTable)).FaCol + uintptr(i)*16))).FzCnName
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

func _pthreadMutexAlloc(tls *libc.TLS, iType int32) (r uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var p uintptr
	var _ Tpthread_mutexattr_t
	switch iType {
	case int32(SQLITE_MUTEX_RECURSIVE):
		p = _sqlite3MallocZero(tls, uint64(40))
		if p != 0 {
			libc.Xpthread_mutexattr_init(tls, bp)
			libc.Xpthread_mutexattr_settype(tls, bp, int32(PTHREAD_MUTEX_RECURSIVE))
			libc.Xpthread_mutex_init(tls, p, bp)
			libc.Xpthread_mutexattr_destroy(tls, bp)
		}
	case SQLITE_MUTEX_FAST:
		p = _sqlite3MallocZero(tls, uint64(40))
		if p != 0 {
			libc.Xpthread_mutex_init(tls, p, uintptr(0))
		}
	default:
		p = uintptr(unsafe.Pointer(&_aMutex)) + uintptr(iType-2)*128
		break
	}
	return p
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

func _valueFromFunction(tls *libc.TLS, db uintptr, p uintptr, enc Tu8, aff Tu8, ppVal unsafe.Pointer, pCtx unsafe.Pointer) (r int32) {
	bp := tls.Alloc(64)
	defer tls.Free(64)
	var apVal, pFunc, pList, pVal uintptr
	var i, nVal, rc int32
	var _ Tsqlite3_context
	apVal = uintptr(0)
	nVal = 0
	pFunc = uintptr(0)
	pVal = uintptr(0)
	rc = SQLITE_OK
	pList = uintptr(0)
	pList = *(*uintptr)(unsafe.Pointer(p + 32))
	if pList != 0 {
		nVal = (*TExprList)(unsafe.Pointer(pList)).FnExpr
	}
	pFunc = _sqlite3FindFunction(tls, db, *(*uintptr)(unsafe.Pointer(p + 8)), nVal, enc, uint8(0))
	if (*TFuncDef)(unsafe.Pointer(pFunc)).FfuncFlags&uint32(10240) == 0 || (*TFuncDef)(unsafe.Pointer(pFunc)).FfuncFlags&uint32(32800) != 0 {
		return SQLITE_OK
	}
	if pList != 0 {
		apVal = _sqlite3DbMallocZero(tls, db, uint64(uint64(8)*uint64(nVal)))
		if apVal == 0 {
			rc = int32(SQLITE_NOMEM)
			goto value_from_function_out
		}
		i = 0
		for {
			if !(i < nVal) {
				break
			}
			rc = _sqlite3Stat4ValueFromExpr(tls, *(*uintptr)(pCtx), (*(*TExprList_item)(unsafe.Pointer(pList + 8 + uintptr(i)*32))).FpExpr, aff, unsafe.Pointer(apVal+uintptr(i)*8))
			if *(*uintptr)(unsafe.Pointer(apVal + uintptr(i)*8)) == 0 || rc != SQLITE_OK {
				goto value_from_function_out
			}
			goto _1
		_1:
			;
			i = i + 1
		}
	}
	pVal = _valueNew(tls, db, pCtx)
	if pVal == 0 {
		rc = int32(SQLITE_NOMEM)
		goto value_from_function_out
	}
	*(*[48]byte)(unsafe.Pointer(bp)) = [48]byte{}
	(*(*Tsqlite3_context)(unsafe.Pointer(bp))).FpOut = pVal
	(*(*Tsqlite3_context)(unsafe.Pointer(bp))).FpFunc = pFunc
	(*(*Tsqlite3_context)(unsafe.Pointer(bp))).Fenc = (*Tsqlite3)(unsafe.Pointer(db)).Fenc
	(*(*func(*libc.TLS, uintptr, int32, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TFuncDef)(unsafe.Pointer(pFunc)).FxSFunc})))(tls, bp, nVal, apVal)
	if (*(*Tsqlite3_context)(unsafe.Pointer(bp))).FisError != 0 {
		rc = (*(*Tsqlite3_context)(unsafe.Pointer(bp))).FisError
		_sqlite3ErrorMsg(tls, unsafe.Pointer(*(*uintptr)(pCtx)), __ccgo_ts+3982, libc.VaList(bp+56, Xsqlite3_value_text(tls, pVal)))
	} else {
		_sqlite3ValueApplyAffinity(tls, pVal, aff, uint8(SQLITE_UTF8))
		rc = _sqlite3VdbeChangeEncoding(tls, pVal, int32(enc))
		if rc == SQLITE_OK && _sqlite3VdbeMemTooBig(tls, pVal) != 0 {
			rc = int32(SQLITE_TOOBIG)
			(*TParse)(unsafe.Pointer(*(*uintptr)(pCtx))).FnErr = (*TParse)(unsafe.Pointer(*(*uintptr)(pCtx))).FnErr + 1
		}
	}
	goto value_from_function_out
value_from_function_out:
	;
	if rc != SQLITE_OK {
		pVal = uintptr(0)
		(*TParse)(unsafe.Pointer(*(*uintptr)(pCtx))).Frc = rc
	}
	if apVal != 0 {
		i = 0
		for {
			if !(i < nVal) {
				break
			}
			_sqlite3ValueFree(tls, *(*uintptr)(unsafe.Pointer(apVal + uintptr(i)*8)))
			goto _2
		_2:
			;
			i = i + 1
		}
		_sqlite3DbFreeNN(tls, unsafe.Pointer(db), apVal)
	}
	*(*uintptr)(ppVal) = pVal
	return rc
}

func _vtabBestIndex(tls *libc.TLS, pParse uintptr, pTab uintptr, p uintptr) (r int32) {
	var pVtab uintptr
	var rc int32
	pVtab = (*TVTable)(unsafe.Pointer(_sqlite3GetVTable(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, pTab))).FpVtab
	(*Tsqlite3)(unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb)).FnSchemaLock = (*Tsqlite3)(unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb)).FnSchemaLock + 1
	rc = (*(*func(*libc.TLS, uintptr, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_module)(unsafe.Pointer((*Tsqlite3_vtab)(unsafe.Pointer(pVtab)).FpModule)).FxBestIndex})))(tls, pVtab, p)
	(*Tsqlite3)(unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb)).FnSchemaLock = (*Tsqlite3)(unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb)).FnSchemaLock - 1
	if rc != SQLITE_OK && rc != 19 {
		bp := tls.Alloc(16)
		defer tls.Free(16)
		if rc == 7 {
			_sqlite3OomFault(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb)
		} else {
			if !((*Tsqlite3_vtab)(unsafe.Pointer(pVtab)).FzErrMsg != 0) {
				_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+3982, libc.VaList(bp+8, _sqlite3ErrStr(tls, rc)))
			} else {
				_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+3982, libc.VaList(bp+8, (*Tsqlite3_vtab)(unsafe.Pointer(pVtab)).FzErrMsg))
			}
		}
	}
	if (*TVTable)(unsafe.Pointer((*(*struct {
		FnArg  int32
		FazArg uintptr
		Fp     uintptr
	})(unsafe.Pointer(pTab + 64))).Fp)).FbAllSchemas != 0 {
		_sqlite3VtabUsesAllSchemas(tls, pParse)
	}
	Xsqlite3_free(tls, (*Tsqlite3_vtab)(unsafe.Pointer(pVtab)).FzErrMsg)
	(*Tsqlite3_vtab)(unsafe.Pointer(pVtab)).FzErrMsg = uintptr(0)
	return rc
}

const PTHREAD_MUTEX_RECURSIVE = 1

type Tpthread_mutexattr_t = struct{ F__attr uint32 }

type Tsqlite3_mutex = struct{ Fmutex Tpthread_mutex_t }

func _absFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr) {
	var iVal Ti64
	var rVal float64
	_ = argc
	switch Xsqlite3_value_type(tls, *(*uintptr)(unsafe.Pointer(argv))) {
	case int32(SQLITE_INTEGER):
		iVal = Xsqlite3_value_int64(tls, *(*uintptr)(unsafe.Pointer(argv)))
		if iVal < 0 {
			if iVal == int64(-9223372036854775808) {
				Xsqlite3_result_error(tls, context, __ccgo_ts+16571, -int32(1))
				return
			}
			iVal = -iVal
		}
		Xsqlite3_result_int64(tls, context, iVal)
	case int32(SQLITE_NULL):
		Xsqlite3_result_null(tls, context)
	default:
		rVal = Xsqlite3_value_double(tls, *(*uintptr)(unsafe.Pointer(argv)))
		if rVal < libc.Float64FromInt32(0) {
			rVal = -rVal
		}
		Xsqlite3_result_double(tls, context, rVal)
		break
	}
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

func _pragmaFunclistLine(tls *libc.TLS, v uintptr, p uintptr, isBuiltin int32, showInternFuncs int32) {
	bp := tls.Alloc(64)
	defer tls.Free(64)
	var mask Tu32
	var zType uintptr
	mask = uint32(3934208)
	if showInternFuncs != 0 {
		mask = uint32(0xffffffff)
	}
	for {
		if !(p != 0) {
			break
		}
		if (*TFuncDef)(unsafe.Pointer(p)).FxSFunc == 0 {
			goto _1
		}
		if (*TFuncDef)(unsafe.Pointer(p)).FfuncFlags&262144 != 0 && showInternFuncs == 0 {
			goto _1
		}
		if (*TFuncDef)(unsafe.Pointer(p)).FxValue != 0 {
			zType = __ccgo_ts + 19316
		} else {
			if (*TFuncDef)(unsafe.Pointer(p)).FxFinalize != 0 {
				zType = __ccgo_ts + 19318
			} else {
				zType = __ccgo_ts + 7983
			}
		}
		_sqlite3VdbeMultiLoad(tls, v, int32(1), __ccgo_ts+19320, libc.VaList(bp+8, (*TFuncDef)(unsafe.Pointer(p)).FzName, isBuiltin, zType, _azEnc[(*TFuncDef)(unsafe.Pointer(p)).FfuncFlags&3], int32((*TFuncDef)(unsafe.Pointer(p)).FnArg), (*TFuncDef)(unsafe.Pointer(p)).FfuncFlags&mask^2097152))
		goto _1
	_1:
		;
		p = (*TFuncDef)(unsafe.Pointer(p)).FpNext
	}
}

func _sqlite3CorruptError(tls *libc.TLS, lineno int32) (r int32) {
	return _sqlite3ReportError(tls, int32(SQLITE_CORRUPT), lineno, __ccgo_ts+26462)
}

func _sqlite3EndTransaction(tls *libc.TLS, pParse uintptr, eType int32) {
	var isRollback int32
	var v, v1 uintptr
	isRollback = libc.BoolInt32(eType == 12)
	if isRollback != 0 {
		v1 = __ccgo_ts + 16222
	} else {
		v1 = __ccgo_ts + 16231
	}
	if _sqlite3AuthCheck(tls, pParse, int32(SQLITE_TRANSACTION), v1, uintptr(0), uintptr(0)) != 0 {
		return
	}
	v = _sqlite3GetVdbe(tls, pParse)
	if v != 0 {
		_sqlite3VdbeAddOp2(tls, v, int32(OP_AutoCommit), int32(1), isRollback)
	}
}

func _sqlite3ErrorIfNotEmpty(tls *libc.TLS, pParse uintptr, zDb uintptr, zTab uintptr, zErr uintptr) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	_sqlite3NestedParse(tls, pParse, __ccgo_ts+10325, libc.VaList(bp+8, zErr, zDb, zTab))
}

func _sqlite3MisuseError(tls *libc.TLS, lineno int32) (r int32) {
	return _sqlite3ReportError(tls, int32(SQLITE_MISUSE), lineno, __ccgo_ts+26482)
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
	*(*int8)(unsafe.Pointer((*TJsonString)(unsafe.Pointer(p)).FzBuf + uintptr(v1))) = int8('"')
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
			*(*int8)(unsafe.Pointer((*TJsonString)(unsafe.Pointer(p)).FzBuf + uintptr(v1))) = int8('\\')
			v2 = p + 24
			v1 = *(*Tu64)(unsafe.Pointer(v2))
			*(*Tu64)(unsafe.Pointer(v2)) = *(*Tu64)(unsafe.Pointer(v2)) + 1
			*(*int8)(unsafe.Pointer((*TJsonString)(unsafe.Pointer(p)).FzBuf + uintptr(v1))) = int8(c)
		} else {
			if int32(c) == 39 {
				v2 = p + 24
				v1 = *(*Tu64)(unsafe.Pointer(v2))
				*(*Tu64)(unsafe.Pointer(v2)) = *(*Tu64)(unsafe.Pointer(v2)) + 1
				*(*int8)(unsafe.Pointer((*TJsonString)(unsafe.Pointer(p)).FzBuf + uintptr(v1))) = int8(c)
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
	*(*int8)(unsafe.Pointer((*TJsonString)(unsafe.Pointer(p)).FzBuf + uintptr(v1))) = int8('"')
}

func _jsonCreateEditSubstructure(tls *libc.TLS, pParse uintptr, pIns uintptr, zTail uintptr) (r Tu32) {
	var rc int32
	var v1 uintptr
	*(*[72]byte)(unsafe.Pointer(pIns)) = [72]byte{}
	(*TJsonParse)(unsafe.Pointer(pIns)).Fdb = (*TJsonParse)(unsafe.Pointer(pParse)).Fdb
	if int32(*(*int8)(unsafe.Pointer(zTail))) == 0 {
		(*TJsonParse)(unsafe.Pointer(pIns)).FaBlob = (*TJsonParse)(unsafe.Pointer(pParse)).FaIns
		(*TJsonParse)(unsafe.Pointer(pIns)).FnBlob = (*TJsonParse)(unsafe.Pointer(pParse)).FnIns
		rc = 0
	} else {
		(*TJsonParse)(unsafe.Pointer(pIns)).FnBlob = uint32(1)
		(*TJsonParse)(unsafe.Pointer(pIns)).FaBlob = uintptr(unsafe.Pointer(&_emptyObject)) + libc.BoolUintptr(int32(*(*int8)(unsafe.Pointer(zTail))) == 46)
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
					if !(k < (*(*TJsonParse)(unsafe.Pointer(bp))).FiErr && *(*int8)(unsafe.Pointer((*(*TJsonParse)(unsafe.Pointer(bp))).FzJson + uintptr(k))) != 0) {
						break
					}
					if int32(*(*int8)(unsafe.Pointer((*(*TJsonParse)(unsafe.Pointer(bp))).FzJson + uintptr(k))))&192 != 128 {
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
				if int32(*(*int8)(unsafe.Pointer((*TJsonEachCursor)(unsafe.Pointer(p)).Fpath.FzBuf + uintptr(j)))) == 91 {
					_sqlite3Atoi64(tls, (*TJsonEachCursor)(unsafe.Pointer(p)).Fpath.FzBuf+uintptr(j+1), unsafe.Pointer(&x), int32(n-1), uint8(SQLITE_UTF8))
					Xsqlite3_result_int64(tls, ctx, x)
				} else {
					if int32(*(*int8)(unsafe.Pointer((*TJsonEachCursor)(unsafe.Pointer(p)).Fpath.FzBuf + uintptr(j+1)))) == 34 {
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
	var cSaved int8
	var n, sz, x Tu32
	var z uintptr
	n = uint32((*TJsonEachCursor)(unsafe.Pointer(p)).Fpath.FnUsed)
	z = (*TJsonEachCursor)(unsafe.Pointer(p)).Fpath.FzBuf
	if (*TJsonEachCursor)(unsafe.Pointer(p)).FiRowid == 0 && (*TJsonEachCursor)(unsafe.Pointer(p)).FbRecursive != 0 && n >= 2 {
		for n > 1 {
			n = n - 1
			if int32(*(*int8)(unsafe.Pointer(z + uintptr(n)))) == 91 || int32(*(*int8)(unsafe.Pointer(z + uintptr(n)))) == 46 {
				sz = uint32(0)
				cSaved = *(*int8)(unsafe.Pointer(z + uintptr(n)))
				*(*int8)(unsafe.Pointer(z + uintptr(n))) = 0
				x = _jsonLookupStep(tls, p+192, uint32(0), z+1, uint32(0))
				*(*int8)(unsafe.Pointer(z + uintptr(n))) = cSaved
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
		if int32(*(*int8)(unsafe.Pointer(zPath))) != 36 {
			goto json_remove_patherror
		}
		if int32(*(*int8)(unsafe.Pointer(zPath + 1))) == 0 {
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

func _sqlite3TableAffinityStr(tls *libc.TLS, db uintptr, pTab uintptr) (r uintptr) {
	var i, j, v2, v3 int32
	var zColAff uintptr
	zColAff = _sqlite3DbMallocRaw(tls, db, uint64(int32((*TTable)(unsafe.Pointer(pTab)).FnCol)+1))
	if zColAff != 0 {
		v2 = int32(0)
		j = v2
		i = v2
		for {
			if !(i < int32((*TTable)(unsafe.Pointer(pTab)).FnCol)) {
				break
			}
			if int32((*(*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer(pTab)).FaCol + uintptr(i)*16))).FcolFlags)&32 == 0 {
				v3 = j
				j = j + 1
				*(*int8)(unsafe.Pointer(zColAff + uintptr(v3))) = (*(*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer(pTab)).FaCol + uintptr(i)*16))).Faffinity
			}
			goto _1
		_1:
			;
			i = i + 1
		}
		for cond := true; cond; cond = j >= 0 && int32(*(*int8)(unsafe.Pointer(zColAff + uintptr(j)))) <= 65 {
			v2 = j
			j = j - 1
			*(*int8)(unsafe.Pointer(zColAff + uintptr(v2))) = 0
		}
	}
	return zColAff
}

func _wherePartIdxExpr(tls *libc.TLS, pParse uintptr, pIdx uintptr, pPart uintptr, pMask unsafe.Pointer, iIdxCur int32, pItem uintptr) {
	var aff Tu8
	var bNullRow int32
	var db, p, pArg, pLeft, pRight uintptr
	if int32((*TExpr)(unsafe.Pointer(pPart)).Fop) == 44 {
		_wherePartIdxExpr(tls, pParse, pIdx, (*TExpr)(unsafe.Pointer(pPart)).FpRight, pMask, iIdxCur, pItem)
		pPart = (*TExpr)(unsafe.Pointer(pPart)).FpLeft
	}
	if int32((*TExpr)(unsafe.Pointer(pPart)).Fop) == 54 || int32((*TExpr)(unsafe.Pointer(pPart)).Fop) == 45 {
		pLeft = (*TExpr)(unsafe.Pointer(pPart)).FpLeft
		pRight = (*TExpr)(unsafe.Pointer(pPart)).FpRight
		if int32((*TExpr)(unsafe.Pointer(pLeft)).Fop) != 168 {
			return
		}
		if !(_sqlite3ExprIsConstant(tls, uintptr(0), pRight) != 0) {
			return
		}
		if !(_sqlite3IsBinary(tls, _sqlite3ExprCompareCollSeq(tls, pParse, unsafe.Pointer(pPart))) != 0) {
			return
		}
		if int32((*TExpr)(unsafe.Pointer(pLeft)).FiColumn) < 0 {
			return
		}
		aff = uint8((*(*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FpTable)).FaCol + uintptr((*TExpr)(unsafe.Pointer(pLeft)).FiColumn)*16))).Faffinity)
		if int32(aff) >= 66 {
			if pItem != 0 {
				db = (*TParse)(unsafe.Pointer(pParse)).Fdb
				p = _sqlite3DbMallocRaw(tls, db, uint64(32))
				if p != 0 {
					bNullRow = libc.BoolInt32(int32((*TSrcItem)(unsafe.Pointer(pItem)).Ffg.Fjointype)&int32(72) != 0)
					(*TIndexedExpr)(unsafe.Pointer(p)).FpExpr = _sqlite3ExprDup(tls, db, pRight, 0)
					(*TIndexedExpr)(unsafe.Pointer(p)).FiDataCur = (*TSrcItem)(unsafe.Pointer(pItem)).FiCursor
					(*TIndexedExpr)(unsafe.Pointer(p)).FiIdxCur = iIdxCur
					(*TIndexedExpr)(unsafe.Pointer(p)).FiIdxCol = int32((*TExpr)(unsafe.Pointer(pLeft)).FiColumn)
					(*TIndexedExpr)(unsafe.Pointer(p)).FbMaybeNullRow = uint8(bNullRow)
					(*TIndexedExpr)(unsafe.Pointer(p)).FpIENext = (*TParse)(unsafe.Pointer(pParse)).FpIdxPartExpr
					(*TIndexedExpr)(unsafe.Pointer(p)).Faff = aff
					(*TParse)(unsafe.Pointer(pParse)).FpIdxPartExpr = p
					if (*TIndexedExpr)(unsafe.Pointer(p)).FpIENext == 0 {
						pArg = pParse + 112
						_sqlite3ParserAddCleanup(tls, pParse, __ccgo_fp(callback_whereIndexedExprCleanup()), pArg)
					}
				}
			} else {
				if int32((*TExpr)(unsafe.Pointer(pLeft)).FiColumn) < int32(63) {
					*(*TBitmask)(pMask) &= ^(uint64(1) << (*TExpr)(unsafe.Pointer(pLeft)).FiColumn)
				}
			}
		}
	}
}

func _whereRangeSkipScanEst(tls *libc.TLS, pParse uintptr, pLower uintptr, pUpper uintptr, pLoop uintptr, pbDone unsafe.Pointer) (r int32) {
	var aff Tu8
	var db, p, p1, p2, pColl, pVal, v3 uintptr
	var i, nAdjust, nDiff, nEq, nLower, nUpper, rc, res, res1, v1 int32
	p = (*(*struct {
		FnEq          Tu16
		FnBtm         Tu16
		FnTop         Tu16
		FnDistinctCol Tu16
		FpIndex       uintptr
		FpOrderBy     uintptr
	})(unsafe.Pointer(pLoop + 24))).FpIndex
	nEq = int32((*(*struct {
		FnEq          Tu16
		FnBtm         Tu16
		FnTop         Tu16
		FnDistinctCol Tu16
		FpIndex       uintptr
		FpOrderBy     uintptr
	})(unsafe.Pointer(pLoop + 24))).FnEq)
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	nLower = -int32(1)
	nUpper = (*TIndex)(unsafe.Pointer(p)).FnSample + 1
	rc = SQLITE_OK
	aff = uint8(_sqlite3IndexColumnAffinity(tls, db, p, nEq))
	p1 = uintptr(0)
	p2 = uintptr(0)
	pVal = uintptr(0)
	pColl = _sqlite3LocateCollSeq(tls, pParse, *(*uintptr)(unsafe.Pointer((*TIndex)(unsafe.Pointer(p)).FazColl + uintptr(nEq)*8)))
	if pLower != 0 {
		rc = _sqlite3Stat4ValueFromExpr(tls, pParse, (*TExpr)(unsafe.Pointer((*TWhereTerm)(unsafe.Pointer(pLower)).FpExpr)).FpRight, aff, unsafe.Pointer(&p1))
		nLower = 0
	}
	if pUpper != 0 && rc == SQLITE_OK {
		rc = _sqlite3Stat4ValueFromExpr(tls, pParse, (*TExpr)(unsafe.Pointer((*TWhereTerm)(unsafe.Pointer(pUpper)).FpExpr)).FpRight, aff, unsafe.Pointer(&p2))
		if p2 != 0 {
			v1 = 0
		} else {
			v1 = (*TIndex)(unsafe.Pointer(p)).FnSample
		}
		nUpper = v1
	}
	if p1 != 0 || p2 != 0 {
		i = 0
		for {
			if !(rc == SQLITE_OK && i < (*TIndex)(unsafe.Pointer(p)).FnSample) {
				break
			}
			rc = _sqlite3Stat4Column(tls, db, (*(*TIndexSample)(unsafe.Pointer((*TIndex)(unsafe.Pointer(p)).FaSample + uintptr(i)*40))).Fp, (*(*TIndexSample)(unsafe.Pointer((*TIndex)(unsafe.Pointer(p)).FaSample + uintptr(i)*40))).Fn, nEq, unsafe.Pointer(&pVal))
			if rc == SQLITE_OK && p1 != 0 {
				res = _sqlite3MemCompare(tls, p1, pVal, pColl)
				if res >= 0 {
					nLower = nLower + 1
				}
			}
			if rc == SQLITE_OK && p2 != 0 {
				res1 = _sqlite3MemCompare(tls, p2, pVal, pColl)
				if res1 >= 0 {
					nUpper = nUpper + 1
				}
			}
			goto _2
		_2:
			;
			i = i + 1
		}
		nDiff = nUpper - nLower
		if nDiff <= 0 {
			nDiff = int32(1)
		}
		if nDiff != 1 || pUpper == 0 || pLower == 0 {
			nAdjust = int32(_sqlite3LogEst(tls, uint64((*TIndex)(unsafe.Pointer(p)).FnSample))) - int32(_sqlite3LogEst(tls, uint64(nDiff)))
			v3 = pLoop + 22
			*(*TLogEst)(unsafe.Pointer(v3)) = TLogEst(int32(*(*TLogEst)(unsafe.Pointer(v3))) - nAdjust)
			*(*int32)(pbDone) = int32(1)
		}
	} else {
	}
	_sqlite3ValueFree(tls, p1)
	_sqlite3ValueFree(tls, p2)
	_sqlite3ValueFree(tls, pVal)
	return rc
}

func _whereScanNext(tls *libc.TLS, pScan unsafe.Pointer) (r uintptr) {
	var iColumn Ti16
	var iCur, j, k int32
	var pColl, pParse, pTerm, pWC, pX, zCollName, v2 uintptr
	var v3 bool
	k = *(*int32)(unsafe.Add(pScan, 32))
	pWC = *(*uintptr)(unsafe.Add(pScan, 8))
	for int32(1) != 0 {
		iColumn = *(*Ti16)(unsafe.Add(unsafe.Add(pScan, 88), uintptr(int32(*(*uint8)(unsafe.Add(pScan, 41)))-1)*2))
		iCur = *(*int32)(unsafe.Add(unsafe.Add(pScan, 44), uintptr(int32(*(*uint8)(unsafe.Add(pScan, 41)))-1)*4))
		for cond := true; cond; cond = pWC != 0 {
			pTerm = (*TWhereClause)(unsafe.Pointer(pWC)).Fa + uintptr(k)*56
			for {
				if !(k < (*TWhereClause)(unsafe.Pointer(pWC)).FnTerm) {
					break
				}
				if (*TWhereTerm)(unsafe.Pointer(pTerm)).FleftCursor == iCur && (*(*struct {
					FleftColumn int32
					FiField     int32
				})(unsafe.Pointer(pTerm + 32))).FleftColumn == int32(iColumn) && (int32(iColumn) != -int32(2) || _sqlite3ExprCompareSkip(tls, (*TExpr)(unsafe.Pointer((*TWhereTerm)(unsafe.Pointer(pTerm)).FpExpr)).FpLeft, *(*uintptr)(unsafe.Add(pScan, 24)), iCur) == 0) && (int32(*(*uint8)(unsafe.Add(pScan, 41))) <= 1 || !((*TExpr)(unsafe.Pointer((*TWhereTerm)(unsafe.Pointer(pTerm)).FpExpr)).Fflags&uint32(1) != uint32(0))) {
					if v3 = int32((*TWhereTerm)(unsafe.Pointer(pTerm)).FeOperator)&2048 != 0 && int32(*(*uint8)(unsafe.Add(pScan, 42))) < int32(uint64(44)/uint64(4)); v3 {
						v2 = _whereRightSubexprIsColumn(tls, (*TWhereTerm)(unsafe.Pointer(pTerm)).FpExpr)
						pX = v2
					}
					if v3 && v2 != 0 {
						j = 0
						for {
							if !(j < int32(*(*uint8)(unsafe.Add(pScan, 42)))) {
								break
							}
							if *(*int32)(unsafe.Add(unsafe.Add(pScan, 44), uintptr(j)*4)) == (*TExpr)(unsafe.Pointer(pX)).FiTable && int32(*(*Ti16)(unsafe.Add(unsafe.Add(pScan, 88), uintptr(j)*2))) == int32((*TExpr)(unsafe.Pointer(pX)).FiColumn) {
								break
							}
							goto _4
						_4:
							;
							j = j + 1
						}
						if j == int32(*(*uint8)(unsafe.Add(pScan, 42))) {
							*(*int32)(unsafe.Add(unsafe.Add(pScan, 44), uintptr(j)*4)) = (*TExpr)(unsafe.Pointer(pX)).FiTable
							*(*Ti16)(unsafe.Add(unsafe.Add(pScan, 88), uintptr(j)*2)) = (*TExpr)(unsafe.Pointer(pX)).FiColumn
							*(*uint8)(unsafe.Add(pScan, 42)) = *(*uint8)(unsafe.Add(pScan, 42)) + 1
						}
					}
					if uint32((*TWhereTerm)(unsafe.Pointer(pTerm)).FeOperator)&*(*Tu32)(unsafe.Add(pScan, 36)) != 0 {
						if *(*uintptr)(unsafe.Add(pScan, 16)) != 0 && int32((*TWhereTerm)(unsafe.Pointer(pTerm)).FeOperator)&256 == 0 {
							pParse = (*TWhereInfo)(unsafe.Pointer((*TWhereClause)(unsafe.Pointer(pWC)).FpWInfo)).FpParse
							pX = (*TWhereTerm)(unsafe.Pointer(pTerm)).FpExpr
							if int32((*TWhereTerm)(unsafe.Pointer(pTerm)).FeOperator)&1 != 0 {
								zCollName = _indexInAffinityOk(tls, pParse, pTerm, uint8(*(*int8)(unsafe.Add(pScan, 40))))
								if !(zCollName != 0) {
									goto _1
								}
							} else {
								if !(_sqlite3IndexAffinityOk(tls, unsafe.Pointer(pX), *(*int8)(unsafe.Add(pScan, 40))) != 0) {
									goto _1
								}
								pColl = _sqlite3ExprCompareCollSeq(tls, pParse, unsafe.Pointer(pX))
								if pColl != 0 {
									v2 = (*TCollSeq)(unsafe.Pointer(pColl)).FzName
								} else {
									v2 = uintptr(unsafe.Pointer(&_sqlite3StrBINARY))
								}
								zCollName = v2
							}
							if _sqlite3StrICmp(tls, zCollName, *(*uintptr)(unsafe.Add(pScan, 16))) != 0 {
								goto _1
							}
						}
						if v3 = int32((*TWhereTerm)(unsafe.Pointer(pTerm)).FeOperator)&int32(130) != 0; v3 {
							pX = (*TExpr)(unsafe.Pointer((*TWhereTerm)(unsafe.Pointer(pTerm)).FpExpr)).FpRight
						}
						if v3 && pX != uintptr(0) && int32((*TExpr)(unsafe.Pointer(pX)).Fop) == 168 && (*TExpr)(unsafe.Pointer(pX)).FiTable == *(*int32)(unsafe.Add(pScan, 44)) && int32((*TExpr)(unsafe.Pointer(pX)).FiColumn) == int32(*(*Ti16)(unsafe.Add(pScan, 88))) {
							goto _1
						}
						*(*uintptr)(unsafe.Add(pScan, 8)) = pWC
						*(*int32)(unsafe.Add(pScan, 32)) = k + 1
						return pTerm
					}
				}
				goto _1
			_1:
				;
				k = k + 1
				pTerm += 56
			}
			pWC = (*TWhereClause)(unsafe.Pointer(pWC)).FpOuter
			k = 0
		}
		if int32(*(*uint8)(unsafe.Add(pScan, 41))) >= int32(*(*uint8)(unsafe.Add(pScan, 42))) {
			break
		}
		pWC = *(*uintptr)(pScan)
		k = 0
		*(*uint8)(unsafe.Add(pScan, 41)) = *(*uint8)(unsafe.Add(pScan, 41)) + 1
	}
	return uintptr(0)
}

func _columnDefaultUncommonCase(tls *libc.TLS, v uintptr, pTab uintptr, pCol uintptr) {
	var enc Tu8
	var pParse, pValue uintptr
	pValue = uintptr(0)
	enc = (*Tsqlite3)(unsafe.Pointer(_sqlite3VdbeDb(tls, v))).Fenc
	pParse = _sqlite3VdbeParser(tls, v)
	_sqlite3ValueFromExpr(tls, _sqlite3VdbeDb(tls, v), _sqlite3ColumnExprAuth(tls, pTab, pCol, pParse), enc, uint8((*TColumn)(unsafe.Pointer(pCol)).Faffinity), unsafe.Pointer(&pValue))
	if pValue != 0 {
		_sqlite3VdbeAppendP4(tls, v, pValue, -int32(11))
	}
}

func _json5Whitespace(tls *libc.TLS, zIn uintptr) (r int32) {
	var c, v3 int8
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
						v3 = int8(*(*Tu8)(unsafe.Pointer(z + uintptr(j1))))
						c = v3
						if !(int32(v3) != 0) {
							break
						}
						if int32(c) == 10 || int32(c) == 13 {
							break
						}
						if int32(0xe2) == int32(uint8(c)) && int32(0x80) == int32(*(*Tu8)(unsafe.Pointer(z + uintptr(j1+1)))) && (int32(0xa8) == int32(*(*Tu8)(unsafe.Pointer(z + uintptr(j1+2)))) || int32(0xa9) == int32(*(*Tu8)(unsafe.Pointer(z + uintptr(j1+2))))) {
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
		if !(i < n && (int32(_sqlite3CtypeMap[uint8(*(*int8)(unsafe.Pointer(z + uintptr(i))))])&6 != 0 || int32(*(*int8)(unsafe.Pointer(z + uintptr(i)))) == 95)) {
			break
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	return libc.BoolInt32(i == n)
}

func _jsonBytesToBypass(tls *libc.TLS, z uintptr, n Tu32) (r Tu32) {
	var i Tu32
	i = uint32(0)
	for i+1 < n {
		if int32(*(*int8)(unsafe.Pointer(z + uintptr(i)))) != 92 {
			return i
		}
		if int32(*(*int8)(unsafe.Pointer(z + uintptr(i+1)))) == 10 {
			i = i + 2
			continue
		}
		if int32(*(*int8)(unsafe.Pointer(z + uintptr(i+1)))) == 13 {
			if i+2 < n && int32(*(*int8)(unsafe.Pointer(z + uintptr(i+2)))) == 10 {
				i = i + 3
			} else {
				i = i + 2
			}
			continue
		}
		if int32(0xe2) == int32(uint8(*(*int8)(unsafe.Pointer(z + uintptr(i+1))))) && i+3 < n && int32(0x80) == int32(uint8(*(*int8)(unsafe.Pointer(z + uintptr(i+2))))) && (int32(0xa8) == int32(uint8(*(*int8)(unsafe.Pointer(z + uintptr(i+3))))) || int32(0xa9) == int32(uint8(*(*int8)(unsafe.Pointer(z + uintptr(i+3)))))) {
			i = i + 4
			continue
		}
		break
	}
	return i
}

func _jsonHexToInt4(tls *libc.TLS, z uintptr) (r Tu32) {
	var v Tu32
	v = uint32(int32(_jsonHexToInt(tls, int32(*(*int8)(unsafe.Pointer(z)))))<<12 + int32(_jsonHexToInt(tls, int32(*(*int8)(unsafe.Pointer(z + 1)))))<<8 + int32(_jsonHexToInt(tls, int32(*(*int8)(unsafe.Pointer(z + 2)))))<<4 + int32(_jsonHexToInt(tls, int32(*(*int8)(unsafe.Pointer(z + 3))))))
	return v
}

func _jsonIs2Hex(tls *libc.TLS, z uintptr) (r int32) {
	return libc.BoolInt32(int32(_sqlite3CtypeMap[uint8(*(*int8)(unsafe.Pointer(z)))])&8 != 0 && int32(_sqlite3CtypeMap[uint8(*(*int8)(unsafe.Pointer(z + 1)))])&8 != 0)
}

func _jsonLabelCompareEscaped(tls *libc.TLS, zLeft uintptr, nLeft Tu32, rawLeft int32, zRight uintptr, nRight Tu32, rawRight int32) (r int32) {
	var cLeft, cRight, n, n1 Tu32
	var sz, sz1 int32
	for int32(1) != 0 {
		if nLeft == 0 {
			cLeft = uint32(0)
		} else {
			if rawLeft != 0 || int32(*(*int8)(unsafe.Pointer(zLeft))) != 92 {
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
			if rawRight != 0 || int32(*(*int8)(unsafe.Pointer(zRight))) != 92 {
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
	_jsonAppendChar(tls, p, 0)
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
	switch int32(uint8(*(*int8)(unsafe.Pointer(z + 1)))) {
	case int32('u'):
		if n < 6 {
			*(*Tu32)(piOut) = uint32(JSON_INVALID_CHAR)
			return n
		}
		v = _jsonHexToInt4(tls, z+2)
		if v2 = v&64512 == 55296 && n >= 12 && int32(*(*int8)(unsafe.Pointer(z + 6))) == 92 && int32(*(*int8)(unsafe.Pointer(z + 7))) == 117; v2 {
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
		if n > 2 && int32(_sqlite3CtypeMap[uint8(*(*int8)(unsafe.Pointer(z + 2)))])&4 != 0 {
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
		*(*Tu32)(piOut) = uint32(*(*int8)(unsafe.Pointer(z + 1)))
		return uint32(2)
	case int32('x'):
		if n < 4 {
			*(*Tu32)(piOut) = uint32(JSON_INVALID_CHAR)
			return n
		}
		*(*Tu32)(piOut) = uint32(int32(_jsonHexToInt(tls, int32(*(*int8)(unsafe.Pointer(z + 2)))))<<4 | int32(_jsonHexToInt(tls, int32(*(*int8)(unsafe.Pointer(z + 3))))))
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
				if int32(*(*int8)(unsafe.Pointer(z + uintptr(nSkip)))) == 92 {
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

func _sqlite3Stat4ProbeSetValue(tls *libc.TLS, pParse uintptr, pIdx uintptr, ppRec uintptr, pExpr uintptr, nElem int32, iVal int32, pnExtract unsafe.Pointer) (r int32) {
	var aff Tu8
	var alloc TValueNewStat4Ctx
	var i, nExtract, rc int32
	var pElem, pVal, v2 uintptr
	rc = SQLITE_OK
	nExtract = 0
	if pExpr == 0 || int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) != 139 {
		alloc.FpParse = pParse
		alloc.FpIdx = pIdx
		alloc.FppRec = ppRec
		i = 0
		for {
			if !(i < nElem) {
				break
			}
			pVal = uintptr(0)
			if pExpr != 0 {
				v2 = _sqlite3VectorFieldSubexpr(tls, pExpr, i)
			} else {
				v2 = uintptr(0)
			}
			pElem = v2
			aff = uint8(_sqlite3IndexColumnAffinity(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, pIdx, iVal+i))
			alloc.FiVal = iVal + i
			rc = _stat4ValueFromExpr(tls, pParse, pElem, aff, unsafe.Pointer(&alloc), unsafe.Pointer(&pVal))
			if !(pVal != 0) {
				break
			}
			nExtract = nExtract + 1
			goto _1
		_1:
			;
			i = i + 1
		}
	}
	*(*int32)(pnExtract) = nExtract
	return rc
}

func _sqlite3ValueApplyAffinity(tls *libc.TLS, pVal uintptr, affinity Tu8, enc Tu8) {
	_applyAffinity(tls, pVal, int8(affinity), enc)
}

func _statDecodePage(tls *libc.TLS, pBt uintptr, p uintptr) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var aData, aHdr, pCell uintptr
	var dummy Tu64
	var i, iNext, iOff, isLeaf, j, nHdr, nLocal, nOvfl, nUnused, nUsable, rc, szPage, v1 int32
	var iPrev, nPayload Tu32
	var v2 uint32
	var _ uintptr
	aData = (*TStatPage)(unsafe.Pointer(p)).FaPg
	if (*TStatPage)(unsafe.Pointer(p)).FiPgno == 1 {
		v1 = int32(100)
	} else {
		v1 = 0
	}
	aHdr = aData + uintptr(v1)
	(*TStatPage)(unsafe.Pointer(p)).Fflags = *(*Tu8)(unsafe.Pointer(aHdr))
	if int32((*TStatPage)(unsafe.Pointer(p)).Fflags) == 10 || int32((*TStatPage)(unsafe.Pointer(p)).Fflags) == 13 {
		isLeaf = int32(1)
		nHdr = int32(8)
	} else {
		if int32((*TStatPage)(unsafe.Pointer(p)).Fflags) == 5 || int32((*TStatPage)(unsafe.Pointer(p)).Fflags) == 2 {
			isLeaf = 0
			nHdr = int32(12)
		} else {
			goto statPageIsCorrupt
		}
	}
	if (*TStatPage)(unsafe.Pointer(p)).FiPgno == 1 {
		nHdr = nHdr + 100
	}
	(*TStatPage)(unsafe.Pointer(p)).FnCell = int32(*(*Tu8)(unsafe.Pointer(aHdr + 3)))<<8 | int32(*(*Tu8)(unsafe.Pointer(aHdr + 3 + 1)))
	(*TStatPage)(unsafe.Pointer(p)).FnMxPayload = 0
	szPage = _sqlite3BtreeGetPageSize(tls, pBt)
	nUnused = int32(*(*Tu8)(unsafe.Pointer(aHdr + 5)))<<8 | int32(*(*Tu8)(unsafe.Pointer(aHdr + 5 + 1))) - nHdr - int32(2)*(*TStatPage)(unsafe.Pointer(p)).FnCell
	nUnused = nUnused + int32(*(*Tu8)(unsafe.Pointer(aHdr + 7)))
	iOff = int32(*(*Tu8)(unsafe.Pointer(aHdr + 1)))<<8 | int32(*(*Tu8)(unsafe.Pointer(aHdr + 1 + 1)))
	for iOff != 0 {
		if iOff >= szPage {
			goto statPageIsCorrupt
		}
		nUnused = nUnused + (int32(*(*Tu8)(unsafe.Pointer(aData + uintptr(iOff+2))))<<8 | int32(*(*Tu8)(unsafe.Pointer(aData + uintptr(iOff+2) + 1))))
		iNext = int32(*(*Tu8)(unsafe.Pointer(aData + uintptr(iOff))))<<8 | int32(*(*Tu8)(unsafe.Pointer(aData + uintptr(iOff) + 1)))
		if iNext < iOff+4 && iNext > 0 {
			goto statPageIsCorrupt
		}
		iOff = iNext
	}
	(*TStatPage)(unsafe.Pointer(p)).FnUnused = nUnused
	if isLeaf != 0 {
		v2 = uint32(0)
	} else {
		v2 = _sqlite3Get4byte(tls, unsafe.Pointer(aHdr+8))
	}
	(*TStatPage)(unsafe.Pointer(p)).FiRightChildPg = v2
	if (*TStatPage)(unsafe.Pointer(p)).FnCell != 0 {
		_sqlite3BtreeEnter(tls, pBt)
		nUsable = szPage - _sqlite3BtreeGetReserveNoMutex(tls, pBt)
		_sqlite3BtreeLeave(tls, pBt)
		(*TStatPage)(unsafe.Pointer(p)).FaCell = Xsqlite3_malloc64(tls, uint64(uint64((*TStatPage)(unsafe.Pointer(p)).FnCell+int32(1))*32))
		if (*TStatPage)(unsafe.Pointer(p)).FaCell == 0 {
			return int32(SQLITE_NOMEM)
		}
		libc.Xmemset(tls, (*TStatPage)(unsafe.Pointer(p)).FaCell, 0, uint64((*TStatPage)(unsafe.Pointer(p)).FnCell+int32(1))*32)
		i = 0
		for {
			if !(i < (*TStatPage)(unsafe.Pointer(p)).FnCell) {
				break
			}
			pCell = (*TStatPage)(unsafe.Pointer(p)).FaCell + uintptr(i)*32
			iOff = int32(*(*Tu8)(unsafe.Pointer(aData + uintptr(nHdr+i*2))))<<8 | int32(*(*Tu8)(unsafe.Pointer(aData + uintptr(nHdr+i*2) + 1)))
			if iOff < nHdr || iOff >= szPage {
				goto statPageIsCorrupt
			}
			if !(isLeaf != 0) {
				(*TStatCell)(unsafe.Pointer(pCell)).FiChildPg = _sqlite3Get4byte(tls, unsafe.Pointer(aData+uintptr(iOff)))
				iOff = iOff + 4
			}
			if int32((*TStatPage)(unsafe.Pointer(p)).Fflags) == 5 {
			} else {
				if int32(*(*Tu8)(unsafe.Pointer(aData + uintptr(iOff)))) < int32(128) {
					nPayload = uint32(*(*Tu8)(unsafe.Pointer(aData + uintptr(iOff))))
					v1 = int32(1)
				} else {
					v1 = int32(_sqlite3GetVarint32(tls, aData+uintptr(iOff), unsafe.Pointer(&nPayload)))
				}
				iOff = iOff + int32(uint8(v1))
				if int32((*TStatPage)(unsafe.Pointer(p)).Fflags) == 13 {
					iOff = iOff + int32(_sqlite3GetVarint(tls, aData+uintptr(iOff), unsafe.Pointer(&dummy)))
				}
				if nPayload > uint32((*TStatPage)(unsafe.Pointer(p)).FnMxPayload) {
					(*TStatPage)(unsafe.Pointer(p)).FnMxPayload = int32(nPayload)
				}
				nLocal = _getLocalPayload(tls, nUsable, (*TStatPage)(unsafe.Pointer(p)).Fflags, int32(nPayload))
				if nLocal < 0 {
					goto statPageIsCorrupt
				}
				(*TStatCell)(unsafe.Pointer(pCell)).FnLocal = nLocal
				if nPayload > uint32(nLocal) {
					nOvfl = int32((nPayload - uint32(nLocal) + uint32(nUsable) - 4 - 1) / uint32(nUsable-int32(4)))
					if iOff+nLocal+4 > nUsable || nPayload > 2147483647 {
						goto statPageIsCorrupt
					}
					(*TStatCell)(unsafe.Pointer(pCell)).FnLastOvfl = int32(nPayload - uint32(nLocal) - uint32((nOvfl-1)*(nUsable-4)))
					(*TStatCell)(unsafe.Pointer(pCell)).FnOvfl = nOvfl
					(*TStatCell)(unsafe.Pointer(pCell)).FaOvfl = Xsqlite3_malloc64(tls, uint64(uint64(4)*uint64(nOvfl)))
					if (*TStatCell)(unsafe.Pointer(pCell)).FaOvfl == 0 {
						return int32(SQLITE_NOMEM)
					}
					*(*Tu32)(unsafe.Pointer((*TStatCell)(unsafe.Pointer(pCell)).FaOvfl)) = _sqlite3Get4byte(tls, unsafe.Pointer(aData+uintptr(iOff+nLocal)))
					j = int32(1)
					for {
						if !(j < nOvfl) {
							break
						}
						iPrev = *(*Tu32)(unsafe.Pointer((*TStatCell)(unsafe.Pointer(pCell)).FaOvfl + uintptr(j-1)*4))
						*(*uintptr)(unsafe.Pointer(bp)) = uintptr(0)
						rc = _sqlite3PagerGet(tls, _sqlite3BtreePager(tls, pBt), iPrev, bp, 0)
						if rc != SQLITE_OK {
							return rc
						}
						*(*Tu32)(unsafe.Pointer((*TStatCell)(unsafe.Pointer(pCell)).FaOvfl + uintptr(j)*4)) = _sqlite3Get4byte(tls, unsafe.Pointer(_sqlite3PagerGetData(tls, *(*uintptr)(unsafe.Pointer(bp)))))
						_sqlite3PagerUnref(tls, *(*uintptr)(unsafe.Pointer(bp)))
						goto _5
					_5:
						;
						j = j + 1
					}
				}
			}
			goto _3
		_3:
			;
			i = i + 1
		}
	}
	return SQLITE_OK
	goto statPageIsCorrupt
statPageIsCorrupt:
	;
	(*TStatPage)(unsafe.Pointer(p)).Fflags = uint8(0)
	_statClearCells(tls, p)
	return SQLITE_OK
}

func _whereLoopAddBtree(tls *libc.TLS, pBuilder unsafe.Pointer, mPrereq TBitmask) (r int32) {
	bp := tls.Alloc(176)
	defer tls.Free(176)
	var b, iCur, iSortIdx, ii, rc, v5 int32
	var isCov Tu32
	var m TBitmask
	var nLookup, rLogSize, rSize TLogEst
	var pFirst, pNew, pProbe, pSrc, pTab, pTabList, pTerm, pTerm1, pWC, pWC2, pWCEnd, pWInfo, v2 uintptr
	var _ Ti16
	var _ [2]TLogEst
	var _ TIndex
	*(*Ti16)(unsafe.Pointer(bp + 164)) = int16(-int32(1))
	rc = SQLITE_OK
	iSortIdx = int32(1)
	pNew = *(*uintptr)(unsafe.Add(pBuilder, 16))
	pWInfo = *(*uintptr)(pBuilder)
	pTabList = (*TWhereInfo)(unsafe.Pointer(pWInfo)).FpTabList
	pSrc = pTabList + 8 + uintptr((*TWhereLoop)(unsafe.Pointer(pNew)).FiTab)*80
	pTab = (*TSrcItem)(unsafe.Pointer(pSrc)).FpSTab
	pWC = *(*uintptr)(unsafe.Add(pBuilder, 8))
	if int32(*(*uint32)(unsafe.Pointer(pSrc + 24 + 4))&0x2>>1) != 0 {
		pProbe = *(*uintptr)(unsafe.Pointer(pSrc + 56))
	} else {
		if !((*TTable)(unsafe.Pointer(pTab)).FtabFlags&uint32(128) == uint32(0)) {
			pProbe = (*TTable)(unsafe.Pointer(pTab)).FpIndex
		} else {
			*(*[160]byte)(unsafe.Pointer(bp)) = [160]byte{}
			(*(*TIndex)(unsafe.Pointer(bp))).FnKeyCol = uint16(1)
			(*(*TIndex)(unsafe.Pointer(bp))).FnColumn = uint16(1)
			(*(*TIndex)(unsafe.Pointer(bp))).FaiColumn = bp + 164
			(*(*TIndex)(unsafe.Pointer(bp))).FaiRowLogEst = bp + 160
			(*(*TIndex)(unsafe.Pointer(bp))).FonError = uint8(OE_Replace)
			(*(*TIndex)(unsafe.Pointer(bp))).FpTable = pTab
			(*(*TIndex)(unsafe.Pointer(bp))).FszIdxRow = int16(3)
			libc.SetBitFieldPtr16Uint32(bp+100, uint32(3), 0, 0x3)
			(*(*[2]TLogEst)(unsafe.Pointer(bp + 160)))[0] = (*TTable)(unsafe.Pointer(pTab)).FnRowLogEst
			(*(*[2]TLogEst)(unsafe.Pointer(bp + 160)))[int32(1)] = 0
			pFirst = (*TTable)(unsafe.Pointer((*TSrcItem)(unsafe.Pointer(pSrc)).FpSTab)).FpIndex
			if int32(*(*uint32)(unsafe.Pointer(pSrc + 24 + 4))&0x1>>0) == 0 {
				(*(*TIndex)(unsafe.Pointer(bp))).FpNext = pFirst
			}
			pProbe = bp
		}
	}
	rSize = (*TTable)(unsafe.Pointer(pTab)).FnRowLogEst
	if !(*(*uintptr)(unsafe.Add(pBuilder, 24)) != 0) && int32((*TWhereInfo)(unsafe.Pointer(pWInfo)).FwctrlFlags)&int32(4128) == 0 && (*Tsqlite3)(unsafe.Pointer((*TParse)(unsafe.Pointer((*TWhereInfo)(unsafe.Pointer(pWInfo)).FpParse)).Fdb)).Fflags&32768 != 0 && !(int32(*(*uint32)(unsafe.Pointer(pSrc + 24 + 4))&0x2>>1) != 0) && !(int32(*(*uint32)(unsafe.Pointer(pSrc + 24 + 4))&0x1>>0) != 0) && !(int32(*(*uint32)(unsafe.Pointer(pSrc + 24 + 4))&0x10>>4) != 0) && !(int32(*(*uint32)(unsafe.Pointer(pSrc + 24 + 4))&0x80>>7) != 0) && int32((*TSrcItem)(unsafe.Pointer(pSrc)).Ffg.Fjointype)&16 == 0 {
		pWCEnd = (*TWhereClause)(unsafe.Pointer(pWC)).Fa + uintptr((*TWhereClause)(unsafe.Pointer(pWC)).FnTerm)*56
		rLogSize = _estLog(tls, rSize)
		pTerm = (*TWhereClause)(unsafe.Pointer(pWC)).Fa
		for {
			if !(rc == SQLITE_OK && pTerm < pWCEnd) {
				break
			}
			if (*TWhereTerm)(unsafe.Pointer(pTerm)).FprereqRight&(*TWhereLoop)(unsafe.Pointer(pNew)).FmaskSelf != 0 {
				goto _1
			}
			if _termCanDriveIndex(tls, pTerm, pSrc, uint64(0)) != 0 {
				(*(*struct {
					FnEq          Tu16
					FnBtm         Tu16
					FnTop         Tu16
					FnDistinctCol Tu16
					FpIndex       uintptr
					FpOrderBy     uintptr
				})(unsafe.Pointer(pNew + 24))).FnEq = uint16(1)
				(*TWhereLoop)(unsafe.Pointer(pNew)).FnSkip = uint16(0)
				(*(*struct {
					FnEq          Tu16
					FnBtm         Tu16
					FnTop         Tu16
					FnDistinctCol Tu16
					FpIndex       uintptr
					FpOrderBy     uintptr
				})(unsafe.Pointer(pNew + 24))).FpIndex = uintptr(0)
				(*TWhereLoop)(unsafe.Pointer(pNew)).FnLTerm = uint16(1)
				*(*uintptr)(unsafe.Pointer((*TWhereLoop)(unsafe.Pointer(pNew)).FaLTerm)) = pTerm
				(*TWhereLoop)(unsafe.Pointer(pNew)).FrSetup = int16(int32(rLogSize) + int32(rSize))
				if !(int32((*TTable)(unsafe.Pointer(pTab)).FeTabType) == int32(2)) && (*TTable)(unsafe.Pointer(pTab)).FtabFlags&16384 == 0 {
					v2 = pNew + 18
					*(*TLogEst)(unsafe.Pointer(v2)) = TLogEst(int32(*(*TLogEst)(unsafe.Pointer(v2))) + int32(28))
				} else {
					v2 = pNew + 18
					*(*TLogEst)(unsafe.Pointer(v2)) = TLogEst(int32(*(*TLogEst)(unsafe.Pointer(v2))) - int32(25))
				}
				if int32((*TWhereLoop)(unsafe.Pointer(pNew)).FrSetup) < 0 {
					(*TWhereLoop)(unsafe.Pointer(pNew)).FrSetup = 0
				}
				(*TWhereLoop)(unsafe.Pointer(pNew)).FnOut = int16(43)
				(*TWhereLoop)(unsafe.Pointer(pNew)).FrRun = _sqlite3LogEstAdd(tls, rLogSize, (*TWhereLoop)(unsafe.Pointer(pNew)).FnOut)
				(*TWhereLoop)(unsafe.Pointer(pNew)).FwsFlags = uint32(WHERE_AUTO_INDEX)
				(*TWhereLoop)(unsafe.Pointer(pNew)).Fprereq = mPrereq | (*TWhereTerm)(unsafe.Pointer(pTerm)).FprereqRight
				rc = _whereLoopInsert(tls, pBuilder, pNew)
			}
			goto _1
		_1:
			;
			pTerm += 56
		}
	}
	for {
		if !(rc == SQLITE_OK && pProbe != 0) {
			break
		}
		if (*TIndex)(unsafe.Pointer(pProbe)).FpPartIdxWhere != 0 && !(_whereUsablePartialIndex(tls, (*TSrcItem)(unsafe.Pointer(pSrc)).FiCursor, (*TSrcItem)(unsafe.Pointer(pSrc)).Ffg.Fjointype, pWC, (*TIndex)(unsafe.Pointer(pProbe)).FpPartIdxWhere) != 0) {
			goto _4
		}
		if int32(uint32(*(*uint16)(unsafe.Pointer(pProbe + 100))&0x100>>8)) != 0 {
			goto _4
		}
		rSize = *(*TLogEst)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pProbe)).FaiRowLogEst))
		(*(*struct {
			FnEq          Tu16
			FnBtm         Tu16
			FnTop         Tu16
			FnDistinctCol Tu16
			FpIndex       uintptr
			FpOrderBy     uintptr
		})(unsafe.Pointer(pNew + 24))).FnEq = uint16(0)
		(*(*struct {
			FnEq          Tu16
			FnBtm         Tu16
			FnTop         Tu16
			FnDistinctCol Tu16
			FpIndex       uintptr
			FpOrderBy     uintptr
		})(unsafe.Pointer(pNew + 24))).FnBtm = uint16(0)
		(*(*struct {
			FnEq          Tu16
			FnBtm         Tu16
			FnTop         Tu16
			FnDistinctCol Tu16
			FpIndex       uintptr
			FpOrderBy     uintptr
		})(unsafe.Pointer(pNew + 24))).FnTop = uint16(0)
		(*(*struct {
			FnEq          Tu16
			FnBtm         Tu16
			FnTop         Tu16
			FnDistinctCol Tu16
			FpIndex       uintptr
			FpOrderBy     uintptr
		})(unsafe.Pointer(pNew + 24))).FnDistinctCol = uint16(0)
		(*TWhereLoop)(unsafe.Pointer(pNew)).FnSkip = uint16(0)
		(*TWhereLoop)(unsafe.Pointer(pNew)).FnLTerm = uint16(0)
		(*TWhereLoop)(unsafe.Pointer(pNew)).FiSortIdx = uint8(0)
		(*TWhereLoop)(unsafe.Pointer(pNew)).FrSetup = 0
		(*TWhereLoop)(unsafe.Pointer(pNew)).Fprereq = mPrereq
		(*TWhereLoop)(unsafe.Pointer(pNew)).FnOut = rSize
		(*(*struct {
			FnEq          Tu16
			FnBtm         Tu16
			FnTop         Tu16
			FnDistinctCol Tu16
			FpIndex       uintptr
			FpOrderBy     uintptr
		})(unsafe.Pointer(pNew + 24))).FpIndex = pProbe
		(*(*struct {
			FnEq          Tu16
			FnBtm         Tu16
			FnTop         Tu16
			FnDistinctCol Tu16
			FpIndex       uintptr
			FpOrderBy     uintptr
		})(unsafe.Pointer(pNew + 24))).FpOrderBy = uintptr(0)
		b = _indexMightHelpWithOrderBy(tls, pBuilder, pProbe, (*TSrcItem)(unsafe.Pointer(pSrc)).FiCursor)
		if int32(uint32(*(*uint16)(unsafe.Pointer(pProbe + 100))&0x3>>0)) == 3 {
			(*TWhereLoop)(unsafe.Pointer(pNew)).FwsFlags = uint32(WHERE_IPK)
			if b != 0 {
				v5 = iSortIdx
			} else {
				v5 = 0
			}
			(*TWhereLoop)(unsafe.Pointer(pNew)).FiSortIdx = uint8(v5)
			(*TWhereLoop)(unsafe.Pointer(pNew)).FrRun = int16(int32(rSize) + 16 - int32(2)*libc.BoolInt32((*TTable)(unsafe.Pointer(pTab)).FtabFlags&8192 != 0))
			_whereLoopOutputAdjust(tls, pWC, pNew, rSize)
			if int32(*(*uint32)(unsafe.Pointer(pSrc + 24 + 4))&0x4>>2) != 0 {
				if int32(*(*uint32)(unsafe.Pointer(pSrc + 24 + 4))&0x40>>6) != 0 {
					*(*Tu32)(unsafe.Pointer(pNew + 48)) |= uint32(WHERE_COROUTINE)
				}
				if (*TSelect)(unsafe.Pointer((*TSubquery)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pSrc + 72)))).FpSelect)).FselFlags&8192 == 0 {
					(*(*struct {
						FnEq          Tu16
						FnBtm         Tu16
						FnTop         Tu16
						FnDistinctCol Tu16
						FpIndex       uintptr
						FpOrderBy     uintptr
					})(unsafe.Pointer(pNew + 24))).FpOrderBy = (*TSelect)(unsafe.Pointer((*TSubquery)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pSrc + 72)))).FpSelect)).FpOrderBy
				}
			} else {
				if int32(*(*uint32)(unsafe.Pointer(pSrc + 24 + 4))&0x40000>>18) != 0 {
					(*TWhereLoop)(unsafe.Pointer(pNew)).FnOut = 0
				}
			}
			rc = _whereLoopInsert(tls, pBuilder, pNew)
			(*TWhereLoop)(unsafe.Pointer(pNew)).FnOut = rSize
			if rc != 0 {
				break
			}
		} else {
			if int32(uint32(*(*uint16)(unsafe.Pointer(pProbe + 100))&0x20>>5)) != 0 {
				m = uint64(0)
				(*TWhereLoop)(unsafe.Pointer(pNew)).FwsFlags = uint32(576)
			} else {
				m = (*TSrcItem)(unsafe.Pointer(pSrc)).FcolUsed & (*TIndex)(unsafe.Pointer(pProbe)).FcolNotIdxed
				if (*TIndex)(unsafe.Pointer(pProbe)).FpPartIdxWhere != 0 {
					_wherePartIdxExpr(tls, (*TWhereInfo)(unsafe.Pointer(pWInfo)).FpParse, pProbe, (*TIndex)(unsafe.Pointer(pProbe)).FpPartIdxWhere, unsafe.Pointer(&m), 0, uintptr(0))
				}
				(*TWhereLoop)(unsafe.Pointer(pNew)).FwsFlags = uint32(WHERE_INDEXED)
				if m == uint64(9223372036854775808) || int32(uint32(*(*uint16)(unsafe.Pointer(pProbe + 100))&0x800>>11)) != 0 && !(int32(uint32(*(*uint16)(unsafe.Pointer(pProbe + 100))&0x400>>10)) != 0) && m != 0 {
					isCov = _whereIsCoveringIndex(tls, pWInfo, pProbe, (*TSrcItem)(unsafe.Pointer(pSrc)).FiCursor)
					if isCov == 0 {
					} else {
						m = uint64(0)
						*(*Tu32)(unsafe.Pointer(pNew + 48)) |= isCov
						if isCov&64 != 0 {
						} else {
						}
					}
				} else {
					if m == 0 && ((*TTable)(unsafe.Pointer(pTab)).FtabFlags&128 == 0 || (*TWhereInfo)(unsafe.Pointer(pWInfo)).FpSelect != 0 || _sqlite3FaultSim(tls, int32(700)) != 0) {
						(*TWhereLoop)(unsafe.Pointer(pNew)).FwsFlags = uint32(576)
					}
				}
			}
			if b != 0 || !((*TTable)(unsafe.Pointer(pTab)).FtabFlags&uint32(128) == uint32(0)) || (*TIndex)(unsafe.Pointer(pProbe)).FpPartIdxWhere != 0 || int32(*(*uint32)(unsafe.Pointer(pSrc + 24 + 4))&0x2>>1) != 0 || m == 0 && int32(uint32(*(*uint16)(unsafe.Pointer(pProbe + 100))&0x4>>2)) == 0 && int32((*TIndex)(unsafe.Pointer(pProbe)).FszIdxRow) < int32((*TTable)(unsafe.Pointer(pTab)).FszTabRow) && int32((*TWhereInfo)(unsafe.Pointer(pWInfo)).FwctrlFlags)&4 == 0 && _sqlite3Config.FbUseCis != 0 && (*Tsqlite3)(unsafe.Pointer((*TParse)(unsafe.Pointer((*TWhereInfo)(unsafe.Pointer(pWInfo)).FpParse)).Fdb)).FdbOptFlags&uint32(32) == 0 {
				if b != 0 {
					v5 = iSortIdx
				} else {
					v5 = 0
				}
				(*TWhereLoop)(unsafe.Pointer(pNew)).FiSortIdx = uint8(v5)
				(*TWhereLoop)(unsafe.Pointer(pNew)).FrRun = int16(int32(rSize) + 1 + int32(15)*int32((*TIndex)(unsafe.Pointer(pProbe)).FszIdxRow)/int32((*TTable)(unsafe.Pointer(pTab)).FszTabRow))
				if m != 0 {
					nLookup = int16(int32(rSize) + 16)
					iCur = (*TSrcItem)(unsafe.Pointer(pSrc)).FiCursor
					pWC2 = pWInfo + 104
					ii = 0
					for {
						if !(ii < (*TWhereClause)(unsafe.Pointer(pWC2)).FnTerm) {
							break
						}
						pTerm1 = (*TWhereClause)(unsafe.Pointer(pWC2)).Fa + uintptr(ii)*56
						if !(_sqlite3ExprCoveredByIndex(tls, (*TWhereTerm)(unsafe.Pointer(pTerm1)).FpExpr, iCur, pProbe) != 0) {
							break
						}
						if int32((*TWhereTerm)(unsafe.Pointer(pTerm1)).FtruthProb) <= 0 {
							nLookup = int16(int32(nLookup) + int32((*TWhereTerm)(unsafe.Pointer(pTerm1)).FtruthProb))
						} else {
							nLookup = nLookup - 1
							if int32((*TWhereTerm)(unsafe.Pointer(pTerm1)).FeOperator)&int32(130) != 0 {
								nLookup = int16(int32(nLookup) - int32(19))
							}
						}
						goto _7
					_7:
						;
						ii = ii + 1
					}
					(*TWhereLoop)(unsafe.Pointer(pNew)).FrRun = _sqlite3LogEstAdd(tls, (*TWhereLoop)(unsafe.Pointer(pNew)).FrRun, nLookup)
				}
				_whereLoopOutputAdjust(tls, pWC, pNew, rSize)
				if int32((*TSrcItem)(unsafe.Pointer(pSrc)).Ffg.Fjointype)&16 != 0 && (*TIndex)(unsafe.Pointer(pProbe)).FaColExpr != 0 {
				} else {
					if int32(*(*uint32)(unsafe.Pointer(pSrc + 24 + 4))&0x40000>>18) != 0 {
						(*TWhereLoop)(unsafe.Pointer(pNew)).FnOut = 0
					}
					rc = _whereLoopInsert(tls, pBuilder, pNew)
				}
				(*TWhereLoop)(unsafe.Pointer(pNew)).FnOut = rSize
				if rc != 0 {
					break
				}
			}
		}
		*(*uint8)(unsafe.Add(pBuilder, 44)) = uint8(0)
		rc = _whereLoopAddBtreeIndex(tls, pBuilder, pSrc, pProbe, 0)
		if int32(*(*uint8)(unsafe.Add(pBuilder, 44))) == 1 {
			*(*Tu32)(unsafe.Pointer(pTab + 48)) |= uint32(TF_MaybeReanalyze)
		}
		_sqlite3Stat4ProbeFree(tls, *(*uintptr)(unsafe.Add(pBuilder, 32)))
		*(*int32)(unsafe.Add(pBuilder, 40)) = 0
		*(*uintptr)(unsafe.Add(pBuilder, 32)) = uintptr(0)
		goto _4
	_4:
		;
		if int32(*(*uint32)(unsafe.Pointer(pSrc + 24 + 4))&0x2>>1) != 0 {
			v2 = uintptr(0)
		} else {
			v2 = (*TIndex)(unsafe.Pointer(pProbe)).FpNext
		}
		pProbe = v2
		iSortIdx = iSortIdx + 1
	}
	return rc
}

func Xsqlite3_stmt_explain(tls *libc.TLS, pStmt uintptr, eMode int32) (r int32) {
	var rc int32
	var v uintptr
	v = pStmt
	Xsqlite3_mutex_enter(tls, (*Tsqlite3)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(v)).Fdb)).Fmutex)
	if int32(Tbft(*(*uint16)(unsafe.Pointer(v + 200))&0xc>>2)) == eMode {
		rc = SQLITE_OK
	} else {
		if eMode < 0 || eMode > 2 {
			rc = int32(SQLITE_ERROR)
		} else {
			if int32((*TVdbe)(unsafe.Pointer(v)).FprepFlags)&128 == 0 {
				rc = int32(SQLITE_ERROR)
			} else {
				if int32((*TVdbe)(unsafe.Pointer(v)).FeVdbeState) != 1 {
					rc = int32(SQLITE_BUSY)
				} else {
					if (*TVdbe)(unsafe.Pointer(v)).FnMem >= 10 && (eMode != 2 || int32(Tbft(*(*uint16)(unsafe.Pointer(v + 200))&0x100>>8)) != 0) {
						libc.SetBitFieldPtr16Uint32(v+200, uint32(eMode), 2, 0xc)
						rc = SQLITE_OK
					} else {
						libc.SetBitFieldPtr16Uint32(v+200, uint32(eMode), 2, 0xc)
						rc = _sqlite3Reprepare(tls, v)
						libc.SetBitFieldPtr16Uint32(v+200, libc.BoolUint32(eMode == int32(2)), 8, 0x100)
					}
				}
			}
		}
	}
	if int32(Tbft(*(*uint16)(unsafe.Pointer(v + 200))&0xc>>2)) != 0 {
		(*TVdbe)(unsafe.Pointer(v)).FnResColumn = uint16(int32(12) - int32(4)*int32(Tbft(*(*uint16)(unsafe.Pointer(v + 200))&0xc>>2)))
	} else {
		(*TVdbe)(unsafe.Pointer(v)).FnResColumn = (*TVdbe)(unsafe.Pointer(v)).FnResAlloc
	}
	Xsqlite3_mutex_leave(tls, (*Tsqlite3)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(v)).Fdb)).Fmutex)
	return rc
}

func _indexMightHelpWithOrderBy(tls *libc.TLS, pBuilder unsafe.Pointer, pIndex uintptr, iCursor int32) (r int32) {
	var aColExpr, pExpr, pOB, v1 uintptr
	var ii, jj int32
	if int32(uint32(*(*uint16)(unsafe.Pointer(pIndex + 100))&0x4>>2)) != 0 {
		return 0
	}
	v1 = (*TWhereInfo)(unsafe.Pointer(*(*uintptr)(pBuilder))).FpOrderBy
	pOB = v1
	if v1 == 0 {
		return 0
	}
	ii = 0
	for {
		if !(ii < (*TExprList)(unsafe.Pointer(pOB)).FnExpr) {
			break
		}
		pExpr = _sqlite3ExprSkipCollateAndLikely(tls, (*(*TExprList_item)(unsafe.Pointer(pOB + 8 + uintptr(ii)*32))).FpExpr)
		if pExpr == 0 {
			goto _2
		}
		if (int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 168 || int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 170) && (*TExpr)(unsafe.Pointer(pExpr)).FiTable == iCursor {
			if int32((*TExpr)(unsafe.Pointer(pExpr)).FiColumn) < 0 {
				return int32(1)
			}
			jj = 0
			for {
				if !(jj < int32((*TIndex)(unsafe.Pointer(pIndex)).FnKeyCol)) {
					break
				}
				if int32((*TExpr)(unsafe.Pointer(pExpr)).FiColumn) == int32(*(*Ti16)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIndex)).FaiColumn + uintptr(jj)*2))) {
					return int32(1)
				}
				goto _3
			_3:
				;
				jj = jj + 1
			}
		} else {
			v1 = (*TIndex)(unsafe.Pointer(pIndex)).FaColExpr
			aColExpr = v1
			if v1 != 0 {
				jj = 0
				for {
					if !(jj < int32((*TIndex)(unsafe.Pointer(pIndex)).FnKeyCol)) {
						break
					}
					if int32(*(*Ti16)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIndex)).FaiColumn + uintptr(jj)*2))) != -int32(2) {
						goto _5
					}
					if _sqlite3ExprCompareSkip(tls, pExpr, (*(*TExprList_item)(unsafe.Pointer(aColExpr + 8 + uintptr(jj)*32))).FpExpr, iCursor) == 0 {
						return int32(1)
					}
					goto _5
				_5:
					;
					jj = jj + 1
				}
			}
		}
		goto _2
	_2:
		;
		ii = ii + 1
	}
	return 0
}

func _resolveAsName(tls *libc.TLS, pParse uintptr, pEList uintptr, pE uintptr) (r int32) {
	var i int32
	var zCol uintptr
	_ = pParse
	if int32((*TExpr)(unsafe.Pointer(pE)).Fop) == 60 {
		zCol = *(*uintptr)(unsafe.Pointer(pE + 8))
		i = 0
		for {
			if !(i < (*TExprList)(unsafe.Pointer(pEList)).FnExpr) {
				break
			}
			if int32(uint32(*(*uint16)(unsafe.Pointer(pEList + 8 + uintptr(i)*32 + 16 + 4))&0x3>>0)) == ENAME_NAME && Xsqlite3_stricmp(tls, (*(*TExprList_item)(unsafe.Pointer(pEList + 8 + uintptr(i)*32))).FzEName, zCol) == 0 {
				return i + 1
			}
			goto _1
		_1:
			;
			i = i + 1
		}
	}
	return 0
}

func _sqlite3ColumnType(tls *libc.TLS, pCol uintptr, zDflt uintptr) (r uintptr) {
	if int32((*TColumn)(unsafe.Pointer(pCol)).FcolFlags)&4 != 0 {
		return (*TColumn)(unsafe.Pointer(pCol)).FzCnName + uintptr(libc.Xstrlen(tls, (*TColumn)(unsafe.Pointer(pCol)).FzCnName)) + 1
	} else {
		if int32(uint32(*(*uint8)(unsafe.Pointer(pCol + 8))&0xf0>>4)) != 0 {
			return _sqlite3StdType[int32(uint32(*(*uint8)(unsafe.Pointer(pCol + 8))&0xf0>>4))-1]
		} else {
			return zDflt
		}
	}
	return r
}

func _whereKeyStats(tls *libc.TLS, pParse uintptr, pIdx uintptr, pRec uintptr, roundUp int32, aStat unsafe.Pointer) (r int32) {
	var aSample uintptr
	var i, iCol, iMin, iSamp, iSample, iTest, n, nField, res, v1 int32
	var iGap, iLower, iUpper TtRowcnt
	aSample = (*TIndex)(unsafe.Pointer(pIdx)).FaSample
	iMin = 0
	iLower = uint64(0)
	_ = pParse
	if !((*TTable)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FpTable)).FtabFlags&uint32(128) == uint32(0)) && int32(uint32(*(*uint16)(unsafe.Pointer(pIdx + 100))&0x3>>0)) == 2 {
		nField = int32((*TIndex)(unsafe.Pointer(pIdx)).FnKeyCol)
	} else {
		nField = int32((*TIndex)(unsafe.Pointer(pIdx)).FnColumn)
	}
	if int32((*TUnpackedRecord)(unsafe.Pointer(pRec)).FnField) < nField {
		v1 = int32((*TUnpackedRecord)(unsafe.Pointer(pRec)).FnField)
	} else {
		v1 = nField
	}
	nField = v1
	iCol = 0
	iSample = (*TIndex)(unsafe.Pointer(pIdx)).FnSample * nField
	for cond := true; cond; cond = res != 0 && iMin < iSample {
		iTest = (iMin + iSample) / 2
		iSamp = iTest / nField
		if iSamp > 0 {
			n = iTest%nField + 1
			for {
				if !(n < nField) {
					break
				}
				if *(*TtRowcnt)(unsafe.Pointer((*(*TIndexSample)(unsafe.Pointer(aSample + uintptr(iSamp-1)*40))).FanLt + uintptr(n-1)*8)) != *(*TtRowcnt)(unsafe.Pointer((*(*TIndexSample)(unsafe.Pointer(aSample + uintptr(iSamp)*40))).FanLt + uintptr(n-1)*8)) {
					break
				}
				goto _2
			_2:
				;
				n = n + 1
			}
		} else {
			n = iTest + 1
		}
		(*TUnpackedRecord)(unsafe.Pointer(pRec)).FnField = uint16(n)
		res = _sqlite3VdbeRecordCompare(tls, (*(*TIndexSample)(unsafe.Pointer(aSample + uintptr(iSamp)*40))).Fn, (*(*TIndexSample)(unsafe.Pointer(aSample + uintptr(iSamp)*40))).Fp, pRec)
		if res < 0 {
			iLower = *(*TtRowcnt)(unsafe.Pointer((*(*TIndexSample)(unsafe.Pointer(aSample + uintptr(iSamp)*40))).FanLt + uintptr(n-1)*8)) + *(*TtRowcnt)(unsafe.Pointer((*(*TIndexSample)(unsafe.Pointer(aSample + uintptr(iSamp)*40))).FanEq + uintptr(n-1)*8))
			iMin = iTest + 1
		} else {
			if res == 0 && n < nField {
				iLower = *(*TtRowcnt)(unsafe.Pointer((*(*TIndexSample)(unsafe.Pointer(aSample + uintptr(iSamp)*40))).FanLt + uintptr(n-1)*8))
				iMin = iTest + 1
				res = -int32(1)
			} else {
				iSample = iTest
				iCol = n - 1
			}
		}
	}
	i = iSample / nField
	if res == 0 {
		*(*TtRowcnt)(aStat) = *(*TtRowcnt)(unsafe.Pointer((*(*TIndexSample)(unsafe.Pointer(aSample + uintptr(i)*40))).FanLt + uintptr(iCol)*8))
		*(*TtRowcnt)(unsafe.Add(aStat, 8)) = *(*TtRowcnt)(unsafe.Pointer((*(*TIndexSample)(unsafe.Pointer(aSample + uintptr(i)*40))).FanEq + uintptr(iCol)*8))
	} else {
		if i >= (*TIndex)(unsafe.Pointer(pIdx)).FnSample {
			iUpper = (*TIndex)(unsafe.Pointer(pIdx)).FnRowEst0
		} else {
			iUpper = *(*TtRowcnt)(unsafe.Pointer((*(*TIndexSample)(unsafe.Pointer(aSample + uintptr(i)*40))).FanLt + uintptr(iCol)*8))
		}
		if iLower >= iUpper {
			iGap = uint64(0)
		} else {
			iGap = iUpper - iLower
		}
		if roundUp != 0 {
			iGap = iGap * 2 / 3
		} else {
			iGap = iGap / 3
		}
		*(*TtRowcnt)(aStat) = iLower + iGap
		*(*TtRowcnt)(unsafe.Add(aStat, 8)) = *(*TtRowcnt)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FaAvgEq + uintptr(nField-1)*8))
	}
	(*TUnpackedRecord)(unsafe.Pointer(pRec)).FnField = uint16(nField)
	return i
}

func _whereLoopAddBtreeIndex(tls *libc.TLS, pBuilder unsafe.Pointer, pSrc uintptr, pProbe uintptr, nInMul TLogEst) (r int32) {
	tls.Alloc(16)
	defer tls.Free(16)
	var M, logK, nIter, nOutUnadjusted, rCostIdx, rLogSize, rSize, saved_nOut, x TLogEst
	var bRedundant, i, iCol, nEq, nIn, nRecValid, nVecLen, opMask, rc, v21 int32
	var db, pBtm, pExpr, pExpr1, pNew, pParse, pTerm, pTop, pWInfo, v5 uintptr
	var eOp, saved_nBtm, saved_nEq, saved_nLTerm, saved_nSkip, saved_nTop, v4 Tu16
	var nOut TtRowcnt
	var saved_prereq TBitmask
	var saved_wsFlags Tu32
	var scan TWhereScan
	var v2 unsafe.Pointer
	var v22 bool
	pWInfo = *(*uintptr)(pBuilder)
	pParse = (*TWhereInfo)(unsafe.Pointer(pWInfo)).FpParse
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	rc = SQLITE_OK
	pTop = uintptr(0)
	pBtm = uintptr(0)
	pNew = *(*uintptr)(unsafe.Add(pBuilder, 16))
	if (*TParse)(unsafe.Pointer(pParse)).FnErr != 0 {
		return (*TParse)(unsafe.Pointer(pParse)).Frc
	}
	if (*TWhereLoop)(unsafe.Pointer(pNew)).FwsFlags&32 != 0 {
		opMask = int32(24)
	} else {
		opMask = int32(447)
	}
	if int32(uint32(*(*uint16)(unsafe.Pointer(pProbe + 100))&0x4>>2)) != 0 {
		opMask = opMask & int32(-61)
	}
	saved_nEq = (*(*struct {
		FnEq          Tu16
		FnBtm         Tu16
		FnTop         Tu16
		FnDistinctCol Tu16
		FpIndex       uintptr
		FpOrderBy     uintptr
	})(unsafe.Pointer(pNew + 24))).FnEq
	saved_nBtm = (*(*struct {
		FnEq          Tu16
		FnBtm         Tu16
		FnTop         Tu16
		FnDistinctCol Tu16
		FpIndex       uintptr
		FpOrderBy     uintptr
	})(unsafe.Pointer(pNew + 24))).FnBtm
	saved_nTop = (*(*struct {
		FnEq          Tu16
		FnBtm         Tu16
		FnTop         Tu16
		FnDistinctCol Tu16
		FpIndex       uintptr
		FpOrderBy     uintptr
	})(unsafe.Pointer(pNew + 24))).FnTop
	saved_nSkip = (*TWhereLoop)(unsafe.Pointer(pNew)).FnSkip
	saved_nLTerm = (*TWhereLoop)(unsafe.Pointer(pNew)).FnLTerm
	saved_wsFlags = (*TWhereLoop)(unsafe.Pointer(pNew)).FwsFlags
	saved_prereq = (*TWhereLoop)(unsafe.Pointer(pNew)).Fprereq
	saved_nOut = (*TWhereLoop)(unsafe.Pointer(pNew)).FnOut
	pTerm = _whereScanInit(tls, unsafe.Pointer(&scan), *(*uintptr)(unsafe.Add(pBuilder, 8)), (*TSrcItem)(unsafe.Pointer(pSrc)).FiCursor, int32(saved_nEq), uint32(opMask), pProbe)
	(*TWhereLoop)(unsafe.Pointer(pNew)).FrSetup = 0
	rSize = *(*TLogEst)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pProbe)).FaiRowLogEst))
	rLogSize = _estLog(tls, rSize)
	for {
		if !(rc == SQLITE_OK && pTerm != 0) {
			break
		}
		eOp = (*TWhereTerm)(unsafe.Pointer(pTerm)).FeOperator
		nIn = 0
		nRecValid = *(*int32)(unsafe.Add(pBuilder, 40))
		if (int32(eOp) == 256 || int32((*TWhereTerm)(unsafe.Pointer(pTerm)).FwtFlags)&128 != 0) && _indexColumnNotNull(tls, pProbe, int32(saved_nEq)) != 0 {
			goto _1
		}
		if (*TWhereTerm)(unsafe.Pointer(pTerm)).FprereqRight&(*TWhereLoop)(unsafe.Pointer(pNew)).FmaskSelf != 0 {
			goto _1
		}
		if int32((*TWhereTerm)(unsafe.Pointer(pTerm)).FwtFlags)&256 != 0 && int32((*TWhereTerm)(unsafe.Pointer(pTerm)).FeOperator) == int32(16) {
			goto _1
		}
		if int32((*TSrcItem)(unsafe.Pointer(pSrc)).Ffg.Fjointype)&int32(88) != 0 && !(_constraintCompatibleWithOuterJoin(tls, pTerm, pSrc) != 0) {
			goto _1
		}
		if int32((*TIndex)(unsafe.Pointer(pProbe)).FonError) != OE_None && int32(saved_nEq) == int32((*TIndex)(unsafe.Pointer(pProbe)).FnKeyCol)-1 {
			v2 = unsafe.Add(pBuilder, 44)
			*(*uint8)(v2) = uint8(int32(*(*uint8)(v2)) | int32(2))
		} else {
			v2 = unsafe.Add(pBuilder, 44)
			*(*uint8)(v2) = uint8(int32(*(*uint8)(v2)) | int32(1))
		}
		(*TWhereLoop)(unsafe.Pointer(pNew)).FwsFlags = saved_wsFlags
		(*(*struct {
			FnEq          Tu16
			FnBtm         Tu16
			FnTop         Tu16
			FnDistinctCol Tu16
			FpIndex       uintptr
			FpOrderBy     uintptr
		})(unsafe.Pointer(pNew + 24))).FnEq = saved_nEq
		(*(*struct {
			FnEq          Tu16
			FnBtm         Tu16
			FnTop         Tu16
			FnDistinctCol Tu16
			FpIndex       uintptr
			FpOrderBy     uintptr
		})(unsafe.Pointer(pNew + 24))).FnBtm = saved_nBtm
		(*(*struct {
			FnEq          Tu16
			FnBtm         Tu16
			FnTop         Tu16
			FnDistinctCol Tu16
			FpIndex       uintptr
			FpOrderBy     uintptr
		})(unsafe.Pointer(pNew + 24))).FnTop = saved_nTop
		(*TWhereLoop)(unsafe.Pointer(pNew)).FnLTerm = saved_nLTerm
		if int32((*TWhereLoop)(unsafe.Pointer(pNew)).FnLTerm) >= int32((*TWhereLoop)(unsafe.Pointer(pNew)).FnLSlot) && _whereLoopResize(tls, db, pNew, int32((*TWhereLoop)(unsafe.Pointer(pNew)).FnLTerm)+1) != 0 {
			break
		}
		v5 = pNew + 52
		v4 = *(*Tu16)(unsafe.Pointer(v5))
		*(*Tu16)(unsafe.Pointer(v5)) = *(*Tu16)(unsafe.Pointer(v5)) + 1
		*(*uintptr)(unsafe.Pointer((*TWhereLoop)(unsafe.Pointer(pNew)).FaLTerm + uintptr(v4)*8)) = pTerm
		(*TWhereLoop)(unsafe.Pointer(pNew)).Fprereq = (saved_prereq | (*TWhereTerm)(unsafe.Pointer(pTerm)).FprereqRight) & ^(*TWhereLoop)(unsafe.Pointer(pNew)).FmaskSelf
		if int32(eOp)&1 != 0 {
			pExpr = (*TWhereTerm)(unsafe.Pointer(pTerm)).FpExpr
			if (*TExpr)(unsafe.Pointer(pExpr)).Fflags&4096 != 0 {
				bRedundant = 0
				nIn = int32(46)
				i = 0
				for {
					if !(i < int32((*TWhereLoop)(unsafe.Pointer(pNew)).FnLTerm)-1) {
						break
					}
					if *(*uintptr)(unsafe.Pointer((*TWhereLoop)(unsafe.Pointer(pNew)).FaLTerm + uintptr(i)*8)) != 0 && (*TWhereTerm)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer((*TWhereLoop)(unsafe.Pointer(pNew)).FaLTerm + uintptr(i)*8)))).FpExpr == pExpr {
						nIn = 0
						if (*(*struct {
							FleftColumn int32
							FiField     int32
						})(unsafe.Pointer(*(*uintptr)(unsafe.Pointer((*TWhereLoop)(unsafe.Pointer(pNew)).FaLTerm + uintptr(i)*8)) + 32))).FiField == (*(*struct {
							FleftColumn int32
							FiField     int32
						})(unsafe.Pointer(pTerm + 32))).FiField {
							bRedundant = int32(1)
						}
					}
					goto _6
				_6:
					;
					i = i + 1
				}
				if bRedundant != 0 {
					(*TWhereLoop)(unsafe.Pointer(pNew)).FnLTerm = (*TWhereLoop)(unsafe.Pointer(pNew)).FnLTerm - 1
					goto _1
				}
			} else {
				if *(*uintptr)(unsafe.Pointer(pExpr + 32)) != 0 && (*TExprList)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pExpr + 32)))).FnExpr != 0 {
					nIn = int32(_sqlite3LogEst(tls, uint64((*TExprList)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pExpr + 32)))).FnExpr)))
				}
			}
			if int32(uint32(*(*uint16)(unsafe.Pointer(pProbe + 100))&0x80>>7)) != 0 && int32(rLogSize) >= 10 {
				M = *(*TLogEst)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pProbe)).FaiRowLogEst + uintptr(saved_nEq)*2))
				logK = _estLog(tls, int16(nIn))
				x = int16(int32(M) + int32(logK) + 10 - (nIn + int32(rLogSize)))
				if int32(x) >= 0 {
				} else {
					if int32(nInMul) < 2 && (*Tsqlite3)(unsafe.Pointer(db)).FdbOptFlags&uint32(131072) == 0 {
						*(*Tu32)(unsafe.Pointer(pNew + 48)) |= uint32(WHERE_IN_SEEKSCAN)
					} else {
						goto _1
					}
				}
			}
			*(*Tu32)(unsafe.Pointer(pNew + 48)) |= uint32(WHERE_COLUMN_IN)
		} else {
			if int32(eOp)&int32(130) != 0 {
				iCol = int32(*(*Ti16)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pProbe)).FaiColumn + uintptr(saved_nEq)*2)))
				*(*Tu32)(unsafe.Pointer(pNew + 48)) |= uint32(WHERE_COLUMN_EQ)
				if iCol == -int32(1) || iCol >= 0 && int32(nInMul) == 0 && int32(saved_nEq) == int32((*TIndex)(unsafe.Pointer(pProbe)).FnKeyCol)-1 {
					if iCol == -int32(1) || int32(uint32(*(*uint16)(unsafe.Pointer(pProbe + 100))&0x8>>3)) != 0 || int32((*TIndex)(unsafe.Pointer(pProbe)).FnKeyCol) == 1 && (*TIndex)(unsafe.Pointer(pProbe)).FonError != 0 && int32(eOp)&2 != 0 {
						*(*Tu32)(unsafe.Pointer(pNew + 48)) |= uint32(WHERE_ONEROW)
					} else {
						*(*Tu32)(unsafe.Pointer(pNew + 48)) |= uint32(WHERE_UNQ_WANTED)
					}
				}
				if int32(scan.FiEquiv) > 1 {
					*(*Tu32)(unsafe.Pointer(pNew + 48)) |= uint32(WHERE_TRANSCONS)
				}
			} else {
				if int32(eOp)&256 != 0 {
					*(*Tu32)(unsafe.Pointer(pNew + 48)) |= uint32(WHERE_COLUMN_NULL)
				} else {
					nVecLen = _whereRangeVectorLen(tls, pParse, (*TSrcItem)(unsafe.Pointer(pSrc)).FiCursor, pProbe, int32(saved_nEq), pTerm)
					if int32(eOp)&int32(36) != 0 {
						*(*Tu32)(unsafe.Pointer(pNew + 48)) |= uint32(34)
						(*(*struct {
							FnEq          Tu16
							FnBtm         Tu16
							FnTop         Tu16
							FnDistinctCol Tu16
							FpIndex       uintptr
							FpOrderBy     uintptr
						})(unsafe.Pointer(pNew + 24))).FnBtm = uint16(nVecLen)
						pBtm = pTerm
						pTop = uintptr(0)
						if int32((*TWhereTerm)(unsafe.Pointer(pTerm)).FwtFlags)&256 != 0 {
							pTop = pTerm + 1*56
							if _whereLoopResize(tls, db, pNew, int32((*TWhereLoop)(unsafe.Pointer(pNew)).FnLTerm)+1) != 0 {
								break
							}
							v5 = pNew + 52
							v4 = *(*Tu16)(unsafe.Pointer(v5))
							*(*Tu16)(unsafe.Pointer(v5)) = *(*Tu16)(unsafe.Pointer(v5)) + 1
							*(*uintptr)(unsafe.Pointer((*TWhereLoop)(unsafe.Pointer(pNew)).FaLTerm + uintptr(v4)*8)) = pTop
							*(*Tu32)(unsafe.Pointer(pNew + 48)) |= uint32(WHERE_TOP_LIMIT)
							(*(*struct {
								FnEq          Tu16
								FnBtm         Tu16
								FnTop         Tu16
								FnDistinctCol Tu16
								FpIndex       uintptr
								FpOrderBy     uintptr
							})(unsafe.Pointer(pNew + 24))).FnTop = uint16(1)
						}
					} else {
						*(*Tu32)(unsafe.Pointer(pNew + 48)) |= uint32(18)
						(*(*struct {
							FnEq          Tu16
							FnBtm         Tu16
							FnTop         Tu16
							FnDistinctCol Tu16
							FpIndex       uintptr
							FpOrderBy     uintptr
						})(unsafe.Pointer(pNew + 24))).FnTop = uint16(nVecLen)
						pTop = pTerm
						if (*TWhereLoop)(unsafe.Pointer(pNew)).FwsFlags&32 != 0 {
							v5 = *(*uintptr)(unsafe.Pointer((*TWhereLoop)(unsafe.Pointer(pNew)).FaLTerm + uintptr(int32((*TWhereLoop)(unsafe.Pointer(pNew)).FnLTerm)-2)*8))
						} else {
							v5 = uintptr(0)
						}
						pBtm = v5
					}
				}
			}
		}
		if (*TWhereLoop)(unsafe.Pointer(pNew)).FwsFlags&2 != 0 {
			_whereRangeScanEst(tls, pParse, pBuilder, pBtm, pTop, pNew)
		} else {
			v5 = pNew + 24
			*(*Tu16)(unsafe.Pointer(v5)) = *(*Tu16)(unsafe.Pointer(v5)) + 1
			v4 = *(*Tu16)(unsafe.Pointer(v5))
			nEq = int32(v4)
			if int32((*TWhereTerm)(unsafe.Pointer(pTerm)).FtruthProb) <= 0 && int32(*(*Ti16)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pProbe)).FaiColumn + uintptr(saved_nEq)*2))) >= 0 {
				v5 = pNew + 22
				*(*TLogEst)(unsafe.Pointer(v5)) = TLogEst(int32(*(*TLogEst)(unsafe.Pointer(v5))) + int32((*TWhereTerm)(unsafe.Pointer(pTerm)).FtruthProb))
				v5 = pNew + 22
				*(*TLogEst)(unsafe.Pointer(v5)) = TLogEst(int32(*(*TLogEst)(unsafe.Pointer(v5))) - nIn)
			} else {
				nOut = uint64(0)
				if int32(nInMul) == 0 && (*TIndex)(unsafe.Pointer(pProbe)).FnSample != 0 && int32((*(*struct {
					FnEq          Tu16
					FnBtm         Tu16
					FnTop         Tu16
					FnDistinctCol Tu16
					FpIndex       uintptr
					FpOrderBy     uintptr
				})(unsafe.Pointer(pNew + 24))).FnEq) <= (*TIndex)(unsafe.Pointer(pProbe)).FnSampleCol && (int32(eOp)&1 == 0 || (*TExpr)(unsafe.Pointer((*TWhereTerm)(unsafe.Pointer(pTerm)).FpExpr)).Fflags&4096 == 0) && (*Tsqlite3)(unsafe.Pointer(db)).FdbOptFlags&uint32(2048) == 0 {
					pExpr1 = (*TWhereTerm)(unsafe.Pointer(pTerm)).FpExpr
					if int32(eOp)&int32(386) != 0 {
						rc = _whereEqualScanEst(tls, pParse, pBuilder, (*TExpr)(unsafe.Pointer(pExpr1)).FpRight, unsafe.Pointer(&nOut))
					} else {
						rc = _whereInScanEst(tls, pParse, pBuilder, *(*uintptr)(unsafe.Pointer(pExpr1 + 32)), unsafe.Pointer(&nOut))
					}
					if rc == 12 {
						rc = SQLITE_OK
					}
					if rc != SQLITE_OK {
						break
					}
					if nOut != 0 {
						(*TWhereLoop)(unsafe.Pointer(pNew)).FnOut = _sqlite3LogEst(tls, nOut)
						if nEq == 1 && int32((*TWhereLoop)(unsafe.Pointer(pNew)).FnOut)+10 > int32(*(*TLogEst)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pProbe)).FaiRowLogEst))) {
							v5 = pTerm + 18
							*(*Tu16)(unsafe.Pointer(v5)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v5))) | int32(16384))
							if int32((*TWhereTerm)(unsafe.Pointer(pTerm)).FwtFlags)&8192 != 0 {
								v2 = unsafe.Add(pBuilder, 45)
								*(*uint8)(v2) = uint8(int32(*(*uint8)(v2)) | int32(4))
							}
						}
						if int32((*TWhereLoop)(unsafe.Pointer(pNew)).FnOut) > int32(saved_nOut) {
							(*TWhereLoop)(unsafe.Pointer(pNew)).FnOut = saved_nOut
						}
						v5 = pNew + 22
						*(*TLogEst)(unsafe.Pointer(v5)) = TLogEst(int32(*(*TLogEst)(unsafe.Pointer(v5))) - nIn)
					}
				}
				if nOut == 0 {
					v5 = pNew + 22
					*(*TLogEst)(unsafe.Pointer(v5)) = TLogEst(int32(*(*TLogEst)(unsafe.Pointer(v5))) + (int32(*(*TLogEst)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pProbe)).FaiRowLogEst + uintptr(nEq)*2))) - int32(*(*TLogEst)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pProbe)).FaiRowLogEst + uintptr(nEq-1)*2)))))
					if int32(eOp)&256 != 0 {
						v5 = pNew + 22
						*(*TLogEst)(unsafe.Pointer(v5)) = TLogEst(int32(*(*TLogEst)(unsafe.Pointer(v5))) + int32(10))
					}
				}
			}
		}
		if int32(uint32(*(*uint16)(unsafe.Pointer(pProbe + 100))&0x3>>0)) == 3 {
			rCostIdx = int16(int32((*TWhereLoop)(unsafe.Pointer(pNew)).FnOut) + 16)
		} else {
			rCostIdx = int16(int32((*TWhereLoop)(unsafe.Pointer(pNew)).FnOut) + 1 + int32(15)*int32((*TIndex)(unsafe.Pointer(pProbe)).FszIdxRow)/int32((*TTable)(unsafe.Pointer((*TSrcItem)(unsafe.Pointer(pSrc)).FpSTab)).FszTabRow))
		}
		rCostIdx = _sqlite3LogEstAdd(tls, rLogSize, rCostIdx)
		(*TWhereLoop)(unsafe.Pointer(pNew)).FrRun = rCostIdx
		if (*TWhereLoop)(unsafe.Pointer(pNew)).FwsFlags&uint32(67109184) == 0 {
			(*TWhereLoop)(unsafe.Pointer(pNew)).FrRun = _sqlite3LogEstAdd(tls, (*TWhereLoop)(unsafe.Pointer(pNew)).FrRun, int16(int32((*TWhereLoop)(unsafe.Pointer(pNew)).FnOut)+16))
		}
		nOutUnadjusted = (*TWhereLoop)(unsafe.Pointer(pNew)).FnOut
		v5 = pNew + 20
		*(*TLogEst)(unsafe.Pointer(v5)) = TLogEst(int32(*(*TLogEst)(unsafe.Pointer(v5))) + (int32(nInMul) + nIn))
		v5 = pNew + 22
		*(*TLogEst)(unsafe.Pointer(v5)) = TLogEst(int32(*(*TLogEst)(unsafe.Pointer(v5))) + (int32(nInMul) + nIn))
		_whereLoopOutputAdjust(tls, *(*uintptr)(unsafe.Add(pBuilder, 8)), pNew, rSize)
		if int32(*(*uint32)(unsafe.Pointer(pSrc + 24 + 4))&0x40000>>18) != 0 {
			(*TWhereLoop)(unsafe.Pointer(pNew)).FnOut = 0
		}
		rc = _whereLoopInsert(tls, pBuilder, pNew)
		if (*TWhereLoop)(unsafe.Pointer(pNew)).FwsFlags&2 != 0 {
			(*TWhereLoop)(unsafe.Pointer(pNew)).FnOut = saved_nOut
		} else {
			(*TWhereLoop)(unsafe.Pointer(pNew)).FnOut = nOutUnadjusted
		}
		if (*TWhereLoop)(unsafe.Pointer(pNew)).FwsFlags&16 == 0 && int32((*(*struct {
			FnEq          Tu16
			FnBtm         Tu16
			FnTop         Tu16
			FnDistinctCol Tu16
			FpIndex       uintptr
			FpOrderBy     uintptr
		})(unsafe.Pointer(pNew + 24))).FnEq) < int32((*TIndex)(unsafe.Pointer(pProbe)).FnColumn) && (int32((*(*struct {
			FnEq          Tu16
			FnBtm         Tu16
			FnTop         Tu16
			FnDistinctCol Tu16
			FpIndex       uintptr
			FpOrderBy     uintptr
		})(unsafe.Pointer(pNew + 24))).FnEq) < int32((*TIndex)(unsafe.Pointer(pProbe)).FnKeyCol) || int32(uint32(*(*uint16)(unsafe.Pointer(pProbe + 100))&0x3>>0)) != 2) {
			if int32((*(*struct {
				FnEq          Tu16
				FnBtm         Tu16
				FnTop         Tu16
				FnDistinctCol Tu16
				FpIndex       uintptr
				FpOrderBy     uintptr
			})(unsafe.Pointer(pNew + 24))).FnEq) > 3 {
				_sqlite3ProgressCheck(tls, pParse)
			}
			_whereLoopAddBtreeIndex(tls, pBuilder, pSrc, pProbe, int16(int32(nInMul)+nIn))
		}
		(*TWhereLoop)(unsafe.Pointer(pNew)).FnOut = saved_nOut
		*(*int32)(unsafe.Add(pBuilder, 40)) = nRecValid
		goto _1
	_1:
		;
		pTerm = _whereScanNext(tls, unsafe.Pointer(&scan))
	}
	(*TWhereLoop)(unsafe.Pointer(pNew)).Fprereq = saved_prereq
	(*(*struct {
		FnEq          Tu16
		FnBtm         Tu16
		FnTop         Tu16
		FnDistinctCol Tu16
		FpIndex       uintptr
		FpOrderBy     uintptr
	})(unsafe.Pointer(pNew + 24))).FnEq = saved_nEq
	(*(*struct {
		FnEq          Tu16
		FnBtm         Tu16
		FnTop         Tu16
		FnDistinctCol Tu16
		FpIndex       uintptr
		FpOrderBy     uintptr
	})(unsafe.Pointer(pNew + 24))).FnBtm = saved_nBtm
	(*(*struct {
		FnEq          Tu16
		FnBtm         Tu16
		FnTop         Tu16
		FnDistinctCol Tu16
		FpIndex       uintptr
		FpOrderBy     uintptr
	})(unsafe.Pointer(pNew + 24))).FnTop = saved_nTop
	(*TWhereLoop)(unsafe.Pointer(pNew)).FnSkip = saved_nSkip
	(*TWhereLoop)(unsafe.Pointer(pNew)).FwsFlags = saved_wsFlags
	(*TWhereLoop)(unsafe.Pointer(pNew)).FnOut = saved_nOut
	(*TWhereLoop)(unsafe.Pointer(pNew)).FnLTerm = saved_nLTerm
	if v22 = int32(saved_nEq) == int32(saved_nSkip) && int32(saved_nEq)+1 < int32((*TIndex)(unsafe.Pointer(pProbe)).FnKeyCol) && int32(saved_nEq) == int32((*TWhereLoop)(unsafe.Pointer(pNew)).FnLTerm) && int32(uint32(*(*uint16)(unsafe.Pointer(pProbe + 100))&0x40>>6)) == 0 && int32(uint32(*(*uint16)(unsafe.Pointer(pProbe + 100))&0x80>>7)) != 0 && (*Tsqlite3)(unsafe.Pointer(db)).FdbOptFlags&uint32(16384) == 0 && int32(*(*TLogEst)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pProbe)).FaiRowLogEst + uintptr(int32(saved_nEq)+1)*2))) >= 42 && int32(*(*uint32)(unsafe.Pointer(pSrc + 24 + 4))&0x40000>>18) == 0; v22 {
		v21 = _whereLoopResize(tls, db, pNew, int32((*TWhereLoop)(unsafe.Pointer(pNew)).FnLTerm)+1)
		rc = v21
	}
	if v22 && v21 == SQLITE_OK {
		(*(*struct {
			FnEq          Tu16
			FnBtm         Tu16
			FnTop         Tu16
			FnDistinctCol Tu16
			FpIndex       uintptr
			FpOrderBy     uintptr
		})(unsafe.Pointer(pNew + 24))).FnEq = (*(*struct {
			FnEq          Tu16
			FnBtm         Tu16
			FnTop         Tu16
			FnDistinctCol Tu16
			FpIndex       uintptr
			FpOrderBy     uintptr
		})(unsafe.Pointer(pNew + 24))).FnEq + 1
		(*TWhereLoop)(unsafe.Pointer(pNew)).FnSkip = (*TWhereLoop)(unsafe.Pointer(pNew)).FnSkip + 1
		v5 = pNew + 52
		v4 = *(*Tu16)(unsafe.Pointer(v5))
		*(*Tu16)(unsafe.Pointer(v5)) = *(*Tu16)(unsafe.Pointer(v5)) + 1
		*(*uintptr)(unsafe.Pointer((*TWhereLoop)(unsafe.Pointer(pNew)).FaLTerm + uintptr(v4)*8)) = uintptr(0)
		*(*Tu32)(unsafe.Pointer(pNew + 48)) |= uint32(WHERE_SKIPSCAN)
		nIter = int16(int32(*(*TLogEst)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pProbe)).FaiRowLogEst + uintptr(saved_nEq)*2))) - int32(*(*TLogEst)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pProbe)).FaiRowLogEst + uintptr(int32(saved_nEq)+1)*2))))
		v5 = pNew + 22
		*(*TLogEst)(unsafe.Pointer(v5)) = TLogEst(int32(*(*TLogEst)(unsafe.Pointer(v5))) - int32(nIter))
		nIter = int16(int32(nIter) + int32(5))
		_whereLoopAddBtreeIndex(tls, pBuilder, pSrc, pProbe, int16(int32(nIter)+int32(nInMul)))
		(*TWhereLoop)(unsafe.Pointer(pNew)).FnOut = saved_nOut
		(*(*struct {
			FnEq          Tu16
			FnBtm         Tu16
			FnTop         Tu16
			FnDistinctCol Tu16
			FpIndex       uintptr
			FpOrderBy     uintptr
		})(unsafe.Pointer(pNew + 24))).FnEq = saved_nEq
		(*TWhereLoop)(unsafe.Pointer(pNew)).FnSkip = saved_nSkip
		(*TWhereLoop)(unsafe.Pointer(pNew)).FwsFlags = saved_wsFlags
	}
	return rc
}

func _whereLoopAddVirtual(tls *libc.TLS, pBuilder unsafe.Pointer, mPrereq TBitmask, mUnusable TBitmask) (r int32) {
	var bIn, bRetry, i, iTerm, nConstraint, rc, seenZero, seenZeroNoIN int32
	var mBest, mBestNoIn, mNext, mPrev, mThis, v1 TBitmask
	var mNoOmit Tu16
	var p, pNew, pParse, pSrc, pWC, pWInfo uintptr
	var v2 bool
	rc = SQLITE_OK
	bRetry = 0
	pWInfo = *(*uintptr)(pBuilder)
	pParse = (*TWhereInfo)(unsafe.Pointer(pWInfo)).FpParse
	pWC = *(*uintptr)(unsafe.Add(pBuilder, 8))
	pNew = *(*uintptr)(unsafe.Add(pBuilder, 16))
	pSrc = (*TWhereInfo)(unsafe.Pointer(pWInfo)).FpTabList + 8 + uintptr((*TWhereLoop)(unsafe.Pointer(pNew)).FiTab)*80
	p = _allocateIndexInfo(tls, pWInfo, pWC, mUnusable, pSrc, unsafe.Pointer(&mNoOmit))
	if p == 0 {
		return int32(SQLITE_NOMEM)
	}
	(*TWhereLoop)(unsafe.Pointer(pNew)).FrSetup = 0
	(*TWhereLoop)(unsafe.Pointer(pNew)).FwsFlags = uint32(WHERE_VIRTUALTABLE)
	(*TWhereLoop)(unsafe.Pointer(pNew)).FnLTerm = uint16(0)
	libc.SetBitFieldPtr8Uint32(pNew+24+4, uint32(0), 0, 0x1)
	nConstraint = (*Tsqlite3_index_info)(unsafe.Pointer(p)).FnConstraint
	if _whereLoopResize(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, pNew, nConstraint) != 0 {
		_freeIndexInfo(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, p)
		return int32(SQLITE_NOMEM)
	}
	rc = _whereLoopAddVirtualOne(tls, pBuilder, mPrereq, uint64(18446744073709551615), uint16(0), p, mNoOmit, unsafe.Pointer(&bIn), unsafe.Pointer(&bRetry))
	if bRetry != 0 {
		rc = _whereLoopAddVirtualOne(tls, pBuilder, mPrereq, uint64(18446744073709551615), uint16(0), p, mNoOmit, unsafe.Pointer(&bIn), nil)
	}
	if v2 = rc == SQLITE_OK; v2 {
		v1 = (*TWhereLoop)(unsafe.Pointer(pNew)).Fprereq & ^mPrereq
		mBest = v1
	}
	if v2 && (v1 != 0 || bIn != 0) {
		seenZero = 0
		seenZeroNoIN = 0
		mPrev = uint64(0)
		mBestNoIn = uint64(0)
		if bIn != 0 {
			rc = _whereLoopAddVirtualOne(tls, pBuilder, mPrereq, uint64(18446744073709551615), uint16(WO_IN), p, mNoOmit, unsafe.Pointer(&bIn), nil)
			mBestNoIn = (*TWhereLoop)(unsafe.Pointer(pNew)).Fprereq & ^mPrereq
			if mBestNoIn == 0 {
				seenZero = int32(1)
				seenZeroNoIN = int32(1)
			}
		}
		for rc == SQLITE_OK {
			mNext = uint64(18446744073709551615)
			i = 0
			for {
				if !(i < nConstraint) {
					break
				}
				iTerm = (*(*Tsqlite3_index_constraint)(unsafe.Pointer((*Tsqlite3_index_info)(unsafe.Pointer(p)).FaConstraint + uintptr(i)*12))).FiTermOffset
				mThis = (*TWhereTerm)(unsafe.Pointer(_termFromWhereClause(tls, pWC, iTerm))).FprereqRight & ^mPrereq
				if mThis > mPrev && mThis < mNext {
					mNext = mThis
				}
				goto _3
			_3:
				;
				i = i + 1
			}
			mPrev = mNext
			if mNext == uint64(18446744073709551615) {
				break
			}
			if mNext == mBest || mNext == mBestNoIn {
				continue
			}
			rc = _whereLoopAddVirtualOne(tls, pBuilder, mPrereq, mNext|mPrereq, uint16(0), p, mNoOmit, unsafe.Pointer(&bIn), nil)
			if (*TWhereLoop)(unsafe.Pointer(pNew)).Fprereq == mPrereq {
				seenZero = int32(1)
				if bIn == 0 {
					seenZeroNoIN = int32(1)
				}
			}
		}
		if rc == SQLITE_OK && seenZero == 0 {
			rc = _whereLoopAddVirtualOne(tls, pBuilder, mPrereq, mPrereq, uint16(0), p, mNoOmit, unsafe.Pointer(&bIn), nil)
			if bIn == 0 {
				seenZeroNoIN = int32(1)
			}
		}
		if rc == SQLITE_OK && seenZeroNoIN == 0 {
			rc = _whereLoopAddVirtualOne(tls, pBuilder, mPrereq, mPrereq, uint16(WO_IN), p, mNoOmit, unsafe.Pointer(&bIn), nil)
		}
	}
	_freeIndexInfo(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, p)
	return rc
}

func _whereShortCut(tls *libc.TLS, pBuilder unsafe.Pointer) (r int32) {
	var iCur, j, opMask, v2 int32
	var pIdx, pItem, pLoop, pTab, pTerm, pWC, pWInfo uintptr
	var scan TWhereScan
	pWInfo = *(*uintptr)(pBuilder)
	if int32((*TWhereInfo)(unsafe.Pointer(pWInfo)).FwctrlFlags)&32 != 0 {
		return 0
	}
	pItem = (*TWhereInfo)(unsafe.Pointer(pWInfo)).FpTabList + 8
	pTab = (*TSrcItem)(unsafe.Pointer(pItem)).FpSTab
	if int32((*TTable)(unsafe.Pointer(pTab)).FeTabType) == 1 {
		return 0
	}
	if int32(*(*uint32)(unsafe.Pointer(pItem + 24 + 4))&0x2>>1) != 0 || int32(*(*uint32)(unsafe.Pointer(pItem + 24 + 4))&0x1>>0) != 0 {
		return 0
	}
	iCur = (*TSrcItem)(unsafe.Pointer(pItem)).FiCursor
	pWC = pWInfo + 104
	pLoop = *(*uintptr)(unsafe.Add(pBuilder, 16))
	(*TWhereLoop)(unsafe.Pointer(pLoop)).FwsFlags = uint32(0)
	(*TWhereLoop)(unsafe.Pointer(pLoop)).FnSkip = uint16(0)
	pTerm = _whereScanInit(tls, unsafe.Pointer(&scan), pWC, iCur, -int32(1), uint32(130), uintptr(0))
	for pTerm != 0 && (*TWhereTerm)(unsafe.Pointer(pTerm)).FprereqRight != 0 {
		pTerm = _whereScanNext(tls, unsafe.Pointer(&scan))
	}
	if pTerm != 0 {
		(*TWhereLoop)(unsafe.Pointer(pLoop)).FwsFlags = uint32(4353)
		*(*uintptr)(unsafe.Pointer((*TWhereLoop)(unsafe.Pointer(pLoop)).FaLTerm)) = pTerm
		(*TWhereLoop)(unsafe.Pointer(pLoop)).FnLTerm = uint16(1)
		(*(*struct {
			FnEq          Tu16
			FnBtm         Tu16
			FnTop         Tu16
			FnDistinctCol Tu16
			FpIndex       uintptr
			FpOrderBy     uintptr
		})(unsafe.Pointer(pLoop + 24))).FnEq = uint16(1)
		(*TWhereLoop)(unsafe.Pointer(pLoop)).FrRun = int16(33)
	} else {
		pIdx = (*TTable)(unsafe.Pointer(pTab)).FpIndex
		for {
			if !(pIdx != 0) {
				break
			}
			if !(int32((*TIndex)(unsafe.Pointer(pIdx)).FonError) != int32(0)) || (*TIndex)(unsafe.Pointer(pIdx)).FpPartIdxWhere != 0 || int32((*TIndex)(unsafe.Pointer(pIdx)).FnKeyCol) > int32(uint64(24)/uint64(8)) {
				goto _1
			}
			if int32(uint32(*(*uint16)(unsafe.Pointer(pIdx + 100))&0x8>>3)) != 0 {
				v2 = int32(130)
			} else {
				v2 = int32(WO_EQ)
			}
			opMask = v2
			j = 0
			for {
				if !(j < int32((*TIndex)(unsafe.Pointer(pIdx)).FnKeyCol)) {
					break
				}
				pTerm = _whereScanInit(tls, unsafe.Pointer(&scan), pWC, iCur, j, uint32(opMask), pIdx)
				for pTerm != 0 && (*TWhereTerm)(unsafe.Pointer(pTerm)).FprereqRight != 0 {
					pTerm = _whereScanNext(tls, unsafe.Pointer(&scan))
				}
				if pTerm == 0 {
					break
				}
				*(*uintptr)(unsafe.Pointer((*TWhereLoop)(unsafe.Pointer(pLoop)).FaLTerm + uintptr(j)*8)) = pTerm
				goto _3
			_3:
				;
				j = j + 1
			}
			if j != int32((*TIndex)(unsafe.Pointer(pIdx)).FnKeyCol) {
				goto _1
			}
			(*TWhereLoop)(unsafe.Pointer(pLoop)).FwsFlags = uint32(4609)
			if int32(uint32(*(*uint16)(unsafe.Pointer(pIdx + 100))&0x20>>5)) != 0 || (*TSrcItem)(unsafe.Pointer(pItem)).FcolUsed&(*TIndex)(unsafe.Pointer(pIdx)).FcolNotIdxed == 0 {
				*(*Tu32)(unsafe.Pointer(pLoop + 48)) |= uint32(WHERE_IDX_ONLY)
			}
			(*TWhereLoop)(unsafe.Pointer(pLoop)).FnLTerm = uint16(j)
			(*(*struct {
				FnEq          Tu16
				FnBtm         Tu16
				FnTop         Tu16
				FnDistinctCol Tu16
				FpIndex       uintptr
				FpOrderBy     uintptr
			})(unsafe.Pointer(pLoop + 24))).FnEq = uint16(j)
			(*(*struct {
				FnEq          Tu16
				FnBtm         Tu16
				FnTop         Tu16
				FnDistinctCol Tu16
				FpIndex       uintptr
				FpOrderBy     uintptr
			})(unsafe.Pointer(pLoop + 24))).FpIndex = pIdx
			(*TWhereLoop)(unsafe.Pointer(pLoop)).FrRun = int16(39)
			break
			goto _1
		_1:
			;
			pIdx = (*TIndex)(unsafe.Pointer(pIdx)).FpNext
		}
	}
	if (*TWhereLoop)(unsafe.Pointer(pLoop)).FwsFlags != 0 {
		(*TWhereLoop)(unsafe.Pointer(pLoop)).FnOut = int16(1)
		(*(*TWhereLevel)(unsafe.Pointer(pWInfo + 856))).FpWLoop = pLoop
		(*TWhereLoop)(unsafe.Pointer(pLoop)).FmaskSelf = uint64(1)
		(*(*TWhereLevel)(unsafe.Pointer(pWInfo + 856))).FiTabCur = iCur
		(*TWhereInfo)(unsafe.Pointer(pWInfo)).FnRowOut = int16(1)
		if (*TWhereInfo)(unsafe.Pointer(pWInfo)).FpOrderBy != 0 {
			(*TWhereInfo)(unsafe.Pointer(pWInfo)).FnOBSat = int8((*TExprList)(unsafe.Pointer((*TWhereInfo)(unsafe.Pointer(pWInfo)).FpOrderBy)).FnExpr)
		}
		if int32((*TWhereInfo)(unsafe.Pointer(pWInfo)).FwctrlFlags)&256 != 0 {
			(*TWhereInfo)(unsafe.Pointer(pWInfo)).FeDistinct = uint8(WHERE_DISTINCT_UNIQUE)
		}
		if int32(scan.FiEquiv) > 1 {
			*(*Tu32)(unsafe.Pointer(pLoop + 48)) |= uint32(WHERE_TRANSCONS)
		}
		return int32(1)
	}
	return 0
}

type Ttimespec = struct {
	Ftv_sec  Ttime_t
	Ftv_nsec int64
}

func Xsqlite3_set_clientdata(tls *libc.TLS, db uintptr, zName uintptr, pData uintptr, __ccgo_fp_xDestructor uintptr) (r int32) {
	var n Tsize_t
	var p, pp uintptr
	Xsqlite3_mutex_enter(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	pp = db + 816
	p = (*Tsqlite3)(unsafe.Pointer(db)).FpDbData
	for {
		if !(p != 0 && libc.Xstrcmp(tls, p+24, zName) != 0) {
			break
		}
		pp = p
		goto _1
	_1:
		;
		p = (*TDbClientData)(unsafe.Pointer(p)).FpNext
	}
	if p != 0 {
		if (*TDbClientData)(unsafe.Pointer(p)).FxDestructor != 0 {
			(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TDbClientData)(unsafe.Pointer(p)).FxDestructor})))(tls, (*TDbClientData)(unsafe.Pointer(p)).FpData)
		}
		if pData == 0 {
			*(*uintptr)(unsafe.Pointer(pp)) = (*TDbClientData)(unsafe.Pointer(p)).FpNext
			Xsqlite3_free(tls, p)
			Xsqlite3_mutex_leave(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
			return SQLITE_OK
		}
	} else {
		if pData == 0 {
			Xsqlite3_mutex_leave(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
			return SQLITE_OK
		} else {
			n = libc.Xstrlen(tls, zName)
			p = Xsqlite3_malloc64(tls, uint64(uint64(24)+(n+uint64(1))))
			if p == 0 {
				if __ccgo_fp_xDestructor != 0 {
					(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{__ccgo_fp_xDestructor})))(tls, pData)
				}
				Xsqlite3_mutex_leave(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
				return int32(SQLITE_NOMEM)
			}
			libc.Xmemcpy(tls, p+24, zName, n+1)
			(*TDbClientData)(unsafe.Pointer(p)).FpNext = (*Tsqlite3)(unsafe.Pointer(db)).FpDbData
			(*Tsqlite3)(unsafe.Pointer(db)).FpDbData = p
		}
	}
	(*TDbClientData)(unsafe.Pointer(p)).FpData = pData
	(*TDbClientData)(unsafe.Pointer(p)).FxDestructor = __ccgo_fp_xDestructor
	Xsqlite3_mutex_leave(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	return SQLITE_OK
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

func _sqlite3VdbeSorterWrite(tls *libc.TLS, pCsr uintptr, pVal uintptr) (r int32) {
	var aNew, pNew, pSorter, v1 uintptr
	var bFlush, iListOff, nMin, rc, t int32
	var nNew Tsqlite3_int64
	var nPMA, nReq Ti64
	rc = SQLITE_OK
	pSorter = *(*uintptr)(unsafe.Pointer(pCsr + 48))
	t = int32(uint32(*(*Tu8)(unsafe.Pointer((*TMem)(unsafe.Pointer(pVal)).Fz + 1))))
	if t >= 128 {
		_sqlite3GetVarint32(tls, (*TMem)(unsafe.Pointer(pVal)).Fz+1, unsafe.Pointer(&t))
	}
	if t > 0 && t < 10 {
		if t == 7 {
			v1 = pSorter + 92
			*(*Tu8)(unsafe.Pointer(v1)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v1))) & int32(4))
		} else {
			v1 = pSorter + 92
			*(*Tu8)(unsafe.Pointer(v1)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v1))) & int32(5))
		}
	} else {
		if t > 10 && t&1 != 0 {
			v1 = pSorter + 92
			*(*Tu8)(unsafe.Pointer(v1)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v1))) & int32(2))
		} else {
			(*TVdbeSorter)(unsafe.Pointer(pSorter)).FtypeMask = uint8(0)
		}
	}
	nReq = int64(uint64((*TMem)(unsafe.Pointer(pVal)).Fn) + 16)
	nPMA = int64((*TMem)(unsafe.Pointer(pVal)).Fn + _sqlite3VarintLen(tls, uint64((*TMem)(unsafe.Pointer(pVal)).Fn)))
	if (*TVdbeSorter)(unsafe.Pointer(pSorter)).FmxPmaSize != 0 {
		if (*TVdbeSorter)(unsafe.Pointer(pSorter)).Flist.FaMemory != 0 {
			bFlush = libc.BoolInt32((*TVdbeSorter)(unsafe.Pointer(pSorter)).FiMemory != 0 && int64((*TVdbeSorter)(unsafe.Pointer(pSorter)).FiMemory)+nReq > int64((*TVdbeSorter)(unsafe.Pointer(pSorter)).FmxPmaSize))
		} else {
			bFlush = libc.BoolInt32((*TVdbeSorter)(unsafe.Pointer(pSorter)).Flist.FszPMA > int64((*TVdbeSorter)(unsafe.Pointer(pSorter)).FmxPmaSize) || (*TVdbeSorter)(unsafe.Pointer(pSorter)).Flist.FszPMA > int64((*TVdbeSorter)(unsafe.Pointer(pSorter)).FmnPmaSize) && _sqlite3HeapNearlyFull(tls) != 0)
		}
		if bFlush != 0 {
			rc = _vdbeSorterFlushPMA(tls, pSorter)
			(*TVdbeSorter)(unsafe.Pointer(pSorter)).Flist.FszPMA = 0
			(*TVdbeSorter)(unsafe.Pointer(pSorter)).FiMemory = 0
		}
	}
	(*TVdbeSorter)(unsafe.Pointer(pSorter)).Flist.FszPMA += nPMA
	if nPMA > int64((*TVdbeSorter)(unsafe.Pointer(pSorter)).FmxKeysize) {
		(*TVdbeSorter)(unsafe.Pointer(pSorter)).FmxKeysize = int32(nPMA)
	}
	if (*TVdbeSorter)(unsafe.Pointer(pSorter)).Flist.FaMemory != 0 {
		nMin = int32(int64((*TVdbeSorter)(unsafe.Pointer(pSorter)).FiMemory) + nReq)
		if nMin > (*TVdbeSorter)(unsafe.Pointer(pSorter)).FnMemory {
			nNew = int64(2) * int64((*TVdbeSorter)(unsafe.Pointer(pSorter)).FnMemory)
			iListOff = -int32(1)
			if (*TVdbeSorter)(unsafe.Pointer(pSorter)).Flist.FpList != 0 {
				iListOff = int32(int64((*TVdbeSorter)(unsafe.Pointer(pSorter)).Flist.FpList) - int64((*TVdbeSorter)(unsafe.Pointer(pSorter)).Flist.FaMemory))
			}
			for nNew < int64(nMin) {
				nNew = nNew * 2
			}
			if nNew > int64((*TVdbeSorter)(unsafe.Pointer(pSorter)).FmxPmaSize) {
				nNew = int64((*TVdbeSorter)(unsafe.Pointer(pSorter)).FmxPmaSize)
			}
			if nNew < int64(nMin) {
				nNew = int64(nMin)
			}
			aNew = _sqlite3Realloc(tls, (*TVdbeSorter)(unsafe.Pointer(pSorter)).Flist.FaMemory, uint64(nNew))
			if !(aNew != 0) {
				return int32(SQLITE_NOMEM)
			}
			if iListOff >= 0 {
				(*TVdbeSorter)(unsafe.Pointer(pSorter)).Flist.FpList = aNew + uintptr(iListOff)
			}
			(*TVdbeSorter)(unsafe.Pointer(pSorter)).Flist.FaMemory = aNew
			(*TVdbeSorter)(unsafe.Pointer(pSorter)).FnMemory = int32(nNew)
		}
		pNew = (*TVdbeSorter)(unsafe.Pointer(pSorter)).Flist.FaMemory + uintptr((*TVdbeSorter)(unsafe.Pointer(pSorter)).FiMemory)
		v1 = pSorter + 80
		*(*int32)(unsafe.Pointer(v1)) = int32(int64(*(*int32)(unsafe.Pointer(v1))) + (nReq+int64(7))&int64(-8))
		if (*TVdbeSorter)(unsafe.Pointer(pSorter)).Flist.FpList != 0 {
			*(*int32)(unsafe.Pointer(&(*TSorterRecord)(unsafe.Pointer(pNew)).Fu)) = int32(int64((*TVdbeSorter)(unsafe.Pointer(pSorter)).Flist.FpList) - int64((*TVdbeSorter)(unsafe.Pointer(pSorter)).Flist.FaMemory))
		}
	} else {
		pNew = _sqlite3Malloc(tls, uint64(nReq))
		if pNew == 0 {
			return int32(SQLITE_NOMEM)
		}
		*(*uintptr)(unsafe.Pointer(pNew + 8)) = (*TVdbeSorter)(unsafe.Pointer(pSorter)).Flist.FpList
	}
	libc.Xmemcpy(tls, pNew+uintptr(16), (*TMem)(unsafe.Pointer(pVal)).Fz, uint64((*TMem)(unsafe.Pointer(pVal)).Fn))
	(*TSorterRecord)(unsafe.Pointer(pNew)).FnVal = (*TMem)(unsafe.Pointer(pVal)).Fn
	(*TVdbeSorter)(unsafe.Pointer(pSorter)).Flist.FpList = pNew
	return rc
}

func _valueFromValueList(tls *libc.TLS, pVal uintptr, ppOut uintptr, bNext int32) (r int32) {
	bp := tls.Alloc(64)
	defer tls.Free(64)
	var dummy, iOff, rc, v1 int32
	var iSerial, sz Tu32
	var pOut, pRhs, zBuf uintptr
	var _ TMem
	*(*uintptr)(unsafe.Pointer(ppOut)) = uintptr(0)
	if pVal == 0 {
		return _sqlite3MisuseError(tls, int32(94771))
	}
	if int32((*Tsqlite3_value)(unsafe.Pointer(pVal)).Fflags)&4096 == 0 || (*Tsqlite3_value)(unsafe.Pointer(pVal)).FxDel != __ccgo_fp(callback_sqlite3VdbeValueListFree()) {
		return int32(SQLITE_ERROR)
	} else {
		pRhs = (*Tsqlite3_value)(unsafe.Pointer(pVal)).Fz
	}
	if bNext != 0 {
		rc = _sqlite3BtreeNext(tls, (*TValueList)(unsafe.Pointer(pRhs)).FpCsr, 0)
	} else {
		dummy = 0
		rc = _sqlite3BtreeFirst(tls, (*TValueList)(unsafe.Pointer(pRhs)).FpCsr, unsafe.Pointer(&dummy))
		if _sqlite3BtreeEof(tls, (*TValueList)(unsafe.Pointer(pRhs)).FpCsr) != 0 {
			rc = int32(SQLITE_DONE)
		}
	}
	if rc == SQLITE_OK {
		*(*[56]byte)(unsafe.Pointer(bp)) = [56]byte{}
		sz = _sqlite3BtreePayloadSize(tls, (*TValueList)(unsafe.Pointer(pRhs)).FpCsr)
		rc = _sqlite3VdbeMemFromBtreeZeroOffset(tls, (*TValueList)(unsafe.Pointer(pRhs)).FpCsr, sz, bp)
		if rc == SQLITE_OK {
			zBuf = (*(*TMem)(unsafe.Pointer(bp))).Fz
			pOut = (*TValueList)(unsafe.Pointer(pRhs)).FpOut
			if int32(*(*Tu8)(unsafe.Pointer(zBuf + 1))) < int32(128) {
				iSerial = uint32(*(*Tu8)(unsafe.Pointer(zBuf + 1)))
				v1 = int32(1)
			} else {
				v1 = int32(_sqlite3GetVarint32(tls, zBuf+1, unsafe.Pointer(&iSerial)))
			}
			iOff = int32(1) + int32(uint8(v1))
			_sqlite3VdbeSerialGet(tls, zBuf+uintptr(iOff), iSerial, pOut)
			(*Tsqlite3_value)(unsafe.Pointer(pOut)).Fenc = (*Tsqlite3)(unsafe.Pointer((*Tsqlite3_value)(unsafe.Pointer(pOut)).Fdb)).Fenc
			if int32((*Tsqlite3_value)(unsafe.Pointer(pOut)).Fflags)&16384 != 0 && _sqlite3VdbeMemMakeWriteable(tls, pOut) != 0 {
				rc = int32(SQLITE_NOMEM)
			} else {
				*(*uintptr)(unsafe.Pointer(ppOut)) = pOut
			}
		}
		_sqlite3VdbeMemRelease(tls, bp)
	}
	return rc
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

func _vdbePmaReadBlob(tls *libc.TLS, p uintptr, nByte int32, ppOut unsafe.Pointer) (r int32) {
	tls.Alloc(16)
	defer tls.Free(16)
	var aNew, aNext uintptr
	var iBuf, nAvail, nCopy, nRead, nRem, rc, rc1 int32
	var nNew Tsqlite3_int64
	var v1 int64
	if (*TPmaReader)(unsafe.Pointer(p)).FaMap != 0 {
		*(*uintptr)(ppOut) = (*TPmaReader)(unsafe.Pointer(p)).FaMap + uintptr((*TPmaReader)(unsafe.Pointer(p)).FiReadOff)
		*(*Ti64)(unsafe.Pointer(p)) += int64(nByte)
		return SQLITE_OK
	}
	iBuf = int32((*TPmaReader)(unsafe.Pointer(p)).FiReadOff % int64((*TPmaReader)(unsafe.Pointer(p)).FnBuffer))
	if iBuf == 0 {
		if (*TPmaReader)(unsafe.Pointer(p)).FiEof-(*TPmaReader)(unsafe.Pointer(p)).FiReadOff > int64((*TPmaReader)(unsafe.Pointer(p)).FnBuffer) {
			nRead = (*TPmaReader)(unsafe.Pointer(p)).FnBuffer
		} else {
			nRead = int32((*TPmaReader)(unsafe.Pointer(p)).FiEof - (*TPmaReader)(unsafe.Pointer(p)).FiReadOff)
		}
		rc = _sqlite3OsRead(tls, (*TPmaReader)(unsafe.Pointer(p)).FpFd, (*TPmaReader)(unsafe.Pointer(p)).FaBuffer, nRead, (*TPmaReader)(unsafe.Pointer(p)).FiReadOff)
		if rc != SQLITE_OK {
			return rc
		}
	}
	nAvail = (*TPmaReader)(unsafe.Pointer(p)).FnBuffer - iBuf
	if nByte <= nAvail {
		*(*uintptr)(ppOut) = (*TPmaReader)(unsafe.Pointer(p)).FaBuffer + uintptr(iBuf)
		*(*Ti64)(unsafe.Pointer(p)) += int64(nByte)
	} else {
		if (*TPmaReader)(unsafe.Pointer(p)).FnAlloc < nByte {
			if int64(128) > int64(2)*int64((*TPmaReader)(unsafe.Pointer(p)).FnAlloc) {
				v1 = int64(128)
			} else {
				v1 = int64(2) * int64((*TPmaReader)(unsafe.Pointer(p)).FnAlloc)
			}
			nNew = v1
			for int64(nByte) > nNew {
				nNew = nNew * 2
			}
			aNew = _sqlite3Realloc(tls, (*TPmaReader)(unsafe.Pointer(p)).FaAlloc, uint64(nNew))
			if !(aNew != 0) {
				return int32(SQLITE_NOMEM)
			}
			(*TPmaReader)(unsafe.Pointer(p)).FnAlloc = int32(nNew)
			(*TPmaReader)(unsafe.Pointer(p)).FaAlloc = aNew
		}
		libc.Xmemcpy(tls, (*TPmaReader)(unsafe.Pointer(p)).FaAlloc, (*TPmaReader)(unsafe.Pointer(p)).FaBuffer+uintptr(iBuf), uint64(nAvail))
		*(*Ti64)(unsafe.Pointer(p)) += int64(nAvail)
		nRem = nByte - nAvail
		for nRem > 0 {
			aNext = uintptr(0)
			nCopy = nRem
			if nRem > (*TPmaReader)(unsafe.Pointer(p)).FnBuffer {
				nCopy = (*TPmaReader)(unsafe.Pointer(p)).FnBuffer
			}
			rc1 = _vdbePmaReadBlob(tls, p, nCopy, unsafe.Pointer(&aNext))
			if rc1 != SQLITE_OK {
				return rc1
			}
			libc.Xmemcpy(tls, (*TPmaReader)(unsafe.Pointer(p)).FaAlloc+uintptr(nByte-nRem), aNext, uint64(nCopy))
			nRem = nRem - nCopy
		}
		*(*uintptr)(ppOut) = (*TPmaReader)(unsafe.Pointer(p)).FaAlloc
	}
	return SQLITE_OK
}

func _whereClauseInsert(tls *libc.TLS, pWC uintptr, p uintptr, wtFlags Tu16) (r int32) {
	var db, pOld, pTerm, v3 uintptr
	var idx, v1, v2 int32
	if (*TWhereClause)(unsafe.Pointer(pWC)).FnTerm >= (*TWhereClause)(unsafe.Pointer(pWC)).FnSlot {
		pOld = (*TWhereClause)(unsafe.Pointer(pWC)).Fa
		db = (*TParse)(unsafe.Pointer((*TWhereInfo)(unsafe.Pointer((*TWhereClause)(unsafe.Pointer(pWC)).FpWInfo)).FpParse)).Fdb
		(*TWhereClause)(unsafe.Pointer(pWC)).Fa = _sqlite3WhereMalloc(tls, (*TWhereClause)(unsafe.Pointer(pWC)).FpWInfo, uint64(uint64(56)*uint64((*TWhereClause)(unsafe.Pointer(pWC)).FnSlot)*2))
		if (*TWhereClause)(unsafe.Pointer(pWC)).Fa == 0 {
			if int32(wtFlags)&1 != 0 {
				_sqlite3ExprDelete(tls, unsafe.Pointer(db), p)
			}
			(*TWhereClause)(unsafe.Pointer(pWC)).Fa = pOld
			return 0
		}
		libc.Xmemcpy(tls, (*TWhereClause)(unsafe.Pointer(pWC)).Fa, pOld, uint64(56)*uint64((*TWhereClause)(unsafe.Pointer(pWC)).FnTerm))
		(*TWhereClause)(unsafe.Pointer(pWC)).FnSlot = (*TWhereClause)(unsafe.Pointer(pWC)).FnSlot * 2
	}
	v3 = pWC + 20
	v2 = *(*int32)(unsafe.Pointer(v3))
	*(*int32)(unsafe.Pointer(v3)) = *(*int32)(unsafe.Pointer(v3)) + 1
	v1 = v2
	idx = v1
	pTerm = (*TWhereClause)(unsafe.Pointer(pWC)).Fa + uintptr(v1)*56
	if int32(wtFlags)&2 == 0 {
		(*TWhereClause)(unsafe.Pointer(pWC)).FnBase = (*TWhereClause)(unsafe.Pointer(pWC)).FnTerm
	}
	if p != 0 && (*TExpr)(unsafe.Pointer(p)).Fflags&uint32(524288) != 0 {
		(*TWhereTerm)(unsafe.Pointer(pTerm)).FtruthProb = int16(int32(_sqlite3LogEst(tls, uint64((*TExpr)(unsafe.Pointer(p)).FiTable))) - 270)
	} else {
		(*TWhereTerm)(unsafe.Pointer(pTerm)).FtruthProb = int16(1)
	}
	(*TWhereTerm)(unsafe.Pointer(pTerm)).FpExpr = _sqlite3ExprSkipCollateAndLikely(tls, p)
	(*TWhereTerm)(unsafe.Pointer(pTerm)).FwtFlags = wtFlags
	(*TWhereTerm)(unsafe.Pointer(pTerm)).FpWC = pWC
	(*TWhereTerm)(unsafe.Pointer(pTerm)).FiParent = -int32(1)
	libc.Xmemset(tls, pTerm+20, 0, uint64(36))
	return idx
}

func _whereLoopAddOr(tls *libc.TLS, pBuilder unsafe.Pointer, mPrereq TBitmask, mUnusable TBitmask) (r int32) {
	bp := tls.Alloc(656)
	defer tls.Free(656)
	var i, iCur, j, once, rc int32
	var pItem, pNew, pOrTerm, pOrWC, pOrWCEnd, pTerm, pWC, pWCEnd, pWInfo uintptr
	var sSubBuild TWhereLoopBuilder
	var _ TWhereOrSet
	var _ TWhereOrSet
	var _ TWhereOrSet
	var _ TWhereClause
	pWInfo = *(*uintptr)(pBuilder)
	rc = SQLITE_OK
	pWC = *(*uintptr)(unsafe.Add(pBuilder, 8))
	pWCEnd = (*TWhereClause)(unsafe.Pointer(pWC)).Fa + uintptr((*TWhereClause)(unsafe.Pointer(pWC)).FnTerm)*56
	pNew = *(*uintptr)(unsafe.Add(pBuilder, 16))
	*(*[56]byte)(unsafe.Pointer(bp + 488)) = [56]byte{}
	pItem = (*TWhereInfo)(unsafe.Pointer(pWInfo)).FpTabList + 8 + uintptr((*TWhereLoop)(unsafe.Pointer(pNew)).FiTab)*80
	iCur = (*TSrcItem)(unsafe.Pointer(pItem)).FiCursor
	if int32((*TSrcItem)(unsafe.Pointer(pItem)).Ffg.Fjointype)&16 != 0 {
		return SQLITE_OK
	}
	pTerm = (*TWhereClause)(unsafe.Pointer(pWC)).Fa
	for {
		if !(pTerm < pWCEnd && rc == SQLITE_OK) {
			break
		}
		if int32((*TWhereTerm)(unsafe.Pointer(pTerm)).FeOperator)&512 != 0 && (*TWhereOrInfo)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pTerm + 32)))).Findexable&(*TWhereLoop)(unsafe.Pointer(pNew)).FmaskSelf != 0 {
			pOrWC = *(*uintptr)(unsafe.Pointer(pTerm + 32))
			pOrWCEnd = (*TWhereClause)(unsafe.Pointer(pOrWC)).Fa + uintptr((*TWhereClause)(unsafe.Pointer(pOrWC)).FnTerm)*56
			once = int32(1)
			sSubBuild = *(*TWhereLoopBuilder)(pBuilder)
			sSubBuild.FpOrSet = bp + 544
			pOrTerm = (*TWhereClause)(unsafe.Pointer(pOrWC)).Fa
			for {
				if !(pOrTerm < pOrWCEnd) {
					break
				}
				if int32((*TWhereTerm)(unsafe.Pointer(pOrTerm)).FeOperator)&1024 != 0 {
					sSubBuild.FpWC = *(*uintptr)(unsafe.Pointer(pOrTerm + 32))
				} else {
					if (*TWhereTerm)(unsafe.Pointer(pOrTerm)).FleftCursor == iCur {
						(*(*TWhereClause)(unsafe.Pointer(bp))).FpWInfo = (*TWhereClause)(unsafe.Pointer(pWC)).FpWInfo
						(*(*TWhereClause)(unsafe.Pointer(bp))).FpOuter = pWC
						(*(*TWhereClause)(unsafe.Pointer(bp))).Fop = uint8(TK_AND)
						(*(*TWhereClause)(unsafe.Pointer(bp))).FnTerm = int32(1)
						(*(*TWhereClause)(unsafe.Pointer(bp))).FnBase = int32(1)
						(*(*TWhereClause)(unsafe.Pointer(bp))).Fa = pOrTerm
						sSubBuild.FpWC = bp
					} else {
						goto _2
					}
				}
				(*(*TWhereOrSet)(unsafe.Pointer(bp + 544))).Fn = uint16(0)
				if int32((*TTable)(unsafe.Pointer((*TSrcItem)(unsafe.Pointer(pItem)).FpSTab)).FeTabType) == 1 {
					rc = _whereLoopAddVirtual(tls, unsafe.Pointer(&sSubBuild), mPrereq, mUnusable)
				} else {
					rc = _whereLoopAddBtree(tls, unsafe.Pointer(&sSubBuild), mPrereq)
				}
				if rc == SQLITE_OK {
					rc = _whereLoopAddOr(tls, unsafe.Pointer(&sSubBuild), mPrereq, mUnusable)
				}
				if int32((*(*TWhereOrSet)(unsafe.Pointer(bp + 544))).Fn) == 0 {
					(*(*TWhereOrSet)(unsafe.Pointer(bp + 488))).Fn = uint16(0)
					break
				} else {
					if once != 0 {
						_whereOrMove(tls, bp+488, bp+544)
						once = 0
					} else {
						_whereOrMove(tls, bp+600, bp+488)
						(*(*TWhereOrSet)(unsafe.Pointer(bp + 488))).Fn = uint16(0)
						i = 0
						for {
							if !(i < int32((*(*TWhereOrSet)(unsafe.Pointer(bp + 600))).Fn)) {
								break
							}
							j = 0
							for {
								if !(j < int32((*(*TWhereOrSet)(unsafe.Pointer(bp + 544))).Fn)) {
									break
								}
								_whereOrInsert(tls, unsafe.Pointer(bp+488), (*(*TWhereOrCost)(unsafe.Pointer(bp + 600 + 8 + uintptr(i)*16))).Fprereq|(*(*TWhereOrCost)(unsafe.Pointer(bp + 544 + 8 + uintptr(j)*16))).Fprereq, _sqlite3LogEstAdd(tls, (*(*TWhereOrCost)(unsafe.Pointer(bp + 600 + 8 + uintptr(i)*16))).FrRun, (*(*TWhereOrCost)(unsafe.Pointer(bp + 544 + 8 + uintptr(j)*16))).FrRun), _sqlite3LogEstAdd(tls, (*(*TWhereOrCost)(unsafe.Pointer(bp + 600 + 8 + uintptr(i)*16))).FnOut, (*(*TWhereOrCost)(unsafe.Pointer(bp + 544 + 8 + uintptr(j)*16))).FnOut))
								goto _4
							_4:
								;
								j = j + 1
							}
							goto _3
						_3:
							;
							i = i + 1
						}
					}
				}
				goto _2
			_2:
				;
				pOrTerm += 56
			}
			(*TWhereLoop)(unsafe.Pointer(pNew)).FnLTerm = uint16(1)
			*(*uintptr)(unsafe.Pointer((*TWhereLoop)(unsafe.Pointer(pNew)).FaLTerm)) = pTerm
			(*TWhereLoop)(unsafe.Pointer(pNew)).FwsFlags = uint32(WHERE_MULTI_OR)
			(*TWhereLoop)(unsafe.Pointer(pNew)).FrSetup = 0
			(*TWhereLoop)(unsafe.Pointer(pNew)).FiSortIdx = uint8(0)
			*(*[24]byte)(unsafe.Pointer(pNew + 24)) = [24]byte{}
			i = 0
			for {
				if !(rc == SQLITE_OK && i < int32((*(*TWhereOrSet)(unsafe.Pointer(bp + 488))).Fn)) {
					break
				}
				(*TWhereLoop)(unsafe.Pointer(pNew)).FrRun = int16(int32((*(*TWhereOrCost)(unsafe.Pointer(bp + 488 + 8 + uintptr(i)*16))).FrRun) + 1)
				(*TWhereLoop)(unsafe.Pointer(pNew)).FnOut = (*(*TWhereOrCost)(unsafe.Pointer(bp + 488 + 8 + uintptr(i)*16))).FnOut
				(*TWhereLoop)(unsafe.Pointer(pNew)).Fprereq = (*(*TWhereOrCost)(unsafe.Pointer(bp + 488 + 8 + uintptr(i)*16))).Fprereq
				rc = _whereLoopInsert(tls, pBuilder, pNew)
				goto _5
			_5:
				;
				i = i + 1
			}
		}
		goto _1
	_1:
		;
		pTerm += 56
	}
	return rc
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

func _addOp4IntSlow(tls *libc.TLS, p uintptr, op int32, p1 int32, p2 int32, p3 int32, p4 int32) (r int32) {
	var addr int32
	var pOp uintptr
	addr = _sqlite3VdbeAddOp3(tls, p, op, p1, p2, p3)
	if int32((*Tsqlite3)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).Fdb)).FmallocFailed) == 0 {
		pOp = (*TVdbe)(unsafe.Pointer(p)).FaOp + uintptr(addr)*24
		(*TVdbeOp)(unsafe.Pointer(pOp)).Fp4type = int8(-3)
		(*TVdbeOp)(unsafe.Pointer(pOp)).Fp4.Fi = p4
	}
	return addr
}

func _finalizeAggFunctions(tls *libc.TLS, pParse uintptr, pAggInfo uintptr) {
	var i, iBaseCol, iTop, j, nArg, nKey, regAgg, regSubtype, v4 int32
	var pF, pList, v uintptr
	v = (*TParse)(unsafe.Pointer(pParse)).FpVdbe
	i = 0
	pF = (*TAggInfo)(unsafe.Pointer(pAggInfo)).FaFunc
	for {
		if !(i < (*TAggInfo)(unsafe.Pointer(pAggInfo)).FnFunc) {
			break
		}
		if (*TParse)(unsafe.Pointer(pParse)).FnErr != 0 {
			return
		}
		pList = *(*uintptr)(unsafe.Pointer((*TAggInfo_func)(unsafe.Pointer(pF)).FpFExpr + 32))
		if (*TAggInfo_func)(unsafe.Pointer(pF)).FiOBTab >= 0 {
			nArg = (*TExprList)(unsafe.Pointer(pList)).FnExpr
			regAgg = _sqlite3GetTempRange(tls, pParse, nArg)
			if int32((*TAggInfo_func)(unsafe.Pointer(pF)).FbOBPayload) == 0 {
				nKey = 0
			} else {
				nKey = (*TExprList)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer((*TExpr)(unsafe.Pointer((*TAggInfo_func)(unsafe.Pointer(pF)).FpFExpr)).FpLeft + 32)))).FnExpr
				if !((*TAggInfo_func)(unsafe.Pointer(pF)).FbOBUnique != 0) {
					nKey = nKey + 1
				}
			}
			iTop = _sqlite3VdbeAddOp1(tls, v, int32(OP_Rewind), (*TAggInfo_func)(unsafe.Pointer(pF)).FiOBTab)
			j = nArg - 1
			for {
				if !(j >= 0) {
					break
				}
				_sqlite3VdbeAddOp3(tls, v, int32(OP_Column), (*TAggInfo_func)(unsafe.Pointer(pF)).FiOBTab, nKey+j, regAgg+j)
				goto _2
			_2:
				;
				j = j - 1
			}
			if (*TAggInfo_func)(unsafe.Pointer(pF)).FbUseSubtype != 0 {
				regSubtype = _sqlite3GetTempReg(tls, pParse)
				iBaseCol = nKey + nArg + libc.BoolInt32(int32((*TAggInfo_func)(unsafe.Pointer(pF)).FbOBPayload) == 0 && int32((*TAggInfo_func)(unsafe.Pointer(pF)).FbOBUnique) == 0)
				j = nArg - 1
				for {
					if !(j >= 0) {
						break
					}
					_sqlite3VdbeAddOp3(tls, v, int32(OP_Column), (*TAggInfo_func)(unsafe.Pointer(pF)).FiOBTab, iBaseCol+j, regSubtype)
					_sqlite3VdbeAddOp2(tls, v, int32(OP_SetSubtype), regSubtype, regAgg+j)
					goto _3
				_3:
					;
					j = j - 1
				}
				_sqlite3ReleaseTempReg(tls, pParse, regSubtype)
			}
			_sqlite3VdbeAddOp3(tls, v, int32(OP_AggStep), 0, regAgg, (*TAggInfo)(unsafe.Pointer(pAggInfo)).FiFirstReg+(*TAggInfo)(unsafe.Pointer(pAggInfo)).FnColumn+i)
			_sqlite3VdbeAppendP4(tls, v, (*TAggInfo_func)(unsafe.Pointer(pF)).FpFunc, -int32(8))
			_sqlite3VdbeChangeP5(tls, v, uint16(nArg))
			_sqlite3VdbeAddOp2(tls, v, int32(OP_Next), (*TAggInfo_func)(unsafe.Pointer(pF)).FiOBTab, iTop+1)
			_sqlite3VdbeJumpHere(tls, v, iTop)
			_sqlite3ReleaseTempRange(tls, pParse, regAgg, nArg)
		}
		if pList != 0 {
			v4 = (*TExprList)(unsafe.Pointer(pList)).FnExpr
		} else {
			v4 = 0
		}
		_sqlite3VdbeAddOp2(tls, v, int32(OP_AggFinal), (*TAggInfo)(unsafe.Pointer(pAggInfo)).FiFirstReg+(*TAggInfo)(unsafe.Pointer(pAggInfo)).FnColumn+i, v4)
		_sqlite3VdbeAppendP4(tls, v, (*TAggInfo_func)(unsafe.Pointer(pF)).FpFunc, -int32(8))
		goto _1
	_1:
		;
		i = i + 1
		pF += 32
	}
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

func _sqlite3CopySortOrder(tls *libc.TLS, p1 uintptr, p2 uintptr) (r int32) {
	var ii int32
	var sortFlags Tu8
	if p2 != 0 && (*TExprList)(unsafe.Pointer(p1)).FnExpr == (*TExprList)(unsafe.Pointer(p2)).FnExpr {
		ii = 0
		for {
			if !(ii < (*TExprList)(unsafe.Pointer(p1)).FnExpr) {
				break
			}
			sortFlags = uint8(int32((*(*TExprList_item)(unsafe.Pointer(p2 + 8 + uintptr(ii)*32))).Ffg.FsortFlags) & 1)
			(*(*TExprList_item)(unsafe.Pointer(p1 + 8 + uintptr(ii)*32))).Ffg.FsortFlags = sortFlags
			goto _1
		_1:
			;
			ii = ii + 1
		}
		return int32(1)
	} else {
		return 0
	}
	return r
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

func _sqlite3IdListDup(tls *libc.TLS, db uintptr, p uintptr) (r uintptr) {
	var i int32
	var pNew, pNewItem, pOldItem uintptr
	if p == 0 {
		return uintptr(0)
	}
	pNew = _sqlite3DbMallocRawNN(tls, db, uint64(uint64(8)+uint64((*TIdList)(unsafe.Pointer(p)).FnId)*uint64(8)))
	if pNew == 0 {
		return uintptr(0)
	}
	(*TIdList)(unsafe.Pointer(pNew)).FnId = (*TIdList)(unsafe.Pointer(p)).FnId
	i = 0
	for {
		if !(i < (*TIdList)(unsafe.Pointer(p)).FnId) {
			break
		}
		pNewItem = pNew + 8 + uintptr(i)*8
		pOldItem = p + 8 + uintptr(i)*8
		(*TIdList_item)(unsafe.Pointer(pNewItem)).FzName = _sqlite3DbStrDup(tls, db, (*TIdList_item)(unsafe.Pointer(pOldItem)).FzName)
		goto _1
	_1:
		;
		i = i + 1
	}
	return pNew
}

func _sqlite3Strlen30(tls *libc.TLS, z uintptr) (r int32) {
	if z == 0 {
		return 0
	}
	return int32(0x3fffffff) & int32(libc.Xstrlen(tls, z))
}

func _sqlite3TableAffinity(tls *libc.TLS, v uintptr, pTab uintptr, iReg int32) {
	var i, p3 int32
	var pPrev, zColAff uintptr
	if (*TTable)(unsafe.Pointer(pTab)).FtabFlags&65536 != 0 {
		if iReg == 0 {
			_sqlite3VdbeAppendP4(tls, v, pTab, -int32(5))
			pPrev = _sqlite3VdbeGetLastOp(tls, v)
			(*TVdbeOp)(unsafe.Pointer(pPrev)).Fopcode = uint8(OP_TypeCheck)
			p3 = (*TVdbeOp)(unsafe.Pointer(pPrev)).Fp3
			(*TVdbeOp)(unsafe.Pointer(pPrev)).Fp3 = 0
			_sqlite3VdbeAddOp3(tls, v, int32(OP_MakeRecord), (*TVdbeOp)(unsafe.Pointer(pPrev)).Fp1, (*TVdbeOp)(unsafe.Pointer(pPrev)).Fp2, p3)
		} else {
			_sqlite3VdbeAddOp2(tls, v, int32(OP_TypeCheck), iReg, int32((*TTable)(unsafe.Pointer(pTab)).FnNVCol))
			_sqlite3VdbeAppendP4(tls, v, pTab, -int32(5))
		}
		return
	}
	zColAff = (*TTable)(unsafe.Pointer(pTab)).FzColAff
	if zColAff == 0 {
		zColAff = _sqlite3TableAffinityStr(tls, uintptr(0), pTab)
		if !(zColAff != 0) {
			_sqlite3OomFault(tls, _sqlite3VdbeDb(tls, v))
			return
		}
		(*TTable)(unsafe.Pointer(pTab)).FzColAff = zColAff
	}
	i = int32(libc.Xstrlen(tls, zColAff) & uint64(1073741823))
	if i != 0 {
		if iReg != 0 {
			_sqlite3VdbeAddOp4(tls, v, int32(OP_Affinity), iReg, i, 0, zColAff, i)
		} else {
			_sqlite3VdbeChangeP4(tls, v, -int32(1), zColAff, i)
		}
	}
}

func _sqlite3TableColumnToStorage(tls *libc.TLS, pTab uintptr, iCol Ti16) (r Ti16) {
	var i int32
	var n Ti16
	if (*TTable)(unsafe.Pointer(pTab)).FtabFlags&32 == 0 || int32(iCol) < 0 {
		return iCol
	}
	i = 0
	n = int16(0)
	for {
		if !(i < int32(iCol)) {
			break
		}
		if int32((*(*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer(pTab)).FaCol + uintptr(i)*16))).FcolFlags)&32 == 0 {
			n = n + 1
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	if int32((*(*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer(pTab)).FaCol + uintptr(i)*16))).FcolFlags)&32 != 0 {
		return int16(int32((*TTable)(unsafe.Pointer(pTab)).FnNVCol) + i - int32(n))
	} else {
		return n
	}
	return r
}

func _sqlite3VdbeAddOp4Int(tls *libc.TLS, p uintptr, op int32, p1 int32, p2 int32, p3 int32, p4 int32) (r int32) {
	var i int32
	var pOp uintptr
	i = (*TVdbe)(unsafe.Pointer(p)).FnOp
	if (*TVdbe)(unsafe.Pointer(p)).FnOpAlloc <= i {
		return _addOp4IntSlow(tls, p, op, p1, p2, p3, p4)
	}
	(*TVdbe)(unsafe.Pointer(p)).FnOp = (*TVdbe)(unsafe.Pointer(p)).FnOp + 1
	pOp = (*TVdbe)(unsafe.Pointer(p)).FaOp + uintptr(i)*24
	(*TVdbeOp)(unsafe.Pointer(pOp)).Fopcode = uint8(op)
	(*TVdbeOp)(unsafe.Pointer(pOp)).Fp5 = uint16(0)
	(*TVdbeOp)(unsafe.Pointer(pOp)).Fp1 = p1
	(*TVdbeOp)(unsafe.Pointer(pOp)).Fp2 = p2
	(*TVdbeOp)(unsafe.Pointer(pOp)).Fp3 = p3
	(*TVdbeOp)(unsafe.Pointer(pOp)).Fp4.Fi = p4
	(*TVdbeOp)(unsafe.Pointer(pOp)).Fp4type = int8(-3)
	return i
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

func _sqlite3VdbeRecordUnpack(tls *libc.TLS, nKey int32, pKey uintptr, p uintptr) {
	var aKey, pKeyInfo, pMem uintptr
	var d, idx, serial_type, szHdr Tu32
	var u, v3 Tu16
	var v1 int32
	aKey = pKey
	pMem = (*TUnpackedRecord)(unsafe.Pointer(p)).FaMem
	pKeyInfo = (*TUnpackedRecord)(unsafe.Pointer(p)).FpKeyInfo
	(*TUnpackedRecord)(unsafe.Pointer(p)).Fdefault_rc = 0
	if int32(*(*uint8)(unsafe.Pointer(aKey))) < int32(128) {
		szHdr = uint32(*(*uint8)(unsafe.Pointer(aKey)))
		v1 = int32(1)
	} else {
		v1 = int32(_sqlite3GetVarint32(tls, aKey, unsafe.Pointer(&szHdr)))
	}
	idx = uint32(uint8(v1))
	d = szHdr
	u = uint16(0)
	for idx < szHdr && d <= uint32(nKey) {
		if int32(*(*uint8)(unsafe.Pointer(aKey + uintptr(idx)))) < int32(128) {
			serial_type = uint32(*(*uint8)(unsafe.Pointer(aKey + uintptr(idx))))
			v1 = int32(1)
		} else {
			v1 = int32(_sqlite3GetVarint32(tls, aKey+uintptr(idx), unsafe.Pointer(&serial_type)))
		}
		idx = idx + uint32(uint8(v1))
		(*TMem)(unsafe.Pointer(pMem)).Fenc = (*TKeyInfo)(unsafe.Pointer(pKeyInfo)).Fenc
		(*TMem)(unsafe.Pointer(pMem)).Fdb = (*TKeyInfo)(unsafe.Pointer(pKeyInfo)).Fdb
		(*TMem)(unsafe.Pointer(pMem)).FszMalloc = 0
		(*TMem)(unsafe.Pointer(pMem)).Fz = uintptr(0)
		_sqlite3VdbeSerialGet(tls, aKey+uintptr(d), serial_type, pMem)
		d = d + _sqlite3VdbeSerialTypeLen(tls, serial_type)
		u = u + 1
		v3 = u
		if int32(v3) >= int32((*TUnpackedRecord)(unsafe.Pointer(p)).FnField) {
			break
		}
		pMem += 56
	}
	if d > uint32(nKey) && u != 0 {
		_sqlite3VdbeMemSetNull(tls, pMem-libc.BoolUintptr(int32(u) < int32((*TUnpackedRecord)(unsafe.Pointer(p)).FnField))*56)
	}
	(*TUnpackedRecord)(unsafe.Pointer(p)).FnField = u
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

func _stat4ValueFromExpr(tls *libc.TLS, pParse uintptr, pExpr uintptr, affinity Tu8, pAlloc unsafe.Pointer, ppVal unsafe.Pointer) (r int32) {
	var db, pVal, v, v1 uintptr
	var iBindVar, rc int32
	rc = SQLITE_OK
	pVal = uintptr(0)
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	pExpr = _sqlite3ExprSkipCollate(tls, pExpr)
	if !(pExpr != 0) {
		pVal = _valueNew(tls, db, pAlloc)
		if pVal != 0 {
			_sqlite3VdbeMemSetNull(tls, pVal)
		}
	} else {
		if int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 157 && (*Tsqlite3)(unsafe.Pointer(db)).Fflags&8388608 == 0 {
			iBindVar = int32((*TExpr)(unsafe.Pointer(pExpr)).FiColumn)
			_sqlite3VdbeReprepareOnBind(tls, (*TParse)(unsafe.Pointer(pParse)).FpVdbe, iBindVar, 0)
			v1 = (*TParse)(unsafe.Pointer(pParse)).FpReprepare
			v = v1
			if v1 != 0 {
				pVal = _valueNew(tls, db, pAlloc)
				if pVal != 0 {
					rc = _sqlite3VdbeMemCopy(tls, pVal, (*TVdbe)(unsafe.Pointer(v)).FaVar+uintptr(iBindVar-1)*56)
					_sqlite3ValueApplyAffinity(tls, pVal, affinity, (*Tsqlite3)(unsafe.Pointer(db)).Fenc)
					(*Tsqlite3_value)(unsafe.Pointer(pVal)).Fdb = (*TParse)(unsafe.Pointer(pParse)).Fdb
				}
			}
		} else {
			rc = _valueFromExpr(tls, db, pExpr, (*Tsqlite3)(unsafe.Pointer(db)).Fenc, affinity, unsafe.Pointer(&pVal), pAlloc)
		}
	}
	*(*uintptr)(ppVal) = pVal
	return rc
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

func _valueNew(tls *libc.TLS, db uintptr, p unsafe.Pointer) (r uintptr) {
	var i, nCol int32
	var nByte Ti64
	var pIdx, pRec uintptr
	if p != nil {
		pRec = *(*uintptr)(unsafe.Pointer(*(*uintptr)(unsafe.Add(p, 16))))
		if pRec == 0 {
			pIdx = *(*uintptr)(unsafe.Add(p, 8))
			nCol = int32((*TIndex)(unsafe.Pointer(pIdx)).FnColumn)
			nByte = int64(uint64(56)*uint64(nCol) + uint64(40))
			pRec = _sqlite3DbMallocZero(tls, db, uint64(nByte))
			if pRec != 0 {
				(*TUnpackedRecord)(unsafe.Pointer(pRec)).FpKeyInfo = _sqlite3KeyInfoOfIndex(tls, *(*uintptr)(p), pIdx)
				if (*TUnpackedRecord)(unsafe.Pointer(pRec)).FpKeyInfo != 0 {
					(*TUnpackedRecord)(unsafe.Pointer(pRec)).FaMem = pRec + uintptr(40)
					i = 0
					for {
						if !(i < nCol) {
							break
						}
						(*(*TMem)(unsafe.Pointer((*TUnpackedRecord)(unsafe.Pointer(pRec)).FaMem + uintptr(i)*56))).Fflags = uint16(MEM_Null)
						(*(*TMem)(unsafe.Pointer((*TUnpackedRecord)(unsafe.Pointer(pRec)).FaMem + uintptr(i)*56))).Fdb = db
						goto _1
					_1:
						;
						i = i + 1
					}
				} else {
					_sqlite3DbFreeNN(tls, unsafe.Pointer(db), pRec)
					pRec = uintptr(0)
				}
			}
			if pRec == 0 {
				return uintptr(0)
			}
			*(*uintptr)(unsafe.Pointer(*(*uintptr)(unsafe.Add(p, 16)))) = pRec
		}
		(*TUnpackedRecord)(unsafe.Pointer(pRec)).FnField = uint16(*(*int32)(unsafe.Add(p, 24)) + 1)
		_sqlite3VdbeMemSetNull(tls, (*TUnpackedRecord)(unsafe.Pointer(pRec)).FaMem+uintptr(*(*int32)(unsafe.Add(p, 24)))*56)
		return (*TUnpackedRecord)(unsafe.Pointer(pRec)).FaMem + uintptr(*(*int32)(unsafe.Add(p, 24)))*56
	}
	return _sqlite3ValueNew(tls, db)
}

func _vdbePmaReaderNext(tls *libc.TLS, pReadr uintptr) (r int32) {
	var bEof, rc int32
	var nRec Tu64
	var pIncr uintptr
	rc = SQLITE_OK
	nRec = uint64(0)
	if (*TPmaReader)(unsafe.Pointer(pReadr)).FiReadOff >= (*TPmaReader)(unsafe.Pointer(pReadr)).FiEof {
		pIncr = (*TPmaReader)(unsafe.Pointer(pReadr)).FpIncr
		bEof = int32(1)
		if pIncr != 0 {
			rc = _vdbeIncrSwap(tls, pIncr)
			if rc == SQLITE_OK && (*TIncrMerger)(unsafe.Pointer(pIncr)).FbEof == 0 {
				rc = _vdbePmaReaderSeek(tls, (*TIncrMerger)(unsafe.Pointer(pIncr)).FpTask, pReadr, pIncr+40, (*TIncrMerger)(unsafe.Pointer(pIncr)).FiStartOff)
				bEof = 0
			}
		}
		if bEof != 0 {
			_vdbePmaReaderClear(tls, pReadr)
			return rc
		}
	}
	if rc == SQLITE_OK {
		rc = _vdbePmaReadVarint(tls, pReadr, unsafe.Pointer(&nRec))
	}
	if rc == SQLITE_OK {
		(*TPmaReader)(unsafe.Pointer(pReadr)).FnKey = int32(nRec)
		rc = _vdbePmaReadBlob(tls, pReadr, int32(nRec), unsafe.Pointer(pReadr+40))
	}
	return rc
}

func _vdbeRecordCompareString(tls *libc.TLS, nKey1 int32, pKey1 uintptr, pPKey2 uintptr) (r int32) {
	var aKey1 uintptr
	var nCmp, nStr, res, serial_type, szHdr, v1 int32
	aKey1 = pKey1
	serial_type = int32(int8(*(*Tu8)(unsafe.Pointer(aKey1 + 1))))
	goto vrcs_restart
vrcs_restart:
	;
	if serial_type < 12 {
		if serial_type < 0 {
			_sqlite3GetVarint32(tls, aKey1+1, unsafe.Pointer(&serial_type))
			if serial_type >= 12 {
				goto vrcs_restart
			}
		}
		res = int32((*TUnpackedRecord)(unsafe.Pointer(pPKey2)).Fr1)
	} else {
		if !(serial_type&int32(1) != 0) {
			res = int32((*TUnpackedRecord)(unsafe.Pointer(pPKey2)).Fr2)
		} else {
			szHdr = int32(*(*Tu8)(unsafe.Pointer(aKey1)))
			nStr = (serial_type - 12) / 2
			if szHdr+nStr > nKey1 {
				(*TUnpackedRecord)(unsafe.Pointer(pPKey2)).FerrCode = uint8(_sqlite3CorruptError(tls, int32(92939)))
				return 0
			}
			if (*TUnpackedRecord)(unsafe.Pointer(pPKey2)).Fn < nStr {
				v1 = (*TUnpackedRecord)(unsafe.Pointer(pPKey2)).Fn
			} else {
				v1 = nStr
			}
			nCmp = v1
			res = libc.Xmemcmp(tls, aKey1+uintptr(szHdr), *(*uintptr)(unsafe.Pointer(pPKey2 + 16)), uint64(nCmp))
			if res > 0 {
				res = int32((*TUnpackedRecord)(unsafe.Pointer(pPKey2)).Fr2)
			} else {
				if res < 0 {
					res = int32((*TUnpackedRecord)(unsafe.Pointer(pPKey2)).Fr1)
				} else {
					res = nStr - (*TUnpackedRecord)(unsafe.Pointer(pPKey2)).Fn
					if res == 0 {
						if int32((*TUnpackedRecord)(unsafe.Pointer(pPKey2)).FnField) > 1 {
							res = _sqlite3VdbeRecordCompareWithSkip(tls, nKey1, pKey1, unsafe.Pointer(pPKey2), int32(1))
						} else {
							res = int32((*TUnpackedRecord)(unsafe.Pointer(pPKey2)).Fdefault_rc)
							(*TUnpackedRecord)(unsafe.Pointer(pPKey2)).FeqSeen = uint8(1)
						}
					} else {
						if res > 0 {
							res = int32((*TUnpackedRecord)(unsafe.Pointer(pPKey2)).Fr2)
						} else {
							res = int32((*TUnpackedRecord)(unsafe.Pointer(pPKey2)).Fr1)
						}
					}
				}
			}
		}
	}
	return res
}

func _vdbeSorterCompareText(tls *libc.TLS, pTask uintptr, pbKey2Cached uintptr, pKey1 uintptr, nKey1 int32, pKey2 uintptr, nKey2 int32) (r int32) {
	var n1, n2, res, v11 int32
	var p1, p2, v1, v2 uintptr
	p1 = pKey1
	p2 = pKey2
	v1 = p1 + uintptr(*(*Tu8)(unsafe.Pointer(p1)))
	v2 = p2 + uintptr(*(*Tu8)(unsafe.Pointer(p2)))
	n1 = int32(uint32(*(*Tu8)(unsafe.Pointer(p1 + 1))))
	if n1 >= 128 {
		_sqlite3GetVarint32(tls, p1+1, unsafe.Pointer(&n1))
	}
	n2 = int32(uint32(*(*Tu8)(unsafe.Pointer(p2 + 1))))
	if n2 >= 128 {
		_sqlite3GetVarint32(tls, p2+1, unsafe.Pointer(&n2))
	}
	if n1 < n2 {
		v11 = n1
	} else {
		v11 = n2
	}
	res = libc.Xmemcmp(tls, v1, v2, uint64((v11-13)/2))
	if res == 0 {
		res = n1 - n2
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

func _vdbeSorterMergeTreeBuild(tls *libc.TLS, pSorter uintptr, ppOut unsafe.Pointer) (r int32) {
	var i, iSeq, iTask, nDepth, nReader, rc, v3 int32
	var iReadOff Ti64
	var pMain, pMerger, pRoot, pTask uintptr
	pMain = uintptr(0)
	rc = SQLITE_OK
	if int32((*TVdbeSorter)(unsafe.Pointer(pSorter)).FnTask) > 1 {
		pMain = _vdbeMergeEngineNew(tls, int32((*TVdbeSorter)(unsafe.Pointer(pSorter)).FnTask))
		if pMain == 0 {
			rc = int32(SQLITE_NOMEM)
		}
	}
	iTask = 0
	for {
		if !(rc == SQLITE_OK && iTask < int32((*TVdbeSorter)(unsafe.Pointer(pSorter)).FnTask)) {
			break
		}
		pTask = pSorter + 96 + uintptr(iTask)*104
		if libc.Bool(false) || (*TSortSubtask)(unsafe.Pointer(pTask)).FnPMA != 0 {
			pRoot = uintptr(0)
			nDepth = _vdbeSorterTreeDepth(tls, (*TSortSubtask)(unsafe.Pointer(pTask)).FnPMA)
			iReadOff = 0
			if (*TSortSubtask)(unsafe.Pointer(pTask)).FnPMA <= 16 {
				rc = _vdbeMergeEngineLevel0(tls, pTask, (*TSortSubtask)(unsafe.Pointer(pTask)).FnPMA, unsafe.Pointer(&iReadOff), unsafe.Pointer(&pRoot))
			} else {
				iSeq = 0
				pRoot = _vdbeMergeEngineNew(tls, int32(SORTER_MAX_MERGE_COUNT))
				if pRoot == 0 {
					rc = int32(SQLITE_NOMEM)
				}
				i = 0
				for {
					if !(i < (*TSortSubtask)(unsafe.Pointer(pTask)).FnPMA && rc == SQLITE_OK) {
						break
					}
					pMerger = uintptr(0)
					if (*TSortSubtask)(unsafe.Pointer(pTask)).FnPMA-i < 16 {
						v3 = (*TSortSubtask)(unsafe.Pointer(pTask)).FnPMA - i
					} else {
						v3 = int32(SORTER_MAX_MERGE_COUNT)
					}
					nReader = v3
					rc = _vdbeMergeEngineLevel0(tls, pTask, nReader, unsafe.Pointer(&iReadOff), unsafe.Pointer(&pMerger))
					if rc == SQLITE_OK {
						v3 = iSeq
						iSeq = iSeq + 1
						rc = _vdbeSorterAddToTree(tls, pTask, nDepth, v3, pRoot, pMerger)
					}
					goto _2
				_2:
					;
					i = i + 16
				}
			}
			if rc == SQLITE_OK {
				if pMain != 0 {
					rc = _vdbeIncrMergerNew(tls, pTask, pRoot, unsafe.Pointer((*TMergeEngine)(unsafe.Pointer(pMain)).FaReadr+uintptr(iTask)*80+72))
				} else {
					pMain = pRoot
				}
			} else {
				_vdbeMergeEngineFree(tls, pRoot)
			}
		}
		goto _1
	_1:
		;
		iTask = iTask + 1
	}
	if rc != SQLITE_OK {
		_vdbeMergeEngineFree(tls, pMain)
		pMain = uintptr(0)
	}
	*(*uintptr)(ppOut) = pMain
	return rc
}

func _vdbeSorterSetupMerge(tls *libc.TLS, pSorter uintptr) (r int32) {
	var db, p, pIncr, pLast, pMain, pReadr, pTask0, v3 uintptr
	var i, iTask, rc int32
	var xCompare TSorterCompare
	pTask0 = pSorter + 96
	pMain = uintptr(0)
	db = (*TVdbeSorter)(unsafe.Pointer((*TSortSubtask)(unsafe.Pointer(pTask0)).FpSorter)).Fdb
	xCompare = _vdbeSorterGetCompare(tls, pSorter)
	i = 0
	for {
		if !(i < int32((*TVdbeSorter)(unsafe.Pointer(pSorter)).FnTask)) {
			break
		}
		(*(*TSortSubtask)(unsafe.Pointer(pSorter + 96 + uintptr(i)*104))).FxCompare = xCompare
		goto _1
	_1:
		;
		i = i + 1
	}
	rc = _vdbeSorterMergeTreeBuild(tls, pSorter, unsafe.Pointer(&pMain))
	if rc == SQLITE_OK {
		if (*TVdbeSorter)(unsafe.Pointer(pSorter)).FbUseThreads != 0 {
			pReadr = uintptr(0)
			pLast = pSorter + 96 + uintptr(int32((*TVdbeSorter)(unsafe.Pointer(pSorter)).FnTask)-1)*104
			rc = _vdbeSortAllocUnpacked(tls, pLast)
			if rc == SQLITE_OK {
				pReadr = _sqlite3DbMallocZero(tls, db, uint64(80))
				(*TVdbeSorter)(unsafe.Pointer(pSorter)).FpReader = pReadr
				if pReadr == 0 {
					rc = int32(SQLITE_NOMEM)
				}
			}
			if rc == SQLITE_OK {
				rc = _vdbeIncrMergerNew(tls, pLast, pMain, unsafe.Pointer(pReadr+72))
				if rc == SQLITE_OK {
					_vdbeIncrMergerSetThreads(tls, (*TPmaReader)(unsafe.Pointer(pReadr)).FpIncr)
					iTask = 0
					for {
						if !(iTask < int32((*TVdbeSorter)(unsafe.Pointer(pSorter)).FnTask)-1) {
							break
						}
						v3 = (*(*TPmaReader)(unsafe.Pointer((*TMergeEngine)(unsafe.Pointer(pMain)).FaReadr + uintptr(iTask)*80))).FpIncr
						pIncr = v3
						if v3 != 0 {
							_vdbeIncrMergerSetThreads(tls, pIncr)
						}
						goto _2
					_2:
						;
						iTask = iTask + 1
					}
					iTask = 0
					for {
						if !(rc == SQLITE_OK && iTask < int32((*TVdbeSorter)(unsafe.Pointer(pSorter)).FnTask)) {
							break
						}
						p = (*TMergeEngine)(unsafe.Pointer(pMain)).FaReadr + uintptr(iTask)*80
						rc = _vdbePmaReaderIncrInit(tls, p, int32(INCRINIT_TASK))
						goto _4
					_4:
						;
						iTask = iTask + 1
					}
				}
				pMain = uintptr(0)
			}
			if rc == SQLITE_OK {
				rc = _vdbePmaReaderIncrMergeInit(tls, pReadr, int32(INCRINIT_ROOT))
			}
		} else {
			rc = _vdbeMergeEngineInit(tls, pTask0, pMain, INCRINIT_NORMAL)
			(*TVdbeSorter)(unsafe.Pointer(pSorter)).FpMerger = pMain
			pMain = uintptr(0)
		}
	}
	if rc != SQLITE_OK {
		_vdbeMergeEngineFree(tls, pMain)
	}
	return rc
}

func _whereEqualScanEst(tls *libc.TLS, pParse uintptr, pBuilder unsafe.Pointer, pExpr uintptr, pnRow unsafe.Pointer) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var a [2]TtRowcnt
	var bOk, nEq, rc int32
	var p uintptr
	var _ uintptr
	p = (*(*struct {
		FnEq          Tu16
		FnBtm         Tu16
		FnTop         Tu16
		FnDistinctCol Tu16
		FpIndex       uintptr
		FpOrderBy     uintptr
	})(unsafe.Pointer(*(*uintptr)(unsafe.Add(pBuilder, 16)) + 24))).FpIndex
	nEq = int32((*(*struct {
		FnEq          Tu16
		FnBtm         Tu16
		FnTop         Tu16
		FnDistinctCol Tu16
		FpIndex       uintptr
		FpOrderBy     uintptr
	})(unsafe.Pointer(*(*uintptr)(unsafe.Add(pBuilder, 16)) + 24))).FnEq)
	*(*uintptr)(unsafe.Pointer(bp)) = *(*uintptr)(unsafe.Add(pBuilder, 32))
	if *(*int32)(unsafe.Add(pBuilder, 40)) < nEq-1 {
		return int32(SQLITE_NOTFOUND)
	}
	if nEq >= int32((*TIndex)(unsafe.Pointer(p)).FnColumn) {
		*(*TtRowcnt)(pnRow) = uint64(1)
		return SQLITE_OK
	}
	rc = _sqlite3Stat4ProbeSetValue(tls, pParse, p, bp, pExpr, int32(1), nEq-1, unsafe.Pointer(&bOk))
	*(*uintptr)(unsafe.Add(pBuilder, 32)) = *(*uintptr)(unsafe.Pointer(bp))
	if rc != SQLITE_OK {
		return rc
	}
	if bOk == 0 {
		return int32(SQLITE_NOTFOUND)
	}
	*(*int32)(unsafe.Add(pBuilder, 40)) = nEq
	_whereKeyStats(tls, pParse, p, *(*uintptr)(unsafe.Pointer(bp)), 0, unsafe.Pointer(&a))
	*(*TtRowcnt)(pnRow) = a[int32(1)]
	return rc
}

func _whereInScanEst(tls *libc.TLS, pParse uintptr, pBuilder unsafe.Pointer, pList uintptr, pnRow unsafe.Pointer) (r int32) {
	var i, nRecValid, rc int32
	var nEst, nRowEst TtRowcnt
	var nRow0 Ti64
	var p uintptr
	p = (*(*struct {
		FnEq          Tu16
		FnBtm         Tu16
		FnTop         Tu16
		FnDistinctCol Tu16
		FpIndex       uintptr
		FpOrderBy     uintptr
	})(unsafe.Pointer(*(*uintptr)(unsafe.Add(pBuilder, 16)) + 24))).FpIndex
	nRow0 = int64(_sqlite3LogEstToInt(tls, *(*TLogEst)(unsafe.Pointer((*TIndex)(unsafe.Pointer(p)).FaiRowLogEst))))
	nRecValid = *(*int32)(unsafe.Add(pBuilder, 40))
	rc = SQLITE_OK
	nRowEst = uint64(0)
	i = 0
	for {
		if !(rc == SQLITE_OK && i < (*TExprList)(unsafe.Pointer(pList)).FnExpr) {
			break
		}
		nEst = uint64(nRow0)
		rc = _whereEqualScanEst(tls, pParse, pBuilder, (*(*TExprList_item)(unsafe.Pointer(pList + 8 + uintptr(i)*32))).FpExpr, unsafe.Pointer(&nEst))
		nRowEst = nRowEst + nEst
		*(*int32)(unsafe.Add(pBuilder, 40)) = nRecValid
		goto _1
	_1:
		;
		i = i + 1
	}
	if rc == SQLITE_OK {
		if nRowEst > uint64(nRow0) {
			nRowEst = uint64(nRow0)
		}
		*(*TtRowcnt)(pnRow) = nRowEst
	}
	return rc
}

func _whereRangeScanEst(tls *libc.TLS, pParse uintptr, pBuilder unsafe.Pointer, pLower uintptr, pUpper uintptr, pLoop uintptr) (r int32) {
	var a [2]TtRowcnt
	var bDone, iLwrIdx, iUprIdx, n, n1, nBtm, nEq, nOut, nTop, rc, t1 int32
	var iLower, iNew, iNew1, iUpper TtRowcnt
	var mask, mask1 Tu16
	var nNew TLogEst
	var p, pExpr, pExpr1, t uintptr
	var v1 uint64
	var _ uintptr
	rc = SQLITE_OK
	nOut = int32((*TWhereLoop)(unsafe.Pointer(pLoop)).FnOut)
	p = (*(*struct {
		FnEq          Tu16
		FnBtm         Tu16
		FnTop         Tu16
		FnDistinctCol Tu16
		FpIndex       uintptr
		FpOrderBy     uintptr
	})(unsafe.Pointer(pLoop + 24))).FpIndex
	nEq = int32((*(*struct {
		FnEq          Tu16
		FnBtm         Tu16
		FnTop         Tu16
		FnDistinctCol Tu16
		FpIndex       uintptr
		FpOrderBy     uintptr
	})(unsafe.Pointer(pLoop + 24))).FnEq)
	if (*TIndex)(unsafe.Pointer(p)).FnSample > 0 && nEq < (*TIndex)(unsafe.Pointer(p)).FnSampleCol && (*Tsqlite3)(unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb)).FdbOptFlags&uint32(2048) == 0 {
		bp := tls.Alloc(16)
		defer tls.Free(16)
		if nEq == *(*int32)(unsafe.Add(pBuilder, 40)) {
			*(*uintptr)(unsafe.Pointer(bp)) = *(*uintptr)(unsafe.Add(pBuilder, 32))
			nBtm = int32((*(*struct {
				FnEq          Tu16
				FnBtm         Tu16
				FnTop         Tu16
				FnDistinctCol Tu16
				FpIndex       uintptr
				FpOrderBy     uintptr
			})(unsafe.Pointer(pLoop + 24))).FnBtm)
			nTop = int32((*(*struct {
				FnEq          Tu16
				FnBtm         Tu16
				FnTop         Tu16
				FnDistinctCol Tu16
				FpIndex       uintptr
				FpOrderBy     uintptr
			})(unsafe.Pointer(pLoop + 24))).FnTop)
			iLwrIdx = -int32(2)
			iUprIdx = -int32(1)
			if *(*uintptr)(unsafe.Pointer(bp)) != 0 {
				(*TUnpackedRecord)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp)))).FnField = uint16(*(*int32)(unsafe.Add(pBuilder, 40)))
			}
			if nEq == 0 {
				iLower = uint64(0)
				iUpper = (*TIndex)(unsafe.Pointer(p)).FnRowEst0
			} else {
				_whereKeyStats(tls, pParse, p, *(*uintptr)(unsafe.Pointer(bp)), 0, unsafe.Pointer(&a))
				iLower = a[0]
				iUpper = a[0] + a[int32(1)]
			}
			if *(*Tu8)(unsafe.Pointer((*TIndex)(unsafe.Pointer(p)).FaSortOrder + uintptr(nEq))) != 0 {
				t = pLower
				pLower = pUpper
				pUpper = t
				t1 = nBtm
				nBtm = nTop
				nTop = t1
			}
			if pLower != 0 {
				pExpr = (*TExpr)(unsafe.Pointer((*TWhereTerm)(unsafe.Pointer(pLower)).FpExpr)).FpRight
				rc = _sqlite3Stat4ProbeSetValue(tls, pParse, p, bp, pExpr, nBtm, nEq, unsafe.Pointer(&n))
				if rc == SQLITE_OK && n != 0 {
					mask = uint16(12)
					if _sqlite3ExprVectorSize(tls, pExpr) > n {
						mask = uint16(24)
					}
					iLwrIdx = _whereKeyStats(tls, pParse, p, *(*uintptr)(unsafe.Pointer(bp)), 0, unsafe.Pointer(&a))
					if int32((*TWhereTerm)(unsafe.Pointer(pLower)).FeOperator)&int32(mask) != 0 {
						v1 = a[int32(1)]
					} else {
						v1 = uint64(0)
					}
					iNew = a[0] + v1
					if iNew > iLower {
						iLower = iNew
					}
					nOut = nOut - 1
					pLower = uintptr(0)
				}
			}
			if pUpper != 0 {
				pExpr1 = (*TExpr)(unsafe.Pointer((*TWhereTerm)(unsafe.Pointer(pUpper)).FpExpr)).FpRight
				rc = _sqlite3Stat4ProbeSetValue(tls, pParse, p, bp, pExpr1, nTop, nEq, unsafe.Pointer(&n1))
				if rc == SQLITE_OK && n1 != 0 {
					mask1 = uint16(12)
					if _sqlite3ExprVectorSize(tls, pExpr1) > n1 {
						mask1 = uint16(24)
					}
					iUprIdx = _whereKeyStats(tls, pParse, p, *(*uintptr)(unsafe.Pointer(bp)), int32(1), unsafe.Pointer(&a))
					if int32((*TWhereTerm)(unsafe.Pointer(pUpper)).FeOperator)&int32(mask1) != 0 {
						v1 = a[int32(1)]
					} else {
						v1 = uint64(0)
					}
					iNew1 = a[0] + v1
					if iNew1 < iUpper {
						iUpper = iNew1
					}
					nOut = nOut - 1
					pUpper = uintptr(0)
				}
			}
			*(*uintptr)(unsafe.Add(pBuilder, 32)) = *(*uintptr)(unsafe.Pointer(bp))
			if rc == SQLITE_OK {
				if iUpper > iLower {
					nNew = _sqlite3LogEst(tls, iUpper-iLower)
					if iLwrIdx == iUprIdx {
						nNew = int16(int32(nNew) - int32(20))
					}
				} else {
					nNew = int16(10)
				}
				if int32(nNew) < nOut {
					nOut = int32(nNew)
				}
			}
		} else {
			bDone = 0
			rc = _whereRangeSkipScanEst(tls, pParse, pLower, pUpper, pLoop, unsafe.Pointer(&bDone))
			if bDone != 0 {
				return rc
			}
		}
	}
	nNew = _whereRangeAdjust(tls, pLower, int16(nOut))
	nNew = _whereRangeAdjust(tls, pUpper, nNew)
	if pLower != 0 && int32((*TWhereTerm)(unsafe.Pointer(pLower)).FtruthProb) > 0 && pUpper != 0 && int32((*TWhereTerm)(unsafe.Pointer(pUpper)).FtruthProb) > 0 {
		nNew = int16(int32(nNew) - int32(20))
	}
	nOut = nOut - (libc.BoolInt32(pLower != 0) + libc.BoolInt32(pUpper != 0))
	if int32(nNew) < 10 {
		nNew = int16(10)
	}
	if int32(nNew) < nOut {
		nOut = int32(nNew)
	}
	(*TWhereLoop)(unsafe.Pointer(pLoop)).FnOut = int16(nOut)
	return rc
}

func _whereOrInsert(tls *libc.TLS, pSet unsafe.Pointer, prereq TBitmask, rRun TLogEst, nOut TLogEst) (r int32) {
	var i, v2 Tu16
	var p, v3 unsafe.Pointer
	i = *(*Tu16)(pSet)
	p = unsafe.Add(pSet, 8)
	for {
		if !(int32(i) > 0) {
			break
		}
		if int32(rRun) <= int32(*(*TLogEst)(unsafe.Add(p, 8))) && prereq&*(*TBitmask)(p) == prereq {
			goto whereOrInsert_done
		}
		if int32(*(*TLogEst)(unsafe.Add(p, 8))) <= int32(rRun) && *(*TBitmask)(p)&prereq == *(*TBitmask)(p) {
			return 0
		}
		goto _1
	_1:
		;
		i = i - 1
		p = unsafe.Add(p, 16)
	}
	if int32(*(*Tu16)(pSet)) < 3 {
		v3 = pSet
		v2 = *(*Tu16)(v3)
		*(*Tu16)(v3) = *(*Tu16)(v3) + 1
		p = unsafe.Add(unsafe.Add(pSet, 8), uintptr(v2)*16)
		*(*TLogEst)(unsafe.Add(p, 10)) = nOut
	} else {
		p = unsafe.Add(pSet, 8)
		i = uint16(1)
		for {
			if !(int32(i) < int32(*(*Tu16)(pSet))) {
				break
			}
			if int32(*(*TLogEst)(unsafe.Add(p, 8))) > int32(*(*TLogEst)(unsafe.Add(unsafe.Add(unsafe.Add(pSet, 8), uintptr(i)*16), 8))) {
				p = unsafe.Add(unsafe.Add(pSet, 8), uintptr(i)*16)
			}
			goto _4
		_4:
			;
			i = i + 1
		}
		if int32(*(*TLogEst)(unsafe.Add(p, 8))) <= int32(rRun) {
			return 0
		}
	}
	goto whereOrInsert_done
whereOrInsert_done:
	;
	*(*TBitmask)(p) = prereq
	*(*TLogEst)(unsafe.Add(p, 8)) = rRun
	if int32(*(*TLogEst)(unsafe.Add(p, 10))) > int32(nOut) {
		*(*TLogEst)(unsafe.Add(p, 10)) = nOut
	}
	return int32(1)
}

func Xsqlite3_value_frombind(tls *libc.TLS, pVal uintptr) (r int32) {
	return libc.BoolInt32(int32((*Tsqlite3_value)(unsafe.Pointer(pVal)).Fflags)&64 != 0)
}

func Xsqlite3_value_type(tls *libc.TLS, pVal uintptr) (r int32) {
	return int32(_aType[int32((*Tsqlite3_value)(unsafe.Pointer(pVal)).Fflags)&63])
}

func _estLog(tls *libc.TLS, N TLogEst) (r TLogEst) {
	var v1 int32
	if int32(N) <= 10 {
		v1 = 0
	} else {
		v1 = int32(_sqlite3LogEst(tls, uint64(N))) - 33
	}
	return int16(v1)
}

func _exprCompareVariable(tls *libc.TLS, pParse uintptr, pVar uintptr, pExpr uintptr) (r int32) {
	var iVar, res, v1 int32
	var pL, pR uintptr
	res = int32(2)
	pR = uintptr(0)
	if int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 157 && int32((*TExpr)(unsafe.Pointer(pVar)).FiColumn) == int32((*TExpr)(unsafe.Pointer(pExpr)).FiColumn) {
		return 0
	}
	if (*Tsqlite3)(unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb)).Fflags&8388608 != 0 {
		return int32(2)
	}
	_sqlite3ValueFromExpr(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, pExpr, uint8(SQLITE_UTF8), uint8(SQLITE_AFF_BLOB), unsafe.Pointer(&pR))
	if pR != 0 {
		iVar = int32((*TExpr)(unsafe.Pointer(pVar)).FiColumn)
		_sqlite3VdbeReprepareOnBind(tls, (*TParse)(unsafe.Pointer(pParse)).FpVdbe, iVar, 0)
		pL = _sqlite3VdbeGetBoundValue(tls, (*TParse)(unsafe.Pointer(pParse)).FpReprepare, iVar, uint8(SQLITE_AFF_BLOB))
		if pL != 0 {
			if Xsqlite3_value_type(tls, pL) == 3 {
				Xsqlite3_value_text(tls, pL)
			}
			if _sqlite3MemCompare(tls, pL, pR, uintptr(0)) != 0 {
				v1 = int32(2)
			} else {
				v1 = 0
			}
			res = v1
		}
		_sqlite3ValueFree(tls, pR)
		_sqlite3ValueFree(tls, pL)
	}
	return res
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

func _isLimitTerm(tls *libc.TLS, pTerm uintptr) (r int32) {
	return libc.BoolInt32(int32((*TWhereTerm)(unsafe.Pointer(pTerm)).FeMatchOp) >= 73 && int32((*TWhereTerm)(unsafe.Pointer(pTerm)).FeMatchOp) <= 74)
}

func _jsonHexToInt(tls *libc.TLS, h int32) (r Tu8) {
	h = h + int32(9)*(int32(1)&(h>>6))
	return uint8(h & int32(15))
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

func _sqlite3BtreeCursorIsValidNN(tls *libc.TLS, pCur uintptr) (r int32) {
	return libc.BoolInt32(int32((*TBtCursor)(unsafe.Pointer(pCur)).FeState) == CURSOR_VALID)
}

func _sqlite3BtreeEof(tls *libc.TLS, pCur uintptr) (r int32) {
	return libc.BoolInt32(CURSOR_VALID != int32((*TBtCursor)(unsafe.Pointer(pCur)).FeState))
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

func _sqlite3PagerOkToChangeJournalMode(tls *libc.TLS, pPager uintptr) (r int32) {
	if int32((*TPager)(unsafe.Pointer(pPager)).FeState) >= 3 {
		return 0
	}
	if (*Tsqlite3_file)(unsafe.Pointer((*TPager)(unsafe.Pointer(pPager)).Fjfd)).FpMethods != 0 && (*TPager)(unsafe.Pointer(pPager)).FjournalOff > 0 {
		return 0
	}
	return int32(1)
}

func _sqlite3Stat4Column(tls *libc.TLS, db uintptr, pRec uintptr, nRec int32, iCol int32, ppVal unsafe.Pointer) (r int32) {
	var a, pMem, v4 uintptr
	var i, v1 int32
	var iField Ti64
	var iHdr, nHdr, szField, t Tu32
	t = uint32(0)
	szField = uint32(0)
	a = pRec
	pMem = *(*uintptr)(ppVal)
	if int32(*(*Tu8)(unsafe.Pointer(a))) < int32(128) {
		nHdr = uint32(*(*Tu8)(unsafe.Pointer(a)))
		v1 = int32(1)
	} else {
		v1 = int32(_sqlite3GetVarint32(tls, a, unsafe.Pointer(&nHdr)))
	}
	iHdr = uint32(uint8(v1))
	if nHdr > uint32(nRec) || iHdr >= nHdr {
		return _sqlite3CorruptError(tls, int32(87796))
	}
	iField = int64(nHdr)
	i = 0
	for {
		if !(i <= iCol) {
			break
		}
		if int32(*(*Tu8)(unsafe.Pointer(a + uintptr(iHdr)))) < int32(128) {
			t = uint32(*(*Tu8)(unsafe.Pointer(a + uintptr(iHdr))))
			v1 = int32(1)
		} else {
			v1 = int32(_sqlite3GetVarint32(tls, a+uintptr(iHdr), unsafe.Pointer(&t)))
		}
		iHdr = iHdr + uint32(uint8(v1))
		if iHdr > nHdr {
			return _sqlite3CorruptError(tls, int32(87802))
		}
		szField = _sqlite3VdbeSerialTypeLen(tls, t)
		iField = iField + int64(szField)
		goto _2
	_2:
		;
		i = i + 1
	}
	if iField > int64(nRec) {
		return _sqlite3CorruptError(tls, int32(87808))
	}
	if pMem == 0 {
		v4 = _sqlite3ValueNew(tls, db)
		*(*uintptr)(ppVal) = v4
		pMem = v4
		if pMem == 0 {
			return int32(SQLITE_NOMEM)
		}
	}
	_sqlite3VdbeSerialGet(tls, a+uintptr(iField-int64(szField)), t, pMem)
	(*TMem)(unsafe.Pointer(pMem)).Fenc = (*Tsqlite3)(unsafe.Pointer(db)).Fenc
	return SQLITE_OK
}

func _sqlite3TableColumnToIndex(tls *libc.TLS, pIdx uintptr, iCol int32) (r int32) {
	var i int32
	var iCol16 Ti16
	iCol16 = int16(iCol)
	i = 0
	for {
		if !(i < int32((*TIndex)(unsafe.Pointer(pIdx)).FnColumn)) {
			break
		}
		if int32(iCol16) == int32(*(*Ti16)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FaiColumn + uintptr(i)*2))) {
			return i
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	return -int32(1)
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

func _sqlite3ValueFromExpr(tls *libc.TLS, db uintptr, pExpr uintptr, enc Tu8, affinity Tu8, ppVal unsafe.Pointer) (r int32) {
	var pVal uintptr
	var rc int32
	rc = SQLITE_OK
	pVal = uintptr(0)
	if pExpr != 0 {
		rc = _valueFromExpr(tls, db, pExpr, enc, affinity, unsafe.Pointer(&pVal), nil)
		if rc == SQLITE_OK && pVal != 0 && int32(affinity) == 69 && int32((*Tsqlite3_value)(unsafe.Pointer(pVal)).Fflags)&4 != 0 && (*(*Ti64)(unsafe.Pointer(pVal)) < -int64(140737488355328) || *(*Ti64)(unsafe.Pointer(pVal)) > 140737488355327) {
			_sqlite3VdbeMemRealify(tls, pVal)
		}
	}
	*(*uintptr)(ppVal) = pVal
	return rc
}

func _sqlite3ValueIsOfClass(tls *libc.TLS, pVal uintptr, __ccgo_fp_xFree uintptr) (r int32) {
	if pVal != 0 && int32((*Tsqlite3_value)(unsafe.Pointer(pVal)).Fflags)&int32(18) != 0 && int32((*Tsqlite3_value)(unsafe.Pointer(pVal)).Fflags)&4096 != 0 && (*Tsqlite3_value)(unsafe.Pointer(pVal)).FxDel == __ccgo_fp_xFree {
		return int32(1)
	} else {
		return 0
	}
	return r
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

func _sqlite3WhereFindTerm(tls *libc.TLS, pWC uintptr, iCur int32, iColumn int32, notReady TBitmask, op Tu32, pIdx uintptr) (r uintptr) {
	var p, pResult uintptr
	var scan TWhereScan
	pResult = uintptr(0)
	p = _whereScanInit(tls, unsafe.Pointer(&scan), pWC, iCur, iColumn, op, pIdx)
	op = op & uint32(130)
	for p != 0 {
		if (*TWhereTerm)(unsafe.Pointer(p)).FprereqRight&notReady == 0 {
			if (*TWhereTerm)(unsafe.Pointer(p)).FprereqRight == 0 && uint32((*TWhereTerm)(unsafe.Pointer(p)).FeOperator)&op != 0 {
				return p
			}
			if pResult == 0 {
				pResult = p
			}
		}
		p = _whereScanNext(tls, unsafe.Pointer(&scan))
	}
	return pResult
}

func _vdbePmaReadVarint(tls *libc.TLS, p uintptr, pnOut unsafe.Pointer) (r int32) {
	var a uintptr
	var i, iBuf, rc, v1 int32
	var _ [16]Tu8
	if (*TPmaReader)(unsafe.Pointer(p)).FaMap != 0 {
		*(*Ti64)(unsafe.Pointer(p)) += int64(_sqlite3GetVarint(tls, (*TPmaReader)(unsafe.Pointer(p)).FaMap+uintptr((*TPmaReader)(unsafe.Pointer(p)).FiReadOff), pnOut))
	} else {
		bp := tls.Alloc(16)
		defer tls.Free(16)
		iBuf = int32((*TPmaReader)(unsafe.Pointer(p)).FiReadOff % int64((*TPmaReader)(unsafe.Pointer(p)).FnBuffer))
		if iBuf != 0 && (*TPmaReader)(unsafe.Pointer(p)).FnBuffer-iBuf >= 9 {
			*(*Ti64)(unsafe.Pointer(p)) += int64(_sqlite3GetVarint(tls, (*TPmaReader)(unsafe.Pointer(p)).FaBuffer+uintptr(iBuf), pnOut))
		} else {
			i = 0
			for cond := true; cond; cond = int32(*(*Tu8)(unsafe.Pointer(a)))&128 != 0 {
				rc = _vdbePmaReadBlob(tls, p, int32(1), unsafe.Pointer(&a))
				if rc != 0 {
					return rc
				}
				v1 = i
				i = i + 1
				(*(*[16]Tu8)(unsafe.Pointer(bp)))[v1&15] = *(*Tu8)(unsafe.Pointer(a))
			}
			_sqlite3GetVarint(tls, bp, pnOut)
		}
	}
	return SQLITE_OK
}

func _vdbePmaReaderInit(tls *libc.TLS, pTask uintptr, pFile uintptr, iStart Ti64, pReadr uintptr, pnByte unsafe.Pointer) (r int32) {
	var nByte Tu64
	var rc int32
	var v1 unsafe.Pointer
	rc = _vdbePmaReaderSeek(tls, pTask, pReadr, pFile, iStart)
	if rc == SQLITE_OK {
		nByte = uint64(0)
		rc = _vdbePmaReadVarint(tls, pReadr, unsafe.Pointer(&nByte))
		(*TPmaReader)(unsafe.Pointer(pReadr)).FiEof = int64(uint64((*TPmaReader)(unsafe.Pointer(pReadr)).FiReadOff) + nByte)
		v1 = pnByte
		*(*Ti64)(v1) = Ti64(uint64(*(*Ti64)(v1)) + nByte)
	}
	if rc == SQLITE_OK {
		rc = _vdbePmaReaderNext(tls, pReadr)
	}
	return rc
}

func _whereRightSubexprIsColumn(tls *libc.TLS, p uintptr) (r uintptr) {
	p = _sqlite3ExprSkipCollateAndLikely(tls, (*TExpr)(unsafe.Pointer(p)).FpRight)
	if p != 0 && int32((*TExpr)(unsafe.Pointer(p)).Fop) == 168 && !((*TExpr)(unsafe.Pointer(p)).Fflags&uint32(32) != uint32(0)) {
		return p
	}
	return uintptr(0)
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

func _jsonArrayFunc(tls *libc.TLS, ctx uintptr, argc int32, argv uintptr) {
	bp := tls.Alloc(144)
	defer tls.Free(144)
	var i int32
	var _ TJsonString
	_jsonStringInit(tls, bp, ctx)
	_jsonAppendChar(tls, bp, int8('['))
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
	_jsonAppendChar(tls, bp, int8(']'))
	_jsonReturnString(tls, bp, uintptr(0), uintptr(0))
	Xsqlite3_result_subtype(tls, ctx, uint32(JSON_SUBTYPE))
}

func _whereScanInit(tls *libc.TLS, pScan unsafe.Pointer, pWC uintptr, iCur int32, iColumn int32, opMask Tu32, pIdx uintptr) (r uintptr) {
	var j int32
	*(*uintptr)(pScan) = pWC
	*(*uintptr)(unsafe.Add(pScan, 8)) = pWC
	*(*uintptr)(unsafe.Add(pScan, 24)) = uintptr(0)
	*(*int8)(unsafe.Add(pScan, 40)) = 0
	*(*uintptr)(unsafe.Add(pScan, 16)) = uintptr(0)
	*(*Tu32)(unsafe.Add(pScan, 36)) = opMask
	*(*int32)(unsafe.Add(pScan, 32)) = 0
	*(*int32)(unsafe.Add(pScan, 44)) = iCur
	*(*uint8)(unsafe.Add(pScan, 42)) = uint8(1)
	*(*uint8)(unsafe.Add(pScan, 41)) = uint8(1)
	if pIdx != 0 {
		j = iColumn
		iColumn = int32(*(*Ti16)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FaiColumn + uintptr(j)*2)))
		if iColumn == int32((*TTable)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FpTable)).FiPKey) {
			iColumn = -int32(1)
		} else {
			if iColumn >= 0 {
				*(*int8)(unsafe.Add(pScan, 40)) = (*(*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FpTable)).FaCol + uintptr(iColumn)*16))).Faffinity
				*(*uintptr)(unsafe.Add(pScan, 16)) = *(*uintptr)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FazColl + uintptr(j)*8))
			} else {
				if iColumn == -int32(2) {
					*(*uintptr)(unsafe.Add(pScan, 24)) = (*(*TExprList_item)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FaColExpr + 8 + uintptr(j)*32))).FpExpr
					*(*uintptr)(unsafe.Add(pScan, 16)) = *(*uintptr)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FazColl + uintptr(j)*8))
					*(*Ti16)(unsafe.Add(pScan, 88)) = int16(-2)
					return _whereScanInitIndexExpr(tls, pScan)
				}
			}
		}
	} else {
		if iColumn == -int32(2) {
			return uintptr(0)
		}
	}
	*(*Ti16)(unsafe.Add(pScan, 88)) = int16(iColumn)
	return _whereScanNext(tls, pScan)
}

func _whereScanInitIndexExpr(tls *libc.TLS, pScan unsafe.Pointer) (r uintptr) {
	*(*int8)(unsafe.Add(pScan, 40)) = _sqlite3ExprAffinity(tls, *(*uintptr)(unsafe.Add(pScan, 24)))
	return _whereScanNext(tls, pScan)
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

func Xsqlite3_clear_bindings(tls *libc.TLS, pStmt uintptr) (r int32) {
	var i, rc int32
	var mutex, p uintptr
	rc = SQLITE_OK
	p = pStmt
	mutex = (*Tsqlite3)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).Fdb)).Fmutex
	Xsqlite3_mutex_enter(tls, mutex)
	i = 0
	for {
		if !(i < int32((*TVdbe)(unsafe.Pointer(p)).FnVar)) {
			break
		}
		_sqlite3VdbeMemRelease(tls, (*TVdbe)(unsafe.Pointer(p)).FaVar+uintptr(i)*56)
		(*(*TMem)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).FaVar + uintptr(i)*56))).Fflags = uint16(MEM_Null)
		goto _1
	_1:
		;
		i = i + 1
	}
	if (*TVdbe)(unsafe.Pointer(p)).Fexpmask != 0 {
		libc.SetBitFieldPtr16Uint32(p+200, uint32(1), 0, 0x3)
	}
	Xsqlite3_mutex_leave(tls, mutex)
	return rc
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

func _sqlite3MultiValuesEnd(tls *libc.TLS, pParse uintptr, pVal uintptr) {
	var pItem uintptr
	if pVal != 0 && (*TSrcList)(unsafe.Pointer((*TSelect)(unsafe.Pointer(pVal)).FpSrc)).FnSrc > 0 {
		pItem = (*TSelect)(unsafe.Pointer(pVal)).FpSrc + 8
		if int32(*(*uint32)(unsafe.Pointer(pItem + 24 + 4))&0x4>>2) != 0 {
			_sqlite3VdbeEndCoroutine(tls, (*TParse)(unsafe.Pointer(pParse)).FpVdbe, (*TSubquery)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pItem + 72)))).FregReturn)
			_sqlite3VdbeJumpHere(tls, (*TParse)(unsafe.Pointer(pParse)).FpVdbe, (*TSubquery)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pItem + 72)))).FaddrFillSub-1)
		}
	}
}

func _whereLoopInsert(tls *libc.TLS, pBuilder unsafe.Pointer, pTemplate uintptr) (r int32) {
	var db, p, pIndex, pToDel, pWInfo, ppPrev, ppTail, v1 uintptr
	var rc int32
	pWInfo = *(*uintptr)(pBuilder)
	db = (*TParse)(unsafe.Pointer((*TWhereInfo)(unsafe.Pointer(pWInfo)).FpParse)).Fdb
	if *(*uint32)(unsafe.Add(pBuilder, 48)) == 0 {
		if *(*uintptr)(unsafe.Add(pBuilder, 24)) != 0 {
			(*TWhereOrSet)(unsafe.Pointer(*(*uintptr)(unsafe.Add(pBuilder, 24)))).Fn = uint16(0)
		}
		return int32(SQLITE_DONE)
	}
	*(*uint32)(unsafe.Add(pBuilder, 48)) = *(*uint32)(unsafe.Add(pBuilder, 48)) - 1
	_whereLoopAdjustCost(tls, (*TWhereInfo)(unsafe.Pointer(pWInfo)).FpLoops, pTemplate)
	if *(*uintptr)(unsafe.Add(pBuilder, 24)) != 0 {
		if (*TWhereLoop)(unsafe.Pointer(pTemplate)).FnLTerm != 0 {
			_whereOrInsert(tls, unsafe.Pointer(*(*uintptr)(unsafe.Add(pBuilder, 24))), (*TWhereLoop)(unsafe.Pointer(pTemplate)).Fprereq, (*TWhereLoop)(unsafe.Pointer(pTemplate)).FrRun, (*TWhereLoop)(unsafe.Pointer(pTemplate)).FnOut)
		}
		return SQLITE_OK
	}
	ppPrev = _whereLoopFindLesser(tls, pWInfo+80, pTemplate)
	if ppPrev == 0 {
		return SQLITE_OK
	} else {
		p = *(*uintptr)(unsafe.Pointer(ppPrev))
	}
	if p == 0 {
		v1 = _sqlite3DbMallocRawNN(tls, db, uint64(104))
		p = v1
		*(*uintptr)(unsafe.Pointer(ppPrev)) = v1
		if p == 0 {
			return int32(SQLITE_NOMEM)
		}
		_whereLoopInit(tls, p)
		(*TWhereLoop)(unsafe.Pointer(p)).FpNextLoop = uintptr(0)
	} else {
		ppTail = p + 72
		for *(*uintptr)(unsafe.Pointer(ppTail)) != 0 {
			ppTail = _whereLoopFindLesser(tls, ppTail, pTemplate)
			if ppTail == 0 {
				break
			}
			pToDel = *(*uintptr)(unsafe.Pointer(ppTail))
			if pToDel == 0 {
				break
			}
			*(*uintptr)(unsafe.Pointer(ppTail)) = (*TWhereLoop)(unsafe.Pointer(pToDel)).FpNextLoop
			_whereLoopDelete(tls, db, pToDel)
		}
	}
	rc = _whereLoopXfer(tls, db, p, pTemplate)
	if (*TWhereLoop)(unsafe.Pointer(p)).FwsFlags&1024 == 0 {
		pIndex = (*(*struct {
			FnEq          Tu16
			FnBtm         Tu16
			FnTop         Tu16
			FnDistinctCol Tu16
			FpIndex       uintptr
			FpOrderBy     uintptr
		})(unsafe.Pointer(p + 24))).FpIndex
		if pIndex != 0 && int32(uint32(*(*uint16)(unsafe.Pointer(pIndex + 100))&0x3>>0)) == 3 {
			(*(*struct {
				FnEq          Tu16
				FnBtm         Tu16
				FnTop         Tu16
				FnDistinctCol Tu16
				FpIndex       uintptr
				FpOrderBy     uintptr
			})(unsafe.Pointer(p + 24))).FpIndex = uintptr(0)
		}
	}
	return rc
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

func _whereOrMove(tls *libc.TLS, pDest uintptr, pSrc uintptr) {
	(*TWhereOrSet)(unsafe.Pointer(pDest)).Fn = (*TWhereOrSet)(unsafe.Pointer(pSrc)).Fn
	libc.Xmemcpy(tls, pDest+8, pSrc+8, uint64((*TWhereOrSet)(unsafe.Pointer(pDest)).Fn)*16)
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

func _codeDistinct(tls *libc.TLS, pParse uintptr, eTnctType int32, iTab int32, addrRepeat int32, pEList uintptr, regElem int32) (r int32) {
	var i, iJump, iRet, nResultCol, r1, regPrev, v1 int32
	var pColl, v uintptr
	iRet = 0
	nResultCol = (*TExprList)(unsafe.Pointer(pEList)).FnExpr
	v = (*TParse)(unsafe.Pointer(pParse)).FpVdbe
	switch eTnctType {
	case int32(WHERE_DISTINCT_ORDERED):
		v1 = (*TParse)(unsafe.Pointer(pParse)).FnMem + int32(1)
		regPrev = v1
		iRet = v1
		*(*int32)(unsafe.Pointer(pParse + 60)) += nResultCol
		iJump = _sqlite3VdbeCurrentAddr(tls, v) + nResultCol
		i = 0
		for {
			if !(i < nResultCol) {
				break
			}
			pColl = _sqlite3ExprCollSeq(tls, pParse, (*(*TExprList_item)(unsafe.Pointer(pEList + 8 + uintptr(i)*32))).FpExpr)
			if i < nResultCol-1 {
				_sqlite3VdbeAddOp3(tls, v, int32(OP_Ne), regElem+i, iJump, regPrev+i)
			} else {
				_sqlite3VdbeAddOp3(tls, v, int32(OP_Eq), regElem+i, addrRepeat, regPrev+i)
			}
			_sqlite3VdbeChangeP4(tls, v, -int32(1), pColl, -int32(2))
			_sqlite3VdbeChangeP5(tls, v, uint16(SQLITE_NULLEQ))
			goto _2
		_2:
			;
			i = i + 1
		}
		_sqlite3VdbeAddOp3(tls, v, int32(OP_Copy), regElem, regPrev, nResultCol-1)
	case int32(WHERE_DISTINCT_UNIQUE):
	default:
		r1 = _sqlite3GetTempReg(tls, pParse)
		_sqlite3VdbeAddOp4Int(tls, v, int32(OP_Found), iTab, addrRepeat, regElem, nResultCol)
		_sqlite3VdbeAddOp3(tls, v, int32(OP_MakeRecord), regElem, nResultCol, r1)
		_sqlite3VdbeAddOp4Int(tls, v, int32(OP_IdxInsert), iTab, r1, regElem, nResultCol)
		_sqlite3VdbeChangeP5(tls, v, uint16(OPFLAG_USESEEKRESULT))
		_sqlite3ReleaseTempReg(tls, pParse, r1)
		iRet = iTab
		break
	}
	return iRet
}

func _estimateTableWidth(tls *libc.TLS, pTab uintptr) {
	var i int32
	var pTabCol uintptr
	var wTable uint32
	wTable = uint32(0)
	i = int32((*TTable)(unsafe.Pointer(pTab)).FnCol)
	pTabCol = (*TTable)(unsafe.Pointer(pTab)).FaCol
	for {
		if !(i > 0) {
			break
		}
		wTable = wTable + uint32((*TColumn)(unsafe.Pointer(pTabCol)).FszEst)
		goto _1
	_1:
		;
		i = i - 1
		pTabCol += 16
	}
	if int32((*TTable)(unsafe.Pointer(pTab)).FiPKey) < 0 {
		wTable = wTable + 1
	}
	(*TTable)(unsafe.Pointer(pTab)).FszTabRow = _sqlite3LogEst(tls, uint64(wTable*4))
}

func _fts5ShadowName(tls *libc.TLS, zName uintptr) (r int32) {
	var i uint32
	i = uint32(0)
	for {
		if !(uint64(i) < uint64(40)/uint64(8)) {
			break
		}
		if Xsqlite3_stricmp(tls, zName, _azName2[i]) == 0 {
			return int32(1)
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	return 0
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

func _sqlite3Fts5BufferZero(tls *libc.TLS, pBuf unsafe.Pointer) {
	*(*int32)(unsafe.Add(pBuf, 8)) = 0
}

func _sqlite3Fts5ExprQueryToken(tls *libc.TLS, pExpr uintptr, iPhrase int32, iToken int32, ppOut uintptr, pnOut uintptr) (r int32) {
	var pPhrase uintptr
	pPhrase = uintptr(0)
	if iPhrase < 0 || iPhrase >= (*TFts5Expr)(unsafe.Pointer(pExpr)).FnPhrase {
		return int32(SQLITE_RANGE)
	}
	pPhrase = *(*uintptr)(unsafe.Pointer((*TFts5Expr)(unsafe.Pointer(pExpr)).FapExprPhrase + uintptr(iPhrase)*8))
	if iToken < 0 || iToken >= (*TFts5ExprPhrase)(unsafe.Pointer(pPhrase)).FnTerm {
		return int32(SQLITE_RANGE)
	}
	*(*uintptr)(unsafe.Pointer(ppOut)) = (*(*TFts5ExprTerm)(unsafe.Pointer(pPhrase + 32 + uintptr(iToken)*40))).FpTerm
	*(*int32)(unsafe.Pointer(pnOut)) = (*(*TFts5ExprTerm)(unsafe.Pointer(pPhrase + 32 + uintptr(iToken)*40))).FnFullTerm
	return SQLITE_OK
}

func _sqlite3WhereExprListUsage(tls *libc.TLS, pMaskSet uintptr, pList uintptr) (r TBitmask) {
	var i int32
	var mask TBitmask
	mask = uint64(0)
	if pList != 0 {
		i = 0
		for {
			if !(i < (*TExprList)(unsafe.Pointer(pList)).FnExpr) {
				break
			}
			mask = mask | _sqlite3WhereExprUsage(tls, pMaskSet, (*(*TExprList_item)(unsafe.Pointer(pList + 8 + uintptr(i)*32))).FpExpr)
			goto _1
		_1:
			;
			i = i + 1
		}
	}
	return mask
}

func _vdbeMergeEngineLevel0(tls *libc.TLS, pTask uintptr, nPMA int32, piOffset unsafe.Pointer, ppOut unsafe.Pointer) (r int32) {
	var i, rc int32
	var iOff, nDummy Ti64
	var pNew, pReadr, v1 uintptr
	iOff = *(*Ti64)(piOffset)
	rc = SQLITE_OK
	v1 = _vdbeMergeEngineNew(tls, nPMA)
	pNew = v1
	*(*uintptr)(ppOut) = v1
	if pNew == 0 {
		rc = int32(SQLITE_NOMEM)
	}
	i = 0
	for {
		if !(i < nPMA && rc == SQLITE_OK) {
			break
		}
		nDummy = 0
		pReadr = (*TMergeEngine)(unsafe.Pointer(pNew)).FaReadr + uintptr(i)*80
		rc = _vdbePmaReaderInit(tls, pTask, pTask+64, iOff, pReadr, unsafe.Pointer(&nDummy))
		iOff = (*TPmaReader)(unsafe.Pointer(pReadr)).FiEof
		goto _2
	_2:
		;
		i = i + 1
	}
	if rc != SQLITE_OK {
		_vdbeMergeEngineFree(tls, pNew)
		*(*uintptr)(ppOut) = uintptr(0)
	}
	*(*Ti64)(piOffset) = iOff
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

type TRCStr = struct{ FnRCRef Tu64 }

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

type TWhereOrCost = struct {
	Fprereq TBitmask
	FrRun   TLogEst
	FnOut   TLogEst
}

type TWhereOrInfo = struct {
	Fwc        TWhereClause
	Findexable TBitmask
}

type TWhereOrSet = struct {
	Fn Tu16
	Fa [3]TWhereOrCost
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

type Ttime_t = int64

type TNanInfName = struct {
	Fc1     int8
	Fc2     int8
	Fn      int8
	FeType  int8
	FnRepl  int8
	FzMatch uintptr
	FzRepl  uintptr
}

type TWhereScan = struct {
	FpOrigWC   uintptr
	FpWC       uintptr
	FzCollName uintptr
	FpIdxExpr  uintptr
	Fk         int32
	FopMask    Tu32
	Fidxaff    int8
	FiEquiv    uint8
	FnEquiv    uint8
	FaiCur     [11]int32
	FaiColumn  [11]Ti16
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
	*(*int8)(unsafe.Pointer(zBuf + uintptr((*(*TStrAccum)(unsafe.Pointer(bp))).FnChar))) = 0
	return zBuf
}

func _fts5_isopenquote(tls *libc.TLS, x int8) (r int32) {
	return libc.BoolInt32(int32(x) == 34 || int32(x) == 39 || int32(x) == 91 || int32(x) == 96)
}

func _jsonAppendSeparator(tls *libc.TLS, p uintptr) {
	var c int8
	if (*TJsonString)(unsafe.Pointer(p)).FnUsed == 0 {
		return
	}
	c = *(*int8)(unsafe.Pointer((*TJsonString)(unsafe.Pointer(p)).FzBuf + uintptr((*TJsonString)(unsafe.Pointer(p)).FnUsed-1)))
	if int32(c) == 91 || int32(c) == 123 {
		return
	}
	_jsonAppendChar(tls, p, int8(','))
}

func _jsonIs4HexB(tls *libc.TLS, z uintptr, pOp unsafe.Pointer) (r int32) {
	if int32(*(*int8)(unsafe.Pointer(z))) != 117 {
		return 0
	}
	if !(_jsonIs4Hex(tls, z+1) != 0) {
		return 0
	}
	*(*int32)(pOp) = int32(JSONB_TEXTJ)
	return int32(1)
}

func _sqlite3VdbeMultiLoad(tls *libc.TLS, p uintptr, iDest int32, zTypes uintptr, va uintptr) {
	var ap Tva_list
	var c, v2 int8
	var i, v3 int32
	var z uintptr
	ap = va
	i = 0
	for {
		v2 = *(*int8)(unsafe.Pointer(zTypes + uintptr(i)))
		c = v2
		if !(int32(v2) != 0) {
			break
		}
		if int32(c) == 115 {
			z = libc.VaUintptr(&ap)
			if z == 0 {
				v3 = int32(OP_Null)
			} else {
				v3 = int32(OP_String8)
			}
			_sqlite3VdbeAddOp4(tls, p, v3, 0, iDest+i, 0, z, 0)
		} else {
			if int32(c) == 105 {
				_sqlite3VdbeAddOp2(tls, p, int32(OP_Integer), libc.VaInt32(&ap), iDest+i)
			} else {
				goto skip_op_resultrow
			}
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	_sqlite3VdbeAddOp2(tls, p, int32(OP_ResultRow), iDest, i)
	goto skip_op_resultrow
skip_op_resultrow:
}

func _sqlite3HeapNearlyFull(tls *libc.TLS) (r int32) {
	return libc.AtomicLoadNInt32(uintptr(unsafe.Pointer(&_mem0))+24, int32(0))
}

func _geopolyArea(tls *libc.TLS, p uintptr) (r float64) {
	var ii int32
	var rArea float64
	rArea = float64(0)
	ii = 0
	for {
		if !(ii < (*TGeoPoly)(unsafe.Pointer(p)).FnVertex-1) {
			break
		}
		rArea = rArea + float64(float64((*(*TGeoCoord)(unsafe.Pointer(p + 8 + uintptr(ii*2)*4))-*(*TGeoCoord)(unsafe.Pointer(p + 8 + uintptr((ii+1)*2)*4)))*(*(*TGeoCoord)(unsafe.Pointer(p + 8 + uintptr(ii*2+1)*4))+*(*TGeoCoord)(unsafe.Pointer(p + 8 + uintptr((ii+1)*2+1)*4))))*float64(0.5))
		goto _1
	_1:
		;
		ii = ii + 1
	}
	rArea = rArea + float64(float64((*(*TGeoCoord)(unsafe.Pointer(p + 8 + uintptr(ii*2)*4))-*(*TGeoCoord)(unsafe.Pointer(p + 8 + uintptr(0))))*(*(*TGeoCoord)(unsafe.Pointer(p + 8 + uintptr(ii*2+1)*4))+*(*TGeoCoord)(unsafe.Pointer(p + 8 + uintptr(4)))))*float64(0.5))
	return rArea
}
