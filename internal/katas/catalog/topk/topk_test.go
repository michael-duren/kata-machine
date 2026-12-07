package topk

import (
	"reflect"
	"slices"
	"testing"
)

func TestTopKFrequent(t *testing.T) {
	cases := []struct {
		nums []int
		k    int
		want []int
	}{
		{[]int{1, 1, 1, 2, 2, 3}, 2, []int{1, 2}},
		{[]int{1}, 1, []int{1}},
		{[]int{4, 4, 4, 4, 5, 5, 5, 6, 6, 7}, 3, []int{4, 5, 6}},
		{[]int{9, 8, 8, 9, 9}, 1, []int{9}},
	}
	for _, c := range cases {
		if got := TopKFrequent(c.nums, c.k); !slices.Equal(got, c.want) {
			t.Errorf("TopKFrequent(%v, %d) = %v; want %v", c.nums, c.k, got, c.want)
		}
	}
}

func TestKClosest(t *testing.T) {
	got := KClosest([][2]int{{3, 3}, {5, -1}, {-2, 4}, {1, 0}}, 2)
	want := [][2]int{{1, 0}, {3, 3}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("KClosest = %v; want %v", got, want)
	}
}
