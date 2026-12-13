package main

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// compactTable removes repeated indexes and conversions without expanding sparse arrays.
func compactTable(lit *ast.CompositeLit, info *types.Info) {
	if len(lit.Elts) < 32 {
		return
	}
	typ, ok := info.TypeOf(lit).Underlying().(*types.Array)
	if !ok || typ.Len() > int64(len(lit.Elts))*2 {
		return
	}
	elem, ok := typ.Elem().Underlying().(*types.Basic)
	if !ok || elem.Info()&types.IsInteger == 0 {
		return
	}
	var values []ast.Expr
	for _, entry := range lit.Elts {
		if pair, ok := entry.(*ast.KeyValueExpr); ok {
			key := info.Types[pair.Key].Value
			if key == nil || key.Kind() != constant.Int {
				return
			}
			idx, ok := constant.Int64Val(key)
			if !ok || idx < int64(len(values)) || idx >= typ.Len() {
				return
			}
			for int64(len(values)) < idx {
				values = append(values, &ast.BasicLit{Kind: token.INT, Value: "0"})
			}
			entry = pair.Value
		}
		v := info.Types[entry].Value
		if v == nil || v.Kind() != constant.Int {
			return
		}
		values = append(values, &ast.BasicLit{Kind: token.INT, Value: v.ExactString()})
	}
	lit.Elts = values
}
