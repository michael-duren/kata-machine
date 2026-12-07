package islands

import "testing"

func grid(rows ...string) [][]byte {
	out := make([][]byte, len(rows))
	for i, r := range rows {
		out[i] = []byte(r)
	}
	return out
}

func TestNumIslands(t *testing.T) {
	cases := []struct {
		g    [][]byte
		want int
	}{
		{grid("11110", "11010", "11000", "00000"), 1},
		{grid("11000", "11000", "00100", "00011"), 3},
		{grid("101", "010", "101"), 5},
		{grid("000"), 0},
		{grid("111", "101", "111"), 1},
		{nil, 0},
	}
	for _, c := range cases {
		if got := NumIslands(c.g); got != c.want {
			t.Errorf("NumIslands = %d; want %d", got, c.want)
		}
	}
}

func TestMaxAreaOfIsland(t *testing.T) {
	g := [][]int{
		{0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0},
		{0, 0, 0, 0, 0, 0, 0, 1, 1, 1, 0, 0, 0},
		{0, 1, 1, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0},
		{0, 1, 0, 0, 1, 1, 0, 0, 1, 0, 1, 0, 0},
		{0, 1, 0, 0, 1, 1, 0, 0, 1, 1, 1, 0, 0},
		{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0},
		{0, 0, 0, 0, 0, 0, 0, 1, 1, 1, 0, 0, 0},
		{0, 0, 0, 0, 0, 0, 0, 1, 1, 0, 0, 0, 0},
	}
	if got := MaxAreaOfIsland(g); got != 6 {
		t.Errorf("MaxAreaOfIsland = %d; want 6", got)
	}
	if got := MaxAreaOfIsland([][]int{{0, 0}}); got != 0 {
		t.Errorf("MaxAreaOfIsland(water) = %d; want 0", got)
	}
}
