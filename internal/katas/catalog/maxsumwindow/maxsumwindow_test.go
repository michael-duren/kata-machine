package maxsumwindow

import "testing"

func TestMaxSum(t *testing.T) {
	cases := []struct {
		nums []int
		k    int
		want int
	}{
		{[]int{2, 1, 5, 1, 3, 2}, 3, 9},
		{[]int{2, 3, 4, 1, 5}, 2, 7},
		{[]int{-1, -2, -3}, 1, -1},
		{[]int{-3, 4, -1, 6, -10}, 3, 9},
		{[]int{5}, 1, 5},
	}
	for _, c := range cases {
		if got := MaxSum(c.nums, c.k); got != c.want {
			t.Errorf("MaxSum(%v, %d) = %d; want %d", c.nums, c.k, got, c.want)
		}
	}
}

func TestMaxAverage(t *testing.T) {
	if got := MaxAverage([]int{1, 12, -5, -6, 50, 3}, 4); got != 12.75 {
		t.Errorf("MaxAverage = %v; want 12.75", got)
	}
}
