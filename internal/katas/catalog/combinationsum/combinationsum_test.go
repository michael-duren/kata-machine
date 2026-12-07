package combinationsum

import (
	"slices"
	"testing"
)

func canon(sets [][]int) [][]int {
	out := make([][]int, len(sets))
	for i, s := range sets {
		out[i] = slices.Clone(s)
		slices.Sort(out[i])
	}
	slices.SortFunc(out, slices.Compare)
	return out
}

func same(t *testing.T, name string, got, want [][]int) {
	t.Helper()
	g, w := canon(got), canon(want)
	if len(g) != len(w) {
		t.Fatalf("%s: got %d results %v; want %d %v", name, len(g), got, len(w), want)
	}
	for i := range g {
		if !slices.Equal(g[i], w[i]) {
			t.Fatalf("%s: got %v; want %v (any order)", name, got, want)
		}
	}
}

func TestCombinationSum(t *testing.T) {
	same(t, "CombinationSum([2 3 6 7], 7)", CombinationSum([]int{2, 3, 6, 7}, 7), [][]int{{2, 2, 3}, {7}})
	same(t, "CombinationSum([2 3 5], 8)", CombinationSum([]int{2, 3, 5}, 8), [][]int{{2, 2, 2, 2}, {2, 3, 3}, {3, 5}})
	same(t, "CombinationSum([2], 1)", CombinationSum([]int{2}, 1), nil)
}

func TestCombinationSumOnce(t *testing.T) {
	same(t, "CombinationSumOnce([10 1 2 7 6 1 5], 8)", CombinationSumOnce([]int{10, 1, 2, 7, 6, 1, 5}, 8),
		[][]int{{1, 1, 6}, {1, 2, 5}, {1, 7}, {2, 6}})
	same(t, "CombinationSumOnce([2 5 2 1 2], 5)", CombinationSumOnce([]int{2, 5, 2, 1, 2}, 5), [][]int{{1, 2, 2}, {5}})
}
