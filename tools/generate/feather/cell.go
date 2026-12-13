package main

import (
	"go/ast"
	"go/token"
	"go/types"
)

// localCell keeps a decoded integer on the Go stack when every access is an immediate 64-bit load or store.
func localCell(fn *ast.FuncDecl, info *types.Info) {
	if fn.Name.Name != "_btreeParseCellPtr" && fn.Name.Name != "_sqlite3VarintValue" {
		return
	}
	body := fn.Body.List
	alloc := body[0].(*ast.AssignStmt)
	free := body[1].(*ast.DeferStmt).Call
	if alloc.Tok != token.DEFINE || len(alloc.Lhs) != 1 || len(alloc.Rhs) != 1 || alloc.Lhs[0].(*ast.Ident).Name != "bp" ||
		!frameCall(alloc.Rhs[0].(*ast.CallExpr), "Alloc") || !frameCall(free, "Free") {
		panic("unexpected cell frame")
	}
	var refs []*ast.CallExpr
	uses := 0
	for _, stmt := range body[2:] {
		ast.Inspect(stmt, func(n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok && id.Name == "bp" {
				uses++
			}
			load, ok := n.(*ast.StarExpr)
			if !ok {
				return true
			}
			cast, ok := load.X.(*ast.CallExpr)
			if !ok || len(cast.Args) != 1 {
				return true
			}
			addr, ok := cast.Args[0].(*ast.CallExpr)
			if !ok || len(addr.Args) != 1 {
				return true
			}
			id, ok := addr.Args[0].(*ast.Ident)
			if !ok || id.Name != "bp" || info.Uses[id] != info.Defs[alloc.Lhs[0].(*ast.Ident)] {
				return true
			}
			if !types.Identical(info.TypeOf(load), types.Typ[types.Uint64]) && !types.Identical(info.TypeOf(load), types.Typ[types.Int64]) {
				panic("unexpected cell width")
			}
			if !types.Identical(info.TypeOf(addr), types.Typ[types.UnsafePointer]) {
				panic("unexpected cell pointer")
			}
			refs = append(refs, addr)
			return true
		})
	}
	if uses != len(refs) || uses == 0 {
		panic("cell scratch address escapes")
	}
	for _, addr := range refs {
		addr.Args[0] = &ast.UnaryExpr{Op: token.AND, X: ast.NewIdent("bp")}
	}
	body[1] = &ast.DeclStmt{Decl: &ast.GenDecl{Tok: token.VAR, Specs: []ast.Spec{&ast.ValueSpec{Names: []*ast.Ident{ast.NewIdent("bp")}, Type: ast.NewIdent("uint64")}}}}
	fn.Body.List = body[1:]
}

// frameCall pins the scratch lifetime to the matched TLS operations in this release.
func frameCall(call *ast.CallExpr, name string) bool {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != name || len(call.Args) != 1 {
		return false
	}
	recv, ok := sel.X.(*ast.Ident)
	size, literal := call.Args[0].(*ast.BasicLit)
	return ok && recv.Name == "tls" && literal && size.Kind == token.INT && size.Value == "16"
}
