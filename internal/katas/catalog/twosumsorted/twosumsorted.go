// Package twosumsorted is the opposite-ends two pointers kata.
package twosumsorted

// TwoSum returns indices i < j with nums[i]+nums[j] == target for ascending nums, or -1, -1 if none exist.
// Template: l at the start, r at the end; move l right when the sum is too small, r left when too big.
func TwoSum(nums []int, target int) (int, int) {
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
