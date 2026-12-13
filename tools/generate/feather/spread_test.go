package main

import "testing"

// TestDistribute protects the deterministic tie break and the cap on existing worker groups.
func TestDistribute(t *testing.T) {
	names := []string{"a", "b"}
	for _, tc := range []struct {
		workers, shared [2]int
		want            string
	}{
		{[2]int{8, 9}, [2]int{7, 7}, "sqlbase"},
		{[2]int{8, 9}, [2]int{9, 7}, "sqlinit"},
		{[2]int{6, 6}, [2]int{9, 7}, "a"},
		{[2]int{7, 6}, [2]int{9, 7}, "b"},
		{[2]int{8, 9}, [2]int{9, 10}, "sqlbase"},
	} {
		if got := distribute(map[string]int{"a": tc.workers[0], "b": tc.workers[1]}, names, tc.shared, 8); got != tc.want {
			t.Errorf("%+v produced %s", tc, got)
		}
	}
}
