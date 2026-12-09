# Two pointers from both ends (`opposite-ends`)

## What it is for

Searching pairs in a **sorted** array (or comparing a sequence with its mirror) in O(n) instead of checking all O(n²)
pairs. One pointer starts at the left end, one at the right, and every step moves one of them inward based on a
comparison, throwing away a whole row of pairs that cannot be the answer.

## Spot it

- Sorted array plus "find a pair that sums to target" (Two Sum II), or "triplets" (3Sum: fix one, two-pointer the
  rest).
- "Is this a palindrome", "reverse in place".
- "Container with most water", "trapping rain water": the answer depends on the two ends of a range.

## The idea

Pair sum in a sorted array: look at `nums[l] + nums[r]`.
- Too small? The only way to grow it is to move `l` right (moving `r` left would only shrink it). Every pair using the
  current `l` with anything left of `r` is even smaller, so `l` is useless: `l++`.
- Too big? Symmetrically, `r--`.
- Equal? Done.
Each step discards one candidate index, so it ends in at most n steps.

Palindrome: compare `s[l]` and `s[r]`, move both inward; any mismatch means no.

Container with most water: area = `(r - l) * min(h[l], h[r])`. The shorter side limits the area. Moving the taller
side inward can only shrink the width without raising the limit, so always move the **shorter** side.

## Steps

PairSum: `l, r := 0, len(nums)-1`; while `l < r`: compute the sum; return `l, r` if equal; `l++` if smaller; else
`r--`. Return `-1, -1`.

IsPalindrome: `for l, r := 0, len(s)-1; l < r; l, r = l+1, r-1 { if s[l] != s[r] { return false } }`; return true.

MaxArea: `l, r`, `best`; while `l < r`: `best = max(best, (r-l)*min(h[l], h[r]))`; move the shorter side inward.

## Example

nums `[1,3,4,6,9]`, target 13. l=0,r=4: 1+9=10 < 13, l=1. 3+9=12 < 13, l=2. 4+9=13: answer (2, 4).
Heights `[1,8,6,2,5,4,8,3,7]`: the best pair is index 1 (8) and index 8 (7): width 7 × height 7 = 49.

## Complexity

O(n) time, O(1) space (after sorting, if the input is not sorted yet: O(n log n)).

## Pitfalls

- Using two pointers on an **unsorted** array for pair sum (sort first, or use a hash map if you need original
  indices).
- `l <= r` instead of `l < r` lets an element pair with itself.
- Container: moving the taller side, or moving both.
- Palindrome on LeetCode usually ignores non-alphanumeric characters and case; this drill compares raw bytes.

## In this drill

- `PairSum(nums, target)`: indices `i < j` with `nums[i]+nums[j] == target` in ascending `nums`, or `-1, -1`.
- `IsPalindrome(s)`: whether the byte string reads the same forwards and backwards.
- `MaxArea(heights)`: the largest `(j-i) * min(heights[i], heights[j])` over all `i < j`.
