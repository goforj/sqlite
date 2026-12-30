//go:build windows && amd64

// Code generated from modernc.org/sqlite v1.63.0. DO NOT EDIT.
package sqlpart3

import (
	libc "modernc.org/libc"
	unsafe "unsafe"
)

var _ unsafe.Pointer

func callbackXsqlite3_bind_blob() func(tls *libc.TLS, pStmt uintptr, i int32, zData uintptr, nData int32, __ccgo_fp_xDel uintptr) (r int32) {
	return Xsqlite3_bind_blob
}
func callbackXsqlite3_bind_text() func(tls *libc.TLS, pStmt uintptr, i int32, zData uintptr, nData int32, __ccgo_fp_xDel uintptr) (r int32) {
	return Xsqlite3_bind_text
}
func callbackXsqlite3_busy_handler() func(tls *libc.TLS, db uintptr, __ccgo_fp_xBusy uintptr, pArg uintptr) (r int32) {
	return Xsqlite3_busy_handler
}
func callbackXsqlite3_busy_timeout() func(tls *libc.TLS, db uintptr, ms int32) (r int32) {
	return Xsqlite3_busy_timeout
}
func callbackXsqlite3_result_blob() func(tls *libc.TLS, pCtx uintptr, z uintptr, n int32, __ccgo_fp_xDel uintptr) {
	return Xsqlite3_result_blob
}
func callbackXsqlite3_result_pointer() func(tls *libc.TLS, pCtx uintptr, pPtr uintptr, zPType uintptr, __ccgo_fp_xDestructor uintptr) {
	return Xsqlite3_result_pointer
}
func callbackXsqlite3_result_text() func(tls *libc.TLS, pCtx uintptr, z uintptr, n int32, __ccgo_fp_xDel uintptr) {
	return Xsqlite3_result_text
}
func callbackXsqlite3_sleep() func(tls *libc.TLS, ms int32) (r int32) { return Xsqlite3_sleep }
func callbackXsqlite3_str_free() func(tls *libc.TLS, p uintptr)       { return Xsqlite3_str_free }
func callbackXsqlite3_strlike() func(tls *libc.TLS, zPattern uintptr, zStr uintptr, esc uint32) (r int32) {
	return Xsqlite3_strlike
}
func callbackXsqlite3_total_changes() func(tls *libc.TLS, db uintptr) (r int32) {
	return Xsqlite3_total_changes
}
func callbackXsqlite3_total_changes64() func(tls *libc.TLS, db uintptr) (r Tsqlite3_int64) {
	return Xsqlite3_total_changes64
}
func callbackXsqlite3_value_numeric_type() func(tls *libc.TLS, pVal uintptr) (r int32) {
	return Xsqlite3_value_numeric_type
}
func callbackXsqlite3_expired() func(tls *libc.TLS, pStmt uintptr) (r int32) { return Xsqlite3_expired }
func callbackXsqlite3_interrupt() func(tls *libc.TLS, db uintptr)            { return Xsqlite3_interrupt }
func callbackXsqlite3_profile() func(tls *libc.TLS, db uintptr, __ccgo_fp_xProfile uintptr, pArg uintptr) (r uintptr) {
	return Xsqlite3_profile
}
func callbackXsqlite3_str_new() func(tls *libc.TLS, db uintptr) (r uintptr) { return Xsqlite3_str_new }
func callbackXsqlite3_vtab_distinct() func(tls *libc.TLS, pIdxInfo uintptr) (r int32) {
	return Xsqlite3_vtab_distinct
}
func callback_geopolyOverlapFunc() func(tls *libc.TLS, context uintptr, argc int32, argv uintptr) {
	return _geopolyOverlapFunc
}
func callback_geopolyWithinFunc() func(tls *libc.TLS, context uintptr, argc int32, argv uintptr) {
	return _geopolyWithinFunc
}
func callbackXsqlite3_bind_blob64() func(tls *libc.TLS, pStmt uintptr, i int32, zData uintptr, nData Tsqlite3_uint64, __ccgo_fp_xDel uintptr) (r int32) {
	return Xsqlite3_bind_blob64
}
func callbackXsqlite3_bind_null() func(tls *libc.TLS, pStmt uintptr, i int32) (r int32) {
	return Xsqlite3_bind_null
}
func callbackXsqlite3_bind_text16() func(tls *libc.TLS, pStmt uintptr, i int32, zData uintptr, n int32, __ccgo_fp_xDel uintptr) (r int32) {
	return Xsqlite3_bind_text16
}
func callbackXsqlite3_bind_text64() func(tls *libc.TLS, pStmt uintptr, i int32, zData uintptr, nData Tsqlite3_uint64, __ccgo_fp_xDel uintptr, enc uint8) (r int32) {
	return Xsqlite3_bind_text64
}
func callbackXsqlite3_bind_value() func(tls *libc.TLS, pStmt uintptr, i int32, pValue uintptr) (r int32) {
	return Xsqlite3_bind_value
}
func callbackXsqlite3_progress_handler() func(tls *libc.TLS, db uintptr, nOps int32, __ccgo_fp_xProgress uintptr, pArg uintptr) {
	return Xsqlite3_progress_handler
}
func callbackXsqlite3_result_blob64() func(tls *libc.TLS, pCtx uintptr, z uintptr, n Tsqlite3_uint64, __ccgo_fp_xDel uintptr) {
	return Xsqlite3_result_blob64
}
func callbackXsqlite3_result_error_code() func(tls *libc.TLS, pCtx uintptr, errCode int32) {
	return Xsqlite3_result_error_code
}
func callbackXsqlite3_result_error_toobig() func(tls *libc.TLS, pCtx uintptr) {
	return Xsqlite3_result_error_toobig
}
func callbackXsqlite3_result_str() func(tls *libc.TLS, pCtx uintptr, pStr uintptr, eOwn int32) {
	return Xsqlite3_result_str
}
func callbackXsqlite3_result_text16() func(tls *libc.TLS, pCtx uintptr, z uintptr, n int32, __ccgo_fp_xDel uintptr) {
	return Xsqlite3_result_text16
}
func callbackXsqlite3_result_text16be() func(tls *libc.TLS, pCtx uintptr, z uintptr, n int32, __ccgo_fp_xDel uintptr) {
	return Xsqlite3_result_text16be
}
func callbackXsqlite3_result_text16le() func(tls *libc.TLS, pCtx uintptr, z uintptr, n int32, __ccgo_fp_xDel uintptr) {
	return Xsqlite3_result_text16le
}
func callbackXsqlite3_result_text64() func(tls *libc.TLS, pCtx uintptr, z uintptr, n Tsqlite3_uint64, __ccgo_fp_xDel uintptr, enc uint8) {
	return Xsqlite3_result_text64
}
func callbackXsqlite3_result_value() func(tls *libc.TLS, pCtx uintptr, pValue uintptr) {
	return Xsqlite3_result_value
}
func callbackXsqlite3_result_zeroblob() func(tls *libc.TLS, pCtx uintptr, n int32) {
	return Xsqlite3_result_zeroblob
}
func callbackXsqlite3_bind_double() func(tls *libc.TLS, pStmt uintptr, i int32, rValue float64) (r int32) {
	return Xsqlite3_bind_double
}
func callbackXsqlite3_bind_pointer() func(tls *libc.TLS, pStmt uintptr, i int32, pPtr uintptr, zPTtype uintptr, __ccgo_fp_xDestructor uintptr) (r int32) {
	return Xsqlite3_bind_pointer
}
func callbackXsqlite3_bind_zeroblob() func(tls *libc.TLS, pStmt uintptr, i int32, n int32) (r int32) {
	return Xsqlite3_bind_zeroblob
}
func callbackXsqlite3_bind_zeroblob64() func(tls *libc.TLS, pStmt uintptr, i int32, n Tsqlite3_uint64) (r int32) {
	return Xsqlite3_bind_zeroblob64
}
func callbackXsqlite3_create_filename() func(tls *libc.TLS, zDatabase uintptr, zJournal uintptr, zWal uintptr, nParam int32, azParam uintptr) (r uintptr) {
	return Xsqlite3_create_filename
}
func callbackXsqlite3_result_zeroblob64() func(tls *libc.TLS, pCtx uintptr, n Tu64) (r int32) {
	return Xsqlite3_result_zeroblob64
}

//go:linkname _vdbeSafetyNotNull goforj.dev/sqlite/internal/engine/sqlpart7._vdbeSafetyNotNull
func _vdbeSafetyNotNull(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _sqlite3ReportError goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ReportError
func _sqlite3ReportError(tls *libc.TLS, iErr int32, lineno int32, zType uintptr) (r int32)

//go:linkname __ccgo_ts goforj.dev/sqlite/internal/engine/sqlbase.__ccgo_ts
var __ccgo_ts uintptr

//go:linkname Xsqlite3_mutex_enter goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_mutex_enter
func Xsqlite3_mutex_enter(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3Error goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3Error
func _sqlite3Error(tls *libc.TLS, db uintptr, err_code int32)

//go:linkname Xsqlite3_mutex_leave goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_mutex_leave
func Xsqlite3_mutex_leave(tls *libc.TLS, p uintptr)

//go:linkname Xsqlite3_log goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_log
func Xsqlite3_log(tls *libc.TLS, iErrCode int32, zFormat uintptr, va uintptr)

//go:linkname _sqlite3VdbeMemRelease goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeMemRelease
func _sqlite3VdbeMemRelease(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3VdbeMemSetNull goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeMemSetNull
func _sqlite3VdbeMemSetNull(tls *libc.TLS, pMem uintptr)

//go:linkname _sqlite3Config goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Config
var _sqlite3Config TSqlite3Config

//go:linkname Xsqlite3_free goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_free
func Xsqlite3_free(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3ErrorToParser goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ErrorToParser
func _sqlite3ErrorToParser(tls *libc.TLS, db uintptr, errCode int32) (r int32)

//go:linkname _sqlite3VdbeMemClearAndResize goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeMemClearAndResize
func _sqlite3VdbeMemClearAndResize(tls *libc.TLS, pMem uintptr, szNew int32) (r int32)

//go:linkname _sqlite3VdbeMemSetStr goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3VdbeMemSetStr
func _sqlite3VdbeMemSetStr(tls *libc.TLS, pMem uintptr, z uintptr, n Ti64, enc Tu8, __ccgo_fp_xDel uintptr) (r int32)

//go:linkname _sqlite3VdbeChangeEncoding goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeChangeEncoding
func _sqlite3VdbeChangeEncoding(tls *libc.TLS, pMem uintptr, desiredEnc int32) (r int32)

//go:linkname _sqlite3ApiExit goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3ApiExit
func _sqlite3ApiExit(tls *libc.TLS, db uintptr, rc int32) (r int32)

//go:linkname _delays goforj.dev/sqlite/internal/engine/sqlbase._delays
var _delays [12]Tu8

//go:linkname _totals goforj.dev/sqlite/internal/engine/sqlbase._totals
var _totals [12]Tu8

//go:linkname Xsqlite3_result_error_nomem goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_result_error_nomem
func Xsqlite3_result_error_nomem(tls *libc.TLS, pCtx uintptr)

//go:linkname _vdbeMemClear goforj.dev/sqlite/internal/engine/sqlbase._vdbeMemClear
func _vdbeMemClear(tls *libc.TLS, p uintptr)

//go:linkname Xsqlite3_vfs_find goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_vfs_find
func Xsqlite3_vfs_find(tls *libc.TLS, zVfs uintptr) (r uintptr)

//go:linkname _sqlite3OomStr goforj.dev/sqlite/internal/engine/sqlbase._sqlite3OomStr
var _sqlite3OomStr Tsqlite3_str

//go:linkname _sqlite3_str_reset__ccgo_gp goforj.dev/sqlite/internal/engine/sqlbase._sqlite3_str_reset__ccgo_gp
func _sqlite3_str_reset__ccgo_gp(tls *libc.TLS, p unsafe.Pointer)

//go:linkname _patternCompare goforj.dev/sqlite/internal/engine/sqlpart8._patternCompare
func _patternCompare(tls *libc.TLS, zPattern uintptr, zString uintptr, pInfo uintptr, matchOther Tu32) (r int32)

//go:linkname _likeInfoNorm goforj.dev/sqlite/internal/engine/sqlbase._likeInfoNorm
var _likeInfoNorm TcompareInfo

//go:linkname _aType goforj.dev/sqlite/internal/engine/sqlbase._aType
var _aType [64]Tu8

//go:linkname Xsqlite3_msize goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_msize
func Xsqlite3_msize(tls *libc.TLS, p uintptr) (r Tsqlite3_uint64)

//go:linkname _sqlite3CtypeMap goforj.dev/sqlite/internal/engine/sqlbase._sqlite3CtypeMap
var _sqlite3CtypeMap [256]uint8

//go:linkname _sqlite3Fp10Convert2 goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Fp10Convert2
func _sqlite3Fp10Convert2(tls *libc.TLS, d Tu64, p int32) (r float64)

//go:linkname _sqlite3DbStrNDup goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbStrNDup
func _sqlite3DbStrNDup(tls *libc.TLS, db uintptr, z uintptr, n Tu64) (r uintptr)

//go:linkname _sqlite3DbMallocRaw goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbMallocRaw
func _sqlite3DbMallocRaw(tls *libc.TLS, db uintptr, n Tu64) (r uintptr)

//go:linkname _sqlite3RealToI64 goforj.dev/sqlite/internal/engine/sqlbase._sqlite3RealToI64
func _sqlite3RealToI64(tls *libc.TLS, r float64) (r1 Ti64)

//go:linkname _compare2pow63 goforj.dev/sqlite/internal/engine/sqlbase._compare2pow63
func _compare2pow63(tls *libc.TLS, zNum uintptr, incr int32) (r int32)

//go:linkname _sqlite3VdbeAddOp3 goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3VdbeAddOp3
func _sqlite3VdbeAddOp3(tls *libc.TLS, p uintptr, op int32, p1 int32, p2 int32, p3 int32) (r int32)

//go:linkname _sqlite3VdbeAddFunctionCall goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3VdbeAddFunctionCall
func _sqlite3VdbeAddFunctionCall(tls *libc.TLS, pParse uintptr, p1 int32, p2 int32, p3 int32, nArg int32, pFunc uintptr, eCallCtx int32) (r int32)

//go:linkname _statGetFuncdef goforj.dev/sqlite/internal/engine/sqlbase._statGetFuncdef
var _statGetFuncdef TFuncDef

//go:linkname _sqlite3VdbeMemSetInt64 goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeMemSetInt64
func _sqlite3VdbeMemSetInt64(tls *libc.TLS, pMem uintptr, val Ti64)

//go:linkname _sqlite3VdbeIntValue goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeIntValue
func _sqlite3VdbeIntValue(tls *libc.TLS, pMem uintptr) (r Ti64)

//go:linkname Xsqlite3_user_data goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_user_data
func Xsqlite3_user_data(tls *libc.TLS, p uintptr) (r uintptr)

//go:linkname _sqlite3VdbeMemSetDouble goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeMemSetDouble
func _sqlite3VdbeMemSetDouble(tls *libc.TLS, pMem uintptr, val float64)

//go:linkname _sqlite3VdbeRealValue goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeRealValue
func _sqlite3VdbeRealValue(tls *libc.TLS, pMem uintptr) (r float64)

//go:linkname _sqlite3PagerUnrefPageOne goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3PagerUnrefPageOne
func _sqlite3PagerUnrefPageOne(tls *libc.TLS, pPg uintptr)

//go:linkname _sqlite3VMPrintf goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VMPrintf
func _sqlite3VMPrintf(tls *libc.TLS, db uintptr, zFormat uintptr, ap Tva_list) (r uintptr)

//go:linkname _execSql goforj.dev/sqlite/internal/engine/sqlpart9._execSql
func _execSql(tls *libc.TLS, db uintptr, pzErrMsg uintptr, zSql uintptr) (r int32)

//go:linkname _fts5CacheInstArray goforj.dev/sqlite/internal/engine/sqlpart2._fts5CacheInstArray
func _fts5CacheInstArray(tls *libc.TLS, pCsr uintptr) (r int32)

//go:linkname _fts5InitVtab goforj.dev/sqlite/internal/engine/sqlpart2._fts5InitVtab
func _fts5InitVtab(tls *libc.TLS, bCreate int32, db uintptr, pAux uintptr, argc int32, argv uintptr, ppVTab uintptr, pzErr uintptr) (r int32)

//go:linkname Xsqlite3_aggregate_context goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_aggregate_context
func Xsqlite3_aggregate_context(tls *libc.TLS, p uintptr, nByte int32) (r uintptr)

//go:linkname Xsqlite3_str_value goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_str_value
func Xsqlite3_str_value(tls *libc.TLS, p uintptr) (r uintptr)

//go:linkname _sqlite3StrAccumInit goforj.dev/sqlite/internal/engine/sqlbase._sqlite3StrAccumInit
func _sqlite3StrAccumInit(tls *libc.TLS, p unsafe.Pointer, db uintptr, zBase uintptr, n int32, mx int32)

//go:linkname Xsqlite3_mprintf goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_mprintf
func Xsqlite3_mprintf(tls *libc.TLS, zFormat uintptr, va uintptr) (r uintptr)

//go:linkname Xsqlite3_result_error goforj.dev/sqlite/internal/engine/sqlpart5.Xsqlite3_result_error
func Xsqlite3_result_error(tls *libc.TLS, pCtx uintptr, z uintptr, n int32)

//go:linkname _sqlite3ValueText goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ValueText
func _sqlite3ValueText(tls *libc.TLS, pVal uintptr, enc Tu8) (r uintptr)

//go:linkname _aMx goforj.dev/sqlite/internal/engine/sqlbase._aMx
var _aMx [6]Tu16

//go:linkname _sqlite3StrICmp goforj.dev/sqlite/internal/engine/sqlbase._sqlite3StrICmp
func _sqlite3StrICmp(tls *libc.TLS, zLeft uintptr, zRight uintptr) (r int32)

//go:linkname _sqlite3ValueBytes goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ValueBytes
func _sqlite3ValueBytes(tls *libc.TLS, pVal uintptr, enc Tu8) (r int32)

//go:linkname _sqlite3UpperToLower goforj.dev/sqlite/internal/engine/sqlbase._sqlite3UpperToLower
var _sqlite3UpperToLower [274]uint8

//go:linkname Xsqlite3_stricmp goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_stricmp
func Xsqlite3_stricmp(tls *libc.TLS, zLeft uintptr, zRight uintptr) (r int32)

//go:linkname Xsqlite3_strnicmp goforj.dev/sqlite/internal/engine/sqlpart5.Xsqlite3_strnicmp
func Xsqlite3_strnicmp(tls *libc.TLS, zLeft uintptr, zRight uintptr, N int32) (r int32)

//go:linkname _sqlite3MutexAlloc goforj.dev/sqlite/internal/engine/sqlbase._sqlite3MutexAlloc
func _sqlite3MutexAlloc(tls *libc.TLS, id int32) (r uintptr)

//go:linkname Xsqlite3_context_db_handle goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_context_db_handle
func Xsqlite3_context_db_handle(tls *libc.TLS, p uintptr) (r uintptr)

//go:linkname _aXformType goforj.dev/sqlite/internal/engine/sqlbase._aXformType
var _aXformType [6]struct {
	FnName  Tu8
	FzName  [7]int8
	FrLimit float32
	FrXform float32
}

//go:linkname _vdbeMemClearExternAndSetNull goforj.dev/sqlite/internal/engine/sqlbase._vdbeMemClearExternAndSetNull
func _vdbeMemClearExternAndSetNull(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3VdbeMemMakeWriteable goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeMemMakeWriteable
func _sqlite3VdbeMemMakeWriteable(tls *libc.TLS, pMem uintptr) (r int32)

//go:linkname _sqlite3GetVdbe goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3GetVdbe
func _sqlite3GetVdbe(tls *libc.TLS, pParse uintptr) (r uintptr)

//go:linkname _sqlite3Malloc goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Malloc
func _sqlite3Malloc(tls *libc.TLS, n Tu64) (r uintptr)

//go:linkname Xsqlite3_randomness goforj.dev/sqlite/internal/engine/sqlinit.Xsqlite3_randomness
func Xsqlite3_randomness(tls *libc.TLS, N int32, pBuf uintptr)

//go:linkname _sqlite3VdbeSetNumCols goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3VdbeSetNumCols
func _sqlite3VdbeSetNumCols(tls *libc.TLS, p uintptr, nResColumn int32)

//go:linkname _sqlite3DbMallocRawNN goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbMallocRawNN
func _sqlite3DbMallocRawNN(tls *libc.TLS, db uintptr, n Tu64) (r uintptr)

//go:linkname _sqlite3DequoteExpr goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3DequoteExpr
func _sqlite3DequoteExpr(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3ExprCheckHeight goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3ExprCheckHeight
func _sqlite3ExprCheckHeight(tls *libc.TLS, pParse uintptr, nHeight int32) (r int32)

//go:linkname _sqlite3Dequote goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Dequote
func _sqlite3Dequote(tls *libc.TLS, z uintptr)

//go:linkname _sqlite3FindDbName goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3FindDbName
func _sqlite3FindDbName(tls *libc.TLS, db uintptr, zName uintptr) (r int32)

//go:linkname _sqlite3FkReferences goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3FkReferences
func _sqlite3FkReferences(tls *libc.TLS, pTab uintptr) (r uintptr)

//go:linkname _fkParentIsModified goforj.dev/sqlite/internal/engine/sqlpart6._fkParentIsModified
func _fkParentIsModified(tls *libc.TLS, pTab uintptr, p uintptr, aChange uintptr, bChngRowid int32) (r int32)

//go:linkname _sqlite3ColumnColl goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3ColumnColl
func _sqlite3ColumnColl(tls *libc.TLS, pCol uintptr) (r uintptr)

//go:linkname _sqlite3StrBINARY goforj.dev/sqlite/internal/engine/sqlbase._sqlite3StrBINARY
var _sqlite3StrBINARY [7]int8

//go:linkname _sqlite3ErrorMsg goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ErrorMsg
func _sqlite3ErrorMsg(tls *libc.TLS, pParse unsafe.Pointer, zFormat uintptr, va uintptr)

//go:linkname _sqlite3PExpr goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3PExpr
func _sqlite3PExpr(tls *libc.TLS, pParse uintptr, op int32, pLeft uintptr, pRight uintptr) (r uintptr)

//go:linkname _sqlite3ExprAnd goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3ExprAnd
func _sqlite3ExprAnd(tls *libc.TLS, pParse uintptr, pLeft uintptr, pRight uintptr) (r uintptr)

//go:linkname _sqlite3ColumnExprAuth goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3ColumnExprAuth
func _sqlite3ColumnExprAuth(tls *libc.TLS, pTab uintptr, pCol uintptr, pParse uintptr) (r uintptr)

//go:linkname _sqlite3ExprDup goforj.dev/sqlite/internal/engine/sqlpart4._sqlite3ExprDup
func _sqlite3ExprDup(tls *libc.TLS, db uintptr, p uintptr, flags int32) (r uintptr)

//go:linkname _sqlite3ExprListAppend goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3ExprListAppend
func _sqlite3ExprListAppend(tls *libc.TLS, pParse uintptr, pList uintptr, pExpr uintptr) (r uintptr)

//go:linkname _sqlite3DbMallocZero goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbMallocZero
func _sqlite3DbMallocZero(tls *libc.TLS, db uintptr, n Tu64) (r uintptr)

//go:linkname _sqlite3SrcListAppend goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3SrcListAppend
func _sqlite3SrcListAppend(tls *libc.TLS, pParse uintptr, pList uintptr, pTable uintptr, pDatabase uintptr) (r uintptr)

//go:linkname _sqlite3DbStrDup goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbStrDup
func _sqlite3DbStrDup(tls *libc.TLS, db uintptr, z uintptr) (r uintptr)

//go:linkname _sqlite3SelectNew goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3SelectNew
func _sqlite3SelectNew(tls *libc.TLS, pParse uintptr, pEList uintptr, pSrc uintptr, pWhere uintptr, pGroupBy uintptr, pHaving uintptr, pOrderBy uintptr, selFlags Tu32, pLimit uintptr) (r uintptr)

//go:linkname _sqlite3ExprListDup goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3ExprListDup
func _sqlite3ExprListDup(tls *libc.TLS, db uintptr, p uintptr, flags int32) (r uintptr)

//go:linkname _sqlite3SelectDup goforj.dev/sqlite/internal/engine/sqlpart4._sqlite3SelectDup
func _sqlite3SelectDup(tls *libc.TLS, db uintptr, pDup uintptr, flags int32) (r uintptr)

//go:linkname _sqlite3ExprDelete goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3ExprDelete
func _sqlite3ExprDelete(tls *libc.TLS, db unsafe.Pointer, p uintptr)

//go:linkname _sqlite3ExprListDelete goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3ExprListDelete
func _sqlite3ExprListDelete(tls *libc.TLS, db unsafe.Pointer, pList uintptr)

//go:linkname _sqlite3SelectDelete goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3SelectDelete
func _sqlite3SelectDelete(tls *libc.TLS, db unsafe.Pointer, p uintptr)

//go:linkname _fkTriggerDelete goforj.dev/sqlite/internal/engine/sqlpart5._fkTriggerDelete
func _fkTriggerDelete(tls *libc.TLS, dbMem unsafe.Pointer, p uintptr)

//go:linkname _getRowTrigger goforj.dev/sqlite/internal/engine/sqlpart7._getRowTrigger
func _getRowTrigger(tls *libc.TLS, pParse uintptr, pTrigger uintptr, pTab uintptr, orconf int32) (r uintptr)

//go:linkname _sqlite3VdbeAddOp4 goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3VdbeAddOp4
func _sqlite3VdbeAddOp4(tls *libc.TLS, p uintptr, op int32, p1 int32, p2 int32, p3 int32, zP4 uintptr, p4type int32) (r int32)

//go:linkname _sqlite3VdbeChangeP5 goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeChangeP5
func _sqlite3VdbeChangeP5(tls *libc.TLS, p uintptr, p5 Tu16)

//go:linkname Xsqlite3_reset goforj.dev/sqlite/internal/engine/sqlpart7.Xsqlite3_reset
func Xsqlite3_reset(tls *libc.TLS, pStmt uintptr) (r int32)

//go:linkname Xsqlite3_finalize goforj.dev/sqlite/internal/engine/sqlpart7.Xsqlite3_finalize
func Xsqlite3_finalize(tls *libc.TLS, pStmt uintptr) (r int32)

//go:linkname Xsqlite3_str_vappendf goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_str_vappendf
func Xsqlite3_str_vappendf(tls *libc.TLS, pAccum uintptr, fmt uintptr, ap Tva_list)

//go:linkname _sqlite3SelectPrep goforj.dev/sqlite/internal/engine/sqlpart4._sqlite3SelectPrep
func _sqlite3SelectPrep(tls *libc.TLS, pParse uintptr, p uintptr, pOuterNC uintptr)

//go:linkname _sqlite3MPrintf goforj.dev/sqlite/internal/engine/sqlbase._sqlite3MPrintf
func _sqlite3MPrintf(tls *libc.TLS, db uintptr, zFormat uintptr, va uintptr) (r uintptr)

//go:linkname _sqlite3ColumnType goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3ColumnType
func _sqlite3ColumnType(tls *libc.TLS, pCol uintptr, zDflt uintptr) (r uintptr)

//go:linkname _sqlite3SchemaToIndex goforj.dev/sqlite/internal/engine/sqlbase._sqlite3SchemaToIndex
func _sqlite3SchemaToIndex(tls *libc.TLS, db uintptr, pSchema uintptr) (r int32)

//go:linkname _sqlite3ResolveExprListNames goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3ResolveExprListNames
func _sqlite3ResolveExprListNames(tls *libc.TLS, pNC uintptr, pList uintptr) (r int32)

//go:linkname _sqlite3WalkExprList goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3WalkExprList
func _sqlite3WalkExprList(tls *libc.TLS, pWalker uintptr, p uintptr) (r int32)

//go:linkname _sqlite3ExprCodeFactorable goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ExprCodeFactorable
func _sqlite3ExprCodeFactorable(tls *libc.TLS, pParse uintptr, pExpr uintptr, target int32)

//go:linkname _sqlite3ExprAffinity goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3ExprAffinity
func _sqlite3ExprAffinity(tls *libc.TLS, pExpr uintptr) (r int8)

//go:linkname _sqlite3TableColumnToStorage goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3TableColumnToStorage
func _sqlite3TableColumnToStorage(tls *libc.TLS, pTab uintptr, iCol Ti16) (r Ti16)

//go:linkname Xsqlite3_initialize goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_initialize
func Xsqlite3_initialize(tls *libc.TLS) (r int32)

//go:linkname _sqlite3BeginWriteOperation goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3BeginWriteOperation
func _sqlite3BeginWriteOperation(tls *libc.TLS, pParse uintptr, setStatement int32, iDb int32)

//go:linkname _aTable goforj.dev/sqlite/internal/engine/sqlbase._aTable
var _aTable [3]struct {
	FzName uintptr
	FzCols uintptr
}

//go:linkname _sqlite3FindTable goforj.dev/sqlite/internal/engine/sqlinit._sqlite3FindTable
func _sqlite3FindTable(tls *libc.TLS, db uintptr, zName uintptr, zDatabase uintptr) (r uintptr)

//go:linkname _sqlite3NestedParse goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3NestedParse
func _sqlite3NestedParse(tls *libc.TLS, pParse uintptr, zFormat uintptr, va uintptr)

//go:linkname _sqlite3TableLock goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3TableLock
func _sqlite3TableLock(tls *libc.TLS, pParse uintptr, iDb int32, iTab TPgno, isWriteLock Tu8, zName uintptr)

//go:linkname _sqlite3VdbeAddOp4Int goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3VdbeAddOp4Int
func _sqlite3VdbeAddOp4Int(tls *libc.TLS, p uintptr, op int32, p1 int32, p2 int32, p3 int32, p4 int32) (r int32)

//go:linkname _sqlite3AuthCheck goforj.dev/sqlite/internal/engine/sqlbase._sqlite3AuthCheck
func _sqlite3AuthCheck(tls *libc.TLS, pParse uintptr, code int32, zArg1 uintptr, zArg2 uintptr, zArg3 uintptr) (r int32)

//go:linkname _sqlite3OpenTable goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3OpenTable
func _sqlite3OpenTable(tls *libc.TLS, pParse uintptr, iCur int32, iDb int32, pTab uintptr, opcode int32)

//go:linkname _sqlite3VdbeSetP4KeyInfo goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3VdbeSetP4KeyInfo
func _sqlite3VdbeSetP4KeyInfo(tls *libc.TLS, pParse uintptr, pIdx uintptr)

//go:linkname _statInitFuncdef goforj.dev/sqlite/internal/engine/sqlbase._statInitFuncdef
var _statInitFuncdef TFuncDef

//go:linkname _sqlite3VdbeMakeLabel goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeMakeLabel
func _sqlite3VdbeMakeLabel(tls *libc.TLS, pParse unsafe.Pointer) (r int32)

//go:linkname _sqlite3LocateCollSeq goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3LocateCollSeq
func _sqlite3LocateCollSeq(tls *libc.TLS, pParse uintptr, zName uintptr) (r uintptr)

//go:linkname _sqlite3VdbeGetOp goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeGetOp
func _sqlite3VdbeGetOp(tls *libc.TLS, p uintptr, addr int32) (r uintptr)

//go:linkname _sqlite3VdbeResolveLabel goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3VdbeResolveLabel
func _sqlite3VdbeResolveLabel(tls *libc.TLS, v uintptr, x int32)

//go:linkname _sqlite3PrimaryKeyIndex goforj.dev/sqlite/internal/engine/sqlbase._sqlite3PrimaryKeyIndex
func _sqlite3PrimaryKeyIndex(tls *libc.TLS, pTab uintptr) (r uintptr)

//go:linkname _sqlite3GetTempRange goforj.dev/sqlite/internal/engine/sqlbase._sqlite3GetTempRange
func _sqlite3GetTempRange(tls *libc.TLS, pParse uintptr, nReg int32) (r int32)

//go:linkname _sqlite3TableColumnToIndex goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3TableColumnToIndex
func _sqlite3TableColumnToIndex(tls *libc.TLS, pIdx uintptr, iCol int32) (r int32)

//go:linkname _sqlite3ReleaseTempRange goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ReleaseTempRange
func _sqlite3ReleaseTempRange(tls *libc.TLS, pParse uintptr, iReg int32, nReg int32)

//go:linkname _statPushFuncdef goforj.dev/sqlite/internal/engine/sqlbase._statPushFuncdef
var _statPushFuncdef TFuncDef

//go:linkname _sqlite3VdbeChangeP4 goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3VdbeChangeP4
func _sqlite3VdbeChangeP4(tls *libc.TLS, p uintptr, addr int32, _zP4 uintptr, n int32)

//go:linkname _sqlite3ClearTempRegCache goforj.dev/sqlite/internal/engine/sqlpart1._sqlite3ClearTempRegCache
func _sqlite3ClearTempRegCache(tls *libc.TLS, pParse uintptr)

//go:linkname _sqlite3ExprCodeLoadIndexColumn goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3ExprCodeLoadIndexColumn
func _sqlite3ExprCodeLoadIndexColumn(tls *libc.TLS, pParse uintptr, pIdx uintptr, iTabCur int32, iIdxCol int32, regOut int32)

//go:linkname _geopolyFuncParam goforj.dev/sqlite/internal/engine/sqlpart4._geopolyFuncParam
func _geopolyFuncParam(tls *libc.TLS, pCtx uintptr, pVal uintptr, pRc unsafe.Pointer) (r uintptr)

//go:linkname _sqlite3MemCompare goforj.dev/sqlite/internal/engine/sqlpart4._sqlite3MemCompare
func _sqlite3MemCompare(tls *libc.TLS, pMem1 uintptr, pMem2 uintptr, pColl uintptr) (r int32)

//go:linkname Xsqlite3_value_blob goforj.dev/sqlite/internal/engine/sqlpart5.Xsqlite3_value_blob
func Xsqlite3_value_blob(tls *libc.TLS, pVal uintptr) (r uintptr)

//go:linkname _sqlite3StrAccumEnlarge goforj.dev/sqlite/internal/engine/sqlbase._sqlite3StrAccumEnlarge
func _sqlite3StrAccumEnlarge(tls *libc.TLS, p uintptr, N Ti64) (r int32)

//go:linkname _hexdigits goforj.dev/sqlite/internal/engine/sqlbase._hexdigits
var _hexdigits [16]int8

//go:linkname Xsqlite3_str_append goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_str_append
func Xsqlite3_str_append(tls *libc.TLS, p uintptr, z uintptr, N int32)

//go:linkname _sqlite3ResolveSelfReference goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3ResolveSelfReference
func _sqlite3ResolveSelfReference(tls *libc.TLS, pParse uintptr, pTab uintptr, type1 int32, pExpr uintptr, pList uintptr) (r int32)

//go:linkname _sqlite3ExprCode goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3ExprCode
func _sqlite3ExprCode(tls *libc.TLS, pParse uintptr, pExpr uintptr, target int32)

//go:linkname _sqlite3VdbeUsesBtree goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3VdbeUsesBtree
func _sqlite3VdbeUsesBtree(tls *libc.TLS, p uintptr, i int32)

//go:linkname Xsqlite3_bind_int64 goforj.dev/sqlite/internal/engine/sqlpart7.Xsqlite3_bind_int64
func Xsqlite3_bind_int64(tls *libc.TLS, pStmt uintptr, i int32, iValue Tsqlite_int64) (r int32)

//go:linkname _sqlite3ErrStr goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3ErrStr
func _sqlite3ErrStr(tls *libc.TLS, rc int32) (r uintptr)

//go:linkname _sqlite3VdbeMemExpandBlob goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeMemExpandBlob
func _sqlite3VdbeMemExpandBlob(tls *libc.TLS, pMem uintptr) (r int32)

//go:linkname _sqlite3GetTempReg goforj.dev/sqlite/internal/engine/sqlbase._sqlite3GetTempReg
func _sqlite3GetTempReg(tls *libc.TLS, pParse uintptr) (r int32)

//go:linkname _sqlite3ReleaseTempReg goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ReleaseTempReg
func _sqlite3ReleaseTempReg(tls *libc.TLS, pParse uintptr, iReg int32)

//go:linkname _sqlite3IndexAffinityStr goforj.dev/sqlite/internal/engine/sqlpart4._sqlite3IndexAffinityStr
func _sqlite3IndexAffinityStr(tls *libc.TLS, db uintptr, pIdx uintptr) (r uintptr)

//go:linkname _sqlite3HaltConstraint goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3HaltConstraint
func _sqlite3HaltConstraint(tls *libc.TLS, pParse uintptr, errCode int32, onError int32, p4 uintptr, p4type Ti8, p5Errmsg Tu8)

//go:linkname _sqlite3MayAbort goforj.dev/sqlite/internal/engine/sqlbase._sqlite3MayAbort
func _sqlite3MayAbort(tls *libc.TLS, pParse uintptr)

//go:linkname _nodeBlobReset goforj.dev/sqlite/internal/engine/sqlpart9._nodeBlobReset
func _nodeBlobReset(tls *libc.TLS, pRtree uintptr)

//go:linkname _sqlite3_exec__ccgo_gp goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3_exec__ccgo_gp
func _sqlite3_exec__ccgo_gp(tls *libc.TLS, db uintptr, zSql uintptr, __ccgo_fp_xCallback Tsqlite3_callback, pArg uintptr, pzErrMsg unsafe.Pointer) (r int32)

//go:linkname _pragCName goforj.dev/sqlite/internal/engine/sqlbase._pragCName
var _pragCName [57]uintptr

//go:linkname _checkColumnOverlap goforj.dev/sqlite/internal/engine/sqlpart7._checkColumnOverlap
func _checkColumnOverlap(tls *libc.TLS, pIdList uintptr, pEList uintptr) (r int32)

//go:linkname _x goforj.dev/sqlite/internal/engine/sqlbase._x
var _x [32]uint8

//go:linkname _winFullPathnameNoMutex goforj.dev/sqlite/internal/engine/sqlinit._winFullPathnameNoMutex
func _winFullPathnameNoMutex(tls *libc.TLS, pVfs uintptr, zRelative uintptr, nFull int32, zFull uintptr) (r int32)

//go:linkname _sqlite3VdbeMemStringify goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeMemStringify
func _sqlite3VdbeMemStringify(tls *libc.TLS, pMem uintptr, enc Tu8, bForce Tu8) (r int32)

//go:linkname _sqlite3ExprIsSingleTableConstraint goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3ExprIsSingleTableConstraint
func _sqlite3ExprIsSingleTableConstraint(tls *libc.TLS, pExpr uintptr, pSrcList uintptr, iSrc int32, bAllowSubq int32) (r int32)

//go:linkname _sqlite3IndexAffinityOk goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3IndexAffinityOk
func _sqlite3IndexAffinityOk(tls *libc.TLS, pExpr unsafe.Pointer, idx_affinity int8) (r int32)

//go:linkname _whereLoopResize goforj.dev/sqlite/internal/engine/sqlpart4._whereLoopResize
func _whereLoopResize(tls *libc.TLS, db uintptr, p uintptr, n int32) (r int32)

//go:linkname _sqlite3ExprCompareCollSeq goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3ExprCompareCollSeq
func _sqlite3ExprCompareCollSeq(tls *libc.TLS, pParse uintptr, p unsafe.Pointer) (r uintptr)

//go:linkname _sqlite3IsBinary goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3IsBinary
func _sqlite3IsBinary(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _explainIndexColumnName goforj.dev/sqlite/internal/engine/sqlpart7._explainIndexColumnName
func _explainIndexColumnName(tls *libc.TLS, pIdx uintptr, i int32) (r uintptr)

//go:linkname _sqlite3StrAccumFinish goforj.dev/sqlite/internal/engine/sqlbase._sqlite3StrAccumFinish
func _sqlite3StrAccumFinish(tls *libc.TLS, p unsafe.Pointer) (r uintptr)

//go:linkname _sqlite3ExprIfFalse goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ExprIfFalse
func _sqlite3ExprIfFalse(tls *libc.TLS, pParse uintptr, pExpr uintptr, dest int32, jumpIfNull int32)

//go:linkname _sqlite3GenerateIndexKey goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3GenerateIndexKey
func _sqlite3GenerateIndexKey(tls *libc.TLS, pParse uintptr, pIdx uintptr, iDataCur int32, regOut int32, prefixOnly int32, piPartIdxLabel unsafe.Pointer, pPrior uintptr, regPrior int32) (r int32)

//go:linkname _sqlite3RenameTokenRemap goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3RenameTokenRemap
func _sqlite3RenameTokenRemap(tls *libc.TLS, pParse uintptr, pTo uintptr, pFrom uintptr)

//go:linkname _sqlite3ReadSchema goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3ReadSchema
func _sqlite3ReadSchema(tls *libc.TLS, pParse uintptr) (r int32)

//go:linkname _sqlite3HasExplicitNulls goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3HasExplicitNulls
func _sqlite3HasExplicitNulls(tls *libc.TLS, pParse uintptr, pList uintptr) (r int32)

//go:linkname _sqlite3SrcListLookup goforj.dev/sqlite/internal/engine/sqlpart4._sqlite3SrcListLookup
func _sqlite3SrcListLookup(tls *libc.TLS, pParse uintptr, pSrc uintptr) (r uintptr)

//go:linkname _sqlite3FixInit goforj.dev/sqlite/internal/engine/sqlpart4._sqlite3FixInit
func _sqlite3FixInit(tls *libc.TLS, pFix uintptr, pParse uintptr, iDb int32, zType uintptr, pName uintptr)

//go:linkname _sqlite3FixSrcList goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3FixSrcList
func _sqlite3FixSrcList(tls *libc.TLS, pFix uintptr, pList uintptr) (r int32)

//go:linkname _sqlite3LocateTableItem goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3LocateTableItem
func _sqlite3LocateTableItem(tls *libc.TLS, pParse uintptr, flags Tu32, p uintptr) (r uintptr)

//go:linkname _sqlite3CheckObjectName goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3CheckObjectName
func _sqlite3CheckObjectName(tls *libc.TLS, pParse uintptr, zName uintptr, zType uintptr, zTblName uintptr) (r int32)

//go:linkname _sqlite3FindIndex goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3FindIndex
func _sqlite3FindIndex(tls *libc.TLS, db uintptr, zName uintptr, zDb uintptr) (r uintptr)

//go:linkname _sqlite3CodeVerifySchema goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3CodeVerifySchema
func _sqlite3CodeVerifySchema(tls *libc.TLS, pParse uintptr, iDb int32)

//go:linkname _sqlite3ForceNotReadOnly goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3ForceNotReadOnly
func _sqlite3ForceNotReadOnly(tls *libc.TLS, pParse uintptr)

//go:linkname _sqlite3ExprSkipCollate goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3ExprSkipCollate
func _sqlite3ExprSkipCollate(tls *libc.TLS, pExpr uintptr) (r uintptr)

//go:linkname _sqlite3DefaultRowEst goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3DefaultRowEst
func _sqlite3DefaultRowEst(tls *libc.TLS, pIdx uintptr)

//go:linkname _estimateIndexWidth goforj.dev/sqlite/internal/engine/sqlpart2._estimateIndexWidth
func _estimateIndexWidth(tls *libc.TLS, pIdx uintptr)

//go:linkname _sqlite3HashInsert goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3HashInsert
func _sqlite3HashInsert(tls *libc.TLS, pH uintptr, pKey uintptr, data uintptr) (r uintptr)

//go:linkname _sqlite3OomFault goforj.dev/sqlite/internal/engine/sqlbase._sqlite3OomFault
func _sqlite3OomFault(tls *libc.TLS, db uintptr) (r uintptr)

//go:linkname _sqlite3RefillIndex goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3RefillIndex
func _sqlite3RefillIndex(tls *libc.TLS, pParse uintptr, pIndex uintptr, memRootPage int32)

//go:linkname _sqlite3ChangeCookie goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3ChangeCookie
func _sqlite3ChangeCookie(tls *libc.TLS, pParse uintptr, iDb int32)

//go:linkname _sqlite3VdbeAddParseSchemaOp goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3VdbeAddParseSchemaOp
func _sqlite3VdbeAddParseSchemaOp(tls *libc.TLS, p uintptr, iDb int32, zWhere uintptr, p5 Tu16)

//go:linkname _sqlite3FreeIndex goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3FreeIndex
func _sqlite3FreeIndex(tls *libc.TLS, db unsafe.Pointer, p uintptr)

//go:linkname _sqlite3SrcListDelete goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3SrcListDelete
func _sqlite3SrcListDelete(tls *libc.TLS, db unsafe.Pointer, pList uintptr)

//go:linkname _sqlite3PendingByte goforj.dev/sqlite/internal/engine/sqlbase._sqlite3PendingByte
var _sqlite3PendingByte int32

//go:linkname _sqlite3PagerGet goforj.dev/sqlite/internal/engine/sqlbase._sqlite3PagerGet
func _sqlite3PagerGet(tls *libc.TLS, pPager uintptr, pgno TPgno, ppPage uintptr, flags int32) (r int32)

//go:linkname _sqlite3PagerUnrefNotNull goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3PagerUnrefNotNull
func _sqlite3PagerUnrefNotNull(tls *libc.TLS, pPg uintptr)

//go:linkname _sqlite3ResolveExprNames goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3ResolveExprNames
func _sqlite3ResolveExprNames(tls *libc.TLS, pNC uintptr, pExpr uintptr) (r int32)

//go:linkname _sqlite3WhereBegin goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3WhereBegin
func _sqlite3WhereBegin(tls *libc.TLS, pParse uintptr, pTabList uintptr, pWhere uintptr, pOrderBy uintptr, pResultSet uintptr, pSelect uintptr, wctrlFlags Tu16, iAuxArg int32) (r uintptr)

//go:linkname _sqlite3WhereEnd goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3WhereEnd
func _sqlite3WhereEnd(tls *libc.TLS, pWInfo uintptr)

//go:linkname _sqlite3VdbeJumpHereOrPopInst goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3VdbeJumpHereOrPopInst
func _sqlite3VdbeJumpHereOrPopInst(tls *libc.TLS, p uintptr, addr int32)

//go:linkname _fts5IndexPrepareStmt goforj.dev/sqlite/internal/engine/sqlpart9._fts5IndexPrepareStmt
func _fts5IndexPrepareStmt(tls *libc.TLS, p uintptr, ppStmt unsafe.Pointer, zSql uintptr) (r int32)

//go:linkname Xsqlite3_column_value goforj.dev/sqlite/internal/engine/sqlpart5.Xsqlite3_column_value
func Xsqlite3_column_value(tls *libc.TLS, pStmt uintptr, i int32) (r uintptr)

//go:linkname _sqlite3Realloc goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Realloc
func _sqlite3Realloc(tls *libc.TLS, pOld uintptr, nBytes Tu64) (r uintptr)

//go:linkname _sqlite3BtreeIsReadonly goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3BtreeIsReadonly
func _sqlite3BtreeIsReadonly(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _sqlite3StdTypeLen goforj.dev/sqlite/internal/engine/sqlbase._sqlite3StdTypeLen
var _sqlite3StdTypeLen [6]uint8

//go:linkname _sqlite3StdType goforj.dev/sqlite/internal/engine/sqlbase._sqlite3StdType
var _sqlite3StdType [6]uintptr

//go:linkname _sqlite3StdTypeAffinity goforj.dev/sqlite/internal/engine/sqlbase._sqlite3StdTypeAffinity
var _sqlite3StdTypeAffinity [6]int8

//go:linkname _sqlite3ColumnIndex goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3ColumnIndex
func _sqlite3ColumnIndex(tls *libc.TLS, pTab uintptr, zCol uintptr) (r int32)

//go:linkname _sqlite3DbRealloc goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbRealloc
func _sqlite3DbRealloc(tls *libc.TLS, db uintptr, p uintptr, n Tu64) (r uintptr)

//go:linkname _sqlite3StrIHash goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3StrIHash
func _sqlite3StrIHash(tls *libc.TLS, z uintptr) (r Tu8)

//go:linkname _sqlite3AffinityType goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3AffinityType
func _sqlite3AffinityType(tls *libc.TLS, zIn uintptr, pCol uintptr) (r int8)

//go:linkname _sqlite3ColumnSetExpr goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3ColumnSetExpr
func _sqlite3ColumnSetExpr(tls *libc.TLS, pParse uintptr, pTab uintptr, pCol uintptr, pExpr uintptr)

//go:linkname _sqlite3LocateTable goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3LocateTable
func _sqlite3LocateTable(tls *libc.TLS, pParse uintptr, flags Tu32, zName uintptr, zDbase uintptr) (r uintptr)

//go:linkname _sqlite3ReadOnlyShadowTables goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3ReadOnlyShadowTables
func _sqlite3ReadOnlyShadowTables(tls *libc.TLS, db uintptr) (r int32)

//go:linkname _sqlite3HashFind goforj.dev/sqlite/internal/engine/sqlbase._sqlite3HashFind
func _sqlite3HashFind(tls *libc.TLS, pH unsafe.Pointer, pKey uintptr) (r uintptr)

//go:linkname _sqlite3IdListDelete goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3IdListDelete
func _sqlite3IdListDelete(tls *libc.TLS, db unsafe.Pointer, pList uintptr)

//go:linkname _sqlite3DeleteTrigger goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3DeleteTrigger
func _sqlite3DeleteTrigger(tls *libc.TLS, db unsafe.Pointer, pTrigger uintptr)

//go:linkname _aCode goforj.dev/sqlite/internal/engine/sqlbase._aCode
var _aCode [4]Tu8

//go:linkname _nullRow goforj.dev/sqlite/internal/engine/sqlbase._nullRow
var _nullRow [6]int8

//go:linkname _sqlite3WalkSelect goforj.dev/sqlite/internal/engine/sqlpart4._sqlite3WalkSelect
func _sqlite3WalkSelect(tls *libc.TLS, pWalker uintptr, p uintptr) (r int32)

//go:linkname _sqlite3EndTable goforj.dev/sqlite/internal/engine/sqlpart1._sqlite3EndTable
func _sqlite3EndTable(tls *libc.TLS, pParse uintptr, pCons uintptr, pEnd uintptr, tabOpts Tu32, pSelect uintptr)

//go:linkname _sqlite3RenameExprlistUnmap goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3RenameExprlistUnmap
func _sqlite3RenameExprlistUnmap(tls *libc.TLS, pParse uintptr, pEList uintptr)

//go:linkname _fkChildIsModified goforj.dev/sqlite/internal/engine/sqlpart6._fkChildIsModified
func _fkChildIsModified(tls *libc.TLS, pTab uintptr, p uintptr, aChange uintptr, bChngRowid int32) (r int32)

//go:linkname _sqlite3AuthReadCol goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3AuthReadCol
func _sqlite3AuthReadCol(tls *libc.TLS, pParse uintptr, zTab uintptr, zCol uintptr, iDb int32) (r int32)

//go:linkname _sqlite3FindCollSeq goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3FindCollSeq
func _sqlite3FindCollSeq(tls *libc.TLS, db uintptr, enc Tu8, zName uintptr, create int32) (r uintptr)

//go:linkname _sqlite3ValueNew goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3ValueNew
func _sqlite3ValueNew(tls *libc.TLS, db uintptr) (r uintptr)

//go:linkname Xsqlite3_vtab_config goforj.dev/sqlite/internal/engine/sqlpart10.Xsqlite3_vtab_config
func Xsqlite3_vtab_config(tls *libc.TLS, db uintptr, op int32, va uintptr) (r int32)

//go:linkname Xsqlite3_declare_vtab goforj.dev/sqlite/internal/engine/sqlpart10.Xsqlite3_declare_vtab
func Xsqlite3_declare_vtab(tls *libc.TLS, db uintptr, zCreateTable uintptr) (r int32)

//go:linkname _zDbstatSchema goforj.dev/sqlite/internal/engine/sqlbase._zDbstatSchema
var _zDbstatSchema [258]int8

//go:linkname Xsqlite3_str_finish goforj.dev/sqlite/internal/engine/sqlpart10.Xsqlite3_str_finish
func Xsqlite3_str_finish(tls *libc.TLS, p uintptr) (r uintptr)

//go:linkname _sqlite3_prepare_v2__ccgo_gp goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3_prepare_v2__ccgo_gp
func _sqlite3_prepare_v2__ccgo_gp(tls *libc.TLS, db uintptr, zSql uintptr, nBytes int32, ppStmt unsafe.Pointer, pzTail unsafe.Pointer) (r int32)

//go:linkname _statNext goforj.dev/sqlite/internal/engine/sqlpart11._statNext
func _statNext(tls *libc.TLS, pCursor uintptr) (r int32)

//go:linkname _lenOne goforj.dev/sqlite/internal/engine/sqlbase._lenOne
var _lenOne [1]uint32

//go:linkname _azOne goforj.dev/sqlite/internal/engine/sqlbase._azOne
var _azOne [1]uintptr

//go:linkname _aSyscall goforj.dev/sqlite/internal/engine/sqlbase._aSyscall
var _aSyscall [60]Twin_syscall

//go:linkname callbackXsqlite3_free goforj.dev/sqlite/internal/engine/sqlbase.callbackXsqlite3_free
func callbackXsqlite3_free() func(tls *libc.TLS, p uintptr)

//go:linkname callback_sqlite3ExprWalkNoop goforj.dev/sqlite/internal/engine/sqlpart4.callback_sqlite3ExprWalkNoop
func callback_sqlite3ExprWalkNoop() func(tls *libc.TLS, NotUsed uintptr, NotUsed2 uintptr) (r int32)

//go:linkname callback_sqlite3SelectWalkNoop goforj.dev/sqlite/internal/engine/sqlpart5.callback_sqlite3SelectWalkNoop
func callback_sqlite3SelectWalkNoop() func(tls *libc.TLS, NotUsed uintptr, NotUsed2 uintptr) (r int32)

//go:linkname callback_sqlite3RowSetClear goforj.dev/sqlite/internal/engine/sqlpart5.callback_sqlite3RowSetClear
func callback_sqlite3RowSetClear() func(tls *libc.TLS, pArg uintptr)

//go:linkname callback_sqlite3RCStrUnref goforj.dev/sqlite/internal/engine/sqlbase.callback_sqlite3RCStrUnref
func callback_sqlite3RCStrUnref() func(tls *libc.TLS, z uintptr)

const BTREE_BLOBKEY = 2

const BTREE_FILE_FORMAT = 2

const BTREE_INTKEY = 1

const BTREE_TEXT_ENCODING = 5

const COLFLAG_STORED = 64

const COLFLAG_VIRTUAL = 32

const COLNAME_COLUMN = 4

const COLNAME_DATABASE = 2

const COLNAME_DECLTYPE = 1

const COLNAME_NAME = 0

const COLNAME_TABLE = 3

const COLTYPE_CUSTOM = 0

const DBFLAG_SchemaChange = 1

const ENAME_NAME = 0

const EP_Leaf = 8388608

const EXPRDUP_REDUCE = 1

const FTS5_AND = 2

const FTS5_OR = 1

const FTS5_STRING = 9

const FTS5_TERM = 4

const LOOKASIDE_SMALL = 128

const MEM_Int = 4

const MEM_Null = 1

const MEM_Real = 8

const MEM_Str = 2

const NC_IdxExpr = 32

const NC_PartIdx = 2

const NC_UBaseReg = 1024

const OE_Abort = 2

const OE_Cascade = 10

const OE_None = 0

const OE_Restrict = 7

const OPFLAG_APPEND = 8

const OPFLAG_P2ISREG = 16

const OPFLAG_USESEEKRESULT = 16

const OP_Affinity = 97

const OP_Blob = 78

const OP_Cast = 89

const OP_Clear = 146

const OP_Close = 123

const OP_Column = 95

const OP_Copy = 81

const OP_Count = 99

const OP_CreateBtree = 148

const OP_Eq = 54

const OP_Expire = 167

const OP_Explain = 189

const OP_FilterAdd = 184

const OP_FkCheck = 84

const OP_FkCounter = 159

const OP_FkIfZero = 50

const OP_Found = 28

const OP_Goto = 9

const OP_IdxInsert = 139

const OP_IdxRowid = 143

const OP_If = 16

const OP_IfNot = 17

const OP_InitCoroutine = 11

const OP_Insert = 129

const OP_Integer = 72

const OP_IsNull = 51

const OP_LoadAnalysis = 151

const OP_MakeRecord = 98

const OP_MustBeInt = 13

const OP_Ne = 53

const OP_NewRowid = 128

const OP_Next = 39

const OP_Noop = 188

const OP_NotExists = 30

const OP_NotFound = 27

const OP_NotNull = 52

const OP_Null = 76

const OP_Once = 15

const OP_OpenAutoindex = 117

const OP_OpenRead = 113

const OP_OpenWrite = 114

const OP_Program = 49

const OP_ReadCookie = 100

const OP_RealAffinity = 88

const OP_ResultRow = 85

const OP_Rewind = 35

const OP_SCopy = 82

const OP_SeekGT = 24

const OP_Sequence = 127

const OP_SetCookie = 101

const OP_String8 = 118

const OP_VBegin = 171

const OP_Vacuum = 5

const OP_Yield = 12

const P5_ConstraintFK = 4

const PARSE_MODE_NORMAL = 0

const SCHEMA_ROOT = 1

const SF_Correlated = 536870912

const SF_View = 2097152

const SQLITE_AFF_BLOB = 65

const SQLITE_AFF_INTEGER = 68

const SQLITE_AFF_NUMERIC = 67

const SQLITE_AFF_REAL = 69

const SQLITE_AFF_TEXT = 66

const SQLITE_ANALYZE = 28

const SQLITE_BLOB = 4

const SQLITE_COPY = 0

const SQLITE_CORRUPT = 11

const SQLITE_CREATE_INDEX = 1

const SQLITE_CREATE_TEMP_INDEX = 3

const SQLITE_CREATE_TEMP_TRIGGER = 5

const SQLITE_CREATE_TRIGGER = 7

const SQLITE_ERROR = 1

const SQLITE_FLOAT = 2

const SQLITE_IDXTYPE_PRIMARYKEY = 2

const SQLITE_INDEX_CONSTRAINT_FUNCTION = 150

const SQLITE_INSERT = 18

const SQLITE_INTEGER = 1

const SQLITE_JUMPIFNULL = 16

const SQLITE_MAX_FILE_FORMAT = 4

const SQLITE_MAX_LENGTH = 1000000000

const SQLITE_MISUSE = 21

const SQLITE_MUTEX_STATIC_MAIN = 2

const SQLITE_MUTEX_STATIC_VFS1 = 11

const SQLITE_NOMEM = 7

const SQLITE_NOTNULL = 144

const SQLITE_NULLEQ = 128

const SQLITE_OK = 0

const SQLITE_PRINTF_INTERNAL = 1

const SQLITE_PRINTF_SQLFUNC = 2

const SQLITE_RANGE = 25

const SQLITE_SO_ASC = 0

const SQLITE_STAT4_SAMPLES = 24

const SQLITE_STMTSTATUS_AUTOINDEX = 3

const SQLITE_TEXT = 3

const SQLITE_TOOBIG = 18

const SQLITE_UTF16BE = 3

const SQLITE_UTF16LE = 2

const SQLITE_UTF8 = 1

const SQLITE_UTF8_ZT = 16

const SQLITE_VTAB_DIRECTONLY = 3

const SQLITE_XFER = 1

const STAT_GET_NDLT = 4

const STAT_GET_NEQ = 2

const STAT_GET_NLT = 3

const STAT_GET_ROWID = 1

const STAT_GET_STAT1 = 0

const TABTYP_NORM = 0

const TABTYP_VIEW = 2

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

type TBitmask = uint64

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

const TF_HasNotNull = 2048

const TF_HasPrimaryKey = 4

const TF_Imposter = 131072

const TF_NoVisibleRowid = 512

const TF_Readonly = 1

type TFileChunk = struct {
	FpNext  uintptr
	FzChunk [8]Tu8
}

type TFts5Auxdata = struct {
	FpAux    uintptr
	FpPtr    uintptr
	FxDelete uintptr
	FpNext   uintptr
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

type TFts5ExprPhrase = struct {
	FpNode   uintptr
	Fposlist TFts5Buffer
	FnTerm   int32
}

type TFts5Hash = struct {
	FeDetail int32
	FpnByte  uintptr
	FnEntry  int32
	FnSlot   int32
	FpScan   uintptr
	FaSlot   uintptr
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

type TGeoOverlap = struct {
	FaEvent   uintptr
	FaSegment uintptr
	FnEvent   int32
	FnSegment int32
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

const TK_BEFORE = 33

const TK_COLLATE = 114

const TK_COLUMN = 168

const TK_DELETE = 129

const TK_DOT = 142

const TK_EQ = 54

const TK_ID = 60

const TK_IS = 45

const TK_NE = 53

const TK_NOT = 19

const TK_NULL = 122

const TK_RAISE = 72

const TK_REGISTER = 176

const TK_SELECT = 139

const TK_STRING = 118

const TK_UPDATE = 130

const TK_UPLUS = 173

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

type TPgno = uint32

type TPragmaVtab = struct {
	Fbase    Tsqlite3_vtab
	Fdb      uintptr
	FpName   uintptr
	FnHidden Tu8
	FiHidden Tu8
}

type TPrintfArguments = struct {
	FnArg  int32
	FnUsed int32
	FapArg uintptr
}

const TRIGGER_AFTER = 2

const TRIGGER_BEFORE = 1

type TRenameToken = struct {
	Fp     uintptr
	Ft     TToken
	FpNext uintptr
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

type TVdbeOp = struct {
	Fopcode Tu8
	Fp4type int8
	Fp5     Tu16
	Fp1     int32
	Fp2     int32
	Fp3     int32
	Fp4     Tp4union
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

type Tbft = uint32

type TcompareInfo = struct {
	FmatchAll Tu8
	FmatchOne Tu8
	FmatchSet Tu8
	FnoCase   Tu8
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

const WHERE_PARTIALIDX = 131072

const WRC_Continue = 0

func Xsqlite3_bind_blob(tls *libc.TLS, pStmt uintptr, i int32, zData uintptr, nData int32, __ccgo_fp_xDel uintptr) (r int32) {
	return _bindText(tls, pStmt, i, zData, int64(nData), __ccgo_fp_xDel, uint8(0))
}

func Xsqlite3_bind_text(tls *libc.TLS, pStmt uintptr, i int32, zData uintptr, nData int32, __ccgo_fp_xDel uintptr) (r int32) {
	return _bindText(tls, pStmt, i, zData, int64(nData), __ccgo_fp_xDel, uint8(SQLITE_UTF8))
}

func Xsqlite3_busy_handler(tls *libc.TLS, db uintptr, __ccgo_fp_xBusy uintptr, pArg uintptr) (r int32) {
	Xsqlite3_mutex_enter(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	(*Tsqlite3)(unsafe.Pointer(db)).FbusyHandler.FxBusyHandler = __ccgo_fp_xBusy
	(*Tsqlite3)(unsafe.Pointer(db)).FbusyHandler.FpBusyArg = pArg
	(*Tsqlite3)(unsafe.Pointer(db)).FbusyHandler.FnBusy = 0
	(*Tsqlite3)(unsafe.Pointer(db)).FbusyTimeout = 0
	Xsqlite3_mutex_leave(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	return SQLITE_OK
}

func Xsqlite3_busy_timeout(tls *libc.TLS, db uintptr, ms int32) (r int32) {
	Xsqlite3_mutex_enter(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	if ms > 0 {
		Xsqlite3_busy_handler(tls, db, __ccgo_fp(_sqliteDefaultBusyCallback), db)
		(*Tsqlite3)(unsafe.Pointer(db)).FbusyTimeout = ms
	} else {
		Xsqlite3_busy_handler(tls, db, uintptr(0), uintptr(0))
	}
	Xsqlite3_mutex_leave(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	return SQLITE_OK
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

func Xsqlite3_sleep(tls *libc.TLS, ms int32) (r int32) {
	var pVfs uintptr
	var rc, v1 int32
	pVfs = Xsqlite3_vfs_find(tls, uintptr(0))
	if pVfs == 0 {
		return 0
	}
	if ms < 0 {
		v1 = 0
	} else {
		v1 = int32(1000) * ms
	}
	rc = _sqlite3OsSleep(tls, pVfs, v1) / 1000
	return rc
}

func Xsqlite3_str_appendf(tls *libc.TLS, p uintptr, zFormat uintptr, va uintptr) {
	var ap Tva_list
	ap = va
	Xsqlite3_str_vappendf(tls, p, zFormat, ap)
}

func Xsqlite3_str_free(tls *libc.TLS, p uintptr) {
	if p != 0 && p != uintptr(unsafe.Pointer(&_sqlite3OomStr)) {
		_sqlite3_str_reset__ccgo_gp(tls, unsafe.Pointer(p))
		Xsqlite3_free(tls, p)
	}
}

func Xsqlite3_strlike(tls *libc.TLS, zPattern uintptr, zStr uintptr, esc uint32) (r int32) {
	if zStr == 0 {
		return libc.BoolInt32(zPattern != 0)
	} else {
		if zPattern == 0 {
			return int32(1)
		} else {
			return _patternCompare(tls, zPattern, zStr, uintptr(unsafe.Pointer(&_likeInfoNorm)), esc)
		}
	}
	return r
}

func Xsqlite3_total_changes(tls *libc.TLS, db uintptr) (r int32) {
	return int32(Xsqlite3_total_changes64(tls, db))
}

func Xsqlite3_total_changes64(tls *libc.TLS, db uintptr) (r Tsqlite3_int64) {
	var iRet Ti64
	Xsqlite3_mutex_enter(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	iRet = (*Tsqlite3)(unsafe.Pointer(db)).FnTotalChange
	Xsqlite3_mutex_leave(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	return iRet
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

func Xsqlite3_value_numeric_type(tls *libc.TLS, pVal uintptr) (r int32) {
	var eType int32
	var pMem, pMutex, v1 uintptr
	eType = Xsqlite3_value_type(tls, pVal)
	if eType == 3 {
		pMem = pVal
		if (*TMem)(unsafe.Pointer(pMem)).Fdb != 0 {
			v1 = (*Tsqlite3)(unsafe.Pointer((*TMem)(unsafe.Pointer(pMem)).Fdb)).Fmutex
		} else {
			v1 = uintptr(0)
		}
		pMutex = v1
		Xsqlite3_mutex_enter(tls, pMutex)
		_applyNumericAffinity(tls, unsafe.Pointer(pMem), 0)
		Xsqlite3_mutex_leave(tls, pMutex)
		eType = Xsqlite3_value_type(tls, pVal)
	}
	return eType
}

func Xsqlite3_value_text(tls *libc.TLS, pVal uintptr) (r uintptr) {
	return _sqlite3ValueText(tls, pVal, uint8(SQLITE_UTF8))
}

func __ccgo_fp(f interface{}) uintptr {
	type iface [2]uintptr
	return (*iface)(unsafe.Pointer(&f))[1]
}

func _callStatGet(tls *libc.TLS, pParse uintptr, regStat int32, iParam int32, regOut int32) {
	_sqlite3VdbeAddOp2(tls, (*TParse)(unsafe.Pointer(pParse)).FpVdbe, int32(OP_Integer), iParam, regStat+1)
	_sqlite3VdbeAddFunctionCall(tls, pParse, 0, regStat, regOut, int32(2), uintptr(unsafe.Pointer(&_statGetFuncdef)), 0)
}

func _ceilingFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr) {
	var x uintptr
	switch Xsqlite3_value_numeric_type(tls, *(*uintptr)(unsafe.Pointer(argv))) {
	case int32(SQLITE_INTEGER):
		Xsqlite3_result_int64(tls, context, Xsqlite3_value_int64(tls, *(*uintptr)(unsafe.Pointer(argv))))
	case int32(SQLITE_FLOAT):
		x = Xsqlite3_user_data(tls, context)
		Xsqlite3_result_double(tls, context, (*(*func(*libc.TLS, float64) float64)(unsafe.Pointer(&struct{ uintptr }{x})))(tls, Xsqlite3_value_double(tls, *(*uintptr)(unsafe.Pointer(argv)))))
	default:
		break
	}
}

func _computeYMD_HMS(tls *libc.TLS, p uintptr) {
	_computeYMD(tls, p)
	_computeHMS(tls, p)
}

func _daysAfterMonday(tls *libc.TLS, pDate unsafe.Pointer) (r int32) {
	return int32((*(*Tsqlite3_int64)(pDate)+int64(43200000))/int64(86400000)) % 7
}

func _daysAfterSunday(tls *libc.TLS, pDate unsafe.Pointer) (r int32) {
	return int32((*(*Tsqlite3_int64)(pDate)+int64(129600000))/int64(86400000)) % 7
}

func _daysOfMonth(tls *libc.TLS, Y int32, M int32) (r int32) {
	if int32(1)<<M&5546 != 0 {
		return int32(31)
	} else {
		if M != 2 {
			return int32(30)
		} else {
			if Y%4 == 0 && (Y%100 != 0 || Y%400 == 0) {
				return int32(29)
			} else {
				return int32(28)
			}
		}
	}
	return r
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

func _dbpageEof(tls *libc.TLS, pCursor uintptr) (r int32) {
	var pCsr uintptr
	pCsr = pCursor
	return libc.BoolInt32((*TDbpageCursor)(unsafe.Pointer(pCsr)).Fpgno > (*TDbpageCursor)(unsafe.Pointer(pCsr)).FmxPgno)
}

func _execSqlF(tls *libc.TLS, db uintptr, pzErrMsg uintptr, zSql uintptr, va uintptr) (r int32) {
	var ap Tva_list
	var rc int32
	var z uintptr
	ap = va
	z = _sqlite3VMPrintf(tls, db, zSql, ap)
	if z == 0 {
		return int32(SQLITE_NOMEM)
	}
	rc = _execSql(tls, db, pzErrMsg, z)
	_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), z)
	return rc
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

func _fts5ApiInst(tls *libc.TLS, pCtx uintptr, iIdx int32, piPhrase uintptr, piCol uintptr, piOff uintptr) (r int32) {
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
		if iIdx < 0 || iIdx >= (*TFts5Cursor)(unsafe.Pointer(pCsr)).FnInstCount {
			rc = int32(SQLITE_RANGE)
		} else {
			*(*int32)(unsafe.Pointer(piPhrase)) = *(*int32)(unsafe.Pointer((*TFts5Cursor)(unsafe.Pointer(pCsr)).FaInst + uintptr(iIdx*3)*4))
			*(*int32)(unsafe.Pointer(piCol)) = *(*int32)(unsafe.Pointer((*TFts5Cursor)(unsafe.Pointer(pCsr)).FaInst + uintptr(iIdx*3+1)*4))
			*(*int32)(unsafe.Pointer(piOff)) = *(*int32)(unsafe.Pointer((*TFts5Cursor)(unsafe.Pointer(pCsr)).FaInst + uintptr(iIdx*3+2)*4))
		}
	}
	return rc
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

func _fts5CreateMethod(tls *libc.TLS, db uintptr, pAux uintptr, argc int32, argv uintptr, ppVtab uintptr, pzErr uintptr) (r int32) {
	return _fts5InitVtab(tls, int32(1), db, pAux, argc, argv, ppVtab, pzErr)
}

func _fts5GetRowidLimit(tls *libc.TLS, pVal uintptr, iDefault Ti64) (r Ti64) {
	var eType int32
	if pVal != 0 {
		eType = Xsqlite3_value_numeric_type(tls, pVal)
		if eType == 1 {
			return Xsqlite3_value_int64(tls, pVal)
		}
	}
	return iDefault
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

func _geopolySortSegmentsByYAndC(tls *libc.TLS, pList uintptr) (r uintptr) {
	var a [50]uintptr
	var i, mx int32
	var p uintptr
	mx = 0
	for pList != 0 {
		p = pList
		pList = (*TGeoSegment)(unsafe.Pointer(pList)).FpNext
		(*TGeoSegment)(unsafe.Pointer(p)).FpNext = uintptr(0)
		i = 0
		for {
			if !(i < mx && a[i] != 0) {
				break
			}
			p = _geopolySegmentMerge(tls, a[i], p)
			a[i] = uintptr(0)
			goto _1
		_1:
			;
			i = i + 1
		}
		a[i] = p
		if i >= mx {
			mx = i + 1
		}
	}
	p = uintptr(0)
	i = 0
	for {
		if !(i < mx) {
			break
		}
		p = _geopolySegmentMerge(tls, a[i], p)
		goto _2
	_2:
		;
		i = i + 1
	}
	return p
}

func _groupConcatFinalize(tls *libc.TLS, context uintptr) {
	var pGCC uintptr
	pGCC = Xsqlite3_aggregate_context(tls, context, 0)
	if pGCC != 0 {
		Xsqlite3_result_str(tls, context, pGCC, int32(SQLITE_XFER))
		Xsqlite3_free(tls, (*TGroupConcatCtx)(unsafe.Pointer(pGCC)).FpnSepLengths)
	}
}

func _groupConcatValue(tls *libc.TLS, context uintptr) {
	var pGCC uintptr
	pGCC = Xsqlite3_aggregate_context(tls, context, 0)
	if pGCC != 0 && (*TGroupConcatCtx)(unsafe.Pointer(pGCC)).FnAccum > 0 {
		Xsqlite3_result_str(tls, context, pGCC, SQLITE_COPY)
	}
}

func _hasColumn(tls *libc.TLS, aiCol uintptr, nCol int32, x int32) (r int32) {
	var v1 int32
	var v2 uintptr
	for {
		v1 = nCol
		nCol = nCol - 1
		if !(v1 > 0) {
			break
		}
		v2 = aiCol
		aiCol += 2
		if x == int32(*(*Ti16)(unsafe.Pointer(v2))) {
			return int32(1)
		}
	}
	return 0
}

func _invokeValueDestructor(tls *libc.TLS, p uintptr, __ccgo_fp_xDel uintptr, pCtx uintptr) (r int32) {
	if __ccgo_fp_xDel == 0 {
	} else {
		if __ccgo_fp_xDel == uintptr(18446744073709551615) {
		} else {
			(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{__ccgo_fp_xDel})))(tls, p)
		}
	}
	Xsqlite3_result_error_toobig(tls, pCtx)
	return int32(SQLITE_TOOBIG)
}

func _juliandayFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var _ TDateTime
	if _isDate(tls, context, argc, argv, bp) == 0 {
		_computeJD(tls, bp)
		Xsqlite3_result_double(tls, context, float64((*(*TDateTime)(unsafe.Pointer(bp))).FiJD)/float64(8.64e+07))
	}
}

func _last_valueValueFunc(tls *libc.TLS, pCtx uintptr) {
	var p uintptr
	p = Xsqlite3_aggregate_context(tls, pCtx, 0)
	if p != 0 && (*TLastValueCtx)(unsafe.Pointer(p)).FpVal != 0 {
		Xsqlite3_result_value(tls, pCtx, (*TLastValueCtx)(unsafe.Pointer(p)).FpVal)
	}
}

func _loadAnalysis(tls *libc.TLS, pParse uintptr, iDb int32) {
	var v uintptr
	v = _sqlite3GetVdbe(tls, pParse)
	if v != 0 {
		_sqlite3VdbeAddOp1(tls, v, int32(OP_LoadAnalysis), iDb)
	}
}

func _math1Func(tls *libc.TLS, context uintptr, argc int32, argv uintptr) {
	var ans, v0 float64
	var type0 int32
	var x uintptr
	type0 = Xsqlite3_value_numeric_type(tls, *(*uintptr)(unsafe.Pointer(argv)))
	if type0 != 1 && type0 != 2 {
		return
	}
	v0 = Xsqlite3_value_double(tls, *(*uintptr)(unsafe.Pointer(argv)))
	x = Xsqlite3_user_data(tls, context)
	ans = (*(*func(*libc.TLS, float64) float64)(unsafe.Pointer(&struct{ uintptr }{x})))(tls, v0)
	Xsqlite3_result_double(tls, context, ans)
}

func _memdbDlOpen(tls *libc.TLS, pVfs uintptr, zPath uintptr) (r uintptr) {
	return (*(*func(*libc.TLS, uintptr, uintptr) uintptr)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_vfs)(unsafe.Pointer((*Tsqlite3_vfs)(unsafe.Pointer(pVfs)).FpAppData)).FxDlOpen})))(tls, (*Tsqlite3_vfs)(unsafe.Pointer(pVfs)).FpAppData, zPath)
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

func _percent_rankStepFunc(tls *libc.TLS, pCtx uintptr, nArg int32, apArg uintptr) {
	var p uintptr
	_ = nArg
	_ = apArg
	p = Xsqlite3_aggregate_context(tls, pCtx, int32(24))
	if p != 0 {
		(*TCallCount)(unsafe.Pointer(p)).FnTotal = (*TCallCount)(unsafe.Pointer(p)).FnTotal + 1
	}
}

func _pragmaVtabEof(tls *libc.TLS, pVtabCursor uintptr) (r int32) {
	var pCsr uintptr
	pCsr = pVtabCursor
	return libc.BoolInt32((*TPragmaVtabCursor)(unsafe.Pointer(pCsr)).FpPragma == 0)
}

func _randomBlob(tls *libc.TLS, context uintptr, argc int32, argv uintptr) {
	var n Tsqlite3_int64
	var p uintptr
	_ = argc
	n = Xsqlite3_value_int64(tls, *(*uintptr)(unsafe.Pointer(argv)))
	if n < 1 {
		n = int64(1)
	}
	p = _contextMalloc(tls, context, n)
	if p != 0 {
		Xsqlite3_randomness(tls, int32(n), p)
		Xsqlite3_result_blob(tls, context, p, int32(n), __ccgo_fp(callbackXsqlite3_free()))
	}
}

func _rbuVfsCurrentTime(tls *libc.TLS, pVfs uintptr, pTimeOut uintptr) (r int32) {
	var pRealVfs uintptr
	pRealVfs = (*Trbu_vfs)(unsafe.Pointer(pVfs)).FpRealVfs
	return (*(*func(*libc.TLS, uintptr, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_vfs)(unsafe.Pointer(pRealVfs)).FxCurrentTime})))(tls, pRealVfs, pTimeOut)
}

func _rbuVfsDeviceCharacteristics(tls *libc.TLS, pFile uintptr) (r int32) {
	var p uintptr
	p = pFile
	return (*(*func(*libc.TLS, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_io_methods)(unsafe.Pointer((*Tsqlite3_file)(unsafe.Pointer((*Trbu_file)(unsafe.Pointer(p)).FpReal)).FpMethods)).FxDeviceCharacteristics})))(tls, (*Trbu_file)(unsafe.Pointer(p)).FpReal)
}

func _rbuVfsDlSym(tls *libc.TLS, pVfs uintptr, pArg uintptr, zSym uintptr) (r uintptr) {
	var pRealVfs uintptr
	pRealVfs = (*Trbu_vfs)(unsafe.Pointer(pVfs)).FpRealVfs
	return (*(*func(*libc.TLS, uintptr, uintptr, uintptr) uintptr)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_vfs)(unsafe.Pointer(pRealVfs)).FxDlSym})))(tls, pRealVfs, pArg, zSym)
}

func _rbuVfsShmBarrier(tls *libc.TLS, pFile uintptr) {
	var p uintptr
	p = pFile
	(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_io_methods)(unsafe.Pointer((*Tsqlite3_file)(unsafe.Pointer((*Trbu_file)(unsafe.Pointer(p)).FpReal)).FpMethods)).FxShmBarrier})))(tls, (*Trbu_file)(unsafe.Pointer(p)).FpReal)
}

func _row_numberValueFunc(tls *libc.TLS, pCtx uintptr) {
	var p uintptr
	var v1 int64
	p = Xsqlite3_aggregate_context(tls, pCtx, int32(8))
	if p != 0 {
		v1 = *(*Ti64)(unsafe.Pointer(p))
	} else {
		v1 = 0
	}
	Xsqlite3_result_int64(tls, pCtx, v1)
}

func _rtreeBeginTransaction(tls *libc.TLS, pVtab uintptr) (r int32) {
	var pRtree uintptr
	pRtree = pVtab
	(*TRtree)(unsafe.Pointer(pRtree)).FinWrTrans = uint8(1)
	return SQLITE_OK
}

func _sampleIsBetter(tls *libc.TLS, pAccum uintptr, pNew uintptr, pOld uintptr) (r int32) {
	var nEqNew, nEqOld TtRowcnt
	nEqNew = *(*TtRowcnt)(unsafe.Pointer((*TStatSample)(unsafe.Pointer(pNew)).FanEq + uintptr((*TStatSample)(unsafe.Pointer(pNew)).FiCol)*8))
	nEqOld = *(*TtRowcnt)(unsafe.Pointer((*TStatSample)(unsafe.Pointer(pOld)).FanEq + uintptr((*TStatSample)(unsafe.Pointer(pOld)).FiCol)*8))
	if nEqNew > nEqOld {
		return int32(1)
	}
	if nEqNew == nEqOld {
		if (*TStatSample)(unsafe.Pointer(pNew)).FiCol < (*TStatSample)(unsafe.Pointer(pOld)).FiCol {
			return int32(1)
		}
		return libc.BoolInt32((*TStatSample)(unsafe.Pointer(pNew)).FiCol == (*TStatSample)(unsafe.Pointer(pOld)).FiCol && _sampleIsBetterPost(tls, pAccum, pNew, pOld) != 0)
	}
	return 0
}

func _sampleIsBetterPost(tls *libc.TLS, pAccum uintptr, pNew uintptr, pOld uintptr) (r int32) {
	var i, nCol int32
	nCol = (*TStatAccum)(unsafe.Pointer(pAccum)).FnCol
	i = (*TStatSample)(unsafe.Pointer(pNew)).FiCol + 1
	for {
		if !(i < nCol) {
			break
		}
		if *(*TtRowcnt)(unsafe.Pointer((*TStatSample)(unsafe.Pointer(pNew)).FanEq + uintptr(i)*8)) > *(*TtRowcnt)(unsafe.Pointer((*TStatSample)(unsafe.Pointer(pOld)).FanEq + uintptr(i)*8)) {
			return int32(1)
		}
		if *(*TtRowcnt)(unsafe.Pointer((*TStatSample)(unsafe.Pointer(pNew)).FanEq + uintptr(i)*8)) < *(*TtRowcnt)(unsafe.Pointer((*TStatSample)(unsafe.Pointer(pOld)).FanEq + uintptr(i)*8)) {
			return 0
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	if (*TStatSample)(unsafe.Pointer(pNew)).FiHash > (*TStatSample)(unsafe.Pointer(pOld)).FiHash {
		return int32(1)
	}
	return 0
}

func _signFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr) {
	var type0, v1, v2 int32
	var x float64
	_ = argc
	type0 = Xsqlite3_value_numeric_type(tls, *(*uintptr)(unsafe.Pointer(argv)))
	if type0 != 1 && type0 != 2 {
		return
	}
	x = Xsqlite3_value_double(tls, *(*uintptr)(unsafe.Pointer(argv)))
	if x < float64(0) {
		v1 = -int32(1)
	} else {
		if x > float64(0) {
			v2 = int32(1)
		} else {
			v2 = 0
		}
		v1 = v2
	}
	Xsqlite3_result_int(tls, context, v1)
}

func _sqlite3BtreeCursorUnpin(tls *libc.TLS, pCur uintptr) {
	var v1 uintptr
	v1 = pCur + 1
	*(*Tu8)(unsafe.Pointer(v1)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v1))) & int32(-65))
}

func _sqlite3CodeChangeCount(tls *libc.TLS, v uintptr, regCounter int32, zColName uintptr) {
	_sqlite3VdbeAddOp0(tls, v, int32(OP_FkCheck))
	_sqlite3VdbeAddOp2(tls, v, int32(OP_ResultRow), regCounter, int32(1))
	_sqlite3VdbeSetNumCols(tls, v, int32(1))
	_sqlite3VdbeSetColName(tls, v, 0, COLNAME_NAME, zColName, uintptr(0))
}

func _sqlite3DbFree__ccgo_gp(tls *libc.TLS, db unsafe.Pointer, p uintptr) {
	if p != 0 {
		_sqlite3DbFreeNN(tls, db, p)
	}
}

func _sqlite3ExprAddCollateString(tls *libc.TLS, pParse uintptr, pExpr uintptr, zC uintptr) (r uintptr) {
	var s TToken
	_sqlite3TokenInit(tls, unsafe.Pointer(&s), zC)
	return _sqlite3ExprAddCollateToken(tls, pParse, pExpr, unsafe.Pointer(&s), 0)
}

func _sqlite3FindDb(tls *libc.TLS, db uintptr, pName unsafe.Pointer) (r int32) {
	var i int32
	var zName uintptr
	zName = _sqlite3NameFromToken(tls, db, pName)
	i = _sqlite3FindDbName(tls, db, zName)
	_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), zName)
	return i
}

func _sqlite3FkActions(tls *libc.TLS, pParse uintptr, pTab uintptr, pChanges uintptr, regOld int32, aChange uintptr, bChngRowid int32) {
	var pAct, pFKey uintptr
	if (*Tsqlite3)(unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb)).Fflags&16384 != 0 {
		pFKey = _sqlite3FkReferences(tls, pTab)
		for {
			if !(pFKey != 0) {
				break
			}
			if aChange == 0 || _fkParentIsModified(tls, pTab, pFKey, aChange, bChngRowid) != 0 {
				pAct = _fkActionTrigger(tls, pParse, pTab, pFKey, pChanges)
				if pAct != 0 {
					_sqlite3CodeRowTriggerDirect(tls, pParse, pAct, pTab, regOld, int32(OE_Abort), 0)
				}
			}
			goto _1
		_1:
			;
			pFKey = (*TFKey)(unsafe.Pointer(pFKey)).FpNextTo
		}
	}
}

func _sqlite3Fts5GetVarint(tls *libc.TLS, p unsafe.Pointer, v unsafe.Pointer) (r Tu8) {
	var a, b, s Tu32
	a = uint32(*(*uint8)(p))
	if !(a&uint32(128) != 0) {
		*(*Tu64)(v) = uint64(a)
		return uint8(1)
	}
	p = unsafe.Add(p, 1)
	b = uint32(*(*uint8)(p))
	if !(b&uint32(128) != 0) {
		a = a & 127
		a = a << 7
		a = a | b
		*(*Tu64)(v) = uint64(a)
		return uint8(2)
	}
	p = unsafe.Add(p, 1)
	a = a << 14
	a = a | uint32(*(*uint8)(p))
	if !(a&uint32(128) != 0) {
		a = a & 2080895
		b = b & 127
		b = b << 7
		a = a | b
		*(*Tu64)(v) = uint64(a)
		return uint8(3)
	}
	a = a & 2080895
	p = unsafe.Add(p, 1)
	b = b << 14
	b = b | uint32(*(*uint8)(p))
	if !(b&uint32(128) != 0) {
		b = b & 2080895
		a = a << 7
		a = a | b
		*(*Tu64)(v) = uint64(a)
		return uint8(4)
	}
	b = b & 2080895
	s = a
	p = unsafe.Add(p, 1)
	a = a << 14
	a = a | uint32(*(*uint8)(p))
	if !(a&uint32(128) != 0) {
		b = b << 7
		a = a | b
		s = s >> 18
		*(*Tu64)(v) = uint64(s)<<32 | uint64(a)
		return uint8(5)
	}
	s = s << 7
	s = s | b
	p = unsafe.Add(p, 1)
	b = b << 14
	b = b | uint32(*(*uint8)(p))
	if !(b&uint32(128) != 0) {
		a = a & 2080895
		a = a << 7
		a = a | b
		s = s >> 18
		*(*Tu64)(v) = uint64(s)<<32 | uint64(a)
		return uint8(6)
	}
	p = unsafe.Add(p, 1)
	a = a << 14
	a = a | uint32(*(*uint8)(p))
	if !(a&uint32(128) != 0) {
		a = a & 4028612735
		b = b & 2080895
		b = b << 7
		a = a | b
		s = s >> 11
		*(*Tu64)(v) = uint64(s)<<32 | uint64(a)
		return uint8(7)
	}
	a = a & 2080895
	p = unsafe.Add(p, 1)
	b = b << 14
	b = b | uint32(*(*uint8)(p))
	if !(b&uint32(128) != 0) {
		b = b & 4028612735
		a = a << 7
		a = a | b
		s = s >> 4
		*(*Tu64)(v) = uint64(s)<<32 | uint64(a)
		return uint8(8)
	}
	p = unsafe.Add(p, 1)
	a = a << 15
	a = a | uint32(*(*uint8)(p))
	b = b & 2080895
	b = b << 8
	a = a | b
	s = s << 4
	b = uint32(*(*uint8)(unsafe.Add(p, int(-4))))
	b = b & 127
	b = b >> 3
	s = s | b
	*(*Tu64)(v) = uint64(s)<<32 | uint64(a)
	return uint8(9)
}

func _sqlite3Fts5HashScanNext(tls *libc.TLS, p uintptr) {
	(*TFts5Hash)(unsafe.Pointer(p)).FpScan = (*TFts5HashEntry)(unsafe.Pointer((*TFts5Hash)(unsafe.Pointer(p)).FpScan)).FpScanNext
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

func _sqlite3NoopDestructor(tls *libc.TLS, p uintptr) {
	_ = p
}

func _sqlite3OsAccess(tls *libc.TLS, pVfs uintptr, zPath uintptr, flags int32, pResOut uintptr) (r int32) {
	return (*(*func(*libc.TLS, uintptr, uintptr, int32, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_vfs)(unsafe.Pointer(pVfs)).FxAccess})))(tls, pVfs, zPath, flags, pResOut)
}

func _sqlite3OsSleep(tls *libc.TLS, pVfs uintptr, nMicro int32) (r int32) {
	return (*(*func(*libc.TLS, uintptr, int32) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_vfs)(unsafe.Pointer(pVfs)).FxSleep})))(tls, pVfs, nMicro)
}

func _sqlite3OsUnlock(tls *libc.TLS, id uintptr, lockType int32) (r int32) {
	return (*(*func(*libc.TLS, uintptr, int32) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_io_methods)(unsafe.Pointer((*Tsqlite3_file)(unsafe.Pointer(id)).FpMethods)).FxUnlock})))(tls, id, lockType)
}

func _sqlite3PagerGetData(tls *libc.TLS, pPg uintptr) (r uintptr) {
	return (*TDbPage)(unsafe.Pointer(pPg)).FpData
}

func _sqlite3PagerIsMemdb(tls *libc.TLS, pPager uintptr) (r int32) {
	return libc.BoolInt32((*TPager)(unsafe.Pointer(pPager)).FtempFile != 0 || (*TPager)(unsafe.Pointer(pPager)).FmemVfs != 0)
}

func _sqlite3PagerUnref(tls *libc.TLS, pPg uintptr) {
	if pPg != 0 {
		_sqlite3PagerUnrefNotNull(tls, pPg)
	}
}

func _sqlite3SkipAccumulatorLoad(tls *libc.TLS, context uintptr) {
	(*Tsqlite3_context)(unsafe.Pointer(context)).FisError = -int32(1)
	(*Tsqlite3_context)(unsafe.Pointer(context)).FskipFlag = uint8(1)
}

func _sqlite3TouchRegister(tls *libc.TLS, pParse uintptr, iReg int32) {
	if (*TParse)(unsafe.Pointer(pParse)).FnMem < iReg {
		(*TParse)(unsafe.Pointer(pParse)).FnMem = iReg
	}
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

func _sqlite3VdbeChangeOpcode(tls *libc.TLS, p uintptr, addr int32, iNewOpcode Tu8) {
	(*TVdbeOp)(unsafe.Pointer(_sqlite3VdbeGetOp(tls, p, addr))).Fopcode = iNewOpcode
}

func _sqlite3VdbeChangeP2(tls *libc.TLS, p uintptr, addr int32, val int32) {
	(*TVdbeOp)(unsafe.Pointer(_sqlite3VdbeGetOp(tls, p, addr))).Fp2 = val
}

func _sqlite3VdbeChangeP3(tls *libc.TLS, p uintptr, addr int32, val int32) {
	(*TVdbeOp)(unsafe.Pointer(_sqlite3VdbeGetOp(tls, p, addr))).Fp3 = val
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

func _sqlite3WhereGetMask(tls *libc.TLS, pMaskSet uintptr, iCursor int32) (r TBitmask) {
	var i int32
	if *(*int32)(unsafe.Pointer(pMaskSet + 8)) == iCursor {
		return uint64(1)
	}
	i = int32(1)
	for {
		if !(i < (*TWhereMaskSet)(unsafe.Pointer(pMaskSet)).Fn) {
			break
		}
		if *(*int32)(unsafe.Pointer(pMaskSet + 8 + uintptr(i)*4)) == iCursor {
			return uint64(1) << i
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	return uint64(0)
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

func _statClose(tls *libc.TLS, pCursor uintptr) (r int32) {
	var pCsr uintptr
	pCsr = pCursor
	_statResetCsr(tls, pCsr)
	Xsqlite3_finalize(tls, (*TStatCursor)(unsafe.Pointer(pCsr)).FpStmt)
	Xsqlite3_free(tls, pCsr)
	return SQLITE_OK
}

func _total_changes(tls *libc.TLS, context uintptr, NotUsed int32, NotUsed2 uintptr) {
	var db uintptr
	db = Xsqlite3_context_db_handle(tls, context)
	_ = NotUsed
	_ = NotUsed2
	Xsqlite3_result_int64(tls, context, Xsqlite3_total_changes64(tls, db))
}

func _validJulianDay(tls *libc.TLS, iJD Tsqlite3_int64) (r int32) {
	return libc.BoolInt32(iJD >= 0 && iJD <= int64(464269060799999))
}

func _timediffFunc(tls *libc.TLS, context uintptr, NotUsed1 int32, argv uintptr) {
	bp := tls.Alloc(192)
	defer tls.Free(192)
	var M, Y int32
	var sign int8
	var v1 uintptr
	var _ TDateTime
	var _ TDateTime
	var _ Tsqlite3_str
	_ = NotUsed1
	if _isDate(tls, context, int32(1), argv, bp) != 0 {
		return
	}
	if _isDate(tls, context, int32(1), argv+1*8, bp+48) != 0 {
		return
	}
	_computeYMD_HMS(tls, bp)
	_computeYMD_HMS(tls, bp+48)
	if (*(*TDateTime)(unsafe.Pointer(bp))).FiJD >= (*(*TDateTime)(unsafe.Pointer(bp + 48))).FiJD {
		sign = int8('+')
		Y = (*(*TDateTime)(unsafe.Pointer(bp))).FY - (*(*TDateTime)(unsafe.Pointer(bp + 48))).FY
		if Y != 0 {
			(*(*TDateTime)(unsafe.Pointer(bp + 48))).FY = (*(*TDateTime)(unsafe.Pointer(bp))).FY
			(*(*TDateTime)(unsafe.Pointer(bp + 48))).FvalidJD = 0
			_computeJD(tls, bp+48)
		}
		M = (*(*TDateTime)(unsafe.Pointer(bp))).FM - (*(*TDateTime)(unsafe.Pointer(bp + 48))).FM
		if M < 0 {
			Y = Y - 1
			M = M + 12
		}
		if M != 0 {
			(*(*TDateTime)(unsafe.Pointer(bp + 48))).FM = (*(*TDateTime)(unsafe.Pointer(bp))).FM
			(*(*TDateTime)(unsafe.Pointer(bp + 48))).FvalidJD = 0
			_computeJD(tls, bp+48)
		}
		for (*(*TDateTime)(unsafe.Pointer(bp))).FiJD < (*(*TDateTime)(unsafe.Pointer(bp + 48))).FiJD {
			M = M - 1
			if M < 0 {
				M = int32(11)
				Y = Y - 1
			}
			(*(*TDateTime)(unsafe.Pointer(bp + 48))).FM = (*(*TDateTime)(unsafe.Pointer(bp + 48))).FM - 1
			if (*(*TDateTime)(unsafe.Pointer(bp + 48))).FM < 1 {
				(*(*TDateTime)(unsafe.Pointer(bp + 48))).FM = int32(12)
				(*(*TDateTime)(unsafe.Pointer(bp + 48))).FY = (*(*TDateTime)(unsafe.Pointer(bp + 48))).FY - 1
			}
			(*(*TDateTime)(unsafe.Pointer(bp + 48))).FvalidJD = 0
			_computeJD(tls, bp+48)
		}
		(*(*TDateTime)(unsafe.Pointer(bp))).FiJD -= (*(*TDateTime)(unsafe.Pointer(bp + 48))).FiJD
		v1 = bp
		*(*Tsqlite3_int64)(unsafe.Pointer(v1)) = Tsqlite3_int64(uint64(*(*Tsqlite3_int64)(unsafe.Pointer(v1))) + uint64(148699540800000))
	} else {
		sign = int8('-')
		Y = (*(*TDateTime)(unsafe.Pointer(bp + 48))).FY - (*(*TDateTime)(unsafe.Pointer(bp))).FY
		if Y != 0 {
			(*(*TDateTime)(unsafe.Pointer(bp + 48))).FY = (*(*TDateTime)(unsafe.Pointer(bp))).FY
			(*(*TDateTime)(unsafe.Pointer(bp + 48))).FvalidJD = 0
			_computeJD(tls, bp+48)
		}
		M = (*(*TDateTime)(unsafe.Pointer(bp + 48))).FM - (*(*TDateTime)(unsafe.Pointer(bp))).FM
		if M < 0 {
			Y = Y - 1
			M = M + 12
		}
		if M != 0 {
			(*(*TDateTime)(unsafe.Pointer(bp + 48))).FM = (*(*TDateTime)(unsafe.Pointer(bp))).FM
			(*(*TDateTime)(unsafe.Pointer(bp + 48))).FvalidJD = 0
			_computeJD(tls, bp+48)
		}
		for (*(*TDateTime)(unsafe.Pointer(bp))).FiJD > (*(*TDateTime)(unsafe.Pointer(bp + 48))).FiJD {
			M = M - 1
			if M < 0 {
				M = int32(11)
				Y = Y - 1
			}
			(*(*TDateTime)(unsafe.Pointer(bp + 48))).FM = (*(*TDateTime)(unsafe.Pointer(bp + 48))).FM + 1
			if (*(*TDateTime)(unsafe.Pointer(bp + 48))).FM > 12 {
				(*(*TDateTime)(unsafe.Pointer(bp + 48))).FM = int32(1)
				(*(*TDateTime)(unsafe.Pointer(bp + 48))).FY = (*(*TDateTime)(unsafe.Pointer(bp + 48))).FY + 1
			}
			(*(*TDateTime)(unsafe.Pointer(bp + 48))).FvalidJD = 0
			_computeJD(tls, bp+48)
		}
		(*(*TDateTime)(unsafe.Pointer(bp))).FiJD = (*(*TDateTime)(unsafe.Pointer(bp + 48))).FiJD - (*(*TDateTime)(unsafe.Pointer(bp))).FiJD
		v1 = bp
		*(*Tsqlite3_int64)(unsafe.Pointer(v1)) = Tsqlite3_int64(uint64(*(*Tsqlite3_int64)(unsafe.Pointer(v1))) + uint64(148699540800000))
	}
	_clearYMD_HMS_TZ(tls, unsafe.Pointer(bp))
	_computeYMD_HMS(tls, bp)
	_sqlite3StrAccumInit(tls, unsafe.Pointer(bp+96), uintptr(0), uintptr(0), 0, int32(100))
	Xsqlite3_str_appendf(tls, bp+96, __ccgo_ts+1511, libc.VaList(bp+136, int32(sign), Y, M, (*(*TDateTime)(unsafe.Pointer(bp))).FD-1, (*(*TDateTime)(unsafe.Pointer(bp))).Fh, (*(*TDateTime)(unsafe.Pointer(bp))).Fm, (*(*TDateTime)(unsafe.Pointer(bp))).Fs))
	Xsqlite3_result_str(tls, context, bp+96, int32(SQLITE_XFER))
}

func _codeReturningTrigger(tls *libc.TLS, pParse uintptr, pTrigger uintptr, pTab uintptr, regIn int32) {
	bp := tls.Alloc(272)
	defer tls.Free(272)
	var db, pCol, pFrom, pNew, pReturning, v, v2 uintptr
	var i, nCol, reg, v1 int32
	var _ TNameContext
	var _ TSelect
	var _ struct {
		FfromSpace   [0][88]Tu8
		FsSrc        TSrcList
		F__ccgo_pad2 [80]byte
	}
	v = (*TParse)(unsafe.Pointer(pParse)).FpVdbe
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	if !(int32(Tbft(*(*uint16)(unsafe.Pointer(pParse + 40))&0x8>>3)) != 0) {
		return
	}
	pReturning = (*(*struct{ FpReturning uintptr })(unsafe.Pointer(&(*TParse)(unsafe.Pointer(pParse)).Fu1))).FpReturning
	if pTrigger != pReturning+16 {
		return
	}
	*(*[120]byte)(unsafe.Pointer(bp)) = [120]byte{}
	*(*[88]byte)(unsafe.Pointer(bp + 120)) = [88]byte{}
	pFrom = bp + 120
	(*(*TSelect)(unsafe.Pointer(bp))).FpEList = _sqlite3ExprListDup(tls, db, (*TReturning)(unsafe.Pointer(pReturning)).FpReturnEL, 0)
	(*(*TSelect)(unsafe.Pointer(bp))).FpSrc = pFrom
	(*TSrcList)(unsafe.Pointer(pFrom)).FnSrc = int32(1)
	(*(*TSrcItem)(unsafe.Pointer(pFrom + 8))).FpSTab = pTab
	(*(*TSrcItem)(unsafe.Pointer(pFrom + 8))).FzName = (*TTable)(unsafe.Pointer(pTab)).FzName
	(*(*TSrcItem)(unsafe.Pointer(pFrom + 8))).FiCursor = -int32(1)
	_sqlite3SelectPrep(tls, pParse, bp, uintptr(0))
	if (*TParse)(unsafe.Pointer(pParse)).FnErr == 0 {
		_sqlite3GenerateColumnNames(tls, pParse, unsafe.Pointer(bp))
	}
	_sqlite3ExprListDelete(tls, unsafe.Pointer(db), (*(*TSelect)(unsafe.Pointer(bp))).FpEList)
	pNew = _sqlite3ExpandReturning(tls, pParse, (*TReturning)(unsafe.Pointer(pReturning)).FpReturnEL, pTab)
	if (*TParse)(unsafe.Pointer(pParse)).FnErr == 0 {
		*(*[56]byte)(unsafe.Pointer(bp + 208)) = [56]byte{}
		if (*TReturning)(unsafe.Pointer(pReturning)).FnRetCol == 0 {
			(*TReturning)(unsafe.Pointer(pReturning)).FnRetCol = (*TExprList)(unsafe.Pointer(pNew)).FnExpr
			v2 = pParse + 56
			v1 = *(*int32)(unsafe.Pointer(v2))
			*(*int32)(unsafe.Pointer(v2)) = *(*int32)(unsafe.Pointer(v2)) + 1
			if (*TReturning)(unsafe.Pointer(pReturning)).FiRetCur < 0 {
				v1 = ^v1
			}
			(*TReturning)(unsafe.Pointer(pReturning)).FiRetCur = v1
		}
		(*(*TNameContext)(unsafe.Pointer(bp + 208))).FpParse = pParse
		*(*int32)(unsafe.Add(unsafe.Pointer(&(*(*TNameContext)(unsafe.Pointer(bp + 208))).FuNC), 0)) = regIn
		(*(*TNameContext)(unsafe.Pointer(bp + 208))).FncFlags = int32(NC_UBaseReg)
		(*TParse)(unsafe.Pointer(pParse)).FeTriggerOp = (*TTrigger)(unsafe.Pointer(pTrigger)).Fop
		(*TParse)(unsafe.Pointer(pParse)).FpTriggerTab = pTab
		if _sqlite3ResolveExprListNames(tls, bp+208, pNew) == SQLITE_OK && !((*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed != 0) {
			nCol = (*TExprList)(unsafe.Pointer(pNew)).FnExpr
			reg = (*TParse)(unsafe.Pointer(pParse)).FnMem + 1
			_sqlite3ProcessReturningSubqueries(tls, pNew, pTab)
			*(*int32)(unsafe.Pointer(pParse + 60)) += nCol + 2
			(*TReturning)(unsafe.Pointer(pReturning)).FiRetReg = reg
			i = 0
			for {
				if !(i < nCol) {
					break
				}
				pCol = (*(*TExprList_item)(unsafe.Pointer(pNew + 8 + uintptr(i)*32))).FpExpr
				if ret := (*TReturning)(unsafe.Pointer(pReturning)); ret.FiRetCur < 0 {
					expr := (*TExpr)(unsafe.Pointer(pCol))
					if nCol != 1 || expr.Fop != TK_REGISTER || expr.Fop2 != TK_COLUMN || expr.FiColumn != -1 {
						ret.FiRetCur = ^ret.FiRetCur
					}
				}
				_sqlite3ExprCodeFactorable(tls, pParse, pCol, reg+i)
				if int32(_sqlite3ExprAffinity(tls, pCol)) == 69 {
					_sqlite3VdbeAddOp1(tls, v, int32(OP_RealAffinity), reg+i)
				}
				goto _3
			_3:
				;
				i = i + 1
			}
			_sqlite3VdbeAddOp3(tls, v, int32(OP_MakeRecord), reg, i, reg+i)
			if (*TReturning)(unsafe.Pointer(pReturning)).FiRetCur >= 0 {
				_sqlite3VdbeAddOp2(tls, v, int32(OP_NewRowid), (*TReturning)(unsafe.Pointer(pReturning)).FiRetCur, reg+i+1)
				_sqlite3VdbeAddOp3(tls, v, int32(OP_Insert), (*TReturning)(unsafe.Pointer(pReturning)).FiRetCur, reg+i, reg+i+1)
			}
		}
	}
	_sqlite3ExprListDelete(tls, unsafe.Pointer(db), pNew)
	(*TParse)(unsafe.Pointer(pParse)).FeTriggerOp = uint8(0)
	(*TParse)(unsafe.Pointer(pParse)).FpTriggerTab = uintptr(0)
}

func _isDate(tls *libc.TLS, context uintptr, argc int32, argv uintptr, p uintptr) (r int32) {
	var eType, i, n, v1 int32
	var z uintptr
	*(*[48]byte)(unsafe.Pointer(p)) = [48]byte{}
	if argc == 0 {
		if !(_sqlite3NotPureFunc(tls, context) != 0) {
			return int32(1)
		}
		return _setDateTimeToCurrent(tls, context, p)
	}
	v1 = Xsqlite3_value_type(tls, *(*uintptr)(unsafe.Pointer(argv)))
	eType = v1
	if v1 == 2 || eType == 1 {
		_setRawDateNumber(tls, p, Xsqlite3_value_double(tls, *(*uintptr)(unsafe.Pointer(argv))))
	} else {
		z = Xsqlite3_value_text(tls, *(*uintptr)(unsafe.Pointer(argv)))
		if !(z != 0) || _parseDateOrTime(tls, context, z, p) != 0 {
			return int32(1)
		}
	}
	i = int32(1)
	for {
		if !(i < argc) {
			break
		}
		z = Xsqlite3_value_text(tls, *(*uintptr)(unsafe.Pointer(argv + uintptr(i)*8)))
		n = Xsqlite3_value_bytes(tls, *(*uintptr)(unsafe.Pointer(argv + uintptr(i)*8)))
		if z == 0 || _parseModifier(tls, context, z, n, p, i) != 0 {
			return int32(1)
		}
		goto _2
	_2:
		;
		i = i + 1
	}
	_computeJD(tls, p)
	if int32(uint32(*(*uint8)(unsafe.Pointer(p + 44))&0x2>>1)) != 0 || !(_validJulianDay(tls, (*TDateTime)(unsafe.Pointer(p)).FiJD) != 0) {
		return int32(1)
	}
	if argc == 1 && (*TDateTime)(unsafe.Pointer(p)).FvalidYMD != 0 && (*TDateTime)(unsafe.Pointer(p)).FD > 28 {
		(*TDateTime)(unsafe.Pointer(p)).FvalidYMD = 0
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
		libc.Xmemmove(tls, z+1, z+uintptr(i+1), (*TJsonString)(unsafe.Pointer(pStr)).FnUsed-1)
		*(*int8)(unsafe.Pointer(z + uintptr((*TJsonString)(unsafe.Pointer(pStr)).FnUsed))) = 0
	} else {
		(*TJsonString)(unsafe.Pointer(pStr)).FnUsed = uint64(1)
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

func _exprTableRegister(tls *libc.TLS, pParse uintptr, pTab uintptr, regBase int32, iCol Ti16) (r uintptr) {
	var db, pCol, pExpr, zColl uintptr
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	pExpr = _sqlite3Expr(tls, db, int32(TK_REGISTER), uintptr(0))
	if pExpr != 0 {
		if int32(iCol) >= 0 && int32(iCol) != int32((*TTable)(unsafe.Pointer(pTab)).FiPKey) {
			pCol = (*TTable)(unsafe.Pointer(pTab)).FaCol + uintptr(iCol)*16
			(*TExpr)(unsafe.Pointer(pExpr)).FiTable = regBase + int32(_sqlite3TableColumnToStorage(tls, pTab, iCol)) + 1
			(*TExpr)(unsafe.Pointer(pExpr)).FaffExpr = (*TColumn)(unsafe.Pointer(pCol)).Faffinity
			zColl = _sqlite3ColumnColl(tls, pCol)
			if zColl == 0 {
				zColl = (*TCollSeq)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FpDfltColl)).FzName
			}
			pExpr = _sqlite3ExprAddCollateString(tls, pParse, pExpr, zColl)
		} else {
			(*TExpr)(unsafe.Pointer(pExpr)).FiTable = regBase
			(*TExpr)(unsafe.Pointer(pExpr)).FaffExpr = int8(SQLITE_AFF_INTEGER)
		}
	}
	return pExpr
}

type TDateTime = struct {
	FiJD      Tsqlite3_int64
	FY        int32
	FM        int32
	FD        int32
	Fh        int32
	Fm        int32
	Ftz       int32
	Fs        float64
	FvalidJD  int8
	FvalidYMD int8
	FvalidHMS int8
	FnFloor   int8
	F__ccgo44 uint8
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

func _datetimeError(tls *libc.TLS, p uintptr) {
	*(*[48]byte)(unsafe.Pointer(p)) = [48]byte{}
	libc.SetBitFieldPtr8Uint32(p+44, uint32(1), 1, 0x2)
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
	libc.Xmemset(tls, p+8, 0, uint64(16))
	return int32(1)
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

func _geopolyAddOneSegment(tls *libc.TLS, p uintptr, x0 TGeoCoord, y0 TGeoCoord, x1 TGeoCoord, y1 TGeoCoord, side uint8, idx uint32) {
	var pEvent, pSeg uintptr
	var t TGeoCoord
	if x0 == x1 {
		return
	}
	if x0 > x1 {
		t = x0
		x0 = x1
		x1 = t
		t = y0
		y0 = y1
		y1 = t
	}
	pSeg = (*TGeoOverlap)(unsafe.Pointer(p)).FaSegment + uintptr((*TGeoOverlap)(unsafe.Pointer(p)).FnSegment)*48
	(*TGeoOverlap)(unsafe.Pointer(p)).FnSegment = (*TGeoOverlap)(unsafe.Pointer(p)).FnSegment + 1
	(*TGeoSegment)(unsafe.Pointer(pSeg)).FC = float64((y1 - y0) / (x1 - x0))
	(*TGeoSegment)(unsafe.Pointer(pSeg)).FB = float64(y1) - float64(float64(x1)*(*TGeoSegment)(unsafe.Pointer(pSeg)).FC)
	(*TGeoSegment)(unsafe.Pointer(pSeg)).Fy0 = y0
	(*TGeoSegment)(unsafe.Pointer(pSeg)).Fside = side
	(*TGeoSegment)(unsafe.Pointer(pSeg)).Fidx = idx
	pEvent = (*TGeoOverlap)(unsafe.Pointer(p)).FaEvent + uintptr((*TGeoOverlap)(unsafe.Pointer(p)).FnEvent)*32
	(*TGeoOverlap)(unsafe.Pointer(p)).FnEvent = (*TGeoOverlap)(unsafe.Pointer(p)).FnEvent + 1
	(*TGeoEvent)(unsafe.Pointer(pEvent)).Fx = float64(x0)
	(*TGeoEvent)(unsafe.Pointer(pEvent)).FeType = 0
	(*TGeoEvent)(unsafe.Pointer(pEvent)).FpSeg = pSeg
	pEvent = (*TGeoOverlap)(unsafe.Pointer(p)).FaEvent + uintptr((*TGeoOverlap)(unsafe.Pointer(p)).FnEvent)*32
	(*TGeoOverlap)(unsafe.Pointer(p)).FnEvent = (*TGeoOverlap)(unsafe.Pointer(p)).FnEvent + 1
	(*TGeoEvent)(unsafe.Pointer(pEvent)).Fx = float64(x1)
	(*TGeoEvent)(unsafe.Pointer(pEvent)).FeType = int32(1)
	(*TGeoEvent)(unsafe.Pointer(pEvent)).FpSeg = pSeg
}

func _appendText(tls *libc.TLS, p uintptr, z uintptr) (r uintptr) {
	var n Tsize_t
	n = libc.Xstrlen(tls, z)
	libc.Xmemcpy(tls, p, z, n+1)
	return p + uintptr(n) + 1
}

func _sqlite3ProcessReturningSubqueries(tls *libc.TLS, pEList uintptr, pTab uintptr) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var _ TWalker
	*(*[48]byte)(unsafe.Pointer(bp)) = [48]byte{}
	(*(*TWalker)(unsafe.Pointer(bp))).FxExprCallback = __ccgo_fp(callback_sqlite3ExprWalkNoop())
	(*(*TWalker)(unsafe.Pointer(bp))).FxSelectCallback = __ccgo_fp(_sqlite3ReturningSubqueryCorrelated)
	*(*uintptr)(unsafe.Add(unsafe.Pointer(&(*(*TWalker)(unsafe.Pointer(bp))).Fu), 0)) = pTab
	_sqlite3WalkExprList(tls, bp, pEList)
	if (*(*TWalker)(unsafe.Pointer(bp))).FeCode != 0 {
		(*(*TWalker)(unsafe.Pointer(bp))).FxExprCallback = __ccgo_fp(_sqlite3ReturningSubqueryVarSelect)
		(*(*TWalker)(unsafe.Pointer(bp))).FxSelectCallback = __ccgo_fp(callback_sqlite3SelectWalkNoop())
		_sqlite3WalkExprList(tls, bp, pEList)
	}
}

func _statClearPage(tls *libc.TLS, p uintptr) {
	var aPg uintptr
	aPg = (*TStatPage)(unsafe.Pointer(p)).FaPg
	_statClearCells(tls, p)
	Xsqlite3_free(tls, (*TStatPage)(unsafe.Pointer(p)).FzPath)
	*(*[64]byte)(unsafe.Pointer(p)) = [64]byte{}
	(*TStatPage)(unsafe.Pointer(p)).FaPg = aPg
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

func Xsqlite3_str_new(tls *libc.TLS, db uintptr) (r uintptr) {
	var p uintptr
	var v1 int32
	p = Xsqlite3_malloc64(tls, uint64(32))
	if p != 0 {
		if db != 0 {
			v1 = *(*int32)(unsafe.Pointer(db + 136))
		} else {
			v1 = int32(SQLITE_MAX_LENGTH)
		}
		_sqlite3StrAccumInit(tls, unsafe.Pointer(p), uintptr(0), uintptr(0), 0, v1)
	} else {
		p = uintptr(unsafe.Pointer(&_sqlite3OomStr))
	}
	return p
}

func Xsqlite3_vtab_distinct(tls *libc.TLS, pIdxInfo uintptr) (r int32) {
	var pHidden uintptr
	pHidden = pIdxInfo + 1*96
	return (*THiddenIndexInfo)(unsafe.Pointer(pHidden)).FeDistinct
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

func _assignAggregateRegisters(tls *libc.TLS, pParse uintptr, pAggInfo uintptr) {
	(*TAggInfo)(unsafe.Pointer(pAggInfo)).FiFirstReg = (*TParse)(unsafe.Pointer(pParse)).FnMem + 1
	*(*int32)(unsafe.Pointer(pParse + 60)) += (*TAggInfo)(unsafe.Pointer(pAggInfo)).FnColumn + (*TAggInfo)(unsafe.Pointer(pAggInfo)).FnFunc
}

func _concatwsFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr) {
	var nSep int32
	var zSep uintptr
	nSep = Xsqlite3_value_bytes(tls, *(*uintptr)(unsafe.Pointer(argv)))
	zSep = Xsqlite3_value_text(tls, *(*uintptr)(unsafe.Pointer(argv)))
	if zSep == 0 {
		return
	}
	_concatFuncCore(tls, context, argc-1, argv+uintptr(1)*8, nSep, zSep)
}

func _exprTableColumn(tls *libc.TLS, db uintptr, pTab uintptr, iCursor int32, iCol Ti16) (r uintptr) {
	var pExpr uintptr
	pExpr = _sqlite3Expr(tls, db, int32(TK_COLUMN), uintptr(0))
	if pExpr != 0 {
		*(*uintptr)(unsafe.Pointer(pExpr + 64)) = pTab
		(*TExpr)(unsafe.Pointer(pExpr)).FiTable = iCursor
		(*TExpr)(unsafe.Pointer(pExpr)).FiColumn = iCol
	}
	return pExpr
}

func _fts5ApiSetAuxdata(tls *libc.TLS, pCtx uintptr, pPtr uintptr, __ccgo_fp_xDelete uintptr) (r int32) {
	var pCsr, pData uintptr
	var rc int32
	pCsr = pCtx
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
		if (*TFts5Auxdata)(unsafe.Pointer(pData)).FxDelete != 0 {
			(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TFts5Auxdata)(unsafe.Pointer(pData)).FxDelete})))(tls, (*TFts5Auxdata)(unsafe.Pointer(pData)).FpPtr)
		}
	} else {
		rc = SQLITE_OK
		pData = _sqlite3Fts5MallocZero(tls, unsafe.Pointer(&rc), int64(32))
		if pData == 0 {
			if __ccgo_fp_xDelete != 0 {
				(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{__ccgo_fp_xDelete})))(tls, pPtr)
			}
			return rc
		}
		(*TFts5Auxdata)(unsafe.Pointer(pData)).FpAux = (*TFts5Cursor)(unsafe.Pointer(pCsr)).FpAux
		(*TFts5Auxdata)(unsafe.Pointer(pData)).FpNext = (*TFts5Cursor)(unsafe.Pointer(pCsr)).FpAuxdata
		(*TFts5Cursor)(unsafe.Pointer(pCsr)).FpAuxdata = pData
	}
	(*TFts5Auxdata)(unsafe.Pointer(pData)).FxDelete = __ccgo_fp_xDelete
	(*TFts5Auxdata)(unsafe.Pointer(pData)).FpPtr = pPtr
	return SQLITE_OK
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

func _generateColumnTypes(tls *libc.TLS, pParse uintptr, pTabList uintptr, pEList uintptr) {
	bp := tls.Alloc(64)
	defer tls.Free(64)
	var i int32
	var p, v, zOrigCol, zOrigDb, zOrigTab, zType uintptr
	var _ TNameContext
	v = (*TParse)(unsafe.Pointer(pParse)).FpVdbe
	(*(*TNameContext)(unsafe.Pointer(bp))).FpSrcList = pTabList
	(*(*TNameContext)(unsafe.Pointer(bp))).FpParse = pParse
	(*(*TNameContext)(unsafe.Pointer(bp))).FpNext = uintptr(0)
	i = 0
	for {
		if !(i < (*TExprList)(unsafe.Pointer(pEList)).FnExpr) {
			break
		}
		p = (*(*TExprList_item)(unsafe.Pointer(pEList + 8 + uintptr(i)*32))).FpExpr
		zOrigDb = uintptr(0)
		zOrigTab = uintptr(0)
		zOrigCol = uintptr(0)
		zType = _columnTypeImpl(tls, bp, p, unsafe.Pointer(&zOrigDb), unsafe.Pointer(&zOrigTab), unsafe.Pointer(&zOrigCol))
		_sqlite3VdbeSetColName(tls, v, i, int32(COLNAME_DATABASE), zOrigDb, uintptr(18446744073709551615))
		_sqlite3VdbeSetColName(tls, v, i, int32(COLNAME_TABLE), zOrigTab, uintptr(18446744073709551615))
		_sqlite3VdbeSetColName(tls, v, i, int32(COLNAME_COLUMN), zOrigCol, uintptr(18446744073709551615))
		_sqlite3VdbeSetColName(tls, v, i, int32(COLNAME_DECLTYPE), zType, uintptr(18446744073709551615))
		goto _1
	_1:
		;
		i = i + 1
	}
}

func _geopolyEventMerge(tls *libc.TLS, pLeft uintptr, pRight uintptr) (r uintptr) {
	var head TGeoEvent
	var pLast unsafe.Pointer
	var v1 uintptr
	head.FpNext = uintptr(0)
	pLast = unsafe.Pointer(&head)
	for pRight != 0 && pLeft != 0 {
		if (*TGeoEvent)(unsafe.Pointer(pRight)).Fx <= (*TGeoEvent)(unsafe.Pointer(pLeft)).Fx {
			*(*uintptr)(unsafe.Add(pLast, 24)) = pRight
			pLast = unsafe.Pointer(pRight)
			pRight = (*TGeoEvent)(unsafe.Pointer(pRight)).FpNext
		} else {
			*(*uintptr)(unsafe.Add(pLast, 24)) = pLeft
			pLast = unsafe.Pointer(pLeft)
			pLeft = (*TGeoEvent)(unsafe.Pointer(pLeft)).FpNext
		}
	}
	if pRight != 0 {
		v1 = pRight
	} else {
		v1 = pLeft
	}
	*(*uintptr)(unsafe.Add(pLast, 24)) = v1
	return head.FpNext
}

func _geopolyOverlapFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr) {
	var p1, p2 uintptr
	var x int32
	p1 = _geopolyFuncParam(tls, context, *(*uintptr)(unsafe.Pointer(argv)), nil)
	p2 = _geopolyFuncParam(tls, context, *(*uintptr)(unsafe.Pointer(argv + 1*8)), nil)
	_ = argc
	if p1 != 0 && p2 != 0 {
		x = _geopolyOverlap(tls, p1, p2)
		if x < 0 {
			Xsqlite3_result_error_nomem(tls, context)
		} else {
			Xsqlite3_result_int(tls, context, x)
		}
	}
	Xsqlite3_free(tls, p1)
	Xsqlite3_free(tls, p2)
}

func _geopolySegmentMerge(tls *libc.TLS, pLeft uintptr, pRight uintptr) (r1 uintptr) {
	var head TGeoSegment
	var pLast unsafe.Pointer
	var r float64
	var v1 uintptr
	head.FpNext = uintptr(0)
	pLast = unsafe.Pointer(&head)
	for pRight != 0 && pLeft != 0 {
		r = (*TGeoSegment)(unsafe.Pointer(pRight)).Fy - (*TGeoSegment)(unsafe.Pointer(pLeft)).Fy
		if r == float64(0) {
			r = (*TGeoSegment)(unsafe.Pointer(pRight)).FC - (*TGeoSegment)(unsafe.Pointer(pLeft)).FC
		}
		if r < float64(0) {
			*(*uintptr)(unsafe.Add(pLast, 40)) = pRight
			pLast = unsafe.Pointer(pRight)
			pRight = (*TGeoSegment)(unsafe.Pointer(pRight)).FpNext
		} else {
			*(*uintptr)(unsafe.Add(pLast, 40)) = pLeft
			pLast = unsafe.Pointer(pLeft)
			pLeft = (*TGeoSegment)(unsafe.Pointer(pLeft)).FpNext
		}
	}
	if pRight != 0 {
		v1 = pRight
	} else {
		v1 = pLeft
	}
	*(*uintptr)(unsafe.Add(pLast, 40)) = v1
	return head.FpNext
}

func _geopolySortEventsByX(tls *libc.TLS, aEvent uintptr, nEvent int32) (r uintptr) {
	var a [50]uintptr
	var i, j, mx int32
	var p uintptr
	mx = 0
	i = 0
	for {
		if !(i < nEvent) {
			break
		}
		p = aEvent + uintptr(i)*32
		(*TGeoEvent)(unsafe.Pointer(p)).FpNext = uintptr(0)
		j = 0
		for {
			if !(j < mx && a[j] != 0) {
				break
			}
			p = _geopolyEventMerge(tls, a[j], p)
			a[j] = uintptr(0)
			goto _2
		_2:
			;
			j = j + 1
		}
		a[j] = p
		if j >= mx {
			mx = j + 1
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	p = uintptr(0)
	i = 0
	for {
		if !(i < mx) {
			break
		}
		p = _geopolyEventMerge(tls, a[i], p)
		goto _3
	_3:
		;
		i = i + 1
	}
	return p
}

func _geopolyWithinFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr) {
	var p1, p2 uintptr
	var x, v1, v2 int32
	p1 = _geopolyFuncParam(tls, context, *(*uintptr)(unsafe.Pointer(argv)), nil)
	p2 = _geopolyFuncParam(tls, context, *(*uintptr)(unsafe.Pointer(argv + 1*8)), nil)
	_ = argc
	if p1 != 0 && p2 != 0 {
		x = _geopolyOverlap(tls, p1, p2)
		if x < 0 {
			Xsqlite3_result_error_nomem(tls, context)
		} else {
			if x == 2 {
				v1 = int32(1)
			} else {
				if x == 4 {
					v2 = int32(2)
				} else {
					v2 = 0
				}
				v1 = v2
			}
			Xsqlite3_result_int(tls, context, v1)
		}
	}
	Xsqlite3_free(tls, p1)
	Xsqlite3_free(tls, p2)
}

func _isDupColumn(tls *libc.TLS, pIdx uintptr, nKey int32, pPk uintptr, iCol int32) (r int32) {
	var i, j int32
	j = int32(*(*Ti16)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pPk)).FaiColumn + uintptr(iCol)*2)))
	i = 0
	for {
		if !(i < nKey) {
			break
		}
		if int32(*(*Ti16)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FaiColumn + uintptr(i)*2))) == j && _sqlite3StrICmp(tls, *(*uintptr)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FazColl + uintptr(i)*8)), *(*uintptr)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pPk)).FazColl + uintptr(iCol)*8))) == 0 {
			return int32(1)
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	return 0
}

func _logFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr) {
	var ans, b, x float64
	switch Xsqlite3_value_numeric_type(tls, *(*uintptr)(unsafe.Pointer(argv))) {
	case int32(SQLITE_INTEGER):
		fallthrough
	case int32(SQLITE_FLOAT):
		x = Xsqlite3_value_double(tls, *(*uintptr)(unsafe.Pointer(argv)))
		if x <= float64(0) {
			return
		}
	default:
		return
	}
	if argc == 2 {
		switch Xsqlite3_value_numeric_type(tls, *(*uintptr)(unsafe.Pointer(argv))) {
		case int32(SQLITE_INTEGER):
			fallthrough
		case int32(SQLITE_FLOAT):
			b = libc.Xlog(tls, x)
			if b <= float64(0) {
				return
			}
			x = Xsqlite3_value_double(tls, *(*uintptr)(unsafe.Pointer(argv + 1*8)))
			if x <= float64(0) {
				return
			}
		default:
			return
		}
		ans = libc.Xlog(tls, x) / b
	} else {
		switch int32(int64(Xsqlite3_user_data(tls, context))) {
		case int32(1):
			ans = libc.Xlog10(tls, x)
		case int32(2):
			ans = libc.X__builtin_log2(tls, x)
		default:
			ans = libc.Xlog(tls, x)
			break
		}
	}
	Xsqlite3_result_double(tls, context, ans)
}

func _math2Func(tls *libc.TLS, context uintptr, argc int32, argv uintptr) {
	var ans, v0, v1 float64
	var type0, type1 int32
	var x uintptr
	type0 = Xsqlite3_value_numeric_type(tls, *(*uintptr)(unsafe.Pointer(argv)))
	if type0 != 1 && type0 != 2 {
		return
	}
	type1 = Xsqlite3_value_numeric_type(tls, *(*uintptr)(unsafe.Pointer(argv + 1*8)))
	if type1 != 1 && type1 != 2 {
		return
	}
	v0 = Xsqlite3_value_double(tls, *(*uintptr)(unsafe.Pointer(argv)))
	v1 = Xsqlite3_value_double(tls, *(*uintptr)(unsafe.Pointer(argv + 1*8)))
	x = Xsqlite3_user_data(tls, context)
	ans = (*(*func(*libc.TLS, float64, float64) float64)(unsafe.Pointer(&struct{ uintptr }{x})))(tls, v0, v1)
	Xsqlite3_result_double(tls, context, ans)
}

func _measureAllocationSize(tls *libc.TLS, db unsafe.Pointer, p uintptr) {
	*(*int32)(unsafe.Pointer(*(*uintptr)(unsafe.Add(db, 808)))) += _sqlite3DbMallocSize(tls, db, p)
}

func _minmaxFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr) {
	var i, iBest, mask, v1 int32
	var pColl uintptr
	if Xsqlite3_user_data(tls, context) == 0 {
		v1 = 0
	} else {
		v1 = -int32(1)
	}
	mask = v1
	pColl = _sqlite3GetFuncCollSeq(tls, context)
	iBest = 0
	if Xsqlite3_value_type(tls, *(*uintptr)(unsafe.Pointer(argv))) == 5 {
		return
	}
	i = int32(1)
	for {
		if !(i < argc) {
			break
		}
		if Xsqlite3_value_type(tls, *(*uintptr)(unsafe.Pointer(argv + uintptr(i)*8))) == 5 {
			return
		}
		if _sqlite3MemCompare(tls, *(*uintptr)(unsafe.Pointer(argv + uintptr(iBest)*8)), *(*uintptr)(unsafe.Pointer(argv + uintptr(i)*8)), pColl)^mask >= 0 {
			iBest = i
		}
		goto _2
	_2:
		;
		i = i + 1
	}
	Xsqlite3_result_value(tls, context, *(*uintptr)(unsafe.Pointer(argv + uintptr(iBest)*8)))
}

func _minmaxStep(tls *libc.TLS, context uintptr, NotUsed int32, argv uintptr) {
	var cmp, max int32
	var pArg, pBest, pColl uintptr
	pArg = *(*uintptr)(unsafe.Pointer(argv))
	_ = NotUsed
	pBest = Xsqlite3_aggregate_context(tls, context, int32(56))
	if !(pBest != 0) {
		return
	}
	if Xsqlite3_value_type(tls, pArg) == 5 {
		if (*TMem)(unsafe.Pointer(pBest)).Fflags != 0 {
			_sqlite3SkipAccumulatorLoad(tls, context)
		}
	} else {
		if (*TMem)(unsafe.Pointer(pBest)).Fflags != 0 {
			pColl = _sqlite3GetFuncCollSeq(tls, context)
			max = libc.BoolInt32(Xsqlite3_user_data(tls, context) != 0)
			cmp = _sqlite3MemCompare(tls, pBest, pArg, pColl)
			if max != 0 && cmp < 0 || !(max != 0) && cmp > 0 {
				_sqlite3VdbeMemCopy(tls, pBest, pArg)
			} else {
				_sqlite3SkipAccumulatorLoad(tls, context)
			}
		} else {
			(*TMem)(unsafe.Pointer(pBest)).Fdb = Xsqlite3_context_db_handle(tls, context)
			_sqlite3VdbeMemCopy(tls, pBest, pArg)
		}
	}
}

func _nullifFunc(tls *libc.TLS, context uintptr, NotUsed int32, argv uintptr) {
	var pColl uintptr
	pColl = _sqlite3GetFuncCollSeq(tls, context)
	_ = NotUsed
	if _sqlite3MemCompare(tls, *(*uintptr)(unsafe.Pointer(argv)), *(*uintptr)(unsafe.Pointer(argv + 1*8)), pColl) != 0 {
		Xsqlite3_result_value(tls, context, *(*uintptr)(unsafe.Pointer(argv)))
	}
}

func _printfFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr) {
	bp := tls.Alloc(64)
	defer tls.Free(64)
	var db, zFormat, v1 uintptr
	var v2 bool
	var _ TStrAccum
	var _ TPrintfArguments
	db = Xsqlite3_context_db_handle(tls, context)
	if v2 = argc >= 1; v2 {
		v1 = Xsqlite3_value_text(tls, *(*uintptr)(unsafe.Pointer(argv)))
		zFormat = v1
	}
	if v2 && v1 != 0 {
		(*(*TPrintfArguments)(unsafe.Pointer(bp))).FnArg = argc - 1
		(*(*TPrintfArguments)(unsafe.Pointer(bp))).FnUsed = 0
		(*(*TPrintfArguments)(unsafe.Pointer(bp))).FapArg = argv + uintptr(1)*8
		_sqlite3StrAccumInit(tls, unsafe.Pointer(bp+16), db, uintptr(0), 0, *(*int32)(unsafe.Pointer(db + 136)))
		(*(*TStrAccum)(unsafe.Pointer(bp + 16))).FprintfFlags = uint8(SQLITE_PRINTF_SQLFUNC)
		Xsqlite3_str_appendf(tls, bp+16, zFormat, libc.VaList(bp+56, bp))
		Xsqlite3_result_str(tls, context, bp+16, int32(SQLITE_XFER))
	}
}

func _quoteFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var db uintptr
	var _ Tsqlite3_str
	db = Xsqlite3_context_db_handle(tls, context)
	_ = argc
	_sqlite3StrAccumInit(tls, unsafe.Pointer(bp), db, uintptr(0), 0, *(*int32)(unsafe.Pointer(db + 136)))
	_sqlite3QuoteValue(tls, bp, *(*uintptr)(unsafe.Pointer(argv)), int32(int64(Xsqlite3_user_data(tls, context))))
	Xsqlite3_result_str(tls, context, bp, int32(SQLITE_XFER))
}

func _sampleClear(tls *libc.TLS, db uintptr, p uintptr) {
	if (*TStatSample)(unsafe.Pointer(p)).FnRowid != 0 {
		_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), *(*uintptr)(unsafe.Pointer(p + 24)))
		(*TStatSample)(unsafe.Pointer(p)).FnRowid = uint32(0)
	}
}

func _samplePushPrevious(tls *libc.TLS, p uintptr, iChng int32) {
	var i, j, j1 int32
	var pBest uintptr
	i = (*TStatAccum)(unsafe.Pointer(p)).FnCol - 2
	for {
		if !(i >= iChng) {
			break
		}
		pBest = (*TStatAccum)(unsafe.Pointer(p)).FaBest + uintptr(i)*48
		*(*TtRowcnt)(unsafe.Pointer((*TStatSample)(unsafe.Pointer(pBest)).FanEq + uintptr(i)*8)) = *(*TtRowcnt)(unsafe.Pointer((*TStatAccum)(unsafe.Pointer(p)).Fcurrent.FanEq + uintptr(i)*8))
		if (*TStatAccum)(unsafe.Pointer(p)).FnSample < (*TStatAccum)(unsafe.Pointer(p)).FmxSample || _sampleIsBetter(tls, p, pBest, (*TStatAccum)(unsafe.Pointer(p)).Fa+uintptr((*TStatAccum)(unsafe.Pointer(p)).FiMin)*48) != 0 {
			_sampleInsert(tls, p, pBest, i)
		}
		goto _1
	_1:
		;
		i = i - 1
	}
	i = (*TStatAccum)(unsafe.Pointer(p)).FnSample - 1
	for {
		if !(i >= 0) {
			break
		}
		j = (*TStatAccum)(unsafe.Pointer(p)).FnMaxEqZero
		for {
			if !(j < (*TStatAccum)(unsafe.Pointer(p)).FnCol) {
				break
			}
			goto _3
		_3:
			;
			j = j + 1
		}
		goto _2
	_2:
		;
		i = i - 1
	}
	if iChng < (*TStatAccum)(unsafe.Pointer(p)).FnMaxEqZero {
		i = (*TStatAccum)(unsafe.Pointer(p)).FnSample - 1
		for {
			if !(i >= 0) {
				break
			}
			j1 = iChng
			for {
				if !(j1 < (*TStatAccum)(unsafe.Pointer(p)).FnCol) {
					break
				}
				if *(*TtRowcnt)(unsafe.Pointer((*(*TStatSample)(unsafe.Pointer((*TStatAccum)(unsafe.Pointer(p)).Fa + uintptr(i)*48))).FanEq + uintptr(j1)*8)) == 0 {
					*(*TtRowcnt)(unsafe.Pointer((*(*TStatSample)(unsafe.Pointer((*TStatAccum)(unsafe.Pointer(p)).Fa + uintptr(i)*48))).FanEq + uintptr(j1)*8)) = *(*TtRowcnt)(unsafe.Pointer((*TStatAccum)(unsafe.Pointer(p)).Fcurrent.FanEq + uintptr(j1)*8))
				}
				goto _5
			_5:
				;
				j1 = j1 + 1
			}
			goto _4
		_4:
			;
			i = i - 1
		}
		(*TStatAccum)(unsafe.Pointer(p)).FnMaxEqZero = iChng
	}
}

func _sampleSetRowidInt64(tls *libc.TLS, db uintptr, p uintptr, iRowid Ti64) {
	if (*TStatSample)(unsafe.Pointer(p)).FnRowid != 0 {
		_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), *(*uintptr)(unsafe.Pointer(p + 24)))
	}
	(*TStatSample)(unsafe.Pointer(p)).FnRowid = uint32(0)
	*(*Ti64)(unsafe.Pointer(p + 24)) = iRowid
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

func _sqlite3FirstAvailableRegister(tls *libc.TLS, pParse uintptr, iMin int32) (r int32) {
	var i int32
	var pList uintptr
	pList = (*TParse)(unsafe.Pointer(pParse)).FpConstExpr
	if pList != 0 {
		i = 0
		for {
			if !(i < (*TExprList)(unsafe.Pointer(pList)).FnExpr) {
				break
			}
			if *(*int32)(unsafe.Pointer(pList + 8 + uintptr(i)*32 + 24)) >= iMin {
				iMin = *(*int32)(unsafe.Pointer(pList + 8 + uintptr(i)*32 + 24)) + 1
			}
			goto _1
		_1:
			;
			i = i + 1
		}
	}
	(*TParse)(unsafe.Pointer(pParse)).FnTempReg = uint8(0)
	(*TParse)(unsafe.Pointer(pParse)).FnRangeReg = 0
	return iMin
}

func _sqlite3FixSelect(tls *libc.TLS, pFix uintptr, pSelect uintptr) (r int32) {
	return _sqlite3WalkSelect(tls, pFix+8, pSelect)
}

func _sqlite3GetFuncCollSeq(tls *libc.TLS, context uintptr) (r uintptr) {
	var pOp uintptr
	pOp = (*TVdbe)(unsafe.Pointer((*Tsqlite3_context)(unsafe.Pointer(context)).FpVdbe)).FaOp + uintptr((*Tsqlite3_context)(unsafe.Pointer(context)).FiOp-1)*24
	return *(*uintptr)(unsafe.Pointer(pOp + 16))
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

func _sqlite3RealSameAsInt(tls *libc.TLS, _r1 float64, i Tsqlite3_int64) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	*(*float64)(unsafe.Pointer(bp)) = _r1
	var _ float64
	*(*float64)(unsafe.Pointer(bp + 8)) = float64(i)
	return libc.BoolInt32(*(*float64)(unsafe.Pointer(bp)) == float64(0) || libc.Xmemcmp(tls, bp, bp+8, uint64(8)) == 0 && i >= -int64(2251799813685248) && i < 2251799813685248)
}

func _sqlite3ReturningSubqueryCorrelated(tls *libc.TLS, pWalker uintptr, pSelect uintptr) (r int32) {
	var i int32
	var pSrc uintptr
	pSrc = (*TSelect)(unsafe.Pointer(pSelect)).FpSrc
	i = 0
	for {
		if !(i < (*TSrcList)(unsafe.Pointer(pSrc)).FnSrc) {
			break
		}
		if (*(*TSrcItem)(unsafe.Pointer(pSrc + 8 + uintptr(i)*80))).FpSTab == *(*uintptr)(unsafe.Pointer(pWalker + 40)) {
			*(*Tu32)(unsafe.Pointer(pSelect + 4)) |= uint32(SF_Correlated)
			(*TWalker)(unsafe.Pointer(pWalker)).FeCode = uint16(1)
			break
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	return WRC_Continue
}

func _sqlite3StmtCurrentTime(tls *libc.TLS, p uintptr) (r Tsqlite3_int64) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var piTime, v1 uintptr
	var rc int32
	var _ Tsqlite3_int64
	*(*Tsqlite3_int64)(unsafe.Pointer(bp)) = 0
	if (*Tsqlite3_context)(unsafe.Pointer(p)).FpVdbe != 0 {
		v1 = (*Tsqlite3_context)(unsafe.Pointer(p)).FpVdbe + 72
	} else {
		v1 = bp
	}
	piTime = v1
	if *(*Tsqlite3_int64)(unsafe.Pointer(piTime)) == 0 {
		rc = _sqlite3OsCurrentTimeInt64(tls, (*Tsqlite3)(unsafe.Pointer((*TMem)(unsafe.Pointer((*Tsqlite3_context)(unsafe.Pointer(p)).FpOut)).Fdb)).FpVfs, piTime)
		if rc != 0 {
			*(*Tsqlite3_int64)(unsafe.Pointer(piTime)) = 0
		}
	}
	return *(*Tsqlite3_int64)(unsafe.Pointer(piTime))
}

func _sqlite3Vacuum(tls *libc.TLS, pParse uintptr, pNm uintptr, pInto uintptr) {
	var iDb, iIntoReg, v1 int32
	var v, v2 uintptr
	v = _sqlite3GetVdbe(tls, pParse)
	iDb = 0
	if v == 0 {
		goto build_vacuum_end
	}
	if (*TParse)(unsafe.Pointer(pParse)).FnErr != 0 {
		goto build_vacuum_end
	}
	if pNm != 0 {
		iDb = _sqlite3TwoPartName(tls, pParse, pNm, pNm, unsafe.Pointer(&pNm))
		if iDb < 0 {
			goto build_vacuum_end
		}
	}
	if iDb != 1 {
		iIntoReg = 0
		if pInto != 0 && _sqlite3ResolveSelfReference(tls, pParse, uintptr(0), 0, pInto, uintptr(0)) == 0 {
			v2 = pParse + 60
			*(*int32)(unsafe.Pointer(v2)) = *(*int32)(unsafe.Pointer(v2)) + 1
			v1 = *(*int32)(unsafe.Pointer(v2))
			iIntoReg = v1
			_sqlite3ExprCode(tls, pParse, pInto, iIntoReg)
		}
		_sqlite3VdbeAddOp2(tls, v, int32(OP_Vacuum), iDb, iIntoReg)
		_sqlite3VdbeUsesBtree(tls, v, iDb)
	}
	goto build_vacuum_end
build_vacuum_end:
	;
	_sqlite3ExprDelete(tls, unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb), pInto)
	return
}

func _statAccumDestructor(tls *libc.TLS, pOld uintptr) {
	var i int32
	var p uintptr
	p = pOld
	if (*TStatAccum)(unsafe.Pointer(p)).FmxSample != 0 {
		i = 0
		for {
			if !(i < (*TStatAccum)(unsafe.Pointer(p)).FnCol) {
				break
			}
			_sampleClear(tls, (*TStatAccum)(unsafe.Pointer(p)).Fdb, (*TStatAccum)(unsafe.Pointer(p)).FaBest+uintptr(i)*48)
			goto _1
		_1:
			;
			i = i + 1
		}
		i = 0
		for {
			if !(i < (*TStatAccum)(unsafe.Pointer(p)).FmxSample) {
				break
			}
			_sampleClear(tls, (*TStatAccum)(unsafe.Pointer(p)).Fdb, (*TStatAccum)(unsafe.Pointer(p)).Fa+uintptr(i)*48)
			goto _2
		_2:
			;
			i = i + 1
		}
		_sampleClear(tls, (*TStatAccum)(unsafe.Pointer(p)).Fdb, p+40)
	}
	_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer((*TStatAccum)(unsafe.Pointer(p)).Fdb), p)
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

func _tempTriggersExist(tls *libc.TLS, db uintptr) (r int32) {
	if (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + 1*32))).FpSchema == 0 {
		return 0
	}
	if (*THash)(unsafe.Pointer((*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + 1*32))).FpSchema+56)).Ffirst == 0 {
		return 0
	}
	return int32(1)
}

type TCallCount = struct {
	FnValue Ti64
	FnStep  Ti64
	FnTotal Ti64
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

type TFilePoint = struct {
	FiOffset Tsqlite3_int64
	FpChunk  uintptr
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

type TFts5HashEntry = struct {
	FpHashNext  uintptr
	FpScanNext  uintptr
	FnAlloc     int32
	FiSzPoslist int32
	FnData      int32
	FnKey       int32
	FbDel       Tu8
	FbContent   Tu8
	FiCol       Ti16
	FiPos       int32
	FiRowid     Ti64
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

type TGeoEvent = struct {
	Fx     float64
	FeType int32
	FpSeg  uintptr
	FpNext uintptr
}

type TGeoSegment = struct {
	FC     float64
	FB     float64
	Fy     float64
	Fy0    float32
	Fside  uint8
	Fidx   uint32
	FpNext uintptr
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

type TPragmaName = struct {
	FzName      uintptr
	FePragTyp   Tu8
	FmPragFlg   Tu8
	FiPragCName Tu8
	FnPragCName Tu8
	FiArg       Tu64
}

type TPragmaVtabCursor = struct {
	Fbase    Tsqlite3_vtab_cursor
	FpPragma uintptr
	FiRowid  Tsqlite_int64
	FazArg   [2]uintptr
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

type TStatAccum = struct {
	Fdb         uintptr
	FnEst       TtRowcnt
	FnRow       TtRowcnt
	FnLimit     int32
	FnCol       int32
	FnKeyCol    int32
	FnSkipAhead Tu8
	Fcurrent    TStatSample
	FnPSample   TtRowcnt
	FmxSample   int32
	FiPrn       Tu32
	FaBest      uintptr
	FiMin       int32
	FnSample    int32
	FnMaxEqZero int32
	FiGet       int32
	Fa          uintptr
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

type TStatSample = struct {
	FanDLt uintptr
	FanEq  uintptr
	FanLt  uintptr
	Fu     struct {
		FaRowid [0]uintptr
		FiRowid Ti64
	}
	FnRowid    Tu32
	FisPSample Tu8
	FiCol      int32
	FiHash     Tu32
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

type TBOOL = int32

type TDWORD = uint32

type TEntropyGatherer = struct {
	Fa    uintptr
	Fna   int32
	Fi    int32
	FnXor int32
}

type TFILETIME = struct {
	FdwLowDateTime  TDWORD
	FdwHighDateTime TDWORD
}

type TLONG = int32

type TLONGLONG = int64

type TLPFILETIME = uintptr

type TULONGLONG = uint64

type Tbyte = uint8

type Twin_syscall = struct {
	FzName    uintptr
	FpCurrent Tsqlite3_syscall_ptr
	FpDefault Tsqlite3_syscall_ptr
}

func Xsqlite3_bind_blob64(tls *libc.TLS, pStmt uintptr, i int32, zData uintptr, nData Tsqlite3_uint64, __ccgo_fp_xDel uintptr) (r int32) {
	return _bindText(tls, pStmt, i, zData, int64(nData), __ccgo_fp_xDel, uint8(0))
}

func Xsqlite3_bind_null(tls *libc.TLS, pStmt uintptr, i int32) (r int32) {
	var p uintptr
	var rc int32
	p = pStmt
	rc = _vdbeUnbind(tls, p, uint32(i-int32(1)))
	if rc == SQLITE_OK {
		Xsqlite3_mutex_leave(tls, (*Tsqlite3)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).Fdb)).Fmutex)
	}
	return rc
}

func Xsqlite3_bind_text16(tls *libc.TLS, pStmt uintptr, i int32, zData uintptr, n int32, __ccgo_fp_xDel uintptr) (r int32) {
	return _bindText(tls, pStmt, i, zData, int64(uint64(n)&uint64(18446744073709551614)), __ccgo_fp_xDel, uint8(SQLITE_UTF16LE))
}

func Xsqlite3_bind_text64(tls *libc.TLS, pStmt uintptr, i int32, zData uintptr, nData Tsqlite3_uint64, __ccgo_fp_xDel uintptr, enc uint8) (r int32) {
	if int32(enc) != 1 && int32(enc) != 16 {
		if int32(enc) == 4 {
			enc = uint8(SQLITE_UTF16LE)
		}
		nData = nData & uint64(18446744073709551614)
	}
	return _bindText(tls, pStmt, i, zData, int64(nData), __ccgo_fp_xDel, enc)
}

func Xsqlite3_bind_value(tls *libc.TLS, pStmt uintptr, i int32, pValue uintptr) (r int32) {
	var rc int32
	var v1 float64
	switch Xsqlite3_value_type(tls, pValue) {
	case int32(SQLITE_INTEGER):
		rc = Xsqlite3_bind_int64(tls, pStmt, i, *(*Ti64)(unsafe.Pointer(pValue)))
	case int32(SQLITE_FLOAT):
		if int32((*Tsqlite3_value)(unsafe.Pointer(pValue)).Fflags)&8 != 0 {
			v1 = *(*float64)(unsafe.Pointer(pValue))
		} else {
			v1 = float64(*(*Ti64)(unsafe.Pointer(pValue)))
		}
		rc = Xsqlite3_bind_double(tls, pStmt, i, v1)
	case int32(SQLITE_BLOB):
		if int32((*Tsqlite3_value)(unsafe.Pointer(pValue)).Fflags)&1024 != 0 {
			rc = Xsqlite3_bind_zeroblob(tls, pStmt, i, *(*int32)(unsafe.Pointer(&(*Tsqlite3_value)(unsafe.Pointer(pValue)).Fu)))
		} else {
			rc = Xsqlite3_bind_blob(tls, pStmt, i, (*Tsqlite3_value)(unsafe.Pointer(pValue)).Fz, (*Tsqlite3_value)(unsafe.Pointer(pValue)).Fn, uintptr(18446744073709551615))
		}
	case int32(SQLITE_TEXT):
		rc = _bindText(tls, pStmt, i, (*Tsqlite3_value)(unsafe.Pointer(pValue)).Fz, int64((*Tsqlite3_value)(unsafe.Pointer(pValue)).Fn), uintptr(18446744073709551615), (*Tsqlite3_value)(unsafe.Pointer(pValue)).Fenc)
	default:
		rc = Xsqlite3_bind_null(tls, pStmt, i)
		break
	}
	return rc
}

func Xsqlite3_progress_handler(tls *libc.TLS, db uintptr, nOps int32, __ccgo_fp_xProgress uintptr, pArg uintptr) {
	Xsqlite3_mutex_enter(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
	if nOps > 0 {
		(*Tsqlite3)(unsafe.Pointer(db)).FxProgress = __ccgo_fp_xProgress
		(*Tsqlite3)(unsafe.Pointer(db)).FnProgressOps = uint32(nOps)
		(*Tsqlite3)(unsafe.Pointer(db)).FpProgressArg = pArg
	} else {
		(*Tsqlite3)(unsafe.Pointer(db)).FxProgress = uintptr(0)
		(*Tsqlite3)(unsafe.Pointer(db)).FnProgressOps = uint32(0)
		(*Tsqlite3)(unsafe.Pointer(db)).FpProgressArg = uintptr(0)
	}
	Xsqlite3_mutex_leave(tls, (*Tsqlite3)(unsafe.Pointer(db)).Fmutex)
}

func Xsqlite3_result_blob64(tls *libc.TLS, pCtx uintptr, z uintptr, n Tsqlite3_uint64, __ccgo_fp_xDel uintptr) {
	if n > 2147483647 {
		_invokeValueDestructor(tls, z, __ccgo_fp_xDel, pCtx)
	} else {
		_setResultStrOrError(tls, pCtx, z, int32(n), uint8(0), __ccgo_fp_xDel)
	}
}

func Xsqlite3_result_error_code(tls *libc.TLS, pCtx uintptr, errCode int32) {
	var v1 int32
	if errCode != 0 {
		v1 = errCode
	} else {
		v1 = -int32(1)
	}
	(*Tsqlite3_context)(unsafe.Pointer(pCtx)).FisError = v1
	if int32((*TMem)(unsafe.Pointer((*Tsqlite3_context)(unsafe.Pointer(pCtx)).FpOut)).Fflags)&1 != 0 {
		_setResultStrOrError(tls, pCtx, _sqlite3ErrStr(tls, errCode), -int32(1), uint8(SQLITE_UTF8), uintptr(0))
	}
}

func Xsqlite3_result_error_toobig(tls *libc.TLS, pCtx uintptr) {
	(*Tsqlite3_context)(unsafe.Pointer(pCtx)).FisError = int32(SQLITE_TOOBIG)
	_sqlite3VdbeMemSetStr(tls, (*Tsqlite3_context)(unsafe.Pointer(pCtx)).FpOut, __ccgo_ts+6502, int64(-int32(1)), uint8(SQLITE_UTF8), uintptr(0))
}

func Xsqlite3_result_str(tls *libc.TLS, pCtx uintptr, pStr uintptr, eOwn int32) {
	var zText uintptr
	if int32((*Tsqlite3_str)(unsafe.Pointer(pStr)).FaccError) == 0 {
		if (*Tsqlite3_str)(unsafe.Pointer(pStr)).FnChar == 0 {
			_setResultStrOrError(tls, pCtx, __ccgo_ts+1730, 0, uint8(SQLITE_UTF8_ZT), uintptr(0))
			_sqlite3_str_reset__ccgo_gp(tls, unsafe.Pointer(pStr))
		} else {
			zText = Xsqlite3_str_value(tls, pStr)
			if eOwn == SQLITE_COPY {
				_setResultStrOrError(tls, pCtx, zText, int32((*Tsqlite3_str)(unsafe.Pointer(pStr)).FnChar), uint8(SQLITE_UTF8), uintptr(18446744073709551615))
			} else {
				_setResultStrOrError(tls, pCtx, zText, int32((*Tsqlite3_str)(unsafe.Pointer(pStr)).FnChar), uint8(SQLITE_UTF8_ZT), __ccgo_fp(callback_sqlite3RowSetClear()))
				_sqlite3StrAccumInit(tls, unsafe.Pointer(pStr), (*Tsqlite3_str)(unsafe.Pointer(pStr)).Fdb, uintptr(0), 0, int32((*Tsqlite3_str)(unsafe.Pointer(pStr)).FmxAlloc))
			}
		}
	} else {
		if int32((*Tsqlite3_str)(unsafe.Pointer(pStr)).FaccError) == 7 {
			Xsqlite3_result_error_nomem(tls, pCtx)
		} else {
			Xsqlite3_result_error_toobig(tls, pCtx)
		}
	}
	if eOwn == 2 {
		Xsqlite3_str_free(tls, pStr)
	}
}

func Xsqlite3_result_text16(tls *libc.TLS, pCtx uintptr, z uintptr, n int32, __ccgo_fp_xDel uintptr) {
	_setResultStrOrError(tls, pCtx, z, int32(uint64(n)&uint64(18446744073709551614)), uint8(SQLITE_UTF16LE), __ccgo_fp_xDel)
}

func Xsqlite3_result_text16be(tls *libc.TLS, pCtx uintptr, z uintptr, n int32, __ccgo_fp_xDel uintptr) {
	_setResultStrOrError(tls, pCtx, z, int32(uint64(n)&uint64(18446744073709551614)), uint8(SQLITE_UTF16BE), __ccgo_fp_xDel)
}

func Xsqlite3_result_text16le(tls *libc.TLS, pCtx uintptr, z uintptr, n int32, __ccgo_fp_xDel uintptr) {
	_setResultStrOrError(tls, pCtx, z, int32(uint64(n)&uint64(18446744073709551614)), uint8(SQLITE_UTF16LE), __ccgo_fp_xDel)
}

func Xsqlite3_result_text64(tls *libc.TLS, pCtx uintptr, z uintptr, n Tsqlite3_uint64, __ccgo_fp_xDel uintptr, enc uint8) {
	if int32(enc) != 1 && int32(enc) != 16 {
		if int32(enc) == 4 {
			enc = uint8(SQLITE_UTF16LE)
		}
		n = n & uint64(18446744073709551614)
	}
	if n > 2147483647 {
		_invokeValueDestructor(tls, z, __ccgo_fp_xDel, pCtx)
	} else {
		_setResultStrOrError(tls, pCtx, z, int32(n), enc, __ccgo_fp_xDel)
		_sqlite3VdbeMemZeroTerminateIfAble(tls, unsafe.Pointer((*Tsqlite3_context)(unsafe.Pointer(pCtx)).FpOut))
	}
}

func Xsqlite3_result_value(tls *libc.TLS, pCtx uintptr, pValue uintptr) {
	var pOut uintptr
	pOut = (*Tsqlite3_context)(unsafe.Pointer(pCtx)).FpOut
	_sqlite3VdbeMemCopy(tls, pOut, pValue)
	_sqlite3VdbeChangeEncoding(tls, pOut, int32((*Tsqlite3_context)(unsafe.Pointer(pCtx)).Fenc))
	if _sqlite3VdbeMemTooBig(tls, pOut) != 0 {
		Xsqlite3_result_error_toobig(tls, pCtx)
	}
}

func Xsqlite3_result_zeroblob(tls *libc.TLS, pCtx uintptr, n int32) {
	var v1 int32
	if n > 0 {
		v1 = n
	} else {
		v1 = 0
	}
	Xsqlite3_result_zeroblob64(tls, pCtx, uint64(v1))
}

func Xsqlite3_value_type(tls *libc.TLS, pVal uintptr) (r int32) {
	return int32(_aType[int32((*Tsqlite3_value)(unsafe.Pointer(pVal)).Fflags)&63])
}

func _computeNumericType(tls *libc.TLS, pMem uintptr) (r Tu16) {
	var ix Tsqlite3_int64
	var rc, v1 int32
	if int32((*TMem)(unsafe.Pointer(pMem)).Fflags)&1024 != 0 {
		v1 = _sqlite3VdbeMemExpandBlob(tls, pMem)
	} else {
		v1 = 0
	}
	if v1 != 0 {
		*(*Ti64)(unsafe.Pointer(pMem)) = 0
		return uint16(MEM_Int)
	}
	rc = _sqlite3MemRealValueRC(tls, unsafe.Pointer(pMem), unsafe.Pointer(pMem))
	if rc <= 0 {
		if rc&2 == 0 && _sqlite3Atoi64(tls, (*TMem)(unsafe.Pointer(pMem)).Fz, unsafe.Pointer(&ix), (*TMem)(unsafe.Pointer(pMem)).Fn, (*TMem)(unsafe.Pointer(pMem)).Fenc) <= 1 {
			*(*Ti64)(unsafe.Pointer(pMem)) = ix
			return uint16(MEM_Int)
		} else {
			return uint16(MEM_Real)
		}
	} else {
		if rc&2 == 0 && _sqlite3Atoi64(tls, (*TMem)(unsafe.Pointer(pMem)).Fz, unsafe.Pointer(&ix), (*TMem)(unsafe.Pointer(pMem)).Fn, (*TMem)(unsafe.Pointer(pMem)).Fenc) == 0 {
			*(*Ti64)(unsafe.Pointer(pMem)) = ix
			return uint16(MEM_Int)
		}
	}
	return uint16(MEM_Real)
}

func _fkLookupParent(tls *libc.TLS, pParse uintptr, iDb int32, pTab uintptr, pIdx uintptr, pFKey uintptr, aiCol unsafe.Pointer, regData int32, nIncr int32, isIgnore int32) {
	var i, iChild, iCur, iJump, iMustBeInt, iOk, iParent, iReg, nCol, regTemp, regTemp1 int32
	var v uintptr
	v = _sqlite3GetVdbe(tls, pParse)
	iCur = (*TParse)(unsafe.Pointer(pParse)).FnTab - 1
	iOk = _sqlite3VdbeMakeLabel(tls, unsafe.Pointer(pParse))
	if nIncr < 0 {
		_sqlite3VdbeAddOp2(tls, v, int32(OP_FkIfZero), int32((*TFKey)(unsafe.Pointer(pFKey)).FisDeferred), iOk)
	}
	i = 0
	for {
		if !(i < (*TFKey)(unsafe.Pointer(pFKey)).FnCol) {
			break
		}
		iReg = int32(_sqlite3TableColumnToStorage(tls, (*TFKey)(unsafe.Pointer(pFKey)).FpFrom, int16(*(*int32)(unsafe.Add(aiCol, uintptr(i)*4))))) + regData + 1
		_sqlite3VdbeAddOp2(tls, v, int32(OP_IsNull), iReg, iOk)
		goto _1
	_1:
		;
		i = i + 1
	}
	if isIgnore == 0 {
		if pIdx == 0 {
			regTemp = _sqlite3GetTempReg(tls, pParse)
			_sqlite3VdbeAddOp2(tls, v, int32(OP_SCopy), int32(_sqlite3TableColumnToStorage(tls, (*TFKey)(unsafe.Pointer(pFKey)).FpFrom, int16(*(*int32)(aiCol))))+1+regData, regTemp)
			iMustBeInt = _sqlite3VdbeAddOp2(tls, v, int32(OP_MustBeInt), regTemp, 0)
			if pTab == (*TFKey)(unsafe.Pointer(pFKey)).FpFrom && nIncr == 1 {
				_sqlite3VdbeAddOp3(tls, v, int32(OP_Eq), regData, iOk, regTemp)
				_sqlite3VdbeChangeP5(tls, v, uint16(SQLITE_NOTNULL))
			}
			_sqlite3OpenTable(tls, pParse, iCur, iDb, pTab, int32(OP_OpenRead))
			_sqlite3VdbeAddOp3(tls, v, int32(OP_NotExists), iCur, 0, regTemp)
			_sqlite3VdbeGoto(tls, v, iOk)
			_sqlite3VdbeJumpHere(tls, v, _sqlite3VdbeCurrentAddr(tls, v)-2)
			_sqlite3VdbeJumpHere(tls, v, iMustBeInt)
			_sqlite3ReleaseTempReg(tls, pParse, regTemp)
		} else {
			nCol = (*TFKey)(unsafe.Pointer(pFKey)).FnCol
			regTemp1 = _sqlite3GetTempRange(tls, pParse, nCol)
			_sqlite3VdbeAddOp3(tls, v, int32(OP_OpenRead), iCur, int32((*TIndex)(unsafe.Pointer(pIdx)).Ftnum), iDb)
			_sqlite3VdbeSetP4KeyInfo(tls, pParse, pIdx)
			i = 0
			for {
				if !(i < nCol) {
					break
				}
				_sqlite3VdbeAddOp2(tls, v, int32(OP_Copy), int32(_sqlite3TableColumnToStorage(tls, (*TFKey)(unsafe.Pointer(pFKey)).FpFrom, int16(*(*int32)(unsafe.Add(aiCol, uintptr(i)*4)))))+1+regData, regTemp1+i)
				goto _2
			_2:
				;
				i = i + 1
			}
			if pTab == (*TFKey)(unsafe.Pointer(pFKey)).FpFrom && nIncr == 1 {
				iJump = _sqlite3VdbeCurrentAddr(tls, v) + nCol + 1
				i = 0
				for {
					if !(i < nCol) {
						break
					}
					iChild = int32(_sqlite3TableColumnToStorage(tls, (*TFKey)(unsafe.Pointer(pFKey)).FpFrom, int16(*(*int32)(unsafe.Add(aiCol, uintptr(i)*4))))) + 1 + regData
					iParent = int32(1) + regData
					iParent = iParent + int32(_sqlite3TableColumnToStorage(tls, (*TIndex)(unsafe.Pointer(pIdx)).FpTable, *(*Ti16)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FaiColumn + uintptr(i)*2))))
					if int32(*(*Ti16)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FaiColumn + uintptr(i)*2))) == int32((*TTable)(unsafe.Pointer(pTab)).FiPKey) {
						iParent = regData
					}
					_sqlite3VdbeAddOp3(tls, v, int32(OP_Ne), iChild, iJump, iParent)
					_sqlite3VdbeChangeP5(tls, v, uint16(SQLITE_JUMPIFNULL))
					goto _3
				_3:
					;
					i = i + 1
				}
				_sqlite3VdbeGoto(tls, v, iOk)
			}
			_sqlite3VdbeAddOp4(tls, v, int32(OP_Affinity), regTemp1, nCol, 0, _sqlite3IndexAffinityStr(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, pIdx), nCol)
			_sqlite3VdbeAddOp4Int(tls, v, int32(OP_Found), iCur, iOk, regTemp1, nCol)
			_sqlite3ReleaseTempRange(tls, pParse, regTemp1, nCol)
		}
	}
	if !((*TFKey)(unsafe.Pointer(pFKey)).FisDeferred != 0) && !((*Tsqlite3)(unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb)).Fflags&uint64(524288) != 0) && !((*TParse)(unsafe.Pointer(pParse)).FpToplevel != 0) && !((*TParse)(unsafe.Pointer(pParse)).FisMultiWrite != 0) {
		_sqlite3HaltConstraint(tls, pParse, int32(787), int32(OE_Abort), uintptr(0), int8(-1), uint8(P5_ConstraintFK))
	} else {
		if nIncr > 0 && int32((*TFKey)(unsafe.Pointer(pFKey)).FisDeferred) == 0 {
			_sqlite3MayAbort(tls, pParse)
		}
		_sqlite3VdbeAddOp2(tls, v, int32(OP_FkCounter), int32((*TFKey)(unsafe.Pointer(pFKey)).FisDeferred), nIncr)
	}
	_sqlite3VdbeResolveLabel(tls, v, iOk)
	_sqlite3VdbeAddOp1(tls, v, int32(OP_Close), iCur)
}

func _fts5ApiPhraseNextColumn(tls *libc.TLS, pCtx uintptr, pIter uintptr, piCol uintptr) {
	var dummy, iIncr int32
	var pConfig, pCsr uintptr
	pCsr = pCtx
	pConfig = (*TFts5Table)(unsafe.Pointer((*TFts5Cursor)(unsafe.Pointer(pCsr)).Fbase.FpVtab)).FpConfig
	if (*TFts5Config)(unsafe.Pointer(pConfig)).FeDetail == 2 {
		if (*TFts5PhraseIter)(unsafe.Pointer(pIter)).Fa >= (*TFts5PhraseIter)(unsafe.Pointer(pIter)).Fb {
			*(*int32)(unsafe.Pointer(piCol)) = -int32(1)
		} else {
			*(*uintptr)(unsafe.Pointer(pIter)) += uintptr(_sqlite3Fts5GetVarint32(tls, (*TFts5PhraseIter)(unsafe.Pointer(pIter)).Fa, unsafe.Pointer(&iIncr)))
			*(*int32)(unsafe.Pointer(piCol)) += iIncr - 2
		}
	} else {
		for int32(1) != 0 {
			if (*TFts5PhraseIter)(unsafe.Pointer(pIter)).Fa >= (*TFts5PhraseIter)(unsafe.Pointer(pIter)).Fb {
				*(*int32)(unsafe.Pointer(piCol)) = -int32(1)
				return
			}
			if int32(*(*uint8)(unsafe.Pointer((*TFts5PhraseIter)(unsafe.Pointer(pIter)).Fa))) == 1 {
				break
			}
			*(*uintptr)(unsafe.Pointer(pIter)) += uintptr(_sqlite3Fts5GetVarint32(tls, (*TFts5PhraseIter)(unsafe.Pointer(pIter)).Fa, unsafe.Pointer(&dummy)))
		}
		*(*uintptr)(unsafe.Pointer(pIter)) += uintptr(int32(1) + _sqlite3Fts5GetVarint32(tls, (*TFts5PhraseIter)(unsafe.Pointer(pIter)).Fa+1, unsafe.Pointer(piCol)))
	}
}

func _fts5SegIterLoadNPos(tls *libc.TLS, p uintptr, pIter uintptr) {
	var iEod, iOff, nSz, v1 int32
	if (*TFts5Index)(unsafe.Pointer(p)).Frc == SQLITE_OK {
		iOff = int32((*TFts5SegIter)(unsafe.Pointer(pIter)).FiLeafOffset)
		if (*TFts5Config)(unsafe.Pointer((*TFts5Index)(unsafe.Pointer(p)).FpConfig)).FeDetail == 1 {
			if (*TFts5SegIter)(unsafe.Pointer(pIter)).FiEndofDoclist < (*TFts5Data)(unsafe.Pointer((*TFts5SegIter)(unsafe.Pointer(pIter)).FpLeaf)).FszLeaf {
				v1 = (*TFts5SegIter)(unsafe.Pointer(pIter)).FiEndofDoclist
			} else {
				v1 = (*TFts5Data)(unsafe.Pointer((*TFts5SegIter)(unsafe.Pointer(pIter)).FpLeaf)).FszLeaf
			}
			iEod = v1
			(*TFts5SegIter)(unsafe.Pointer(pIter)).FbDel = uint8(0)
			(*TFts5SegIter)(unsafe.Pointer(pIter)).FnPos = int32(1)
			if iOff < iEod && int32(*(*Tu8)(unsafe.Pointer((*TFts5Data)(unsafe.Pointer((*TFts5SegIter)(unsafe.Pointer(pIter)).FpLeaf)).Fp + uintptr(iOff)))) == 0 {
				(*TFts5SegIter)(unsafe.Pointer(pIter)).FbDel = uint8(1)
				iOff = iOff + 1
				if iOff < iEod && int32(*(*Tu8)(unsafe.Pointer((*TFts5Data)(unsafe.Pointer((*TFts5SegIter)(unsafe.Pointer(pIter)).FpLeaf)).Fp + uintptr(iOff)))) == 0 {
					(*TFts5SegIter)(unsafe.Pointer(pIter)).FnPos = int32(1)
					iOff = iOff + 1
				} else {
					(*TFts5SegIter)(unsafe.Pointer(pIter)).FnPos = 0
				}
			}
		} else {
			v1 = iOff
			iOff = iOff + 1
			nSz = int32(*(*Tu8)(unsafe.Pointer((*TFts5Data)(unsafe.Pointer((*TFts5SegIter)(unsafe.Pointer(pIter)).FpLeaf)).Fp + uintptr(v1))))
			if nSz&128 != 0 {
				iOff = iOff - 1
				iOff = iOff + _sqlite3Fts5GetVarint32(tls, (*TFts5Data)(unsafe.Pointer((*TFts5SegIter)(unsafe.Pointer(pIter)).FpLeaf)).Fp+uintptr(iOff), unsafe.Pointer(&nSz))
			}
			(*TFts5SegIter)(unsafe.Pointer(pIter)).FbDel = uint8(nSz & int32(1))
			(*TFts5SegIter)(unsafe.Pointer(pIter)).FnPos = nSz >> 1
		}
		(*TFts5SegIter)(unsafe.Pointer(pIter)).FiLeafOffset = int64(iOff)
	}
}

func _geopolyAddSegments(tls *libc.TLS, p uintptr, pPoly uintptr, side uint8) {
	var i uint32
	var x uintptr
	i = uint32(0)
	for {
		if !(i < uint32((*TGeoPoly)(unsafe.Pointer(pPoly)).FnVertex)-1) {
			break
		}
		x = pPoly + 8 + uintptr(i*2)*4
		_geopolyAddOneSegment(tls, p, *(*TGeoCoord)(unsafe.Pointer(x)), *(*TGeoCoord)(unsafe.Pointer(x + 1*4)), *(*TGeoCoord)(unsafe.Pointer(x + 2*4)), *(*TGeoCoord)(unsafe.Pointer(x + 3*4)), side, i)
		goto _1
	_1:
		;
		i = i + 1
	}
	x = pPoly + 8 + uintptr(i*2)*4
	_geopolyAddOneSegment(tls, p, *(*TGeoCoord)(unsafe.Pointer(x)), *(*TGeoCoord)(unsafe.Pointer(x + 1*4)), *(*TGeoCoord)(unsafe.Pointer(pPoly + 8)), *(*TGeoCoord)(unsafe.Pointer(pPoly + 8 + 1*4)), side, i)
}

func _geopolyFindFunction(tls *libc.TLS, pVtab uintptr, nArg int32, zName uintptr, __ccgo_fp_pxFunc uintptr, ppArg uintptr) (r int32) {
	_ = pVtab
	_ = nArg
	if Xsqlite3_stricmp(tls, zName, __ccgo_ts+31059) == 0 {
		*(*uintptr)(unsafe.Pointer(__ccgo_fp_pxFunc)) = __ccgo_fp(callback_geopolyOverlapFunc())
		*(*uintptr)(unsafe.Pointer(ppArg)) = uintptr(0)
		return int32(SQLITE_INDEX_CONSTRAINT_FUNCTION)
	}
	if Xsqlite3_stricmp(tls, zName, __ccgo_ts+31075) == 0 {
		*(*uintptr)(unsafe.Pointer(__ccgo_fp_pxFunc)) = __ccgo_fp(callback_geopolyWithinFunc())
		*(*uintptr)(unsafe.Pointer(ppArg)) = uintptr(0)
		return int32(151)
	}
	return 0
}

func _getDigits(tls *libc.TLS, zDate uintptr, zFormat uintptr, va uintptr) (r int32) {
	var N, min, nextC, v1 int8
	var ap Tva_list
	var cnt, val int32
	var max Tu16
	cnt = 0
	ap = va
	for cond := true; cond; cond = nextC != 0 {
		N = int8(int32(*(*int8)(unsafe.Pointer(zFormat))) - 48)
		min = int8(int32(*(*int8)(unsafe.Pointer(zFormat + 1))) - 48)
		val = 0
		max = _aMx[int32(*(*int8)(unsafe.Pointer(zFormat + 2)))-97]
		nextC = *(*int8)(unsafe.Pointer(zFormat + 3))
		val = 0
		for {
			v1 = N
			N = N - 1
			if !(v1 != 0) {
				break
			}
			if !(int32(_sqlite3CtypeMap[uint8(*(*int8)(unsafe.Pointer(zDate)))])&int32(4) != 0) {
				goto end_getDigits
			}
			val = val*10 + int32(*(*int8)(unsafe.Pointer(zDate))) - 48
			zDate = zDate + 1
		}
		if val < int32(min) || val > int32(max) || int32(nextC) != 0 && int32(nextC) != int32(*(*int8)(unsafe.Pointer(zDate))) {
			goto end_getDigits
		}
		*(*int32)(unsafe.Pointer(libc.VaUintptr(&ap))) = val
		zDate = zDate + 1
		cnt = cnt + 1
		zFormat = zFormat + 4
	}
	goto end_getDigits
end_getDigits:
	;
	return cnt
}

func _isAsteriskTerm(tls *libc.TLS, pParse uintptr, pTerm uintptr) (r int32) {
	if int32((*TExpr)(unsafe.Pointer(pTerm)).Fop) == 180 {
		return int32(1)
	}
	if int32((*TExpr)(unsafe.Pointer(pTerm)).Fop) != 142 {
		return 0
	}
	if int32((*TExpr)(unsafe.Pointer((*TExpr)(unsafe.Pointer(pTerm)).FpRight)).Fop) != 180 {
		return 0
	}
	_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+23539, 0)
	return int32(1)
}

func _lowerFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr) {
	var i, n int32
	var z1, z2 uintptr
	_ = argc
	z2 = Xsqlite3_value_text(tls, *(*uintptr)(unsafe.Pointer(argv)))
	n = Xsqlite3_value_bytes(tls, *(*uintptr)(unsafe.Pointer(argv)))
	if z2 != 0 {
		z1 = _contextMalloc(tls, context, int64(n)+1)
		if z1 != 0 {
			i = 0
			for {
				if !(i < n) {
					break
				}
				*(*int8)(unsafe.Pointer(z1 + uintptr(i))) = int8(_sqlite3UpperToLower[uint8(*(*int8)(unsafe.Pointer(z2 + uintptr(i))))])
				goto _1
			_1:
				;
				i = i + 1
			}
			Xsqlite3_result_text(tls, context, z1, n, __ccgo_fp(callbackXsqlite3_free()))
		}
	}
}

func _numericType(tls *libc.TLS, pMem uintptr) (r Tu16) {
	if int32((*TMem)(unsafe.Pointer(pMem)).Fflags)&int32(45) != 0 {
		return uint16(int32((*TMem)(unsafe.Pointer(pMem)).Fflags) & int32(45))
	}
	return _computeNumericType(tls, pMem)
	return uint16(0)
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

func _parseHhMmSs(tls *libc.TLS, zDate uintptr, p uintptr) (r int32) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var ms, rScale float64
	var _ int32
	var _ int32
	var _ int32
	ms = float64(0)
	if _getDigits(tls, zDate, __ccgo_ts+1222, libc.VaList(bp+24, bp, bp+4)) != 2 {
		return int32(1)
	}
	zDate = zDate + 5
	if int32(*(*int8)(unsafe.Pointer(zDate))) == 58 {
		zDate = zDate + 1
		if _getDigits(tls, zDate, __ccgo_ts+1230, libc.VaList(bp+24, bp+8)) != 1 {
			return int32(1)
		}
		zDate = zDate + 2
		if int32(*(*int8)(unsafe.Pointer(zDate))) == 46 && int32(_sqlite3CtypeMap[uint8(*(*int8)(unsafe.Pointer(zDate + 1)))])&4 != 0 {
			rScale = float64(1)
			zDate = zDate + 1
			for int32(_sqlite3CtypeMap[uint8(*(*int8)(unsafe.Pointer(zDate)))])&4 != 0 {
				ms = float64(ms*float64(10)) + float64(*(*int8)(unsafe.Pointer(zDate))) - libc.Float64FromUint8('0')
				rScale = float64(rScale * float64(10))
				zDate = zDate + 1
			}
			ms = ms / rScale
			if ms > float64(0.999) {
				ms = float64(0.999)
			}
		}
	} else {
		*(*int32)(unsafe.Pointer(bp + 8)) = 0
	}
	if *(*int32)(unsafe.Pointer(bp)) == 24 && (*(*int32)(unsafe.Pointer(bp + 4)) != 0 || *(*int32)(unsafe.Pointer(bp + 8)) != 0 || ms != float64(0)) {
		return int32(1)
	}
	(*TDateTime)(unsafe.Pointer(p)).FvalidJD = 0
	libc.SetBitFieldPtr8Uint32(p+44, uint32(0), 0, 0x1)
	(*TDateTime)(unsafe.Pointer(p)).FvalidHMS = int8(1)
	(*TDateTime)(unsafe.Pointer(p)).Fh = *(*int32)(unsafe.Pointer(bp))
	(*TDateTime)(unsafe.Pointer(p)).Fm = *(*int32)(unsafe.Pointer(bp + 4))
	(*TDateTime)(unsafe.Pointer(p)).Fs = float64(*(*int32)(unsafe.Pointer(bp + 8))) + ms
	if _parseTimezone(tls, zDate, p) != 0 {
		return int32(1)
	}
	return 0
}

func _parseTimezone(tls *libc.TLS, zDate uintptr, p uintptr) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var c, sgn int32
	var _ int32
	var _ int32
	sgn = 0
	for int32(_sqlite3CtypeMap[uint8(*(*int8)(unsafe.Pointer(zDate)))])&1 != 0 {
		zDate = zDate + 1
	}
	(*TDateTime)(unsafe.Pointer(p)).Ftz = 0
	c = int32(*(*int8)(unsafe.Pointer(zDate)))
	if c == 45 {
		sgn = -int32(1)
	} else {
		if c == 43 {
			sgn = int32(1)
		} else {
			if c == 90 || c == 122 {
				zDate = zDate + 1
				libc.SetBitFieldPtr8Uint32(p+44, uint32(0), 4, 0x10)
				libc.SetBitFieldPtr8Uint32(p+44, uint32(1), 3, 0x8)
				goto zulu_time
			} else {
				return libc.BoolInt32(c != 0)
			}
		}
	}
	zDate = zDate + 1
	if _getDigits(tls, zDate, __ccgo_ts+1214, libc.VaList(bp+16, bp, bp+4)) != 2 {
		return int32(1)
	}
	zDate = zDate + 5
	(*TDateTime)(unsafe.Pointer(p)).Ftz = sgn * (*(*int32)(unsafe.Pointer(bp + 4)) + *(*int32)(unsafe.Pointer(bp))*60)
	if (*TDateTime)(unsafe.Pointer(p)).Ftz == 0 {
		libc.SetBitFieldPtr8Uint32(p+44, uint32(0), 4, 0x10)
		libc.SetBitFieldPtr8Uint32(p+44, uint32(1), 3, 0x8)
	}
	goto zulu_time
zulu_time:
	;
	for int32(_sqlite3CtypeMap[uint8(*(*int8)(unsafe.Pointer(zDate)))])&1 != 0 {
		zDate = zDate + 1
	}
	return libc.BoolInt32(int32(*(*int8)(unsafe.Pointer(zDate))) != 0)
}

func _parseYyyyMmDd(tls *libc.TLS, zDate uintptr, p uintptr) (r int32) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var mxD, neg, v1 int32
	var _ int32
	var _ int32
	var _ int32
	if int32(*(*int8)(unsafe.Pointer(zDate))) == 45 {
		zDate = zDate + 1
		neg = int32(1)
	} else {
		neg = 0
	}
	if _getDigits(tls, zDate, __ccgo_ts+1234, libc.VaList(bp+24, bp, bp+4, bp+8)) != 3 {
		return int32(1)
	}
	zDate = zDate + 10
	for int32(_sqlite3CtypeMap[uint8(*(*int8)(unsafe.Pointer(zDate)))])&1 != 0 || int32('T') == int32(*(*Tu8)(unsafe.Pointer(zDate))) {
		zDate = zDate + 1
	}
	if _parseHhMmSs(tls, zDate, p) == 0 {
		if (*TDateTime)(unsafe.Pointer(p)).Fh == 24 {
			mxD = _daysOfMonth(tls, *(*int32)(unsafe.Pointer(bp)), *(*int32)(unsafe.Pointer(bp + 4)))
			(*TDateTime)(unsafe.Pointer(p)).Fh = 0
			*(*int32)(unsafe.Pointer(bp + 8)) = *(*int32)(unsafe.Pointer(bp + 8)) + 1
			if *(*int32)(unsafe.Pointer(bp + 8)) > mxD {
				*(*int32)(unsafe.Pointer(bp + 8)) = *(*int32)(unsafe.Pointer(bp + 8)) - mxD
				*(*int32)(unsafe.Pointer(bp + 4)) = *(*int32)(unsafe.Pointer(bp + 4)) + 1
				if *(*int32)(unsafe.Pointer(bp + 4)) > 12 {
					*(*int32)(unsafe.Pointer(bp + 4)) = int32(1)
					*(*int32)(unsafe.Pointer(bp)) = *(*int32)(unsafe.Pointer(bp)) + 1
				}
			}
		}
	} else {
		if int32(*(*int8)(unsafe.Pointer(zDate))) == 0 {
			(*TDateTime)(unsafe.Pointer(p)).FvalidHMS = 0
		} else {
			return int32(1)
		}
	}
	(*TDateTime)(unsafe.Pointer(p)).FvalidJD = 0
	(*TDateTime)(unsafe.Pointer(p)).FvalidYMD = int8(1)
	if neg != 0 {
		v1 = -*(*int32)(unsafe.Pointer(bp))
	} else {
		v1 = *(*int32)(unsafe.Pointer(bp))
	}
	(*TDateTime)(unsafe.Pointer(p)).FY = v1
	(*TDateTime)(unsafe.Pointer(p)).FM = *(*int32)(unsafe.Pointer(bp + 4))
	(*TDateTime)(unsafe.Pointer(p)).FD = *(*int32)(unsafe.Pointer(bp + 8))
	_computeFloor(tls, p)
	if (*TDateTime)(unsafe.Pointer(p)).Ftz != 0 {
		_computeJD(tls, p)
	}
	return 0
}

func _rtreeRename(tls *libc.TLS, pVtab uintptr, zNewName uintptr) (r int32) {
	bp := tls.Alloc(80)
	defer tls.Free(80)
	var pRtree, zSql uintptr
	var rc int32
	pRtree = pVtab
	rc = int32(SQLITE_NOMEM)
	zSql = Xsqlite3_mprintf(tls, __ccgo_ts+28629, libc.VaList(bp+8, (*TRtree)(unsafe.Pointer(pRtree)).FzDb, (*TRtree)(unsafe.Pointer(pRtree)).FzName, zNewName, (*TRtree)(unsafe.Pointer(pRtree)).FzDb, (*TRtree)(unsafe.Pointer(pRtree)).FzName, zNewName, (*TRtree)(unsafe.Pointer(pRtree)).FzDb, (*TRtree)(unsafe.Pointer(pRtree)).FzName, zNewName))
	if zSql != 0 {
		_nodeBlobReset(tls, pRtree)
		rc = _sqlite3_exec__ccgo_gp(tls, (*TRtree)(unsafe.Pointer(pRtree)).Fdb, zSql, uintptr(0), uintptr(0), nil)
		Xsqlite3_free(tls, zSql)
	}
	return rc
}

func _setPragmaResultColumnNames(tls *libc.TLS, v uintptr, pPragma uintptr) {
	var i, j, v1 int32
	var n Tu8
	n = (*TPragmaName)(unsafe.Pointer(pPragma)).FnPragCName
	if int32(n) == 0 {
		v1 = int32(1)
	} else {
		v1 = int32(n)
	}
	_sqlite3VdbeSetNumCols(tls, v, v1)
	if int32(n) == 0 {
		_sqlite3VdbeSetColName(tls, v, 0, COLNAME_NAME, (*TPragmaName)(unsafe.Pointer(pPragma)).FzName, uintptr(0))
	} else {
		i = 0
		j = int32((*TPragmaName)(unsafe.Pointer(pPragma)).FiPragCName)
		for {
			if !(i < int32(n)) {
				break
			}
			_sqlite3VdbeSetColName(tls, v, i, COLNAME_NAME, _pragCName[j], uintptr(0))
			goto _2
		_2:
			;
			i = i + 1
			j = j + 1
		}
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

func _sqlite3CodeRowTrigger(tls *libc.TLS, pParse uintptr, pTrigger uintptr, op int32, pChanges uintptr, tr_tm int32, pTab uintptr, reg int32, orconf int32, ignoreJump int32) {
	var p uintptr
	p = pTrigger
	for {
		if !(p != 0) {
			break
		}
		if (int32((*TTrigger)(unsafe.Pointer(p)).Fop) == op || (*TTrigger)(unsafe.Pointer(p)).FbReturning != 0 && int32((*TTrigger)(unsafe.Pointer(p)).Fop) == 128 && op == 130) && int32((*TTrigger)(unsafe.Pointer(p)).Ftr_tm) == tr_tm && _checkColumnOverlap(tls, (*TTrigger)(unsafe.Pointer(p)).FpColumns, pChanges) != 0 {
			if !((*TTrigger)(unsafe.Pointer(p)).FbReturning != 0) {
				_sqlite3CodeRowTriggerDirect(tls, pParse, p, pTab, reg, orconf, ignoreJump)
			} else {
				if (*TParse)(unsafe.Pointer(pParse)).FpToplevel == 0 {
					_codeReturningTrigger(tls, pParse, p, pTab, reg)
				}
			}
		}
		goto _1
	_1:
		;
		p = (*TTrigger)(unsafe.Pointer(p)).FpNext
	}
}

func _sqlite3CorruptError(tls *libc.TLS, lineno int32) (r int32) {
	return _sqlite3ReportError(tls, int32(SQLITE_CORRUPT), lineno, __ccgo_ts+27312)
}

func _sqlite3Expr(tls *libc.TLS, db uintptr, op int32, zToken uintptr) (r uintptr) {
	var x TToken
	x.Fz = zToken
	x.Fn = uint32(_sqlite3Strlen30(tls, zToken))
	return _sqlite3ExprAlloc(tls, db, op, unsafe.Pointer(&x), 0)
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

func _sqlite3Fts5GetVarint32(tls *libc.TLS, p uintptr, v unsafe.Pointer) (r int32) {
	var a, b Tu32
	var n Tu8
	var v64 Tu64
	a = uint32(*(*uint8)(unsafe.Pointer(p)))
	if !(a&uint32(128) != 0) {
		*(*Tu32)(v) = a
		return int32(1)
	}
	p = p + 1
	b = uint32(*(*uint8)(unsafe.Pointer(p)))
	if !(b&uint32(128) != 0) {
		a = a & 127
		a = a << 7
		*(*Tu32)(v) = a | b
		return int32(2)
	}
	p = p + 1
	a = a << 14
	a = a | uint32(*(*uint8)(unsafe.Pointer(p)))
	if !(a&uint32(128) != 0) {
		a = a & uint32(2080895)
		b = b & 127
		b = b << 7
		*(*Tu32)(v) = a | b
		return int32(3)
	}
	p = p - 2
	n = _sqlite3Fts5GetVarint(tls, unsafe.Pointer(p), unsafe.Pointer(&v64))
	*(*Tu32)(v) = uint32(v64) & 2147483647
	return int32(n)
	return r
}

func _sqlite3LogEstAdd(tls *libc.TLS, a TLogEst, b TLogEst) (r TLogEst) {
	if int32(a) >= int32(b) {
		if int32(a) > int32(b)+49 {
			return a
		}
		if int32(a) > int32(b)+31 {
			return int16(int32(a) + 1)
		}
		return int16(int32(a) + int32(_x[int32(a)-int32(b)]))
	} else {
		if int32(b) > int32(a)+49 {
			return b
		}
		if int32(b) > int32(a)+31 {
			return int16(int32(b) + 1)
		}
		return int16(int32(b) + int32(_x[int32(b)-int32(a)]))
	}
	return r
}

func _sqlite3MisuseError(tls *libc.TLS, lineno int32) (r int32) {
	return _sqlite3ReportError(tls, int32(SQLITE_MISUSE), lineno, __ccgo_ts+27332)
}

func _sqlite3OpenSchemaTable(tls *libc.TLS, p uintptr, iDb int32) {
	var v uintptr
	v = _sqlite3GetVdbe(tls, p)
	_sqlite3TableLock(tls, p, iDb, uint32(SCHEMA_ROOT), uint8(1), __ccgo_ts+7196)
	_sqlite3VdbeAddOp4Int(tls, v, int32(OP_OpenWrite), 0, int32(SCHEMA_ROOT), iDb, int32(5))
	if (*TParse)(unsafe.Pointer(p)).FnTab == 0 {
		(*TParse)(unsafe.Pointer(p)).FnTab = int32(1)
	}
}

func _sqlite3QuoteValue(tls *libc.TLS, pStr uintptr, pValue uintptr, bEscape int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var i int32
	var nBlob Ti64
	var zArg, zBlob, zText, v2 uintptr
	switch Xsqlite3_value_type(tls, pValue) {
	case int32(SQLITE_FLOAT):
		Xsqlite3_str_appendf(tls, pStr, __ccgo_ts+17503, libc.VaList(bp+8, Xsqlite3_value_double(tls, pValue)))
	case int32(SQLITE_INTEGER):
		Xsqlite3_str_appendf(tls, pStr, __ccgo_ts+1491, libc.VaList(bp+8, Xsqlite3_value_int64(tls, pValue)))
	case int32(SQLITE_BLOB):
		zBlob = Xsqlite3_value_blob(tls, pValue)
		nBlob = int64(Xsqlite3_value_bytes(tls, pValue))
		_sqlite3StrAccumEnlarge(tls, pStr, nBlob*2+4)
		if int32((*TStrAccum)(unsafe.Pointer(pStr)).FaccError) == 0 {
			zText = (*TStrAccum)(unsafe.Pointer(pStr)).FzText
			i = 0
			for {
				if !(int64(i) < nBlob) {
					break
				}
				*(*int8)(unsafe.Pointer(zText + uintptr(i*2+2))) = _hexdigits[int32(*(*int8)(unsafe.Pointer(zBlob + uintptr(i))))>>4&15]
				*(*int8)(unsafe.Pointer(zText + uintptr(i*2+3))) = _hexdigits[int32(*(*int8)(unsafe.Pointer(zBlob + uintptr(i))))&15]
				goto _1
			_1:
				;
				i = i + 1
			}
			*(*int8)(unsafe.Pointer(zText + uintptr(nBlob*2+2))) = int8('\'')
			*(*int8)(unsafe.Pointer(zText + uintptr(nBlob*2+3))) = int8('\000')
			*(*int8)(unsafe.Pointer(zText)) = int8('X')
			*(*int8)(unsafe.Pointer(zText + 1)) = int8('\'')
			(*TStrAccum)(unsafe.Pointer(pStr)).FnChar = uint32(nBlob*2 + 3)
		}
	case int32(SQLITE_TEXT):
		zArg = Xsqlite3_value_text(tls, pValue)
		if bEscape != 0 {
			v2 = __ccgo_ts + 17511
		} else {
			v2 = __ccgo_ts + 12869
		}
		Xsqlite3_str_appendf(tls, pStr, v2, libc.VaList(bp+8, zArg))
	default:
		Xsqlite3_str_append(tls, pStr, __ccgo_ts+1744, int32(4))
		break
	}
}

func _sqlite3StringToId(tls *libc.TLS, p uintptr) {
	if int32((*TExpr)(unsafe.Pointer(p)).Fop) == 118 {
		(*TExpr)(unsafe.Pointer(p)).Fop = uint8(TK_ID)
	} else {
		if int32((*TExpr)(unsafe.Pointer(p)).Fop) == 114 && int32((*TExpr)(unsafe.Pointer((*TExpr)(unsafe.Pointer(p)).FpLeft)).Fop) == 118 {
			(*TExpr)(unsafe.Pointer((*TExpr)(unsafe.Pointer(p)).FpLeft)).Fop = uint8(TK_ID)
		}
	}
}

func _sqlite3Strlen30(tls *libc.TLS, z uintptr) (r int32) {
	if z == 0 {
		return 0
	}
	return int32(0x3fffffff) & int32(libc.Xstrlen(tls, z))
}

func _sqlite3TwoPartName(tls *libc.TLS, pParse uintptr, pName1 uintptr, pName2 uintptr, pUnqual unsafe.Pointer) (r int32) {
	var db uintptr
	var iDb int32
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	if (*TToken)(unsafe.Pointer(pName2)).Fn > 0 {
		bp := tls.Alloc(16)
		defer tls.Free(16)
		if (*Tsqlite3)(unsafe.Pointer(db)).Finit1.Fbusy != 0 {
			_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+14667, 0)
			return -int32(1)
		}
		*(*uintptr)(pUnqual) = pName2
		iDb = _sqlite3FindDb(tls, db, unsafe.Pointer(pName1))
		if iDb < 0 {
			_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+14684, libc.VaList(bp+8, pName1))
			return -int32(1)
		}
	} else {
		iDb = int32((*Tsqlite3)(unsafe.Pointer(db)).Finit1.FiDb)
		*(*uintptr)(pUnqual) = pName1
	}
	return iDb
}

func _sqlite3ValueApplyAffinity(tls *libc.TLS, pVal uintptr, affinity Tu8, enc Tu8) {
	_applyAffinity(tls, pVal, int8(affinity), enc)
}

func _sqlite3VdbeMemIntegerify(tls *libc.TLS, pMem uintptr) (r int32) {
	*(*Ti64)(unsafe.Pointer(pMem)) = _sqlite3VdbeIntValue(tls, pMem)
	(*TMem)(unsafe.Pointer(pMem)).Fflags = uint16(int32((*TMem)(unsafe.Pointer(pMem)).Fflags)&int32(-3520) | 4)
	return SQLITE_OK
}

func _sqlite3VdbeMemRealify(tls *libc.TLS, pMem uintptr) (r int32) {
	*(*float64)(unsafe.Pointer(pMem)) = _sqlite3VdbeRealValue(tls, pMem)
	(*TMem)(unsafe.Pointer(pMem)).Fflags = uint16(int32((*TMem)(unsafe.Pointer(pMem)).Fflags)&int32(-3520) | 8)
	return SQLITE_OK
}

func _sqlite3VdbeMemSetZeroBlob(tls *libc.TLS, pMem uintptr, n int32) {
	_sqlite3VdbeMemRelease(tls, pMem)
	(*TMem)(unsafe.Pointer(pMem)).Fflags = uint16(1040)
	(*TMem)(unsafe.Pointer(pMem)).Fn = 0
	if n < 0 {
		n = 0
	}
	*(*int32)(unsafe.Pointer(&(*TMem)(unsafe.Pointer(pMem)).Fu)) = n
	(*TMem)(unsafe.Pointer(pMem)).Fenc = uint8(SQLITE_UTF8)
	(*TMem)(unsafe.Pointer(pMem)).Fz = uintptr(0)
}

func _upperFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr) {
	var i, n int32
	var z1, z2 uintptr
	_ = argc
	z2 = Xsqlite3_value_text(tls, *(*uintptr)(unsafe.Pointer(argv)))
	n = Xsqlite3_value_bytes(tls, *(*uintptr)(unsafe.Pointer(argv)))
	if z2 != 0 {
		z1 = _contextMalloc(tls, context, int64(n)+1)
		if z1 != 0 {
			i = 0
			for {
				if !(i < n) {
					break
				}
				*(*int8)(unsafe.Pointer(z1 + uintptr(i))) = int8(int32(*(*int8)(unsafe.Pointer(z2 + uintptr(i)))) & ^(int32(_sqlite3CtypeMap[uint8(*(*int8)(unsafe.Pointer(z2 + uintptr(i))))]) & int32(32)))
				goto _1
			_1:
				;
				i = i + 1
			}
			Xsqlite3_result_text(tls, context, z1, n, __ccgo_fp(callbackXsqlite3_free()))
		}
	}
}

func _whereRangeAdjust(tls *libc.TLS, pTerm uintptr, nNew TLogEst) (r TLogEst) {
	var nRet TLogEst
	nRet = nNew
	if pTerm != 0 {
		if int32((*TWhereTerm)(unsafe.Pointer(pTerm)).FtruthProb) <= 0 {
			nRet = int16(int32(nRet) + int32((*TWhereTerm)(unsafe.Pointer(pTerm)).FtruthProb))
		} else {
			if int32((*TWhereTerm)(unsafe.Pointer(pTerm)).FwtFlags)&128 == 0 {
				nRet = int16(int32(nRet) - int32(20))
			}
		}
	}
	return nRet
}

func _winFullPathname(tls *libc.TLS, pVfs uintptr, zRelative uintptr, nFull int32, zFull uintptr) (r int32) {
	var pMutex uintptr
	var rc int32
	pMutex = _sqlite3MutexAlloc(tls, int32(SQLITE_MUTEX_STATIC_VFS1))
	Xsqlite3_mutex_enter(tls, pMutex)
	rc = _winFullPathnameNoMutex(tls, pVfs, zRelative, nFull, zFull)
	Xsqlite3_mutex_leave(tls, pMutex)
	return rc
}

func _zeroblobFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr) {
	var n Ti64
	var rc int32
	_ = argc
	n = Xsqlite3_value_int64(tls, *(*uintptr)(unsafe.Pointer(argv)))
	if n < 0 {
		n = 0
	}
	rc = Xsqlite3_result_zeroblob64(tls, context, uint64(n))
	if rc != 0 {
		Xsqlite3_result_error_code(tls, context, rc)
	}
}

type byte = Tbyte

func _parseDateOrTime(tls *libc.TLS, context uintptr, zDate uintptr, p uintptr) (r1 int32) {
	var r float64
	if _parseYyyyMmDd(tls, zDate, p) == 0 {
		return 0
	} else {
		if _parseHhMmSs(tls, zDate, p) == 0 {
			return 0
		} else {
			if _sqlite3StrICmp(tls, zDate, __ccgo_ts+1246) == 0 && _sqlite3NotPureFunc(tls, context) != 0 {
				return _setDateTimeToCurrent(tls, context, p)
			} else {
				if _sqlite3AtoF(tls, zDate, unsafe.Pointer(&r)) > 0 {
					_setRawDateNumber(tls, p, r)
					return 0
				} else {
					if (_sqlite3StrICmp(tls, zDate, __ccgo_ts+1250) == 0 || _sqlite3StrICmp(tls, zDate, __ccgo_ts+1257) == 0) && _sqlite3NotPureFunc(tls, context) != 0 {
						libc.SetBitFieldPtr8Uint32(p+44, uint32(1), 2, 0x4)
						return _setDateTimeToCurrent(tls, context, p)
					}
				}
			}
		}
	}
	return int32(1)
}

type Ttm = struct {
	Ftm_sec   int32
	Ftm_min   int32
	Ftm_hour  int32
	Ftm_mday  int32
	Ftm_mon   int32
	Ftm_year  int32
	Ftm_wday  int32
	Ftm_yday  int32
	Ftm_isdst int32
}

type TReturning = struct {
	FpParse    uintptr
	FpReturnEL uintptr
	FretTrig   TTrigger
	FretTStep  TTriggerStep
	FiRetCur   int32
	FnRetCol   int32
	FiRetReg   int32
	FzName     [40]int8
}

func _autoAdjustDate(tls *libc.TLS, p uintptr) {
	var r float64
	if !(int32(uint32(*(*uint8)(unsafe.Pointer(p + 44))&0x1>>0)) != 0) || (*TDateTime)(unsafe.Pointer(p)).FvalidJD != 0 {
		libc.SetBitFieldPtr8Uint32(p+44, uint32(0), 0, 0x1)
	} else {
		if (*TDateTime)(unsafe.Pointer(p)).Fs >= float64(int64(-210866760000)) && (*TDateTime)(unsafe.Pointer(p)).Fs <= float64(int64(253402300799)) {
			r = float64((*TDateTime)(unsafe.Pointer(p)).Fs*float64(1000)) + float64(2.1086676e+14)
			_clearYMD_HMS_TZ(tls, unsafe.Pointer(p))
			(*TDateTime)(unsafe.Pointer(p)).FiJD = int64(r + libc.Float64FromFloat64(0.5))
			(*TDateTime)(unsafe.Pointer(p)).FvalidJD = int8(1)
			libc.SetBitFieldPtr8Uint32(p+44, uint32(0), 0, 0x1)
		}
	}
}

func _clearYMD_HMS_TZ(tls *libc.TLS, p unsafe.Pointer) {
	*(*int8)(unsafe.Add(p, 41)) = 0
	*(*int8)(unsafe.Add(p, 42)) = 0
	*(*int32)(unsafe.Add(p, 28)) = 0
}

func _computeFloor(tls *libc.TLS, p uintptr) {
	var mxD, v1 int32
	mxD = _daysOfMonth(tls, (*TDateTime)(unsafe.Pointer(p)).FY, (*TDateTime)(unsafe.Pointer(p)).FM)
	if (*TDateTime)(unsafe.Pointer(p)).FD > mxD {
		v1 = (*TDateTime)(unsafe.Pointer(p)).FD - mxD
	} else {
		v1 = 0
	}
	(*TDateTime)(unsafe.Pointer(p)).FnFloor = int8(v1)
}

func _computeHMS(tls *libc.TLS, p uintptr) {
	var day_min, day_ms int32
	if (*TDateTime)(unsafe.Pointer(p)).FvalidHMS != 0 {
		return
	}
	_computeJD(tls, p)
	day_ms = int32(((*TDateTime)(unsafe.Pointer(p)).FiJD + int64(43200000)) % int64(86400000))
	(*TDateTime)(unsafe.Pointer(p)).Fs = float64(day_ms%int32(60000)) / float64(1000)
	day_min = day_ms / 60000
	(*TDateTime)(unsafe.Pointer(p)).Fm = day_min % 60
	(*TDateTime)(unsafe.Pointer(p)).Fh = day_min / 60
	libc.SetBitFieldPtr8Uint32(p+44, uint32(0), 0, 0x1)
	(*TDateTime)(unsafe.Pointer(p)).FvalidHMS = int8(1)
}

func _computeJD(tls *libc.TLS, p uintptr) {
	var A, B, D, M, X1, X2, Y int32
	if (*TDateTime)(unsafe.Pointer(p)).FvalidJD != 0 {
		return
	}
	if (*TDateTime)(unsafe.Pointer(p)).FvalidYMD != 0 {
		Y = (*TDateTime)(unsafe.Pointer(p)).FY
		M = (*TDateTime)(unsafe.Pointer(p)).FM
		D = (*TDateTime)(unsafe.Pointer(p)).FD
	} else {
		Y = int32(2000)
		M = int32(1)
		D = int32(1)
		if (*TDateTime)(unsafe.Pointer(p)).FvalidHMS != 0 && (*TDateTime)(unsafe.Pointer(p)).Fh == 24 {
			(*TDateTime)(unsafe.Pointer(p)).Fh = 0
			D = int32(2)
		}
	}
	if Y < -int32(4713) || Y > 9999 || int32(uint32(*(*uint8)(unsafe.Pointer(p + 44))&0x1>>0)) != 0 {
		_datetimeError(tls, p)
		return
	}
	if M <= 2 {
		Y = Y - 1
		M = M + 12
	}
	A = (Y + 4800) / 100
	B = int32(38) - A + A/4
	X1 = int32(36525) * (Y + 4716) / 100
	X2 = int32(306001) * (M + 1) / 10000
	(*TDateTime)(unsafe.Pointer(p)).FiJD = int64(float64((float64(X1+X2+D+B) - libc.Float64FromFloat64(1524.5)) * libc.Float64FromInt32(86400000)))
	(*TDateTime)(unsafe.Pointer(p)).FvalidJD = int8(1)
	if (*TDateTime)(unsafe.Pointer(p)).FvalidHMS != 0 {
		*(*Tsqlite3_int64)(unsafe.Pointer(p)) += int64((*TDateTime)(unsafe.Pointer(p)).Fh*3600000+(*TDateTime)(unsafe.Pointer(p)).Fm*60000) + int64(float64((*TDateTime)(unsafe.Pointer(p)).Fs*libc.Float64FromInt32(1000))+libc.Float64FromFloat64(0.5))
		if (*TDateTime)(unsafe.Pointer(p)).Ftz != 0 {
			*(*Tsqlite3_int64)(unsafe.Pointer(p)) -= int64((*TDateTime)(unsafe.Pointer(p)).Ftz * 60000)
			(*TDateTime)(unsafe.Pointer(p)).FvalidYMD = 0
			(*TDateTime)(unsafe.Pointer(p)).FvalidHMS = 0
			(*TDateTime)(unsafe.Pointer(p)).Ftz = 0
			libc.SetBitFieldPtr8Uint32(p+44, uint32(1), 3, 0x8)
			libc.SetBitFieldPtr8Uint32(p+44, uint32(0), 4, 0x10)
		}
	}
}

func _computeYMD(tls *libc.TLS, p uintptr) {
	var A, B, C, D, E, X1, Z, alpha, v1 int32
	if (*TDateTime)(unsafe.Pointer(p)).FvalidYMD != 0 {
		return
	}
	if !((*TDateTime)(unsafe.Pointer(p)).FvalidJD != 0) {
		(*TDateTime)(unsafe.Pointer(p)).FY = int32(2000)
		(*TDateTime)(unsafe.Pointer(p)).FM = int32(1)
		(*TDateTime)(unsafe.Pointer(p)).FD = int32(1)
	} else {
		if !(_validJulianDay(tls, (*TDateTime)(unsafe.Pointer(p)).FiJD) != 0) {
			_datetimeError(tls, p)
			return
		} else {
			Z = int32(((*TDateTime)(unsafe.Pointer(p)).FiJD + int64(43200000)) / int64(86400000))
			alpha = int32((float64(Z)+libc.Float64FromFloat64(32044.75))/libc.Float64FromFloat64(36524.25)) - 52
			A = Z + 1 + alpha - (alpha+100)/4 + 25
			B = A + 1524
			C = int32((float64(B) - libc.Float64FromFloat64(122.1)) / libc.Float64FromFloat64(365.25))
			D = int32(36525) * (C & 32767) / 100
			E = int32(float64(B-D) / libc.Float64FromFloat64(30.6001))
			X1 = int32(float64(libc.Float64FromFloat64(30.6001) * float64(E)))
			(*TDateTime)(unsafe.Pointer(p)).FD = B - D - X1
			if E < 14 {
				v1 = E - 1
			} else {
				v1 = E - 13
			}
			(*TDateTime)(unsafe.Pointer(p)).FM = v1
			if (*TDateTime)(unsafe.Pointer(p)).FM > 2 {
				v1 = C - 4716
			} else {
				v1 = C - 4715
			}
			(*TDateTime)(unsafe.Pointer(p)).FY = v1
		}
	}
	(*TDateTime)(unsafe.Pointer(p)).FvalidYMD = int8(1)
}

func _datetimeFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr) {
	bp := tls.Alloc(80)
	defer tls.Free(80)
	var Y, n, s int32
	var _ TDateTime
	var _ [32]int8
	if _isDate(tls, context, argc, argv, bp) == 0 {
		_computeYMD_HMS(tls, bp)
		Y = (*(*TDateTime)(unsafe.Pointer(bp))).FY
		if Y < 0 {
			Y = -Y
		}
		(*(*[32]int8)(unsafe.Pointer(bp + 48)))[int32(1)] = int8(int32('0') + Y/1000%10)
		(*(*[32]int8)(unsafe.Pointer(bp + 48)))[int32(2)] = int8(int32('0') + Y/100%10)
		(*(*[32]int8)(unsafe.Pointer(bp + 48)))[int32(3)] = int8(int32('0') + Y/10%10)
		(*(*[32]int8)(unsafe.Pointer(bp + 48)))[int32(4)] = int8(int32('0') + Y%10)
		(*(*[32]int8)(unsafe.Pointer(bp + 48)))[int32(5)] = int8('-')
		(*(*[32]int8)(unsafe.Pointer(bp + 48)))[int32(6)] = int8(int32('0') + (*(*TDateTime)(unsafe.Pointer(bp))).FM/10%10)
		(*(*[32]int8)(unsafe.Pointer(bp + 48)))[int32(7)] = int8(int32('0') + (*(*TDateTime)(unsafe.Pointer(bp))).FM%10)
		(*(*[32]int8)(unsafe.Pointer(bp + 48)))[int32(8)] = int8('-')
		(*(*[32]int8)(unsafe.Pointer(bp + 48)))[int32(9)] = int8(int32('0') + (*(*TDateTime)(unsafe.Pointer(bp))).FD/10%10)
		(*(*[32]int8)(unsafe.Pointer(bp + 48)))[int32(10)] = int8(int32('0') + (*(*TDateTime)(unsafe.Pointer(bp))).FD%10)
		(*(*[32]int8)(unsafe.Pointer(bp + 48)))[int32(11)] = int8(' ')
		(*(*[32]int8)(unsafe.Pointer(bp + 48)))[int32(12)] = int8(int32('0') + (*(*TDateTime)(unsafe.Pointer(bp))).Fh/10%10)
		(*(*[32]int8)(unsafe.Pointer(bp + 48)))[int32(13)] = int8(int32('0') + (*(*TDateTime)(unsafe.Pointer(bp))).Fh%10)
		(*(*[32]int8)(unsafe.Pointer(bp + 48)))[int32(14)] = int8(':')
		(*(*[32]int8)(unsafe.Pointer(bp + 48)))[int32(15)] = int8(int32('0') + (*(*TDateTime)(unsafe.Pointer(bp))).Fm/10%10)
		(*(*[32]int8)(unsafe.Pointer(bp + 48)))[int32(16)] = int8(int32('0') + (*(*TDateTime)(unsafe.Pointer(bp))).Fm%10)
		(*(*[32]int8)(unsafe.Pointer(bp + 48)))[int32(17)] = int8(':')
		if int32(uint32(*(*uint8)(unsafe.Pointer(bp + 44))&0x4>>2)) != 0 {
			s = int32(float64(libc.Float64FromFloat64(1000)*(*(*TDateTime)(unsafe.Pointer(bp))).Fs) + libc.Float64FromFloat64(0.5))
			(*(*[32]int8)(unsafe.Pointer(bp + 48)))[int32(18)] = int8(int32('0') + s/10000%10)
			(*(*[32]int8)(unsafe.Pointer(bp + 48)))[int32(19)] = int8(int32('0') + s/1000%10)
			(*(*[32]int8)(unsafe.Pointer(bp + 48)))[int32(20)] = int8('.')
			(*(*[32]int8)(unsafe.Pointer(bp + 48)))[int32(21)] = int8(int32('0') + s/100%10)
			(*(*[32]int8)(unsafe.Pointer(bp + 48)))[int32(22)] = int8(int32('0') + s/10%10)
			(*(*[32]int8)(unsafe.Pointer(bp + 48)))[int32(23)] = int8(int32('0') + s%10)
			(*(*[32]int8)(unsafe.Pointer(bp + 48)))[int32(24)] = 0
			n = int32(24)
		} else {
			s = int32((*(*TDateTime)(unsafe.Pointer(bp))).Fs)
			(*(*[32]int8)(unsafe.Pointer(bp + 48)))[int32(18)] = int8(int32('0') + s/10%10)
			(*(*[32]int8)(unsafe.Pointer(bp + 48)))[int32(19)] = int8(int32('0') + s%10)
			(*(*[32]int8)(unsafe.Pointer(bp + 48)))[int32(20)] = 0
			n = int32(20)
		}
		if (*(*TDateTime)(unsafe.Pointer(bp))).FY < 0 {
			(*(*[32]int8)(unsafe.Pointer(bp + 48)))[0] = int8('-')
			Xsqlite3_result_text(tls, context, bp+48, n, uintptr(18446744073709551615))
		} else {
			Xsqlite3_result_text(tls, context, bp+48+1, n-1, uintptr(18446744073709551615))
		}
	}
}

func _daysAfterJan01(tls *libc.TLS, pDate unsafe.Pointer) (r int32) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var _ TDateTime
	*(*TDateTime)(unsafe.Pointer(bp)) = *(*TDateTime)(pDate)
	(*(*TDateTime)(unsafe.Pointer(bp))).FvalidJD = 0
	(*(*TDateTime)(unsafe.Pointer(bp))).FM = int32(1)
	(*(*TDateTime)(unsafe.Pointer(bp))).FD = int32(1)
	_computeJD(tls, bp)
	return int32((*(*Tsqlite3_int64)(pDate) - (*(*TDateTime)(unsafe.Pointer(bp))).FiJD + int64(43200000)) / int64(86400000))
}

func _setDateTimeToCurrent(tls *libc.TLS, context uintptr, p uintptr) (r int32) {
	(*TDateTime)(unsafe.Pointer(p)).FiJD = _sqlite3StmtCurrentTime(tls, context)
	if (*TDateTime)(unsafe.Pointer(p)).FiJD > 0 {
		(*TDateTime)(unsafe.Pointer(p)).FvalidJD = int8(1)
		libc.SetBitFieldPtr8Uint32(p+44, uint32(1), 3, 0x8)
		libc.SetBitFieldPtr8Uint32(p+44, uint32(0), 4, 0x10)
		_clearYMD_HMS_TZ(tls, unsafe.Pointer(p))
		return 0
	} else {
		return int32(1)
	}
	return r
}

func _setRawDateNumber(tls *libc.TLS, p uintptr, r float64) {
	(*TDateTime)(unsafe.Pointer(p)).Fs = r
	libc.SetBitFieldPtr8Uint32(p+44, uint32(1), 0, 0x1)
	if r >= float64(0) && r < float64(5.3734845e+06) {
		(*TDateTime)(unsafe.Pointer(p)).FiJD = int64(float64(r*libc.Float64FromFloat64(8.64e+07)) + libc.Float64FromFloat64(0.5))
		(*TDateTime)(unsafe.Pointer(p)).FvalidJD = int8(1)
	}
}

func _timeFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr) {
	bp := tls.Alloc(64)
	defer tls.Free(64)
	var n, s int32
	var _ TDateTime
	var _ [16]int8
	if _isDate(tls, context, argc, argv, bp) == 0 {
		_computeHMS(tls, bp)
		(*(*[16]int8)(unsafe.Pointer(bp + 48)))[0] = int8(int32('0') + (*(*TDateTime)(unsafe.Pointer(bp))).Fh/10%10)
		(*(*[16]int8)(unsafe.Pointer(bp + 48)))[int32(1)] = int8(int32('0') + (*(*TDateTime)(unsafe.Pointer(bp))).Fh%10)
		(*(*[16]int8)(unsafe.Pointer(bp + 48)))[int32(2)] = int8(':')
		(*(*[16]int8)(unsafe.Pointer(bp + 48)))[int32(3)] = int8(int32('0') + (*(*TDateTime)(unsafe.Pointer(bp))).Fm/10%10)
		(*(*[16]int8)(unsafe.Pointer(bp + 48)))[int32(4)] = int8(int32('0') + (*(*TDateTime)(unsafe.Pointer(bp))).Fm%10)
		(*(*[16]int8)(unsafe.Pointer(bp + 48)))[int32(5)] = int8(':')
		if int32(uint32(*(*uint8)(unsafe.Pointer(bp + 44))&0x4>>2)) != 0 {
			s = int32(float64(libc.Float64FromFloat64(1000)*(*(*TDateTime)(unsafe.Pointer(bp))).Fs) + libc.Float64FromFloat64(0.5))
			(*(*[16]int8)(unsafe.Pointer(bp + 48)))[int32(6)] = int8(int32('0') + s/10000%10)
			(*(*[16]int8)(unsafe.Pointer(bp + 48)))[int32(7)] = int8(int32('0') + s/1000%10)
			(*(*[16]int8)(unsafe.Pointer(bp + 48)))[int32(8)] = int8('.')
			(*(*[16]int8)(unsafe.Pointer(bp + 48)))[int32(9)] = int8(int32('0') + s/100%10)
			(*(*[16]int8)(unsafe.Pointer(bp + 48)))[int32(10)] = int8(int32('0') + s/10%10)
			(*(*[16]int8)(unsafe.Pointer(bp + 48)))[int32(11)] = int8(int32('0') + s%10)
			(*(*[16]int8)(unsafe.Pointer(bp + 48)))[int32(12)] = 0
			n = int32(12)
		} else {
			s = int32((*(*TDateTime)(unsafe.Pointer(bp))).Fs)
			(*(*[16]int8)(unsafe.Pointer(bp + 48)))[int32(6)] = int8(int32('0') + s/10%10)
			(*(*[16]int8)(unsafe.Pointer(bp + 48)))[int32(7)] = int8(int32('0') + s%10)
			(*(*[16]int8)(unsafe.Pointer(bp + 48)))[int32(8)] = 0
			n = int32(8)
		}
		Xsqlite3_result_text(tls, context, bp+48, n, uintptr(18446744073709551615))
	}
}

func _sqlite3BSwap64(tls *libc.TLS, x Tu64) (r Tu64) {
	x = x<<int32(32) | x>>int32(32)
	x = x&281470681808895<<16 | x&18446462603027742720>>16
	x = x&71777214294589695<<8 | x&18374966859414961920>>8
	return x
}

func _unixepochFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var _ TDateTime
	if _isDate(tls, context, argc, argv, bp) == 0 {
		_computeJD(tls, bp)
		if int32(uint32(*(*uint8)(unsafe.Pointer(bp + 44))&0x4>>2)) != 0 {
			Xsqlite3_result_double(tls, context, float64((*(*TDateTime)(unsafe.Pointer(bp))).FiJD-int64(210866760000000))/float64(1000))
		} else {
			Xsqlite3_result_int64(tls, context, (*(*TDateTime)(unsafe.Pointer(bp))).FiJD/1000-int64(210866760000))
		}
	}
}

func _sqlite3OsCurrentTimeInt64(tls *libc.TLS, pVfs uintptr, pTimeOut uintptr) (r int32) {
	var rc int32
	var _ float64
	if (*Tsqlite3_vfs)(unsafe.Pointer(pVfs)).FiVersion >= 2 && (*Tsqlite3_vfs)(unsafe.Pointer(pVfs)).FxCurrentTimeInt64 != 0 {
		rc = (*(*func(*libc.TLS, uintptr, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_vfs)(unsafe.Pointer(pVfs)).FxCurrentTimeInt64})))(tls, pVfs, pTimeOut)
	} else {
		bp := tls.Alloc(16)
		defer tls.Free(16)
		rc = (*(*func(*libc.TLS, uintptr, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_vfs)(unsafe.Pointer(pVfs)).FxCurrentTime})))(tls, pVfs, bp)
		*(*Tsqlite3_int64)(unsafe.Pointer(pTimeOut)) = _sqlite3RealToI64(tls, float64(*(*float64)(unsafe.Pointer(bp))*float64(8.64e+07)))
	}
	return rc
}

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

func Xsqlite3_bind_double(tls *libc.TLS, pStmt uintptr, i int32, rValue float64) (r int32) {
	var p uintptr
	var rc int32
	p = pStmt
	rc = _vdbeUnbind(tls, p, uint32(i-int32(1)))
	if rc == SQLITE_OK {
		_sqlite3VdbeMemSetDouble(tls, (*TVdbe)(unsafe.Pointer(p)).FaVar+uintptr(i-1)*56, rValue)
		Xsqlite3_mutex_leave(tls, (*Tsqlite3)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).Fdb)).Fmutex)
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

func Xsqlite3_bind_zeroblob(tls *libc.TLS, pStmt uintptr, i int32, n int32) (r int32) {
	var p uintptr
	var rc int32
	p = pStmt
	rc = _vdbeUnbind(tls, p, uint32(i-int32(1)))
	if rc == SQLITE_OK {
		_sqlite3VdbeMemSetZeroBlob(tls, (*TVdbe)(unsafe.Pointer(p)).FaVar+uintptr(i-1)*56, n)
		Xsqlite3_mutex_leave(tls, (*Tsqlite3)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).Fdb)).Fmutex)
	}
	return rc
}

func Xsqlite3_bind_zeroblob64(tls *libc.TLS, pStmt uintptr, i int32, n Tsqlite3_uint64) (r int32) {
	var p uintptr
	var rc int32
	p = pStmt
	Xsqlite3_mutex_enter(tls, (*Tsqlite3)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).Fdb)).Fmutex)
	if n > uint64(*(*int32)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).Fdb + 136))) {
		rc = int32(SQLITE_TOOBIG)
	} else {
		rc = Xsqlite3_bind_zeroblob(tls, pStmt, i, int32(n))
	}
	rc = _sqlite3ApiExit(tls, (*TVdbe)(unsafe.Pointer(p)).Fdb, rc)
	Xsqlite3_mutex_leave(tls, (*Tsqlite3)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).Fdb)).Fmutex)
	return rc
}

func Xsqlite3_create_filename(tls *libc.TLS, zDatabase uintptr, zJournal uintptr, zWal uintptr, nParam int32, azParam uintptr) (r uintptr) {
	var i int32
	var nByte Tsqlite3_int64
	var p, pResult, v2 uintptr
	nByte = int64(libc.Xstrlen(tls, zDatabase) + libc.Xstrlen(tls, zJournal) + libc.Xstrlen(tls, zWal) + 10)
	i = 0
	for {
		if !(i < nParam*2) {
			break
		}
		nByte = int64(uint64(nByte) + (libc.Xstrlen(tls, *(*uintptr)(unsafe.Pointer(azParam + uintptr(i)*8))) + uint64(1)))
		goto _1
	_1:
		;
		i = i + 1
	}
	v2 = Xsqlite3_malloc64(tls, uint64(nByte))
	p = v2
	pResult = v2
	if p == 0 {
		return uintptr(0)
	}
	*(*[4]byte)(unsafe.Pointer(p)) = [4]byte{}
	p = p + 4
	p = _appendText(tls, p, zDatabase)
	i = 0
	for {
		if !(i < nParam*2) {
			break
		}
		p = _appendText(tls, p, *(*uintptr)(unsafe.Pointer(azParam + uintptr(i)*8)))
		goto _3
	_3:
		;
		i = i + 1
	}
	v2 = p
	p = p + 1
	*(*int8)(unsafe.Pointer(v2)) = 0
	p = _appendText(tls, p, zJournal)
	p = _appendText(tls, p, zWal)
	v2 = p
	p = p + 1
	*(*int8)(unsafe.Pointer(v2)) = 0
	v2 = p
	p = p + 1
	*(*int8)(unsafe.Pointer(v2)) = 0
	return pResult + 4
}

func Xsqlite3_result_zeroblob64(tls *libc.TLS, pCtx uintptr, n Tu64) (r int32) {
	var pOut uintptr
	pOut = (*Tsqlite3_context)(unsafe.Pointer(pCtx)).FpOut
	if n > uint64(*(*int32)(unsafe.Pointer((*TMem)(unsafe.Pointer(pOut)).Fdb + 136))) {
		Xsqlite3_result_error_toobig(tls, pCtx)
		return int32(SQLITE_TOOBIG)
	}
	_sqlite3VdbeMemSetZeroBlob(tls, (*Tsqlite3_context)(unsafe.Pointer(pCtx)).FpOut, int32(n))
	return SQLITE_OK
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
	if Xsqlite3_strlike(tls, __ccgo_ts+13971, (*TTable)(unsafe.Pointer(pTab)).FzName, uint32('\\')) == 0 {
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
		libc.Xmemcpy(tls, (*TTable)(unsafe.Pointer(pStat1)).FzName, __ccgo_ts+13774, uint64(13))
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
			aGotoChng = _sqlite3DbMallocRawNN(tls, db, uint64(4)*uint64(nColTest))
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
		_sqlite3VdbeAddOp4(tls, v, int32(OP_MakeRecord), regTabname, int32(3), regTemp, __ccgo_ts+13981, 0)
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
		_sqlite3VdbeAddOp4(tls, v, int32(OP_MakeRecord), regTabname, int32(3), regTemp, __ccgo_ts+13981, 0)
		_sqlite3VdbeAddOp2(tls, v, int32(OP_NewRowid), iStatCur, regNewRowid)
		_sqlite3VdbeAddOp3(tls, v, int32(OP_Insert), iStatCur, regTemp, regNewRowid)
		_sqlite3VdbeChangeP5(tls, v, uint16(OPFLAG_APPEND))
		_sqlite3VdbeChangeP4(tls, v, -int32(1), pStat1, -int32(5))
		_sqlite3VdbeJumpHere(tls, v, jZeroRows)
	}
}

func _analyzeTable(tls *libc.TLS, pParse uintptr, pTab uintptr, pOnlyIdx uintptr) {
	var iDb, iStatCur int32
	iDb = _sqlite3SchemaToIndex(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, (*TTable)(unsafe.Pointer(pTab)).FpSchema)
	_sqlite3BeginWriteOperation(tls, pParse, 0, iDb)
	iStatCur = (*TParse)(unsafe.Pointer(pParse)).FnTab
	*(*int32)(unsafe.Pointer(pParse + 56)) += int32(3)
	if pOnlyIdx != 0 {
		_openStatTable(tls, pParse, iDb, iStatCur, (*TIndex)(unsafe.Pointer(pOnlyIdx)).FzName, __ccgo_ts+13985)
	} else {
		_openStatTable(tls, pParse, iDb, iStatCur, (*TTable)(unsafe.Pointer(pTab)).FzName, __ccgo_ts+13989)
	}
	_analyzeOneTable(tls, pParse, pTab, pOnlyIdx, iStatCur, (*TParse)(unsafe.Pointer(pParse)).FnMem+1, (*TParse)(unsafe.Pointer(pParse)).FnTab)
	_loadAnalysis(tls, pParse, iDb)
}

func _applyAffinity(tls *libc.TLS, pRec uintptr, affinity int8, enc Tu8) {
	var v1 uintptr
	if int32(affinity) >= 67 {
		if int32((*TMem)(unsafe.Pointer(pRec)).Fflags)&4 == 0 {
			if int32((*TMem)(unsafe.Pointer(pRec)).Fflags)&int32(40) == 0 {
				if int32((*TMem)(unsafe.Pointer(pRec)).Fflags)&2 != 0 {
					_applyNumericAffinity(tls, unsafe.Pointer(pRec), int32(1))
				}
			} else {
				if int32(affinity) <= 69 {
					_sqlite3VdbeIntegerAffinity(tls, unsafe.Pointer(pRec))
				}
			}
		}
	} else {
		if int32(affinity) == 66 {
			if 0 == int32((*TMem)(unsafe.Pointer(pRec)).Fflags)&2 {
				if int32((*TMem)(unsafe.Pointer(pRec)).Fflags)&int32(44) != 0 {
					_sqlite3VdbeMemStringify(tls, pRec, enc, uint8(1))
				}
			}
			v1 = pRec + 20
			*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) & int32(-45))
		}
	}
}

func _bindText(tls *libc.TLS, pStmt uintptr, i int32, zData uintptr, nData Ti64, __ccgo_fp_xDel uintptr, encoding Tu8) (r int32) {
	var p, pVar, v1 uintptr
	var rc int32
	p = pStmt
	rc = _vdbeUnbind(tls, p, uint32(i-int32(1)))
	if rc == SQLITE_OK {
		if zData != 0 {
			pVar = (*TVdbe)(unsafe.Pointer(p)).FaVar + uintptr(i-1)*56
			if int32(encoding) == 1 {
				rc = _sqlite3VdbeMemSetText(tls, pVar, zData, nData, __ccgo_fp_xDel)
			} else {
				if int32(encoding) == 16 {
					rc = _sqlite3VdbeMemSetText(tls, pVar, zData, nData, __ccgo_fp_xDel)
					v1 = pVar + 20
					*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) | int32(512))
				} else {
					rc = _sqlite3VdbeMemSetStr(tls, pVar, zData, nData, encoding, __ccgo_fp_xDel)
					if int32(encoding) == 0 {
						(*TMem)(unsafe.Pointer(pVar)).Fenc = (*Tsqlite3)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).Fdb)).Fenc
					}
				}
			}
			if rc == SQLITE_OK && int32(encoding) != 0 {
				rc = _sqlite3VdbeChangeEncoding(tls, pVar, int32((*Tsqlite3)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).Fdb)).Fenc))
			}
			if rc != 0 {
				_sqlite3Error(tls, (*TVdbe)(unsafe.Pointer(p)).Fdb, rc)
				rc = _sqlite3ApiExit(tls, (*TVdbe)(unsafe.Pointer(p)).Fdb, rc)
			}
		}
		Xsqlite3_mutex_leave(tls, (*Tsqlite3)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).Fdb)).Fmutex)
	} else {
		if __ccgo_fp_xDel != uintptr(0) && __ccgo_fp_xDel != uintptr(18446744073709551615) {
			(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{__ccgo_fp_xDel})))(tls, zData)
		}
	}
	return rc
}

func _charFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr) {
	var c uint32
	var i int32
	var x Tsqlite3_int64
	var z, zOut, v1 uintptr
	v1 = Xsqlite3_malloc64(tls, uint64(argc*4+1))
	z = v1
	zOut = v1
	if z == 0 {
		Xsqlite3_result_error_nomem(tls, context)
		return
	}
	i = 0
	for {
		if !(i < argc) {
			break
		}
		x = Xsqlite3_value_int64(tls, *(*uintptr)(unsafe.Pointer(argv + uintptr(i)*8)))
		if x < 0 || x > 1114111 {
			x = int64(0xfffd)
		}
		c = uint32(x & int64(2097151))
		if c < 128 {
			v1 = zOut
			zOut = zOut + 1
			*(*uint8)(unsafe.Pointer(v1)) = uint8(c & uint32(255))
		} else {
			if c < 2048 {
				v1 = zOut
				zOut = zOut + 1
				*(*uint8)(unsafe.Pointer(v1)) = uint8(int32(0xC0) + int32(uint8(c>>int32(6)&uint32(31))))
				v1 = zOut
				zOut = zOut + 1
				*(*uint8)(unsafe.Pointer(v1)) = uint8(int32(0x80) + int32(uint8(c&uint32(63))))
			} else {
				if c < 65536 {
					v1 = zOut
					zOut = zOut + 1
					*(*uint8)(unsafe.Pointer(v1)) = uint8(int32(0xE0) + int32(uint8(c>>int32(12)&uint32(15))))
					v1 = zOut
					zOut = zOut + 1
					*(*uint8)(unsafe.Pointer(v1)) = uint8(int32(0x80) + int32(uint8(c>>int32(6)&uint32(63))))
					v1 = zOut
					zOut = zOut + 1
					*(*uint8)(unsafe.Pointer(v1)) = uint8(int32(0x80) + int32(uint8(c&uint32(63))))
				} else {
					v1 = zOut
					zOut = zOut + 1
					*(*uint8)(unsafe.Pointer(v1)) = uint8(int32(0xF0) + int32(uint8(c>>int32(18)&uint32(7))))
					v1 = zOut
					zOut = zOut + 1
					*(*uint8)(unsafe.Pointer(v1)) = uint8(int32(0x80) + int32(uint8(c>>int32(12)&uint32(63))))
					v1 = zOut
					zOut = zOut + 1
					*(*uint8)(unsafe.Pointer(v1)) = uint8(int32(0x80) + int32(uint8(c>>int32(6)&uint32(63))))
					v1 = zOut
					zOut = zOut + 1
					*(*uint8)(unsafe.Pointer(v1)) = uint8(int32(0x80) + int32(uint8(c&uint32(63))))
				}
			}
		}
		goto _2
	_2:
		;
		i = i + 1
	}
	*(*uint8)(unsafe.Pointer(zOut)) = uint8(0)
	Xsqlite3_result_text64(tls, context, z, uint64(int64(zOut)-int64(z)), __ccgo_fp(callbackXsqlite3_free()), uint8(SQLITE_UTF8_ZT))
}

func _collationMatch(tls *libc.TLS, zColl uintptr, pIndex uintptr) (r int32) {
	var i int32
	var z uintptr
	i = 0
	for {
		if !(i < int32((*TIndex)(unsafe.Pointer(pIndex)).FnColumn)) {
			break
		}
		z = *(*uintptr)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIndex)).FazColl + uintptr(i)*8))
		if 0 == _sqlite3StrICmp(tls, z, zColl) {
			return int32(1)
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	return 0
}

func _columnIsGoodIndexCandidate(tls *libc.TLS, pTab uintptr, iCol int32) (r int32) {
	var j int32
	var pIdx uintptr
	pIdx = (*TTable)(unsafe.Pointer(pTab)).FpIndex
	for {
		if !(pIdx != 0) {
			break
		}
		j = 0
		for {
			if !(j < int32((*TIndex)(unsafe.Pointer(pIdx)).FnKeyCol)) {
				break
			}
			if int32(*(*Ti16)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FaiColumn + uintptr(j)*2))) == iCol {
				if j == 0 {
					return 0
				}
				if int32(uint32(*(*uint16)(unsafe.Pointer(pIdx + 100))&0x80>>7)) != 0 && int32(*(*TLogEst)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FaiRowLogEst + uintptr(j+1)*2))) > 20 {
					return 0
				}
				break
			}
			goto _2
		_2:
			;
			j = j + 1
		}
		goto _1
	_1:
		;
		pIdx = (*TIndex)(unsafe.Pointer(pIdx)).FpNext
	}
	return int32(1)
}

func _columnTypeImpl(tls *libc.TLS, pNC uintptr, pExpr uintptr, pzOrigDb unsafe.Pointer, pzOrigTab unsafe.Pointer, pzOrigCol unsafe.Pointer) (r uintptr) {
	bp := tls.Alloc(112)
	defer tls.Free(112)
	var iCol, iDb, j int32
	var p, p1, pS, pS1, pTab, pTabList, zOrigCol, zOrigDb, zOrigTab, zType uintptr
	var _ TNameContext
	var _ TNameContext
	zType = uintptr(0)
	zOrigDb = uintptr(0)
	zOrigTab = uintptr(0)
	zOrigCol = uintptr(0)
	switch int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) {
	case int32(TK_COLUMN):
		pTab = uintptr(0)
		pS = uintptr(0)
		iCol = int32((*TExpr)(unsafe.Pointer(pExpr)).FiColumn)
		for pNC != 0 && !(pTab != 0) {
			pTabList = (*TNameContext)(unsafe.Pointer(pNC)).FpSrcList
			j = 0
			for {
				if !(j < (*TSrcList)(unsafe.Pointer(pTabList)).FnSrc && (*(*TSrcItem)(unsafe.Pointer(pTabList + 8 + uintptr(j)*80))).FiCursor != (*TExpr)(unsafe.Pointer(pExpr)).FiTable) {
					break
				}
				goto _1
			_1:
				;
				j = j + 1
			}
			if j < (*TSrcList)(unsafe.Pointer(pTabList)).FnSrc {
				pTab = (*(*TSrcItem)(unsafe.Pointer(pTabList + 8 + uintptr(j)*80))).FpSTab
				if int32(*(*uint32)(unsafe.Pointer(pTabList + 8 + uintptr(j)*80 + 24 + 4))&0x4>>2) != 0 {
					pS = (*TSubquery)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pTabList + 8 + uintptr(j)*80 + 72)))).FpSelect
				} else {
					pS = uintptr(0)
				}
			} else {
				pNC = (*TNameContext)(unsafe.Pointer(pNC)).FpNext
			}
		}
		if pTab == 0 {
			break
		}
		if pS != 0 {
			if iCol < (*TExprList)(unsafe.Pointer((*TSelect)(unsafe.Pointer(pS)).FpEList)).FnExpr && libc.Bool(libc.Bool(!(int32(0) != 0)) || iCol >= 0) {
				p = (*(*TExprList_item)(unsafe.Pointer((*TSelect)(unsafe.Pointer(pS)).FpEList + 8 + uintptr(iCol)*32))).FpExpr
				(*(*TNameContext)(unsafe.Pointer(bp))).FpSrcList = (*TSelect)(unsafe.Pointer(pS)).FpSrc
				(*(*TNameContext)(unsafe.Pointer(bp))).FpNext = pNC
				(*(*TNameContext)(unsafe.Pointer(bp))).FpParse = (*TNameContext)(unsafe.Pointer(pNC)).FpParse
				zType = _columnTypeImpl(tls, bp, p, unsafe.Pointer(&zOrigDb), unsafe.Pointer(&zOrigTab), unsafe.Pointer(&zOrigCol))
			}
		} else {
			if iCol < 0 {
				iCol = int32((*TTable)(unsafe.Pointer(pTab)).FiPKey)
			}
			if iCol < 0 {
				zType = __ccgo_ts + 1196
				zOrigCol = __ccgo_ts + 18908
			} else {
				zOrigCol = (*(*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer(pTab)).FaCol + uintptr(iCol)*16))).FzCnName
				zType = _sqlite3ColumnType(tls, (*TTable)(unsafe.Pointer(pTab)).FaCol+uintptr(iCol)*16, uintptr(0))
			}
			zOrigTab = (*TTable)(unsafe.Pointer(pTab)).FzName
			if (*TNameContext)(unsafe.Pointer(pNC)).FpParse != 0 && (*TTable)(unsafe.Pointer(pTab)).FpSchema != 0 {
				iDb = _sqlite3SchemaToIndex(tls, (*TParse)(unsafe.Pointer((*TNameContext)(unsafe.Pointer(pNC)).FpParse)).Fdb, (*TTable)(unsafe.Pointer(pTab)).FpSchema)
				zOrigDb = (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer((*TParse)(unsafe.Pointer((*TNameContext)(unsafe.Pointer(pNC)).FpParse)).Fdb)).FaDb + uintptr(iDb)*32))).FzDbSName
			}
		}
	case int32(TK_SELECT):
		pS1 = *(*uintptr)(unsafe.Pointer(pExpr + 32))
		p1 = (*(*TExprList_item)(unsafe.Pointer((*TSelect)(unsafe.Pointer(pS1)).FpEList + 8))).FpExpr
		(*(*TNameContext)(unsafe.Pointer(bp + 56))).FpSrcList = (*TSelect)(unsafe.Pointer(pS1)).FpSrc
		(*(*TNameContext)(unsafe.Pointer(bp + 56))).FpNext = pNC
		(*(*TNameContext)(unsafe.Pointer(bp + 56))).FpParse = (*TNameContext)(unsafe.Pointer(pNC)).FpParse
		zType = _columnTypeImpl(tls, bp+56, p1, unsafe.Pointer(&zOrigDb), unsafe.Pointer(&zOrigTab), unsafe.Pointer(&zOrigCol))
		break
	}
	if pzOrigDb != nil {
		*(*uintptr)(pzOrigDb) = zOrigDb
		*(*uintptr)(pzOrigTab) = zOrigTab
		*(*uintptr)(pzOrigCol) = zOrigCol
	}
	return zType
}

func _concatFuncCore(tls *libc.TLS, context uintptr, argc int32, argv uintptr, nSep int32, zSep uintptr) {
	var bNotNull, i, k int32
	var j, n Ti64
	var v, z uintptr
	n = 0
	bNotNull = 0
	i = 0
	for {
		if !(i < argc) {
			break
		}
		n = n + int64(Xsqlite3_value_bytes(tls, *(*uintptr)(unsafe.Pointer(argv + uintptr(i)*8))))
		goto _1
	_1:
		;
		i = i + 1
	}
	n = n + int64(argc-int32(1))*int64(nSep)
	z = Xsqlite3_malloc64(tls, uint64(n+1))
	if z == 0 {
		Xsqlite3_result_error_nomem(tls, context)
		return
	}
	j = 0
	i = 0
	for {
		if !(i < argc) {
			break
		}
		if Xsqlite3_value_type(tls, *(*uintptr)(unsafe.Pointer(argv + uintptr(i)*8))) != 5 {
			k = Xsqlite3_value_bytes(tls, *(*uintptr)(unsafe.Pointer(argv + uintptr(i)*8)))
			v = Xsqlite3_value_text(tls, *(*uintptr)(unsafe.Pointer(argv + uintptr(i)*8)))
			if v != 0 {
				if bNotNull != 0 && nSep > 0 {
					libc.Xmemcpy(tls, z+uintptr(j), zSep, uint64(nSep))
					j = j + int64(nSep)
				}
				libc.Xmemcpy(tls, z+uintptr(j), v, uint64(k))
				j = j + int64(k)
				bNotNull = int32(1)
			}
		}
		goto _2
	_2:
		;
		i = i + 1
	}
	*(*int8)(unsafe.Pointer(z + uintptr(j))) = 0
	Xsqlite3_result_text64(tls, context, z, uint64(j), __ccgo_fp(callbackXsqlite3_free()), uint8(SQLITE_UTF8_ZT))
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

func _constructAutomaticIndex(tls *libc.TLS, pParse uintptr, pWC uintptr, notReady TBitmask, pLevel uintptr) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var addrCounter, addrInit, addrTop, i, iCol, iCol1, iContinue, mxBitCol, n, nKeyCol, regBase, regRecord, regYield, v3 int32
	var cMask, cMask1, extraCols, idxCols TBitmask
	var pColl, pExpr, pIdx, pLoop, pPartial, pSrc, pSubq, pTabList, pTable, pTerm, pWCEnd, pX, v, zNotUsed, v10 uintptr
	var sentWarning, useBloomFilter Tu8
	var v2 uint64
	var v4 Tu16
	sentWarning = uint8(0)
	useBloomFilter = uint8(1)
	pPartial = uintptr(0)
	iContinue = 0
	addrCounter = 0
	v = (*TParse)(unsafe.Pointer(pParse)).FpVdbe
	addrInit = _sqlite3VdbeAddOp0(tls, v, int32(OP_Once))
	nKeyCol = 0
	pTabList = (*TWhereInfo)(unsafe.Pointer((*TWhereClause)(unsafe.Pointer(pWC)).FpWInfo)).FpTabList
	pSrc = pTabList + 8 + uintptr((*TWhereLevel)(unsafe.Pointer(pLevel)).FiFrom)*80
	pTable = (*TSrcItem)(unsafe.Pointer(pSrc)).FpSTab
	pWCEnd = (*TWhereClause)(unsafe.Pointer(pWC)).Fa + uintptr((*TWhereClause)(unsafe.Pointer(pWC)).FnTerm)*56
	pLoop = (*TWhereLevel)(unsafe.Pointer(pLevel)).FpWLoop
	idxCols = uint64(0)
	pTerm = (*TWhereClause)(unsafe.Pointer(pWC)).Fa
	for {
		if !(pTerm < pWCEnd) {
			break
		}
		pExpr = (*TWhereTerm)(unsafe.Pointer(pTerm)).FpExpr
		if int32((*TWhereTerm)(unsafe.Pointer(pTerm)).FwtFlags)&2 == 0 && _sqlite3ExprIsSingleTableConstraint(tls, pExpr, pTabList, int32((*TWhereLevel)(unsafe.Pointer(pLevel)).FiFrom), 0) != 0 {
			pPartial = _sqlite3ExprAnd(tls, pParse, pPartial, _sqlite3ExprDup(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, pExpr, 0))
		}
		if _termCanDriveIndex(tls, pTerm, pSrc, notReady) != 0 {
			iCol = (*(*struct {
				FleftColumn int32
				FiField     int32
			})(unsafe.Pointer(pTerm + 32))).FleftColumn
			if iCol >= int32(64) {
				v2 = uint64(9223372036854775808)
			} else {
				v2 = uint64(1) << iCol
			}
			cMask = v2
			if !(sentWarning != 0) {
				Xsqlite3_log(tls, int32(284), __ccgo_ts+24997, libc.VaList(bp+8, (*TTable)(unsafe.Pointer(pTable)).FzName, (*(*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer(pTable)).FaCol + uintptr(iCol)*16))).FzCnName))
				sentWarning = uint8(1)
			}
			if idxCols&cMask == 0 {
				if _whereLoopResize(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, pLoop, nKeyCol+1) != 0 {
					goto end_auto_index_create
				}
				v3 = nKeyCol
				nKeyCol = nKeyCol + 1
				*(*uintptr)(unsafe.Pointer((*TWhereLoop)(unsafe.Pointer(pLoop)).FaLTerm + uintptr(v3)*8)) = pTerm
				idxCols = idxCols | cMask
			}
		}
		goto _1
	_1:
		;
		pTerm += 56
	}
	v4 = uint16(nKeyCol)
	(*TWhereLoop)(unsafe.Pointer(pLoop)).FnLTerm = v4
	(*(*struct {
		FnEq          Tu16
		FnBtm         Tu16
		FnTop         Tu16
		FnDistinctCol Tu16
		FpIndex       uintptr
		FpOrderBy     uintptr
	})(unsafe.Pointer(pLoop + 24))).FnEq = v4
	(*TWhereLoop)(unsafe.Pointer(pLoop)).FwsFlags = uint32(16961)
	if int32((*TTable)(unsafe.Pointer(pTable)).FeTabType) == 2 {
		extraCols = uint64(18446744073709551615) & ^idxCols
	} else {
		extraCols = (*TSrcItem)(unsafe.Pointer(pSrc)).FcolUsed & (^idxCols | uint64(9223372036854775808))
	}
	if !((*TTable)(unsafe.Pointer(pTable)).FtabFlags&uint32(128) == uint32(0)) {
		i = 0
		for {
			if !(i < int32((*TTable)(unsafe.Pointer(pTable)).FnCol)) {
				break
			}
			if int32((*(*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer(pTable)).FaCol + uintptr(i)*16))).FcolFlags)&1 == 0 {
				goto _5
			}
			if i >= int32(63) {
				extraCols = extraCols | uint64(9223372036854775808)
				break
			}
			if idxCols&(uint64(1)<<i) != 0 {
				goto _5
			}
			extraCols = extraCols | uint64(1)<<i
			goto _5
		_5:
			;
			i = i + 1
		}
	}
	if int32(63) < int32((*TTable)(unsafe.Pointer(pTable)).FnCol) {
		v3 = int32(63)
	} else {
		v3 = int32((*TTable)(unsafe.Pointer(pTable)).FnCol)
	}
	mxBitCol = v3
	i = 0
	for {
		if !(i < mxBitCol) {
			break
		}
		if extraCols&(uint64(1)<<i) != 0 {
			nKeyCol = nKeyCol + 1
		}
		goto _7
	_7:
		;
		i = i + 1
	}
	if (*TSrcItem)(unsafe.Pointer(pSrc)).FcolUsed&uint64(9223372036854775808) != 0 {
		nKeyCol = nKeyCol + (int32((*TTable)(unsafe.Pointer(pTable)).FnCol) - int32(64) + 1)
	}
	pIdx = _sqlite3AllocateIndexObject(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, nKeyCol+libc.BoolInt32((*TTable)(unsafe.Pointer(pTable)).FtabFlags&128 == 0), 0, unsafe.Pointer(&zNotUsed))
	if pIdx == 0 {
		goto end_auto_index_create
	}
	(*(*struct {
		FnEq          Tu16
		FnBtm         Tu16
		FnTop         Tu16
		FnDistinctCol Tu16
		FpIndex       uintptr
		FpOrderBy     uintptr
	})(unsafe.Pointer(pLoop + 24))).FpIndex = pIdx
	(*TIndex)(unsafe.Pointer(pIdx)).FzName = __ccgo_ts + 25023
	(*TIndex)(unsafe.Pointer(pIdx)).FpTable = pTable
	n = 0
	idxCols = uint64(0)
	pTerm = (*TWhereClause)(unsafe.Pointer(pWC)).Fa
	for {
		if !(pTerm < pWCEnd) {
			break
		}
		if _termCanDriveIndex(tls, pTerm, pSrc, notReady) != 0 {
			iCol1 = (*(*struct {
				FleftColumn int32
				FiField     int32
			})(unsafe.Pointer(pTerm + 32))).FleftColumn
			if iCol1 >= int32(64) {
				v2 = uint64(9223372036854775808)
			} else {
				v2 = uint64(1) << iCol1
			}
			cMask1 = v2
			if idxCols&cMask1 == 0 {
				pX = (*TWhereTerm)(unsafe.Pointer(pTerm)).FpExpr
				idxCols = idxCols | cMask1
				*(*Ti16)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FaiColumn + uintptr(n)*2)) = int16((*(*struct {
					FleftColumn int32
					FiField     int32
				})(unsafe.Pointer(pTerm + 32))).FleftColumn)
				pColl = _sqlite3ExprCompareCollSeq(tls, pParse, unsafe.Pointer(pX))
				if !(_sqlite3IsBinary(tls, pColl) != 0) {
					useBloomFilter = uint8(0)
				}
				if pColl != 0 {
					v10 = (*TCollSeq)(unsafe.Pointer(pColl)).FzName
				} else {
					v10 = uintptr(unsafe.Pointer(&_sqlite3StrBINARY))
				}
				*(*uintptr)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FazColl + uintptr(n)*8)) = v10
				n = n + 1
			}
		}
		goto _8
	_8:
		;
		pTerm += 56
	}
	i = 0
	for {
		if !(i < mxBitCol) {
			break
		}
		if extraCols&(uint64(1)<<i) != 0 {
			*(*Ti16)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FaiColumn + uintptr(n)*2)) = int16(i)
			*(*uintptr)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FazColl + uintptr(n)*8)) = uintptr(unsafe.Pointer(&_sqlite3StrBINARY))
			n = n + 1
		}
		goto _11
	_11:
		;
		i = i + 1
	}
	if (*TSrcItem)(unsafe.Pointer(pSrc)).FcolUsed&uint64(9223372036854775808) != 0 {
		i = int32(63)
		for {
			if !(i < int32((*TTable)(unsafe.Pointer(pTable)).FnCol)) {
				break
			}
			*(*Ti16)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FaiColumn + uintptr(n)*2)) = int16(i)
			*(*uintptr)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FazColl + uintptr(n)*8)) = uintptr(unsafe.Pointer(&_sqlite3StrBINARY))
			n = n + 1
			goto _12
		_12:
			;
			i = i + 1
		}
	}
	if (*TTable)(unsafe.Pointer(pTable)).FtabFlags&128 == 0 {
		*(*Ti16)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FaiColumn + uintptr(n)*2)) = int16(-1)
		*(*uintptr)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FazColl + uintptr(n)*8)) = uintptr(unsafe.Pointer(&_sqlite3StrBINARY))
	}
	v10 = pParse + 56
	v3 = *(*int32)(unsafe.Pointer(v10))
	*(*int32)(unsafe.Pointer(v10)) = *(*int32)(unsafe.Pointer(v10)) + 1
	(*TWhereLevel)(unsafe.Pointer(pLevel)).FiIdxCur = v3
	_sqlite3VdbeAddOp2(tls, v, int32(OP_OpenAutoindex), (*TWhereLevel)(unsafe.Pointer(pLevel)).FiIdxCur, nKeyCol+1)
	_sqlite3VdbeSetP4KeyInfo(tls, pParse, pIdx)
	if (*Tsqlite3)(unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb)).FdbOptFlags&uint32(524288) == 0 && useBloomFilter != 0 {
		_sqlite3WhereExplainBloomFilter(tls, pParse, (*TWhereClause)(unsafe.Pointer(pWC)).FpWInfo, pLevel)
		v10 = pParse + 60
		*(*int32)(unsafe.Pointer(v10)) = *(*int32)(unsafe.Pointer(v10)) + 1
		v3 = *(*int32)(unsafe.Pointer(v10))
		(*TWhereLevel)(unsafe.Pointer(pLevel)).FregFilter = v3
		_sqlite3VdbeAddOp2(tls, v, int32(OP_Blob), int32(10000), (*TWhereLevel)(unsafe.Pointer(pLevel)).FregFilter)
	}
	if int32(*(*uint32)(unsafe.Pointer(pSrc + 24 + 4))&0x40>>6) != 0 {
		pSubq = *(*uintptr)(unsafe.Pointer(pSrc + 72))
		regYield = (*TSubquery)(unsafe.Pointer(pSubq)).FregReturn
		addrCounter = _sqlite3VdbeAddOp2(tls, v, int32(OP_Integer), 0, 0)
		_sqlite3VdbeAddOp3(tls, v, int32(OP_InitCoroutine), regYield, 0, (*TSubquery)(unsafe.Pointer(pSubq)).FaddrFillSub)
		addrTop = _sqlite3VdbeAddOp1(tls, v, int32(OP_Yield), regYield)
	} else {
		addrTop = _sqlite3VdbeAddOp2(tls, v, int32(OP_Rewind), (*TWhereLevel)(unsafe.Pointer(pLevel)).FiTabCur, (*TWhereLevel)(unsafe.Pointer(pLevel)).FaddrHalt)
	}
	if pPartial != 0 {
		iContinue = _sqlite3VdbeMakeLabel(tls, unsafe.Pointer(pParse))
		_sqlite3ExprIfFalse(tls, pParse, pPartial, iContinue, int32(SQLITE_JUMPIFNULL))
		*(*Tu32)(unsafe.Pointer(pLoop + 48)) |= uint32(WHERE_PARTIALIDX)
	}
	regRecord = _sqlite3GetTempReg(tls, pParse)
	regBase = _sqlite3GenerateIndexKey(tls, pParse, pIdx, (*TWhereLevel)(unsafe.Pointer(pLevel)).FiTabCur, regRecord, 0, nil, uintptr(0), 0)
	if (*TWhereLevel)(unsafe.Pointer(pLevel)).FregFilter != 0 {
		_sqlite3VdbeAddOp4Int(tls, v, int32(OP_FilterAdd), (*TWhereLevel)(unsafe.Pointer(pLevel)).FregFilter, 0, regBase, int32((*(*struct {
			FnEq          Tu16
			FnBtm         Tu16
			FnTop         Tu16
			FnDistinctCol Tu16
			FpIndex       uintptr
			FpOrderBy     uintptr
		})(unsafe.Pointer(pLoop + 24))).FnEq))
	}
	_sqlite3VdbeAddOp2(tls, v, int32(OP_IdxInsert), (*TWhereLevel)(unsafe.Pointer(pLevel)).FiIdxCur, regRecord)
	_sqlite3VdbeChangeP5(tls, v, uint16(OPFLAG_USESEEKRESULT))
	if pPartial != 0 {
		_sqlite3VdbeResolveLabel(tls, v, iContinue)
	}
	if int32(*(*uint32)(unsafe.Pointer(pSrc + 24 + 4))&0x40>>6) != 0 {
		_sqlite3VdbeChangeP2(tls, v, addrCounter, regBase+n)
		_translateColumnToCopy(tls, pParse, addrTop, (*TWhereLevel)(unsafe.Pointer(pLevel)).FiTabCur, (*TSubquery)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pSrc + 72)))).FregResult, (*TWhereLevel)(unsafe.Pointer(pLevel)).FiIdxCur)
		_sqlite3VdbeGoto(tls, v, addrTop)
		libc.SetBitFieldPtr32Uint32(pSrc+24+4, uint32(0), 6, 0x40)
		_sqlite3VdbeJumpHere(tls, v, addrTop)
	} else {
		_sqlite3VdbeAddOp2(tls, v, int32(OP_Next), (*TWhereLevel)(unsafe.Pointer(pLevel)).FiTabCur, addrTop+1)
		_sqlite3VdbeChangeP5(tls, v, uint16(SQLITE_STMTSTATUS_AUTOINDEX))
		if int32((*TSrcItem)(unsafe.Pointer(pSrc)).Ffg.Fjointype)&8 != 0 {
			_sqlite3VdbeJumpHere(tls, v, addrTop)
		}
	}
	_sqlite3ReleaseTempReg(tls, pParse, regRecord)
	_sqlite3VdbeJumpHere(tls, v, addrInit)
	goto end_auto_index_create
end_auto_index_create:
	;
	_sqlite3ExprDelete(tls, unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb), pPartial)
}

func _contextMalloc(tls *libc.TLS, context uintptr, nByte Ti64) (r uintptr) {
	var db, z uintptr
	db = Xsqlite3_context_db_handle(tls, context)
	if nByte > int64(*(*int32)(unsafe.Pointer(db + 136))) {
		Xsqlite3_result_error_toobig(tls, context)
		z = uintptr(0)
	} else {
		z = _sqlite3Malloc(tls, uint64(nByte))
		if !(z != 0) {
			Xsqlite3_result_error_nomem(tls, context)
		}
	}
	return z
}

func _convertToWithoutRowidTable(tls *libc.TLS, pParse uintptr, pTab uintptr) {
	var db, pIdx, pList, pPk, v, zColl, v12 uintptr
	var i, j, n, nExtra, nPk, v3 int32
	var ipkToken TToken
	var v5 Tu16
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	v = (*TParse)(unsafe.Pointer(pParse)).FpVdbe
	if !(int32(uint32(*(*uint8)(unsafe.Pointer(db + 200 + 8))&0x6>>1)) != 0) {
		i = 0
		for {
			if !(i < int32((*TTable)(unsafe.Pointer(pTab)).FnCol)) {
				break
			}
			if int32((*(*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer(pTab)).FaCol + uintptr(i)*16))).FcolFlags)&1 != 0 && int32(uint32(*(*uint8)(unsafe.Pointer((*TTable)(unsafe.Pointer(pTab)).FaCol + uintptr(i)*16 + 8))&0xf>>0)) == OE_None {
				libc.SetBitFieldPtr8Uint32((*TTable)(unsafe.Pointer(pTab)).FaCol+uintptr(i)*16+8, uint32(2), 0, 0xf)
			}
			goto _1
		_1:
			;
			i = i + 1
		}
		*(*Tu32)(unsafe.Pointer(pTab + 48)) |= uint32(TF_HasNotNull)
	}
	if (*(*struct {
		FaddrCrTab      int32
		FregRowid       int32
		FregRoot        int32
		FconstraintName TToken
	})(unsafe.Pointer(pParse + 240))).FaddrCrTab != 0 {
		_sqlite3VdbeChangeP3(tls, v, (*(*struct {
			FaddrCrTab      int32
			FregRowid       int32
			FregRoot        int32
			FconstraintName TToken
		})(unsafe.Pointer(pParse + 240))).FaddrCrTab, int32(BTREE_BLOBKEY))
	}
	if int32((*TTable)(unsafe.Pointer(pTab)).FiPKey) >= 0 {
		_sqlite3TokenInit(tls, unsafe.Pointer(&ipkToken), (*(*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer(pTab)).FaCol + uintptr((*TTable)(unsafe.Pointer(pTab)).FiPKey)*16))).FzCnName)
		pList = _sqlite3ExprListAppend(tls, pParse, uintptr(0), _sqlite3ExprAlloc(tls, db, int32(TK_ID), unsafe.Pointer(&ipkToken), 0))
		if pList == 0 {
			*(*Tu32)(unsafe.Pointer(pTab + 48)) &= uint32(4294967167)
			return
		}
		if int32((*TParse)(unsafe.Pointer(pParse)).FeParseMode) >= 2 {
			_sqlite3RenameTokenRemap(tls, pParse, (*(*TExprList_item)(unsafe.Pointer(pList + 8))).FpExpr, pTab+52)
		}
		(*(*TExprList_item)(unsafe.Pointer(pList + 8))).Ffg.FsortFlags = (*TParse)(unsafe.Pointer(pParse)).FiPkSortOrder
		(*TTable)(unsafe.Pointer(pTab)).FiPKey = int16(-int32(1))
		_sqlite3CreateIndex(tls, pParse, uintptr(0), uintptr(0), uintptr(0), pList, int32((*TTable)(unsafe.Pointer(pTab)).FkeyConf), uintptr(0), uintptr(0), 0, 0, uint8(SQLITE_IDXTYPE_PRIMARYKEY))
		if (*TParse)(unsafe.Pointer(pParse)).FnErr != 0 {
			*(*Tu32)(unsafe.Pointer(pTab + 48)) &= uint32(4294967167)
			return
		}
		pPk = _sqlite3PrimaryKeyIndex(tls, pTab)
	} else {
		pPk = _sqlite3PrimaryKeyIndex(tls, pTab)
		v3 = int32(1)
		j = v3
		i = v3
		for {
			if !(i < int32((*TIndex)(unsafe.Pointer(pPk)).FnKeyCol)) {
				break
			}
			if _isDupColumn(tls, pPk, j, pPk, i) != 0 {
				(*TIndex)(unsafe.Pointer(pPk)).FnColumn = (*TIndex)(unsafe.Pointer(pPk)).FnColumn - 1
			} else {
				*(*uintptr)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pPk)).FazColl + uintptr(j)*8)) = *(*uintptr)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pPk)).FazColl + uintptr(i)*8))
				*(*Tu8)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pPk)).FaSortOrder + uintptr(j))) = *(*Tu8)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pPk)).FaSortOrder + uintptr(i)))
				v3 = j
				j = j + 1
				*(*Ti16)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pPk)).FaiColumn + uintptr(v3)*2)) = *(*Ti16)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pPk)).FaiColumn + uintptr(i)*2))
			}
			goto _2
		_2:
			;
			i = i + 1
		}
		(*TIndex)(unsafe.Pointer(pPk)).FnKeyCol = uint16(j)
	}
	libc.SetBitFieldPtr16Uint32(pPk+100, uint32(1), 5, 0x20)
	if !(int32(uint32(*(*uint8)(unsafe.Pointer(db + 200 + 8))&0x6>>1)) != 0) {
		libc.SetBitFieldPtr16Uint32(pPk+100, uint32(1), 3, 0x8)
	}
	v5 = (*TIndex)(unsafe.Pointer(pPk)).FnKeyCol
	(*TIndex)(unsafe.Pointer(pPk)).FnColumn = v5
	nPk = int32(v5)
	if v != 0 && (*TIndex)(unsafe.Pointer(pPk)).Ftnum > 0 {
		_sqlite3VdbeChangeOpcode(tls, v, int32((*TIndex)(unsafe.Pointer(pPk)).Ftnum), uint8(OP_Goto))
	}
	(*TIndex)(unsafe.Pointer(pPk)).Ftnum = (*TTable)(unsafe.Pointer(pTab)).Ftnum
	pIdx = (*TTable)(unsafe.Pointer(pTab)).FpIndex
	for {
		if !(pIdx != 0) {
			break
		}
		if int32(uint32(*(*uint16)(unsafe.Pointer(pIdx + 100))&0x3>>0)) == 2 {
			goto _6
		}
		v3 = int32(0)
		n = v3
		i = v3
		for {
			if !(i < nPk) {
				break
			}
			if !(_isDupColumn(tls, pIdx, int32((*TIndex)(unsafe.Pointer(pIdx)).FnKeyCol), pPk, i) != 0) {
				n = n + 1
			}
			goto _7
		_7:
			;
			i = i + 1
		}
		if n == 0 {
			(*TIndex)(unsafe.Pointer(pIdx)).FnColumn = (*TIndex)(unsafe.Pointer(pIdx)).FnKeyCol
			goto _6
		}
		if _resizeIndexObject(tls, pParse, pIdx, int32((*TIndex)(unsafe.Pointer(pIdx)).FnKeyCol)+n) != 0 {
			return
		}
		i = 0
		j = int32((*TIndex)(unsafe.Pointer(pIdx)).FnKeyCol)
		for {
			if !(i < nPk) {
				break
			}
			if !(_isDupColumn(tls, pIdx, int32((*TIndex)(unsafe.Pointer(pIdx)).FnKeyCol), pPk, i) != 0) {
				*(*Ti16)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FaiColumn + uintptr(j)*2)) = *(*Ti16)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pPk)).FaiColumn + uintptr(i)*2))
				*(*uintptr)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FazColl + uintptr(j)*8)) = *(*uintptr)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pPk)).FazColl + uintptr(i)*8))
				if *(*Tu8)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pPk)).FaSortOrder + uintptr(i))) != 0 {
					libc.SetBitFieldPtr16Uint32(pIdx+100, uint32(1), 9, 0x200)
				}
				j = j + 1
			}
			goto _9
		_9:
			;
			i = i + 1
		}
		goto _6
	_6:
		;
		pIdx = (*TIndex)(unsafe.Pointer(pIdx)).FpNext
	}
	nExtra = 0
	i = 0
	for {
		if !(i < int32((*TTable)(unsafe.Pointer(pTab)).FnCol)) {
			break
		}
		if !(_hasColumn(tls, (*TIndex)(unsafe.Pointer(pPk)).FaiColumn, nPk, i) != 0) && int32((*(*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer(pTab)).FaCol + uintptr(i)*16))).FcolFlags)&32 == 0 {
			nExtra = nExtra + 1
		}
		goto _10
	_10:
		;
		i = i + 1
	}
	if _resizeIndexObject(tls, pParse, pPk, nPk+nExtra) != 0 {
		return
	}
	i = 0
	j = nPk
	for {
		if !(i < int32((*TTable)(unsafe.Pointer(pTab)).FnCol)) {
			break
		}
		if !(_hasColumn(tls, (*TIndex)(unsafe.Pointer(pPk)).FaiColumn, j, i) != 0) && int32((*(*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer(pTab)).FaCol + uintptr(i)*16))).FcolFlags)&32 == 0 {
			zColl = _sqlite3ColumnColl(tls, (*TTable)(unsafe.Pointer(pTab)).FaCol+uintptr(i)*16)
			*(*Ti16)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pPk)).FaiColumn + uintptr(j)*2)) = int16(i)
			if zColl != 0 {
				v12 = zColl
			} else {
				v12 = uintptr(unsafe.Pointer(&_sqlite3StrBINARY))
			}
			*(*uintptr)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pPk)).FazColl + uintptr(j)*8)) = v12
			j = j + 1
		}
		goto _11
	_11:
		;
		i = i + 1
	}
	_recomputeColumnsNotIndexed(tls, pPk)
}

func _dbpageColumn(tls *libc.TLS, pCursor uintptr, ctx uintptr, i int32) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var db, pCsr uintptr
	var rc int32
	var _ uintptr
	pCsr = pCursor
	rc = SQLITE_OK
	switch i {
	case 0:
		Xsqlite3_result_int64(tls, ctx, int64((*TDbpageCursor)(unsafe.Pointer(pCsr)).Fpgno))
	case int32(1):
		*(*uintptr)(unsafe.Pointer(bp)) = uintptr(0)
		if (*TDbpageCursor)(unsafe.Pointer(pCsr)).Fpgno == uint32(_sqlite3PendingByte/(*TDbpageCursor)(unsafe.Pointer(pCsr)).FszPage+int32(1)) {
			Xsqlite3_result_zeroblob(tls, ctx, (*TDbpageCursor)(unsafe.Pointer(pCsr)).FszPage)
		} else {
			rc = _sqlite3PagerGet(tls, (*TDbpageCursor)(unsafe.Pointer(pCsr)).FpPager, (*TDbpageCursor)(unsafe.Pointer(pCsr)).Fpgno, bp, 0)
			if rc == SQLITE_OK {
				Xsqlite3_result_blob(tls, ctx, _sqlite3PagerGetData(tls, *(*uintptr)(unsafe.Pointer(bp))), (*TDbpageCursor)(unsafe.Pointer(pCsr)).FszPage, uintptr(18446744073709551615))
			}
			_sqlite3PagerUnref(tls, *(*uintptr)(unsafe.Pointer(bp)))
		}
	default:
		db = Xsqlite3_context_db_handle(tls, ctx)
		Xsqlite3_result_text(tls, ctx, (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr((*TDbpageCursor)(unsafe.Pointer(pCsr)).FiDb)*32))).FzDbSName, -int32(1), uintptr(0))
		break
	}
	return rc
}

func _fkActionTrigger(tls *libc.TLS, pParse uintptr, pTab uintptr, pFKey uintptr, pChanges uintptr) (r uintptr) {
	var action, i, iAction, iFromCol, nFrom, v2 int32
	var aiCol, db, pCol, pDflt, pEq, pIdx, pItem, pItem1, pList, pNew, pRaise, pSelect, pSrc, pStep, pTrigger, pWhen, pWhere, zFrom, v4 uintptr
	var tFromCol, tNew, tOld, tToCol TToken
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	iAction = libc.BoolInt32(pChanges != 0)
	action = int32(*(*Tu8)(unsafe.Pointer(pFKey + 45 + uintptr(iAction))))
	if (*Tsqlite3)(unsafe.Pointer(db)).Fflags&uint64(34359738368) != 0 {
		action = OE_None
	}
	if action == 7 && (*Tsqlite3)(unsafe.Pointer(db)).Fflags&524288 != 0 {
		return uintptr(0)
	}
	pTrigger = *(*uintptr)(unsafe.Pointer(pFKey + 48 + uintptr(iAction)*8))
	if action != OE_None && !(pTrigger != 0) {
		pIdx = uintptr(0)
		aiCol = uintptr(0)
		pStep = uintptr(0)
		pWhere = uintptr(0)
		pList = uintptr(0)
		pSelect = uintptr(0)
		pWhen = uintptr(0)
		if _sqlite3FkLocateIndex(tls, pParse, pTab, pFKey, unsafe.Pointer(&pIdx), unsafe.Pointer(&aiCol)) != 0 {
			return uintptr(0)
		}
		i = 0
		for {
			if !(i < (*TFKey)(unsafe.Pointer(pFKey)).FnCol) {
				break
			}
			tOld = TToken{Fz: __ccgo_ts + 7727, Fn: uint32(3)}
			tNew = TToken{Fz: __ccgo_ts + 7723, Fn: uint32(3)}
			if aiCol != 0 {
				v2 = *(*int32)(unsafe.Pointer(aiCol + uintptr(i)*4))
			} else {
				v2 = (*(*TsColMap)(unsafe.Pointer(pFKey + 64))).FiFrom
			}
			iFromCol = v2
			if pIdx != 0 {
				v2 = int32(*(*Ti16)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FaiColumn + uintptr(i)*2)))
			} else {
				v2 = int32((*TTable)(unsafe.Pointer(pTab)).FiPKey)
			}
			_sqlite3TokenInit(tls, unsafe.Pointer(&tToCol), (*(*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer(pTab)).FaCol + uintptr(v2)*16))).FzCnName)
			_sqlite3TokenInit(tls, unsafe.Pointer(&tFromCol), (*(*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer((*TFKey)(unsafe.Pointer(pFKey)).FpFrom)).FaCol + uintptr(iFromCol)*16))).FzCnName)
			pEq = _sqlite3PExpr(tls, pParse, int32(TK_EQ), _sqlite3PExpr(tls, pParse, int32(TK_DOT), _sqlite3ExprAlloc(tls, db, int32(TK_ID), unsafe.Pointer(&tOld), 0), _sqlite3ExprAlloc(tls, db, int32(TK_ID), unsafe.Pointer(&tToCol), 0)), _sqlite3ExprAlloc(tls, db, int32(TK_ID), unsafe.Pointer(&tFromCol), 0))
			pWhere = _sqlite3ExprAnd(tls, pParse, pWhere, pEq)
			if pChanges != 0 {
				pEq = _sqlite3PExpr(tls, pParse, int32(TK_IS), _sqlite3PExpr(tls, pParse, int32(TK_DOT), _sqlite3ExprAlloc(tls, db, int32(TK_ID), unsafe.Pointer(&tOld), 0), _sqlite3ExprAlloc(tls, db, int32(TK_ID), unsafe.Pointer(&tToCol), 0)), _sqlite3PExpr(tls, pParse, int32(TK_DOT), _sqlite3ExprAlloc(tls, db, int32(TK_ID), unsafe.Pointer(&tNew), 0), _sqlite3ExprAlloc(tls, db, int32(TK_ID), unsafe.Pointer(&tToCol), 0)))
				pWhen = _sqlite3ExprAnd(tls, pParse, pWhen, pEq)
			}
			if action != 7 && (action != 10 || pChanges != 0) {
				if action == 10 {
					pNew = _sqlite3PExpr(tls, pParse, int32(TK_DOT), _sqlite3ExprAlloc(tls, db, int32(TK_ID), unsafe.Pointer(&tNew), 0), _sqlite3ExprAlloc(tls, db, int32(TK_ID), unsafe.Pointer(&tToCol), 0))
				} else {
					if action == 9 {
						pCol = (*TTable)(unsafe.Pointer((*TFKey)(unsafe.Pointer(pFKey)).FpFrom)).FaCol + uintptr(iFromCol)*16
						if int32((*TColumn)(unsafe.Pointer(pCol)).FcolFlags)&96 != 0 {
							pDflt = uintptr(0)
						} else {
							pDflt = _sqlite3ColumnExprAuth(tls, (*TFKey)(unsafe.Pointer(pFKey)).FpFrom, pCol, pParse)
						}
						if pDflt != 0 {
							pNew = _sqlite3ExprDup(tls, db, pDflt, 0)
						} else {
							pNew = _sqlite3ExprAlloc(tls, db, int32(TK_NULL), nil, 0)
						}
					} else {
						pNew = _sqlite3ExprAlloc(tls, db, int32(TK_NULL), nil, 0)
					}
				}
				pList = _sqlite3ExprListAppend(tls, pParse, pList, pNew)
				_sqlite3ExprListSetName(tls, pParse, pList, unsafe.Pointer(&tFromCol), 0)
			}
			goto _1
		_1:
			;
			i = i + 1
		}
		_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), aiCol)
		zFrom = (*TTable)(unsafe.Pointer((*TFKey)(unsafe.Pointer(pFKey)).FpFrom)).FzName
		nFrom = _sqlite3Strlen30(tls, zFrom)
		if action == 7 {
			pRaise = _sqlite3Expr(tls, db, int32(TK_STRING), __ccgo_ts+6304)
			pRaise = _sqlite3PExpr(tls, pParse, int32(TK_RAISE), pRaise, uintptr(0))
			if pRaise != 0 {
				(*TExpr)(unsafe.Pointer(pRaise)).FaffExpr = int8(OE_Abort)
			}
			pSrc = _sqlite3SrcListAppend(tls, pParse, uintptr(0), uintptr(0), uintptr(0))
			if pSrc != 0 {
				pItem = pSrc + 8
				(*TSrcItem)(unsafe.Pointer(pItem)).FzName = _sqlite3DbStrDup(tls, db, zFrom)
				libc.SetBitFieldPtr32Uint32(pItem+24+4, uint32(1), 16, 0x10000)
				*(*uintptr)(unsafe.Pointer(pItem + 72)) = (*TTable)(unsafe.Pointer(pTab)).FpSchema
			}
			pSelect = _sqlite3SelectNew(tls, pParse, _sqlite3ExprListAppend(tls, pParse, uintptr(0), pRaise), pSrc, pWhere, uintptr(0), uintptr(0), uintptr(0), uint32(0), uintptr(0))
			pWhere = uintptr(0)
		}
		(*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FbDisable = (*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FbDisable + 1
		(*Tsqlite3)(unsafe.Pointer(db)).Flookaside.Fsz = uint16(0)
		pTrigger = _sqlite3DbMallocZero(tls, db, uint64(160))
		if pTrigger != 0 {
			v4 = pTrigger + 1*72
			(*TTrigger)(unsafe.Pointer(pTrigger)).Fstep_list = v4
			pStep = v4
			(*TTriggerStep)(unsafe.Pointer(pStep)).FpSrc = _sqlite3SrcListAppend(tls, pParse, uintptr(0), uintptr(0), uintptr(0))
			if (*TTriggerStep)(unsafe.Pointer(pStep)).FpSrc != 0 {
				pItem1 = (*TTriggerStep)(unsafe.Pointer(pStep)).FpSrc + 8
				(*TSrcItem)(unsafe.Pointer(pItem1)).FzName = _sqlite3DbStrNDup(tls, db, zFrom, uint64(nFrom))
				*(*uintptr)(unsafe.Pointer(pItem1 + 72)) = (*TTable)(unsafe.Pointer(pTab)).FpSchema
				libc.SetBitFieldPtr32Uint32(pItem1+24+4, uint32(1), 16, 0x10000)
			}
			(*TTriggerStep)(unsafe.Pointer(pStep)).FpWhere = _sqlite3ExprDup(tls, db, pWhere, int32(EXPRDUP_REDUCE))
			(*TTriggerStep)(unsafe.Pointer(pStep)).FpExprList = _sqlite3ExprListDup(tls, db, pList, int32(EXPRDUP_REDUCE))
			(*TTriggerStep)(unsafe.Pointer(pStep)).FpSelect = _sqlite3SelectDup(tls, db, pSelect, int32(EXPRDUP_REDUCE))
			if pWhen != 0 {
				pWhen = _sqlite3PExpr(tls, pParse, int32(TK_NOT), pWhen, uintptr(0))
				(*TTrigger)(unsafe.Pointer(pTrigger)).FpWhen = _sqlite3ExprDup(tls, db, pWhen, int32(EXPRDUP_REDUCE))
			}
		}
		(*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FbDisable = (*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FbDisable - 1
		if (*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FbDisable != 0 {
			v2 = 0
		} else {
			v2 = int32((*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FszTrue)
		}
		(*Tsqlite3)(unsafe.Pointer(db)).Flookaside.Fsz = uint16(v2)
		_sqlite3ExprDelete(tls, unsafe.Pointer(db), pWhere)
		_sqlite3ExprDelete(tls, unsafe.Pointer(db), pWhen)
		_sqlite3ExprListDelete(tls, unsafe.Pointer(db), pList)
		_sqlite3SelectDelete(tls, unsafe.Pointer(db), pSelect)
		if int32((*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed) == 1 {
			_fkTriggerDelete(tls, unsafe.Pointer(db), pTrigger)
			return uintptr(0)
		}
		switch action {
		case int32(OE_Restrict):
			(*TTriggerStep)(unsafe.Pointer(pStep)).Fop = uint8(TK_SELECT)
		case int32(OE_Cascade):
			if !(pChanges != 0) {
				(*TTriggerStep)(unsafe.Pointer(pStep)).Fop = uint8(TK_DELETE)
				break
			}
			fallthrough
		default:
			(*TTriggerStep)(unsafe.Pointer(pStep)).Fop = uint8(TK_UPDATE)
		}
		(*TTriggerStep)(unsafe.Pointer(pStep)).FpTrig = pTrigger
		(*TTrigger)(unsafe.Pointer(pTrigger)).FpSchema = (*TTable)(unsafe.Pointer(pTab)).FpSchema
		(*TTrigger)(unsafe.Pointer(pTrigger)).FpTabSchema = (*TTable)(unsafe.Pointer(pTab)).FpSchema
		*(*uintptr)(unsafe.Pointer(pFKey + 48 + uintptr(iAction)*8)) = pTrigger
		if pChanges != 0 {
			v2 = int32(TK_UPDATE)
		} else {
			v2 = int32(TK_DELETE)
		}
		(*TTrigger)(unsafe.Pointer(pTrigger)).Fop = uint8(v2)
	}
	return pTrigger
}

func _fkScanChildren(tls *libc.TLS, pParse uintptr, pSrc uintptr, pTab uintptr, pIdx uintptr, pFKey uintptr, aiCol uintptr, regData int32, nIncr int32) {
	bp := tls.Alloc(64)
	defer tls.Free(64)
	var db, pAll, pEq, pEq1, pLeft, pLeft1, pNe, pRight, pRight1, pWInfo, pWhere, v, zCol uintptr
	var i, iFkIfZero, v2 int32
	var iCol, iCol1 Ti16
	var _ TNameContext
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	pWhere = uintptr(0)
	iFkIfZero = 0
	v = _sqlite3GetVdbe(tls, pParse)
	if nIncr < 0 {
		iFkIfZero = _sqlite3VdbeAddOp2(tls, v, int32(OP_FkIfZero), int32((*TFKey)(unsafe.Pointer(pFKey)).FisDeferred), 0)
	}
	i = 0
	for {
		if !(i < (*TFKey)(unsafe.Pointer(pFKey)).FnCol) {
			break
		}
		if pIdx != 0 {
			v2 = int32(*(*Ti16)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FaiColumn + uintptr(i)*2)))
		} else {
			v2 = -int32(1)
		}
		iCol = int16(v2)
		pLeft = _exprTableRegister(tls, pParse, pTab, regData, iCol)
		if aiCol != 0 {
			v2 = *(*int32)(unsafe.Pointer(aiCol + uintptr(i)*4))
		} else {
			v2 = (*(*TsColMap)(unsafe.Pointer(pFKey + 64))).FiFrom
		}
		iCol = int16(v2)
		zCol = (*(*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer((*TFKey)(unsafe.Pointer(pFKey)).FpFrom)).FaCol + uintptr(iCol)*16))).FzCnName
		pRight = _sqlite3Expr(tls, db, int32(TK_ID), zCol)
		pEq = _sqlite3PExpr(tls, pParse, int32(TK_EQ), pLeft, pRight)
		pWhere = _sqlite3ExprAnd(tls, pParse, pWhere, pEq)
		goto _1
	_1:
		;
		i = i + 1
	}
	if pTab == (*TFKey)(unsafe.Pointer(pFKey)).FpFrom && nIncr > 0 {
		if (*TTable)(unsafe.Pointer(pTab)).FtabFlags&128 == 0 {
			pLeft1 = _exprTableRegister(tls, pParse, pTab, regData, int16(-int32(1)))
			pRight1 = _exprTableColumn(tls, db, pTab, (*(*TSrcItem)(unsafe.Pointer(pSrc + 8))).FiCursor, int16(-int32(1)))
			pNe = _sqlite3PExpr(tls, pParse, int32(TK_NE), pLeft1, pRight1)
		} else {
			pAll = uintptr(0)
			i = 0
			for {
				if !(i < int32((*TIndex)(unsafe.Pointer(pIdx)).FnKeyCol)) {
					break
				}
				iCol1 = *(*Ti16)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FaiColumn + uintptr(i)*2))
				pLeft1 = _exprTableRegister(tls, pParse, pTab, regData, iCol1)
				pRight1 = _sqlite3Expr(tls, db, int32(TK_ID), (*(*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer(pTab)).FaCol + uintptr(iCol1)*16))).FzCnName)
				pEq1 = _sqlite3PExpr(tls, pParse, int32(TK_IS), pLeft1, pRight1)
				pAll = _sqlite3ExprAnd(tls, pParse, pAll, pEq1)
				goto _4
			_4:
				;
				i = i + 1
			}
			pNe = _sqlite3PExpr(tls, pParse, int32(TK_NOT), pAll, uintptr(0))
		}
		pWhere = _sqlite3ExprAnd(tls, pParse, pWhere, pNe)
	}
	*(*[56]byte)(unsafe.Pointer(bp)) = [56]byte{}
	(*(*TNameContext)(unsafe.Pointer(bp))).FpSrcList = pSrc
	(*(*TNameContext)(unsafe.Pointer(bp))).FpParse = pParse
	_sqlite3ResolveExprNames(tls, bp, pWhere)
	if (*TParse)(unsafe.Pointer(pParse)).FnErr == 0 {
		pWInfo = _sqlite3WhereBegin(tls, pParse, pSrc, pWhere, uintptr(0), uintptr(0), uintptr(0), uint16(0), 0)
		_sqlite3VdbeAddOp2(tls, v, int32(OP_FkCounter), int32((*TFKey)(unsafe.Pointer(pFKey)).FisDeferred), nIncr)
		if pWInfo != 0 {
			_sqlite3WhereEnd(tls, pWInfo)
		}
	}
	_sqlite3ExprDelete(tls, unsafe.Pointer(db), pWhere)
	if iFkIfZero != 0 {
		_sqlite3VdbeJumpHereOrPopInst(tls, v, iFkIfZero)
	}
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

func _fts5IdxNextStmt(tls *libc.TLS, p uintptr) (r uintptr) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var pConfig uintptr
	if (*TFts5Index)(unsafe.Pointer(p)).FpIdxNextSelect == 0 {
		pConfig = (*TFts5Index)(unsafe.Pointer(p)).FpConfig
		_fts5IndexPrepareStmt(tls, p, unsafe.Pointer(p+120), Xsqlite3_mprintf(tls, __ccgo_ts+40387, libc.VaList(bp+8, (*TFts5Config)(unsafe.Pointer(pConfig)).FzDb, (*TFts5Config)(unsafe.Pointer(pConfig)).FzName)))
	}
	return (*TFts5Index)(unsafe.Pointer(p)).FpIdxNextSelect
}

func _geopolyOverlap(tls *libc.TLS, p1 uintptr, p2 uintptr) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var iMask, needSort, rc, v1 int32
	var nByte, nVertex Tsqlite3_int64
	var p, pActive, pPrev, pSeg, pThisEvent, v5 uintptr
	var rX, y, v2 float64
	var _ [4]uint8
	nVertex = int64((*TGeoPoly)(unsafe.Pointer(p1)).FnVertex + (*TGeoPoly)(unsafe.Pointer(p2)).FnVertex + 2)
	rc = 0
	needSort = 0
	pActive = uintptr(0)
	nByte = int64(uint64(32)*uint64(nVertex)*2 + uint64(48)*uint64(nVertex) + 24)
	p = Xsqlite3_malloc64(tls, uint64(nByte))
	if p == 0 {
		return -int32(1)
	}
	(*TGeoOverlap)(unsafe.Pointer(p)).FaEvent = p + 1*24
	(*TGeoOverlap)(unsafe.Pointer(p)).FaSegment = (*TGeoOverlap)(unsafe.Pointer(p)).FaEvent + uintptr(nVertex*2)*32
	v1 = int32(0)
	(*TGeoOverlap)(unsafe.Pointer(p)).FnSegment = v1
	(*TGeoOverlap)(unsafe.Pointer(p)).FnEvent = v1
	_geopolyAddSegments(tls, p, p1, uint8(1))
	_geopolyAddSegments(tls, p, p2, uint8(2))
	pThisEvent = _geopolySortEventsByX(tls, (*TGeoOverlap)(unsafe.Pointer(p)).FaEvent, (*TGeoOverlap)(unsafe.Pointer(p)).FnEvent)
	if pThisEvent != 0 && (*TGeoEvent)(unsafe.Pointer(pThisEvent)).Fx == float64(0) {
		v2 = -libc.Float64FromFloat64(1)
	} else {
		v2 = float64(0)
	}
	rX = v2
	*(*[4]byte)(unsafe.Pointer(bp)) = [4]byte{}
	for pThisEvent != 0 {
		if (*TGeoEvent)(unsafe.Pointer(pThisEvent)).Fx != rX {
			pPrev = uintptr(0)
			iMask = 0
			rX = (*TGeoEvent)(unsafe.Pointer(pThisEvent)).Fx
			if needSort != 0 {
				pActive = _geopolySortSegmentsByYAndC(tls, pActive)
				needSort = 0
			}
			pSeg = pActive
			for {
				if !(pSeg != 0) {
					break
				}
				if pPrev != 0 {
					if (*TGeoSegment)(unsafe.Pointer(pPrev)).Fy != (*TGeoSegment)(unsafe.Pointer(pSeg)).Fy {
						(*(*[4]uint8)(unsafe.Pointer(bp)))[iMask] = uint8(1)
					}
				}
				iMask = iMask ^ int32((*TGeoSegment)(unsafe.Pointer(pSeg)).Fside)
				pPrev = pSeg
				goto _3
			_3:
				;
				pSeg = (*TGeoSegment)(unsafe.Pointer(pSeg)).FpNext
			}
			pPrev = uintptr(0)
			pSeg = pActive
			for {
				if !(pSeg != 0) {
					break
				}
				y = float64((*TGeoSegment)(unsafe.Pointer(pSeg)).FC*rX) + (*TGeoSegment)(unsafe.Pointer(pSeg)).FB
				(*TGeoSegment)(unsafe.Pointer(pSeg)).Fy = y
				if pPrev != 0 {
					if (*TGeoSegment)(unsafe.Pointer(pPrev)).Fy > (*TGeoSegment)(unsafe.Pointer(pSeg)).Fy && int32((*TGeoSegment)(unsafe.Pointer(pPrev)).Fside) != int32((*TGeoSegment)(unsafe.Pointer(pSeg)).Fside) {
						rc = int32(1)
						goto geopolyOverlapDone
					} else {
						if (*TGeoSegment)(unsafe.Pointer(pPrev)).Fy != (*TGeoSegment)(unsafe.Pointer(pSeg)).Fy {
							(*(*[4]uint8)(unsafe.Pointer(bp)))[iMask] = uint8(1)
						}
					}
				}
				iMask = iMask ^ int32((*TGeoSegment)(unsafe.Pointer(pSeg)).Fside)
				pPrev = pSeg
				goto _4
			_4:
				;
				pSeg = (*TGeoSegment)(unsafe.Pointer(pSeg)).FpNext
			}
		}
		if (*TGeoEvent)(unsafe.Pointer(pThisEvent)).FeType == 0 {
			pSeg = (*TGeoEvent)(unsafe.Pointer(pThisEvent)).FpSeg
			(*TGeoSegment)(unsafe.Pointer(pSeg)).Fy = float64((*TGeoSegment)(unsafe.Pointer(pSeg)).Fy0)
			(*TGeoSegment)(unsafe.Pointer(pSeg)).FpNext = pActive
			pActive = pSeg
			needSort = int32(1)
		} else {
			if pActive == (*TGeoEvent)(unsafe.Pointer(pThisEvent)).FpSeg {
				if pActive != 0 {
					v5 = (*TGeoSegment)(unsafe.Pointer(pActive)).FpNext
				} else {
					v5 = uintptr(0)
				}
				pActive = v5
			} else {
				pSeg = pActive
				for {
					if !(pSeg != 0) {
						break
					}
					if (*TGeoSegment)(unsafe.Pointer(pSeg)).FpNext == (*TGeoEvent)(unsafe.Pointer(pThisEvent)).FpSeg {
						if (*TGeoSegment)(unsafe.Pointer(pSeg)).FpNext != 0 {
							v5 = (*TGeoSegment)(unsafe.Pointer((*TGeoSegment)(unsafe.Pointer(pSeg)).FpNext)).FpNext
						} else {
							v5 = uintptr(0)
						}
						(*TGeoSegment)(unsafe.Pointer(pSeg)).FpNext = v5
						break
					}
					goto _6
				_6:
					;
					pSeg = (*TGeoSegment)(unsafe.Pointer(pSeg)).FpNext
				}
			}
		}
		pThisEvent = (*TGeoEvent)(unsafe.Pointer(pThisEvent)).FpNext
	}
	if int32((*(*[4]uint8)(unsafe.Pointer(bp)))[int32(3)]) == 0 {
		rc = 0
	} else {
		if int32((*(*[4]uint8)(unsafe.Pointer(bp)))[int32(1)]) != 0 && int32((*(*[4]uint8)(unsafe.Pointer(bp)))[int32(2)]) == 0 {
			rc = int32(3)
		} else {
			if int32((*(*[4]uint8)(unsafe.Pointer(bp)))[int32(1)]) == 0 && int32((*(*[4]uint8)(unsafe.Pointer(bp)))[int32(2)]) != 0 {
				rc = int32(2)
			} else {
				if int32((*(*[4]uint8)(unsafe.Pointer(bp)))[int32(1)]) == 0 && int32((*(*[4]uint8)(unsafe.Pointer(bp)))[int32(2)]) == 0 {
					rc = int32(4)
				} else {
					rc = int32(1)
				}
			}
		}
	}
	goto geopolyOverlapDone
geopolyOverlapDone:
	;
	Xsqlite3_free(tls, p)
	return rc
}

func _hexFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr) {
	var c uint8
	var i, n int32
	var pBlob, z, zHex, v1 uintptr
	_ = argc
	pBlob = Xsqlite3_value_blob(tls, *(*uintptr)(unsafe.Pointer(argv)))
	n = Xsqlite3_value_bytes(tls, *(*uintptr)(unsafe.Pointer(argv)))
	v1 = _contextMalloc(tls, context, int64(n)*2+1)
	zHex = v1
	z = v1
	if zHex != 0 {
		i = 0
		for {
			if !(i < n) {
				break
			}
			c = *(*uint8)(unsafe.Pointer(pBlob))
			v1 = z
			z = z + 1
			*(*int8)(unsafe.Pointer(v1)) = _hexdigits[int32(c)>>4&15]
			v1 = z
			z = z + 1
			*(*int8)(unsafe.Pointer(v1)) = _hexdigits[int32(c)&15]
			goto _2
		_2:
			;
			i = i + 1
			pBlob = pBlob + 1
		}
		*(*int8)(unsafe.Pointer(z)) = 0
		Xsqlite3_result_text64(tls, context, zHex, uint64(int64(z)-int64(zHex)), __ccgo_fp(callbackXsqlite3_free()), uint8(SQLITE_UTF8_ZT))
	}
}

func _isSetNullAction(tls *libc.TLS, pParse uintptr, pFKey uintptr) (r int32) {
	var p, pTop, v1 uintptr
	if (*TParse)(unsafe.Pointer(pParse)).FpToplevel != 0 {
		v1 = (*TParse)(unsafe.Pointer(pParse)).FpToplevel
	} else {
		v1 = pParse
	}
	pTop = v1
	if (*TParse)(unsafe.Pointer(pTop)).FpTriggerPrg != 0 {
		p = (*TTriggerPrg)(unsafe.Pointer((*TParse)(unsafe.Pointer(pTop)).FpTriggerPrg)).FpTrigger
		if p == *(*uintptr)(unsafe.Pointer(pFKey + 48)) && int32(*(*Tu8)(unsafe.Pointer(pFKey + 45))) == 8 || p == *(*uintptr)(unsafe.Pointer(pFKey + 48 + 1*8)) && int32(*(*Tu8)(unsafe.Pointer(pFKey + 45 + 1))) == 8 {
			return int32(1)
		}
	}
	return 0
}

func _makeColumnPartOfPrimaryKey(tls *libc.TLS, pParse uintptr, pCol uintptr) {
	var v1 uintptr
	v1 = pCol + 14
	*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) | int32(1))
	if int32((*TColumn)(unsafe.Pointer(pCol)).FcolFlags)&96 != 0 {
		_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+15049, 0)
	}
}

func _memjrnlRead(tls *libc.TLS, pJfd uintptr, zBuf uintptr, iAmt int32, iOfst Tsqlite_int64) (r int32) {
	var iChunkOffset, iSpace, nCopy, nRead, v5 int32
	var iOff Tsqlite3_int64
	var p, pChunk, zOut, v2 uintptr
	var v3 bool
	var v6 int64
	p = pJfd
	zOut = zBuf
	nRead = iAmt
	if int64(iAmt)+iOfst > (*TMemJournal)(unsafe.Pointer(p)).Fendpoint.FiOffset {
		return int32(522)
	}
	if (*TMemJournal)(unsafe.Pointer(p)).Freadpoint.FiOffset != iOfst || iOfst == 0 {
		iOff = 0
		pChunk = (*TMemJournal)(unsafe.Pointer(p)).FpFirst
		for {
			if !(pChunk != 0 && iOff+int64((*TMemJournal)(unsafe.Pointer(p)).FnChunkSize) <= iOfst) {
				break
			}
			iOff = iOff + int64((*TMemJournal)(unsafe.Pointer(p)).FnChunkSize)
			goto _1
		_1:
			;
			pChunk = (*TFileChunk)(unsafe.Pointer(pChunk)).FpNext
		}
	} else {
		pChunk = (*TMemJournal)(unsafe.Pointer(p)).Freadpoint.FpChunk
	}
	iChunkOffset = int32(iOfst % int64((*TMemJournal)(unsafe.Pointer(p)).FnChunkSize))
	for {
		iSpace = (*TMemJournal)(unsafe.Pointer(p)).FnChunkSize - iChunkOffset
		if nRead < (*TMemJournal)(unsafe.Pointer(p)).FnChunkSize-iChunkOffset {
			v5 = nRead
		} else {
			v5 = (*TMemJournal)(unsafe.Pointer(p)).FnChunkSize - iChunkOffset
		}
		nCopy = v5
		libc.Xmemcpy(tls, zOut, pChunk+8+uintptr(iChunkOffset), uint64(nCopy))
		zOut = zOut + uintptr(nCopy)
		nRead = nRead - iSpace
		iChunkOffset = 0
		goto _4
	_4:
		;
		if v3 = nRead >= 0; v3 {
			v2 = (*TFileChunk)(unsafe.Pointer(pChunk)).FpNext
			pChunk = v2
		}
		if !(v3 && v2 != 0 && nRead > 0) {
			break
		}
	}
	if pChunk != 0 {
		v6 = iOfst + int64(iAmt)
	} else {
		v6 = 0
	}
	(*TMemJournal)(unsafe.Pointer(p)).Freadpoint.FiOffset = v6
	(*TMemJournal)(unsafe.Pointer(p)).Freadpoint.FpChunk = pChunk
	return SQLITE_OK
}

func _openStatTable(tls *libc.TLS, pParse uintptr, iDb int32, iStatCur int32, zWhere uintptr, zWhereType uintptr) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var aCreateTbl [3]Tu8
	var aRoot [3]Tu32
	var db, pDb, pStat, v, zTab, v3 uintptr
	var i, nToOpen, v1 int32
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	v = _sqlite3GetVdbe(tls, pParse)
	if (*Tsqlite3)(unsafe.Pointer(db)).FdbOptFlags&uint32(2048) == 0 {
		v1 = int32(2)
	} else {
		v1 = int32(1)
	}
	nToOpen = v1
	if v == 0 {
		return
	}
	pDb = (*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb)*32
	i = 0
	for {
		if !(i < int32(uint64(48)/uint64(16))) {
			break
		}
		zTab = _aTable[i].FzName
		aCreateTbl[i] = uint8(0)
		v3 = _sqlite3FindTable(tls, db, zTab, (*TDb)(unsafe.Pointer(pDb)).FzDbSName)
		pStat = v3
		if v3 == 0 {
			if i < nToOpen {
				_sqlite3NestedParse(tls, pParse, __ccgo_ts+13854, libc.VaList(bp+8, (*TDb)(unsafe.Pointer(pDb)).FzDbSName, zTab, _aTable[i].FzCols))
				aRoot[i] = uint32((*(*struct {
					FaddrCrTab      int32
					FregRowid       int32
					FregRoot        int32
					FconstraintName TToken
				})(unsafe.Pointer(pParse + 240))).FregRoot)
				aCreateTbl[i] = uint8(OPFLAG_P2ISREG)
			}
		} else {
			aRoot[i] = (*TTable)(unsafe.Pointer(pStat)).Ftnum
			_sqlite3TableLock(tls, pParse, iDb, aRoot[i], uint8(1), zTab)
			if zWhere != 0 {
				_sqlite3NestedParse(tls, pParse, __ccgo_ts+13877, libc.VaList(bp+8, (*TDb)(unsafe.Pointer(pDb)).FzDbSName, zTab, zWhereType, zWhere))
			} else {
				if (*Tsqlite3)(unsafe.Pointer(db)).FxPreUpdateCallback != 0 {
					_sqlite3NestedParse(tls, pParse, __ccgo_ts+13907, libc.VaList(bp+8, (*TDb)(unsafe.Pointer(pDb)).FzDbSName, zTab))
				} else {
					_sqlite3VdbeAddOp2(tls, v, int32(OP_Clear), int32(aRoot[i]), iDb)
				}
			}
		}
		goto _2
	_2:
		;
		i = i + 1
	}
	i = 0
	for {
		if !(i < nToOpen) {
			break
		}
		_sqlite3VdbeAddOp4Int(tls, v, int32(OP_OpenWrite), iStatCur+i, int32(aRoot[i]), iDb, int32(3))
		_sqlite3VdbeChangeP5(tls, v, uint16(aCreateTbl[i]))
		goto _4
	_4:
		;
		i = i + 1
	}
}

func _osLocaltime(tls *libc.TLS, t uintptr, pTm uintptr) (r int32) {
	var mutex, pX, v1 uintptr
	var rc int32
	mutex = _sqlite3MutexAlloc(tls, int32(SQLITE_MUTEX_STATIC_MAIN))
	Xsqlite3_mutex_enter(tls, mutex)
	v1 = libc.X_localtime64(tls, t)
	goto _2
_2:
	pX = v1
	if _sqlite3Config.FbLocaltimeFault != 0 {
		if _sqlite3Config.FxAltLocaltime != 0 && 0 == (*(*func(*libc.TLS, uintptr, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{_sqlite3Config.FxAltLocaltime})))(tls, t, pTm) {
			pX = pTm
		} else {
			pX = uintptr(0)
		}
	}
	if pX != 0 {
		*(*Ttm)(unsafe.Pointer(pTm)) = *(*Ttm)(unsafe.Pointer(pX))
	}
	Xsqlite3_mutex_leave(tls, mutex)
	rc = libc.BoolInt32(pX == 0)
	return rc
}

func _parseModifier(tls *libc.TLS, pCtx uintptr, z uintptr, n int32, p uintptr, idx int32) (r1 int32) {
	bp := tls.Alloc(160)
	defer tls.Free(160)
	var Z, day Tsqlite3_int64
	var cnt, i, rc, rx, x, y, v1 int32
	var db, z2, zCopy uintptr
	var iErr, iGuess, iOrigJD, v2 Ti64
	var r, rRounder, v11 float64
	var z0 int8
	var v4 bool
	var _ int32
	var _ int32
	var _ int32
	var _ int32
	var _ int32
	var _ TDateTime
	var _ TDateTime
	rc = int32(1)
	switch int32(_sqlite3UpperToLower[uint8(*(*int8)(unsafe.Pointer(z)))]) {
	case int32('a'):
		if Xsqlite3_stricmp(tls, z, __ccgo_ts+1290) == 0 {
			if idx > 1 {
				return int32(1)
			}
			_autoAdjustDate(tls, p)
			rc = 0
		}
	case int32('c'):
		if Xsqlite3_stricmp(tls, z, __ccgo_ts+1295) == 0 {
			_computeJD(tls, p)
			_clearYMD_HMS_TZ(tls, unsafe.Pointer(p))
			rc = 0
			(*TDateTime)(unsafe.Pointer(p)).FnFloor = 0
		}
	case int32('e'):
		if Xsqlite3_strnicmp(tls, z, __ccgo_ts+1303, int32(7)) != 0 {
			break
		}
		if !((*TDateTime)(unsafe.Pointer(p)).FvalidJD != 0) && !((*TDateTime)(unsafe.Pointer(p)).FvalidYMD != 0) && !((*TDateTime)(unsafe.Pointer(p)).FvalidHMS != 0) {
			break
		}
		z = z + 7
		_computeYMD(tls, p)
		(*TDateTime)(unsafe.Pointer(p)).FvalidHMS = int8(1)
		(*TDateTime)(unsafe.Pointer(p)).Fh = int32(23)
		(*TDateTime)(unsafe.Pointer(p)).Fm = int32(59)
		(*TDateTime)(unsafe.Pointer(p)).Fs = float64(59.999)
		libc.SetBitFieldPtr8Uint32(p+44, uint32(0), 0, 0x1)
		(*TDateTime)(unsafe.Pointer(p)).Ftz = 0
		(*TDateTime)(unsafe.Pointer(p)).FvalidJD = 0
		if Xsqlite3_stricmp(tls, z, __ccgo_ts+1311) == 0 {
			(*TDateTime)(unsafe.Pointer(p)).FD = int32(1)
			(*TDateTime)(unsafe.Pointer(p)).FM = (*TDateTime)(unsafe.Pointer(p)).FM + 1
			if (*TDateTime)(unsafe.Pointer(p)).FM > 12 {
				(*TDateTime)(unsafe.Pointer(p)).FY = (*TDateTime)(unsafe.Pointer(p)).FY + 1
				(*TDateTime)(unsafe.Pointer(p)).FM = int32(1)
			}
			_computeFloor(tls, p)
			_computeJD(tls, p)
			*(*Tsqlite3_int64)(unsafe.Pointer(p)) -= int64((int32((*TDateTime)(unsafe.Pointer(p)).FnFloor) + 1) * 86400000)
			_clearYMD_HMS_TZ(tls, unsafe.Pointer(p))
			rc = 0
		} else {
			if Xsqlite3_stricmp(tls, z, __ccgo_ts+1317) == 0 {
				(*TDateTime)(unsafe.Pointer(p)).FM = int32(12)
				(*TDateTime)(unsafe.Pointer(p)).FD = int32(31)
				rc = 0
			} else {
				if Xsqlite3_stricmp(tls, z, __ccgo_ts+1322) == 0 {
					rc = 0
				}
			}
		}
	case int32('f'):
		if Xsqlite3_stricmp(tls, z, __ccgo_ts+1326) == 0 {
			_computeJD(tls, p)
			*(*Tsqlite3_int64)(unsafe.Pointer(p)) -= int64(int32((*TDateTime)(unsafe.Pointer(p)).FnFloor) * 86400000)
			_clearYMD_HMS_TZ(tls, unsafe.Pointer(p))
			rc = 0
		}
	case int32('j'):
		if Xsqlite3_stricmp(tls, z, __ccgo_ts+1332) == 0 {
			if idx > 1 {
				return int32(1)
			}
			if (*TDateTime)(unsafe.Pointer(p)).FvalidJD != 0 && int32(uint32(*(*uint8)(unsafe.Pointer(p + 44))&0x1>>0)) != 0 {
				rc = 0
				libc.SetBitFieldPtr8Uint32(p+44, uint32(0), 0, 0x1)
			}
		}
	case int32('l'):
		if Xsqlite3_stricmp(tls, z, __ccgo_ts+1342) == 0 && _sqlite3NotPureFunc(tls, pCtx) != 0 {
			if int32(uint32(*(*uint8)(unsafe.Pointer(p + 44))&0x10>>4)) != 0 {
				v1 = SQLITE_OK
			} else {
				v1 = _toLocaltime(tls, p, pCtx)
			}
			rc = v1
			libc.SetBitFieldPtr8Uint32(p+44, uint32(0), 3, 0x8)
			libc.SetBitFieldPtr8Uint32(p+44, uint32(1), 4, 0x10)
		}
	case int32('u'):
		if Xsqlite3_stricmp(tls, z, __ccgo_ts+1352) == 0 && int32(uint32(*(*uint8)(unsafe.Pointer(p + 44))&0x1>>0)) != 0 {
			if idx > 1 {
				return int32(1)
			}
			r = float64((*TDateTime)(unsafe.Pointer(p)).Fs*float64(1000)) + float64(2.1086676e+14)
			if r >= float64(0) && r < float64(4.642690608e+14) {
				_clearYMD_HMS_TZ(tls, unsafe.Pointer(p))
				(*TDateTime)(unsafe.Pointer(p)).FiJD = int64(r + libc.Float64FromFloat64(0.5))
				(*TDateTime)(unsafe.Pointer(p)).FvalidJD = int8(1)
				libc.SetBitFieldPtr8Uint32(p+44, uint32(0), 0, 0x1)
				rc = 0
			}
		} else {
			if Xsqlite3_stricmp(tls, z, __ccgo_ts+1362) == 0 && _sqlite3NotPureFunc(tls, pCtx) != 0 {
				if int32(uint32(*(*uint8)(unsafe.Pointer(p + 44))&0x8>>3)) == 0 {
					cnt = 0
					_computeJD(tls, p)
					v2 = (*TDateTime)(unsafe.Pointer(p)).FiJD
					iOrigJD = v2
					iGuess = v2
					iErr = 0
					for {
						*(*[48]byte)(unsafe.Pointer(bp)) = [48]byte{}
						iGuess = iGuess - iErr
						(*(*TDateTime)(unsafe.Pointer(bp))).FiJD = iGuess
						(*(*TDateTime)(unsafe.Pointer(bp))).FvalidJD = int8(1)
						rc = _toLocaltime(tls, bp, pCtx)
						if rc != 0 {
							return rc
						}
						_computeJD(tls, bp)
						iErr = (*(*TDateTime)(unsafe.Pointer(bp))).FiJD - iOrigJD
						goto _5
					_5:
						;
						if v4 = iErr != 0; v4 {
							v1 = cnt
							cnt = cnt + 1
						}
						if !(v4 && v1 < 3) {
							break
						}
					}
					*(*[48]byte)(unsafe.Pointer(p)) = [48]byte{}
					(*TDateTime)(unsafe.Pointer(p)).FiJD = iGuess
					(*TDateTime)(unsafe.Pointer(p)).FvalidJD = int8(1)
					libc.SetBitFieldPtr8Uint32(p+44, uint32(1), 3, 0x8)
					libc.SetBitFieldPtr8Uint32(p+44, uint32(0), 4, 0x10)
				}
				rc = SQLITE_OK
			}
		}
	case int32('w'):
		if v4 = Xsqlite3_strnicmp(tls, z, __ccgo_ts+1366, int32(8)) == 0 && _sqlite3AtoF(tls, z+8, unsafe.Pointer(&r)) > 0 && r >= -libc.Float64FromFloat64(6) && r <= float64(6); v4 {
			v1 = int32(r)
			n = v1
		}
		if v4 && _sqlite3RealSameAsInt(tls, r, int64(v1)) != 0 {
			_computeYMD_HMS(tls, p)
			(*TDateTime)(unsafe.Pointer(p)).Ftz = 0
			(*TDateTime)(unsafe.Pointer(p)).FvalidJD = 0
			_computeJD(tls, p)
			Z = ((*TDateTime)(unsafe.Pointer(p)).FiJD + 129600000) / 86400000 % 7
			if n < 0 {
				n = -n
			}
			if Z != int64(n) {
				if Z > int64(n) {
					Z = Z - 7
				}
				*(*Tsqlite3_int64)(unsafe.Pointer(p)) += (int64(n) - Z) * 86400000
				if libc.Xstrchr(tls, z+8, int32('-')) != 0 {
					*(*Tsqlite3_int64)(unsafe.Pointer(p)) -= int64(604800000)
				}
			}
			_clearYMD_HMS_TZ(tls, unsafe.Pointer(p))
			rc = 0
		}
	case int32('s'):
		if Xsqlite3_strnicmp(tls, z, __ccgo_ts+1375, int32(9)) != 0 {
			if Xsqlite3_stricmp(tls, z, __ccgo_ts+1250) == 0 || Xsqlite3_stricmp(tls, z, __ccgo_ts+1257) == 0 {
				libc.SetBitFieldPtr8Uint32(p+44, uint32(1), 2, 0x4)
				rc = 0
			}
			break
		}
		if !((*TDateTime)(unsafe.Pointer(p)).FvalidJD != 0) && !((*TDateTime)(unsafe.Pointer(p)).FvalidYMD != 0) && !((*TDateTime)(unsafe.Pointer(p)).FvalidHMS != 0) {
			break
		}
		z = z + 9
		_computeYMD(tls, p)
		(*TDateTime)(unsafe.Pointer(p)).FvalidHMS = int8(1)
		v1 = int32(0)
		(*TDateTime)(unsafe.Pointer(p)).Fm = v1
		(*TDateTime)(unsafe.Pointer(p)).Fh = v1
		(*TDateTime)(unsafe.Pointer(p)).Fs = float64(0)
		libc.SetBitFieldPtr8Uint32(p+44, uint32(0), 0, 0x1)
		(*TDateTime)(unsafe.Pointer(p)).Ftz = 0
		(*TDateTime)(unsafe.Pointer(p)).FvalidJD = 0
		if Xsqlite3_stricmp(tls, z, __ccgo_ts+1311) == 0 {
			(*TDateTime)(unsafe.Pointer(p)).FD = int32(1)
			rc = 0
		} else {
			if Xsqlite3_stricmp(tls, z, __ccgo_ts+1317) == 0 {
				(*TDateTime)(unsafe.Pointer(p)).FM = int32(1)
				(*TDateTime)(unsafe.Pointer(p)).FD = int32(1)
				rc = 0
			} else {
				if Xsqlite3_stricmp(tls, z, __ccgo_ts+1322) == 0 {
					rc = 0
				}
			}
		}
	case int32('+'):
		fallthrough
	case int32('-'):
		fallthrough
	case int32('0'):
		fallthrough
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
		z2 = z
		db = Xsqlite3_context_db_handle(tls, pCtx)
		z0 = *(*int8)(unsafe.Pointer(z))
		n = int32(1)
		for {
			if !(*(*int8)(unsafe.Pointer(z + uintptr(n))) != 0) {
				break
			}
			if int32(*(*int8)(unsafe.Pointer(z + uintptr(n)))) == 58 {
				break
			}
			if int32(_sqlite3CtypeMap[uint8(*(*int8)(unsafe.Pointer(z + uintptr(n))))])&1 != 0 {
				break
			}
			if int32(*(*int8)(unsafe.Pointer(z + uintptr(n)))) == 45 {
				if n == 5 && _getDigits(tls, z+1, __ccgo_ts+1385, libc.VaList(bp+128, bp+48)) == 1 {
					break
				}
				if n == 6 && _getDigits(tls, z+1, __ccgo_ts+1389, libc.VaList(bp+128, bp+48)) == 1 {
					break
				}
			}
			goto _9
		_9:
			;
			n = n + 1
		}
		zCopy = _sqlite3DbStrNDup(tls, db, z, uint64(n))
		if zCopy == 0 {
			break
		}
		rx = libc.BoolInt32(_sqlite3AtoF(tls, zCopy, unsafe.Pointer(&r)) <= 0)
		_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), zCopy)
		if rx != 0 {
			break
		}
		if int32(*(*int8)(unsafe.Pointer(z + uintptr(n)))) == 45 {
			if int32(z0) != 43 && int32(z0) != 45 {
				break
			}
			if n == 5 {
				if _getDigits(tls, z+1, __ccgo_ts+1393, libc.VaList(bp+128, bp+48, bp+52, bp+56)) != 3 {
					break
				}
			} else {
				if _getDigits(tls, z+1, __ccgo_ts+1405, libc.VaList(bp+128, bp+48, bp+52, bp+56)) != 3 {
					break
				}
				z = z + 1
			}
			if *(*int32)(unsafe.Pointer(bp + 52)) >= 12 {
				break
			}
			if *(*int32)(unsafe.Pointer(bp + 56)) >= 31 {
				break
			}
			_computeYMD_HMS(tls, p)
			(*TDateTime)(unsafe.Pointer(p)).FvalidJD = 0
			if int32(z0) == 45 {
				*(*int32)(unsafe.Pointer(p + 8)) -= *(*int32)(unsafe.Pointer(bp + 48))
				*(*int32)(unsafe.Pointer(p + 12)) -= *(*int32)(unsafe.Pointer(bp + 52))
				*(*int32)(unsafe.Pointer(bp + 56)) = -*(*int32)(unsafe.Pointer(bp + 56))
			} else {
				*(*int32)(unsafe.Pointer(p + 8)) += *(*int32)(unsafe.Pointer(bp + 48))
				*(*int32)(unsafe.Pointer(p + 12)) += *(*int32)(unsafe.Pointer(bp + 52))
			}
			if (*TDateTime)(unsafe.Pointer(p)).FM > 0 {
				v1 = ((*TDateTime)(unsafe.Pointer(p)).FM - 1) / 12
			} else {
				v1 = ((*TDateTime)(unsafe.Pointer(p)).FM - 12) / 12
			}
			x = v1
			*(*int32)(unsafe.Pointer(p + 8)) += x
			*(*int32)(unsafe.Pointer(p + 12)) -= x * 12
			_computeFloor(tls, p)
			_computeJD(tls, p)
			(*TDateTime)(unsafe.Pointer(p)).FvalidHMS = 0
			(*TDateTime)(unsafe.Pointer(p)).FvalidYMD = 0
			*(*Tsqlite3_int64)(unsafe.Pointer(p)) += int64(*(*int32)(unsafe.Pointer(bp + 56))) * 86400000
			if int32(*(*int8)(unsafe.Pointer(z + 11))) == 0 {
				rc = 0
				break
			}
			if int32(_sqlite3CtypeMap[uint8(*(*int8)(unsafe.Pointer(z + 11)))])&1 != 0 && _getDigits(tls, z+12, __ccgo_ts+1222, libc.VaList(bp+128, bp+60, bp+64)) == 2 {
				z2 = z + 12
				n = int32(2)
			} else {
				break
			}
		}
		if int32(*(*int8)(unsafe.Pointer(z2 + uintptr(n)))) == 58 {
			if !(int32(_sqlite3CtypeMap[uint8(*(*int8)(unsafe.Pointer(z2)))])&int32(4) != 0) {
				z2 = z2 + 1
			}
			*(*[48]byte)(unsafe.Pointer(bp + 72)) = [48]byte{}
			if _parseHhMmSs(tls, z2, bp+72) != 0 {
				break
			}
			_computeJD(tls, bp+72)
			(*(*TDateTime)(unsafe.Pointer(bp + 72))).FiJD -= int64(43200000)
			day = (*(*TDateTime)(unsafe.Pointer(bp + 72))).FiJD / 86400000
			(*(*TDateTime)(unsafe.Pointer(bp + 72))).FiJD -= day * 86400000
			if int32(z0) == 45 {
				(*(*TDateTime)(unsafe.Pointer(bp + 72))).FiJD = -(*(*TDateTime)(unsafe.Pointer(bp + 72))).FiJD
			}
			_computeJD(tls, p)
			_clearYMD_HMS_TZ(tls, unsafe.Pointer(p))
			*(*Tsqlite3_int64)(unsafe.Pointer(p)) += (*(*TDateTime)(unsafe.Pointer(bp + 72))).FiJD
			rc = 0
			break
		}
		z = z + uintptr(n)
		for int32(_sqlite3CtypeMap[uint8(*(*int8)(unsafe.Pointer(z)))])&1 != 0 {
			z = z + 1
		}
		n = _sqlite3Strlen30(tls, z)
		if n < 3 || n > 10 {
			break
		}
		if int32(_sqlite3UpperToLower[uint8(*(*int8)(unsafe.Pointer(z + uintptr(n-1))))]) == 115 {
			n = n - 1
		}
		_computeJD(tls, p)
		if r < libc.Float64FromInt32(0) {
			v11 = -libc.Float64FromFloat64(0.5)
		} else {
			v11 = +libc.Float64FromFloat64(0.5)
		}
		rRounder = v11
		(*TDateTime)(unsafe.Pointer(p)).FnFloor = 0
		i = 0
		for {
			if !(i < int32(uint64(96)/uint64(16))) {
				break
			}
			if int32(_aXformType[i].FnName) == n && Xsqlite3_strnicmp(tls, uintptr(unsafe.Pointer(&_aXformType))+uintptr(i)*16+1, z, n) == 0 && r > float64(-_aXformType[i].FrLimit) && r < float64(_aXformType[i].FrLimit) {
				switch i {
				case int32(4):
					_computeYMD_HMS(tls, p)
					*(*int32)(unsafe.Pointer(p + 12)) += int32(r)
					if (*TDateTime)(unsafe.Pointer(p)).FM > 0 {
						v1 = ((*TDateTime)(unsafe.Pointer(p)).FM - 1) / 12
					} else {
						v1 = ((*TDateTime)(unsafe.Pointer(p)).FM - 12) / 12
					}
					x = v1
					*(*int32)(unsafe.Pointer(p + 8)) += x
					*(*int32)(unsafe.Pointer(p + 12)) -= x * 12
					_computeFloor(tls, p)
					(*TDateTime)(unsafe.Pointer(p)).FvalidJD = 0
					r = r - float64(int32(r))
				case int32(5):
					y = int32(r)
					_computeYMD_HMS(tls, p)
					*(*int32)(unsafe.Pointer(p + 8)) += y
					_computeFloor(tls, p)
					(*TDateTime)(unsafe.Pointer(p)).FvalidJD = 0
					r = r - float64(int32(r))
					break
				}
				_computeJD(tls, p)
				*(*Tsqlite3_int64)(unsafe.Pointer(p)) += int64(float64(float64(r*libc.Float64FromFloat64(1000))*float64(_aXformType[i].FrXform)) + rRounder)
				rc = 0
				break
			}
			goto _12
		_12:
			;
			i = i + 1
		}
		_clearYMD_HMS_TZ(tls, unsafe.Pointer(p))
	default:
		break
	}
	return rc
}

func _pragmaVtabColumn(tls *libc.TLS, pVtabCursor uintptr, ctx uintptr, i int32) (r int32) {
	var pCsr, pTab uintptr
	pCsr = pVtabCursor
	pTab = (*Tsqlite3_vtab_cursor)(unsafe.Pointer(pVtabCursor)).FpVtab
	if i < int32((*TPragmaVtab)(unsafe.Pointer(pTab)).FiHidden) {
		Xsqlite3_result_value(tls, ctx, Xsqlite3_column_value(tls, (*TPragmaVtabCursor)(unsafe.Pointer(pCsr)).FpPragma, i))
	} else {
		Xsqlite3_result_text(tls, ctx, *(*uintptr)(unsafe.Pointer(pCsr + 24 + uintptr(i-int32((*TPragmaVtab)(unsafe.Pointer(pTab)).FiHidden))*8)), -int32(1), uintptr(18446744073709551615))
	}
	return SQLITE_OK
}

func _recomputeColumnsNotIndexed(tls *libc.TLS, pIdx uintptr) {
	var j, x int32
	var m TBitmask
	var pTab uintptr
	m = uint64(0)
	pTab = (*TIndex)(unsafe.Pointer(pIdx)).FpTable
	j = int32((*TIndex)(unsafe.Pointer(pIdx)).FnColumn) - 1
	for {
		if !(j >= 0) {
			break
		}
		x = int32(*(*Ti16)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FaiColumn + uintptr(j)*2)))
		if x >= 0 && int32((*(*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer(pTab)).FaCol + uintptr(x)*16))).FcolFlags)&32 == 0 {
			if x < int32(63) {
				m = m | uint64(1)<<x
			}
		}
		goto _1
	_1:
		;
		j = j - 1
	}
	(*TIndex)(unsafe.Pointer(pIdx)).FcolNotIdxed = ^m
}

func _replaceFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr) {
	var cntExpand uint32
	var db, zOld, zOut, zPattern, zRep, zStr uintptr
	var i, j, nOut, v2, v3 Ti64
	var loopLimit, nPattern, nRep, nStr int32
	db = Xsqlite3_context_db_handle(tls, context)
	_ = argc
	zStr = Xsqlite3_value_text(tls, *(*uintptr)(unsafe.Pointer(argv)))
	if zStr == 0 {
		return
	}
	nStr = Xsqlite3_value_bytes(tls, *(*uintptr)(unsafe.Pointer(argv)))
	zPattern = Xsqlite3_value_text(tls, *(*uintptr)(unsafe.Pointer(argv + 1*8)))
	if zPattern == 0 {
		return
	}
	if int32(*(*uint8)(unsafe.Pointer(zPattern))) == 0 {
		Xsqlite3_result_text(tls, context, zStr, nStr, uintptr(18446744073709551615))
		return
	}
	nPattern = Xsqlite3_value_bytes(tls, *(*uintptr)(unsafe.Pointer(argv + 1*8)))
	zRep = Xsqlite3_value_text(tls, *(*uintptr)(unsafe.Pointer(argv + 2*8)))
	if zRep == 0 {
		return
	}
	nRep = Xsqlite3_value_bytes(tls, *(*uintptr)(unsafe.Pointer(argv + 2*8)))
	nOut = int64(nStr + 1)
	zOut = _contextMalloc(tls, context, nOut)
	if zOut == 0 {
		return
	}
	loopLimit = nStr - nPattern
	cntExpand = uint32(0)
	v2 = int64(0)
	j = v2
	i = v2
	for {
		if !(i <= int64(loopLimit)) {
			break
		}
		if int32(*(*uint8)(unsafe.Pointer(zStr + uintptr(i)))) != int32(*(*uint8)(unsafe.Pointer(zPattern))) || libc.Xmemcmp(tls, zStr+uintptr(i), zPattern, uint64(nPattern)) != 0 {
			v3 = j
			j = j + 1
			*(*uint8)(unsafe.Pointer(zOut + uintptr(v3))) = *(*uint8)(unsafe.Pointer(zStr + uintptr(i)))
		} else {
			if nRep > nPattern {
				nOut = nOut + int64(nRep-nPattern)
				if nOut-1 > int64(*(*int32)(unsafe.Pointer(db + 136))) {
					Xsqlite3_result_error_toobig(tls, context)
					Xsqlite3_free(tls, zOut)
					return
				}
				cntExpand = cntExpand + 1
				if cntExpand&(cntExpand-1) == 0 {
					zOld = zOut
					zOut = _sqlite3Realloc(tls, zOut, uint64(int64(int32(nOut))+(nOut-int64(nStr)-1)))
					if zOut == 0 {
						Xsqlite3_result_error_nomem(tls, context)
						Xsqlite3_free(tls, zOld)
						return
					}
				}
			}
			libc.Xmemcpy(tls, zOut+uintptr(j), zRep, uint64(nRep))
			j = j + int64(nRep)
			i = i + int64(nPattern-1)
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	libc.Xmemcpy(tls, zOut+uintptr(j), zStr+uintptr(i), uint64(int64(nStr)-i))
	j = j + (int64(nStr) - i)
	*(*uint8)(unsafe.Pointer(zOut + uintptr(j))) = uint8(0)
	Xsqlite3_result_text(tls, context, zOut, int32(j), __ccgo_fp(callbackXsqlite3_free()))
}

func _resizeIndexObject(tls *libc.TLS, pParse uintptr, pIdx uintptr, N int32) (r int32) {
	var db, zExtra uintptr
	var nByte Tu64
	if int32((*TIndex)(unsafe.Pointer(pIdx)).FnColumn) >= N {
		return SQLITE_OK
	}
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	nByte = uint64(13) * uint64(N)
	zExtra = _sqlite3DbMallocZero(tls, db, nByte)
	if zExtra == 0 {
		return int32(SQLITE_NOMEM)
	}
	libc.Xmemcpy(tls, zExtra, (*TIndex)(unsafe.Pointer(pIdx)).FazColl, uint64(8)*uint64((*TIndex)(unsafe.Pointer(pIdx)).FnColumn))
	(*TIndex)(unsafe.Pointer(pIdx)).FazColl = zExtra
	zExtra = zExtra + uintptr(uint64(8)*uint64(N))
	libc.Xmemcpy(tls, zExtra, (*TIndex)(unsafe.Pointer(pIdx)).FaiRowLogEst, uint64(2)*uint64(int32((*TIndex)(unsafe.Pointer(pIdx)).FnKeyCol)+int32(1)))
	(*TIndex)(unsafe.Pointer(pIdx)).FaiRowLogEst = zExtra
	zExtra = zExtra + uintptr(uint64(2)*uint64(N))
	libc.Xmemcpy(tls, zExtra, (*TIndex)(unsafe.Pointer(pIdx)).FaiColumn, uint64(2)*uint64((*TIndex)(unsafe.Pointer(pIdx)).FnColumn))
	(*TIndex)(unsafe.Pointer(pIdx)).FaiColumn = zExtra
	zExtra = zExtra + uintptr(uint64(2)*uint64(N))
	libc.Xmemcpy(tls, zExtra, (*TIndex)(unsafe.Pointer(pIdx)).FaSortOrder, uint64((*TIndex)(unsafe.Pointer(pIdx)).FnColumn))
	(*TIndex)(unsafe.Pointer(pIdx)).FaSortOrder = zExtra
	(*TIndex)(unsafe.Pointer(pIdx)).FnColumn = uint16(N)
	libc.SetBitFieldPtr16Uint32(pIdx+100, uint32(1), 4, 0x10)
	return SQLITE_OK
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

func _sampleCopy(tls *libc.TLS, p uintptr, pTo uintptr, pFrom uintptr) {
	(*TStatSample)(unsafe.Pointer(pTo)).FisPSample = (*TStatSample)(unsafe.Pointer(pFrom)).FisPSample
	(*TStatSample)(unsafe.Pointer(pTo)).FiCol = (*TStatSample)(unsafe.Pointer(pFrom)).FiCol
	(*TStatSample)(unsafe.Pointer(pTo)).FiHash = (*TStatSample)(unsafe.Pointer(pFrom)).FiHash
	libc.Xmemcpy(tls, (*TStatSample)(unsafe.Pointer(pTo)).FanEq, (*TStatSample)(unsafe.Pointer(pFrom)).FanEq, uint64(8)*uint64((*TStatAccum)(unsafe.Pointer(p)).FnCol))
	libc.Xmemcpy(tls, (*TStatSample)(unsafe.Pointer(pTo)).FanLt, (*TStatSample)(unsafe.Pointer(pFrom)).FanLt, uint64(8)*uint64((*TStatAccum)(unsafe.Pointer(p)).FnCol))
	libc.Xmemcpy(tls, (*TStatSample)(unsafe.Pointer(pTo)).FanDLt, (*TStatSample)(unsafe.Pointer(pFrom)).FanDLt, uint64(8)*uint64((*TStatAccum)(unsafe.Pointer(p)).FnCol))
	if (*TStatSample)(unsafe.Pointer(pFrom)).FnRowid != 0 {
		_sampleSetRowid(tls, (*TStatAccum)(unsafe.Pointer(p)).Fdb, pTo, int32((*TStatSample)(unsafe.Pointer(pFrom)).FnRowid), *(*uintptr)(unsafe.Pointer(pFrom + 24)))
	} else {
		_sampleSetRowidInt64(tls, (*TStatAccum)(unsafe.Pointer(p)).Fdb, pTo, *(*Ti64)(unsafe.Pointer(pFrom + 24)))
	}
}

func _sampleInsert(tls *libc.TLS, p uintptr, pNew uintptr, nEqZero int32) {
	var anDLt, anEq, anLt, pMin, pOld, pSample, pUpgrade uintptr
	var i, iMin int32
	pSample = uintptr(0)
	if nEqZero > (*TStatAccum)(unsafe.Pointer(p)).FnMaxEqZero {
		(*TStatAccum)(unsafe.Pointer(p)).FnMaxEqZero = nEqZero
	}
	if int32((*TStatSample)(unsafe.Pointer(pNew)).FisPSample) == 0 {
		pUpgrade = uintptr(0)
		i = (*TStatAccum)(unsafe.Pointer(p)).FnSample - 1
		for {
			if !(i >= 0) {
				break
			}
			pOld = (*TStatAccum)(unsafe.Pointer(p)).Fa + uintptr(i)*48
			if *(*TtRowcnt)(unsafe.Pointer((*TStatSample)(unsafe.Pointer(pOld)).FanEq + uintptr((*TStatSample)(unsafe.Pointer(pNew)).FiCol)*8)) == 0 {
				if (*TStatSample)(unsafe.Pointer(pOld)).FisPSample != 0 {
					return
				}
				if pUpgrade == 0 || _sampleIsBetter(tls, p, pOld, pUpgrade) != 0 {
					pUpgrade = pOld
				}
			}
			goto _1
		_1:
			;
			i = i - 1
		}
		if pUpgrade != 0 {
			(*TStatSample)(unsafe.Pointer(pUpgrade)).FiCol = (*TStatSample)(unsafe.Pointer(pNew)).FiCol
			*(*TtRowcnt)(unsafe.Pointer((*TStatSample)(unsafe.Pointer(pUpgrade)).FanEq + uintptr((*TStatSample)(unsafe.Pointer(pUpgrade)).FiCol)*8)) = *(*TtRowcnt)(unsafe.Pointer((*TStatSample)(unsafe.Pointer(pNew)).FanEq + uintptr((*TStatSample)(unsafe.Pointer(pUpgrade)).FiCol)*8))
			goto find_new_min
		}
	}
	if (*TStatAccum)(unsafe.Pointer(p)).FnSample >= (*TStatAccum)(unsafe.Pointer(p)).FmxSample {
		pMin = (*TStatAccum)(unsafe.Pointer(p)).Fa + uintptr((*TStatAccum)(unsafe.Pointer(p)).FiMin)*48
		anEq = (*TStatSample)(unsafe.Pointer(pMin)).FanEq
		anLt = (*TStatSample)(unsafe.Pointer(pMin)).FanLt
		anDLt = (*TStatSample)(unsafe.Pointer(pMin)).FanDLt
		_sampleClear(tls, (*TStatAccum)(unsafe.Pointer(p)).Fdb, pMin)
		libc.Xmemmove(tls, pMin, pMin+1*48, uint64(48)*uint64((*TStatAccum)(unsafe.Pointer(p)).FnSample-(*TStatAccum)(unsafe.Pointer(p)).FiMin-int32(1)))
		pSample = (*TStatAccum)(unsafe.Pointer(p)).Fa + uintptr((*TStatAccum)(unsafe.Pointer(p)).FnSample-1)*48
		(*TStatSample)(unsafe.Pointer(pSample)).FnRowid = uint32(0)
		(*TStatSample)(unsafe.Pointer(pSample)).FanEq = anEq
		(*TStatSample)(unsafe.Pointer(pSample)).FanDLt = anDLt
		(*TStatSample)(unsafe.Pointer(pSample)).FanLt = anLt
		(*TStatAccum)(unsafe.Pointer(p)).FnSample = (*TStatAccum)(unsafe.Pointer(p)).FmxSample - 1
	}
	pSample = (*TStatAccum)(unsafe.Pointer(p)).Fa + uintptr((*TStatAccum)(unsafe.Pointer(p)).FnSample)*48
	_sampleCopy(tls, p, pSample, pNew)
	(*TStatAccum)(unsafe.Pointer(p)).FnSample = (*TStatAccum)(unsafe.Pointer(p)).FnSample + 1
	libc.Xmemset(tls, (*TStatSample)(unsafe.Pointer(pSample)).FanEq, 0, uint64(8)*uint64(nEqZero))
	goto find_new_min
find_new_min:
	;
	if (*TStatAccum)(unsafe.Pointer(p)).FnSample >= (*TStatAccum)(unsafe.Pointer(p)).FmxSample {
		iMin = -int32(1)
		i = 0
		for {
			if !(i < (*TStatAccum)(unsafe.Pointer(p)).FmxSample) {
				break
			}
			if (*(*TStatSample)(unsafe.Pointer((*TStatAccum)(unsafe.Pointer(p)).Fa + uintptr(i)*48))).FisPSample != 0 {
				goto _2
			}
			if iMin < 0 || _sampleIsBetter(tls, p, (*TStatAccum)(unsafe.Pointer(p)).Fa+uintptr(iMin)*48, (*TStatAccum)(unsafe.Pointer(p)).Fa+uintptr(i)*48) != 0 {
				iMin = i
			}
			goto _2
		_2:
			;
			i = i + 1
		}
		(*TStatAccum)(unsafe.Pointer(p)).FiMin = iMin
	}
}

func _sampleSetRowid(tls *libc.TLS, db uintptr, p uintptr, n int32, pData uintptr) {
	if (*TStatSample)(unsafe.Pointer(p)).FnRowid != 0 {
		_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), *(*uintptr)(unsafe.Pointer(p + 24)))
	}
	*(*uintptr)(unsafe.Pointer(p + 24)) = _sqlite3DbMallocRawNN(tls, db, uint64(n))
	if *(*uintptr)(unsafe.Pointer(p + 24)) != 0 {
		(*TStatSample)(unsafe.Pointer(p)).FnRowid = uint32(n)
		libc.Xmemcpy(tls, *(*uintptr)(unsafe.Pointer(p + 24)), pData, uint64(n))
	} else {
		(*TStatSample)(unsafe.Pointer(p)).FnRowid = uint32(0)
	}
}

func _setResultStrOrError(tls *libc.TLS, pCtx uintptr, z uintptr, n int32, enc Tu8, __ccgo_fp_xDel uintptr) {
	var pOut, v1 uintptr
	var rc int32
	pOut = (*Tsqlite3_context)(unsafe.Pointer(pCtx)).FpOut
	if int32(enc) == 1 {
		rc = _sqlite3VdbeMemSetText(tls, pOut, z, int64(n), __ccgo_fp_xDel)
	} else {
		if int32(enc) == 16 {
			rc = _sqlite3VdbeMemSetText(tls, pOut, z, int64(n), __ccgo_fp_xDel)
			v1 = pOut + 20
			*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) | int32(512))
		} else {
			rc = _sqlite3VdbeMemSetStr(tls, pOut, z, int64(n), enc, __ccgo_fp_xDel)
		}
	}
	if rc != 0 {
		if rc == 18 {
			Xsqlite3_result_error_toobig(tls, pCtx)
		} else {
			Xsqlite3_result_error_nomem(tls, pCtx)
		}
		return
	}
	_sqlite3VdbeChangeEncoding(tls, pOut, int32((*Tsqlite3_context)(unsafe.Pointer(pCtx)).Fenc))
	if _sqlite3VdbeMemTooBig(tls, pOut) != 0 {
		Xsqlite3_result_error_toobig(tls, pCtx)
	}
}

func _sqlite3AddCheckConstraint(tls *libc.TLS, pParse uintptr, pCheckExpr uintptr, zStart uintptr, zEnd uintptr) {
	var db, pTab uintptr
	var t TToken
	pTab = (*TParse)(unsafe.Pointer(pParse)).FpNewTable
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	if pTab != 0 && !(int32((*TParse)(unsafe.Pointer(pParse)).FeParseMode) == int32(1)) && !(_sqlite3BtreeIsReadonly(tls, (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr((*Tsqlite3)(unsafe.Pointer(db)).Finit1.FiDb)*32))).FpBt) != 0) {
		(*TTable)(unsafe.Pointer(pTab)).FpCheck = _sqlite3ExprListAppend(tls, pParse, (*TTable)(unsafe.Pointer(pTab)).FpCheck, pCheckExpr)
		if (*(*struct {
			FaddrCrTab      int32
			FregRowid       int32
			FregRoot        int32
			FconstraintName TToken
		})(unsafe.Pointer(pParse + 240))).FconstraintName.Fn != 0 {
			_sqlite3ExprListSetName(tls, pParse, (*TTable)(unsafe.Pointer(pTab)).FpCheck, unsafe.Pointer(pParse+240+16), int32(1))
		} else {
			zStart = zStart + 1
			for {
				if !(int32(_sqlite3CtypeMap[uint8(*(*int8)(unsafe.Pointer(zStart)))])&1 != 0) {
					break
				}
				goto _1
			_1:
				;
				zStart = zStart + 1
			}
			for int32(_sqlite3CtypeMap[uint8(*(*int8)(unsafe.Pointer(zEnd + uintptr(18446744073709551615))))])&1 != 0 {
				zEnd = zEnd - 1
			}
			t.Fz = zStart
			t.Fn = uint32(int32(int64(zEnd) - int64(t.Fz)))
			_sqlite3ExprListSetName(tls, pParse, (*TTable)(unsafe.Pointer(pTab)).FpCheck, unsafe.Pointer(&t), int32(1))
		}
	} else {
		_sqlite3ExprDelete(tls, unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb), pCheckExpr)
	}
}

func _sqlite3AddColumn(tls *libc.TLS, pParse uintptr, sName TToken, sType TToken) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var aNew, db, p, pCol, z, zType, v1 uintptr
	var affinity int8
	var eType, h, szEst Tu8
	var i int32
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	eType = uint8(COLTYPE_CUSTOM)
	szEst = uint8(1)
	affinity = int8(SQLITE_AFF_BLOB)
	v1 = (*TParse)(unsafe.Pointer(pParse)).FpNewTable
	p = v1
	if v1 == 0 {
		return
	}
	if int32((*TTable)(unsafe.Pointer(p)).FnCol)+1 > *(*int32)(unsafe.Pointer(db + 136 + 2*4)) {
		_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+14897, libc.VaList(bp+8, (*TTable)(unsafe.Pointer(p)).FzName))
		return
	}
	if !(int32((*TParse)(unsafe.Pointer(pParse)).FeParseMode) >= int32(2)) {
		_sqlite3DequoteToken(tls, unsafe.Pointer(&sName))
	}
	if sType.Fn >= 16 && Xsqlite3_strnicmp(tls, sType.Fz+uintptr(sType.Fn-uint32(6)), __ccgo_ts+14920, int32(6)) == 0 {
		sType.Fn -= uint32(6)
		for sType.Fn > 0 && int32(_sqlite3CtypeMap[uint8(*(*int8)(unsafe.Pointer(sType.Fz + uintptr(sType.Fn-1))))])&1 != 0 {
			sType.Fn = sType.Fn - 1
		}
		if sType.Fn >= 9 && Xsqlite3_strnicmp(tls, sType.Fz+uintptr(sType.Fn-uint32(9)), __ccgo_ts+14927, int32(9)) == 0 {
			sType.Fn -= uint32(9)
			for sType.Fn > 0 && int32(_sqlite3CtypeMap[uint8(*(*int8)(unsafe.Pointer(sType.Fz + uintptr(sType.Fn-1))))])&1 != 0 {
				sType.Fn = sType.Fn - 1
			}
		}
	}
	if sType.Fn >= 3 {
		_sqlite3DequoteToken(tls, unsafe.Pointer(&sType))
		i = 0
		for {
			if !(i < 6) {
				break
			}
			if sType.Fn == uint32(_sqlite3StdTypeLen[i]) && Xsqlite3_strnicmp(tls, sType.Fz, _sqlite3StdType[i], int32(sType.Fn)) == 0 {
				sType.Fn = uint32(0)
				eType = uint8(i + 1)
				affinity = _sqlite3StdTypeAffinity[i]
				if int32(affinity) <= 66 {
					szEst = uint8(5)
				}
				break
			}
			goto _2
		_2:
			;
			i = i + 1
		}
	}
	z = _sqlite3DbMallocRaw(tls, db, uint64(int64(sName.Fn)+1+int64(sType.Fn)+libc.BoolInt64(sType.Fn > uint32(0))))
	if z == 0 {
		return
	}
	if int32((*TParse)(unsafe.Pointer(pParse)).FeParseMode) >= 2 {
		_sqlite3RenameTokenMap(tls, pParse, z, unsafe.Pointer(&sName))
	}
	libc.Xmemcpy(tls, z, sName.Fz, uint64(sName.Fn))
	*(*int8)(unsafe.Pointer(z + uintptr(sName.Fn))) = 0
	_sqlite3Dequote(tls, z)
	if (*TTable)(unsafe.Pointer(p)).FnCol != 0 && _sqlite3ColumnIndex(tls, p, z) >= 0 {
		_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+14937, libc.VaList(bp+8, z))
		_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), z)
		return
	}
	aNew = _sqlite3DbRealloc(tls, db, (*TTable)(unsafe.Pointer(p)).FaCol, uint64(int64((*TTable)(unsafe.Pointer(p)).FnCol)+int64(1))*16)
	if aNew == 0 {
		_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), z)
		return
	}
	(*TTable)(unsafe.Pointer(p)).FaCol = aNew
	pCol = (*TTable)(unsafe.Pointer(p)).FaCol + uintptr((*TTable)(unsafe.Pointer(p)).FnCol)*16
	*(*[16]byte)(unsafe.Pointer(pCol)) = [16]byte{}
	(*TColumn)(unsafe.Pointer(pCol)).FzCnName = z
	(*TColumn)(unsafe.Pointer(pCol)).FhName = _sqlite3StrIHash(tls, z)
	if sType.Fn == 0 {
		(*TColumn)(unsafe.Pointer(pCol)).Faffinity = affinity
		libc.SetBitFieldPtr8Uint32(pCol+8, uint32(eType), 4, 0xf0)
		(*TColumn)(unsafe.Pointer(pCol)).FszEst = szEst
	} else {
		zType = z + uintptr(_sqlite3Strlen30(tls, z)) + 1
		libc.Xmemcpy(tls, zType, sType.Fz, uint64(sType.Fn))
		*(*int8)(unsafe.Pointer(zType + uintptr(sType.Fn))) = 0
		_sqlite3Dequote(tls, zType)
		(*TColumn)(unsafe.Pointer(pCol)).Faffinity = _sqlite3AffinityType(tls, zType, pCol)
		v1 = pCol + 14
		*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) | int32(4))
	}
	if int32((*TTable)(unsafe.Pointer(p)).FnCol) <= 255 {
		h = uint8(uint64((*TColumn)(unsafe.Pointer(pCol)).FhName) % 16)
		*(*Tu8)(unsafe.Pointer(p + 104 + uintptr(h))) = uint8((*TTable)(unsafe.Pointer(p)).FnCol)
	}
	(*TTable)(unsafe.Pointer(p)).FnCol = (*TTable)(unsafe.Pointer(p)).FnCol + 1
	(*TTable)(unsafe.Pointer(p)).FnNVCol = (*TTable)(unsafe.Pointer(p)).FnNVCol + 1
	(*(*struct {
		FaddrCrTab      int32
		FregRowid       int32
		FregRoot        int32
		FconstraintName TToken
	})(unsafe.Pointer(pParse + 240))).FconstraintName.Fn = uint32(0)
}

func _sqlite3AddGenerated(tls *libc.TLS, pParse uintptr, pExpr uintptr, pType uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var eType Tu8
	var pCol, pTab, v1 uintptr
	eType = uint8(COLFLAG_VIRTUAL)
	pTab = (*TParse)(unsafe.Pointer(pParse)).FpNewTable
	if pTab == 0 {
		goto generated_done
	}
	pCol = (*TTable)(unsafe.Pointer(pTab)).FaCol + uintptr(int32((*TTable)(unsafe.Pointer(pTab)).FnCol)-1)*16
	if int32((*TParse)(unsafe.Pointer(pParse)).FeParseMode) == 1 {
		_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+15198, 0)
		goto generated_done
	}
	if int32((*TColumn)(unsafe.Pointer(pCol)).FiDflt) > 0 {
		goto generated_error
	}
	if pType != 0 {
		if (*TToken)(unsafe.Pointer(pType)).Fn == 7 && Xsqlite3_strnicmp(tls, __ccgo_ts+15241, (*TToken)(unsafe.Pointer(pType)).Fz, int32(7)) == 0 {
		} else {
			if (*TToken)(unsafe.Pointer(pType)).Fn == 6 && Xsqlite3_strnicmp(tls, __ccgo_ts+15249, (*TToken)(unsafe.Pointer(pType)).Fz, int32(6)) == 0 {
				eType = uint8(COLFLAG_STORED)
			} else {
				goto generated_error
			}
		}
	}
	if int32(eType) == 32 {
		(*TTable)(unsafe.Pointer(pTab)).FnNVCol = (*TTable)(unsafe.Pointer(pTab)).FnNVCol - 1
	}
	v1 = pCol + 14
	*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) | int32(eType))
	*(*Tu32)(unsafe.Pointer(pTab + 48)) |= uint32(eType)
	if int32((*TColumn)(unsafe.Pointer(pCol)).FcolFlags)&1 != 0 {
		_makeColumnPartOfPrimaryKey(tls, pParse, pCol)
	}
	if pExpr != 0 && int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 60 {
		pExpr = _sqlite3PExpr(tls, pParse, int32(TK_UPLUS), pExpr, uintptr(0))
	}
	if pExpr != 0 && int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) != 72 {
		(*TExpr)(unsafe.Pointer(pExpr)).FaffExpr = (*TColumn)(unsafe.Pointer(pCol)).Faffinity
	}
	_sqlite3ColumnSetExpr(tls, pParse, pTab, pCol, pExpr)
	pExpr = uintptr(0)
	goto generated_done
	goto generated_error
generated_error:
	;
	_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+15256, libc.VaList(bp+8, (*TColumn)(unsafe.Pointer(pCol)).FzCnName))
	goto generated_done
generated_done:
	;
	_sqlite3ExprDelete(tls, unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb), pExpr)
}

func _sqlite3AddPrimaryKey(tls *libc.TLS, pParse uintptr, pList uintptr, onError int32, autoInc int32, sortOrder int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var i, iCol, nTerm int32
	var pCExpr, pCExpr1, pCol, pTab uintptr
	pTab = (*TParse)(unsafe.Pointer(pParse)).FpNewTable
	pCol = uintptr(0)
	iCol = -int32(1)
	if pTab == 0 {
		goto primary_key_exit
	}
	if (*TTable)(unsafe.Pointer(pTab)).FtabFlags&4 != 0 {
		_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+15101, libc.VaList(bp+8, (*TTable)(unsafe.Pointer(pTab)).FzName))
		goto primary_key_exit
	}
	*(*Tu32)(unsafe.Pointer(pTab + 48)) |= uint32(TF_HasPrimaryKey)
	if pList == 0 {
		iCol = int32((*TTable)(unsafe.Pointer(pTab)).FnCol) - 1
		pCol = (*TTable)(unsafe.Pointer(pTab)).FaCol + uintptr(iCol)*16
		_makeColumnPartOfPrimaryKey(tls, pParse, pCol)
		nTerm = int32(1)
	} else {
		nTerm = (*TExprList)(unsafe.Pointer(pList)).FnExpr
		i = 0
		for {
			if !(i < nTerm) {
				break
			}
			pCExpr = _sqlite3ExprSkipCollate(tls, (*(*TExprList_item)(unsafe.Pointer(pList + 8 + uintptr(i)*32))).FpExpr)
			_sqlite3StringToId(tls, pCExpr)
			if int32((*TExpr)(unsafe.Pointer(pCExpr)).Fop) == 60 {
				iCol = _sqlite3ColumnIndex(tls, pTab, *(*uintptr)(unsafe.Pointer(pCExpr + 8)))
				if iCol >= 0 {
					pCol = (*TTable)(unsafe.Pointer(pTab)).FaCol + uintptr(iCol)*16
					_makeColumnPartOfPrimaryKey(tls, pParse, pCol)
				}
			}
			goto _1
		_1:
			;
			i = i + 1
		}
	}
	if nTerm == 1 && pCol != 0 && int32(uint32(*(*uint8)(unsafe.Pointer(pCol + 8))&0xf0>>4)) == 4 && sortOrder != 1 {
		if int32((*TParse)(unsafe.Pointer(pParse)).FeParseMode) >= 2 && pList != 0 {
			pCExpr1 = _sqlite3ExprSkipCollate(tls, (*(*TExprList_item)(unsafe.Pointer(pList + 8))).FpExpr)
			_sqlite3RenameTokenRemap(tls, pParse, pTab+52, pCExpr1)
		}
		(*TTable)(unsafe.Pointer(pTab)).FiPKey = int16(iCol)
		(*TTable)(unsafe.Pointer(pTab)).FkeyConf = uint8(onError)
		*(*Tu32)(unsafe.Pointer(pTab + 48)) |= uint32(autoInc * 8)
		if pList != 0 {
			(*TParse)(unsafe.Pointer(pParse)).FiPkSortOrder = (*(*TExprList_item)(unsafe.Pointer(pList + 8))).Ffg.FsortFlags
		}
		_sqlite3HasExplicitNulls(tls, pParse, pList)
	} else {
		if autoInc != 0 {
			_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+15142, 0)
		} else {
			_sqlite3CreateIndex(tls, pParse, uintptr(0), uintptr(0), uintptr(0), pList, onError, uintptr(0), uintptr(0), sortOrder, 0, uint8(SQLITE_IDXTYPE_PRIMARYKEY))
			pList = uintptr(0)
		}
	}
	goto primary_key_exit
primary_key_exit:
	;
	_sqlite3ExprListDelete(tls, unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb), pList)
	return
}

func _sqlite3AllocateIndexObject(tls *libc.TLS, db uintptr, nCol int32, nExtra int32, ppExtra unsafe.Pointer) (r uintptr) {
	var nByte Ti64
	var p, pExtra uintptr
	nByte = int64(uint64(160) + (uint64(8)*uint64(nCol)+7)&uint64(18446744073709551608) + (uint64(2)*uint64(nCol+int32(1))+uint64(2)*uint64(nCol)+uint64(1)*uint64(nCol)+7)&uint64(18446744073709551608))
	p = _sqlite3DbMallocZero(tls, db, uint64(nByte+int64(nExtra)))
	if p != 0 {
		pExtra = p + uintptr(160)
		(*TIndex)(unsafe.Pointer(p)).FazColl = pExtra
		pExtra = pExtra + uintptr((uint64(8)*uint64(nCol)+uint64(7))&uint64(18446744073709551608))
		(*TIndex)(unsafe.Pointer(p)).FaiRowLogEst = pExtra
		pExtra = pExtra + uintptr(uint64(2)*uint64(nCol+int32(1)))
		(*TIndex)(unsafe.Pointer(p)).FaiColumn = pExtra
		pExtra = pExtra + uintptr(uint64(2)*uint64(nCol))
		(*TIndex)(unsafe.Pointer(p)).FaSortOrder = pExtra
		(*TIndex)(unsafe.Pointer(p)).FnColumn = uint16(nCol)
		(*TIndex)(unsafe.Pointer(p)).FnKeyCol = uint16(nCol - int32(1))
		*(*uintptr)(ppExtra) = p + uintptr(nByte)
	}
	return p
}

func _sqlite3Analyze(tls *libc.TLS, pParse uintptr, pName1 uintptr, pName2 uintptr) {
	var db, pIdx, pTab, pTableName, v, z, zDb, v4 uintptr
	var i, iDb, v2 int32
	var v3 bool
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	if SQLITE_OK != _sqlite3ReadSchema(tls, pParse) {
		return
	}
	if pName1 == 0 {
		i = 0
		for {
			if !(i < (*Tsqlite3)(unsafe.Pointer(db)).FnDb) {
				break
			}
			if i == 1 {
				goto _1
			}
			_analyzeDatabase(tls, pParse, i)
			goto _1
		_1:
			;
			i = i + 1
		}
	} else {
		if v3 = (*TToken)(unsafe.Pointer(pName2)).Fn == 0; v3 {
			v2 = _sqlite3FindDb(tls, db, unsafe.Pointer(pName1))
			iDb = v2
		}
		if v3 && v2 >= 0 {
			_analyzeDatabase(tls, pParse, iDb)
		} else {
			iDb = _sqlite3TwoPartName(tls, pParse, pName1, pName2, unsafe.Pointer(&pTableName))
			if iDb >= 0 {
				if (*TToken)(unsafe.Pointer(pName2)).Fn != 0 {
					v4 = (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb)*32))).FzDbSName
				} else {
					v4 = uintptr(0)
				}
				zDb = v4
				z = _sqlite3NameFromToken(tls, db, unsafe.Pointer(pTableName))
				if z != 0 {
					v4 = _sqlite3FindIndex(tls, db, z, zDb)
					pIdx = v4
					if v4 != 0 {
						_analyzeTable(tls, pParse, (*TIndex)(unsafe.Pointer(pIdx)).FpTable, pIdx)
					} else {
						v4 = _sqlite3LocateTable(tls, pParse, uint32(0), z, zDb)
						pTab = v4
						if v4 != 0 {
							_analyzeTable(tls, pParse, pTab, uintptr(0))
						}
					}
					_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), z)
				}
			}
		}
	}
	if v3 = int32((*Tsqlite3)(unsafe.Pointer(db)).FnSqlExec) == 0; v3 {
		v4 = _sqlite3GetVdbe(tls, pParse)
		v = v4
	}
	if v3 && v4 != 0 {
		_sqlite3VdbeAddOp0(tls, v, int32(OP_Expire))
	}
}

func _sqlite3BeginTrigger(tls *libc.TLS, pParse uintptr, pName1 uintptr, pName2 uintptr, tr_tm int32, op int32, pColumns uintptr, pTableName uintptr, pWhen uintptr, isTemp int32, noErr int32) {
	bp := tls.Alloc(128)
	defer tls.Free(128)
	var code, iDb, iTabDb, v4 int32
	var db, pName, pTab, pTrigger, zDb, zDbTrig, zName, v1 uintptr
	var _ TDbFixer
	pTrigger = uintptr(0)
	zName = uintptr(0)
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	if isTemp != 0 {
		if (*TToken)(unsafe.Pointer(pName2)).Fn > 0 {
			_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+22816, 0)
			goto trigger_cleanup
		}
		iDb = int32(1)
		pName = pName1
	} else {
		iDb = _sqlite3TwoPartName(tls, pParse, pName1, pName2, unsafe.Pointer(&pName))
		if iDb < 0 {
			goto trigger_cleanup
		}
	}
	if !(pTableName != 0) || (*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed != 0 {
		goto trigger_cleanup
	}
	if (*Tsqlite3)(unsafe.Pointer(db)).Finit1.Fbusy != 0 && iDb != 1 {
		_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), *(*uintptr)(unsafe.Pointer(pTableName + 8 + 72)))
		*(*uintptr)(unsafe.Pointer(pTableName + 8 + 72)) = uintptr(0)
	}
	pTab = _sqlite3SrcListLookup(tls, pParse, pTableName)
	if int32((*Tsqlite3)(unsafe.Pointer(db)).Finit1.Fbusy) == 0 && (*TToken)(unsafe.Pointer(pName2)).Fn == 0 && pTab != 0 && (*TTable)(unsafe.Pointer(pTab)).FpSchema == (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + 1*32))).FpSchema {
		iDb = int32(1)
	}
	if (*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed != 0 {
		goto trigger_cleanup
	}
	_sqlite3FixInit(tls, bp, pParse, iDb, __ccgo_ts+22862, pName)
	if _sqlite3FixSrcList(tls, bp, pTableName) != 0 {
		goto trigger_cleanup
	}
	pTab = _sqlite3SrcListLookup(tls, pParse, pTableName)
	if !(pTab != 0) {
		goto trigger_orphan_error
	}
	if int32((*TTable)(unsafe.Pointer(pTab)).FeTabType) == 1 {
		_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+22870, 0)
		goto trigger_orphan_error
	}
	if (*TTable)(unsafe.Pointer(pTab)).FtabFlags&4096 != 0 && _sqlite3ReadOnlyShadowTables(tls, db) != 0 {
		_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+22911, 0)
		goto trigger_orphan_error
	}
	zName = _sqlite3NameFromToken(tls, db, unsafe.Pointer(pName))
	if zName == 0 {
		goto trigger_cleanup
	}
	if _sqlite3CheckObjectName(tls, pParse, zName, __ccgo_ts+22862, (*TTable)(unsafe.Pointer(pTab)).FzName) != 0 {
		goto trigger_cleanup
	}
	if !(int32((*TParse)(unsafe.Pointer(pParse)).FeParseMode) >= int32(2)) {
		if _sqlite3HashFind(tls, unsafe.Pointer((*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb)*32))).FpSchema+56), zName) != 0 {
			if !(noErr != 0) {
				_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+22951, libc.VaList(bp+104, pName))
			} else {
				if (*Tsqlite3)(unsafe.Pointer(db)).Finit1.Fbusy != 0 {
					_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+1730, 0)
				} else {
					_sqlite3CodeVerifySchema(tls, pParse, iDb)
				}
			}
			goto trigger_cleanup
		}
	}
	if Xsqlite3_strnicmp(tls, (*TTable)(unsafe.Pointer(pTab)).FzName, __ccgo_ts+7656, int32(7)) == 0 {
		_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+22977, 0)
		goto trigger_cleanup
	}
	if int32((*TTable)(unsafe.Pointer(pTab)).FeTabType) == 2 && tr_tm != 66 {
		if tr_tm == 33 {
			v1 = __ccgo_ts + 23015
		} else {
			v1 = __ccgo_ts + 23022
		}
		_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+23028, libc.VaList(bp+104, v1, pTableName+8))
		goto trigger_orphan_error
	}
	if !(int32((*TTable)(unsafe.Pointer(pTab)).FeTabType) == int32(2)) && tr_tm == 66 {
		_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+23065, libc.VaList(bp+104, pTableName+8))
		goto trigger_orphan_error
	}
	if !(int32((*TParse)(unsafe.Pointer(pParse)).FeParseMode) >= int32(2)) {
		iTabDb = _sqlite3SchemaToIndex(tls, db, (*TTable)(unsafe.Pointer(pTab)).FpSchema)
		code = int32(SQLITE_CREATE_TRIGGER)
		zDb = (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iTabDb)*32))).FzDbSName
		if isTemp != 0 {
			v1 = (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + 1*32))).FzDbSName
		} else {
			v1 = zDb
		}
		zDbTrig = v1
		if iTabDb == 1 || isTemp != 0 {
			code = int32(SQLITE_CREATE_TEMP_TRIGGER)
		}
		if _sqlite3AuthCheck(tls, pParse, code, zName, (*TTable)(unsafe.Pointer(pTab)).FzName, zDbTrig) != 0 {
			goto trigger_cleanup
		}
		if libc.Bool(!(int32(0) != 0)) && iTabDb == 1 {
			v1 = __ccgo_ts + 7664
		} else {
			v1 = __ccgo_ts + 7196
		}
		if _sqlite3AuthCheck(tls, pParse, int32(SQLITE_INSERT), v1, uintptr(0), zDb) != 0 {
			goto trigger_cleanup
		}
	}
	if tr_tm == 66 {
		tr_tm = int32(TK_BEFORE)
	}
	pTrigger = _sqlite3DbMallocZero(tls, db, uint64(72))
	if pTrigger == 0 {
		goto trigger_cleanup
	}
	(*TTrigger)(unsafe.Pointer(pTrigger)).FzName = zName
	zName = uintptr(0)
	(*TTrigger)(unsafe.Pointer(pTrigger)).Ftable = _sqlite3DbStrDup(tls, db, (*(*TSrcItem)(unsafe.Pointer(pTableName + 8))).FzName)
	(*TTrigger)(unsafe.Pointer(pTrigger)).FpSchema = (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb)*32))).FpSchema
	(*TTrigger)(unsafe.Pointer(pTrigger)).FpTabSchema = (*TTable)(unsafe.Pointer(pTab)).FpSchema
	(*TTrigger)(unsafe.Pointer(pTrigger)).Fop = uint8(op)
	if tr_tm == 33 {
		v4 = int32(TRIGGER_BEFORE)
	} else {
		v4 = int32(TRIGGER_AFTER)
	}
	(*TTrigger)(unsafe.Pointer(pTrigger)).Ftr_tm = uint8(v4)
	if int32((*TParse)(unsafe.Pointer(pParse)).FeParseMode) >= 2 {
		_sqlite3RenameTokenRemap(tls, pParse, (*TTrigger)(unsafe.Pointer(pTrigger)).Ftable, (*(*TSrcItem)(unsafe.Pointer(pTableName + 8))).FzName)
		(*TTrigger)(unsafe.Pointer(pTrigger)).FpWhen = pWhen
		pWhen = uintptr(0)
	} else {
		(*TTrigger)(unsafe.Pointer(pTrigger)).FpWhen = _sqlite3ExprDup(tls, db, pWhen, int32(EXPRDUP_REDUCE))
	}
	(*TTrigger)(unsafe.Pointer(pTrigger)).FpColumns = pColumns
	pColumns = uintptr(0)
	(*TParse)(unsafe.Pointer(pParse)).FpNewTrigger = pTrigger
	goto trigger_cleanup
trigger_cleanup:
	;
	_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), zName)
	_sqlite3SrcListDelete(tls, unsafe.Pointer(db), pTableName)
	_sqlite3IdListDelete(tls, unsafe.Pointer(db), pColumns)
	_sqlite3ExprDelete(tls, unsafe.Pointer(db), pWhen)
	if !((*TParse)(unsafe.Pointer(pParse)).FpNewTrigger != 0) {
		_sqlite3DeleteTrigger(tls, unsafe.Pointer(db), pTrigger)
	} else {
	}
	return
	goto trigger_orphan_error
trigger_orphan_error:
	;
	if int32((*Tsqlite3)(unsafe.Pointer(db)).Finit1.FiDb) == 1 {
		libc.SetBitFieldPtr8Uint32(db+200+8, uint32(1), 0, 0x1)
	}
	goto trigger_cleanup
}

func _sqlite3CodeRowTriggerDirect(tls *libc.TLS, pParse uintptr, p uintptr, pTab uintptr, reg int32, orconf int32, ignoreJump int32) {
	var bRecursive, v1 int32
	var pPrg, v, v2 uintptr
	v = _sqlite3GetVdbe(tls, pParse)
	pPrg = _getRowTrigger(tls, pParse, p, pTab, orconf)
	if pPrg != 0 {
		bRecursive = libc.BoolInt32((*TTrigger)(unsafe.Pointer(p)).FzName != 0 && uint64(0) == (*Tsqlite3)(unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb)).Fflags&8192)
		v2 = pParse + 60
		*(*int32)(unsafe.Pointer(v2)) = *(*int32)(unsafe.Pointer(v2)) + 1
		v1 = *(*int32)(unsafe.Pointer(v2))
		_sqlite3VdbeAddOp4(tls, v, int32(OP_Program), reg, ignoreJump, v1, (*TTriggerPrg)(unsafe.Pointer(pPrg)).FpProgram, -int32(4))
		_sqlite3VdbeChangeP5(tls, v, uint16(bRecursive))
	}
}

func _sqlite3CreateIndex(tls *libc.TLS, pParse uintptr, pName1 uintptr, pName2 uintptr, pTblName uintptr, pList uintptr, onError int32, pStart uintptr, pPIWhere uintptr, sortOrder int32, ifNotExist int32, idxType Tu8) {
	bp := tls.Alloc(144)
	defer tls.Free(144)
	var db, p, pCExpr, pCol, pDb, pExpr, pIdx, pIndex, pListItem, pLoop, pName, pNext, pPk, pTab, pThis, ppFrom, v, z1, z2, zColl, zDb, zExtra, zName, zStmt, v2 uintptr
	var i, iDb, iMem, j, k, n, n1, nColl, nExtra, nExtraCol, nName, requestedSortOrder, sortOrderMask, x, v5 int32
	var prevCol TToken
	var _ TDbFixer
	pTab = uintptr(0)
	pIndex = uintptr(0)
	zName = uintptr(0)
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	pName = uintptr(0)
	nExtra = 0
	zExtra = uintptr(0)
	pPk = uintptr(0)
	if (*TParse)(unsafe.Pointer(pParse)).FnErr != 0 {
		goto exit_create_index
	}
	if int32((*TParse)(unsafe.Pointer(pParse)).FeParseMode) == 1 && int32(idxType) != 2 {
		goto exit_create_index
	}
	if SQLITE_OK != _sqlite3ReadSchema(tls, pParse) {
		goto exit_create_index
	}
	if _sqlite3HasExplicitNulls(tls, pParse, pList) != 0 {
		goto exit_create_index
	}
	if pTblName != 0 {
		iDb = _sqlite3TwoPartName(tls, pParse, pName1, pName2, unsafe.Pointer(&pName))
		if iDb < 0 {
			goto exit_create_index
		}
		if !((*Tsqlite3)(unsafe.Pointer(db)).Finit1.Fbusy != 0) {
			pTab = _sqlite3SrcListLookup(tls, pParse, pTblName)
			if (*TToken)(unsafe.Pointer(pName2)).Fn == 0 && pTab != 0 && (*TTable)(unsafe.Pointer(pTab)).FpSchema == (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + 1*32))).FpSchema {
				iDb = int32(1)
			}
		}
		_sqlite3FixInit(tls, bp, pParse, iDb, __ccgo_ts+16357, pName)
		if _sqlite3FixSrcList(tls, bp, pTblName) != 0 {
		}
		pTab = _sqlite3LocateTableItem(tls, pParse, uint32(0), pTblName+8)
		if pTab == 0 {
			goto exit_create_index
		}
		if iDb == 1 && (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb)*32))).FpSchema != (*TTable)(unsafe.Pointer(pTab)).FpSchema {
			_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+16363, libc.VaList(bp+104, (*TTable)(unsafe.Pointer(pTab)).FzName))
			goto exit_create_index
		}
		if !((*TTable)(unsafe.Pointer(pTab)).FtabFlags&uint32(128) == uint32(0)) {
			pPk = _sqlite3PrimaryKeyIndex(tls, pTab)
		}
	} else {
		pTab = (*TParse)(unsafe.Pointer(pParse)).FpNewTable
		if !(pTab != 0) {
			goto exit_create_index
		}
		iDb = _sqlite3SchemaToIndex(tls, db, (*TTable)(unsafe.Pointer(pTab)).FpSchema)
	}
	pDb = (*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb)*32
	if Xsqlite3_strnicmp(tls, (*TTable)(unsafe.Pointer(pTab)).FzName, __ccgo_ts+7656, int32(7)) == 0 && int32((*Tsqlite3)(unsafe.Pointer(db)).Finit1.Fbusy) == 0 && pTblName != 0 {
		_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+16413, libc.VaList(bp+104, (*TTable)(unsafe.Pointer(pTab)).FzName))
		goto exit_create_index
	}
	if int32((*TTable)(unsafe.Pointer(pTab)).FeTabType) == 2 {
		_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+16441, 0)
		goto exit_create_index
	}
	if int32((*TTable)(unsafe.Pointer(pTab)).FeTabType) == 1 {
		_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+16466, 0)
		goto exit_create_index
	}
	if pName != 0 {
		zName = _sqlite3NameFromToken(tls, db, unsafe.Pointer(pName))
		if zName == 0 {
			goto exit_create_index
		}
		if SQLITE_OK != _sqlite3CheckObjectName(tls, pParse, zName, __ccgo_ts+16357, (*TTable)(unsafe.Pointer(pTab)).FzName) {
			goto exit_create_index
		}
		if !(int32((*TParse)(unsafe.Pointer(pParse)).FeParseMode) >= int32(2)) {
			if !((*Tsqlite3)(unsafe.Pointer(db)).Finit1.Fbusy != 0) {
				if _sqlite3FindTable(tls, db, zName, (*TDb)(unsafe.Pointer(pDb)).FzDbSName) != 0 {
					_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+16500, libc.VaList(bp+104, zName))
					goto exit_create_index
				}
			}
			if _sqlite3FindIndex(tls, db, zName, (*TDb)(unsafe.Pointer(pDb)).FzDbSName) != 0 {
				if !(ifNotExist != 0) {
					_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+16534, libc.VaList(bp+104, zName))
				} else {
					if (*Tsqlite3)(unsafe.Pointer(db)).Finit1.Fbusy != 0 {
						_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+1730, 0)
					} else {
						_sqlite3CodeVerifySchema(tls, pParse, iDb)
						_sqlite3ForceNotReadOnly(tls, pParse)
					}
				}
				goto exit_create_index
			}
		}
	} else {
		pLoop = (*TTable)(unsafe.Pointer(pTab)).FpIndex
		n = int32(1)
		for {
			if !(pLoop != 0) {
				break
			}
			goto _1
		_1:
			;
			pLoop = (*TIndex)(unsafe.Pointer(pLoop)).FpNext
			n = n + 1
		}
		zName = _sqlite3MPrintf(tls, db, __ccgo_ts+16558, libc.VaList(bp+104, (*TTable)(unsafe.Pointer(pTab)).FzName, n))
		if zName == 0 {
			goto exit_create_index
		}
		if int32((*TParse)(unsafe.Pointer(pParse)).FeParseMode) != PARSE_MODE_NORMAL {
			*(*int8)(unsafe.Pointer(zName + 7)) = *(*int8)(unsafe.Pointer(zName + 7)) + 1
		}
	}
	if !(int32((*TParse)(unsafe.Pointer(pParse)).FeParseMode) >= int32(2)) {
		zDb = (*TDb)(unsafe.Pointer(pDb)).FzDbSName
		if libc.Bool(!(int32(0) != 0)) && iDb == 1 {
			v2 = __ccgo_ts + 7664
		} else {
			v2 = __ccgo_ts + 7196
		}
		if _sqlite3AuthCheck(tls, pParse, int32(SQLITE_INSERT), v2, uintptr(0), zDb) != 0 {
			goto exit_create_index
		}
		i = int32(SQLITE_CREATE_INDEX)
		if libc.Bool(!(int32(0) != 0)) && iDb == 1 {
			i = int32(SQLITE_CREATE_TEMP_INDEX)
		}
		if _sqlite3AuthCheck(tls, pParse, i, zName, (*TTable)(unsafe.Pointer(pTab)).FzName, zDb) != 0 {
			goto exit_create_index
		}
	}
	if pList == 0 {
		pCol = (*TTable)(unsafe.Pointer(pTab)).FaCol + uintptr(int32((*TTable)(unsafe.Pointer(pTab)).FnCol)-1)*16
		v2 = pCol + 14
		*(*Tu16)(unsafe.Pointer(v2)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v2))) | int32(8))
		_sqlite3TokenInit(tls, unsafe.Pointer(&prevCol), (*TColumn)(unsafe.Pointer(pCol)).FzCnName)
		pList = _sqlite3ExprListAppend(tls, pParse, uintptr(0), _sqlite3ExprAlloc(tls, db, int32(TK_ID), unsafe.Pointer(&prevCol), 0))
		if pList == 0 {
			goto exit_create_index
		}
		_sqlite3ExprListSetSortOrder(tls, pList, sortOrder, -int32(1))
	} else {
		_sqlite3ExprListCheckLength(tls, pParse, pList, __ccgo_ts+16357)
		if (*TParse)(unsafe.Pointer(pParse)).FnErr != 0 {
			goto exit_create_index
		}
	}
	i = 0
	for {
		if !(i < (*TExprList)(unsafe.Pointer(pList)).FnExpr) {
			break
		}
		pExpr = (*(*TExprList_item)(unsafe.Pointer(pList + 8 + uintptr(i)*32))).FpExpr
		if int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 114 {
			nExtra = nExtra + (int32(1) + _sqlite3Strlen30(tls, *(*uintptr)(unsafe.Pointer(pExpr + 8))))
		}
		goto _4
	_4:
		;
		i = i + 1
	}
	nName = _sqlite3Strlen30(tls, zName)
	if pPk != 0 {
		v5 = int32((*TIndex)(unsafe.Pointer(pPk)).FnKeyCol)
	} else {
		v5 = int32(1)
	}
	nExtraCol = v5
	pIndex = _sqlite3AllocateIndexObject(tls, db, (*TExprList)(unsafe.Pointer(pList)).FnExpr+nExtraCol, nName+nExtra+1, unsafe.Pointer(&zExtra))
	if (*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed != 0 {
		goto exit_create_index
	}
	(*TIndex)(unsafe.Pointer(pIndex)).FzName = zExtra
	zExtra = zExtra + uintptr(nName+1)
	libc.Xmemcpy(tls, (*TIndex)(unsafe.Pointer(pIndex)).FzName, zName, uint64(nName+1))
	(*TIndex)(unsafe.Pointer(pIndex)).FpTable = pTab
	(*TIndex)(unsafe.Pointer(pIndex)).FonError = uint8(onError)
	libc.SetBitFieldPtr16Uint32(pIndex+100, libc.BoolUint32(onError != int32(0)), 3, 0x8)
	libc.SetBitFieldPtr16Uint32(pIndex+100, uint32(idxType), 0, 0x3)
	(*TIndex)(unsafe.Pointer(pIndex)).FpSchema = (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb)*32))).FpSchema
	(*TIndex)(unsafe.Pointer(pIndex)).FnKeyCol = uint16((*TExprList)(unsafe.Pointer(pList)).FnExpr)
	if pPIWhere != 0 {
		_sqlite3ResolveSelfReference(tls, pParse, pTab, int32(NC_PartIdx), pPIWhere, uintptr(0))
		(*TIndex)(unsafe.Pointer(pIndex)).FpPartIdxWhere = pPIWhere
		pPIWhere = uintptr(0)
	}
	if int32((*TSchema)(unsafe.Pointer((*TDb)(unsafe.Pointer(pDb)).FpSchema)).Ffile_format) >= 4 {
		sortOrderMask = -int32(1)
	} else {
		sortOrderMask = 0
	}
	pListItem = pList + 8
	if int32((*TParse)(unsafe.Pointer(pParse)).FeParseMode) >= 2 {
		(*TIndex)(unsafe.Pointer(pIndex)).FaColExpr = pList
		pList = uintptr(0)
	}
	i = 0
	for {
		if !(i < int32((*TIndex)(unsafe.Pointer(pIndex)).FnKeyCol)) {
			break
		}
		_sqlite3StringToId(tls, (*TExprList_item)(unsafe.Pointer(pListItem)).FpExpr)
		_sqlite3ResolveSelfReference(tls, pParse, pTab, int32(NC_IdxExpr), (*TExprList_item)(unsafe.Pointer(pListItem)).FpExpr, uintptr(0))
		if (*TParse)(unsafe.Pointer(pParse)).FnErr != 0 {
			goto exit_create_index
		}
		pCExpr = _sqlite3ExprSkipCollate(tls, (*TExprList_item)(unsafe.Pointer(pListItem)).FpExpr)
		if int32((*TExpr)(unsafe.Pointer(pCExpr)).Fop) != 168 {
			if pTab == (*TParse)(unsafe.Pointer(pParse)).FpNewTable {
				_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+16581, 0)
				goto exit_create_index
			}
			if (*TIndex)(unsafe.Pointer(pIndex)).FaColExpr == 0 {
				(*TIndex)(unsafe.Pointer(pIndex)).FaColExpr = pList
				pList = uintptr(0)
			}
			j = -int32(2)
			*(*Ti16)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIndex)).FaiColumn + uintptr(i)*2)) = int16(-2)
			libc.SetBitFieldPtr16Uint32(pIndex+100, uint32(0), 3, 0x8)
			libc.SetBitFieldPtr16Uint32(pIndex+100, uint32(1), 11, 0x800)
		} else {
			j = int32((*TExpr)(unsafe.Pointer(pCExpr)).FiColumn)
			if j < 0 {
				j = int32((*TTable)(unsafe.Pointer(pTab)).FiPKey)
			} else {
				if int32(uint32(*(*uint8)(unsafe.Pointer((*TTable)(unsafe.Pointer(pTab)).FaCol + uintptr(j)*16 + 8))&0xf>>0)) == 0 {
					libc.SetBitFieldPtr16Uint32(pIndex+100, uint32(0), 3, 0x8)
				}
				if int32((*(*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer(pTab)).FaCol + uintptr(j)*16))).FcolFlags)&32 != 0 {
					libc.SetBitFieldPtr16Uint32(pIndex+100, uint32(1), 10, 0x400)
					libc.SetBitFieldPtr16Uint32(pIndex+100, uint32(1), 11, 0x800)
				}
			}
			*(*Ti16)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIndex)).FaiColumn + uintptr(i)*2)) = int16(j)
		}
		zColl = uintptr(0)
		if int32((*TExpr)(unsafe.Pointer((*TExprList_item)(unsafe.Pointer(pListItem)).FpExpr)).Fop) == 114 {
			zColl = *(*uintptr)(unsafe.Pointer((*TExprList_item)(unsafe.Pointer(pListItem)).FpExpr + 8))
			nColl = _sqlite3Strlen30(tls, zColl) + 1
			libc.Xmemcpy(tls, zExtra, zColl, uint64(nColl))
			zColl = zExtra
			zExtra = zExtra + uintptr(nColl)
			nExtra = nExtra - nColl
		} else {
			if j >= 0 {
				zColl = _sqlite3ColumnColl(tls, (*TTable)(unsafe.Pointer(pTab)).FaCol+uintptr(j)*16)
			}
		}
		if !(zColl != 0) {
			zColl = uintptr(unsafe.Pointer(&_sqlite3StrBINARY))
		}
		if !((*Tsqlite3)(unsafe.Pointer(db)).Finit1.Fbusy != 0) && !(_sqlite3LocateCollSeq(tls, pParse, zColl) != 0) {
			goto exit_create_index
		}
		*(*uintptr)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIndex)).FazColl + uintptr(i)*8)) = zColl
		requestedSortOrder = int32((*TExprList_item)(unsafe.Pointer(pListItem)).Ffg.FsortFlags) & sortOrderMask
		*(*Tu8)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIndex)).FaSortOrder + uintptr(i))) = uint8(requestedSortOrder)
		goto _6
	_6:
		;
		i = i + 1
		pListItem += 32
	}
	if pPk != 0 {
		j = 0
		for {
			if !(j < int32((*TIndex)(unsafe.Pointer(pPk)).FnKeyCol)) {
				break
			}
			x = int32(*(*Ti16)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pPk)).FaiColumn + uintptr(j)*2)))
			if _isDupColumn(tls, pIndex, int32((*TIndex)(unsafe.Pointer(pIndex)).FnKeyCol), pPk, j) != 0 {
				(*TIndex)(unsafe.Pointer(pIndex)).FnColumn = (*TIndex)(unsafe.Pointer(pIndex)).FnColumn - 1
			} else {
				*(*Ti16)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIndex)).FaiColumn + uintptr(i)*2)) = int16(x)
				*(*uintptr)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIndex)).FazColl + uintptr(i)*8)) = *(*uintptr)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pPk)).FazColl + uintptr(j)*8))
				*(*Tu8)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIndex)).FaSortOrder + uintptr(i))) = *(*Tu8)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pPk)).FaSortOrder + uintptr(j)))
				i = i + 1
			}
			goto _7
		_7:
			;
			j = j + 1
		}
	} else {
		*(*Ti16)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIndex)).FaiColumn + uintptr(i)*2)) = int16(-1)
		*(*uintptr)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIndex)).FazColl + uintptr(i)*8)) = uintptr(unsafe.Pointer(&_sqlite3StrBINARY))
	}
	_sqlite3DefaultRowEst(tls, pIndex)
	if (*TParse)(unsafe.Pointer(pParse)).FpNewTable == 0 {
		_estimateIndexWidth(tls, pIndex)
	}
	_recomputeColumnsNotIndexed(tls, pIndex)
	if pTblName != 0 && int32((*TIndex)(unsafe.Pointer(pIndex)).FnColumn) >= int32((*TTable)(unsafe.Pointer(pTab)).FnCol) {
		libc.SetBitFieldPtr16Uint32(pIndex+100, uint32(1), 5, 0x20)
		j = 0
		for {
			if !(j < int32((*TTable)(unsafe.Pointer(pTab)).FnCol)) {
				break
			}
			if j == int32((*TTable)(unsafe.Pointer(pTab)).FiPKey) {
				goto _8
			}
			if _sqlite3TableColumnToIndex(tls, pIndex, j) >= 0 {
				goto _8
			}
			libc.SetBitFieldPtr16Uint32(pIndex+100, uint32(0), 5, 0x20)
			break
			goto _8
		_8:
			;
			j = j + 1
		}
	}
	if pTab == (*TParse)(unsafe.Pointer(pParse)).FpNewTable {
		pIdx = (*TTable)(unsafe.Pointer(pTab)).FpIndex
		for {
			if !(pIdx != 0) {
				break
			}
			if int32((*TIndex)(unsafe.Pointer(pIdx)).FnKeyCol) != int32((*TIndex)(unsafe.Pointer(pIndex)).FnKeyCol) {
				goto _9
			}
			k = 0
			for {
				if !(k < int32((*TIndex)(unsafe.Pointer(pIdx)).FnKeyCol)) {
					break
				}
				if int32(*(*Ti16)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FaiColumn + uintptr(k)*2))) != int32(*(*Ti16)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIndex)).FaiColumn + uintptr(k)*2))) {
					break
				}
				z1 = *(*uintptr)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FazColl + uintptr(k)*8))
				z2 = *(*uintptr)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIndex)).FazColl + uintptr(k)*8))
				if _sqlite3StrICmp(tls, z1, z2) != 0 {
					break
				}
				goto _10
			_10:
				;
				k = k + 1
			}
			if k == int32((*TIndex)(unsafe.Pointer(pIdx)).FnKeyCol) {
				if int32((*TIndex)(unsafe.Pointer(pIdx)).FonError) != int32((*TIndex)(unsafe.Pointer(pIndex)).FonError) {
					if !(int32((*TIndex)(unsafe.Pointer(pIdx)).FonError) == 11 || int32((*TIndex)(unsafe.Pointer(pIndex)).FonError) == 11) {
						_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+16642, libc.VaList(bp+104, 0))
					}
					if int32((*TIndex)(unsafe.Pointer(pIdx)).FonError) == 11 {
						(*TIndex)(unsafe.Pointer(pIdx)).FonError = (*TIndex)(unsafe.Pointer(pIndex)).FonError
					}
				}
				if int32(idxType) == 2 {
					libc.SetBitFieldPtr16Uint32(pIdx+100, uint32(idxType), 0, 0x3)
				}
				if int32((*TParse)(unsafe.Pointer(pParse)).FeParseMode) >= 2 {
					(*TIndex)(unsafe.Pointer(pIndex)).FpNext = (*TParse)(unsafe.Pointer(pParse)).FpNewIndex
					(*TParse)(unsafe.Pointer(pParse)).FpNewIndex = pIndex
					pIndex = uintptr(0)
				}
				goto exit_create_index
			}
			goto _9
		_9:
			;
			pIdx = (*TIndex)(unsafe.Pointer(pIdx)).FpNext
		}
	}
	if !(int32((*TParse)(unsafe.Pointer(pParse)).FeParseMode) >= int32(2)) {
		if (*Tsqlite3)(unsafe.Pointer(db)).Finit1.Fbusy != 0 {
			if pTblName != 0 {
				(*TIndex)(unsafe.Pointer(pIndex)).Ftnum = (*Tsqlite3)(unsafe.Pointer(db)).Finit1.FnewTnum
				if _sqlite3IndexHasDuplicateRootPage(tls, pIndex) != 0 {
					_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+16684, 0)
					(*TParse)(unsafe.Pointer(pParse)).Frc = _sqlite3CorruptError(tls, int32(131677))
					goto exit_create_index
				}
			}
			p = _sqlite3HashInsert(tls, (*TIndex)(unsafe.Pointer(pIndex)).FpSchema+32, (*TIndex)(unsafe.Pointer(pIndex)).FzName, pIndex)
			if p != 0 {
				_sqlite3OomFault(tls, db)
				goto exit_create_index
			}
			*(*Tu32)(unsafe.Pointer(db + 44)) |= uint32(DBFLAG_SchemaChange)
		} else {
			if (*TTable)(unsafe.Pointer(pTab)).FtabFlags&128 == 0 || pTblName != 0 {
				v2 = pParse + 60
				*(*int32)(unsafe.Pointer(v2)) = *(*int32)(unsafe.Pointer(v2)) + 1
				v5 = *(*int32)(unsafe.Pointer(v2))
				iMem = v5
				v = _sqlite3GetVdbe(tls, pParse)
				if v == 0 {
					goto exit_create_index
				}
				_sqlite3BeginWriteOperation(tls, pParse, int32(1), iDb)
				(*TIndex)(unsafe.Pointer(pIndex)).Ftnum = uint32(_sqlite3VdbeAddOp0(tls, v, int32(OP_Noop)))
				_sqlite3VdbeAddOp3(tls, v, int32(OP_CreateBtree), iDb, iMem, int32(BTREE_BLOBKEY))
				if pStart != 0 {
					n1 = int32(uint32(int32(int64((*TParse)(unsafe.Pointer(pParse)).FsLastToken.Fz)-int64((*TToken)(unsafe.Pointer(pName)).Fz))) + (*TParse)(unsafe.Pointer(pParse)).FsLastToken.Fn)
					if int32(*(*int8)(unsafe.Pointer((*TToken)(unsafe.Pointer(pName)).Fz + uintptr(n1-1)))) == 59 {
						n1 = n1 - 1
					}
					if onError == OE_None {
						v2 = __ccgo_ts + 1730
					} else {
						v2 = __ccgo_ts + 16701
					}
					zStmt = _sqlite3MPrintf(tls, db, __ccgo_ts+16709, libc.VaList(bp+104, v2, n1, (*TToken)(unsafe.Pointer(pName)).Fz))
				} else {
					zStmt = uintptr(0)
				}
				_sqlite3NestedParse(tls, pParse, __ccgo_ts+16729, libc.VaList(bp+104, (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb)*32))).FzDbSName, (*TIndex)(unsafe.Pointer(pIndex)).FzName, (*TTable)(unsafe.Pointer(pTab)).FzName, iMem, zStmt))
				_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), zStmt)
				if pTblName != 0 {
					_sqlite3RefillIndex(tls, pParse, pIndex, iMem)
					_sqlite3ChangeCookie(tls, pParse, iDb)
					_sqlite3VdbeAddParseSchemaOp(tls, v, iDb, _sqlite3MPrintf(tls, db, __ccgo_ts+16788, libc.VaList(bp+104, (*TIndex)(unsafe.Pointer(pIndex)).FzName)), uint16(0))
					_sqlite3VdbeAddOp2(tls, v, int32(OP_Expire), 0, int32(1))
				}
				_sqlite3VdbeJumpHere(tls, v, int32((*TIndex)(unsafe.Pointer(pIndex)).Ftnum))
			}
		}
	}
	if (*Tsqlite3)(unsafe.Pointer(db)).Finit1.Fbusy != 0 || pTblName == 0 {
		(*TIndex)(unsafe.Pointer(pIndex)).FpNext = (*TTable)(unsafe.Pointer(pTab)).FpIndex
		(*TTable)(unsafe.Pointer(pTab)).FpIndex = pIndex
		pIndex = uintptr(0)
	} else {
		if int32((*TParse)(unsafe.Pointer(pParse)).FeParseMode) >= 2 {
			(*TParse)(unsafe.Pointer(pParse)).FpNewIndex = pIndex
			pIndex = uintptr(0)
		}
	}
	goto exit_create_index
exit_create_index:
	;
	if pIndex != 0 {
		_sqlite3FreeIndex(tls, unsafe.Pointer(db), pIndex)
	}
	if pTab != 0 {
		ppFrom = pTab + 16
		for {
			v2 = *(*uintptr)(unsafe.Pointer(ppFrom))
			pThis = v2
			if !(v2 != 0) {
				break
			}
			if int32((*TIndex)(unsafe.Pointer(pThis)).FonError) != 5 {
				goto _14
			}
			for {
				v2 = (*TIndex)(unsafe.Pointer(pThis)).FpNext
				pNext = v2
				if !(v2 != 0 && int32((*TIndex)(unsafe.Pointer(pNext)).FonError) != 5) {
					break
				}
				*(*uintptr)(unsafe.Pointer(ppFrom)) = pNext
				(*TIndex)(unsafe.Pointer(pThis)).FpNext = (*TIndex)(unsafe.Pointer(pNext)).FpNext
				(*TIndex)(unsafe.Pointer(pNext)).FpNext = pThis
				ppFrom = pNext + 40
			}
			break
			goto _14
		_14:
			;
			ppFrom = pThis + 40
		}
	}
	_sqlite3ExprDelete(tls, unsafe.Pointer(db), pPIWhere)
	_sqlite3ExprListDelete(tls, unsafe.Pointer(db), pList)
	_sqlite3SrcListDelete(tls, unsafe.Pointer(db), pTblName)
	_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), zName)
}

func _sqlite3CreateView(tls *libc.TLS, pParse uintptr, pBegin uintptr, pName1 uintptr, pName2 uintptr, pCNames uintptr, pSelect uintptr, isTemp int32, noErr int32) {
	bp := tls.Alloc(112)
	defer tls.Free(112)
	var db, p, pName, z uintptr
	var iDb, n int32
	var _ TToken
	var _ TDbFixer
	pName = uintptr(0)
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	if int32((*TParse)(unsafe.Pointer(pParse)).FnVar) > 0 {
		_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+15742, 0)
		goto create_view_fail
	}
	_sqlite3StartTable(tls, pParse, pName1, pName2, isTemp, int32(1), 0, noErr)
	p = (*TParse)(unsafe.Pointer(pParse)).FpNewTable
	if p == 0 || (*TParse)(unsafe.Pointer(pParse)).FnErr != 0 {
		goto create_view_fail
	}
	*(*Tu32)(unsafe.Pointer(p + 48)) |= uint32(TF_NoVisibleRowid)
	_sqlite3TwoPartName(tls, pParse, pName1, pName2, unsafe.Pointer(&pName))
	iDb = _sqlite3SchemaToIndex(tls, db, (*TTable)(unsafe.Pointer(p)).FpSchema)
	_sqlite3FixInit(tls, bp+16, pParse, iDb, __ccgo_ts+12045, pName)
	if _sqlite3FixSelect(tls, bp+16, pSelect) != 0 {
		goto create_view_fail
	}
	*(*Tu32)(unsafe.Pointer(pSelect + 4)) |= uint32(SF_View)
	if int32((*TParse)(unsafe.Pointer(pParse)).FeParseMode) >= 2 {
		(*(*struct{ FpSelect uintptr })(unsafe.Pointer(&(*TTable)(unsafe.Pointer(p)).Fu))).FpSelect = pSelect
		pSelect = uintptr(0)
	} else {
		(*(*struct{ FpSelect uintptr })(unsafe.Pointer(&(*TTable)(unsafe.Pointer(p)).Fu))).FpSelect = _sqlite3SelectDup(tls, db, pSelect, int32(EXPRDUP_REDUCE))
	}
	(*TTable)(unsafe.Pointer(p)).FpCheck = _sqlite3ExprListDup(tls, db, pCNames, int32(EXPRDUP_REDUCE))
	(*TTable)(unsafe.Pointer(p)).FeTabType = uint8(TABTYP_VIEW)
	if (*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed != 0 {
		goto create_view_fail
	}
	*(*TToken)(unsafe.Pointer(bp)) = (*TParse)(unsafe.Pointer(pParse)).FsLastToken
	if int32(*(*int8)(unsafe.Pointer((*(*TToken)(unsafe.Pointer(bp))).Fz))) != 59 {
		(*(*TToken)(unsafe.Pointer(bp))).Fz += uintptr((*(*TToken)(unsafe.Pointer(bp))).Fn)
	}
	(*(*TToken)(unsafe.Pointer(bp))).Fn = uint32(0)
	n = int32(int64((*(*TToken)(unsafe.Pointer(bp))).Fz) - int64((*TToken)(unsafe.Pointer(pBegin)).Fz))
	z = (*TToken)(unsafe.Pointer(pBegin)).Fz
	for int32(_sqlite3CtypeMap[uint8(*(*int8)(unsafe.Pointer(z + uintptr(n-1))))])&1 != 0 {
		n = n - 1
	}
	(*(*TToken)(unsafe.Pointer(bp))).Fz = z + uintptr(n-1)
	(*(*TToken)(unsafe.Pointer(bp))).Fn = uint32(1)
	_sqlite3EndTable(tls, pParse, uintptr(0), bp, uint32(0), uintptr(0))
	goto create_view_fail
create_view_fail:
	;
	_sqlite3SelectDelete(tls, unsafe.Pointer(db), pSelect)
	if int32((*TParse)(unsafe.Pointer(pParse)).FeParseMode) >= 2 {
		_sqlite3RenameExprlistUnmap(tls, pParse, pCNames)
	}
	_sqlite3ExprListDelete(tls, unsafe.Pointer(db), pCNames)
	return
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

func _sqlite3DequoteToken(tls *libc.TLS, p unsafe.Pointer) {
	var i uint32
	if *(*uint32)(unsafe.Add(p, 8)) < 2 {
		return
	}
	if !(int32(_sqlite3CtypeMap[uint8(*(*int8)(unsafe.Pointer(*(*uintptr)(p))))])&int32(128) != 0) {
		return
	}
	i = uint32(1)
	for {
		if !(i < *(*uint32)(unsafe.Add(p, 8))-1) {
			break
		}
		if int32(_sqlite3CtypeMap[uint8(*(*int8)(unsafe.Pointer(*(*uintptr)(p) + uintptr(i))))])&128 != 0 {
			return
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	*(*uint32)(unsafe.Add(p, 8)) -= uint32(2)
	*(*uintptr)(p) = *(*uintptr)(p) + 1
}

func _sqlite3ExpandReturning(tls *libc.TLS, pParse uintptr, pList uintptr, pTab uintptr) (r uintptr) {
	var db, pItem, pItem1, pNew, pNewExpr, pNewExpr1, pOldExpr uintptr
	var i, jj int32
	pNew = uintptr(0)
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	i = 0
	for {
		if !(i < (*TExprList)(unsafe.Pointer(pList)).FnExpr) {
			break
		}
		pOldExpr = (*(*TExprList_item)(unsafe.Pointer(pList + 8 + uintptr(i)*32))).FpExpr
		if pOldExpr == 0 {
			goto _1
		}
		if _isAsteriskTerm(tls, pParse, pOldExpr) != 0 {
			jj = 0
			for {
				if !(jj < int32((*TTable)(unsafe.Pointer(pTab)).FnCol)) {
					break
				}
				if int32((*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer(pTab)).FaCol+uintptr(jj)*16)).FcolFlags)&2 != 0 {
					goto _2
				}
				pNewExpr = _sqlite3Expr(tls, db, int32(TK_ID), (*(*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer(pTab)).FaCol + uintptr(jj)*16))).FzCnName)
				pNew = _sqlite3ExprListAppend(tls, pParse, pNew, pNewExpr)
				if !((*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed != 0) {
					pItem = pNew + 8 + uintptr((*TExprList)(unsafe.Pointer(pNew)).FnExpr-1)*32
					(*TExprList_item)(unsafe.Pointer(pItem)).FzEName = _sqlite3DbStrDup(tls, db, (*(*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer(pTab)).FaCol + uintptr(jj)*16))).FzCnName)
					libc.SetBitFieldPtr16Uint32(pItem+16+4, uint32(0), 0, 0x3)
				}
				goto _2
			_2:
				;
				jj = jj + 1
			}
		} else {
			pNewExpr1 = _sqlite3ExprDup(tls, db, pOldExpr, 0)
			pNew = _sqlite3ExprListAppend(tls, pParse, pNew, pNewExpr1)
			if !((*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed != 0) && (*(*TExprList_item)(unsafe.Pointer(pList + 8 + uintptr(i)*32))).FzEName != 0 {
				pItem1 = pNew + 8 + uintptr((*TExprList)(unsafe.Pointer(pNew)).FnExpr-1)*32
				(*TExprList_item)(unsafe.Pointer(pItem1)).FzEName = _sqlite3DbStrDup(tls, db, (*(*TExprList_item)(unsafe.Pointer(pList + 8 + uintptr(i)*32))).FzEName)
				libc.SetBitFieldPtr16Uint32(pItem1+16+4, uint32(int32(uint32(*(*uint16)(unsafe.Pointer(pList + 8 + uintptr(i)*32 + 16 + 4))&0x3>>0))), 0, 0x3)
			}
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	return pNew
}

func _sqlite3ExprAddCollateToken(tls *libc.TLS, pParse uintptr, pExpr uintptr, pCollName unsafe.Pointer, dequote int32) (r uintptr) {
	var pNew uintptr
	if *(*uint32)(unsafe.Add(pCollName, 8)) > 0 && (*TParse)(unsafe.Pointer(pParse)).FnErr == 0 {
		pNew = _sqlite3ExprAlloc(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, int32(TK_COLLATE), pCollName, dequote)
		if pNew != 0 {
			(*TExpr)(unsafe.Pointer(pNew)).FpLeft = pExpr
			*(*Tu32)(unsafe.Pointer(pNew + 4)) |= uint32(8704)
			(*TExpr)(unsafe.Pointer(pNew)).FnHeight = (*TExpr)(unsafe.Pointer(pExpr)).FnHeight + 1
			_sqlite3ExprCheckHeight(tls, pParse, (*TExpr)(unsafe.Pointer(pNew)).FnHeight)
			pExpr = pNew
		}
	}
	return pExpr
}

func _sqlite3ExprAlloc(tls *libc.TLS, db uintptr, op int32, pToken unsafe.Pointer, dequote int32) (r uintptr) {
	var nExtra int32
	var pNew uintptr
	var v1 uint32
	if pToken != nil {
		v1 = *(*uint32)(unsafe.Add(pToken, 8)) + 1
	} else {
		v1 = uint32(0)
	}
	nExtra = int32(v1)
	pNew = _sqlite3DbMallocRawNN(tls, db, uint64(72)+uint64(nExtra))
	if pNew != 0 {
		*(*[72]byte)(unsafe.Pointer(pNew)) = [72]byte{}
		(*TExpr)(unsafe.Pointer(pNew)).Fop = uint8(op)
		(*TExpr)(unsafe.Pointer(pNew)).FiAgg = int16(-int32(1))
		if nExtra != 0 {
			*(*uintptr)(unsafe.Pointer(pNew + 8)) = pNew + 1*72
			if *(*uint32)(unsafe.Add(pToken, 8)) != 0 {
				libc.Xmemcpy(tls, *(*uintptr)(unsafe.Pointer(pNew + 8)), *(*uintptr)(pToken), uint64(*(*uint32)(unsafe.Add(pToken, 8))))
			}
			*(*int8)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pNew + 8)) + uintptr(*(*uint32)(unsafe.Add(pToken, 8))))) = 0
			if dequote != 0 && int32(_sqlite3CtypeMap[uint8(*(*int8)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pNew + 8)))))])&128 != 0 {
				_sqlite3DequoteExpr(tls, pNew)
			}
		}
		(*TExpr)(unsafe.Pointer(pNew)).FnHeight = int32(1)
	}
	return pNew
}

func _sqlite3ExprListCheckLength(tls *libc.TLS, pParse uintptr, pEList uintptr, zObject uintptr) {
	var mx int32
	mx = *(*int32)(unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb + 136 + 2*4))
	if pEList != 0 && (*TExprList)(unsafe.Pointer(pEList)).FnExpr > mx {
		bp := tls.Alloc(16)
		defer tls.Free(16)
		_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+9055, libc.VaList(bp+8, zObject))
	}
}

func _sqlite3ExprListSetName(tls *libc.TLS, pParse uintptr, pList uintptr, pName unsafe.Pointer, dequote int32) {
	var pItem uintptr
	if pList != 0 {
		pItem = pList + 8 + uintptr((*TExprList)(unsafe.Pointer(pList)).FnExpr-1)*32
		(*TExprList_item)(unsafe.Pointer(pItem)).FzEName = _sqlite3DbStrNDup(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, *(*uintptr)(pName), uint64(*(*uint32)(unsafe.Add(pName, 8))))
		if dequote != 0 {
			_sqlite3Dequote(tls, (*TExprList_item)(unsafe.Pointer(pItem)).FzEName)
			if int32((*TParse)(unsafe.Pointer(pParse)).FeParseMode) >= 2 {
				_sqlite3RenameTokenMap(tls, pParse, (*TExprList_item)(unsafe.Pointer(pItem)).FzEName, pName)
			}
		}
	}
}

func _sqlite3ExprListSetSortOrder(tls *libc.TLS, p uintptr, iSortOrder int32, eNulls int32) {
	var pItem, v1 uintptr
	if p == 0 {
		return
	}
	pItem = p + 8 + uintptr((*TExprList)(unsafe.Pointer(p)).FnExpr-1)*32
	if iSortOrder == -int32(1) {
		iSortOrder = SQLITE_SO_ASC
	}
	(*TExprList_item)(unsafe.Pointer(pItem)).Ffg.FsortFlags = uint8(iSortOrder)
	if eNulls != -int32(1) {
		libc.SetBitFieldPtr16Uint32(pItem+16+4, uint32(1), 5, 0x20)
		if iSortOrder != eNulls {
			v1 = pItem + 16
			*(*Tu8)(unsafe.Pointer(v1)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v1))) | int32(2))
		}
	}
}

func _sqlite3FkCheck(tls *libc.TLS, pParse uintptr, pTab uintptr, regOld int32, regNew int32, aChange uintptr, bChngRowid int32) {
	var aiCol unsafe.Pointer
	var aiCol1, aiFree, db, pFKey, pIdx, pIdx1, pItem, pSrc, pTo, v, zCol, zDb, v7 uintptr
	var bIgnore, eAction, i, iCol, iDb, iFromCol, iJump, iReg, isIgnoreErrors, rcauth, v4 int32
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	isIgnoreErrors = int32(Tbft(*(*uint16)(unsafe.Pointer(pParse + 40)) & 0x1 >> 0))
	if (*Tsqlite3)(unsafe.Pointer(db)).Fflags&16384 == 0 {
		return
	}
	if !(int32((*TTable)(unsafe.Pointer(pTab)).FeTabType) == int32(0)) {
		return
	}
	iDb = _sqlite3SchemaToIndex(tls, db, (*TTable)(unsafe.Pointer(pTab)).FpSchema)
	zDb = (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb)*32))).FzDbSName
	pFKey = (*(*struct {
		FaddColOffset int32
		FpFKey        uintptr
		FpDfltList    uintptr
	})(unsafe.Pointer(pTab + 64))).FpFKey
	for {
		if !(pFKey != 0) {
			break
		}
		pIdx = uintptr(0)
		aiFree = uintptr(0)
		bIgnore = 0
		if aChange != 0 && Xsqlite3_stricmp(tls, (*TTable)(unsafe.Pointer(pTab)).FzName, (*TFKey)(unsafe.Pointer(pFKey)).FzTo) != 0 && _fkChildIsModified(tls, pTab, pFKey, aChange, bChngRowid) == 0 {
			goto _1
		}
		if int32(Tbft(*(*uint16)(unsafe.Pointer(pParse + 40))&0x1>>0)) != 0 {
			pTo = _sqlite3FindTable(tls, db, (*TFKey)(unsafe.Pointer(pFKey)).FzTo, zDb)
		} else {
			pTo = _sqlite3LocateTable(tls, pParse, uint32(0), (*TFKey)(unsafe.Pointer(pFKey)).FzTo, zDb)
		}
		if !(pTo != 0) || _sqlite3FkLocateIndex(tls, pParse, pTo, pFKey, unsafe.Pointer(&pIdx), unsafe.Pointer(&aiFree)) != 0 {
			if !(isIgnoreErrors != 0) || (*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed != 0 {
				return
			}
			if pTo == 0 {
				v = _sqlite3GetVdbe(tls, pParse)
				iJump = _sqlite3VdbeCurrentAddr(tls, v) + (*TFKey)(unsafe.Pointer(pFKey)).FnCol + 1
				i = 0
				for {
					if !(i < (*TFKey)(unsafe.Pointer(pFKey)).FnCol) {
						break
					}
					iFromCol = (*(*TsColMap)(unsafe.Pointer(pFKey + 64 + uintptr(i)*16))).FiFrom
					iReg = int32(_sqlite3TableColumnToStorage(tls, (*TFKey)(unsafe.Pointer(pFKey)).FpFrom, int16(iFromCol))) + regOld + 1
					_sqlite3VdbeAddOp2(tls, v, int32(OP_IsNull), iReg, iJump)
					goto _2
				_2:
					;
					i = i + 1
				}
				_sqlite3VdbeAddOp2(tls, v, int32(OP_FkCounter), int32((*TFKey)(unsafe.Pointer(pFKey)).FisDeferred), -int32(1))
			}
			goto _1
		}
		if aiFree != 0 {
			aiCol = unsafe.Pointer(aiFree)
		} else {
			iCol = (*(*TsColMap)(unsafe.Pointer(pFKey + 64))).FiFrom
			aiCol = unsafe.Pointer(&iCol)
		}
		i = 0
		for {
			if !(i < (*TFKey)(unsafe.Pointer(pFKey)).FnCol) {
				break
			}
			if *(*int32)(unsafe.Add(aiCol, uintptr(i)*4)) == int32((*TTable)(unsafe.Pointer(pTab)).FiPKey) {
				*(*int32)(unsafe.Add(aiCol, uintptr(i)*4)) = -int32(1)
			}
			if (*Tsqlite3)(unsafe.Pointer(db)).FxAuth != 0 {
				if pIdx != 0 {
					v4 = int32(*(*Ti16)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FaiColumn + uintptr(i)*2)))
				} else {
					v4 = int32((*TTable)(unsafe.Pointer(pTo)).FiPKey)
				}
				zCol = (*(*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer(pTo)).FaCol + uintptr(v4)*16))).FzCnName
				rcauth = _sqlite3AuthReadCol(tls, pParse, (*TTable)(unsafe.Pointer(pTo)).FzName, zCol, iDb)
				bIgnore = libc.BoolInt32(rcauth == 2)
			}
			goto _3
		_3:
			;
			i = i + 1
		}
		_sqlite3TableLock(tls, pParse, iDb, (*TTable)(unsafe.Pointer(pTo)).Ftnum, uint8(0), (*TTable)(unsafe.Pointer(pTo)).FzName)
		(*TParse)(unsafe.Pointer(pParse)).FnTab = (*TParse)(unsafe.Pointer(pParse)).FnTab + 1
		if regOld != 0 {
			_fkLookupParent(tls, pParse, iDb, pTo, pIdx, pFKey, aiCol, regOld, -int32(1), bIgnore)
		}
		if regNew != 0 && !(_isSetNullAction(tls, pParse, pFKey) != 0) {
			_fkLookupParent(tls, pParse, iDb, pTo, pIdx, pFKey, aiCol, regNew, int32(1), bIgnore)
		}
		_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), aiFree)
		goto _1
	_1:
		;
		pFKey = (*TFKey)(unsafe.Pointer(pFKey)).FpNextFrom
	}
	pFKey = _sqlite3FkReferences(tls, pTab)
	for {
		if !(pFKey != 0) {
			break
		}
		pIdx1 = uintptr(0)
		aiCol1 = uintptr(0)
		if aChange != 0 && _fkParentIsModified(tls, pTab, pFKey, aChange, bChngRowid) == 0 {
			goto _5
		}
		if !((*TFKey)(unsafe.Pointer(pFKey)).FisDeferred != 0) && !((*Tsqlite3)(unsafe.Pointer(db)).Fflags&uint64(524288) != 0) && !((*TParse)(unsafe.Pointer(pParse)).FpToplevel != 0) && !((*TParse)(unsafe.Pointer(pParse)).FisMultiWrite != 0) {
			goto _5
		}
		if _sqlite3FkLocateIndex(tls, pParse, pTab, pFKey, unsafe.Pointer(&pIdx1), unsafe.Pointer(&aiCol1)) != 0 {
			if !(isIgnoreErrors != 0) || (*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed != 0 {
				return
			}
			goto _5
		}
		pSrc = _sqlite3SrcListAppend(tls, pParse, uintptr(0), uintptr(0), uintptr(0))
		if pSrc != 0 {
			pItem = pSrc + 8
			(*TSrcItem)(unsafe.Pointer(pItem)).FpSTab = (*TFKey)(unsafe.Pointer(pFKey)).FpFrom
			(*TSrcItem)(unsafe.Pointer(pItem)).FzName = (*TTable)(unsafe.Pointer((*TFKey)(unsafe.Pointer(pFKey)).FpFrom)).FzName
			(*TTable)(unsafe.Pointer((*TSrcItem)(unsafe.Pointer(pItem)).FpSTab)).FnTabRef = (*TTable)(unsafe.Pointer((*TSrcItem)(unsafe.Pointer(pItem)).FpSTab)).FnTabRef + 1
			v7 = pParse + 56
			v4 = *(*int32)(unsafe.Pointer(v7))
			*(*int32)(unsafe.Pointer(v7)) = *(*int32)(unsafe.Pointer(v7)) + 1
			(*TSrcItem)(unsafe.Pointer(pItem)).FiCursor = v4
			if regNew != 0 {
				_fkScanChildren(tls, pParse, pSrc, pTab, pIdx1, pFKey, aiCol1, regNew, -int32(1))
			}
			if regOld != 0 {
				eAction = int32(*(*Tu8)(unsafe.Pointer(pFKey + 45 + libc.BoolUintptr(aChange != 0))))
				if (*Tsqlite3)(unsafe.Pointer(db)).Fflags&uint64(34359738368) != 0 {
					eAction = OE_None
				}
				_fkScanChildren(tls, pParse, pSrc, pTab, pIdx1, pFKey, aiCol1, regOld, int32(1))
				if !((*TFKey)(unsafe.Pointer(pFKey)).FisDeferred != 0) && eAction != 10 && eAction != 8 {
					_sqlite3MayAbort(tls, pParse)
				}
			}
			(*TSrcItem)(unsafe.Pointer(pItem)).FzName = uintptr(0)
			_sqlite3SrcListDelete(tls, unsafe.Pointer(db), pSrc)
		}
		_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), aiCol1)
		goto _5
	_5:
		;
		pFKey = (*TFKey)(unsafe.Pointer(pFKey)).FpNextTo
	}
}

func _sqlite3FkLocateIndex(tls *libc.TLS, pParse uintptr, pParent uintptr, pFKey uintptr, ppIdx unsafe.Pointer, paiCol unsafe.Pointer) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var aiCol, pIdx, zDfltColl, zIdxCol, zKey uintptr
	var i, i1, j, nCol int32
	var iCol Ti16
	pIdx = uintptr(0)
	aiCol = uintptr(0)
	nCol = (*TFKey)(unsafe.Pointer(pFKey)).FnCol
	zKey = (*(*TsColMap)(unsafe.Pointer(pFKey + 64))).FzCol
	if nCol == 1 {
		if int32((*TTable)(unsafe.Pointer(pParent)).FiPKey) >= 0 {
			if !(zKey != 0) {
				return 0
			}
			if !(_sqlite3StrICmp(tls, (*(*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer(pParent)).FaCol + uintptr((*TTable)(unsafe.Pointer(pParent)).FiPKey)*16))).FzCnName, zKey) != 0) {
				return 0
			}
		}
	} else {
		if paiCol != nil {
			aiCol = _sqlite3DbMallocRawNN(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, uint64(nCol)*4)
			if !(aiCol != 0) {
				return int32(1)
			}
			*(*uintptr)(paiCol) = aiCol
		}
	}
	pIdx = (*TTable)(unsafe.Pointer(pParent)).FpIndex
	for {
		if !(pIdx != 0) {
			break
		}
		if int32((*TIndex)(unsafe.Pointer(pIdx)).FnKeyCol) == nCol && int32((*TIndex)(unsafe.Pointer(pIdx)).FonError) != OE_None && (*TIndex)(unsafe.Pointer(pIdx)).FpPartIdxWhere == 0 {
			if zKey == 0 {
				if int32(uint32(*(*uint16)(unsafe.Pointer(pIdx + 100))&0x3>>0)) == 2 {
					if aiCol != 0 {
						i = 0
						for {
							if !(i < nCol) {
								break
							}
							*(*int32)(unsafe.Pointer(aiCol + uintptr(i)*4)) = (*(*TsColMap)(unsafe.Pointer(pFKey + 64 + uintptr(i)*16))).FiFrom
							goto _2
						_2:
							;
							i = i + 1
						}
					}
					break
				}
			} else {
				i1 = 0
				for {
					if !(i1 < nCol) {
						break
					}
					iCol = *(*Ti16)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FaiColumn + uintptr(i1)*2))
					if int32(iCol) < 0 {
						break
					}
					zDfltColl = _sqlite3ColumnColl(tls, (*TTable)(unsafe.Pointer(pParent)).FaCol+uintptr(iCol)*16)
					if !(zDfltColl != 0) {
						zDfltColl = uintptr(unsafe.Pointer(&_sqlite3StrBINARY))
					}
					if _sqlite3StrICmp(tls, *(*uintptr)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FazColl + uintptr(i1)*8)), zDfltColl) != 0 {
						break
					}
					zIdxCol = (*(*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer(pParent)).FaCol + uintptr(iCol)*16))).FzCnName
					j = 0
					for {
						if !(j < nCol) {
							break
						}
						if _sqlite3StrICmp(tls, (*(*TsColMap)(unsafe.Pointer(pFKey + 64 + uintptr(j)*16))).FzCol, zIdxCol) == 0 {
							if aiCol != 0 {
								*(*int32)(unsafe.Pointer(aiCol + uintptr(i1)*4)) = (*(*TsColMap)(unsafe.Pointer(pFKey + 64 + uintptr(j)*16))).FiFrom
							}
							break
						}
						goto _4
					_4:
						;
						j = j + 1
					}
					if j == nCol {
						break
					}
					goto _3
				_3:
					;
					i1 = i1 + 1
				}
				if i1 == nCol {
					break
				}
			}
		}
		goto _1
	_1:
		;
		pIdx = (*TIndex)(unsafe.Pointer(pIdx)).FpNext
	}
	if !(pIdx != 0) {
		if !(int32(Tbft(*(*uint16)(unsafe.Pointer(pParse + 40))&0x1>>0)) != 0) {
			_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+18244, libc.VaList(bp+8, (*TTable)(unsafe.Pointer((*TFKey)(unsafe.Pointer(pFKey)).FpFrom)).FzName, (*TFKey)(unsafe.Pointer(pFKey)).FzTo))
		}
		_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb), aiCol)
		return int32(1)
	}
	*(*uintptr)(ppIdx) = pIdx
	return 0
}

func _sqlite3FkOldmask(tls *libc.TLS, pParse uintptr, pTab uintptr) (r Tu32) {
	var i int32
	var mask Tu32
	var p, pIdx uintptr
	var v3 uint32
	mask = uint32(0)
	if (*Tsqlite3)(unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb)).Fflags&16384 != 0 && int32((*TTable)(unsafe.Pointer(pTab)).FeTabType) == TABTYP_NORM {
		p = (*(*struct {
			FaddColOffset int32
			FpFKey        uintptr
			FpDfltList    uintptr
		})(unsafe.Pointer(pTab + 64))).FpFKey
		for {
			if !(p != 0) {
				break
			}
			i = 0
			for {
				if !(i < (*TFKey)(unsafe.Pointer(p)).FnCol) {
					break
				}
				if (*(*TsColMap)(unsafe.Pointer(p + 64 + uintptr(i)*16))).FiFrom > 31 {
					v3 = uint32(0xffffffff)
				} else {
					v3 = uint32(1) << (*(*TsColMap)(unsafe.Pointer(p + 64 + uintptr(i)*16))).FiFrom
				}
				mask = mask | v3
				goto _2
			_2:
				;
				i = i + 1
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
			pIdx = uintptr(0)
			_sqlite3FkLocateIndex(tls, pParse, pTab, p, unsafe.Pointer(&pIdx), nil)
			if pIdx != 0 {
				i = 0
				for {
					if !(i < int32((*TIndex)(unsafe.Pointer(pIdx)).FnKeyCol)) {
						break
					}
					if int32(*(*Ti16)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FaiColumn + uintptr(i)*2))) > 31 {
						v3 = uint32(0xffffffff)
					} else {
						v3 = uint32(1) << *(*Ti16)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FaiColumn + uintptr(i)*2))
					}
					mask = mask | v3
					goto _5
				_5:
					;
					i = i + 1
				}
			}
			goto _4
		_4:
			;
			p = (*TFKey)(unsafe.Pointer(p)).FpNextTo
		}
	}
	return mask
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

func _sqlite3GenerateColumnNames(tls *libc.TLS, pParse uintptr, pSelect unsafe.Pointer) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var db, p, pEList, pTab, pTabList, v, z, zCol, zName, zName1, v2 uintptr
	var fullName, i, iCol, srcName int32
	v = (*TParse)(unsafe.Pointer(pParse)).FpVdbe
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	if int32(Tbft(*(*uint16)(unsafe.Pointer(pParse + 40))&0x20>>5)) != 0 {
		return
	}
	for *(*uintptr)(unsafe.Add(pSelect, 72)) != 0 {
		pSelect = unsafe.Pointer(*(*uintptr)(unsafe.Add(pSelect, 72)))
	}
	pTabList = *(*uintptr)(unsafe.Add(pSelect, 32))
	pEList = *(*uintptr)(unsafe.Add(pSelect, 24))
	libc.SetBitFieldPtr16Uint32(pParse+40, uint32(1), 5, 0x20)
	fullName = libc.BoolInt32((*Tsqlite3)(unsafe.Pointer(db)).Fflags&4 != 0)
	srcName = libc.BoolInt32((*Tsqlite3)(unsafe.Pointer(db)).Fflags&64 != 0 || fullName != 0)
	_sqlite3VdbeSetNumCols(tls, v, (*TExprList)(unsafe.Pointer(pEList)).FnExpr)
	i = 0
	for {
		if !(i < (*TExprList)(unsafe.Pointer(pEList)).FnExpr) {
			break
		}
		p = (*(*TExprList_item)(unsafe.Pointer(pEList + 8 + uintptr(i)*32))).FpExpr
		if (*(*TExprList_item)(unsafe.Pointer(pEList + 8 + uintptr(i)*32))).FzEName != 0 && int32(uint32(*(*uint16)(unsafe.Pointer(pEList + 8 + uintptr(i)*32 + 16 + 4))&0x3>>0)) == ENAME_NAME {
			zName = (*(*TExprList_item)(unsafe.Pointer(pEList + 8 + uintptr(i)*32))).FzEName
			_sqlite3VdbeSetColName(tls, v, i, COLNAME_NAME, zName, uintptr(18446744073709551615))
		} else {
			if srcName != 0 && int32((*TExpr)(unsafe.Pointer(p)).Fop) == 168 {
				iCol = int32((*TExpr)(unsafe.Pointer(p)).FiColumn)
				pTab = *(*uintptr)(unsafe.Pointer(p + 64))
				if iCol < 0 {
					iCol = int32((*TTable)(unsafe.Pointer(pTab)).FiPKey)
				}
				if iCol < 0 {
					zCol = __ccgo_ts + 18908
				} else {
					zCol = (*(*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer(pTab)).FaCol + uintptr(iCol)*16))).FzCnName
				}
				if fullName != 0 {
					zName1 = uintptr(0)
					zName1 = _sqlite3MPrintf(tls, db, __ccgo_ts+14573, libc.VaList(bp+8, (*TTable)(unsafe.Pointer(pTab)).FzName, zCol))
					_sqlite3VdbeSetColName(tls, v, i, COLNAME_NAME, zName1, __ccgo_fp(callback_sqlite3RowSetClear()))
				} else {
					_sqlite3VdbeSetColName(tls, v, i, COLNAME_NAME, zCol, uintptr(18446744073709551615))
				}
			} else {
				z = (*(*TExprList_item)(unsafe.Pointer(pEList + 8 + uintptr(i)*32))).FzEName
				if z == 0 {
					v2 = _sqlite3MPrintf(tls, db, __ccgo_ts+21612, libc.VaList(bp+8, i+1))
				} else {
					v2 = _sqlite3DbStrDup(tls, db, z)
				}
				z = v2
				_sqlite3VdbeSetColName(tls, v, i, COLNAME_NAME, z, __ccgo_fp(callback_sqlite3RowSetClear()))
			}
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	_generateColumnTypes(tls, pParse, pTabList, pEList)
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

func _sqlite3NotPureFunc(tls *libc.TLS, pCtx uintptr) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var pOp, zContext, zMsg uintptr
	if (*Tsqlite3_context)(unsafe.Pointer(pCtx)).FpVdbe == 0 {
		return int32(1)
	}
	pOp = (*TVdbe)(unsafe.Pointer((*Tsqlite3_context)(unsafe.Pointer(pCtx)).FpVdbe)).FaOp + uintptr((*Tsqlite3_context)(unsafe.Pointer(pCtx)).FiOp)*24
	if int32((*TVdbeOp)(unsafe.Pointer(pOp)).Fopcode) == 66 {
		if int32((*TVdbeOp)(unsafe.Pointer(pOp)).Fp5)&4 != 0 {
			zContext = __ccgo_ts + 6334
		} else {
			if int32((*TVdbeOp)(unsafe.Pointer(pOp)).Fp5)&8 != 0 {
				zContext = __ccgo_ts + 6353
			} else {
				zContext = __ccgo_ts + 6372
			}
		}
		zMsg = Xsqlite3_mprintf(tls, __ccgo_ts+6381, libc.VaList(bp+8, (*TFuncDef)(unsafe.Pointer((*Tsqlite3_context)(unsafe.Pointer(pCtx)).FpFunc)).FzName, zContext))
		Xsqlite3_result_error(tls, pCtx, zMsg, -int32(1))
		Xsqlite3_free(tls, zMsg)
		return 0
	}
	return int32(1)
}

func _sqlite3Reindex(tls *libc.TLS, pParse uintptr, pName1 uintptr, pName2 uintptr) {
	var bAll, bMatch, iDb, iReDb, isExprIdx int32
	var db, k, pDb, pIdx, pObjName, pReIndex, pReTab, pTab, z, zColl, zDb, v1 uintptr
	var v2 bool
	z = uintptr(0)
	zDb = uintptr(0)
	iReDb = -int32(1)
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	bMatch = 0
	zColl = uintptr(0)
	pReTab = uintptr(0)
	pReIndex = uintptr(0)
	isExprIdx = 0
	bAll = 0
	if SQLITE_OK != _sqlite3ReadSchema(tls, pParse) {
		return
	}
	if pName1 == 0 {
		bMatch = int32(1)
		bAll = int32(1)
	} else {
		if pName2 == 0 || (*TToken)(unsafe.Pointer(pName2)).Fz == 0 {
			z = _sqlite3NameFromToken(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, unsafe.Pointer(pName1))
			if z == 0 {
				return
			}
		} else {
			iReDb = _sqlite3TwoPartName(tls, pParse, pName1, pName2, unsafe.Pointer(&pObjName))
			if iReDb < 0 {
				return
			}
			z = _sqlite3NameFromToken(tls, db, unsafe.Pointer(pObjName))
			if z == 0 {
				return
			}
			zDb = (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iReDb)*32))).FzDbSName
		}
	}
	if !(bAll != 0) {
		if zDb == 0 && _sqlite3StrICmp(tls, z, __ccgo_ts+17170) == 0 {
			isExprIdx = int32(1)
			bMatch = int32(1)
		}
		if zDb == 0 && _sqlite3FindCollSeq(tls, db, (*Tsqlite3)(unsafe.Pointer(db)).Fenc, z, 0) != 0 {
			zColl = z
			bMatch = int32(1)
		}
		if v2 = zColl == 0; v2 {
			v1 = _sqlite3FindTable(tls, db, z, zDb)
			pReTab = v1
		}
		if v2 && v1 != 0 {
			bMatch = int32(1)
		}
		if v2 = zColl == 0; v2 {
			v1 = _sqlite3FindIndex(tls, db, z, zDb)
			pReIndex = v1
		}
		if v2 && v1 != 0 {
			bMatch = int32(1)
		}
	}
	if bMatch != 0 {
		iDb = 0
		pDb = (*Tsqlite3)(unsafe.Pointer(db)).FaDb
		for {
			if !(iDb < (*Tsqlite3)(unsafe.Pointer(db)).FnDb) {
				break
			}
			if iReDb >= 0 && iReDb != iDb {
				goto _5
			}
			k = (*THash)(unsafe.Pointer((*TDb)(unsafe.Pointer(pDb)).FpSchema + 8)).Ffirst
			for {
				if !(k != 0) {
					break
				}
				pTab = (*THashElem)(unsafe.Pointer(k)).Fdata
				if int32((*TTable)(unsafe.Pointer(pTab)).FeTabType) == 1 {
					goto _6
				}
				pIdx = (*TTable)(unsafe.Pointer(pTab)).FpIndex
				for {
					if !(pIdx != 0) {
						break
					}
					if bAll != 0 || pTab == pReTab || pIdx == pReIndex || isExprIdx != 0 && int32(uint32(*(*uint16)(unsafe.Pointer(pIdx + 100))&0x800>>11)) != 0 || zColl != 0 && _collationMatch(tls, zColl, pIdx) != 0 {
						_sqlite3BeginWriteOperation(tls, pParse, 0, iDb)
						_sqlite3RefillIndex(tls, pParse, pIdx, -int32(1))
					}
					goto _7
				_7:
					;
					pIdx = (*TIndex)(unsafe.Pointer(pIdx)).FpNext
				}
				goto _6
			_6:
				;
				k = (*THashElem)(unsafe.Pointer(k)).Fnext
			}
			goto _5
		_5:
			;
			iDb = iDb + 1
			pDb += 32
		}
	} else {
		_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+17182, 0)
	}
	_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), z)
	return
}

func _sqlite3RenameTokenMap(tls *libc.TLS, pParse uintptr, pPtr uintptr, pToken unsafe.Pointer) (r uintptr) {
	var pNew uintptr
	if int32((*TParse)(unsafe.Pointer(pParse)).FeParseMode) != 3 {
		pNew = _sqlite3DbMallocZero(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, uint64(32))
		if pNew != 0 {
			(*TRenameToken)(unsafe.Pointer(pNew)).Fp = pPtr
			(*TRenameToken)(unsafe.Pointer(pNew)).Ft = *(*TToken)(pToken)
			(*TRenameToken)(unsafe.Pointer(pNew)).FpNext = (*TParse)(unsafe.Pointer(pParse)).FpRename
			(*TParse)(unsafe.Pointer(pParse)).FpRename = pNew
		}
	}
	return pPtr
}

func _sqlite3ReturningSubqueryVarSelect(tls *libc.TLS, NotUsed uintptr, pExpr uintptr) (r int32) {
	_ = NotUsed
	if (*TExpr)(unsafe.Pointer(pExpr)).Fflags&4096 != 0 && (*TSelect)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pExpr + 32)))).FselFlags&536870912 != 0 {
		*(*Tu32)(unsafe.Pointer(pExpr + 4)) |= uint32(64)
	}
	return WRC_Continue
}

func _sqlite3StartTable(tls *libc.TLS, pParse uintptr, pName1 uintptr, pName2 uintptr, isTemp int32, isView int32, isVirtual int32, noErr int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var addr1, fileFormat, iDb, reg1, reg2, reg3, v7, v8 int32
	var db, pName, pTable, v, zDb, zDb1, zName, v1 uintptr
	var v6 bool
	zName = uintptr(0)
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	if (*Tsqlite3)(unsafe.Pointer(db)).Finit1.Fbusy != 0 && (*Tsqlite3)(unsafe.Pointer(db)).Finit1.FnewTnum == 1 {
		iDb = int32((*Tsqlite3)(unsafe.Pointer(db)).Finit1.FiDb)
		if libc.Bool(!(int32(0) != 0)) && iDb == 1 {
			v1 = __ccgo_ts + 7664
		} else {
			v1 = __ccgo_ts + 7196
		}
		zName = _sqlite3DbStrDup(tls, db, v1)
		pName = pName1
	} else {
		iDb = _sqlite3TwoPartName(tls, pParse, pName1, pName2, unsafe.Pointer(&pName))
		if iDb < 0 {
			return
		}
		if libc.Bool(!(int32(0) != 0)) && isTemp != 0 && (*TToken)(unsafe.Pointer(pName2)).Fn > 0 && iDb != 1 {
			_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+14746, 0)
			return
		}
		if libc.Bool(!(int32(0) != 0)) && isTemp != 0 {
			iDb = int32(1)
		}
		zName = _sqlite3NameFromToken(tls, db, unsafe.Pointer(pName))
		if int32((*TParse)(unsafe.Pointer(pParse)).FeParseMode) >= 2 {
			_sqlite3RenameTokenMap(tls, pParse, zName, unsafe.Pointer(pName))
		}
	}
	(*TParse)(unsafe.Pointer(pParse)).FsNameToken = *(*TToken)(unsafe.Pointer(pName))
	if zName == 0 {
		return
	}
	if isView != 0 {
		v1 = __ccgo_ts + 12045
	} else {
		v1 = __ccgo_ts + 10277
	}
	if _sqlite3CheckObjectName(tls, pParse, zName, v1, zName) != 0 {
		goto begin_table_error
	}
	if int32((*Tsqlite3)(unsafe.Pointer(db)).Finit1.FiDb) == 1 {
		isTemp = int32(1)
	}
	zDb = (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb)*32))).FzDbSName
	if libc.Bool(!(int32(0) != 0)) && isTemp == 1 {
		v1 = __ccgo_ts + 7664
	} else {
		v1 = __ccgo_ts + 7196
	}
	if _sqlite3AuthCheck(tls, pParse, int32(SQLITE_INSERT), v1, uintptr(0), zDb) != 0 {
		goto begin_table_error
	}
	if !(isVirtual != 0) && _sqlite3AuthCheck(tls, pParse, int32(_aCode[isTemp+int32(2)*isView]), zName, uintptr(0), zDb) != 0 {
		goto begin_table_error
	}
	if !(int32((*TParse)(unsafe.Pointer(pParse)).FeParseMode) != int32(0)) {
		zDb1 = (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb)*32))).FzDbSName
		if SQLITE_OK != _sqlite3ReadSchema(tls, pParse) {
			goto begin_table_error
		}
		pTable = _sqlite3FindTable(tls, db, zName, zDb1)
		if pTable != 0 {
			if !(noErr != 0) {
				if int32((*TTable)(unsafe.Pointer(pTable)).FeTabType) == 2 {
					v1 = __ccgo_ts + 12045
				} else {
					v1 = __ccgo_ts + 10277
				}
				_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+14787, libc.VaList(bp+8, v1, pName))
			} else {
				_sqlite3CodeVerifySchema(tls, pParse, iDb)
				_sqlite3ForceNotReadOnly(tls, pParse)
			}
			goto begin_table_error
		}
		if _sqlite3FindIndex(tls, db, zName, zDb1) != 0 {
			_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+14808, libc.VaList(bp+8, zName))
			goto begin_table_error
		}
	}
	pTable = _sqlite3DbMallocZero(tls, db, uint64(120))
	if pTable == 0 {
		(*TParse)(unsafe.Pointer(pParse)).Frc = int32(SQLITE_NOMEM)
		(*TParse)(unsafe.Pointer(pParse)).FnErr = (*TParse)(unsafe.Pointer(pParse)).FnErr + 1
		goto begin_table_error
	}
	(*TTable)(unsafe.Pointer(pTable)).FzName = zName
	(*TTable)(unsafe.Pointer(pTable)).FiPKey = int16(-int32(1))
	(*TTable)(unsafe.Pointer(pTable)).FpSchema = (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb)*32))).FpSchema
	(*TTable)(unsafe.Pointer(pTable)).FnTabRef = uint32(1)
	(*TTable)(unsafe.Pointer(pTable)).FnRowLogEst = int16(200)
	(*TParse)(unsafe.Pointer(pParse)).FpNewTable = pTable
	if v6 = !((*Tsqlite3)(unsafe.Pointer(db)).Finit1.Fbusy != 0); v6 {
		v1 = _sqlite3GetVdbe(tls, pParse)
		v = v1
	}
	if v6 && v1 != 0 {
		_sqlite3BeginWriteOperation(tls, pParse, int32(1), iDb)
		if isVirtual != 0 {
			_sqlite3VdbeAddOp0(tls, v, int32(OP_VBegin))
		}
		v1 = pParse + 60
		*(*int32)(unsafe.Pointer(v1)) = *(*int32)(unsafe.Pointer(v1)) + 1
		v8 = *(*int32)(unsafe.Pointer(v1))
		v7 = v8
		(*(*struct {
			FaddrCrTab      int32
			FregRowid       int32
			FregRoot        int32
			FconstraintName TToken
		})(unsafe.Pointer(pParse + 240))).FregRowid = v7
		reg1 = v7
		v1 = pParse + 60
		*(*int32)(unsafe.Pointer(v1)) = *(*int32)(unsafe.Pointer(v1)) + 1
		v8 = *(*int32)(unsafe.Pointer(v1))
		v7 = v8
		(*(*struct {
			FaddrCrTab      int32
			FregRowid       int32
			FregRoot        int32
			FconstraintName TToken
		})(unsafe.Pointer(pParse + 240))).FregRoot = v7
		reg2 = v7
		v1 = pParse + 60
		*(*int32)(unsafe.Pointer(v1)) = *(*int32)(unsafe.Pointer(v1)) + 1
		v7 = *(*int32)(unsafe.Pointer(v1))
		reg3 = v7
		_sqlite3VdbeAddOp3(tls, v, int32(OP_ReadCookie), iDb, reg3, int32(BTREE_FILE_FORMAT))
		_sqlite3VdbeUsesBtree(tls, v, iDb)
		addr1 = _sqlite3VdbeAddOp1(tls, v, int32(OP_If), reg3)
		if (*Tsqlite3)(unsafe.Pointer(db)).Fflags&2 != 0 {
			v7 = int32(1)
		} else {
			v7 = int32(SQLITE_MAX_FILE_FORMAT)
		}
		fileFormat = v7
		_sqlite3VdbeAddOp3(tls, v, int32(OP_SetCookie), iDb, int32(BTREE_FILE_FORMAT), fileFormat)
		_sqlite3VdbeAddOp3(tls, v, int32(OP_SetCookie), iDb, int32(BTREE_TEXT_ENCODING), int32((*Tsqlite3)(unsafe.Pointer(db)).Fenc))
		_sqlite3VdbeJumpHere(tls, v, addr1)
		if isView != 0 || isVirtual != 0 {
			_sqlite3VdbeAddOp2(tls, v, int32(OP_Integer), 0, reg2)
		} else {
			(*(*struct {
				FaddrCrTab      int32
				FregRowid       int32
				FregRoot        int32
				FconstraintName TToken
			})(unsafe.Pointer(pParse + 240))).FaddrCrTab = _sqlite3VdbeAddOp3(tls, v, int32(OP_CreateBtree), iDb, reg2, int32(BTREE_INTKEY))
		}
		_sqlite3OpenSchemaTable(tls, pParse, iDb)
		_sqlite3VdbeAddOp2(tls, v, int32(OP_NewRowid), 0, reg1)
		_sqlite3VdbeAddOp4(tls, v, int32(OP_Blob), int32(6), reg3, 0, uintptr(unsafe.Pointer(&_nullRow)), -int32(1))
		_sqlite3VdbeAddOp3(tls, v, int32(OP_Insert), 0, reg3, reg1)
		_sqlite3VdbeChangeP5(tls, v, uint16(OPFLAG_APPEND))
		_sqlite3VdbeAddOp0(tls, v, int32(OP_Close))
	} else {
		if int32(uint32(*(*uint8)(unsafe.Pointer(db + 200 + 8))&0x6>>1)) != 0 {
			*(*Tu32)(unsafe.Pointer(pTable + 48)) |= uint32(TF_Imposter)
			if int32(uint32(*(*uint8)(unsafe.Pointer(db + 200 + 8))&0x6>>1)) >= 2 {
				*(*Tu32)(unsafe.Pointer(pTable + 48)) |= uint32(TF_Readonly)
			}
		}
	}
	return
	goto begin_table_error
begin_table_error:
	;
	libc.SetBitFieldPtr16Uint32(pParse+40, uint32(1), 8, 0x100)
	_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), zName)
	return
}

func _sqlite3TokenInit(tls *libc.TLS, p unsafe.Pointer, z uintptr) {
	*(*uintptr)(p) = z
	*(*uint32)(unsafe.Add(p, 8)) = uint32(_sqlite3Strlen30(tls, z))
}

func _sqlite3VdbeGetBoundValue(tls *libc.TLS, v uintptr, iVar int32, aff Tu8) (r uintptr) {
	var pMem, pRet uintptr
	if v != 0 {
		pMem = (*TVdbe)(unsafe.Pointer(v)).FaVar + uintptr(iVar-1)*56
		if 0 == int32((*TMem)(unsafe.Pointer(pMem)).Fflags)&1 {
			pRet = _sqlite3ValueNew(tls, (*TVdbe)(unsafe.Pointer(v)).Fdb)
			if pRet != 0 {
				_sqlite3VdbeMemCopy(tls, pRet, pMem)
				_sqlite3ValueApplyAffinity(tls, pRet, aff, uint8(SQLITE_UTF8))
			}
			return pRet
		}
	}
	return uintptr(0)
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

func _sqlite3VdbeMemCast(tls *libc.TLS, pMem uintptr, aff Tu8, encoding Tu8) (r int32) {
	var rc int32
	var v1 uintptr
	if int32((*TMem)(unsafe.Pointer(pMem)).Fflags)&1 != 0 {
		return SQLITE_OK
	}
	switch int32(aff) {
	case int32(SQLITE_AFF_BLOB):
		if int32((*TMem)(unsafe.Pointer(pMem)).Fflags)&16 == 0 {
			_sqlite3ValueApplyAffinity(tls, pMem, uint8(SQLITE_AFF_TEXT), encoding)
			if int32((*TMem)(unsafe.Pointer(pMem)).Fflags)&2 != 0 {
				(*TMem)(unsafe.Pointer(pMem)).Fflags = uint16(int32((*TMem)(unsafe.Pointer(pMem)).Fflags)&int32(-3520) | 16)
			}
		} else {
			v1 = pMem + 20
			*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) & int32(-3504))
		}
	case int32(SQLITE_AFF_NUMERIC):
		_sqlite3VdbeMemNumerify(tls, pMem)
	case int32(SQLITE_AFF_INTEGER):
		_sqlite3VdbeMemIntegerify(tls, pMem)
	case int32(SQLITE_AFF_REAL):
		_sqlite3VdbeMemRealify(tls, pMem)
	default:
		v1 = pMem + 20
		*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) | int32((*TMem)(unsafe.Pointer(pMem)).Fflags)&int32(16)>>int32(3))
		_sqlite3ValueApplyAffinity(tls, pMem, uint8(SQLITE_AFF_TEXT), encoding)
		v1 = pMem + 20
		*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) & int32(-1085))
		if int32(encoding) != 1 {
			*(*int32)(unsafe.Pointer(pMem + 16)) &= int32(-2)
		}
		rc = _sqlite3VdbeChangeEncoding(tls, pMem, int32(encoding))
		if rc != 0 {
			return rc
		}
		_sqlite3VdbeMemZeroTerminateIfAble(tls, unsafe.Pointer(pMem))
	}
	return SQLITE_OK
}

func _sqlite3VdbeMemCopy(tls *libc.TLS, pTo uintptr, pFrom uintptr) (r int32) {
	var rc int32
	var v1 uintptr
	rc = SQLITE_OK
	if int32((*TMem)(unsafe.Pointer(pTo)).Fflags)&int32(36864) != 0 {
		_vdbeMemClearExternAndSetNull(tls, pTo)
	}
	libc.Xmemcpy(tls, pTo, pFrom, uint64(24))
	v1 = pTo + 20
	*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) & int32(-4097))
	if int32((*TMem)(unsafe.Pointer(pTo)).Fflags)&int32(18) != 0 {
		if 0 == int32((*TMem)(unsafe.Pointer(pFrom)).Fflags)&8192 {
			v1 = pTo + 20
			*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) | int32(16384))
			rc = _sqlite3VdbeMemMakeWriteable(tls, pTo)
		}
	}
	return rc
}

func _sqlite3VdbeMemNumerify(tls *libc.TLS, pMem uintptr) (r int32) {
	var ix, v1 Tsqlite3_int64
	var rc int32
	var v2 bool
	var v3 uintptr
	if int32((*TMem)(unsafe.Pointer(pMem)).Fflags)&int32(45) == 0 {
		rc = _sqlite3MemRealValueRC(tls, unsafe.Pointer(pMem), unsafe.Pointer(pMem))
		if v2 = rc&2 == 0 && _sqlite3Atoi64(tls, (*TMem)(unsafe.Pointer(pMem)).Fz, unsafe.Pointer(&ix), (*TMem)(unsafe.Pointer(pMem)).Fn, (*TMem)(unsafe.Pointer(pMem)).Fenc) < 2; !v2 {
			v1 = _sqlite3RealToI64(tls, *(*float64)(unsafe.Pointer(pMem)))
			ix = v1
		}
		if v2 || _sqlite3RealSameAsInt(tls, *(*float64)(unsafe.Pointer(pMem)), v1) != 0 {
			*(*Ti64)(unsafe.Pointer(pMem)) = ix
			(*TMem)(unsafe.Pointer(pMem)).Fflags = uint16(int32((*TMem)(unsafe.Pointer(pMem)).Fflags)&int32(-3520) | 4)
		} else {
			(*TMem)(unsafe.Pointer(pMem)).Fflags = uint16(int32((*TMem)(unsafe.Pointer(pMem)).Fflags)&int32(-3520) | 8)
		}
	}
	v3 = pMem + 20
	*(*Tu16)(unsafe.Pointer(v3)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v3))) & int32(-1043))
	return SQLITE_OK
}

func _sqlite3VdbeMemSetPointer(tls *libc.TLS, pMem uintptr, pPtr uintptr, zPType uintptr, __ccgo_fp_xDestructor uintptr) {
	var v1 uintptr
	_vdbeMemClear(tls, pMem)
	if zPType != 0 {
		v1 = zPType
	} else {
		v1 = __ccgo_ts + 1730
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

func _sqlite3VdbeMemSetText(tls *libc.TLS, pMem uintptr, z uintptr, n Ti64, __ccgo_fp_xDel uintptr) (r int32) {
	var flags Tu16
	var nAlloc, nByte Ti64
	var v1 int64
	nByte = n
	if !(z != 0) {
		_sqlite3VdbeMemSetNull(tls, pMem)
		return SQLITE_OK
	}
	if nByte < 0 {
		nByte = int64(libc.Xstrlen(tls, z))
		flags = uint16(514)
	} else {
		flags = uint16(MEM_Str)
	}
	if nByte > int64(*(*int32)(unsafe.Pointer((*TMem)(unsafe.Pointer(pMem)).Fdb + 136))) {
		if __ccgo_fp_xDel != 0 && __ccgo_fp_xDel != uintptr(18446744073709551615) {
			if __ccgo_fp_xDel == __ccgo_fp(callback_sqlite3RowSetClear()) {
				_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer((*TMem)(unsafe.Pointer(pMem)).Fdb), z)
			} else {
				(*(*func(*libc.TLS, uintptr))(unsafe.Pointer(&struct{ uintptr }{__ccgo_fp_xDel})))(tls, z)
			}
		}
		_sqlite3VdbeMemSetNull(tls, pMem)
		return _sqlite3ErrorToParser(tls, (*TMem)(unsafe.Pointer(pMem)).Fdb, int32(SQLITE_TOOBIG))
	}
	if __ccgo_fp_xDel == uintptr(18446744073709551615) {
		nAlloc = nByte + 1
		if nAlloc > int64(32) {
			v1 = nAlloc
		} else {
			v1 = int64(32)
		}
		if _sqlite3VdbeMemClearAndResize(tls, pMem, int32(v1)) != 0 {
			return int32(SQLITE_NOMEM)
		}
		libc.Xmemcpy(tls, (*TMem)(unsafe.Pointer(pMem)).Fz, z, uint64(nByte))
		*(*int8)(unsafe.Pointer((*TMem)(unsafe.Pointer(pMem)).Fz + uintptr(nByte))) = 0
	} else {
		_sqlite3VdbeMemRelease(tls, pMem)
		(*TMem)(unsafe.Pointer(pMem)).Fz = z
		if __ccgo_fp_xDel == __ccgo_fp(callback_sqlite3RowSetClear()) {
			(*TMem)(unsafe.Pointer(pMem)).FzMalloc = (*TMem)(unsafe.Pointer(pMem)).Fz
			(*TMem)(unsafe.Pointer(pMem)).FszMalloc = _sqlite3DbMallocSize(tls, unsafe.Pointer((*TMem)(unsafe.Pointer(pMem)).Fdb), (*TMem)(unsafe.Pointer(pMem)).FzMalloc)
			(*TMem)(unsafe.Pointer(pMem)).FxDel = uintptr(0)
		} else {
			if __ccgo_fp_xDel == uintptr(0) {
				(*TMem)(unsafe.Pointer(pMem)).FxDel = __ccgo_fp_xDel
				flags = uint16(int32(flags) | int32(8192))
			} else {
				(*TMem)(unsafe.Pointer(pMem)).FxDel = __ccgo_fp_xDel
				flags = uint16(int32(flags) | int32(4096))
			}
		}
	}
	(*TMem)(unsafe.Pointer(pMem)).Fflags = flags
	(*TMem)(unsafe.Pointer(pMem)).Fn = int32(nByte & int64(2147483647))
	(*TMem)(unsafe.Pointer(pMem)).Fenc = uint8(SQLITE_UTF8)
	return SQLITE_OK
}

func _sqlite3VdbeMemTooBig(tls *libc.TLS, p uintptr) (r int32) {
	var n int32
	if int32((*TMem)(unsafe.Pointer(p)).Fflags)&int32(18) != 0 {
		n = (*TMem)(unsafe.Pointer(p)).Fn
		if int32((*TMem)(unsafe.Pointer(p)).Fflags)&1024 != 0 {
			n = n + *(*int32)(unsafe.Pointer(&(*TMem)(unsafe.Pointer(p)).Fu))
		}
		return libc.BoolInt32(n > *(*int32)(unsafe.Pointer((*TMem)(unsafe.Pointer(p)).Fdb + 136)))
	}
	return 0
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

func _sqlite3VdbeSetColName(tls *libc.TLS, p uintptr, idx int32, var1 int32, zName uintptr, __ccgo_fp_xDel uintptr) (r int32) {
	var pColName uintptr
	var rc int32
	if (*Tsqlite3)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).Fdb)).FmallocFailed != 0 {
		return int32(SQLITE_NOMEM)
	}
	pColName = (*TVdbe)(unsafe.Pointer(p)).FaColName + uintptr(idx+var1*int32((*TVdbe)(unsafe.Pointer(p)).FnResAlloc))*56
	rc = _sqlite3VdbeMemSetText(tls, pColName, zName, int64(-int32(1)), __ccgo_fp_xDel)
	return rc
}

func _sqlite3WhereExplainBloomFilter(tls *libc.TLS, pParse uintptr, pWInfo uintptr, pLevel uintptr) (r int32) {
	bp := tls.Alloc(160)
	defer tls.Free(160)
	var db, pItem, pLoop, pTab, v, z, zMsg uintptr
	var i, ret int32
	var _ TStrAccum
	var _ [100]int8
	ret = 0
	pItem = (*TWhereInfo)(unsafe.Pointer(pWInfo)).FpTabList + 8 + uintptr((*TWhereLevel)(unsafe.Pointer(pLevel)).FiFrom)*80
	v = (*TParse)(unsafe.Pointer(pParse)).FpVdbe
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	_sqlite3StrAccumInit(tls, unsafe.Pointer(bp), db, bp+32, int32(100), int32(SQLITE_MAX_LENGTH))
	(*(*TStrAccum)(unsafe.Pointer(bp))).FprintfFlags = uint8(SQLITE_PRINTF_INTERNAL)
	Xsqlite3_str_appendf(tls, bp, __ccgo_ts+24859, libc.VaList(bp+144, pItem))
	pLoop = (*TWhereLevel)(unsafe.Pointer(pLevel)).FpWLoop
	if (*TWhereLoop)(unsafe.Pointer(pLoop)).FwsFlags&256 != 0 {
		pTab = (*TSrcItem)(unsafe.Pointer(pItem)).FpSTab
		if int32((*TTable)(unsafe.Pointer(pTab)).FiPKey) >= 0 {
			Xsqlite3_str_appendf(tls, bp, __ccgo_ts+24628, libc.VaList(bp+144, (*(*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer(pTab)).FaCol + uintptr((*TTable)(unsafe.Pointer(pTab)).FiPKey)*16))).FzCnName))
		} else {
			Xsqlite3_str_appendf(tls, bp, __ccgo_ts+24880, 0)
		}
	} else {
		i = int32((*TWhereLoop)(unsafe.Pointer(pLoop)).FnSkip)
		for {
			if !(i < int32((*(*struct {
				FnEq          Tu16
				FnBtm         Tu16
				FnTop         Tu16
				FnDistinctCol Tu16
				FpIndex       uintptr
				FpOrderBy     uintptr
			})(unsafe.Pointer(pLoop + 24))).FnEq)) {
				break
			}
			z = _explainIndexColumnName(tls, (*(*struct {
				FnEq          Tu16
				FnBtm         Tu16
				FnTop         Tu16
				FnDistinctCol Tu16
				FpIndex       uintptr
				FpOrderBy     uintptr
			})(unsafe.Pointer(pLoop + 24))).FpIndex, i)
			if i > int32((*TWhereLoop)(unsafe.Pointer(pLoop)).FnSkip) {
				Xsqlite3_str_append(tls, bp, __ccgo_ts+24617, int32(5))
			}
			Xsqlite3_str_appendf(tls, bp, __ccgo_ts+24628, libc.VaList(bp+144, z))
			goto _1
		_1:
			;
			i = i + 1
		}
	}
	Xsqlite3_str_append(tls, bp, __ccgo_ts+6169, int32(1))
	zMsg = _sqlite3StrAccumFinish(tls, unsafe.Pointer(bp))
	ret = _sqlite3VdbeAddOp4(tls, v, int32(OP_Explain), _sqlite3VdbeCurrentAddr(tls, v), (*TParse)(unsafe.Pointer(pParse)).FaddrExplain, 0, zMsg, -int32(7))
	return ret
}

func _sqliteDefaultBusyCallback(tls *libc.TLS, ptr uintptr, count int32) (r int32) {
	var db uintptr
	var delay, prior, tmout int32
	db = ptr
	tmout = (*Tsqlite3)(unsafe.Pointer(db)).FbusyTimeout
	if count < int32(uint64(12)/uint64(1)) {
		delay = int32(_delays[count])
		prior = int32(_totals[count])
	} else {
		delay = int32(_delays[int32(uint64(12)/uint64(1))-int32(1)])
		prior = int32(_totals[int32(uint64(12)/uint64(1))-int32(1)]) + delay*(count-(int32(uint64(12)/uint64(1))-int32(1)))
	}
	if prior+delay > tmout {
		delay = tmout - prior
		if delay <= 0 {
			return 0
		}
	}
	_sqlite3OsSleep(tls, (*Tsqlite3)(unsafe.Pointer(db)).FpVfs, delay*1000)
	return int32(1)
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

func _statConnect(tls *libc.TLS, db uintptr, pAux uintptr, argc int32, argv uintptr, ppVtab uintptr, pzErr uintptr) (r int32) {
	var iDb, rc int32
	var nm TToken
	var pTab uintptr
	pTab = uintptr(0)
	rc = SQLITE_OK
	_ = pAux
	if argc >= 4 {
		bp := tls.Alloc(16)
		defer tls.Free(16)
		_sqlite3TokenInit(tls, unsafe.Pointer(&nm), *(*uintptr)(unsafe.Pointer(argv + 3*8)))
		iDb = _sqlite3FindDb(tls, db, unsafe.Pointer(&nm))
		if iDb < 0 {
			*(*uintptr)(unsafe.Pointer(pzErr)) = Xsqlite3_mprintf(tls, __ccgo_ts+14383, libc.VaList(bp+8, *(*uintptr)(unsafe.Pointer(argv + 3*8))))
			return int32(SQLITE_ERROR)
		}
	} else {
		iDb = 0
	}
	Xsqlite3_vtab_config(tls, db, int32(SQLITE_VTAB_DIRECTONLY), 0)
	rc = Xsqlite3_declare_vtab(tls, db, uintptr(unsafe.Pointer(&_zDbstatSchema)))
	if rc == SQLITE_OK {
		pTab = Xsqlite3_malloc64(tls, uint64(40))
		if pTab == 0 {
			rc = int32(SQLITE_NOMEM)
		}
	}
	if rc == SQLITE_OK {
		*(*[40]byte)(unsafe.Pointer(pTab)) = [40]byte{}
		(*TStatTable)(unsafe.Pointer(pTab)).Fdb = db
		(*TStatTable)(unsafe.Pointer(pTab)).FiDb = iDb
	}
	*(*uintptr)(unsafe.Pointer(ppVtab)) = pTab
	return rc
}

func _statFilter(tls *libc.TLS, pCursor uintptr, idxNum int32, idxStr uintptr, argc int32, argv uintptr) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var iArg, rc, v1 int32
	var pCsr, pSql, pTab, zDbase, zName, zSql uintptr
	pCsr = pCursor
	pTab = (*Tsqlite3_vtab_cursor)(unsafe.Pointer(pCursor)).FpVtab
	iArg = 0
	rc = SQLITE_OK
	zName = uintptr(0)
	_ = argc
	_ = idxStr
	_statResetCsr(tls, pCsr)
	Xsqlite3_finalize(tls, (*TStatCursor)(unsafe.Pointer(pCsr)).FpStmt)
	(*TStatCursor)(unsafe.Pointer(pCsr)).FpStmt = uintptr(0)
	if idxNum&1 != 0 {
		v1 = iArg
		iArg = iArg + 1
		zDbase = Xsqlite3_value_text(tls, *(*uintptr)(unsafe.Pointer(argv + uintptr(v1)*8)))
		(*TStatCursor)(unsafe.Pointer(pCsr)).FiDb = _sqlite3FindDbName(tls, (*TStatTable)(unsafe.Pointer(pTab)).Fdb, zDbase)
		if (*TStatCursor)(unsafe.Pointer(pCsr)).FiDb < 0 {
			(*TStatCursor)(unsafe.Pointer(pCsr)).FiDb = 0
			(*TStatCursor)(unsafe.Pointer(pCsr)).FisEof = uint8(1)
			return SQLITE_OK
		}
	} else {
		(*TStatCursor)(unsafe.Pointer(pCsr)).FiDb = (*TStatTable)(unsafe.Pointer(pTab)).FiDb
	}
	if idxNum&2 != 0 {
		v1 = iArg
		iArg = iArg + 1
		zName = Xsqlite3_value_text(tls, *(*uintptr)(unsafe.Pointer(argv + uintptr(v1)*8)))
	}
	if idxNum&4 != 0 {
		v1 = iArg
		iArg = iArg + 1
		(*TStatCursor)(unsafe.Pointer(pCsr)).FisAgg = libc.BoolUint8(Xsqlite3_value_double(tls, *(*uintptr)(unsafe.Pointer(argv + uintptr(v1)*8))) != float64(0))
	} else {
		(*TStatCursor)(unsafe.Pointer(pCsr)).FisAgg = uint8(0)
	}
	pSql = Xsqlite3_str_new(tls, (*TStatTable)(unsafe.Pointer(pTab)).Fdb)
	Xsqlite3_str_appendf(tls, pSql, __ccgo_ts+35882, libc.VaList(bp+8, (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer((*TStatTable)(unsafe.Pointer(pTab)).Fdb)).FaDb + uintptr((*TStatCursor)(unsafe.Pointer(pCsr)).FiDb)*32))).FzDbSName))
	if zName != 0 {
		Xsqlite3_str_appendf(tls, pSql, __ccgo_ts+36037, libc.VaList(bp+8, zName))
	}
	if idxNum&8 != 0 {
		Xsqlite3_str_appendf(tls, pSql, __ccgo_ts+36051, 0)
	}
	zSql = Xsqlite3_str_finish(tls, pSql)
	if zSql == 0 {
		return int32(SQLITE_NOMEM)
	} else {
		rc = _sqlite3_prepare_v2__ccgo_gp(tls, (*TStatTable)(unsafe.Pointer(pTab)).Fdb, zSql, -int32(1), unsafe.Pointer(pCsr+8), nil)
		Xsqlite3_free(tls, zSql)
	}
	if rc == SQLITE_OK {
		(*TStatCursor)(unsafe.Pointer(pCsr)).FiPage = -int32(1)
		rc = _statNext(tls, pCursor)
	}
	return rc
}

func _statGet(tls *libc.TLS, context uintptr, argc int32, argv uintptr) {
	bp := tls.Alloc(80)
	defer tls.Free(80)
	var aCnt, p, pS uintptr
	var eCall, i, i1 int32
	var iVal, nDistinct Tu64
	var v1 uint64
	var _ Tsqlite3_str
	var _ Tsqlite3_str
	p = Xsqlite3_value_blob(tls, *(*uintptr)(unsafe.Pointer(argv)))
	eCall = Xsqlite3_value_int(tls, *(*uintptr)(unsafe.Pointer(argv + 1*8)))
	if eCall == STAT_GET_STAT1 {
		_sqlite3StrAccumInit(tls, unsafe.Pointer(bp), uintptr(0), uintptr(0), 0, ((*TStatAccum)(unsafe.Pointer(p)).FnKeyCol+1)*100)
		if (*TStatAccum)(unsafe.Pointer(p)).FnSkipAhead != 0 {
			v1 = (*TStatAccum)(unsafe.Pointer(p)).FnEst
		} else {
			v1 = (*TStatAccum)(unsafe.Pointer(p)).FnRow
		}
		Xsqlite3_str_appendf(tls, bp, __ccgo_ts+13945, libc.VaList(bp+72, v1))
		i = 0
		for {
			if !(i < (*TStatAccum)(unsafe.Pointer(p)).FnKeyCol) {
				break
			}
			nDistinct = *(*TtRowcnt)(unsafe.Pointer((*TStatAccum)(unsafe.Pointer(p)).Fcurrent.FanDLt + uintptr(i)*8)) + 1
			iVal = ((*TStatAccum)(unsafe.Pointer(p)).FnRow + nDistinct - 1) / nDistinct
			if iVal == 2 && (*TStatAccum)(unsafe.Pointer(p)).FnRow*10 <= nDistinct*11 {
				iVal = uint64(1)
			}
			Xsqlite3_str_appendf(tls, bp, __ccgo_ts+13950, libc.VaList(bp+72, iVal))
			goto _2
		_2:
			;
			i = i + 1
		}
		Xsqlite3_result_str(tls, context, bp, int32(SQLITE_XFER))
	} else {
		if eCall == 1 {
			if (*TStatAccum)(unsafe.Pointer(p)).FiGet < 0 {
				_samplePushPrevious(tls, p, 0)
				(*TStatAccum)(unsafe.Pointer(p)).FiGet = 0
			}
			if (*TStatAccum)(unsafe.Pointer(p)).FiGet < (*TStatAccum)(unsafe.Pointer(p)).FnSample {
				pS = (*TStatAccum)(unsafe.Pointer(p)).Fa + uintptr((*TStatAccum)(unsafe.Pointer(p)).FiGet)*48
				if (*TStatSample)(unsafe.Pointer(pS)).FnRowid == 0 {
					Xsqlite3_result_int64(tls, context, *(*Ti64)(unsafe.Pointer(pS + 24)))
				} else {
					Xsqlite3_result_blob(tls, context, *(*uintptr)(unsafe.Pointer(pS + 24)), int32((*TStatSample)(unsafe.Pointer(pS)).FnRowid), uintptr(18446744073709551615))
				}
			}
		} else {
			aCnt = uintptr(0)
			switch eCall {
			case int32(STAT_GET_NEQ):
				aCnt = (*(*TStatSample)(unsafe.Pointer((*TStatAccum)(unsafe.Pointer(p)).Fa + uintptr((*TStatAccum)(unsafe.Pointer(p)).FiGet)*48))).FanEq
			case int32(STAT_GET_NLT):
				aCnt = (*(*TStatSample)(unsafe.Pointer((*TStatAccum)(unsafe.Pointer(p)).Fa + uintptr((*TStatAccum)(unsafe.Pointer(p)).FiGet)*48))).FanLt
			default:
				aCnt = (*(*TStatSample)(unsafe.Pointer((*TStatAccum)(unsafe.Pointer(p)).Fa + uintptr((*TStatAccum)(unsafe.Pointer(p)).FiGet)*48))).FanDLt
				(*TStatAccum)(unsafe.Pointer(p)).FiGet = (*TStatAccum)(unsafe.Pointer(p)).FiGet + 1
				break
			}
			_sqlite3StrAccumInit(tls, unsafe.Pointer(bp+32), uintptr(0), uintptr(0), 0, (*TStatAccum)(unsafe.Pointer(p)).FnCol*100)
			i1 = 0
			for {
				if !(i1 < (*TStatAccum)(unsafe.Pointer(p)).FnCol) {
					break
				}
				Xsqlite3_str_appendf(tls, bp+32, __ccgo_ts+13956, libc.VaList(bp+72, *(*TtRowcnt)(unsafe.Pointer(aCnt + uintptr(i1)*8))))
				goto _3
			_3:
				;
				i1 = i1 + 1
			}
			if (*(*Tsqlite3_str)(unsafe.Pointer(bp + 32))).FnChar != 0 {
				(*(*Tsqlite3_str)(unsafe.Pointer(bp + 32))).FnChar = (*(*Tsqlite3_str)(unsafe.Pointer(bp + 32))).FnChar - 1
			}
			Xsqlite3_result_str(tls, context, bp+32, int32(SQLITE_XFER))
		}
	}
	_ = argc
}

func _statInit(tls *libc.TLS, context uintptr, argc int32, argv uintptr) {
	var db, p, pSpace uintptr
	var i, mxSample, nCol, nColUp, nKeyCol, v1 int32
	var n Ti64
	db = Xsqlite3_context_db_handle(tls, context)
	if (*Tsqlite3)(unsafe.Pointer(db)).FdbOptFlags&uint32(2048) == 0 {
		v1 = int32(SQLITE_STAT4_SAMPLES)
	} else {
		v1 = 0
	}
	mxSample = v1
	_ = argc
	nCol = Xsqlite3_value_int(tls, *(*uintptr)(unsafe.Pointer(argv)))
	nColUp = nCol
	nKeyCol = Xsqlite3_value_int(tls, *(*uintptr)(unsafe.Pointer(argv + 1*8)))
	n = int64(uint64(136) + uint64(8)*uint64(nColUp))
	n = int64(uint64(n) + uint64(8)*uint64(nColUp))
	if mxSample != 0 {
		n = int64(uint64(n) + (uint64(8)*uint64(nColUp) + uint64(48)*uint64(nCol+mxSample) + uint64(24)*uint64(nColUp)*uint64(nCol+mxSample)))
	}
	p = _sqlite3DbMallocZero(tls, db, uint64(n))
	if p == 0 {
		Xsqlite3_result_error_nomem(tls, context)
		return
	}
	(*TStatAccum)(unsafe.Pointer(p)).Fdb = db
	(*TStatAccum)(unsafe.Pointer(p)).FnEst = uint64(Xsqlite3_value_int64(tls, *(*uintptr)(unsafe.Pointer(argv + 2*8))))
	(*TStatAccum)(unsafe.Pointer(p)).FnRow = uint64(0)
	(*TStatAccum)(unsafe.Pointer(p)).FnLimit = Xsqlite3_value_int(tls, *(*uintptr)(unsafe.Pointer(argv + 3*8)))
	(*TStatAccum)(unsafe.Pointer(p)).FnCol = nCol
	(*TStatAccum)(unsafe.Pointer(p)).FnKeyCol = nKeyCol
	(*TStatAccum)(unsafe.Pointer(p)).FnSkipAhead = uint8(0)
	(*TStatAccum)(unsafe.Pointer(p)).Fcurrent.FanDLt = p + 1*136
	(*TStatAccum)(unsafe.Pointer(p)).Fcurrent.FanEq = (*TStatAccum)(unsafe.Pointer(p)).Fcurrent.FanDLt + uintptr(nColUp)*8
	if (*TStatAccum)(unsafe.Pointer(p)).FnLimit == 0 {
		v1 = mxSample
	} else {
		v1 = 0
	}
	(*TStatAccum)(unsafe.Pointer(p)).FmxSample = v1
	if mxSample != 0 {
		(*TStatAccum)(unsafe.Pointer(p)).FiGet = -int32(1)
		(*TStatAccum)(unsafe.Pointer(p)).FnPSample = (*TStatAccum)(unsafe.Pointer(p)).FnEst/uint64(mxSample/int32(3)+int32(1)) + uint64(1)
		(*TStatAccum)(unsafe.Pointer(p)).Fcurrent.FanLt = (*TStatAccum)(unsafe.Pointer(p)).Fcurrent.FanEq + uintptr(nColUp)*8
		(*TStatAccum)(unsafe.Pointer(p)).FiPrn = uint32(0x689e962d)*uint32(nCol) ^ uint32(0xd0944565)*uint32(Xsqlite3_value_int(tls, *(*uintptr)(unsafe.Pointer(argv + 2*8))))
		(*TStatAccum)(unsafe.Pointer(p)).Fa = (*TStatAccum)(unsafe.Pointer(p)).Fcurrent.FanLt + uintptr(nColUp)*8
		(*TStatAccum)(unsafe.Pointer(p)).FaBest = (*TStatAccum)(unsafe.Pointer(p)).Fa + uintptr(mxSample)*48
		pSpace = (*TStatAccum)(unsafe.Pointer(p)).Fa + uintptr(mxSample+nCol)*48
		i = 0
		for {
			if !(i < mxSample+nCol) {
				break
			}
			(*(*TStatSample)(unsafe.Pointer((*TStatAccum)(unsafe.Pointer(p)).Fa + uintptr(i)*48))).FanEq = pSpace
			pSpace = pSpace + uintptr(uint64(8)*uint64(nColUp))
			(*(*TStatSample)(unsafe.Pointer((*TStatAccum)(unsafe.Pointer(p)).Fa + uintptr(i)*48))).FanLt = pSpace
			pSpace = pSpace + uintptr(uint64(8)*uint64(nColUp))
			(*(*TStatSample)(unsafe.Pointer((*TStatAccum)(unsafe.Pointer(p)).Fa + uintptr(i)*48))).FanDLt = pSpace
			pSpace = pSpace + uintptr(uint64(8)*uint64(nColUp))
			goto _3
		_3:
			;
			i = i + 1
		}
		i = 0
		for {
			if !(i < nCol) {
				break
			}
			(*(*TStatSample)(unsafe.Pointer((*TStatAccum)(unsafe.Pointer(p)).FaBest + uintptr(i)*48))).FiCol = i
			goto _4
		_4:
			;
			i = i + 1
		}
	}
	Xsqlite3_result_blob(tls, context, p, int32(136), __ccgo_fp(_statAccumDestructor))
}

func _statPush(tls *libc.TLS, context uintptr, argc int32, argv uintptr) {
	var i, iChng int32
	var nLt TtRowcnt
	var p uintptr
	var v4 Tu32
	p = Xsqlite3_value_blob(tls, *(*uintptr)(unsafe.Pointer(argv)))
	iChng = Xsqlite3_value_int(tls, *(*uintptr)(unsafe.Pointer(argv + 1*8)))
	_ = argc
	if (*TStatAccum)(unsafe.Pointer(p)).FnRow == 0 {
		i = 0
		for {
			if !(i < (*TStatAccum)(unsafe.Pointer(p)).FnCol) {
				break
			}
			*(*TtRowcnt)(unsafe.Pointer((*TStatAccum)(unsafe.Pointer(p)).Fcurrent.FanEq + uintptr(i)*8)) = uint64(1)
			goto _1
		_1:
			;
			i = i + 1
		}
	} else {
		if (*TStatAccum)(unsafe.Pointer(p)).FmxSample != 0 {
			_samplePushPrevious(tls, p, iChng)
		}
		i = 0
		for {
			if !(i < iChng) {
				break
			}
			*(*TtRowcnt)(unsafe.Pointer((*TStatAccum)(unsafe.Pointer(p)).Fcurrent.FanEq + uintptr(i)*8)) = *(*TtRowcnt)(unsafe.Pointer((*TStatAccum)(unsafe.Pointer(p)).Fcurrent.FanEq + uintptr(i)*8)) + 1
			goto _2
		_2:
			;
			i = i + 1
		}
		i = iChng
		for {
			if !(i < (*TStatAccum)(unsafe.Pointer(p)).FnCol) {
				break
			}
			*(*TtRowcnt)(unsafe.Pointer((*TStatAccum)(unsafe.Pointer(p)).Fcurrent.FanDLt + uintptr(i)*8)) = *(*TtRowcnt)(unsafe.Pointer((*TStatAccum)(unsafe.Pointer(p)).Fcurrent.FanDLt + uintptr(i)*8)) + 1
			if (*TStatAccum)(unsafe.Pointer(p)).FmxSample != 0 {
				*(*TtRowcnt)(unsafe.Pointer((*TStatAccum)(unsafe.Pointer(p)).Fcurrent.FanLt + uintptr(i)*8)) += *(*TtRowcnt)(unsafe.Pointer((*TStatAccum)(unsafe.Pointer(p)).Fcurrent.FanEq + uintptr(i)*8))
			}
			*(*TtRowcnt)(unsafe.Pointer((*TStatAccum)(unsafe.Pointer(p)).Fcurrent.FanEq + uintptr(i)*8)) = uint64(1)
			goto _3
		_3:
			;
			i = i + 1
		}
	}
	(*TStatAccum)(unsafe.Pointer(p)).FnRow = (*TStatAccum)(unsafe.Pointer(p)).FnRow + 1
	if (*TStatAccum)(unsafe.Pointer(p)).FmxSample != 0 {
		if Xsqlite3_value_type(tls, *(*uintptr)(unsafe.Pointer(argv + 2*8))) == 1 {
			_sampleSetRowidInt64(tls, (*TStatAccum)(unsafe.Pointer(p)).Fdb, p+40, Xsqlite3_value_int64(tls, *(*uintptr)(unsafe.Pointer(argv + 2*8))))
		} else {
			_sampleSetRowid(tls, (*TStatAccum)(unsafe.Pointer(p)).Fdb, p+40, Xsqlite3_value_bytes(tls, *(*uintptr)(unsafe.Pointer(argv + 2*8))), Xsqlite3_value_blob(tls, *(*uintptr)(unsafe.Pointer(argv + 2*8))))
		}
		v4 = (*TStatAccum)(unsafe.Pointer(p)).FiPrn*uint32(1103515245) + uint32(12345)
		(*TStatAccum)(unsafe.Pointer(p)).FiPrn = v4
		(*TStatAccum)(unsafe.Pointer(p)).Fcurrent.FiHash = v4
		nLt = *(*TtRowcnt)(unsafe.Pointer((*TStatAccum)(unsafe.Pointer(p)).Fcurrent.FanLt + uintptr((*TStatAccum)(unsafe.Pointer(p)).FnCol-1)*8))
		if nLt/(*TStatAccum)(unsafe.Pointer(p)).FnPSample != (nLt+1)/(*TStatAccum)(unsafe.Pointer(p)).FnPSample {
			(*TStatAccum)(unsafe.Pointer(p)).Fcurrent.FisPSample = uint8(1)
			(*TStatAccum)(unsafe.Pointer(p)).Fcurrent.FiCol = 0
			_sampleInsert(tls, p, p+40, (*TStatAccum)(unsafe.Pointer(p)).FnCol-1)
			(*TStatAccum)(unsafe.Pointer(p)).Fcurrent.FisPSample = uint8(0)
		}
		i = 0
		for {
			if !(i < (*TStatAccum)(unsafe.Pointer(p)).FnCol-1) {
				break
			}
			(*TStatAccum)(unsafe.Pointer(p)).Fcurrent.FiCol = i
			if i >= iChng || _sampleIsBetterPost(tls, p, p+40, (*TStatAccum)(unsafe.Pointer(p)).FaBest+uintptr(i)*48) != 0 {
				_sampleCopy(tls, p, (*TStatAccum)(unsafe.Pointer(p)).FaBest+uintptr(i)*48, p+40)
			}
			goto _5
		_5:
			;
			i = i + 1
		}
	} else {
		if (*TStatAccum)(unsafe.Pointer(p)).FnLimit != 0 && (*TStatAccum)(unsafe.Pointer(p)).FnRow > uint64((*TStatAccum)(unsafe.Pointer(p)).FnLimit)*uint64(int32((*TStatAccum)(unsafe.Pointer(p)).FnSkipAhead)+int32(1)) {
			(*TStatAccum)(unsafe.Pointer(p)).FnSkipAhead = (*TStatAccum)(unsafe.Pointer(p)).FnSkipAhead + 1
			Xsqlite3_result_int(tls, context, libc.BoolInt32(*(*TtRowcnt)(unsafe.Pointer((*TStatAccum)(unsafe.Pointer(p)).Fcurrent.FanDLt)) > 0))
		}
	}
}

func _statResetCsr(tls *libc.TLS, pCsr uintptr) {
	var i int32
	i = 0
	for {
		if !(i < int32(uint64(2048)/uint64(64))) {
			break
		}
		_statClearPage(tls, pCsr+24+uintptr(i)*64)
		Xsqlite3_free(tls, (*(*TStatPage)(unsafe.Pointer(pCsr + 24 + uintptr(i)*64))).FaPg)
		(*(*TStatPage)(unsafe.Pointer(pCsr + 24 + uintptr(i)*64))).FaPg = uintptr(0)
		goto _1
	_1:
		;
		i = i + 1
	}
	Xsqlite3_reset(tls, (*TStatCursor)(unsafe.Pointer(pCsr)).FpStmt)
	(*TStatCursor)(unsafe.Pointer(pCsr)).FiPage = 0
	Xsqlite3_free(tls, (*TStatCursor)(unsafe.Pointer(pCsr)).FzPath)
	(*TStatCursor)(unsafe.Pointer(pCsr)).FzPath = uintptr(0)
	(*TStatCursor)(unsafe.Pointer(pCsr)).FisEof = uint8(0)
}

func _substrFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr) {
	var len1, p0type int32
	var p1, p2, v5 Ti64
	var z, z2, v2 uintptr
	p0type = Xsqlite3_value_type(tls, *(*uintptr)(unsafe.Pointer(argv)))
	p1 = Xsqlite3_value_int64(tls, *(*uintptr)(unsafe.Pointer(argv + 1*8)))
	if p0type == 4 {
		len1 = Xsqlite3_value_bytes(tls, *(*uintptr)(unsafe.Pointer(argv)))
		z = Xsqlite3_value_blob(tls, *(*uintptr)(unsafe.Pointer(argv)))
		if z == 0 {
			return
		}
	} else {
		z = Xsqlite3_value_text(tls, *(*uintptr)(unsafe.Pointer(argv)))
		if z == 0 {
			return
		}
		len1 = 0
		if p1 < 0 {
			z2 = z
			for {
				if !(*(*uint8)(unsafe.Pointer(z2)) != 0) {
					break
				}
				v2 = z2
				z2 = z2 + 1
				if int32(*(*uint8)(unsafe.Pointer(v2))) >= 192 {
					for int32(*(*uint8)(unsafe.Pointer(z2)))&192 == 128 {
						z2 = z2 + 1
					}
				}
				goto _1
			_1:
				;
				len1 = len1 + 1
			}
		}
	}
	if argc == 3 {
		p2 = Xsqlite3_value_int64(tls, *(*uintptr)(unsafe.Pointer(argv + 2*8)))
		if p2 == 0 && Xsqlite3_value_type(tls, *(*uintptr)(unsafe.Pointer(argv + 2*8))) == 5 {
			return
		}
	} else {
		p2 = int64(9223372036854775807)
	}
	if p1 == 0 {
		if Xsqlite3_value_type(tls, *(*uintptr)(unsafe.Pointer(argv + 1*8))) == 5 {
			return
		}
	}
	if p1 < 0 {
		p1 = p1 + int64(len1)
		if p1 < 0 {
			if p2 < 0 {
				p2 = 0
			} else {
				p2 = p2 + p1
			}
			p1 = 0
		}
	} else {
		if p1 > 0 {
			p1 = p1 - 1
		} else {
			if p2 > 0 {
				p2 = p2 - 1
			}
		}
	}
	if p2 < 0 {
		if p2 < -p1 {
			p2 = p1
		} else {
			p2 = -p2
		}
		p1 = p1 - p2
	}
	if p0type != 4 {
		for {
			if !(p1 > 0) {
				break
			}
			if int32(uint8(int32(*(*uint8)(unsafe.Pointer(z)))-int32(1))) < int32(127) {
				z = z + 1
			} else {
				if int32(*(*uint8)(unsafe.Pointer(z))) == 0 {
					break
				} else {
					for cond := true; cond; cond = int32(*(*uint8)(unsafe.Pointer(z)))&192 == 128 {
						z = z + 1
					}
				}
			}
			goto _3
		_3:
			;
			p1 = p1 - 1
		}
		z2 = z
		for {
			if !(p2 > 0) {
				break
			}
			if int32(uint8(int32(*(*uint8)(unsafe.Pointer(z2)))-int32(1))) < int32(127) {
				z2 = z2 + 1
			} else {
				if int32(*(*uint8)(unsafe.Pointer(z2))) == 0 {
					break
				} else {
					for cond := true; cond; cond = int32(*(*uint8)(unsafe.Pointer(z2)))&192 == 128 {
						z2 = z2 + 1
					}
				}
			}
			goto _4
		_4:
			;
			p2 = p2 - 1
		}
		Xsqlite3_result_text64(tls, context, z, uint64(int64(z2)-int64(z)), uintptr(18446744073709551615), uint8(SQLITE_UTF8))
	} else {
		if p1 >= int64(len1) {
			v5 = int64(0)
			p2 = v5
			p1 = v5
		} else {
			if p2 > int64(len1)-p1 {
				p2 = int64(len1) - p1
			}
		}
		Xsqlite3_result_blob64(tls, context, z+uintptr(p1), uint64(p2), uintptr(18446744073709551615))
	}
}

func _termCanDriveIndex(tls *libc.TLS, pTerm uintptr, pSrc uintptr, notReady TBitmask) (r int32) {
	var aff int8
	var leftCol int32
	if (*TWhereTerm)(unsafe.Pointer(pTerm)).FleftCursor != (*TSrcItem)(unsafe.Pointer(pSrc)).FiCursor {
		return 0
	}
	if int32((*TWhereTerm)(unsafe.Pointer(pTerm)).FeOperator)&int32(130) == 0 {
		return 0
	}
	if int32((*TSrcItem)(unsafe.Pointer(pSrc)).Ffg.Fjointype)&int32(88) != 0 && !(_constraintCompatibleWithOuterJoin(tls, pTerm, pSrc) != 0) {
		return 0
	}
	if (*TWhereTerm)(unsafe.Pointer(pTerm)).FprereqRight&notReady != 0 {
		return 0
	}
	leftCol = (*(*struct {
		FleftColumn int32
		FiField     int32
	})(unsafe.Pointer(pTerm + 32))).FleftColumn
	if leftCol < 0 {
		return 0
	}
	aff = (*(*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer((*TSrcItem)(unsafe.Pointer(pSrc)).FpSTab)).FaCol + uintptr(leftCol)*16))).Faffinity
	if !(_sqlite3IndexAffinityOk(tls, unsafe.Pointer((*TWhereTerm)(unsafe.Pointer(pTerm)).FpExpr), aff) != 0) {
		return 0
	}
	return _columnIsGoodIndexCandidate(tls, (*TSrcItem)(unsafe.Pointer(pSrc)).FpSTab, leftCol)
}

func _toLocaltime(tls *libc.TLS, p uintptr, pCtx uintptr) (r int32) {
	bp := tls.Alloc(96)
	defer tls.Free(96)
	var iYearDiff int32
	var _ Ttm
	var _ Ttime_t
	var _ TDateTime
	*(*[36]byte)(unsafe.Pointer(bp + 8)) = [36]byte{}
	_computeJD(tls, p)
	if (*TDateTime)(unsafe.Pointer(p)).FiJD < int64(210866760000000) || (*TDateTime)(unsafe.Pointer(p)).FiJD > int64(213014145600000) {
		*(*TDateTime)(unsafe.Pointer(bp + 48)) = *(*TDateTime)(unsafe.Pointer(p))
		_computeYMD_HMS(tls, bp+48)
		iYearDiff = int32(2000) + (*(*TDateTime)(unsafe.Pointer(bp + 48))).FY%4 - (*(*TDateTime)(unsafe.Pointer(bp + 48))).FY
		(*(*TDateTime)(unsafe.Pointer(bp + 48))).FY += iYearDiff
		(*(*TDateTime)(unsafe.Pointer(bp + 48))).FvalidJD = 0
		_computeJD(tls, bp+48)
		*(*Ttime_t)(unsafe.Pointer(bp)) = (*(*TDateTime)(unsafe.Pointer(bp + 48))).FiJD/int64(1000) - int64(210866760000)
	} else {
		iYearDiff = 0
		*(*Ttime_t)(unsafe.Pointer(bp)) = (*TDateTime)(unsafe.Pointer(p)).FiJD/int64(1000) - int64(210866760000)
	}
	if _osLocaltime(tls, bp, bp+8) != 0 {
		Xsqlite3_result_error(tls, pCtx, __ccgo_ts+1267, -int32(1))
		return int32(SQLITE_ERROR)
	}
	(*TDateTime)(unsafe.Pointer(p)).FY = (*(*Ttm)(unsafe.Pointer(bp + 8))).Ftm_year + 1900 - iYearDiff
	(*TDateTime)(unsafe.Pointer(p)).FM = (*(*Ttm)(unsafe.Pointer(bp + 8))).Ftm_mon + 1
	(*TDateTime)(unsafe.Pointer(p)).FD = (*(*Ttm)(unsafe.Pointer(bp + 8))).Ftm_mday
	(*TDateTime)(unsafe.Pointer(p)).Fh = (*(*Ttm)(unsafe.Pointer(bp + 8))).Ftm_hour
	(*TDateTime)(unsafe.Pointer(p)).Fm = (*(*Ttm)(unsafe.Pointer(bp + 8))).Ftm_min
	(*TDateTime)(unsafe.Pointer(p)).Fs = float64((*(*Ttm)(unsafe.Pointer(bp + 8))).Ftm_sec) + float64(float64((*TDateTime)(unsafe.Pointer(p)).FiJD%int64(1000))*float64(0.001))
	(*TDateTime)(unsafe.Pointer(p)).FvalidYMD = int8(1)
	(*TDateTime)(unsafe.Pointer(p)).FvalidHMS = int8(1)
	(*TDateTime)(unsafe.Pointer(p)).FvalidJD = 0
	libc.SetBitFieldPtr8Uint32(p+44, uint32(0), 0, 0x1)
	(*TDateTime)(unsafe.Pointer(p)).Ftz = 0
	libc.SetBitFieldPtr8Uint32(p+44, uint32(0), 1, 0x2)
	return SQLITE_OK
}

func _tokenExpr(tls *libc.TLS, pParse uintptr, op int32, t TToken) (r uintptr) {
	var p, v1 uintptr
	p = _sqlite3DbMallocRawNN(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, uint64(72)+uint64(t.Fn)+1)
	if p != 0 {
		(*TExpr)(unsafe.Pointer(p)).Fop = uint8(op)
		(*TExpr)(unsafe.Pointer(p)).FaffExpr = 0
		(*TExpr)(unsafe.Pointer(p)).Fflags = uint32(EP_Leaf)
		v1 = uintptr(0)
		(*TExpr)(unsafe.Pointer(p)).FpRight = v1
		(*TExpr)(unsafe.Pointer(p)).FpLeft = v1
		(*TExpr)(unsafe.Pointer(p)).FpAggInfo = uintptr(0)
		*(*[8]byte)(unsafe.Pointer(p + 32)) = [8]byte{}
		*(*[8]byte)(unsafe.Pointer(p + 64)) = [8]byte{}
		(*TExpr)(unsafe.Pointer(p)).Fop2 = uint8(0)
		(*TExpr)(unsafe.Pointer(p)).FiTable = 0
		(*TExpr)(unsafe.Pointer(p)).FiColumn = 0
		*(*uintptr)(unsafe.Pointer(p + 8)) = p + 1*72
		libc.Xmemcpy(tls, *(*uintptr)(unsafe.Pointer(p + 8)), t.Fz, uint64(t.Fn))
		*(*int8)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(p + 8)) + uintptr(t.Fn))) = 0
		*(*int32)(unsafe.Pointer(p + 52)) = int32(int64(t.Fz) - int64((*TParse)(unsafe.Pointer(pParse)).FzTail))
		if int32(_sqlite3CtypeMap[uint8(*(*int8)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(p + 8)))))])&128 != 0 {
			_sqlite3DequoteExpr(tls, p)
		}
		(*TExpr)(unsafe.Pointer(p)).FnHeight = int32(1)
		if int32((*TParse)(unsafe.Pointer(pParse)).FeParseMode) >= 2 {
			return _sqlite3RenameTokenMap(tls, pParse, p, unsafe.Pointer(&t))
		}
	}
	return p
}

func _translateColumnToCopy(tls *libc.TLS, pParse uintptr, iStart int32, iTabCur int32, iRegister int32, iAutoidxCur int32) {
	var iEnd int32
	var pOp, v uintptr
	v = (*TParse)(unsafe.Pointer(pParse)).FpVdbe
	pOp = _sqlite3VdbeGetOp(tls, v, iStart)
	iEnd = _sqlite3VdbeCurrentAddr(tls, v)
	if (*Tsqlite3)(unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb)).FmallocFailed != 0 {
		return
	}
	for {
		if !(iStart < iEnd) {
			break
		}
		if (*TVdbeOp)(unsafe.Pointer(pOp)).Fp1 != iTabCur {
			goto _1
		}
		if int32((*TVdbeOp)(unsafe.Pointer(pOp)).Fopcode) == 95 {
			(*TVdbeOp)(unsafe.Pointer(pOp)).Fopcode = uint8(OP_Copy)
			(*TVdbeOp)(unsafe.Pointer(pOp)).Fp1 = (*TVdbeOp)(unsafe.Pointer(pOp)).Fp2 + iRegister
			(*TVdbeOp)(unsafe.Pointer(pOp)).Fp2 = (*TVdbeOp)(unsafe.Pointer(pOp)).Fp3
			(*TVdbeOp)(unsafe.Pointer(pOp)).Fp3 = 0
			(*TVdbeOp)(unsafe.Pointer(pOp)).Fp5 = uint16(2)
		} else {
			if int32((*TVdbeOp)(unsafe.Pointer(pOp)).Fopcode) == 136 {
				(*TVdbeOp)(unsafe.Pointer(pOp)).Fopcode = uint8(OP_Sequence)
				(*TVdbeOp)(unsafe.Pointer(pOp)).Fp1 = iAutoidxCur
			}
		}
		goto _1
	_1:
		;
		iStart = iStart + 1
		pOp += 24
	}
}

func _trimFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr) {
	var aLen, azChar, z, zCharSet, zIn, v1 uintptr
	var flags, i, nChar int32
	var len1, len11, nIn uint32
	aLen = uintptr(0)
	azChar = uintptr(0)
	if Xsqlite3_value_type(tls, *(*uintptr)(unsafe.Pointer(argv))) == 5 {
		return
	}
	zIn = Xsqlite3_value_text(tls, *(*uintptr)(unsafe.Pointer(argv)))
	if zIn == 0 {
		return
	}
	nIn = uint32(Xsqlite3_value_bytes(tls, *(*uintptr)(unsafe.Pointer(argv))))
	if argc == 1 {
		nChar = int32(1)
		aLen = uintptr(unsafe.Pointer(&_lenOne))
		azChar = uintptr(unsafe.Pointer(&_azOne))
		zCharSet = uintptr(0)
	} else {
		v1 = Xsqlite3_value_text(tls, *(*uintptr)(unsafe.Pointer(argv + 1*8)))
		zCharSet = v1
		if v1 == 0 {
			return
		} else {
			z = zCharSet
			nChar = int32(0)
			for {
				if !(*(*uint8)(unsafe.Pointer(z)) != 0) {
					break
				}
				v1 = z
				z = z + 1
				if int32(*(*uint8)(unsafe.Pointer(v1))) >= 192 {
					for int32(*(*uint8)(unsafe.Pointer(z)))&192 == 128 {
						z = z + 1
					}
				}
				goto _2
			_2:
				;
				nChar = nChar + 1
			}
			if nChar > 0 {
				azChar = _contextMalloc(tls, context, int64(uint64(int64(nChar))*uint64(12)))
				if azChar == 0 {
					return
				}
				aLen = azChar + uintptr(nChar)*8
				z = zCharSet
				nChar = int32(0)
				for {
					if !(*(*uint8)(unsafe.Pointer(z)) != 0) {
						break
					}
					*(*uintptr)(unsafe.Pointer(azChar + uintptr(nChar)*8)) = z
					v1 = z
					z = z + 1
					if int32(*(*uint8)(unsafe.Pointer(v1))) >= 192 {
						for int32(*(*uint8)(unsafe.Pointer(z)))&192 == 128 {
							z = z + 1
						}
					}
					*(*uint32)(unsafe.Pointer(aLen + uintptr(nChar)*4)) = uint32(int64(z) - int64(*(*uintptr)(unsafe.Pointer(azChar + uintptr(nChar)*8))))
					goto _4
				_4:
					;
					nChar = nChar + 1
				}
			}
		}
	}
	if nChar > 0 {
		flags = int32(int64(Xsqlite3_user_data(tls, context)))
		if flags&1 != 0 {
			for nIn > 0 {
				len1 = uint32(0)
				i = 0
				for {
					if !(i < nChar) {
						break
					}
					len1 = *(*uint32)(unsafe.Pointer(aLen + uintptr(i)*4))
					if len1 <= nIn && libc.Xmemcmp(tls, zIn, *(*uintptr)(unsafe.Pointer(azChar + uintptr(i)*8)), uint64(len1)) == 0 {
						break
					}
					goto _6
				_6:
					;
					i = i + 1
				}
				if i >= nChar {
					break
				}
				zIn = zIn + uintptr(len1)
				nIn = nIn - len1
			}
		}
		if flags&2 != 0 {
			for nIn > 0 {
				len11 = uint32(0)
				i = 0
				for {
					if !(i < nChar) {
						break
					}
					len11 = *(*uint32)(unsafe.Pointer(aLen + uintptr(i)*4))
					if len11 <= nIn && libc.Xmemcmp(tls, zIn+uintptr(nIn-len11), *(*uintptr)(unsafe.Pointer(azChar + uintptr(i)*8)), uint64(len11)) == 0 {
						break
					}
					goto _7
				_7:
					;
					i = i + 1
				}
				if i >= nChar {
					break
				}
				nIn = nIn - len11
			}
		}
		if zCharSet != 0 {
			Xsqlite3_free(tls, azChar)
		}
	}
	Xsqlite3_result_text(tls, context, zIn, int32(nIn), uintptr(18446744073709551615))
}

func _vdbeUnbind(tls *libc.TLS, p uintptr, i uint32) (r int32) {
	var pVar uintptr
	var v1, v3 uint32
	var v2, v4 bool
	if _vdbeSafetyNotNull(tls, p) != 0 {
		return _sqlite3MisuseError(tls, int32(95387))
	}
	Xsqlite3_mutex_enter(tls, (*Tsqlite3)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).Fdb)).Fmutex)
	if int32((*TVdbe)(unsafe.Pointer(p)).FeVdbeState) != 1 {
		bp := tls.Alloc(16)
		defer tls.Free(16)
		_sqlite3Error(tls, (*TVdbe)(unsafe.Pointer(p)).Fdb, _sqlite3MisuseError(tls, int32(95391)))
		Xsqlite3_mutex_leave(tls, (*Tsqlite3)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).Fdb)).Fmutex)
		Xsqlite3_log(tls, int32(SQLITE_MISUSE), __ccgo_ts+6585, libc.VaList(bp+8, (*TVdbe)(unsafe.Pointer(p)).FzSql))
		return _sqlite3MisuseError(tls, int32(95395))
	}
	if i >= uint32((*TVdbe)(unsafe.Pointer(p)).FnVar) {
		_sqlite3Error(tls, (*TVdbe)(unsafe.Pointer(p)).Fdb, int32(SQLITE_RANGE))
		Xsqlite3_mutex_leave(tls, (*Tsqlite3)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).Fdb)).Fmutex)
		return int32(SQLITE_RANGE)
	}
	pVar = (*TVdbe)(unsafe.Pointer(p)).FaVar + uintptr(i)*56
	if v2 = (*TVdbe)(unsafe.Pointer(p)).Fexpmask != 0; v2 {
		if i >= 31 {
			v1 = uint32(0x80000000)
		} else {
			v1 = uint32(1) << i
		}
	}
	if v2 && (*TVdbe)(unsafe.Pointer(p)).Fexpmask&v1 != 0 {
		if v4 = (*TVdbe)(unsafe.Pointer(p)).Fsmimask == 0; !v4 {
			if i >= 31 {
				v3 = uint32(0x80000000)
			} else {
				v3 = uint32(1) << i
			}
		}
		if v4 || (*TVdbe)(unsafe.Pointer(p)).Fsmimask&v3 == 0 || int32((*TMem)(unsafe.Pointer(pVar)).Fflags)&4 != 0 && *(*Ti64)(unsafe.Pointer(pVar)) >= 0 && *(*Ti64)(unsafe.Pointer(pVar)) <= 1 {
			libc.SetBitFieldPtr16Uint32(p+200, uint32(1), 0, 0x3)
		}
	}
	_sqlite3VdbeMemRelease(tls, pVar)
	(*TMem)(unsafe.Pointer(pVar)).Fflags = uint16(MEM_Null)
	(*Tsqlite3)(unsafe.Pointer((*TVdbe)(unsafe.Pointer(p)).Fdb)).FerrCode = SQLITE_OK
	return SQLITE_OK
}

func _winRandomness(tls *libc.TLS, pVfs uintptr, nBuf int32, zBuf uintptr) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var cnt TULONGLONG
	var e TEntropyGatherer
	var pid TDWORD
	var v1 int32
	var _ TLARGE_INTEGER
	var _ TFILETIME
	_ = pVfs
	libc.Xmemset(tls, zBuf, 0, uint64(nBuf))
	e.Fa = zBuf
	e.Fna = nBuf
	e.FnXor = 0
	e.Fi = 0
	(*(*func(*libc.TLS, TLPFILETIME))(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(17)].FpCurrent})))(tls, bp)
	_xorMemory(tls, unsafe.Pointer(&e), unsafe.Pointer(bp), int32(8))
	pid = (*(*func(*libc.TLS) TDWORD)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(9)].FpCurrent})))(tls)
	_xorMemory(tls, unsafe.Pointer(&e), unsafe.Pointer(&pid), int32(4))
	cnt = (*(*func(*libc.TLS) TULONGLONG)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(19)].FpCurrent})))(tls)
	_xorMemory(tls, unsafe.Pointer(&e), unsafe.Pointer(&cnt), int32(8))
	(*(*func(*libc.TLS, uintptr) TBOOL)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(34)].FpCurrent})))(tls, bp+8)
	_xorMemory(tls, unsafe.Pointer(&e), unsafe.Pointer(bp+8), int32(8))
	if e.FnXor > nBuf {
		v1 = nBuf
	} else {
		v1 = e.FnXor
	}
	return v1
}

func _xorMemory(tls *libc.TLS, p unsafe.Pointer, x unsafe.Pointer, sz int32) {
	var j, k, v3 int32
	var v2 uintptr
	j = 0
	k = *(*int32)(unsafe.Add(p, 12))
	for {
		if !(j < sz) {
			break
		}
		v3 = k
		k = k + 1
		v2 = *(*uintptr)(p) + uintptr(v3)
		*(*uint8)(unsafe.Pointer(v2)) = uint8(int32(*(*uint8)(unsafe.Pointer(v2))) ^ int32(*(*uint8)(unsafe.Add(x, uintptr(j)))))
		if k >= *(*int32)(unsafe.Add(p, 8)) {
			k = 0
		}
		goto _1
	_1:
		;
		j = j + 1
	}
	*(*int32)(unsafe.Add(p, 12)) = k
	*(*int32)(unsafe.Add(p, 16)) += sz
}
