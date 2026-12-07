package subarraysum

import "testing"

func TestCountK(t *testing.T) {
	cases := []struct {
		nums    []int
		k, want int
	}{
		{[]int{1, 1, 1}, 2, 2},
		{[]int{1, 2, 3}, 3, 2},
		{[]int{1, -1, 0}, 0, 3},
		{[]int{3, 4, 7, 2, -3, 1, 4, 2}, 7, 4},
		{nil, 0, 0},
	}
	for _, c := range cases {
		if got := CountK(c.nums, c.k); got != c.want {
			t.Errorf("CountK(%v, %d) = %d; want %d", c.nums, c.k, got, c.want)
		}
	}
}

func TestLongestK(t *testing.T) {
	cases := []struct {
		nums    []int
		k, want int
	}{
		{[]int{1, -1, 5, -2, 3}, 3, 4},
		{[]int{-2, -1, 2, 1}, 1, 2},
		{[]int{1, 2, 3}, 7, 0},
	}
	for _, c := range cases {
		if got := LongestK(c.nums, c.k); got != c.want {
			t.Errorf("LongestK(%v, %d) = %d; want %d", c.nums, c.k, got, c.want)
		}
	}
}
