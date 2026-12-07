package nextgreater

import (
	"slices"
	"testing"
)

func TestNextGreater(t *testing.T) {
	cases := []struct{ in, want []int }{
		{[]int{2, 1, 2, 4, 3}, []int{4, 2, 4, -1, -1}},
		{[]int{1, 2, 3}, []int{2, 3, -1}},
		{[]int{3, 2, 1}, []int{-1, -1, -1}},
		{[]int{5, 5, 6}, []int{6, 6, -1}},
		{[]int{}, []int{}},
	}
	for _, c := range cases {
		if got := NextGreater(c.in); !slices.Equal(got, c.want) {
			t.Errorf("NextGreater(%v) = %v; want %v", c.in, got, c.want)
		}
	}
}

func TestDailyTemperatures(t *testing.T) {
	in := []int{73, 74, 75, 71, 69, 72, 76, 73}
	want := []int{1, 1, 4, 2, 1, 1, 0, 0}
	if got := DailyTemperatures(in); !slices.Equal(got, want) {
		t.Errorf("DailyTemperatures = %v; want %v", got, want)
	}
}

func TestNextGreaterCircular(t *testing.T) {
	cases := []struct{ in, want []int }{
		{[]int{1, 2, 1}, []int{2, -1, 2}},
		{[]int{1, 2, 3, 4, 3}, []int{2, 3, 4, -1, 4}},
		{[]int{5}, []int{-1}},
	}
	for _, c := range cases {
		if got := NextGreaterCircular(c.in); !slices.Equal(got, c.want) {
			t.Errorf("NextGreaterCircular(%v) = %v; want %v", c.in, got, c.want)
		}
	}
}
