// Package sortcolors is the three-way partition (Dutch national flag) kata.
package sortcolors

// SortColors sorts a slice of 0s, 1s and 2s in place in one pass without counting.
// Template: lo, mid, hi pointers; 0 swaps to lo, 2 swaps to hi (do not advance mid), 1 just advances mid.
func SortColors(nums []int) {
	lo, mid, hi := 0, 0, len(nums)-1
	for mid <= hi {
		switch nums[mid] {
		case 0:
			nums[lo], nums[mid] = nums[mid], nums[lo]
			lo++
			mid++
		case 1:
			mid++
		default:
			nums[mid], nums[hi] = nums[hi], nums[mid]
			hi--
		}
	}
}
