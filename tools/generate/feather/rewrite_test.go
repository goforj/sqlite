package main

import (
	"go/ast"
	"go/constant"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

// TestParserScratch requires an isolated jump for every rule that can touch the frame.
func TestParserScratch(t *testing.T) {
	const source = `package foo
 func _yy_reduce(yyruleno uint32) {
 bp := tls.Alloc(48)
 defer tls.Free(48)
 switch yyruleno {
 case 1: goto skip
 case 2: goto use
 default: goto done
 }
 skip: ; goto done
 use: f(bp)
 done: return
 }`
	for _, tc := range []struct{ from, to string }{
		{"", ""},
		{"skip: ; goto done", "skip: ; goto use"},
		{"skip: ; goto done", "skip: ; f(0)"},
		{"case 2: goto use", "case 2: f(0)"},
		{"switch yyruleno", "switch other"},
		{"tls.Alloc", "tls.Other"},
		{"f(bp)", "f(other)"},
	} {
		t.Run(tc.to, func(t *testing.T) {
			file, err := parser.ParseFile(token.NewFileSet(), "", strings.Replace(source, tc.from, tc.to, 1), 0)
			if err != nil {
				t.Fatal(err)
			}
			fn := file.Decls[0].(*ast.FuncDecl)
			if tc.from != "" {
				defer func() {
					if recover() == nil {
						t.Error("unexpected parser layout accepted")
					}
				}()
				deferScratch(fn)
				return
			}
			deferScratch(fn)
			clause := fn.Body.List[1].(*ast.SwitchStmt).Body.List[0].(*ast.CaseClause)
			if len(clause.List) != 1 || clause.List[0].(*ast.BasicLit).Value != "2" || len(clause.Body) != 2 {
				t.Fatal("wrong scratch lifetime")
			}
		})
	}
}

// TestZeroFill leaves dynamic sizes, side effects and failing bounds checks to libc.
func TestZeroFill(t *testing.T) {
	for _, tc := range []struct {
		call    string
		rewrite bool
	}{
		{"libc.Xmemset(tls,p,0,64)", true},
		{"libc.X__builtin___memset_chk(tls,p,0,64,64)", true},
		{"libc.X__builtin___memset_chk(tls,p,0,64,63)", false},
		{"libc.Xmemset(tls,p,0,0)", false},
		{"libc.Xmemset(tls,p,0,2049)", false},
		{"libc.Xmemset(tls,p,1,32)", false},
		{"libc.Xmemset(tls,p,0,n)", false},
		{"libc.Xmemset(tls,p,0,32,40)", false},
		{"libc.Xmemset(next(),p,0,32)", false},
		{"other.Xmemset(tls,p,0,32)", false},
	} {
		t.Run(tc.call, func(t *testing.T) {
			expr, err := parser.ParseExpr(tc.call)
			if err != nil {
				t.Fatal(err)
			}
			call := expr.(*ast.CallExpr)
			sel := call.Fun.(*ast.SelectorExpr)
			name := sel.X.(*ast.Ident).Name
			pkg := types.NewPackage("modernc.org/"+name, name)
			info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Uses: map[*ast.Ident]types.Object{sel.Sel: types.NewFunc(0, pkg, sel.Sel.Name, nil)}}
			for _, a := range call.Args[2:] {
				if l, ok := a.(*ast.BasicLit); ok {
					info.Types[l] = types.TypeAndValue{Value: constant.MakeFromLiteral(l.Value, l.Kind, 0)}
				}
			}
			orig := &ast.ExprStmt{X: expr}
			if (zeroFill(orig, info) != orig) != tc.rewrite {
				t.Fatal("incorrect zero-fill decision")
			}
		})
	}
}
