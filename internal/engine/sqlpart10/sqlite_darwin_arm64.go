//go:build darwin && arm64

// Code generated from modernc.org/sqlite v1.63.0. DO NOT EDIT.
package sqlpart10

import (
	libc "modernc.org/libc"
	unsafe "unsafe"
)

var _ unsafe.Pointer

func callbackXsqlite3_strglob() func(tls *libc.TLS, zGlobPattern uintptr, zString uintptr) (r int32) {
	return Xsqlite3_strglob
}
func callbackXsqlite3_strlike() func(tls *libc.TLS, zPattern uintptr, zStr uintptr, esc uint32) (r int32) {
	return Xsqlite3_strlike
}
func callback_sqlite3VdbeValueListFree() func(tls *libc.TLS, pToDelete uintptr) {
	return _sqlite3VdbeValueListFree
}
func callback_likeFunc() func(tls *libc.TLS, context uintptr, argc int32, argv uintptr) {
	return _likeFunc
}

//go:linkname _sqlite3Utf8Trans1 goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Utf8Trans1
var _sqlite3Utf8Trans1 [64]uint8

//go:linkname _sqlite3CtypeMap goforj.dev/sqlite/internal/engine/sqlbase._sqlite3CtypeMap
var _sqlite3CtypeMap [256]uint8

//go:linkname _sqlite3UpperToLower goforj.dev/sqlite/internal/engine/sqlbase._sqlite3UpperToLower
var _sqlite3UpperToLower [274]uint8

//go:linkname _globInfo goforj.dev/sqlite/internal/engine/sqlbase._globInfo
var _globInfo TcompareInfo

//go:linkname _likeInfoNorm goforj.dev/sqlite/internal/engine/sqlbase._likeInfoNorm
var _likeInfoNorm TcompareInfo

//go:linkname _sqlite3VdbeAddOp3 goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3VdbeAddOp3
func _sqlite3VdbeAddOp3(tls *libc.TLS, p uintptr, op int32, p1 int32, p2 int32, p3 int32) (r int32)

//go:linkname _sqlite3VdbeAddFunctionCall goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3VdbeAddFunctionCall
func _sqlite3VdbeAddFunctionCall(tls *libc.TLS, pParse uintptr, p1 int32, p2 int32, p3 int32, nArg int32, pFunc uintptr, eCallCtx int32) (r int32)

//go:linkname _statGetFuncdef goforj.dev/sqlite/internal/engine/sqlbase._statGetFuncdef
var _statGetFuncdef TFuncDef

//go:linkname _sqlite3GetVdbe goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3GetVdbe
func _sqlite3GetVdbe(tls *libc.TLS, pParse uintptr) (r uintptr)

//go:linkname _sqlite3ExprCompare goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3ExprCompare
func _sqlite3ExprCompare(tls *libc.TLS, pParse uintptr, pA uintptr, pB uintptr, iTab int32) (r int32)

//go:linkname _sqlite3ExprNNCollSeq goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3ExprNNCollSeq
func _sqlite3ExprNNCollSeq(tls *libc.TLS, pParse uintptr, pExpr uintptr) (r uintptr)

