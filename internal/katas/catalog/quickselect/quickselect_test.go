package quickselect

import (
	"math/rand/v2"
	"slices"
	"testing"
)

func TestKthLargest(t *testing.T) {
	cases := []struct {
		nums    []int
		k, want int
	}{
		{[]int{3, 2, 1, 5, 6, 4}, 2, 5},
		{[]int{3, 2, 3, 1, 2, 4, 5, 5, 6}, 4, 4},
		{[]int{1}, 1, 1},
		{[]int{2, 2, 2}, 2, 2},
	}
	for _, c := range cases {
		if got := KthLargest(slices.Clone(c.nums), c.k); got != c.want {
			t.Errorf("KthLargest(%v, %d) = %d; want %d", c.nums, c.k, got, c.want)
		}
	}
	r := rand.New(rand.NewPCG(7, 8))
	for range 50 {
		n := 1 + r.IntN(100)
		nums := make([]int, n)
		for i := range nums {
			nums[i] = r.IntN(40)
		}
		sorted := slices.Sorted(slices.Values(nums))
		k := 1 + r.IntN(n)
		if got := KthLargest(slices.Clone(nums), k); got != sorted[n-k] {
			t.Fatalf("KthLargest(%v, %d) = %d; want %d", nums, k, got, sorted[n-k])
		}
	}
}
