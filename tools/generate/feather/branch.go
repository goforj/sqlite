package main

import (
	"go/ast"
	"go/token"
)

// branchFrame avoids reserving TLS storage on paths that never use it.
// Only a single top-level branch with no jumping into or out of it qualifies.
func branchFrame(fn *ast.FuncDecl) bool {
	if fn.Body == nil || len(fn.Body.List) < 3 {
		return false
	}
	list := fn.Body.List
	alloc, ok := list[0].(*ast.AssignStmt)
	if !ok || alloc.Tok != token.DEFINE || len(alloc.Lhs) != 1 || len(alloc.Rhs) != 1 {
		return false
	}
	lhs, ok := alloc.Lhs[0].(*ast.Ident)
	if !ok || lhs.Name != "bp" {
		return false
	}
	call, ok := alloc.Rhs[0].(*ast.CallExpr)
	release, hasDefer := list[1].(*ast.DeferStmt)
	if !ok || !hasDefer || !frameCall(call, "Alloc") || !frameCall(release.Call, "Free") {
		return false
	}
	var dest *ast.BlockStmt
	total := 0
	safe := true
	for _, stmt := range list[2:] {
		ast.Inspect(stmt, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.Ident:
				if x.Name == "bp" {
					total++
				}
			case *ast.BranchStmt:
				if x.Tok == token.GOTO {
					safe = false
				}
			case *ast.FuncLit, *ast.DeferStmt, *ast.LabeledStmt:
				safe = false
			}
			return safe
		})
		if !safe {
			return false
		}
	}
	if total == 0 {
		return false
	}
	for _, stmt := range list[2:] {
		branch, ok := stmt.(*ast.IfStmt)
		if !ok || branch.Init != nil {
			continue
		}
		other, _ := branch.Else.(*ast.BlockStmt)
		for _, b := range []*ast.BlockStmt{branch.Body, other} {
			if b == nil {
				continue
			}
			count := 0
			ast.Inspect(b, func(n ast.Node) bool {
				if id, ok := n.(*ast.Ident); ok && id.Name == "bp" {
					count++
				}
				return true
			})
			if count == total {
				dest = b
			}
		}
	}
	if dest == nil {
		return false
	}
	dest.List = append([]ast.Stmt{alloc, release}, dest.List...)
	fn.Body.List = list[2:]
	return true
}
