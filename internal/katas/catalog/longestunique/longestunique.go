// Package longestunique is the variable-size sliding window kata.
package longestunique

// LongestUnique returns the length of the longest substring of s (bytes) with no repeated byte.
// Template: expand r each step; while the window is invalid, shrink l; record r-l+1.
func LongestUnique(s string) int {
	var count [256]int
	best, l := 0, 0
	for r := 0; r < len(s); r++ {
		count[s[r]]++
		for count[s[r]] > 1 {
			count[s[l]]--
			l++
		}
		best = max(best, r-l+1)
	}
	return best
}
