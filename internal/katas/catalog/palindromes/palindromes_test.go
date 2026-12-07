package palindromes

import "testing"

func TestLongestPalindrome(t *testing.T) {
	cases := map[string]string{"babad": "bab", "cbbd": "bb", "a": "a", "": "", "forgeeksskeegfor": "geeksskeeg", "abc": "a"}
	for s, want := range cases {
		if got := LongestPalindrome(s); got != want {
			t.Errorf("LongestPalindrome(%q) = %q; want %q", s, got, want)
		}
	}
}

func TestCountPalindromes(t *testing.T) {
	cases := map[string]int{"abc": 3, "aaa": 6, "abba": 6, "": 0}
	for s, want := range cases {
		if got := CountPalindromes(s); got != want {
			t.Errorf("CountPalindromes(%q) = %d; want %d", s, got, want)
		}
	}
}

func TestIsPalindrome(t *testing.T) {
	cases := map[string]bool{"A man, a plan, a canal: Panama": true, "race a car": false, " ": true, "0P": false, "ab_a": true}
	for s, want := range cases {
		if got := IsPalindrome(s); got != want {
			t.Errorf("IsPalindrome(%q) = %v; want %v", s, got, want)
		}
	}
}
