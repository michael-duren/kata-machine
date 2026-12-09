# Exact binary search (`binary-search`)

## What it is for

Finding a value in a **sorted** array in O(log n), when the value may or may not be there (return -1 if missing).
Each comparison with the middle element throws away half of the remaining range.

## Spot it

- Sorted input and "find the index of target, or -1".
- A 2D matrix where each row is sorted and each row starts after the previous row ends: it is one sorted list in
  disguise (Search a 2D Matrix).
- Constraints like n up to 10⁹ or "must be O(log n)".

If you need the first/last position, the insertion point, or the nearest value, use the bound-style templates
(`bounds`, `nearest`); they never return -1 mid-search.

## The idea

Keep a closed range `[lo, hi]` of indices that could still hold the target. Look at `mid`:
- `nums[mid] == target`: found it.
- `nums[mid] < target`: target can only be to the right, so `lo = mid + 1`.
- `nums[mid] > target`: target can only be to the left, so `hi = mid - 1`.
When `lo > hi`, the range is empty and the target is not there.

Compute `mid := lo + (hi-lo)/2` (the habit avoids integer overflow in languages with fixed-width ints).

**Flattened matrix**: a rows × cols grid read row by row is a sorted list of length `rows*cols`. Index `i` in that
list is cell `grid[i/cols][i%cols]`. Run the same search over `0..rows*cols-1`.

## Steps

1. `lo, hi := 0, len(nums)-1`.
2. While `lo <= hi`: `mid := lo + (hi-lo)/2`; compare; return `mid`, or move `lo`/`hi` past `mid`.
3. Return -1.

Matrix: guard against an empty grid; `lo, hi := 0, rows*cols-1`; `v := grid[mid/cols][mid%cols]`; same loop; return
true/false.

## Example

nums `[-1,0,3,5,9,12]`, target 9: lo=0,hi=5,mid=2 (3 < 9) lo=3; mid=4 (9) found at 4.
target 2: mid=2 (3 > 2) hi=1; mid=0 (-1 < 2) lo=1; mid=1 (0 < 2) lo=2 > hi, return -1.

## Complexity

O(log n) time, O(1) space. Matrix: O(log(rows × cols)).

## Pitfalls

- `lo < hi` with `hi = mid - 1` skips checking the last element; this closed-range version uses `lo <= hi`.
- `hi = mid` (instead of `mid - 1`) with `lo <= hi` can loop forever.
- Matrix: dividing by rows instead of cols; empty grid or empty row.

## In this drill

- `Search(nums, target)`: index of `target` in ascending `nums`, or -1.
- `SearchMatrix(grid, target)`: whether `target` is in a matrix whose rows, read in order, form one ascending list.
