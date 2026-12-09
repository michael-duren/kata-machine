# Lower and upper bound (`bounds`)

## What it is for

Finding **boundaries** in a sorted array: the first position where values reach the target, the first position past
it, and from those the first/last occurrence or the insertion point. This half-open style of binary search never
returns early, which makes it the safest template to memorize: it always converges to one index.

## Spot it

- "First and last position of target in a sorted array".
- "Search insert position" (where would target go?).
- "How many elements are < x / <= x" (that count is the bound index).
- Duplicates in a sorted array.

## The idea

Think of the array as a row of answers to a yes/no question, all "no" then all "yes":
- Lower bound asks `nums[i] >= target`. The answer is the first "yes".
- Upper bound asks `nums[i] > target`. Again the first "yes".

Search the half-open range `[lo, hi)` with `hi = len(nums)` (meaning "no index answers yes" is a valid result):
- If `mid` answers yes, the first yes is at `mid` or to its left: `hi = mid`.
- Otherwise it is strictly to the right: `lo = mid + 1`.
Stop when `lo == hi`; that index is the first yes (or `len(nums)` if there is none).

Then: target occurs at indices `[LowerBound, UpperBound)`. If `LowerBound == len(nums)` or
`nums[LowerBound] != target`, it is not present.

## Steps

1. `lo, hi := 0, len(nums)`.
2. While `lo < hi`: `mid := lo + (hi-lo)/2`; if `nums[mid] >= target` (or `> target` for upper) `hi = mid`, else
   `lo = mid + 1`.
3. Return `lo`.

SearchRange: `first := LowerBound(...)`; if `first == len(nums) || nums[first] != target` return `-1, -1`; else return
`first, UpperBound(...)-1`.

## Example

nums `[5,7,7,8,8,10]`, target 8: LowerBound = 3 (first 8), UpperBound = 5 (first value > 8, which is 10).
SearchRange = (3, 4). Target 6: LowerBound = 1 (would insert before the first 7), and `nums[1] != 6`, so (-1, -1).
Target 11: LowerBound = 6 = len(nums).

## Complexity

O(log n) time, O(1) space.

## Pitfalls

- Starting with `hi = len(nums)-1` means you can never answer "past the end".
- `hi = mid - 1` in this template skips the answer.
- Indexing `nums[first]` without checking `first < len(nums)` first.
- Mixing up `>=` (lower) and `>` (upper).

## In this drill

- `LowerBound(nums, target)`: first index `i` with `nums[i] >= target`, or `len(nums)`.
- `UpperBound(nums, target)`: first index `i` with `nums[i] > target`, or `len(nums)`.
- `SearchRange(nums, target)`: first and last index of `target`, or `-1, -1`.
