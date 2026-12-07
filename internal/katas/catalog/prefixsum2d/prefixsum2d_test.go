package prefixsum2d

import "testing"

func TestPrefix(t *testing.T) {
	p := NewPrefix([]int{-2, 0, 3, -5, 2, -1})
	cases := []struct{ l, r, want int }{{0, 2, 1}, {2, 5, -1}, {0, 5, -3}, {3, 3, -5}}
	for _, c := range cases {
		if got := p.Sum(c.l, c.r); got != c.want {
			t.Errorf("Sum(%d, %d) = %d; want %d", c.l, c.r, got, c.want)
		}
	}
}

func TestMatrix(t *testing.T) {
	m := NewMatrix([][]int{
		{3, 0, 1, 4, 2},
		{5, 6, 3, 2, 1},
		{1, 2, 0, 1, 5},
		{4, 1, 0, 1, 7},
		{1, 0, 3, 0, 5},
	})
	cases := []struct{ r1, c1, r2, c2, want int }{
		{2, 1, 4, 3, 8},
		{1, 1, 2, 2, 11},
		{1, 2, 2, 4, 12},
		{0, 0, 0, 0, 3},
		{0, 0, 4, 4, 58},
	}
	for _, c := range cases {
		if got := m.Sum(c.r1, c.c1, c.r2, c.c2); got != c.want {
			t.Errorf("Sum(%d,%d,%d,%d) = %d; want %d", c.r1, c.c1, c.r2, c.c2, got, c.want)
		}
	}
}
