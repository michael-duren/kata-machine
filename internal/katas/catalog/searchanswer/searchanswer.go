// Package searchanswer is the binary search on a monotone predicate template ("search on the answer").
package searchanswer

// First returns the smallest x in [lo, hi) with ok(x) true, or hi if none; ok must be false...false true...true.
// Template: for lo < hi { mid := lo + (hi-lo)/2; if ok(mid) { hi = mid } else { lo = mid + 1 } }; return lo.
func First(lo, hi int, ok func(int) bool) int {
	for lo < hi {
		mid := lo + (hi-lo)/2
		if ok(mid) {
			hi = mid
		} else {
			lo = mid + 1
		}
	}
	return lo
}

// Last returns the largest x in [lo, hi) with ok(x) true, or lo-1 if none; ok must be true...true false...false.
// Template: mirror of First (first x where ok is false, minus one).
func Last(lo, hi int, ok func(int) bool) int {
	start := lo
	for lo < hi {
		mid := lo + (hi-lo)/2
		if ok(mid) {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	if lo == start {
		return start - 1
	}
	return lo - 1
}

// MinEatingSpeed solves Koko Eating Bananas with First: the least speed k in [1, max pile] finishing within h hours.
func MinEatingSpeed(piles []int, h int) int {
	top := 1
	for _, p := range piles {
		top = max(top, p)
	}
	return First(1, top+1, func(k int) bool {
		hours := 0
		for _, p := range piles {
			hours += (p + k - 1) / k
		}
		return hours <= h
	})
}
