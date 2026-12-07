package binarysearch

import "testing"

func TestSearch(t *testing.T) {
	nums := []int{-1, 0, 3, 5, 9, 12}
	for i, v := range nums {
		if got := Search(nums, v); got != i {
			t.Errorf("Search(%v, %d) = %d; want %d", nums, v, got, i)
		}
	}
	for _, v := range []int{-5, 2, 13} {
		if got := Search(nums, v); got != -1 {
			t.Errorf("Search(%v, %d) = %d; want -1", nums, v, got)
		}
	}
	if got := Search(nil, 1); got != -1 {
		t.Errorf("Search(nil, 1) = %d; want -1", got)
	}
}

func TestSearchMatrix(t *testing.T) {
	grid := [][]int{{1, 3, 5, 7}, {10, 11, 16, 20}, {23, 30, 34, 60}}
	for _, row := range grid {
		for _, v := range row {
			if !SearchMatrix(grid, v) {
				t.Errorf("SearchMatrix missed %d", v)
			}
		}
	}
	for _, v := range []int{0, 13, 61} {
		if SearchMatrix(grid, v) {
			t.Errorf("SearchMatrix found absent %d", v)
		}
	}
	if SearchMatrix(nil, 1) {
		t.Error("SearchMatrix(nil) = true")
	}
}
