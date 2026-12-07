package mergeksorted

import (
	"slices"
	"testing"
)

func TestMergeK(t *testing.T) {
	cases := []struct {
		lists [][]int
		want  []int
	}{
		{[][]int{{1, 4, 5}, {1, 3, 4}, {2, 6}}, []int{1, 1, 2, 3, 4, 4, 5, 6}},
		{[][]int{}, []int{}},
		{[][]int{{}, {}}, []int{}},
		{[][]int{{-3, 10}, {}, {0}}, []int{-3, 0, 10}},
	}
	for _, c := range cases {
		if got := MergeK(c.lists); !slices.Equal(got, c.want) {
			t.Errorf("MergeK(%v) = %v; want %v", c.lists, got, c.want)
		}
	}
}

func TestKthSmallestMatrix(t *testing.T) {
	grid := [][]int{{1, 5, 9}, {10, 11, 13}, {12, 13, 15}}
	want := []int{1, 5, 9, 10, 11, 12, 13, 13, 15}
	for k := 1; k <= 9; k++ {
		if got := KthSmallestMatrix(grid, k); got != want[k-1] {
			t.Errorf("KthSmallestMatrix(k=%d) = %d; want %d", k, got, want[k-1])
		}
	}
}
