package oppositeends

import "testing"

func TestPairSum(t *testing.T) {
	cases := []struct {
		nums         []int
		target, i, j int
	}{
		{[]int{2, 7, 11, 15}, 9, 0, 1},
		{[]int{1, 3, 4, 6, 9}, 13, 2, 4},
		{[]int{-5, -1, 0, 3, 8}, 3, 0, 4},
		{[]int{1, 2, 3}, 100, -1, -1},
		{nil, 0, -1, -1},
	}
	for _, c := range cases {
		if i, j := PairSum(c.nums, c.target); i != c.i || j != c.j {
			t.Errorf("PairSum(%v, %d) = %d, %d; want %d, %d", c.nums, c.target, i, j, c.i, c.j)
		}
	}
}

func TestIsPalindrome(t *testing.T) {
	for s, want := range map[string]bool{"": true, "a": true, "abba": true, "racecar": true, "ab": false, "abca": false} {
		if got := IsPalindrome(s); got != want {
			t.Errorf("IsPalindrome(%q) = %v; want %v", s, got, want)
		}
	}
}

func TestMaxArea(t *testing.T) {
	cases := []struct {
		h    []int
		want int
	}{{[]int{1, 8, 6, 2, 5, 4, 8, 3, 7}, 49}, {[]int{1, 1}, 1}, {[]int{4, 3, 2, 1, 4}, 16}, {[]int{5}, 0}}
	for _, c := range cases {
		if got := MaxArea(c.h); got != c.want {
			t.Errorf("MaxArea(%v) = %d; want %d", c.h, got, c.want)
		}
	}
}
