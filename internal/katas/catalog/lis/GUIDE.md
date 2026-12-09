# Longest increasing subsequence (`lis`)

## What it is for

The length of the longest **strictly increasing subsequence** (not necessarily contiguous). There is a simple O(n²)
DP that is easy to derive, and an O(n log n) version with binary search ("patience sorting") that interviewers often
ask as the follow-up.

## Spot it

- "Longest increasing subsequence", "number of LIS".
- "Russian doll envelopes" (sort by width, then LIS on heights), "maximum chain of pairs", "largest divisible subset":
  sort, then LIS-shaped DP.

## The idea

**O(n²) DP**: `dp[i]` = the length of the longest increasing subsequence that **ends at** index i. It is 1 (just
`nums[i]`), or `dp[j] + 1` for any earlier `j` with `nums[j] < nums[i]` (extend that subsequence). The answer is the
max over all `dp[i]`, because the LIS can end anywhere.

**O(n log n)**: keep `tails`, where `tails[k]` = the smallest possible last value of an increasing subsequence of
length `k+1` seen so far. `tails` is always sorted. For each `x`:
- find the first index in `tails` with value `>= x` (lower bound);
- if there is none, `x` extends the longest subsequence: append it;
- otherwise replace that entry with `x`: a subsequence of that length can now end with a smaller value, which leaves
  more room to extend later.
The answer is `len(tails)`. (`tails` is not itself a valid subsequence, only its length is meaningful.)

Using lower bound (`>= x`) makes the subsequence strictly increasing: an equal value replaces instead of extending.

## Steps

Quadratic: `dp` all 1; for `i`, for `j < i`: if `nums[j] < nums[i]`, `dp[i] = max(dp[i], dp[j]+1)`; return the max.

Fast: `tails := []int{}`; for each `x`: `i := sort.SearchInts(tails, x)` (lower bound) or your own binary search; if
`i == len(tails)` append, else `tails[i] = x`. Return `len(tails)`.

## Example

`[10,9,2,5,3,7,101,18]`: tails goes [10], [9], [2], [2 5], [2 3], [2 3 7], [2 3 7 101], [2 3 7 18]. Length 4 (for
example 2, 3, 7, 18).
`[7,7,7]`: tails stays [7]. Answer 1 (strictly increasing).

## Complexity

O(n²) time / O(n) space for the DP; O(n log n) time / O(n) space for tails.

## Pitfalls

- Returning `dp[n-1]` instead of the max.
- Upper bound instead of lower bound counts non-decreasing subsequences.
- Empty input: both should return 0.

## In this drill

- `LengthOfLIS(nums)`: the length of the longest strictly increasing subsequence in O(n log n).
- `LengthOfLISQuadratic(nums)`: the same answer with the O(n²) DP.
