package main

import (
	"reflect"
	"testing"
)

// TestDependencyPlacement checks cycle handling, sharing, and order across repeated plans.
func TestDependencyPlacement(t *testing.T) {
	nodes := []node{
		{Name: "Shared", Kind: "var", Public: true},
		{Name: "readsShared", Kind: "func", Deps: []int{0, 2}},
		{Name: "cycle", Kind: "func", Deps: []int{1}},
		{Name: "utility", Kind: "func"},
		{Name: "left", Kind: "func", Size: 12, Deps: []int{3, 5}},
		{Name: "leftAgain", Kind: "func", Size: 2, Deps: []int{4}},
		{Name: "right", Kind: "func", Size: 10, Deps: []int{3}},
		{Name: "init", Kind: "func", Deps: []int{6}},
	}
	got := plan(nodes, 2, 2, nil)
	if got[0] != "sqlite3" || got[1] != "sqlite3" || got[2] == "sqlite3" || got[3] != "sqlbase" || got[7] != "sqlite3" || !reflect.DeepEqual(got, plan(nodes, 2, 2, nil)) {
		t.Fatalf("unexpected package placement %v", got)
	}
}

// TestEqualWeights guards deterministic placement when the input contains many similar helpers.
func TestEqualWeights(t *testing.T) {
	nodes := []node{{Kind: "func", Size: 1}, {Kind: "func", Size: 1}, {Kind: "func", Size: 1}}
	got := plan(nodes, 5, 2, nil)
	if !reflect.DeepEqual(got, []string{"sqlpart0", "sqlpart1", "sqlpart0"}) {
		t.Fatalf("unexpected plan %v", got)
	}
}

// TestTransitiveStackCalls prevents escape analysis regressions across indirect calls.
func TestTransitiveStackCalls(t *testing.T) {
	nodes := []node{
		{Name: "parser", Kind: "func", Size: 12000, Deps: []int{1}, Stack: map[int]bool{1: true}},
		{Name: "forward", Kind: "func", Size: 8000, Deps: []int{2}, Stack: map[int]bool{2: true}},
		{Name: "consume", Kind: "func", Size: 9000},
		{Name: "other", Kind: "func", Size: 10000},
	}
	got := plan(nodes, 10, 3, nil)
	if got[0] != got[1] || got[1] != got[2] || got[3] == got[0] {
		t.Fatal(got)
	}
}

// TestLocalBodies keeps a stack address local even when the callee is assigned to another package.
func TestLocalBodies(t *testing.T) {
	nodes := []node{
		{Name: "caller", Kind: "func", Deps: []int{1, 3, 4, 5}, Stack: map[int]bool{1: true}},
		{Name: "useBuffer", Kind: "func", Size: 900, Deps: []int{2}, Stack: map[int]bool{2: true}},
		{Name: "writeBuffer", Kind: "func", Size: 600},
		{Name: "internalHelper", Kind: "func", Size: 156},
		{Name: "Public", Kind: "func", Size: 64, Public: true},
		{Name: "largerHelper", Kind: "func", Size: 160},
	}
	bodies := localBodies(nodes, []string{"first", "second", "third", "second", "third", "second"}, "first")
	if !reflect.DeepEqual(bodies, map[int]bool{0: true, 1: true, 2: true, 3: true, 4: true}) {
		t.Fatalf("unexpected local function set: %v", bodies)
	}
}

// TestNamedTypeIdentity prevents a private panic value from being recreated in a caller's package.
func TestNamedTypeIdentity(t *testing.T) {
	nodes := []node{
		{Name: "caller", Kind: "func", Deps: []int{1}},
		{Name: "inject", Kind: "func", Size: 60, NeedsIdentity: true, Deps: []int{2}},
		{Name: "fault", Kind: "type", DefinedType: true},
	}
	bodies := localBodies(nodes, []string{"caller", "sqlbase", "sqlbase"}, "caller")
	if bodies[1] {
		t.Fatal("cloning inject would change the panic type")
	}
}
