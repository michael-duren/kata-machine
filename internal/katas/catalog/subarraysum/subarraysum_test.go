package subarraysum

import (
	"slices"
	"testing"
)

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

func TestProductExceptSelf(t *testing.T) {
	cases := []struct{ in, want []int }{
		{[]int{1, 2, 3, 4}, []int{24, 12, 8, 6}},
		{[]int{-1, 1, 0, -3, 3}, []int{0, 0, 9, 0, 0}},
		{[]int{2, 3}, []int{3, 2}},
		{[]int{0, 2, 3}, []int{6, 0, 0}},
		{[]int{0, 0, 2}, []int{0, 0, 0}},
	}
	for _, c := range cases {
		if got := ProductExceptSelf(c.in); !slices.Equal(got, c.want) {
			t.Errorf("ProductExceptSelf(%v) = %v; want %v", c.in, got, c.want)
		}
	}
}
