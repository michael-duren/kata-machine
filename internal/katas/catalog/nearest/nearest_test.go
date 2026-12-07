package nearest

import "testing"

func TestFloorCeil(t *testing.T) {
	nums := []int{1, 3, 3, 7, 10}
	cases := []struct{ x, floor, ceil int }{
		{0, -1, 0}, {1, 0, 0}, {2, 0, 1}, {3, 2, 1}, {5, 2, 3}, {7, 3, 3}, {9, 3, 4}, {10, 4, 4}, {11, 4, -1},
	}
	for _, c := range cases {
		if got := Floor(nums, c.x); got != c.floor {
			t.Errorf("Floor(%d) = %d; want %d", c.x, got, c.floor)
		}
		if got := Ceil(nums, c.x); got != c.ceil {
			t.Errorf("Ceil(%d) = %d; want %d", c.x, got, c.ceil)
		}
	}
	if Floor(nil, 3) != -1 || Ceil(nil, 3) != -1 {
		t.Error("empty slice should give -1")
	}
}

func TestClosest(t *testing.T) {
	nums := []int{1, 4, 6, 10}
	cases := []struct{ x, want int }{{-5, 0}, {1, 0}, {2, 0}, {3, 1}, {5, 1}, {7, 2}, {8, 2}, {9, 3}, {50, 3}}
	for _, c := range cases {
		if got := Closest(nums, c.x); got != c.want {
			t.Errorf("Closest(%v, %d) = %d; want %d", nums, c.x, got, c.want)
		}
	}
	if got := Closest([]int{5}, 100); got != 0 {
		t.Errorf("Closest single = %d", got)
	}
}
