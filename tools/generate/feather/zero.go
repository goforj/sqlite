package main

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// zeroFill uses a fixed-size assignment when all bounds and the fill value are proven constants.
func zeroFill(stmt ast.Stmt, info *types.Info) ast.Stmt {
	expr, ok := stmt.(*ast.ExprStmt)
	if !ok {
		return stmt
	}
	c, ok := expr.X.(*ast.CallExpr)
	if !ok {
		return stmt
	}
	s, ok := c.Fun.(*ast.SelectorExpr)
	if !ok || !(s.Sel.Name == "X__builtin___memset_chk" && len(c.Args) == 5 || s.Sel.Name == "Xmemset" && len(c.Args) == 4) {
		return stmt
	}
	fn, ok := info.Uses[s.Sel].(*types.Func)
	if !ok || fn.Pkg().Path() != "modernc.org/libc" {
		return stmt
	}
	if _, ok := c.Args[0].(*ast.Ident); !ok {
		return stmt
	}
	for _, arg := range c.Args[2:] {
		if info.Types[arg].Value == nil {
			return stmt
		}
	}
	n := info.Types[c.Args[3]].Value
	val, ok := constant.Uint64Val(n)
	if !ok || val == 0 || val > 2048 || constant.Sign(info.Types[c.Args[2]].Value) != 0 || len(c.Args) == 5 && constant.Compare(n, token.GTR, info.Types[c.Args[4]].Value) {
		return stmt
	}
	arr := &ast.ArrayType{Len: &ast.BasicLit{Kind: token.INT, Value: n.ExactString()}, Elt: ast.NewIdent("byte")}
	addr := &ast.CallExpr{Fun: ast.NewIdent("unsafe.Pointer"), Args: []ast.Expr{c.Args[1]}}
	lhs := &ast.StarExpr{X: &ast.CallExpr{Fun: &ast.ParenExpr{X: &ast.StarExpr{X: arr}}, Args: []ast.Expr{addr}}}
	return &ast.AssignStmt{Lhs: []ast.Expr{lhs}, Tok: token.ASSIGN, Rhs: []ast.Expr{&ast.CompositeLit{Type: arr}}}
}
