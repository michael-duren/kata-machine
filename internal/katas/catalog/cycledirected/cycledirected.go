// Package cycledirected is the three-color DFS kata (cycle detection and DFS topological order).
package cycledirected

// HasCycle reports whether the directed graph on nodes 0..n-1 with edges [u, v] (u -> v) contains a cycle.
// Template: state 0 = unvisited, 1 = on the current path, 2 = done; reaching a state-1 node means a back edge.
func HasCycle(n int, edges [][2]int) bool {
	_, ok := TopoOrder(n, edges)
	return !ok
}

// TopoOrder returns a topological order using DFS postorder reversed; ok is false if there is a cycle.
func TopoOrder(n int, edges [][2]int) ([]int, bool) {
	adj := make([][]int, n)
	for _, e := range edges {
		adj[e[0]] = append(adj[e[0]], e[1])
	}
	state := make([]int, n)
	post := make([]int, 0, n)
	var dfs func(int) bool
	dfs = func(u int) bool {
		state[u] = 1
		for _, v := range adj[u] {
			if state[v] == 1 || (state[v] == 0 && !dfs(v)) {
				return false
			}
		}
		state[u] = 2
		post = append(post, u)
		return true
	}
	for u := range n {
		if state[u] == 0 && !dfs(u) {
			return nil, false
		}
	}
	for i, j := 0, len(post)-1; i < j; i, j = i+1, j-1 {
		post[i], post[j] = post[j], post[i]
	}
	return post, true
}

// HasCycleUndirected reports whether an undirected graph has a cycle: DFS that ignores the edge back to its parent.
func HasCycleUndirected(n int, edges [][2]int) bool {
	adj := make([][]int, n)
	for _, e := range edges {
		adj[e[0]] = append(adj[e[0]], e[1])
		adj[e[1]] = append(adj[e[1]], e[0])
	}
	visited := make([]bool, n)
	var dfs func(u, parent int) bool
	dfs = func(u, parent int) bool {
		visited[u] = true
		skipped := false
		for _, v := range adj[u] {
			if v == parent && !skipped {
				skipped = true
				continue
			}
			if visited[v] || dfs(v, u) {
				return true
			}
		}
		return false
	}
	for u := range n {
		if !visited[u] && dfs(u, -1) {
			return true
		}
	}
	return false
}
