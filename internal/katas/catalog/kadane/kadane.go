// Package kadane is the maximum subarray (Kadane's algorithm) kata.
package kadane

// MaxSubarray returns the largest sum of a non-empty contiguous subarray; it assumes len(nums) > 0.
// Template: cur = max(x, cur+x) (extend or restart), best = max(best, cur).
func MaxSubarray(nums []int) int {
	cur, best := nums[0], nums[0]
	for _, x := range nums[1:] {
		cur = max(x, cur+x)
		best = max(best, cur)
	}
	return best
}

// MaxProduct returns the largest product of a non-empty contiguous subarray, tracking both max and min.
func MaxProduct(nums []int) int {
	hi, lo, best := nums[0], nums[0], nums[0]
	for _, x := range nums[1:] {
		if x < 0 {
			hi, lo = lo, hi
		}
		hi = max(x, hi*x)
		lo = min(x, lo*x)
		best = max(best, hi)
	}
	return best
}
