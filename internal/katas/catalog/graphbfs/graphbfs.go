// Package graphbfs is the BFS on an adjacency list kata.
package graphbfs

// Order returns nodes in BFS visiting order from src, exploring neighbors in adjacency-list order.
// Template: visited[src] = true; queue := []int{src}; pop front, append unvisited neighbors marking them when queued.
func Order(adj [][]int, src int) []int {
	visited := make([]bool, len(adj))
	visited[src] = true
	queue := []int{src}
	var out []int
	for len(queue) > 0 {
		u := queue[0]
		queue = queue[1:]
		out = append(out, u)
		for _, v := range adj[u] {
			if !visited[v] {
				visited[v] = true
				queue = append(queue, v)
			}
		}
	}
	return out
}

// Distances returns the fewest edges from src to every node, or -1 when unreachable (unweighted shortest path).
func Distances(adj [][]int, src int) []int {
	dist := make([]int, len(adj))
	for i := range dist {
		dist[i] = -1
	}
	dist[src] = 0
	queue := []int{src}
	for len(queue) > 0 {
		u := queue[0]
		queue = queue[1:]
		for _, v := range adj[u] {
			if dist[v] < 0 {
				dist[v] = dist[u] + 1
				queue = append(queue, v)
			}
		}
	}
	return dist
}

// Path returns one shortest path from src to dst as a node list (via a parent array), or nil if unreachable.
func Path(adj [][]int, src, dst int) []int {
	parent := make([]int, len(adj))
	for i := range parent {
		parent[i] = -1
	}
	parent[src] = src
	queue := []int{src}
	for len(queue) > 0 && parent[dst] < 0 {
		u := queue[0]
		queue = queue[1:]
		for _, v := range adj[u] {
			if parent[v] < 0 {
				parent[v] = u
				queue = append(queue, v)
			}
		}
	}
	if parent[dst] < 0 {
		return nil
	}
	var path []int
	for v := dst; ; v = parent[v] {
		path = append(path, v)
		if v == src {
			break
		}
	}
	for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
		path[i], path[j] = path[j], path[i]
	}
	return path
}
