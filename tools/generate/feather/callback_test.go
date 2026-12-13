package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

// TestCallbackIdentity requires one descriptor when a function value crosses packages.
func TestCallbackIdentity(t *testing.T) {
	for _, tc := range []struct {
		name                       string
		public, split, clone, want bool
	}{
		{"private", false, false, false, false},
		{"exported", true, false, false, true},
		{"two owners", false, true, false, true},
		{"copied caller", false, false, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fset := token.NewFileSet()
			file, err := parser.ParseFile(fset, "fixture.go", "package fixture; func fn(){}; func first(){_ = fn}; func second(){_ = fn; fn()}", 0)
			if err != nil {
				t.Fatal(err)
			}
			info := &types.Info{Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{}}
			if _, err := new(types.Config).Check("fixture", fset, []*ast.File{file}, info); err != nil {
				t.Fatal(err)
			}
			obj := info.Defs[file.Decls[0].(*ast.FuncDecl).Name]
			nodes := []node{{Kind: "func", Name: "fn", Public: tc.public}, {Kind: "func", Deps: []int{0}}, {Kind: "func", Deps: []int{0}}}
			groups := []string{"home", "one", "one"}
			if tc.split {
				groups[2] = "two"
			}
			u := new(unit)
			refs := canonicalCallbacks(nodes, file.Decls, map[types.Object]int{obj: 0}, groups, info, func(string) *unit { return u }, map[string]map[int]bool{"two": {1: tc.clone}})
			if (len(refs) == 2) != tc.want || (u.body.Len() > 0) != tc.want {
				t.Fatalf("unexpected descriptor bindings %v", refs)
			}
			if (len(nodes[1].Deps) == 0) != tc.want || len(nodes[2].Deps) != 1 {
				t.Fatal("wrong direct dependencies", nodes)
			}
			call := file.Decls[2].(*ast.FuncDecl).Body.List[1].(*ast.ExprStmt).X.(*ast.CallExpr)
			if call.Fun.(*ast.Ident).Name != "fn" {
				t.Error("direct call was rewritten")
			}
		})
	}
}