//go:linkname _sqlite3IsBinary goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3IsBinary
func _sqlite3IsBinary(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _exprNodeIsConstant goforj.dev/sqlite/internal/engine/sqlpart5._exprNodeIsConstant
func _exprNodeIsConstant(tls *libc.TLS, pWalker uintptr, pExpr uintptr) (r int32)

//go:linkname _sqlite3WalkExpr goforj.dev/sqlite/internal/engine/sqlpart4._sqlite3WalkExpr
func _sqlite3WalkExpr(tls *libc.TLS, pWalker uintptr, pExpr uintptr) (r int32)

//go:linkname _moveToRoot goforj.dev/sqlite/internal/engine/sqlpart2._moveToRoot
func _moveToRoot(tls *libc.TLS, pCur uintptr) (r int32)

//go:linkname _moveToLeftmost goforj.dev/sqlite/internal/engine/sqlpart2._moveToLeftmost
func _moveToLeftmost(tls *libc.TLS, pCur uintptr) (r int32)

//go:linkname _sqlite3DbMallocRawNN goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbMallocRawNN
func _sqlite3DbMallocRawNN(tls *libc.TLS, db uintptr, n Tu64) (r uintptr)

//go:linkname _sqlite3DequoteExpr goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3DequoteExpr
func _sqlite3DequoteExpr(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3ExprCheckHeight goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3ExprCheckHeight
func _sqlite3ExprCheckHeight(tls *libc.TLS, pParse uintptr, nHeight int32) (r int32)

//go:linkname _sqlite3DbStrNDup goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbStrNDup
func _sqlite3DbStrNDup(tls *libc.TLS, db uintptr, z uintptr, n Tu64) (r uintptr)

//go:linkname _sqlite3Dequote goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Dequote
func _sqlite3Dequote(tls *libc.TLS, z uintptr)

//go:linkname _sqlite3FindDbName goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3FindDbName
func _sqlite3FindDbName(tls *libc.TLS, db uintptr, zName uintptr) (r int32)

//go:linkname _sqlite3DbFree__ccgo_gp goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbFree__ccgo_gp
func _sqlite3DbFree__ccgo_gp(tls *libc.TLS, db unsafe.Pointer, p uintptr)

//go:linkname _sqlite3FkReferences goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3FkReferences
func _sqlite3FkReferences(tls *libc.TLS, pTab uintptr) (r uintptr)

//go:linkname _fkParentIsModified goforj.dev/sqlite/internal/engine/sqlpart4._fkParentIsModified
func _fkParentIsModified(tls *libc.TLS, pTab uintptr, p uintptr, aChange uintptr, bChngRowid int32) (r int32)

//go:linkname _sqlite3StrICmp goforj.dev/sqlite/internal/engine/sqlbase._sqlite3StrICmp
func _sqlite3StrICmp(tls *libc.TLS, zLeft uintptr, zRight uintptr) (r int32)

//go:linkname _sqlite3ColumnColl goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3ColumnColl
func _sqlite3ColumnColl(tls *libc.TLS, pCol uintptr) (r uintptr)

//go:linkname _sqlite3StrBINARY goforj.dev/sqlite/internal/engine/sqlbase._sqlite3StrBINARY
var _sqlite3StrBINARY [7]int8

//go:linkname _sqlite3VMPrintf goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VMPrintf
func _sqlite3VMPrintf(tls *libc.TLS, db uintptr, zFormat uintptr, ap Tva_list) (r uintptr)

//go:linkname __ccgo_ts goforj.dev/sqlite/internal/engine/sqlbase.__ccgo_ts
var __ccgo_ts uintptr

//go:linkname _sqlite3PExpr goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3PExpr
func _sqlite3PExpr(tls *libc.TLS, pParse uintptr, op int32, pLeft uintptr, pRight uintptr) (r uintptr)

//go:linkname _sqlite3ExprAnd goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3ExprAnd
func _sqlite3ExprAnd(tls *libc.TLS, pParse uintptr, pLeft uintptr, pRight uintptr) (r uintptr)

//go:linkname _sqlite3ColumnExprAuth goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3ColumnExprAuth
func _sqlite3ColumnExprAuth(tls *libc.TLS, pTab uintptr, pCol uintptr, pParse uintptr) (r uintptr)

//go:linkname _sqlite3ExprDup goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3ExprDup
func _sqlite3ExprDup(tls *libc.TLS, db uintptr, p uintptr, flags int32) (r uintptr)

//go:linkname _sqlite3ExprListAppend goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3ExprListAppend
func _sqlite3ExprListAppend(tls *libc.TLS, pParse uintptr, pList uintptr, pExpr uintptr) (r uintptr)

//go:linkname _sqlite3DbMallocZero goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbMallocZero
func _sqlite3DbMallocZero(tls *libc.TLS, db uintptr, n Tu64) (r uintptr)

//go:linkname _sqlite3SrcListAppend goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3SrcListAppend
func _sqlite3SrcListAppend(tls *libc.TLS, pParse uintptr, pList uintptr, pTable uintptr, pDatabase uintptr) (r uintptr)

//go:linkname _sqlite3DbStrDup goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbStrDup
func _sqlite3DbStrDup(tls *libc.TLS, db uintptr, z uintptr) (r uintptr)

//go:linkname _sqlite3SelectNew goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3SelectNew
func _sqlite3SelectNew(tls *libc.TLS, pParse uintptr, pEList uintptr, pSrc uintptr, pWhere uintptr, pGroupBy uintptr, pHaving uintptr, pOrderBy uintptr, selFlags Tu32, pLimit uintptr) (r uintptr)

//go:linkname _sqlite3ExprListDup goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3ExprListDup
func _sqlite3ExprListDup(tls *libc.TLS, db uintptr, p uintptr, flags int32) (r uintptr)

//go:linkname _sqlite3SelectDup goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3SelectDup
func _sqlite3SelectDup(tls *libc.TLS, db uintptr, pDup uintptr, flags int32) (r uintptr)

//go:linkname _sqlite3ExprDelete goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ExprDelete
func _sqlite3ExprDelete(tls *libc.TLS, db unsafe.Pointer, p uintptr)

//go:linkname _sqlite3ExprListDelete goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ExprListDelete
func _sqlite3ExprListDelete(tls *libc.TLS, db unsafe.Pointer, pList uintptr)

//go:linkname _sqlite3SelectDelete goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3SelectDelete
func _sqlite3SelectDelete(tls *libc.TLS, db unsafe.Pointer, p uintptr)

//go:linkname _fkTriggerDelete goforj.dev/sqlite/internal/engine/sqlpart7._fkTriggerDelete
func _fkTriggerDelete(tls *libc.TLS, dbMem unsafe.Pointer, p uintptr)

//go:linkname _sqlite3CodeRowTriggerDirect goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3CodeRowTriggerDirect
func _sqlite3CodeRowTriggerDirect(tls *libc.TLS, pParse uintptr, p uintptr, pTab uintptr, reg int32, orconf int32, ignoreJump int32)

//go:linkname _sqlite3ExprSkipCollate goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3ExprSkipCollate
func _sqlite3ExprSkipCollate(tls *libc.TLS, pExpr uintptr) (r uintptr)

//go:linkname _sqlite3KeyInfoOfIndex goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3KeyInfoOfIndex
func _sqlite3KeyInfoOfIndex(tls *libc.TLS, pParse uintptr, pIdx uintptr) (r uintptr)

//go:linkname _sqlite3DbFreeNN goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbFreeNN
func _sqlite3DbFreeNN(tls *libc.TLS, db unsafe.Pointer, p uintptr)

//go:linkname _sqlite3VdbeMemSetNull goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeMemSetNull
func _sqlite3VdbeMemSetNull(tls *libc.TLS, pMem uintptr)

//go:linkname _sqlite3ValueNew goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3ValueNew
func _sqlite3ValueNew(tls *libc.TLS, db uintptr) (r uintptr)

//go:linkname _sqlite3VdbeReprepareOnBind goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3VdbeReprepareOnBind
func _sqlite3VdbeReprepareOnBind(tls *libc.TLS, v uintptr, iVar int32, bSmallint int32)

//go:linkname _sqlite3VdbeMemCopy goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3VdbeMemCopy
func _sqlite3VdbeMemCopy(tls *libc.TLS, pTo uintptr, pFrom uintptr) (r int32)

//go:linkname _applyAffinity goforj.dev/sqlite/internal/engine/sqlpart3._applyAffinity
func _applyAffinity(tls *libc.TLS, pRec uintptr, affinity int8, enc Tu8)

//go:linkname _sqlite3AffinityType goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3AffinityType
func _sqlite3AffinityType(tls *libc.TLS, zIn uintptr, pCol uintptr) (r int8)

//go:linkname _sqlite3VdbeMemExpandBlob goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeMemExpandBlob
func _sqlite3VdbeMemExpandBlob(tls *libc.TLS, pMem uintptr) (r int32)

//go:linkname _sqlite3VdbeMemCast goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3VdbeMemCast
func _sqlite3VdbeMemCast(tls *libc.TLS, pMem uintptr, aff Tu8, encoding Tu8) (r int32)

//go:linkname _sqlite3VdbeMemSetInt64 goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeMemSetInt64
func _sqlite3VdbeMemSetInt64(tls *libc.TLS, pMem uintptr, val Ti64)

//go:linkname _sqlite3DecOrHexToI64 goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3DecOrHexToI64
func _sqlite3DecOrHexToI64(tls *libc.TLS, z uintptr, pOut uintptr) (r int32)

//go:linkname _sqlite3MPrintf goforj.dev/sqlite/internal/engine/sqlbase._sqlite3MPrintf
func _sqlite3MPrintf(tls *libc.TLS, db uintptr, zFormat uintptr, va uintptr) (r uintptr)

//go:linkname _sqlite3ValueSetStr goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3ValueSetStr
func _sqlite3ValueSetStr(tls *libc.TLS, v uintptr, n int32, z uintptr, enc Tu8, __ccgo_fp_xDel uintptr)

//go:linkname _sqlite3Fp10Convert2 goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Fp10Convert2
func _sqlite3Fp10Convert2(tls *libc.TLS, d Tu64, p int32) (r float64)

//go:linkname _sqlite3VdbeChangeEncoding goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeChangeEncoding
func _sqlite3VdbeChangeEncoding(tls *libc.TLS, pMem uintptr, desiredEnc int32) (r int32)

//go:linkname _sqlite3VdbeMemNumerify goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3VdbeMemNumerify
func _sqlite3VdbeMemNumerify(tls *libc.TLS, pMem uintptr) (r int32)

//go:linkname _sqlite3VdbeMemSetStr goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3VdbeMemSetStr
func _sqlite3VdbeMemSetStr(tls *libc.TLS, pMem uintptr, z uintptr, n Ti64, enc Tu8, __ccgo_fp_xDel uintptr) (r int32)

//go:linkname _sqlite3HexToBlob goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3HexToBlob
func _sqlite3HexToBlob(tls *libc.TLS, db uintptr, z uintptr, n int32) (r uintptr)

//go:linkname _sqlite3FindFunction goforj.dev/sqlite/internal/engine/sqlpart4._sqlite3FindFunction
func _sqlite3FindFunction(tls *libc.TLS, db uintptr, zName uintptr, nArg int32, enc Tu8, createFlag Tu8) (r uintptr)

//go:linkname _sqlite3ValueText goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ValueText
func _sqlite3ValueText(tls *libc.TLS, pVal uintptr, enc Tu8) (r uintptr)

//go:linkname _sqlite3VdbeMemTooBig goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3VdbeMemTooBig
func _sqlite3VdbeMemTooBig(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _sqlite3ValueFree goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ValueFree
func _sqlite3ValueFree(tls *libc.TLS, v uintptr)

//go:linkname _sqlite3OomFault goforj.dev/sqlite/internal/engine/sqlbase._sqlite3OomFault
func _sqlite3OomFault(tls *libc.TLS, db uintptr) (r uintptr)

//go:linkname Xsqlite3_free goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_free
func Xsqlite3_free(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3WhereGetMask goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3WhereGetMask
func _sqlite3WhereGetMask(tls *libc.TLS, pMaskSet uintptr, iCursor int32) (r TBitmask)

//go:linkname _sqlite3WhereExprUsageFull goforj.dev/sqlite/internal/engine/sqlbase._sqlite3WhereExprUsageFull
func _sqlite3WhereExprUsageFull(tls *libc.TLS, pMaskSet uintptr, p uintptr) (r TBitmask)

//go:linkname _sqlite3ExprVectorSize goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3ExprVectorSize
func _sqlite3ExprVectorSize(tls *libc.TLS, pExpr uintptr) (r int32)

//go:linkname _sqlite3SubselectError goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3SubselectError
func _sqlite3SubselectError(tls *libc.TLS, pParse uintptr, nActual int32, nExpect int32)

//go:linkname _exprSelectUsage goforj.dev/sqlite/internal/engine/sqlinit._exprSelectUsage
func _exprSelectUsage(tls *libc.TLS, pMaskSet uintptr, pS uintptr) (r TBitmask)

//go:linkname _sqlite3WhereExprListUsage goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3WhereExprListUsage
func _sqlite3WhereExprListUsage(tls *libc.TLS, pMaskSet uintptr, pList uintptr) (r TBitmask)

//go:linkname _sqlite3ExprCompareSkip goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3ExprCompareSkip
func _sqlite3ExprCompareSkip(tls *libc.TLS, pA uintptr, pB uintptr, iTab int32) (r int32)

//go:linkname _exprIsConst goforj.dev/sqlite/internal/engine/sqlpart5._exprIsConst
func _exprIsConst(tls *libc.TLS, pParse uintptr, p uintptr, initFlag int32) (r int32)

//go:linkname _whereClauseInsert goforj.dev/sqlite/internal/engine/sqlpart7._whereClauseInsert
func _whereClauseInsert(tls *libc.TLS, pWC uintptr, p uintptr, wtFlags Tu16) (r int32)

//go:linkname _termIsEquivalence goforj.dev/sqlite/internal/engine/sqlbase._termIsEquivalence
func _termIsEquivalence(tls *libc.TLS, pParse uintptr, pExpr uintptr, pSrc uintptr) (r int32)

//go:linkname _exprCommute goforj.dev/sqlite/internal/engine/sqlbase._exprCommute
func _exprCommute(tls *libc.TLS, pParse uintptr, pExpr uintptr) (r Tu16)

//go:linkname _sqlite3ExprCanBeNull goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3ExprCanBeNull
func _sqlite3ExprCanBeNull(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _ops goforj.dev/sqlite/internal/engine/sqlbase._ops
var _ops [2]Tu8

//go:linkname _sqlite3ExprSimplifiedAndOr goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3ExprSimplifiedAndOr
func _sqlite3ExprSimplifiedAndOr(tls *libc.TLS, pExpr uintptr) (r uintptr)

//go:linkname _sqlite3ExprSkipCollateAndLikely goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ExprSkipCollateAndLikely
func _sqlite3ExprSkipCollateAndLikely(tls *libc.TLS, pExpr uintptr) (r uintptr)

//go:linkname _exprAnalyzeOrTerm goforj.dev/sqlite/internal/engine/sqlinit._exprAnalyzeOrTerm
func _exprAnalyzeOrTerm(tls *libc.TLS, pSrc uintptr, pWC uintptr, idxTerm int32)

//go:linkname _aType goforj.dev/sqlite/internal/engine/sqlbase._aType
var _aType [64]Tu8

//go:linkname _sqlite3ExprAffinity goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ExprAffinity
func _sqlite3ExprAffinity(tls *libc.TLS, pExpr uintptr) (r int8)

//go:linkname _sqlite3GetTempReg goforj.dev/sqlite/internal/engine/sqlbase._sqlite3GetTempReg
func _sqlite3GetTempReg(tls *libc.TLS, pParse uintptr) (r int32)

//go:linkname _sqlite3ExprCodeTarget goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ExprCodeTarget
func _sqlite3ExprCodeTarget(tls *libc.TLS, pParse uintptr, pExpr uintptr, target int32) (r int32)

//go:linkname _sqlite3VdbeGetOp goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeGetOp
func _sqlite3VdbeGetOp(tls *libc.TLS, p uintptr, addr int32) (r uintptr)

//go:linkname _sqlite3ReleaseTempReg goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ReleaseTempReg
func _sqlite3ReleaseTempReg(tls *libc.TLS, pParse uintptr, iReg int32)

//go:linkname _sqlite3ExprForVectorField goforj.dev/sqlite/internal/engine/sqlinit._sqlite3ExprForVectorField
func _sqlite3ExprForVectorField(tls *libc.TLS, pParse uintptr, pVector uintptr, iField int32, nField int32) (r uintptr)

//go:linkname _aOp goforj.dev/sqlite/internal/engine/sqlbase._aOp
var _aOp [4]struct {
	FzOp uintptr
	FeOp uint8
}

//go:linkname _sqlite3GetVTable goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3GetVTable
func _sqlite3GetVTable(tls *libc.TLS, db uintptr, pTab uintptr) (r uintptr)

//go:linkname _sqlite3VdbeMemRealify goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3VdbeMemRealify
func _sqlite3VdbeMemRealify(tls *libc.TLS, pMem uintptr) (r int32)

//go:linkname _sqlite3VdbeIntValue goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeIntValue
func _sqlite3VdbeIntValue(tls *libc.TLS, pMem uintptr) (r Ti64)

//go:linkname _sqlite3SchemaToIndex goforj.dev/sqlite/internal/engine/sqlbase._sqlite3SchemaToIndex
func _sqlite3SchemaToIndex(tls *libc.TLS, db uintptr, pSchema uintptr) (r int32)

//go:linkname _sqlite3BeginWriteOperation goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3BeginWriteOperation
func _sqlite3BeginWriteOperation(tls *libc.TLS, pParse uintptr, setStatement int32, iDb int32)

//go:linkname _openStatTable goforj.dev/sqlite/internal/engine/sqlinit._openStatTable
func _openStatTable(tls *libc.TLS, pParse uintptr, iDb int32, iStatCur int32, zWhere uintptr, zWhereType uintptr)

//go:linkname _analyzeOneTable goforj.dev/sqlite/internal/engine/sqlbase._analyzeOneTable
func _analyzeOneTable(tls *libc.TLS, pParse uintptr, pTab uintptr, pOnlyIdx uintptr, iStatCur int32, iMem int32, iTab int32)

//go:linkname _sqlite3ExprIsSingleTableConstraint goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3ExprIsSingleTableConstraint
func _sqlite3ExprIsSingleTableConstraint(tls *libc.TLS, pExpr uintptr, pSrcList uintptr, iSrc int32, bAllowSubq int32) (r int32)

//go:linkname _termCanDriveIndex goforj.dev/sqlite/internal/engine/sqlpart2._termCanDriveIndex
func _termCanDriveIndex(tls *libc.TLS, pTerm uintptr, pSrc uintptr, notReady TBitmask) (r int32)

//go:linkname Xsqlite3_log goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_log
func Xsqlite3_log(tls *libc.TLS, iErrCode int32, zFormat uintptr, va uintptr)

//go:linkname _whereLoopResize goforj.dev/sqlite/internal/engine/sqlpart5._whereLoopResize
func _whereLoopResize(tls *libc.TLS, db uintptr, p uintptr, n int32) (r int32)

//go:linkname _sqlite3ExprCompareCollSeq goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3ExprCompareCollSeq
func _sqlite3ExprCompareCollSeq(tls *libc.TLS, pParse uintptr, p unsafe.Pointer) (r uintptr)

//go:linkname _sqlite3VdbeSetP4KeyInfo goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3VdbeSetP4KeyInfo
func _sqlite3VdbeSetP4KeyInfo(tls *libc.TLS, pParse uintptr, pIdx uintptr)

//go:linkname _sqlite3WhereExplainBloomFilter goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3WhereExplainBloomFilter
func _sqlite3WhereExplainBloomFilter(tls *libc.TLS, pParse uintptr, pWInfo uintptr, pLevel uintptr) (r int32)

//go:linkname _sqlite3VdbeMakeLabel goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeMakeLabel
func _sqlite3VdbeMakeLabel(tls *libc.TLS, pParse unsafe.Pointer) (r int32)

//go:linkname _sqlite3ExprIfFalse goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ExprIfFalse
func _sqlite3ExprIfFalse(tls *libc.TLS, pParse uintptr, pExpr uintptr, dest int32, jumpIfNull int32)

//go:linkname _sqlite3GenerateIndexKey goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3GenerateIndexKey
func _sqlite3GenerateIndexKey(tls *libc.TLS, pParse uintptr, pIdx uintptr, iDataCur int32, regOut int32, prefixOnly int32, piPartIdxLabel unsafe.Pointer, pPrior uintptr, regPrior int32) (r int32)

//go:linkname _sqlite3VdbeAddOp4Int goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3VdbeAddOp4Int
func _sqlite3VdbeAddOp4Int(tls *libc.TLS, p uintptr, op int32, p1 int32, p2 int32, p3 int32, p4 int32) (r int32)

//go:linkname _sqlite3VdbeChangeP5 goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeChangeP5
func _sqlite3VdbeChangeP5(tls *libc.TLS, p uintptr, p5 Tu16)

//go:linkname _sqlite3VdbeResolveLabel goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3VdbeResolveLabel
func _sqlite3VdbeResolveLabel(tls *libc.TLS, v uintptr, x int32)

//go:linkname _translateColumnToCopy goforj.dev/sqlite/internal/engine/sqlpart5._translateColumnToCopy
func _translateColumnToCopy(tls *libc.TLS, pParse uintptr, iStart int32, iTabCur int32, iRegister int32, iAutoidxCur int32)

//go:linkname _sqlite3AuthCheck goforj.dev/sqlite/internal/engine/sqlbase._sqlite3AuthCheck
func _sqlite3AuthCheck(tls *libc.TLS, pParse uintptr, code int32, zArg1 uintptr, zArg2 uintptr, zArg3 uintptr) (r int32)

//go:linkname _srclistRenumberCursors goforj.dev/sqlite/internal/engine/sqlinit._srclistRenumberCursors
func _srclistRenumberCursors(tls *libc.TLS, pParse uintptr, aCsrMap uintptr, pSrc uintptr, iExcept int32)

//go:linkname _sqlite3WalkSelect goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3WalkSelect
func _sqlite3WalkSelect(tls *libc.TLS, pWalker uintptr, p uintptr) (r int32)

//go:linkname _sqlite3SrcItemAttachSubquery goforj.dev/sqlite/internal/engine/sqlpart4._sqlite3SrcItemAttachSubquery
func _sqlite3SrcItemAttachSubquery(tls *libc.TLS, pParse uintptr, pItem uintptr, pSelect uintptr, dupSelect int32) (r int32)

//go:linkname _sqlite3ParserAddCleanup goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ParserAddCleanup
func _sqlite3ParserAddCleanup(tls *libc.TLS, pParse uintptr, __ccgo_fp_xCleanup uintptr, pPtr uintptr) (r uintptr)

//go:linkname _sqlite3DeleteTable goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3DeleteTable
func _sqlite3DeleteTable(tls *libc.TLS, db unsafe.Pointer, pTable uintptr)

//go:linkname _sqlite3SrcListEnlarge goforj.dev/sqlite/internal/engine/sqlpart1._sqlite3SrcListEnlarge
func _sqlite3SrcListEnlarge(tls *libc.TLS, pParse uintptr, pSrc uintptr, nExtra int32, iStart int32) (r uintptr)

//go:linkname _sqlite3IdListDelete goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3IdListDelete
func _sqlite3IdListDelete(tls *libc.TLS, db unsafe.Pointer, pList uintptr)

//go:linkname _sqlite3SetJoinExpr goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3SetJoinExpr
func _sqlite3SetJoinExpr(tls *libc.TLS, p uintptr, iTable int32, joinFlag Tu32)

//go:linkname _sqlite3ExprTruthValue goforj.dev/sqlite/internal/engine/sqlpart1._sqlite3ExprTruthValue
func _sqlite3ExprTruthValue(tls *libc.TLS, pExpr uintptr) (r int32)

//go:linkname _sqlite3ExprCollSeq goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3ExprCollSeq
func _sqlite3ExprCollSeq(tls *libc.TLS, pParse uintptr, pExpr uintptr) (r uintptr)

//go:linkname _sqlite3ExprColUsed goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3ExprColUsed
func _sqlite3ExprColUsed(tls *libc.TLS, pExpr uintptr) (r TBitmask)

//go:linkname _agginfoPersistExprCb goforj.dev/sqlite/internal/engine/sqlbase._agginfoPersistExprCb
func _agginfoPersistExprCb(tls *libc.TLS, pWalker uintptr, pExpr uintptr) (r int32)

//go:linkname _havingToWhereExprCb goforj.dev/sqlite/internal/engine/sqlpart1._havingToWhereExprCb
func _havingToWhereExprCb(tls *libc.TLS, pWalker uintptr, pExpr uintptr) (r int32)

//go:linkname Xsqlite3_context_db_handle goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_context_db_handle
func Xsqlite3_context_db_handle(tls *libc.TLS, p uintptr) (r uintptr)

//go:linkname Xsqlite3_user_data goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_user_data
func Xsqlite3_user_data(tls *libc.TLS, p uintptr) (r uintptr)

//go:linkname _sqlite3ValueBytes goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ValueBytes
func _sqlite3ValueBytes(tls *libc.TLS, pVal uintptr, enc Tu8) (r int32)

//go:linkname Xsqlite3_result_error goforj.dev/sqlite/internal/engine/sqlpart9.Xsqlite3_result_error
func Xsqlite3_result_error(tls *libc.TLS, pCtx uintptr, z uintptr, n int32)

//go:linkname _selectWindowRewriteExprCb goforj.dev/sqlite/internal/engine/sqlpart1._selectWindowRewriteExprCb
func _selectWindowRewriteExprCb(tls *libc.TLS, pWalker uintptr, pExpr uintptr) (r int32)

//go:linkname _sqlite3WalkExprList goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3WalkExprList
func _sqlite3WalkExprList(tls *libc.TLS, pWalker uintptr, p uintptr) (r int32)

//go:linkname Xsqlite3_strnicmp goforj.dev/sqlite/internal/engine/sqlpart4.Xsqlite3_strnicmp
func Xsqlite3_strnicmp(tls *libc.TLS, zLeft uintptr, zRight uintptr, N int32) (r int32)

//go:linkname _sqlite3StdTypeLen goforj.dev/sqlite/internal/engine/sqlbase._sqlite3StdTypeLen
var _sqlite3StdTypeLen [6]uint8

//go:linkname _sqlite3StdType goforj.dev/sqlite/internal/engine/sqlbase._sqlite3StdType
var _sqlite3StdType [6]uintptr

//go:linkname _sqlite3StdTypeAffinity goforj.dev/sqlite/internal/engine/sqlbase._sqlite3StdTypeAffinity
var _sqlite3StdTypeAffinity [6]int8

//go:linkname _sqlite3DbMallocRaw goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbMallocRaw
func _sqlite3DbMallocRaw(tls *libc.TLS, db uintptr, n Tu64) (r uintptr)

//go:linkname _sqlite3ColumnIndex goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3ColumnIndex
func _sqlite3ColumnIndex(tls *libc.TLS, pTab uintptr, zCol uintptr) (r int32)

//go:linkname _sqlite3DbRealloc goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbRealloc
func _sqlite3DbRealloc(tls *libc.TLS, db uintptr, p uintptr, n Tu64) (r uintptr)

//go:linkname _sqlite3StrIHash goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3StrIHash
func _sqlite3StrIHash(tls *libc.TLS, z uintptr) (r Tu8)

//go:linkname _sqlite3ColumnExpr goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3ColumnExpr
func _sqlite3ColumnExpr(tls *libc.TLS, pTab uintptr, pCol uintptr) (r uintptr)

//go:linkname _sqlite3FindTable goforj.dev/sqlite/internal/engine/sqlpart4._sqlite3FindTable
func _sqlite3FindTable(tls *libc.TLS, db uintptr, zName uintptr, zDatabase uintptr) (r uintptr)

//go:linkname _isRowidAlias goforj.dev/sqlite/internal/engine/sqlpart5._isRowidAlias
func _isRowidAlias(tls *libc.TLS, pParse uintptr, pTab uintptr, zCol uintptr, zOp uintptr) (r int32)

//go:linkname _sqlite3NestedParse goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3NestedParse
func _sqlite3NestedParse(tls *libc.TLS, pParse uintptr, zFormat uintptr, va uintptr)

//go:linkname _sqlite3VdbeUsesBtree goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3VdbeUsesBtree
func _sqlite3VdbeUsesBtree(tls *libc.TLS, p uintptr, i int32)

//go:linkname _renameReloadSchema goforj.dev/sqlite/internal/engine/sqlpart7._renameReloadSchema
func _renameReloadSchema(tls *libc.TLS, pParse uintptr, iDb int32, p5 Tu16)

//go:linkname _sqlite3SrcListLookup goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3SrcListLookup
func _sqlite3SrcListLookup(tls *libc.TLS, pParse uintptr, pSrc uintptr) (r uintptr)

//go:linkname _sqlite3FixInit goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3FixInit
func _sqlite3FixInit(tls *libc.TLS, pFix uintptr, pParse uintptr, iDb int32, zType uintptr, pName uintptr)

//go:linkname _sqlite3FixSrcList goforj.dev/sqlite/internal/engine/sqlpart4._sqlite3FixSrcList
func _sqlite3FixSrcList(tls *libc.TLS, pFix uintptr, pList uintptr) (r int32)

//go:linkname _sqlite3ReadOnlyShadowTables goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3ReadOnlyShadowTables
func _sqlite3ReadOnlyShadowTables(tls *libc.TLS, db uintptr) (r int32)

//go:linkname _sqlite3CheckObjectName goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3CheckObjectName
func _sqlite3CheckObjectName(tls *libc.TLS, pParse uintptr, zName uintptr, zType uintptr, zTblName uintptr) (r int32)

//go:linkname _sqlite3HashFind goforj.dev/sqlite/internal/engine/sqlbase._sqlite3HashFind
func _sqlite3HashFind(tls *libc.TLS, pH unsafe.Pointer, pKey uintptr) (r uintptr)

//go:linkname _sqlite3CodeVerifySchema goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3CodeVerifySchema
func _sqlite3CodeVerifySchema(tls *libc.TLS, pParse uintptr, iDb int32)

//go:linkname _sqlite3RenameTokenRemap goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3RenameTokenRemap
func _sqlite3RenameTokenRemap(tls *libc.TLS, pParse uintptr, pTo uintptr, pFrom uintptr)

//go:linkname _sqlite3SrcListDelete goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3SrcListDelete
func _sqlite3SrcListDelete(tls *libc.TLS, db unsafe.Pointer, pList uintptr)

//go:linkname _sqlite3DeleteTrigger goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3DeleteTrigger
func _sqlite3DeleteTrigger(tls *libc.TLS, db unsafe.Pointer, pTrigger uintptr)

//go:linkname _sqlite3ReadSchema goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ReadSchema
func _sqlite3ReadSchema(tls *libc.TLS, pParse uintptr) (r int32)

//go:linkname _sqlite3HasExplicitNulls goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3HasExplicitNulls
func _sqlite3HasExplicitNulls(tls *libc.TLS, pParse uintptr, pList uintptr) (r int32)

//go:linkname _sqlite3LocateTableItem goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3LocateTableItem
func _sqlite3LocateTableItem(tls *libc.TLS, pParse uintptr, flags Tu32, p uintptr) (r uintptr)

//go:linkname _sqlite3PrimaryKeyIndex goforj.dev/sqlite/internal/engine/sqlbase._sqlite3PrimaryKeyIndex
func _sqlite3PrimaryKeyIndex(tls *libc.TLS, pTab uintptr) (r uintptr)

//go:linkname _sqlite3FindIndex goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3FindIndex
func _sqlite3FindIndex(tls *libc.TLS, db uintptr, zName uintptr, zDb uintptr) (r uintptr)

//go:linkname _sqlite3ForceNotReadOnly goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ForceNotReadOnly
func _sqlite3ForceNotReadOnly(tls *libc.TLS, pParse uintptr)

//go:linkname _sqlite3ExprListSetSortOrder goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ExprListSetSortOrder
func _sqlite3ExprListSetSortOrder(tls *libc.TLS, p uintptr, iSortOrder int32, eNulls int32)

//go:linkname _sqlite3ExprListCheckLength goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3ExprListCheckLength
func _sqlite3ExprListCheckLength(tls *libc.TLS, pParse uintptr, pEList uintptr, zObject uintptr)

//go:linkname _sqlite3ResolveSelfReference goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3ResolveSelfReference
func _sqlite3ResolveSelfReference(tls *libc.TLS, pParse uintptr, pTab uintptr, type1 int32, pExpr uintptr, pList uintptr) (r int32)

//go:linkname _sqlite3StringToId goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3StringToId
func _sqlite3StringToId(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3LocateCollSeq goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3LocateCollSeq
func _sqlite3LocateCollSeq(tls *libc.TLS, pParse uintptr, zName uintptr) (r uintptr)

//go:linkname _isDupColumn goforj.dev/sqlite/internal/engine/sqlpart11._isDupColumn
func _isDupColumn(tls *libc.TLS, pIdx uintptr, nKey int32, pPk uintptr, iCol int32) (r int32)

//go:linkname _sqlite3DefaultRowEst goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3DefaultRowEst
func _sqlite3DefaultRowEst(tls *libc.TLS, pIdx uintptr)

//go:linkname _estimateIndexWidth goforj.dev/sqlite/internal/engine/sqlpart5._estimateIndexWidth
func _estimateIndexWidth(tls *libc.TLS, pIdx uintptr)

//go:linkname _recomputeColumnsNotIndexed goforj.dev/sqlite/internal/engine/sqlpart7._recomputeColumnsNotIndexed
func _recomputeColumnsNotIndexed(tls *libc.TLS, pIdx uintptr)

//go:linkname _sqlite3TableColumnToIndex goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3TableColumnToIndex
func _sqlite3TableColumnToIndex(tls *libc.TLS, pIdx uintptr, iCol int32) (r int32)

//go:linkname _sqlite3IndexHasDuplicateRootPage goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3IndexHasDuplicateRootPage
func _sqlite3IndexHasDuplicateRootPage(tls *libc.TLS, pIndex uintptr) (r int32)

//go:linkname _sqlite3ReportError goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ReportError
func _sqlite3ReportError(tls *libc.TLS, iErr int32, lineno int32, zType uintptr) (r int32)

//go:linkname _sqlite3HashInsert goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3HashInsert
func _sqlite3HashInsert(tls *libc.TLS, pH uintptr, pKey uintptr, data uintptr) (r uintptr)

//go:linkname _sqlite3RefillIndex goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3RefillIndex
func _sqlite3RefillIndex(tls *libc.TLS, pParse uintptr, pIndex uintptr, memRootPage int32)

//go:linkname _sqlite3ChangeCookie goforj.dev/sqlite/internal/engine/sqlpart4._sqlite3ChangeCookie
func _sqlite3ChangeCookie(tls *libc.TLS, pParse uintptr, iDb int32)

//go:linkname _sqlite3VdbeAddParseSchemaOp goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3VdbeAddParseSchemaOp
func _sqlite3VdbeAddParseSchemaOp(tls *libc.TLS, p uintptr, iDb int32, zWhere uintptr, p5 Tu16)

//go:linkname _sqlite3FreeIndex goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3FreeIndex
func _sqlite3FreeIndex(tls *libc.TLS, db unsafe.Pointer, p uintptr)

//go:linkname _aCode goforj.dev/sqlite/internal/engine/sqlbase._aCode
var _aCode [4]Tu8

//go:linkname _sqlite3TableLock goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3TableLock
func _sqlite3TableLock(tls *libc.TLS, pParse uintptr, iDb int32, iTab TPgno, isWriteLock Tu8, zName uintptr)

//go:linkname _sqlite3VdbeAddOp4 goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3VdbeAddOp4
func _sqlite3VdbeAddOp4(tls *libc.TLS, p uintptr, op int32, p1 int32, p2 int32, p3 int32, zP4 uintptr, p4type int32) (r int32)

//go:linkname _nullRow goforj.dev/sqlite/internal/engine/sqlbase._nullRow
var _nullRow [6]int8

//go:linkname _sqlite3EndTable goforj.dev/sqlite/internal/engine/sqlpart1._sqlite3EndTable
func _sqlite3EndTable(tls *libc.TLS, pParse uintptr, pCons uintptr, pEnd uintptr, tabOpts Tu32, pSelect uintptr)

//go:linkname _sqlite3RenameExprlistUnmap goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3RenameExprlistUnmap
func _sqlite3RenameExprlistUnmap(tls *libc.TLS, pParse uintptr, pEList uintptr)

//go:linkname _likeInfoAlt goforj.dev/sqlite/internal/engine/sqlbase._likeInfoAlt
var _likeInfoAlt TcompareInfo

//go:linkname _sqlite3CreateFunc goforj.dev/sqlite/internal/engine/sqlbase._sqlite3CreateFunc
func _sqlite3CreateFunc(tls *libc.TLS, db uintptr, zFunctionName uintptr, nArg int32, enc int32, pUserData uintptr, __ccgo_fp_xSFunc uintptr, __ccgo_fp_xStep uintptr, __ccgo_fp_xFinal uintptr, __ccgo_fp_xValue uintptr, __ccgo_fp_xInverse uintptr, pDestructor uintptr) (r int32)

//go:linkname _sqlite3FindCollSeq goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3FindCollSeq
func _sqlite3FindCollSeq(tls *libc.TLS, db uintptr, enc Tu8, zName uintptr, create int32) (r uintptr)

//go:linkname _sqlite3VarintLen goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3VarintLen
func _sqlite3VarintLen(tls *libc.TLS, v Tu64) (r int32)

//go:linkname _mem0 goforj.dev/sqlite/internal/engine/sqlbase._mem0
var _mem0 TMem0Global

//go:linkname _vdbeSorterFlushPMA goforj.dev/sqlite/internal/engine/sqlpart2._vdbeSorterFlushPMA
func _vdbeSorterFlushPMA(tls *libc.TLS, pSorter uintptr) (r int32)

//go:linkname _sqlite3Realloc goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Realloc
func _sqlite3Realloc(tls *libc.TLS, pOld uintptr, nBytes Tu64) (r uintptr)

//go:linkname _sqlite3Malloc goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Malloc
func _sqlite3Malloc(tls *libc.TLS, n Tu64) (r uintptr)

//go:linkname _whereLoopInit goforj.dev/sqlite/internal/engine/sqlpart2._whereLoopInit
func _whereLoopInit(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3VdbeExplain goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3VdbeExplain
func _sqlite3VdbeExplain(tls *libc.TLS, pParse uintptr, bPush Tu8, zFmt uintptr, va uintptr) (r int32)

//go:linkname _sqlite3WhereTabFuncArgs goforj.dev/sqlite/internal/engine/sqlinit._sqlite3WhereTabFuncArgs
func _sqlite3WhereTabFuncArgs(tls *libc.TLS, pParse uintptr, pItem uintptr, pWC uintptr)

//go:linkname _sqlite3WhereAddLimit goforj.dev/sqlite/internal/engine/sqlinit._sqlite3WhereAddLimit
func _sqlite3WhereAddLimit(tls *libc.TLS, pWC uintptr, p uintptr)

//go:linkname _isDistinctRedundant goforj.dev/sqlite/internal/engine/sqlpart1._isDistinctRedundant
func _isDistinctRedundant(tls *libc.TLS, pParse uintptr, pTabList uintptr, pWC uintptr, pDistinct uintptr) (r int32)

//go:linkname _indexInAffinityOk goforj.dev/sqlite/internal/engine/sqlpart2._indexInAffinityOk
func _indexInAffinityOk(tls *libc.TLS, pParse uintptr, pTerm uintptr, idxaff Tu8) (r uintptr)

//go:linkname _sqlite3IndexAffinityOk goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3IndexAffinityOk
func _sqlite3IndexAffinityOk(tls *libc.TLS, pExpr unsafe.Pointer, idx_affinity int8) (r int32)

//go:linkname _constraintCompatibleWithOuterJoin goforj.dev/sqlite/internal/engine/sqlpart2._constraintCompatibleWithOuterJoin
func _constraintCompatibleWithOuterJoin(tls *libc.TLS, pTerm uintptr, pSrc uintptr) (r int32)

//go:linkname Xsqlite3_stricmp goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_stricmp
func Xsqlite3_stricmp(tls *libc.TLS, zLeft uintptr, zRight uintptr) (r int32)

//go:linkname _freeIndexInfo goforj.dev/sqlite/internal/engine/sqlpart11._freeIndexInfo
func _freeIndexInfo(tls *libc.TLS, db uintptr, pIdxInfo uintptr)

//go:linkname _termFromWhereClause goforj.dev/sqlite/internal/engine/sqlpart2._termFromWhereClause
func _termFromWhereClause(tls *libc.TLS, pWC uintptr, iTerm int32) (r uintptr)

//go:linkname _vtabBestIndex goforj.dev/sqlite/internal/engine/sqlpart9._vtabBestIndex
func _vtabBestIndex(tls *libc.TLS, pParse uintptr, pTab uintptr, p uintptr) (r int32)

//go:linkname _freeIdxStr goforj.dev/sqlite/internal/engine/sqlpart11._freeIdxStr
func _freeIdxStr(tls *libc.TLS, pIdxInfo uintptr)

//go:linkname _sqlite3LogEstFromDouble goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3LogEstFromDouble
func _sqlite3LogEstFromDouble(tls *libc.TLS, _x float64) (r TLogEst)

//go:linkname _sqlite3LogEst goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3LogEst
func _sqlite3LogEst(tls *libc.TLS, x Tu64) (r TLogEst)

//go:linkname _whereLoopAdjustCost goforj.dev/sqlite/internal/engine/sqlpart4._whereLoopAdjustCost
func _whereLoopAdjustCost(tls *libc.TLS, p uintptr, pTemplate uintptr)

//go:linkname _whereLoopFindLesser goforj.dev/sqlite/internal/engine/sqlpart3._whereLoopFindLesser
func _whereLoopFindLesser(tls *libc.TLS, ppPrev uintptr, pTemplate uintptr) (r uintptr)

//go:linkname _whereLoopClear goforj.dev/sqlite/internal/engine/sqlpart5._whereLoopClear
func _whereLoopClear(tls *libc.TLS, db uintptr, p uintptr)

//go:linkname _sqlite3DbNNFreeNN goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3DbNNFreeNN
func _sqlite3DbNNFreeNN(tls *libc.TLS, db unsafe.Pointer, p uintptr)

//go:linkname _whereLoopXfer goforj.dev/sqlite/internal/engine/sqlpart5._whereLoopXfer
func _whereLoopXfer(tls *libc.TLS, db uintptr, pTo uintptr, pFrom uintptr) (r int32)

//go:linkname _estLog goforj.dev/sqlite/internal/engine/sqlpart5._estLog
func _estLog(tls *libc.TLS, N TLogEst) (r TLogEst)

//go:linkname _sqlite3LogEstAdd goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3LogEstAdd
func _sqlite3LogEstAdd(tls *libc.TLS, a TLogEst, b TLogEst) (r TLogEst)

//go:linkname _whereUsablePartialIndex goforj.dev/sqlite/internal/engine/sqlinit._whereUsablePartialIndex
func _whereUsablePartialIndex(tls *libc.TLS, iTab int32, jointype Tu8, pWC uintptr, pWhere uintptr) (r int32)

//go:linkname _whereLoopOutputAdjust goforj.dev/sqlite/internal/engine/sqlpart1._whereLoopOutputAdjust
func _whereLoopOutputAdjust(tls *libc.TLS, pWC uintptr, pLoop uintptr, nRow TLogEst)

//go:linkname _whereIsCoveringIndex goforj.dev/sqlite/internal/engine/sqlpart2._whereIsCoveringIndex
func _whereIsCoveringIndex(tls *libc.TLS, pWInfo uintptr, pIdx uintptr, iTabCur int32) (r Tu32)

//go:linkname _sqlite3FaultSim goforj.dev/sqlite/internal/engine/sqlbase._sqlite3FaultSim
func _sqlite3FaultSim(tls *libc.TLS, iTest int32) (r int32)

//go:linkname _sqlite3Config goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Config
var _sqlite3Config TSqlite3Config

//go:linkname _sqlite3ExprCoveredByIndex goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ExprCoveredByIndex
func _sqlite3ExprCoveredByIndex(tls *libc.TLS, pExpr uintptr, iCur int32, pIdx uintptr) (r int32)

//go:linkname _indexColumnNotNull goforj.dev/sqlite/internal/engine/sqlpart6._indexColumnNotNull
func _indexColumnNotNull(tls *libc.TLS, pIdx uintptr, iCol int32) (r int32)

//go:linkname _whereRangeVectorLen goforj.dev/sqlite/internal/engine/sqlpart2._whereRangeVectorLen
func _whereRangeVectorLen(tls *libc.TLS, pParse uintptr, iCur int32, pIdx uintptr, nEq int32, pTerm uintptr) (r int32)

//go:linkname _sqlite3VdbeRecordCompareWithSkip goforj.dev/sqlite/internal/engine/sqlpart0._sqlite3VdbeRecordCompareWithSkip
func _sqlite3VdbeRecordCompareWithSkip(tls *libc.TLS, nKey1 int32, pKey1 uintptr, pPKey2 unsafe.Pointer, bSkip int32) (r int32)

//go:linkname _sqlite3VectorFieldSubexpr goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3VectorFieldSubexpr
func _sqlite3VectorFieldSubexpr(tls *libc.TLS, pVector uintptr, i int32) (r uintptr)

//go:linkname _sqlite3IndexColumnAffinity goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3IndexColumnAffinity
func _sqlite3IndexColumnAffinity(tls *libc.TLS, db uintptr, pIdx uintptr, iCol int32) (r int8)

//go:linkname _sqlite3SmallTypeSizes goforj.dev/sqlite/internal/engine/sqlbase._sqlite3SmallTypeSizes
var _sqlite3SmallTypeSizes [128]Tu8

//go:linkname _sqlite3VdbeSerialGet goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3VdbeSerialGet
func _sqlite3VdbeSerialGet(tls *libc.TLS, buf uintptr, serial_type Tu32, pMem uintptr)

//go:linkname _sqlite3MemCompare goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3MemCompare
func _sqlite3MemCompare(tls *libc.TLS, pMem1 uintptr, pMem2 uintptr, pColl uintptr) (r int32)

//go:linkname _whereRangeAdjust goforj.dev/sqlite/internal/engine/sqlpart1._whereRangeAdjust
func _whereRangeAdjust(tls *libc.TLS, pTerm uintptr, nNew TLogEst) (r TLogEst)

//go:linkname _sqlite3LogEstToInt goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3LogEstToInt
func _sqlite3LogEstToInt(tls *libc.TLS, x TLogEst) (r Tu64)

//go:linkname _sqlite3ProgressCheck goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3ProgressCheck
func _sqlite3ProgressCheck(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3VdbeMemRelease goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeMemRelease
func _sqlite3VdbeMemRelease(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3KeyInfoUnref goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3KeyInfoUnref
func _sqlite3KeyInfoUnref(tls *libc.TLS, p uintptr)

//go:linkname _computeMxChoice goforj.dev/sqlite/internal/engine/sqlpart2._computeMxChoice
func _computeMxChoice(tls *libc.TLS, pWInfo uintptr) (r int32)

//go:linkname _whereSortingCost goforj.dev/sqlite/internal/engine/sqlpart5._whereSortingCost
func _whereSortingCost(tls *libc.TLS, pWInfo uintptr, nRow TLogEst, nOrderBy int32, nSorted int32) (r TLogEst)

//go:linkname _whereLoopIsNoBetter goforj.dev/sqlite/internal/engine/sqlpart6._whereLoopIsNoBetter
func _whereLoopIsNoBetter(tls *libc.TLS, pCandidate uintptr, pBaseline uintptr) (r int32)

//go:linkname _whereInterstageHeuristic goforj.dev/sqlite/internal/engine/sqlinit._whereInterstageHeuristic
func _whereInterstageHeuristic(tls *libc.TLS, pWInfo uintptr)

//go:linkname _whereOmitNoopJoin goforj.dev/sqlite/internal/engine/sqlbase._whereOmitNoopJoin
func _whereOmitNoopJoin(tls *libc.TLS, pWInfo uintptr, notReady TBitmask) (r TBitmask)

//go:linkname _whereCheckIfBloomFilterIsUseful goforj.dev/sqlite/internal/engine/sqlinit._whereCheckIfBloomFilterIsUseful
func _whereCheckIfBloomFilterIsUseful(tls *libc.TLS, pWInfo uintptr)

//go:linkname _sqlite3OpenTable goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3OpenTable
func _sqlite3OpenTable(tls *libc.TLS, pParse uintptr, iCur int32, iDb int32, pTab uintptr, opcode int32)

//go:linkname _sqlite3VdbeChangeP4 goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3VdbeChangeP4
func _sqlite3VdbeChangeP4(tls *libc.TLS, p uintptr, addr int32, _zP4 uintptr, n int32)

//go:linkname _whereAddIndexedExpr goforj.dev/sqlite/internal/engine/sqlpart1._whereAddIndexedExpr
func _whereAddIndexedExpr(tls *libc.TLS, pParse uintptr, pIdx uintptr, iIdxCur int32, pTabItem uintptr)

//go:linkname _sqlite3WhereMalloc goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3WhereMalloc
func _sqlite3WhereMalloc(tls *libc.TLS, pWInfo uintptr, nByte Tu64) (r uintptr)

//go:linkname _sqlite3KeyInfoAlloc goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3KeyInfoAlloc
func _sqlite3KeyInfoAlloc(tls *libc.TLS, db uintptr, N int32, X int32) (r uintptr)

//go:linkname _sqlite3VdbeAppendP4 goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3VdbeAppendP4
func _sqlite3VdbeAppendP4(tls *libc.TLS, p uintptr, pP4 uintptr, n int32)

//go:linkname _sqlite3IndexBloomable goforj.dev/sqlite/internal/engine/sqlpart4._sqlite3IndexBloomable
func _sqlite3IndexBloomable(tls *libc.TLS, pIdx uintptr, N int32) (r int32)

//go:linkname _sqlite3ConstructBloomFilter goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3ConstructBloomFilter
func _sqlite3ConstructBloomFilter(tls *libc.TLS, pWInfo uintptr, iLevel int32, pLevel uintptr, notReady TBitmask)

//go:linkname _sqlite3WhereExplainOneScan goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3WhereExplainOneScan
func _sqlite3WhereExplainOneScan(tls *libc.TLS, pParse uintptr, pTabList uintptr, pLevel uintptr, wctrlFlags Tu16) (r int32)

//go:linkname _sqlite3WhereCodeOneLoopStart goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3WhereCodeOneLoopStart
func _sqlite3WhereCodeOneLoopStart(tls *libc.TLS, pParse uintptr, v uintptr, pWInfo uintptr, iLevel int32, pLevel uintptr, notReady TBitmask) (r2 TBitmask)

//go:linkname _whereInfoFree goforj.dev/sqlite/internal/engine/sqlpart5._whereInfoFree
func _whereInfoFree(tls *libc.TLS, db uintptr, pWInfo uintptr)

//go:linkname _sqlite3ErrorToParser goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ErrorToParser
func _sqlite3ErrorToParser(tls *libc.TLS, db uintptr, errCode int32) (r int32)

//go:linkname _exprListAppendList goforj.dev/sqlite/internal/engine/sqlpart1._exprListAppendList
func _exprListAppendList(tls *libc.TLS, pParse uintptr, pList uintptr, pAppend uintptr, bIntToNull int32) (r uintptr)

//go:linkname _sqlite3ExprListCompare goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3ExprListCompare
func _sqlite3ExprListCompare(tls *libc.TLS, pA uintptr, pB uintptr, iTab int32) (r int32)

//go:linkname _sqlite3ExprInt32 goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3ExprInt32
func _sqlite3ExprInt32(tls *libc.TLS, db uintptr, iVal int32) (r uintptr)

//go:linkname _sqlite3SrcListAssignCursors goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3SrcListAssignCursors
func _sqlite3SrcListAssignCursors(tls *libc.TLS, pParse uintptr, pList uintptr)

//go:linkname _sqlite3ResultSetOfSelect goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3ResultSetOfSelect
func _sqlite3ResultSetOfSelect(tls *libc.TLS, pParse uintptr, pSelect uintptr, aff int8) (r uintptr)

//go:linkname Xsqlite3_mprintf goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_mprintf
func Xsqlite3_mprintf(tls *libc.TLS, zFormat uintptr, va uintptr) (r uintptr)

//go:linkname Xsqlite3_vtab_config goforj.dev/sqlite/internal/engine/sqlpart5.Xsqlite3_vtab_config
func Xsqlite3_vtab_config(tls *libc.TLS, db uintptr, op int32, va uintptr) (r int32)

//go:linkname Xsqlite3_declare_vtab goforj.dev/sqlite/internal/engine/sqlpart5.Xsqlite3_declare_vtab
func Xsqlite3_declare_vtab(tls *libc.TLS, db uintptr, zCreateTable uintptr) (r int32)

//go:linkname _zDbstatSchema goforj.dev/sqlite/internal/engine/sqlbase._zDbstatSchema
var _zDbstatSchema [258]int8

//go:linkname Xsqlite3_initialize goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_initialize
func Xsqlite3_initialize(tls *libc.TLS) (r int32)

//go:linkname _sqlite3BtreeGetPageSize goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3BtreeGetPageSize
func _sqlite3BtreeGetPageSize(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _sqlite3Get4byte goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Get4byte
func _sqlite3Get4byte(tls *libc.TLS, p unsafe.Pointer) (r Tu32)

//go:linkname _sqlite3BtreeEnter goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3BtreeEnter
func _sqlite3BtreeEnter(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3BtreeGetReserveNoMutex goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3BtreeGetReserveNoMutex
func _sqlite3BtreeGetReserveNoMutex(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _sqlite3BtreeLeave goforj.dev/sqlite/internal/engine/sqlbase._sqlite3BtreeLeave
func _sqlite3BtreeLeave(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3PagerGet goforj.dev/sqlite/internal/engine/sqlbase._sqlite3PagerGet
func _sqlite3PagerGet(tls *libc.TLS, pPager uintptr, pgno TPgno, ppPage uintptr, flags int32) (r int32)

//go:linkname _sqlite3BtreePager goforj.dev/sqlite/internal/engine/sqlbase._sqlite3BtreePager
func _sqlite3BtreePager(tls *libc.TLS, p uintptr) (r uintptr)

//go:linkname _sqlite3PagerUnrefNotNull goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3PagerUnrefNotNull
func _sqlite3PagerUnrefNotNull(tls *libc.TLS, pPg uintptr)

//go:linkname _statClearCells goforj.dev/sqlite/internal/engine/sqlpart8._statClearCells
func _statClearCells(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3BtreeNext goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3BtreeNext
func _sqlite3BtreeNext(tls *libc.TLS, pCur uintptr, flags int32) (r int32)

//go:linkname _getCellInfo goforj.dev/sqlite/internal/engine/sqlpart2._getCellInfo
func _getCellInfo(tls *libc.TLS, pCur uintptr)

//go:linkname _sqlite3VdbeMemFromBtreeZeroOffset goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3VdbeMemFromBtreeZeroOffset
func _sqlite3VdbeMemFromBtreeZeroOffset(tls *libc.TLS, pCur uintptr, amt Tu32, pMem uintptr) (r int32)

//go:linkname _sqlite3VdbeMemMakeWriteable goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeMemMakeWriteable
func _sqlite3VdbeMemMakeWriteable(tls *libc.TLS, pMem uintptr) (r int32)

//go:linkname _sqlite3MallocZero goforj.dev/sqlite/internal/engine/sqlbase._sqlite3MallocZero
func _sqlite3MallocZero(tls *libc.TLS, n Tu64) (r uintptr)

//go:linkname _accessPayload goforj.dev/sqlite/internal/engine/sqlpart0._accessPayload
func _accessPayload(tls *libc.TLS, pCur uintptr, offset Tu32, amt Tu32, pBuf uintptr, eOp int32) (r int32)

//go:linkname _vdbeSkipField goforj.dev/sqlite/internal/engine/sqlpart1._vdbeSkipField
func _vdbeSkipField(tls *libc.TLS, mask TBitmask, iCol int32, pMem1 uintptr, pMem2 uintptr, bIntegrity int32) (r int32)

//go:linkname _sqlite3OsRead goforj.dev/sqlite/internal/engine/sqlbase._sqlite3OsRead
func _sqlite3OsRead(tls *libc.TLS, id uintptr, pBuf uintptr, amt int32, offset Ti64) (r int32)

//go:linkname _contextMalloc goforj.dev/sqlite/internal/engine/sqlpart3._contextMalloc
func _contextMalloc(tls *libc.TLS, context uintptr, nByte Ti64) (r uintptr)

//go:linkname _sqlite3HexToInt goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3HexToInt
func _sqlite3HexToInt(tls *libc.TLS, h int32) (r Tu8)

//go:linkname _setResultStrOrError goforj.dev/sqlite/internal/engine/sqlpart3._setResultStrOrError
func _setResultStrOrError(tls *libc.TLS, pCtx uintptr, z uintptr, n int32, enc Tu8, __ccgo_fp_xDel uintptr)

//go:linkname _sqlite3BtreeIsReadonly goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3BtreeIsReadonly
func _sqlite3BtreeIsReadonly(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _resizeIndexObject goforj.dev/sqlite/internal/engine/sqlpart5._resizeIndexObject
func _resizeIndexObject(tls *libc.TLS, pParse uintptr, pIdx uintptr, N int32) (r int32)

//go:linkname _hasColumn goforj.dev/sqlite/internal/engine/sqlpart7._hasColumn
func _hasColumn(tls *libc.TLS, aiCol uintptr, nCol int32, x int32) (r int32)

//go:linkname _fkChildIsModified goforj.dev/sqlite/internal/engine/sqlpart4._fkChildIsModified
func _fkChildIsModified(tls *libc.TLS, pTab uintptr, p uintptr, aChange uintptr, bChngRowid int32) (r int32)

//go:linkname _sqlite3LocateTable goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3LocateTable
func _sqlite3LocateTable(tls *libc.TLS, pParse uintptr, flags Tu32, zName uintptr, zDbase uintptr) (r uintptr)

//go:linkname _sqlite3TableColumnToStorage goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3TableColumnToStorage
func _sqlite3TableColumnToStorage(tls *libc.TLS, pTab uintptr, iCol Ti16) (r Ti16)

//go:linkname _sqlite3AuthReadCol goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3AuthReadCol
func _sqlite3AuthReadCol(tls *libc.TLS, pParse uintptr, zTab uintptr, zCol uintptr, iDb int32) (r int32)

//go:linkname _sqlite3GetTempRange goforj.dev/sqlite/internal/engine/sqlbase._sqlite3GetTempRange
func _sqlite3GetTempRange(tls *libc.TLS, pParse uintptr, nReg int32) (r int32)

//go:linkname _sqlite3IndexAffinityStr goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3IndexAffinityStr
func _sqlite3IndexAffinityStr(tls *libc.TLS, db uintptr, pIdx uintptr) (r uintptr)

//go:linkname _sqlite3ReleaseTempRange goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ReleaseTempRange
func _sqlite3ReleaseTempRange(tls *libc.TLS, pParse uintptr, iReg int32, nReg int32)

//go:linkname _sqlite3HaltConstraint goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3HaltConstraint
func _sqlite3HaltConstraint(tls *libc.TLS, pParse uintptr, errCode int32, onError int32, p4 uintptr, p4type Ti8, p5Errmsg Tu8)

//go:linkname _sqlite3MayAbort goforj.dev/sqlite/internal/engine/sqlbase._sqlite3MayAbort
func _sqlite3MayAbort(tls *libc.TLS, pParse uintptr)

//go:linkname _isSetNullAction goforj.dev/sqlite/internal/engine/sqlpart7._isSetNullAction
func _isSetNullAction(tls *libc.TLS, pParse uintptr, pFKey uintptr) (r int32)

//go:linkname _fkScanChildren goforj.dev/sqlite/internal/engine/sqlpart9._fkScanChildren
func _fkScanChildren(tls *libc.TLS, pParse uintptr, pSrc uintptr, pTab uintptr, pIdx uintptr, pFKey uintptr, aiCol uintptr, regData int32, nIncr int32)

//go:linkname _unsetJoinExpr goforj.dev/sqlite/internal/engine/sqlpart1._unsetJoinExpr
func _unsetJoinExpr(tls *libc.TLS, p uintptr, iTable int32, nullable int32)

//go:linkname _analyzeDatabase goforj.dev/sqlite/internal/engine/sqlbase._analyzeDatabase
func _analyzeDatabase(tls *libc.TLS, pParse uintptr, iDb int32)

//go:linkname _sqlite3ExprSetHeightAndFlags goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3ExprSetHeightAndFlags
func _sqlite3ExprSetHeightAndFlags(tls *libc.TLS, pParse uintptr, p uintptr)

//go:linkname _sqlite3BtreePrevious goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3BtreePrevious
func _sqlite3BtreePrevious(tls *libc.TLS, pCur uintptr, flags int32) (r int32)

//go:linkname _sqlite3VdbeMemInit goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3VdbeMemInit
func _sqlite3VdbeMemInit(tls *libc.TLS, pMem unsafe.Pointer, db uintptr, flags Tu16)

//go:linkname _vdbeMemClear goforj.dev/sqlite/internal/engine/sqlbase._vdbeMemClear
func _vdbeMemClear(tls *libc.TLS, p uintptr)

//go:linkname _vdbeIncrSwap goforj.dev/sqlite/internal/engine/sqlpart2._vdbeIncrSwap
func _vdbeIncrSwap(tls *libc.TLS, pIncr uintptr) (r int32)

//go:linkname _vdbePmaReaderSeek goforj.dev/sqlite/internal/engine/sqlpart2._vdbePmaReaderSeek
func _vdbePmaReaderSeek(tls *libc.TLS, pTask uintptr, pReadr uintptr, pFile uintptr, iOff Ti64) (r int32)

//go:linkname _vdbePmaReaderClear goforj.dev/sqlite/internal/engine/sqlpart2._vdbePmaReaderClear
func _vdbePmaReaderClear(tls *libc.TLS, pReadr uintptr)

//go:linkname _vdbeSorterCompareTail goforj.dev/sqlite/internal/engine/sqlpart2._vdbeSorterCompareTail
func _vdbeSorterCompareTail(tls *libc.TLS, pTask uintptr, pbKey2Cached uintptr, pKey1 uintptr, nKey1 int32, pKey2 uintptr, nKey2 int32) (r int32)

//go:linkname _vdbeMergeEngineNew goforj.dev/sqlite/internal/engine/sqlpart2._vdbeMergeEngineNew
func _vdbeMergeEngineNew(tls *libc.TLS, nReader int32) (r uintptr)

//go:linkname _vdbeSorterTreeDepth goforj.dev/sqlite/internal/engine/sqlpart2._vdbeSorterTreeDepth
func _vdbeSorterTreeDepth(tls *libc.TLS, nPMA int32) (r int32)

//go:linkname _vdbeMergeEngineFree goforj.dev/sqlite/internal/engine/sqlpart2._vdbeMergeEngineFree
func _vdbeMergeEngineFree(tls *libc.TLS, pMerger uintptr)

//go:linkname _vdbeSorterAddToTree goforj.dev/sqlite/internal/engine/sqlpart2._vdbeSorterAddToTree
func _vdbeSorterAddToTree(tls *libc.TLS, pTask uintptr, nDepth int32, iSeq int32, pRoot uintptr, pLeaf uintptr) (r int32)

//go:linkname _vdbeIncrMergerNew goforj.dev/sqlite/internal/engine/sqlpart2._vdbeIncrMergerNew
func _vdbeIncrMergerNew(tls *libc.TLS, pTask uintptr, pMerger uintptr, ppOut unsafe.Pointer) (r int32)

//go:linkname _vdbeSorterGetCompare goforj.dev/sqlite/internal/engine/sqlpart2._vdbeSorterGetCompare
func _vdbeSorterGetCompare(tls *libc.TLS, p uintptr) (r TSorterCompare)

//go:linkname _vdbeSortAllocUnpacked goforj.dev/sqlite/internal/engine/sqlpart2._vdbeSortAllocUnpacked
func _vdbeSortAllocUnpacked(tls *libc.TLS, pTask uintptr) (r int32)

//go:linkname _vdbeIncrMergerSetThreads goforj.dev/sqlite/internal/engine/sqlpart4._vdbeIncrMergerSetThreads
func _vdbeIncrMergerSetThreads(tls *libc.TLS, pIncr uintptr)

//go:linkname _vdbePmaReaderIncrInit goforj.dev/sqlite/internal/engine/sqlpart2._vdbePmaReaderIncrInit
func _vdbePmaReaderIncrInit(tls *libc.TLS, pReadr uintptr, eMode int32) (r int32)

//go:linkname _vdbePmaReaderIncrMergeInit goforj.dev/sqlite/internal/engine/sqlpart2._vdbePmaReaderIncrMergeInit
func _vdbePmaReaderIncrMergeInit(tls *libc.TLS, pReadr uintptr, eMode int32) (r int32)

//go:linkname _vdbeMergeEngineInit goforj.dev/sqlite/internal/engine/sqlpart2._vdbeMergeEngineInit
func _vdbeMergeEngineInit(tls *libc.TLS, pTask uintptr, pMerger uintptr, eMode int32) (r int32)

//go:linkname _sqlite3RenameExprUnmap goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3RenameExprUnmap
func _sqlite3RenameExprUnmap(tls *libc.TLS, pParse uintptr, pExpr uintptr)

//go:linkname _sqlite3ExprDeleteNN goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ExprDeleteNN
func _sqlite3ExprDeleteNN(tls *libc.TLS, db unsafe.Pointer, p uintptr)

//go:linkname _analyzeAggregate goforj.dev/sqlite/internal/engine/sqlinit._analyzeAggregate
func _analyzeAggregate(tls *libc.TLS, pWalker uintptr, pExpr uintptr) (r int32)

//go:linkname _sqlite3ExprCode goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3ExprCode
func _sqlite3ExprCode(tls *libc.TLS, pParse uintptr, pExpr uintptr, target int32)

//go:linkname callback_sqlite3SelectWalkFail goforj.dev/sqlite/internal/engine/sqlpart5.callback_sqlite3SelectWalkFail
func callback_sqlite3SelectWalkFail() func(tls *libc.TLS, pWalker uintptr, NotUsed uintptr) (r int32)

//go:linkname callback_sqlite3SelectWalkNoop goforj.dev/sqlite/internal/engine/sqlpart2.callback_sqlite3SelectWalkNoop
func callback_sqlite3SelectWalkNoop() func(tls *libc.TLS, NotUsed uintptr, NotUsed2 uintptr) (r int32)

//go:linkname callback_sqlite3DbFree goforj.dev/sqlite/internal/engine/sqlpart6.callback_sqlite3DbFree
func callback_sqlite3DbFree() func(tls *libc.TLS, db uintptr, p uintptr)

//go:linkname callback_sqlite3RowSetClear goforj.dev/sqlite/internal/engine/sqlpart9.callback_sqlite3RowSetClear
func callback_sqlite3RowSetClear() func(tls *libc.TLS, pArg uintptr)

//go:linkname callbackXsqlite3_free goforj.dev/sqlite/internal/engine/sqlbase.callbackXsqlite3_free
func callbackXsqlite3_free() func(tls *libc.TLS, p uintptr)

//go:linkname callback_whereIndexedExprCleanup goforj.dev/sqlite/internal/engine/sqlpart5.callback_whereIndexedExprCleanup
func callback_whereIndexedExprCleanup() func(tls *libc.TLS, db uintptr, pObject uintptr)

const BTREE_BLOBKEY = 2

const BTREE_FILE_FORMAT = 2

const BTREE_INTKEY = 1

const BTREE_TEXT_ENCODING = 5

const COLTYPE_CUSTOM = 0

const CURSOR_VALID = 0

const DBFLAG_SchemaChange = 1

const EP_IfNullRow = 262144

const EP_Leaf = 8388608

const EP_OuterON = 1

const EXPRDUP_REDUCE = 1

const INCRINIT_NORMAL = 0

const INCRINIT_ROOT = 2

const INCRINIT_TASK = 1

const INITFLAG_AlterAdd = 3

const M10d_Yes = 0

const MEM_Int = 4

const MEM_Null = 1

const MEM_Real = 8

const NC_IdxExpr = 32

const NC_PartIdx = 2

const OE_Abort = 2

const OE_Cascade = 10

const OE_None = 0

const OE_Replace = 5

const OE_Restrict = 7

const ONEPASS_MULTI = 2

const ONEPASS_OFF = 0

const ONEPASS_SINGLE = 1

const OPFLAG_APPEND = 8

const OPFLAG_FORDELETE = 8

const OPFLAG_SEEKEQ = 2

const OPFLAG_USESEEKRESULT = 16

const OP_AddImm = 87

const OP_Affinity = 97

const OP_Blob = 78

const OP_Close = 123

const OP_Copy = 81

const OP_CreateBtree = 148

const OP_Eq = 54

const OP_Expire = 167

const OP_FilterAdd = 184

const OP_FkCounter = 159

const OP_FkIfZero = 50

const OP_Found = 28

const OP_Gosub = 10

const OP_Goto = 9

const OP_IdxInsert = 139

const OP_If = 16

const OP_IfEmpty = 36

const OP_IfPos = 60

const OP_InitCoroutine = 11

const OP_Insert = 129

const OP_Integer = 72

const OP_IsNull = 51

const OP_LoadAnalysis = 151

const OP_MustBeInt = 13

const OP_Ne = 53

const OP_NewRowid = 128

const OP_Next = 39

const OP_Noop = 188

const OP_NotExists = 30

const OP_Null = 76

const OP_Once = 15

const OP_OpenAutoindex = 117

const OP_OpenEphemeral = 119

const OP_OpenRead = 113

const OP_OpenWrite = 114

const OP_ReadCookie = 100

const OP_ReopenIdx = 102

const OP_Rewind = 35

const OP_SCopy = 82

const OP_SetCookie = 101

const OP_VBegin = 171

const OP_VOpen = 174

const OP_Vacuum = 5

const OP_Yield = 12

const P5_ConstraintFK = 4

const PARSE_MODE_NORMAL = 0

const SCHEMA_ROOT = 1

const SF_ClonedRhsIn = 32

const SF_PushDown = 16777216

const SF_View = 2097152

const SF_WinRewrite = 1048576

const SORTER_MAX_MERGE_COUNT = 16

const SQLITE_AFF_BLOB = 65

const SQLITE_AFF_NONE = 64

const SQLITE_AFF_NUMERIC = 67

const SQLITE_ALTER_TABLE = 26

const SQLITE_CORRUPT = 11

const SQLITE_CREATE_INDEX = 1

const SQLITE_CREATE_TEMP_INDEX = 3

const SQLITE_CREATE_TEMP_TRIGGER = 5

const SQLITE_CREATE_TRIGGER = 7

const SQLITE_DONE = 101

const SQLITE_ERROR = 1

const SQLITE_FUNC_LIKE = 4

const SQLITE_IDXTYPE_PRIMARYKEY = 2

const SQLITE_INDEX_CONSTRAINT_IS = 72

const SQLITE_INDEX_CONSTRAINT_ISNOT = 69

const SQLITE_INDEX_CONSTRAINT_ISNOTNULL = 70

const SQLITE_INDEX_CONSTRAINT_ISNULL = 71

const SQLITE_INDEX_CONSTRAINT_NE = 68

const SQLITE_INSERT = 18

const SQLITE_JUMPIFNULL = 16

const SQLITE_MATCH = 0

const SQLITE_MAX_FILE_FORMAT = 4

const SQLITE_MISUSE = 21

const SQLITE_NOMATCH = 1

const SQLITE_NOMEM = 7

const SQLITE_NOTFOUND = 12

const SQLITE_NOTNULL = 144

const SQLITE_NOWILDCARDMATCH = 2

const SQLITE_OK = 0

const SQLITE_QUERY_PLANNER_LIMIT = 20000

const SQLITE_QUERY_PLANNER_LIMIT_INCR = 1000

const SQLITE_SELECT = 21

const SQLITE_STMTSTATUS_AUTOINDEX = 3

const SQLITE_TOOBIG = 18

const SQLITE_UTF8 = 1

const SQLITE_VTAB_DIRECTONLY = 3

const SQLITE_WARNING = 28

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

const TF_Ephemeral = 16384

const TF_HasNotNull = 2048

const TF_Imposter = 131072

const TF_MaybeReanalyze = 256

const TF_NoVisibleRowid = 512

const TF_Readonly = 1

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

const TK_ALL = 136

const TK_AND = 44

const TK_BEFORE = 33

const TK_COLLATE = 114

const TK_DELETE = 129

const TK_DOT = 142

const TK_EQ = 54

const TK_GE = 58

const TK_GT = 55

const TK_ID = 60

const TK_IF_NULL_ROW = 179

const TK_INTEGER = 156

const TK_IS = 45

const TK_LT = 57

const TK_MATCH = 47

const TK_NOT = 19

const TK_NULL = 122

const TK_RAISE = 72

const TK_SELECT = 139

const TK_STRING = 118

const TK_TRUEFALSE = 171

const TK_UPDATE = 130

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

type TMergeEngine = struct {
	FnTree  int32
	FpTask  uintptr
	FaTree  uintptr
	FaReadr uintptr
}

type TPgno = uint32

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

type TStatTable = struct {
	Fbase Tsqlite3_vtab
	Fdb   uintptr
	FiDb  int32
}

type TSubquery = struct {
	FpSelect     uintptr
	FaddrFillSub int32
	FregReturn   int32
	FregResult   int32
}

type TSubstContext = struct {
	FpParse      uintptr
	FiTable      int32
	FiNewTable   int32
	FisOuterJoin int32
	FnSelDepth   int32
	FpEList      uintptr
	FpCList      uintptr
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

type TWhereRightJoin = struct {
	FiMatch     int32
	FregBloom   int32
	FregReturn  int32
	FaddrSubrtn int32
	FendSubrtn  int32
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

type TWindowRewrite = struct {
	FpWin       uintptr
	FpSrc       uintptr
	FpSub       uintptr
	FpTab       uintptr
	FpSubSelect uintptr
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

type Tsqlite3_vtab = struct {
	FpModule uintptr
	FnRef    int32
	FzErrMsg uintptr
}

type Tsqlite3_xauth = uintptr

type TtRowcnt = uint64

type Tu16 = uint16

type Tu32 = uint32

type Tu64 = uint64

type Tu8 = uint8

type Tva_list = uintptr

type TyDbMask = uint32

type TynVar = int16

const WHERE_AUTO_INDEX = 16384

const WHERE_BIGNULL_SORT = 524288

const WHERE_COLUMN_EQ = 1

const WHERE_COLUMN_IN = 4

const WHERE_COLUMN_NULL = 8

const WHERE_COROUTINE = 33554432

const WHERE_DISTINCTBY = 128

const WHERE_DISTINCT_NOOP = 0

const WHERE_DISTINCT_ORDERED = 2

const WHERE_DISTINCT_UNIQUE = 1

const WHERE_DISTINCT_UNORDERED = 3

const WHERE_IDX_ONLY = 64

const WHERE_INDEXED = 512

const WHERE_IN_SEEKSCAN = 1048576

const WHERE_IPK = 256

const WHERE_MULTI_OR = 8192

const WHERE_ONEROW = 4096

const WHERE_ORDERBY_LIMIT = 2048

const WHERE_PARTIALIDX = 131072

const WHERE_SKIPSCAN = 32768

const WHERE_TOP_LIMIT = 16

const WHERE_TRANSCONS = 2097152

const WHERE_UNQ_WANTED = 65536

const WHERE_VIRTUALTABLE = 1024

const WO_ALL = 16383

const WO_AUX = 64

const WO_EQ = 2

const WO_EQUIV = 2048

const WO_IN = 1

const WO_IS = 128

const WO_ISNULL = 256

const WO_ROWVAL = 8192

const WRC_Abort = 2

const WRC_Continue = 0

const WRC_Prune = 1

func Xsqlite3_malloc64(tls *libc.TLS, n Tsqlite3_uint64) (r uintptr) {
	if Xsqlite3_initialize(tls) != 0 {
		return uintptr(0)
	}
	return _sqlite3Malloc(tls, n)
}

func Xsqlite3_result_blob(tls *libc.TLS, pCtx uintptr, z uintptr, n int32, __ccgo_fp_xDel uintptr) {
	_setResultStrOrError(tls, pCtx, z, n, uint8(0), __ccgo_fp_xDel)
}

func Xsqlite3_result_int(tls *libc.TLS, pCtx uintptr, iVal int32) {
	_sqlite3VdbeMemSetInt64(tls, (*Tsqlite3_context)(unsafe.Pointer(pCtx)).FpOut, int64(iVal))
}

func Xsqlite3_strglob(tls *libc.TLS, zGlobPattern uintptr, zString uintptr) (r int32) {
	if zString == 0 {
		return libc.BoolInt32(zGlobPattern != 0)
	} else {
		if zGlobPattern == 0 {
			return int32(1)
		} else {
			return _patternCompare(tls, zGlobPattern, zString, uintptr(unsafe.Pointer(&_globInfo)), uint32('['))
		}
	}
	return r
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

func Xsqlite3_value_bytes(tls *libc.TLS, pVal uintptr) (r int32) {
	return _sqlite3ValueBytes(tls, pVal, uint8(SQLITE_UTF8))
}

func Xsqlite3_value_int(tls *libc.TLS, pVal uintptr) (r int32) {
	return int32(_sqlite3VdbeIntValue(tls, pVal))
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

func _allowedOp(tls *libc.TLS, op int32) (r int32) {
	if op > 58 {
		return 0
	}
	if op >= 54 {
		return int32(1)
	}
	return libc.BoolInt32(op == 50 || op == 51 || op == 45)
}

func _callStatGet(tls *libc.TLS, pParse uintptr, regStat int32, iParam int32, regOut int32) {
	_sqlite3VdbeAddOp2(tls, (*TParse)(unsafe.Pointer(pParse)).FpVdbe, int32(OP_Integer), iParam, regStat+1)
	_sqlite3VdbeAddFunctionCall(tls, pParse, 0, regStat, regOut, int32(2), uintptr(unsafe.Pointer(&_statGetFuncdef)), 0)
}

func _createMask(tls *libc.TLS, pMaskSet uintptr, iCursor int32) {
	var v1 int32
	var v2 uintptr
	v2 = pMaskSet + 4
	v1 = *(*int32)(unsafe.Pointer(v2))
	*(*int32)(unsafe.Pointer(v2)) = *(*int32)(unsafe.Pointer(v2)) + 1
	*(*int32)(unsafe.Pointer(pMaskSet + 8 + uintptr(v1)*4)) = iCursor
}

func _findLeftmostExprlist(tls *libc.TLS, pSel uintptr) (r uintptr) {
	for (*TSelect)(unsafe.Pointer(pSel)).FpPrior != 0 {
		pSel = (*TSelect)(unsafe.Pointer(pSel)).FpPrior
	}
	return (*TSelect)(unsafe.Pointer(pSel)).FpEList
}

func _loadAnalysis(tls *libc.TLS, pParse uintptr, iDb int32) {
	var v uintptr
	v = _sqlite3GetVdbe(tls, pParse)
	if v != 0 {
		_sqlite3VdbeAddOp1(tls, v, int32(OP_LoadAnalysis), iDb)
	}
}

func _pushDownWindowCheck(tls *libc.TLS, pParse uintptr, pSubq uintptr, pExpr uintptr) (r int32) {
	return _sqlite3ExprIsConstantOrGroupBy(tls, pParse, pExpr, (*TWindow)(unsafe.Pointer((*TSelect)(unsafe.Pointer(pSubq)).FpWin)).FpPartition)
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

func _sqlite3DeleteTableGeneric(tls *libc.TLS, db uintptr, pTable uintptr) {
	_sqlite3DeleteTable(tls, unsafe.Pointer(db), pTable)
}

func _sqlite3ExprAddCollateString(tls *libc.TLS, pParse uintptr, pExpr uintptr, zC uintptr) (r uintptr) {
	var s TToken
	_sqlite3TokenInit(tls, unsafe.Pointer(&s), zC)
	return _sqlite3ExprAddCollateToken(tls, pParse, pExpr, unsafe.Pointer(&s), 0)
}

func _sqlite3ExprCollSeqMatch(tls *libc.TLS, pParse uintptr, pE1 uintptr, pE2 uintptr) (r int32) {
	var pColl1, pColl2 uintptr
	pColl1 = _sqlite3ExprNNCollSeq(tls, pParse, pE1)
	pColl2 = _sqlite3ExprNNCollSeq(tls, pParse, pE2)
	return libc.BoolInt32(pColl1 == pColl2)
}

func _sqlite3ExprIsConstant(tls *libc.TLS, pParse uintptr, p uintptr) (r int32) {
	return _exprIsConst(tls, pParse, p, int32(1))
}

func _sqlite3ExprIsVector(tls *libc.TLS, pExpr uintptr) (r int32) {
	return libc.BoolInt32(_sqlite3ExprVectorSize(tls, pExpr) > 1)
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

func _sqlite3PagerGetData(tls *libc.TLS, pPg uintptr) (r uintptr) {
	return (*TDbPage)(unsafe.Pointer(pPg)).FpData
}

func _sqlite3PagerUnref(tls *libc.TLS, pPg uintptr) {
	if pPg != 0 {
		_sqlite3PagerUnrefNotNull(tls, pPg)
	}
}

func _sqlite3Stat4ValueFromExpr(tls *libc.TLS, pParse uintptr, pExpr uintptr, affinity Tu8, ppVal unsafe.Pointer) (r int32) {
	return _stat4ValueFromExpr(tls, pParse, pExpr, affinity, nil, ppVal)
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

func _sqlite3VdbeDb(tls *libc.TLS, v uintptr) (r uintptr) {
	return (*TVdbe)(unsafe.Pointer(v)).Fdb
}

func _sqlite3VdbeGoto(tls *libc.TLS, p uintptr, iDest int32) (r int32) {
	return _sqlite3VdbeAddOp3(tls, p, int32(OP_Goto), 0, iDest, 0)
}

func _sqlite3VdbeJumpHere(tls *libc.TLS, p uintptr, addr int32) {
	_sqlite3VdbeChangeP2(tls, p, addr, (*TVdbe)(unsafe.Pointer(p)).FnOp)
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

func _sqlite3WalkerDepthDecrease(tls *libc.TLS, pWalker uintptr, pSelect uintptr) {
	_ = pSelect
	(*TWalker)(unsafe.Pointer(pWalker)).FwalkerDepth = (*TWalker)(unsafe.Pointer(pWalker)).FwalkerDepth - 1
}

func _sqlite3WalkerDepthIncrease(tls *libc.TLS, pWalker uintptr, pSelect uintptr) (r int32) {
	_ = pSelect
	(*TWalker)(unsafe.Pointer(pWalker)).FwalkerDepth = (*TWalker)(unsafe.Pointer(pWalker)).FwalkerDepth + 1
	return WRC_Continue
}

func _sqlite3WhereExprAnalyze(tls *libc.TLS, pTabList uintptr, pWC uintptr) {
	var i int32
	i = (*TWhereClause)(unsafe.Pointer(pWC)).FnTerm - 1
	for {
		if !(i >= 0) {
			break
		}
		_exprAnalyze(tls, pTabList, pWC, i)
		goto _1
	_1:
		;
		i = i - 1
	}
}

func _sqlite3WhereExprUsage(tls *libc.TLS, pMaskSet uintptr, p uintptr) (r TBitmask) {
	var v1 uint64
	if p != 0 {
		v1 = _sqlite3WhereExprUsageNN(tls, pMaskSet, p)
	} else {
		v1 = uint64(0)
	}
	return v1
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

func _analyzeTable(tls *libc.TLS, pParse uintptr, pTab uintptr, pOnlyIdx uintptr) {
	var iDb, iStatCur int32
	iDb = _sqlite3SchemaToIndex(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, (*TTable)(unsafe.Pointer(pTab)).FpSchema)
	_sqlite3BeginWriteOperation(tls, pParse, 0, iDb)
	iStatCur = (*TParse)(unsafe.Pointer(pParse)).FnTab
	*(*int32)(unsafe.Pointer(pParse + 56)) += int32(3)
	if pOnlyIdx != 0 {
		_openStatTable(tls, pParse, iDb, iStatCur, (*TIndex)(unsafe.Pointer(pOnlyIdx)).FzName, __ccgo_ts+13479)
	} else {
		_openStatTable(tls, pParse, iDb, iStatCur, (*TTable)(unsafe.Pointer(pTab)).FzName, __ccgo_ts+13483)
	}
	_analyzeOneTable(tls, pParse, pTab, pOnlyIdx, iStatCur, (*TParse)(unsafe.Pointer(pParse)).FnMem+1, (*TParse)(unsafe.Pointer(pParse)).FnTab)
	_loadAnalysis(tls, pParse, iDb)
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
				Xsqlite3_log(tls, int32(284), __ccgo_ts+24521, libc.VaList(bp+8, (*TTable)(unsafe.Pointer(pTable)).FzName, (*(*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer(pTable)).FaCol + uintptr(iCol)*16))).FzCnName))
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
	(*TIndex)(unsafe.Pointer(pIdx)).FzName = __ccgo_ts + 24547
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

func _disallowAggregatesInOrderByCb(tls *libc.TLS, pWalker uintptr, pExpr uintptr) (r int32) {
	if int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 169 && (*TExpr)(unsafe.Pointer(pExpr)).FpAggInfo == 0 {
		bp := tls.Alloc(16)
		defer tls.Free(16)
		_sqlite3ErrorMsg(tls, unsafe.Pointer((*TWalker)(unsafe.Pointer(pWalker)).FpParse), __ccgo_ts+24966, libc.VaList(bp+8, *(*uintptr)(unsafe.Pointer(pExpr + 8))))
	}
	return WRC_Continue
}

func _exprAnalyze(tls *libc.TLS, pSrc uintptr, pWC uintptr, idxTerm int32) {
	tls.Alloc(16)
	defer tls.Free(16)
	var aiCurCol [2]int32
	var c, v13 int8
	var db, pAlt, pC, pDup, pExpr, pLeft, pLeft1, pLeft2, pLeft3, pLeft4, pList, pMaskSet, pNew, pNew1, pNewExpr, pNewExpr1, pNewExpr11, pNewExpr2, pNewExpr21, pNewTerm, pNewTerm1, pParse, pRight, pRight1, pRight2, pStr1, pStr2, pTerm, pWInfo, t, zCollSeqName, v1 uintptr
	var eExtraOp, opMask, wtFlags Tu16
	var eOp2 uint8
	var extraRight, prereqAll, prereqColumn, prereqExpr, prereqLeft, x TBitmask
	var i, i1, i2, i3, idxNew, idxNew1, idxNew11, idxNew2, idxNew21, idxNew3, idxNew4, idxNew5, isComplete, nLeft, noCase, op, res, v2 int32
	var v16 bool
	pWInfo = (*TWhereClause)(unsafe.Pointer(pWC)).FpWInfo
	extraRight = uint64(0)
	pStr1 = uintptr(0)
	isComplete = 0
	noCase = 0
	pParse = (*TWhereInfo)(unsafe.Pointer(pWInfo)).FpParse
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	eOp2 = uint8(0)
	if (*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed != 0 {
		return
	}
	pTerm = (*TWhereClause)(unsafe.Pointer(pWC)).Fa + uintptr(idxTerm)*56
	pMaskSet = pWInfo + 592
	pExpr = (*TWhereTerm)(unsafe.Pointer(pTerm)).FpExpr
	goto exprAnalyze_restart
exprAnalyze_restart:
	;
	(*TWhereMaskSet)(unsafe.Pointer(pMaskSet)).FbVarSelect = 0
	prereqLeft = _sqlite3WhereExprUsage(tls, pMaskSet, (*TExpr)(unsafe.Pointer(pExpr)).FpLeft)
	op = int32((*TExpr)(unsafe.Pointer(pExpr)).Fop)
	if op == 50 {
		if _sqlite3ExprCheckIN(tls, pParse, pExpr) != 0 {
			return
		}
		if (*TExpr)(unsafe.Pointer(pExpr)).Fflags&4096 != 0 {
			(*TWhereTerm)(unsafe.Pointer(pTerm)).FprereqRight = _exprSelectUsage(tls, pMaskSet, *(*uintptr)(unsafe.Pointer(pExpr + 32)))
		} else {
			(*TWhereTerm)(unsafe.Pointer(pTerm)).FprereqRight = _sqlite3WhereExprListUsage(tls, pMaskSet, *(*uintptr)(unsafe.Pointer(pExpr + 32)))
		}
		prereqAll = prereqLeft | (*TWhereTerm)(unsafe.Pointer(pTerm)).FprereqRight
	} else {
		(*TWhereTerm)(unsafe.Pointer(pTerm)).FprereqRight = _sqlite3WhereExprUsage(tls, pMaskSet, (*TExpr)(unsafe.Pointer(pExpr)).FpRight)
		if (*TExpr)(unsafe.Pointer(pExpr)).FpLeft == 0 || (*TExpr)(unsafe.Pointer(pExpr)).Fflags&uint32(266240) != 0 || *(*uintptr)(unsafe.Pointer(pExpr + 32)) != 0 {
			prereqAll = _sqlite3WhereExprUsageNN(tls, pMaskSet, pExpr)
		} else {
			prereqAll = prereqLeft | (*TWhereTerm)(unsafe.Pointer(pTerm)).FprereqRight
		}
	}
	if (*TWhereMaskSet)(unsafe.Pointer(pMaskSet)).FbVarSelect != 0 {
		v1 = pTerm + 18
		*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) | int32(4096))
	}
	if (*TExpr)(unsafe.Pointer(pExpr)).Fflags&uint32(3) != 0 {
		x = _sqlite3WhereGetMask(tls, pMaskSet, *(*int32)(unsafe.Pointer(pExpr + 52)))
		if (*TExpr)(unsafe.Pointer(pExpr)).Fflags&uint32(1) != 0 {
			prereqAll = prereqAll | x
			extraRight = x - 1
		} else {
			if prereqAll>>int32(1) >= x {
				*(*Tu32)(unsafe.Pointer(pExpr + 4)) &= uint32(4294967293)
			}
		}
	}
	(*TWhereTerm)(unsafe.Pointer(pTerm)).FprereqAll = prereqAll
	(*TWhereTerm)(unsafe.Pointer(pTerm)).FleftCursor = -int32(1)
	(*TWhereTerm)(unsafe.Pointer(pTerm)).FiParent = -int32(1)
	(*TWhereTerm)(unsafe.Pointer(pTerm)).FeOperator = uint16(0)
	if _allowedOp(tls, op) != 0 {
		pLeft = _sqlite3ExprSkipCollate(tls, (*TExpr)(unsafe.Pointer(pExpr)).FpLeft)
		pRight = _sqlite3ExprSkipCollate(tls, (*TExpr)(unsafe.Pointer(pExpr)).FpRight)
		if (*TWhereTerm)(unsafe.Pointer(pTerm)).FprereqRight&prereqLeft == 0 {
			v2 = int32(WO_ALL)
		} else {
			v2 = int32(WO_EQUIV)
		}
		opMask = uint16(v2)
		if (*(*struct {
			FleftColumn int32
			FiField     int32
		})(unsafe.Pointer(pTerm + 32))).FiField > 0 {
			pLeft = (*(*TExprList_item)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pLeft + 32)) + 8 + uintptr((*(*struct {
				FleftColumn int32
				FiField     int32
			})(unsafe.Pointer(pTerm + 32))).FiField-1)*32))).FpExpr
		}
		if _exprMightBeIndexed(tls, pSrc, unsafe.Pointer(&aiCurCol), pLeft, op) != 0 {
			(*TWhereTerm)(unsafe.Pointer(pTerm)).FleftCursor = aiCurCol[0]
			(*(*struct {
				FleftColumn int32
				FiField     int32
			})(unsafe.Pointer(pTerm + 32))).FleftColumn = aiCurCol[int32(1)]
			(*TWhereTerm)(unsafe.Pointer(pTerm)).FeOperator = uint16(int32(_operatorMask(tls, op)) & int32(opMask))
		}
		if op == 45 {
			v1 = pTerm + 18
			*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) | int32(2048))
		}
		if pRight != 0 && _exprMightBeIndexed(tls, pSrc, unsafe.Pointer(&aiCurCol), pRight, op) != 0 && !((*TExpr)(unsafe.Pointer(pRight)).Fflags&uint32(32) != uint32(0)) {
			eExtraOp = uint16(0)
			if (*TWhereTerm)(unsafe.Pointer(pTerm)).FleftCursor >= 0 {
				pDup = _sqlite3ExprDup(tls, db, pExpr, 0)
				if (*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed != 0 {
					_sqlite3ExprDelete(tls, unsafe.Pointer(db), pDup)
					return
				}
				idxNew = _whereClauseInsert(tls, pWC, pDup, uint16(3))
				if idxNew == 0 {
					return
				}
				pNew = (*TWhereClause)(unsafe.Pointer(pWC)).Fa + uintptr(idxNew)*56
				_markTermAsChild(tls, pWC, idxNew, idxTerm)
				if op == 45 {
					v1 = pNew + 18
					*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) | int32(2048))
				}
				pTerm = (*TWhereClause)(unsafe.Pointer(pWC)).Fa + uintptr(idxTerm)*56
				v1 = pTerm + 18
				*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) | int32(8))
				if _termIsEquivalence(tls, pParse, pDup, (*TWhereInfo)(unsafe.Pointer(pWInfo)).FpTabList) != 0 {
					v1 = pTerm + 20
					*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) | int32(2048))
					eExtraOp = uint16(WO_EQUIV)
				}
			} else {
				pDup = pExpr
				pNew = pTerm
			}
			v1 = pNew + 18
			*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) | int32(_exprCommute(tls, pParse, pDup)))
			(*TWhereTerm)(unsafe.Pointer(pNew)).FleftCursor = aiCurCol[0]
			(*(*struct {
				FleftColumn int32
				FiField     int32
			})(unsafe.Pointer(pNew + 32))).FleftColumn = aiCurCol[int32(1)]
			(*TWhereTerm)(unsafe.Pointer(pNew)).FprereqRight = prereqLeft | extraRight
			(*TWhereTerm)(unsafe.Pointer(pNew)).FprereqAll = prereqAll
			(*TWhereTerm)(unsafe.Pointer(pNew)).FeOperator = uint16((int32(_operatorMask(tls, int32((*TExpr)(unsafe.Pointer(pDup)).Fop))) + int32(eExtraOp)) & int32(opMask))
		} else {
			if op == 51 && !((*TExpr)(unsafe.Pointer(pExpr)).Fflags&uint32(1) != uint32(0)) && 0 == _sqlite3ExprCanBeNull(tls, pLeft) {
				(*TExpr)(unsafe.Pointer(pExpr)).Fop = uint8(TK_TRUEFALSE)
				*(*uintptr)(unsafe.Pointer(pExpr + 8)) = __ccgo_ts + 8577
				*(*Tu32)(unsafe.Pointer(pExpr + 4)) |= uint32(536870912)
				(*TWhereTerm)(unsafe.Pointer(pTerm)).FprereqAll = uint64(0)
				(*TWhereTerm)(unsafe.Pointer(pTerm)).FeOperator = uint16(0)
			}
		}
	} else {
		if int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 49 && int32((*TWhereClause)(unsafe.Pointer(pWC)).Fop) == 44 {
			pList = *(*uintptr)(unsafe.Pointer(pExpr + 32))
			i = 0
			for {
				if !(i < 2) {
					break
				}
				pNewExpr = _sqlite3PExpr(tls, pParse, int32(_ops[i]), _sqlite3ExprDup(tls, db, (*TExpr)(unsafe.Pointer(pExpr)).FpLeft, 0), _sqlite3ExprDup(tls, db, (*(*TExprList_item)(unsafe.Pointer(pList + 8 + uintptr(i)*32))).FpExpr, 0))
				_transferJoinMarkings(tls, pNewExpr, pExpr)
				idxNew1 = _whereClauseInsert(tls, pWC, pNewExpr, uint16(3))
				_exprAnalyze(tls, pSrc, pWC, idxNew1)
				pTerm = (*TWhereClause)(unsafe.Pointer(pWC)).Fa + uintptr(idxTerm)*56
				_markTermAsChild(tls, pWC, idxNew1, idxTerm)
				goto _8
			_8:
				;
				i = i + 1
			}
		} else {
			if int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 43 && !((*TExpr)(unsafe.Pointer(pExpr)).Fflags&uint32(512) != uint32(0)) {
				pAlt = _sqlite3ExprSimplifiedAndOr(tls, pExpr)
				if pAlt != pExpr {
					v1 = _sqlite3ExprSkipCollateAndLikely(tls, pAlt)
					pExpr = v1
					(*TWhereTerm)(unsafe.Pointer(pTerm)).FpExpr = v1
					goto exprAnalyze_restart
				}
				_exprAnalyzeOrTerm(tls, pSrc, pWC, idxTerm)
				pTerm = (*TWhereClause)(unsafe.Pointer(pWC)).Fa + uintptr(idxTerm)*56
			} else {
				if int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 52 {
					if int32((*TExpr)(unsafe.Pointer((*TExpr)(unsafe.Pointer(pExpr)).FpLeft)).Fop) == 168 && int32((*TExpr)(unsafe.Pointer((*TExpr)(unsafe.Pointer(pExpr)).FpLeft)).FiColumn) >= 0 && !((*TExpr)(unsafe.Pointer(pExpr)).Fflags&uint32(1) != uint32(0)) {
						pLeft1 = (*TExpr)(unsafe.Pointer(pExpr)).FpLeft
						pNewExpr1 = _sqlite3PExpr(tls, pParse, int32(TK_GT), _sqlite3ExprDup(tls, db, pLeft1, 0), _sqlite3ExprAlloc(tls, db, int32(TK_NULL), nil, 0))
						idxNew2 = _whereClauseInsert(tls, pWC, pNewExpr1, uint16(131))
						if idxNew2 != 0 {
							pNewTerm = (*TWhereClause)(unsafe.Pointer(pWC)).Fa + uintptr(idxNew2)*56
							(*TWhereTerm)(unsafe.Pointer(pNewTerm)).FprereqRight = uint64(0)
							(*TWhereTerm)(unsafe.Pointer(pNewTerm)).FleftCursor = (*TExpr)(unsafe.Pointer(pLeft1)).FiTable
							(*(*struct {
								FleftColumn int32
								FiField     int32
							})(unsafe.Pointer(pNewTerm + 32))).FleftColumn = int32((*TExpr)(unsafe.Pointer(pLeft1)).FiColumn)
							(*TWhereTerm)(unsafe.Pointer(pNewTerm)).FeOperator = uint16(4)
							_markTermAsChild(tls, pWC, idxNew2, idxTerm)
							pTerm = (*TWhereClause)(unsafe.Pointer(pWC)).Fa + uintptr(idxTerm)*56
							v1 = pTerm + 18
							*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) | int32(8))
							(*TWhereTerm)(unsafe.Pointer(pNewTerm)).FprereqAll = (*TWhereTerm)(unsafe.Pointer(pTerm)).FprereqAll
						}
					}
				} else {
					if int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 172 && int32((*TWhereClause)(unsafe.Pointer(pWC)).Fop) == 44 && _isLikeOrGlob(tls, pParse, pExpr, unsafe.Pointer(&pStr1), unsafe.Pointer(&isComplete), unsafe.Pointer(&noCase)) != 0 {
						wtFlags = uint16(259)
						pLeft2 = (*(*TExprList_item)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pExpr + 32)) + 8 + 1*32))).FpExpr
						pStr2 = _sqlite3ExprDup(tls, db, pStr1, 0)
						if noCase != 0 && !((*Tsqlite3)(unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb)).FmallocFailed != 0) {
							v1 = pTerm + 18
							*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) | int32(1024))
							i1 = 0
							for {
								v13 = *(*int8)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pStr1 + 8)) + uintptr(i1)))
								c = v13
								if !(int32(v13) != 0) {
									break
								}
								*(*int8)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pStr1 + 8)) + uintptr(i1))) = int8(int32(c) & ^(int32(_sqlite3CtypeMap[uint8(c)]) & int32(32)))
								*(*int8)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pStr2 + 8)) + uintptr(i1))) = int8(_sqlite3UpperToLower[uint8(c)])
								goto _12
							_12:
								;
								i1 = i1 + 1
							}
						}
						if !((*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed != 0) {
							pC = *(*uintptr)(unsafe.Pointer(pStr2 + 8)) + uintptr(_sqlite3Strlen30(tls, *(*uintptr)(unsafe.Pointer(pStr2 + 8)))-1)
							if noCase != 0 {
								if int32(*(*Tu8)(unsafe.Pointer(pC))) == int32(64) {
									isComplete = 0
								}
								*(*Tu8)(unsafe.Pointer(pC)) = _sqlite3UpperToLower[*(*Tu8)(unsafe.Pointer(pC))]
							}
							for int32(*(*Tu8)(unsafe.Pointer(pC))) == 191 && pC > *(*uintptr)(unsafe.Pointer(pStr2 + 8)) {
								*(*Tu8)(unsafe.Pointer(pC)) = uint8(0x80)
								pC = pC - 1
							}
							*(*Tu8)(unsafe.Pointer(pC)) = *(*Tu8)(unsafe.Pointer(pC)) + 1
						}
						if noCase != 0 {
							v1 = __ccgo_ts + 24478
						} else {
							v1 = uintptr(unsafe.Pointer(&_sqlite3StrBINARY))
						}
						zCollSeqName = v1
						pNewExpr11 = _sqlite3ExprDup(tls, db, pLeft2, 0)
						pNewExpr11 = _sqlite3PExpr(tls, pParse, int32(TK_GE), _sqlite3ExprAddCollateString(tls, pParse, pNewExpr11, zCollSeqName), pStr1)
						_transferJoinMarkings(tls, pNewExpr11, pExpr)
						idxNew11 = _whereClauseInsert(tls, pWC, pNewExpr11, wtFlags)
						pNewExpr21 = _sqlite3ExprDup(tls, db, pLeft2, 0)
						pNewExpr21 = _sqlite3PExpr(tls, pParse, int32(TK_LT), _sqlite3ExprAddCollateString(tls, pParse, pNewExpr21, zCollSeqName), pStr2)
						_transferJoinMarkings(tls, pNewExpr21, pExpr)
						idxNew21 = _whereClauseInsert(tls, pWC, pNewExpr21, wtFlags)
						_exprAnalyze(tls, pSrc, pWC, idxNew11)
						_exprAnalyze(tls, pSrc, pWC, idxNew21)
						pTerm = (*TWhereClause)(unsafe.Pointer(pWC)).Fa + uintptr(idxTerm)*56
						if isComplete != 0 {
							_markTermAsChild(tls, pWC, idxNew11, idxTerm)
							_markTermAsChild(tls, pWC, idxNew21, idxTerm)
						}
					}
				}
			}
		}
	}
	if v16 = int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 54 || int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 45; v16 {
		v2 = _sqlite3ExprVectorSize(tls, (*TExpr)(unsafe.Pointer(pExpr)).FpLeft)
		nLeft = v2
	}
	if v16 && v2 > 1 && _sqlite3ExprVectorSize(tls, (*TExpr)(unsafe.Pointer(pExpr)).FpRight) == nLeft && ((*TExpr)(unsafe.Pointer((*TExpr)(unsafe.Pointer(pExpr)).FpLeft)).Fflags&4096 == 0 || (*TExpr)(unsafe.Pointer((*TExpr)(unsafe.Pointer(pExpr)).FpRight)).Fflags&4096 == 0) && int32((*TWhereClause)(unsafe.Pointer(pWC)).Fop) == 44 {
		i2 = 0
		for {
			if !(i2 < nLeft) {
				break
			}
			pLeft3 = _sqlite3ExprForVectorField(tls, pParse, (*TExpr)(unsafe.Pointer(pExpr)).FpLeft, i2, nLeft)
			pRight1 = _sqlite3ExprForVectorField(tls, pParse, (*TExpr)(unsafe.Pointer(pExpr)).FpRight, i2, nLeft)
			pNew1 = _sqlite3PExpr(tls, pParse, int32((*TExpr)(unsafe.Pointer(pExpr)).Fop), pLeft3, pRight1)
			_transferJoinMarkings(tls, pNew1, pExpr)
			idxNew3 = _whereClauseInsert(tls, pWC, pNew1, uint16(32769))
			_exprAnalyze(tls, pSrc, pWC, idxNew3)
			goto _17
		_17:
			;
			i2 = i2 + 1
		}
		pTerm = (*TWhereClause)(unsafe.Pointer(pWC)).Fa + uintptr(idxTerm)*56
		v1 = pTerm + 18
		*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) | int32(6))
		(*TWhereTerm)(unsafe.Pointer(pTerm)).FeOperator = uint16(WO_ROWVAL)
	} else {
		if int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 50 && (*(*struct {
			FleftColumn int32
			FiField     int32
		})(unsafe.Pointer(pTerm + 32))).FiField == 0 && int32((*TExpr)(unsafe.Pointer((*TExpr)(unsafe.Pointer(pExpr)).FpLeft)).Fop) == 177 && (*TExpr)(unsafe.Pointer(pExpr)).Fflags&4096 != 0 && ((*TSelect)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pExpr + 32)))).FpPrior == 0 || (*TSelect)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pExpr + 32)))).FselFlags&512 != 0) && (*TSelect)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pExpr + 32)))).FpWin == 0 && (*TSelect)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pExpr + 32)))).FselFlags&4096 == 0 && int32((*TWhereClause)(unsafe.Pointer(pWC)).Fop) == 44 && int64((*TExprList)(unsafe.Pointer((*TSelect)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pExpr + 32)))).FpEList)).FnExpr) <= int64(255) {
			i3 = 0
			for {
				if !(i3 < _sqlite3ExprVectorSize(tls, (*TExpr)(unsafe.Pointer(pExpr)).FpLeft)) {
					break
				}
				idxNew4 = _whereClauseInsert(tls, pWC, pExpr, uint16(32770))
				*(*int32)(unsafe.Pointer((*TWhereClause)(unsafe.Pointer(pWC)).Fa + uintptr(idxNew4)*56 + 32 + 4)) = i3 + 1
				_exprAnalyze(tls, pSrc, pWC, idxNew4)
				_markTermAsChild(tls, pWC, idxNew4, idxTerm)
				goto _19
			_19:
				;
				i3 = i3 + 1
			}
		} else {
			if int32((*TWhereClause)(unsafe.Pointer(pWC)).Fop) == 44 {
				pRight2 = uintptr(0)
				pLeft4 = uintptr(0)
				res = _isAuxiliaryVtabOperator(tls, db, pExpr, unsafe.Pointer(&eOp2), unsafe.Pointer(&pLeft4), unsafe.Pointer(&pRight2))
				for {
					v2 = res
					res = res - 1
					if !(v2 > 0) {
						break
					}
					prereqExpr = _sqlite3WhereExprUsage(tls, pMaskSet, pRight2)
					prereqColumn = _sqlite3WhereExprUsage(tls, pMaskSet, pLeft4)
					if prereqExpr&prereqColumn == 0 {
						pNewExpr2 = _sqlite3PExpr(tls, pParse, int32(TK_MATCH), uintptr(0), _sqlite3ExprDup(tls, db, pRight2, 0))
						if (*TExpr)(unsafe.Pointer(pExpr)).Fflags&uint32(1) != 0 && pNewExpr2 != 0 {
							*(*Tu32)(unsafe.Pointer(pNewExpr2 + 4)) |= uint32(1)
							*(*int32)(unsafe.Pointer(pNewExpr2 + 52)) = *(*int32)(unsafe.Pointer(pExpr + 52))
						}
						idxNew5 = _whereClauseInsert(tls, pWC, pNewExpr2, uint16(3))
						pNewTerm1 = (*TWhereClause)(unsafe.Pointer(pWC)).Fa + uintptr(idxNew5)*56
						(*TWhereTerm)(unsafe.Pointer(pNewTerm1)).FprereqRight = prereqExpr | extraRight
						(*TWhereTerm)(unsafe.Pointer(pNewTerm1)).FleftCursor = (*TExpr)(unsafe.Pointer(pLeft4)).FiTable
						(*(*struct {
							FleftColumn int32
							FiField     int32
						})(unsafe.Pointer(pNewTerm1 + 32))).FleftColumn = int32((*TExpr)(unsafe.Pointer(pLeft4)).FiColumn)
						(*TWhereTerm)(unsafe.Pointer(pNewTerm1)).FeOperator = uint16(WO_AUX)
						(*TWhereTerm)(unsafe.Pointer(pNewTerm1)).FeMatchOp = eOp2
						_markTermAsChild(tls, pWC, idxNew5, idxTerm)
						pTerm = (*TWhereClause)(unsafe.Pointer(pWC)).Fa + uintptr(idxTerm)*56
						v1 = pTerm + 18
						*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) | int32(8))
						(*TWhereTerm)(unsafe.Pointer(pNewTerm1)).FprereqAll = (*TWhereTerm)(unsafe.Pointer(pTerm)).FprereqAll
					}
					t = pLeft4
					pLeft4 = pRight2
					pRight2 = t
				}
			}
		}
	}
	pTerm = (*TWhereClause)(unsafe.Pointer(pWC)).Fa + uintptr(idxTerm)*56
	*(*TBitmask)(unsafe.Pointer(pTerm + 40)) |= extraRight
}

