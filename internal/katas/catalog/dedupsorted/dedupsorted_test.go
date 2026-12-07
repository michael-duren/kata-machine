package dedupsorted

import (
	"slices"
	"testing"
)

func TestRemoveDuplicates(t *testing.T) {
	cases := []struct{ in, want []int }{
		{[]int{1, 1, 2}, []int{1, 2}},
		{[]int{0, 0, 1, 1, 1, 2, 2, 3, 3, 4}, []int{0, 1, 2, 3, 4}},
		{[]int{1, 2, 3}, []int{1, 2, 3}},
		{[]int{7, 7, 7}, []int{7}},
		{[]int{}, []int{}},
	}
	for _, c := range cases {
		nums := slices.Clone(c.in)
		k := RemoveDuplicates(nums)
		if k != len(c.want) || !slices.Equal(nums[:k], c.want) {
			t.Errorf("RemoveDuplicates(%v) = %d, %v; want %v", c.in, k, nums[:max(k, 0)], c.want)
		}
	}
}

func TestMoveZeroes(t *testing.T) {
	cases := []struct{ in, want []int }{
		{[]int{0, 1, 0, 3, 12}, []int{1, 3, 12, 0, 0}},
		{[]int{0}, []int{0}},
		{[]int{1, 2}, []int{1, 2}},
		{[]int{0, 0, 1}, []int{1, 0, 0}},
	}
	for _, c := range cases {
		nums := slices.Clone(c.in)
		MoveZeroes(nums)
		if !slices.Equal(nums, c.want) {
			t.Errorf("MoveZeroes(%v) = %v; want %v", c.in, nums, c.want)
		}
	}
}
