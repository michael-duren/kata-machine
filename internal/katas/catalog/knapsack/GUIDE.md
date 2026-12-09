# 0/1 knapsack (`knapsack-01`)

## What it is for

Choosing a subset of items, **each usable at most once**, to hit or stay under a budget while maximizing (or just
achieving) something. "0/1" means each item is either taken (1) or not (0). It is the core of every "pick some of
these numbers so they sum to X" problem.

## Spot it

- "Can you split the array into two subsets with equal sum?" (Partition Equal Subset Sum: is there a subset summing to
  total/2?)
- "Assign + or - to each number to reach target" (Target Sum: becomes a subset-sum count).
- "Smash stones / minimize the difference between two groups" (Last Stone Weight II).
- Items with a weight/cost and a value, a capacity limit, and each item used once.

If items can be reused an unlimited number of times, that is the *unbounded* knapsack (`knapsack-unbounded`, Coin
Change) and the loop direction flips.

## The idea

Let `dp[c]` = the best value achievable with total weight at most `c`, using the items considered **so far**.
Process items one at a time. For item `(w, v)`, every capacity `c >= w` has two choices: skip the item (`dp[c]`
unchanged) or take it (`dp[c-w] + v`: the best for the remaining capacity, plus this item). Keep the max.

The whole trick is the loop direction. Iterate `c` from **high to low**. Then when you compute `dp[c]`, the value
`dp[c-w]` has not been updated for this item yet, so it still means "without this item". That guarantees each item is
used at most once. If you went low to high, `dp[c-w]` might already include this item, and you would take it again
(which is exactly the unbounded version).

This 1D array is a compressed version of the 2D table `dp[i][c]` (first i items, capacity c), where row i only
depends on row i-1.

For the yes/no version (subset sum), `dp[c]` is a bool: "some subset sums to exactly c". Start with `dp[0] = true`,
and update `dp[c] = dp[c] || dp[c-x]`.

## Steps

1. `dp := make([]int, capacity+1)` (all zero: with no items, best value is 0 at every capacity).
2. For each item i with weight `w` and value `v`:
   - for `c := capacity; c >= w; c--`: `dp[c] = max(dp[c], dp[c-w] + v)`.
3. Answer: `dp[capacity]`.

Partition: sum all numbers; if the total is odd return false. `target = total/2`, `dp[0] = true`; for each number
`x`, for `c` from target down to `x`: `dp[c] = dp[c] || dp[c-x]`. Answer `dp[target]`.

## Example

Weights `[1, 3, 4]`, values `[15, 20, 30]`, capacity 4.
Start `dp = [0 0 0 0 0]`.
Item (1,15): c=4..1 gives `dp = [0 15 15 15 15]`.
Item (3,20): c=4: max(15, dp[1]+20=35) = 35; c=3: max(15, dp[0]+20=20) = 20, so `dp = [0 15 15 20 35]`.
Item (4,30): c=4: max(35, dp[0]+30=30) = 35. Answer 35 (items 1 and 3).
Partition `[1, 5, 11, 5]`: total 22, target 11; subsets reach sums {0,1,5,6,10,11,...}, so `dp[11]` is true.

## Complexity

O(n · capacity) time, O(capacity) space with the 1D array (vs O(n · capacity) space for the 2D table, which is the
"not optimal: O(n·s) vs O(s)" note on Partition).

## Pitfalls

- Looping capacity upward turns it into unbounded knapsack and silently overcounts items.
- Forgetting `dp[0] = true` in the boolean version (the empty subset sums to 0).
- Partition: forgetting the odd-total early return.
- The capacity loop must stop at `c >= w` so `dp[c-w]` never goes negative.

## In this drill

- `Knapsack(weights, values, capacity)`: the most total value from items (item i has `weights[i]` and `values[i]`),
  each used at most once, with total weight at most `capacity`.
- `CanPartition(nums)`: whether the positive numbers can be split into two groups with equal sums.