func _exprIsDeterministic(tls *libc.TLS, p uintptr) (r int32) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var _ TWalker
	*(*[48]byte)(unsafe.Pointer(bp)) = [48]byte{}
	(*(*TWalker)(unsafe.Pointer(bp))).FeCode = uint16(1)
	(*(*TWalker)(unsafe.Pointer(bp))).FxExprCallback = __ccgo_fp(_exprNodeIsDeterministic)
	(*(*TWalker)(unsafe.Pointer(bp))).FxSelectCallback = __ccgo_fp(callback_sqlite3SelectWalkFail())
	_sqlite3WalkExpr(tls, bp, p)
	return int32((*(*TWalker)(unsafe.Pointer(bp))).FeCode)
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
			tOld = TToken{Fz: __ccgo_ts + 7221, Fn: uint32(3)}
			tNew = TToken{Fz: __ccgo_ts + 7217, Fn: uint32(3)}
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
			pRaise = _sqlite3Expr(tls, db, int32(TK_STRING), __ccgo_ts+5798)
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

func _flattenSubquery(tls *libc.TLS, pParse uintptr, p uintptr, iFrom int32, isAgg int32) (r int32) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var aCsrMap, db, pItem, pItemTab, pLimit, pNew, pOrderBy, pOrderBy1, pParent, pPrior, pSrc, pSub, pSub1, pSubSrc, pSubitem, pTabToDel, pToplevel, pWhere, zSavedAuthContext, v5 uintptr
	var i, iNewParent, iParent, ii, isOuterJoin, nSubSrc, v4 int32
	var jointype Tu8
	var x TSubstContext
	var _ TWalker
	zSavedAuthContext = (*TParse)(unsafe.Pointer(pParse)).FzAuthContext
	iNewParent = -int32(1)
	isOuterJoin = 0
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	aCsrMap = uintptr(0)
	if (*Tsqlite3)(unsafe.Pointer(db)).FdbOptFlags&uint32(1) != 0 {
		return 0
	}
	pSrc = (*TSelect)(unsafe.Pointer(p)).FpSrc
	pSubitem = pSrc + 8 + uintptr(iFrom)*80
	iParent = (*TSrcItem)(unsafe.Pointer(pSubitem)).FiCursor
	pSub = (*TSubquery)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pSubitem + 72)))).FpSelect
	if (*TSelect)(unsafe.Pointer(p)).FpWin != 0 || (*TSelect)(unsafe.Pointer(pSub)).FpWin != 0 {
		return 0
	}
	pSubSrc = (*TSelect)(unsafe.Pointer(pSub)).FpSrc
	if (*TSelect)(unsafe.Pointer(pSub)).FpLimit != 0 && (*TSelect)(unsafe.Pointer(p)).FpLimit != 0 {
		return 0
	}
	if (*TSelect)(unsafe.Pointer(pSub)).FpLimit != 0 && (*TExpr)(unsafe.Pointer((*TSelect)(unsafe.Pointer(pSub)).FpLimit)).FpRight != 0 {
		return 0
	}
	if (*TSelect)(unsafe.Pointer(p)).FselFlags&256 != 0 && (*TSelect)(unsafe.Pointer(pSub)).FpLimit != 0 {
		return 0
	}
	if (*TSrcList)(unsafe.Pointer(pSubSrc)).FnSrc == 0 {
		return 0
	}
	if (*TSelect)(unsafe.Pointer(pSub)).FselFlags&1 != 0 {
		return 0
	}
	if (*TSelect)(unsafe.Pointer(pSub)).FpLimit != 0 && ((*TSrcList)(unsafe.Pointer(pSrc)).FnSrc > 1 || isAgg != 0) {
		return 0
	}
	if (*TSelect)(unsafe.Pointer(p)).FpOrderBy != 0 && (*TSelect)(unsafe.Pointer(pSub)).FpOrderBy != 0 {
		return 0
	}
	if isAgg != 0 && (*TSelect)(unsafe.Pointer(pSub)).FpOrderBy != 0 {
		return 0
	}
	if (*TSelect)(unsafe.Pointer(pSub)).FpLimit != 0 && (*TSelect)(unsafe.Pointer(p)).FpWhere != 0 {
		return 0
	}
	if (*TSelect)(unsafe.Pointer(pSub)).FpLimit != 0 && (*TSelect)(unsafe.Pointer(p)).FselFlags&1 != 0 {
		return 0
	}
	if (*TSelect)(unsafe.Pointer(pSub)).FselFlags&uint32(8192) != 0 {
		return 0
	}
	if int32((*TSrcItem)(unsafe.Pointer(pSubitem)).Ffg.Fjointype)&int32(96) != 0 {
		if (*TSrcList)(unsafe.Pointer(pSubSrc)).FnSrc > 1 || (*TSelect)(unsafe.Pointer(p)).FselFlags&1 != 0 || int32((*TSrcItem)(unsafe.Pointer(pSubitem)).Ffg.Fjointype)&16 != 0 {
			return 0
		}
		isOuterJoin = int32(1)
	}
	if iFrom > 0 && int32((*(*TSrcItem)(unsafe.Pointer(pSubSrc + 8))).Ffg.Fjointype)&64 != 0 {
		return 0
	}
	if (*TSelect)(unsafe.Pointer(pSub)).FpPrior != 0 {
		if (*TSelect)(unsafe.Pointer(pSub)).FpOrderBy != 0 {
			return 0
		}
		if isAgg != 0 || (*TSelect)(unsafe.Pointer(p)).FselFlags&1 != 0 || isOuterJoin > 0 {
			return 0
		}
		pSub1 = pSub
		for {
			if !(pSub1 != 0) {
				break
			}
			if (*TSelect)(unsafe.Pointer(pSub1)).FselFlags&uint32(9) != 0 || (*TSelect)(unsafe.Pointer(pSub1)).FpPrior != 0 && int32((*TSelect)(unsafe.Pointer(pSub1)).Fop) != 136 || (*TSrcList)(unsafe.Pointer((*TSelect)(unsafe.Pointer(pSub1)).FpSrc)).FnSrc < 1 || (*TSelect)(unsafe.Pointer(pSub1)).FpWin != 0 {
				return 0
			}
			if iFrom > 0 && int32((*(*TSrcItem)(unsafe.Pointer((*TSelect)(unsafe.Pointer(pSub1)).FpSrc + 8))).Ffg.Fjointype)&64 != 0 {
				return 0
			}
			goto _1
		_1:
			;
			pSub1 = (*TSelect)(unsafe.Pointer(pSub1)).FpPrior
		}
		if (*TSelect)(unsafe.Pointer(p)).FpOrderBy != 0 {
			ii = 0
			for {
				if !(ii < (*TExprList)(unsafe.Pointer((*TSelect)(unsafe.Pointer(p)).FpOrderBy)).FnExpr) {
					break
				}
				if int32(*(*Tu16)(unsafe.Pointer((*TSelect)(unsafe.Pointer(p)).FpOrderBy + 8 + uintptr(ii)*32 + 24))) == 0 {
					return 0
				}
				goto _2
			_2:
				;
				ii = ii + 1
			}
		}
		if (*TSelect)(unsafe.Pointer(p)).FselFlags&8192 != 0 {
			return 0
		}
		if _compoundHasDifferentAffinities(tls, pSub) != 0 {
			return 0
		}
		if (*TSrcList)(unsafe.Pointer(pSrc)).FnSrc > 1 {
			if (*TParse)(unsafe.Pointer(pParse)).FnSelect > 500 {
				return 0
			}
			if (*Tsqlite3)(unsafe.Pointer(db)).FdbOptFlags&uint32(8388608) != 0 {
				return 0
			}
			aCsrMap = _sqlite3DbMallocZero(tls, db, uint64(int64((*TParse)(unsafe.Pointer(pParse)).FnTab)+int64(1))*4)
			if aCsrMap != 0 {
				*(*int32)(unsafe.Pointer(aCsrMap)) = (*TParse)(unsafe.Pointer(pParse)).FnTab
			}
		}
	}
	(*TParse)(unsafe.Pointer(pParse)).FzAuthContext = (*TSrcItem)(unsafe.Pointer(pSubitem)).FzName
	_sqlite3AuthCheck(tls, pParse, int32(SQLITE_SELECT), uintptr(0), uintptr(0), uintptr(0))
	(*TParse)(unsafe.Pointer(pParse)).FzAuthContext = zSavedAuthContext
	if int32(*(*uint32)(unsafe.Pointer(pSubitem + 24 + 4))&0x4>>2) != 0 {
		pSub1 = _sqlite3SubqueryDetach(tls, db, pSubitem)
	} else {
		pSub1 = uintptr(0)
	}
	_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), (*TSrcItem)(unsafe.Pointer(pSubitem)).FzName)
	_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), (*TSrcItem)(unsafe.Pointer(pSubitem)).FzAlias)
	(*TSrcItem)(unsafe.Pointer(pSubitem)).FzName = uintptr(0)
	(*TSrcItem)(unsafe.Pointer(pSubitem)).FzAlias = uintptr(0)
	pSub = (*TSelect)(unsafe.Pointer(pSub)).FpPrior
	for {
		if !(pSub != 0) {
			break
		}
		pOrderBy = (*TSelect)(unsafe.Pointer(p)).FpOrderBy
		pLimit = (*TSelect)(unsafe.Pointer(p)).FpLimit
		pPrior = (*TSelect)(unsafe.Pointer(p)).FpPrior
		pItemTab = (*TSrcItem)(unsafe.Pointer(pSubitem)).FpSTab
		(*TSrcItem)(unsafe.Pointer(pSubitem)).FpSTab = uintptr(0)
		(*TSelect)(unsafe.Pointer(p)).FpOrderBy = uintptr(0)
		(*TSelect)(unsafe.Pointer(p)).FpPrior = uintptr(0)
		(*TSelect)(unsafe.Pointer(p)).FpLimit = uintptr(0)
		pNew = _sqlite3SelectDup(tls, db, p, 0)
		(*TSelect)(unsafe.Pointer(p)).FpLimit = pLimit
		(*TSelect)(unsafe.Pointer(p)).FpOrderBy = pOrderBy
		(*TSelect)(unsafe.Pointer(p)).Fop = uint8(TK_ALL)
		(*TSrcItem)(unsafe.Pointer(pSubitem)).FpSTab = pItemTab
		if pNew == 0 {
			(*TSelect)(unsafe.Pointer(p)).FpPrior = pPrior
		} else {
			v5 = pParse + 132
			*(*int32)(unsafe.Pointer(v5)) = *(*int32)(unsafe.Pointer(v5)) + 1
			v4 = *(*int32)(unsafe.Pointer(v5))
			(*TSelect)(unsafe.Pointer(pNew)).FselId = uint32(v4)
			if aCsrMap != 0 && int32((*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed) == 0 {
				_renumberCursors(tls, pParse, pNew, iFrom, aCsrMap)
			}
			(*TSelect)(unsafe.Pointer(pNew)).FpPrior = pPrior
			if pPrior != 0 {
				(*TSelect)(unsafe.Pointer(pPrior)).FpNext = pNew
			}
			(*TSelect)(unsafe.Pointer(pNew)).FpNext = p
			(*TSelect)(unsafe.Pointer(p)).FpPrior = pNew
		}
		goto _3
	_3:
		;
		pSub = (*TSelect)(unsafe.Pointer(pSub)).FpPrior
	}
	_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), aCsrMap)
	if (*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed != 0 {
		_sqlite3SrcItemAttachSubquery(tls, pParse, pSubitem, pSub1, 0)
		return int32(1)
	}
	if (*TSrcItem)(unsafe.Pointer(pSubitem)).FpSTab != 0 {
		pTabToDel = (*TSrcItem)(unsafe.Pointer(pSubitem)).FpSTab
		if (*TTable)(unsafe.Pointer(pTabToDel)).FnTabRef == 1 {
			if (*TParse)(unsafe.Pointer(pParse)).FpToplevel != 0 {
				v5 = (*TParse)(unsafe.Pointer(pParse)).FpToplevel
			} else {
				v5 = pParse
			}
			pToplevel = v5
			_sqlite3ParserAddCleanup(tls, pToplevel, __ccgo_fp(_sqlite3DeleteTableGeneric), pTabToDel)
		} else {
			(*TTable)(unsafe.Pointer(pTabToDel)).FnTabRef = (*TTable)(unsafe.Pointer(pTabToDel)).FnTabRef - 1
		}
		(*TSrcItem)(unsafe.Pointer(pSubitem)).FpSTab = uintptr(0)
	}
	pSub = pSub1
	pParent = p
	for {
		if !(pParent != 0) {
			break
		}
		jointype = (*(*TSrcItem)(unsafe.Pointer((*TSelect)(unsafe.Pointer(pParent)).FpSrc + 8 + uintptr(iFrom)*80))).Ffg.Fjointype
		pSubSrc = (*TSelect)(unsafe.Pointer(pSub)).FpSrc
		nSubSrc = (*TSrcList)(unsafe.Pointer(pSubSrc)).FnSrc
		pSrc = (*TSelect)(unsafe.Pointer(pParent)).FpSrc
		if nSubSrc > 1 {
			pSrc = _sqlite3SrcListEnlarge(tls, pParse, pSrc, nSubSrc-1, iFrom+1)
			if pSrc == 0 {
				break
			}
			(*TSelect)(unsafe.Pointer(pParent)).FpSrc = pSrc
		}
		iNewParent = (*(*TSrcItem)(unsafe.Pointer(pSubSrc + 8))).FiCursor
		i = 0
		for {
			if !(i < nSubSrc) {
				break
			}
			pItem = pSrc + 8 + uintptr(i+iFrom)*80
			if int32(*(*uint32)(unsafe.Pointer(pItem + 24 + 4))&0x800>>11) != 0 {
				_sqlite3IdListDelete(tls, unsafe.Pointer(db), *(*uintptr)(unsafe.Pointer(pItem + 64)))
			}
			*(*TSrcItem)(unsafe.Pointer(pItem)) = *(*TSrcItem)(unsafe.Pointer(pSubSrc + 8 + uintptr(i)*80))
			v5 = pItem + 24
			*(*Tu8)(unsafe.Pointer(v5)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v5))) | int32(jointype)&int32(64))
			*(*[80]byte)(unsafe.Pointer(pSubSrc + 8 + uintptr(i)*80)) = [80]byte{}
			goto _8
		_8:
			;
			i = i + 1
		}
		v5 = pSrc + 8 + uintptr(iFrom)*80 + 24
		*(*Tu8)(unsafe.Pointer(v5)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v5))) | int32(jointype))
		if (*TSelect)(unsafe.Pointer(pSub)).FpOrderBy != 0 {
			pOrderBy1 = (*TSelect)(unsafe.Pointer(pSub)).FpOrderBy
			i = 0
			for {
				if !(i < (*TExprList)(unsafe.Pointer(pOrderBy1)).FnExpr) {
					break
				}
				*(*Tu16)(unsafe.Pointer(pOrderBy1 + 8 + uintptr(i)*32 + 24)) = uint16(0)
				goto _11
			_11:
				;
				i = i + 1
			}
			(*TSelect)(unsafe.Pointer(pParent)).FpOrderBy = pOrderBy1
			(*TSelect)(unsafe.Pointer(pSub)).FpOrderBy = uintptr(0)
		}
		pWhere = (*TSelect)(unsafe.Pointer(pSub)).FpWhere
		(*TSelect)(unsafe.Pointer(pSub)).FpWhere = uintptr(0)
		if isOuterJoin > 0 {
			_sqlite3SetJoinExpr(tls, pWhere, iNewParent, uint32(EP_OuterON))
		}
		if pWhere != 0 {
			if (*TSelect)(unsafe.Pointer(pParent)).FpWhere != 0 {
				(*TSelect)(unsafe.Pointer(pParent)).FpWhere = _sqlite3PExpr(tls, pParse, int32(TK_AND), pWhere, (*TSelect)(unsafe.Pointer(pParent)).FpWhere)
			} else {
				(*TSelect)(unsafe.Pointer(pParent)).FpWhere = pWhere
			}
		}
		if int32((*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed) == 0 {
			x.FpParse = pParse
			x.FiTable = iParent
			x.FiNewTable = iNewParent
			x.FisOuterJoin = isOuterJoin
			x.FnSelDepth = 0
			x.FpEList = (*TSelect)(unsafe.Pointer(pSub)).FpEList
			x.FpCList = _findLeftmostExprlist(tls, pSub)
			_substSelect(tls, unsafe.Pointer(&x), pParent, 0)
		}
		*(*Tu32)(unsafe.Pointer(pParent + 4)) |= (*TSelect)(unsafe.Pointer(pSub)).FselFlags & 256
		if (*TSelect)(unsafe.Pointer(pSub)).FpLimit != 0 {
			(*TSelect)(unsafe.Pointer(pParent)).FpLimit = (*TSelect)(unsafe.Pointer(pSub)).FpLimit
			(*TSelect)(unsafe.Pointer(pSub)).FpLimit = uintptr(0)
		}
		i = 0
		for {
			if !(i < nSubSrc) {
				break
			}
			_recomputeColumnsUsed(tls, pParent, pSrc+8+uintptr(i+iFrom)*80)
			goto _12
		_12:
			;
			i = i + 1
		}
		goto _7
	_7:
		;
		pParent = (*TSelect)(unsafe.Pointer(pParent)).FpPrior
		pSub = (*TSelect)(unsafe.Pointer(pSub)).FpPrior
	}
	_sqlite3AggInfoPersistWalkerInit(tls, bp, pParse)
	_sqlite3WalkSelect(tls, bp, pSub1)
	_sqlite3SelectDelete(tls, unsafe.Pointer(db), pSub1)
	return int32(1)
}

