package longestunique

import "testing"

func TestLongestUnique(t *testing.T) {
	cases := []struct {
		s    string
		want int
	}{
		{"abcabcbb", 3},
		{"bbbbb", 1},
		{"pwwkew", 3},
		{"", 0},
		{"abcdef", 6},
		{"abba", 2},
		{"dvdf", 3},
	}
	for _, c := range cases {
		if got := LongestUnique(c.s); got != c.want {
			t.Errorf("LongestUnique(%q) = %d; want %d", c.s, got, c.want)
		}
	}
}
