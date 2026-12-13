package main

import (
	"reflect"
	"testing"
)

// TestExtras preserves callbacks, recursive calls and global state used by both APIs.
func TestExtras(t *testing.T) {
	nodes := []node{
		{Name: "Open", Kind: "func", Deps: []int{1}},
		{Name: "shared", Kind: "func", Deps: []int{0}},
		{Name: "init", Kind: "func", Deps: []int{3}},
		{Name: "initHook", Kind: "func"},
		{Name: "table", Kind: "var", Deps: []int{5}},
		{Name: "callback", Kind: "func"},
		{Name: "Session", Kind: "func", Public: true, Deps: []int{1, 7}},
		{Name: "helper", Kind: "func"},
		{Name: "private", Kind: "func", PrivateField: true},
		{Name: "named", Kind: "func", NeedsIdentity: true},
	}
	got := extras(nodes, map[int]bool{0: true})
	if !reflect.DeepEqual(got, map[int]bool{6: true, 7: true}) {
		t.Fatal(got)
	}
	groups := plan(nodes, 18, 2, got)
	for i, g := range groups {
		if (g == "sqlextra") != got[i] {
			t.Fatal(groups)
		}
	}
}
