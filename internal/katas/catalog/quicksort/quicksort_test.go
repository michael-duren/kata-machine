package quicksort

import (
	"math/rand/v2"
	"slices"
	"testing"
)

func cases() [][]int {
	r := rand.New(rand.NewPCG(5, 6))
	out := [][]int{{}, {1}, {2, 1}, {3, 1, 2}, {5, 5, 5, 5}, {9, 8, 7, 6, 5, 4, 3, 2, 1}, {-3, 10, 0, -3, 7}}
	for range 20 {
		n := r.IntN(200)
		s := make([]int, n)
		for i := range s {
			s[i] = r.IntN(50) - 25
		}
		out = append(out, s)
	}
	return out
}

func TestQuickSort(t *testing.T) {
	for _, in := range cases() {
		want := slices.Sorted(slices.Values(in))
		got := slices.Clone(in)
		QuickSort(got)
		if !slices.Equal(got, want) {
			t.Fatalf("QuickSort(%v) = %v; want %v", in, got, want)
		}
	}
}

func TestPartition(t *testing.T) {
	for _, in := range cases() {
		if len(in) == 0 {
			continue
		}
		nums := slices.Clone(in)
		pivot := nums[len(nums)-1]
		p := Partition(nums)
		if nums[p] != pivot {
			t.Fatalf("Partition(%v): nums[%d] = %d; want pivot %d", in, p, nums[p], pivot)
		}
		for i, v := range nums {
			if (i < p && v >= pivot) || (i > p && v < pivot) {
				t.Fatalf("Partition(%v) = %v with p=%d is not partitioned", in, nums, p)
			}
		}
		if !slices.Equal(slices.Sorted(slices.Values(nums)), slices.Sorted(slices.Values(in))) {
			t.Fatalf("Partition changed the elements")
		}
	}
}
