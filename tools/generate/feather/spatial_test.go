package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

// TestLocalCoordinate requires a complete match before changing a scratch lifetime.
func TestLocalCoordinate(t *testing.T) {
	const prefix = "package p;func _rtreeLeafConstraint(){bp:=tls.Alloc(16);defer tls.Free(16);var x int;var y int;var z int;x=1;libc.Xmemcpy(tls,bp,pCellData,uint64(4));"
	src := prefix + strings.Repeat("_=unsafe.Pointer(bp);", 7) + "}"
	for _, tc := range []struct {
		from, to string
		reject   bool
	}{
		{"noop", "noop", false},
		{"libc.Xmemcpy(tls,bp,pCellData,uint64(4))", "libc.X__builtin___memcpy_chk(tls,bp,pCellData,uint64(4),^t__predefined_size_t(0))", false},
		{"Alloc(16)", "Alloc(32)", true},
		{"Free(16)", "Free(8)", true},
		{"uint64(4)", "uint64(8)", true},
		{"unsafe.Pointer(bp)", "consume(bp)", true},
		{"unsafe.Pointer(bp)", "bp", true},
		{"unsafe.Pointer(bp)", "nil", true},
	} {
		t.Run(tc.to, func(t *testing.T) {
			f, err := parser.ParseFile(token.NewFileSet(), "", strings.Replace(src, tc.from, tc.to, 1), 0)
			if err != nil {
				t.Fatal(err)
			}
			fn := f.Decls[0].(*ast.FuncDecl)
			defer func() {
				if v := recover(); (v != nil) != tc.reject {
					t.Fatal(v, tc.reject)
				}
			}()
			localCoordinate(fn)
			if _, ok := fn.Body.List[0].(*ast.DeclStmt); !ok {
				t.Fatal("missing local coordinate")
			}
		})
	}
}
