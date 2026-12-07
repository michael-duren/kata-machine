// Package prim is the minimum spanning tree via a growing frontier heap kata.
package prim

import "container/heap"

// MSTWeight returns the total weight of a minimum spanning tree of an undirected graph, or -1 if disconnected.
// Edges are [u, v, w]. Template: start at 0; heap of (w, node); pop, skip if in tree, add it and push its edges.
func MSTWeight(n int, edges [][3]int) int {
	if n == 0 {
		return 0
	}
	adj := make([][][2]int, n)
	for _, e := range edges {
		adj[e[0]] = append(adj[e[0]], [2]int{e[1], e[2]})
		adj[e[1]] = append(adj[e[1]], [2]int{e[0], e[2]})
	}
	inTree := make([]bool, n)
	h := &frontier{{0, 0}}
	total, added := 0, 0
	for h.Len() > 0 && added < n {
		cur := heap.Pop(h).(edge)
		if inTree[cur.node] {
			continue
		}
		inTree[cur.node] = true
		total += cur.w
		added++
		for _, e := range adj[cur.node] {
			if !inTree[e[0]] {
				heap.Push(h, edge{e[1], e[0]})
			}
		}
	}
	if added != n {
		return -1
	}
	return total
}

type edge struct{ w, node int }

type frontier []edge

func (f frontier) Len() int           { return len(f) }
func (f frontier) Less(i, j int) bool { return f[i].w < f[j].w }
func (f frontier) Swap(i, j int)      { f[i], f[j] = f[j], f[i] }
func (f *frontier) Push(x any)        { *f = append(*f, x.(edge)) }
func (f *frontier) Pop() any {
	old := *f
	x := old[len(old)-1]
	*f = old[:len(old)-1]
	return x
}
