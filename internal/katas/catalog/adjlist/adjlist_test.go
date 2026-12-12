package adjlist

import (
	"reflect"
	"testing"
)

func TestBuild(t *testing.T) {
	edges := [][2]int{{0, 1}, {1, 2}, {0, 2}}
	if got, want := Build(4, edges, false), [][]int{{1, 2}, {0, 2}, {1, 0}, nil}; !reflect.DeepEqual(got, want) {
		t.Errorf("undirected Build = %v; want %v", got, want)
	}
	if got, want := Build(3, edges, true), [][]int{{1, 2}, {2}, nil}; !reflect.DeepEqual(got, want) {
		t.Errorf("directed Build = %v; want %v", got, want)
	}
}

func TestCountComponents(t *testing.T) {
	cases := []struct {
		n     int
		edges [][2]int
		want  int
	}{
		{5, [][2]int{{0, 1}, {1, 2}, {3, 4}}, 2},
		{5, [][2]int{{0, 1}, {1, 2}, {2, 3}, {3, 4}}, 1},
		{3, nil, 3},
		{4, [][2]int{{0, 1}, {1, 0}}, 3},
	}
	for _, c := range cases {
		if got := CountComponents(c.n, c.edges); got != c.want {
			t.Errorf("CountComponents(%d, %v) = %d; want %d", c.n, c.edges, got, c.want)
		}
	}
}

func TestValidTree(t *testing.T) {
	cases := []struct {
		n     int
		edges [][2]int
		want  bool
	}{
		{5, [][2]int{{0, 1}, {0, 2}, {0, 3}, {1, 4}}, true},
		{5, [][2]int{{0, 1}, {1, 2}, {2, 3}, {1, 3}, {1, 4}}, false},
		{4, [][2]int{{0, 1}, {2, 3}, {1, 2}}, true},
		{4, [][2]int{{0, 1}, {1, 0}, {2, 3}}, false},
		{1, nil, true},
		{4, [][2]int{{0, 1}, {2, 3}}, false},
		{4, [][2]int{{0, 1}, {1, 2}, {2, 0}}, false},
		{2, nil, false},
	}
	for _, c := range cases {
		if got := ValidTree(c.n, c.edges); got != c.want {
			t.Errorf("ValidTree(%d, %v) = %v; want %v", c.n, c.edges, got, c.want)
		}
	}
}
