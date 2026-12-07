// Package kmp is the prefix function (Knuth-Morris-Pratt) string matching kata.
package kmp

// PrefixFunction returns pi where pi[i] is the length of the longest proper prefix of s[:i+1] that is also a suffix.
// Template: k := pi[i-1]; while k > 0 && s[i] != s[k] { k = pi[k-1] }; if s[i] == s[k] { k++ }; pi[i] = k.
func PrefixFunction(s string) []int {
	pi := make([]int, len(s))
	for i := 1; i < len(s); i++ {
		k := pi[i-1]
		for k > 0 && s[i] != s[k] {
			k = pi[k-1]
		}
		if s[i] == s[k] {
			k++
		}
		pi[i] = k
	}
	return pi
}

// Search returns every start index where non-empty pattern occurs in text (overlaps included), in O(n+m).
func Search(text, pattern string) []int {
	pi := PrefixFunction(pattern)
	out := []int{}
	k := 0
	for i := 0; i < len(text); i++ {
		for k > 0 && text[i] != pattern[k] {
			k = pi[k-1]
		}
		if text[i] == pattern[k] {
			k++
		}
		if k == len(pattern) {
			out = append(out, i-k+1)
			k = pi[k-1]
		}
	}
	return out
}
