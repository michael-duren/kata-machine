// Package editdistance is the Levenshtein distance DP kata.
package editdistance

// MinDistance returns the fewest single-byte inserts, deletes or replaces turning a into b.
// Template: dp[i][0] = i, dp[0][j] = j; match: dp[i-1][j-1]; else 1 + min(replace, delete, insert).
func MinDistance(a, b string) int {
	dp := make([][]int, len(a)+1)
	for i := range dp {
		dp[i] = make([]int, len(b)+1)
		dp[i][0] = i
	}
	for j := range dp[0] {
		dp[0][j] = j
	}
	for i := 1; i <= len(a); i++ {
		for j := 1; j <= len(b); j++ {
			if a[i-1] == b[j-1] {
				dp[i][j] = dp[i-1][j-1]
			} else {
				dp[i][j] = 1 + min(dp[i-1][j-1], dp[i-1][j], dp[i][j-1])
			}
		}
	}
	return dp[len(a)][len(b)]
}
