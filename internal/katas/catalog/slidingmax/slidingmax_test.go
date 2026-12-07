package slidingmax

import (
	"slices"
	"testing"
)

func TestMaxSlidingWindow(t *testing.T) {
	cases := []struct {
		nums []int
		k    int
		want []int
	}{
		{[]int{1, 3, -1, -3, 5, 3, 6, 7}, 3, []int{3, 3, 5, 5, 6, 7}},
		{[]int{1}, 1, []int{1}},
		{[]int{9, 8, 7, 6}, 2, []int{9, 8, 7}},
		{[]int{1, -1}, 1, []int{1, -1}},
		{[]int{4, 4, 4}, 3, []int{4}},
	}
	for _, c := range cases {
		if got := MaxSlidingWindow(c.nums, c.k); !slices.Equal(got, c.want) {
			t.Errorf("MaxSlidingWindow(%v, %d) = %v; want %v", c.nums, c.k, got, c.want)
		}
	}
}
