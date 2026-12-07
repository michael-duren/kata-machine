// Package wordbreak is the prefix DP over a string kata.
package wordbreak

// WordBreak reports whether s splits into a sequence of dictionary words (reusable).
// Template: dp[0] = true; dp[i] = any j < i with dp[j] && s[j:i] in dict.
func WordBreak(s string, dict []string) bool {
	words := map[string]bool{}
	for _, w := range dict {
		words[w] = true
	}
	dp := make([]bool, len(s)+1)
	dp[0] = true
	for i := 1; i <= len(s); i++ {
		for j := range i {
			if dp[j] && words[s[j:i]] {
				dp[i] = true
				break
			}
		}
	}
	return dp[len(s)]
}

// NumDecodings counts ways to decode a digit string where "1".."26" map to letters.
func NumDecodings(s string) int {
	prev2, prev1 := 0, 1
	for i := range len(s) {
		cur := 0
		if s[i] != '0' {
			cur = prev1
		}
		if i > 0 && (s[i-1] == '1' || (s[i-1] == '2' && s[i] <= '6')) {
			cur += prev2
		}
		prev2, prev1 = prev1, cur
	}
	return prev1
}
