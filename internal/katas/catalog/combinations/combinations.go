// Package combinations is the choose-k backtracking kata.
package combinations

import "slices"

// Combine returns every k-sized combination of 1..n, in any order.
// Template: dfs(start): if len(path) == k record; for i := start; i <= n; i++ { push i; dfs(i+1); pop }.
func Combine(n, k int) [][]int {
	var out [][]int
	var path []int
	var dfs func(int)
	dfs = func(start int) {
		if len(path) == k {
			out = append(out, slices.Clone(path))
			return
		}
		for i := start; i <= n-(k-len(path))+1; i++ {
			path = append(path, i)
			dfs(i + 1)
			path = path[:len(path)-1]
		}
	}
	dfs(1)
	return out
}

// LetterCombinations returns every string a phone keypad digit string (2-9) can spell, in any order; "" gives none.
func LetterCombinations(digits string) []string {
	if digits == "" {
		return nil
	}
	keys := []string{"", "", "abc", "def", "ghi", "jkl", "mno", "pqrs", "tuv", "wxyz"}
	var out []string
	buf := make([]byte, 0, len(digits))
	var dfs func(int)
	dfs = func(i int) {
		if i == len(digits) {
			out = append(out, string(buf))
			return
		}
		for _, c := range []byte(keys[digits[i]-'0']) {
			buf = append(buf, c)
			dfs(i + 1)
			buf = buf[:len(buf)-1]
		}
	}
	dfs(0)
	return out
}
