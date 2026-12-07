package mergesort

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

func TestMergeSort(t *testing.T) {
	for _, in := range cases() {
		orig := slices.Clone(in)
		want := slices.Sorted(slices.Values(in))
		got := MergeSort(in)
		if len(got) != len(want) || !slices.Equal(got, want) {
			t.Fatalf("MergeSort(%v) = %v; want %v", orig, got, want)
		}
		if !slices.Equal(in, orig) {
			t.Fatalf("MergeSort modified its input")
		}
	}
}

func TestCountInversions(t *testing.T) {
	for _, in := range cases() {
		want := 0
		for i := range in {
			for j := i + 1; j < len(in); j++ {
				if in[i] > in[j] {
					want++
				}
			}
		}
		if got := CountInversions(in); got != want {
			t.Fatalf("CountInversions(%v) = %d; want %d", in, got, want)
		}
	}
}
