# Cycle detection with three-color DFS (`cycle-detection`)

## What it is for

Answering "does this graph loop back on itself?" and, for directed graphs, producing a **topological order** (an
ordering where every edge points forward) from the same DFS. Directed cycles mean impossible dependency chains:
courses that require each other, tasks that wait on each other, imports that import each other.

## Spot it

- Prerequisites / dependencies / "must happen before" relations and the question "is it possible?" (Course Schedule).
- "Return an order that satisfies all dependencies" (Course Schedule II, Alien Dictionary).
- "Find the edge that creates a loop" in an undirected graph (Redundant Connection, Graph Valid Tree).

## The idea

A plain visited flag is not enough for directed graphs. If DFS reaches an already-visited node, that node might just
be finished work from an earlier branch (harmless), or it might be an ancestor **on the current path** (a cycle). So
each node gets one of three states:

- `0` unvisited (white): never touched.
- `1` visiting (gray): entered, its DFS is still running, so it is on the current path.
- `2` done (black): it and everything reachable from it is fully explored, with no cycle found.

Reaching a gray node means you followed an edge back to your own ancestor: a **back edge**, which is exactly a cycle.
Reaching a black node is fine; skip it.

Bonus: the moment a node turns black, everything it points to is already black. So if you append nodes to a list
when they finish (postorder) and reverse that list, you get a topological order.

For **undirected** graphs every edge is stored both ways, so the edge back to the node you just came from would look
like a cycle. Pass the parent along and ignore that one edge; any other visited neighbor is a real cycle.

## Steps

Directed:
1. Build an adjacency list from the edges (`u -> v`).
2. `state := make([]int, n)`. For every node still `0`, run `dfs(u)` (the graph may be disconnected).
3. `dfs(u)`: set `state[u] = 1`. For each neighbor `v`: if `state[v] == 1` there is a cycle (return true); if
   `state[v] == 0` and `dfs(v)` found a cycle, return true. After the loop set `state[u] = 2`, append `u` to `order`,
   return false.
4. For a topological order, reverse `order` at the end (or fill it from the back).

Undirected: `dfs(u, parent)`: mark `u` visited; for each neighbor `v`, skip it if `v == parent`; if `v` is visited,
there is a cycle; otherwise recurse with `dfs(v, u)`.

## Example

Edges `0->1, 1->2, 2->0`. dfs(0): 0 gray, go to 1: gray, go to 2: gray, 2 points to 0 which is gray, so cycle.
Edges `0->1, 0->2, 1->2`. dfs(0): 0 gray, 1 gray, 2 gray; 2 has no edges, so it turns black and order = [2]. Back in
1: black, order = [2, 1]. Back in 0: neighbor 2 is black, so skip it; 0 turns black, order = [2, 1, 0]. Reversed:
`0 1 2`, and every edge points forward.

## Complexity

O(V + E) time: every node is entered once and every edge is looked at once. O(V + E) space for the adjacency list,
plus recursion depth up to V.

## Pitfalls

- Only marking `visited` (two colors) reports false cycles in directed graphs: a diamond `0->1, 0->2, 1->3, 2->3`
  reaches 3 twice but has no cycle.
- Forgetting to start DFS from every unvisited node misses cycles in other components.
- Undirected graph: forgetting to skip the parent makes every edge look like a cycle. (A real duplicate edge `u-v`
  twice *is* a cycle; the tests here avoid that case.)
- Postorder must be **reversed** to get a topological order.

## In this drill

- `HasCycle(n, edges)`: directed edges `[u, v]` meaning `u -> v` on nodes `0..n-1`. Report whether any cycle exists.
- `TopoOrder(n, edges)`: return a topological order using reversed DFS postorder; `ok` is false (order can be nil)
  if there is a cycle.
- `HasCycleUndirected(n, edges)`: undirected edges; report whether there is a cycle, ignoring the edge back to the
  parent.