func _havingToWhere(tls *libc.TLS, pParse uintptr, p uintptr) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var _ TWalker
	*(*[48]byte)(unsafe.Pointer(bp)) = [48]byte{}
	(*(*TWalker)(unsafe.Pointer(bp))).FpParse = pParse
	(*(*TWalker)(unsafe.Pointer(bp))).FxExprCallback = __ccgo_fp(_havingToWhereExprCb)
	*(*uintptr)(unsafe.Add(unsafe.Pointer(&(*(*TWalker)(unsafe.Pointer(bp))).Fu), 0)) = p
	_sqlite3WalkExpr(tls, bp, (*TSelect)(unsafe.Pointer(p)).FpHaving)
}

func _likeFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr) {
	var db, pInfo, zA, zB, zEsc uintptr
	var escape Tu32
	var nPat int32
	var _ TcompareInfo
	db = Xsqlite3_context_db_handle(tls, context)
	pInfo = Xsqlite3_user_data(tls, context)
	if Xsqlite3_value_type(tls, *(*uintptr)(unsafe.Pointer(argv))) == 4 || Xsqlite3_value_type(tls, *(*uintptr)(unsafe.Pointer(argv + 1*8))) == 4 {
		Xsqlite3_result_int(tls, context, 0)
		return
	}
	nPat = Xsqlite3_value_bytes(tls, *(*uintptr)(unsafe.Pointer(argv)))
	if nPat > *(*int32)(unsafe.Pointer(db + 136 + 8*4)) {
		Xsqlite3_result_error(tls, context, __ccgo_ts+16914, -int32(1))
		return
	}
	if argc == 3 {
		bp := tls.Alloc(16)
		defer tls.Free(16)
		zEsc = Xsqlite3_value_text(tls, *(*uintptr)(unsafe.Pointer(argv + 2*8)))
		if zEsc == 0 {
			return
		}
		if _sqlite3Utf8CharLen(tls, zEsc, -int32(1)) != 1 {
			Xsqlite3_result_error(tls, context, __ccgo_ts+16947, -int32(1))
			return
		}
		escape = _sqlite3Utf8Read(tls, unsafe.Pointer(&zEsc))
		if escape == uint32((*TcompareInfo)(unsafe.Pointer(pInfo)).FmatchAll) || escape == uint32((*TcompareInfo)(unsafe.Pointer(pInfo)).FmatchOne) {
			libc.X__builtin___memcpy_chk(tls, bp, pInfo, uint64(4), ^t__predefined_size_t(0))
			pInfo = bp
			if escape == uint32((*TcompareInfo)(unsafe.Pointer(pInfo)).FmatchAll) {
				(*TcompareInfo)(unsafe.Pointer(pInfo)).FmatchAll = uint8(0)
			}
			if escape == uint32((*TcompareInfo)(unsafe.Pointer(pInfo)).FmatchOne) {
				(*TcompareInfo)(unsafe.Pointer(pInfo)).FmatchOne = uint8(0)
			}
		}
	} else {
		escape = uint32((*TcompareInfo)(unsafe.Pointer(pInfo)).FmatchSet)
	}
	zB = Xsqlite3_value_text(tls, *(*uintptr)(unsafe.Pointer(argv)))
	zA = Xsqlite3_value_text(tls, *(*uintptr)(unsafe.Pointer(argv + 1*8)))
	if zA != 0 && zB != 0 {
		Xsqlite3_result_int(tls, context, libc.BoolInt32(_patternCompare(tls, zB, zA, pInfo, escape) == SQLITE_MATCH))
	}
}

func _recomputeColumnsUsed(tls *libc.TLS, pSelect uintptr, pSrcItem uintptr) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var _ TWalker
	if (*TSrcItem)(unsafe.Pointer(pSrcItem)).FpSTab == 0 {
		return
	}
	*(*[48]byte)(unsafe.Pointer(bp)) = [48]byte{}
	(*(*TWalker)(unsafe.Pointer(bp))).FxExprCallback = __ccgo_fp(_recomputeColumnsUsedExpr)
	(*(*TWalker)(unsafe.Pointer(bp))).FxSelectCallback = __ccgo_fp(callback_sqlite3SelectWalkNoop())
	*(*uintptr)(unsafe.Add(unsafe.Pointer(&(*(*TWalker)(unsafe.Pointer(bp))).Fu), 0)) = pSrcItem
	(*TSrcItem)(unsafe.Pointer(pSrcItem)).FcolUsed = uint64(0)
	_sqlite3WalkSelect(tls, bp, pSelect)
}

func _renumberCursors(tls *libc.TLS, pParse uintptr, p uintptr, iExcept int32, aCsrMap uintptr) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var _ TWalker
	_srclistRenumberCursors(tls, pParse, aCsrMap, (*TSelect)(unsafe.Pointer(p)).FpSrc, iExcept)
	*(*[48]byte)(unsafe.Pointer(bp)) = [48]byte{}
	*(*uintptr)(unsafe.Add(unsafe.Pointer(&(*(*TWalker)(unsafe.Pointer(bp))).Fu), 0)) = aCsrMap
	(*(*TWalker)(unsafe.Pointer(bp))).FxExprCallback = __ccgo_fp(_renumberCursorsCb)
	(*(*TWalker)(unsafe.Pointer(bp))).FxSelectCallback = __ccgo_fp(callback_sqlite3SelectWalkNoop())
	_sqlite3WalkSelect(tls, bp, p)
}

func _selectWindowRewriteEList(tls *libc.TLS, pParse uintptr, pWin uintptr, pSrc uintptr, pEList uintptr, pTab uintptr, ppSub unsafe.Pointer) {
	bp := tls.Alloc(96)
	defer tls.Free(96)
	var _ TWindowRewrite
	var _ TWalker
	*(*[48]byte)(unsafe.Pointer(bp)) = [48]byte{}
	*(*[40]byte)(unsafe.Pointer(bp + 48)) = [40]byte{}
	(*(*TWindowRewrite)(unsafe.Pointer(bp + 48))).FpSub = *(*uintptr)(ppSub)
	(*(*TWindowRewrite)(unsafe.Pointer(bp + 48))).FpWin = pWin
	(*(*TWindowRewrite)(unsafe.Pointer(bp + 48))).FpSrc = pSrc
	(*(*TWindowRewrite)(unsafe.Pointer(bp + 48))).FpTab = pTab
	(*(*TWalker)(unsafe.Pointer(bp))).FpParse = pParse
	(*(*TWalker)(unsafe.Pointer(bp))).FxExprCallback = __ccgo_fp(_selectWindowRewriteExprCb)
	(*(*TWalker)(unsafe.Pointer(bp))).FxSelectCallback = __ccgo_fp(_selectWindowRewriteSelectCb)
	*(*uintptr)(unsafe.Add(unsafe.Pointer(&(*(*TWalker)(unsafe.Pointer(bp))).Fu), 0)) = bp + 48
	_sqlite3WalkExprList(tls, bp, pEList)
	*(*uintptr)(ppSub) = (*(*TWindowRewrite)(unsafe.Pointer(bp + 48))).FpSub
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
		_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+14391, libc.VaList(bp+8, (*TTable)(unsafe.Pointer(p)).FzName))
		return
	}
	if !(int32((*TParse)(unsafe.Pointer(pParse)).FeParseMode) >= int32(2)) {
		_sqlite3DequoteToken(tls, unsafe.Pointer(&sName))
	}
	if sType.Fn >= 16 && Xsqlite3_strnicmp(tls, sType.Fz+uintptr(sType.Fn-uint32(6)), __ccgo_ts+14414, int32(6)) == 0 {
		sType.Fn -= uint32(6)
		for sType.Fn > 0 && int32(_sqlite3CtypeMap[uint8(*(*int8)(unsafe.Pointer(sType.Fz + uintptr(sType.Fn-1))))])&1 != 0 {
			sType.Fn = sType.Fn - 1
		}
		if sType.Fn >= 9 && Xsqlite3_strnicmp(tls, sType.Fz+uintptr(sType.Fn-uint32(9)), __ccgo_ts+14421, int32(9)) == 0 {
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
	libc.X__builtin___memcpy_chk(tls, z, sName.Fz, uint64(sName.Fn), ^t__predefined_size_t(0))
	*(*int8)(unsafe.Pointer(z + uintptr(sName.Fn))) = 0
	_sqlite3Dequote(tls, z)
	if (*TTable)(unsafe.Pointer(p)).FnCol != 0 && _sqlite3ColumnIndex(tls, p, z) >= 0 {
		_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+14431, libc.VaList(bp+8, z))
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
		libc.X__builtin___memcpy_chk(tls, zType, sType.Fz, uint64(sType.Fn), ^t__predefined_size_t(0))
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

func _sqlite3AggInfoPersistWalkerInit(tls *libc.TLS, pWalker uintptr, pParse uintptr) {
	*(*[48]byte)(unsafe.Pointer(pWalker)) = [48]byte{}
	(*TWalker)(unsafe.Pointer(pWalker)).FpParse = pParse
	(*TWalker)(unsafe.Pointer(pWalker)).FxExprCallback = __ccgo_fp(_agginfoPersistExprCb)
	(*TWalker)(unsafe.Pointer(pWalker)).FxSelectCallback = __ccgo_fp(callback_sqlite3SelectWalkNoop())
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
		_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+10709, 0)
		return
	}
	if (*TTable)(unsafe.Pointer(pNew)).FpIndex != 0 {
		_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+10741, 0)
		return
	}
	if _isRowidAlias(tls, pParse, pTab, (*TColumn)(unsafe.Pointer(pCol)).FzCnName, __ccgo_ts+10768) != 0 {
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
			_sqlite3ErrorIfNotEmpty(tls, pParse, zDb, zTab, __ccgo_ts+10772)
		}
		if int32(uint32(*(*uint8)(unsafe.Pointer(pCol + 8))&0xf>>0)) != 0 && !(pDflt != 0) {
			_sqlite3ErrorIfNotEmpty(tls, pParse, zDb, zTab, __ccgo_ts+10831)
		}
		if pDflt != 0 {
			pVal = uintptr(0)
			rc = _sqlite3ValueFromExpr(tls, db, pDflt, uint8(SQLITE_UTF8), uint8(SQLITE_AFF_BLOB), unsafe.Pointer(&pVal))
			if rc != SQLITE_OK {
				return
			}
			if !(pVal != 0) {
				_sqlite3ErrorIfNotEmpty(tls, pParse, zDb, zTab, __ccgo_ts+10884)
			}
			_sqlite3ValueFree(tls, pVal)
		}
	} else {
		if int32((*TColumn)(unsafe.Pointer(pCol)).FcolFlags)&64 != 0 {
			_sqlite3ErrorIfNotEmpty(tls, pParse, zDb, zTab, __ccgo_ts+10930)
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
		_sqlite3NestedParse(tls, pParse, __ccgo_ts+10957, libc.VaList(bp+8, zDb, (*(*struct {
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
			_sqlite3NestedParse(tls, pParse, __ccgo_ts+11103, libc.VaList(bp+8, zTab, zDb))
		}
	}
}

func _sqlite3ArrayAllocate(tls *libc.TLS, db uintptr, pArray uintptr, szEntry int32, pnEntry uintptr, pIdx unsafe.Pointer) (r uintptr) {
	var n, sz Tsqlite3_int64
	var pNew, z uintptr
	var v1 int32
	var v2 int64
	v1 = *(*int32)(unsafe.Pointer(pnEntry))
	*(*int32)(pIdx) = v1
	n = int64(v1)
	if n&(n-1) == 0 {
		if n == 0 {
			v2 = int64(1)
		} else {
			v2 = int64(2) * n
		}
		sz = v2
		pNew = _sqlite3DbRealloc(tls, db, pArray, uint64(sz*int64(szEntry)))
		if pNew == 0 {
			*(*int32)(pIdx) = -int32(1)
			return pArray
		}
		pArray = pNew
	}
	z = pArray
	libc.X__builtin___memset_chk(tls, z+uintptr(n*int64(szEntry)), 0, uint64(szEntry), ^t__predefined_size_t(0))
	*(*int32)(unsafe.Pointer(pnEntry)) = *(*int32)(unsafe.Pointer(pnEntry)) + 1
	return pArray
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
			_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+22340, 0)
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
	_sqlite3FixInit(tls, bp, pParse, iDb, __ccgo_ts+22386, pName)
	if _sqlite3FixSrcList(tls, bp, pTableName) != 0 {
		goto trigger_cleanup
	}
	pTab = _sqlite3SrcListLookup(tls, pParse, pTableName)
	if !(pTab != 0) {
		goto trigger_orphan_error
	}
	if int32((*TTable)(unsafe.Pointer(pTab)).FeTabType) == 1 {
		_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+22394, 0)
		goto trigger_orphan_error
	}
	if (*TTable)(unsafe.Pointer(pTab)).FtabFlags&4096 != 0 && _sqlite3ReadOnlyShadowTables(tls, db) != 0 {
		_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+22435, 0)
		goto trigger_orphan_error
	}
	zName = _sqlite3NameFromToken(tls, db, unsafe.Pointer(pName))
	if zName == 0 {
		goto trigger_cleanup
	}
	if _sqlite3CheckObjectName(tls, pParse, zName, __ccgo_ts+22386, (*TTable)(unsafe.Pointer(pTab)).FzName) != 0 {
		goto trigger_cleanup
	}
	if !(int32((*TParse)(unsafe.Pointer(pParse)).FeParseMode) >= int32(2)) {
		if _sqlite3HashFind(tls, unsafe.Pointer((*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb)*32))).FpSchema+56), zName) != 0 {
			if !(noErr != 0) {
				_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+22475, libc.VaList(bp+104, pName))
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
	if Xsqlite3_strnicmp(tls, (*TTable)(unsafe.Pointer(pTab)).FzName, __ccgo_ts+7150, int32(7)) == 0 {
		_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+22501, 0)
		goto trigger_cleanup
	}
	if int32((*TTable)(unsafe.Pointer(pTab)).FeTabType) == 2 && tr_tm != 66 {
		if tr_tm == 33 {
			v1 = __ccgo_ts + 22539
		} else {
			v1 = __ccgo_ts + 22546
		}
		_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+22552, libc.VaList(bp+104, v1, pTableName+8))
		goto trigger_orphan_error
	}
	if !(int32((*TTable)(unsafe.Pointer(pTab)).FeTabType) == int32(2)) && tr_tm == 66 {
		_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+22589, libc.VaList(bp+104, pTableName+8))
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
			v1 = __ccgo_ts + 7158
		} else {
			v1 = __ccgo_ts + 6690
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

func _sqlite3CorruptError(tls *libc.TLS, lineno int32) (r int32) {
	return _sqlite3ReportError(tls, int32(SQLITE_CORRUPT), lineno, __ccgo_ts+26829)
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
		_sqlite3FixInit(tls, bp, pParse, iDb, __ccgo_ts+15846, pName)
		if _sqlite3FixSrcList(tls, bp, pTblName) != 0 {
		}
		pTab = _sqlite3LocateTableItem(tls, pParse, uint32(0), pTblName+8)
		if pTab == 0 {
			goto exit_create_index
		}
		if iDb == 1 && (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb)*32))).FpSchema != (*TTable)(unsafe.Pointer(pTab)).FpSchema {
			_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+15852, libc.VaList(bp+104, (*TTable)(unsafe.Pointer(pTab)).FzName))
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
	if Xsqlite3_strnicmp(tls, (*TTable)(unsafe.Pointer(pTab)).FzName, __ccgo_ts+7150, int32(7)) == 0 && int32((*Tsqlite3)(unsafe.Pointer(db)).Finit1.Fbusy) == 0 && pTblName != 0 {
		_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+15902, libc.VaList(bp+104, (*TTable)(unsafe.Pointer(pTab)).FzName))
		goto exit_create_index
	}
	if int32((*TTable)(unsafe.Pointer(pTab)).FeTabType) == 2 {
		_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+15930, 0)
		goto exit_create_index
	}
	if int32((*TTable)(unsafe.Pointer(pTab)).FeTabType) == 1 {
		_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+15955, 0)
		goto exit_create_index
	}
	if pName != 0 {
		zName = _sqlite3NameFromToken(tls, db, unsafe.Pointer(pName))
		if zName == 0 {
			goto exit_create_index
		}
		if SQLITE_OK != _sqlite3CheckObjectName(tls, pParse, zName, __ccgo_ts+15846, (*TTable)(unsafe.Pointer(pTab)).FzName) {
			goto exit_create_index
		}
		if !(int32((*TParse)(unsafe.Pointer(pParse)).FeParseMode) >= int32(2)) {
			if !((*Tsqlite3)(unsafe.Pointer(db)).Finit1.Fbusy != 0) {
				if _sqlite3FindTable(tls, db, zName, (*TDb)(unsafe.Pointer(pDb)).FzDbSName) != 0 {
					_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+15989, libc.VaList(bp+104, zName))
					goto exit_create_index
				}
			}
			if _sqlite3FindIndex(tls, db, zName, (*TDb)(unsafe.Pointer(pDb)).FzDbSName) != 0 {
				if !(ifNotExist != 0) {
					_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+16023, libc.VaList(bp+104, zName))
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
		zName = _sqlite3MPrintf(tls, db, __ccgo_ts+16047, libc.VaList(bp+104, (*TTable)(unsafe.Pointer(pTab)).FzName, n))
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
			v2 = __ccgo_ts + 7158
		} else {
			v2 = __ccgo_ts + 6690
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
		_sqlite3ExprListCheckLength(tls, pParse, pList, __ccgo_ts+15846)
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
	libc.X__builtin___memcpy_chk(tls, (*TIndex)(unsafe.Pointer(pIndex)).FzName, zName, uint64(nName+1), ^t__predefined_size_t(0))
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
				_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+16070, 0)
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
			libc.X__builtin___memcpy_chk(tls, zExtra, zColl, uint64(nColl), ^t__predefined_size_t(0))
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
						_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+16131, libc.VaList(bp+104, 0))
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
					_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+16173, 0)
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
						v2 = __ccgo_ts + 16190
					}
					zStmt = _sqlite3MPrintf(tls, db, __ccgo_ts+16198, libc.VaList(bp+104, v2, n1, (*TToken)(unsafe.Pointer(pName)).Fz))
				} else {
					zStmt = uintptr(0)
				}
				_sqlite3NestedParse(tls, pParse, __ccgo_ts+16218, libc.VaList(bp+104, (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb)*32))).FzDbSName, (*TIndex)(unsafe.Pointer(pIndex)).FzName, (*TTable)(unsafe.Pointer(pTab)).FzName, iMem, zStmt))
				_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), zStmt)
				if pTblName != 0 {
					_sqlite3RefillIndex(tls, pParse, pIndex, iMem)
					_sqlite3ChangeCookie(tls, pParse, iDb)
					_sqlite3VdbeAddParseSchemaOp(tls, v, iDb, _sqlite3MPrintf(tls, db, __ccgo_ts+16277, libc.VaList(bp+104, (*TIndex)(unsafe.Pointer(pIndex)).FzName)), uint16(0))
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
		_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+15236, 0)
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
	_sqlite3FixInit(tls, bp+16, pParse, iDb, __ccgo_ts+11539, pName)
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

func _sqlite3ErrorIfNotEmpty(tls *libc.TLS, pParse uintptr, zDb uintptr, zTab uintptr, zErr uintptr) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	_sqlite3NestedParse(tls, pParse, __ccgo_ts+10645, libc.VaList(bp+8, zErr, zDb, zTab))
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
	pNew = _sqlite3DbMallocRawNN(tls, db, uint64(uint64(72)+uint64(nExtra)))
	if pNew != 0 {
		*(*[72]byte)(unsafe.Pointer(pNew)) = [72]byte{}
		(*TExpr)(unsafe.Pointer(pNew)).Fop = uint8(op)
		(*TExpr)(unsafe.Pointer(pNew)).FiAgg = int16(-int32(1))
		if nExtra != 0 {
			*(*uintptr)(unsafe.Pointer(pNew + 8)) = pNew + 1*72
			if *(*uint32)(unsafe.Add(pToken, 8)) != 0 {
				libc.X__builtin___memcpy_chk(tls, *(*uintptr)(unsafe.Pointer(pNew + 8)), *(*uintptr)(pToken), uint64(*(*uint32)(unsafe.Add(pToken, 8))), ^t__predefined_size_t(0))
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
			aiCol = _sqlite3DbMallocRawNN(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, uint64(uint64(nCol)*4))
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
			_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+17733, libc.VaList(bp+8, (*TTable)(unsafe.Pointer((*TFKey)(unsafe.Pointer(pFKey)).FpFrom)).FzName, (*TFKey)(unsafe.Pointer(pFKey)).FzTo))
		}
		_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb), aiCol)
		return int32(1)
	}
	*(*uintptr)(ppIdx) = pIdx
	return 0
}

