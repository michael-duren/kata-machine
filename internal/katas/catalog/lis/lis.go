// Package lis is the longest increasing subsequence kata, O(n^2) DP and O(n log n) patience sorting.
package lis

import "sort"

// LengthOfLIS returns the length of the longest strictly increasing subsequence in O(n log n).
// Template: tails[k] = smallest tail of an increasing run of length k+1; lower-bound each x into tails.
func LengthOfLIS(nums []int) int {
	var tails []int
	for _, x := range nums {
		i := sort.SearchInts(tails, x)
		if i == len(tails) {
			tails = append(tails, x)
		} else {
			tails[i] = x
		}
	}
	return len(tails)
}

// LengthOfLISQuadratic returns the same answer with dp[i] = 1 + max(dp[j]) over j < i, nums[j] < nums[i].
func LengthOfLISQuadratic(nums []int) int {
	dp := make([]int, len(nums))
	best := 0
	for i := range nums {
		dp[i] = 1
		for j := range i {
			if nums[j] < nums[i] {
				dp[i] = max(dp[i], dp[j]+1)
			}
		}
		best = max(best, dp[i])
	}
	return best
}
