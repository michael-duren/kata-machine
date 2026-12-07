// Package nearest is the "closest value" binary search template: floor, ceil, and nearest in a sorted slice.
package nearest

// Floor returns the index of the largest value <= x in ascending nums, or -1 if every value is bigger.
// Template: upper bound (first index with nums[i] > x) minus one.
func Floor(nums []int, x int) int {
	lo, hi := 0, len(nums)
	for lo < hi {
		mid := lo + (hi-lo)/2
		if nums[mid] > x {
			hi = mid
		} else {
			lo = mid + 1
		}
	}
	return lo - 1
}

// Ceil returns the index of the smallest value >= x in ascending nums, or -1 if every value is smaller.
// Template: lower bound (first index with nums[i] >= x), mapping len(nums) to -1.
func Ceil(nums []int, x int) int {
	lo, hi := 0, len(nums)
	for lo < hi {
		mid := lo + (hi-lo)/2
		if nums[mid] >= x {
			hi = mid
		} else {
			lo = mid + 1
		}
	}
	if lo == len(nums) {
		return -1
	}
	return lo
}

// Closest returns the index of the value nearest to x in non-empty ascending nums, preferring the smaller on ties.
// Template: take the floor and ceil candidates and compare their distances to x.
func Closest(nums []int, x int) int {
	f, c := Floor(nums, x), Ceil(nums, x)
	switch {
	case f < 0:
		return c
	case c < 0:
		return f
	case x-nums[f] <= nums[c]-x:
		return f
	}
	return c
}
