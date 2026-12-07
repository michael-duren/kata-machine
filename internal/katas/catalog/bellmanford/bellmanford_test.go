package bellmanford

import (
	"slices"
	"testing"
)

func TestShortestPaths(t *testing.T) {
	edges := [][3]int{{0, 1, 4}, {0, 2, 5}, {1, 2, -3}, {2, 3, 4}, {3, 1, 2}}
	got, ok := ShortestPaths(5, edges, 0)
	if want := []int{0, 4, 1, 5, Inf}; !ok || !slices.Equal(got, want) {
		t.Errorf("ShortestPaths = %v, %v; want %v, true", got, ok, want)
	}
	if _, ok := ShortestPaths(3, [][3]int{{0, 1, 1}, {1, 2, -2}, {2, 1, 1}}, 0); ok {
		t.Error("negative cycle not detected")
	}
	if _, ok := ShortestPaths(3, [][3]int{{1, 2, -2}, {2, 1, 1}}, 0); !ok {
		t.Error("unreachable negative cycle should not count")
	}
}

func TestCheapestFlight(t *testing.T) {
	flights := [][3]int{{0, 1, 100}, {1, 2, 100}, {2, 0, 100}, {1, 3, 600}, {2, 3, 200}}
	if got := CheapestFlight(4, flights, 0, 3, 1); got != 700 {
		t.Errorf("CheapestFlight k=1 = %d; want 700", got)
	}
	if got := CheapestFlight(4, flights, 0, 3, 2); got != 400 {
		t.Errorf("CheapestFlight k=2 = %d; want 400", got)
	}
	tri := [][3]int{{0, 1, 100}, {1, 2, 100}, {0, 2, 500}}
	if got := CheapestFlight(3, tri, 0, 2, 0); got != 500 {
		t.Errorf("CheapestFlight k=0 = %d; want 500", got)
	}
	if got := CheapestFlight(3, [][3]int{{0, 1, 5}}, 0, 2, 3); got != -1 {
		t.Errorf("unreachable = %d; want -1", got)
	}
}
