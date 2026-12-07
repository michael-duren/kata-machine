// Package coinchange is the unbounded knapsack DP kata.
package coinchange

// MinCoins returns the fewest coins summing to amount (unlimited supply of each), or -1.
// Template: dp[0] = 0, others = amount+1 (infinity); for a in 1..amount, for each coin: dp[a] = min(dp[a], dp[a-c]+1).
func MinCoins(coins []int, amount int) int {
	dp := make([]int, amount+1)
	for a := 1; a <= amount; a++ {
		dp[a] = amount + 1
		for _, c := range coins {
			if c <= a {
				dp[a] = min(dp[a], dp[a-c]+1)
			}
		}
	}
	if dp[amount] > amount {
		return -1
	}
	return dp[amount]
}

// Ways counts the combinations (order ignored) of coins summing to amount: loop coins outside, amounts inside.
func Ways(coins []int, amount int) int {
	dp := make([]int, amount+1)
	dp[0] = 1
	for _, c := range coins {
		for a := c; a <= amount; a++ {
			dp[a] += dp[a-c]
		}
	}
	return dp[amount]
}
