# Prefix sums + hash map, prefix/suffix products (`prefix-sum`)

## What it is for

Answering questions about **contiguous subarrays** without trying every (start, end) pair. A running total turns
"sum of nums[i..j]" into a subtraction of two prefix values, and a hash map of earlier prefix values lets you count
matching subarrays in one pass. The same "accumulate from the left, then from the right" idea also gives products of
everything except one element.

## Spot it

- "Count / find subarrays whose sum equals k" (values may be negative, so a sliding window does not work).
- "Subarray sum divisible by k", "contiguous array with equal 0s and 1s", "binary subarrays with sum".
- "Range sum queries" answered many times.
- "Product of array except self", without division.

## The idea

Let `prefix` be the sum of everything so far. The sum of the subarray ending at the current index and starting right
after some earlier point equals `prefix - earlierPrefix`. We want that to equal `k`, so we need
`earlierPrefix = prefix - k`. Keep a map `seen[value] = how many earlier prefixes had that value`. At each index, add
`seen[prefix-k]` to the answer, **then** record the current prefix. Seed `seen[0] = 1`: the empty prefix before the
array, which makes subarrays starting at index 0 count.

Product except self: `out[i]` = (product of everything left of i) × (product of everything right of i). Pass 1 left
to right writes the left products into `out` (`out[i] = running`, then `running *= nums[i]`). Pass 2 right to left
multiplies in the right products with a second running value. No division, so zeros are fine.

## Steps

CountK:
1. `seen := map[int]int{0: 1}`, `prefix, count := 0, 0`.
2. For each `x`: `prefix += x`; `count += seen[prefix-k]`; `seen[prefix]++`.
3. Return `count`.

ProductExceptSelf:
1. `out := make([]int, n)`, `left := 1`; for i ascending: `out[i] = left`, `left *= nums[i]`.
2. `right := 1`; for i descending: `out[i] *= right`, `right *= nums[i]`.

## Example

nums `[1, 2, 3]`, k = 3. Prefixes: 1, 3, 6.
i=0: prefix 1, need -2: 0 found; seen {0:1, 1:1}.
i=1: prefix 3, need 0: 1 found (subarray [1,2]); seen gets 3.
i=2: prefix 6, need 3: 1 found (subarray [3]). Answer 2.
Products of `[1,2,3,4]`: left pass `[1 1 2 6]`, right pass multiplies by `24 12 4 1` giving `[24 12 8 6]`.

## Complexity

O(n) time. CountK uses O(n) space for the map; ProductExceptSelf uses O(1) extra beyond the output.

## Pitfalls

- Recording the current prefix **before** looking up `prefix-k` counts the empty subarray when k = 0.
- Forgetting `seen[0] = 1` misses subarrays that start at index 0.
- Trying a sliding window: it only works when all values are positive.
- Product: computing the total product and dividing breaks on zeros (and is disallowed).

## In this drill

- `CountK(nums, k)`: how many contiguous subarrays sum to exactly `k`; values may be negative.
- `ProductExceptSelf(nums)`: `out[i]` = the product of every element except `nums[i]`, without division.
