package main

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"golang.org/x/tools/go/ast/astutil"
	"math/big"
	"regexp"
)

// wrapInteger preserves the runtime truncation of signed masks and pointer-sized sentinels.
func wrapInteger(value constant.Value, dst types.Type, sizes types.Sizes) constant.Value {
	t := dst.Underlying().(*types.Basic)
	if value.Kind() != constant.Int || t.Info()&types.IsInteger == 0 {
		panic("unexpected libc conversion")
	}
	bits := uint(sizes.Sizeof(dst) * 8)
	m := new(big.Int).Lsh(big.NewInt(1), bits)
	n, ok := new(big.Int).SetString(value.ExactString(), 10)
	if !ok {
		panic("expected integer")
	}
	n.Mod(n, m)
	if t.Info()&types.IsUnsigned == 0 && n.Bit(int(bits)-1) != 0 {
		n.Sub(n, m)
	}
	return constant.Make(n)
}

// evaluateInteger only handles pure operations and applies the original width at each step.
func evaluateInteger(x ast.Expr, info *types.Info, helper *regexp.Regexp, sizes types.Sizes) constant.Value {
	tv := info.Types[x]
	if tv.Value != nil {
		if tv.Value.Kind() == constant.Int {
			return tv.Value
		}
		return nil
	}
	if tv.Type == nil {
		return nil
	}
	t, ok := tv.Type.Underlying().(*types.Basic)
	if !ok || t.Info()&types.IsInteger == 0 || t.Info()&types.IsUntyped != 0 {
		return nil
	}
	var v constant.Value
	switch e := x.(type) {
	case *ast.ParenExpr:
		return evaluateInteger(e.X, info, helper, sizes)
	case *ast.CallExpr:
		if len(e.Args) != 1 {
			return nil
		}
		if !info.Types[e.Fun].IsType() {
			sel, ok := e.Fun.(*ast.SelectorExpr)
			if !ok || !helper.MatchString(sel.Sel.Name) {
				return nil
			}
			fn, ok := info.Uses[sel.Sel].(*types.Func)
			if !ok || fn.Pkg() == nil || fn.Pkg().Path() != "modernc.org/libc" {
				return nil
			}
		}
		v = evaluateInteger(e.Args[0], info, helper, sizes)
	case *ast.UnaryExpr:
		switch e.Op {
		case token.ADD, token.SUB, token.XOR:
		default:
			return nil
		}
		a := evaluateInteger(e.X, info, helper, sizes)
		if a != nil {
			v = constant.UnaryOp(e.Op, a, 0)
		}
	case *ast.BinaryExpr:
		switch e.Op {
		case token.ADD, token.SUB, token.MUL, token.OR, token.AND, token.XOR, token.AND_NOT, token.SHL, token.SHR:
		default:
			return nil
		}
		a := evaluateInteger(e.X, info, helper, sizes)
		if a == nil {
			return nil
		}
		b := evaluateInteger(e.Y, info, helper, sizes)
		if b == nil {
			return nil
		}
		if e.Op == token.SHL || e.Op == token.SHR {
			n, ok := constant.Uint64Val(b)
			if !ok || n > 64 {
				return nil
			}
			v = constant.Shift(a, e.Op, uint(n))
		} else {
			v = constant.BinaryOp(a, e.Op, b)
		}
	}
	if v == nil {
		return nil
	}
	return wrapInteger(v, t, sizes)
}

// foldTree handles the outermost integer expression first so wrapped offsets can be multiplied safely.
func foldTree(file *ast.File, info *types.Info, helper *regexp.Regexp, sizes types.Sizes) int {
	count := 0
	astutil.Apply(file, func(c *astutil.Cursor) bool {
		x, ok := c.Node().(ast.Expr)
		if !ok || info.Types[x].Value != nil {
			return true
		}
		t, ok := info.TypeOf(x).(*types.Basic)
		if !ok || t.Info()&types.IsInteger == 0 {
			return true
		}
		v := evaluateInteger(x, info, helper, sizes)
		if v == nil {
			return true
		}
		if t.Kind() == types.Uintptr && constant.BitLen(v) == int(sizes.Sizeof(t)*8) {
			if p, ok := c.Parent().(*ast.CallExpr); ok && len(p.Args) == 2 && p.Args[1] == x {
				if sel, ok := p.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "Add" {
					if b, ok := info.Uses[sel.Sel].(*types.Builtin); ok && b.Pkg() == types.Unsafe {
						t = types.Typ[types.Int]
						v = wrapInteger(v, t, sizes)
					}
				}
			}
		}
		value := &ast.BasicLit{Kind: token.INT, Value: v.ExactString()}
		c.Replace(&ast.CallExpr{Fun: ast.NewIdent(t.Name()), Args: []ast.Expr{value}})
		count++
		return false
	}, nil)
	return count
}
