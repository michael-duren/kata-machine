package kruskal

import "testing"

func TestMSTWeight(t *testing.T) {
	cases := []struct {
		n     int
		edges [][3]int
		want  int
	}{
		{4, [][3]int{{0, 1, 10}, {0, 2, 6}, {0, 3, 5}, {1, 3, 15}, {2, 3, 4}}, 19},
		{5, [][3]int{{0, 1, 2}, {0, 3, 6}, {1, 2, 3}, {1, 3, 8}, {1, 4, 5}, {2, 4, 7}, {3, 4, 9}}, 16},
		{3, [][3]int{{0, 1, 1}}, -1},
		{1, nil, 0},
		{2, [][3]int{{0, 1, 7}, {0, 1, 3}}, 3},
		{3, [][3]int{{0, 1, -1}, {1, 2, -2}, {0, 2, 5}}, -3},
	}
	for _, c := range cases {
		if got := MSTWeight(c.n, c.edges); got != c.want {
			t.Errorf("MSTWeight(%d, %v) = %d; want %d", c.n, c.edges, got, c.want)
		}
	}
}
