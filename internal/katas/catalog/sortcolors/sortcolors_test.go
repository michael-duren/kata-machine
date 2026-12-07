package sortcolors

import (
	"slices"
	"testing"
)

func TestSortColors(t *testing.T) {
	cases := []struct{ in, want []int }{
		{[]int{2, 0, 2, 1, 1, 0}, []int{0, 0, 1, 1, 2, 2}},
		{[]int{2, 0, 1}, []int{0, 1, 2}},
		{[]int{0}, []int{0}},
		{[]int{2, 2, 1, 1, 0, 0}, []int{0, 0, 1, 1, 2, 2}},
		{[]int{1, 2, 0, 1, 2, 0, 1}, []int{0, 0, 1, 1, 1, 2, 2}},
		{[]int{}, []int{}},
	}
	for _, c := range cases {
		nums := slices.Clone(c.in)
		SortColors(nums)
		if !slices.Equal(nums, c.want) {
			t.Errorf("SortColors(%v) = %v; want %v", c.in, nums, c.want)
		}
	}
}
