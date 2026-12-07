package graphbfs

import (
	"slices"
	"testing"
)

func graph() [][]int {
	return [][]int{
		0: {1, 2},
		1: {0, 3, 4},
		2: {0, 5},
		3: {1},
		4: {1, 5},
		5: {2, 4},
		6: {7},
		7: {6},
	}
}

func TestOrder(t *testing.T) {
	if got, want := Order(graph(), 0), []int{0, 1, 2, 3, 4, 5}; !slices.Equal(got, want) {
		t.Errorf("Order(0) = %v; want %v", got, want)
	}
	if got, want := Order(graph(), 6), []int{6, 7}; !slices.Equal(got, want) {
		t.Errorf("Order(6) = %v; want %v", got, want)
	}
}

func TestDistances(t *testing.T) {
	if got, want := Distances(graph(), 0), []int{0, 1, 1, 2, 2, 2, -1, -1}; !slices.Equal(got, want) {
		t.Errorf("Distances(0) = %v; want %v", got, want)
	}
	if got, want := Distances(graph(), 3), []int{2, 1, 3, 0, 2, 3, -1, -1}; !slices.Equal(got, want) {
		t.Errorf("Distances(3) = %v; want %v", got, want)
	}
}

func TestPath(t *testing.T) {
	g := graph()
	p := Path(g, 3, 5)
	if len(p) != 4 || p[0] != 3 || p[3] != 5 {
		t.Fatalf("Path(3, 5) = %v; want a 4-node path from 3 to 5", p)
	}
	for i := 0; i+1 < len(p); i++ {
		if !slices.Contains(g[p[i]], p[i+1]) {
			t.Fatalf("Path(3, 5) = %v uses missing edge %d-%d", p, p[i], p[i+1])
		}
	}
	if Path(g, 0, 7) != nil {
		t.Error("Path to unreachable node should be nil")
	}
	if got := Path(g, 2, 2); !slices.Equal(got, []int{2}) {
		t.Errorf("Path(2, 2) = %v", got)
	}
}
