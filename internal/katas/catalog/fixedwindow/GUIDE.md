# Fixed-size sliding window (`fixed-window`)

## What it is for

Computing something about **every window of exactly k consecutive elements** in O(n) instead of O(n·k). When the
window slides one step, one element enters on the right and one leaves on the left; update the running state with
just those two changes.

## Spot it

- "Maximum/average sum of any k consecutive elements".
- "Find all anagrams of p in s" / "does s contain a permutation of p" (Permutation in String): the window length is
  fixed at `len(p)`.
- Any "every subarray of length k" question.

## The idea

Build the first window `[0, k)` directly. Then for `i` from k to n-1: add `nums[i]` (entering) and remove
`nums[i-k]` (leaving). The window is now `[i-k+1, i]`; record the answer for it.

For anagrams, the state is a letter count. Two strings are anagrams iff their counts are equal. Go arrays compare
with `==`, so keep `need [26]int` for p and `have [26]int` for the window, and compare `need == have` after each
slide. That is 26 comparisons per step, which counts as O(1).

## Steps

MaxSum: `sum` of the first k; `best := sum`; for `i := k; i < n; i++`: `sum += nums[i] - nums[i-k]`;
`best = max(best, sum)`.

FindAnagrams: if `len(p) > len(s)` return an empty slice. Count p into `need` and the first `len(p)` bytes of s into
`have`; if equal, add index 0. For `i := len(p); i < len(s); i++`: `have[s[i]-'a']++`, `have[s[i-len(p)]-'a']--`; if
`need == have`, add start index `i-len(p)+1`.

## Example

`MaxSum([2,1,5,1,3,2], 3)`: first window 8; slide: 8-2+1 = 7, 7-1+3 = 9, 9-5+2 = 6. Best 9.
`FindAnagrams("cbaebabacd", "abc")`: windows starting at 0 ("cba") and 6 ("bac") match.

## Complexity

O(n) time, O(1) extra space (O(26) for the counts).

## Pitfalls

- Initializing `best` to 0 breaks with all-negative numbers; start from the first window's sum.
- Off-by-one on the start index: the window ending at `i` starts at `i-k+1`.
- FindAnagrams must return an empty (non-nil is fine either way here) slice when there is no match, and must handle
  `len(p) > len(s)`.

## In this drill

- `MaxSum(nums, k)`: the largest sum of k consecutive elements (assume `1 <= k <= len(nums)`).
- `FindAnagrams(s, p)`: every start index in `s` where some permutation of `p` begins (lowercase letters).
