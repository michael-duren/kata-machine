# Bellman-Ford and k-round relaxation (`bellman-ford`)

## What it is for

Shortest paths when edges can be **negative** (refunds, gains), detecting negative cycles, and, most usefully in
interviews, shortest paths that may use **at most k edges** (Cheapest Flights Within K Stops). Dijkstra cannot limit
the number of edges, and it breaks on negative weights.

## Spot it

- Weighted directed graph with possibly negative weights.
- "Cheapest price with at most k stops" / "within k steps": a limit on edge count.
- "Is there a cycle that keeps lowering the cost?" (negative cycle).

## The idea

**Relaxing** an edge `u -> v` with weight `w` means: if `dist[u] + w < dist[v]`, take it. One pass over all edges
guarantees that every shortest path using at most 1 edge is found; after i passes, every shortest path with at most i
edges is found. A shortest path without cycles has at most n-1 edges, so n-1 passes are enough. If a **n-th** pass
still improves something, some path keeps getting cheaper forever: a negative cycle reachable from the source.

For "at most k stops" you want paths with at most `k+1` edges, so run exactly `k+1` passes. There is one subtlety: in
a normal pass, an edge relaxed early in the pass can feed another edge later in the **same** pass, letting a path grow
by several edges in one round. To limit edges per round, read from the previous round's `dist` and write into a copy
(`next`), then swap.

## Steps

ShortestPaths:
1. `dist` all `Inf`, `dist[src] = 0`.
2. Repeat n-1 times: for each edge `[u, v, w]`, if `dist[u] != Inf && dist[u]+w < dist[v]`, update it. (Optional: stop
   early when a pass changes nothing.)
3. One more pass: if any edge can still be relaxed, return false (negative cycle).
4. Return `dist, true`.

CheapestFlight:
1. `dist` all `Inf`, `dist[src] = 0`.
2. Repeat `k+1` times: `next := copy of dist`; for each flight `[u, v, p]`, if `dist[u] != Inf && dist[u]+p < next[v]`,
   set `next[v]`; then `dist = next`.
3. Return `dist[dst]`, or -1 if it is still `Inf`.

## Example

Flights `0->1 (100)`, `1->2 (100)`, `0->2 (500)`, k = 1 (2 edges allowed). Round 1 from `[0 Inf Inf]`: next =
`[0 100 500]`. Round 2 from `[0 100 500]`: 1->2 gives 200, so `[0 100 200]`. Answer 200. With k = 0 (1 round) the
answer is 500: the copy stops 0->1->2 from completing in one round.

## Complexity

O(V × E) for full Bellman-Ford; O(k × E) for the k-round version. O(V) space.

## Pitfalls

- Adding to `Inf` without the `!= Inf` check overflows to a negative number and "improves" everything.
- k stops means k+1 edges: run k+1 rounds.
- Relaxing in place in the k-round version lets paths use too many edges in one round.
- `Inf` here is `1<<63 - 1` (the provided constant); unreachable nodes keep that value in `ShortestPaths`.

## In this drill

- `Inf`: provided constant for unreachable nodes.
- `ShortestPaths(n, edges, src)`: distances over directed edges `[u, v, w]` (w may be negative), `Inf` for unreachable
  nodes; `ok` is false if a negative cycle is reachable from `src`.
- `CheapestFlight(n, flights, src, dst, k)`: cheapest price from `src` to `dst` using at most `k` stops (k+1 flights),
  or -1.
