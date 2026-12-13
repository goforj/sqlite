package main

import (
	"fmt"
	"sort"
	"strings"
)

// balance moves independent functions into the lightest available package.
func balance(nodes []node, groups []string) {
	anchored := map[int]bool{}
	for i, n := range nodes {
		for j := range n.Stack {
			anchored[i] = true
			anchored[j] = true
		}
	}
	weights := map[string]int{}
	choices := map[string][]int{}
	for i, n := range nodes {
		g := groups[i]
		if n.Kind != "func" || !strings.HasPrefix(g, "sqlpart") {
			continue
		}
		if choices[g] == nil {
			choices[g] = []int{}
		}
		if !anchored[i] && !n.NeedsIdentity && n.Size >= 900 && n.Size <= 12000 {
			choices[g] = append(choices[g], i)
		}
	}
	var names []string
	for g := range choices {
		names = append(names, g)
		for _, i := range expand(nodes, roots(nodes, groups, g)) {
			weights[g] += nodes[i].Size + 80
		}
	}
	sort.Strings(names)
	sum := 0
	for _, g := range names {
		sum += weights[g]
	}
	if len(names) == 0 {
		return
	}
	// Estimate the fixed work of the tables and initializers in the same size units as the functions.
	const fixed = 300000
	load := [2]int{fixed, fixed}
	target := (sum + 2*fixed) / (len(names) + 2)
	for _, g := range names {
		sort.SliceStable(choices[g], func(a, b int) bool { return nodes[choices[g][a]].Size > nodes[choices[g][b]].Size })
		original := weights[g]
		for _, i := range choices[g] {
			if weights[g]-nodes[i].Size < target {
				continue
			}

			dst := distribute(weights, names, load, target)
			groups[i] = dst
			size := nodes[i].Size
			weights[g] -= size
			switch dst {
			case "sqlbase":
				load[0] += size
			case "sqlinit":
				load[1] += size
			default:
				weights[dst] += size
			}
		}
		fmt.Println("balance", g, original, weights[g], load)
	}
}

// roots includes each home declaration before accounting for copies.
func roots(nodes []node, groups []string, group string) []int {
	var r []int
	for i, n := range nodes {
		if n.Kind == "func" && groups[i] == group {
			r = append(r, i)
		}
	}
	return r
}
