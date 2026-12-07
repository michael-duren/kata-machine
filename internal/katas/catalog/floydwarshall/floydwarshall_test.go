package floydwarshall

import (
	"reflect"
	"testing"
)

func TestAllPairs(t *testing.T) {
	edges := [][3]int{{0, 1, 3}, {0, 3, 7}, {1, 0, 8}, {1, 2, 2}, {2, 0, 5}, {2, 3, 1}, {3, 0, 2}}
	want := [][]int{
		{0, 3, 5, 6},
		{5, 0, 2, 3},
		{3, 6, 0, 1},
		{2, 5, 7, 0},
	}
	if got := AllPairs(4, edges); !reflect.DeepEqual(got, want) {
		t.Errorf("AllPairs = %v; want %v", got, want)
	}
	got := AllPairs(3, [][3]int{{0, 1, -2}, {1, 2, 3}, {0, 2, 5}})
	want = [][]int{{0, -2, 1}, {Inf, 0, 3}, {Inf, Inf, 0}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("AllPairs(negative edge) = %v; want %v", got, want)
	}
}
