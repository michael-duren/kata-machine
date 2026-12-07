// Package subsets is the include/exclude backtracking kata.
package subsets

import "slices"

// Subsets returns every subset of distinct nums, in any order.
// Template: var path []int; dfs(start): record a copy of path; for i := start..n-1 { push nums[i]; dfs(i+1); pop }.
func Subsets(nums []int) [][]int {
	var out [][]int
	var path []int
	var dfs func(int)
	dfs = func(start int) {
		out = append(out, slices.Clone(path))
		for i := start; i < len(nums); i++ {
			path = append(path, nums[i])
			dfs(i + 1)
			path = path[:len(path)-1]
		}
	}
	dfs(0)
	return out
}

// SubsetsWithDup returns every distinct subset of nums, which may repeat values: sort, then skip equal siblings.
func SubsetsWithDup(nums []int) [][]int {
	nums = slices.Clone(nums)
	slices.Sort(nums)
	var out [][]int
	var path []int
	var dfs func(int)
	dfs = func(start int) {
		out = append(out, slices.Clone(path))
		for i := start; i < len(nums); i++ {
			if i > start && nums[i] == nums[i-1] {
				continue
			}
			path = append(path, nums[i])
			dfs(i + 1)
			path = path[:len(path)-1]
		}
	}
	dfs(0)
	return out
}
