# Kadane's maximum subarray (`kadane`)

## What it is for

The largest sum (or product) of a **contiguous** subarray in one pass and O(1) space. At each position you decide:
extend the best subarray ending at the previous position, or start fresh here.

## Spot it

- "Maximum subarray", "maximum product subarray".
- "Best time to buy and sell stock" (the max of `price[j] - price[i]` is a max subarray over daily differences, or a
  running minimum).
- "Maximum sum circular subarray" (Kadane for the max and for the min).

## The idea

Let `cur` = the best sum of a subarray **ending at** the current index. For the next value `x`, the best subarray
ending at `x` either extends the previous one (`cur + x`) or starts at `x` alone (`x`), whichever is larger:
`cur = max(x, cur + x)`. In other words, drop the previous prefix once it becomes negative, because it can only hurt.
The answer is the best `cur` ever seen.

Products are trickier: a negative number turns the smallest (most negative) product into the largest. So track both
the max and the min product ending here. For each `x`, the new max and min are the max and min of
`{x, maxPrev*x, minPrev*x}`. Compute both from the **old** values before overwriting. Zeros reset both naturally,
because `x = 0` itself is a candidate.

## Steps

MaxSubarray: `cur, best := nums[0], nums[0]`; for each later `x`: `cur = max(x, cur+x)`; `best = max(best, cur)`.

MaxProduct: `hi, lo, best := nums[0], nums[0], nums[0]`; for each later `x`: `a, b := hi*x, lo*x`;
`hi = max(x, a, b)`; `lo = min(x, a, b)`; `best = max(best, hi)`.

## Example

`[-2,1,-3,4,-1,2,1,-5,4]`: cur goes -2, 1, -2, 4, 3, 5, 6, 1, 5. Best 6 (`[4,-1,2,1]`).
Product `[2,3,-2,4]`: hi goes 2, 6, -2, 4; best 6. `[-2,3,-4]`: lo becomes -6 at 3, then -6 × -4 = 24 is the new hi.
Answer 24.

## Complexity

O(n) time, O(1) space.

## Pitfalls

- Initializing `best` to 0: all-negative arrays must return the largest (least negative) element.
- Products: updating `hi` and then using the new `hi` to compute `lo`.
- Subarrays must be non-empty here.

## In this drill

- `MaxSubarray(nums)`: the largest sum of a non-empty contiguous subarray (`len(nums) > 0`).
- `MaxProduct(nums)`: the largest product of a non-empty contiguous subarray.
