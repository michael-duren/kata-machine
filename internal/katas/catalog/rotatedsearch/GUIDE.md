# Search in a rotated sorted array (`rotated`)

## What it is for

Binary search on an array that was sorted and then rotated (`[4,5,6,7,0,1,2]`): finding a target or the minimum in
O(log n) even though the array as a whole is not sorted.

## Spot it

- "Search in rotated sorted array", "find minimum in rotated sorted array".
- Sorted data that "wraps around" at an unknown pivot, with distinct values.

## The idea

Cut the array at `mid`. At least one side, `[lo, mid]` or `[mid, hi]`, is perfectly sorted, because the single "drop"
can only be on one side. You can tell which by comparing the ends: if `nums[lo] <= nums[mid]`, the left half is
sorted; otherwise the right half is.

**Search**: check whether the target lies within the sorted half's range. If so, search there; otherwise it must be in
the other half.
- Left sorted: target in `[nums[lo], nums[mid])` means go left (`hi = mid - 1`), else go right.
- Right sorted: target in `(nums[mid], nums[hi]]` means go right (`lo = mid + 1`), else go left.

**Minimum**: compare `nums[mid]` with `nums[hi]`. If `nums[mid] > nums[hi]`, the drop is to the right of mid, so the
minimum is in `(mid, hi]`: `lo = mid + 1`. Otherwise mid..hi is sorted and the minimum is at mid or to its left:
`hi = mid`. Loop while `lo < hi`; the answer is `nums[lo]`.

## Steps

Search: closed range `lo, hi := 0, n-1`; while `lo <= hi`: `mid`; if `nums[mid] == target` return `mid`; decide which
half is sorted; move `lo`/`hi` as above. Return -1.

FindMin: `lo, hi := 0, n-1`; while `lo < hi`: `mid`; if `nums[mid] > nums[hi]` `lo = mid + 1` else `hi = mid`.
Return `nums[lo]`.

## Example

`[4,5,6,7,0,1,2]`, target 0: lo=0, hi=6, mid=3 (7). Left `[4..7]` is sorted; 0 is not in [4,7), so go right: lo=4.
mid=5 (1). `nums[4]=0 <= 1`, so left [0..1] is sorted; 0 is in [0,1), go left: hi=4. mid=4: found.
FindMin: mid=3 (7 > 2) lo=4; mid=5 (1 <= 2) hi=5; mid=4 (0 <= 1) hi=4. Answer 0.

## Complexity

O(log n) time, O(1) space.

## Pitfalls

- `nums[lo] <= nums[mid]` needs `<=` (when lo == mid, the "left half" is one element and counts as sorted).
- Range checks: strict on the mid side, inclusive on the end side.
- FindMin comparing with `nums[lo]` instead of `nums[hi]` fails on arrays that are not rotated at all.
- Duplicates break the "which half is sorted" test (a harder variant; values here are distinct).

## In this drill

- `Search(nums, target)`: index of `target` in a rotated ascending array of distinct values, or -1.
- `FindMin(nums)`: the minimum value of a rotated ascending array of distinct values (non-empty).
