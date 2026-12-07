package coinchange

import "testing"

func TestMinCoins(t *testing.T) {
	cases := []struct {
		coins        []int
		amount, want int
	}{
		{[]int{1, 2, 5}, 11, 3},
		{[]int{2}, 3, -1},
		{[]int{1}, 0, 0},
		{[]int{1, 3, 4}, 6, 2},
		{[]int{186, 419, 83, 408}, 6249, 20},
	}
	for _, c := range cases {
		if got := MinCoins(c.coins, c.amount); got != c.want {
			t.Errorf("MinCoins(%v, %d) = %d; want %d", c.coins, c.amount, got, c.want)
		}
	}
}

func TestWays(t *testing.T) {
	cases := []struct {
		coins        []int
		amount, want int
	}{
		{[]int{1, 2, 5}, 5, 4},
		{[]int{2}, 3, 0},
		{[]int{10}, 10, 1},
		{[]int{3, 7}, 0, 1},
	}
	for _, c := range cases {
		if got := Ways(c.coins, c.amount); got != c.want {
			t.Errorf("Ways(%v, %d) = %d; want %d", c.coins, c.amount, got, c.want)
		}
	}
}
