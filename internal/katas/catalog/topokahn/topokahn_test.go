package topokahn

import "testing"

func valid(t *testing.T, n int, edges [][2]int, order []int) {
	t.Helper()
	if len(order) != n {
		t.Fatalf("order %v has %d nodes; want %d", order, len(order), n)
	}
	pos := make(map[int]int, n)
	for i, v := range order {
		if _, dup := pos[v]; dup || v < 0 || v >= n {
			t.Fatalf("order %v is not a permutation of 0..%d", order, n-1)
		}
		pos[v] = i
	}
	for _, e := range edges {
		if pos[e[0]] > pos[e[1]] {
			t.Fatalf("order %v puts %d after %d", order, e[0], e[1])
		}
	}
}

func TestTopoSort(t *testing.T) {
	dags := []struct {
		n     int
		edges [][2]int
	}{
		{6, [][2]int{{5, 2}, {5, 0}, {4, 0}, {4, 1}, {2, 3}, {3, 1}}},
		{3, nil},
		{4, [][2]int{{0, 1}, {1, 2}, {2, 3}}},
		{1, nil},
	}
	for _, d := range dags {
		order, ok := TopoSort(d.n, d.edges)
		if !ok {
			t.Fatalf("TopoSort(%d, %v) reported a cycle", d.n, d.edges)
		}
		valid(t, d.n, d.edges, order)
	}
	if _, ok := TopoSort(3, [][2]int{{0, 1}, {1, 2}, {2, 0}}); ok {
		t.Error("TopoSort accepted a cycle")
	}
	if _, ok := TopoSort(2, [][2]int{{1, 1}}); ok {
		t.Error("TopoSort accepted a self loop")
	}
}

func TestCanFinish(t *testing.T) {
	if !CanFinish(2, [][2]int{{1, 0}}) {
		t.Error("CanFinish(2, [[1 0]]) = false")
	}
	if CanFinish(2, [][2]int{{1, 0}, {0, 1}}) {
		t.Error("CanFinish with cycle = true")
	}
}
