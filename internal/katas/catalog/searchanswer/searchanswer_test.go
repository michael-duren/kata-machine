package searchanswer

import "testing"

func TestMinEatingSpeed(t *testing.T) {
	cases := []struct {
		piles   []int
		h, want int
	}{
		{[]int{3, 6, 7, 11}, 8, 4},
		{[]int{30, 11, 23, 4, 20}, 5, 30},
		{[]int{30, 11, 23, 4, 20}, 6, 23},
		{[]int{1}, 1, 1},
		{[]int{1000000000}, 2, 500000000},
	}
	for _, c := range cases {
		if got := MinEatingSpeed(c.piles, c.h); got != c.want {
			t.Errorf("MinEatingSpeed(%v, %d) = %d; want %d", c.piles, c.h, got, c.want)
		}
	}
}

func TestShipWithinDays(t *testing.T) {
	cases := []struct {
		w          []int
		days, want int
	}{
		{[]int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, 5, 15},
		{[]int{3, 2, 2, 4, 1, 4}, 3, 6},
		{[]int{1, 2, 3, 1, 1}, 4, 3},
	}
	for _, c := range cases {
		if got := ShipWithinDays(c.w, c.days); got != c.want {
			t.Errorf("ShipWithinDays(%v, %d) = %d; want %d", c.w, c.days, got, c.want)
		}
	}
}
