# Bit manipulation tricks (`bits`)

## What it is for

A handful of bit identities that turn some problems into one-liners: counting set bits, checking powers of two,
finding the unpaired element with XOR, DP over bits, and enumerating subsets with bitmasks.

## Spot it

- "Number of 1 bits", "counting bits for 0..n", "power of two", "reverse bits".
- "Single number" (every element appears twice except one), "missing number".
- "All subsets" when n is small (n <= 20): iterate masks instead of recursing.

## The idea

- **`x & (x-1)` clears the lowest set bit.** Subtracting 1 flips the lowest 1 to 0 and every 0 below it to 1; the AND
  wipes those. Repeating until `x == 0` takes one step per set bit (popcount).
- **Power of two**: exactly one set bit, so `x > 0 && x & (x-1) == 0`.
- **XOR**: `a ^ a = 0`, `a ^ 0 = a`, and order does not matter. XOR everything and every pair cancels, leaving the
  single element. (Missing number: XOR all indices and all values.)
- **DP over bits**: `i >> 1` is `i` without its lowest bit, which you already computed, and `i & 1` is that lowest
  bit. So `bits[i] = bits[i>>1] + i&1`.
- **Bitmask subsets**: for n items, every integer `mask` from 0 to `2ⁿ - 1` is one subset; item `j` is in it iff
  `mask>>j & 1 == 1`. Iterating masks in order lists every subset exactly once.

## Steps

PopCount: `count := 0`; while `x != 0`: `x &= x - 1`, `count++`.

IsPowerOfTwo: `x > 0 && x&(x-1) == 0`.

SingleNumber: `r := 0`; for each `v`: `r ^= v`.

CountBits: `res := make([]int, n+1)`; for `i := 1..n`: `res[i] = res[i>>1] + i&1`.

SubsetMasks: for `mask := 0; mask < 1<<n; mask++`: build `sub` with `nums[j]` for each set bit `j`; append it.

## Example

PopCount(0b1011): 1011, then 1010, then 1000, then 0: 3 bits. IsPowerOfTwo(16) is true; (24 = 0b11000) is false.
SingleNumber `[4,1,2,1,2]` = 4. CountBits(5) = `[0 1 1 2 1 2]`. SubsetMasks `[a b]`: masks 00, 01, 10, 11 give
`[] [a] [b] [a b]`.

## Complexity

PopCount O(set bits); CountBits O(n); SingleNumber O(n) and O(1) space; SubsetMasks O(n × 2ⁿ).

## Pitfalls

- Operator precedence in Go: `&` binds tighter than `+`, and `<<`/`>>` bind with `*`. `res[i>>1] + i&1` parses as
  `res[i>>1] + (i&1)`, which is what you want, but add parentheses when in doubt.
- IsPowerOfTwo must reject 0 and negative numbers.
- `1<<n` with large n overflows; masks are for small n.

## In this drill

- `PopCount(x)`: the number of set bits in `x`.
- `IsPowerOfTwo(x)`: whether `x` is a positive power of two.
- `SingleNumber(nums)`: the value that appears once when every other value appears exactly twice.
- `CountBits(n)`: the popcount of every `i` in `0..n`.
- `SubsetMasks(nums)`: every subset of `nums` by iterating masks `0..2ⁿ-1`, in mask order.
