package main

import (
	"go/ast"
	"go/token"
	"go/types"
)

// prune keeps all exported symbols, initializers and their transitive dependencies.
func prune(files []*ast.File, info *types.Info) int {
	decls := map[types.Object]ast.Decl{}
	keep := map[ast.Decl]bool{}
	var queue []ast.Decl
	for _, f := range files {
		for _, d := range f.Decls {
			root := false
			bind := func(id *ast.Ident) {
				decls[info.Defs[id]] = d
				if id.IsExported() {
					root = true
				}
			}
			switch v := d.(type) {
			case *ast.FuncDecl:
				bind(v.Name)
				root = root || v.Recv != nil || v.Name.Name == "init"
			case *ast.GenDecl:
				root = v.Tok == token.IMPORT || v.Tok == token.VAR
				for _, s := range v.Specs {
					switch z := s.(type) {
					case *ast.ValueSpec:
						for _, id := range z.Names {
							bind(id)
						}
					case *ast.TypeSpec:
						bind(z.Name)
					}
				}
			}
			if root {
				keep[d] = true
				queue = append(queue, d)
			}
		}
	}
	for len(queue) > 0 {
		d := queue[0]
		queue = queue[1:]
		ast.Inspect(d, func(n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok {
				dep := decls[info.Uses[id]]
				if dep != nil && !keep[dep] {
					keep[dep] = true
					queue = append(queue, dep)
				}
			}
			return true
		})
	}
	removed := 0
	for _, f := range files {
		decl := f.Decls[:0]
		for _, d := range f.Decls {
			if keep[d] {
				decl = append(decl, d)
			} else {
				removed++
			}
		}
		f.Decls = decl
	}
	return removed
}
