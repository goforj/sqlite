//go:build linux && amd64

// Code generated from modernc.org/sqlite v1.63.0. DO NOT EDIT.
package sqlpart1

import (
	libc "modernc.org/libc"
	unsafe "unsafe"
)

var _ unsafe.Pointer

func callbackXsqlite3_value_text16be() func(tls *libc.TLS, pVal uintptr) (r uintptr) {
	return Xsqlite3_value_text16be
}
func callbackXsqlite3_vtab_in_first() func(tls *libc.TLS, pVal uintptr, ppOut uintptr) (r int32) {
	return Xsqlite3_vtab_in_first
}
func callback_fts5ExprNodeNext_STRING() func(tls *libc.TLS, pExpr uintptr, pNode uintptr, bFromValid int32, iFrom Ti64) (r int32) {
	return _fts5ExprNodeNext_STRING
}
func callbackXsqlite3_open() func(tls *libc.TLS, zFilename uintptr, ppDb uintptr) (r int32) {
	return Xsqlite3_open
}

//go:linkname _sqlite3ValueText goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ValueText
func _sqlite3ValueText(tls *libc.TLS, pVal uintptr, enc Tu8) (r uintptr)

//go:linkname _valueFromValueList goforj.dev/sqlite/internal/engine/sqlpart11._valueFromValueList
func _valueFromValueList(tls *libc.TLS, pVal uintptr, ppOut uintptr, bNext int32) (r int32)

//go:linkname _sqlite3DbFree__ccgo_gp goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbFree__ccgo_gp
func _sqlite3DbFree__ccgo_gp(tls *libc.TLS, db unsafe.Pointer, p uintptr)

//go:linkname _sqlite3DbFreeNN goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbFreeNN
func _sqlite3DbFreeNN(tls *libc.TLS, db unsafe.Pointer, p uintptr)

//go:linkname _fts5CacheInstArray goforj.dev/sqlite/internal/engine/sqlpart4._fts5CacheInstArray
func _fts5CacheInstArray(tls *libc.TLS, pCsr uintptr) (r int32)

//go:linkname _fts5ParseTokenize__ccgo_gp goforj.dev/sqlite/internal/engine/sqlpart4._fts5ParseTokenize__ccgo_gp
func _fts5ParseTokenize__ccgo_gp(tls *libc.TLS, pContext unsafe.Pointer, tflags int32, pToken uintptr, nToken int32, iUnused1 int32, iUnused2 int32) (r int32)

//go:linkname _sqlite3ExprCodeExprList goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ExprCodeExprList
func _sqlite3ExprCodeExprList(tls *libc.TLS, pParse uintptr, pList uintptr, target int32, srcReg int32, flags Tu8) (r int32)

//go:linkname _sqlite3DbMallocRawNN goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbMallocRawNN
func _sqlite3DbMallocRawNN(tls *libc.TLS, db uintptr, n Tu64) (r uintptr)

//go:linkname _exprINAffinity goforj.dev/sqlite/internal/engine/sqlpart9._exprINAffinity
func _exprINAffinity(tls *libc.TLS, pParse uintptr, pExpr uintptr) (r uintptr)

//go:linkname _findCompatibleInRhsSubrtn goforj.dev/sqlite/internal/engine/sqlpart4._findCompatibleInRhsSubrtn
func _findCompatibleInRhsSubrtn(tls *libc.TLS, pParse uintptr, pExpr uintptr, pNewSig uintptr) (r int32)

//go:linkname _sqlite3VdbeAddOp3 goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3VdbeAddOp3
func _sqlite3VdbeAddOp3(tls *libc.TLS, p uintptr, op int32, p1 int32, p2 int32, p3 int32) (r int32)

//go:linkname _sqlite3VdbeExplain goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3VdbeExplain
func _sqlite3VdbeExplain(tls *libc.TLS, pParse uintptr, bPush Tu8, zFmt uintptr, va uintptr) (r int32)

//go:linkname __ccgo_ts goforj.dev/sqlite/internal/engine/sqlbase.__ccgo_ts
var __ccgo_ts uintptr

//go:linkname _sqlite3VdbeGetOp goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeGetOp
func _sqlite3VdbeGetOp(tls *libc.TLS, p uintptr, addr int32) (r uintptr)

//go:linkname _sqlite3VdbeChangeP4 goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3VdbeChangeP4
func _sqlite3VdbeChangeP4(tls *libc.TLS, p uintptr, addr int32, _zP4 uintptr, n int32)

//go:linkname _sqlite3ExprVectorSize goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ExprVectorSize
func _sqlite3ExprVectorSize(tls *libc.TLS, pExpr uintptr) (r int32)

//go:linkname _sqlite3KeyInfoAlloc goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3KeyInfoAlloc
func _sqlite3KeyInfoAlloc(tls *libc.TLS, db uintptr, N int32, X int32) (r uintptr)

//go:linkname _sqlite3VectorFieldSubexpr goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3VectorFieldSubexpr
func _sqlite3VectorFieldSubexpr(tls *libc.TLS, pVector uintptr, i int32) (r uintptr)

//go:linkname _sqlite3BinaryCompareCollSeq goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3BinaryCompareCollSeq
func _sqlite3BinaryCompareCollSeq(tls *libc.TLS, pParse uintptr, pLeft uintptr, pRight uintptr) (r uintptr)

//go:linkname _sqlite3IsBinary goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3IsBinary
func _sqlite3IsBinary(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _sqlite3SelectDup goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3SelectDup
func _sqlite3SelectDup(tls *libc.TLS, db uintptr, pDup uintptr, flags int32) (r uintptr)

//go:linkname _sqlite3GetVdbe goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3GetVdbe
func _sqlite3GetVdbe(tls *libc.TLS, pParse uintptr) (r uintptr)

//go:linkname _sqlite3AuthCheck goforj.dev/sqlite/internal/engine/sqlbase._sqlite3AuthCheck
func _sqlite3AuthCheck(tls *libc.TLS, pParse uintptr, code int32, zArg1 uintptr, zArg2 uintptr, zArg3 uintptr) (r int32)

//go:linkname _sqlite3ParserAddCleanup goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3ParserAddCleanup
func _sqlite3ParserAddCleanup(tls *libc.TLS, pParse uintptr, __ccgo_fp_xCleanup uintptr, pPtr uintptr) (r uintptr)

//go:linkname _sqlite3SelectPrep goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3SelectPrep
func _sqlite3SelectPrep(tls *libc.TLS, pParse uintptr, p uintptr, pOuterNC uintptr)

//go:linkname _sameSrcAlias goforj.dev/sqlite/internal/engine/sqlpart11._sameSrcAlias
func _sameSrcAlias(tls *libc.TLS, p0 uintptr, pSrc uintptr) (r int32)

//go:linkname _sqlite3ErrorMsg goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ErrorMsg
func _sqlite3ErrorMsg(tls *libc.TLS, pParse unsafe.Pointer, zFormat uintptr, va uintptr)

//go:linkname _sqlite3GenerateColumnNames goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3GenerateColumnNames
func _sqlite3GenerateColumnNames(tls *libc.TLS, pParse uintptr, pSelect unsafe.Pointer)

//go:linkname _sqlite3WindowRewrite goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3WindowRewrite
func _sqlite3WindowRewrite(tls *libc.TLS, pParse uintptr, p uintptr) (r int32)

//go:linkname _sqlite3ExprImpliesNonNullRow goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3ExprImpliesNonNullRow
func _sqlite3ExprImpliesNonNullRow(tls *libc.TLS, p uintptr, iTab int32, isRJ int32) (r int32)

//go:linkname _unsetJoinExpr goforj.dev/sqlite/internal/engine/sqlpart7._unsetJoinExpr
func _unsetJoinExpr(tls *libc.TLS, p uintptr, iTable int32, nullable int32)

//go:linkname _flattenSubquery goforj.dev/sqlite/internal/engine/sqlpart7._flattenSubquery
func _flattenSubquery(tls *libc.TLS, pParse uintptr, p uintptr, iFrom int32, isAgg int32) (r int32)

//go:linkname _codeDistinct goforj.dev/sqlite/internal/engine/sqlpart11._codeDistinct
func _codeDistinct(tls *libc.TLS, pParse uintptr, eTnctType int32, iTab int32, addrRepeat int32, pEList uintptr, regElem int32) (r int32)

//go:linkname _fixDistinctOpenEph goforj.dev/sqlite/internal/engine/sqlpart2._fixDistinctOpenEph
func _fixDistinctOpenEph(tls *libc.TLS, pParse uintptr, eTnctType int32, iVal int32, iOpenEphAddr int32)

//go:linkname _sqlite3GetTempRange goforj.dev/sqlite/internal/engine/sqlbase._sqlite3GetTempRange
func _sqlite3GetTempRange(tls *libc.TLS, pParse uintptr, nReg int32) (r int32)

//go:linkname _sqlite3VdbeAddOp4Int goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3VdbeAddOp4Int
func _sqlite3VdbeAddOp4Int(tls *libc.TLS, p uintptr, op int32, p1 int32, p2 int32, p3 int32, p4 int32) (r int32)

//go:linkname _sqlite3VdbeMakeLabel goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeMakeLabel
func _sqlite3VdbeMakeLabel(tls *libc.TLS, pParse unsafe.Pointer) (r int32)

//go:linkname _sqlite3ExprCodeMove goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3ExprCodeMove
func _sqlite3ExprCodeMove(tls *libc.TLS, pParse uintptr, iFrom int32, iTo int32, nReg int32)

//go:linkname _sqlite3KeyInfoFromExprList goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3KeyInfoFromExprList
func _sqlite3KeyInfoFromExprList(tls *libc.TLS, pParse uintptr, pList uintptr, iStart int32, nExtra int32) (r uintptr)

//go:linkname _sqlite3GetTempReg goforj.dev/sqlite/internal/engine/sqlbase._sqlite3GetTempReg
func _sqlite3GetTempReg(tls *libc.TLS, pParse uintptr) (r int32)

//go:linkname _sqlite3VdbeChangeP5 goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeChangeP5
func _sqlite3VdbeChangeP5(tls *libc.TLS, p uintptr, p5 Tu16)

//go:linkname _sqlite3ReleaseTempReg goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ReleaseTempReg
func _sqlite3ReleaseTempReg(tls *libc.TLS, pParse uintptr, iReg int32)

//go:linkname _sqlite3ReleaseTempRange goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ReleaseTempRange
func _sqlite3ReleaseTempRange(tls *libc.TLS, pParse uintptr, iReg int32, nReg int32)

//go:linkname _sqlite3VdbeAddOp4 goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3VdbeAddOp4
func _sqlite3VdbeAddOp4(tls *libc.TLS, p uintptr, op int32, p1 int32, p2 int32, p3 int32, zP4 uintptr, p4type int32) (r int32)

//go:linkname _sqlite3VdbeGetBoundValue goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3VdbeGetBoundValue
func _sqlite3VdbeGetBoundValue(tls *libc.TLS, v uintptr, iVar int32, aff Tu8) (r uintptr)

//go:linkname _aType goforj.dev/sqlite/internal/engine/sqlbase._aType
var _aType [64]Tu8

//go:linkname _sqlite3VdbeIntValue goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeIntValue
func _sqlite3VdbeIntValue(tls *libc.TLS, pMem uintptr) (r Ti64)

//go:linkname _sqlite3ValueFree goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ValueFree
func _sqlite3ValueFree(tls *libc.TLS, v uintptr)

//go:linkname _sqlite3VdbeReprepareOnBind goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3VdbeReprepareOnBind
func _sqlite3VdbeReprepareOnBind(tls *libc.TLS, v uintptr, iVar int32, bSmallint int32)

//go:linkname _sqlite3LogEst goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3LogEst
func _sqlite3LogEst(tls *libc.TLS, x Tu64) (r TLogEst)

//go:linkname _sqlite3ExprCode goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3ExprCode
func _sqlite3ExprCode(tls *libc.TLS, pParse uintptr, pExpr uintptr, target int32)

//go:linkname _sqlite3MayAbort goforj.dev/sqlite/internal/engine/sqlbase._sqlite3MayAbort
func _sqlite3MayAbort(tls *libc.TLS, pParse uintptr)

//go:linkname _multiSelectByMergeKeyInfo goforj.dev/sqlite/internal/engine/sqlpart2._multiSelectByMergeKeyInfo
func _multiSelectByMergeKeyInfo(tls *libc.TLS, pParse uintptr, p uintptr, nExtra int32) (r uintptr)

//go:linkname _multiSelectCollSeq goforj.dev/sqlite/internal/engine/sqlpart2._multiSelectCollSeq
func _multiSelectCollSeq(tls *libc.TLS, pParse uintptr, p uintptr, iCol int32) (r uintptr)

//go:linkname _sqlite3VdbeResolveLabel goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3VdbeResolveLabel
func _sqlite3VdbeResolveLabel(tls *libc.TLS, v uintptr, x int32)

//go:linkname _sqlite3ExprListDelete goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ExprListDelete
func _sqlite3ExprListDelete(tls *libc.TLS, db unsafe.Pointer, pList uintptr)

//go:linkname _sqlite3ExprInt32 goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ExprInt32
func _sqlite3ExprInt32(tls *libc.TLS, db uintptr, iVal int32) (r uintptr)

//go:linkname _sqlite3ExprListAppend goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3ExprListAppend
func _sqlite3ExprListAppend(tls *libc.TLS, pParse uintptr, pList uintptr, pExpr uintptr) (r uintptr)

//go:linkname _sqlite3ExprListDup goforj.dev/sqlite/internal/engine/sqlinit._sqlite3ExprListDup
func _sqlite3ExprListDup(tls *libc.TLS, db uintptr, p uintptr, flags int32) (r uintptr)

//go:linkname _sqlite3ResolveOrderGroupBy goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3ResolveOrderGroupBy
func _sqlite3ResolveOrderGroupBy(tls *libc.TLS, pParse uintptr, pSelect uintptr, pOrderBy uintptr, zType uintptr) (r int32)

//go:linkname _sqlite3ExprDelete goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ExprDelete
func _sqlite3ExprDelete(tls *libc.TLS, db unsafe.Pointer, p uintptr)

//go:linkname _sqlite3SelectOpName goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3SelectOpName
func _sqlite3SelectOpName(tls *libc.TLS, id int32) (r uintptr)

//go:linkname _sqlite3VdbeEndCoroutine goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3VdbeEndCoroutine
func _sqlite3VdbeEndCoroutine(tls *libc.TLS, v uintptr, regYield int32)

//go:linkname _sqlite3KeyInfoRef goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3KeyInfoRef
func _sqlite3KeyInfoRef(tls *libc.TLS, p uintptr) (r uintptr)

//go:linkname _sqlite3KeyInfoUnref goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3KeyInfoUnref
func _sqlite3KeyInfoUnref(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3LogEstAdd goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3LogEstAdd
func _sqlite3LogEstAdd(tls *libc.TLS, a TLogEst, b TLogEst) (r TLogEst)

//go:linkname _sqlite3VdbeExplainParent goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3VdbeExplainParent
func _sqlite3VdbeExplainParent(tls *libc.TLS, pParse uintptr) (r int32)

//go:linkname _sqlite3ExprDup goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3ExprDup
func _sqlite3ExprDup(tls *libc.TLS, db uintptr, p uintptr, flags int32) (r uintptr)

//go:linkname _existsToJoin goforj.dev/sqlite/internal/engine/sqlpart7._existsToJoin
func _existsToJoin(tls *libc.TLS, pParse uintptr, p uintptr, pWhere uintptr)

//go:linkname _propagateConstants goforj.dev/sqlite/internal/engine/sqlpart7._propagateConstants
func _propagateConstants(tls *libc.TLS, pParse uintptr, p uintptr) (r int32)

//go:linkname _countOfViewOptimization goforj.dev/sqlite/internal/engine/sqlpart7._countOfViewOptimization
func _countOfViewOptimization(tls *libc.TLS, pParse uintptr, p uintptr) (r int32)

//go:linkname _sqlite3SchemaToIndex goforj.dev/sqlite/internal/engine/sqlbase._sqlite3SchemaToIndex
func _sqlite3SchemaToIndex(tls *libc.TLS, db uintptr, pSchema uintptr) (r int32)

//go:linkname _sqlite3SelectExprHeight goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3SelectExprHeight
func _sqlite3SelectExprHeight(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _pushDownWhereTerms goforj.dev/sqlite/internal/engine/sqlpart7._pushDownWhereTerms
func _pushDownWhereTerms(tls *libc.TLS, pParse uintptr, pSubq uintptr, pWhere uintptr, pSrcList uintptr, iSrc int32) (r int32)

//go:linkname _disableUnusedSubqueryResultColumns goforj.dev/sqlite/internal/engine/sqlpart3._disableUnusedSubqueryResultColumns
func _disableUnusedSubqueryResultColumns(tls *libc.TLS, pItem uintptr) (r int32)

//go:linkname _fromClauseTermCanBeCoroutine goforj.dev/sqlite/internal/engine/sqlpart2._fromClauseTermCanBeCoroutine
func _fromClauseTermCanBeCoroutine(tls *libc.TLS, pParse uintptr, pTabList uintptr, i int32, selFlags int32) (r int32)

//go:linkname _sqlite3ClearTempRegCache goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3ClearTempRegCache
func _sqlite3ClearTempRegCache(tls *libc.TLS, pParse uintptr)

//go:linkname _isSelfJoinView goforj.dev/sqlite/internal/engine/sqlpart2._isSelfJoinView
func _isSelfJoinView(tls *libc.TLS, pTabList uintptr, pThis uintptr, iFirst int32, iEnd int32) (r uintptr)

//go:linkname _sqlite3CopySortOrder goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3CopySortOrder
func _sqlite3CopySortOrder(tls *libc.TLS, p1 uintptr, p2 uintptr) (r int32)

//go:linkname _sqlite3ExprListCompare goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ExprListCompare
func _sqlite3ExprListCompare(tls *libc.TLS, pA uintptr, pB uintptr, iTab int32) (r int32)

//go:linkname _sqlite3WindowCodeInit goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3WindowCodeInit
func _sqlite3WindowCodeInit(tls *libc.TLS, pParse uintptr, pSelect uintptr)

//go:linkname _sqlite3WhereBegin goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3WhereBegin
func _sqlite3WhereBegin(tls *libc.TLS, pParse uintptr, pTabList uintptr, pWhere uintptr, pOrderBy uintptr, pResultSet uintptr, pSelect uintptr, wctrlFlags Tu16, iAuxArg int32) (r uintptr)

//go:linkname _sqlite3WhereIsOrdered goforj.dev/sqlite/internal/engine/sqlpart4._sqlite3WhereIsOrdered
func _sqlite3WhereIsOrdered(tls *libc.TLS, pWInfo uintptr) (r int32)

//go:linkname _sqlite3WhereOrderByLimitOptLabel goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3WhereOrderByLimitOptLabel
func _sqlite3WhereOrderByLimitOptLabel(tls *libc.TLS, pWInfo uintptr) (r int32)

//go:linkname _sqlite3VdbeChangeToNoop goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3VdbeChangeToNoop
func _sqlite3VdbeChangeToNoop(tls *libc.TLS, p uintptr, addr int32) (r int32)

//go:linkname _sqlite3WindowCodeStep goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3WindowCodeStep
func _sqlite3WindowCodeStep(tls *libc.TLS, pParse uintptr, p uintptr, pWInfo uintptr, regGosub int32, addrGosub int32)

//go:linkname _sqlite3WhereEnd goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3WhereEnd
func _sqlite3WhereEnd(tls *libc.TLS, pWInfo uintptr)

//go:linkname _sqlite3DbMallocZero goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbMallocZero
func _sqlite3DbMallocZero(tls *libc.TLS, db uintptr, n Tu64) (r uintptr)

//go:linkname _sqlite3ExprAnalyzeAggList goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ExprAnalyzeAggList
func _sqlite3ExprAnalyzeAggList(tls *libc.TLS, pNC uintptr, pList uintptr)

//go:linkname _havingToWhere goforj.dev/sqlite/internal/engine/sqlpart7._havingToWhere
func _havingToWhere(tls *libc.TLS, pParse uintptr, p uintptr)

//go:linkname _sqlite3ExprAnalyzeAggregates goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ExprAnalyzeAggregates
func _sqlite3ExprAnalyzeAggregates(tls *libc.TLS, pNC uintptr, pExpr uintptr)

//go:linkname _sqlite3StrICmp goforj.dev/sqlite/internal/engine/sqlbase._sqlite3StrICmp
func _sqlite3StrICmp(tls *libc.TLS, zLeft uintptr, zRight uintptr) (r int32)

//go:linkname _analyzeAggFuncArgs goforj.dev/sqlite/internal/engine/sqlpart7._analyzeAggFuncArgs
func _analyzeAggFuncArgs(tls *libc.TLS, pAggInfo uintptr, pNC uintptr)

//go:linkname _sqlite3ExprNullRegisterRange goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ExprNullRegisterRange
func _sqlite3ExprNullRegisterRange(tls *libc.TLS, pParse uintptr, iReg int32, nReg int32)

//go:linkname _optimizeAggregateUseOfIndexedExpr goforj.dev/sqlite/internal/engine/sqlpart7._optimizeAggregateUseOfIndexedExpr
func _optimizeAggregateUseOfIndexedExpr(tls *libc.TLS, pParse uintptr, pSelect uintptr, pAggInfo uintptr, pNC uintptr)

//go:linkname _assignAggregateRegisters goforj.dev/sqlite/internal/engine/sqlpart9._assignAggregateRegisters
func _assignAggregateRegisters(tls *libc.TLS, pParse uintptr, pAggInfo uintptr)

//go:linkname _aggregateConvertIndexedExprRefToColumn goforj.dev/sqlite/internal/engine/sqlpart7._aggregateConvertIndexedExprRefToColumn
func _aggregateConvertIndexedExprRefToColumn(tls *libc.TLS, pAggInfo uintptr)

//go:linkname _sqlite3ExprSkipCollateAndLikely goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ExprSkipCollateAndLikely
func _sqlite3ExprSkipCollateAndLikely(tls *libc.TLS, pExpr uintptr) (r uintptr)

//go:linkname _sqlite3ExprToRegister goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3ExprToRegister
func _sqlite3ExprToRegister(tls *libc.TLS, pExpr uintptr, iReg int32)

//go:linkname _updateAccumulator goforj.dev/sqlite/internal/engine/sqlinit._updateAccumulator
func _updateAccumulator(tls *libc.TLS, pParse uintptr, regAcc int32, pAggInfo uintptr, eDistinctType int32)

//go:linkname _finalizeAggFunctions goforj.dev/sqlite/internal/engine/sqlpart11._finalizeAggFunctions
func _finalizeAggFunctions(tls *libc.TLS, pParse uintptr, pAggInfo uintptr)

//go:linkname _sqlite3ExprIfFalse goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3ExprIfFalse
func _sqlite3ExprIfFalse(tls *libc.TLS, pParse uintptr, pExpr uintptr, dest int32, jumpIfNull int32)

//go:linkname _resetAccumulator goforj.dev/sqlite/internal/engine/sqlpart2._resetAccumulator
func _resetAccumulator(tls *libc.TLS, pParse uintptr, pAggInfo uintptr)

//go:linkname _isSimpleCount goforj.dev/sqlite/internal/engine/sqlpart7._isSimpleCount
func _isSimpleCount(tls *libc.TLS, p uintptr, pAggInfo uintptr) (r uintptr)

//go:linkname _sqlite3CodeVerifySchema goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3CodeVerifySchema
func _sqlite3CodeVerifySchema(tls *libc.TLS, pParse uintptr, iDb int32)

//go:linkname _sqlite3TableLock goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3TableLock
func _sqlite3TableLock(tls *libc.TLS, pParse uintptr, iDb int32, iTab TPgno, isWriteLock Tu8, zName uintptr)

//go:linkname _sqlite3PrimaryKeyIndex goforj.dev/sqlite/internal/engine/sqlbase._sqlite3PrimaryKeyIndex
func _sqlite3PrimaryKeyIndex(tls *libc.TLS, pTab uintptr) (r uintptr)

//go:linkname _sqlite3KeyInfoOfIndex goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3KeyInfoOfIndex
func _sqlite3KeyInfoOfIndex(tls *libc.TLS, pParse uintptr, pIdx uintptr) (r uintptr)

//go:linkname _explainSimpleCount goforj.dev/sqlite/internal/engine/sqlpart6._explainSimpleCount
func _explainSimpleCount(tls *libc.TLS, pParse uintptr, pTab uintptr, pIdx uintptr)

//go:linkname _sqlite3WhereMinMaxOptEarlyOut goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3WhereMinMaxOptEarlyOut
func _sqlite3WhereMinMaxOptEarlyOut(tls *libc.TLS, v uintptr, pWInfo uintptr)

//go:linkname _explainTempTable goforj.dev/sqlite/internal/engine/sqlpart6._explainTempTable
func _explainTempTable(tls *libc.TLS, pParse uintptr, zUsage uintptr)

//go:linkname _sqlite3SelectDelete goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3SelectDelete
func _sqlite3SelectDelete(tls *libc.TLS, db unsafe.Pointer, p uintptr)

//go:linkname _sqlite3ExprAffinity goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3ExprAffinity
func _sqlite3ExprAffinity(tls *libc.TLS, pExpr uintptr) (r int8)

//go:linkname _sqlite3ExprCollSeq goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3ExprCollSeq
func _sqlite3ExprCollSeq(tls *libc.TLS, pParse uintptr, pExpr uintptr) (r uintptr)

//go:linkname _exprIsConst goforj.dev/sqlite/internal/engine/sqlpart7._exprIsConst
func _exprIsConst(tls *libc.TLS, pParse uintptr, p uintptr, initFlag int32) (r int32)

//go:linkname _sqlite3PExpr goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3PExpr
func _sqlite3PExpr(tls *libc.TLS, pParse uintptr, op int32, pLeft uintptr, pRight uintptr) (r uintptr)

//go:linkname _sqlite3ExprCanReturnSubtype goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ExprCanReturnSubtype
func _sqlite3ExprCanReturnSubtype(tls *libc.TLS, pParse uintptr, pExpr uintptr) (r int32)

//go:linkname _sqlite3TableAffinity goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3TableAffinity
func _sqlite3TableAffinity(tls *libc.TLS, v uintptr, pTab uintptr, iReg int32)

//go:linkname _exprColumnFlagUnion goforj.dev/sqlite/internal/engine/sqlpart9._exprColumnFlagUnion
func _exprColumnFlagUnion(tls *libc.TLS, pWalker uintptr, pExpr uintptr) (r int32)

//go:linkname _sqlite3WalkExpr goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3WalkExpr
func _sqlite3WalkExpr(tls *libc.TLS, pWalker uintptr, pExpr uintptr) (r int32)

//go:linkname _sqlite3ColumnExpr goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3ColumnExpr
func _sqlite3ColumnExpr(tls *libc.TLS, pTab uintptr, pCol uintptr) (r uintptr)

//go:linkname _sqlite3TableColumnToStorage goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3TableColumnToStorage
func _sqlite3TableColumnToStorage(tls *libc.TLS, pTab uintptr, iCol Ti16) (r Ti16)

//go:linkname _sqlite3ExprCodeGeneratedColumn goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3ExprCodeGeneratedColumn
func _sqlite3ExprCodeGeneratedColumn(tls *libc.TLS, pParse uintptr, pTab uintptr, pCol uintptr, regOut int32)

//go:linkname _sqlite3CtypeMap goforj.dev/sqlite/internal/engine/sqlbase._sqlite3CtypeMap
var _sqlite3CtypeMap [256]uint8

//go:linkname _sqlite3HexToInt goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3HexToInt
func _sqlite3HexToInt(tls *libc.TLS, h int32) (r Tu8)

//go:linkname _sqlite3Atoi64 goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Atoi64
func _sqlite3Atoi64(tls *libc.TLS, zNum uintptr, pNum unsafe.Pointer, length int32, enc Tu8) (r int32)

//go:linkname _sqlite3ShadowTableName goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3ShadowTableName
func _sqlite3ShadowTableName(tls *libc.TLS, db uintptr, zName uintptr) (r int32)

//go:linkname _sqlite3ColumnType goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3ColumnType
func _sqlite3ColumnType(tls *libc.TLS, pCol uintptr, zDflt uintptr) (r uintptr)

//go:linkname _convertToWithoutRowidTable goforj.dev/sqlite/internal/engine/sqlpart5._convertToWithoutRowidTable
func _convertToWithoutRowidTable(tls *libc.TLS, pParse uintptr, pTab uintptr)

//go:linkname _sqlite3ResolveSelfReference goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3ResolveSelfReference
func _sqlite3ResolveSelfReference(tls *libc.TLS, pParse uintptr, pTab uintptr, type1 int32, pExpr uintptr, pList uintptr) (r int32)

//go:linkname _sqlite3ColumnSetExpr goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ColumnSetExpr
func _sqlite3ColumnSetExpr(tls *libc.TLS, pParse uintptr, pTab uintptr, pCol uintptr, pExpr uintptr)

//go:linkname _sqlite3ExprAlloc goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3ExprAlloc
func _sqlite3ExprAlloc(tls *libc.TLS, db uintptr, op int32, pToken unsafe.Pointer, dequote int32) (r uintptr)

//go:linkname _estimateTableWidth goforj.dev/sqlite/internal/engine/sqlpart11._estimateTableWidth
func _estimateTableWidth(tls *libc.TLS, pTab uintptr)

//go:linkname _estimateIndexWidth goforj.dev/sqlite/internal/engine/sqlpart5._estimateIndexWidth
func _estimateIndexWidth(tls *libc.TLS, pIdx uintptr)

//go:linkname _sqlite3ResultSetOfSelect goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3ResultSetOfSelect
func _sqlite3ResultSetOfSelect(tls *libc.TLS, pParse uintptr, pSelect uintptr, aff int8) (r uintptr)

//go:linkname _sqlite3DeleteTable goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3DeleteTable
func _sqlite3DeleteTable(tls *libc.TLS, db unsafe.Pointer, pTable uintptr)

//go:linkname _createTableStmt goforj.dev/sqlite/internal/engine/sqlpart5._createTableStmt
func _createTableStmt(tls *libc.TLS, db uintptr, p uintptr) (r uintptr)

//go:linkname _sqlite3MPrintf goforj.dev/sqlite/internal/engine/sqlbase._sqlite3MPrintf
func _sqlite3MPrintf(tls *libc.TLS, db uintptr, zFormat uintptr, va uintptr) (r uintptr)

//go:linkname _sqlite3NestedParse goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3NestedParse
func _sqlite3NestedParse(tls *libc.TLS, pParse uintptr, zFormat uintptr, va uintptr)

//go:linkname _sqlite3VdbeAddParseSchemaOp goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3VdbeAddParseSchemaOp
func _sqlite3VdbeAddParseSchemaOp(tls *libc.TLS, p uintptr, iDb int32, zWhere uintptr, p5 Tu16)

//go:linkname _sqlite3HashInsert goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3HashInsert
func _sqlite3HashInsert(tls *libc.TLS, pH uintptr, pKey uintptr, data uintptr) (r uintptr)

//go:linkname _sqlite3OomFault goforj.dev/sqlite/internal/engine/sqlbase._sqlite3OomFault
func _sqlite3OomFault(tls *libc.TLS, db uintptr) (r uintptr)

//go:linkname _sqlite3FinishCoding goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3FinishCoding
func _sqlite3FinishCoding(tls *libc.TLS, pParse uintptr)

//go:linkname _sqlite3BeginTransaction goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3BeginTransaction
func _sqlite3BeginTransaction(tls *libc.TLS, pParse uintptr, type1 int32)

//go:linkname _sqlite3EndTransaction goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3EndTransaction
func _sqlite3EndTransaction(tls *libc.TLS, pParse uintptr, eType int32)

//go:linkname _sqlite3Savepoint goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3Savepoint
func _sqlite3Savepoint(tls *libc.TLS, pParse uintptr, op int32, pName uintptr)

//go:linkname _sqlite3StartTable goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3StartTable
func _sqlite3StartTable(tls *libc.TLS, pParse uintptr, pName1 uintptr, pName2 uintptr, isTemp int32, isView int32, isVirtual int32, noErr int32)

//go:linkname _disableLookaside goforj.dev/sqlite/internal/engine/sqlpart5._disableLookaside
func _disableLookaside(tls *libc.TLS, pParse uintptr)

//go:linkname Xsqlite3_strnicmp goforj.dev/sqlite/internal/engine/sqlpart8.Xsqlite3_strnicmp
func Xsqlite3_strnicmp(tls *libc.TLS, zLeft uintptr, zRight uintptr, N int32) (r int32)

//go:linkname _sqlite3AddColumn goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3AddColumn
func _sqlite3AddColumn(tls *libc.TLS, pParse uintptr, sName TToken, sType TToken)

//go:linkname _sqlite3AddDefaultValue goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3AddDefaultValue
func _sqlite3AddDefaultValue(tls *libc.TLS, pParse uintptr, pExpr uintptr, zStart uintptr, zEnd uintptr)

//go:linkname _tokenExpr goforj.dev/sqlite/internal/engine/sqlpart5._tokenExpr
func _tokenExpr(tls *libc.TLS, pParse uintptr, op int32, t TToken) (r uintptr)

//go:linkname _sqlite3ExprIdToTrueFalse goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ExprIdToTrueFalse
func _sqlite3ExprIdToTrueFalse(tls *libc.TLS, pExpr uintptr) (r int32)

//go:linkname _sqlite3AddNotNull goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3AddNotNull
func _sqlite3AddNotNull(tls *libc.TLS, pParse uintptr, onError int32)

//go:linkname _sqlite3AddPrimaryKey goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3AddPrimaryKey
func _sqlite3AddPrimaryKey(tls *libc.TLS, pParse uintptr, pList uintptr, onError int32, autoInc int32, sortOrder int32)

//go:linkname _sqlite3CreateIndex goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3CreateIndex
func _sqlite3CreateIndex(tls *libc.TLS, pParse uintptr, pName1 uintptr, pName2 uintptr, pTblName uintptr, pList uintptr, onError int32, pStart uintptr, pPIWhere uintptr, sortOrder int32, ifNotExist int32, idxType Tu8)

//go:linkname _sqlite3AddCheckConstraint goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3AddCheckConstraint
func _sqlite3AddCheckConstraint(tls *libc.TLS, pParse uintptr, pCheckExpr uintptr, zStart uintptr, zEnd uintptr)

//go:linkname _sqlite3CreateForeignKey goforj.dev/sqlite/internal/engine/sqlpart4._sqlite3CreateForeignKey
func _sqlite3CreateForeignKey(tls *libc.TLS, pParse uintptr, pFromCol uintptr, pTo uintptr, pToCol uintptr, flags int32)

//go:linkname _sqlite3DeferForeignKey goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3DeferForeignKey
func _sqlite3DeferForeignKey(tls *libc.TLS, pParse uintptr, isDeferred int32)

//go:linkname _sqlite3AddCollateType goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3AddCollateType
func _sqlite3AddCollateType(tls *libc.TLS, pParse uintptr, pToken uintptr)

//go:linkname _sqlite3AddGenerated goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3AddGenerated
func _sqlite3AddGenerated(tls *libc.TLS, pParse uintptr, pExpr uintptr, pType uintptr)

//go:linkname _sqlite3DropTable goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3DropTable
func _sqlite3DropTable(tls *libc.TLS, pParse uintptr, pName uintptr, isView int32, noErr int32)

//go:linkname _sqlite3CreateView goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3CreateView
func _sqlite3CreateView(tls *libc.TLS, pParse uintptr, pBegin uintptr, pName1 uintptr, pName2 uintptr, pCNames uintptr, pSelect uintptr, isTemp int32, noErr int32)

//go:linkname _sqlite3ReadSchema goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ReadSchema
func _sqlite3ReadSchema(tls *libc.TLS, pParse uintptr) (r int32)

//go:linkname _attachWithToSelect goforj.dev/sqlite/internal/engine/sqlpart7._attachWithToSelect
func _attachWithToSelect(tls *libc.TLS, pParse uintptr, pSelect uintptr, pWith uintptr) (r uintptr)

//go:linkname _parserDoubleLinkSelect goforj.dev/sqlite/internal/engine/sqlpart7._parserDoubleLinkSelect
func _parserDoubleLinkSelect(tls *libc.TLS, pParse uintptr, p uintptr)

//go:linkname _sqlite3SrcListAppend goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3SrcListAppend
func _sqlite3SrcListAppend(tls *libc.TLS, pParse uintptr, pList uintptr, pTable uintptr, pDatabase uintptr) (r uintptr)

//go:linkname _sqlite3RenameTokenMap goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3RenameTokenMap
func _sqlite3RenameTokenMap(tls *libc.TLS, pParse uintptr, pPtr uintptr, pToken unsafe.Pointer) (r uintptr)

//go:linkname _sqlite3DbStrNDup goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbStrNDup
func _sqlite3DbStrNDup(tls *libc.TLS, db uintptr, z uintptr, n Tu64) (r uintptr)

//go:linkname _sqlite3Dequote goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Dequote
func _sqlite3Dequote(tls *libc.TLS, z uintptr)

//go:linkname _sqlite3SrcItemAttachSubquery goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3SrcItemAttachSubquery
func _sqlite3SrcItemAttachSubquery(tls *libc.TLS, pParse uintptr, pItem uintptr, pSelect uintptr, dupSelect int32) (r int32)

//go:linkname _sqlite3ClearOnOrUsing goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ClearOnOrUsing
func _sqlite3ClearOnOrUsing(tls *libc.TLS, db uintptr, p uintptr)

//go:linkname _sqlite3SelectNew goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3SelectNew
func _sqlite3SelectNew(tls *libc.TLS, pParse uintptr, pEList uintptr, pSrc uintptr, pWhere uintptr, pGroupBy uintptr, pHaving uintptr, pOrderBy uintptr, selFlags Tu32, pLimit uintptr) (r uintptr)

//go:linkname _sqlite3WindowListDelete goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3WindowListDelete
func _sqlite3WindowListDelete(tls *libc.TLS, db unsafe.Pointer, p uintptr)

//go:linkname _sqlite3MultiValuesEnd goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3MultiValuesEnd
func _sqlite3MultiValuesEnd(tls *libc.TLS, pParse uintptr, pVal uintptr)

//go:linkname _sqlite3ExprListIsConstant goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ExprListIsConstant
func _sqlite3ExprListIsConstant(tls *libc.TLS, pParse uintptr, pList uintptr, bNoIs int32) (r int32)

//go:linkname _exprListIsNoAffinity goforj.dev/sqlite/internal/engine/sqlpart7._exprListIsNoAffinity
func _exprListIsNoAffinity(tls *libc.TLS, pParse uintptr, pRow uintptr) (r int32)

//go:linkname _sqlite3SelectWrongNumTermsError goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3SelectWrongNumTermsError
func _sqlite3SelectWrongNumTermsError(tls *libc.TLS, pParse uintptr, p uintptr)

//go:linkname _sqlite3ExprListSetName goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3ExprListSetName
func _sqlite3ExprListSetName(tls *libc.TLS, pParse uintptr, pList uintptr, pName unsafe.Pointer, dequote int32)

//go:linkname _sqlite3ExprListSetSpan goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ExprListSetSpan
func _sqlite3ExprListSetSpan(tls *libc.TLS, pParse uintptr, pList uintptr, zStart uintptr, zEnd uintptr)

//go:linkname _sqlite3Expr goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3Expr
func _sqlite3Expr(tls *libc.TLS, db uintptr, op int32, zToken uintptr) (r uintptr)

//go:linkname _sqlite3ExprSetErrorOffset goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3ExprSetErrorOffset
func _sqlite3ExprSetErrorOffset(tls *libc.TLS, pExpr uintptr, iOfst int32)

//go:linkname _sqlite3SrcListShiftJoinType goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3SrcListShiftJoinType
func _sqlite3SrcListShiftJoinType(tls *libc.TLS, pParse uintptr, p uintptr)

//go:linkname _sqlite3SrcListIndexedBy goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3SrcListIndexedBy
func _sqlite3SrcListIndexedBy(tls *libc.TLS, pParse uintptr, p uintptr, pIndexedBy uintptr)

//go:linkname _sqlite3SrcListFuncArgs goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3SrcListFuncArgs
func _sqlite3SrcListFuncArgs(tls *libc.TLS, pParse uintptr, p uintptr, pList uintptr)

//go:linkname _sqlite3SrcListDelete goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3SrcListDelete
func _sqlite3SrcListDelete(tls *libc.TLS, db unsafe.Pointer, pList uintptr)

//go:linkname _sqlite3JoinType goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3JoinType
func _sqlite3JoinType(tls *libc.TLS, pParse uintptr, pA uintptr, pB uintptr, pC uintptr) (r int32)

//go:linkname _sqlite3ExprListSetSortOrder goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3ExprListSetSortOrder
func _sqlite3ExprListSetSortOrder(tls *libc.TLS, p uintptr, iSortOrder int32, eNulls int32)

//go:linkname _sqlite3SrcListLookup goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3SrcListLookup
func _sqlite3SrcListLookup(tls *libc.TLS, pParse uintptr, pSrc uintptr) (r uintptr)

//go:linkname _tempTriggersExist goforj.dev/sqlite/internal/engine/sqlpart6._tempTriggersExist
func _tempTriggersExist(tls *libc.TLS, db uintptr) (r int32)

//go:linkname _sqlite3TriggerList goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3TriggerList
func _sqlite3TriggerList(tls *libc.TLS, pParse uintptr, pTab uintptr) (r uintptr)

//go:linkname _checkColumnOverlap goforj.dev/sqlite/internal/engine/sqlpart2._checkColumnOverlap
func _checkColumnOverlap(tls *libc.TLS, pIdList uintptr, pEList uintptr) (r int32)

//go:linkname _sqlite3FkRequired goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3FkRequired
func _sqlite3FkRequired(tls *libc.TLS, pParse uintptr, pTab uintptr, aChange uintptr, chngRowid int32) (r int32)

//go:linkname _sqlite3ViewGetColumnNames goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ViewGetColumnNames
func _sqlite3ViewGetColumnNames(tls *libc.TLS, pParse uintptr, pTable uintptr) (r int32)

//go:linkname _sqlite3IsReadOnly goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3IsReadOnly
func _sqlite3IsReadOnly(tls *libc.TLS, pParse uintptr, pTab uintptr, pTrigger uintptr) (r int32)

//go:linkname _sqlite3AuthContextPush goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3AuthContextPush
func _sqlite3AuthContextPush(tls *libc.TLS, pParse uintptr, pContext unsafe.Pointer, zContext uintptr)

//go:linkname _sqlite3BeginWriteOperation goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3BeginWriteOperation
func _sqlite3BeginWriteOperation(tls *libc.TLS, pParse uintptr, setStatement int32, iDb int32)

//go:linkname _sqlite3DbStrDup goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbStrDup
func _sqlite3DbStrDup(tls *libc.TLS, db uintptr, z uintptr) (r uintptr)

//go:linkname _sqlite3ResolveExprNames goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ResolveExprNames
func _sqlite3ResolveExprNames(tls *libc.TLS, pNC uintptr, pExpr uintptr) (r int32)

//go:linkname _sqlite3VdbeSetP4KeyInfo goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3VdbeSetP4KeyInfo
func _sqlite3VdbeSetP4KeyInfo(tls *libc.TLS, pParse uintptr, pIdx uintptr)

//go:linkname _sqlite3WhereOkOnePass goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3WhereOkOnePass
func _sqlite3WhereOkOnePass(tls *libc.TLS, pWInfo uintptr, aiCur uintptr) (r int32)

//go:linkname _sqlite3MultiWrite goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3MultiWrite
func _sqlite3MultiWrite(tls *libc.TLS, pParse uintptr)

//go:linkname _sqlite3ExprCodeGetColumnOfTable goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3ExprCodeGetColumnOfTable
func _sqlite3ExprCodeGetColumnOfTable(tls *libc.TLS, v uintptr, pTab uintptr, iTabCur int32, iCol int32, regOut int32)

//go:linkname _sqlite3IndexAffinityStr goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3IndexAffinityStr
func _sqlite3IndexAffinityStr(tls *libc.TLS, db uintptr, pIdx uintptr) (r uintptr)

//go:linkname _sqlite3OpenTable goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3OpenTable
func _sqlite3OpenTable(tls *libc.TLS, pParse uintptr, iCur int32, iDb int32, pTab uintptr, opcode int32)

//go:linkname _sqlite3VdbeJumpHereOrPopInst goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3VdbeJumpHereOrPopInst
func _sqlite3VdbeJumpHereOrPopInst(tls *libc.TLS, p uintptr, addr int32)

//go:linkname _sqlite3GetVTable goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3GetVTable
func _sqlite3GetVTable(tls *libc.TLS, db uintptr, pTab uintptr) (r uintptr)

//go:linkname _sqlite3VtabMakeWritable goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3VtabMakeWritable
func _sqlite3VtabMakeWritable(tls *libc.TLS, pParse uintptr, pTab uintptr)

//go:linkname _sqlite3GenerateRowDelete goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3GenerateRowDelete
func _sqlite3GenerateRowDelete(tls *libc.TLS, pParse uintptr, pTab uintptr, pTrigger uintptr, iDataCur int32, iIdxCur int32, iPk int32, nPk Ti16, count Tu8, onconf Tu8, eMode Tu8, iIdxNoSeek int32)

//go:linkname _sqlite3AutoincrementEnd goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3AutoincrementEnd
func _sqlite3AutoincrementEnd(tls *libc.TLS, pParse uintptr)

//go:linkname _sqlite3CodeChangeCount goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3CodeChangeCount
func _sqlite3CodeChangeCount(tls *libc.TLS, v uintptr, regCounter int32, zColName uintptr)

//go:linkname _sqlite3AuthContextPop goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3AuthContextPop
func _sqlite3AuthContextPop(tls *libc.TLS, pContext unsafe.Pointer)

//go:linkname _sqlite3DbNNFreeNN goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3DbNNFreeNN
func _sqlite3DbNNFreeNN(tls *libc.TLS, db unsafe.Pointer, p uintptr)

//go:linkname _sqlite3AddReturning goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3AddReturning
func _sqlite3AddReturning(tls *libc.TLS, pParse uintptr, pList uintptr)

//go:linkname _sqlite3ExprListCheckLength goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3ExprListCheckLength
func _sqlite3ExprListCheckLength(tls *libc.TLS, pParse uintptr, pEList uintptr, zObject uintptr)

//go:linkname _sqlite3SrcListAppendList goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3SrcListAppendList
func _sqlite3SrcListAppendList(tls *libc.TLS, pParse uintptr, p1 uintptr, p2 uintptr) (r uintptr)

//go:linkname _sqlite3ColumnIndex goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ColumnIndex
func _sqlite3ColumnIndex(tls *libc.TLS, pTab uintptr, zCol uintptr) (r int32)

//go:linkname _sqlite3IsRowid goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3IsRowid
func _sqlite3IsRowid(tls *libc.TLS, z uintptr) (r int32)

//go:linkname _sqlite3ExprReferencesUpdatedColumn goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ExprReferencesUpdatedColumn
func _sqlite3ExprReferencesUpdatedColumn(tls *libc.TLS, pExpr uintptr, aiChng uintptr, chngRowid int32) (r int32)

//go:linkname _indexWhereClauseMightChange goforj.dev/sqlite/internal/engine/sqlpart7._indexWhereClauseMightChange
func _indexWhereClauseMightChange(tls *libc.TLS, pIdx uintptr, aXRef uintptr, chngRowid int32) (r int32)

//go:linkname _indexColumnIsBeingUpdated goforj.dev/sqlite/internal/engine/sqlpart7._indexColumnIsBeingUpdated
func _indexColumnIsBeingUpdated(tls *libc.TLS, pIdx uintptr, iCol int32, aXRef uintptr, chngRowid int32) (r int32)

//go:linkname _updateVirtualTable goforj.dev/sqlite/internal/engine/sqlpart2._updateVirtualTable
func _updateVirtualTable(tls *libc.TLS, pParse uintptr, pSrc uintptr, pTab uintptr, pChanges uintptr, pRowid uintptr, aXRef uintptr, pWhere uintptr, onError int32)

//go:linkname _sqlite3VdbeAppendP4 goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3VdbeAppendP4
func _sqlite3VdbeAppendP4(tls *libc.TLS, p uintptr, pP4 uintptr, n int32)

//go:linkname _sqlite3DbMallocRaw goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbMallocRaw
func _sqlite3DbMallocRaw(tls *libc.TLS, db uintptr, n Tu64) (r uintptr)

//go:linkname _sqlite3IdListDup goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3IdListDup
func _sqlite3IdListDup(tls *libc.TLS, db uintptr, p uintptr) (r uintptr)

//go:linkname _exprRowColumn goforj.dev/sqlite/internal/engine/sqlpart2._exprRowColumn
func _exprRowColumn(tls *libc.TLS, pParse uintptr, iCol int32) (r uintptr)

//go:linkname _sqlite3FkOldmask goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3FkOldmask
func _sqlite3FkOldmask(tls *libc.TLS, pParse uintptr, pTab uintptr) (r Tu32)

//go:linkname _sqlite3TriggerColmask goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3TriggerColmask
func _sqlite3TriggerColmask(tls *libc.TLS, pParse uintptr, pTrigger uintptr, pChanges uintptr, isNew int32, tr_tm int32, pTab uintptr, orconf int32) (r Tu32)

//go:linkname _sqlite3CodeRowTrigger goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3CodeRowTrigger
func _sqlite3CodeRowTrigger(tls *libc.TLS, pParse uintptr, pTrigger uintptr, op int32, pChanges uintptr, tr_tm int32, pTab uintptr, reg int32, orconf int32, ignoreJump int32)

//go:linkname _sqlite3ExprCodeCopy goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3ExprCodeCopy
func _sqlite3ExprCodeCopy(tls *libc.TLS, pParse uintptr, pExpr uintptr, target int32)

//go:linkname _sqlite3ColumnExprAuth goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ColumnExprAuth
func _sqlite3ColumnExprAuth(tls *libc.TLS, pTab uintptr, pCol uintptr, pParse uintptr) (r uintptr)

//go:linkname _sqlite3ExprIfTrue goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3ExprIfTrue
func _sqlite3ExprIfTrue(tls *libc.TLS, pParse uintptr, pExpr uintptr, dest int32, jumpIfNull int32)

//go:linkname _sqlite3HaltConstraint goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3HaltConstraint
func _sqlite3HaltConstraint(tls *libc.TLS, pParse uintptr, errCode int32, onError int32, p4 uintptr, p4type Ti8, p5Errmsg Tu8)

//go:linkname _sqlite3UpsertOfIndex goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3UpsertOfIndex
func _sqlite3UpsertOfIndex(tls *libc.TLS, pUpsert uintptr, pIdx uintptr) (r uintptr)

//go:linkname _sqlite3RowidConstraint goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3RowidConstraint
func _sqlite3RowidConstraint(tls *libc.TLS, pParse uintptr, onError int32, pTab uintptr)

//go:linkname _sqlite3GenerateRowIndexDelete goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3GenerateRowIndexDelete
func _sqlite3GenerateRowIndexDelete(tls *libc.TLS, pParse uintptr, pTab uintptr, iDataCur int32, iIdxCur int32, aRegIdx uintptr, iIdxNoSeek int32)

//go:linkname _sqlite3UpsertDoUpdate goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3UpsertDoUpdate
func _sqlite3UpsertDoUpdate(tls *libc.TLS, pParse uintptr, pUpsert uintptr, pTab uintptr, pIdx uintptr, iCur int32)

//go:linkname _sqlite3ExprIfFalseDup goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ExprIfFalseDup
func _sqlite3ExprIfFalseDup(tls *libc.TLS, pParse uintptr, pExpr uintptr, dest int32, jumpIfNull int32)

//go:linkname _sqlite3TableColumnToIndex goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3TableColumnToIndex
func _sqlite3TableColumnToIndex(tls *libc.TLS, pIdx uintptr, iCol int32) (r int32)

//go:linkname _sqlite3LocateCollSeq goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3LocateCollSeq
func _sqlite3LocateCollSeq(tls *libc.TLS, pParse uintptr, zName uintptr) (r uintptr)

//go:linkname _sqlite3UniqueConstraint goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3UniqueConstraint
func _sqlite3UniqueConstraint(tls *libc.TLS, pParse uintptr, onError int32, pIdx uintptr)

//go:linkname _sqlite3OpcodeProperty goforj.dev/sqlite/internal/engine/sqlbase._sqlite3OpcodeProperty
var _sqlite3OpcodeProperty [191]uint8

//go:linkname _sqlite3UpsertNextIsIPK goforj.dev/sqlite/internal/engine/sqlpart4._sqlite3UpsertNextIsIPK
func _sqlite3UpsertNextIsIPK(tls *libc.TLS, pUpsert uintptr) (r int32)

//go:linkname _sqlite3FkCheck goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3FkCheck
func _sqlite3FkCheck(tls *libc.TLS, pParse uintptr, pTab uintptr, regOld int32, regNew int32, aChange uintptr, bChngRowid int32)

//go:linkname _sqlite3CompleteInsertion goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3CompleteInsertion
func _sqlite3CompleteInsertion(tls *libc.TLS, pParse uintptr, pTab uintptr, iDataCur int32, iIdxCur int32, regNewData int32, aRegIdx uintptr, update_flags int32, appendBias int32, useSeekResult int32)

//go:linkname _sqlite3FkActions goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3FkActions
func _sqlite3FkActions(tls *libc.TLS, pParse uintptr, pTab uintptr, pChanges uintptr, regOld int32, aChange uintptr, bChngRowid int32)

//go:linkname _sqlite3ExprListAppendVector goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3ExprListAppendVector
func _sqlite3ExprListAppendVector(tls *libc.TLS, pParse uintptr, pList uintptr, pColumns uintptr, pExpr uintptr) (r uintptr)

//go:linkname _xferOptimization goforj.dev/sqlite/internal/engine/sqlpart2._xferOptimization
func _xferOptimization(tls *libc.TLS, pParse uintptr, pDest uintptr, pSelect uintptr, onError int32, iDbDest int32) (r int32)

//go:linkname _autoIncBegin goforj.dev/sqlite/internal/engine/sqlpart2._autoIncBegin
func _autoIncBegin(tls *libc.TLS, pParse uintptr, iDb int32, pTab uintptr) (r int32)

//go:linkname _readsTable goforj.dev/sqlite/internal/engine/sqlpart2._readsTable
func _readsTable(tls *libc.TLS, p uintptr, iDb int32, pTab uintptr) (r int32)

//go:linkname _sqlite3ResolveExprListNames goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ResolveExprListNames
func _sqlite3ResolveExprListNames(tls *libc.TLS, pNC uintptr, pList uintptr) (r int32)

//go:linkname _sqlite3HasExplicitNulls goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3HasExplicitNulls
func _sqlite3HasExplicitNulls(tls *libc.TLS, pParse uintptr, pList uintptr) (r int32)

//go:linkname _sqlite3UpsertAnalyzeTarget goforj.dev/sqlite/internal/engine/sqlbase._sqlite3UpsertAnalyzeTarget
func _sqlite3UpsertAnalyzeTarget(tls *libc.TLS, pParse uintptr, pTabList uintptr, pUpsert uintptr, pAll uintptr) (r int32)

//go:linkname _sqlite3ExprCodeFactorable goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3ExprCodeFactorable
func _sqlite3ExprCodeFactorable(tls *libc.TLS, pParse uintptr, pExpr uintptr, target int32)

//go:linkname _sqlite3ExprCodeTarget goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3ExprCodeTarget
func _sqlite3ExprCodeTarget(tls *libc.TLS, pParse uintptr, pExpr uintptr, target int32) (r int32)

//go:linkname _autoIncStep goforj.dev/sqlite/internal/engine/sqlpart2._autoIncStep
func _autoIncStep(tls *libc.TLS, pParse uintptr, memId int32, regRowid int32)

//go:linkname _sqlite3UpsertDelete goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3UpsertDelete
func _sqlite3UpsertDelete(tls *libc.TLS, db unsafe.Pointer, p uintptr)

//go:linkname _sqlite3IdListDelete goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3IdListDelete
func _sqlite3IdListDelete(tls *libc.TLS, db unsafe.Pointer, pList uintptr)

//go:linkname _sqlite3UpsertNew goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3UpsertNew
func _sqlite3UpsertNew(tls *libc.TLS, db uintptr, pTarget uintptr, pTargetWhere uintptr, pSet uintptr, pWhere uintptr, pNext uintptr) (r uintptr)

//go:linkname _sqlite3IdListAppend goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3IdListAppend
func _sqlite3IdListAppend(tls *libc.TLS, pParse uintptr, pList uintptr, pToken uintptr) (r uintptr)

//go:linkname _sqlite3RenameTokenRemap goforj.dev/sqlite/internal/engine/sqlpart4._sqlite3RenameTokenRemap
func _sqlite3RenameTokenRemap(tls *libc.TLS, pParse uintptr, pTo uintptr, pFrom uintptr)

//go:linkname _sqlite3GetInt32 goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3GetInt32
func _sqlite3GetInt32(tls *libc.TLS, zNum uintptr, pValue uintptr) (r int32)

//go:linkname _sqlite3ExprAssignVarNumber goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3ExprAssignVarNumber
func _sqlite3ExprAssignVarNumber(tls *libc.TLS, pParse uintptr, pExpr uintptr, n Tu32)

//go:linkname _parserSyntaxError goforj.dev/sqlite/internal/engine/sqlpart5._parserSyntaxError
func _parserSyntaxError(tls *libc.TLS, pParse uintptr, p uintptr)

//go:linkname _sqlite3ExprAddCollateToken goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3ExprAddCollateToken
func _sqlite3ExprAddCollateToken(tls *libc.TLS, pParse uintptr, pExpr uintptr, pCollName unsafe.Pointer, dequote int32) (r uintptr)

//go:linkname _sqlite3ExprAttachSubtrees goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ExprAttachSubtrees
func _sqlite3ExprAttachSubtrees(tls *libc.TLS, db uintptr, pRoot uintptr, pLeft uintptr, pRight uintptr)

//go:linkname _sqlite3ExprFunction goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3ExprFunction
func _sqlite3ExprFunction(tls *libc.TLS, pParse uintptr, pList uintptr, pToken uintptr, eDistinct int32) (r uintptr)

//go:linkname _sqlite3ExprAddFunctionOrderBy goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3ExprAddFunctionOrderBy
func _sqlite3ExprAddFunctionOrderBy(tls *libc.TLS, pParse uintptr, pExpr uintptr, pOrderBy uintptr)

//go:linkname _sqlite3WindowAttach goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3WindowAttach
func _sqlite3WindowAttach(tls *libc.TLS, pParse uintptr, p uintptr, pWin uintptr)

//go:linkname _sqlite3ExprAnd goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ExprAnd
func _sqlite3ExprAnd(tls *libc.TLS, pParse uintptr, pLeft uintptr, pRight uintptr) (r uintptr)

//go:linkname _sqlite3PExprIsNull goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3PExprIsNull
func _sqlite3PExprIsNull(tls *libc.TLS, pParse uintptr, op int32, pLeft uintptr) (r uintptr)

//go:linkname _sqlite3PExprIs goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3PExprIs
func _sqlite3PExprIs(tls *libc.TLS, pParse uintptr, op int32, pLeft uintptr, pRight uintptr) (r uintptr)

//go:linkname _sqlite3ExprSetHeightAndFlags goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ExprSetHeightAndFlags
func _sqlite3ExprSetHeightAndFlags(tls *libc.TLS, pParse uintptr, p uintptr)

//go:linkname _sqlite3ExprUnmapAndDelete goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3ExprUnmapAndDelete
func _sqlite3ExprUnmapAndDelete(tls *libc.TLS, pParse uintptr, p uintptr)

//go:linkname _sqlite3PExprAddSelect goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3PExprAddSelect
func _sqlite3PExprAddSelect(tls *libc.TLS, pParse uintptr, pExpr uintptr, pSelect uintptr)

//go:linkname _sqlite3ExprListToValues goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3ExprListToValues
func _sqlite3ExprListToValues(tls *libc.TLS, pParse uintptr, nElem int32, pEList uintptr) (r uintptr)

//go:linkname _parserAddExprIdListTerm goforj.dev/sqlite/internal/engine/sqlpart3._parserAddExprIdListTerm
func _parserAddExprIdListTerm(tls *libc.TLS, pParse uintptr, pPrior uintptr, pIdToken uintptr, hasCollate int32, sortOrder int32) (r uintptr)

//go:linkname _sqlite3DropIndex goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3DropIndex
func _sqlite3DropIndex(tls *libc.TLS, pParse uintptr, pName uintptr, ifExists int32)

//go:linkname _sqlite3Vacuum goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3Vacuum
func _sqlite3Vacuum(tls *libc.TLS, pParse uintptr, pNm uintptr, pInto uintptr)

//go:linkname _sqlite3Pragma goforj.dev/sqlite/internal/engine/sqlinit._sqlite3Pragma
func _sqlite3Pragma(tls *libc.TLS, pParse uintptr, pId1 uintptr, pId2 uintptr, pValue uintptr, minusFlag int32)

//go:linkname _sqlite3TokenInit goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3TokenInit
func _sqlite3TokenInit(tls *libc.TLS, p unsafe.Pointer, z uintptr)

//go:linkname _sqlite3FixInit goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3FixInit
func _sqlite3FixInit(tls *libc.TLS, pFix uintptr, pParse uintptr, iDb int32, zType uintptr, pName uintptr)

//go:linkname _sqlite3FixTriggerStep goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3FixTriggerStep
func _sqlite3FixTriggerStep(tls *libc.TLS, pFix uintptr, pStep uintptr) (r int32)

//go:linkname _sqlite3ReadOnlyShadowTables goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3ReadOnlyShadowTables
func _sqlite3ReadOnlyShadowTables(tls *libc.TLS, db uintptr) (r int32)

//go:linkname _sqlite3HashFind goforj.dev/sqlite/internal/engine/sqlbase._sqlite3HashFind
func _sqlite3HashFind(tls *libc.TLS, pH unsafe.Pointer, pKey uintptr) (r uintptr)

//go:linkname _sqlite3DeleteTrigger goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3DeleteTrigger
func _sqlite3DeleteTrigger(tls *libc.TLS, db unsafe.Pointer, pTrigger uintptr)

//go:linkname _sqlite3DeleteTriggerStep goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3DeleteTriggerStep
func _sqlite3DeleteTriggerStep(tls *libc.TLS, db unsafe.Pointer, pTriggerStep uintptr)

//go:linkname _sqlite3BeginTrigger goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3BeginTrigger
func _sqlite3BeginTrigger(tls *libc.TLS, pParse uintptr, pName1 uintptr, pName2 uintptr, tr_tm int32, op int32, pColumns uintptr, pTableName uintptr, pWhen uintptr, isTemp int32, noErr int32)

//go:linkname _sqlite3TriggerUpdateStep goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3TriggerUpdateStep
func _sqlite3TriggerUpdateStep(tls *libc.TLS, pParse uintptr, pTabList uintptr, pFrom uintptr, pEList uintptr, pWhere uintptr, orconf Tu8, zStart uintptr, zEnd uintptr) (r uintptr)

//go:linkname _sqlite3TriggerInsertStep goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3TriggerInsertStep
func _sqlite3TriggerInsertStep(tls *libc.TLS, pParse uintptr, pTabList uintptr, pColumn uintptr, pSelect uintptr, orconf Tu8, pUpsert uintptr, zStart uintptr, zEnd uintptr) (r uintptr)

//go:linkname _sqlite3TriggerDeleteStep goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3TriggerDeleteStep
func _sqlite3TriggerDeleteStep(tls *libc.TLS, pParse uintptr, pTabList uintptr, pWhere uintptr, zStart uintptr, zEnd uintptr) (r uintptr)

//go:linkname _sqlite3TriggerSelectStep goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3TriggerSelectStep
func _sqlite3TriggerSelectStep(tls *libc.TLS, db uintptr, pSelect uintptr, zStart uintptr, zEnd uintptr) (r uintptr)

//go:linkname _sqlite3DropTrigger goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3DropTrigger
func _sqlite3DropTrigger(tls *libc.TLS, pParse uintptr, pName uintptr, noErr int32)

//go:linkname _sqlite3Attach goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3Attach
func _sqlite3Attach(tls *libc.TLS, pParse uintptr, p uintptr, pDbname uintptr, pKey uintptr)

//go:linkname _sqlite3Detach goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3Detach
func _sqlite3Detach(tls *libc.TLS, pParse uintptr, pDbname uintptr)

//go:linkname _sqlite3Reindex goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3Reindex
func _sqlite3Reindex(tls *libc.TLS, pParse uintptr, pName1 uintptr, pName2 uintptr)

//go:linkname _sqlite3Analyze goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3Analyze
func _sqlite3Analyze(tls *libc.TLS, pParse uintptr, pName1 uintptr, pName2 uintptr)

//go:linkname _sqlite3AlterRenameTable goforj.dev/sqlite/internal/engine/sqlbase._sqlite3AlterRenameTable
func _sqlite3AlterRenameTable(tls *libc.TLS, pParse uintptr, pSrc uintptr, pName uintptr)

//go:linkname _sqlite3AlterFinishAddColumn goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3AlterFinishAddColumn
func _sqlite3AlterFinishAddColumn(tls *libc.TLS, pParse uintptr, pColDef uintptr)

//go:linkname _sqlite3AlterBeginAddColumn goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3AlterBeginAddColumn
func _sqlite3AlterBeginAddColumn(tls *libc.TLS, pParse uintptr, pSrc uintptr)

//go:linkname _sqlite3AlterDropColumn goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3AlterDropColumn
func _sqlite3AlterDropColumn(tls *libc.TLS, pParse uintptr, pSrc uintptr, pName uintptr)

//go:linkname _sqlite3AlterRenameColumn goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3AlterRenameColumn
func _sqlite3AlterRenameColumn(tls *libc.TLS, pParse uintptr, pSrc uintptr, pOld uintptr, pNew uintptr)

//go:linkname _sqlite3AlterDropConstraint goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3AlterDropConstraint
func _sqlite3AlterDropConstraint(tls *libc.TLS, pParse uintptr, pSrc uintptr, pCons uintptr, pCol uintptr)

//go:linkname _sqlite3AlterSetNotNull goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3AlterSetNotNull
func _sqlite3AlterSetNotNull(tls *libc.TLS, pParse uintptr, pSrc uintptr, pCol uintptr, pFirst uintptr)

//go:linkname _sqlite3AlterAddConstraint goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3AlterAddConstraint
func _sqlite3AlterAddConstraint(tls *libc.TLS, pParse uintptr, pSrc uintptr, pFirst uintptr, pName uintptr, zExpr uintptr, nExpr int32, pExpr uintptr)

//go:linkname _sqlite3VtabFinishParse goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3VtabFinishParse
func _sqlite3VtabFinishParse(tls *libc.TLS, pParse uintptr, pEnd uintptr)

//go:linkname _sqlite3VtabBeginParse goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3VtabBeginParse
func _sqlite3VtabBeginParse(tls *libc.TLS, pParse uintptr, pName1 uintptr, pName2 uintptr, pModuleName uintptr, ifNotExists int32)

//go:linkname _sqlite3VtabArgInit goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3VtabArgInit
func _sqlite3VtabArgInit(tls *libc.TLS, pParse uintptr)

//go:linkname _sqlite3VtabArgExtend goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3VtabArgExtend
func _sqlite3VtabArgExtend(tls *libc.TLS, pParse uintptr, p uintptr)

//go:linkname _sqlite3WithPush goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3WithPush
func _sqlite3WithPush(tls *libc.TLS, pParse uintptr, pWith uintptr, bFree Tu8) (r uintptr)

//go:linkname _sqlite3CteNew goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3CteNew
func _sqlite3CteNew(tls *libc.TLS, pParse uintptr, pName uintptr, pArglist uintptr, pQuery uintptr, eM10d Tu8) (r uintptr)

//go:linkname _sqlite3WithAdd goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3WithAdd
func _sqlite3WithAdd(tls *libc.TLS, pParse uintptr, pWith uintptr, pCte uintptr) (r uintptr)

//go:linkname _sqlite3WindowChain goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3WindowChain
func _sqlite3WindowChain(tls *libc.TLS, pParse uintptr, pWin uintptr, pList uintptr)

//go:linkname _sqlite3WindowAssemble goforj.dev/sqlite/internal/engine/sqlpart4._sqlite3WindowAssemble
func _sqlite3WindowAssemble(tls *libc.TLS, pParse uintptr, pWin uintptr, pPartition uintptr, pOrderBy uintptr, pBase uintptr) (r uintptr)

//go:linkname _sqlite3WindowAlloc goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3WindowAlloc
func _sqlite3WindowAlloc(tls *libc.TLS, pParse uintptr, eType int32, eStart int32, pStart uintptr, eEnd int32, pEnd uintptr, eExclude Tu8) (r uintptr)

//go:linkname _sqlite3DequoteNumber goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3DequoteNumber
func _sqlite3DequoteNumber(tls *libc.TLS, pParse uintptr, p uintptr)

//go:linkname _yyRuleInfoLhs goforj.dev/sqlite/internal/engine/sqlbase._yyRuleInfoLhs
var _yyRuleInfoLhs [412]uint16

//go:linkname _yyRuleInfoNRhs goforj.dev/sqlite/internal/engine/sqlbase._yyRuleInfoNRhs
var _yyRuleInfoNRhs [412]int8

//go:linkname _yy_find_reduce_action goforj.dev/sqlite/internal/engine/sqlpart2._yy_find_reduce_action
func _yy_find_reduce_action(tls *libc.TLS, stateno uint16, iLookAhead uint16) (r uint16)

//go:linkname _resolveOutOfRangeError goforj.dev/sqlite/internal/engine/sqlpart3._resolveOutOfRangeError
func _resolveOutOfRangeError(tls *libc.TLS, pParse uintptr, zType uintptr, i int32, mx int32, pError uintptr)

//go:linkname _resolveAsName goforj.dev/sqlite/internal/engine/sqlpart11._resolveAsName
func _resolveAsName(tls *libc.TLS, pParse uintptr, pEList uintptr, pE uintptr) (r int32)

//go:linkname _resolveOrderByTermToExprList goforj.dev/sqlite/internal/engine/sqlpart2._resolveOrderByTermToExprList
func _resolveOrderByTermToExprList(tls *libc.TLS, pParse uintptr, pSelect uintptr, pE uintptr) (r int32)

//go:linkname _fts5StmtType goforj.dev/sqlite/internal/engine/sqlpart10._fts5StmtType
func _fts5StmtType(tls *libc.TLS, pCsr uintptr) (r int32)

//go:linkname _sqlite3Fts5StorageStmt goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3Fts5StorageStmt
func _sqlite3Fts5StorageStmt(tls *libc.TLS, p uintptr, eStmt int32, pp uintptr, pzErrMsg uintptr) (r int32)

//go:linkname Xsqlite3_reset goforj.dev/sqlite/internal/engine/sqlpart2.Xsqlite3_reset
func Xsqlite3_reset(tls *libc.TLS, pStmt uintptr) (r int32)

//go:linkname Xsqlite3_bind_int64 goforj.dev/sqlite/internal/engine/sqlpart2.Xsqlite3_bind_int64
func Xsqlite3_bind_int64(tls *libc.TLS, pStmt uintptr, i int32, iValue Tsqlite_int64) (r int32)

//go:linkname _fts5CursorRowid goforj.dev/sqlite/internal/engine/sqlpart10._fts5CursorRowid
func _fts5CursorRowid(tls *libc.TLS, pCsr uintptr) (r Ti64)

//go:linkname Xsqlite3_step goforj.dev/sqlite/internal/engine/sqlpart2.Xsqlite3_step
func Xsqlite3_step(tls *libc.TLS, pStmt uintptr) (r int32)

//go:linkname _fts5SetVtabError goforj.dev/sqlite/internal/engine/sqlpart10._fts5SetVtabError
func _fts5SetVtabError(tls *libc.TLS, p uintptr, zFormat uintptr, va uintptr)

//go:linkname Xsqlite3_errmsg goforj.dev/sqlite/internal/engine/sqlpart8.Xsqlite3_errmsg
func Xsqlite3_errmsg(tls *libc.TLS, db uintptr) (r uintptr)

//go:linkname Xsqlite3_context_db_handle goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_context_db_handle
func Xsqlite3_context_db_handle(tls *libc.TLS, p uintptr) (r uintptr)

//go:linkname _btreeEnterAll goforj.dev/sqlite/internal/engine/sqlpart8._btreeEnterAll
func _btreeEnterAll(tls *libc.TLS, db uintptr)

//go:linkname _sqlite3FindTable goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3FindTable
func _sqlite3FindTable(tls *libc.TLS, db uintptr, zName uintptr, zDatabase uintptr) (r uintptr)

//go:linkname _btreeLeaveAll goforj.dev/sqlite/internal/engine/sqlpart8._btreeLeaveAll
func _btreeLeaveAll(tls *libc.TLS, db uintptr)

//go:linkname _renameParseSql goforj.dev/sqlite/internal/engine/sqlpart5._renameParseSql
func _renameParseSql(tls *libc.TLS, p uintptr, zDb uintptr, db uintptr, zSql uintptr, bTemp int32) (r int32)

//go:linkname _renameColumnExprCb goforj.dev/sqlite/internal/engine/sqlpart5._renameColumnExprCb
func _renameColumnExprCb(tls *libc.TLS, pWalker uintptr, pExpr uintptr) (r int32)

//go:linkname _sqlite3WalkSelect goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3WalkSelect
func _sqlite3WalkSelect(tls *libc.TLS, pWalker uintptr, p uintptr) (r int32)

//go:linkname Xsqlite3_stricmp goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_stricmp
func Xsqlite3_stricmp(tls *libc.TLS, zLeft uintptr, zRight uintptr) (r int32)

//go:linkname _renameTokenFind goforj.dev/sqlite/internal/engine/sqlpart5._renameTokenFind
func _renameTokenFind(tls *libc.TLS, pParse unsafe.Pointer, pCtx unsafe.Pointer, pPtr uintptr) (r uintptr)

//go:linkname _sqlite3WalkExprList goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3WalkExprList
func _sqlite3WalkExprList(tls *libc.TLS, pWalker uintptr, p uintptr) (r int32)

//go:linkname _renameResolveTrigger goforj.dev/sqlite/internal/engine/sqlpart5._renameResolveTrigger
func _renameResolveTrigger(tls *libc.TLS, pParse uintptr) (r int32)

//go:linkname _sqlite3LocateTableItem goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3LocateTableItem
func _sqlite3LocateTableItem(tls *libc.TLS, pParse uintptr, flags Tu32, p uintptr) (r uintptr)

//go:linkname _renameColumnElistNames goforj.dev/sqlite/internal/engine/sqlpart5._renameColumnElistNames
func _renameColumnElistNames(tls *libc.TLS, pParse unsafe.Pointer, pCtx unsafe.Pointer, pEList uintptr, zOld uintptr)

//go:linkname _renameColumnIdlistNames goforj.dev/sqlite/internal/engine/sqlpart5._renameColumnIdlistNames
func _renameColumnIdlistNames(tls *libc.TLS, pParse unsafe.Pointer, pCtx unsafe.Pointer, pIdList uintptr, zOld uintptr)

//go:linkname _renameWalkTrigger goforj.dev/sqlite/internal/engine/sqlpart5._renameWalkTrigger
func _renameWalkTrigger(tls *libc.TLS, pWalker uintptr, pTrigger uintptr)

//go:linkname _renameEditSql goforj.dev/sqlite/internal/engine/sqlpart5._renameEditSql
func _renameEditSql(tls *libc.TLS, pCtx uintptr, pRename unsafe.Pointer, zSql uintptr, zNew uintptr, bQuote int32) (r int32)

//go:linkname _sqlite3WritableSchema goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3WritableSchema
func _sqlite3WritableSchema(tls *libc.TLS, db uintptr) (r int32)

//go:linkname Xsqlite3_result_value goforj.dev/sqlite/internal/engine/sqlpart3.Xsqlite3_result_value
func Xsqlite3_result_value(tls *libc.TLS, pCtx uintptr, pValue uintptr)

//go:linkname _renameColumnParseError goforj.dev/sqlite/internal/engine/sqlpart5._renameColumnParseError
func _renameColumnParseError(tls *libc.TLS, pCtx uintptr, zWhen uintptr, pType uintptr, pObject uintptr, pParse unsafe.Pointer)

//go:linkname Xsqlite3_result_error_code goforj.dev/sqlite/internal/engine/sqlpart3.Xsqlite3_result_error_code
func Xsqlite3_result_error_code(tls *libc.TLS, pCtx uintptr, errCode int32)

//go:linkname _renameParseCleanup goforj.dev/sqlite/internal/engine/sqlpart7._renameParseCleanup
func _renameParseCleanup(tls *libc.TLS, pParse unsafe.Pointer)

//go:linkname _renameTokenFree goforj.dev/sqlite/internal/engine/sqlpart5._renameTokenFree
func _renameTokenFree(tls *libc.TLS, db uintptr, pToken uintptr)

//go:linkname _sqlite3UpsertDup goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3UpsertDup
func _sqlite3UpsertDup(tls *libc.TLS, db uintptr, p uintptr) (r uintptr)

//go:linkname Xsqlite3_snprintf goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_snprintf
func Xsqlite3_snprintf(tls *libc.TLS, n int32, zBuf uintptr, zFormat uintptr, va uintptr) (r uintptr)

//go:linkname _sqlite3WhereClauseInit goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3WhereClauseInit
func _sqlite3WhereClauseInit(tls *libc.TLS, pWC uintptr, pWInfo uintptr)

//go:linkname _sqlite3WhereSplit goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3WhereSplit
func _sqlite3WhereSplit(tls *libc.TLS, pWC uintptr, pExpr uintptr, op Tu8)

//go:linkname _sqlite3WhereExprAnalyze goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3WhereExprAnalyze
func _sqlite3WhereExprAnalyze(tls *libc.TLS, pTabList uintptr, pWC uintptr)

//go:linkname _allowedOp goforj.dev/sqlite/internal/engine/sqlpart8._allowedOp
func _allowedOp(tls *libc.TLS, op int32) (r int32)

//go:linkname _sqlite3WhereGetMask goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3WhereGetMask
func _sqlite3WhereGetMask(tls *libc.TLS, pMaskSet uintptr, iCursor int32) (r TBitmask)

//go:linkname _whereNthSubterm goforj.dev/sqlite/internal/engine/sqlpart8._whereNthSubterm
func _whereNthSubterm(tls *libc.TLS, pTerm uintptr, N int32) (r uintptr)

//go:linkname _whereCombineDisjuncts goforj.dev/sqlite/internal/engine/sqlpart8._whereCombineDisjuncts
func _whereCombineDisjuncts(tls *libc.TLS, pSrc uintptr, pWC uintptr, pOne uintptr, pTwo uintptr)

//go:linkname _sqlite3ExprCompare goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3ExprCompare
func _sqlite3ExprCompare(tls *libc.TLS, pParse uintptr, pA uintptr, pB uintptr, iTab int32) (r int32)

//go:linkname _sqlite3ExprCompareCollSeq goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ExprCompareCollSeq
func _sqlite3ExprCompareCollSeq(tls *libc.TLS, pParse uintptr, p unsafe.Pointer) (r uintptr)

//go:linkname _sqlite3ExprAddCollateString goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3ExprAddCollateString
func _sqlite3ExprAddCollateString(tls *libc.TLS, pParse uintptr, pExpr uintptr, zC uintptr) (r uintptr)

//go:linkname _transferJoinMarkings goforj.dev/sqlite/internal/engine/sqlpart8._transferJoinMarkings
func _transferJoinMarkings(tls *libc.TLS, pDerived uintptr, pBase uintptr)

//go:linkname _whereClauseInsert goforj.dev/sqlite/internal/engine/sqlpart11._whereClauseInsert
func _whereClauseInsert(tls *libc.TLS, pWC uintptr, p uintptr, wtFlags Tu16) (r int32)

//go:linkname _exprAnalyze goforj.dev/sqlite/internal/engine/sqlpart8._exprAnalyze
func _exprAnalyze(tls *libc.TLS, pSrc uintptr, pWC uintptr, idxTerm int32)

//go:linkname _markTermAsChild goforj.dev/sqlite/internal/engine/sqlpart8._markTermAsChild
func _markTermAsChild(tls *libc.TLS, pWC uintptr, iChild int32, iParent int32)

//go:linkname _sqlite3VdbeMemSetNull goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeMemSetNull
func _sqlite3VdbeMemSetNull(tls *libc.TLS, pMem uintptr)

//go:linkname _sqlite3ErrorToParser goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ErrorToParser
func _sqlite3ErrorToParser(tls *libc.TLS, db uintptr, errCode int32) (r int32)

//go:linkname _sqlite3VdbeMemClearAndResize goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeMemClearAndResize
func _sqlite3VdbeMemClearAndResize(tls *libc.TLS, pMem uintptr, szNew int32) (r int32)

//go:linkname _sqlite3VdbeMemRelease goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeMemRelease
func _sqlite3VdbeMemRelease(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3DbMallocSize goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbMallocSize
func _sqlite3DbMallocSize(tls *libc.TLS, db unsafe.Pointer, p uintptr) (r int32)

//go:linkname _sqlite3VdbeMemHandleBom goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3VdbeMemHandleBom
func _sqlite3VdbeMemHandleBom(tls *libc.TLS, pMem uintptr) (r int32)

//go:linkname _windowRemoveExprFromSelect goforj.dev/sqlite/internal/engine/sqlpart7._windowRemoveExprFromSelect
func _windowRemoveExprFromSelect(tls *libc.TLS, pSelect uintptr, pExpr uintptr)

//go:linkname _journalHdrOffset goforj.dev/sqlite/internal/engine/sqlpart4._journalHdrOffset
func _journalHdrOffset(tls *libc.TLS, pPager uintptr) (r Ti64)

//go:linkname _sqlite3OsDeviceCharacteristics goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3OsDeviceCharacteristics
func _sqlite3OsDeviceCharacteristics(tls *libc.TLS, id uintptr) (r int32)

//go:linkname _aJournalMagic goforj.dev/sqlite/internal/engine/sqlbase._aJournalMagic
var _aJournalMagic [8]uint8

//go:linkname _sqlite3Put4byte goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Put4byte
func _sqlite3Put4byte(tls *libc.TLS, p unsafe.Pointer, v Tu32)

//go:linkname Xsqlite3_randomness goforj.dev/sqlite/internal/engine/sqlpart9.Xsqlite3_randomness
func Xsqlite3_randomness(tls *libc.TLS, N int32, pBuf uintptr)

//go:linkname _sqlite3OsWrite goforj.dev/sqlite/internal/engine/sqlbase._sqlite3OsWrite
func _sqlite3OsWrite(tls *libc.TLS, id uintptr, pBuf uintptr, amt int32, offset Ti64) (r int32)

//go:linkname _pagerOpentemp goforj.dev/sqlite/internal/engine/sqlpart10._pagerOpentemp
func _pagerOpentemp(tls *libc.TLS, pPager uintptr, pFile uintptr, vfsFlags int32) (r int32)

//go:linkname _sqlite3OsFileControlHint goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3OsFileControlHint
func _sqlite3OsFileControlHint(tls *libc.TLS, id uintptr, op int32, pArg uintptr)

//go:linkname _pager_write_changecounter goforj.dev/sqlite/internal/engine/sqlpart4._pager_write_changecounter
func _pager_write_changecounter(tls *libc.TLS, pPg uintptr)

//go:linkname _backupUpdate goforj.dev/sqlite/internal/engine/sqlpart8._backupUpdate
func _backupUpdate(tls *libc.TLS, p uintptr, iPage TPgno, aData uintptr)

//go:linkname _sqlite3WhereExprListUsage goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3WhereExprListUsage
func _sqlite3WhereExprListUsage(tls *libc.TLS, pMaskSet uintptr, pList uintptr) (r TBitmask)

//go:linkname _sqlite3Fts5IterClose goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3Fts5IterClose
func _sqlite3Fts5IterClose(tls *libc.TLS, pIndexIter uintptr)

//go:linkname _sqlite3Fts5IndexQuery goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3Fts5IndexQuery
func _sqlite3Fts5IndexQuery(tls *libc.TLS, p uintptr, pToken uintptr, nToken int32, flags int32, pColset uintptr, ppIter uintptr) (r int32)

//go:linkname _fts5ExprSynonymRowid goforj.dev/sqlite/internal/engine/sqlpart4._fts5ExprSynonymRowid
func _fts5ExprSynonymRowid(tls *libc.TLS, pTerm uintptr, bDesc int32, pbEof unsafe.Pointer) (r Ti64)

//go:linkname _sqlite3Fts5IterNextFrom goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3Fts5IterNextFrom
func _sqlite3Fts5IterNextFrom(tls *libc.TLS, pIndexIter uintptr, iMatch Ti64) (r int32)

//go:linkname _sqlite3Fts5IterNext goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3Fts5IterNext
func _sqlite3Fts5IterNext(tls *libc.TLS, pIndexIter uintptr) (r int32)

//go:linkname _fts5ExprNodeTest_STRING goforj.dev/sqlite/internal/engine/sqlpart4._fts5ExprNodeTest_STRING
func _fts5ExprNodeTest_STRING(tls *libc.TLS, pExpr uintptr, pNode uintptr) (r int32)

//go:linkname _fts5WriteFlushLeaf goforj.dev/sqlite/internal/engine/sqlpart10._fts5WriteFlushLeaf
func _fts5WriteFlushLeaf(tls *libc.TLS, p uintptr, pWriter uintptr)

//go:linkname _sqlite3Fts5BufferSize goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3Fts5BufferSize
func _sqlite3Fts5BufferSize(tls *libc.TLS, pRc unsafe.Pointer, pBuf unsafe.Pointer, nByte Tu32) (r int32)

//go:linkname _sqlite3Fts5PutVarint goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3Fts5PutVarint
func _sqlite3Fts5PutVarint(tls *libc.TLS, p unsafe.Pointer, v Tu64) (r int32)

//go:linkname _fts5PrefixCompress goforj.dev/sqlite/internal/engine/sqlpart10._fts5PrefixCompress
func _fts5PrefixCompress(tls *libc.TLS, nOld int32, pOld uintptr, pNew uintptr) (r int32)

//go:linkname _fts5WriteBtreeTerm goforj.dev/sqlite/internal/engine/sqlpart10._fts5WriteBtreeTerm
func _fts5WriteBtreeTerm(tls *libc.TLS, p uintptr, pWriter uintptr, nTerm int32, pTerm uintptr)

//go:linkname _sqlite3Fts5BufferAppendVarint goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3Fts5BufferAppendVarint
func _sqlite3Fts5BufferAppendVarint(tls *libc.TLS, pRc unsafe.Pointer, pBuf unsafe.Pointer, iVal Ti64)

//go:linkname _sqlite3Fts5BufferAppendBlob goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3Fts5BufferAppendBlob
func _sqlite3Fts5BufferAppendBlob(tls *libc.TLS, pRc unsafe.Pointer, pBuf uintptr, nData Tu32, pData uintptr)

//go:linkname _sqlite3Fts5BufferSet goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3Fts5BufferSet
func _sqlite3Fts5BufferSet(tls *libc.TLS, pRc unsafe.Pointer, pBuf uintptr, nData int32, pData uintptr)

//go:linkname _sqlite3LookasideUsed goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3LookasideUsed
func _sqlite3LookasideUsed(tls *libc.TLS, db uintptr, pHighwater unsafe.Pointer) (r int32)

//go:linkname Xsqlite3_free goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_free
func Xsqlite3_free(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3BeginBenignMalloc goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3BeginBenignMalloc
func _sqlite3BeginBenignMalloc(tls *libc.TLS)

//go:linkname _sqlite3Malloc goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Malloc
func _sqlite3Malloc(tls *libc.TLS, n Tu64) (r uintptr)

//go:linkname _sqlite3EndBenignMalloc goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3EndBenignMalloc
func _sqlite3EndBenignMalloc(tls *libc.TLS)

//go:linkname _sqlite3MallocSize goforj.dev/sqlite/internal/engine/sqlbase._sqlite3MallocSize
func _sqlite3MallocSize(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _aSyscall goforj.dev/sqlite/internal/engine/sqlbase._aSyscall
var _aSyscall [29]Tunix_syscall

//go:linkname _sqlite3ProgressCheck goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ProgressCheck
func _sqlite3ProgressCheck(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3ExprIsLikeOperator goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3ExprIsLikeOperator
func _sqlite3ExprIsLikeOperator(tls *libc.TLS, pExpr uintptr) (r int32)

//go:linkname _estLikePatternLength goforj.dev/sqlite/internal/engine/sqlpart7._estLikePatternLength
func _estLikePatternLength(tls *libc.TLS, p uintptr, eCode Tu16) (r int32)

//go:linkname _openDatabase goforj.dev/sqlite/internal/engine/sqlpart10._openDatabase
func _openDatabase(tls *libc.TLS, zFilename uintptr, ppDb unsafe.Pointer, flags uint32, zVfs uintptr) (r int32)

//go:linkname _sqlite3ExprTruthValue goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ExprTruthValue
func _sqlite3ExprTruthValue(tls *libc.TLS, pExpr uintptr) (r int32)

//go:linkname _fts5SetupPrefixIterTokendata goforj.dev/sqlite/internal/engine/sqlpart10._fts5SetupPrefixIterTokendata
func _fts5SetupPrefixIterTokendata(tls *libc.TLS, pIter uintptr, pToken uintptr, nToken int32) (r int32)

//go:linkname callback_sqlite3ExprDeleteGeneric goforj.dev/sqlite/internal/engine/sqlpart7.callback_sqlite3ExprDeleteGeneric
func callback_sqlite3ExprDeleteGeneric() func(tls *libc.TLS, db uintptr, p uintptr)

//go:linkname callback_sqlite3ExprListDeleteGeneric goforj.dev/sqlite/internal/engine/sqlpart7.callback_sqlite3ExprListDeleteGeneric
func callback_sqlite3ExprListDeleteGeneric() func(tls *libc.TLS, db uintptr, pList uintptr)

//go:linkname callback_sqlite3SelectDeleteGeneric goforj.dev/sqlite/internal/engine/sqlpart7.callback_sqlite3SelectDeleteGeneric
func callback_sqlite3SelectDeleteGeneric() func(tls *libc.TLS, db uintptr, p uintptr)

//go:linkname callback_renameColumnSelectCb goforj.dev/sqlite/internal/engine/sqlpart5.callback_renameColumnSelectCb
func callback_renameColumnSelectCb() func(tls *libc.TLS, pWalker uintptr, p uintptr) (r int32)

//go:linkname callback_sqlite3RowSetClear goforj.dev/sqlite/internal/engine/sqlpart3.callback_sqlite3RowSetClear
func callback_sqlite3RowSetClear() func(tls *libc.TLS, pArg uintptr)

const BTREE_SCHEMA_VERSION = 1

const BTREE_UNORDERED = 8

const COLTYPE_CUSTOM = 0

const DBFLAG_SchemaChange = 1

const EP_InfixFunc = 256

const FTS5INDEX_QUERY_DESC = 2

const FTS5INDEX_QUERY_PREFIX = 1

const JT_INNER = 1

const KEYINFO_ORDER_BIGNULL = 2

const KEYINFO_ORDER_DESC = 1

const M10d_Any = 1

const M10d_No = 2

const M10d_Yes = 0

const MEM_Blob = 16

const MEM_Dyn = 4096

const MEM_Static = 8192

const MEM_Str = 2

const NC_GenCol = 8

const NC_IsCheck = 4

const NC_UUpsert = 512

const OE_Abort = 2

const OE_Cascade = 10

const OE_Default = 11

const OE_Fail = 3

const OE_Ignore = 4

const OE_None = 0

const OE_Replace = 5

const OE_Restrict = 7

const OE_Rollback = 1

const OE_SetDflt = 9

const OE_SetNull = 8

const OE_Update = 6

const ONEPASS_OFF = 0

const ONEPASS_SINGLE = 1

const OPFLAG_APPEND = 8

const OPFLAG_FORDELETE = 8

const OPFLAG_ISNOOP = 64

const OPFLAG_ISUPDATE = 4

const OPFLAG_P2ISREG = 16

const OPFLAG_PERMUTE = 1

const OPFLAG_SAVEPOSITION = 2

const OPFLAG_USESEEKRESULT = 16

const OP_AddImm = 87

const OP_BeginSubrtn = 75

const OP_Blob = 78

const OP_Clear = 146

const OP_Close = 123

const OP_ClrSubtype = 181

const OP_Column = 95

const OP_Compare = 91

const OP_Copy = 81

const OP_Count = 99

const OP_CursorLock = 168

const OP_CursorUnlock = 169

const OP_DecrJumpZero = 62

const OP_Delete = 131

const OP_Eq = 54

const OP_FilterAdd = 184

const OP_FinishSeek = 144

const OP_Found = 28

const OP_Gosub = 10

const OP_Goto = 9

const OP_HaltIfNull = 70

const OP_IdxInsert = 139

const OP_IdxLE = 40

const OP_IdxRowid = 143

const OP_IfNot = 17

const OP_IfNotZero = 61

const OP_IfPos = 60

const OP_InitCoroutine = 11

const OP_Insert = 129

const OP_IntCopy = 83

const OP_Integer = 72

const OP_IsNull = 51

const OP_Jump = 14

const OP_Last = 31

const OP_MakeRecord = 98

const OP_MustBeInt = 13

const OP_Ne = 53

const OP_NewRowid = 128

const OP_Next = 39

const OP_NoConflict = 26

const OP_NotExists = 30

const OP_NotFound = 27

const OP_NotNull = 52

const OP_Null = 76

const OP_NullRow = 137

const OP_OffsetLimit = 161

const OP_Once = 15

const OP_OpenDup = 116

const OP_OpenEphemeral = 119

const OP_OpenPseudo = 122

const OP_OpenRead = 113

const OP_OpenWrite = 114

const OP_Permutation = 90

const OP_ResetCount = 132

const OP_ResetSorter = 147

const OP_ResultRow = 85

const OP_Return = 68

const OP_Rewind = 35

const OP_RowData = 135

const OP_RowSetAdd = 157

const OP_RowSetRead = 47

const OP_Rowid = 136

const OP_SCopy = 82

const OP_Sequence = 127

const OP_SequenceTest = 121

const OP_SetCookie = 101

const OP_SoftNull = 77

const OP_Sort = 34

const OP_SorterData = 134

const OP_SorterInsert = 140

const OP_SorterNext = 37

const OP_SorterOpen = 120

const OP_SorterSort = 33

const OP_SqlExec = 149

const OP_Trace = 185

const OP_VUpdate = 7

const OP_Yield = 12

const P4_TRANSIENT = 0

const P5_ConstraintCheck = 3

const P5_ConstraintNotNull = 1

const PARSE_MODE_NORMAL = 0

const SAVEPOINT_BEGIN = 0

const SAVEPOINT_RELEASE = 1

const SAVEPOINT_ROLLBACK = 2

const SF_Aggregate = 8

const SF_All = 2

const SF_Distinct = 1

const SF_FixedLimit = 16384

const SF_IncludeHidden = 131072

const SF_MultiValue = 1024

const SF_NestedFrom = 2048

const SF_OrderByReqd = 134217728

const SF_Values = 512

const SORTER_MAX_MERGE_COUNT = 16

const SQLITE_ABORT = 4

const SQLITE_AFF_BLOB = 65

const SQLITE_AFF_NONE = 64

const SQLITE_AFF_NUMERIC = 67

const SQLITE_BUSY = 5

const SQLITE_DELETE = 9

const SQLITE_ECEL_DUP = 1

const SQLITE_ECEL_REF = 4

const SQLITE_ERROR = 1

const SQLITE_FCNTL_SIZE_HINT = 5

const SQLITE_IDXTYPE_APPDEF = 0

const SQLITE_IDXTYPE_UNIQUE = 1

const SQLITE_INDEX_CONSTRAINT_LIMIT = 73

const SQLITE_INDEX_CONSTRAINT_OFFSET = 74

const SQLITE_INSERT = 18

const SQLITE_JUMPIFNULL = 16

const SQLITE_MAX_LENGTH = 1000000000

const SQLITE_NOMEM = 7

const SQLITE_NOTNULL = 144

const SQLITE_OK = 0

const SQLITE_READ = 20

const SQLITE_RECURSIVE = 33

const SQLITE_SELECT = 21

const SQLITE_SO_ASC = 0

const SQLITE_SO_DESC = 1

const SQLITE_TOOBIG = 18

const SQLITE_UPDATE = 23

const SQLITE_UTF16BE = 3

const SQLITE_UTF8 = 1

const SRT_Coroutine = 11

const SRT_Discard = 2

const SRT_DistFifo = 3

const SRT_DistQueue = 4

const SRT_EphemTab = 10

const SRT_Exists = 1

const SRT_Fifo = 6

const SRT_Mem = 8

const SRT_Output = 7

const SRT_Queue = 5

const SRT_Set = 9

const SRT_Table = 12

const SRT_Upfrom = 13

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

type TAuthContext = struct {
	FzAuthContext uintptr
	FpParse       uintptr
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

type TDbpageTable = struct {
	Fbase      Tsqlite3_vtab
	Fdb        uintptr
	FiDbTrunc  int32
	FpgnoTrunc TPgno
}

type TDistinctCtx = struct {
	FisTnct    Tu8
	FeTnctType Tu8
	FtabTnct   int32
	FaddrTnct  int32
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

const TF_Readonly = 1

const TF_Shadow = 4096

const TF_Strict = 65536

type TFrameBound = struct {
	FeType int32
	FpExpr uintptr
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

type TFts5FullTable = struct {
	Fp          TFts5Table
	FpStorage   uintptr
	FpGlobal    uintptr
	FpSortCsr   uintptr
	FiSavepoint int32
}

type TFts5PageWriter = struct {
	Fpgno       int32
	FiPrevPgidx int32
	Fbuf        TFts5Buffer
	Fpgidx      TFts5Buffer
	Fterm       TFts5Buffer
}

type TFts5Table = struct {
	Fbase    Tsqlite3_vtab
	FpConfig uintptr
	FpIndex  uintptr
}

type TFts5TermsetEntry = struct {
	FpTerm uintptr
	FnTerm int32
	FiIdx  int32
	FpNext uintptr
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

type THash = struct {
	Fhtsize uint32
	Fcount  uint32
	Ffirst  uintptr
	Fht     uintptr
}

type TIdList_item = struct{ FzName uintptr }

type TIndexListTerm = struct {
	Fp  uintptr
	Fix int32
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

const TK_ALL = 136

const TK_AND = 44

const TK_ASTERISK = 180

const TK_BEFORE = 33

const TK_BETWEEN = 49

const TK_BLOB = 155

const TK_CASE = 158

const TK_CAST = 36

const TK_COLUMN = 168

const TK_CURRENT = 86

const TK_DEFERRED = 7

const TK_DELETE = 129

const TK_DOT = 142

const TK_EQ = 54

const TK_ERROR = 182

const TK_EXISTS = 20

const TK_FILTER = 167

const TK_FLOAT = 154

const TK_ID = 60

const TK_IN = 50

const TK_INSERT = 128

const TK_INSTEAD = 66

const TK_INTEGER = 156

const TK_IS = 45

const TK_ISNOT = 46

const TK_LIMIT = 149

const TK_MATCH = 47

const TK_NE = 53

const TK_NOT = 19

const TK_NOTNULL = 52

const TK_NULL = 122

const TK_OR = 43

const TK_RAISE = 72

const TK_REGISTER = 176

const TK_ROW = 76

const TK_SELECT = 139

const TK_STRING = 118

const TK_UMINUS = 174

const TK_UNBOUNDED = 91

const TK_UPDATE = 130

const TK_UPLUS = 173

const TK_VARIABLE = 157

const TK_VECTOR = 177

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

type TPgHdr = TDbPage

type TPgno = uint32

const TRIGGER_AFTER = 2

const TRIGGER_BEFORE = 1

type TRenameCtx = struct {
	FpList uintptr
	FnList int32
	FiCol  int32
	FpTab  uintptr
	FzOld  uintptr
}

type TRowLoadInfo = struct {
	FregResult int32
	FecelFlags Tu8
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

type TSelectDest = struct {
	FeDest    Tu8
	FiSDParm  int32
	FiSDParm2 int32
	FiSdst    int32
	FnSdst    int32
	FzAffSdst uintptr
	FpOrderBy uintptr
}

type TSortCtx = struct {
	FpOrderBy         uintptr
	FnOBSat           int32
	FiECursor         int32
	FregReturn        int32
	FlabelBkOut       int32
	FaddrSortIndex    int32
	FlabelDone        int32
	FlabelOBLopt      int32
	FsortFlags        Tu8
	FpDeferredRowLoad uintptr
}

type TSorterCompare = uintptr

type TSubquery = struct {
	FpSelect     uintptr
	FaddrFillSub int32
	FregReturn   int32
	FregResult   int32
}

type TSubrtnSig = struct {
	FselId     int32
	FbComplete Tu8
	FzAff      uintptr
	FiTable    int32
	FiAddr     int32
	FregReturn int32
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

type TTrigEvent = struct {
	Fa int32
	Fb uintptr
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

type Tsqlite3_syscall_ptr = uintptr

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

type TyDbMask = uint32

type TynVar = int16

type TyyParser = struct {
	Fyytos      uintptr
	FpParse     uintptr
	FyystackEnd uintptr
	Fyystack    uintptr
	Fyystk0     [50]TyyStackEntry
}

type TyyStackEntry = struct {
	Fstateno uint16
	Fmajor   uint16
	Fminor   TYYMINORTYPE
}

const WHERE_DISTINCTBY = 128

const WHERE_DISTINCT_NOOP = 0

const WHERE_DISTINCT_UNORDERED = 3

const WHERE_GROUPBY = 64

const WHERE_ONEPASS_DESIRED = 4

const WHERE_ONEPASS_MULTIROW = 8

const WHERE_ORDERBY_MAX = 2

const WHERE_ORDERBY_MIN = 1

const WHERE_ORDERBY_NORMAL = 0

const WHERE_SELFCULL = 8388608

const WHERE_SORTBYGROUP = 512

const WHERE_WANT_DISTINCT = 256

const WO_AND = 1024

const WO_AUX = 64

const WO_OR = 512

func Xsqlite3_value_int(tls *libc.TLS, pVal uintptr) (r int32) {
	return int32(_sqlite3VdbeIntValue(tls, pVal))
}

func Xsqlite3_value_int64(tls *libc.TLS, pVal uintptr) (r Tsqlite_int64) {
	return _sqlite3VdbeIntValue(tls, pVal)
}

func Xsqlite3_value_text(tls *libc.TLS, pVal uintptr) (r uintptr) {
	return _sqlite3ValueText(tls, pVal, uint8(SQLITE_UTF8))
}

func Xsqlite3_value_text16be(tls *libc.TLS, pVal uintptr) (r uintptr) {
	return _sqlite3ValueText(tls, pVal, uint8(SQLITE_UTF16BE))
}

func Xsqlite3_vtab_in_first(tls *libc.TLS, pVal uintptr, ppOut uintptr) (r int32) {
	return _valueFromValueList(tls, pVal, ppOut, 0)
}

func __ccgo_fp(f interface{}) uintptr {
	type iface [2]uintptr
	return (*iface)(unsafe.Pointer(&f))[1]
}

func _agginfoFree(tls *libc.TLS, db uintptr, pArg uintptr) {
	var p uintptr
	p = pArg
	_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), (*TAggInfo)(unsafe.Pointer(p)).FaCol)
	_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), (*TAggInfo)(unsafe.Pointer(p)).FaFunc)
	_sqlite3DbFreeNN(tls, unsafe.Pointer(db), p)
}

func _codeOffset(tls *libc.TLS, v uintptr, iOffset int32, iContinue int32) {
	if iOffset > 0 {
		_sqlite3VdbeAddOp3(tls, v, int32(OP_IfPos), iOffset, iContinue, int32(1))
	}
}

func _dbpageRollbackTo(tls *libc.TLS, pVtab uintptr, notUsed1 int32) (r int32) {
	var pTab uintptr
	pTab = pVtab
	(*TDbpageTable)(unsafe.Pointer(pTab)).FpgnoTrunc = uint32(0)
	_ = notUsed1
	return SQLITE_OK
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

func _fts5ParseTokenize(tls *libc.TLS, pContext uintptr, tflags int32, pToken uintptr, nToken int32, iUnused1 int32, iUnused2 int32) int32 {
	return _fts5ParseTokenize__ccgo_gp(tls, unsafe.Pointer(pContext), tflags, pToken, nToken, iUnused1, iUnused2)
}

func _hasAnchor(tls *libc.TLS, p uintptr) (r int32) {
	for p != 0 && (*TSelect)(unsafe.Pointer(p)).FselFlags&8192 != 0 {
		p = (*TSelect)(unsafe.Pointer(p)).FpPrior
	}
	return libc.BoolInt32(p != 0)
}

func _innerLoopLoadRow(tls *libc.TLS, pParse uintptr, pSelect uintptr, pInfo unsafe.Pointer) {
	_sqlite3ExprCodeExprList(tls, pParse, (*TSelect)(unsafe.Pointer(pSelect)).FpEList, *(*int32)(pInfo), 0, *(*Tu8)(unsafe.Add(pInfo, 4)))
}

func _rbuVfsDelete(tls *libc.TLS, pVfs uintptr, zPath uintptr, dirSync int32) (r int32) {
	var pRealVfs uintptr
	pRealVfs = (*Trbu_vfs)(unsafe.Pointer(pVfs)).FpRealVfs
	return (*(*func(*libc.TLS, uintptr, uintptr, int32) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_vfs)(unsafe.Pointer(pRealVfs)).FxDelete})))(tls, pRealVfs, zPath, dirSync)
}

func _rbuVfsDeviceCharacteristics(tls *libc.TLS, pFile uintptr) (r int32) {
	var p uintptr
	p = pFile
	return (*(*func(*libc.TLS, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_io_methods)(unsafe.Pointer((*Tsqlite3_file)(unsafe.Pointer((*Trbu_file)(unsafe.Pointer(p)).FpReal)).FpMethods)).FxDeviceCharacteristics})))(tls, (*Trbu_file)(unsafe.Pointer(p)).FpReal)
}

func _rbuVfsDlOpen(tls *libc.TLS, pVfs uintptr, zPath uintptr) (r uintptr) {
	var pRealVfs uintptr
	pRealVfs = (*Trbu_vfs)(unsafe.Pointer(pVfs)).FpRealVfs
	return (*(*func(*libc.TLS, uintptr, uintptr) uintptr)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_vfs)(unsafe.Pointer(pRealVfs)).FxDlOpen})))(tls, pRealVfs, zPath)
}

func _sqlite3BackupUpdate(tls *libc.TLS, pBackup uintptr, iPage TPgno, aData uintptr) {
	if pBackup != 0 {
		_backupUpdate(tls, pBackup, iPage, aData)
	}
}

func _sqlite3ExprDeferredDelete(tls *libc.TLS, pParse uintptr, pExpr uintptr) (r int32) {
	return libc.BoolInt32(uintptr(0) == _sqlite3ParserAddCleanup(tls, pParse, __ccgo_fp(callback_sqlite3ExprDeleteGeneric()), pExpr))
}

func _sqlite3ExprIsConstant(tls *libc.TLS, pParse uintptr, p uintptr) (r int32) {
	return _exprIsConst(tls, pParse, p, int32(1))
}

func _sqlite3Fts5StructureTest(tls *libc.TLS, p uintptr, pStruct uintptr) (r int32) {
	if (*TFts5Index)(unsafe.Pointer(p)).FpStruct != pStruct {
		return int32(SQLITE_ABORT)
	}
	return SQLITE_OK
}

func _sqlite3OsAccess(tls *libc.TLS, pVfs uintptr, zPath uintptr, flags int32, pResOut uintptr) (r int32) {
	return (*(*func(*libc.TLS, uintptr, uintptr, int32, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_vfs)(unsafe.Pointer(pVfs)).FxAccess})))(tls, pVfs, zPath, flags, pResOut)
}

func _sqlite3OsSync(tls *libc.TLS, id uintptr, flags int32) (r int32) {
	var v1 int32
	if flags != 0 {
		v1 = (*(*func(*libc.TLS, uintptr, int32) int32)(unsafe.Pointer(&struct{ uintptr }{(*Tsqlite3_io_methods)(unsafe.Pointer((*Tsqlite3_file)(unsafe.Pointer(id)).FpMethods)).FxSync})))(tls, id, flags)
	} else {
		v1 = SQLITE_OK
	}
	return v1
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

func _sqlite3VdbeCurrentAddr(tls *libc.TLS, p uintptr) (r int32) {
	return (*TVdbe)(unsafe.Pointer(p)).FnOp
}

func _sqlite3VdbeExplainPop(tls *libc.TLS, pParse uintptr) {
	(*TParse)(unsafe.Pointer(pParse)).FaddrExplain = _sqlite3VdbeExplainParent(tls, pParse)
}

func _sqlite3VdbeGetLastOp(tls *libc.TLS, p uintptr) (r uintptr) {
	return _sqlite3VdbeGetOp(tls, p, (*TVdbe)(unsafe.Pointer(p)).FnOp-1)
}

func _sqlite3VdbeGoto(tls *libc.TLS, p uintptr, iDest int32) (r int32) {
	return _sqlite3VdbeAddOp3(tls, p, int32(OP_Goto), 0, iDest, 0)
}

func _sqlite3VdbeHasSubProgram(tls *libc.TLS, pVdbe uintptr) (r int32) {
	return libc.BoolInt32((*TVdbe)(unsafe.Pointer(pVdbe)).FpProgram != 0)
}

func _sqlite3VdbeJumpHere(tls *libc.TLS, p uintptr, addr int32) {
	_sqlite3VdbeChangeP2(tls, p, addr, (*TVdbe)(unsafe.Pointer(p)).FnOp)
}

func _sqlite3WhereBreakLabel(tls *libc.TLS, pWInfo uintptr) (r int32) {
	return (*TWhereInfo)(unsafe.Pointer(pWInfo)).FiBreak
}

func _sqlite3WhereContinueLabel(tls *libc.TLS, pWInfo uintptr) (r int32) {
	return (*TWhereInfo)(unsafe.Pointer(pWInfo)).FiContinue
}

func _sqlite3WhereOutputRowCount(tls *libc.TLS, pWInfo uintptr) (r TLogEst) {
	return (*TWhereInfo)(unsafe.Pointer(pWInfo)).FnRowOut
}

func _vdbeIncrMergerSetThreads(tls *libc.TLS, pIncr uintptr) {
	(*TIncrMerger)(unsafe.Pointer(pIncr)).FbUseThread = int32(1)
	(*TSortSubtask)(unsafe.Pointer((*TIncrMerger)(unsafe.Pointer(pIncr)).FpTask)).Ffile2.FiEof -= int64((*TIncrMerger)(unsafe.Pointer(pIncr)).FmxSz)
}

func _vdbeSorterTreeDepth(tls *libc.TLS, nPMA int32) (r int32) {
	var nDepth int32
	var nDiv Ti64
	nDepth = 0
	nDiv = int64(SORTER_MAX_MERGE_COUNT)
	for nDiv < int64(nPMA) {
		nDiv = nDiv * 16
		nDepth = nDepth + 1
	}
	return nDepth
}

func _sqlite3CodeRhsOfIN(tls *libc.TLS, pParse uintptr, pExpr uintptr, iTab int32, allowBloom int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var addr, addrBloom, addrOnce, i, i1, nVal, r1, r2, rc, regBloom, v1 int32
	var dest TSelectDest
	var p, pColl, pCopy, pE2, pEList, pItem, pKeyInfo, pLeft, pList, pSelect, pSig, v, v2 uintptr
	var _ int8
	addrOnce = 0
	pKeyInfo = uintptr(0)
	pSig = uintptr(0)
	v = (*TParse)(unsafe.Pointer(pParse)).FpVdbe
	if !((*TExpr)(unsafe.Pointer(pExpr)).Fflags&uint32(64) != uint32(0)) && (*TParse)(unsafe.Pointer(pParse)).FiSelfTab == 0 {
		if (*TExpr)(unsafe.Pointer(pExpr)).Fflags&4096 != 0 && (*TSelect)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pExpr + 32)))).FselFlags&2 == 0 {
			pSig = _sqlite3DbMallocRawNN(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, uint64(32))
			if pSig != 0 {
				(*TSubrtnSig)(unsafe.Pointer(pSig)).FselId = int32((*TSelect)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pExpr + 32)))).FselId)
				(*TSubrtnSig)(unsafe.Pointer(pSig)).FzAff = _exprINAffinity(tls, pParse, pExpr)
			}
		}
		if (*TExpr)(unsafe.Pointer(pExpr)).Fflags&uint32(33554432) != 0 || _findCompatibleInRhsSubrtn(tls, pParse, pExpr, pSig) != 0 {
			addrOnce = _sqlite3VdbeAddOp0(tls, v, int32(OP_Once))
			if (*TExpr)(unsafe.Pointer(pExpr)).Fflags&4096 != 0 {
				_sqlite3VdbeExplain(tls, pParse, uint8(0), __ccgo_ts+8403, libc.VaList(bp+16, (*TSelect)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pExpr + 32)))).FselId))
			}
			_sqlite3VdbeAddOp2(tls, v, int32(OP_Gosub), (*(*struct {
				FiAddr     int32
				FregReturn int32
			})(unsafe.Pointer(pExpr + 64))).FregReturn, (*(*struct {
				FiAddr     int32
				FregReturn int32
			})(unsafe.Pointer(pExpr + 64))).FiAddr)
			_sqlite3VdbeAddOp2(tls, v, int32(OP_OpenDup), iTab, (*TExpr)(unsafe.Pointer(pExpr)).FiTable)
			_sqlite3VdbeJumpHere(tls, v, addrOnce)
			if pSig != 0 {
				_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb), (*TSubrtnSig)(unsafe.Pointer(pSig)).FzAff)
				_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb), pSig)
			}
			return
		}
		*(*Tu32)(unsafe.Pointer(pExpr + 4)) |= uint32(33554432)
		v2 = pParse + 60
		*(*int32)(unsafe.Pointer(v2)) = *(*int32)(unsafe.Pointer(v2)) + 1
		v1 = *(*int32)(unsafe.Pointer(v2))
		(*(*struct {
			FiAddr     int32
			FregReturn int32
		})(unsafe.Pointer(pExpr + 64))).FregReturn = v1
		(*(*struct {
			FiAddr     int32
			FregReturn int32
		})(unsafe.Pointer(pExpr + 64))).FiAddr = _sqlite3VdbeAddOp2(tls, v, int32(OP_BeginSubrtn), 0, (*(*struct {
			FiAddr     int32
			FregReturn int32
		})(unsafe.Pointer(pExpr + 64))).FregReturn) + 1
		if pSig != 0 {
			(*TSubrtnSig)(unsafe.Pointer(pSig)).FbComplete = uint8(0)
			(*TSubrtnSig)(unsafe.Pointer(pSig)).FiAddr = (*(*struct {
				FiAddr     int32
				FregReturn int32
			})(unsafe.Pointer(pExpr + 64))).FiAddr
			(*TSubrtnSig)(unsafe.Pointer(pSig)).FregReturn = (*(*struct {
				FiAddr     int32
				FregReturn int32
			})(unsafe.Pointer(pExpr + 64))).FregReturn
			(*TSubrtnSig)(unsafe.Pointer(pSig)).FiTable = iTab
			(*TParse)(unsafe.Pointer(pParse)).FmSubrtnSig = uint8(int32(1) << ((*TSubrtnSig)(unsafe.Pointer(pSig)).FselId & 7))
			_sqlite3VdbeChangeP4(tls, v, -int32(1), pSig, -int32(16))
		}
		addrOnce = _sqlite3VdbeAddOp0(tls, v, int32(OP_Once))
	}
	pLeft = (*TExpr)(unsafe.Pointer(pExpr)).FpLeft
	nVal = _sqlite3ExprVectorSize(tls, pLeft)
	(*TExpr)(unsafe.Pointer(pExpr)).FiTable = iTab
	addr = _sqlite3VdbeAddOp2(tls, v, int32(OP_OpenEphemeral), (*TExpr)(unsafe.Pointer(pExpr)).FiTable, nVal)
	pKeyInfo = _sqlite3KeyInfoAlloc(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, nVal, int32(1))
	if pKeyInfo == 0 {
		return
	}
	if (*TExpr)(unsafe.Pointer(pExpr)).Fflags&4096 != 0 {
		pSelect = *(*uintptr)(unsafe.Pointer(pExpr + 32))
		pEList = (*TSelect)(unsafe.Pointer(pSelect)).FpEList
		if addrOnce != 0 {
			v2 = __ccgo_ts + 1732
		} else {
			v2 = __ccgo_ts + 8426
		}
		_sqlite3VdbeExplain(tls, pParse, uint8(1), __ccgo_ts+8438, libc.VaList(bp+16, v2, (*TSelect)(unsafe.Pointer(pSelect)).FselId))
		if (*TExprList)(unsafe.Pointer(pEList)).FnExpr == nVal {
			addrBloom = 0
			_sqlite3SelectDestInit(tls, unsafe.Pointer(&dest), int32(SRT_Set), iTab)
			dest.FzAffSdst = _exprINAffinity(tls, pParse, pExpr)
			(*TSelect)(unsafe.Pointer(pSelect)).FiLimit = 0
			i = 0
			for {
				if !(i < nVal) {
					break
				}
				p = _sqlite3VectorFieldSubexpr(tls, pLeft, i)
				v2 = _sqlite3BinaryCompareCollSeq(tls, pParse, p, (*(*TExprList_item)(unsafe.Pointer(pEList + 8 + uintptr(i)*32))).FpExpr)
				pColl = v2
				*(*uintptr)(unsafe.Pointer(pKeyInfo + 32 + uintptr(i)*8)) = v2
				if !(_sqlite3IsBinary(tls, pColl) != 0) {
					allowBloom = 0
				}
				goto _4
			_4:
				;
				i = i + 1
			}
			if addrOnce != 0 && allowBloom != 0 && (*Tsqlite3)(unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb)).FdbOptFlags&uint32(524288) == 0 {
				v2 = pParse + 60
				*(*int32)(unsafe.Pointer(v2)) = *(*int32)(unsafe.Pointer(v2)) + 1
				v1 = *(*int32)(unsafe.Pointer(v2))
				regBloom = v1
				addrBloom = _sqlite3VdbeAddOp2(tls, v, int32(OP_Blob), int32(10000), regBloom)
				dest.FiSDParm2 = regBloom
				_sqlite3VdbeChangeP4(tls, v, addr, pKeyInfo, -int32(9))
				pKeyInfo = uintptr(0)
			}
			pCopy = _sqlite3SelectDup(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, pSelect, 0)
			if (*Tsqlite3)(unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb)).FmallocFailed != 0 {
				v1 = int32(1)
			} else {
				v1 = _sqlite3Select(tls, pParse, pCopy, unsafe.Pointer(&dest))
			}
			rc = v1
			_sqlite3SelectDelete(tls, unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb), pCopy)
			_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb), dest.FzAffSdst)
			if addrBloom != 0 {
				(*TVdbeOp)(unsafe.Pointer(_sqlite3VdbeGetOp(tls, v, addrOnce))).Fp3 = dest.FiSDParm2
				if dest.FiSDParm2 == 0 {
					(*TVdbeOp)(unsafe.Pointer(_sqlite3VdbeGetOp(tls, v, addrBloom))).Fp1 = int32(10)
				}
			}
			if rc != 0 {
				_sqlite3KeyInfoUnref(tls, pKeyInfo)
				return
			}
		}
	} else {
		if *(*uintptr)(unsafe.Pointer(pExpr + 32)) != 0 {
			pList = *(*uintptr)(unsafe.Pointer(pExpr + 32))
			*(*int8)(unsafe.Pointer(bp)) = _sqlite3ExprAffinity(tls, pLeft)
			if int32(*(*int8)(unsafe.Pointer(bp))) <= 64 {
				*(*int8)(unsafe.Pointer(bp)) = int8(SQLITE_AFF_BLOB)
			} else {
				if int32(*(*int8)(unsafe.Pointer(bp))) == 69 {
					*(*int8)(unsafe.Pointer(bp)) = int8(SQLITE_AFF_NUMERIC)
				}
			}
			*(*uintptr)(unsafe.Pointer(pKeyInfo + 32)) = _sqlite3ExprCollSeq(tls, pParse, (*TExpr)(unsafe.Pointer(pExpr)).FpLeft)
			r1 = _sqlite3GetTempReg(tls, pParse)
			r2 = _sqlite3GetTempReg(tls, pParse)
			i1 = (*TExprList)(unsafe.Pointer(pList)).FnExpr
			pItem = pList + 8
			for {
				if !(i1 > 0) {
					break
				}
				pE2 = (*TExprList_item)(unsafe.Pointer(pItem)).FpExpr
				if addrOnce != 0 && !(_sqlite3ExprIsConstant(tls, pParse, pE2) != 0) {
					_sqlite3VdbeChangeToNoop(tls, v, addrOnce-1)
					_sqlite3VdbeChangeToNoop(tls, v, addrOnce)
					*(*Tu32)(unsafe.Pointer(pExpr + 4)) &= uint32(4261412863)
					addrOnce = 0
				}
				_sqlite3ExprCode(tls, pParse, pE2, r1)
				_sqlite3VdbeAddOp4(tls, v, int32(OP_MakeRecord), r1, int32(1), r2, bp, int32(1))
				_sqlite3VdbeAddOp4Int(tls, v, int32(OP_IdxInsert), iTab, r2, r1, int32(1))
				goto _9
			_9:
				;
				i1 = i1 - 1
				pItem += 32
			}
			_sqlite3ReleaseTempReg(tls, pParse, r1)
			_sqlite3ReleaseTempReg(tls, pParse, r2)
		}
	}
	if pSig != 0 {
		(*TSubrtnSig)(unsafe.Pointer(pSig)).FbComplete = uint8(1)
	}
	if pKeyInfo != 0 {
		_sqlite3VdbeChangeP4(tls, v, addr, pKeyInfo, -int32(9))
	}
	if addrOnce != 0 {
		_sqlite3VdbeAddOp1(tls, v, int32(OP_NullRow), iTab)
		_sqlite3VdbeJumpHere(tls, v, addrOnce)
		_sqlite3VdbeAddOp3(tls, v, int32(OP_Return), (*(*struct {
			FiAddr     int32
			FregReturn int32
		})(unsafe.Pointer(pExpr + 64))).FregReturn, (*(*struct {
			FiAddr     int32
			FregReturn int32
		})(unsafe.Pointer(pExpr + 64))).FiAddr, int32(1))
		_sqlite3ClearTempRegCache(tls, pParse)
	}
}

func _sqlite3CodeSubselect(tls *libc.TLS, pParse uintptr, pExpr uintptr) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var addrOnce, nReg, rReg, v1 int32
	var db, pLeft, pLimit, pSel, v, v2 uintptr
	var dest TSelectDest
	addrOnce = 0
	rReg = 0
	v = (*TParse)(unsafe.Pointer(pParse)).FpVdbe
	if (*TParse)(unsafe.Pointer(pParse)).FnErr != 0 {
		return 0
	}
	pSel = *(*uintptr)(unsafe.Pointer(pExpr + 32))
	if (*TExpr)(unsafe.Pointer(pExpr)).Fflags&uint32(33554432) != 0 {
		_sqlite3VdbeExplain(tls, pParse, uint8(0), __ccgo_ts+8457, libc.VaList(bp+8, (*TSelect)(unsafe.Pointer(pSel)).FselId))
		_sqlite3VdbeAddOp2(tls, v, int32(OP_Gosub), (*(*struct {
			FiAddr     int32
			FregReturn int32
		})(unsafe.Pointer(pExpr + 64))).FregReturn, (*(*struct {
			FiAddr     int32
			FregReturn int32
		})(unsafe.Pointer(pExpr + 64))).FiAddr)
		return (*TExpr)(unsafe.Pointer(pExpr)).FiTable
	}
	*(*Tu32)(unsafe.Pointer(pExpr + 4)) |= uint32(33554432)
	v2 = pParse + 60
	*(*int32)(unsafe.Pointer(v2)) = *(*int32)(unsafe.Pointer(v2)) + 1
	v1 = *(*int32)(unsafe.Pointer(v2))
	(*(*struct {
		FiAddr     int32
		FregReturn int32
	})(unsafe.Pointer(pExpr + 64))).FregReturn = v1
	(*(*struct {
		FiAddr     int32
		FregReturn int32
	})(unsafe.Pointer(pExpr + 64))).FiAddr = _sqlite3VdbeAddOp2(tls, v, int32(OP_BeginSubrtn), 0, (*(*struct {
		FiAddr     int32
		FregReturn int32
	})(unsafe.Pointer(pExpr + 64))).FregReturn) + 1
	if !((*TExpr)(unsafe.Pointer(pExpr)).Fflags&uint32(64) != uint32(0)) {
		addrOnce = _sqlite3VdbeAddOp0(tls, v, int32(OP_Once))
	}
	if addrOnce != 0 {
		v2 = __ccgo_ts + 1732
	} else {
		v2 = __ccgo_ts + 8426
	}
	_sqlite3VdbeExplain(tls, pParse, uint8(1), __ccgo_ts+8475, libc.VaList(bp+8, v2, (*TSelect)(unsafe.Pointer(pSel)).FselId))
	if int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 139 {
		v1 = (*TExprList)(unsafe.Pointer((*TSelect)(unsafe.Pointer(pSel)).FpEList)).FnExpr
	} else {
		v1 = int32(1)
	}
	nReg = v1
	_sqlite3SelectDestInit(tls, unsafe.Pointer(&dest), 0, (*TParse)(unsafe.Pointer(pParse)).FnMem+1)
	*(*int32)(unsafe.Pointer(pParse + 60)) += nReg
	if int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 139 {
		dest.FeDest = uint8(SRT_Mem)
		if (*TSelect)(unsafe.Pointer(pSel)).FselFlags&1 != 0 && (*TSelect)(unsafe.Pointer(pSel)).FpLimit != 0 && (*TExpr)(unsafe.Pointer((*TSelect)(unsafe.Pointer(pSel)).FpLimit)).FpRight != 0 {
			dest.FiSdst = (*TParse)(unsafe.Pointer(pParse)).FnMem + 1
			*(*int32)(unsafe.Pointer(pParse + 60)) += nReg
		} else {
			dest.FiSdst = dest.FiSDParm
		}
		dest.FnSdst = nReg
		_sqlite3VdbeAddOp3(tls, v, int32(OP_Null), 0, dest.FiSDParm, (*TParse)(unsafe.Pointer(pParse)).FnMem)
	} else {
		dest.FeDest = uint8(SRT_Exists)
		_sqlite3VdbeAddOp2(tls, v, int32(OP_Integer), 0, dest.FiSDParm)
	}
	if (*TSelect)(unsafe.Pointer(pSel)).FpLimit != 0 {
		pLeft = (*TExpr)(unsafe.Pointer((*TSelect)(unsafe.Pointer(pSel)).FpLimit)).FpLeft
		if libc.BoolInt32((*TExpr)(unsafe.Pointer(pLeft)).Fflags&uint32(2048) != 0) == 0 || *(*int32)(unsafe.Pointer(&(*TExpr)(unsafe.Pointer(pLeft)).Fu)) != 1 && *(*int32)(unsafe.Pointer(&(*TExpr)(unsafe.Pointer(pLeft)).Fu)) != 0 {
			db = (*TParse)(unsafe.Pointer(pParse)).Fdb
			pLimit = _sqlite3ExprInt32(tls, db, 0)
			if pLimit != 0 {
				(*TExpr)(unsafe.Pointer(pLimit)).FaffExpr = int8(SQLITE_AFF_NUMERIC)
				pLimit = _sqlite3PExpr(tls, pParse, int32(TK_NE), _sqlite3ExprDup(tls, db, pLeft, 0), pLimit)
			}
			_sqlite3ExprDeferredDelete(tls, pParse, pLeft)
			(*TExpr)(unsafe.Pointer((*TSelect)(unsafe.Pointer(pSel)).FpLimit)).FpLeft = pLimit
		}
	} else {
		pLimit = _sqlite3ExprInt32(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, int32(1))
		(*TSelect)(unsafe.Pointer(pSel)).FpLimit = _sqlite3PExpr(tls, pParse, int32(TK_LIMIT), pLimit, uintptr(0))
	}
	(*TSelect)(unsafe.Pointer(pSel)).FiLimit = 0
	if _sqlite3Select(tls, pParse, pSel, unsafe.Pointer(&dest)) != 0 {
		(*TExpr)(unsafe.Pointer(pExpr)).Fop2 = (*TExpr)(unsafe.Pointer(pExpr)).Fop
		(*TExpr)(unsafe.Pointer(pExpr)).Fop = uint8(TK_ERROR)
		return 0
	}
	v1 = dest.FiSDParm
	rReg = v1
	(*TExpr)(unsafe.Pointer(pExpr)).FiTable = v1
	if addrOnce != 0 {
		_sqlite3VdbeJumpHere(tls, v, addrOnce)
	}
	if int32(dest.FeDest) == 8 && _sqlite3ExprCanReturnSubtype(tls, pParse, (*(*TExprList_item)(unsafe.Pointer((*TSelect)(unsafe.Pointer(pSel)).FpEList + 8))).FpExpr) != 0 {
		_sqlite3VdbeAddOp1(tls, v, int32(OP_ClrSubtype), rReg)
	}
	_sqlite3VdbeAddOp3(tls, v, int32(OP_Return), (*(*struct {
		FiAddr     int32
		FregReturn int32
	})(unsafe.Pointer(pExpr + 64))).FregReturn, (*(*struct {
		FiAddr     int32
		FregReturn int32
	})(unsafe.Pointer(pExpr + 64))).FiAddr, int32(1))
	_sqlite3ClearTempRegCache(tls, pParse)
	return rReg
}

func _sqlite3ComputeGeneratedColumns(tls *libc.TLS, pParse uintptr, iRegStore int32, pTab uintptr) {
	bp := tls.Alloc(64)
	defer tls.Free(64)
	var eProgress, i, ii, jj, x, v2 int32
	var pCol, pOp, pRedo, zP4, v4 uintptr
	var _ TWalker
	_sqlite3TableAffinity(tls, (*TParse)(unsafe.Pointer(pParse)).FpVdbe, pTab, iRegStore)
	if (*TTable)(unsafe.Pointer(pTab)).FtabFlags&64 != 0 {
		pOp = _sqlite3VdbeGetLastOp(tls, (*TParse)(unsafe.Pointer(pParse)).FpVdbe)
		if int32((*TVdbeOp)(unsafe.Pointer(pOp)).Fopcode) == 97 {
			zP4 = *(*uintptr)(unsafe.Pointer(pOp + 16))
			v2 = int32(0)
			jj = v2
			ii = v2
			for {
				if !(*(*int8)(unsafe.Pointer(zP4 + uintptr(jj))) != 0) {
					break
				}
				if int32((*(*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer(pTab)).FaCol + uintptr(ii)*16))).FcolFlags)&32 != 0 {
					goto _1
				}
				if int32((*(*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer(pTab)).FaCol + uintptr(ii)*16))).FcolFlags)&64 != 0 {
					*(*int8)(unsafe.Pointer(zP4 + uintptr(jj))) = int8(SQLITE_AFF_NONE)
				}
				jj = jj + 1
				goto _1
			_1:
				;
				ii = ii + 1
			}
		} else {
			if int32((*TVdbeOp)(unsafe.Pointer(pOp)).Fopcode) == 96 {
				(*TVdbeOp)(unsafe.Pointer(pOp)).Fp3 = int32(1)
			}
		}
	}
	i = 0
	for {
		if !(i < int32((*TTable)(unsafe.Pointer(pTab)).FnCol)) {
			break
		}
		if int32((*(*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer(pTab)).FaCol + uintptr(i)*16))).FcolFlags)&96 != 0 {
			v4 = (*TTable)(unsafe.Pointer(pTab)).FaCol + uintptr(i)*16 + 14
			*(*Tu16)(unsafe.Pointer(v4)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v4))) | int32(128))
		}
		goto _3
	_3:
		;
		i = i + 1
	}
	*(*uintptr)(unsafe.Add(unsafe.Pointer(&(*(*TWalker)(unsafe.Pointer(bp))).Fu), 0)) = pTab
	(*(*TWalker)(unsafe.Pointer(bp))).FxExprCallback = __ccgo_fp(_exprColumnFlagUnion)
	(*(*TWalker)(unsafe.Pointer(bp))).FxSelectCallback = uintptr(0)
	(*(*TWalker)(unsafe.Pointer(bp))).FxSelectCallback2 = uintptr(0)
	(*TParse)(unsafe.Pointer(pParse)).FiSelfTab = -iRegStore
	for cond := true; cond; cond = pRedo != 0 && eProgress != 0 {
		eProgress = 0
		pRedo = uintptr(0)
		i = 0
		for {
			if !(i < int32((*TTable)(unsafe.Pointer(pTab)).FnCol)) {
				break
			}
			pCol = (*TTable)(unsafe.Pointer(pTab)).FaCol + uintptr(i)*16
			if int32((*TColumn)(unsafe.Pointer(pCol)).FcolFlags)&128 != 0 {
				v4 = pCol + 14
				*(*Tu16)(unsafe.Pointer(v4)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v4))) | int32(256))
				(*(*TWalker)(unsafe.Pointer(bp))).FeCode = uint16(0)
				_sqlite3WalkExpr(tls, bp, _sqlite3ColumnExpr(tls, pTab, pCol))
				v4 = pCol + 14
				*(*Tu16)(unsafe.Pointer(v4)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v4))) & int32(-257))
				if int32((*(*TWalker)(unsafe.Pointer(bp))).FeCode)&128 != 0 {
					pRedo = pCol
					goto _5
				}
				eProgress = int32(1)
				x = int32(_sqlite3TableColumnToStorage(tls, pTab, int16(i))) + iRegStore
				_sqlite3ExprCodeGeneratedColumn(tls, pParse, pTab, pCol, x)
				v4 = pCol + 14
				*(*Tu16)(unsafe.Pointer(v4)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v4))) & int32(-129))
			}
			goto _5
		_5:
			;
			i = i + 1
		}
	}
	if pRedo != 0 {
		_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+8526, libc.VaList(bp+56, (*TColumn)(unsafe.Pointer(pRedo)).FzCnName))
	}
	(*TParse)(unsafe.Pointer(pParse)).FiSelfTab = 0
}

func _sqlite3DecOrHexToI64(tls *libc.TLS, z uintptr, pOut uintptr) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var i, k, n int32
	var _ Tu64
	if int32(*(*int8)(unsafe.Pointer(z))) == 48 && (int32(*(*int8)(unsafe.Pointer(z + 1))) == 120 || int32(*(*int8)(unsafe.Pointer(z + 1))) == 88) {
		*(*Tu64)(unsafe.Pointer(bp)) = uint64(0)
		i = int32(2)
		for {
			if !(int32(*(*int8)(unsafe.Pointer(z + uintptr(i)))) == 48) {
				break
			}
			goto _1
		_1:
			;
			i = i + 1
		}
		k = i
		for {
			if !(int32(_sqlite3CtypeMap[uint8(*(*int8)(unsafe.Pointer(z + uintptr(k))))])&8 != 0) {
				break
			}
			*(*Tu64)(unsafe.Pointer(bp)) = *(*Tu64)(unsafe.Pointer(bp))*16 + uint64(_sqlite3HexToInt(tls, int32(*(*int8)(unsafe.Pointer(z + uintptr(k))))))
			goto _2
		_2:
			;
			k = k + 1
		}
		libc.Xmemcpy(tls, pOut, bp, uint64(8))
		if k-i > 16 {
			return int32(2)
		}
		if int32(*(*int8)(unsafe.Pointer(z + uintptr(k)))) != 0 {
			return int32(1)
		}
		return 0
	} else {
		n = int32(uint64(1073741823) & libc.Xstrspn(tls, z, __ccgo_ts+1858))
		if *(*int8)(unsafe.Pointer(z + uintptr(n))) != 0 {
			n = n + 1
		}
		return _sqlite3Atoi64(tls, z, unsafe.Pointer(pOut), n, uint8(SQLITE_UTF8))
	}
	return r
}

func _sqlite3EndTable(tls *libc.TLS, pParse uintptr, pCons uintptr, pEnd uintptr, tabOpts Tu32, pSelect uintptr) {
	bp := tls.Alloc(64)
	defer tls.Free(64)
	var addrInsLoop, addrTop, iCsr, iDb, ii, ii1, n, nNG, regRec, regRowid, regYield, v4 int32
	var colFlags Tu32
	var db, p, pCol, pDb, pEnd2, pIdx, pOld, pSchema, pSelTab, pX, v, zStmt, zType, zType2, v5 uintptr
	var dest TSelectDest
	var v12 Ti16
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	if pEnd == 0 && pSelect == 0 {
		return
	}
	p = (*TParse)(unsafe.Pointer(pParse)).FpNewTable
	if p == 0 {
		return
	}
	if pSelect == 0 && _sqlite3ShadowTableName(tls, db, (*TTable)(unsafe.Pointer(p)).FzName) != 0 {
		*(*Tu32)(unsafe.Pointer(p + 48)) |= uint32(TF_Shadow)
	}
	if (*Tsqlite3)(unsafe.Pointer(db)).Finit1.Fbusy != 0 {
		if pSelect != 0 || !(int32((*TTable)(unsafe.Pointer(p)).FeTabType) == int32(0)) && (*Tsqlite3)(unsafe.Pointer(db)).Finit1.FnewTnum != 0 {
			_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+1732, 0)
			return
		}
		(*TTable)(unsafe.Pointer(p)).Ftnum = (*Tsqlite3)(unsafe.Pointer(db)).Finit1.FnewTnum
		if (*TTable)(unsafe.Pointer(p)).Ftnum == 1 {
			*(*Tu32)(unsafe.Pointer(p + 48)) |= uint32(TF_Readonly)
		}
	}
	if tabOpts&65536 != 0 {
		*(*Tu32)(unsafe.Pointer(p + 48)) |= uint32(TF_Strict)
		ii = 0
		for {
			if !(ii < int32((*TTable)(unsafe.Pointer(p)).FnCol)) {
				break
			}
			pCol = (*TTable)(unsafe.Pointer(p)).FaCol + uintptr(ii)*16
			if int32(uint32(*(*uint8)(unsafe.Pointer(pCol + 8))&0xf0>>4)) == COLTYPE_CUSTOM {
				if int32((*TColumn)(unsafe.Pointer(pCol)).FcolFlags)&4 != 0 {
					_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+14509, libc.VaList(bp+8, (*TTable)(unsafe.Pointer(p)).FzName, (*TColumn)(unsafe.Pointer(pCol)).FzCnName, _sqlite3ColumnType(tls, pCol, __ccgo_ts+1732)))
				} else {
					_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+14542, libc.VaList(bp+8, (*TTable)(unsafe.Pointer(p)).FzName, (*TColumn)(unsafe.Pointer(pCol)).FzCnName))
				}
				return
			} else {
				if int32(uint32(*(*uint8)(unsafe.Pointer(pCol + 8))&0xf0>>4)) == 1 {
					(*TColumn)(unsafe.Pointer(pCol)).Faffinity = int8(SQLITE_AFF_BLOB)
				}
			}
			if int32((*TColumn)(unsafe.Pointer(pCol)).FcolFlags)&1 != 0 && int32((*TTable)(unsafe.Pointer(p)).FiPKey) != ii && int32(uint32(*(*uint8)(unsafe.Pointer(pCol + 8))&0xf>>0)) == OE_None {
				libc.SetBitFieldPtr8Uint32(pCol+8, uint32(2), 0, 0xf)
				*(*Tu32)(unsafe.Pointer(p + 48)) |= uint32(TF_HasNotNull)
			}
			goto _1
		_1:
			;
			ii = ii + 1
		}
	}
	if tabOpts&128 != 0 {
		if (*TTable)(unsafe.Pointer(p)).FtabFlags&8 != 0 {
			_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+14569, 0)
			return
		}
		if (*TTable)(unsafe.Pointer(p)).FtabFlags&4 == 0 {
			_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+14619, libc.VaList(bp+8, (*TTable)(unsafe.Pointer(p)).FzName))
			return
		}
		*(*Tu32)(unsafe.Pointer(p + 48)) |= uint32(640)
		_convertToWithoutRowidTable(tls, pParse, p)
	}
	iDb = _sqlite3SchemaToIndex(tls, db, (*TTable)(unsafe.Pointer(p)).FpSchema)
	if (*TTable)(unsafe.Pointer(p)).FpCheck != 0 {
		_sqlite3ResolveSelfReference(tls, pParse, p, int32(NC_IsCheck), uintptr(0), (*TTable)(unsafe.Pointer(p)).FpCheck)
		if (*TParse)(unsafe.Pointer(pParse)).FnErr != 0 {
			_sqlite3ExprListDelete(tls, unsafe.Pointer(db), (*TTable)(unsafe.Pointer(p)).FpCheck)
			(*TTable)(unsafe.Pointer(p)).FpCheck = uintptr(0)
		} else {
		}
	}
	if (*TTable)(unsafe.Pointer(p)).FtabFlags&96 != 0 {
		nNG = 0
		ii1 = 0
		for {
			if !(ii1 < int32((*TTable)(unsafe.Pointer(p)).FnCol)) {
				break
			}
			colFlags = uint32((*(*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer(p)).FaCol + uintptr(ii1)*16))).FcolFlags)
			if colFlags&96 != 0 {
				pX = _sqlite3ColumnExpr(tls, p, (*TTable)(unsafe.Pointer(p)).FaCol+uintptr(ii1)*16)
				if _sqlite3ResolveSelfReference(tls, pParse, p, int32(NC_GenCol), pX, uintptr(0)) != 0 {
					_sqlite3ColumnSetExpr(tls, pParse, p, (*TTable)(unsafe.Pointer(p)).FaCol+uintptr(ii1)*16, _sqlite3ExprAlloc(tls, db, int32(TK_NULL), nil, 0))
				}
			} else {
				nNG = nNG + 1
			}
			goto _2
		_2:
			;
			ii1 = ii1 + 1
		}
		if nNG == 0 {
			_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+14651, 0)
			return
		}
	}
	_estimateTableWidth(tls, p)
	pIdx = (*TTable)(unsafe.Pointer(p)).FpIndex
	for {
		if !(pIdx != 0) {
			break
		}
		_estimateIndexWidth(tls, pIdx)
		goto _3
	_3:
		;
		pIdx = (*TIndex)(unsafe.Pointer(pIdx)).FpNext
	}
	if !((*Tsqlite3)(unsafe.Pointer(db)).Finit1.Fbusy != 0) {
		v = _sqlite3GetVdbe(tls, pParse)
		if v == 0 {
			return
		}
		_sqlite3VdbeAddOp1(tls, v, int32(OP_Close), 0)
		if int32((*TTable)(unsafe.Pointer(p)).FeTabType) == TABTYP_NORM {
			zType = __ccgo_ts + 9451
			zType2 = __ccgo_ts + 14695
		} else {
			zType = __ccgo_ts + 11219
			zType2 = __ccgo_ts + 14701
		}
		if pSelect != 0 {
			if int32((*TParse)(unsafe.Pointer(pParse)).FeParseMode) != PARSE_MODE_NORMAL {
				(*TParse)(unsafe.Pointer(pParse)).Frc = int32(SQLITE_ERROR)
				(*TParse)(unsafe.Pointer(pParse)).FnErr = (*TParse)(unsafe.Pointer(pParse)).FnErr + 1
				return
			}
			v5 = pParse + 56
			v4 = *(*int32)(unsafe.Pointer(v5))
			*(*int32)(unsafe.Pointer(v5)) = *(*int32)(unsafe.Pointer(v5)) + 1
			iCsr = v4
			v5 = pParse + 60
			*(*int32)(unsafe.Pointer(v5)) = *(*int32)(unsafe.Pointer(v5)) + 1
			v4 = *(*int32)(unsafe.Pointer(v5))
			regYield = v4
			v5 = pParse + 60
			*(*int32)(unsafe.Pointer(v5)) = *(*int32)(unsafe.Pointer(v5)) + 1
			v4 = *(*int32)(unsafe.Pointer(v5))
			regRec = v4
			v5 = pParse + 60
			*(*int32)(unsafe.Pointer(v5)) = *(*int32)(unsafe.Pointer(v5)) + 1
			v4 = *(*int32)(unsafe.Pointer(v5))
			regRowid = v4
			_sqlite3MayAbort(tls, pParse)
			_sqlite3VdbeAddOp3(tls, v, int32(OP_OpenWrite), iCsr, (*(*struct {
				FaddrCrTab      int32
				FregRowid       int32
				FregRoot        int32
				FconstraintName TToken
			})(unsafe.Pointer(pParse + 240))).FregRoot, iDb)
			_sqlite3VdbeChangeP5(tls, v, uint16(OPFLAG_P2ISREG))
			addrTop = _sqlite3VdbeCurrentAddr(tls, v) + 1
			_sqlite3VdbeAddOp3(tls, v, int32(OP_InitCoroutine), regYield, 0, addrTop)
			if (*TParse)(unsafe.Pointer(pParse)).FnErr != 0 {
				return
			}
			pSelTab = _sqlite3ResultSetOfSelect(tls, pParse, pSelect, int8(SQLITE_AFF_BLOB))
			if pSelTab == 0 {
				return
			}
			v12 = (*TTable)(unsafe.Pointer(pSelTab)).FnCol
			(*TTable)(unsafe.Pointer(p)).FnNVCol = v12
			(*TTable)(unsafe.Pointer(p)).FnCol = v12
			(*TTable)(unsafe.Pointer(p)).FaCol = (*TTable)(unsafe.Pointer(pSelTab)).FaCol
			(*TTable)(unsafe.Pointer(pSelTab)).FnCol = 0
			(*TTable)(unsafe.Pointer(pSelTab)).FaCol = uintptr(0)
			_sqlite3DeleteTable(tls, unsafe.Pointer(db), pSelTab)
			_sqlite3SelectDestInit(tls, unsafe.Pointer(&dest), int32(SRT_Coroutine), regYield)
			_sqlite3Select(tls, pParse, pSelect, unsafe.Pointer(&dest))
			if (*TParse)(unsafe.Pointer(pParse)).FnErr != 0 {
				return
			}
			_sqlite3VdbeEndCoroutine(tls, v, regYield)
			_sqlite3VdbeJumpHere(tls, v, addrTop-1)
			addrInsLoop = _sqlite3VdbeAddOp1(tls, v, int32(OP_Yield), dest.FiSDParm)
			_sqlite3VdbeAddOp3(tls, v, int32(OP_MakeRecord), dest.FiSdst, dest.FnSdst, regRec)
			_sqlite3TableAffinity(tls, v, p, 0)
			_sqlite3VdbeAddOp2(tls, v, int32(OP_NewRowid), iCsr, regRowid)
			_sqlite3VdbeAddOp3(tls, v, int32(OP_Insert), iCsr, regRec, regRowid)
			_sqlite3VdbeGoto(tls, v, addrInsLoop)
			_sqlite3VdbeJumpHere(tls, v, addrInsLoop)
			_sqlite3VdbeAddOp1(tls, v, int32(OP_Close), iCsr)
		}
		if pSelect != 0 {
			zStmt = _createTableStmt(tls, db, p)
		} else {
			if tabOpts != 0 {
				v5 = pParse + 288
			} else {
				v5 = pEnd
			}
			pEnd2 = v5
			n = int32(int64((*TToken)(unsafe.Pointer(pEnd2)).Fz) - int64((*TParse)(unsafe.Pointer(pParse)).FsNameToken.Fz))
			if int32(*(*int8)(unsafe.Pointer((*TToken)(unsafe.Pointer(pEnd2)).Fz))) != 59 {
				n = int32(uint32(n) + (*TToken)(unsafe.Pointer(pEnd2)).Fn)
			}
			zStmt = _sqlite3MPrintf(tls, db, __ccgo_ts+14706, libc.VaList(bp+8, zType2, n, (*TParse)(unsafe.Pointer(pParse)).FsNameToken.Fz))
		}
		_sqlite3NestedParse(tls, pParse, __ccgo_ts+14721, libc.VaList(bp+8, (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb)*32))).FzDbSName, zType, (*TTable)(unsafe.Pointer(p)).FzName, (*TTable)(unsafe.Pointer(p)).FzName, (*(*struct {
			FaddrCrTab      int32
			FregRowid       int32
			FregRoot        int32
			FconstraintName TToken
		})(unsafe.Pointer(pParse + 240))).FregRoot, zStmt, (*(*struct {
			FaddrCrTab      int32
			FregRowid       int32
			FregRoot        int32
			FconstraintName TToken
		})(unsafe.Pointer(pParse + 240))).FregRowid))
		_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), zStmt)
		_sqlite3ChangeCookie(tls, pParse, iDb)
		if (*TTable)(unsafe.Pointer(p)).FtabFlags&8 != 0 && !(int32((*TParse)(unsafe.Pointer(pParse)).FeParseMode) != int32(0)) {
			pDb = (*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb)*32
			if (*TSchema)(unsafe.Pointer((*TDb)(unsafe.Pointer(pDb)).FpSchema)).FpSeqTab == 0 {
				_sqlite3NestedParse(tls, pParse, __ccgo_ts+14819, libc.VaList(bp+8, (*TDb)(unsafe.Pointer(pDb)).FzDbSName))
			}
		}
		_sqlite3VdbeAddParseSchemaOp(tls, v, iDb, _sqlite3MPrintf(tls, db, __ccgo_ts+14861, libc.VaList(bp+8, (*TTable)(unsafe.Pointer(p)).FzName)), uint16(0))
		if (*TTable)(unsafe.Pointer(p)).FtabFlags&96 != 0 {
			_sqlite3VdbeAddOp4(tls, v, int32(OP_SqlExec), int32(0x0001), 0, 0, _sqlite3MPrintf(tls, db, __ccgo_ts+14895, libc.VaList(bp+8, (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb)*32))).FzDbSName, (*TTable)(unsafe.Pointer(p)).FzName)), -int32(7))
		}
	}
	if (*Tsqlite3)(unsafe.Pointer(db)).Finit1.Fbusy != 0 {
		pSchema = (*TTable)(unsafe.Pointer(p)).FpSchema
		pOld = _sqlite3HashInsert(tls, pSchema+8, (*TTable)(unsafe.Pointer(p)).FzName, p)
		if pOld != 0 {
			_sqlite3OomFault(tls, db)
			return
		}
		(*TParse)(unsafe.Pointer(pParse)).FpNewTable = uintptr(0)
		*(*Tu32)(unsafe.Pointer(db + 44)) |= uint32(DBFLAG_SchemaChange)
		if libc.Xstrcmp(tls, (*TTable)(unsafe.Pointer(p)).FzName, __ccgo_ts+9973) == 0 {
			(*TSchema)(unsafe.Pointer((*TTable)(unsafe.Pointer(p)).FpSchema)).FpSeqTab = p
		}
	}
	if !(pSelect != 0) && int32((*TTable)(unsafe.Pointer(p)).FeTabType) == TABTYP_NORM {
		if (*TToken)(unsafe.Pointer(pCons)).Fz == 0 {
			pCons = pEnd
		}
		(*(*struct {
			FaddColOffset int32
			FpFKey        uintptr
			FpDfltList    uintptr
		})(unsafe.Pointer(p + 64))).FaddColOffset = int32(13) + int32(int64((*TToken)(unsafe.Pointer(pCons)).Fz)-int64((*TParse)(unsafe.Pointer(pParse)).FsNameToken.Fz))
	}
}

func _yy_reduce(tls *libc.TLS, yypParser uintptr, yyruleno uint32, yyLookahead int32, yyLookaheadToken TToken, pParse uintptr) (r uint16) {
	var bp uintptr
	switch yyruleno {
	case uint32(23), uint32(24), uint32(185), uint32(186):
		bp = tls.Alloc(48)
		defer tls.Free(48)
	}
	var all, as, x, v357 TToken
	var bNot, bNot1, i, nExpr, yygoto, yysize, v353 int32
	var dest TSelectDest
	var n Tu32
	var op Tu8
	var p, p1, p2, p3, p4, p5, pB, pDot, pFrom, pFromClause, pLeft, pLhs, pList, pList1, pList2, pList3, pList4, pNew, pOld, pRHS, pRhs, pRight, pSelect, pSelectRHS, pSrc, pSubquery, pSubquery1, temp1, temp11, temp2, temp21, temp3, temp4, yymsp, v352 uintptr
	var yyact uint16
	var yylhsminor TYYMINORTYPE
	var _ int32
	var _ TToken
	_ = yyLookahead
	yymsp = (*TyyParser)(unsafe.Pointer(yypParser)).Fyytos
	switch yyruleno {
	case uint32(0):
		goto _1
	case uint32(1):
		goto _2
	case uint32(2):
		goto _3
	case uint32(3):
		goto _4
	case uint32(4):
		goto _5
	case uint32(6):
		goto _6
	case uint32(5):
		goto _7
	case uint32(7):
		goto _8
	case uint32(328):
		goto _9
	case uint32(9):
		goto _10
	case uint32(8):
		goto _11
	case uint32(10):
		goto _12
	case uint32(11):
		goto _13
	case uint32(12):
		goto _14
	case uint32(13):
		goto _15
	case uint32(14):
		goto _16
	case uint32(18):
		goto _17
	case uint32(15):
		goto _18
	case uint32(47):
		goto _19
	case uint32(62):
		goto _20
	case uint32(72):
		goto _21
	case uint32(81):
		goto _22
	case uint32(100):
		goto _23
	case uint32(246):
		goto _24
	case uint32(16):
		goto _25
	case uint32(17):
		goto _26
	case uint32(19):
		goto _27
	case uint32(20):
		goto _28
	case uint32(21):
		goto _29
	case uint32(22):
		goto _30
	case uint32(23):
		goto _31
	case uint32(24):
		goto _32
	case uint32(25):
		goto _33
	case uint32(65):
		goto _34
	case uint32(26):
		goto _35
	case uint32(106):
		goto _36
	case uint32(27):
		goto _37
	case uint32(28):
		goto _38
	case uint32(29):
		goto _39
	case uint32(30):
		goto _40
	case uint32(31):
		goto _41
	case uint32(67):
		goto _42
	case uint32(32):
		goto _43
	case uint32(33):
		goto _44
	case uint32(34):
		goto _45
	case uint32(35):
		goto _46
	case uint32(36):
		goto _47
	case uint32(37):
		goto _48
	case uint32(38):
		goto _49
	case uint32(39):
		goto _50
	case uint32(40):
		goto _51
	case uint32(41):
		goto _52
	case uint32(42):
		goto _53
	case uint32(43):
		goto _54
	case uint32(44):
		goto _55
	case uint32(45):
		goto _56
	case uint32(46):
		goto _57
	case uint32(48):
		goto _58
	case uint32(49):
		goto _59
	case uint32(50):
		goto _60
	case uint32(51):
		goto _61
	case uint32(52):
		goto _62
	case uint32(53):
		goto _63
	case uint32(54):
		goto _64
	case uint32(55):
		goto _65
	case uint32(56):
		goto _66
	case uint32(57):
		goto _67
	case uint32(58):
		goto _68
	case uint32(59):
		goto _69
	case uint32(60):
		goto _70
	case uint32(76):
		goto _71
	case uint32(61):
		goto _72
	case uint32(173):
		goto _73
	case uint32(80):
		goto _74
	case uint32(63):
		goto _75
	case uint32(219):
		goto _76
	case uint32(222):
		goto _77
	case uint32(247):
		goto _78
	case uint32(64):
		goto _79
	case uint32(66):
		goto _80
	case uint32(68):
		goto _81
	case uint32(69):
		goto _82
	case uint32(70):
		goto _83
	case uint32(71):
		goto _84
	case uint32(75):
		goto _85
	case uint32(73):
		goto _86
	case uint32(74):
		goto _87
	case uint32(77):
		goto _88
	case uint32(174):
		goto _89
	case uint32(78):
		goto _90
	case uint32(79):
		goto _91
	case uint32(82):
		goto _92
	case uint32(83):
		goto _93
	case uint32(84):
		goto _94
	case uint32(85):
		goto _95
	case uint32(86):
		goto _96
	case uint32(87):
		goto _97
	case uint32(88):
		goto _98
	case uint32(91):
		goto _99
	case uint32(89):
		goto _100
	case uint32(90):
		goto _101
	case uint32(92):
		goto _102
	case uint32(93):
		goto _103
	case uint32(94):
		goto _104
	case uint32(95):
		goto _105
	case uint32(97):
		goto _106
	case uint32(96):
		goto _107
	case uint32(98):
		goto _108
	case uint32(99):
		goto _109
	case uint32(134):
		goto _110
	case uint32(101):
		goto _111
	case uint32(144):
		goto _112
	case uint32(234):
		goto _113
	case uint32(237):
		goto _114
	case uint32(242):
		goto _115
	case uint32(102):
		goto _116
	case uint32(103):
		goto _117
	case uint32(104):
		goto _118
	case uint32(117):
		goto _119
	case uint32(105):
		goto _120
	case uint32(258):
		goto _121
	case uint32(259):
		goto _122
	case uint32(110):
		goto _123
	case uint32(107):
		goto _124
	case uint32(108):
		goto _125
	case uint32(109):
		goto _126
	case uint32(111):
		goto _127
	case uint32(112):
		goto _128
	case uint32(113):
		goto _129
	case uint32(114):
		goto _130
	case uint32(115):
		goto _131
	case uint32(131):
		goto _132
	case uint32(116):
		goto _133
	case uint32(120):
		goto _134
	case uint32(118):
		goto _135
	case uint32(121):
		goto _136
	case uint32(119):
		goto _137
	case uint32(122):
		goto _138
	case uint32(123):
		goto _139
	case uint32(124):
		goto _140
	case uint32(125):
		goto _141
	case uint32(126):
		goto _142
	case uint32(127):
		goto _143
	case uint32(128):
		goto _144
	case uint32(129):
		goto _145
	case uint32(130):
		goto _146
	case uint32(132):
		goto _147
	case uint32(133):
		goto _148
	case uint32(145):
		goto _149
	case uint32(135):
		goto _150
	case uint32(136):
		goto _151
	case uint32(137):
		goto _152
	case uint32(138):
		goto _153
	case uint32(139):
		goto _154
	case uint32(143):
		goto _155
	case uint32(140):
		goto _156
	case uint32(141):
		goto _157
	case uint32(142):
		goto _158
	case uint32(148):
		goto _159
	case uint32(146):
		goto _160
	case uint32(153):
		goto _161
	case uint32(155):
		goto _162
	case uint32(232):
		goto _163
	case uint32(233):
		goto _164
	case uint32(252):
		goto _165
	case uint32(154):
		goto _166
	case uint32(147):
		goto _167
	case uint32(156):
		goto _168
	case uint32(231):
		goto _169
	case uint32(251):
		goto _170
	case uint32(149):
		goto _171
	case uint32(150):
		goto _172
	case uint32(151):
		goto _173
	case uint32(152):
		goto _174
	case uint32(157):
		goto _175
	case uint32(158):
		goto _176
	case uint32(159):
		goto _177
	case uint32(160):
		goto _178
	case uint32(161):
		goto _179
	case uint32(162):
		goto _180
	case uint32(163):
		goto _181
	case uint32(164):
		goto _182
	case uint32(165):
		goto _183
	case uint32(166):
		goto _184
	case uint32(167):
		goto _185
	case uint32(168):
		goto _186
	case uint32(169):
		goto _187
	case uint32(170):
		goto _188
	case uint32(171):
		goto _189
	case uint32(172):
		goto _190
	case uint32(175):
		goto _191
	case uint32(176):
		goto _192
	case uint32(177):
		goto _193
	case uint32(178):
		goto _194
	case uint32(179):
		goto _195
	case uint32(180):
		goto _196
	case uint32(181):
		goto _197
	case uint32(182):
		goto _198
	case uint32(184):
		goto _199
	case uint32(183):
		goto _200
	case uint32(185):
		goto _201
	case uint32(186):
		goto _202
	case uint32(187):
		goto _203
	case uint32(188):
		goto _204
	case uint32(189):
		goto _205
	case uint32(190):
		goto _206
	case uint32(191):
		goto _207
	case uint32(192):
		goto _208
	case uint32(193):
		goto _209
	case uint32(194):
		goto _210
	case uint32(195):
		goto _211
	case uint32(196):
		goto _212
	case uint32(197):
		goto _213
	case uint32(199):
		goto _214
	case uint32(198):
		goto _215
	case uint32(200):
		goto _216
	case uint32(201):
		goto _217
	case uint32(202):
		goto _218
	case uint32(203):
		goto _219
	case uint32(204):
		goto _220
	case uint32(205):
		goto _221
	case uint32(206):
		goto _222
	case uint32(207):
		goto _223
	case uint32(208):
		goto _224
	case uint32(209):
		goto _225
	case uint32(210):
		goto _226
	case uint32(211):
		goto _227
	case uint32(212):
		goto _228
	case uint32(213):
		goto _229
	case uint32(215):
		goto _230
	case uint32(214):
		goto _231
	case uint32(216):
		goto _232
	case uint32(217):
		goto _233
	case uint32(221):
		goto _234
	case uint32(218):
		goto _235
	case uint32(220):
		goto _236
	case uint32(223):
		goto _237
	case uint32(224):
		goto _238
	case uint32(225):
		goto _239
	case uint32(226):
		goto _240
	case uint32(227):
		goto _241
	case uint32(228):
		goto _242
	case uint32(229):
		goto _243
	case uint32(230):
		goto _244
	case uint32(235):
		goto _245
	case uint32(236):
		goto _246
	case uint32(243):
		goto _247
	case uint32(238):
		goto _248
	case uint32(239):
		goto _249
	case uint32(281):
		goto _250
	case uint32(240):
		goto _251
	case uint32(241):
		goto _252
	case uint32(244):
		goto _253
	case uint32(245):
		goto _254
	case uint32(248):
		goto _255
	case uint32(249):
		goto _256
	case uint32(250):
		goto _257
	case uint32(253):
		goto _258
	case uint32(254):
		goto _259
	case uint32(255):
		goto _260
	case uint32(256):
		goto _261
	case uint32(257):
		goto _262
	case uint32(260):
		goto _263
	case uint32(261):
		goto _264
	case uint32(262):
		goto _265
	case uint32(263):
		goto _266
	case uint32(264):
		goto _267
	case uint32(266):
		goto _268
	case uint32(265):
		goto _269
	case uint32(267):
		goto _270
	case uint32(286):
		goto _271
	case uint32(268):
		goto _272
	case uint32(287):
		goto _273
	case uint32(269):
		goto _274
	case uint32(270):
		goto _275
	case uint32(271):
		goto _276
	case uint32(272):
		goto _277
	case uint32(273):
		goto _278
	case uint32(274):
		goto _279
	case uint32(275):
		goto _280
	case uint32(276):
		goto _281
	case uint32(277):
		goto _282
	case uint32(278):
		goto _283
	case uint32(279):
		goto _284
	case uint32(280):
		goto _285
	case uint32(282):
		goto _286
	case uint32(283):
		goto _287
	case uint32(284):
		goto _288
	case uint32(285):
		goto _289
	case uint32(288):
		goto _290
	case uint32(289):
		goto _291
	case uint32(290):
		goto _292
	case uint32(291):
		goto _293
	case uint32(292):
		goto _294
	case uint32(293):
		goto _295
	case uint32(294):
		goto _296
	case uint32(295):
		goto _297
	case uint32(296):
		goto _298
	case uint32(297):
		goto _299
	case uint32(298):
		goto _300
	case uint32(299):
		goto _301
	case uint32(300):
		goto _302
	case uint32(301):
		goto _303
	case uint32(302):
		goto _304
	case uint32(303):
		goto _305
	case uint32(304):
		goto _306
	case uint32(305):
		goto _307
	case uint32(307):
		goto _308
	case uint32(306):
		goto _309
	case uint32(308):
		goto _310
	case uint32(310):
		goto _311
	case uint32(309):
		goto _312
	case uint32(311):
		goto _313
	case uint32(312):
		goto _314
	case uint32(313):
		goto _315
	case uint32(314):
		goto _316
	case uint32(315):
		goto _317
	case uint32(316):
		goto _318
	case uint32(317):
		goto _319
	case uint32(318):
		goto _320
	case uint32(319):
		goto _321
	case uint32(320):
		goto _322
	case uint32(321):
		goto _323
	case uint32(322):
		goto _324
	case uint32(323):
		goto _325
	case uint32(324):
		goto _326
	case uint32(325):
		goto _327
	case uint32(326):
		goto _328
	case uint32(327):
		goto _329
	case uint32(331):
		goto _330
	case uint32(329):
		goto _331
	case uint32(332):
		goto _332
	case uint32(330):
		goto _333
	case uint32(334):
		goto _334
	case uint32(333):
		goto _335
	case uint32(335):
		goto _336
	case uint32(336):
		goto _337
	case uint32(338):
		goto _338
	case uint32(337):
		goto _339
	case uint32(339):
		goto _340
	case uint32(340):
		goto _341
	case uint32(341):
		goto _342
	case uint32(342):
		goto _343
	case uint32(343):
		goto _344
	case uint32(344):
		goto _345
	case uint32(345):
		goto _346
	case uint32(346):
		goto _347
	case uint32(347):
		goto _348
	default:
		goto _349
	}
	goto _350
_1:
	;
	if (*TParse)(unsafe.Pointer(pParse)).FpReprepare == 0 {
		(*TParse)(unsafe.Pointer(pParse)).Fexplain = uint8(1)
	}
	goto _350
_2:
	;
	if (*TParse)(unsafe.Pointer(pParse)).FpReprepare == 0 {
		(*TParse)(unsafe.Pointer(pParse)).Fexplain = uint8(2)
	}
	goto _350
_3:
	;
	_sqlite3FinishCoding(tls, pParse)
	goto _350
_4:
	;
	_sqlite3BeginTransaction(tls, pParse, *(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)))
	goto _350
_5:
	;
	*(*int32)(unsafe.Pointer(yymsp + 1*24 + 8)) = int32(TK_DEFERRED)
	goto _350
_7:
	;
_6:
	;
_8:
	;
_9:
	;
	*(*int32)(unsafe.Pointer(yymsp + 8)) = int32((*(*TyyStackEntry)(unsafe.Pointer(yymsp))).Fmajor)
	goto _350
_11:
	;
_10:
	;
	_sqlite3EndTransaction(tls, pParse, int32((*(*TyyStackEntry)(unsafe.Pointer(yymsp + uintptr(18446744073709551592)))).Fmajor))
	goto _350
_12:
	;
	_sqlite3Savepoint(tls, pParse, SAVEPOINT_BEGIN, yymsp+8)
	goto _350
_13:
	;
	_sqlite3Savepoint(tls, pParse, int32(SAVEPOINT_RELEASE), yymsp+8)
	goto _350
_14:
	;
	_sqlite3Savepoint(tls, pParse, int32(SAVEPOINT_ROLLBACK), yymsp+8)
	goto _350
_15:
	;
	_sqlite3StartTable(tls, pParse, yymsp+uintptr(18446744073709551592)+8, yymsp+8, *(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)), 0, 0, *(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)))
	goto _350
_16:
	;
	_disableLookaside(tls, pParse)
	goto _350
_18:
	;
_17:
	;
_19:
	;
_20:
	;
_21:
	;
_22:
	;
_23:
	;
_24:
	;
	*(*int32)(unsafe.Pointer(yymsp + 1*24 + 8)) = 0
	goto _350
_25:
	;
	*(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)) = int32(1)
	goto _350
_26:
	;
	*(*int32)(unsafe.Pointer(yymsp + 8)) = libc.BoolInt32(int32((*Tsqlite3)(unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb)).Finit1.Fbusy) == 0)
	goto _350
_27:
	;
	_sqlite3EndTable(tls, pParse, yymsp+uintptr(18446744073709551568)+8, yymsp+uintptr(18446744073709551592)+8, *(*Tu32)(unsafe.Pointer(yymsp + 8)), uintptr(0))
	goto _350
_28:
	;
	_sqlite3EndTable(tls, pParse, uintptr(0), uintptr(0), uint32(0), *(*uintptr)(unsafe.Pointer(yymsp + 8)))
	_sqlite3SelectDelete(tls, unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb), *(*uintptr)(unsafe.Pointer(yymsp + 8)))
	goto _350
_29:
	;
	*(*Tu32)(unsafe.Pointer(yymsp + 1*24 + 8)) = uint32(0)
	goto _350
_30:
	;
	*(*Tu32)(unsafe.Pointer(&yylhsminor)) = *(*Tu32)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)) | *(*Tu32)(unsafe.Pointer(yymsp + 8))
	*(*Tu32)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)) = *(*Tu32)(unsafe.Pointer(&yylhsminor))
	goto _350
_31:
	;
	if *(*uint32)(unsafe.Pointer(yymsp + 8 + 8)) == 5 && Xsqlite3_strnicmp(tls, *(*uintptr)(unsafe.Pointer(yymsp + 8)), __ccgo_ts+18076, int32(5)) == 0 {
		*(*Tu32)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)) = uint32(640)
	} else {
		*(*Tu32)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)) = uint32(0)
		_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+25165, libc.VaList(bp+32, *(*uint32)(unsafe.Pointer(yymsp + 8 + 8)), *(*uintptr)(unsafe.Pointer(yymsp + 8))))
	}
	goto _350
_32:
	;
	if *(*uint32)(unsafe.Pointer(yymsp + 8 + 8)) == 6 && Xsqlite3_strnicmp(tls, *(*uintptr)(unsafe.Pointer(yymsp + 8)), __ccgo_ts+18012, int32(6)) == 0 {
		*(*Tu32)(unsafe.Pointer(&yylhsminor)) = uint32(TF_Strict)
	} else {
		*(*Tu32)(unsafe.Pointer(&yylhsminor)) = uint32(0)
		_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+25165, libc.VaList(bp+32, *(*uint32)(unsafe.Pointer(yymsp + 8 + 8)), *(*uintptr)(unsafe.Pointer(yymsp + 8))))
	}
	*(*Tu32)(unsafe.Pointer(yymsp + 8)) = *(*Tu32)(unsafe.Pointer(&yylhsminor))
	goto _350
_33:
	;
	_sqlite3AddColumn(tls, pParse, *(*TToken)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)), *(*TToken)(unsafe.Pointer(yymsp + 8)))
	goto _350
_35:
	;
_34:
	;
_36:
	;
	*(*uint32)(unsafe.Pointer(yymsp + 1*24 + 8 + 8)) = uint32(0)
	*(*uintptr)(unsafe.Pointer(yymsp + 1*24 + 8)) = uintptr(0)
	goto _350
_37:
	;
	*(*uint32)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8 + 8)) = uint32(int32(t__predefined_ptrdiff_t(*(*uintptr)(unsafe.Pointer(yymsp + 8))+uintptr(*(*uint32)(unsafe.Pointer(yymsp + 8 + 8)))) - int64(*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8)))))
	goto _350
_38:
	;
	*(*uint32)(unsafe.Pointer(yymsp + uintptr(18446744073709551496) + 8 + 8)) = uint32(int32(t__predefined_ptrdiff_t(*(*uintptr)(unsafe.Pointer(yymsp + 8))+uintptr(*(*uint32)(unsafe.Pointer(yymsp + 8 + 8)))) - int64(*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551496) + 8)))))
	goto _350
_39:
	;
	*(*uint32)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8 + 8)) = *(*uint32)(unsafe.Pointer(yymsp + 8 + 8)) + uint32(int32(int64(*(*uintptr)(unsafe.Pointer(yymsp + 8)))-int64(*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)))))
	goto _350
_40:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + 1*24 + 8)) = yyLookaheadToken.Fz
	goto _350
_41:
	;
	*(*TToken)(unsafe.Pointer(yymsp + 1*24 + 8)) = yyLookaheadToken
	goto _350
_43:
	;
_42:
	;
	(*(*struct {
		FaddrCrTab      int32
		FregRowid       int32
		FregRoot        int32
		FconstraintName TToken
	})(unsafe.Pointer(pParse + 240))).FconstraintName = *(*TToken)(unsafe.Pointer(yymsp + 8))
	goto _350
_44:
	;
	_sqlite3AddDefaultValue(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + 8)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8))+uintptr(*(*uint32)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8 + 8))))
	goto _350
_45:
	;
	_sqlite3AddDefaultValue(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8))+1, *(*uintptr)(unsafe.Pointer(yymsp + 8)))
	goto _350
_46:
	;
	_sqlite3AddDefaultValue(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + 8)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8))+uintptr(*(*uint32)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8 + 8))))
	goto _350
_47:
	;
	p = _sqlite3PExpr(tls, pParse, int32(TK_UMINUS), *(*uintptr)(unsafe.Pointer(yymsp + 8)), uintptr(0))
	_sqlite3AddDefaultValue(tls, pParse, p, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8))+uintptr(*(*uint32)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8 + 8))))
	goto _350
_48:
	;
	p1 = _tokenExpr(tls, pParse, int32(TK_STRING), *(*TToken)(unsafe.Pointer(yymsp + 8)))
	if p1 != 0 {
		_sqlite3ExprIdToTrueFalse(tls, p1)
	}
	_sqlite3AddDefaultValue(tls, pParse, p1, *(*uintptr)(unsafe.Pointer(yymsp + 8)), *(*uintptr)(unsafe.Pointer(yymsp + 8))+uintptr(*(*uint32)(unsafe.Pointer(yymsp + 8 + 8))))
	goto _350
_49:
	;
	_sqlite3AddNotNull(tls, pParse, *(*int32)(unsafe.Pointer(yymsp + 8)))
	goto _350
_50:
	;
	_sqlite3AddPrimaryKey(tls, pParse, uintptr(0), *(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)), *(*int32)(unsafe.Pointer(yymsp + 8)), *(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)))
	goto _350
_51:
	;
	_sqlite3CreateIndex(tls, pParse, uintptr(0), uintptr(0), uintptr(0), uintptr(0), *(*int32)(unsafe.Pointer(yymsp + 8)), uintptr(0), uintptr(0), 0, 0, uint8(SQLITE_IDXTYPE_UNIQUE))
	goto _350
_52:
	;
	_sqlite3AddCheckConstraint(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + 8)))
	goto _350
_53:
	;
	_sqlite3CreateForeignKey(tls, pParse, uintptr(0), yymsp+uintptr(18446744073709551568)+8, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)), *(*int32)(unsafe.Pointer(yymsp + 8)))
	goto _350
_54:
	;
	_sqlite3DeferForeignKey(tls, pParse, *(*int32)(unsafe.Pointer(yymsp + 8)))
	goto _350
_55:
	;
	_sqlite3AddCollateType(tls, pParse, yymsp+8)
	goto _350
_56:
	;
	_sqlite3AddGenerated(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)), uintptr(0))
	goto _350
_57:
	;
	_sqlite3AddGenerated(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)), yymsp+8)
	goto _350
_58:
	;
	*(*int32)(unsafe.Pointer(yymsp + 8)) = int32(1)
	goto _350
_59:
	;
	*(*int32)(unsafe.Pointer(yymsp + 1*24 + 8)) = int32(0)
	goto _350
_60:
	;
	*(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)) = *(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)) & ^*(*int32)(unsafe.Pointer(yymsp + 8 + 4)) | *(*int32)(unsafe.Pointer(yymsp + 8))
	goto _350
_61:
	;
	*(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)) = 0
	*(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8 + 4)) = 0x000000
	goto _350
_62:
	;
	*(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)) = 0
	*(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8 + 4)) = 0x000000
	goto _350
_63:
	;
	*(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)) = *(*int32)(unsafe.Pointer(yymsp + 8))
	*(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8 + 4)) = int32(0x0000ff)
	goto _350
_64:
	;
	*(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)) = *(*int32)(unsafe.Pointer(yymsp + 8)) << 8
	*(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8 + 4)) = int32(0x00ff00)
	goto _350
_65:
	;
	*(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)) = int32(OE_SetNull)
	goto _350
_66:
	;
	*(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)) = int32(OE_SetDflt)
	goto _350
_67:
	;
	*(*int32)(unsafe.Pointer(yymsp + 8)) = int32(OE_Cascade)
	goto _350
_68:
	;
	*(*int32)(unsafe.Pointer(yymsp + 8)) = int32(OE_Restrict)
	goto _350
_69:
	;
	*(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)) = OE_None
	goto _350
_70:
	;
	*(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)) = 0
	goto _350
_72:
	;
_71:
	;
_73:
	;
	*(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)) = *(*int32)(unsafe.Pointer(yymsp + 8))
	goto _350
_75:
	;
_74:
	;
_76:
	;
_77:
	;
_78:
	;
	*(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)) = int32(1)
	goto _350
_79:
	;
	*(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)) = 0
	goto _350
_80:
	;
	(*(*struct {
		FaddrCrTab      int32
		FregRowid       int32
		FregRoot        int32
		FconstraintName TToken
	})(unsafe.Pointer(pParse + 240))).FconstraintName.Fn = uint32(0)
	goto _350
_81:
	;
	_sqlite3AddPrimaryKey(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8)), *(*int32)(unsafe.Pointer(yymsp + 8)), *(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)), 0)
	goto _350
_82:
	;
	_sqlite3CreateIndex(tls, pParse, uintptr(0), uintptr(0), uintptr(0), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)), *(*int32)(unsafe.Pointer(yymsp + 8)), uintptr(0), uintptr(0), 0, 0, uint8(SQLITE_IDXTYPE_UNIQUE))
	goto _350
_83:
	;
	_sqlite3AddCheckConstraint(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)))
	goto _350
_84:
	;
	_sqlite3CreateForeignKey(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551472) + 8)), yymsp+uintptr(18446744073709551544)+8, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)), *(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)))
	_sqlite3DeferForeignKey(tls, pParse, *(*int32)(unsafe.Pointer(yymsp + 8)))
	goto _350
_86:
	;
_85:
	;
	*(*int32)(unsafe.Pointer(yymsp + 1*24 + 8)) = int32(OE_Default)
	goto _350
_87:
	;
	*(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)) = *(*int32)(unsafe.Pointer(yymsp + 8))
	goto _350
_88:
	;
	*(*int32)(unsafe.Pointer(yymsp + 8)) = int32(OE_Ignore)
	goto _350
_90:
	;
_89:
	;
	*(*int32)(unsafe.Pointer(yymsp + 8)) = int32(OE_Replace)
	goto _350
_91:
	;
	_sqlite3DropTable(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + 8)), 0, *(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)))
	goto _350
_92:
	;
	_sqlite3CreateView(tls, pParse, yymsp+uintptr(18446744073709551424)+8, yymsp+uintptr(18446744073709551520)+8, yymsp+uintptr(18446744073709551544)+8, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + 8)), *(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551448) + 8)), *(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551496) + 8)))
	goto _350
_93:
	;
	_sqlite3DropTable(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + 8)), int32(1), *(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)))
	goto _350
_94:
	;
	dest = TSelectDest{FeDest: uint8(SRT_Output)}
	if (*Tsqlite3)(unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb)).FmDbFlags&64 != 0 || _sqlite3ReadSchema(tls, pParse) == SQLITE_OK {
		_sqlite3Select(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + 8)), unsafe.Pointer(&dest))
	}
	_sqlite3SelectDelete(tls, unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb), *(*uintptr)(unsafe.Pointer(yymsp + 8)))
	goto _350
_95:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)) = _attachWithToSelect(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + 8)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)))
	goto _350
_96:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8)) = _attachWithToSelect(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + 8)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)))
	goto _350
_97:
	;
	p2 = *(*uintptr)(unsafe.Pointer(yymsp + 8))
	if p2 != 0 {
		_parserDoubleLinkSelect(tls, pParse, p2)
	}
	goto _350
_98:
	;
	pRhs = *(*uintptr)(unsafe.Pointer(yymsp + 8))
	pLhs = *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8))
	if pRhs != 0 && (*TSelect)(unsafe.Pointer(pRhs)).FpPrior != 0 {
		x.Fn = uint32(0)
		_parserDoubleLinkSelect(tls, pParse, pRhs)
		pFrom = _sqlite3SrcListAppendFromTerm(tls, pParse, uintptr(0), uintptr(0), uintptr(0), unsafe.Pointer(&x), pRhs, uintptr(0))
		pRhs = _sqlite3SelectNew(tls, pParse, uintptr(0), pFrom, uintptr(0), uintptr(0), uintptr(0), uintptr(0), uint32(0), uintptr(0))
	}
	if pRhs != 0 {
		(*TSelect)(unsafe.Pointer(pRhs)).Fop = uint8(*(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)))
		(*TSelect)(unsafe.Pointer(pRhs)).FpPrior = pLhs
		if pLhs != 0 {
			*(*Tu32)(unsafe.Pointer(pLhs + 4)) &= uint32(4294966271)
		}
		*(*Tu32)(unsafe.Pointer(pRhs + 4)) &= uint32(4294966271)
		if *(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)) != 136 {
			libc.SetBitFieldPtr16Uint32(pParse+40, uint32(1), 2, 0x4)
		}
	} else {
		_sqlite3SelectDelete(tls, unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb), pLhs)
	}
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)) = pRhs
	goto _350
_100:
	;
_99:
	;
	*(*int32)(unsafe.Pointer(yymsp + 8)) = int32((*(*TyyStackEntry)(unsafe.Pointer(yymsp))).Fmajor)
	goto _350
_101:
	;
	*(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)) = int32(TK_ALL)
	goto _350
_102:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551424) + 8)) = _sqlite3SelectNew(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551472) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551496) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)), uint32(*(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551448) + 8))), *(*uintptr)(unsafe.Pointer(yymsp + 8)))
	goto _350
_103:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551400) + 8)) = _sqlite3SelectNew(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551448) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551472) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551496) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)), uint32(*(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551424) + 8))), *(*uintptr)(unsafe.Pointer(yymsp + 8)))
	if *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551400) + 8)) != 0 {
		(*TSelect)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551400) + 8)))).FpWinDefn = *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8))
	} else {
		_sqlite3WindowListDelete(tls, unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)))
	}
	goto _350
_104:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8)) = _sqlite3SelectNew(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)), uintptr(0), uintptr(0), uintptr(0), uintptr(0), uintptr(0), uint32(SF_Values), uintptr(0))
	goto _350
_105:
	;
	_sqlite3MultiValuesEnd(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + 8)))
	goto _350
_107:
	;
_106:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)) = _sqlite3MultiValues(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)))
	goto _350
_108:
	;
	*(*int32)(unsafe.Pointer(yymsp + 8)) = int32(SF_Distinct)
	goto _350
_109:
	;
	*(*int32)(unsafe.Pointer(yymsp + 8)) = int32(SF_All)
	goto _350
_111:
	;
_110:
	;
_112:
	;
_113:
	;
_114:
	;
_115:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + 1*24 + 8)) = uintptr(0)
	goto _350
_116:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)) = _sqlite3ExprListAppend(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)))
	if *(*uint32)(unsafe.Pointer(yymsp + 8 + 8)) > 0 {
		_sqlite3ExprListSetName(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)), unsafe.Pointer(yymsp+8), int32(1))
	}
	_sqlite3ExprListSetSpan(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)))
	goto _350
_117:
	;
	p3 = _sqlite3Expr(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, int32(TK_ASTERISK), uintptr(0))
	_sqlite3ExprSetErrorOffset(tls, p3, int32(int64(*(*uintptr)(unsafe.Pointer(yymsp + 8)))-int64((*TParse)(unsafe.Pointer(pParse)).FzTail)))
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)) = _sqlite3ExprListAppend(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)), p3)
	goto _350
_118:
	;
	pRight = _sqlite3PExpr(tls, pParse, int32(TK_ASTERISK), uintptr(0), uintptr(0))
	_sqlite3ExprSetErrorOffset(tls, pRight, int32(int64(*(*uintptr)(unsafe.Pointer(yymsp + 8)))-int64((*TParse)(unsafe.Pointer(pParse)).FzTail)))
	pLeft = _tokenExpr(tls, pParse, int32(TK_ID), *(*TToken)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)))
	pDot = _sqlite3PExpr(tls, pParse, int32(TK_DOT), pLeft, pRight)
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)) = _sqlite3ExprListAppend(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)), pDot)
	goto _350
_120:
	;
_119:
	;
_121:
	;
_122:
	;
	*(*TToken)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)) = *(*TToken)(unsafe.Pointer(yymsp + 8))
	goto _350
_124:
	;
_123:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + 1*24 + 8)) = uintptr(0)
	goto _350
_125:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)) = *(*uintptr)(unsafe.Pointer(yymsp + 8))
	_sqlite3SrcListShiftJoinType(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)))
	goto _350
_126:
	;
	if *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)) != 0 && (*TSrcList)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)))).FnSrc > 0 {
		(*(*TSrcItem)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)) + 8 + uintptr((*TSrcList)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)))).FnSrc-1)*80))).Ffg.Fjointype = uint8(*(*int32)(unsafe.Pointer(yymsp + 8)))
	}
	goto _350
_127:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)) = _sqlite3SrcListAppendFromTerm(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)), yymsp+uintptr(18446744073709551544)+8, yymsp+uintptr(18446744073709551568)+8, unsafe.Pointer(yymsp+uintptr(18446744073709551592)+8), uintptr(0), yymsp+8)
	goto _350
_128:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551496) + 8)) = _sqlite3SrcListAppendFromTerm(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551496) + 8)), yymsp+uintptr(18446744073709551520)+8, yymsp+uintptr(18446744073709551544)+8, unsafe.Pointer(yymsp+uintptr(18446744073709551568)+8), uintptr(0), yymsp+8)
	_sqlite3SrcListIndexedBy(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551496) + 8)), yymsp+uintptr(18446744073709551592)+8)
	goto _350
_129:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551448) + 8)) = _sqlite3SrcListAppendFromTerm(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551448) + 8)), yymsp+uintptr(18446744073709551472)+8, yymsp+uintptr(18446744073709551496)+8, unsafe.Pointer(yymsp+uintptr(18446744073709551592)+8), uintptr(0), yymsp+8)
	_sqlite3SrcListFuncArgs(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551448) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8)))
	goto _350
_130:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551496) + 8)) = _sqlite3SrcListAppendFromTerm(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551496) + 8)), uintptr(0), uintptr(0), unsafe.Pointer(yymsp+uintptr(18446744073709551592)+8), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8)), yymsp+8)
	goto _350
_131:
	;
	if *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551496) + 8)) == 0 && *(*uint32)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8 + 8)) == 0 && *(*uintptr)(unsafe.Pointer(yymsp + 8)) == 0 && *(*uintptr)(unsafe.Pointer(yymsp + 8 + 8)) == 0 {
		*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551496) + 8)) = *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8))
	} else {
		if *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8)) != 0 && (*TSrcList)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8)))).FnSrc == 1 {
			*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551496) + 8)) = _sqlite3SrcListAppendFromTerm(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551496) + 8)), uintptr(0), uintptr(0), unsafe.Pointer(yymsp+uintptr(18446744073709551592)+8), uintptr(0), yymsp+8)
			if *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551496) + 8)) != 0 {
				pNew = *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551496) + 8)) + 8 + uintptr((*TSrcList)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551496) + 8)))).FnSrc-1)*80
				pOld = *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8)) + 8
				(*TSrcItem)(unsafe.Pointer(pNew)).FzName = (*TSrcItem)(unsafe.Pointer(pOld)).FzName
				(*TSrcItem)(unsafe.Pointer(pOld)).FzName = uintptr(0)
				if int32(*(*uint32)(unsafe.Pointer(pOld + 24 + 4))&0x4>>2) != 0 {
					libc.SetBitFieldPtr32Uint32(pNew+24+4, uint32(1), 2, 0x4)
					*(*uintptr)(unsafe.Pointer(pNew + 72)) = *(*uintptr)(unsafe.Pointer(pOld + 72))
					*(*uintptr)(unsafe.Pointer(pOld + 72)) = uintptr(0)
					libc.SetBitFieldPtr32Uint32(pOld+24+4, uint32(0), 2, 0x4)
					if (*TSelect)(unsafe.Pointer((*TSubquery)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pNew + 72)))).FpSelect)).FselFlags&2048 != 0 {
						libc.SetBitFieldPtr32Uint32(pNew+24+4, uint32(1), 14, 0x4000)
					}
				} else {
					*(*uintptr)(unsafe.Pointer(pNew + 72)) = *(*uintptr)(unsafe.Pointer(pOld + 72))
					*(*uintptr)(unsafe.Pointer(pOld + 72)) = uintptr(0)
				}
				if int32(*(*uint32)(unsafe.Pointer(pOld + 24 + 4))&0x8>>3) != 0 {
					*(*uintptr)(unsafe.Pointer(pNew + 48)) = *(*uintptr)(unsafe.Pointer(pOld + 48))
					*(*uintptr)(unsafe.Pointer(pOld + 48)) = uintptr(0)
					libc.SetBitFieldPtr32Uint32(pOld+24+4, uint32(0), 3, 0x8)
					libc.SetBitFieldPtr32Uint32(pNew+24+4, uint32(1), 3, 0x8)
				} else {
					if int32(*(*uint32)(unsafe.Pointer(pOld + 24 + 4))&0x2>>1) != 0 {
						*(*uintptr)(unsafe.Pointer(pNew + 48)) = *(*uintptr)(unsafe.Pointer(pOld + 48))
						*(*uintptr)(unsafe.Pointer(pOld + 48)) = uintptr(0)
						libc.SetBitFieldPtr32Uint32(pOld+24+4, uint32(0), 1, 0x2)
						libc.SetBitFieldPtr32Uint32(pNew+24+4, uint32(1), 1, 0x2)
					}
				}
				libc.SetBitFieldPtr32Uint32(pNew+24+4, uint32(int32(*(*uint32)(unsafe.Pointer(pOld + 24 + 4))&0x1>>0)), 0, 0x1)
			}
			_sqlite3SrcListDelete(tls, unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8)))
		} else {
			_sqlite3SrcListShiftJoinType(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8)))
			pSubquery = _sqlite3SelectNew(tls, pParse, uintptr(0), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8)), uintptr(0), uintptr(0), uintptr(0), uintptr(0), uint32(SF_NestedFrom), uintptr(0))
			*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551496) + 8)) = _sqlite3SrcListAppendFromTerm(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551496) + 8)), uintptr(0), uintptr(0), unsafe.Pointer(yymsp+uintptr(18446744073709551592)+8), pSubquery, yymsp+8)
		}
	}
	goto _350
_133:
	;
_132:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + 1*24 + 8)) = uintptr(0)
	*(*uint32)(unsafe.Pointer(yymsp + 1*24 + 8 + 8)) = uint32(0)
	goto _350
_135:
	;
_134:
	;
	*(*uintptr)(unsafe.Pointer(&yylhsminor)) = _sqlite3SrcListAppend(tls, pParse, uintptr(0), yymsp+8, uintptr(0))
	if int32((*TParse)(unsafe.Pointer(pParse)).FeParseMode) >= 2 && *(*uintptr)(unsafe.Pointer(&yylhsminor)) != 0 {
		_sqlite3RenameTokenMap(tls, pParse, (*(*TSrcItem)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(&yylhsminor)) + 8))).FzName, unsafe.Pointer(yymsp+8))
	}
	*(*uintptr)(unsafe.Pointer(yymsp + 8)) = *(*uintptr)(unsafe.Pointer(&yylhsminor))
	goto _350
_137:
	;
_136:
	;
	*(*uintptr)(unsafe.Pointer(&yylhsminor)) = _sqlite3SrcListAppend(tls, pParse, uintptr(0), yymsp+uintptr(18446744073709551568)+8, yymsp+8)
	if int32((*TParse)(unsafe.Pointer(pParse)).FeParseMode) >= 2 && *(*uintptr)(unsafe.Pointer(&yylhsminor)) != 0 {
		_sqlite3RenameTokenMap(tls, pParse, (*(*TSrcItem)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(&yylhsminor)) + 8))).FzName, unsafe.Pointer(yymsp+8))
	}
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)) = *(*uintptr)(unsafe.Pointer(&yylhsminor))
	goto _350
_138:
	;
	*(*uintptr)(unsafe.Pointer(&yylhsminor)) = _sqlite3SrcListAppend(tls, pParse, uintptr(0), yymsp+uintptr(18446744073709551568)+8, uintptr(0))
	if *(*uintptr)(unsafe.Pointer(&yylhsminor)) != 0 {
		if int32((*TParse)(unsafe.Pointer(pParse)).FeParseMode) >= 2 {
			_sqlite3RenameTokenMap(tls, pParse, (*(*TSrcItem)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(&yylhsminor)) + 8))).FzName, unsafe.Pointer(yymsp+uintptr(18446744073709551568)+8))
		} else {
			(*(*TSrcItem)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(&yylhsminor)) + 8))).FzAlias = _sqlite3NameFromToken(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, unsafe.Pointer(yymsp+8))
		}
	}
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)) = *(*uintptr)(unsafe.Pointer(&yylhsminor))
	goto _350
_139:
	;
	*(*uintptr)(unsafe.Pointer(&yylhsminor)) = _sqlite3SrcListAppend(tls, pParse, uintptr(0), yymsp+uintptr(18446744073709551520)+8, yymsp+uintptr(18446744073709551568)+8)
	if *(*uintptr)(unsafe.Pointer(&yylhsminor)) != 0 {
		if int32((*TParse)(unsafe.Pointer(pParse)).FeParseMode) >= 2 {
			_sqlite3RenameTokenMap(tls, pParse, (*(*TSrcItem)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(&yylhsminor)) + 8))).FzName, unsafe.Pointer(yymsp+uintptr(18446744073709551568)+8))
		} else {
			(*(*TSrcItem)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(&yylhsminor)) + 8))).FzAlias = _sqlite3NameFromToken(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, unsafe.Pointer(yymsp+8))
		}
	}
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)) = *(*uintptr)(unsafe.Pointer(&yylhsminor))
	goto _350
_140:
	;
	*(*int32)(unsafe.Pointer(yymsp + 8)) = int32(JT_INNER)
	goto _350
_141:
	;
	*(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)) = _sqlite3JoinType(tls, pParse, yymsp+uintptr(18446744073709551592)+8, uintptr(0), uintptr(0))
	goto _350
_142:
	;
	*(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)) = _sqlite3JoinType(tls, pParse, yymsp+uintptr(18446744073709551568)+8, yymsp+uintptr(18446744073709551592)+8, uintptr(0))
	goto _350
_143:
	;
	*(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8)) = _sqlite3JoinType(tls, pParse, yymsp+uintptr(18446744073709551544)+8, yymsp+uintptr(18446744073709551568)+8, yymsp+uintptr(18446744073709551592)+8)
	goto _350
_144:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)) = *(*uintptr)(unsafe.Pointer(yymsp + 8))
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8 + 8)) = uintptr(0)
	goto _350
_145:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8)) = uintptr(0)
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8 + 8)) = *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8))
	goto _350
_146:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + 1*24 + 8)) = uintptr(0)
	*(*uintptr)(unsafe.Pointer(yymsp + 1*24 + 8 + 8)) = uintptr(0)
	goto _350
_147:
	;
	*(*TToken)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)) = *(*TToken)(unsafe.Pointer(yymsp + 8))
	goto _350
_148:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)) = uintptr(0)
	*(*uint32)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8 + 8)) = uint32(1)
	goto _350
_150:
	;
_149:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)) = *(*uintptr)(unsafe.Pointer(yymsp + 8))
	goto _350
_151:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)) = _sqlite3ExprListAppend(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)))
	_sqlite3ExprListSetSortOrder(tls, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)), *(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)), *(*int32)(unsafe.Pointer(yymsp + 8)))
	goto _350
_152:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)) = _sqlite3ExprListAppend(tls, pParse, uintptr(0), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)))
	_sqlite3ExprListSetSortOrder(tls, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)), *(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)), *(*int32)(unsafe.Pointer(yymsp + 8)))
	goto _350
_153:
	;
	*(*int32)(unsafe.Pointer(yymsp + 8)) = SQLITE_SO_ASC
	goto _350
_154:
	;
	*(*int32)(unsafe.Pointer(yymsp + 8)) = int32(SQLITE_SO_DESC)
	goto _350
_156:
	;
_155:
	;
	*(*int32)(unsafe.Pointer(yymsp + 1*24 + 8)) = -int32(1)
	goto _350
_157:
	;
	*(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)) = SQLITE_SO_ASC
	goto _350
_158:
	;
	*(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)) = int32(SQLITE_SO_DESC)
	goto _350
_160:
	;
_159:
	;
_161:
	;
_162:
	;
_163:
	;
_164:
	;
_165:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + 1*24 + 8)) = uintptr(0)
	goto _350
_167:
	;
_166:
	;
_168:
	;
_169:
	;
_170:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)) = *(*uintptr)(unsafe.Pointer(yymsp + 8))
	goto _350
_171:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)) = _sqlite3PExpr(tls, pParse, int32(TK_LIMIT), *(*uintptr)(unsafe.Pointer(yymsp + 8)), uintptr(0))
	goto _350
_172:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8)) = _sqlite3PExpr(tls, pParse, int32(TK_LIMIT), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + 8)))
	goto _350
_173:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8)) = _sqlite3PExpr(tls, pParse, int32(TK_LIMIT), *(*uintptr)(unsafe.Pointer(yymsp + 8)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)))
	goto _350
_174:
	;
	_sqlite3SrcListIndexedBy(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)), yymsp+uintptr(18446744073709551592)+8)
	_sqlite3DeleteFrom(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + 8)), uintptr(0), uintptr(0))
	goto _350
_175:
	;
	_sqlite3AddReturning(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + 8)))
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)) = uintptr(0)
	goto _350
_176:
	;
	_sqlite3AddReturning(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + 8)))
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8)) = *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8))
	goto _350
_177:
	;
	_sqlite3SrcListIndexedBy(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551496) + 8)), yymsp+uintptr(18446744073709551520)+8)
	_sqlite3ExprListCheckLength(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)), __ccgo_ts+25192)
	if *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)) != 0 {
		pFromClause = *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8))
		if (*TSrcList)(unsafe.Pointer(pFromClause)).FnSrc > 1 {
			pSubquery1 = _sqlite3SelectNew(tls, pParse, uintptr(0), pFromClause, uintptr(0), uintptr(0), uintptr(0), uintptr(0), uint32(SF_NestedFrom), uintptr(0))
			as.Fn = uint32(0)
			as.Fz = uintptr(0)
			pFromClause = _sqlite3SrcListAppendFromTerm(tls, pParse, uintptr(0), uintptr(0), uintptr(0), unsafe.Pointer(&as), pSubquery1, uintptr(0))
		}
		*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551496) + 8)) = _sqlite3SrcListAppendList(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551496) + 8)), pFromClause)
	}
	_sqlite3Update(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551496) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + 8)), *(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551472) + 8)), uintptr(0), uintptr(0), uintptr(0))
	goto _350
_178:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)) = _sqlite3ExprListAppend(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + 8)))
	_sqlite3ExprListSetName(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)), unsafe.Pointer(yymsp+uintptr(18446744073709551568)+8), int32(1))
	goto _350
_179:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551472) + 8)) = _sqlite3ExprListAppendVector(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551472) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + 8)))
	goto _350
_180:
	;
	*(*uintptr)(unsafe.Pointer(&yylhsminor)) = _sqlite3ExprListAppend(tls, pParse, uintptr(0), *(*uintptr)(unsafe.Pointer(yymsp + 8)))
	_sqlite3ExprListSetName(tls, pParse, *(*uintptr)(unsafe.Pointer(&yylhsminor)), unsafe.Pointer(yymsp+uintptr(18446744073709551568)+8), int32(1))
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)) = *(*uintptr)(unsafe.Pointer(&yylhsminor))
	goto _350
_181:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)) = _sqlite3ExprListAppendVector(tls, pParse, uintptr(0), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + 8)))
	goto _350
_182:
	;
	_sqlite3Insert(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)), *(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551496) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + 8)))
	goto _350
_183:
	;
	_sqlite3Insert(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)), uintptr(0), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8)), *(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551472) + 8)), uintptr(0))
	goto _350
_184:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + 1*24 + 8)) = uintptr(0)
	goto _350
_185:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)) = uintptr(0)
	_sqlite3AddReturning(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + 8)))
	goto _350
_186:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551352) + 8)) = _sqlite3UpsertNew(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551424) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551472) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + 8)))
	goto _350
_187:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551424) + 8)) = _sqlite3UpsertNew(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551496) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8)), uintptr(0), uintptr(0), *(*uintptr)(unsafe.Pointer(yymsp + 8)))
	goto _350
_188:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)) = _sqlite3UpsertNew(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, uintptr(0), uintptr(0), uintptr(0), uintptr(0), uintptr(0))
	goto _350
_189:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551448) + 8)) = _sqlite3UpsertNew(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, uintptr(0), uintptr(0), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)), uintptr(0))
	goto _350
_190:
	;
	_sqlite3AddReturning(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + 8)))
	goto _350
_191:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + 1*24 + 8)) = uintptr(0)
	goto _350
_192:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)) = *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8))
	goto _350
_193:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)) = _sqlite3IdListAppend(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)), yymsp+8)
	goto _350
_194:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + 8)) = _sqlite3IdListAppend(tls, pParse, uintptr(0), yymsp+8)
	goto _350
_195:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)) = *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8))
	goto _350
_196:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + 8)) = _tokenExpr(tls, pParse, int32(TK_ID), *(*TToken)(unsafe.Pointer(yymsp + 8)))
	goto _350
_197:
	;
	temp1 = _tokenExpr(tls, pParse, int32(TK_ID), *(*TToken)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)))
	temp2 = _tokenExpr(tls, pParse, int32(TK_ID), *(*TToken)(unsafe.Pointer(yymsp + 8)))
	*(*uintptr)(unsafe.Pointer(&yylhsminor)) = _sqlite3PExpr(tls, pParse, int32(TK_DOT), temp1, temp2)
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)) = *(*uintptr)(unsafe.Pointer(&yylhsminor))
	goto _350
_198:
	;
	temp11 = _tokenExpr(tls, pParse, int32(TK_ID), *(*TToken)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)))
	temp21 = _tokenExpr(tls, pParse, int32(TK_ID), *(*TToken)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)))
	temp3 = _tokenExpr(tls, pParse, int32(TK_ID), *(*TToken)(unsafe.Pointer(yymsp + 8)))
	temp4 = _sqlite3PExpr(tls, pParse, int32(TK_DOT), temp21, temp3)
	if int32((*TParse)(unsafe.Pointer(pParse)).FeParseMode) >= 2 {
		_sqlite3RenameTokenRemap(tls, pParse, uintptr(0), temp11)
	}
	*(*uintptr)(unsafe.Pointer(&yylhsminor)) = _sqlite3PExpr(tls, pParse, int32(TK_DOT), temp11, temp4)
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)) = *(*uintptr)(unsafe.Pointer(&yylhsminor))
	goto _350
_200:
	;
_199:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + 8)) = _tokenExpr(tls, pParse, int32((*(*TyyStackEntry)(unsafe.Pointer(yymsp))).Fmajor), *(*TToken)(unsafe.Pointer(yymsp + 8)))
	goto _350
_201:
	;
	if _sqlite3GetInt32(tls, *(*uintptr)(unsafe.Pointer(yymsp + 8)), bp) == 0 {
		*(*uintptr)(unsafe.Pointer(&yylhsminor)) = _sqlite3ExprAlloc(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, int32(TK_INTEGER), unsafe.Pointer(yymsp+8), 0)
	} else {
		*(*uintptr)(unsafe.Pointer(&yylhsminor)) = _sqlite3ExprInt32(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, *(*int32)(unsafe.Pointer(bp)))
	}
	if *(*uintptr)(unsafe.Pointer(&yylhsminor)) != 0 {
		*(*int32)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(&yylhsminor)) + 52)) = int32(int64(*(*uintptr)(unsafe.Pointer(yymsp + 8))) - int64((*TParse)(unsafe.Pointer(pParse)).FzTail))
	}
	*(*uintptr)(unsafe.Pointer(yymsp + 8)) = *(*uintptr)(unsafe.Pointer(&yylhsminor))
	goto _350
_202:
	;
	if !(int32(*(*int8)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(yymsp + 8))))) == 35 && int32(_sqlite3CtypeMap[uint8(*(*int8)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(yymsp + 8)) + 1)))])&4 != 0) {
		n = *(*uint32)(unsafe.Pointer(yymsp + 8 + 8))
		*(*uintptr)(unsafe.Pointer(yymsp + 8)) = _tokenExpr(tls, pParse, int32(TK_VARIABLE), *(*TToken)(unsafe.Pointer(yymsp + 8)))
		_sqlite3ExprAssignVarNumber(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + 8)), n)
	} else {
		*(*TToken)(unsafe.Pointer(bp + 8)) = *(*TToken)(unsafe.Pointer(yymsp + 8))
		if int32((*TParse)(unsafe.Pointer(pParse)).Fnested) == 0 {
			_parserSyntaxError(tls, pParse, bp+8)
			*(*uintptr)(unsafe.Pointer(yymsp + 8)) = uintptr(0)
		} else {
			*(*uintptr)(unsafe.Pointer(yymsp + 8)) = _sqlite3PExpr(tls, pParse, int32(TK_REGISTER), uintptr(0), uintptr(0))
			if *(*uintptr)(unsafe.Pointer(yymsp + 8)) != 0 {
				_sqlite3GetInt32(tls, (*(*TToken)(unsafe.Pointer(bp + 8))).Fz+1, *(*uintptr)(unsafe.Pointer(yymsp + 8))+44)
			}
		}
	}
	goto _350
_203:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)) = _sqlite3ExprAddCollateToken(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)), unsafe.Pointer(yymsp+8), int32(1))
	goto _350
_204:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551496) + 8)) = _sqlite3ExprAlloc(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, int32(TK_CAST), unsafe.Pointer(yymsp+uintptr(18446744073709551592)+8), int32(1))
	_sqlite3ExprAttachSubtrees(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551496) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8)), uintptr(0))
	goto _350
_205:
	;
	*(*uintptr)(unsafe.Pointer(&yylhsminor)) = _sqlite3ExprFunction(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)), yymsp+uintptr(18446744073709551520)+8, *(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)))
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)) = *(*uintptr)(unsafe.Pointer(&yylhsminor))
	goto _350
_206:
	;
	*(*uintptr)(unsafe.Pointer(&yylhsminor)) = _sqlite3ExprFunction(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)), yymsp+uintptr(18446744073709551448)+8, *(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551496) + 8)))
	_sqlite3ExprAddFunctionOrderBy(tls, pParse, *(*uintptr)(unsafe.Pointer(&yylhsminor)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)))
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551448) + 8)) = *(*uintptr)(unsafe.Pointer(&yylhsminor))
	goto _350
_207:
	;
	*(*uintptr)(unsafe.Pointer(&yylhsminor)) = _sqlite3ExprFunction(tls, pParse, uintptr(0), yymsp+uintptr(18446744073709551544)+8, 0)
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8)) = *(*uintptr)(unsafe.Pointer(&yylhsminor))
	goto _350
_208:
	;
	*(*uintptr)(unsafe.Pointer(&yylhsminor)) = _sqlite3ExprFunction(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)), yymsp+uintptr(18446744073709551496)+8, *(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8)))
	_sqlite3WindowAttach(tls, pParse, *(*uintptr)(unsafe.Pointer(&yylhsminor)), *(*uintptr)(unsafe.Pointer(yymsp + 8)))
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551496) + 8)) = *(*uintptr)(unsafe.Pointer(&yylhsminor))
	goto _350
_209:
	;
	*(*uintptr)(unsafe.Pointer(&yylhsminor)) = _sqlite3ExprFunction(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551496) + 8)), yymsp+uintptr(18446744073709551424)+8, *(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551472) + 8)))
	_sqlite3WindowAttach(tls, pParse, *(*uintptr)(unsafe.Pointer(&yylhsminor)), *(*uintptr)(unsafe.Pointer(yymsp + 8)))
	_sqlite3ExprAddFunctionOrderBy(tls, pParse, *(*uintptr)(unsafe.Pointer(&yylhsminor)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)))
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551424) + 8)) = *(*uintptr)(unsafe.Pointer(&yylhsminor))
	goto _350
_210:
	;
	*(*uintptr)(unsafe.Pointer(&yylhsminor)) = _sqlite3ExprFunction(tls, pParse, uintptr(0), yymsp+uintptr(18446744073709551520)+8, 0)
	_sqlite3WindowAttach(tls, pParse, *(*uintptr)(unsafe.Pointer(&yylhsminor)), *(*uintptr)(unsafe.Pointer(yymsp + 8)))
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)) = *(*uintptr)(unsafe.Pointer(&yylhsminor))
	goto _350
_211:
	;
	*(*uintptr)(unsafe.Pointer(&yylhsminor)) = _sqlite3ExprFunction(tls, pParse, uintptr(0), yymsp+8, 0)
	*(*uintptr)(unsafe.Pointer(yymsp + 8)) = *(*uintptr)(unsafe.Pointer(&yylhsminor))
	goto _350
_212:
	;
	pList = _sqlite3ExprListAppend(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)))
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)) = _sqlite3PExpr(tls, pParse, int32(TK_VECTOR), uintptr(0), uintptr(0))
	if *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)) != 0 {
		*(*uintptr)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)) + 32)) = pList
		i = 0
		for {
			if !(i < (*TExprList)(unsafe.Pointer(pList)).FnExpr) {
				break
			}
			*(*Tu32)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)) + 4)) |= (*TExpr)(unsafe.Pointer((*(*TExprList_item)(unsafe.Pointer(pList + 8 + uintptr(i)*32))).FpExpr)).Fflags & uint32(4194824)
			goto _351
		_351:
			;
			i = i + 1
		}
	} else {
		_sqlite3ExprListDelete(tls, unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb), pList)
	}
	goto _350
_213:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)) = _sqlite3ExprAnd(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + 8)))
	goto _350
_215:
	;
_214:
	;
_216:
	;
_217:
	;
_218:
	;
_219:
	;
_220:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)) = _sqlite3PExpr(tls, pParse, int32((*(*TyyStackEntry)(unsafe.Pointer(yymsp + uintptr(18446744073709551592)))).Fmajor), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + 8)))
	goto _350
_221:
	;
	*(*TToken)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)) = *(*TToken)(unsafe.Pointer(yymsp + 8))
	*(*uint32)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8 + 8)) |= uint32(0x80000000)
	goto _350
_222:
	;
	bNot = int32(*(*uint32)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8 + 8)) & 2147483648)
	*(*uint32)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8 + 8)) &= uint32(0x7fffffff)
	pList1 = _sqlite3ExprListAppend(tls, pParse, uintptr(0), *(*uintptr)(unsafe.Pointer(yymsp + 8)))
	pList1 = _sqlite3ExprListAppend(tls, pParse, pList1, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)))
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)) = _sqlite3ExprFunction(tls, pParse, pList1, yymsp+uintptr(18446744073709551592)+8, 0)
	if bNot != 0 {
		*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)) = _sqlite3PExpr(tls, pParse, int32(TK_NOT), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)), uintptr(0))
	}
	if *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)) != 0 {
		*(*Tu32)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)) + 4)) |= uint32(EP_InfixFunc)
	}
	goto _350
_223:
	;
	bNot1 = int32(*(*uint32)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8 + 8)) & 2147483648)
	*(*uint32)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8 + 8)) &= uint32(0x7fffffff)
	pList2 = _sqlite3ExprListAppend(tls, pParse, uintptr(0), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)))
	pList2 = _sqlite3ExprListAppend(tls, pParse, pList2, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)))
	pList2 = _sqlite3ExprListAppend(tls, pParse, pList2, *(*uintptr)(unsafe.Pointer(yymsp + 8)))
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)) = _sqlite3ExprFunction(tls, pParse, pList2, yymsp+uintptr(18446744073709551544)+8, 0)
	if bNot1 != 0 {
		*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)) = _sqlite3PExpr(tls, pParse, int32(TK_NOT), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)), uintptr(0))
	}
	if *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)) != 0 {
		*(*Tu32)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)) + 4)) |= uint32(EP_InfixFunc)
	}
	goto _350
_224:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)) = _sqlite3PExprIsNull(tls, pParse, int32((*(*TyyStackEntry)(unsafe.Pointer(yymsp))).Fmajor), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)))
	goto _350
_225:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)) = _sqlite3PExprIsNull(tls, pParse, int32(TK_NOTNULL), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)))
	goto _350
_226:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)) = _sqlite3PExprIs(tls, pParse, int32(TK_IS), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + 8)))
	goto _350
_227:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8)) = _sqlite3PExprIs(tls, pParse, int32(TK_ISNOT), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + 8)))
	goto _350
_228:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551496) + 8)) = _sqlite3PExprIs(tls, pParse, int32(TK_IS), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551496) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + 8)))
	goto _350
_229:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)) = _sqlite3PExprIs(tls, pParse, int32(TK_ISNOT), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + 8)))
	goto _350
_231:
	;
_230:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)) = _sqlite3PExpr(tls, pParse, int32((*(*TyyStackEntry)(unsafe.Pointer(yymsp + uintptr(18446744073709551592)))).Fmajor), *(*uintptr)(unsafe.Pointer(yymsp + 8)), uintptr(0))
	goto _350
_232:
	;
	p4 = *(*uintptr)(unsafe.Pointer(yymsp + 8))
	op = uint8(int32((*(*TyyStackEntry)(unsafe.Pointer(yymsp + uintptr(18446744073709551592)))).Fmajor) + int32(66))
	if p4 != 0 && int32((*TExpr)(unsafe.Pointer(p4)).Fop) == 173 {
		(*TExpr)(unsafe.Pointer(p4)).Fop = op
		*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)) = p4
	} else {
		*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)) = _sqlite3PExpr(tls, pParse, int32(op), p4, uintptr(0))
	}
	goto _350
_233:
	;
	pList3 = _sqlite3ExprListAppend(tls, pParse, uintptr(0), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)))
	pList3 = _sqlite3ExprListAppend(tls, pParse, pList3, *(*uintptr)(unsafe.Pointer(yymsp + 8)))
	*(*uintptr)(unsafe.Pointer(&yylhsminor)) = _sqlite3ExprFunction(tls, pParse, pList3, yymsp+uintptr(18446744073709551592)+8, 0)
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)) = *(*uintptr)(unsafe.Pointer(&yylhsminor))
	goto _350
_235:
	;
_234:
	;
	*(*int32)(unsafe.Pointer(yymsp + 8)) = 0
	goto _350
_236:
	;
	pList4 = _sqlite3ExprListAppend(tls, pParse, uintptr(0), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)))
	pList4 = _sqlite3ExprListAppend(tls, pParse, pList4, *(*uintptr)(unsafe.Pointer(yymsp + 8)))
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)) = _sqlite3PExpr(tls, pParse, int32(TK_BETWEEN), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)), uintptr(0))
	if *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)) != 0 {
		*(*uintptr)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)) + 32)) = pList4
		_sqlite3ExprSetHeightAndFlags(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)))
	} else {
		_sqlite3ExprListDelete(tls, unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb), pList4)
	}
	if *(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8)) != 0 {
		*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)) = _sqlite3PExpr(tls, pParse, int32(TK_NOT), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)), uintptr(0))
	}
	goto _350
_237:
	;
	if *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)) == 0 {
		if *(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8)) != 0 {
			v352 = __ccgo_ts + 8252
		} else {
			v352 = __ccgo_ts + 8257
		}
		pB = _sqlite3Expr(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, int32(TK_STRING), v352)
		if pB != 0 {
			_sqlite3ExprIdToTrueFalse(tls, pB)
		}
		if !((*TExpr)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)))).Fflags&uint32(8) != uint32(0)) {
			_sqlite3ExprUnmapAndDelete(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)))
			*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)) = pB
		} else {
			if *(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8)) != 0 {
				v353 = int32(TK_OR)
			} else {
				v353 = int32(TK_AND)
			}
			*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)) = _sqlite3PExpr(tls, pParse, v353, pB, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)))
		}
	} else {
		pRHS = (*(*TExprList_item)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)) + 8))).FpExpr
		if (*TExprList)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)))).FnExpr == 1 && _sqlite3ExprIsConstant(tls, pParse, pRHS) != 0 && int32((*TExpr)(unsafe.Pointer(pRHS)).Fop) != 114 && int32((*TExpr)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)))).Fop) != 177 {
			(*(*TExprList_item)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)) + 8))).FpExpr = uintptr(0)
			_sqlite3ExprListDelete(tls, unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)))
			pRHS = _sqlite3PExpr(tls, pParse, int32(TK_UPLUS), pRHS, uintptr(0))
			*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)) = _sqlite3PExpr(tls, pParse, int32(TK_EQ), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)), pRHS)
		} else {
			if (*TExprList)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)))).FnExpr == 1 && int32((*TExpr)(unsafe.Pointer(pRHS)).Fop) == 139 {
				*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)) = _sqlite3PExpr(tls, pParse, int32(TK_IN), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)), uintptr(0))
				_sqlite3PExprAddSelect(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)), *(*uintptr)(unsafe.Pointer(pRHS + 32)))
				*(*uintptr)(unsafe.Pointer(pRHS + 32)) = uintptr(0)
				_sqlite3ExprListDelete(tls, unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)))
			} else {
				*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)) = _sqlite3PExpr(tls, pParse, int32(TK_IN), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)), uintptr(0))
				if *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)) == 0 {
					_sqlite3ExprListDelete(tls, unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)))
				} else {
					if int32((*TExpr)(unsafe.Pointer((*TExpr)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)))).FpLeft)).Fop) == 177 {
						nExpr = (*TExprList)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer((*TExpr)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)))).FpLeft + 32)))).FnExpr
						pSelectRHS = _sqlite3ExprListToValues(tls, pParse, nExpr, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)))
						if pSelectRHS != 0 {
							_parserDoubleLinkSelect(tls, pParse, pSelectRHS)
							_sqlite3PExprAddSelect(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)), pSelectRHS)
						}
					} else {
						*(*uintptr)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)) + 32)) = *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8))
						_sqlite3ExprSetHeightAndFlags(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)))
					}
				}
			}
		}
		if *(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8)) != 0 {
			*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)) = _sqlite3PExpr(tls, pParse, int32(TK_NOT), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)), uintptr(0))
		}
	}
	goto _350
_238:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)) = _sqlite3PExpr(tls, pParse, int32(TK_SELECT), uintptr(0), uintptr(0))
	_sqlite3PExprAddSelect(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)))
	goto _350
_239:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)) = _sqlite3PExpr(tls, pParse, int32(TK_IN), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)), uintptr(0))
	_sqlite3PExprAddSelect(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)))
	if *(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8)) != 0 {
		*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)) = _sqlite3PExpr(tls, pParse, int32(TK_NOT), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)), uintptr(0))
	}
	goto _350
_240:
	;
	pSrc = _sqlite3SrcListAppend(tls, pParse, uintptr(0), yymsp+uintptr(18446744073709551568)+8, yymsp+uintptr(18446744073709551592)+8)
	pSelect = _sqlite3SelectNew(tls, pParse, uintptr(0), pSrc, uintptr(0), uintptr(0), uintptr(0), uintptr(0), uint32(0), uintptr(0))
	if *(*uintptr)(unsafe.Pointer(yymsp + 8)) != 0 {
		if pSelect != 0 {
			v352 = pSrc
		} else {
			v352 = uintptr(0)
		}
		_sqlite3SrcListFuncArgs(tls, pParse, v352, *(*uintptr)(unsafe.Pointer(yymsp + 8)))
	}
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)) = _sqlite3PExpr(tls, pParse, int32(TK_IN), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)), uintptr(0))
	_sqlite3PExprAddSelect(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)), pSelect)
	if *(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8)) != 0 {
		*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)) = _sqlite3PExpr(tls, pParse, int32(TK_NOT), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)), uintptr(0))
	}
	goto _350
_241:
	;
	v352 = _sqlite3PExpr(tls, pParse, int32(TK_EXISTS), uintptr(0), uintptr(0))
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8)) = v352
	p5 = v352
	_sqlite3PExprAddSelect(tls, pParse, p5, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)))
	goto _350
_242:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)) = _sqlite3PExpr(tls, pParse, int32(TK_CASE), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8)), uintptr(0))
	if *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)) != 0 {
		if *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)) != 0 {
			v352 = _sqlite3ExprListAppend(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)))
		} else {
			v352 = *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8))
		}
		*(*uintptr)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)) + 32)) = v352
		_sqlite3ExprSetHeightAndFlags(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)))
	} else {
		_sqlite3ExprListDelete(tls, unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)))
		_sqlite3ExprDelete(tls, unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)))
	}
	goto _350
_243:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)) = _sqlite3ExprListAppend(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)))
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)) = _sqlite3ExprListAppend(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + 8)))
	goto _350
_244:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8)) = _sqlite3ExprListAppend(tls, pParse, uintptr(0), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)))
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8)) = _sqlite3ExprListAppend(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + 8)))
	goto _350
_245:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)) = _sqlite3ExprListAppend(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + 8)))
	goto _350
_246:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + 8)) = _sqlite3ExprListAppend(tls, pParse, uintptr(0), *(*uintptr)(unsafe.Pointer(yymsp + 8)))
	goto _350
_248:
	;
_247:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)) = *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8))
	goto _350
_249:
	;
	_sqlite3CreateIndex(tls, pParse, yymsp+uintptr(18446744073709551448)+8, yymsp+uintptr(18446744073709551472)+8, _sqlite3SrcListAppend(tls, pParse, uintptr(0), yymsp+uintptr(18446744073709551520)+8, uintptr(0)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)), *(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551376) + 8)), yymsp+uintptr(18446744073709551352)+8, *(*uintptr)(unsafe.Pointer(yymsp + 8)), SQLITE_SO_ASC, *(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551424) + 8)), uint8(SQLITE_IDXTYPE_APPDEF))
	if int32((*TParse)(unsafe.Pointer(pParse)).FeParseMode) >= 2 && (*TParse)(unsafe.Pointer(pParse)).FpNewIndex != 0 {
		_sqlite3RenameTokenMap(tls, pParse, (*TIndex)(unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).FpNewIndex)).FzName, unsafe.Pointer(yymsp+uintptr(18446744073709551520)+8))
	}
	goto _350
_251:
	;
_250:
	;
	*(*int32)(unsafe.Pointer(yymsp + 8)) = int32(OE_Abort)
	goto _350
_252:
	;
	*(*int32)(unsafe.Pointer(yymsp + 1*24 + 8)) = OE_None
	goto _350
_253:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)) = _parserAddExprIdListTerm(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)), yymsp+uintptr(18446744073709551568)+8, *(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)), *(*int32)(unsafe.Pointer(yymsp + 8)))
	goto _350
_254:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)) = _parserAddExprIdListTerm(tls, pParse, uintptr(0), yymsp+uintptr(18446744073709551568)+8, *(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)), *(*int32)(unsafe.Pointer(yymsp + 8)))
	goto _350
_255:
	;
	_sqlite3DropIndex(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + 8)), *(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)))
	goto _350
_256:
	;
	_sqlite3Vacuum(tls, pParse, uintptr(0), *(*uintptr)(unsafe.Pointer(yymsp + 8)))
	goto _350
_257:
	;
	_sqlite3Vacuum(tls, pParse, yymsp+uintptr(18446744073709551592)+8, *(*uintptr)(unsafe.Pointer(yymsp + 8)))
	goto _350
_258:
	;
	_sqlite3Pragma(tls, pParse, yymsp+uintptr(18446744073709551592)+8, yymsp+8, uintptr(0), 0)
	goto _350
_259:
	;
	_sqlite3Pragma(tls, pParse, yymsp+uintptr(18446744073709551544)+8, yymsp+uintptr(18446744073709551568)+8, yymsp+8, 0)
	goto _350
_260:
	;
	_sqlite3Pragma(tls, pParse, yymsp+uintptr(18446744073709551520)+8, yymsp+uintptr(18446744073709551544)+8, yymsp+uintptr(18446744073709551592)+8, 0)
	goto _350
_261:
	;
	_sqlite3Pragma(tls, pParse, yymsp+uintptr(18446744073709551544)+8, yymsp+uintptr(18446744073709551568)+8, yymsp+8, int32(1))
	goto _350
_262:
	;
	_sqlite3Pragma(tls, pParse, yymsp+uintptr(18446744073709551520)+8, yymsp+uintptr(18446744073709551544)+8, yymsp+uintptr(18446744073709551592)+8, int32(1))
	goto _350
_263:
	;
	all.Fz = *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8))
	all.Fn = uint32(int32(int64(*(*uintptr)(unsafe.Pointer(yymsp + 8)))-int64(*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8))))) + *(*uint32)(unsafe.Pointer(yymsp + 8 + 8))
	_sqlite3FinishTrigger(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)), unsafe.Pointer(&all))
	goto _350
_264:
	;
	_sqlite3BeginTrigger(tls, pParse, yymsp+uintptr(18446744073709551448)+8, yymsp+uintptr(18446744073709551472)+8, *(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551496) + 8)), *(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8 + 8)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + 8)), *(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551376) + 8)), *(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551424) + 8)))
	if *(*uint32)(unsafe.Pointer(yymsp + uintptr(18446744073709551472) + 8 + 8)) == 0 {
		v357 = *(*TToken)(unsafe.Pointer(yymsp + uintptr(18446744073709551448) + 8))
	} else {
		v357 = *(*TToken)(unsafe.Pointer(yymsp + uintptr(18446744073709551472) + 8))
	}
	*(*TToken)(unsafe.Pointer(yymsp + uintptr(18446744073709551376) + 8)) = v357
	goto _350
_265:
	;
	*(*int32)(unsafe.Pointer(yymsp + 8)) = int32((*(*TyyStackEntry)(unsafe.Pointer(yymsp))).Fmajor)
	goto _350
_266:
	;
	*(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)) = int32(TK_INSTEAD)
	goto _350
_267:
	;
	*(*int32)(unsafe.Pointer(yymsp + 1*24 + 8)) = int32(TK_BEFORE)
	goto _350
_269:
	;
_268:
	;
	*(*int32)(unsafe.Pointer(yymsp + 8)) = int32((*(*TyyStackEntry)(unsafe.Pointer(yymsp))).Fmajor)
	*(*uintptr)(unsafe.Pointer(yymsp + 8 + 8)) = uintptr(0)
	goto _350
_270:
	;
	*(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)) = int32(TK_UPDATE)
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8 + 8)) = *(*uintptr)(unsafe.Pointer(yymsp + 8))
	goto _350
_272:
	;
_271:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + 1*24 + 8)) = uintptr(0)
	goto _350
_274:
	;
_273:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)) = *(*uintptr)(unsafe.Pointer(yymsp + 8))
	goto _350
_275:
	;
	(*TTriggerStep)(unsafe.Pointer((*TTriggerStep)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)))).FpLast)).FpNext = *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8))
	(*TTriggerStep)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)))).FpLast = *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8))
	goto _350
_276:
	;
	(*TTriggerStep)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)))).FpLast = *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8))
	goto _350
_277:
	;
	_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+25201, 0)
	goto _350
_278:
	;
	_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+25285, 0)
	goto _350
_279:
	;
	*(*uintptr)(unsafe.Pointer(&yylhsminor)) = _sqlite3TriggerUpdateStep(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551472) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)), uint8(*(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551448) + 8))), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551424) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + 8)))
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551424) + 8)) = *(*uintptr)(unsafe.Pointer(&yylhsminor))
	goto _350
_280:
	;
	*(*uintptr)(unsafe.Pointer(&yylhsminor)) = _sqlite3TriggerInsertStep(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)), uint8(*(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551472) + 8))), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551448) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + 8)))
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551448) + 8)) = *(*uintptr)(unsafe.Pointer(&yylhsminor))
	goto _350
_281:
	;
	*(*uintptr)(unsafe.Pointer(&yylhsminor)) = _sqlite3TriggerDeleteStep(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551496) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + 8)))
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551496) + 8)) = *(*uintptr)(unsafe.Pointer(&yylhsminor))
	goto _350
_282:
	;
	*(*uintptr)(unsafe.Pointer(&yylhsminor)) = _sqlite3TriggerSelectStep(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + 8)))
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)) = *(*uintptr)(unsafe.Pointer(&yylhsminor))
	goto _350
_283:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8)) = _sqlite3PExpr(tls, pParse, int32(TK_RAISE), uintptr(0), uintptr(0))
	if *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8)) != 0 {
		(*TExpr)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8)))).FaffExpr = int8(OE_Ignore)
	}
	goto _350
_284:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551496) + 8)) = _sqlite3PExpr(tls, pParse, int32(TK_RAISE), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)), uintptr(0))
	if *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551496) + 8)) != 0 {
		(*TExpr)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551496) + 8)))).FaffExpr = int8(*(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8)))
	}
	goto _350
_285:
	;
	*(*int32)(unsafe.Pointer(yymsp + 8)) = int32(OE_Rollback)
	goto _350
_286:
	;
	*(*int32)(unsafe.Pointer(yymsp + 8)) = int32(OE_Fail)
	goto _350
_287:
	;
	_sqlite3DropTrigger(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + 8)), *(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)))
	goto _350
_288:
	;
	_sqlite3Attach(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + 8)))
	goto _350
_289:
	;
	_sqlite3Detach(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + 8)))
	goto _350
_290:
	;
	_sqlite3Reindex(tls, pParse, uintptr(0), uintptr(0))
	goto _350
_291:
	;
	_sqlite3Reindex(tls, pParse, yymsp+uintptr(18446744073709551592)+8, yymsp+8)
	goto _350
_292:
	;
	_sqlite3Analyze(tls, pParse, uintptr(0), uintptr(0))
	goto _350
_293:
	;
	_sqlite3Analyze(tls, pParse, yymsp+uintptr(18446744073709551592)+8, yymsp+8)
	goto _350
_294:
	;
	_sqlite3AlterRenameTable(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8)), yymsp+8)
	goto _350
_295:
	;
	*(*uint32)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8 + 8)) = uint32(int32(int64((*TParse)(unsafe.Pointer(pParse)).FsLastToken.Fz)-int64(*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8))))) + (*TParse)(unsafe.Pointer(pParse)).FsLastToken.Fn
	_sqlite3AlterFinishAddColumn(tls, pParse, yymsp+uintptr(18446744073709551592)+8)
	goto _350
_296:
	;
	_disableLookaside(tls, pParse)
	_sqlite3AlterBeginAddColumn(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)))
	_sqlite3AddColumn(tls, pParse, *(*TToken)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)), *(*TToken)(unsafe.Pointer(yymsp + 8)))
	*(*TToken)(unsafe.Pointer(yymsp + uintptr(18446744073709551472) + 8)) = *(*TToken)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8))
	goto _350
_297:
	;
	_sqlite3AlterDropColumn(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8)), yymsp+8)
	goto _350
_298:
	;
	_sqlite3AlterRenameColumn(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551496) + 8)), yymsp+uintptr(18446744073709551568)+8, yymsp+8)
	goto _350
_299:
	;
	_sqlite3AlterDropConstraint(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8)), yymsp+8, uintptr(0))
	goto _350
_300:
	;
	_sqlite3AlterDropConstraint(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551472) + 8)), uintptr(0), yymsp+uintptr(18446744073709551544)+8)
	goto _350
_301:
	;
	_sqlite3AlterSetNotNull(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551448) + 8)), yymsp+uintptr(18446744073709551520)+8, yymsp+uintptr(18446744073709551568)+8)
	goto _350
_302:
	;
	_sqlite3AlterAddConstraint(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551424) + 8)), yymsp+uintptr(18446744073709551472)+8, yymsp+uintptr(18446744073709551496)+8, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8))+1, int32(int64(*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)))-int64(*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8)))-int64(1)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)))
	goto _350
_303:
	;
	_sqlite3AlterAddConstraint(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551472) + 8)), yymsp+uintptr(18446744073709551520)+8, uintptr(0), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8))+1, int32(int64(*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)))-int64(*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8)))-int64(1)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)))
	goto _350
_304:
	;
	_sqlite3VtabFinishParse(tls, pParse, uintptr(0))
	goto _350
_305:
	;
	_sqlite3VtabFinishParse(tls, pParse, yymsp+8)
	goto _350
_306:
	;
	_sqlite3VtabBeginParse(tls, pParse, yymsp+uintptr(18446744073709551544)+8, yymsp+uintptr(18446744073709551568)+8, yymsp+8, *(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)))
	goto _350
_307:
	;
	_sqlite3VtabArgInit(tls, pParse)
	goto _350
_309:
	;
_308:
	;
_310:
	;
	_sqlite3VtabArgExtend(tls, pParse, yymsp+8)
	goto _350
_312:
	;
_311:
	;
	_sqlite3WithPush(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + 8)), uint8(1))
	goto _350
_313:
	;
	*(*Tu8)(unsafe.Pointer(yymsp + 8)) = uint8(M10d_Any)
	goto _350
_314:
	;
	*(*Tu8)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)) = uint8(M10d_Yes)
	goto _350
_315:
	;
	*(*Tu8)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)) = uint8(M10d_No)
	goto _350
_316:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551496) + 8)) = _sqlite3CteNew(tls, pParse, yymsp+uintptr(18446744073709551496)+8, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)), *(*Tu8)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8)))
	goto _350
_317:
	;
	libc.SetBitFieldPtr16Uint32(pParse+40, uint32(1), 6, 0x40)
	goto _350
_318:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + 8)) = _sqlite3WithAdd(tls, pParse, uintptr(0), *(*uintptr)(unsafe.Pointer(yymsp + 8)))
	goto _350
_319:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)) = _sqlite3WithAdd(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + 8)))
	goto _350
_320:
	;
	_sqlite3WindowChain(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + 8)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)))
	(*TWindow)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(yymsp + 8)))).FpNextWin = *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8))
	*(*uintptr)(unsafe.Pointer(&yylhsminor)) = *(*uintptr)(unsafe.Pointer(yymsp + 8))
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)) = *(*uintptr)(unsafe.Pointer(&yylhsminor))
	goto _350
_321:
	;
	if *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)) != 0 {
		(*TWindow)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)))).FzName = _sqlite3DbStrNDup(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)), uint64(*(*uint32)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8 + 8))))
	}
	*(*uintptr)(unsafe.Pointer(&yylhsminor)) = *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8))
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)) = *(*uintptr)(unsafe.Pointer(&yylhsminor))
	goto _350
_322:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)) = _sqlite3WindowAssemble(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + 8)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)), uintptr(0))
	goto _350
_323:
	;
	*(*uintptr)(unsafe.Pointer(&yylhsminor)) = _sqlite3WindowAssemble(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + 8)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)), yymsp+uintptr(18446744073709551496)+8)
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551496) + 8)) = *(*uintptr)(unsafe.Pointer(&yylhsminor))
	goto _350
_324:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8)) = _sqlite3WindowAssemble(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + 8)), uintptr(0), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)), uintptr(0))
	goto _350
_325:
	;
	*(*uintptr)(unsafe.Pointer(&yylhsminor)) = _sqlite3WindowAssemble(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + 8)), uintptr(0), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)), yymsp+uintptr(18446744073709551520)+8)
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)) = *(*uintptr)(unsafe.Pointer(&yylhsminor))
	goto _350
_326:
	;
	*(*uintptr)(unsafe.Pointer(&yylhsminor)) = _sqlite3WindowAssemble(tls, pParse, *(*uintptr)(unsafe.Pointer(yymsp + 8)), uintptr(0), uintptr(0), yymsp+uintptr(18446744073709551592)+8)
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)) = *(*uintptr)(unsafe.Pointer(&yylhsminor))
	goto _350
_327:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + 1*24 + 8)) = _sqlite3WindowAlloc(tls, pParse, 0, int32(TK_UNBOUNDED), uintptr(0), int32(TK_CURRENT), uintptr(0), uint8(0))
	goto _350
_328:
	;
	*(*uintptr)(unsafe.Pointer(&yylhsminor)) = _sqlite3WindowAlloc(tls, pParse, *(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)), *(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8 + 8)), int32(TK_CURRENT), uintptr(0), *(*Tu8)(unsafe.Pointer(yymsp + 8)))
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551568) + 8)) = *(*uintptr)(unsafe.Pointer(&yylhsminor))
	goto _350
_329:
	;
	*(*uintptr)(unsafe.Pointer(&yylhsminor)) = _sqlite3WindowAlloc(tls, pParse, *(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551496) + 8)), *(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8 + 8)), *(*int32)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8 + 8)), *(*Tu8)(unsafe.Pointer(yymsp + 8)))
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551496) + 8)) = *(*uintptr)(unsafe.Pointer(&yylhsminor))
	goto _350
_331:
	;
_330:
	;
	*(*TFrameBound)(unsafe.Pointer(&yylhsminor)) = *(*TFrameBound)(unsafe.Pointer(yymsp + 8))
	*(*TFrameBound)(unsafe.Pointer(yymsp + 8)) = *(*TFrameBound)(unsafe.Pointer(&yylhsminor))
	goto _350
_333:
	;
_332:
	;
_334:
	;
	(*(*TFrameBound)(unsafe.Pointer(&yylhsminor))).FeType = int32((*(*TyyStackEntry)(unsafe.Pointer(yymsp + uintptr(18446744073709551592)))).Fmajor)
	(*(*TFrameBound)(unsafe.Pointer(&yylhsminor))).FpExpr = uintptr(0)
	*(*TFrameBound)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)) = *(*TFrameBound)(unsafe.Pointer(&yylhsminor))
	goto _350
_335:
	;
	(*(*TFrameBound)(unsafe.Pointer(&yylhsminor))).FeType = int32((*(*TyyStackEntry)(unsafe.Pointer(yymsp))).Fmajor)
	(*(*TFrameBound)(unsafe.Pointer(&yylhsminor))).FpExpr = *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8))
	*(*TFrameBound)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)) = *(*TFrameBound)(unsafe.Pointer(&yylhsminor))
	goto _350
_336:
	;
	*(*Tu8)(unsafe.Pointer(yymsp + 1*24 + 8)) = uint8(0)
	goto _350
_337:
	;
	*(*Tu8)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)) = *(*Tu8)(unsafe.Pointer(yymsp + 8))
	goto _350
_339:
	;
_338:
	;
	*(*Tu8)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)) = uint8((*(*TyyStackEntry)(unsafe.Pointer(yymsp + uintptr(18446744073709551592)))).Fmajor)
	goto _350
_340:
	;
	*(*Tu8)(unsafe.Pointer(yymsp + 8)) = uint8((*(*TyyStackEntry)(unsafe.Pointer(yymsp))).Fmajor)
	goto _350
_341:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)) = *(*uintptr)(unsafe.Pointer(yymsp + 8))
	goto _350
_342:
	;
	if *(*uintptr)(unsafe.Pointer(yymsp + 8)) != 0 {
		(*TWindow)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(yymsp + 8)))).FpFilter = *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8))
	} else {
		_sqlite3ExprDelete(tls, unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb), *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)))
	}
	*(*uintptr)(unsafe.Pointer(&yylhsminor)) = *(*uintptr)(unsafe.Pointer(yymsp + 8))
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)) = *(*uintptr)(unsafe.Pointer(&yylhsminor))
	goto _350
_343:
	;
	*(*uintptr)(unsafe.Pointer(&yylhsminor)) = *(*uintptr)(unsafe.Pointer(yymsp + 8))
	*(*uintptr)(unsafe.Pointer(yymsp + 8)) = *(*uintptr)(unsafe.Pointer(&yylhsminor))
	goto _350
_344:
	;
	*(*uintptr)(unsafe.Pointer(&yylhsminor)) = _sqlite3DbMallocZero(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, uint64(144))
	if *(*uintptr)(unsafe.Pointer(&yylhsminor)) != 0 {
		(*TWindow)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(&yylhsminor)))).FeFrmType = uint8(TK_FILTER)
		(*TWindow)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(&yylhsminor)))).FpFilter = *(*uintptr)(unsafe.Pointer(yymsp + 8))
	} else {
		_sqlite3ExprDelete(tls, unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb), *(*uintptr)(unsafe.Pointer(yymsp + 8)))
	}
	*(*uintptr)(unsafe.Pointer(yymsp + 8)) = *(*uintptr)(unsafe.Pointer(&yylhsminor))
	goto _350
_345:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551544) + 8)) = *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8))
	goto _350
_346:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)) = _sqlite3DbMallocZero(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, uint64(144))
	if *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)) != 0 {
		(*TWindow)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8)))).FzName = _sqlite3DbStrNDup(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, *(*uintptr)(unsafe.Pointer(yymsp + 8)), uint64(*(*uint32)(unsafe.Pointer(yymsp + 8 + 8))))
	}
	goto _350
_347:
	;
	*(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551520) + 8)) = *(*uintptr)(unsafe.Pointer(yymsp + uintptr(18446744073709551592) + 8))
	goto _350
_348:
	;
	*(*uintptr)(unsafe.Pointer(&yylhsminor)) = _tokenExpr(tls, pParse, int32((*(*TyyStackEntry)(unsafe.Pointer(yymsp))).Fmajor), *(*TToken)(unsafe.Pointer(yymsp + 8)))
	_sqlite3DequoteNumber(tls, pParse, *(*uintptr)(unsafe.Pointer(&yylhsminor)))
	*(*uintptr)(unsafe.Pointer(yymsp + 8)) = *(*uintptr)(unsafe.Pointer(&yylhsminor))
	goto _350
_349:
	;
	goto _350
_350:
	;
	yygoto = int32(_yyRuleInfoLhs[yyruleno])
	yysize = int32(_yyRuleInfoNRhs[yyruleno])
	yyact = _yy_find_reduce_action(tls, (*(*TyyStackEntry)(unsafe.Pointer(yymsp + uintptr(yysize)*24))).Fstateno, uint16(yygoto))
	yymsp = yymsp + uintptr(yysize+1)*24
	(*TyyParser)(unsafe.Pointer(yypParser)).Fyytos = yymsp
	(*TyyStackEntry)(unsafe.Pointer(yymsp)).Fstateno = yyact
	(*TyyStackEntry)(unsafe.Pointer(yymsp)).Fmajor = uint16(yygoto)
	return yyact
}

func _generateWithRecursiveQuery(tls *libc.TLS, pParse uintptr, p uintptr, pDest unsafe.Pointer) {
	var addrBreak, addrCont, addrTop, eDest, i, iCurrent, iDistinct, iQueue, nCol, rc, regCurrent, regLimit, regOffset, v1 int32
	var apColl, pFirstRec, pKeyInfo, pKeyInfo1, pLimit, pOrderBy, pSetup, pSrc, v, v4 uintptr
	var destQueue TSelectDest
	pSrc = (*TSelect)(unsafe.Pointer(p)).FpSrc
	nCol = (*TExprList)(unsafe.Pointer((*TSelect)(unsafe.Pointer(p)).FpEList)).FnExpr
	v = (*TParse)(unsafe.Pointer(pParse)).FpVdbe
	iCurrent = 0
	iDistinct = 0
	eDest = int32(SRT_Fifo)
	if (*TSelect)(unsafe.Pointer(p)).FpWin != 0 {
		_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+20830, 0)
		return
	}
	if _sqlite3AuthCheck(tls, pParse, int32(SQLITE_RECURSIVE), uintptr(0), uintptr(0), uintptr(0)) != 0 {
		return
	}
	addrBreak = _sqlite3VdbeMakeLabel(tls, unsafe.Pointer(pParse))
	(*TSelect)(unsafe.Pointer(p)).FnSelectRow = int16(320)
	_computeLimitRegisters(tls, pParse, p, addrBreak)
	pLimit = (*TSelect)(unsafe.Pointer(p)).FpLimit
	regLimit = (*TSelect)(unsafe.Pointer(p)).FiLimit
	regOffset = (*TSelect)(unsafe.Pointer(p)).FiOffset
	(*TSelect)(unsafe.Pointer(p)).FpLimit = uintptr(0)
	v1 = int32(0)
	(*TSelect)(unsafe.Pointer(p)).FiOffset = v1
	(*TSelect)(unsafe.Pointer(p)).FiLimit = v1
	pOrderBy = (*TSelect)(unsafe.Pointer(p)).FpOrderBy
	i = 0
	for {
		if !(i < (*TSrcList)(unsafe.Pointer(pSrc)).FnSrc) {
			break
		}
		if int32(*(*uint32)(unsafe.Pointer(pSrc + 8 + uintptr(i)*80 + 24 + 4))&0x80>>7) != 0 {
			iCurrent = (*(*TSrcItem)(unsafe.Pointer(pSrc + 8 + uintptr(i)*80))).FiCursor
			break
		}
		goto _2
	_2:
		;
		i = i + 1
	}
	v4 = pParse + 56
	v1 = *(*int32)(unsafe.Pointer(v4))
	*(*int32)(unsafe.Pointer(v4)) = *(*int32)(unsafe.Pointer(v4)) + 1
	iQueue = v1
	if int32((*TSelect)(unsafe.Pointer(p)).Fop) == 135 {
		if pOrderBy != 0 {
			v1 = int32(SRT_DistQueue)
		} else {
			v1 = int32(SRT_DistFifo)
		}
		eDest = v1
		v4 = pParse + 56
		v1 = *(*int32)(unsafe.Pointer(v4))
		*(*int32)(unsafe.Pointer(v4)) = *(*int32)(unsafe.Pointer(v4)) + 1
		iDistinct = v1
	} else {
		if pOrderBy != 0 {
			v1 = int32(SRT_Queue)
		} else {
			v1 = int32(SRT_Fifo)
		}
		eDest = v1
	}
	_sqlite3SelectDestInit(tls, unsafe.Pointer(&destQueue), eDest, iQueue)
	v4 = pParse + 60
	*(*int32)(unsafe.Pointer(v4)) = *(*int32)(unsafe.Pointer(v4)) + 1
	v1 = *(*int32)(unsafe.Pointer(v4))
	regCurrent = v1
	_sqlite3VdbeAddOp3(tls, v, int32(OP_OpenPseudo), iCurrent, regCurrent, nCol)
	if pOrderBy != 0 {
		pKeyInfo = _multiSelectByMergeKeyInfo(tls, pParse, p, int32(1))
		_sqlite3VdbeAddOp4(tls, v, int32(OP_OpenEphemeral), iQueue, (*TExprList)(unsafe.Pointer(pOrderBy)).FnExpr+2, 0, pKeyInfo, -int32(9))
		destQueue.FpOrderBy = pOrderBy
	} else {
		_sqlite3VdbeAddOp2(tls, v, int32(OP_OpenEphemeral), iQueue, nCol)
	}
	if iDistinct != 0 {
		nCol = (*TExprList)(unsafe.Pointer((*TSelect)(unsafe.Pointer(p)).FpEList)).FnExpr
		pKeyInfo1 = _sqlite3KeyInfoAlloc(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, nCol, int32(1))
		if pKeyInfo1 != 0 {
			i = 0
			apColl = pKeyInfo1 + 32
			for {
				if !(i < nCol) {
					break
				}
				*(*uintptr)(unsafe.Pointer(apColl)) = _multiSelectCollSeq(tls, pParse, p, i)
				if uintptr(0) == *(*uintptr)(unsafe.Pointer(apColl)) {
					*(*uintptr)(unsafe.Pointer(apColl)) = (*Tsqlite3)(unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb)).FpDfltColl
				}
				goto _11
			_11:
				;
				i = i + 1
				apColl += 8
			}
			_sqlite3VdbeAddOp4(tls, v, int32(OP_OpenEphemeral), iDistinct, nCol, 0, pKeyInfo1, -int32(9))
		} else {
		}
	}
	(*TSelect)(unsafe.Pointer(p)).FpOrderBy = uintptr(0)
	pFirstRec = p
	for {
		if !(pFirstRec != 0) {
			break
		}
		if (*TSelect)(unsafe.Pointer(pFirstRec)).FselFlags&8 != 0 {
			_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+20879, 0)
			goto end_of_recursive_query
		}
		(*TSelect)(unsafe.Pointer(pFirstRec)).Fop = uint8(TK_ALL)
		if (*TSelect)(unsafe.Pointer((*TSelect)(unsafe.Pointer(pFirstRec)).FpPrior)).FselFlags&8192 == 0 {
			break
		}
		goto _12
	_12:
		;
		pFirstRec = (*TSelect)(unsafe.Pointer(pFirstRec)).FpPrior
	}
	pSetup = (*TSelect)(unsafe.Pointer(pFirstRec)).FpPrior
	(*TSelect)(unsafe.Pointer(pSetup)).FpNext = uintptr(0)
	_sqlite3VdbeExplain(tls, pParse, uint8(1), __ccgo_ts+20921, 0)
	rc = _sqlite3Select(tls, pParse, pSetup, unsafe.Pointer(&destQueue))
	(*TSelect)(unsafe.Pointer(pSetup)).FpNext = p
	if rc != 0 {
		goto end_of_recursive_query
	}
	addrTop = _sqlite3VdbeAddOp2(tls, v, int32(OP_Rewind), iQueue, addrBreak)
	_sqlite3VdbeAddOp1(tls, v, int32(OP_NullRow), iCurrent)
	if pOrderBy != 0 {
		_sqlite3VdbeAddOp3(tls, v, int32(OP_Column), iQueue, (*TExprList)(unsafe.Pointer(pOrderBy)).FnExpr+1, regCurrent)
	} else {
		_sqlite3VdbeAddOp2(tls, v, int32(OP_RowData), iQueue, regCurrent)
	}
	_sqlite3VdbeAddOp1(tls, v, int32(OP_Delete), iQueue)
	addrCont = _sqlite3VdbeMakeLabel(tls, unsafe.Pointer(pParse))
	_codeOffset(tls, v, regOffset, addrCont)
	_selectInnerLoop(tls, pParse, p, iCurrent, nil, nil, pDest, addrCont, addrBreak)
	if regLimit != 0 {
		_sqlite3VdbeAddOp2(tls, v, int32(OP_DecrJumpZero), regLimit, addrBreak)
	}
	_sqlite3VdbeResolveLabel(tls, v, addrCont)
	(*TSelect)(unsafe.Pointer(pFirstRec)).FpPrior = uintptr(0)
	_sqlite3VdbeExplain(tls, pParse, uint8(1), __ccgo_ts+20927, 0)
	_sqlite3Select(tls, pParse, p, unsafe.Pointer(&destQueue))
	(*TSelect)(unsafe.Pointer(pFirstRec)).FpPrior = pSetup
	_sqlite3VdbeGoto(tls, v, addrTop)
	_sqlite3VdbeResolveLabel(tls, v, addrBreak)
	goto end_of_recursive_query
end_of_recursive_query:
	;
	_sqlite3ExprListDelete(tls, unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb), (*TSelect)(unsafe.Pointer(p)).FpOrderBy)
	(*TSelect)(unsafe.Pointer(p)).FpOrderBy = pOrderBy
	(*TSelect)(unsafe.Pointer(p)).FpLimit = pLimit
	return
}

func _resolveCompoundOrderBy(tls *libc.TLS, pParse uintptr, pSelect uintptr) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var db, pDup, pE, pEList, pItem, pNew, pOrderBy, pParent uintptr
	var i, iCol, moreToDo int32
	moreToDo = int32(1)
	pOrderBy = (*TSelect)(unsafe.Pointer(pSelect)).FpOrderBy
	if pOrderBy == 0 {
		return 0
	}
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	if (*TExprList)(unsafe.Pointer(pOrderBy)).FnExpr > *(*int32)(unsafe.Pointer(db + 136 + 2*4)) {
		_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+7699, 0)
		return int32(1)
	}
	i = 0
	for {
		if !(i < (*TExprList)(unsafe.Pointer(pOrderBy)).FnExpr) {
			break
		}
		libc.SetBitFieldPtr16Uint32(pOrderBy+8+uintptr(i)*32+16+4, uint32(0), 2, 0x4)
		goto _1
	_1:
		;
		i = i + 1
	}
	(*TSelect)(unsafe.Pointer(pSelect)).FpNext = uintptr(0)
	for (*TSelect)(unsafe.Pointer(pSelect)).FpPrior != 0 {
		(*TSelect)(unsafe.Pointer((*TSelect)(unsafe.Pointer(pSelect)).FpPrior)).FpNext = pSelect
		pSelect = (*TSelect)(unsafe.Pointer(pSelect)).FpPrior
	}
	for pSelect != 0 && moreToDo != 0 {
		moreToDo = 0
		pEList = (*TSelect)(unsafe.Pointer(pSelect)).FpEList
		i = 0
		pItem = pOrderBy + 8
		for {
			if !(i < (*TExprList)(unsafe.Pointer(pOrderBy)).FnExpr) {
				break
			}
			iCol = -int32(1)
			if int32(uint32(*(*uint16)(unsafe.Pointer(pItem + 16 + 4))&0x4>>2)) != 0 {
				goto _2
			}
			pE = _sqlite3ExprSkipCollateAndLikely(tls, (*TExprList_item)(unsafe.Pointer(pItem)).FpExpr)
			if pE == 0 {
				goto _2
			}
			if _sqlite3ExprIsInteger(tls, pE, unsafe.Pointer(&iCol), uintptr(0), 0) != 0 {
				if iCol <= 0 || iCol > (*TExprList)(unsafe.Pointer(pEList)).FnExpr {
					_resolveOutOfRangeError(tls, pParse, __ccgo_ts+7733, i+1, (*TExprList)(unsafe.Pointer(pEList)).FnExpr, pE)
					return int32(1)
				}
			} else {
				iCol = _resolveAsName(tls, pParse, pEList, pE)
				if iCol == 0 {
					pDup = _sqlite3ExprDup(tls, db, pE, 0)
					if !((*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed != 0) {
						iCol = _resolveOrderByTermToExprList(tls, pParse, pSelect, pDup)
						if int32((*TParse)(unsafe.Pointer(pParse)).FeParseMode) >= 2 && iCol > 0 {
							_resolveOrderByTermToExprList(tls, pParse, pSelect, pE)
						}
					}
					_sqlite3ExprDelete(tls, unsafe.Pointer(db), pDup)
				}
			}
			if iCol > 0 {
				if !(int32((*TParse)(unsafe.Pointer(pParse)).FeParseMode) >= int32(2)) {
					pNew = _sqlite3ExprInt32(tls, db, iCol)
					if pNew == 0 {
						return int32(1)
					}
					if (*TExprList_item)(unsafe.Pointer(pItem)).FpExpr == pE {
						(*TExprList_item)(unsafe.Pointer(pItem)).FpExpr = pNew
					} else {
						pParent = (*TExprList_item)(unsafe.Pointer(pItem)).FpExpr
						for int32((*TExpr)(unsafe.Pointer((*TExpr)(unsafe.Pointer(pParent)).FpLeft)).Fop) == 114 {
							pParent = (*TExpr)(unsafe.Pointer(pParent)).FpLeft
						}
						(*TExpr)(unsafe.Pointer(pParent)).FpLeft = pNew
					}
					_sqlite3ExprDelete(tls, unsafe.Pointer(db), pE)
					(*(*struct {
						FiOrderByCol Tu16
						FiAlias      Tu16
					})(unsafe.Pointer(pItem + 24))).FiOrderByCol = uint16(iCol)
				}
				libc.SetBitFieldPtr16Uint32(pItem+16+4, uint32(1), 2, 0x4)
			} else {
				moreToDo = int32(1)
			}
			goto _2
		_2:
			;
			i = i + 1
			pItem += 32
		}
		pSelect = (*TSelect)(unsafe.Pointer(pSelect)).FpNext
	}
	i = 0
	for {
		if !(i < (*TExprList)(unsafe.Pointer(pOrderBy)).FnExpr) {
			break
		}
		if int32(uint32(*(*uint16)(unsafe.Pointer(pOrderBy + 8 + uintptr(i)*32 + 16 + 4))&0x4>>2)) == 0 {
			_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+7739, libc.VaList(bp+8, i+1))
			return int32(1)
		}
		goto _3
	_3:
		;
		i = i + 1
	}
	return 0
}

func _sqlite3DeleteFrom(tls *libc.TLS, pParse uintptr, pTabList uintptr, pWhere uintptr, pOrderBy uintptr, pLimit uintptr) {
	bp := tls.Alloc(80)
	defer tls.Free(80)
	var aToOpen, db, pIdx, pPk, pTab, pTrigger, pVTab, pWInfo, v, v3 uintptr
	var addrBypass, addrEphOpen, addrLoop, bComplex, count, eOnePass, i, iAddrOnce, iDataCur, iDb, iEphCur, iIdxCur, iKey, iPk, iRowSet, iTabCur, isView, memCnt, nIdx, rcauth, v1, v2 int32
	var nKey, nPk Ti16
	var wcf Tu16
	var _ [2]int32
	var _ TAuthContext
	var _ TNameContext
	iDataCur = 0
	iIdxCur = 0
	memCnt = 0
	aToOpen = uintptr(0)
	iPk = 0
	nPk = int16(1)
	iEphCur = 0
	iRowSet = 0
	addrBypass = 0
	addrLoop = 0
	addrEphOpen = 0
	*(*[16]byte)(unsafe.Pointer(bp)) = [16]byte{}
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	if (*TParse)(unsafe.Pointer(pParse)).FnErr != 0 {
		goto delete_from_cleanup
	}
	pTab = _sqlite3SrcListLookup(tls, pParse, pTabList)
	if pTab == 0 {
		goto delete_from_cleanup
	}
	pTrigger = _sqlite3TriggersExist(tls, pParse, pTab, int32(TK_DELETE), uintptr(0), nil)
	isView = libc.BoolInt32(int32((*TTable)(unsafe.Pointer(pTab)).FeTabType) == 2)
	bComplex = libc.BoolInt32(pTrigger != 0 || _sqlite3FkRequired(tls, pParse, pTab, uintptr(0), 0) != 0)
	if _sqlite3ViewGetColumnNames(tls, pParse, pTab) != 0 {
		goto delete_from_cleanup
	}
	if _sqlite3IsReadOnly(tls, pParse, pTab, pTrigger) != 0 {
		goto delete_from_cleanup
	}
	iDb = _sqlite3SchemaToIndex(tls, db, (*TTable)(unsafe.Pointer(pTab)).FpSchema)
	rcauth = _sqlite3AuthCheck(tls, pParse, int32(SQLITE_DELETE), (*TTable)(unsafe.Pointer(pTab)).FzName, uintptr(0), (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb)*32))).FzDbSName)
	if rcauth == 1 {
		goto delete_from_cleanup
	}
	v3 = pParse + 56
	v2 = *(*int32)(unsafe.Pointer(v3))
	*(*int32)(unsafe.Pointer(v3)) = *(*int32)(unsafe.Pointer(v3)) + 1
	v1 = v2
	(*(*TSrcItem)(unsafe.Pointer(pTabList + 8))).FiCursor = v1
	iTabCur = v1
	nIdx = 0
	pIdx = (*TTable)(unsafe.Pointer(pTab)).FpIndex
	for {
		if !(pIdx != 0) {
			break
		}
		(*TParse)(unsafe.Pointer(pParse)).FnTab = (*TParse)(unsafe.Pointer(pParse)).FnTab + 1
		goto _4
	_4:
		;
		pIdx = (*TIndex)(unsafe.Pointer(pIdx)).FpNext
		nIdx = nIdx + 1
	}
	if isView != 0 {
		_sqlite3AuthContextPush(tls, pParse, unsafe.Pointer(bp), (*TTable)(unsafe.Pointer(pTab)).FzName)
	}
	v = _sqlite3GetVdbe(tls, pParse)
	if v == 0 {
		goto delete_from_cleanup
	}
	if int32((*TParse)(unsafe.Pointer(pParse)).Fnested) == 0 {
		_sqlite3VdbeCountChanges(tls, v)
	}
	_sqlite3BeginWriteOperation(tls, pParse, bComplex, iDb)
	if isView != 0 {
		_sqlite3MaterializeView(tls, pParse, pTab, pWhere, pOrderBy, pLimit, iTabCur)
		v1 = iTabCur
		iIdxCur = v1
		iDataCur = v1
		pOrderBy = uintptr(0)
		pLimit = uintptr(0)
	}
	*(*[56]byte)(unsafe.Pointer(bp + 16)) = [56]byte{}
	(*(*TNameContext)(unsafe.Pointer(bp + 16))).FpParse = pParse
	(*(*TNameContext)(unsafe.Pointer(bp + 16))).FpSrcList = pTabList
	if _sqlite3ResolveExprNames(tls, bp+16, pWhere) != 0 {
		goto delete_from_cleanup
	}
	if (*Tsqlite3)(unsafe.Pointer(db)).Fflags&uint64(4294967296) != 0 && !((*TParse)(unsafe.Pointer(pParse)).Fnested != 0) && !((*TParse)(unsafe.Pointer(pParse)).FpTriggerTab != 0) && !(int32(Tbft(*(*uint16)(unsafe.Pointer(pParse + 40))&0x8>>3)) != 0) {
		v3 = pParse + 60
		*(*int32)(unsafe.Pointer(v3)) = *(*int32)(unsafe.Pointer(v3)) + 1
		v1 = *(*int32)(unsafe.Pointer(v3))
		memCnt = v1
		_sqlite3VdbeAddOp2(tls, v, int32(OP_Integer), 0, memCnt)
	}
	if rcauth == SQLITE_OK && pWhere == 0 && !(bComplex != 0) && !(int32((*TTable)(unsafe.Pointer(pTab)).FeTabType) == int32(1)) && (*Tsqlite3)(unsafe.Pointer(db)).FxPreUpdateCallback == 0 {
		_sqlite3TableLock(tls, pParse, iDb, (*TTable)(unsafe.Pointer(pTab)).Ftnum, uint8(1), (*TTable)(unsafe.Pointer(pTab)).FzName)
		if (*TTable)(unsafe.Pointer(pTab)).FtabFlags&128 == 0 {
			if memCnt != 0 {
				v1 = memCnt
			} else {
				v1 = -int32(1)
			}
			_sqlite3VdbeAddOp4(tls, v, int32(OP_Clear), int32((*TTable)(unsafe.Pointer(pTab)).Ftnum), iDb, v1, (*TTable)(unsafe.Pointer(pTab)).FzName, -int32(1))
		}
		pIdx = (*TTable)(unsafe.Pointer(pTab)).FpIndex
		for {
			if !(pIdx != 0) {
				break
			}
			if int32(uint32(*(*uint16)(unsafe.Pointer(pIdx + 100))&0x3>>0)) == 2 && !((*TTable)(unsafe.Pointer(pTab)).FtabFlags&uint32(128) == uint32(0)) {
				if memCnt != 0 {
					v1 = memCnt
				} else {
					v1 = -int32(1)
				}
				_sqlite3VdbeAddOp3(tls, v, int32(OP_Clear), int32((*TIndex)(unsafe.Pointer(pIdx)).Ftnum), iDb, v1)
			} else {
				_sqlite3VdbeAddOp2(tls, v, int32(OP_Clear), int32((*TIndex)(unsafe.Pointer(pIdx)).Ftnum), iDb)
			}
			goto _9
		_9:
			;
			pIdx = (*TIndex)(unsafe.Pointer(pIdx)).FpNext
		}
	} else {
		wcf = uint16(20)
		if (*(*TNameContext)(unsafe.Pointer(bp + 16))).FncFlags&64 != 0 {
			bComplex = int32(1)
		}
		if bComplex != 0 {
			v1 = 0
		} else {
			v1 = int32(WHERE_ONEPASS_MULTIROW)
		}
		wcf = uint16(int32(wcf) | v1)
		if (*TTable)(unsafe.Pointer(pTab)).FtabFlags&128 == 0 {
			pPk = uintptr(0)
			v3 = pParse + 60
			*(*int32)(unsafe.Pointer(v3)) = *(*int32)(unsafe.Pointer(v3)) + 1
			v1 = *(*int32)(unsafe.Pointer(v3))
			iRowSet = v1
			_sqlite3VdbeAddOp2(tls, v, int32(OP_Null), 0, iRowSet)
		} else {
			pPk = _sqlite3PrimaryKeyIndex(tls, pTab)
			nPk = int16((*TIndex)(unsafe.Pointer(pPk)).FnKeyCol)
			iPk = (*TParse)(unsafe.Pointer(pParse)).FnMem + 1
			*(*int32)(unsafe.Pointer(pParse + 60)) += int32(nPk)
			v3 = pParse + 56
			v1 = *(*int32)(unsafe.Pointer(v3))
			*(*int32)(unsafe.Pointer(v3)) = *(*int32)(unsafe.Pointer(v3)) + 1
			iEphCur = v1
			addrEphOpen = _sqlite3VdbeAddOp2(tls, v, int32(OP_OpenEphemeral), iEphCur, int32(nPk))
			_sqlite3VdbeSetP4KeyInfo(tls, pParse, pPk)
		}
		pWInfo = _sqlite3WhereBegin(tls, pParse, pTabList, pWhere, uintptr(0), uintptr(0), uintptr(0), wcf, iTabCur+1)
		if pWInfo == 0 {
			goto delete_from_cleanup
		}
		eOnePass = _sqlite3WhereOkOnePass(tls, pWInfo, bp+72)
		if eOnePass != 1 {
			_sqlite3MultiWrite(tls, pParse)
		}
		if _sqlite3WhereUsesDeferredSeek(tls, pWInfo) != 0 {
			_sqlite3VdbeAddOp1(tls, v, int32(OP_FinishSeek), iTabCur)
		}
		if memCnt != 0 {
			_sqlite3VdbeAddOp2(tls, v, int32(OP_AddImm), memCnt, int32(1))
		}
		if pPk != 0 {
			i = 0
			for {
				if !(i < int32(nPk)) {
					break
				}
				_sqlite3ExprCodeGetColumnOfTable(tls, v, pTab, iTabCur, int32(*(*Ti16)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pPk)).FaiColumn + uintptr(i)*2))), iPk+i)
				goto _16
			_16:
				;
				i = i + 1
			}
			iKey = iPk
		} else {
			v3 = pParse + 60
			*(*int32)(unsafe.Pointer(v3)) = *(*int32)(unsafe.Pointer(v3)) + 1
			v1 = *(*int32)(unsafe.Pointer(v3))
			iKey = v1
			_sqlite3ExprCodeGetColumnOfTable(tls, v, pTab, iTabCur, -int32(1), iKey)
		}
		if eOnePass != ONEPASS_OFF {
			nKey = nPk
			aToOpen = _sqlite3DbMallocRawNN(tls, db, uint64(nIdx+2))
			if aToOpen == 0 {
				_sqlite3WhereEnd(tls, pWInfo)
				goto delete_from_cleanup
			}
			libc.Xmemset(tls, aToOpen, int32(1), uint64(nIdx+1))
			*(*Tu8)(unsafe.Pointer(aToOpen + uintptr(nIdx+1))) = uint8(0)
			if (*(*[2]int32)(unsafe.Pointer(bp + 72)))[0] >= 0 {
				*(*Tu8)(unsafe.Pointer(aToOpen + uintptr((*(*[2]int32)(unsafe.Pointer(bp + 72)))[0]-iTabCur))) = uint8(0)
			}
			if (*(*[2]int32)(unsafe.Pointer(bp + 72)))[int32(1)] >= 0 {
				*(*Tu8)(unsafe.Pointer(aToOpen + uintptr((*(*[2]int32)(unsafe.Pointer(bp + 72)))[int32(1)]-iTabCur))) = uint8(0)
			}
			if addrEphOpen != 0 {
				_sqlite3VdbeChangeToNoop(tls, v, addrEphOpen)
			}
			addrBypass = _sqlite3VdbeMakeLabel(tls, unsafe.Pointer(pParse))
		} else {
			if pPk != 0 {
				v3 = pParse + 60
				*(*int32)(unsafe.Pointer(v3)) = *(*int32)(unsafe.Pointer(v3)) + 1
				v1 = *(*int32)(unsafe.Pointer(v3))
				iKey = v1
				nKey = 0
				_sqlite3VdbeAddOp4(tls, v, int32(OP_MakeRecord), iPk, int32(nPk), iKey, _sqlite3IndexAffinityStr(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, pPk), int32(nPk))
				_sqlite3VdbeAddOp4Int(tls, v, int32(OP_IdxInsert), iEphCur, iKey, iPk, int32(nPk))
			} else {
				nKey = int16(1)
				_sqlite3VdbeAddOp2(tls, v, int32(OP_RowSetAdd), iRowSet, iKey)
			}
			_sqlite3WhereEnd(tls, pWInfo)
		}
		if !(isView != 0) {
			iAddrOnce = 0
			if eOnePass == 2 {
				iAddrOnce = _sqlite3VdbeAddOp0(tls, v, int32(OP_Once))
			}
			_sqlite3OpenTableAndIndices(tls, pParse, pTab, int32(OP_OpenWrite), uint8(OPFLAG_FORDELETE), iTabCur, aToOpen, unsafe.Pointer(&iDataCur), unsafe.Pointer(&iIdxCur))
			if eOnePass == 2 {
				_sqlite3VdbeJumpHereOrPopInst(tls, v, iAddrOnce)
			}
		}
		if eOnePass != ONEPASS_OFF {
			if !(int32((*TTable)(unsafe.Pointer(pTab)).FeTabType) == int32(1)) && *(*Tu8)(unsafe.Pointer(aToOpen + uintptr(iDataCur-iTabCur))) != 0 {
				_sqlite3VdbeAddOp4Int(tls, v, int32(OP_NotFound), iDataCur, addrBypass, iKey, int32(nKey))
			}
		} else {
			if pPk != 0 {
				addrLoop = _sqlite3VdbeAddOp1(tls, v, int32(OP_Rewind), iEphCur)
				if int32((*TTable)(unsafe.Pointer(pTab)).FeTabType) == 1 {
					_sqlite3VdbeAddOp3(tls, v, int32(OP_Column), iEphCur, 0, iKey)
				} else {
					_sqlite3VdbeAddOp2(tls, v, int32(OP_RowData), iEphCur, iKey)
				}
			} else {
				addrLoop = _sqlite3VdbeAddOp3(tls, v, int32(OP_RowSetRead), iRowSet, 0, iKey)
			}
		}
		if int32((*TTable)(unsafe.Pointer(pTab)).FeTabType) == 1 {
			pVTab = _sqlite3GetVTable(tls, db, pTab)
			_sqlite3VtabMakeWritable(tls, pParse, pTab)
			_sqlite3MayAbort(tls, pParse)
			if eOnePass == 1 {
				_sqlite3VdbeAddOp1(tls, v, int32(OP_Close), iTabCur)
				if (*TParse)(unsafe.Pointer(pParse)).FpToplevel == 0 {
					(*TParse)(unsafe.Pointer(pParse)).FisMultiWrite = uint8(0)
				}
			}
			_sqlite3VdbeAddOp4(tls, v, int32(OP_VUpdate), 0, int32(1), iKey, pVTab, -int32(12))
			_sqlite3VdbeChangeP5(tls, v, uint16(OE_Abort))
		} else {
			count = libc.BoolInt32(int32((*TParse)(unsafe.Pointer(pParse)).Fnested) == 0)
			_sqlite3GenerateRowDelete(tls, pParse, pTab, pTrigger, iDataCur, iIdxCur, iKey, nKey, uint8(count), uint8(OE_Default), uint8(eOnePass), (*(*[2]int32)(unsafe.Pointer(bp + 72)))[int32(1)])
		}
		if eOnePass != ONEPASS_OFF {
			_sqlite3VdbeResolveLabel(tls, v, addrBypass)
			_sqlite3WhereEnd(tls, pWInfo)
		} else {
			if pPk != 0 {
				_sqlite3VdbeAddOp2(tls, v, int32(OP_Next), iEphCur, addrLoop+1)
				_sqlite3VdbeJumpHere(tls, v, addrLoop)
			} else {
				_sqlite3VdbeGoto(tls, v, addrLoop)
				_sqlite3VdbeJumpHere(tls, v, addrLoop)
			}
		}
	}
	if int32((*TParse)(unsafe.Pointer(pParse)).Fnested) == 0 && (*TParse)(unsafe.Pointer(pParse)).FpTriggerTab == 0 {
		_sqlite3AutoincrementEnd(tls, pParse)
	}
	if memCnt != 0 {
		_sqlite3CodeChangeCount(tls, v, memCnt, __ccgo_ts+16558)
	}
	goto delete_from_cleanup
delete_from_cleanup:
	;
	_sqlite3AuthContextPop(tls, unsafe.Pointer(bp))
	_sqlite3SrcListDelete(tls, unsafe.Pointer(db), pTabList)
	_sqlite3ExprDelete(tls, unsafe.Pointer(db), pWhere)
	if aToOpen != 0 {
		_sqlite3DbNNFreeNN(tls, unsafe.Pointer(db), aToOpen)
	}
	return
}

func _sqlite3GenerateConstraintChecks(tls *libc.TLS, pParse uintptr, pTab uintptr, aRegIdx uintptr, iDataCur int32, iIdxCur int32, regNewData int32, regOldData int32, pkChng Tu8, overrideError Tu8, ignoreDest int32, pbMayReplace unsafe.Pointer, aiChng uintptr, pUpsert uintptr) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var addr1, addrBypass, addrConflictCk, addrJump, addrRecheck, addrRowidOk, addrUniqueOk, allOk, b2ndPass, i, iField, iReg, iThisCur, ipkBottom, ipkTop, isGenerated, ix, jj, lblRecheckOk, nCol, nConflictCk, nGenerated, nIdx, nPkField, nReplaceTrig, nSeenReplace, onError, op, p2, regCmp, regIdx, regR, regRec, regTrigCnt, seenReplace, upsertIpkDelay, upsertIpkReturn, x, x1, v2 int32
	var bAffinityDone, isUpdate Tu8
	var bUsed, db, p4, pCheck, pCol, pCopy, pExpr, pIdx, pPk, pTerm, pTrigger, pUpsertClause, v, zMsg, zName, zP4, v9 uintptr
	var nByte Tu64
	var sIdxIter TIndexIterator
	var x2 TVdbeOp
	pPk = uintptr(0)
	seenReplace = 0
	pUpsertClause = uintptr(0)
	bAffinityDone = uint8(0)
	upsertIpkReturn = 0
	upsertIpkDelay = 0
	ipkTop = 0
	ipkBottom = 0
	addrRecheck = 0
	lblRecheckOk = 0
	nReplaceTrig = 0
	isUpdate = libc.BoolUint8(regOldData != 0)
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	v = (*TParse)(unsafe.Pointer(pParse)).FpVdbe
	nCol = int32((*TTable)(unsafe.Pointer(pTab)).FnCol)
	if (*TTable)(unsafe.Pointer(pTab)).FtabFlags&128 == 0 {
		pPk = uintptr(0)
		nPkField = int32(1)
	} else {
		pPk = _sqlite3PrimaryKeyIndex(tls, pTab)
		nPkField = int32((*TIndex)(unsafe.Pointer(pPk)).FnKeyCol)
	}
	if (*TTable)(unsafe.Pointer(pTab)).FtabFlags&2048 != 0 {
		b2ndPass = 0
		nSeenReplace = 0
		nGenerated = 0
		for int32(1) != 0 {
			i = 0
			for {
				if !(i < nCol) {
					break
				}
				pCol = (*TTable)(unsafe.Pointer(pTab)).FaCol + uintptr(i)*16
				onError = int32(uint32(*(*uint8)(unsafe.Pointer(pCol + 8)) & 0xf >> 0))
				if onError == OE_None {
					goto _1
				}
				if i == int32((*TTable)(unsafe.Pointer(pTab)).FiPKey) {
					goto _1
				}
				isGenerated = int32((*TColumn)(unsafe.Pointer(pCol)).FcolFlags) & 96
				if isGenerated != 0 && !(b2ndPass != 0) {
					nGenerated = nGenerated + 1
					goto _1
				}
				if aiChng != 0 && *(*int32)(unsafe.Pointer(aiChng + uintptr(i)*4)) < 0 && !(isGenerated != 0) {
					goto _1
				}
				if int32(overrideError) != 11 {
					onError = int32(overrideError)
				} else {
					if onError == 11 {
						onError = int32(OE_Abort)
					}
				}
				if onError == 5 {
					if b2ndPass != 0 || int32((*TColumn)(unsafe.Pointer(pCol)).FiDflt) == 0 {
						onError = int32(OE_Abort)
					} else {
					}
				} else {
					if b2ndPass != 0 && !(isGenerated != 0) {
						goto _1
					}
				}
				iReg = int32(_sqlite3TableColumnToStorage(tls, pTab, int16(i))) + regNewData + 1
				switch onError {
				case int32(OE_Replace):
					addr1 = _sqlite3VdbeAddOp1(tls, v, int32(OP_NotNull), iReg)
					nSeenReplace = nSeenReplace + 1
					_sqlite3ExprCodeCopy(tls, pParse, _sqlite3ColumnExprAuth(tls, pTab, pCol, pParse), iReg)
					_sqlite3VdbeJumpHere(tls, v, addr1)
				case int32(OE_Abort):
					_sqlite3MayAbort(tls, pParse)
					fallthrough
				case int32(OE_Rollback):
					fallthrough
				case int32(OE_Fail):
					zMsg = _sqlite3MPrintf(tls, db, __ccgo_ts+13747, libc.VaList(bp+8, (*TTable)(unsafe.Pointer(pTab)).FzName, (*TColumn)(unsafe.Pointer(pCol)).FzCnName))
					_sqlite3VdbeAddOp3(tls, v, int32(OP_HaltIfNull), int32(1299), onError, iReg)
					_sqlite3VdbeAppendP4(tls, v, zMsg, -int32(7))
					_sqlite3VdbeChangeP5(tls, v, uint16(P5_ConstraintNotNull))
				default:
					_sqlite3VdbeAddOp2(tls, v, int32(OP_IsNull), iReg, ignoreDest)
					break
				}
				goto _1
			_1:
				;
				i = i + 1
			}
			if nGenerated == 0 && nSeenReplace == 0 {
				break
			}
			if b2ndPass != 0 {
				break
			}
			b2ndPass = int32(1)
			if nSeenReplace > 0 && (*TTable)(unsafe.Pointer(pTab)).FtabFlags&96 != 0 {
				_sqlite3ComputeGeneratedColumns(tls, pParse, regNewData+1, pTab)
			}
		}
	}
	if (*TTable)(unsafe.Pointer(pTab)).FpCheck != 0 && (*Tsqlite3)(unsafe.Pointer(db)).Fflags&512 == 0 {
		pCheck = (*TTable)(unsafe.Pointer(pTab)).FpCheck
		(*TParse)(unsafe.Pointer(pParse)).FiSelfTab = -(regNewData + 1)
		if int32(overrideError) != 11 {
			v2 = int32(overrideError)
		} else {
			v2 = int32(OE_Abort)
		}
		onError = v2
		i = 0
		for {
			if !(i < (*TExprList)(unsafe.Pointer(pCheck)).FnExpr) {
				break
			}
			pExpr = (*(*TExprList_item)(unsafe.Pointer(pCheck + 8 + uintptr(i)*32))).FpExpr
			if aiChng != 0 && !(_sqlite3ExprReferencesUpdatedColumn(tls, pExpr, aiChng, int32(pkChng)) != 0) {
				goto _3
			}
			if int32(bAffinityDone) == 0 {
				_sqlite3TableAffinity(tls, v, pTab, regNewData+1)
				bAffinityDone = uint8(1)
			}
			allOk = _sqlite3VdbeMakeLabel(tls, unsafe.Pointer(pParse))
			pCopy = _sqlite3ExprDup(tls, db, pExpr, 0)
			if !((*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed != 0) {
				_sqlite3ExprIfTrue(tls, pParse, pCopy, allOk, int32(SQLITE_JUMPIFNULL))
			}
			_sqlite3ExprDelete(tls, unsafe.Pointer(db), pCopy)
			if onError == 4 {
				_sqlite3VdbeGoto(tls, v, ignoreDest)
			} else {
				zName = (*(*TExprList_item)(unsafe.Pointer(pCheck + 8 + uintptr(i)*32))).FzEName
				if onError == 5 {
					onError = int32(OE_Abort)
				}
				_sqlite3HaltConstraint(tls, pParse, int32(275), onError, zName, P4_TRANSIENT, uint8(P5_ConstraintCheck))
			}
			_sqlite3VdbeResolveLabel(tls, v, allOk)
			goto _3
		_3:
			;
			i = i + 1
		}
		(*TParse)(unsafe.Pointer(pParse)).FiSelfTab = 0
	}
	sIdxIter.FeType = 0
	sIdxIter.Fi = 0
	*(*uintptr)(unsafe.Add(unsafe.Pointer(&sIdxIter.Fu), 8)) = uintptr(0)
	*(*uintptr)(unsafe.Add(unsafe.Pointer(&sIdxIter.Fu), 0)) = (*TTable)(unsafe.Pointer(pTab)).FpIndex
	if pUpsert != 0 {
		if (*TUpsert)(unsafe.Pointer(pUpsert)).FpUpsertTarget == 0 {
			if int32((*TUpsert)(unsafe.Pointer(pUpsert)).FisDoUpdate) == 0 {
				overrideError = uint8(OE_Ignore)
				pUpsert = uintptr(0)
			} else {
				overrideError = uint8(OE_Update)
			}
		} else {
			if (*TTable)(unsafe.Pointer(pTab)).FpIndex != 0 {
				nIdx = 0
				pIdx = (*TTable)(unsafe.Pointer(pTab)).FpIndex
				for {
					if !(pIdx != 0) {
						break
					}
					goto _4
				_4:
					;
					pIdx = (*TIndex)(unsafe.Pointer(pIdx)).FpNext
					nIdx = nIdx + 1
				}
				sIdxIter.FeType = int32(1)
				*(*int32)(unsafe.Add(unsafe.Pointer(&sIdxIter.Fu), 0)) = nIdx
				nByte = uint64(uint64(17)*uint64(nIdx) + uint64(nIdx))
				*(*uintptr)(unsafe.Add(unsafe.Pointer(&sIdxIter.Fu), 8)) = _sqlite3DbMallocZero(tls, db, nByte)
				if *(*uintptr)(unsafe.Add(unsafe.Pointer(&sIdxIter.Fu), 8)) == 0 {
					return
				}
				bUsed = *(*uintptr)(unsafe.Add(unsafe.Pointer(&sIdxIter.Fu), 8)) + uintptr(nIdx)*16
				(*TUpsert)(unsafe.Pointer(pUpsert)).FpToFree = *(*uintptr)(unsafe.Add(unsafe.Pointer(&sIdxIter.Fu), 8))
				i = 0
				pTerm = pUpsert
				for {
					if !(pTerm != 0) {
						break
					}
					if (*TUpsert)(unsafe.Pointer(pTerm)).FpUpsertTarget == 0 {
						break
					}
					if (*TUpsert)(unsafe.Pointer(pTerm)).FpUpsertIdx == 0 {
						goto _5
					}
					jj = 0
					pIdx = (*TTable)(unsafe.Pointer(pTab)).FpIndex
					for pIdx != 0 && pIdx != (*TUpsert)(unsafe.Pointer(pTerm)).FpUpsertIdx {
						pIdx = (*TIndex)(unsafe.Pointer(pIdx)).FpNext
						jj = jj + 1
					}
					if *(*Tu8)(unsafe.Pointer(bUsed + uintptr(jj))) != 0 {
						goto _5
					}
					*(*Tu8)(unsafe.Pointer(bUsed + uintptr(jj))) = uint8(1)
					(*(*TIndexListTerm)(unsafe.Pointer(*(*uintptr)(unsafe.Add(unsafe.Pointer(&sIdxIter.Fu), 8)) + uintptr(i)*16))).Fp = pIdx
					(*(*TIndexListTerm)(unsafe.Pointer(*(*uintptr)(unsafe.Add(unsafe.Pointer(&sIdxIter.Fu), 8)) + uintptr(i)*16))).Fix = jj
					i = i + 1
					goto _5
				_5:
					;
					pTerm = (*TUpsert)(unsafe.Pointer(pTerm)).FpNextUpsert
				}
				jj = 0
				pIdx = (*TTable)(unsafe.Pointer(pTab)).FpIndex
				for {
					if !(pIdx != 0) {
						break
					}
					if *(*Tu8)(unsafe.Pointer(bUsed + uintptr(jj))) != 0 {
						goto _6
					}
					(*(*TIndexListTerm)(unsafe.Pointer(*(*uintptr)(unsafe.Add(unsafe.Pointer(&sIdxIter.Fu), 8)) + uintptr(i)*16))).Fp = pIdx
					(*(*TIndexListTerm)(unsafe.Pointer(*(*uintptr)(unsafe.Add(unsafe.Pointer(&sIdxIter.Fu), 8)) + uintptr(i)*16))).Fix = jj
					i = i + 1
					goto _6
				_6:
					;
					pIdx = (*TIndex)(unsafe.Pointer(pIdx)).FpNext
					jj = jj + 1
				}
			}
		}
	}
	if (*Tsqlite3)(unsafe.Pointer(db)).Fflags&uint64(24576) == 0 {
		pTrigger = uintptr(0)
		regTrigCnt = 0
	} else {
		if (*Tsqlite3)(unsafe.Pointer(db)).Fflags&8192 != 0 {
			pTrigger = _sqlite3TriggersExist(tls, pParse, pTab, int32(TK_DELETE), uintptr(0), nil)
			regTrigCnt = libc.BoolInt32(pTrigger != 0 || _sqlite3FkRequired(tls, pParse, pTab, uintptr(0), 0) != 0)
		} else {
			pTrigger = uintptr(0)
			regTrigCnt = _sqlite3FkRequired(tls, pParse, pTab, uintptr(0), 0)
		}
		if regTrigCnt != 0 {
			if int32(overrideError) != 5 {
				if int32(overrideError) != 11 {
					regTrigCnt = 0
				} else {
					if int32(pkChng) == 0 || pPk != 0 || int32((*TTable)(unsafe.Pointer(pTab)).FkeyConf) != 5 {
						pIdx = (*TTable)(unsafe.Pointer(pTab)).FpIndex
						for {
							if !(pIdx != 0) {
								break
							}
							if int32((*TIndex)(unsafe.Pointer(pIdx)).FonError) == 5 {
								break
							}
							goto _7
						_7:
							;
							pIdx = (*TIndex)(unsafe.Pointer(pIdx)).FpNext
						}
						if pIdx == 0 {
							regTrigCnt = 0
						}
					}
				}
			}
		}
		if regTrigCnt != 0 {
			v9 = pParse + 60
			*(*int32)(unsafe.Pointer(v9)) = *(*int32)(unsafe.Pointer(v9)) + 1
			v2 = *(*int32)(unsafe.Pointer(v9))
			regTrigCnt = v2
			_sqlite3VdbeAddOp2(tls, v, int32(OP_Integer), 0, regTrigCnt)
			lblRecheckOk = _sqlite3VdbeMakeLabel(tls, unsafe.Pointer(pParse))
			addrRecheck = lblRecheckOk
		}
	}
	if pkChng != 0 && pPk == 0 {
		addrRowidOk = _sqlite3VdbeMakeLabel(tls, unsafe.Pointer(pParse))
		onError = int32((*TTable)(unsafe.Pointer(pTab)).FkeyConf)
		if int32(overrideError) != 11 {
			onError = int32(overrideError)
		} else {
			if onError == 11 {
				onError = int32(OE_Abort)
			}
		}
		if pUpsert != 0 {
			pUpsertClause = _sqlite3UpsertOfIndex(tls, pUpsert, uintptr(0))
			if pUpsertClause != 0 {
				if int32((*TUpsert)(unsafe.Pointer(pUpsertClause)).FisDoUpdate) == 0 {
					onError = int32(OE_Ignore)
				} else {
					onError = int32(OE_Update)
				}
			}
			if pUpsertClause != pUpsert {
				upsertIpkDelay = _sqlite3VdbeAddOp0(tls, v, int32(OP_Goto))
			}
		}
		if onError == 5 && onError != int32(overrideError) && (*TTable)(unsafe.Pointer(pTab)).FpIndex != 0 {
			if upsertIpkDelay != 0 {
				ipkTop = upsertIpkDelay + 1
				upsertIpkDelay = 0
			} else {
				ipkTop = _sqlite3VdbeAddOp0(tls, v, int32(OP_Goto)) + 1
			}
		}
		if isUpdate != 0 {
			_sqlite3VdbeAddOp3(tls, v, int32(OP_Eq), regNewData, addrRowidOk, regOldData)
			_sqlite3VdbeChangeP5(tls, v, uint16(SQLITE_NOTNULL))
		}
		_sqlite3VdbeAddOp3(tls, v, int32(OP_NotExists), iDataCur, addrRowidOk, regNewData)
		switch onError {
		default:
			onError = int32(OE_Abort)
			fallthrough
		case int32(OE_Rollback):
			fallthrough
		case int32(OE_Abort):
			fallthrough
		case int32(OE_Fail):
			_sqlite3RowidConstraint(tls, pParse, onError, pTab)
		case int32(OE_Replace):
			if regTrigCnt != 0 {
				_sqlite3MultiWrite(tls, pParse)
				_sqlite3GenerateRowDelete(tls, pParse, pTab, pTrigger, iDataCur, iIdxCur, regNewData, int16(1), uint8(0), uint8(OE_Replace), uint8(1), -int32(1))
				_sqlite3VdbeAddOp2(tls, v, int32(OP_AddImm), regTrigCnt, int32(1))
				nReplaceTrig = nReplaceTrig + 1
			} else {
				_sqlite3VdbeAddOp2(tls, v, int32(OP_Delete), iDataCur, int32(OPFLAG_ISNOOP))
				_sqlite3VdbeAppendP4(tls, v, pTab, -int32(5))
				if (*TTable)(unsafe.Pointer(pTab)).FpIndex != 0 {
					_sqlite3MultiWrite(tls, pParse)
					_sqlite3GenerateRowIndexDelete(tls, pParse, pTab, iDataCur, iIdxCur, uintptr(0), -int32(1))
				}
			}
			seenReplace = int32(1)
		case int32(OE_Update):
			_sqlite3UpsertDoUpdate(tls, pParse, pUpsert, pTab, uintptr(0), iDataCur)
			fallthrough
		case int32(OE_Ignore):
			_sqlite3VdbeGoto(tls, v, ignoreDest)
			break
		}
		_sqlite3VdbeResolveLabel(tls, v, addrRowidOk)
		if ipkTop != 0 {
			ipkBottom = _sqlite3VdbeAddOp0(tls, v, int32(OP_Goto))
			_sqlite3VdbeJumpHere(tls, v, ipkTop-1)
		} else {
			if pUpsert != 0 && pUpsertClause != pUpsert {
				upsertIpkReturn = _sqlite3VdbeAddOp0(tls, v, int32(OP_Goto))
			}
		}
	}
	pIdx = _indexIteratorFirst(tls, unsafe.Pointer(&sIdxIter), unsafe.Pointer(&ix))
	for {
		if !(pIdx != 0) {
			break
		}
		if *(*int32)(unsafe.Pointer(aRegIdx + uintptr(ix)*4)) == 0 {
			goto _10
		}
		if pUpsert != 0 {
			pUpsertClause = _sqlite3UpsertOfIndex(tls, pUpsert, pIdx)
			if upsertIpkDelay != 0 && pUpsertClause == pUpsert {
				_sqlite3VdbeJumpHere(tls, v, upsertIpkDelay)
			}
		}
		addrUniqueOk = _sqlite3VdbeMakeLabel(tls, unsafe.Pointer(pParse))
		if int32(bAffinityDone) == 0 {
			_sqlite3TableAffinity(tls, v, pTab, regNewData+1)
			bAffinityDone = uint8(1)
		}
		iThisCur = iIdxCur + ix
		if (*TIndex)(unsafe.Pointer(pIdx)).FpPartIdxWhere != 0 {
			_sqlite3VdbeAddOp2(tls, v, int32(OP_Null), 0, *(*int32)(unsafe.Pointer(aRegIdx + uintptr(ix)*4)))
			(*TParse)(unsafe.Pointer(pParse)).FiSelfTab = -(regNewData + 1)
			_sqlite3ExprIfFalseDup(tls, pParse, (*TIndex)(unsafe.Pointer(pIdx)).FpPartIdxWhere, addrUniqueOk, int32(SQLITE_JUMPIFNULL))
			(*TParse)(unsafe.Pointer(pParse)).FiSelfTab = 0
		}
		regIdx = *(*int32)(unsafe.Pointer(aRegIdx + uintptr(ix)*4)) + 1
		i = 0
		for {
			if !(i < int32((*TIndex)(unsafe.Pointer(pIdx)).FnColumn)) {
				break
			}
			iField = int32(*(*Ti16)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FaiColumn + uintptr(i)*2)))
			if iField == -int32(2) {
				(*TParse)(unsafe.Pointer(pParse)).FiSelfTab = -(regNewData + 1)
				_sqlite3ExprCodeCopy(tls, pParse, (*(*TExprList_item)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FaColExpr + 8 + uintptr(i)*32))).FpExpr, regIdx+i)
				(*TParse)(unsafe.Pointer(pParse)).FiSelfTab = 0
			} else {
				if iField == -int32(1) || iField == int32((*TTable)(unsafe.Pointer(pTab)).FiPKey) {
					x = regNewData
					_sqlite3VdbeAddOp2(tls, v, int32(OP_IntCopy), x, regIdx+i)
				} else {
					x = int32(_sqlite3TableColumnToStorage(tls, pTab, int16(iField))) + regNewData + 1
					_sqlite3VdbeAddOp2(tls, v, int32(OP_SCopy), x, regIdx+i)
				}
			}
			goto _11
		_11:
			;
			i = i + 1
		}
		_sqlite3VdbeAddOp3(tls, v, int32(OP_MakeRecord), regIdx, int32((*TIndex)(unsafe.Pointer(pIdx)).FnColumn), *(*int32)(unsafe.Pointer(aRegIdx + uintptr(ix)*4)))
		if isUpdate != 0 && pPk == pIdx && int32(pkChng) == 0 {
			_sqlite3VdbeResolveLabel(tls, v, addrUniqueOk)
			goto _10
		}
		onError = int32((*TIndex)(unsafe.Pointer(pIdx)).FonError)
		if onError == OE_None {
			_sqlite3VdbeResolveLabel(tls, v, addrUniqueOk)
			goto _10
		}
		if int32(overrideError) != 11 {
			onError = int32(overrideError)
		} else {
			if onError == 11 {
				onError = int32(OE_Abort)
			}
		}
		if pUpsertClause != 0 {
			if int32((*TUpsert)(unsafe.Pointer(pUpsertClause)).FisDoUpdate) == 0 {
				onError = int32(OE_Ignore)
			} else {
				onError = int32(OE_Update)
			}
		}
		addrConflictCk = _sqlite3VdbeAddOp4Int(tls, v, int32(OP_NoConflict), iThisCur, addrUniqueOk, regIdx, int32((*TIndex)(unsafe.Pointer(pIdx)).FnKeyCol))
		if pIdx == pPk {
			v2 = regIdx
		} else {
			v2 = _sqlite3GetTempRange(tls, pParse, nPkField)
		}
		regR = v2
		if isUpdate != 0 || onError == 5 {
			if (*TTable)(unsafe.Pointer(pTab)).FtabFlags&128 == 0 {
				_sqlite3VdbeAddOp2(tls, v, int32(OP_IdxRowid), iThisCur, regR)
				if isUpdate != 0 {
					_sqlite3VdbeAddOp3(tls, v, int32(OP_Eq), regR, addrUniqueOk, regOldData)
					_sqlite3VdbeChangeP5(tls, v, uint16(SQLITE_NOTNULL))
				}
			} else {
				if pIdx != pPk {
					i = 0
					for {
						if !(i < int32((*TIndex)(unsafe.Pointer(pPk)).FnKeyCol)) {
							break
						}
						x1 = _sqlite3TableColumnToIndex(tls, pIdx, int32(*(*Ti16)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pPk)).FaiColumn + uintptr(i)*2))))
						_sqlite3VdbeAddOp3(tls, v, int32(OP_Column), iThisCur, x1, regR+i)
						goto _13
					_13:
						;
						i = i + 1
					}
				}
				if isUpdate != 0 {
					addrJump = _sqlite3VdbeCurrentAddr(tls, v) + int32((*TIndex)(unsafe.Pointer(pPk)).FnKeyCol)
					op = int32(OP_Ne)
					if int32(uint32(*(*uint16)(unsafe.Pointer(pIdx + 100))&0x3>>0)) == 2 {
						v2 = regIdx
					} else {
						v2 = regR
					}
					regCmp = v2
					i = 0
					for {
						if !(i < int32((*TIndex)(unsafe.Pointer(pPk)).FnKeyCol)) {
							break
						}
						p4 = _sqlite3LocateCollSeq(tls, pParse, *(*uintptr)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pPk)).FazColl + uintptr(i)*8)))
						x1 = int32(*(*Ti16)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pPk)).FaiColumn + uintptr(i)*2)))
						if i == int32((*TIndex)(unsafe.Pointer(pPk)).FnKeyCol)-1 {
							addrJump = addrUniqueOk
							op = int32(OP_Eq)
						}
						x1 = int32(_sqlite3TableColumnToStorage(tls, pTab, int16(x1)))
						_sqlite3VdbeAddOp4(tls, v, op, regOldData+1+x1, addrJump, regCmp+i, p4, -int32(2))
						_sqlite3VdbeChangeP5(tls, v, uint16(SQLITE_NOTNULL))
						goto _15
					_15:
						;
						i = i + 1
					}
				}
			}
		}
		nConflictCk = _sqlite3VdbeCurrentAddr(tls, v) - addrConflictCk
		switch onError {
		case int32(OE_Rollback):
			fallthrough
		case int32(OE_Abort):
			fallthrough
		case int32(OE_Fail):
			_sqlite3UniqueConstraint(tls, pParse, onError, pIdx)
		case int32(OE_Update):
			_sqlite3UpsertDoUpdate(tls, pParse, pUpsert, pTab, pIdx, iIdxCur+ix)
			fallthrough
		case int32(OE_Ignore):
			_sqlite3VdbeGoto(tls, v, ignoreDest)
		default:
			if regTrigCnt != 0 {
				_sqlite3MultiWrite(tls, pParse)
				nReplaceTrig = nReplaceTrig + 1
			}
			if pTrigger != 0 && isUpdate != 0 {
				_sqlite3VdbeAddOp1(tls, v, int32(OP_CursorLock), iDataCur)
			}
			if pIdx == pPk {
				v2 = int32(ONEPASS_SINGLE)
			} else {
				v2 = ONEPASS_OFF
			}
			_sqlite3GenerateRowDelete(tls, pParse, pTab, pTrigger, iDataCur, iIdxCur, regR, int16(nPkField), uint8(0), uint8(OE_Replace), uint8(v2), iThisCur)
			if pTrigger != 0 && isUpdate != 0 {
				_sqlite3VdbeAddOp1(tls, v, int32(OP_CursorUnlock), iDataCur)
			}
			seenReplace = int32(1)
			break
		}
		if regTrigCnt != 0 {
			_sqlite3VdbeAddOp2(tls, v, int32(OP_AddImm), regTrigCnt, int32(1))
			addrBypass = _sqlite3VdbeAddOp0(tls, v, int32(OP_Goto))
			_sqlite3VdbeResolveLabel(tls, v, lblRecheckOk)
			lblRecheckOk = _sqlite3VdbeMakeLabel(tls, unsafe.Pointer(pParse))
			if (*TIndex)(unsafe.Pointer(pIdx)).FpPartIdxWhere != 0 {
				_sqlite3VdbeAddOp2(tls, v, int32(OP_IsNull), regIdx-1, lblRecheckOk)
			}
			for nConflictCk > 0 {
				x2 = *(*TVdbeOp)(unsafe.Pointer(_sqlite3VdbeGetOp(tls, v, addrConflictCk)))
				if int32(x2.Fopcode) != 143 || isUpdate != 0 {
					if int32(_sqlite3OpcodeProperty[x2.Fopcode])&1 != 0 {
						p2 = lblRecheckOk
					} else {
						p2 = x2.Fp2
					}
					if int32(x2.Fp4type) == -int32(3) {
						v9 = uintptr(int64(*(*int32)(unsafe.Add(unsafe.Pointer(&x2.Fp4), 0))))
					} else {
						v9 = *(*uintptr)(unsafe.Add(unsafe.Pointer(&x2.Fp4), 0))
					}
					zP4 = v9
					_sqlite3VdbeAddOp4(tls, v, int32(x2.Fopcode), x2.Fp1, p2, x2.Fp3, zP4, int32(x2.Fp4type))
					_sqlite3VdbeChangeP5(tls, v, x2.Fp5)
				}
				nConflictCk = nConflictCk - 1
				addrConflictCk = addrConflictCk + 1
			}
			_sqlite3UniqueConstraint(tls, pParse, int32(OE_Abort), pIdx)
			_sqlite3VdbeJumpHere(tls, v, addrBypass)
		}
		_sqlite3VdbeResolveLabel(tls, v, addrUniqueOk)
		if regR != regIdx {
			_sqlite3ReleaseTempRange(tls, pParse, regR, nPkField)
		}
		if pUpsertClause != 0 && upsertIpkReturn != 0 && _sqlite3UpsertNextIsIPK(tls, pUpsertClause) != 0 {
			_sqlite3VdbeGoto(tls, v, upsertIpkDelay+1)
			_sqlite3VdbeJumpHere(tls, v, upsertIpkReturn)
			upsertIpkReturn = 0
		}
		goto _10
	_10:
		;
		pIdx = _indexIteratorNext(tls, unsafe.Pointer(&sIdxIter), unsafe.Pointer(&ix))
	}
	if ipkTop != 0 {
		_sqlite3VdbeGoto(tls, v, ipkTop)
		_sqlite3VdbeJumpHere(tls, v, ipkBottom)
	}
	if nReplaceTrig != 0 {
		_sqlite3VdbeAddOp2(tls, v, int32(OP_IfNot), regTrigCnt, lblRecheckOk)
		if !(pPk != 0) {
			if isUpdate != 0 {
				_sqlite3VdbeAddOp3(tls, v, int32(OP_Eq), regNewData, addrRecheck, regOldData)
				_sqlite3VdbeChangeP5(tls, v, uint16(SQLITE_NOTNULL))
			}
			_sqlite3VdbeAddOp3(tls, v, int32(OP_NotExists), iDataCur, addrRecheck, regNewData)
			_sqlite3RowidConstraint(tls, pParse, int32(OE_Abort), pTab)
		} else {
			_sqlite3VdbeGoto(tls, v, addrRecheck)
		}
	}
	if regTrigCnt != 0 {
		_sqlite3VdbeResolveLabel(tls, v, lblRecheckOk)
	}
	if (*TTable)(unsafe.Pointer(pTab)).FtabFlags&128 == 0 {
		regRec = *(*int32)(unsafe.Pointer(aRegIdx + uintptr(ix)*4))
		_sqlite3VdbeAddOp3(tls, v, int32(OP_MakeRecord), regNewData+1, int32((*TTable)(unsafe.Pointer(pTab)).FnNVCol), regRec)
		if !(bAffinityDone != 0) {
			_sqlite3TableAffinity(tls, v, pTab, 0)
		}
	}
	*(*int32)(pbMayReplace) = seenReplace
}

func _sqlite3Insert(tls *libc.TLS, pParse uintptr, pTabList uintptr, pSelect uintptr, pColumn uintptr, onError int32, pUpsert uintptr) {
	bp := tls.Alloc(96)
	defer tls.Free(96)
	var aRegIdx, aTabColMap, db, pIdx, pIpk, pItem, pList, pNx, pSubq, pTab, pTrigger, pVTab, pX, v, v5 uintptr
	var addr1, addr11, addrCont, addrInsTop, addrL, addrTop, bUseSeek, endOfLoop, i, iDataCur, iDb, iIdxCur, iRegStore, ipkColumn, isReplace, isView, j, k, nColumn, nHidden, nIdx, rc, regAutoinc, regCols, regData, regFromSelect, regIns, regRec, regRowCount, regRowid, regTempRowid, regYield, srcTab, tmask, y, v1 int32
	var appendFlag, bIdListInOrder, useTempTable, withoutRowid Tu8
	var colFlags, v20 Tu32
	var dest TSelectDest
	var _ TNameContext
	nHidden = 0
	iDataCur = 0
	iIdxCur = 0
	ipkColumn = -int32(1)
	srcTab = 0
	addrInsTop = 0
	addrCont = 0
	useTempTable = uint8(0)
	appendFlag = uint8(0)
	pList = uintptr(0)
	regFromSelect = 0
	regAutoinc = 0
	regRowCount = 0
	aRegIdx = uintptr(0)
	aTabColMap = uintptr(0)
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	if (*TParse)(unsafe.Pointer(pParse)).FnErr != 0 {
		goto insert_cleanup
	}
	dest.FiSDParm = 0
	if pSelect != 0 && (*TSelect)(unsafe.Pointer(pSelect)).FselFlags&512 != 0 && (*TSelect)(unsafe.Pointer(pSelect)).FpPrior == 0 {
		pList = (*TSelect)(unsafe.Pointer(pSelect)).FpEList
		(*TSelect)(unsafe.Pointer(pSelect)).FpEList = uintptr(0)
		_sqlite3SelectDelete(tls, unsafe.Pointer(db), pSelect)
		pSelect = uintptr(0)
	}
	pTab = _sqlite3SrcListLookup(tls, pParse, pTabList)
	if pTab == 0 {
		goto insert_cleanup
	}
	iDb = _sqlite3SchemaToIndex(tls, db, (*TTable)(unsafe.Pointer(pTab)).FpSchema)
	if _sqlite3AuthCheck(tls, pParse, int32(SQLITE_INSERT), (*TTable)(unsafe.Pointer(pTab)).FzName, uintptr(0), (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb)*32))).FzDbSName) != 0 {
		goto insert_cleanup
	}
	withoutRowid = libc.BoolUint8(!((*TTable)(unsafe.Pointer(pTab)).FtabFlags&uint32(128) == uint32(0)))
	pTrigger = _sqlite3TriggersExist(tls, pParse, pTab, int32(TK_INSERT), uintptr(0), unsafe.Pointer(&tmask))
	isView = libc.BoolInt32(int32((*TTable)(unsafe.Pointer(pTab)).FeTabType) == 2)
	if _sqlite3ViewGetColumnNames(tls, pParse, pTab) != 0 {
		goto insert_cleanup
	}
	if _sqlite3IsReadOnly(tls, pParse, pTab, pTrigger) != 0 {
		goto insert_cleanup
	}
	v = _sqlite3GetVdbe(tls, pParse)
	if v == 0 {
		goto insert_cleanup
	}
	if int32((*TParse)(unsafe.Pointer(pParse)).Fnested) == 0 {
		_sqlite3VdbeCountChanges(tls, v)
	}
	_sqlite3BeginWriteOperation(tls, pParse, libc.BoolInt32(pSelect != 0 || pTrigger != 0), iDb)
	if pColumn == 0 && pSelect != 0 && pTrigger == 0 && _xferOptimization(tls, pParse, pTab, pSelect, onError, iDb) != 0 {
		goto insert_end
	}
	regAutoinc = _autoIncBegin(tls, pParse, iDb, pTab)
	v1 = (*TParse)(unsafe.Pointer(pParse)).FnMem + int32(1)
	regIns = v1
	regRowid = v1
	*(*int32)(unsafe.Pointer(pParse + 60)) += int32((*TTable)(unsafe.Pointer(pTab)).FnCol) + 1
	if int32((*TTable)(unsafe.Pointer(pTab)).FeTabType) == 1 {
		regRowid = regRowid + 1
		(*TParse)(unsafe.Pointer(pParse)).FnMem = (*TParse)(unsafe.Pointer(pParse)).FnMem + 1
	}
	regData = regRowid + 1
	bIdListInOrder = libc.BoolUint8((*TTable)(unsafe.Pointer(pTab)).FtabFlags&uint32(1088) == 0)
	if pColumn != 0 {
		aTabColMap = _sqlite3DbMallocZero(tls, db, uint64(uint64((*TTable)(unsafe.Pointer(pTab)).FnCol)*4))
		if aTabColMap == 0 {
			goto insert_cleanup
		}
		i = 0
		for {
			if !(i < (*TIdList)(unsafe.Pointer(pColumn)).FnId) {
				break
			}
			j = _sqlite3ColumnIndex(tls, pTab, (*(*TIdList_item)(unsafe.Pointer(pColumn + 8 + uintptr(i)*8))).FzName)
			if j >= 0 {
				if *(*int32)(unsafe.Pointer(aTabColMap + uintptr(j)*4)) == 0 {
					*(*int32)(unsafe.Pointer(aTabColMap + uintptr(j)*4)) = i + 1
				}
				if i != j {
					bIdListInOrder = uint8(0)
				}
				if j == int32((*TTable)(unsafe.Pointer(pTab)).FiPKey) {
					ipkColumn = i
				}
				if int32((*(*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer(pTab)).FaCol + uintptr(j)*16))).FcolFlags)&int32(96) != 0 {
					_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+17458, libc.VaList(bp+64, (*(*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer(pTab)).FaCol + uintptr(j)*16))).FzCnName))
					goto insert_cleanup
				}
			} else {
				if _sqlite3IsRowid(tls, (*(*TIdList_item)(unsafe.Pointer(pColumn + 8 + uintptr(i)*8))).FzName) != 0 && !(withoutRowid != 0) {
					ipkColumn = i
					bIdListInOrder = uint8(0)
				} else {
					_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+17499, libc.VaList(bp+64, pTabList+8, (*(*TIdList_item)(unsafe.Pointer(pColumn + 8 + uintptr(i)*8))).FzName))
					libc.SetBitFieldPtr16Uint32(pParse+40, uint32(1), 8, 0x100)
					goto insert_cleanup
				}
			}
			goto _2
		_2:
			;
			i = i + 1
		}
	}
	if pSelect != 0 {
		if (*TSrcList)(unsafe.Pointer((*TSelect)(unsafe.Pointer(pSelect)).FpSrc)).FnSrc == 1 && int32(*(*uint32)(unsafe.Pointer((*TSelect)(unsafe.Pointer(pSelect)).FpSrc + 8 + 24 + 4))&0x40>>6) != 0 && (*TSelect)(unsafe.Pointer(pSelect)).FpPrior == 0 {
			pItem = (*TSelect)(unsafe.Pointer(pSelect)).FpSrc + 8
			pSubq = *(*uintptr)(unsafe.Pointer(pItem + 72))
			dest.FiSDParm = (*TSubquery)(unsafe.Pointer(pSubq)).FregReturn
			regFromSelect = (*TSubquery)(unsafe.Pointer(pSubq)).FregResult
			nColumn = (*TExprList)(unsafe.Pointer((*TSelect)(unsafe.Pointer((*TSubquery)(unsafe.Pointer(pSubq)).FpSelect)).FpEList)).FnExpr
			_sqlite3VdbeExplain(tls, pParse, uint8(0), __ccgo_ts+17531, libc.VaList(bp+64, pItem))
			if bIdListInOrder != 0 && nColumn == int32((*TTable)(unsafe.Pointer(pTab)).FnCol) {
				regData = regFromSelect
				regRowid = regData - 1
				if int32((*TTable)(unsafe.Pointer(pTab)).FeTabType) == 1 {
					v1 = int32(1)
				} else {
					v1 = 0
				}
				regIns = regRowid - v1
			}
		} else {
			v5 = pParse + 60
			*(*int32)(unsafe.Pointer(v5)) = *(*int32)(unsafe.Pointer(v5)) + 1
			v1 = *(*int32)(unsafe.Pointer(v5))
			regYield = v1
			addrTop = _sqlite3VdbeCurrentAddr(tls, v) + 1
			_sqlite3VdbeAddOp3(tls, v, int32(OP_InitCoroutine), regYield, 0, addrTop)
			_sqlite3SelectDestInit(tls, unsafe.Pointer(&dest), int32(SRT_Coroutine), regYield)
			if bIdListInOrder != 0 {
				v1 = regData
			} else {
				v1 = 0
			}
			dest.FiSdst = v1
			dest.FnSdst = int32((*TTable)(unsafe.Pointer(pTab)).FnCol)
			rc = _sqlite3Select(tls, pParse, pSelect, unsafe.Pointer(&dest))
			regFromSelect = dest.FiSdst
			if rc != 0 || (*TParse)(unsafe.Pointer(pParse)).FnErr != 0 {
				goto insert_cleanup
			}
			_sqlite3VdbeEndCoroutine(tls, v, regYield)
			_sqlite3VdbeJumpHere(tls, v, addrTop-1)
			nColumn = (*TExprList)(unsafe.Pointer((*TSelect)(unsafe.Pointer(pSelect)).FpEList)).FnExpr
		}
		if pTrigger != 0 || _readsTable(tls, pParse, iDb, pTab) != 0 {
			useTempTable = uint8(1)
		}
		if useTempTable != 0 {
			v5 = pParse + 56
			v1 = *(*int32)(unsafe.Pointer(v5))
			*(*int32)(unsafe.Pointer(v5)) = *(*int32)(unsafe.Pointer(v5)) + 1
			srcTab = v1
			regRec = _sqlite3GetTempReg(tls, pParse)
			regTempRowid = _sqlite3GetTempReg(tls, pParse)
			_sqlite3VdbeAddOp2(tls, v, int32(OP_OpenEphemeral), srcTab, nColumn)
			addrL = _sqlite3VdbeAddOp1(tls, v, int32(OP_Yield), dest.FiSDParm)
			_sqlite3VdbeAddOp3(tls, v, int32(OP_MakeRecord), regFromSelect, nColumn, regRec)
			_sqlite3VdbeAddOp2(tls, v, int32(OP_NewRowid), srcTab, regTempRowid)
			_sqlite3VdbeAddOp3(tls, v, int32(OP_Insert), srcTab, regRec, regTempRowid)
			_sqlite3VdbeGoto(tls, v, addrL)
			_sqlite3VdbeJumpHere(tls, v, addrL)
			_sqlite3ReleaseTempReg(tls, pParse, regRec)
			_sqlite3ReleaseTempReg(tls, pParse, regTempRowid)
		}
	} else {
		*(*[56]byte)(unsafe.Pointer(bp)) = [56]byte{}
		(*(*TNameContext)(unsafe.Pointer(bp))).FpParse = pParse
		srcTab = -int32(1)
		if pList != 0 {
			nColumn = (*TExprList)(unsafe.Pointer(pList)).FnExpr
			if _sqlite3ResolveExprListNames(tls, bp, pList) != 0 {
				goto insert_cleanup
			}
		} else {
			nColumn = 0
		}
	}
	if pColumn == 0 && nColumn > 0 {
		ipkColumn = int32((*TTable)(unsafe.Pointer(pTab)).FiPKey)
		if ipkColumn >= 0 && (*TTable)(unsafe.Pointer(pTab)).FtabFlags&96 != 0 {
			i = ipkColumn - 1
			for {
				if !(i >= 0) {
					break
				}
				if int32((*(*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer(pTab)).FaCol + uintptr(i)*16))).FcolFlags)&96 != 0 {
					ipkColumn = ipkColumn - 1
				}
				goto _9
			_9:
				;
				i = i - 1
			}
		}
		if (*TTable)(unsafe.Pointer(pTab)).FtabFlags&uint32(98) != 0 {
			i = 0
			for {
				if !(i < int32((*TTable)(unsafe.Pointer(pTab)).FnCol)) {
					break
				}
				if int32((*(*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer(pTab)).FaCol + uintptr(i)*16))).FcolFlags)&98 != 0 {
					nHidden = nHidden + 1
				}
				goto _10
			_10:
				;
				i = i + 1
			}
		}
		if nColumn != int32((*TTable)(unsafe.Pointer(pTab)).FnCol)-nHidden {
			_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+17539, libc.VaList(bp+64, pTabList+8, int32((*TTable)(unsafe.Pointer(pTab)).FnCol)-nHidden, nColumn))
			goto insert_cleanup
		}
	}
	if pColumn != 0 && nColumn != (*TIdList)(unsafe.Pointer(pColumn)).FnId {
		_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+17591, libc.VaList(bp+64, nColumn, (*TIdList)(unsafe.Pointer(pColumn)).FnId))
		goto insert_cleanup
	}
	if (*Tsqlite3)(unsafe.Pointer(db)).Fflags&uint64(4294967296) != 0 && !((*TParse)(unsafe.Pointer(pParse)).Fnested != 0) && !((*TParse)(unsafe.Pointer(pParse)).FpTriggerTab != 0) && !(int32(Tbft(*(*uint16)(unsafe.Pointer(pParse + 40))&0x8>>3)) != 0) {
		v5 = pParse + 60
		*(*int32)(unsafe.Pointer(v5)) = *(*int32)(unsafe.Pointer(v5)) + 1
		v1 = *(*int32)(unsafe.Pointer(v5))
		regRowCount = v1
		_sqlite3VdbeAddOp2(tls, v, int32(OP_Integer), 0, regRowCount)
	}
	if !(isView != 0) {
		nIdx = _sqlite3OpenTableAndIndices(tls, pParse, pTab, int32(OP_OpenWrite), uint8(0), -int32(1), uintptr(0), unsafe.Pointer(&iDataCur), unsafe.Pointer(&iIdxCur))
		aRegIdx = _sqlite3DbMallocRawNN(tls, db, uint64(uint64(4)*uint64(nIdx+int32(2))))
		if aRegIdx == 0 {
			goto insert_cleanup
		}
		i = 0
		pIdx = (*TTable)(unsafe.Pointer(pTab)).FpIndex
		for {
			if !(i < nIdx) {
				break
			}
			v5 = pParse + 60
			*(*int32)(unsafe.Pointer(v5)) = *(*int32)(unsafe.Pointer(v5)) + 1
			v1 = *(*int32)(unsafe.Pointer(v5))
			*(*int32)(unsafe.Pointer(aRegIdx + uintptr(i)*4)) = v1
			*(*int32)(unsafe.Pointer(pParse + 60)) += int32((*TIndex)(unsafe.Pointer(pIdx)).FnColumn)
			goto _13
		_13:
			;
			pIdx = (*TIndex)(unsafe.Pointer(pIdx)).FpNext
			i = i + 1
		}
		v5 = pParse + 60
		*(*int32)(unsafe.Pointer(v5)) = *(*int32)(unsafe.Pointer(v5)) + 1
		v1 = *(*int32)(unsafe.Pointer(v5))
		*(*int32)(unsafe.Pointer(aRegIdx + uintptr(i)*4)) = v1
	}
	if pUpsert != 0 {
		if int32((*TTable)(unsafe.Pointer(pTab)).FeTabType) == 1 {
			_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+17616, libc.VaList(bp+64, (*TTable)(unsafe.Pointer(pTab)).FzName))
			goto insert_cleanup
		}
		if int32((*TTable)(unsafe.Pointer(pTab)).FeTabType) == 2 {
			_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+17662, 0)
			goto insert_cleanup
		}
		if _sqlite3HasExplicitNulls(tls, pParse, (*TUpsert)(unsafe.Pointer(pUpsert)).FpUpsertTarget) != 0 {
			goto insert_cleanup
		}
		(*(*TSrcItem)(unsafe.Pointer(pTabList + 8))).FiCursor = iDataCur
		pNx = pUpsert
		for cond := true; cond; cond = pNx != 0 {
			(*TUpsert)(unsafe.Pointer(pNx)).FpUpsertSrc = pTabList
			(*TUpsert)(unsafe.Pointer(pNx)).FregData = regData
			(*TUpsert)(unsafe.Pointer(pNx)).FiDataCur = iDataCur
			(*TUpsert)(unsafe.Pointer(pNx)).FiIdxCur = iIdxCur
			if (*TUpsert)(unsafe.Pointer(pNx)).FpUpsertTarget != 0 {
				if _sqlite3UpsertAnalyzeTarget(tls, pParse, pTabList, pNx, pUpsert) != 0 {
					goto insert_cleanup
				}
			}
			pNx = (*TUpsert)(unsafe.Pointer(pNx)).FpNextUpsert
		}
	}
	if useTempTable != 0 {
		addrInsTop = _sqlite3VdbeAddOp1(tls, v, int32(OP_Rewind), srcTab)
		addrCont = _sqlite3VdbeCurrentAddr(tls, v)
	} else {
		if pSelect != 0 {
			v1 = _sqlite3VdbeAddOp1(tls, v, int32(OP_Yield), dest.FiSDParm)
			addrCont = v1
			addrInsTop = v1
			if ipkColumn >= 0 {
				_sqlite3VdbeAddOp2(tls, v, int32(OP_Copy), regFromSelect+ipkColumn, regRowid)
			}
		}
	}
	nHidden = 0
	iRegStore = regData
	i = 0
	for {
		if !(i < int32((*TTable)(unsafe.Pointer(pTab)).FnCol)) {
			break
		}
		if i == int32((*TTable)(unsafe.Pointer(pTab)).FiPKey) {
			_sqlite3VdbeAddOp1(tls, v, int32(OP_SoftNull), iRegStore)
			goto _19
		}
		v20 = uint32((*(*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer(pTab)).FaCol + uintptr(i)*16))).FcolFlags)
		colFlags = v20
		if v20&98 != 0 {
			nHidden = nHidden + 1
			if colFlags&32 != 0 {
				iRegStore = iRegStore - 1
				goto _19
			} else {
				if colFlags&64 != 0 {
					if tmask&1 != 0 {
						_sqlite3VdbeAddOp1(tls, v, int32(OP_SoftNull), iRegStore)
					}
					goto _19
				} else {
					if pColumn == 0 {
						_sqlite3ExprCodeFactorable(tls, pParse, _sqlite3ColumnExprAuth(tls, pTab, (*TTable)(unsafe.Pointer(pTab)).FaCol+uintptr(i)*16, pParse), iRegStore)
						goto _19
					}
				}
			}
		}
		if pColumn != 0 {
			j = *(*int32)(unsafe.Pointer(aTabColMap + uintptr(i)*4))
			if j == 0 {
				_sqlite3ExprCodeFactorable(tls, pParse, _sqlite3ColumnExprAuth(tls, pTab, (*TTable)(unsafe.Pointer(pTab)).FaCol+uintptr(i)*16, pParse), iRegStore)
				goto _19
			}
			k = j - 1
		} else {
			if nColumn == 0 {
				_sqlite3ExprCodeFactorable(tls, pParse, _sqlite3ColumnExprAuth(tls, pTab, (*TTable)(unsafe.Pointer(pTab)).FaCol+uintptr(i)*16, pParse), iRegStore)
				goto _19
			} else {
				k = i - nHidden
			}
		}
		if useTempTable != 0 {
			_sqlite3VdbeAddOp3(tls, v, int32(OP_Column), srcTab, k, iRegStore)
		} else {
			if pSelect != 0 {
				if regFromSelect != regData {
					_sqlite3VdbeAddOp2(tls, v, int32(OP_SCopy), regFromSelect+k, iRegStore)
				}
			} else {
				pX = (*(*TExprList_item)(unsafe.Pointer(pList + 8 + uintptr(k)*32))).FpExpr
				y = _sqlite3ExprCodeTarget(tls, pParse, pX, iRegStore)
				if y != iRegStore {
					if (*TExpr)(unsafe.Pointer(pX)).Fflags&uint32(4194304) != 0 {
						v1 = int32(OP_Copy)
					} else {
						v1 = int32(OP_SCopy)
					}
					_sqlite3VdbeAddOp2(tls, v, v1, y, iRegStore)
				}
			}
		}
		goto _19
	_19:
		;
		i = i + 1
		iRegStore = iRegStore + 1
	}
	endOfLoop = _sqlite3VdbeMakeLabel(tls, unsafe.Pointer(pParse))
	if tmask&1 != 0 {
		regCols = _sqlite3GetTempRange(tls, pParse, int32((*TTable)(unsafe.Pointer(pTab)).FnCol)+1)
		if ipkColumn < 0 {
			_sqlite3VdbeAddOp2(tls, v, int32(OP_Integer), -int32(1), regCols)
		} else {
			if useTempTable != 0 {
				_sqlite3VdbeAddOp3(tls, v, int32(OP_Column), srcTab, ipkColumn, regCols)
			} else {
				_sqlite3ExprCode(tls, pParse, (*(*TExprList_item)(unsafe.Pointer(pList + 8 + uintptr(ipkColumn)*32))).FpExpr, regCols)
			}
			addr1 = _sqlite3VdbeAddOp1(tls, v, int32(OP_NotNull), regCols)
			_sqlite3VdbeAddOp2(tls, v, int32(OP_Integer), -int32(1), regCols)
			_sqlite3VdbeJumpHere(tls, v, addr1)
			_sqlite3VdbeAddOp1(tls, v, int32(OP_MustBeInt), regCols)
			_sqlite3MayAbort(tls, pParse)
		}
		_sqlite3VdbeAddOp3(tls, v, int32(OP_Copy), regRowid+1, regCols+1, int32((*TTable)(unsafe.Pointer(pTab)).FnNVCol)-1)
		if (*TTable)(unsafe.Pointer(pTab)).FtabFlags&96 != 0 {
			_sqlite3ComputeGeneratedColumns(tls, pParse, regCols+1, pTab)
		}
		if !(isView != 0) {
			_sqlite3TableAffinity(tls, v, pTab, regCols+1)
		}
		_sqlite3CodeRowTrigger(tls, pParse, pTrigger, int32(TK_INSERT), uintptr(0), int32(TRIGGER_BEFORE), pTab, regCols-int32((*TTable)(unsafe.Pointer(pTab)).FnCol)-1, onError, endOfLoop)
		_sqlite3ReleaseTempRange(tls, pParse, regCols, int32((*TTable)(unsafe.Pointer(pTab)).FnCol)+1)
	}
	if !(isView != 0) {
		if int32((*TTable)(unsafe.Pointer(pTab)).FeTabType) == 1 {
			_sqlite3VdbeAddOp2(tls, v, int32(OP_Null), 0, regIns)
		}
		if ipkColumn >= 0 {
			if useTempTable != 0 {
				_sqlite3VdbeAddOp3(tls, v, int32(OP_Column), srcTab, ipkColumn, regRowid)
			} else {
				if pSelect != 0 {
				} else {
					pIpk = (*(*TExprList_item)(unsafe.Pointer(pList + 8 + uintptr(ipkColumn)*32))).FpExpr
					if int32((*TExpr)(unsafe.Pointer(pIpk)).Fop) == 122 && !(int32((*TTable)(unsafe.Pointer(pTab)).FeTabType) == int32(1)) {
						_sqlite3VdbeAddOp3(tls, v, int32(OP_NewRowid), iDataCur, regRowid, regAutoinc)
						appendFlag = uint8(1)
					} else {
						_sqlite3ExprCode(tls, pParse, (*(*TExprList_item)(unsafe.Pointer(pList + 8 + uintptr(ipkColumn)*32))).FpExpr, regRowid)
					}
				}
			}
			if !(appendFlag != 0) {
				if !(int32((*TTable)(unsafe.Pointer(pTab)).FeTabType) == int32(1)) {
					addr11 = _sqlite3VdbeAddOp1(tls, v, int32(OP_NotNull), regRowid)
					_sqlite3VdbeAddOp3(tls, v, int32(OP_NewRowid), iDataCur, regRowid, regAutoinc)
					_sqlite3VdbeJumpHere(tls, v, addr11)
				} else {
					addr11 = _sqlite3VdbeCurrentAddr(tls, v)
					_sqlite3VdbeAddOp2(tls, v, int32(OP_IsNull), regRowid, addr11+2)
				}
				_sqlite3VdbeAddOp1(tls, v, int32(OP_MustBeInt), regRowid)
				_sqlite3MayAbort(tls, pParse)
			}
		} else {
			if int32((*TTable)(unsafe.Pointer(pTab)).FeTabType) == 1 || withoutRowid != 0 {
				_sqlite3VdbeAddOp2(tls, v, int32(OP_Null), 0, regRowid)
			} else {
				_sqlite3VdbeAddOp3(tls, v, int32(OP_NewRowid), iDataCur, regRowid, regAutoinc)
				appendFlag = uint8(1)
			}
		}
		_autoIncStep(tls, pParse, regAutoinc, regRowid)
		if (*TTable)(unsafe.Pointer(pTab)).FtabFlags&96 != 0 {
			_sqlite3ComputeGeneratedColumns(tls, pParse, regRowid+1, pTab)
		}
		if int32((*TTable)(unsafe.Pointer(pTab)).FeTabType) == 1 {
			pVTab = _sqlite3GetVTable(tls, db, pTab)
			_sqlite3VtabMakeWritable(tls, pParse, pTab)
			_sqlite3VdbeAddOp4(tls, v, int32(OP_VUpdate), int32(1), int32((*TTable)(unsafe.Pointer(pTab)).FnCol)+2, regIns, pVTab, -int32(12))
			if onError == 11 {
				v1 = int32(OE_Abort)
			} else {
				v1 = onError
			}
			_sqlite3VdbeChangeP5(tls, v, uint16(v1))
			_sqlite3MayAbort(tls, pParse)
		} else {
			isReplace = 0
			_sqlite3GenerateConstraintChecks(tls, pParse, pTab, aRegIdx, iDataCur, iIdxCur, regIns, 0, libc.BoolUint8(ipkColumn >= 0), uint8(onError), endOfLoop, unsafe.Pointer(&isReplace), uintptr(0), pUpsert)
			if (*Tsqlite3)(unsafe.Pointer(db)).Fflags&16384 != 0 {
				_sqlite3FkCheck(tls, pParse, pTab, 0, regIns, uintptr(0), 0)
			}
			bUseSeek = libc.BoolInt32(isReplace == 0 || !(_sqlite3VdbeHasSubProgram(tls, v) != 0))
			_sqlite3CompleteInsertion(tls, pParse, pTab, iDataCur, iIdxCur, regIns, aRegIdx, 0, int32(appendFlag), bUseSeek)
		}
	}
	if regRowCount != 0 {
		_sqlite3VdbeAddOp2(tls, v, int32(OP_AddImm), regRowCount, int32(1))
	}
	if pTrigger != 0 {
		if pSelect == 0 && pList != 0 && pUpsert == 0 && (*TTable)(unsafe.Pointer(pTab)).FeTabType == 0 {
			parse := (*TParse)(unsafe.Pointer(pParse))
			trigger := (*TTrigger)(unsafe.Pointer(pTrigger))
			if parse.Fnested == 0 && parse.FpTriggerTab == 0 && parse.FpToplevel == 0 && trigger.FbReturning != 0 && trigger.FpNext == 0 {
				ret := *(**TReturning)(unsafe.Pointer(&parse.Fu1))
				if ret != nil && &ret.FretTrig == trigger && ret.FnRetCol == 0 {
					ret.FiRetCur = -1
				}
			}
		}
		_sqlite3CodeRowTrigger(tls, pParse, pTrigger, int32(TK_INSERT), uintptr(0), int32(TRIGGER_AFTER), pTab, regData-2-int32((*TTable)(unsafe.Pointer(pTab)).FnCol), onError, endOfLoop)
	}
	_sqlite3VdbeResolveLabel(tls, v, endOfLoop)
	if useTempTable != 0 {
		_sqlite3VdbeAddOp2(tls, v, int32(OP_Next), srcTab, addrCont)
		_sqlite3VdbeJumpHere(tls, v, addrInsTop)
		_sqlite3VdbeAddOp1(tls, v, int32(OP_Close), srcTab)
	} else {
		if pSelect != 0 {
			_sqlite3VdbeGoto(tls, v, addrCont)
			_sqlite3VdbeJumpHere(tls, v, addrInsTop)
		}
	}
	goto insert_end
insert_end:
	;
	if int32((*TParse)(unsafe.Pointer(pParse)).Fnested) == 0 && (*TParse)(unsafe.Pointer(pParse)).FpTriggerTab == 0 {
		_sqlite3AutoincrementEnd(tls, pParse)
	}
	if regRowCount != 0 {
		_sqlite3CodeChangeCount(tls, v, regRowCount, __ccgo_ts+17683)
	}
	goto insert_cleanup
insert_cleanup:
	;
	_sqlite3SrcListDelete(tls, unsafe.Pointer(db), pTabList)
	_sqlite3ExprListDelete(tls, unsafe.Pointer(db), pList)
	_sqlite3UpsertDelete(tls, unsafe.Pointer(db), pUpsert)
	_sqlite3SelectDelete(tls, unsafe.Pointer(db), pSelect)
	if pColumn != 0 {
		_sqlite3IdListDelete(tls, unsafe.Pointer(db), pColumn)
		_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), aTabColMap)
	}
	if aRegIdx != 0 {
		_sqlite3DbNNFreeNN(tls, unsafe.Pointer(db), aRegIdx)
	}
}

func _sqlite3Select(tls *libc.TLS, pParse uintptr, p uintptr, pDest unsafe.Pointer) (r int32) {
	bp := tls.Alloc(144)
	defer tls.Free(144)
	var addr1, addrEnd, addrGosub, addrOutputRow, addrReset, addrSetAbort, addrSortingIdx, addrTop, addrTopOfLoop, eDist, eDist1, groupBySort, i, iAMem, iAbortFlag, iBMem, iBreak, iCont, iCsr, iDb, iDb1, iEnd, iOrderByCol, iUseFlag, ii, isAgg, j, k, nCol, nGroupBy, onceAddr, orderByGrp, rc, regAcc, regBase, regGosub, regOutputRow, regRecord, regReset, sortOut, sortPTab, topAddr, v12, v15 int32
	var db, p0, pAggInfo, pBase, pBest, pCol, pCteUse, pCteUse1, pDistinct, pDistinct1, pEList, pExpr, pF, pF1, pGroupBy, pHaving, pI2, pIdx, pItem, pItem1, pItem2, pKeyInfo, pKeyInfo1, pKeyInfo2, pMinMaxOrderBy, pPrior, pPriorSubq, pSub, pSub1, pSubq, pTab, pTab1, pTabList, pWInfo, pWhere, pWin, pX, v, zDb, zSavedAuthContext, v1, v3 uintptr
	var dest TSelectDest
	var distFlag, distFlag1, wctrlFlags Tu16
	var iRoot TPgno
	var minMaxFlag Tu8
	var sDistinct TDistinctCtx
	var _ TNameContext
	var _ TSortCtx
	pEList = uintptr(0)
	pAggInfo = uintptr(0)
	rc = int32(1)
	pMinMaxOrderBy = uintptr(0)
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	v = _sqlite3GetVdbe(tls, pParse)
	if p == 0 || (*TParse)(unsafe.Pointer(pParse)).FnErr != 0 {
		return int32(1)
	}
	if _sqlite3AuthCheck(tls, pParse, int32(SQLITE_SELECT), uintptr(0), uintptr(0), uintptr(0)) != 0 {
		return int32(1)
	}
	if int32(*(*Tu8)(pDest)) <= 4 {
		if (*TSelect)(unsafe.Pointer(p)).FpOrderBy != 0 {
			_sqlite3ParserAddCleanup(tls, pParse, __ccgo_fp(callback_sqlite3ExprListDeleteGeneric()), (*TSelect)(unsafe.Pointer(p)).FpOrderBy)
			(*TSelect)(unsafe.Pointer(p)).FpOrderBy = uintptr(0)
		}
		*(*Tu32)(unsafe.Pointer(p + 4)) &= uint32(4294967294)
	}
	_sqlite3SelectPrep(tls, pParse, p, uintptr(0))
	if (*TParse)(unsafe.Pointer(pParse)).FnErr != 0 {
		goto select_end
	}
	if (*TSelect)(unsafe.Pointer(p)).FselFlags&8388608 != 0 {
		p0 = (*TSelect)(unsafe.Pointer(p)).FpSrc + 8
		if _sameSrcAlias(tls, p0, (*TSelect)(unsafe.Pointer(p)).FpSrc) != 0 {
			if (*TSrcItem)(unsafe.Pointer(p0)).FzAlias != 0 {
				v1 = (*TSrcItem)(unsafe.Pointer(p0)).FzAlias
			} else {
				v1 = (*TTable)(unsafe.Pointer((*TSrcItem)(unsafe.Pointer(p0)).FpSTab)).FzName
			}
			_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+21765, libc.VaList(bp+112, v1))
			goto select_end
		}
		*(*Tu32)(unsafe.Pointer(p + 4)) &= uint32(4286578687)
	}
	if int32(*(*Tu8)(pDest)) == 7 {
		_sqlite3GenerateColumnNames(tls, pParse, unsafe.Pointer(p))
	}
	if _sqlite3WindowRewrite(tls, pParse, p) != 0 {
		goto select_end
	}
	pTabList = (*TSelect)(unsafe.Pointer(p)).FpSrc
	isAgg = libc.BoolInt32((*TSelect)(unsafe.Pointer(p)).FselFlags&8 != 0)
	*(*[48]byte)(unsafe.Pointer(bp)) = [48]byte{}
	(*(*TSortCtx)(unsafe.Pointer(bp))).FpOrderBy = (*TSelect)(unsafe.Pointer(p)).FpOrderBy
	i = 0
	for {
		if !(!((*TSelect)(unsafe.Pointer(p)).FpPrior != 0) && i < (*TSrcList)(unsafe.Pointer(pTabList)).FnSrc) {
			break
		}
		pItem = pTabList + 8 + uintptr(i)*80
		if int32(*(*uint32)(unsafe.Pointer(pItem + 24 + 4))&0x4>>2) != 0 {
			v1 = (*TSubquery)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pItem + 72)))).FpSelect
		} else {
			v1 = uintptr(0)
		}
		pSub = v1
		pTab = (*TSrcItem)(unsafe.Pointer(pItem)).FpSTab
		if int32((*TSrcItem)(unsafe.Pointer(pItem)).Ffg.Fjointype)&int32(72) != 0 && _sqlite3ExprImpliesNonNullRow(tls, (*TSelect)(unsafe.Pointer(p)).FpWhere, (*TSrcItem)(unsafe.Pointer(pItem)).FiCursor, int32((*TSrcItem)(unsafe.Pointer(pItem)).Ffg.Fjointype)&64) != 0 && (*Tsqlite3)(unsafe.Pointer(db)).FdbOptFlags&uint32(8192) == 0 {
			if int32((*TSrcItem)(unsafe.Pointer(pItem)).Ffg.Fjointype)&8 != 0 {
				if int32((*TSrcItem)(unsafe.Pointer(pItem)).Ffg.Fjointype)&16 != 0 {
					v1 = pItem + 24
					*(*Tu8)(unsafe.Pointer(v1)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v1))) & int32(-9))
				} else {
					v1 = pItem + 24
					*(*Tu8)(unsafe.Pointer(v1)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v1))) & int32(-41))
					_unsetJoinExpr(tls, (*TSelect)(unsafe.Pointer(p)).FpWhere, (*TSrcItem)(unsafe.Pointer(pItem)).FiCursor, 0)
				}
			}
			if int32((*TSrcItem)(unsafe.Pointer(pItem)).Ffg.Fjointype)&64 != 0 {
				j = i + 1
				for {
					if !(j < (*TSrcList)(unsafe.Pointer(pTabList)).FnSrc) {
						break
					}
					pI2 = pTabList + 8 + uintptr(j)*80
					if int32((*TSrcItem)(unsafe.Pointer(pI2)).Ffg.Fjointype)&16 != 0 {
						if int32((*TSrcItem)(unsafe.Pointer(pI2)).Ffg.Fjointype)&8 != 0 {
							v1 = pI2 + 24
							*(*Tu8)(unsafe.Pointer(v1)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v1))) & int32(-17))
						} else {
							v1 = pI2 + 24
							*(*Tu8)(unsafe.Pointer(v1)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v1))) & int32(-49))
							_unsetJoinExpr(tls, (*TSelect)(unsafe.Pointer(p)).FpWhere, (*TSrcItem)(unsafe.Pointer(pI2)).FiCursor, int32(1))
						}
					}
					goto _6
				_6:
					;
					j = j + 1
				}
				j = (*TSrcList)(unsafe.Pointer(pTabList)).FnSrc - 1
				for {
					if !(j >= 0) {
						break
					}
					v1 = pTabList + 8 + uintptr(j)*80 + 24
					*(*Tu8)(unsafe.Pointer(v1)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v1))) & int32(-65))
					if int32((*(*TSrcItem)(unsafe.Pointer(pTabList + 8 + uintptr(j)*80))).Ffg.Fjointype)&16 != 0 {
						break
					}
					goto _9
				_9:
					;
					j = j - 1
				}
			}
		}
		if pSub == 0 {
			goto _2
		}
		if int32((*TTable)(unsafe.Pointer(pTab)).FnCol) != (*TExprList)(unsafe.Pointer((*TSelect)(unsafe.Pointer(pSub)).FpEList)).FnExpr {
			_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+21819, libc.VaList(bp+112, int32((*TTable)(unsafe.Pointer(pTab)).FnCol), (*TTable)(unsafe.Pointer(pTab)).FzName, (*TExprList)(unsafe.Pointer((*TSelect)(unsafe.Pointer(pSub)).FpEList)).FnExpr))
			goto select_end
		}
		if int32(*(*uint32)(unsafe.Pointer(pItem + 24 + 4))&0x200>>9) != 0 && int32((*TCteUse)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pItem + 56)))).FeM10d) == M10d_Yes {
			goto _2
		}
		if (*TSelect)(unsafe.Pointer(pSub)).FselFlags&8 != 0 {
			goto _2
		}
		if (*TSelect)(unsafe.Pointer(pSub)).FpOrderBy != 0 && ((*TSelect)(unsafe.Pointer(p)).FpOrderBy != 0 || (*TSrcList)(unsafe.Pointer(pTabList)).FnSrc > 1) && (*TSelect)(unsafe.Pointer(pSub)).FpLimit == 0 && (*TSelect)(unsafe.Pointer(pSub)).FselFlags&uint32(134225920) == 0 && (*TSelect)(unsafe.Pointer(p)).FselFlags&134217728 == 0 && (*Tsqlite3)(unsafe.Pointer(db)).FdbOptFlags&uint32(262144) == 0 {
			_sqlite3ParserAddCleanup(tls, pParse, __ccgo_fp(callback_sqlite3ExprListDeleteGeneric()), (*TSelect)(unsafe.Pointer(pSub)).FpOrderBy)
			(*TSelect)(unsafe.Pointer(pSub)).FpOrderBy = uintptr(0)
		}
		if (*TSelect)(unsafe.Pointer(pSub)).FpOrderBy != 0 && i == 0 && (*TSelect)(unsafe.Pointer(p)).FselFlags&262144 != 0 && ((*TSrcList)(unsafe.Pointer(pTabList)).FnSrc == 1 || int32((*(*TSrcItem)(unsafe.Pointer(pTabList + 8 + 1*80))).Ffg.Fjointype)&int32(34) != 0) {
			goto _2
		}
		if _flattenSubquery(tls, pParse, p, i, isAgg) != 0 {
			if (*TParse)(unsafe.Pointer(pParse)).FnErr != 0 {
				goto select_end
			}
			i = -int32(1)
		}
		pTabList = (*TSelect)(unsafe.Pointer(p)).FpSrc
		if (*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed != 0 {
			goto select_end
		}
		if !(int32(*(*Tu8)(pDest)) <= int32(6)) {
			(*(*TSortCtx)(unsafe.Pointer(bp))).FpOrderBy = (*TSelect)(unsafe.Pointer(p)).FpOrderBy
		}
		goto _2
	_2:
		;
		i = i + 1
	}
	if (*TSelect)(unsafe.Pointer(p)).FpPrior != 0 {
		rc = _multiSelect(tls, pParse, p, pDest)
		if (*TSelect)(unsafe.Pointer(p)).FpNext == 0 {
			_sqlite3VdbeExplainPop(tls, pParse)
		}
		return rc
	}
	if int32(Tbft(*(*uint16)(unsafe.Pointer(pParse + 40))&0x10>>4)) != 0 && (*Tsqlite3)(unsafe.Pointer(db)).FdbOptFlags&uint32(1073741824) == 0 {
		_existsToJoin(tls, pParse, p, (*TSelect)(unsafe.Pointer(p)).FpWhere)
		pTabList = (*TSelect)(unsafe.Pointer(p)).FpSrc
	}
	if (*TSelect)(unsafe.Pointer(p)).FpWhere != 0 && int32((*TExpr)(unsafe.Pointer((*TSelect)(unsafe.Pointer(p)).FpWhere)).Fop) == 44 && (*Tsqlite3)(unsafe.Pointer(db)).FdbOptFlags&uint32(32768) == 0 && _propagateConstants(tls, pParse, p) != 0 {
	} else {
	}
	if (*Tsqlite3)(unsafe.Pointer(db)).FdbOptFlags&uint32(513) == 0 && _countOfViewOptimization(tls, pParse, p) != 0 {
		if (*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed != 0 {
			goto select_end
		}
		pTabList = (*TSelect)(unsafe.Pointer(p)).FpSrc
	}
	i = 0
	for {
		if !(i < (*TSrcList)(unsafe.Pointer(pTabList)).FnSrc) {
			break
		}
		pItem1 = pTabList + 8 + uintptr(i)*80
		if (*TSrcItem)(unsafe.Pointer(pItem1)).FcolUsed == 0 && (*TSrcItem)(unsafe.Pointer(pItem1)).FzName != 0 {
			if int32(*(*uint32)(unsafe.Pointer(pItem1 + 24 + 4))&0x10000>>16) != 0 {
				iDb = _sqlite3SchemaToIndex(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, *(*uintptr)(unsafe.Pointer(pItem1 + 72)))
				zDb = (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb)*32))).FzDbSName
			} else {
				if int32(*(*uint32)(unsafe.Pointer(pItem1 + 24 + 4))&0x4>>2) != 0 {
					zDb = uintptr(0)
				} else {
					zDb = *(*uintptr)(unsafe.Pointer(pItem1 + 72))
				}
			}
			_sqlite3AuthCheck(tls, pParse, int32(SQLITE_READ), (*TSrcItem)(unsafe.Pointer(pItem1)).FzName, __ccgo_ts+1732, zDb)
		}
		if int32(*(*uint32)(unsafe.Pointer(pItem1 + 24 + 4))&0x4>>2) == 0 {
			goto _11
		}
		pSubq = *(*uintptr)(unsafe.Pointer(pItem1 + 72))
		pSub1 = (*TSubquery)(unsafe.Pointer(pSubq)).FpSelect
		if (*TSubquery)(unsafe.Pointer(pSubq)).FaddrFillSub != 0 {
			goto _11
		}
		*(*int32)(unsafe.Pointer(pParse + 336)) += _sqlite3SelectExprHeight(tls, p)
		if (*Tsqlite3)(unsafe.Pointer(db)).FdbOptFlags&uint32(4096) == 0 && (int32(*(*uint32)(unsafe.Pointer(pItem1 + 24 + 4))&0x200>>9) == 0 || int32((*TCteUse)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pItem1 + 56)))).FeM10d) != M10d_Yes && (*TCteUse)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pItem1 + 56)))).FnUse < 2) && _pushDownWhereTerms(tls, pParse, pSub1, (*TSelect)(unsafe.Pointer(p)).FpWhere, pTabList, i) != 0 {
		} else {
		}
		if (*Tsqlite3)(unsafe.Pointer(db)).FdbOptFlags&uint32(67108864) == 0 && _disableUnusedSubqueryResultColumns(tls, pItem1) != 0 {
		}
		zSavedAuthContext = (*TParse)(unsafe.Pointer(pParse)).FzAuthContext
		(*TParse)(unsafe.Pointer(pParse)).FzAuthContext = (*TSrcItem)(unsafe.Pointer(pItem1)).FzName
		if _fromClauseTermCanBeCoroutine(tls, pParse, pTabList, i, int32((*TSelect)(unsafe.Pointer(p)).FselFlags)) != 0 {
			addrTop = _sqlite3VdbeCurrentAddr(tls, v) + 1
			v1 = pParse + 60
			*(*int32)(unsafe.Pointer(v1)) = *(*int32)(unsafe.Pointer(v1)) + 1
			v12 = *(*int32)(unsafe.Pointer(v1))
			(*TSubquery)(unsafe.Pointer(pSubq)).FregReturn = v12
			_sqlite3VdbeAddOp3(tls, v, int32(OP_InitCoroutine), (*TSubquery)(unsafe.Pointer(pSubq)).FregReturn, 0, addrTop)
			(*TSubquery)(unsafe.Pointer(pSubq)).FaddrFillSub = addrTop
			_sqlite3SelectDestInit(tls, unsafe.Pointer(&dest), int32(SRT_Coroutine), (*TSubquery)(unsafe.Pointer(pSubq)).FregReturn)
			_sqlite3VdbeExplain(tls, pParse, uint8(1), __ccgo_ts+21859, libc.VaList(bp+112, pItem1))
			_sqlite3Select(tls, pParse, pSub1, unsafe.Pointer(&dest))
			(*TTable)(unsafe.Pointer((*TSrcItem)(unsafe.Pointer(pItem1)).FpSTab)).FnRowLogEst = (*TSelect)(unsafe.Pointer(pSub1)).FnSelectRow
			libc.SetBitFieldPtr32Uint32(pItem1+24+4, uint32(1), 6, 0x40)
			(*TSubquery)(unsafe.Pointer(pSubq)).FregResult = dest.FiSdst
			_sqlite3VdbeEndCoroutine(tls, v, (*TSubquery)(unsafe.Pointer(pSubq)).FregReturn)
			_sqlite3VdbeJumpHere(tls, v, addrTop-1)
			_sqlite3ClearTempRegCache(tls, pParse)
		} else {
			if int32(*(*uint32)(unsafe.Pointer(pItem1 + 24 + 4))&0x200>>9) != 0 && (*TCteUse)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pItem1 + 56)))).FaddrM9e > 0 {
				pCteUse = *(*uintptr)(unsafe.Pointer(pItem1 + 56))
				_sqlite3VdbeAddOp2(tls, v, int32(OP_Gosub), (*TCteUse)(unsafe.Pointer(pCteUse)).FregRtn, (*TCteUse)(unsafe.Pointer(pCteUse)).FaddrM9e)
				if (*TSrcItem)(unsafe.Pointer(pItem1)).FiCursor != (*TCteUse)(unsafe.Pointer(pCteUse)).FiCur {
					_sqlite3VdbeAddOp2(tls, v, int32(OP_OpenDup), (*TSrcItem)(unsafe.Pointer(pItem1)).FiCursor, (*TCteUse)(unsafe.Pointer(pCteUse)).FiCur)
				}
				(*TSelect)(unsafe.Pointer(pSub1)).FnSelectRow = (*TCteUse)(unsafe.Pointer(pCteUse)).FnRowEst
			} else {
				v1 = _isSelfJoinView(tls, pTabList, pItem1, 0, i)
				pPrior = v1
				if v1 != 0 {
					pPriorSubq = *(*uintptr)(unsafe.Pointer(pPrior + 72))
					if (*TSubquery)(unsafe.Pointer(pPriorSubq)).FaddrFillSub != 0 {
						_sqlite3VdbeAddOp2(tls, v, int32(OP_Gosub), (*TSubquery)(unsafe.Pointer(pPriorSubq)).FregReturn, (*TSubquery)(unsafe.Pointer(pPriorSubq)).FaddrFillSub)
					}
					_sqlite3VdbeAddOp2(tls, v, int32(OP_OpenDup), (*TSrcItem)(unsafe.Pointer(pItem1)).FiCursor, (*TSrcItem)(unsafe.Pointer(pPrior)).FiCursor)
					(*TSelect)(unsafe.Pointer(pSub1)).FnSelectRow = (*TSelect)(unsafe.Pointer((*TSubquery)(unsafe.Pointer(pPriorSubq)).FpSelect)).FnSelectRow
				} else {
					onceAddr = 0
					v1 = pParse + 60
					*(*int32)(unsafe.Pointer(v1)) = *(*int32)(unsafe.Pointer(v1)) + 1
					v12 = *(*int32)(unsafe.Pointer(v1))
					(*TSubquery)(unsafe.Pointer(pSubq)).FregReturn = v12
					topAddr = _sqlite3VdbeAddOp0(tls, v, int32(OP_Goto))
					(*TSubquery)(unsafe.Pointer(pSubq)).FaddrFillSub = topAddr + 1
					libc.SetBitFieldPtr32Uint32(pItem1+24+4, uint32(1), 5, 0x20)
					if int32(*(*uint32)(unsafe.Pointer(pItem1 + 24 + 4))&0x10>>4) == 0 {
						onceAddr = _sqlite3VdbeAddOp0(tls, v, int32(OP_Once))
					} else {
					}
					_sqlite3SelectDestInit(tls, unsafe.Pointer(&dest), int32(SRT_EphemTab), (*TSrcItem)(unsafe.Pointer(pItem1)).FiCursor)
					_sqlite3VdbeExplain(tls, pParse, uint8(1), __ccgo_ts+21874, libc.VaList(bp+112, pItem1))
					_sqlite3Select(tls, pParse, pSub1, unsafe.Pointer(&dest))
					(*TTable)(unsafe.Pointer((*TSrcItem)(unsafe.Pointer(pItem1)).FpSTab)).FnRowLogEst = (*TSelect)(unsafe.Pointer(pSub1)).FnSelectRow
					if onceAddr != 0 {
						_sqlite3VdbeJumpHere(tls, v, onceAddr)
					}
					_sqlite3VdbeAddOp2(tls, v, int32(OP_Return), (*TSubquery)(unsafe.Pointer(pSubq)).FregReturn, topAddr+1)
					_sqlite3VdbeJumpHere(tls, v, topAddr)
					_sqlite3ClearTempRegCache(tls, pParse)
					if int32(*(*uint32)(unsafe.Pointer(pItem1 + 24 + 4))&0x200>>9) != 0 && int32(*(*uint32)(unsafe.Pointer(pItem1 + 24 + 4))&0x10>>4) == 0 {
						pCteUse1 = *(*uintptr)(unsafe.Pointer(pItem1 + 56))
						(*TCteUse)(unsafe.Pointer(pCteUse1)).FaddrM9e = (*TSubquery)(unsafe.Pointer(pSubq)).FaddrFillSub
						(*TCteUse)(unsafe.Pointer(pCteUse1)).FregRtn = (*TSubquery)(unsafe.Pointer(pSubq)).FregReturn
						(*TCteUse)(unsafe.Pointer(pCteUse1)).FiCur = (*TSrcItem)(unsafe.Pointer(pItem1)).FiCursor
						(*TCteUse)(unsafe.Pointer(pCteUse1)).FnRowEst = (*TSelect)(unsafe.Pointer(pSub1)).FnSelectRow
					}
				}
			}
		}
		if (*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed != 0 {
			goto select_end
		}
		*(*int32)(unsafe.Pointer(pParse + 336)) -= _sqlite3SelectExprHeight(tls, p)
		(*TParse)(unsafe.Pointer(pParse)).FzAuthContext = zSavedAuthContext
		goto _11
	_11:
		;
		i = i + 1
	}
	pEList = (*TSelect)(unsafe.Pointer(p)).FpEList
	pWhere = (*TSelect)(unsafe.Pointer(p)).FpWhere
	pGroupBy = (*TSelect)(unsafe.Pointer(p)).FpGroupBy
	pHaving = (*TSelect)(unsafe.Pointer(p)).FpHaving
	sDistinct.FisTnct = libc.BoolUint8((*TSelect)(unsafe.Pointer(p)).FselFlags&1 != 0)
	if (*TSelect)(unsafe.Pointer(p)).FselFlags&uint32(9) == 1 && _sqlite3CopySortOrder(tls, pEList, (*(*TSortCtx)(unsafe.Pointer(bp))).FpOrderBy) != 0 && _sqlite3ExprListCompare(tls, pEList, (*(*TSortCtx)(unsafe.Pointer(bp))).FpOrderBy, -int32(1)) == 0 && (*Tsqlite3)(unsafe.Pointer(db)).FdbOptFlags&uint32(4) == 0 && (*TSelect)(unsafe.Pointer(p)).FpWin == 0 {
		*(*Tu32)(unsafe.Pointer(p + 4)) &= uint32(4294967294)
		v1 = _sqlite3ExprListDup(tls, db, pEList, 0)
		(*TSelect)(unsafe.Pointer(p)).FpGroupBy = v1
		pGroupBy = v1
		if pGroupBy != 0 {
			i = 0
			for {
				if !(i < (*TExprList)(unsafe.Pointer(pGroupBy)).FnExpr) {
					break
				}
				*(*Tu16)(unsafe.Pointer(pGroupBy + 8 + uintptr(i)*32 + 24)) = uint16(i + 1)
				goto _18
			_18:
				;
				i = i + 1
			}
		}
		*(*Tu32)(unsafe.Pointer(p + 4)) |= uint32(SF_Aggregate)
		sDistinct.FisTnct = uint8(2)
	}
	if (*(*TSortCtx)(unsafe.Pointer(bp))).FpOrderBy != 0 {
		pKeyInfo = _sqlite3KeyInfoFromExprList(tls, pParse, (*(*TSortCtx)(unsafe.Pointer(bp))).FpOrderBy, 0, (*TExprList)(unsafe.Pointer(pEList)).FnExpr)
		v1 = pParse + 56
		v12 = *(*int32)(unsafe.Pointer(v1))
		*(*int32)(unsafe.Pointer(v1)) = *(*int32)(unsafe.Pointer(v1)) + 1
		(*(*TSortCtx)(unsafe.Pointer(bp))).FiECursor = v12
		(*(*TSortCtx)(unsafe.Pointer(bp))).FaddrSortIndex = _sqlite3VdbeAddOp4(tls, v, int32(OP_OpenEphemeral), (*(*TSortCtx)(unsafe.Pointer(bp))).FiECursor, (*TExprList)(unsafe.Pointer((*(*TSortCtx)(unsafe.Pointer(bp))).FpOrderBy)).FnExpr+1+(*TExprList)(unsafe.Pointer(pEList)).FnExpr, 0, pKeyInfo, -int32(9))
	} else {
		(*(*TSortCtx)(unsafe.Pointer(bp))).FaddrSortIndex = -int32(1)
	}
	if int32(*(*Tu8)(pDest)) == 10 {
		_sqlite3VdbeAddOp2(tls, v, int32(OP_OpenEphemeral), *(*int32)(unsafe.Add(pDest, 4)), (*TExprList)(unsafe.Pointer(pEList)).FnExpr)
		if (*TSelect)(unsafe.Pointer(p)).FselFlags&2048 != 0 {
			ii = (*TExprList)(unsafe.Pointer(pEList)).FnExpr - 1
			for {
				if !(ii > 0 && int32(uint32(*(*uint16)(unsafe.Pointer(pEList + 8 + uintptr(ii)*32 + 16 + 4))&0x40>>6)) == 0) {
					break
				}
				_sqlite3ExprDelete(tls, unsafe.Pointer(db), (*(*TExprList_item)(unsafe.Pointer(pEList + 8 + uintptr(ii)*32))).FpExpr)
				_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), (*(*TExprList_item)(unsafe.Pointer(pEList + 8 + uintptr(ii)*32))).FzEName)
				(*TExprList)(unsafe.Pointer(pEList)).FnExpr = (*TExprList)(unsafe.Pointer(pEList)).FnExpr - 1
				goto _21
			_21:
				;
				ii = ii - 1
			}
			ii = 0
			for {
				if !(ii < (*TExprList)(unsafe.Pointer(pEList)).FnExpr) {
					break
				}
				if int32(uint32(*(*uint16)(unsafe.Pointer(pEList + 8 + uintptr(ii)*32 + 16 + 4))&0x40>>6)) == 0 {
					(*TExpr)(unsafe.Pointer((*(*TExprList_item)(unsafe.Pointer(pEList + 8 + uintptr(ii)*32))).FpExpr)).Fop = uint8(TK_NULL)
				}
				goto _22
			_22:
				;
				ii = ii + 1
			}
		}
	}
	iEnd = _sqlite3VdbeMakeLabel(tls, unsafe.Pointer(pParse))
	if (*TSelect)(unsafe.Pointer(p)).FselFlags&16384 == 0 {
		(*TSelect)(unsafe.Pointer(p)).FnSelectRow = int16(320)
	}
	if (*TSelect)(unsafe.Pointer(p)).FpLimit != 0 {
		_computeLimitRegisters(tls, pParse, p, iEnd)
	}
	if (*TSelect)(unsafe.Pointer(p)).FiLimit == 0 && (*(*TSortCtx)(unsafe.Pointer(bp))).FaddrSortIndex >= 0 {
		_sqlite3VdbeChangeOpcode(tls, v, (*(*TSortCtx)(unsafe.Pointer(bp))).FaddrSortIndex, uint8(OP_SorterOpen))
		v1 = bp + 36
		*(*Tu8)(unsafe.Pointer(v1)) = Tu8(int32(*(*Tu8)(unsafe.Pointer(v1))) | int32(1))
	}
	if (*TSelect)(unsafe.Pointer(p)).FselFlags&1 != 0 {
		v1 = pParse + 56
		v12 = *(*int32)(unsafe.Pointer(v1))
		*(*int32)(unsafe.Pointer(v1)) = *(*int32)(unsafe.Pointer(v1)) + 1
		sDistinct.FtabTnct = v12
		sDistinct.FaddrTnct = _sqlite3VdbeAddOp4(tls, v, int32(OP_OpenEphemeral), sDistinct.FtabTnct, 0, 0, _sqlite3KeyInfoFromExprList(tls, pParse, (*TSelect)(unsafe.Pointer(p)).FpEList, 0, 0), -int32(9))
		_sqlite3VdbeChangeP5(tls, v, uint16(BTREE_UNORDERED))
		sDistinct.FeTnctType = uint8(WHERE_DISTINCT_UNORDERED)
	} else {
		sDistinct.FeTnctType = uint8(WHERE_DISTINCT_NOOP)
	}
	if !(isAgg != 0) && pGroupBy == 0 {
		if sDistinct.FisTnct != 0 {
			v12 = int32(WHERE_WANT_DISTINCT)
		} else {
			v12 = 0
		}
		wctrlFlags = uint16(uint32(v12) | (*TSelect)(unsafe.Pointer(p)).FselFlags&16384)
		pWin = (*TSelect)(unsafe.Pointer(p)).FpWin
		if pWin != 0 {
			_sqlite3WindowCodeInit(tls, pParse, p)
		}
		pWInfo = _sqlite3WhereBegin(tls, pParse, pTabList, pWhere, (*(*TSortCtx)(unsafe.Pointer(bp))).FpOrderBy, (*TSelect)(unsafe.Pointer(p)).FpEList, p, wctrlFlags, int32((*TSelect)(unsafe.Pointer(p)).FnSelectRow))
		if pWInfo == 0 {
			goto select_end
		}
		if int32(_sqlite3WhereOutputRowCount(tls, pWInfo)) < int32((*TSelect)(unsafe.Pointer(p)).FnSelectRow) {
			(*TSelect)(unsafe.Pointer(p)).FnSelectRow = _sqlite3WhereOutputRowCount(tls, pWInfo)
			if int32(*(*Tu8)(pDest)) <= 4 && int32(*(*Tu8)(pDest)) >= 3 {
				v1 = p + 2
				*(*TLogEst)(unsafe.Pointer(v1)) = TLogEst(int32(*(*TLogEst)(unsafe.Pointer(v1))) - int32(30))
			}
		}
		if sDistinct.FisTnct != 0 && _sqlite3WhereIsDistinct(tls, pWInfo) != 0 {
			sDistinct.FeTnctType = uint8(_sqlite3WhereIsDistinct(tls, pWInfo))
		}
		if (*(*TSortCtx)(unsafe.Pointer(bp))).FpOrderBy != 0 {
			(*(*TSortCtx)(unsafe.Pointer(bp))).FnOBSat = _sqlite3WhereIsOrdered(tls, pWInfo)
			(*(*TSortCtx)(unsafe.Pointer(bp))).FlabelOBLopt = _sqlite3WhereOrderByLimitOptLabel(tls, pWInfo)
			if (*(*TSortCtx)(unsafe.Pointer(bp))).FnOBSat == (*TExprList)(unsafe.Pointer((*(*TSortCtx)(unsafe.Pointer(bp))).FpOrderBy)).FnExpr {
				(*(*TSortCtx)(unsafe.Pointer(bp))).FpOrderBy = uintptr(0)
			}
		}
		if (*(*TSortCtx)(unsafe.Pointer(bp))).FaddrSortIndex >= 0 && (*(*TSortCtx)(unsafe.Pointer(bp))).FpOrderBy == 0 {
			_sqlite3VdbeChangeToNoop(tls, v, (*(*TSortCtx)(unsafe.Pointer(bp))).FaddrSortIndex)
		}
		if pWin != 0 {
			addrGosub = _sqlite3VdbeMakeLabel(tls, unsafe.Pointer(pParse))
			iCont = _sqlite3VdbeMakeLabel(tls, unsafe.Pointer(pParse))
			iBreak = _sqlite3VdbeMakeLabel(tls, unsafe.Pointer(pParse))
			v1 = pParse + 60
			*(*int32)(unsafe.Pointer(v1)) = *(*int32)(unsafe.Pointer(v1)) + 1
			v12 = *(*int32)(unsafe.Pointer(v1))
			regGosub = v12
			_sqlite3WindowCodeStep(tls, pParse, p, pWInfo, regGosub, addrGosub)
			_sqlite3VdbeAddOp2(tls, v, int32(OP_Goto), 0, iBreak)
			_sqlite3VdbeResolveLabel(tls, v, addrGosub)
			(*(*TSortCtx)(unsafe.Pointer(bp))).FlabelOBLopt = 0
			_selectInnerLoop(tls, pParse, p, -int32(1), unsafe.Pointer(bp), unsafe.Pointer(&sDistinct), pDest, iCont, iBreak)
			_sqlite3VdbeResolveLabel(tls, v, iCont)
			_sqlite3VdbeAddOp1(tls, v, int32(OP_Return), regGosub)
			_sqlite3VdbeResolveLabel(tls, v, iBreak)
		} else {
			_selectInnerLoop(tls, pParse, p, -int32(1), unsafe.Pointer(bp), unsafe.Pointer(&sDistinct), pDest, _sqlite3WhereContinueLabel(tls, pWInfo), _sqlite3WhereBreakLabel(tls, pWInfo))
			_sqlite3WhereEnd(tls, pWInfo)
		}
	} else {
		sortPTab = 0
		sortOut = 0
		orderByGrp = 0
		if pGroupBy != 0 {
			k = (*TExprList)(unsafe.Pointer((*TSelect)(unsafe.Pointer(p)).FpEList)).FnExpr
			pItem2 = (*TSelect)(unsafe.Pointer(p)).FpEList + 8
			for {
				if !(k > 0) {
					break
				}
				(*(*struct {
					FiOrderByCol Tu16
					FiAlias      Tu16
				})(unsafe.Pointer(pItem2 + 24))).FiAlias = uint16(0)
				goto _30
			_30:
				;
				k = k - 1
				pItem2 += 32
			}
			k = (*TExprList)(unsafe.Pointer(pGroupBy)).FnExpr
			pItem2 = pGroupBy + 8
			for {
				if !(k > 0) {
					break
				}
				(*(*struct {
					FiOrderByCol Tu16
					FiAlias      Tu16
				})(unsafe.Pointer(pItem2 + 24))).FiAlias = uint16(0)
				goto _31
			_31:
				;
				k = k - 1
				pItem2 += 32
			}
			if int32((*TSelect)(unsafe.Pointer(p)).FnSelectRow) > 66 {
				(*TSelect)(unsafe.Pointer(p)).FnSelectRow = int16(66)
			}
			if _sqlite3CopySortOrder(tls, pGroupBy, (*(*TSortCtx)(unsafe.Pointer(bp))).FpOrderBy) != 0 && _sqlite3ExprListCompare(tls, pGroupBy, (*(*TSortCtx)(unsafe.Pointer(bp))).FpOrderBy, -int32(1)) == 0 {
				orderByGrp = int32(1)
			}
		} else {
			(*TSelect)(unsafe.Pointer(p)).FnSelectRow = 0
		}
		addrEnd = _sqlite3VdbeMakeLabel(tls, unsafe.Pointer(pParse))
		pAggInfo = _sqlite3DbMallocZero(tls, db, uint64(64))
		if pAggInfo != 0 {
			_sqlite3ParserAddCleanup(tls, pParse, __ccgo_fp(_agginfoFree), pAggInfo)
		}
		if (*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed != 0 {
			goto select_end
		}
		(*TAggInfo)(unsafe.Pointer(pAggInfo)).FselId = (*TSelect)(unsafe.Pointer(p)).FselId
		*(*[56]byte)(unsafe.Pointer(bp + 48)) = [56]byte{}
		(*(*TNameContext)(unsafe.Pointer(bp + 48))).FpParse = pParse
		(*(*TNameContext)(unsafe.Pointer(bp + 48))).FpSrcList = pTabList
		*(*uintptr)(unsafe.Add(unsafe.Pointer(&(*(*TNameContext)(unsafe.Pointer(bp + 48))).FuNC), 0)) = pAggInfo
		if pGroupBy != 0 {
			v12 = (*TExprList)(unsafe.Pointer(pGroupBy)).FnExpr
		} else {
			v12 = 0
		}
		(*TAggInfo)(unsafe.Pointer(pAggInfo)).FnSortingColumn = uint32(v12)
		(*TAggInfo)(unsafe.Pointer(pAggInfo)).FpGroupBy = pGroupBy
		_sqlite3ExprAnalyzeAggList(tls, bp+48, pEList)
		_sqlite3ExprAnalyzeAggList(tls, bp+48, (*(*TSortCtx)(unsafe.Pointer(bp))).FpOrderBy)
		if pHaving != 0 {
			if pGroupBy != 0 {
				_havingToWhere(tls, pParse, p)
				pWhere = (*TSelect)(unsafe.Pointer(p)).FpWhere
			}
			_sqlite3ExprAnalyzeAggregates(tls, bp+48, pHaving)
		}
		(*TAggInfo)(unsafe.Pointer(pAggInfo)).FnAccumulator = (*TAggInfo)(unsafe.Pointer(pAggInfo)).FnColumn
		if (*TSelect)(unsafe.Pointer(p)).FpGroupBy == 0 && (*TSelect)(unsafe.Pointer(p)).FpHaving == 0 && (*TAggInfo)(unsafe.Pointer(pAggInfo)).FnFunc == 1 {
			minMaxFlag = _minMaxQuery(tls, db, (*(*TAggInfo_func)(unsafe.Pointer((*TAggInfo)(unsafe.Pointer(pAggInfo)).FaFunc))).FpFExpr, unsafe.Pointer(&pMinMaxOrderBy))
		} else {
			minMaxFlag = uint8(WHERE_ORDERBY_NORMAL)
		}
		_analyzeAggFuncArgs(tls, pAggInfo, bp+48)
		if (*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed != 0 {
			goto select_end
		}
		if pGroupBy != 0 {
			pDistinct = uintptr(0)
			distFlag = uint16(0)
			eDist = WHERE_DISTINCT_NOOP
			if (*TAggInfo)(unsafe.Pointer(pAggInfo)).FnFunc == 1 && (*(*TAggInfo_func)(unsafe.Pointer((*TAggInfo)(unsafe.Pointer(pAggInfo)).FaFunc))).FiDistinct >= 0 && (*(*TAggInfo_func)(unsafe.Pointer((*TAggInfo)(unsafe.Pointer(pAggInfo)).FaFunc))).FpFExpr != 0 && (*TExpr)(unsafe.Pointer((*(*TAggInfo_func)(unsafe.Pointer((*TAggInfo)(unsafe.Pointer(pAggInfo)).FaFunc))).FpFExpr)).Fflags&4096 == 0 && *(*uintptr)(unsafe.Pointer((*(*TAggInfo_func)(unsafe.Pointer((*TAggInfo)(unsafe.Pointer(pAggInfo)).FaFunc))).FpFExpr + 32)) != 0 {
				pExpr = (*(*TExprList_item)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer((*(*TAggInfo_func)(unsafe.Pointer((*TAggInfo)(unsafe.Pointer(pAggInfo)).FaFunc))).FpFExpr + 32)) + 8))).FpExpr
				pExpr = _sqlite3ExprDup(tls, db, pExpr, 0)
				pDistinct = _sqlite3ExprListDup(tls, db, pGroupBy, 0)
				pDistinct = _sqlite3ExprListAppend(tls, pParse, pDistinct, pExpr)
				if pDistinct != 0 {
					v12 = int32(1280)
				} else {
					v12 = 0
				}
				distFlag = uint16(v12)
			}
			v1 = pParse + 56
			v12 = *(*int32)(unsafe.Pointer(v1))
			*(*int32)(unsafe.Pointer(v1)) = *(*int32)(unsafe.Pointer(v1)) + 1
			(*TAggInfo)(unsafe.Pointer(pAggInfo)).FsortingIdx = v12
			pKeyInfo1 = _sqlite3KeyInfoFromExprList(tls, pParse, pGroupBy, 0, (*TAggInfo)(unsafe.Pointer(pAggInfo)).FnColumn)
			addrSortingIdx = _sqlite3VdbeAddOp4(tls, v, int32(OP_SorterOpen), (*TAggInfo)(unsafe.Pointer(pAggInfo)).FsortingIdx, int32((*TAggInfo)(unsafe.Pointer(pAggInfo)).FnSortingColumn), 0, pKeyInfo1, -int32(9))
			v1 = pParse + 60
			*(*int32)(unsafe.Pointer(v1)) = *(*int32)(unsafe.Pointer(v1)) + 1
			v12 = *(*int32)(unsafe.Pointer(v1))
			iUseFlag = v12
			v1 = pParse + 60
			*(*int32)(unsafe.Pointer(v1)) = *(*int32)(unsafe.Pointer(v1)) + 1
			v12 = *(*int32)(unsafe.Pointer(v1))
			iAbortFlag = v12
			v1 = pParse + 60
			*(*int32)(unsafe.Pointer(v1)) = *(*int32)(unsafe.Pointer(v1)) + 1
			v12 = *(*int32)(unsafe.Pointer(v1))
			regOutputRow = v12
			addrOutputRow = _sqlite3VdbeMakeLabel(tls, unsafe.Pointer(pParse))
			v1 = pParse + 60
			*(*int32)(unsafe.Pointer(v1)) = *(*int32)(unsafe.Pointer(v1)) + 1
			v12 = *(*int32)(unsafe.Pointer(v1))
			regReset = v12
			addrReset = _sqlite3VdbeMakeLabel(tls, unsafe.Pointer(pParse))
			iAMem = (*TParse)(unsafe.Pointer(pParse)).FnMem + 1
			*(*int32)(unsafe.Pointer(pParse + 60)) += (*TExprList)(unsafe.Pointer(pGroupBy)).FnExpr
			iBMem = (*TParse)(unsafe.Pointer(pParse)).FnMem + 1
			*(*int32)(unsafe.Pointer(pParse + 60)) += (*TExprList)(unsafe.Pointer(pGroupBy)).FnExpr
			_sqlite3VdbeAddOp2(tls, v, int32(OP_Integer), 0, iAbortFlag)
			_sqlite3VdbeAddOp3(tls, v, int32(OP_Null), 0, iAMem, iAMem+(*TExprList)(unsafe.Pointer(pGroupBy)).FnExpr-1)
			_sqlite3ExprNullRegisterRange(tls, pParse, iAMem, (*TExprList)(unsafe.Pointer(pGroupBy)).FnExpr)
			_sqlite3VdbeAddOp2(tls, v, int32(OP_Gosub), regReset, addrReset)
			if int32(sDistinct.FisTnct) == 2 {
				v12 = int32(WHERE_DISTINCTBY)
			} else {
				v12 = int32(WHERE_GROUPBY)
			}
			if orderByGrp != 0 {
				v15 = int32(WHERE_SORTBYGROUP)
			} else {
				v15 = 0
			}
			pWInfo = _sqlite3WhereBegin(tls, pParse, pTabList, pWhere, pGroupBy, pDistinct, p, uint16(v12|v15|int32(distFlag)), 0)
			if pWInfo == 0 {
				_sqlite3ExprListDelete(tls, unsafe.Pointer(db), pDistinct)
				goto select_end
			}
			if (*TParse)(unsafe.Pointer(pParse)).FpIdxEpr != 0 {
				_optimizeAggregateUseOfIndexedExpr(tls, pParse, p, pAggInfo, bp+48)
			}
			_assignAggregateRegisters(tls, pParse, pAggInfo)
			eDist = _sqlite3WhereIsDistinct(tls, pWInfo)
			if _sqlite3WhereIsOrdered(tls, pWInfo) == (*TExprList)(unsafe.Pointer(pGroupBy)).FnExpr {
				groupBySort = 0
			} else {
				if sDistinct.FisTnct != 0 && (*TSelect)(unsafe.Pointer(p)).FselFlags&1 == 0 {
					v1 = __ccgo_ts + 21890
				} else {
					v1 = __ccgo_ts + 21899
				}
				_sqlite3VdbeExplain(tls, pParse, uint8(0), __ccgo_ts+20655, libc.VaList(bp+112, v1))
				groupBySort = int32(1)
				nGroupBy = (*TExprList)(unsafe.Pointer(pGroupBy)).FnExpr
				nCol = nGroupBy
				j = nGroupBy
				i = 0
				for {
					if !(i < (*TAggInfo)(unsafe.Pointer(pAggInfo)).FnColumn) {
						break
					}
					if (*(*TAggInfo_col)(unsafe.Pointer((*TAggInfo)(unsafe.Pointer(pAggInfo)).FaCol + uintptr(i)*32))).FiSorterColumn >= j {
						nCol = nCol + 1
						j = j + 1
					}
					goto _47
				_47:
					;
					i = i + 1
				}
				regBase = _sqlite3GetTempRange(tls, pParse, nCol)
				_sqlite3ExprCodeExprList(tls, pParse, pGroupBy, regBase, 0, uint8(0))
				j = nGroupBy
				(*TAggInfo)(unsafe.Pointer(pAggInfo)).FdirectMode = uint8(1)
				i = 0
				for {
					if !(i < (*TAggInfo)(unsafe.Pointer(pAggInfo)).FnColumn) {
						break
					}
					pCol = (*TAggInfo)(unsafe.Pointer(pAggInfo)).FaCol + uintptr(i)*32
					if (*TAggInfo_col)(unsafe.Pointer(pCol)).FiSorterColumn >= j {
						_sqlite3ExprCode(tls, pParse, (*TAggInfo_col)(unsafe.Pointer(pCol)).FpCExpr, j+regBase)
						j = j + 1
					}
					goto _48
				_48:
					;
					i = i + 1
				}
				(*TAggInfo)(unsafe.Pointer(pAggInfo)).FdirectMode = uint8(0)
				regRecord = _sqlite3GetTempReg(tls, pParse)
				_sqlite3VdbeAddOp3(tls, v, int32(OP_MakeRecord), regBase, nCol, regRecord)
				_sqlite3VdbeAddOp2(tls, v, int32(OP_SorterInsert), (*TAggInfo)(unsafe.Pointer(pAggInfo)).FsortingIdx, regRecord)
				_sqlite3ReleaseTempReg(tls, pParse, regRecord)
				_sqlite3ReleaseTempRange(tls, pParse, regBase, nCol)
				_sqlite3WhereEnd(tls, pWInfo)
				v1 = pParse + 56
				v15 = *(*int32)(unsafe.Pointer(v1))
				*(*int32)(unsafe.Pointer(v1)) = *(*int32)(unsafe.Pointer(v1)) + 1
				v12 = v15
				sortPTab = v12
				(*TAggInfo)(unsafe.Pointer(pAggInfo)).FsortingIdxPTab = v12
				sortOut = _sqlite3GetTempReg(tls, pParse)
				_sqlite3VdbeAddOp3(tls, v, int32(OP_OpenPseudo), sortPTab, sortOut, nCol)
				_sqlite3VdbeAddOp2(tls, v, int32(OP_SorterSort), (*TAggInfo)(unsafe.Pointer(pAggInfo)).FsortingIdx, addrEnd)
				(*TAggInfo)(unsafe.Pointer(pAggInfo)).FuseSortingIdx = uint8(1)
			}
			if (*TParse)(unsafe.Pointer(pParse)).FpIdxEpr != 0 {
				_aggregateConvertIndexedExprRefToColumn(tls, pAggInfo)
			}
			if orderByGrp != 0 && (*Tsqlite3)(unsafe.Pointer(db)).FdbOptFlags&uint32(4) == 0 && (groupBySort != 0 || _sqlite3WhereIsSorted(tls, pWInfo) != 0) {
				(*(*TSortCtx)(unsafe.Pointer(bp))).FpOrderBy = uintptr(0)
				_sqlite3VdbeChangeToNoop(tls, v, (*(*TSortCtx)(unsafe.Pointer(bp))).FaddrSortIndex)
			}
			addrTopOfLoop = _sqlite3VdbeCurrentAddr(tls, v)
			if groupBySort != 0 {
				_sqlite3VdbeAddOp3(tls, v, int32(OP_SorterData), (*TAggInfo)(unsafe.Pointer(pAggInfo)).FsortingIdx, sortOut, sortPTab)
			}
			j = 0
			for {
				if !(j < (*TExprList)(unsafe.Pointer(pGroupBy)).FnExpr) {
					break
				}
				iOrderByCol = int32(*(*Tu16)(unsafe.Pointer(pGroupBy + 8 + uintptr(j)*32 + 24)))
				if groupBySort != 0 {
					_sqlite3VdbeAddOp3(tls, v, int32(OP_Column), sortPTab, j, iBMem+j)
				} else {
					(*TAggInfo)(unsafe.Pointer(pAggInfo)).FdirectMode = uint8(1)
					_sqlite3ExprCode(tls, pParse, (*(*TExprList_item)(unsafe.Pointer(pGroupBy + 8 + uintptr(j)*32))).FpExpr, iBMem+j)
				}
				if iOrderByCol != 0 {
					pX = (*(*TExprList_item)(unsafe.Pointer((*TSelect)(unsafe.Pointer(p)).FpEList + 8 + uintptr(iOrderByCol-1)*32))).FpExpr
					pBase = _sqlite3ExprSkipCollateAndLikely(tls, pX)
					for pBase != 0 && int32((*TExpr)(unsafe.Pointer(pBase)).Fop) == 179 {
						pX = (*TExpr)(unsafe.Pointer(pBase)).FpLeft
						pBase = _sqlite3ExprSkipCollateAndLikely(tls, pX)
					}
					if pBase != 0 && int32((*TExpr)(unsafe.Pointer(pBase)).Fop) != 170 && int32((*TExpr)(unsafe.Pointer(pBase)).Fop) != 176 {
						_sqlite3ExprToRegister(tls, pX, iAMem+j)
					}
				}
				goto _52
			_52:
				;
				j = j + 1
			}
			_sqlite3VdbeAddOp4(tls, v, int32(OP_Compare), iAMem, iBMem, (*TExprList)(unsafe.Pointer(pGroupBy)).FnExpr, _sqlite3KeyInfoRef(tls, pKeyInfo1), -int32(9))
			addr1 = _sqlite3VdbeCurrentAddr(tls, v)
			_sqlite3VdbeAddOp3(tls, v, int32(OP_Jump), addr1+1, 0, addr1+1)
			_sqlite3VdbeAddOp2(tls, v, int32(OP_Gosub), regOutputRow, addrOutputRow)
			_sqlite3ExprCodeMove(tls, pParse, iBMem, iAMem, (*TExprList)(unsafe.Pointer(pGroupBy)).FnExpr)
			_sqlite3VdbeAddOp2(tls, v, int32(OP_IfPos), iAbortFlag, addrEnd)
			_sqlite3VdbeAddOp2(tls, v, int32(OP_Gosub), regReset, addrReset)
			_sqlite3VdbeJumpHere(tls, v, addr1)
			_updateAccumulator(tls, pParse, iUseFlag, pAggInfo, eDist)
			_sqlite3VdbeAddOp2(tls, v, int32(OP_Integer), int32(1), iUseFlag)
			if groupBySort != 0 {
				_sqlite3VdbeAddOp2(tls, v, int32(OP_SorterNext), (*TAggInfo)(unsafe.Pointer(pAggInfo)).FsortingIdx, addrTopOfLoop)
			} else {
				_sqlite3WhereEnd(tls, pWInfo)
				_sqlite3VdbeChangeToNoop(tls, v, addrSortingIdx)
			}
			_sqlite3ExprListDelete(tls, unsafe.Pointer(db), pDistinct)
			_sqlite3VdbeAddOp2(tls, v, int32(OP_Gosub), regOutputRow, addrOutputRow)
			_sqlite3VdbeGoto(tls, v, addrEnd)
			addrSetAbort = _sqlite3VdbeCurrentAddr(tls, v)
			_sqlite3VdbeAddOp2(tls, v, int32(OP_Integer), int32(1), iAbortFlag)
			_sqlite3VdbeAddOp1(tls, v, int32(OP_Return), regOutputRow)
			_sqlite3VdbeResolveLabel(tls, v, addrOutputRow)
			addrOutputRow = _sqlite3VdbeCurrentAddr(tls, v)
			_sqlite3VdbeAddOp2(tls, v, int32(OP_IfPos), iUseFlag, addrOutputRow+2)
			_sqlite3VdbeAddOp1(tls, v, int32(OP_Return), regOutputRow)
			_finalizeAggFunctions(tls, pParse, pAggInfo)
			_sqlite3ExprIfFalse(tls, pParse, pHaving, addrOutputRow+1, int32(SQLITE_JUMPIFNULL))
			_selectInnerLoop(tls, pParse, p, -int32(1), unsafe.Pointer(bp), unsafe.Pointer(&sDistinct), pDest, addrOutputRow+1, addrSetAbort)
			_sqlite3VdbeAddOp1(tls, v, int32(OP_Return), regOutputRow)
			_sqlite3VdbeResolveLabel(tls, v, addrReset)
			_resetAccumulator(tls, pParse, pAggInfo)
			_sqlite3VdbeAddOp2(tls, v, int32(OP_Integer), 0, iUseFlag)
			_sqlite3VdbeAddOp1(tls, v, int32(OP_Return), regReset)
			if int32(distFlag) != 0 && eDist != WHERE_DISTINCT_NOOP {
				pF = (*TAggInfo)(unsafe.Pointer(pAggInfo)).FaFunc
				_fixDistinctOpenEph(tls, pParse, eDist, (*TAggInfo_func)(unsafe.Pointer(pF)).FiDistinct, (*TAggInfo_func)(unsafe.Pointer(pF)).FiDistAddr)
			}
		} else {
			v1 = _isSimpleCount(tls, p, pAggInfo)
			pTab1 = v1
			if v1 != 0 {
				iDb1 = _sqlite3SchemaToIndex(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, (*TTable)(unsafe.Pointer(pTab1)).FpSchema)
				v3 = pParse + 56
				v12 = *(*int32)(unsafe.Pointer(v3))
				*(*int32)(unsafe.Pointer(v3)) = *(*int32)(unsafe.Pointer(v3)) + 1
				iCsr = v12
				pKeyInfo2 = uintptr(0)
				pBest = uintptr(0)
				iRoot = (*TTable)(unsafe.Pointer(pTab1)).Ftnum
				_sqlite3CodeVerifySchema(tls, pParse, iDb1)
				_sqlite3TableLock(tls, pParse, iDb1, (*TTable)(unsafe.Pointer(pTab1)).Ftnum, uint8(0), (*TTable)(unsafe.Pointer(pTab1)).FzName)
				if !((*TTable)(unsafe.Pointer(pTab1)).FtabFlags&uint32(128) == uint32(0)) {
					pBest = _sqlite3PrimaryKeyIndex(tls, pTab1)
				}
				if !(int32(*(*uint32)(unsafe.Pointer((*TSelect)(unsafe.Pointer(p)).FpSrc + 8 + 24 + 4))&0x1>>0) != 0) {
					pIdx = (*TTable)(unsafe.Pointer(pTab1)).FpIndex
					for {
						if !(pIdx != 0) {
							break
						}
						if int32(uint32(*(*uint16)(unsafe.Pointer(pIdx + 100))&0x4>>2)) == 0 && int32((*TIndex)(unsafe.Pointer(pIdx)).FszIdxRow) < int32((*TTable)(unsafe.Pointer(pTab1)).FszTabRow) && (*TIndex)(unsafe.Pointer(pIdx)).FpPartIdxWhere == 0 && (!(pBest != 0) || int32((*TIndex)(unsafe.Pointer(pIdx)).FszIdxRow) < int32((*TIndex)(unsafe.Pointer(pBest)).FszIdxRow)) {
							pBest = pIdx
						}
						goto _56
					_56:
						;
						pIdx = (*TIndex)(unsafe.Pointer(pIdx)).FpNext
					}
				}
				if pBest != 0 {
					iRoot = (*TIndex)(unsafe.Pointer(pBest)).Ftnum
					pKeyInfo2 = _sqlite3KeyInfoOfIndex(tls, pParse, pBest)
				}
				_sqlite3VdbeAddOp4Int(tls, v, int32(OP_OpenRead), iCsr, int32(iRoot), iDb1, int32(1))
				if pKeyInfo2 != 0 {
					_sqlite3VdbeChangeP4(tls, v, -int32(1), pKeyInfo2, -int32(9))
				}
				_assignAggregateRegisters(tls, pParse, pAggInfo)
				_sqlite3VdbeAddOp2(tls, v, int32(OP_Count), iCsr, (*TAggInfo)(unsafe.Pointer(pAggInfo)).FiFirstReg+(*TAggInfo)(unsafe.Pointer(pAggInfo)).FnColumn+0)
				_sqlite3VdbeAddOp1(tls, v, int32(OP_Close), iCsr)
				_explainSimpleCount(tls, pParse, pTab1, pBest)
			} else {
				regAcc = 0
				pDistinct1 = uintptr(0)
				distFlag1 = uint16(0)
				if (*TAggInfo)(unsafe.Pointer(pAggInfo)).FnAccumulator != 0 {
					i = 0
					for {
						if !(i < (*TAggInfo)(unsafe.Pointer(pAggInfo)).FnFunc) {
							break
						}
						if (*TExpr)(unsafe.Pointer((*(*TAggInfo_func)(unsafe.Pointer((*TAggInfo)(unsafe.Pointer(pAggInfo)).FaFunc + uintptr(i)*32))).FpFExpr)).Fflags&uint32(16777216) != 0 {
							goto _57
						}
						if (*TFuncDef)(unsafe.Pointer((*(*TAggInfo_func)(unsafe.Pointer((*TAggInfo)(unsafe.Pointer(pAggInfo)).FaFunc + uintptr(i)*32))).FpFunc)).FfuncFlags&32 != 0 {
							break
						}
						goto _57
					_57:
						;
						i = i + 1
					}
					if i == (*TAggInfo)(unsafe.Pointer(pAggInfo)).FnFunc {
						v1 = pParse + 60
						*(*int32)(unsafe.Pointer(v1)) = *(*int32)(unsafe.Pointer(v1)) + 1
						v12 = *(*int32)(unsafe.Pointer(v1))
						regAcc = v12
						_sqlite3VdbeAddOp2(tls, v, int32(OP_Integer), 0, regAcc)
					}
				} else {
					if (*TAggInfo)(unsafe.Pointer(pAggInfo)).FnFunc == 1 && (*(*TAggInfo_func)(unsafe.Pointer((*TAggInfo)(unsafe.Pointer(pAggInfo)).FaFunc))).FiDistinct >= 0 {
						pDistinct1 = *(*uintptr)(unsafe.Pointer((*(*TAggInfo_func)(unsafe.Pointer((*TAggInfo)(unsafe.Pointer(pAggInfo)).FaFunc))).FpFExpr + 32))
						if pDistinct1 != 0 {
							v12 = int32(1280)
						} else {
							v12 = 0
						}
						distFlag1 = uint16(v12)
					}
				}
				_assignAggregateRegisters(tls, pParse, pAggInfo)
				_resetAccumulator(tls, pParse, pAggInfo)
				pWInfo = _sqlite3WhereBegin(tls, pParse, pTabList, pWhere, pMinMaxOrderBy, pDistinct1, p, uint16(int32(minMaxFlag)|int32(distFlag1)), 0)
				if pWInfo == 0 {
					goto select_end
				}
				eDist1 = _sqlite3WhereIsDistinct(tls, pWInfo)
				_updateAccumulator(tls, pParse, regAcc, pAggInfo, eDist1)
				if eDist1 != WHERE_DISTINCT_NOOP {
					pF1 = (*TAggInfo)(unsafe.Pointer(pAggInfo)).FaFunc
					if pF1 != 0 {
						_fixDistinctOpenEph(tls, pParse, eDist1, (*TAggInfo_func)(unsafe.Pointer(pF1)).FiDistinct, (*TAggInfo_func)(unsafe.Pointer(pF1)).FiDistAddr)
					}
				}
				if regAcc != 0 {
					_sqlite3VdbeAddOp2(tls, v, int32(OP_Integer), int32(1), regAcc)
				}
				if minMaxFlag != 0 {
					_sqlite3WhereMinMaxOptEarlyOut(tls, v, pWInfo)
				}
				_sqlite3WhereEnd(tls, pWInfo)
				_finalizeAggFunctions(tls, pParse, pAggInfo)
			}
			(*(*TSortCtx)(unsafe.Pointer(bp))).FpOrderBy = uintptr(0)
			_sqlite3ExprIfFalse(tls, pParse, pHaving, addrEnd, int32(SQLITE_JUMPIFNULL))
			_selectInnerLoop(tls, pParse, p, -int32(1), nil, nil, pDest, addrEnd, addrEnd)
		}
		_sqlite3VdbeResolveLabel(tls, v, addrEnd)
	}
	if int32(sDistinct.FeTnctType) == 3 {
		_explainTempTable(tls, pParse, __ccgo_ts+21890)
	}
	if (*(*TSortCtx)(unsafe.Pointer(bp))).FpOrderBy != 0 {
		_generateSortTail(tls, pParse, p, unsafe.Pointer(bp), (*TExprList)(unsafe.Pointer(pEList)).FnExpr, pDest)
	}
	_sqlite3VdbeResolveLabel(tls, v, iEnd)
	rc = libc.BoolInt32((*TParse)(unsafe.Pointer(pParse)).FnErr > 0)
	goto select_end
select_end:
	;
	_sqlite3ExprListDelete(tls, unsafe.Pointer(db), pMinMaxOrderBy)
	_sqlite3VdbeExplainPop(tls, pParse)
	return rc
}

func _sqlite3SrcListAppendFromTerm(tls *libc.TLS, pParse uintptr, p uintptr, pTable uintptr, pDatabase uintptr, pAlias unsafe.Pointer, pSubquery uintptr, pOnUsing uintptr) (r uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var db, pItem, pToken, v1 uintptr
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	if !(p != 0) && pOnUsing != 0 && ((*TOnOrUsing)(unsafe.Pointer(pOnUsing)).FpOn != 0 || (*TOnOrUsing)(unsafe.Pointer(pOnUsing)).FpUsing != 0) {
		if (*TOnOrUsing)(unsafe.Pointer(pOnUsing)).FpOn != 0 {
			v1 = __ccgo_ts + 16171
		} else {
			v1 = __ccgo_ts + 16174
		}
		_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+16180, libc.VaList(bp+8, v1))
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

func _sqlite3Update(tls *libc.TLS, pParse uintptr, pTabList uintptr, pChanges uintptr, pWhere uintptr, onError int32, pOrderBy uintptr, pLimit uintptr, pUpsert uintptr) {
	bp := tls.Alloc(96)
	defer tls.Free(96)
	var aRegIdx, aToOpen, aXRef, db, pIdx, pKeyInfo, pPk, pRowidExpr, pTab, pTrigger, pWInfo, v, v4 uintptr
	var addrOnce, addrOpen, addrTop, bFinishSeek, bProgress, bReplace, eOnePass, flags, hasFK, i, iBaseCur, iCur, iDataCur, iDb, iEph, iIdxCur, iNotUsed1, iNotUsed2, iPk, iRowidExpr, isView, j, k, labelBreak, labelContinue, nAllIdx, nChangeFrom, nEphCol, nIdx, nKey, nOff, newmask, rc, reg, regKey, regNew, regNewRowid, regOld, regOldRowid, regRowCount, regRowSet, tmask, v1, v2 int32
	var chngKey, chngPk, chngRowid, v8 Tu8
	var colFlags, oldmask Tu32
	var nPk Ti16
	var v12 uint64
	var v42 uint32
	var _ [2]int32
	var _ TAuthContext
	var _ TNameContext
	addrTop = 0
	pWInfo = uintptr(0)
	aRegIdx = uintptr(0)
	aXRef = uintptr(0)
	pRowidExpr = uintptr(0)
	iRowidExpr = -int32(1)
	iEph = 0
	nKey = 0
	addrOpen = 0
	iPk = 0
	nPk = 0
	bReplace = 0
	bFinishSeek = int32(1)
	nChangeFrom = 0
	regRowCount = 0
	regOldRowid = 0
	regNewRowid = 0
	regNew = 0
	regOld = 0
	regRowSet = 0
	regKey = 0
	*(*[16]byte)(unsafe.Pointer(bp)) = [16]byte{}
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	if (*TParse)(unsafe.Pointer(pParse)).FnErr != 0 {
		goto update_cleanup
	}
	pTab = _sqlite3SrcListLookup(tls, pParse, pTabList)
	if pTab == 0 {
		goto update_cleanup
	}
	iDb = _sqlite3SchemaToIndex(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, (*TTable)(unsafe.Pointer(pTab)).FpSchema)
	pTrigger = _sqlite3TriggersExist(tls, pParse, pTab, int32(TK_UPDATE), pChanges, unsafe.Pointer(&tmask))
	isView = libc.BoolInt32(int32((*TTable)(unsafe.Pointer(pTab)).FeTabType) == 2)
	if (*TSrcList)(unsafe.Pointer(pTabList)).FnSrc > 1 {
		v1 = (*TExprList)(unsafe.Pointer(pChanges)).FnExpr
	} else {
		v1 = 0
	}
	nChangeFrom = v1
	if _sqlite3ViewGetColumnNames(tls, pParse, pTab) != 0 {
		goto update_cleanup
	}
	if _sqlite3IsReadOnly(tls, pParse, pTab, pTrigger) != 0 {
		goto update_cleanup
	}
	v4 = pParse + 56
	v2 = *(*int32)(unsafe.Pointer(v4))
	*(*int32)(unsafe.Pointer(v4)) = *(*int32)(unsafe.Pointer(v4)) + 1
	v1 = v2
	iDataCur = v1
	iBaseCur = v1
	iIdxCur = iDataCur + 1
	if (*TTable)(unsafe.Pointer(pTab)).FtabFlags&128 == 0 {
		v4 = uintptr(0)
	} else {
		v4 = _sqlite3PrimaryKeyIndex(tls, pTab)
	}
	pPk = v4
	nIdx = 0
	pIdx = (*TTable)(unsafe.Pointer(pTab)).FpIndex
	for {
		if !(pIdx != 0) {
			break
		}
		if pPk == pIdx {
			iDataCur = (*TParse)(unsafe.Pointer(pParse)).FnTab
		}
		(*TParse)(unsafe.Pointer(pParse)).FnTab = (*TParse)(unsafe.Pointer(pParse)).FnTab + 1
		goto _6
	_6:
		;
		pIdx = (*TIndex)(unsafe.Pointer(pIdx)).FpNext
		nIdx = nIdx + 1
	}
	if pUpsert != 0 {
		iDataCur = (*TUpsert)(unsafe.Pointer(pUpsert)).FiDataCur
		iIdxCur = (*TUpsert)(unsafe.Pointer(pUpsert)).FiIdxCur
		(*TParse)(unsafe.Pointer(pParse)).FnTab = iBaseCur
	}
	(*(*TSrcItem)(unsafe.Pointer(pTabList + 8))).FiCursor = iDataCur
	aXRef = _sqlite3DbMallocRawNN(tls, db, uint64(uint64(4)*uint64(int32((*TTable)(unsafe.Pointer(pTab)).FnCol)+nIdx+int32(1))+uint64(nIdx)+2))
	if aXRef == 0 {
		goto update_cleanup
	}
	aRegIdx = aXRef + uintptr((*TTable)(unsafe.Pointer(pTab)).FnCol)*4
	aToOpen = aRegIdx + uintptr(nIdx)*4 + uintptr(4)
	libc.Xmemset(tls, aToOpen, int32(1), uint64(nIdx+1))
	*(*Tu8)(unsafe.Pointer(aToOpen + uintptr(nIdx+1))) = uint8(0)
	i = 0
	for {
		if !(i < int32((*TTable)(unsafe.Pointer(pTab)).FnCol)) {
			break
		}
		*(*int32)(unsafe.Pointer(aXRef + uintptr(i)*4)) = -int32(1)
		goto _7
	_7:
		;
		i = i + 1
	}
	*(*[56]byte)(unsafe.Pointer(bp + 16)) = [56]byte{}
	(*(*TNameContext)(unsafe.Pointer(bp + 16))).FpParse = pParse
	(*(*TNameContext)(unsafe.Pointer(bp + 16))).FpSrcList = pTabList
	*(*uintptr)(unsafe.Add(unsafe.Pointer(&(*(*TNameContext)(unsafe.Pointer(bp + 16))).FuNC), 0)) = pUpsert
	(*(*TNameContext)(unsafe.Pointer(bp + 16))).FncFlags = int32(NC_UUpsert)
	v = _sqlite3GetVdbe(tls, pParse)
	if v == 0 {
		goto update_cleanup
	}
	v8 = uint8(0)
	chngPk = v8
	chngRowid = v8
	i = 0
	for {
		if !(i < (*TExprList)(unsafe.Pointer(pChanges)).FnExpr) {
			break
		}
		if nChangeFrom == 0 && _sqlite3ResolveExprNames(tls, bp+16, (*(*TExprList_item)(unsafe.Pointer(pChanges + 8 + uintptr(i)*32))).FpExpr) != 0 {
			goto update_cleanup
		}
		j = _sqlite3ColumnIndex(tls, pTab, (*(*TExprList_item)(unsafe.Pointer(pChanges + 8 + uintptr(i)*32))).FzEName)
		if j >= 0 {
			if j == int32((*TTable)(unsafe.Pointer(pTab)).FiPKey) {
				chngRowid = uint8(1)
				pRowidExpr = (*(*TExprList_item)(unsafe.Pointer(pChanges + 8 + uintptr(i)*32))).FpExpr
				iRowidExpr = i
			} else {
				if pPk != 0 && int32((*(*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer(pTab)).FaCol + uintptr(j)*16))).FcolFlags)&1 != 0 {
					chngPk = uint8(1)
				} else {
					if int32((*(*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer(pTab)).FaCol + uintptr(j)*16))).FcolFlags)&96 != 0 {
						_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+22752, libc.VaList(bp+88, (*(*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer(pTab)).FaCol + uintptr(j)*16))).FzCnName))
						goto update_cleanup
					}
				}
			}
			*(*int32)(unsafe.Pointer(aXRef + uintptr(j)*4)) = i
		} else {
			if pPk == 0 && _sqlite3IsRowid(tls, (*(*TExprList_item)(unsafe.Pointer(pChanges + 8 + uintptr(i)*32))).FzEName) != 0 {
				j = -int32(1)
				chngRowid = uint8(1)
				pRowidExpr = (*(*TExprList_item)(unsafe.Pointer(pChanges + 8 + uintptr(i)*32))).FpExpr
				iRowidExpr = i
			} else {
				_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+12024, libc.VaList(bp+88, (*(*TExprList_item)(unsafe.Pointer(pChanges + 8 + uintptr(i)*32))).FzEName))
				libc.SetBitFieldPtr16Uint32(pParse+40, uint32(1), 8, 0x100)
				goto update_cleanup
			}
		}
		if j < 0 {
			v4 = __ccgo_ts + 8271
		} else {
			v4 = (*(*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer(pTab)).FaCol + uintptr(j)*16))).FzCnName
		}
		rc = _sqlite3AuthCheck(tls, pParse, int32(SQLITE_UPDATE), (*TTable)(unsafe.Pointer(pTab)).FzName, v4, (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb)*32))).FzDbSName)
		if rc == 1 {
			goto update_cleanup
		} else {
			if rc == 2 {
				*(*int32)(unsafe.Pointer(aXRef + uintptr(j)*4)) = -int32(1)
			}
		}
		goto _9
	_9:
		;
		i = i + 1
	}
	chngKey = uint8(int32(chngRowid) + int32(chngPk))
	if (*TTable)(unsafe.Pointer(pTab)).FtabFlags&96 != 0 {
		for cond := true; cond; cond = bProgress != 0 {
			bProgress = 0
			i = 0
			for {
				if !(i < int32((*TTable)(unsafe.Pointer(pTab)).FnCol)) {
					break
				}
				if *(*int32)(unsafe.Pointer(aXRef + uintptr(i)*4)) >= 0 {
					goto _11
				}
				if int32((*(*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer(pTab)).FaCol + uintptr(i)*16))).FcolFlags)&96 == 0 {
					goto _11
				}
				if _sqlite3ExprReferencesUpdatedColumn(tls, _sqlite3ColumnExpr(tls, pTab, (*TTable)(unsafe.Pointer(pTab)).FaCol+uintptr(i)*16), aXRef, int32(chngRowid)) != 0 {
					*(*int32)(unsafe.Pointer(aXRef + uintptr(i)*4)) = int32(99999)
					bProgress = int32(1)
				}
				goto _11
			_11:
				;
				i = i + 1
			}
		}
	}
	if int32((*TTable)(unsafe.Pointer(pTab)).FeTabType) == 1 {
		v12 = uint64(18446744073709551615)
	} else {
		v12 = uint64(0)
	}
	(*(*TSrcItem)(unsafe.Pointer(pTabList + 8))).FcolUsed = v12
	hasFK = _sqlite3FkRequired(tls, pParse, pTab, aXRef, int32(chngKey))
	if onError == 5 {
		bReplace = int32(1)
	}
	nAllIdx = 0
	pIdx = (*TTable)(unsafe.Pointer(pTab)).FpIndex
	for {
		if !(pIdx != 0) {
			break
		}
		if chngKey != 0 || hasFK > 1 || pIdx == pPk || _indexWhereClauseMightChange(tls, pIdx, aXRef, int32(chngRowid)) != 0 {
			v4 = pParse + 60
			*(*int32)(unsafe.Pointer(v4)) = *(*int32)(unsafe.Pointer(v4)) + 1
			v1 = *(*int32)(unsafe.Pointer(v4))
			reg = v1
			*(*int32)(unsafe.Pointer(pParse + 60)) += int32((*TIndex)(unsafe.Pointer(pIdx)).FnColumn)
		} else {
			reg = 0
			i = 0
			for {
				if !(i < int32((*TIndex)(unsafe.Pointer(pIdx)).FnKeyCol)) {
					break
				}
				if _indexColumnIsBeingUpdated(tls, pIdx, i, aXRef, int32(chngRowid)) != 0 {
					v4 = pParse + 60
					*(*int32)(unsafe.Pointer(v4)) = *(*int32)(unsafe.Pointer(v4)) + 1
					v1 = *(*int32)(unsafe.Pointer(v4))
					reg = v1
					*(*int32)(unsafe.Pointer(pParse + 60)) += int32((*TIndex)(unsafe.Pointer(pIdx)).FnColumn)
					if onError == 11 && int32((*TIndex)(unsafe.Pointer(pIdx)).FonError) == 5 {
						bReplace = int32(1)
					}
					break
				}
				goto _16
			_16:
				;
				i = i + 1
			}
		}
		if reg == 0 {
			*(*Tu8)(unsafe.Pointer(aToOpen + uintptr(nAllIdx+1))) = uint8(0)
		}
		*(*int32)(unsafe.Pointer(aRegIdx + uintptr(nAllIdx)*4)) = reg
		goto _13
	_13:
		;
		pIdx = (*TIndex)(unsafe.Pointer(pIdx)).FpNext
		nAllIdx = nAllIdx + 1
	}
	v4 = pParse + 60
	*(*int32)(unsafe.Pointer(v4)) = *(*int32)(unsafe.Pointer(v4)) + 1
	v1 = *(*int32)(unsafe.Pointer(v4))
	*(*int32)(unsafe.Pointer(aRegIdx + uintptr(nAllIdx)*4)) = v1
	if bReplace != 0 {
		libc.Xmemset(tls, aToOpen, int32(1), uint64(nIdx+1))
	}
	if int32((*TParse)(unsafe.Pointer(pParse)).Fnested) == 0 {
		_sqlite3VdbeCountChanges(tls, v)
	}
	_sqlite3BeginWriteOperation(tls, pParse, libc.BoolInt32(pTrigger != 0 || hasFK != 0), iDb)
	if !(int32((*TTable)(unsafe.Pointer(pTab)).FeTabType) == int32(1)) {
		regRowSet = *(*int32)(unsafe.Pointer(aRegIdx + uintptr(nAllIdx)*4))
		v4 = pParse + 60
		*(*int32)(unsafe.Pointer(v4)) = *(*int32)(unsafe.Pointer(v4)) + 1
		v2 = *(*int32)(unsafe.Pointer(v4))
		v1 = v2
		regNewRowid = v1
		regOldRowid = v1
		if chngPk != 0 || pTrigger != 0 || hasFK != 0 {
			regOld = (*TParse)(unsafe.Pointer(pParse)).FnMem + 1
			*(*int32)(unsafe.Pointer(pParse + 60)) += int32((*TTable)(unsafe.Pointer(pTab)).FnCol)
		}
		if chngKey != 0 || pTrigger != 0 || hasFK != 0 {
			v4 = pParse + 60
			*(*int32)(unsafe.Pointer(v4)) = *(*int32)(unsafe.Pointer(v4)) + 1
			v1 = *(*int32)(unsafe.Pointer(v4))
			regNewRowid = v1
		}
		regNew = (*TParse)(unsafe.Pointer(pParse)).FnMem + 1
		*(*int32)(unsafe.Pointer(pParse + 60)) += int32((*TTable)(unsafe.Pointer(pTab)).FnCol)
	}
	if isView != 0 {
		_sqlite3AuthContextPush(tls, pParse, unsafe.Pointer(bp), (*TTable)(unsafe.Pointer(pTab)).FzName)
	}
	if nChangeFrom == 0 && isView != 0 {
		_sqlite3MaterializeView(tls, pParse, pTab, pWhere, pOrderBy, pLimit, iDataCur)
		pOrderBy = uintptr(0)
		pLimit = uintptr(0)
	}
	if nChangeFrom == 0 && _sqlite3ResolveExprNames(tls, bp+16, pWhere) != 0 {
		goto update_cleanup
	}
	if int32((*TTable)(unsafe.Pointer(pTab)).FeTabType) == 1 {
		_updateVirtualTable(tls, pParse, pTabList, pTab, pChanges, pRowidExpr, aXRef, pWhere, onError)
		goto update_cleanup
	}
	v1 = _sqlite3VdbeMakeLabel(tls, unsafe.Pointer(pParse))
	labelBreak = v1
	labelContinue = v1
	if (*Tsqlite3)(unsafe.Pointer(db)).Fflags&uint64(4294967296) != 0 && !((*TParse)(unsafe.Pointer(pParse)).FpTriggerTab != 0) && !((*TParse)(unsafe.Pointer(pParse)).Fnested != 0) && !(int32(Tbft(*(*uint16)(unsafe.Pointer(pParse + 40))&0x8>>3)) != 0) && pUpsert == 0 {
		v4 = pParse + 60
		*(*int32)(unsafe.Pointer(v4)) = *(*int32)(unsafe.Pointer(v4)) + 1
		v1 = *(*int32)(unsafe.Pointer(v4))
		regRowCount = v1
		_sqlite3VdbeAddOp2(tls, v, int32(OP_Integer), 0, regRowCount)
	}
	if nChangeFrom == 0 && (*TTable)(unsafe.Pointer(pTab)).FtabFlags&128 == 0 {
		_sqlite3VdbeAddOp3(tls, v, int32(OP_Null), 0, regRowSet, regOldRowid)
		v4 = pParse + 56
		v1 = *(*int32)(unsafe.Pointer(v4))
		*(*int32)(unsafe.Pointer(v4)) = *(*int32)(unsafe.Pointer(v4)) + 1
		iEph = v1
		addrOpen = _sqlite3VdbeAddOp3(tls, v, int32(OP_OpenEphemeral), iEph, 0, regRowSet)
	} else {
		if pPk != 0 {
			v1 = int32((*TIndex)(unsafe.Pointer(pPk)).FnKeyCol)
		} else {
			v1 = 0
		}
		nPk = int16(v1)
		iPk = (*TParse)(unsafe.Pointer(pParse)).FnMem + 1
		*(*int32)(unsafe.Pointer(pParse + 60)) += int32(nPk)
		*(*int32)(unsafe.Pointer(pParse + 60)) += nChangeFrom
		v4 = pParse + 60
		*(*int32)(unsafe.Pointer(v4)) = *(*int32)(unsafe.Pointer(v4)) + 1
		v1 = *(*int32)(unsafe.Pointer(v4))
		regKey = v1
		if pUpsert == 0 {
			if isView != 0 {
				v1 = int32((*TTable)(unsafe.Pointer(pTab)).FnCol)
			} else {
				v1 = 0
			}
			nEphCol = int32(nPk) + nChangeFrom + v1
			v4 = pParse + 56
			v2 = *(*int32)(unsafe.Pointer(v4))
			*(*int32)(unsafe.Pointer(v4)) = *(*int32)(unsafe.Pointer(v4)) + 1
			iEph = v2
			if pPk != 0 {
				_sqlite3VdbeAddOp3(tls, v, int32(OP_Null), 0, iPk, iPk+int32(nPk)-1)
			}
			addrOpen = _sqlite3VdbeAddOp2(tls, v, int32(OP_OpenEphemeral), iEph, nEphCol)
			if pPk != 0 {
				pKeyInfo = _sqlite3KeyInfoOfIndex(tls, pParse, pPk)
				if pKeyInfo != 0 {
					(*TKeyInfo)(unsafe.Pointer(pKeyInfo)).FnAllField = uint16(nEphCol)
					_sqlite3VdbeAppendP4(tls, v, pKeyInfo, -int32(9))
				}
			}
			if nChangeFrom != 0 {
				_updateFromSelect(tls, pParse, iEph, pPk, pChanges, pTabList, pWhere, pOrderBy, pLimit)
				if isView != 0 {
					iDataCur = iEph
				}
			}
		}
	}
	if nChangeFrom != 0 {
		_sqlite3MultiWrite(tls, pParse)
		eOnePass = ONEPASS_OFF
		nKey = int32(nPk)
		regKey = iPk
	} else {
		if pUpsert != 0 {
			pWInfo = uintptr(0)
			eOnePass = int32(ONEPASS_SINGLE)
			_sqlite3ExprIfFalse(tls, pParse, pWhere, labelBreak, int32(SQLITE_JUMPIFNULL))
			bFinishSeek = 0
		} else {
			flags = int32(WHERE_ONEPASS_DESIRED)
			if !((*TParse)(unsafe.Pointer(pParse)).Fnested != 0) && !(pTrigger != 0) && !(hasFK != 0) && !(chngKey != 0) && !(bReplace != 0) && (pWhere == 0 || !((*TExpr)(unsafe.Pointer(pWhere)).Fflags&uint32(4194304) != uint32(0))) {
				flags = flags | 8
			}
			pWInfo = _sqlite3WhereBegin(tls, pParse, pTabList, pWhere, uintptr(0), uintptr(0), uintptr(0), uint16(flags), iIdxCur)
			if pWInfo == 0 {
				goto update_cleanup
			}
			eOnePass = _sqlite3WhereOkOnePass(tls, pWInfo, bp+72)
			bFinishSeek = _sqlite3WhereUsesDeferredSeek(tls, pWInfo)
			if eOnePass != 1 {
				_sqlite3MultiWrite(tls, pParse)
				if eOnePass == 2 {
					iCur = (*(*[2]int32)(unsafe.Pointer(bp + 72)))[int32(1)]
					if iCur >= 0 && iCur != iDataCur && *(*Tu8)(unsafe.Pointer(aToOpen + uintptr(iCur-iBaseCur))) != 0 {
						eOnePass = ONEPASS_OFF
					}
				}
			}
		}
		if (*TTable)(unsafe.Pointer(pTab)).FtabFlags&128 == 0 {
			_sqlite3VdbeAddOp2(tls, v, int32(OP_Rowid), iDataCur, regOldRowid)
			if eOnePass == ONEPASS_OFF {
				v4 = pParse + 60
				*(*int32)(unsafe.Pointer(v4)) = *(*int32)(unsafe.Pointer(v4)) + 1
				v1 = *(*int32)(unsafe.Pointer(v4))
				*(*int32)(unsafe.Pointer(aRegIdx + uintptr(nAllIdx)*4)) = v1
				_sqlite3VdbeAddOp3(tls, v, int32(OP_Insert), iEph, regRowSet, regOldRowid)
			} else {
				if addrOpen != 0 {
					_sqlite3VdbeChangeToNoop(tls, v, addrOpen)
				}
			}
		} else {
			i = 0
			for {
				if !(i < int32(nPk)) {
					break
				}
				_sqlite3ExprCodeGetColumnOfTable(tls, v, pTab, iDataCur, int32(*(*Ti16)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pPk)).FaiColumn + uintptr(i)*2))), iPk+i)
				goto _39
			_39:
				;
				i = i + 1
			}
			if eOnePass != 0 {
				if addrOpen != 0 {
					_sqlite3VdbeChangeToNoop(tls, v, addrOpen)
				}
				nKey = int32(nPk)
				regKey = iPk
			} else {
				_sqlite3VdbeAddOp4(tls, v, int32(OP_MakeRecord), iPk, int32(nPk), regKey, _sqlite3IndexAffinityStr(tls, db, pPk), int32(nPk))
				_sqlite3VdbeAddOp4Int(tls, v, int32(OP_IdxInsert), iEph, regKey, iPk, int32(nPk))
			}
		}
	}
	if pUpsert == 0 {
		if nChangeFrom == 0 && eOnePass != 2 {
			_sqlite3WhereEnd(tls, pWInfo)
		}
		if !(isView != 0) {
			addrOnce = 0
			iNotUsed1 = 0
			iNotUsed2 = 0
			if eOnePass != ONEPASS_OFF {
				if (*(*[2]int32)(unsafe.Pointer(bp + 72)))[0] >= 0 {
					*(*Tu8)(unsafe.Pointer(aToOpen + uintptr((*(*[2]int32)(unsafe.Pointer(bp + 72)))[0]-iBaseCur))) = uint8(0)
				}
				if (*(*[2]int32)(unsafe.Pointer(bp + 72)))[int32(1)] >= 0 {
					*(*Tu8)(unsafe.Pointer(aToOpen + uintptr((*(*[2]int32)(unsafe.Pointer(bp + 72)))[int32(1)]-iBaseCur))) = uint8(0)
				}
			}
			if eOnePass == 2 && nIdx-libc.BoolInt32((*(*[2]int32)(unsafe.Pointer(bp + 72)))[int32(1)] >= 0) > 0 {
				addrOnce = _sqlite3VdbeAddOp0(tls, v, int32(OP_Once))
			}
			_sqlite3OpenTableAndIndices(tls, pParse, pTab, int32(OP_OpenWrite), uint8(0), iBaseCur, aToOpen, unsafe.Pointer(&iNotUsed1), unsafe.Pointer(&iNotUsed2))
			if addrOnce != 0 {
				_sqlite3VdbeJumpHereOrPopInst(tls, v, addrOnce)
			}
		}
		if eOnePass != ONEPASS_OFF {
			if (*(*[2]int32)(unsafe.Pointer(bp + 72)))[0] != iDataCur && (*(*[2]int32)(unsafe.Pointer(bp + 72)))[int32(1)] != iDataCur {
				_sqlite3VdbeAddOp4Int(tls, v, int32(OP_NotFound), iDataCur, labelBreak, regKey, nKey)
			}
			if eOnePass != 1 {
				labelContinue = _sqlite3VdbeMakeLabel(tls, unsafe.Pointer(pParse))
			}
			if pPk != 0 {
				v1 = regKey
			} else {
				v1 = regOldRowid
			}
			_sqlite3VdbeAddOp2(tls, v, int32(OP_IsNull), v1, labelBreak)
		} else {
			if pPk != 0 || nChangeFrom != 0 {
				labelContinue = _sqlite3VdbeMakeLabel(tls, unsafe.Pointer(pParse))
				_sqlite3VdbeAddOp2(tls, v, int32(OP_Rewind), iEph, labelBreak)
				addrTop = _sqlite3VdbeCurrentAddr(tls, v)
				if nChangeFrom != 0 {
					if !(isView != 0) {
						if pPk != 0 {
							i = 0
							for {
								if !(i < int32(nPk)) {
									break
								}
								_sqlite3VdbeAddOp3(tls, v, int32(OP_Column), iEph, i, iPk+i)
								goto _41
							_41:
								;
								i = i + 1
							}
							_sqlite3VdbeAddOp4Int(tls, v, int32(OP_NotFound), iDataCur, labelContinue, iPk, int32(nPk))
						} else {
							_sqlite3VdbeAddOp2(tls, v, int32(OP_Rowid), iEph, regOldRowid)
							_sqlite3VdbeAddOp3(tls, v, int32(OP_NotExists), iDataCur, labelContinue, regOldRowid)
						}
					}
				} else {
					_sqlite3VdbeAddOp2(tls, v, int32(OP_RowData), iEph, regKey)
					_sqlite3VdbeAddOp4Int(tls, v, int32(OP_NotFound), iDataCur, labelContinue, regKey, 0)
				}
			} else {
				_sqlite3VdbeAddOp2(tls, v, int32(OP_Rewind), iEph, labelBreak)
				labelContinue = _sqlite3VdbeMakeLabel(tls, unsafe.Pointer(pParse))
				addrTop = _sqlite3VdbeAddOp2(tls, v, int32(OP_Rowid), iEph, regOldRowid)
				_sqlite3VdbeAddOp3(tls, v, int32(OP_NotExists), iDataCur, labelContinue, regOldRowid)
			}
		}
	}
	if chngRowid != 0 {
		if nChangeFrom == 0 {
			_sqlite3ExprCode(tls, pParse, pRowidExpr, regNewRowid)
		} else {
			_sqlite3VdbeAddOp3(tls, v, int32(OP_Column), iEph, iRowidExpr, regNewRowid)
		}
		_sqlite3VdbeAddOp1(tls, v, int32(OP_MustBeInt), regNewRowid)
		_sqlite3MayAbort(tls, pParse)
	}
	if chngPk != 0 || hasFK != 0 || pTrigger != 0 {
		if hasFK != 0 {
			v42 = _sqlite3FkOldmask(tls, pParse, pTab)
		} else {
			v42 = uint32(0)
		}
		oldmask = v42
		oldmask = oldmask | _sqlite3TriggerColmask(tls, pParse, pTrigger, pChanges, 0, int32(3), pTab, onError)
		i = 0
		for {
			if !(i < int32((*TTable)(unsafe.Pointer(pTab)).FnCol)) {
				break
			}
			colFlags = uint32((*(*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer(pTab)).FaCol + uintptr(i)*16))).FcolFlags)
			k = int32(_sqlite3TableColumnToStorage(tls, pTab, int16(i))) + regOld
			if oldmask == 4294967295 || i < 32 && oldmask&(uint32(1)<<i) != 0 || colFlags&1 != 0 {
				_sqlite3ExprCodeGetColumnOfTable(tls, v, pTab, iDataCur, i, k)
			} else {
				_sqlite3VdbeAddOp2(tls, v, int32(OP_Null), 0, k)
			}
			goto _43
		_43:
			;
			i = i + 1
		}
		if int32(chngRowid) == 0 && pPk == 0 {
			_sqlite3VdbeAddOp2(tls, v, int32(OP_Copy), regOldRowid, regNewRowid)
		}
	}
	newmask = int32(_sqlite3TriggerColmask(tls, pParse, pTrigger, pChanges, int32(1), int32(TRIGGER_BEFORE), pTab, onError))
	i = 0
	k = regNew
	for {
		if !(i < int32((*TTable)(unsafe.Pointer(pTab)).FnCol)) {
			break
		}
		if i == int32((*TTable)(unsafe.Pointer(pTab)).FiPKey) {
			_sqlite3VdbeAddOp2(tls, v, int32(OP_Null), 0, k)
		} else {
			if int32((*(*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer(pTab)).FaCol + uintptr(i)*16))).FcolFlags)&96 != 0 {
				if int32((*(*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer(pTab)).FaCol + uintptr(i)*16))).FcolFlags)&32 != 0 {
					k = k - 1
				}
			} else {
				j = *(*int32)(unsafe.Pointer(aXRef + uintptr(i)*4))
				if j >= 0 {
					if nChangeFrom != 0 {
						if isView != 0 {
							v1 = int32((*TTable)(unsafe.Pointer(pTab)).FnCol)
						} else {
							v1 = int32(nPk)
						}
						nOff = v1
						_sqlite3VdbeAddOp3(tls, v, int32(OP_Column), iEph, nOff+j, k)
					} else {
						_sqlite3ExprCode(tls, pParse, (*(*TExprList_item)(unsafe.Pointer(pChanges + 8 + uintptr(j)*32))).FpExpr, k)
					}
				} else {
					if 0 == tmask&1 || i > 31 || uint32(newmask)&(uint32(1)<<i) != 0 {
						_sqlite3ExprCodeGetColumnOfTable(tls, v, pTab, iDataCur, i, k)
						bFinishSeek = 0
					} else {
						_sqlite3VdbeAddOp2(tls, v, int32(OP_Null), 0, k)
					}
				}
			}
		}
		goto _44
	_44:
		;
		i = i + 1
		k = k + 1
	}
	if (*TTable)(unsafe.Pointer(pTab)).FtabFlags&96 != 0 {
		_sqlite3ComputeGeneratedColumns(tls, pParse, regNew, pTab)
	}
	if tmask&1 != 0 {
		_sqlite3TableAffinity(tls, v, pTab, regNew)
		_sqlite3CodeRowTrigger(tls, pParse, pTrigger, int32(TK_UPDATE), pChanges, int32(TRIGGER_BEFORE), pTab, regOldRowid, onError, labelContinue)
		if !(isView != 0) {
			if pPk != 0 {
				_sqlite3VdbeAddOp4Int(tls, v, int32(OP_NotFound), iDataCur, labelContinue, regKey, nKey)
			} else {
				_sqlite3VdbeAddOp3(tls, v, int32(OP_NotExists), iDataCur, labelContinue, regOldRowid)
			}
			i = 0
			k = regNew
			for {
				if !(i < int32((*TTable)(unsafe.Pointer(pTab)).FnCol)) {
					break
				}
				if int32((*(*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer(pTab)).FaCol + uintptr(i)*16))).FcolFlags)&96 != 0 {
					if int32((*(*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer(pTab)).FaCol + uintptr(i)*16))).FcolFlags)&32 != 0 {
						k = k - 1
					}
				} else {
					if *(*int32)(unsafe.Pointer(aXRef + uintptr(i)*4)) < 0 && i != int32((*TTable)(unsafe.Pointer(pTab)).FiPKey) {
						_sqlite3ExprCodeGetColumnOfTable(tls, v, pTab, iDataCur, i, k)
					}
				}
				goto _46
			_46:
				;
				i = i + 1
				k = k + 1
			}
			if (*TTable)(unsafe.Pointer(pTab)).FtabFlags&96 != 0 {
				_sqlite3ComputeGeneratedColumns(tls, pParse, regNew, pTab)
			}
		}
	}
	if !(isView != 0) {
		_sqlite3GenerateConstraintChecks(tls, pParse, pTab, aRegIdx, iDataCur, iIdxCur, regNewRowid, regOldRowid, chngKey, uint8(onError), labelContinue, unsafe.Pointer(&bReplace), aXRef, uintptr(0))
		if bReplace != 0 || chngKey != 0 {
			if pPk != 0 {
				_sqlite3VdbeAddOp4Int(tls, v, int32(OP_NotFound), iDataCur, labelContinue, regKey, nKey)
			} else {
				_sqlite3VdbeAddOp3(tls, v, int32(OP_NotExists), iDataCur, labelContinue, regOldRowid)
			}
		}
		if hasFK != 0 {
			_sqlite3FkCheck(tls, pParse, pTab, regOldRowid, 0, aXRef, int32(chngKey))
		}
		_sqlite3GenerateRowIndexDelete(tls, pParse, pTab, iDataCur, iIdxCur, aRegIdx, -int32(1))
		if bFinishSeek != 0 {
			_sqlite3VdbeAddOp1(tls, v, int32(OP_FinishSeek), iDataCur)
		}
		if hasFK > 1 || chngKey != 0 {
			v1 = 0
		} else {
			v1 = int32(OPFLAG_ISNOOP)
		}
		_sqlite3VdbeAddOp3(tls, v, int32(OP_Delete), iDataCur, int32(OPFLAG_ISUPDATE)|v1, regNewRowid)
		if eOnePass == 2 {
			_sqlite3VdbeChangeP5(tls, v, uint16(OPFLAG_SAVEPOSITION))
		}
		if !((*TParse)(unsafe.Pointer(pParse)).Fnested != 0) {
			_sqlite3VdbeAppendP4(tls, v, pTab, -int32(5))
		}
		if hasFK != 0 {
			_sqlite3FkCheck(tls, pParse, pTab, 0, regNewRowid, aXRef, int32(chngKey))
		}
		if eOnePass == 2 {
			v1 = int32(OPFLAG_SAVEPOSITION)
		} else {
			v1 = 0
		}
		_sqlite3CompleteInsertion(tls, pParse, pTab, iDataCur, iIdxCur, regNewRowid, aRegIdx, int32(OPFLAG_ISUPDATE)|v1, 0, 0)
		if hasFK != 0 {
			_sqlite3FkActions(tls, pParse, pTab, pChanges, regOldRowid, aXRef, int32(chngKey))
		}
	}
	if regRowCount != 0 {
		_sqlite3VdbeAddOp2(tls, v, int32(OP_AddImm), regRowCount, int32(1))
	}
	if pTrigger != 0 {
		_sqlite3CodeRowTrigger(tls, pParse, pTrigger, int32(TK_UPDATE), pChanges, int32(TRIGGER_AFTER), pTab, regOldRowid, onError, labelContinue)
	}
	if eOnePass == 1 {
	} else {
		if eOnePass == 2 {
			_sqlite3VdbeResolveLabel(tls, v, labelContinue)
			_sqlite3WhereEnd(tls, pWInfo)
		} else {
			_sqlite3VdbeResolveLabel(tls, v, labelContinue)
			_sqlite3VdbeAddOp2(tls, v, int32(OP_Next), iEph, addrTop)
		}
	}
	_sqlite3VdbeResolveLabel(tls, v, labelBreak)
	if int32((*TParse)(unsafe.Pointer(pParse)).Fnested) == 0 && (*TParse)(unsafe.Pointer(pParse)).FpTriggerTab == 0 && pUpsert == 0 {
		_sqlite3AutoincrementEnd(tls, pParse)
	}
	if regRowCount != 0 {
		_sqlite3CodeChangeCount(tls, v, regRowCount, __ccgo_ts+22788)
	}
	goto update_cleanup
update_cleanup:
	;
	_sqlite3AuthContextPop(tls, unsafe.Pointer(bp))
	_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), aXRef)
	_sqlite3SrcListDelete(tls, unsafe.Pointer(db), pTabList)
	_sqlite3ExprListDelete(tls, unsafe.Pointer(db), pChanges)
	_sqlite3ExprDelete(tls, unsafe.Pointer(db), pWhere)
	return
}

func _fts5SeekCursor(tls *libc.TLS, pCsr uintptr, bErrormsg int32) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var eStmt, rc int32
	var pTab, pTab1, v1 uintptr
	rc = SQLITE_OK
	if (*TFts5Cursor)(unsafe.Pointer(pCsr)).FpStmt == 0 {
		pTab = (*TFts5Cursor)(unsafe.Pointer(pCsr)).Fbase.FpVtab
		eStmt = _fts5StmtType(tls, pCsr)
		if bErrormsg != 0 {
			v1 = pTab + 16
		} else {
			v1 = uintptr(0)
		}
		rc = _sqlite3Fts5StorageStmt(tls, (*TFts5FullTable)(unsafe.Pointer(pTab)).FpStorage, eStmt, pCsr+56, v1)
	}
	if rc == SQLITE_OK && (*TFts5Cursor)(unsafe.Pointer(pCsr)).Fcsrflags&2 != 0 {
		pTab1 = (*TFts5Cursor)(unsafe.Pointer(pCsr)).Fbase.FpVtab
		Xsqlite3_reset(tls, (*TFts5Cursor)(unsafe.Pointer(pCsr)).FpStmt)
		Xsqlite3_bind_int64(tls, (*TFts5Cursor)(unsafe.Pointer(pCsr)).FpStmt, int32(1), _fts5CursorRowid(tls, pCsr))
		(*TFts5Config)(unsafe.Pointer((*TFts5Table)(unsafe.Pointer(pTab1)).FpConfig)).FbLock = (*TFts5Config)(unsafe.Pointer((*TFts5Table)(unsafe.Pointer(pTab1)).FpConfig)).FbLock + 1
		rc = Xsqlite3_step(tls, (*TFts5Cursor)(unsafe.Pointer(pCsr)).FpStmt)
		(*TFts5Config)(unsafe.Pointer((*TFts5Table)(unsafe.Pointer(pTab1)).FpConfig)).FbLock = (*TFts5Config)(unsafe.Pointer((*TFts5Table)(unsafe.Pointer(pTab1)).FpConfig)).FbLock - 1
		if rc == 100 {
			rc = SQLITE_OK
			*(*int32)(unsafe.Pointer(pCsr + 80)) &= int32(-3)
		} else {
			rc = Xsqlite3_reset(tls, (*TFts5Cursor)(unsafe.Pointer(pCsr)).FpStmt)
			if rc == SQLITE_OK {
				rc = int32(267)
				_fts5SetVtabError(tls, pTab1, __ccgo_ts+40244, libc.VaList(bp+8, _fts5CursorRowid(tls, pCsr), (*TFts5Config)(unsafe.Pointer((*TFts5Table)(unsafe.Pointer(pTab1)).FpConfig)).FzContent))
			} else {
				if (*TFts5Config)(unsafe.Pointer((*TFts5Table)(unsafe.Pointer(pTab1)).FpConfig)).FpzErrmsg != 0 {
					_fts5SetVtabError(tls, pTab1, __ccgo_ts+3982, libc.VaList(bp+8, Xsqlite3_errmsg(tls, (*TFts5Config)(unsafe.Pointer((*TFts5Table)(unsafe.Pointer(pTab1)).FpConfig)).Fdb)))
				}
			}
		}
	}
	return rc
}

func _generateOutputSubroutine(tls *libc.TLS, pParse uintptr, p uintptr, pIn unsafe.Pointer, pDest unsafe.Pointer, regReturn int32, regPrev int32, pKeyInfo uintptr, iBreak int32) (r int32) {
	var addr, addr1, addr2, iContinue, iParm, iParm1, ii, nKey, r1, r11, r12, r2, r21, r3 int32
	var pSO, v uintptr
	v = (*TParse)(unsafe.Pointer(pParse)).FpVdbe
	addr = _sqlite3VdbeCurrentAddr(tls, v)
	iContinue = _sqlite3VdbeMakeLabel(tls, unsafe.Pointer(pParse))
	if regPrev != 0 {
		addr1 = _sqlite3VdbeAddOp1(tls, v, int32(OP_IfNot), regPrev)
		addr2 = _sqlite3VdbeAddOp4(tls, v, int32(OP_Compare), *(*int32)(unsafe.Add(pIn, 12)), regPrev+1, *(*int32)(unsafe.Add(pIn, 16)), _sqlite3KeyInfoRef(tls, pKeyInfo), -int32(9))
		_sqlite3VdbeAddOp3(tls, v, int32(OP_Jump), addr2+2, iContinue, addr2+2)
		_sqlite3VdbeJumpHere(tls, v, addr1)
		_sqlite3VdbeAddOp3(tls, v, int32(OP_Copy), *(*int32)(unsafe.Add(pIn, 12)), regPrev+1, *(*int32)(unsafe.Add(pIn, 16))-1)
		_sqlite3VdbeAddOp2(tls, v, int32(OP_Integer), int32(1), regPrev)
	}
	if (*Tsqlite3)(unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb)).FmallocFailed != 0 {
		return 0
	}
	_codeOffset(tls, v, (*TSelect)(unsafe.Pointer(p)).FiOffset, iContinue)
	switch int32(*(*Tu8)(pDest)) {
	case int32(SRT_Fifo):
		fallthrough
	case int32(SRT_DistFifo):
		fallthrough
	case int32(SRT_Table):
		fallthrough
	case int32(SRT_EphemTab):
		r1 = _sqlite3GetTempReg(tls, pParse)
		r2 = _sqlite3GetTempReg(tls, pParse)
		iParm = *(*int32)(unsafe.Add(pDest, 4))
		_sqlite3VdbeAddOp3(tls, v, int32(OP_MakeRecord), *(*int32)(unsafe.Add(pIn, 12)), *(*int32)(unsafe.Add(pIn, 16)), r1)
		if int32(*(*Tu8)(pDest)) == 3 {
			_sqlite3VdbeAddOp4Int(tls, v, int32(OP_IdxInsert), iParm+1, r1, *(*int32)(unsafe.Add(pIn, 12)), *(*int32)(unsafe.Add(pIn, 16)))
		}
		_sqlite3VdbeAddOp2(tls, v, int32(OP_NewRowid), iParm, r2)
		_sqlite3VdbeAddOp3(tls, v, int32(OP_Insert), iParm, r1, r2)
		_sqlite3VdbeChangeP5(tls, v, uint16(OPFLAG_APPEND))
		_sqlite3ReleaseTempReg(tls, pParse, r2)
		_sqlite3ReleaseTempReg(tls, pParse, r1)
		break
		fallthrough
	case int32(SRT_Exists):
		_sqlite3VdbeAddOp2(tls, v, int32(OP_Integer), int32(1), *(*int32)(unsafe.Add(pDest, 4)))
		break
		fallthrough
	case int32(SRT_Set):
		r11 = _sqlite3GetTempReg(tls, pParse)
		_sqlite3VdbeAddOp4(tls, v, int32(OP_MakeRecord), *(*int32)(unsafe.Add(pIn, 12)), *(*int32)(unsafe.Add(pIn, 16)), r11, *(*uintptr)(unsafe.Add(pDest, 24)), *(*int32)(unsafe.Add(pIn, 16)))
		_sqlite3VdbeAddOp4Int(tls, v, int32(OP_IdxInsert), *(*int32)(unsafe.Add(pDest, 4)), r11, *(*int32)(unsafe.Add(pIn, 12)), *(*int32)(unsafe.Add(pIn, 16)))
		if *(*int32)(unsafe.Add(pDest, 8)) > 0 {
			_sqlite3VdbeAddOp4Int(tls, v, int32(OP_FilterAdd), *(*int32)(unsafe.Add(pDest, 8)), 0, *(*int32)(unsafe.Add(pIn, 12)), *(*int32)(unsafe.Add(pIn, 16)))
			_sqlite3VdbeExplain(tls, pParse, uint8(0), __ccgo_ts+20602, 0)
		}
		_sqlite3ReleaseTempReg(tls, pParse, r11)
		break
		fallthrough
	case int32(SRT_Mem):
		_sqlite3ExprCodeMove(tls, pParse, *(*int32)(unsafe.Add(pIn, 12)), *(*int32)(unsafe.Add(pDest, 4)), *(*int32)(unsafe.Add(pIn, 16)))
		break
		fallthrough
	case int32(SRT_Coroutine):
		if *(*int32)(unsafe.Add(pDest, 12)) == 0 {
			*(*int32)(unsafe.Add(pDest, 12)) = _sqlite3GetTempRange(tls, pParse, *(*int32)(unsafe.Add(pIn, 16)))
			*(*int32)(unsafe.Add(pDest, 16)) = *(*int32)(unsafe.Add(pIn, 16))
		}
		_sqlite3ExprCodeMove(tls, pParse, *(*int32)(unsafe.Add(pIn, 12)), *(*int32)(unsafe.Add(pDest, 12)), *(*int32)(unsafe.Add(pIn, 16)))
		_sqlite3VdbeAddOp1(tls, v, int32(OP_Yield), *(*int32)(unsafe.Add(pDest, 4)))
		break
		fallthrough
	case int32(SRT_DistQueue):
		fallthrough
	case int32(SRT_Queue):
		iParm1 = *(*int32)(unsafe.Add(pDest, 4))
		pSO = *(*uintptr)(unsafe.Add(pDest, 32))
		nKey = (*TExprList)(unsafe.Pointer(pSO)).FnExpr
		r12 = _sqlite3GetTempReg(tls, pParse)
		r21 = _sqlite3GetTempRange(tls, pParse, nKey+2)
		r3 = r21 + nKey + 1
		_sqlite3VdbeAddOp3(tls, v, int32(OP_MakeRecord), *(*int32)(unsafe.Add(pIn, 12)), *(*int32)(unsafe.Add(pIn, 16)), r3)
		if int32(*(*Tu8)(pDest)) == 4 {
			_sqlite3VdbeAddOp2(tls, v, int32(OP_IdxInsert), iParm1+1, r3)
		}
		ii = 0
		for {
			if !(ii < nKey) {
				break
			}
			_sqlite3VdbeAddOp2(tls, v, int32(OP_SCopy), *(*int32)(unsafe.Add(pIn, 12))+int32(*(*Tu16)(unsafe.Pointer(pSO + 8 + uintptr(ii)*32 + 24)))-1, r21+ii)
			goto _1
		_1:
			;
			ii = ii + 1
		}
		_sqlite3VdbeAddOp2(tls, v, int32(OP_Sequence), iParm1, r21+nKey)
		_sqlite3VdbeAddOp3(tls, v, int32(OP_MakeRecord), r21, nKey+2, r12)
		_sqlite3VdbeAddOp4Int(tls, v, int32(OP_IdxInsert), iParm1, r12, r21, nKey+2)
		_sqlite3ReleaseTempReg(tls, pParse, r12)
		_sqlite3ReleaseTempRange(tls, pParse, r21, nKey+2)
		break
		fallthrough
	case int32(SRT_Discard):
		break
		fallthrough
	default:
		_sqlite3VdbeAddOp2(tls, v, int32(OP_ResultRow), *(*int32)(unsafe.Add(pIn, 12)), *(*int32)(unsafe.Add(pIn, 16)))
		break
	}
	if (*TSelect)(unsafe.Pointer(p)).FiLimit != 0 {
		_sqlite3VdbeAddOp2(tls, v, int32(OP_DecrJumpZero), (*TSelect)(unsafe.Pointer(p)).FiLimit, iBreak)
	}
	_sqlite3VdbeResolveLabel(tls, v, iContinue)
	_sqlite3VdbeAddOp1(tls, v, int32(OP_Return), regReturn)
	return addr
}

func _generateSortTail(tls *libc.TLS, pParse uintptr, p uintptr, pSort unsafe.Pointer, nColumn int32, pDest unsafe.Pointer) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var aOutEx, pOrderBy, v, v1, v3 uintptr
	var addr, addrBreak, addrContinue, addrOnce, bSeq, eDest, i, i2, iCol, iParm, iRead, iSortTab, iTab, nKey, nRefKey, r1, regRow, regRowid, regSortOut, v2, v4 int32
	v = (*TParse)(unsafe.Pointer(pParse)).FpVdbe
	addrBreak = *(*int32)(unsafe.Add(pSort, 28))
	addrContinue = _sqlite3VdbeMakeLabel(tls, unsafe.Pointer(pParse))
	addrOnce = 0
	pOrderBy = *(*uintptr)(pSort)
	eDest = int32(*(*Tu8)(pDest))
	iParm = *(*int32)(unsafe.Add(pDest, 4))
	nRefKey = 0
	aOutEx = (*TSelect)(unsafe.Pointer(p)).FpEList + 8
	nKey = (*TExprList)(unsafe.Pointer(pOrderBy)).FnExpr - *(*int32)(unsafe.Add(pSort, 8))
	if *(*int32)(unsafe.Add(pSort, 8)) == 0 || nKey == 1 {
		if *(*int32)(unsafe.Add(pSort, 8)) != 0 {
			v1 = __ccgo_ts + 20678
		} else {
			v1 = __ccgo_ts + 1732
		}
		_sqlite3VdbeExplain(tls, pParse, uint8(0), __ccgo_ts+20692, libc.VaList(bp+8, v1))
	} else {
		_sqlite3VdbeExplain(tls, pParse, uint8(0), __ccgo_ts+20723, libc.VaList(bp+8, nKey))
	}
	if *(*int32)(unsafe.Add(pSort, 20)) != 0 {
		_sqlite3VdbeAddOp2(tls, v, int32(OP_Gosub), *(*int32)(unsafe.Add(pSort, 16)), *(*int32)(unsafe.Add(pSort, 20)))
		_sqlite3VdbeGoto(tls, v, addrBreak)
		_sqlite3VdbeResolveLabel(tls, v, *(*int32)(unsafe.Add(pSort, 20)))
	}
	iTab = *(*int32)(unsafe.Add(pSort, 12))
	if eDest == 7 || eDest == 11 || eDest == 8 {
		if eDest == 8 && (*TSelect)(unsafe.Pointer(p)).FiOffset != 0 {
			_sqlite3VdbeAddOp2(tls, v, int32(OP_Null), 0, *(*int32)(unsafe.Add(pDest, 12)))
		}
		regRowid = 0
		regRow = *(*int32)(unsafe.Add(pDest, 12))
	} else {
		regRowid = _sqlite3GetTempReg(tls, pParse)
		if eDest == 10 || eDest == 12 {
			regRow = _sqlite3GetTempReg(tls, pParse)
			nColumn = 0
		} else {
			regRow = _sqlite3GetTempRange(tls, pParse, nColumn)
		}
	}
	if int32(*(*Tu8)(unsafe.Add(pSort, 36)))&1 != 0 {
		v1 = pParse + 60
		*(*int32)(unsafe.Pointer(v1)) = *(*int32)(unsafe.Pointer(v1)) + 1
		v2 = *(*int32)(unsafe.Pointer(v1))
		regSortOut = v2
		v3 = pParse + 56
		v4 = *(*int32)(unsafe.Pointer(v3))
		*(*int32)(unsafe.Pointer(v3)) = *(*int32)(unsafe.Pointer(v3)) + 1
		iSortTab = v4
		if *(*int32)(unsafe.Add(pSort, 20)) != 0 {
			addrOnce = _sqlite3VdbeAddOp0(tls, v, int32(OP_Once))
		}
		_sqlite3VdbeAddOp3(tls, v, int32(OP_OpenPseudo), iSortTab, regSortOut, nKey+1+nColumn+nRefKey)
		if addrOnce != 0 {
			_sqlite3VdbeJumpHere(tls, v, addrOnce)
		}
		addr = int32(1) + _sqlite3VdbeAddOp2(tls, v, int32(OP_SorterSort), iTab, addrBreak)
		_sqlite3VdbeAddOp3(tls, v, int32(OP_SorterData), iTab, regSortOut, iSortTab)
		bSeq = 0
	} else {
		addr = int32(1) + _sqlite3VdbeAddOp2(tls, v, int32(OP_Sort), iTab, addrBreak)
		_codeOffset(tls, v, (*TSelect)(unsafe.Pointer(p)).FiOffset, addrContinue)
		iSortTab = iTab
		bSeq = int32(1)
		if (*TSelect)(unsafe.Pointer(p)).FiOffset > 0 {
			_sqlite3VdbeAddOp2(tls, v, int32(OP_AddImm), (*TSelect)(unsafe.Pointer(p)).FiLimit, -int32(1))
		}
	}
	i = 0
	iCol = nKey + bSeq - int32(1)
	for {
		if !(i < nColumn) {
			break
		}
		if int32(*(*Tu16)(unsafe.Pointer(aOutEx + uintptr(i)*32 + 24))) == 0 {
			iCol = iCol + 1
		}
		goto _6
	_6:
		;
		i = i + 1
	}
	i = nColumn - 1
	for {
		if !(i >= 0) {
			break
		}
		if *(*Tu16)(unsafe.Pointer(aOutEx + uintptr(i)*32 + 24)) != 0 {
			iRead = int32(*(*Tu16)(unsafe.Pointer(aOutEx + uintptr(i)*32 + 24))) - 1
		} else {
			v2 = iCol
			iCol = iCol - 1
			iRead = v2
		}
		_sqlite3VdbeAddOp3(tls, v, int32(OP_Column), iSortTab, iRead, regRow+i)
		goto _7
	_7:
		;
		i = i - 1
	}
	switch eDest {
	case int32(SRT_Table):
		fallthrough
	case int32(SRT_EphemTab):
		_sqlite3VdbeAddOp3(tls, v, int32(OP_Column), iSortTab, nKey+bSeq, regRow)
		_sqlite3VdbeAddOp2(tls, v, int32(OP_NewRowid), iParm, regRowid)
		_sqlite3VdbeAddOp3(tls, v, int32(OP_Insert), iParm, regRow, regRowid)
		_sqlite3VdbeChangeP5(tls, v, uint16(OPFLAG_APPEND))
	case int32(SRT_Set):
		_sqlite3VdbeAddOp4(tls, v, int32(OP_MakeRecord), regRow, nColumn, regRowid, *(*uintptr)(unsafe.Add(pDest, 24)), nColumn)
		_sqlite3VdbeAddOp4Int(tls, v, int32(OP_IdxInsert), iParm, regRowid, regRow, nColumn)
	case int32(SRT_Mem):
	case int32(SRT_Upfrom):
		i2 = *(*int32)(unsafe.Add(pDest, 8))
		r1 = _sqlite3GetTempReg(tls, pParse)
		_sqlite3VdbeAddOp3(tls, v, int32(OP_MakeRecord), regRow+libc.BoolInt32(i2 < 0), nColumn-libc.BoolInt32(i2 < 0), r1)
		if i2 < 0 {
			_sqlite3VdbeAddOp3(tls, v, int32(OP_Insert), iParm, r1, regRow)
		} else {
			_sqlite3VdbeAddOp4Int(tls, v, int32(OP_IdxInsert), iParm, r1, regRow, i2)
		}
	default:
		if eDest == 7 {
			_sqlite3VdbeAddOp2(tls, v, int32(OP_ResultRow), *(*int32)(unsafe.Add(pDest, 12)), nColumn)
		} else {
			_sqlite3VdbeAddOp1(tls, v, int32(OP_Yield), *(*int32)(unsafe.Add(pDest, 4)))
		}
		break
	}
	if regRowid != 0 {
		if eDest == 9 {
			_sqlite3ReleaseTempRange(tls, pParse, regRow, nColumn)
		} else {
			_sqlite3ReleaseTempReg(tls, pParse, regRow)
		}
		_sqlite3ReleaseTempReg(tls, pParse, regRowid)
	}
	_sqlite3VdbeResolveLabel(tls, v, addrContinue)
	if int32(*(*Tu8)(unsafe.Add(pSort, 36)))&1 != 0 {
		_sqlite3VdbeAddOp2(tls, v, int32(OP_SorterNext), iTab, addr)
	} else {
		_sqlite3VdbeAddOp2(tls, v, int32(OP_Next), iTab, addr)
	}
	if *(*int32)(unsafe.Add(pSort, 16)) != 0 {
		_sqlite3VdbeAddOp1(tls, v, int32(OP_Return), *(*int32)(unsafe.Add(pSort, 16)))
	}
	_sqlite3VdbeResolveLabel(tls, v, addrBreak)
}

func _minMaxQuery(tls *libc.TLS, db uintptr, pFunc uintptr, ppMinMax unsafe.Pointer) (r Tu8) {
	var eRet int32
	var pEList, pOrderBy, zFunc, v1 uintptr
	var sortFlags Tu8
	eRet = WHERE_ORDERBY_NORMAL
	sortFlags = uint8(0)
	pEList = *(*uintptr)(unsafe.Pointer(pFunc + 32))
	if pEList == 0 || (*TExprList)(unsafe.Pointer(pEList)).FnExpr != 1 || (*TExpr)(unsafe.Pointer(pFunc)).Fflags&uint32(16777216) != 0 || (*Tsqlite3)(unsafe.Pointer(db)).FdbOptFlags&uint32(65536) != 0 {
		return uint8(eRet)
	}
	zFunc = *(*uintptr)(unsafe.Pointer(pFunc + 8))
	if _sqlite3StrICmp(tls, zFunc, __ccgo_ts+16915) == 0 {
		eRet = int32(WHERE_ORDERBY_MIN)
		if _sqlite3ExprCanBeNull(tls, (*(*TExprList_item)(unsafe.Pointer(pEList + 8))).FpExpr) != 0 {
			sortFlags = uint8(KEYINFO_ORDER_BIGNULL)
		}
	} else {
		if _sqlite3StrICmp(tls, zFunc, __ccgo_ts+16919) == 0 {
			eRet = int32(WHERE_ORDERBY_MAX)
			sortFlags = uint8(KEYINFO_ORDER_DESC)
		} else {
			return uint8(eRet)
		}
	}
	v1 = _sqlite3ExprListDup(tls, db, pEList, 0)
	pOrderBy = v1
	*(*uintptr)(ppMinMax) = v1
	if pOrderBy != 0 {
		(*(*TExprList_item)(unsafe.Pointer(pOrderBy + 8))).Ffg.FsortFlags = sortFlags
	}
	return uint8(eRet)
}

func _multiSelect(tls *libc.TLS, pParse uintptr, p uintptr, pDest unsafe.Pointer) (r int32) {
	var addr, nLimit, rc int32
	var db, pDelete, pOne, pPrior, v uintptr
	var dest TSelectDest
	rc = SQLITE_OK
	pDelete = uintptr(0)
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	pPrior = (*TSelect)(unsafe.Pointer(p)).FpPrior
	dest = *(*TSelectDest)(pDest)
	v = _sqlite3GetVdbe(tls, pParse)
	if int32(dest.FeDest) == 10 {
		_sqlite3VdbeAddOp2(tls, v, int32(OP_OpenEphemeral), dest.FiSDParm, (*TExprList)(unsafe.Pointer((*TSelect)(unsafe.Pointer(p)).FpEList)).FnExpr)
		dest.FeDest = uint8(SRT_Table)
	}
	if (*TSelect)(unsafe.Pointer(p)).FselFlags&1024 != 0 {
		rc = _multiSelectValues(tls, pParse, p, unsafe.Pointer(&dest))
		if rc >= 0 {
			goto multi_select_end
		}
		rc = SQLITE_OK
	}
	if (*TSelect)(unsafe.Pointer(p)).FselFlags&8192 != 0 && _hasAnchor(tls, p) != 0 {
		_generateWithRecursiveQuery(tls, pParse, p, unsafe.Pointer(&dest))
	} else {
		if (*TSelect)(unsafe.Pointer(p)).FpOrderBy != 0 {
			return _multiSelectByMerge(tls, pParse, p, pDest)
		} else {
			if int32((*TSelect)(unsafe.Pointer(p)).Fop) != 136 && !(_unionWithLimitOne(tls, db, p) != 0) {
				pOne = _sqlite3ExprInt32(tls, db, int32(1))
				(*TSelect)(unsafe.Pointer(p)).FpOrderBy = _sqlite3ExprListAppend(tls, pParse, uintptr(0), pOne)
				if (*TParse)(unsafe.Pointer(pParse)).FnErr != 0 {
					goto multi_select_end
				}
				*(*Tu16)(unsafe.Pointer((*TSelect)(unsafe.Pointer(p)).FpOrderBy + 8 + 24)) = uint16(1)
				return _multiSelectByMerge(tls, pParse, p, pDest)
			} else {
				addr = 0
				nLimit = 0
				if (*TSelect)(unsafe.Pointer(pPrior)).FpPrior == 0 {
					_sqlite3VdbeExplain(tls, pParse, uint8(1), __ccgo_ts+20967, 0)
					_sqlite3VdbeExplain(tls, pParse, uint8(1), __ccgo_ts+20982, 0)
				}
				(*TSelect)(unsafe.Pointer(pPrior)).FiLimit = (*TSelect)(unsafe.Pointer(p)).FiLimit
				(*TSelect)(unsafe.Pointer(pPrior)).FiOffset = (*TSelect)(unsafe.Pointer(p)).FiOffset
				(*TSelect)(unsafe.Pointer(pPrior)).FpLimit = _sqlite3ExprDup(tls, db, (*TSelect)(unsafe.Pointer(p)).FpLimit, 0)
				rc = _sqlite3Select(tls, pParse, pPrior, unsafe.Pointer(&dest))
				_sqlite3ExprDelete(tls, unsafe.Pointer(db), (*TSelect)(unsafe.Pointer(pPrior)).FpLimit)
				(*TSelect)(unsafe.Pointer(pPrior)).FpLimit = uintptr(0)
				if rc != 0 {
					goto multi_select_end
				}
				(*TSelect)(unsafe.Pointer(p)).FpPrior = uintptr(0)
				(*TSelect)(unsafe.Pointer(p)).FiLimit = (*TSelect)(unsafe.Pointer(pPrior)).FiLimit
				(*TSelect)(unsafe.Pointer(p)).FiOffset = (*TSelect)(unsafe.Pointer(pPrior)).FiOffset
				if (*TSelect)(unsafe.Pointer(p)).FiLimit != 0 {
					addr = _sqlite3VdbeAddOp1(tls, v, int32(OP_IfNot), (*TSelect)(unsafe.Pointer(p)).FiLimit)
					if (*TSelect)(unsafe.Pointer(p)).FiOffset != 0 {
						_sqlite3VdbeAddOp3(tls, v, int32(OP_OffsetLimit), (*TSelect)(unsafe.Pointer(p)).FiLimit, (*TSelect)(unsafe.Pointer(p)).FiOffset+1, (*TSelect)(unsafe.Pointer(p)).FiOffset)
					}
				}
				_sqlite3VdbeExplain(tls, pParse, uint8(1), __ccgo_ts+20622, 0)
				rc = _sqlite3Select(tls, pParse, p, unsafe.Pointer(&dest))
				pDelete = (*TSelect)(unsafe.Pointer(p)).FpPrior
				(*TSelect)(unsafe.Pointer(p)).FpPrior = pPrior
				(*TSelect)(unsafe.Pointer(p)).FnSelectRow = _sqlite3LogEstAdd(tls, (*TSelect)(unsafe.Pointer(p)).FnSelectRow, (*TSelect)(unsafe.Pointer(pPrior)).FnSelectRow)
				if (*TSelect)(unsafe.Pointer(p)).FpLimit != 0 && _sqlite3ExprIsInteger(tls, (*TExpr)(unsafe.Pointer((*TSelect)(unsafe.Pointer(p)).FpLimit)).FpLeft, unsafe.Pointer(&nLimit), pParse, 0) != 0 && nLimit > 0 && int32((*TSelect)(unsafe.Pointer(p)).FnSelectRow) > int32(_sqlite3LogEst(tls, uint64(nLimit))) {
					(*TSelect)(unsafe.Pointer(p)).FnSelectRow = _sqlite3LogEst(tls, uint64(nLimit))
				}
				if addr != 0 {
					_sqlite3VdbeJumpHere(tls, v, addr)
				}
				if (*TSelect)(unsafe.Pointer(p)).FpNext == 0 {
					_sqlite3VdbeExplainPop(tls, pParse)
				}
			}
		}
	}
	goto multi_select_end
multi_select_end:
	;
	*(*int32)(unsafe.Add(pDest, 12)) = dest.FiSdst
	*(*int32)(unsafe.Add(pDest, 16)) = dest.FnSdst
	*(*int32)(unsafe.Add(pDest, 8)) = dest.FiSDParm2
	if pDelete != 0 {
		_sqlite3ParserAddCleanup(tls, pParse, __ccgo_fp(callback_sqlite3SelectDeleteGeneric()), pDelete)
	}
	return rc
}

func _multiSelectByMerge(tls *libc.TLS, pParse uintptr, p uintptr, pDest unsafe.Pointer) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var aPermute, db, pItem, pItem1, pKeyDup, pKeyMerge, pNew, pOrderBy, pPrior, pSplit, v, v3 uintptr
	var addr1, addrAeqB, addrAgtB, addrAltB, addrEofA, addrEofA_noB, addrEofB, addrOutA, addrOutB, addrSelectA, addrSelectB, bKeep, i, j, labelCmpr, labelEnd, nExpr, nOrderBy, nSelect, op, regAddrA, regAddrB, regLimitA, regLimitB, regOutA, regOutB, regPrev, savedLimit, savedOffset, v4 int32
	var destA, destB TSelectDest
	addrOutB = 0
	pKeyDup = uintptr(0)
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	v = (*TParse)(unsafe.Pointer(pParse)).FpVdbe
	labelEnd = _sqlite3VdbeMakeLabel(tls, unsafe.Pointer(pParse))
	labelCmpr = _sqlite3VdbeMakeLabel(tls, unsafe.Pointer(pParse))
	op = int32((*TSelect)(unsafe.Pointer(p)).Fop)
	pOrderBy = (*TSelect)(unsafe.Pointer(p)).FpOrderBy
	nOrderBy = (*TExprList)(unsafe.Pointer(pOrderBy)).FnExpr
	if op != 136 {
		i = int32(1)
		for {
			if !(int32((*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed) == 0 && i <= (*TExprList)(unsafe.Pointer((*TSelect)(unsafe.Pointer(p)).FpEList)).FnExpr) {
				break
			}
			j = 0
			pItem = pOrderBy + 8
			for {
				if !(j < nOrderBy) {
					break
				}
				if int32((*(*struct {
					FiOrderByCol Tu16
					FiAlias      Tu16
				})(unsafe.Pointer(pItem + 24))).FiOrderByCol) == i {
					break
				}
				goto _2
			_2:
				;
				j = j + 1
				pItem += 32
			}
			if j == nOrderBy {
				pNew = _sqlite3ExprInt32(tls, db, i)
				if pNew == 0 {
					return int32(SQLITE_NOMEM)
				}
				v3 = _sqlite3ExprListAppend(tls, pParse, pOrderBy, pNew)
				pOrderBy = v3
				(*TSelect)(unsafe.Pointer(p)).FpOrderBy = v3
				if pOrderBy != 0 {
					v4 = nOrderBy
					nOrderBy = nOrderBy + 1
					*(*Tu16)(unsafe.Pointer(pOrderBy + 8 + uintptr(v4)*32 + 24)) = uint16(i)
				}
			}
			goto _1
		_1:
			;
			i = i + 1
		}
	}
	aPermute = _sqlite3DbMallocRawNN(tls, db, uint64(uint64(4)*uint64(nOrderBy+int32(1))))
	if aPermute != 0 {
		bKeep = 0
		*(*Tu32)(unsafe.Pointer(aPermute)) = uint32(nOrderBy)
		i = int32(1)
		pItem1 = pOrderBy + 8
		for {
			if !(i <= nOrderBy) {
				break
			}
			*(*Tu32)(unsafe.Pointer(aPermute + uintptr(i)*4)) = uint32(int32((*(*struct {
				FiOrderByCol Tu16
				FiAlias      Tu16
			})(unsafe.Pointer(pItem1 + 24))).FiOrderByCol) - 1)
			if *(*Tu32)(unsafe.Pointer(aPermute + uintptr(i)*4)) != uint32(i)-1 {
				bKeep = int32(1)
			}
			goto _5
		_5:
			;
			i = i + 1
			pItem1 += 32
		}
		if bKeep == 0 {
			_sqlite3DbFreeNN(tls, unsafe.Pointer(db), aPermute)
			aPermute = uintptr(0)
		}
	}
	pKeyMerge = _multiSelectByMergeKeyInfo(tls, pParse, p, int32(1))
	if op == 136 {
		regPrev = 0
	} else {
		nExpr = (*TExprList)(unsafe.Pointer((*TSelect)(unsafe.Pointer(p)).FpEList)).FnExpr
		regPrev = (*TParse)(unsafe.Pointer(pParse)).FnMem + 1
		*(*int32)(unsafe.Pointer(pParse + 60)) += nExpr + 1
		_sqlite3VdbeAddOp2(tls, v, int32(OP_Integer), 0, regPrev)
		pKeyDup = _sqlite3KeyInfoAlloc(tls, db, nExpr, int32(1))
		if pKeyDup != 0 {
			i = 0
			for {
				if !(i < nExpr) {
					break
				}
				*(*uintptr)(unsafe.Pointer(pKeyDup + 32 + uintptr(i)*8)) = _multiSelectCollSeq(tls, pParse, p, i)
				*(*Tu8)(unsafe.Pointer((*TKeyInfo)(unsafe.Pointer(pKeyDup)).FaSortFlags + uintptr(i))) = uint8(0)
				goto _6
			_6:
				;
				i = i + 1
			}
		}
	}
	nSelect = int32(1)
	if (op == 136 || op == 135) && (*Tsqlite3)(unsafe.Pointer(db)).FdbOptFlags&uint32(2097152) == 0 {
		pSplit = p
		for {
			if !((*TSelect)(unsafe.Pointer(pSplit)).FpPrior != 0 && int32((*TSelect)(unsafe.Pointer(pSplit)).Fop) == op) {
				break
			}
			nSelect = nSelect + 1
			goto _7
		_7:
			;
			pSplit = (*TSelect)(unsafe.Pointer(pSplit)).FpPrior
		}
	}
	if nSelect <= 3 {
		pSplit = p
	} else {
		pSplit = p
		i = int32(2)
		for {
			if !(i < nSelect) {
				break
			}
			pSplit = (*TSelect)(unsafe.Pointer(pSplit)).FpPrior
			goto _8
		_8:
			;
			i = i + 2
		}
	}
	pPrior = (*TSelect)(unsafe.Pointer(pSplit)).FpPrior
	(*TSelect)(unsafe.Pointer(pSplit)).FpPrior = uintptr(0)
	(*TSelect)(unsafe.Pointer(pPrior)).FpNext = uintptr(0)
	(*TSelect)(unsafe.Pointer(pPrior)).FpOrderBy = _sqlite3ExprListDup(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, pOrderBy, 0)
	_sqlite3ResolveOrderGroupBy(tls, pParse, p, (*TSelect)(unsafe.Pointer(p)).FpOrderBy, __ccgo_ts+7733)
	_sqlite3ResolveOrderGroupBy(tls, pParse, pPrior, (*TSelect)(unsafe.Pointer(pPrior)).FpOrderBy, __ccgo_ts+7733)
	_computeLimitRegisters(tls, pParse, p, labelEnd)
	if (*TSelect)(unsafe.Pointer(p)).FiLimit != 0 && (op == 136 || _unionWithLimitOne(tls, db, p) != 0) {
		v3 = pParse + 60
		*(*int32)(unsafe.Pointer(v3)) = *(*int32)(unsafe.Pointer(v3)) + 1
		v4 = *(*int32)(unsafe.Pointer(v3))
		regLimitA = v4
		v3 = pParse + 60
		*(*int32)(unsafe.Pointer(v3)) = *(*int32)(unsafe.Pointer(v3)) + 1
		v4 = *(*int32)(unsafe.Pointer(v3))
		regLimitB = v4
		if (*TSelect)(unsafe.Pointer(p)).FiOffset != 0 {
			v4 = (*TSelect)(unsafe.Pointer(p)).FiOffset + 1
		} else {
			v4 = (*TSelect)(unsafe.Pointer(p)).FiLimit
		}
		_sqlite3VdbeAddOp2(tls, v, int32(OP_Copy), v4, regLimitA)
		_sqlite3VdbeAddOp2(tls, v, int32(OP_Copy), regLimitA, regLimitB)
	} else {
		v4 = int32(0)
		regLimitB = v4
		regLimitA = v4
	}
	_sqlite3ExprDelete(tls, unsafe.Pointer(db), (*TSelect)(unsafe.Pointer(p)).FpLimit)
	(*TSelect)(unsafe.Pointer(p)).FpLimit = uintptr(0)
	v3 = pParse + 60
	*(*int32)(unsafe.Pointer(v3)) = *(*int32)(unsafe.Pointer(v3)) + 1
	v4 = *(*int32)(unsafe.Pointer(v3))
	regAddrA = v4
	v3 = pParse + 60
	*(*int32)(unsafe.Pointer(v3)) = *(*int32)(unsafe.Pointer(v3)) + 1
	v4 = *(*int32)(unsafe.Pointer(v3))
	regAddrB = v4
	v3 = pParse + 60
	*(*int32)(unsafe.Pointer(v3)) = *(*int32)(unsafe.Pointer(v3)) + 1
	v4 = *(*int32)(unsafe.Pointer(v3))
	regOutA = v4
	v3 = pParse + 60
	*(*int32)(unsafe.Pointer(v3)) = *(*int32)(unsafe.Pointer(v3)) + 1
	v4 = *(*int32)(unsafe.Pointer(v3))
	regOutB = v4
	_sqlite3SelectDestInit(tls, unsafe.Pointer(&destA), int32(SRT_Coroutine), regAddrA)
	_sqlite3SelectDestInit(tls, unsafe.Pointer(&destB), int32(SRT_Coroutine), regAddrB)
	_sqlite3VdbeExplain(tls, pParse, uint8(1), __ccgo_ts+21129, libc.VaList(bp+8, _sqlite3SelectOpName(tls, int32((*TSelect)(unsafe.Pointer(p)).Fop))))
	addrSelectA = _sqlite3VdbeCurrentAddr(tls, v) + 1
	addr1 = _sqlite3VdbeAddOp3(tls, v, int32(OP_InitCoroutine), regAddrA, 0, addrSelectA)
	(*TSelect)(unsafe.Pointer(pPrior)).FiLimit = regLimitA
	_sqlite3VdbeExplain(tls, pParse, uint8(1), __ccgo_ts+21140, 0)
	_sqlite3Select(tls, pParse, pPrior, unsafe.Pointer(&destA))
	_sqlite3VdbeEndCoroutine(tls, v, regAddrA)
	_sqlite3VdbeJumpHere(tls, v, addr1)
	addrSelectB = _sqlite3VdbeCurrentAddr(tls, v) + 1
	addr1 = _sqlite3VdbeAddOp3(tls, v, int32(OP_InitCoroutine), regAddrB, 0, addrSelectB)
	savedLimit = (*TSelect)(unsafe.Pointer(p)).FiLimit
	savedOffset = (*TSelect)(unsafe.Pointer(p)).FiOffset
	(*TSelect)(unsafe.Pointer(p)).FiLimit = regLimitB
	(*TSelect)(unsafe.Pointer(p)).FiOffset = 0
	_sqlite3VdbeExplain(tls, pParse, uint8(1), __ccgo_ts+21145, 0)
	_sqlite3Select(tls, pParse, p, unsafe.Pointer(&destB))
	(*TSelect)(unsafe.Pointer(p)).FiLimit = savedLimit
	(*TSelect)(unsafe.Pointer(p)).FiOffset = savedOffset
	_sqlite3VdbeEndCoroutine(tls, v, regAddrB)
	addrOutA = _generateOutputSubroutine(tls, pParse, p, unsafe.Pointer(&destA), pDest, regOutA, regPrev, pKeyDup, labelEnd)
	if op == 136 || op == 135 {
		addrOutB = _generateOutputSubroutine(tls, pParse, p, unsafe.Pointer(&destB), pDest, regOutB, regPrev, pKeyDup, labelEnd)
	}
	_sqlite3KeyInfoUnref(tls, pKeyDup)
	if op == 137 || op == 138 {
		v4 = labelEnd
		addrEofA = v4
		addrEofA_noB = v4
	} else {
		addrEofA = _sqlite3VdbeAddOp2(tls, v, int32(OP_Gosub), regOutB, addrOutB)
		addrEofA_noB = _sqlite3VdbeAddOp2(tls, v, int32(OP_Yield), regAddrB, labelEnd)
		_sqlite3VdbeGoto(tls, v, addrEofA)
		(*TSelect)(unsafe.Pointer(p)).FnSelectRow = _sqlite3LogEstAdd(tls, (*TSelect)(unsafe.Pointer(p)).FnSelectRow, (*TSelect)(unsafe.Pointer(pPrior)).FnSelectRow)
	}
	if op == 138 {
		addrEofB = addrEofA
		if int32((*TSelect)(unsafe.Pointer(p)).FnSelectRow) > int32((*TSelect)(unsafe.Pointer(pPrior)).FnSelectRow) {
			(*TSelect)(unsafe.Pointer(p)).FnSelectRow = (*TSelect)(unsafe.Pointer(pPrior)).FnSelectRow
		}
	} else {
		addrEofB = _sqlite3VdbeAddOp2(tls, v, int32(OP_Gosub), regOutA, addrOutA)
		_sqlite3VdbeAddOp2(tls, v, int32(OP_Yield), regAddrA, labelEnd)
		_sqlite3VdbeGoto(tls, v, addrEofB)
	}
	addrAltB = _sqlite3VdbeAddOp2(tls, v, int32(OP_Gosub), regOutA, addrOutA)
	_sqlite3VdbeAddOp2(tls, v, int32(OP_Yield), regAddrA, addrEofA)
	_sqlite3VdbeGoto(tls, v, labelCmpr)
	if op == 136 {
		addrAeqB = addrAltB
	} else {
		if op == 138 {
			addrAeqB = addrAltB
			addrAltB = addrAltB + 1
		} else {
			addrAeqB = addrAltB + 1
		}
	}
	addrAgtB = _sqlite3VdbeCurrentAddr(tls, v)
	if op == 136 || op == 135 {
		_sqlite3VdbeAddOp2(tls, v, int32(OP_Gosub), regOutB, addrOutB)
		_sqlite3VdbeAddOp2(tls, v, int32(OP_Yield), regAddrB, addrEofB)
		_sqlite3VdbeGoto(tls, v, labelCmpr)
	} else {
		addrAgtB = addrAgtB + 1
	}
	_sqlite3VdbeJumpHere(tls, v, addr1)
	_sqlite3VdbeAddOp2(tls, v, int32(OP_Yield), regAddrA, addrEofA_noB)
	_sqlite3VdbeAddOp2(tls, v, int32(OP_Yield), regAddrB, addrEofB)
	if aPermute != 0 {
		_sqlite3VdbeAddOp4(tls, v, int32(OP_Permutation), 0, 0, 0, aPermute, -int32(13))
	}
	_sqlite3VdbeResolveLabel(tls, v, labelCmpr)
	_sqlite3VdbeAddOp4(tls, v, int32(OP_Compare), destA.FiSdst, destB.FiSdst, nOrderBy, pKeyMerge, -int32(9))
	if aPermute != 0 {
		_sqlite3VdbeChangeP5(tls, v, uint16(OPFLAG_PERMUTE))
	}
	_sqlite3VdbeAddOp3(tls, v, int32(OP_Jump), addrAltB, addrAeqB, addrAgtB)
	_sqlite3VdbeResolveLabel(tls, v, labelEnd)
	if (*TSelect)(unsafe.Pointer(pSplit)).FpPrior != 0 {
		_sqlite3ParserAddCleanup(tls, pParse, __ccgo_fp(callback_sqlite3SelectDeleteGeneric()), (*TSelect)(unsafe.Pointer(pSplit)).FpPrior)
	}
	(*TSelect)(unsafe.Pointer(pSplit)).FpPrior = pPrior
	(*TSelect)(unsafe.Pointer(pPrior)).FpNext = pSplit
	_sqlite3ExprListDelete(tls, unsafe.Pointer(db), (*TSelect)(unsafe.Pointer(pPrior)).FpOrderBy)
	(*TSelect)(unsafe.Pointer(pPrior)).FpOrderBy = uintptr(0)
	_sqlite3VdbeExplainPop(tls, pParse)
	return libc.BoolInt32((*TParse)(unsafe.Pointer(pParse)).FnErr != 0)
}

func _renameColumnFunc(tls *libc.TLS, context uintptr, NotUsed int32, argv uintptr) {
	bp := tls.Alloc(528)
	defer tls.Free(528)
	var bFKOnly, bQuote, bTemp, i, iCol, rc, v1 int32
	var db, pExpr, pFKey, pIdx, pSelect, pStep, pTab, pTarget, pUpsertSet, zDb, zNew, zOld, zSql, zTable uintptr
	var xAuth Tsqlite3_xauth
	var _ TRenameCtx
	var _ TParse
	var _ TWalker
	db = Xsqlite3_context_db_handle(tls, context)
	zSql = Xsqlite3_value_text(tls, *(*uintptr)(unsafe.Pointer(argv)))
	zDb = Xsqlite3_value_text(tls, *(*uintptr)(unsafe.Pointer(argv + 3*8)))
	zTable = Xsqlite3_value_text(tls, *(*uintptr)(unsafe.Pointer(argv + 4*8)))
	iCol = Xsqlite3_value_int(tls, *(*uintptr)(unsafe.Pointer(argv + 5*8)))
	zNew = Xsqlite3_value_text(tls, *(*uintptr)(unsafe.Pointer(argv + 6*8)))
	bQuote = Xsqlite3_value_int(tls, *(*uintptr)(unsafe.Pointer(argv + 7*8)))
	bTemp = Xsqlite3_value_int(tls, *(*uintptr)(unsafe.Pointer(argv + 8*8)))
	xAuth = (*Tsqlite3)(unsafe.Pointer(db)).FxAuth
	_ = NotUsed
	if zSql == 0 {
		return
	}
	if zTable == 0 {
		return
	}
	if zNew == 0 {
		return
	}
	if iCol < 0 {
		return
	}
	_sqlite3BtreeEnterAll(tls, db)
	pTab = _sqlite3FindTable(tls, db, zTable, zDb)
	if pTab == 0 || iCol >= int32((*TTable)(unsafe.Pointer(pTab)).FnCol) {
		_sqlite3BtreeLeaveAll(tls, db)
		return
	}
	zOld = (*(*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer(pTab)).FaCol + uintptr(iCol)*16))).FzCnName
	*(*[32]byte)(unsafe.Pointer(bp)) = [32]byte{}
	if iCol == int32((*TTable)(unsafe.Pointer(pTab)).FiPKey) {
		v1 = -int32(1)
	} else {
		v1 = iCol
	}
	(*(*TRenameCtx)(unsafe.Pointer(bp))).FiCol = v1
	(*Tsqlite3)(unsafe.Pointer(db)).FxAuth = uintptr(0)
	rc = _renameParseSql(tls, bp+32, zDb, db, zSql, bTemp)
	*(*[48]byte)(unsafe.Pointer(bp + 472)) = [48]byte{}
	(*(*TWalker)(unsafe.Pointer(bp + 472))).FpParse = bp + 32
	(*(*TWalker)(unsafe.Pointer(bp + 472))).FxExprCallback = __ccgo_fp(_renameColumnExprCb)
	(*(*TWalker)(unsafe.Pointer(bp + 472))).FxSelectCallback = __ccgo_fp(callback_renameColumnSelectCb())
	*(*uintptr)(unsafe.Add(unsafe.Pointer(&(*(*TWalker)(unsafe.Pointer(bp + 472))).Fu), 0)) = bp
	(*(*TRenameCtx)(unsafe.Pointer(bp))).FpTab = pTab
	if rc != SQLITE_OK {
		goto renameColumnFunc_done
	}
	if (*(*TParse)(unsafe.Pointer(bp + 32))).FpNewTable != 0 {
		if int32((*TTable)(unsafe.Pointer((*(*TParse)(unsafe.Pointer(bp + 32))).FpNewTable)).FeTabType) == 2 {
			pSelect = (*(*struct{ FpSelect uintptr })(unsafe.Pointer(&(*TTable)(unsafe.Pointer((*(*TParse)(unsafe.Pointer(bp + 32))).FpNewTable)).Fu))).FpSelect
			*(*Tu32)(unsafe.Pointer(pSelect + 4)) &= uint32(4292870143)
			(*(*TParse)(unsafe.Pointer(bp + 32))).Frc = SQLITE_OK
			_sqlite3SelectPrep(tls, bp+32, pSelect, uintptr(0))
			if (*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed != 0 {
				v1 = int32(SQLITE_NOMEM)
			} else {
				v1 = (*(*TParse)(unsafe.Pointer(bp + 32))).Frc
			}
			rc = v1
			if rc == SQLITE_OK {
				_sqlite3WalkSelect(tls, bp+472, pSelect)
			}
			if rc != SQLITE_OK {
				goto renameColumnFunc_done
			}
		} else {
			if int32((*TTable)(unsafe.Pointer((*(*TParse)(unsafe.Pointer(bp + 32))).FpNewTable)).FeTabType) == TABTYP_NORM {
				bFKOnly = Xsqlite3_stricmp(tls, zTable, (*TTable)(unsafe.Pointer((*(*TParse)(unsafe.Pointer(bp + 32))).FpNewTable)).FzName)
				(*(*TRenameCtx)(unsafe.Pointer(bp))).FpTab = (*(*TParse)(unsafe.Pointer(bp + 32))).FpNewTable
				if bFKOnly == 0 {
					if iCol < int32((*TTable)(unsafe.Pointer((*(*TParse)(unsafe.Pointer(bp + 32))).FpNewTable)).FnCol) {
						_renameTokenFind(tls, unsafe.Pointer(bp+32), unsafe.Pointer(bp), (*(*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer((*(*TParse)(unsafe.Pointer(bp + 32))).FpNewTable)).FaCol + uintptr(iCol)*16))).FzCnName)
					}
					if (*(*TRenameCtx)(unsafe.Pointer(bp))).FiCol < 0 {
						_renameTokenFind(tls, unsafe.Pointer(bp+32), unsafe.Pointer(bp), (*(*TParse)(unsafe.Pointer(bp + 32))).FpNewTable+52)
					}
					_sqlite3WalkExprList(tls, bp+472, (*TTable)(unsafe.Pointer((*(*TParse)(unsafe.Pointer(bp + 32))).FpNewTable)).FpCheck)
					pIdx = (*TTable)(unsafe.Pointer((*(*TParse)(unsafe.Pointer(bp + 32))).FpNewTable)).FpIndex
					for {
						if !(pIdx != 0) {
							break
						}
						_sqlite3WalkExprList(tls, bp+472, (*TIndex)(unsafe.Pointer(pIdx)).FaColExpr)
						goto _3
					_3:
						;
						pIdx = (*TIndex)(unsafe.Pointer(pIdx)).FpNext
					}
					pIdx = (*(*TParse)(unsafe.Pointer(bp + 32))).FpNewIndex
					for {
						if !(pIdx != 0) {
							break
						}
						_sqlite3WalkExprList(tls, bp+472, (*TIndex)(unsafe.Pointer(pIdx)).FaColExpr)
						goto _4
					_4:
						;
						pIdx = (*TIndex)(unsafe.Pointer(pIdx)).FpNext
					}
					i = 0
					for {
						if !(i < int32((*TTable)(unsafe.Pointer((*(*TParse)(unsafe.Pointer(bp + 32))).FpNewTable)).FnCol)) {
							break
						}
						pExpr = _sqlite3ColumnExpr(tls, (*(*TParse)(unsafe.Pointer(bp + 32))).FpNewTable, (*TTable)(unsafe.Pointer((*(*TParse)(unsafe.Pointer(bp + 32))).FpNewTable)).FaCol+uintptr(i)*16)
						_sqlite3WalkExpr(tls, bp+472, pExpr)
						goto _5
					_5:
						;
						i = i + 1
					}
				}
				pFKey = (*(*struct {
					FaddColOffset int32
					FpFKey        uintptr
					FpDfltList    uintptr
				})(unsafe.Pointer((*(*TParse)(unsafe.Pointer(bp + 32))).FpNewTable + 64))).FpFKey
				for {
					if !(pFKey != 0) {
						break
					}
					i = 0
					for {
						if !(i < (*TFKey)(unsafe.Pointer(pFKey)).FnCol) {
							break
						}
						if bFKOnly == 0 && (*(*TsColMap)(unsafe.Pointer(pFKey + 64 + uintptr(i)*16))).FiFrom == iCol {
							_renameTokenFind(tls, unsafe.Pointer(bp+32), unsafe.Pointer(bp), pFKey+64+uintptr(i)*16)
						}
						if 0 == Xsqlite3_stricmp(tls, (*TFKey)(unsafe.Pointer(pFKey)).FzTo, zTable) && 0 == Xsqlite3_stricmp(tls, (*(*TsColMap)(unsafe.Pointer(pFKey + 64 + uintptr(i)*16))).FzCol, zOld) {
							_renameTokenFind(tls, unsafe.Pointer(bp+32), unsafe.Pointer(bp), (*(*TsColMap)(unsafe.Pointer(pFKey + 64 + uintptr(i)*16))).FzCol)
						}
						goto _7
					_7:
						;
						i = i + 1
					}
					goto _6
				_6:
					;
					pFKey = (*TFKey)(unsafe.Pointer(pFKey)).FpNextFrom
				}
			}
		}
	} else {
		if (*(*TParse)(unsafe.Pointer(bp + 32))).FpNewIndex != 0 {
			_sqlite3WalkExprList(tls, bp+472, (*TIndex)(unsafe.Pointer((*(*TParse)(unsafe.Pointer(bp + 32))).FpNewIndex)).FaColExpr)
			_sqlite3WalkExpr(tls, bp+472, (*TIndex)(unsafe.Pointer((*(*TParse)(unsafe.Pointer(bp + 32))).FpNewIndex)).FpPartIdxWhere)
		} else {
			rc = _renameResolveTrigger(tls, bp+32)
			if rc != SQLITE_OK {
				goto renameColumnFunc_done
			}
			pStep = (*TTrigger)(unsafe.Pointer((*(*TParse)(unsafe.Pointer(bp + 32))).FpNewTrigger)).Fstep_list
			for {
				if !(pStep != 0) {
					break
				}
				if (*TTriggerStep)(unsafe.Pointer(pStep)).FpSrc != 0 {
					pTarget = _sqlite3LocateTableItem(tls, bp+32, uint32(0), (*TTriggerStep)(unsafe.Pointer(pStep)).FpSrc+8)
					if pTarget == pTab {
						if (*TTriggerStep)(unsafe.Pointer(pStep)).FpUpsert != 0 {
							pUpsertSet = (*TUpsert)(unsafe.Pointer((*TTriggerStep)(unsafe.Pointer(pStep)).FpUpsert)).FpUpsertSet
							_renameColumnElistNames(tls, unsafe.Pointer(bp+32), unsafe.Pointer(bp), pUpsertSet, zOld)
						}
						_renameColumnIdlistNames(tls, unsafe.Pointer(bp+32), unsafe.Pointer(bp), (*TTriggerStep)(unsafe.Pointer(pStep)).FpIdList, zOld)
						_renameColumnElistNames(tls, unsafe.Pointer(bp+32), unsafe.Pointer(bp), (*TTriggerStep)(unsafe.Pointer(pStep)).FpExprList, zOld)
					}
				}
				goto _8
			_8:
				;
				pStep = (*TTriggerStep)(unsafe.Pointer(pStep)).FpNext
			}
			if (*(*TParse)(unsafe.Pointer(bp + 32))).FpTriggerTab == pTab {
				_renameColumnIdlistNames(tls, unsafe.Pointer(bp+32), unsafe.Pointer(bp), (*TTrigger)(unsafe.Pointer((*(*TParse)(unsafe.Pointer(bp + 32))).FpNewTrigger)).FpColumns, zOld)
			}
			_renameWalkTrigger(tls, bp+472, (*(*TParse)(unsafe.Pointer(bp + 32))).FpNewTrigger)
		}
	}
	rc = _renameEditSql(tls, context, unsafe.Pointer(bp), zSql, zNew, bQuote)
	goto renameColumnFunc_done
renameColumnFunc_done:
	;
	if rc != SQLITE_OK {
		if rc == 1 && _sqlite3WritableSchema(tls, db) != 0 {
			Xsqlite3_result_value(tls, context, *(*uintptr)(unsafe.Pointer(argv)))
		} else {
			if (*(*TParse)(unsafe.Pointer(bp + 32))).FzErrMsg != 0 {
				_renameColumnParseError(tls, context, __ccgo_ts+1732, *(*uintptr)(unsafe.Pointer(argv + 1*8)), *(*uintptr)(unsafe.Pointer(argv + 2*8)), unsafe.Pointer(bp+32))
			} else {
				Xsqlite3_result_error_code(tls, context, rc)
			}
		}
	}
	_renameParseCleanup(tls, unsafe.Pointer(bp+32))
	_renameTokenFree(tls, db, (*(*TRenameCtx)(unsafe.Pointer(bp))).FpList)
	(*Tsqlite3)(unsafe.Pointer(db)).FxAuth = xAuth
	_sqlite3BtreeLeaveAll(tls, db)
}

func _selectInnerLoop(tls *libc.TLS, pParse uintptr, p uintptr, srcTab int32, pSort unsafe.Pointer, pDistinct unsafe.Pointer, pDest unsafe.Pointer, iContinue int32, iBreak int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var addr, addrTest, eDest, eType, hasDistinct, i, i2, iParm, iTab, j, nKey, nPrefixReg, nResultCol, r1, r11, r12, r13, r2, r21, r3, regOrig, regResult, v1 int32
	var ecelFlags Tu8
	var pEList, pSO, v uintptr
	var _ TRowLoadInfo
	v = (*TParse)(unsafe.Pointer(pParse)).FpVdbe
	eDest = int32(*(*Tu8)(pDest))
	iParm = *(*int32)(unsafe.Add(pDest, 4))
	nPrefixReg = 0
	if pDistinct != nil {
		v1 = int32(*(*Tu8)(unsafe.Add(pDistinct, 1)))
	} else {
		v1 = WHERE_DISTINCT_NOOP
	}
	hasDistinct = v1
	if pSort != nil && *(*uintptr)(pSort) == 0 {
		pSort = nil
	}
	if pSort == nil && !(hasDistinct != 0) {
		_codeOffset(tls, v, (*TSelect)(unsafe.Pointer(p)).FiOffset, iContinue)
	}
	nResultCol = (*TExprList)(unsafe.Pointer((*TSelect)(unsafe.Pointer(p)).FpEList)).FnExpr
	if *(*int32)(unsafe.Add(pDest, 12)) == 0 {
		if pSort != nil {
			nPrefixReg = (*TExprList)(unsafe.Pointer(*(*uintptr)(pSort))).FnExpr
			if !(int32(*(*Tu8)(unsafe.Add(pSort, 36)))&int32(1) != 0) {
				nPrefixReg = nPrefixReg + 1
			}
			*(*int32)(unsafe.Pointer(pParse + 60)) += nPrefixReg
		}
		*(*int32)(unsafe.Add(pDest, 12)) = (*TParse)(unsafe.Pointer(pParse)).FnMem + 1
		*(*int32)(unsafe.Pointer(pParse + 60)) += nResultCol
	} else {
		if *(*int32)(unsafe.Add(pDest, 12))+nResultCol > (*TParse)(unsafe.Pointer(pParse)).FnMem {
			*(*int32)(unsafe.Pointer(pParse + 60)) += nResultCol
		}
	}
	*(*int32)(unsafe.Add(pDest, 16)) = nResultCol
	v1 = *(*int32)(unsafe.Add(pDest, 12))
	regResult = v1
	regOrig = v1
	if srcTab >= 0 {
		i = 0
		for {
			if !(i < nResultCol) {
				break
			}
			_sqlite3VdbeAddOp3(tls, v, int32(OP_Column), srcTab, i, regResult+i)
			goto _3
		_3:
			;
			i = i + 1
		}
	} else {
		if eDest != 1 {
			if eDest == 8 || eDest == 7 || eDest == 11 {
				ecelFlags = uint8(SQLITE_ECEL_DUP)
			} else {
				ecelFlags = uint8(0)
			}
			if pSort != nil && hasDistinct == 0 && eDest != 10 && eDest != 12 {
				ecelFlags = uint8(int32(ecelFlags) | int32(12))
				i = *(*int32)(unsafe.Add(pSort, 8))
				for {
					if !(i < (*TExprList)(unsafe.Pointer(*(*uintptr)(pSort))).FnExpr) {
						break
					}
					v1 = int32(*(*Tu16)(unsafe.Pointer(*(*uintptr)(pSort) + 8 + uintptr(i)*32 + 24)))
					j = v1
					if v1 > 0 {
						*(*Tu16)(unsafe.Pointer((*TSelect)(unsafe.Pointer(p)).FpEList + 8 + uintptr(j-1)*32 + 24)) = uint16(i + 1 - *(*int32)(unsafe.Add(pSort, 8)))
					}
					goto _4
				_4:
					;
					i = i + 1
				}
				pEList = (*TSelect)(unsafe.Pointer(p)).FpEList
				i = 0
				for {
					if !(i < (*TExprList)(unsafe.Pointer(pEList)).FnExpr) {
						break
					}
					if int32(*(*Tu16)(unsafe.Pointer(pEList + 8 + uintptr(i)*32 + 24))) > 0 {
						nResultCol = nResultCol - 1
						regOrig = 0
					}
					goto _6
				_6:
					;
					i = i + 1
				}
			}
			(*(*TRowLoadInfo)(unsafe.Pointer(bp))).FregResult = regResult
			(*(*TRowLoadInfo)(unsafe.Pointer(bp))).FecelFlags = ecelFlags
			if (*TSelect)(unsafe.Pointer(p)).FiLimit != 0 && int32(ecelFlags)&8 != 0 && nPrefixReg > 0 {
				*(*uintptr)(unsafe.Add(pSort, 40)) = bp
				regOrig = 0
			} else {
				_innerLoopLoadRow(tls, pParse, p, unsafe.Pointer(bp))
			}
		}
	}
	if hasDistinct != 0 {
		eType = int32(*(*Tu8)(unsafe.Add(pDistinct, 1)))
		iTab = *(*int32)(unsafe.Add(pDistinct, 4))
		iTab = _codeDistinct(tls, pParse, eType, iTab, iContinue, (*TSelect)(unsafe.Pointer(p)).FpEList, regResult)
		_fixDistinctOpenEph(tls, pParse, eType, iTab, *(*int32)(unsafe.Add(pDistinct, 8)))
		if pSort == nil {
			_codeOffset(tls, v, (*TSelect)(unsafe.Pointer(p)).FiOffset, iContinue)
		}
	}
	switch eDest {
	case int32(SRT_Fifo):
		fallthrough
	case int32(SRT_DistFifo):
		fallthrough
	case int32(SRT_Table):
		fallthrough
	case int32(SRT_EphemTab):
		r1 = _sqlite3GetTempRange(tls, pParse, nPrefixReg+1)
		_sqlite3VdbeAddOp3(tls, v, int32(OP_MakeRecord), regResult, nResultCol, r1+nPrefixReg)
		if eDest == 3 {
			addr = _sqlite3VdbeCurrentAddr(tls, v) + 4
			_sqlite3VdbeAddOp4Int(tls, v, int32(OP_Found), iParm+1, addr, r1, 0)
			_sqlite3VdbeAddOp4Int(tls, v, int32(OP_IdxInsert), iParm+1, r1, regResult, nResultCol)
		}
		if pSort != nil {
			_pushOntoSorter(tls, pParse, pSort, p, r1+nPrefixReg, regOrig, int32(1), nPrefixReg)
		} else {
			r2 = _sqlite3GetTempReg(tls, pParse)
			_sqlite3VdbeAddOp2(tls, v, int32(OP_NewRowid), iParm, r2)
			_sqlite3VdbeAddOp3(tls, v, int32(OP_Insert), iParm, r1, r2)
			_sqlite3VdbeChangeP5(tls, v, uint16(OPFLAG_APPEND))
			_sqlite3ReleaseTempReg(tls, pParse, r2)
		}
		_sqlite3ReleaseTempRange(tls, pParse, r1, nPrefixReg+1)
	case int32(SRT_Upfrom):
		if pSort != nil {
			_pushOntoSorter(tls, pParse, pSort, p, regResult, regOrig, nResultCol, nPrefixReg)
		} else {
			i2 = *(*int32)(unsafe.Add(pDest, 8))
			r11 = _sqlite3GetTempReg(tls, pParse)
			_sqlite3VdbeAddOp2(tls, v, int32(OP_IsNull), regResult, iBreak)
			_sqlite3VdbeAddOp3(tls, v, int32(OP_MakeRecord), regResult+libc.BoolInt32(i2 < 0), nResultCol-libc.BoolInt32(i2 < 0), r11)
			if i2 < 0 {
				_sqlite3VdbeAddOp3(tls, v, int32(OP_Insert), iParm, r11, regResult)
			} else {
				_sqlite3VdbeAddOp4Int(tls, v, int32(OP_IdxInsert), iParm, r11, regResult, i2)
			}
		}
		break
		fallthrough
	case int32(SRT_Set):
		if pSort != nil {
			_pushOntoSorter(tls, pParse, pSort, p, regResult, regOrig, nResultCol, nPrefixReg)
			*(*int32)(unsafe.Add(pDest, 8)) = 0
		} else {
			r12 = _sqlite3GetTempReg(tls, pParse)
			_sqlite3VdbeAddOp4(tls, v, int32(OP_MakeRecord), regResult, nResultCol, r12, *(*uintptr)(unsafe.Add(pDest, 24)), nResultCol)
			_sqlite3VdbeAddOp4Int(tls, v, int32(OP_IdxInsert), iParm, r12, regResult, nResultCol)
			if *(*int32)(unsafe.Add(pDest, 8)) != 0 {
				_sqlite3VdbeAddOp4Int(tls, v, int32(OP_FilterAdd), *(*int32)(unsafe.Add(pDest, 8)), 0, regResult, nResultCol)
				_sqlite3VdbeExplain(tls, pParse, uint8(0), __ccgo_ts+20602, 0)
			}
			_sqlite3ReleaseTempReg(tls, pParse, r12)
		}
		break
		fallthrough
	case int32(SRT_Exists):
		_sqlite3VdbeAddOp2(tls, v, int32(OP_Integer), int32(1), iParm)
		break
		fallthrough
	case int32(SRT_Mem):
		if pSort != nil {
			_pushOntoSorter(tls, pParse, pSort, p, regResult, regOrig, nResultCol, nPrefixReg)
			*(*int32)(unsafe.Add(pDest, 4)) = regResult
		} else {
			if regResult != iParm {
				_sqlite3VdbeAddOp3(tls, v, int32(OP_Copy), regResult, iParm, nResultCol-1)
			}
		}
	case int32(SRT_Coroutine):
		fallthrough
	case int32(SRT_Output):
		if pSort != nil {
			_pushOntoSorter(tls, pParse, pSort, p, regResult, regOrig, nResultCol, nPrefixReg)
		} else {
			if eDest == 11 {
				_sqlite3VdbeAddOp1(tls, v, int32(OP_Yield), *(*int32)(unsafe.Add(pDest, 4)))
			} else {
				_sqlite3VdbeAddOp2(tls, v, int32(OP_ResultRow), regResult, nResultCol)
			}
		}
		break
		fallthrough
	case int32(SRT_DistQueue):
		fallthrough
	case int32(SRT_Queue):
		addrTest = 0
		pSO = *(*uintptr)(unsafe.Add(pDest, 32))
		nKey = (*TExprList)(unsafe.Pointer(pSO)).FnExpr
		r13 = _sqlite3GetTempReg(tls, pParse)
		r21 = _sqlite3GetTempRange(tls, pParse, nKey+2)
		r3 = r21 + nKey + 1
		if eDest == 4 {
			addrTest = _sqlite3VdbeAddOp4Int(tls, v, int32(OP_Found), iParm+1, 0, regResult, nResultCol)
		}
		_sqlite3VdbeAddOp3(tls, v, int32(OP_MakeRecord), regResult, nResultCol, r3)
		if eDest == 4 {
			_sqlite3VdbeAddOp2(tls, v, int32(OP_IdxInsert), iParm+1, r3)
			_sqlite3VdbeChangeP5(tls, v, uint16(OPFLAG_USESEEKRESULT))
		}
		i = 0
		for {
			if !(i < nKey) {
				break
			}
			_sqlite3VdbeAddOp2(tls, v, int32(OP_SCopy), regResult+int32(*(*Tu16)(unsafe.Pointer(pSO + 8 + uintptr(i)*32 + 24)))-1, r21+i)
			goto _7
		_7:
			;
			i = i + 1
		}
		_sqlite3VdbeAddOp2(tls, v, int32(OP_Sequence), iParm, r21+nKey)
		_sqlite3VdbeAddOp3(tls, v, int32(OP_MakeRecord), r21, nKey+2, r13)
		_sqlite3VdbeAddOp4Int(tls, v, int32(OP_IdxInsert), iParm, r13, r21, nKey+2)
		if addrTest != 0 {
			_sqlite3VdbeJumpHere(tls, v, addrTest)
		}
		_sqlite3ReleaseTempReg(tls, pParse, r13)
		_sqlite3ReleaseTempRange(tls, pParse, r21, nKey+2)
		break
		fallthrough
	default:
		break
	}
	if pSort == nil && (*TSelect)(unsafe.Pointer(p)).FiLimit != 0 {
		_sqlite3VdbeAddOp2(tls, v, int32(OP_DecrJumpZero), (*TSelect)(unsafe.Pointer(p)).FiLimit, iBreak)
	}
}

func _sqlite3FinishTrigger(tls *libc.TLS, pParse uintptr, pStepList uintptr, pAll unsafe.Pointer) {
	bp := tls.Alloc(160)
	defer tls.Free(160)
	var db, pHash, pLink, pStep, pTab, pTrig, v, z, zName uintptr
	var iDb int32
	var n Ti64
	var _ TToken
	var _ TDbFixer
	pTrig = (*TParse)(unsafe.Pointer(pParse)).FpNewTrigger
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	(*TParse)(unsafe.Pointer(pParse)).FpNewTrigger = uintptr(0)
	if (*TParse)(unsafe.Pointer(pParse)).FnErr != 0 || !(pTrig != 0) {
		goto triggerfinish_cleanup
	}
	zName = (*TTrigger)(unsafe.Pointer(pTrig)).FzName
	iDb = _sqlite3SchemaToIndex(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, (*TTrigger)(unsafe.Pointer(pTrig)).FpSchema)
	(*TTrigger)(unsafe.Pointer(pTrig)).Fstep_list = pStepList
	n = 0
	for {
		if !(pStepList != 0) {
			break
		}
		(*TTriggerStep)(unsafe.Pointer(pStepList)).FpTrig = pTrig
		pStepList = (*TTriggerStep)(unsafe.Pointer(pStepList)).FpNext
		goto _1
	_1:
		;
		n = n + 1
	}
	if n > int64(*(*int32)(unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb + 136 + 14*4))) {
		_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+22268, libc.VaList(bp+120, zName))
		goto triggerfinish_cleanup
	}
	_sqlite3TokenInit(tls, unsafe.Pointer(bp+96), (*TTrigger)(unsafe.Pointer(pTrig)).FzName)
	_sqlite3FixInit(tls, bp, pParse, iDb, __ccgo_ts+22019, bp+96)
	if _sqlite3FixTriggerStep(tls, bp, (*TTrigger)(unsafe.Pointer(pTrig)).Fstep_list) != 0 || _sqlite3FixExpr(tls, bp, (*TTrigger)(unsafe.Pointer(pTrig)).FpWhen) != 0 {
		goto triggerfinish_cleanup
	}
	if int32((*TParse)(unsafe.Pointer(pParse)).FeParseMode) >= 2 {
		(*TParse)(unsafe.Pointer(pParse)).FpNewTrigger = pTrig
		pTrig = uintptr(0)
	} else {
		if !((*Tsqlite3)(unsafe.Pointer(db)).Finit1.Fbusy != 0) {
			if _sqlite3ReadOnlyShadowTables(tls, db) != 0 {
				pStep = (*TTrigger)(unsafe.Pointer(pTrig)).Fstep_list
				for {
					if !(pStep != 0) {
						break
					}
					if (*TTriggerStep)(unsafe.Pointer(pStep)).FpSrc != 0 && _sqlite3ShadowTableName(tls, db, (*(*TSrcItem)(unsafe.Pointer((*TTriggerStep)(unsafe.Pointer(pStep)).FpSrc + 8))).FzName) != 0 {
						_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+22305, libc.VaList(bp+120, (*TTrigger)(unsafe.Pointer(pTrig)).FzName, (*(*TSrcItem)(unsafe.Pointer((*TTriggerStep)(unsafe.Pointer(pStep)).FpSrc + 8))).FzName))
						goto triggerfinish_cleanup
					}
					goto _2
				_2:
					;
					pStep = (*TTriggerStep)(unsafe.Pointer(pStep)).FpNext
				}
			}
			v = _sqlite3GetVdbe(tls, pParse)
			if v == 0 {
				goto triggerfinish_cleanup
			}
			_sqlite3BeginWriteOperation(tls, pParse, 0, iDb)
			z = _sqlite3DbStrNDup(tls, db, *(*uintptr)(pAll), uint64(*(*uint32)(unsafe.Add(pAll, 8))))
			_sqlite3NestedParse(tls, pParse, __ccgo_ts+22353, libc.VaList(bp+120, (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb)*32))).FzDbSName, zName, (*TTrigger)(unsafe.Pointer(pTrig)).Ftable, z))
			_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), z)
			_sqlite3ChangeCookie(tls, pParse, iDb)
			_sqlite3VdbeAddParseSchemaOp(tls, v, iDb, _sqlite3MPrintf(tls, db, __ccgo_ts+22428, libc.VaList(bp+120, zName)), uint16(0))
		}
	}
	if (*Tsqlite3)(unsafe.Pointer(db)).Finit1.Fbusy != 0 {
		pLink = pTrig
		pHash = (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb)*32))).FpSchema + 56
		pTrig = _sqlite3HashInsert(tls, pHash, zName, pTrig)
		if pTrig != 0 {
			_sqlite3OomFault(tls, db)
		} else {
			if (*TTrigger)(unsafe.Pointer(pLink)).FpSchema == (*TTrigger)(unsafe.Pointer(pLink)).FpTabSchema {
				pTab = _sqlite3HashFind(tls, unsafe.Pointer((*TTrigger)(unsafe.Pointer(pLink)).FpTabSchema+8), (*TTrigger)(unsafe.Pointer(pLink)).Ftable)
				(*TTrigger)(unsafe.Pointer(pLink)).FpNext = (*TTable)(unsafe.Pointer(pTab)).FpTrigger
				(*TTable)(unsafe.Pointer(pTab)).FpTrigger = pLink
			}
		}
	}
	goto triggerfinish_cleanup
triggerfinish_cleanup:
	;
	_sqlite3DeleteTrigger(tls, unsafe.Pointer(db), pTrig)
	_sqlite3DeleteTriggerStep(tls, unsafe.Pointer(db), pStepList)
}

func _codeTriggerProgram(tls *libc.TLS, pParse uintptr, pStepList uintptr, orconf int32) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var db, pSelect, pStep, v uintptr
	var sDest TSelectDest
	var v2 int32
	v = (*TParse)(unsafe.Pointer(pParse)).FpVdbe
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	pStep = pStepList
	for {
		if !(pStep != 0) {
			break
		}
		if orconf == 11 {
			v2 = int32((*TTriggerStep)(unsafe.Pointer(pStep)).Forconf)
		} else {
			v2 = int32(uint8(orconf))
		}
		(*TParse)(unsafe.Pointer(pParse)).FeOrconf = uint8(v2)
		if (*TTriggerStep)(unsafe.Pointer(pStep)).FzSpan != 0 {
			_sqlite3VdbeAddOp4(tls, v, int32(OP_Trace), int32(0x7fffffff), int32(1), 0, _sqlite3MPrintf(tls, db, __ccgo_ts+6555, libc.VaList(bp+8, (*TTriggerStep)(unsafe.Pointer(pStep)).FzSpan)), -int32(7))
		}
		switch int32((*TTriggerStep)(unsafe.Pointer(pStep)).Fop) {
		case int32(TK_UPDATE):
			_sqlite3Update(tls, pParse, _sqlite3SrcListDup(tls, db, (*TTriggerStep)(unsafe.Pointer(pStep)).FpSrc, 0), _sqlite3ExprListDup(tls, db, (*TTriggerStep)(unsafe.Pointer(pStep)).FpExprList, 0), _sqlite3ExprDup(tls, db, (*TTriggerStep)(unsafe.Pointer(pStep)).FpWhere, 0), int32((*TParse)(unsafe.Pointer(pParse)).FeOrconf), uintptr(0), uintptr(0), uintptr(0))
			_sqlite3VdbeAddOp0(tls, v, int32(OP_ResetCount))
		case int32(TK_INSERT):
			_sqlite3Insert(tls, pParse, _sqlite3SrcListDup(tls, db, (*TTriggerStep)(unsafe.Pointer(pStep)).FpSrc, 0), _sqlite3SelectDup(tls, db, (*TTriggerStep)(unsafe.Pointer(pStep)).FpSelect, 0), _sqlite3IdListDup(tls, db, (*TTriggerStep)(unsafe.Pointer(pStep)).FpIdList), int32((*TParse)(unsafe.Pointer(pParse)).FeOrconf), _sqlite3UpsertDup(tls, db, (*TTriggerStep)(unsafe.Pointer(pStep)).FpUpsert))
			_sqlite3VdbeAddOp0(tls, v, int32(OP_ResetCount))
		case int32(TK_DELETE):
			_sqlite3DeleteFrom(tls, pParse, _sqlite3SrcListDup(tls, db, (*TTriggerStep)(unsafe.Pointer(pStep)).FpSrc, 0), _sqlite3ExprDup(tls, db, (*TTriggerStep)(unsafe.Pointer(pStep)).FpWhere, 0), uintptr(0), uintptr(0))
			_sqlite3VdbeAddOp0(tls, v, int32(OP_ResetCount))
		default:
			pSelect = _sqlite3SelectDup(tls, db, (*TTriggerStep)(unsafe.Pointer(pStep)).FpSelect, 0)
			_sqlite3SelectDestInit(tls, unsafe.Pointer(&sDest), int32(SRT_Discard), 0)
			_sqlite3Select(tls, pParse, pSelect, unsafe.Pointer(&sDest))
			_sqlite3SelectDelete(tls, unsafe.Pointer(db), pSelect)
			break
		}
		goto _1
	_1:
		;
		pStep = (*TTriggerStep)(unsafe.Pointer(pStep)).FpNext
	}
	return 0
}

func _memdbFullPathname(tls *libc.TLS, pVfs uintptr, zPath uintptr, nOut int32, zOut uintptr) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	_ = pVfs
	Xsqlite3_snprintf(tls, nOut, zOut, __ccgo_ts+3982, libc.VaList(bp+8, zPath))
	return SQLITE_OK
}

func _multiSelectValues(tls *libc.TLS, pParse uintptr, p uintptr, pDest unsafe.Pointer) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var bShowAll, nRow, rc int32
	var v1 uintptr
	nRow = int32(1)
	rc = 0
	bShowAll = libc.BoolInt32((*TSelect)(unsafe.Pointer(p)).FpLimit == 0)
	for cond := true; cond; cond = int32(1) != 0 {
		if (*TSelect)(unsafe.Pointer(p)).FpWin != 0 {
			return -int32(1)
		}
		if (*TSelect)(unsafe.Pointer(p)).FpPrior == 0 {
			break
		}
		p = (*TSelect)(unsafe.Pointer(p)).FpPrior
		nRow = nRow + bShowAll
	}
	if nRow == 1 {
		v1 = __ccgo_ts + 1732
	} else {
		v1 = __ccgo_ts + 20942
	}
	_sqlite3VdbeExplain(tls, pParse, uint8(0), __ccgo_ts+20944, libc.VaList(bp+8, nRow, v1))
	for p != 0 {
		_selectInnerLoop(tls, pParse, p, -int32(1), nil, nil, pDest, int32(1), int32(1))
		if !(bShowAll != 0) {
			break
		}
		(*TSelect)(unsafe.Pointer(p)).FnSelectRow = int16(nRow)
		p = (*TSelect)(unsafe.Pointer(p)).FpNext
	}
	return rc
}

func _pthreadMutexTry(tls *libc.TLS, p uintptr) (r int32) {
	var rc int32
	if libc.Xpthread_mutex_trylock(tls, p) == 0 {
		rc = SQLITE_OK
	} else {
		rc = int32(SQLITE_BUSY)
	}
	return rc
}

func _triggersReallyExist(tls *libc.TLS, pParse uintptr, pTab uintptr, op int32, pChanges uintptr, pMask unsafe.Pointer) (r uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var mask int32
	var p, pList, v1 uintptr
	mask = 0
	pList = uintptr(0)
	pList = _sqlite3TriggerList(tls, pParse, pTab)
	if pList != 0 {
		p = pList
		if (*Tsqlite3)(unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb)).Fflags&262144 == 0 && (*TTable)(unsafe.Pointer(pTab)).FpTrigger != 0 && _sqlite3SchemaToIndex(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, (*TTrigger)(unsafe.Pointer((*TTable)(unsafe.Pointer(pTab)).FpTrigger)).FpSchema) != 1 {
			if pList == (*TTable)(unsafe.Pointer(pTab)).FpTrigger {
				pList = uintptr(0)
				goto exit_triggers_exist
			}
			for (*TTrigger)(unsafe.Pointer(p)).FpNext != 0 && (*TTrigger)(unsafe.Pointer(p)).FpNext != (*TTable)(unsafe.Pointer(pTab)).FpTrigger {
				p = (*TTrigger)(unsafe.Pointer(p)).FpNext
			}
			(*TTrigger)(unsafe.Pointer(p)).FpNext = uintptr(0)
			p = pList
		}
		for cond := true; cond; cond = p != 0 {
			if int32((*TTrigger)(unsafe.Pointer(p)).Fop) == op && _checkColumnOverlap(tls, (*TTrigger)(unsafe.Pointer(p)).FpColumns, pChanges) != 0 {
				mask = mask | int32((*TTrigger)(unsafe.Pointer(p)).Ftr_tm)
			} else {
				if int32((*TTrigger)(unsafe.Pointer(p)).Fop) == 151 {
					(*TTrigger)(unsafe.Pointer(p)).Fop = uint8(op)
					if int32((*TTable)(unsafe.Pointer(pTab)).FeTabType) == 1 {
						if op != 128 {
							if op == 129 {
								v1 = __ccgo_ts + 22634
							} else {
								v1 = __ccgo_ts + 22641
							}
							_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+22648, libc.VaList(bp+8, v1))
						}
						(*TTrigger)(unsafe.Pointer(p)).Ftr_tm = uint8(TRIGGER_BEFORE)
					} else {
						(*TTrigger)(unsafe.Pointer(p)).Ftr_tm = uint8(TRIGGER_AFTER)
					}
					mask = mask | int32((*TTrigger)(unsafe.Pointer(p)).Ftr_tm)
				} else {
					if (*TTrigger)(unsafe.Pointer(p)).FbReturning != 0 && int32((*TTrigger)(unsafe.Pointer(p)).Fop) == 128 && op == 130 && (*TParse)(unsafe.Pointer(pParse)).FpToplevel == 0 {
						mask = mask | int32((*TTrigger)(unsafe.Pointer(p)).Ftr_tm)
					}
				}
			}
			p = (*TTrigger)(unsafe.Pointer(p)).FpNext
		}
	}
	goto exit_triggers_exist
exit_triggers_exist:
	;
	if pMask != nil {
		*(*int32)(pMask) = mask
	}
	if mask != 0 {
		v1 = pList
	} else {
		v1 = uintptr(0)
	}
	return v1
}

func _exprAnalyzeOrTerm(tls *libc.TLS, pSrc uintptr, pWC uintptr, idxTerm int32) {
	var affLeft, affRight, i, iColumn, iCursor, iOne, iTwo, idxNew, j, j1, okToChngToIN, v7, v9 int32
	var b, b1, chngToIN, indexable TBitmask
	var db, pAndInfo, pAndTerm, pAndWC, pCollSeq, pDup, pExpr, pLeft, pLeft1, pList, pNew, pOne, pOrInfo, pOrTerm, pOrWc, pOther, pParse, pTerm, pThis, pTwo, pWInfo, v1, v2 uintptr
	pWInfo = (*TWhereClause)(unsafe.Pointer(pWC)).FpWInfo
	pParse = (*TWhereInfo)(unsafe.Pointer(pWInfo)).FpParse
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	pTerm = (*TWhereClause)(unsafe.Pointer(pWC)).Fa + uintptr(idxTerm)*56
	pExpr = (*TWhereTerm)(unsafe.Pointer(pTerm)).FpExpr
	v1 = _sqlite3DbMallocZero(tls, db, uint64(496))
	pOrInfo = v1
	*(*uintptr)(unsafe.Pointer(pTerm + 32)) = v1
	if pOrInfo == 0 {
		return
	}
	v1 = pTerm + 18
	*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) | int32(16))
	pOrWc = pOrInfo
	*(*[448]byte)(unsafe.Pointer(pOrWc + 40)) = [448]byte{}
	_sqlite3WhereClauseInit(tls, pOrWc, pWInfo)
	_sqlite3WhereSplit(tls, pOrWc, pExpr, uint8(TK_OR))
	_sqlite3WhereExprAnalyze(tls, pSrc, pOrWc)
	if (*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed != 0 {
		return
	}
	indexable = uint64(18446744073709551615)
	chngToIN = uint64(18446744073709551615)
	i = (*TWhereClause)(unsafe.Pointer(pOrWc)).FnTerm - 1
	pOrTerm = (*TWhereClause)(unsafe.Pointer(pOrWc)).Fa
	for {
		if !(i >= 0 && indexable != 0) {
			break
		}
		if int32((*TWhereTerm)(unsafe.Pointer(pOrTerm)).FeOperator)&511 == 0 {
			chngToIN = uint64(0)
			pAndInfo = _sqlite3DbMallocRawNN(tls, db, uint64(488))
			if pAndInfo != 0 {
				b = uint64(0)
				*(*uintptr)(unsafe.Pointer(pOrTerm + 32)) = pAndInfo
				v1 = pOrTerm + 18
				*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) | int32(32))
				(*TWhereTerm)(unsafe.Pointer(pOrTerm)).FeOperator = uint16(WO_AND)
				(*TWhereTerm)(unsafe.Pointer(pOrTerm)).FleftCursor = -int32(1)
				pAndWC = pAndInfo
				*(*[448]byte)(unsafe.Pointer(pAndWC + 40)) = [448]byte{}
				_sqlite3WhereClauseInit(tls, pAndWC, (*TWhereClause)(unsafe.Pointer(pWC)).FpWInfo)
				_sqlite3WhereSplit(tls, pAndWC, (*TWhereTerm)(unsafe.Pointer(pOrTerm)).FpExpr, uint8(TK_AND))
				_sqlite3WhereExprAnalyze(tls, pSrc, pAndWC)
				(*TWhereClause)(unsafe.Pointer(pAndWC)).FpOuter = pWC
				if !((*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed != 0) {
					j = 0
					pAndTerm = (*TWhereClause)(unsafe.Pointer(pAndWC)).Fa
					for {
						if !(j < (*TWhereClause)(unsafe.Pointer(pAndWC)).FnTerm) {
							break
						}
						if _allowedOp(tls, int32((*TExpr)(unsafe.Pointer((*TWhereTerm)(unsafe.Pointer(pAndTerm)).FpExpr)).Fop)) != 0 || int32((*TWhereTerm)(unsafe.Pointer(pAndTerm)).FeOperator) == 64 {
							b = b | _sqlite3WhereGetMask(tls, pWInfo+592, (*TWhereTerm)(unsafe.Pointer(pAndTerm)).FleftCursor)
						}
						goto _5
					_5:
						;
						j = j + 1
						pAndTerm += 56
					}
				}
				indexable = indexable & b
			}
		} else {
			if int32((*TWhereTerm)(unsafe.Pointer(pOrTerm)).FwtFlags)&8 != 0 {
			} else {
				b1 = _sqlite3WhereGetMask(tls, pWInfo+592, (*TWhereTerm)(unsafe.Pointer(pOrTerm)).FleftCursor)
				if int32((*TWhereTerm)(unsafe.Pointer(pOrTerm)).FwtFlags)&2 != 0 {
					pOther = (*TWhereClause)(unsafe.Pointer(pOrWc)).Fa + uintptr((*TWhereTerm)(unsafe.Pointer(pOrTerm)).FiParent)*56
					b1 = b1 | _sqlite3WhereGetMask(tls, pWInfo+592, (*TWhereTerm)(unsafe.Pointer(pOther)).FleftCursor)
				}
				indexable = indexable & b1
				if int32((*TWhereTerm)(unsafe.Pointer(pOrTerm)).FeOperator)&2 == 0 {
					chngToIN = uint64(0)
				} else {
					chngToIN = chngToIN & b1
				}
			}
		}
		goto _3
	_3:
		;
		i = i - 1
		pOrTerm += 56
	}
	(*TWhereOrInfo)(unsafe.Pointer(pOrInfo)).Findexable = indexable
	(*TWhereTerm)(unsafe.Pointer(pTerm)).FeOperator = uint16(WO_OR)
	(*TWhereTerm)(unsafe.Pointer(pTerm)).FleftCursor = -int32(1)
	if indexable != 0 {
		(*TWhereClause)(unsafe.Pointer(pWC)).FhasOr = uint8(1)
	}
	if indexable != 0 && (*TWhereClause)(unsafe.Pointer(pOrWc)).FnTerm == 2 {
		iOne = 0
		for {
			v7 = iOne
			iOne = iOne + 1
			v1 = _whereNthSubterm(tls, (*TWhereClause)(unsafe.Pointer(pOrWc)).Fa, v7)
			pOne = v1
			if !(v1 != 0) {
				break
			}
			iTwo = 0
			for {
				v9 = iTwo
				iTwo = iTwo + 1
				v2 = _whereNthSubterm(tls, (*TWhereClause)(unsafe.Pointer(pOrWc)).Fa+1*56, v9)
				pTwo = v2
				if !(v2 != 0) {
					break
				}
				_whereCombineDisjuncts(tls, pSrc, pWC, pOne, pTwo)
			}
		}
	}
	if chngToIN != 0 {
		okToChngToIN = 0
		iColumn = -int32(1)
		iCursor = -int32(1)
		j1 = 0
		j1 = 0
		for {
			if !(j1 < 2 && !(okToChngToIN != 0)) {
				break
			}
			pLeft = uintptr(0)
			pOrTerm = (*TWhereClause)(unsafe.Pointer(pOrWc)).Fa
			i = (*TWhereClause)(unsafe.Pointer(pOrWc)).FnTerm - 1
			for {
				if !(i >= 0) {
					break
				}
				v1 = pOrTerm + 18
				*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) & int32(-65))
				if (*TWhereTerm)(unsafe.Pointer(pOrTerm)).FleftCursor == iCursor {
					goto _11
				}
				if chngToIN&_sqlite3WhereGetMask(tls, pWInfo+592, (*TWhereTerm)(unsafe.Pointer(pOrTerm)).FleftCursor) == 0 {
					goto _11
				}
				iColumn = (*(*struct {
					FleftColumn int32
					FiField     int32
				})(unsafe.Pointer(pOrTerm + 32))).FleftColumn
				iCursor = (*TWhereTerm)(unsafe.Pointer(pOrTerm)).FleftCursor
				pLeft = (*TExpr)(unsafe.Pointer((*TWhereTerm)(unsafe.Pointer(pOrTerm)).FpExpr)).FpLeft
				break
				goto _11
			_11:
				;
				i = i - 1
				pOrTerm += 56
			}
			if i < 0 {
				break
			}
			okToChngToIN = int32(1)
			for {
				if !(i >= 0 && okToChngToIN != 0) {
					break
				}
				if (*TWhereTerm)(unsafe.Pointer(pOrTerm)).FleftCursor != iCursor {
					v1 = pOrTerm + 18
					*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) & int32(-65))
				} else {
					if (*(*struct {
						FleftColumn int32
						FiField     int32
					})(unsafe.Pointer(pOrTerm + 32))).FleftColumn != iColumn || iColumn == -int32(2) && _sqlite3ExprCompare(tls, pParse, (*TExpr)(unsafe.Pointer((*TWhereTerm)(unsafe.Pointer(pOrTerm)).FpExpr)).FpLeft, pLeft, -int32(1)) != 0 {
						okToChngToIN = 0
					} else {
						affRight = int32(_sqlite3ExprAffinity(tls, (*TExpr)(unsafe.Pointer((*TWhereTerm)(unsafe.Pointer(pOrTerm)).FpExpr)).FpRight))
						affLeft = int32(_sqlite3ExprAffinity(tls, (*TExpr)(unsafe.Pointer((*TWhereTerm)(unsafe.Pointer(pOrTerm)).FpExpr)).FpLeft))
						if affRight != 0 && affRight != affLeft {
							okToChngToIN = 0
						} else {
							v1 = pOrTerm + 18
							*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) | int32(64))
						}
					}
				}
				goto _13
			_13:
				;
				i = i - 1
				pOrTerm += 56
			}
			goto _10
		_10:
			;
			j1 = j1 + 1
		}
		if okToChngToIN != 0 {
			pList = uintptr(0)
			pLeft1 = uintptr(0)
			pCollSeq = uintptr(0)
			i = (*TWhereClause)(unsafe.Pointer(pOrWc)).FnTerm - 1
			pOrTerm = (*TWhereClause)(unsafe.Pointer(pOrWc)).Fa
			for {
				if !(i >= 0) {
					break
				}
				if int32((*TWhereTerm)(unsafe.Pointer(pOrTerm)).FwtFlags)&64 == 0 {
					goto _16
				}
				pThis = (*TWhereTerm)(unsafe.Pointer(pOrTerm)).FpExpr
				pDup = _sqlite3ExprDup(tls, db, (*TExpr)(unsafe.Pointer(pThis)).FpRight, 0)
				pList = _sqlite3ExprListAppend(tls, (*TWhereInfo)(unsafe.Pointer(pWInfo)).FpParse, pList, pDup)
				if pLeft1 == 0 {
					pLeft1 = (*TExpr)(unsafe.Pointer(pThis)).FpLeft
					pCollSeq = _sqlite3ExprCompareCollSeq(tls, pParse, unsafe.Pointer(pThis))
				} else {
					if pCollSeq != _sqlite3ExprCompareCollSeq(tls, pParse, unsafe.Pointer(pThis)) {
						pLeft1 = uintptr(0)
						break
					}
				}
				goto _16
			_16:
				;
				i = i - 1
				pOrTerm += 56
			}
			if pLeft1 == 0 {
				pNew = uintptr(0)
			} else {
				pDup = _sqlite3ExprDup(tls, db, pLeft1, 0)
				if _sqlite3ExprCollSeq(tls, pParse, pDup) != pCollSeq && pCollSeq != 0 {
					pDup = _sqlite3ExprAddCollateString(tls, pParse, pDup, (*TCollSeq)(unsafe.Pointer(pCollSeq)).FzName)
				}
				pNew = _sqlite3PExpr(tls, pParse, int32(TK_IN), pDup, uintptr(0))
			}
			if pNew != 0 {
				_transferJoinMarkings(tls, pNew, pExpr)
				*(*uintptr)(unsafe.Pointer(pNew + 32)) = pList
				idxNew = _whereClauseInsert(tls, pWC, pNew, uint16(3))
				_exprAnalyze(tls, pSrc, pWC, idxNew)
				_markTermAsChild(tls, pWC, idxNew, idxTerm)
			} else {
				_sqlite3ExprListDelete(tls, unsafe.Pointer(db), pList)
			}
		}
	}
}

func _sqlite3VdbeMemSetStr(tls *libc.TLS, pMem uintptr, z uintptr, n Ti64, enc Tu8, __ccgo_fp_xDel uintptr) (r int32) {
	var flags Tu16
	var iLimit, v2 int32
	var nAlloc, nByte Ti64
	var v3 int64
	nByte = n
	if !(z != 0) {
		_sqlite3VdbeMemSetNull(tls, pMem)
		return SQLITE_OK
	}
	if (*TMem)(unsafe.Pointer(pMem)).Fdb != 0 {
		iLimit = *(*int32)(unsafe.Pointer((*TMem)(unsafe.Pointer(pMem)).Fdb + 136))
	} else {
		iLimit = int32(SQLITE_MAX_LENGTH)
	}
	if nByte < 0 {
		if int32(enc) == 1 {
			nByte = int64(libc.Xstrlen(tls, z))
		} else {
			nByte = 0
			for {
				if !(nByte <= int64(iLimit) && int32(*(*int8)(unsafe.Pointer(z + uintptr(nByte))))|int32(*(*int8)(unsafe.Pointer(z + uintptr(nByte+1)))) != 0) {
					break
				}
				goto _1
			_1:
				;
				nByte = nByte + 2
			}
		}
		flags = uint16(514)
	} else {
		if int32(enc) == 0 {
			flags = uint16(MEM_Blob)
			enc = uint8(SQLITE_UTF8)
		} else {
			flags = uint16(MEM_Str)
		}
	}
	if nByte > int64(iLimit) {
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
		nAlloc = nByte
		if int32(flags)&512 != 0 {
			if int32(enc) == 1 {
				v2 = int32(1)
			} else {
				v2 = int32(2)
			}
			nAlloc = nAlloc + int64(v2)
		}
		if nAlloc > int64(32) {
			v3 = nAlloc
		} else {
			v3 = int64(32)
		}
		if _sqlite3VdbeMemClearAndResize(tls, pMem, int32(v3)) != 0 {
			return int32(SQLITE_NOMEM)
		}
		libc.Xmemcpy(tls, (*TMem)(unsafe.Pointer(pMem)).Fz, z, uint64(nAlloc))
	} else {
		_sqlite3VdbeMemRelease(tls, pMem)
		(*TMem)(unsafe.Pointer(pMem)).Fz = z
		if __ccgo_fp_xDel == __ccgo_fp(callback_sqlite3RowSetClear()) {
			(*TMem)(unsafe.Pointer(pMem)).FzMalloc = (*TMem)(unsafe.Pointer(pMem)).Fz
			(*TMem)(unsafe.Pointer(pMem)).FszMalloc = _sqlite3DbMallocSize(tls, unsafe.Pointer((*TMem)(unsafe.Pointer(pMem)).Fdb), (*TMem)(unsafe.Pointer(pMem)).FzMalloc)
		} else {
			(*TMem)(unsafe.Pointer(pMem)).FxDel = __ccgo_fp_xDel
			if __ccgo_fp_xDel == uintptr(0) {
				v2 = int32(MEM_Static)
			} else {
				v2 = int32(MEM_Dyn)
			}
			flags = uint16(int32(flags) | v2)
		}
	}
	(*TMem)(unsafe.Pointer(pMem)).Fn = int32(nByte & int64(2147483647))
	(*TMem)(unsafe.Pointer(pMem)).Fflags = flags
	(*TMem)(unsafe.Pointer(pMem)).Fenc = enc
	if int32(enc) > 1 && _sqlite3VdbeMemHandleBom(tls, pMem) != 0 {
		return int32(SQLITE_NOMEM)
	}
	return SQLITE_OK
}

func _resolveOrderGroupBy(tls *libc.TLS, pNC uintptr, pSelect uintptr, pOrderBy uintptr, zType uintptr) (r int32) {
	var i, iCol, j, nResult int32
	var pE, pE2, pItem, pParse uintptr
	nResult = (*TExprList)(unsafe.Pointer((*TSelect)(unsafe.Pointer(pSelect)).FpEList)).FnExpr
	pParse = (*TNameContext)(unsafe.Pointer(pNC)).FpParse
	i = 0
	pItem = pOrderBy + 8
	for {
		if !(i < (*TExprList)(unsafe.Pointer(pOrderBy)).FnExpr) {
			break
		}
		pE = (*TExprList_item)(unsafe.Pointer(pItem)).FpExpr
		pE2 = _sqlite3ExprSkipCollateAndLikely(tls, pE)
		if pE2 == 0 {
			goto _1
		}
		if int32(*(*int8)(unsafe.Pointer(zType))) != 71 {
			iCol = _resolveAsName(tls, pParse, (*TSelect)(unsafe.Pointer(pSelect)).FpEList, pE2)
			if iCol > 0 {
				(*(*struct {
					FiOrderByCol Tu16
					FiAlias      Tu16
				})(unsafe.Pointer(pItem + 24))).FiOrderByCol = uint16(iCol)
				goto _1
			}
		}
		if _sqlite3ExprIsInteger(tls, pE2, unsafe.Pointer(&iCol), uintptr(0), 0) != 0 {
			if iCol < 1 || iCol > 65535 {
				_resolveOutOfRangeError(tls, pParse, zType, i+1, nResult, pE2)
				return int32(1)
			}
			(*(*struct {
				FiOrderByCol Tu16
				FiAlias      Tu16
			})(unsafe.Pointer(pItem + 24))).FiOrderByCol = uint16(iCol)
			goto _1
		}
		(*(*struct {
			FiOrderByCol Tu16
			FiAlias      Tu16
		})(unsafe.Pointer(pItem + 24))).FiOrderByCol = uint16(0)
		if _sqlite3ResolveExprNames(tls, pNC, pE) != 0 {
			return int32(1)
		}
		j = 0
		for {
			if !(j < (*TExprList)(unsafe.Pointer((*TSelect)(unsafe.Pointer(pSelect)).FpEList)).FnExpr) {
				break
			}
			if _sqlite3ExprCompare(tls, uintptr(0), pE, (*(*TExprList_item)(unsafe.Pointer((*TSelect)(unsafe.Pointer(pSelect)).FpEList + 8 + uintptr(j)*32))).FpExpr, -int32(1)) == 0 {
				_windowRemoveExprFromSelect(tls, pSelect, pE)
				(*(*struct {
					FiOrderByCol Tu16
					FiAlias      Tu16
				})(unsafe.Pointer(pItem + 24))).FiOrderByCol = uint16(j + 1)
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
		pItem += 32
	}
	return _sqlite3ResolveOrderGroupBy(tls, pParse, pSelect, pOrderBy, zType)
}

func _sqlite3SrcListDup(tls *libc.TLS, db uintptr, p uintptr, flags int32) (r uintptr) {
	var i int32
	var pNew, pNewItem, pNewSubq, pOldItem, pTab, v3 uintptr
	var v1 Tu32
	if p == 0 {
		return uintptr(0)
	}
	pNew = _sqlite3DbMallocRawNN(tls, db, uint64(uint64(8)+uint64((*TSrcList)(unsafe.Pointer(p)).FnSrc)*uint64(80)))
	if pNew == 0 {
		return uintptr(0)
	}
	v1 = uint32((*TSrcList)(unsafe.Pointer(p)).FnSrc)
	(*TSrcList)(unsafe.Pointer(pNew)).FnAlloc = v1
	(*TSrcList)(unsafe.Pointer(pNew)).FnSrc = int32(v1)
	i = 0
	for {
		if !(i < (*TSrcList)(unsafe.Pointer(p)).FnSrc) {
			break
		}
		pNewItem = pNew + 8 + uintptr(i)*80
		pOldItem = p + 8 + uintptr(i)*80
		(*TSrcItem)(unsafe.Pointer(pNewItem)).Ffg = (*TSrcItem)(unsafe.Pointer(pOldItem)).Ffg
		if int32(*(*uint32)(unsafe.Pointer(pOldItem + 24 + 4))&0x4>>2) != 0 {
			pNewSubq = _sqlite3DbMallocRaw(tls, db, uint64(24))
			if pNewSubq == 0 {
				libc.SetBitFieldPtr32Uint32(pNewItem+24+4, uint32(0), 2, 0x4)
			} else {
				libc.Xmemcpy(tls, pNewSubq, *(*uintptr)(unsafe.Pointer(pOldItem + 72)), uint64(24))
				(*TSubquery)(unsafe.Pointer(pNewSubq)).FpSelect = _sqlite3SelectDup(tls, db, (*TSubquery)(unsafe.Pointer(pNewSubq)).FpSelect, flags)
				if (*TSubquery)(unsafe.Pointer(pNewSubq)).FpSelect == 0 {
					_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), pNewSubq)
					pNewSubq = uintptr(0)
					libc.SetBitFieldPtr32Uint32(pNewItem+24+4, uint32(0), 2, 0x4)
				}
			}
			*(*uintptr)(unsafe.Pointer(pNewItem + 72)) = pNewSubq
		} else {
			if int32(*(*uint32)(unsafe.Pointer(pOldItem + 24 + 4))&0x10000>>16) != 0 {
				*(*uintptr)(unsafe.Pointer(pNewItem + 72)) = *(*uintptr)(unsafe.Pointer(pOldItem + 72))
			} else {
				*(*uintptr)(unsafe.Pointer(pNewItem + 72)) = _sqlite3DbStrDup(tls, db, *(*uintptr)(unsafe.Pointer(pOldItem + 72)))
			}
		}
		(*TSrcItem)(unsafe.Pointer(pNewItem)).FzName = _sqlite3DbStrDup(tls, db, (*TSrcItem)(unsafe.Pointer(pOldItem)).FzName)
		(*TSrcItem)(unsafe.Pointer(pNewItem)).FzAlias = _sqlite3DbStrDup(tls, db, (*TSrcItem)(unsafe.Pointer(pOldItem)).FzAlias)
		(*TSrcItem)(unsafe.Pointer(pNewItem)).FiCursor = (*TSrcItem)(unsafe.Pointer(pOldItem)).FiCursor
		if int32(*(*uint32)(unsafe.Pointer(pNewItem + 24 + 4))&0x2>>1) != 0 {
			*(*uintptr)(unsafe.Pointer(pNewItem + 48)) = _sqlite3DbStrDup(tls, db, *(*uintptr)(unsafe.Pointer(pOldItem + 48)))
		} else {
			if int32(*(*uint32)(unsafe.Pointer(pNewItem + 24 + 4))&0x8>>3) != 0 {
				*(*uintptr)(unsafe.Pointer(pNewItem + 48)) = _sqlite3ExprListDup(tls, db, *(*uintptr)(unsafe.Pointer(pOldItem + 48)), flags)
			} else {
				*(*Tu32)(unsafe.Pointer(&(*TSrcItem)(unsafe.Pointer(pNewItem)).Fu1)) = *(*Tu32)(unsafe.Pointer(&(*TSrcItem)(unsafe.Pointer(pOldItem)).Fu1))
			}
		}
		(*TSrcItem)(unsafe.Pointer(pNewItem)).Fu2 = (*TSrcItem)(unsafe.Pointer(pOldItem)).Fu2
		if int32(*(*uint32)(unsafe.Pointer(pNewItem + 24 + 4))&0x200>>9) != 0 {
			(*TCteUse)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pNewItem + 56)))).FnUse = (*TCteUse)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pNewItem + 56)))).FnUse + 1
		}
		v3 = (*TSrcItem)(unsafe.Pointer(pOldItem)).FpSTab
		(*TSrcItem)(unsafe.Pointer(pNewItem)).FpSTab = v3
		pTab = v3
		if pTab != 0 {
			(*TTable)(unsafe.Pointer(pTab)).FnTabRef = (*TTable)(unsafe.Pointer(pTab)).FnTabRef + 1
		}
		if int32(*(*uint32)(unsafe.Pointer(pOldItem + 24 + 4))&0x800>>11) != 0 {
			*(*uintptr)(unsafe.Pointer(pNewItem + 64)) = _sqlite3IdListDup(tls, db, *(*uintptr)(unsafe.Pointer(pOldItem + 64)))
		} else {
			*(*uintptr)(unsafe.Pointer(pNewItem + 64)) = _sqlite3ExprDup(tls, db, *(*uintptr)(unsafe.Pointer(pOldItem + 64)), flags)
		}
		(*TSrcItem)(unsafe.Pointer(pNewItem)).FcolUsed = (*TSrcItem)(unsafe.Pointer(pOldItem)).FcolUsed
		goto _2
	_2:
		;
		i = i + 1
	}
	return pNew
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

func _computeMxChoice(tls *libc.TLS, pWInfo uintptr) (r int32) {
	var aFromTabs, pFactTab, pStart, pWLoop uintptr
	var iFromIdx, nDep, nLoop, v5 int32
	var m, mSeen, mSelfJoin TBitmask
	var mxRun TLogEst
	nLoop = int32((*TWhereInfo)(unsafe.Pointer(pWInfo)).FnLevel)
	if nLoop >= 4 && !(int32(uint32(*(*uint8)(unsafe.Pointer(pWInfo + 68))&0x10>>4)) != 0) && (*Tsqlite3)(unsafe.Pointer((*TParse)(unsafe.Pointer((*TWhereInfo)(unsafe.Pointer(pWInfo)).FpParse)).Fdb)).FdbOptFlags&uint32(536870912) == 0 {
		mSelfJoin = uint64(0)
		libc.SetBitFieldPtr8Uint32(pWInfo+68, uint32(1), 4, 0x10)
		aFromTabs = (*TWhereInfo)(unsafe.Pointer(pWInfo)).FpTabList + 8
		pStart = (*TWhereInfo)(unsafe.Pointer(pWInfo)).FpLoops
		iFromIdx = 0
		m = uint64(1)
		for {
			if !(iFromIdx < nLoop) {
				break
			}
			nDep = 0
			mSeen = uint64(0)
			pFactTab = aFromTabs + uintptr(iFromIdx)*80
			if int32((*TSrcItem)(unsafe.Pointer(pFactTab)).Ffg.Fjointype)&int32(34) != 0 {
				if iFromIdx+3 > nLoop {
					break
				}
				for pStart != 0 && int32((*TWhereLoop)(unsafe.Pointer(pStart)).FiTab) <= iFromIdx {
					pStart = (*TWhereLoop)(unsafe.Pointer(pStart)).FpNextLoop
				}
			}
			pWLoop = pStart
			for {
				if !(pWLoop != 0) {
					break
				}
				if int32((*(*TSrcItem)(unsafe.Pointer(aFromTabs + uintptr((*TWhereLoop)(unsafe.Pointer(pWLoop)).FiTab)*80))).Ffg.Fjointype)&int32(34) != 0 {
					break
				}
				if (*TWhereLoop)(unsafe.Pointer(pWLoop)).Fprereq&m != 0 && (*TWhereLoop)(unsafe.Pointer(pWLoop)).FmaskSelf&mSeen == 0 && (*TWhereLoop)(unsafe.Pointer(pWLoop)).FmaskSelf&mSelfJoin == 0 {
					if (*(*TSrcItem)(unsafe.Pointer(aFromTabs + uintptr((*TWhereLoop)(unsafe.Pointer(pWLoop)).FiTab)*80))).FpSTab == (*TSrcItem)(unsafe.Pointer(pFactTab)).FpSTab {
						mSelfJoin = mSelfJoin | m
					} else {
						nDep = nDep + 1
						mSeen = mSeen | (*TWhereLoop)(unsafe.Pointer(pWLoop)).FmaskSelf
					}
				}
				goto _2
			_2:
				;
				pWLoop = (*TWhereLoop)(unsafe.Pointer(pWLoop)).FpNextLoop
			}
			if nDep <= 2 {
				goto _1
			}
			libc.SetBitFieldPtr8Uint32(pWInfo+68, uint32(1), 5, 0x20)
			mxRun = int16(-32768)
			pWLoop = pStart
			for {
				if !(pWLoop != 0) {
					break
				}
				if int32((*TWhereLoop)(unsafe.Pointer(pWLoop)).FiTab) < iFromIdx {
					goto _3
				}
				if int32((*TWhereLoop)(unsafe.Pointer(pWLoop)).FiTab) > iFromIdx {
					break
				}
				if int32((*TWhereLoop)(unsafe.Pointer(pWLoop)).FrRun) > int32(mxRun) {
					mxRun = (*TWhereLoop)(unsafe.Pointer(pWLoop)).FrRun
				}
				goto _3
			_3:
				;
				pWLoop = (*TWhereLoop)(unsafe.Pointer(pWLoop)).FpNextLoop
			}
			if int32(mxRun) < 32767 {
				mxRun = mxRun + 1
			}
			pWLoop = pStart
			for {
				if !(pWLoop != 0) {
					break
				}
				if (*TWhereLoop)(unsafe.Pointer(pWLoop)).FmaskSelf&mSeen == 0 {
					goto _4
				}
				if (*TWhereLoop)(unsafe.Pointer(pWLoop)).FnLTerm != 0 {
					goto _4
				}
				if int32((*TWhereLoop)(unsafe.Pointer(pWLoop)).FrRun) < int32(mxRun) {
					(*TWhereLoop)(unsafe.Pointer(pWLoop)).FrRun = mxRun
				}
				goto _4
			_4:
				;
				pWLoop = (*TWhereLoop)(unsafe.Pointer(pWLoop)).FpNextLoop
			}
			goto _1
		_1:
			;
			iFromIdx = iFromIdx + 1
			m = m << 1
		}
	}
	if int32(uint32(*(*uint8)(unsafe.Pointer(pWInfo + 68))&0x20>>5)) != 0 {
		v5 = int32(18)
	} else {
		v5 = int32(12)
	}
	return v5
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

func _sqlite3MultiValues(tls *libc.TLS, pParse uintptr, pLeft uintptr, pRow uintptr) (r uintptr) {
	var dest TSelectDest
	var f, v1 int32
	var p, pRet, pSelect, pSubq, pSubq1, v, v2 uintptr
	if int32(Tbft(*(*uint16)(unsafe.Pointer(pParse + 40))&0x40>>6)) != 0 || (*Tsqlite3)(unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb)).Finit1.Fbusy != 0 || _sqlite3ExprListIsConstant(tls, pParse, pRow, int32(1)) == 0 || (*TSrcList)(unsafe.Pointer((*TSelect)(unsafe.Pointer(pLeft)).FpSrc)).FnSrc == 0 && _exprListIsNoAffinity(tls, pParse, (*TSelect)(unsafe.Pointer(pLeft)).FpEList) == 0 || int32((*TParse)(unsafe.Pointer(pParse)).FeParseMode) != PARSE_MODE_NORMAL {
		pSelect = uintptr(0)
		f = int32(1536)
		if (*TSrcList)(unsafe.Pointer((*TSelect)(unsafe.Pointer(pLeft)).FpSrc)).FnSrc != 0 {
			_sqlite3MultiValuesEnd(tls, pParse, pLeft)
			f = int32(SF_Values)
		} else {
			if (*TSelect)(unsafe.Pointer(pLeft)).FpPrior != 0 {
				f = int32(uint32(f) & (*TSelect)(unsafe.Pointer(pLeft)).FselFlags)
			}
		}
		pSelect = _sqlite3SelectNew(tls, pParse, pRow, uintptr(0), uintptr(0), uintptr(0), uintptr(0), uintptr(0), uint32(f), uintptr(0))
		*(*Tu32)(unsafe.Pointer(pLeft + 4)) &= uint32(4294966271)
		if pSelect != 0 {
			(*TSelect)(unsafe.Pointer(pSelect)).Fop = uint8(TK_ALL)
			(*TSelect)(unsafe.Pointer(pSelect)).FpPrior = pLeft
			pLeft = pSelect
		}
	} else {
		p = uintptr(0)
		if (*TSrcList)(unsafe.Pointer((*TSelect)(unsafe.Pointer(pLeft)).FpSrc)).FnSrc == 0 {
			v = _sqlite3GetVdbe(tls, pParse)
			pRet = _sqlite3SelectNew(tls, pParse, uintptr(0), uintptr(0), uintptr(0), uintptr(0), uintptr(0), uintptr(0), uint32(0), uintptr(0))
			if (*Tsqlite3)(unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb)).FmDbFlags&16 == 0 {
				_sqlite3ReadSchema(tls, pParse)
			}
			if pRet != 0 {
				(*TSrcList)(unsafe.Pointer((*TSelect)(unsafe.Pointer(pRet)).FpSrc)).FnSrc = int32(1)
				(*TSelect)(unsafe.Pointer(pRet)).FpPrior = (*TSelect)(unsafe.Pointer(pLeft)).FpPrior
				(*TSelect)(unsafe.Pointer(pRet)).Fop = (*TSelect)(unsafe.Pointer(pLeft)).Fop
				if (*TSelect)(unsafe.Pointer(pRet)).FpPrior != 0 {
					*(*Tu32)(unsafe.Pointer(pRet + 4)) |= uint32(SF_Values)
				}
				(*TSelect)(unsafe.Pointer(pLeft)).FpPrior = uintptr(0)
				(*TSelect)(unsafe.Pointer(pLeft)).Fop = uint8(TK_SELECT)
				p = (*TSelect)(unsafe.Pointer(pRet)).FpSrc + 8
				libc.SetBitFieldPtr32Uint32(p+24+4, uint32(1), 6, 0x40)
				(*TSrcItem)(unsafe.Pointer(p)).FiCursor = -int32(1)
				*(*Tu32)(unsafe.Pointer(&(*TSrcItem)(unsafe.Pointer(p)).Fu1)) = uint32(2)
				if _sqlite3SrcItemAttachSubquery(tls, pParse, p, pLeft, 0) != 0 {
					pSubq = *(*uintptr)(unsafe.Pointer(p + 72))
					(*TSubquery)(unsafe.Pointer(pSubq)).FaddrFillSub = _sqlite3VdbeCurrentAddr(tls, v) + 1
					v2 = pParse + 60
					*(*int32)(unsafe.Pointer(v2)) = *(*int32)(unsafe.Pointer(v2)) + 1
					v1 = *(*int32)(unsafe.Pointer(v2))
					(*TSubquery)(unsafe.Pointer(pSubq)).FregReturn = v1
					_sqlite3VdbeAddOp3(tls, v, int32(OP_InitCoroutine), (*TSubquery)(unsafe.Pointer(pSubq)).FregReturn, 0, (*TSubquery)(unsafe.Pointer(pSubq)).FaddrFillSub)
					_sqlite3SelectDestInit(tls, unsafe.Pointer(&dest), int32(SRT_Coroutine), (*TSubquery)(unsafe.Pointer(pSubq)).FregReturn)
					dest.FiSdst = (*TParse)(unsafe.Pointer(pParse)).FnMem + 3
					dest.FnSdst = (*TExprList)(unsafe.Pointer((*TSelect)(unsafe.Pointer(pLeft)).FpEList)).FnExpr
					*(*int32)(unsafe.Pointer(pParse + 60)) += int32(2) + dest.FnSdst
					*(*Tu32)(unsafe.Pointer(pLeft + 4)) |= uint32(SF_MultiValue)
					_sqlite3Select(tls, pParse, pLeft, unsafe.Pointer(&dest))
					(*TSubquery)(unsafe.Pointer(pSubq)).FregResult = dest.FiSdst
				}
				pLeft = pRet
			}
		} else {
			p = (*TSelect)(unsafe.Pointer(pLeft)).FpSrc + 8
			*(*Tu32)(unsafe.Pointer(&(*TSrcItem)(unsafe.Pointer(p)).Fu1)) = *(*Tu32)(unsafe.Pointer(&(*TSrcItem)(unsafe.Pointer(p)).Fu1)) + 1
		}
		if (*TParse)(unsafe.Pointer(pParse)).FnErr == 0 {
			pSubq1 = *(*uintptr)(unsafe.Pointer(p + 72))
			if (*TExprList)(unsafe.Pointer((*TSelect)(unsafe.Pointer((*TSubquery)(unsafe.Pointer(pSubq1)).FpSelect)).FpEList)).FnExpr != (*TExprList)(unsafe.Pointer(pRow)).FnExpr {
				_sqlite3SelectWrongNumTermsError(tls, pParse, (*TSubquery)(unsafe.Pointer(pSubq1)).FpSelect)
			} else {
				_sqlite3ExprCodeExprList(tls, pParse, pRow, (*TSubquery)(unsafe.Pointer(pSubq1)).FregResult, 0, uint8(0))
				_sqlite3VdbeAddOp1(tls, (*TParse)(unsafe.Pointer(pParse)).FpVdbe, int32(OP_Yield), (*TSubquery)(unsafe.Pointer(pSubq1)).FregReturn)
			}
		}
		_sqlite3ExprListDelete(tls, unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb), pRow)
	}
	return pLeft
}

func _sqlite3OpenTableAndIndices(tls *libc.TLS, pParse uintptr, pTab uintptr, op int32, p5 Tu8, iBase int32, aToOpen uintptr, piDataCur unsafe.Pointer, piIdxCur unsafe.Pointer) (r int32) {
	var i, iDataCur, iDb, iIdxCur, v1 int32
	var pIdx, v uintptr
	if int32((*TTable)(unsafe.Pointer(pTab)).FeTabType) == 1 {
		v1 = int32(-999)
		*(*int32)(piIdxCur) = v1
		*(*int32)(piDataCur) = v1
		return 0
	}
	iDb = _sqlite3SchemaToIndex(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb, (*TTable)(unsafe.Pointer(pTab)).FpSchema)
	v = (*TParse)(unsafe.Pointer(pParse)).FpVdbe
	if iBase < 0 {
		iBase = (*TParse)(unsafe.Pointer(pParse)).FnTab
	}
	v1 = iBase
	iBase = iBase + 1
	iDataCur = v1
	*(*int32)(piDataCur) = iDataCur
	if (*TTable)(unsafe.Pointer(pTab)).FtabFlags&128 == 0 && (aToOpen == 0 || *(*Tu8)(unsafe.Pointer(aToOpen)) != 0) {
		_sqlite3OpenTable(tls, pParse, iDataCur, iDb, pTab, op)
	} else {
		if int32((*Tsqlite3)(unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb)).FnoSharedCache) == 0 {
			_sqlite3TableLock(tls, pParse, iDb, (*TTable)(unsafe.Pointer(pTab)).Ftnum, libc.BoolUint8(op == 114), (*TTable)(unsafe.Pointer(pTab)).FzName)
		}
	}
	*(*int32)(piIdxCur) = iBase
	i = 0
	pIdx = (*TTable)(unsafe.Pointer(pTab)).FpIndex
	for {
		if !(pIdx != 0) {
			break
		}
		v1 = iBase
		iBase = iBase + 1
		iIdxCur = v1
		if int32(uint32(*(*uint16)(unsafe.Pointer(pIdx + 100))&0x3>>0)) == 2 && !((*TTable)(unsafe.Pointer(pTab)).FtabFlags&uint32(128) == uint32(0)) {
			*(*int32)(piDataCur) = iIdxCur
			p5 = uint8(0)
		}
		if aToOpen == 0 || *(*Tu8)(unsafe.Pointer(aToOpen + uintptr(i+1))) != 0 {
			_sqlite3VdbeAddOp3(tls, v, op, iIdxCur, int32((*TIndex)(unsafe.Pointer(pIdx)).Ftnum), iDb)
			_sqlite3VdbeSetP4KeyInfo(tls, pParse, pIdx)
			_sqlite3VdbeChangeP5(tls, v, uint16(p5))
		}
		goto _3
	_3:
		;
		pIdx = (*TIndex)(unsafe.Pointer(pIdx)).FpNext
		i = i + 1
	}
	if iBase > (*TParse)(unsafe.Pointer(pParse)).FnTab {
		(*TParse)(unsafe.Pointer(pParse)).FnTab = iBase
	}
	return i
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

func _pushOntoSorter(tls *libc.TLS, pParse uintptr, pSort unsafe.Pointer, pSelect uintptr, regData int32, regOrigData int32, nData int32, nPrefixReg int32) {
	var addrFirst, addrJmp, bSeq, iCsr, iLimit, iSkip, nBase, nExpr, nKey, nOBSat, op, regBase, regPrevKey, regRecord, v1 int32
	var pKI, pOp, v, v4 uintptr
	v = (*TParse)(unsafe.Pointer(pParse)).FpVdbe
	bSeq = libc.BoolInt32(int32(*(*Tu8)(unsafe.Add(pSort, 36)))&1 == 0)
	nExpr = (*TExprList)(unsafe.Pointer(*(*uintptr)(pSort))).FnExpr
	nBase = nExpr + bSeq + nData
	regRecord = 0
	nOBSat = *(*int32)(unsafe.Add(pSort, 8))
	iSkip = 0
	if nPrefixReg != 0 {
		regBase = regData - nPrefixReg
	} else {
		regBase = (*TParse)(unsafe.Pointer(pParse)).FnMem + 1
		*(*int32)(unsafe.Pointer(pParse + 60)) += nBase
	}
	if (*TSelect)(unsafe.Pointer(pSelect)).FiOffset != 0 {
		v1 = (*TSelect)(unsafe.Pointer(pSelect)).FiOffset + 1
	} else {
		v1 = (*TSelect)(unsafe.Pointer(pSelect)).FiLimit
	}
	iLimit = v1
	*(*int32)(unsafe.Add(pSort, 28)) = _sqlite3VdbeMakeLabel(tls, unsafe.Pointer(pParse))
	if regOrigData != 0 {
		v1 = int32(SQLITE_ECEL_REF)
	} else {
		v1 = 0
	}
	_sqlite3ExprCodeExprList(tls, pParse, *(*uintptr)(pSort), regBase, regOrigData, uint8(int32(SQLITE_ECEL_DUP)|v1))
	if bSeq != 0 {
		_sqlite3VdbeAddOp2(tls, v, int32(OP_Sequence), *(*int32)(unsafe.Add(pSort, 12)), regBase+nExpr)
	}
	if nPrefixReg == 0 && nData > 0 {
		_sqlite3ExprCodeMove(tls, pParse, regData, regBase+nExpr+bSeq, nData)
	}
	if nOBSat > 0 {
		regRecord = _makeSorterRecord(tls, pParse, pSort, pSelect, regBase, nBase)
		regPrevKey = (*TParse)(unsafe.Pointer(pParse)).FnMem + 1
		*(*int32)(unsafe.Pointer(pParse + 60)) += *(*int32)(unsafe.Add(pSort, 8))
		nKey = nExpr - *(*int32)(unsafe.Add(pSort, 8)) + bSeq
		if bSeq != 0 {
			addrFirst = _sqlite3VdbeAddOp1(tls, v, int32(OP_IfNot), regBase+nExpr)
		} else {
			addrFirst = _sqlite3VdbeAddOp1(tls, v, int32(OP_SequenceTest), *(*int32)(unsafe.Add(pSort, 12)))
		}
		_sqlite3VdbeAddOp3(tls, v, int32(OP_Compare), regPrevKey, regBase, *(*int32)(unsafe.Add(pSort, 8)))
		pOp = _sqlite3VdbeGetOp(tls, v, *(*int32)(unsafe.Add(pSort, 24)))
		if (*Tsqlite3)(unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb)).FmallocFailed != 0 {
			return
		}
		(*TVdbeOp)(unsafe.Pointer(pOp)).Fp2 = nKey + nData
		pKI = *(*uintptr)(unsafe.Pointer(pOp + 16))
		libc.Xmemset(tls, (*TKeyInfo)(unsafe.Pointer(pKI)).FaSortFlags, 0, uint64((*TKeyInfo)(unsafe.Pointer(pKI)).FnKeyField))
		_sqlite3VdbeChangeP4(tls, v, -int32(1), pKI, -int32(9))
		*(*uintptr)(unsafe.Pointer(pOp + 16)) = _sqlite3KeyInfoFromExprList(tls, pParse, *(*uintptr)(pSort), nOBSat, int32((*TKeyInfo)(unsafe.Pointer(pKI)).FnAllField)-int32((*TKeyInfo)(unsafe.Pointer(pKI)).FnKeyField)-1)
		pOp = uintptr(0)
		addrJmp = _sqlite3VdbeCurrentAddr(tls, v)
		_sqlite3VdbeAddOp3(tls, v, int32(OP_Jump), addrJmp+1, 0, addrJmp+1)
		*(*int32)(unsafe.Add(pSort, 20)) = _sqlite3VdbeMakeLabel(tls, unsafe.Pointer(pParse))
		v4 = pParse + 60
		*(*int32)(unsafe.Pointer(v4)) = *(*int32)(unsafe.Pointer(v4)) + 1
		v1 = *(*int32)(unsafe.Pointer(v4))
		*(*int32)(unsafe.Add(pSort, 16)) = v1
		_sqlite3VdbeAddOp2(tls, v, int32(OP_Gosub), *(*int32)(unsafe.Add(pSort, 16)), *(*int32)(unsafe.Add(pSort, 20)))
		_sqlite3VdbeAddOp1(tls, v, int32(OP_ResetSorter), *(*int32)(unsafe.Add(pSort, 12)))
		if iLimit != 0 {
			_sqlite3VdbeAddOp2(tls, v, int32(OP_IfNot), iLimit, *(*int32)(unsafe.Add(pSort, 28)))
		}
		_sqlite3VdbeJumpHere(tls, v, addrFirst)
		_sqlite3ExprCodeMove(tls, pParse, regBase, regPrevKey, *(*int32)(unsafe.Add(pSort, 8)))
		_sqlite3VdbeJumpHere(tls, v, addrJmp)
	}
	if iLimit != 0 {
		iCsr = *(*int32)(unsafe.Add(pSort, 12))
		_sqlite3VdbeAddOp2(tls, v, int32(OP_IfNotZero), iLimit, _sqlite3VdbeCurrentAddr(tls, v)+4)
		_sqlite3VdbeAddOp2(tls, v, int32(OP_Last), iCsr, 0)
		iSkip = _sqlite3VdbeAddOp4Int(tls, v, int32(OP_IdxLE), iCsr, 0, regBase+nOBSat, nExpr-nOBSat)
		_sqlite3VdbeAddOp1(tls, v, int32(OP_Delete), iCsr)
	}
	if regRecord == 0 {
		regRecord = _makeSorterRecord(tls, pParse, pSort, pSelect, regBase, nBase)
	}
	if int32(*(*Tu8)(unsafe.Add(pSort, 36)))&1 != 0 {
		op = int32(OP_SorterInsert)
	} else {
		op = int32(OP_IdxInsert)
	}
	_sqlite3VdbeAddOp4Int(tls, v, op, *(*int32)(unsafe.Add(pSort, 12)), regRecord, regBase+nOBSat, nBase-nOBSat)
	if iSkip != 0 {
		if *(*int32)(unsafe.Add(pSort, 32)) != 0 {
			v1 = *(*int32)(unsafe.Add(pSort, 32))
		} else {
			v1 = _sqlite3VdbeCurrentAddr(tls, v)
		}
		_sqlite3VdbeChangeP2(tls, v, iSkip, v1)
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
			libc.Xmemmove(tls, pWInfo+856+uintptr(i)*112, pWInfo+856+uintptr(i+1)*112, uint64(nByte))
		}
		(*TWhereInfo)(unsafe.Pointer(pWInfo)).FnLevel = (*TWhereInfo)(unsafe.Pointer(pWInfo)).FnLevel - 1
		goto _1
	_1:
		;
		i = i - 1
	}
	return notReady
}

func _computeLimitRegisters(tls *libc.TLS, pParse uintptr, p uintptr, iBreak int32) {
	var iLimit, iOffset, n, v1, v2 int32
	var pLimit, v, v3 uintptr
	v = uintptr(0)
	iLimit = 0
	pLimit = (*TSelect)(unsafe.Pointer(p)).FpLimit
	if (*TSelect)(unsafe.Pointer(p)).FiLimit != 0 {
		return
	}
	if pLimit != 0 {
		v3 = pParse + 60
		*(*int32)(unsafe.Pointer(v3)) = *(*int32)(unsafe.Pointer(v3)) + 1
		v2 = *(*int32)(unsafe.Pointer(v3))
		v1 = v2
		iLimit = v1
		(*TSelect)(unsafe.Pointer(p)).FiLimit = v1
		v = _sqlite3GetVdbe(tls, pParse)
		if _sqlite3ExprIsInteger(tls, (*TExpr)(unsafe.Pointer(pLimit)).FpLeft, unsafe.Pointer(&n), pParse, 0) != 0 {
			_sqlite3VdbeAddOp2(tls, v, int32(OP_Integer), n, iLimit)
			if n == 0 {
				_sqlite3VdbeGoto(tls, v, iBreak)
			} else {
				if n >= 0 && int32((*TSelect)(unsafe.Pointer(p)).FnSelectRow) > int32(_sqlite3LogEst(tls, uint64(n))) {
					(*TSelect)(unsafe.Pointer(p)).FnSelectRow = _sqlite3LogEst(tls, uint64(n))
					*(*Tu32)(unsafe.Pointer(p + 4)) |= uint32(SF_FixedLimit)
				}
			}
		} else {
			_sqlite3ExprCode(tls, pParse, (*TExpr)(unsafe.Pointer(pLimit)).FpLeft, iLimit)
			_sqlite3VdbeAddOp1(tls, v, int32(OP_MustBeInt), iLimit)
			_sqlite3MayAbort(tls, pParse)
			_sqlite3VdbeAddOp2(tls, v, int32(OP_IfNot), iLimit, iBreak)
		}
		if (*TExpr)(unsafe.Pointer(pLimit)).FpRight != 0 {
			v3 = pParse + 60
			*(*int32)(unsafe.Pointer(v3)) = *(*int32)(unsafe.Pointer(v3)) + 1
			v2 = *(*int32)(unsafe.Pointer(v3))
			v1 = v2
			iOffset = v1
			(*TSelect)(unsafe.Pointer(p)).FiOffset = v1
			(*TParse)(unsafe.Pointer(pParse)).FnMem = (*TParse)(unsafe.Pointer(pParse)).FnMem + 1
			_sqlite3ExprCode(tls, pParse, (*TExpr)(unsafe.Pointer(pLimit)).FpRight, iOffset)
			_sqlite3VdbeAddOp1(tls, v, int32(OP_MustBeInt), iOffset)
			_sqlite3MayAbort(tls, pParse)
			_sqlite3VdbeAddOp3(tls, v, int32(OP_OffsetLimit), iLimit, iOffset+1, iOffset)
		}
	}
}

func _exprListAppendList(tls *libc.TLS, pParse uintptr, pList uintptr, pAppend uintptr, bIntToNull int32) (r uintptr) {
	var db, pDup, pSub uintptr
	var i, iDummy, nInit, v1 int32
	if pAppend != 0 {
		if pList != 0 {
			v1 = (*TExprList)(unsafe.Pointer(pList)).FnExpr
		} else {
			v1 = 0
		}
		nInit = v1
		i = 0
		for {
			if !(i < (*TExprList)(unsafe.Pointer(pAppend)).FnExpr) {
				break
			}
			db = (*TParse)(unsafe.Pointer(pParse)).Fdb
			pDup = _sqlite3ExprDup(tls, db, (*(*TExprList_item)(unsafe.Pointer(pAppend + 8 + uintptr(i)*32))).FpExpr, 0)
			if (*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed != 0 {
				_sqlite3ExprDelete(tls, unsafe.Pointer(db), pDup)
				break
			}
			if bIntToNull != 0 {
				pSub = _sqlite3ExprSkipCollateAndLikely(tls, pDup)
				if _sqlite3ExprIsInteger(tls, pSub, unsafe.Pointer(&iDummy), uintptr(0), 0) != 0 {
					(*TExpr)(unsafe.Pointer(pSub)).Fop = uint8(TK_NULL)
					*(*Tu32)(unsafe.Pointer(pSub + 4)) &= uint32(3489658879)
					*(*uintptr)(unsafe.Pointer(pSub + 8)) = uintptr(0)
				}
			}
			pList = _sqlite3ExprListAppend(tls, pParse, pList, pDup)
			if pList != 0 {
				(*(*TExprList_item)(unsafe.Pointer(pList + 8 + uintptr(nInit+i)*32))).Ffg.FsortFlags = (*(*TExprList_item)(unsafe.Pointer(pAppend + 8 + uintptr(i)*32))).Ffg.FsortFlags
			}
			goto _2
		_2:
			;
			i = i + 1
		}
	}
	return pList
}

func _fts5ExprNearInitAll(tls *libc.TLS, pExpr uintptr, pNode uintptr) (r int32) {
	var bHit, i, j, rc, v4, v5 int32
	var p, pNear, pPhrase, pTerm uintptr
	pNear = (*TFts5ExprNode)(unsafe.Pointer(pNode)).FpNear
	i = 0
	for {
		if !(i < (*TFts5ExprNearset)(unsafe.Pointer(pNear)).FnPhrase) {
			break
		}
		pPhrase = *(*uintptr)(unsafe.Pointer(pNear + 24 + uintptr(i)*8))
		if (*TFts5ExprPhrase)(unsafe.Pointer(pPhrase)).FnTerm == 0 {
			(*TFts5ExprNode)(unsafe.Pointer(pNode)).FbEof = int32(1)
			return SQLITE_OK
		} else {
			j = 0
			for {
				if !(j < (*TFts5ExprPhrase)(unsafe.Pointer(pPhrase)).FnTerm) {
					break
				}
				pTerm = pPhrase + 32 + uintptr(j)*40
				bHit = 0
				p = pTerm
				for {
					if !(p != 0) {
						break
					}
					if (*TFts5ExprTerm)(unsafe.Pointer(p)).FpIter != 0 {
						_sqlite3Fts5IterClose(tls, (*TFts5ExprTerm)(unsafe.Pointer(p)).FpIter)
						(*TFts5ExprTerm)(unsafe.Pointer(p)).FpIter = uintptr(0)
					}
					if (*TFts5ExprTerm)(unsafe.Pointer(pTerm)).FbPrefix != 0 {
						v4 = int32(FTS5INDEX_QUERY_PREFIX)
					} else {
						v4 = 0
					}
					if (*TFts5Expr)(unsafe.Pointer(pExpr)).FbDesc != 0 {
						v5 = int32(FTS5INDEX_QUERY_DESC)
					} else {
						v5 = 0
					}
					rc = _sqlite3Fts5IndexQuery(tls, (*TFts5Expr)(unsafe.Pointer(pExpr)).FpIndex, (*TFts5ExprTerm)(unsafe.Pointer(p)).FpTerm, (*TFts5ExprTerm)(unsafe.Pointer(p)).FnQueryTerm, v4|v5, (*TFts5ExprNearset)(unsafe.Pointer(pNear)).FpColset, p+24)
					if rc != SQLITE_OK {
						return rc
					}
					if 0 == int32((*TFts5IndexIter)(unsafe.Pointer((*TFts5ExprTerm)(unsafe.Pointer(p)).FpIter)).FbEof) {
						bHit = int32(1)
					}
					goto _3
				_3:
					;
					p = (*TFts5ExprTerm)(unsafe.Pointer(p)).FpSynonym
				}
				if bHit == 0 {
					(*TFts5ExprNode)(unsafe.Pointer(pNode)).FbEof = int32(1)
					return SQLITE_OK
				}
				goto _2
			_2:
				;
				j = j + 1
			}
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	(*TFts5ExprNode)(unsafe.Pointer(pNode)).FbEof = 0
	return SQLITE_OK
}

func _fts5ExprNodeNext_STRING(tls *libc.TLS, pExpr uintptr, pNode uintptr, bFromValid int32, iFrom Ti64) (r int32) {
	var bEof, rc int32
	var iRowid, ii Ti64
	var p, pIter, pTerm uintptr
	pTerm = *(*uintptr)(unsafe.Pointer((*TFts5ExprNode)(unsafe.Pointer(pNode)).FpNear + 24)) + 32
	rc = SQLITE_OK
	(*TFts5ExprNode)(unsafe.Pointer(pNode)).FbNomatch = 0
	if (*TFts5ExprTerm)(unsafe.Pointer(pTerm)).FpSynonym != 0 {
		bEof = int32(1)
		iRowid = _fts5ExprSynonymRowid(tls, pTerm, (*TFts5Expr)(unsafe.Pointer(pExpr)).FbDesc, nil)
		p = pTerm
		for {
			if !(p != 0) {
				break
			}
			if int32((*TFts5IndexIter)(unsafe.Pointer((*TFts5ExprTerm)(unsafe.Pointer(p)).FpIter)).FbEof) == 0 {
				ii = (*TFts5IndexIter)(unsafe.Pointer((*TFts5ExprTerm)(unsafe.Pointer(p)).FpIter)).FiRowid
				if ii == iRowid || bFromValid != 0 && ii != iFrom && libc.BoolInt32(ii > iFrom) == (*TFts5Expr)(unsafe.Pointer(pExpr)).FbDesc {
					if bFromValid != 0 {
						rc = _sqlite3Fts5IterNextFrom(tls, (*TFts5ExprTerm)(unsafe.Pointer(p)).FpIter, iFrom)
					} else {
						rc = _sqlite3Fts5IterNext(tls, (*TFts5ExprTerm)(unsafe.Pointer(p)).FpIter)
					}
					if rc != SQLITE_OK {
						break
					}
					if int32((*TFts5IndexIter)(unsafe.Pointer((*TFts5ExprTerm)(unsafe.Pointer(p)).FpIter)).FbEof) == 0 {
						bEof = 0
					}
				} else {
					bEof = 0
				}
			}
			goto _1
		_1:
			;
			p = (*TFts5ExprTerm)(unsafe.Pointer(p)).FpSynonym
		}
		(*TFts5ExprNode)(unsafe.Pointer(pNode)).FbEof = libc.BoolInt32(rc != 0 || bEof != 0)
	} else {
		pIter = (*TFts5ExprTerm)(unsafe.Pointer(pTerm)).FpIter
		if bFromValid != 0 {
			rc = _sqlite3Fts5IterNextFrom(tls, pIter, iFrom)
		} else {
			rc = _sqlite3Fts5IterNext(tls, pIter)
		}
		(*TFts5ExprNode)(unsafe.Pointer(pNode)).FbEof = libc.BoolInt32(rc != 0 || (*TFts5IndexIter)(unsafe.Pointer(pIter)).FbEof != 0)
	}
	if (*TFts5ExprNode)(unsafe.Pointer(pNode)).FbEof == 0 {
		rc = _fts5ExprNodeTest_STRING(tls, pExpr, pNode)
	}
	return rc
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

func _setupLookaside(tls *libc.TLS, db uintptr, pBuf uintptr, sz int32, cnt int32) (r int32) {
	var i, nBig, nSm, v1 int32
	var p, pStart uintptr
	var szAlloc Tsqlite3_int64
	if _sqlite3LookasideUsed(tls, db, nil) > 0 {
		return int32(SQLITE_BUSY)
	}
	if (*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FbMalloced != 0 {
		Xsqlite3_free(tls, (*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FpStart)
	}
	sz = sz & int32(-8)
	if sz <= int32(8) {
		sz = 0
	}
	if sz > 65528 {
		sz = int32(65528)
	}
	if cnt < 1 {
		cnt = 0
	}
	if sz > 0 && cnt > int32(0x7fff0000)/sz {
		cnt = int32(0x7fff0000) / sz
	}
	szAlloc = int64(sz) * int64(cnt)
	if szAlloc == 0 {
		sz = 0
		pStart = uintptr(0)
	} else {
		if pBuf == 0 {
			_sqlite3BeginBenignMalloc(tls)
			pStart = _sqlite3Malloc(tls, uint64(szAlloc))
			_sqlite3EndBenignMalloc(tls)
			if pStart != 0 {
				szAlloc = int64(_sqlite3MallocSize(tls, pStart))
			}
		} else {
			pStart = pBuf
		}
	}
	if sz >= int32(384) {
		nBig = int32(szAlloc / int64(int32(384)+sz))
		nSm = int32((szAlloc - int64(sz)*int64(nBig)) / 128)
	} else {
		if sz >= int32(256) {
			nBig = int32(szAlloc / int64(int32(128)+sz))
			nSm = int32((szAlloc - int64(sz)*int64(nBig)) / 128)
		} else {
			if sz > 0 {
				nBig = int32(szAlloc / int64(sz))
				nSm = 0
			} else {
				v1 = int32(0)
				nSm = v1
				nBig = v1
			}
		}
	}
	(*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FpStart = pStart
	(*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FpInit = uintptr(0)
	(*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FpFree = uintptr(0)
	(*Tsqlite3)(unsafe.Pointer(db)).Flookaside.Fsz = uint16(sz)
	(*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FszTrue = uint16(sz)
	if pStart != 0 {
		p = pStart
		i = 0
		for {
			if !(i < nBig) {
				break
			}
			(*TLookasideSlot)(unsafe.Pointer(p)).FpNext = (*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FpInit
			(*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FpInit = p
			p = p + uintptr(sz)
			goto _2
		_2:
			;
			i = i + 1
		}
		(*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FpSmallInit = uintptr(0)
		(*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FpSmallFree = uintptr(0)
		(*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FpMiddle = p
		i = 0
		for {
			if !(i < nSm) {
				break
			}
			(*TLookasideSlot)(unsafe.Pointer(p)).FpNext = (*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FpSmallInit
			(*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FpSmallInit = p
			p = p + 128
			goto _3
		_3:
			;
			i = i + 1
		}
		(*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FpEnd = p
		(*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FbDisable = uint32(0)
		if pBuf == 0 {
			v1 = int32(1)
		} else {
			v1 = 0
		}
		(*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FbMalloced = uint8(v1)
		(*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FnSlot = uint32(nBig + nSm)
	} else {
		(*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FpStart = uintptr(0)
		(*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FpSmallInit = uintptr(0)
		(*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FpSmallFree = uintptr(0)
		(*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FpMiddle = uintptr(0)
		(*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FpEnd = uintptr(0)
		(*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FbDisable = uint32(1)
		(*Tsqlite3)(unsafe.Pointer(db)).Flookaside.Fsz = uint16(0)
		(*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FbMalloced = uint8(0)
		(*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FnSlot = uint32(0)
	}
	(*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FpTrueEnd = (*Tsqlite3)(unsafe.Pointer(db)).Flookaside.FpEnd
	return SQLITE_OK
}

func _sqlite3ChangeCookie(tls *libc.TLS, pParse uintptr, iDb int32) {
	var db, v uintptr
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	v = (*TParse)(unsafe.Pointer(pParse)).FpVdbe
	_sqlite3VdbeAddOp3(tls, v, int32(OP_SetCookie), iDb, int32(BTREE_SCHEMA_VERSION), int32(uint32(1)+uint32((*TSchema)(unsafe.Pointer((*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb)*32))).FpSchema)).Fschema_cookie)))
}

func _sqlite3ExprIsInteger(tls *libc.TLS, p uintptr, pValue unsafe.Pointer, pParse uintptr, bRSI int32) (r int32) {
	var iSign, rc int32
	var pVal uintptr
	var vv, v1 Ti64
	var v2 bool
	iSign = int32(1)
	for int32(1) != 0 {
		if p == 0 {
			return 0
		}
		if (*TExpr)(unsafe.Pointer(p)).Fflags&2048 != 0 {
			*(*int32)(pValue) = *(*int32)(unsafe.Pointer(&(*TExpr)(unsafe.Pointer(p)).Fu)) * iSign
			return int32(1)
		}
		if int32((*TExpr)(unsafe.Pointer(p)).Fop) == 173 {
			p = (*TExpr)(unsafe.Pointer(p)).FpLeft
			pParse = uintptr(0)
			continue
		}
		if int32((*TExpr)(unsafe.Pointer(p)).Fop) == 174 {
			iSign = -iSign
			p = (*TExpr)(unsafe.Pointer(p)).FpLeft
			pParse = uintptr(0)
			continue
		}
		if int32((*TExpr)(unsafe.Pointer(p)).Fop) == 157 && pParse != 0 {
			rc = 0
			if (*TParse)(unsafe.Pointer(pParse)).FpVdbe == 0 {
				break
			}
			if (*Tsqlite3)(unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb)).Fflags&8388608 != 0 {
				break
			}
			pVal = _sqlite3VdbeGetBoundValue(tls, (*TParse)(unsafe.Pointer(pParse)).FpReprepare, int32((*TExpr)(unsafe.Pointer(p)).FiColumn), uint8(SQLITE_AFF_BLOB))
			if pVal != 0 {
				if v2 = Xsqlite3_value_type(tls, pVal) == 1; v2 {
					v1 = Xsqlite3_value_int64(tls, pVal)
					vv = v1
				}
				if v2 && v1 >= 0 && vv <= 2147483647 {
					*(*int32)(pValue) = int32(vv)
					rc = int32(1)
				}
				_sqlite3ValueFree(tls, pVal)
			}
			_sqlite3VdbeReprepareOnBind(tls, (*TParse)(unsafe.Pointer(pParse)).FpVdbe, int32((*TExpr)(unsafe.Pointer(p)).FiColumn), bRSI)
			return rc
		}
		break
	}
	return 0
}

func _sqlite3Fts5TermsetFree(tls *libc.TLS, p uintptr) {
	var i Tu32
	var pDel, pEntry uintptr
	if p != 0 {
		i = uint32(0)
		for {
			if !(i < uint32(int32(uint64(4096)/uint64(8)))) {
				break
			}
			pEntry = *(*uintptr)(unsafe.Pointer(p + uintptr(i)*8))
			for pEntry != 0 {
				pDel = pEntry
				pEntry = (*TFts5TermsetEntry)(unsafe.Pointer(pEntry)).FpNext
				Xsqlite3_free(tls, pDel)
			}
			goto _1
		_1:
			;
			i = i + 1
		}
		Xsqlite3_free(tls, p)
	}
}

func _sqlite3SelectDestInit(tls *libc.TLS, pDest unsafe.Pointer, eDest int32, iParm int32) {
	*(*Tu8)(pDest) = uint8(eDest)
	*(*int32)(unsafe.Add(pDest, 4)) = iParm
	*(*int32)(unsafe.Add(pDest, 8)) = 0
	*(*uintptr)(unsafe.Add(pDest, 24)) = uintptr(0)
	*(*int32)(unsafe.Add(pDest, 12)) = 0
	*(*int32)(unsafe.Add(pDest, 16)) = 0
}

func _sqlite3WhereAddLimit(tls *libc.TLS, pWC uintptr, p uintptr) {
	var iCsr, ii int32
	var pExpr, pOrderBy, pParent uintptr
	if (*TSelect)(unsafe.Pointer(p)).FpGroupBy == 0 && (*TSelect)(unsafe.Pointer(p)).FselFlags&uint32(9) == 0 && ((*TSrcList)(unsafe.Pointer((*TSelect)(unsafe.Pointer(p)).FpSrc)).FnSrc == 1 && int32((*TTable)(unsafe.Pointer((*(*TSrcItem)(unsafe.Pointer((*TSelect)(unsafe.Pointer(p)).FpSrc + 8))).FpSTab)).FeTabType) == 1) {
		pOrderBy = (*TSelect)(unsafe.Pointer(p)).FpOrderBy
		iCsr = (*(*TSrcItem)(unsafe.Pointer((*TSelect)(unsafe.Pointer(p)).FpSrc + 8))).FiCursor
		ii = 0
		for {
			if !(ii < (*TWhereClause)(unsafe.Pointer(pWC)).FnTerm) {
				break
			}
			if int32((*(*TWhereTerm)(unsafe.Pointer((*TWhereClause)(unsafe.Pointer(pWC)).Fa + uintptr(ii)*56))).FwtFlags)&4 != 0 {
				goto _1
			}
			if (*(*TWhereTerm)(unsafe.Pointer((*TWhereClause)(unsafe.Pointer(pWC)).Fa + uintptr(ii)*56))).FnChild != 0 {
				goto _1
			}
			if (*(*TWhereTerm)(unsafe.Pointer((*TWhereClause)(unsafe.Pointer(pWC)).Fa + uintptr(ii)*56))).FleftCursor == iCsr && (*(*TWhereTerm)(unsafe.Pointer((*TWhereClause)(unsafe.Pointer(pWC)).Fa + uintptr(ii)*56))).FprereqRight == 0 {
				goto _1
			}
			if (*(*TWhereTerm)(unsafe.Pointer((*TWhereClause)(unsafe.Pointer(pWC)).Fa + uintptr(ii)*56))).FiParent >= 0 {
				pParent = (*TWhereClause)(unsafe.Pointer(pWC)).Fa + uintptr((*(*TWhereTerm)(unsafe.Pointer((*TWhereClause)(unsafe.Pointer(pWC)).Fa + uintptr(ii)*56))).FiParent)*56
				if (*TWhereTerm)(unsafe.Pointer(pParent)).FleftCursor == iCsr && (*TWhereTerm)(unsafe.Pointer(pParent)).FprereqRight == 0 && int32((*TWhereTerm)(unsafe.Pointer(pParent)).FnChild) == 1 {
					goto _1
				}
			}
			return
			goto _1
		_1:
			;
			ii = ii + 1
		}
		if pOrderBy != 0 {
			ii = 0
			for {
				if !(ii < (*TExprList)(unsafe.Pointer(pOrderBy)).FnExpr) {
					break
				}
				pExpr = (*(*TExprList_item)(unsafe.Pointer(pOrderBy + 8 + uintptr(ii)*32))).FpExpr
				if int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) != 168 {
					return
				}
				if (*TExpr)(unsafe.Pointer(pExpr)).FiTable != iCsr {
					return
				}
				if int32((*(*TExprList_item)(unsafe.Pointer(pOrderBy + 8 + uintptr(ii)*32))).Ffg.FsortFlags)&2 != 0 {
					return
				}
				goto _2
			_2:
				;
				ii = ii + 1
			}
		}
		if (*TSelect)(unsafe.Pointer(p)).FiOffset != 0 && (*TSelect)(unsafe.Pointer(p)).FselFlags&256 == 0 {
			_whereAddLimitExpr(tls, pWC, (*TSelect)(unsafe.Pointer(p)).FiOffset, (*TExpr)(unsafe.Pointer((*TSelect)(unsafe.Pointer(p)).FpLimit)).FpRight, iCsr, int32(SQLITE_INDEX_CONSTRAINT_OFFSET))
		}
		if (*TSelect)(unsafe.Pointer(p)).FiOffset == 0 || (*TSelect)(unsafe.Pointer(p)).FselFlags&256 == 0 {
			_whereAddLimitExpr(tls, pWC, (*TSelect)(unsafe.Pointer(p)).FiLimit, (*TExpr)(unsafe.Pointer((*TSelect)(unsafe.Pointer(p)).FpLimit)).FpLeft, iCsr, int32(SQLITE_INDEX_CONSTRAINT_LIMIT))
		}
	}
}

func _unixGetSystemCall(tls *libc.TLS, pNotUsed uintptr, zName uintptr) (r Tsqlite3_syscall_ptr) {
	var i uint32
	_ = pNotUsed
	i = uint32(0)
	for {
		if !(uint64(i) < uint64(696)/uint64(24)) {
			break
		}
		if libc.Xstrcmp(tls, zName, _aSyscall[i].FzName) == 0 {
			return _aSyscall[i].FpCurrent
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	return uintptr(0)
}

func _updateFromSelect(tls *libc.TLS, pParse uintptr, iEph int32, pPk uintptr, pChanges uintptr, pTabList uintptr, pWhere uintptr, pOrderBy uintptr, pLimit uintptr) {
	var db, pGrp, pLimit2, pList, pNew, pOrderBy2, pSelect, pSrc, pTab, pWhere2 uintptr
	var dest TSelectDest
	var eDest, i, v2 int32
	pSelect = uintptr(0)
	pList = uintptr(0)
	pGrp = uintptr(0)
	pLimit2 = uintptr(0)
	pOrderBy2 = uintptr(0)
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	pTab = (*(*TSrcItem)(unsafe.Pointer(pTabList + 8))).FpSTab
	_ = pOrderBy
	_ = pLimit
	pSrc = _sqlite3SrcListDup(tls, db, pTabList, 0)
	pWhere2 = _sqlite3ExprDup(tls, db, pWhere, 0)
	if pSrc != 0 {
		(*(*TSrcItem)(unsafe.Pointer(pSrc + 8))).FiCursor = -int32(1)
		(*TTable)(unsafe.Pointer((*(*TSrcItem)(unsafe.Pointer(pSrc + 8))).FpSTab)).FnTabRef = (*TTable)(unsafe.Pointer((*(*TSrcItem)(unsafe.Pointer(pSrc + 8))).FpSTab)).FnTabRef - 1
		(*(*TSrcItem)(unsafe.Pointer(pSrc + 8))).FpSTab = uintptr(0)
	}
	if pPk != 0 {
		i = 0
		for {
			if !(i < int32((*TIndex)(unsafe.Pointer(pPk)).FnKeyCol)) {
				break
			}
			pNew = _exprRowColumn(tls, pParse, int32(*(*Ti16)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pPk)).FaiColumn + uintptr(i)*2))))
			pList = _sqlite3ExprListAppend(tls, pParse, pList, pNew)
			goto _1
		_1:
			;
			i = i + 1
		}
		if int32((*TTable)(unsafe.Pointer(pTab)).FeTabType) == 1 {
			v2 = int32(SRT_Table)
		} else {
			v2 = int32(SRT_Upfrom)
		}
		eDest = v2
	} else {
		if int32((*TTable)(unsafe.Pointer(pTab)).FeTabType) == 2 {
			i = 0
			for {
				if !(i < int32((*TTable)(unsafe.Pointer(pTab)).FnCol)) {
					break
				}
				pList = _sqlite3ExprListAppend(tls, pParse, pList, _exprRowColumn(tls, pParse, i))
				goto _3
			_3:
				;
				i = i + 1
			}
			eDest = int32(SRT_Table)
		} else {
			if int32((*TTable)(unsafe.Pointer(pTab)).FeTabType) == 1 {
				v2 = int32(SRT_Table)
			} else {
				v2 = int32(SRT_Upfrom)
			}
			eDest = v2
			pList = _sqlite3ExprListAppend(tls, pParse, uintptr(0), _sqlite3PExpr(tls, pParse, int32(TK_ROW), uintptr(0), uintptr(0)))
		}
	}
	if pChanges != 0 {
		i = 0
		for {
			if !(i < (*TExprList)(unsafe.Pointer(pChanges)).FnExpr) {
				break
			}
			pList = _sqlite3ExprListAppend(tls, pParse, pList, _sqlite3ExprDup(tls, db, (*(*TExprList_item)(unsafe.Pointer(pChanges + 8 + uintptr(i)*32))).FpExpr, 0))
			goto _5
		_5:
			;
			i = i + 1
		}
	}
	pSelect = _sqlite3SelectNew(tls, pParse, pList, pSrc, pWhere2, pGrp, uintptr(0), pOrderBy2, uint32(276955136), pLimit2)
	if pSelect != 0 {
		*(*Tu32)(unsafe.Pointer(pSelect + 4)) |= uint32(SF_OrderByReqd)
	}
	_sqlite3SelectDestInit(tls, unsafe.Pointer(&dest), eDest, iEph)
	if pPk != 0 {
		v2 = int32((*TIndex)(unsafe.Pointer(pPk)).FnKeyCol)
	} else {
		v2 = -int32(1)
	}
	dest.FiSDParm2 = v2
	_sqlite3Select(tls, pParse, pSelect, unsafe.Pointer(&dest))
	_sqlite3SelectDelete(tls, unsafe.Pointer(db), pSelect)
}

func _whereAddLimitExpr(tls *libc.TLS, pWC uintptr, iReg int32, pExpr uintptr, iCsr int32, eMatchOp int32) {
	var db, pNew, pParse, pTerm, pVal, pVal1 uintptr
	var iVal, idx int32
	pParse = (*TWhereInfo)(unsafe.Pointer((*TWhereClause)(unsafe.Pointer(pWC)).FpWInfo)).FpParse
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	iVal = 0
	if _sqlite3ExprIsInteger(tls, pExpr, unsafe.Pointer(&iVal), pParse, 0) != 0 && iVal >= 0 {
		pVal = _sqlite3ExprInt32(tls, db, iVal)
		if pVal == 0 {
			return
		}
		pNew = _sqlite3PExpr(tls, pParse, int32(TK_MATCH), uintptr(0), pVal)
	} else {
		pVal1 = _sqlite3ExprAlloc(tls, db, int32(TK_REGISTER), nil, 0)
		if pVal1 == 0 {
			return
		}
		(*TExpr)(unsafe.Pointer(pVal1)).FiTable = iReg
		pNew = _sqlite3PExpr(tls, pParse, int32(TK_MATCH), uintptr(0), pVal1)
	}
	if pNew != 0 {
		idx = _whereClauseInsert(tls, pWC, pNew, uint16(3))
		pTerm = (*TWhereClause)(unsafe.Pointer(pWC)).Fa + uintptr(idx)*56
		(*TWhereTerm)(unsafe.Pointer(pTerm)).FleftCursor = iCsr
		(*TWhereTerm)(unsafe.Pointer(pTerm)).FeOperator = uint16(WO_AUX)
		(*TWhereTerm)(unsafe.Pointer(pTerm)).FeMatchOp = uint8(eMatchOp)
	}
}

func _whereLoopOutputAdjust(tls *libc.TLS, pWC uintptr, pLoop uintptr, nRow TLogEst) {
	var eOp, i, j, k, szPattern int32
	var iReduce TLogEst
	var notAllowed TBitmask
	var pOpExpr, pParse, pRHS, pRight, pTerm, pX, v3 uintptr
	notAllowed = ^((*TWhereLoop)(unsafe.Pointer(pLoop)).Fprereq | (*TWhereLoop)(unsafe.Pointer(pLoop)).FmaskSelf)
	iReduce = 0
	if (*TSrcList)(unsafe.Pointer((*TWhereInfo)(unsafe.Pointer((*TWhereClause)(unsafe.Pointer(pWC)).FpWInfo)).FpTabList)).FnSrc <= 1 && (*TWhereInfo)(unsafe.Pointer((*TWhereClause)(unsafe.Pointer(pWC)).FpWInfo)).FpOrderBy == 0 {
		return
	}
	i = (*TWhereClause)(unsafe.Pointer(pWC)).FnBase
	pTerm = (*TWhereClause)(unsafe.Pointer(pWC)).Fa
	for {
		if !(i > 0) {
			break
		}
		if (*TWhereTerm)(unsafe.Pointer(pTerm)).FprereqAll&notAllowed != 0 {
			goto _1
		}
		if (*TWhereTerm)(unsafe.Pointer(pTerm)).FprereqAll&(*TWhereLoop)(unsafe.Pointer(pLoop)).FmaskSelf == 0 {
			goto _1
		}
		if int32((*TWhereTerm)(unsafe.Pointer(pTerm)).FwtFlags)&2 != 0 {
			goto _1
		}
		j = int32((*TWhereLoop)(unsafe.Pointer(pLoop)).FnLTerm) - 1
		for {
			if !(j >= 0) {
				break
			}
			pX = *(*uintptr)(unsafe.Pointer((*TWhereLoop)(unsafe.Pointer(pLoop)).FaLTerm + uintptr(j)*8))
			if pX == 0 {
				goto _2
			}
			if pX == pTerm {
				break
			}
			if (*TWhereTerm)(unsafe.Pointer(pX)).FiParent >= 0 && (*TWhereClause)(unsafe.Pointer(pWC)).Fa+uintptr((*TWhereTerm)(unsafe.Pointer(pX)).FiParent)*56 == pTerm {
				break
			}
			goto _2
		_2:
			;
			j = j - 1
		}
		if j < 0 {
			_sqlite3ProgressCheck(tls, (*TWhereInfo)(unsafe.Pointer((*TWhereClause)(unsafe.Pointer(pWC)).FpWInfo)).FpParse)
			if (*TWhereLoop)(unsafe.Pointer(pLoop)).FmaskSelf == (*TWhereTerm)(unsafe.Pointer(pTerm)).FprereqAll {
				if int32((*TWhereTerm)(unsafe.Pointer(pTerm)).FeOperator)&63 != 0 || int32((*(*TSrcItem)(unsafe.Pointer((*TWhereInfo)(unsafe.Pointer((*TWhereClause)(unsafe.Pointer(pWC)).FpWInfo)).FpTabList + 8 + uintptr((*TWhereLoop)(unsafe.Pointer(pLoop)).FiTab)*80))).Ffg.Fjointype)&int32(72) == 0 {
					*(*Tu32)(unsafe.Pointer(pLoop + 48)) |= uint32(WHERE_SELFCULL)
				}
			}
			if int32((*TWhereTerm)(unsafe.Pointer(pTerm)).FtruthProb) <= 0 {
				v3 = pLoop + 22
				*(*TLogEst)(unsafe.Pointer(v3)) = TLogEst(int32(*(*TLogEst)(unsafe.Pointer(v3))) + int32((*TWhereTerm)(unsafe.Pointer(pTerm)).FtruthProb))
			} else {
				pOpExpr = (*TWhereTerm)(unsafe.Pointer(pTerm)).FpExpr
				(*TWhereLoop)(unsafe.Pointer(pLoop)).FnOut = (*TWhereLoop)(unsafe.Pointer(pLoop)).FnOut - 1
				if int32((*TWhereTerm)(unsafe.Pointer(pTerm)).FeOperator)&int32(130) != 0 && int32((*TWhereTerm)(unsafe.Pointer(pTerm)).FwtFlags)&16384 == 0 {
					pRight = (*TExpr)(unsafe.Pointer(pOpExpr)).FpRight
					pParse = (*TWhereInfo)(unsafe.Pointer((*TWhereClause)(unsafe.Pointer(pWC)).FpWInfo)).FpParse
					k = 0
					if _sqlite3ExprIsInteger(tls, pRight, unsafe.Pointer(&k), pParse, int32(1)) != 0 && k >= -int32(1) && k <= 1 {
						k = int32(10)
					} else {
						k = int32(20)
					}
					if int32(iReduce) < k {
						v3 = pTerm + 18
						*(*Tu16)(unsafe.Pointer(v3)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v3))) | int32(8192))
						iReduce = int16(k)
					}
				} else {
					if (*TExpr)(unsafe.Pointer(pOpExpr)).Fflags&uint32(256) != 0 && int32((*TExpr)(unsafe.Pointer(pOpExpr)).Fop) == 172 {
						eOp = _sqlite3ExprIsLikeOperator(tls, pOpExpr)
						if eOp > 0 {
							pRHS = (*(*TExprList_item)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pOpExpr + 32)) + 8))).FpExpr
							eOp = libc.BoolInt32(eOp == 65)
							szPattern = _estLikePatternLength(tls, pRHS, uint16(eOp))
							if szPattern > 0 {
								v3 = pLoop + 22
								*(*TLogEst)(unsafe.Pointer(v3)) = TLogEst(int32(*(*TLogEst)(unsafe.Pointer(v3))) - szPattern*int32(2))
							}
						}
					}
				}
			}
		}
		goto _1
	_1:
		;
		i = i - 1
		pTerm += 56
	}
	if int32((*TWhereLoop)(unsafe.Pointer(pLoop)).FnOut) > int32(nRow)-int32(iReduce) {
		(*TWhereLoop)(unsafe.Pointer(pLoop)).FnOut = int16(int32(nRow) - int32(iReduce))
	}
}

type Tunix_syscall = struct {
	FzName    uintptr
	FpCurrent Tsqlite3_syscall_ptr
	FpDefault Tsqlite3_syscall_ptr
}

func Xsqlite3_open(tls *libc.TLS, zFilename uintptr, ppDb uintptr) (r int32) {
	return _openDatabase(tls, zFilename, unsafe.Pointer(ppDb), uint32(6), uintptr(0))
}

func Xsqlite3_value_type(tls *libc.TLS, pVal uintptr) (r int32) {
	return int32(_aType[int32((*Tsqlite3_value)(unsafe.Pointer(pVal)).Fflags)&63])
}

func _jsonEachRowid(tls *libc.TLS, cur uintptr, pRowid uintptr) (r int32) {
	var p uintptr
	p = cur
	*(*Tsqlite_int64)(unsafe.Pointer(pRowid)) = int64((*TJsonEachCursor)(unsafe.Pointer(p)).FiRowid)
	return SQLITE_OK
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

func _sqlite3ExprIsNotTrue(tls *libc.TLS, pExpr uintptr) (r int32) {
	var v int32
	if int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 122 {
		return int32(1)
	}
	if int32((*TExpr)(unsafe.Pointer(pExpr)).Fop) == 171 && _sqlite3ExprTruthValue(tls, pExpr) == 0 {
		return int32(1)
	}
	v = int32(1)
	if _sqlite3ExprIsInteger(tls, pExpr, unsafe.Pointer(&v), uintptr(0), 0) != 0 && v == 0 {
		return int32(1)
	}
	return 0
}

func _sqlite3WhereIsDistinct(tls *libc.TLS, pWInfo uintptr) (r int32) {
	return int32((*TWhereInfo)(unsafe.Pointer(pWInfo)).FeDistinct)
}

func _unionWithLimitOne(tls *libc.TLS, db uintptr, p uintptr) (r int32) {
	var v int32
	if int32((*TSelect)(unsafe.Pointer(p)).Fop) != 135 {
		return 0
	}
	if (*TSelect)(unsafe.Pointer(p)).FpLimit == 0 {
		return 0
	}
	if (*TExpr)(unsafe.Pointer((*TSelect)(unsafe.Pointer(p)).FpLimit)).FpRight != 0 {
		return 0
	}
	v = 0
	if _sqlite3ExprIsInteger(tls, (*TExpr)(unsafe.Pointer((*TSelect)(unsafe.Pointer(p)).FpLimit)).FpLeft, unsafe.Pointer(&v), uintptr(0), 0) == 0 {
		return 0
	}
	if v != 1 {
		return 0
	}
	if (*Tsqlite3)(unsafe.Pointer(db)).FdbOptFlags&2147483648 != 0 {
		return 0
	}
	return int32(1)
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

func _sqlite3TriggersExist(tls *libc.TLS, pParse uintptr, pTab uintptr, op int32, pChanges uintptr, pMask unsafe.Pointer) (r uintptr) {
	if (*TTable)(unsafe.Pointer(pTab)).FpTrigger == 0 && !(_tempTriggersExist(tls, (*TParse)(unsafe.Pointer(pParse)).Fdb) != 0) || int32(Tbft(*(*uint16)(unsafe.Pointer(pParse + 40))&0x1>>0)) != 0 {
		if pMask != nil {
			*(*int32)(pMask) = 0
		}
		return uintptr(0)
	}
	return _triggersReallyExist(tls, pParse, pTab, op, pChanges, pMask)
}

func _sqlite3VdbeCountChanges(tls *libc.TLS, v uintptr) {
	libc.SetBitFieldPtr16Uint32(v+200, uint32(1), 4, 0x10)
}

func _sqlite3WhereIsSorted(tls *libc.TLS, pWInfo uintptr) (r int32) {
	return int32(uint32(*(*uint8)(unsafe.Pointer(pWInfo + 68)) & 0x8 >> 3))
}

func _sqlite3WhereUsesDeferredSeek(tls *libc.TLS, pWInfo uintptr) (r int32) {
	return int32(uint32(*(*uint8)(unsafe.Pointer(pWInfo + 68)) & 0x1 >> 0))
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

type TIndexIterator = struct {
	FeType int32
	Fi     int32
	Fu     struct {
		Fax [0]struct {
			FnIdx int32
			FaIdx uintptr
		}
		Flx          struct{ FpIdx uintptr }
		F__ccgo_pad2 [8]byte
	}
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

type TYYMINORTYPE = struct {
	Fyy0   [0]TToken
	Fyy14  [0]uintptr
	Fyy59  [0]uintptr
	Fyy67  [0]uintptr
	Fyy122 [0]uintptr
	Fyy132 [0]uintptr
	Fyy144 [0]int32
	Fyy168 [0]uintptr
	Fyy203 [0]uintptr
	Fyy211 [0]uintptr
	Fyy269 [0]TOnOrUsing
	Fyy286 [0]TTrigEvent
	Fyy383 [0]struct {
		Fvalue int32
		Fmask  int32
	}
	Fyy391        [0]Tu32
	Fyy427        [0]uintptr
	Fyy454        [0]uintptr
	Fyy462        [0]Tu8
	Fyy509        [0]TFrameBound
	Fyy555        [0]uintptr
	Fyyinit       int32
	F__ccgo_pad20 [12]byte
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

func _indexIteratorFirst(tls *libc.TLS, pIter unsafe.Pointer, pIx unsafe.Pointer) (r uintptr) {
	if *(*int32)(pIter) != 0 {
		*(*int32)(pIx) = (*(*TIndexListTerm)(unsafe.Pointer(*(*uintptr)(unsafe.Add(pIter, 16))))).Fix
		return (*(*TIndexListTerm)(unsafe.Pointer(*(*uintptr)(unsafe.Add(pIter, 16))))).Fp
	} else {
		*(*int32)(pIx) = 0
		return *(*uintptr)(unsafe.Add(pIter, 8))
	}
	return r
}

func _indexIteratorNext(tls *libc.TLS, pIter unsafe.Pointer, pIx unsafe.Pointer) (r uintptr) {
	var i, v1 int32
	var v2 unsafe.Pointer
	if *(*int32)(pIter) != 0 {
		v2 = unsafe.Add(pIter, 4)
		*(*int32)(v2) = *(*int32)(v2) + 1
		v1 = *(*int32)(v2)
		i = v1
		if i >= *(*int32)(unsafe.Add(pIter, 8)) {
			*(*int32)(pIx) = i
			return uintptr(0)
		}
		*(*int32)(pIx) = (*(*TIndexListTerm)(unsafe.Pointer(*(*uintptr)(unsafe.Add(pIter, 16)) + uintptr(i)*16))).Fix
		return (*(*TIndexListTerm)(unsafe.Pointer(*(*uintptr)(unsafe.Add(pIter, 16)) + uintptr(i)*16))).Fp
	} else {
		*(*int32)(pIx) = *(*int32)(pIx) + 1
		*(*uintptr)(unsafe.Add(pIter, 8)) = (*TIndex)(unsafe.Pointer(*(*uintptr)(unsafe.Add(pIter, 8)))).FpNext
		return *(*uintptr)(unsafe.Add(pIter, 8))
	}
	return r
}

func _makeSorterRecord(tls *libc.TLS, pParse uintptr, pSort unsafe.Pointer, pSelect uintptr, regBase int32, nBase int32) (r int32) {
	var nOBSat, regOut, v1 int32
	var v, v2 uintptr
	nOBSat = *(*int32)(unsafe.Add(pSort, 8))
	v = (*TParse)(unsafe.Pointer(pParse)).FpVdbe
	v2 = pParse + 60
	*(*int32)(unsafe.Pointer(v2)) = *(*int32)(unsafe.Pointer(v2)) + 1
	v1 = *(*int32)(unsafe.Pointer(v2))
	regOut = v1
	if *(*uintptr)(unsafe.Add(pSort, 40)) != 0 {
		_innerLoopLoadRow(tls, pParse, pSelect, unsafe.Pointer(*(*uintptr)(unsafe.Add(pSort, 40))))
	}
	_sqlite3VdbeAddOp3(tls, v, int32(OP_MakeRecord), regBase+nOBSat, nBase-nOBSat, regOut)
	return regOut
}

func _sqlite3FixExpr(tls *libc.TLS, pFix uintptr, pExpr uintptr) (r int32) {
	return _sqlite3WalkExpr(tls, pFix+8, pExpr)
}

func _sqlite3Fts5IterToken(tls *libc.TLS, pIndexIter uintptr, pToken uintptr, nToken int32, iRowid Ti64, iCol int32, iOff int32, ppOut uintptr, pnOut uintptr) (r int32) {
	var aMap, p, pIter, pMap, pT uintptr
	var i1, i2, iTest, rc int32
	var iPos Ti64
	pIter = pIndexIter
	pT = (*TFts5Iter)(unsafe.Pointer(pIter)).FpTokenDataIter
	iPos = int64(iCol)<<int32(32) + int64(iOff)
	aMap = uintptr(0)
	i1 = 0
	i2 = 0
	iTest = 0
	if pT == 0 {
		rc = _fts5SetupPrefixIterTokendata(tls, pIter, pToken, nToken)
		if rc != SQLITE_OK {
			return rc
		}
		pT = (*TFts5Iter)(unsafe.Pointer(pIter)).FpTokenDataIter
	}
	i2 = int32((*TFts5TokenDataIter)(unsafe.Pointer(pT)).FnMap)
	aMap = (*TFts5TokenDataIter)(unsafe.Pointer(pT)).FaMap
	for i2 > i1 {
		iTest = (i1 + i2) / 2
		if (*(*TFts5TokenDataMap)(unsafe.Pointer(aMap + uintptr(iTest)*24))).FiRowid < iRowid {
			i1 = iTest + 1
		} else {
			if (*(*TFts5TokenDataMap)(unsafe.Pointer(aMap + uintptr(iTest)*24))).FiRowid > iRowid {
				i2 = iTest
			} else {
				if (*(*TFts5TokenDataMap)(unsafe.Pointer(aMap + uintptr(iTest)*24))).FiPos < iPos {
					if (*(*TFts5TokenDataMap)(unsafe.Pointer(aMap + uintptr(iTest)*24))).FiPos < 0 {
						break
					}
					i1 = iTest + 1
				} else {
					if (*(*TFts5TokenDataMap)(unsafe.Pointer(aMap + uintptr(iTest)*24))).FiPos > iPos {
						i2 = iTest
					} else {
						break
					}
				}
			}
		}
	}
	if i2 > i1 {
		if (*TFts5Iter)(unsafe.Pointer(pIter)).FnSeg == 0 {
			pMap = *(*uintptr)(unsafe.Pointer(pT + 72 + uintptr((*(*TFts5TokenDataMap)(unsafe.Pointer(aMap + uintptr(iTest)*24))).FiIter)*8))
			*(*uintptr)(unsafe.Pointer(ppOut)) = (*(*TFts5SegIter)(unsafe.Pointer(pMap + 104))).Fterm.Fp + 1
			*(*int32)(unsafe.Pointer(pnOut)) = (*(*TFts5SegIter)(unsafe.Pointer(pMap + 104))).Fterm.Fn - 1
		} else {
			p = aMap + uintptr(iTest)*24
			*(*uintptr)(unsafe.Pointer(ppOut)) = (*TFts5TokenDataIter)(unsafe.Pointer(pT)).Fterms.Fp + uintptr((*TFts5TokenDataMap)(unsafe.Pointer(p)).FiIter)
			*(*int32)(unsafe.Pointer(pnOut)) = (*(*TFts5TokenDataMap)(unsafe.Pointer(aMap + uintptr(iTest)*24))).FnByte
		}
	}
	return SQLITE_OK
}

func _sqlite3MaterializeView(tls *libc.TLS, pParse uintptr, pView uintptr, pWhere uintptr, pOrderBy uintptr, pLimit uintptr, iCur int32) {
	var db, pFrom, pSel uintptr
	var dest TSelectDest
	var iDb int32
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	iDb = _sqlite3SchemaToIndex(tls, db, (*TTable)(unsafe.Pointer(pView)).FpSchema)
	pWhere = _sqlite3ExprDup(tls, db, pWhere, 0)
	pFrom = _sqlite3SrcListAppend(tls, pParse, uintptr(0), uintptr(0), uintptr(0))
	if pFrom != 0 {
		(*(*TSrcItem)(unsafe.Pointer(pFrom + 8))).FzName = _sqlite3DbStrDup(tls, db, (*TTable)(unsafe.Pointer(pView)).FzName)
		*(*uintptr)(unsafe.Pointer(pFrom + 8 + 72)) = _sqlite3DbStrDup(tls, db, (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb)*32))).FzDbSName)
	}
	pSel = _sqlite3SelectNew(tls, pParse, uintptr(0), pFrom, pWhere, uintptr(0), uintptr(0), pOrderBy, uint32(SF_IncludeHidden), pLimit)
	_sqlite3SelectDestInit(tls, unsafe.Pointer(&dest), int32(SRT_EphemTab), iCur)
	_sqlite3Select(tls, pParse, pSel, unsafe.Pointer(&dest))
	_sqlite3SelectDelete(tls, unsafe.Pointer(db), pSel)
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

type t__predefined_ptrdiff_t = int64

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

type TFts5DlidxWriter = struct {
	Fpgno       int32
	FbPrevValid int32
	FiPrev      Ti64
	Fbuf        TFts5Buffer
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

type TPagerSavepoint = struct {
	FiOffset            Ti64
	FiHdrOffset         Ti64
	FpInSavepoint       uintptr
	FnOrig              TPgno
	FiSubRec            TPgno
	FbTruncateOnRelease int32
	FaWalData           [4]Tu32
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

type TWhereOrInfo = struct {
	Fwc        TWhereClause
	Findexable TBitmask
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
