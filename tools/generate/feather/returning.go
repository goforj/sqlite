package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"strings"
)

// returningPass describes the VM instructions and aliases needed by a
// compiler function. Changes are local to one statement or adjacent pair.
type returningPass struct {
	deps  []string
	edits map[string]string
}

// returningPasses keeps SQLite's record encoding, authorization, FK checks
// and result ordering. One rowid record needs no temporary B-tree.
func returningPasses() map[string]returningPass {
	const cur = "(*TReturning)(unsafe.Pointer(pReturning)).FiRetCur"
	const after = "_sqlite3CodeRowTrigger(tls, pParse, pTrigger, int32(TK_INSERT), uintptr(0), int32(TRIGGER_AFTER), pTab, regData-2-int32((*TTable)(unsafe.Pointer(pTab)).FnCol), onError, endOfLoop)"
	const assign = cur + " = v1"
	const encode = "_sqlite3ExprCodeFactorable(tls, pParse, pCol, reg+i)"
	const rowid = "_sqlite3VdbeAddOp2(tls, v, int32(OP_NewRowid), " + cur + ", reg+i+1)"
	const insert = "_sqlite3VdbeAddOp3(tls, v, int32(OP_Insert), " + cur + ", reg+i, reg+i+1)"
	const rewind = "addrRewind = _sqlite3VdbeAddOp1(tls, v, int32(OP_Rewind), " + cur + ")"
	const column = "_sqlite3VdbeAddOp3(tls, v, int32(OP_Column), " + cur + ", i, reg+i)"
	const next = "_sqlite3VdbeAddOp2(tls, v, int32(OP_Next), " + cur + ", addrRewind+1)"
	const open = "_sqlite3VdbeAddOp2(tls, v, int32(OP_OpenEphemeral), (*TReturning)(unsafe.Pointer(pRet)).FiRetCur, (*TReturning)(unsafe.Pointer(pRet)).FnRetCol)"

	return map[string]returningPass{
		"_sqlite3Insert": {
			deps: []string{"TReturning"},
			edits: map[string]string{
				// Only a single VALUES row is detached into pList. Reject
				// upserts, virtual tables, views and all user triggers.
				after: `if pSelect == 0 && pList != 0 && pUpsert == 0 && (*TTable)(unsafe.Pointer(pTab)).FeTabType == 0 {
					parse := (*TParse)(unsafe.Pointer(pParse))
					trigger := (*TTrigger)(unsafe.Pointer(pTrigger))
					if parse.Fnested == 0 && parse.FpTriggerTab == 0 && parse.FpToplevel == 0 &&
						trigger.FbReturning != 0 && trigger.FpNext == 0 {
						ret := *(**TReturning)(unsafe.Pointer(&parse.Fu1))
						if ret != nil && &ret.FretTrig == trigger && ret.FnRetCol == 0 {
							ret.FiRetCur = -1
						}
					}
				}` + "\n" + after,
			},
		},
		"_codeReturningTrigger": {
			deps: []string{"TExpr", "TK_REGISTER", "TK_COLUMN"},
			edits: map[string]string{
				// SQLite numbers cursors from zero. Complementing the index
				// keeps the flag local to TReturning without an ABI change.
				assign: "if " + cur + " < 0 { v1 = ^v1 }\n" + assign,
				// SQLite resolves both rowid and its INTEGER PRIMARY KEY
				// alias to the same register. Keep all other projections on
				// the spillable path, including virtual zeroblob tails.
				encode: `if ret := (*TReturning)(unsafe.Pointer(pReturning)); ret.FiRetCur < 0 {
					expr := (*TExpr)(unsafe.Pointer(pCol))
					if nCol != 1 || expr.Fop != TK_REGISTER || expr.Fop2 != TK_COLUMN || expr.FiColumn != -1 {
						ret.FiRetCur = ^ret.FiRetCur
					}
				}` + "\n" + encode,
				rowid + "\n" + insert: "if " + cur + " >= 0 {" + rowid + "\n" + insert + "}",
			},
		},
		"_sqlite3FinishCoding": {
			deps: []string{"OP_IsNull", "OP_OpenPseudo", "OP_Null"},
			edits: map[string]string{
				rewind: `ret := (*TReturning)(unsafe.Pointer(pReturning))
					cursor := ret.FiRetCur
					if cursor < 0 {
						cursor = ^cursor
						packed := ret.FiRetReg + ret.FnRetCol
						addrRewind = _sqlite3VdbeAddOp2(tls, v, int32(OP_IsNull), packed, 0)
						_sqlite3VdbeAddOp3(tls, v, int32(OP_OpenPseudo), cursor, packed, ret.FnRetCol)
					} else {` + rewind + "}",
				column: strings.Replace(column, cur, "cursor", 1),
				next:   "if ret.FiRetCur >= 0 {" + next + "}",
				// A skipped insert must not return an earlier execution's row.
				open: `if ret := (*TReturning)(unsafe.Pointer(pRet)); ret.FiRetCur < 0 {
					_sqlite3VdbeAddOp2(tls, v, int32(OP_Null), 0, ret.FiRetReg + ret.FnRetCol)
				} else {` + open + "}",
			},
		},
	}
}

