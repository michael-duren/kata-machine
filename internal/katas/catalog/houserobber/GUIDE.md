# 1D DP with rolling variables (`dp-1d`)

## What it is for

Problems where the best answer for the first i items depends only on the answers for the last one or two positions.
You define `dp[i]`, write the recurrence, and then notice you only ever read `dp[i-1]` and `dp[i-2]`, so two variables
replace the whole array.

## Spot it

- "House robber" (no two adjacent), "climbing stairs" (1 or 2 steps), "min cost climbing stairs", "decode ways".
- A line of items, a choice at each item, and the choice only interacts with nearby items.
- "Count the ways" or "max/min total" with a small fixed lookback.

## The idea

House Robber: let `dp[i]` = the most money from houses `0..i`. For house i you either:
- skip it: `dp[i-1]`, or
- rob it: then you cannot rob i-1, so `dp[i-2] + nums[i]`.
`dp[i] = max(dp[i-1], dp[i-2] + nums[i])`.

Rolling: keep `prev2` (= dp[i-2]) and `prev1` (= dp[i-1]), both starting at 0. For each house:
`cur := max(prev1, prev2 + x)`, then shift: `prev2, prev1 = prev1, cur`. The answer is `prev1`.

Circular street (House Robber II): the first and last houses are neighbors, so you cannot take both. Solve the line
twice, once without the last house and once without the first, and take the max. (One house: just take it.)

Climbing stairs is the same shape with a sum: ways to reach step i = ways(i-1) + ways(i-2), i.e. Fibonacci, starting
from ways(0) = 1, ways(1) = 1.

## Steps

Rob: `prev2, prev1 := 0, 0`; for each `x`: `prev2, prev1 = prev1, max(prev1, prev2+x)`; return `prev1`.

RobCircle: if `len(nums) == 1` return `nums[0]`; return `max(Rob(nums[:n-1]), Rob(nums[1:]))`.

ClimbStairs: `a, b := 1, 1`; repeat n-1 times: `a, b = b, a+b`; return `b` (with n = 1 giving 1).

## Example

Rob `[2,7,9,3,1]`: (prev2, prev1) goes (0,0), (0,2), (2,7), (7,11), (11,11), (11,12). Answer 12 (2 + 9 + 1).
Circle `[2,3,2]`: the line without the last house gives 3, without the first gives 3; answer 3.
ClimbStairs(4) = 5.

## Complexity

O(n) time, O(1) space.

## Pitfalls

- Shifting the variables in the wrong order (use a temp or Go's parallel assignment).
- Circle: forgetting the single-house case (both slices would be empty).
- Climbing stairs: off-by-one in the base cases; check n = 1 and n = 2 by hand.

## In this drill

- `Rob(nums)`: the most money from houses in a line without robbing two adjacent houses.
- `RobCircle(nums)`: `Rob` where the houses form a circle (first and last are adjacent).
- `ClimbStairs(n)`: the number of distinct ways to climb n steps taking 1 or 2 steps at a time.
