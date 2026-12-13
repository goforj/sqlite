//go:build linux && amd64

// Code generated from modernc.org/sqlite v1.63.0. DO NOT EDIT.
package sqlinit

import (
	libc "modernc.org/libc"
	sync "sync"
	unsafe "unsafe"
)

var _ unsafe.Pointer

func callbackXsqlite3_libversion() func(tls *libc.TLS) (r uintptr) { return Xsqlite3_libversion }
func callbackXsqlite3_test_control() func(tls *libc.TLS, op int32, va uintptr) (r int32) {
	return Xsqlite3_test_control
}

//go:linkname Xsqlite3_version goforj.dev/sqlite/internal/engine.Xsqlite3_version
var Xsqlite3_version = [7]int8{'3', '.', '5', '4', '.', '1'}

//go:linkname Xsqlite3_free goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_free
func Xsqlite3_free(tls *libc.TLS, p uintptr)

//go:linkname _fts5IndexCorruptIdx goforj.dev/sqlite/internal/engine/sqlpart10._fts5IndexCorruptIdx
func _fts5IndexCorruptIdx(tls *libc.TLS, pIdx uintptr) (r int32)

//go:linkname _fts5LeafRead goforj.dev/sqlite/internal/engine/sqlpart10._fts5LeafRead
func _fts5LeafRead(tls *libc.TLS, p uintptr, iRowid Ti64) (r uintptr)

//go:linkname _sqlite3GetVdbe goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3GetVdbe
func _sqlite3GetVdbe(tls *libc.TLS, pParse uintptr) (r uintptr)

//go:linkname _sqlite3VdbeAddOp3 goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3VdbeAddOp3
func _sqlite3VdbeAddOp3(tls *libc.TLS, p uintptr, op int32, p1 int32, p2 int32, p3 int32) (r int32)

//go:linkname _sqlite3VMPrintf goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VMPrintf
func _sqlite3VMPrintf(tls *libc.TLS, db uintptr, zFormat uintptr, ap Tva_list) (r uintptr)

//go:linkname _sqlite3DbFree__ccgo_gp goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbFree__ccgo_gp
func _sqlite3DbFree__ccgo_gp(tls *libc.TLS, db unsafe.Pointer, p uintptr)

//go:linkname __ccgo_ts goforj.dev/sqlite/internal/engine/sqlbase.__ccgo_ts
var __ccgo_ts uintptr

//go:linkname _sqlite3FindDb goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3FindDb
func _sqlite3FindDb(tls *libc.TLS, db uintptr, pName unsafe.Pointer) (r int32)

//go:linkname _sqlite3OpenTempDatabase goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3OpenTempDatabase
func _sqlite3OpenTempDatabase(tls *libc.TLS, pParse unsafe.Pointer) (r int32)

//go:linkname _sqlite3NameFromToken goforj.dev/sqlite/internal/engine/sqlbase._sqlite3NameFromToken
func _sqlite3NameFromToken(tls *libc.TLS, db uintptr, pName unsafe.Pointer) (r uintptr)

//go:linkname _sqlite3MPrintf goforj.dev/sqlite/internal/engine/sqlbase._sqlite3MPrintf
func _sqlite3MPrintf(tls *libc.TLS, db uintptr, zFormat uintptr, va uintptr) (r uintptr)

//go:linkname _sqlite3AuthCheck goforj.dev/sqlite/internal/engine/sqlbase._sqlite3AuthCheck
func _sqlite3AuthCheck(tls *libc.TLS, pParse uintptr, code int32, zArg1 uintptr, zArg2 uintptr, zArg3 uintptr) (r int32)

//go:linkname Xsqlite3_file_control goforj.dev/sqlite/internal/engine/sqlpart10.Xsqlite3_file_control
func Xsqlite3_file_control(tls *libc.TLS, db uintptr, zDbName uintptr, op int32, pArg uintptr) (r int32)

//go:linkname _sqlite3VdbeSetNumCols goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3VdbeSetNumCols
func _sqlite3VdbeSetNumCols(tls *libc.TLS, p uintptr, nResColumn int32)

//go:linkname _sqlite3VdbeSetColName goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3VdbeSetColName
func _sqlite3VdbeSetColName(tls *libc.TLS, p uintptr, idx int32, var1 int32, zName uintptr, __ccgo_fp_xDel uintptr) (r int32)

//go:linkname _returnSingleText goforj.dev/sqlite/internal/engine/sqlpart2._returnSingleText
func _returnSingleText(tls *libc.TLS, v uintptr, zValue uintptr)

//go:linkname _pragmaLocate goforj.dev/sqlite/internal/engine/sqlpart7._pragmaLocate
func _pragmaLocate(tls *libc.TLS, zName uintptr) (r uintptr)

//go:linkname _sqlite3ReadSchema goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ReadSchema
func _sqlite3ReadSchema(tls *libc.TLS, pParse uintptr) (r int32)

//go:linkname _setPragmaResultColumnNames goforj.dev/sqlite/internal/engine/sqlpart3._setPragmaResultColumnNames
func _setPragmaResultColumnNames(tls *libc.TLS, v uintptr, pPragma uintptr)

//go:linkname _sqlite3VdbeUsesBtree goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3VdbeUsesBtree
func _sqlite3VdbeUsesBtree(tls *libc.TLS, p uintptr, i int32)

//go:linkname _sqlite3VdbeAddOpList goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3VdbeAddOpList
func _sqlite3VdbeAddOpList(tls *libc.TLS, p uintptr, nOp int32, aOp uintptr, iLineno int32) (r uintptr)

//go:linkname _getCacheSize goforj.dev/sqlite/internal/engine/sqlbase._getCacheSize
var _getCacheSize [9]TVdbeOpList

//go:linkname _iLn3 goforj.dev/sqlite/internal/engine/sqlbase._iLn3
var _iLn3 int32

//go:linkname _sqlite3Atoi goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3Atoi
func _sqlite3Atoi(tls *libc.TLS, z uintptr) (r int32)

//go:linkname _sqlite3BeginWriteOperation goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3BeginWriteOperation
func _sqlite3BeginWriteOperation(tls *libc.TLS, pParse uintptr, setStatement int32, iDb int32)

//go:linkname _sqlite3BtreeSetCacheSize goforj.dev/sqlite/internal/engine/sqlpart4._sqlite3BtreeSetCacheSize
func _sqlite3BtreeSetCacheSize(tls *libc.TLS, p uintptr, mxPage int32) (r int32)

//go:linkname _sqlite3BtreeGetPageSize goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3BtreeGetPageSize
func _sqlite3BtreeGetPageSize(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _returnSingleInt goforj.dev/sqlite/internal/engine/sqlpart9._returnSingleInt
func _returnSingleInt(tls *libc.TLS, v uintptr, value Ti64)

//go:linkname _sqlite3BtreeSetPageSize goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3BtreeSetPageSize
func _sqlite3BtreeSetPageSize(tls *libc.TLS, p uintptr, pageSize int32, nReserve int32, iFix int32) (r int32)

//go:linkname _sqlite3OomFault goforj.dev/sqlite/internal/engine/sqlbase._sqlite3OomFault
func _sqlite3OomFault(tls *libc.TLS, db uintptr) (r uintptr)

//go:linkname Xsqlite3_stricmp goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_stricmp
func Xsqlite3_stricmp(tls *libc.TLS, zLeft uintptr, zRight uintptr) (r int32)

//go:linkname _getSafetyLevel goforj.dev/sqlite/internal/engine/sqlpart7._getSafetyLevel
func _getSafetyLevel(tls *libc.TLS, z uintptr, omitFull int32, dflt Tu8) (r Tu8)

//go:linkname _sqlite3BtreeSecureDelete goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3BtreeSecureDelete
func _sqlite3BtreeSecureDelete(tls *libc.TLS, p uintptr, newFlag int32) (r int32)

//go:linkname _sqlite3CodeVerifySchema goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3CodeVerifySchema
func _sqlite3CodeVerifySchema(tls *libc.TLS, pParse uintptr, iDb int32)

//go:linkname _sqlite3UpperToLower goforj.dev/sqlite/internal/engine/sqlbase._sqlite3UpperToLower
var _sqlite3UpperToLower [274]uint8

//go:linkname _sqlite3DecOrHexToI64 goforj.dev/sqlite/internal/engine/sqlpart1._sqlite3DecOrHexToI64
func _sqlite3DecOrHexToI64(tls *libc.TLS, z uintptr, pOut uintptr) (r int32)

//go:linkname _getLockingMode goforj.dev/sqlite/internal/engine/sqlpart3._getLockingMode
func _getLockingMode(tls *libc.TLS, z uintptr) (r int32)

//go:linkname _sqlite3BtreePager goforj.dev/sqlite/internal/engine/sqlbase._sqlite3BtreePager
func _sqlite3BtreePager(tls *libc.TLS, p uintptr) (r uintptr)

//go:linkname _sqlite3PagerLockingMode goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3PagerLockingMode
func _sqlite3PagerLockingMode(tls *libc.TLS, pPager uintptr, eMode int32) (r int32)

//go:linkname _azModeName goforj.dev/sqlite/internal/engine/sqlbase._azModeName
var _azModeName [6]uintptr

//go:linkname Xsqlite3_strnicmp goforj.dev/sqlite/internal/engine/sqlpart8.Xsqlite3_strnicmp
func Xsqlite3_strnicmp(tls *libc.TLS, zLeft uintptr, zRight uintptr, N int32) (r int32)

//go:linkname _sqlite3PagerJournalSizeLimit goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3PagerJournalSizeLimit
func _sqlite3PagerJournalSizeLimit(tls *libc.TLS, pPager uintptr, iLimit Ti64) (r Ti64)

//go:linkname _sqlite3BtreeGetAutoVacuum goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3BtreeGetAutoVacuum
func _sqlite3BtreeGetAutoVacuum(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _getAutoVacuum goforj.dev/sqlite/internal/engine/sqlpart7._getAutoVacuum
func _getAutoVacuum(tls *libc.TLS, z uintptr) (r int32)

//go:linkname _sqlite3BtreeSetAutoVacuum goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3BtreeSetAutoVacuum
func _sqlite3BtreeSetAutoVacuum(tls *libc.TLS, p uintptr, autoVacuum int32) (r int32)

//go:linkname _setMeta6 goforj.dev/sqlite/internal/engine/sqlbase._setMeta6
var _setMeta6 [5]TVdbeOpList

//go:linkname _iLn11 goforj.dev/sqlite/internal/engine/sqlbase._iLn11
var _iLn11 int32

//go:linkname _sqlite3GetInt32 goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3GetInt32
func _sqlite3GetInt32(tls *libc.TLS, zNum uintptr, pValue uintptr) (r int32)

//go:linkname _sqlite3VdbeGetOp goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeGetOp
func _sqlite3VdbeGetOp(tls *libc.TLS, p uintptr, addr int32) (r uintptr)

//go:linkname _sqlite3BtreeSetSpillSize goforj.dev/sqlite/internal/engine/sqlpart4._sqlite3BtreeSetSpillSize
func _sqlite3BtreeSetSpillSize(tls *libc.TLS, p uintptr, mxPage int32) (r int32)

//go:linkname _setAllPagerFlags goforj.dev/sqlite/internal/engine/sqlpart11._setAllPagerFlags
func _setAllPagerFlags(tls *libc.TLS, db uintptr)

//go:linkname _sqlite3Config goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Config
var _sqlite3Config TSqlite3Config

//go:linkname _sqlite3BtreeSetMmapLimit goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3BtreeSetMmapLimit
func _sqlite3BtreeSetMmapLimit(tls *libc.TLS, p uintptr, szMmap Tsqlite3_int64) (r int32)

//go:linkname _changeTempStorage goforj.dev/sqlite/internal/engine/sqlpart8._changeTempStorage
func _changeTempStorage(tls *libc.TLS, pParse uintptr, zStorageType uintptr) (r int32)

//go:linkname Xsqlite3_mutex_enter goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_mutex_enter
func Xsqlite3_mutex_enter(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3MutexAlloc goforj.dev/sqlite/internal/engine/sqlbase._sqlite3MutexAlloc
func _sqlite3MutexAlloc(tls *libc.TLS, id int32) (r uintptr)

//go:linkname Xsqlite3_temp_directory goforj.dev/sqlite/internal/engine.Xsqlite3_temp_directory
var Xsqlite3_temp_directory uintptr

//go:linkname _sqlite3OsAccess goforj.dev/sqlite/internal/engine/sqlpart1._sqlite3OsAccess
func _sqlite3OsAccess(tls *libc.TLS, pVfs uintptr, zPath uintptr, flags int32, pResOut uintptr) (r int32)

//go:linkname Xsqlite3_mutex_leave goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_mutex_leave
func Xsqlite3_mutex_leave(tls *libc.TLS, p uintptr)

//go:linkname _invalidateTempStorage goforj.dev/sqlite/internal/engine/sqlpart8._invalidateTempStorage
func _invalidateTempStorage(tls *libc.TLS, pParse uintptr) (r int32)

//go:linkname Xsqlite3_mprintf goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_mprintf
func Xsqlite3_mprintf(tls *libc.TLS, zFormat uintptr, va uintptr) (r uintptr)

//go:linkname _sqlite3CtypeMap goforj.dev/sqlite/internal/engine/sqlbase._sqlite3CtypeMap
var _sqlite3CtypeMap [256]uint8

//go:linkname _sqlite3ResetAllSchemasOfConnection goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3ResetAllSchemasOfConnection
func _sqlite3ResetAllSchemasOfConnection(tls *libc.TLS, db uintptr)

//go:linkname _sqlite3CodeVerifyNamedSchema goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3CodeVerifyNamedSchema
func _sqlite3CodeVerifyNamedSchema(tls *libc.TLS, pParse uintptr, zDb uintptr)

//go:linkname _sqlite3LocateTable goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3LocateTable
func _sqlite3LocateTable(tls *libc.TLS, pParse uintptr, flags Tu32, zName uintptr, zDbase uintptr) (r uintptr)

//go:linkname _sqlite3PrimaryKeyIndex goforj.dev/sqlite/internal/engine/sqlbase._sqlite3PrimaryKeyIndex
func _sqlite3PrimaryKeyIndex(tls *libc.TLS, pTab uintptr) (r uintptr)

//go:linkname _sqlite3ViewGetColumnNames goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ViewGetColumnNames
func _sqlite3ViewGetColumnNames(tls *libc.TLS, pParse uintptr, pTable uintptr) (r int32)

//go:linkname _sqlite3ColumnExpr goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3ColumnExpr
func _sqlite3ColumnExpr(tls *libc.TLS, pTab uintptr, pCol uintptr) (r uintptr)

//go:linkname _sqlite3VdbeMultiLoad goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3VdbeMultiLoad
func _sqlite3VdbeMultiLoad(tls *libc.TLS, p uintptr, iDest int32, zTypes uintptr, va uintptr)

//go:linkname _sqlite3ColumnType goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3ColumnType
func _sqlite3ColumnType(tls *libc.TLS, pCol uintptr, zDflt uintptr) (r uintptr)

//go:linkname _sqlite3SafetyCheckOk goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3SafetyCheckOk
func _sqlite3SafetyCheckOk(tls *libc.TLS, db uintptr) (r int32)

//go:linkname _sqlite3ReportError goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ReportError
func _sqlite3ReportError(tls *libc.TLS, iErr int32, lineno int32, zType uintptr) (r int32)

//go:linkname _btreeEnterAll goforj.dev/sqlite/internal/engine/sqlpart8._btreeEnterAll
func _btreeEnterAll(tls *libc.TLS, db uintptr)

//go:linkname Xsqlite3_stmt_isexplain goforj.dev/sqlite/internal/engine/sqlpart9.Xsqlite3_stmt_isexplain
func Xsqlite3_stmt_isexplain(tls *libc.TLS, pStmt uintptr) (r int32)

//go:linkname _sqlite3BtreeSchemaLocked goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3BtreeSchemaLocked
func _sqlite3BtreeSchemaLocked(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _sqlite3ErrorWithMsg goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3ErrorWithMsg
func _sqlite3ErrorWithMsg(tls *libc.TLS, db uintptr, err_code int32, zFormat uintptr, va uintptr)

//go:linkname _sqlite3VtabUnlockList goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3VtabUnlockList
func _sqlite3VtabUnlockList(tls *libc.TLS, db uintptr)

//go:linkname _sqlite3ApiExit goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3ApiExit
func _sqlite3ApiExit(tls *libc.TLS, db uintptr, rc int32) (r int32)

//go:linkname _sqlite3DbStrNDup goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbStrNDup
func _sqlite3DbStrNDup(tls *libc.TLS, db uintptr, z uintptr, n Tu64) (r uintptr)

//go:linkname _sqlite3RunParser goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3RunParser
func _sqlite3RunParser(tls *libc.TLS, pParse uintptr, zSql uintptr) (r int32)

//go:linkname _sqlite3VdbeSetSql goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3VdbeSetSql
func _sqlite3VdbeSetSql(tls *libc.TLS, p uintptr, z uintptr, n int32, prepFlags Tu8)

//go:linkname _schemaIsValid goforj.dev/sqlite/internal/engine/sqlpart0._schemaIsValid
func _schemaIsValid(tls *libc.TLS, pParse unsafe.Pointer)

//go:linkname _sqlite3VdbeFinalize goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3VdbeFinalize
func _sqlite3VdbeFinalize(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _sqlite3Error goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3Error
func _sqlite3Error(tls *libc.TLS, db uintptr, err_code int32)

//go:linkname _sqlite3ErrorClear goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3ErrorClear
func _sqlite3ErrorClear(tls *libc.TLS, db uintptr)

//go:linkname _sqlite3ParseObjectReset goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ParseObjectReset
func _sqlite3ParseObjectReset(tls *libc.TLS, pParse unsafe.Pointer)

//go:linkname _sqlite3ResetOneSchema goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ResetOneSchema
func _sqlite3ResetOneSchema(tls *libc.TLS, db uintptr, iDb int32)

//go:linkname _btreeLeaveAll goforj.dev/sqlite/internal/engine/sqlpart8._btreeLeaveAll
func _btreeLeaveAll(tls *libc.TLS, db uintptr)

//go:linkname Xsqlite3_finalize goforj.dev/sqlite/internal/engine/sqlpart2.Xsqlite3_finalize
func Xsqlite3_finalize(tls *libc.TLS, pStmt uintptr) (r int32)

//go:linkname _sqlite3PreferredTableName goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3PreferredTableName
func _sqlite3PreferredTableName(tls *libc.TLS, zName uintptr) (r uintptr)

//go:linkname _sqlite3FindIndex goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3FindIndex
func _sqlite3FindIndex(tls *libc.TLS, db uintptr, zName uintptr, zDb uintptr) (r uintptr)

//go:linkname _sqlite3SchemaToIndex goforj.dev/sqlite/internal/engine/sqlbase._sqlite3SchemaToIndex
func _sqlite3SchemaToIndex(tls *libc.TLS, db uintptr, pSchema uintptr) (r int32)

//go:linkname _sqlite3FindTable goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3FindTable
func _sqlite3FindTable(tls *libc.TLS, db uintptr, zName uintptr, zDatabase uintptr) (r uintptr)

//go:linkname _sqlite3BtreeGetFilename goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3BtreeGetFilename
func _sqlite3BtreeGetFilename(tls *libc.TLS, p uintptr) (r uintptr)

//go:linkname _sqlite3BuiltinFunctions goforj.dev/sqlite/internal/engine/sqlbase._sqlite3BuiltinFunctions
var _sqlite3BuiltinFunctions TFuncDefHash

//go:linkname _pragmaFunclistLine goforj.dev/sqlite/internal/engine/sqlpart11._pragmaFunclistLine
func _pragmaFunclistLine(tls *libc.TLS, v uintptr, p uintptr, isBuiltin int32, showInternFuncs int32)

//go:linkname _aPragmaName goforj.dev/sqlite/internal/engine/sqlbase._aPragmaName
var _aPragmaName [66]TPragmaName

//go:linkname _actionName goforj.dev/sqlite/internal/engine/sqlpart5._actionName
func _actionName(tls *libc.TLS, action Tu8) (r uintptr)

//go:linkname _sqlite3TableLock goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3TableLock
func _sqlite3TableLock(tls *libc.TLS, pParse uintptr, iDb int32, iTab TPgno, isWriteLock Tu8, zName uintptr)

//go:linkname _sqlite3TouchRegister goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3TouchRegister
func _sqlite3TouchRegister(tls *libc.TLS, pParse uintptr, iReg int32)

//go:linkname _sqlite3OpenTable goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3OpenTable
func _sqlite3OpenTable(tls *libc.TLS, pParse uintptr, iCur int32, iDb int32, pTab uintptr, opcode int32)

//go:linkname _sqlite3VdbeAddOp4 goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3VdbeAddOp4
func _sqlite3VdbeAddOp4(tls *libc.TLS, p uintptr, op int32, p1 int32, p2 int32, p3 int32, zP4 uintptr, p4type int32) (r int32)

//go:linkname _sqlite3StrICmp goforj.dev/sqlite/internal/engine/sqlbase._sqlite3StrICmp
func _sqlite3StrICmp(tls *libc.TLS, zLeft uintptr, zRight uintptr) (r int32)

//go:linkname _sqlite3DbMallocRawNN goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbMallocRawNN
func _sqlite3DbMallocRawNN(tls *libc.TLS, db uintptr, n Tu64) (r uintptr)

//go:linkname _sqlite3ColumnColl goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3ColumnColl
func _sqlite3ColumnColl(tls *libc.TLS, pCol uintptr) (r uintptr)

//go:linkname _sqlite3StrBINARY goforj.dev/sqlite/internal/engine/sqlbase._sqlite3StrBINARY
var _sqlite3StrBINARY [7]int8

//go:linkname _sqlite3VdbeSetP4KeyInfo goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3VdbeSetP4KeyInfo
func _sqlite3VdbeSetP4KeyInfo(tls *libc.TLS, pParse uintptr, pIdx uintptr)

//go:linkname _sqlite3VdbeMakeLabel goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeMakeLabel
func _sqlite3VdbeMakeLabel(tls *libc.TLS, pParse unsafe.Pointer) (r int32)

//go:linkname _sqlite3ExprCodeGetColumnOfTable goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3ExprCodeGetColumnOfTable
func _sqlite3ExprCodeGetColumnOfTable(tls *libc.TLS, v uintptr, pTab uintptr, iTabCur int32, iCol int32, regOut int32)

//go:linkname _sqlite3IndexAffinityStr goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3IndexAffinityStr
func _sqlite3IndexAffinityStr(tls *libc.TLS, db uintptr, pIdx uintptr) (r uintptr)

//go:linkname _sqlite3VdbeAddOp4Int goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3VdbeAddOp4Int
func _sqlite3VdbeAddOp4Int(tls *libc.TLS, p uintptr, op int32, p1 int32, p2 int32, p3 int32, p4 int32) (r int32)

//go:linkname _sqlite3VdbeResolveLabel goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3VdbeResolveLabel
func _sqlite3VdbeResolveLabel(tls *libc.TLS, v uintptr, x int32)

//go:linkname _sqlite3RegisterLikeFunctions goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3RegisterLikeFunctions
func _sqlite3RegisterLikeFunctions(tls *libc.TLS, db uintptr, caseSensitive int32)

//go:linkname _tableSkipIntegrityCheck goforj.dev/sqlite/internal/engine/sqlpart4._tableSkipIntegrityCheck
func _tableSkipIntegrityCheck(tls *libc.TLS, pTab uintptr, pObjTab uintptr) (r int32)

//go:linkname _sqlite3ClearTempRegCache goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3ClearTempRegCache
func _sqlite3ClearTempRegCache(tls *libc.TLS, pParse uintptr)

//go:linkname _sqlite3VdbeChangeP5 goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeChangeP5
func _sqlite3VdbeChangeP5(tls *libc.TLS, p uintptr, p5 Tu16)

//go:linkname _integrityCheckResultRow goforj.dev/sqlite/internal/engine/sqlpart11._integrityCheckResultRow
func _integrityCheckResultRow(tls *libc.TLS, v uintptr) (r int32)

//go:linkname _sqlite3GetTempRange goforj.dev/sqlite/internal/engine/sqlbase._sqlite3GetTempRange
func _sqlite3GetTempRange(tls *libc.TLS, pParse uintptr, nReg int32) (r int32)

//go:linkname _sqlite3VdbeTypeofColumn goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3VdbeTypeofColumn
func _sqlite3VdbeTypeofColumn(tls *libc.TLS, p uintptr, iDest int32)

//go:linkname _sqlite3ExprCodeLoadIndexColumn goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3ExprCodeLoadIndexColumn
func _sqlite3ExprCodeLoadIndexColumn(tls *libc.TLS, pParse uintptr, pIdx uintptr, iTabCur int32, iIdxCol int32, regOut int32)

//go:linkname _sqlite3AffinityType goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3AffinityType
func _sqlite3AffinityType(tls *libc.TLS, zIn uintptr, pCol uintptr) (r int8)

//go:linkname _sqlite3VdbeMemExpandBlob goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeMemExpandBlob
func _sqlite3VdbeMemExpandBlob(tls *libc.TLS, pMem uintptr) (r int32)

//go:linkname _sqlite3VdbeMemCast goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3VdbeMemCast
func _sqlite3VdbeMemCast(tls *libc.TLS, pMem uintptr, aff Tu8, encoding Tu8) (r int32)

//go:linkname _applyAffinity goforj.dev/sqlite/internal/engine/sqlpart3._applyAffinity
func _applyAffinity(tls *libc.TLS, pRec uintptr, affinity int8, enc Tu8)

//go:linkname _sqlite3DbMallocZero goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbMallocZero
func _sqlite3DbMallocZero(tls *libc.TLS, db uintptr, n Tu64) (r uintptr)

//go:linkname _sqlite3KeyInfoOfIndex goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3KeyInfoOfIndex
func _sqlite3KeyInfoOfIndex(tls *libc.TLS, pParse uintptr, pIdx uintptr) (r uintptr)

//go:linkname _sqlite3DbFreeNN goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbFreeNN
func _sqlite3DbFreeNN(tls *libc.TLS, db unsafe.Pointer, p uintptr)

//go:linkname _sqlite3VdbeMemSetNull goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeMemSetNull
func _sqlite3VdbeMemSetNull(tls *libc.TLS, pMem uintptr)

//go:linkname _sqlite3ValueNew goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3ValueNew
func _sqlite3ValueNew(tls *libc.TLS, db uintptr) (r uintptr)

//go:linkname _sqlite3VdbeMemSetInt64 goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeMemSetInt64
func _sqlite3VdbeMemSetInt64(tls *libc.TLS, pMem uintptr, val Ti64)

//go:linkname _sqlite3ValueSetStr goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3ValueSetStr
func _sqlite3ValueSetStr(tls *libc.TLS, v uintptr, n int32, z uintptr, enc Tu8, __ccgo_fp_xDel uintptr)

//go:linkname _sqlite3AtoF goforj.dev/sqlite/internal/engine/sqlbase._sqlite3AtoF
func _sqlite3AtoF(tls *libc.TLS, zIn uintptr, pResult unsafe.Pointer) (r int32)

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

//go:linkname _sqlite3Stat4ValueFromExpr goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3Stat4ValueFromExpr
func _sqlite3Stat4ValueFromExpr(tls *libc.TLS, pParse uintptr, pExpr uintptr, affinity Tu8, ppVal unsafe.Pointer) (r int32)

//go:linkname _sqlite3ValueText goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ValueText
func _sqlite3ValueText(tls *libc.TLS, pVal uintptr, enc Tu8) (r uintptr)

//go:linkname _sqlite3VdbeMemTooBig goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3VdbeMemTooBig
func _sqlite3VdbeMemTooBig(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _sqlite3ValueFree goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ValueFree
func _sqlite3ValueFree(tls *libc.TLS, v uintptr)

//go:linkname _sqlite3VdbeMemRealify goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3VdbeMemRealify
func _sqlite3VdbeMemRealify(tls *libc.TLS, pMem uintptr) (r int32)

//go:linkname _sqlite3ColumnExprAuth goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ColumnExprAuth
func _sqlite3ColumnExprAuth(tls *libc.TLS, pTab uintptr, pCol uintptr, pParse uintptr) (r uintptr)

//go:linkname _aType goforj.dev/sqlite/internal/engine/sqlbase._aType
var _aType [64]Tu8

//go:linkname _sqlite3TableColumnToIndex goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3TableColumnToIndex
func _sqlite3TableColumnToIndex(tls *libc.TLS, pIdx uintptr, iCol int32) (r int32)

//go:linkname _sqlite3TableColumnToStorage goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3TableColumnToStorage
func _sqlite3TableColumnToStorage(tls *libc.TLS, pTab uintptr, iCol Ti16) (r Ti16)

//go:linkname _sqlite3ColumnDefault goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3ColumnDefault
func _sqlite3ColumnDefault(tls *libc.TLS, v uintptr, pTab uintptr, i int32, iReg int32)

//go:linkname _aStdTypeMask goforj.dev/sqlite/internal/engine/sqlbase._aStdTypeMask
var _aStdTypeMask [6]uint8

//go:linkname _sqlite3StdType goforj.dev/sqlite/internal/engine/sqlbase._sqlite3StdType
var _sqlite3StdType [6]uintptr

//go:linkname _sqlite3DbMallocSize goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbMallocSize
func _sqlite3DbMallocSize(tls *libc.TLS, db unsafe.Pointer, p uintptr) (r int32)

//go:linkname _sqlite3ExprDup goforj.dev/sqlite/internal/engine/sqlpart3._sqlite3ExprDup
func _sqlite3ExprDup(tls *libc.TLS, db uintptr, p uintptr, flags int32) (r uintptr)

//go:linkname _sqlite3DbStrDup goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbStrDup
func _sqlite3DbStrDup(tls *libc.TLS, db uintptr, z uintptr) (r uintptr)

//go:linkname _sqlite3ExprIfFalse goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3ExprIfFalse
func _sqlite3ExprIfFalse(tls *libc.TLS, pParse uintptr, pExpr uintptr, dest int32, jumpIfNull int32)

//go:linkname _sqlite3ExprIfTrue goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3ExprIfTrue
func _sqlite3ExprIfTrue(tls *libc.TLS, pParse uintptr, pExpr uintptr, dest int32, jumpIfNull int32)

//go:linkname _sqlite3ExprListDelete goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ExprListDelete
func _sqlite3ExprListDelete(tls *libc.TLS, db unsafe.Pointer, pList uintptr)

//go:linkname _sqlite3ExprIfFalseDup goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ExprIfFalseDup
func _sqlite3ExprIfFalseDup(tls *libc.TLS, pParse uintptr, pExpr uintptr, dest int32, jumpIfNull int32)

//go:linkname _sqlite3VdbeDeletePriorOpcode goforj.dev/sqlite/internal/engine/sqlpart5._sqlite3VdbeDeletePriorOpcode
func _sqlite3VdbeDeletePriorOpcode(tls *libc.TLS, p uintptr, op Tu8) (r int32)

//go:linkname _sqlite3ReleaseTempRange goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ReleaseTempRange
func _sqlite3ReleaseTempRange(tls *libc.TLS, pParse uintptr, iReg int32, nReg int32)

//go:linkname _sqlite3VdbeChangeP4 goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3VdbeChangeP4
func _sqlite3VdbeChangeP4(tls *libc.TLS, p uintptr, addr int32, _zP4 uintptr, n int32)

//go:linkname _sqlite3HashFind goforj.dev/sqlite/internal/engine/sqlbase._sqlite3HashFind
func _sqlite3HashFind(tls *libc.TLS, pH unsafe.Pointer, pKey uintptr) (r uintptr)

//go:linkname _sqlite3VdbeAppendP4 goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3VdbeAppendP4
func _sqlite3VdbeAppendP4(tls *libc.TLS, p uintptr, pP4 uintptr, n int32)

//go:linkname _endCode goforj.dev/sqlite/internal/engine/sqlbase._endCode
var _endCode [7]TVdbeOpList

//go:linkname _iLn21 goforj.dev/sqlite/internal/engine/sqlbase._iLn21
var _iLn21 int32

//go:linkname _sqlite3ErrStr goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3ErrStr
func _sqlite3ErrStr(tls *libc.TLS, rc int32) (r uintptr)

//go:linkname _encnames1 goforj.dev/sqlite/internal/engine/sqlbase._encnames1
var _encnames1 [9]struct {
	FzName uintptr
	Fenc   Tu8
}

//go:linkname _sqlite3SetTextEncoding goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3SetTextEncoding
func _sqlite3SetTextEncoding(tls *libc.TLS, db uintptr, enc Tu8)

//go:linkname _setCookie goforj.dev/sqlite/internal/engine/sqlbase._setCookie
var _setCookie [2]TVdbeOpList

//go:linkname _readCookie goforj.dev/sqlite/internal/engine/sqlbase._readCookie
var _readCookie [3]TVdbeOpList

//go:linkname _sqlite3VdbeReusable goforj.dev/sqlite/internal/engine/sqlpart4._sqlite3VdbeReusable
func _sqlite3VdbeReusable(tls *libc.TLS, p uintptr)

//go:linkname Xsqlite3_compileoption_get goforj.dev/sqlite/internal/engine/sqlpart5.Xsqlite3_compileoption_get
func Xsqlite3_compileoption_get(tls *libc.TLS, N int32) (r uintptr)

//go:linkname Xsqlite3_wal_autocheckpoint goforj.dev/sqlite/internal/engine/sqlpart4.Xsqlite3_wal_autocheckpoint
func Xsqlite3_wal_autocheckpoint(tls *libc.TLS, db uintptr, nFrame int32) (r int32)

//go:linkname Xsqlite3_db_release_memory goforj.dev/sqlite/internal/engine/sqlpart8.Xsqlite3_db_release_memory
func Xsqlite3_db_release_memory(tls *libc.TLS, db uintptr) (r int32)

//go:linkname _sqlite3GetTempReg goforj.dev/sqlite/internal/engine/sqlbase._sqlite3GetTempReg
func _sqlite3GetTempReg(tls *libc.TLS, pParse uintptr) (r int32)

//go:linkname Xsqlite3_busy_timeout goforj.dev/sqlite/internal/engine/sqlpart5.Xsqlite3_busy_timeout
func Xsqlite3_busy_timeout(tls *libc.TLS, db uintptr, ms int32) (r int32)

//go:linkname Xsqlite3_soft_heap_limit64 goforj.dev/sqlite/internal/engine/sqlpart3.Xsqlite3_soft_heap_limit64
func Xsqlite3_soft_heap_limit64(tls *libc.TLS, n Tsqlite3_int64) (r Tsqlite3_int64)

//go:linkname Xsqlite3_hard_heap_limit64 goforj.dev/sqlite/internal/engine/sqlpart9.Xsqlite3_hard_heap_limit64
func Xsqlite3_hard_heap_limit64(tls *libc.TLS, n Tsqlite3_int64) (r Tsqlite3_int64)

//go:linkname Xsqlite3_limit goforj.dev/sqlite/internal/engine/sqlpart9.Xsqlite3_limit
func Xsqlite3_limit(tls *libc.TLS, db uintptr, limitId int32, newLimit int32) (r int32)

//go:linkname Xsqlite3_initialize goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_initialize
func Xsqlite3_initialize(tls *libc.TLS) (r int32)

//go:linkname _sqlite3Malloc goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Malloc
func _sqlite3Malloc(tls *libc.TLS, n Tu64) (r uintptr)

//go:linkname _unixBigLock goforj.dev/sqlite/internal/engine/sqlbase._unixBigLock
var _unixBigLock uintptr

//go:linkname _aSyscall goforj.dev/sqlite/internal/engine/sqlbase._aSyscall
var _aSyscall [29]Tunix_syscall

//go:linkname Xsqlite3_snprintf goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_snprintf
func Xsqlite3_snprintf(tls *libc.TLS, n int32, zBuf uintptr, zFormat uintptr, va uintptr) (r uintptr)

//go:linkname Xsqlite3_mutex_alloc goforj.dev/sqlite/internal/engine/sqlpart8.Xsqlite3_mutex_alloc
func Xsqlite3_mutex_alloc(tls *libc.TLS, id int32) (r uintptr)

//go:linkname Xsqlite3_uri_boolean goforj.dev/sqlite/internal/engine/sqlpart7.Xsqlite3_uri_boolean
func Xsqlite3_uri_boolean(tls *libc.TLS, zFilename uintptr, zParam uintptr, bDflt int32) (r int32)

//go:linkname _robust_open goforj.dev/sqlite/internal/engine/sqlpart8._robust_open
func _robust_open(tls *libc.TLS, z uintptr, f int32, m Tmode_t) (r int32)

//go:linkname _unixLogErrorAtLine goforj.dev/sqlite/internal/engine/sqlpart8._unixLogErrorAtLine
func _unixLogErrorAtLine(tls *libc.TLS, errcode int32, zFunc uintptr, zPath uintptr, iLine int32) (r int32)

//go:linkname _robustFchown goforj.dev/sqlite/internal/engine/sqlpart8._robustFchown
func _robustFchown(tls *libc.TLS, fd int32, uid Tuid_t, gid Tgid_t) (r int32)

//go:linkname _unixLockSharedMemory goforj.dev/sqlite/internal/engine/sqlpart8._unixLockSharedMemory
func _unixLockSharedMemory(tls *libc.TLS, pDbFd uintptr, pShmNode uintptr) (r int32)

//go:linkname _unixShmPurge goforj.dev/sqlite/internal/engine/sqlpart8._unixShmPurge
func _unixShmPurge(tls *libc.TLS, pFd uintptr)

//go:linkname _sqlite3VdbeIntValue goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeIntValue
func _sqlite3VdbeIntValue(tls *libc.TLS, pMem uintptr) (r Ti64)

//go:linkname _sqlite3FindDbName goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3FindDbName
func _sqlite3FindDbName(tls *libc.TLS, db uintptr, zName uintptr) (r int32)

//go:linkname _sqlite3ValueBytes goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ValueBytes
func _sqlite3ValueBytes(tls *libc.TLS, pVal uintptr, enc Tu8) (r int32)

//go:linkname _dbpageBeginTrans goforj.dev/sqlite/internal/engine/sqlpart8._dbpageBeginTrans
func _dbpageBeginTrans(tls *libc.TLS, pTab uintptr) (r int32)

//go:linkname _sqlite3PagerGet goforj.dev/sqlite/internal/engine/sqlbase._sqlite3PagerGet
func _sqlite3PagerGet(tls *libc.TLS, pPager uintptr, pgno TPgno, ppPage uintptr, flags int32) (r int32)

//go:linkname Xsqlite3_value_blob goforj.dev/sqlite/internal/engine/sqlpart8.Xsqlite3_value_blob
func Xsqlite3_value_blob(tls *libc.TLS, pVal uintptr) (r uintptr)

//go:linkname _sqlite3PagerWrite goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3PagerWrite
func _sqlite3PagerWrite(tls *libc.TLS, pPg uintptr) (r int32)

//go:linkname _sqlite3PagerUnrefNotNull goforj.dev/sqlite/internal/engine/sqlpart4._sqlite3PagerUnrefNotNull
func _sqlite3PagerUnrefNotNull(tls *libc.TLS, pPg uintptr)

//go:linkname _fts5IndexFlush goforj.dev/sqlite/internal/engine/sqlpart9._fts5IndexFlush
func _fts5IndexFlush(tls *libc.TLS, p uintptr)

//go:linkname _fts5StructureRead goforj.dev/sqlite/internal/engine/sqlpart9._fts5StructureRead
func _fts5StructureRead(tls *libc.TLS, p uintptr) (r uintptr)

//go:linkname _fts5MultiIterAlloc goforj.dev/sqlite/internal/engine/sqlpart9._fts5MultiIterAlloc
func _fts5MultiIterAlloc(tls *libc.TLS, p uintptr, nSeg int32) (r uintptr)

//go:linkname _sqlite3Fts5BufferSet goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3Fts5BufferSet
func _sqlite3Fts5BufferSet(tls *libc.TLS, pRc unsafe.Pointer, pBuf uintptr, nData int32, pData uintptr)

//go:linkname _sqlite3Fts5BufferAppendBlob goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3Fts5BufferAppendBlob
func _sqlite3Fts5BufferAppendBlob(tls *libc.TLS, pRc unsafe.Pointer, pBuf uintptr, nData Tu32, pData uintptr)

//go:linkname _fts5IterClose goforj.dev/sqlite/internal/engine/sqlpart10._fts5IterClose
func _fts5IterClose(tls *libc.TLS, pIndexIter uintptr)

//go:linkname _fts5BufferCompare goforj.dev/sqlite/internal/engine/sqlpart3._fts5BufferCompare
func _fts5BufferCompare(tls *libc.TLS, pLeft unsafe.Pointer, pRight unsafe.Pointer) (r int32)

//go:linkname _fts5SegIterNextInit goforj.dev/sqlite/internal/engine/sqlpart9._fts5SegIterNextInit
func _fts5SegIterNextInit(tls *libc.TLS, p uintptr, pTerm uintptr, nTerm int32, pSeg uintptr, pIter uintptr)

//go:linkname _fts5SegIterSeekInit goforj.dev/sqlite/internal/engine/sqlpart10._fts5SegIterSeekInit
func _fts5SegIterSeekInit(tls *libc.TLS, p uintptr, pTerm uintptr, nTerm int32, flags int32, pSeg uintptr, pIter uintptr)

//go:linkname _fts5SegIterAllocTombstone goforj.dev/sqlite/internal/engine/sqlpart10._fts5SegIterAllocTombstone
func _fts5SegIterAllocTombstone(tls *libc.TLS, p uintptr, pIter uintptr)

//go:linkname _fts5TokendataSetTermIfEof goforj.dev/sqlite/internal/engine/sqlpart9._fts5TokendataSetTermIfEof
func _fts5TokendataSetTermIfEof(tls *libc.TLS, pIter uintptr, pTerm uintptr)

//go:linkname _fts5IterSetOutputCb goforj.dev/sqlite/internal/engine/sqlpart10._fts5IterSetOutputCb
func _fts5IterSetOutputCb(tls *libc.TLS, pRc uintptr, pIter uintptr)

//go:linkname _fts5IsTokendataPrefix goforj.dev/sqlite/internal/engine/sqlpart9._fts5IsTokendataPrefix
func _fts5IsTokendataPrefix(tls *libc.TLS, pBuf uintptr, pToken uintptr, nToken int32) (r int32)

//go:linkname _fts5SegIterSetEOF goforj.dev/sqlite/internal/engine/sqlpart9._fts5SegIterSetEOF
func _fts5SegIterSetEOF(tls *libc.TLS, pSeg uintptr)

//go:linkname _fts5AppendTokendataIter goforj.dev/sqlite/internal/engine/sqlpart10._fts5AppendTokendataIter
func _fts5AppendTokendataIter(tls *libc.TLS, p uintptr, pIn uintptr, pAppend uintptr) (r uintptr)

//go:linkname _fts5MultiIterFinishSetup goforj.dev/sqlite/internal/engine/sqlpart3._fts5MultiIterFinishSetup
func _fts5MultiIterFinishSetup(tls *libc.TLS, p uintptr, pIter uintptr)

//go:linkname _fts5IterSetOutputsTokendata goforj.dev/sqlite/internal/engine/sqlpart4._fts5IterSetOutputsTokendata
func _fts5IterSetOutputsTokendata(tls *libc.TLS, pIter uintptr)

//go:linkname _fts5TokendataIterDelete goforj.dev/sqlite/internal/engine/sqlpart10._fts5TokendataIterDelete
func _fts5TokendataIterDelete(tls *libc.TLS, pSet uintptr)

//go:linkname _fts5StructureRelease goforj.dev/sqlite/internal/engine/sqlpart10._fts5StructureRelease
func _fts5StructureRelease(tls *libc.TLS, pStruct uintptr)

//go:linkname _sqlite3Fts5BufferFree goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3Fts5BufferFree
func _sqlite3Fts5BufferFree(tls *libc.TLS, pBuf uintptr)

//go:linkname _statResetCsr goforj.dev/sqlite/internal/engine/sqlpart5._statResetCsr
func _statResetCsr(tls *libc.TLS, pCsr uintptr)

//go:linkname _sqlite3VdbeRealValue goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeRealValue
func _sqlite3VdbeRealValue(tls *libc.TLS, pMem uintptr) (r float64)

//go:linkname Xsqlite3_str_new goforj.dev/sqlite/internal/engine/sqlpart3.Xsqlite3_str_new
func Xsqlite3_str_new(tls *libc.TLS, db uintptr) (r uintptr)

//go:linkname Xsqlite3_str_vappendf goforj.dev/sqlite/internal/engine/sqlbase.Xsqlite3_str_vappendf
func Xsqlite3_str_vappendf(tls *libc.TLS, pAccum uintptr, fmt uintptr, ap Tva_list)

//go:linkname Xsqlite3_str_finish goforj.dev/sqlite/internal/engine/sqlpart3.Xsqlite3_str_finish
func Xsqlite3_str_finish(tls *libc.TLS, p uintptr) (r uintptr)

//go:linkname _sqlite3_prepare_v2__ccgo_gp goforj.dev/sqlite/internal/engine/sqlpart4._sqlite3_prepare_v2__ccgo_gp
func _sqlite3_prepare_v2__ccgo_gp(tls *libc.TLS, db uintptr, zSql uintptr, nBytes int32, ppStmt unsafe.Pointer, pzTail unsafe.Pointer) (r int32)

//go:linkname _statNext goforj.dev/sqlite/internal/engine/sqlpart10._statNext
func _statNext(tls *libc.TLS, pCursor uintptr) (r int32)

//go:linkname _ofdEnabled goforj.dev/sqlite/internal/engine/sqlbase._ofdEnabled
var _ofdEnabled int32

//go:linkname _ofdSupported goforj.dev/sqlite/internal/engine/sqlbase._ofdSupported
var _ofdSupported int32

//go:linkname _sqlite3PendingByte goforj.dev/sqlite/internal/engine/sqlbase._sqlite3PendingByte
var _sqlite3PendingByte int32

//go:linkname _osFcntlOfd goforj.dev/sqlite/internal/engine/sqlpart8._osFcntlOfd
func _osFcntlOfd(tls *libc.TLS, fd int32, cmd int32, arg uintptr) (r int32)

//go:linkname _unixFileLock goforj.dev/sqlite/internal/engine/sqlpart8._unixFileLock
func _unixFileLock(tls *libc.TLS, pFile uintptr, pLock uintptr) (r int32)

//go:linkname _sqliteErrorFromPosixError goforj.dev/sqlite/internal/engine/sqlpart8._sqliteErrorFromPosixError
func _sqliteErrorFromPosixError(tls *libc.TLS, posixError int32, sqliteIOErr int32) (r int32)

//go:linkname _unixIsSharingShmNode goforj.dev/sqlite/internal/engine/sqlpart8._unixIsSharingShmNode
func _unixIsSharingShmNode(tls *libc.TLS, pFile uintptr) (r int32)

//go:linkname _unixShmSystemLock goforj.dev/sqlite/internal/engine/sqlpart8._unixShmSystemLock
func _unixShmSystemLock(tls *libc.TLS, pFile uintptr, lockType int32, ofst int32, n int32) (r int32)

//go:linkname _posixOpen goforj.dev/sqlite/internal/engine/sqlpart2._posixOpen
func _posixOpen(tls *libc.TLS, zFile uintptr, flags int32, mode int32) (r int32)

//go:linkname _openDirectory goforj.dev/sqlite/internal/engine/sqlpart8._openDirectory
func _openDirectory(tls *libc.TLS, zFilename uintptr, pFd uintptr) (r int32)

//go:linkname _sMutex1 goforj.dev/sqlite/internal/engine/sqlbase._sMutex1
var _sMutex1 Tsqlite3_mutex_methods

//go:linkname _pthreadMutexAlloc goforj.dev/sqlite/internal/engine/sqlpart11._pthreadMutexAlloc
func _pthreadMutexAlloc(tls *libc.TLS, iType int32) (r uintptr)

//go:linkname _pthreadMutexTry goforj.dev/sqlite/internal/engine/sqlpart1._pthreadMutexTry
func _pthreadMutexTry(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _sqlite3SavedPrng goforj.dev/sqlite/internal/engine/sqlbase._sqlite3SavedPrng
var _sqlite3SavedPrng Tsqlite3PrngType

//go:linkname _sqlite3Prng goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Prng
var _sqlite3Prng Tsqlite3PrngType

//go:linkname Xsqlite3_randomness goforj.dev/sqlite/internal/engine/sqlpart9.Xsqlite3_randomness
func Xsqlite3_randomness(tls *libc.TLS, N int32, pBuf uintptr)

//go:linkname _sqlite3BitvecBuiltinTest goforj.dev/sqlite/internal/engine/sqlpart4._sqlite3BitvecBuiltinTest
func _sqlite3BitvecBuiltinTest(tls *libc.TLS, sz int32, aOp uintptr) (r int32)

//go:linkname _sqlite3FaultSim goforj.dev/sqlite/internal/engine/sqlbase._sqlite3FaultSim
func _sqlite3FaultSim(tls *libc.TLS, iTest int32) (r int32)

//go:linkname _sqlite3Hooks goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Hooks
var _sqlite3Hooks TBenignMallocHooks

//go:linkname _sqlite3ResultIntReal goforj.dev/sqlite/internal/engine/sqlpart4._sqlite3ResultIntReal
func _sqlite3ResultIntReal(tls *libc.TLS, pCtx uintptr)

//go:linkname _sqlite3TreeTrace goforj.dev/sqlite/internal/engine/sqlbase._sqlite3TreeTrace
var _sqlite3TreeTrace uint32

//go:linkname _sqlite3WhereTrace goforj.dev/sqlite/internal/engine/sqlbase._sqlite3WhereTrace
var _sqlite3WhereTrace uint32

//go:linkname _sqlite3LogEstFromDouble goforj.dev/sqlite/internal/engine/sqlpart4._sqlite3LogEstFromDouble
func _sqlite3LogEstFromDouble(tls *libc.TLS, _x float64) (r TLogEst)

//go:linkname _sqlite3LogEstToInt goforj.dev/sqlite/internal/engine/sqlpart4._sqlite3LogEstToInt
func _sqlite3LogEstToInt(tls *libc.TLS, x TLogEst) (r Tu64)

//go:linkname _sqlite3LogEst goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3LogEst
func _sqlite3LogEst(tls *libc.TLS, x Tu64) (r TLogEst)

//go:linkname _closeAllCursors goforj.dev/sqlite/internal/engine/sqlpart10._closeAllCursors
func _closeAllCursors(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3VdbeEnter goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3VdbeEnter
func _sqlite3VdbeEnter(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3RollbackAll goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3RollbackAll
func _sqlite3RollbackAll(tls *libc.TLS, db uintptr, tripCode int32)

//go:linkname _sqlite3CloseSavepoints goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3CloseSavepoints
func _sqlite3CloseSavepoints(tls *libc.TLS, db uintptr)

//go:linkname _sqlite3VdbeCheckFkImmediate goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3VdbeCheckFkImmediate
func _sqlite3VdbeCheckFkImmediate(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _sqlite3VdbeCheckFkDeferred goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3VdbeCheckFkDeferred
func _sqlite3VdbeCheckFkDeferred(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _vdbeLeave goforj.dev/sqlite/internal/engine/sqlpart10._vdbeLeave
func _vdbeLeave(tls *libc.TLS, p uintptr)

//go:linkname _vdbeCommit goforj.dev/sqlite/internal/engine/sqlpart10._vdbeCommit
func _vdbeCommit(tls *libc.TLS, db uintptr, p uintptr) (r int32)

//go:linkname _sqlite3SystemError goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3SystemError
func _sqlite3SystemError(tls *libc.TLS, db uintptr, rc int32)

//go:linkname _sqlite3VdbeCloseStatement goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3VdbeCloseStatement
func _sqlite3VdbeCloseStatement(tls *libc.TLS, p uintptr, eOp int32) (r int32)

//go:linkname _sqlite3VdbeSetChanges goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3VdbeSetChanges
func _sqlite3VdbeSetChanges(tls *libc.TLS, db uintptr, nChange Ti64)

//go:linkname _sqlite3ConnectionUnlocked goforj.dev/sqlite/internal/engine/sqlbase._sqlite3ConnectionUnlocked
func _sqlite3ConnectionUnlocked(tls *libc.TLS, db uintptr)

//go:linkname _sqlite3Get4byte goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Get4byte
func _sqlite3Get4byte(tls *libc.TLS, p unsafe.Pointer) (r Tu32)

//go:linkname _sqlite3Put4byte goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Put4byte
func _sqlite3Put4byte(tls *libc.TLS, p unsafe.Pointer, v Tu32)

//go:linkname _btreeInitPage goforj.dev/sqlite/internal/engine/sqlpart5._btreeInitPage
func _btreeInitPage(tls *libc.TLS, pPage uintptr) (r int32)

//go:linkname _fts5IndexCorruptRowid goforj.dev/sqlite/internal/engine/sqlpart10._fts5IndexCorruptRowid
func _fts5IndexCorruptRowid(tls *libc.TLS, pIdx uintptr, iRowid Ti64) (r int32)

//go:linkname _sqlite3Fts5BufferSize goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3Fts5BufferSize
func _sqlite3Fts5BufferSize(tls *libc.TLS, pRc unsafe.Pointer, pBuf unsafe.Pointer, nByte Tu32) (r int32)

//go:linkname _sqlite3Fts5BufferAppendVarint goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3Fts5BufferAppendVarint
func _sqlite3Fts5BufferAppendVarint(tls *libc.TLS, pRc unsafe.Pointer, pBuf unsafe.Pointer, iVal Ti64)

//go:linkname _fts5PutU16 goforj.dev/sqlite/internal/engine/sqlpart10._fts5PutU16
func _fts5PutU16(tls *libc.TLS, aOut uintptr, iVal Tu16)

//go:linkname _fts5DataDelete goforj.dev/sqlite/internal/engine/sqlpart10._fts5DataDelete
func _fts5DataDelete(tls *libc.TLS, p uintptr, iFirst Ti64, iLast Ti64)

//go:linkname _fts5DataWrite goforj.dev/sqlite/internal/engine/sqlpart3._fts5DataWrite
func _fts5DataWrite(tls *libc.TLS, p uintptr, iRowid Ti64, pData uintptr, nData int32)

//go:linkname _SortByDimension goforj.dev/sqlite/internal/engine/sqlpart6._SortByDimension
func _SortByDimension(tls *libc.TLS, pRtree uintptr, aIdx uintptr, nIdx int32, iDim int32, aCell uintptr, aSpare uintptr)

//go:linkname _cellUnion goforj.dev/sqlite/internal/engine/sqlpart6._cellUnion
func _cellUnion(tls *libc.TLS, pRtree uintptr, p1 unsafe.Pointer, p2 unsafe.Pointer)

//go:linkname _cellMargin goforj.dev/sqlite/internal/engine/sqlpart6._cellMargin
func _cellMargin(tls *libc.TLS, pRtree uintptr, p unsafe.Pointer) (r TRtreeDValue)

//go:linkname _cellOverlap goforj.dev/sqlite/internal/engine/sqlpart6._cellOverlap
func _cellOverlap(tls *libc.TLS, pRtree uintptr, p unsafe.Pointer, aCell unsafe.Pointer, nCell int32) (r TRtreeDValue)

//go:linkname _cellArea goforj.dev/sqlite/internal/engine/sqlpart6._cellArea
func _cellArea(tls *libc.TLS, pRtree uintptr, p unsafe.Pointer) (r TRtreeDValue)

//go:linkname _nodeInsertCell goforj.dev/sqlite/internal/engine/sqlpart6._nodeInsertCell
func _nodeInsertCell(tls *libc.TLS, pRtree uintptr, pNode uintptr, pCell uintptr) (r int32)

//go:linkname _sqlite3BitvecCreate goforj.dev/sqlite/internal/engine/sqlpart8._sqlite3BitvecCreate
func _sqlite3BitvecCreate(tls *libc.TLS, iSize Tu32) (r uintptr)

//go:linkname _sqlite3DbMallocRaw goforj.dev/sqlite/internal/engine/sqlbase._sqlite3DbMallocRaw
func _sqlite3DbMallocRaw(tls *libc.TLS, db uintptr, n Tu64) (r uintptr)

//go:linkname _aVfs goforj.dev/sqlite/internal/engine/sqlbase._aVfs
var _aVfs [4]Tsqlite3_vfs

//go:linkname _posixIoFinder goforj.dev/sqlite/internal/engine/sqlbase._posixIoFinder
var _posixIoFinder uintptr

//go:linkname _unixOpen goforj.dev/sqlite/internal/engine/sqlpart8._unixOpen
func _unixOpen(tls *libc.TLS, pVfs uintptr, zPath uintptr, pFile uintptr, flags int32, pOutFlags uintptr) (r int32)

//go:linkname _unixDelete goforj.dev/sqlite/internal/engine/sqlpart8._unixDelete
func _unixDelete(tls *libc.TLS, NotUsed uintptr, zPath uintptr, dirSync int32) (r int32)

//go:linkname _unixAccess goforj.dev/sqlite/internal/engine/sqlpart2._unixAccess
func _unixAccess(tls *libc.TLS, NotUsed uintptr, zPath uintptr, flags int32, pResOut uintptr) (r int32)

//go:linkname _unixFullPathname goforj.dev/sqlite/internal/engine/sqlpart8._unixFullPathname
func _unixFullPathname(tls *libc.TLS, pVfs uintptr, zPath uintptr, nOut int32, zOut uintptr) (r int32)

//go:linkname _unixDlError goforj.dev/sqlite/internal/engine/sqlpart8._unixDlError
func _unixDlError(tls *libc.TLS, NotUsed uintptr, nBuf int32, zBufOut uintptr)

//go:linkname _unixDlSym goforj.dev/sqlite/internal/engine/sqlpart6._unixDlSym
func _unixDlSym(tls *libc.TLS, NotUsed uintptr, p uintptr, zSym uintptr) (r uintptr)

//go:linkname _unixRandomness goforj.dev/sqlite/internal/engine/sqlpart8._unixRandomness
func _unixRandomness(tls *libc.TLS, NotUsed uintptr, nBuf int32, zBuf uintptr) (r int32)

//go:linkname _unixSleep goforj.dev/sqlite/internal/engine/sqlpart11._unixSleep
func _unixSleep(tls *libc.TLS, NotUsed uintptr, microseconds int32) (r int32)

//go:linkname _unixCurrentTime goforj.dev/sqlite/internal/engine/sqlpart6._unixCurrentTime
func _unixCurrentTime(tls *libc.TLS, NotUsed uintptr, prNow uintptr) (r int32)

//go:linkname _unixGetLastError goforj.dev/sqlite/internal/engine/sqlpart2._unixGetLastError
func _unixGetLastError(tls *libc.TLS, NotUsed uintptr, NotUsed2 int32, NotUsed3 uintptr) (r int32)

//go:linkname _unixCurrentTimeInt64__ccgo_gp goforj.dev/sqlite/internal/engine/sqlpart6._unixCurrentTimeInt64__ccgo_gp
func _unixCurrentTimeInt64__ccgo_gp(tls *libc.TLS, NotUsed uintptr, piNow unsafe.Pointer) (r int32)

//go:linkname _unixSetSystemCall goforj.dev/sqlite/internal/engine/sqlpart6._unixSetSystemCall
func _unixSetSystemCall(tls *libc.TLS, pNotUsed uintptr, zName uintptr, __ccgo_fp_pNewFunc Tsqlite3_syscall_ptr) (r int32)

//go:linkname _unixGetSystemCall goforj.dev/sqlite/internal/engine/sqlpart1._unixGetSystemCall
func _unixGetSystemCall(tls *libc.TLS, pNotUsed uintptr, zName uintptr) (r Tsqlite3_syscall_ptr)

//go:linkname _unixNextSystemCall goforj.dev/sqlite/internal/engine/sqlpart4._unixNextSystemCall
func _unixNextSystemCall(tls *libc.TLS, p uintptr, zName uintptr) (r uintptr)

//go:linkname _nolockIoFinder goforj.dev/sqlite/internal/engine/sqlbase._nolockIoFinder
var _nolockIoFinder uintptr

//go:linkname _dotlockIoFinder goforj.dev/sqlite/internal/engine/sqlbase._dotlockIoFinder
var _dotlockIoFinder uintptr

//go:linkname _fts5IterSetOutputs_Col goforj.dev/sqlite/internal/engine/sqlpart10._fts5IterSetOutputs_Col
func _fts5IterSetOutputs_Col(tls *libc.TLS, pIter uintptr, pSeg uintptr)

//go:linkname _fts5GetU16 goforj.dev/sqlite/internal/engine/sqlpart10._fts5GetU16
func _fts5GetU16(tls *libc.TLS, aIn uintptr) (r Tu16)

//go:linkname _fts5IndexCorruptIter goforj.dev/sqlite/internal/engine/sqlpart10._fts5IndexCorruptIter
func _fts5IndexCorruptIter(tls *libc.TLS, pIdx uintptr, pIter uintptr) (r int32)

//go:linkname _sqlite3Fts5GetVarint goforj.dev/sqlite/internal/engine/sqlpart9._sqlite3Fts5GetVarint
func _sqlite3Fts5GetVarint(tls *libc.TLS, p unsafe.Pointer, v unsafe.Pointer) (r Tu8)

//go:linkname _fts5LeafFirstTermOff goforj.dev/sqlite/internal/engine/sqlpart9._fts5LeafFirstTermOff
func _fts5LeafFirstTermOff(tls *libc.TLS, pLeaf uintptr) (r int32)

//go:linkname _fts5SegIterReverseInitPage goforj.dev/sqlite/internal/engine/sqlpart9._fts5SegIterReverseInitPage
func _fts5SegIterReverseInitPage(tls *libc.TLS, p uintptr, pIter uintptr)

//go:linkname _sqlite3BitvecTestNotNull goforj.dev/sqlite/internal/engine/sqlpart4._sqlite3BitvecTestNotNull
func _sqlite3BitvecTestNotNull(tls *libc.TLS, p uintptr, i Tu32) (r int32)

//go:linkname _pager_write goforj.dev/sqlite/internal/engine/sqlpart10._pager_write
func _pager_write(tls *libc.TLS, pPg uintptr) (r int32)

//go:linkname _sqlite3PagerLookup goforj.dev/sqlite/internal/engine/sqlpart10._sqlite3PagerLookup
func _sqlite3PagerLookup(tls *libc.TLS, pPager uintptr, pgno TPgno) (r uintptr)

//go:linkname _subjRequiresPage goforj.dev/sqlite/internal/engine/sqlpart4._subjRequiresPage
func _subjRequiresPage(tls *libc.TLS, pPg uintptr) (r int32)

//go:linkname _subjournalPage goforj.dev/sqlite/internal/engine/sqlpart4._subjournalPage
func _subjournalPage(tls *libc.TLS, pPg uintptr) (r int32)

//go:linkname _sqlite3PcacheMove goforj.dev/sqlite/internal/engine/sqlpart4._sqlite3PcacheMove
func _sqlite3PcacheMove(tls *libc.TLS, p uintptr, newPgno TPgno)

//go:linkname _sqlite3PcacheDrop goforj.dev/sqlite/internal/engine/sqlpart4._sqlite3PcacheDrop
func _sqlite3PcacheDrop(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3PcacheMakeDirty goforj.dev/sqlite/internal/engine/sqlpart4._sqlite3PcacheMakeDirty
func _sqlite3PcacheMakeDirty(tls *libc.TLS, p uintptr)

//go:linkname _sqlite3BitvecClear goforj.dev/sqlite/internal/engine/sqlpart4._sqlite3BitvecClear
func _sqlite3BitvecClear(tls *libc.TLS, p uintptr, i Tu32, pBuf uintptr)

//go:linkname _sqlite3ExprCodeExprList goforj.dev/sqlite/internal/engine/sqlpart7._sqlite3ExprCodeExprList
func _sqlite3ExprCodeExprList(tls *libc.TLS, pParse uintptr, pList uintptr, target int32, srcReg int32, flags Tu8) (r int32)

//go:linkname _codeDistinct goforj.dev/sqlite/internal/engine/sqlpart11._codeDistinct
func _codeDistinct(tls *libc.TLS, pParse uintptr, eTnctType int32, iTab int32, addrRepeat int32, pEList uintptr, regElem int32) (r int32)

//go:linkname _sqlite3ExprCollSeq goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3ExprCollSeq
func _sqlite3ExprCollSeq(tls *libc.TLS, pParse uintptr, pExpr uintptr) (r uintptr)

//go:linkname _sqlite3ExprCode goforj.dev/sqlite/internal/engine/sqlpart2._sqlite3ExprCode
func _sqlite3ExprCode(tls *libc.TLS, pParse uintptr, pExpr uintptr, target int32)

//go:linkname _sqlite3VdbeJumpHereOrPopInst goforj.dev/sqlite/internal/engine/sqlpart11._sqlite3VdbeJumpHereOrPopInst
func _sqlite3VdbeJumpHereOrPopInst(tls *libc.TLS, p uintptr, addr int32)

//go:linkname _dotlockIoMethods goforj.dev/sqlite/internal/engine/sqlbase._dotlockIoMethods
var _dotlockIoMethods Tsqlite3_io_methods

//go:linkname _dotlockClose goforj.dev/sqlite/internal/engine/sqlpart8._dotlockClose
func _dotlockClose(tls *libc.TLS, id uintptr) (r int32)

//go:linkname _unixRead goforj.dev/sqlite/internal/engine/sqlpart7._unixRead
func _unixRead(tls *libc.TLS, id uintptr, pBuf uintptr, amt int32, offset Tsqlite3_int64) (r int32)

//go:linkname _unixWrite goforj.dev/sqlite/internal/engine/sqlpart8._unixWrite
func _unixWrite(tls *libc.TLS, id uintptr, pBuf uintptr, amt int32, offset Tsqlite3_int64) (r int32)

//go:linkname _unixTruncate goforj.dev/sqlite/internal/engine/sqlpart8._unixTruncate
func _unixTruncate(tls *libc.TLS, id uintptr, nByte Ti64) (r int32)

//go:linkname _unixSync goforj.dev/sqlite/internal/engine/sqlpart8._unixSync
func _unixSync(tls *libc.TLS, id uintptr, flags int32) (r int32)

//go:linkname _unixFileSize goforj.dev/sqlite/internal/engine/sqlpart7._unixFileSize
func _unixFileSize(tls *libc.TLS, id uintptr, pSize uintptr) (r int32)

//go:linkname _dotlockLock goforj.dev/sqlite/internal/engine/sqlpart8._dotlockLock
func _dotlockLock(tls *libc.TLS, id uintptr, eFileLock int32) (r int32)

//go:linkname _dotlockUnlock goforj.dev/sqlite/internal/engine/sqlpart8._dotlockUnlock
func _dotlockUnlock(tls *libc.TLS, id uintptr, eFileLock int32) (r int32)

//go:linkname _dotlockCheckReservedLock goforj.dev/sqlite/internal/engine/sqlpart4._dotlockCheckReservedLock
func _dotlockCheckReservedLock(tls *libc.TLS, id uintptr, pResOut uintptr) (r int32)

//go:linkname _unixFileControl goforj.dev/sqlite/internal/engine/sqlpart8._unixFileControl
func _unixFileControl(tls *libc.TLS, id uintptr, op int32, pArg uintptr) (r int32)

//go:linkname _unixSectorSize goforj.dev/sqlite/internal/engine/sqlpart6._unixSectorSize
func _unixSectorSize(tls *libc.TLS, id uintptr) (r int32)

//go:linkname _unixDeviceCharacteristics goforj.dev/sqlite/internal/engine/sqlpart6._unixDeviceCharacteristics
func _unixDeviceCharacteristics(tls *libc.TLS, id uintptr) (r int32)

//go:linkname _unixShmUnmap goforj.dev/sqlite/internal/engine/sqlpart8._unixShmUnmap
func _unixShmUnmap(tls *libc.TLS, fd uintptr, deleteFlag int32) (r int32)

//go:linkname _unixFetch goforj.dev/sqlite/internal/engine/sqlpart8._unixFetch
func _unixFetch(tls *libc.TLS, fd uintptr, iOff Ti64, nAmt int32, pp uintptr) (r int32)

//go:linkname _unixUnfetch goforj.dev/sqlite/internal/engine/sqlpart8._unixUnfetch
func _unixUnfetch(tls *libc.TLS, fd uintptr, iOff Ti64, p uintptr) (r int32)

//go:linkname _posixIoMethods goforj.dev/sqlite/internal/engine/sqlbase._posixIoMethods
var _posixIoMethods Tsqlite3_io_methods

//go:linkname _unixClose goforj.dev/sqlite/internal/engine/sqlpart8._unixClose
func _unixClose(tls *libc.TLS, id uintptr) (r int32)

//go:linkname _posixUnlock goforj.dev/sqlite/internal/engine/sqlpart8._posixUnlock
func _posixUnlock(tls *libc.TLS, id uintptr, eFileLock int32, handleNFSUnlock int32) (r int32)

//go:linkname _unixCheckReservedLock goforj.dev/sqlite/internal/engine/sqlpart8._unixCheckReservedLock
func _unixCheckReservedLock(tls *libc.TLS, id uintptr, pResOut uintptr) (r int32)

//go:linkname _unixShmMap goforj.dev/sqlite/internal/engine/sqlpart8._unixShmMap
func _unixShmMap(tls *libc.TLS, fd uintptr, iRegion int32, szRegion int32, bExtend int32, pp uintptr) (r int32)

//go:linkname _nolockIoMethods goforj.dev/sqlite/internal/engine/sqlbase._nolockIoMethods
var _nolockIoMethods Tsqlite3_io_methods

//go:linkname _closeUnixFile goforj.dev/sqlite/internal/engine/sqlpart8._closeUnixFile
func _closeUnixFile(tls *libc.TLS, id uintptr) (r int32)

//go:linkname _defaultMethods goforj.dev/sqlite/internal/engine/sqlbase._defaultMethods
var _defaultMethods Tsqlite3_mem_methods

//go:linkname _sqlite3MemMalloc goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3MemMalloc
func _sqlite3MemMalloc(tls *libc.TLS, nByte int32) (r uintptr)

//go:linkname _sqlite3MemRealloc goforj.dev/sqlite/internal/engine/sqlpart4._sqlite3MemRealloc
func _sqlite3MemRealloc(tls *libc.TLS, pPrior uintptr, nByte int32) (r uintptr)

//go:linkname _sqlite3MemSize goforj.dev/sqlite/internal/engine/sqlpart4._sqlite3MemSize
func _sqlite3MemSize(tls *libc.TLS, pPrior uintptr) (r int32)

//go:linkname _statPushFuncdef goforj.dev/sqlite/internal/engine/sqlbase._statPushFuncdef
var _statPushFuncdef TFuncDef

//go:linkname _statPush goforj.dev/sqlite/internal/engine/sqlpart3._statPush
func _statPush(tls *libc.TLS, context uintptr, argc int32, argv uintptr)

//go:linkname _sFts5Api goforj.dev/sqlite/internal/engine/sqlbase._sFts5Api
var _sFts5Api TFts5ExtensionApi

//go:linkname _fts5ApiUserData goforj.dev/sqlite/internal/engine/sqlpart2._fts5ApiUserData
func _fts5ApiUserData(tls *libc.TLS, pCtx uintptr) (r uintptr)

//go:linkname _fts5ApiColumnCount goforj.dev/sqlite/internal/engine/sqlpart9._fts5ApiColumnCount
func _fts5ApiColumnCount(tls *libc.TLS, pCtx uintptr) (r int32)

//go:linkname _fts5ApiRowCount goforj.dev/sqlite/internal/engine/sqlpart4._fts5ApiRowCount
func _fts5ApiRowCount(tls *libc.TLS, pCtx uintptr, pnRow uintptr) (r int32)

//go:linkname _fts5ApiColumnTotalSize goforj.dev/sqlite/internal/engine/sqlpart4._fts5ApiColumnTotalSize
func _fts5ApiColumnTotalSize(tls *libc.TLS, pCtx uintptr, iCol int32, pnToken uintptr) (r int32)

//go:linkname _fts5ApiTokenize goforj.dev/sqlite/internal/engine/sqlpart6._fts5ApiTokenize
func _fts5ApiTokenize(tls *libc.TLS, pCtx uintptr, pText uintptr, nText int32, pUserData uintptr, __ccgo_fp_xToken uintptr) (r int32)

//go:linkname _fts5ApiPhraseCount goforj.dev/sqlite/internal/engine/sqlpart8._fts5ApiPhraseCount
func _fts5ApiPhraseCount(tls *libc.TLS, pCtx uintptr) (r int32)

//go:linkname _fts5ApiPhraseSize goforj.dev/sqlite/internal/engine/sqlpart4._fts5ApiPhraseSize
func _fts5ApiPhraseSize(tls *libc.TLS, pCtx uintptr, iPhrase int32) (r int32)

//go:linkname _fts5ApiInstCount goforj.dev/sqlite/internal/engine/sqlpart1._fts5ApiInstCount
func _fts5ApiInstCount(tls *libc.TLS, pCtx uintptr, pnInst uintptr) (r int32)

//go:linkname _fts5ApiInst goforj.dev/sqlite/internal/engine/sqlpart9._fts5ApiInst
func _fts5ApiInst(tls *libc.TLS, pCtx uintptr, iIdx int32, piPhrase uintptr, piCol uintptr, piOff uintptr) (r int32)

//go:linkname _fts5CursorRowid goforj.dev/sqlite/internal/engine/sqlpart10._fts5CursorRowid
func _fts5CursorRowid(tls *libc.TLS, pCsr uintptr) (r Ti64)

//go:linkname _fts5ApiColumnText goforj.dev/sqlite/internal/engine/sqlpart10._fts5ApiColumnText
func _fts5ApiColumnText(tls *libc.TLS, pCtx uintptr, iCol int32, pz uintptr, pn uintptr) (r int32)

//go:linkname _fts5ApiColumnSize goforj.dev/sqlite/internal/engine/sqlpart4._fts5ApiColumnSize
func _fts5ApiColumnSize(tls *libc.TLS, pCtx uintptr, iCol int32, pnToken uintptr) (r int32)

//go:linkname _fts5ApiQueryPhrase goforj.dev/sqlite/internal/engine/sqlpart10._fts5ApiQueryPhrase
func _fts5ApiQueryPhrase(tls *libc.TLS, pCtx uintptr, iPhrase int32, pUserData uintptr, __ccgo_fp_xCallback uintptr) (r int32)

//go:linkname _fts5ApiSetAuxdata goforj.dev/sqlite/internal/engine/sqlpart6._fts5ApiSetAuxdata
func _fts5ApiSetAuxdata(tls *libc.TLS, pCtx uintptr, pPtr uintptr, __ccgo_fp_xDelete uintptr) (r int32)

//go:linkname _fts5ApiGetAuxdata goforj.dev/sqlite/internal/engine/sqlpart2._fts5ApiGetAuxdata
func _fts5ApiGetAuxdata(tls *libc.TLS, pCtx uintptr, bClear int32) (r uintptr)

//go:linkname _fts5ApiPhraseFirst goforj.dev/sqlite/internal/engine/sqlpart4._fts5ApiPhraseFirst
func _fts5ApiPhraseFirst(tls *libc.TLS, pCtx uintptr, iPhrase int32, pIter uintptr, piCol uintptr, piOff uintptr) (r int32)

//go:linkname _fts5ApiPhraseNext goforj.dev/sqlite/internal/engine/sqlpart9._fts5ApiPhraseNext
func _fts5ApiPhraseNext(tls *libc.TLS, pCtx uintptr, pIter uintptr, piCol uintptr, piOff uintptr)

//go:linkname _fts5ApiPhraseFirstColumn goforj.dev/sqlite/internal/engine/sqlpart4._fts5ApiPhraseFirstColumn
func _fts5ApiPhraseFirstColumn(tls *libc.TLS, pCtx uintptr, iPhrase int32, pIter uintptr, piCol uintptr) (r int32)

//go:linkname _fts5ApiPhraseNextColumn goforj.dev/sqlite/internal/engine/sqlpart9._fts5ApiPhraseNextColumn
func _fts5ApiPhraseNextColumn(tls *libc.TLS, pCtx uintptr, pIter uintptr, piCol uintptr)

//go:linkname _fts5ApiQueryToken goforj.dev/sqlite/internal/engine/sqlpart11._fts5ApiQueryToken
func _fts5ApiQueryToken(tls *libc.TLS, pCtx uintptr, iPhrase int32, iToken int32, ppOut uintptr, pnOut uintptr) (r int32)

//go:linkname _fts5ApiInstToken goforj.dev/sqlite/internal/engine/sqlpart10._fts5ApiInstToken
func _fts5ApiInstToken(tls *libc.TLS, pCtx uintptr, iIdx int32, iToken int32, ppOut uintptr, pnOut uintptr) (r int32)

//go:linkname _fts5ApiColumnLocale goforj.dev/sqlite/internal/engine/sqlpart4._fts5ApiColumnLocale
func _fts5ApiColumnLocale(tls *libc.TLS, pCtx uintptr, iCol int32, pzLocale uintptr, pnLocale uintptr) (r int32)

//go:linkname _fts5ApiTokenize_v2 goforj.dev/sqlite/internal/engine/sqlpart6._fts5ApiTokenize_v2
func _fts5ApiTokenize_v2(tls *libc.TLS, pCtx uintptr, pText uintptr, nText int32, pLoc uintptr, nLoc int32, pUserData uintptr, __ccgo_fp_xToken uintptr) (r int32)

//go:linkname _aAgg goforj.dev/sqlite/internal/engine/sqlbase._aAgg
var _aAgg [1]struct {
	FxStep  uintptr
	FxFinal uintptr
	FzName  uintptr
}

//go:linkname _geopolyBBoxStep goforj.dev/sqlite/internal/engine/sqlpart6._geopolyBBoxStep
func _geopolyBBoxStep(tls *libc.TLS, context uintptr, argc int32, argv uintptr)

//go:linkname _geopolyBBoxFinal goforj.dev/sqlite/internal/engine/sqlpart6._geopolyBBoxFinal
func _geopolyBBoxFinal(tls *libc.TLS, context uintptr)

//go:linkname _aFunc goforj.dev/sqlite/internal/engine/sqlbase._aFunc
var _aFunc [12]struct {
	FxFunc uintptr
	FnArg  int8
	FbPure uint8
	FzName uintptr
}

//go:linkname _geopolyAreaFunc goforj.dev/sqlite/internal/engine/sqlpart11._geopolyAreaFunc
func _geopolyAreaFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr)

//go:linkname _geopolyBlobFunc goforj.dev/sqlite/internal/engine/sqlpart7._geopolyBlobFunc
func _geopolyBlobFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr)

//go:linkname _geopolyJsonFunc goforj.dev/sqlite/internal/engine/sqlpart3._geopolyJsonFunc
func _geopolyJsonFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr)

//go:linkname _geopolySvgFunc goforj.dev/sqlite/internal/engine/sqlpart3._geopolySvgFunc
func _geopolySvgFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr)

//go:linkname _geopolyContainsPointFunc goforj.dev/sqlite/internal/engine/sqlpart6._geopolyContainsPointFunc
func _geopolyContainsPointFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr)

//go:linkname _geopolyBBoxFunc goforj.dev/sqlite/internal/engine/sqlpart6._geopolyBBoxFunc
func _geopolyBBoxFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr)

//go:linkname _geopolyXformFunc goforj.dev/sqlite/internal/engine/sqlpart7._geopolyXformFunc
func _geopolyXformFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr)

//go:linkname _geopolyRegularFunc goforj.dev/sqlite/internal/engine/sqlpart2._geopolyRegularFunc
func _geopolyRegularFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr)

//go:linkname _geopolyCcwFunc goforj.dev/sqlite/internal/engine/sqlpart11._geopolyCcwFunc
func _geopolyCcwFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr)

//go:linkname _attach_func goforj.dev/sqlite/internal/engine/sqlbase._attach_func
var _attach_func TFuncDef

//go:linkname _attachFunc goforj.dev/sqlite/internal/engine/sqlpart10._attachFunc
func _attachFunc(tls *libc.TLS, context uintptr, NotUsed int32, argv uintptr)

//go:linkname _sMutex goforj.dev/sqlite/internal/engine/sqlbase._sMutex
var _sMutex Tsqlite3_mutex_methods

//go:linkname _aAlterTableFuncs goforj.dev/sqlite/internal/engine/sqlbase._aAlterTableFuncs
var _aAlterTableFuncs [9]TFuncDef

//go:linkname _renameColumnFunc goforj.dev/sqlite/internal/engine/sqlpart1._renameColumnFunc
func _renameColumnFunc(tls *libc.TLS, context uintptr, NotUsed int32, argv uintptr)

//go:linkname _renameTableFunc goforj.dev/sqlite/internal/engine/sqlpart5._renameTableFunc
func _renameTableFunc(tls *libc.TLS, context uintptr, NotUsed int32, argv uintptr)

//go:linkname _renameTableTest goforj.dev/sqlite/internal/engine/sqlpart5._renameTableTest
func _renameTableTest(tls *libc.TLS, context uintptr, NotUsed int32, argv uintptr)

//go:linkname _dropColumnFunc goforj.dev/sqlite/internal/engine/sqlpart5._dropColumnFunc
func _dropColumnFunc(tls *libc.TLS, context uintptr, NotUsed int32, argv uintptr)

//go:linkname _renameQuotefixFunc goforj.dev/sqlite/internal/engine/sqlpart5._renameQuotefixFunc
func _renameQuotefixFunc(tls *libc.TLS, context uintptr, NotUsed int32, argv uintptr)

//go:linkname _dropConstraintFunc goforj.dev/sqlite/internal/engine/sqlpart5._dropConstraintFunc
func _dropConstraintFunc(tls *libc.TLS, ctx uintptr, NotUsed int32, argv uintptr)

//go:linkname _failConstraintFunc goforj.dev/sqlite/internal/engine/sqlpart2._failConstraintFunc
func _failConstraintFunc(tls *libc.TLS, ctx uintptr, NotUsed int32, argv uintptr)

//go:linkname _addConstraintFunc goforj.dev/sqlite/internal/engine/sqlpart5._addConstraintFunc
func _addConstraintFunc(tls *libc.TLS, ctx uintptr, NotUsed int32, argv uintptr)

//go:linkname _findConstraintFunc goforj.dev/sqlite/internal/engine/sqlpart5._findConstraintFunc
func _findConstraintFunc(tls *libc.TLS, ctx uintptr, NotUsed int32, argv uintptr)

//go:linkname _detach_func goforj.dev/sqlite/internal/engine/sqlbase._detach_func
var _detach_func TFuncDef

//go:linkname _detachFunc goforj.dev/sqlite/internal/engine/sqlpart10._detachFunc
func _detachFunc(tls *libc.TLS, context uintptr, NotUsed int32, argv uintptr)

//go:linkname _sqlite3Apis goforj.dev/sqlite/internal/engine/sqlbase._sqlite3Apis
var _sqlite3Apis Tsqlite3_api_routines

//go:linkname _vfs_template goforj.dev/sqlite/internal/engine/sqlbase._vfs_template
var _vfs_template Tsqlite3_vfs

//go:linkname _rbuVfsDelete goforj.dev/sqlite/internal/engine/sqlpart1._rbuVfsDelete
func _rbuVfsDelete(tls *libc.TLS, pVfs uintptr, zPath uintptr, dirSync int32) (r int32)

//go:linkname _rbuVfsAccess goforj.dev/sqlite/internal/engine/sqlpart8._rbuVfsAccess
func _rbuVfsAccess(tls *libc.TLS, pVfs uintptr, zPath uintptr, flags int32, pResOut uintptr) (r int32)

//go:linkname _rbuVfsFullPathname goforj.dev/sqlite/internal/engine/sqlpart3._rbuVfsFullPathname
func _rbuVfsFullPathname(tls *libc.TLS, pVfs uintptr, zPath uintptr, nOut int32, zOut uintptr) (r int32)

//go:linkname _rbuVfsDlOpen goforj.dev/sqlite/internal/engine/sqlpart1._rbuVfsDlOpen
func _rbuVfsDlOpen(tls *libc.TLS, pVfs uintptr, zPath uintptr) (r uintptr)

//go:linkname _rbuVfsDlError goforj.dev/sqlite/internal/engine/sqlpart5._rbuVfsDlError
func _rbuVfsDlError(tls *libc.TLS, pVfs uintptr, nByte int32, zErrMsg uintptr)

//go:linkname _rbuVfsDlSym goforj.dev/sqlite/internal/engine/sqlpart2._rbuVfsDlSym
func _rbuVfsDlSym(tls *libc.TLS, pVfs uintptr, pArg uintptr, zSym uintptr) (r uintptr)

//go:linkname _rbuVfsDlClose goforj.dev/sqlite/internal/engine/sqlpart11._rbuVfsDlClose
func _rbuVfsDlClose(tls *libc.TLS, pVfs uintptr, pHandle uintptr)

//go:linkname _rbuVfsRandomness goforj.dev/sqlite/internal/engine/sqlpart5._rbuVfsRandomness
func _rbuVfsRandomness(tls *libc.TLS, pVfs uintptr, nByte int32, zBufOut uintptr) (r int32)

//go:linkname _rbuVfsSleep goforj.dev/sqlite/internal/engine/sqlpart2._rbuVfsSleep
func _rbuVfsSleep(tls *libc.TLS, pVfs uintptr, nMicro int32) (r int32)

//go:linkname _rbuVfsCurrentTime goforj.dev/sqlite/internal/engine/sqlpart9._rbuVfsCurrentTime
func _rbuVfsCurrentTime(tls *libc.TLS, pVfs uintptr, pTimeOut uintptr) (r int32)

//go:linkname _statGetFuncdef goforj.dev/sqlite/internal/engine/sqlbase._statGetFuncdef
var _statGetFuncdef TFuncDef

//go:linkname _statGet goforj.dev/sqlite/internal/engine/sqlpart3._statGet
func _statGet(tls *libc.TLS, context uintptr, argc int32, argv uintptr)

//go:linkname _jsonEachModule goforj.dev/sqlite/internal/engine/sqlbase._jsonEachModule
var _jsonEachModule Tsqlite3_module

//go:linkname _jsonEachConnect goforj.dev/sqlite/internal/engine/sqlpart2._jsonEachConnect
func _jsonEachConnect(tls *libc.TLS, db uintptr, pAux uintptr, argc int32, argv uintptr, ppVtab uintptr, pzErr uintptr) (r int32)

//go:linkname _jsonEachBestIndex goforj.dev/sqlite/internal/engine/sqlpart5._jsonEachBestIndex
func _jsonEachBestIndex(tls *libc.TLS, tab uintptr, pIdxInfo uintptr) (r int32)

//go:linkname _jsonEachDisconnect goforj.dev/sqlite/internal/engine/sqlpart5._jsonEachDisconnect
func _jsonEachDisconnect(tls *libc.TLS, pVtab uintptr) (r int32)

//go:linkname _jsonEachOpen goforj.dev/sqlite/internal/engine/sqlpart6._jsonEachOpen
func _jsonEachOpen(tls *libc.TLS, p uintptr, ppCursor uintptr) (r int32)

//go:linkname _jsonEachClose goforj.dev/sqlite/internal/engine/sqlpart11._jsonEachClose
func _jsonEachClose(tls *libc.TLS, cur uintptr) (r int32)

//go:linkname _jsonEachFilter goforj.dev/sqlite/internal/engine/sqlpart11._jsonEachFilter
func _jsonEachFilter(tls *libc.TLS, cur uintptr, idxNum int32, idxStr uintptr, argc int32, argv uintptr) (r int32)

//go:linkname _jsonEachNext goforj.dev/sqlite/internal/engine/sqlpart11._jsonEachNext
func _jsonEachNext(tls *libc.TLS, cur uintptr) (r int32)

//go:linkname _jsonEachEof goforj.dev/sqlite/internal/engine/sqlpart3._jsonEachEof
func _jsonEachEof(tls *libc.TLS, cur uintptr) (r int32)

//go:linkname _jsonEachColumn goforj.dev/sqlite/internal/engine/sqlpart11._jsonEachColumn
func _jsonEachColumn(tls *libc.TLS, cur uintptr, ctx uintptr, iColumn int32) (r int32)

//go:linkname _jsonEachRowid goforj.dev/sqlite/internal/engine/sqlpart1._jsonEachRowid
func _jsonEachRowid(tls *libc.TLS, cur uintptr, pRowid uintptr) (r int32)

//go:linkname _memdb_vfs goforj.dev/sqlite/internal/engine/sqlbase._memdb_vfs
var _memdb_vfs Tsqlite3_vfs

//go:linkname _memdbOpen goforj.dev/sqlite/internal/engine/sqlpart8._memdbOpen
func _memdbOpen(tls *libc.TLS, pVfs uintptr, zName uintptr, pFd uintptr, flags int32, pOutFlags uintptr) (r int32)

//go:linkname _memdbAccess goforj.dev/sqlite/internal/engine/sqlpart11._memdbAccess
func _memdbAccess(tls *libc.TLS, pVfs uintptr, zPath uintptr, flags int32, pResOut uintptr) (r int32)

//go:linkname _memdbFullPathname goforj.dev/sqlite/internal/engine/sqlpart1._memdbFullPathname
func _memdbFullPathname(tls *libc.TLS, pVfs uintptr, zPath uintptr, nOut int32, zOut uintptr) (r int32)

//go:linkname _memdbDlOpen goforj.dev/sqlite/internal/engine/sqlpart5._memdbDlOpen
func _memdbDlOpen(tls *libc.TLS, pVfs uintptr, zPath uintptr) (r uintptr)

//go:linkname _memdbDlError goforj.dev/sqlite/internal/engine/sqlpart4._memdbDlError
func _memdbDlError(tls *libc.TLS, pVfs uintptr, nByte int32, zErrMsg uintptr)

//go:linkname _memdbDlSym goforj.dev/sqlite/internal/engine/sqlpart5._memdbDlSym
func _memdbDlSym(tls *libc.TLS, pVfs uintptr, p uintptr, zSym uintptr) (r uintptr)

//go:linkname _memdbDlClose goforj.dev/sqlite/internal/engine/sqlpart9._memdbDlClose
func _memdbDlClose(tls *libc.TLS, pVfs uintptr, pHandle uintptr)

//go:linkname _memdbRandomness goforj.dev/sqlite/internal/engine/sqlpart7._memdbRandomness
func _memdbRandomness(tls *libc.TLS, pVfs uintptr, nByte int32, zBufOut uintptr) (r int32)

//go:linkname _memdbSleep goforj.dev/sqlite/internal/engine/sqlpart11._memdbSleep
func _memdbSleep(tls *libc.TLS, pVfs uintptr, nMicro int32) (r int32)

//go:linkname _memdbGetLastError goforj.dev/sqlite/internal/engine/sqlpart11._memdbGetLastError
func _memdbGetLastError(tls *libc.TLS, pVfs uintptr, a int32, b uintptr) (r int32)

//go:linkname _memdbCurrentTimeInt64 goforj.dev/sqlite/internal/engine/sqlpart2._memdbCurrentTimeInt64
func _memdbCurrentTimeInt64(tls *libc.TLS, pVfs uintptr, p uintptr) (r int32)

//go:linkname _aBuiltinFunc goforj.dev/sqlite/internal/engine/sqlbase._aBuiltinFunc
var _aBuiltinFunc [106]TFuncDef

//go:linkname _versionFunc goforj.dev/sqlite/internal/engine/sqlpart3._versionFunc
func _versionFunc(tls *libc.TLS, context uintptr, NotUsed int32, NotUsed2 uintptr)

//go:linkname _soundexFunc goforj.dev/sqlite/internal/engine/sqlpart5._soundexFunc
func _soundexFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr)

//go:linkname _loadExt goforj.dev/sqlite/internal/engine/sqlpart8._loadExt
func _loadExt(tls *libc.TLS, context uintptr, argc int32, argv uintptr)

//go:linkname _compileoptionusedFunc goforj.dev/sqlite/internal/engine/sqlpart5._compileoptionusedFunc
func _compileoptionusedFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr)

//go:linkname _compileoptiongetFunc goforj.dev/sqlite/internal/engine/sqlpart5._compileoptiongetFunc
func _compileoptiongetFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr)

//go:linkname _trimFunc goforj.dev/sqlite/internal/engine/sqlpart8._trimFunc
func _trimFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr)

//go:linkname _minmaxFunc goforj.dev/sqlite/internal/engine/sqlpart3._minmaxFunc
func _minmaxFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr)

//go:linkname _minmaxStep goforj.dev/sqlite/internal/engine/sqlpart3._minmaxStep
func _minmaxStep(tls *libc.TLS, context uintptr, NotUsed int32, argv uintptr)

//go:linkname _minMaxValueFinalize goforj.dev/sqlite/internal/engine/sqlpart7._minMaxValueFinalize
func _minMaxValueFinalize(tls *libc.TLS, context uintptr, bValue int32)

//go:linkname _typeofFunc goforj.dev/sqlite/internal/engine/sqlpart5._typeofFunc
func _typeofFunc(tls *libc.TLS, context uintptr, NotUsed int32, argv uintptr)

//go:linkname _subtypeFunc goforj.dev/sqlite/internal/engine/sqlpart3._subtypeFunc
func _subtypeFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr)

//go:linkname _lengthFunc goforj.dev/sqlite/internal/engine/sqlpart2._lengthFunc
func _lengthFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr)

//go:linkname _bytelengthFunc goforj.dev/sqlite/internal/engine/sqlpart8._bytelengthFunc
func _bytelengthFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr)

//go:linkname _instrFunc goforj.dev/sqlite/internal/engine/sqlpart8._instrFunc
func _instrFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr)

//go:linkname _printfFunc goforj.dev/sqlite/internal/engine/sqlpart3._printfFunc
func _printfFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr)

//go:linkname _unicodeFunc goforj.dev/sqlite/internal/engine/sqlpart8._unicodeFunc
func _unicodeFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr)

//go:linkname _charFunc goforj.dev/sqlite/internal/engine/sqlpart8._charFunc
func _charFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr)

//go:linkname _absFunc goforj.dev/sqlite/internal/engine/sqlpart11._absFunc
func _absFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr)

//go:linkname _roundFunc goforj.dev/sqlite/internal/engine/sqlpart3._roundFunc
func _roundFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr)

//go:linkname _upperFunc goforj.dev/sqlite/internal/engine/sqlpart8._upperFunc
func _upperFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr)

//go:linkname _lowerFunc goforj.dev/sqlite/internal/engine/sqlpart8._lowerFunc
func _lowerFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr)

//go:linkname _hexFunc goforj.dev/sqlite/internal/engine/sqlpart8._hexFunc
func _hexFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr)

//go:linkname _unhexFunc goforj.dev/sqlite/internal/engine/sqlpart8._unhexFunc
func _unhexFunc(tls *libc.TLS, pCtx uintptr, argc int32, argv uintptr)

//go:linkname _concatFuncCore goforj.dev/sqlite/internal/engine/sqlpart8._concatFuncCore
func _concatFuncCore(tls *libc.TLS, context uintptr, argc int32, argv uintptr, nSep int32, zSep uintptr)

//go:linkname _concatwsFunc goforj.dev/sqlite/internal/engine/sqlpart8._concatwsFunc
func _concatwsFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr)

//go:linkname _randomFunc goforj.dev/sqlite/internal/engine/sqlpart9._randomFunc
func _randomFunc(tls *libc.TLS, context uintptr, NotUsed int32, NotUsed2 uintptr)

//go:linkname _randomBlob goforj.dev/sqlite/internal/engine/sqlpart8._randomBlob
func _randomBlob(tls *libc.TLS, context uintptr, argc int32, argv uintptr)

//go:linkname _nullifFunc goforj.dev/sqlite/internal/engine/sqlpart3._nullifFunc
func _nullifFunc(tls *libc.TLS, context uintptr, NotUsed int32, argv uintptr)

//go:linkname _sourceidFunc goforj.dev/sqlite/internal/engine/sqlpart3._sourceidFunc
func _sourceidFunc(tls *libc.TLS, context uintptr, NotUsed int32, NotUsed2 uintptr)

//go:linkname _errlogFunc goforj.dev/sqlite/internal/engine/sqlpart11._errlogFunc
func _errlogFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr)

//go:linkname _unistrFunc goforj.dev/sqlite/internal/engine/sqlpart8._unistrFunc
func _unistrFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr)

//go:linkname _quoteFunc goforj.dev/sqlite/internal/engine/sqlpart3._quoteFunc
func _quoteFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr)

//go:linkname _last_insert_rowid goforj.dev/sqlite/internal/engine/sqlpart6._last_insert_rowid
func _last_insert_rowid(tls *libc.TLS, context uintptr, NotUsed int32, NotUsed2 uintptr)

//go:linkname _changes goforj.dev/sqlite/internal/engine/sqlpart4._changes
func _changes(tls *libc.TLS, context uintptr, NotUsed int32, NotUsed2 uintptr)

//go:linkname _total_changes goforj.dev/sqlite/internal/engine/sqlpart6._total_changes
func _total_changes(tls *libc.TLS, context uintptr, NotUsed int32, NotUsed2 uintptr)

//go:linkname _replaceFunc goforj.dev/sqlite/internal/engine/sqlpart8._replaceFunc
func _replaceFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr)

//go:linkname _zeroblobFunc goforj.dev/sqlite/internal/engine/sqlpart3._zeroblobFunc
func _zeroblobFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr)

//go:linkname _substrFunc goforj.dev/sqlite/internal/engine/sqlpart8._substrFunc
func _substrFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr)

//go:linkname _sumStep goforj.dev/sqlite/internal/engine/sqlpart2._sumStep
func _sumStep(tls *libc.TLS, context uintptr, argc int32, argv uintptr)

//go:linkname _sumFinalize goforj.dev/sqlite/internal/engine/sqlpart7._sumFinalize
func _sumFinalize(tls *libc.TLS, context uintptr)

//go:linkname _sumInverse goforj.dev/sqlite/internal/engine/sqlpart2._sumInverse
func _sumInverse(tls *libc.TLS, context uintptr, argc int32, argv uintptr)

//go:linkname _totalFinalize goforj.dev/sqlite/internal/engine/sqlpart7._totalFinalize
func _totalFinalize(tls *libc.TLS, context uintptr)

//go:linkname _avgFinalize goforj.dev/sqlite/internal/engine/sqlpart7._avgFinalize
func _avgFinalize(tls *libc.TLS, context uintptr)

//go:linkname _countStep goforj.dev/sqlite/internal/engine/sqlpart2._countStep
func _countStep(tls *libc.TLS, context uintptr, argc int32, argv uintptr)

//go:linkname _countFinalize goforj.dev/sqlite/internal/engine/sqlpart7._countFinalize
func _countFinalize(tls *libc.TLS, context uintptr)

//go:linkname _countInverse goforj.dev/sqlite/internal/engine/sqlpart5._countInverse
func _countInverse(tls *libc.TLS, ctx uintptr, argc int32, argv uintptr)

//go:linkname _groupConcatStep goforj.dev/sqlite/internal/engine/sqlpart4._groupConcatStep
func _groupConcatStep(tls *libc.TLS, context uintptr, argc int32, argv uintptr)

//go:linkname _groupConcatFinalize goforj.dev/sqlite/internal/engine/sqlpart3._groupConcatFinalize
func _groupConcatFinalize(tls *libc.TLS, context uintptr)

//go:linkname _groupConcatValue goforj.dev/sqlite/internal/engine/sqlpart3._groupConcatValue
func _groupConcatValue(tls *libc.TLS, context uintptr)

//go:linkname _groupConcatInverse goforj.dev/sqlite/internal/engine/sqlpart3._groupConcatInverse
func _groupConcatInverse(tls *libc.TLS, context uintptr, argc int32, argv uintptr)

//go:linkname _ceilingFunc goforj.dev/sqlite/internal/engine/sqlpart3._ceilingFunc
func _ceilingFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr)

//go:linkname _logFunc goforj.dev/sqlite/internal/engine/sqlpart3._logFunc
func _logFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr)

//go:linkname _math1Func goforj.dev/sqlite/internal/engine/sqlpart3._math1Func
func _math1Func(tls *libc.TLS, context uintptr, argc int32, argv uintptr)

//go:linkname _math2Func goforj.dev/sqlite/internal/engine/sqlpart3._math2Func
func _math2Func(tls *libc.TLS, context uintptr, argc int32, argv uintptr)

//go:linkname _sqlite3VdbeMemSetDouble goforj.dev/sqlite/internal/engine/sqlbase._sqlite3VdbeMemSetDouble
func _sqlite3VdbeMemSetDouble(tls *libc.TLS, pMem uintptr, val float64)

//go:linkname _signFunc goforj.dev/sqlite/internal/engine/sqlpart3._signFunc
func _signFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr)

//go:linkname _fts5Mod goforj.dev/sqlite/internal/engine/sqlbase._fts5Mod
var _fts5Mod Tsqlite3_module

//go:linkname _fts5CreateMethod goforj.dev/sqlite/internal/engine/sqlpart9._fts5CreateMethod
func _fts5CreateMethod(tls *libc.TLS, db uintptr, pAux uintptr, argc int32, argv uintptr, ppVtab uintptr, pzErr uintptr) (r int32)

//go:linkname _fts5ConnectMethod goforj.dev/sqlite/internal/engine/sqlpart7._fts5ConnectMethod
func _fts5ConnectMethod(tls *libc.TLS, db uintptr, pAux uintptr, argc int32, argv uintptr, ppVtab uintptr, pzErr uintptr) (r int32)

//go:linkname _fts5BestIndexMethod goforj.dev/sqlite/internal/engine/sqlbase._fts5BestIndexMethod
func _fts5BestIndexMethod(tls *libc.TLS, pVTab uintptr, pInfo uintptr) (r int32)

//go:linkname _fts5FreeVtab goforj.dev/sqlite/internal/engine/sqlpart2._fts5FreeVtab
func _fts5FreeVtab(tls *libc.TLS, pTab uintptr)

//go:linkname _fts5DestroyMethod goforj.dev/sqlite/internal/engine/sqlpart2._fts5DestroyMethod
func _fts5DestroyMethod(tls *libc.TLS, pVtab uintptr) (r int32)

//go:linkname _fts5OpenMethod__ccgo_gp goforj.dev/sqlite/internal/engine/sqlpart10._fts5OpenMethod__ccgo_gp
func _fts5OpenMethod__ccgo_gp(tls *libc.TLS, pVTab uintptr, ppCsr unsafe.Pointer) (r int32)

//go:linkname _fts5CloseMethod goforj.dev/sqlite/internal/engine/sqlpart10._fts5CloseMethod
func _fts5CloseMethod(tls *libc.TLS, pCursor uintptr) (r int32)

//go:linkname _fts5FilterMethod goforj.dev/sqlite/internal/engine/sqlpart4._fts5FilterMethod
func _fts5FilterMethod(tls *libc.TLS, pCursor uintptr, idxNum int32, idxStr uintptr, nVal int32, apVal uintptr) (r int32)

//go:linkname _fts5NextMethod goforj.dev/sqlite/internal/engine/sqlpart10._fts5NextMethod
func _fts5NextMethod(tls *libc.TLS, pCursor uintptr) (r int32)

//go:linkname _fts5EofMethod goforj.dev/sqlite/internal/engine/sqlpart2._fts5EofMethod
func _fts5EofMethod(tls *libc.TLS, pCursor uintptr) (r int32)

//go:linkname _fts5ColumnMethod goforj.dev/sqlite/internal/engine/sqlpart4._fts5ColumnMethod
func _fts5ColumnMethod(tls *libc.TLS, pCursor uintptr, pCtx uintptr, iCol int32) (r int32)

//go:linkname _fts5RowidMethod goforj.dev/sqlite/internal/engine/sqlpart10._fts5RowidMethod
func _fts5RowidMethod(tls *libc.TLS, pCursor uintptr, pRowid uintptr) (r int32)

//go:linkname _fts5UpdateMethod goforj.dev/sqlite/internal/engine/sqlpart2._fts5UpdateMethod
func _fts5UpdateMethod(tls *libc.TLS, pVtab uintptr, nArg int32, apVal uintptr, pRowid uintptr) (r int32)

//go:linkname _fts5NewTransaction goforj.dev/sqlite/internal/engine/sqlpart10._fts5NewTransaction
func _fts5NewTransaction(tls *libc.TLS, pTab uintptr) (r int32)

//go:linkname _fts5SyncMethod goforj.dev/sqlite/internal/engine/sqlpart6._fts5SyncMethod
func _fts5SyncMethod(tls *libc.TLS, pVtab uintptr) (r int32)

//go:linkname _fts5RollbackMethod goforj.dev/sqlite/internal/engine/sqlpart2._fts5RollbackMethod
func _fts5RollbackMethod(tls *libc.TLS, pVtab uintptr) (r int32)

//go:linkname _fts5FindFunctionMethod goforj.dev/sqlite/internal/engine/sqlpart8._fts5FindFunctionMethod
func _fts5FindFunctionMethod(tls *libc.TLS, pVtab uintptr, nUnused int32, zName uintptr, __ccgo_fp_pxFunc uintptr, ppArg uintptr) (r int32)

//go:linkname _fts5RenameMethod goforj.dev/sqlite/internal/engine/sqlpart2._fts5RenameMethod
func _fts5RenameMethod(tls *libc.TLS, pVtab uintptr, zName uintptr) (r int32)

//go:linkname _fts5SavepointMethod goforj.dev/sqlite/internal/engine/sqlpart6._fts5SavepointMethod
func _fts5SavepointMethod(tls *libc.TLS, pVtab uintptr, iSavepoint int32) (r int32)

//go:linkname _fts5ReleaseMethod goforj.dev/sqlite/internal/engine/sqlpart2._fts5ReleaseMethod
func _fts5ReleaseMethod(tls *libc.TLS, pVtab uintptr, iSavepoint int32) (r int32)

//go:linkname _fts5RollbackToMethod goforj.dev/sqlite/internal/engine/sqlpart2._fts5RollbackToMethod
func _fts5RollbackToMethod(tls *libc.TLS, pVtab uintptr, iSavepoint int32) (r int32)

//go:linkname _fts5ShadowName goforj.dev/sqlite/internal/engine/sqlpart11._fts5ShadowName
func _fts5ShadowName(tls *libc.TLS, zName uintptr) (r int32)

//go:linkname _fts5IntegrityMethod goforj.dev/sqlite/internal/engine/sqlpart2._fts5IntegrityMethod
func _fts5IntegrityMethod(tls *libc.TLS, pVtab uintptr, zSchema uintptr, zTabname uintptr, isQuick int32, pzErr uintptr) (r int32)

//go:linkname _rbuvfs_io_methods1 goforj.dev/sqlite/internal/engine/sqlbase._rbuvfs_io_methods1
var _rbuvfs_io_methods1 Tsqlite3_io_methods

//go:linkname _rbuVfsClose goforj.dev/sqlite/internal/engine/sqlpart3._rbuVfsClose
func _rbuVfsClose(tls *libc.TLS, pFile uintptr) (r int32)

//go:linkname _rbuVfsRead goforj.dev/sqlite/internal/engine/sqlpart3._rbuVfsRead
func _rbuVfsRead(tls *libc.TLS, pFile uintptr, zBuf uintptr, iAmt int32, iOfst Tsqlite_int64) (r int32)

//go:linkname _rbuVfsWrite goforj.dev/sqlite/internal/engine/sqlpart3._rbuVfsWrite
func _rbuVfsWrite(tls *libc.TLS, pFile uintptr, zBuf uintptr, iAmt int32, iOfst Tsqlite_int64) (r int32)

//go:linkname _rbuVfsTruncate goforj.dev/sqlite/internal/engine/sqlpart3._rbuVfsTruncate
func _rbuVfsTruncate(tls *libc.TLS, pFile uintptr, size Tsqlite_int64) (r int32)

//go:linkname _rbuVfsSync goforj.dev/sqlite/internal/engine/sqlpart6._rbuVfsSync
func _rbuVfsSync(tls *libc.TLS, pFile uintptr, flags int32) (r int32)

//go:linkname _rbuVfsFileSize goforj.dev/sqlite/internal/engine/sqlpart8._rbuVfsFileSize
func _rbuVfsFileSize(tls *libc.TLS, pFile uintptr, pSize uintptr) (r int32)

//go:linkname _rbuVfsLock goforj.dev/sqlite/internal/engine/sqlpart9._rbuVfsLock
func _rbuVfsLock(tls *libc.TLS, pFile uintptr, eLock int32) (r int32)

//go:linkname _rbuVfsUnlock goforj.dev/sqlite/internal/engine/sqlpart7._rbuVfsUnlock
func _rbuVfsUnlock(tls *libc.TLS, pFile uintptr, eLock int32) (r int32)

//go:linkname _rbuVfsCheckReservedLock goforj.dev/sqlite/internal/engine/sqlpart6._rbuVfsCheckReservedLock
func _rbuVfsCheckReservedLock(tls *libc.TLS, pFile uintptr, pResOut uintptr) (r int32)

//go:linkname _rbuVfsFileControl goforj.dev/sqlite/internal/engine/sqlpart8._rbuVfsFileControl
func _rbuVfsFileControl(tls *libc.TLS, pFile uintptr, op int32, pArg uintptr) (r int32)

//go:linkname _rbuVfsSectorSize goforj.dev/sqlite/internal/engine/sqlpart2._rbuVfsSectorSize
func _rbuVfsSectorSize(tls *libc.TLS, pFile uintptr) (r int32)

//go:linkname _rbuVfsDeviceCharacteristics goforj.dev/sqlite/internal/engine/sqlpart1._rbuVfsDeviceCharacteristics
func _rbuVfsDeviceCharacteristics(tls *libc.TLS, pFile uintptr) (r int32)

//go:linkname _rbuvfs_io_methods goforj.dev/sqlite/internal/engine/sqlbase._rbuvfs_io_methods
var _rbuvfs_io_methods Tsqlite3_io_methods

//go:linkname _rbuVfsShmMap goforj.dev/sqlite/internal/engine/sqlpart7._rbuVfsShmMap
func _rbuVfsShmMap(tls *libc.TLS, pFile uintptr, iRegion int32, szRegion int32, isWrite int32, pp uintptr) (r int32)

//go:linkname _rbuVfsShmLock goforj.dev/sqlite/internal/engine/sqlpart4._rbuVfsShmLock
func _rbuVfsShmLock(tls *libc.TLS, pFile uintptr, ofst int32, n int32, flags int32) (r int32)

//go:linkname _rbuVfsShmBarrier goforj.dev/sqlite/internal/engine/sqlpart3._rbuVfsShmBarrier
func _rbuVfsShmBarrier(tls *libc.TLS, pFile uintptr)

//go:linkname _rbuVfsShmUnmap goforj.dev/sqlite/internal/engine/sqlpart3._rbuVfsShmUnmap
func _rbuVfsShmUnmap(tls *libc.TLS, pFile uintptr, delFlag int32) (r int32)

//go:linkname _aWindowFuncs goforj.dev/sqlite/internal/engine/sqlbase._aWindowFuncs
var _aWindowFuncs [15]TFuncDef

//go:linkname _row_numberStepFunc goforj.dev/sqlite/internal/engine/sqlpart7._row_numberStepFunc
func _row_numberStepFunc(tls *libc.TLS, pCtx uintptr, nArg int32, apArg uintptr)

//go:linkname _row_numberValueFunc goforj.dev/sqlite/internal/engine/sqlpart6._row_numberValueFunc
func _row_numberValueFunc(tls *libc.TLS, pCtx uintptr)

//go:linkname _dense_rankStepFunc goforj.dev/sqlite/internal/engine/sqlpart7._dense_rankStepFunc
func _dense_rankStepFunc(tls *libc.TLS, pCtx uintptr, nArg int32, apArg uintptr)

//go:linkname _dense_rankValueFunc goforj.dev/sqlite/internal/engine/sqlpart5._dense_rankValueFunc
func _dense_rankValueFunc(tls *libc.TLS, pCtx uintptr)

//go:linkname _rankStepFunc goforj.dev/sqlite/internal/engine/sqlpart9._rankStepFunc
func _rankStepFunc(tls *libc.TLS, pCtx uintptr, nArg int32, apArg uintptr)

//go:linkname _rankValueFunc goforj.dev/sqlite/internal/engine/sqlpart5._rankValueFunc
func _rankValueFunc(tls *libc.TLS, pCtx uintptr)

//go:linkname _percent_rankStepFunc goforj.dev/sqlite/internal/engine/sqlpart3._percent_rankStepFunc
func _percent_rankStepFunc(tls *libc.TLS, pCtx uintptr, nArg int32, apArg uintptr)

//go:linkname _percent_rankValueFunc goforj.dev/sqlite/internal/engine/sqlpart9._percent_rankValueFunc
func _percent_rankValueFunc(tls *libc.TLS, pCtx uintptr)

//go:linkname _percent_rankInvFunc goforj.dev/sqlite/internal/engine/sqlpart3._percent_rankInvFunc
func _percent_rankInvFunc(tls *libc.TLS, pCtx uintptr, nArg int32, apArg uintptr)

//go:linkname _cume_distStepFunc goforj.dev/sqlite/internal/engine/sqlpart4._cume_distStepFunc
func _cume_distStepFunc(tls *libc.TLS, pCtx uintptr, nArg int32, apArg uintptr)

//go:linkname _cume_distValueFunc goforj.dev/sqlite/internal/engine/sqlpart3._cume_distValueFunc
func _cume_distValueFunc(tls *libc.TLS, pCtx uintptr)

//go:linkname _cume_distInvFunc goforj.dev/sqlite/internal/engine/sqlpart11._cume_distInvFunc
func _cume_distInvFunc(tls *libc.TLS, pCtx uintptr, nArg int32, apArg uintptr)

//go:linkname _ntileStepFunc goforj.dev/sqlite/internal/engine/sqlpart4._ntileStepFunc
func _ntileStepFunc(tls *libc.TLS, pCtx uintptr, nArg int32, apArg uintptr)

//go:linkname _ntileValueFunc goforj.dev/sqlite/internal/engine/sqlpart7._ntileValueFunc
func _ntileValueFunc(tls *libc.TLS, pCtx uintptr)

//go:linkname _ntileInvFunc goforj.dev/sqlite/internal/engine/sqlpart4._ntileInvFunc
func _ntileInvFunc(tls *libc.TLS, pCtx uintptr, nArg int32, apArg uintptr)

//go:linkname _last_valueStepFunc goforj.dev/sqlite/internal/engine/sqlpart8._last_valueStepFunc
func _last_valueStepFunc(tls *libc.TLS, pCtx uintptr, nArg int32, apArg uintptr)

//go:linkname _last_valueFinalizeFunc goforj.dev/sqlite/internal/engine/sqlpart8._last_valueFinalizeFunc
func _last_valueFinalizeFunc(tls *libc.TLS, pCtx uintptr)

//go:linkname _last_valueValueFunc goforj.dev/sqlite/internal/engine/sqlpart11._last_valueValueFunc
func _last_valueValueFunc(tls *libc.TLS, pCtx uintptr)

//go:linkname _last_valueInvFunc goforj.dev/sqlite/internal/engine/sqlpart8._last_valueInvFunc
func _last_valueInvFunc(tls *libc.TLS, pCtx uintptr, nArg int32, apArg uintptr)

//go:linkname _nth_valueStepFunc goforj.dev/sqlite/internal/engine/sqlpart8._nth_valueStepFunc
func _nth_valueStepFunc(tls *libc.TLS, pCtx uintptr, nArg int32, apArg uintptr)

//go:linkname _nth_valueFinalizeFunc goforj.dev/sqlite/internal/engine/sqlpart8._nth_valueFinalizeFunc
func _nth_valueFinalizeFunc(tls *libc.TLS, pCtx uintptr)

//go:linkname _first_valueStepFunc goforj.dev/sqlite/internal/engine/sqlpart8._first_valueStepFunc
func _first_valueStepFunc(tls *libc.TLS, pCtx uintptr, nArg int32, apArg uintptr)

//go:linkname _first_valueFinalizeFunc goforj.dev/sqlite/internal/engine/sqlpart8._first_valueFinalizeFunc
func _first_valueFinalizeFunc(tls *libc.TLS, pCtx uintptr)

//go:linkname _rtreeModule goforj.dev/sqlite/internal/engine/sqlbase._rtreeModule
var _rtreeModule Tsqlite3_module

//go:linkname _rtreeCreate goforj.dev/sqlite/internal/engine/sqlpart5._rtreeCreate
func _rtreeCreate(tls *libc.TLS, db uintptr, pAux uintptr, argc int32, argv uintptr, ppVtab uintptr, pzErr uintptr) (r int32)

//go:linkname _rtreeConnect goforj.dev/sqlite/internal/engine/sqlpart5._rtreeConnect
func _rtreeConnect(tls *libc.TLS, db uintptr, pAux uintptr, argc int32, argv uintptr, ppVtab uintptr, pzErr uintptr) (r int32)

//go:linkname _rtreeBestIndex goforj.dev/sqlite/internal/engine/sqlpart6._rtreeBestIndex
func _rtreeBestIndex(tls *libc.TLS, tab uintptr, pIdxInfo uintptr) (r int32)

//go:linkname _rtreeRelease goforj.dev/sqlite/internal/engine/sqlpart6._rtreeRelease
func _rtreeRelease(tls *libc.TLS, pRtree uintptr)

//go:linkname _rtreeDestroy goforj.dev/sqlite/internal/engine/sqlpart6._rtreeDestroy
func _rtreeDestroy(tls *libc.TLS, pVtab uintptr) (r int32)

//go:linkname _rtreeOpen goforj.dev/sqlite/internal/engine/sqlpart3._rtreeOpen
func _rtreeOpen(tls *libc.TLS, pVTab uintptr, ppCursor uintptr) (r int32)

//go:linkname _rtreeClose goforj.dev/sqlite/internal/engine/sqlpart6._rtreeClose
func _rtreeClose(tls *libc.TLS, cur uintptr) (r int32)

//go:linkname _rtreeFilter goforj.dev/sqlite/internal/engine/sqlpart6._rtreeFilter
func _rtreeFilter(tls *libc.TLS, pVtabCursor uintptr, idxNum int32, idxStr uintptr, argc int32, argv uintptr) (r int32)

//go:linkname _rtreeNext goforj.dev/sqlite/internal/engine/sqlpart6._rtreeNext
func _rtreeNext(tls *libc.TLS, pVtabCursor uintptr) (r int32)

//go:linkname _rtreeEof goforj.dev/sqlite/internal/engine/sqlpart3._rtreeEof
func _rtreeEof(tls *libc.TLS, cur uintptr) (r int32)

//go:linkname _rtreeColumn goforj.dev/sqlite/internal/engine/sqlpart6._rtreeColumn
func _rtreeColumn(tls *libc.TLS, cur uintptr, ctx uintptr, i int32) (r int32)

//go:linkname _rtreeRowid goforj.dev/sqlite/internal/engine/sqlpart6._rtreeRowid
func _rtreeRowid(tls *libc.TLS, pVtabCursor uintptr, pRowid uintptr) (r int32)

//go:linkname _rtreeUpdate goforj.dev/sqlite/internal/engine/sqlpart6._rtreeUpdate
func _rtreeUpdate(tls *libc.TLS, pVtab uintptr, nData int32, aData uintptr, pRowid uintptr) (r int32)

//go:linkname _rtreeBeginTransaction goforj.dev/sqlite/internal/engine/sqlpart7._rtreeBeginTransaction
func _rtreeBeginTransaction(tls *libc.TLS, pVtab uintptr) (r int32)

//go:linkname _rtreeEndTransaction goforj.dev/sqlite/internal/engine/sqlpart7._rtreeEndTransaction
func _rtreeEndTransaction(tls *libc.TLS, pVtab uintptr) (r int32)

//go:linkname _rtreeRename goforj.dev/sqlite/internal/engine/sqlpart3._rtreeRename
func _rtreeRename(tls *libc.TLS, pVtab uintptr, zNewName uintptr) (r int32)

//go:linkname _rtreeSavepoint goforj.dev/sqlite/internal/engine/sqlpart6._rtreeSavepoint
func _rtreeSavepoint(tls *libc.TLS, pVtab uintptr, iSavepoint int32) (r int32)

//go:linkname _rtreeShadowName goforj.dev/sqlite/internal/engine/sqlpart6._rtreeShadowName
func _rtreeShadowName(tls *libc.TLS, zName uintptr) (r int32)

//go:linkname _rtreeIntegrity goforj.dev/sqlite/internal/engine/sqlpart6._rtreeIntegrity
func _rtreeIntegrity(tls *libc.TLS, pVtab uintptr, zSchema uintptr, zName uintptr, isQuick int32, pzErr uintptr) (r int32)

//go:linkname _MemJournalMethods goforj.dev/sqlite/internal/engine/sqlbase._MemJournalMethods
var _MemJournalMethods Tsqlite3_io_methods

//go:linkname _memjrnlClose goforj.dev/sqlite/internal/engine/sqlpart6._memjrnlClose
func _memjrnlClose(tls *libc.TLS, pJfd uintptr) (r int32)

//go:linkname _memjrnlRead goforj.dev/sqlite/internal/engine/sqlpart2._memjrnlRead
func _memjrnlRead(tls *libc.TLS, pJfd uintptr, zBuf uintptr, iAmt int32, iOfst Tsqlite_int64) (r int32)

//go:linkname _memjrnlWrite goforj.dev/sqlite/internal/engine/sqlpart6._memjrnlWrite
func _memjrnlWrite(tls *libc.TLS, pJfd uintptr, zBuf uintptr, iAmt int32, iOfst Tsqlite_int64) (r int32)

//go:linkname _memjrnlTruncate goforj.dev/sqlite/internal/engine/sqlpart6._memjrnlTruncate
func _memjrnlTruncate(tls *libc.TLS, pJfd uintptr, size Tsqlite_int64) (r int32)

//go:linkname _memjrnlFileSize goforj.dev/sqlite/internal/engine/sqlpart6._memjrnlFileSize
func _memjrnlFileSize(tls *libc.TLS, pJfd uintptr, pSize uintptr) (r int32)

//go:linkname _defaultMethods1 goforj.dev/sqlite/internal/engine/sqlbase._defaultMethods1
var _defaultMethods1 Tsqlite3_pcache_methods2

//go:linkname _pcache1Init goforj.dev/sqlite/internal/engine/sqlpart5._pcache1Init
func _pcache1Init(tls *libc.TLS, NotUsed uintptr) (r int32)

//go:linkname _pcache1_g goforj.dev/sqlite/internal/engine/sqlbase._pcache1_g
var _pcache1_g TPCacheGlobal

//go:linkname _pcache1Create goforj.dev/sqlite/internal/engine/sqlpart8._pcache1Create
func _pcache1Create(tls *libc.TLS, szPage int32, szExtra int32, bPurgeable int32) (r uintptr)

//go:linkname _pcache1Cachesize goforj.dev/sqlite/internal/engine/sqlpart8._pcache1Cachesize
func _pcache1Cachesize(tls *libc.TLS, p uintptr, nMax int32)

//go:linkname _pcache1Pagecount goforj.dev/sqlite/internal/engine/sqlpart5._pcache1Pagecount
func _pcache1Pagecount(tls *libc.TLS, p uintptr) (r int32)

//go:linkname _pcache1Fetch goforj.dev/sqlite/internal/engine/sqlpart8._pcache1Fetch
func _pcache1Fetch(tls *libc.TLS, p uintptr, iKey uint32, createFlag int32) (r uintptr)

//go:linkname _pcache1Unpin goforj.dev/sqlite/internal/engine/sqlpart6._pcache1Unpin
func _pcache1Unpin(tls *libc.TLS, p uintptr, pPg uintptr, reuseUnlikely int32)

//go:linkname _pcache1Rekey goforj.dev/sqlite/internal/engine/sqlpart9._pcache1Rekey
func _pcache1Rekey(tls *libc.TLS, p uintptr, pPg uintptr, iOld uint32, iNew uint32)

//go:linkname _pcache1Truncate goforj.dev/sqlite/internal/engine/sqlpart8._pcache1Truncate
func _pcache1Truncate(tls *libc.TLS, p uintptr, iLimit uint32)

//go:linkname _pcache1Destroy goforj.dev/sqlite/internal/engine/sqlpart8._pcache1Destroy
func _pcache1Destroy(tls *libc.TLS, p uintptr)

//go:linkname _pcache1Shrink goforj.dev/sqlite/internal/engine/sqlpart8._pcache1Shrink
func _pcache1Shrink(tls *libc.TLS, p uintptr)

//go:linkname _dbstat_module goforj.dev/sqlite/internal/engine/sqlbase._dbstat_module
var _dbstat_module Tsqlite3_module

//go:linkname _statConnect goforj.dev/sqlite/internal/engine/sqlpart5._statConnect
func _statConnect(tls *libc.TLS, db uintptr, pAux uintptr, argc int32, argv uintptr, ppVtab uintptr, pzErr uintptr) (r int32)

//go:linkname _statBestIndex goforj.dev/sqlite/internal/engine/sqlpart4._statBestIndex
func _statBestIndex(tls *libc.TLS, tab uintptr, pIdxInfo uintptr) (r int32)

//go:linkname _statOpen goforj.dev/sqlite/internal/engine/sqlpart7._statOpen
func _statOpen(tls *libc.TLS, pVTab uintptr, ppCursor uintptr) (r int32)

//go:linkname _statClose goforj.dev/sqlite/internal/engine/sqlpart5._statClose
func _statClose(tls *libc.TLS, pCursor uintptr) (r int32)

//go:linkname _statEof goforj.dev/sqlite/internal/engine/sqlpart6._statEof
func _statEof(tls *libc.TLS, pCursor uintptr) (r int32)

//go:linkname _statColumn goforj.dev/sqlite/internal/engine/sqlpart5._statColumn
func _statColumn(tls *libc.TLS, pCursor uintptr, ctx uintptr, i int32) (r int32)

//go:linkname _statRowid goforj.dev/sqlite/internal/engine/sqlpart5._statRowid
func _statRowid(tls *libc.TLS, pCursor uintptr, pRowid uintptr) (r int32)

//go:linkname _aDateTimeFuncs goforj.dev/sqlite/internal/engine/sqlbase._aDateTimeFuncs
var _aDateTimeFuncs [10]TFuncDef

//go:linkname _juliandayFunc goforj.dev/sqlite/internal/engine/sqlpart3._juliandayFunc
func _juliandayFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr)

//go:linkname _unixepochFunc goforj.dev/sqlite/internal/engine/sqlpart3._unixepochFunc
func _unixepochFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr)

//go:linkname _dateFunc goforj.dev/sqlite/internal/engine/sqlpart3._dateFunc
func _dateFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr)

//go:linkname _timeFunc goforj.dev/sqlite/internal/engine/sqlpart3._timeFunc
func _timeFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr)

//go:linkname _datetimeFunc goforj.dev/sqlite/internal/engine/sqlpart3._datetimeFunc
func _datetimeFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr)

//go:linkname _strftimeFunc goforj.dev/sqlite/internal/engine/sqlbase._strftimeFunc
func _strftimeFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr)

//go:linkname _timediffFunc goforj.dev/sqlite/internal/engine/sqlpart3._timediffFunc
func _timediffFunc(tls *libc.TLS, context uintptr, NotUsed1 int32, argv uintptr)

//go:linkname _pragmaVtabModule goforj.dev/sqlite/internal/engine/sqlbase._pragmaVtabModule
var _pragmaVtabModule Tsqlite3_module

//go:linkname _pragmaVtabConnect goforj.dev/sqlite/internal/engine/sqlpart8._pragmaVtabConnect
func _pragmaVtabConnect(tls *libc.TLS, db uintptr, pAux uintptr, argc int32, argv uintptr, ppVtab uintptr, pzErr uintptr) (r int32)

//go:linkname _pragmaVtabBestIndex goforj.dev/sqlite/internal/engine/sqlpart9._pragmaVtabBestIndex
func _pragmaVtabBestIndex(tls *libc.TLS, tab uintptr, pIdxInfo uintptr) (r int32)

//go:linkname _pragmaVtabOpen goforj.dev/sqlite/internal/engine/sqlpart3._pragmaVtabOpen
func _pragmaVtabOpen(tls *libc.TLS, pVtab uintptr, ppCursor uintptr) (r int32)

//go:linkname _pragmaVtabCursorClear goforj.dev/sqlite/internal/engine/sqlpart8._pragmaVtabCursorClear
func _pragmaVtabCursorClear(tls *libc.TLS, pCsr uintptr)

//go:linkname _pragmaVtabFilter goforj.dev/sqlite/internal/engine/sqlpart8._pragmaVtabFilter
func _pragmaVtabFilter(tls *libc.TLS, pVtabCursor uintptr, idxNum int32, idxStr uintptr, argc int32, argv uintptr) (r int32)

//go:linkname _pragmaVtabNext goforj.dev/sqlite/internal/engine/sqlpart8._pragmaVtabNext
func _pragmaVtabNext(tls *libc.TLS, pVtabCursor uintptr) (r int32)

//go:linkname _pragmaVtabEof goforj.dev/sqlite/internal/engine/sqlpart4._pragmaVtabEof
func _pragmaVtabEof(tls *libc.TLS, pVtabCursor uintptr) (r int32)

//go:linkname _pragmaVtabColumn goforj.dev/sqlite/internal/engine/sqlpart8._pragmaVtabColumn
func _pragmaVtabColumn(tls *libc.TLS, pVtabCursor uintptr, ctx uintptr, i int32) (r int32)

//go:linkname _pragmaVtabRowid goforj.dev/sqlite/internal/engine/sqlpart6._pragmaVtabRowid
func _pragmaVtabRowid(tls *libc.TLS, pVtabCursor uintptr, p uintptr) (r int32)

//go:linkname _geopolyModule goforj.dev/sqlite/internal/engine/sqlbase._geopolyModule
var _geopolyModule Tsqlite3_module

//go:linkname _geopolyCreate goforj.dev/sqlite/internal/engine/sqlpart5._geopolyCreate
func _geopolyCreate(tls *libc.TLS, db uintptr, pAux uintptr, argc int32, argv uintptr, ppVtab uintptr, pzErr uintptr) (r int32)

//go:linkname _geopolyConnect goforj.dev/sqlite/internal/engine/sqlpart5._geopolyConnect
func _geopolyConnect(tls *libc.TLS, db uintptr, pAux uintptr, argc int32, argv uintptr, ppVtab uintptr, pzErr uintptr) (r int32)

//go:linkname _geopolyBestIndex goforj.dev/sqlite/internal/engine/sqlpart3._geopolyBestIndex
func _geopolyBestIndex(tls *libc.TLS, tab uintptr, pIdxInfo uintptr) (r int32)

//go:linkname _geopolyFilter goforj.dev/sqlite/internal/engine/sqlpart6._geopolyFilter
func _geopolyFilter(tls *libc.TLS, pVtabCursor uintptr, idxNum int32, idxStr uintptr, argc int32, argv uintptr) (r int32)

//go:linkname _geopolyColumn goforj.dev/sqlite/internal/engine/sqlpart6._geopolyColumn
func _geopolyColumn(tls *libc.TLS, cur uintptr, ctx uintptr, i int32) (r int32)

//go:linkname _geopolyUpdate goforj.dev/sqlite/internal/engine/sqlpart6._geopolyUpdate
func _geopolyUpdate(tls *libc.TLS, pVtab uintptr, nData int32, aData uintptr, pRowid uintptr) (r int32)

//go:linkname _geopolyFindFunction goforj.dev/sqlite/internal/engine/sqlpart2._geopolyFindFunction
func _geopolyFindFunction(tls *libc.TLS, pVtab uintptr, nArg int32, zName uintptr, __ccgo_fp_pxFunc uintptr, ppArg uintptr) (r int32)

//go:linkname _dbpage_module goforj.dev/sqlite/internal/engine/sqlbase._dbpage_module
var _dbpage_module Tsqlite3_module

//go:linkname _dbpageConnect goforj.dev/sqlite/internal/engine/sqlpart2._dbpageConnect
func _dbpageConnect(tls *libc.TLS, db uintptr, pAux uintptr, argc int32, argv uintptr, ppVtab uintptr, pzErr uintptr) (r int32)

//go:linkname _dbpageBestIndex goforj.dev/sqlite/internal/engine/sqlpart4._dbpageBestIndex
func _dbpageBestIndex(tls *libc.TLS, tab uintptr, pIdxInfo uintptr) (r int32)

//go:linkname _dbpageOpen goforj.dev/sqlite/internal/engine/sqlpart2._dbpageOpen
func _dbpageOpen(tls *libc.TLS, pVTab uintptr, ppCursor uintptr) (r int32)

//go:linkname _dbpageClose goforj.dev/sqlite/internal/engine/sqlpart10._dbpageClose
func _dbpageClose(tls *libc.TLS, pCursor uintptr) (r int32)

//go:linkname _dbpageFilter goforj.dev/sqlite/internal/engine/sqlpart8._dbpageFilter
func _dbpageFilter(tls *libc.TLS, pCursor uintptr, idxNum int32, idxStr uintptr, argc int32, argv uintptr) (r int32)

//go:linkname _dbpageNext goforj.dev/sqlite/internal/engine/sqlpart5._dbpageNext
func _dbpageNext(tls *libc.TLS, pCursor uintptr) (r int32)

//go:linkname _dbpageEof goforj.dev/sqlite/internal/engine/sqlpart11._dbpageEof
func _dbpageEof(tls *libc.TLS, pCursor uintptr) (r int32)

//go:linkname _dbpageColumn goforj.dev/sqlite/internal/engine/sqlpart3._dbpageColumn
func _dbpageColumn(tls *libc.TLS, pCursor uintptr, ctx uintptr, i int32) (r int32)

//go:linkname _dbpageRowid goforj.dev/sqlite/internal/engine/sqlpart9._dbpageRowid
func _dbpageRowid(tls *libc.TLS, pCursor uintptr, pRowid uintptr) (r int32)

//go:linkname _dbpageBegin goforj.dev/sqlite/internal/engine/sqlpart5._dbpageBegin
func _dbpageBegin(tls *libc.TLS, pVtab uintptr) (r int32)

//go:linkname _dbpageSync goforj.dev/sqlite/internal/engine/sqlpart4._dbpageSync
func _dbpageSync(tls *libc.TLS, pVtab uintptr) (r int32)

//go:linkname _dbpageRollbackTo goforj.dev/sqlite/internal/engine/sqlpart1._dbpageRollbackTo
func _dbpageRollbackTo(tls *libc.TLS, pVtab uintptr, notUsed1 int32) (r int32)

//go:linkname _aJsonFunc goforj.dev/sqlite/internal/engine/sqlbase._aJsonFunc
var _aJsonFunc [36]TFuncDef

//go:linkname _jsonRemoveFunc goforj.dev/sqlite/internal/engine/sqlpart11._jsonRemoveFunc
func _jsonRemoveFunc(tls *libc.TLS, ctx uintptr, argc int32, argv uintptr)

//go:linkname _jsonArrayFunc goforj.dev/sqlite/internal/engine/sqlpart11._jsonArrayFunc
func _jsonArrayFunc(tls *libc.TLS, ctx uintptr, argc int32, argv uintptr)

//go:linkname _jsonSetFunc goforj.dev/sqlite/internal/engine/sqlpart3._jsonSetFunc
func _jsonSetFunc(tls *libc.TLS, ctx uintptr, argc int32, argv uintptr)

//go:linkname _jsonArrayLengthFunc goforj.dev/sqlite/internal/engine/sqlpart11._jsonArrayLengthFunc
func _jsonArrayLengthFunc(tls *libc.TLS, ctx uintptr, argc int32, argv uintptr)

//go:linkname _jsonErrorFunc goforj.dev/sqlite/internal/engine/sqlpart11._jsonErrorFunc
func _jsonErrorFunc(tls *libc.TLS, ctx uintptr, argc int32, argv uintptr)

//go:linkname _jsonExtractFunc goforj.dev/sqlite/internal/engine/sqlpart11._jsonExtractFunc
func _jsonExtractFunc(tls *libc.TLS, ctx uintptr, argc int32, argv uintptr)

//go:linkname _jsonObjectFunc goforj.dev/sqlite/internal/engine/sqlpart11._jsonObjectFunc
func _jsonObjectFunc(tls *libc.TLS, ctx uintptr, argc int32, argv uintptr)

//go:linkname _jsonPatchFunc goforj.dev/sqlite/internal/engine/sqlpart11._jsonPatchFunc
func _jsonPatchFunc(tls *libc.TLS, ctx uintptr, argc int32, argv uintptr)

//go:linkname _jsonPrettyFunc goforj.dev/sqlite/internal/engine/sqlpart11._jsonPrettyFunc
func _jsonPrettyFunc(tls *libc.TLS, ctx uintptr, argc int32, argv uintptr)

//go:linkname _jsonQuoteFunc goforj.dev/sqlite/internal/engine/sqlpart6._jsonQuoteFunc
func _jsonQuoteFunc(tls *libc.TLS, ctx uintptr, argc int32, argv uintptr)

//go:linkname _jsonReplaceFunc goforj.dev/sqlite/internal/engine/sqlpart3._jsonReplaceFunc
func _jsonReplaceFunc(tls *libc.TLS, ctx uintptr, argc int32, argv uintptr)

//go:linkname _jsonTypeFunc goforj.dev/sqlite/internal/engine/sqlpart3._jsonTypeFunc
func _jsonTypeFunc(tls *libc.TLS, ctx uintptr, argc int32, argv uintptr)

//go:linkname _jsonValidFunc goforj.dev/sqlite/internal/engine/sqlpart11._jsonValidFunc
func _jsonValidFunc(tls *libc.TLS, ctx uintptr, argc int32, argv uintptr)

//go:linkname _jsonArrayStep goforj.dev/sqlite/internal/engine/sqlpart6._jsonArrayStep
func _jsonArrayStep(tls *libc.TLS, ctx uintptr, argc int32, argv uintptr)

//go:linkname _jsonArrayCompute goforj.dev/sqlite/internal/engine/sqlpart11._jsonArrayCompute
func _jsonArrayCompute(tls *libc.TLS, ctx uintptr, isFinal int32)

//go:linkname _jsonGroupInverse goforj.dev/sqlite/internal/engine/sqlpart3._jsonGroupInverse
func _jsonGroupInverse(tls *libc.TLS, ctx uintptr, argc int32, argv uintptr)

//go:linkname _jsonObjectStep goforj.dev/sqlite/internal/engine/sqlpart6._jsonObjectStep
func _jsonObjectStep(tls *libc.TLS, ctx uintptr, argc int32, argv uintptr)

//go:linkname _jsonObjectCompute goforj.dev/sqlite/internal/engine/sqlpart11._jsonObjectCompute
func _jsonObjectCompute(tls *libc.TLS, ctx uintptr, isFinal int32)

//go:linkname _statInitFuncdef goforj.dev/sqlite/internal/engine/sqlbase._statInitFuncdef
var _statInitFuncdef TFuncDef

//go:linkname _statInit goforj.dev/sqlite/internal/engine/sqlpart3._statInit
func _statInit(tls *libc.TLS, context uintptr, argc int32, argv uintptr)

//go:linkname _memdb_io_methods goforj.dev/sqlite/internal/engine/sqlbase._memdb_io_methods
var _memdb_io_methods Tsqlite3_io_methods

//go:linkname _memdbClose goforj.dev/sqlite/internal/engine/sqlpart8._memdbClose
func _memdbClose(tls *libc.TLS, pFile uintptr) (r int32)

//go:linkname _memdbRead goforj.dev/sqlite/internal/engine/sqlpart8._memdbRead
func _memdbRead(tls *libc.TLS, pFile uintptr, zBuf uintptr, iAmt int32, iOfst Tsqlite_int64) (r int32)

//go:linkname _memdbWrite goforj.dev/sqlite/internal/engine/sqlpart8._memdbWrite
func _memdbWrite(tls *libc.TLS, pFile uintptr, z uintptr, iAmt int32, iOfst Tsqlite_int64) (r int32)

//go:linkname _memdbTruncate goforj.dev/sqlite/internal/engine/sqlpart8._memdbTruncate
func _memdbTruncate(tls *libc.TLS, pFile uintptr, size Tsqlite_int64) (r int32)

//go:linkname _memdbFileSize goforj.dev/sqlite/internal/engine/sqlpart8._memdbFileSize
func _memdbFileSize(tls *libc.TLS, pFile uintptr, pSize uintptr) (r int32)

//go:linkname _memdbLock goforj.dev/sqlite/internal/engine/sqlpart8._memdbLock
func _memdbLock(tls *libc.TLS, pFile uintptr, eLock int32) (r int32)

//go:linkname _memdbUnlock goforj.dev/sqlite/internal/engine/sqlpart8._memdbUnlock
func _memdbUnlock(tls *libc.TLS, pFile uintptr, eLock int32) (r int32)

//go:linkname _memdbFileControl goforj.dev/sqlite/internal/engine/sqlpart8._memdbFileControl
func _memdbFileControl(tls *libc.TLS, pFile uintptr, op int32, pArg uintptr) (r int32)

//go:linkname _memdbFetch goforj.dev/sqlite/internal/engine/sqlpart8._memdbFetch
func _memdbFetch(tls *libc.TLS, pFile uintptr, iOfst Tsqlite3_int64, iAmt int32, pp uintptr) (r int32)

//go:linkname _memdbUnfetch goforj.dev/sqlite/internal/engine/sqlpart8._memdbUnfetch
func _memdbUnfetch(tls *libc.TLS, pFile uintptr, iOfst Tsqlite3_int64, pPage uintptr) (r int32)

//go:linkname _fts5Vocab goforj.dev/sqlite/internal/engine/sqlbase._fts5Vocab
var _fts5Vocab Tsqlite3_module

//go:linkname _fts5VocabCreateMethod goforj.dev/sqlite/internal/engine/sqlpart6._fts5VocabCreateMethod
func _fts5VocabCreateMethod(tls *libc.TLS, db uintptr, pAux uintptr, argc int32, argv uintptr, ppVtab uintptr, pzErr uintptr) (r int32)

//go:linkname _fts5VocabConnectMethod goforj.dev/sqlite/internal/engine/sqlpart11._fts5VocabConnectMethod
func _fts5VocabConnectMethod(tls *libc.TLS, db uintptr, pAux uintptr, argc int32, argv uintptr, ppVtab uintptr, pzErr uintptr) (r int32)

//go:linkname _fts5VocabBestIndexMethod goforj.dev/sqlite/internal/engine/sqlpart7._fts5VocabBestIndexMethod
func _fts5VocabBestIndexMethod(tls *libc.TLS, pUnused uintptr, pInfo uintptr) (r int32)

//go:linkname _fts5VocabOpenMethod goforj.dev/sqlite/internal/engine/sqlpart8._fts5VocabOpenMethod
func _fts5VocabOpenMethod(tls *libc.TLS, pVTab uintptr, ppCsr uintptr) (r int32)

//go:linkname _fts5VocabCloseMethod goforj.dev/sqlite/internal/engine/sqlpart10._fts5VocabCloseMethod
func _fts5VocabCloseMethod(tls *libc.TLS, pCursor uintptr) (r int32)

//go:linkname _fts5VocabFilterMethod goforj.dev/sqlite/internal/engine/sqlpart10._fts5VocabFilterMethod
func _fts5VocabFilterMethod(tls *libc.TLS, pCursor uintptr, idxNum int32, zUnused uintptr, nUnused int32, apVal uintptr) (r int32)

//go:linkname _fts5VocabNextMethod goforj.dev/sqlite/internal/engine/sqlpart9._fts5VocabNextMethod
func _fts5VocabNextMethod(tls *libc.TLS, pCursor uintptr) (r int32)

//go:linkname _fts5VocabColumnMethod goforj.dev/sqlite/internal/engine/sqlpart3._fts5VocabColumnMethod
func _fts5VocabColumnMethod(tls *libc.TLS, pCursor uintptr, pCtx uintptr, iCol int32) (r int32)

//go:linkname _fts5VocabRowidMethod goforj.dev/sqlite/internal/engine/sqlpart11._fts5VocabRowidMethod
func _fts5VocabRowidMethod(tls *libc.TLS, pCursor uintptr, pRowid uintptr) (r int32)

//go:linkname _sqlite3BuiltinExtensions goforj.dev/sqlite/internal/engine/sqlbase._sqlite3BuiltinExtensions
var _sqlite3BuiltinExtensions [5]uintptr

//go:linkname _fts5Init goforj.dev/sqlite/internal/engine/sqlpart6._fts5Init
func _fts5Init(tls *libc.TLS, db uintptr) (r int32)

//go:linkname _sqlite3RtreeInit goforj.dev/sqlite/internal/engine/sqlpart6._sqlite3RtreeInit
func _sqlite3RtreeInit(tls *libc.TLS, db uintptr) (r int32)

//go:linkname _createModule goforj.dev/sqlite/internal/engine/sqlpart7._createModule
func _createModule(tls *libc.TLS, db uintptr, zName uintptr, pModule uintptr, pAux uintptr, __ccgo_fp_xDestroy uintptr) (r int32)

//go:linkname callback_sqlite3WalDefaultHook goforj.dev/sqlite/internal/engine/sqlpart4.callback_sqlite3WalDefaultHook
func callback_sqlite3WalDefaultHook() func(tls *libc.TLS, pClientData uintptr, db uintptr, zDb uintptr, nFrame int32) (r int32)

//go:linkname callback_sqlite3RowSetClear goforj.dev/sqlite/internal/engine/sqlpart3.callback_sqlite3RowSetClear
func callback_sqlite3RowSetClear() func(tls *libc.TLS, pArg uintptr)

//go:linkname callback_geopolyOverlapFunc goforj.dev/sqlite/internal/engine/sqlpart2.callback_geopolyOverlapFunc
func callback_geopolyOverlapFunc() func(tls *libc.TLS, context uintptr, argc int32, argv uintptr)

//go:linkname callback_geopolyWithinFunc goforj.dev/sqlite/internal/engine/sqlpart2.callback_geopolyWithinFunc
func callback_geopolyWithinFunc() func(tls *libc.TLS, context uintptr, argc int32, argv uintptr)

//go:linkname callbackXsqlite3_aggregate_count goforj.dev/sqlite/internal/engine/sqlpart5.callbackXsqlite3_aggregate_count
func callbackXsqlite3_aggregate_count() func(tls *libc.TLS, p uintptr) (r int32)

//go:linkname callbackXsqlite3_autovacuum_pages goforj.dev/sqlite/internal/engine/sqlpart5.callbackXsqlite3_autovacuum_pages
func callbackXsqlite3_autovacuum_pages() func(tls *libc.TLS, db uintptr, __ccgo_fp_xCallback uintptr, pArg uintptr, __ccgo_fp_xDestructor uintptr) (r int32)

//go:linkname callbackXsqlite3_bind_blob goforj.dev/sqlite/internal/engine/sqlpart3.callbackXsqlite3_bind_blob
func callbackXsqlite3_bind_blob() func(tls *libc.TLS, pStmt uintptr, i int32, zData uintptr, nData int32, __ccgo_fp_xDel uintptr) (r int32)

//go:linkname callbackXsqlite3_bind_int goforj.dev/sqlite/internal/engine/sqlpart10.callbackXsqlite3_bind_int
func callbackXsqlite3_bind_int() func(tls *libc.TLS, p uintptr, i int32, iValue int32) (r int32)

//go:linkname callbackXsqlite3_bind_parameter_count goforj.dev/sqlite/internal/engine/sqlpart7.callbackXsqlite3_bind_parameter_count
func callbackXsqlite3_bind_parameter_count() func(tls *libc.TLS, pStmt uintptr) (r int32)

//go:linkname callbackXsqlite3_bind_parameter_index goforj.dev/sqlite/internal/engine/sqlpart5.callbackXsqlite3_bind_parameter_index
func callbackXsqlite3_bind_parameter_index() func(tls *libc.TLS, pStmt uintptr, zName uintptr) (r int32)

//go:linkname callbackXsqlite3_bind_parameter_name goforj.dev/sqlite/internal/engine/sqlpart5.callbackXsqlite3_bind_parameter_name
func callbackXsqlite3_bind_parameter_name() func(tls *libc.TLS, pStmt uintptr, i int32) (r uintptr)

//go:linkname callbackXsqlite3_bind_text goforj.dev/sqlite/internal/engine/sqlpart3.callbackXsqlite3_bind_text
func callbackXsqlite3_bind_text() func(tls *libc.TLS, pStmt uintptr, i int32, zData uintptr, nData int32, __ccgo_fp_xDel uintptr) (r int32)

//go:linkname callbackXsqlite3_blob_bytes goforj.dev/sqlite/internal/engine/sqlpart2.callbackXsqlite3_blob_bytes
func callbackXsqlite3_blob_bytes() func(tls *libc.TLS, pBlob uintptr) (r int32)

//go:linkname callbackXsqlite3_blob_close goforj.dev/sqlite/internal/engine/sqlpart2.callbackXsqlite3_blob_close
func callbackXsqlite3_blob_close() func(tls *libc.TLS, pBlob uintptr) (r int32)

//go:linkname callbackXsqlite3_blob_open goforj.dev/sqlite/internal/engine/sqlpart2.callbackXsqlite3_blob_open
func callbackXsqlite3_blob_open() func(tls *libc.TLS, db uintptr, zDb uintptr, zTable uintptr, zColumn uintptr, iRow Tsqlite_int64, wrFlag int32, ppBlob uintptr) int32

//go:linkname callbackXsqlite3_blob_read goforj.dev/sqlite/internal/engine/sqlpart2.callbackXsqlite3_blob_read
func callbackXsqlite3_blob_read() func(tls *libc.TLS, pBlob uintptr, z uintptr, n int32, iOffset int32) (r int32)

//go:linkname callbackXsqlite3_blob_write goforj.dev/sqlite/internal/engine/sqlpart2.callbackXsqlite3_blob_write
func callbackXsqlite3_blob_write() func(tls *libc.TLS, pBlob uintptr, z uintptr, n int32, iOffset int32) (r int32)

//go:linkname callbackXsqlite3_busy_handler goforj.dev/sqlite/internal/engine/sqlpart5.callbackXsqlite3_busy_handler
func callbackXsqlite3_busy_handler() func(tls *libc.TLS, db uintptr, __ccgo_fp_xBusy uintptr, pArg uintptr) (r int32)

//go:linkname callbackXsqlite3_busy_timeout goforj.dev/sqlite/internal/engine/sqlpart5.callbackXsqlite3_busy_timeout
func callbackXsqlite3_busy_timeout() func(tls *libc.TLS, db uintptr, ms int32) (r int32)

//go:linkname callbackXsqlite3_changes goforj.dev/sqlite/internal/engine/sqlpart4.callbackXsqlite3_changes
func callbackXsqlite3_changes() func(tls *libc.TLS, db uintptr) (r int32)

//go:linkname callbackXsqlite3_changes64 goforj.dev/sqlite/internal/engine/sqlpart4.callbackXsqlite3_changes64
func callbackXsqlite3_changes64() func(tls *libc.TLS, db uintptr) (r Tsqlite3_int64)

//go:linkname callbackXsqlite3_close goforj.dev/sqlite/internal/engine/sqlpart6.callbackXsqlite3_close
func callbackXsqlite3_close() func(tls *libc.TLS, db uintptr) (r int32)

//go:linkname callbackXsqlite3_close_v2 goforj.dev/sqlite/internal/engine/sqlpart6.callbackXsqlite3_close_v2
func callbackXsqlite3_close_v2() func(tls *libc.TLS, db uintptr) (r int32)

//go:linkname callbackXsqlite3_collation_needed goforj.dev/sqlite/internal/engine/sqlpart11.callbackXsqlite3_collation_needed
func callbackXsqlite3_collation_needed() func(tls *libc.TLS, db uintptr, pCollNeededArg uintptr, __ccgo_fp_xCollNeeded uintptr) (r int32)

//go:linkname callbackXsqlite3_collation_needed16 goforj.dev/sqlite/internal/engine/sqlpart4.callbackXsqlite3_collation_needed16
func callbackXsqlite3_collation_needed16() func(tls *libc.TLS, db uintptr, pCollNeededArg uintptr, __ccgo_fp_xCollNeeded16 uintptr) (r int32)

//go:linkname callbackXsqlite3_column_blob goforj.dev/sqlite/internal/engine/sqlpart8.callbackXsqlite3_column_blob
func callbackXsqlite3_column_blob() func(tls *libc.TLS, pStmt uintptr, i int32) (r uintptr)

//go:linkname callbackXsqlite3_column_bytes goforj.dev/sqlite/internal/engine/sqlpart8.callbackXsqlite3_column_bytes
func callbackXsqlite3_column_bytes() func(tls *libc.TLS, pStmt uintptr, i int32) (r int32)

//go:linkname callbackXsqlite3_column_bytes16 goforj.dev/sqlite/internal/engine/sqlpart8.callbackXsqlite3_column_bytes16
func callbackXsqlite3_column_bytes16() func(tls *libc.TLS, pStmt uintptr, i int32) (r int32)

//go:linkname callbackXsqlite3_column_database_name goforj.dev/sqlite/internal/engine/sqlpart8.callbackXsqlite3_column_database_name
func callbackXsqlite3_column_database_name() func(tls *libc.TLS, pStmt uintptr, N int32) (r uintptr)

//go:linkname callbackXsqlite3_column_database_name16 goforj.dev/sqlite/internal/engine/sqlpart8.callbackXsqlite3_column_database_name16
func callbackXsqlite3_column_database_name16() func(tls *libc.TLS, pStmt uintptr, N int32) (r uintptr)

//go:linkname callbackXsqlite3_column_decltype goforj.dev/sqlite/internal/engine/sqlpart8.callbackXsqlite3_column_decltype
func callbackXsqlite3_column_decltype() func(tls *libc.TLS, pStmt uintptr, N int32) (r uintptr)

//go:linkname callbackXsqlite3_column_decltype16 goforj.dev/sqlite/internal/engine/sqlpart8.callbackXsqlite3_column_decltype16
func callbackXsqlite3_column_decltype16() func(tls *libc.TLS, pStmt uintptr, N int32) (r uintptr)

//go:linkname callbackXsqlite3_column_double goforj.dev/sqlite/internal/engine/sqlpart8.callbackXsqlite3_column_double
func callbackXsqlite3_column_double() func(tls *libc.TLS, pStmt uintptr, i int32) (r float64)

//go:linkname callbackXsqlite3_column_int goforj.dev/sqlite/internal/engine/sqlpart8.callbackXsqlite3_column_int
func callbackXsqlite3_column_int() func(tls *libc.TLS, pStmt uintptr, i int32) (r int32)

//go:linkname callbackXsqlite3_column_int64 goforj.dev/sqlite/internal/engine/sqlpart8.callbackXsqlite3_column_int64
func callbackXsqlite3_column_int64() func(tls *libc.TLS, pStmt uintptr, i int32) (r Tsqlite_int64)

//go:linkname callbackXsqlite3_column_name goforj.dev/sqlite/internal/engine/sqlpart2.callbackXsqlite3_column_name
func callbackXsqlite3_column_name() func(tls *libc.TLS, pStmt uintptr, N int32) (r uintptr)

//go:linkname callbackXsqlite3_column_name16 goforj.dev/sqlite/internal/engine/sqlpart8.callbackXsqlite3_column_name16
func callbackXsqlite3_column_name16() func(tls *libc.TLS, pStmt uintptr, N int32) (r uintptr)

//go:linkname callbackXsqlite3_column_origin_name goforj.dev/sqlite/internal/engine/sqlpart8.callbackXsqlite3_column_origin_name
func callbackXsqlite3_column_origin_name() func(tls *libc.TLS, pStmt uintptr, N int32) (r uintptr)

//go:linkname callbackXsqlite3_column_origin_name16 goforj.dev/sqlite/internal/engine/sqlpart8.callbackXsqlite3_column_origin_name16
func callbackXsqlite3_column_origin_name16() func(tls *libc.TLS, pStmt uintptr, N int32) (r uintptr)

//go:linkname callbackXsqlite3_column_table_name goforj.dev/sqlite/internal/engine/sqlpart8.callbackXsqlite3_column_table_name
func callbackXsqlite3_column_table_name() func(tls *libc.TLS, pStmt uintptr, N int32) (r uintptr)

//go:linkname callbackXsqlite3_column_table_name16 goforj.dev/sqlite/internal/engine/sqlpart8.callbackXsqlite3_column_table_name16
func callbackXsqlite3_column_table_name16() func(tls *libc.TLS, pStmt uintptr, N int32) (r uintptr)

//go:linkname callbackXsqlite3_column_text goforj.dev/sqlite/internal/engine/sqlpart8.callbackXsqlite3_column_text
func callbackXsqlite3_column_text() func(tls *libc.TLS, pStmt uintptr, i int32) (r uintptr)

//go:linkname callbackXsqlite3_column_text16 goforj.dev/sqlite/internal/engine/sqlpart8.callbackXsqlite3_column_text16
func callbackXsqlite3_column_text16() func(tls *libc.TLS, pStmt uintptr, i int32) (r uintptr)

//go:linkname callbackXsqlite3_column_type goforj.dev/sqlite/internal/engine/sqlpart6.callbackXsqlite3_column_type
func callbackXsqlite3_column_type() func(tls *libc.TLS, pStmt uintptr, i int32) (r int32)

//go:linkname callbackXsqlite3_commit_hook goforj.dev/sqlite/internal/engine/sqlpart11.callbackXsqlite3_commit_hook
func callbackXsqlite3_commit_hook() func(tls *libc.TLS, db uintptr, __ccgo_fp_xCallback uintptr, pArg uintptr) (r uintptr)

//go:linkname callbackXsqlite3_complete goforj.dev/sqlite/internal/engine/sqlpart2.callbackXsqlite3_complete
func callbackXsqlite3_complete() func(tls *libc.TLS, zSql uintptr) (r int32)

//go:linkname callbackXsqlite3_context_db_handle goforj.dev/sqlite/internal/engine/sqlbase.callbackXsqlite3_context_db_handle
func callbackXsqlite3_context_db_handle() func(tls *libc.TLS, p uintptr) (r uintptr)

//go:linkname callbackXsqlite3_create_collation goforj.dev/sqlite/internal/engine/sqlpart6.callbackXsqlite3_create_collation
func callbackXsqlite3_create_collation() func(tls *libc.TLS, db uintptr, zName uintptr, enc int32, pCtx uintptr, __ccgo_fp_xCompare uintptr) (r int32)

//go:linkname callbackXsqlite3_create_function goforj.dev/sqlite/internal/engine/sqlpart6.callbackXsqlite3_create_function
func callbackXsqlite3_create_function() func(tls *libc.TLS, db uintptr, zFunc uintptr, nArg int32, enc int32, p uintptr, __ccgo_fp_xSFunc uintptr, __ccgo_fp_xStep uintptr, __ccgo_fp_xFinal uintptr) (r int32)

//go:linkname callbackXsqlite3_create_function_v2 goforj.dev/sqlite/internal/engine/sqlpart6.callbackXsqlite3_create_function_v2
func callbackXsqlite3_create_function_v2() func(tls *libc.TLS, db uintptr, zFunc uintptr, nArg int32, enc int32, p uintptr, __ccgo_fp_xSFunc uintptr, __ccgo_fp_xStep uintptr, __ccgo_fp_xFinal uintptr, __ccgo_fp_xDestroy uintptr) (r int32)

//go:linkname callbackXsqlite3_create_module goforj.dev/sqlite/internal/engine/sqlpart7.callbackXsqlite3_create_module
func callbackXsqlite3_create_module() func(tls *libc.TLS, db uintptr, zName uintptr, pModule uintptr, pAux uintptr) (r int32)

//go:linkname callbackXsqlite3_create_module_v2 goforj.dev/sqlite/internal/engine/sqlpart7.callbackXsqlite3_create_module_v2
func callbackXsqlite3_create_module_v2() func(tls *libc.TLS, db uintptr, zName uintptr, pModule uintptr, pAux uintptr, __ccgo_fp_xDestroy uintptr) (r int32)

//go:linkname callbackXsqlite3_create_window_function goforj.dev/sqlite/internal/engine/sqlpart6.callbackXsqlite3_create_window_function
func callbackXsqlite3_create_window_function() func(tls *libc.TLS, db uintptr, zFunc uintptr, nArg int32, enc int32, p uintptr, __ccgo_fp_xStep uintptr, __ccgo_fp_xFinal uintptr, __ccgo_fp_xValue uintptr, __ccgo_fp_xInverse uintptr, __ccgo_fp_xDestroy uintptr) (r int32)

//go:linkname callbackXsqlite3_db_filename goforj.dev/sqlite/internal/engine/sqlpart10.callbackXsqlite3_db_filename
func callbackXsqlite3_db_filename() func(tls *libc.TLS, db uintptr, zDbName uintptr) (r uintptr)

//go:linkname callbackXsqlite3_db_handle goforj.dev/sqlite/internal/engine/sqlpart9.callbackXsqlite3_db_handle
func callbackXsqlite3_db_handle() func(tls *libc.TLS, pStmt uintptr) (r uintptr)

//go:linkname callbackXsqlite3_db_mutex goforj.dev/sqlite/internal/engine/sqlpart2.callbackXsqlite3_db_mutex
func callbackXsqlite3_db_mutex() func(tls *libc.TLS, db uintptr) (r uintptr)

//go:linkname callbackXsqlite3_db_readonly goforj.dev/sqlite/internal/engine/sqlpart10.callbackXsqlite3_db_readonly
func callbackXsqlite3_db_readonly() func(tls *libc.TLS, db uintptr, zDbName uintptr) (r int32)

//go:linkname callbackXsqlite3_db_status goforj.dev/sqlite/internal/engine/sqlpart10.callbackXsqlite3_db_status
func callbackXsqlite3_db_status() func(tls *libc.TLS, db uintptr, op int32, pCurrent uintptr, pHighwtr uintptr, resetFlag int32) int32

//go:linkname callbackXsqlite3_db_status64 goforj.dev/sqlite/internal/engine/sqlpart10.callbackXsqlite3_db_status64
func callbackXsqlite3_db_status64() func(tls *libc.TLS, db uintptr, op int32, pCurrent uintptr, pHighwtr uintptr, resetFlag int32) int32

//go:linkname callbackXsqlite3_enable_shared_cache goforj.dev/sqlite/internal/engine/sqlpart3.callbackXsqlite3_enable_shared_cache
func callbackXsqlite3_enable_shared_cache() func(tls *libc.TLS, enable int32) (r int32)

//go:linkname callbackXsqlite3_errcode goforj.dev/sqlite/internal/engine/sqlpart3.callbackXsqlite3_errcode
func callbackXsqlite3_errcode() func(tls *libc.TLS, db uintptr) (r int32)

//go:linkname callbackXsqlite3_errmsg goforj.dev/sqlite/internal/engine/sqlpart8.callbackXsqlite3_errmsg
func callbackXsqlite3_errmsg() func(tls *libc.TLS, db uintptr) (r uintptr)

//go:linkname callbackXsqlite3_errmsg16 goforj.dev/sqlite/internal/engine/sqlpart8.callbackXsqlite3_errmsg16
func callbackXsqlite3_errmsg16() func(tls *libc.TLS, db uintptr) (r uintptr)

//go:linkname callbackXsqlite3_error_offset goforj.dev/sqlite/internal/engine/sqlpart2.callbackXsqlite3_error_offset
func callbackXsqlite3_error_offset() func(tls *libc.TLS, db uintptr) (r int32)

//go:linkname callbackXsqlite3_errstr goforj.dev/sqlite/internal/engine/sqlpart2.callbackXsqlite3_errstr
func callbackXsqlite3_errstr() func(tls *libc.TLS, rc int32) (r uintptr)

//go:linkname callbackXsqlite3_exec goforj.dev/sqlite/internal/engine/sqlpart3.callbackXsqlite3_exec
func callbackXsqlite3_exec() func(tls *libc.TLS, db uintptr, zSql uintptr, __ccgo_fp_xCallback Tsqlite3_callback, pArg uintptr, pzErrMsg uintptr) int32

//go:linkname callbackXsqlite3_expanded_sql goforj.dev/sqlite/internal/engine/sqlpart5.callbackXsqlite3_expanded_sql
func callbackXsqlite3_expanded_sql() func(tls *libc.TLS, pStmt uintptr) (r uintptr)

//go:linkname callbackXsqlite3_extended_errcode goforj.dev/sqlite/internal/engine/sqlpart2.callbackXsqlite3_extended_errcode
func callbackXsqlite3_extended_errcode() func(tls *libc.TLS, db uintptr) (r int32)

//go:linkname callbackXsqlite3_file_control goforj.dev/sqlite/internal/engine/sqlpart10.callbackXsqlite3_file_control
func callbackXsqlite3_file_control() func(tls *libc.TLS, db uintptr, zDbName uintptr, op int32, pArg uintptr) (r int32)

//go:linkname callbackXsqlite3_filename_database goforj.dev/sqlite/internal/engine/sqlpart8.callbackXsqlite3_filename_database
func callbackXsqlite3_filename_database() func(tls *libc.TLS, zFilename uintptr) (r uintptr)

//go:linkname callbackXsqlite3_filename_wal goforj.dev/sqlite/internal/engine/sqlpart8.callbackXsqlite3_filename_wal
func callbackXsqlite3_filename_wal() func(tls *libc.TLS, zFilename uintptr) (r uintptr)

//go:linkname callbackXsqlite3_finalize goforj.dev/sqlite/internal/engine/sqlpart2.callbackXsqlite3_finalize
func callbackXsqlite3_finalize() func(tls *libc.TLS, pStmt uintptr) (r int32)

//go:linkname callbackXsqlite3_free goforj.dev/sqlite/internal/engine/sqlbase.callbackXsqlite3_free
func callbackXsqlite3_free() func(tls *libc.TLS, p uintptr)

//go:linkname callbackXsqlite3_free_filename goforj.dev/sqlite/internal/engine/sqlpart8.callbackXsqlite3_free_filename
func callbackXsqlite3_free_filename() func(tls *libc.TLS, p uintptr)

//go:linkname callbackXsqlite3_get_auxdata goforj.dev/sqlite/internal/engine/sqlpart11.callbackXsqlite3_get_auxdata
func callbackXsqlite3_get_auxdata() func(tls *libc.TLS, pCtx uintptr, iArg int32) (r uintptr)

//go:linkname callbackXsqlite3_hard_heap_limit64 goforj.dev/sqlite/internal/engine/sqlpart9.callbackXsqlite3_hard_heap_limit64
func callbackXsqlite3_hard_heap_limit64() func(tls *libc.TLS, n Tsqlite3_int64) (r Tsqlite3_int64)

//go:linkname callbackXsqlite3_keyword_check goforj.dev/sqlite/internal/engine/sqlpart5.callbackXsqlite3_keyword_check
func callbackXsqlite3_keyword_check() func(tls *libc.TLS, zName uintptr, nName int32) (r int32)

//go:linkname callbackXsqlite3_keyword_count goforj.dev/sqlite/internal/engine/sqlpart11.callbackXsqlite3_keyword_count
func callbackXsqlite3_keyword_count() func(tls *libc.TLS) (r int32)

//go:linkname callbackXsqlite3_last_insert_rowid goforj.dev/sqlite/internal/engine/sqlpart6.callbackXsqlite3_last_insert_rowid
func callbackXsqlite3_last_insert_rowid() func(tls *libc.TLS, db uintptr) (r Tsqlite_int64)

//go:linkname callbackXsqlite3_libversion_number goforj.dev/sqlite/internal/engine/sqlpart4.callbackXsqlite3_libversion_number
func callbackXsqlite3_libversion_number() func(tls *libc.TLS) (r int32)

//go:linkname callbackXsqlite3_load_extension goforj.dev/sqlite/internal/engine/sqlpart8.callbackXsqlite3_load_extension
func callbackXsqlite3_load_extension() func(tls *libc.TLS, db uintptr, zFile uintptr, zProc uintptr, pzErrMsg uintptr) int32

//go:linkname callbackXsqlite3_log goforj.dev/sqlite/internal/engine/sqlbase.callbackXsqlite3_log
func callbackXsqlite3_log() func(tls *libc.TLS, iErrCode int32, zFormat uintptr, va uintptr)

//go:linkname callbackXsqlite3_malloc64 goforj.dev/sqlite/internal/engine/sqlbase.callbackXsqlite3_malloc64
func callbackXsqlite3_malloc64() func(tls *libc.TLS, n Tsqlite3_uint64) (r uintptr)

//go:linkname callbackXsqlite3_memory_highwater goforj.dev/sqlite/internal/engine/sqlpart3.callbackXsqlite3_memory_highwater
func callbackXsqlite3_memory_highwater() func(tls *libc.TLS, resetFlag int32) (r Tsqlite3_int64)

//go:linkname callbackXsqlite3_memory_used goforj.dev/sqlite/internal/engine/sqlpart3.callbackXsqlite3_memory_used
func callbackXsqlite3_memory_used() func(tls *libc.TLS) (r Tsqlite3_int64)

//go:linkname callbackXsqlite3_mprintf goforj.dev/sqlite/internal/engine/sqlbase.callbackXsqlite3_mprintf
func callbackXsqlite3_mprintf() func(tls *libc.TLS, zFormat uintptr, va uintptr) (r uintptr)

//go:linkname callbackXsqlite3_mutex_alloc goforj.dev/sqlite/internal/engine/sqlpart8.callbackXsqlite3_mutex_alloc
func callbackXsqlite3_mutex_alloc() func(tls *libc.TLS, id int32) (r uintptr)

//go:linkname callbackXsqlite3_mutex_enter goforj.dev/sqlite/internal/engine/sqlbase.callbackXsqlite3_mutex_enter
func callbackXsqlite3_mutex_enter() func(tls *libc.TLS, p uintptr)

//go:linkname callbackXsqlite3_mutex_free goforj.dev/sqlite/internal/engine/sqlbase.callbackXsqlite3_mutex_free
func callbackXsqlite3_mutex_free() func(tls *libc.TLS, p uintptr)

//go:linkname callbackXsqlite3_mutex_leave goforj.dev/sqlite/internal/engine/sqlbase.callbackXsqlite3_mutex_leave
func callbackXsqlite3_mutex_leave() func(tls *libc.TLS, p uintptr)

//go:linkname callbackXsqlite3_mutex_try goforj.dev/sqlite/internal/engine/sqlpart8.callbackXsqlite3_mutex_try
func callbackXsqlite3_mutex_try() func(tls *libc.TLS, p uintptr) (r int32)

//go:linkname callbackXsqlite3_next_stmt goforj.dev/sqlite/internal/engine/sqlpart9.callbackXsqlite3_next_stmt
func callbackXsqlite3_next_stmt() func(tls *libc.TLS, pDb uintptr, pStmt uintptr) (r uintptr)

//go:linkname callbackXsqlite3_open_v2 goforj.dev/sqlite/internal/engine/sqlpart10.callbackXsqlite3_open_v2
func callbackXsqlite3_open_v2() func(tls *libc.TLS, filename uintptr, ppDb uintptr, flags int32, zVfs uintptr) int32

//go:linkname callbackXsqlite3_prepare goforj.dev/sqlite/internal/engine/sqlpart9.callbackXsqlite3_prepare
func callbackXsqlite3_prepare() func(tls *libc.TLS, db uintptr, zSql uintptr, nBytes int32, ppStmt uintptr, pzTail uintptr) int32

//go:linkname callbackXsqlite3_prepare16 goforj.dev/sqlite/internal/engine/sqlpart2.callbackXsqlite3_prepare16
func callbackXsqlite3_prepare16() func(tls *libc.TLS, db uintptr, zSql uintptr, nBytes int32, ppStmt uintptr, pzTail uintptr) (r int32)

//go:linkname callbackXsqlite3_prepare16_v2 goforj.dev/sqlite/internal/engine/sqlpart5.callbackXsqlite3_prepare16_v2
func callbackXsqlite3_prepare16_v2() func(tls *libc.TLS, db uintptr, zSql uintptr, nBytes int32, ppStmt uintptr, pzTail uintptr) (r int32)

//go:linkname callbackXsqlite3_prepare16_v3 goforj.dev/sqlite/internal/engine/sqlpart2.callbackXsqlite3_prepare16_v3
func callbackXsqlite3_prepare16_v3() func(tls *libc.TLS, db uintptr, zSql uintptr, nBytes int32, prepFlags uint32, ppStmt uintptr, pzTail uintptr) (r int32)

//go:linkname callbackXsqlite3_prepare_v2 goforj.dev/sqlite/internal/engine/sqlpart3.callbackXsqlite3_prepare_v2
func callbackXsqlite3_prepare_v2() func(tls *libc.TLS, db uintptr, zSql uintptr, nBytes int32, ppStmt uintptr, pzTail uintptr) int32

//go:linkname callbackXsqlite3_prepare_v3 goforj.dev/sqlite/internal/engine/sqlpart6.callbackXsqlite3_prepare_v3
func callbackXsqlite3_prepare_v3() func(tls *libc.TLS, db uintptr, zSql uintptr, nBytes int32, prepFlags uint32, ppStmt uintptr, pzTail uintptr) int32

//go:linkname callbackXsqlite3_realloc64 goforj.dev/sqlite/internal/engine/sqlbase.callbackXsqlite3_realloc64
func callbackXsqlite3_realloc64() func(tls *libc.TLS, pOld uintptr, n Tsqlite3_uint64) (r uintptr)

//go:linkname callbackXsqlite3_release_memory goforj.dev/sqlite/internal/engine/sqlbase.callbackXsqlite3_release_memory
func callbackXsqlite3_release_memory() func(tls *libc.TLS, n int32) (r int32)

//go:linkname callbackXsqlite3_reset goforj.dev/sqlite/internal/engine/sqlpart2.callbackXsqlite3_reset
func callbackXsqlite3_reset() func(tls *libc.TLS, pStmt uintptr) (r int32)

//go:linkname callbackXsqlite3_reset_auto_extension goforj.dev/sqlite/internal/engine/sqlpart9.callbackXsqlite3_reset_auto_extension
func callbackXsqlite3_reset_auto_extension() func(tls *libc.TLS)

//go:linkname callbackXsqlite3_result_blob goforj.dev/sqlite/internal/engine/sqlpart3.callbackXsqlite3_result_blob
func callbackXsqlite3_result_blob() func(tls *libc.TLS, pCtx uintptr, z uintptr, n int32, __ccgo_fp_xDel uintptr)

//go:linkname callbackXsqlite3_result_double goforj.dev/sqlite/internal/engine/sqlbase.callbackXsqlite3_result_double
func callbackXsqlite3_result_double() func(tls *libc.TLS, pCtx uintptr, rVal float64)

//go:linkname callbackXsqlite3_result_error goforj.dev/sqlite/internal/engine/sqlpart2.callbackXsqlite3_result_error
func callbackXsqlite3_result_error() func(tls *libc.TLS, pCtx uintptr, z uintptr, n int32)

//go:linkname callbackXsqlite3_result_error_nomem goforj.dev/sqlite/internal/engine/sqlbase.callbackXsqlite3_result_error_nomem
func callbackXsqlite3_result_error_nomem() func(tls *libc.TLS, pCtx uintptr)

//go:linkname callbackXsqlite3_result_int goforj.dev/sqlite/internal/engine/sqlbase.callbackXsqlite3_result_int
func callbackXsqlite3_result_int() func(tls *libc.TLS, pCtx uintptr, iVal int32)

//go:linkname callbackXsqlite3_result_int64 goforj.dev/sqlite/internal/engine/sqlbase.callbackXsqlite3_result_int64
func callbackXsqlite3_result_int64() func(tls *libc.TLS, pCtx uintptr, iVal Ti64)

//go:linkname callbackXsqlite3_result_null goforj.dev/sqlite/internal/engine/sqlpart11.callbackXsqlite3_result_null
func callbackXsqlite3_result_null() func(tls *libc.TLS, pCtx uintptr)

//go:linkname callbackXsqlite3_result_pointer goforj.dev/sqlite/internal/engine/sqlpart11.callbackXsqlite3_result_pointer
func callbackXsqlite3_result_pointer() func(tls *libc.TLS, pCtx uintptr, pPtr uintptr, zPType uintptr, __ccgo_fp_xDestructor uintptr)

//go:linkname callbackXsqlite3_result_text goforj.dev/sqlite/internal/engine/sqlpart3.callbackXsqlite3_result_text
func callbackXsqlite3_result_text() func(tls *libc.TLS, pCtx uintptr, z uintptr, n int32, __ccgo_fp_xDel uintptr)

//go:linkname callbackXsqlite3_rollback_hook goforj.dev/sqlite/internal/engine/sqlpart3.callbackXsqlite3_rollback_hook
func callbackXsqlite3_rollback_hook() func(tls *libc.TLS, db uintptr, __ccgo_fp_xCallback uintptr, pArg uintptr) (r uintptr)

//go:linkname callbackXsqlite3_set_authorizer goforj.dev/sqlite/internal/engine/sqlpart6.callbackXsqlite3_set_authorizer
func callbackXsqlite3_set_authorizer() func(tls *libc.TLS, db uintptr, __ccgo_fp_xAuth uintptr, pArg uintptr) (r int32)

//go:linkname callbackXsqlite3_set_last_insert_rowid goforj.dev/sqlite/internal/engine/sqlpart2.callbackXsqlite3_set_last_insert_rowid
func callbackXsqlite3_set_last_insert_rowid() func(tls *libc.TLS, db uintptr, iRowid Tsqlite3_int64)

//go:linkname callbackXsqlite3_setlk_timeout goforj.dev/sqlite/internal/engine/sqlpart6.callbackXsqlite3_setlk_timeout
func callbackXsqlite3_setlk_timeout() func(tls *libc.TLS, db uintptr, ms int32, flags int32) (r int32)

//go:linkname callbackXsqlite3_sleep goforj.dev/sqlite/internal/engine/sqlpart5.callbackXsqlite3_sleep
func callbackXsqlite3_sleep() func(tls *libc.TLS, ms int32) (r int32)

//go:linkname callbackXsqlite3_soft_heap_limit goforj.dev/sqlite/internal/engine/sqlpart3.callbackXsqlite3_soft_heap_limit
func callbackXsqlite3_soft_heap_limit() func(tls *libc.TLS, n int32)

//go:linkname callbackXsqlite3_sql goforj.dev/sqlite/internal/engine/sqlpart5.callbackXsqlite3_sql
func callbackXsqlite3_sql() func(tls *libc.TLS, pStmt uintptr) (r uintptr)

//go:linkname callbackXsqlite3_status goforj.dev/sqlite/internal/engine/sqlpart3.callbackXsqlite3_status
func callbackXsqlite3_status() func(tls *libc.TLS, op int32, pCurrent uintptr, pHighwater uintptr, resetFlag int32) (r int32)

//go:linkname callbackXsqlite3_status64 goforj.dev/sqlite/internal/engine/sqlpart3.callbackXsqlite3_status64
func callbackXsqlite3_status64() func(tls *libc.TLS, op int32, pCurrent uintptr, pHighwater uintptr, resetFlag int32) int32

//go:linkname callbackXsqlite3_step goforj.dev/sqlite/internal/engine/sqlpart2.callbackXsqlite3_step
func callbackXsqlite3_step() func(tls *libc.TLS, pStmt uintptr) (r int32)

//go:linkname callbackXsqlite3_str_appendall goforj.dev/sqlite/internal/engine/sqlbase.callbackXsqlite3_str_appendall
func callbackXsqlite3_str_appendall() func(tls *libc.TLS, p uintptr, z uintptr)

//go:linkname callbackXsqlite3_str_appendf goforj.dev/sqlite/internal/engine/sqlbase.callbackXsqlite3_str_appendf
func callbackXsqlite3_str_appendf() func(tls *libc.TLS, p uintptr, zFormat uintptr, va uintptr)

//go:linkname callbackXsqlite3_str_finish goforj.dev/sqlite/internal/engine/sqlpart3.callbackXsqlite3_str_finish
func callbackXsqlite3_str_finish() func(tls *libc.TLS, p uintptr) (r uintptr)

//go:linkname callbackXsqlite3_str_free goforj.dev/sqlite/internal/engine/sqlpart3.callbackXsqlite3_str_free
func callbackXsqlite3_str_free() func(tls *libc.TLS, p uintptr)

//go:linkname callbackXsqlite3_str_reset goforj.dev/sqlite/internal/engine/sqlpart11.callbackXsqlite3_str_reset
func callbackXsqlite3_str_reset() func(tls *libc.TLS, p uintptr)

//go:linkname callbackXsqlite3_strglob goforj.dev/sqlite/internal/engine/sqlpart8.callbackXsqlite3_strglob
func callbackXsqlite3_strglob() func(tls *libc.TLS, zGlobPattern uintptr, zString uintptr) (r int32)

//go:linkname callbackXsqlite3_stricmp goforj.dev/sqlite/internal/engine/sqlbase.callbackXsqlite3_stricmp
func callbackXsqlite3_stricmp() func(tls *libc.TLS, zLeft uintptr, zRight uintptr) (r int32)

//go:linkname callbackXsqlite3_strlike goforj.dev/sqlite/internal/engine/sqlpart2.callbackXsqlite3_strlike
func callbackXsqlite3_strlike() func(tls *libc.TLS, zPattern uintptr, zStr uintptr, esc uint32) (r int32)

//go:linkname callbackXsqlite3_system_errno goforj.dev/sqlite/internal/engine/sqlpart6.callbackXsqlite3_system_errno
func callbackXsqlite3_system_errno() func(tls *libc.TLS, db uintptr) (r int32)

//go:linkname callbackXsqlite3_table_column_metadata goforj.dev/sqlite/internal/engine/sqlpart7.callbackXsqlite3_table_column_metadata
func callbackXsqlite3_table_column_metadata() func(tls *libc.TLS, db uintptr, zDbName uintptr, zTableName uintptr, zColumnName uintptr, pzDataType uintptr, pzCollSeq uintptr, pNotNull uintptr, pPrimaryKey uintptr, pAutoinc uintptr) int32

//go:linkname callbackXsqlite3_thread_cleanup goforj.dev/sqlite/internal/engine/sqlpart4.callbackXsqlite3_thread_cleanup
func callbackXsqlite3_thread_cleanup() func(tls *libc.TLS)

//go:linkname callbackXsqlite3_threadsafe goforj.dev/sqlite/internal/engine/sqlpart3.callbackXsqlite3_threadsafe
func callbackXsqlite3_threadsafe() func(tls *libc.TLS) (r int32)

//go:linkname callbackXsqlite3_total_changes goforj.dev/sqlite/internal/engine/sqlpart6.callbackXsqlite3_total_changes
func callbackXsqlite3_total_changes() func(tls *libc.TLS, db uintptr) (r int32)

//go:linkname callbackXsqlite3_total_changes64 goforj.dev/sqlite/internal/engine/sqlpart6.callbackXsqlite3_total_changes64
func callbackXsqlite3_total_changes64() func(tls *libc.TLS, db uintptr) (r Tsqlite3_int64)

//go:linkname callbackXsqlite3_update_hook goforj.dev/sqlite/internal/engine/sqlpart6.callbackXsqlite3_update_hook
func callbackXsqlite3_update_hook() func(tls *libc.TLS, db uintptr, __ccgo_fp_xCallback uintptr, pArg uintptr) (r uintptr)

//go:linkname callbackXsqlite3_uri_int64 goforj.dev/sqlite/internal/engine/sqlpart8.callbackXsqlite3_uri_int64
func callbackXsqlite3_uri_int64() func(tls *libc.TLS, zFilename uintptr, zParam uintptr, bDflt Tsqlite3_int64) (r Tsqlite3_int64)

//go:linkname callbackXsqlite3_uri_parameter goforj.dev/sqlite/internal/engine/sqlpart8.callbackXsqlite3_uri_parameter
func callbackXsqlite3_uri_parameter() func(tls *libc.TLS, zFilename uintptr, zParam uintptr) (r uintptr)

//go:linkname callbackXsqlite3_user_data goforj.dev/sqlite/internal/engine/sqlbase.callbackXsqlite3_user_data
func callbackXsqlite3_user_data() func(tls *libc.TLS, p uintptr) (r uintptr)

//go:linkname callbackXsqlite3_value_bytes goforj.dev/sqlite/internal/engine/sqlbase.callbackXsqlite3_value_bytes
func callbackXsqlite3_value_bytes() func(tls *libc.TLS, pVal uintptr) (r int32)

//go:linkname callbackXsqlite3_value_double goforj.dev/sqlite/internal/engine/sqlbase.callbackXsqlite3_value_double
func callbackXsqlite3_value_double() func(tls *libc.TLS, pVal uintptr) (r float64)

//go:linkname callbackXsqlite3_value_free goforj.dev/sqlite/internal/engine/sqlpart8.callbackXsqlite3_value_free
func callbackXsqlite3_value_free() func(tls *libc.TLS, pOld uintptr)

//go:linkname callbackXsqlite3_value_int goforj.dev/sqlite/internal/engine/sqlbase.callbackXsqlite3_value_int
func callbackXsqlite3_value_int() func(tls *libc.TLS, pVal uintptr) (r int32)

//go:linkname callbackXsqlite3_value_int64 goforj.dev/sqlite/internal/engine/sqlbase.callbackXsqlite3_value_int64
func callbackXsqlite3_value_int64() func(tls *libc.TLS, pVal uintptr) (r Tsqlite_int64)

//go:linkname callbackXsqlite3_value_numeric_type goforj.dev/sqlite/internal/engine/sqlpart3.callbackXsqlite3_value_numeric_type
func callbackXsqlite3_value_numeric_type() func(tls *libc.TLS, pVal uintptr) (r int32)

//go:linkname callbackXsqlite3_value_text goforj.dev/sqlite/internal/engine/sqlbase.callbackXsqlite3_value_text
func callbackXsqlite3_value_text() func(tls *libc.TLS, pVal uintptr) (r uintptr)

//go:linkname callbackXsqlite3_value_text16be goforj.dev/sqlite/internal/engine/sqlpart1.callbackXsqlite3_value_text16be
func callbackXsqlite3_value_text16be() func(tls *libc.TLS, pVal uintptr) (r uintptr)

//go:linkname callbackXsqlite3_value_text16le goforj.dev/sqlite/internal/engine/sqlpart2.callbackXsqlite3_value_text16le
func callbackXsqlite3_value_text16le() func(tls *libc.TLS, pVal uintptr) (r uintptr)

//go:linkname callbackXsqlite3_vfs_find goforj.dev/sqlite/internal/engine/sqlbase.callbackXsqlite3_vfs_find
func callbackXsqlite3_vfs_find() func(tls *libc.TLS, zVfs uintptr) (r uintptr)

//go:linkname callbackXsqlite3_vfs_register goforj.dev/sqlite/internal/engine/sqlbase.callbackXsqlite3_vfs_register
func callbackXsqlite3_vfs_register() func(tls *libc.TLS, pVfs uintptr, makeDflt int32) (r int32)

//go:linkname callbackXsqlite3_vfs_unregister goforj.dev/sqlite/internal/engine/sqlpart5.callbackXsqlite3_vfs_unregister
func callbackXsqlite3_vfs_unregister() func(tls *libc.TLS, pVfs uintptr) (r int32)

//go:linkname callbackXsqlite3_vtab_in_first goforj.dev/sqlite/internal/engine/sqlpart1.callbackXsqlite3_vtab_in_first
func callbackXsqlite3_vtab_in_first() func(tls *libc.TLS, pVal uintptr, ppOut uintptr) (r int32)

//go:linkname callbackXsqlite3_vtab_in_next goforj.dev/sqlite/internal/engine/sqlpart5.callbackXsqlite3_vtab_in_next
func callbackXsqlite3_vtab_in_next() func(tls *libc.TLS, pVal uintptr, ppOut uintptr) (r int32)

//go:linkname callbackXsqlite3_vtab_nochange goforj.dev/sqlite/internal/engine/sqlpart6.callbackXsqlite3_vtab_nochange
func callbackXsqlite3_vtab_nochange() func(tls *libc.TLS, p uintptr) (r int32)

//go:linkname callbackXsqlite3_wal_checkpoint goforj.dev/sqlite/internal/engine/sqlpart4.callbackXsqlite3_wal_checkpoint
func callbackXsqlite3_wal_checkpoint() func(tls *libc.TLS, db uintptr, zDb uintptr) (r int32)

//go:linkname callbackXsqlite3_wal_hook goforj.dev/sqlite/internal/engine/sqlpart4.callbackXsqlite3_wal_hook
func callbackXsqlite3_wal_hook() func(tls *libc.TLS, db uintptr, __ccgo_fp_xCallback uintptr, pArg uintptr) (r uintptr)

//go:linkname callbackXsqlite3_compileoption_used goforj.dev/sqlite/internal/engine/sqlpart5.callbackXsqlite3_compileoption_used
func callbackXsqlite3_compileoption_used() func(tls *libc.TLS, zOptName uintptr) (r int32)

//go:linkname callbackXsqlite3_str_vappendf goforj.dev/sqlite/internal/engine/sqlbase.callbackXsqlite3_str_vappendf
func callbackXsqlite3_str_vappendf() func(tls *libc.TLS, pAccum uintptr, fmt uintptr, ap Tva_list)

//go:linkname callbackXsqlite3_wal_checkpoint_v2 goforj.dev/sqlite/internal/engine/sqlpart4.callbackXsqlite3_wal_checkpoint_v2
func callbackXsqlite3_wal_checkpoint_v2() func(tls *libc.TLS, db uintptr, zDb uintptr, eMode int32, pnLog uintptr, pnCkpt uintptr) (r int32)

//go:linkname callbackXsqlite3_incomplete goforj.dev/sqlite/internal/engine/sqlpart2.callbackXsqlite3_incomplete
func callbackXsqlite3_incomplete() func(tls *libc.TLS, zSql uintptr) (r Tsqlite3_int64)

//go:linkname callbackXsqlite3_bind_int64 goforj.dev/sqlite/internal/engine/sqlpart2.callbackXsqlite3_bind_int64
func callbackXsqlite3_bind_int64() func(tls *libc.TLS, pStmt uintptr, i int32, iValue Tsqlite_int64) (r int32)

//go:linkname callbackXsqlite3_declare_vtab goforj.dev/sqlite/internal/engine/sqlpart5.callbackXsqlite3_declare_vtab
func callbackXsqlite3_declare_vtab() func(tls *libc.TLS, db uintptr, zCreateTable uintptr) (r int32)

//go:linkname callbackXsqlite3_deserialize goforj.dev/sqlite/internal/engine/sqlpart8.callbackXsqlite3_deserialize
func callbackXsqlite3_deserialize() func(tls *libc.TLS, db uintptr, zSchema uintptr, pData uintptr, szDb Tsqlite3_int64, szBuf Tsqlite3_int64, mFlags uint32) (r int32)

//go:linkname callbackXsqlite3_open16 goforj.dev/sqlite/internal/engine/sqlpart2.callbackXsqlite3_open16
func callbackXsqlite3_open16() func(tls *libc.TLS, zFilename uintptr, ppDb uintptr) (r int32)

//go:linkname callbackXsqlite3_backup_init goforj.dev/sqlite/internal/engine/sqlpart5.callbackXsqlite3_backup_init
func callbackXsqlite3_backup_init() func(tls *libc.TLS, pDestDb uintptr, zDestDb uintptr, pSrcDb uintptr, zSrcDb uintptr) (r uintptr)

//go:linkname callbackXsqlite3_get_table goforj.dev/sqlite/internal/engine/sqlpart9.callbackXsqlite3_get_table
func callbackXsqlite3_get_table() func(tls *libc.TLS, db uintptr, zSql uintptr, pazResult uintptr, pnRow uintptr, pnColumn uintptr, pzErrMsg uintptr) (r int32)

//go:linkname callbackXsqlite3_serialize goforj.dev/sqlite/internal/engine/sqlpart8.callbackXsqlite3_serialize
func callbackXsqlite3_serialize() func(tls *libc.TLS, db uintptr, zSchema uintptr, piSize uintptr, mFlags uint32) (r uintptr)

//go:linkname callbackXsqlite3_blob_reopen goforj.dev/sqlite/internal/engine/sqlpart2.callbackXsqlite3_blob_reopen
func callbackXsqlite3_blob_reopen() func(tls *libc.TLS, pBlob uintptr, iRow Tsqlite3_int64) (r int32)

//go:linkname callbackXsqlite3_overload_function goforj.dev/sqlite/internal/engine/sqlpart6.callbackXsqlite3_overload_function
func callbackXsqlite3_overload_function() func(tls *libc.TLS, db uintptr, zName uintptr, nArg int32) (r int32)

//go:linkname callbackXsqlite3_result_error_toobig goforj.dev/sqlite/internal/engine/sqlpart8.callbackXsqlite3_result_error_toobig
func callbackXsqlite3_result_error_toobig() func(tls *libc.TLS, pCtx uintptr)

//go:linkname callbackXsqlite3_result_str goforj.dev/sqlite/internal/engine/sqlpart3.callbackXsqlite3_result_str
func callbackXsqlite3_result_str() func(tls *libc.TLS, pCtx uintptr, pStr uintptr, eOwn int32)

//go:linkname callbackXsqlite3_set_errmsg goforj.dev/sqlite/internal/engine/sqlpart2.callbackXsqlite3_set_errmsg
func callbackXsqlite3_set_errmsg() func(tls *libc.TLS, db uintptr, errcode int32, zMsg uintptr) (r int32)

//go:linkname callbackXsqlite3_sourceid goforj.dev/sqlite/internal/engine/sqlbase.callbackXsqlite3_sourceid
func callbackXsqlite3_sourceid() func(tls *libc.TLS) (r uintptr)

//go:linkname callbackXsqlite3_unlock_notify goforj.dev/sqlite/internal/engine/sqlpart10.callbackXsqlite3_unlock_notify
func callbackXsqlite3_unlock_notify() func(tls *libc.TLS, db uintptr, __ccgo_fp_xNotify uintptr, _pArg uintptr) (r int32)

//go:linkname callbackXsqlite3_create_filename goforj.dev/sqlite/internal/engine/sqlpart2.callbackXsqlite3_create_filename
func callbackXsqlite3_create_filename() func(tls *libc.TLS, zDatabase uintptr, zJournal uintptr, zWal uintptr, nParam int32, azParam uintptr) (r uintptr)

//go:linkname callbackXsqlite3_str_appendchar goforj.dev/sqlite/internal/engine/sqlbase.callbackXsqlite3_str_appendchar
func callbackXsqlite3_str_appendchar() func(tls *libc.TLS, p uintptr, N int32, c int8)

//go:linkname callbackXsqlite3_str_truncate goforj.dev/sqlite/internal/engine/sqlpart6.callbackXsqlite3_str_truncate
func callbackXsqlite3_str_truncate() func(tls *libc.TLS, p uintptr, N int32)

//go:linkname callbackXsqlite3_stmt_explain goforj.dev/sqlite/internal/engine/sqlpart11.callbackXsqlite3_stmt_explain
func callbackXsqlite3_stmt_explain() func(tls *libc.TLS, pStmt uintptr, eMode int32) (r int32)

//go:linkname callbackXsqlite3_bind_text16 goforj.dev/sqlite/internal/engine/sqlpart3.callbackXsqlite3_bind_text16
func callbackXsqlite3_bind_text16() func(tls *libc.TLS, pStmt uintptr, i int32, zData uintptr, n int32, __ccgo_fp_xDel uintptr) (r int32)

//go:linkname callbackXsqlite3_bind_text64 goforj.dev/sqlite/internal/engine/sqlpart3.callbackXsqlite3_bind_text64
func callbackXsqlite3_bind_text64() func(tls *libc.TLS, pStmt uintptr, i int32, zData uintptr, nData Tsqlite3_uint64, __ccgo_fp_xDel uintptr, enc uint8) (r int32)

//go:linkname callbackXsqlite3_create_collation16 goforj.dev/sqlite/internal/engine/sqlpart6.callbackXsqlite3_create_collation16
func callbackXsqlite3_create_collation16() func(tls *libc.TLS, db uintptr, zName uintptr, enc int32, pCtx uintptr, __ccgo_fp_xCompare uintptr) (r int32)

//go:linkname callbackXsqlite3_result_text16 goforj.dev/sqlite/internal/engine/sqlpart3.callbackXsqlite3_result_text16
func callbackXsqlite3_result_text16() func(tls *libc.TLS, pCtx uintptr, z uintptr, n int32, __ccgo_fp_xDel uintptr)

//go:linkname callbackXsqlite3_result_text64 goforj.dev/sqlite/internal/engine/sqlpart8.callbackXsqlite3_result_text64
func callbackXsqlite3_result_text64() func(tls *libc.TLS, pCtx uintptr, z uintptr, n Tsqlite3_uint64, __ccgo_fp_xDel uintptr, enc uint8)

//go:linkname callbackXsqlite3_randomness goforj.dev/sqlite/internal/engine/sqlpart9.callbackXsqlite3_randomness
func callbackXsqlite3_randomness() func(tls *libc.TLS, N int32, pBuf uintptr)

//go:linkname callbackXsqlite3_set_clientdata goforj.dev/sqlite/internal/engine/sqlpart11.callbackXsqlite3_set_clientdata
func callbackXsqlite3_set_clientdata() func(tls *libc.TLS, db uintptr, zName uintptr, pData uintptr, __ccgo_fp_xDestructor uintptr) (r int32)

//go:linkname callbackXsqlite3_str_append goforj.dev/sqlite/internal/engine/sqlbase.callbackXsqlite3_str_append
func callbackXsqlite3_str_append() func(tls *libc.TLS, p uintptr, z uintptr, N int32)

//go:linkname callbackXsqlite3_value_dup goforj.dev/sqlite/internal/engine/sqlpart8.callbackXsqlite3_value_dup
func callbackXsqlite3_value_dup() func(tls *libc.TLS, pOrig uintptr) (r uintptr)

//go:linkname callbackXsqlite3_backup_step goforj.dev/sqlite/internal/engine/sqlpart10.callbackXsqlite3_backup_step
func callbackXsqlite3_backup_step() func(tls *libc.TLS, p uintptr, nPage int32) (r int32)

//go:linkname callbackXsqlite3_bind_double goforj.dev/sqlite/internal/engine/sqlpart3.callbackXsqlite3_bind_double
func callbackXsqlite3_bind_double() func(tls *libc.TLS, pStmt uintptr, i int32, rValue float64) (r int32)

//go:linkname callbackXsqlite3_bind_pointer goforj.dev/sqlite/internal/engine/sqlpart11.callbackXsqlite3_bind_pointer
func callbackXsqlite3_bind_pointer() func(tls *libc.TLS, pStmt uintptr, i int32, pPtr uintptr, zPTtype uintptr, __ccgo_fp_xDestructor uintptr) (r int32)

//go:linkname callbackXsqlite3_bind_zeroblob goforj.dev/sqlite/internal/engine/sqlpart3.callbackXsqlite3_bind_zeroblob
func callbackXsqlite3_bind_zeroblob() func(tls *libc.TLS, pStmt uintptr, i int32, n int32) (r int32)

//go:linkname callbackXsqlite3_bind_zeroblob64 goforj.dev/sqlite/internal/engine/sqlpart3.callbackXsqlite3_bind_zeroblob64
func callbackXsqlite3_bind_zeroblob64() func(tls *libc.TLS, pStmt uintptr, i int32, n Tsqlite3_uint64) (r int32)

//go:linkname callbackXsqlite3_cancel_auto_extension goforj.dev/sqlite/internal/engine/sqlpart7.callbackXsqlite3_cancel_auto_extension
func callbackXsqlite3_cancel_auto_extension() func(tls *libc.TLS, __ccgo_fp_xInit uintptr) (r int32)

//go:linkname callbackXsqlite3_column_value goforj.dev/sqlite/internal/engine/sqlpart8.callbackXsqlite3_column_value
func callbackXsqlite3_column_value() func(tls *libc.TLS, pStmt uintptr, i int32) (r uintptr)

//go:linkname callbackXsqlite3_db_config goforj.dev/sqlite/internal/engine/sqlpart10.callbackXsqlite3_db_config
func callbackXsqlite3_db_config() func(tls *libc.TLS, db uintptr, op int32, va uintptr) (r int32)

//go:linkname callbackXsqlite3_result_zeroblob64 goforj.dev/sqlite/internal/engine/sqlpart3.callbackXsqlite3_result_zeroblob64
func callbackXsqlite3_result_zeroblob64() func(tls *libc.TLS, pCtx uintptr, n Tu64) (r int32)

//go:linkname callbackXsqlite3_stmt_status goforj.dev/sqlite/internal/engine/sqlpart2.callbackXsqlite3_stmt_status
func callbackXsqlite3_stmt_status() func(tls *libc.TLS, pStmt uintptr, op int32, resetFlag int32) (r int32)

//go:linkname callbackXsqlite3_trace goforj.dev/sqlite/internal/engine/sqlpart7.callbackXsqlite3_trace
func callbackXsqlite3_trace() func(tls *libc.TLS, db uintptr, __ccgo_fp_xTrace uintptr, pArg uintptr) (r uintptr)

//go:linkname callbackXsqlite3_value_blob goforj.dev/sqlite/internal/engine/sqlpart8.callbackXsqlite3_value_blob
func callbackXsqlite3_value_blob() func(tls *libc.TLS, pVal uintptr) (r uintptr)

//go:linkname callbackXsqlite3_value_pointer goforj.dev/sqlite/internal/engine/sqlpart6.callbackXsqlite3_value_pointer
func callbackXsqlite3_value_pointer() func(tls *libc.TLS, pVal uintptr, zPType uintptr) (r uintptr)

//go:linkname callbackXsqlite3_vtab_on_conflict goforj.dev/sqlite/internal/engine/sqlpart2.callbackXsqlite3_vtab_on_conflict
func callbackXsqlite3_vtab_on_conflict() func(tls *libc.TLS, db uintptr) (r int32)

//go:linkname callbackXsqlite3_aggregate_context goforj.dev/sqlite/internal/engine/sqlbase.callbackXsqlite3_aggregate_context
func callbackXsqlite3_aggregate_context() func(tls *libc.TLS, p uintptr, nByte int32) (r uintptr)

//go:linkname callbackXsqlite3_backup_pagecount goforj.dev/sqlite/internal/engine/sqlpart6.callbackXsqlite3_backup_pagecount
func callbackXsqlite3_backup_pagecount() func(tls *libc.TLS, p uintptr) (r int32)

//go:linkname callbackXsqlite3_backup_remaining goforj.dev/sqlite/internal/engine/sqlpart7.callbackXsqlite3_backup_remaining
func callbackXsqlite3_backup_remaining() func(tls *libc.TLS, p uintptr) (r int32)

//go:linkname callbackXsqlite3_bind_blob64 goforj.dev/sqlite/internal/engine/sqlpart3.callbackXsqlite3_bind_blob64
func callbackXsqlite3_bind_blob64() func(tls *libc.TLS, pStmt uintptr, i int32, zData uintptr, nData Tsqlite3_uint64, __ccgo_fp_xDel uintptr) (r int32)

//go:linkname callbackXsqlite3_bind_null goforj.dev/sqlite/internal/engine/sqlpart3.callbackXsqlite3_bind_null
func callbackXsqlite3_bind_null() func(tls *libc.TLS, pStmt uintptr, i int32) (r int32)

//go:linkname callbackXsqlite3_bind_value goforj.dev/sqlite/internal/engine/sqlpart3.callbackXsqlite3_bind_value
func callbackXsqlite3_bind_value() func(tls *libc.TLS, pStmt uintptr, i int32, pValue uintptr) (r int32)

//go:linkname callbackXsqlite3_column_count goforj.dev/sqlite/internal/engine/sqlpart6.callbackXsqlite3_column_count
func callbackXsqlite3_column_count() func(tls *libc.TLS, pStmt uintptr) (r int32)

//go:linkname callbackXsqlite3_create_collation_v2 goforj.dev/sqlite/internal/engine/sqlpart6.callbackXsqlite3_create_collation_v2
func callbackXsqlite3_create_collation_v2() func(tls *libc.TLS, db uintptr, zName uintptr, enc int32, pCtx uintptr, __ccgo_fp_xCompare uintptr, __ccgo_fp_xDel uintptr) (r int32)

//go:linkname callbackXsqlite3_data_count goforj.dev/sqlite/internal/engine/sqlpart3.callbackXsqlite3_data_count
func callbackXsqlite3_data_count() func(tls *libc.TLS, pStmt uintptr) (r int32)

//go:linkname callbackXsqlite3_extended_result_codes goforj.dev/sqlite/internal/engine/sqlpart7.callbackXsqlite3_extended_result_codes
func callbackXsqlite3_extended_result_codes() func(tls *libc.TLS, db uintptr, onoff int32) (r int32)

//go:linkname callbackXsqlite3_get_autocommit goforj.dev/sqlite/internal/engine/sqlpart9.callbackXsqlite3_get_autocommit
func callbackXsqlite3_get_autocommit() func(tls *libc.TLS, db uintptr) (r int32)

//go:linkname callbackXsqlite3_keyword_name goforj.dev/sqlite/internal/engine/sqlpart7.callbackXsqlite3_keyword_name
func callbackXsqlite3_keyword_name() func(tls *libc.TLS, i int32, pzName uintptr, pnName uintptr) (r int32)

//go:linkname callbackXsqlite3_malloc goforj.dev/sqlite/internal/engine/sqlbase.callbackXsqlite3_malloc
func callbackXsqlite3_malloc() func(tls *libc.TLS, n int32) (r uintptr)

//go:linkname callbackXsqlite3_msize goforj.dev/sqlite/internal/engine/sqlbase.callbackXsqlite3_msize
func callbackXsqlite3_msize() func(tls *libc.TLS, p uintptr) (r Tsqlite3_uint64)

//go:linkname callbackXsqlite3_open goforj.dev/sqlite/internal/engine/sqlpart1.callbackXsqlite3_open
func callbackXsqlite3_open() func(tls *libc.TLS, zFilename uintptr, ppDb uintptr) (r int32)

//go:linkname callbackXsqlite3_progress_handler goforj.dev/sqlite/internal/engine/sqlpart7.callbackXsqlite3_progress_handler
func callbackXsqlite3_progress_handler() func(tls *libc.TLS, db uintptr, nOps int32, __ccgo_fp_xProgress uintptr, pArg uintptr)

//go:linkname callbackXsqlite3_realloc goforj.dev/sqlite/internal/engine/sqlpart5.callbackXsqlite3_realloc
func callbackXsqlite3_realloc() func(tls *libc.TLS, pOld uintptr, n int32) (r uintptr)

//go:linkname callbackXsqlite3_result_blob64 goforj.dev/sqlite/internal/engine/sqlpart8.callbackXsqlite3_result_blob64
func callbackXsqlite3_result_blob64() func(tls *libc.TLS, pCtx uintptr, z uintptr, n Tsqlite3_uint64, __ccgo_fp_xDel uintptr)

//go:linkname callbackXsqlite3_result_error_code goforj.dev/sqlite/internal/engine/sqlpart3.callbackXsqlite3_result_error_code
func callbackXsqlite3_result_error_code() func(tls *libc.TLS, pCtx uintptr, errCode int32)

//go:linkname callbackXsqlite3_result_text16be goforj.dev/sqlite/internal/engine/sqlpart3.callbackXsqlite3_result_text16be
func callbackXsqlite3_result_text16be() func(tls *libc.TLS, pCtx uintptr, z uintptr, n int32, __ccgo_fp_xDel uintptr)

//go:linkname callbackXsqlite3_result_text16le goforj.dev/sqlite/internal/engine/sqlpart3.callbackXsqlite3_result_text16le
func callbackXsqlite3_result_text16le() func(tls *libc.TLS, pCtx uintptr, z uintptr, n int32, __ccgo_fp_xDel uintptr)

//go:linkname callbackXsqlite3_result_value goforj.dev/sqlite/internal/engine/sqlpart3.callbackXsqlite3_result_value
func callbackXsqlite3_result_value() func(tls *libc.TLS, pCtx uintptr, pValue uintptr)

//go:linkname callbackXsqlite3_result_zeroblob goforj.dev/sqlite/internal/engine/sqlpart3.callbackXsqlite3_result_zeroblob
func callbackXsqlite3_result_zeroblob() func(tls *libc.TLS, pCtx uintptr, n int32)

//go:linkname callbackXsqlite3_stmt_busy goforj.dev/sqlite/internal/engine/sqlpart3.callbackXsqlite3_stmt_busy
func callbackXsqlite3_stmt_busy() func(tls *libc.TLS, pStmt uintptr) (r int32)

//go:linkname callbackXsqlite3_str_errcode goforj.dev/sqlite/internal/engine/sqlbase.callbackXsqlite3_str_errcode
func callbackXsqlite3_str_errcode() func(tls *libc.TLS, p uintptr) (r int32)

//go:linkname callbackXsqlite3_str_length goforj.dev/sqlite/internal/engine/sqlbase.callbackXsqlite3_str_length
func callbackXsqlite3_str_length() func(tls *libc.TLS, p uintptr) (r int32)

//go:linkname callbackXsqlite3_strnicmp goforj.dev/sqlite/internal/engine/sqlpart8.callbackXsqlite3_strnicmp
func callbackXsqlite3_strnicmp() func(tls *libc.TLS, zLeft uintptr, zRight uintptr, N int32) (r int32)

//go:linkname callbackXsqlite3_uri_boolean goforj.dev/sqlite/internal/engine/sqlpart7.callbackXsqlite3_uri_boolean
func callbackXsqlite3_uri_boolean() func(tls *libc.TLS, zFilename uintptr, zParam uintptr, bDflt int32) (r int32)

//go:linkname callbackXsqlite3_value_encoding goforj.dev/sqlite/internal/engine/sqlpart8.callbackXsqlite3_value_encoding
func callbackXsqlite3_value_encoding() func(tls *libc.TLS, pVal uintptr) (r int32)

//go:linkname callbackXsqlite3_value_frombind goforj.dev/sqlite/internal/engine/sqlpart11.callbackXsqlite3_value_frombind
func callbackXsqlite3_value_frombind() func(tls *libc.TLS, pVal uintptr) (r int32)

//go:linkname callbackXsqlite3_value_nochange goforj.dev/sqlite/internal/engine/sqlpart6.callbackXsqlite3_value_nochange
func callbackXsqlite3_value_nochange() func(tls *libc.TLS, pVal uintptr) (r int32)

//go:linkname callbackXsqlite3_value_subtype goforj.dev/sqlite/internal/engine/sqlpart3.callbackXsqlite3_value_subtype
func callbackXsqlite3_value_subtype() func(tls *libc.TLS, pVal uintptr) (r uint32)

//go:linkname callbackXsqlite3_value_type goforj.dev/sqlite/internal/engine/sqlbase.callbackXsqlite3_value_type
func callbackXsqlite3_value_type() func(tls *libc.TLS, pVal uintptr) (r int32)

//go:linkname callbackXsqlite3_vtab_config goforj.dev/sqlite/internal/engine/sqlpart2.callbackXsqlite3_vtab_config
func callbackXsqlite3_vtab_config() func(tls *libc.TLS, db uintptr, op int32, va uintptr) (r int32)

//go:linkname callbackXsqlite3_database_file_object goforj.dev/sqlite/internal/engine/sqlpart9.callbackXsqlite3_database_file_object
func callbackXsqlite3_database_file_object() func(tls *libc.TLS, zName uintptr) (r uintptr)

//go:linkname callbackXsqlite3_vmprintf goforj.dev/sqlite/internal/engine/sqlbase.callbackXsqlite3_vmprintf
func callbackXsqlite3_vmprintf() func(tls *libc.TLS, zFormat uintptr, ap Tva_list) (r uintptr)

//go:linkname callbackXsqlite3_clear_bindings goforj.dev/sqlite/internal/engine/sqlpart11.callbackXsqlite3_clear_bindings
func callbackXsqlite3_clear_bindings() func(tls *libc.TLS, pStmt uintptr) (r int32)

//go:linkname callbackXsqlite3_expired goforj.dev/sqlite/internal/engine/sqlpart2.callbackXsqlite3_expired
func callbackXsqlite3_expired() func(tls *libc.TLS, pStmt uintptr) (r int32)

//go:linkname callbackXsqlite3_stmt_isexplain goforj.dev/sqlite/internal/engine/sqlpart9.callbackXsqlite3_stmt_isexplain
func callbackXsqlite3_stmt_isexplain() func(tls *libc.TLS, pStmt uintptr) (r int32)

//go:linkname callbackXsqlite3_stmt_readonly goforj.dev/sqlite/internal/engine/sqlpart11.callbackXsqlite3_stmt_readonly
func callbackXsqlite3_stmt_readonly() func(tls *libc.TLS, pStmt uintptr) (r int32)

//go:linkname callbackXsqlite3_transfer_bindings goforj.dev/sqlite/internal/engine/sqlpart5.callbackXsqlite3_transfer_bindings
func callbackXsqlite3_transfer_bindings() func(tls *libc.TLS, pFromStmt uintptr, pToStmt uintptr) (r int32)

//go:linkname callbackXsqlite3_auto_extension goforj.dev/sqlite/internal/engine/sqlpart3.callbackXsqlite3_auto_extension
func callbackXsqlite3_auto_extension() func(tls *libc.TLS, __ccgo_fp_xInit uintptr) (r int32)

//go:linkname callbackXsqlite3_backup_finish goforj.dev/sqlite/internal/engine/sqlpart10.callbackXsqlite3_backup_finish
func callbackXsqlite3_backup_finish() func(tls *libc.TLS, p uintptr) (r int32)

//go:linkname callbackXsqlite3_compileoption_get goforj.dev/sqlite/internal/engine/sqlpart5.callbackXsqlite3_compileoption_get
func callbackXsqlite3_compileoption_get() func(tls *libc.TLS, N int32) (r uintptr)

//go:linkname callbackXsqlite3_db_cacheflush goforj.dev/sqlite/internal/engine/sqlpart10.callbackXsqlite3_db_cacheflush
func callbackXsqlite3_db_cacheflush() func(tls *libc.TLS, db uintptr) (r int32)

//go:linkname callbackXsqlite3_db_name goforj.dev/sqlite/internal/engine/sqlpart4.callbackXsqlite3_db_name
func callbackXsqlite3_db_name() func(tls *libc.TLS, db uintptr, N int32) (r uintptr)

//go:linkname callbackXsqlite3_db_release_memory goforj.dev/sqlite/internal/engine/sqlpart8.callbackXsqlite3_db_release_memory
func callbackXsqlite3_db_release_memory() func(tls *libc.TLS, db uintptr) (r int32)

//go:linkname callbackXsqlite3_drop_modules goforj.dev/sqlite/internal/engine/sqlpart7.callbackXsqlite3_drop_modules
func callbackXsqlite3_drop_modules() func(tls *libc.TLS, db uintptr, azNames uintptr) (r int32)

//go:linkname callbackXsqlite3_free_table goforj.dev/sqlite/internal/engine/sqlpart9.callbackXsqlite3_free_table
func callbackXsqlite3_free_table() func(tls *libc.TLS, azResult uintptr)

//go:linkname callbackXsqlite3_get_clientdata goforj.dev/sqlite/internal/engine/sqlpart6.callbackXsqlite3_get_clientdata
func callbackXsqlite3_get_clientdata() func(tls *libc.TLS, db uintptr, zName uintptr) (r uintptr)

//go:linkname callbackXsqlite3_interrupt goforj.dev/sqlite/internal/engine/sqlpart4.callbackXsqlite3_interrupt
func callbackXsqlite3_interrupt() func(tls *libc.TLS, db uintptr)

//go:linkname callbackXsqlite3_is_interrupted goforj.dev/sqlite/internal/engine/sqlpart3.callbackXsqlite3_is_interrupted
func callbackXsqlite3_is_interrupted() func(tls *libc.TLS, db uintptr) (r int32)

//go:linkname callbackXsqlite3_limit goforj.dev/sqlite/internal/engine/sqlpart9.callbackXsqlite3_limit
func callbackXsqlite3_limit() func(tls *libc.TLS, db uintptr, limitId int32, newLimit int32) (r int32)

//go:linkname callbackXsqlite3_profile goforj.dev/sqlite/internal/engine/sqlpart7.callbackXsqlite3_profile
func callbackXsqlite3_profile() func(tls *libc.TLS, db uintptr, __ccgo_fp_xProfile uintptr, pArg uintptr) (r uintptr)

//go:linkname callbackXsqlite3_result_subtype goforj.dev/sqlite/internal/engine/sqlpart6.callbackXsqlite3_result_subtype
func callbackXsqlite3_result_subtype() func(tls *libc.TLS, pCtx uintptr, eSubtype uint32)

//go:linkname callbackXsqlite3_set_auxdata goforj.dev/sqlite/internal/engine/sqlpart11.callbackXsqlite3_set_auxdata
func callbackXsqlite3_set_auxdata() func(tls *libc.TLS, pCtx uintptr, iArg int32, pAux uintptr, __ccgo_fp_xDelete uintptr)

//go:linkname callbackXsqlite3_str_new goforj.dev/sqlite/internal/engine/sqlpart3.callbackXsqlite3_str_new
func callbackXsqlite3_str_new() func(tls *libc.TLS, db uintptr) (r uintptr)

//go:linkname callbackXsqlite3_trace_v2 goforj.dev/sqlite/internal/engine/sqlpart11.callbackXsqlite3_trace_v2
func callbackXsqlite3_trace_v2() func(tls *libc.TLS, db uintptr, mTrace uint32, __ccgo_fp_xTrace uintptr, pArg uintptr) (r int32)

//go:linkname callbackXsqlite3_txn_state goforj.dev/sqlite/internal/engine/sqlpart8.callbackXsqlite3_txn_state
func callbackXsqlite3_txn_state() func(tls *libc.TLS, db uintptr, zSchema uintptr) (r int32)

//go:linkname callbackXsqlite3_vtab_collation goforj.dev/sqlite/internal/engine/sqlpart7.callbackXsqlite3_vtab_collation
func callbackXsqlite3_vtab_collation() func(tls *libc.TLS, pIdxInfo uintptr, iCons int32) (r uintptr)

//go:linkname callbackXsqlite3_vtab_distinct goforj.dev/sqlite/internal/engine/sqlpart2.callbackXsqlite3_vtab_distinct
func callbackXsqlite3_vtab_distinct() func(tls *libc.TLS, pIdxInfo uintptr) (r int32)

//go:linkname callbackXsqlite3_vtab_in goforj.dev/sqlite/internal/engine/sqlpart7.callbackXsqlite3_vtab_in
func callbackXsqlite3_vtab_in() func(tls *libc.TLS, pIdxInfo uintptr, iCons int32, bHandle int32) (r int32)

//go:linkname callbackXsqlite3_vtab_rhs_value goforj.dev/sqlite/internal/engine/sqlpart7.callbackXsqlite3_vtab_rhs_value
func callbackXsqlite3_vtab_rhs_value() func(tls *libc.TLS, pIdxInfo uintptr, iCons int32, ppVal uintptr) (r int32)

//go:linkname callbackXsqlite3_wal_autocheckpoint goforj.dev/sqlite/internal/engine/sqlpart4.callbackXsqlite3_wal_autocheckpoint
func callbackXsqlite3_wal_autocheckpoint() func(tls *libc.TLS, db uintptr, nFrame int32) (r int32)

//go:linkname callbackXsqlite3_filename_journal goforj.dev/sqlite/internal/engine/sqlpart8.callbackXsqlite3_filename_journal
func callbackXsqlite3_filename_journal() func(tls *libc.TLS, zFilename uintptr) (r uintptr)

//go:linkname callbackXsqlite3_snprintf goforj.dev/sqlite/internal/engine/sqlbase.callbackXsqlite3_snprintf
func callbackXsqlite3_snprintf() func(tls *libc.TLS, n int32, zBuf uintptr, zFormat uintptr, va uintptr) (r uintptr)

//go:linkname callbackXsqlite3_str_value goforj.dev/sqlite/internal/engine/sqlbase.callbackXsqlite3_str_value
func callbackXsqlite3_str_value() func(tls *libc.TLS, p uintptr) (r uintptr)

//go:linkname callbackXsqlite3_uri_key goforj.dev/sqlite/internal/engine/sqlpart8.callbackXsqlite3_uri_key
func callbackXsqlite3_uri_key() func(tls *libc.TLS, zFilename uintptr, N int32) (r uintptr)

//go:linkname callbackXsqlite3_vsnprintf goforj.dev/sqlite/internal/engine/sqlpart11.callbackXsqlite3_vsnprintf
func callbackXsqlite3_vsnprintf() func(tls *libc.TLS, n int32, zBuf uintptr, zFormat uintptr, ap Tva_list) (r uintptr)

//go:linkname callbackXsqlite3_complete16 goforj.dev/sqlite/internal/engine/sqlpart2.callbackXsqlite3_complete16
func callbackXsqlite3_complete16() func(tls *libc.TLS, zSql uintptr) (r int32)

//go:linkname callbackXsqlite3_create_function16 goforj.dev/sqlite/internal/engine/sqlpart6.callbackXsqlite3_create_function16
func callbackXsqlite3_create_function16() func(tls *libc.TLS, db uintptr, zFunctionName uintptr, nArg int32, eTextRep int32, p uintptr, __ccgo_fp_xSFunc uintptr, __ccgo_fp_xStep uintptr, __ccgo_fp_xFinal uintptr) (r int32)

//go:linkname callbackXsqlite3_result_error16 goforj.dev/sqlite/internal/engine/sqlpart2.callbackXsqlite3_result_error16
func callbackXsqlite3_result_error16() func(tls *libc.TLS, pCtx uintptr, z uintptr, n int32)

//go:linkname callbackXsqlite3_value_bytes16 goforj.dev/sqlite/internal/engine/sqlpart8.callbackXsqlite3_value_bytes16
func callbackXsqlite3_value_bytes16() func(tls *libc.TLS, pVal uintptr) (r int32)

//go:linkname callbackXsqlite3_value_text16 goforj.dev/sqlite/internal/engine/sqlpart8.callbackXsqlite3_value_text16
func callbackXsqlite3_value_text16() func(tls *libc.TLS, pVal uintptr) (r uintptr)

//go:linkname callbackXsqlite3_soft_heap_limit64 goforj.dev/sqlite/internal/engine/sqlpart3.callbackXsqlite3_soft_heap_limit64
func callbackXsqlite3_soft_heap_limit64() func(tls *libc.TLS, n Tsqlite3_int64) (r Tsqlite3_int64)

//go:linkname callback_rbuVfsOpen goforj.dev/sqlite/internal/engine/sqlpart8.callback_rbuVfsOpen
func callback_rbuVfsOpen() func(tls *libc.TLS, pVfs uintptr, zName uintptr, pFile uintptr, flags int32, pOutFlags uintptr) (r int32)

//go:linkname callback_likeFunc goforj.dev/sqlite/internal/engine/sqlpart8.callback_likeFunc
func callback_likeFunc() func(tls *libc.TLS, context uintptr, argc int32, argv uintptr)

//go:linkname callback_noopStepFunc goforj.dev/sqlite/internal/engine/sqlpart2.callback_noopStepFunc
func callback_noopStepFunc() func(tls *libc.TLS, p uintptr, n int32, a uintptr)

const BTREE_DEFAULT_CACHE_SIZE = 3

const COLNAME_NAME = 0

const DBFLAG_InternalFunc = 32

const FTS5_SEGITER_ONETERM = 1

const LOCATE_NOERR = 2

const MEM_Int = 4

const MEM_Null = 1

const MEM_Real = 8

const OE_None = 0

const OMIT_TEMPDB = 0

const OP_AddImm = 87

const OP_Affinity = 97

const OP_AggStep = 163

const OP_Checkpoint = 3

const OP_CollSeq = 86

const OP_Column = 95

const OP_Concat = 112

const OP_Copy = 81

const OP_Eq = 54

const OP_Expire = 167

const OP_Found = 28

const OP_GetSubtype = 182

const OP_Goto = 9

const OP_IFindKey = 46

const OP_IdxGT = 41

const OP_IdxInsert = 139

const OP_IdxRowid = 143

const OP_If = 16

const OP_IfPos = 60

const OP_IfSizeBetween = 32

const OP_IncrVacuum = 63

const OP_Integer = 72

const OP_IntegrityCk = 156

const OP_IsNull = 51

const OP_IsType = 18

const OP_JournalMode = 4

const OP_MakeRecord = 98

const OP_MaxPgcnt = 180

const OP_Ne = 53

const OP_Next = 39

const OP_Noop = 188

const OP_NotNull = 52

const OP_Null = 76

const OP_OpenRead = 113

const OP_Pagecount = 179

const OP_RealAffinity = 88

const OP_ResultRow = 85

const OP_Rewind = 35

const OP_Rowid = 136

const OP_SeekRowid = 29

const OP_Sequence = 127

const OP_SetCookie = 101

const OP_SqlExec = 149

const OP_String8 = 118

const OP_VCheck = 175

const PENDING_LOCK = 3

const PragTyp_ANALYSIS_LIMIT = 1

const PragTyp_AUTO_VACUUM = 3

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

const SAVEPOINT_RELEASE = 1

const SAVEPOINT_ROLLBACK = 2

const SHARED_LOCK = 1

const SHARED_SIZE = 510

const SQLITE_ACCESS_READWRITE = 1

const SQLITE_AFF_NUMERIC = 67

const SQLITE_BUSY = 5

const SQLITE_CANTOPEN = 14

const SQLITE_CHECKPOINT_FULL = 1

const SQLITE_CHECKPOINT_PASSIVE = 0

const SQLITE_CHECKPOINT_RESTART = 2

const SQLITE_CHECKPOINT_TRUNCATE = 3

const SQLITE_CORRUPT = 11

const SQLITE_CacheSpill = 32

const SQLITE_DEFAULT_OPTIMIZE_LIMIT = 2000

const SQLITE_ECEL_DUP = 1

const SQLITE_ERROR = 1

const SQLITE_FCNTL_MMAP_SIZE = 18

const SQLITE_FCNTL_PRAGMA = 14

const SQLITE_INTEGRITY_CHECK_ERROR_MAX = 100

const SQLITE_JUMPIFNULL = 16

const SQLITE_LIMIT_WORKER_THREADS = 11

const SQLITE_MISUSE = 21

const SQLITE_MUTEX_FAST = 0

const SQLITE_MUTEX_STATIC_VFS1 = 11

const SQLITE_NOMEM = 7

const SQLITE_NULL = 5

const SQLITE_OK = 0

const SQLITE_PRAGMA = 19

const SQLITE_PREPARE_DONT_LOG = 16

const SQLITE_PREPARE_SAVESQL = 128

const SQLITE_TESTCTRL_ALWAYS = 13

const SQLITE_TESTCTRL_ASSERT = 12

const SQLITE_TESTCTRL_ATOF = 34

const SQLITE_TESTCTRL_BENIGN_MALLOC_HOOKS = 10

const SQLITE_TESTCTRL_BITVEC_TEST = 8

const SQLITE_TESTCTRL_BYTEORDER = 22

const SQLITE_TESTCTRL_EXTRA_SCHEMA_CHECKS = 29

const SQLITE_TESTCTRL_FAULT_INSTALL = 9

const SQLITE_TESTCTRL_FK_NO_ACTION = 7

const SQLITE_TESTCTRL_GETOPT = 16

const SQLITE_TESTCTRL_IMPOSTER = 25

const SQLITE_TESTCTRL_INTERNAL_FUNCTIONS = 17

const SQLITE_TESTCTRL_ISINIT = 23

const SQLITE_TESTCTRL_JSON_SELFCHECK = 14

const SQLITE_TESTCTRL_LOCALTIME_FAULT = 18

const SQLITE_TESTCTRL_LOGEST = 33

const SQLITE_TESTCTRL_NEVER_CORRUPT = 20

const SQLITE_TESTCTRL_ONCE_RESET_THRESHOLD = 19

const SQLITE_TESTCTRL_OPTIMIZATIONS = 15

const SQLITE_TESTCTRL_PENDING_BYTE = 11

const SQLITE_TESTCTRL_PRNG_RESTORE = 6

const SQLITE_TESTCTRL_PRNG_SAVE = 5

const SQLITE_TESTCTRL_PRNG_SEED = 28

const SQLITE_TESTCTRL_RESULT_INTREAL = 27

const SQLITE_TESTCTRL_SEEK_COUNT = 30

const SQLITE_TESTCTRL_SORTER_MMAP = 24

const SQLITE_TESTCTRL_TRACEFLAGS = 31

const SQLITE_TESTCTRL_VDBE_COVERAGE = 21

const SQLITE_TOOBIG = 18

const SQLITE_UTF16LE = 2

const SQLITE_UTF8 = 1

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

type TBenignMallocHooks = struct {
	FxBenignBegin uintptr
	FxBenignEnd   uintptr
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

type TFuncDefHash = struct{ Fa [23]uintptr }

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

type TRtreeCoord = struct {
	Fi [0]int32
	Fu [0]Tu32
	Ff TRtreeValue
}

type TRtreeDValue = float64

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

type Toff_t = int64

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

type Tsqlite3PrngType = struct {
	Fs   [16]Tu32
	Fout [64]Tu8
	Fn   Tu8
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

const VDBE_HALT_STATE = 3

func Xsqlite3_create_module(tls *libc.TLS, db uintptr, zName uintptr, pModule uintptr, pAux uintptr) (r int32) {
	return _createModule(tls, db, zName, pModule, pAux, uintptr(0))
}

func Xsqlite3_libversion(tls *libc.TLS) (r uintptr) {
	return uintptr(unsafe.Pointer(&Xsqlite3_version))
}

func Xsqlite3_malloc64(tls *libc.TLS, n Tsqlite3_uint64) (r uintptr) {
	if Xsqlite3_initialize(tls) != 0 {
		return uintptr(0)
	}
	return _sqlite3Malloc(tls, n)
}

func Xsqlite3_result_double(tls *libc.TLS, pCtx uintptr, rVal float64) {
	_sqlite3VdbeMemSetDouble(tls, (*Tsqlite3_context)(unsafe.Pointer(pCtx)).FpOut, rVal)
}

func Xsqlite3_str_appendf(tls *libc.TLS, p uintptr, zFormat uintptr, va uintptr) {
	var ap Tva_list
	ap = va
	Xsqlite3_str_vappendf(tls, p, zFormat, ap)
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

func __ccgo_fp(f interface{}) uintptr {
	type iface [2]uintptr
	return (*iface)(unsafe.Pointer(&f))[1]
}

func _cdateFunc(tls *libc.TLS, context uintptr, NotUsed int32, NotUsed2 uintptr) {
	_ = NotUsed
	_ = NotUsed2
	_dateFunc(tls, context, 0, uintptr(0))
}

func _ctimeFunc(tls *libc.TLS, context uintptr, NotUsed int32, NotUsed2 uintptr) {
	_ = NotUsed
	_ = NotUsed2
	_timeFunc(tls, context, 0, uintptr(0))
}

func _ctimestampFunc(tls *libc.TLS, context uintptr, NotUsed int32, NotUsed2 uintptr) {
	_ = NotUsed
	_ = NotUsed2
	_datetimeFunc(tls, context, 0, uintptr(0))
}

func _dbpageDisconnect(tls *libc.TLS, pVtab uintptr) (r int32) {
	Xsqlite3_free(tls, pVtab)
	return SQLITE_OK
}

func _fts5ApiRowid(tls *libc.TLS, pCtx uintptr) (r Tsqlite3_int64) {
	return _fts5CursorRowid(tls, pCtx)
}

func _fts5BeginMethod(tls *libc.TLS, pVtab uintptr) (r int32) {
	var rc int32
	rc = _fts5NewTransaction(tls, pVtab)
	if rc == SQLITE_OK {
	}
	return rc
}

func _fts5ChunkIterate(tls *libc.TLS, p uintptr, pSeg uintptr, pCtx uintptr, __ccgo_fp_xChunk uintptr) {
	var nChunk, nRem, pgno, pgnoSave, v2 int32
	var pChunk, pData uintptr
	var v1 int64
	nRem = (*TFts5SegIter)(unsafe.Pointer(pSeg)).FnPos
	pData = uintptr(0)
	pChunk = (*TFts5Data)(unsafe.Pointer((*TFts5SegIter)(unsafe.Pointer(pSeg)).FpLeaf)).Fp + uintptr((*TFts5SegIter)(unsafe.Pointer(pSeg)).FiLeafOffset)
	if int64(nRem) < int64((*TFts5Data)(unsafe.Pointer((*TFts5SegIter)(unsafe.Pointer(pSeg)).FpLeaf)).FszLeaf)-(*TFts5SegIter)(unsafe.Pointer(pSeg)).FiLeafOffset {
		v1 = int64(nRem)
	} else {
		v1 = int64((*TFts5Data)(unsafe.Pointer((*TFts5SegIter)(unsafe.Pointer(pSeg)).FpLeaf)).FszLeaf) - (*TFts5SegIter)(unsafe.Pointer(pSeg)).FiLeafOffset
	}
	nChunk = int32(v1)
	pgno = (*TFts5SegIter)(unsafe.Pointer(pSeg)).FiLeafPgno
	pgnoSave = 0
	if (*TFts5SegIter)(unsafe.Pointer(pSeg)).Fflags&2 == 0 {
		pgnoSave = pgno + 1
	}
	for int32(1) != 0 {
		(*(*func(*libc.TLS, uintptr, uintptr, uintptr, int32))(unsafe.Pointer(&struct{ uintptr }{__ccgo_fp_xChunk})))(tls, p, pCtx, pChunk, nChunk)
		nRem = nRem - nChunk
		_fts5DataRelease(tls, pData)
		if nRem <= 0 {
			break
		} else {
			if (*TFts5SegIter)(unsafe.Pointer(pSeg)).FpSeg == 0 {
				_fts5IndexCorruptIdx(tls, p)
				return
			} else {
				pgno = pgno + 1
				pData = _fts5LeafRead(tls, p, int64((*TFts5StructureSegment)(unsafe.Pointer((*TFts5SegIter)(unsafe.Pointer(pSeg)).FpSeg)).FiSegid)<<int32(37)+int64(0)+int64(0)+int64(pgno))
				if pData == 0 {
					break
				}
				pChunk = (*TFts5Data)(unsafe.Pointer(pData)).Fp + 4
				if nRem < (*TFts5Data)(unsafe.Pointer(pData)).FszLeaf-4 {
					v2 = nRem
				} else {
					v2 = (*TFts5Data)(unsafe.Pointer(pData)).FszLeaf - 4
				}
				nChunk = v2
				if pgno == pgnoSave {
					(*TFts5SegIter)(unsafe.Pointer(pSeg)).FpNextLeaf = pData
					pData = uintptr(0)
				}
			}
		}
	}
}

func _fts5CommitMethod(tls *libc.TLS, pVtab uintptr) (r int32) {
	_ = pVtab
	return SQLITE_OK
}

func _fts5DataRelease(tls *libc.TLS, pData uintptr) {
	Xsqlite3_free(tls, pData)
}

func _fts5DisconnectMethod(tls *libc.TLS, pVtab uintptr) (r int32) {
	_fts5FreeVtab(tls, pVtab)
	return SQLITE_OK
}

func _fts5DlidxIterPgno(tls *libc.TLS, pIter uintptr) (r int32) {
	return (*(*TFts5DlidxLvl)(unsafe.Pointer(pIter + 8))).FiLeafPgno
}

func _fts5OpenMethod(tls *libc.TLS, pVTab uintptr, ppCsr uintptr) int32 {
	return _fts5OpenMethod__ccgo_gp(tls, pVTab, unsafe.Pointer(ppCsr))
}

func _fts5VocabDestroyMethod(tls *libc.TLS, pVtab uintptr) (r int32) {
	var pTab uintptr
	pTab = pVtab
	Xsqlite3_free(tls, pTab)
	return SQLITE_OK
}

func _fts5VocabDisconnectMethod(tls *libc.TLS, pVtab uintptr) (r int32) {
	var pTab uintptr
	pTab = pVtab
	Xsqlite3_free(tls, pTab)
	return SQLITE_OK
}

func _fts5VocabEofMethod(tls *libc.TLS, pCursor uintptr) (r int32) {
	var pCsr uintptr
	pCsr = pCursor
	return (*TFts5VocabCursor)(unsafe.Pointer(pCsr)).FbEof
}

func _geopolyDebugFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr) {
	_ = context
	_ = argc
	_ = argv
}

func _jsonArrayFinal(tls *libc.TLS, ctx uintptr) {
	_jsonArrayCompute(tls, ctx, int32(1))
}

func _jsonArrayValue(tls *libc.TLS, ctx uintptr) {
	_jsonArrayCompute(tls, ctx, 0)
}

func _jsonObjectFinal(tls *libc.TLS, ctx uintptr) {
	_jsonObjectCompute(tls, ctx, int32(1))
}

func _jsonObjectValue(tls *libc.TLS, ctx uintptr) {
	_jsonObjectCompute(tls, ctx, 0)
}

func _memdbDeviceCharacteristics(tls *libc.TLS, pFile uintptr) (r int32) {
	_ = pFile
	return int32(5633)
}

func _memdbSync(tls *libc.TLS, pFile uintptr, flags int32) (r int32) {
	_ = pFile
	_ = flags
	return SQLITE_OK
}

func _memjrnlSync(tls *libc.TLS, pJfd uintptr, flags int32) (r int32) {
	_ = pJfd
	_ = flags
	return SQLITE_OK
}

func _minMaxFinalize(tls *libc.TLS, context uintptr) {
	_minMaxValueFinalize(tls, context, 0)
}

func _minMaxValue(tls *libc.TLS, context uintptr) {
	_minMaxValueFinalize(tls, context, int32(1))
}

func _noopMutexAlloc(tls *libc.TLS, id int32) (r uintptr) {
	_ = id
	return uintptr(8)
}

func _noopMutexEnd(tls *libc.TLS) (r int32) {
	return SQLITE_OK
}

func _noopMutexEnter(tls *libc.TLS, p uintptr) {
	_ = p
	return
}

func _noopMutexFree(tls *libc.TLS, p uintptr) {
	_ = p
	return
}

func _noopMutexInit(tls *libc.TLS) (r int32) {
	return SQLITE_OK
}

func _noopMutexLeave(tls *libc.TLS, p uintptr) {
	_ = p
	return
}

func _noopMutexTry(tls *libc.TLS, p uintptr) (r int32) {
	_ = p
	return SQLITE_OK
}

func _noopValueFunc(tls *libc.TLS, p uintptr) {
	_ = p
}

func _pragmaVtabClose(tls *libc.TLS, cur uintptr) (r int32) {
	var pCsr uintptr
	pCsr = cur
	_pragmaVtabCursorClear(tls, pCsr)
	Xsqlite3_free(tls, pCsr)
	return SQLITE_OK
}

func _pragmaVtabDisconnect(tls *libc.TLS, pVtab uintptr) (r int32) {
	var pTab uintptr
	pTab = pVtab
	Xsqlite3_free(tls, pTab)
	return SQLITE_OK
}

func _rbuVfsGetLastError(tls *libc.TLS, pVfs uintptr, a int32, b uintptr) (r int32) {
	_ = pVfs
	_ = a
	_ = b
	return 0
}

func _rtreeDisconnect(tls *libc.TLS, pVtab uintptr) (r int32) {
	_rtreeRelease(tls, pVtab)
	return SQLITE_OK
}

func _rtreeRollback(tls *libc.TLS, pVtab uintptr) (r int32) {
	return _rtreeEndTransaction(tls, pVtab)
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

func _sqlite3BenignMallocHooks(tls *libc.TLS, __ccgo_fp_xBenignBegin uintptr, __ccgo_fp_xBenignEnd uintptr) {
	_sqlite3Hooks.FxBenignBegin = __ccgo_fp_xBenignBegin
	_sqlite3Hooks.FxBenignEnd = __ccgo_fp_xBenignEnd
}

func _sqlite3BitvecTest(tls *libc.TLS, p uintptr, i Tu32) (r int32) {
	return libc.BoolInt32(p != 0 && _sqlite3BitvecTestNotNull(tls, p, i) != 0)
}

func _sqlite3Fts5Init(tls *libc.TLS, db uintptr) (r int32) {
	return _fts5Init(tls, db)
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

func _sqlite3MemFree(tls *libc.TLS, pPrior uintptr) {
	var p uintptr
	p = pPrior
	p -= 8
	libc.Xfree(tls, p)
}

func _sqlite3MemInit(tls *libc.TLS, NotUsed uintptr) (r int32) {
	_ = NotUsed
	return SQLITE_OK
}

func _sqlite3MemRoundup(tls *libc.TLS, n int32) (r int32) {
	return (n + 7) & int32(-8)
}

func _sqlite3MemShutdown(tls *libc.TLS, NotUsed uintptr) {
	_ = NotUsed
	return
}

func _sqlite3PagerGetData(tls *libc.TLS, pPg uintptr) (r uintptr) {
	return (*TDbPage)(unsafe.Pointer(pPg)).FpData
}

func _sqlite3PagerUnref(tls *libc.TLS, pPg uintptr) {
	if pPg != 0 {
		_sqlite3PagerUnrefNotNull(tls, pPg)
	}
}

func _sqlite3ResolvePartIdxLabel(tls *libc.TLS, pParse uintptr, iLabel int32) {
	if iLabel != 0 {
		_sqlite3VdbeResolveLabel(tls, (*TParse)(unsafe.Pointer(pParse)).FpVdbe, iLabel)
	}
}

func _sqlite3TestExtInit(tls *libc.TLS, db uintptr) (r int32) {
	_ = db
	return _sqlite3FaultSim(tls, int32(500))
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

func _sqlite3VdbeLeave(tls *libc.TLS, p uintptr) {
	if (*TVdbe)(unsafe.Pointer(p)).FlockMask == 0 {
		return
	}
	_vdbeLeave(tls, p)
}

func _sqlite3VdbeLoadString(tls *libc.TLS, p uintptr, iDest int32, zStr uintptr) (r int32) {
	return _sqlite3VdbeAddOp4(tls, p, int32(OP_String8), 0, iDest, 0, zStr, 0)
}

func _sqlite3VdbeRunOnlyOnce(tls *libc.TLS, p uintptr) {
	_sqlite3VdbeAddOp2(tls, p, int32(OP_Expire), int32(1), int32(1))
}

func _sqlite3_prepare_v3__ccgo_gp(tls *libc.TLS, db uintptr, zSql uintptr, nBytes int32, prepFlags uint32, ppStmt unsafe.Pointer, pzTail uintptr) (r int32) {
	var rc int32
	rc = _sqlite3LockAndPrepare(tls, db, zSql, nBytes, uint32(SQLITE_PREPARE_SAVESQL)|prepFlags&63, uintptr(0), ppStmt, unsafe.Pointer(pzTail))
	return rc
}

func _statDisconnect(tls *libc.TLS, pVtab uintptr) (r int32) {
	Xsqlite3_free(tls, pVtab)
	return SQLITE_OK
}

func _subjournalPageIfRequired(tls *libc.TLS, pPg uintptr) (r int32) {
	if _subjRequiresPage(tls, pPg) != 0 {
		return _subjournalPage(tls, pPg)
	} else {
		return SQLITE_OK
	}
	return r
}

func _xCeil(tls *libc.TLS, x float64) (r float64) {
	return libc.Xceil(tls, x)
}

func _xFloor(tls *libc.TLS, x float64) (r float64) {
	return libc.Xfloor(tls, x)
}

func _sqlite3Pragma(tls *libc.TLS, pParse uintptr, pId1 uintptr, pId2 uintptr, pValue uintptr, minusFlag int32) {
	bp := tls.Alloc(192)
	defer tls.Free(192)
	var a1, a11, addr, addr1, addrCkFault, addrCkOk, addrOk, addrTop, b, bStrict, ckUniq, cnt, doTypeCheck, eAuto, eMode, eMode1, eMode2, i, i1, i10, i2, i3, i4, i5, i6, i7, i8, i9, iAddr, iAddr1, iBt, iCol, iCol1, iCookie, iDataCur, iDb, iDbLast, iEnd, iIdxCur, iIdxDb, iLevel, iReg, iTab, iTabCur, iTabDb, iTabDb1, ii, ii1, ii2, ii3, ii4, initNCol, isHidden, isQuick, j2, j3, j4, jmp, jmp2, jmp21, jmp3, jmp31, jmp4, jmp5, jmp6, jmp61, jmp7, k, k3, kk, label6, labelError, labelOk, loopTop, mx, mxCol, n, nBtree, nCheck, nHidden, nIndex, nLimit, p11, p3, p4, r1, r11, r2, rc, regResult, regRow, showInternFunc, size, size1, size2, uniqOk, x1, v2 int32
	var aOp, aOp1, aOp2, aOp3, aOp4, aOp5, aRoot, aiCols, db, j, j1, k1, k2, k4, p, p1, pBt, pBt1, pBt2, pCheck, pCol, pCol1, pColExpr, pColl, pDb, pDfltValue, pDummy, pEnc, pFK, pFK1, pHash, pId, pIdx, pIdx1, pIdx2, pIdx3, pIdx4, pIdx5, pIdx6, pIdx7, pMod, pObjTab, pPager, pPager1, pParent, pPk, pPk1, pPragma, pPrior, pSchema, pTab, pTab1, pTab10, pTab11, pTab12, pTab2, pTab3, pTab4, pTab5, pTab6, pTab7, pTab8, pTab9, pTbls, pVTab, v, x2, zDb, zErr, zErr1, zErr2, zLeft, zMod, zMode, zOpt, zRet, zRight, zSql, zSubSql, zType, v1, v5 uintptr
	var azOrigin [3]uintptr
	var cnum Ti16
	var enc Tu8
	var iPrior Tsqlite3_int64
	var iRange, szThreshold TLogEst
	var mask Tu64
	var opMask Tu32
	var _ Tsqlite3_int64
	var _ Tsqlite3_int64
	var _ Tsqlite3_int64
	var _ Tsqlite3_int64
	var _ [4]uintptr
	var _ Ti64
	var _ int32
	var _ int32
	var _ int32
	var _ int32
	var _ int32
	var _ Tsqlite3_int64
	var _ Ti64
	zLeft = uintptr(0)
	zRight = uintptr(0)
	zDb = uintptr(0)
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	v = _sqlite3GetVdbe(tls, pParse)
	if v == 0 {
		return
	}
	_sqlite3VdbeRunOnlyOnce(tls, v)
	(*TParse)(unsafe.Pointer(pParse)).FnMem = int32(2)
	iDb = _sqlite3TwoPartName(tls, pParse, pId1, pId2, unsafe.Pointer(&pId))
	if iDb < 0 {
		return
	}
	pDb = (*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb)*32
	if iDb == 1 && _sqlite3OpenTempDatabase(tls, unsafe.Pointer(pParse)) != 0 {
		return
	}
	zLeft = _sqlite3NameFromToken(tls, db, unsafe.Pointer(pId))
	if !(zLeft != 0) {
		return
	}
	if minusFlag != 0 {
		zRight = _sqlite3MPrintf(tls, db, __ccgo_ts+19327, libc.VaList(bp+120, pValue))
	} else {
		zRight = _sqlite3NameFromToken(tls, db, unsafe.Pointer(pValue))
	}
	if (*TToken)(unsafe.Pointer(pId2)).Fn > 0 {
		v1 = (*TDb)(unsafe.Pointer(pDb)).FzDbSName
	} else {
		v1 = uintptr(0)
	}
	zDb = v1
	if _sqlite3AuthCheck(tls, pParse, int32(SQLITE_PRAGMA), zLeft, zRight, zDb) != 0 {
		goto pragma_out
	}
	(*(*[4]uintptr)(unsafe.Pointer(bp)))[0] = uintptr(0)
	(*(*[4]uintptr)(unsafe.Pointer(bp)))[int32(1)] = zLeft
	(*(*[4]uintptr)(unsafe.Pointer(bp)))[int32(2)] = zRight
	(*(*[4]uintptr)(unsafe.Pointer(bp)))[int32(3)] = uintptr(0)
	(*Tsqlite3)(unsafe.Pointer(db)).FbusyHandler.FnBusy = 0
	rc = Xsqlite3_file_control(tls, db, zDb, int32(SQLITE_FCNTL_PRAGMA), bp)
	if rc == SQLITE_OK {
		_sqlite3VdbeSetNumCols(tls, v, int32(1))
		_sqlite3VdbeSetColName(tls, v, 0, COLNAME_NAME, (*(*[4]uintptr)(unsafe.Pointer(bp)))[0], uintptr(18446744073709551615))
		_returnSingleText(tls, v, (*(*[4]uintptr)(unsafe.Pointer(bp)))[0])
		Xsqlite3_free(tls, (*(*[4]uintptr)(unsafe.Pointer(bp)))[0])
		goto pragma_out
	}
	if rc != 12 {
		if (*(*[4]uintptr)(unsafe.Pointer(bp)))[0] != 0 {
			_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+3982, libc.VaList(bp+120, (*(*[4]uintptr)(unsafe.Pointer(bp)))[0]))
			Xsqlite3_free(tls, (*(*[4]uintptr)(unsafe.Pointer(bp)))[0])
		}
		(*TParse)(unsafe.Pointer(pParse)).FnErr = (*TParse)(unsafe.Pointer(pParse)).FnErr + 1
		(*TParse)(unsafe.Pointer(pParse)).Frc = rc
		goto pragma_out
	}
	pPragma = _pragmaLocate(tls, zLeft)
	if pPragma == 0 {
		goto pragma_out
	}
	if int32((*TPragmaName)(unsafe.Pointer(pPragma)).FmPragFlg)&1 != 0 {
		if _sqlite3ReadSchema(tls, pParse) != 0 {
			goto pragma_out
		}
	}
	if int32((*TPragmaName)(unsafe.Pointer(pPragma)).FmPragFlg)&2 == 0 && (int32((*TPragmaName)(unsafe.Pointer(pPragma)).FmPragFlg)&4 == 0 || zRight == 0) {
		_setPragmaResultColumnNames(tls, v, pPragma)
	}
	switch int32((*TPragmaName)(unsafe.Pointer(pPragma)).FePragTyp) {
	case int32(PragTyp_DEFAULT_CACHE_SIZE):
		_sqlite3VdbeUsesBtree(tls, v, iDb)
		if !(zRight != 0) {
			*(*int32)(unsafe.Pointer(pParse + 60)) += int32(2)
			aOp = _sqlite3VdbeAddOpList(tls, v, int32(uint64(36)/uint64(4)), uintptr(unsafe.Pointer(&_getCacheSize)), _iLn3)
			if 0 != 0 {
				break
			}
			(*(*TVdbeOp)(unsafe.Pointer(aOp))).Fp1 = iDb
			(*(*TVdbeOp)(unsafe.Pointer(aOp + 1*24))).Fp1 = iDb
			(*(*TVdbeOp)(unsafe.Pointer(aOp + 6*24))).Fp1 = -int32(2000)
		} else {
			size = _sqlite3AbsInt32(tls, _sqlite3Atoi(tls, zRight))
			_sqlite3BeginWriteOperation(tls, pParse, 0, iDb)
			_sqlite3VdbeAddOp3(tls, v, int32(OP_SetCookie), iDb, int32(BTREE_DEFAULT_CACHE_SIZE), size)
			(*TSchema)(unsafe.Pointer((*TDb)(unsafe.Pointer(pDb)).FpSchema)).Fcache_size = size
			_sqlite3BtreeSetCacheSize(tls, (*TDb)(unsafe.Pointer(pDb)).FpBt, (*TSchema)(unsafe.Pointer((*TDb)(unsafe.Pointer(pDb)).FpSchema)).Fcache_size)
		}
		break
		fallthrough
	case int32(PragTyp_PAGE_SIZE):
		pBt = (*TDb)(unsafe.Pointer(pDb)).FpBt
		if !(zRight != 0) {
			if pBt != 0 {
				v2 = _sqlite3BtreeGetPageSize(tls, pBt)
			} else {
				v2 = 0
			}
			size1 = v2
			_returnSingleInt(tls, v, int64(size1))
		} else {
			(*Tsqlite3)(unsafe.Pointer(db)).FnextPagesize = _sqlite3Atoi(tls, zRight)
			if int32(SQLITE_NOMEM) == _sqlite3BtreeSetPageSize(tls, pBt, (*Tsqlite3)(unsafe.Pointer(db)).FnextPagesize, 0, 0) {
				_sqlite3OomFault(tls, db)
			}
		}
		break
		fallthrough
	case int32(PragTyp_SECURE_DELETE):
		pBt1 = (*TDb)(unsafe.Pointer(pDb)).FpBt
		b = -int32(1)
		if zRight != 0 {
			if Xsqlite3_stricmp(tls, zRight, __ccgo_ts+19331) == 0 {
				b = int32(2)
			} else {
				b = int32(_sqlite3GetBoolean(tls, zRight, uint8(0)))
			}
		}
		if (*TToken)(unsafe.Pointer(pId2)).Fn == 0 && b >= 0 {
			ii = 0
			for {
				if !(ii < (*Tsqlite3)(unsafe.Pointer(db)).FnDb) {
					break
				}
				_sqlite3BtreeSecureDelete(tls, (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(ii)*32))).FpBt, b)
				goto _3
			_3:
				;
				ii = ii + 1
			}
		}
		b = _sqlite3BtreeSecureDelete(tls, pBt1, b)
		_returnSingleInt(tls, v, int64(b))
		break
		fallthrough
	case int32(PragTyp_PAGE_COUNT):
		*(*Ti64)(unsafe.Pointer(bp + 32)) = 0
		_sqlite3CodeVerifySchema(tls, pParse, iDb)
		v1 = pParse + 60
		*(*int32)(unsafe.Pointer(v1)) = *(*int32)(unsafe.Pointer(v1)) + 1
		v2 = *(*int32)(unsafe.Pointer(v1))
		iReg = v2
		if int32(_sqlite3UpperToLower[uint8(*(*int8)(unsafe.Pointer(zLeft)))]) == 112 {
			_sqlite3VdbeAddOp2(tls, v, int32(OP_Pagecount), iDb, iReg)
		} else {
			if zRight != 0 && _sqlite3DecOrHexToI64(tls, zRight, bp+32) == 0 {
				if *(*Ti64)(unsafe.Pointer(bp + 32)) < 0 {
					*(*Ti64)(unsafe.Pointer(bp + 32)) = 0
				} else {
					if *(*Ti64)(unsafe.Pointer(bp + 32)) > int64(4294967294) {
						*(*Ti64)(unsafe.Pointer(bp + 32)) = int64(4294967294)
					}
				}
			} else {
				*(*Ti64)(unsafe.Pointer(bp + 32)) = 0
			}
			_sqlite3VdbeAddOp3(tls, v, int32(OP_MaxPgcnt), iDb, iReg, int32(*(*Ti64)(unsafe.Pointer(bp + 32))))
		}
		_sqlite3VdbeAddOp2(tls, v, int32(OP_ResultRow), iReg, int32(1))
		break
		fallthrough
	case int32(PragTyp_LOCKING_MODE):
		zRet = __ccgo_ts + 19122
		eMode = _getLockingMode(tls, zRight)
		if (*TToken)(unsafe.Pointer(pId2)).Fn == 0 && eMode == -int32(1) {
			eMode = int32((*Tsqlite3)(unsafe.Pointer(db)).FdfltLockMode)
		} else {
			if (*TToken)(unsafe.Pointer(pId2)).Fn == 0 {
				ii1 = int32(2)
				for {
					if !(ii1 < (*Tsqlite3)(unsafe.Pointer(db)).FnDb) {
						break
					}
					pPager = _sqlite3BtreePager(tls, (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(ii1)*32))).FpBt)
					_sqlite3PagerLockingMode(tls, pPager, eMode)
					goto _6
				_6:
					;
					ii1 = ii1 + 1
				}
				(*Tsqlite3)(unsafe.Pointer(db)).FdfltLockMode = uint8(eMode)
			}
			pPager = _sqlite3BtreePager(tls, (*TDb)(unsafe.Pointer(pDb)).FpBt)
			eMode = _sqlite3PagerLockingMode(tls, pPager, eMode)
		}
		if eMode == 1 {
			zRet = __ccgo_ts + 19112
		}
		_returnSingleText(tls, v, zRet)
		break
		fallthrough
	case int32(PragTyp_JOURNAL_MODE):
		if zRight == 0 {
			eMode1 = -int32(1)
		} else {
			n = _sqlite3Strlen30(tls, zRight)
			eMode1 = 0
			for {
				v1 = _sqlite3JournalModename(tls, eMode1)
				zMode = v1
				if !(v1 != 0) {
					break
				}
				if Xsqlite3_strnicmp(tls, zRight, zMode, n) == 0 {
					break
				}
				goto _7
			_7:
				;
				eMode1 = eMode1 + 1
			}
			if !(zMode != 0) {
				eMode1 = -int32(1)
			}
			if eMode1 == 2 && (*Tsqlite3)(unsafe.Pointer(db)).Fflags&268435456 != 0 {
				eMode1 = -int32(1)
			}
		}
		if eMode1 == -int32(1) && (*TToken)(unsafe.Pointer(pId2)).Fn == 0 {
			iDb = 0
			(*TToken)(unsafe.Pointer(pId2)).Fn = uint32(1)
		}
		ii2 = (*Tsqlite3)(unsafe.Pointer(db)).FnDb - 1
		for {
			if !(ii2 >= 0) {
				break
			}
			if (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(ii2)*32))).FpBt != 0 && (ii2 == iDb || (*TToken)(unsafe.Pointer(pId2)).Fn == 0) {
				_sqlite3VdbeUsesBtree(tls, v, ii2)
				_sqlite3VdbeAddOp3(tls, v, int32(OP_JournalMode), ii2, int32(1), eMode1)
			}
			goto _9
		_9:
			;
			ii2 = ii2 - 1
		}
		_sqlite3VdbeAddOp2(tls, v, int32(OP_ResultRow), int32(1), int32(1))
		break
		fallthrough
	case int32(PragTyp_JOURNAL_SIZE_LIMIT):
		pPager1 = _sqlite3BtreePager(tls, (*TDb)(unsafe.Pointer(pDb)).FpBt)
		*(*Ti64)(unsafe.Pointer(bp + 40)) = int64(-int32(2))
		if zRight != 0 {
			_sqlite3DecOrHexToI64(tls, zRight, bp+40)
			if *(*Ti64)(unsafe.Pointer(bp + 40)) < -1 {
				*(*Ti64)(unsafe.Pointer(bp + 40)) = int64(-int32(1))
			}
		}
		*(*Ti64)(unsafe.Pointer(bp + 40)) = _sqlite3PagerJournalSizeLimit(tls, pPager1, *(*Ti64)(unsafe.Pointer(bp + 40)))
		_returnSingleInt(tls, v, *(*Ti64)(unsafe.Pointer(bp + 40)))
		break
		fallthrough
	case int32(PragTyp_AUTO_VACUUM):
		pBt2 = (*TDb)(unsafe.Pointer(pDb)).FpBt
		if !(zRight != 0) {
			_returnSingleInt(tls, v, int64(_sqlite3BtreeGetAutoVacuum(tls, pBt2)))
		} else {
			eAuto = _getAutoVacuum(tls, zRight)
			(*Tsqlite3)(unsafe.Pointer(db)).FnextAutovac = int8(uint8(eAuto))
			rc = _sqlite3BtreeSetAutoVacuum(tls, pBt2, eAuto)
			if rc == SQLITE_OK && (eAuto == 1 || eAuto == 2) {
				iAddr = _sqlite3VdbeCurrentAddr(tls, v)
				aOp1 = _sqlite3VdbeAddOpList(tls, v, int32(uint64(20)/uint64(4)), uintptr(unsafe.Pointer(&_setMeta6)), _iLn11)
				if 0 != 0 {
					break
				}
				(*(*TVdbeOp)(unsafe.Pointer(aOp1))).Fp1 = iDb
				(*(*TVdbeOp)(unsafe.Pointer(aOp1 + 1*24))).Fp1 = iDb
				(*(*TVdbeOp)(unsafe.Pointer(aOp1 + 2*24))).Fp2 = iAddr + 4
				(*(*TVdbeOp)(unsafe.Pointer(aOp1 + 4*24))).Fp1 = iDb
				(*(*TVdbeOp)(unsafe.Pointer(aOp1 + 4*24))).Fp3 = eAuto - 1
				_sqlite3VdbeUsesBtree(tls, v, iDb)
			}
		}
		break
		fallthrough
	case int32(PragTyp_INCREMENTAL_VACUUM):
		*(*int32)(unsafe.Pointer(bp + 48)) = 0
		if zRight == 0 || !(_sqlite3GetInt32(tls, zRight, bp+48) != 0) || *(*int32)(unsafe.Pointer(bp + 48)) <= 0 {
			*(*int32)(unsafe.Pointer(bp + 48)) = int32(0x7fffffff)
		}
		_sqlite3BeginWriteOperation(tls, pParse, 0, iDb)
		_sqlite3VdbeAddOp2(tls, v, int32(OP_Integer), *(*int32)(unsafe.Pointer(bp + 48)), int32(1))
		addr = _sqlite3VdbeAddOp1(tls, v, int32(OP_IncrVacuum), iDb)
		_sqlite3VdbeAddOp1(tls, v, int32(OP_ResultRow), int32(1))
		_sqlite3VdbeAddOp2(tls, v, int32(OP_AddImm), int32(1), -int32(1))
		_sqlite3VdbeAddOp2(tls, v, int32(OP_IfPos), int32(1), addr)
		_sqlite3VdbeJumpHere(tls, v, addr)
		break
		fallthrough
	case int32(PragTyp_CACHE_SIZE):
		if !(zRight != 0) {
			_returnSingleInt(tls, v, int64((*TSchema)(unsafe.Pointer((*TDb)(unsafe.Pointer(pDb)).FpSchema)).Fcache_size))
		} else {
			size2 = _sqlite3Atoi(tls, zRight)
			(*TSchema)(unsafe.Pointer((*TDb)(unsafe.Pointer(pDb)).FpSchema)).Fcache_size = size2
			_sqlite3BtreeSetCacheSize(tls, (*TDb)(unsafe.Pointer(pDb)).FpBt, (*TSchema)(unsafe.Pointer((*TDb)(unsafe.Pointer(pDb)).FpSchema)).Fcache_size)
		}
		break
		fallthrough
	case int32(PragTyp_CACHE_SPILL):
		if !(zRight != 0) {
			if (*Tsqlite3)(unsafe.Pointer(db)).Fflags&32 == 0 {
				v2 = 0
			} else {
				v2 = _sqlite3BtreeSetSpillSize(tls, (*TDb)(unsafe.Pointer(pDb)).FpBt, 0)
			}
			_returnSingleInt(tls, v, int64(v2))
		} else {
			*(*int32)(unsafe.Pointer(bp + 52)) = int32(1)
			if _sqlite3GetInt32(tls, zRight, bp+52) != 0 {
				_sqlite3BtreeSetSpillSize(tls, (*TDb)(unsafe.Pointer(pDb)).FpBt, *(*int32)(unsafe.Pointer(bp + 52)))
			}
			if _sqlite3GetBoolean(tls, zRight, libc.BoolUint8(*(*int32)(unsafe.Pointer(bp + 52)) != 0)) != 0 {
				*(*Tu64)(unsafe.Pointer(db + 48)) |= uint64(SQLITE_CacheSpill)
			} else {
				*(*Tu64)(unsafe.Pointer(db + 48)) &= uint64(18446744073709551583)
			}
			_setAllPagerFlags(tls, db)
		}
		break
		fallthrough
	case int32(PragTyp_MMAP_SIZE):
		if zRight != 0 {
			_sqlite3DecOrHexToI64(tls, zRight, bp+56)
			if *(*Tsqlite3_int64)(unsafe.Pointer(bp + 56)) < 0 {
				*(*Tsqlite3_int64)(unsafe.Pointer(bp + 56)) = _sqlite3Config.FszMmap
			}
			if (*TToken)(unsafe.Pointer(pId2)).Fn == 0 {
				(*Tsqlite3)(unsafe.Pointer(db)).FszMmap = *(*Tsqlite3_int64)(unsafe.Pointer(bp + 56))
			}
			ii3 = (*Tsqlite3)(unsafe.Pointer(db)).FnDb - 1
			for {
				if !(ii3 >= 0) {
					break
				}
				if (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(ii3)*32))).FpBt != 0 && (ii3 == iDb || (*TToken)(unsafe.Pointer(pId2)).Fn == 0) {
					_sqlite3BtreeSetMmapLimit(tls, (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(ii3)*32))).FpBt, *(*Tsqlite3_int64)(unsafe.Pointer(bp + 56)))
				}
				goto _11
			_11:
				;
				ii3 = ii3 - 1
			}
		}
		*(*Tsqlite3_int64)(unsafe.Pointer(bp + 56)) = int64(-int32(1))
		rc = Xsqlite3_file_control(tls, db, zDb, int32(SQLITE_FCNTL_MMAP_SIZE), bp+56)
		if rc == SQLITE_OK {
			_returnSingleInt(tls, v, *(*Tsqlite3_int64)(unsafe.Pointer(bp + 56)))
		} else {
			if rc != 12 {
				(*TParse)(unsafe.Pointer(pParse)).FnErr = (*TParse)(unsafe.Pointer(pParse)).FnErr + 1
				(*TParse)(unsafe.Pointer(pParse)).Frc = rc
			}
		}
		break
		fallthrough
	case int32(PragTyp_TEMP_STORE):
		if !(zRight != 0) {
			_returnSingleInt(tls, v, int64((*Tsqlite3)(unsafe.Pointer(db)).Ftemp_store))
		} else {
			_changeTempStorage(tls, pParse, zRight)
		}
		break
		fallthrough
	case int32(PragTyp_TEMP_STORE_DIRECTORY):
		Xsqlite3_mutex_enter(tls, _sqlite3MutexAlloc(tls, int32(SQLITE_MUTEX_STATIC_VFS1)))
		if !(zRight != 0) {
			_returnSingleText(tls, v, Xsqlite3_temp_directory)
		} else {
			if *(*int8)(unsafe.Pointer(zRight)) != 0 {
				rc = _sqlite3OsAccess(tls, (*Tsqlite3)(unsafe.Pointer(db)).FpVfs, zRight, int32(SQLITE_ACCESS_READWRITE), bp+64)
				if rc != SQLITE_OK || *(*int32)(unsafe.Pointer(bp + 64)) == 0 {
					_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+19336, 0)
					Xsqlite3_mutex_leave(tls, _sqlite3MutexAlloc(tls, int32(SQLITE_MUTEX_STATIC_VFS1)))
					goto pragma_out
				}
			}
			if libc.Bool(false) || libc.Bool(true) && int32((*Tsqlite3)(unsafe.Pointer(db)).Ftemp_store) <= 1 || libc.Bool(libc.Bool(false) && int32((*Tsqlite3)(unsafe.Pointer(db)).Ftemp_store) == 1) {
				_invalidateTempStorage(tls, pParse)
			}
			Xsqlite3_free(tls, Xsqlite3_temp_directory)
			if *(*int8)(unsafe.Pointer(zRight)) != 0 {
				Xsqlite3_temp_directory = Xsqlite3_mprintf(tls, __ccgo_ts+3982, libc.VaList(bp+120, zRight))
			} else {
				Xsqlite3_temp_directory = uintptr(0)
			}
		}
		Xsqlite3_mutex_leave(tls, _sqlite3MutexAlloc(tls, int32(SQLITE_MUTEX_STATIC_VFS1)))
		break
		fallthrough
	case int32(PragTyp_SYNCHRONOUS):
		if !(zRight != 0) {
			_returnSingleInt(tls, v, int64(int32((*TDb)(unsafe.Pointer(pDb)).Fsafety_level)-1))
		} else {
			if !((*Tsqlite3)(unsafe.Pointer(db)).FautoCommit != 0) {
				_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+19361, 0)
			} else {
				if iDb != 1 {
					if int32(_sqlite3CtypeMap[uint8(*(*int8)(unsafe.Pointer(zRight)))])&4 != 0 {
						iLevel = _sqlite3Atoi(tls, zRight)
					} else {
						iLevel = int32(_getSafetyLevel(tls, zRight, 0, uint8(1)))
					}
					iLevel = (iLevel + 1) & 7
					if iLevel == 0 {
						iLevel = int32(1)
					}
					(*TDb)(unsafe.Pointer(pDb)).Fsafety_level = uint8(iLevel)
					(*TDb)(unsafe.Pointer(pDb)).FbSyncSet = uint8(1)
					_setAllPagerFlags(tls, db)
				}
			}
		}
	case int32(PragTyp_FLAG):
		if zRight == 0 {
			_setPragmaResultColumnNames(tls, v, pPragma)
			_returnSingleInt(tls, v, libc.BoolInt64((*Tsqlite3)(unsafe.Pointer(db)).Fflags&(*TPragmaName)(unsafe.Pointer(pPragma)).FiArg != 0))
		} else {
			mask = (*TPragmaName)(unsafe.Pointer(pPragma)).FiArg
			if int32((*Tsqlite3)(unsafe.Pointer(db)).FautoCommit) == 0 {
				mask = mask & uint64(18446744073709535231)
			}
			if _sqlite3GetBoolean(tls, zRight, uint8(0)) != 0 {
				if mask&1 == 0 || (*Tsqlite3)(unsafe.Pointer(db)).Fflags&268435456 == 0 {
					*(*Tu64)(unsafe.Pointer(db + 48)) |= mask
				}
			} else {
				*(*Tu64)(unsafe.Pointer(db + 48)) &= ^mask
				if mask == 524288 {
					(*Tsqlite3)(unsafe.Pointer(db)).FnDeferredImmCons = 0
					(*Tsqlite3)(unsafe.Pointer(db)).FnDeferredCons = 0
				}
				if mask&1 != 0 && Xsqlite3_stricmp(tls, zRight, __ccgo_ts+19414) == 0 {
					_sqlite3ResetAllSchemasOfConnection(tls, db)
				}
			}
			_sqlite3VdbeAddOp0(tls, v, int32(OP_Expire))
			_setAllPagerFlags(tls, db)
		}
		break
		fallthrough
	case int32(PragTyp_TABLE_INFO):
		if zRight != 0 {
			_sqlite3CodeVerifyNamedSchema(tls, pParse, zDb)
			pTab = _sqlite3LocateTable(tls, pParse, uint32(LOCATE_NOERR), zRight, zDb)
			if pTab != 0 {
				nHidden = 0
				pPk = _sqlite3PrimaryKeyIndex(tls, pTab)
				(*TParse)(unsafe.Pointer(pParse)).FnMem = int32(7)
				_sqlite3ViewGetColumnNames(tls, pParse, pTab)
				i = 0
				pCol = (*TTable)(unsafe.Pointer(pTab)).FaCol
				for {
					if !(i < int32((*TTable)(unsafe.Pointer(pTab)).FnCol)) {
						break
					}
					isHidden = 0
					if int32((*TColumn)(unsafe.Pointer(pCol)).FcolFlags)&98 != 0 {
						if (*TPragmaName)(unsafe.Pointer(pPragma)).FiArg == 0 {
							nHidden = nHidden + 1
							goto _12
						}
						if int32((*TColumn)(unsafe.Pointer(pCol)).FcolFlags)&32 != 0 {
							isHidden = int32(2)
						} else {
							if int32((*TColumn)(unsafe.Pointer(pCol)).FcolFlags)&64 != 0 {
								isHidden = int32(3)
							} else {
								isHidden = int32(1)
							}
						}
					}
					if int32((*TColumn)(unsafe.Pointer(pCol)).FcolFlags)&1 == 0 {
						k = 0
					} else {
						if pPk == 0 {
							k = int32(1)
						} else {
							k = int32(1)
							for {
								if !(k <= int32((*TTable)(unsafe.Pointer(pTab)).FnCol) && int32(*(*Ti16)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pPk)).FaiColumn + uintptr(k-1)*2))) != i) {
									break
								}
								goto _13
							_13:
								;
								k = k + 1
							}
						}
					}
					pColExpr = _sqlite3ColumnExpr(tls, pTab, pCol)
					if (*TPragmaName)(unsafe.Pointer(pPragma)).FiArg != 0 {
						v1 = __ccgo_ts + 19420
					} else {
						v1 = __ccgo_ts + 19428
					}
					if int32(uint32(*(*uint8)(unsafe.Pointer(pCol + 8))&0xf>>0)) != 0 {
						v2 = int32(1)
					} else {
						v2 = 0
					}
					if isHidden >= 2 || pColExpr == 0 {
						v5 = uintptr(0)
					} else {
						v5 = *(*uintptr)(unsafe.Pointer(pColExpr + 8))
					}
					_sqlite3VdbeMultiLoad(tls, v, int32(1), v1, libc.VaList(bp+120, i-nHidden, (*TColumn)(unsafe.Pointer(pCol)).FzCnName, _sqlite3ColumnType(tls, pCol, __ccgo_ts+1732), v2, v5, k, isHidden))
					goto _12
				_12:
					;
					i = i + 1
					pCol += 16
				}
			}
		}
		break
		fallthrough
	case int32(PragTyp_TABLE_LIST):
		(*TParse)(unsafe.Pointer(pParse)).FnMem = int32(6)
		_sqlite3CodeVerifyNamedSchema(tls, pParse, zDb)
		ii4 = 0
		for {
			if !(ii4 < (*Tsqlite3)(unsafe.Pointer(db)).FnDb) {
				break
			}
			if zDb != 0 && Xsqlite3_stricmp(tls, zDb, (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(ii4)*32))).FzDbSName) != 0 {
				goto _17
			}
			pHash = (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(ii4)*32))).FpSchema + 8
			initNCol = int32((*THash)(unsafe.Pointer(pHash)).Fcount)
			for {
				v2 = initNCol
				initNCol = initNCol - 1
				if !(v2 != 0) {
					break
				}
				k1 = (*THash)(unsafe.Pointer(pHash)).Ffirst
				for {
					if !(int32(1) != 0) {
						break
					}
					if k1 == 0 {
						initNCol = 0
						break
					}
					pTab1 = (*THashElem)(unsafe.Pointer(k1)).Fdata
					if int32((*TTable)(unsafe.Pointer(pTab1)).FnCol) == 0 {
						zSql = _sqlite3MPrintf(tls, db, __ccgo_ts+19435, libc.VaList(bp+120, (*TTable)(unsafe.Pointer(pTab1)).FzName))
						if zSql != 0 {
							pDummy = uintptr(0)
							_sqlite3_prepare_v3__ccgo_gp(tls, db, zSql, -int32(1), uint32(SQLITE_PREPARE_DONT_LOG), unsafe.Pointer(&pDummy), uintptr(0))
							Xsqlite3_finalize(tls, pDummy)
							_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), zSql)
						}
						if (*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed != 0 {
							_sqlite3ErrorMsg(tls, unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FpParse), __ccgo_ts+1702, 0)
							(*TParse)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FpParse)).Frc = int32(SQLITE_NOMEM)
						}
						pHash = (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(ii4)*32))).FpSchema + 8
						break
					}
					goto _19
				_19:
					;
					k1 = (*THashElem)(unsafe.Pointer(k1)).Fnext
				}
			}
			k1 = (*THash)(unsafe.Pointer(pHash)).Ffirst
			for {
				if !(k1 != 0) {
					break
				}
				pTab2 = (*THashElem)(unsafe.Pointer(k1)).Fdata
				if zRight != 0 && Xsqlite3_stricmp(tls, zRight, (*TTable)(unsafe.Pointer(pTab2)).FzName) != 0 {
					goto _20
				}
				if int32((*TTable)(unsafe.Pointer(pTab2)).FeTabType) == 2 {
					zType = __ccgo_ts + 11219
				} else {
					if int32((*TTable)(unsafe.Pointer(pTab2)).FeTabType) == 1 {
						zType = __ccgo_ts + 14415
					} else {
						if (*TTable)(unsafe.Pointer(pTab2)).FtabFlags&4096 != 0 {
							zType = __ccgo_ts + 19451
						} else {
							zType = __ccgo_ts + 9451
						}
					}
				}
				_sqlite3VdbeMultiLoad(tls, v, int32(1), __ccgo_ts+19458, libc.VaList(bp+120, (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(ii4)*32))).FzDbSName, _sqlite3PreferredTableName(tls, (*TTable)(unsafe.Pointer(pTab2)).FzName), zType, int32((*TTable)(unsafe.Pointer(pTab2)).FnCol), libc.BoolInt32((*TTable)(unsafe.Pointer(pTab2)).FtabFlags&128 != 0), libc.BoolInt32((*TTable)(unsafe.Pointer(pTab2)).FtabFlags&65536 != 0)))
				goto _20
			_20:
				;
				k1 = (*THashElem)(unsafe.Pointer(k1)).Fnext
			}
			goto _17
		_17:
			;
			ii4 = ii4 + 1
		}
	case int32(PragTyp_INDEX_INFO):
		if zRight != 0 {
			pIdx = _sqlite3FindIndex(tls, db, zRight, zDb)
			if pIdx == 0 {
				pTab3 = _sqlite3LocateTable(tls, pParse, uint32(LOCATE_NOERR), zRight, zDb)
				if pTab3 != 0 && !((*TTable)(unsafe.Pointer(pTab3)).FtabFlags&uint32(128) == uint32(0)) {
					pIdx = _sqlite3PrimaryKeyIndex(tls, pTab3)
				}
			}
			if pIdx != 0 {
				iIdxDb = _sqlite3SchemaToIndex(tls, db, (*TIndex)(unsafe.Pointer(pIdx)).FpSchema)
				if (*TPragmaName)(unsafe.Pointer(pPragma)).FiArg != 0 {
					mx = int32((*TIndex)(unsafe.Pointer(pIdx)).FnColumn)
					(*TParse)(unsafe.Pointer(pParse)).FnMem = int32(6)
				} else {
					mx = int32((*TIndex)(unsafe.Pointer(pIdx)).FnKeyCol)
					(*TParse)(unsafe.Pointer(pParse)).FnMem = int32(3)
				}
				pTab3 = (*TIndex)(unsafe.Pointer(pIdx)).FpTable
				_sqlite3CodeVerifySchema(tls, pParse, iIdxDb)
				i1 = 0
				for {
					if !(i1 < mx) {
						break
					}
					cnum = *(*Ti16)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FaiColumn + uintptr(i1)*2))
					if int32(cnum) < 0 {
						v1 = uintptr(0)
					} else {
						v1 = (*(*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer(pTab3)).FaCol + uintptr(cnum)*16))).FzCnName
					}
					_sqlite3VdbeMultiLoad(tls, v, int32(1), __ccgo_ts+19465, libc.VaList(bp+120, i1, int32(cnum), v1))
					if (*TPragmaName)(unsafe.Pointer(pPragma)).FiArg != 0 {
						_sqlite3VdbeMultiLoad(tls, v, int32(4), __ccgo_ts+19470, libc.VaList(bp+120, int32(*(*Tu8)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FaSortOrder + uintptr(i1)))), *(*uintptr)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FazColl + uintptr(i1)*8)), libc.BoolInt32(i1 < int32((*TIndex)(unsafe.Pointer(pIdx)).FnKeyCol))))
					}
					_sqlite3VdbeAddOp2(tls, v, int32(OP_ResultRow), int32(1), (*TParse)(unsafe.Pointer(pParse)).FnMem)
					goto _21
				_21:
					;
					i1 = i1 + 1
				}
			}
		}
	case int32(PragTyp_INDEX_LIST):
		if zRight != 0 {
			pTab4 = _sqlite3FindTable(tls, db, zRight, zDb)
			if pTab4 != 0 {
				iTabDb = _sqlite3SchemaToIndex(tls, db, (*TTable)(unsafe.Pointer(pTab4)).FpSchema)
				(*TParse)(unsafe.Pointer(pParse)).FnMem = int32(5)
				_sqlite3CodeVerifySchema(tls, pParse, iTabDb)
				pIdx1 = (*TTable)(unsafe.Pointer(pTab4)).FpIndex
				i2 = int32(0)
				for {
					if !(pIdx1 != 0) {
						break
					}
					azOrigin = [3]uintptr{0: __ccgo_ts + 19475, 1: __ccgo_ts + 19477, 2: __ccgo_ts + 17964}
					_sqlite3VdbeMultiLoad(tls, v, int32(1), __ccgo_ts+19479, libc.VaList(bp+120, i2, (*TIndex)(unsafe.Pointer(pIdx1)).FzName, libc.BoolInt32(int32((*TIndex)(unsafe.Pointer(pIdx1)).FonError) != OE_None), azOrigin[int32(uint32(*(*uint16)(unsafe.Pointer(pIdx1 + 100))&0x3>>0))], libc.BoolInt32((*TIndex)(unsafe.Pointer(pIdx1)).FpPartIdxWhere != 0)))
					goto _23
				_23:
					;
					pIdx1 = (*TIndex)(unsafe.Pointer(pIdx1)).FpNext
					i2 = i2 + 1
				}
			}
		}
	case int32(PragTyp_DATABASE_LIST):
		(*TParse)(unsafe.Pointer(pParse)).FnMem = int32(3)
		i3 = 0
		for {
			if !(i3 < (*Tsqlite3)(unsafe.Pointer(db)).FnDb) {
				break
			}
			if (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(i3)*32))).FpBt == 0 {
				goto _24
			}
			_sqlite3VdbeMultiLoad(tls, v, int32(1), __ccgo_ts+19485, libc.VaList(bp+120, i3, (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(i3)*32))).FzDbSName, _sqlite3BtreeGetFilename(tls, (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(i3)*32))).FpBt)))
			goto _24
		_24:
			;
			i3 = i3 + 1
		}
	case int32(PragTyp_COLLATION_LIST):
		i4 = 0
		(*TParse)(unsafe.Pointer(pParse)).FnMem = int32(2)
		p = (*THash)(unsafe.Pointer(db + 656)).Ffirst
		for {
			if !(p != 0) {
				break
			}
			pColl = (*THashElem)(unsafe.Pointer(p)).Fdata
			v2 = i4
			i4 = i4 + 1
			_sqlite3VdbeMultiLoad(tls, v, int32(1), __ccgo_ts+19489, libc.VaList(bp+120, v2, (*TCollSeq)(unsafe.Pointer(pColl)).FzName))
			goto _25
		_25:
			;
			p = (*THashElem)(unsafe.Pointer(p)).Fnext
		}
	case int32(PragTyp_FUNCTION_LIST):
		showInternFunc = libc.BoolInt32((*Tsqlite3)(unsafe.Pointer(db)).FmDbFlags&32 != 0)
		(*TParse)(unsafe.Pointer(pParse)).FnMem = int32(6)
		i5 = 0
		for {
			if !(i5 < 23) {
				break
			}
			p1 = *(*uintptr)(unsafe.Pointer(uintptr(unsafe.Pointer(&_sqlite3BuiltinFunctions)) + uintptr(i5)*8))
			for {
				if !(p1 != 0) {
					break
				}
				_pragmaFunclistLine(tls, v, p1, int32(1), showInternFunc)
				goto _28
			_28:
				;
				p1 = *(*uintptr)(unsafe.Pointer(p1 + 64))
			}
			goto _27
		_27:
			;
			i5 = i5 + 1
		}
		j = (*THash)(unsafe.Pointer(db + 632)).Ffirst
		for {
			if !(j != 0) {
				break
			}
			p1 = (*THashElem)(unsafe.Pointer(j)).Fdata
			_pragmaFunclistLine(tls, v, p1, 0, showInternFunc)
			goto _29
		_29:
			;
			j = (*THashElem)(unsafe.Pointer(j)).Fnext
		}
	case int32(PragTyp_MODULE_LIST):
		(*TParse)(unsafe.Pointer(pParse)).FnMem = int32(1)
		j1 = (*THash)(unsafe.Pointer(db + 584)).Ffirst
		for {
			if !(j1 != 0) {
				break
			}
			pMod = (*THashElem)(unsafe.Pointer(j1)).Fdata
			_sqlite3VdbeMultiLoad(tls, v, int32(1), __ccgo_ts+7983, libc.VaList(bp+120, (*TModule)(unsafe.Pointer(pMod)).FzName))
			goto _30
		_30:
			;
			j1 = (*THashElem)(unsafe.Pointer(j1)).Fnext
		}
	case int32(PragTyp_PRAGMA_LIST):
		i6 = 0
		for {
			if !(i6 < int32(uint64(1584)/uint64(24))) {
				break
			}
			_sqlite3VdbeMultiLoad(tls, v, int32(1), __ccgo_ts+7983, libc.VaList(bp+120, _aPragmaName[i6].FzName))
			goto _31
		_31:
			;
			i6 = i6 + 1
		}
	case int32(PragTyp_FOREIGN_KEY_LIST):
		if zRight != 0 {
			pTab5 = _sqlite3FindTable(tls, db, zRight, zDb)
			if pTab5 != 0 && int32((*TTable)(unsafe.Pointer(pTab5)).FeTabType) == TABTYP_NORM {
				pFK = (*(*struct {
					FaddColOffset int32
					FpFKey        uintptr
					FpDfltList    uintptr
				})(unsafe.Pointer(pTab5 + 64))).FpFKey
				if pFK != 0 {
					iTabDb1 = _sqlite3SchemaToIndex(tls, db, (*TTable)(unsafe.Pointer(pTab5)).FpSchema)
					i7 = 0
					(*TParse)(unsafe.Pointer(pParse)).FnMem = int32(8)
					_sqlite3CodeVerifySchema(tls, pParse, iTabDb1)
					for pFK != 0 {
						j2 = 0
						for {
							if !(j2 < (*TFKey)(unsafe.Pointer(pFK)).FnCol) {
								break
							}
							_sqlite3VdbeMultiLoad(tls, v, int32(1), __ccgo_ts+19492, libc.VaList(bp+120, i7, j2, (*TFKey)(unsafe.Pointer(pFK)).FzTo, (*(*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer(pTab5)).FaCol + uintptr((*(*TsColMap)(unsafe.Pointer(pFK + 64 + uintptr(j2)*16))).FiFrom)*16))).FzCnName, (*(*TsColMap)(unsafe.Pointer(pFK + 64 + uintptr(j2)*16))).FzCol, _actionName(tls, *(*Tu8)(unsafe.Pointer(pFK + 45 + 1))), _actionName(tls, *(*Tu8)(unsafe.Pointer(pFK + 45))), __ccgo_ts+19501))
							goto _32
						_32:
							;
							j2 = j2 + 1
						}
						i7 = i7 + 1
						pFK = (*TFKey)(unsafe.Pointer(pFK)).FpNextFrom
					}
				}
			}
		}
	case int32(PragTyp_FOREIGN_KEY_CHECK):
		regResult = (*TParse)(unsafe.Pointer(pParse)).FnMem + 1
		*(*int32)(unsafe.Pointer(pParse + 60)) += int32(4)
		v1 = pParse + 60
		*(*int32)(unsafe.Pointer(v1)) = *(*int32)(unsafe.Pointer(v1)) + 1
		v2 = *(*int32)(unsafe.Pointer(v1))
		regRow = v2
		k2 = (*THash)(unsafe.Pointer((*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb)*32))).FpSchema + 8)).Ffirst
		for k2 != 0 {
			if zRight != 0 {
				pTab6 = _sqlite3LocateTable(tls, pParse, uint32(0), zRight, zDb)
				k2 = uintptr(0)
			} else {
				pTab6 = (*THashElem)(unsafe.Pointer(k2)).Fdata
				k2 = (*THashElem)(unsafe.Pointer(k2)).Fnext
			}
			if pTab6 == 0 || !(int32((*TTable)(unsafe.Pointer(pTab6)).FeTabType) == int32(0)) || (*(*struct {
				FaddColOffset int32
				FpFKey        uintptr
				FpDfltList    uintptr
			})(unsafe.Pointer(pTab6 + 64))).FpFKey == 0 {
				continue
			}
			iDb = _sqlite3SchemaToIndex(tls, db, (*TTable)(unsafe.Pointer(pTab6)).FpSchema)
			zDb = (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb)*32))).FzDbSName
			_sqlite3CodeVerifySchema(tls, pParse, iDb)
			_sqlite3TableLock(tls, pParse, iDb, (*TTable)(unsafe.Pointer(pTab6)).Ftnum, uint8(0), (*TTable)(unsafe.Pointer(pTab6)).FzName)
			_sqlite3TouchRegister(tls, pParse, int32((*TTable)(unsafe.Pointer(pTab6)).FnCol)+regRow)
			_sqlite3OpenTable(tls, pParse, 0, iDb, pTab6, int32(OP_OpenRead))
			_sqlite3VdbeLoadString(tls, v, regResult, (*TTable)(unsafe.Pointer(pTab6)).FzName)
			i8 = int32(1)
			pFK1 = (*(*struct {
				FaddColOffset int32
				FpFKey        uintptr
				FpDfltList    uintptr
			})(unsafe.Pointer(pTab6 + 64))).FpFKey
			for {
				if !(pFK1 != 0) {
					break
				}
				pParent = _sqlite3FindTable(tls, db, (*TFKey)(unsafe.Pointer(pFK1)).FzTo, zDb)
				if pParent == 0 {
					goto _35
				}
				pIdx2 = uintptr(0)
				_sqlite3TableLock(tls, pParse, iDb, (*TTable)(unsafe.Pointer(pParent)).Ftnum, uint8(0), (*TTable)(unsafe.Pointer(pParent)).FzName)
				x1 = _sqlite3FkLocateIndex(tls, pParse, pParent, pFK1, unsafe.Pointer(&pIdx2), nil)
				if x1 == 0 {
					if pIdx2 == 0 {
						_sqlite3OpenTable(tls, pParse, i8, iDb, pParent, int32(OP_OpenRead))
					} else {
						_sqlite3VdbeAddOp3(tls, v, int32(OP_OpenRead), i8, int32((*TIndex)(unsafe.Pointer(pIdx2)).Ftnum), iDb)
						_sqlite3VdbeSetP4KeyInfo(tls, pParse, pIdx2)
					}
				} else {
					k2 = uintptr(0)
					break
				}
				goto _35
			_35:
				;
				i8 = i8 + 1
				pFK1 = (*TFKey)(unsafe.Pointer(pFK1)).FpNextFrom
			}
			if pFK1 != 0 {
				break
			}
			if (*TParse)(unsafe.Pointer(pParse)).FnTab < i8 {
				(*TParse)(unsafe.Pointer(pParse)).FnTab = i8
			}
			addrTop = _sqlite3VdbeAddOp1(tls, v, int32(OP_Rewind), 0)
			i8 = int32(1)
			pFK1 = (*(*struct {
				FaddColOffset int32
				FpFKey        uintptr
				FpDfltList    uintptr
			})(unsafe.Pointer(pTab6 + 64))).FpFKey
			for {
				if !(pFK1 != 0) {
					break
				}
				pParent = _sqlite3FindTable(tls, db, (*TFKey)(unsafe.Pointer(pFK1)).FzTo, zDb)
				pIdx2 = uintptr(0)
				aiCols = uintptr(0)
				if pParent != 0 {
					x1 = _sqlite3FkLocateIndex(tls, pParse, pParent, pFK1, unsafe.Pointer(&pIdx2), unsafe.Pointer(&aiCols))
				}
				addrOk = _sqlite3VdbeMakeLabel(tls, unsafe.Pointer(pParse))
				_sqlite3TouchRegister(tls, pParse, regRow+(*TFKey)(unsafe.Pointer(pFK1)).FnCol)
				j3 = 0
				for {
					if !(j3 < (*TFKey)(unsafe.Pointer(pFK1)).FnCol) {
						break
					}
					if aiCols != 0 {
						v2 = *(*int32)(unsafe.Pointer(aiCols + uintptr(j3)*4))
					} else {
						v2 = (*(*TsColMap)(unsafe.Pointer(pFK1 + 64 + uintptr(j3)*16))).FiFrom
					}
					iCol = v2
					_sqlite3ExprCodeGetColumnOfTable(tls, v, pTab6, 0, iCol, regRow+j3)
					_sqlite3VdbeAddOp2(tls, v, int32(OP_IsNull), regRow+j3, addrOk)
					goto _37
				_37:
					;
					j3 = j3 + 1
				}
				if pIdx2 != 0 {
					_sqlite3VdbeAddOp4(tls, v, int32(OP_Affinity), regRow, (*TFKey)(unsafe.Pointer(pFK1)).FnCol, 0, _sqlite3IndexAffinityStr(tls, db, pIdx2), (*TFKey)(unsafe.Pointer(pFK1)).FnCol)
					_sqlite3VdbeAddOp4Int(tls, v, int32(OP_Found), i8, addrOk, regRow, (*TFKey)(unsafe.Pointer(pFK1)).FnCol)
				} else {
					if pParent != 0 {
						jmp = _sqlite3VdbeCurrentAddr(tls, v) + 2
						_sqlite3VdbeAddOp3(tls, v, int32(OP_SeekRowid), i8, jmp, regRow)
						_sqlite3VdbeGoto(tls, v, addrOk)
					}
				}
				if (*TTable)(unsafe.Pointer(pTab6)).FtabFlags&128 == 0 {
					_sqlite3VdbeAddOp2(tls, v, int32(OP_Rowid), 0, regResult+1)
				} else {
					_sqlite3VdbeAddOp2(tls, v, int32(OP_Null), 0, regResult+1)
				}
				_sqlite3VdbeMultiLoad(tls, v, regResult+2, __ccgo_ts+19506, libc.VaList(bp+120, (*TFKey)(unsafe.Pointer(pFK1)).FzTo, i8-1))
				_sqlite3VdbeAddOp2(tls, v, int32(OP_ResultRow), regResult, int32(4))
				_sqlite3VdbeResolveLabel(tls, v, addrOk)
				_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), aiCols)
				goto _36
			_36:
				;
				i8 = i8 + 1
				pFK1 = (*TFKey)(unsafe.Pointer(pFK1)).FpNextFrom
			}
			_sqlite3VdbeAddOp2(tls, v, int32(OP_Next), 0, addrTop+1)
			_sqlite3VdbeJumpHere(tls, v, addrTop)
		}
		break
		fallthrough
	case int32(PragTyp_CASE_SENSITIVE_LIKE):
		if zRight != 0 {
			_sqlite3RegisterLikeFunctions(tls, db, int32(_sqlite3GetBoolean(tls, zRight, uint8(0))))
		}
		break
		fallthrough
	case int32(PragTyp_INTEGRITY_CHECK):
		pObjTab = uintptr(0)
		isQuick = libc.BoolInt32(int32(_sqlite3UpperToLower[uint8(*(*int8)(unsafe.Pointer(zLeft)))]) == 113)
		if (*TToken)(unsafe.Pointer(pId2)).Fz == 0 {
			iDb = -int32(1)
		}
		(*TParse)(unsafe.Pointer(pParse)).FnMem = int32(6)
		*(*int32)(unsafe.Pointer(bp + 68)) = int32(SQLITE_INTEGRITY_CHECK_ERROR_MAX)
		if zRight != 0 {
			if _sqlite3GetInt32(tls, (*TToken)(unsafe.Pointer(pValue)).Fz, bp+68) != 0 {
				if *(*int32)(unsafe.Pointer(bp + 68)) <= 0 {
					*(*int32)(unsafe.Pointer(bp + 68)) = int32(SQLITE_INTEGRITY_CHECK_ERROR_MAX)
				}
			} else {
				if iDb >= 0 {
					v1 = (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb)*32))).FzDbSName
				} else {
					v1 = uintptr(0)
				}
				pObjTab = _sqlite3LocateTable(tls, pParse, uint32(0), zRight, v1)
			}
		}
		_sqlite3VdbeAddOp2(tls, v, int32(OP_Integer), *(*int32)(unsafe.Pointer(bp + 68))-1, int32(1))
		i9 = 0
		for {
			if !(i9 < (*Tsqlite3)(unsafe.Pointer(db)).FnDb) {
				break
			}
			cnt = 0
			if libc.Bool(OMIT_TEMPDB != 0) && i9 == 1 {
				goto _40
			}
			if iDb >= 0 && i9 != iDb {
				goto _40
			}
			_sqlite3CodeVerifySchema(tls, pParse, i9)
			libc.SetBitFieldPtr16Uint32(pParse+40, uint32(0), 7, 0x80)
			pTbls = (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(i9)*32))).FpSchema + 8
			cnt = 0
			x2 = (*THash)(unsafe.Pointer(pTbls)).Ffirst
			for {
				if !(x2 != 0) {
					break
				}
				pTab7 = (*THashElem)(unsafe.Pointer(x2)).Fdata
				if _tableSkipIntegrityCheck(tls, pTab7, pObjTab) != 0 {
					goto _41
				}
				if (*TTable)(unsafe.Pointer(pTab7)).FtabFlags&128 == 0 {
					cnt = cnt + 1
				}
				pIdx3 = (*TTable)(unsafe.Pointer(pTab7)).FpIndex
				for {
					if !(pIdx3 != 0) {
						break
					}
					cnt = cnt + 1
					goto _42
				_42:
					;
					pIdx3 = (*TIndex)(unsafe.Pointer(pIdx3)).FpNext
				}
				goto _41
			_41:
				;
				x2 = (*THashElem)(unsafe.Pointer(x2)).Fnext
			}
			if cnt == 0 {
				goto _40
			}
			if pObjTab != 0 {
				cnt = cnt + 1
			}
			aRoot = _sqlite3DbMallocRawNN(tls, db, uint64(uint64(4)*uint64(cnt+int32(1))))
			if aRoot == 0 {
				break
			}
			cnt = 0
			if pObjTab != 0 {
				cnt = cnt + 1
				v2 = cnt
				*(*int32)(unsafe.Pointer(aRoot + uintptr(v2)*4)) = 0
			}
			x2 = (*THash)(unsafe.Pointer(pTbls)).Ffirst
			for {
				if !(x2 != 0) {
					break
				}
				pTab8 = (*THashElem)(unsafe.Pointer(x2)).Fdata
				if _tableSkipIntegrityCheck(tls, pTab8, pObjTab) != 0 {
					goto _44
				}
				if (*TTable)(unsafe.Pointer(pTab8)).FtabFlags&128 == 0 {
					cnt = cnt + 1
					v2 = cnt
					*(*int32)(unsafe.Pointer(aRoot + uintptr(v2)*4)) = int32((*TTable)(unsafe.Pointer(pTab8)).Ftnum)
				}
				pIdx4 = (*TTable)(unsafe.Pointer(pTab8)).FpIndex
				for {
					if !(pIdx4 != 0) {
						break
					}
					cnt = cnt + 1
					v2 = cnt
					*(*int32)(unsafe.Pointer(aRoot + uintptr(v2)*4)) = int32((*TIndex)(unsafe.Pointer(pIdx4)).Ftnum)
					goto _46
				_46:
					;
					pIdx4 = (*TIndex)(unsafe.Pointer(pIdx4)).FpNext
				}
				goto _44
			_44:
				;
				x2 = (*THashElem)(unsafe.Pointer(x2)).Fnext
			}
			*(*int32)(unsafe.Pointer(aRoot)) = cnt
			_sqlite3TouchRegister(tls, pParse, int32(8)+cnt)
			_sqlite3VdbeAddOp3(tls, v, int32(OP_Null), 0, int32(8), int32(8)+cnt)
			_sqlite3ClearTempRegCache(tls, pParse)
			_sqlite3VdbeAddOp4(tls, v, int32(OP_IntegrityCk), int32(1), cnt, int32(8), aRoot, -int32(13))
			_sqlite3VdbeChangeP5(tls, v, uint16(i9))
			addr1 = _sqlite3VdbeAddOp1(tls, v, int32(OP_IsNull), int32(2))
			_sqlite3VdbeAddOp4(tls, v, int32(OP_String8), 0, int32(3), 0, _sqlite3MPrintf(tls, db, __ccgo_ts+19510, libc.VaList(bp+120, (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(i9)*32))).FzDbSName)), -int32(7))
			_sqlite3VdbeAddOp3(tls, v, int32(OP_Concat), int32(2), int32(3), int32(3))
			_integrityCheckResultRow(tls, v)
			_sqlite3VdbeJumpHere(tls, v, addr1)
			if pObjTab != 0 {
				v2 = int32(1)
			} else {
				v2 = 0
			}
			cnt = v2
			_sqlite3VdbeLoadString(tls, v, int32(2), __ccgo_ts+19534)
			x2 = (*THash)(unsafe.Pointer(pTbls)).Ffirst
			for {
				if !(x2 != 0) {
					break
				}
				iTab = 0
				pTab9 = (*THashElem)(unsafe.Pointer(x2)).Fdata
				if _tableSkipIntegrityCheck(tls, pTab9, pObjTab) != 0 {
					goto _49
				}
				if (*TTable)(unsafe.Pointer(pTab9)).FtabFlags&128 == 0 {
					v2 = cnt
					cnt = cnt + 1
					iTab = v2
				} else {
					iTab = cnt
					pIdx5 = (*TTable)(unsafe.Pointer(pTab9)).FpIndex
					for {
						if !(pIdx5 != 0) {
							break
						}
						if int32(uint32(*(*uint16)(unsafe.Pointer(pIdx5 + 100))&0x3>>0)) == 2 {
							break
						}
						iTab = iTab + 1
						goto _51
					_51:
						;
						pIdx5 = (*TIndex)(unsafe.Pointer(pIdx5)).FpNext
					}
				}
				pIdx5 = (*TTable)(unsafe.Pointer(pTab9)).FpIndex
				for {
					if !(pIdx5 != 0) {
						break
					}
					if (*TIndex)(unsafe.Pointer(pIdx5)).FpPartIdxWhere == 0 {
						addr1 = _sqlite3VdbeAddOp3(tls, v, int32(OP_Eq), int32(8)+cnt, 0, int32(8)+iTab)
						_sqlite3VdbeLoadString(tls, v, int32(4), (*TIndex)(unsafe.Pointer(pIdx5)).FzName)
						_sqlite3VdbeAddOp3(tls, v, int32(OP_Concat), int32(4), int32(2), int32(3))
						_integrityCheckResultRow(tls, v)
						_sqlite3VdbeJumpHere(tls, v, addr1)
					}
					cnt = cnt + 1
					goto _52
				_52:
					;
					pIdx5 = (*TIndex)(unsafe.Pointer(pIdx5)).FpNext
				}
				goto _49
			_49:
				;
				x2 = (*THashElem)(unsafe.Pointer(x2)).Fnext
			}
			x2 = (*THash)(unsafe.Pointer(pTbls)).Ffirst
			for {
				if !(x2 != 0) {
					break
				}
				pTab10 = (*THashElem)(unsafe.Pointer(x2)).Fdata
				pPrior = uintptr(0)
				r1 = -int32(1)
				if _tableSkipIntegrityCheck(tls, pTab10, pObjTab) != 0 {
					goto _53
				}
				if !(int32((*TTable)(unsafe.Pointer(pTab10)).FeTabType) == int32(0)) {
					goto _53
				}
				if isQuick != 0 || (*TTable)(unsafe.Pointer(pTab10)).FtabFlags&128 == 0 {
					pPk1 = uintptr(0)
					r2 = 0
				} else {
					pPk1 = _sqlite3PrimaryKeyIndex(tls, pTab10)
					r2 = _sqlite3GetTempRange(tls, pParse, int32((*TIndex)(unsafe.Pointer(pPk1)).FnKeyCol))
					_sqlite3VdbeAddOp3(tls, v, int32(OP_Null), int32(1), r2, r2+int32((*TIndex)(unsafe.Pointer(pPk1)).FnKeyCol)-1)
				}
				_sqlite3OpenTableAndIndices(tls, pParse, pTab10, int32(OP_OpenRead), uint8(0), int32(1), uintptr(0), unsafe.Pointer(&iDataCur), unsafe.Pointer(&iIdxCur))
				_sqlite3VdbeAddOp2(tls, v, int32(OP_Integer), 0, int32(7))
				j4 = 0
				pIdx6 = (*TTable)(unsafe.Pointer(pTab10)).FpIndex
				for {
					if !(pIdx6 != 0) {
						break
					}
					_sqlite3VdbeAddOp2(tls, v, int32(OP_Integer), 0, int32(8)+j4)
					goto _54
				_54:
					;
					pIdx6 = (*TIndex)(unsafe.Pointer(pIdx6)).FpNext
					j4 = j4 + 1
				}
				_sqlite3VdbeAddOp2(tls, v, int32(OP_Rewind), iDataCur, 0)
				loopTop = _sqlite3VdbeAddOp2(tls, v, int32(OP_AddImm), int32(7), int32(1))
				if (*TTable)(unsafe.Pointer(pTab10)).FtabFlags&128 == 0 {
					mxCol = -int32(1)
					j4 = 0
					for {
						if !(j4 < int32((*TTable)(unsafe.Pointer(pTab10)).FnCol)) {
							break
						}
						if int32((*(*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer(pTab10)).FaCol + uintptr(j4)*16))).FcolFlags)&32 == 0 {
							mxCol = mxCol + 1
						}
						goto _55
					_55:
						;
						j4 = j4 + 1
					}
					if mxCol == int32((*TTable)(unsafe.Pointer(pTab10)).FiPKey) {
						mxCol = mxCol - 1
					}
				} else {
					mxCol = int32((*TIndex)(unsafe.Pointer(_sqlite3PrimaryKeyIndex(tls, pTab10))).FnColumn) - 1
				}
				if mxCol >= 0 {
					_sqlite3VdbeAddOp3(tls, v, int32(OP_Column), iDataCur, mxCol, int32(3))
					_sqlite3VdbeTypeofColumn(tls, v, int32(3))
				}
				if !(isQuick != 0) {
					if pPk1 != 0 {
						a1 = _sqlite3VdbeAddOp4Int(tls, v, int32(OP_IdxGT), iDataCur, 0, r2, int32((*TIndex)(unsafe.Pointer(pPk1)).FnKeyCol))
						_sqlite3VdbeAddOp1(tls, v, int32(OP_IsNull), r2)
						zErr = _sqlite3MPrintf(tls, db, __ccgo_ts+19563, libc.VaList(bp+120, (*TTable)(unsafe.Pointer(pTab10)).FzName))
						_sqlite3VdbeAddOp4(tls, v, int32(OP_String8), 0, int32(3), 0, zErr, -int32(7))
						_integrityCheckResultRow(tls, v)
						_sqlite3VdbeJumpHere(tls, v, a1)
						_sqlite3VdbeJumpHere(tls, v, a1+1)
						j4 = 0
						for {
							if !(j4 < int32((*TIndex)(unsafe.Pointer(pPk1)).FnKeyCol)) {
								break
							}
							_sqlite3ExprCodeLoadIndexColumn(tls, pParse, pPk1, iDataCur, j4, r2+j4)
							goto _56
						_56:
							;
							j4 = j4 + 1
						}
					}
				}
				bStrict = libc.BoolInt32((*TTable)(unsafe.Pointer(pTab10)).FtabFlags&65536 != 0)
				j4 = 0
				for {
					if !(j4 < int32((*TTable)(unsafe.Pointer(pTab10)).FnCol)) {
						break
					}
					pCol1 = (*TTable)(unsafe.Pointer(pTab10)).FaCol + uintptr(j4)*16
					if j4 == int32((*TTable)(unsafe.Pointer(pTab10)).FiPKey) {
						goto _57
					}
					if bStrict != 0 {
						doTypeCheck = libc.BoolInt32(int32(uint32(*(*uint8)(unsafe.Pointer(pCol1 + 8))&0xf0>>4)) > 1)
					} else {
						doTypeCheck = libc.BoolInt32(int32((*TColumn)(unsafe.Pointer(pCol1)).Faffinity) > 65)
					}
					if int32(uint32(*(*uint8)(unsafe.Pointer(pCol1 + 8))&0xf>>0)) == 0 && !(doTypeCheck != 0) {
						goto _57
					}
					p4 = int32(SQLITE_NULL)
					if int32((*TColumn)(unsafe.Pointer(pCol1)).FcolFlags)&32 != 0 {
						_sqlite3ExprCodeGetColumnOfTable(tls, v, pTab10, iDataCur, j4, int32(3))
						p11 = -int32(1)
						p3 = int32(3)
					} else {
						if (*TColumn)(unsafe.Pointer(pCol1)).FiDflt != 0 {
							pDfltValue = uintptr(0)
							_sqlite3ValueFromExpr(tls, db, _sqlite3ColumnExprAuth(tls, pTab10, pCol1, pParse), (*Tsqlite3)(unsafe.Pointer(db)).Fenc, uint8((*TColumn)(unsafe.Pointer(pCol1)).Faffinity), unsafe.Pointer(&pDfltValue))
							if pDfltValue != 0 {
								p4 = Xsqlite3_value_type(tls, pDfltValue)
								_sqlite3ValueFree(tls, pDfltValue)
							}
						}
						p11 = iDataCur
						if !((*TTable)(unsafe.Pointer(pTab10)).FtabFlags&uint32(128) == uint32(0)) {
							p3 = _sqlite3TableColumnToIndex(tls, _sqlite3PrimaryKeyIndex(tls, pTab10), j4)
						} else {
							p3 = int32(_sqlite3TableColumnToStorage(tls, pTab10, int16(j4)))
						}
					}
					labelError = _sqlite3VdbeMakeLabel(tls, unsafe.Pointer(pParse))
					labelOk = _sqlite3VdbeMakeLabel(tls, unsafe.Pointer(pParse))
					if int32(uint32(*(*uint8)(unsafe.Pointer(pCol1 + 8))&0xf>>0)) != 0 {
						jmp2 = _sqlite3VdbeAddOp4Int(tls, v, int32(OP_IsType), p11, labelOk, p3, p4)
						if p11 < 0 {
							_sqlite3VdbeChangeP5(tls, v, uint16(0x0f))
							jmp3 = jmp2
						} else {
							_sqlite3VdbeChangeP5(tls, v, uint16(0x0d))
							_sqlite3VdbeAddOp3(tls, v, int32(OP_Column), p11, p3, int32(3))
							_sqlite3ColumnDefault(tls, v, pTab10, j4, int32(3))
							jmp3 = _sqlite3VdbeAddOp2(tls, v, int32(OP_NotNull), int32(3), labelOk)
						}
						zErr1 = _sqlite3MPrintf(tls, db, __ccgo_ts+19599, libc.VaList(bp+120, (*TTable)(unsafe.Pointer(pTab10)).FzName, (*TColumn)(unsafe.Pointer(pCol1)).FzCnName))
						_sqlite3VdbeAddOp4(tls, v, int32(OP_String8), 0, int32(3), 0, zErr1, -int32(7))
						if doTypeCheck != 0 {
							_sqlite3VdbeGoto(tls, v, labelError)
							_sqlite3VdbeJumpHere(tls, v, jmp2)
							_sqlite3VdbeJumpHere(tls, v, jmp3)
						} else {
						}
					}
					if bStrict != 0 && doTypeCheck != 0 {
						_sqlite3VdbeAddOp4Int(tls, v, int32(OP_IsType), p11, labelOk, p3, p4)
						_sqlite3VdbeChangeP5(tls, v, uint16(_aStdTypeMask[int32(uint32(*(*uint8)(unsafe.Pointer(pCol1 + 8))&0xf0>>4))-1]))
						zErr1 = _sqlite3MPrintf(tls, db, __ccgo_ts+19619, libc.VaList(bp+120, _sqlite3StdType[int32(uint32(*(*uint8)(unsafe.Pointer(pCol1 + 8))&0xf0>>4))-1], (*TTable)(unsafe.Pointer(pTab10)).FzName, (*(*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer(pTab10)).FaCol + uintptr(j4)*16))).FzCnName))
						_sqlite3VdbeAddOp4(tls, v, int32(OP_String8), 0, int32(3), 0, zErr1, -int32(7))
					} else {
						if !(bStrict != 0) && int32((*TColumn)(unsafe.Pointer(pCol1)).Faffinity) == 66 {
							_sqlite3VdbeAddOp4Int(tls, v, int32(OP_IsType), p11, labelOk, p3, p4)
							_sqlite3VdbeChangeP5(tls, v, uint16(0x1c))
							zErr1 = _sqlite3MPrintf(tls, db, __ccgo_ts+19641, libc.VaList(bp+120, (*TTable)(unsafe.Pointer(pTab10)).FzName, (*(*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer(pTab10)).FaCol + uintptr(j4)*16))).FzCnName))
							_sqlite3VdbeAddOp4(tls, v, int32(OP_String8), 0, int32(3), 0, zErr1, -int32(7))
						} else {
							if !(bStrict != 0) && int32((*TColumn)(unsafe.Pointer(pCol1)).Faffinity) >= 67 {
								_sqlite3VdbeAddOp4Int(tls, v, int32(OP_IsType), p11, labelOk, p3, p4)
								_sqlite3VdbeChangeP5(tls, v, uint16(0x1b))
								if p11 >= 0 {
									_sqlite3ExprCodeGetColumnOfTable(tls, v, pTab10, iDataCur, j4, int32(3))
								}
								_sqlite3VdbeAddOp4(tls, v, int32(OP_Affinity), int32(3), int32(1), 0, __ccgo_ts+19664, -int32(1))
								_sqlite3VdbeAddOp4Int(tls, v, int32(OP_IsType), -int32(1), labelOk, int32(3), p4)
								_sqlite3VdbeChangeP5(tls, v, uint16(0x1c))
								zErr1 = _sqlite3MPrintf(tls, db, __ccgo_ts+19666, libc.VaList(bp+120, (*TTable)(unsafe.Pointer(pTab10)).FzName, (*(*TColumn)(unsafe.Pointer((*TTable)(unsafe.Pointer(pTab10)).FaCol + uintptr(j4)*16))).FzCnName))
								_sqlite3VdbeAddOp4(tls, v, int32(OP_String8), 0, int32(3), 0, zErr1, -int32(7))
							}
						}
					}
					_sqlite3VdbeResolveLabel(tls, v, labelError)
					_integrityCheckResultRow(tls, v)
					_sqlite3VdbeResolveLabel(tls, v, labelOk)
					goto _57
				_57:
					;
					j4 = j4 + 1
				}
				if (*TTable)(unsafe.Pointer(pTab10)).FpCheck != 0 && (*Tsqlite3)(unsafe.Pointer(db)).Fflags&512 == 0 {
					pCheck = _sqlite3ExprListDup(tls, db, (*TTable)(unsafe.Pointer(pTab10)).FpCheck, 0)
					if int32((*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed) == 0 {
						addrCkFault = _sqlite3VdbeMakeLabel(tls, unsafe.Pointer(pParse))
						addrCkOk = _sqlite3VdbeMakeLabel(tls, unsafe.Pointer(pParse))
						(*TParse)(unsafe.Pointer(pParse)).FiSelfTab = iDataCur + 1
						k3 = (*TExprList)(unsafe.Pointer(pCheck)).FnExpr - 1
						for {
							if !(k3 > 0) {
								break
							}
							_sqlite3ExprIfFalse(tls, pParse, (*(*TExprList_item)(unsafe.Pointer(pCheck + 8 + uintptr(k3)*32))).FpExpr, addrCkFault, 0)
							goto _58
						_58:
							;
							k3 = k3 - 1
						}
						_sqlite3ExprIfTrue(tls, pParse, (*(*TExprList_item)(unsafe.Pointer(pCheck + 8))).FpExpr, addrCkOk, int32(SQLITE_JUMPIFNULL))
						_sqlite3VdbeResolveLabel(tls, v, addrCkFault)
						(*TParse)(unsafe.Pointer(pParse)).FiSelfTab = 0
						zErr2 = _sqlite3MPrintf(tls, db, __ccgo_ts+19686, libc.VaList(bp+120, (*TTable)(unsafe.Pointer(pTab10)).FzName))
						_sqlite3VdbeAddOp4(tls, v, int32(OP_String8), 0, int32(3), 0, zErr2, -int32(7))
						_integrityCheckResultRow(tls, v)
						_sqlite3VdbeResolveLabel(tls, v, addrCkOk)
					}
					_sqlite3ExprListDelete(tls, unsafe.Pointer(db), pCheck)
				}
				if !(isQuick != 0) {
					j4 = 0
					pIdx6 = (*TTable)(unsafe.Pointer(pTab10)).FpIndex
					for {
						if !(pIdx6 != 0) {
							break
						}
						ckUniq = _sqlite3VdbeMakeLabel(tls, unsafe.Pointer(pParse))
						if pPk1 == pIdx6 {
							goto _59
						}
						r1 = _sqlite3GenerateIndexKey(tls, pParse, pIdx6, iDataCur, 0, 0, unsafe.Pointer(&jmp31), pPrior, r1)
						pPrior = pIdx6
						_sqlite3VdbeAddOp2(tls, v, int32(OP_AddImm), int32(8)+j4, int32(1))
						_sqlite3VdbeAddOp4Int(tls, v, int32(OP_Found), iIdxCur+j4, ckUniq, r1, int32((*TIndex)(unsafe.Pointer(pIdx6)).FnColumn))
						jmp21 = _sqlite3VdbeAddOp3(tls, v, int32(OP_IFindKey), iIdxCur+j4, ckUniq, r1)
						_sqlite3VdbeChangeP4(tls, v, -int32(1), pIdx6, -int32(6))
						_sqlite3VdbeAddOp4(tls, v, int32(OP_String8), 0, int32(3), 0, _sqlite3MPrintf(tls, db, __ccgo_ts+19716, libc.VaList(bp+120, (*TIndex)(unsafe.Pointer(pIdx6)).FzName)), -int32(7))
						_sqlite3VdbeAddOp3(tls, v, int32(OP_Concat), int32(7), int32(3), int32(3))
						_integrityCheckResultRow(tls, v)
						_sqlite3VdbeAddOp2(tls, v, int32(OP_Goto), 0, ckUniq)
						_sqlite3VdbeJumpHere(tls, v, jmp21)
						_sqlite3VdbeLoadString(tls, v, int32(3), __ccgo_ts+19775)
						_sqlite3VdbeAddOp3(tls, v, int32(OP_Concat), int32(7), int32(3), int32(3))
						_sqlite3VdbeLoadString(tls, v, int32(4), __ccgo_ts+19780)
						_sqlite3VdbeAddOp3(tls, v, int32(OP_Concat), int32(4), int32(3), int32(3))
						jmp5 = _sqlite3VdbeLoadString(tls, v, int32(4), (*TIndex)(unsafe.Pointer(pIdx6)).FzName)
						_sqlite3VdbeAddOp3(tls, v, int32(OP_Concat), int32(4), int32(3), int32(3))
						jmp4 = _integrityCheckResultRow(tls, v)
						_sqlite3VdbeResolveLabel(tls, v, ckUniq)
						if (*TTable)(unsafe.Pointer(pTab10)).FtabFlags&128 == 0 {
							_sqlite3VdbeAddOp2(tls, v, int32(OP_IdxRowid), iIdxCur+j4, int32(3))
							jmp7 = _sqlite3VdbeAddOp3(tls, v, int32(OP_Eq), int32(3), 0, r1+int32((*TIndex)(unsafe.Pointer(pIdx6)).FnColumn)-1)
							_sqlite3VdbeLoadString(tls, v, int32(3), __ccgo_ts+19801)
							_sqlite3VdbeAddOp3(tls, v, int32(OP_Concat), int32(7), int32(3), int32(3))
							_sqlite3VdbeLoadString(tls, v, int32(4), __ccgo_ts+19837)
							_sqlite3VdbeGoto(tls, v, jmp5-1)
							_sqlite3VdbeJumpHere(tls, v, jmp7)
						}
						label6 = 0
						kk = 0
						for {
							if !(kk < int32((*TIndex)(unsafe.Pointer(pIdx6)).FnKeyCol)) {
								break
							}
							if *(*uintptr)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx6)).FazColl + uintptr(kk)*8)) == uintptr(unsafe.Pointer(&_sqlite3StrBINARY)) {
								goto _60
							}
							if label6 == 0 {
								label6 = _sqlite3VdbeMakeLabel(tls, unsafe.Pointer(pParse))
							}
							_sqlite3VdbeAddOp3(tls, v, int32(OP_Column), iIdxCur+j4, kk, int32(3))
							_sqlite3VdbeAddOp3(tls, v, int32(OP_Ne), int32(3), label6, r1+kk)
							goto _60
						_60:
							;
							kk = kk + 1
						}
						if label6 != 0 {
							jmp6 = _sqlite3VdbeAddOp0(tls, v, int32(OP_Goto))
							_sqlite3VdbeResolveLabel(tls, v, label6)
							_sqlite3VdbeLoadString(tls, v, int32(3), __ccgo_ts+19775)
							_sqlite3VdbeAddOp3(tls, v, int32(OP_Concat), int32(7), int32(3), int32(3))
							_sqlite3VdbeLoadString(tls, v, int32(4), __ccgo_ts+19848)
							_sqlite3VdbeGoto(tls, v, jmp5-1)
							_sqlite3VdbeJumpHere(tls, v, jmp6)
						}
						if int32((*TIndex)(unsafe.Pointer(pIdx6)).FonError) != OE_None {
							uniqOk = _sqlite3VdbeMakeLabel(tls, unsafe.Pointer(pParse))
							kk = 0
							for {
								if !(kk < int32((*TIndex)(unsafe.Pointer(pIdx6)).FnKeyCol)) {
									break
								}
								iCol1 = int32(*(*Ti16)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx6)).FaiColumn + uintptr(kk)*2)))
								if iCol1 >= 0 && int32(uint32(*(*uint8)(unsafe.Pointer((*TTable)(unsafe.Pointer(pTab10)).FaCol + uintptr(iCol1)*16 + 8))&0xf>>0)) != 0 {
									goto _61
								}
								_sqlite3VdbeAddOp2(tls, v, int32(OP_IsNull), r1+kk, uniqOk)
								goto _61
							_61:
								;
								kk = kk + 1
							}
							jmp61 = _sqlite3VdbeAddOp1(tls, v, int32(OP_Next), iIdxCur+j4)
							_sqlite3VdbeGoto(tls, v, uniqOk)
							_sqlite3VdbeJumpHere(tls, v, jmp61)
							_sqlite3VdbeAddOp4Int(tls, v, int32(OP_IdxGT), iIdxCur+j4, uniqOk, r1, int32((*TIndex)(unsafe.Pointer(pIdx6)).FnKeyCol))
							_sqlite3VdbeLoadString(tls, v, int32(3), __ccgo_ts+19875)
							_sqlite3VdbeGoto(tls, v, jmp5)
							_sqlite3VdbeResolveLabel(tls, v, uniqOk)
						}
						_sqlite3VdbeJumpHere(tls, v, jmp4)
						_sqlite3ResolvePartIdxLabel(tls, pParse, jmp31)
						goto _59
					_59:
						;
						pIdx6 = (*TIndex)(unsafe.Pointer(pIdx6)).FpNext
						j4 = j4 + 1
					}
				}
				_sqlite3VdbeAddOp2(tls, v, int32(OP_Next), iDataCur, loopTop)
				_sqlite3VdbeJumpHere(tls, v, loopTop-1)
				if pPk1 != 0 {
					_sqlite3ReleaseTempRange(tls, pParse, r2, int32((*TIndex)(unsafe.Pointer(pPk1)).FnKeyCol))
				}
				goto _53
			_53:
				;
				x2 = (*THashElem)(unsafe.Pointer(x2)).Fnext
			}
			x2 = (*THash)(unsafe.Pointer(pTbls)).Ffirst
			for {
				if !(x2 != 0) {
					break
				}
				pTab11 = (*THashElem)(unsafe.Pointer(x2)).Fdata
				if _tableSkipIntegrityCheck(tls, pTab11, pObjTab) != 0 {
					goto _62
				}
				if int32((*TTable)(unsafe.Pointer(pTab11)).FeTabType) == TABTYP_NORM {
					goto _62
				}
				if !(int32((*TTable)(unsafe.Pointer(pTab11)).FeTabType) == int32(1)) {
					goto _62
				}
				if int32((*TTable)(unsafe.Pointer(pTab11)).FnCol) <= 0 {
					zMod = *(*uintptr)(unsafe.Pointer((*(*struct {
						FnArg  int32
						FazArg uintptr
						Fp     uintptr
					})(unsafe.Pointer(pTab11 + 64))).FazArg))
					if _sqlite3HashFind(tls, unsafe.Pointer(db+584), zMod) == 0 {
						goto _62
					}
				}
				_sqlite3ViewGetColumnNames(tls, pParse, pTab11)
				if (*(*struct {
					FnArg  int32
					FazArg uintptr
					Fp     uintptr
				})(unsafe.Pointer(pTab11 + 64))).Fp == 0 {
					goto _62
				}
				pVTab = (*TVTable)(unsafe.Pointer((*(*struct {
					FnArg  int32
					FazArg uintptr
					Fp     uintptr
				})(unsafe.Pointer(pTab11 + 64))).Fp)).FpVtab
				if pVTab == 0 {
					goto _62
				}
				if (*Tsqlite3_vtab)(unsafe.Pointer(pVTab)).FpModule == 0 {
					goto _62
				}
				if (*Tsqlite3_module)(unsafe.Pointer((*Tsqlite3_vtab)(unsafe.Pointer(pVTab)).FpModule)).FiVersion < 4 {
					goto _62
				}
				if (*Tsqlite3_module)(unsafe.Pointer((*Tsqlite3_vtab)(unsafe.Pointer(pVTab)).FpModule)).FxIntegrity == 0 {
					goto _62
				}
				_sqlite3VdbeAddOp3(tls, v, int32(OP_VCheck), i9, int32(3), isQuick)
				(*TTable)(unsafe.Pointer(pTab11)).FnTabRef = (*TTable)(unsafe.Pointer(pTab11)).FnTabRef + 1
				_sqlite3VdbeAppendP4(tls, v, pTab11, -int32(15))
				a11 = _sqlite3VdbeAddOp1(tls, v, int32(OP_IsNull), int32(3))
				_integrityCheckResultRow(tls, v)
				_sqlite3VdbeJumpHere(tls, v, a11)
				goto _62
				goto _62
			_62:
				;
				x2 = (*THashElem)(unsafe.Pointer(x2)).Fnext
			}
			goto _40
		_40:
			;
			i9 = i9 + 1
		}
		aOp2 = _sqlite3VdbeAddOpList(tls, v, int32(uint64(28)/uint64(4)), uintptr(unsafe.Pointer(&_endCode)), _iLn21)
		if aOp2 != 0 {
			(*(*TVdbeOp)(unsafe.Pointer(aOp2))).Fp2 = int32(1) - *(*int32)(unsafe.Pointer(bp + 68))
			(*(*TVdbeOp)(unsafe.Pointer(aOp2 + 2*24))).Fp4type = int8(-1)
			*(*uintptr)(unsafe.Pointer(aOp2 + 2*24 + 16)) = __ccgo_ts + 19902
			(*(*TVdbeOp)(unsafe.Pointer(aOp2 + 5*24))).Fp4type = int8(-1)
			*(*uintptr)(unsafe.Pointer(aOp2 + 5*24 + 16)) = _sqlite3ErrStr(tls, int32(SQLITE_CORRUPT))
		}
		_sqlite3VdbeChangeP3(tls, v, 0, _sqlite3VdbeCurrentAddr(tls, v)-2)
		break
		fallthrough
	case int32(PragTyp_ENCODING):
		if !(zRight != 0) {
			if _sqlite3ReadSchema(tls, pParse) != 0 {
				goto pragma_out
			}
			_returnSingleText(tls, v, _encnames1[(*Tsqlite3)(unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb)).Fenc].FzName)
		} else {
			if (*Tsqlite3)(unsafe.Pointer(db)).FmDbFlags&64 == 0 {
				pEnc = uintptr(unsafe.Pointer(&_encnames1))
				for {
					if !((*struct {
						FzName uintptr
						Fenc   Tu8
					})(unsafe.Pointer(pEnc)).FzName != 0) {
						break
					}
					if 0 == _sqlite3StrICmp(tls, zRight, (*struct {
						FzName uintptr
						Fenc   Tu8
					})(unsafe.Pointer(pEnc)).FzName) {
						if (*struct {
							FzName uintptr
							Fenc   Tu8
						})(unsafe.Pointer(pEnc)).Fenc != 0 {
							v2 = int32((*struct {
								FzName uintptr
								Fenc   Tu8
							})(unsafe.Pointer(pEnc)).Fenc)
						} else {
							v2 = int32(SQLITE_UTF16LE)
						}
						enc = uint8(v2)
						(*TSchema)(unsafe.Pointer((*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb))).FpSchema)).Fenc = enc
						_sqlite3SetTextEncoding(tls, db, enc)
						break
					}
					goto _63
				_63:
					;
					pEnc += 16
				}
				if !((*struct {
					FzName uintptr
					Fenc   Tu8
				})(unsafe.Pointer(pEnc)).FzName != 0) {
					_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+19963, libc.VaList(bp+120, zRight))
				}
			}
		}
		break
		fallthrough
	case int32(PragTyp_HEADER_VALUE):
		iCookie = int32((*TPragmaName)(unsafe.Pointer(pPragma)).FiArg)
		_sqlite3VdbeUsesBtree(tls, v, iDb)
		if zRight != 0 && int32((*TPragmaName)(unsafe.Pointer(pPragma)).FmPragFlg)&8 == 0 {
			aOp3 = _sqlite3VdbeAddOpList(tls, v, int32(uint64(8)/uint64(4)), uintptr(unsafe.Pointer(&_setCookie)), 0)
			if 0 != 0 {
				break
			}
			(*(*TVdbeOp)(unsafe.Pointer(aOp3))).Fp1 = iDb
			(*(*TVdbeOp)(unsafe.Pointer(aOp3 + 1*24))).Fp1 = iDb
			(*(*TVdbeOp)(unsafe.Pointer(aOp3 + 1*24))).Fp2 = iCookie
			(*(*TVdbeOp)(unsafe.Pointer(aOp3 + 1*24))).Fp3 = _sqlite3Atoi(tls, zRight)
			(*(*TVdbeOp)(unsafe.Pointer(aOp3 + 1*24))).Fp5 = uint16(1)
			if iCookie == 1 && (*Tsqlite3)(unsafe.Pointer(db)).Fflags&268435456 != 0 {
				(*(*TVdbeOp)(unsafe.Pointer(aOp3 + 1*24))).Fopcode = uint8(OP_Noop)
			}
		} else {
			aOp4 = _sqlite3VdbeAddOpList(tls, v, int32(uint64(12)/uint64(4)), uintptr(unsafe.Pointer(&_readCookie)), 0)
			if 0 != 0 {
				break
			}
			(*(*TVdbeOp)(unsafe.Pointer(aOp4))).Fp1 = iDb
			(*(*TVdbeOp)(unsafe.Pointer(aOp4 + 1*24))).Fp1 = iDb
			(*(*TVdbeOp)(unsafe.Pointer(aOp4 + 1*24))).Fp3 = iCookie
			_sqlite3VdbeReusable(tls, v)
		}
		break
		fallthrough
	case int32(PragTyp_COMPILE_OPTIONS):
		i10 = 0
		(*TParse)(unsafe.Pointer(pParse)).FnMem = int32(1)
		for {
			v2 = i10
			i10 = i10 + 1
			v1 = Xsqlite3_compileoption_get(tls, v2)
			zOpt = v1
			if !(v1 != 0) {
				break
			}
			_sqlite3VdbeLoadString(tls, v, int32(1), zOpt)
			_sqlite3VdbeAddOp2(tls, v, int32(OP_ResultRow), int32(1), int32(1))
		}
		_sqlite3VdbeReusable(tls, v)
		break
		fallthrough
	case int32(PragTyp_WAL_CHECKPOINT):
		if (*TToken)(unsafe.Pointer(pId2)).Fz != 0 {
			v2 = iDb
		} else {
			v2 = int32(12)
		}
		iBt = v2
		eMode2 = SQLITE_CHECKPOINT_PASSIVE
		if zRight != 0 {
			if _sqlite3StrICmp(tls, zRight, __ccgo_ts+19129) == 0 {
				eMode2 = int32(SQLITE_CHECKPOINT_FULL)
			} else {
				if _sqlite3StrICmp(tls, zRight, __ccgo_ts+19988) == 0 {
					eMode2 = int32(SQLITE_CHECKPOINT_RESTART)
				} else {
					if _sqlite3StrICmp(tls, zRight, __ccgo_ts+19282) == 0 {
						eMode2 = int32(SQLITE_CHECKPOINT_TRUNCATE)
					} else {
						if _sqlite3StrICmp(tls, zRight, __ccgo_ts+19996) == 0 {
							eMode2 = -int32(1)
						}
					}
				}
			}
		}
		(*TParse)(unsafe.Pointer(pParse)).FnMem = int32(3)
		_sqlite3VdbeAddOp3(tls, v, int32(OP_Checkpoint), iBt, eMode2, int32(1))
		_sqlite3VdbeAddOp2(tls, v, int32(OP_ResultRow), int32(1), int32(3))
		break
		fallthrough
	case int32(PragTyp_WAL_AUTOCHECKPOINT):
		if zRight != 0 {
			Xsqlite3_wal_autocheckpoint(tls, db, _sqlite3Atoi(tls, zRight))
		}
		if (*Tsqlite3)(unsafe.Pointer(db)).FxWalCallback == __ccgo_fp(callback_sqlite3WalDefaultHook()) {
			v2 = int32(int64((*Tsqlite3)(unsafe.Pointer(db)).FpWalArg))
		} else {
			v2 = 0
		}
		_returnSingleInt(tls, v, int64(v2))
		break
		fallthrough
	case int32(PragTyp_SHRINK_MEMORY):
		Xsqlite3_db_release_memory(tls, db)
		break
		fallthrough
	case int32(PragTyp_OPTIMIZE):
		nCheck = 0
		nBtree = 0
		if zRight != 0 {
			opMask = uint32(_sqlite3Atoi(tls, zRight))
			if opMask&2 == 0 {
				break
			}
		} else {
			opMask = uint32(0xfffe)
		}
		if opMask&16 == 0 {
			nLimit = 0
		} else {
			if (*Tsqlite3)(unsafe.Pointer(db)).FnAnalysisLimit > 0 && (*Tsqlite3)(unsafe.Pointer(db)).FnAnalysisLimit < 2000 {
				nLimit = 0
			} else {
				nLimit = int32(SQLITE_DEFAULT_OPTIMIZE_LIMIT)
			}
		}
		v1 = pParse + 56
		v2 = *(*int32)(unsafe.Pointer(v1))
		*(*int32)(unsafe.Pointer(v1)) = *(*int32)(unsafe.Pointer(v1)) + 1
		iTabCur = v2
		if zDb != 0 {
			v2 = iDb
		} else {
			v2 = (*Tsqlite3)(unsafe.Pointer(db)).FnDb - 1
		}
		iDbLast = v2
		for {
			if !(iDb <= iDbLast) {
				break
			}
			if iDb == 1 {
				goto _71
			}
			_sqlite3CodeVerifySchema(tls, pParse, iDb)
			pSchema = (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb)*32))).FpSchema
			k4 = (*THash)(unsafe.Pointer(pSchema + 8)).Ffirst
			for {
				if !(k4 != 0) {
					break
				}
				pTab12 = (*THashElem)(unsafe.Pointer(k4)).Fdata
				if !(int32((*TTable)(unsafe.Pointer(pTab12)).FeTabType) == int32(0)) {
					goto _73
				}
				if 0 == Xsqlite3_strnicmp(tls, (*TTable)(unsafe.Pointer(pTab12)).FzName, __ccgo_ts+6830, int32(7)) {
					goto _73
				}
				szThreshold = (*TTable)(unsafe.Pointer(pTab12)).FnRowLogEst
				nIndex = 0
				pIdx7 = (*TTable)(unsafe.Pointer(pTab12)).FpIndex
				for {
					if !(pIdx7 != 0) {
						break
					}
					nIndex = nIndex + 1
					if !(int32(uint32(*(*uint16)(unsafe.Pointer(pIdx7 + 100))&0x80>>7)) != 0) {
						szThreshold = int16(-int32(1))
					}
					goto _74
				_74:
					;
					pIdx7 = (*TIndex)(unsafe.Pointer(pIdx7)).FpNext
				}
				if (*TTable)(unsafe.Pointer(pTab12)).FtabFlags&256 != 0 {
				} else {
					if opMask&65536 != 0 {
					} else {
						if (*TTable)(unsafe.Pointer(pTab12)).FpIndex != 0 && int32(szThreshold) < 0 {
						} else {
							goto _73
						}
					}
				}
				nCheck = nCheck + 1
				if nCheck == 2 {
					_sqlite3BeginWriteOperation(tls, pParse, 0, iDb)
				}
				nBtree = nBtree + (nIndex + 1)
				_sqlite3OpenTable(tls, pParse, iTabCur, iDb, pTab12, int32(OP_OpenRead))
				if int32(szThreshold) >= 0 {
					iRange = int16(33)
					if int32(szThreshold) >= int32(iRange) {
						v2 = int32(szThreshold) - int32(iRange)
					} else {
						v2 = -int32(1)
					}
					_sqlite3VdbeAddOp4Int(tls, v, int32(OP_IfSizeBetween), iTabCur, int32(uint32(_sqlite3VdbeCurrentAddr(tls, v)+2)+opMask&1), v2, int32(szThreshold)+int32(iRange))
				} else {
					_sqlite3VdbeAddOp2(tls, v, int32(OP_Rewind), iTabCur, int32(uint32(_sqlite3VdbeCurrentAddr(tls, v)+2)+opMask&1))
				}
				zSubSql = _sqlite3MPrintf(tls, db, __ccgo_ts+20001, libc.VaList(bp+120, (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb + uintptr(iDb)*32))).FzDbSName, (*TTable)(unsafe.Pointer(pTab12)).FzName))
				if opMask&1 != 0 {
					r11 = _sqlite3GetTempReg(tls, pParse)
					_sqlite3VdbeAddOp4(tls, v, int32(OP_String8), 0, r11, 0, zSubSql, -int32(7))
					_sqlite3VdbeAddOp2(tls, v, int32(OP_ResultRow), r11, int32(1))
				} else {
					if nLimit != 0 {
						v2 = int32(0x02)
					} else {
						v2 = 00
					}
					_sqlite3VdbeAddOp4(tls, v, int32(OP_SqlExec), v2, nLimit, 0, zSubSql, -int32(7))
				}
				goto _73
			_73:
				;
				k4 = (*THashElem)(unsafe.Pointer(k4)).Fnext
			}
			goto _71
		_71:
			;
			iDb = iDb + 1
		}
		_sqlite3VdbeAddOp0(tls, v, int32(OP_Expire))
		if !((*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed != 0) && nLimit > 0 && nBtree > 100 {
			nLimit = int32(100) * nLimit / nBtree
			if nLimit < 100 {
				nLimit = int32(100)
			}
			aOp5 = _sqlite3VdbeGetOp(tls, v, 0)
			iEnd = _sqlite3VdbeCurrentAddr(tls, v)
			iAddr1 = 0
			for {
				if !(iAddr1 < iEnd) {
					break
				}
				if int32((*(*TVdbeOp)(unsafe.Pointer(aOp5 + uintptr(iAddr1)*24))).Fopcode) == 149 {
					(*(*TVdbeOp)(unsafe.Pointer(aOp5 + uintptr(iAddr1)*24))).Fp2 = nLimit
				}
				goto _77
			_77:
				;
				iAddr1 = iAddr1 + 1
			}
		}
		break
		fallthrough
	default:
		*(*int32)(unsafe.Pointer(bp + 72)) = 0
		if zRight != 0 && _sqlite3GetInt32(tls, zRight, bp+72) != 0 {
			Xsqlite3_busy_timeout(tls, db, *(*int32)(unsafe.Pointer(bp + 72)))
		}
		_returnSingleInt(tls, v, int64((*Tsqlite3)(unsafe.Pointer(db)).FbusyTimeout))
		break
		fallthrough
	case int32(PragTyp_SOFT_HEAP_LIMIT):
		if zRight != 0 && _sqlite3DecOrHexToI64(tls, zRight, bp+80) == SQLITE_OK {
			Xsqlite3_soft_heap_limit64(tls, *(*Tsqlite3_int64)(unsafe.Pointer(bp + 80)))
		}
		_returnSingleInt(tls, v, Xsqlite3_soft_heap_limit64(tls, int64(-int32(1))))
		break
		fallthrough
	case int32(PragTyp_HARD_HEAP_LIMIT):
		if zRight != 0 && _sqlite3DecOrHexToI64(tls, zRight, bp+88) == SQLITE_OK {
			iPrior = Xsqlite3_hard_heap_limit64(tls, int64(-int32(1)))
			if *(*Tsqlite3_int64)(unsafe.Pointer(bp + 88)) > 0 && (iPrior == 0 || iPrior > *(*Tsqlite3_int64)(unsafe.Pointer(bp + 88))) {
				Xsqlite3_hard_heap_limit64(tls, *(*Tsqlite3_int64)(unsafe.Pointer(bp + 88)))
			}
		}
		_returnSingleInt(tls, v, Xsqlite3_hard_heap_limit64(tls, int64(-int32(1))))
		break
		fallthrough
	case int32(PragTyp_THREADS):
		if zRight != 0 && _sqlite3DecOrHexToI64(tls, zRight, bp+96) == SQLITE_OK && *(*Tsqlite3_int64)(unsafe.Pointer(bp + 96)) >= 0 {
			Xsqlite3_limit(tls, db, int32(SQLITE_LIMIT_WORKER_THREADS), int32(*(*Tsqlite3_int64)(unsafe.Pointer(bp + 96))&int64(2147483647)))
		}
		_returnSingleInt(tls, v, int64(Xsqlite3_limit(tls, db, int32(SQLITE_LIMIT_WORKER_THREADS), -int32(1))))
		break
		fallthrough
	case int32(PragTyp_ANALYSIS_LIMIT):
		if zRight != 0 && _sqlite3DecOrHexToI64(tls, zRight, bp+104) == SQLITE_OK && *(*Tsqlite3_int64)(unsafe.Pointer(bp + 104)) >= 0 {
			(*Tsqlite3)(unsafe.Pointer(db)).FnAnalysisLimit = int32(*(*Tsqlite3_int64)(unsafe.Pointer(bp + 104)) & int64(2147483647))
		}
		_returnSingleInt(tls, v, int64((*Tsqlite3)(unsafe.Pointer(db)).FnAnalysisLimit))
		break
	}
	if int32((*TPragmaName)(unsafe.Pointer(pPragma)).FmPragFlg)&4 != 0 && zRight != 0 {
	}
	goto pragma_out
pragma_out:
	;
	_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), zLeft)
	_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), zRight)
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
	if nBytes >= 0 && (nBytes == 0 || int32(*(*int8)(unsafe.Pointer(zSql + uintptr(nBytes-1)))) != 0) {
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
			_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+17413, libc.VaList(bp+8, (*TTable)(unsafe.Pointer((*TFKey)(unsafe.Pointer(pFKey)).FpFrom)).FzName, (*TFKey)(unsafe.Pointer(pFKey)).FzTo))
		}
		_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer((*TParse)(unsafe.Pointer(pParse)).Fdb), aiCol)
		return int32(1)
	}
	*(*uintptr)(ppIdx) = pIdx
	return 0
}

type Tblksize_t = int64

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
		libc.Xmemset(tls, pShmNode, 0, uint64(96)+uint64(nShmFilename))
		v1 = pShmNode + 1*96
		(*TunixShmNode)(unsafe.Pointer(pShmNode)).FzFilename = v1
		zShm = v1
		Xsqlite3_snprintf(tls, nShmFilename, zShm, __ccgo_ts+3996, libc.VaList(bp+152, zBasePath))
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
			if 0 == Xsqlite3_uri_boolean(tls, (*TunixFile)(unsafe.Pointer(pDbFd)).FzPath, __ccgo_ts+4003, 0) {
				(*TunixShmNode)(unsafe.Pointer(pShmNode)).FhShm = _robust_open(tls, zShm, int32(131138), (*(*Tstat)(unsafe.Pointer(bp))).Fst_mode&uint32(511))
			}
			if (*TunixShmNode)(unsafe.Pointer(pShmNode)).FhShm < 0 {
				(*TunixShmNode)(unsafe.Pointer(pShmNode)).FhShm = _robust_open(tls, zShm, int32(131072), (*(*Tstat)(unsafe.Pointer(bp))).Fst_mode&uint32(511))
				if (*TunixShmNode)(unsafe.Pointer(pShmNode)).FhShm < 0 {
					rc = _unixLogErrorAtLine(tls, _sqlite3CantopenError(tls, int32(45843)), __ccgo_ts+3556, zShm, int32(45843))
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

type Tnlink_t = uint64

func _unixTempFileDir(tls *libc.TLS) (r uintptr) {
	bp := tls.Alloc(144)
	defer tls.Free(144)
	var i uint32
	var zDir uintptr
	var _ Tstat
	i = uint32(0)
	for {
		if !(i < 7) {
			break
		}
		switch i {
		case uint32(0):
			zDir = Xsqlite3_temp_directory
		case uint32(1):
			zDir = libc.Xgetenv(tls, __ccgo_ts+4039)
		case uint32(2):
			zDir = libc.Xgetenv(tls, __ccgo_ts+4053)
		case uint32(3):
			zDir = __ccgo_ts + 4060
		case uint32(4):
			zDir = __ccgo_ts + 4069
		case uint32(5):
			zDir = __ccgo_ts + 4078
		default:
			zDir = __ccgo_ts + 1767
			break
		}
		if zDir != 0 && (*(*func(*libc.TLS, uintptr, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(4)].FpCurrent})))(tls, zDir, bp) == 0 && (*(*Tstat)(unsafe.Pointer(bp))).Fst_mode&61440 == 16384 && (*(*func(*libc.TLS, uintptr, int32) int32)(unsafe.Pointer(&struct{ uintptr }{_aSyscall[int32(2)].FpCurrent})))(tls, zDir, int32(03)) == 0 {
			return zDir
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	return uintptr(0)
}

func _dbpageUpdate(tls *libc.TLS, pVtab uintptr, argc int32, argv uintptr, pRowid uintptr) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var aPage, pBt, pData, pPager, pTab, zErr, zSchema uintptr
	var iDb, isInsert, rc, szPage, v1 int32
	var pgno TPgno
	var pgno64 Tsqlite3_int64
	var _ uintptr
	pTab = pVtab
	*(*uintptr)(unsafe.Pointer(bp)) = uintptr(0)
	rc = SQLITE_OK
	zErr = uintptr(0)
	_ = pRowid
	if (*Tsqlite3)(unsafe.Pointer((*TDbpageTable)(unsafe.Pointer(pTab)).Fdb)).Fflags&268435456 != 0 {
		zErr = __ccgo_ts + 35290
		goto update_fail
	}
	if argc == 1 {
		zErr = __ccgo_ts + 35300
		goto update_fail
	}
	if Xsqlite3_value_type(tls, *(*uintptr)(unsafe.Pointer(argv))) == 5 {
		pgno64 = Xsqlite3_value_int64(tls, *(*uintptr)(unsafe.Pointer(argv + 2*8)))
		isInsert = int32(1)
	} else {
		pgno64 = int64(uint32(Xsqlite3_value_int64(tls, *(*uintptr)(unsafe.Pointer(argv)))))
		if Xsqlite3_value_int64(tls, *(*uintptr)(unsafe.Pointer(argv + 1*8))) != pgno64 {
			zErr = __ccgo_ts + 35314
			goto update_fail
		}
		isInsert = 0
	}
	if Xsqlite3_value_type(tls, *(*uintptr)(unsafe.Pointer(argv + 4*8))) == 5 {
		iDb = 0
	} else {
		zSchema = Xsqlite3_value_text(tls, *(*uintptr)(unsafe.Pointer(argv + 4*8)))
		iDb = _sqlite3FindDbName(tls, (*TDbpageTable)(unsafe.Pointer(pTab)).Fdb, zSchema)
		if iDb < 0 {
			zErr = __ccgo_ts + 35328
			goto update_fail
		}
	}
	pBt = (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer((*TDbpageTable)(unsafe.Pointer(pTab)).Fdb)).FaDb + uintptr(iDb)*32))).FpBt
	if pgno64 < 1 || pgno64 > int64(4294967294) || pBt == 0 {
		zErr = __ccgo_ts + 35343
		goto update_fail
	}
	pgno = uint32(pgno64)
	szPage = _sqlite3BtreeGetPageSize(tls, pBt)
	if Xsqlite3_value_type(tls, *(*uintptr)(unsafe.Pointer(argv + 3*8))) != 4 || Xsqlite3_value_bytes(tls, *(*uintptr)(unsafe.Pointer(argv + 3*8))) != szPage {
		if Xsqlite3_value_type(tls, *(*uintptr)(unsafe.Pointer(argv + 3*8))) == 5 && isInsert != 0 && pgno > 1 {
			(*TDbpageTable)(unsafe.Pointer(pTab)).FiDbTrunc = iDb
			(*TDbpageTable)(unsafe.Pointer(pTab)).FpgnoTrunc = pgno - 1
			pgno = uint32(1)
		} else {
			zErr = __ccgo_ts + 35359
			goto update_fail
		}
	}
	if _dbpageBeginTrans(tls, pTab) != SQLITE_OK {
		zErr = __ccgo_ts + 35374
		goto update_fail
	}
	pPager = _sqlite3BtreePager(tls, pBt)
	rc = _sqlite3PagerGet(tls, pPager, pgno, bp, 0)
	if rc == SQLITE_OK {
		pData = Xsqlite3_value_blob(tls, *(*uintptr)(unsafe.Pointer(argv + 3*8)))
		v1 = _sqlite3PagerWrite(tls, *(*uintptr)(unsafe.Pointer(bp)))
		rc = v1
		if v1 == SQLITE_OK && pData != 0 {
			aPage = _sqlite3PagerGetData(tls, *(*uintptr)(unsafe.Pointer(bp)))
			libc.Xmemcpy(tls, aPage, pData, uint64(szPage))
			(*TDbpageTable)(unsafe.Pointer(pTab)).FpgnoTrunc = uint32(0)
		}
	}
	if rc != SQLITE_OK {
		(*TDbpageTable)(unsafe.Pointer(pTab)).FpgnoTrunc = uint32(0)
	}
	_sqlite3PagerUnref(tls, *(*uintptr)(unsafe.Pointer(bp)))
	return rc
	goto update_fail
update_fail:
	;
	(*TDbpageTable)(unsafe.Pointer(pTab)).FpgnoTrunc = uint32(0)
	Xsqlite3_free(tls, (*Tsqlite3_vtab)(unsafe.Pointer(pVtab)).FzErrMsg)
	(*Tsqlite3_vtab)(unsafe.Pointer(pVtab)).FzErrMsg = Xsqlite3_mprintf(tls, __ccgo_ts+3982, libc.VaList(bp+16, zErr))
	return int32(SQLITE_ERROR)
}

func _fts5SetupTokendataIter(tls *libc.TLS, p uintptr, pToken uintptr, nToken int32, pColset uintptr) (r uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var bDone, flags, iLvl, iSeg, iSeg1, ii, ii1 int32
	var pII, pIter, pNew, pNewIter, pPrev, pPrevIter, pRet, pSeg, pSet, pSmall, pStruct, v1 uintptr
	var _ TFts5Buffer
	pRet = uintptr(0)
	pSet = uintptr(0)
	pStruct = uintptr(0)
	flags = int32(264)
	*(*TFts5Buffer)(unsafe.Pointer(bp)) = TFts5Buffer{}
	pSmall = uintptr(0)
	_fts5IndexFlush(tls, p)
	pStruct = _fts5StructureRead(tls, p)
	for (*TFts5Index)(unsafe.Pointer(p)).Frc == SQLITE_OK {
		if pSet != 0 {
			v1 = *(*uintptr)(unsafe.Pointer(pSet + 72 + uintptr((*TFts5TokenDataIter)(unsafe.Pointer(pSet)).FnIter-1)*8))
		} else {
			v1 = uintptr(0)
		}
		pPrev = v1
		pNew = uintptr(0)
		pNewIter = uintptr(0)
		pPrevIter = uintptr(0)
		pNew = _fts5MultiIterAlloc(tls, p, (*TFts5Structure)(unsafe.Pointer(pStruct)).FnSegment)
		if pSmall != 0 {
			_sqlite3Fts5BufferSet(tls, unsafe.Pointer(p+60), bp, (*TFts5Buffer)(unsafe.Pointer(pSmall)).Fn, (*TFts5Buffer)(unsafe.Pointer(pSmall)).Fp)
			_sqlite3Fts5BufferAppendBlob(tls, unsafe.Pointer(p+60), bp, uint32(1), __ccgo_ts+39875)
		} else {
			_sqlite3Fts5BufferSet(tls, unsafe.Pointer(p+60), bp, nToken, pToken)
		}
		if (*TFts5Index)(unsafe.Pointer(p)).Frc != 0 {
			_fts5IterClose(tls, pNew)
			break
		}
		pNewIter = pNew + 104
		if pPrev != 0 {
			v1 = pPrev + 104
		} else {
			v1 = uintptr(0)
		}
		pPrevIter = v1
		iLvl = 0
		for {
			if !(iLvl < (*TFts5Structure)(unsafe.Pointer(pStruct)).FnLevel) {
				break
			}
			iSeg = (*(*TFts5StructureLevel)(unsafe.Pointer(pStruct + 32 + uintptr(iLvl)*16))).FnSeg - 1
			for {
				if !(iSeg >= 0) {
					break
				}
				pSeg = (*(*TFts5StructureLevel)(unsafe.Pointer(pStruct + 32 + uintptr(iLvl)*16))).FaSeg + uintptr(iSeg)*56
				bDone = 0
				if pPrevIter != 0 {
					if _fts5BufferCompare(tls, unsafe.Pointer(pSmall), unsafe.Pointer(pPrevIter+96)) != 0 {
						libc.Xmemcpy(tls, pNewIter, pPrevIter, uint64(128))
						*(*[128]byte)(unsafe.Pointer(pPrevIter)) = [128]byte{}
						bDone = int32(1)
					} else {
						if (*TFts5SegIter)(unsafe.Pointer(pPrevIter)).FiEndofDoclist > (*TFts5Data)(unsafe.Pointer((*TFts5SegIter)(unsafe.Pointer(pPrevIter)).FpLeaf)).FszLeaf {
							_fts5SegIterNextInit(tls, p, (*(*TFts5Buffer)(unsafe.Pointer(bp))).Fp, (*(*TFts5Buffer)(unsafe.Pointer(bp))).Fn-1, pSeg, pNewIter)
							bDone = int32(1)
						}
					}
				}
				if bDone == 0 {
					_fts5SegIterSeekInit(tls, p, (*(*TFts5Buffer)(unsafe.Pointer(bp))).Fp, (*(*TFts5Buffer)(unsafe.Pointer(bp))).Fn, flags, pSeg, pNewIter)
				}
				if pPrevIter != 0 {
					if (*TFts5SegIter)(unsafe.Pointer(pPrevIter)).FpTombArray != 0 {
						(*TFts5SegIter)(unsafe.Pointer(pNewIter)).FpTombArray = (*TFts5SegIter)(unsafe.Pointer(pPrevIter)).FpTombArray
						(*TFts5TombstoneArray)(unsafe.Pointer((*TFts5SegIter)(unsafe.Pointer(pNewIter)).FpTombArray)).FnRef = (*TFts5TombstoneArray)(unsafe.Pointer((*TFts5SegIter)(unsafe.Pointer(pNewIter)).FpTombArray)).FnRef + 1
					}
				} else {
					_fts5SegIterAllocTombstone(tls, p, pNewIter)
				}
				pNewIter += 128
				if pPrevIter != 0 {
					pPrevIter += 128
				}
				if (*TFts5Index)(unsafe.Pointer(p)).Frc != 0 {
					break
				}
				goto _4
			_4:
				;
				iSeg = iSeg - 1
			}
			goto _3
		_3:
			;
			iLvl = iLvl + 1
		}
		_fts5TokendataSetTermIfEof(tls, pPrev, pSmall)
		(*TFts5Iter)(unsafe.Pointer(pNew)).FbSkipEmpty = uint8(1)
		(*TFts5Iter)(unsafe.Pointer(pNew)).FpColset = pColset
		_fts5IterSetOutputCb(tls, p+60, pNew)
		pSmall = uintptr(0)
		ii = 0
		for {
			if !(ii < (*TFts5Iter)(unsafe.Pointer(pNew)).FnSeg) {
				break
			}
			pII = pNew + 104 + uintptr(ii)*128
			if 0 == _fts5IsTokendataPrefix(tls, pII+96, pToken, nToken) {
				_fts5SegIterSetEOF(tls, pII)
			}
			if (*TFts5SegIter)(unsafe.Pointer(pII)).FpLeaf != 0 && (!(pSmall != 0) || _fts5BufferCompare(tls, unsafe.Pointer(pSmall), unsafe.Pointer(pII+96)) > 0) {
				pSmall = pII + 96
			}
			goto _5
		_5:
			;
			ii = ii + 1
		}
		if pSmall == 0 {
			_fts5IterClose(tls, pNew)
			break
		}
		pSet = _fts5AppendTokendataIter(tls, p, pSet, pNew)
	}
	if (*TFts5Index)(unsafe.Pointer(p)).Frc == SQLITE_OK && pSet != 0 {
		ii1 = 0
		for {
			if !(int64(ii1) < (*TFts5TokenDataIter)(unsafe.Pointer(pSet)).FnIter) {
				break
			}
			pIter = *(*uintptr)(unsafe.Pointer(pSet + 72 + uintptr(ii1)*8))
			iSeg1 = 0
			for {
				if !(iSeg1 < (*TFts5Iter)(unsafe.Pointer(pIter)).FnSeg) {
					break
				}
				(*(*TFts5SegIter)(unsafe.Pointer(pIter + 104 + uintptr(iSeg1)*128))).Fflags |= int32(FTS5_SEGITER_ONETERM)
				goto _7
			_7:
				;
				iSeg1 = iSeg1 + 1
			}
			_fts5MultiIterFinishSetup(tls, p, pIter)
			goto _6
		_6:
			;
			ii1 = ii1 + 1
		}
	}
	if (*TFts5Index)(unsafe.Pointer(p)).Frc == SQLITE_OK {
		pRet = _fts5MultiIterAlloc(tls, p, 0)
	}
	if pRet != 0 {
		(*TFts5Iter)(unsafe.Pointer(pRet)).FnSeg = 0
		(*TFts5Iter)(unsafe.Pointer(pRet)).FpTokenDataIter = pSet
		if pSet != 0 {
			_fts5IterSetOutputsTokendata(tls, pRet)
		} else {
			(*TFts5Iter)(unsafe.Pointer(pRet)).Fbase.FbEof = uint8(1)
		}
	} else {
		_fts5TokendataIterDelete(tls, pSet)
	}
	_fts5StructureRelease(tls, pStruct)
	_sqlite3Fts5BufferFree(tls, bp)
	return pRet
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
	Xsqlite3_str_appendf(tls, pSql, __ccgo_ts+35032, libc.VaList(bp+8, (*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer((*TStatTable)(unsafe.Pointer(pTab)).Fdb)).FaDb + uintptr((*TStatCursor)(unsafe.Pointer(pCsr)).FiDb)*32))).FzDbSName))
	if zName != 0 {
		Xsqlite3_str_appendf(tls, pSql, __ccgo_ts+35187, libc.VaList(bp+8, zName))
	}
	if idxNum&8 != 0 {
		Xsqlite3_str_appendf(tls, pSql, __ccgo_ts+35201, 0)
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

func _unixLock(tls *libc.TLS, id uintptr, eFileLock int32) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var pFile, pInode uintptr
	var rc, tErrno, v2 int32
	var v1 Toff_t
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
		if libc.AtomicLoadPInt32(uintptr(unsafe.Pointer(&_ofdEnabled))) != 0 && libc.AtomicLoadPInt32(uintptr(unsafe.Pointer(&_ofdSupported))) != 0 && (*TunixInodeInfo)(unsafe.Pointer(pInode)).FbLockIsReadOnly != 0 && int32((*TunixFile)(unsafe.Pointer(pFile)).FctrlFlags)&2 == 0 {
			(*(*Tflock)(unsafe.Pointer(bp))).Fl_type = F_RDLCK
			(*(*Tflock)(unsafe.Pointer(bp))).Fl_whence = 0
			(*(*Tflock)(unsafe.Pointer(bp))).Fl_start = int64(_sqlite3PendingByte + int32(2))
			(*(*Tflock)(unsafe.Pointer(bp))).Fl_len = int64(SHARED_SIZE)
			if _osFcntlOfd(tls, (*TunixFile)(unsafe.Pointer(pFile)).Fh, int32(F_SETLK), bp) == 0 {
				(*(*Tflock)(unsafe.Pointer(bp))).Fl_type = int16(F_UNLCK)
				v1 = int64(0)
				(*(*Tflock)(unsafe.Pointer(bp))).Fl_len = v1
				(*(*Tflock)(unsafe.Pointer(bp))).Fl_start = v1
				_osFcntlOfd(tls, (*TunixInodeInfo)(unsafe.Pointer(pInode)).FhLock, int32(F_SETLK), bp)
				(*TunixInodeInfo)(unsafe.Pointer(pInode)).FhLock = (*TunixFile)(unsafe.Pointer(pFile)).Fh
				(*TunixInodeInfo)(unsafe.Pointer(pInode)).FbLockIsReadOnly = uint8(0)
			}
		}
		(*TunixFile)(unsafe.Pointer(pFile)).FeFileLock = uint8(SHARED_LOCK)
		(*TunixInodeInfo)(unsafe.Pointer(pInode)).FnShared = (*TunixInodeInfo)(unsafe.Pointer(pInode)).FnShared + 1
		(*TunixInodeInfo)(unsafe.Pointer(pInode)).FnLock = (*TunixInodeInfo)(unsafe.Pointer(pInode)).FnLock + 1
		goto end_lock
	}
	(*(*Tflock)(unsafe.Pointer(bp))).Fl_len = int64(1)
	(*(*Tflock)(unsafe.Pointer(bp))).Fl_whence = 0
	if eFileLock == 1 || eFileLock == 4 && int32((*TunixFile)(unsafe.Pointer(pFile)).FeFileLock) == 2 {
		if eFileLock == 1 {
			v2 = F_RDLCK
		} else {
			v2 = int32(F_WRLCK)
		}
		(*(*Tflock)(unsafe.Pointer(bp))).Fl_type = int16(v2)
		(*(*Tflock)(unsafe.Pointer(bp))).Fl_start = int64(_sqlite3PendingByte)
		if _unixFileLock(tls, pFile, bp) != 0 {
			tErrno = *(*int32)(unsafe.Pointer(libc.X__errno_location(tls)))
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
			tErrno = *(*int32)(unsafe.Pointer(libc.X__errno_location(tls)))
			rc = _sqliteErrorFromPosixError(tls, tErrno, int32(3850))
		}
		(*(*Tflock)(unsafe.Pointer(bp))).Fl_start = int64(_sqlite3PendingByte)
		(*(*Tflock)(unsafe.Pointer(bp))).Fl_len = int64(1)
		(*(*Tflock)(unsafe.Pointer(bp))).Fl_type = int16(F_UNLCK)
		if _unixFileLock(tls, pFile, bp) != 0 && rc == SQLITE_OK {
			tErrno = *(*int32)(unsafe.Pointer(libc.X__errno_location(tls)))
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
					tErrno = *(*int32)(unsafe.Pointer(libc.X__errno_location(tls)))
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

func _unixShmLock(tls *libc.TLS, fd uintptr, ofst int32, n int32, flags int32) (r int32) {
	var aLock, p, pDbFd, pShmNode, v1 uintptr
	var bUnlock, ii, rc int32
	var mask Tu16
	pDbFd = fd
	rc = SQLITE_OK
	mask = uint16(int32(1)<<(ofst+n) - int32(1)<<ofst)
	p = (*TunixFile)(unsafe.Pointer(pDbFd)).FpShm
	if p == 0 {
		return int32(5130)
	}
	pShmNode = (*TunixShm)(unsafe.Pointer(p)).FpShmNode
	if pShmNode == 0 {
		return int32(5130)
	}
	aLock = pShmNode + 64
	if flags&1 != 0 && (int32((*TunixShm)(unsafe.Pointer(p)).FexclMask)|int32((*TunixShm)(unsafe.Pointer(p)).FsharedMask))&int32(mask) != 0 || flags == int32(6) && 0 == int32((*TunixShm)(unsafe.Pointer(p)).FsharedMask)&int32(mask) || flags == int32(10) {
		Xsqlite3_mutex_enter(tls, (*TunixShmNode)(unsafe.Pointer(pShmNode)).FpShmMutex)
		if rc == SQLITE_OK {
			if flags&1 != 0 {
				bUnlock = int32(1)
				if flags&4 != 0 {
					if *(*int32)(unsafe.Pointer(aLock + uintptr(ofst)*4)) > 1 {
						bUnlock = 0
						*(*int32)(unsafe.Pointer(aLock + uintptr(ofst)*4)) = *(*int32)(unsafe.Pointer(aLock + uintptr(ofst)*4)) - 1
						v1 = p + 18
						*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) & ^int32(mask))
					}
				}
				if bUnlock != 0 {
					rc = _unixShmSystemLock(tls, pDbFd, int32(F_UNLCK), ofst+int32(120), n)
					if rc == SQLITE_OK {
						libc.Xmemset(tls, aLock+uintptr(ofst)*4, 0, uint64(4)*uint64(n))
						v1 = p + 18
						*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) & ^int32(mask))
						v1 = p + 20
						*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) & ^int32(mask))
					}
				}
			} else {
				if flags&4 != 0 {
					if *(*int32)(unsafe.Pointer(aLock + uintptr(ofst)*4)) < 0 {
						rc = int32(SQLITE_BUSY)
					} else {
						if *(*int32)(unsafe.Pointer(aLock + uintptr(ofst)*4)) == 0 {
							rc = _unixShmSystemLock(tls, pDbFd, F_RDLCK, ofst+int32(120), n)
						}
					}
					if rc == SQLITE_OK {
						v1 = p + 18
						*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) | int32(mask))
						*(*int32)(unsafe.Pointer(aLock + uintptr(ofst)*4)) = *(*int32)(unsafe.Pointer(aLock + uintptr(ofst)*4)) + 1
					}
				} else {
					ii = ofst
					for {
						if !(ii < ofst+n) {
							break
						}
						if *(*int32)(unsafe.Pointer(aLock + uintptr(ii)*4)) != 0 {
							rc = int32(SQLITE_BUSY)
							break
						}
						goto _5
					_5:
						;
						ii = ii + 1
					}
					if rc == SQLITE_OK {
						rc = _unixShmSystemLock(tls, pDbFd, int32(F_WRLCK), ofst+int32(120), n)
						if rc == SQLITE_OK {
							v1 = p + 20
							*(*Tu16)(unsafe.Pointer(v1)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v1))) | int32(mask))
							ii = ofst
							for {
								if !(ii < ofst+n) {
									break
								}
								*(*int32)(unsafe.Pointer(aLock + uintptr(ii)*4)) = -int32(1)
								goto _7
							_7:
								;
								ii = ii + 1
							}
						}
					}
				}
			}
		}
		Xsqlite3_mutex_leave(tls, (*TunixShmNode)(unsafe.Pointer(pShmNode)).FpShmMutex)
	}
	return rc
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

func Init4718() {
	p := unsafe.Pointer(&_aSyscall)
	*(*uintptr)(unsafe.Add(p, 8)) = __ccgo_fp(_posixOpen)
	*(*uintptr)(unsafe.Add(p, 32)) = __ccgo_fp(libc.Xclose)
	*(*uintptr)(unsafe.Add(p, 56)) = __ccgo_fp(libc.Xaccess)
	*(*uintptr)(unsafe.Add(p, 80)) = __ccgo_fp(libc.Xgetcwd)
	*(*uintptr)(unsafe.Add(p, 104)) = __ccgo_fp(libc.Xstat)
	*(*uintptr)(unsafe.Add(p, 128)) = __ccgo_fp(libc.Xfstat)
	*(*uintptr)(unsafe.Add(p, 152)) = __ccgo_fp(libc.Xftruncate)
	*(*uintptr)(unsafe.Add(p, 176)) = __ccgo_fp(libc.Xfcntl)
	*(*uintptr)(unsafe.Add(p, 200)) = __ccgo_fp(libc.Xread)
	*(*uintptr)(unsafe.Add(p, 224)) = __ccgo_fp(libc.Xpread)
	*(*uintptr)(unsafe.Add(p, 272)) = __ccgo_fp(libc.Xwrite)
	*(*uintptr)(unsafe.Add(p, 296)) = __ccgo_fp(libc.Xpwrite)
	*(*uintptr)(unsafe.Add(p, 344)) = __ccgo_fp(libc.Xfchmod)
	*(*uintptr)(unsafe.Add(p, 392)) = __ccgo_fp(libc.Xunlink)
	*(*uintptr)(unsafe.Add(p, 416)) = __ccgo_fp(_openDirectory)
	*(*uintptr)(unsafe.Add(p, 440)) = __ccgo_fp(libc.Xmkdir)
	*(*uintptr)(unsafe.Add(p, 464)) = __ccgo_fp(libc.Xrmdir)
	*(*uintptr)(unsafe.Add(p, 488)) = __ccgo_fp(libc.Xfchown)
	*(*uintptr)(unsafe.Add(p, 512)) = __ccgo_fp(libc.Xgeteuid)
	*(*uintptr)(unsafe.Add(p, 536)) = __ccgo_fp(libc.Xmmap)
	*(*uintptr)(unsafe.Add(p, 560)) = __ccgo_fp(libc.Xmunmap)
	*(*uintptr)(unsafe.Add(p, 584)) = __ccgo_fp(libc.Xmremap)
	*(*uintptr)(unsafe.Add(p, 608)) = __ccgo_fp(_unixGetpagesize)
	*(*uintptr)(unsafe.Add(p, 632)) = __ccgo_fp(libc.Xreadlink)
	*(*uintptr)(unsafe.Add(p, 656)) = __ccgo_fp(libc.Xlstat)
}

func Init4719() {
	p := unsafe.Pointer(&_sMutex1)
	*(*uintptr)(unsafe.Add(p, 0)) = __ccgo_fp(_pthreadMutexInit)
	*(*uintptr)(unsafe.Add(p, 8)) = __ccgo_fp(_pthreadMutexEnd)
	*(*uintptr)(unsafe.Add(p, 16)) = __ccgo_fp(_pthreadMutexAlloc)
	*(*uintptr)(unsafe.Add(p, 24)) = __ccgo_fp(_pthreadMutexFree)
	*(*uintptr)(unsafe.Add(p, 32)) = __ccgo_fp(_pthreadMutexEnter)
	*(*uintptr)(unsafe.Add(p, 40)) = __ccgo_fp(_pthreadMutexTry)
	*(*uintptr)(unsafe.Add(p, 48)) = __ccgo_fp(_pthreadMutexLeave)
}

const F_SETLK = 6

type Tflock = struct {
	Fl_type   int16
	Fl_whence int16
	Fl_start  Toff_t
	Fl_len    Toff_t
	Fl_pid    Tpid_t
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

const F_RDLCK = 0

const F_WRLCK = 1

const _SC_PAGESIZE = 30

func _concatFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr) {
	_concatFuncCore(tls, context, argc, argv, 0, __ccgo_ts+1732)
}

func _pthreadMutexEnd(tls *libc.TLS) (r int32) {
	return SQLITE_OK
}

func _pthreadMutexEnter(tls *libc.TLS, p uintptr) {
	libc.Xpthread_mutex_lock(tls, p)
}

func _pthreadMutexFree(tls *libc.TLS, p uintptr) {
	libc.Xpthread_mutex_destroy(tls, p)
	Xsqlite3_free(tls, p)
}

func _pthreadMutexInit(tls *libc.TLS) (r int32) {
	return SQLITE_OK
}

func _pthreadMutexLeave(tls *libc.TLS, p uintptr) {
	libc.Xpthread_mutex_unlock(tls, p)
}

func _sqlite3CantopenError(tls *libc.TLS, lineno int32) (r int32) {
	return _sqlite3ReportError(tls, int32(SQLITE_CANTOPEN), lineno, __ccgo_ts+26489)
}

func _sqlite3CorruptError(tls *libc.TLS, lineno int32) (r int32) {
	return _sqlite3ReportError(tls, int32(SQLITE_CORRUPT), lineno, __ccgo_ts+26462)
}

func _sqlite3DbpageRegister(tls *libc.TLS, db uintptr) (r int32) {
	return Xsqlite3_create_module(tls, db, __ccgo_ts+35401, uintptr(unsafe.Pointer(&_dbpage_module)), uintptr(0))
}

func _sqlite3DbstatRegister(tls *libc.TLS, db uintptr) (r int32) {
	return Xsqlite3_create_module(tls, db, __ccgo_ts+35216, uintptr(unsafe.Pointer(&_dbstat_module)), uintptr(0))
}

func _sqlite3MemoryBarrier(tls *libc.TLS) {
}

func _sqlite3MisuseError(tls *libc.TLS, lineno int32) (r int32) {
	return _sqlite3ReportError(tls, int32(SQLITE_MISUSE), lineno, __ccgo_ts+26482)
}

func _sqlite3TwoPartName(tls *libc.TLS, pParse uintptr, pName1 uintptr, pName2 uintptr, pUnqual unsafe.Pointer) (r int32) {
	var db uintptr
	var iDb int32
	db = (*TParse)(unsafe.Pointer(pParse)).Fdb
	if (*TToken)(unsafe.Pointer(pName2)).Fn > 0 {
		bp := tls.Alloc(16)
		defer tls.Free(16)
		if (*Tsqlite3)(unsafe.Pointer(db)).Finit1.Fbusy != 0 {
			_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+13841, 0)
			return -int32(1)
		}
		*(*uintptr)(pUnqual) = pName2
		iDb = _sqlite3FindDb(tls, db, unsafe.Pointer(pName1))
		if iDb < 0 {
			_sqlite3ErrorMsg(tls, unsafe.Pointer(pParse), __ccgo_ts+13858, libc.VaList(bp+8, pName1))
			return -int32(1)
		}
	} else {
		iDb = int32((*Tsqlite3)(unsafe.Pointer(db)).Finit1.FiDb)
		*(*uintptr)(pUnqual) = pName1
	}
	return iDb
}

func _unixShmBarrier(tls *libc.TLS, fd uintptr) {
	_ = fd
	_sqlite3MemoryBarrier(tls)
	_unixEnterMutex(tls)
	_unixLeaveMutex(tls)
}

type Tdev_t = uint64

func _unixGetpagesize(tls *libc.TLS) (r int32) {
	return int32(libc.Xsysconf(tls, int32(_SC_PAGESIZE)))
}

func _sqlite3ValueApplyAffinity(tls *libc.TLS, pVal uintptr, affinity Tu8, enc Tu8) {
	_applyAffinity(tls, pVal, int8(affinity), enc)
}

func Xsqlite3_test_control(tls *libc.TLS, op int32, va uintptr) (r int32) {
	var aProg, db, db1, db2, db3, db4, db5, db6, db7, pCtx, pI1, pI2, pN, pR, pU64, pn, ptr, xBenignBegin, xBenignEnd, z uintptr
	var ap Tva_list
	var b, iDb, opTrace, rc, sz, x, x1, x2, y, v1 int32
	var newVal uint32
	var rIn float64
	var rLogEst TLogEst
	var v2 bool
	rc = 0
	ap = va
	switch op {
	case int32(SQLITE_TESTCTRL_PRNG_SAVE):
		_sqlite3PrngSaveState(tls)
		break
		fallthrough
	case int32(SQLITE_TESTCTRL_PRNG_RESTORE):
		_sqlite3PrngRestoreState(tls)
		break
		fallthrough
	case int32(SQLITE_TESTCTRL_PRNG_SEED):
		x = libc.VaInt32(&ap)
		db = libc.VaUintptr(&ap)
		if v2 = db != 0; v2 {
			v1 = (*TSchema)(unsafe.Pointer((*(*TDb)(unsafe.Pointer((*Tsqlite3)(unsafe.Pointer(db)).FaDb))).FpSchema)).Fschema_cookie
			y = v1
		}
		if v2 && v1 != 0 {
			x = y
		}
		_sqlite3Config.FiPrngSeed = uint32(x)
		Xsqlite3_randomness(tls, 0, uintptr(0))
		break
		fallthrough
	case int32(SQLITE_TESTCTRL_FK_NO_ACTION):
		db1 = libc.VaUintptr(&ap)
		b = libc.VaInt32(&ap)
		if b != 0 {
			*(*Tu64)(unsafe.Pointer(db1 + 48)) |= uint64(34359738368)
		} else {
			*(*Tu64)(unsafe.Pointer(db1 + 48)) &= uint64(18446744039349813247)
		}
		break
		fallthrough
	case int32(SQLITE_TESTCTRL_BITVEC_TEST):
		sz = libc.VaInt32(&ap)
		aProg = libc.VaUintptr(&ap)
		rc = _sqlite3BitvecBuiltinTest(tls, sz, aProg)
		break
		fallthrough
	case int32(SQLITE_TESTCTRL_FAULT_INSTALL):
		_sqlite3Config.FxTestCallback = libc.VaUintptr(&ap)
		rc = _sqlite3FaultSim(tls, 0)
		break
		fallthrough
	case int32(SQLITE_TESTCTRL_BENIGN_MALLOC_HOOKS):
		xBenignBegin = libc.VaUintptr(&ap)
		xBenignEnd = libc.VaUintptr(&ap)
		_sqlite3BenignMallocHooks(tls, xBenignBegin, xBenignEnd)
		break
		fallthrough
	case int32(SQLITE_TESTCTRL_PENDING_BYTE):
		rc = _sqlite3PendingByte
		newVal = libc.VaUint32(&ap)
		if newVal != 0 {
			_sqlite3PendingByte = int32(newVal)
		}
		break
		fallthrough
	case int32(SQLITE_TESTCTRL_ASSERT):
		x1 = 0
		rc = x1
		break
		fallthrough
	case int32(SQLITE_TESTCTRL_ALWAYS):
		x2 = libc.VaInt32(&ap)
		if x2 != 0 {
			v1 = x2
		} else {
			v1 = 0
		}
		rc = v1
		break
		fallthrough
	case int32(SQLITE_TESTCTRL_BYTEORDER):
		rc = int32(123410)
		break
		fallthrough
	case int32(SQLITE_TESTCTRL_OPTIMIZATIONS):
		db2 = libc.VaUintptr(&ap)
		(*Tsqlite3)(unsafe.Pointer(db2)).FdbOptFlags = libc.VaUint32(&ap)
		break
		fallthrough
	case int32(SQLITE_TESTCTRL_GETOPT):
		db3 = libc.VaUintptr(&ap)
		pN = libc.VaUintptr(&ap)
		*(*int32)(unsafe.Pointer(pN)) = int32((*Tsqlite3)(unsafe.Pointer(db3)).FdbOptFlags)
		break
		fallthrough
	case int32(SQLITE_TESTCTRL_LOCALTIME_FAULT):
		_sqlite3Config.FbLocaltimeFault = libc.VaInt32(&ap)
		if _sqlite3Config.FbLocaltimeFault == 2 {
			_sqlite3Config.FxAltLocaltime = libc.VaUintptr(&ap)
		} else {
			_sqlite3Config.FxAltLocaltime = uintptr(0)
		}
		break
		fallthrough
	case int32(SQLITE_TESTCTRL_INTERNAL_FUNCTIONS):
		db4 = libc.VaUintptr(&ap)
		*(*Tu32)(unsafe.Pointer(db4 + 44)) ^= uint32(DBFLAG_InternalFunc)
		break
		fallthrough
	case int32(SQLITE_TESTCTRL_NEVER_CORRUPT):
		_sqlite3Config.FneverCorrupt = libc.VaInt32(&ap)
		break
		fallthrough
	case int32(SQLITE_TESTCTRL_EXTRA_SCHEMA_CHECKS):
		_sqlite3Config.FbExtraSchemaChecks = uint8(libc.VaInt32(&ap))
		break
		fallthrough
	case int32(SQLITE_TESTCTRL_ONCE_RESET_THRESHOLD):
		_sqlite3Config.FiOnceResetThreshold = libc.VaInt32(&ap)
		break
		fallthrough
	case int32(SQLITE_TESTCTRL_VDBE_COVERAGE):
		break
		fallthrough
	case int32(SQLITE_TESTCTRL_SORTER_MMAP):
		db5 = libc.VaUintptr(&ap)
		(*Tsqlite3)(unsafe.Pointer(db5)).FnMaxSorterMmap = libc.VaInt32(&ap)
		break
		fallthrough
	case int32(SQLITE_TESTCTRL_ISINIT):
		if libc.AtomicLoadPInt32(uintptr(unsafe.Pointer(&_sqlite3Config))+340) == 0 {
			rc = int32(SQLITE_ERROR)
		}
		break
		fallthrough
	case int32(SQLITE_TESTCTRL_IMPOSTER):
		db6 = libc.VaUintptr(&ap)
		Xsqlite3_mutex_enter(tls, (*Tsqlite3)(unsafe.Pointer(db6)).Fmutex)
		iDb = _sqlite3FindDbName(tls, db6, libc.VaUintptr(&ap))
		if iDb >= 0 {
			(*Tsqlite3)(unsafe.Pointer(db6)).Finit1.FiDb = uint8(iDb)
			(*Tsqlite3)(unsafe.Pointer(db6)).Finit1.Fbusy = uint8(libc.AssignBitFieldPtr8Uint32(db6+200+8, uint32(libc.VaInt32(&ap)), 2, 1, 0x6))
			(*Tsqlite3)(unsafe.Pointer(db6)).Finit1.FnewTnum = uint32(libc.VaInt32(&ap))
			if int32((*Tsqlite3)(unsafe.Pointer(db6)).Finit1.Fbusy) == 0 && (*Tsqlite3)(unsafe.Pointer(db6)).Finit1.FnewTnum > 0 {
				_sqlite3ResetAllSchemasOfConnection(tls, db6)
			}
		}
		Xsqlite3_mutex_leave(tls, (*Tsqlite3)(unsafe.Pointer(db6)).Fmutex)
		break
		fallthrough
	case int32(SQLITE_TESTCTRL_RESULT_INTREAL):
		pCtx = libc.VaUintptr(&ap)
		_sqlite3ResultIntReal(tls, pCtx)
		break
		fallthrough
	case int32(SQLITE_TESTCTRL_SEEK_COUNT):
		db7 = libc.VaUintptr(&ap)
		pn = libc.VaUintptr(&ap)
		*(*Tu64)(unsafe.Pointer(pn)) = uint64(0)
		_ = db7
		break
		fallthrough
	case int32(SQLITE_TESTCTRL_TRACEFLAGS):
		opTrace = libc.VaInt32(&ap)
		ptr = libc.VaUintptr(&ap)
		switch opTrace {
		case 0:
			*(*Tu32)(unsafe.Pointer(ptr)) = _sqlite3TreeTrace
		case int32(1):
			_sqlite3TreeTrace = *(*Tu32)(unsafe.Pointer(ptr))
		case int32(2):
			*(*Tu32)(unsafe.Pointer(ptr)) = _sqlite3WhereTrace
		case int32(3):
			_sqlite3WhereTrace = *(*Tu32)(unsafe.Pointer(ptr))
			break
		}
		break
		fallthrough
	case int32(SQLITE_TESTCTRL_LOGEST):
		rIn = libc.VaFloat64(&ap)
		rLogEst = _sqlite3LogEstFromDouble(tls, rIn)
		pI1 = libc.VaUintptr(&ap)
		pU64 = libc.VaUintptr(&ap)
		pI2 = libc.VaUintptr(&ap)
		*(*int32)(unsafe.Pointer(pI1)) = int32(rLogEst)
		*(*Tu64)(unsafe.Pointer(pU64)) = _sqlite3LogEstToInt(tls, rLogEst)
		*(*int32)(unsafe.Pointer(pI2)) = int32(_sqlite3LogEst(tls, *(*Tu64)(unsafe.Pointer(pU64))))
		break
		fallthrough
	case int32(SQLITE_TESTCTRL_ATOF):
		z = libc.VaUintptr(&ap)
		pR = libc.VaUintptr(&ap)
		rc = _sqlite3AtoF(tls, z, unsafe.Pointer(pR))
		break
		fallthrough
	case int32(SQLITE_TESTCTRL_JSON_SELFCHECK):
		break
	}
	return rc
}

func _sqlite3GenerateIndexKey(tls *libc.TLS, pParse uintptr, pIdx uintptr, iDataCur int32, regOut int32, prefixOnly int32, piPartIdxLabel unsafe.Pointer, pPrior uintptr, regPrior int32) (r int32) {
	var j, nCol, regBase, v1 int32
	var v uintptr
	v = (*TParse)(unsafe.Pointer(pParse)).FpVdbe
	if piPartIdxLabel != nil {
		if (*TIndex)(unsafe.Pointer(pIdx)).FpPartIdxWhere != 0 {
			*(*int32)(piPartIdxLabel) = _sqlite3VdbeMakeLabel(tls, unsafe.Pointer(pParse))
			(*TParse)(unsafe.Pointer(pParse)).FiSelfTab = iDataCur + 1
			_sqlite3ExprIfFalseDup(tls, pParse, (*TIndex)(unsafe.Pointer(pIdx)).FpPartIdxWhere, *(*int32)(piPartIdxLabel), int32(SQLITE_JUMPIFNULL))
			(*TParse)(unsafe.Pointer(pParse)).FiSelfTab = 0
			pPrior = uintptr(0)
		} else {
			*(*int32)(piPartIdxLabel) = 0
		}
	}
	if prefixOnly != 0 && int32(uint32(*(*uint16)(unsafe.Pointer(pIdx + 100))&0x8>>3)) != 0 {
		v1 = int32((*TIndex)(unsafe.Pointer(pIdx)).FnKeyCol)
	} else {
		v1 = int32((*TIndex)(unsafe.Pointer(pIdx)).FnColumn)
	}
	nCol = v1
	regBase = _sqlite3GetTempRange(tls, pParse, nCol)
	if pPrior != 0 && (regBase != regPrior || (*TIndex)(unsafe.Pointer(pPrior)).FpPartIdxWhere != 0) {
		pPrior = uintptr(0)
	}
	j = 0
	for {
		if !(j < nCol) {
			break
		}
		if pPrior != 0 && int32(*(*Ti16)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pPrior)).FaiColumn + uintptr(j)*2))) == int32(*(*Ti16)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FaiColumn + uintptr(j)*2))) && int32(*(*Ti16)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pPrior)).FaiColumn + uintptr(j)*2))) != -int32(2) {
			goto _2
		}
		_sqlite3ExprCodeLoadIndexColumn(tls, pParse, pIdx, iDataCur, j, regBase+j)
		if int32(*(*Ti16)(unsafe.Pointer((*TIndex)(unsafe.Pointer(pIdx)).FaiColumn + uintptr(j)*2))) >= 0 {
			_sqlite3VdbeDeletePriorOpcode(tls, v, uint8(OP_RealAffinity))
		}
		goto _2
	_2:
		;
		j = j + 1
	}
	if regOut != 0 {
		_sqlite3VdbeAddOp3(tls, v, int32(OP_MakeRecord), regBase, nCol, regOut)
	}
	_sqlite3ReleaseTempRange(tls, pParse, regBase, nCol)
	return regBase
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

func _sqlite3VdbeHalt(tls *libc.TLS, p uintptr) (r int32) {
	var db uintptr
	var eStatementOp, isSpecialError, mrc, rc, v1 int32
	db = (*TVdbe)(unsafe.Pointer(p)).Fdb
	if (*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed != 0 {
		(*TVdbe)(unsafe.Pointer(p)).Frc = int32(SQLITE_NOMEM)
	}
	_closeAllCursors(tls, p)
	if int32(Tbft(*(*uint16)(unsafe.Pointer(p + 200))&0x80>>7)) != 0 {
		eStatementOp = 0
		_sqlite3VdbeEnter(tls, p)
		if (*TVdbe)(unsafe.Pointer(p)).Frc != 0 {
			mrc = (*TVdbe)(unsafe.Pointer(p)).Frc & 255
			isSpecialError = libc.BoolInt32(mrc == 7 || mrc == 10 || mrc == 9 || mrc == 13)
		} else {
			v1 = int32(0)
			isSpecialError = v1
			mrc = v1
		}
		if isSpecialError != 0 {
			if !(int32(Tbft(*(*uint16)(unsafe.Pointer(p + 200))&0x40>>6)) != 0) || mrc != 9 {
				if (mrc == 7 || mrc == 13) && int32(Tbft(*(*uint16)(unsafe.Pointer(p + 200))&0x20>>5)) != 0 {
					eStatementOp = int32(SAVEPOINT_ROLLBACK)
				} else {
					_sqlite3RollbackAll(tls, db, int32(516))
					_sqlite3CloseSavepoints(tls, db)
					(*Tsqlite3)(unsafe.Pointer(db)).FautoCommit = uint8(1)
					(*TVdbe)(unsafe.Pointer(p)).FnChange = 0
				}
			}
		}
		if (*TVdbe)(unsafe.Pointer(p)).Frc == SQLITE_OK || int32((*TVdbe)(unsafe.Pointer(p)).FerrorAction) == 3 && !(isSpecialError != 0) {
			_sqlite3VdbeCheckFkImmediate(tls, p)
		}
		if !((*Tsqlite3)(unsafe.Pointer(db)).FnVTrans > 0 && (*Tsqlite3)(unsafe.Pointer(db)).FaVTrans == 0) && (*Tsqlite3)(unsafe.Pointer(db)).FautoCommit != 0 && (*Tsqlite3)(unsafe.Pointer(db)).FnVdbeWrite == libc.BoolInt32(int32(Tbft(*(*uint16)(unsafe.Pointer(p + 200))&0x40>>6)) == 0) {
			if (*TVdbe)(unsafe.Pointer(p)).Frc == SQLITE_OK || int32((*TVdbe)(unsafe.Pointer(p)).FerrorAction) == 3 && !(isSpecialError != 0) {
				rc = _sqlite3VdbeCheckFkDeferred(tls, p)
				if rc != SQLITE_OK {
					if int32(Tbft(*(*uint16)(unsafe.Pointer(p + 200))&0x40>>6)) != 0 {
						_sqlite3VdbeLeave(tls, p)
						return int32(SQLITE_ERROR)
					}
					rc = int32(787)
				} else {
					if (*Tsqlite3)(unsafe.Pointer(db)).Fflags&uint64(8589934592) != 0 {
						rc = int32(SQLITE_CORRUPT)
						*(*Tu64)(unsafe.Pointer(db + 48)) &= uint64(18446744065119617023)
					} else {
						rc = _vdbeCommit(tls, db, p)
					}
				}
				if rc == 5 && int32(Tbft(*(*uint16)(unsafe.Pointer(p + 200))&0x40>>6)) != 0 {
					_sqlite3VdbeLeave(tls, p)
					return int32(SQLITE_BUSY)
				} else {
					if rc != SQLITE_OK {
						_sqlite3SystemError(tls, db, rc)
						(*TVdbe)(unsafe.Pointer(p)).Frc = rc
						_sqlite3RollbackAll(tls, db, SQLITE_OK)
						(*TVdbe)(unsafe.Pointer(p)).FnChange = 0
					} else {
						(*Tsqlite3)(unsafe.Pointer(db)).FnDeferredCons = 0
						(*Tsqlite3)(unsafe.Pointer(db)).FnDeferredImmCons = 0
						*(*Tu64)(unsafe.Pointer(db + 48)) &= uint64(18446744073709027327)
						_sqlite3CommitInternalChanges(tls, db)
					}
				}
			} else {
				if (*TVdbe)(unsafe.Pointer(p)).Frc == 17 && (*Tsqlite3)(unsafe.Pointer(db)).FnVdbeActive > 1 {
					(*TVdbe)(unsafe.Pointer(p)).FnChange = 0
				} else {
					_sqlite3RollbackAll(tls, db, SQLITE_OK)
					(*TVdbe)(unsafe.Pointer(p)).FnChange = 0
				}
			}
			(*Tsqlite3)(unsafe.Pointer(db)).FnStatement = 0
		} else {
			if eStatementOp == 0 {
				if (*TVdbe)(unsafe.Pointer(p)).Frc == SQLITE_OK || int32((*TVdbe)(unsafe.Pointer(p)).FerrorAction) == 3 {
					eStatementOp = int32(SAVEPOINT_RELEASE)
				} else {
					if int32((*TVdbe)(unsafe.Pointer(p)).FerrorAction) == 2 {
						eStatementOp = int32(SAVEPOINT_ROLLBACK)
					} else {
						_sqlite3RollbackAll(tls, db, int32(516))
						_sqlite3CloseSavepoints(tls, db)
						(*Tsqlite3)(unsafe.Pointer(db)).FautoCommit = uint8(1)
						(*TVdbe)(unsafe.Pointer(p)).FnChange = 0
					}
				}
			}
		}
		if eStatementOp != 0 {
			rc = _sqlite3VdbeCloseStatement(tls, p, eStatementOp)
			if rc != 0 {
				if (*TVdbe)(unsafe.Pointer(p)).Frc == SQLITE_OK || (*TVdbe)(unsafe.Pointer(p)).Frc&255 == 19 {
					(*TVdbe)(unsafe.Pointer(p)).Frc = rc
					_sqlite3DbFree__ccgo_gp(tls, unsafe.Pointer(db), (*TVdbe)(unsafe.Pointer(p)).FzErrMsg)
					(*TVdbe)(unsafe.Pointer(p)).FzErrMsg = uintptr(0)
				}
				_sqlite3RollbackAll(tls, db, int32(516))
				_sqlite3CloseSavepoints(tls, db)
				(*Tsqlite3)(unsafe.Pointer(db)).FautoCommit = uint8(1)
				(*TVdbe)(unsafe.Pointer(p)).FnChange = 0
			}
		}
		if int32(Tbft(*(*uint16)(unsafe.Pointer(p + 200))&0x10>>4)) != 0 {
			if eStatementOp != 2 {
				_sqlite3VdbeSetChanges(tls, db, (*TVdbe)(unsafe.Pointer(p)).FnChange)
			} else {
				_sqlite3VdbeSetChanges(tls, db, 0)
			}
			(*TVdbe)(unsafe.Pointer(p)).FnChange = 0
		}
		_sqlite3VdbeLeave(tls, p)
	}
	(*Tsqlite3)(unsafe.Pointer(db)).FnVdbeActive = (*Tsqlite3)(unsafe.Pointer(db)).FnVdbeActive - 1
	if !(int32(Tbft(*(*uint16)(unsafe.Pointer(p + 200))&0x40>>6)) != 0) {
		(*Tsqlite3)(unsafe.Pointer(db)).FnVdbeWrite = (*Tsqlite3)(unsafe.Pointer(db)).FnVdbeWrite - 1
	}
	if int32(Tbft(*(*uint16)(unsafe.Pointer(p + 200))&0x80>>7)) != 0 {
		(*Tsqlite3)(unsafe.Pointer(db)).FnVdbeRead = (*Tsqlite3)(unsafe.Pointer(db)).FnVdbeRead - 1
	}
	(*TVdbe)(unsafe.Pointer(p)).FeVdbeState = uint8(VDBE_HALT_STATE)
	if (*Tsqlite3)(unsafe.Pointer(db)).FmallocFailed != 0 {
		(*TVdbe)(unsafe.Pointer(p)).Frc = int32(SQLITE_NOMEM)
	}
	if (*Tsqlite3)(unsafe.Pointer(db)).FautoCommit != 0 {
		_sqlite3ConnectionUnlocked(tls, db)
	}
	if (*TVdbe)(unsafe.Pointer(p)).Frc == 5 {
		v1 = int32(SQLITE_BUSY)
	} else {
		v1 = SQLITE_OK
	}
	return v1
}

func _modifyPagePointer(tls *libc.TLS, pPage uintptr, iFrom TPgno, iTo TPgno, eType Tu8) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var i, nCell, rc, v1 int32
	var pCell uintptr
	var _ TCellInfo
	if int32(eType) == 4 {
		if _sqlite3Get4byte(tls, unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FaData)) != iFrom {
			return _sqlite3CorruptError(tls, int32(77062))
		}
		_sqlite3Put4byte(tls, unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FaData), iTo)
	} else {
		if (*TMemPage)(unsafe.Pointer(pPage)).FisInit != 0 {
			v1 = SQLITE_OK
		} else {
			v1 = _btreeInitPage(tls, pPage)
		}
		rc = v1
		if rc != 0 {
			return rc
		}
		nCell = int32((*TMemPage)(unsafe.Pointer(pPage)).FnCell)
		i = 0
		for {
			if !(i < nCell) {
				break
			}
			pCell = (*TMemPage)(unsafe.Pointer(pPage)).FaData + uintptr(int32((*TMemPage)(unsafe.Pointer(pPage)).FmaskPage)&(int32(*(*Tu8)(unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FaCellIdx + uintptr(int32(2)*i))))<<int32(8)|int32(*(*Tu8)(unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FaCellIdx + uintptr(int32(2)*i) + 1)))))
			if int32(eType) == 3 {
				(*(*func(*libc.TLS, uintptr, uintptr, uintptr))(unsafe.Pointer(&struct{ uintptr }{(*TMemPage)(unsafe.Pointer(pPage)).FxParseCell})))(tls, pPage, pCell, bp)
				if uint32((*(*TCellInfo)(unsafe.Pointer(bp))).FnLocal) < (*(*TCellInfo)(unsafe.Pointer(bp))).FnPayload {
					if pCell+uintptr((*(*TCellInfo)(unsafe.Pointer(bp))).FnSize) > (*TMemPage)(unsafe.Pointer(pPage)).FaData+uintptr((*TBtShared)(unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FpBt)).FusableSize) {
						return _sqlite3CorruptError(tls, int32(77081))
					}
					if iFrom == _sqlite3Get4byte(tls, unsafe.Pointer(pCell+uintptr((*(*TCellInfo)(unsafe.Pointer(bp))).FnSize)-uintptr(4))) {
						_sqlite3Put4byte(tls, unsafe.Pointer(pCell+uintptr((*(*TCellInfo)(unsafe.Pointer(bp))).FnSize)-uintptr(4)), iTo)
						break
					}
				}
			} else {
				if pCell+4 > (*TMemPage)(unsafe.Pointer(pPage)).FaData+uintptr((*TBtShared)(unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FpBt)).FusableSize) {
					return _sqlite3CorruptError(tls, int32(77090))
				}
				if _sqlite3Get4byte(tls, unsafe.Pointer(pCell)) == iFrom {
					_sqlite3Put4byte(tls, unsafe.Pointer(pCell), iTo)
					break
				}
			}
			goto _2
		_2:
			;
			i = i + 1
		}
		if i == nCell {
			if int32(eType) != 5 || _sqlite3Get4byte(tls, unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FaData+uintptr(int32((*TMemPage)(unsafe.Pointer(pPage)).FhdrOffset)+8))) != iFrom {
				return _sqlite3CorruptError(tls, int32(77102))
			}
			_sqlite3Put4byte(tls, unsafe.Pointer((*TMemPage)(unsafe.Pointer(pPage)).FaData+uintptr(int32((*TMemPage)(unsafe.Pointer(pPage)).FhdrOffset)+8)), iTo)
		}
	}
	return SQLITE_OK
}

type Ttimespec = struct {
	Ftv_sec  Ttime_t
	Ftv_nsec int64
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
	libc.Xmemset(tls, aaSorted, 0, uint64(nByte))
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
			libc.Xmemcpy(tls, bp, aCell+uintptr(*(*int32)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(aaSorted + uintptr(ii)*8)))))*48, uint64(48))
			libc.Xmemcpy(tls, bp+48, aCell+uintptr(*(*int32)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(aaSorted + uintptr(ii)*8)) + uintptr(nCell-1)*4)))*48, uint64(48))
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
	libc.Xmemcpy(tls, pBboxLeft, aCell+uintptr(*(*int32)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(aaSorted + uintptr(iBestDim)*8)))))*48, uint64(48))
	libc.Xmemcpy(tls, pBboxRight, aCell+uintptr(*(*int32)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(aaSorted + uintptr(iBestDim)*8)) + uintptr(iBestSplit)*4)))*48, uint64(48))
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
			libc.Xmemcpy(tls, aiValues, p+16, uint64(496))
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

func Init5979() {
	p := unsafe.Pointer(&_aVfs)
	*(*uintptr)(unsafe.Add(p, 32)) = uintptr(unsafe.Pointer(&_posixIoFinder))
	*(*uintptr)(unsafe.Add(p, 40)) = __ccgo_fp(_unixOpen)
	*(*uintptr)(unsafe.Add(p, 48)) = __ccgo_fp(_unixDelete)
	*(*uintptr)(unsafe.Add(p, 56)) = __ccgo_fp(_unixAccess)
	*(*uintptr)(unsafe.Add(p, 64)) = __ccgo_fp(_unixFullPathname)
	*(*uintptr)(unsafe.Add(p, 72)) = __ccgo_fp(_unixDlOpen)
	*(*uintptr)(unsafe.Add(p, 80)) = __ccgo_fp(_unixDlError)
	*(*uintptr)(unsafe.Add(p, 88)) = __ccgo_fp(_unixDlSym)
	*(*uintptr)(unsafe.Add(p, 96)) = __ccgo_fp(_unixDlClose)
	*(*uintptr)(unsafe.Add(p, 104)) = __ccgo_fp(_unixRandomness)
	*(*uintptr)(unsafe.Add(p, 112)) = __ccgo_fp(_unixSleep)
	*(*uintptr)(unsafe.Add(p, 120)) = __ccgo_fp(_unixCurrentTime)
	*(*uintptr)(unsafe.Add(p, 128)) = __ccgo_fp(_unixGetLastError)
	*(*uintptr)(unsafe.Add(p, 136)) = __ccgo_fp(_unixCurrentTimeInt64)
	*(*uintptr)(unsafe.Add(p, 144)) = __ccgo_fp(_unixSetSystemCall)
	*(*uintptr)(unsafe.Add(p, 152)) = __ccgo_fp(_unixGetSystemCall)
	*(*uintptr)(unsafe.Add(p, 160)) = __ccgo_fp(_unixNextSystemCall)
	*(*uintptr)(unsafe.Add(p, 200)) = uintptr(unsafe.Pointer(&_nolockIoFinder))
	*(*uintptr)(unsafe.Add(p, 208)) = __ccgo_fp(_unixOpen)
	*(*uintptr)(unsafe.Add(p, 216)) = __ccgo_fp(_unixDelete)
	*(*uintptr)(unsafe.Add(p, 224)) = __ccgo_fp(_unixAccess)
	*(*uintptr)(unsafe.Add(p, 232)) = __ccgo_fp(_unixFullPathname)
	*(*uintptr)(unsafe.Add(p, 240)) = __ccgo_fp(_unixDlOpen)
	*(*uintptr)(unsafe.Add(p, 248)) = __ccgo_fp(_unixDlError)
	*(*uintptr)(unsafe.Add(p, 256)) = __ccgo_fp(_unixDlSym)
	*(*uintptr)(unsafe.Add(p, 264)) = __ccgo_fp(_unixDlClose)
	*(*uintptr)(unsafe.Add(p, 272)) = __ccgo_fp(_unixRandomness)
	*(*uintptr)(unsafe.Add(p, 280)) = __ccgo_fp(_unixSleep)
	*(*uintptr)(unsafe.Add(p, 288)) = __ccgo_fp(_unixCurrentTime)
	*(*uintptr)(unsafe.Add(p, 296)) = __ccgo_fp(_unixGetLastError)
	*(*uintptr)(unsafe.Add(p, 304)) = __ccgo_fp(_unixCurrentTimeInt64)
	*(*uintptr)(unsafe.Add(p, 312)) = __ccgo_fp(_unixSetSystemCall)
	*(*uintptr)(unsafe.Add(p, 320)) = __ccgo_fp(_unixGetSystemCall)
	*(*uintptr)(unsafe.Add(p, 328)) = __ccgo_fp(_unixNextSystemCall)
	*(*uintptr)(unsafe.Add(p, 368)) = uintptr(unsafe.Pointer(&_dotlockIoFinder))
	*(*uintptr)(unsafe.Add(p, 376)) = __ccgo_fp(_unixOpen)
	*(*uintptr)(unsafe.Add(p, 384)) = __ccgo_fp(_unixDelete)
	*(*uintptr)(unsafe.Add(p, 392)) = __ccgo_fp(_unixAccess)
	*(*uintptr)(unsafe.Add(p, 400)) = __ccgo_fp(_unixFullPathname)
	*(*uintptr)(unsafe.Add(p, 408)) = __ccgo_fp(_unixDlOpen)
	*(*uintptr)(unsafe.Add(p, 416)) = __ccgo_fp(_unixDlError)
	*(*uintptr)(unsafe.Add(p, 424)) = __ccgo_fp(_unixDlSym)
	*(*uintptr)(unsafe.Add(p, 432)) = __ccgo_fp(_unixDlClose)
	*(*uintptr)(unsafe.Add(p, 440)) = __ccgo_fp(_unixRandomness)
	*(*uintptr)(unsafe.Add(p, 448)) = __ccgo_fp(_unixSleep)
	*(*uintptr)(unsafe.Add(p, 456)) = __ccgo_fp(_unixCurrentTime)
	*(*uintptr)(unsafe.Add(p, 464)) = __ccgo_fp(_unixGetLastError)
	*(*uintptr)(unsafe.Add(p, 472)) = __ccgo_fp(_unixCurrentTimeInt64)
	*(*uintptr)(unsafe.Add(p, 480)) = __ccgo_fp(_unixSetSystemCall)
	*(*uintptr)(unsafe.Add(p, 488)) = __ccgo_fp(_unixGetSystemCall)
	*(*uintptr)(unsafe.Add(p, 496)) = __ccgo_fp(_unixNextSystemCall)
	*(*uintptr)(unsafe.Add(p, 536)) = uintptr(unsafe.Pointer(&_posixIoFinder))
	*(*uintptr)(unsafe.Add(p, 544)) = __ccgo_fp(_unixOpen)
	*(*uintptr)(unsafe.Add(p, 552)) = __ccgo_fp(_unixDelete)
	*(*uintptr)(unsafe.Add(p, 560)) = __ccgo_fp(_unixAccess)
	*(*uintptr)(unsafe.Add(p, 568)) = __ccgo_fp(_unixFullPathname)
	*(*uintptr)(unsafe.Add(p, 576)) = __ccgo_fp(_unixDlOpen)
	*(*uintptr)(unsafe.Add(p, 584)) = __ccgo_fp(_unixDlError)
	*(*uintptr)(unsafe.Add(p, 592)) = __ccgo_fp(_unixDlSym)
	*(*uintptr)(unsafe.Add(p, 600)) = __ccgo_fp(_unixDlClose)
	*(*uintptr)(unsafe.Add(p, 608)) = __ccgo_fp(_unixRandomness)
	*(*uintptr)(unsafe.Add(p, 616)) = __ccgo_fp(_unixSleep)
	*(*uintptr)(unsafe.Add(p, 624)) = __ccgo_fp(_unixCurrentTime)
	*(*uintptr)(unsafe.Add(p, 632)) = __ccgo_fp(_unixGetLastError)
	*(*uintptr)(unsafe.Add(p, 640)) = __ccgo_fp(_unixCurrentTimeInt64)
	*(*uintptr)(unsafe.Add(p, 648)) = __ccgo_fp(_unixSetSystemCall)
	*(*uintptr)(unsafe.Add(p, 656)) = __ccgo_fp(_unixGetSystemCall)
	*(*uintptr)(unsafe.Add(p, 664)) = __ccgo_fp(_unixNextSystemCall)
}

func _fts5IterSetOutputs_Col100(tls *libc.TLS, pIter uintptr, pSeg uintptr) {
	var a, aOut, aiCol, aiColEnd, pEnd, v1 uintptr
	var iPrev, iPrevOut int32
	if (*TFts5SegIter)(unsafe.Pointer(pSeg)).FiLeafOffset+int64((*TFts5SegIter)(unsafe.Pointer(pSeg)).FnPos) > int64((*TFts5Data)(unsafe.Pointer((*TFts5SegIter)(unsafe.Pointer(pSeg)).FpLeaf)).FszLeaf) || (*TFts5SegIter)(unsafe.Pointer(pSeg)).FnPos > (*TFts5Config)(unsafe.Pointer((*TFts5Index)(unsafe.Pointer((*TFts5Iter)(unsafe.Pointer(pIter)).FpIndex)).FpConfig)).FnCol {
		_fts5IterSetOutputs_Col(tls, pIter, pSeg)
	} else {
		a = (*TFts5Data)(unsafe.Pointer((*TFts5SegIter)(unsafe.Pointer(pSeg)).FpLeaf)).Fp + uintptr((*TFts5SegIter)(unsafe.Pointer(pSeg)).FiLeafOffset)
		pEnd = a + uintptr((*TFts5SegIter)(unsafe.Pointer(pSeg)).FnPos)
		iPrev = 0
		aiCol = (*TFts5Iter)(unsafe.Pointer(pIter)).FpColset + 4
		aiColEnd = aiCol + uintptr((*TFts5Colset)(unsafe.Pointer((*TFts5Iter)(unsafe.Pointer(pIter)).FpColset)).FnCol)*4
		aOut = (*TFts5Iter)(unsafe.Pointer(pIter)).Fposlist.Fp
		iPrevOut = 0
		(*TFts5Iter)(unsafe.Pointer(pIter)).Fbase.FiRowid = (*TFts5SegIter)(unsafe.Pointer(pSeg)).FiRowid
		for a < pEnd {
			v1 = a
			a = a + 1
			iPrev = iPrev + (int32(*(*Tu8)(unsafe.Pointer(v1))) - 2)
			for *(*int32)(unsafe.Pointer(aiCol)) < iPrev {
				aiCol += 4
				if aiCol == aiColEnd {
					goto setoutputs_col_out
				}
			}
			if *(*int32)(unsafe.Pointer(aiCol)) == iPrev {
				v1 = aOut
				aOut = aOut + 1
				*(*Tu8)(unsafe.Pointer(v1)) = uint8(iPrev - iPrevOut + int32(2))
				iPrevOut = iPrev
			}
		}
		goto setoutputs_col_out
	setoutputs_col_out:
		;
		(*TFts5Iter)(unsafe.Pointer(pIter)).Fbase.FpData = (*TFts5Iter)(unsafe.Pointer(pIter)).Fposlist.Fp
		(*TFts5Iter)(unsafe.Pointer(pIter)).Fbase.FnData = int32(int64(aOut) - int64((*TFts5Iter)(unsafe.Pointer(pIter)).Fposlist.Fp))
	}
}

func _fts5SegIterReverse(tls *libc.TLS, p uintptr, pIter uintptr) {
	var bTermless, iEnd, iOff, iPoslist, iRowid, iSegid, pgno, pgnoLast, v1 int32
	var iAbs Ti64
	var pDlidx, pLast, pLeaf, pNew, pSeg, tmp uintptr
	pDlidx = (*TFts5SegIter)(unsafe.Pointer(pIter)).FpDlidx
	pLast = uintptr(0)
	pgnoLast = 0
	if pDlidx != 0 && (*TFts5Config)(unsafe.Pointer((*TFts5Index)(unsafe.Pointer(p)).FpConfig)).FiVersion == 4 {
		iSegid = (*TFts5StructureSegment)(unsafe.Pointer((*TFts5SegIter)(unsafe.Pointer(pIter)).FpSeg)).FiSegid
		pgnoLast = _fts5DlidxIterPgno(tls, pDlidx)
		pLast = _fts5LeafRead(tls, p, int64(iSegid)<<int32(37)+int64(0)+int64(0)+int64(pgnoLast))
	} else {
		pLeaf = (*TFts5SegIter)(unsafe.Pointer(pIter)).FpLeaf
		if (*TFts5SegIter)(unsafe.Pointer(pIter)).FiTermLeafPgno == (*TFts5SegIter)(unsafe.Pointer(pIter)).FiLeafPgno {
			iPoslist = (*TFts5SegIter)(unsafe.Pointer(pIter)).FiTermLeafOffset
		} else {
			iPoslist = int32(4)
		}
		iEnd = iPoslist + 9
		for {
			v1 = iPoslist
			iPoslist = iPoslist + 1
			if !(int32(*(*Tu8)(unsafe.Pointer((*TFts5Data)(unsafe.Pointer(pLeaf)).Fp + uintptr(v1))))&128 != 0 && iPoslist < iEnd) {
				break
			}
		}
		(*TFts5SegIter)(unsafe.Pointer(pIter)).FiLeafOffset = int64(iPoslist)
		if (*TFts5SegIter)(unsafe.Pointer(pIter)).FiEndofDoclist >= (*TFts5Data)(unsafe.Pointer(pLeaf)).FszLeaf {
			pSeg = (*TFts5SegIter)(unsafe.Pointer(pIter)).FpSeg
			pgno = (*TFts5SegIter)(unsafe.Pointer(pIter)).FiLeafPgno + 1
			for {
				if !(!((*TFts5Index)(unsafe.Pointer(p)).Frc != 0) && pgno <= (*TFts5StructureSegment)(unsafe.Pointer(pSeg)).FpgnoLast) {
					break
				}
				iAbs = int64((*TFts5StructureSegment)(unsafe.Pointer(pSeg)).FiSegid)<<int32(37) + int64(0) + int64(0) + int64(pgno)
				pNew = _fts5LeafRead(tls, p, iAbs)
				if pNew != 0 {
					iRowid = int32(_fts5GetU16(tls, (*TFts5Data)(unsafe.Pointer(pNew)).Fp))
					bTermless = libc.BoolInt32((*TFts5Data)(unsafe.Pointer(pNew)).FszLeaf >= (*TFts5Data)(unsafe.Pointer(pNew)).Fnn)
					if iRowid != 0 {
						tmp = pNew
						pNew = pLast
						pLast = tmp
						pgnoLast = pgno
					}
					_fts5DataRelease(tls, pNew)
					if bTermless == 0 {
						break
					}
				}
				goto _2
			_2:
				;
				pgno = pgno + 1
			}
		}
	}
	if pLast != 0 {
		_fts5DataRelease(tls, (*TFts5SegIter)(unsafe.Pointer(pIter)).FpLeaf)
		(*TFts5SegIter)(unsafe.Pointer(pIter)).FpLeaf = pLast
		(*TFts5SegIter)(unsafe.Pointer(pIter)).FiLeafPgno = pgnoLast
		if (*TFts5Index)(unsafe.Pointer(p)).Frc == SQLITE_OK {
			iOff = int32(_fts5GetU16(tls, (*TFts5Data)(unsafe.Pointer(pLast)).Fp))
			if iOff > (*TFts5Data)(unsafe.Pointer(pLast)).FszLeaf {
				_fts5IndexCorruptIter(tls, p, pIter)
				return
			}
			iOff = iOff + int32(_sqlite3Fts5GetVarint(tls, unsafe.Pointer((*TFts5Data)(unsafe.Pointer(pLast)).Fp+uintptr(iOff)), unsafe.Pointer(pIter+112)))
			(*TFts5SegIter)(unsafe.Pointer(pIter)).FiLeafOffset = int64(iOff)
			if (*TFts5Data)(unsafe.Pointer(pLast)).FszLeaf >= (*TFts5Data)(unsafe.Pointer(pLast)).Fnn {
				(*TFts5SegIter)(unsafe.Pointer(pIter)).FiEndofDoclist = (*TFts5Data)(unsafe.Pointer(pLast)).Fnn + 1
			} else {
				(*TFts5SegIter)(unsafe.Pointer(pIter)).FiEndofDoclist = _fts5LeafFirstTermOff(tls, pLast)
			}
		}
	}
	_fts5SegIterReverseInitPage(tls, p, pIter)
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

func _sqlite3CommitInternalChanges(tls *libc.TLS, db uintptr) {
	*(*Tu32)(unsafe.Pointer(db + 44)) &= uint32(4294967294)
}

func _sqlite3ExprListDup(tls *libc.TLS, db uintptr, p uintptr, flags int32) (r uintptr) {
	var i int32
	var pItem, pNew, pNewExpr, pOldExpr, pOldItem, pPriorSelectColNew, pPriorSelectColOld, v2 uintptr
	var v3 bool
	pPriorSelectColOld = uintptr(0)
	pPriorSelectColNew = uintptr(0)
	if p == 0 {
		return uintptr(0)
	}
	pNew = _sqlite3DbMallocRawNN(tls, db, uint64(_sqlite3DbMallocSize(tls, unsafe.Pointer(db), p)))
	if pNew == 0 {
		return uintptr(0)
	}
	(*TExprList)(unsafe.Pointer(pNew)).FnExpr = (*TExprList)(unsafe.Pointer(p)).FnExpr
	(*TExprList)(unsafe.Pointer(pNew)).FnAlloc = (*TExprList)(unsafe.Pointer(p)).FnAlloc
	pItem = pNew + 8
	pOldItem = p + 8
	i = 0
	for {
		if !(i < (*TExprList)(unsafe.Pointer(p)).FnExpr) {
			break
		}
		pOldExpr = (*TExprList_item)(unsafe.Pointer(pOldItem)).FpExpr
		(*TExprList_item)(unsafe.Pointer(pItem)).FpExpr = _sqlite3ExprDup(tls, db, pOldExpr, flags)
		if v3 = pOldExpr != 0 && int32((*TExpr)(unsafe.Pointer(pOldExpr)).Fop) == 178; v3 {
			v2 = (*TExprList_item)(unsafe.Pointer(pItem)).FpExpr
			pNewExpr = v2
		}
		if v3 && v2 != 0 {
			if (*TExpr)(unsafe.Pointer(pNewExpr)).FpRight != 0 {
				pPriorSelectColOld = (*TExpr)(unsafe.Pointer(pOldExpr)).FpRight
				pPriorSelectColNew = (*TExpr)(unsafe.Pointer(pNewExpr)).FpRight
				(*TExpr)(unsafe.Pointer(pNewExpr)).FpLeft = (*TExpr)(unsafe.Pointer(pNewExpr)).FpRight
			} else {
				if (*TExpr)(unsafe.Pointer(pOldExpr)).FpLeft != pPriorSelectColOld {
					pPriorSelectColOld = (*TExpr)(unsafe.Pointer(pOldExpr)).FpLeft
					pPriorSelectColNew = _sqlite3ExprDup(tls, db, pPriorSelectColOld, flags)
					(*TExpr)(unsafe.Pointer(pNewExpr)).FpRight = pPriorSelectColNew
				}
				(*TExpr)(unsafe.Pointer(pNewExpr)).FpLeft = pPriorSelectColNew
			}
		}
		(*TExprList_item)(unsafe.Pointer(pItem)).FzEName = _sqlite3DbStrDup(tls, db, (*TExprList_item)(unsafe.Pointer(pOldItem)).FzEName)
		(*TExprList_item)(unsafe.Pointer(pItem)).Ffg = (*TExprList_item)(unsafe.Pointer(pOldItem)).Ffg
		(*TExprList_item)(unsafe.Pointer(pItem)).Fu = (*TExprList_item)(unsafe.Pointer(pOldItem)).Fu
		goto _1
	_1:
		;
		i = i + 1
		pItem += 32
		pOldItem += 32
	}
	return pNew
}

func _sqlite3JournalModename(tls *libc.TLS, eMode int32) (r uintptr) {
	if eMode == int32(uint64(48)/uint64(8)) {
		return uintptr(0)
	}
	return _azModeName[eMode]
}

func _sqlite3PagerMovepage(tls *libc.TLS, pPager uintptr, pPg uintptr, pgno TPgno, isCommit int32) (r int32) {
	var needSyncPgno, origPgno TPgno
	var pPgOld, v3 uintptr
	var rc, v1 int32
	var v2 bool
	var _ uintptr
	needSyncPgno = uint32(0)
	if (*TPager)(unsafe.Pointer(pPager)).FtempFile != 0 {
		rc = _sqlite3PagerWrite(tls, pPg)
		if rc != 0 {
			return rc
		}
	}
	if v2 = int32((*TDbPage)(unsafe.Pointer(pPg)).Fflags)&2 != 0; v2 {
		v1 = _subjournalPageIfRequired(tls, pPg)
		rc = v1
	}
	if v2 && SQLITE_OK != v1 {
		return rc
	}
	if int32((*TDbPage)(unsafe.Pointer(pPg)).Fflags)&8 != 0 && !(isCommit != 0) {
		needSyncPgno = (*TDbPage)(unsafe.Pointer(pPg)).Fpgno
	}
	v3 = pPg + 52
	*(*Tu16)(unsafe.Pointer(v3)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v3))) & int32(-9))
	pPgOld = _sqlite3PagerLookup(tls, pPager, pgno)
	if pPgOld != 0 {
		if (*TPgHdr)(unsafe.Pointer(pPgOld)).FnRef > 1 {
			_sqlite3PagerUnrefNotNull(tls, pPgOld)
			return _sqlite3CorruptError(tls, int32(66421))
		}
		v3 = pPg + 52
		*(*Tu16)(unsafe.Pointer(v3)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v3))) | int32((*TPgHdr)(unsafe.Pointer(pPgOld)).Fflags)&int32(8))
		if (*TPager)(unsafe.Pointer(pPager)).FtempFile != 0 {
			_sqlite3PcacheMove(tls, pPgOld, (*TPager)(unsafe.Pointer(pPager)).FdbSize+1)
		} else {
			_sqlite3PcacheDrop(tls, pPgOld)
		}
	}
	origPgno = (*TDbPage)(unsafe.Pointer(pPg)).Fpgno
	_sqlite3PcacheMove(tls, pPg, pgno)
	_sqlite3PcacheMakeDirty(tls, pPg)
	if (*TPager)(unsafe.Pointer(pPager)).FtempFile != 0 && pPgOld != 0 {
		_sqlite3PcacheMove(tls, pPgOld, origPgno)
		_sqlite3PagerUnrefNotNull(tls, pPgOld)
	}
	if needSyncPgno != 0 {
		bp := tls.Alloc(16)
		defer tls.Free(16)
		rc = _sqlite3PagerGet(tls, pPager, needSyncPgno, bp, 0)
		if rc != SQLITE_OK {
			if needSyncPgno <= (*TPager)(unsafe.Pointer(pPager)).FdbOrigSize {
				_sqlite3BitvecClear(tls, (*TPager)(unsafe.Pointer(pPager)).FpInJournal, needSyncPgno, (*TPager)(unsafe.Pointer(pPager)).FpTmpSpace)
			}
			return rc
		}
		v3 = *(*uintptr)(unsafe.Pointer(bp)) + 52
		*(*Tu16)(unsafe.Pointer(v3)) = Tu16(int32(*(*Tu16)(unsafe.Pointer(v3))) | int32(8))
		_sqlite3PcacheMakeDirty(tls, *(*uintptr)(unsafe.Pointer(bp)))
		_sqlite3PagerUnrefNotNull(tls, *(*uintptr)(unsafe.Pointer(bp)))
	}
	return SQLITE_OK
}

func _sqlite3Strlen30(tls *libc.TLS, z uintptr) (r int32) {
	if z == 0 {
		return 0
	}
	return int32(0x3fffffff) & int32(libc.Xstrlen(tls, z))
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

func Init6465() {
	p := unsafe.Pointer(&_dotlockIoMethods)
	*(*uintptr)(unsafe.Add(p, 8)) = __ccgo_fp(_dotlockClose)
	*(*uintptr)(unsafe.Add(p, 16)) = __ccgo_fp(_unixRead)
	*(*uintptr)(unsafe.Add(p, 24)) = __ccgo_fp(_unixWrite)
	*(*uintptr)(unsafe.Add(p, 32)) = __ccgo_fp(_unixTruncate)
	*(*uintptr)(unsafe.Add(p, 40)) = __ccgo_fp(_unixSync)
	*(*uintptr)(unsafe.Add(p, 48)) = __ccgo_fp(_unixFileSize)
	*(*uintptr)(unsafe.Add(p, 56)) = __ccgo_fp(_dotlockLock)
	*(*uintptr)(unsafe.Add(p, 64)) = __ccgo_fp(_dotlockUnlock)
	*(*uintptr)(unsafe.Add(p, 72)) = __ccgo_fp(_dotlockCheckReservedLock)
	*(*uintptr)(unsafe.Add(p, 80)) = __ccgo_fp(_unixFileControl)
	*(*uintptr)(unsafe.Add(p, 88)) = __ccgo_fp(_unixSectorSize)
	*(*uintptr)(unsafe.Add(p, 96)) = __ccgo_fp(_unixDeviceCharacteristics)
	*(*uintptr)(unsafe.Add(p, 112)) = __ccgo_fp(_unixShmLock)
	*(*uintptr)(unsafe.Add(p, 120)) = __ccgo_fp(_unixShmBarrier)
	*(*uintptr)(unsafe.Add(p, 128)) = __ccgo_fp(_unixShmUnmap)
	*(*uintptr)(unsafe.Add(p, 136)) = __ccgo_fp(_unixFetch)
	*(*uintptr)(unsafe.Add(p, 144)) = __ccgo_fp(_unixUnfetch)
}

func Init6466() {
	p := unsafe.Pointer(&_posixIoMethods)
	*(*uintptr)(unsafe.Add(p, 8)) = __ccgo_fp(_unixClose)
	*(*uintptr)(unsafe.Add(p, 16)) = __ccgo_fp(_unixRead)
	*(*uintptr)(unsafe.Add(p, 24)) = __ccgo_fp(_unixWrite)
	*(*uintptr)(unsafe.Add(p, 32)) = __ccgo_fp(_unixTruncate)
	*(*uintptr)(unsafe.Add(p, 40)) = __ccgo_fp(_unixSync)
	*(*uintptr)(unsafe.Add(p, 48)) = __ccgo_fp(_unixFileSize)
	*(*uintptr)(unsafe.Add(p, 56)) = __ccgo_fp(_unixLock)
	*(*uintptr)(unsafe.Add(p, 64)) = __ccgo_fp(_unixUnlock)
	*(*uintptr)(unsafe.Add(p, 72)) = __ccgo_fp(_unixCheckReservedLock)
	*(*uintptr)(unsafe.Add(p, 80)) = __ccgo_fp(_unixFileControl)
	*(*uintptr)(unsafe.Add(p, 88)) = __ccgo_fp(_unixSectorSize)
	*(*uintptr)(unsafe.Add(p, 96)) = __ccgo_fp(_unixDeviceCharacteristics)
	*(*uintptr)(unsafe.Add(p, 104)) = __ccgo_fp(_unixShmMap)
	*(*uintptr)(unsafe.Add(p, 112)) = __ccgo_fp(_unixShmLock)
	*(*uintptr)(unsafe.Add(p, 120)) = __ccgo_fp(_unixShmBarrier)
	*(*uintptr)(unsafe.Add(p, 128)) = __ccgo_fp(_unixShmUnmap)
	*(*uintptr)(unsafe.Add(p, 136)) = __ccgo_fp(_unixFetch)
	*(*uintptr)(unsafe.Add(p, 144)) = __ccgo_fp(_unixUnfetch)
}

func Init6467() {
	p := unsafe.Pointer(&_nolockIoMethods)
	*(*uintptr)(unsafe.Add(p, 8)) = __ccgo_fp(_nolockClose)
	*(*uintptr)(unsafe.Add(p, 16)) = __ccgo_fp(_unixRead)
	*(*uintptr)(unsafe.Add(p, 24)) = __ccgo_fp(_unixWrite)
	*(*uintptr)(unsafe.Add(p, 32)) = __ccgo_fp(_unixTruncate)
	*(*uintptr)(unsafe.Add(p, 40)) = __ccgo_fp(_unixSync)
	*(*uintptr)(unsafe.Add(p, 48)) = __ccgo_fp(_unixFileSize)
	*(*uintptr)(unsafe.Add(p, 56)) = __ccgo_fp(_nolockLock)
	*(*uintptr)(unsafe.Add(p, 64)) = __ccgo_fp(_nolockUnlock)
	*(*uintptr)(unsafe.Add(p, 72)) = __ccgo_fp(_nolockCheckReservedLock)
	*(*uintptr)(unsafe.Add(p, 80)) = __ccgo_fp(_unixFileControl)
	*(*uintptr)(unsafe.Add(p, 88)) = __ccgo_fp(_unixSectorSize)
	*(*uintptr)(unsafe.Add(p, 96)) = __ccgo_fp(_unixDeviceCharacteristics)
	*(*uintptr)(unsafe.Add(p, 112)) = __ccgo_fp(_unixShmLock)
	*(*uintptr)(unsafe.Add(p, 120)) = __ccgo_fp(_unixShmBarrier)
	*(*uintptr)(unsafe.Add(p, 128)) = __ccgo_fp(_unixShmUnmap)
	*(*uintptr)(unsafe.Add(p, 136)) = __ccgo_fp(_unixFetch)
	*(*uintptr)(unsafe.Add(p, 144)) = __ccgo_fp(_unixUnfetch)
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
}

type TunixFileId = struct {
	Fdev Tdev_t
	Fino Tu64
}

const F_UNLCK = 2

type Tmode_t = uint32

func Init6539() {
	p := unsafe.Pointer(&_dotlockIoFinder)
	*(*uintptr)(unsafe.Add(p, 0)) = __ccgo_fp(_dotlockIoFinderImpl)
}

type Tblkcnt_t = int64

type Tgid_t = uint32

type Tino_t = uint64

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

func Xsqlite3_value_type(tls *libc.TLS, pVal uintptr) (r int32) {
	return int32(_aType[int32((*Tsqlite3_value)(unsafe.Pointer(pVal)).Fflags)&63])
}

func _dotlockIoFinderImpl(tls *libc.TLS, z uintptr, p uintptr) (r uintptr) {
	_ = z
	_ = p
	return uintptr(unsafe.Pointer(&_dotlockIoMethods))
}

func _nolockCheckReservedLock(tls *libc.TLS, NotUsed uintptr, pResOut uintptr) (r int32) {
	_ = NotUsed
	*(*int32)(unsafe.Pointer(pResOut)) = 0
	return SQLITE_OK
}

func _nolockClose(tls *libc.TLS, id uintptr) (r int32) {
	return _closeUnixFile(tls, id)
}

func _nolockIoFinderImpl(tls *libc.TLS, z uintptr, p uintptr) (r uintptr) {
	_ = z
	_ = p
	return uintptr(unsafe.Pointer(&_nolockIoMethods))
}

func _nolockLock(tls *libc.TLS, NotUsed uintptr, NotUsed2 int32) (r int32) {
	_ = NotUsed
	_ = NotUsed2
	return SQLITE_OK
}

func _nolockUnlock(tls *libc.TLS, NotUsed uintptr, NotUsed2 int32) (r int32) {
	_ = NotUsed
	_ = NotUsed2
	return SQLITE_OK
}

func _posixIoFinderImpl(tls *libc.TLS, z uintptr, p uintptr) (r uintptr) {
	_ = z
	_ = p
	return uintptr(unsafe.Pointer(&_posixIoMethods))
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

func _sqlite3GetBoolean(tls *libc.TLS, z uintptr, dflt Tu8) (r Tu8) {
	return libc.BoolUint8(int32(_getSafetyLevel(tls, z, int32(1), dflt)) != 0)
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

func _storeLastErrno(tls *libc.TLS, pFile uintptr, error1 int32) {
	(*TunixFile)(unsafe.Pointer(pFile)).FlastErrno = error1
}

func _unixCurrentTimeInt64(tls *libc.TLS, NotUsed uintptr, piNow uintptr) int32 {
	return _unixCurrentTimeInt64__ccgo_gp(tls, NotUsed, unsafe.Pointer(piNow))
}

func _unixDlClose(tls *libc.TLS, NotUsed uintptr, pHandle uintptr) {
	_ = NotUsed
	libc.Xdlclose(tls, pHandle)
}

func _unixDlOpen(tls *libc.TLS, NotUsed uintptr, zFilename uintptr) (r uintptr) {
	_ = NotUsed
	return libc.Xdlopen(tls, zFilename, int32(258))
}

func _unixEnterMutex(tls *libc.TLS) {
	Xsqlite3_mutex_enter(tls, _unixBigLock)
}

func _unixLeaveMutex(tls *libc.TLS) {
	Xsqlite3_mutex_leave(tls, _unixBigLock)
}

func _unixUnlock(tls *libc.TLS, id uintptr, eFileLock int32) (r int32) {
	return _posixUnlock(tls, id, eFileLock, 0)
}

func Init7051() {
	p := unsafe.Pointer(&_nolockIoFinder)
	*(*uintptr)(unsafe.Add(p, 0)) = __ccgo_fp(_nolockIoFinderImpl)
}

func Init7052() {
	p := unsafe.Pointer(&_posixIoFinder)
	*(*uintptr)(unsafe.Add(p, 0)) = __ccgo_fp(_posixIoFinderImpl)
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

func _pcache1Shutdown(tls *libc.TLS, NotUsed uintptr) {
	_ = NotUsed
	*(*[144]byte)(unsafe.Pointer(uintptr(unsafe.Pointer(&_pcache1_g)))) = [144]byte{}
}

func _sqlite3PrngRestoreState(tls *libc.TLS) {
	libc.Xmemcpy(tls, uintptr(unsafe.Pointer(&_sqlite3Prng)), uintptr(unsafe.Pointer(&_sqlite3SavedPrng)), uint64(132))
}

func _sqlite3PrngSaveState(tls *libc.TLS) {
	libc.Xmemcpy(tls, uintptr(unsafe.Pointer(&_sqlite3SavedPrng)), uintptr(unsafe.Pointer(&_sqlite3Prng)), uint64(132))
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

type TFts5TombstoneArray = struct {
	F__ccgo_align [0]uint64
	FnRef         int32
	FnTombstone   int32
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

func Init7707() {
	p := unsafe.Pointer(&_defaultMethods)
	*(*uintptr)(unsafe.Add(p, 0)) = __ccgo_fp(_sqlite3MemMalloc)
	*(*uintptr)(unsafe.Add(p, 8)) = __ccgo_fp(_sqlite3MemFree)
	*(*uintptr)(unsafe.Add(p, 16)) = __ccgo_fp(_sqlite3MemRealloc)
	*(*uintptr)(unsafe.Add(p, 24)) = __ccgo_fp(_sqlite3MemSize)
	*(*uintptr)(unsafe.Add(p, 32)) = __ccgo_fp(_sqlite3MemRoundup)
	*(*uintptr)(unsafe.Add(p, 40)) = __ccgo_fp(_sqlite3MemInit)
	*(*uintptr)(unsafe.Add(p, 48)) = __ccgo_fp(_sqlite3MemShutdown)
}

func Init7708() {
	p := unsafe.Pointer(&_statPushFuncdef)
	*(*uintptr)(unsafe.Add(p, 24)) = __ccgo_fp(_statPush)
}

func Init7709() {
	p := unsafe.Pointer(&_sFts5Api)
	*(*uintptr)(unsafe.Add(p, 8)) = __ccgo_fp(_fts5ApiUserData)
	*(*uintptr)(unsafe.Add(p, 16)) = __ccgo_fp(_fts5ApiColumnCount)
	*(*uintptr)(unsafe.Add(p, 24)) = __ccgo_fp(_fts5ApiRowCount)
	*(*uintptr)(unsafe.Add(p, 32)) = __ccgo_fp(_fts5ApiColumnTotalSize)
	*(*uintptr)(unsafe.Add(p, 40)) = __ccgo_fp(_fts5ApiTokenize)
	*(*uintptr)(unsafe.Add(p, 48)) = __ccgo_fp(_fts5ApiPhraseCount)
	*(*uintptr)(unsafe.Add(p, 56)) = __ccgo_fp(_fts5ApiPhraseSize)
	*(*uintptr)(unsafe.Add(p, 64)) = __ccgo_fp(_fts5ApiInstCount)
	*(*uintptr)(unsafe.Add(p, 72)) = __ccgo_fp(_fts5ApiInst)
	*(*uintptr)(unsafe.Add(p, 80)) = __ccgo_fp(_fts5ApiRowid)
	*(*uintptr)(unsafe.Add(p, 88)) = __ccgo_fp(_fts5ApiColumnText)
	*(*uintptr)(unsafe.Add(p, 96)) = __ccgo_fp(_fts5ApiColumnSize)
	*(*uintptr)(unsafe.Add(p, 104)) = __ccgo_fp(_fts5ApiQueryPhrase)
	*(*uintptr)(unsafe.Add(p, 112)) = __ccgo_fp(_fts5ApiSetAuxdata)
	*(*uintptr)(unsafe.Add(p, 120)) = __ccgo_fp(_fts5ApiGetAuxdata)
	*(*uintptr)(unsafe.Add(p, 128)) = __ccgo_fp(_fts5ApiPhraseFirst)
	*(*uintptr)(unsafe.Add(p, 136)) = __ccgo_fp(_fts5ApiPhraseNext)
	*(*uintptr)(unsafe.Add(p, 144)) = __ccgo_fp(_fts5ApiPhraseFirstColumn)
	*(*uintptr)(unsafe.Add(p, 152)) = __ccgo_fp(_fts5ApiPhraseNextColumn)
	*(*uintptr)(unsafe.Add(p, 160)) = __ccgo_fp(_fts5ApiQueryToken)
	*(*uintptr)(unsafe.Add(p, 168)) = __ccgo_fp(_fts5ApiInstToken)
	*(*uintptr)(unsafe.Add(p, 176)) = __ccgo_fp(_fts5ApiColumnLocale)
	*(*uintptr)(unsafe.Add(p, 184)) = __ccgo_fp(_fts5ApiTokenize_v2)
}

func Init7710() {
	p := unsafe.Pointer(&_aAgg)
	*(*uintptr)(unsafe.Add(p, 0)) = __ccgo_fp(_geopolyBBoxStep)
	*(*uintptr)(unsafe.Add(p, 8)) = __ccgo_fp(_geopolyBBoxFinal)
}

func Init7711() {
	p := unsafe.Pointer(&_aFunc)
	*(*uintptr)(unsafe.Add(p, 0)) = __ccgo_fp(_geopolyAreaFunc)
	*(*uintptr)(unsafe.Add(p, 24)) = __ccgo_fp(_geopolyBlobFunc)
	*(*uintptr)(unsafe.Add(p, 48)) = __ccgo_fp(_geopolyJsonFunc)
	*(*uintptr)(unsafe.Add(p, 72)) = __ccgo_fp(_geopolySvgFunc)
	*(*uintptr)(unsafe.Add(p, 96)) = __ccgo_fp(callback_geopolyWithinFunc())
	*(*uintptr)(unsafe.Add(p, 120)) = __ccgo_fp(_geopolyContainsPointFunc)
	*(*uintptr)(unsafe.Add(p, 144)) = __ccgo_fp(callback_geopolyOverlapFunc())
	*(*uintptr)(unsafe.Add(p, 168)) = __ccgo_fp(_geopolyDebugFunc)
	*(*uintptr)(unsafe.Add(p, 192)) = __ccgo_fp(_geopolyBBoxFunc)
	*(*uintptr)(unsafe.Add(p, 216)) = __ccgo_fp(_geopolyXformFunc)
	*(*uintptr)(unsafe.Add(p, 240)) = __ccgo_fp(_geopolyRegularFunc)
	*(*uintptr)(unsafe.Add(p, 264)) = __ccgo_fp(_geopolyCcwFunc)
}

func Init7712() {
	p := unsafe.Pointer(&_attach_func)
	*(*uintptr)(unsafe.Add(p, 24)) = __ccgo_fp(_attachFunc)
}

func Init7713() {
	p := unsafe.Pointer(&_sMutex)
	*(*uintptr)(unsafe.Add(p, 0)) = __ccgo_fp(_noopMutexInit)
	*(*uintptr)(unsafe.Add(p, 8)) = __ccgo_fp(_noopMutexEnd)
	*(*uintptr)(unsafe.Add(p, 16)) = __ccgo_fp(_noopMutexAlloc)
	*(*uintptr)(unsafe.Add(p, 24)) = __ccgo_fp(_noopMutexFree)
	*(*uintptr)(unsafe.Add(p, 32)) = __ccgo_fp(_noopMutexEnter)
	*(*uintptr)(unsafe.Add(p, 40)) = __ccgo_fp(_noopMutexTry)
	*(*uintptr)(unsafe.Add(p, 48)) = __ccgo_fp(_noopMutexLeave)
}

func Init7714() {
	p := unsafe.Pointer(&_aAlterTableFuncs)
	*(*uintptr)(unsafe.Add(p, 24)) = __ccgo_fp(_renameColumnFunc)
	*(*uintptr)(unsafe.Add(p, 96)) = __ccgo_fp(_renameTableFunc)
	*(*uintptr)(unsafe.Add(p, 168)) = __ccgo_fp(_renameTableTest)
	*(*uintptr)(unsafe.Add(p, 240)) = __ccgo_fp(_dropColumnFunc)
	*(*uintptr)(unsafe.Add(p, 312)) = __ccgo_fp(_renameQuotefixFunc)
	*(*uintptr)(unsafe.Add(p, 384)) = __ccgo_fp(_dropConstraintFunc)
	*(*uintptr)(unsafe.Add(p, 456)) = __ccgo_fp(_failConstraintFunc)
	*(*uintptr)(unsafe.Add(p, 528)) = __ccgo_fp(_addConstraintFunc)
	*(*uintptr)(unsafe.Add(p, 600)) = __ccgo_fp(_findConstraintFunc)
}

func Init7715() {
	p := unsafe.Pointer(&_detach_func)
	*(*uintptr)(unsafe.Add(p, 24)) = __ccgo_fp(_detachFunc)
}

func Init7716() {
	p := unsafe.Pointer(&_sqlite3Apis)
	*(*uintptr)(unsafe.Add(p, 0)) = __ccgo_fp(callbackXsqlite3_aggregate_context())
	*(*uintptr)(unsafe.Add(p, 8)) = __ccgo_fp(callbackXsqlite3_aggregate_count())
	*(*uintptr)(unsafe.Add(p, 16)) = __ccgo_fp(callbackXsqlite3_bind_blob())
	*(*uintptr)(unsafe.Add(p, 24)) = __ccgo_fp(callbackXsqlite3_bind_double())
	*(*uintptr)(unsafe.Add(p, 32)) = __ccgo_fp(callbackXsqlite3_bind_int())
	*(*uintptr)(unsafe.Add(p, 40)) = __ccgo_fp(callbackXsqlite3_bind_int64())
	*(*uintptr)(unsafe.Add(p, 48)) = __ccgo_fp(callbackXsqlite3_bind_null())
	*(*uintptr)(unsafe.Add(p, 56)) = __ccgo_fp(callbackXsqlite3_bind_parameter_count())
	*(*uintptr)(unsafe.Add(p, 64)) = __ccgo_fp(callbackXsqlite3_bind_parameter_index())
	*(*uintptr)(unsafe.Add(p, 72)) = __ccgo_fp(callbackXsqlite3_bind_parameter_name())
	*(*uintptr)(unsafe.Add(p, 80)) = __ccgo_fp(callbackXsqlite3_bind_text())
	*(*uintptr)(unsafe.Add(p, 88)) = __ccgo_fp(callbackXsqlite3_bind_text16())
	*(*uintptr)(unsafe.Add(p, 96)) = __ccgo_fp(callbackXsqlite3_bind_value())
	*(*uintptr)(unsafe.Add(p, 104)) = __ccgo_fp(callbackXsqlite3_busy_handler())
	*(*uintptr)(unsafe.Add(p, 112)) = __ccgo_fp(callbackXsqlite3_busy_timeout())
	*(*uintptr)(unsafe.Add(p, 120)) = __ccgo_fp(callbackXsqlite3_changes())
	*(*uintptr)(unsafe.Add(p, 128)) = __ccgo_fp(callbackXsqlite3_close())
	*(*uintptr)(unsafe.Add(p, 136)) = __ccgo_fp(callbackXsqlite3_collation_needed())
	*(*uintptr)(unsafe.Add(p, 144)) = __ccgo_fp(callbackXsqlite3_collation_needed16())
	*(*uintptr)(unsafe.Add(p, 152)) = __ccgo_fp(callbackXsqlite3_column_blob())
	*(*uintptr)(unsafe.Add(p, 160)) = __ccgo_fp(callbackXsqlite3_column_bytes())
	*(*uintptr)(unsafe.Add(p, 168)) = __ccgo_fp(callbackXsqlite3_column_bytes16())
	*(*uintptr)(unsafe.Add(p, 176)) = __ccgo_fp(callbackXsqlite3_column_count())
	*(*uintptr)(unsafe.Add(p, 184)) = __ccgo_fp(callbackXsqlite3_column_database_name())
	*(*uintptr)(unsafe.Add(p, 192)) = __ccgo_fp(callbackXsqlite3_column_database_name16())
	*(*uintptr)(unsafe.Add(p, 200)) = __ccgo_fp(callbackXsqlite3_column_decltype())
	*(*uintptr)(unsafe.Add(p, 208)) = __ccgo_fp(callbackXsqlite3_column_decltype16())
	*(*uintptr)(unsafe.Add(p, 216)) = __ccgo_fp(callbackXsqlite3_column_double())
	*(*uintptr)(unsafe.Add(p, 224)) = __ccgo_fp(callbackXsqlite3_column_int())
	*(*uintptr)(unsafe.Add(p, 232)) = __ccgo_fp(callbackXsqlite3_column_int64())
	*(*uintptr)(unsafe.Add(p, 240)) = __ccgo_fp(callbackXsqlite3_column_name())
	*(*uintptr)(unsafe.Add(p, 248)) = __ccgo_fp(callbackXsqlite3_column_name16())
	*(*uintptr)(unsafe.Add(p, 256)) = __ccgo_fp(callbackXsqlite3_column_origin_name())
	*(*uintptr)(unsafe.Add(p, 264)) = __ccgo_fp(callbackXsqlite3_column_origin_name16())
	*(*uintptr)(unsafe.Add(p, 272)) = __ccgo_fp(callbackXsqlite3_column_table_name())
	*(*uintptr)(unsafe.Add(p, 280)) = __ccgo_fp(callbackXsqlite3_column_table_name16())
	*(*uintptr)(unsafe.Add(p, 288)) = __ccgo_fp(callbackXsqlite3_column_text())
	*(*uintptr)(unsafe.Add(p, 296)) = __ccgo_fp(callbackXsqlite3_column_text16())
	*(*uintptr)(unsafe.Add(p, 304)) = __ccgo_fp(callbackXsqlite3_column_type())
	*(*uintptr)(unsafe.Add(p, 312)) = __ccgo_fp(callbackXsqlite3_column_value())
	*(*uintptr)(unsafe.Add(p, 320)) = __ccgo_fp(callbackXsqlite3_commit_hook())
	*(*uintptr)(unsafe.Add(p, 328)) = __ccgo_fp(callbackXsqlite3_complete())
	*(*uintptr)(unsafe.Add(p, 336)) = __ccgo_fp(callbackXsqlite3_complete16())
	*(*uintptr)(unsafe.Add(p, 344)) = __ccgo_fp(callbackXsqlite3_create_collation())
	*(*uintptr)(unsafe.Add(p, 352)) = __ccgo_fp(callbackXsqlite3_create_collation16())
	*(*uintptr)(unsafe.Add(p, 360)) = __ccgo_fp(callbackXsqlite3_create_function())
	*(*uintptr)(unsafe.Add(p, 368)) = __ccgo_fp(callbackXsqlite3_create_function16())
	*(*uintptr)(unsafe.Add(p, 376)) = __ccgo_fp(callbackXsqlite3_create_module())
	*(*uintptr)(unsafe.Add(p, 384)) = __ccgo_fp(callbackXsqlite3_data_count())
	*(*uintptr)(unsafe.Add(p, 392)) = __ccgo_fp(callbackXsqlite3_db_handle())
	*(*uintptr)(unsafe.Add(p, 400)) = __ccgo_fp(callbackXsqlite3_declare_vtab())
	*(*uintptr)(unsafe.Add(p, 408)) = __ccgo_fp(callbackXsqlite3_enable_shared_cache())
	*(*uintptr)(unsafe.Add(p, 416)) = __ccgo_fp(callbackXsqlite3_errcode())
	*(*uintptr)(unsafe.Add(p, 424)) = __ccgo_fp(callbackXsqlite3_errmsg())
	*(*uintptr)(unsafe.Add(p, 432)) = __ccgo_fp(callbackXsqlite3_errmsg16())
	*(*uintptr)(unsafe.Add(p, 440)) = __ccgo_fp(callbackXsqlite3_exec())
	*(*uintptr)(unsafe.Add(p, 448)) = __ccgo_fp(callbackXsqlite3_expired())
	*(*uintptr)(unsafe.Add(p, 456)) = __ccgo_fp(callbackXsqlite3_finalize())
	*(*uintptr)(unsafe.Add(p, 464)) = __ccgo_fp(callbackXsqlite3_free())
	*(*uintptr)(unsafe.Add(p, 472)) = __ccgo_fp(callbackXsqlite3_free_table())
	*(*uintptr)(unsafe.Add(p, 480)) = __ccgo_fp(callbackXsqlite3_get_autocommit())
	*(*uintptr)(unsafe.Add(p, 488)) = __ccgo_fp(callbackXsqlite3_get_auxdata())
	*(*uintptr)(unsafe.Add(p, 496)) = __ccgo_fp(callbackXsqlite3_get_table())
	*(*uintptr)(unsafe.Add(p, 512)) = __ccgo_fp(callbackXsqlite3_interrupt())
	*(*uintptr)(unsafe.Add(p, 520)) = __ccgo_fp(callbackXsqlite3_last_insert_rowid())
	*(*uintptr)(unsafe.Add(p, 528)) = __ccgo_fp(callbackXsqlite3_libversion())
	*(*uintptr)(unsafe.Add(p, 536)) = __ccgo_fp(callbackXsqlite3_libversion_number())
	*(*uintptr)(unsafe.Add(p, 544)) = __ccgo_fp(callbackXsqlite3_malloc())
	*(*uintptr)(unsafe.Add(p, 552)) = __ccgo_fp(callbackXsqlite3_mprintf())
	*(*uintptr)(unsafe.Add(p, 560)) = __ccgo_fp(callbackXsqlite3_open())
	*(*uintptr)(unsafe.Add(p, 568)) = __ccgo_fp(callbackXsqlite3_open16())
	*(*uintptr)(unsafe.Add(p, 576)) = __ccgo_fp(callbackXsqlite3_prepare())
	*(*uintptr)(unsafe.Add(p, 584)) = __ccgo_fp(callbackXsqlite3_prepare16())
	*(*uintptr)(unsafe.Add(p, 592)) = __ccgo_fp(callbackXsqlite3_profile())
	*(*uintptr)(unsafe.Add(p, 600)) = __ccgo_fp(callbackXsqlite3_progress_handler())
	*(*uintptr)(unsafe.Add(p, 608)) = __ccgo_fp(callbackXsqlite3_realloc())
	*(*uintptr)(unsafe.Add(p, 616)) = __ccgo_fp(callbackXsqlite3_reset())
	*(*uintptr)(unsafe.Add(p, 624)) = __ccgo_fp(callbackXsqlite3_result_blob())
	*(*uintptr)(unsafe.Add(p, 632)) = __ccgo_fp(callbackXsqlite3_result_double())
	*(*uintptr)(unsafe.Add(p, 640)) = __ccgo_fp(callbackXsqlite3_result_error())
	*(*uintptr)(unsafe.Add(p, 648)) = __ccgo_fp(callbackXsqlite3_result_error16())
	*(*uintptr)(unsafe.Add(p, 656)) = __ccgo_fp(callbackXsqlite3_result_int())
	*(*uintptr)(unsafe.Add(p, 664)) = __ccgo_fp(callbackXsqlite3_result_int64())
	*(*uintptr)(unsafe.Add(p, 672)) = __ccgo_fp(callbackXsqlite3_result_null())
	*(*uintptr)(unsafe.Add(p, 680)) = __ccgo_fp(callbackXsqlite3_result_text())
	*(*uintptr)(unsafe.Add(p, 688)) = __ccgo_fp(callbackXsqlite3_result_text16())
	*(*uintptr)(unsafe.Add(p, 696)) = __ccgo_fp(callbackXsqlite3_result_text16be())
	*(*uintptr)(unsafe.Add(p, 704)) = __ccgo_fp(callbackXsqlite3_result_text16le())
	*(*uintptr)(unsafe.Add(p, 712)) = __ccgo_fp(callbackXsqlite3_result_value())
	*(*uintptr)(unsafe.Add(p, 720)) = __ccgo_fp(callbackXsqlite3_rollback_hook())
	*(*uintptr)(unsafe.Add(p, 728)) = __ccgo_fp(callbackXsqlite3_set_authorizer())
	*(*uintptr)(unsafe.Add(p, 736)) = __ccgo_fp(callbackXsqlite3_set_auxdata())
	*(*uintptr)(unsafe.Add(p, 744)) = __ccgo_fp(callbackXsqlite3_snprintf())
	*(*uintptr)(unsafe.Add(p, 752)) = __ccgo_fp(callbackXsqlite3_step())
	*(*uintptr)(unsafe.Add(p, 760)) = __ccgo_fp(callbackXsqlite3_table_column_metadata())
	*(*uintptr)(unsafe.Add(p, 768)) = __ccgo_fp(callbackXsqlite3_thread_cleanup())
	*(*uintptr)(unsafe.Add(p, 776)) = __ccgo_fp(callbackXsqlite3_total_changes())
	*(*uintptr)(unsafe.Add(p, 784)) = __ccgo_fp(callbackXsqlite3_trace())
	*(*uintptr)(unsafe.Add(p, 792)) = __ccgo_fp(callbackXsqlite3_transfer_bindings())
	*(*uintptr)(unsafe.Add(p, 800)) = __ccgo_fp(callbackXsqlite3_update_hook())
	*(*uintptr)(unsafe.Add(p, 808)) = __ccgo_fp(callbackXsqlite3_user_data())
	*(*uintptr)(unsafe.Add(p, 816)) = __ccgo_fp(callbackXsqlite3_value_blob())
	*(*uintptr)(unsafe.Add(p, 824)) = __ccgo_fp(callbackXsqlite3_value_bytes())
	*(*uintptr)(unsafe.Add(p, 832)) = __ccgo_fp(callbackXsqlite3_value_bytes16())
	*(*uintptr)(unsafe.Add(p, 840)) = __ccgo_fp(callbackXsqlite3_value_double())
	*(*uintptr)(unsafe.Add(p, 848)) = __ccgo_fp(callbackXsqlite3_value_int())
	*(*uintptr)(unsafe.Add(p, 856)) = __ccgo_fp(callbackXsqlite3_value_int64())
	*(*uintptr)(unsafe.Add(p, 864)) = __ccgo_fp(callbackXsqlite3_value_numeric_type())
	*(*uintptr)(unsafe.Add(p, 872)) = __ccgo_fp(callbackXsqlite3_value_text())
	*(*uintptr)(unsafe.Add(p, 880)) = __ccgo_fp(callbackXsqlite3_value_text16())
	*(*uintptr)(unsafe.Add(p, 888)) = __ccgo_fp(callbackXsqlite3_value_text16be())
	*(*uintptr)(unsafe.Add(p, 896)) = __ccgo_fp(callbackXsqlite3_value_text16le())
	*(*uintptr)(unsafe.Add(p, 904)) = __ccgo_fp(callbackXsqlite3_value_type())
	*(*uintptr)(unsafe.Add(p, 912)) = __ccgo_fp(callbackXsqlite3_vmprintf())
	*(*uintptr)(unsafe.Add(p, 920)) = __ccgo_fp(callbackXsqlite3_overload_function())
	*(*uintptr)(unsafe.Add(p, 928)) = __ccgo_fp(callbackXsqlite3_prepare_v2())
	*(*uintptr)(unsafe.Add(p, 936)) = __ccgo_fp(callbackXsqlite3_prepare16_v2())
	*(*uintptr)(unsafe.Add(p, 944)) = __ccgo_fp(callbackXsqlite3_clear_bindings())
	*(*uintptr)(unsafe.Add(p, 952)) = __ccgo_fp(callbackXsqlite3_create_module_v2())
	*(*uintptr)(unsafe.Add(p, 960)) = __ccgo_fp(callbackXsqlite3_bind_zeroblob())
	*(*uintptr)(unsafe.Add(p, 968)) = __ccgo_fp(callbackXsqlite3_blob_bytes())
	*(*uintptr)(unsafe.Add(p, 976)) = __ccgo_fp(callbackXsqlite3_blob_close())
	*(*uintptr)(unsafe.Add(p, 984)) = __ccgo_fp(callbackXsqlite3_blob_open())
	*(*uintptr)(unsafe.Add(p, 992)) = __ccgo_fp(callbackXsqlite3_blob_read())
	*(*uintptr)(unsafe.Add(p, 1000)) = __ccgo_fp(callbackXsqlite3_blob_write())
	*(*uintptr)(unsafe.Add(p, 1008)) = __ccgo_fp(callbackXsqlite3_create_collation_v2())
	*(*uintptr)(unsafe.Add(p, 1016)) = __ccgo_fp(callbackXsqlite3_file_control())
	*(*uintptr)(unsafe.Add(p, 1024)) = __ccgo_fp(callbackXsqlite3_memory_highwater())
	*(*uintptr)(unsafe.Add(p, 1032)) = __ccgo_fp(callbackXsqlite3_memory_used())
	*(*uintptr)(unsafe.Add(p, 1040)) = __ccgo_fp(callbackXsqlite3_mutex_alloc())
	*(*uintptr)(unsafe.Add(p, 1048)) = __ccgo_fp(callbackXsqlite3_mutex_enter())
	*(*uintptr)(unsafe.Add(p, 1056)) = __ccgo_fp(callbackXsqlite3_mutex_free())
	*(*uintptr)(unsafe.Add(p, 1064)) = __ccgo_fp(callbackXsqlite3_mutex_leave())
	*(*uintptr)(unsafe.Add(p, 1072)) = __ccgo_fp(callbackXsqlite3_mutex_try())
	*(*uintptr)(unsafe.Add(p, 1080)) = __ccgo_fp(callbackXsqlite3_open_v2())
	*(*uintptr)(unsafe.Add(p, 1088)) = __ccgo_fp(callbackXsqlite3_release_memory())
	*(*uintptr)(unsafe.Add(p, 1096)) = __ccgo_fp(callbackXsqlite3_result_error_nomem())
	*(*uintptr)(unsafe.Add(p, 1104)) = __ccgo_fp(callbackXsqlite3_result_error_toobig())
	*(*uintptr)(unsafe.Add(p, 1112)) = __ccgo_fp(callbackXsqlite3_sleep())
	*(*uintptr)(unsafe.Add(p, 1120)) = __ccgo_fp(callbackXsqlite3_soft_heap_limit())
	*(*uintptr)(unsafe.Add(p, 1128)) = __ccgo_fp(callbackXsqlite3_vfs_find())
	*(*uintptr)(unsafe.Add(p, 1136)) = __ccgo_fp(callbackXsqlite3_vfs_register())
	*(*uintptr)(unsafe.Add(p, 1144)) = __ccgo_fp(callbackXsqlite3_vfs_unregister())
	*(*uintptr)(unsafe.Add(p, 1152)) = __ccgo_fp(callbackXsqlite3_threadsafe())
	*(*uintptr)(unsafe.Add(p, 1160)) = __ccgo_fp(callbackXsqlite3_result_zeroblob())
	*(*uintptr)(unsafe.Add(p, 1168)) = __ccgo_fp(callbackXsqlite3_result_error_code())
	*(*uintptr)(unsafe.Add(p, 1176)) = __ccgo_fp(callbackXsqlite3_test_control())
	*(*uintptr)(unsafe.Add(p, 1184)) = __ccgo_fp(callbackXsqlite3_randomness())
	*(*uintptr)(unsafe.Add(p, 1192)) = __ccgo_fp(callbackXsqlite3_context_db_handle())
	*(*uintptr)(unsafe.Add(p, 1200)) = __ccgo_fp(callbackXsqlite3_extended_result_codes())
	*(*uintptr)(unsafe.Add(p, 1208)) = __ccgo_fp(callbackXsqlite3_limit())
	*(*uintptr)(unsafe.Add(p, 1216)) = __ccgo_fp(callbackXsqlite3_next_stmt())
	*(*uintptr)(unsafe.Add(p, 1224)) = __ccgo_fp(callbackXsqlite3_sql())
	*(*uintptr)(unsafe.Add(p, 1232)) = __ccgo_fp(callbackXsqlite3_status())
	*(*uintptr)(unsafe.Add(p, 1240)) = __ccgo_fp(callbackXsqlite3_backup_finish())
	*(*uintptr)(unsafe.Add(p, 1248)) = __ccgo_fp(callbackXsqlite3_backup_init())
	*(*uintptr)(unsafe.Add(p, 1256)) = __ccgo_fp(callbackXsqlite3_backup_pagecount())
	*(*uintptr)(unsafe.Add(p, 1264)) = __ccgo_fp(callbackXsqlite3_backup_remaining())
	*(*uintptr)(unsafe.Add(p, 1272)) = __ccgo_fp(callbackXsqlite3_backup_step())
	*(*uintptr)(unsafe.Add(p, 1280)) = __ccgo_fp(callbackXsqlite3_compileoption_get())
	*(*uintptr)(unsafe.Add(p, 1288)) = __ccgo_fp(callbackXsqlite3_compileoption_used())
	*(*uintptr)(unsafe.Add(p, 1296)) = __ccgo_fp(callbackXsqlite3_create_function_v2())
	*(*uintptr)(unsafe.Add(p, 1304)) = __ccgo_fp(callbackXsqlite3_db_config())
	*(*uintptr)(unsafe.Add(p, 1312)) = __ccgo_fp(callbackXsqlite3_db_mutex())
	*(*uintptr)(unsafe.Add(p, 1320)) = __ccgo_fp(callbackXsqlite3_db_status())
	*(*uintptr)(unsafe.Add(p, 1328)) = __ccgo_fp(callbackXsqlite3_extended_errcode())
	*(*uintptr)(unsafe.Add(p, 1336)) = __ccgo_fp(callbackXsqlite3_log())
	*(*uintptr)(unsafe.Add(p, 1344)) = __ccgo_fp(callbackXsqlite3_soft_heap_limit64())
	*(*uintptr)(unsafe.Add(p, 1352)) = __ccgo_fp(callbackXsqlite3_sourceid())
	*(*uintptr)(unsafe.Add(p, 1360)) = __ccgo_fp(callbackXsqlite3_stmt_status())
	*(*uintptr)(unsafe.Add(p, 1368)) = __ccgo_fp(callbackXsqlite3_strnicmp())
	*(*uintptr)(unsafe.Add(p, 1376)) = __ccgo_fp(callbackXsqlite3_unlock_notify())
	*(*uintptr)(unsafe.Add(p, 1384)) = __ccgo_fp(callbackXsqlite3_wal_autocheckpoint())
	*(*uintptr)(unsafe.Add(p, 1392)) = __ccgo_fp(callbackXsqlite3_wal_checkpoint())
	*(*uintptr)(unsafe.Add(p, 1400)) = __ccgo_fp(callbackXsqlite3_wal_hook())
	*(*uintptr)(unsafe.Add(p, 1408)) = __ccgo_fp(callbackXsqlite3_blob_reopen())
	*(*uintptr)(unsafe.Add(p, 1416)) = __ccgo_fp(callbackXsqlite3_vtab_config())
	*(*uintptr)(unsafe.Add(p, 1424)) = __ccgo_fp(callbackXsqlite3_vtab_on_conflict())
	*(*uintptr)(unsafe.Add(p, 1432)) = __ccgo_fp(callbackXsqlite3_close_v2())
	*(*uintptr)(unsafe.Add(p, 1440)) = __ccgo_fp(callbackXsqlite3_db_filename())
	*(*uintptr)(unsafe.Add(p, 1448)) = __ccgo_fp(callbackXsqlite3_db_readonly())
	*(*uintptr)(unsafe.Add(p, 1456)) = __ccgo_fp(callbackXsqlite3_db_release_memory())
	*(*uintptr)(unsafe.Add(p, 1464)) = __ccgo_fp(callbackXsqlite3_errstr())
	*(*uintptr)(unsafe.Add(p, 1472)) = __ccgo_fp(callbackXsqlite3_stmt_busy())
	*(*uintptr)(unsafe.Add(p, 1480)) = __ccgo_fp(callbackXsqlite3_stmt_readonly())
	*(*uintptr)(unsafe.Add(p, 1488)) = __ccgo_fp(callbackXsqlite3_stricmp())
	*(*uintptr)(unsafe.Add(p, 1496)) = __ccgo_fp(callbackXsqlite3_uri_boolean())
	*(*uintptr)(unsafe.Add(p, 1504)) = __ccgo_fp(callbackXsqlite3_uri_int64())
	*(*uintptr)(unsafe.Add(p, 1512)) = __ccgo_fp(callbackXsqlite3_uri_parameter())
	*(*uintptr)(unsafe.Add(p, 1520)) = __ccgo_fp(callbackXsqlite3_vsnprintf())
	*(*uintptr)(unsafe.Add(p, 1528)) = __ccgo_fp(callbackXsqlite3_wal_checkpoint_v2())
	*(*uintptr)(unsafe.Add(p, 1536)) = __ccgo_fp(callbackXsqlite3_auto_extension())
	*(*uintptr)(unsafe.Add(p, 1544)) = __ccgo_fp(callbackXsqlite3_bind_blob64())
	*(*uintptr)(unsafe.Add(p, 1552)) = __ccgo_fp(callbackXsqlite3_bind_text64())
	*(*uintptr)(unsafe.Add(p, 1560)) = __ccgo_fp(callbackXsqlite3_cancel_auto_extension())
	*(*uintptr)(unsafe.Add(p, 1568)) = __ccgo_fp(callbackXsqlite3_load_extension())
	*(*uintptr)(unsafe.Add(p, 1576)) = __ccgo_fp(callbackXsqlite3_malloc64())
	*(*uintptr)(unsafe.Add(p, 1584)) = __ccgo_fp(callbackXsqlite3_msize())
	*(*uintptr)(unsafe.Add(p, 1592)) = __ccgo_fp(callbackXsqlite3_realloc64())
	*(*uintptr)(unsafe.Add(p, 1600)) = __ccgo_fp(callbackXsqlite3_reset_auto_extension())
	*(*uintptr)(unsafe.Add(p, 1608)) = __ccgo_fp(callbackXsqlite3_result_blob64())
	*(*uintptr)(unsafe.Add(p, 1616)) = __ccgo_fp(callbackXsqlite3_result_text64())
	*(*uintptr)(unsafe.Add(p, 1624)) = __ccgo_fp(callbackXsqlite3_strglob())
	*(*uintptr)(unsafe.Add(p, 1632)) = __ccgo_fp(callbackXsqlite3_value_dup())
	*(*uintptr)(unsafe.Add(p, 1640)) = __ccgo_fp(callbackXsqlite3_value_free())
	*(*uintptr)(unsafe.Add(p, 1648)) = __ccgo_fp(callbackXsqlite3_result_zeroblob64())
	*(*uintptr)(unsafe.Add(p, 1656)) = __ccgo_fp(callbackXsqlite3_bind_zeroblob64())
	*(*uintptr)(unsafe.Add(p, 1664)) = __ccgo_fp(callbackXsqlite3_value_subtype())
	*(*uintptr)(unsafe.Add(p, 1672)) = __ccgo_fp(callbackXsqlite3_result_subtype())
	*(*uintptr)(unsafe.Add(p, 1680)) = __ccgo_fp(callbackXsqlite3_status64())
	*(*uintptr)(unsafe.Add(p, 1688)) = __ccgo_fp(callbackXsqlite3_strlike())
	*(*uintptr)(unsafe.Add(p, 1696)) = __ccgo_fp(callbackXsqlite3_db_cacheflush())
	*(*uintptr)(unsafe.Add(p, 1704)) = __ccgo_fp(callbackXsqlite3_system_errno())
	*(*uintptr)(unsafe.Add(p, 1712)) = __ccgo_fp(callbackXsqlite3_trace_v2())
	*(*uintptr)(unsafe.Add(p, 1720)) = __ccgo_fp(callbackXsqlite3_expanded_sql())
	*(*uintptr)(unsafe.Add(p, 1728)) = __ccgo_fp(callbackXsqlite3_set_last_insert_rowid())
	*(*uintptr)(unsafe.Add(p, 1736)) = __ccgo_fp(callbackXsqlite3_prepare_v3())
	*(*uintptr)(unsafe.Add(p, 1744)) = __ccgo_fp(callbackXsqlite3_prepare16_v3())
	*(*uintptr)(unsafe.Add(p, 1752)) = __ccgo_fp(callbackXsqlite3_bind_pointer())
	*(*uintptr)(unsafe.Add(p, 1760)) = __ccgo_fp(callbackXsqlite3_result_pointer())
	*(*uintptr)(unsafe.Add(p, 1768)) = __ccgo_fp(callbackXsqlite3_value_pointer())
	*(*uintptr)(unsafe.Add(p, 1776)) = __ccgo_fp(callbackXsqlite3_vtab_nochange())
	*(*uintptr)(unsafe.Add(p, 1784)) = __ccgo_fp(callbackXsqlite3_value_nochange())
	*(*uintptr)(unsafe.Add(p, 1792)) = __ccgo_fp(callbackXsqlite3_vtab_collation())
	*(*uintptr)(unsafe.Add(p, 1800)) = __ccgo_fp(callbackXsqlite3_keyword_count())
	*(*uintptr)(unsafe.Add(p, 1808)) = __ccgo_fp(callbackXsqlite3_keyword_name())
	*(*uintptr)(unsafe.Add(p, 1816)) = __ccgo_fp(callbackXsqlite3_keyword_check())
	*(*uintptr)(unsafe.Add(p, 1824)) = __ccgo_fp(callbackXsqlite3_str_new())
	*(*uintptr)(unsafe.Add(p, 1832)) = __ccgo_fp(callbackXsqlite3_str_finish())
	*(*uintptr)(unsafe.Add(p, 1840)) = __ccgo_fp(callbackXsqlite3_str_appendf())
	*(*uintptr)(unsafe.Add(p, 1848)) = __ccgo_fp(callbackXsqlite3_str_vappendf())
	*(*uintptr)(unsafe.Add(p, 1856)) = __ccgo_fp(callbackXsqlite3_str_append())
	*(*uintptr)(unsafe.Add(p, 1864)) = __ccgo_fp(callbackXsqlite3_str_appendall())
	*(*uintptr)(unsafe.Add(p, 1872)) = __ccgo_fp(callbackXsqlite3_str_appendchar())
	*(*uintptr)(unsafe.Add(p, 1880)) = __ccgo_fp(callbackXsqlite3_str_reset())
	*(*uintptr)(unsafe.Add(p, 1888)) = __ccgo_fp(callbackXsqlite3_str_errcode())
	*(*uintptr)(unsafe.Add(p, 1896)) = __ccgo_fp(callbackXsqlite3_str_length())
	*(*uintptr)(unsafe.Add(p, 1904)) = __ccgo_fp(callbackXsqlite3_str_value())
	*(*uintptr)(unsafe.Add(p, 1912)) = __ccgo_fp(callbackXsqlite3_create_window_function())
	*(*uintptr)(unsafe.Add(p, 1928)) = __ccgo_fp(callbackXsqlite3_stmt_isexplain())
	*(*uintptr)(unsafe.Add(p, 1936)) = __ccgo_fp(callbackXsqlite3_value_frombind())
	*(*uintptr)(unsafe.Add(p, 1944)) = __ccgo_fp(callbackXsqlite3_drop_modules())
	*(*uintptr)(unsafe.Add(p, 1952)) = __ccgo_fp(callbackXsqlite3_hard_heap_limit64())
	*(*uintptr)(unsafe.Add(p, 1960)) = __ccgo_fp(callbackXsqlite3_uri_key())
	*(*uintptr)(unsafe.Add(p, 1968)) = __ccgo_fp(callbackXsqlite3_filename_database())
	*(*uintptr)(unsafe.Add(p, 1976)) = __ccgo_fp(callbackXsqlite3_filename_journal())
	*(*uintptr)(unsafe.Add(p, 1984)) = __ccgo_fp(callbackXsqlite3_filename_wal())
	*(*uintptr)(unsafe.Add(p, 1992)) = __ccgo_fp(callbackXsqlite3_create_filename())
	*(*uintptr)(unsafe.Add(p, 2000)) = __ccgo_fp(callbackXsqlite3_free_filename())
	*(*uintptr)(unsafe.Add(p, 2008)) = __ccgo_fp(callbackXsqlite3_database_file_object())
	*(*uintptr)(unsafe.Add(p, 2016)) = __ccgo_fp(callbackXsqlite3_txn_state())
	*(*uintptr)(unsafe.Add(p, 2024)) = __ccgo_fp(callbackXsqlite3_changes64())
	*(*uintptr)(unsafe.Add(p, 2032)) = __ccgo_fp(callbackXsqlite3_total_changes64())
	*(*uintptr)(unsafe.Add(p, 2040)) = __ccgo_fp(callbackXsqlite3_autovacuum_pages())
	*(*uintptr)(unsafe.Add(p, 2048)) = __ccgo_fp(callbackXsqlite3_error_offset())
	*(*uintptr)(unsafe.Add(p, 2056)) = __ccgo_fp(callbackXsqlite3_vtab_rhs_value())
	*(*uintptr)(unsafe.Add(p, 2064)) = __ccgo_fp(callbackXsqlite3_vtab_distinct())
	*(*uintptr)(unsafe.Add(p, 2072)) = __ccgo_fp(callbackXsqlite3_vtab_in())
	*(*uintptr)(unsafe.Add(p, 2080)) = __ccgo_fp(callbackXsqlite3_vtab_in_first())
	*(*uintptr)(unsafe.Add(p, 2088)) = __ccgo_fp(callbackXsqlite3_vtab_in_next())
	*(*uintptr)(unsafe.Add(p, 2096)) = __ccgo_fp(callbackXsqlite3_deserialize())
	*(*uintptr)(unsafe.Add(p, 2104)) = __ccgo_fp(callbackXsqlite3_serialize())
	*(*uintptr)(unsafe.Add(p, 2112)) = __ccgo_fp(callbackXsqlite3_db_name())
	*(*uintptr)(unsafe.Add(p, 2120)) = __ccgo_fp(callbackXsqlite3_value_encoding())
	*(*uintptr)(unsafe.Add(p, 2128)) = __ccgo_fp(callbackXsqlite3_is_interrupted())
	*(*uintptr)(unsafe.Add(p, 2136)) = __ccgo_fp(callbackXsqlite3_stmt_explain())
	*(*uintptr)(unsafe.Add(p, 2144)) = __ccgo_fp(callbackXsqlite3_get_clientdata())
	*(*uintptr)(unsafe.Add(p, 2152)) = __ccgo_fp(callbackXsqlite3_set_clientdata())
	*(*uintptr)(unsafe.Add(p, 2160)) = __ccgo_fp(callbackXsqlite3_setlk_timeout())
	*(*uintptr)(unsafe.Add(p, 2168)) = __ccgo_fp(callbackXsqlite3_set_errmsg())
	*(*uintptr)(unsafe.Add(p, 2176)) = __ccgo_fp(callbackXsqlite3_db_status64())
	*(*uintptr)(unsafe.Add(p, 2184)) = __ccgo_fp(callbackXsqlite3_str_truncate())
	*(*uintptr)(unsafe.Add(p, 2192)) = __ccgo_fp(callbackXsqlite3_str_free())
	*(*uintptr)(unsafe.Add(p, 2216)) = __ccgo_fp(callbackXsqlite3_incomplete())
	*(*uintptr)(unsafe.Add(p, 2224)) = __ccgo_fp(callbackXsqlite3_result_str())
}

func Init7717() {
	p := unsafe.Pointer(&_vfs_template)
	*(*uintptr)(unsafe.Add(p, 40)) = __ccgo_fp(callback_rbuVfsOpen())
	*(*uintptr)(unsafe.Add(p, 48)) = __ccgo_fp(_rbuVfsDelete)
	*(*uintptr)(unsafe.Add(p, 56)) = __ccgo_fp(_rbuVfsAccess)
	*(*uintptr)(unsafe.Add(p, 64)) = __ccgo_fp(_rbuVfsFullPathname)
	*(*uintptr)(unsafe.Add(p, 72)) = __ccgo_fp(_rbuVfsDlOpen)
	*(*uintptr)(unsafe.Add(p, 80)) = __ccgo_fp(_rbuVfsDlError)
	*(*uintptr)(unsafe.Add(p, 88)) = __ccgo_fp(_rbuVfsDlSym)
	*(*uintptr)(unsafe.Add(p, 96)) = __ccgo_fp(_rbuVfsDlClose)
	*(*uintptr)(unsafe.Add(p, 104)) = __ccgo_fp(_rbuVfsRandomness)
	*(*uintptr)(unsafe.Add(p, 112)) = __ccgo_fp(_rbuVfsSleep)
	*(*uintptr)(unsafe.Add(p, 120)) = __ccgo_fp(_rbuVfsCurrentTime)
	*(*uintptr)(unsafe.Add(p, 128)) = __ccgo_fp(_rbuVfsGetLastError)
}

func Init7718() {
	p := unsafe.Pointer(&_statGetFuncdef)
	*(*uintptr)(unsafe.Add(p, 24)) = __ccgo_fp(_statGet)
}

func Init7719() {
	p := unsafe.Pointer(&_jsonEachModule)
	*(*uintptr)(unsafe.Add(p, 16)) = __ccgo_fp(_jsonEachConnect)
	*(*uintptr)(unsafe.Add(p, 24)) = __ccgo_fp(_jsonEachBestIndex)
	*(*uintptr)(unsafe.Add(p, 32)) = __ccgo_fp(_jsonEachDisconnect)
	*(*uintptr)(unsafe.Add(p, 48)) = __ccgo_fp(_jsonEachOpen)
	*(*uintptr)(unsafe.Add(p, 56)) = __ccgo_fp(_jsonEachClose)
	*(*uintptr)(unsafe.Add(p, 64)) = __ccgo_fp(_jsonEachFilter)
	*(*uintptr)(unsafe.Add(p, 72)) = __ccgo_fp(_jsonEachNext)
	*(*uintptr)(unsafe.Add(p, 80)) = __ccgo_fp(_jsonEachEof)
	*(*uintptr)(unsafe.Add(p, 88)) = __ccgo_fp(_jsonEachColumn)
	*(*uintptr)(unsafe.Add(p, 96)) = __ccgo_fp(_jsonEachRowid)
}

func Init7720() {
	p := unsafe.Pointer(&_memdb_vfs)
	*(*uintptr)(unsafe.Add(p, 40)) = __ccgo_fp(_memdbOpen)
	*(*uintptr)(unsafe.Add(p, 56)) = __ccgo_fp(_memdbAccess)
	*(*uintptr)(unsafe.Add(p, 64)) = __ccgo_fp(_memdbFullPathname)
	*(*uintptr)(unsafe.Add(p, 72)) = __ccgo_fp(_memdbDlOpen)
	*(*uintptr)(unsafe.Add(p, 80)) = __ccgo_fp(_memdbDlError)
	*(*uintptr)(unsafe.Add(p, 88)) = __ccgo_fp(_memdbDlSym)
	*(*uintptr)(unsafe.Add(p, 96)) = __ccgo_fp(_memdbDlClose)
	*(*uintptr)(unsafe.Add(p, 104)) = __ccgo_fp(_memdbRandomness)
	*(*uintptr)(unsafe.Add(p, 112)) = __ccgo_fp(_memdbSleep)
	*(*uintptr)(unsafe.Add(p, 128)) = __ccgo_fp(_memdbGetLastError)
	*(*uintptr)(unsafe.Add(p, 136)) = __ccgo_fp(_memdbCurrentTimeInt64)
}

func Init7721() {
	p := unsafe.Pointer(&_aBuiltinFunc)
	*(*uintptr)(unsafe.Add(p, 24)) = __ccgo_fp(_versionFunc)
	*(*uintptr)(unsafe.Add(p, 96)) = __ccgo_fp(_versionFunc)
	*(*uintptr)(unsafe.Add(p, 168)) = __ccgo_fp(_versionFunc)
	*(*uintptr)(unsafe.Add(p, 240)) = __ccgo_fp(_versionFunc)
	*(*uintptr)(unsafe.Add(p, 312)) = __ccgo_fp(_soundexFunc)
	*(*uintptr)(unsafe.Add(p, 384)) = __ccgo_fp(_loadExt)
	*(*uintptr)(unsafe.Add(p, 456)) = __ccgo_fp(_loadExt)
	*(*uintptr)(unsafe.Add(p, 528)) = __ccgo_fp(_compileoptionusedFunc)
	*(*uintptr)(unsafe.Add(p, 600)) = __ccgo_fp(_compileoptiongetFunc)
	*(*uintptr)(unsafe.Add(p, 672)) = __ccgo_fp(_versionFunc)
	*(*uintptr)(unsafe.Add(p, 744)) = __ccgo_fp(_versionFunc)
	*(*uintptr)(unsafe.Add(p, 816)) = __ccgo_fp(_versionFunc)
	*(*uintptr)(unsafe.Add(p, 888)) = __ccgo_fp(_versionFunc)
	*(*uintptr)(unsafe.Add(p, 960)) = __ccgo_fp(_trimFunc)
	*(*uintptr)(unsafe.Add(p, 1032)) = __ccgo_fp(_trimFunc)
	*(*uintptr)(unsafe.Add(p, 1104)) = __ccgo_fp(_trimFunc)
	*(*uintptr)(unsafe.Add(p, 1176)) = __ccgo_fp(_trimFunc)
	*(*uintptr)(unsafe.Add(p, 1248)) = __ccgo_fp(_trimFunc)
	*(*uintptr)(unsafe.Add(p, 1320)) = __ccgo_fp(_trimFunc)
	*(*uintptr)(unsafe.Add(p, 1392)) = __ccgo_fp(_minmaxFunc)
	*(*uintptr)(unsafe.Add(p, 1464)) = __ccgo_fp(_minmaxStep)
	*(*uintptr)(unsafe.Add(p, 1472)) = __ccgo_fp(_minMaxFinalize)
	*(*uintptr)(unsafe.Add(p, 1480)) = __ccgo_fp(_minMaxValue)
	*(*uintptr)(unsafe.Add(p, 1536)) = __ccgo_fp(_minmaxFunc)
	*(*uintptr)(unsafe.Add(p, 1608)) = __ccgo_fp(_minmaxStep)
	*(*uintptr)(unsafe.Add(p, 1616)) = __ccgo_fp(_minMaxFinalize)
	*(*uintptr)(unsafe.Add(p, 1624)) = __ccgo_fp(_minMaxValue)
	*(*uintptr)(unsafe.Add(p, 1680)) = __ccgo_fp(_typeofFunc)
	*(*uintptr)(unsafe.Add(p, 1752)) = __ccgo_fp(_subtypeFunc)
	*(*uintptr)(unsafe.Add(p, 1824)) = __ccgo_fp(_lengthFunc)
	*(*uintptr)(unsafe.Add(p, 1896)) = __ccgo_fp(_bytelengthFunc)
	*(*uintptr)(unsafe.Add(p, 1968)) = __ccgo_fp(_instrFunc)
	*(*uintptr)(unsafe.Add(p, 2040)) = __ccgo_fp(_printfFunc)
	*(*uintptr)(unsafe.Add(p, 2112)) = __ccgo_fp(_printfFunc)
	*(*uintptr)(unsafe.Add(p, 2184)) = __ccgo_fp(_unicodeFunc)
	*(*uintptr)(unsafe.Add(p, 2256)) = __ccgo_fp(_charFunc)
	*(*uintptr)(unsafe.Add(p, 2328)) = __ccgo_fp(_absFunc)
	*(*uintptr)(unsafe.Add(p, 2400)) = __ccgo_fp(_roundFunc)
	*(*uintptr)(unsafe.Add(p, 2472)) = __ccgo_fp(_roundFunc)
	*(*uintptr)(unsafe.Add(p, 2544)) = __ccgo_fp(_upperFunc)
	*(*uintptr)(unsafe.Add(p, 2616)) = __ccgo_fp(_lowerFunc)
	*(*uintptr)(unsafe.Add(p, 2688)) = __ccgo_fp(_hexFunc)
	*(*uintptr)(unsafe.Add(p, 2760)) = __ccgo_fp(_unhexFunc)
	*(*uintptr)(unsafe.Add(p, 2832)) = __ccgo_fp(_unhexFunc)
	*(*uintptr)(unsafe.Add(p, 2904)) = __ccgo_fp(_concatFunc)
	*(*uintptr)(unsafe.Add(p, 2976)) = __ccgo_fp(_concatwsFunc)
	*(*uintptr)(unsafe.Add(p, 3048)) = __ccgo_fp(_versionFunc)
	*(*uintptr)(unsafe.Add(p, 3120)) = __ccgo_fp(_randomFunc)
	*(*uintptr)(unsafe.Add(p, 3192)) = __ccgo_fp(_randomBlob)
	*(*uintptr)(unsafe.Add(p, 3264)) = __ccgo_fp(_nullifFunc)
	*(*uintptr)(unsafe.Add(p, 3336)) = __ccgo_fp(_versionFunc)
	*(*uintptr)(unsafe.Add(p, 3408)) = __ccgo_fp(_sourceidFunc)
	*(*uintptr)(unsafe.Add(p, 3480)) = __ccgo_fp(_errlogFunc)
	*(*uintptr)(unsafe.Add(p, 3552)) = __ccgo_fp(_unistrFunc)
	*(*uintptr)(unsafe.Add(p, 3624)) = __ccgo_fp(_quoteFunc)
	*(*uintptr)(unsafe.Add(p, 3696)) = __ccgo_fp(_quoteFunc)
	*(*uintptr)(unsafe.Add(p, 3768)) = __ccgo_fp(_last_insert_rowid)
	*(*uintptr)(unsafe.Add(p, 3840)) = __ccgo_fp(_changes)
	*(*uintptr)(unsafe.Add(p, 3912)) = __ccgo_fp(_total_changes)
	*(*uintptr)(unsafe.Add(p, 3984)) = __ccgo_fp(_replaceFunc)
	*(*uintptr)(unsafe.Add(p, 4056)) = __ccgo_fp(_zeroblobFunc)
	*(*uintptr)(unsafe.Add(p, 4128)) = __ccgo_fp(_substrFunc)
	*(*uintptr)(unsafe.Add(p, 4200)) = __ccgo_fp(_substrFunc)
	*(*uintptr)(unsafe.Add(p, 4272)) = __ccgo_fp(_substrFunc)
	*(*uintptr)(unsafe.Add(p, 4344)) = __ccgo_fp(_substrFunc)
	*(*uintptr)(unsafe.Add(p, 4416)) = __ccgo_fp(_sumStep)
	*(*uintptr)(unsafe.Add(p, 4424)) = __ccgo_fp(_sumFinalize)
	*(*uintptr)(unsafe.Add(p, 4432)) = __ccgo_fp(_sumFinalize)
	*(*uintptr)(unsafe.Add(p, 4440)) = __ccgo_fp(_sumInverse)
	*(*uintptr)(unsafe.Add(p, 4488)) = __ccgo_fp(_sumStep)
	*(*uintptr)(unsafe.Add(p, 4496)) = __ccgo_fp(_totalFinalize)
	*(*uintptr)(unsafe.Add(p, 4504)) = __ccgo_fp(_totalFinalize)
	*(*uintptr)(unsafe.Add(p, 4512)) = __ccgo_fp(_sumInverse)
	*(*uintptr)(unsafe.Add(p, 4560)) = __ccgo_fp(_sumStep)
	*(*uintptr)(unsafe.Add(p, 4568)) = __ccgo_fp(_avgFinalize)
	*(*uintptr)(unsafe.Add(p, 4576)) = __ccgo_fp(_avgFinalize)
	*(*uintptr)(unsafe.Add(p, 4584)) = __ccgo_fp(_sumInverse)
	*(*uintptr)(unsafe.Add(p, 4632)) = __ccgo_fp(_countStep)
	*(*uintptr)(unsafe.Add(p, 4640)) = __ccgo_fp(_countFinalize)
	*(*uintptr)(unsafe.Add(p, 4648)) = __ccgo_fp(_countFinalize)
	*(*uintptr)(unsafe.Add(p, 4656)) = __ccgo_fp(_countInverse)
	*(*uintptr)(unsafe.Add(p, 4704)) = __ccgo_fp(_countStep)
	*(*uintptr)(unsafe.Add(p, 4712)) = __ccgo_fp(_countFinalize)
	*(*uintptr)(unsafe.Add(p, 4720)) = __ccgo_fp(_countFinalize)
	*(*uintptr)(unsafe.Add(p, 4728)) = __ccgo_fp(_countInverse)
	*(*uintptr)(unsafe.Add(p, 4776)) = __ccgo_fp(_groupConcatStep)
	*(*uintptr)(unsafe.Add(p, 4784)) = __ccgo_fp(_groupConcatFinalize)
	*(*uintptr)(unsafe.Add(p, 4792)) = __ccgo_fp(_groupConcatValue)
	*(*uintptr)(unsafe.Add(p, 4800)) = __ccgo_fp(_groupConcatInverse)
	*(*uintptr)(unsafe.Add(p, 4848)) = __ccgo_fp(_groupConcatStep)
	*(*uintptr)(unsafe.Add(p, 4856)) = __ccgo_fp(_groupConcatFinalize)
	*(*uintptr)(unsafe.Add(p, 4864)) = __ccgo_fp(_groupConcatValue)
	*(*uintptr)(unsafe.Add(p, 4872)) = __ccgo_fp(_groupConcatInverse)
	*(*uintptr)(unsafe.Add(p, 4920)) = __ccgo_fp(_groupConcatStep)
	*(*uintptr)(unsafe.Add(p, 4928)) = __ccgo_fp(_groupConcatFinalize)
	*(*uintptr)(unsafe.Add(p, 4936)) = __ccgo_fp(_groupConcatValue)
	*(*uintptr)(unsafe.Add(p, 4944)) = __ccgo_fp(_groupConcatInverse)
	*(*uintptr)(unsafe.Add(p, 4992)) = __ccgo_fp(callback_likeFunc())
	*(*uintptr)(unsafe.Add(p, 5064)) = __ccgo_fp(callback_likeFunc())
	*(*uintptr)(unsafe.Add(p, 5136)) = __ccgo_fp(callback_likeFunc())
	*(*uintptr)(unsafe.Add(p, 5192)) = __ccgo_fp(_xCeil)
	*(*uintptr)(unsafe.Add(p, 5208)) = __ccgo_fp(_ceilingFunc)
	*(*uintptr)(unsafe.Add(p, 5264)) = __ccgo_fp(_xCeil)
	*(*uintptr)(unsafe.Add(p, 5280)) = __ccgo_fp(_ceilingFunc)
	*(*uintptr)(unsafe.Add(p, 5336)) = __ccgo_fp(_xFloor)
	*(*uintptr)(unsafe.Add(p, 5352)) = __ccgo_fp(_ceilingFunc)
	*(*uintptr)(unsafe.Add(p, 5408)) = __ccgo_fp(libc.Xtrunc)
	*(*uintptr)(unsafe.Add(p, 5424)) = __ccgo_fp(_ceilingFunc)
	*(*uintptr)(unsafe.Add(p, 5496)) = __ccgo_fp(_logFunc)
	*(*uintptr)(unsafe.Add(p, 5568)) = __ccgo_fp(_logFunc)
	*(*uintptr)(unsafe.Add(p, 5640)) = __ccgo_fp(_logFunc)
	*(*uintptr)(unsafe.Add(p, 5712)) = __ccgo_fp(_logFunc)
	*(*uintptr)(unsafe.Add(p, 5784)) = __ccgo_fp(_logFunc)
	*(*uintptr)(unsafe.Add(p, 5840)) = __ccgo_fp(libc.Xexp)
	*(*uintptr)(unsafe.Add(p, 5856)) = __ccgo_fp(_math1Func)
	*(*uintptr)(unsafe.Add(p, 5912)) = __ccgo_fp(libc.Xpow)
	*(*uintptr)(unsafe.Add(p, 5928)) = __ccgo_fp(_math2Func)
	*(*uintptr)(unsafe.Add(p, 5984)) = __ccgo_fp(libc.Xpow)
	*(*uintptr)(unsafe.Add(p, 6000)) = __ccgo_fp(_math2Func)
	*(*uintptr)(unsafe.Add(p, 6056)) = __ccgo_fp(libc.Xfmod)
	*(*uintptr)(unsafe.Add(p, 6072)) = __ccgo_fp(_math2Func)
	*(*uintptr)(unsafe.Add(p, 6128)) = __ccgo_fp(libc.Xacos)
	*(*uintptr)(unsafe.Add(p, 6144)) = __ccgo_fp(_math1Func)
	*(*uintptr)(unsafe.Add(p, 6200)) = __ccgo_fp(libc.Xasin)
	*(*uintptr)(unsafe.Add(p, 6216)) = __ccgo_fp(_math1Func)
	*(*uintptr)(unsafe.Add(p, 6272)) = __ccgo_fp(libc.Xatan)
	*(*uintptr)(unsafe.Add(p, 6288)) = __ccgo_fp(_math1Func)
	*(*uintptr)(unsafe.Add(p, 6344)) = __ccgo_fp(libc.Xatan2)
	*(*uintptr)(unsafe.Add(p, 6360)) = __ccgo_fp(_math2Func)
	*(*uintptr)(unsafe.Add(p, 6416)) = __ccgo_fp(libc.Xcos)
	*(*uintptr)(unsafe.Add(p, 6432)) = __ccgo_fp(_math1Func)
	*(*uintptr)(unsafe.Add(p, 6488)) = __ccgo_fp(libc.Xsin)
	*(*uintptr)(unsafe.Add(p, 6504)) = __ccgo_fp(_math1Func)
	*(*uintptr)(unsafe.Add(p, 6560)) = __ccgo_fp(libc.Xtan)
	*(*uintptr)(unsafe.Add(p, 6576)) = __ccgo_fp(_math1Func)
	*(*uintptr)(unsafe.Add(p, 6632)) = __ccgo_fp(libc.Xcosh)
	*(*uintptr)(unsafe.Add(p, 6648)) = __ccgo_fp(_math1Func)
	*(*uintptr)(unsafe.Add(p, 6704)) = __ccgo_fp(libc.Xsinh)
	*(*uintptr)(unsafe.Add(p, 6720)) = __ccgo_fp(_math1Func)
	*(*uintptr)(unsafe.Add(p, 6776)) = __ccgo_fp(libc.Xtanh)
	*(*uintptr)(unsafe.Add(p, 6792)) = __ccgo_fp(_math1Func)
	*(*uintptr)(unsafe.Add(p, 6848)) = __ccgo_fp(libc.Xacosh)
	*(*uintptr)(unsafe.Add(p, 6864)) = __ccgo_fp(_math1Func)
	*(*uintptr)(unsafe.Add(p, 6920)) = __ccgo_fp(libc.Xasinh)
	*(*uintptr)(unsafe.Add(p, 6936)) = __ccgo_fp(_math1Func)
	*(*uintptr)(unsafe.Add(p, 6992)) = __ccgo_fp(libc.Xatanh)
	*(*uintptr)(unsafe.Add(p, 7008)) = __ccgo_fp(_math1Func)
	*(*uintptr)(unsafe.Add(p, 7064)) = __ccgo_fp(libc.Xsqrt)
	*(*uintptr)(unsafe.Add(p, 7080)) = __ccgo_fp(_math1Func)
	*(*uintptr)(unsafe.Add(p, 7136)) = __ccgo_fp(_degToRad)
	*(*uintptr)(unsafe.Add(p, 7152)) = __ccgo_fp(_math1Func)
	*(*uintptr)(unsafe.Add(p, 7208)) = __ccgo_fp(_radToDeg)
	*(*uintptr)(unsafe.Add(p, 7224)) = __ccgo_fp(_math1Func)
	*(*uintptr)(unsafe.Add(p, 7296)) = __ccgo_fp(_piFunc)
	*(*uintptr)(unsafe.Add(p, 7368)) = __ccgo_fp(_signFunc)
	*(*uintptr)(unsafe.Add(p, 7440)) = __ccgo_fp(_versionFunc)
	*(*uintptr)(unsafe.Add(p, 7512)) = __ccgo_fp(_versionFunc)
	*(*uintptr)(unsafe.Add(p, 7584)) = __ccgo_fp(_versionFunc)
}

func Init7722() {
	p := unsafe.Pointer(&_fts5Mod)
	*(*uintptr)(unsafe.Add(p, 8)) = __ccgo_fp(_fts5CreateMethod)
	*(*uintptr)(unsafe.Add(p, 16)) = __ccgo_fp(_fts5ConnectMethod)
	*(*uintptr)(unsafe.Add(p, 24)) = __ccgo_fp(_fts5BestIndexMethod)
	*(*uintptr)(unsafe.Add(p, 32)) = __ccgo_fp(_fts5DisconnectMethod)
	*(*uintptr)(unsafe.Add(p, 40)) = __ccgo_fp(_fts5DestroyMethod)
	*(*uintptr)(unsafe.Add(p, 48)) = __ccgo_fp(_fts5OpenMethod)
	*(*uintptr)(unsafe.Add(p, 56)) = __ccgo_fp(_fts5CloseMethod)
	*(*uintptr)(unsafe.Add(p, 64)) = __ccgo_fp(_fts5FilterMethod)
	*(*uintptr)(unsafe.Add(p, 72)) = __ccgo_fp(_fts5NextMethod)
	*(*uintptr)(unsafe.Add(p, 80)) = __ccgo_fp(_fts5EofMethod)
	*(*uintptr)(unsafe.Add(p, 88)) = __ccgo_fp(_fts5ColumnMethod)
	*(*uintptr)(unsafe.Add(p, 96)) = __ccgo_fp(_fts5RowidMethod)
	*(*uintptr)(unsafe.Add(p, 104)) = __ccgo_fp(_fts5UpdateMethod)
	*(*uintptr)(unsafe.Add(p, 112)) = __ccgo_fp(_fts5BeginMethod)
	*(*uintptr)(unsafe.Add(p, 120)) = __ccgo_fp(_fts5SyncMethod)
	*(*uintptr)(unsafe.Add(p, 128)) = __ccgo_fp(_fts5CommitMethod)
	*(*uintptr)(unsafe.Add(p, 136)) = __ccgo_fp(_fts5RollbackMethod)
	*(*uintptr)(unsafe.Add(p, 144)) = __ccgo_fp(_fts5FindFunctionMethod)
	*(*uintptr)(unsafe.Add(p, 152)) = __ccgo_fp(_fts5RenameMethod)
	*(*uintptr)(unsafe.Add(p, 160)) = __ccgo_fp(_fts5SavepointMethod)
	*(*uintptr)(unsafe.Add(p, 168)) = __ccgo_fp(_fts5ReleaseMethod)
	*(*uintptr)(unsafe.Add(p, 176)) = __ccgo_fp(_fts5RollbackToMethod)
	*(*uintptr)(unsafe.Add(p, 184)) = __ccgo_fp(_fts5ShadowName)
	*(*uintptr)(unsafe.Add(p, 192)) = __ccgo_fp(_fts5IntegrityMethod)
}

func Init7723() {
	p := unsafe.Pointer(&_rbuvfs_io_methods1)
	*(*uintptr)(unsafe.Add(p, 8)) = __ccgo_fp(_rbuVfsClose)
	*(*uintptr)(unsafe.Add(p, 16)) = __ccgo_fp(_rbuVfsRead)
	*(*uintptr)(unsafe.Add(p, 24)) = __ccgo_fp(_rbuVfsWrite)
	*(*uintptr)(unsafe.Add(p, 32)) = __ccgo_fp(_rbuVfsTruncate)
	*(*uintptr)(unsafe.Add(p, 40)) = __ccgo_fp(_rbuVfsSync)
	*(*uintptr)(unsafe.Add(p, 48)) = __ccgo_fp(_rbuVfsFileSize)
	*(*uintptr)(unsafe.Add(p, 56)) = __ccgo_fp(_rbuVfsLock)
	*(*uintptr)(unsafe.Add(p, 64)) = __ccgo_fp(_rbuVfsUnlock)
	*(*uintptr)(unsafe.Add(p, 72)) = __ccgo_fp(_rbuVfsCheckReservedLock)
	*(*uintptr)(unsafe.Add(p, 80)) = __ccgo_fp(_rbuVfsFileControl)
	*(*uintptr)(unsafe.Add(p, 88)) = __ccgo_fp(_rbuVfsSectorSize)
	*(*uintptr)(unsafe.Add(p, 96)) = __ccgo_fp(_rbuVfsDeviceCharacteristics)
}

func Init7724() {
	p := unsafe.Pointer(&_rbuvfs_io_methods)
	*(*uintptr)(unsafe.Add(p, 8)) = __ccgo_fp(_rbuVfsClose)
	*(*uintptr)(unsafe.Add(p, 16)) = __ccgo_fp(_rbuVfsRead)
	*(*uintptr)(unsafe.Add(p, 24)) = __ccgo_fp(_rbuVfsWrite)
	*(*uintptr)(unsafe.Add(p, 32)) = __ccgo_fp(_rbuVfsTruncate)
	*(*uintptr)(unsafe.Add(p, 40)) = __ccgo_fp(_rbuVfsSync)
	*(*uintptr)(unsafe.Add(p, 48)) = __ccgo_fp(_rbuVfsFileSize)
	*(*uintptr)(unsafe.Add(p, 56)) = __ccgo_fp(_rbuVfsLock)
	*(*uintptr)(unsafe.Add(p, 64)) = __ccgo_fp(_rbuVfsUnlock)
	*(*uintptr)(unsafe.Add(p, 72)) = __ccgo_fp(_rbuVfsCheckReservedLock)
	*(*uintptr)(unsafe.Add(p, 80)) = __ccgo_fp(_rbuVfsFileControl)
	*(*uintptr)(unsafe.Add(p, 88)) = __ccgo_fp(_rbuVfsSectorSize)
	*(*uintptr)(unsafe.Add(p, 96)) = __ccgo_fp(_rbuVfsDeviceCharacteristics)
	*(*uintptr)(unsafe.Add(p, 104)) = __ccgo_fp(_rbuVfsShmMap)
	*(*uintptr)(unsafe.Add(p, 112)) = __ccgo_fp(_rbuVfsShmLock)
	*(*uintptr)(unsafe.Add(p, 120)) = __ccgo_fp(_rbuVfsShmBarrier)
	*(*uintptr)(unsafe.Add(p, 128)) = __ccgo_fp(_rbuVfsShmUnmap)
}

func Init7725() {
	p := unsafe.Pointer(&_aWindowFuncs)
	*(*uintptr)(unsafe.Add(p, 24)) = __ccgo_fp(_row_numberStepFunc)
	*(*uintptr)(unsafe.Add(p, 32)) = __ccgo_fp(_row_numberValueFunc)
	*(*uintptr)(unsafe.Add(p, 40)) = __ccgo_fp(_row_numberValueFunc)
	*(*uintptr)(unsafe.Add(p, 48)) = __ccgo_fp(callback_noopStepFunc())
	*(*uintptr)(unsafe.Add(p, 96)) = __ccgo_fp(_dense_rankStepFunc)
	*(*uintptr)(unsafe.Add(p, 104)) = __ccgo_fp(_dense_rankValueFunc)
	*(*uintptr)(unsafe.Add(p, 112)) = __ccgo_fp(_dense_rankValueFunc)
	*(*uintptr)(unsafe.Add(p, 120)) = __ccgo_fp(callback_noopStepFunc())
	*(*uintptr)(unsafe.Add(p, 168)) = __ccgo_fp(_rankStepFunc)
	*(*uintptr)(unsafe.Add(p, 176)) = __ccgo_fp(_rankValueFunc)
	*(*uintptr)(unsafe.Add(p, 184)) = __ccgo_fp(_rankValueFunc)
	*(*uintptr)(unsafe.Add(p, 192)) = __ccgo_fp(callback_noopStepFunc())
	*(*uintptr)(unsafe.Add(p, 240)) = __ccgo_fp(_percent_rankStepFunc)
	*(*uintptr)(unsafe.Add(p, 248)) = __ccgo_fp(_percent_rankValueFunc)
	*(*uintptr)(unsafe.Add(p, 256)) = __ccgo_fp(_percent_rankValueFunc)
	*(*uintptr)(unsafe.Add(p, 264)) = __ccgo_fp(_percent_rankInvFunc)
	*(*uintptr)(unsafe.Add(p, 312)) = __ccgo_fp(_cume_distStepFunc)
	*(*uintptr)(unsafe.Add(p, 320)) = __ccgo_fp(_cume_distValueFunc)
	*(*uintptr)(unsafe.Add(p, 328)) = __ccgo_fp(_cume_distValueFunc)
	*(*uintptr)(unsafe.Add(p, 336)) = __ccgo_fp(_cume_distInvFunc)
	*(*uintptr)(unsafe.Add(p, 384)) = __ccgo_fp(_ntileStepFunc)
	*(*uintptr)(unsafe.Add(p, 392)) = __ccgo_fp(_ntileValueFunc)
	*(*uintptr)(unsafe.Add(p, 400)) = __ccgo_fp(_ntileValueFunc)
	*(*uintptr)(unsafe.Add(p, 408)) = __ccgo_fp(_ntileInvFunc)
	*(*uintptr)(unsafe.Add(p, 456)) = __ccgo_fp(_last_valueStepFunc)
	*(*uintptr)(unsafe.Add(p, 464)) = __ccgo_fp(_last_valueFinalizeFunc)
	*(*uintptr)(unsafe.Add(p, 472)) = __ccgo_fp(_last_valueValueFunc)
	*(*uintptr)(unsafe.Add(p, 480)) = __ccgo_fp(_last_valueInvFunc)
	*(*uintptr)(unsafe.Add(p, 528)) = __ccgo_fp(_nth_valueStepFunc)
	*(*uintptr)(unsafe.Add(p, 536)) = __ccgo_fp(_nth_valueFinalizeFunc)
	*(*uintptr)(unsafe.Add(p, 544)) = __ccgo_fp(_noopValueFunc)
	*(*uintptr)(unsafe.Add(p, 552)) = __ccgo_fp(callback_noopStepFunc())
	*(*uintptr)(unsafe.Add(p, 600)) = __ccgo_fp(_first_valueStepFunc)
	*(*uintptr)(unsafe.Add(p, 608)) = __ccgo_fp(_first_valueFinalizeFunc)
	*(*uintptr)(unsafe.Add(p, 616)) = __ccgo_fp(_noopValueFunc)
	*(*uintptr)(unsafe.Add(p, 624)) = __ccgo_fp(callback_noopStepFunc())
	*(*uintptr)(unsafe.Add(p, 672)) = __ccgo_fp(callback_noopStepFunc())
	*(*uintptr)(unsafe.Add(p, 680)) = __ccgo_fp(_noopValueFunc)
	*(*uintptr)(unsafe.Add(p, 688)) = __ccgo_fp(_noopValueFunc)
	*(*uintptr)(unsafe.Add(p, 696)) = __ccgo_fp(callback_noopStepFunc())
	*(*uintptr)(unsafe.Add(p, 744)) = __ccgo_fp(callback_noopStepFunc())
	*(*uintptr)(unsafe.Add(p, 752)) = __ccgo_fp(_noopValueFunc)
	*(*uintptr)(unsafe.Add(p, 760)) = __ccgo_fp(_noopValueFunc)
	*(*uintptr)(unsafe.Add(p, 768)) = __ccgo_fp(callback_noopStepFunc())
	*(*uintptr)(unsafe.Add(p, 816)) = __ccgo_fp(callback_noopStepFunc())
	*(*uintptr)(unsafe.Add(p, 824)) = __ccgo_fp(_noopValueFunc)
	*(*uintptr)(unsafe.Add(p, 832)) = __ccgo_fp(_noopValueFunc)
	*(*uintptr)(unsafe.Add(p, 840)) = __ccgo_fp(callback_noopStepFunc())
	*(*uintptr)(unsafe.Add(p, 888)) = __ccgo_fp(callback_noopStepFunc())
	*(*uintptr)(unsafe.Add(p, 896)) = __ccgo_fp(_noopValueFunc)
	*(*uintptr)(unsafe.Add(p, 904)) = __ccgo_fp(_noopValueFunc)
	*(*uintptr)(unsafe.Add(p, 912)) = __ccgo_fp(callback_noopStepFunc())
	*(*uintptr)(unsafe.Add(p, 960)) = __ccgo_fp(callback_noopStepFunc())
	*(*uintptr)(unsafe.Add(p, 968)) = __ccgo_fp(_noopValueFunc)
	*(*uintptr)(unsafe.Add(p, 976)) = __ccgo_fp(_noopValueFunc)
	*(*uintptr)(unsafe.Add(p, 984)) = __ccgo_fp(callback_noopStepFunc())
	*(*uintptr)(unsafe.Add(p, 1032)) = __ccgo_fp(callback_noopStepFunc())
	*(*uintptr)(unsafe.Add(p, 1040)) = __ccgo_fp(_noopValueFunc)
	*(*uintptr)(unsafe.Add(p, 1048)) = __ccgo_fp(_noopValueFunc)
	*(*uintptr)(unsafe.Add(p, 1056)) = __ccgo_fp(callback_noopStepFunc())
}

func Init7726() {
	p := unsafe.Pointer(&_rtreeModule)
	*(*uintptr)(unsafe.Add(p, 8)) = __ccgo_fp(_rtreeCreate)
	*(*uintptr)(unsafe.Add(p, 16)) = __ccgo_fp(_rtreeConnect)
	*(*uintptr)(unsafe.Add(p, 24)) = __ccgo_fp(_rtreeBestIndex)
	*(*uintptr)(unsafe.Add(p, 32)) = __ccgo_fp(_rtreeDisconnect)
	*(*uintptr)(unsafe.Add(p, 40)) = __ccgo_fp(_rtreeDestroy)
	*(*uintptr)(unsafe.Add(p, 48)) = __ccgo_fp(_rtreeOpen)
	*(*uintptr)(unsafe.Add(p, 56)) = __ccgo_fp(_rtreeClose)
	*(*uintptr)(unsafe.Add(p, 64)) = __ccgo_fp(_rtreeFilter)
	*(*uintptr)(unsafe.Add(p, 72)) = __ccgo_fp(_rtreeNext)
	*(*uintptr)(unsafe.Add(p, 80)) = __ccgo_fp(_rtreeEof)
	*(*uintptr)(unsafe.Add(p, 88)) = __ccgo_fp(_rtreeColumn)
	*(*uintptr)(unsafe.Add(p, 96)) = __ccgo_fp(_rtreeRowid)
	*(*uintptr)(unsafe.Add(p, 104)) = __ccgo_fp(_rtreeUpdate)
	*(*uintptr)(unsafe.Add(p, 112)) = __ccgo_fp(_rtreeBeginTransaction)
	*(*uintptr)(unsafe.Add(p, 120)) = __ccgo_fp(_rtreeEndTransaction)
	*(*uintptr)(unsafe.Add(p, 128)) = __ccgo_fp(_rtreeEndTransaction)
	*(*uintptr)(unsafe.Add(p, 136)) = __ccgo_fp(_rtreeRollback)
	*(*uintptr)(unsafe.Add(p, 152)) = __ccgo_fp(_rtreeRename)
	*(*uintptr)(unsafe.Add(p, 160)) = __ccgo_fp(_rtreeSavepoint)
	*(*uintptr)(unsafe.Add(p, 184)) = __ccgo_fp(_rtreeShadowName)
	*(*uintptr)(unsafe.Add(p, 192)) = __ccgo_fp(_rtreeIntegrity)
}

func Init7727() {
	p := unsafe.Pointer(&_MemJournalMethods)
	*(*uintptr)(unsafe.Add(p, 8)) = __ccgo_fp(_memjrnlClose)
	*(*uintptr)(unsafe.Add(p, 16)) = __ccgo_fp(_memjrnlRead)
	*(*uintptr)(unsafe.Add(p, 24)) = __ccgo_fp(_memjrnlWrite)
	*(*uintptr)(unsafe.Add(p, 32)) = __ccgo_fp(_memjrnlTruncate)
	*(*uintptr)(unsafe.Add(p, 40)) = __ccgo_fp(_memjrnlSync)
	*(*uintptr)(unsafe.Add(p, 48)) = __ccgo_fp(_memjrnlFileSize)
}

func Init7728() {
	p := unsafe.Pointer(&_defaultMethods1)
	*(*uintptr)(unsafe.Add(p, 16)) = __ccgo_fp(_pcache1Init)
	*(*uintptr)(unsafe.Add(p, 24)) = __ccgo_fp(_pcache1Shutdown)
	*(*uintptr)(unsafe.Add(p, 32)) = __ccgo_fp(_pcache1Create)
	*(*uintptr)(unsafe.Add(p, 40)) = __ccgo_fp(_pcache1Cachesize)
	*(*uintptr)(unsafe.Add(p, 48)) = __ccgo_fp(_pcache1Pagecount)
	*(*uintptr)(unsafe.Add(p, 56)) = __ccgo_fp(_pcache1Fetch)
	*(*uintptr)(unsafe.Add(p, 64)) = __ccgo_fp(_pcache1Unpin)
	*(*uintptr)(unsafe.Add(p, 72)) = __ccgo_fp(_pcache1Rekey)
	*(*uintptr)(unsafe.Add(p, 80)) = __ccgo_fp(_pcache1Truncate)
	*(*uintptr)(unsafe.Add(p, 88)) = __ccgo_fp(_pcache1Destroy)
	*(*uintptr)(unsafe.Add(p, 96)) = __ccgo_fp(_pcache1Shrink)
}

func Init7729() {
	p := unsafe.Pointer(&_dbstat_module)
	*(*uintptr)(unsafe.Add(p, 8)) = __ccgo_fp(_statConnect)
	*(*uintptr)(unsafe.Add(p, 16)) = __ccgo_fp(_statConnect)
	*(*uintptr)(unsafe.Add(p, 24)) = __ccgo_fp(_statBestIndex)
	*(*uintptr)(unsafe.Add(p, 32)) = __ccgo_fp(_statDisconnect)
	*(*uintptr)(unsafe.Add(p, 40)) = __ccgo_fp(_statDisconnect)
	*(*uintptr)(unsafe.Add(p, 48)) = __ccgo_fp(_statOpen)
	*(*uintptr)(unsafe.Add(p, 56)) = __ccgo_fp(_statClose)
	*(*uintptr)(unsafe.Add(p, 64)) = __ccgo_fp(_statFilter)
	*(*uintptr)(unsafe.Add(p, 72)) = __ccgo_fp(_statNext)
	*(*uintptr)(unsafe.Add(p, 80)) = __ccgo_fp(_statEof)
	*(*uintptr)(unsafe.Add(p, 88)) = __ccgo_fp(_statColumn)
	*(*uintptr)(unsafe.Add(p, 96)) = __ccgo_fp(_statRowid)
}

func Init7730() {
	p := unsafe.Pointer(&_aDateTimeFuncs)
	*(*uintptr)(unsafe.Add(p, 24)) = __ccgo_fp(_juliandayFunc)
	*(*uintptr)(unsafe.Add(p, 96)) = __ccgo_fp(_unixepochFunc)
	*(*uintptr)(unsafe.Add(p, 168)) = __ccgo_fp(_dateFunc)
	*(*uintptr)(unsafe.Add(p, 240)) = __ccgo_fp(_timeFunc)
	*(*uintptr)(unsafe.Add(p, 312)) = __ccgo_fp(_datetimeFunc)
	*(*uintptr)(unsafe.Add(p, 384)) = __ccgo_fp(_strftimeFunc)
	*(*uintptr)(unsafe.Add(p, 456)) = __ccgo_fp(_timediffFunc)
	*(*uintptr)(unsafe.Add(p, 528)) = __ccgo_fp(_ctimeFunc)
	*(*uintptr)(unsafe.Add(p, 600)) = __ccgo_fp(_ctimestampFunc)
	*(*uintptr)(unsafe.Add(p, 672)) = __ccgo_fp(_cdateFunc)
}

func Init7731() {
	p := unsafe.Pointer(&_pragmaVtabModule)
	*(*uintptr)(unsafe.Add(p, 16)) = __ccgo_fp(_pragmaVtabConnect)
	*(*uintptr)(unsafe.Add(p, 24)) = __ccgo_fp(_pragmaVtabBestIndex)
	*(*uintptr)(unsafe.Add(p, 32)) = __ccgo_fp(_pragmaVtabDisconnect)
	*(*uintptr)(unsafe.Add(p, 48)) = __ccgo_fp(_pragmaVtabOpen)
	*(*uintptr)(unsafe.Add(p, 56)) = __ccgo_fp(_pragmaVtabClose)
	*(*uintptr)(unsafe.Add(p, 64)) = __ccgo_fp(_pragmaVtabFilter)
	*(*uintptr)(unsafe.Add(p, 72)) = __ccgo_fp(_pragmaVtabNext)
	*(*uintptr)(unsafe.Add(p, 80)) = __ccgo_fp(_pragmaVtabEof)
	*(*uintptr)(unsafe.Add(p, 88)) = __ccgo_fp(_pragmaVtabColumn)
	*(*uintptr)(unsafe.Add(p, 96)) = __ccgo_fp(_pragmaVtabRowid)
}

func Init7732() {
	p := unsafe.Pointer(&_geopolyModule)
	*(*uintptr)(unsafe.Add(p, 8)) = __ccgo_fp(_geopolyCreate)
	*(*uintptr)(unsafe.Add(p, 16)) = __ccgo_fp(_geopolyConnect)
	*(*uintptr)(unsafe.Add(p, 24)) = __ccgo_fp(_geopolyBestIndex)
	*(*uintptr)(unsafe.Add(p, 32)) = __ccgo_fp(_rtreeDisconnect)
	*(*uintptr)(unsafe.Add(p, 40)) = __ccgo_fp(_rtreeDestroy)
	*(*uintptr)(unsafe.Add(p, 48)) = __ccgo_fp(_rtreeOpen)
	*(*uintptr)(unsafe.Add(p, 56)) = __ccgo_fp(_rtreeClose)
	*(*uintptr)(unsafe.Add(p, 64)) = __ccgo_fp(_geopolyFilter)
	*(*uintptr)(unsafe.Add(p, 72)) = __ccgo_fp(_rtreeNext)
	*(*uintptr)(unsafe.Add(p, 80)) = __ccgo_fp(_rtreeEof)
	*(*uintptr)(unsafe.Add(p, 88)) = __ccgo_fp(_geopolyColumn)
	*(*uintptr)(unsafe.Add(p, 96)) = __ccgo_fp(_rtreeRowid)
	*(*uintptr)(unsafe.Add(p, 104)) = __ccgo_fp(_geopolyUpdate)
	*(*uintptr)(unsafe.Add(p, 112)) = __ccgo_fp(_rtreeBeginTransaction)
	*(*uintptr)(unsafe.Add(p, 120)) = __ccgo_fp(_rtreeEndTransaction)
	*(*uintptr)(unsafe.Add(p, 128)) = __ccgo_fp(_rtreeEndTransaction)
	*(*uintptr)(unsafe.Add(p, 136)) = __ccgo_fp(_rtreeEndTransaction)
	*(*uintptr)(unsafe.Add(p, 144)) = __ccgo_fp(_geopolyFindFunction)
	*(*uintptr)(unsafe.Add(p, 152)) = __ccgo_fp(_rtreeRename)
	*(*uintptr)(unsafe.Add(p, 160)) = __ccgo_fp(_rtreeSavepoint)
	*(*uintptr)(unsafe.Add(p, 184)) = __ccgo_fp(_rtreeShadowName)
	*(*uintptr)(unsafe.Add(p, 192)) = __ccgo_fp(_rtreeIntegrity)
}

func Init7733() {
	p := unsafe.Pointer(&_dbpage_module)
	*(*uintptr)(unsafe.Add(p, 8)) = __ccgo_fp(_dbpageConnect)
	*(*uintptr)(unsafe.Add(p, 16)) = __ccgo_fp(_dbpageConnect)
	*(*uintptr)(unsafe.Add(p, 24)) = __ccgo_fp(_dbpageBestIndex)
	*(*uintptr)(unsafe.Add(p, 32)) = __ccgo_fp(_dbpageDisconnect)
	*(*uintptr)(unsafe.Add(p, 40)) = __ccgo_fp(_dbpageDisconnect)
	*(*uintptr)(unsafe.Add(p, 48)) = __ccgo_fp(_dbpageOpen)
	*(*uintptr)(unsafe.Add(p, 56)) = __ccgo_fp(_dbpageClose)
	*(*uintptr)(unsafe.Add(p, 64)) = __ccgo_fp(_dbpageFilter)
	*(*uintptr)(unsafe.Add(p, 72)) = __ccgo_fp(_dbpageNext)
	*(*uintptr)(unsafe.Add(p, 80)) = __ccgo_fp(_dbpageEof)
	*(*uintptr)(unsafe.Add(p, 88)) = __ccgo_fp(_dbpageColumn)
	*(*uintptr)(unsafe.Add(p, 96)) = __ccgo_fp(_dbpageRowid)
	*(*uintptr)(unsafe.Add(p, 104)) = __ccgo_fp(_dbpageUpdate)
	*(*uintptr)(unsafe.Add(p, 112)) = __ccgo_fp(_dbpageBegin)
	*(*uintptr)(unsafe.Add(p, 120)) = __ccgo_fp(_dbpageSync)
	*(*uintptr)(unsafe.Add(p, 176)) = __ccgo_fp(_dbpageRollbackTo)
}

func Init7734() {
	p := unsafe.Pointer(&_aJsonFunc)
	*(*uintptr)(unsafe.Add(p, 24)) = __ccgo_fp(_jsonRemoveFunc)
	*(*uintptr)(unsafe.Add(p, 96)) = __ccgo_fp(_jsonRemoveFunc)
	*(*uintptr)(unsafe.Add(p, 168)) = __ccgo_fp(_jsonArrayFunc)
	*(*uintptr)(unsafe.Add(p, 240)) = __ccgo_fp(_jsonArrayFunc)
	*(*uintptr)(unsafe.Add(p, 312)) = __ccgo_fp(_jsonSetFunc)
	*(*uintptr)(unsafe.Add(p, 384)) = __ccgo_fp(_jsonSetFunc)
	*(*uintptr)(unsafe.Add(p, 456)) = __ccgo_fp(_jsonArrayLengthFunc)
	*(*uintptr)(unsafe.Add(p, 528)) = __ccgo_fp(_jsonArrayLengthFunc)
	*(*uintptr)(unsafe.Add(p, 600)) = __ccgo_fp(_jsonErrorFunc)
	*(*uintptr)(unsafe.Add(p, 672)) = __ccgo_fp(_jsonExtractFunc)
	*(*uintptr)(unsafe.Add(p, 744)) = __ccgo_fp(_jsonExtractFunc)
	*(*uintptr)(unsafe.Add(p, 816)) = __ccgo_fp(_jsonExtractFunc)
	*(*uintptr)(unsafe.Add(p, 888)) = __ccgo_fp(_jsonExtractFunc)
	*(*uintptr)(unsafe.Add(p, 960)) = __ccgo_fp(_jsonSetFunc)
	*(*uintptr)(unsafe.Add(p, 1032)) = __ccgo_fp(_jsonSetFunc)
	*(*uintptr)(unsafe.Add(p, 1104)) = __ccgo_fp(_jsonObjectFunc)
	*(*uintptr)(unsafe.Add(p, 1176)) = __ccgo_fp(_jsonObjectFunc)
	*(*uintptr)(unsafe.Add(p, 1248)) = __ccgo_fp(_jsonPatchFunc)
	*(*uintptr)(unsafe.Add(p, 1320)) = __ccgo_fp(_jsonPatchFunc)
	*(*uintptr)(unsafe.Add(p, 1392)) = __ccgo_fp(_jsonPrettyFunc)
	*(*uintptr)(unsafe.Add(p, 1464)) = __ccgo_fp(_jsonPrettyFunc)
	*(*uintptr)(unsafe.Add(p, 1536)) = __ccgo_fp(_jsonQuoteFunc)
	*(*uintptr)(unsafe.Add(p, 1608)) = __ccgo_fp(_jsonRemoveFunc)
	*(*uintptr)(unsafe.Add(p, 1680)) = __ccgo_fp(_jsonRemoveFunc)
	*(*uintptr)(unsafe.Add(p, 1752)) = __ccgo_fp(_jsonReplaceFunc)
	*(*uintptr)(unsafe.Add(p, 1824)) = __ccgo_fp(_jsonReplaceFunc)
	*(*uintptr)(unsafe.Add(p, 1896)) = __ccgo_fp(_jsonSetFunc)
	*(*uintptr)(unsafe.Add(p, 1968)) = __ccgo_fp(_jsonSetFunc)
	*(*uintptr)(unsafe.Add(p, 2040)) = __ccgo_fp(_jsonTypeFunc)
	*(*uintptr)(unsafe.Add(p, 2112)) = __ccgo_fp(_jsonTypeFunc)
	*(*uintptr)(unsafe.Add(p, 2184)) = __ccgo_fp(_jsonValidFunc)
	*(*uintptr)(unsafe.Add(p, 2256)) = __ccgo_fp(_jsonValidFunc)
	*(*uintptr)(unsafe.Add(p, 2328)) = __ccgo_fp(_jsonArrayStep)
	*(*uintptr)(unsafe.Add(p, 2336)) = __ccgo_fp(_jsonArrayFinal)
	*(*uintptr)(unsafe.Add(p, 2344)) = __ccgo_fp(_jsonArrayValue)
	*(*uintptr)(unsafe.Add(p, 2352)) = __ccgo_fp(_jsonGroupInverse)
	*(*uintptr)(unsafe.Add(p, 2400)) = __ccgo_fp(_jsonArrayStep)
	*(*uintptr)(unsafe.Add(p, 2408)) = __ccgo_fp(_jsonArrayFinal)
	*(*uintptr)(unsafe.Add(p, 2416)) = __ccgo_fp(_jsonArrayValue)
	*(*uintptr)(unsafe.Add(p, 2424)) = __ccgo_fp(_jsonGroupInverse)
	*(*uintptr)(unsafe.Add(p, 2472)) = __ccgo_fp(_jsonObjectStep)
	*(*uintptr)(unsafe.Add(p, 2480)) = __ccgo_fp(_jsonObjectFinal)
	*(*uintptr)(unsafe.Add(p, 2488)) = __ccgo_fp(_jsonObjectValue)
	*(*uintptr)(unsafe.Add(p, 2496)) = __ccgo_fp(_jsonGroupInverse)
	*(*uintptr)(unsafe.Add(p, 2544)) = __ccgo_fp(_jsonObjectStep)
	*(*uintptr)(unsafe.Add(p, 2552)) = __ccgo_fp(_jsonObjectFinal)
	*(*uintptr)(unsafe.Add(p, 2560)) = __ccgo_fp(_jsonObjectValue)
	*(*uintptr)(unsafe.Add(p, 2568)) = __ccgo_fp(_jsonGroupInverse)
}

func Init7735() {
	p := unsafe.Pointer(&_statInitFuncdef)
	*(*uintptr)(unsafe.Add(p, 24)) = __ccgo_fp(_statInit)
}

func Init7736() {
	p := unsafe.Pointer(&_memdb_io_methods)
	*(*uintptr)(unsafe.Add(p, 8)) = __ccgo_fp(_memdbClose)
	*(*uintptr)(unsafe.Add(p, 16)) = __ccgo_fp(_memdbRead)
	*(*uintptr)(unsafe.Add(p, 24)) = __ccgo_fp(_memdbWrite)
	*(*uintptr)(unsafe.Add(p, 32)) = __ccgo_fp(_memdbTruncate)
	*(*uintptr)(unsafe.Add(p, 40)) = __ccgo_fp(_memdbSync)
	*(*uintptr)(unsafe.Add(p, 48)) = __ccgo_fp(_memdbFileSize)
	*(*uintptr)(unsafe.Add(p, 56)) = __ccgo_fp(_memdbLock)
	*(*uintptr)(unsafe.Add(p, 64)) = __ccgo_fp(_memdbUnlock)
	*(*uintptr)(unsafe.Add(p, 80)) = __ccgo_fp(_memdbFileControl)
	*(*uintptr)(unsafe.Add(p, 96)) = __ccgo_fp(_memdbDeviceCharacteristics)
	*(*uintptr)(unsafe.Add(p, 136)) = __ccgo_fp(_memdbFetch)
	*(*uintptr)(unsafe.Add(p, 144)) = __ccgo_fp(_memdbUnfetch)
}

func Init7737() {
	p := unsafe.Pointer(&_fts5Vocab)
	*(*uintptr)(unsafe.Add(p, 8)) = __ccgo_fp(_fts5VocabCreateMethod)
	*(*uintptr)(unsafe.Add(p, 16)) = __ccgo_fp(_fts5VocabConnectMethod)
	*(*uintptr)(unsafe.Add(p, 24)) = __ccgo_fp(_fts5VocabBestIndexMethod)
	*(*uintptr)(unsafe.Add(p, 32)) = __ccgo_fp(_fts5VocabDisconnectMethod)
	*(*uintptr)(unsafe.Add(p, 40)) = __ccgo_fp(_fts5VocabDestroyMethod)
	*(*uintptr)(unsafe.Add(p, 48)) = __ccgo_fp(_fts5VocabOpenMethod)
	*(*uintptr)(unsafe.Add(p, 56)) = __ccgo_fp(_fts5VocabCloseMethod)
	*(*uintptr)(unsafe.Add(p, 64)) = __ccgo_fp(_fts5VocabFilterMethod)
	*(*uintptr)(unsafe.Add(p, 72)) = __ccgo_fp(_fts5VocabNextMethod)
	*(*uintptr)(unsafe.Add(p, 80)) = __ccgo_fp(_fts5VocabEofMethod)
	*(*uintptr)(unsafe.Add(p, 88)) = __ccgo_fp(_fts5VocabColumnMethod)
	*(*uintptr)(unsafe.Add(p, 96)) = __ccgo_fp(_fts5VocabRowidMethod)
}

func Init7738() {
	p := unsafe.Pointer(&_sqlite3BuiltinExtensions)
	*(*uintptr)(unsafe.Add(p, 0)) = __ccgo_fp(_sqlite3Fts5Init)
	*(*uintptr)(unsafe.Add(p, 8)) = __ccgo_fp(_sqlite3RtreeInit)
	*(*uintptr)(unsafe.Add(p, 16)) = __ccgo_fp(_sqlite3DbpageRegister)
	*(*uintptr)(unsafe.Add(p, 24)) = __ccgo_fp(_sqlite3DbstatRegister)
	*(*uintptr)(unsafe.Add(p, 32)) = __ccgo_fp(_sqlite3TestExtInit)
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

type TFts5DlidxLvl = struct {
	FpData     uintptr
	FiOff      int32
	FbEof      int32
	FiFirstOff int32
	FiLeafPgno int32
	FiRowid    Ti64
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

type TPragmaName = struct {
	FzName      uintptr
	FePragTyp   Tu8
	FmPragFlg   Tu8
	FiPragCName Tu8
	FnPragCName Tu8
	FiArg       Tu64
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

type Tpid_t = int32

func _piFunc(tls *libc.TLS, context uintptr, argc int32, argv uintptr) {
	_ = argv
	Xsqlite3_result_double(tls, context, float64(3.141592653589793))
}

func _degToRad(tls *libc.TLS, x float64) (r float64) {
	return float64(x * (libc.Float64FromFloat64(3.141592653589793) / libc.Float64FromFloat64(180)))
}

func _radToDeg(tls *libc.TLS, x float64) (r float64) {
	return float64(x * (libc.Float64FromFloat64(180) / libc.Float64FromFloat64(3.141592653589793)))
}

type Tstat = struct {
	Fst_dev     Tdev_t
	Fst_ino     Tino_t
	Fst_nlink   Tnlink_t
	Fst_mode    Tmode_t
	Fst_uid     Tuid_t
	Fst_gid     Tgid_t
	F__pad0     uint32
	Fst_rdev    Tdev_t
	Fst_size    Toff_t
	Fst_blksize Tblksize_t
	Fst_blocks  Tblkcnt_t
	Fst_atim    Ttimespec
	Fst_mtim    Ttimespec
	Fst_ctim    Ttimespec
	F__unused   [3]int64
}

var initialize sync.Once

// Initialize preserves upstream initialization order when both driver and library are imported.
func Initialize() {
	initialize.Do(func() {
		Init4718()
		Init4719()
		Init5979()
		Init6465()
		Init6466()
		Init6467()
		Init6539()
		Init7051()
		Init7052()
		Init7707()
		Init7708()
		Init7709()
		Init7710()
		Init7711()
		Init7712()
		Init7713()
		Init7714()
		Init7715()
		Init7716()
		Init7717()
		Init7718()
		Init7719()
		Init7720()
		Init7721()
		Init7722()
		Init7723()
		Init7724()
		Init7725()
		Init7726()
		Init7727()
		Init7728()
		Init7729()
		Init7730()
		Init7731()
		Init7732()
		Init7733()
		Init7734()
		Init7735()
		Init7736()
		Init7737()
		Init7738()
	})
}
