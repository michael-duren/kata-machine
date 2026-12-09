# Unbounded knapsack (`knapsack-unbounded`)

## What it is for

Choosing items that can be used **any number of times** to reach an exact total: fewest coins for an amount, number
of ways to make change, perfect squares, word break. The difference from 0/1 knapsack is that each item can be
reused, which flips the loop order.

## Spot it

- "Coin change" (fewest coins), "coin change II" (number of combinations).
- "Perfect squares" (fewest squares summing to n), "word break" (can s be built from dictionary words, reusable).
- Unlimited supply of each item and an exact target.

## The idea

**Fewest coins**: `dp[a]` = the fewest coins that sum to exactly `a`. `dp[0] = 0`. For every other amount, try every
coin `c <= a` as the last coin: `dp[a] = min(dp[a], dp[a-c] + 1)`. Initialize unknown amounts to "infinity"; using
`amount+1` is a safe infinity because you never need more than `amount` coins (all 1s). If `dp[amount]` is still
infinity, return -1.

**Number of ways (combinations)**: `dp[a]` = the number of ways to make `a`, with `dp[0] = 1` (one way: no coins). The
loop order decides what you count:
- **coins outside, amounts inside**: each coin is introduced once, so combinations are counted with coins in a fixed
  order: `{1,2}` and `{2,1}` count once. This is what Coin Change II wants.
- amounts outside, coins inside: counts ordered sequences (permutations) instead.

Within one coin, iterate amounts **upward**: `dp[a] += dp[a-c]`. `dp[a-c]` may already include this coin, which is
exactly what allows unlimited reuse (the opposite of 0/1 knapsack's downward loop).

## Steps

MinCoins: `dp := make([]int, amount+1)`; set `dp[a] = amount+1` for `a >= 1`; for `a := 1..amount`, for each coin `c`:
if `c <= a`, `dp[a] = min(dp[a], dp[a-c]+1)`. Return -1 if `dp[amount] > amount`, else `dp[amount]`.

Ways: `dp[0] = 1`; for each coin `c`: for `a := c..amount`: `dp[a] += dp[a-c]`. Return `dp[amount]`.

## Example

MinCoins(`[1,2,5]`, 11) = 3 (5+5+1). MinCoins(`[2]`, 3) = -1. MinCoins(anything, 0) = 0.
Ways(`[1,2,5]`, 5) = 4: 5, 2+2+1, 2+1+1+1, 1+1+1+1+1.

## Complexity

O(amount × coins) time, O(amount) space.

## Pitfalls

- Using `math.MaxInt` as infinity and then adding 1 overflows; `amount+1` avoids that.
- Ways: swapping the loops counts permutations (wrong for Coin Change II).
- Forgetting `dp[0] = 1` in the counting version.

## In this drill

- `MinCoins(coins, amount)`: the fewest coins summing to `amount` with unlimited coins of each value, or -1.
- `Ways(coins, amount)`: the number of combinations (order ignored) of coins that sum to `amount`.
