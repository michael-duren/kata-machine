package dijkstra

import (
	"slices"
	"testing"
)

func TestShortestPaths(t *testing.T) {
	edges := [][3]int{
		{0, 1, 4}, {0, 2, 1}, {2, 1, 2}, {1, 3, 1}, {2, 3, 5}, {3, 4, 3}, {5, 0, 1},
	}
	if got, want := ShortestPaths(6, edges, 0), []int{0, 3, 1, 4, 7, -1}; !slices.Equal(got, want) {
		t.Errorf("ShortestPaths(src 0) = %v; want %v", got, want)
	}
	if got, want := ShortestPaths(6, edges, 5), []int{1, 4, 2, 5, 8, 0}; !slices.Equal(got, want) {
		t.Errorf("ShortestPaths(src 5) = %v; want %v", got, want)
	}
	if got, want := ShortestPaths(2, [][3]int{{0, 1, 0}}, 0), []int{0, 0}; !slices.Equal(got, want) {
		t.Errorf("zero weight = %v; want %v", got, want)
	}
}

func TestNetworkDelay(t *testing.T) {
	cases := []struct {
		times      [][3]int
		n, k, want int
	}{
		{[][3]int{{2, 1, 1}, {2, 3, 1}, {3, 4, 1}}, 4, 2, 2},
		{[][3]int{{1, 2, 1}}, 2, 1, 1},
		{[][3]int{{1, 2, 1}}, 2, 2, -1},
	}
	for _, c := range cases {
		if got := NetworkDelay(c.times, c.n, c.k); got != c.want {
			t.Errorf("NetworkDelay(%v, %d, %d) = %d; want %d", c.times, c.n, c.k, got, c.want)
		}
	}
}
