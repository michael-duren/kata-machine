package bounds

import "testing"

func TestBounds(t *testing.T) {
	nums := []int{1, 2, 2, 2, 4, 7, 7, 9}
	cases := []struct{ target, lower, upper int }{
		{0, 0, 0}, {1, 0, 1}, {2, 1, 4}, {3, 4, 4}, {7, 5, 7}, {9, 7, 8}, {10, 8, 8},
	}
	for _, c := range cases {
		if got := LowerBound(nums, c.target); got != c.lower {
			t.Errorf("LowerBound(%d) = %d; want %d", c.target, got, c.lower)
		}
		if got := UpperBound(nums, c.target); got != c.upper {
			t.Errorf("UpperBound(%d) = %d; want %d", c.target, got, c.upper)
		}
	}
	if LowerBound(nil, 3) != 0 || UpperBound(nil, 3) != 0 {
		t.Error("bounds on empty slice should be 0")
	}
}

func TestSearchRange(t *testing.T) {
	cases := []struct {
		nums         []int
		target, l, r int
	}{
		{[]int{5, 7, 7, 8, 8, 10}, 8, 3, 4},
		{[]int{5, 7, 7, 8, 8, 10}, 6, -1, -1},
		{[]int{}, 0, -1, -1},
		{[]int{1}, 1, 0, 0},
		{[]int{2, 2, 2}, 2, 0, 2},
	}
	for _, c := range cases {
		l, r := SearchRange(c.nums, c.target)
		if l != c.l || r != c.r {
			t.Errorf("SearchRange(%v, %d) = %d, %d; want %d, %d", c.nums, c.target, l, r, c.l, c.r)
		}
	}
}