func _sqlite3IsLikeFunction(tls *libc.TLS, db uintptr, pExpr uintptr, pIsNocase unsafe.Pointer, aWc uintptr) (r int32) {
	var nExpr int32
	var pDef, pEscape, zEscape uintptr
	if !(*(*uintptr)(unsafe.Pointer(pExpr + 32)) != 0) {
		return 0
	}
	nExpr = (*TExprList)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pExpr + 32)))).FnExpr
	pDef = _sqlite3FindFunction(tls, db, *(*uintptr)(unsafe.Pointer(pExpr + 8)), nExpr, uint8(SQLITE_UTF8), uint8(0))
	if pDef == 0 || (*TFuncDef)(unsafe.Pointer(pDef)).FfuncFlags&4 == 0 {
		return 0
	}
	libc.X__builtin___memcpy_chk(tls, aWc, (*TFuncDef)(unsafe.Pointer(pDef)).FpUserData, uint64(3), ^t__predefined_size_t(0))
	if nExpr < 3 {
		*(*int8)(unsafe.Pointer(aWc + 3)) = 0
	} else {
		pEscape = (*(*TExprList_item)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pExpr + 32)) + 8 + 2*32))).FpExpr
		if int32((*TExpr)(unsafe.Pointer(pEscape)).Fop) != 118 {
			return 0
		}
		zEscape = *(*uintptr)(unsafe.Pointer(pEscape + 8))
		if int32(*(*int8)(unsafe.Pointer(zEscape))) == 0 || int32(*(*int8)(unsafe.Pointer(zEscape + 1))) != 0 {
			return 0
		}
		if int32(*(*int8)(unsafe.Pointer(zEscape))) == int32(*(*int8)(unsafe.Pointer(aWc))) {
			return 0
		}
		if int32(*(*int8)(unsafe.Pointer(zEscape))) == int32(*(*int8)(unsafe.Pointer(aWc + 1))) {
			return 0
		}
		*(*int8)(unsafe.Pointer(aWc + 3)) = *(*int8)(unsafe.Pointer(zEscape))
	}
	*(*int32)(pIsNocase) = libc.BoolInt32((*TFuncDef)(unsafe.Pointer(pDef)).FfuncFlags&8 == 0)
	return int32(1)
}

func _sqlite3MisuseError(tls *libc.TLS, lineno int32) (r int32) {
	return _sqlite3ReportError(tls, int32(SQLITE_MISUSE), lineno, __ccgo_ts+26849)
}

func _sqlite3OpenSchemaTable(tls *libc.TLS, p uintptr, iDb int32) {
	var v uintptr
	v = _sqlite3GetVdbe(tls, p)
	_sqlite3TableLock(tls, p, iDb, uint32(SCHEMA_ROOT), uint8(1), __ccgo_ts+6690)
	_sqlite3VdbeAddOp4Int(tls, v, int32(OP_OpenWrite), 0, int32(SCHEMA_ROOT), iDb, int32(5))
	if (*TParse)(unsafe.Pointer(p)).FnTab == 0 {
		(*TParse)(unsafe.Pointer(p)).FnTab = int32(1)
	}
}

func _sqlite3RegisterLikeFunctions(tls *libc.TLS, db uintptr, caseSensitive int32) {
	var flags, nArg int32
	var pDef, pInfo uintptr
	if caseSensitive != 0 {
		pInfo = uintptr(unsafe.Pointer(&_likeInfoAlt))
		flags = int32(12)
	} else {
		pInfo = uintptr(unsafe.Pointer(&_likeInfoNorm))
		flags = int32(SQLITE_FUNC_LIKE)
	}
	nArg = int32(2)
	for {
		if !(nArg <= 3) {
			break
		}
		_sqlite3CreateFunc(tls, db, __ccgo_ts+17038, nArg, int32(SQLITE_UTF8), pInfo, __ccgo_fp(callback_likeFunc()), uintptr(0), uintptr(0), uintptr(0), uintptr(0), uintptr(0))
		pDef = _sqlite3FindFunction(tls, db, __ccgo_ts+17038, nArg, uint8(SQLITE_UTF8), uint8(0))
		*(*Tu32)(unsafe.Pointer(pDef + 4)) |= uint32(flags)
		*(*Tu32)(unsafe.Pointer(pDef + 4)) &= uint32(4292870143)
		goto _1
	_1:
		;
		nArg = nArg + 1
	}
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
		if zDb == 0 && _sqlite3StrICmp(tls, z, __ccgo_ts+16659) == 0 {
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
		_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+16671, 0)
	}
	_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), z)
	return
}

func _sqlite3SrcListAppendList(tls *libc.TLS, pParse uintptr, p1 uintptr, p2 uintptr) (r uintptr) {
	var nOld int32
	var pNew, v1 uintptr
	if p2 != 0 {
		nOld = (*TSrcList)(unsafe.Pointer(p1)).FnSrc
		pNew = _sqlite3SrcListEnlarge(tls, pParse, p1, (*TSrcList)(unsafe.Pointer(p2)).FnSrc, nOld)
		if pNew == 0 {
			_sqlite3SrcListDelete(tls, unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb), p2)
		} else {
			p1 = pNew
			libc.X__builtin___memcpy_chk(tls, p1+8+uintptr(nOld)*80, p2+8, uint64((*TSrcList)(unsafe.Pointer(p2)).FnSrc)*80, ^t__predefined_size_t(0))
			v1 = p1 + 8 + 24
			*(*Tu8)(unsafe.Pointer(v1)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v1))) | int32(64)&int32((*(*TSrcItem)(unsafe.Pointer(p2 + 8))).Ffg.Fjointype))
			_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb), p2)
		}
	}
	return p1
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
			v1 = __ccgo_ts + 7158
		} else {
			v1 = __ccgo_ts + 6690
		}
		zName = _sqlite3DbStrDup(tls, db, v1)
		pName = pName1
	} else {
		iDb = _sqlite3TwoPartName(tls, pParse, pName1, pName2, unsafe.Pointer(&pName))
		if iDb < 0 {
			return
		}
		if libc.Bool(!(int32(0) != 0)) && isTemp != 0 && (*TToken)(unsafe.Pointer(pName2)).Fn > 0 && iDb != 1 {
			_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+14240, 0)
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
		v1 = __ccgo_ts + 11539
	} else {
		v1 = __ccgo_ts + 9771
	}
	if _sqlite3CheckObjectName(tls, pParse, zName, v1, zName) != 0 {
		goto begin_table_error
	}
	if int32((*Tsqlite3)(unsafe.Pointer(db)).Finit1.FiDb) == 1 {
		isTemp = int32(1)
	}
	zDb = (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb)*32))).FzDbSName
	if libc.Bool(!(int32(0) != 0)) && isTemp == 1 {
		v1 = __ccgo_ts + 7158
	} else {
		v1 = __ccgo_ts + 6690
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
					v1 = __ccgo_ts + 11539
				} else {
					v1 = __ccgo_ts + 9771
				}
				_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+14281, libc.VaList(bp+8, v1, pName))
			} else {
				_sqlite3CodeVerifySchema(tls, pParse, iDb)
				_sqlite3ForceNotReadOnly(tls, pParse)
			}
			goto begin_table_error
		}
		if _sqlite3FindIndex(tls, db, zName, zDb1) != 0 {
			_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+14302, libc.VaList(bp+8, zName))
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

func _sqlite3TwoPartName(tls *libc.TLS, pParse uintptr, pName1 uintptr, pName2 uintptr, pUnqual unsafe.Pointer) (r int32) {
	var db uintptr
	var iDb int32
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	if (*TToken)(unsafe.Pointer(pName2)).Fn > 0 {
		bp := tls.Alloc(16)
		defer tls.Free(16)
		if (*Tsqlite3)(unsafe.Pointer(db)).Finit1.Fbusy != 0 {
			_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+14161, 0)
			return -int32(1)
		}
		*(*uintptr)(pUnqual) = pName2
		iDb = _sqlite3FindDb(tls, db, unsafe.Pointer(pName1))
		if iDb < 0 {
			_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+14178, libc.VaList(bp+8, pName1))
			return -int32(1)
		}
	} else {
		iDb = int32((*Tsqlite3)(unsafe.Pointer(db)).Finit1.FiDb)
		*(*uintptr)(pUnqual) = pName1
	}
	return iDb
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
	libc.X__builtin___memcpy_chk(tls, pNew+uintptr(16), (*TMem)(unsafe.Pointer(pVal)).Fz, uint64((*TMem)(unsafe.Pointer(pVal)).Fn), ^t__predefined_size_t(0))
	(*TSorterRecord)(unsafe.Pointer(pNew)).FnVal = (*TMem)(unsafe.Pointer(pVal)).Fn
	(*TVdbeSorter)(unsafe.Pointer(pSorter)).Flist.FpList = pNew
	return rc
}

func _sqlite3VectorErrorMsg(tls *libc.TLS, pParse uintptr, pExpr uintptr) {
	if (*TExpr)(unsafe.Pointer(pExpr)).Fflags&4096 != 0 {
		_sqlite3SubselectError(tls, pParse, (*TExprList)(unsafe.Pointer((*TSelect)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pExpr + 32)))).FpEList)).FnExpr, int32(1))
	} else {
		_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+7302, 0)
	}
}

