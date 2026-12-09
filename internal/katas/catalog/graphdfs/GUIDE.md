# DFS on an adjacency list (`graph-dfs`)

## What it is for

Depth-first search goes as deep as it can along one branch before backing up. It is the simplest way to visit
everything reachable from a node, count components, and explore **all paths** (with backtracking). It does not give
shortest paths; use BFS for those.

## Spot it

- "Visit / clone / copy every node reachable from X" (Clone Graph).
- "Count connected components / groups".
- "Return all paths from source to target" in a DAG (All Paths From Source to Target).
- Any recursion over a graph where the order of exploration does not matter, or where you need to explore and undo.

## The idea

Recursive DFS: mark the node visited, record it, then recurse into each unvisited neighbor. The call stack remembers
where to come back to.

Iterative DFS replaces the call stack with your own stack. To get **the same order** as the recursive version: push
the start; pop a node; if it is already visited skip it, otherwise mark and record it, then push its neighbors in
**reverse** order (so the first neighbor is on top and gets popped next). Here you mark on pop, not on push, because a
node can be pushed by several neighbors before its turn comes.

All paths: keep a `path` slice. On entering a node, append it; if it is the target, save a **copy** of the path;
otherwise recurse into each neighbor; on leaving, remove it (backtrack). In a DAG you do not need a visited set
because there are no cycles, and you *want* to revisit nodes through different paths.

## Steps

Recursive: `visited := make([]bool, n)`; `dfs(u)`: `visited[u] = true`, append `u` to `order`, then for each `v` in
`adj[u]`, if not visited, `dfs(v)`.

Iterative: `stack := []int{src}`; while non-empty, pop the last; if visited, continue; mark, record, then for
`i := len(adj[u])-1; i >= 0; i--` push `adj[u][i]` if not visited.

Components: loop all nodes; each unvisited one starts a DFS and adds one to the count.

All paths from 0 to n-1: `dfs(u)`: `path = append(path, u)`; if `u == n-1` append `slices.Clone(path)` to results;
else recurse on each neighbor; then `path = path[:len(path)-1]`.

## Example

`adj = [[1 2] [3] [3] []]` from 0. Recursive: 0, then 1, then 3; back to 0, then 2 (3 is visited). Order `0 1 3 2`.
Iterative: push 0; pop 0, push 2 then 1; pop 1, push 3; pop 3; pop 2. Order `0 1 3 2`, same.
All paths 0 to 3: `[0 1 3]` and `[0 2 3]`.

## Complexity

O(V + E) for a traversal. All paths can be exponential in the worst case (the number of paths itself), times path
length for the copies.

## Pitfalls

- Appending `path` itself instead of a copy: every saved result ends up aliasing the same backing array.
- Iterative version pushing neighbors in forward order gives a different (still valid) DFS order, but not the one the
  tests expect.
- Forgetting to backtrack (`path = path[:len(path)-1]`) after exploring.
- Deep recursion on huge graphs can be a concern in some languages; Go's growable stacks make it fine here.

## In this drill

- `Recursive(adj, src)`: DFS preorder from `src` (neighbors in adjacency-list order).
- `Iterative(adj, src)`: the same order as `Recursive`, using an explicit stack.
- `CountComponents(adj)`: number of connected components of an undirected graph given as an adjacency list.
- `AllPaths(adj)`: every path from node 0 to node n-1 in a DAG, in DFS order.
