# Edge list to adjacency list (`adjacency-list`)

## What it is for

Almost every graph problem hands you edges as pairs (`[[0,1],[1,2]]`) or as a relation in disguise (prerequisites,
flights, friendships). Before you can BFS, DFS or count anything, you turn that list into an **adjacency list**:
`adj[u]` = the nodes you can reach from `u` in one step. This template is that first five lines, plus the two simplest
things you then do with it: count connected components and check whether the graph is a tree.

## Spot it

- Input is `n` plus a list of pairs, and the question is about connectivity, reachability or structure.
- "Number of connected components in an undirected graph", "graph valid tree", "number of provinces".
- Any graph problem where you are about to write `for each neighbor of u` and do not have neighbors yet.

## The idea

An adjacency list is a slice of slices indexed by node: `adj := make([][]int, n)`. Each edge `[u, v]` appends `v` to
`adj[u]`. For an **undirected** edge you also append `u` to `adj[v]`, because you can walk it both ways. Building it
is O(E) and lets every later traversal visit each edge once.

Connected components: start a DFS (or BFS) from every node that is not visited yet. Each start discovers one whole
component, so the number of starts is the number of components.

A graph on n nodes is a **tree** exactly when it is connected and has no cycle. A neat shortcut: it is a tree iff it
has exactly `n-1` edges **and** is connected (n-1 edges and connected leaves no room for a cycle).

## Steps

1. `adj := make([][]int, n)`.
2. For each edge `e`: `adj[e[0]] = append(adj[e[0]], e[1])`; if undirected also `adj[e[1]] = append(adj[e[1]], e[0])`.
3. Components: `visited := make([]bool, n)`, a recursive `dfs(u)` that marks `u` and recurses into unvisited
   neighbors; loop `u` over `0..n-1`, and for each unvisited `u` do `count++` then `dfs(u)`.
4. Valid tree: `len(edges) == n-1 && components == 1`.

## Example

n = 5, edges `[0,1] [1,2] [3,4]`, undirected: `adj = [[1] [0 2] [1] [4] [3]]`.
Loop: 0 is unvisited, count 1, DFS marks 0,1,2. 1 and 2 are visited, skip them. 3 is unvisited, count 2, DFS marks
3,4. Answer 2 components. Valid tree? 3 edges ≠ 4, so no.

## Complexity

O(V + E) time and space for building and for each traversal.

## Pitfalls

- Forgetting the reverse edge for undirected graphs: DFS from 1 would never reach 0.
- Using `make([][]int, 0)` and indexing: you need length `n` so `adj[u]` exists for every node, even isolated ones.
- Isolated nodes still count as components.
- Valid tree with duplicate edges (`[0,1]` twice): edge count is n-1 but there is a cycle and a node left out; the
  "n-1 edges and connected" check still correctly rejects it because something ends up disconnected.

## In this drill

- `Build(n, edges, directed)`: return the adjacency list for nodes `0..n-1`; add both directions when `directed` is
  false. Neighbors appear in edge order.
- `CountComponents(n, edges)`: number of connected components of the undirected graph.
- `ValidTree(n, edges)`: whether the undirected graph is a tree (connected, no cycles).
