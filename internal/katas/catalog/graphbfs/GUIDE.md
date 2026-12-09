# BFS on an adjacency list (`graph-bfs`)

## What it is for

Breadth-first search visits nodes in order of distance from a start node: first the start, then everything one edge
away, then two edges away. That makes it the tool for **shortest paths in unweighted graphs** (fewest edges/hops), for
"how far is everything from here", and for visiting a graph level by level.

## Spot it

- "Fewest steps / hops / edges / moves" where every step costs the same.
- "Distance from X to every node", "is Y reachable from X", "shortest path, return it".
- Anything level-shaped: degrees of separation, spreading one step per round.

Weighted edges with different costs need Dijkstra instead; BFS only works when all edges cost the same.

## The idea

Use a FIFO queue. Because you always pop the oldest entry, nodes come out in non-decreasing distance order. When you
first discover a node, the path you found it by is a shortest one, so you record its distance (and its parent, if you
need the path) right then and never touch it again.

Mark nodes visited **when you enqueue them**, not when you dequeue them. Otherwise a node can be pushed several times
by different neighbors before it is processed.

To rebuild a path, store `parent[v] = u` when `v` is discovered from `u`. At the end, walk from the destination back
through parents to the source and reverse.

## Steps

1. `dist := make([]int, n)` filled with -1 (also serves as visited), `dist[src] = 0`, `queue := []int{src}`.
2. While the queue is not empty: `u := queue[0]; queue = queue[1:]`.
3. For each `v` in `adj[u]`: if `dist[v] == -1`, set `dist[v] = dist[u] + 1`, `parent[v] = u`, append `v`.
4. Visiting order is the order nodes are dequeued. Distances are `dist`. For a path to `dst`: if `dist[dst] == -1`
   return nil; else follow `parent` from `dst` to `src`, then reverse.

## Example

`adj = [[1 2] [3] [3] []]`, src 0. Queue [0]: pop 0, discover 1 and 2 (dist 1). Pop 1, discover 3 (dist 2, parent 1).
Pop 2: 3 already discovered, skip. Pop 3. Order `0 1 2 3`, dist `[0 1 1 2]`, path to 3: `3 -> 1 -> 0`, reversed
`[0 1 3]`.

## Complexity

O(V + E) time, O(V) extra space for the queue, distances and parents.

## Pitfalls

- Marking visited on dequeue: duplicates in the queue and wrong distances in some variants.
- Forgetting `dist[src] = 0` / marking the source visited, so it gets re-added through a cycle.
- `queue = queue[1:]` is fine in Go for interview code (memory is reclaimed as the slice moves); do not shift with
  copies.
- The path must start at `src` and end at `dst`: reverse the parent walk.

## In this drill

- `Order(adj, src)`: nodes in the order BFS visits them from `src`, neighbors explored in adjacency-list order.
- `Distances(adj, src)`: fewest edges from `src` to every node; -1 for unreachable nodes.
- `Path(adj, src, dst)`: one shortest path as a list of nodes from `src` to `dst`, or nil if unreachable.