func _sqlite3WhereBegin(tls *libc.TLS, pParse uintptr, pTabList uintptr, pWhere uintptr, pOrderBy uintptr, pResultSet uintptr, pSelect uintptr, wctrlFlags Tu16, iAuxArg int32) (r uintptr) {
	bp := tls.Alloc(80)
	defer tls.Free(80)
	var addrExplain, bBloomable, bOnerow, iCur, iDb, iIndexCur, iOnce, ii, n, nByteWInfo, nTabList, op, op1, rc, wsFlags, wsFlags1, v1 int32
	var b, notReady TBitmask
	var bFordelete Tu8
	var db, p, pInfo, pIx, pJ, pLevel, pLoop, pMaskSet, pPk, pRJ, pSrc, pSubq, pT, pTab, pTabItem, pVTab, pWInfo, pX, v, v7, v8 uintptr
	var v19 bool
	var _ TWhereLoopBuilder
	v = (*TParse)(unsafe.Pointer(pParse)).FpVdbe
	bFordelete = uint8(0)
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	*(*[56]byte)(unsafe.Pointer(bp)) = [56]byte{}
	if pOrderBy != 0 && (*TExprList)(unsafe.Pointer(pOrderBy)).FnExpr >= int32(64) {
		pOrderBy = uintptr(0)
		wctrlFlags = uint16(int32(wctrlFlags) & int32(-257))
		wctrlFlags = uint16(int32(wctrlFlags) | int32(8192))
	}
	if (*TSrcList)(unsafe.Pointer(pTabList)).FnSrc > int32(64) {
		_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+24637, libc.VaList(bp+64, int32(64)))
		return uintptr(0)
	}
	if int32(wctrlFlags)&32 != 0 {
		v1 = int32(1)
	} else {
		v1 = (*TSrcList)(unsafe.Pointer(pTabList)).FnSrc
	}
	nTabList = v1
	nByteWInfo = int32((uint64(856) + uint64(nTabList)*uint64(112) + uint64(7)) & uint64(18446744073709551608))
	pWInfo = _sqlite3DbMallocRawNN(tls, db, uint64(uint64(nByteWInfo)+104))
	if (*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed != 0 {
		_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), pWInfo)
		pWInfo = uintptr(0)
		goto whereBeginError
	}
	(*TWhereInfo)(unsafe.Pointer(pWInfo)).FpParse = pParse
	(*TWhereInfo)(unsafe.Pointer(pWInfo)).FpTabList = pTabList
	(*TWhereInfo)(unsafe.Pointer(pWInfo)).FpOrderBy = pOrderBy
	(*TWhereInfo)(unsafe.Pointer(pWInfo)).FpResultSet = pResultSet
	v1 = int32(-1)
	*(*int32)(unsafe.Pointer(pWInfo + 40 + 1*4)) = v1
	*(*int32)(unsafe.Pointer(pWInfo + 40)) = v1
	(*TWhereInfo)(unsafe.Pointer(pWInfo)).FnLevel = uint8(nTabList)
	v1 = _sqlite3VdbeMakeLabel(tls, unsafe.Pointer(pParse))
	(*TWhereInfo)(unsafe.Pointer(pWInfo)).FiContinue = v1
	(*TWhereInfo)(unsafe.Pointer(pWInfo)).FiBreak = v1
	(*TWhereInfo)(unsafe.Pointer(pWInfo)).FwctrlFlags = wctrlFlags
	(*TWhereInfo)(unsafe.Pointer(pWInfo)).FiLimit = int16(iAuxArg)
	(*TWhereInfo)(unsafe.Pointer(pWInfo)).FsavedNQueryLoop = int32((*TParse)(unsafe.Pointer(pParse)).FnQueryLoop)
	(*TWhereInfo)(unsafe.Pointer(pWInfo)).FpSelect = pSelect
	libc.X__builtin___memset_chk(tls, pWInfo+65, 0, uint64(39), ^t__predefined_size_t(0))
	libc.X__builtin___memset_chk(tls, pWInfo+856, 0, uint64(104)+uint64(nTabList)*112, ^t__predefined_size_t(0))
	pMaskSet = pWInfo + 592
	(*TWhereMaskSet)(unsafe.Pointer(pMaskSet)).Fn = 0
	*(*int32)(unsafe.Pointer(pMaskSet + 8)) = -int32(99)
	(*(*TWhereLoopBuilder)(unsafe.Pointer(bp))).FpWInfo = pWInfo
	(*(*TWhereLoopBuilder)(unsafe.Pointer(bp))).FpWC = pWInfo + 104
	(*(*TWhereLoopBuilder)(unsafe.Pointer(bp))).FpNew = pWInfo + uintptr(nByteWInfo)
	_whereLoopInit(tls, (*(*TWhereLoopBuilder)(unsafe.Pointer(bp))).FpNew)
	_sqlite3WhereClauseInit(tls, pWInfo+104, pWInfo)
	_sqlite3WhereSplit(tls, pWInfo+104, pWhere, uint8(TK_AND))
	if nTabList == 0 {
		if pOrderBy != 0 {
			(*TWhereInfo)(unsafe.Pointer(pWInfo)).FnOBSat = int8((*TExprList)(unsafe.Pointer(pOrderBy)).FnExpr)
		}
		if int32(wctrlFlags)&256 != 0 && (*Tsqlite3)(unsafe.Pointer(db)).FdbOptFlags&uint32(16) == 0 {
			(*TWhereInfo)(unsafe.Pointer(pWInfo)).FeDistinct = uint8(WHERE_DISTINCT_UNIQUE)
		}
		if (*TWhereInfo)(unsafe.Pointer(pWInfo)).FpSelect != 0 && (*TSelect)(unsafe.Pointer((*TWhereInfo)(unsafe.Pointer(pWInfo)).FpSelect)).FselFlags&1024 == 0 {
			_sqlite3VdbeExplain(tls, pParse, uint8(0), __ccgo_ts+24665, 0)
		}
	} else {
		ii = 0
		for {
			_createMask(tls, pMaskSet, (*(*TSrcItem)(unsafe.Pointer(pTabList + 8 + uintptr(ii)*80))).FiCursor)
			_sqlite3WhereTabFuncArgs(tls, pParse, pTabList+8+uintptr(ii)*80, pWInfo+104)
			goto _5
		_5:
			;
			ii = ii + 1
			v1 = ii
			if !(v1 < (*TSrcList)(unsafe.Pointer(pTabList)).FnSrc) {
				break
			}
		}
	}
	_sqlite3WhereExprAnalyze(tls, pTabList, pWInfo+104)
	if pSelect != 0 && (*TSelect)(unsafe.Pointer(pSelect)).FpLimit != 0 {
		_sqlite3WhereAddLimit(tls, pWInfo+104, pSelect)
	}
	if (*TParse)(unsafe.Pointer(pParse)).FnErr != 0 {
		goto whereBeginError
	}
	ii = 0
	for {
		if !(ii < (*TWhereClause)(unsafe.Pointer((*(*TWhereLoopBuilder)(unsafe.Pointer(bp))).FpWC)).FnBase) {
			break
		}
		pT = (*TWhereClause)(unsafe.Pointer((*(*TWhereLoopBuilder)(unsafe.Pointer(bp))).FpWC)).Fa + uintptr(ii)*56
		if int32((*TWhereTerm)(unsafe.Pointer(pT)).FwtFlags)&2 != 0 {
			goto _6
		}
		pX = (*TWhereTerm)(unsafe.Pointer(pT)).FpExpr
		if (*TWhereTerm)(unsafe.Pointer(pT)).FprereqAll == 0 && (nTabList == 0 || _exprIsDeterministic(tls, pX) != 0) && !((*TExpr)(unsafe.Pointer(pX)).Fflags&uint32(2) != 0 && int32((*(*TSrcItem)(unsafe.Pointer(pTabList + 8))).Ffg.Fjointype)&64 != 0) {
			_sqlite3ExprIfFalse(tls, pParse, pX, (*TWhereInfo)(unsafe.Pointer(pWInfo)).FiBreak, int32(SQLITE_JUMPIFNULL))
			v7 = pT + 18
			*(*Tu16)(unsafe.Pointer(v7)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v7))) | int32(4))
		}
		goto _6
	_6:
		;
		ii = ii + 1
	}
	if int32(wctrlFlags)&256 != 0 {
		if (*Tsqlite3)(unsafe.Pointer(db)).FdbOptFlags&uint32(16) != 0 {
			wctrlFlags = uint16(int32(wctrlFlags) & int32(-257))
			v7 = pWInfo + 60
			*(*Tu16)(unsafe.Pointer(v7)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v7))) & int32(-257))
		} else {
			if _isDistinctRedundant(tls, pParse, pTabList, pWInfo+104, pResultSet) != 0 {
				(*TWhereInfo)(unsafe.Pointer(pWInfo)).FeDistinct = uint8(WHERE_DISTINCT_UNIQUE)
			} else {
				if pOrderBy == 0 {
					v7 = pWInfo + 60
					*(*Tu16)(unsafe.Pointer(v7)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v7))) | int32(128))
					(*TWhereInfo)(unsafe.Pointer(pWInfo)).FpOrderBy = pResultSet
				}
			}
		}
	}
	if nTabList != 1 || _whereShortCut(tls, unsafe.Pointer(bp)) == 0 {
		rc = _whereLoopAddAll(tls, unsafe.Pointer(bp))
		if rc != 0 {
			goto whereBeginError
		}
		if int32((*(*TWhereLoopBuilder)(unsafe.Pointer(bp))).FbldFlags2)&4 != 0 {
			for (*TWhereInfo)(unsafe.Pointer(pWInfo)).FpLoops != 0 {
				p = (*TWhereInfo)(unsafe.Pointer(pWInfo)).FpLoops
				(*TWhereInfo)(unsafe.Pointer(pWInfo)).FpLoops = (*TWhereLoop)(unsafe.Pointer(p)).FpNextLoop
				_whereLoopDelete(tls, db, p)
			}
			rc = _whereLoopAddAll(tls, unsafe.Pointer(bp))
			if rc != 0 {
				goto whereBeginError
			}
		}
		_wherePathSolver(tls, pWInfo, 0)
		if (*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed != 0 {
			goto whereBeginError
		}
		if (*TWhereInfo)(unsafe.Pointer(pWInfo)).FpOrderBy != 0 {
			_whereInterstageHeuristic(tls, pWInfo)
			if int32((*TWhereInfo)(unsafe.Pointer(pWInfo)).FnRowOut) < 0 {
				v1 = int32(1)
			} else {
				v1 = int32((*TWhereInfo)(unsafe.Pointer(pWInfo)).FnRowOut) + 1
			}
			_wherePathSolver(tls, pWInfo, int16(v1))
			if (*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed != 0 {
				goto whereBeginError
			}
		}
		if int32((*TWhereInfo)(unsafe.Pointer(pWInfo)).FwctrlFlags)&256 != 0 {
			v7 = pWInfo + 70
			*(*TLogEst)(unsafe.Pointer(v7)) = TLogEst(int32(*(*TLogEst)(unsafe.Pointer(v7))) - int32(30))
		}
	}
	if (*TWhereInfo)(unsafe.Pointer(pWInfo)).FpOrderBy == 0 && (*Tsqlite3)(unsafe.Pointer(db)).Fflags&4096 != 0 {
		_whereReverseScanOrder(tls, pWInfo)
	}
	if (*TParse)(unsafe.Pointer(pParse)).FnErr != 0 {
		goto whereBeginError
	}
	notReady = uint64(18446744073709551615)
	if int32((*TWhereInfo)(unsafe.Pointer(pWInfo)).FnLevel) >= 2 && pResultSet != 0 && 0 == int32(wctrlFlags)&int32(9216) && (*Tsqlite3)(unsafe.Pointer(db)).FdbOptFlags&uint32(256) == 0 {
		notReady = _whereOmitNoopJoin(tls, pWInfo, notReady)
		nTabList = int32((*TWhereInfo)(unsafe.Pointer(pWInfo)).FnLevel)
	}
	if int32((*TWhereInfo)(unsafe.Pointer(pWInfo)).FnLevel) >= 2 && (*Tsqlite3)(unsafe.Pointer(db)).FdbOptFlags&uint32(524288) == 0 {
		_whereCheckIfBloomFilterIsUseful(tls, pWInfo)
	}
	v7 = (*TWhereInfo)(unsafe.Pointer(pWInfo)).FpParse + 28
	*(*TLogEst)(unsafe.Pointer(v7)) = TLogEst(int32(*(*TLogEst)(unsafe.Pointer(v7))) + int32((*TWhereInfo)(unsafe.Pointer(pWInfo)).FnRowOut))
	if int32(wctrlFlags)&4 != 0 {
		wsFlags = int32((*TWhereLoop)(unsafe.Pointer((*(*TWhereLevel)(unsafe.Pointer(pWInfo + 856))).FpWLoop)).FwsFlags)
		bOnerow = libc.BoolInt32(wsFlags&4096 != 0)
		if bOnerow != 0 || 0 != int32(wctrlFlags)&8 && !(int32((*TTable)(unsafe.Pointer((*(*TSrcItem)(unsafe.Pointer(pTabList + 8))).FpSTab)).FeTabType) == int32(1)) && (0 == wsFlags&8192 || int32(wctrlFlags)&16 != 0) && (*Tsqlite3)(unsafe.Pointer(db)).FdbOptFlags&uint32(134217728) == 0 {
			if bOnerow != 0 {
				v1 = int32(ONEPASS_SINGLE)
			} else {
				v1 = int32(ONEPASS_MULTI)
			}
			(*TWhereInfo)(unsafe.Pointer(pWInfo)).FeOnePass = uint8(v1)
			if (*TTable)(unsafe.Pointer((*(*TSrcItem)(unsafe.Pointer(pTabList + 8))).FpSTab)).FtabFlags&128 == 0 && wsFlags&64 != 0 {
				if int32(wctrlFlags)&8 != 0 {
					bFordelete = uint8(OPFLAG_FORDELETE)
				}
				(*TWhereLoop)(unsafe.Pointer((*(*TWhereLevel)(unsafe.Pointer(pWInfo + 856))).FpWLoop)).FwsFlags = uint32(wsFlags & int32(-65))
			}
		}
	}
	ii = 0
	pLevel = pWInfo + 856
	for {
		if !(ii < nTabList) {
			break
		}
		pTabItem = pTabList + 8 + uintptr((*TWhereLevel)(unsafe.Pointer(pLevel)).FiFrom)*80
		pTab = (*TSrcItem)(unsafe.Pointer(pTabItem)).FpSTab
		iDb = _sqlite3SchemaToIndex(tls, db, (*TTable)(unsafe.Pointer(pTab)).FpSchema)
		pLoop = (*TWhereLevel)(unsafe.Pointer(pLevel)).FpWLoop
		(*TWhereLevel)(unsafe.Pointer(pLevel)).FaddrBrk = _sqlite3VdbeMakeLabel(tls, unsafe.Pointer(pParse))
		if ii == 0 || int32((*(*TSrcItem)(unsafe.Pointer(pTabItem))).Ffg.Fjointype)&8 != 0 {
			(*TWhereLevel)(unsafe.Pointer(pLevel)).FaddrHalt = (*TWhereLevel)(unsafe.Pointer(pLevel)).FaddrBrk
		} else {
			if (*(*TWhereLevel)(unsafe.Pointer(pWInfo + 856 + uintptr(ii-1)*112))).FpRJ != 0 {
				(*TWhereLevel)(unsafe.Pointer(pLevel)).FaddrHalt = (*(*TWhereLevel)(unsafe.Pointer(pWInfo + 856 + uintptr(ii-1)*112))).FaddrBrk
			} else {
				(*TWhereLevel)(unsafe.Pointer(pLevel)).FaddrHalt = (*(*TWhereLevel)(unsafe.Pointer(pWInfo + 856 + uintptr(ii-1)*112))).FaddrHalt
			}
		}
		if (*TTable)(unsafe.Pointer(pTab)).FtabFlags&16384 != 0 || int32((*TTable)(unsafe.Pointer(pTab)).FeTabType) == 2 {
		} else {
			if (*TWhereLoop)(unsafe.Pointer(pLoop)).FwsFlags&1024 != 0 {
				pVTab = _sqlite3GetVTable(tls, db, pTab)
				iCur = (*TSrcItem)(unsafe.Pointer(pTabItem)).FiCursor
				_sqlite3VdbeAddOp4(tls, v, int32(OP_VOpen), iCur, 0, 0, pVTab, -int32(12))
			} else {
				if int32((*TTable)(unsafe.Pointer(pTab)).FeTabType) == 1 {
				} else {
					if (*TWhereLoop)(unsafe.Pointer(pLoop)).FwsFlags&64 == 0 && int32(wctrlFlags)&32 == 0 || int32((*TSrcItem)(unsafe.Pointer(pTabItem)).Ffg.Fjointype)&int32(80) != 0 {
						op = int32(OP_OpenRead)
						if int32((*TWhereInfo)(unsafe.Pointer(pWInfo)).FeOnePass) != ONEPASS_OFF {
							op = int32(OP_OpenWrite)
							*(*int32)(unsafe.Pointer(pWInfo + 40)) = (*TSrcItem)(unsafe.Pointer(pTabItem)).FiCursor
						}
						_sqlite3OpenTable(tls, pParse, (*TSrcItem)(unsafe.Pointer(pTabItem)).FiCursor, iDb, pTab, op)
						if int32((*TWhereInfo)(unsafe.Pointer(pWInfo)).FeOnePass) == ONEPASS_OFF && int32((*TTable)(unsafe.Pointer(pTab)).FnCol) < int32(64) && (*TTable)(unsafe.Pointer(pTab)).FtabFlags&uint32(224) == 0 && (*TWhereLoop)(unsafe.Pointer(pLoop)).FwsFlags&uint32(4210688) == 0 {
							b = (*TSrcItem)(unsafe.Pointer(pTabItem)).FcolUsed
							n = 0
							for {
								if !(b != 0) {
									break
								}
								goto _15
							_15:
								;
								b = b >> 1
								n = n + 1
							}
							_sqlite3VdbeChangeP4(tls, v, -int32(1), uintptr(int64(n)), -int32(3))
						}
						_sqlite3VdbeChangeP5(tls, v, uint16(bFordelete))
						if ii >= 2 && int32((*(*TSrcItem)(unsafe.Pointer(pTabItem))).Ffg.Fjointype)&int32(72) == 0 && (*TWhereLevel)(unsafe.Pointer(pLevel)).FaddrHalt == (*(*TWhereLevel)(unsafe.Pointer(pWInfo + 856))).FaddrHalt {
							_sqlite3VdbeAddOp2(tls, v, int32(OP_IfEmpty), (*TSrcItem)(unsafe.Pointer(pTabItem)).FiCursor, (*TWhereInfo)(unsafe.Pointer(pWInfo)).FiBreak)
						}
					} else {
						_sqlite3TableLock(tls, pParse, iDb, (*TTable)(unsafe.Pointer(pTab)).Ftnum, uint8(0), (*TTable)(unsafe.Pointer(pTab)).FzName)
					}
				}
			}
		}
		if (*TWhereLoop)(unsafe.Pointer(pLoop)).FwsFlags&512 != 0 {
			pIx = (*(*struct {
				FnEq          Tu16
				FnBtm         Tu16
				FnTop         Tu16
				FnDistinctCol Tu16
				FpIndex       uintptr
				FpOrderBy     uintptr
			})(unsafe.Pointer(pLoop + 24))).FpIndex
			op1 = int32(OP_OpenRead)
			if !((*TTable)(unsafe.Pointer(pTab)).FtabFlags&uint32(128) == uint32(0)) && int32(uint32(*(*uint16)(unsafe.Pointer(pIx + 100))&0x3>>0)) == 2 && int32(wctrlFlags)&32 != 0 {
				iIndexCur = (*TWhereLevel)(unsafe.Pointer(pLevel)).FiTabCur
				op1 = 0
			} else {
				if int32((*TWhereInfo)(unsafe.Pointer(pWInfo)).FeOnePass) != ONEPASS_OFF {
					pJ = (*TTable)(unsafe.Pointer((*TSrcItem)(unsafe.Pointer(pTabItem)).FpSTab)).FpIndex
					iIndexCur = iAuxArg
					for pJ != 0 && pJ != pIx {
						iIndexCur = iIndexCur + 1
						pJ = (*TIndex)(unsafe.Pointer(pJ)).FpNext
					}
					op1 = int32(OP_OpenWrite)
					*(*int32)(unsafe.Pointer(pWInfo + 40 + 1*4)) = iIndexCur
				} else {
					if iAuxArg != 0 && int32(wctrlFlags)&32 != 0 {
						iIndexCur = iAuxArg
						op1 = int32(OP_ReopenIdx)
					} else {
						v7 = pParse + 56
						v1 = *(*int32)(unsafe.Pointer(v7))
						*(*int32)(unsafe.Pointer(v7)) = *(*int32)(unsafe.Pointer(v7)) + 1
						iIndexCur = v1
						if int32(uint32(*(*uint16)(unsafe.Pointer(pIx + 100))&0x800>>11)) != 0 && (*Tsqlite3)(unsafe.Pointer(db)).FdbOptFlags&uint32(16777216) == 0 {
							_whereAddIndexedExpr(tls, pParse, pIx, iIndexCur, pTabItem)
						}
						if (*TIndex)(unsafe.Pointer(pIx)).FpPartIdxWhere != 0 && int32((*TSrcItem)(unsafe.Pointer(pTabItem)).Ffg.Fjointype)&16 == 0 {
							_wherePartIdxExpr(tls, pParse, pIx, (*TIndex)(unsafe.Pointer(pIx)).FpPartIdxWhere, nil, iIndexCur, pTabItem)
						}
					}
				}
			}
			(*TWhereLevel)(unsafe.Pointer(pLevel)).FiIdxCur = iIndexCur
			if op1 != 0 {
				_sqlite3VdbeAddOp3(tls, v, op1, iIndexCur, int32((*TIndex)(unsafe.Pointer(pIx)).Ftnum), iDb)
				_sqlite3VdbeSetP4KeyInfo(tls, pParse, pIx)
				if (*TWhereLoop)(unsafe.Pointer(pLoop)).FwsFlags&15 != 0 && (*TWhereLoop)(unsafe.Pointer(pLoop)).FwsFlags&uint32(32770) == 0 && (*TWhereLoop)(unsafe.Pointer(pLoop)).FwsFlags&524288 == 0 && (*TWhereLoop)(unsafe.Pointer(pLoop)).FwsFlags&1048576 == 0 && int32((*TWhereInfo)(unsafe.Pointer(pWInfo)).FwctrlFlags)&1 == 0 && int32((*TWhereInfo)(unsafe.Pointer(pWInfo)).FeDistinct) != 2 {
					_sqlite3VdbeChangeP5(tls, v, uint16(OPFLAG_SEEKEQ))
				}
			}
		}
		if iDb >= 0 {
			_sqlite3CodeVerifySchema(tls, pParse, iDb)
		}
		if v19 = int32((*TSrcItem)(unsafe.Pointer(pTabItem)).Ffg.Fjointype)&16 != 0; v19 {
			v7 = _sqlite3WhereMalloc(tls, pWInfo, uint64(20))
			(*TWhereLevel)(unsafe.Pointer(pLevel)).FpRJ = v7
		}
		if v19 && v7 != 0 {
			pRJ = (*TWhereLevel)(unsafe.Pointer(pLevel)).FpRJ
			bBloomable = 0
			v8 = pParse + 56
			v1 = *(*int32)(unsafe.Pointer(v8))
			*(*int32)(unsafe.Pointer(v8)) = *(*int32)(unsafe.Pointer(v8)) + 1
			(*TWhereRightJoin)(unsafe.Pointer(pRJ)).FiMatch = v1
			v7 = pParse + 60
			*(*int32)(unsafe.Pointer(v7)) = *(*int32)(unsafe.Pointer(v7)) + 1
			v1 = *(*int32)(unsafe.Pointer(v7))
			(*TWhereRightJoin)(unsafe.Pointer(pRJ)).FregReturn = v1
			_sqlite3VdbeAddOp2(tls, v, int32(OP_Null), 0, (*TWhereRightJoin)(unsafe.Pointer(pRJ)).FregReturn)
			if (*TTable)(unsafe.Pointer(pTab)).FtabFlags&128 == 0 {
				_sqlite3VdbeAddOp2(tls, v, int32(OP_OpenEphemeral), (*TWhereRightJoin)(unsafe.Pointer(pRJ)).FiMatch, int32(1))
				bBloomable = int32(1)
				pInfo = _sqlite3KeyInfoAlloc(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, int32(1), 0)
				if pInfo != 0 {
					*(*uintptr)(unsafe.Pointer(pInfo + 32)) = uintptr(0)
					*(*Tu8)(unsafe.Pointer((*TKeyInfo)(unsafe.Pointer(pInfo)).FaSortFlags)) = uint8(0)
					_sqlite3VdbeAppendP4(tls, v, pInfo, -int32(9))
				}
			} else {
				pPk = _sqlite3PrimaryKeyIndex(tls, pTab)
				_sqlite3VdbeAddOp2(tls, v, int32(OP_OpenEphemeral), (*TWhereRightJoin)(unsafe.Pointer(pRJ)).FiMatch, int32((*TIndex)(unsafe.Pointer(pPk)).FnKeyCol))
				_sqlite3VdbeSetP4KeyInfo(tls, pParse, pPk)
				bBloomable = _sqlite3IndexBloomable(tls, pPk, int32((*TIndex)(unsafe.Pointer(pPk)).FnKeyCol))
			}
			if bBloomable != 0 {
				v7 = pParse + 60
				*(*int32)(unsafe.Pointer(v7)) = *(*int32)(unsafe.Pointer(v7)) + 1
				v1 = *(*int32)(unsafe.Pointer(v7))
				(*TWhereRightJoin)(unsafe.Pointer(pRJ)).FregBloom = v1
				_sqlite3VdbeAddOp2(tls, v, int32(OP_Blob), int32(65536), (*TWhereRightJoin)(unsafe.Pointer(pRJ)).FregBloom)
			} else {
				(*TWhereRightJoin)(unsafe.Pointer(pRJ)).FregBloom = 0
			}
			*(*Tu32)(unsafe.Pointer(pLoop + 48)) &= uint32(4294967231)
			(*TWhereInfo)(unsafe.Pointer(pWInfo)).FnOBSat = 0
			(*TWhereInfo)(unsafe.Pointer(pWInfo)).FeDistinct = uint8(WHERE_DISTINCT_UNORDERED)
		}
		goto _14
	_14:
		;
		ii = ii + 1
		pLevel += 112
	}
	(*TWhereInfo)(unsafe.Pointer(pWInfo)).FiTop = _sqlite3VdbeCurrentAddr(tls, v)
	if (*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed != 0 {
		goto whereBeginError
	}
	ii = 0
	for {
		if !(ii < nTabList) {
			break
		}
		if (*TParse)(unsafe.Pointer(pParse)).FnErr != 0 {
			goto whereBeginError
		}
		pLevel = pWInfo + 856 + uintptr(ii)*112
		wsFlags1 = int32((*TWhereLoop)(unsafe.Pointer((*TWhereLevel)(unsafe.Pointer(pLevel)).FpWLoop)).FwsFlags)
		pSrc = pTabList + 8 + uintptr((*TWhereLevel)(unsafe.Pointer(pLevel)).FiFrom)*80
		if int32(*(*uint32)(unsafe.Pointer(pSrc + 24 + 4))&0x20>>5) != 0 {
			iOnce = 0
			pSubq = *(*uintptr)(unsafe.Pointer(pSrc + 72))
			if int32(*(*uint32)(unsafe.Pointer(pSrc + 24 + 4))&0x10>>4) == 0 {
				iOnce = _sqlite3VdbeAddOp0(tls, v, int32(OP_Once))
			} else {
				iOnce = 0
			}
			_sqlite3VdbeAddOp2(tls, v, int32(OP_Gosub), (*TSubquery)(unsafe.Pointer(pSubq)).FregReturn, (*TSubquery)(unsafe.Pointer(pSubq)).FaddrFillSub)
			if iOnce != 0 {
				_sqlite3VdbeJumpHere(tls, v, iOnce)
			}
		}
		if wsFlags1&int32(4210688) != 0 {
			if wsFlags1&16384 != 0 {
				_constructAutomaticIndex(tls, pParse, pWInfo+104, notReady, pLevel)
			} else {
				_sqlite3ConstructBloomFilter(tls, pWInfo, ii, pLevel, notReady)
			}
			if (*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed != 0 {
				goto whereBeginError
			}
		}
		addrExplain = _sqlite3WhereExplainOneScan(tls, pParse, pTabList, pLevel, wctrlFlags)
		(*TWhereLevel)(unsafe.Pointer(pLevel)).FaddrBody = _sqlite3VdbeCurrentAddr(tls, v)
		notReady = _sqlite3WhereCodeOneLoopStart(tls, pParse, v, pWInfo, ii, pLevel, notReady)
		(*TWhereInfo)(unsafe.Pointer(pWInfo)).FiContinue = (*TWhereLevel)(unsafe.Pointer(pLevel)).FaddrCont
		if wsFlags1&8192 == 0 && int32(wctrlFlags)&32 == 0 {
			_ = addrExplain
		}
		goto _26
	_26:
		;
		ii = ii + 1
	}
	(*TWhereInfo)(unsafe.Pointer(pWInfo)).FiEndWhere = _sqlite3VdbeCurrentAddr(tls, v)
	return pWInfo
	goto whereBeginError
whereBeginError:
	;
	if pWInfo != 0 {
		(*TParse)(unsafe.Pointer(pParse)).FnQueryLoop = int16((*TWhereInfo)(unsafe.Pointer(pWInfo)).FsavedNQueryLoop)
		_whereInfoFree(tls, db, pWInfo)
	}
	return uintptr(0)
}

func _sqlite3WindowRewrite(tls *libc.TLS, pParse uintptr, p uintptr) (r int32) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var db, pArgs, pFilter, pGroupBy, pHaving, pMWin, pSort, pSrc, pSub, pSublist, pTab, pTab2, pWhere, pWin, v, v2 uintptr
	var nSave, rc, v1 int32
	var selFlags Tu32
	var _ TWalker
	rc = SQLITE_OK
	if (*TSelect)(unsafe.Pointer(p)).FpWin != 0 && (*TSelect)(unsafe.Pointer(p)).FpPrior == 0 && (*TSelect)(unsafe.Pointer(p)).FselFlags&1048576 == 0 && !(int32((*TParse)(unsafe.Pointer(pParse)).FeParseMode) >= int32(2)) {
		v = _sqlite3GetVdbe(tls, pParse)
		db = (*TParse)(unsafe.Pointer(pParse)).Fdb
		pSub = uintptr(0)
		pSrc = (*TSelect)(unsafe.Pointer(p)).FpSrc
		pWhere = (*TSelect)(unsafe.Pointer(p)).FpWhere
		pGroupBy = (*TSelect)(unsafe.Pointer(p)).FpGroupBy
		pHaving = (*TSelect)(unsafe.Pointer(p)).FpHaving
		pSort = uintptr(0)
		pSublist = uintptr(0)
		pMWin = (*TSelect)(unsafe.Pointer(p)).FpWin
		selFlags = (*TSelect)(unsafe.Pointer(p)).FselFlags
		pTab = _sqlite3DbMallocZero(tls, db, uint64(120))
		if pTab == 0 {
			return _sqlite3ErrorToParser(tls, db, int32(SQLITE_NOMEM))
		}
		_sqlite3AggInfoPersistWalkerInit(tls, bp, pParse)
		_sqlite3WalkSelect(tls, bp, p)
		if (*TSelect)(unsafe.Pointer(p)).FselFlags&8 == 0 {
			(*(*TWalker)(unsafe.Pointer(bp))).FxExprCallback = __ccgo_fp(_disallowAggregatesInOrderByCb)
			(*(*TWalker)(unsafe.Pointer(bp))).FxSelectCallback = uintptr(0)
			_sqlite3WalkExprList(tls, bp, (*TSelect)(unsafe.Pointer(p)).FpOrderBy)
		}
		(*TSelect)(unsafe.Pointer(p)).FpSrc = uintptr(0)
		(*TSelect)(unsafe.Pointer(p)).FpWhere = uintptr(0)
		(*TSelect)(unsafe.Pointer(p)).FpGroupBy = uintptr(0)
		(*TSelect)(unsafe.Pointer(p)).FpHaving = uintptr(0)
		*(*Tu32)(unsafe.Pointer(p + 4)) &= uint32(4294967287)
		*(*Tu32)(unsafe.Pointer(p + 4)) |= uint32(SF_WinRewrite)
		pSort = _exprListAppendList(tls, pParse, uintptr(0), (*TWindow)(unsafe.Pointer(pMWin)).FpPartition, int32(1))
		pSort = _exprListAppendList(tls, pParse, pSort, (*TWindow)(unsafe.Pointer(pMWin)).FpOrderBy, int32(1))
		if pSort != 0 && (*TSelect)(unsafe.Pointer(p)).FpOrderBy != 0 && (*TExprList)(unsafe.Pointer((*TSelect)(unsafe.Pointer(p)).FpOrderBy)).FnExpr <= (*TExprList)(unsafe.Pointer(pSort)).FnExpr {
			nSave = (*TExprList)(unsafe.Pointer(pSort)).FnExpr
			(*TExprList)(unsafe.Pointer(pSort)).FnExpr = (*TExprList)(unsafe.Pointer((*TSelect)(unsafe.Pointer(p)).FpOrderBy)).FnExpr
			if _sqlite3ExprListCompare(tls, pSort, (*TSelect)(unsafe.Pointer(p)).FpOrderBy, -int32(1)) == 0 {
				_sqlite3ExprListDelete(tls, unsafe.Pointer(db), (*TSelect)(unsafe.Pointer(p)).FpOrderBy)
				(*TSelect)(unsafe.Pointer(p)).FpOrderBy = uintptr(0)
			}
			(*TExprList)(unsafe.Pointer(pSort)).FnExpr = nSave
		}
		v2 = pParse + 56
		v1 = *(*int32)(unsafe.Pointer(v2))
		*(*int32)(unsafe.Pointer(v2)) = *(*int32)(unsafe.Pointer(v2)) + 1
		(*TWindow)(unsafe.Pointer(pMWin)).FiEphCsr = v1
		*(*int32)(unsafe.Pointer(pParse + 56)) += int32(3)
		_selectWindowRewriteEList(tls, pParse, pMWin, pSrc, (*TSelect)(unsafe.Pointer(p)).FpEList, pTab, unsafe.Pointer(&pSublist))
		_selectWindowRewriteEList(tls, pParse, pMWin, pSrc, (*TSelect)(unsafe.Pointer(p)).FpOrderBy, pTab, unsafe.Pointer(&pSublist))
		if pSublist != 0 {
			v1 = (*TExprList)(unsafe.Pointer(pSublist)).FnExpr
		} else {
			v1 = 0
		}
		(*TWindow)(unsafe.Pointer(pMWin)).FnBufferCol = v1
		pSublist = _exprListAppendList(tls, pParse, pSublist, (*TWindow)(unsafe.Pointer(pMWin)).FpPartition, 0)
		pSublist = _exprListAppendList(tls, pParse, pSublist, (*TWindow)(unsafe.Pointer(pMWin)).FpOrderBy, 0)
		pWin = pMWin
		for {
			if !(pWin != 0) {
				break
			}
			pArgs = *(*uintptr)(unsafe.Pointer((*TWindow)(unsafe.Pointer(pWin)).FpOwner + 32))
			if (*TFuncDef)(unsafe.Pointer((*TWindow)(unsafe.Pointer(pWin)).FpWFunc)).FfuncFlags&1048576 != 0 {
				_selectWindowRewriteEList(tls, pParse, pMWin, pSrc, pArgs, pTab, unsafe.Pointer(&pSublist))
				if pSublist != 0 {
					v1 = (*TExprList)(unsafe.Pointer(pSublist)).FnExpr
				} else {
					v1 = 0
				}
				(*TWindow)(unsafe.Pointer(pWin)).FiArgCol = v1
				(*TWindow)(unsafe.Pointer(pWin)).FbExprArgs = uint8(1)
			} else {
				if pSublist != 0 {
					v1 = (*TExprList)(unsafe.Pointer(pSublist)).FnExpr
				} else {
					v1 = 0
				}
				(*TWindow)(unsafe.Pointer(pWin)).FiArgCol = v1
				pSublist = _exprListAppendList(tls, pParse, pSublist, pArgs, 0)
			}
			if (*TWindow)(unsafe.Pointer(pWin)).FpFilter != 0 {
				pFilter = _sqlite3ExprDup(tls, db, (*TWindow)(unsafe.Pointer(pWin)).FpFilter, 0)
				pSublist = _sqlite3ExprListAppend(tls, pParse, pSublist, pFilter)
			}
			v2 = pParse + 60
			*(*int32)(unsafe.Pointer(v2)) = *(*int32)(unsafe.Pointer(v2)) + 1
			v1 = *(*int32)(unsafe.Pointer(v2))
			(*TWindow)(unsafe.Pointer(pWin)).FregAccum = v1
			v2 = pParse + 60
			*(*int32)(unsafe.Pointer(v2)) = *(*int32)(unsafe.Pointer(v2)) + 1
			v1 = *(*int32)(unsafe.Pointer(v2))
			(*TWindow)(unsafe.Pointer(pWin)).FregResult = v1
			_sqlite3VdbeAddOp2(tls, v, int32(OP_Null), 0, (*TWindow)(unsafe.Pointer(pWin)).FregAccum)
			goto _4
		_4:
			;
			pWin = (*TWindow)(unsafe.Pointer(pWin)).FpNextWin
		}
		if pSublist == 0 {
			pSublist = _sqlite3ExprListAppend(tls, pParse, uintptr(0), _sqlite3ExprInt32(tls, db, 0))
		}
		pSub = _sqlite3SelectNew(tls, pParse, pSublist, pSrc, pWhere, pGroupBy, pHaving, pSort, uint32(0), uintptr(0))
		(*TSelect)(unsafe.Pointer(p)).FpSrc = _sqlite3SrcListAppend(tls, pParse, uintptr(0), uintptr(0), uintptr(0))
		if (*TSelect)(unsafe.Pointer(p)).FpSrc == 0 {
			_sqlite3SelectDelete(tls, unsafe.Pointer(db), pSub)
		} else {
			if _sqlite3SrcItemAttachSubquery(tls, pParse, (*TSelect)(unsafe.Pointer(p)).FpSrc+8, pSub, 0) != 0 {
				libc.SetBitFieldPtr32Uint32((*TSelect)(unsafe.Pointer(p)).FpSrc+8+24+4, uint32(1), 4, 0x10)
				_sqlite3SrcListAssignCursors(tls, pParse, (*TSelect)(unsafe.Pointer(p)).FpSrc)
				*(*Tu32)(unsafe.Pointer(pSub + 4)) |= uint32(134217792)
				pTab2 = _sqlite3ResultSetOfSelect(tls, pParse, pSub, int8(SQLITE_AFF_NONE))
				*(*Tu32)(unsafe.Pointer(pSub + 4)) |= selFlags & 8
				if pTab2 == 0 {
					rc = int32(SQLITE_NOMEM)
				} else {
					libc.X__builtin___memcpy_chk(tls, pTab, pTab2, uint64(120), ^t__predefined_size_t(0))
					*(*Tu32)(unsafe.Pointer(pTab + 48)) |= uint32(TF_Ephemeral)
					(*(*TSrcItem)(unsafe.Pointer((*TSelect)(unsafe.Pointer(p)).FpSrc + 8))).FpSTab = pTab
					pTab = pTab2
					*(*[48]byte)(unsafe.Pointer(bp)) = [48]byte{}
					(*(*TWalker)(unsafe.Pointer(bp))).FxExprCallback = __ccgo_fp(_sqlite3WindowExtraAggFuncDepth)
					(*(*TWalker)(unsafe.Pointer(bp))).FxSelectCallback = __ccgo_fp(_sqlite3WalkerDepthIncrease)
					(*(*TWalker)(unsafe.Pointer(bp))).FxSelectCallback2 = __ccgo_fp(_sqlite3WalkerDepthDecrease)
					_sqlite3WalkSelect(tls, bp, pSub)
				}
			}
		}
		if (*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed != 0 {
			rc = int32(SQLITE_NOMEM)
		}
		_sqlite3ParserAddCleanup(tls, pParse, __ccgo_fp(callback_sqlite3DbFree()), pTab)
	}
	return rc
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
			*(*uintptr)(unsafe.Pointer(pzErr)) = Xsqlite3_mprintf(tls, __ccgo_ts+13877, libc.VaList(bp+8, *(*uintptr)(unsafe.Pointer(argv + 3*8))))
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
		libc.X__builtin___memset_chk(tls, (*TStatPage)(unsafe.Pointer(p)).FaCell, 0, uint64((*TStatPage)(unsafe.Pointer(p)).FnCell+int32(1))*32, ^t__predefined_size_t(0))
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

func _substExpr(tls *libc.TLS, pSubst unsafe.Pointer, pExpr uintptr) (r uintptr) {
	bp := tls.Alloc(80)
	defer tls.Free(80)
	var db, pColl, pCopy, pNat, pNew, pWin, v1 uintptr
	var iColumn int32
	var _ TExpr
	if pExpr == 0 {
		return uintptr(0)
	}
	if (*TExpr)(unsafe.Pointer(pExpr)).Fflags&uint32(3) != 0 && *(*int32)(unsafe.Pointer(pExpr + 52)) == *(*int32)(unsafe.Add(pSubst, 8)) {
		*(*int32)(unsafe.Pointer(pExpr + 52)) = *(*int32)(unsafe.Add(pSubst, 12))
	}
	if int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 168 && (*TExpr)(unsafe.Pointer(pExpr)).FiTable == *(*int32)(unsafe.Add(pSubst, 8)) && !((*TExpr)(unsafe.Pointer(pExpr)).Fflags&uint32(32) != uint32(0)) {
		iColumn = int32((*TExpr)(unsafe.Pointer(pExpr)).FiColumn)
		pCopy = (*(*TExprList_item)(unsafe.Pointer(*(*uintptr)(unsafe.Add(pSubst, 24)) + 8 + uintptr(iColumn)*32))).FpExpr
		if _sqlite3ExprIsVector(tls, pCopy) != 0 {
			_sqlite3VectorErrorMsg(tls, *(*uintptr)(pSubst), pCopy)
		} else {
			db = (*TParse)(unsafe.Pointer(*(*uintptr)(pSubst))).Fdb
			if *(*int32)(unsafe.Add(pSubst, 16)) != 0 && (int32((*TExpr)(unsafe.Pointer(pCopy)).Fop) != 168 || (*TExpr)(unsafe.Pointer(pCopy)).FiTable != *(*int32)(unsafe.Add(pSubst, 12))) {
				*(*[72]byte)(unsafe.Pointer(bp)) = [72]byte{}
				(*(*TExpr)(unsafe.Pointer(bp))).Fop = uint8(TK_IF_NULL_ROW)
				(*(*TExpr)(unsafe.Pointer(bp))).FpLeft = pCopy
				(*(*TExpr)(unsafe.Pointer(bp))).FiTable = *(*int32)(unsafe.Add(pSubst, 12))
				(*(*TExpr)(unsafe.Pointer(bp))).FiColumn = int16(-int32(99))
				(*(*TExpr)(unsafe.Pointer(bp))).Fflags = uint32(EP_IfNullRow)
				pCopy = bp
			}
			pNew = _sqlite3ExprDup(tls, db, pCopy, 0)
			if (*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed != 0 {
				_sqlite3ExprDelete(tls, unsafe.Pointer(db), pNew)
				return pExpr
			}
			if *(*int32)(unsafe.Add(pSubst, 16)) != 0 {
				*(*Tu32)(unsafe.Pointer(pNew + 4)) |= uint32(2097152)
			}
			if int32((*TExpr)(unsafe.Pointer(pNew)).Fop) == 171 {
				*(*int32)(unsafe.Pointer(&(*TExpr)(unsafe.Pointer(pNew)).Fu)) = _sqlite3ExprTruthValue(tls, pNew)
				(*TExpr)(unsafe.Pointer(pNew)).Fop = uint8(TK_INTEGER)
				*(*Tu32)(unsafe.Pointer(pNew + 4)) |= uint32(2048)
			}
			pNat = _sqlite3ExprCollSeq(tls, *(*uintptr)(pSubst), pNew)
			pColl = _sqlite3ExprCollSeq(tls, *(*uintptr)(pSubst), (*(*TExprList_item)(unsafe.Pointer(*(*uintptr)(unsafe.Add(pSubst, 32)) + 8 + uintptr(iColumn)*32))).FpExpr)
			if pNat != pColl || int32((*TExpr)(unsafe.Pointer(pNew)).Fop) != 168 && int32((*TExpr)(unsafe.Pointer(pNew)).Fop) != 114 {
				if pColl != 0 {
					v1 = (*TCollSeq)(unsafe.Pointer(pColl)).FzName
				} else {
					v1 = __ccgo_ts + 5643
				}
				pNew = _sqlite3ExprAddCollateString(tls, *(*uintptr)(pSubst), pNew, v1)
			}
			*(*Tu32)(unsafe.Pointer(pNew + 4)) &= uint32(4294966783)
			if (*TExpr)(unsafe.Pointer(pExpr)).Fflags&uint32(3) != 0 {
				_sqlite3SetJoinExpr(tls, pNew, *(*int32)(unsafe.Pointer(pExpr + 52)), (*TExpr)(unsafe.Pointer(pExpr)).Fflags&uint32(3))
			}
			_sqlite3ExprDelete(tls, unsafe.Pointer(db), pExpr)
			pExpr = pNew
		}
	} else {
		if int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 179 && (*TExpr)(unsafe.Pointer(pExpr)).FiTable == *(*int32)(unsafe.Add(pSubst, 8)) {
			(*TExpr)(unsafe.Pointer(pExpr)).FiTable = *(*int32)(unsafe.Add(pSubst, 12))
		}
		if int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 169 && int32((*TExpr)(unsafe.Pointer(pExpr)).Fop2) >= *(*int32)(unsafe.Add(pSubst, 20)) {
			(*TExpr)(unsafe.Pointer(pExpr)).Fop2 = (*TExpr)(unsafe.Pointer(pExpr)).Fop2 - 1
		}
		(*TExpr)(unsafe.Pointer(pExpr)).FpLeft = _substExpr(tls, pSubst, (*TExpr)(unsafe.Pointer(pExpr)).FpLeft)
		(*TExpr)(unsafe.Pointer(pExpr)).FpRight = _substExpr(tls, pSubst, (*TExpr)(unsafe.Pointer(pExpr)).FpRight)
		if (*TExpr)(unsafe.Pointer(pExpr)).Fflags&4096 != 0 {
			_substSelect(tls, pSubst, *(*uintptr)(unsafe.Pointer(pExpr + 32)), int32(1))
		} else {
			_substExprList(tls, pSubst, *(*uintptr)(unsafe.Pointer(pExpr + 32)))
		}
		if (*TExpr)(unsafe.Pointer(pExpr)).Fflags&uint32(16777216) != 0 {
			pWin = *(*uintptr)(unsafe.Pointer(pExpr + 64))
			(*TWindow)(unsafe.Pointer(pWin)).FpFilter = _substExpr(tls, pSubst, (*TWindow)(unsafe.Pointer(pWin)).FpFilter)
			_substExprList(tls, pSubst, (*TWindow)(unsafe.Pointer(pWin)).FpPartition)
			_substExprList(tls, pSubst, (*TWindow)(unsafe.Pointer(pWin)).FpOrderBy)
		}
	}
	return pExpr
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
		libc.X__builtin___memcpy_chk(tls, *(*uintptr)(unsafe.Pointer(p + 8)), t.Fz, uint64(t.Fn), ^t__predefined_size_t(0))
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
	zNeg = __ccgo_ts + 1730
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
				zNeg = __ccgo_ts + 5631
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
				zVal = _sqlite3MPrintf(tls, db, __ccgo_ts+5633, libc.VaList(bp+16, zNeg, *(*uintptr)(unsafe.Pointer(pExpr + 8))))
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
		_sqlite3ErrorMsg(tls, unsafe.Pointer(*(*uintptr)(pCtx)), __ccgo_ts+3958, libc.VaList(bp+56, Xsqlite3_value_text(tls, pVal)))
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
		libc.X__builtin___memcpy_chk(tls, (*TPmaReader)(unsafe.Pointer(p)).FaAlloc, (*TPmaReader)(unsafe.Pointer(p)).FaBuffer+uintptr(iBuf), uint64(nAvail), ^t__predefined_size_t(0))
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
			libc.X__builtin___memcpy_chk(tls, (*TPmaReader)(unsafe.Pointer(p)).FaAlloc+uintptr(nByte-nRem), aNext, uint64(nCopy), ^t__predefined_size_t(0))
			nRem = nRem - nCopy
		}
		*(*uintptr)(ppOut) = (*TPmaReader)(unsafe.Pointer(p)).FaAlloc
	}
	return SQLITE_OK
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
				Xsqlite3_log(tls, int32(SQLITE_WARNING), __ccgo_ts+24584, 0)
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
	libc.X__builtin___memset_chk(tls, pUsage, 0, uint64(8)*uint64(nConstraint), ^t__predefined_size_t(0))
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
	libc.X__builtin___memset_chk(tls, (*TWhereLoop)(unsafe.Pointer(pNew)).FaLTerm, 0, uint64(8)*uint64(nConstraint), ^t__predefined_size_t(0))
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
				_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+24558, libc.VaList(bp+8, (*TTable)(unsafe.Pointer((*TSrcItem)(unsafe.Pointer(pSrc)).FpSTab)).FzName))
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
			_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+24558, libc.VaList(bp+8, (*TTable)(unsafe.Pointer((*TSrcItem)(unsafe.Pointer(pSrc)).FpSTab)).FzName))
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

func _whereOrMove(tls *libc.TLS, pDest uintptr, pSrc uintptr) {
	(*TWhereOrSet)(unsafe.Pointer(pDest)).Fn = (*TWhereOrSet)(unsafe.Pointer(pSrc)).Fn
	libc.X__builtin___memcpy_chk(tls, pDest+8, pSrc+8, uint64((*TWhereOrSet)(unsafe.Pointer(pDest)).Fn)*16, ^t__predefined_size_t(0))
}

func _wherePathSolver(tls *libc.TLS, pWInfo uintptr, nRowEst TLogEst) (r int32) {
	var aFrom, aSortCost, aTo, pFrom, pLevel, pParse, pSpace, pTo, pWLoop, pX, v11 uintptr
	var iLoop, ii, jj, mxChoice, mxI, nFrom, nLoop, nOrder, nOrderBy, nSpace, nTo, rc, rc1, v2 int32
	var isOrdered Ti8
	var m, maskNew, notUsed, revMask, revMask1 TBitmask
	var mxCost, mxUnsort, nOut, rCost, rUnsort TLogEst
	var wsFlags Tu32
	mxI = 0
	mxCost = 0
	mxUnsort = 0
	aSortCost = uintptr(0)
	pParse = (*TWhereInfo)(unsafe.Pointer(pWInfo)).FpParse
	nLoop = int32((*TWhereInfo)(unsafe.Pointer(pWInfo)).FnLevel)
	if nLoop <= 1 {
		mxChoice = int32(1)
	} else {
		if nLoop == 2 {
			mxChoice = int32(5)
		} else {
			if (*TParse)(unsafe.Pointer(pParse)).FnErr != 0 {
				mxChoice = int32(1)
			} else {
				mxChoice = _computeMxChoice(tls, pWInfo)
			}
		}
	}
	if (*TWhereInfo)(unsafe.Pointer(pWInfo)).FpOrderBy == 0 || int32(nRowEst) == 0 {
		nOrderBy = 0
	} else {
		nOrderBy = (*TExprList)(unsafe.Pointer((*TWhereInfo)(unsafe.Pointer(pWInfo)).FpOrderBy)).FnExpr
	}
	nSpace = int32((uint64(32) + uint64(8)*uint64(nLoop)) * uint64(mxChoice) * 2)
	nSpace = int32(uint64(nSpace) + uint64(2)*uint64(nOrderBy))
	pSpace = _sqlite3DbMallocRawNN(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, uint64(nSpace))
	if pSpace == 0 {
		return int32(SQLITE_NOMEM)
	}
	aTo = pSpace
	aFrom = aTo + uintptr(mxChoice)*32
	*(*[32]byte)(unsafe.Pointer(aFrom)) = [32]byte{}
	pX = aFrom + uintptr(mxChoice)*32
	ii = mxChoice * 2
	pFrom = aTo
	for {
		if !(ii > 0) {
			break
		}
		(*TWherePath)(unsafe.Pointer(pFrom)).FaLoop = pX
		goto _1
	_1:
		;
		ii = ii - 1
		pFrom += 32
		pX = pX + uintptr(nLoop)*8
	}
	if nOrderBy != 0 {
		aSortCost = pX
		libc.X__builtin___memset_chk(tls, aSortCost, 0, uint64(2)*uint64(nOrderBy), ^t__predefined_size_t(0))
	}
	if int32((*TParse)(unsafe.Pointer(pParse)).FnQueryLoop) < 48 {
		v2 = int32((*TParse)(unsafe.Pointer(pParse)).FnQueryLoop)
	} else {
		v2 = int32(48)
	}
	(*(*TWherePath)(unsafe.Pointer(aFrom))).FnRow = int16(v2)
	nFrom = int32(1)
	if nOrderBy != 0 {
		if nLoop > 0 {
			v2 = -int32(1)
		} else {
			v2 = nOrderBy
		}
		(*(*TWherePath)(unsafe.Pointer(aFrom))).FisOrdered = int8(v2)
	}
	iLoop = 0
	for {
		if !(iLoop < nLoop) {
			break
		}
		nTo = 0
		ii = 0
		pFrom = aFrom
		for {
			if !(ii < nFrom) {
				break
			}
			pWLoop = (*TWhereInfo)(unsafe.Pointer(pWInfo)).FpLoops
			for {
				if !(pWLoop != 0) {
					break
				}
				if (*TWhereLoop)(unsafe.Pointer(pWLoop)).Fprereq & ^(*TWherePath)(unsafe.Pointer(pFrom)).FmaskLoop != 0 {
					goto _6
				}
				if (*TWhereLoop)(unsafe.Pointer(pWLoop)).FmaskSelf&(*TWherePath)(unsafe.Pointer(pFrom)).FmaskLoop != 0 {
					goto _6
				}
				if (*TWhereLoop)(unsafe.Pointer(pWLoop)).FwsFlags&16384 != 0 && int32((*TWherePath)(unsafe.Pointer(pFrom)).FnRow) < 3 {
					goto _6
				}
				rUnsort = int16(int32((*TWhereLoop)(unsafe.Pointer(pWLoop)).FrRun) + int32((*TWherePath)(unsafe.Pointer(pFrom)).FnRow))
				if (*TWhereLoop)(unsafe.Pointer(pWLoop)).FrSetup != 0 {
					rUnsort = _sqlite3LogEstAdd(tls, (*TWhereLoop)(unsafe.Pointer(pWLoop)).FrSetup, rUnsort)
				}
				rUnsort = _sqlite3LogEstAdd(tls, rUnsort, (*TWherePath)(unsafe.Pointer(pFrom)).FrUnsort)
				nOut = int16(int32((*TWherePath)(unsafe.Pointer(pFrom)).FnRow) + int32((*TWhereLoop)(unsafe.Pointer(pWLoop)).FnOut))
				maskNew = (*TWherePath)(unsafe.Pointer(pFrom)).FmaskLoop | (*TWhereLoop)(unsafe.Pointer(pWLoop)).FmaskSelf
				isOrdered = (*TWherePath)(unsafe.Pointer(pFrom)).FisOrdered
				if int32(isOrdered) < 0 {
					revMask = uint64(0)
					isOrdered = _wherePathSatisfiesOrderBy(tls, pWInfo, (*TWhereInfo)(unsafe.Pointer(pWInfo)).FpOrderBy, pFrom, (*TWhereInfo)(unsafe.Pointer(pWInfo)).FwctrlFlags, uint16(iLoop), pWLoop, unsafe.Pointer(&revMask))
				} else {
					revMask = (*TWherePath)(unsafe.Pointer(pFrom)).FrevLoop
				}
				if int32(isOrdered) >= 0 && int32(isOrdered) < nOrderBy {
					if int32(*(*TLogEst)(unsafe.Pointer(aSortCost + uintptr(isOrdered)*2))) == 0 {
						*(*TLogEst)(unsafe.Pointer(aSortCost + uintptr(isOrdered)*2)) = _whereSortingCost(tls, pWInfo, nRowEst, nOrderBy, int32(isOrdered))
					}
					rCost = int16(int32(_sqlite3LogEstAdd(tls, rUnsort, *(*TLogEst)(unsafe.Pointer(aSortCost + uintptr(isOrdered)*2)))) + 3)
				} else {
					rCost = rUnsort
					rUnsort = int16(int32(rUnsort) - int32(2))
				}
				jj = 0
				pTo = aTo
				for {
					if !(jj < nTo) {
						break
					}
					if (*TWherePath)(unsafe.Pointer(pTo)).FmaskLoop == maskNew && ((int32((*TWherePath)(unsafe.Pointer(pTo)).FisOrdered)^int32(isOrdered))&128 == 0 || iLoop == nLoop-1) {
						break
					}
					goto _7
				_7:
					;
					jj = jj + 1
					pTo += 32
				}
				if jj >= nTo {
					if nTo >= mxChoice && (int32(rCost) > int32(mxCost) || int32(rCost) == int32(mxCost) && int32(rUnsort) >= int32(mxUnsort)) {
						goto _6
					}
					if nTo < mxChoice {
						v2 = nTo
						nTo = nTo + 1
						jj = v2
					} else {
						jj = mxI
					}
					pTo = aTo + uintptr(jj)*32
				} else {
					if int32((*TWherePath)(unsafe.Pointer(pTo)).FrCost) < int32(rCost) || int32((*TWherePath)(unsafe.Pointer(pTo)).FrCost) == int32(rCost) && int32((*TWherePath)(unsafe.Pointer(pTo)).FnRow) < int32(nOut) || int32((*TWherePath)(unsafe.Pointer(pTo)).FrCost) == int32(rCost) && int32((*TWherePath)(unsafe.Pointer(pTo)).FnRow) == int32(nOut) && int32((*TWherePath)(unsafe.Pointer(pTo)).FrUnsort) < int32(rUnsort) || int32((*TWherePath)(unsafe.Pointer(pTo)).FrCost) == int32(rCost) && int32((*TWherePath)(unsafe.Pointer(pTo)).FnRow) == int32(nOut) && int32((*TWherePath)(unsafe.Pointer(pTo)).FrUnsort) == int32(rUnsort) && _whereLoopIsNoBetter(tls, pWLoop, *(*uintptr)(unsafe.Pointer((*TWherePath)(unsafe.Pointer(pTo)).FaLoop + uintptr(iLoop)*8))) != 0 {
						goto _6
					}
				}
				(*TWherePath)(unsafe.Pointer(pTo)).FmaskLoop = (*TWherePath)(unsafe.Pointer(pFrom)).FmaskLoop | (*TWhereLoop)(unsafe.Pointer(pWLoop)).FmaskSelf
				(*TWherePath)(unsafe.Pointer(pTo)).FrevLoop = revMask
				(*TWherePath)(unsafe.Pointer(pTo)).FnRow = nOut
				(*TWherePath)(unsafe.Pointer(pTo)).FrCost = rCost
				(*TWherePath)(unsafe.Pointer(pTo)).FrUnsort = rUnsort
				(*TWherePath)(unsafe.Pointer(pTo)).FisOrdered = isOrdered
				libc.X__builtin___memcpy_chk(tls, (*TWherePath)(unsafe.Pointer(pTo)).FaLoop, (*TWherePath)(unsafe.Pointer(pFrom)).FaLoop, uint64(8)*uint64(iLoop), ^t__predefined_size_t(0))
				*(*uintptr)(unsafe.Pointer((*TWherePath)(unsafe.Pointer(pTo)).FaLoop + uintptr(iLoop)*8)) = pWLoop
				if nTo >= mxChoice {
					mxI = 0
					mxCost = (*(*TWherePath)(unsafe.Pointer(aTo))).FrCost
					mxUnsort = (*(*TWherePath)(unsafe.Pointer(aTo))).FnRow
					jj = int32(1)
					pTo = aTo + 1*32
					for {
						if !(jj < mxChoice) {
							break
						}
						if int32((*TWherePath)(unsafe.Pointer(pTo)).FrCost) > int32(mxCost) || int32((*TWherePath)(unsafe.Pointer(pTo)).FrCost) == int32(mxCost) && int32((*TWherePath)(unsafe.Pointer(pTo)).FrUnsort) > int32(mxUnsort) {
							mxCost = (*TWherePath)(unsafe.Pointer(pTo)).FrCost
							mxUnsort = (*TWherePath)(unsafe.Pointer(pTo)).FrUnsort
							mxI = jj
						}
						goto _9
					_9:
						;
						jj = jj + 1
						pTo += 32
					}
				}
				goto _6
			_6:
				;
				pWLoop = (*TWhereLoop)(unsafe.Pointer(pWLoop)).FpNextLoop
			}
			goto _5
		_5:
			;
			ii = ii + 1
			pFrom += 32
		}
		pFrom = aTo
		aTo = aFrom
		aFrom = pFrom
		nFrom = nTo
		goto _4
	_4:
		;
		iLoop = iLoop + 1
	}
	if nFrom == 0 {
		_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+24619, 0)
		_sqlite3DbFreeNN(tls, unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb), pSpace)
		return int32(SQLITE_ERROR)
	}
	pFrom = aFrom
	iLoop = 0
	for {
		if !(iLoop < nLoop) {
			break
		}
		pLevel = pWInfo + 856 + uintptr(iLoop)*112
		v11 = *(*uintptr)(unsafe.Pointer((*TWherePath)(unsafe.Pointer(pFrom)).FaLoop + uintptr(iLoop)*8))
		pWLoop = v11
		(*TWhereLevel)(unsafe.Pointer(pLevel)).FpWLoop = v11
		(*TWhereLevel)(unsafe.Pointer(pLevel)).FiFrom = (*TWhereLoop)(unsafe.Pointer(pWLoop)).FiTab
		(*TWhereLevel)(unsafe.Pointer(pLevel)).FiTabCur = (*(*TSrcItem)(unsafe.Pointer((*TWhereInfo)(unsafe.Pointer(pWInfo)).FpTabList + 8 + uintptr((*TWhereLevel)(unsafe.Pointer(pLevel)).FiFrom)*80))).FiCursor
		goto _10
	_10:
		;
		iLoop = iLoop + 1
	}
	if int32((*TWhereInfo)(unsafe.Pointer(pWInfo)).FwctrlFlags)&256 != 0 && int32((*TWhereInfo)(unsafe.Pointer(pWInfo)).FwctrlFlags)&128 == 0 && int32((*TWhereInfo)(unsafe.Pointer(pWInfo)).FeDistinct) == WHERE_DISTINCT_NOOP && nRowEst != 0 {
		rc = int32(_wherePathSatisfiesOrderBy(tls, pWInfo, (*TWhereInfo)(unsafe.Pointer(pWInfo)).FpResultSet, pFrom, uint16(WHERE_DISTINCTBY), uint16(nLoop-1), *(*uintptr)(unsafe.Pointer((*TWherePath)(unsafe.Pointer(pFrom)).FaLoop + uintptr(nLoop-1)*8)), unsafe.Pointer(&notUsed)))
		if rc == (*TExprList)(unsafe.Pointer((*TWhereInfo)(unsafe.Pointer(pWInfo)).FpResultSet)).FnExpr {
			(*TWhereInfo)(unsafe.Pointer(pWInfo)).FeDistinct = uint8(WHERE_DISTINCT_ORDERED)
		}
	}
	libc.SetBitFieldPtr8Uint32(pWInfo+68, uint32(0), 2, 0x4)
	if (*TWhereInfo)(unsafe.Pointer(pWInfo)).FpOrderBy != 0 {
		(*TWhereInfo)(unsafe.Pointer(pWInfo)).FnOBSat = (*TWherePath)(unsafe.Pointer(pFrom)).FisOrdered
		if int32((*TWhereInfo)(unsafe.Pointer(pWInfo)).FwctrlFlags)&128 != 0 {
			if int32((*TWherePath)(unsafe.Pointer(pFrom)).FisOrdered) == (*TExprList)(unsafe.Pointer((*TWhereInfo)(unsafe.Pointer(pWInfo)).FpOrderBy)).FnExpr {
				(*TWhereInfo)(unsafe.Pointer(pWInfo)).FeDistinct = uint8(WHERE_DISTINCT_ORDERED)
			}
		} else {
			(*TWhereInfo)(unsafe.Pointer(pWInfo)).FrevMask = (*TWherePath)(unsafe.Pointer(pFrom)).FrevLoop
			if int32((*TWhereInfo)(unsafe.Pointer(pWInfo)).FnOBSat) <= 0 {
				(*TWhereInfo)(unsafe.Pointer(pWInfo)).FnOBSat = 0
				if nLoop > 0 {
					wsFlags = (*TWhereLoop)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer((*TWherePath)(unsafe.Pointer(pFrom)).FaLoop + uintptr(nLoop-1)*8)))).FwsFlags
					if wsFlags&4096 == 0 && wsFlags&uint32(260) != uint32(260) {
						m = uint64(0)
						rc1 = int32(_wherePathSatisfiesOrderBy(tls, pWInfo, (*TWhereInfo)(unsafe.Pointer(pWInfo)).FpOrderBy, pFrom, uint16(WHERE_ORDERBY_LIMIT), uint16(nLoop-1), *(*uintptr)(unsafe.Pointer((*TWherePath)(unsafe.Pointer(pFrom)).FaLoop + uintptr(nLoop-1)*8)), unsafe.Pointer(&m)))
						if rc1 == (*TExprList)(unsafe.Pointer((*TWhereInfo)(unsafe.Pointer(pWInfo)).FpOrderBy)).FnExpr {
							libc.SetBitFieldPtr8Uint32(pWInfo+68, uint32(1), 2, 0x4)
							(*TWhereInfo)(unsafe.Pointer(pWInfo)).FrevMask = m
						}
					}
				}
			} else {
				if nLoop != 0 && int32((*TWhereInfo)(unsafe.Pointer(pWInfo)).FnOBSat) == 1 && int32((*TWhereInfo)(unsafe.Pointer(pWInfo)).FwctrlFlags)&int32(3) != 0 {
					libc.SetBitFieldPtr8Uint32(pWInfo+68, uint32(1), 2, 0x4)
				}
			}
		}
		if int32((*TWhereInfo)(unsafe.Pointer(pWInfo)).FwctrlFlags)&512 != 0 && int32((*TWhereInfo)(unsafe.Pointer(pWInfo)).FnOBSat) == (*TExprList)(unsafe.Pointer((*TWhereInfo)(unsafe.Pointer(pWInfo)).FpOrderBy)).FnExpr && nLoop > 0 {
			revMask1 = uint64(0)
			nOrder = int32(_wherePathSatisfiesOrderBy(tls, pWInfo, (*TWhereInfo)(unsafe.Pointer(pWInfo)).FpOrderBy, pFrom, uint16(0), uint16(nLoop-1), *(*uintptr)(unsafe.Pointer((*TWherePath)(unsafe.Pointer(pFrom)).FaLoop + uintptr(nLoop-1)*8)), unsafe.Pointer(&revMask1)))
			if nOrder == (*TExprList)(unsafe.Pointer((*TWhereInfo)(unsafe.Pointer(pWInfo)).FpOrderBy)).FnExpr {
				libc.SetBitFieldPtr8Uint32(pWInfo+68, uint32(1), 3, 0x8)
				(*TWhereInfo)(unsafe.Pointer(pWInfo)).FrevMask = revMask1
			}
		}
	}
	(*TWhereInfo)(unsafe.Pointer(pWInfo)).FnRowOut = (*TWherePath)(unsafe.Pointer(pFrom)).FnRow
	_sqlite3DbFreeNN(tls, unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb), pSpace)
	return SQLITE_OK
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
		_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+1700, 0)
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

