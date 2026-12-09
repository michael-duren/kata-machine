# Kahn's topological sort (`topo-sort`)

## What it is for

Ordering tasks so every task comes after everything it depends on, and detecting when that is impossible (a cycle
of dependencies). Kahn's algorithm does it with a queue instead of recursion: repeatedly take something with no
remaining prerequisites.

## Spot it

- Prerequisites, build order, course schedule, "X must happen before Y".
- "Can you finish all courses?" (only possible if there is no cycle).
- "Return any valid order" (Course Schedule II) or "derive the order of letters" (Alien Dictionary).

## The idea

A node's **indegree** is how many edges point into it: how many prerequisites it still waits on. Nodes with indegree 0
can be done right now. Do one, then "delete" its outgoing edges by decrementing the indegree of each node it points
to; any node that drops to 0 becomes ready. Keep going until nothing is ready.

If you output all n nodes, that output is a topological order. If you get stuck early, the leftover nodes all still
have incoming edges from each other: they form (or depend on) a cycle, so no order exists.

The direction of the edge matters. In `TopoSort`, edge `[u, v]` means u comes before v, so `u -> v`. In Course
Schedule, `[a, b]` means "to take a you must first take b", so the edge is `b -> a`. Get this backwards and you
produce the reverse order (for CanFinish the yes/no answer happens to be the same either way, but for an order it is
not).

## Steps

1. Build `adj` and `indeg`: for each edge `u -> v`, `adj[u] = append(adj[u], v)` and `indeg[v]++`.
2. Queue every node with `indeg == 0`, in increasing node order.
3. While the queue is non-empty: pop `u`, append it to `order`; for each `v` in `adj[u]`, `indeg[v]--`, and if it hits
   0, push `v`.
4. If `len(order) == n`, return the order and true; otherwise false (cycle).

## Example

n = 4, edges `0->1, 0->2, 1->3, 2->3`. Indegrees `[0 1 1 2]`. Queue [0]. Pop 0: indeg of 1 and 2 drop to 0, push both.
Pop 1: indeg[3] = 1. Pop 2: indeg[3] = 0, push 3. Pop 3. Order `0 1 2 3`, length 4, valid.
Edges `0->1, 1->0`: no node has indegree 0, order is empty, so there is a cycle.

## Complexity

O(V + E) time and space.

## Pitfalls

- Reversing the edge direction for Course Schedule prerequisites.
- Forgetting to seed the queue with **all** indegree-0 nodes (including isolated ones).
- Checking for a cycle with anything other than `len(order) == n`.
- When several nodes are ready at once, any of them is valid; the tests expect queue (FIFO) order seeded in
  increasing node order.

## In this drill

- `TopoSort(n, edges)`: order nodes `0..n-1` so that for every edge `[u, v]`, u comes before v; `ok` is false if
  there is a cycle.
- `CanFinish(n, prereqs)`: whether all n courses can be taken, where `[a, b]` means course b must come before course a.
