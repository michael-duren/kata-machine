package kmp

import (
	"slices"
	"testing"
)

func TestPrefixFunction(t *testing.T) {
	cases := map[string][]int{
		"abcabcd":  {0, 0, 0, 1, 2, 3, 0},
		"aabaaab":  {0, 1, 0, 1, 2, 2, 3},
		"aaaa":     {0, 1, 2, 3},
		"abacabab": {0, 0, 1, 0, 1, 2, 3, 2},
		"":         {},
	}
	for s, want := range cases {
		if got := PrefixFunction(s); !slices.Equal(got, want) {
			t.Errorf("PrefixFunction(%q) = %v; want %v", s, got, want)
		}
	}
}

func TestSearch(t *testing.T) {
	cases := []struct {
		text, pattern string
		want          []int
	}{
		{"ababcabcabababd", "ababd", []int{10}},
		{"aaaaa", "aa", []int{0, 1, 2, 3}},
		{"hello", "ll", []int{2}},
		{"abc", "d", []int{}},
		{"ab", "abc", []int{}},
		{"abcabcabc", "abc", []int{0, 3, 6}},
	}
	for _, c := range cases {
		if got := Search(c.text, c.pattern); !slices.Equal(got, c.want) {
			t.Errorf("Search(%q, %q) = %v; want %v", c.text, c.pattern, got, c.want)
		}
	}
}
