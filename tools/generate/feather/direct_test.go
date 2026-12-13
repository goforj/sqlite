package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestDirectDriver prevents a local receiver from being rewritten as an engine call.
func TestDirectDriver(t *testing.T) {
	dir := t.TempDir()
	source := "//go:build !(darwin && arm64)\n\n// Copyright fixture\npackage sqlite\nimport db \"" + abiPath + "\"\nfunc test(){db.Open(db.ReadOnly)}\nfunc shadow(db T){db.Open()}\n"
	if err := os.WriteFile(filepath.Join(dir, "sqlite.go"), []byte(source), 0644); err != nil {
		t.Fatal(err)
	}
	directDriver(dir, "sqlite_darwin_arm64.go", []node{{Name: "Open", Kind: "func"}, {Name: "ReadOnly", Kind: "const"}}, []string{"sqlpart3", "sqlbase"}, map[int]bool{0: true, 1: true})
	data, err := os.ReadFile(filepath.Join(dir, "calls_sqlite_darwin_arm64.go"))
	if err != nil {
		t.Fatal(err)
	}
	s := string(data)
	for _, want := range []string{"// Copyright fixture", "sqlpart3.Open(db.ReadOnly)", "db.Open()", enginePath + "sqlpart3"} {
		if !strings.Contains(s, want) {
			t.Fatal(want, s)
		}
	}
	if strings.Contains(s, "//go:build !(") {
		t.Fatal(s)
	}
}

// TestMissingFallback rejects a source that would define the same driver twice.
func TestMissingFallback(t *testing.T) {
	d := t.TempDir()
	if err := os.WriteFile(filepath.Join(d, "sqlite.go"), []byte("package sqlite"), 0644); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if recover() != "missing driver fallback constraint" {
			t.Fatal("unexpected fallback check")
		}
	}()
	directDriver(d, "sqlite_darwin_arm64.go", nil, nil, nil)
}
