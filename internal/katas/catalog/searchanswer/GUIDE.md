# Binary search on the answer (`search-answer`)

## What it is for

Problems that ask for the **smallest (or largest) number that works**, where checking one candidate is easy but there
is no array to search. If "works" is monotone (once a value works, every bigger value also works), you can binary
search over the candidate values themselves.

## Spot it

- "Minimum speed / capacity / time / largest-sum such that ... is possible" (Koko Eating Bananas, Capacity to Ship
  Packages, Split Array Largest Sum).
- You can write `ok(x) bool` in O(n), and `ok` flips from false to true exactly once as x grows.
- Integer square root, "first bad version".

## The idea

Write the check as a function `ok(x)`. Over the range `[lo, hi)` it looks like `false false ... false true ... true`.
`First(lo, hi, ok)` finds the first true with the same half-open loop as lower bound:
- `ok(mid)` true: the answer is `mid` or to its left, `hi = mid`.
- false: the answer is right of `mid`, `lo = mid + 1`.
When `lo == hi`, that is the smallest x with `ok(x)` true, or the original `hi` if none is.

`Last` is the mirror for `true ... true false ... false`: find the first false and step back one. If no value is true,
return `lo - 1` (one before the range).

For Koko, `ok(k)` = "eating at speed k finishes within h hours". Hours for one pile = `ceil(pile / k)` =
`(pile + k - 1) / k`. Faster speeds never take longer, so `ok` is monotone. The answer lies in `[1, max(piles)]`, so
call `First(1, max+1, ok)`.

## Steps

First: `for lo < hi { mid := lo + (hi-lo)/2; if ok(mid) { hi = mid } else { lo = mid + 1 } }; return lo`.

Last: remember `start := lo`; search for the first `x` where `ok(x)` is false (`!ok(mid)` moves `hi = mid`); return
`lo - 1` (which is `start - 1` when nothing is true).

MinEatingSpeed: find the max pile; define `ok`; return `First(1, max+1, ok)`.

## Example

Koko: piles `[3,6,7,11]`, h = 8. k=4 gives 1+2+2+3 = 8 hours (ok), k=3 gives 1+2+3+4 = 10 (not ok). Answer 4.
`Last(0, 1000, x*x <= 50)` = 7, the integer square root of 50.

## Complexity

O(log(range) × cost of ok). Koko: O(n log max).

## Pitfalls

- Checking that `ok` really is monotone; if not, binary search gives garbage.
- The range: `hi` is exclusive here, so pass `max+1`, not `max`.
- Ceil division with floats: use `(p + k - 1) / k`.
- Last when nothing is true must return `lo - 1`.

## In this drill

- `First(lo, hi, ok)`: the smallest x in `[lo, hi)` with `ok(x)` true, or `hi` if none; ok is false...false
  true...true.
- `Last(lo, hi, ok)`: the largest x in `[lo, hi)` with `ok(x)` true, or `lo-1` if none; ok is true...true
  false...false.
- `MinEatingSpeed(piles, h)`: Koko Eating Bananas using `First`: the least eating speed that finishes all piles within
  h hours.
