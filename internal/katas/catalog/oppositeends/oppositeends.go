// Package oppositeends is the two pointers from both ends template.
package oppositeends

// PairSum returns indices i < j with nums[i]+nums[j] == target in ascending nums, or -1, -1.
// Template: l, r := 0, n-1; for l < r { too small: l++; too big: r--; equal: done }.
func PairSum(nums []int, target int) (int, int) {
	l, r := 0, len(nums)-1
	for l < r {
		switch s := nums[l] + nums[r]; {
		case s == target:
			return l, r
		case s < target:
			l++
		default:
			r--
		}
	}
	return -1, -1
}

// IsPalindrome reports whether s (bytes) reads the same in both directions, walking pointers inward.
func IsPalindrome(s string) bool {
	for l, r := 0, len(s)-1; l < r; l, r = l+1, r-1 {
		if s[l] != s[r] {
			return false
		}
	}
	return true
}

// MaxArea returns max over i < j of (j-i) * min(h[i], h[j]); move the shorter side inward (Container With Most Water).
func MaxArea(heights []int) int {
	best := 0
	for l, r := 0, len(heights)-1; l < r; {
		best = max(best, (r-l)*min(heights[l], heights[r]))
		if heights[l] < heights[r] {
			l++
		} else {
			r--
		}
	}
	return best
}
