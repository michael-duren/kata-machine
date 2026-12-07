// Package varwindow is the variable-size sliding window template, in its "longest" and "shortest" forms.
package varwindow

// LongestUnique returns the length of the longest substring of s (bytes) without a repeated byte.
// Template (longest): grow r; while the window is invalid, shrink l; then record r-l+1.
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

// MinSubarrayLen returns the length of the shortest subarray of positive nums with sum >= target, or 0.
// Template (shortest): grow r; while the window is valid, record r-l+1 and shrink l.
func MinSubarrayLen(target int, nums []int) int {
	best, sum, l := 0, 0, 0
	for r, v := range nums {
		sum += v
		for sum >= target {
			if best == 0 || r-l+1 < best {
				best = r - l + 1
			}
			sum -= nums[l]
			l++
		}
	}
	return best
}

// CharacterReplacement returns the longest substring of uppercase s that becomes one repeated letter after at most
// k replacements. Valid window: length - (count of its most common letter) <= k.
func CharacterReplacement(s string, k int) int {
	var count [26]int
	best, top, l := 0, 0, 0
	for r := 0; r < len(s); r++ {
		count[s[r]-'A']++
		top = max(top, count[s[r]-'A'])
		for r-l+1-top > k {
			count[s[l]-'A']--
			l++
		}
		best = max(best, r-l+1)
	}
	return best
}
