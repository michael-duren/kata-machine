# Monotonic deque for window maximum (`monotonic-deque`)

## What it is for

The maximum (or minimum) of every window of size k in O(n). A fixed window with a running sum does not work for max,
because when the max leaves, you would not know the next largest. A **monotonic deque** keeps exactly the candidates
that could still become a window maximum, in decreasing order.

## Spot it

- "Sliding window maximum / minimum".
- "Shortest subarray with sum at least K" (with prefix sums), "constrained subsequence sum", "jump game VI": a DP or
  window that needs "max of the last k values" quickly.

## The idea

Store **indices** in a deque, with their values strictly decreasing from front to back. The front is always the
current window's maximum.

When a new value `x` arrives at index `i`:
1. Pop from the **back** while the back's value is `<= x`. Those elements are older and not bigger than `x`, so they
   can never be a maximum again while `x` is in the window.
2. Push `i` on the back.
3. Pop from the **front** if that index has left the window (`front <= i-k`).
4. Once `i >= k-1`, the window is full: `nums[front]` is its maximum.

Every index is pushed once and popped at most once, so the total is O(n).

## Steps

1. `dq := []int{}`, `out := []int{}`.
2. For each `i, x`:
   - `for len(dq) > 0 && nums[dq[len(dq)-1]] <= x { dq = dq[:len(dq)-1] }`
   - `dq = append(dq, i)`
   - `if dq[0] <= i-k { dq = dq[1:] }`
   - `if i >= k-1 { out = append(out, nums[dq[0]]) }`
3. Return `out`.

## Example

nums `[1,3,-1,-3,5,3,6,7]`, k = 3.
i=0 (1): dq [0]. i=1 (3): pop 0, dq [1]. i=2 (-1): dq [1,2], output 3.
i=3 (-3): dq [1,2,3], output 3. i=4 (5): pop all, dq [4], output 5.
i=5 (3): dq [4,5], output 5. i=6 (6): pop both, dq [6], output 6. i=7 (7): dq [7], output 7.
Result `[3 3 5 5 6 7]`.

## Complexity

O(n) time, O(k) space for the deque.

## Pitfalls

- Storing values instead of indices: you cannot tell when the front leaves the window.
- Using `<` instead of `<=` when popping the back is still correct but keeps unnecessary duplicates.
- Expiring the front with the wrong boundary: index `j` is outside the window ending at `i` when `j <= i-k`.
- Emitting output before the first window is full.

## In this drill

- `MaxSlidingWindow(nums, k)`: the maximum of every window of size k, left to right (assume `1 <= k <= len(nums)`).
