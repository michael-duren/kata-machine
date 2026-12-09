# Variable-size sliding window (`variable-window`)

## What it is for

Finding the **longest** or **shortest** contiguous subarray/substring that satisfies a condition, in O(n). Instead of
checking every (start, end) pair, you keep a window `[l, r]` that grows on the right and shrinks on the left, and each
index enters and leaves the window at most once.

## Spot it

- "Longest substring without repeating characters", "longest with at most k distinct", "longest after k replacements".
- "Minimum window substring", "shortest subarray with sum >= target".
- Contiguous range, and the validity condition is **monotone**: shrinking a valid window keeps it valid (for longest),
  or growing a valid window keeps it valid (for shortest). Typically counts or sums of non-negative numbers.

If values can be negative and you need an exact sum, the window breaks; use prefix sums (`prefix-sum`) instead.

## The idea

Maintain some state for the current window (a count array, a sum, a set). Move `r` forward one step at a time, adding
`s[r]` to the state. Then fix the window by moving `l`:

- **Longest** form: while the window is **invalid**, remove `s[l]` and `l++`. Now the window is valid; record
  `r-l+1` as a candidate maximum.
- **Shortest** form: while the window is **valid**, record `r-l+1` as a candidate minimum, then remove `s[l]` and
  `l++` to try a shorter one.

Both pointers only move forward, so total work is O(n).

Character replacement: a window can become all one letter with k replacements iff
`windowLength - countOfMostCommonLetter <= k`. Track the max count seen (it never needs to decrease: a smaller max
could never produce a longer valid window than you already recorded).

## Steps

LongestUnique: `count [256]int`, `l := 0`; for each `r`: `count[s[r]]++`; while `count[s[r]] > 1`: `count[s[l]]--`,
`l++`; `best = max(best, r-l+1)`.

MinSubarrayLen: `sum, l := 0, 0`; for each `r`: `sum += nums[r]`; while `sum >= target`: record `r-l+1` if smaller,
`sum -= nums[l]`, `l++`. Return 0 if nothing was recorded.

CharacterReplacement: `count [26]int`, `top`; for each `r`: count it, `top = max(top, count[s[r]-'A'])`; while
`r-l+1-top > k`: `count[s[l]-'A']--`, `l++`; record `r-l+1`.

## Example

`"abcabcbb"`: r=0..2 builds "abc" (3). r=3 adds 'a' twice-counted, so shrink l past the first 'a': "bca" (3). And so
on; best stays 3.
`MinSubarrayLen(7, [2,3,1,2,4,3])`: the window [4,3] reaches 7 with length 2.

## Complexity

O(n) time; O(1) space for fixed alphabets (O(k) for maps).

## Pitfalls

- Using `if` instead of `while` when shrinking: one step may not be enough.
- Recording the answer at the wrong point: after shrinking for longest, before shrinking for shortest.
- MinSubarrayLen must return 0 (not some sentinel) when no window works.
- Character replacement counts uppercase letters only: index with `s[i]-'A'`.

## In this drill

- `LongestUnique(s)`: length of the longest substring (bytes) with no repeated byte.
- `MinSubarrayLen(target, nums)`: length of the shortest subarray of positive numbers with sum >= target, or 0.
- `CharacterReplacement(s, k)`: length of the longest substring of uppercase letters that can become a single
  repeated letter by changing at most k characters.
