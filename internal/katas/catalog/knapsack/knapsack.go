// Package knapsack is the 0/1 knapsack DP kata.
package knapsack

// Knapsack returns the most value from items (each used at most once) with total weight <= capacity.
// Template: 1D dp over capacity, iterating capacity downward so each item counts once: dp[c] = max(dp[c], dp[c-w]+v).
func Knapsack(weights, values []int, capacity int) int {
	dp := make([]int, capacity+1)
	for i, w := range weights {
		for c := capacity; c >= w; c-- {
			dp[c] = max(dp[c], dp[c-w]+values[i])
		}
	}
	return dp[capacity]
}

// CanPartition reports whether nums (positive) splits into two subsets of equal sum (subset-sum boolean knapsack).
func CanPartition(nums []int) bool {
	total := 0
	for _, v := range nums {
		total += v
	}
	if total%2 != 0 {
		return false
	}
	target := total / 2
	dp := make([]bool, target+1)
	dp[0] = true
	for _, v := range nums {
		for s := target; s >= v; s-- {
			dp[s] = dp[s] || dp[s-v]
		}
	}
	return dp[target]
}
