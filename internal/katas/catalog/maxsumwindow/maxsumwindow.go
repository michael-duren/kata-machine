// Package maxsumwindow is the fixed-size sliding window kata.
package maxsumwindow

// MaxSum returns the largest sum of any k consecutive elements; it assumes 1 <= k <= len(nums).
// Template: build the first window, then slide: add nums[i], subtract nums[i-k].
func MaxSum(nums []int, k int) int {
	sum := 0
	for i := range k {
		sum += nums[i]
	}
	best := sum
	for i := k; i < len(nums); i++ {
		sum += nums[i] - nums[i-k]
		best = max(best, sum)
	}
	return best
}

// MaxAverage returns the largest average of any k consecutive elements; it assumes 1 <= k <= len(nums).
func MaxAverage(nums []int, k int) float64 {
	return float64(MaxSum(nums, k)) / float64(k)
}
