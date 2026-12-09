# Dijkstra's shortest paths (`dijkstra`)

## What it is for

Cheapest path from one source to every node when edges have **different non-negative costs** (times, distances,
prices, effort). BFS only works when every edge costs the same; Dijkstra is BFS with a priority queue so that the
cheapest frontier node always comes out next.

## Spot it

- Weighted graph, weights >= 0, question about minimum total cost / time / distance.
- "How long until the signal reaches every node" (Network Delay Time: the max over all shortest distances).
- Grids where moving costs vary by cell or by the step (Swim in Rising Water, Path With Minimum Effort: the "cost" of a
  path is a max instead of a sum, but the same heap pattern works).

Negative edge weights break Dijkstra; use Bellman-Ford.

## The idea

Keep `dist[v]` = best known cost to reach `v`, all infinity except `dist[src] = 0`. A min-heap holds `(cost, node)`
candidates. Repeatedly pop the cheapest. The first time a node is popped, its cost is final: every other route would
have to go through something at least as expensive, and edges cannot be negative.

When you pop `u`, **relax** each edge `u -> v` with weight `w`: if `dist[u] + w < dist[v]`, update `dist[v]` and push
`(dist[v], v)`. You never decrease keys in the heap; you push a new entry instead, so the heap can hold stale entries
for the same node. When you pop an entry whose cost is greater than `dist[node]`, it is stale: skip it.

Go has no built-in priority queue, only `container/heap`, which needs a type with five methods. That type is
**provided in your stub** (`items` of `item{dist, node}`): use `heap.Push(h, item{...})` and `heap.Pop(h).(item)`.

## Steps

1. Build `adj[u] = append(adj[u], [2]int{v, w})` from the edges.
2. `dist` all `-1` (or a large value), `dist[src] = 0`, `h := &items{{0, src}}`.
3. While `h.Len() > 0`: `cur := heap.Pop(h).(item)`; if `cur.dist > dist[cur.node]` continue (stale).
4. For each `(v, w)` in `adj[cur.node]`: `nd := cur.dist + w`; if `dist[v] == -1 || nd < dist[v]`, set `dist[v] = nd`
   and `heap.Push(h, item{nd, v})`.
5. Network delay: run it from `src` on 1-indexed nodes (shift to 0-indexed or size arrays n+1); the answer is the
   largest distance, or -1 if any node is unreachable.

## Example

Edges `0->1 (4)`, `0->2 (1)`, `2->1 (2)`, `1->3 (1)`. Heap [(0,0)]. Pop 0: dist[1]=4, dist[2]=1. Pop (1,2):
dist[1] = min(4, 1+2) = 3, push (3,1). Pop (3,1): dist[3] = 4. Pop (4,1): stale (4 > 3), skip. Pop (4,3).
Distances `[0 3 1 4]`.

## Complexity

O((V + E) log V) time with a binary heap (each edge can push once), O(V + E) space.

## Pitfalls

- Not skipping stale heap entries: still correct but can be much slower; with "visited on push" it becomes wrong.
- Marking a node final when it is pushed instead of when it is popped.
- Calling `h.Pop()` directly instead of `heap.Pop(h)`: the method only removes the last element; `heap.Pop` restores
  the heap order first.
- Network Delay Time uses 1-indexed nodes.

## In this drill

- `ShortestPaths(n, edges, src)`: least total weight from `src` to each node over directed edges `[u, v, w]` with
  `w >= 0`; -1 for unreachable nodes.
- `NetworkDelay(times, n, src)`: nodes are `1..n`, `times` are directed `[u, v, w]` edges. Return the time for a
  signal from `src` to reach every node (the largest shortest distance), or -1 if some node never gets it.
