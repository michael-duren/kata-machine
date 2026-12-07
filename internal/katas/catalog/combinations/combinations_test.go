package combinations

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

func TestCombine(t *testing.T) {
	same(t, "Combine(4, 2)", Combine(4, 2), [][]int{{1, 2}, {1, 3}, {1, 4}, {2, 3}, {2, 4}, {3, 4}})
	same(t, "Combine(1, 1)", Combine(1, 1), [][]int{{1}})
	same(t, "Combine(3, 3)", Combine(3, 3), [][]int{{1, 2, 3}})
	if got := len(Combine(10, 4)); got != 210 {
		t.Fatalf("len(Combine(10, 4)) = %d; want 210", got)
	}
}

func TestLetterCombinations(t *testing.T) {
	got := LetterCombinations("23")
	slices.Sort(got)
	want := []string{"ad", "ae", "af", "bd", "be", "bf", "cd", "ce", "cf"}
	if !slices.Equal(got, want) {
		t.Errorf("LetterCombinations(23) = %v; want %v", got, want)
	}
	if got := LetterCombinations(""); len(got) != 0 {
		t.Errorf("LetterCombinations(\"\") = %v; want none", got)
	}
	if got := len(LetterCombinations("79")); got != 16 {
		t.Errorf("len(LetterCombinations(79)) = %d; want 16", got)
	}
}
