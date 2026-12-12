package lcs

import "testing"

func TestLCS(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"abcde", "ace", 3},
		{"abc", "abc", 3},
		{"abc", "def", 0},
		{"", "abc", 0},
		{"AGGTAB", "GXTXAYB", 4},
	}
	for _, c := range cases {
		if got := LCS(c.a, c.b); got != c.want {
			t.Errorf("LCS(%q, %q) = %d; want %d", c.a, c.b, got, c.want)
		}
	}
}

func TestLongestCommonSubstring(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"abcdxyz", "xyzabcd", 4},
		{"zxabcdezy", "yzabcdezx", 6},
		{"abc", "def", 0},
		{"", "", 0},
		{"abcde", "ace", 1},
	}
	for _, c := range cases {
		if got := LongestCommonSubstring(c.a, c.b); got != c.want {
			t.Errorf("LongestCommonSubstring(%q, %q) = %d; want %d", c.a, c.b, got, c.want)
		}
	}
}
