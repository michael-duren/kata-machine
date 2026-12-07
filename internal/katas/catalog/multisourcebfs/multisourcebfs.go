// Package multisourcebfs is the multi-source BFS kata.
package multisourcebfs

// OrangesRotting returns the minutes until no fresh orange (1) remains as rot (2) spreads 4-directionally, or -1.
// Template: seed the queue with every source at once, count fresh cells, BFS level by level counting minutes.
func OrangesRotting(grid [][]int) int {
	var queue [][2]int
	fresh := 0
	for r := range grid {
		for c, v := range grid[r] {
			switch v {
			case 1:
				fresh++
			case 2:
				queue = append(queue, [2]int{r, c})
			}
		}
	}
	dirs := [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	minutes := 0
	for len(queue) > 0 && fresh > 0 {
		minutes++
		for range len(queue) {
			cur := queue[0]
			queue = queue[1:]
			for _, d := range dirs {
				r, c := cur[0]+d[0], cur[1]+d[1]
				if r >= 0 && r < len(grid) && c >= 0 && c < len(grid[r]) && grid[r][c] == 1 {
					grid[r][c] = 2
					fresh--
					queue = append(queue, [2]int{r, c})
				}
			}
		}
	}
	if fresh > 0 {
		return -1
	}
	return minutes
}

// NearestZero returns, for every cell of a 0/1 matrix, the distance to the nearest 0 (BFS from all zeros).
func NearestZero(mat [][]int) [][]int {
	dist := make([][]int, len(mat))
	var queue [][2]int
	for r := range mat {
		dist[r] = make([]int, len(mat[r]))
		for c, v := range mat[r] {
			if v == 0 {
				queue = append(queue, [2]int{r, c})
			} else {
				dist[r][c] = -1
			}
		}
	}
	dirs := [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, d := range dirs {
			r, c := cur[0]+d[0], cur[1]+d[1]
			if r >= 0 && r < len(dist) && c >= 0 && c < len(dist[r]) && dist[r][c] < 0 {
				dist[r][c] = dist[cur[0]][cur[1]] + 1
				queue = append(queue, [2]int{r, c})
			}
		}
	}
	return dist
}
