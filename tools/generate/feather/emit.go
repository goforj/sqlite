package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/types"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type unit struct {
	imports map[string]string
	body    bytes.Buffer
	binds   bytes.Buffer
}

// emit preserves the original public import path and keeps init functions in upstream file order.
func emit(nodes []node, decls []ast.Decl, owner map[types.Object]int, groups []string, info *types.Info, dir string, target []string, version string, selected map[int]bool) {
	units := map[string]*unit{}
	get := func(name string) *unit {
		if units[name] == nil {
			units[name] = &unit{imports: map[string]string{}}
		}
		return units[name]
	}
	root := get("sqlite3")
	driver := filepath.Join(dir, "../../driver")
	abi := get("abi")
	typesOnly := get("typesOnly")

	flat(nodes, decls, owner, groups, info, units, get, selected)
	file := "sqlite_" + strings.Join(target, "_") + ".go"
	glue := &unit{imports: map[string]string{"sqlinit": enginePath + "sqlinit"}}
	glue.binds.WriteString("sqlinit.Initialize()\n")
	for name, u := range units {
		if name == "sqlite3" || name == "abi" || name == "typesOnly" {
			continue
		}
		if name == "sqlextra" {
			root.imports["_:sqlextra"] = enginePath + name
		} else if name != "sqlinit" {
			glue.imports["_:"+name] = enginePath + name
		}
		u.write(filepath.Join(dir, "engine", name), file, name, target, version)
	}
	root.imports["_:bindings"] = "modernc.org/sqlite/lib/bindings"
	root.write(dir, file, "sqlite3", target, version)
	glue.write(driver, file, "sqlite", target, version)
	directDriver(driver, file, nodes, groups, selected)
	typesOnly.write(filepath.Join(driver, "internal/abi"), file, "sqlite3", target, version)
	for key, path := range glue.imports {
		abi.imports[key] = path
	}
	abi.binds.WriteString(glue.binds.String())
	abi.write(filepath.Join(dir, "bindings"), file, "sqlite3", target, version)
}

// write gives the same imports a stable order on every generator run.
func (u *unit) write(path, file, name string, target []string, version string) {
	var buf bytes.Buffer
	fmt.Fprintf(&buf, "//go:build %s && %s\n\n// Code generated from modernc.org/sqlite %s. DO NOT EDIT.\npackage %s\nimport (\n", target[0], target[1], version, name)
	var keys []string
	for k := range u.imports {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		alias, _, _ := strings.Cut(k, ":")
		fmt.Fprintf(&buf, "%s %q\n", alias, u.imports[k])
	}
	buf.WriteString(")\n")
	if u.imports["unsafe"] != "" {
		buf.WriteString("var _ unsafe.Pointer\n")
	}
	if u.binds.Len() > 0 {
		fmt.Fprintf(&buf, "func init(){\n%s}\n", u.binds.String())
	}
	buf.Write(u.body.Bytes())
	writeSource(path, file, buf.Bytes())
}

// writeSource validates generated syntax before publishing a target file.
func writeSource(path, file string, src []byte) {
	b, err := format.Source(src)
	check(err)
	check(os.MkdirAll(path, 0755))
	check(os.WriteFile(filepath.Join(path, file), b, 0644))
}
