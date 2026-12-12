package bits

import (
	"reflect"
	"slices"
	"testing"
)

func TestPopCount(t *testing.T) {
	cases := map[uint64]int{0: 0, 1: 1, 11: 3, 128: 1, 1<<64 - 1: 64}
	for x, want := range cases {
		if got := PopCount(x); got != want {
			t.Errorf("PopCount(%d) = %d; want %d", x, got, want)
		}
	}
}

func TestIsPowerOfTwo(t *testing.T) {
	cases := map[int]bool{1: true, 16: true, 1 << 40: true, 0: false, -8: false, 6: false, 3: false}
	for x, want := range cases {
		if got := IsPowerOfTwo(x); got != want {
			t.Errorf("IsPowerOfTwo(%d) = %v; want %v", x, got, want)
		}
	}
}

func TestSingleNumber(t *testing.T) {
	if got := SingleNumber([]int{4, 1, 2, 1, 2}); got != 4 {
		t.Errorf("SingleNumber = %d; want 4", got)
	}
	if got := SingleNumber([]int{-7}); got != -7 {
		t.Errorf("SingleNumber = %d; want -7", got)
	}
}

func TestCountBits(t *testing.T) {
	if got, want := CountBits(5), []int{0, 1, 1, 2, 1, 2}; !slices.Equal(got, want) {
		t.Errorf("CountBits(5) = %v; want %v", got, want)
	}
	if got, want := CountBits(0), []int{0}; !slices.Equal(got, want) {
		t.Errorf("CountBits(0) = %v; want %v", got, want)
	}
	if got, want := CountBits(8), []int{0, 1, 1, 2, 1, 2, 2, 3, 1}; !slices.Equal(got, want) {
		t.Errorf("CountBits(8) = %v; want %v", got, want)
	}
}

func TestSubsetMasks(t *testing.T) {
	got := SubsetMasks([]int{1, 2, 3})
	want := [][]int{{}, {1}, {2}, {1, 2}, {3}, {1, 3}, {2, 3}, {1, 2, 3}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("SubsetMasks = %v; want %v", got, want)
	}
	if got, want := SubsetMasks(nil), [][]int{{}}; !reflect.DeepEqual(got, want) {
		t.Errorf("SubsetMasks(nil) = %v; want %v", got, want)
	}
}
