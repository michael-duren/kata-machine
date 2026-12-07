package permutations

import (
	"slices"
	"testing"
)

func sameOrderings(t *testing.T, name string, got, want [][]int) {
	t.Helper()
	g := slices.Clone(got)
	slices.SortFunc(g, slices.Compare)
	w := slices.Clone(want)
	slices.SortFunc(w, slices.Compare)
	if len(g) != len(w) {
		t.Fatalf("%s: got %d results %v; want %d", name, len(g), got, len(w))
	}
	for i := range g {
		if !slices.Equal(g[i], w[i]) {
			t.Fatalf("%s: got %v; want %v (any order)", name, got, want)
		}
	}
}

func TestPermute(t *testing.T) {
	sameOrderings(t, "Permute([1 2 3])", Permute([]int{1, 2, 3}),
		[][]int{{1, 2, 3}, {1, 3, 2}, {2, 1, 3}, {2, 3, 1}, {3, 1, 2}, {3, 2, 1}})
	sameOrderings(t, "Permute([0 1])", Permute([]int{0, 1}), [][]int{{0, 1}, {1, 0}})
	sameOrderings(t, "Permute([1])", Permute([]int{1}), [][]int{{1}})
	if got := len(Permute([]int{1, 2, 3, 4, 5, 6})); got != 720 {
		t.Fatalf("len(Permute(6 items)) = %d; want 720", got)
	}
}

func TestPermuteUnique(t *testing.T) {
	sameOrderings(t, "PermuteUnique([1 1 2])", PermuteUnique([]int{1, 1, 2}), [][]int{{1, 1, 2}, {1, 2, 1}, {2, 1, 1}})
	if got := len(PermuteUnique([]int{1, 2, 1, 2})); got != 6 {
		t.Fatalf("len(PermuteUnique([1 2 1 2])) = %d; want 6", got)
	}
}
