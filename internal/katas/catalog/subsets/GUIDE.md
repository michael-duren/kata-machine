# Backtracking with a start index (`start-index`)

## What it is for

Generating every **subset / combination** (order does not matter) by building one candidate at a time, recursing, and
undoing the choice. The `start` index makes each element only consider elements after it, so `[1,2]` and `[2,1]` are
not both generated.

## Spot it

- "Return all subsets / the power set", "all combinations of k numbers".
- "Subsets II" / "combination sum II": the input has duplicates and the output must not.
- "Palindrome partitioning", "letter combinations of a phone number": choose a piece, recurse on the rest.
- Output size is exponential (2ⁿ subsets), which is the giveaway that you must enumerate.

## The idea

Keep one shared `path` slice. `dfs(start)` means: "the current path is fixed; extend it using elements from index
`start` onward". At every call the path is a valid subset, so record a **copy** of it. Then, for each `i` from `start`
to `n-1`: push `nums[i]`, recurse with `dfs(i+1)` (later elements only), pop `nums[i]` (undo). The tree of calls
produces each subset exactly once.

**Duplicates**: sort first so equal values are adjacent. At the same depth of the loop, two equal values would start
identical branches. So skip `nums[i]` when `i > start && nums[i] == nums[i-1]`. The condition `i > start` still allows
the duplicate to be used *deeper* in the same branch (`[2,2]` is fine), only not as a second sibling at this level.

## Steps

1. `var res [][]int; var path []int`.
2. `dfs(start)`: `res = append(res, slices.Clone(path))`; for `i := start; i < n; i++` { skip duplicates if needed;
   `path = append(path, nums[i])`; `dfs(i+1)`; `path = path[:len(path)-1]` }.
3. `dfs(0)`; return `res`.
4. With duplicates: `slices.Sort(nums)` before starting, and the skip check in the loop.

## Example

nums `[1,2,3]`: dfs(0) records []. Push 1, dfs(1) records [1]; push 2 records [1 2]; push 3 records [1 2 3]; pop;
pop; push 3 records [1 3]. Back at the top: push 2 records [2], then [2 3]; push 3 records [3]. That is 8 subsets.
`[1,2,2]` with the skip: [] [1] [1 2] [1 2 2] [2] [2 2]: 6 distinct subsets ([1 2] and [2] are not repeated).

## Complexity

O(n × 2ⁿ) time and output size (2ⁿ subsets, each copied in O(n)). O(n) recursion depth.

## Pitfalls

- Appending `path` instead of a copy: all results alias one backing array and end up wrong.
- Forgetting to pop after the recursive call.
- Duplicate skip with `i > 0` instead of `i > start` removes valid subsets like `[2,2]`.
- Forgetting to sort before skipping duplicates.

## In this drill

- `Subsets(nums)`: every subset of distinct `nums`, in any order.
- `SubsetsWithDup(nums)`: every distinct subset of `nums`, which may contain repeated values.
