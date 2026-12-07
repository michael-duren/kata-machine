// Package permutations is the used-array backtracking kata.
package permutations

import "slices"

// Permute returns every ordering of distinct nums, in any order.
// Template: used []bool + path; dfs(): if len(path) == n record a copy; for each unused i { mark, push, dfs, pop, unmark }.
func Permute(nums []int) [][]int {
	var out [][]int
	used := make([]bool, len(nums))
	var path []int
	var dfs func()
	dfs = func() {
		if len(path) == len(nums) {
			out = append(out, slices.Clone(path))
			return
		}
		for i, v := range nums {
			if used[i] {
				continue
			}
			used[i] = true
			path = append(path, v)
			dfs()
			path = path[:len(path)-1]
			used[i] = false
		}
	}
	dfs()
	return out
}

// PermuteUnique returns every distinct ordering of nums, which may repeat values.
// Sort first; skip nums[i] when it equals nums[i-1] and nums[i-1] is not used.
func PermuteUnique(nums []int) [][]int {
	nums = slices.Clone(nums)
	slices.Sort(nums)
	var out [][]int
	used := make([]bool, len(nums))
	var path []int
	var dfs func()
	dfs = func() {
		if len(path) == len(nums) {
			out = append(out, slices.Clone(path))
			return
		}
		for i, v := range nums {
			if used[i] || (i > 0 && nums[i] == nums[i-1] && !used[i-1]) {
				continue
			}
			used[i] = true
			path = append(path, v)
			dfs()
			path = path[:len(path)-1]
			used[i] = false
		}
	}
	dfs()
	return out
}
