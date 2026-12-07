// Package bellmanford is the edge relaxation shortest path kata (negative weights allowed).
package bellmanford

// Inf marks a node unreachable from the source.
const Inf = 1<<63 - 1

// ShortestPaths returns distances from src over directed edges [u, v, w] (w may be negative); Inf when unreachable.
// ok is false if a negative cycle is reachable from src. Template: relax every edge n-1 times, then once more to detect.
func ShortestPaths(n int, edges [][3]int, src int) ([]int, bool) {
	dist := make([]int, n)
	for i := range dist {
		dist[i] = Inf
	}
	dist[src] = 0
	for range n - 1 {
		changed := false
		for _, e := range edges {
			if dist[e[0]] != Inf && dist[e[0]]+e[2] < dist[e[1]] {
				dist[e[1]] = dist[e[0]] + e[2]
				changed = true
			}
		}
		if !changed {
			break
		}
	}
	for _, e := range edges {
		if dist[e[0]] != Inf && dist[e[0]]+e[2] < dist[e[1]] {
			return nil, false
		}
	}
	return dist, true
}

// CheapestFlight returns the cheapest price from src to dst using at most k stops, or -1 (k+1 rounds of relaxation).
func CheapestFlight(n int, flights [][3]int, src, dst, k int) int {
	dist := make([]int, n)
	for i := range dist {
		dist[i] = Inf
	}
	dist[src] = 0
	for range k + 1 {
		next := append([]int(nil), dist...)
		for _, f := range flights {
			if dist[f[0]] != Inf && dist[f[0]]+f[2] < next[f[1]] {
				next[f[1]] = dist[f[0]] + f[2]
			}
		}
		dist = next
	}
	if dist[dst] == Inf {
		return -1
	}
	return dist[dst]
}
