# Monotonic stack (`monotonic-stack`)

## What it is for

For every element, finding the **next (or previous) element that is greater (or smaller)** in O(n) total instead of
scanning ahead from each element in O(n²). The stack holds elements still waiting for their answer.

## Spot it

- "Next greater element", "how many days until a warmer temperature" (Daily Temperatures).
- "Stock span", "car fleet", "largest rectangle in histogram" (previous/next smaller on both sides).
- "Remove k digits", "sum of subarray minimums": anything about the nearest bigger/smaller neighbor.

## The idea

Scan left to right, keeping a stack of **indices** whose answer is not known yet. Their values are decreasing from
bottom to top (each one is not greater than the one below it, otherwise the lower one would have been answered).

When `nums[i]` arrives, it is the next greater element for every stacked index with a smaller value. Pop them all
(the top is the closest), recording `answer[popped] = nums[i]` (or `i - popped` for "how many days"). Then push `i`;
it now waits for its own answer. Anything left on the stack at the end has no greater element (-1 or 0).

Each index is pushed and popped at most once: O(n).

**Circular arrays**: the next greater element may wrap around to the start. Loop `i` from 0 to `2n-1`, using
`nums[i % n]`; only push during the first pass (`i < n`), so the second pass only answers waiting indices.

## Steps

1. `ans := make([]int, n)` filled with -1 (or 0 for days), `stack := []int{}`.
2. For each `i`: while the stack is non-empty and `nums[i] > nums[top]`: pop `j`, set `ans[j] = nums[i]` (or
   `i - j`).
3. Push `i`.
4. Return `ans`.

## Example

Temperatures `[73,74,75,71,69,72,76,73]`:
i=0: push 0. i=1 (74 > 73): pop 0, ans[0] = 1; push 1. i=2: pop 1, ans[1] = 1; push 2. i=3 (71), i=4 (69): push.
i=5 (72): pop 4 (ans 1), pop 3 (ans 2); 75 > 72, stop; push 5. i=6 (76): pop 5 (ans 1), pop 2 (ans 4); push 6.
i=7: push. Result `[1 1 4 2 1 1 0 0]`.

## Complexity

O(n) time, O(n) space (O(2n) iterations for circular).

## Pitfalls

- Storing values instead of indices: you cannot compute distances or fill the answer slot.
- Using `>=` vs `>`: "strictly greater" pops only on `>`.
- Circular version pushing during the second pass gives duplicate waiting entries.
- Forgetting the default for elements that never get an answer.

## In this drill

- `NextGreater(nums)`: for each index, the next value to its right that is strictly greater, or -1.
- `DailyTemperatures(temps)`: for each day, the number of days until a strictly warmer temperature, or 0.
- `NextGreaterCircular(nums)`: `NextGreater` where the array wraps around (search continues from the start).
