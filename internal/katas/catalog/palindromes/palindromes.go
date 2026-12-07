// Package palindromes is the expand-around-center kata.
package palindromes

// LongestPalindrome returns the longest palindromic substring of s (bytes), the leftmost on ties.
// Template: for each center i try odd (i, i) and even (i, i+1); expand while s[l] == s[r].
func LongestPalindrome(s string) string {
	bestL, bestR := 0, 0
	expand := func(l, r int) {
		for l >= 0 && r < len(s) && s[l] == s[r] {
			l--
			r++
		}
		if r-l-1 > bestR-bestL {
			bestL, bestR = l+1, r
		}
	}
	for i := range len(s) {
		expand(i, i)
		expand(i, i+1)
	}
	return s[bestL:bestR]
}

// CountPalindromes returns how many substrings of s (counted by position) are palindromes.
func CountPalindromes(s string) int {
	count := 0
	for center := range 2*len(s) - 1 {
		l, r := center/2, center/2+center%2
		for l >= 0 && r < len(s) && s[l] == s[r] {
			count++
			l--
			r++
		}
	}
	return count
}

// IsPalindrome reports whether s reads the same backwards considering only ASCII letters and digits, ignoring case.
func IsPalindrome(s string) bool {
	clean := func(b byte) (byte, bool) {
		switch {
		case b >= 'A' && b <= 'Z':
			return b + 'a' - 'A', true
		case b >= 'a' && b <= 'z', b >= '0' && b <= '9':
			return b, true
		}
		return 0, false
	}
	for l, r := 0, len(s)-1; l < r; {
		a, okA := clean(s[l])
		if !okA {
			l++
			continue
		}
		b, okB := clean(s[r])
		if !okB {
			r--
			continue
		}
		if a != b {
			return false
		}
		l++
		r--
	}
	return true
}
