package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/token"
	"go/types"
	"slices"
	"strings"
)

// flat confines symbol binding to declarations generated from the same typed module.
func flat(nodes []node, decls []ast.Decl, owner map[types.Object]int, groups []string, info *types.Info, units map[string]*unit, get func(string) *unit, selected map[int]bool) {
	for i, n := range nodes {
		if n.NeedsIdentity && n.Kind == "func" && n.Name != "init" {
			groups[i] = "sqlbase"
		}
		if n.Name == "init" {
			groups[i] = "sqlinit"
			decls[i].(*ast.FuncDecl).Name.Name = fmt.Sprintf("Init%d", i)
		}
		if n.Kind == "func" && n.Name != "" && groups[i] == "sqlite3" {
			groups[i] = "sqlinit"
		}
		if n.Kind != "type" && n.Kind != "const" {
			get(groups[i])
		}
	}
	initUnit := get("sqlinit")
	copies := map[string]map[int]bool{}
	for name := range units {
		copies[name] = localBodies(nodes, groups, name)
	}
	callbacks := canonicalCallbacks(nodes, decls, owner, groups, info, get, copies)
	// A helper copied into every caller only needs a separate body for an external reference.
	required := map[int]bool{}
	for i, n := range nodes {
		if n.Kind != "func" {
			for _, j := range n.Deps {
				required[j] = true
			}
		}
		for _, j := range callbacks[i] {
			required[j] = true
		}
	}
	for group, u := range units {
		seen := map[int]bool{}
		clone := copies[group]
		var need func(int)
		need = func(i int) {
			if seen[i] {
				return
			}
			seen[i] = true
			n := nodes[i]
			d := decls[i]
			dest := groups[i]
			if !clone[i] && dest != group && n.Kind != "const" && n.Kind != "type" {
				if n.Name == "init" {
					return
				}
				if group == "sqlinit" && n.Name == "Xsqlite3_version" {
					fmt.Fprintf(&u.body, "\n//go:linkname %s %s.%s\n", n.Name, engineRoot, n.Name)
					check(format.Node(&u.body, token.NewFileSet(), d))
					u.body.WriteString("\n\n")
					u.imports["unsafe"] = "unsafe"
					return
				}
				u.link(n, d, dest, info, owner, need)
				return
			}
			for _, j := range n.Deps {
				need(j)
			}
			ast.Inspect(d, func(a ast.Node) bool {
				if id, ok := a.(*ast.Ident); ok {
					if id.Name == "unsafe.Pointer" {
						u.imports["unsafe"] = "unsafe"
					}
					if pkg, ok := info.Uses[id].(*types.PkgName); ok {
						u.imports[pkg.Name()] = pkg.Imported().Path()
					}
				}
				return true
			})
		}
		for i, n := range nodes {
			if small(n) && !n.Public && !required[i] && n.Name != "init" {
				continue
			}
			if (n.Kind != "const" && n.Kind != "type" && groups[i] == group) || (group == "sqlite3" && n.Public) || (group == "typesOnly" && selected[i] && n.Kind != "func") || (group == "abi" && (selected[i] || n.Public && n.Kind == "var")) {
				need(i)
			}
		}
		u.bindCallbacks(group, nodes, decls, groups, info, callbacks, seen, clone, owner, need)
		var body bytes.Buffer
		for i, n := range nodes {
			if !seen[i] || (!clone[i] && groups[i] != group && n.Kind != "const" && n.Kind != "type") {
				continue
			}
			if n.DefinedType && groups[i] != group {
				panic("named type crosses partitions: " + n.Name + " in " + group)
			}
			if group == "sqlite3" && n.Name == "Xsqlite3_version" {
				id := decls[i].(*ast.GenDecl).Specs[0].(*ast.ValueSpec).Names[0]
				fmt.Fprintf(&body, "var %s %s", n.Name, u.signature(info.Defs[id]))
			} else {
				check(format.Node(&body, token.NewFileSet(), decls[i]))
			}
			body.WriteString("\n\n")
		}
		u.body.Write(body.Bytes())
	}
	initUnit.imports["sync"] = "sync"
	initUnit.body.WriteString("\nvar initialize sync.Once\n\n// Initialize preserves upstream initialization order when both driver and library are imported.\nfunc Initialize(){ initialize.Do(func(){\n")
	for i, n := range nodes {
		if n.Name == "init" {
			fmt.Fprintf(&initUnit.body, "Init%d()\n", i)
		}
	}
	initUnit.body.WriteString("}) }\n")
}

// signature uses the original typed object for both declarations of a cross-package symbol.
func (u *unit) signature(obj types.Object) string {
	return types.TypeString(obj.Type(), func(p *types.Package) string {
		if p == obj.Pkg() {
			return ""
		}
		u.imports[p.Name()] = p.Path()
		return p.Name()
	})
}

