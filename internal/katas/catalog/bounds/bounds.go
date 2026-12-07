// Package bounds is the half-open lower/upper bound binary search kata.
package bounds

// LowerBound returns the first index i with nums[i] >= target in ascending nums, or len(nums).
// Template: lo, hi := 0, n; for lo < hi { mid; if pred(mid) { hi = mid } else { lo = mid+1 } }; return lo.
func LowerBound(nums []int, target int) int {
	lo, hi := 0, len(nums)
	for lo < hi {
		mid := lo + (hi-lo)/2
		if nums[mid] >= target {
			hi = mid
		} else {
			lo = mid + 1
		}
	}
	return lo
}

// UpperBound returns the first index i with nums[i] > target in ascending nums, or len(nums).
func UpperBound(nums []int, target int) int {
	lo, hi := 0, len(nums)
	for lo < hi {
		mid := lo + (hi-lo)/2
		if nums[mid] > target {
			hi = mid
		} else {
			lo = mid + 1
		}
	}
	return lo
}

// SearchRange returns the first and last index of target in ascending nums, or -1, -1.
func SearchRange(nums []int, target int) (int, int) {
	l := LowerBound(nums, target)
	if l == len(nums) || nums[l] != target {
		return -1, -1
	}
	return l, UpperBound(nums, target) - 1
}
