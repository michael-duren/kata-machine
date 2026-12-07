// Package quickselect is the selection by partition kata.
package quickselect

// KthLargest returns the k-th largest element (1-indexed) in average O(n); nums may be reordered.
// Template: target index len-k in sorted order; partition, then recurse (loop) only into the side holding target.
func KthLargest(nums []int, k int) int {
	target := len(nums) - k
	lo, hi := 0, len(nums)-1
	for {
		mid := lo + (hi-lo)/2
		nums[mid], nums[hi] = nums[hi], nums[mid]
		pivot := nums[hi]
		i := lo
		for j := lo; j < hi; j++ {
			if nums[j] < pivot {
				nums[i], nums[j] = nums[j], nums[i]
				i++
			}
		}
		nums[i], nums[hi] = nums[hi], nums[i]
		switch {
		case i == target:
			return nums[i]
		case i < target:
			lo = i + 1
		default:
			hi = i - 1
		}
	}
}
