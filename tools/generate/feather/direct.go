package main

import (
	"bytes"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"golang.org/x/tools/go/ast/astutil"
	"path/filepath"
	"strings"
)

// directDriver routes public calls through ordinary imports after the planner assigns their owners.
func directDriver(driver, file string, nodes []node, groups []string, selected map[int]bool) {
	owners := map[string]string{}
	for i := range selected {
		if nodes[i].Kind == "func" {
			owners[nodes[i].Name] = groups[i]
		}
	}
	files := token.NewFileSet()
	f, err := parser.ParseFile(files, filepath.Join(driver, "sqlite.go"), nil, parser.ParseComments)
	check(err)
	// The staging script reserves the original file for fallback platforms.
	if len(f.Comments) == 0 || !strings.HasPrefix(f.Comments[0].List[0].Text, "//go:build !(") {
		panic("missing driver fallback constraint")
	}
	f.Comments = f.Comments[1:]
	alias := ""
	for _, imp := range f.Imports {
		if imp.Path.Value == "\""+abiPath+"\"" {
			alias = imp.Name.Name
		}
	}
	ast.Inspect(f, func(n ast.Node) bool {
		s, ok := n.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		id, ok := s.X.(*ast.Ident)
		if !ok || id.Obj != nil || id.Name != alias {
			return true
		}
		if name := owners[s.Sel.Name]; name != "" {
			id.Name = name
			astutil.AddImport(files, f, enginePath+name)
		}
		return true
	})
	var b bytes.Buffer
	check(format.Node(&b, files, f))
	writeSource(driver, "calls_"+file, b.Bytes())

}
