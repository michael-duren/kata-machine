package kdistinct

import "testing"

func TestLongestKDistinct(t *testing.T) {
	cases := []struct {
		s    string
		k    int
		want int
	}{
		{"eceba", 2, 3},
		{"aa", 1, 2},
		{"abaccc", 2, 4},
		{"abc", 0, 0},
		{"", 3, 0},
		{"abcadcacacaca", 3, 11},
	}
	for _, c := range cases {
		if got := LongestKDistinct(c.s, c.k); got != c.want {
			t.Errorf("LongestKDistinct(%q, %d) = %d; want %d", c.s, c.k, got, c.want)
		}
	}
}

func TestSubarraysExactlyK(t *testing.T) {
	cases := []struct {
		nums []int
		k    int
		want int
	}{
		{[]int{1, 2, 1, 2, 3}, 2, 7},
		{[]int{1, 2, 1, 3, 4}, 3, 3},
		{[]int{1, 1, 1}, 1, 6},
	}
	for _, c := range cases {
		if got := SubarraysExactlyK(c.nums, c.k); got != c.want {
			t.Errorf("SubarraysExactlyK(%v, %d) = %d; want %d", c.nums, c.k, got, c.want)
		}
	}
}
