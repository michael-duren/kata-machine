# Minimum spanning tree with Kruskal (`mst`)

## What it is for

Connecting all nodes as cheaply as possible. A **spanning tree** uses n-1 edges to connect all n nodes with no cycle;
the **minimum** spanning tree (MST) is the one with the smallest total weight. Classic framing: lay cable / build roads
/ connect points so everything is reachable at minimum total cost.

## Spot it

- "Minimum cost to connect all points / cities / houses" (Min Cost to Connect All Points).
- Undirected weighted graph, and you need total connection cost, not a path between two specific nodes.
- Points on a plane with a distance formula: every pair is an edge (a complete graph).

## The idea

Greedy works here: sort all edges from cheapest to most expensive and take each edge **if it connects two nodes that
are not already connected**. If its ends are already connected, adding it would form a cycle, so skip it. Union-find
answers "already connected?" and merges groups in almost O(1).

Stop once you have taken n-1 edges (the tree is complete). If you run out of edges first, the graph is disconnected
and no spanning tree exists.

Why greedy is safe: the cheapest edge crossing between any two groups is always part of some MST (the "cut
property"), and the edge Kruskal takes is exactly that.

## Steps

1. Sort `edges` by weight (`slices.SortFunc(edges, func(a, b [3]int) int { return a[2] - b[2] })`).
2. Make a union-find over n nodes (write a tiny one inline: `parent`, `find` with path compression, `union`).
3. `total, used := 0, 0`. For each edge `[u, v, w]`: if `union(u, v)` succeeds (different roots), `total += w`,
   `used++`; if `used == n-1`, stop.
4. Return `total` if `used == n-1`, else -1. (A single node needs 0 edges: total 0.)

## Example

n = 4, edges `(0,1,1) (1,2,2) (0,2,3) (2,3,4) (1,3,5)`. Sorted already. Take (0,1,1): total 1. Take (1,2,2): total 3.
(0,2,3): 0 and 2 already connected, skip. Take (2,3,4): total 7, used 3 = n-1, done. MST weight 7.

## Complexity

O(E log E) for sorting, plus near-constant union-find work per edge. For n points (complete graph, E = n²/2) that is
O(n² log n).

## Pitfalls

- Taking an edge without checking connectivity (creates cycles, total too large).
- Forgetting the disconnected case (fewer than n-1 edges taken).
- Sorting a copy and iterating the original, or sorting by the wrong index.
- Union-find without path compression can be slow on long chains.

## In this drill

- `MSTWeight(n, edges)`: total weight of a minimum spanning tree of the undirected graph on `0..n-1` with edges
  `[u, v, w]`, or -1 if the graph is disconnected.
