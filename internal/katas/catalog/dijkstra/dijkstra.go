// Package dijkstra is the single-source shortest path with a min-heap kata.
package dijkstra

import "container/heap"

// ShortestPaths returns the least total weight from src to each node, or -1 if unreachable.
// Edges are directed [u, v, w] with w >= 0. Template: heap of (dist, node); skip stale entries where d > dist[u].
func ShortestPaths(n int, edges [][3]int, src int) []int {
	adj := make([][][2]int, n)
	for _, e := range edges {
		adj[e[0]] = append(adj[e[0]], [2]int{e[1], e[2]})
	}
	dist := make([]int, n)
	for i := range dist {
		dist[i] = -1
	}
	dist[src] = 0
	h := &items{{0, src}}
	for h.Len() > 0 {
		cur := heap.Pop(h).(item)
		if cur.dist > dist[cur.node] {
			continue
		}
		for _, e := range adj[cur.node] {
			nd := cur.dist + e[1]
			if dist[e[0]] < 0 || nd < dist[e[0]] {
				dist[e[0]] = nd
				heap.Push(h, item{nd, e[0]})
			}
		}
	}
	return dist
}

// NetworkDelay returns the time for a signal from src (1-indexed nodes 1..n) to reach every node, or -1.
func NetworkDelay(times [][3]int, n, src int) int {
	edges := make([][3]int, len(times))
	for i, t := range times {
		edges[i] = [3]int{t[0] - 1, t[1] - 1, t[2]}
	}
	worst := 0
	for _, d := range ShortestPaths(n, edges, src-1) {
		if d < 0 {
			return -1
		}
		worst = max(worst, d)
	}
	return worst
}

// item is a heap entry. Provided: kept in your stub so you only write the algorithm.
type item struct{ dist, node int }

// items is a container/heap min-heap of items by dist. Provided: kept in your stub, use heap.Push / heap.Pop.
type items []item

func (h items) Len() int           { return len(h) }
func (h items) Less(i, j int) bool { return h[i].dist < h[j].dist }
func (h items) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *items) Push(x any)        { *h = append(*h, x.(item)) }
func (h *items) Pop() any {
	old := *h
	x := old[len(old)-1]
	*h = old[:len(old)-1]
	return x
}
