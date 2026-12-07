package fixedwindow

import (
	"slices"
	"testing"
)

func TestMaxSum(t *testing.T) {
	cases := []struct {
		nums    []int
		k, want int
	}{{[]int{2, 1, 5, 1, 3, 2}, 3, 9}, {[]int{-1, -2, -3}, 1, -1}, {[]int{-3, 4, -1, 6, -10}, 3, 9}, {[]int{5}, 1, 5}}
	for _, c := range cases {
		if got := MaxSum(c.nums, c.k); got != c.want {
			t.Errorf("MaxSum(%v, %d) = %d; want %d", c.nums, c.k, got, c.want)
		}
	}
}

func TestFindAnagrams(t *testing.T) {
	cases := []struct {
		s, p string
		want []int
	}{
		{"cbaebabacd", "abc", []int{0, 6}},
		{"abab", "ab", []int{0, 1, 2}},
		{"a", "ab", []int{}},
		{"eidbaooo", "ab", []int{3}},
		{"xyz", "q", []int{}},
	}
	for _, c := range cases {
		if got := FindAnagrams(c.s, c.p); !slices.Equal(got, c.want) {
			t.Errorf("FindAnagrams(%q, %q) = %v; want %v", c.s, c.p, got, c.want)
		}
	}
}
