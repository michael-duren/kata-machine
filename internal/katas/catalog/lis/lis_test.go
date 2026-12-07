package lis

import "testing"

func TestLIS(t *testing.T) {
	cases := []struct {
		nums []int
		want int
	}{
		{[]int{10, 9, 2, 5, 3, 7, 101, 18}, 4},
		{[]int{0, 1, 0, 3, 2, 3}, 4},
		{[]int{7, 7, 7, 7}, 1},
		{[]int{1, 2, 3, 4, 5}, 5},
		{[]int{5, 4, 3}, 1},
		{nil, 0},
	}
	for _, c := range cases {
		if got := LengthOfLIS(c.nums); got != c.want {
			t.Errorf("LengthOfLIS(%v) = %d; want %d", c.nums, got, c.want)
		}
		if got := LengthOfLISQuadratic(c.nums); got != c.want {
			t.Errorf("LengthOfLISQuadratic(%v) = %d; want %d", c.nums, got, c.want)
		}
	}
}