func _unhexFunc(tls *libc.TLS, pCtx uintptr, argc int32, argv uintptr) {
	var c, d, v2 Tu8
	var ch Tu32
	var nHex, nPass int32
	var p, pBlob, zHex, zPass, v1 uintptr
	var v3 uint32
	zPass = __ccgo_ts + 1730
	nPass = 0
	zHex = Xsqlite3_value_text(tls, *(*uintptr)(unsafe.Pointer(argv)))
	nHex = Xsqlite3_value_bytes(tls, *(*uintptr)(unsafe.Pointer(argv)))
	pBlob = uintptr(0)
	p = uintptr(0)
	if argc == 2 {
		zPass = Xsqlite3_value_text(tls, *(*uintptr)(unsafe.Pointer(argv + 1*8)))
		nPass = Xsqlite3_value_bytes(tls, *(*uintptr)(unsafe.Pointer(argv + 1*8)))
	}
	if !(zHex != 0) || !(zPass != 0) {
		return
	}
	v1 = _contextMalloc(tls, pCtx, int64(nHex/2+1))
	pBlob = v1
	p = v1
	if pBlob != 0 {
		for {
			v2 = *(*Tu8)(unsafe.Pointer(zHex))
			c = v2
			if !(int32(v2) != 0x00) {
				break
			}
			for !(int32(_sqlite3CtypeMap[c])&int32(8) != 0) {
				if int32(*(*Tu8)(unsafe.Pointer(zHex))) < 128 {
					v1 = zHex
					zHex = zHex + 1
					v3 = uint32(*(*Tu8)(unsafe.Pointer(v1)))
				} else {
					v3 = _sqlite3Utf8Read(tls, unsafe.Pointer(&zHex))
				}
				ch = v3
				if !(_strContainsChar(tls, zPass, nPass, ch) != 0) {
					goto unhex_null
				}
				c = *(*Tu8)(unsafe.Pointer(zHex))
				if int32(c) == 0x00 {
					goto unhex_done
				}
			}
			zHex = zHex + 1
			v1 = zHex
			zHex = zHex + 1
			d = *(*Tu8)(unsafe.Pointer(v1))
			if !(int32(_sqlite3CtypeMap[d])&int32(8) != 0) {
				goto unhex_null
			}
			v1 = p
			p = p + 1
			*(*Tu8)(unsafe.Pointer(v1)) = uint8(int32(_sqlite3HexToInt(tls, int32(c)))<<4 | int32(_sqlite3HexToInt(tls, int32(d))))
		}
	}
	goto unhex_done
unhex_done:
	;
	Xsqlite3_result_blob(tls, pCtx, pBlob, int32(int64(p)-int64(pBlob)), __ccgo_fp(callbackXsqlite3_free()))
	return
	goto unhex_null
unhex_null:
	;
	Xsqlite3_free(tls, pBlob)
	return
}

func _isLikeOrGlob(tls *libc.TLS, pParse uintptr, pExpr uintptr, ppPrefix unsafe.Pointer, pisComplete unsafe.Pointer, pnoCase unsafe.Pointer) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var c, v1 Tu8
	var cnt, iCol, iFrom, iTo, isNum, op, r1, rc, v3 int32
	var db, pLeft, pList, pPrefix, pReprepare, pRight, pVal, v, z, z2, zNew uintptr
	var rDummy float64
	var _ [4]Tu8
	z = uintptr(0)
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	pVal = uintptr(0)
	if !(_sqlite3IsLikeFunction(tls, db, pExpr, pnoCase, bp) != 0) {
		return 0
	}
	pList = *(*uintptr)(unsafe.Pointer(pExpr + 32))
	pLeft = (*(*TExprList_item)(unsafe.Pointer(pList + 8 + 1*32))).FpExpr
	pRight = _sqlite3ExprSkipCollate(tls, (*(*TExprList_item)(unsafe.Pointer(pList + 8))).FpExpr)
	op = int32((*TExpr)(unsafe.Pointer(pRight)).Fop)
	if op == 157 && (*Tsqlite3)(unsafe.Pointer(db)).Fflags&8388608 == 0 {
		pReprepare = (*TParse)(unsafe.Pointer(pParse)).FpReprepare
		iCol = int32((*TExpr)(unsafe.Pointer(pRight)).FiColumn)
		pVal = _sqlite3VdbeGetBoundValue(tls, pReprepare, iCol, uint8(SQLITE_AFF_BLOB))
		if pVal != 0 && Xsqlite3_value_type(tls, pVal) == 3 {
			z = Xsqlite3_value_text(tls, pVal)
		}
		_sqlite3VdbeReprepareOnBind(tls, (*TParse)(unsafe.Pointer(pParse)).FpVdbe, iCol, 0)
	} else {
		if op == 118 {
			z = *(*uintptr)(unsafe.Pointer(pRight + 8))
		}
	}
	if z != 0 {
		cnt = 0
		for {
			v1 = *(*Tu8)(unsafe.Pointer(z + uintptr(cnt)))
			c = v1
			if !(int32(v1) != 0 && int32(c) != int32((*(*[4]Tu8)(unsafe.Pointer(bp)))[0]) && int32(c) != int32((*(*[4]Tu8)(unsafe.Pointer(bp)))[int32(1)]) && int32(c) != int32((*(*[4]Tu8)(unsafe.Pointer(bp)))[int32(2)])) {
				break
			}
			cnt = cnt + 1
			if int32(c) == int32((*(*[4]Tu8)(unsafe.Pointer(bp)))[int32(3)]) && int32(*(*Tu8)(unsafe.Pointer(z + uintptr(cnt)))) > 0 && int32(*(*Tu8)(unsafe.Pointer(z + uintptr(cnt)))) < 128 {
				cnt = cnt + 1
			} else {
				if int32(c) >= 128 {
					z2 = z + uintptr(cnt) - 1
					if int32(c) == 255 || _sqlite3Utf8Read(tls, unsafe.Pointer(&z2)) == 65533 || int32((*Tsqlite3)(unsafe.Pointer(db)).Fenc) == 2 {
						cnt = cnt - 1
						break
					} else {
						cnt = int32(int64(z2) - int64(z))
					}
				}
			}
		}
		if (cnt > 1 || cnt > 0 && int32(*(*Tu8)(unsafe.Pointer(z))) != int32((*(*[4]Tu8)(unsafe.Pointer(bp)))[int32(3)])) && int32(255) != int32(*(*Tu8)(unsafe.Pointer(z + uintptr(cnt-1)))) {
			*(*int32)(pisComplete) = libc.BoolInt32(int32(c) == int32((*(*[4]Tu8)(unsafe.Pointer(bp)))[0]) && int32(*(*Tu8)(unsafe.Pointer(z + uintptr(cnt+1)))) == 0 && int32((*Tsqlite3)(unsafe.Pointer(db)).Fenc) != 2)
			pPrefix = _sqlite3Expr(tls, db, int32(TK_STRING), z)
			if pPrefix != 0 {
				zNew = *(*uintptr)(unsafe.Pointer(pPrefix + 8))
				*(*int8)(unsafe.Pointer(zNew + uintptr(cnt))) = 0
				v3 = int32(0)
				iTo = v3
				iFrom = v3
				for {
					if !(iFrom < cnt) {
						break
					}
					if int32(*(*int8)(unsafe.Pointer(zNew + uintptr(iFrom)))) == int32((*(*[4]Tu8)(unsafe.Pointer(bp)))[int32(3)]) {
						iFrom = iFrom + 1
					}
					v3 = iTo
					iTo = iTo + 1
					*(*int8)(unsafe.Pointer(zNew + uintptr(v3))) = *(*int8)(unsafe.Pointer(zNew + uintptr(iFrom)))
					goto _2
				_2:
					;
					iFrom = iFrom + 1
				}
				*(*int8)(unsafe.Pointer(zNew + uintptr(iTo))) = 0
				if int32((*TExpr)(unsafe.Pointer(pLeft)).Fop) != 168 || int32(_sqlite3ExprAffinity(tls, pLeft)) != 66 || (*TExpr)(unsafe.Pointer(pLeft)).Fflags&uint32(50331648) == 0 && *(*uintptr)(unsafe.Pointer(pLeft + 64)) != 0 && int32((*TTable)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pLeft + 64)))).FeTabType) == 1 {
					isNum = _sqlite3AtoF(tls, zNew, unsafe.Pointer(&rDummy))
					if isNum <= 0 {
						if iTo == 1 && int32(*(*int8)(unsafe.Pointer(zNew))) == 45 {
							isNum = int32(1)
						} else {
							*(*int8)(unsafe.Pointer(zNew + uintptr(iTo-1))) = *(*int8)(unsafe.Pointer(zNew + uintptr(iTo-1))) + 1
							isNum = _sqlite3AtoF(tls, zNew, unsafe.Pointer(&rDummy))
							*(*int8)(unsafe.Pointer(zNew + uintptr(iTo-1))) = *(*int8)(unsafe.Pointer(zNew + uintptr(iTo-1))) - 1
						}
					}
					if isNum > 0 {
						_sqlite3ExprDelete(tls, unsafe.Pointer(db), pPrefix)
						_sqlite3ValueFree(tls, pVal)
						return 0
					}
				}
			}
			*(*uintptr)(ppPrefix) = pPrefix
			if op == 157 {
				v = (*TParse)(unsafe.Pointer(pParse)).FpVdbe
				_sqlite3VdbeReprepareOnBind(tls, v, int32((*TExpr)(unsafe.Pointer(pRight)).FiColumn), 0)
				if *(*int32)(pisComplete) != 0 && *(*int8)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pRight + 8)) + 1)) != 0 {
					r1 = _sqlite3GetTempReg(tls, pParse)
					_sqlite3ExprCodeTarget(tls, pParse, pRight, r1)
					_sqlite3VdbeChangeP3(tls, v, _sqlite3VdbeCurrentAddr(tls, v)-1, 0)
					_sqlite3ReleaseTempReg(tls, pParse, r1)
				}
			}
		} else {
			z = uintptr(0)
		}
	}
	rc = libc.BoolInt32(z != 0)
	_sqlite3ValueFree(tls, pVal)
	return rc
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

func _wherePathSatisfiesOrderBy(tls *libc.TLS, pWInfo uintptr, pOrderBy uintptr, pPath uintptr, wctrlFlags Tu16, nLoop Tu16, pLast uintptr, pRevMask unsafe.Pointer) (r Ti8) {
	var affRight int8
	var bOnce, distinctColumns, isMatch, isOrderDistinct, rev, revIdx, revSet, v5 Tu8
	var db, p, pCExpr, pColl, pColl1, pColl2, pIndex, pIxExpr, pLoop, pOBExpr, pParse, pTerm, pX, v4 uintptr
	var eOp, eqOpMask, nColumn, nKeyCol, nOrderBy Tu16
	var i, iColumn, iCur, iLoop, j int32
	var m, mTerm, obDone, obSat, orderDistinctMask, ready TBitmask
	var v11 uint64
	pLoop = uintptr(0)
	db = (*TParse)(unsafe.Pointer((*TWhereInfo)(unsafe.Pointer(pWInfo)).FpParse)).Fdb
	obSat = uint64(0)
	if nLoop != 0 && (*Tsqlite3)(unsafe.Pointer(db)).FdbOptFlags&uint32(64) != 0 {
		return 0
	}
	nOrderBy = uint16((*TExprList)(unsafe.Pointer(pOrderBy)).FnExpr)
	if int32(nOrderBy) > int32(63) {
		return 0
	}
	isOrderDistinct = uint8(1)
	obDone = uint64(1)<<nOrderBy - 1
	orderDistinctMask = uint64(0)
	ready = uint64(0)
	eqOpMask = uint16(386)
	if int32(wctrlFlags)&int32(2051) != 0 {
		eqOpMask = uint16(int32(eqOpMask) | int32(1))
	}
	iLoop = 0
	for {
		if !(isOrderDistinct != 0 && obSat < obDone && iLoop <= int32(nLoop)) {
			break
		}
		if iLoop > 0 {
			ready = ready | (*TWhereLoop)(unsafe.Pointer(pLoop)).FmaskSelf
		}
		if iLoop < int32(nLoop) {
			pLoop = *(*uintptr)(unsafe.Pointer((*TWherePath)(unsafe.Pointer(pPath)).FaLoop + uintptr(iLoop)*8))
			if int32(wctrlFlags)&2048 != 0 {
				goto _1
			}
		} else {
			pLoop = pLast
		}
		if (*TWhereLoop)(unsafe.Pointer(pLoop)).FwsFlags&1024 != 0 {
			if (*(*struct {
				FidxNum    int32
				F__ccgo4   uint8
				FisOrdered Ti8
				FomitMask  Tu16
				FidxStr    uintptr
				FmHandleIn Tu32
			})(unsafe.Pointer(pLoop + 24))).FisOrdered != 0 && (*TWhereInfo)(unsafe.Pointer(pWInfo)).FpOrderBy == pOrderBy {
				obSat = obDone
			} else {
				isOrderDistinct = uint8(0)
			}
			break
		}
		iCur = (*(*TSrcItem)(unsafe.Pointer((*TWhereInfo)(unsafe.Pointer(pWInfo)).FpTabList + 8 + uintptr((*TWhereLoop)(unsafe.Pointer(pLoop)).FiTab)*80))).FiCursor
		i = 0
		for {
			if !(i < int32(nOrderBy)) {
				break
			}
			if uint64(1)<<i&obSat != 0 {
				goto _2
			}
			pOBExpr = _sqlite3ExprSkipCollateAndLikely(tls, (*(*TExprList_item)(unsafe.Pointer(pOrderBy + 8 + uintptr(i)*32))).FpExpr)
			if pOBExpr == 0 {
				goto _2
			}
			if int32((*TExpr)(unsafe.Pointer(pOBExpr)).Fop) != 168 && int32((*TExpr)(unsafe.Pointer(pOBExpr)).Fop) != 170 {
				goto _2
			}
			if (*TExpr)(unsafe.Pointer(pOBExpr)).FiTable != iCur {
				goto _2
			}
			pTerm = _sqlite3WhereFindTerm(tls, pWInfo+104, iCur, int32((*TExpr)(unsafe.Pointer(pOBExpr)).FiColumn), ^ready, uint32(eqOpMask), uintptr(0))
			if pTerm == 0 {
				goto _2
			}
			if int32((*TWhereTerm)(unsafe.Pointer(pTerm)).FeOperator) == 1 {
				j = 0
				for {
					if !(j < int32((*TWhereLoop)(unsafe.Pointer(pLoop)).FnLTerm) && pTerm != *(*uintptr)(unsafe.Pointer((*TWhereLoop)(unsafe.Pointer(pLoop)).FaLTerm + uintptr(j)*8))) {
						break
					}
					goto _3
				_3:
					;
					j = j + 1
				}
				if j >= int32((*TWhereLoop)(unsafe.Pointer(pLoop)).FnLTerm) {
					goto _2
				}
			}
			if int32((*TWhereTerm)(unsafe.Pointer(pTerm)).FeOperator)&int32(130) != 0 && int32((*TExpr)(unsafe.Pointer(pOBExpr)).FiColumn) >= 0 {
				pParse = (*TWhereInfo)(unsafe.Pointer(pWInfo)).FpParse
				pColl1 = _sqlite3ExprNNCollSeq(tls, pParse, (*(*TExprList_item)(unsafe.Pointer(pOrderBy + 8 + uintptr(i)*32))).FpExpr)
				pCExpr = (*TWhereTerm)(unsafe.Pointer(pTerm)).FpExpr
				pColl2 = _sqlite3ExprCompareCollSeq(tls, pParse, unsafe.Pointer(pCExpr))
				if pColl2 == 0 || _sqlite3StrICmp(tls, (*TCollSeq)(unsafe.Pointer(pColl1)).FzName, (*TCollSeq)(unsafe.Pointer(pColl2)).FzName) != 0 {
					goto _2
				}
				affRight = _sqlite3ExprAffinity(tls, (*TExpr)(unsafe.Pointer(pCExpr)).FpRight)
				if int32(affRight) != 0 && int32(affRight) != int32(_sqlite3ExprAffinity(tls, (*TExpr)(unsafe.Pointer(pCExpr)).FpLeft)) {
					goto _2
				}
			}
			obSat = obSat | uint64(1)<<i
			goto _2
		_2:
			;
			i = i + 1
		}
		if (*TWhereLoop)(unsafe.Pointer(pLoop)).FwsFlags&4096 == 0 {
			if (*TWhereLoop)(unsafe.Pointer(pLoop)).FwsFlags&256 != 0 {
				if (*(*struct {
					FnEq          Tu16
					FnBtm         Tu16
					FnTop         Tu16
					FnDistinctCol Tu16
					FpIndex       uintptr
					FpOrderBy     uintptr
				})(unsafe.Pointer(pLoop + 24))).FpOrderBy != 0 && (*Tsqlite3)(unsafe.Pointer(db)).FdbOptFlags&uint32(268435456) == 0 && _wherePathMatchSubqueryOB(tls, pLoop, iLoop, iCur, pOrderBy, pRevMask, unsafe.Pointer(&obSat), wctrlFlags) != 0 {
					nColumn = uint16(0)
					isOrderDistinct = uint8(0)
				} else {
					nColumn = uint16(1)
				}
				pIndex = uintptr(0)
				nKeyCol = uint16(0)
			} else {
				v4 = (*(*struct {
					FnEq          Tu16
					FnBtm         Tu16
					FnTop         Tu16
					FnDistinctCol Tu16
					FpIndex       uintptr
					FpOrderBy     uintptr
				})(unsafe.Pointer(pLoop + 24))).FpIndex
				pIndex = v4
				if v4 == 0 || int32(uint32(*(*uint16)(unsafe.Pointer(pIndex + 100))&0x4>>2)) != 0 {
					return 0
				} else {
					nKeyCol = (*TIndex)(unsafe.Pointer(pIndex)).FnKeyCol
					nColumn = (*TIndex)(unsafe.Pointer(pIndex)).FnColumn
					isOrderDistinct = libc.BoolUint8(int32((*TIndex)(unsafe.Pointer(pIndex)).FonError) != OE_None && (*TWhereLoop)(unsafe.Pointer(pLoop)).FwsFlags&32768 == 0)
				}
			}
			v5 = uint8(0)
			revSet = v5
			rev = v5
			distinctColumns = uint8(0)
			j = 0
			for {
				if !(j < int32(nColumn)) {
					break
				}
				bOnce = uint8(1)
				if j < int32((*(*struct {
					FnEq          Tu16
					FnBtm         Tu16
					FnTop         Tu16
					FnDistinctCol Tu16
					FpIndex       uintptr
					FpOrderBy     uintptr
				})(unsafe.Pointer(pLoop + 24))).FnEq) && j >= int32((*TWhereLoop)(unsafe.Pointer(pLoop)).FnSkip) {
					eOp = (*TWhereTerm)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer((*TWhereLoop)(unsafe.Pointer(pLoop)).FaLTerm + uintptr(j)*8)))).FeOperator
					if int32(eOp)&int32(eqOpMask) != 0 {
						if int32(eOp)&int32(384) != 0 {
							isOrderDistinct = uint8(0)
						}
						goto _6
					} else {
						if int32(eOp)&1 != 0 {
							pX = (*TWhereTerm)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer((*TWhereLoop)(unsafe.Pointer(pLoop)).FaLTerm + uintptr(j)*8)))).FpExpr
							i = j + 1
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
								if (*TWhereTerm)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer((*TWhereLoop)(unsafe.Pointer(pLoop)).FaLTerm + uintptr(i)*8)))).FpExpr == pX {
									bOnce = uint8(0)
									break
								}
								goto _7
							_7:
								;
								i = i + 1
							}
						}
					}
				}
				if pIndex != 0 {
					iColumn = int32(*(*Ti16)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIndex)).FaiColumn + uintptr(j)*2)))
					revIdx = uint8(int32(*(*Tu8)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIndex)).FaSortOrder + uintptr(j)))) & 1)
					if iColumn == int32((*TTable)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIndex)).FpTable)).FiPKey) {
						iColumn = -int32(1)
					}
				} else {
					iColumn = -int32(1)
					revIdx = uint8(0)
				}
				if isOrderDistinct != 0 {
					if iColumn >= 0 && j >= int32((*(*struct {
						FnEq          Tu16
						FnBtm         Tu16
						FnTop         Tu16
						FnDistinctCol Tu16
						FpIndex       uintptr
						FpOrderBy     uintptr
					})(unsafe.Pointer(pLoop + 24))).FnEq) && int32(uint32(*(*uint8)(unsafe.Pointer((*TTable)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIndex)).FpTable)).FaCol + uintptr(iColumn)*16 + 8))&0xf>>0)) == 0 {
						isOrderDistinct = uint8(0)
					}
					if iColumn == -int32(2) {
						isOrderDistinct = uint8(0)
					}
				}
				isMatch = uint8(0)
				i = 0
				for {
					if !(bOnce != 0 && i < int32(nOrderBy)) {
						break
					}
					if uint64(1)<<i&obSat != 0 {
						goto _8
					}
					pOBExpr = _sqlite3ExprSkipCollateAndLikely(tls, (*(*TExprList_item)(unsafe.Pointer(pOrderBy + 8 + uintptr(i)*32))).FpExpr)
					if pOBExpr == 0 {
						goto _8
					}
					if int32(wctrlFlags)&int32(192) == 0 {
						bOnce = uint8(0)
					}
					if iColumn >= -int32(1) {
						if int32((*TExpr)(unsafe.Pointer(pOBExpr)).Fop) != 168 && int32((*TExpr)(unsafe.Pointer(pOBExpr)).Fop) != 170 {
							goto _8
						}
						if (*TExpr)(unsafe.Pointer(pOBExpr)).FiTable != iCur {
							goto _8
						}
						if int32((*TExpr)(unsafe.Pointer(pOBExpr)).FiColumn) != iColumn {
							goto _8
						}
					} else {
						pIxExpr = (*(*TExprList_item)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIndex)).FaColExpr + 8 + uintptr(j)*32))).FpExpr
						if _sqlite3ExprCompareSkip(tls, pOBExpr, pIxExpr, iCur) != 0 {
							goto _8
						}
					}
					if iColumn != -int32(1) {
						pColl = _sqlite3ExprNNCollSeq(tls, (*TWhereInfo)(unsafe.Pointer(pWInfo)).FpParse, (*(*TExprList_item)(unsafe.Pointer(pOrderBy + 8 + uintptr(i)*32))).FpExpr)
						if _sqlite3StrICmp(tls, (*TCollSeq)(unsafe.Pointer(pColl)).FzName, *(*uintptr)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIndex)).FazColl + uintptr(j)*8))) != 0 {
							goto _8
						}
					}
					if int32(wctrlFlags)&128 != 0 {
						(*(*struct {
							FnEq          Tu16
							FnBtm         Tu16
							FnTop         Tu16
							FnDistinctCol Tu16
							FpIndex       uintptr
							FpOrderBy     uintptr
						})(unsafe.Pointer(pLoop + 24))).FnDistinctCol = uint16(j + 1)
					}
					isMatch = uint8(1)
					break
					goto _8
				_8:
					;
					i = i + 1
				}
				if isMatch != 0 && int32(wctrlFlags)&64 == 0 {
					if revSet != 0 {
						if int32(rev)^int32(revIdx) != int32((*(*TExprList_item)(unsafe.Pointer(pOrderBy + 8 + uintptr(i)*32))).Ffg.FsortFlags)&1 {
							isMatch = uint8(0)
						}
					} else {
						rev = uint8(int32(revIdx) ^ int32((*(*TExprList_item)(unsafe.Pointer(pOrderBy + 8 + uintptr(i)*32))).Ffg.FsortFlags)&1)
						if rev != 0 {
							*(*TBitmask)(pRevMask) |= uint64(1) << iLoop
						}
						revSet = uint8(1)
					}
				}
				if isMatch != 0 && int32((*(*TExprList_item)(unsafe.Pointer(pOrderBy + 8 + uintptr(i)*32))).Ffg.FsortFlags)&2 != 0 {
					if j == int32((*(*struct {
						FnEq          Tu16
						FnBtm         Tu16
						FnTop         Tu16
						FnDistinctCol Tu16
						FpIndex       uintptr
						FpOrderBy     uintptr
					})(unsafe.Pointer(pLoop + 24))).FnEq) {
						*(*Tu32)(unsafe.Pointer(pLoop + 48)) |= uint32(WHERE_BIGNULL_SORT)
					} else {
						isMatch = uint8(0)
					}
				}
				if isMatch != 0 {
					if iColumn == -int32(1) {
						distinctColumns = uint8(1)
					}
					obSat = obSat | uint64(1)<<i
				} else {
					if j == 0 || j < int32(nKeyCol) {
						isOrderDistinct = uint8(0)
					}
					break
				}
				goto _6
			_6:
				;
				j = j + 1
			}
			if distinctColumns != 0 {
				isOrderDistinct = uint8(1)
			}
		}
		if isOrderDistinct != 0 {
			orderDistinctMask = orderDistinctMask | (*TWhereLoop)(unsafe.Pointer(pLoop)).FmaskSelf
			i = 0
			for {
				if !(i < int32(nOrderBy)) {
					break
				}
				if uint64(1)<<i&obSat != 0 {
					goto _9
				}
				p = (*(*TExprList_item)(unsafe.Pointer(pOrderBy + 8 + uintptr(i)*32))).FpExpr
				mTerm = _sqlite3WhereExprUsage(tls, pWInfo+592, p)
				if mTerm == 0 && !(_sqlite3ExprIsConstant(tls, uintptr(0), p) != 0) {
					goto _9
				}
				if mTerm & ^orderDistinctMask == 0 {
					obSat = obSat | uint64(1)<<i
				}
				goto _9
			_9:
				;
				i = i + 1
			}
		}
		goto _1
	_1:
		;
		iLoop = iLoop + 1
	}
	if obSat == obDone {
		return int8(nOrderBy)
	}
	if !(isOrderDistinct != 0) {
		i = int32(nOrderBy) - 1
		for {
			if !(i > 0) {
				break
			}
			if i < int32(64) {
				v11 = uint64(1)<<i - 1
			} else {
				v11 = uint64(0)
			}
			m = v11
			if obSat&m == m {
				return int8(i)
			}
			goto _10
		_10:
			;
			i = i - 1
		}
		return 0
	}
	return int8(-int32(1))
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

func _patternCompare(tls *libc.TLS, zPattern uintptr, zString uintptr, pInfo uintptr, matchOther Tu32) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var bMatch, bMatch1, bMatch2, invert, seen, v13 int32
	var c, c2, matchAll, matchOne, prior_c, v1, v4 Tu32
	var noCase Tu8
	var zEscaped, v3, v6 uintptr
	var v2, v5 uint32
	var _ [3]int8
	matchOne = uint32((*TcompareInfo)(unsafe.Pointer(pInfo)).FmatchOne)
	matchAll = uint32((*TcompareInfo)(unsafe.Pointer(pInfo)).FmatchAll)
	noCase = (*TcompareInfo)(unsafe.Pointer(pInfo)).FnoCase
	zEscaped = uintptr(0)
	for {
		if int32(*(*Tu8)(unsafe.Pointer(zPattern))) < 128 {
			v3 = zPattern
			zPattern = zPattern + 1
			v2 = uint32(*(*Tu8)(unsafe.Pointer(v3)))
		} else {
			v2 = _sqlite3Utf8Read(tls, unsafe.Pointer(&zPattern))
		}
		v1 = v2
		c = v1
		if !(v1 != 0) {
			break
		}
		if c == matchAll {
			for {
				if int32(*(*Tu8)(unsafe.Pointer(zPattern))) < 128 {
					v6 = zPattern
					zPattern = zPattern + 1
					v5 = uint32(*(*Tu8)(unsafe.Pointer(v6)))
				} else {
					v5 = _sqlite3Utf8Read(tls, unsafe.Pointer(&zPattern))
				}
				v4 = v5
				c = v4
				if !(v4 == matchAll || c == matchOne && matchOne != 0) {
					break
				}
				if c == matchOne && _sqlite3Utf8Read(tls, unsafe.Pointer(&zString)) == 0 {
					return int32(SQLITE_NOWILDCARDMATCH)
				}
			}
			if c == 0 {
				return SQLITE_MATCH
			} else {
				if c == matchOther {
					if int32((*TcompareInfo)(unsafe.Pointer(pInfo)).FmatchSet) == 0 {
						c = _sqlite3Utf8Read(tls, unsafe.Pointer(&zPattern))
						if c == 0 {
							return int32(SQLITE_NOWILDCARDMATCH)
						}
					} else {
						for *(*Tu8)(unsafe.Pointer(zString)) != 0 {
							bMatch = _patternCompare(tls, zPattern+uintptr(18446744073709551615), zString, pInfo, matchOther)
							if bMatch != 1 {
								return bMatch
							}
							v3 = zString
							zString = zString + 1
							if int32(*(*Tu8)(unsafe.Pointer(v3))) >= 192 {
								for int32(*(*Tu8)(unsafe.Pointer(zString)))&192 == 128 {
									zString = zString + 1
								}
							}
						}
						return int32(SQLITE_NOWILDCARDMATCH)
					}
				}
			}
			if c < 128 {
				if noCase != 0 {
					(*(*[3]int8)(unsafe.Pointer(bp)))[0] = int8(c & uint32(^(int32(_sqlite3CtypeMap[uint8(c)]) & int32(32))))
					(*(*[3]int8)(unsafe.Pointer(bp)))[int32(1)] = int8(_sqlite3UpperToLower[uint8(c)])
					(*(*[3]int8)(unsafe.Pointer(bp)))[int32(2)] = 0
				} else {
					(*(*[3]int8)(unsafe.Pointer(bp)))[0] = int8(c)
					(*(*[3]int8)(unsafe.Pointer(bp)))[int32(1)] = 0
				}
				for int32(1) != 0 {
					zString = zString + uintptr(libc.Xstrcspn(tls, zString, bp))
					if int32(*(*Tu8)(unsafe.Pointer(zString))) == 0 {
						break
					}
					zString = zString + 1
					bMatch1 = _patternCompare(tls, zPattern, zString, pInfo, matchOther)
					if bMatch1 != 1 {
						return bMatch1
					}
				}
			} else {
				for {
					if int32(*(*Tu8)(unsafe.Pointer(zString))) < 128 {
						v3 = zString
						zString = zString + 1
						v2 = uint32(*(*Tu8)(unsafe.Pointer(v3)))
					} else {
						v2 = _sqlite3Utf8Read(tls, unsafe.Pointer(&zString))
					}
					v1 = v2
					c2 = v1
					if !(v1 != 0) {
						break
					}
					if c2 != c {
						continue
					}
					bMatch2 = _patternCompare(tls, zPattern, zString, pInfo, matchOther)
					if bMatch2 != 1 {
						return bMatch2
					}
				}
			}
			return int32(SQLITE_NOWILDCARDMATCH)
		}
		if c == matchOther {
			if int32((*TcompareInfo)(unsafe.Pointer(pInfo)).FmatchSet) == 0 {
				c = _sqlite3Utf8Read(tls, unsafe.Pointer(&zPattern))
				if c == 0 {
					return int32(SQLITE_NOMATCH)
				}
				zEscaped = zPattern
			} else {
				prior_c = uint32(0)
				seen = 0
				invert = 0
				c = _sqlite3Utf8Read(tls, unsafe.Pointer(&zString))
				if c == 0 {
					return int32(SQLITE_NOMATCH)
				}
				c2 = _sqlite3Utf8Read(tls, unsafe.Pointer(&zPattern))
				if c2 == 94 {
					invert = int32(1)
					c2 = _sqlite3Utf8Read(tls, unsafe.Pointer(&zPattern))
				}
				if c2 == 93 {
					if c == 93 {
						seen = int32(1)
					}
					c2 = _sqlite3Utf8Read(tls, unsafe.Pointer(&zPattern))
				}
				for c2 != 0 && c2 != 93 {
					if c2 == 45 && int32(*(*Tu8)(unsafe.Pointer(zPattern))) != 93 && int32(*(*Tu8)(unsafe.Pointer(zPattern))) != 0 && prior_c > 0 {
						c2 = _sqlite3Utf8Read(tls, unsafe.Pointer(&zPattern))
						if c >= prior_c && c <= c2 {
							seen = int32(1)
						}
						prior_c = uint32(0)
					} else {
						if c == c2 {
							seen = int32(1)
						}
						prior_c = c2
					}
					c2 = _sqlite3Utf8Read(tls, unsafe.Pointer(&zPattern))
				}
				if c2 == 0 || seen^invert == 0 {
					return int32(SQLITE_NOMATCH)
				}
				continue
			}
		}
		if int32(*(*Tu8)(unsafe.Pointer(zString))) < 128 {
			v3 = zString
			zString = zString + 1
			v2 = uint32(*(*Tu8)(unsafe.Pointer(v3)))
		} else {
			v2 = _sqlite3Utf8Read(tls, unsafe.Pointer(&zString))
		}
		c2 = v2
		if c == c2 {
			continue
		}
		if noCase != 0 && int32(_sqlite3UpperToLower[uint8(c)]) == int32(_sqlite3UpperToLower[uint8(c2)]) && c < 128 && c2 < 128 {
			continue
		}
		if c == matchOne && zPattern != zEscaped && c2 != 0 {
			continue
		}
		return int32(SQLITE_NOMATCH)
	}
	if int32(*(*Tu8)(unsafe.Pointer(zString))) == 0 {
		v13 = SQLITE_MATCH
	} else {
		v13 = int32(SQLITE_NOMATCH)
	}
	return v13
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

func _whereReverseScanOrder(tls *libc.TLS, pWInfo uintptr) {
	var ii int32
	var pItem uintptr
	ii = 0
	for {
		if !(ii < (*TSrcList)(unsafe.Pointer((*TWhereInfo)(unsafe.Pointer(pWInfo)).FpTabList)).FnSrc) {
			break
		}
		pItem = (*TWhereInfo)(unsafe.Pointer(pWInfo)).FpTabList + 8 + uintptr(ii)*80
		if !(int32(*(*uint32)(unsafe.Pointer(pItem + 24 + 4))&0x200>>9) != 0) || int32((*TCteUse)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pItem + 56)))).FeM10d) != M10d_Yes || int32(*(*uint32)(unsafe.Pointer(pItem + 24 + 4))&0x4>>2) == 0 || (*TSelect)(unsafe.Pointer((*TSubquery)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pItem + 72)))).FpSelect)).FpOrderBy == 0 {
			*(*TBitmask)(unsafe.Pointer(pWInfo + 96)) |= uint64(1) << ii
		}
		goto _1
	_1:
		;
		ii = ii + 1
	}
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

func _exprMightBeIndexed(tls *libc.TLS, pFrom uintptr, aiCurCol unsafe.Pointer, pExpr uintptr, op int32) (r int32) {
	var i int32
	var pIdx uintptr
	if int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 177 && (op >= 55 && op <= 58) {
		pExpr = (*(*TExprList_item)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pExpr + 32)) + 8))).FpExpr
	}
	if int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 168 {
		*(*int32)(aiCurCol) = (*TExpr)(unsafe.Pointer(pExpr)).FiTable
		*(*int32)(unsafe.Add(aiCurCol, 4)) = int32((*TExpr)(unsafe.Pointer(pExpr)).FiColumn)
		return int32(1)
	}
	i = 0
	for {
		if !(i < (*TSrcList)(unsafe.Pointer(pFrom)).FnSrc) {
			break
		}
		pIdx = (*TTable)(unsafe.Pointer((*(*TSrcItem)(unsafe.Pointer(pFrom + 8 + uintptr(i)*80))).FpSTab)).FpIndex
		for {
			if !(pIdx != 0) {
				break
			}
			if (*TIndex)(unsafe.Pointer(pIdx)).FaColExpr != 0 {
				return _exprMightBeIndexed2(tls, pFrom, aiCurCol, pExpr, i)
			}
			goto _2
		_2:
			;
			pIdx = (*TIndex)(unsafe.Pointer(pIdx)).FpNext
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	return 0
}

func _exprMightBeIndexed2(tls *libc.TLS, pFrom uintptr, aiCurCol unsafe.Pointer, pExpr uintptr, j int32) (r int32) {
	var i, iCur, v1 int32
	var pIdx uintptr
	for {
		iCur = (*(*TSrcItem)(unsafe.Pointer(pFrom + 8 + uintptr(j)*80))).FiCursor
		pIdx = (*TTable)(unsafe.Pointer((*(*TSrcItem)(unsafe.Pointer(pFrom + 8 + uintptr(j)*80))).FpSTab)).FpIndex
		for {
			if !(pIdx != 0) {
				break
			}
			if (*TIndex)(unsafe.Pointer(pIdx)).FaColExpr == 0 {
				goto _3
			}
			i = 0
			for {
				if !(i < int32((*TIndex)(unsafe.Pointer(pIdx)).FnKeyCol)) {
					break
				}
				if int32(*(*Ti16)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FaiColumn + uintptr(i)*2))) != -int32(2) {
					goto _4
				}
				if _sqlite3ExprCompareSkip(tls, pExpr, (*(*TExprList_item)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FaColExpr + 8 + uintptr(i)*32))).FpExpr, iCur) == 0 && !(_sqlite3ExprIsConstant(tls, uintptr(0), (*(*TExprList_item)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FaColExpr + 8 + uintptr(i)*32))).FpExpr) != 0) {
					*(*int32)(aiCurCol) = iCur
					*(*int32)(unsafe.Add(aiCurCol, 4)) = -int32(2)
					return int32(1)
				}
				goto _4
			_4:
				;
				i = i + 1
			}
			goto _3
		_3:
			;
			pIdx = (*TIndex)(unsafe.Pointer(pIdx)).FpNext
		}
		goto _2
	_2:
		;
		j = j + 1
		v1 = j
		if !(v1 < (*TSrcList)(unsafe.Pointer(pFrom)).FnSrc) {
			break
		}
	}
	return 0
}

