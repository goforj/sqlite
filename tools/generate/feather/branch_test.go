package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

// TestConditionalFrames guards against moving a scratch lifetime across multiple paths.
func TestConditionalFrames(t *testing.T) {
	for _, test := range []struct {
		body string
		want bool
	}{
		{"if bad {log(bp)}", true},
		{"if good {return} else {log(bp)}", true},
		{"if bad {log(bp)}; f(bp)", false},
		{"if bad {log(bp)} else {f(bp)}", false},
		{"if bad {log(bp)}; defer f()", false},
		{"if bad {log(bp)}; goto end; end: return", false},
		{"if f(bp) {return}", false},
		{"if bad {func(){log(bp)}()}", false},
		{"f(bp)", false},
	} {
		t.Run(test.body, func(t *testing.T) {
			src := "package fixture; func f(){bp:=tls.Alloc(16); defer tls.Free(16);" + test.body + "}"
			file, err := parser.ParseFile(token.NewFileSet(), "", src, 0)
			if err != nil {
				t.Fatal(err)
			}
			fn := file.Decls[0].(*ast.FuncDecl)
			if branchFrame(fn) != test.want {
				t.Fatal("wrong scratch placement")
			}
		})
	}
}
