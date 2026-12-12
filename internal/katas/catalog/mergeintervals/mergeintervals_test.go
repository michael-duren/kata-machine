package mergeintervals

import (
	"reflect"
	"testing"
)

func TestMerge(t *testing.T) {
	cases := []struct{ in, want [][2]int }{
		{[][2]int{{1, 3}, {2, 6}, {8, 10}, {15, 18}}, [][2]int{{1, 6}, {8, 10}, {15, 18}}},
		{[][2]int{{1, 4}, {4, 5}}, [][2]int{{1, 5}}},
		{[][2]int{{5, 7}, {1, 2}}, [][2]int{{1, 2}, {5, 7}}},
		{[][2]int{{1, 10}, {2, 3}, {4, 5}}, [][2]int{{1, 10}}},
		{[][2]int{}, [][2]int{}},
	}
	for _, c := range cases {
		if got := Merge(c.in); !reflect.DeepEqual(got, c.want) {
			t.Errorf("Merge(%v) = %v; want %v", c.in, got, c.want)
		}
	}
}

func TestInsert(t *testing.T) {
	cases := []struct {
		in   [][2]int
		iv   [2]int
		want [][2]int
	}{
		{[][2]int{{1, 3}, {6, 9}}, [2]int{2, 5}, [][2]int{{1, 5}, {6, 9}}},
		{[][2]int{{1, 2}, {3, 5}, {6, 7}, {8, 10}, {12, 16}}, [2]int{4, 8}, [][2]int{{1, 2}, {3, 10}, {12, 16}}},
		{[][2]int{}, [2]int{5, 7}, [][2]int{{5, 7}}},
		{[][2]int{{1, 5}}, [2]int{6, 8}, [][2]int{{1, 5}, {6, 8}}},
		{[][2]int{{3, 5}}, [2]int{0, 1}, [][2]int{{0, 1}, {3, 5}}},
		{[][2]int{{1, 5}}, [2]int{5, 7}, [][2]int{{1, 7}}},
		{[][2]int{{1, 2}, {3, 4}}, [2]int{0, 5}, [][2]int{{0, 5}}},
	}
	for _, c := range cases {
		if got := Insert(c.in, c.iv); !reflect.DeepEqual(got, c.want) {
			t.Errorf("Insert(%v, %v) = %v; want %v", c.in, c.iv, got, c.want)
		}
	}
}

func TestEraseOverlap(t *testing.T) {
	cases := []struct {
		in   [][2]int
		want int
	}{
		{[][2]int{{1, 2}, {2, 3}, {3, 4}, {1, 3}}, 1},
		{[][2]int{{1, 2}, {1, 2}, {1, 2}}, 2},
		{[][2]int{{1, 2}, {2, 3}}, 0},
		{[][2]int{{-5, -1}, {-3, 0}}, 1},
		{[][2]int{{1, 100}, {2, 3}, {3, 4}}, 1},
		{nil, 0},
	}
	for _, c := range cases {
		if got := EraseOverlap(c.in); got != c.want {
			t.Errorf("EraseOverlap(%v) = %d; want %d", c.in, got, c.want)
		}
	}
}