func _isAuxiliaryVtabOperator(tls *libc.TLS, db uintptr, pExpr uintptr, peOp2 unsafe.Pointer, ppLeft unsafe.Pointer, ppRight unsafe.Pointer) (r int32) {
	var i, res, v1 int32
	var pCol, pLeft, pList, pMod, pRight, pVtab, t uintptr
	var v2 bool
	var _ uintptr
	var _ uintptr
	if int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 172 {
		bp := tls.Alloc(16)
		defer tls.Free(16)
		pList = *(*uintptr)(unsafe.Pointer(pExpr + 32))
		if pList == 0 || (*TExprList)(unsafe.Pointer(pList)).FnExpr != 2 {
			return 0
		}
		pCol = (*(*TExprList_item)(unsafe.Pointer(pList + 8 + 1*32))).FpExpr
		if v2 = int32((*TExpr)(unsafe.Pointer(pCol)).Fop) == 168 && int32((*TTable)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pCol + 64)))).FeTabType) == 1; v2 {
			v1 = _sqlite3ExprIsLikeOperator(tls, pExpr)
			i = v1
		}
		if v2 && v1 != 0 {
			*(*uint8)(peOp2) = uint8(i)
			*(*uintptr)(ppRight) = (*(*TExprList_item)(unsafe.Pointer(pList + 8))).FpExpr
			*(*uintptr)(ppLeft) = pCol
			return int32(1)
		}
		pCol = (*(*TExprList_item)(unsafe.Pointer(pList + 8))).FpExpr
		if int32((*TExpr)(unsafe.Pointer(pCol)).Fop) == 168 && int32((*TTable)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pCol + 64)))).FeTabType) == 1 {
			pVtab = (*TVTable)(unsafe.Pointer(_sqlite3GetVTable(tls, db, *(*uintptr)(unsafe.Pointer(pCol + 64))))).FpVtab
			pMod = (*Tsqlite3_vtab)(unsafe.Pointer(pVtab)).FpModule
			if (*Tsqlite3_module)(unsafe.Pointer(pMod)).FxFindFunction != 0 {
				i = (*(*func(*libc.TLS, uintptr, int32, uintptr, uintptr, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_module)(unsafe.Pointer(pMod)).FxFindFunction})))(tls, pVtab, int32(2), *(*uintptr)(unsafe.Pointer(pExpr + 8)), bp, bp+8)
				if i >= 150 {
					*(*uint8)(peOp2) = uint8(i)
					*(*uintptr)(ppRight) = (*(*TExprList_item)(unsafe.Pointer(pList + 8 + 1*32))).FpExpr
					*(*uintptr)(ppLeft) = pCol
					return int32(1)
				}
			}
		}
	} else {
		if int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) >= 54 {
			return 0
		} else {
			if int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 53 || int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 46 || int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 52 {
				res = 0
				pLeft = (*TExpr)(unsafe.Pointer(pExpr)).FpLeft
				pRight = (*TExpr)(unsafe.Pointer(pExpr)).FpRight
				if int32((*TExpr)(unsafe.Pointer(pLeft)).Fop) == 168 && int32((*TTable)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pLeft + 64)))).FeTabType) == 1 {
					res = res + 1
				}
				if pRight != 0 && (int32((*TExpr)(unsafe.Pointer(pRight)).Fop) == 168 && int32((*TTable)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pRight + 64)))).FeTabType) == 1) {
					res = res + 1
					t = pLeft
					pLeft = pRight
					pRight = t
				}
				*(*uintptr)(ppLeft) = pLeft
				*(*uintptr)(ppRight) = pRight
				if int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 53 {
					*(*uint8)(peOp2) = uint8(SQLITE_INDEX_CONSTRAINT_NE)
				}
				if int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 46 {
					*(*uint8)(peOp2) = uint8(SQLITE_INDEX_CONSTRAINT_ISNOT)
				}
				if int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 52 {
					*(*uint8)(peOp2) = uint8(SQLITE_INDEX_CONSTRAINT_ISNOTNULL)
				}
				return res
			}
		}
	}
	return 0
}

func _pushDownWhereTerms(tls *libc.TLS, pParse uintptr, pSubq uintptr, pWhere uintptr, pSrcList uintptr, iSrc int32) (r int32) {
	tls.Alloc(16)
	defer tls.Free(16)
	var ii, nChng, notUnionAll int32
	var op Tu8
	var pColl, pList, pNew, pSel, pSrc uintptr
	var x TSubstContext
	nChng = 0
	pSrc = pSrcList + 8 + uintptr(iSrc)*80
	if pWhere == 0 {
		return 0
	}
	if (*TSelect)(unsafe.Pointer(pSubq)).FselFlags&uint32(33562624) != 0 {
		return 0
	}
	if int32((*TSrcItem)(unsafe.Pointer(pSrc)).Ffg.Fjointype)&int32(80) != 0 {
		return 0
	}
	if (*TSelect)(unsafe.Pointer(pSubq)).FpPrior != 0 {
		notUnionAll = 0
		pSel = pSubq
		for {
			if !(pSel != 0) {
				break
			}
			op = (*TSelect)(unsafe.Pointer(pSel)).Fop
			if int32(op) != 136 && int32(op) != 139 {
				notUnionAll = int32(1)
			}
			if (*TSelect)(unsafe.Pointer(pSel)).FpWin != 0 {
				return 0
			}
			goto _1
		_1:
			;
			pSel = (*TSelect)(unsafe.Pointer(pSel)).FpPrior
		}
		if notUnionAll != 0 {
			pSel = pSubq
			for {
				if !(pSel != 0) {
					break
				}
				pList = (*TSelect)(unsafe.Pointer(pSel)).FpEList
				ii = 0
				for {
					if !(ii < (*TExprList)(unsafe.Pointer(pList)).FnExpr) {
						break
					}
					pColl = _sqlite3ExprCollSeq(tls, pParse, (*(*TExprList_item)(unsafe.Pointer(pList + 8 + uintptr(ii)*32))).FpExpr)
					if !(_sqlite3IsBinary(tls, pColl) != 0) {
						return 0
					}
					goto _3
				_3:
					;
					ii = ii + 1
				}
				goto _2
			_2:
				;
				pSel = (*TSelect)(unsafe.Pointer(pSel)).FpPrior
			}
		}
	} else {
		if (*TSelect)(unsafe.Pointer(pSubq)).FpWin != 0 && (*TWindow)(unsafe.Pointer((*TSelect)(unsafe.Pointer(pSubq)).FpWin)).FpPartition == 0 {
			return 0
		}
	}
	if (*TSelect)(unsafe.Pointer(pSubq)).FpLimit != 0 {
		return 0
	}
	for int32((*TExpr)(unsafe.Pointer(pWhere)).Fop) == 44 {
		nChng = nChng + _pushDownWhereTerms(tls, pParse, pSubq, (*TExpr)(unsafe.Pointer(pWhere)).FpRight, pSrcList, iSrc)
		pWhere = (*TExpr)(unsafe.Pointer(pWhere)).FpLeft
	}
	if _sqlite3ExprIsSingleTableConstraint(tls, pWhere, pSrcList, iSrc, int32(1)) != 0 {
		nChng = nChng + 1
		*(*Tu32)(unsafe.Pointer(pSubq + 4)) |= uint32(SF_PushDown)
		for pSubq != 0 {
			pNew = _sqlite3ExprDup(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, pWhere, 0)
			_unsetJoinExpr(tls, pNew, -int32(1), int32(1))
			x.FpParse = pParse
			x.FiTable = (*TSrcItem)(unsafe.Pointer(pSrc)).FiCursor
			x.FiNewTable = (*TSrcItem)(unsafe.Pointer(pSrc)).FiCursor
			x.FisOuterJoin = 0
			x.FnSelDepth = 0
			x.FpEList = (*TSelect)(unsafe.Pointer(pSubq)).FpEList
			x.FpCList = _findLeftmostExprlist(tls, pSubq)
			pNew = _substExpr(tls, unsafe.Pointer(&x), pNew)
			if (*TParse)(unsafe.Pointer(pParse)).FnErr == 0 && int32((*TExpr)(unsafe.Pointer(pNew)).Fop) == 50 && (*TExpr)(unsafe.Pointer(pNew)).Fflags&4096 != 0 {
				*(*Tu32)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pNew + 32)) + 4)) |= uint32(SF_ClonedRhsIn)
				*(*Tu32)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pWhere + 32)) + 4)) |= uint32(SF_ClonedRhsIn)
			}
			if (*TSelect)(unsafe.Pointer(pSubq)).FpWin != 0 && 0 == _pushDownWindowCheck(tls, pParse, pSubq, pNew) {
				_sqlite3ExprDelete(tls, unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb), pNew)
				nChng = nChng - 1
				break
			}
			if (*TSelect)(unsafe.Pointer(pSubq)).FselFlags&8 != 0 {
				(*TSelect)(unsafe.Pointer(pSubq)).FpHaving = _sqlite3ExprAnd(tls, pParse, (*TSelect)(unsafe.Pointer(pSubq)).FpHaving, pNew)
			} else {
				(*TSelect)(unsafe.Pointer(pSubq)).FpWhere = _sqlite3ExprAnd(tls, pParse, (*TSelect)(unsafe.Pointer(pSubq)).FpWhere, pNew)
			}
			pSubq = (*TSelect)(unsafe.Pointer(pSubq)).FpPrior
		}
	}
	return nChng
}

func _recomputeColumnsUsedExpr(tls *libc.TLS, pWalker uintptr, pExpr uintptr) (r int32) {
	var pItem uintptr
	if int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) != 168 {
		return WRC_Continue
	}
	pItem = *(*uintptr)(unsafe.Pointer(pWalker + 40))
	if (*TSrcItem)(unsafe.Pointer(pItem)).FiCursor != (*TExpr)(unsafe.Pointer(pExpr)).FiTable {
		return WRC_Continue
	}
	if int32((*TExpr)(unsafe.Pointer(pExpr)).FiColumn) < 0 {
		return WRC_Continue
	}
	*(*TBitmask)(unsafe.Pointer(pItem + 40)) |= _sqlite3ExprColUsed(tls, pExpr)
	return WRC_Continue
}

func _renumberCursorsCb(tls *libc.TLS, pWalker uintptr, pExpr uintptr) (r int32) {
	var op int32
	op = int32((*TExpr)(unsafe.Pointer(pExpr)).Fop)
	if op == 168 || op == 179 {
		_renumberCursorDoMapping(tls, pWalker, pExpr+44)
	}
	if (*TExpr)(unsafe.Pointer(pExpr)).Fflags&uint32(3) != 0 {
		_renumberCursorDoMapping(tls, pWalker, pExpr+52)
	}
	return WRC_Continue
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

func _sqlite3ExprIsConstantOrGroupBy(tls *libc.TLS, pParse uintptr, p uintptr, pGroupBy uintptr) (r int32) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var _ TWalker
	(*(*TWalker)(unsafe.Pointer(bp))).FeCode = uint16(1)
	(*(*TWalker)(unsafe.Pointer(bp))).FxExprCallback = __ccgo_fp(_exprNodeIsConstantOrGroupBy)
	(*(*TWalker)(unsafe.Pointer(bp))).FxSelectCallback = uintptr(0)
	*(*uintptr)(unsafe.Add(unsafe.Pointer(&(*(*TWalker)(unsafe.Pointer(bp))).Fu), 0)) = pGroupBy
	(*(*TWalker)(unsafe.Pointer(bp))).FpParse = pParse
	_sqlite3WalkExpr(tls, bp, p)
	return int32((*(*TWalker)(unsafe.Pointer(bp))).FeCode)
}

func _sqlite3ExprIsLikeOperator(tls *libc.TLS, pExpr uintptr) (r int32) {
	var i int32
	i = 0
	for {
		if !(i < int32(uint64(64)/uint64(16))) {
			break
		}
		if _sqlite3StrICmp(tls, *(*uintptr)(unsafe.Pointer(pExpr + 8)), _aOp[i].FzOp) == 0 {
			return int32(_aOp[i].FeOp)
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	return 0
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

func _sqlite3PExprAddSelect(tls *libc.TLS, pParse uintptr, pExpr uintptr, pSelect uintptr) {
	if pExpr != 0 {
		*(*uintptr)(unsafe.Pointer(pExpr + 32)) = pSelect
		*(*Tu32)(unsafe.Pointer(pExpr + 4)) |= uint32(4198400)
		_sqlite3ExprSetHeightAndFlags(tls, pParse, pExpr)
	} else {
		_sqlite3SelectDelete(tls, unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb), pSelect)
	}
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

func _sqlite3Stat4ProbeFree(tls *libc.TLS, pRec uintptr) {
	var aMem, db uintptr
	var i, nCol int32
	if pRec != 0 {
		nCol = int32((*TKeyInfo)(unsafe.Pointer((*TUnpackedRecord)(unsafe.Pointer(pRec)).FpKeyInfo)).FnAllField)
		aMem = (*TUnpackedRecord)(unsafe.Pointer(pRec)).FaMem
		db = (*(*TMem)(unsafe.Pointer(aMem))).Fdb
		i = 0
		for {
			if !(i < nCol) {
				break
			}
			_sqlite3VdbeMemRelease(tls, aMem+uintptr(i)*56)
			goto _1
		_1:
			;
			i = i + 1
		}
		_sqlite3KeyInfoUnref(tls, (*TUnpackedRecord)(unsafe.Pointer(pRec)).FpKeyInfo)
		_sqlite3DbFreeNN(tls, unsafe.Pointer(db), pRec)
	}
}

func _sqlite3Strlen30(tls *libc.TLS, z uintptr) (r int32) {
	if z == 0 {
		return 0
	}
	return int32(0x3fffffff) & int32(libc.Xstrlen(tls, z))
}

func _sqlite3TokenInit(tls *libc.TLS, p unsafe.Pointer, z uintptr) {
	*(*uintptr)(p) = z
	*(*uint32)(unsafe.Add(p, 8)) = uint32(_sqlite3Strlen30(tls, z))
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

func _sqlite3WhereClauseInit(tls *libc.TLS, pWC uintptr, pWInfo uintptr) {
	(*TWhereClause)(unsafe.Pointer(pWC)).FpWInfo = pWInfo
	(*TWhereClause)(unsafe.Pointer(pWC)).FhasOr = uint8(0)
	(*TWhereClause)(unsafe.Pointer(pWC)).FpOuter = uintptr(0)
	(*TWhereClause)(unsafe.Pointer(pWC)).FnTerm = 0
	(*TWhereClause)(unsafe.Pointer(pWC)).FnBase = 0
	(*TWhereClause)(unsafe.Pointer(pWC)).FnSlot = int32(uint64(448) / uint64(56))
	(*TWhereClause)(unsafe.Pointer(pWC)).Fa = pWC + 40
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

func _transferJoinMarkings(tls *libc.TLS, pDerived uintptr, pBase uintptr) {
	if pDerived != 0 && (*TExpr)(unsafe.Pointer(pBase)).Fflags&uint32(3) != 0 {
		*(*Tu32)(unsafe.Pointer(pDerived + 4)) |= (*TExpr)(unsafe.Pointer(pBase)).Fflags & uint32(3)
		*(*int32)(unsafe.Pointer(pDerived + 52)) = *(*int32)(unsafe.Pointer(pBase + 52))
	}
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

func _whereNthSubterm(tls *libc.TLS, pTerm uintptr, N int32) (r uintptr) {
	var v1 uintptr
	if int32((*TWhereTerm)(unsafe.Pointer(pTerm)).FeOperator) != 1024 {
		if N == 0 {
			v1 = pTerm
		} else {
			v1 = uintptr(0)
		}
		return v1
	}
	if N < (*TWhereAndInfo)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pTerm + 32)))).Fwc.FnTerm {
		return (*TWhereAndInfo)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pTerm + 32)))).Fwc.Fa + uintptr(N)*56
	}
	return uintptr(0)
}

func _wherePathMatchSubqueryOB(tls *libc.TLS, pLoop uintptr, iLoop int32, iCur int32, pOrderBy uintptr, pRevMask unsafe.Pointer, pOBSat unsafe.Pointer, wctrlFlags Tu16) (r int32) {
	var iOB, jSub int32
	var pOBExpr, pSubOB uintptr
	var rev, revIdx, sfOB, sfSub Tu8
	rev = uint8(0)
	revIdx = uint8(0)
	pSubOB = (*(*struct {
		FnEq          Tu16
		FnBtm         Tu16
		FnTop         Tu16
		FnDistinctCol Tu16
		FpIndex       uintptr
		FpOrderBy     uintptr
	})(unsafe.Pointer(pLoop + 24))).FpOrderBy
	iOB = 0
	for {
		if !(uint64(1)<<iOB&*(*TBitmask)(pOBSat) != 0) {
			break
		}
		goto _1
	_1:
		;
		iOB = iOB + 1
	}
	jSub = 0
	for {
		if !(jSub < (*TExprList)(unsafe.Pointer(pSubOB)).FnExpr && iOB < (*TExprList)(unsafe.Pointer(pOrderBy)).FnExpr) {
			break
		}
		if int32(*(*Tu16)(unsafe.Pointer(pSubOB + 8 + uintptr(jSub)*32 + 24))) == 0 {
			break
		}
		pOBExpr = (*(*TExprList_item)(unsafe.Pointer(pOrderBy + 8 + uintptr(iOB)*32))).FpExpr
		if int32((*TExpr)(unsafe.Pointer(pOBExpr)).Fop) != 168 && int32((*TExpr)(unsafe.Pointer(pOBExpr)).Fop) != 170 {
			break
		}
		if (*TExpr)(unsafe.Pointer(pOBExpr)).FiTable != iCur {
			break
		}
		if int32((*TExpr)(unsafe.Pointer(pOBExpr)).FiColumn) != int32(*(*Tu16)(unsafe.Pointer(pSubOB + 8 + uintptr(jSub)*32 + 24)))-1 {
			break
		}
		if int32(wctrlFlags)&64 == 0 {
			sfOB = (*(*TExprList_item)(unsafe.Pointer(pOrderBy + 8 + uintptr(iOB)*32))).Ffg.FsortFlags
			sfSub = (*(*TExprList_item)(unsafe.Pointer(pSubOB + 8 + uintptr(jSub)*32))).Ffg.FsortFlags
			if int32(sfSub)&2 != int32(sfOB)&2 {
				break
			}
			revIdx = uint8(int32(sfSub) & 1)
			if jSub > 0 {
				if int32(rev)^int32(revIdx) != int32(sfOB)&1 {
					break
				}
			} else {
				rev = uint8(int32(revIdx) ^ int32(sfOB)&1)
				if rev != 0 {
					if (*TWhereLoop)(unsafe.Pointer(pLoop)).FwsFlags&33554432 != 0 {
						break
					}
					*(*TBitmask)(pRevMask) |= uint64(1) << iLoop
				}
			}
		}
		*(*TBitmask)(pOBSat) |= uint64(1) << iOB
		goto _2
	_2:
		;
		jSub = jSub + 1
		iOB = iOB + 1
	}
	return libc.BoolInt32(jSub > 0)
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

func Xsqlite3_value_type(tls *libc.TLS, pVal uintptr) (r int32) {
	return int32(_aType[int32((*Tsqlite3_value)(unsafe.Pointer(pVal)).Fflags)&63])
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

func _exprNodeIsDeterministic(tls *libc.TLS, pWalker uintptr, pExpr uintptr) (r int32) {
	if int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 172 && libc.BoolInt32((*TExpr)(unsafe.Pointer(pExpr)).Fflags&uint32(1048576) != 0) == 0 {
		(*TWalker)(unsafe.Pointer(pWalker)).FeCode = uint16(0)
		return int32(WRC_Abort)
	}
	return WRC_Continue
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

func _isLimitTerm(tls *libc.TLS, pTerm uintptr) (r int32) {
	return libc.BoolInt32(int32((*TWhereTerm)(unsafe.Pointer(pTerm)).FeMatchOp) >= 73 && int32((*TWhereTerm)(unsafe.Pointer(pTerm)).FeMatchOp) <= 74)
}

func _operatorMask(tls *libc.TLS, op int32) (r Tu16) {
	var c Tu16
	if op >= 54 {
		c = uint16(int32(2) << (op - int32(54)))
	} else {
		if op == 50 {
			c = uint16(WO_IN)
		} else {
			if op == 51 {
				c = uint16(WO_ISNULL)
			} else {
				c = uint16(WO_IS)
			}
		}
	}
	return c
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

func _sqlite3Expr(tls *libc.TLS, db uintptr, op int32, zToken uintptr) (r uintptr) {
	var x TToken
	x.Fz = zToken
	x.Fn = uint32(_sqlite3Strlen30(tls, zToken))
	return _sqlite3ExprAlloc(tls, db, op, unsafe.Pointer(&x), 0)
}

func _sqlite3ExprUnmapAndDelete(tls *libc.TLS, pParse uintptr, p uintptr) {
	if p != 0 {
		if int32((*TParse)(unsafe.Pointer(pParse)).FeParseMode) >= 2 {
			_sqlite3RenameExprUnmap(tls, pParse, p)
		}
		_sqlite3ExprDeleteNN(tls, unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb), p)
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

func _sqlite3Utf8CharLen(tls *libc.TLS, zIn uintptr, nByte int32) (r1 int32) {
	var r int32
	var z, zTerm, v1 uintptr
	r = 0
	z = zIn
	if nByte >= 0 {
		zTerm = z + uintptr(nByte)
	} else {
		zTerm = uintptr(18446744073709551615)
	}
	for int32(*(*Tu8)(unsafe.Pointer(z))) != 0 && z < zTerm {
		v1 = z
		z = z + 1
		if int32(*(*Tu8)(unsafe.Pointer(v1))) >= 192 {
			for int32(*(*Tu8)(unsafe.Pointer(z)))&192 == 128 {
				z = z + 1
			}
		}
		r = r + 1
	}
	return r
}

func _sqlite3Utf8Read(tls *libc.TLS, pz unsafe.Pointer) (r Tu32) {
	var c uint32
	var v1 uintptr
	var v2 unsafe.Pointer
	v2 = pz
	v1 = *(*uintptr)(v2)
	*(*uintptr)(v2) = *(*uintptr)(v2) + 1
	c = uint32(*(*uint8)(unsafe.Pointer(v1)))
	if c >= 192 {
		c = uint32(_sqlite3Utf8Trans1[c-192])
		for int32(*(*uint8)(unsafe.Pointer(*(*uintptr)(pz))))&192 == 128 {
			v2 = pz
			v1 = *(*uintptr)(v2)
			*(*uintptr)(v2) = *(*uintptr)(v2) + 1
			c = c<<6 + uint32(int32(63)&int32(*(*uint8)(unsafe.Pointer(v1))))
		}
		if c < 128 || c&4294965248 == 55296 {
			c = uint32(0xFFFD)
		}
	}
	return c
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

func _sqlite3WhereExprUsageNN(tls *libc.TLS, pMaskSet uintptr, p uintptr) (r TBitmask) {
	if int32((*TExpr)(unsafe.Pointer(p)).Fop) == 168 && !((*TExpr)(unsafe.Pointer(p)).Fflags&uint32(32) != uint32(0)) {
		return _sqlite3WhereGetMask(tls, pMaskSet, (*TExpr)(unsafe.Pointer(p)).FiTable)
	} else {
		if (*TExpr)(unsafe.Pointer(p)).Fflags&uint32(8454144) != 0 {
			return uint64(0)
		}
	}
	return _sqlite3WhereExprUsageFull(tls, pMaskSet, p)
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

func _sqlite3WhereSplit(tls *libc.TLS, pWC uintptr, pExpr uintptr, op Tu8) {
	var pE2 uintptr
	pE2 = _sqlite3ExprSkipCollateAndLikely(tls, pExpr)
	(*TWhereClause)(unsafe.Pointer(pWC)).Fop = op
	if pE2 == 0 {
		return
	}
	if int32((*TExpr)(unsafe.Pointer(pE2)).Fop) != int32(op) {
		_whereClauseInsert(tls, pWC, pExpr, uint16(0))
	} else {
		_sqlite3WhereSplit(tls, pWC, (*TExpr)(unsafe.Pointer(pE2)).FpLeft, op)
		_sqlite3WhereSplit(tls, pWC, (*TExpr)(unsafe.Pointer(pE2)).FpRight, op)
	}
}

func _sqlite3WindowExtraAggFuncDepth(tls *libc.TLS, pWalker uintptr, pExpr uintptr) (r int32) {
	if int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 169 && int32((*TExpr)(unsafe.Pointer(pExpr)).Fop2) >= (*TWalker)(unsafe.Pointer(pWalker)).FwalkerDepth {
		(*TExpr)(unsafe.Pointer(pExpr)).Fop2 = (*TExpr)(unsafe.Pointer(pExpr)).Fop2 + 1
	}
	return WRC_Continue
}

func _strContainsChar(tls *libc.TLS, zStr uintptr, nStr int32, ch Tu32) (r int32) {
	var tst Tu32
	var z, zEnd, v2 uintptr
	var v1 uint32
	zEnd = zStr + uintptr(nStr)
	z = zStr
	for z < zEnd {
		if int32(*(*Tu8)(unsafe.Pointer(z))) < 128 {
			v2 = z
			z = z + 1
			v1 = uint32(*(*Tu8)(unsafe.Pointer(v2)))
		} else {
			v1 = _sqlite3Utf8Read(tls, unsafe.Pointer(&z))
		}
		tst = v1
		if tst == ch {
			return int32(1)
		}
	}
	return 0
}

func _unicodeFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr) {
	var z uintptr
	z = Xsqlite3_value_text(tls, *(*uintptr)(unsafe.Pointer(argv)))
	_ = argc
	if z != 0 && *(*uint8)(unsafe.Pointer(z)) != 0 {
		Xsqlite3_result_int(tls, context, int32(_sqlite3Utf8Read(tls, unsafe.Pointer(&z))))
	}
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

func _compoundHasDifferentAffinities(tls *libc.TLS, p uintptr) (r int32) {
	var aff int8
	var ii int32
	var pList, pSub1 uintptr
	pList = (*TSelect)(unsafe.Pointer(p)).FpEList
	ii = 0
	for {
		if !(ii < (*TExprList)(unsafe.Pointer(pList)).FnExpr) {
			break
		}
		aff = _sqlite3ExprAffinity(tls, (*(*TExprList_item)(unsafe.Pointer(pList + 8 + uintptr(ii)*32))).FpExpr)
		pSub1 = (*TSelect)(unsafe.Pointer(p)).FpPrior
		for {
			if !(pSub1 != 0) {
				break
			}
			if int32(_sqlite3ExprAffinity(tls, (*(*TExprList_item)(unsafe.Pointer((*TSelect)(unsafe.Pointer(pSub1)).FpEList + 8 + uintptr(ii)*32))).FpExpr)) != int32(aff) {
				return int32(1)
			}
			goto _2
		_2:
			;
			pSub1 = (*TSelect)(unsafe.Pointer(pSub1)).FpPrior
		}
		goto _1
	_1:
		;
		ii = ii + 1
	}
	return 0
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

func _sqlite3SubqueryDetach(tls *libc.TLS, db uintptr, pItem uintptr) (r uintptr) {
	var pSel uintptr
	pSel = (*TSubquery)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pItem + 72)))).FpSelect
	_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), *(*uintptr)(unsafe.Pointer(pItem + 72)))
	*(*uintptr)(unsafe.Pointer(pItem + 72)) = uintptr(0)
	libc.SetBitFieldPtr32Uint32(pItem+24+4, uint32(0), 2, 0x4)
	return pSel
}

func _substSelect(tls *libc.TLS, pSubst unsafe.Pointer, p uintptr, doPrior int32) {
	var i int32
	var pItem, pSrc, v1 uintptr
	var v2 bool
	if !(p != 0) {
		return
	}
	*(*int32)(unsafe.Add(pSubst, 20)) = *(*int32)(unsafe.Add(pSubst, 20)) + 1
	for {
		_substExprList(tls, pSubst, (*TSelect)(unsafe.Pointer(p)).FpEList)
		_substExprList(tls, pSubst, (*TSelect)(unsafe.Pointer(p)).FpGroupBy)
		_substExprList(tls, pSubst, (*TSelect)(unsafe.Pointer(p)).FpOrderBy)
		(*TSelect)(unsafe.Pointer(p)).FpHaving = _substExpr(tls, pSubst, (*TSelect)(unsafe.Pointer(p)).FpHaving)
		(*TSelect)(unsafe.Pointer(p)).FpWhere = _substExpr(tls, pSubst, (*TSelect)(unsafe.Pointer(p)).FpWhere)
		pSrc = (*TSelect)(unsafe.Pointer(p)).FpSrc
		i = (*TSrcList)(unsafe.Pointer(pSrc)).FnSrc
		pItem = pSrc + 8
		for {
			if !(i > 0) {
				break
			}
			if int32(*(*uint32)(unsafe.Pointer(pItem + 24 + 4))&0x4>>2) != 0 {
				_substSelect(tls, pSubst, (*TSubquery)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pItem + 72)))).FpSelect, int32(1))
			}
			if int32(*(*uint32)(unsafe.Pointer(pItem + 24 + 4))&0x8>>3) != 0 {
				_substExprList(tls, pSubst, *(*uintptr)(unsafe.Pointer(pItem + 48)))
			}
			goto _4
		_4:
			;
			i = i - 1
			pItem += 80
		}
		goto _3
	_3:
		;
		if v2 = doPrior != 0; v2 {
			v1 = (*TSelect)(unsafe.Pointer(p)).FpPrior
			p = v1
		}
		if !(v2 && v1 != 0) {
			break
		}
	}
	*(*int32)(unsafe.Add(pSubst, 20)) = *(*int32)(unsafe.Add(pSubst, 20)) - 1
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

func _addAggInfoColumn(tls *libc.TLS, db uintptr, pInfo uintptr) (r int32) {
	var i int32
	(*TAggInfo)(unsafe.Pointer(pInfo)).FaCol = _sqlite3ArrayAllocate(tls, db, (*TAggInfo)(unsafe.Pointer(pInfo)).FaCol, int32(32), pInfo+40, unsafe.Pointer(&i))
	return i
}

func _addAggInfoFunc(tls *libc.TLS, db uintptr, pInfo uintptr) (r int32) {
	var i int32
	(*TAggInfo)(unsafe.Pointer(pInfo)).FaFunc = _sqlite3ArrayAllocate(tls, db, (*TAggInfo)(unsafe.Pointer(pInfo)).FaFunc, int32(32), pInfo+56, unsafe.Pointer(&i))
	return i
}

func _exprNodeIsConstantOrGroupBy(tls *libc.TLS, pWalker uintptr, pExpr uintptr) (r int32) {
	var i int32
	var p, pColl, pGroupBy uintptr
	pGroupBy = *(*uintptr)(unsafe.Pointer(pWalker + 40))
	i = 0
	for {
		if !(i < (*TExprList)(unsafe.Pointer(pGroupBy)).FnExpr) {
			break
		}
		p = (*(*TExprList_item)(unsafe.Pointer(pGroupBy + 8 + uintptr(i)*32))).FpExpr
		if _sqlite3ExprCompare(tls, uintptr(0), pExpr, p, -int32(1)) < 2 {
			pColl = _sqlite3ExprNNCollSeq(tls, (*TWalker)(unsafe.Pointer(pWalker)).FpParse, p)
			if _sqlite3IsBinary(tls, pColl) != 0 {
				return int32(WRC_Prune)
			}
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	if (*TExpr)(unsafe.Pointer(pExpr)).Fflags&4096 != 0 {
		(*TWalker)(unsafe.Pointer(pWalker)).FeCode = uint16(0)
		return int32(WRC_Abort)
	}
	return _exprNodeIsConstant(tls, pWalker, pExpr)
}

func _markTermAsChild(tls *libc.TLS, pWC uintptr, iChild int32, iParent int32) {
	(*(*TWhereTerm)(unsafe.Pointer((*TWhereClause)(unsafe.Pointer(pWC)).Fa + uintptr(iChild)*56))).FiParent = iParent
	(*(*TWhereTerm)(unsafe.Pointer((*TWhereClause)(unsafe.Pointer(pWC)).Fa + uintptr(iChild)*56))).FtruthProb = (*(*TWhereTerm)(unsafe.Pointer((*TWhereClause)(unsafe.Pointer(pWC)).Fa + uintptr(iParent)*56))).FtruthProb
	(*(*TWhereTerm)(unsafe.Pointer((*TWhereClause)(unsafe.Pointer(pWC)).Fa + uintptr(iParent)*56))).FnChild = (*(*TWhereTerm)(unsafe.Pointer((*TWhereClause)(unsafe.Pointer(pWC)).Fa + uintptr(iParent)*56))).FnChild + 1
}

func _renumberCursorDoMapping(tls *libc.TLS, pWalker uintptr, piCursor uintptr) {
	var aCsrMap uintptr
	var iCsr int32
	aCsrMap = *(*uintptr)(unsafe.Pointer(pWalker + 40))
	iCsr = *(*int32)(unsafe.Pointer(piCursor))
	if iCsr < *(*int32)(unsafe.Pointer(aCsrMap)) && *(*int32)(unsafe.Pointer(aCsrMap + uintptr(iCsr+1)*4)) > 0 {
		*(*int32)(unsafe.Pointer(piCursor)) = *(*int32)(unsafe.Pointer(aCsrMap + uintptr(iCsr+1)*4))
	}
}

func _selectWindowRewriteSelectCb(tls *libc.TLS, pWalker uintptr, pSelect uintptr) (r int32) {
	var p, pSave uintptr
	p = *(*uintptr)(unsafe.Pointer(pWalker + 40))
	pSave = (*TWindowRewrite)(unsafe.Pointer(p)).FpSubSelect
	if pSave == pSelect {
		return WRC_Continue
	} else {
		(*TWindowRewrite)(unsafe.Pointer(p)).FpSubSelect = pSelect
		_sqlite3WalkSelect(tls, pWalker, pSelect)
		(*TWindowRewrite)(unsafe.Pointer(p)).FpSubSelect = pSave
	}
	return int32(WRC_Prune)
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

func _sqlite3ExprAnalyzeAggregates(tls *libc.TLS, pNC uintptr, pExpr uintptr) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var _ TWalker
	(*(*TWalker)(unsafe.Pointer(bp))).FxExprCallback = __ccgo_fp(_analyzeAggregate)
	(*(*TWalker)(unsafe.Pointer(bp))).FxSelectCallback = __ccgo_fp(_sqlite3WalkerDepthIncrease)
	(*(*TWalker)(unsafe.Pointer(bp))).FxSelectCallback2 = __ccgo_fp(_sqlite3WalkerDepthDecrease)
	(*(*TWalker)(unsafe.Pointer(bp))).FwalkerDepth = 0
	*(*uintptr)(unsafe.Add(unsafe.Pointer(&(*(*TWalker)(unsafe.Pointer(bp))).Fu), 0)) = pNC
	(*(*TWalker)(unsafe.Pointer(bp))).FpParse = uintptr(0)
	_sqlite3WalkExpr(tls, bp, pExpr)
}

func _sqlite3ExprCheckIN(tls *libc.TLS, pParse uintptr, pIn uintptr) (r int32) {
	var nVector int32
	nVector = _sqlite3ExprVectorSize(tls, (*TExpr)(unsafe.Pointer(pIn)).FpLeft)
	if (*TExpr)(unsafe.Pointer(pIn)).Fflags&4096 != 0 && !((*Tsqlite3)(unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb)).FmallocFailed != 0) {
		if nVector != (*TExprList)(unsafe.Pointer((*TSelect)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pIn + 32)))).FpEList)).FnExpr {
			_sqlite3SubselectError(tls, pParse, (*TExprList)(unsafe.Pointer((*TSelect)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pIn + 32)))).FpEList)).FnExpr, nVector)
			return int32(1)
		}
	} else {
		if nVector != 1 {
			_sqlite3VectorErrorMsg(tls, pParse, (*TExpr)(unsafe.Pointer(pIn)).FpLeft)
			return int32(1)
		}
	}
	return 0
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

func _substExprList(tls *libc.TLS, pSubst unsafe.Pointer, pList uintptr) {
	var i int32
	if pList == 0 {
		return
	}
	i = 0
	for {
		if !(i < (*TExprList)(unsafe.Pointer(pList)).FnExpr) {
			break
		}
		(*(*TExprList_item)(unsafe.Pointer(pList + 8 + uintptr(i)*32))).FpExpr = _substExpr(tls, pSubst, (*(*TExprList_item)(unsafe.Pointer(pList + 8 + uintptr(i)*32))).FpExpr)
		goto _1
	_1:
		;
		i = i + 1
	}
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

type TWhereAndInfo = struct{ Fwc TWhereClause }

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

type TWherePath = struct {
	FmaskLoop  TBitmask
	FrevLoop   TBitmask
	FnRow      TLogEst
	FrCost     TLogEst
	FrUnsort   TLogEst
	FisOrdered Ti8
	FaLoop     uintptr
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

func _sqlite3HeapNearlyFull(tls *libc.TLS) (r int32) {
	return libc.AtomicLoadNInt32(uintptr(unsafe.Pointer(&_mem0))+24, int32(0))
}
