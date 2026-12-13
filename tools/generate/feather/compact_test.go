package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

// TestCompactTable verifies that implicit gaps, trailing zeros and sparse tables keep their indexes.
func TestCompactTable(t *testing.T) {
	for _, tc := range []struct {
		name, decl string
		dense      bool
	}{
		{"dense", "[40]int16{" + strings.Repeat("1,", 31) + "34:-5}", true},
		{"sparse", "[4096]int16{" + strings.Repeat("1,", 31) + "34:-5}", false},
		{"unordered", "[40]int16{" + strings.Repeat("1,", 30) + "34:2,31:4}", false},
		{"dynamic", "[40]int16{" + strings.Repeat("1,", 31) + "x}", false},
		{"float", "[40]float32{" + strings.Repeat("1,", 32) + "}", false},
		{"slice", "[]int16{" + strings.Repeat("1,", 32) + "}", false},
		{"small", "[2]int{0:3}", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			exp, info := typedExpr(t, tc.decl)
			lit := exp.(*ast.CompositeLit)
			old := &lit.Elts[0]
			compactTable(lit, info)
			if !tc.dense {
				if old != &lit.Elts[0] {
					t.Fatal("unexpected table rewrite")
				}
				return
			}
			if len(lit.Elts) != 35 || lit.Elts[31].(*ast.BasicLit).Value != "0" || lit.Elts[34].(*ast.BasicLit).Value != "-5" {
				t.Fatal("table indexes changed")
			}
		})
	}
}

// typedExpr checks the same typed input tree the generator receives.
func typedExpr(t *testing.T, expr string) (ast.Expr, *types.Info) {
	t.Helper()
	files := token.NewFileSet()
	file, err := parser.ParseFile(files, "", "package sample; var x int16; var y="+expr, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Uses: map[*ast.Ident]types.Object{}}
	if _, err := new(types.Config).Check("sample", files, []*ast.File{file}, info); err != nil {
		t.Fatal(err)
	}
	return file.Decls[1].(*ast.GenDecl).Specs[0].(*ast.ValueSpec).Values[0], info
}

// TestSimplifyRight requires a runtime left operand so constant overflow rules cannot change.
func TestSimplifyRight(t *testing.T) {
	for expr, want := range map[string]bool{"x+int16(3)": true, "x<<uint(3)": true, "int16(1)+int16(3)": false, "x+int16(x)": false, "x+3": false, "x+int16(-3)": true} {
		e, info := typedExpr(t, expr)
		b := e.(*ast.BinaryExpr)
		old := b.Y
		simplifyRight(b, info)
		if (b.Y != old) != want {
			t.Errorf("unexpected simplification for %s", expr)
		}
	}
}

// TestIntegerHelper limits folding to the pinned identity conversion and preserves runtime errors.
func TestIntegerHelper(t *testing.T) {
	for _, tc := range []struct {
		path, expr string
		want       bool
	}{
		{"modernc.org/libc", "x+conv(7)", true},
		{"modernc.org/libc", "x/conv(0)", false},
		{"modernc.org/libc", "x%conv(0)", false},
		{"modernc.org/libc", "x<<conv(-1)", false},
		{"modernc.org/libc", "x==conv(-1)", true},
		{"other/libc", "x+conv(7)", false},
	} {
		t.Run(tc.expr, func(t *testing.T) {
			files := token.NewFileSet()
			file, err := parser.ParseFile(files, "", "package fixture; var x int32; func conv(n int32)int32{return n};var y="+tc.expr, 0)
			if err != nil {
				t.Fatal(err)
			}
			info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Uses: map[*ast.Ident]types.Object{}}
			if _, err := new(types.Config).Check("fixture", files, []*ast.File{file}, info); err != nil {
				t.Fatal(err)
			}
			b := file.Decls[2].(*ast.GenDecl).Specs[0].(*ast.ValueSpec).Values[0].(*ast.BinaryExpr)
			call := b.Y.(*ast.CallExpr)
			sel := ast.NewIdent("Int32FromInt32")
			info.Uses[sel] = types.NewFunc(0, types.NewPackage(tc.path, "libc"), sel.Name, nil)
			call.Fun = &ast.SelectorExpr{X: ast.NewIdent("libc"), Sel: sel}
			simplifyRight(b, info)
			if (b.Y != call) != tc.want {
				t.Fatal("unexpected helper rewrite")
			}
		})
	}
}
