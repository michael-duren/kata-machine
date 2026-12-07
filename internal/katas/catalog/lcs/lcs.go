// Package lcs is the two-string DP table kata.
package lcs

// LCS returns the length of the longest common subsequence of a and b (bytes).
// Template: dp[i+1][j+1] = dp[i][j]+1 if a[i] == b[j], else max(dp[i][j+1], dp[i+1][j]); size (n+1) x (m+1).
func LCS(a, b string) int {
	dp := make([][]int, len(a)+1)
	for i := range dp {
		dp[i] = make([]int, len(b)+1)
	}
	for i := range len(a) {
		for j := range len(b) {
			if a[i] == b[j] {
				dp[i+1][j+1] = dp[i][j] + 1
			} else {
				dp[i+1][j+1] = max(dp[i][j+1], dp[i+1][j])
			}
		}
	}
	return dp[len(a)][len(b)]
}

// LongestCommonSubstring returns the length of the longest contiguous run shared by a and b.
func LongestCommonSubstring(a, b string) int {
	prev := make([]int, len(b)+1)
	best := 0
	for i := range len(a) {
		cur := make([]int, len(b)+1)
		for j := range len(b) {
			if a[i] == b[j] {
				cur[j+1] = prev[j] + 1
				best = max(best, cur[j+1])
			}
		}
		prev = cur
	}
	return best
}
