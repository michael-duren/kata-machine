// Package floydwarshall is the all-pairs shortest path DP kata.
package floydwarshall

// Inf marks an unreachable pair.
const Inf = 1<<63 - 1

// AllPairs returns dist[i][j], the least weight path from i to j over directed edges [u, v, w], Inf if none.
// No negative cycles. Template: dist[i][i] = 0; for k { for i { for j { relax through k } } } with k outermost.
func AllPairs(n int, edges [][3]int) [][]int {
	dist := make([][]int, n)
	for i := range dist {
		dist[i] = make([]int, n)
		for j := range dist[i] {
			if i != j {
				dist[i][j] = Inf
			}
		}
	}
	for _, e := range edges {
		dist[e[0]][e[1]] = min(dist[e[0]][e[1]], e[2])
	}
	for k := range n {
		for i := range n {
			if dist[i][k] == Inf {
				continue
			}
			for j := range n {
				if dist[k][j] != Inf && dist[i][k]+dist[k][j] < dist[i][j] {
					dist[i][j] = dist[i][k] + dist[k][j]
				}
			}
		}
	}
	return dist
}
