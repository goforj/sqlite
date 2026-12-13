package main

import (
	"fmt"
	"sort"
)

type node struct {
	Name, Kind     string
	Public         bool
	PrivateField   bool
	DefinedType    bool
	NeedsIdentity  bool
	SkipInlineCopy bool
	Stack          map[int]bool
	Size           int
	Deps           []int
}

// plan keeps shared data and cheap common helpers below parallel function packages.
func plan(nodes []node, fanout, count int, extra map[int]bool) []string {
	rev := make([][]int, len(nodes))
	for i, n := range nodes {
		for _, j := range n.Deps {
			rev[j] = append(rev[j], i)
		}
	}
	groups := make([]string, len(nodes))
	for i, n := range nodes {
		if n.Name == "init" || ((n.Kind == "type" || n.Kind == "const") && len(rev[i]) == 0) {
			groups[i] = "sqlite3"
		}
		if n.Public && n.Kind == "var" {
			groups[i] = "sqlite3"
			for _, j := range rev[i] {
				groups[j] = "sqlite3"
			}
		}
	}
	for i := range extra {
		groups[i] = "sqlextra"
	}
	var base func(int)
	base = func(i int) {
		if groups[i] == "sqlite3" {
			panic("global initializer needs public state")
		}
		if groups[i] != "" {
			return
		}
		groups[i] = "sqlbase"
		for _, j := range nodes[i].Deps {
			base(j)
		}
	}
	for i, n := range nodes {
		if groups[i] == "" && (n.Kind != "func" || n.PrivateField) {
			base(i)
		}
	}
	// Hoist popular helpers only if their full dependency closure fits the shared budget.
	for i, n := range nodes {
		if groups[i] != "" || len(rev[i]) < fanout || n.Size > 500 {
			continue
		}
		seen := map[int]bool{}
		size := 0
		var fits func(int) bool
		fits = func(j int) bool {
			if groups[j] == "sqlbase" || seen[j] {
				return true
			}
			if groups[j] != "" {
				return false
			}
			seen[j] = true
			size += nodes[j].Size
			if size > 1800 {
				return false
			}
			for _, d := range nodes[j].Deps {
				if !fits(d) {
					return false
				}
			}
			return true
		}
		if fits(i) && n.Kind == "func" {
			base(i)
		}
	}
	var pending []int
	total := 0
	for i, g := range groups {
		if g == "" {
			pending = append(pending, i)
			total += nodes[i].Size + 160
		}
	}
	// Keep expensive stack callees together. Smaller ones are duplicated for escape analysis.
	parent := make([]int, len(nodes))
	size := make([]int, len(nodes))
	var find func(int) int
	find = func(i int) int {
		if parent[i] != i {
			parent[i] = find(parent[i])
		}
		return parent[i]
	}
	type edge struct {
		a, b, cost int
		direct     bool
	}
	var edges []edge
	for _, i := range pending {
		parent[i] = i
		size[i] = nodes[i].Size + 160
		if nodes[i].Size > 50000 {
			size[i] *= 2
		}
		for _, j := range nodes[i].Deps {
			if groups[j] == "" {
				edges = append(edges, edge{i, j, len(rev[j]), nodes[i].Stack[j]})
			}
		}
	}
	sort.SliceStable(edges, func(i, j int) bool {
		if edges[i].direct != edges[j].direct {
			return edges[i].direct
		}
		return edges[i].cost < edges[j].cost
	})
	for _, e := range edges {
		a, b := find(e.a), find(e.b)
		if a != b && (e.direct && nodes[e.b].Size > 3500 || size[a]+size[b] < total/count*4/10) {
			parent[b] = a
			size[a] += size[b]
		}
	}
	clusters := make([][]int, len(nodes))
	for _, i := range pending {
		k := find(i)
		clusters[k] = append(clusters[k], i)
	}
	var bundles [][]int
	for _, c := range clusters {
		if len(c) > 0 {
			bundles = append(bundles, c)
		}
	}
	cost := func(i int) int {
		weight := nodes[i].Size + 190
		if nodes[i].Size > 50000 {
			weight = weight * 2
		}
		return weight
	}
	for _, c := range bundles {
		size[c[0]] = 0
		for _, i := range expand(nodes, c) {
			size[c[0]] += cost(i)
		}
	}
	sort.SliceStable(bundles, func(i, j int) bool { return size[bundles[i][0]] > size[bundles[j][0]] })
	load := make([]int, count)
	local := make([]map[int]bool, count)
	for k := range local {
		local[k] = map[int]bool{}
	}
	for _, c := range bundles {
		idx := 0
		expanded := expand(nodes, c)
		best := int(^uint(0) >> 1)
		for k, v := range load {
			for _, j := range expanded {
				if !local[k][j] {
					v += cost(j)
				}
			}
			if v < best {
				idx, best = k, v
			}
		}
		for _, j := range expanded {
			local[idx][j] = true
		}
		load[idx] = best
		for _, i := range c {
			groups[i] = fmt.Sprintf("sqlpart%d", idx)
		}
	}
	return groups
}
