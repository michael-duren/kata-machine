// Package dedupsorted is the fast/slow (read/write) pointers kata.
package dedupsorted

// RemoveDuplicates compacts ascending nums in place so the first k elements are the unique values; it returns k.
// Template: write pointer w trails read pointer r; copy nums[r] to nums[w] whenever it differs from nums[w-1].
func RemoveDuplicates(nums []int) int {
	if len(nums) == 0 {
		return 0
	}
	w := 1
	for r := 1; r < len(nums); r++ {
		if nums[r] != nums[w-1] {
			nums[w] = nums[r]
			w++
		}
	}
	return w
}

// MoveZeroes shifts every zero to the end in place, keeping the relative order of the non-zero values.
func MoveZeroes(nums []int) {
	w := 0
	for r := range nums {
		if nums[r] != 0 {
			nums[w], nums[r] = nums[r], nums[w]
			w++
		}
	}
}
