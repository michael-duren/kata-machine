// Package combinationsum is the target-sum backtracking with pruning kata.
package combinationsum

import "slices"

// CombinationSum returns every multiset of candidates (distinct, positive, reusable) summing to target, any order.
// Template: sort; dfs(start, remain): remain == 0 records; loop i from start, break when c > remain, recurse with i.
func CombinationSum(candidates []int, target int) [][]int {
	cands := slices.Clone(candidates)
	slices.Sort(cands)
	var out [][]int
	var path []int
	var dfs func(start, remain int)
	dfs = func(start, remain int) {
		if remain == 0 {
			out = append(out, slices.Clone(path))
			return
		}
		for i := start; i < len(cands) && cands[i] <= remain; i++ {
			path = append(path, cands[i])
			dfs(i, remain-cands[i])
			path = path[:len(path)-1]
		}
	}
	dfs(0, target)
	return out
}

// CombinationSumOnce is CombinationSum where each candidate (values may repeat) is used at most once, no duplicates.
func CombinationSumOnce(candidates []int, target int) [][]int {
	cands := slices.Clone(candidates)
	slices.Sort(cands)
	var out [][]int
	var path []int
	var dfs func(start, remain int)
	dfs = func(start, remain int) {
		if remain == 0 {
			out = append(out, slices.Clone(path))
			return
		}
		for i := start; i < len(cands) && cands[i] <= remain; i++ {
			if i > start && cands[i] == cands[i-1] {
				continue
			}
			path = append(path, cands[i])
			dfs(i+1, remain-cands[i])
			path = path[:len(path)-1]
		}
	}
	dfs(0, target)
	return out
}
