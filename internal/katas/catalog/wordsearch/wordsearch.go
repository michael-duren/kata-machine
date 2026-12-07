// Package wordsearch is the grid backtracking kata.
package wordsearch

// Exist reports whether word can be traced through 4-directionally adjacent cells without reusing a cell.
// Template: dfs(r, c, i): check bounds and board[r][c] == word[i]; mark the cell; recurse 4 ways; restore the cell.
func Exist(board [][]byte, word string) bool {
	var dfs func(r, c, i int) bool
	dfs = func(r, c, i int) bool {
		if i == len(word) {
			return true
		}
		if r < 0 || r >= len(board) || c < 0 || c >= len(board[r]) || board[r][c] != word[i] {
			return false
		}
		saved := board[r][c]
		board[r][c] = '#'
		found := dfs(r+1, c, i+1) || dfs(r-1, c, i+1) || dfs(r, c+1, i+1) || dfs(r, c-1, i+1)
		board[r][c] = saved
		return found
	}
	for r := range board {
		for c := range board[r] {
			if dfs(r, c, 0) {
				return true
			}
		}
	}
	return false
}
