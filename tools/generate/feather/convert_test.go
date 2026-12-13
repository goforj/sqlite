package main

import (
	"go/ast"
	"go/constant"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"regexp"
	"testing"
)

// TestWrappedLiterals verifies sentinel values on both pointer widths.
func TestWrappedLiterals(t *testing.T) {
	for _, tc := range []struct {
		arch string
		kind types.BasicKind
		in   int64
		want string
	}{
		{"arm64", types.Uintptr, -1, "18446744073709551615"},
		{"386", types.Uintptr, -1, "4294967295"},
		{"amd64", types.Int32, 4294967295, "-1"},
		{"arm64", types.Int8, 128, "-128"},
		{"arm64", types.Int8, -129, "127"},
		{"arm64", types.Uint8, -257, "255"},
	} {
		got := wrapInteger(constant.MakeInt64(tc.in), types.Typ[tc.kind], types.SizesFor("gc", tc.arch))
		if got.ExactString() != tc.want {
			t.Errorf("%s %s(%d): got %v, want %s", tc.arch, types.Typ[tc.kind], tc.in, got, tc.want)
		}
	}
}

// TestFoldTree checks nested operations and refuses to evaluate foreign functions.
func TestFoldTree(t *testing.T) {
	for _, tc := range []struct{ expr, path, want string }{
		{"uintptr(-conv(1))*32", "modernc.org/libc", "18446744073709551584"},
		{"uint32(^conv(16))", "modernc.org/libc", "4294967279"},
		{"int32(conv(2147483647)+1)", "modernc.org/libc", "-2147483648"},
		{"uint64(uint32(-conv(1)))", "modernc.org/libc", "4294967295"},
		{"unsafe.Add(p,uintptr(-conv(4)))", "modernc.org/libc", "-4"},
		{"conv(5)", "example.org/libc", ""},
		{"conv(x)", "modernc.org/libc", ""},
	} {
		fs := token.NewFileSet()
		f, err := parser.ParseFile(fs, "", `package fixture; import "unsafe";var p unsafe.Pointer;var x int32;func conv(v int32)int32{return v};var result=`+tc.expr, 0)
		if err != nil {
			t.Fatal(err)
		}
		info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Uses: map[*ast.Ident]types.Object{}}
		conf := types.Config{Importer: importer.Default(), Sizes: types.SizesFor("gc", "arm64")}
		if _, err := conf.Check("fixture", fs, []*ast.File{f}, info); err != nil {
			t.Fatal(err)
		}
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			if id, ok := call.Fun.(*ast.Ident); ok && id.Name == "conv" {
				sel := ast.NewIdent("Int32FromInt32")
				info.Uses[sel] = types.NewFunc(0, types.NewPackage(tc.path, "libc"), sel.Name, nil)
				call.Fun = &ast.SelectorExpr{X: ast.NewIdent("libc"), Sel: sel}
			}
			return true
		})
		count := foldTree(f, info, regexp.MustCompile("^Int32FromInt32$"), conf.Sizes)
		if tc.want == "" {
			if count != 0 {
				t.Fatal(tc.expr)
			}
			continue
		}
		expr := f.Decls[4].(*ast.GenDecl).Specs[0].(*ast.ValueSpec).Values[0].(*ast.CallExpr)
		if len(expr.Args) == 2 {
			expr = expr.Args[1].(*ast.CallExpr)
		}
		if count != 1 || expr.Args[0].(*ast.BasicLit).Value != tc.want {
			t.Fatalf("unexpected fold for %s", tc.expr)
		}
	}
}
