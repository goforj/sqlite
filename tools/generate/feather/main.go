// Package main simplifies one target's generated SQLite Go files in a local module.
package main

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

// check stops generation before emitting a partially verified package.
func check(err error) {
	if err != nil {
		panic(err)
	}
}

// main resolves imports for the target, then simplifies only the pinned generated source.
func main() {
	var pkg struct {
		Dir     string
		GoFiles []string
		Imports []string
		Module  struct {
			Version, Sum string
			Replace      *struct{}
		}
	}
	const name = "modernc.org/sqlite/lib"
	data, err := exec.Command("go", "list", "-json", name).Output()
	check(err)
	check(json.Unmarshal(data, &pkg))
	if pkg.Module.Version != "v1.63.0" || pkg.Module.Replace != nil || pkg.Module.Sum != "h1:ClxazqRFNfr7XPHTVLbyzTVz2PjWPz+BfJNu2e8JDMs=" {
		panic("unexpected SQLite version")
	}
	if len(os.Args) != 2 {
		panic("expected output directory")
	}
	files := token.NewFileSet()
	var src []*ast.File
	for _, path := range pkg.GoFiles {
		f, err := parser.ParseFile(files, filepath.Join(pkg.Dir, path), nil, parser.SkipObjectResolution)
		check(err)
		comments, err := parser.ParseFile(token.NewFileSet(), filepath.Join(pkg.Dir, path), nil, parser.SkipObjectResolution|parser.ParseComments)
		check(err)
		for _, group := range comments.Comments {
			for _, c := range group.List {
				if strings.HasPrefix(c.Text, "//go:") && !strings.HasPrefix(c.Text, "//go:build ") {
					panic("review compiler directive before upgrading: " + c.Text)
				}
			}
		}

		src = append(src, f)
	}
	paths := map[string]string{}
	args := append([]string{"list", "-export", "-deps", "-f", "{{.ImportPath}} {{.Export}}"}, pkg.Imports...)
	data, err = exec.Command("go", args...).Output()
	check(err)
	for _, line := range strings.Split(string(data), "\n") {
		k, v, _ := strings.Cut(line, " ")
		paths[k] = v
	}
	lookup := func(path string) (io.ReadCloser, error) { return os.Open(paths[path]) }
	conf := types.Config{Importer: importer.ForCompiler(files, "gc", lookup)}
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Uses: map[*ast.Ident]types.Object{}, Implicits: map[ast.Node]types.Object{}, Defs: map[*ast.Ident]types.Object{}}
	_, err = conf.Check(name, files, src, info)
	check(err)
	helper := regexp.MustCompile(`^(Uint|Int)(8|16|32|64|ptr)From(Uint|Int)(8|16|32|64|ptr)$`)
	changed, blank := 0, 0
	refs := map[types.Object]int{}
	for _, obj := range info.Uses {
		refs[obj]++
	}
	for _, f := range src {
		ast.Inspect(f, func(n ast.Node) bool {
			if a, ok := n.(*ast.AssignStmt); ok {
				for _, lhs := range a.Lhs {
					if id, ok := lhs.(*ast.Ident); ok {
						refs[info.Uses[id]]--
					}
				}
			}
			return true
		})
	}
	fmt.Println("removed", prune(src, info))
	dir, err := filepath.Abs(os.Args[1])
	check(err)
	check(os.MkdirAll(dir, 0755))
	target, err := exec.Command("go", "env", "GOOS", "GOARCH").Output()
	check(err)
	sizes := types.SizesFor("gc", strings.Fields(string(target))[1])
	for _, f := range src {
		changed += foldTree(f, info, helper, sizes)
	}
	for _, f := range src {
		ast.Inspect(f, func(n ast.Node) bool {
			switch e := n.(type) {
			case *ast.BinaryExpr:
				simplifyRight(e, info)
			case *ast.CompositeLit:
				compactTable(e, info)
			case *ast.BlockStmt:
				list := e.List[:0]
				for _, stmt := range e.List {
					a, ok := stmt.(*ast.AssignStmt)
					if ok && a.Tok == token.ASSIGN && len(a.Lhs) == len(a.Rhs) && len(a.Lhs) > 0 {
						all := true
						for j, x := range a.Lhs {
							id, ok := x.(*ast.Ident)
							v, yes := a.Rhs[j].(*ast.Ident)
							if !ok || id.Name != "_" || !yes || refs[info.Uses[v]] < 2 {
								all = false
								break
							}
						}
						if all {
							blank += len(a.Lhs)
							for _, v := range a.Rhs {
								refs[info.Uses[v.(*ast.Ident)]]--
							}
							continue
						}
					}
					list = append(list, zeroFill(stmt, info))
				}
				e.List = list
			case *ast.CallExpr:
				// The pinned ccgo helper returns unsafe.Pointer(p) without additional checks.
				if id, ok := e.Fun.(*ast.Ident); ok && id.Name == "__ccgo_ptr" && len(e.Args) == 1 {
					if fn, ok := info.Uses[id].(*types.Func); ok && fn.Pkg().Path() == name && types.Identical(info.Types[e.Args[0]].Type, types.Typ[types.Uintptr]) {
						e.Fun = ast.NewIdent("unsafe.Pointer")
						return true
					}
				}
				sel, ok := e.Fun.(*ast.SelectorExpr)
				if !ok || len(e.Args) != 1 || !helper.MatchString(sel.Sel.Name) {
					return true
				}
				fn, ok := info.Uses[sel.Sel].(*types.Func)
				if !ok || fn.Pkg().Path() != "modernc.org/libc" {
					return true
				}
				sig := fn.Type().(*types.Signature)
				in, out := sig.Params().At(0).Type(), sig.Results().At(0).Type()
				arg := info.Types[e.Args[0]]
				// Fold at the helper boundary so negative sentinel values wrap at the target width.
				if arg.Value != nil {
					return true
				}
				if !types.Identical(arg.Type, in) {
					return true
				}
				e.Fun = ast.NewIdent(out.String())
				changed++
			}
			return true
		})
	}
	split(src, info, dir, strings.Fields(string(target)), pkg.Module.Version)
	fmt.Println("conversions", changed, "blank references", blank)
}
