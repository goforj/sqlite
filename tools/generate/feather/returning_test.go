package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

// TestSingleRowReturning guards the pinned opcode sequences against missing,
// duplicated and nonadjacent instructions during upstream upgrades.
func TestSingleRowReturning(t *testing.T) {
	for name, pass := range returningPasses() {
		var source []string
		for key := range pass.edits {
			source = append(source, key)
		}
		full := strings.Join(source, "\n")
		for _, tc := range []struct {
			name, source string
			reject       bool
		}{
			{"complete", full, false},
			{"missing", strings.Join(source[1:], "\n"), true},
			{"duplicate", full + "\n" + source[0], true},
			{"interrupted", strings.Replace(full, "\n_sqlite3VdbeAddOp3(tls, v, int32(OP_Insert),", "\nother()\n_sqlite3VdbeAddOp3(tls, v, int32(OP_Insert),", 1), name == "_codeReturningTrigger"},
		} {
			t.Run(name+"/"+tc.name, func(t *testing.T) {
				f, err := parser.ParseFile(token.NewFileSet(), "", "package p\nfunc "+name+"(){"+tc.source+"}", parser.SkipObjectResolution)
				if err != nil {
					t.Fatal(err)
				}
				fn := f.Decls[0].(*ast.FuncDecl)
				defer func() {
					if v := recover(); (v != nil) != tc.reject {
						t.Fatalf("unexpected rewrite outcome %v", v)
					}
				}()
				rewriteReturning(fn, pass.edits)
			})
		}
	}
}

// TestReturningInputs rejects changed compiler symbols before their ASTs are edited.
func TestReturningInputs(t *testing.T) {
	var funcs []node
	for name := range returningPasses() {
		funcs = append(funcs, node{Name: name, Kind: "func"})
	}
	for _, tc := range []struct {
		name  string
		nodes []node
		want  string
	}{
		{"missing compiler", nil, "review SQLite RETURNING compiler"},
		{"missing dependency", funcs, "review SQLite RETURNING dependency"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				message, ok := recover().(string)
				if !ok || !strings.HasPrefix(message, tc.want) {
					t.Fatalf("expected %q, got %q", tc.want, message)
				}
			}()
			singleRowReturning(tc.nodes, nil)
		})
	}
}
