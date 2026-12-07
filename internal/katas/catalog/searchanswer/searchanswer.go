// Package searchanswer is the binary search on the answer space kata.
package searchanswer

// MinEatingSpeed returns the smallest integer speed k so all piles are eaten within h hours (ceil(p/k) hours each).
// Template: answer range [lo, hi], monotone feasible(k); find the first feasible value with lower-bound search.
func MinEatingSpeed(piles []int, h int) int {
	lo, hi := 1, 1
	for _, p := range piles {
		hi = max(hi, p)
	}
	for lo < hi {
		mid := lo + (hi-lo)/2
		hours := 0
		for _, p := range piles {
			hours += (p + mid - 1) / mid
		}
		if hours <= h {
			hi = mid
		} else {
			lo = mid + 1
		}
	}
	return lo
}

// ShipWithinDays returns the least ship capacity that ships weights, in order, within days days.
func ShipWithinDays(weights []int, days int) int {
	lo, hi := 0, 0
	for _, w := range weights {
		lo = max(lo, w)
		hi += w
	}
	for lo < hi {
		mid := lo + (hi-lo)/2
		need, load := 1, 0
		for _, w := range weights {
			if load+w > mid {
				need++
				load = 0
			}
			load += w
		}
		if need <= days {
			hi = mid
		} else {
			lo = mid + 1
		}
	}
	return lo
}
