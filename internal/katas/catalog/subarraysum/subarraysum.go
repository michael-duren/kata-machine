// Package subarraysum is the prefix sum plus hash map kata.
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

// LongestK returns the length of the longest contiguous subarray summing to k, or 0 if none.
// Template variant: store the first index each prefix appears at, with prefix 0 at index -1.
func LongestK(nums []int, k int) int {
	first := map[int]int{0: -1}
	prefix, best := 0, 0
	for i, v := range nums {
		prefix += v
		if j, ok := first[prefix-k]; ok {
			best = max(best, i-j)
		}
		if _, ok := first[prefix]; !ok {
			first[prefix] = i
		}
	}
	return best
}
