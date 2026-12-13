package main

import (
	"go/constant"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestDriverNames protects the import boundary from comments, literals and shadowed receivers.
func TestDriverNames(t *testing.T) {
	src := "package sqlite\nimport db \"" + abiPath + "\"\n" + `
// db.Fake
var _ = "db.Literal"
var _ = db.Real
func f(db T){ db.Shadow() }
`
	names, err := driverNames([]byte(src))
	if err != nil || !names["Real"] || names["Shadow"] || names["Literal"] || names["Fake"] || len(names) != 4 {
		t.Fatal(names, err)
	}
	for _, s := range []string{"!", "package p", "package p;import _ \"" + abiPath + "\"", "package p;import . \"" + abiPath + "\""} {
		if _, err := driverNames([]byte(s)); err == nil {
			t.Fatal("accepted", s)
		}
	}
}

// TestDriverSurface checks type aliases and function values on targets using upstream SQLite.
func TestDriverSurface(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "driver")
	if err := os.Mkdir(dir, 0755); err != nil {
		t.Fatal(err)
	}
	src := "package sqlite\nimport db \"" + abiPath + "\"\nvar _ db.Value\nvar _ = db.Open\n"
	if err := os.WriteFile(filepath.Join(dir, "sqlite.go"), []byte(src), 0644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ENGINE_TAGS", "linux && amd64")
	owner := map[types.Object]int{
		types.NewFunc(0, nil, "Open", nil): 3, types.NewTypeName(0, nil, "Value", types.Typ[types.Uintptr]): 4,
	}
	for i, n := range []string{"UNIQUE", "PRIMARYKEY", "FOREIGNKEY"} {
		owner[types.NewConst(token.NoPos, nil, "SQLITE_CONSTRAINT_"+n, types.Typ[types.Int], constant.MakeInt64(0))] = i
	}
	if got := driverSurface(dir, owner); len(got) != 5 || !got[4] || !got[3] {
		t.Fatal(got)
	}
	for _, rel := range []string{"internal/abi", "../sqlite/lib/bindings"} {
		data, err := os.ReadFile(filepath.Join(dir, rel, "other.go"))
		if err != nil || !strings.Contains(string(data), "type Value = upstream.Value") || !strings.Contains(string(data), "var Open = upstream.Open") {
			t.Fatal(string(data), err)
		}
	}
}
