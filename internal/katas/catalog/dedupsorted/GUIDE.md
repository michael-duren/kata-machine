# Read/write pointers, compacting in place (`read-write`)

## What it is for

Filtering or compacting an array **in place** with O(1) extra space: keep some elements, drop others, preserve order.
A "read" pointer scans every element; a slower "write" pointer marks where the next kept element goes.

## Spot it

- "Remove duplicates from sorted array in place, return the new length".
- "Move zeroes to the end", "remove element", "keep at most two of each".
- "Do it in place" / "O(1) extra memory" plus the order of kept items must be preserved.

## The idea

Everything before `w` is the finished, compacted prefix. `r` looks at each element once. When `nums[r]` should be
kept, copy it to `nums[w]` and advance `w`. Since `w <= r` always, you never overwrite something you have not read yet.

Dedup a sorted array: a value is new if it differs from the last value you **kept** (`nums[w-1]`). Duplicates are
adjacent because the array is sorted.

Move zeroes: keep every non-zero value (copy to `nums[w]`, `w++`). Afterwards fill positions `w..n-1` with zeros.
(Swapping `nums[w]` and `nums[r]` instead of copying does both in one pass.)

## Steps

RemoveDuplicates: if empty return 0; `w := 1`; for `r := 1; r < n; r++`: if `nums[r] != nums[w-1]`,
`nums[w] = nums[r]`, `w++`. Return `w`.

MoveZeroes: `w := 0`; for each `r`: if `nums[r] != 0`, `nums[w], nums[r] = nums[r], nums[w]`, `w++`.

## Example

`[0,0,1,1,1,2,2,3]`: w=1. r=1 (0 same as kept 0, skip). r=2 (1 new): nums[1]=1, w=2. r=5 (2 new): nums[2]=2, w=3.
r=7 (3 new): nums[3]=3, w=4. First 4 elements: `0 1 2 3`, return 4.
Move zeroes `[0,1,0,3,12]` gives `[1,3,12,0,0]`.

## Complexity

O(n) time, O(1) extra space.

## Pitfalls

- Comparing `nums[r]` with `nums[r-1]` instead of the last kept value works for plain dedup but breaks variants like
  "keep at most two" (compare with `nums[w-2]` there).
- Forgetting the empty-array case when starting `w` at 1.
- Move zeroes must keep the non-zero values in their original order.

## In this drill

- `RemoveDuplicates(nums)`: compact ascending `nums` in place so the first k elements are the unique values in order;
  return k.
- `MoveZeroes(nums)`: move every zero to the end in place, keeping the order of the non-zero values.
