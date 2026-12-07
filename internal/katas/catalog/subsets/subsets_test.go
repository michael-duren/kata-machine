package subsets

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

func TestSubsets(t *testing.T) {
	same(t, "Subsets([1 2 3])", Subsets([]int{1, 2, 3}), [][]int{{}, {1}, {2}, {3}, {1, 2}, {1, 3}, {2, 3}, {1, 2, 3}})
	same(t, "Subsets([0])", Subsets([]int{0}), [][]int{{}, {0}})
	same(t, "Subsets([])", Subsets(nil), [][]int{{}})
	if got := len(Subsets([]int{1, 2, 3, 4, 5, 6, 7, 8})); got != 256 {
		t.Fatalf("len(Subsets(8 items)) = %d; want 256", got)
	}
}

func TestSubsetsWithDup(t *testing.T) {
	same(t, "SubsetsWithDup([1 2 2])", SubsetsWithDup([]int{1, 2, 2}), [][]int{{}, {1}, {1, 2}, {1, 2, 2}, {2}, {2, 2}})
	same(t, "SubsetsWithDup([2 1 2])", SubsetsWithDup([]int{2, 1, 2}), [][]int{{}, {1}, {1, 2}, {1, 2, 2}, {2}, {2, 2}})
}
