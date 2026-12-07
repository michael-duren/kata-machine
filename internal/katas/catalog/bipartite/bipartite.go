// Package bipartite is the two-coloring BFS kata.
package bipartite

// IsBipartite reports whether the undirected graph's nodes split into two sets with every edge crossing between them.
// Template: color := make([]int, n) (0 = uncolored); BFS each uncolored component, neighbors get the opposite color.
func IsBipartite(adj [][]int) bool {
	color := make([]int, len(adj))
	for s := range adj {
		if color[s] != 0 {
			continue
		}
		color[s] = 1
		queue := []int{s}
		for len(queue) > 0 {
			u := queue[0]
			queue = queue[1:]
			for _, v := range adj[u] {
				if color[v] == color[u] {
					return false
				}
				if color[v] == 0 {
					color[v] = -color[u]
					queue = append(queue, v)
				}
			}
		}
	}
	return true
}
