// Package gridpaths is the 2D grid DP kata.
package gridpaths

// UniquePaths counts right/down paths from the top-left to the bottom-right of an m x n grid.
// Template: dp[r][c] = dp[r-1][c] + dp[r][c-1], first row and column are 1; one row is enough.
func UniquePaths(m, n int) int {
	row := make([]int, n)
	for c := range row {
		row[c] = 1
	}
	for range m - 1 {
		for c := 1; c < n; c++ {
			row[c] += row[c-1]
		}
	}
	return row[n-1]
}

// MinPathSum returns the smallest sum along a right/down path from top-left to bottom-right.
func MinPathSum(grid [][]int) int {
	rows, cols := len(grid), len(grid[0])
	dp := make([]int, cols)
	for r := range rows {
		for c := range cols {
			switch {
			case r == 0 && c == 0:
				dp[c] = grid[0][0]
			case r == 0:
				dp[c] = dp[c-1] + grid[r][c]
			case c == 0:
				dp[c] += grid[r][c]
			default:
				dp[c] = min(dp[c], dp[c-1]) + grid[r][c]
			}
		}
	}
	return dp[cols-1]
}

// UniquePathsWithObstacles is UniquePaths where cells equal to 1 are blocked.
func UniquePathsWithObstacles(grid [][]int) int {
	cols := len(grid[0])
	dp := make([]int, cols)
	dp[0] = 1
	for r := range grid {
		for c := range cols {
			if grid[r][c] == 1 {
				dp[c] = 0
			} else if c > 0 {
				dp[c] += dp[c-1]
			}
		}
	}
	return dp[cols-1]
}

// MaximalSquare returns the area of the largest all-'1' square: dp = 1 + min(up, left, up-left).
func MaximalSquare(matrix [][]byte) int {
	if len(matrix) == 0 {
		return 0
	}
	cols := len(matrix[0])
	prev := make([]int, cols+1)
	best := 0
	for r := range matrix {
		cur := make([]int, cols+1)
		for c := range cols {
			if matrix[r][c] == '1' {
				cur[c+1] = 1 + min(prev[c], prev[c+1], cur[c])
				best = max(best, cur[c+1])
			}
		}
		prev = cur
	}
	return best * best
}
