package main

// localBodies keeps transitive stack calls and small inlining candidates visible to escape analysis.
func localBodies(nodes []node, groups []string, group string) map[int]bool {
	local := map[int]bool{}
	var roots []int
	for i, n := range nodes {
		if n.Kind == "func" && groups[i] == group {
			roots = append(roots, i)
		}
	}
	for _, i := range expand(nodes, roots) {
		local[i] = true
	}
	return local
}

// small limits optional duplication to helpers below 40 AST nodes (four size units each).
func small(n node) bool {
	return n.Kind == "func" && n.Size < 160 && !n.NeedsIdentity && !n.SkipInlineCopy
}

// expand accounts for helpers copied into each partition to avoid heap escapes.
func expand(nodes []node, c []int) []int {
	visited := map[int]bool{}
	var out []int
	var add func(int)
	add = func(i int) {
		if visited[i] {
			return
		}
		visited[i] = true
		out = append(out, i)
		for _, j := range nodes[i].Deps {
			if nodes[i].Stack[j] || small(nodes[j]) {
				add(j)
			}
		}
	}
	for _, i := range c {
		add(i)
	}
	return out
}

// boundCopies counts dependencies that will be copied for escape analysis when a helper is inlined.
func boundCopies(nodes []node) {
	var large []int
	for i, n := range nodes {
		if !small(n) {
			continue
		}
		total := 0
		for _, j := range expand(nodes, []int{i}) {
			total += nodes[j].Size
		}
		if total > 1000 {
			large = append(large, i)
		}
	}
	for _, i := range large {
		nodes[i].SkipInlineCopy = true
	}
}
