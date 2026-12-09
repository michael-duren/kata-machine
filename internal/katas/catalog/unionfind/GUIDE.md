# Union-find / disjoint set union (`union-find`)

## What it is for

Keeping track of which items are in the same group while you keep merging groups, and answering "are these two
connected?" in almost O(1). It is the go-to tool when edges arrive one at a time and you care about connectivity, not
paths.

## Spot it

- "Number of connected components" / "number of provinces" / "are all nodes connected?".
- "Which edge, when added, creates a cycle?" (Redundant Connection): an edge whose ends are already connected.
- Kruskal's minimum spanning tree (take the cheapest edge that joins two different groups).
- Grouping by equivalence: accounts sharing an email, similar strings, equations `a == b`.

## The idea

Every group is a tree, stored in one array: `parent[i]` points toward the group's root, and a root points to itself.
The root is the group's ID (its **representative**).

- **Find(x)**: follow parents until you reach the root.
- **Union(a, b)**: find both roots; if they differ, point one root at the other. Now both groups share a root.

Two tricks keep the trees almost flat, which makes both operations effectively constant time:

- **Path compression**: during Find, point every node you pass directly at the root
  (`parent[x] = Find(parent[x])`). The next Find on any of them is one hop.
- **Union by size**: hang the smaller tree under the larger one (track `size[root]`), so trees stay shallow.

Keep a `count` of groups: it starts at n and drops by one every time a Union actually merges two groups.

## Steps

1. `New(n)`: `parent[i] = i`, `size[i] = 1`, `count = n`.
2. `Find(x)`: if `parent[x] != x`, set `parent[x] = Find(parent[x])`. Return `parent[x]`.
3. `Union(a, b)`: `ra, rb := Find(a), Find(b)`. If equal, return false (already connected; in Redundant Connection
   this is the answer edge). Otherwise make sure `ra` is the larger root (swap if `size[ra] < size[rb]`), then set
   `parent[rb] = ra`, `size[ra] += size[rb]`, `count--`, and return true.
4. `Connected(a, b)`: `Find(a) == Find(b)`.
5. Group size of x: `size[Find(x)]` (sizes are only correct at roots).

## Example

n = 5. Union(0,1): roots 0 and 1, 1 goes under 0, count 4. Union(2,3): count 3. Union(1,3): roots are 0 (size 2) and
2 (size 2), so 2 goes under 0, count 2. Connected(1,3)? Both find root 0, so yes. Union(0,2) returns false: same
root, so this edge would close a cycle. SizeOf(3) = size[0] = 4.

## Complexity

With both tricks, each operation is O(α(n)) amortized, where α is the inverse Ackermann function (at most about 4 for
any realistic n). O(n) space.

## Pitfalls

- Comparing `parent[a] == parent[b]` instead of `Find(a) == Find(b)`: parents are not roots until compressed.
- Updating `size` on the child root instead of the new root, or reading `size[x]` for a non-root.
- Decrementing `count` even when the two were already in the same set.
- Recursion is fine for Find with path compression; trees stay shallow.

## In this drill

- `UnionFind`: the struct; you design its fields (parent slice, size slice, count).
- `New(n)`: n singleton sets over `0..n-1`.
- `Find(x)`: the representative of x's set, compressing the path as you go.
- `Union(a, b)`: merge the two sets (smaller under larger); return whether they were separate before.
- `Connected(a, b)`: whether a and b are in the same set.
- `Count()`: how many disjoint sets there are now.
- `SizeOf(x)`: how many elements are in x's set.
