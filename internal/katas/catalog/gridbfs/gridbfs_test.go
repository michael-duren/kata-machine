package gridbfs

import "testing"

func TestShortestPath(t *testing.T) {
	cases := []struct {
		grid [][]int
		want int
	}{
		{[][]int{{0, 1}, {0, 0}}, 2},
		{[][]int{{0, 0, 0}, {1, 1, 0}, {1, 1, 0}}, 4},
		{[][]int{{0, 0, 0}, {1, 1, 1}, {0, 0, 0}}, -1},
		{[][]int{{1, 0}, {0, 0}}, -1},
		{[][]int{{0, 0}, {0, 1}}, -1},
		{[][]int{{0}}, 0},
		{[][]int{{0, 0, 0, 0}, {1, 1, 1, 0}, {0, 0, 0, 0}, {0, 1, 1, 1}, {0, 0, 0, 0}}, 13},
	}
	for _, c := range cases {
		if got := ShortestPath(c.grid); got != c.want {
			t.Errorf("ShortestPath(%v) = %d; want %d", c.grid, got, c.want)
		}
	}
}

func TestKnightMoves(t *testing.T) {
	cases := []struct{ x, y, want int }{{2, 1, 1}, {5, 5, 4}, {0, 0, 0}, {1, 1, 2}, {-1, 0, 3}, {-5, -5, 4}, {-7, 3, 4}}
	for _, c := range cases {
		if got := KnightMoves(c.x, c.y); got != c.want {
			t.Errorf("KnightMoves(%d, %d) = %d; want %d", c.x, c.y, got, c.want)
		}
	}
}
