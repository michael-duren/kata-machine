# Count, then bucket by frequency (`bucket-sort`)

## What it is for

Finding the most (or least) frequent items in O(n) instead of sorting by count in O(n log n). Count occurrences with a
map, then drop each value into a bucket indexed by its count. Since a count can never exceed n, there are only n+1
buckets, and walking them from the top gives the most frequent values first.

## Spot it

- "Top k frequent elements / words", "sort characters by frequency".
- The answer depends on how often things appear, and the follow-up says "better than O(n log n)".
- Counts are bounded by the input size.

A size-k heap also solves top-k in O(n log k); bucket sort is the O(n) answer interviewers like for this problem.

## The idea

Step 1 is the usual frequency map: `count[v]++`. Step 2 inverts it: `buckets[c]` is the list of values that appear
exactly `c` times. Make `buckets` length `len(nums)+1`, because a value can appear up to `len(nums)` times. Step 3
walks `c` from high to low, collecting values until you have k.

## Steps

1. `count := map[int]int{}`; for each `v` in nums, `count[v]++`.
2. `buckets := make([][]int, len(nums)+1)`; for each `v, c` in count, `buckets[c] = append(buckets[c], v)`.
3. `out := []int{}`; for `c := len(nums); c >= 1 && len(out) < k; c--`: append all of `buckets[c]`.
4. Return `out[:k]` (the last bucket may push you past k).

## Example

nums `[1,1,1,2,2,3]`, k = 2. Counts {1:3, 2:2, 3:1}. Buckets: `[3]` at 1, `[2]` at 2, `[1]` at 3.
Walk from 6 down: buckets 6, 5, 4 are empty; bucket 3 gives [1]; bucket 2 gives [1 2]. Answer `[1 2]`.

## Complexity

O(n) time and O(n) space.

## Pitfalls

- Making the buckets slice length `len(nums)` instead of `len(nums)+1`: a value appearing in every position indexes out
  of range.
- Map iteration order is random in Go, so values within one bucket come out in random order; the tests use distinct
  frequencies so the result is deterministic.
- Forgetting to trim to k.

## In this drill

- `TopKFrequent(nums, k)`: the k most frequent values, most frequent first (frequencies in the tests are distinct).
