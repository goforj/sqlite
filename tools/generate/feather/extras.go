package main

// extras isolates functions needed only by direct consumers of the low-level API.
// Keep every initializer and global, including tables of callbacks.
func extras(nodes []node, selected map[int]bool) map[int]bool {
	live := make([]bool, len(nodes))
	var visit func(int)
	visit = func(i int) {
		if live[i] {
			return
		}
		live[i] = true
		for _, j := range nodes[i].Deps {
			visit(j)
		}
	}
	for i, n := range nodes {
		if selected[i] || n.Name == "init" || n.Kind == "var" || n.NeedsIdentity || n.PrivateField {
			visit(i)
		}
	}
	only := map[int]bool{}
	for i, n := range nodes {
		if n.Kind == "func" && !live[i] {
			only[i] = true
		}
	}
	return only
}
