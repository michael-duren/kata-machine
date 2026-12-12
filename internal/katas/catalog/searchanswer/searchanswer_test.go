package searchanswer

import "testing"

func TestFirst(t *testing.T) {
	cases := []struct {
		lo, hi, threshold, want int
	}{
		{0, 10, 4, 4}, {0, 10, 0, 0}, {0, 10, 10, 10}, {0, 10, 99, 10}, {5, 6, 5, 5}, {3, 3, 0, 3}, {-10, 10, -3, -3},
	}
	for _, c := range cases {
		got := First(c.lo, c.hi, func(x int) bool { return x >= c.threshold })
		if got != c.want {
			t.Errorf("First(%d, %d, x >= %d) = %d; want %d", c.lo, c.hi, c.threshold, got, c.want)
		}
	}
	calls := 0
	First(0, 1<<20, func(x int) bool { calls++; return x >= 777777 })
	if calls > 21 {
		t.Errorf("First made %d predicate calls; want O(log n)", calls)
	}
}

func TestLast(t *testing.T) {
	cases := []struct {
		lo, hi, limit, want int
	}{
		{0, 10, 4, 4}, {0, 10, 9, 9}, {0, 10, 50, 9}, {0, 10, -1, -1}, {5, 9, 2, 4}, {-10, 10, -3, -3},
	}
	for _, c := range cases {
		got := Last(c.lo, c.hi, func(x int) bool { return x <= c.limit })
		if got != c.want {
			t.Errorf("Last(%d, %d, x <= %d) = %d; want %d", c.lo, c.hi, c.limit, got, c.want)
		}
	}
	if got := Last(0, 1000, func(x int) bool { return x*x <= 50 }); got != 7 {
		t.Errorf("integer sqrt via Last = %d; want 7", got)
	}
}

func TestMinEatingSpeed(t *testing.T) {
	cases := []struct {
		piles   []int
		h, want int
	}{
		{[]int{3, 6, 7, 11}, 8, 4},
		{[]int{30, 11, 23, 4, 20}, 5, 30},
		{[]int{30, 11, 23, 4, 20}, 6, 23},
		{[]int{1}, 1, 1},
		{[]int{3, 6, 7, 11}, 100, 1},
	}
	for _, c := range cases {
		if got := MinEatingSpeed(c.piles, c.h); got != c.want {
			t.Errorf("MinEatingSpeed(%v, %d) = %d; want %d", c.piles, c.h, got, c.want)
		}
	}
}
