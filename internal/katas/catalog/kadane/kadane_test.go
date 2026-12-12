package kadane

import "testing"

func TestMaxSubarray(t *testing.T) {
	cases := []struct {
		nums []int
		want int
	}{
		{[]int{-2, 1, -3, 4, -1, 2, 1, -5, 4}, 6},
		{[]int{1}, 1},
		{[]int{5, 4, -1, 7, 8}, 23},
		{[]int{-3, -1, -2}, -1},
	}
	for _, c := range cases {
		if got := MaxSubarray(c.nums); got != c.want {
			t.Errorf("MaxSubarray(%v) = %d; want %d", c.nums, got, c.want)
		}
	}
}

func TestMaxProduct(t *testing.T) {
	cases := []struct {
		nums []int
		want int
	}{
		{[]int{2, 3, -2, 4}, 6},
		{[]int{-2, 0, -1}, 0},
		{[]int{-2, 3, -4}, 24},
		{[]int{-2}, -2},
		{[]int{2, -5, -2, -4, 3}, 24},
		{[]int{0, 2}, 2},
		{[]int{-2, -3}, 6},
	}
	for _, c := range cases {
		if got := MaxProduct(c.nums); got != c.want {
			t.Errorf("MaxProduct(%v) = %d; want %d", c.nums, got, c.want)
		}
	}
}
