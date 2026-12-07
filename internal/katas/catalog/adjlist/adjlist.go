// Package adjlist is the "edge list to adjacency list, then traverse" graph template.
package adjlist

// Build returns adjacency lists for nodes 0..n-1; undirected edges are added in both directions.
// Template: adj := make([][]int, n); for each [u, v] append v to adj[u] (and u to adj[v] when undirected).
func Build(n int, edges [][2]int, directed bool) [][]int {
	adj := make([][]int, n)
	for _, e := range edges {
		adj[e[0]] = append(adj[e[0]], e[1])
		if !directed {
			adj[e[1]] = append(adj[e[1]], e[0])
		}
	}
	return adj
}

// CountComponents returns how many connected components an undirected graph on 0..n-1 has (DFS from each unvisited).
func CountComponents(n int, edges [][2]int) int {
	adj := Build(n, edges, false)
	visited := make([]bool, n)
	var dfs func(int)
	dfs = func(u int) {
		visited[u] = true
		for _, v := range adj[u] {
			if !visited[v] {
				dfs(v)
			}
		}
	}
	count := 0
	for u := range n {
		if !visited[u] {
			count++
			dfs(u)
		}
	}
	return count
}

// ValidTree reports whether the undirected graph on 0..n-1 is a tree: exactly n-1 edges and one component.
func ValidTree(n int, edges [][2]int) bool {
	return len(edges) == n-1 && CountComponents(n, edges) == 1
}
