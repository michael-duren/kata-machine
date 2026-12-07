// Package graphdfs is the DFS on an adjacency list kata, recursive and iterative.
package graphdfs

// Recursive returns the DFS preorder from src, exploring neighbors in adjacency-list order.
// Template: visited slice + closure dfs(u) { visited[u] = true; record u; for v in adj[u] { if !visited[v] { dfs(v) } } }.
func Recursive(adj [][]int, src int) []int {
	visited := make([]bool, len(adj))
	var out []int
	var dfs func(int)
	dfs = func(u int) {
		visited[u] = true
		out = append(out, u)
		for _, v := range adj[u] {
			if !visited[v] {
				dfs(v)
			}
		}
	}
	dfs(src)
	return out
}

// Iterative returns the same order as Recursive with an explicit stack: mark on pop, push neighbors in reverse.
func Iterative(adj [][]int, src int) []int {
	visited := make([]bool, len(adj))
	stack := []int{src}
	var out []int
	for len(stack) > 0 {
		u := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if visited[u] {
			continue
		}
		visited[u] = true
		out = append(out, u)
		for i := len(adj[u]) - 1; i >= 0; i-- {
			if v := adj[u][i]; !visited[v] {
				stack = append(stack, v)
			}
		}
	}
	return out
}

// CountComponents returns the number of connected components of an undirected graph given as an adjacency list.
func CountComponents(adj [][]int) int {
	visited := make([]bool, len(adj))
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
	for u := range adj {
		if !visited[u] {
			count++
			dfs(u)
		}
	}
	return count
}

// AllPaths returns every path from node 0 to node n-1 in a DAG, in DFS order (backtracking on the path slice).
func AllPaths(adj [][]int) [][]int {
	var out [][]int
	path := []int{0}
	var dfs func(int)
	dfs = func(u int) {
		if u == len(adj)-1 {
			out = append(out, append([]int(nil), path...))
			return
		}
		for _, v := range adj[u] {
			path = append(path, v)
			dfs(v)
			path = path[:len(path)-1]
		}
	}
	dfs(0)
	return out
}
