package nqueens

import (
	"slices"
	"strings"
	"testing"
)

func TestTotalNQueens(t *testing.T) {
	want := []int{1, 1, 0, 0, 2, 10, 4, 40, 92}
	for n := 1; n < len(want); n++ {
		if got := TotalNQueens(n); got != want[n] {
			t.Errorf("TotalNQueens(%d) = %d; want %d", n, got, want[n])
		}
	}
}

func TestSolveNQueens(t *testing.T) {
	got := SolveNQueens(4)
	keys := make([]string, len(got))
	for i, b := range got {
		keys[i] = strings.Join(b, "/")
	}
	slices.Sort(keys)
	want := []string{"..Q./Q.../...Q/.Q..", ".Q../...Q/Q.../..Q."}
	if !slices.Equal(keys, want) {
		t.Errorf("SolveNQueens(4) = %v; want %v", keys, want)
	}
	if got := len(SolveNQueens(6)); got != 4 {
		t.Errorf("len(SolveNQueens(6)) = %d; want 4", got)
	}
}
