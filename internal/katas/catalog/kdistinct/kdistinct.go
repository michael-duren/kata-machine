// Package kdistinct is the "at most k" sliding window kata.
package kdistinct

// LongestKDistinct returns the length of the longest substring of s (bytes) with at most k distinct bytes.
// Template: map of counts; when len(map) > k shrink from the left, deleting keys that reach zero.
func LongestKDistinct(s string, k int) int {
	count := map[byte]int{}
	best, l := 0, 0
	for r := 0; r < len(s); r++ {
		count[s[r]]++
		for len(count) > k {
			count[s[l]]--
			if count[s[l]] == 0 {
				delete(count, s[l])
			}
			l++
		}
		best = max(best, r-l+1)
	}
	return best
}

// SubarraysExactlyK counts subarrays with exactly k distinct values, using atMost(k) - atMost(k-1).
func SubarraysExactlyK(nums []int, k int) int {
	return atMost(nums, k) - atMost(nums, k-1)
}

func atMost(nums []int, k int) int {
	count := map[int]int{}
	total, l := 0, 0
	for r, v := range nums {
		count[v]++
		for len(count) > k {
			count[nums[l]]--
			if count[nums[l]] == 0 {
				delete(count, nums[l])
			}
			l++
		}
		total += r - l + 1
	}
	return total
}
