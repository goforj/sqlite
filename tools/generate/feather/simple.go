package main

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// simplifyRight drops redundant integer casts when the left operand fixes the width.
func simplifyRight(expr *ast.BinaryExpr, info *types.Info) {
	left := info.Types[expr.X]
	if left.Value != nil || left.Type == nil {
		return
	}
	b, ok := left.Type.Underlying().(*types.Basic)
	if !ok || b.Info()&types.IsInteger == 0 || b.Info()&types.IsUntyped != 0 {
		return
	}
	rhs, ok := expr.Y.(*ast.CallExpr)
	if !ok || len(rhs.Args) != 1 {
		return
	}
	arg := info.Types[rhs.Args[0]]
	if arg.Value == nil || arg.Value.Kind() != constant.Int {
		return
	}
	if info.Types[rhs.Fun].IsType() {
		if v := info.Types[rhs].Value; v == nil || v.Kind() != constant.Int {
			return
		}
	} else {
		sel, ok := rhs.Fun.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "Int32FromInt32" {
			return
		}
		fn, ok := info.Uses[sel.Sel].(*types.Func)
		if !ok || fn.Pkg() == nil || fn.Pkg().Path() != "modernc.org/libc" {
			return
		}
	}
	if expr.Op == token.SHL || expr.Op == token.SHR {
		if constant.Sign(arg.Value) < 0 {
			return
		}
	} else if !types.Identical(left.Type, info.TypeOf(rhs)) {
		return
	}
	if (expr.Op == token.QUO || expr.Op == token.REM) && constant.Sign(arg.Value) == 0 {
		return
	}
	expr.Y = &ast.BasicLit{ValuePos: rhs.Pos(), Kind: token.INT, Value: arg.Value.ExactString()}
}
