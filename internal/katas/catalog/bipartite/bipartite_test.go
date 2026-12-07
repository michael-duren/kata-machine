package bipartite

import "testing"

func TestIsBipartite(t *testing.T) {
	cases := []struct {
		adj  [][]int
		want bool
	}{
		{[][]int{{1, 2, 3}, {0, 2}, {0, 1, 3}, {0, 2}}, false},
		{[][]int{{1, 3}, {0, 2}, {1, 3}, {0, 2}}, true},
		{[][]int{{}, {2}, {1}, {4, 5}, {3, 5}, {3, 4}}, false},
		{[][]int{{}, {}, {}}, true},
		{[][]int{{1}, {0}, {3}, {2}}, true},
	}
	for _, c := range cases {
		if got := IsBipartite(c.adj); got != c.want {
			t.Errorf("IsBipartite(%v) = %v; want %v", c.adj, got, c.want)
		}
	}
}
