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
	cases := []struct{ in, want []int }{
		{[]int{73, 74, 75, 71, 69, 72, 76, 73}, []int{1, 1, 4, 2, 1, 1, 0, 0}},
		{[]int{30, 40, 50, 60}, []int{1, 1, 1, 0}},
		{[]int{90, 80, 70}, []int{0, 0, 0}},
		{[]int{70, 70, 71}, []int{2, 1, 0}},
	}
	for _, c := range cases {
		if got := DailyTemperatures(c.in); !slices.Equal(got, c.want) {
			t.Errorf("DailyTemperatures(%v) = %v; want %v", c.in, got, c.want)
		}
	}
}

func TestNextGreaterCircular(t *testing.T) {
	cases := []struct{ in, want []int }{
		{[]int{1, 2, 1}, []int{2, -1, 2}},
		{[]int{1, 2, 3, 4, 3}, []int{2, 3, 4, -1, 4}},
		{[]int{5}, []int{-1}},
		{[]int{2, 2, 2}, []int{-1, -1, -1}},
		{[]int{5, 4, 3, 2, 1}, []int{-1, 5, 5, 5, 5}},
	}
	for _, c := range cases {
		if got := NextGreaterCircular(c.in); !slices.Equal(got, c.want) {
			t.Errorf("NextGreaterCircular(%v) = %v; want %v", c.in, got, c.want)
		}
	}
}