// singleRowReturning runs after partitioning so the optimization cannot
// change package placement or the inlining budget of unrelated functions.
func singleRowReturning(nodes []node, decls []ast.Decl) {
	byName := make(map[string]int, len(nodes))
	for i, n := range nodes {
		byName[n.Name] = i
	}
	for name, pass := range returningPasses() {
		i, ok := byName[name]
		if !ok || nodes[i].Kind != "func" {
			panic("review SQLite RETURNING compiler: " + name)
		}
		for _, dep := range pass.deps {
			j, ok := byName[dep]
			if !ok || nodes[j].Kind != "const" && nodes[j].Kind != "type" {
				panic("review SQLite RETURNING dependency: " + dep)
			}
			nodes[i].Deps = append(nodes[i].Deps, j)
		}
		rewriteReturning(decls[i].(*ast.FuncDecl), pass.edits)
	}
}

// rewriteReturning requires each original statement exactly once. Match
// before editing so the fallback branches cannot themselves be rewritten.
func rewriteReturning(fn *ast.FuncDecl, edits map[string]string) {
	var blocks []*ast.BlockStmt
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		if block, ok := n.(*ast.BlockStmt); ok {
			blocks = append(blocks, block)
		}
		return true
	})
	seen := make(map[string]bool)
	for _, block := range blocks {
		var list []ast.Stmt
		for i := 0; i < len(block.List); i++ {
			stmt := block.List[i]
			key := returningText(stmt)
			code, ok := edits[key]
			if !ok && key != "" && i+1 < len(block.List) {
				key += "\n" + returningText(block.List[i+1])
				if code, ok = edits[key]; ok {
					i++
				}
			}
			if !ok {
				list = append(list, stmt)
				continue
			}
			if seen[key] {
				panic("duplicate RETURNING compiler statement: " + key)
			}
			seen[key] = true
			out, err := parser.ParseFile(token.NewFileSet(), "", "package p\nfunc f(){"+code+"}", parser.SkipObjectResolution)
			check(err)
			list = append(list, out.Decls[0].(*ast.FuncDecl).Body.List...)
		}
		block.List = list
	}
	for key := range edits {
		if !seen[key] {
			panic(fmt.Sprintf("review %s before optimizing RETURNING: %s", fn.Name.Name, key))
		}
	}
}

// returningText limits the transformation to individual instructions and
// assignments so all other nodes retain their typed bindings.
func returningText(stmt ast.Stmt) string {
	switch stmt.(type) {
	case *ast.AssignStmt, *ast.ExprStmt:
		var buf bytes.Buffer
		check(format.Node(&buf, token.NewFileSet(), stmt))
		return buf.String()
	default:
		return ""
	}
}
