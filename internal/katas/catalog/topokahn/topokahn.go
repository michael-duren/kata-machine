// Package topokahn is the topological sort with in-degrees (Kahn's algorithm) kata.
package topokahn

// TopoSort orders nodes 0..n-1 so that for every edge [u, v], u comes before v; ok is false if there is a cycle.
// Template: build adj + indegree; queue all indegree-0 nodes; pop, append, decrement neighbors, enqueue new zeros.
func TopoSort(n int, edges [][2]int) ([]int, bool) {
	adj := make([][]int, n)
	indeg := make([]int, n)
	for _, e := range edges {
		adj[e[0]] = append(adj[e[0]], e[1])
		indeg[e[1]]++
	}
	var queue []int
	for v := range n {
		if indeg[v] == 0 {
			queue = append(queue, v)
		}
	}
	order := make([]int, 0, n)
	for len(queue) > 0 {
		u := queue[0]
		queue = queue[1:]
		order = append(order, u)
		for _, v := range adj[u] {
			indeg[v]--
			if indeg[v] == 0 {
				queue = append(queue, v)
			}
		}
	}
	if len(order) != n {
		return nil, false
	}
	return order, true
}

// CanFinish reports whether all n courses can be taken when prereq [a, b] means b must come before a.
func CanFinish(n int, prereqs [][2]int) bool {
	edges := make([][2]int, len(prereqs))
	for i, p := range prereqs {
		edges[i] = [2]int{p[1], p[0]}
	}
	_, ok := TopoSort(n, edges)
	return ok
}
