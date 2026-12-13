package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const abiPath = "goforj.dev/sqlite/internal/abi"
const engineRoot = "goforj.dev/sqlite/internal/engine"
const enginePath = engineRoot + "/"

// driverNames reads actual selectors so comments and SQL strings cannot broaden the driver API.
func driverNames(src []byte) (map[string]bool, error) {
	f, err := parser.ParseFile(token.NewFileSet(), "sqlite.go", src, 0)
	if err != nil {
		return nil, err
	}
	names := map[string]bool{"SQLITE_CONSTRAINT_UNIQUE": true, "SQLITE_CONSTRAINT_PRIMARYKEY": true, "SQLITE_CONSTRAINT_FOREIGNKEY": true}
	alias := ""
	for _, spec := range f.Imports {
		if spec.Path.Value == `"`+abiPath+`"` && spec.Name != nil {
			alias = spec.Name.Name
		}
	}
	if alias == "" || alias == "_" || alias == "." {
		return nil, fmt.Errorf("driver ABI needs a named import")
	}
	ast.Inspect(f, func(n ast.Node) bool {
		if s, ok := n.(*ast.SelectorExpr); ok {
			if id, ok := s.X.(*ast.Ident); ok && id.Name == alias && id.Obj == nil {
				names[s.Sel.Name] = true
			}
		}
		return true
	})
	return names, nil
}

// driverSurface selects declaration roots by object identity and derives fallback aliases from their kinds.
func driverSurface(dir string, owner map[types.Object]int) map[int]bool {
	src, err := os.ReadFile(filepath.Join(dir, "sqlite.go"))
	check(err)
	names, err := driverNames(src)
	check(err)
	selected := map[int]bool{}
	var fallback []string
	for obj, i := range owner {
		name := obj.Name()
		if !names[name] {
			continue
		}
		delete(names, name)
		kind := "var"
		switch obj.(type) {
		case *types.Const:
			kind = "const"
		case *types.TypeName:
			kind = "type"
		case *types.Func:
		default:
			panic("unexpected driver dependency: " + name)
		}
		fallback = append(fallback, fmt.Sprintf("%s %s = upstream.%s\n", kind, name, name))
		selected[i] = true
	}
	if len(names) != 0 {
		panic(fmt.Sprint("missing bindings ", names))
	}
	sort.Strings(fallback)
	var text bytes.Buffer
	fmt.Fprintf(&text, "//go:build !(%s)\n\npackage sqlite3\nimport upstream %q\n", os.Getenv("ENGINE_TAGS"), "modernc.org/sqlite/lib")
	text.WriteString(strings.Join(fallback, ""))
	for _, path := range []string{filepath.Join(dir, "internal/abi"), filepath.Join(dir, "../sqlite/lib/bindings")} {
		writeSource(path, "other.go", text.Bytes())
	}
	return selected
}