// link binds peers generated in this pass only. No runtime or third-party private symbols are used.
func (u *unit) link(n node, d ast.Decl, dest string, info *types.Info, owner map[types.Object]int, need func(int)) {
	var id *ast.Ident
	if f, ok := d.(*ast.FuncDecl); ok {
		id = f.Name
	} else {
		g := d.(*ast.GenDecl)
		if len(g.Specs) != 1 || len(g.Specs[0].(*ast.ValueSpec).Names) != 1 {
			panic(n.Name)
		}
		id = g.Specs[0].(*ast.ValueSpec).Names[0]
	}
	obj := info.Defs[id]
	signatureTypes(obj, owner, need)
	path := engineRoot
	if dest != "sqlite3" {
		path = enginePath + dest
	}
	u.imports["unsafe"] = "unsafe"
	sig := u.signature(obj)
	fmt.Fprintf(&u.body, "\n//go:linkname %s %s.%s\n", n.Name, path, n.Name)
	if n.Kind == "func" {
		fmt.Fprintf(&u.body, "func %s%s\n", n.Name, strings.TrimPrefix(sig, "func"))
	} else {
		fmt.Fprintf(&u.body, "var %s %s\n", n.Name, sig)
	}

}

// signatureTypes keeps referenced aliases available without importing another engine partition.
func signatureTypes(obj types.Object, owner map[types.Object]int, need func(int)) {
	var visit func(types.Type)
	visit = func(t types.Type) {
		switch v := t.(type) {
		case *types.Alias:
			if j, ok := owner[v.Obj()]; ok {
				need(j)
			}
		case *types.Named:
			if j, ok := owner[v.Obj()]; ok {
				need(j)
			}
		case *types.Array:
			visit(v.Elem())
		case *types.Pointer:
			visit(v.Elem())
		case *types.Struct:
			for j := 0; j < v.NumFields(); j++ {
				visit(v.Field(j).Type())
			}
		case *types.Signature:
			visit(v.Params())
			visit(v.Results())
		case *types.Tuple:
			for j := 0; j < v.Len(); j++ {
				visit(v.At(j).Type())
			}
		}
	}
	visit(obj.Type())
}

// canonicalCallbacks ensures that all references to a function value share one descriptor.
// SQLite compares destructor pointers, so helpers duplicated for inlining cannot supply their own.
func canonicalCallbacks(nodes []node, decls []ast.Decl, owner map[types.Object]int, groups []string, info *types.Info, get func(string) *unit, copies map[string]map[int]bool) map[int][]int {
	callbacks := map[int][]int{}
	type reference struct {
		id     *ast.Ident
		caller int
	}
	refs := map[int][]reference{}
	called := map[[2]int]bool{}
	for i, d := range decls {
		direct := map[*ast.Ident]bool{}
		ast.Inspect(d, func(a ast.Node) bool {
			if call, ok := a.(*ast.CallExpr); ok {
				if id, ok := call.Fun.(*ast.Ident); ok {
					direct[id] = true
					if idx, ok := owner[info.Uses[id]]; ok {
						called[[2]int{i, idx}] = true
					}
				}
			}
			id, ok := a.(*ast.Ident)
			if !ok || direct[id] {
				return true
			}
			idx, ok := owner[info.Uses[id]]
			if !ok || nodes[idx].Kind != "func" {
				return true
			}
			refs[idx] = append(refs[idx], reference{id, i})
			return true
		})
	}
	// A private callback seen in one package already has a single function descriptor.
	for idx, n := range nodes {
		uses := refs[idx]
		if len(uses) == 0 {
			continue
		}
		family := groups[uses[0].caller]
		shared := n.Public
		for _, ref := range uses {
			if groups[ref.caller] != family {
				shared = true
			}
			for g, local := range copies {
				if g != family && local[ref.caller] {
					shared = true
				}
			}
		}
		if !shared {
			continue
		}
		key := "callback" + n.Name + "()"
		for _, ref := range uses {
			ref.id.Name = key
			callbacks[ref.caller] = append(callbacks[ref.caller], idx)
		}
		u := get(groups[idx])
		fmt.Fprintf(&u.body, "func %s %s {return %s}\n", key, u.signature(info.Uses[uses[0].id]), n.Name)
	}
	// A rewritten value uses the factory alone unless this caller also invokes the function.
	for i, targets := range callbacks {
		nodes[i].Deps = slices.DeleteFunc(nodes[i].Deps, func(j int) bool { return !called[[2]int{i, j}] && slices.Contains(targets, j) })
	}
	return callbacks
}

// bindCallbacks exposes each referenced callback factory once per importing partition.
func (u *unit) bindCallbacks(group string, nodes []node, decls []ast.Decl, groups []string, info *types.Info, callbacks map[int][]int, seen, clone map[int]bool, owner map[types.Object]int, need func(int)) {
	emitted := map[int]bool{}
	for i := range nodes {
		if seen[i] && (clone[i] || groups[i] == group) {
			for _, j := range callbacks[i] {
				if groups[j] != group && !emitted[j] {
					emitted[j] = true
					obj := info.Defs[decls[j].(*ast.FuncDecl).Name]
					signatureTypes(obj, owner, need)
					key := "callback" + nodes[j].Name
					u.imports["unsafe"] = "unsafe"
					fmt.Fprintf(&u.body, "\n//go:linkname %s %s%s.%s\nfunc %s() %s\n", key, enginePath, groups[j], key, key, u.signature(obj))
				}
			}
		}
	}
}
