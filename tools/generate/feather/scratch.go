package main

import (
	"go/ast"
	"go/token"
)

// deferScratch limits parser scratch space to the isolated rules that use it.
func deferScratch(fn *ast.FuncDecl) {
	if fn.Name.Name != "_yy_reduce" {
		return
	}
	body := fn.Body.List
	alloc := body[0].(*ast.AssignStmt)
	if alloc.Lhs[0].(*ast.Ident).Name != "bp" || alloc.Tok != token.DEFINE || alloc.Rhs[0].(*ast.CallExpr).Fun.(*ast.SelectorExpr).Sel.Name != "Alloc" || body[1].(*ast.DeferStmt).Call.Fun.(*ast.SelectorExpr).Sel.Name != "Free" {
		panic("unexpected parser frame")
	}
	var dispatch *ast.SwitchStmt
	uses := map[string]bool{}
	jumps := map[string]int{}
	entries := map[string]bool{}
	label := ""
	for i, stmt := range body[2:] {
		if sw, ok := stmt.(*ast.SwitchStmt); ok && dispatch == nil {
			dispatch = sw
			if sw.Tag.(*ast.Ident).Name != "yyruleno" {
				panic("unexpected parser selector")
			}
		}
		if l, ok := stmt.(*ast.LabeledStmt); ok {
			label = l.Label.Name
			prev, ok := body[i+1].(*ast.BranchStmt)
			entries[label] = ok && prev.Tok == token.GOTO
		}
		ast.Inspect(stmt, func(n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok && id.Name == "bp" {
				uses[label] = true
			}
			if j, ok := n.(*ast.BranchStmt); ok && j.Tok == token.GOTO {
				jumps[j.Label.Name]++
			}
			return true
		})
	}
	var cases []ast.Expr
	for _, s := range dispatch.Body.List {
		c := s.(*ast.CaseClause)
		j, ok := c.Body[0].(*ast.BranchStmt)
		if !ok || j.Tok != token.GOTO || len(c.Body) != 1 {
			panic("unexpected parser branch")
		}
		name := j.Label.Name
		if uses[name] && entries[name] && jumps[name] == 1 && len(c.List) > 0 {
			cases = append(cases, c.List...)
			delete(uses, name)
		}
	}
	if len(uses) != 0 || len(cases) == 0 {
		panic("unproven parser scratch reference")
	}
	alloc.Tok = token.ASSIGN
	decl := &ast.DeclStmt{Decl: &ast.GenDecl{Tok: token.VAR, Specs: []ast.Spec{&ast.ValueSpec{Names: []*ast.Ident{ast.NewIdent("bp")}, Type: ast.NewIdent("uintptr")}}}}
	guard := &ast.SwitchStmt{Tag: dispatch.Tag, Body: &ast.BlockStmt{List: []ast.Stmt{&ast.CaseClause{List: cases, Body: []ast.Stmt{alloc, body[1]}}}}}
	body[0], body[1] = decl, guard
}
