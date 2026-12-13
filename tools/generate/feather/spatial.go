package main

import (
	"bytes"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
)

// localCoordinate keeps SQLite's byte swap and union interpretation intact.
// A byte array load permits unaligned cell data on all generated targets.
func localCoordinate(fn *ast.FuncDecl) {
	if fn.Name.Name != "_rtreeLeafConstraint" {
		return
	}
	body := fn.Body.List
	var buf bytes.Buffer
	check(format.Node(&buf, token.NewFileSet(), body[6]))
	switch buf.String() {
	case "libc.Xmemcpy(tls, bp, pCellData, uint64(4))", "libc.X__builtin___memcpy_chk(tls, bp, pCellData, uint64(4), ^t__predefined_size_t(0))":
	default:
		panic("unexpected coordinate copy: " + buf.String())
	}
	if !frameCall(body[0].(*ast.AssignStmt).Rhs[0].(*ast.CallExpr), "Alloc") || !frameCall(body[1].(*ast.DeferStmt).Call, "Free") {
		panic("unexpected coordinate lifetime")
	}
	refs := 0
	for _, stmt := range body[2:] {
		if stmt == body[6] {
			continue
		}
		ast.Inspect(stmt, func(n ast.Node) bool {
			switch v := n.(type) {
			case *ast.CallExpr:
				if len(v.Args) == 1 {
					if id, ok := v.Args[0].(*ast.Ident); ok && id.Name == "bp" {
						buf.Reset()
						check(format.Node(&buf, token.NewFileSet(), v))
						if buf.String() != "unsafe.Pointer(bp)" {
							panic("coordinate pointer escapes")
						}
						v.Args[0] = &ast.UnaryExpr{Op: token.AND, X: id}
						refs++
						return false
					}
				}
			case *ast.Ident:
				if v.Name == "bp" {
					panic("unexpected coordinate use")
				}
			}
			return true
		})
	}
	if refs != 7 {
		panic("unexpected coordinate layout")
	}
	decl, err := parser.ParseFile(token.NewFileSet(), "", `package p
 func f(){var bp uint32
 *(*[4]byte)(unsafe.Pointer(&bp)) = *(*[4]byte)(unsafe.Pointer(pCellData))}`, 0)
	check(err)
	replacement := decl.Decls[0].(*ast.FuncDecl).Body.List
	body[1], body[6] = replacement[0], replacement[1]
	fn.Body.List = body[1:]
}
