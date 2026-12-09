# Floor, ceil and closest value (`nearest`)

## What it is for

Finding the value **nearest** to a query in a sorted array when the exact value might be missing: the largest value
not above it (floor), the smallest value not below it (ceil), or whichever is closest. It is lower/upper bound plus a
small adjustment.

## Spot it

- "Time Based Key-Value Store": the latest timestamp `<= t` (a floor).
- "Find K closest elements", "closest value in a sorted array", "nearest smaller/bigger".
- Any lookup "at or before" / "at or after" a point in sorted data (versions, prices, timestamps).

## The idea

- **Ceil** = the smallest value `>= x` = lower bound (first index with `nums[i] >= x`). If that index is `len(nums)`,
  every value is smaller: no ceil, return -1.
- **Floor** = the largest value `<= x` = the element just before the first value `> x`. So it is upper bound minus
  one. If that is -1, every value is bigger: no floor.
- **Closest**: compute both. If only one exists, it wins. Otherwise compare `x - nums[floor]` with
  `nums[ceil] - x` and prefer the smaller value on a tie.

Note that when `x` is present, floor and ceil can point at different copies (floor at the last copy, ceil at the
first). Both are at distance 0, so Closest returns the floor index on that tie.

## Steps

Floor: half-open search for the first index with `nums[mid] > x` (`hi = mid` when true, else `lo = mid + 1`), then
return `lo - 1`.

Ceil: half-open search for the first index with `nums[mid] >= x`; if `lo == len(nums)` return -1, else `lo`.

Closest: `f, c := Floor(nums, x), Ceil(nums, x)`; if `f < 0` return `c`; if `c < 0` return `f`; return `f` if
`x-nums[f] <= nums[c]-x`, else `c`.

## Example

nums `[1, 3, 3, 7, 10]`.
x = 5: floor index 2 (value 3), ceil index 3 (value 7); distances 2 and 2, a tie, so Closest picks index 2.
x = 0: floor -1, ceil 0. x = 11: floor 4, ceil -1.
x = 3: floor 2 (last 3), ceil 1 (first 3).

## Complexity

O(log n) time, O(1) space.

## Pitfalls

- Floor via lower bound minus one is wrong when `x` is present (it would point before the first copy, at a smaller
  value).
- Forgetting the "none exists" cases (-1).
- Closest tie-break: prefer the smaller value.

## In this drill

- `Floor(nums, x)`: index of the largest value `<= x`, or -1 if every value is bigger.
- `Ceil(nums, x)`: index of the smallest value `>= x`, or -1 if every value is smaller.
- `Closest(nums, x)`: index of the value nearest to `x` in a non-empty array, preferring the smaller value on ties.
