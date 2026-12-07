package graphdfs

import (
	"reflect"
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

func TestDFS(t *testing.T) {
	for name, fn := range map[string]func([][]int, int) []int{"Recursive": Recursive, "Iterative": Iterative} {
		if got, want := fn(graph(), 0), []int{0, 1, 3, 4, 5, 2}; !slices.Equal(got, want) {
			t.Errorf("%s(0) = %v; want %v", name, got, want)
		}
		if got, want := fn(graph(), 5), []int{5, 2, 0, 1, 3, 4}; !slices.Equal(got, want) {
			t.Errorf("%s(5) = %v; want %v", name, got, want)
		}
		if got, want := fn(graph(), 7), []int{7, 6}; !slices.Equal(got, want) {
			t.Errorf("%s(7) = %v; want %v", name, got, want)
		}
	}
}

func TestCountComponents(t *testing.T) {
	if got := CountComponents(graph()); got != 2 {
		t.Errorf("CountComponents = %d; want 2", got)
	}
	if got := CountComponents([][]int{{}, {}, {}}); got != 3 {
		t.Errorf("CountComponents(isolated) = %d; want 3", got)
	}
}

func TestAllPaths(t *testing.T) {
	got := AllPaths([][]int{{1, 2}, {3}, {3}, {}})
	want := [][]int{{0, 1, 3}, {0, 2, 3}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("AllPaths = %v; want %v", got, want)
	}
	got = AllPaths([][]int{{4, 3, 1}, {3, 2, 4}, {3}, {4}, {}})
	want = [][]int{{0, 4}, {0, 3, 4}, {0, 1, 3, 4}, {0, 1, 2, 3, 4}, {0, 1, 4}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("AllPaths = %v; want %v", got, want)
	}
}
