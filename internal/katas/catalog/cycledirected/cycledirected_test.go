package cycledirected

import "testing"

func TestHasCycle(t *testing.T) {
	cases := []struct {
		n     int
		edges [][2]int
		want  bool
	}{
		{3, [][2]int{{0, 1}, {1, 2}, {2, 0}}, true},
		{3, [][2]int{{0, 1}, {1, 2}, {0, 2}}, false},
		{4, [][2]int{{0, 1}, {2, 3}, {3, 2}}, true},
		{1, [][2]int{{0, 0}}, true},
		{4, [][2]int{{0, 1}, {0, 2}, {1, 3}, {2, 3}}, false},
		{2, nil, false},
	}
	for _, c := range cases {
		if got := HasCycle(c.n, c.edges); got != c.want {
			t.Errorf("HasCycle(%d, %v) = %v; want %v", c.n, c.edges, got, c.want)
		}
	}
}

func TestTopoOrder(t *testing.T) {
	edges := [][2]int{{5, 2}, {5, 0}, {4, 0}, {4, 1}, {2, 3}, {3, 1}}
	order, ok := TopoOrder(6, edges)
	if !ok || len(order) != 6 {
		t.Fatalf("TopoOrder = %v, %v", order, ok)
	}
	pos := map[int]int{}
	for i, v := range order {
		pos[v] = i
	}
	for _, e := range edges {
		if pos[e[0]] > pos[e[1]] {
			t.Fatalf("order %v violates %v", order, e)
		}
	}
	if order, ok := TopoOrder(3, [][2]int{{0, 1}, {1, 2}, {2, 1}}); ok {
		t.Errorf("TopoOrder with cycle = %v, true; want false", order)
	}
}

func TestHasCycleUndirected(t *testing.T) {
	cases := []struct {
		n     int
		edges [][2]int
		want  bool
	}{
		{3, [][2]int{{0, 1}, {1, 2}, {2, 0}}, true},
		{4, [][2]int{{0, 1}, {1, 2}, {1, 3}}, false},
		{2, [][2]int{{0, 1}, {0, 1}}, true},
		{5, [][2]int{{0, 1}, {3, 4}, {4, 2}, {2, 3}}, true},
		{4, [][2]int{{0, 1}, {2, 3}}, false},
		{3, nil, false},
	}
	for _, c := range cases {
		if got := HasCycleUndirected(c.n, c.edges); got != c.want {
			t.Errorf("HasCycleUndirected(%d, %v) = %v; want %v", c.n, c.edges, got, c.want)
		}
	}
}
