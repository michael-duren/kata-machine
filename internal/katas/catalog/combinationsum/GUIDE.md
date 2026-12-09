# Target-sum backtracking with pruning (`combination-sum`)

## What it is for

Finding all combinations of numbers that add up to a target: start-index backtracking with a running "remaining"
amount, plus **pruning**, meaning you stop exploring as soon as a branch cannot work.

## Spot it

- "Combination sum": candidates can be reused.
- "Combination sum II": each candidate used once, input has duplicates, output must not.
- "Combination sum III", "factor combinations": same shape with different rules.

## The idea

`dfs(start, remain)`:
- `remain == 0`: the path sums to the target, so record a copy.
- Otherwise try each candidate `c` from `start` on. If `c > remain`, it overshoots, and since the candidates are
  **sorted**, every later candidate overshoots too: `break` (this is the pruning).
- Push `c`, recurse, pop.

The only difference between the two versions is the next start index:
- **Reusable** (CombinationSum): recurse with `i`, so the same candidate can be picked again.
- **Once each** (CombinationSumOnce): recurse with `i+1`, and skip equal siblings
  (`i > start && c[i] == c[i-1]`) so duplicate inputs do not create duplicate combinations.

Using `start` (instead of starting from 0 every time) keeps combinations in non-decreasing order, so `[2,2,3]` is
generated once and never as `[2,3,2]` or `[3,2,2]`.

## Steps

1. Sort the candidates.
2. `dfs(start, remain)`: if `remain == 0` record a copy and return; for `i := start; i < n; i++` { (Once: skip equal
   siblings); if `c[i] > remain` break; push; `dfs(i or i+1, remain - c[i])`; pop }.
3. `dfs(0, target)`.

## Example

Candidates `[2,3,6,7]`, target 7, reusable: [2,2,3] (2+2+3) and [7]. The branch [2,2,2] has remain 1, and every
candidate is > 1, so it breaks immediately.
Once each, `[10,1,2,7,6,1,5]`, target 8: sorted `[1,1,2,5,6,7,10]` gives [1,1,6], [1,2,5], [1,7], [2,6].

## Complexity

Exponential in the worst case (it enumerates the combinations); pruning cuts most branches in practice. O(target)
recursion depth for the reusable version (values are positive).

## Pitfalls

- Forgetting to sort makes the `break` wrong (a later, smaller candidate would be skipped).
- `continue` instead of `break` works but does not prune.
- Recursing with `i+1` in the reusable version (no reuse) or with `i` in the once version (reuse).
- Copy the path when recording.

## In this drill

- `CombinationSum(candidates, target)`: every multiset of distinct positive candidates, each reusable any number of
  times, that sums to `target`; any order.
- `CombinationSumOnce(candidates, target)`: like `CombinationSum`, but each candidate (values may repeat) is used at
  most once, with no duplicate combinations in the output.
