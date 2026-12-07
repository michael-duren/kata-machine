package editdistance

import "testing"

func TestMinDistance(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"horse", "ros", 3},
		{"intention", "execution", 5},
		{"", "abc", 3},
		{"abc", "", 3},
		{"same", "same", 0},
		{"kitten", "sitting", 3},
	}
	for _, c := range cases {
		if got := MinDistance(c.a, c.b); got != c.want {
			t.Errorf("MinDistance(%q, %q) = %d; want %d", c.a, c.b, got, c.want)
		}
	}
}
