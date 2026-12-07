// Package subarraysum is the prefix sum template: prefix + hash map counting, and prefix/suffix products.
package subarraysum

// CountK returns how many contiguous subarrays sum to k; values may be negative.
// Template: running prefix sum; count seen[prefix-k] before recording prefix; seed seen[0] = 1.
func CountK(nums []int, k int) int {
	seen := map[int]int{0: 1}
	prefix, total := 0, 0
	for _, v := range nums {
		prefix += v
		total += seen[prefix-k]
		seen[prefix]++
	}
	return total
}

// ProductExceptSelf returns out[i] = product of every other element, without division.
// Template: prefix pass left to right (out[i] = product before i), then a suffix pass right to left.
func ProductExceptSelf(nums []int) []int {
	out := make([]int, len(nums))
	prefix := 1
	for i, v := range nums {
		out[i] = prefix
		prefix *= v
	}
	suffix := 1
	for i := len(nums) - 1; i >= 0; i-- {
		out[i] *= suffix
		suffix *= nums[i]
	}
	return out
}
