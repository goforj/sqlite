package main

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

// TestCellFrame prevents a new upstream address use from silently escaping onto the Go stack.
func TestCellFrame(t *testing.T) {
	const src = `package fixture
 import "unsafe"
 type TLS struct{}
 func (*TLS) Alloc(int) uintptr {return 0}
 func (*TLS) Free(int) {}
 func other(uintptr){}
 func _btreeParseCellPtr(tls *TLS){
 bp:=tls.Alloc(16)
 defer tls.Free(16)
 *(*uint64)(unsafe.Pointer(bp))=3
 _ = *(*int64)(unsafe.Pointer(bp))
 }`
	for _, bad := range []string{"", "other(bp)", "_ = *(*uint32)(unsafe.Pointer(bp))", "_ = bp+1"} {
		t.Run(bad, func(t *testing.T) {
			files := token.NewFileSet()
			file, err := parser.ParseFile(files, "fixture.go", strings.Replace(src, "_ = *(*int64)", bad+"\n _ = *(*int64)", 1), 0)
			if err != nil {
				t.Fatal(err)
			}
			conf := types.Config{Importer: importer.Default()}
			info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{}}
			if _, err := conf.Check("fixture", files, []*ast.File{file}, info); err != nil {
				t.Fatal(err)
			}
			fn := file.Decls[len(file.Decls)-1].(*ast.FuncDecl)
			if bad != "" {
				defer func() {
					if recover() == nil {
						t.Fatal("unexpected frame access accepted")
					}
				}()
				localCell(fn, info)
				return
			}
			localCell(fn, info)
			if len(fn.Body.List) != 3 {
				t.Fatal("scratch allocation survived")
			}
			count := 0
			ast.Inspect(fn, func(n ast.Node) bool {
				if u, ok := n.(*ast.UnaryExpr); ok && u.Op == token.AND {
					count++
				}
				return true
			})
			if count != 2 {
				t.Fatalf("got %d local references", count)
			}
		})
	}
}
