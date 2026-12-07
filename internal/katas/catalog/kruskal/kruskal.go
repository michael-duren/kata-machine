// Package kruskal is the minimum spanning tree via sorted edges plus union-find kata.
package kruskal

import "slices"

// MSTWeight returns the total weight of a minimum spanning tree of an undirected graph, or -1 if disconnected.
// Edges are [u, v, w]. Template: sort edges by weight; take an edge when Union(u, v) succeeds; stop at n-1 edges.
func MSTWeight(n int, edges [][3]int) int {
	sorted := slices.Clone(edges)
	slices.SortFunc(sorted, func(a, b [3]int) int { return a[2] - b[2] })
	parent := make([]int, n)
	for i := range parent {
		parent[i] = i
	}
	var find func(int) int
	find = func(x int) int {
		if parent[x] != x {
			parent[x] = find(parent[x])
		}
		return parent[x]
	}
	total, used := 0, 0
	for _, e := range sorted {
		a, b := find(e[0]), find(e[1])
		if a == b {
			continue
		}
		parent[a] = b
		total += e[2]
		used++
		if used == n-1 {
			break
		}
	}
	if used != n-1 && n > 0 {
		return -1
	}
	return total
}
