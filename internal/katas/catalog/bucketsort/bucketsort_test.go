package bucketsort

import (
	"slices"
	"testing"
)

func TestTopKFrequent(t *testing.T) {
	cases := []struct {
		nums []int
		k    int
		want []int
	}{
		{[]int{1, 1, 1, 2, 2, 3}, 2, []int{1, 2}},
		{[]int{1}, 1, []int{1}},
		{[]int{4, 4, 4, 4, 5, 5, 5, 6, 6, 7}, 3, []int{4, 5, 6}},
		{[]int{-1, -1, 2}, 1, []int{-1}},
	}
	for _, c := range cases {
		if got := TopKFrequent(c.nums, c.k); !slices.Equal(got, c.want) {
			t.Errorf("TopKFrequent(%v, %d) = %v; want %v", c.nums, c.k, got, c.want)
		}
	}
}
