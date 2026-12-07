package varwindow

import "testing"

func TestLongestUnique(t *testing.T) {
	for s, want := range map[string]int{"abcabcbb": 3, "bbbbb": 1, "pwwkew": 3, "": 0, "abba": 2, "dvdf": 3} {
		if got := LongestUnique(s); got != want {
			t.Errorf("LongestUnique(%q) = %d; want %d", s, got, want)
		}
	}
}

func TestMinSubarrayLen(t *testing.T) {
	cases := []struct {
		target int
		nums   []int
		want   int
	}{
		{7, []int{2, 3, 1, 2, 4, 3}, 2},
		{4, []int{1, 4, 4}, 1},
		{11, []int{1, 1, 1, 1, 1, 1, 1, 1}, 0},
		{15, []int{1, 2, 3, 4, 5}, 5},
	}
	for _, c := range cases {
		if got := MinSubarrayLen(c.target, c.nums); got != c.want {
			t.Errorf("MinSubarrayLen(%d, %v) = %d; want %d", c.target, c.nums, got, c.want)
		}
	}
}

func TestCharacterReplacement(t *testing.T) {
	cases := []struct {
		s       string
		k, want int
	}{{"ABAB", 2, 4}, {"AABABBA", 1, 4}, {"AAAA", 0, 4}, {"ABCDE", 1, 2}, {"", 3, 0}}
	for _, c := range cases {
		if got := CharacterReplacement(c.s, c.k); got != c.want {
			t.Errorf("CharacterReplacement(%q, %d) = %d; want %d", c.s, c.k, got, c.want)
		}
	}
}
