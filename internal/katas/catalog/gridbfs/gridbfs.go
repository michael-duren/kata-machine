// Package gridbfs is the BFS on a grid kata.
package gridbfs

// ShortestPath returns the fewest 4-directional steps from (0,0) to the bottom-right cell, or -1.
// Cells are 0 (open) or 1 (wall). Template: queue of [r, c]; dirs := [][2]int{{1,0},{-1,0},{0,1},{0,-1}}; bounds check.
func ShortestPath(grid [][]int) int {
	rows := len(grid)
	if rows == 0 || grid[0][0] == 1 {
		return -1
	}
	cols := len(grid[0])
	if grid[rows-1][cols-1] == 1 {
		return -1
	}
	dist := make([][]int, rows)
	for r := range dist {
		dist[r] = make([]int, cols)
		for c := range dist[r] {
			dist[r][c] = -1
		}
	}
	dist[0][0] = 0
	queue := [][2]int{{0, 0}}
	dirs := [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, d := range dirs {
			r, c := cur[0]+d[0], cur[1]+d[1]
			if r < 0 || r >= rows || c < 0 || c >= cols || grid[r][c] == 1 || dist[r][c] >= 0 {
				continue
			}
			dist[r][c] = dist[cur[0]][cur[1]] + 1
			queue = append(queue, [2]int{r, c})
		}
	}
	return dist[rows-1][cols-1]
}

// KnightMoves returns the fewest knight moves from (0,0) to (x,y) on an infinite board.
// By symmetry solve for (|x|, |y|) and keep the search inside a small margin around the target box.
func KnightMoves(x, y int) int {
	x, y = abs(x), abs(y)
	type cell struct{ x, y int }
	seen := map[cell]bool{{0, 0}: true}
	queue := []cell{{0, 0}}
	moves := []cell{{1, 2}, {2, 1}, {-1, 2}, {-2, 1}, {1, -2}, {2, -1}, {-1, -2}, {-2, -1}}
	for steps := 0; ; steps++ {
		for range len(queue) {
			cur := queue[0]
			queue = queue[1:]
			if cur.x == x && cur.y == y {
				return steps
			}
			for _, m := range moves {
				next := cell{cur.x + m.x, cur.y + m.y}
				if !seen[next] && next.x >= -2 && next.y >= -2 && next.x <= x+2 && next.y <= y+2 {
					seen[next] = true
					queue = append(queue, next)
				}
			}
		}
	}
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
