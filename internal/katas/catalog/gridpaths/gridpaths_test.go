package gridpaths

import "testing"

func TestUniquePaths(t *testing.T) {
	cases := []struct{ m, n, want int }{{3, 7, 28}, {3, 2, 3}, {1, 1, 1}, {10, 10, 48620}, {1, 5, 1}, {5, 1, 1}}
	for _, c := range cases {
		if got := UniquePaths(c.m, c.n); got != c.want {
			t.Errorf("UniquePaths(%d, %d) = %d; want %d", c.m, c.n, got, c.want)
		}
	}
}

func TestMinPathSum(t *testing.T) {
	cases := []struct {
		grid [][]int
		want int
	}{
		{[][]int{{1, 3, 1}, {1, 5, 1}, {4, 2, 1}}, 7},
		{[][]int{{1, 2, 3}, {4, 5, 6}}, 12},
		{[][]int{{5}}, 5},
	}
	for _, c := range cases {
		if got := MinPathSum(c.grid); got != c.want {
			t.Errorf("MinPathSum(%v) = %d; want %d", c.grid, got, c.want)
		}
	}
}

func TestUniquePathsWithObstacles(t *testing.T) {
	cases := []struct {
		grid [][]int
		want int
	}{
		{[][]int{{0, 0, 0}, {0, 1, 0}, {0, 0, 0}}, 2},
		{[][]int{{0, 1}, {0, 0}}, 1},
		{[][]int{{1}}, 0},
		{[][]int{{0, 1, 0}}, 0},
		{[][]int{{0}, {1}, {0}}, 0},
		{[][]int{{0, 0}, {0, 1}}, 0},
		{[][]int{{1, 0}, {0, 0}}, 0},
	}
	for _, c := range cases {
		if got := UniquePathsWithObstacles(c.grid); got != c.want {
			t.Errorf("UniquePathsWithObstacles(%v) = %d; want %d", c.grid, got, c.want)
		}
	}
}

func TestMaximalSquare(t *testing.T) {
	m := [][]byte{[]byte("10100"), []byte("10111"), []byte("11111"), []byte("10010")}
	if got := MaximalSquare(m); got != 4 {
		t.Errorf("MaximalSquare = %d; want 4", got)
	}
	if got := MaximalSquare([][]byte{[]byte("0")}); got != 0 {
		t.Errorf("MaximalSquare(0) = %d", got)
	}
	if got := MaximalSquare([][]byte{[]byte("111"), []byte("111"), []byte("111")}); got != 9 {
		t.Errorf("MaximalSquare(all ones 3x3) = %d; want 9", got)
	}
	if got := MaximalSquare([][]byte{[]byte("01"), []byte("10")}); got != 1 {
		t.Errorf("MaximalSquare(diagonal) = %d; want 1", got)
	}
	if got := MaximalSquare(nil); got != 0 {
		t.Errorf("MaximalSquare(nil) = %d; want 0", got)
	}
}
