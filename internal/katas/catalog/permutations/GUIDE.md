# Backtracking with a used[] array (`used-array`)

## What it is for

Generating every **ordering** (permutation) of the elements, or more generally placing items where every item must
be used exactly once and order matters. Instead of a start index, a `used` array tracks which elements are already in
the path.

## Spot it

- "All permutations", "permutations II" (input has duplicates).
- "N-Queens" (place one queen per row, tracking used columns and diagonals).
- "Generate parentheses" (track how many opens/closes are used).
- The answer cares about order, so `[1,2]` and `[2,1]` are both wanted.

## The idea

`dfs()`: if the path has all n elements, record a copy. Otherwise, try **every** element that is not used yet: mark
it used, push it, recurse, then pop and unmark. Every position considers all remaining elements, which yields all n!
orderings.

**Duplicates**: sort first. Equal values are interchangeable, so among equal values always use them in left-to-right
order. That means: skip `nums[i]` if `nums[i] == nums[i-1]` and `nums[i-1]` is **not** used. (If the earlier copy is
not used, picking this copy here would start the same branch the earlier copy already started.)

## Steps

1. `used := make([]bool, n)`, `path := []int{}`, `res := [][]int{}`.
2. `dfs()`: if `len(path) == n`, record `slices.Clone(path)` and return. For each `i`: if `used[i]` continue;
   (duplicates: if `i > 0 && nums[i] == nums[i-1] && !used[i-1]` continue); `used[i] = true`;
   `path = append(path, nums[i])`; `dfs()`; `path = path[:len(path)-1]`; `used[i] = false`.
3. Sort first for the duplicate version.

## Example

`[1,2,3]`: first position tries 1, 2, 3; for 1, the second position tries 2 then 3, giving [1 2 3] and [1 3 2]; and so
on: 6 permutations.
`[1,1,2]` with the skip: [1 1 2], [1 2 1], [2 1 1]: 3 distinct permutations instead of 6.

## Complexity

O(n × n!) time and output size. O(n) recursion depth plus the used array.

## Pitfalls

- Recording `path` instead of a copy.
- Forgetting to unmark `used[i]` when backtracking.
- Duplicate rule with `used[i-1]` instead of `!used[i-1]` also works (it just prunes differently), but mixing the two
  conditions up is a common bug: pick one and understand it.
- Forgetting to sort before the duplicate check.

## In this drill

- `Permute(nums)`: every ordering of distinct `nums`, in any order.
- `PermuteUnique(nums)`: every distinct ordering of `nums`, which may contain repeated values.
