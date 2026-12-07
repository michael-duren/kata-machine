// Package islands is the grid flood fill (connected components on a grid) kata.
package islands

// NumIslands counts groups of 4-directionally connected '1' cells; it may modify grid.
// Template: scan every cell; on an unvisited '1', count++ and flood fill (DFS) to sink its island.
func NumIslands(grid [][]byte) int {
	var sink func(r, c int)
	sink = func(r, c int) {
		if r < 0 || r >= len(grid) || c < 0 || c >= len(grid[r]) || grid[r][c] != '1' {
			return
		}
		grid[r][c] = '0'
		sink(r+1, c)
		sink(r-1, c)
		sink(r, c+1)
		sink(r, c-1)
	}
	count := 0
	for r := range grid {
		for c := range grid[r] {
			if grid[r][c] == '1' {
				count++
				sink(r, c)
			}
		}
	}
	return count
}

// MaxAreaOfIsland returns the size of the largest island of 1 cells in a 0/1 grid, or 0; it may modify grid.
func MaxAreaOfIsland(grid [][]int) int {
	var area func(r, c int) int
	area = func(r, c int) int {
		if r < 0 || r >= len(grid) || c < 0 || c >= len(grid[r]) || grid[r][c] != 1 {
			return 0
		}
		grid[r][c] = 0
		return 1 + area(r+1, c) + area(r-1, c) + area(r, c+1) + area(r, c-1)
	}
	best := 0
	for r := range grid {
		for c := range grid[r] {
			best = max(best, area(r, c))
		}
	}
	return best
}
