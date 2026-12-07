package twosumsorted

import "testing"

func TestTwoSum(t *testing.T) {
	cases := []struct {
		nums         []int
		target       int
		wantI, wantJ int
	}{
		{[]int{2, 7, 11, 15}, 9, 0, 1},
		{[]int{1, 3, 4, 6, 9}, 13, 2, 4},
		{[]int{-5, -1, 0, 3, 8}, 3, 0, 4},
		{[]int{1, 2, 3}, 100, -1, -1},
		{[]int{5}, 10, -1, -1},
		{nil, 0, -1, -1},
	}
	for _, c := range cases {
		i, j := TwoSum(c.nums, c.target)
		if i != c.wantI || j != c.wantJ {
			t.Errorf("TwoSum(%v, %d) = %d, %d; want %d, %d", c.nums, c.target, i, j, c.wantI, c.wantJ)
		}
	}
}
