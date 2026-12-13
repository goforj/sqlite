package main

import "testing"

// TestBoundCopies keeps stack-sensitive calls local even when a helper exceeds the copying budget.
func TestBoundCopies(t *testing.T) {
	n := []node{
		{Name: "a", Kind: "func", Size: 400, Deps: []int{1}},
		{Name: "b", Kind: "func", Size: 80, Deps: []int{2}, Stack: map[int]bool{2: true}},
		{Name: "c", Kind: "func", Size: 960},
		{Name: "d", Kind: "func", Size: 72, Deps: []int{2}},
	}
	boundCopies(n)
	if small(n[1]) || !small(n[3]) {
		t.Fatal("copy budget ignored transitive stack requirements")
	}
	if len(expand(n, []int{0})) != 1 || len(expand(n, []int{1})) != 2 {
		t.Fatal("mandatory stack edge lost")
	}
}
