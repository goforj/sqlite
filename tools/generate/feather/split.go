package main

import (
	"go/ast"
	"go/token"
	"go/types"
	"path/filepath"
)

// split indexes the bindings of complete declarations, including function values in tables.
func split(src []*ast.File, info *types.Info, dir string, target []string, version string) {
	owner := map[types.Object]int{}
	var decls []ast.Decl
	var nodes []node
	for _, f := range src {
		var list []ast.Decl
		for _, d := range f.Decls {
			if g, ok := d.(*ast.GenDecl); ok && g.Tok == token.VAR {
				for _, spec := range g.Specs {
					list = append(list, &ast.GenDecl{Tok: token.VAR, Specs: []ast.Spec{spec}})
				}
			} else {
				list = append(list, d)
			}
		}
		for _, d := range list {
			n := node{Size: int(d.End() - d.Pos())}
			bind := func(id *ast.Ident) {
				if id.Name == "_" {
					return
				}
				if n.Name == "" {
					n.Name = id.Name
				}
				n.Public = n.Public || id.IsExported()
				if o := info.Defs[id]; o != nil {
					owner[o] = len(decls)
				}
			}
			switch v := d.(type) {
			case *ast.FuncDecl:
				deferScratch(v)
				localCell(v, info)
				localCoordinate(v)
				branchFrame(v)
				if v.Recv != nil {
					panic("unexpected method")
				}
				bind(v.Name)
				n.Kind = "func"
			case *ast.GenDecl:
				if v.Tok == token.IMPORT {
					continue
				}
				n.Kind = v.Tok.String()
				for _, s := range v.Specs {
					switch spec := s.(type) {
					case *ast.TypeSpec:
						bind(spec.Name)
						n.DefinedType = n.DefinedType || !spec.Assign.IsValid()
					case *ast.ValueSpec:
						for _, id := range spec.Names {
							bind(id)
						}
					}
				}
			}
			if n.Kind == "func" {
				n.Size = 0
				ast.Inspect(d, func(a ast.Node) bool {
					if a != nil {
						n.Size += 4
					}
					return true
				})
			}
			nodes = append(nodes, n)
			decls = append(decls, d)
		}
	}
	for i, d := range decls {
		seen := map[int]bool{}
		ast.Inspect(d, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok {
				markStackCall(call, &nodes[i], owner, info)
			}
			if id, ok := n.(*ast.Ident); ok {
				if v, ok := info.Uses[id].(*types.Var); ok && v.IsField() && !v.Exported() {
					nodes[i].PrivateField = true
				}
				if idx, ok := owner[info.Uses[id]]; ok && idx != i && !seen[idx] {
					nodes[i].NeedsIdentity = nodes[i].NeedsIdentity || nodes[idx].DefinedType
					nodes[i].Deps = append(nodes[i].Deps, idx)
					seen[idx] = true
				}
			}
			return true
		})
	}
	// Reserve two packages for shared data and initialization.
	const partitions = 14
	boundCopies(nodes)
	selected := driverSurface(filepath.Join(dir, "../../driver"), owner)
	groups := plan(nodes, 18, partitions-2, extras(nodes, selected))
	balance(nodes, groups)
	singleRowReturning(nodes, decls)
	emit(nodes, decls, owner, groups, info, dir, target, version, selected)
}

// carriesLocal marks addresses and forwarded pointers whose escape analysis needs a direct call.
func carriesLocal(arg ast.Expr, info *types.Info) bool {
	local := false
	ast.Inspect(arg, func(n ast.Node) bool {
		switch e := n.(type) {
		case *ast.UnaryExpr:
			if e.Op == token.AND {
				local = true
			}
		case *ast.Ident:
			if v, ok := info.Uses[e].(*types.Var); ok && types.Identical(v.Type(), types.Typ[types.UnsafePointer]) {
				local = true
			}
		}
		return !local
	})
	return local
}

// markStackCall records the edges where indirect dispatch could move local buffers to the heap.
func markStackCall(call *ast.CallExpr, caller *node, owner map[types.Object]int, info *types.Info) {
	id, ok := call.Fun.(*ast.Ident)
	if !ok {
		return
	}
	fn, ok := info.Uses[id].(*types.Func)
	if !ok {
		return
	}
	j, ok := owner[fn]
	if !ok {
		return
	}
	sig := fn.Type().(*types.Signature)
	for k, arg := range call.Args {
		if k >= sig.Params().Len() {
			panic("review variadic SQLite call")
		}
		if types.Identical(sig.Params().At(k).Type(), types.Typ[types.UnsafePointer]) && carriesLocal(arg, info) {
			if caller.Stack == nil {
				caller.Stack = map[int]bool{}
			}
			caller.Stack[j] = true
			return
		}
	}
}
