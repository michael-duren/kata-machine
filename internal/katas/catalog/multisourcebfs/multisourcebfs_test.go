package multisourcebfs

import (
	"reflect"
	"testing"
)

func TestOrangesRotting(t *testing.T) {
	cases := []struct {
		grid [][]int
		want int
	}{
		{[][]int{{2, 1, 1}, {1, 1, 0}, {0, 1, 1}}, 4},
		{[][]int{{2, 1, 1}, {0, 1, 1}, {1, 0, 1}}, -1},
		{[][]int{{0, 2}}, 0},
		{[][]int{{0}}, 0},
		{[][]int{{1}}, -1},
		{[][]int{{2, 1, 1, 1, 2}}, 2},
	}
	for _, c := range cases {
		if got := OrangesRotting(c.grid); got != c.want {
			t.Errorf("OrangesRotting = %d; want %d", got, c.want)
		}
	}
}

func TestNearestZero(t *testing.T) {
	got := NearestZero([][]int{{0, 0, 0}, {0, 1, 0}, {1, 1, 1}})
	want := [][]int{{0, 0, 0}, {0, 1, 0}, {1, 2, 1}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("NearestZero = %v; want %v", got, want)
	}
	got = NearestZero([][]int{{1, 1, 1}, {1, 1, 1}, {1, 1, 0}})
	want = [][]int{{4, 3, 2}, {3, 2, 1}, {2, 1, 0}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("NearestZero (far cells) = %v; want %v", got, want)
	}
	got = NearestZero([][]int{{0, 1, 1, 1, 0}})
	want = [][]int{{0, 1, 2, 1, 0}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("NearestZero (two sources) = %v; want %v", got, want)
	}
}
