# Implicit-graph BFS (`implicit-bfs`)

## What it is for

Shortest number of moves between two **states** when nobody hands you a graph. Each state (a word, a lock
combination, a board position) is a node, and the legal moves from it are its edges. You never build the graph up
front; you *generate* each state's neighbors when you pop it from the queue. BFS then gives the fewest moves, because
every move costs the same.

## Spot it

- "Minimum number of steps/moves/transformations to turn X into Y."
- Each step changes the state a little (one letter, one wheel, one swap) and every step costs 1.
- The states are values (strings, tuples), not indices into a given adjacency list.
- Some states are forbidden (a dictionary you must stay inside, deadends you must avoid).

If steps had different costs you would need Dijkstra instead; if you only needed "is it reachable", DFS would do.

## The idea

Plain BFS explores states in rings: everything 1 move away, then everything 2 moves away, and so on. The first time
you pop the target, the ring number is the answer. The only twist versus normal graph BFS is the neighbor loop:
instead of `for v in adj[u]`, you build each candidate (change one position to every possible value), and keep it only
if it is allowed and not seen yet.

## Steps

1. Put the allowed states in a set (for Word Ladder: the word list). If the target is not allowed, return the
   "impossible" value immediately.
2. `queue = [start]`, `seen = {start}`, `steps = 1` for Word Ladder (it counts words, not moves) or `0` for moves.
3. While the queue is not empty, process it **level by level**: remember `size := len(queue)` and pop exactly that
   many states. That way `steps` increases once per ring.
4. For each popped state: if it equals the target, return `steps`. Otherwise generate neighbors: for every position,
   for every possible replacement value (`'a'..'z'`, or wheel `+1` / `-1` mod 10), build the new state.
5. Keep a neighbor only if it is allowed and not in `seen`; mark it seen **when you enqueue it** (not when you pop),
   so it is never queued twice.
6. After the level, `steps++`. If the queue empties, the target is unreachable.

## Example

`begin = "hit"`, `end = "cog"`, words = `hot dot dog lot log cog`.
Level 1: `hit`. Neighbors by changing one letter that are in the list: `hot`.
Level 2: `hot` gives `dot`, `lot`. Level 3: `dot` gives `dog`; `lot` gives `log`.
Level 4: `dog` gives `cog`. Level 5 pops `cog`: the answer is 5 words (`hit hot dot dog cog`).

## Complexity

With N allowed words of length L: each popped word tries L × 26 replacements and each build/lookup costs O(L), so
O(N · L² · 26) time and O(N · L) space. The lock has only 10⁴ states, so it is O(10⁴ · 8).

## Pitfalls

- Word Ladder counts **words** in the sequence (start included), so it starts at 1; the lock counts **turns**, so it
  starts at 0. Off-by-one here is the most common bug.
- Marking states seen when popped instead of when pushed lets the same state into the queue many times (slow, and
  wrong level counts in some variants).
- Check the start itself: the lock returns -1 if `"0000"` is a deadend, and 0 if the target is `"0000"`.
- In Go, build neighbors with a `[]byte` copy of the string; strings are immutable.

## In this drill

- `LadderLength(begin, end, words)`: number of words in the shortest chain from `begin` to `end`, changing one letter
  per step, every word after `begin` must be in `words`. Return 0 if there is no chain.
- `OpenLock(deadends, target)`: a lock with 4 wheels (digits 0-9, wrapping around) starts at `"0000"`. One turn moves
  one wheel up or down by one. Return the fewest turns to reach `target` without ever landing on a deadend, or -1.
