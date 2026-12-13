package main

// distribute fills the lightest package first. The two shared packages already
// contain tables and callbacks that are absent from the movable function budget.
func distribute(weights map[string]int, names []string, load [2]int, target int) string {
	dst := "sqlbase"
	light := load[0]
	if load[1] < light {
		dst, light = "sqlinit", load[1]
	}
	for _, name := range names {
		if weights[name] < light && weights[name] < target {
			dst, light = name, weights[name]
		}
	}
	return dst
}
